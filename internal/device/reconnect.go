package device

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// DefaultWirelessEndpoint is the host-side loopback ADB endpoint mapped by the
// spacepro wireless bridge/tailcat (see docs/WIRELESS_AND_NETWORKING.md).
const DefaultWirelessEndpoint = "127.0.0.1:15555"

// Reconnect step names (stable machine identifiers).
const (
	StepADBReconnect = "adb-reconnect"
	StepADBConnect   = "adb-connect"
	StepWirelessUp   = "wireless-up"
)

// ReconnectStep records one tiered recovery action and its observed result.
type ReconnectStep struct {
	Name   string   `json:"name"`
	Cmd    []string `json:"cmd"`
	OK     bool     `json:"ok"`
	Detail string   `json:"detail,omitempty"`
}

// ReconnectResult is the `data` payload of `spacepro device reconnect`.
type ReconnectResult struct {
	DryRun    bool            `json:"dry_run,omitempty"`
	Endpoint  string          `json:"endpoint"`
	Steps     []ReconnectStep `json:"steps"`
	Recovered bool            `json:"recovered"`
	Device    *cli.DeviceInfo `json:"device,omitempty"`
}

// Reconnecter executes the ordered tiered recovery chain. All subprocess access
// goes through cli.CommandRunner so tests script FakeRunner outputs.
type Reconnecter struct {
	Runner    cli.CommandRunner
	Serial    string
	Endpoint  string
	Bootstrap bool
	// SelfBin is the executable used for the optional `wireless up` tier.
	// The CLI sets it to os.Executable(); tests inject "spacepro" or a fake.
	SelfBin string
}

// Plan builds the ordered step list without executing anything.
func (r *Reconnecter) Plan() []ReconnectStep {
	endpoint := strings.TrimSpace(r.Endpoint)
	if endpoint == "" {
		endpoint = DefaultWirelessEndpoint
	}
	steps := []ReconnectStep{
		{Name: StepADBReconnect, Cmd: []string{"adb", "reconnect"}},
		{Name: StepADBConnect, Cmd: []string{"adb", "connect", endpoint}},
	}
	if r.Bootstrap {
		bin := strings.TrimSpace(r.SelfBin)
		if bin == "" {
			bin = "spacepro"
		}
		steps = append(steps, ReconnectStep{
			Name: StepWirelessUp,
			Cmd:  []string{bin, "wireless", "up", "--json"},
		})
	}
	return steps
}

// Run executes the plan tier by tier. After every step it probes `adb devices
// -l`; the first tier that restores an online device short-circuits the chain.
// A missing adb binary is a hard environment failure and short-circuits with
// the original ExitOffline error; ordinary step failures are recorded and the
// chain escalates to the next tier. When every tier is exhausted without
// recovery it returns a DEVICE_RECONNECT_FAILED CLIError (exit 1).
func (r *Reconnecter) Run(ctx context.Context) (ReconnectResult, error) {
	endpoint := strings.TrimSpace(r.Endpoint)
	if endpoint == "" {
		endpoint = DefaultWirelessEndpoint
	}
	r.Endpoint = endpoint
	res := ReconnectResult{Endpoint: endpoint, Steps: []ReconnectStep{}}
	client := adb.NewClient(r.Runner, r.Serial)

	for _, planned := range r.Plan() {
		step := planned
		var detail string
		var runErr error

		switch planned.Name {
		case StepADBReconnect:
			out, err := client.RunRaw(ctx, "reconnect")
			detail = firstNonEmpty(strings.TrimSpace(out.Stdout), strings.TrimSpace(out.Stderr))
			runErr = err
			step.OK = err == nil
		case StepADBConnect:
			out, err := client.Connect(ctx, endpoint)
			detail = strings.TrimSpace(out)
			runErr = err
			step.OK = err == nil
		case StepWirelessUp:
			out, err := r.Runner.Run(ctx, planned.Cmd[0], planned.Cmd[1:]...)
			detail = firstNonEmpty(strings.TrimSpace(out.Stdout), strings.TrimSpace(out.Stderr))
			runErr = err
			step.OK = err == nil
		}
		if detail == "" && runErr != nil {
			detail = runErr.Error()
		}
		step.Detail = detail
		res.Steps = append(res.Steps, step)

		// Hard environment break (e.g. adb not installed): later tiers cannot
		// help; return the typed error (exit 3) with the steps collected so far.
		if runErr != nil && isHardReconnectFailure(runErr) {
			return res, runErr
		}

		recovered, devInfo, probeErr := r.probeRecovery(ctx)
		if probeErr != nil {
			// A probe query failure is non-fatal to the escalation chain; the
			// next tier still runs and the final probe decides recovery.
			res.Steps[len(res.Steps)-1].Detail = appendDetail(step.Detail, "recovery probe: "+probeErr.Error())
		}
		if recovered {
			res.Recovered = true
			res.Device = devInfo
			return res, nil
		}
	}

	if !res.Recovered {
		return res, cli.RuntimeError("DEVICE_RECONNECT_FAILED",
			fmt.Sprintf("device still unreachable after %d reconnect step(s); endpoint=%s", len(res.Steps), endpoint), nil).
			WithRemediation("Check the USB-C cable and headset Wi-Fi, run `spacepro device ready --json`, or attach USB and run `spacepro wireless bootstrap --confirm`.").
			WithNextCommands("spacepro device ready --json", "spacepro wireless bootstrap --confirm")
	}
	return res, nil
}

// probeRecovery queries adb devices and reports whether any transport is online.
func (r *Reconnecter) probeRecovery(ctx context.Context) (bool, *cli.DeviceInfo, error) {
	devs, err := adb.NewClient(r.Runner, "").Devices(ctx)
	if err != nil {
		return false, nil, err
	}
	snap := SelectTarget(devs, "any")
	if snap.Serial == "" {
		return false, nil, nil
	}
	info := &cli.DeviceInfo{Serial: snap.Serial, Transport: snap.Transport, State: snap.State}
	return snap.Online, info, nil
}

func isHardReconnectFailure(err error) bool {
	var ce *cli.CLIError
	if errors.As(err, &ce) {
		return ce.Detail.Code == "ADB_NOT_FOUND"
	}
	return false
}

func appendDetail(existing, extra string) string {
	existing = strings.TrimSpace(existing)
	extra = strings.TrimSpace(extra)
	if existing == "" {
		return extra
	}
	if extra == "" {
		return existing
	}
	return existing + " | " + extra
}

func newReconnectCmd(app *cli.App) *cobra.Command {
	var (
		endpoint  string
		bootstrap bool
	)

	cmd := &cobra.Command{
		Use:   "reconnect",
		Short: "Tiered ADB recovery for a sleeping/dropped PICO Space Pro: `adb reconnect` -> `adb connect <endpoint>` -> optional `wireless up`",
		Long: "Escalating reconnect chain for the 2026-12-05 fleet outage where 127.0.0.1:15555 reported device offline and shell loops retried 1440 times. " +
			"Write steps require --confirm (or --yes); --dry-run prints the ordered plan without touching ADB or the host.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			resolvedEndpoint := strings.TrimSpace(endpoint)
			if resolvedEndpoint == "" && app.Getenv != nil {
				resolvedEndpoint = strings.TrimSpace(app.Getenv("SPACEPRO_ADB_ENDPOINT"))
			}
			if resolvedEndpoint == "" {
				resolvedEndpoint = DefaultWirelessEndpoint
			}

			selfBin, _ := os.Executable()
			r := &Reconnecter{
				Runner:    app.Runner,
				Serial:    app.DeviceSerial(),
				Endpoint:  resolvedEndpoint,
				Bootstrap: bootstrap,
				SelfBin:   selfBin,
			}

			// Dry-run is a pure plan: no confirmation and no subprocess calls.
			if app.Options.DryRun {
				plan := ReconnectResult{
					DryRun:   true,
					Endpoint: resolvedEndpoint,
					Steps:    r.Plan(),
				}
				return app.WriteResult(cmd, nil, plan, func(w io.Writer, color bool) {
					renderReconnect(w, app, r, &plan, color)
				})
			}

			// Mutating/adb-state steps require explicit confirmation; non-TTY
			// never hangs and returns exit 4.
			if err := app.RequireConfirm(
				"run the tiered PICO Space Pro ADB reconnect chain (adb reconnect / adb connect"+bootstrapSuffix(bootstrap)+")",
				"spacepro device reconnect --confirm"+bootstrapFlag(bootstrap),
			); err != nil {
				return err
			}

			result, err := r.Run(ctx)
			render := func(w io.Writer, color bool) { renderReconnect(w, app, r, &result, color) }
			if err != nil {
				return app.WriteFailedResult(cmd, result.Device, result, err, render)
			}
			return app.WriteResult(cmd, result.Device, result, render)
		},
	}

	cmd.Flags().StringVar(&endpoint, "endpoint", "", "Wireless ADB endpoint host:port (default: $SPACEPRO_ADB_ENDPOINT or 127.0.0.1:15555)")
	cmd.Flags().BoolVar(&bootstrap, "bootstrap", false, "Append the optional `spacepro wireless up --json` tier after adb connect")
	cli.AnnotateMutating(cmd, true)
	return cmd
}

func bootstrapSuffix(bootstrap bool) string {
	if bootstrap {
		return " / wireless up"
	}
	return ""
}

func bootstrapFlag(bootstrap bool) string {
	if bootstrap {
		return " --bootstrap"
	}
	return ""
}

func renderReconnect(w io.Writer, app *cli.App, r *Reconnecter, res *ReconnectResult, color bool) {
	cli.PrintHeader(w, "PICO Space Pro Device Reconnect", color)
	endpoint := r.Endpoint
	if res != nil && res.Endpoint != "" {
		endpoint = res.Endpoint
	}
	cli.PrintKV(w, "Endpoint", app.Redact(endpoint))
	if res != nil && res.DryRun {
		cli.PrintKV(w, "Mode", "DRY-RUN PLAN")
	}
	if res != nil && res.Recovered {
		cli.PrintKV(w, "Recovered", cli.Badge("READY", color))
		if res.Device != nil {
			cli.PrintKV(w, "Device", fmt.Sprintf("%s (%s, state=%s)", app.Redact(res.Device.Serial), res.Device.Transport, res.Device.State))
		}
	} else if res != nil {
		cli.PrintKV(w, "Recovered", cli.Badge("OFFLINE", color))
	}
	steps := r.Plan()
	if res != nil && len(res.Steps) > 0 {
		steps = res.Steps
	}
	for i, s := range steps {
		status := "planned"
		if res != nil && !res.DryRun {
			if s.OK {
				status = "ok"
			} else {
				status = "failed"
			}
		}
		cli.PrintKV(w, fmt.Sprintf("Step %d: %s", i+1, s.Name), fmt.Sprintf("%s [%s]", status, app.Redact(strings.Join(s.Cmd, " "))))
		if s.Detail != "" {
			cli.PrintKV(w, "Detail", app.Redact(strings.TrimSpace(s.Detail)))
		}
	}
	if res != nil && !res.Recovered && !res.DryRun {
		cli.PrintHint(w, "Chain exhausted without recovery; see remediation in the JSON envelope or run `spacepro device ready --json`.", color)
	}
}
