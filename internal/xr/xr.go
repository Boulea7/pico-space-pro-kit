package xr

import (
	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/assistant"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// RegisterXRCommands attaches the `spacepro xr` command tree.
func RegisterXRCommands(root *cobra.Command, app *cli.App) {
	xrCmd := cli.NewGroupCommand(
		"xr",
		"OpenXR/input probes, App Functions, first-class system/view/clipboard/input commands, display modes, WebSpatial dev, Perfetto, workspace presets, scene-inspector, a11y, spatial capture, soak-test, and pico-cli wrappers",
		"Developer and spatial workflow commands for PICO Space Pro (PICO OS 6 / OpenXR / WebSpatial M138 / WorldSpace / DP_IN dock / Scene Inspector / A11Y / 4K VR Demo Capture).",
	)

	xrCmd.AddCommand(
		newOpenXRProbeCmd(app),
		newAppFunctionCmd(app),
		newDisplayCmd(app),
		newHLSystemCmd(app),
		newHLViewCmd(app),
		newHLScreenshotCmd(app),
		newHLClipboardCmd(app),
		newHLInputCmd(app),
		newAnchorsCmd(app),
		newConnectCmd(app),
		newTrackerCmd(app),
		assistant.NewAssistantGroup(app),
		newWebSpatialDevCmd(app),
		newPerfettoCmd(app),
		newWorkspaceCmd(app),
		newDockStatusCmd(app),
		newDockCmd(app),
		newSceneInspectCmd(app),
		newA11yAuditCmd(app),
		newCaptureShotCmd(app),
		newWakeShotCmd(app),
		newCaptureVideoCmd(app),
		newInputProbeCmd(app),
		newSoakTestCmd(app),
		newSoakReportCmd(app),
		newInteractCmd(app),
		newSpatialMLCmd(app),
		newScaffoldCmd(app),
		newEmulatorCmd(app),
		newOTAForensicsCmd(app),
		newSpatialTreeCmd(app),
	)

	root.AddCommand(xrCmd)
}
