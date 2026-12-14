package device

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newWaitCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		transport   string
		timeoutSec  int
		intervalSec int
	)

	cmd := &cobra.Command{
		Use:   "wait",
		Short: "Watch ADB device online/offline transitions until the headset is reachable or --timeout-sec elapses (NDJSON event stream)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			switch transport {
			case "usb", "wifi", "any":
			default:
				return cli.ValidationError("INVALID_TRANSPORT",
					fmt.Sprintf("Unsupported --transport %q (expected usb|wifi|any).", transport))
			}
			if timeoutSec < 1 {
				return cli.ValidationError("INVALID_TIMEOUT_SEC", "--timeout-sec must be >= 1 second.")
			}
			if intervalSec < 1 {
				return cli.ValidationError("INVALID_INTERVAL_SEC", "--interval-sec must be >= 1 second.")
			}

			var lastDev *cli.DeviceInfo
			poll := func(ctx context.Context) (TargetSnapshot, error) {
				// Devices() issues raw `adb devices -l` (no -s) so an offline or
				// absent target is reported as a snapshot instead of an error.
				devs, err := adb.NewClient(app.Runner, app.DeviceSerial()).Devices(ctx)
				if err != nil {
					return TargetSnapshot{}, err
				}
				snap := SelectTarget(devs, transport)
				if snap.Serial != "" {
					lastDev = &cli.DeviceInfo{
						Serial:    snap.Serial,
						Transport: snap.Transport,
						State:     snap.State,
					}
				}
				return snap, nil
			}

			cfg := WaitConfig{
				Transport: transport,
				Timeout:   time.Duration(timeoutSec) * time.Second,
				Interval:  time.Duration(intervalSec) * time.Second,
				Now:       hooks.Now,
				Sleep:     hooks.Sleep,
				Poll:      poll,
			}

			switch app.Format() {
			case "ndjson":
				cfg.Emit = func(ev WaitEvent) error { return app.WriteNDJSON(ev) }
			case "human":
				cfg.Emit = func(ev WaitEvent) error {
					fmt.Fprintf(app.Out, "[%s] %s attempt=%d", ev.TS, ev.Event, ev.Attempt)
					if ev.Serial != "" {
						fmt.Fprintf(app.Out, " serial=%s transport=%s", app.Redact(ev.Serial), ev.Transport)
					}
					fmt.Fprintln(app.Out)
					return nil
				}
			}

			summary, err := RunWait(ctx, cfg)
			render := func(w io.Writer, color bool) { renderWaitSummary(w, app, summary, color) }
			if err != nil {
				return app.WriteFailedResult(cmd, lastDev, summary, err, render)
			}
			return app.WriteResult(cmd, lastDev, summary, render)
		},
	}

	cmd.Flags().StringVar(&transport, "transport", "any", "Transport to watch: usb | wifi | any")
	cmd.Flags().IntVar(&timeoutSec, "timeout-sec", 3600, "Maximum wait time in seconds (default 3600 = 1h)")
	cmd.Flags().IntVar(&intervalSec, "interval-sec", 10, "Poll interval in seconds (default 10)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func renderWaitSummary(w io.Writer, app *cli.App, s WaitSummary, color bool) {
	cli.PrintHeader(w, "PICO Space Pro Device Wait", color)
	cli.PrintKV(w, "Final State", cli.Badge(s.FinalState, color))
	cli.PrintKV(w, "Waited", fmt.Sprintf("%.1f s", s.WaitedSec))
	cli.PrintKV(w, "Transitions", fmt.Sprintf("%d", s.Transitions))
	cli.PrintKV(w, "Events", fmt.Sprintf("%d", len(s.Events)))
	for _, ev := range s.Events {
		line := fmt.Sprintf("%s attempt=%d", ev.Event, ev.Attempt)
		if ev.Serial != "" {
			line += " serial=" + app.Redact(ev.Serial)
		}
		cli.PrintKV(w, ev.TS, line)
	}
}
