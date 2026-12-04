package mac

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const (
	defaultAudioGuardLabel       = "com.boulea7.spacepro-mic-guard"
	legacyS60AudioGuardLabel     = "com.boulea7.s60-mic-guard"
	defaultAudioGuardDenyPattern = "PICO 虚拟麦克风,PicoVirtualMicrophone,PICO Virtual Mic"
)

func newAudioGuardCmd(app *cli.App, hooks Hooks) *cobra.Command {
	agCmd := cli.NewGroupCommand(
		"audio-guard",
		"Zero-polling CoreAudio Swift LaunchAgent guarding physical mics against PICO Virtual Mic hijack & ps_server mute bugs",
		"Manage and audit the zero-polling macOS CoreAudio property-listener LaunchAgent that defends your preferred physical microphone against PICO Connect / ps_server hijacking DefaultInput or muting your mic.",
	)

	agCmd.AddCommand(
		newAudioGuardStatusCmd(app, hooks),
		newAudioGuardAuditCmd(app, hooks),
		newAudioGuardInstallCmd(app, hooks),
		newAudioGuardUninstallCmd(app, hooks),
	)
	return agCmd
}

// PICOConnectAudioSettings reflects the audio section of PICO Connect TMP/settings.json.
type PICOConnectAudioSettings struct {
	Path             string `json:"path,omitempty"`
	Found            bool   `json:"found"`
	ChangeDefaultMic *bool  `json:"change_default_mic,omitempty"`
	MicEnabled       *bool  `json:"mic_enabled,omitempty"`
	Output           string `json:"output,omitempty"`
	Volume           *int   `json:"volume,omitempty"`
}

// CoreAudioInputInfo describes one CoreAudio input device from the probe.
type CoreAudioInputInfo struct {
	ID             uint32   `json:"id,omitempty"`
	UID            string   `json:"uid,omitempty"`
	Name           string   `json:"name"`
	IsDefaultInput bool     `json:"is_default_input"`
	IsDenied       bool     `json:"is_denied"`
	IsPreferred    bool     `json:"is_preferred"`
	Muted          *bool    `json:"muted,omitempty"`
	Volume         *float32 `json:"volume,omitempty"`
}

// CoreAudioSnapshot captures live CoreAudio default input and mute state.
type CoreAudioSnapshot struct {
	Source           string               `json:"source"` // guard_binary | system_profiler | unavailable
	DefaultInputID   uint32               `json:"default_input_id,omitempty"`
	DefaultInputUID  string               `json:"default_input_uid,omitempty"`
	DefaultInputName string               `json:"default_input_name,omitempty"`
	DefaultIsDenied  bool                 `json:"default_is_denied"`
	PreferredFound   bool                 `json:"preferred_found"`
	PreferredName    string               `json:"preferred_name,omitempty"`
	PreferredMuted   *bool                `json:"preferred_muted,omitempty"`
	PreferredVolume  *float32             `json:"preferred_volume,omitempty"`
	InputVolumePct   *int                 `json:"input_volume_pct,omitempty"`
	Inputs           []CoreAudioInputInfo `json:"inputs,omitempty"`
}

// AudioGuardAuditReport is returned by `spacepro mac audio-guard audit`.
type AudioGuardAuditReport struct {
	Platform            string                   `json:"platform"`
	Status              string                   `json:"status"` // ok | warn | fail
	PreferMic           string                   `json:"prefer_mic,omitempty"`
	DenyPatterns        []string                 `json:"deny_patterns"`
	PICOConnectRunning  bool                     `json:"pico_connect_running"`
	PICOConnectSettings PICOConnectAudioSettings `json:"pico_connect_settings"`
	CoreAudio           CoreAudioSnapshot        `json:"core_audio"`
	GuardInstalled      bool                     `json:"guard_installed"`
	GuardRunning        bool                     `json:"guard_running"`
	GuardLabel          string                   `json:"guard_label,omitempty"`
	Checks              []AuditItem              `json:"checks"`
}

// AudioGuardStatusReport is returned by `spacepro mac audio-guard status`.
type AudioGuardStatusReport struct {
	Platform       string            `json:"platform"`
	Label          string            `json:"label"`
	LegacyDetected string            `json:"legacy_label_detected,omitempty"`
	PlistPath      string            `json:"plist_path"`
	PlistExists    bool              `json:"plist_exists"`
	BinaryPath     string            `json:"binary_path"`
	BinaryExists   bool              `json:"binary_exists"`
	LogPath        string            `json:"log_path"`
	Loaded         bool              `json:"loaded"`
	Running        bool              `json:"running"`
	PID            int               `json:"pid,omitempty"`
	CoreAudio      CoreAudioSnapshot `json:"core_audio"`
	RecentLogs     []string          `json:"recent_logs,omitempty"`
}

// AudioGuardInstallResult is returned by `spacepro mac audio-guard install`.
type AudioGuardInstallResult struct {
	DryRun            bool     `json:"dry_run"`
	Label             string   `json:"label"`
	PreferMic         string   `json:"prefer_mic,omitempty"`
	DenyPatterns      []string `json:"deny_patterns"`
	SwiftSourcePath   string   `json:"swift_source_path"`
	BinaryPath        string   `json:"binary_path"`
	PlistPath         string   `json:"plist_path"`
	LogPath           string   `json:"log_path"`
	Installed         bool     `json:"installed"`
	Running           bool     `json:"running"`
	FixPICOSettings   bool     `json:"fix_pico_settings"`
	PICOSettingsFixed bool     `json:"pico_settings_fixed"`
	PICOSettingsPath  string   `json:"pico_settings_path,omitempty"`
	Commands          []string `json:"commands"`
}

// AudioGuardUninstallResult is returned by `spacepro mac audio-guard uninstall`.
type AudioGuardUninstallResult struct {
	DryRun        bool     `json:"dry_run"`
	Label         string   `json:"label"`
	PlistPath     string   `json:"plist_path"`
	BinaryPath    string   `json:"binary_path,omitempty"`
	BootoutRun    bool     `json:"bootout_run"`
	PlistRemoved  bool     `json:"plist_removed"`
	BinaryRemoved bool     `json:"binary_removed"`
	Commands      []string `json:"commands"`
}

func newAudioGuardStatusCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		label     string
		preferMic string
		binPath   string
	)
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Inspect zero-polling CoreAudio mic-guard LaunchAgent state, PID, live CoreAudio default input, and recent logs",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			home := hooks.homeDir()
			if binPath == "" {
				binPath = filepath.Join(home, ".local", "bin", "spacepro-mic-guard")
			}
			plistPath := filepath.Join(home, "Library", "LaunchAgents", label+".plist")
			logPath := filepath.Join(home, "Library", "Logs", "spacepro-mic-guard.log")

			report := AudioGuardStatusReport{
				Platform:     hooks.goos(),
				Label:        label,
				PlistPath:    plistPath,
				PlistExists:  hooks.pathExists(plistPath),
				BinaryPath:   binPath,
				BinaryExists: hooks.pathExists(binPath),
				LogPath:      logPath,
			}

			// Detect legacy s60-mic-guard plist when checking default label.
			if label == defaultAudioGuardLabel && !report.PlistExists {
				legacyPlist := filepath.Join(home, "Library", "LaunchAgents", legacyS60AudioGuardLabel+".plist")
				if hooks.pathExists(legacyPlist) {
					report.LegacyDetected = legacyS60AudioGuardLabel
					report.PlistPath = legacyPlist
					report.PlistExists = true
					report.Label = legacyS60AudioGuardLabel
					legacyBin := filepath.Join(home, ".local", "bin", "s60-mic-guard")
					if hooks.pathExists(legacyBin) {
						report.BinaryPath = legacyBin
						report.BinaryExists = true
					}
					report.LogPath = filepath.Join(home, "Library", "Logs", "s60-mic-guard.log")
				}
			}

			if hooks.goos() == "darwin" {
				loaded, running, pid := queryLaunchAgentState(ctx, app.Runner, hooks.uid(), report.Label)
				report.Loaded = loaded
				report.Running = running
				report.PID = pid
				report.CoreAudio = probeCoreAudio(ctx, app.Runner, hooks, report.BinaryPath, preferMic, parseCSVPatterns(defaultAudioGuardDenyPattern))
				if data, err := hooks.readFile(report.LogPath); err == nil {
					report.RecentLogs = tailLines(string(data), 10)
				}
			} else {
				report.CoreAudio = CoreAudioSnapshot{Source: "unavailable"}
			}

			return app.WriteResult(cmd, nil, report, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "macOS CoreAudio Mic Guard Status", color)
				cli.PrintKV(w, "LaunchAgent", report.Label)
				if report.Running {
					cli.PrintKV(w, "State", cli.Badge("ACTIVE", color)+fmt.Sprintf(" (pid=%d)", report.PID))
				} else if report.Loaded {
					cli.PrintKV(w, "State", cli.Badge("WARN", color)+" (loaded, not running)")
				} else {
					cli.PrintKV(w, "State", cli.Badge("OFFLINE", color))
				}
				cli.PrintKV(w, "Plist", fmt.Sprintf("%s (exists=%t)", report.PlistPath, report.PlistExists))
				cli.PrintKV(w, "Binary", fmt.Sprintf("%s (exists=%t)", report.BinaryPath, report.BinaryExists))
				if report.CoreAudio.DefaultInputName != "" {
					cli.PrintKV(w, "Default Input", fmt.Sprintf("%s (denied=%t)", report.CoreAudio.DefaultInputName, report.CoreAudio.DefaultIsDenied))
				}
				if report.CoreAudio.PreferredName != "" {
					mutedStr := "unknown"
					if report.CoreAudio.PreferredMuted != nil {
						mutedStr = fmt.Sprintf("%t", *report.CoreAudio.PreferredMuted)
					}
					cli.PrintKV(w, "Preferred Mic", fmt.Sprintf("%s (muted=%s)", report.CoreAudio.PreferredName, mutedStr))
				}
				if !report.Running {
					cli.PrintHint(w, "Install & start zero-polling CoreAudio guard: spacepro mac audio-guard install --prefer-mic \"<Your Mic Name>\"", color)
				}
			})
		},
	}

	cmd.Flags().StringVar(&label, "label", defaultAudioGuardLabel, "LaunchAgent label to inspect")
	cmd.Flags().StringVar(&preferMic, "prefer-mic", "", "Optional preferred physical microphone substring for CoreAudio snapshot")
	cmd.Flags().StringVar(&binPath, "bin-path", "", "Optional guard binary path (default: ~/.local/bin/spacepro-mic-guard)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newAudioGuardAuditCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		preferMic string
		denyMic   string
		binPath   string
	)
	cmd := &cobra.Command{
		Use:   "audit",
		Short: "Read-only audit of PICO Connect TMP/settings.json changeDefaultMic flag, live CoreAudio mute/default input, and guard health",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			patterns := parseCSVPatterns(denyMic)
			home := hooks.homeDir()
			if binPath == "" {
				binPath = filepath.Join(home, ".local", "bin", "spacepro-mic-guard")
			}

			report := AudioGuardAuditReport{
				Platform:     hooks.goos(),
				Status:       "ok",
				PreferMic:    preferMic,
				DenyPatterns: patterns,
				Checks:       []AuditItem{},
			}

			if hooks.goos() != "darwin" {
				report.CoreAudio = CoreAudioSnapshot{Source: "unavailable"}
				report.Checks = append(report.Checks, AuditItem{
					Name:    "platform",
					Status:  "info",
					Summary: fmt.Sprintf("Running on %s; CoreAudio and PICO Connect audio checks target macOS (darwin).", hooks.goos()),
				})
				return writeAudioGuardAudit(cmd, app, report)
			}

			// 1. Inspect PICO Connect TMP/settings.json (and fallback PICO Connect/settings.json).
			report.PICOConnectSettings = readPICOConnectAudioSettings(hooks, home)
			if !report.PICOConnectSettings.Found {
				report.Checks = append(report.Checks, AuditItem{
					Name:    "pico_connect_settings",
					Status:  "info",
					Summary: "PICO Connect settings.json not found under ~/Library/Application Support/PICO Connect TMP.",
				})
			} else if report.PICOConnectSettings.ChangeDefaultMic != nil && *report.PICOConnectSettings.ChangeDefaultMic {
				report.Status = "warn"
				report.Checks = append(report.Checks, AuditItem{
					Name:        "pico_connect_settings",
					Status:      "warn",
					Summary:     fmt.Sprintf("%s has audio.changeDefaultMic=true (PICO Connect hijacks macOS DefaultInput to PICO Virtual Mic on connect).", report.PICOConnectSettings.Path),
					Remediation: "Disable 'Switch to PICO Virtual Microphone' in PICO Connect or run `spacepro mac audio-guard install --fix-pico-settings`.",
				})
			} else {
				report.Checks = append(report.Checks, AuditItem{
					Name:    "pico_connect_settings",
					Status:  "ok",
					Summary: fmt.Sprintf("PICO Connect audio.changeDefaultMic is disabled (%s).", report.PICOConnectSettings.Path),
				})
			}

			// 2. Check PICO Connect / ps_server process activity.
			if res, err := app.Runner.Run(ctx, "ps", "-axo", "comm"); err == nil {
				low := strings.ToLower(res.Stdout)
				if strings.Contains(low, "pico connect") || strings.Contains(low, "ps_server") || strings.Contains(low, "pico streaming") {
					report.PICOConnectRunning = true
				}
			}

			// 3. Live CoreAudio default input & mute audit.
			report.CoreAudio = probeCoreAudio(ctx, app.Runner, hooks, binPath, preferMic, patterns)
			if report.CoreAudio.DefaultIsDenied {
				report.Status = "fail"
				report.Checks = append(report.Checks, AuditItem{
					Name:        "coreaudio_default_input",
					Status:      "warn",
					Summary:     fmt.Sprintf("macOS DefaultInput is currently hijacked by denied virtual mic %q.", report.CoreAudio.DefaultInputName),
					Remediation: "Install the zero-polling CoreAudio guard: `spacepro mac audio-guard install --prefer-mic \"<Your Physical Mic>\"`.",
				})
			} else if report.CoreAudio.DefaultInputName != "" {
				report.Checks = append(report.Checks, AuditItem{
					Name:    "coreaudio_default_input",
					Status:  "ok",
					Summary: fmt.Sprintf("DefaultInput is %q (not hijacked by PICO Virtual Mic).", report.CoreAudio.DefaultInputName),
				})
			} else {
				report.Checks = append(report.Checks, AuditItem{
					Name:    "coreaudio_default_input",
					Status:  "info",
					Summary: "Could not read live CoreAudio DefaultInput device.",
				})
			}

			if report.CoreAudio.PreferredMuted != nil && *report.CoreAudio.PreferredMuted {
				report.Status = "fail"
				report.Checks = append(report.Checks, AuditItem{
					Name:        "coreaudio_mic_mute",
					Status:      "warn",
					Summary:     fmt.Sprintf("Preferred microphone %q is currently MUTED in CoreAudio (classic PICO Connect / ps_server mute bug!).", report.CoreAudio.PreferredName),
					Remediation: "Unmute immediately and install `spacepro mac audio-guard install --prefer-mic \"" + report.CoreAudio.PreferredName + "\"`.",
				})
			} else if report.CoreAudio.InputVolumePct != nil && *report.CoreAudio.InputVolumePct == 0 {
				report.Status = "warn"
				report.Checks = append(report.Checks, AuditItem{
					Name:        "coreaudio_mic_mute",
					Status:      "warn",
					Summary:     "macOS system input volume is 0% (mic effectively muted).",
					Remediation: "Restore input volume and install `spacepro mac audio-guard install`.",
				})
			} else {
				report.Checks = append(report.Checks, AuditItem{
					Name:    "coreaudio_mic_mute",
					Status:  "ok",
					Summary: "Physical microphone input is unmuted.",
				})
			}

			// 4. LaunchAgent guard health (supports both new generic label and legacy s60-mic-guard).
			for _, candidate := range []string{defaultAudioGuardLabel, legacyS60AudioGuardLabel} {
				p := filepath.Join(home, "Library", "LaunchAgents", candidate+".plist")
				if hooks.pathExists(p) {
					report.GuardInstalled = true
					report.GuardLabel = candidate
					_, running, _ := queryLaunchAgentState(ctx, app.Runner, hooks.uid(), candidate)
					report.GuardRunning = running
					break
				}
			}
			if report.GuardRunning {
				report.Checks = append(report.Checks, AuditItem{
					Name:    "audio_guard_launchagent",
					Status:  "ok",
					Summary: fmt.Sprintf("Zero-polling CoreAudio LaunchAgent %q is active.", report.GuardLabel),
				})
			} else {
				if report.Status == "ok" {
					report.Status = "warn"
				}
				report.Checks = append(report.Checks, AuditItem{
					Name:        "audio_guard_launchagent",
					Status:      "warn",
					Summary:     "CoreAudio mic-guard LaunchAgent is not active.",
					Remediation: "Run `spacepro mac audio-guard install --prefer-mic \"<Your Physical Mic>\"` to compile and start the zero-polling guard.",
				})
			}

			return writeAudioGuardAudit(cmd, app, report)
		},
	}

	cmd.Flags().StringVar(&preferMic, "prefer-mic", "", "Preferred physical microphone name or UID substring")
	cmd.Flags().StringVar(&denyMic, "deny-mic", defaultAudioGuardDenyPattern, "Comma-separated denied virtual mic patterns")
	cmd.Flags().StringVar(&binPath, "bin-path", "", "Optional path to compiled spacepro-mic-guard binary")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func writeAudioGuardAudit(cmd *cobra.Command, app *cli.App, report AudioGuardAuditReport) error {
	return app.WriteResult(cmd, nil, report, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "macOS CoreAudio & PICO Connect Mic Audit", color)
		cli.PrintKV(w, "Overall Status", cli.Badge(report.Status, color))
		cli.PrintKV(w, "PICO Connect Active", fmt.Sprintf("%t", report.PICOConnectRunning))
		cli.PrintKV(w, "Guard Active", fmt.Sprintf("%t (%s)", report.GuardRunning, report.GuardLabel))
		fmt.Fprintln(w)
		rows := make([][]string, 0, len(report.Checks))
		for _, c := range report.Checks {
			rows = append(rows, []string{cli.Badge(c.Status, color), c.Name, c.Summary})
		}
		cli.PrintTable(w, []string{"STATUS", "CHECK", "SUMMARY"}, rows)
		for _, c := range report.Checks {
			if c.Remediation != "" && c.Status != "ok" {
				cli.PrintHint(w, c.Name+": "+c.Remediation, color)
			}
		}
	})
}

func newAudioGuardInstallCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		preferMic       string
		denyMic         string
		label           string
		binPath         string
		emitSwift       string
		fixPICOSettings bool
	)

	cmd := &cobra.Command{
		Use:   "install",
		Short: "Compile and install the zero-polling CoreAudio Swift LaunchAgent protecting your preferred microphone",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if hooks.goos() != "darwin" && !app.Options.DryRun {
				return cli.OfflineError("MACOS_ONLY", "`spacepro mac audio-guard install` targets macOS CoreAudio and launchd (darwin only).").
					WithRemediation("Pass --dry-run on non-macOS hosts to preview generated paths and commands.")
			}

			home := hooks.homeDir()
			if binPath == "" {
				binPath = filepath.Join(home, ".local", "bin", "spacepro-mic-guard")
			}
			swiftPath := emitSwift
			if swiftPath == "" {
				swiftPath = filepath.Join(home, ".config", "spacepro", "spacepro-mic-guard.swift")
			}
			plistPath := filepath.Join(home, "Library", "LaunchAgents", label+".plist")
			logPath := filepath.Join(home, "Library", "Logs", "spacepro-mic-guard.log")
			patterns := parseCSVPatterns(denyMic)
			uid := hooks.uid()
			domain := fmt.Sprintf("gui/%d", uid)
			serviceTarget := fmt.Sprintf("%s/%s", domain, label)

			compileArgs := []string{"-O", "-framework", "CoreAudio", "-framework", "Foundation", swiftPath, "-o", binPath}
			cmds := []string{
				"swiftc " + strings.Join(compileArgs, " "),
				fmt.Sprintf("launchctl bootout %s (ignore if not loaded)", serviceTarget),
				fmt.Sprintf("launchctl bootstrap %s %s", domain, plistPath),
				fmt.Sprintf("launchctl kickstart -k %s", serviceTarget),
			}

			res := AudioGuardInstallResult{
				DryRun:          app.Options.DryRun,
				Label:           label,
				PreferMic:       strings.TrimSpace(preferMic),
				DenyPatterns:    patterns,
				SwiftSourcePath: swiftPath,
				BinaryPath:      binPath,
				PlistPath:       plistPath,
				LogPath:         logPath,
				FixPICOSettings: fixPICOSettings,
				Commands:        cmds,
			}

			if app.Options.DryRun {
				return renderAudioGuardInstall(cmd, app, res)
			}

			if _, err := app.Runner.LookPath("swiftc"); err != nil {
				return cli.OfflineError("SWIFTC_NOT_FOUND", "`swiftc` compiler was not found in PATH.").
					WithRemediation("Install Xcode Command Line Tools (`xcode-select --install`) and re-run.")
			}

			for _, dir := range []string{filepath.Dir(swiftPath), filepath.Dir(binPath), filepath.Dir(plistPath), filepath.Dir(logPath)} {
				if err := hooks.mkdirAll(dir, 0o755); err != nil {
					return cli.RuntimeError("MKDIR_FAILED", fmt.Sprintf("Failed to create directory %s: %v", dir, err), err)
				}
			}

			if err := hooks.writeFile(swiftPath, []byte(AudioGuardSwiftSource), 0o600); err != nil {
				return cli.RuntimeError("WRITE_SWIFT_FAILED", fmt.Sprintf("Failed to write Swift guard source to %s: %v", swiftPath, err), err)
			}

			compRes, err := app.Runner.Run(ctx, "swiftc", compileArgs...)
			if err != nil {
				return cli.RuntimeError("SWIFTC_BUILD_FAILED", fmt.Sprintf("Failed to compile CoreAudio Swift guard: %s", strings.TrimSpace(compRes.Stderr)), err)
			}

			progArgs := []string{binPath}
			if res.PreferMic != "" {
				progArgs = append(progArgs, "--prefer-mic", res.PreferMic)
			}
			if len(patterns) > 0 {
				progArgs = append(progArgs, "--deny-mic", strings.Join(patterns, ","))
			}
			plistContent := renderLaunchAgentPlist(label, progArgs, logPath, 3, nil)
			if err := hooks.writeFile(plistPath, []byte(plistContent), 0o644); err != nil {
				return cli.RuntimeError("WRITE_PLIST_FAILED", fmt.Sprintf("Failed to write LaunchAgent plist %s: %v", plistPath, err), err)
			}

			_, _ = app.Runner.Run(ctx, "launchctl", "bootout", serviceTarget)
			if bRes, bErr := app.Runner.Run(ctx, "launchctl", "bootstrap", domain, plistPath); bErr != nil {
				return cli.RuntimeError("LAUNCHCTL_BOOTSTRAP_FAILED", fmt.Sprintf("launchctl bootstrap failed: %s", strings.TrimSpace(bRes.Stderr)), bErr)
			}
			_, _ = app.Runner.Run(ctx, "launchctl", "kickstart", "-k", serviceTarget)
			res.Installed = true
			_, running, _ := queryLaunchAgentState(ctx, app.Runner, uid, label)
			res.Running = running

			if fixPICOSettings {
				fixed, settingsPath, ferr := patchPICOConnectChangeDefaultMic(hooks, home)
				if ferr != nil {
					return ferr
				}
				res.PICOSettingsFixed = fixed
				res.PICOSettingsPath = settingsPath
			}

			return renderAudioGuardInstall(cmd, app, res)
		},
	}

	cmd.Flags().StringVar(&preferMic, "prefer-mic", "", "Preferred physical microphone name or CoreAudio UID substring (e.g. \"BOYA CastMic S60\"; auto-selects current non-PICO default if empty)")
	cmd.Flags().StringVar(&denyMic, "deny-mic", defaultAudioGuardDenyPattern, "Comma-separated virtual mic names/UIDs blocked from stealing DefaultInput")
	cmd.Flags().StringVar(&label, "label", defaultAudioGuardLabel, "macOS LaunchAgent label")
	cmd.Flags().StringVar(&binPath, "bin-path", "", "Compiled binary destination (default: ~/.local/bin/spacepro-mic-guard)")
	cmd.Flags().StringVar(&emitSwift, "emit-swift", "", "Path to write Swift source (default: ~/.config/spacepro/spacepro-mic-guard.swift)")
	cmd.Flags().BoolVar(&fixPICOSettings, "fix-pico-settings", false, "Also back up PICO Connect TMP/settings.json and set audio.changeDefaultMic=false")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func renderAudioGuardInstall(cmd *cobra.Command, app *cli.App, res AudioGuardInstallResult) error {
	return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
		title := "macOS CoreAudio Mic Guard Installed"
		if res.DryRun {
			title = "macOS CoreAudio Mic Guard Install Plan (Dry Run)"
		}
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "LaunchAgent", res.Label)
		prefer := res.PreferMic
		if prefer == "" {
			prefer = "(auto: active non-PICO physical mic)"
		}
		cli.PrintKV(w, "Preferred Mic", prefer)
		cli.PrintKV(w, "Denied Patterns", strings.Join(res.DenyPatterns, ", "))
		cli.PrintKV(w, "Binary", res.BinaryPath)
		cli.PrintKV(w, "LaunchAgent Plist", res.PlistPath)
		cli.PrintKV(w, "Log File", res.LogPath)
		if res.PICOSettingsFixed {
			cli.PrintKV(w, "PICO Connect Fix", fmt.Sprintf("audio.changeDefaultMic=false (%s)", res.PICOSettingsPath))
		}
		if res.DryRun {
			fmt.Fprintln(w, "Planned commands:")
			for _, c := range res.Commands {
				fmt.Fprintf(w, "  %s\n", c)
			}
		} else {
			cli.PrintKV(w, "Running", fmt.Sprintf("%t", res.Running))
		}
	})
}

func newAudioGuardUninstallCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		label        string
		binPath      string
		removeBinary bool
	)

	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Unload and remove the CoreAudio mic-guard LaunchAgent plist (and optionally its compiled binary)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			home := hooks.homeDir()
			if binPath == "" {
				binPath = filepath.Join(home, ".local", "bin", "spacepro-mic-guard")
			}
			plistPath := filepath.Join(home, "Library", "LaunchAgents", label+".plist")
			serviceTarget := fmt.Sprintf("gui/%d/%s", hooks.uid(), label)

			cmds := []string{
				fmt.Sprintf("launchctl bootout %s", serviceTarget),
				fmt.Sprintf("rm %s", plistPath),
			}
			if removeBinary {
				cmds = append(cmds, fmt.Sprintf("rm %s", binPath))
			}

			res := AudioGuardUninstallResult{
				DryRun:     app.Options.DryRun,
				Label:      label,
				PlistPath:  plistPath,
				BinaryPath: binPath,
				Commands:   cmds,
			}

			if app.Options.DryRun {
				return renderAudioGuardUninstall(cmd, app, res)
			}

			if err := app.RequireConfirm(
				fmt.Sprintf("unload and remove macOS LaunchAgent %s", label),
				fmt.Sprintf("spacepro mac audio-guard uninstall --label %s --confirm", label),
			); err != nil {
				return err
			}

			if hooks.goos() == "darwin" {
				_, _ = app.Runner.Run(ctx, "launchctl", "bootout", serviceTarget)
				res.BootoutRun = true
			}
			if hooks.pathExists(plistPath) {
				if err := hooks.removeFile(plistPath); err != nil {
					return cli.RuntimeError("REMOVE_PLIST_FAILED", fmt.Sprintf("Failed to remove %s: %v", plistPath, err), err)
				}
				res.PlistRemoved = true
			}
			if removeBinary && hooks.pathExists(binPath) {
				if err := hooks.removeFile(binPath); err != nil {
					return cli.RuntimeError("REMOVE_BINARY_FAILED", fmt.Sprintf("Failed to remove %s: %v", binPath, err), err)
				}
				res.BinaryRemoved = true
			}

			return renderAudioGuardUninstall(cmd, app, res)
		},
	}

	cmd.Flags().StringVar(&label, "label", defaultAudioGuardLabel, "LaunchAgent label to uninstall")
	cmd.Flags().StringVar(&binPath, "bin-path", "", "Compiled guard binary path (default: ~/.local/bin/spacepro-mic-guard)")
	cmd.Flags().BoolVar(&removeBinary, "remove-binary", false, "Also delete the compiled Swift binary")
	cli.AnnotateMutating(cmd, true)
	return cmd
}

func renderAudioGuardUninstall(cmd *cobra.Command, app *cli.App, res AudioGuardUninstallResult) error {
	return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
		title := "macOS CoreAudio Mic Guard Uninstalled"
		if res.DryRun {
			title = "macOS CoreAudio Mic Guard Uninstall Plan (Dry Run)"
		}
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "LaunchAgent", res.Label)
		cli.PrintKV(w, "Plist Removed", fmt.Sprintf("%t (%s)", res.PlistRemoved, res.PlistPath))
		cli.PrintKV(w, "Binary Removed", fmt.Sprintf("%t", res.BinaryRemoved))
	})
}

func parseCSVPatterns(csv string) []string {
	var out []string
	for _, part := range strings.Split(csv, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func matchesAnyPattern(text string, patterns []string) bool {
	low := strings.ToLower(text)
	for _, p := range patterns {
		if p != "" && strings.Contains(low, strings.ToLower(p)) {
			return true
		}
	}
	return false
}

var reLaunchctlPID = regexp.MustCompile(`\bpid\s*=\s*(\d+)`)

func queryLaunchAgentState(ctx context.Context, runner cli.CommandRunner, uid int, label string) (loaded bool, running bool, pid int) {
	target := fmt.Sprintf("gui/%d/%s", uid, label)
	res, err := runner.Run(ctx, "launchctl", "print", target)
	if err != nil {
		return false, false, 0
	}
	loaded = true
	if m := reLaunchctlPID.FindStringSubmatch(res.Stdout); len(m) == 2 {
		if n, perr := strconv.Atoi(m[1]); perr == nil && n > 0 {
			pid = n
			running = true
		}
	}
	if strings.Contains(res.Stdout, "state = running") {
		running = true
	}
	return loaded, running, pid
}

func readPICOConnectAudioSettings(hooks Hooks, home string) PICOConnectAudioSettings {
	candidates := []string{
		filepath.Join(home, "Library", "Application Support", "PICO Connect TMP", "settings.json"),
		filepath.Join(home, "Library", "Application Support", "PICO Connect", "settings.json"),
	}
	for _, p := range candidates {
		data, err := hooks.readFile(p)
		if err != nil {
			continue
		}
		var doc struct {
			Audio struct {
				Mic              *bool  `json:"mic"`
				Volume           *int   `json:"volume"`
				Output           string `json:"output"`
				ChangeDefaultMic *bool  `json:"changeDefaultMic"`
			} `json:"audio"`
		}
		if json.Unmarshal(data, &doc) == nil {
			return PICOConnectAudioSettings{
				Path:             p,
				Found:            true,
				ChangeDefaultMic: doc.Audio.ChangeDefaultMic,
				MicEnabled:       doc.Audio.Mic,
				Output:           doc.Audio.Output,
				Volume:           doc.Audio.Volume,
			}
		}
	}
	return PICOConnectAudioSettings{}
}

func patchPICOConnectChangeDefaultMic(hooks Hooks, home string) (bool, string, error) {
	settings := readPICOConnectAudioSettings(hooks, home)
	if !settings.Found {
		return false, "", nil
	}
	raw, err := hooks.readFile(settings.Path)
	if err != nil {
		return false, settings.Path, cli.RuntimeError("PICO_SETTINGS_READ_FAILED", fmt.Sprintf("Failed to read %s: %v", settings.Path, err), err)
	}
	backupPath := settings.Path + ".spacepro.bak"
	if err := hooks.writeFile(backupPath, raw, 0o600); err != nil {
		return false, settings.Path, cli.RuntimeError("PICO_SETTINGS_BACKUP_FAILED", fmt.Sprintf("Failed to save backup %s: %v", backupPath, err), err)
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return false, settings.Path, cli.RuntimeError("PICO_SETTINGS_PARSE_FAILED", fmt.Sprintf("Invalid JSON in %s: %v", settings.Path, err), err)
	}
	audioObj, ok := root["audio"].(map[string]any)
	if !ok {
		audioObj = map[string]any{}
		root["audio"] = audioObj
	}
	audioObj["changeDefaultMic"] = false
	updated, err := json.MarshalIndent(root, "", "\t")
	if err != nil {
		return false, settings.Path, cli.RuntimeError("PICO_SETTINGS_ENCODE_FAILED", "Failed to encode PICO Connect settings.json", err)
	}
	if err := hooks.writeFile(settings.Path, append(updated, '\n'), 0o600); err != nil {
		return false, settings.Path, cli.RuntimeError("PICO_SETTINGS_WRITE_FAILED", fmt.Sprintf("Failed to write %s: %v", settings.Path, err), err)
	}
	return true, settings.Path, nil
}

func probeCoreAudio(ctx context.Context, runner cli.CommandRunner, hooks Hooks, guardBin, preferMic string, denyPatterns []string) CoreAudioSnapshot {
	// 1. Prefer compiled CoreAudio Swift binary `--audit-json` for exact mute bit + scalar volume + UID.
	if guardBin != "" && hooks.pathExists(guardBin) {
		args := []string{"--audit-json"}
		if strings.TrimSpace(preferMic) != "" {
			args = append(args, "--prefer-mic", strings.TrimSpace(preferMic))
		}
		if len(denyPatterns) > 0 {
			args = append(args, "--deny-mic", strings.Join(denyPatterns, ","))
		}
		if res, err := runner.Run(ctx, guardBin, args...); err == nil {
			var parsed struct {
				DefaultInputID   uint32   `json:"defaultInputID"`
				DefaultInputUID  string   `json:"defaultInputUID"`
				DefaultInputName string   `json:"defaultInputName"`
				DefaultIsDenied  bool     `json:"defaultIsDenied"`
				PreferredFound   bool     `json:"preferredFound"`
				PreferredName    string   `json:"preferredName"`
				PreferredMuted   *bool    `json:"preferredMuted"`
				PreferredVolume  *float32 `json:"preferredVolume"`
				Inputs           []struct {
					ID             uint32   `json:"id"`
					UID            string   `json:"uid"`
					Name           string   `json:"name"`
					IsDefaultInput bool     `json:"isDefaultInput"`
					IsDenied       bool     `json:"isDenied"`
					IsPreferred    bool     `json:"isPreferred"`
					Muted          *bool    `json:"muted"`
					Volume         *float32 `json:"volume"`
				} `json:"inputs"`
			}
			if json.Unmarshal([]byte(res.Stdout), &parsed) == nil {
				snap := CoreAudioSnapshot{
					Source:           "guard_binary",
					DefaultInputID:   parsed.DefaultInputID,
					DefaultInputUID:  parsed.DefaultInputUID,
					DefaultInputName: parsed.DefaultInputName,
					DefaultIsDenied:  parsed.DefaultIsDenied,
					PreferredFound:   parsed.PreferredFound,
					PreferredName:    parsed.PreferredName,
					PreferredMuted:   parsed.PreferredMuted,
					PreferredVolume:  parsed.PreferredVolume,
				}
				for _, in := range parsed.Inputs {
					snap.Inputs = append(snap.Inputs, CoreAudioInputInfo{
						ID:             in.ID,
						UID:            in.UID,
						Name:           in.Name,
						IsDefaultInput: in.IsDefaultInput,
						IsDenied:       in.IsDenied,
						IsPreferred:    in.IsPreferred,
						Muted:          in.Muted,
						Volume:         in.Volume,
					})
				}
				return snap
			}
		}
	}

	// 2. Fallback: system_profiler SPAudioDataType -json + osascript input volume.
	snap := CoreAudioSnapshot{Source: "system_profiler"}
	if res, err := runner.Run(ctx, "system_profiler", "SPAudioDataType", "-json"); err == nil {
		var sp struct {
			SPAudioDataType []struct {
				Items []struct {
					Name         string `json:"_name"`
					InputCh      any    `json:"coreaudio_device_input"`
					DefaultInput string `json:"coreaudio_default_audio_input_device"`
				} `json:"_items"`
			} `json:"SPAudioDataType"`
		}
		if json.Unmarshal([]byte(res.Stdout), &sp) == nil {
			for _, grp := range sp.SPAudioDataType {
				for _, item := range grp.Items {
					if item.InputCh == nil {
						continue
					}
					isDef := strings.EqualFold(item.DefaultInput, "spaudio_yes")
					denied := matchesAnyPattern(item.Name, denyPatterns)
					pref := preferMic != "" && strings.Contains(strings.ToLower(item.Name), strings.ToLower(preferMic)) && !denied
					snap.Inputs = append(snap.Inputs, CoreAudioInputInfo{
						Name:           item.Name,
						IsDefaultInput: isDef,
						IsDenied:       denied,
						IsPreferred:    pref,
					})
					if isDef {
						snap.DefaultInputName = item.Name
						snap.DefaultIsDenied = denied
					}
					if pref {
						snap.PreferredFound = true
						snap.PreferredName = item.Name
					}
				}
			}
		}
	}
	if volRes, err := runner.Run(ctx, "osascript", "-e", "input volume of (get volume settings)"); err == nil {
		if n, perr := strconv.Atoi(strings.TrimSpace(volRes.Stdout)); perr == nil {
			snap.InputVolumePct = &n
		}
	}
	if len(snap.Inputs) == 0 && snap.DefaultInputName == "" && snap.InputVolumePct == nil {
		snap.Source = "unavailable"
	}
	return snap
}

func tailLines(content string, n int) []string {
	var all []string
	for _, line := range strings.Split(strings.ReplaceAll(content, "\r", ""), "\n") {
		if t := strings.TrimSpace(line); t != "" {
			all = append(all, t)
		}
	}
	if len(all) <= n {
		return all
	}
	return all[len(all)-n:]
}

func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// renderLaunchAgentPlist renders a user LaunchAgent plist. When env is non-empty it is
// emitted as an EnvironmentVariables dict (keys sorted for deterministic output); this is
// how the wear-guard agent pins PATH (launchd's default PATH is minimal) and ADB_SERIAL.
func renderLaunchAgentPlist(label string, programArgs []string, logPath string, throttleSec int, env map[string]string) string {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	b.WriteString("<plist version=\"1.0\">\n<dict>\n")
	fmt.Fprintf(&b, "    <key>Label</key>\n    <string>%s</string>\n", xmlEscape(label))
	b.WriteString("    <key>ProgramArguments</key>\n    <array>\n")
	for _, arg := range programArgs {
		fmt.Fprintf(&b, "        <string>%s</string>\n", xmlEscape(arg))
	}
	b.WriteString("    </array>\n")
	if len(env) > 0 {
		keys := make([]string, 0, len(env))
		for k := range env {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteString("    <key>EnvironmentVariables</key>\n    <dict>\n")
		for _, k := range keys {
			fmt.Fprintf(&b, "        <key>%s</key>\n        <string>%s</string>\n", xmlEscape(k), xmlEscape(env[k]))
		}
		b.WriteString("    </dict>\n")
	}
	b.WriteString("    <key>RunAtLoad</key>\n    <true/>\n")
	b.WriteString("    <key>KeepAlive</key>\n    <true/>\n")
	fmt.Fprintf(&b, "    <key>ThrottleInterval</key>\n    <integer>%d</integer>\n", throttleSec)
	fmt.Fprintf(&b, "    <key>StandardOutPath</key>\n    <string>%s</string>\n", xmlEscape(logPath))
	fmt.Fprintf(&b, "    <key>StandardErrorPath</key>\n    <string>%s</string>\n", xmlEscape(logPath))
	b.WriteString("</dict>\n</plist>\n")
	return b.String()
}
