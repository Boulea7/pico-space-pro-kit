package xr

import (
	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// RegisterXRCommands attaches the `spacepro xr` command tree.
func RegisterXRCommands(root *cobra.Command, app *cli.App) {
	xrCmd := cli.NewGroupCommand(
		"xr",
		"OpenXR runtime probes, safe-tiered App Functions, WebSpatial dev, Perfetto, workspace presets, and dock status",
		"Developer and spatial workflow commands for PICO Space Pro (PICO OS 6 / OpenXR / WebSpatial M138 / WorldSpace / DP_IN dock).",
	)

	xrCmd.AddCommand(
		newOpenXRProbeCmd(app),
		newAppFunctionCmd(app),
		newWebSpatialDevCmd(app),
		newPerfettoCmd(app),
		newWorkspaceCmd(app),
		newDockStatusCmd(app),
	)

	root.AddCommand(xrCmd)
}
