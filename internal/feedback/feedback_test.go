package feedback

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newFeedbackTestApp(runner *cli.FakeRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.3.0",
	}
	return app, &stdout, &stderr
}

func runFeedback(t *testing.T, runner *cli.FakeRunner, argv ...string) (int, string) {
	t.Helper()
	app, out, _ := newFeedbackTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterFeedbackCommands(root, app)
	root.SetArgs(argv)
	code := cli.Execute(root, app)
	return code, out.String()
}

func sampleReport() Report {
	return Report{
		ID:          "FB-20261204T120000Z",
		Category:    "multiwindow",
		Title:       "Third spatial window hits allocation limit",
		Summary:     "Adding a third PICO Connect window fails after reconnect.",
		Steps:       "1. Connect headset\n2. Add two windows\n3. Add third window",
		Expected:    "Three windows stay open at 3840x2160@90",
		Actual:      "Third window is rejected and the layout collapses",
		DeviceModel: "B3110",
		OSVersion:   "PICO OS 6",
		AppVersion:  "spacepro 0.3.0",
		Language:    "both",
		CreatedAt:   "2026-12-04T12:00:00Z",
	}
}

func TestRenderMarkdownBilingual(t *testing.T) {
	md := RenderMarkdown(sampleReport())
	for _, want := range []string{
		"# Space Pro Feedback Report",
		"PICO Space Pro 反馈报告",
		"Summary / 问题概述",
		"Reproduction Steps / 复现步骤",
		"Expected Result / 预期结果",
		"Actual Result / 实际结果",
		"Third spatial window hits allocation limit",
		"multiwindow",
		"Privacy / 隐私",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("markdown missing %q:\n%s", want, md)
		}
	}
	// Empty optional sections render the bilingual placeholder.
	empty := RenderMarkdown(Report{ID: "FB-X", Category: "other", Title: "t", Summary: "s"})
	if !strings.Contains(empty, "(not provided / 未提供)") {
		t.Fatalf("expected bilingual placeholder for empty sections:\n%s", empty)
	}
}

func TestReportValidationAndNormalize(t *testing.T) {
	r := sampleReport()
	if err := r.Validate(); err != nil {
		t.Fatalf("sample report should validate: %v", err)
	}
	bad := r
	bad.Title = ""
	if err := bad.Validate(); err == nil {
		t.Fatal("missing title must fail")
	}
	bad = r
	bad.Summary = ""
	if err := bad.Validate(); err == nil {
		t.Fatal("missing summary must fail")
	}
	bad = r
	bad.Category = "nope"
	if err := bad.Validate(); err == nil {
		t.Fatal("bad category must fail")
	}
	bad = r
	bad.Language = "fr"
	if err := bad.Validate(); err == nil {
		t.Fatal("bad language must fail")
	}

	n := Report{Title: "t", Summary: "s"}
	n.Normalize(time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC))
	if n.ID != "FB-20261204T120000Z" || n.Category != "other" || n.Language != "both" || n.CreatedAt == "" {
		t.Fatalf("normalize defaults wrong: %+v", n)
	}
}

func TestSubmitArgsMapping(t *testing.T) {
	r := sampleReport()
	args := SubmitArgs(r)
	wantPrefix := []string{"app-function", "execute", "--function", "pico_feedback.submit", "--format", "json", "--params"}
	if len(args) != len(wantPrefix)+1 {
		t.Fatalf("unexpected submit args: %v", args)
	}
	for i, w := range wantPrefix {
		if args[i] != w {
			t.Fatalf("arg %d = %q, want %q (full: %v)", i, args[i], w, args)
		}
	}
	var params map[string]any
	if err := json.Unmarshal([]byte(args[len(args)-1]), &params); err != nil {
		t.Fatal(err)
	}
	if params["report_id"] != r.ID || params["category"] != "multiwindow" || params["title"] != r.Title {
		t.Fatalf("submit params wrong: %+v", params)
	}
	if !strings.Contains(params["content"].(string), "复现步骤") {
		t.Fatal("submit content should carry the bilingual template")
	}
}

func TestFeedbackReportCommandPreviewAndRedaction(t *testing.T) {
	runner := cli.NewFakeRunner()
	dir := t.TempDir()
	outPath := filepath.Join(dir, "nested", "feedback.md")
	serial := "PB" + "3110" + "FBSECRET01"
	lanIP := "192." + "168.10.20"

	code, out := runFeedback(t, runner,
		"feedback", "report",
		"--category", "multiwindow",
		"--title", "Third window limit",
		"--summary", "Device serial "+serial+" on "+lanIP+" shows the issue",
		"--steps", "repro steps",
		"--out", outPath, "--json")
	if code != cli.ExitOK {
		t.Fatalf("report exit=%d out=%s", code, out)
	}
	var env struct {
		OK   bool         `json:"ok"`
		Data ReportResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || env.Data.ReportPath != outPath || len(env.Data.SubmitCommand) == 0 {
		t.Fatalf("unexpected report envelope: %+v", env.Data)
	}
	if len(runner.Calls()) != 0 {
		t.Fatalf("report command must not invoke subprocesses: %+v", runner.Calls())
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, "反馈报告") || !strings.Contains(text, "Third window limit") {
		t.Fatalf("preview file missing bilingual content: %s", text)
	}
	if strings.Contains(text, serial) || strings.Contains(text, lanIP) {
		t.Fatalf("preview file leaked raw identifiers:\n%s", text)
	}
	if !strings.Contains(text, "REDACTED_SERIAL") || !strings.Contains(text, "REDACTED_LAN_IP") {
		t.Fatalf("preview file should contain redaction markers:\n%s", text)
	}
}

func TestFeedbackSubmitGateAndSend(t *testing.T) {
	dir := t.TempDir()
	preview := filepath.Join(dir, "fb.md")

	// Non-TTY without --yes: exit 4, preview still written, no send.
	runner := cli.NewFakeRunner()
	code, out := runFeedback(t, runner,
		"feedback", "submit",
		"--title", "Third window limit", "--summary", "summary text",
		"--out", preview, "--json")
	if code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected ExitAuthOrConfirm (4), got %d: %s", code, out)
	}
	if _, err := os.Stat(preview); err != nil {
		t.Fatalf("preview should be written before the gate: %v", err)
	}
	for _, call := range runner.Calls() {
		if call.Name == "pico-cli" {
			t.Fatalf("submit must not run before approval: %+v", runner.Calls())
		}
	}
	if !strings.Contains(out, "CONFIRMATION_REQUIRED") {
		t.Fatalf("expected confirmation envelope: %s", out)
	}

	// Approved with --yes and a faked pico-cli submit -> sent.
	runner2 := cli.NewFakeRunner()
	runner2.StubContains("pico-cli app-function execute", cli.CmdResult{
		Stdout: `{"status":"submitted","ticket":"FB-TICKET-FIXTURE"}`,
	}, nil)
	code2, out2 := runFeedback(t, runner2,
		"feedback", "submit",
		"--category", "display",
		"--title", "Refresh rate mismatch",
		"--summary", "90Hz mode reports 72",
		"--out", preview, "--yes", "--json")
	if code2 != cli.ExitOK {
		t.Fatalf("approved submit exit=%d out=%s", code2, out2)
	}
	var env struct {
		OK   bool         `json:"ok"`
		Data SubmitResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out2), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || !env.Data.Sent || env.Data.Data == nil {
		t.Fatalf("unexpected submit envelope: %+v", env.Data)
	}
	calls := runner2.Calls()
	foundSubmit := false
	for _, c := range calls {
		if c.Name == "pico-cli" && strings.Contains(strings.Join(c.Args, " "), "pico_feedback.submit") {
			foundSubmit = true
		}
	}
	if !foundSubmit {
		t.Fatalf("expected pico_feedback.submit call, got %+v", calls)
	}

	// Approved but pico-cli missing -> ExitOffline (3).
	missing := cli.NewFakeRunner()
	missing.Binaries = map[string]string{}
	code3, out3 := runFeedback(t, missing,
		"feedback", "submit",
		"--title", "t", "--summary", "s",
		"--out", filepath.Join(dir, "fb2.md"), "--yes", "--json")
	if code3 != cli.ExitOffline || !strings.Contains(out3, "PICO_CLI_NOT_FOUND") {
		t.Fatalf("expected ExitOffline PICO_CLI_NOT_FOUND, code=%d out=%s", code3, out3)
	}
}

func TestFeedbackCommandTreeAnnotations(t *testing.T) {
	app, _, _ := newFeedbackTestApp(cli.NewFakeRunner())
	root := cli.NewRootCommand(app)
	RegisterFeedbackCommands(root, app)
	reportCmd, _, err := root.Find([]string{"feedback", "report"})
	if err != nil || reportCmd == nil {
		t.Fatalf("report command missing: %v", err)
	}
	submitCmd, _, err := root.Find([]string{"feedback", "submit"})
	if err != nil || submitCmd == nil {
		t.Fatalf("submit command missing: %v", err)
	}
	if cli.IsMutating(reportCmd) {
		t.Fatal("feedback report must be read-only annotated")
	}
	if !cli.IsMutating(submitCmd) || !cli.RequiresConfirm(submitCmd) {
		t.Fatal("feedback submit must be mutating and require confirm")
	}
}
