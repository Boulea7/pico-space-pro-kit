// Package app implements the `spacepro app` command group: read-only package
// inventory/inspection and guarded Android app lifecycle actions (install,
// launch, stop, uninstall, clear, grant, and the one-click accept pipeline).
//
// Every mutating leaf defaults to an explicit confirmation gate (exit code 4
// on non-interactive stdin without --confirm/--yes) and supports --dry-run
// plans. All device access goes through internal/adb.Client over the injectable
// cli.CommandRunner so the whole tree is unit-testable with cli.FakeRunner.
package app

import (
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// AppHooks injects host-side dependencies so pipeline orchestration can be
// exercised deterministically in unit tests (mirrors the gaming hooks pattern).
type AppHooks struct {
	// Sleep backs the accept pipeline's settle wait; defaults to time.Sleep.
	Sleep func(time.Duration)
	// WriteFile persists the accept screenshot; defaults to os.WriteFile.
	WriteFile func(name string, data []byte) error
	// Now supplies timestamps for default screenshot paths; defaults to time.Now.
	Now func() time.Time
}

func (h AppHooks) withDefaults() AppHooks {
	if h.Sleep == nil {
		h.Sleep = time.Sleep
	}
	if h.WriteFile == nil {
		h.WriteFile = func(name string, data []byte) error {
			return os.WriteFile(name, data, 0o644)
		}
	}
	if h.Now == nil {
		h.Now = time.Now
	}
	return h
}

// RegisterAppCommands attaches the `spacepro app` command tree to root.
func RegisterAppCommands(root *cobra.Command, app *cli.App) {
	RegisterAppCommandsWithHooks(root, app, AppHooks{})
}

// RegisterAppCommandsWithHooks attaches the `spacepro app` tree with injected hooks.
func RegisterAppCommandsWithHooks(root *cobra.Command, app *cli.App, hooks AppHooks) {
	hooks = hooks.withDefaults()

	appCmd := appGroup(root)

	appCmd.AddCommand(
		newListCmd(app),
		newInfoCmd(app),
		newInstallCmd(app),
		newLaunchCmd(app),
		newStopCmd(app),
		newUninstallCmd(app),
		newClearCmd(app),
		newGrantCmd(app),
		newAcceptCmd(app, hooks),
	)

}

// appGroup returns the shared `spacepro app` group, creating it on first use.
// Several packages attach leaves to this group, so registration must not add a
// second top-level `app` command.
func appGroup(root *cobra.Command) *cobra.Command {
	for _, c := range root.Commands() {
		if c.Name() == "app" {
			return c
		}
	}
	g := cli.NewGroupCommand("app", "Build, install and manage PICO Space Pro apps", "Application tools for PICO Space Pro: reproducible Android/Go builds with toolchain discovery, JUnit stats and artifact hashes, plus rootless install/launch/stop/uninstall/clear/grant lifecycle actions. Read-only commands are safe for MCP --readonly; every headset write supports --dry-run and requires --confirm/--yes (or answer y at the interactive [y/N] prompt).")
	root.AddCommand(g)
	return g
}

// packageNameRe validates Android package IDs (e.g. com.example.app).
var packageNameRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`)

// permissionNameRe validates Android permission names (e.g. android.permission.CAMERA).
var permissionNameRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*){1,}$`)

func validatePackageName(pkg string) error {
	if !packageNameRe.MatchString(strings.TrimSpace(pkg)) {
		return cli.ValidationError("INVALID_PACKAGE_NAME", "Invalid Android package name: "+pkg)
	}
	return nil
}

func validatePermissionName(perm string) error {
	if !permissionNameRe.MatchString(strings.TrimSpace(perm)) {
		return cli.ValidationError("INVALID_PERMISSION", "Invalid Android permission name: "+perm)
	}
	return nil
}

// resolveAppClient performs the standard adb client resolution and records
// device context on the App so error envelopes carry device metadata.
func resolveAppClient(cmd *cobra.Command, app *cli.App) (*adb.Client, *cli.DeviceInfo, error) {
	ctx := cmd.Context()
	client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
	if err != nil {
		return nil, nil, err
	}
	devInfo := adb.ToDeviceInfo(dev, "")
	app.SetLastDevice(devInfo)
	return client, devInfo, nil
}

// shellQuote quotes a single token for the device-side /bin/sh used by `adb shell`.
func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	if regexp.MustCompile(`^[A-Za-z0-9_./:@%+=,-]+$`).MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// plannedShellLine renders the full human-readable adb command for a shell
// fragment (e.g. "am force-stop com.example.app"), including the -s serial.
func plannedShellLine(client *adb.Client, shellFragment string) string {
	args := client.Args("shell", shellFragment)
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, client.Binary)
	for _, a := range args {
		parts = append(parts, shellQuote(a))
	}
	return strings.Join(parts, " ")
}

// plannedArgvLine renders a non-shell adb argv (e.g. install ...) as a command line.
func plannedArgvLine(client *adb.Client, adbArgs ...string) string {
	args := client.Args(adbArgs...)
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, client.Binary)
	for _, a := range args {
		parts = append(parts, shellQuote(a))
	}
	return strings.Join(parts, " ")
}

// confirmOrPlan is the shared write-gate: dry-run callers get the plan without
// confirmation; real invocations must pass RequireConfirm (exit 4 otherwise).
func confirmOrPlan(app *cli.App, dryRun bool, action, nextCmd string) error {
	if dryRun {
		return nil
	}
	return app.RequireConfirm(action, nextCmd)
}
