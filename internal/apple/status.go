package apple

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const (
	onePasswordAppPath   = "/Applications/1Password.app"
	onePasswordSockRel   = "Library/Group Containers/2BUA8C4S2C.com.1password/t/agent.sock"
	iPhoneMirroringPath  = "/System/Applications/iPhone Mirroring.app"
	internetSharingPlist = "/Library/Preferences/SystemConfiguration/com.apple.nat.plist"
	dndAssertionsRel     = "Library/DoNotDisturb/DB/Assertions.json"
)

// WatchAutoUnlockStatus summarizes Apple Watch Auto-Unlock readiness on macOS.
type WatchAutoUnlockStatus struct {
	State                   string `json:"state"` // enabled | pairing_present_needs_toggle_confirm | bluetooth_off | internet_sharing_conflict | check_system_settings | skipped
	WatchCurrentlyInList    bool   `json:"watch_currently_in_list"`
	LastSeenWatchDate       string `json:"last_seen_watch_date,omitempty"`
	BluetoothPower          string `json:"bluetooth_power"` // on | off | unknown | skipped
	InternetSharingConflict bool   `json:"internet_sharing_conflict"`
}

// OnePasswordStatus summarizes 1Password CLI and SSH Agent readiness.
type OnePasswordStatus struct {
	AppInstalled          bool   `json:"app_installed"`
	CLIVersion            string `json:"cli_version,omitempty"`
	SSHAuthSockConfigured bool   `json:"ssh_auth_sock_configured"`
	SSHAuthSockMatchesOP  bool   `json:"ssh_auth_sock_matches_1password"`
	AgentSocketExists     bool   `json:"agent_socket_exists"`
}

// PAMStatus summarizes /etc/pam.d/sudo_local Touch ID / Watch ID configuration.
type PAMStatus struct {
	SudoLocalExists   bool     `json:"sudo_local_exists"`
	PamTIDEnabled     bool     `json:"pam_tid_enabled"`
	PamWatchIDEnabled bool     `json:"pam_watchid_enabled"`
	Modules           []string `json:"modules,omitempty"`
}

// IPhoneMirroringStatus summarizes macOS iPhone Mirroring availability and DRM caveats.
type IPhoneMirroringStatus struct {
	AppAvailable bool   `json:"app_available"`
	DRMCaveat    string `json:"drm_caveat"`
}

// AWDLStatus summarizes AirDrop / AWDL interface state (`ifconfig awdl0`).
type AWDLStatus struct {
	InterfacePresent bool   `json:"interface_present"`
	Up               bool   `json:"up"`
	LinkStatus       string `json:"link_status"` // active | inactive | down | unavailable | skipped
}

// AirPodsAudioRisk summarizes Bluetooth HFP downgrade risk and PICO Virtual Mic status.
type AirPodsAudioRisk struct {
	Source               string   `json:"source"` // system_profiler | unavailable | skipped
	DefaultOutput        string   `json:"default_output,omitempty"`
	DefaultInput         string   `json:"default_input,omitempty"`
	AirPodsDetected      []string `json:"airpods_detected,omitempty"`
	AirPodsOutputActive  bool     `json:"airpods_output_active"`
	AirPodsInputActive   bool     `json:"airpods_input_active"`
	PICOVirtualMicActive bool     `json:"pico_virtual_mic_active"`
	HFPDowngradeRisk     string   `json:"hfp_downgrade_risk"` // high | moderate | low | unknown | skipped
}

// FocusBridgeStatus summarizes zero-FDA Shortcuts Focus Automation vs optional FDA Assertions.json.
type FocusBridgeStatus struct {
	ShortcutsCLIAvailable  bool   `json:"shortcuts_cli_available"`
	SpaceProShortcutFound  bool   `json:"spacepro_shortcut_found"`
	AssertionsFDAReadable  bool   `json:"assertions_fda_readable"`
	RecommendedIntegration string `json:"recommended_integration"`
}

// PICOConnectivitySummary summarizes best-effort read-only ADB/SSH connectivity.
type PICOConnectivitySummary struct {
	Skipped      bool         `json:"skipped"`
	ADBAvailable bool         `json:"adb_available"`
	SSHAvailable bool         `json:"ssh_available"`
	OnlineCount  int          `json:"online_count"`
	USBCount     int          `json:"usb_count"`
	WiFiCount    int          `json:"wifi_count"`
	Devices      []adb.Device `json:"devices,omitempty"`
}

// AppleStatusReport is the unified readiness doctor report returned by `spacepro apple status`.
type AppleStatusReport struct {
	OverallStatus       string                  `json:"overall_status"` // ok | warn
	Platform            string                  `json:"platform"`
	MacOSVersion        string                  `json:"macos_version,omitempty"`
	ReadOnly            bool                    `json:"read_only"`
	AppleWatch          WatchAutoUnlockStatus   `json:"apple_watch"`
	OnePassword         OnePasswordStatus       `json:"onepassword"`
	PAM                 PAMStatus               `json:"pam"`
	IPhoneMirroring     IPhoneMirroringStatus   `json:"iphone_mirroring"`
	AWDL                AWDLStatus              `json:"awdl"`
	AirPodsAudio        AirPodsAudioRisk        `json:"airpods_audio"`
	FocusBridge         FocusBridgeStatus       `json:"focus_bridge"`
	PICOConnectivity    PICOConnectivitySummary `json:"pico_connectivity"`
	Checks              []AuditItem             `json:"checks"`
	SecurityBoundary    string                  `json:"security_boundary_note"`
}

func newStatusCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var noADB bool

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Unified read-only readiness doctor for macOS, Apple Watch, 1Password, PAM, iPhone Mirroring, AWDL, AirPods HFP, Focus Shortcuts, and PICO Space Pro",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			report := collectAppleStatus(ctx, app, hooks, noADB)
			return app.WriteResult(cmd, nil, report, func(w io.Writer, color bool) {
				renderAppleStatusHuman(w, app, report, color)
			})
		},
	}

	cmd.Flags().BoolVar(&noADB, "no-adb", false, "Skip best-effort read-only PICO Space Pro ADB connectivity probe")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func collectAppleStatus(ctx context.Context, app *cli.App, hooks Hooks, noADB bool) AppleStatusReport {
	goos := hooks.goos()
	report := AppleStatusReport{
		OverallStatus:    "ok",
		Platform:         goos,
		ReadOnly:         true,
		SecurityBoundary: appleSecurityBoundaryNote,
		IPhoneMirroring: IPhoneMirroringStatus{
			DRMCaveat: "macOS often blacks out iPhone Mirroring windows or FairPlay/DRM apps when streamed through virtual display capture (PICO Connect); treat mirroring inside the headset as experimental and never expect Secure Enclave Face ID/payment prompts to be bypassed.",
		},
		FocusBridge: FocusBridgeStatus{
			RecommendedIntegration: "Zero-FDA macOS Shortcuts Automation (Focus On/Off -> Run Immediately -> Run Shell Script calling `spacepro apple watch-bridge` / `macos-focus-hook.sh`).",
		},
	}

	if goos != "darwin" {
		report.AppleWatch.State = "skipped"
		report.AppleWatch.BluetoothPower = "skipped"
		report.AWDL.LinkStatus = "skipped"
		report.AirPodsAudio.Source = "skipped"
		report.AirPodsAudio.HFPDowngradeRisk = "skipped"

		report.Checks = append(report.Checks, AuditItem{
			Name:    "platform",
			Status:  "info",
			Summary: fmt.Sprintf("Running on %s (non-macOS): macOS-only Apple Watch / 1Password / PAM / iPhone Mirroring / AWDL / AirPods / Focus checks skipped; cross-platform PICO checks remain active.", goos),
		})
		for _, skippedName := range []string{
			"apple_watch_auto_unlock",
			"onepassword_cli_and_ssh_agent",
			"pam_touchid_watchid",
			"iphone_mirroring",
			"airdrop_awdl",
			"airpods_hfp_risk",
			"focus_dnd_bridge",
		} {
			report.Checks = append(report.Checks, AuditItem{
				Name:    skippedName,
				Status:  "skipped",
				Summary: fmt.Sprintf("Skipped on %s (macOS-only check).", goos),
			})
		}
	} else {
		// 1. Platform & macOS version.
		var majorVer int
		if res, err := app.Runner.Run(ctx, "sw_vers", "-productVersion"); err == nil {
			report.MacOSVersion = strings.TrimSpace(res.Stdout)
			if parts := strings.Split(report.MacOSVersion, "."); len(parts) > 0 {
				majorVer, _ = strconv.Atoi(parts[0])
			}
		}
		platSummary := "Running on macOS (darwin)."
		if report.MacOSVersion != "" {
			platSummary = fmt.Sprintf("Running on macOS %s (darwin).", report.MacOSVersion)
		}
		report.Checks = append(report.Checks, AuditItem{
			Name:    "platform",
			Status:  "ok",
			Summary: platSummary,
		})

		// 2. Apple Watch Auto-Unlock readiness + Bluetooth + Internet Sharing conflict check.
		report.AppleWatch, report.Checks = probeAppleWatchAutoUnlock(ctx, app.Runner, hooks, report.Checks)

		// 3. 1Password CLI (`op`) & SSH Agent (`SSH_AUTH_SOCK`).
		report.OnePassword, report.Checks = probeOnePassword(ctx, app, hooks, report.Checks)

		// 4. macOS PAM Touch ID / Watch ID (`/etc/pam.d/sudo_local`).
		report.PAM, report.Checks = probePAMStatus(hooks, report.Checks)

		// 5. iPhone Mirroring availability + DRM/capture blackout caveat.
		report.IPhoneMirroring, report.Checks = probeIPhoneMirroring(hooks, report.MacOSVersion, majorVer, report.Checks)

		// 6. AirDrop / AWDL (`ifconfig awdl0`).
		report.AWDL, report.Checks = probeAWDL(ctx, app.Runner, report.Checks)

		// 7. AirPods Bluetooth HFP downgrade risk & PICO Virtual Mic check.
		report.AirPodsAudio, report.Checks = probeAirPodsHFPRisk(ctx, app.Runner, report.Checks)

		// 8. Focus / DND Shortcuts bridge readiness (zero-FDA preferred).
		report.FocusBridge, report.Checks = probeFocusBridge(ctx, app.Runner, hooks, report.Checks)
	}

	// 9. Cross-platform PICO Space Pro ADB/SSH connectivity summary.
	report.PICOConnectivity, report.Checks = probePICOConnectivity(ctx, app, noADB, report.Checks)

	for _, c := range report.Checks {
		if c.Status == "warn" || c.Status == "fail" {
			report.OverallStatus = "warn"
			break
		}
	}

	return report
}

func probeAppleWatchAutoUnlock(ctx context.Context, runner cli.CommandRunner, hooks Hooks, checks []AuditItem) (WatchAutoUnlockStatus, []AuditItem) {
	st := WatchAutoUnlockStatus{
		State:          "check_system_settings",
		BluetoothPower: "unknown",
	}

	if res, err := runner.Run(ctx, "defaults", "read", "/Library/Preferences/com.apple.Bluetooth", "ControllerPowerState"); err == nil {
		switch strings.TrimSpace(res.Stdout) {
		case "1":
			st.BluetoothPower = "on"
		case "0":
			st.BluetoothPower = "off"
		}
	}

	autoUnlockEnabled := ""
	if res, err := runner.Run(ctx, "defaults", "read", "com.apple.sharingd", "AutoUnlockEnabled"); err == nil {
		autoUnlockEnabled = strings.TrimSpace(res.Stdout)
	}
	if res, err := runner.Run(ctx, "defaults", "read", "com.apple.sharingd", "AutoUnlockWatchCurrentlyInList"); err == nil {
		st.WatchCurrentlyInList = strings.TrimSpace(res.Stdout) == "1"
	}
	if res, err := runner.Run(ctx, "defaults", "read", "com.apple.sharingd", "AutoUnlockLastSeenWatchDate"); err == nil {
		st.LastSeenWatchDate = strings.TrimSpace(res.Stdout)
	}

	st.InternetSharingConflict = detectInternetSharingEnabled(ctx, runner, hooks)

	switch {
	case st.InternetSharingConflict:
		st.State = "internet_sharing_conflict"
		checks = append(checks, AuditItem{
			Name:        "apple_watch_auto_unlock",
			Status:      "warn",
			Summary:     fmt.Sprintf("macOS Internet Sharing appears ENABLED in %s; Internet Sharing breaks AWDL ranging and blocks Apple Watch Auto Unlock (Bluetooth=%s, watch_in_list=%t).", internetSharingPlist, st.BluetoothPower, st.WatchCurrentlyInList),
			Remediation: "Disable System Settings -> General -> Sharing -> Internet Sharing, then re-verify Apple Watch Auto Unlock.",
		})
	case st.BluetoothPower == "off":
		st.State = "bluetooth_off"
		checks = append(checks, AuditItem{
			Name:        "apple_watch_auto_unlock",
			Status:      "warn",
			Summary:     "Bluetooth ControllerPowerState is 0 (off); Apple Watch Auto Unlock requires Bluetooth and Wi-Fi enabled.",
			Remediation: "Enable Bluetooth and verify System Settings -> Touch ID & Password -> Apple Watch is ON.",
		})
	case autoUnlockEnabled == "1":
		st.State = "enabled"
		checks = append(checks, AuditItem{
			Name:    "apple_watch_auto_unlock",
			Status:  "ok",
			Summary: fmt.Sprintf("Apple Watch Auto Unlock enabled (Bluetooth=%s, watch_in_list=%t, last_seen=%q, internet_sharing_conflict=false).", st.BluetoothPower, st.WatchCurrentlyInList, st.LastSeenWatchDate),
		})
	case st.WatchCurrentlyInList || st.LastSeenWatchDate != "":
		st.State = "pairing_present_needs_toggle_confirm"
		checks = append(checks, AuditItem{
			Name:        "apple_watch_auto_unlock",
			Status:      "warn",
			Summary:     fmt.Sprintf("Paired Watch seen by sharingd (AutoUnlockWatchCurrentlyInList=%t, last_seen=%q, Bluetooth=%s), but master toggle is protected on this macOS version.", st.WatchCurrentlyInList, st.LastSeenWatchDate, st.BluetoothPower),
			Remediation: "Confirm System Settings -> Touch ID & Password -> 'Use Apple Watch to unlock your applications and your Mac' is ON and test one Watch unlock while wearing Space Pro.",
		})
	default:
		checks = append(checks, AuditItem{
			Name:        "apple_watch_auto_unlock",
			Status:      "info",
			Summary:     fmt.Sprintf("Apple Watch Auto Unlock preference not exposed via defaults (Bluetooth=%s, internet_sharing_conflict=false).", st.BluetoothPower),
			Remediation: "Verify System Settings -> Touch ID & Password -> Apple Watch is ON (Auto Unlock uses BLE + Wi-Fi ranging and works even while wearing Space Pro).",
		})
	}

	return st, checks
}

// detectInternetSharingEnabled checks /Library/Preferences/SystemConfiguration/com.apple.nat.plist
// for an active NAT.Enabled flag (XML plist read first, fallback to `defaults read` for binary plists).
func detectInternetSharingEnabled(ctx context.Context, runner cli.CommandRunner, hooks Hooks) bool {
	if raw, err := hooks.readFile(internetSharingPlist); err == nil && len(raw) > 0 {
		s := string(raw)
		if parseNATEnabledText(s) {
			return true
		}
		// If file was an XML plist that explicitly says Enabled=0/false, no need to shell out.
		if strings.Contains(s, "<plist") || strings.Contains(s, "Enabled") {
			return false
		}
	}
	if runner != nil {
		if res, err := runner.Run(ctx, "defaults", "read", "/Library/Preferences/SystemConfiguration/com.apple.nat", "NAT"); err == nil {
			return parseNATEnabledText(res.Stdout)
		}
	}
	return false
}

func parseNATEnabledText(s string) bool {
	compact := strings.ReplaceAll(strings.ReplaceAll(s, "\r", ""), "\n", " ")
	// XML plist representation: <key>Enabled</key> <integer>1</integer> or <true/>
	lower := strings.ToLower(compact)
	if idx := strings.Index(lower, "<key>enabled</key>"); idx >= 0 {
		tail := strings.TrimSpace(lower[idx+len("<key>enabled</key>"):])
		if strings.HasPrefix(tail, "<integer>1</integer>") || strings.HasPrefix(tail, "<true/>") {
			return true
		}
	}
	// `defaults read` ASCII plist representation: Enabled = 1;
	for _, rawLine := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "Enabled") {
			if _, val, ok := strings.Cut(line, "="); ok {
				v := strings.Trim(strings.TrimSpace(val), ";\"")
				if v == "1" || strings.EqualFold(v, "true") || strings.EqualFold(v, "yes") {
					return true
				}
			}
		}
	}
	return false
}

func probeOnePassword(ctx context.Context, app *cli.App, hooks Hooks, checks []AuditItem) (OnePasswordStatus, []AuditItem) {
	home := hooks.homeDir()
	expectedSock := filepath.Join(home, filepath.FromSlash(onePasswordSockRel))
	st := OnePasswordStatus{
		AppInstalled:      hooks.pathExists(onePasswordAppPath),
		AgentSocketExists: hooks.pathExists(expectedSock),
	}

	if _, err := app.Runner.LookPath("op"); err == nil {
		if res, rerr := app.Runner.Run(ctx, "op", "--version"); rerr == nil {
			st.CLIVersion = strings.TrimSpace(res.Stdout)
		}
	}

	if app.Getenv != nil {
		sock := strings.TrimSpace(app.Getenv("SSH_AUTH_SOCK"))
		st.SSHAuthSockConfigured = sock != ""
		st.SSHAuthSockMatchesOP = strings.Contains(sock, "2BUA8C4S2C.com.1password/t/agent.sock")
	}

	switch {
	case st.AppInstalled && st.CLIVersion != "" && st.SSHAuthSockMatchesOP && st.AgentSocketExists:
		checks = append(checks, AuditItem{
			Name:    "onepassword_cli_and_ssh_agent",
			Status:  "ok",
			Summary: fmt.Sprintf("1Password.app installed, op CLI %s ready, SSH_AUTH_SOCK points to 1Password SSH Agent socket.", st.CLIVersion),
		})
	case st.AppInstalled && st.CLIVersion != "":
		rem := "Enable 1Password Settings -> Developer -> Use the SSH agent, then set `export SSH_AUTH_SOCK=\"$HOME/Library/Group Containers/2BUA8C4S2C.com.1password/t/agent.sock\"` in your shell profile."
		checks = append(checks, AuditItem{
			Name:        "onepassword_cli_and_ssh_agent",
			Status:      "warn",
			Summary:     fmt.Sprintf("1Password.app and op CLI %s present, but SSH_AUTH_SOCK -> 1Password agent not active (matches_env=%t, socket_exists=%t).", st.CLIVersion, st.SSHAuthSockMatchesOP, st.AgentSocketExists),
			Remediation: rem,
		})
	case st.AppInstalled:
		checks = append(checks, AuditItem{
			Name:        "onepassword_cli_and_ssh_agent",
			Status:      "warn",
			Summary:     "1Password.app installed, but `op` CLI not found in PATH.",
			Remediation: "Install 1Password CLI (`brew install 1password-cli`) and enable Apple Watch unlock + SSH Agent in 1Password Settings.",
		})
	default:
		checks = append(checks, AuditItem{
			Name:        "onepassword_cli_and_ssh_agent",
			Status:      "info",
			Summary:     "1Password.app not detected under /Applications; skipped 1Password CLI/SSH Agent check.",
			Remediation: "Optional: install 1Password + `op` CLI and enable Apple Watch unlock for passwordless SSH/CLI approvals while wearing Space Pro.",
		})
	}

	return st, checks
}

func probePAMStatus(hooks Hooks, checks []AuditItem) (PAMStatus, []AuditItem) {
	d := collectPAMAudit(hooks)
	st := PAMStatus{
		SudoLocalExists:   d.SudoLocalExists,
		PamTIDEnabled:     d.PamTIDEnabled,
		PamWatchIDEnabled: d.PamWatchIDEnabled,
		Modules:           d.ActiveModules,
	}

	switch {
	case st.PamTIDEnabled || st.PamWatchIDEnabled:
		checks = append(checks, AuditItem{
			Name:    "pam_touchid_watchid",
			Status:  "ok",
			Summary: fmt.Sprintf("Update-safe /etc/pam.d/sudo_local active with %s.", strings.Join(st.Modules, ", ")),
		})
	default:
		checks = append(checks, AuditItem{
			Name:        "pam_touchid_watchid",
			Status:      "warn",
			Summary:     "/etc/pam.d/sudo_local missing or has no active pam_tid.so / pam_watchid.so entry.",
			Remediation: "Run `spacepro apple watch-pam --plan` to inspect an update-safe /etc/pam.d/sudo_local diff and backup/rollback steps.",
		})
	}
	return st, checks
}

func probeIPhoneMirroring(hooks Hooks, macOSVersion string, majorVer int, checks []AuditItem) (IPhoneMirroringStatus, []AuditItem) {
	caveat := "macOS frequently blacks out iPhone Mirroring or FairPlay DRM windows when captured by virtual display streamers (PICO Connect); Secure Enclave prompts remain hardware-gated."
	hasApp := hooks.pathExists(iPhoneMirroringPath) && (majorVer == 0 || majorVer >= 15)
	st := IPhoneMirroringStatus{
		AppAvailable: hasApp,
		DRMCaveat:    caveat,
	}

	if hasApp {
		checks = append(checks, AuditItem{
			Name:    "iphone_mirroring",
			Status:  "ok",
			Summary: fmt.Sprintf("iPhone Mirroring.app available (macOS %s). Caveat: DRM/capture blackout may occur inside PICO Connect virtual displays; use iOS Share Sheet -> Watch Bridge for reliable file/URL drops.", macOSVersion),
		})
	} else {
		checks = append(checks, AuditItem{
			Name:        "iphone_mirroring",
			Status:      "info",
			Summary:     fmt.Sprintf("iPhone Mirroring.app not ready (macOS %q, app_present=%t). Note: even when present, PICO Connect screen capture may black out DRM/mirroring layers.", macOSVersion, hooks.pathExists(iPhoneMirroringPath)),
			Remediation: "Upgrade to macOS 15+ for iPhone Mirroring, or use `spacepro apple shortcuts-export` for reliable iOS Share Sheet drops.",
		})
	}
	return st, checks
}

func probeAWDL(ctx context.Context, runner cli.CommandRunner, checks []AuditItem) (AWDLStatus, []AuditItem) {
	st := AWDLStatus{LinkStatus: "unavailable"}
	res, err := runner.Run(ctx, "ifconfig", "awdl0")
	if err != nil {
		checks = append(checks, AuditItem{
			Name:        "airdrop_awdl",
			Status:      "warn",
			Summary:     "Could not inspect `awdl0` interface (AirDrop / Universal Clipboard / Watch Auto Unlock rely on AWDL).",
			Remediation: "Ensure Wi-Fi is enabled and run `ifconfig awdl0` to confirm AWDL is up.",
		})
		return st, checks
	}

	st.InterfacePresent = true
	out := res.Stdout
	st.Up = strings.Contains(out, "<UP,") || strings.Contains(out, ",UP,") || strings.Contains(out, ",UP>")
	st.LinkStatus = "inactive"
	for _, rawLine := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "status:") {
			st.LinkStatus = strings.TrimSpace(strings.TrimPrefix(line, "status:"))
			break
		}
	}

	if st.Up && strings.EqualFold(st.LinkStatus, "active") {
		checks = append(checks, AuditItem{
			Name:    "airdrop_awdl",
			Status:  "ok",
			Summary: "awdl0 is UP and status: active (AirDrop, Universal Clipboard, and Watch Auto Unlock ranging ready).",
		})
	} else if st.Up {
		checks = append(checks, AuditItem{
			Name:    "airdrop_awdl",
			Status:  "info",
			Summary: fmt.Sprintf("awdl0 is UP (status: %s; activates on-demand during AirDrop, Universal Clipboard, and Watch unlock).", st.LinkStatus),
		})
	} else {
		st.LinkStatus = "down"
		checks = append(checks, AuditItem{
			Name:        "airdrop_awdl",
			Status:      "warn",
			Summary:     "awdl0 interface is DOWN; AirDrop, Universal Clipboard, and Apple Watch Auto Unlock will fail.",
			Remediation: "Enable Wi-Fi on macOS and confirm no network utility disabled awdl0 (`sudo ifconfig awdl0 up` if manually brought down).",
		})
	}
	return st, checks
}

func probeAirPodsHFPRisk(ctx context.Context, runner cli.CommandRunner, checks []AuditItem) (AirPodsAudioRisk, []AuditItem) {
	st := AirPodsAudioRisk{
		Source:           "system_profiler",
		HFPDowngradeRisk: "unknown",
	}

	res, err := runner.Run(ctx, "system_profiler", "SPAudioDataType", "-json")
	if err != nil {
		st.Source = "unavailable"
		checks = append(checks, AuditItem{
			Name:        "airpods_hfp_risk",
			Status:      "info",
			Summary:     "Could not query macOS audio devices (`system_profiler SPAudioDataType -json`).",
			Remediation: "Pair AirPods to Mac (not headset) and lock a dedicated physical mic via `spacepro mac audio-guard audit`.",
		})
		return st, checks
	}

	var sp struct {
		SPAudioDataType []struct {
			Items []struct {
				Name          string `json:"_name"`
				InputCh       any    `json:"coreaudio_device_input"`
				OutputCh      any    `json:"coreaudio_device_output"`
				DefaultInput  string `json:"coreaudio_default_audio_input_device"`
				DefaultOutput string `json:"coreaudio_default_audio_output_device"`
			} `json:"_items"`
		} `json:"SPAudioDataType"`
	}
	if json.Unmarshal([]byte(res.Stdout), &sp) != nil {
		st.Source = "unavailable"
		checks = append(checks, AuditItem{
			Name:    "airpods_hfp_risk",
			Status:  "info",
			Summary: "Unrecognized `system_profiler SPAudioDataType` output; skipped AirPods HFP check.",
		})
		return st, checks
	}

	seenAirPods := map[string]bool{}
	for _, grp := range sp.SPAudioDataType {
		for _, item := range grp.Items {
			lower := strings.ToLower(item.Name)
			isAirPods := strings.Contains(lower, "airpods")
			isPICOMic := strings.Contains(lower, "pico 虚拟麦克风") ||
				strings.Contains(lower, "picovirtualmicrophone") ||
				strings.Contains(lower, "pico virtual mic")

			if isAirPods && !seenAirPods[item.Name] {
				seenAirPods[item.Name] = true
				st.AirPodsDetected = append(st.AirPodsDetected, item.Name)
			}
			if item.OutputCh != nil && strings.EqualFold(item.DefaultOutput, "spaudio_yes") {
				st.DefaultOutput = item.Name
				if isAirPods {
					st.AirPodsOutputActive = true
				}
			}
			if item.InputCh != nil && strings.EqualFold(item.DefaultInput, "spaudio_yes") {
				st.DefaultInput = item.Name
				if isAirPods {
					st.AirPodsInputActive = true
				}
				if isPICOMic {
					st.PICOVirtualMicActive = true
				}
			}
		}
	}

	switch {
	case st.AirPodsOutputActive && st.AirPodsInputActive:
		st.HFPDowngradeRisk = "high"
		checks = append(checks, AuditItem{
			Name:        "airpods_hfp_risk",
			Status:      "warn",
			Summary:     fmt.Sprintf("AirPods (%s) is BOTH Default Output and Default Input -> HIGH Bluetooth HFP downgrade risk (drops audio to 16 kHz mono SCO during calls/mic access).", st.DefaultInput),
			Remediation: "Switch macOS Sound Input to a dedicated physical/USB mic and install the CoreAudio guard (`spacepro mac audio-guard audit` -> `spacepro mac audio-guard install --dry-run`).",
		})
	case st.PICOVirtualMicActive:
		st.HFPDowngradeRisk = "moderate"
		checks = append(checks, AuditItem{
			Name:        "airpods_hfp_risk",
			Status:      "warn",
			Summary:     fmt.Sprintf("PICO Virtual Mic (%s) is currently macOS Default Input (output=%q); PICO Connect mic hijacking can interfere with AirPods/physical mic routing.", st.DefaultInput, st.DefaultOutput),
			Remediation: "Run `spacepro mac audio-guard audit` and `spacepro mac audio-guard install --dry-run` to guard your preferred microphone.",
		})
	case st.AirPodsOutputActive:
		st.HFPDowngradeRisk = "low"
		checks = append(checks, AuditItem{
			Name:    "airpods_hfp_risk",
			Status:  "ok",
			Summary: fmt.Sprintf("AirPods (%s) is Default Output while Default Input is separate (%q) -> HFP downgrade prevented.", st.DefaultOutput, st.DefaultInput),
		})
	default:
		st.HFPDowngradeRisk = "low"
		checks = append(checks, AuditItem{
			Name:    "airpods_hfp_risk",
			Status:  "ok",
			Summary: fmt.Sprintf("No AirPods HFP conflict detected (default_output=%q, default_input=%q).", st.DefaultOutput, st.DefaultInput),
		})
	}

	return st, checks
}

func probeFocusBridge(ctx context.Context, runner cli.CommandRunner, hooks Hooks, checks []AuditItem) (FocusBridgeStatus, []AuditItem) {
	st := FocusBridgeStatus{
		RecommendedIntegration: "Zero-FDA macOS Shortcuts Focus Automation calling `POST /v1/action/focus` (generated by `spacepro apple shortcuts-export`).",
	}

	if _, err := runner.LookPath("shortcuts"); err == nil {
		st.ShortcutsCLIAvailable = true
		if res, rerr := runner.Run(ctx, "shortcuts", "list"); rerr == nil {
			lower := strings.ToLower(res.Stdout)
			if strings.Contains(lower, "spacepro") || strings.Contains(lower, "pico") {
				st.SpaceProShortcutFound = true
			}
		}
	}

	assertionsPath := filepath.Join(hooks.homeDir(), filepath.FromSlash(dndAssertionsRel))
	if raw, err := hooks.readFile(assertionsPath); err == nil && len(raw) > 0 {
		st.AssertionsFDAReadable = true
	}

	switch {
	case st.ShortcutsCLIAvailable && st.SpaceProShortcutFound:
		checks = append(checks, AuditItem{
			Name:    "focus_dnd_bridge",
			Status:  "ok",
			Summary: fmt.Sprintf("macOS `shortcuts` CLI ready and SpacePro/PICO shortcut detected (zero-FDA Focus Automation supported; optional Assertions.json FDA readable=%t).", st.AssertionsFDAReadable),
		})
	case st.ShortcutsCLIAvailable:
		checks = append(checks, AuditItem{
			Name:        "focus_dnd_bridge",
			Status:      "info",
			Summary:     fmt.Sprintf("macOS `shortcuts` CLI available for zero-FDA Focus Automation, but no SpacePro/PICO shortcut installed yet (optional Assertions.json FDA readable=%t).", st.AssertionsFDAReadable),
			Remediation: "Run `spacepro apple shortcuts-export --out ./spacepro-apple-shortcuts` and wire `macos-focus-hook.sh` in Shortcuts Focus Automation (zero Full Disk Access required).",
		})
	default:
		checks = append(checks, AuditItem{
			Name:        "focus_dnd_bridge",
			Status:      "warn",
			Summary:     "macOS `shortcuts` CLI not found in PATH; Focus Automation bridge unavailable.",
			Remediation: "Verify macOS 12+ `/usr/bin/shortcuts` is available, or trigger `POST /v1/action/focus` manually via Watch/iOS Shortcuts.",
		})
	}

	return st, checks
}

func probePICOConnectivity(ctx context.Context, app *cli.App, noADB bool, checks []AuditItem) (PICOConnectivitySummary, []AuditItem) {
	st := PICOConnectivitySummary{Skipped: noADB}
	if _, err := app.Runner.LookPath("ssh"); err == nil {
		st.SSHAvailable = true
	}
	if noADB {
		checks = append(checks, AuditItem{
			Name:    "pico_connectivity",
			Status:  "skipped",
			Summary: fmt.Sprintf("Skipped ADB probe (--no-adb set; ssh_available=%t).", st.SSHAvailable),
		})
		return st, checks
	}

	client := adb.NewClient(app.Runner, app.DeviceSerial())
	st.ADBAvailable = client.Available()
	if !st.ADBAvailable {
		checks = append(checks, AuditItem{
			Name:        "pico_connectivity",
			Status:      "warn",
			Summary:     fmt.Sprintf("`adb` binary not found in PATH (ssh_available=%t).", st.SSHAvailable),
			Remediation: "Install Android platform-tools (`brew install android-platform-tools`) and run `spacepro doctor`.",
		})
		return st, checks
	}

	devices, err := client.Devices(ctx)
	if err != nil {
		checks = append(checks, AuditItem{
			Name:        "pico_connectivity",
			Status:      "warn",
			Summary:     fmt.Sprintf("ADB query failed (ssh_available=%t): %v", st.SSHAvailable, err),
			Remediation: "Run `spacepro doctor` or `spacepro wireless bootstrap --dry-run` to restore headset ADB connectivity.",
		})
		return st, checks
	}

	st.Devices = devices
	for _, d := range devices {
		if d.State == "device" {
			st.OnlineCount++
			if d.Transport == "usb" {
				st.USBCount++
			} else {
				st.WiFiCount++
			}
		}
	}

	if st.OnlineCount > 0 {
		checks = append(checks, AuditItem{
			Name:    "pico_connectivity",
			Status:  "ok",
			Summary: fmt.Sprintf("PICO Space Pro reachable via ADB (%d online: %d usb, %d wifi; ssh_available=%t).", st.OnlineCount, st.USBCount, st.WiFiCount, st.SSHAvailable),
		})
	} else {
		checks = append(checks, AuditItem{
			Name:        "pico_connectivity",
			Status:      "warn",
			Summary:     fmt.Sprintf("No online PICO Space Pro ADB device detected (%d total entries; ssh_available=%t).", len(devices), st.SSHAvailable),
			Remediation: "Connect via USB-C or wireless ADB (`spacepro wireless bootstrap --dry-run` / `spacepro doctor`).",
		})
	}

	return st, checks
}

func renderAppleStatusHuman(w io.Writer, app *cli.App, r AppleStatusReport, color bool) {
	cli.PrintHeader(w, "Apple Ecosystem x PICO Space Pro Readiness Doctor (Read-Only)", color)
	cli.PrintKV(w, "Overall", cli.Badge(r.OverallStatus, color))
	cli.PrintKV(w, "Platform", r.Platform)
	if r.MacOSVersion != "" {
		cli.PrintKV(w, "macOS Version", r.MacOSVersion)
	}
	cli.PrintKV(w, "Watch Auto-Unlock", r.AppleWatch.State)
	cli.PrintKV(w, "AirPods HFP Risk", r.AirPodsAudio.HFPDowngradeRisk)
	fmt.Fprintln(w)

	rows := make([][]string, 0, len(r.Checks))
	for _, c := range r.Checks {
		rows = append(rows, []string{cli.Badge(c.Status, color), c.Name, app.Redact(c.Summary)})
	}
	cli.PrintTable(w, []string{"STATUS", "CHECK", "SUMMARY"}, rows)

	for _, c := range r.Checks {
		if c.Remediation != "" && c.Status != "ok" && c.Status != "skipped" {
			cli.PrintHint(w, c.Name+": "+app.Redact(c.Remediation), color)
		}
	}
	fmt.Fprintln(w)
	cli.PrintHint(w, r.SecurityBoundary, color)
}
