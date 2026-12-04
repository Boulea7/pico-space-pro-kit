package xr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const trackerTelemetryFixture = `tracker id=0 role=left_ankle link=connected battery=82 mag_anomaly=0.10 yaw_drift_deg=1.2
tracker id=1 role=right_ankle link=connected battery=41 mag_anomaly=0.85 yaw_drift_deg=2.0
tracker id=2 role=waist link=connected battery=63 mag_anomaly=0.20 yaw_drift_deg=7.5
`

const controllerTelemetryFixture = `controller hand=left connected=true battery=55
controller hand=right connected=true battery=70
`

func TestJointCatalog(t *testing.T) {
	full := JointCatalog("full")
	if len(full) != 24 {
		t.Fatalf("full catalog = %d joints", len(full))
	}
	for i, j := range full {
		if j.Index != i {
			t.Fatalf("joint index order wrong at %d: %+v", i, j)
		}
	}
	if full[0].Role != "Pelvis" || full[23].Role != "RIGHT_HAND" {
		t.Fatalf("boundary roles wrong: %+v %+v", full[0], full[23])
	}
	half := JointCatalog("half")
	if len(half) != 14 {
		t.Fatalf("half catalog = %d", len(half))
	}
	for _, j := range half {
		if j.Index > 13 || j.Mode != "half" {
			t.Fatalf("half set contains full-mode joint: %+v", j)
		}
	}
}

func TestTrackerTelemetryAndMagneticWarnings(t *testing.T) {
	trackers := ParseTrackerDevices(trackerTelemetryFixture, "tracker")
	if len(trackers) != 3 {
		t.Fatalf("parsed trackers = %d: %+v", len(trackers), trackers)
	}
	if trackers[0].Battery != 82 || trackers[0].Link != "connected" || trackers[0].MagAnomaly != 0.1 {
		t.Fatalf("tracker 0 wrong: %+v", trackers[0])
	}
	controllers := ParseTrackerDevices(controllerTelemetryFixture, "controller")
	if len(controllers) != 2 || controllers[1].Hand != "right" || controllers[1].Battery != 70 {
		t.Fatalf("controllers wrong: %+v", controllers)
	}
	warns := EvaluateMagneticWarnings(trackers)
	if len(warns) != 2 {
		t.Fatalf("expected 2 warnings (high anomaly + medium drift), got %+v", warns)
	}
	levels := map[string]string{}
	for _, w := range warns {
		levels[w.DeviceID] = w.Level
	}
	if levels["tracker-1"] != "high" || levels["tracker-2"] != "medium" {
		t.Fatalf("warning levels wrong: %+v", levels)
	}
	// Clean telemetry -> no warnings.
	clean := ParseTrackerDevices("tracker id=0 link=connected battery=90 mag_anomaly=0.05 yaw_drift_deg=0.4\n", "tracker")
	if w := EvaluateMagneticWarnings(clean); len(w) != 0 {
		t.Fatalf("clean tracker should have no warnings: %+v", w)
	}
}

func writeJointJSONL(t *testing.T, path string, frames []JointFrame) {
	t.Helper()
	var sb strings.Builder
	for _, f := range frames {
		b, _ := json.Marshal(f)
		sb.Write(b)
		sb.WriteByte('\n')
	}
	if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fullJointMap() map[string][3]float64 {
	m := map[string][3]float64{}
	for i := 0; i < 24; i++ {
		m[strconv.Itoa(i)] = [3]float64{float64(i), 0, 0}
	}
	return m
}

func TestAnalyzeJointStreamGoodAndBad(t *testing.T) {
	// Perfect 200 Hz full stream: 25 frames over 120 ms (24 intervals * 5 ms).
	var good []JointFrame
	for i := 0; i < 25; i++ {
		good = append(good, JointFrame{Seq: i, TimestampMs: int64(i * 5), Joints: fullJointMap()})
	}
	stats := AnalyzeJointStream(good, "full")
	if stats.Frames != 25 || stats.MeasuredHz != 200 || stats.RateDeviationPct != 0 {
		t.Fatalf("good stream stats wrong: %+v", stats)
	}
	if stats.JointsMin != 24 || stats.JointsMax != 24 || len(stats.MissingJointIndices) != 0 || len(stats.Gaps) != 0 {
		t.Fatalf("good stream completeness wrong: %+v", stats)
	}

	// Half mode accepts the same 24-joint frames.
	halfStats := AnalyzeJointStream(good, "half")
	if halfStats.Mode != "half" || len(halfStats.MissingJointIndices) != 0 {
		t.Fatalf("half mode should accept 24 joints: %+v", halfStats)
	}

	// Bad stream: a 40 ms gap, final frame missing joints 20-23, slow cadence.
	bad := []JointFrame{
		{Seq: 0, TimestampMs: 0, Joints: fullJointMap()},
		{Seq: 1, TimestampMs: 5, Joints: fullJointMap()},
		{Seq: 2, TimestampMs: 45, Joints: fullJointMap()},
		{Seq: 3, TimestampMs: 50, Joints: map[string][3]float64{
			"0": {0, 0, 0}, "1": {1, 0, 0}, "2": {2, 0, 0},
		}},
	}
	badStats := AnalyzeJointStream(bad, "full")
	if len(badStats.Gaps) != 1 || badStats.Gaps[0].DeltaMs != 40 {
		t.Fatalf("gap detection wrong: %+v", badStats.Gaps)
	}
	if len(badStats.MissingJointIndices) != 21 || badStats.MissingJointIndices[0] != 3 || badStats.MissingJointIndices[20] != 23 {
		t.Fatalf("missing indices wrong: %v", badStats.MissingJointIndices)
	}
	if len(badStats.Warnings) < 2 {
		t.Fatalf("expected cadence/completeness warnings: %+v", badStats.Warnings)
	}

	// File parse + JSONL error line.
	goodPath := filepath.Join(t.TempDir(), "joints.jsonl")
	writeJointJSONL(t, goodPath, good)
	parsed, err := ParseJointStreamFile(goodPath)
	if err != nil || len(parsed) != 25 {
		t.Fatalf("ParseJointStreamFile: n=%d err=%v", len(parsed), err)
	}
	badPath := filepath.Join(t.TempDir(), "bad.jsonl")
	_ = os.WriteFile(badPath, []byte("{not json\n"), 0o644)
	if _, err := ParseJointStreamFile(badPath); err == nil {
		t.Fatal("invalid JSONL must error")
	}
}

func TestBuildHapticRecipe(t *testing.T) {
	r, err := BuildHapticRecipe("right", 0.45, 18, 170)
	if err != nil {
		t.Fatal(err)
	}
	if r.FrequencyHz != 170 || r.DurationMs != 18 || r.OpenXRDurationNs != 18_000_000 ||
		!strings.Contains(r.UnityCall, "RightController") || !strings.Contains(r.UnityCall, "170") {
		t.Fatalf("recipe wrong: %+v", r)
	}
	left, err := BuildHapticRecipe("LEFT", 0.3, 12, 150)
	if err != nil || !strings.Contains(left.KotlinNote, "/user/hand/left/output/haptic") {
		t.Fatalf("left recipe wrong: %+v err=%v", left, err)
	}
	// Stop pulse.
	stop, err := BuildHapticRecipe("right", 0, 0, 150)
	if err != nil || stop.DurationMs != 0 {
		t.Fatalf("stop pulse wrong: %+v err=%v", stop, err)
	}
	for _, tc := range []struct {
		hand      string
		amp       float64
		dur, freq int
	}{
		{"middle", 0.5, 18, 170},
		{"right", 1.5, 18, 170},
		{"right", 0.5, 18, 10},
		{"right", 0.5, 18, 999},
		{"right", 0.5, 70000, 170},
		{"right", 0.5, 0, 170},
	} {
		if _, err := BuildHapticRecipe(tc.hand, tc.amp, tc.dur, tc.freq); err == nil {
			t.Fatalf("expected validation error for %+v", tc)
		}
	}
}

func TestTrackerCommands(t *testing.T) {
	serial := "FAKE-T47-TRACKER-01"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("pvrtracking_inject status", cli.CmdResult{Stdout: trackerTelemetryFixture}, nil)
	runner.StubContains("pvrtracking_inject get-controller", cli.CmdResult{Stdout: controllerTelemetryFixture}, nil)

	// joints catalog command.
	appJ, outJ, _ := newXRTestApp(runner)
	rootJ := cli.NewRootCommand(appJ)
	RegisterXRCommands(rootJ, appJ)
	rootJ.SetArgs([]string{"xr", "tracker", "joints", "--mode", "half", "--json"})
	if code := cli.Execute(rootJ, appJ); code != cli.ExitOK {
		t.Fatalf("joints exit=%d out=%s", code, outJ.String())
	}
	var jointsEnv struct {
		Data struct {
			Count  int           `json:"count"`
			Joints []JointInfo  `json:"joints"`
		} `json:"data"`
	}
	if err := json.Unmarshal(outJ.Bytes(), &jointsEnv); err != nil {
		t.Fatal(err)
	}
	if jointsEnv.Data.Count != 14 || len(jointsEnv.Data.Joints) != 14 {
		t.Fatalf("half joints command wrong: %+v", jointsEnv.Data)
	}

	// status command parses telemetry + warnings.
	appS, outS, _ := newXRTestApp(runner)
	rootS := cli.NewRootCommand(appS)
	RegisterXRCommands(rootS, appS)
	rootS.SetArgs([]string{"xr", "tracker", "status", "--json"})
	if code := cli.Execute(rootS, appS); code != cli.ExitOK {
		t.Fatalf("status exit=%d out=%s", code, outS.String())
	}
	var statusEnv struct {
		Data TrackerStatusResult `json:"data"`
	}
	if err := json.Unmarshal(outS.Bytes(), &statusEnv); err != nil {
		t.Fatal(err)
	}
	if len(statusEnv.Data.Trackers) != 3 || len(statusEnv.Data.Controllers) != 2 ||
		!statusEnv.Data.MagneticInterf || len(statusEnv.Data.Warnings) != 2 {
		t.Fatalf("tracker status wrong: %+v", statusEnv.Data)
	}

	// stream analysis command from a captured file.
	var frames []JointFrame
	for i := 0; i < 25; i++ {
		frames = append(frames, JointFrame{Seq: i, TimestampMs: int64(i * 5), Joints: fullJointMap()})
	}
	streamPath := filepath.Join(t.TempDir(), "stream.jsonl")
	writeJointJSONL(t, streamPath, frames)
	appSt, outSt, _ := newXRTestApp(runner)
	rootSt := cli.NewRootCommand(appSt)
	RegisterXRCommands(rootSt, appSt)
	rootSt.SetArgs([]string{"xr", "tracker", "stream", "--file", streamPath, "--json"})
	if code := cli.Execute(rootSt, appSt); code != cli.ExitOK {
		t.Fatalf("stream exit=%d out=%s", code, outSt.String())
	}
	var streamEnv struct {
		Data StreamStats `json:"data"`
	}
	if err := json.Unmarshal(outSt.Bytes(), &streamEnv); err != nil {
		t.Fatal(err)
	}
	if streamEnv.Data.MeasuredHz != 200 || streamEnv.Data.Frames != 25 {
		t.Fatalf("stream command stats wrong: %+v", streamEnv.Data)
	}
	// missing --file -> validation exit 2.
	appStBad, _, _ := newXRTestApp(runner)
	rootStBad := cli.NewRootCommand(appStBad)
	RegisterXRCommands(rootStBad, appStBad)
	rootStBad.SetArgs([]string{"xr", "tracker", "stream", "--json"})
	if code := cli.Execute(rootStBad, appStBad); code != cli.ExitValidation {
		t.Fatalf("stream missing file expected exit 2, got %d", code)
	}

	// calibrate guide + readiness.
	appC, outC, _ := newXRTestApp(runner)
	rootC := cli.NewRootCommand(appC)
	RegisterXRCommands(rootC, appC)
	rootC.SetArgs([]string{"xr", "tracker", "calibrate", "--duration-sec", "5", "--json"})
	if code := cli.Execute(rootC, appC); code != cli.ExitOK {
		t.Fatalf("calibrate exit=%d out=%s", code, outC.String())
	}
	if !strings.Contains(outC.String(), "StartMotionTrackerCalibApp") {
		t.Fatalf("calibrate guide missing API step: %s", outC.String())
	}
	appCBad, _, _ := newXRTestApp(runner)
	rootCBad := cli.NewRootCommand(appCBad)
	RegisterXRCommands(rootCBad, appCBad)
	rootCBad.SetArgs([]string{"xr", "tracker", "calibrate", "--duration-sec", "99", "--json"})
	if code := cli.Execute(rootCBad, appCBad); code != cli.ExitValidation {
		t.Fatalf("calibrate bad duration expected exit 2, got %d", code)
	}

	// haptic recipe command + validation.
	appH, outH, _ := newXRTestApp(runner)
	rootH := cli.NewRootCommand(appH)
	RegisterXRCommands(rootH, appH)
	rootH.SetArgs([]string{"xr", "tracker", "haptic", "--hand", "right", "--amplitude", "0.45", "--duration-ms", "18", "--frequency-hz", "170", "--json"})
	if code := cli.Execute(rootH, appH); code != cli.ExitOK {
		t.Fatalf("haptic exit=%d out=%s", code, outH.String())
	}
	var hapticEnv struct {
		Data HapticRecipe `json:"data"`
	}
	if err := json.Unmarshal(outH.Bytes(), &hapticEnv); err != nil {
		t.Fatal(err)
	}
	if hapticEnv.Data.FrequencyHz != 170 || !strings.Contains(hapticEnv.Data.UnityCall, "SendHapticImpulse") {
		t.Fatalf("haptic command wrong: %+v", hapticEnv.Data)
	}
	appHBad, _, _ := newXRTestApp(runner)
	rootHBad := cli.NewRootCommand(appHBad)
	RegisterXRCommands(rootHBad, appHBad)
	rootHBad.SetArgs([]string{"xr", "tracker", "haptic", "--hand", "right", "--frequency-hz", "999", "--json"})
	if code := cli.Execute(rootHBad, appHBad); code != cli.ExitValidation {
		t.Fatalf("haptic bad freq expected exit 2, got %d", code)
	}

	// Annotation matrix: all tracker leaves are read-only recipe/probe/analysis.
	for _, path := range []string{
		"xr tracker status", "xr tracker joints", "xr tracker stream",
		"xr tracker calibrate", "xr tracker haptic",
	} {
		c, _, err := rootJ.Root().Find(strings.Fields(path))
		if err != nil || c == nil {
			t.Fatalf("%s missing: %v", path, err)
		}
		if cli.IsMutating(c) {
			t.Fatalf("%s must be read-only (recipe/probe only)", path)
		}
	}
}
