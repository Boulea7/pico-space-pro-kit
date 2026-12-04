package xr

import (
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/spf13/cobra"
)

func newWakeShotCmd(app *cli.App) *cobra.Command {
	var out, size string
	cmd := &cobra.Command{
		Use:   "wake-shot",
		Short: "Wake the headset and save a validated full-display PNG",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			w, h, err := adb.ParseShotSize(size)
			if err != nil {
				return err
			}
			if strings.TrimSpace(out) == "" {
				return cli.ValidationError("INVALID_OUTPUT", "Pass a PNG destination.")
			}
			if app.Options.DryRun {
				return app.WriteResult(cmd, nil, map[string]any{"dry_run": true, "steps": []string{"wake", "verify Awake", "capture and validate PNG"}}, nil)
			}
			if err := app.RequireConfirm("wake the headset and save a screenshot", "spacepro xr wake-shot --confirm"); err != nil {
				return err
			}
			c, _, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(cmd.Context())
			if err != nil {
				return err
			}
			if err = c.Wake(cmd.Context()); err != nil {
				return err
			}
			shot, err := c.CapturePNG(cmd.Context(), out, w, h)
			if err != nil {
				return err
			}
			return app.WriteResult(cmd, nil, shot, nil)
		},
	}
	cmd.Flags().StringVar(&out, "out", "wake-shot.png", "Destination PNG")
	cmd.Flags().StringVar(&size, "size", "", "Require exact native dimensions (WxH)")
	cli.AnnotateMutating(cmd, true)
	return cmd
}
