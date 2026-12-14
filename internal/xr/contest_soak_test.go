package xr

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestBuildContestWindowLayout(t *testing.T) {
	plan := BuildContestWindowLayout()
	if plan.Layout != ContestLayoutName+"-3window" {
		t.Fatalf("unexpected layout id %q", plan.Layout)
	}
	if len(plan.Windows) != 3 {
		t.Fatalf("expected 3 fixed windows, got %d", len(plan.Windows))
	}
	roles := map[string]string{}
	seenIDs := map[string]bool{}
	for _, w := range plan.Windows {
		if w.WindowID == "" || seenIDs[w.WindowID] {
			t.Fatalf("window ids must be non-empty and unique: %+v", w)
		}
		seenIDs[w.WindowID] = true
		roles[w.Role] = w.WindowID
		if len(w.Actions) == 0 {
			t.Fatalf("window %s has no actions", w.WindowID)
		}
		for _, a := range w.Actions {
			if a.Function == "" || a.Package == "" {
				t.Fatalf("action missing function/package: %+v", a)
			}
			if id, ok := a.Params["window_id"]; ok {
				if id != w.WindowID {
					t.Fatalf("action window_id %v does not match window %s", id, w.WindowID)
				}
			}
		}
	}
	if roles[ContestRoleMain] != ContestWindowMain ||
		roles[ContestRoleHUD] != ContestWindowHUD ||
		roles[ContestRoleSide] != ContestWindowSide {
		t.Fatalf("unexpected role->window mapping: %+v", roles)
	}
	if len(plan.Actions) != 8 {
		t.Fatalf("expected 8 flattened actions (4+2+2), got %d", len(plan.Actions))
	}
}

func TestWorkspaceContestPresetCommand(t *testing.T) {
	// Dry-run contract: deterministic plan through the full Cobra/Envelope path.
	app, out, _ := newXRTestApp(cli.NewFakeRunner())
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	root.SetArgs([]string{"xr", "workspace", ContestLayoutName, "--dry-run", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("contest dry-run exit=%d out=%s", code, out.String())
	}
	var env struct {
		OK   bool            `json:"ok"`
		Data WorkspaceResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || env.Data.Preset != ContestLayoutName || len(env.Data.Windows) != 3 || len(env.Data.Actions) != 8 {
		t.Fatalf("unexpected contest envelope: %+v", env.Data)
	}
	raw := out.String()
	for _, id := range []string{ContestWindowMain, ContestWindowHUD, ContestWindowSide} {
		if !strings.Contains(raw, id) {
			t.Fatalf("contest envelope missing fixed window id %s", id)
		}
	}

	// Live (faked) execution: every planned action is mapped to a pico-cli call
	// and recorded ok; the fixed window ids reach the subprocess arguments.
	runner := cli.NewFakeRunner()
	runner.StubContains("pico-cli app-function", cli.CmdResult{Stdout: `{"status":"ok"}`}, nil)
	app2, out2, _ := newXRTestApp(runner)
	root2 := cli.NewRootCommand(app2)
	RegisterXRCommands(root2, app2)
	root2.SetArgs([]string{"xr", "workspace", ContestLayoutName, "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("contest execute exit=%d out=%s", code, out2.String())
	}
	var execEnv struct {
		Data WorkspaceResult `json:"data"`
	}
	if err := json.Unmarshal(out2.Bytes(), &execEnv); err != nil {
		t.Fatal(err)
	}
	for i, a := range execEnv.Data.Actions {
		if a.Status != "ok" {
			t.Fatalf("action %d (%s) status=%s detail=%s", i, a.Function, a.Status, a.Detail)
		}
	}
	var cmdLines []string
	for _, call := range runner.Calls() {
		if call.Name == "pico-cli" {
			cmdLines = append(cmdLines, call.CommandLine())
		}
	}
	joined := strings.Join(cmdLines, "\n")
	for _, id := range []string{ContestWindowMain, ContestWindowHUD, ContestWindowSide} {
		if !strings.Contains(joined, id) {
			t.Fatalf("pico-cli calls never carried window id %s:\n%s", id, joined)
		}
	}
}

func TestSoakGfxParsingAndFPS(t *testing.T) {
	fixture := strings.Join([]string{
		"Applications Graphics Acceleration Info:",
		"Uptime: 123456789 Realtime: 123456789",
		"Context priority: 0",
		"Total frames rendered: 128450",
		"Janky frames: 1203 (0.94%)",
		"50th percentile: 8ms",
	}, "\n")
	total, janky := parseGfxInfoCounters(fixture)
	if total != 128450 || janky != 1203 {
		t.Fatalf("unexpected counters total=%d janky=%d", total, janky)
	}
	if total, janky = parseGfxInfoCounters(""); total != 0 || janky != 0 {
		t.Fatalf("empty gfx output must parse to zero, got %d/%d", total, janky)
	}

	samples := []SoakSample{
		{SampleIndex: 1, FramesRendered: 0},
		{SampleIndex: 2, FramesRendered: 1800},
		{SampleIndex: 3, FramesRendered: 3600},
	}
	enrichSoakFPS(samples, 30)
	if samples[1].FPS != 60 || samples[2].FPS != 60 {
		t.Fatalf("expected 60fps intervals, got %v %v", samples[1].FPS, samples[2].FPS)
	}
	avg, min, intervals := summarizeSoakFPS(samples)
	if intervals != 2 || avg != 60 || min != 60 {
		t.Fatalf("unexpected fps summary avg=%v min=%v n=%d", avg, min, intervals)
	}

	// Counter reset must not produce a negative FPS.
	reset := []SoakSample{{FramesRendered: 5000}, {FramesRendered: 10}}
	enrichSoakFPS(reset, 1)
	if reset[1].FPS != 10 {
		t.Fatalf("counter reset should fall back to current counter, got %v", reset[1].FPS)
	}
}

func TestSoakFinalizeGates(t *testing.T) {
	// PSS growth gate trips; FPS gate passes.
	res := &SoakTestResult{
		Package:     "dev.contest.app",
		IntervalSec: 30,
		Passed:      true,
		Samples: []SoakSample{
			{SampleIndex: 1, TotalPSSKB: 100000, FramesRendered: 0},
			{SampleIndex: 2, TotalPSSKB: 130000, FramesRendered: 1800},
		},
	}
	finalizeSoakResult(res, SoakCriteria{MaxPSSGrowthPct: 20, MinFPS: 50})
	if res.Passed {
		t.Fatalf("expected PSS growth gate to fail: %+v", res.FailureReasons)
	}
	if res.PSSGrowthPct != 30 || res.AvgFPS != 60 {
		t.Fatalf("unexpected trend fps growth=%.1f avgFps=%.1f", res.PSSGrowthPct, res.AvgFPS)
	}
	found := false
	for _, r := range res.FailureReasons {
		if strings.Contains(r, "PSS growth") {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing PSS gate reason: %v", res.FailureReasons)
	}

	// FPS gate trips when average is below threshold.
	low := &SoakTestResult{
		IntervalSec: 1,
		Passed:      true,
		Samples: []SoakSample{
			{SampleIndex: 1, FramesRendered: 0},
			{SampleIndex: 2, FramesRendered: 30},
		},
	}
	finalizeSoakResult(low, SoakCriteria{MinFPS: 60})
	if low.Passed || low.AvgFPS != 30 {
		t.Fatalf("expected FPS gate failure, got passed=%v avg=%v reasons=%v", low.Passed, low.AvgFPS, low.FailureReasons)
	}

	// No frame counters + FPS gate: warning only, hard verdict stays green.
	noGfx := &SoakTestResult{
		IntervalSec: 30,
		Passed:      true,
		Samples:     []SoakSample{{SampleIndex: 1}, {SampleIndex: 2}},
	}
	finalizeSoakResult(noGfx, SoakCriteria{MinFPS: 30})
	if !noGfx.Passed || len(noGfx.Warnings) != 1 {
		t.Fatalf("expected fps-unavailable warning without failure: passed=%v warnings=%v", noGfx.Passed, noGfx.Warnings)
	}
}

func TestSoakReportWriteRedactsDeviceSerial(t *testing.T) {
	serial := "PB" + "3110" + "SOAKREPORT01"
	dir := t.TempDir()
	path := filepath.Join(dir, "accept", "soak.json")
	report := buildSoakReport(SoakTestResult{
		Package:     "dev.contest.app",
		DurationSec: 1,
		IntervalSec: 1,
		Passed:      true,
		Samples:     []SoakSample{{SampleIndex: 1, Alive: true, PID: "4321"}},
	}, SoakCriteria{}, &cli.DeviceInfo{Serial: serial, Model: "B3110"}, "pass")
	if err := writeSoakReport(path, report, false); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Contains(text, serial) {
		t.Fatalf("report file leaked raw device serial")
	}
	// json.MarshalIndent HTML-escapes '<' as <; the marker name itself is stable.
	if !strings.Contains(text, "REDACTED_SERIAL") {
		t.Fatalf("report file should contain the redacted serial marker: %s", text)
	}
	var parsed SoakReport
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.SchemaVersion != SoakReportSchemaVersion || parsed.Verdict != "pass" {
		t.Fatalf("unexpected report header: %+v", parsed)
	}

	// --no-redact path keeps the artifact verbatim (caller opt-in).
	rawPath := filepath.Join(dir, "raw.json")
	if err := writeSoakReport(rawPath, report, true); err != nil {
		t.Fatal(err)
	}
	rawBytes, _ := os.ReadFile(rawPath)
	if !strings.Contains(string(rawBytes), serial) {
		t.Fatalf("no-redact report should preserve serial when explicitly requested")
	}
}

func TestWaitSoakIntervalCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if waitSoakInterval(ctx, time.Second) {
		t.Fatal("cancelled context must return false")
	}
}

func TestSoakCommandReportFileAndValidation(t *testing.T) {
	serial := "PB" + "3110" + "SOAKCMD0001"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("date +%s.%3N", cli.CmdResult{Stdout: "1800000000.123"}, nil)
	runner.StubContains("dumpsys battery", cli.CmdResult{Stdout: "Current Battery Service state:\n  temperature: 325"}, nil)
	runner.StubContains("pidof dev.contest.report", cli.CmdResult{Stdout: "4321"}, nil)
	runner.StubContains("dumpsys meminfo dev.contest.report", cli.CmdResult{Stdout: "TOTAL PSS:   128000"}, nil)
	runner.StubContains("dumpsys gfxinfo dev.contest.report", cli.CmdResult{
		Stdout: "Total frames rendered: 6000\nJanky frames: 30\n",
	}, nil)
	runner.StubContains("logcat -d", cli.CmdResult{Stdout: ""}, nil)

	reportPath := filepath.Join(t.TempDir(), "acceptance", "soak-1.json")
	app, out, _ := newXRTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	root.SetArgs([]string{
		"xr", "soak-test", "--package", "dev.contest.report",
		"--max-samples", "1", "--report", reportPath, "--json",
	})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("soak with report exit=%d out=%s", code, out.String())
	}
	var env struct {
		OK   bool           `json:"ok"`
		Data SoakTestResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || !env.Data.Passed || env.Data.ReportPath != reportPath {
		t.Fatalf("unexpected soak envelope: %+v", env.Data)
	}
	if len(env.Data.Samples) != 1 || env.Data.Samples[0].FramesRendered != 6000 || env.Data.Samples[0].BatteryC == nil || *env.Data.Samples[0].BatteryC != 32.5 {
		t.Fatalf("sample gfx counters missing: %+v", env.Data.Samples)
	}
	reportBytes, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("report file not written: %v", err)
	}
	var report SoakReport
	if err := json.Unmarshal(reportBytes, &report); err != nil {
		t.Fatal(err)
	}
	if report.SchemaVersion != SoakReportSchemaVersion || report.Verdict != "pass" ||
		report.Result.Package != "dev.contest.report" || len(report.Result.Samples) != 1 {
		t.Fatalf("unexpected report content: %+v", report)
	}
	if strings.Contains(string(reportBytes), serial) {
		t.Fatal("committed-runtime report artifact must be redacted by default")
	}

	// Dry-run also emits a planned template report for the T19 runbook dry-run.
	planPath := filepath.Join(t.TempDir(), "plan.json")
	appDry, dryOut, _ := newXRTestApp(cli.NewFakeRunner())
	rootDry := cli.NewRootCommand(appDry)
	RegisterXRCommands(rootDry, appDry)
	rootDry.SetArgs([]string{
		"xr", "soak-test", "--package", "dev.contest.app",
		"--dry-run", "--report", planPath, "--json",
	})
	if code := cli.Execute(rootDry, appDry); code != cli.ExitOK {
		t.Fatalf("dry-run report exit=%d out=%s", code, dryOut.String())
	}
	planBytes, err := os.ReadFile(planPath)
	if err != nil {
		t.Fatal(err)
	}
	var planReport SoakReport
	if err := json.Unmarshal(planBytes, &planReport); err != nil {
		t.Fatal(err)
	}
	if planReport.Verdict != "planned" || planReport.SchemaVersion != SoakReportSchemaVersion {
		t.Fatalf("expected planned template report, got %+v", planReport)
	}

	// Invalid package (shell-metacharacter injection attempt) -> validation exit 2.
	appBad, _, _ := newXRTestApp(runner)
	rootBad := cli.NewRootCommand(appBad)
	RegisterXRCommands(rootBad, appBad)
	rootBad.SetArgs([]string{"xr", "soak-test", "--package", "dev.bad;rm -rf /", "--json"})
	if code := cli.Execute(rootBad, appBad); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation for malicious package, got %d", code)
	}
}

func TestSoakCommandDetectsPIDRestartAndGrowth(t *testing.T) {
	serial := "PB" + "3110" + "SOAKFLAKE02"
	var mu sync.Mutex
	pidCalls := 0
	gfxCalls := 0
	runner := cli.NewFakeRunner()
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		line := name + " " + strings.Join(args, " ")
		switch {
		case line == "adb devices -l":
			return cli.CmdResult{Stdout: "List of devices attached\n" + serial + " device model:B3110\n"}, nil
		case strings.Contains(line, "pidof dev.contest.flake"):
			mu.Lock()
			pidCalls++
			n := pidCalls
			mu.Unlock()
			if n == 1 {
				return cli.CmdResult{Stdout: "1111"}, nil
			}
			return cli.CmdResult{Stdout: "2222"}, nil
		case strings.Contains(line, "dumpsys meminfo dev.contest.flake"):
			mu.Lock()
			n := pidCalls
			mu.Unlock()
			if n <= 1 {
				return cli.CmdResult{Stdout: "TOTAL PSS:   100000"}, nil
			}
			return cli.CmdResult{Stdout: "TOTAL PSS:   140000"}, nil
		case strings.Contains(line, "dumpsys gfxinfo dev.contest.flake"):
			mu.Lock()
			gfxCalls++
			n := gfxCalls
			mu.Unlock()
			if n == 1 {
				return cli.CmdResult{Stdout: "Total frames rendered: 0\nJanky frames: 0\n"}, nil
			}
			return cli.CmdResult{Stdout: "Total frames rendered: 60\nJanky frames: 1\n"}, nil
		case strings.Contains(line, "logcat -d"):
			return cli.CmdResult{Stdout: ""}, nil
		default:
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked: " + line}, nil
		}
	}

	app, out, _ := newXRTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	root.SetArgs([]string{
		"xr", "soak-test", "--package", "dev.contest.flake",
		"--max-samples", "2", "--interval", "1",
		"--max-pss-growth-pct", "20", "--min-fps", "30", "--json",
	})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("soak run itself should exit 0 with verdict in data, got %d: %s", code, out.String())
	}
	var env struct {
		OK   bool           `json:"ok"`
		Data SoakTestResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.Passed {
		t.Fatalf("expected soak verdict fail for PID restart + PSS growth: %+v", env.Data.FailureReasons)
	}
	if env.Data.PIDStable || env.Data.StartPSSKB != 100000 || env.Data.EndPSSKB != 140000 {
		t.Fatalf("unexpected stability/memory summary: %+v", env.Data)
	}
	joined := strings.Join(env.Data.FailureReasons, "\n")
	if !strings.Contains(joined, "PID restarted") || !strings.Contains(joined, "PSS growth") {
		t.Fatalf("expected PID restart and PSS growth reasons, got: %v", env.Data.FailureReasons)
	}
	if env.Data.AvgFPS != 60 {
		t.Fatalf("expected avg fps 60 from fixture counters, got %.1f", env.Data.AvgFPS)
	}
}
