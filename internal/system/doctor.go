package system

import (
	"context"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// DoctorCheck represents one diagnostic check item in `spacepro doctor`.
type DoctorCheck struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Status      string         `json:"status"` // ok | warn | conflict | offline | skip
	Summary     string         `json:"summary"`
	Remediation string         `json:"remediation,omitempty"`
	Details     map[string]any `json:"details,omitempty"`
}

// DoctorReport is the structured payload returned by `spacepro doctor`.
type DoctorReport struct {
	HostOS    string        `json:"host_os"`
	HostArch  string        `json:"host_arch"`
	Devices   []adb.Device  `json:"devices"`
	Checks    []DoctorCheck `json:"checks"`
	Conflicts []string      `json:"conflicts,omitempty"`
	Summary   struct {
		OK       int `json:"ok"`
		Warn     int `json:"warn"`
		Conflict int `json:"conflict"`
		Offline  int `json:"offline"`
	} `json:"summary"`
}

// RegisterDoctorCommand registers the top-level `spacepro doctor` command.
func RegisterDoctorCommand(root *cobra.Command, app *cli.App) {
	var failOnConflict bool
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Run comprehensive PICO Space Pro connectivity, Wi-Fi band, toolchain, and conflict diagnostics",
		Long:  "Checks USB/Wi-Fi ADB transports, 2.4 vs 5/6GHz Wi-Fi band, pico-cli availability, PDC vs PICO Connect mutex conflict, FlClash vs Tailscale single-VPN coexistence, and Mac Watch/1Password readiness.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runDoctor(cmd, app, failOnConflict)
		},
	}
	cmd.Flags().BoolVar(&failOnConflict, "fail-on-conflict", false, "Return exit code 5 if any mutual-exclusion conflict is detected")
	cli.AnnotateReadOnly(cmd)
	root.AddCommand(cmd)
}

func runDoctor(cmd *cobra.Command, app *cli.App, failOnConflict bool) error {
	ctx := cmd.Context()
	report := DoctorReport{
		HostOS:   runtime.GOOS,
		HostArch: runtime.GOARCH,
		Devices:  []adb.Device{},
		Checks:   []DoctorCheck{},
	}

	adbClient := adb.NewClient(app.Runner, app.DeviceSerial())
	var activeClient *adb.Client
	var activeDev adb.Device
	var activeLANIP string

	// 1. USB / Wi-Fi ADB Check
	if !adbClient.Available() {
		report.Checks = append(report.Checks, DoctorCheck{
			ID:          "adb_transport",
			Title:       "ADB Transport (USB / Wi-Fi)",
			Status:      "offline",
			Summary:     "adb binary not found in PATH",
			Remediation: "Install Android platform-tools (`brew install android-platform-tools`).",
		})
	} else {
		devices, err := adbClient.Devices(ctx)
		if err != nil {
			report.Checks = append(report.Checks, DoctorCheck{
				ID:          "adb_transport",
				Title:       "ADB Transport (USB / Wi-Fi)",
				Status:      "offline",
				Summary:     fmt.Sprintf("adb devices failed: %v", err),
				Remediation: "Run `adb start-server` and reconnect PICO Space Pro.",
			})
		} else {
			report.Devices = devices
			usbCount, wifiCount, unauthCount := 0, 0, 0
			for _, d := range devices {
				if d.State == "unauthorized" {
					unauthCount++
				} else if d.State == "device" {
					if d.Transport == "wifi" {
						wifiCount++
					} else {
						usbCount++
					}
				}
			}
			for _, d := range devices {
				if d.Transport == "wifi" && d.State == "offline" {
					report.Checks = append(report.Checks, DoctorCheck{ID: "wireless_tunnel_offline", Title: "Wireless ADB tunnel", Status: "offline", Summary: "A wireless ADB transport is listed as offline.", Remediation: "Check the wireless bridge with spacepro wireless doctor, then run spacepro wireless watch --confirm (select --device for a custom endpoint)."})
					break
				}
			}
			dev, rerr := adbClient.ResolveDeviceFromList(devices)
			resolved := adbClient.WithSerial(dev.Serial)
			if rerr == nil {
				activeClient = resolved
				activeDev = dev
				report.Checks = append(report.Checks, DoctorCheck{
					ID:      "adb_transport",
					Title:   "ADB Transport (USB / Wi-Fi)",
					Status:  "ok",
					Summary: fmt.Sprintf("Connected via %s (%d USB, %d Wi-Fi online)", dev.Transport, usbCount, wifiCount),
					Details: map[string]any{
						"active_transport": dev.Transport,
						"usb_online":       usbCount,
						"wifi_online":      wifiCount,
						"unauthorized":     unauthCount,
					},
				})
			} else if unauthCount > 0 {
				report.Checks = append(report.Checks, DoctorCheck{
					ID:          "adb_transport",
					Title:       "ADB Transport (USB / Wi-Fi)",
					Status:      "warn",
					Summary:     fmt.Sprintf("%d unauthorized ADB device(s); accept debugging dialog on headset", unauthCount),
					Remediation: "Put on PICO Space Pro and approve the 'Allow USB/Wireless debugging' prompt.",
				})
			} else {
				report.Checks = append(report.Checks, DoctorCheck{
					ID:          "adb_transport",
					Title:       "ADB Transport (USB / Wi-Fi)",
					Status:      "offline",
					Summary:     "No online ADB headset detected",
					Remediation: "Connect via USB-C for 3s and run `spacepro wireless bootstrap`, or run `adb connect <headset-ip>:5555`.",
				})
			}
		}
	}

	if activeClient != nil {
		state, err := activeClient.Wakefulness(ctx)
		check := DoctorCheck{ID: "screenshot_wakefulness", Title: "Screenshot readiness", Status: "ok", Summary: "Headset is awake."}
		if err != nil {
			check.Status = "warn"
			check.Summary = "Could not determine mWakefulness."
		} else if state != "Awake" {
			check.Status = "warn"
			check.Summary = "Headset is " + state + "; screencap may return failure text."
			check.Remediation = "Wear the headset and run spacepro xr wake-shot --confirm to wake it and verify the PNG."
		}
		report.Checks = append(report.Checks, check)
	}

	// 2. 2.4GHz vs 5/6GHz Wi-Fi Band Check
	if activeClient != nil {
		ws, err := activeClient.WiFiStatus(ctx)
		if err != nil {
			report.Checks = append(report.Checks, DoctorCheck{
				ID:      "wifi_band",
				Title:   "Wi-Fi Band (5/6GHz vs 2.4GHz)",
				Status:  "warn",
				Summary: fmt.Sprintf("Unable to read headset Wi-Fi status: %v", err),
			})
		} else {
			activeLANIP = ws.IPv4
			switch {
			case !ws.Connected || ws.IPv4 == "":
				report.Checks = append(report.Checks, DoctorCheck{
					ID:          "wifi_band",
					Title:       "Wi-Fi Band (5/6GHz vs 2.4GHz)",
					Status:      "warn",
					Summary:     "Headset wlan0 has no IPv4 address",
					Remediation: "Connect PICO Space Pro to a 5GHz or 6GHz SSID for untethered SSH/FLV/streaming.",
				})
			case ws.Band == "2.4GHz":
				report.Checks = append(report.Checks, DoctorCheck{
					ID:          "wifi_band",
					Title:       "Wi-Fi Band (5/6GHz vs 2.4GHz)",
					Status:      "warn",
					Summary:     fmt.Sprintf("Headset is on 2.4GHz (%d MHz, %d Mbps) — bottleneck for 4K FLV & multi-screen streaming", ws.FrequencyMHz, ws.LinkSpeedMbps),
					Remediation: "Lock PICO Space Pro to a dedicated 5GHz or 6GHz SSID (disable dual-band steering for the headset).",
					Details: map[string]any{
						"band":            ws.Band,
						"frequency_mhz":   ws.FrequencyMHz,
						"link_speed_mbps": ws.LinkSpeedMbps,
						"ipv4":            ws.IPv4,
					},
				})
			case ws.Band == "5GHz" || ws.Band == "6GHz":
				report.Checks = append(report.Checks, DoctorCheck{
					ID:      "wifi_band",
					Title:   "Wi-Fi Band (5/6GHz vs 2.4GHz)",
					Status:  "ok",
					Summary: fmt.Sprintf("Connected on %s (%d MHz, %d Mbps)", ws.Band, ws.FrequencyMHz, ws.LinkSpeedMbps),
					Details: map[string]any{
						"band":            ws.Band,
						"frequency_mhz":   ws.FrequencyMHz,
						"link_speed_mbps": ws.LinkSpeedMbps,
						"ipv4":            ws.IPv4,
					},
				})
			default:
				report.Checks = append(report.Checks, DoctorCheck{
					ID:      "wifi_band",
					Title:   "Wi-Fi Band (5/6GHz vs 2.4GHz)",
					Status:  "ok",
					Summary: fmt.Sprintf("Wi-Fi connected (band=%s, speed=%d Mbps)", ws.Band, ws.LinkSpeedMbps),
					Details: map[string]any{
						"band":            ws.Band,
						"frequency_mhz":   ws.FrequencyMHz,
						"link_speed_mbps": ws.LinkSpeedMbps,
						"ipv4":            ws.IPv4,
					},
				})
			}
		}
	} else {
		report.Checks = append(report.Checks, DoctorCheck{
			ID:      "wifi_band",
			Title:   "Wi-Fi Band (5/6GHz vs 2.4GHz)",
			Status:  "skip",
			Summary: "Skipped because no ADB headset is online",
		})
	}

	// 3. @picoxr/pico-cli Check
	if path, err := app.Runner.LookPath("pico-cli"); err != nil {
		report.Checks = append(report.Checks, DoctorCheck{
			ID:          "pico_cli",
			Title:       "@picoxr/pico-cli Toolchain",
			Status:      "warn",
			Summary:     "pico-cli not found in PATH",
			Remediation: "Install via `npm install -g @picoxr/pico-cli` to unlock 294 App Functions, spatial capture, and Perfetto wrappers.",
		})
	} else {
		verRes, _ := app.Runner.Run(ctx, "pico-cli", "--version")
		ver := strings.TrimSpace(verRes.Stdout)
		if ver == "" {
			ver = "installed"
		}
		report.Checks = append(report.Checks, DoctorCheck{
			ID:      "pico_cli",
			Title:   "@picoxr/pico-cli Toolchain",
			Status:  "ok",
			Summary: fmt.Sprintf("pico-cli ready (%s)", ver),
			Details: map[string]any{"path": path, "version": ver},
		})
	}

	// 4. PDC vs PICO Connect Mutex Conflict Check
	pdcHostActive, picoConnectHostActive := detectHostStreamingProcesses(ctx, app.Runner)
	psServerDeviceActive, devHubDeviceActive := false, false
	if activeClient != nil {
		psOut, _ := activeClient.Shell(ctx, `ps -A -o name 2>/dev/null | grep -E 'ps_server|picostreamassistant|developerhubservice' || true`)
		psServerDeviceActive = strings.Contains(psOut, "ps_server") || strings.Contains(psOut, "picostreamassistant")
		devHubDeviceActive = strings.Contains(psOut, "developerhubservice")
	}
	if pdcHostActive && (picoConnectHostActive || psServerDeviceActive) {
		report.Conflicts = append(report.Conflicts, "pdc_vs_pico_connect")
		report.Checks = append(report.Checks, DoctorCheck{
			ID:          "pdc_pico_connect_mutex",
			Title:       "PDC vs PICO Connect Conflict Guard",
			Status:      "conflict",
			Summary:     "PICO Developer Center (PDC) and PICO Connect (ps_server) are BOTH active — mutually exclusive streaming handles!",
			Remediation: "Quit PICO Developer Center while streaming desktop via PICO Connect (never kill PICO Connect if you are actively viewing your Mac inside the headset).",
			Details: map[string]any{
				"pdc_host_active":          pdcHostActive,
				"pico_connect_host_active": picoConnectHostActive,
				"device_ps_server_active":  psServerDeviceActive,
				"device_devhub_active":     devHubDeviceActive,
			},
		})
	} else {
		stateMsg := "No PDC / PICO Connect conflict detected"
		if picoConnectHostActive || psServerDeviceActive {
			stateMsg = "PICO Connect active (do not launch PDC screen-cast concurrently)"
		} else if pdcHostActive {
			stateMsg = "PICO Developer Center active (PICO Connect idle)"
		}
		report.Checks = append(report.Checks, DoctorCheck{
			ID:      "pdc_pico_connect_mutex",
			Title:   "PDC vs PICO Connect Conflict Guard",
			Status:  "ok",
			Summary: stateMsg,
			Details: map[string]any{
				"pdc_host_active":          pdcHostActive,
				"pico_connect_host_active": picoConnectHostActive,
				"device_ps_server_active":  psServerDeviceActive,
				"device_devhub_active":     devHubDeviceActive,
			},
		})
	}

	// 5. FlClash vs Tailscale Single-VpnService Check
	if activeClient != nil {
		vpnOut, _ := activeClient.Shell(ctx, `
			pm list packages 2>/dev/null | grep -E 'com\.follow\.clash|com\.tailscale\.ipn' || true
			echo "---PROC---"
			ps -A -o name 2>/dev/null | grep -E 'com\.follow\.clash|com\.tailscale\.ipn|tailcat|spacepro-sshd' || true
			echo "---TUN---"
			ip link show 2>/dev/null | grep -E 'tun[0-9]|utun' || true
		`)
		hasFlClashPkg, hasTailscalePkg := false, false
		flclashProc, tailscaleProc, tailcatProc, sshdProc := false, false, false, false
		tunActive := false
		section := "pkg"
		for _, line := range strings.Split(vpnOut, "\n") {
			l := strings.TrimSpace(line)
			switch l {
			case "---PROC---":
				section = "proc"
				continue
			case "---TUN---":
				section = "tun"
				continue
			}
			switch section {
			case "pkg":
				if strings.Contains(l, "com.follow.clash") {
					hasFlClashPkg = true
				}
				if strings.Contains(l, "com.tailscale.ipn") {
					hasTailscalePkg = true
				}
			case "proc":
				if strings.Contains(l, "com.follow.clash") {
					flclashProc = true
				}
				if strings.Contains(l, "com.tailscale.ipn") {
					tailscaleProc = true
				}
				if strings.Contains(l, "tailcat") {
					tailcatProc = true
				}
				if strings.Contains(l, "spacepro-sshd") {
					sshdProc = true
				}
			case "tun":
				if l != "" {
					tunActive = true
				}
			}
		}

		if flclashProc && tailscaleProc {
			report.Conflicts = append(report.Conflicts, "flclash_vs_tailscale_vpn")
			report.Checks = append(report.Checks, DoctorCheck{
				ID:          "vpn_coexistence",
				Title:       "FlClash vs Tailscale Single-VPN Check",
				Status:      "conflict",
				Summary:     "Both FlClash (com.follow.clash) and Tailscale (com.tailscale.ipn) are running — Android only allows one active VpnService TUN!",
				Remediation: "Keep FlClash TUN active for proxy routing and use rootless `spacepro-sshd` + `tailcat` (`spacepro wireless bootstrap`) for encrypted remote access without VpnService conflict.",
				Details: map[string]any{
					"flclash_installed":   hasFlClashPkg,
					"tailscale_installed": hasTailscalePkg,
					"flclash_running":     flclashProc,
					"tailscale_running":   tailscaleProc,
					"tailcat_running":     tailcatProc,
					"sshd_running":        sshdProc,
					"tun_active":          tunActive,
				},
			})
		} else {
			status := "ok"
			summary := "Single-VPN boundary clean"
			if hasFlClashPkg && hasTailscalePkg {
				status = "warn"
				summary = "Both FlClash and Tailscale APKs installed — only enable one VpnService at a time (use rootless tailcat alongside FlClash)"
			} else if tailcatProc || sshdProc {
				summary = fmt.Sprintf("Rootless listeners active (sshd=%t, tailcat=%t, tun=%t)", sshdProc, tailcatProc, tunActive)
			}
			report.Checks = append(report.Checks, DoctorCheck{
				ID:      "vpn_coexistence",
				Title:   "FlClash vs Tailscale Single-VPN Check",
				Status:  status,
				Summary: summary,
				Details: map[string]any{
					"flclash_installed":   hasFlClashPkg,
					"tailscale_installed": hasTailscalePkg,
					"flclash_running":     flclashProc,
					"tailscale_running":   tailscaleProc,
					"tailcat_running":     tailcatProc,
					"sshd_running":        sshdProc,
					"tun_active":          tunActive,
				},
			})
		}
	} else {
		report.Checks = append(report.Checks, DoctorCheck{
			ID:      "vpn_coexistence",
			Title:   "FlClash vs Tailscale Single-VPN Check",
			Status:  "skip",
			Summary: "Skipped because no ADB headset is online",
		})
	}

	// 6. Mac Apple Watch / 1Password Readiness Summary (strictly read-only, zero privileged prompts)
	report.Checks = append(report.Checks, checkMacWatch1PReadiness(app.Runner))

	for _, c := range report.Checks {
		switch c.Status {
		case "ok":
			report.Summary.OK++
		case "warn":
			report.Summary.Warn++
		case "conflict":
			report.Summary.Conflict++
		case "offline":
			report.Summary.Offline++
		}
	}

	devInfo := adb.ToDeviceInfo(activeDev, activeLANIP)
	app.SetLastDevice(devInfo)

	if failOnConflict && len(report.Conflicts) > 0 {
		return cli.ConflictError(
			"DOCTOR_CONFLICT_DETECTED",
			fmt.Sprintf("Detected %d active environment conflict(s): %s", len(report.Conflicts), strings.Join(report.Conflicts, ", ")),
			"Resolve the reported conflicts before running streaming or VPN-sensitive commands.",
			"spacepro doctor --json",
		)
	}

	return app.WriteResult(cmd, devInfo, report, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "PICO Space Pro Doctor", color)
		rows := make([][]string, 0, len(report.Checks))
		for _, c := range report.Checks {
			rows = append(rows, []string{cli.Badge(c.Status, color), c.Title, app.Redact(c.Summary)})
		}
		cli.PrintTable(w, []string{"STATUS", "CHECK", "SUMMARY"}, rows)
		for _, c := range report.Checks {
			if c.Remediation != "" && (c.Status == "warn" || c.Status == "conflict" || c.Status == "offline") {
				cli.PrintHint(w, fmt.Sprintf("[%s] %s", c.ID, c.Remediation), color)
			}
		}
	})
}

func detectHostStreamingProcesses(ctx context.Context, runner cli.CommandRunner) (pdcActive bool, picoConnectActive bool) {
	res, err := runner.Run(ctx, "ps", "-axo", "comm")
	if err != nil {
		return false, false
	}
	for _, line := range strings.Split(res.Stdout, "\n") {
		low := strings.ToLower(strings.TrimSpace(line))
		if low == "" {
			continue
		}
		if strings.Contains(low, "pico developer center") || strings.Contains(low, "picodevelopercenter") {
			pdcActive = true
		}
		if strings.Contains(low, "pico connect") || strings.Contains(low, "picoconnect") || strings.Contains(low, "ps_server") {
			picoConnectActive = true
		}
	}
	return pdcActive, picoConnectActive
}

func checkMacWatch1PReadiness(runner cli.CommandRunner) DoctorCheck {
	if runtime.GOOS != "darwin" {
		return DoctorCheck{
			ID:      "mac_watch_1p",
			Title:   "Mac Watch & 1Password Readiness",
			Status:  "skip",
			Summary: fmt.Sprintf("Host OS is %s (Apple Watch/1Password macOS checks apply to darwin hosts)", runtime.GOOS),
		}
	}

	_, opErr := runner.LookPath("op")
	_, caffErr := runner.LookPath("caffeinate")
	pamContent, pamErr := os.ReadFile("/etc/pam.d/sudo_local")
	hasPamTID := pamErr == nil && (strings.Contains(string(pamContent), "pam_tid.so") || strings.Contains(string(pamContent), "pam_watchid"))

	readyParts := []string{}
	missingParts := []string{}
	if opErr == nil {
		readyParts = append(readyParts, "op CLI")
	} else {
		missingParts = append(missingParts, "1Password CLI (`op`)")
	}
	if caffErr == nil {
		readyParts = append(readyParts, "caffeinate")
	}
	if hasPamTID {
		readyParts = append(readyParts, "/etc/pam.d/sudo_local Touch/Watch ID")
	} else {
		missingParts = append(missingParts, "/etc/pam.d/sudo_local (pam_tid.so)")
	}

	status := "ok"
	if len(missingParts) > 0 {
		status = "warn"
	}
	summary := fmt.Sprintf("Ready: [%s]", strings.Join(readyParts, ", "))
	if len(missingParts) > 0 {
		summary += fmt.Sprintf("; Optional missing: [%s]", strings.Join(missingParts, ", "))
	}
	return DoctorCheck{
		ID:          "mac_watch_1p",
		Title:       "Mac Watch & 1Password Readiness",
		Status:      status,
		Summary:     summary,
		Remediation: "Run `spacepro mac watch-check` for detailed Apple Watch Auto Unlock, 1Password CLI/SSH Agent, and sudo_local audit.",
		Details: map[string]any{
			"op_cli_installed":     opErr == nil,
			"caffeinate_installed": caffErr == nil,
			"sudo_local_pam_tid":   hasPamTID,
		},
	}
}
