package system

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// RootCheckResult is the read-only payload for `spacepro system root-check`.
type RootCheckResult struct {
	Model                   string   `json:"model"`
	BuildType               string   `json:"build_type"`
	Debuggable              string   `json:"debuggable"`
	SELinux                 string   `json:"selinux"`
	Kernel                  string   `json:"kernel"`
	ActiveSlot              string   `json:"active_slot"`
	BootloaderLocked        bool     `json:"bootloader_locked"`
	FlashLockedProp         string   `json:"ro_boot_flash_locked"`
	VerifiedBootState       string   `json:"ro_boot_verifiedbootstate"`
	VBMetaDeviceState       string   `json:"ro_boot_vbmeta_device_state"`
	OEMUnlockSupported      string   `json:"ro_oem_unlock_supported,omitempty"`
	OEMUnlockAllowed        string   `json:"sys_oem_unlock_allowed,omitempty"`
	HypervisorVersion       string   `json:"hypervisor_version,omitempty"`
	ProtectedVMSupported    string   `json:"protected_vm_supported,omitempty"`
	AVFVMInfo               string   `json:"avf_vm_info,omitempty"`
	DisabledVirtPackages    []string `json:"disabled_virt_packages,omitempty"`
	BootPartitions          []string `json:"boot_partitions,omitempty"`
	Verdict                 string   `json:"verdict"` // locked_retail | unlocked
	RootlessRecommendation  string   `json:"rootless_recommendation"`
}

func newRootCheckCmd(app *cli.App) *cobra.Command {
	var requireUnlocked bool
	cmd := &cobra.Command{
		Use:   "root-check",
		Short: "Read-only audit of bootloader lock, vbmeta/AVB, SELinux, and Android 16 Gunyah AVF",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			props, err := client.GetProps(ctx,
				"ro.product.model",
				"ro.build.type",
				"ro.debuggable",
				"ro.boot.slot_suffix",
				"ro.boot.flash.locked",
				"ro.boot.verifiedbootstate",
				"ro.boot.vbmeta.device_state",
				"ro.oem_unlock_supported",
				"sys.oem_unlock_allowed",
				"ro.boot.hypervisor.version",
				"ro.boot.hypervisor.protected_vm.supported",
			)
			if err != nil {
				return err
			}

			selinux, _ := client.Shell(ctx, "getenforce 2>/dev/null || echo unknown")
			kernel, _ := client.Shell(ctx, "uname -rm 2>/dev/null || true")
			vmInfo, _ := client.Shell(ctx, "/apex/com.android.virt/bin/vm info 2>&1 || true")
			virtPkgs, _ := client.Shell(ctx, `pm list packages -d 2>/dev/null | grep -iE 'virtualization|terminal' || true`)
			partsOut, _ := client.Shell(ctx, `ls -1 /dev/block/by-name/*boot* /dev/block/by-name/*vbmeta* 2>/dev/null || true`)

			unlocked := props["ro.boot.flash.locked"] == "0" && strings.EqualFold(props["ro.boot.verifiedbootstate"], "orange")
			verdict := "locked_retail"
			if unlocked {
				verdict = "unlocked"
			}

			res := RootCheckResult{
				Model:                  props["ro.product.model"],
				BuildType:              props["ro.build.type"],
				Debuggable:             props["ro.debuggable"],
				SELinux:                strings.TrimSpace(selinux),
				Kernel:                 strings.TrimSpace(kernel),
				ActiveSlot:             props["ro.boot.slot_suffix"],
				BootloaderLocked:       !unlocked,
				FlashLockedProp:        props["ro.boot.flash.locked"],
				VerifiedBootState:      props["ro.boot.verifiedbootstate"],
				VBMetaDeviceState:      props["ro.boot.vbmeta.device_state"],
				OEMUnlockSupported:     props["ro.oem_unlock_supported"],
				OEMUnlockAllowed:       props["sys.oem_unlock_allowed"],
				HypervisorVersion:      props["ro.boot.hypervisor.version"],
				ProtectedVMSupported:   props["ro.boot.hypervisor.protected_vm.supported"],
				AVFVMInfo:              strings.TrimSpace(vmInfo),
				DisabledVirtPackages:   splitLines(virtPkgs),
				BootPartitions:         splitLines(partsOut),
				Verdict:                verdict,
				RootlessRecommendation: "Locked retail builds reset on Microdroid pVM watchdog; use rootless /data/local/tmp spacepro-sshd + tailcat (`spacepro wireless bootstrap`).",
			}

			if requireUnlocked && res.BootloaderLocked {
				return cli.LockedRetailError(
					"BOOTLOADER_LOCKED_RETAIL",
					fmt.Sprintf("Device is a locked retail build (ro.boot.flash.locked=%s, verifiedbootstate=%s, ro.debuggable=%s).",
						res.FlashLockedProp, res.VerifiedBootState, res.Debuggable),
					res.RootlessRecommendation,
					"spacepro wireless bootstrap --dry-run",
				)
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Bootloader, SELinux & AVF Audit (Read-Only)", color)
				badge := "LOCKED"
				if !res.BootloaderLocked {
					badge = "OK"
				}
				cli.PrintKV(w, "Verdict", cli.Badge(badge, color)+" "+res.Verdict)
				cli.PrintKV(w, "Model / Kernel", fmt.Sprintf("%s | %s", res.Model, res.Kernel))
				cli.PrintKV(w, "Build / SELinux", fmt.Sprintf("type=%s debuggable=%s selinux=%s", res.BuildType, res.Debuggable, res.SELinux))
				cli.PrintKV(w, "Verified Boot", fmt.Sprintf("flash.locked=%s state=%s vbmeta=%s slot=%s",
					res.FlashLockedProp, res.VerifiedBootState, res.VBMetaDeviceState, res.ActiveSlot))
				cli.PrintKV(w, "AVF / Hypervisor", fmt.Sprintf("version=%s protected_vm=%s", res.HypervisorVersion, res.ProtectedVMSupported))
				if len(res.DisabledVirtPackages) > 0 {
					cli.PrintKV(w, "Disabled Virt Apps", strings.Join(res.DisabledVirtPackages, ", "))
				}
				cli.PrintHint(w, res.RootlessRecommendation, color)
			})
		},
	}

	cmd.Flags().BoolVar(&requireUnlocked, "require-unlocked", false, "Return exit code 6 (locked_retail) if bootloader is locked")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// CameraSensorEntry describes one physical/virtual sensor entry parsed from `SensorTest getcaminfo`.
type CameraSensorEntry struct {
	ModuleID   string `json:"module_id"`
	Format     string `json:"format"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Rotation   int    `json:"rotation"`
	SensorName string `json:"sensor_name"`
	Role       string `json:"role"` // slam_6dof | eye_tracking | rgb_vst | dtof | dp_in | other
}

// DisplaySummary captures refresh rate, HDR capabilities, and wide-color support.
type DisplaySummary struct {
	RenderFrameRateHz float64  `json:"render_frame_rate_hz,omitempty"`
	WideColor         bool     `json:"wide_color"`
	HDRTypes          []string `json:"hdr_types,omitempty"`
	HDRSDRRatio       float64  `json:"hdr_sdr_ratio,omitempty"`
	ModeGroups        []string `json:"mode_groups,omitempty"`
}

// SensorsResult is the structured payload for `spacepro system sensors`.
type SensorsResult struct {
	TotalStreams int                 `json:"total_streams"`
	RoleCounts   map[string]int      `json:"role_counts"`
	Cameras      []CameraSensorEntry `json:"cameras"`
	Display      DisplaySummary      `json:"display"`
	IMUTest      string              `json:"imu_test,omitempty"`
}

var (
	reSensorLine = regexp.MustCompile(`info:\s*(\d+),\s*([^,]+),\s*(\d+),\s*(\d+),\s*(\d+),\s*([^,\s]+)`)
	reFrameRate  = regexp.MustCompile(`renderFrameRate\s+([0-9.]+)`)
	reHDRRatio   = regexp.MustCompile(`hdrSdrRatio\s+([0-9.]+)`)
	reHDRTypes   = regexp.MustCompile(`mSupportedHdrTypes=\[([0-9,\s]+)\]`)
	reResolution = regexp.MustCompile(`resolution=(\d+x\d+)`)
)

func newSensorsCmd(app *cli.App) *cobra.Command {
	var runIMU bool
	cmd := &cobra.Command{
		Use:   "sensors",
		Short: "Safe read-only probe of 12 cameras + 1 dToF (`SensorTest getcaminfo`), HDR, and 72-90Hz display modes",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			camRaw, _ := client.Shell(ctx, `/system_ext/bin/SensorTest getcaminfo 2>/dev/null || true`)
			dispRaw, _ := client.Shell(ctx, `dumpsys display 2>/dev/null | grep -m1 'DisplayDeviceInfo{' || true`)
			sfRaw, _ := client.Shell(ctx, `dumpsys SurfaceFlinger 2>/dev/null | grep -E 'Device supports wide color:|resolution=' | head -n 40 || true`)

			cameras, roleCounts := parseSensorTestCamInfo(camRaw)
			dispSummary := parseDisplaySummary(dispRaw, sfRaw)

			res := SensorsResult{
				TotalStreams: len(cameras),
				RoleCounts:   roleCounts,
				Cameras:      cameras,
				Display:      dispSummary,
			}

			if runIMU {
				imuOut, _ := client.Shell(ctx, `/system_ext/bin/SensorTest headimu 1 2>/dev/null || true`)
				res.IMUTest = strings.TrimSpace(imuOut)
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Space Pro Sensors & Display (Safe Read-Only)", color)
				cli.PrintKV(w, "Sensor Streams", fmt.Sprintf("%d total (slam=%d, eye=%d, rgb_vst=%d, dtof=%d, dp_in=%d)",
					res.TotalStreams,
					res.RoleCounts["slam_6dof"],
					res.RoleCounts["eye_tracking"],
					res.RoleCounts["rgb_vst"],
					res.RoleCounts["dtof"],
					res.RoleCounts["dp_in"],
				))
				cli.PrintKV(w, "Render Frame Rate", fmt.Sprintf("%.2f Hz (wide_color=%t, hdr_sdr_ratio=%.1f)",
					res.Display.RenderFrameRateHz, res.Display.WideColor, res.Display.HDRSDRRatio))
				if len(res.Display.HDRTypes) > 0 {
					cli.PrintKV(w, "HDR Capabilities", strings.Join(res.Display.HDRTypes, ", "))
				}
				if len(res.Display.ModeGroups) > 0 {
					cli.PrintKV(w, "Display Mode Groups", strings.Join(res.Display.ModeGroups, ", "))
				}
				if res.IMUTest != "" {
					cli.PrintKV(w, "Head IMU 1s Test", res.IMUTest)
				}
			})
		},
	}
	cmd.Flags().BoolVar(&runIMU, "imu", false, "Also run safe 1-second `SensorTest headimu 1` check")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func parseSensorTestCamInfo(raw string) ([]CameraSensorEntry, map[string]int) {
	roleCounts := map[string]int{
		"slam_6dof":    0,
		"eye_tracking": 0,
		"rgb_vst":      0,
		"dtof":         0,
		"dp_in":        0,
		"other":        0,
	}
	var out []CameraSensorEntry
	for _, line := range strings.Split(raw, "\n") {
		m := reSensorLine.FindStringSubmatch(line)
		if len(m) < 7 {
			continue
		}
		w, _ := strconv.Atoi(m[3])
		h, _ := strconv.Atoi(m[4])
		rot, _ := strconv.Atoi(m[5])
		sensor := strings.TrimSpace(m[6])
		role := classifySensorRole(m[1], sensor)
		roleCounts[role]++
		out = append(out, CameraSensorEntry{
			ModuleID:   m[1],
			Format:     strings.TrimSpace(m[2]),
			Width:      w,
			Height:     h,
			Rotation:   rot,
			SensorName: sensor,
			Role:       role,
		})
	}
	return out, roleCounts
}

func classifySensorRole(modID, sensor string) string {
	u := strings.ToUpper(sensor)
	switch {
	case modID == "2097152" || modID == "4194304" || strings.Contains(u, "DP_IN"):
		return "dp_in"
	case modID == "256" || strings.Contains(u, "IMX611") || strings.Contains(u, "TOF"):
		return "dtof"
	case strings.Contains(u, "OV02C1B") || strings.HasPrefix(u, "ET_"):
		return "eye_tracking"
	case strings.Contains(u, "OG0VE1B") || strings.Contains(u, "OG01A1B") || strings.Contains(u, "SIXDOF"):
		return "slam_6dof"
	case modID == "16" || modID == "32" || modID == "48" || strings.Contains(u, "RGB"):
		return "rgb_vst"
	default:
		return "other"
	}
}

func parseDisplaySummary(dispRaw, sfRaw string) DisplaySummary {
	ds := DisplaySummary{}
	if m := reFrameRate.FindStringSubmatch(dispRaw); len(m) == 2 {
		ds.RenderFrameRateHz, _ = strconv.ParseFloat(m[1], 64)
	}
	if m := reHDRRatio.FindStringSubmatch(dispRaw); len(m) == 2 {
		ds.HDRSDRRatio, _ = strconv.ParseFloat(m[1], 64)
	}
	if m := reHDRTypes.FindStringSubmatch(dispRaw); len(m) == 2 {
		for _, tok := range strings.Split(m[1], ",") {
			switch strings.TrimSpace(tok) {
			case "1":
				ds.HDRTypes = append(ds.HDRTypes, "Dolby Vision")
			case "2":
				ds.HDRTypes = append(ds.HDRTypes, "HDR10")
			case "3":
				ds.HDRTypes = append(ds.HDRTypes, "HLG")
			case "4":
				ds.HDRTypes = append(ds.HDRTypes, "HDR10+")
			}
		}
	}
	if strings.Contains(sfRaw, "Device supports wide color: 1") {
		ds.WideColor = true
	}
	seenRes := map[string]bool{}
	for _, m := range reResolution.FindAllStringSubmatch(sfRaw, -1) {
		if len(m) == 2 && !seenRes[m[1]] {
			seenRes[m[1]] = true
			ds.ModeGroups = append(ds.ModeGroups, m[1])
		}
	}
	return ds
}

func splitLines(s string) []string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		if t := strings.TrimSpace(line); t != "" {
			out = append(out, t)
		}
	}
	return out
}
