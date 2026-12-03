package mac

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const defaultWearGuardLabel = "local.spacepro.wear-guard"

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
	DryRun       bool     `json:"dry_run"`
	Label        string   `json:"label"`
	SpaceproBin  string   `json:"spacepro_bin"`
	IntervalSec  int      `json:"interval_sec"`
	HoldSec      int      `json:"hold_sec"`
	PlistPath    string   `json:"plist_path"`
	LogPath      string   `json:"log_path"`
	Installed    bool     `json:"installed"`
	Running      bool     `json:"running"`
	Commands     []string `json:"commands"`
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
		Short: "Install LaunchAgent (local.spacepro.wear-guard) running `spacepro mac keepawake --follow-wear`",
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

			progArgs := []string{
				bin, "mac", "keepawake",
				"--follow-wear",
				fmt.Sprintf("--interval=%ds", intervalSec),
				fmt.Sprintf("--hold=%ds", holdSec),
			}
			cmds := []string{
				fmt.Sprintf("launchctl bootout %s (ignore if not loaded)", target),
				fmt.Sprintf("launchctl bootstrap %s %s", domain, plistPath),
				fmt.Sprintf("launchctl kickstart -k %s", target),
			}

			res := KeepAwakeServiceInstallResult{
				DryRun:      app.Options.DryRun,
				Label:       label,
				SpaceproBin: bin,
				IntervalSec: intervalSec,
				HoldSec:     holdSec,
				PlistPath:   plistPath,
				LogPath:     logPath,
				Commands:    cmds,
			}

			if app.Options.DryRun {
				return app.WriteResult(cmd, nil, res, nil)
			}

			for _, dir := range []string{filepath.Dir(plistPath), filepath.Dir(logPath)} {
				if err := hooks.mkdirAll(dir, 0o755); err != nil {
					return cli.RuntimeError("MKDIR_FAILED", fmt.Sprintf("Failed to create %s: %v", dir, err), err)
				}
			}
			plistContent := renderLaunchAgentPlist(label, progArgs, logPath, 5)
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
				cli.PrintKV(w, "Running", fmt.Sprintf("%t", res.Running))
			})
		},
	}

	cmd.Flags().StringVar(&label, "label", defaultWearGuardLabel, "LaunchAgent label")
	cmd.Flags().StringVar(&spaceproBin, "spacepro-bin", "", "Path to spacepro binary (auto-detected if omitted)")
	cmd.Flags().IntVar(&intervalSec, "interval-sec", 20, "Wear-state poll interval in seconds")
	cmd.Flags().IntVar(&holdSec, "hold-sec", 45, "Per-refresh caffeinate hold duration in seconds")
	cli.AnnotateMutating(cmd, false)
	return cmd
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
