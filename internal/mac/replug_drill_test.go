package mac

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

var drillFixedNow = time.Date(2026, 12, 5, 3, 0, 0, 0, time.UTC)

func drillTestHooks() Hooks {
	return Hooks{
		GOOS:  "darwin",
		Now:   func() time.Time { return drillFixedNow },
		Sleep: func(context.Context, time.Duration) error { return nil },
	}
}

type replugEnvelope struct {
	OK    bool `json:"ok"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
	Data ReplugDrillReport `json:"data"`
}

func executeReplugCLI(t *testing.T, runner *cli.FakeRunner, hooks Hooks, args ...string) (int, replugEnvelope, string) {
	t.Helper()
	app, out, errOut := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(root, app, hooks)
	root.SetArgs(append([]string{"mac", "replug-drill", "--json"}, args...))
	code := cli.Execute(root, app)
	var env replugEnvelope
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("expected JSON Envelope on stdout (code=%d): %v\nstdout=%s\nstderr=%s", code, err, out.String(), errOut.String())
	}
	return code, env, errOut.String()
}

func readJSONLEvents(t *testing.T, path string) []ReplugEvent {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read JSONL %s: %v", path, err)
	}
	var events []ReplugEvent
	for i, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var ev ReplugEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatalf("JSONL line %d invalid: %v\n%s", i+1, err, line)
		}
		events = append(events, ev)
	}
	return events
}

// --- 13-column Markdown golden ----------------------------------------------

func goldenRecordRow() ReplugRecordRow {
	return ReplugRecordRow{
		No:              1,
		DateTime:        "2026-12-05 03:00 UTC",
		Topology:        "B-USB-C",
		CablePort:       "Mac 后置雷雳 5 → 全功能 USB-C 数据线 → 官方坞 USB-C 输入；坞接 PD 供电",
		Trigger:         "例行演练",
		USBTree:         "见 PICO VID=0x2d40 PID=0x00c5 速率=10 Gb/s 接口[adb(255/66/1),csp(255/255/0),mtp(6/1/1)]",
		ADB:             "state=device usb=device [PB3110****:device/usb]",
		ConnectIdentify: "是；步骤 8 计时约 42s",
		Displays:        "3 块 PICO Streaming Display（3840x2160@90, 3840x2160@90, 3840x2160@90）；status=ok",
		Audio:           "audio-guard status=ok；PICO 音频设备线索=2",
		RecoveryAction:  "按 §3 九步标准序列完成拔插与授权，未换线",
		TotalElapsed:    "2m10s",
		Evidence:        "replug-drill.jsonl 本轮 step/snapshot 事件；connect-doctor-20261205-030000.json",
	}
}

func TestRenderRecordTableGolden(t *testing.T) {
	got := RenderRecordTable([]ReplugRecordRow{goldenRecordRow()})
	goldenPath := filepath.Join("testdata", "replug", "record_table_golden.md")
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(goldenPath, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote golden %s", goldenPath)
		return
	}
	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("golden file missing (%v); run with UPDATE_GOLDEN=1", err)
	}
	if got != string(want) {
		t.Fatalf("13-column table golden mismatch\n--- got ---\n%s\n--- want ---\n%s", got, string(want))
	}
	headerLine := strings.SplitN(got, "\n", 2)[0]
	if pipes := strings.Count(headerLine, "|"); pipes != 14 {
		t.Fatalf("header should have 13 columns (14 pipes), got %d pipes: %s", pipes, headerLine)
	}
	for _, h := range recordTableHeaders {
		if !strings.Contains(headerLine, h) {
			t.Errorf("header missing column %q", h)
		}
	}
	if len(recordTableHeaders) != 13 {
		t.Fatalf("recordTableHeaders has %d columns, want 13", len(recordTableHeaders))
	}
}

func TestRenderRecordRowLineHasThirteenCells(t *testing.T) {
	line := RenderRecordRowLine(goldenRecordRow())
	// A row wrapped as "| c1 | ... | c13 |" has 14 pipe characters.
	if pipes := strings.Count(line, "|"); pipes != 14 {
		t.Fatalf("row line has %d pipes (want 14 for 13 cells): %s", pipes, line)
	}
}

// --- non-TTY automatic drill: JSONL append + cumulative Markdown table -------

func TestReplugDrillAutoRoundsWritesJSONLAndMarkdown(t *testing.T) {
	dir := t.TempDir()
	runner := newDoctorFixtureRunner(healthyDoctorFixtureConfig(t))
	code, env, errOut := executeReplugCLI(t, runner, drillTestHooks(),
		"--topology", "dock-usbc", "--rounds", "2", "--out", dir)
	if code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; error=%+v stderr=%s", code, env.Error, errOut)
	}
	r := env.Data
	if r.Tool != replugDrillTool || r.TTY {
		t.Fatalf("report should be non-TTY drill: tool=%s tty=%v", r.Tool, r.TTY)
	}
	if r.Topology.ID != "dock-usbc" || r.Rounds != 2 {
		t.Fatalf("unexpected topology/rounds: topo=%+v rounds=%d", r.Topology, r.Rounds)
	}
	if len(r.Rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(r.Rows))
	}
	if r.Rows[0].No != 1 || r.Rows[1].No != 2 {
		t.Fatalf("row numbering = %d,%d want 1,2", r.Rows[0].No, r.Rows[1].No)
	}
	for i, row := range r.Rows {
		if !strings.Contains(row.USBTree, "0x2d40") || !strings.Contains(row.USBTree, "0x00c5") {
			t.Errorf("row %d USB cell missing VID/PID: %q", i+1, row.USBTree)
		}
		if !strings.Contains(row.ADB, "device") || !strings.Contains(row.ADB, "usb") {
			t.Errorf("row %d ADB cell wrong: %q", i+1, row.ADB)
		}
		if !strings.Contains(row.Displays, "3 块 PICO Streaming Display") {
			t.Errorf("row %d display cell wrong: %q", i+1, row.Displays)
		}
		if !strings.Contains(row.Audio, "audio-guard status=ok") {
			t.Errorf("row %d audio cell wrong: %q", i+1, row.Audio)
		}
		if !strings.Contains(row.ConnectIdentify, "是") {
			t.Errorf("row %d connect identify should be positive: %q", i+1, row.ConnectIdentify)
		}
		if row.Topology != "B-USB-C" {
			t.Errorf("row %d topology label=%q want B-USB-C", i+1, row.Topology)
		}
	}

	jsonlPath := filepath.Join(dir, "replug-drill.jsonl")
	events := readJSONLEvents(t, jsonlPath)
	counts := map[string]int{}
	snapshotSteps := 0
	checkpoints := map[string]bool{}
	var acceptance *DrillSnapshots
	for _, ev := range events {
		counts[ev.Type]++
		if ev.Type == "step" && ev.Snapshots != nil {
			snapshotSteps++
			checkpoints[ev.Snapshots.Checkpoint] = true
			if ev.Snapshots.Checkpoint == "acceptance" {
				acceptance = ev.Snapshots
			}
		}
	}
	if counts["run_start"] != 1 || counts["run_end"] != 1 || counts["step"] != 18 || counts["row"] != 2 {
		t.Fatalf("JSONL event counts=%v want run_start=1 run_end=1 step=18 row=2 (total %d)", counts, len(events))
	}
	if snapshotSteps != 8 {
		t.Fatalf("snapshot-bearing steps=%d want 8 (4 checkpoints x 2 rounds)", snapshotSteps)
	}
	for _, cp := range []string{"baseline", "after_unplug", "after_replug", "acceptance"} {
		if !checkpoints[cp] {
			t.Errorf("missing checkpoint snapshot %q", cp)
		}
	}
	if acceptance == nil || acceptance.USB == nil || !acceptance.USB.PICOFound {
		t.Fatalf("acceptance snapshot should find PICO USB: %+v", acceptance)
	}
	if acceptance.ADB == nil || acceptance.ADB.State != "device" {
		t.Fatalf("acceptance ADB state wrong: %+v", acceptance.ADB)
	}
	if acceptance.Display == nil || acceptance.Display.Display == nil || acceptance.Display.Display.PICOCount != 3 {
		t.Fatalf("acceptance display snapshot wrong: %+v", acceptance.Display)
	}
	if r.Summary.JSONLEvents != len(events) || r.Summary.RowsWritten != 2 {
		t.Fatalf("summary=%+v jsonl lines=%d", r.Summary, len(events))
	}

	mdPath := filepath.Join(dir, "replug-drill-records.md")
	mdRaw, err := os.ReadFile(mdPath)
	if err != nil {
		t.Fatalf("read markdown table: %v", err)
	}
	md := string(mdRaw)
	if !strings.Contains(md, "13 列") || !strings.Contains(md, recordTableHeaders[0]) {
		t.Fatalf("markdown missing title/header: %s", md[:min(200, len(md))])
	}
	if n := countMarkdownDataRows(mdPath); n != 2 {
		t.Fatalf("markdown data rows=%d want 2", n)
	}
	if !strings.Contains(md, "B-USB-C") || !strings.Contains(md, "0x2d40") {
		t.Fatalf("markdown table missing topology/USB evidence")
	}
	// Privacy discipline: generated records must not carry home paths or the
	// machine's real serials; fixtures use PB3110**** and RFC5737 addresses.
	if strings.Contains(md, "/Users/") || strings.Contains(string(mdRaw), "D9KWFXKK7W") {
		t.Fatalf("markdown record leaks local path/real serial")
	}

	// Read-only safety: the drill guides the human through mutating steps but
	// must never execute adb kill-server/pkill itself.
	for _, c := range runner.Calls() {
		cl := c.CommandLine()
		for _, forbidden := range []string{"kill-server", "start-server", "pkill", "--confirm"} {
			if strings.Contains(cl, forbidden) {
				t.Errorf("drill executed mutating command %q", cl)
			}
		}
	}
}

func TestReplugDrillAppendAcrossRunsNumbersRowsCumulatively(t *testing.T) {
	dir := t.TempDir()
	runOnce := func() replugEnvelope {
		runner := newDoctorFixtureRunner(healthyDoctorFixtureConfig(t))
		code, env, errOut := executeReplugCLI(t, runner, drillTestHooks(),
			"--topology", "A-direct", "--rounds", "1", "--out", dir)
		if code != cli.ExitOK {
			t.Fatalf("drill run failed code=%d err=%+v stderr=%s", code, env.Error, errOut)
		}
		return env
	}
	first := runOnce()
	if first.Data.Rows[0].No != 1 {
		t.Fatalf("first run row No=%d want 1", first.Data.Rows[0].No)
	}
	second := runOnce()
	if second.Data.Rows[0].No != 2 {
		t.Fatalf("second run row No=%d want 2 (cumulative numbering)", second.Data.Rows[0].No)
	}
	mdPath := filepath.Join(dir, "replug-drill-records.md")
	if n := countMarkdownDataRows(mdPath); n != 2 {
		t.Fatalf("cumulative markdown rows=%d want 2", n)
	}
	md, _ := os.ReadFile(mdPath)
	if !strings.Contains(string(md), "| 1 |") || !strings.Contains(string(md), "| 2 |") {
		t.Fatalf("markdown missing numbered rows 1/2:\n%s", md)
	}
	events := readJSONLEvents(t, filepath.Join(dir, "replug-drill.jsonl"))
	starts := 0
	for _, ev := range events {
		if ev.Type == "run_start" {
			starts++
		}
	}
	if starts != 2 {
		t.Fatalf("JSONL run_start events=%d want 2 (append mode)", starts)
	}
	if len(events) != 24 { // 12 events per single-round run
		t.Fatalf("JSONL total events=%d want 24", len(events))
	}
}

func TestReplugDrillValidationExit2(t *testing.T) {
	runner := newDoctorFixtureRunner(healthyDoctorFixtureConfig(t))
	code, env, _ := executeReplugCLI(t, runner, drillTestHooks(), "--topology", "bogus")
	if code != cli.ExitValidation {
		t.Fatalf("bad topology exit=%d want 2", code)
	}
	if env.Error == nil || env.Error.Code != "INVALID_TOPOLOGY" {
		t.Fatalf("expected INVALID_TOPOLOGY error, got %+v", env.Error)
	}

	runner2 := newDoctorFixtureRunner(healthyDoctorFixtureConfig(t))
	code2, env2, _ := executeReplugCLI(t, runner2, drillTestHooks(), "--topology", "A-direct", "--rounds", "0")
	if code2 != cli.ExitValidation {
		t.Fatalf("rounds=0 exit=%d want 2", code2)
	}
	if env2.Error == nil || env2.Error.Code != "INVALID_ROUNDS" {
		t.Fatalf("expected INVALID_ROUNDS error, got %+v", env2.Error)
	}

	runner3 := newDoctorFixtureRunner(healthyDoctorFixtureConfig(t))
	code3, env3, _ := executeReplugCLI(t, runner3, drillTestHooks())
	if code3 != cli.ExitValidation {
		t.Fatalf("missing topology exit=%d want 2", code3)
	}
	if env3.Error == nil || env3.Error.Code != "INVALID_TOPOLOGY" {
		t.Fatalf("expected INVALID_TOPOLOGY for missing flag, got %+v", env3.Error)
	}
}

// --- TTY interactive path ----------------------------------------------------

func TestReplugDrillTTYInteractiveGuidedTiming(t *testing.T) {
	runner := newDoctorFixtureRunner(healthyDoctorFixtureConfig(t))
	app, out, _ := newTestApp(runner)
	app.IsStdinTTY = func() bool { return true }
	// 13 prompts per round (2 pre-questions + 9 steps + action + evidence);
	// supply plenty of empty lines (Enter = defaults / step completed).
	app.In = strings.NewReader(strings.Repeat("\n", 64))

	hooks := Hooks{
		GOOS: "darwin",
		Now:  func() time.Time { return drillFixedNow },
	}
	topo := replugTopologies["A-direct"]
	report, err := runReplugDrill(context.Background(), app, hooks, topo, 1, "")
	if err != nil {
		t.Fatalf("runReplugDrill TTY: %v", err)
	}
	if !report.TTY {
		t.Fatal("report.TTY should be true")
	}
	stepEvents := 0
	for _, ev := range report.Events {
		if ev.Type == "step" {
			stepEvents++
			if ev.Auto {
				t.Errorf("TTY step %d should be Auto=false", ev.Step)
			}
			if ev.ElapsedMS < 0 {
				t.Errorf("step %d negative elapsed", ev.Step)
			}
		}
	}
	if stepEvents != 9 {
		t.Fatalf("TTY step events=%d want 9", stepEvents)
	}
	if len(report.Rows) != 1 || !report.Rows[0].ConnectIdentified {
		t.Fatalf("TTY row should record connect identified: %+v", report.Rows)
	}
	if !strings.Contains(report.Rows[0].ConnectIdentify, "是；步骤 8 计时") {
		t.Fatalf("TTY connect cell=%q", report.Rows[0].ConnectIdentify)
	}
	promptText := out.String()
	for _, want := range []string{"演练第 1 轮", "步骤 1/9", "步骤 9/9", "完成本步后按回车继续", "快照 acceptance"} {
		if !strings.Contains(promptText, want) {
			t.Errorf("TTY output missing %q", want)
		}
	}
}

// --- row construction from snapshots ----------------------------------------

func TestBuildRecordRowFromSnapshots(t *testing.T) {
	snaps := &DrillSnapshots{
		Checkpoint: "acceptance",
		USB: &DrillUSBSnapshot{
			Available: true, PICOFound: true,
			Summary: "见 PICO VID=0x2d40 PID=0x00c5 速率=10 Gb/s 接口[adb(255/66/1)]",
		},
		ADB: &DrillADBSnapshot{
			Available: true, State: "device", USBState: "device",
			Devices: []adb.Device{{Serial: "PB3110****", State: "device", Transport: "usb"}},
		},
		Display: &AggregateSnapshot{Ran: true, OK: true, Display: &DisplayAgg{Status: "ok", PICOCount: 3}},
		Audio:   &AggregateSnapshot{Ran: true, OK: true, Audio: &AudioAgg{Status: "ok", Summary: "audio-guard status=ok"}},
	}
	row := buildRecordRow(replugTopologies["dock-hdmi"], 1, drillFixedNow, snaps, ReplugRowInput{
		CablePort: "HDMI + C 数据线", Trigger: "故障恢复", RecoveryAction: "等待重建",
		Evidence: "ev", ConnectIdentified: true, ConnectElapsedMS: 42000, TotalElapsedMS: 130000, Auto: false,
	})
	if row.Topology != "B-HDMI" {
		t.Fatalf("topology label=%q", row.Topology)
	}
	if !strings.Contains(row.USBTree, "0x2d40") || !strings.Contains(row.ADB, "device") {
		t.Fatalf("snapshot cells not filled: usb=%q adb=%q", row.USBTree, row.ADB)
	}
	if !strings.Contains(row.Displays, "3 块") || !strings.Contains(row.Audio, "ok") {
		t.Fatalf("display/audio cells: %q / %q", row.Displays, row.Audio)
	}
	if !strings.Contains(row.ConnectIdentify, "42s") || row.TotalElapsed != "2m10s" {
		t.Fatalf("timing cells: connect=%q total=%q", row.ConnectIdentify, row.TotalElapsed)
	}
	if drillConnectIdentified(nil) {
		t.Fatal("nil snapshots must not identify")
	}
	if !drillConnectIdentified(snaps) {
		t.Fatal("acceptance snapshots should identify Connect")
	}
}
