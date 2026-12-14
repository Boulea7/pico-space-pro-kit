package cast

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func writeTestPNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 64, 36))
	for y := 0; y < 36; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 4), G: uint8(y * 6), B: 128, A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func fakeOKDiagnose() *DiagnoseReport {
	return &DiagnoseReport{
		SchemaVersion: DiagnoseSchemaVersion,
		VerdictCode:   VerdictOK,
		Transport:     "usb",
		Stages: []DiagnoseStage{
			{ID: StageLoopbackForward, Status: "ok", Evidence: "rule present"},
			{ID: StageForwardHealth, Status: "ok", Evidence: "tcp ok"},
			{ID: StageWakeBusinessCode, Status: "ok", Evidence: "code 0"},
			{ID: StageCastPage, Status: "ok", Evidence: "200"},
			{ID: StageMediaGet, Status: "ok", Evidence: "200"},
			{ID: StageFLVTags, Status: "ok", Evidence: "video packet"},
			{ID: StageSampleDecode, Status: "ok", Evidence: "60 frames"},
		},
		Remediation: []Remediation{{Code: "measure", Command: "spacepro cast measure", Risk: "safe"}},
		PitRefs:     []string{"docs/DEVELOPER_FIELD_NOTES.md"},
	}
}

func fakePassMeasure() *MeasureReport {
	return &MeasureReport{
		SchemaVersion: MeasureSchemaVersion,
		Verdict:       "pass",
		FFProbe:       FFProbeInfo{Codec: "h264", Width: 3840, Height: 2160, FPSNominal: 30, FrameCount: 900},
		Measured:      MeasuredMetrics{DecodedFrames: 900, RealChangeFPS: 30, BlackRatio: 0},
		Thresholds:    DefaultMeasureThresholds(),
		Checks:        []MeasureCheck{{ID: "real_change_fps", Pass: true, Detail: "30 fps"}},
		MetricsSHA256: strings.Repeat("a", 64),
	}
}

func fakeOKOBS() *OBSDoctorReport {
	return &OBSDoctorReport{Status: "ok", Checks: []DoctorCheck{{Name: "mutex", Status: "ok"}}}
}

func TestParseAcceptTaskYAML(t *testing.T) {
	yaml := `
name: cast-link-smoke
slug: cast-smoke
source: http://192.0.2.10:13342/test.flv?abr_pts=-800
transport: wifi
local_port: 13342
remote_port: 3342
host: 192.0.2.10
duration_sec: 20
diagnose_duration_sec: 3
strict: true
obs_doctor: true
thresholds:
  min_real_change_fps: 25
  max_black_ratio: 0.02
  max_freeze_sec: 0.75
  max_stall_gap_ms: 1500
receiver:
  screenshot: ./shots/second-end.png
  manual: true
  label: meeting-recipient
  note: 接收端 OBS 投影截图
`
	task, err := ParseAcceptTask([]byte(yaml))
	if err != nil {
		t.Fatalf("ParseAcceptTask: %v", err)
	}
	if task.Name != "cast-link-smoke" || task.Slug != "cast-smoke" {
		t.Fatalf("name/slug not parsed: %+v", task)
	}
	if task.Transport != "wifi" || task.LocalPort != 13342 || task.RemotePort != 3342 || task.Host != "192.0.2.10" {
		t.Fatalf("transport fields wrong: %+v", task)
	}
	if task.DurationSec != 20 || task.DiagnoseDurationSec != 3 || !task.Strict {
		t.Fatalf("scalar fields wrong: %+v", task)
	}
	th := task.Thresholds
	if th.MinRealChangeFPS != 25 || th.MaxBlackRatio != 0.02 || th.MaxFreezeSec != 0.75 || th.MaxStallGapMS != 1500 {
		t.Fatalf("thresholds wrong: %+v", th)
	}
	if task.Receiver.Screenshot != "./shots/second-end.png" || !task.Receiver.Manual || task.Receiver.Label != "meeting-recipient" {
		t.Fatalf("receiver block wrong: %+v", task.Receiver)
	}

	// Empty task -> spec defaults.
	def, err := ParseAcceptTask(nil)
	if err != nil {
		t.Fatal(err)
	}
	if def.Transport != "usb" || def.LocalPort != 13342 || def.Thresholds.MinRealChangeFPS != 30 || !def.ObsDoctor {
		t.Fatalf("defaults wrong: %+v", def)
	}

	// Bad transport -> validation exit 2.
	_, err = ParseAcceptTask([]byte("transport: bluetooth\n"))
	ce := cli.AsCLIError(err)
	if ce.ExitCode != cli.ExitValidation {
		t.Fatalf("bad transport exit=%d want 2: %v", ce.ExitCode, err)
	}

	// Malformed line -> validation error.
	_, err = ParseAcceptTask([]byte("this is not a kv line\n"))
	if cli.ExitCodeOf(err) != cli.ExitValidation {
		t.Fatalf("malformed yaml should be validation error, got %v", err)
	}
}

func TestRunAcceptPassAggregatesEvidenceAndClaimDraft(t *testing.T) {
	out := t.TempDir()
	shot := filepath.Join(t.TempDir(), "second-end.png")
	writeTestPNG(t, shot)

	task := DefaultAcceptTask()
	task.Slug = "cast-unit"
	task.Receiver.Screenshot = shot

	deps := AcceptDeps{
		Diagnose:  func(context.Context, DiagnoseOptions) (*DiagnoseReport, error) { return fakeOKDiagnose(), nil },
		Measure:   func(context.Context, MeasureOptions) (*MeasureReport, error) { return fakePassMeasure(), nil },
		OBSDoctor: func(context.Context) (*OBSDoctorReport, *cli.DeviceInfo) { return fakeOKOBS(), nil },
	}
	rep, err := RunAccept(t.Context(), AcceptConfig{
		Task: task, SourceOverride: "http://127.0.0.1:13342/test.flv?abr_pts=-800",
		OutDir: out, SourceCommand: "spacepro cast accept --json",
	}, deps)
	if err != nil {
		t.Fatalf("RunAccept error: %v", err)
	}
	if rep.Verdict != "PASS" {
		t.Fatalf("verdict=%s criteria=%+v followups=%v", rep.Verdict, rep.Criteria, rep.Followups)
	}
	for _, k := range []string{"diagnose_ok", "measure_pass", "obs_doctor_ok", "receiver_confirm", "no_mutex_conflict"} {
		if !rep.Criteria[k] {
			t.Errorf("criterion %s not true: %+v", k, rep.Criteria)
		}
	}
	rc := rep.ReceiverConfirm
	if !rc.SecondEndScreenshot || rc.Path != "receiver/second-end.png" || len(rc.SHA256) != 64 || rc.Bytes == 0 {
		t.Fatalf("receiver confirm wrong: %+v", rc)
	}
	if rc.Width != 64 || rc.Height != 36 {
		t.Fatalf("receiver image dims=%dx%d want 64x36", rc.Width, rc.Height)
	}
	copied, err := os.ReadFile(filepath.Join(out, rc.Path))
	if err != nil {
		t.Fatalf("copied receiver artifact missing: %v", err)
	}
	if got := sha256Hex(copied); got != rc.SHA256 {
		t.Fatalf("receiver sha mismatch: %s != %s", got, rc.SHA256)
	}

	// Evidence files exist.
	for _, name := range []string{"report.json", "report.md", "diagnose.json", "obs-doctor.json", "qa-claim-draft.json", "receiver/second-end.png"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Errorf("expected evidence file %s: %v", name, err)
		}
	}

	// report.json round-trip.
	var onDisk AcceptReport
	raw, _ := os.ReadFile(filepath.Join(out, "report.json"))
	if err := json.Unmarshal(raw, &onDisk); err != nil {
		t.Fatalf("report.json invalid: %v", err)
	}
	if onDisk.Verdict != "PASS" || onDisk.ReceiverConfirm.SHA256 != rc.SHA256 {
		t.Fatalf("report.json mismatch: %+v", onDisk)
	}

	// QA claim draft: tier=receiver-confirm, unverified, hashed evidence.
	draft := rep.QAClaimDraft
	if draft == nil || draft.Tier != "receiver-confirm" || draft.Status != "unverified" || draft.Type != "claim" || draft.Schema != "qa-ledger/v1" {
		t.Fatalf("claim draft wrong: %+v", draft)
	}
	var foundReceiverEvidence bool
	for _, e := range draft.Evidence {
		if e.Tier == "receiver-confirm" {
			foundReceiverEvidence = true
			if e.Path != "receiver/second-end.png" || e.SHA256 != rc.SHA256 {
				t.Fatalf("draft receiver evidence wrong: %+v", e)
			}
		}
	}
	if !foundReceiverEvidence {
		t.Fatalf("draft evidence=%+v missing receiver-confirm entry", draft.Evidence)
	}
	draftRaw, _ := os.ReadFile(filepath.Join(out, "qa-claim-draft.json"))
	var draftOnDisk QAClaimDraft
	if err := json.Unmarshal(draftRaw, &draftOnDisk); err != nil {
		t.Fatalf("qa draft json invalid: %v", err)
	}
	if draftOnDisk.ID == "" || !strings.Contains(draftOnDisk.ClaimText, "PASS") {
		t.Fatalf("draft id/claim text wrong: %+v", draftOnDisk)
	}

	// report.md mentions the verdict and receiver hash.
	md, _ := os.ReadFile(filepath.Join(out, "report.md"))
	if !strings.Contains(string(md), "**PASS**") || !strings.Contains(string(md), rc.SHA256) {
		t.Fatalf("report.md missing verdict/hash:\n%s", md)
	}
}

func TestRunAcceptWithoutReceiverEvidenceFails(t *testing.T) {
	out := t.TempDir()
	task := DefaultAcceptTask()
	deps := AcceptDeps{
		Diagnose:  func(context.Context, DiagnoseOptions) (*DiagnoseReport, error) { return fakeOKDiagnose(), nil },
		Measure:   func(context.Context, MeasureOptions) (*MeasureReport, error) { return fakePassMeasure(), nil },
		OBSDoctor: func(context.Context) (*OBSDoctorReport, *cli.DeviceInfo) { return fakeOKOBS(), nil },
	}
	rep, err := RunAccept(t.Context(), AcceptConfig{
		Task: task, SourceOverride: "http://127.0.0.1:13342/test.flv", OutDir: out,
		ReceiverManual: true,
	}, deps)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Verdict != "FAIL" {
		t.Fatalf("expected FAIL without receiver artifact, got %s", rep.Verdict)
	}
	if rep.Criteria["receiver_confirm"] {
		t.Fatal("receiver_confirm criterion must be false")
	}
	if rep.ReceiverConfirm.SecondEndScreenshot || !rep.ReceiverConfirm.Manual {
		t.Fatalf("manual-only confirmation must not count as screenshot evidence: %+v", rep.ReceiverConfirm)
	}
	foundStageFail := false
	for _, s := range rep.Stages {
		if s.ID == "receiver_confirm" && s.Status == "fail" {
			foundStageFail = true
		}
	}
	if !foundStageFail {
		t.Fatalf("receiver stage should be fail: %+v", rep.Stages)
	}
}

func TestRunAcceptMeasureFailureAggregatesFollowups(t *testing.T) {
	out := t.TempDir()
	shot := filepath.Join(t.TempDir(), "shot.png")
	writeTestPNG(t, shot)
	task := DefaultAcceptTask()
	task.Receiver.Screenshot = shot
	failMeasure := fakePassMeasure()
	failMeasure.Verdict = "fail"
	failMeasure.Checks = []MeasureCheck{
		{ID: "real_change_fps", Pass: false, Detail: "12.78 < 30"},
		{ID: "black_ratio", Pass: false, Detail: "0.2"},
	}
	deps := AcceptDeps{
		Diagnose:  func(context.Context, DiagnoseOptions) (*DiagnoseReport, error) { return fakeOKDiagnose(), nil },
		Measure:   func(context.Context, MeasureOptions) (*MeasureReport, error) { return failMeasure, nil },
		OBSDoctor: func(context.Context) (*OBSDoctorReport, *cli.DeviceInfo) { return fakeOKOBS(), nil },
	}
	rep, err := RunAccept(t.Context(), AcceptConfig{Task: task, SourceOverride: "x.mp4", OutDir: out}, deps)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Verdict != "FAIL" || rep.Criteria["measure_pass"] {
		t.Fatalf("expected FAIL on measure failure: verdict=%s criteria=%+v", rep.Verdict, rep.Criteria)
	}
	joined := strings.Join(rep.Followups, ",")
	if !strings.Contains(joined, "measure-check:real_change_fps") || !strings.Contains(joined, "measure-check:black_ratio") {
		t.Fatalf("followups missing failed check ids: %v", rep.Followups)
	}
}

func TestRunAcceptRealMeasureStageWiresArtifactsIntoDraft(t *testing.T) {
	fx := castTestFixtures(t)
	out := t.TempDir()
	shot := filepath.Join(t.TempDir(), "second.png")
	writeTestPNG(t, shot)
	task := DefaultAcceptTask()
	task.Receiver.Screenshot = shot
	deps := AcceptDeps{
		Diagnose: func(context.Context, DiagnoseOptions) (*DiagnoseReport, error) { return fakeOKDiagnose(), nil },
		Measure: func(ctx context.Context, o MeasureOptions) (*MeasureReport, error) {
			return RunMeasure(ctx, o, MeasureDeps{Runner: cli.OSRunner{}})
		},
		OBSDoctor: func(context.Context) (*OBSDoctorReport, *cli.DeviceInfo) { return fakeOKOBS(), nil },
	}
	rep, err := RunAccept(t.Context(), AcceptConfig{
		Task: task, SourceOverride: fx.clean30, OutDir: out,
	}, deps)
	if err != nil {
		t.Fatalf("real measure stage error: %v", err)
	}
	if rep.Verdict != "PASS" {
		t.Fatalf("real clean fixture accept should PASS: %+v", rep.Criteria)
	}
	if _, err := os.Stat(filepath.Join(out, "measure", "metrics.json")); err != nil {
		t.Fatalf("measure metrics.json should live under evidence/measure: %v", err)
	}
	var hasDSP bool
	for _, e := range rep.QAClaimDraft.Evidence {
		if e.Path == "measure/metrics.json" && e.Tier == "offline-dsp" && len(e.SHA256) == 64 {
			hasDSP = true
		}
	}
	if !hasDSP {
		t.Fatalf("claim draft must hash measure/metrics.json as offline-dsp: %+v", rep.QAClaimDraft.Evidence)
	}
}

func TestAcceptCLIRcMappingWithFakeOrchestrator(t *testing.T) {
	tests := []struct {
		name        string
		report      *AcceptReport
		wantCode    int
		wantErrCode string
	}{
		{
			name:     "pass_exit0",
			report:   &AcceptReport{Verdict: "PASS", Criteria: map[string]bool{"receiver_confirm": true}, Stages: []AcceptStageResult{}},
			wantCode: cli.ExitOK,
		},
		{
			name:        "fail_exit1",
			report:      &AcceptReport{Verdict: "FAIL", Criteria: map[string]bool{"measure_pass": false}, Stages: []AcceptStageResult{}},
			wantCode:    cli.ExitRuntime,
			wantErrCode: "CAST_ACCEPT_NOT_PASS",
		},
		{
			name:        "conflict_exit5",
			report:      &AcceptReport{Verdict: "FAIL", ConflictCode: VerdictPDCConnectConflict, Criteria: map[string]bool{}, Stages: []AcceptStageResult{}},
			wantCode:    cli.ExitConflict,
			wantErrCode: "CAST_ACCEPT_CONFLICT",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runner := cli.NewFakeRunner()
			app, out, _ := newTestApp(runner)
			root := cli.NewRootCommand(app)
			hooks := Hooks{RunAccept: func(context.Context, AcceptConfig) (*AcceptReport, error) {
				return tc.report, nil
			}}
			RegisterCastCommandsWithHooks(root, app, hooks)
			root.SetArgs([]string{"cast", "accept", "--source", "http://127.0.0.1:13342/test.flv",
				"--out", t.TempDir(), "--json"})
			code := cli.Execute(root, app)
			if code != tc.wantCode {
				t.Fatalf("exit=%d want %d; out=%s", code, tc.wantCode, out.String())
			}
			if tc.wantErrCode != "" && !strings.Contains(out.String(), tc.wantErrCode) {
				t.Fatalf("output missing %s: %s", tc.wantErrCode, out.String())
			}
		})
	}
}

func TestAcceptCLIParsesTaskYAMLIntoOrchestratorConfig(t *testing.T) {
	taskPath := filepath.Join(t.TempDir(), "cast-accept.yaml")
	shot := filepath.Join(t.TempDir(), "shot.png")
	writeTestPNG(t, shot)
	yamlContent := "source: http://192.0.2.20:13342/test.flv?abr_pts=-800\n" +
		"transport: usb\n" +
		"duration_sec: 12\n" +
		"thresholds:\n  min_real_change_fps: 27\n  max_black_ratio: 0.005\n" +
		"receiver:\n  screenshot: " + shot + "\n  manual: true\n"
	if err := os.WriteFile(taskPath, []byte(yamlContent), 0o644); err != nil {
		t.Fatal(err)
	}

	var captured AcceptConfig
	runner := cli.NewFakeRunner()
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	hooks := Hooks{RunAccept: func(_ context.Context, cfg AcceptConfig) (*AcceptReport, error) {
		captured = cfg
		return &AcceptReport{Verdict: "PASS", Criteria: map[string]bool{}, Stages: []AcceptStageResult{}}, nil
	}}
	RegisterCastCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"cast", "accept", "--task", taskPath, "--out", t.TempDir(), "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("exit=%d want 0; out=%s", code, out.String())
	}
	if captured.SourceOverride != "http://192.0.2.20:13342/test.flv?abr_pts=-800" {
		t.Fatalf("source not passed from YAML: %q", captured.SourceOverride)
	}
	if captured.Task.DurationSec != 12 || captured.Task.Thresholds.MinRealChangeFPS != 27 || captured.Task.Thresholds.MaxBlackRatio != 0.005 {
		t.Fatalf("task thresholds not parsed: %+v", captured.Task)
	}
	if captured.Task.Receiver.Screenshot != shot || !captured.Task.Receiver.Manual {
		t.Fatalf("receiver config not parsed: %+v", captured.Task.Receiver)
	}
}

func TestAcceptCLIMissingSourceExit2(t *testing.T) {
	app, out, _ := newTestApp(cli.NewFakeRunner())
	root := cli.NewRootCommand(app)
	RegisterCastCommands(root, app)
	root.SetArgs([]string{"cast", "accept", "--out", t.TempDir(), "--json"})
	if code := cli.Execute(root, app); code != cli.ExitValidation {
		t.Fatalf("missing source exit=%d want 2; out=%s", code, out.String())
	}
	if !strings.Contains(out.String(), "CAST_ACCEPT_SOURCE_REQUIRED") {
		t.Fatalf("expected CAST_ACCEPT_SOURCE_REQUIRED: %s", out.String())
	}
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
