package mac

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// MacOnlyErrorCode is the stable machine-readable error code returned when a
// `spacepro mac` capability is invoked on a non-macOS host. It is part of the
// public Envelope contract and the MCP tool error surface; treat it like a
// schema field when renaming or removing it.
const MacOnlyErrorCode = "MACOS_ONLY"

// installMacPlatformGuard attaches the macOS-only boundary to the mac group.
// The guard runs for every leaf capability (display-check, watch-check,
// keepawake/* and audio-guard/*) through the same Cobra execution path used
// by the human TTY CLI, the --json/NDJSON Envelope and the stdio MCP server
// (which executes the same root with SetArgs). The group command itself and
// unknown subcommands routed to cli.GroupRunE are left to the normal help and
// UNKNOWN_COMMAND flow.
func installMacPlatformGuard(macCmd *cobra.Command, hooks Hooks) {
	macCmd.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		if cmd == macCmd {
			return nil
		}
		return ensureMacOS(hooks)
	}
}

// ensureMacOS fails fast with an explicit, actionable error when the injected
// host platform is not darwin. Production hooks leave GOOS empty, so
// Hooks.goos() resolves it to runtime.GOOS; tests inject "windows" or
// "linux" to exercise the degradation without cross-compiling or a Windows
// host (T17; real Windows-host verification is tracked as U7).
func ensureMacOS(hooks Hooks) error {
	if hooks.goos() == "darwin" {
		return nil
	}
	platform := hooks.goos()
	return cli.RuntimeError(
		MacOnlyErrorCode,
		fmt.Sprintf(
			"The `spacepro mac` capability group is only supported on macOS; the current host platform is %q. "+
				"These commands drive macOS-only subsystems (CoreAudio through the embedded Swift guard, launchd and caffeinate keepawake, "+
				"system_profiler/CoreGraphics display inventory, sharingd Watch-unlock evidence and /etc/pam.d audits). "+
				"On this platform use the cross-platform device, wireless, cast or xr command groups, or run the mac checks on a Mac.",
			platform,
		),
		nil,
	).WithRemediation("Run the `spacepro mac ...` command on a macOS host, or choose a cross-platform group such as `spacepro device`, `spacepro wireless`, `spacepro cast` or `spacepro xr` on this host.")
}
