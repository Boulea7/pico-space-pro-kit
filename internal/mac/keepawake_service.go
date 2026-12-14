package mac

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const defaultWearGuardLabel = "local.spacepro.wear-guard"

// wearGuardLaunchPath is the PATH pinned into the wear-guard LaunchAgent plist.
// launchd starts user agents with a minimal PATH, which otherwise hides Homebrew and
// platform-tools adb; the adb client additionally falls back to the absolute paths.
const wearGuardLaunchPath = "/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin"

// Serial resolution sources reported in KeepAwakeServiceInstallResult.SerialSource.
const (
	serialSourceDeviceFlag = "device_flag"    // --device / -s
	serialSourceADBSerial  = "adb_serial_env" // ADB_SERIAL environment variable
	serialSourceADBDevices = "adb_devices"    // auto-selected from `adb devices -l`
)

// KeepAwakeServiceStatus is returned by `spacepro mac keepawake status`.
type KeepAwakeServiceStatus struct {
	Platform    string   `json:"platform"`
	Label       string   `json:"label"`
	PlistPath   string   `json:"plist_path"`
	PlistExists bool     `json:"plist_exists"`
	LogPath     string   `json:"log_path"`
	Loaded      bool     `json:"loaded"`
	Running     bool     `json:"running"`
	PID         int      `json:"pid,omitempty"`
	RecentLogs  []string `json:"recent_logs,omitempty"`
}

// KeepAwakeServiceInstallResult is returned by `spacepro mac keepawake install`.
type KeepAwakeServiceInstallResult struct {
	DryRun           bool              `json:"dry_run"`
	Label            string            `json:"label"`
	SpaceproBin      string            `json:"spacepro_bin"`
	IntervalSec      int               `json:"interval_sec"`
	HoldSec          int               `json:"hold_sec"`
	Serial           string            `json:"serial"`
	SerialSource     string            `json:"serial_source,omitempty"`
	Environment      map[string]string `json:"environment,omitempty"`
	ProgramArguments []string          `json:"program_arguments,omitempty"`
	PlistPath        string            `json:"plist_path"`
	LogPath          string            `json:"log_path"`
	Installed        bool              `json:"installed"`
	Running          bool              `json:"running"`
	Commands         []string          `json:"commands"`
	Warnings         []string          `json:"warnings,omitempty"`
}

// resolveWearGuardSerial pins the ADB serial baked into the wear-guard LaunchAgent
// and returns transport-durability warnings for the install plan. Priority: the
// global --device/-s flag, the ADB_SERIAL environment variable (both via
// app.DeviceSerial()), then a live `adb devices -l` selection that prefers the
// single USB transport when one headset exposes USB + Wi-Fi. Multiple distinct
// online devices require an explicit --device (the adb resolver returns
// MULTIPLE_DEVICES, exit 2). A USB-shaped pin always carries a warning because
// that transport disappears when the cable is unplugged; the long-running loop
// additionally fails over to a surviving network transport (see wearPoller).
func resolveWearGuardSerial(ctx context.Context, app *cli.App) (serial, source string, warnings []string, err error) {
	if s := strings.TrimSpace(app.Options.Device); s != "" {
		return s, serialSourceDeviceFlag, wearPinWarnings(s, nil), nil
	}
	if s := strings.TrimSpace(app.DeviceSerial()); s != "" {
		return s, serialSourceADBSerial, wearPinWarnings(s, nil), nil
	}
	client := adb.NewClient(app.Runner, "")
	devices, derr := client.Devices(ctx)
	if derr != nil {
		return "", "", nil, derr
	}
	dev, rerr := client.ResolveDeviceFromList(devices)
	if rerr != nil {
		return "", "", nil, rerr
	}
	return dev.Serial, serialSourceADBDevices, wearPinWarnings(dev.Serial, devices), nil
}

// wearPinWarnings returns the install-plan advisory list for a resolved pin.
func wearPinWarnings(serial string, devices []adb.Device) []string {
	if msg := wearUSBTransportWarning(serial, devices); msg != "" {
		return []string{msg}
	}
	return nil
}

// KeepAwakeServiceUninstallResult is returned by `spacepro mac keepawake uninstall`.
type KeepAwakeServiceUninstallResult struct {
	DryRun       bool     `json:"dry_run"`
	Label        string   `json:"label"`
	PlistPath    string   `json:"plist_path"`
	BootoutRun   bool     `json:"bootout_run"`
	PlistRemoved bool     `json:"plist_removed"`
	Commands     []string `json:"commands"`
}

func attachKeepAwakeServiceSubcommands(parent *cobra.Command, app *cli.App, hooks Hooks) {
	parent.AddCommand(
		newKeepAwakeStatusCmd(app, hooks),
		newKeepAwakeInstallCmd(app, hooks),
		newKeepAwakeUninstallCmd(app, hooks),
	)
}

func newKeepAwakeStatusCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var label string
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Inspect the wear-coupled macOS keepawake LaunchAgent (local.spacepro.wear-guard)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			home := hooks.homeDir()
			plistPath := filepath.Join(home, "Library", "LaunchAgents", label+".plist")
			logPath := filepath.Join(home, "Library", "Logs", "spacepro-wear-guard.log")

			res := KeepAwakeServiceStatus{
				Platform:    hooks.goos(),
				Label:       label,
				PlistPath:   plistPath,
				PlistExists: hooks.pathExists(plistPath),
				LogPath:     logPath,
			}
			if hooks.goos() == "darwin" {
				loaded, running, pid := queryLaunchAgentState(ctx, app.Runner, hooks.uid(), label)
				res.Loaded = loaded
				res.Running = running
				res.PID = pid
				if data, err := hooks.readFile(logPath); err == nil {
					res.RecentLogs = tailLines(string(data), 10)
				}
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Wear-Coupled KeepAwake LaunchAgent Status", color)
				cli.PrintKV(w, "Label", res.Label)
				if res.Running {
					cli.PrintKV(w, "State", cli.Badge("ACTIVE", color)+fmt.Sprintf(" (pid=%d)", res.PID))
				} else {
					cli.PrintKV(w, "State", cli.Badge("OFFLINE", color))
				}
				cli.PrintKV(w, "Plist", fmt.Sprintf("%s (exists=%t)", res.PlistPath, res.PlistExists))
				cli.PrintKV(w, "Log", res.LogPath)
			})
		},
	}
	cmd.Flags().StringVar(&label, "label", defaultWearGuardLabel, "LaunchAgent label to inspect")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newKeepAwakeInstallCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		label       string
		spaceproBin string
		intervalSec int
		holdSec     int
	)
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Install LaunchAgent (local.spacepro.wear-guard) running `spacepro mac keepawake --follow-wear` with pinned PATH and ADB_SERIAL",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if intervalSec < 1 {
				return cli.ValidationError("INVALID_INTERVAL", "--interval-sec must be >= 1.")
			}
			if holdSec < 5 {
				return cli.ValidationError("INVALID_HOLD", "--hold-sec must be >= 5.")
			}
			if hooks.goos() != "darwin" && !app.Options.DryRun {
				return cli.OfflineError("MACOS_ONLY", "`spacepro mac keepawake install` targets macOS launchd (darwin only).")
			}

			// Read-current-state: resolve and pin the target serial BEFORE rendering the plan.
			// This is a strictly read-only `adb devices -l` probe (or the explicit flag/env).
			serial, serialSource, warnings, err := resolveWearGuardSerial(ctx, app)
			if err != nil {
				return err
			}

			home := hooks.homeDir()
			bin := strings.TrimSpace(spaceproBin)
			if bin == "" {
				if p, err := app.Runner.LookPath("spacepro"); err == nil && p != "" {
					bin = p
				} else if exe, err := os.Executable(); err == nil && exe != "" {
					bin = exe
				} else {
					bin = filepath.Join(home, ".local", "bin", "spacepro")
				}
			}

			plistPath := filepath.Join(home, "Library", "LaunchAgents", label+".plist")
			logPath := filepath.Join(home, "Library", "Logs", "spacepro-wear-guard.log")
			uid := hooks.uid()
			domain := fmt.Sprintf("gui/%d", uid)
			target := fmt.Sprintf("%s/%s", domain, label)

			// The installed agent invokes the same CLI with the serial pinned on argv AND in
			// EnvironmentVariables, so bare `adb` calls inside the loop never hit the
			// multi-transport "more than one device" failure.
			progArgs := []string{
				bin, "mac", "keepawake",
				"--follow-wear",
				fmt.Sprintf("--interval=%ds", intervalSec),
				fmt.Sprintf("--hold=%ds", holdSec),
				"--device", serial,
			}
			envVars := map[string]string{
				"PATH":       wearGuardLaunchPath,
				"ADB_SERIAL": serial,
			}
			cmds := []string{
				fmt.Sprintf("launchctl bootout %s (ignore if not loaded)", target),
				fmt.Sprintf("launchctl bootstrap %s %s", domain, plistPath),
				fmt.Sprintf("launchctl kickstart -k %s", target),
			}

			res := KeepAwakeServiceInstallResult{
				DryRun:           app.Options.DryRun,
				Label:            label,
				SpaceproBin:      bin,
				IntervalSec:      intervalSec,
				HoldSec:          holdSec,
				Serial:           serial,
				SerialSource:     serialSource,
				Environment:      envVars,
				ProgramArguments: progArgs,
				PlistPath:        plistPath,
				LogPath:          logPath,
				Commands:         cmds,
				Warnings:         warnings,
			}

			// Dry-run renders the full plan (plist env + argv + launchctl steps) and never
			// requires confirmation or touches the host.
			if app.Options.DryRun {
				return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
					renderKeepAwakeInstallPlan(w, res, color)
				})
			}

			if err := app.RequireConfirm(
				fmt.Sprintf("write and load the wear-guard LaunchAgent %s with pinned ADB serial %s", label, cli.RedactString(serial)),
				fmt.Sprintf("spacepro mac keepawake install --device %s --confirm", serial),
			); err != nil {
				return err
			}

			for _, dir := range []string{filepath.Dir(plistPath), filepath.Dir(logPath)} {
				if err := hooks.mkdirAll(dir, 0o755); err != nil {
					return cli.RuntimeError("MKDIR_FAILED", fmt.Sprintf("Failed to create %s: %v", dir, err), err)
				}
			}
			plistContent := renderLaunchAgentPlist(label, progArgs, logPath, 5, envVars)
			if err := hooks.writeFile(plistPath, []byte(plistContent), 0o644); err != nil {
				return cli.RuntimeError("WRITE_PLIST_FAILED", fmt.Sprintf("Failed to write %s: %v", plistPath, err), err)
			}
			_, _ = app.Runner.Run(ctx, "launchctl", "bootout", target)
			if bRes, bErr := app.Runner.Run(ctx, "launchctl", "bootstrap", domain, plistPath); bErr != nil {
				return cli.RuntimeError("LAUNCHCTL_BOOTSTRAP_FAILED", fmt.Sprintf("launchctl bootstrap failed: %s", strings.TrimSpace(bRes.Stderr)), bErr)
			}
			_, _ = app.Runner.Run(ctx, "launchctl", "kickstart", "-k", target)
			res.Installed = true
			_, running, _ := queryLaunchAgentState(ctx, app.Runner, uid, label)
			res.Running = running

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Wear-Coupled KeepAwake LaunchAgent Installed", color)
				cli.PrintKV(w, "Label", res.Label)
				cli.PrintKV(w, "Plist", res.PlistPath)
				cli.PrintKV(w, "Pinned Serial", cli.RedactString(res.Serial)+fmt.Sprintf(" (source=%s)", res.SerialSource))
				cli.PrintKV(w, "PATH", res.Environment["PATH"])
				cli.PrintKV(w, "Running", fmt.Sprintf("%t", res.Running))
				for _, warn := range res.Warnings {
					cli.PrintWarning(w, cli.RedactString(warn), color)
				}
				cli.PrintHint(w, "Verify: launchctl list | grep spacepro.wear ; tail -f "+res.LogPath, color)
			})
		},
	}

	cmd.Flags().StringVar(&label, "label", defaultWearGuardLabel, "LaunchAgent label")
	cmd.Flags().StringVar(&spaceproBin, "spacepro-bin", "", "Path to spacepro binary (auto-detected if omitted)")
	cmd.Flags().IntVar(&intervalSec, "interval-sec", 20, "Wear-state poll interval in seconds")
	cmd.Flags().IntVar(&holdSec, "hold-sec", 45, "Per-refresh caffeinate hold duration in seconds")
	// --device/-s and ADB_SERIAL are the root persistent flags/env and pin the serial baked
	// into the generated plist and service argv; omit to auto-select the single online USB
	// headset (multiple devices require an explicit --device).
	cli.AnnotateMutating(cmd, true)
	return cmd
}

// renderKeepAwakeInstallPlan renders the dry-run/install plan in human TTY mode.
func renderKeepAwakeInstallPlan(w io.Writer, res KeepAwakeServiceInstallResult, color bool) {
	title := "Wear-Coupled KeepAwake LaunchAgent Install Plan (DRY RUN)"
	if !res.DryRun {
		title = "Wear-Coupled KeepAwake LaunchAgent Install Plan"
	}
	cli.PrintHeader(w, title, color)
	cli.PrintKV(w, "Label", res.Label)
	cli.PrintKV(w, "Spacepro Bin", res.SpaceproBin)
	cli.PrintKV(w, "Pinned Serial", cli.RedactString(res.Serial)+fmt.Sprintf(" (source=%s)", res.SerialSource))
	cli.PrintKV(w, "Interval / Hold", fmt.Sprintf("%ds / %ds", res.IntervalSec, res.HoldSec))
	cli.PrintKV(w, "Plist Path", res.PlistPath)
	cli.PrintKV(w, "Log Path", res.LogPath)
	cli.PrintKV(w, "Environment PATH", res.Environment["PATH"])
	fmt.Fprintln(w)
	cli.PrintHeader(w, "ProgramArguments", color)
	for _, arg := range res.ProgramArguments {
		fmt.Fprintf(w, "  %s\n", cli.RedactString(arg))
	}
	fmt.Fprintln(w)
	cli.PrintHeader(w, "Planned launchctl Commands", color)
	for _, c := range res.Commands {
		fmt.Fprintf(w, "  %s\n", c)
	}
	for _, warn := range res.Warnings {
		cli.PrintWarning(w, cli.RedactString(warn), color)
	}
	if res.DryRun {
		fmt.Fprintln(w)
		cli.PrintHint(w, "Re-run without --dry-run and add --confirm to write the plist and load the agent.", color)
	}
}

func newKeepAwakeUninstallCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var label string
	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Unload and remove the wear-coupled keepawake LaunchAgent (local.spacepro.wear-guard)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			home := hooks.homeDir()
			plistPath := filepath.Join(home, "Library", "LaunchAgents", label+".plist")
			target := fmt.Sprintf("gui/%d/%s", hooks.uid(), label)

			res := KeepAwakeServiceUninstallResult{
				DryRun:    app.Options.DryRun,
				Label:     label,
				PlistPath: plistPath,
				Commands: []string{
					fmt.Sprintf("launchctl bootout %s", target),
					fmt.Sprintf("rm %s", plistPath),
				},
			}
			if app.Options.DryRun {
				return app.WriteResult(cmd, nil, res, nil)
			}
			if err := app.RequireConfirm(
				fmt.Sprintf("unload and remove macOS LaunchAgent %s", label),
				fmt.Sprintf("spacepro mac keepawake uninstall --label %s --confirm", label),
			); err != nil {
				return err
			}
			if hooks.goos() == "darwin" {
				_, _ = app.Runner.Run(ctx, "launchctl", "bootout", target)
				res.BootoutRun = true
			}
			if hooks.pathExists(plistPath) {
				if err := hooks.removeFile(plistPath); err != nil {
					return cli.RuntimeError("REMOVE_PLIST_FAILED", fmt.Sprintf("Failed to remove %s: %v", plistPath, err), err)
				}
				res.PlistRemoved = true
			}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Wear-Coupled KeepAwake LaunchAgent Uninstalled", color)
				cli.PrintKV(w, "Label", res.Label)
				cli.PrintKV(w, "Plist Removed", fmt.Sprintf("%t", res.PlistRemoved))
			})
		},
	}
	cmd.Flags().StringVar(&label, "label", defaultWearGuardLabel, "LaunchAgent label to remove")
	cli.AnnotateMutating(cmd, true)
	return cmd
}
