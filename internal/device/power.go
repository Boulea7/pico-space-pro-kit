// Package device provides the PICO Space Pro device readiness gate and the
// online/offline watch & tiered reconnect primitives used by
// `spacepro device ready|wait|reconnect`.
//
// It is the home of the 2026-12-05 incident guard: a fleet of 15 automated
// install/probe runs collected 50-byte ASCII screencap failure text as `.png`
// files and a 1440-iteration shell loop papered over `127.0.0.1:15555 device
// offline`. The package composes internal/adb (scriptable CommandRunner),
// internal/capture (PNG honesty validation), and internal/cli (Envelope +
// deterministic exit codes) so every gate is unit-testable without a headset.
package device

import (
	"context"
	"regexp"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
)

// PowerState is the parsed subset of `dumpsys power` that decides whether the
// headset display is awake and whether the proximity sensor reports the headset
// as worn. Unknown fields stay at their zero values and Parsed reports whether
// any of the expected markers were seen.
type PowerState struct {
	Wakefulness       string `json:"wakefulness"`        // Awake | Asleep | Dozing | ...
	ScreenOn          bool   `json:"screen_on"`          // mScreenOn
	ProximityPositive bool   `json:"proximity_positive"` // mProximityPositive (true == worn/near)
	Parsed            bool   `json:"parsed,omitempty"`   // at least one marker parsed
}

var (
	reWakefulness = regexp.MustCompile(`mWakefulness=([A-Za-z0-9_]+)`)
	reScreenOn    = regexp.MustCompile(`mScreenOn=(true|false)`)
	reProximity   = regexp.MustCompile(`mProximityPositive=(true|false)`)
)

// ParsePowerState extracts the wake/screen/proximity markers from a
// `dumpsys power` dump. It is tolerant of extra lines and CR characters.
func ParsePowerState(out string) PowerState {
	p := PowerState{}
	if m := reWakefulness.FindStringSubmatch(out); len(m) == 2 {
		p.Wakefulness = m[1]
		p.Parsed = true
	}
	if m := reScreenOn.FindStringSubmatch(out); len(m) == 2 {
		p.ScreenOn = m[1] == "true"
		p.Parsed = true
	}
	if m := reProximity.FindStringSubmatch(out); len(m) == 2 {
		p.ProximityPositive = m[1] == "true"
		p.Parsed = true
	}
	return p
}

// ReadPowerState runs `dumpsys power` on the pinned client and parses it.
// The returned PowerState is still populated (possibly zero) when err != nil so
// callers can record partial telemetry.
func ReadPowerState(ctx context.Context, client *adb.Client) (PowerState, error) {
	if client == nil {
		return PowerState{}, nil
	}
	out, err := client.Shell(ctx, "dumpsys power")
	if err != nil {
		return ParsePowerState(out), err
	}
	return ParsePowerState(out), nil
}

// WakeUp sends KEYCODE_WAKEUP (Android keycode 224) to the headset. It is a
// best-effort, non-destructive display wake; callers record failures instead of
// aborting the capture pipeline.
func WakeUp(ctx context.Context, client *adb.Client) error {
	if client == nil {
		return nil
	}
	_, err := client.Shell(ctx, "input keyevent KEYCODE_WAKEUP")
	return err
}

// PowerSummaryLine renders the power state for human output.
func PowerSummaryLine(p PowerState) string {
	wake := p.Wakefulness
	if strings.TrimSpace(wake) == "" {
		wake = "unknown"
	}
	return strings.Join([]string{
		"wakefulness=" + wake,
		"screen_on=" + boolString(p.ScreenOn),
		"proximity_positive=" + boolString(p.ProximityPositive),
	}, " ")
}

func boolString(v bool) string {
	if v {
		return "true"
	}
	return "false"
}
