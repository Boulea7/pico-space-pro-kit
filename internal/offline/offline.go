package offline

import (
	"archive/zip"
	"bytes"
	"context"
	"debug/elf"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// PortProfile describes a declarative companion service tunnel profile.
type PortProfile struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Ports       []int  `json:"ports"`
}

// CompanionProfiles returns the declarative port profiles for all PICO Space Pro companion apps.
func CompanionProfiles() []PortProfile {
	return []PortProfile{
		{Name: "openlark", Description: "OpenLark local server (:3333) + olk Agent bus (:8081)", Ports: []int{3333, 8081}},
		{Name: "persona", Description: "Persona Hub Web/API (:18660) + WS/Pairing (:18662)", Ports: []int{18660, 18662}},
		{Name: "buffin", Description: "Buffin spatial daemon (:19514)", Ports: []int{19514}},
		{Name: "netsight", Description: "NetSight MR bridge (:9477)", Ports: []int{9477}},
		{Name: "holovoice", Description: "HoloVoice XR speech engine (:9488)", Ports: []int{9488}},
		{Name: "gazedrop", Description: "GazeDrop XR LAN peer daemon (:9499)", Ports: []int{9499}},
	}
}

// RegisterOfflineCommands attaches `spacepro offline {probe,tunnel,sideload}` to root.
func RegisterOfflineCommands(root *cobra.Command, app *cli.App) {
	offCmd := cli.NewGroupCommand(
		"offline",
		"Air-gapped B3110 hardware probe (RAM/FastRPC/OpenCL/NCM/exFAT), declarative companion port tunnels, and 16 KB ELF-checked APK sideloading",
		"",
	)

	offCmd.AddCommand(
		newProbeCmd(app),
		newTunnelCmd(app),
		newSideloadCmd(app),
	)

	root.AddCommand(offCmd)
}

// OfflineProbeResult summarizes retail B3110 air-gap compute and zero-router transport readiness.
type OfflineProbeResult struct {
	Model               string            `json:"model,omitempty"`
	SoC                 string            `json:"soc,omitempty"`
	MemTotalMB          int64             `json:"mem_total_mb"`
	MemAvailableMB      int64             `json:"mem_available_mb"`
	DataFreeGB          float64           `json:"data_free_gb"`
	SafeLocalLLMBudget  string            `json:"safe_local_llm_budget"`
	FastRPCCDSP         bool              `json:"fastrpc_cdsp"`
	FastRPCADSP         bool              `json:"fastrpc_adsp"`
	OpenCLLibPath       string            `json:"opencl_lib_path,omitempty"`
	OpenCLAvailable     bool              `json:"opencl_available"`
	VulkanFeatures      []string          `json:"vulkan_features,omitempty"`
	USBNCM              string            `json:"usb_ncm"`
	USBAX88179          string            `json:"usb_ax88179"`
	ExFATFS             string            `json:"exfat_fs"`
	USBVideoClass       string            `json:"usb_video_class"`
	KernelConfig        map[string]string `json:"kernel_config"`
	GMSInstalled        bool              `json:"gms_installed"`
	GMSNote             string            `json:"gms_note"`
	AirgapReady         bool              `json:"airgap_ready"`
	Recommendations     []string          `json:"recommendations"`
}

func newProbeCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "probe",
		Short: "Probe retail B3110 RAM headroom, /data UFS, FastRPC CDSP, OpenCL, USB-NCM/AX88179/exFAT/UVC, and GMS-free readiness",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			props, _ := client.GetProps(ctx, "ro.product.model", "ro.board.platform", "ro.soc.model")
			memOut, _ := client.Shell(ctx, `cat /proc/meminfo 2>/dev/null | grep -E '^(MemTotal|MemAvailable):' || true`)
			dfOut, _ := client.Shell(ctx, `df -k /data 2>/dev/null | tail -n 1 || true`)
			nodesOut, _ := client.Shell(ctx, `ls /dev/fastrpc-cdsp /dev/fastrpc-adsp /vendor/lib64/libOpenCL.so /system/vendor/lib64/libOpenCL.so 2>/dev/null || true`)
			kcfgOut, _ := client.Shell(ctx, `if [ -r /proc/config.gz ]; then zcat /proc/config.gz | grep -E 'CONFIG_(USB_CONFIGFS_NCM|USB_NET_AX88179_178A|EXFAT_FS|USB_VIDEO_CLASS|USB_CONFIGFS_RNDIS)=' || true; fi`)
			gmsOut, _ := client.Shell(ctx, `pm list packages com.google.android.gms 2>/dev/null || true`)
			vkOut, _ := client.Shell(ctx, `pm list features 2>/dev/null | grep -i vulkan | sort || true`)

			res := parseOfflineProbe(props, memOut, dfOut, nodesOut, kcfgOut, gmsOut, vkOut)

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Space Pro Air-Gap & Offline AI Probe", color)
				cli.PrintKV(w, "Device / SoC", fmt.Sprintf("%s (%s)", res.Model, res.SoC))
				cli.PrintKV(w, "RAM (Avail / Total)", fmt.Sprintf("%d MB / %d MB", res.MemAvailableMB, res.MemTotalMB))
				cli.PrintKV(w, "Local LLM Budget", res.SafeLocalLLMBudget)
				cli.PrintKV(w, "Internal /data Free", fmt.Sprintf("%.1f GB", res.DataFreeGB))
				cli.PrintKV(w, "FastRPC / OpenCL", fmt.Sprintf("cdsp=%t adsp=%t opencl=%t (%s)", res.FastRPCCDSP, res.FastRPCADSP, res.OpenCLAvailable, res.OpenCLLibPath))
				cli.PrintKV(w, "Kernel Zero-Router", fmt.Sprintf("NCM=%s AX88179=%s exFAT=%s UVC=%s", res.USBNCM, res.USBAX88179, res.ExFATFS, res.USBVideoClass))
				cli.PrintKV(w, "GMS Present", fmt.Sprintf("%t", res.GMSInstalled))
				cli.PrintHint(w, res.GMSNote, color)
				for _, rec := range res.Recommendations {
					cli.PrintHint(w, rec, color)
				}
			})
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func parseOfflineProbe(props map[string]string, memOut, dfOut, nodesOut, kcfgOut, gmsOut, vkOut string) OfflineProbeResult {
	res := OfflineProbeResult{
		Model:         props["ro.product.model"],
		SoC:           props["ro.soc.model"],
		KernelConfig:  map[string]string{},
		USBNCM:        "unset",
		USBAX88179:    "unset",
		ExFATFS:       "unset",
		USBVideoClass: "unset",
	}
	if res.SoC == "" {
		res.SoC = props["ro.board.platform"]
	}

	for _, line := range strings.Split(memOut, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		kb, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			res.MemTotalMB = kb / 1024
		case "MemAvailable:":
			res.MemAvailableMB = kb / 1024
		}
	}

	// df -k /data: Filesystem 1K-blocks Used Available Use% Mounted
	dfFields := strings.Fields(dfOut)
	if len(dfFields) >= 4 {
		if availKB, err := strconv.ParseFloat(dfFields[3], 64); err == nil {
			res.DataFreeGB = availKB / (1024 * 1024)
		}
	}

	switch {
	case res.MemAvailableMB >= 5500:
		res.SafeLocalLLMBudget = "Up to ~4.5-5.5 GB (Qwen2.5-7B Q4 or Phi-4-mini + sherpa-onnx)"
	case res.MemAvailableMB >= 3200:
		res.SafeLocalLLMBudget = "Safe <=2.5-3.0 GB in Shared Space (Qwen2.5-3B Q4 / Phi-4-mini / HY-MT1.5-1.8B)"
	default:
		res.SafeLocalLLMBudget = "Tight RAM headroom (<3.2 GB free) — use <=1.8B Q4 models (HY-MT1.5-1.8B) or close background apps"
	}

	for _, tok := range strings.Fields(nodesOut) {
		switch tok {
		case "/dev/fastrpc-cdsp":
			res.FastRPCCDSP = true
		case "/dev/fastrpc-adsp":
			res.FastRPCADSP = true
		case "/vendor/lib64/libOpenCL.so", "/system/vendor/lib64/libOpenCL.so":
			res.OpenCLAvailable = true
			res.OpenCLLibPath = tok
		}
	}

	for _, line := range strings.Split(kcfgOut, "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok && strings.HasPrefix(k, "CONFIG_") {
			res.KernelConfig[k] = v
		}
	}
	if v, ok := res.KernelConfig["CONFIG_USB_CONFIGFS_NCM"]; ok {
		res.USBNCM = v
	}
	if v, ok := res.KernelConfig["CONFIG_USB_NET_AX88179_178A"]; ok {
		res.USBAX88179 = v
	}
	if v, ok := res.KernelConfig["CONFIG_EXFAT_FS"]; ok {
		res.ExFATFS = v
	}
	if v, ok := res.KernelConfig["CONFIG_USB_VIDEO_CLASS"]; ok {
		res.USBVideoClass = v
	}

	res.GMSInstalled = strings.Contains(gmsOut, "com.google.android.gms")
	if !res.GMSInstalled {
		res.GMSNote = "China-retail GMS-free firmware detected: Google ML Kit Translate fails offline; use 100% offline sherpa-onnx v2.0.3 (ORT >=1.24.4) + HY-MT1.5-1.8B."
	} else {
		res.GMSNote = "GMS package detected, but 100% offline sherpa-onnx v2.0.3 + local GGUF remains recommended for true air-gap flights."
	}

	for _, line := range strings.Split(vkOut, "\n") {
		f := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "feature:"))
		if f != "" {
			res.VulkanFeatures = append(res.VulkanFeatures, f)
		}
	}

	res.AirgapReady = res.MemTotalMB >= 8000 && (res.FastRPCCDSP || res.OpenCLAvailable) && res.USBNCM == "y"
	if res.FastRPCCDSP {
		res.Recommendations = append(res.Recommendations, "Hexagon CDSP (/dev/fastrpc-cdsp) present: isolate FastRPC domain/namespace or use Vulkan/OpenCL for llama.cpp.")
	}
	if res.ExFATFS == "y" {
		res.Recommendations = append(res.Recommendations, "CONFIG_EXFAT_FS=y active: external USB-C NVMe enclosures (e.g. RTL9210B) mount exFAT directly for offline media/models.")
	}
	return res
}

// OfflineTunnelResult is returned by `spacepro offline tunnel`.
type OfflineTunnelResult struct {
	DryRun        bool          `json:"dry_run"`
	Mode          string        `json:"mode"` // adb | ssh
	Action        string        `json:"action"` // list | enable | remove
	Profiles      []string      `json:"profiles,omitempty"`
	Catalog       []PortProfile `json:"catalog,omitempty"`
	Ports         []int         `json:"ports,omitempty"`
	DeviceSerial  string        `json:"device_serial,omitempty"`
	SSHHost       string        `json:"ssh_host,omitempty"`
	Commands      []string      `json:"commands,omitempty"`
	USBFFSWarn    string        `json:"usbffs_warning,omitempty"`
}

func newTunnelCmd(app *cli.App) *cobra.Command {
	var (
		profileCSV string
		extraPorts []string
		mode       string
		sshHost    string
		remove     bool
		listOnly   bool
	)
	cmd := &cobra.Command{
		Use:   "tunnel",
		Short: "Apply declarative USB/wireless companion port profiles (OpenLark, Persona, Buffin, NetSight, HoloVoice, GazeDrop)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if listOnly {
				res := OfflineTunnelResult{
					Action:  "list",
					Catalog: CompanionProfiles(),
				}
				return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "Declarative Companion Port Profiles", color)
					rows := make([][]string, 0, len(res.Catalog))
					for _, p := range res.Catalog {
						ps := make([]string, len(p.Ports))
						for i, port := range p.Ports {
							ps[i] = fmt.Sprintf(":%d", port)
						}
						rows = append(rows, []string{p.Name, strings.Join(ps, ", "), p.Description})
					}
					cli.PrintTable(w, []string{"PROFILE", "PORTS", "SERVICES"}, rows)
				})
			}

			mode = strings.ToLower(strings.TrimSpace(mode))
			if mode != "adb" && mode != "ssh" {
				return cli.ValidationError("INVALID_TUNNEL_MODE", fmt.Sprintf("Unsupported --mode %q (expected adb or ssh).", mode))
			}

			selectedNames, ports, err := resolveProfilePorts(profileCSV, extraPorts)
			if err != nil {
				return err
			}

			action := "enable"
			if remove {
				action = "remove"
			}
			res := OfflineTunnelResult{
				DryRun:   app.Options.DryRun,
				Mode:     mode,
				Action:   action,
				Profiles: selectedNames,
				Ports:    ports,
				SSHHost:  sshHost,
			}

			if mode == "adb" {
				base := adb.NewClient(app.Runner, app.DeviceSerial())
				targetClient, dev, warn, rerr := resolvePreferWirelessADB(ctx, base)
				if rerr != nil {
					return rerr
				}
				devInfo := adb.ToDeviceInfo(dev, "")
				app.SetLastDevice(devInfo)
				res.DeviceSerial = dev.Serial
				res.USBFFSWarn = warn

				for _, p := range ports {
					spec := fmt.Sprintf("tcp:%d", p)
					if remove {
						res.Commands = append(res.Commands, fmt.Sprintf("adb -s %s reverse --remove %s", dev.Serial, spec))
						if !app.Options.DryRun {
							if err := targetClient.ReverseRemove(ctx, spec); err != nil {
								return err
							}
						}
					} else {
						res.Commands = append(res.Commands, fmt.Sprintf("adb -s %s reverse %s %s", dev.Serial, spec, spec))
						if !app.Options.DryRun {
							if err := targetClient.Reverse(ctx, spec, spec); err != nil {
								return err
							}
						}
					}
				}
				return renderOfflineTunnel(cmd, app, devInfo, res)
			}

			if remove {
				return cli.ValidationError("SSH_REMOVE_UNSUPPORTED", "--remove applies only to --mode adb.")
			}
			sshArgs := []string{"-f", "-N", "-o", "BatchMode=yes", "-o", "ExitOnForwardFailure=yes", "-o", "ServerAliveInterval=15"}
			for _, p := range ports {
				sshArgs = append(sshArgs, "-R", fmt.Sprintf("127.0.0.1:%d:127.0.0.1:%d", p, p))
			}
			sshArgs = append(sshArgs, sshHost)
			res.Commands = []string{"ssh " + strings.Join(sshArgs, " ")}
			if !app.Options.DryRun {
				if out, err := app.Runner.Run(ctx, "ssh", sshArgs...); err != nil {
					return cli.RuntimeError("SSH_TUNNEL_FAILED", fmt.Sprintf("ssh -R tunnel failed: %s", strings.TrimSpace(out.Stderr)), err)
				}
			}
			return renderOfflineTunnel(cmd, app, nil, res)
		},
	}

	cmd.Flags().StringVar(&profileCSV, "profile", "all", "Comma-separated profiles: all, openlark, persona, buffin, netsight, holovoice, gazedrop")
	cmd.Flags().StringSliceVar(&extraPorts, "ports", nil, "Additional TCP ports to map alongside selected profiles")
	cmd.Flags().StringVar(&mode, "mode", "adb", "Tunnel mode: adb (prefers wireless TCP transport to avoid UsbFfs) or ssh (`ssh -R` via spacepro-sshd)")
	cmd.Flags().StringVar(&sshHost, "ssh-host", "spacepro", "SSH Host alias when --mode ssh")
	cmd.Flags().BoolVar(&remove, "remove", false, "Remove existing adb reverse mappings for selected profiles")
	cmd.Flags().BoolVar(&listOnly, "list", false, "List all built-in companion port profiles")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func resolveProfilePorts(profileCSV string, extraPorts []string) ([]string, []int, error) {
	catalog := map[string]PortProfile{}
	for _, p := range CompanionProfiles() {
		catalog[p.Name] = p
	}
	seenPort := map[int]bool{}
	var ports []int
	var names []string
	addPort := func(p int) {
		if !seenPort[p] {
			seenPort[p] = true
			ports = append(ports, p)
		}
	}

	for _, raw := range strings.Split(profileCSV, ",") {
		tok := strings.ToLower(strings.TrimSpace(raw))
		if tok == "" {
			continue
		}
		if tok == "all" {
			for _, prof := range CompanionProfiles() {
				names = append(names, prof.Name)
				for _, port := range prof.Ports {
					addPort(port)
				}
			}
			continue
		}
		prof, ok := catalog[tok]
		if !ok {
			return nil, nil, cli.ValidationError("UNKNOWN_TUNNEL_PROFILE", fmt.Sprintf("Unknown tunnel profile %q (valid: all, openlark, persona, buffin, netsight, holovoice, gazedrop).", tok))
		}
		names = append(names, prof.Name)
		for _, port := range prof.Ports {
			addPort(port)
		}
	}
	for _, entry := range extraPorts {
		for _, raw := range strings.Split(entry, ",") {
			t := strings.TrimSpace(raw)
			if t == "" {
				continue
			}
			p, err := strconv.Atoi(t)
			if err != nil || p < 1 || p > 65535 {
				return nil, nil, cli.ValidationError("INVALID_PORT", fmt.Sprintf("Invalid port %q.", t))
			}
			addPort(p)
		}
	}
	if len(ports) == 0 {
		return nil, nil, cli.ValidationError("NO_PORTS_SELECTED", "No profiles or ports selected.")
	}
	return names, ports, nil
}

func resolvePreferWirelessADB(ctx context.Context, base *adb.Client) (*adb.Client, adb.Device, string, error) {
	if base.Serial != "" {
		c, d, err := base.ResolveClient(ctx)
		if err != nil {
			return nil, d, "", err
		}
		warn := ""
		if d.Transport == "usb" {
			warn = "Using USB ADB transport; unplugging USB will drop UsbFfs reverse mappings."
		}
		return c, d, warn, nil
	}
	devices, err := base.Devices(ctx)
	if err != nil {
		return nil, adb.Device{}, "", err
	}
	for _, d := range devices {
		if d.State == "device" && d.Serial == "127.0.0.1:15555" {
			return base.WithSerial(d.Serial), d, "", nil
		}
	}
	for _, d := range devices {
		if d.State == "device" && d.Transport == "wifi" {
			return base.WithSerial(d.Serial), d, "", nil
		}
	}
	c, d, err := base.ResolveClient(ctx)
	if err != nil {
		return nil, d, "", err
	}
	warn := ""
	if d.Transport == "usb" {
		warn = "No wireless ADB target online; using USB ADB (UsbFfs reverse mappings drop on unplug)."
	}
	return c, d, warn, nil
}

func renderOfflineTunnel(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res OfflineTunnelResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "Offline / Companion Port Tunnels", color)
		cli.PrintKV(w, "Mode / Action", fmt.Sprintf("%s / %s", res.Mode, res.Action))
		cli.PrintKV(w, "Profiles", strings.Join(res.Profiles, ", "))
		ps := make([]string, len(res.Ports))
		for i, p := range res.Ports {
			ps[i] = strconv.Itoa(p)
		}
		cli.PrintKV(w, "Ports", strings.Join(ps, ", "))
		if res.USBFFSWarn != "" {
			cli.PrintWarning(w, res.USBFFSWarn, color)
		}
	})
}

// ELFCheckIssue describes one 16 KB ELF page alignment or ABI issue inside an APK.
type ELFCheckIssue struct {
	APK     string `json:"apk"`
	Entry   string `json:"entry"`
	Message string `json:"message"`
}

// APKELFReport summarizes the 16 KB ELF pre-check for one APK file.
type APKELFReport struct {
	APKPath       string          `json:"apk_path"`
	ABIs          []string        `json:"abis,omitempty"`
	NativeLibCnt  int             `json:"native_lib_count"`
	Aligned16K    bool            `json:"aligned_16k"`
	Issues        []ELFCheckIssue `json:"issues,omitempty"`
}

// SideloadResult is returned by `spacepro offline sideload`.
type SideloadResult struct {
	DryRun        bool           `json:"dry_run"`
	SplitAPK      bool           `json:"split_apk"`
	APKPaths      []string       `json:"apk_paths"`
	ELFCheckRan   bool           `json:"elf_check_ran"`
	ELFCheckOK    bool           `json:"elf_check_ok"`
	ELFReports    []APKELFReport `json:"elf_reports,omitempty"`
	Installed     bool           `json:"installed"`
	Command       []string       `json:"command"`
	InstallOutput string         `json:"install_output,omitempty"`
}

func newSideloadCmd(app *cli.App) *cobra.Command {
	var (
		skipELFCheck     bool
		allowDowngrade   bool
		grantPermissions bool
	)
	cmd := &cobra.Command{
		Use:   "sideload <apk-or-dir...>",
		Short: "Offline single or split-APK sideloading with built-in Android 16 16 KB ELF page-alignment pre-check",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			apks, cleanup, err := collectAPKInputs(args)
			if err != nil {
				return err
			}
			defer cleanup()

			res := SideloadResult{
				DryRun:      app.Options.DryRun,
				SplitAPK:    len(apks) > 1,
				APKPaths:    apks,
				ELFCheckRan: !skipELFCheck,
				ELFCheckOK:  true,
			}

			if !skipELFCheck {
				var allIssues []ELFCheckIssue
				for _, apkPath := range apks {
					rep, cerr := InspectAPK16KELF(apkPath)
					if cerr != nil {
						return cli.ValidationError("APK_INSPECT_FAILED", fmt.Sprintf("Failed to inspect APK %s: %v", apkPath, cerr))
					}
					res.ELFReports = append(res.ELFReports, rep)
					if !rep.Aligned16K {
						res.ELFCheckOK = false
						allIssues = append(allIssues, rep.Issues...)
					}
				}
				if !res.ELFCheckOK {
					return app.WriteFailedResult(cmd, nil, res, cli.ValidationError(
						"ELF_16K_CHECK_FAILED",
						fmt.Sprintf("16 KB ELF pre-check failed with %d issue(s): %s", len(allIssues), allIssues[0].Message),
					).WithRemediation("Rebuild arm64-v8a .so libs with NDK r27+ (-Wl,-z,max-page-size=16384) and useLegacyPackaging=false, or pass --skip-elf-check to override."), nil)
				}
			}

			installSub := "install"
			if len(apks) > 1 {
				installSub = "install-multiple"
			}
			adbArgs := []string{installSub, "-r"}
			if allowDowngrade {
				adbArgs = append(adbArgs, "-d")
			}
			if grantPermissions {
				adbArgs = append(adbArgs, "-g")
			}
			adbArgs = append(adbArgs, apks...)
			res.Command = append([]string{"adb"}, adbArgs...)

			var devInfo *cli.DeviceInfo
			if !app.Options.DryRun {
				client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
				if err != nil {
					return err
				}
				devInfo = adb.ToDeviceInfo(dev, "")
				app.SetLastDevice(devInfo)
				res.Command = append([]string{"adb"}, client.Args(adbArgs...)...)
				out, err := client.Run(ctx, adbArgs...)
				if err != nil {
					return cli.RuntimeError("ADB_SIDELOAD_FAILED", fmt.Sprintf("Offline sideload failed: %s %s", strings.TrimSpace(out.Stdout), strings.TrimSpace(out.Stderr)), err)
				}
				res.Installed = true
				res.InstallOutput = strings.TrimSpace(out.Stdout)
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				title := "Offline APK Sideload"
				if res.DryRun {
					title += " (Dry Run)"
				}
				cli.PrintHeader(w, title, color)
				cli.PrintKV(w, "Mode", fmt.Sprintf("split=%t (%d APK file(s))", res.SplitAPK, len(res.APKPaths)))
				cli.PrintKV(w, "16 KB ELF Pre-Check", fmt.Sprintf("ran=%t ok=%t", res.ELFCheckRan, res.ELFCheckOK))
				cli.PrintKV(w, "Command", strings.Join(res.Command, " "))
				if res.Installed {
					cli.PrintKV(w, "Result", cli.Badge("OK", color)+" "+res.InstallOutput)
				}
			})
		},
	}

	cmd.Flags().BoolVar(&skipELFCheck, "skip-elf-check", false, "Bypass built-in 16 KB ELF page-alignment pre-check")
	cmd.Flags().BoolVar(&allowDowngrade, "allow-downgrade", false, "Pass -d to adb install / install-multiple")
	cmd.Flags().BoolVar(&grantPermissions, "grant-permissions", false, "Pass -g to auto-grant runtime permissions")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func collectAPKInputs(inputs []string) ([]string, func(), error) {
	var apks []string
	var tempDirs []string
	cleanup := func() {
		for _, dir := range tempDirs {
			entries, _ := os.ReadDir(dir)
			for _, e := range entries {
				_ = os.Remove(filepath.Join(dir, e.Name()))
			}
			_ = os.Remove(dir)
		}
	}

	for _, raw := range inputs {
		abs, err := filepath.Abs(raw)
		if err != nil {
			cleanup()
			return nil, func() {}, cli.ValidationError("INVALID_PATH", fmt.Sprintf("Invalid path %q: %v", raw, err))
		}
		st, err := os.Stat(abs)
		if err != nil {
			cleanup()
			return nil, func() {}, cli.ValidationError("APK_NOT_FOUND", fmt.Sprintf("APK path not found: %s", abs))
		}
		if st.IsDir() {
			entries, rerr := os.ReadDir(abs)
			if rerr != nil {
				cleanup()
				return nil, func() {}, cli.ValidationError("DIR_READ_FAILED", fmt.Sprintf("Cannot read directory %s: %v", abs, rerr))
			}
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".apk") {
					apks = append(apks, filepath.Join(abs, e.Name()))
				}
			}
			continue
		}
		lower := strings.ToLower(abs)
		if strings.HasSuffix(lower, ".apks") || strings.HasSuffix(lower, ".xapk") {
			tmpDir, merr := os.MkdirTemp("", "spacepro-apks-*")
			if merr != nil {
				cleanup()
				return nil, func() {}, cli.RuntimeError("TEMP_DIR_FAILED", "Failed to create temp directory for split APKs.", merr)
			}
			tempDirs = append(tempDirs, tmpDir)
			zr, zerr := zip.OpenReader(abs)
			if zerr != nil {
				cleanup()
				return nil, func() {}, cli.ValidationError("APKS_ZIP_INVALID", fmt.Sprintf("Invalid split-APK bundle %s: %v", abs, zerr))
			}
			for _, f := range zr.File {
				if f.FileInfo().IsDir() || !strings.HasSuffix(strings.ToLower(f.Name), ".apk") {
					continue
				}
				rc, oerr := f.Open()
				if oerr != nil {
					_ = zr.Close()
					cleanup()
					return nil, func() {}, cli.RuntimeError("APKS_EXTRACT_FAILED", "Failed reading split APK entry.", oerr)
				}
				dst := filepath.Join(tmpDir, filepath.Base(f.Name))
				data, _ := io.ReadAll(rc)
				_ = rc.Close()
				if werr := os.WriteFile(dst, data, 0o600); werr != nil {
					_ = zr.Close()
					cleanup()
					return nil, func() {}, cli.RuntimeError("APKS_EXTRACT_FAILED", "Failed writing extracted split APK.", werr)
				}
				apks = append(apks, dst)
			}
			_ = zr.Close()
			continue
		}
		if strings.HasSuffix(lower, ".apk") {
			apks = append(apks, abs)
		} else {
			cleanup()
			return nil, func() {}, cli.ValidationError("UNSUPPORTED_FILE", fmt.Sprintf("Expected .apk, .apks, .xapk, or directory of APKs, got %s.", abs))
		}
	}
	sort.Strings(apks)
	if len(apks) == 0 {
		cleanup()
		return nil, func() {}, cli.ValidationError("NO_APKS_FOUND", "No .apk files found in the specified inputs.")
	}
	return apks, cleanup, nil
}

// InspectAPK16KELF inspects every native `lib/*/*.so` inside an APK for 64-bit arm64-v8a
// and Android 16 16 KB ELF PT_LOAD alignment (`p_align >= 0x4000`).
func InspectAPK16KELF(apkPath string) (APKELFReport, error) {
	zr, err := zip.OpenReader(apkPath)
	if err != nil {
		return APKELFReport{}, err
	}
	defer zr.Close()

	rep := APKELFReport{
		APKPath:    apkPath,
		Aligned16K: true,
	}
	abiSet := map[string]bool{}
	hasArm64 := false
	has32Bit := false

	for _, f := range zr.File {
		if !strings.HasPrefix(f.Name, "lib/") || !strings.HasSuffix(strings.ToLower(f.Name), ".so") {
			continue
		}
		parts := strings.Split(f.Name, "/")
		if len(parts) < 3 {
			continue
		}
		abi := parts[1]
		abiSet[abi] = true
		if abi == "arm64-v8a" {
			hasArm64 = true
		} else if abi == "armeabi-v7a" || abi == "armeabi" || abi == "x86" {
			has32Bit = true
		}
		rep.NativeLibCnt++

		if abi != "arm64-v8a" {
			continue
		}

		// Check ZIP uncompressed offset alignment when stored uncompressed (Android 16 mmap requirement).
		if f.Method == zip.Store {
			if off, oerr := f.DataOffset(); oerr == nil && off%16384 != 0 {
				rep.Aligned16K = false
				rep.Issues = append(rep.Issues, ELFCheckIssue{
					APK:     filepath.Base(apkPath),
					Entry:   f.Name,
					Message: fmt.Sprintf("%s stored uncompressed at ZIP offset %d (not 16 KB aligned; run zipalign -P 16 4)", f.Name, off),
				})
			}
		}

		rc, oerr := f.Open()
		if oerr != nil {
			continue
		}
		raw, rerr := io.ReadAll(io.LimitReader(rc, 64<<20))
		_ = rc.Close()
		if rerr != nil || len(raw) < 64 {
			continue
		}

		ef, eerr := elf.NewFile(bytes.NewReader(raw))
		if eerr != nil {
			rep.Aligned16K = false
			rep.Issues = append(rep.Issues, ELFCheckIssue{
				APK:     filepath.Base(apkPath),
				Entry:   f.Name,
				Message: fmt.Sprintf("%s is not a valid ELF binary: %v", f.Name, eerr),
			})
			continue
		}
		if ef.Class != elf.ELFCLASS64 || ef.Machine != elf.EM_AARCH64 {
			rep.Aligned16K = false
			rep.Issues = append(rep.Issues, ELFCheckIssue{
				APK:     filepath.Base(apkPath),
				Entry:   f.Name,
				Message: fmt.Sprintf("%s is not ELF64 AArch64 (class=%s machine=%s)", f.Name, ef.Class, ef.Machine),
			})
			continue
		}
		for idx, prog := range ef.Progs {
			if prog.Type != elf.PT_LOAD {
				continue
			}
			if prog.Align < 0x4000 || prog.Align%0x4000 != 0 {
				rep.Aligned16K = false
				rep.Issues = append(rep.Issues, ELFCheckIssue{
					APK:     filepath.Base(apkPath),
					Entry:   f.Name,
					Message: fmt.Sprintf("%s PT_LOAD#%d p_align=0x%x (< 0x4000 / 16 KB)", f.Name, idx, prog.Align),
				})
			}
		}
	}

	for abi := range abiSet {
		rep.ABIs = append(rep.ABIs, abi)
	}
	sort.Strings(rep.ABIs)

	if has32Bit && !hasArm64 {
		rep.Aligned16K = false
		rep.Issues = append(rep.Issues, ELFCheckIssue{
			APK:     filepath.Base(apkPath),
			Entry:   "lib/",
			Message: fmt.Sprintf("APK contains only 32-bit native ABIs (%v) and no arm64-v8a libraries (unsupported on Space Pro Android 16).", rep.ABIs),
		})
	}
	return rep, nil
}
