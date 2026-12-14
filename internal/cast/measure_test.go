package cast

import (
	"encoding/hex"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func runMeasureCore(t *testing.T, source, outDir string, th MeasureThresholds) *MeasureReport {
	t.Helper()
	rep, err := RunMeasure(t.Context(), MeasureOptions{
		Source:          source,
		DurationSec:     0,
		OutDir:          outDir,
		Thresholds:      th,
		SpaceProVersion: "test",
	}, MeasureDeps{Runner: cli.OSRunner{}})
	if err != nil {
		t.Fatalf("RunMeasure(%s) unexpected error: %v", source, err)
	}
	return rep
}

func TestMeasureRecoversInjectedFixtureParameters(t *testing.T) {
	fx := castTestFixtures(t)
	out := t.TempDir()
	rep := runMeasureCore(t, fx.badSegments, out, DefaultMeasureThresholds())

	if rep.Verdict != "fail" {
		t.Fatalf("combined defect fixture must verdict=fail with default gates, got %s", rep.Verdict)
	}
	m := rep.Measured

	// 90 motion + 45 black + 90 freeze-clone frames = 225 decoded frames.
	if m.DecodedFrames < 223 || m.DecodedFrames > 227 {
		t.Fatalf("decoded_frames=%d, want ~225", m.DecodedFrames)
	}
	if rep.FFProbe.FrameCount != 225 {
		t.Fatalf("ffprobe frame_count=%d, want 225", rep.FFProbe.FrameCount)
	}
	if rep.FFProbe.Codec != "h264" || rep.FFProbe.Width != 320 || rep.FFProbe.Height != 240 {
		t.Fatalf("unexpected ffprobe: %+v", rep.FFProbe)
	}
	if !approx(rep.FFProbe.FPSNominal, 30, 0.01) {
		t.Fatalf("fps_nominal=%v want 30", rep.FFProbe.FPSNominal)
	}

	// Black segment: 45 of 225 frames = 0.20 timeline share; interval [3.0,4.5].
	if !approx(m.BlackRatio, 0.20, 0.02) {
		t.Fatalf("black_ratio=%v want ~0.20", m.BlackRatio)
	}
	if len(m.BlackSegments) != 1 {
		t.Fatalf("black_segments=%+v want exactly 1", m.BlackSegments)
	}
	bs := m.BlackSegments[0]
	if !approx(bs.Start, 3.0, 0.15) || !approx(bs.End, 4.5, 0.15) {
		t.Fatalf("black segment [%v,%v] want ~[3.0,4.5]", bs.Start, bs.End)
	}
	if d := bs.End - bs.Start; !approx(d, 1.5, 0.2) {
		t.Fatalf("black duration=%v want ~1.5s", d)
	}

	// Freeze segment: the 60 cloned frames form a 2.0s run [7.5,9.5].
	var freeze *TimeSegment
	for i := range m.FreezeSegments {
		d := m.FreezeSegments[i].End - m.FreezeSegments[i].Start
		if approx(d, 2.0, 0.25) {
			freeze = &m.FreezeSegments[i]
		}
	}
	if freeze == nil {
		t.Fatalf("no ~2.0s freeze segment in %+v", m.FreezeSegments)
	}
	if !approx(freeze.Start, 7.5, 0.2) || !approx(freeze.End, 9.5, 0.2) {
		t.Fatalf("freeze segment [%v,%v] want ~[7.5,9.5]", freeze.Start, freeze.End)
	}

	// Timestamp gap: +2s PTS shift after frame 134 -> ~2033ms stall at ts~4.467.
	if len(m.Stalls) != 1 {
		t.Fatalf("stalls=%+v want exactly 1", m.Stalls)
	}
	st := m.Stalls[0]
	if !approx(st.GapMS, 2033, 150) {
		t.Fatalf("stall gap_ms=%v want ~2033", st.GapMS)
	}
	if !approx(st.TS, 4.467, 0.15) {
		t.Fatalf("stall ts=%v want ~4.467", st.TS)
	}
	if !approx(m.TimestampGapsP95MS, 33.33, 2.0) {
		t.Fatalf("timestamp_gaps_p95_ms=%v want ~33.33", m.TimestampGapsP95MS)
	}

	// Real change rate is depressed by the black/freeze spans (~12.8 fps),
	// and must NOT be reported as the nominal 30 fps.
	if m.RealChangeFPS >= 20 {
		t.Fatalf("real_change_fps=%v unexpectedly high for defect fixture", m.RealChangeFPS)
	}

	// Contact sheet: non-empty JPEG with real dimensions.
	if len(rep.ContactSheet) != 1 {
		t.Fatalf("contact_sheet=%v want 1 path", rep.ContactSheet)
	}
	sheetPath := rep.ContactSheet[0]
	if !filepath.IsAbs(sheetPath) {
		t.Fatalf("contact sheet path should be absolute: %s", sheetPath)
	}
	cfg, _, err := image.DecodeConfig(mustOpen(t, sheetPath))
	if err != nil {
		t.Fatalf("contact sheet not a decodable image: %v", err)
	}
	if cfg.Width < 800 || cfg.Height < 400 {
		t.Fatalf("contact sheet dimensions %dx%d too small", cfg.Width, cfg.Height)
	}
	if info, err := os.Stat(sheetPath); err != nil || info.Size() < 1000 {
		t.Fatalf("contact sheet missing/empty: %v", err)
	}

	// metrics_sha256 is a stable 64-hex digest over the canonical payload.
	if len(rep.MetricsSHA256) != 64 {
		t.Fatalf("metrics_sha256=%q not 64 hex", rep.MetricsSHA256)
	}
	if _, err := hex.DecodeString(rep.MetricsSHA256); err != nil {
		t.Fatalf("metrics_sha256 not hex: %v", err)
	}
	if got := HashMeasureMetrics(rep.FFProbe, rep.Measured, rep.Thresholds, rep.Checks); got != rep.MetricsSHA256 {
		t.Fatalf("metrics_sha256 mismatch: report=%s recomputed=%s", rep.MetricsSHA256, got)
	}

	// Persisted metrics.json round-trips the same verdict and hash.
	raw, err := os.ReadFile(filepath.Join(out, "metrics.json"))
	if err != nil {
		t.Fatalf("metrics.json not written: %v", err)
	}
	var onDisk MeasureReport
	if err := json.Unmarshal(raw, &onDisk); err != nil {
		t.Fatalf("metrics.json invalid: %v", err)
	}
	if onDisk.Verdict != "fail" || onDisk.MetricsSHA256 != rep.MetricsSHA256 {
		t.Fatalf("metrics.json mismatch: verdict=%s sha=%s", onDisk.Verdict, onDisk.MetricsSHA256)
	}

	// The four threshold gates must fail on the injected defects; the
	// structural probe/decode/sheet checks must pass.
	failed := map[string]bool{}
	passed := map[string]bool{}
	for _, c := range rep.Checks {
		if c.Pass {
			passed[c.ID] = true
		} else {
			failed[c.ID] = true
		}
	}
	for _, id := range []string{"real_change_fps", "black_ratio", "freeze_segments", "stall_gap"} {
		if !failed[id] {
			t.Errorf("expected check %s to fail on defect fixture", id)
		}
	}
	for _, id := range []string{"ffprobe_video", "decoded_frames", "contact_sheet"} {
		if !passed[id] {
			t.Errorf("expected check %s to pass, checks=%+v", id, rep.Checks)
		}
	}
	if rep.ToolVersions.FFmpeg == "" || rep.ToolVersions.SpacePro != "test" {
		t.Fatalf("tool_versions incomplete: %+v", rep.ToolVersions)
	}
}

func TestMeasureCleanTestsrcPassesDefaultThresholds(t *testing.T) {
	fx := castTestFixtures(t)
	rep := runMeasureCore(t, fx.clean30, t.TempDir(), DefaultMeasureThresholds())
	if rep.Verdict != "pass" {
		for _, c := range rep.Checks {
			if !c.Pass {
				t.Logf("failing check %s: %s", c.ID, c.Detail)
			}
		}
		t.Fatalf("clean 30fps testsrc must pass default gates, got verdict=%s", rep.Verdict)
	}
	m := rep.Measured
	if !approx(m.RealChangeFPS, 30, 0.6) {
		t.Fatalf("real_change_fps=%v want ~30", m.RealChangeFPS)
	}
	if m.BlackRatio != 0 {
		t.Fatalf("clean clip black_ratio=%v want 0", m.BlackRatio)
	}
	if len(m.BlackSegments) != 0 || len(m.FreezeSegments) != 0 || len(m.Stalls) != 0 {
		t.Fatalf("clean clip must have no segments/stalls: %+v", m)
	}
	if m.DecodedFrames != 180 {
		t.Fatalf("decoded_frames=%d want 180", m.DecodedFrames)
	}
}

func TestMeasureRotationHintFromDisplayMatrix(t *testing.T) {
	fx := castTestFixtures(t)
	rep := runMeasureCore(t, fx.rot180, t.TempDir(), DefaultMeasureThresholds())
	if rep.FFProbe.OrientationHint != "rotate_180" {
		t.Fatalf("ffprobe orientation_hint=%q want rotate_180", rep.FFProbe.OrientationHint)
	}
	if rep.Measured.OrientationHint != "rotate_180" {
		t.Fatalf("measured orientation_hint=%q want rotate_180", rep.Measured.OrientationHint)
	}
	if rep.Verdict != "pass" {
		t.Fatalf("rotated clean clip should still pass metrics, verdict=%s", rep.Verdict)
	}
}

func TestMeasureMissingFFmpegReturnsExit4(t *testing.T) {
	runner := cli.NewFakeRunner() // no ffmpeg/ffprobe binaries registered
	_, err := RunMeasure(t.Context(), MeasureOptions{
		Source:          "whatever.mp4",
		DurationSec:     0,
		OutDir:          t.TempDir(),
		Thresholds:      DefaultMeasureThresholds(),
		SpaceProVersion: "test",
	}, MeasureDeps{Runner: runner})
	if err == nil {
		t.Fatal("expected error when ffmpeg missing")
	}
	ce := cli.AsCLIError(err)
	if ce.ExitCode != cli.ExitAuthOrConfirm || ce.Detail.Code != "CAST_FFMPEG_MISSING" {
		t.Fatalf("expected exit 4 CAST_FFMPEG_MISSING, got code=%s exit=%d err=%v", ce.Detail.Code, ce.ExitCode, err)
	}
}

func TestMeasureMissingLocalSourceReturnsExit3(t *testing.T) {
	_, err := RunMeasure(t.Context(), MeasureOptions{
		Source:          filepath.Join(t.TempDir(), "does-not-exist.mp4"),
		DurationSec:     0,
		OutDir:          t.TempDir(),
		Thresholds:      DefaultMeasureThresholds(),
		SpaceProVersion: "test",
	}, MeasureDeps{Runner: cli.OSRunner{}})
	if err == nil {
		t.Fatal("expected source unreachable error")
	}
	ce := cli.AsCLIError(err)
	if ce.ExitCode != cli.ExitOffline {
		t.Fatalf("expected exit 3, got %d (%s)", ce.ExitCode, ce.Detail.Code)
	}
}

func TestMeasureEmptySourceValidationExit2(t *testing.T) {
	_, err := RunMeasure(t.Context(), MeasureOptions{OutDir: t.TempDir()}, MeasureDeps{Runner: cli.OSRunner{}})
	ce := cli.AsCLIError(err)
	if ce.ExitCode != cli.ExitValidation {
		t.Fatalf("expected exit 2, got %d", ce.ExitCode)
	}
}

func TestMeasureCLIJSONExitCodesAndEnvelope(t *testing.T) {
	fx := castTestFixtures(t)

	// Defect fixture -> exit 1 with structured data verdict=fail.
	app, out, _ := newTestApp(cli.OSRunner{})
	root := cli.NewRootCommand(app)
	RegisterCastCommands(root, app)
	root.SetArgs([]string{"cast", "measure", "--source", fx.badSegments, "--duration-sec", "0",
		"--out", t.TempDir(), "--json"})
	if code := cli.Execute(root, app); code != cli.ExitRuntime {
		t.Fatalf("defect measure CLI exit=%d want 1; stdout=%s", code, out.String())
	}
	var env struct {
		OK    bool             `json:"ok"`
		Data  MeasureReport    `json:"data"`
		Error *cli.ErrorDetail `json:"error"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid envelope: %v\n%s", err, out.String())
	}
	if env.OK || env.Data.Verdict != "fail" || env.Error == nil || env.Error.Code != "CAST_MEASURE_THRESHOLD_FAILED" {
		t.Fatalf("unexpected envelope: ok=%v verdict=%s err=%+v", env.OK, env.Data.Verdict, env.Error)
	}

	// Clean fixture -> exit 0.
	app2, out2, _ := newTestApp(cli.OSRunner{})
	root2 := cli.NewRootCommand(app2)
	RegisterCastCommands(root2, app2)
	root2.SetArgs([]string{"cast", "measure", "--source", fx.clean30, "--duration-sec", "0",
		"--out", t.TempDir(), "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("clean measure CLI exit=%d want 0; stdout=%s", code, out2.String())
	}
	var okEnv struct {
		OK   bool          `json:"ok"`
		Data MeasureReport `json:"data"`
	}
	if err := json.Unmarshal(out2.Bytes(), &okEnv); err != nil {
		t.Fatalf("invalid envelope: %v", err)
	}
	if !okEnv.OK || okEnv.Data.Verdict != "pass" {
		t.Fatalf("expected pass envelope, got ok=%v verdict=%s", okEnv.OK, okEnv.Data.Verdict)
	}

	// Missing --source -> exit 2.
	app3, out3, _ := newTestApp(cli.NewFakeRunner())
	root3 := cli.NewRootCommand(app3)
	RegisterCastCommands(root3, app3)
	root3.SetArgs([]string{"cast", "measure", "--json"})
	if code := cli.Execute(root3, app3); code != cli.ExitValidation {
		t.Fatalf("missing source exit=%d want 2; out=%s", code, out3.String())
	}
	if !strings.Contains(out3.String(), "CAST_MEASURE_SOURCE_REQUIRED") {
		t.Fatalf("expected CAST_MEASURE_SOURCE_REQUIRED in %s", out3.String())
	}
}

func approx(got, want, tol float64) bool {
	d := got - want
	if d < 0 {
		d = -d
	}
	return d <= tol
}

func mustOpen(t *testing.T, path string) *os.File {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}
