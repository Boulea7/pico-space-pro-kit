package device

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/capture"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Ready levels for `spacepro device ready`.
const (
	LevelReady   = "ready"
	LevelWarn    = "warn"
	LevelBlocked = "blocked"
)

// DeviceStatus is the device portion of the ready payload.
type DeviceStatus struct {
	Serial    string `json:"serial"`
	Model     string `json:"model,omitempty"`
	Transport string `json:"transport"`
	State     string `json:"state"`
}

// ProbeResult is the one-shot real screenshot capability probe.
type ProbeResult struct {
	Attempted     bool    `json:"attempted"`
	ValidPNG      bool    `json:"valid_png"`
	MagicOK       bool    `json:"magic_ok"`
	Width         int     `json:"width"`
	Height        int     `json:"height"`
	Bytes         int64   `json:"bytes"`
	PixelVariance float64 `json:"pixel_variance,omitempty"`
	ErrorCode     string  `json:"error_code,omitempty"`
}

// ReadyResult is the `data` payload of `spacepro device ready`.
type ReadyResult struct {
	Device      DeviceStatus `json:"device"`
	Power       PowerState   `json:"power"`
	Probe       ProbeResult  `json:"probe"`
	Level       string       `json:"level"`
	Blockers    []string     `json:"blockers"`
	Warnings    []string     `json:"warnings,omitempty"`
	Remediation []string     `json:"remediation"`
}

// RunReady performs the read-only readiness gate: resolve the ADB device, read
// power/wear state, and take one in-memory `adb exec-out screencap -p` probe
// validated by internal/capture. A device-resolution error is returned as-is
// (exit 3/4/2 per the cli error taxonomy); a failed screenshot probe returns a
// SCREENCAP_* CLIError with exit 1 while the ReadyResult carries level=blocked.
func RunReady(ctx context.Context, runner cli.CommandRunner, serial string) (ReadyResult, *cli.DeviceInfo, error) {
	res := ReadyResult{
		Level:       LevelBlocked,
		Blockers:    []string{},
		Warnings:    []string{},
		Remediation: []string{},
	}

	client, dev, err := adb.NewClient(runner, serial).ResolveClient(ctx)
	if err != nil {
		res.Blockers = append(res.Blockers, err.Error())
		res.Remediation = append(res.Remediation,
			"Connect the PICO Space Pro over USB-C or restore wireless ADB, then run `spacepro device reconnect --confirm`.")
		return res, nil, err
	}
	devInfo := adb.ToDeviceInfo(dev, "")
	res.Device = DeviceStatus{
		Serial:    dev.Serial,
		Model:     dev.Model,
		Transport: dev.Transport,
		State:     dev.State,
	}

	power, powerErr := ReadPowerState(ctx, client)
	res.Power = power
	if powerErr != nil {
		res.Warnings = append(res.Warnings, "dumpsys power could not be read: "+strings.TrimSpace(powerErr.Error()))
	}

	probe := ProbeResult{Attempted: true}
	out, capErr := client.Run(ctx, "exec-out", "screencap", "-p")
	if capErr != nil {
		probe.ErrorCode = capture.ErrorCodeInvalid
		res.Probe = probe
		res.Blockers = append(res.Blockers, "screencap invocation failed: "+strings.TrimSpace(out.Stderr))
		res.Remediation = append(res.Remediation, capture.RemediationForCode(capture.ErrorCodeInvalid))
		return res, devInfo, cli.RuntimeError("SCREENCAP_PROBE_FAILED",
			"device ready screenshot probe could not run: "+strings.TrimSpace(out.Stderr), capErr)
	}

	rep := capture.ValidateBytes([]byte(out.Stdout), capture.DefaultOptions())
	probe.ValidPNG = rep.ValidPNG
	probe.MagicOK = rep.MagicOK
	probe.Width = rep.Width
	probe.Height = rep.Height
	probe.Bytes = rep.Bytes
	probe.PixelVariance = rep.PixelVariance
	probe.ErrorCode = rep.ErrorCode
	res.Probe = probe

	if !rep.ValidPNG {
		res.Level = LevelBlocked
		res.Blockers = append(res.Blockers,
			fmt.Sprintf("screenshot capability failed: %s — %s", rep.ErrorCode, rep.Message))
		res.Remediation = append(res.Remediation, capture.RemediationForCode(rep.ErrorCode))
		return res, devInfo, cli.RuntimeError(rep.ErrorCode,
			"device ready gate blocked: screenshot probe is not a valid PNG", nil).
			WithRemediation(capture.RemediationForCode(rep.ErrorCode)).
			WithNextCommands("spacepro device reconnect --confirm", "spacepro xr capture-shot --wake --validate --json")
	}

	// The image is real. Power/wear/blank-frame signals only downgrade the gate
	// to warn: automation can still proceed but should wake/wear the headset.
	warn := false
	if !power.Parsed {
		warn = true
		res.Warnings = append(res.Warnings, "power state markers (mWakefulness/mScreenOn/mProximityPositive) were not found")
	} else {
		if power.Wakefulness != "" && !strings.EqualFold(power.Wakefulness, "Awake") {
			warn = true
			res.Warnings = append(res.Warnings, "mWakefulness="+power.Wakefulness+" (expected Awake)")
		}
		if !power.ScreenOn {
			warn = true
			res.Warnings = append(res.Warnings, "mScreenOn=false (display off)")
		}
		if !power.ProximityPositive {
			warn = true
			res.Warnings = append(res.Warnings, "mProximityPositive=false (headset may not be worn)")
		}
	}
	if rep.PixelVariance == 0 {
		warn = true
		res.Warnings = append(res.Warnings, "screenshot pixel variance is 0 (blank or frozen frame)")
	}

	if warn {
		res.Level = LevelWarn
		res.Remediation = append(res.Remediation,
			"Put on the headset or send KEYCODE_WAKEUP (`spacepro xr capture-shot` wakes by default), then re-run `spacepro device ready`.")
	} else {
		res.Level = LevelReady
	}
	return res, devInfo, nil
}

func newReadyCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ready",
		Short: "Gate PICO Space Pro readiness: ADB transport, wake/wear power state, and a validated real PNG screenshot probe",
		RunE: func(cmd *cobra.Command, _ []string) error {
			res, devInfo, err := RunReady(cmd.Context(), app.Runner, app.DeviceSerial())
			render := func(w io.Writer, color bool) { renderReady(w, app, res, color) }
			if err != nil {
				return app.WriteFailedResult(cmd, devInfo, res, err, render)
			}
			return app.WriteResult(cmd, devInfo, res, render)
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func renderReady(w io.Writer, app *cli.App, res ReadyResult, color bool) {
	cli.PrintHeader(w, "PICO Space Pro Device Ready Gate", color)
	cli.PrintKV(w, "Level", cli.Badge(res.Level, color))
	cli.PrintKV(w, "Device", fmt.Sprintf("%s (%s, state=%s)", app.Redact(res.Device.Serial), res.Device.Transport, res.Device.State))
	if res.Device.Model != "" {
		cli.PrintKV(w, "Model", res.Device.Model)
	}
	cli.PrintKV(w, "Power", PowerSummaryLine(res.Power))
	p := res.Probe
	if p.Attempted {
		cli.PrintKV(w, "Screenshot Probe", fmt.Sprintf("valid_png=%t magic=%t %dx%d bytes=%d variance=%.6f",
			p.ValidPNG, p.MagicOK, p.Width, p.Height, p.Bytes, p.PixelVariance))
		if p.ErrorCode != "" {
			cli.PrintKV(w, "Probe Error", p.ErrorCode)
		}
	}
	for _, b := range res.Blockers {
		cli.PrintWarning(w, app.Redact(b), color)
	}
	for _, wn := range res.Warnings {
		cli.PrintHint(w, app.Redact(wn), color)
	}
	for _, r := range res.Remediation {
		cli.PrintKV(w, "Remediation", app.Redact(r))
	}
}
