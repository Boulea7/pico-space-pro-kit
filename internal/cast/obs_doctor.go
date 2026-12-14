package cast

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// RunOBSDoctor executes the read-only OBS / cast mutex diagnostics. It is
// shared by `spacepro cast obs-doctor` and the `cast accept` orchestrator so
// both report the same evidence contract.
func RunOBSDoctor(ctx context.Context, app *cli.App, hooks Hooks, host string, remotePort int) (*OBSDoctorReport, *cli.DeviceInfo) {
	obsDir := hooks.obsConfigDir()
	report := OBSDoctorReport{
		Status:                "ok",
		OBSConfigDir:          obsDir,
		SetVideoSettingsGuard: "ENFORCED: Never call obs-websocket SetVideoSettings on OBS 33.0.3 macOS (triggers Qt QBasicTimer::start crash). Edit profile basic.ini while OBS is closed.",
	}
	var devInfo *cli.DeviceInfo

	// 1. Check OBS .sentinel crash-recovery lock files.
	sentinelDir := obsDir + "/.sentinel"
	if entries, err := hooks.readDir(sentinelDir); err == nil {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "run_") {
				report.SentinelLocks = append(report.SentinelLocks, e.Name())
			}
		}
	}

	// 2. Inspect host processes for OBS, PDC, and PICO Connect / ps_server.
	psOut := ""
	if res, err := app.Runner.Run(ctx, "ps", "-eo", "pid,comm,args"); err == nil {
		psOut = res.Stdout
	}
	lowerPS := strings.ToLower(psOut)
	report.OBSRunning = strings.Contains(lowerPS, "obs.app") || strings.Contains(lowerPS, "/obs ") || strings.Contains(lowerPS, "obs-studio")
	report.PDCRunning = strings.Contains(lowerPS, "pico developer center") || strings.Contains(lowerPS, "picodevelopercenter")
	report.PICOConnectRunning = strings.Contains(lowerPS, "pico connect") || strings.Contains(lowerPS, "ps_server")

	if len(report.SentinelLocks) > 0 && !report.OBSRunning {
		report.Checks = append(report.Checks, DoctorCheck{
			Name:        "obs_sentinel_locks",
			Status:      "conflict",
			Summary:     fmt.Sprintf("Stale OBS .sentinel lock(s) found while OBS is not running: %s", strings.Join(report.SentinelLocks, ", ")),
			Remediation: fmt.Sprintf("Remove stale files under %s before launching OBS (OBS 33.0.3 ignores --disable-shutdown-check).", sentinelDir),
		})
		report.Status = "conflict"
	} else if len(report.SentinelLocks) > 0 && report.OBSRunning {
		report.Checks = append(report.Checks, DoctorCheck{
			Name:    "obs_sentinel_locks",
			Status:  "ok",
			Summary: fmt.Sprintf("OBS is running with active sentinel lock(s): %s", strings.Join(report.SentinelLocks, ", ")),
		})
	} else {
		report.Checks = append(report.Checks, DoctorCheck{
			Name:    "obs_sentinel_locks",
			Status:  "ok",
			Summary: "No stale OBS .sentinel/run_* lock files found.",
		})
	}

	// 3. Check OBS version & 33.0.3 SetVideoSettings Qt crash guard.
	if rawPlist, err := hooks.readFile("/Applications/OBS.app/Contents/Info.plist"); err == nil {
		if m := rePlistVersion.FindSubmatch(rawPlist); len(m) == 2 {
			report.OBSVersion = strings.TrimSpace(string(m[1]))
		}
	}
	obsVerSummary := "OBS SetVideoSettings crash guard active (never call obs-websocket SetVideoSettings)."
	obsVerStatus := "ok"
	if report.OBSVersion != "" {
		obsVerSummary = fmt.Sprintf("OBS %s detected — SetVideoSettings over obs-websocket is blocked to avoid macOS Qt QBasicTimer::start crash.", report.OBSVersion)
		if strings.HasPrefix(report.OBSVersion, "33.0.") {
			obsVerStatus = "warn"
		}
	}
	report.Checks = append(report.Checks, DoctorCheck{
		Name:        "obs_33_set_video_settings_guard",
		Status:      obsVerStatus,
		Summary:     obsVerSummary,
		Remediation: "Edit OBS profile basic.ini while OBS is closed to change canvas/output resolution (3840x2160 @ 30fps).",
	})
	if obsVerStatus == "warn" && report.Status == "ok" {
		report.Status = "warn"
	}

	// 4. Inspect ADB headset for Wi-Fi IP and ps_server process.
	targetHost := strings.TrimSpace(host)
	client := adb.NewClient(app.Runner, app.DeviceSerial())
	if pinned, dev, err := client.ResolveClient(ctx); err == nil {
		ws, _ := pinned.WiFiStatus(ctx)
		devInfo := adb.ToDeviceInfo(dev, ws.IPv4)
		app.SetLastDevice(devInfo)
		if targetHost == "" {
			targetHost = ws.IPv4
		}
		if hps, herr := pinned.Shell(ctx, `ps -A -o pid,name 2>/dev/null || true`); herr == nil {
			if strings.Contains(hps, "ps_server") || strings.Contains(hps, "picostreamassistant") {
				report.HeadsetPSServerActive = true
			}
		}
	}

	// 5. macOS Local Network reachability probe for Wi-Fi :3342.
	if targetHost != "" {
		addr := net.JoinHostPort(targetHost, strconv.Itoa(remotePort))
		report.LocalNetworkTarget = addr
		if err := hooks.dialCheck(ctx, addr); err == nil {
			ok := true
			report.LocalNetworkReachable = &ok
			report.Checks = append(report.Checks, DoctorCheck{
				Name:    "macos_local_network_reachability",
				Status:  "ok",
				Summary: fmt.Sprintf("TCP reachability to headset PicoCast %s succeeded.", app.Redact(addr)),
			})
		} else {
			ok := false
			report.LocalNetworkReachable = &ok
			report.Checks = append(report.Checks, DoctorCheck{
				Name:        "macos_local_network_reachability",
				Status:      "warn",
				Summary:     fmt.Sprintf("Could not reach headset PicoCast %s (%v).", app.Redact(addr), err),
				Remediation: "Grant Local Network access to OBS Studio & terminal in System Settings -> Privacy & Security -> Local Network, or use USB `--transport usb`.",
			})
			if report.Status == "ok" {
				report.Status = "warn"
			}
		}
	} else {
		report.Checks = append(report.Checks, DoctorCheck{
			Name:        "macos_local_network_reachability",
			Status:      "info",
			Summary:     "Headset Wi-Fi IP not detected; skipped live TCP :3342 probe (pass --host <ip> or connect ADB).",
			Remediation: "Ensure OBS Studio has Local Network permission in macOS Privacy & Security before using Wi-Fi HTTP-FLV.",
		})
	}

	// 6. PDC vs PICO Connect (ps_server) mutex conflict detection.
	if report.PDCRunning && (report.PICOConnectRunning || report.HeadsetPSServerActive) {
		report.MutexConflict = true
		report.Status = "conflict"
		report.Checks = append(report.Checks, DoctorCheck{
			Name:        "pdc_vs_pico_connect_mutex",
			Status:      "conflict",
			Summary:     "PICO Developer Center (PDC) and PICO Connect (ps_server) are active simultaneously — streaming handles conflict.",
			Remediation: "Quit PDC before using PICO Connect virtual screens, OR stop PICO Connect/ps_server before using PDC cast/streaming.",
		})
	} else {
		summary := "No PDC vs PICO Connect (ps_server) mutex conflict detected."
		if report.HeadsetPSServerActive || report.PICOConnectRunning {
			summary += " (PICO Connect active — keep PDC cast/takeover closed.)"
		}
		report.Checks = append(report.Checks, DoctorCheck{
			Name:    "pdc_vs_pico_connect_mutex",
			Status:  "ok",
			Summary: summary,
		})
	}

	return &report, devInfo
}
