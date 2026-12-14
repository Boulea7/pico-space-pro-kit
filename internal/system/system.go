package system

import (
	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// RegisterSystemCommands attaches the `spacepro system` command tree.
func RegisterSystemCommands(root *cobra.Command, app *cli.App) {
	sysCmd := cli.NewGroupCommand(
		"system",
		"Read-only hardware/boot/sensor audits, phantom-process fix, audio doctor, redacted support bundles, and Store preflight",
		"Safe system inspection and remediation commands for PICO Space Pro (PICO OS 6 / Android 16).",
	)

	sysCmd.AddCommand(
		newRootCheckCmd(app),
		newRootPlanCmd(app),
		newSensorsCmd(app),
		newPhantomFixCmd(app),
		newAudioDoctorCmd(app),
		newVerifyAPKCmd(app),
		newSmokeCmd(app),
		newApkAuditCmd(app),
		newApkCompareCmd(app),
		newSupportBundleCmd(app),
		newPreflightCmd(app),
	)

	root.AddCommand(sysCmd)
	registerAPK(root, app)
}
