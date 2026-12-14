package xr

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// SoakReportSchemaVersion is the versioned JSON report contract consumed by
// the F-zone acceptance runbook (T19) and the contest evidence chain (T18).
const SoakReportSchemaVersion = "spacepro.soak-report/v1"

// SoakCriteria are optional numeric acceptance gates. Zero values mean the
// gate is not evaluated (crash / ANR / PID stability are always hard gates).
type SoakCriteria struct {
	MaxPSSGrowthPct float64 `json:"max_pss_growth_pct,omitempty"`
	MinFPS          float64 `json:"min_fps,omitempty"`
}

// SoakReport is the machine-readable 30-minute (or custom) acceptance record
// written by `spacepro xr soak-test --report <path>`.
type SoakReport struct {
	SchemaVersion string          `json:"schema_version"`
	GeneratedAt   string          `json:"generated_at"`
	Command       string          `json:"command"`
	Package       string          `json:"package"`
	DurationSec   int             `json:"duration_sec"`
	IntervalSec   int             `json:"interval_sec"`
	Criteria      SoakCriteria    `json:"criteria"`
	Device        *cli.DeviceInfo `json:"device,omitempty"`
	Verdict       string          `json:"verdict"` // pass | fail | planned
	Result        SoakTestResult  `json:"result"`
	// RealDeviceNote marks the evidence boundary: offline fixtures validate the
	// chain; the 30-minute headset run is a user time-window acceptance item.
	RealDeviceNote string `json:"real_device_note,omitempty"`
}

var (
	reGfxTotalFrames = regexp.MustCompile(`Total frames rendered:\s*(\d+)`)
	reGfxJankyFrames = regexp.MustCompile(`Janky frames:\s*(\d+)`)
	reAndroidPkg     = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`)
)

// validAndroidPackage guards shell interpolation of --package into device
// shell commands (same command strings are built with fmt.Sprintf).
func validAndroidPackage(pkg string) bool {
	return reAndroidPkg.MatchString(strings.TrimSpace(pkg))
}

// parseGfxInfoCounters extracts cumulative rendered/janky frame counters from
// `dumpsys gfxinfo <pkg>` output. Missing counters return 0, 0.
func parseGfxInfoCounters(raw string) (totalFrames, jankyFrames int64) {
	if m := reGfxTotalFrames.FindStringSubmatch(raw); len(m) == 2 {
		totalFrames, _ = strconv.ParseInt(m[1], 10, 64)
	}
	if m := reGfxJankyFrames.FindStringSubmatch(raw); len(m) == 2 {
		jankyFrames, _ = strconv.ParseInt(m[1], 10, 64)
	}
	return totalFrames, jankyFrames
}

// enrichSoakFPS fills per-sample interval FPS from cumulative gfxinfo frame
// counters. The first sample has no preceding delta and stays 0. A counter
// reset (delta negative) falls back to the current cumulative value.
func enrichSoakFPS(samples []SoakSample, intervalSec int) {
	if intervalSec <= 0 {
		return
	}
	for i := 1; i < len(samples); i++ {
		delta := samples[i].FramesRendered - samples[i-1].FramesRendered
		if delta < 0 {
			delta = samples[i].FramesRendered
		}
		if delta >= 0 {
			samples[i].FPS = float64(delta) / float64(intervalSec)
		}
	}
}

// summarizeSoakFPS returns the average and minimum interval FPS over samples
// that have a measured delta, plus the number of measured intervals.
func summarizeSoakFPS(samples []SoakSample) (avgFPS, minFPS float64, intervals int) {
	var sum float64
	min := 0.0
	for i := range samples {
		if i == 0 || samples[i].FPS <= 0 {
			continue
		}
		intervals++
		sum += samples[i].FPS
		if min == 0 || samples[i].FPS < min {
			min = samples[i].FPS
		}
	}
	if intervals > 0 {
		avgFPS = sum / float64(intervals)
		minFPS = min
	}
	return
}

// finalizeSoakResult computes PSS trend, FPS summary, and applies the optional
// numeric gates. Hard gates (alive/PID/crash/ANR) are recorded during sampling.
func finalizeSoakResult(res *SoakTestResult, criteria SoakCriteria) {
	if len(res.Samples) > 0 {
		res.StartPSSKB = res.Samples[0].TotalPSSKB
		res.EndPSSKB = res.Samples[len(res.Samples)-1].TotalPSSKB
		if res.StartPSSKB > 0 {
			res.PSSGrowthPct = float64(res.EndPSSKB-res.StartPSSKB) / float64(res.StartPSSKB) * 100.0
		}
	}

	enrichSoakFPS(res.Samples, res.IntervalSec)
	avgFPS, minFPS, fpsIntervals := summarizeSoakFPS(res.Samples)
	res.AvgFPS = round1(avgFPS)
	res.MinFPS = round1(minFPS)

	if criteria.MaxPSSGrowthPct > 0 && res.StartPSSKB > 0 && res.PSSGrowthPct > criteria.MaxPSSGrowthPct {
		res.Passed = false
		res.FailureReasons = append(res.FailureReasons, fmt.Sprintf(
			"PSS growth %.1f%% exceeds gate %.1f%% (%d KB -> %d KB)",
			res.PSSGrowthPct, criteria.MaxPSSGrowthPct, res.StartPSSKB, res.EndPSSKB))
	}

	if criteria.MinFPS > 0 {
		switch {
		case fpsIntervals == 0:
			res.Warnings = append(res.Warnings, "no gfxinfo frame counters observed; FPS gate was not evaluated")
		case res.AvgFPS < criteria.MinFPS:
			res.Passed = false
			res.FailureReasons = append(res.FailureReasons, fmt.Sprintf(
				"average FPS %.1f over %d intervals is below gate %.1f (min %.1f)",
				res.AvgFPS, fpsIntervals, criteria.MinFPS, res.MinFPS))
		}
	}
}

func round1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}

// waitSoakInterval waits for the polling interval or context cancellation.
// It returns false when the context was cancelled so the loop can render a
// partial report instead of dropping output.
func waitSoakInterval(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// buildSoakReport assembles the versioned acceptance record.
func buildSoakReport(res SoakTestResult, criteria SoakCriteria, dev *cli.DeviceInfo, verdict string) SoakReport {
	return SoakReport{
		SchemaVersion:  SoakReportSchemaVersion,
		GeneratedAt:    time.Now().UTC().Format(time.RFC3339),
		Command:        "xr soak-test",
		Package:        res.Package,
		DurationSec:    res.DurationSec,
		IntervalSec:    res.IntervalSec,
		Criteria:       criteria,
		Device:         dev,
		Verdict:        verdict,
		Result:         res,
		RealDeviceNote: "Offline fixture chain only; the contest 30-minute headset run requires the user acceptance window.",
	}
}

// writeSoakReport writes the report as indented JSON. Default redaction runs
// through the same deep scanner as the Envelope unless --no-redact is set.
func writeSoakReport(path string, report SoakReport, noRedact bool) error {
	payload := any(report)
	if !noRedact {
		payload = cli.RedactValue(report)
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("encode soak report: %w", err)
	}
	b = append(b, '\n')
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create report directory %s: %w", dir, err)
		}
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return fmt.Errorf("write soak report %s: %w", path, err)
	}
	return nil
}
