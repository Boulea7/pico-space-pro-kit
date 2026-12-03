package repo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/repoaudit"
	"github.com/Boulea7/pico-space-pro-kit/internal/schema"
)

func newRepoTestApp(t *testing.T, in io.Reader, runner *cli.FakeRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if runner == nil {
		runner = cli.NewFakeRunner()
	}
	app := &cli.App{
		Runner:      runner,
		In:          in,
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.3.0-test",
	}
	return app, &stdout, &stderr
}

func executeRepo(t *testing.T, app *cli.App, args ...string) int {
	t.Helper()
	root := cli.NewRootCommand(app)
	RegisterRepoCommands(root, app)
	root.SetArgs(args)
	return cli.Execute(root, app)
}

type repoEnvelope struct {
	OK      bool             `json:"ok"`
	Command string           `json:"command"`
	Data    json.RawMessage  `json:"data"`
	Error   *cli.ErrorDetail `json:"error"`
}

func decodeEnvelope(t *testing.T, stdout *bytes.Buffer) repoEnvelope {
	t.Helper()
	var env repoEnvelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("stdout is not a single JSON envelope: %v\nstdout=%s", err, stdout.String())
	}
	return env
}

// Fictional secret fragments shared by CLI tests (never literal in source).
func qaSerial() string { return "PB" + "3110" + "QATEST001" }
func qaLANIP() string  { return "192." + "168.42.77" }
func qaToken() string  { return "gh" + "p_QaFakeTokenValue123456" }
func qaEmail() string  { return "qa-fake@" + "example.invalid" }
func qaNoreplyEmail() string {
	return "123456+qafake@users.noreply" + ".github.com"
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRepoAuditCleanAndFindings(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "clean.txt"), "just a normal note\nversion 1.24\n")

	// Clean tree -> exit 0, OK envelope with empty hits.
	app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
	if code := executeRepo(t, app, "repo", "audit", dir, "--json"); code != cli.ExitOK {
		t.Fatalf("clean audit expected exit 0, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if !env.OK || env.Error != nil {
		t.Fatalf("expected OK envelope, got %+v", env)
	}
	var report repoaudit.Report
	if err := json.Unmarshal(env.Data, &report); err != nil {
		t.Fatal(err)
	}
	if report.Summary.Total != 0 || report.ScannedFiles != 1 {
		t.Fatalf("unexpected clean report: %+v", report)
	}

	// Add a fictional leak -> exit 1 with REPO_AUDIT_FINDINGS and redacted data.
	writeFile(t, filepath.Join(dir, "leak.txt"),
		"device="+qaSerial()+"\nlan="+qaLANIP()+"\ntok="+qaToken()+"\n")
	app2, stdout2, _ := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
	code := executeRepo(t, app2, "repo", "audit", dir, "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("findings expected exit 1, got %d: %s", code, stdout2.String())
	}
	env2 := decodeEnvelope(t, stdout2)
	if env2.OK || env2.Error == nil || env2.Error.Code != "REPO_AUDIT_FINDINGS" {
		t.Fatalf("unexpected failure envelope: %+v", env2)
	}
	var report2 repoaudit.Report
	if err := json.Unmarshal(env2.Data, &report2); err != nil {
		t.Fatal(err)
	}
	if report2.Summary.Total != 3 {
		t.Fatalf("expected 3 findings, got %d: %+v", report2.Summary.Total, report2.Hits)
	}
	ruleIDs := map[string]bool{}
	for _, h := range report2.Hits {
		ruleIDs[h.RuleID] = true
		if strings.Contains(h.RedactedSnippet, qaSerial()) || strings.Contains(h.RedactedSnippet, qaToken()) {
			t.Fatalf("snippet leaked raw secret: %+v", h)
		}
		if h.File != "leak.txt" || h.Line < 1 {
			t.Fatalf("bad location: %+v", h)
		}
	}
	for _, want := range []string{"pico_serial", "rfc1918_ip", "token_prefix"} {
		if !ruleIDs[want] {
			t.Fatalf("expected rule %s in %v", want, ruleIDs)
		}
	}

	// Human mode renders the table on stdout (no envelope) and the ERROR line on stderr.
	app3, stdout3, stderr3 := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
	if code := executeRepo(t, app3, "repo", "audit", dir); code != cli.ExitRuntime {
		t.Fatalf("human findings expected exit 1, got %d", code)
	}
	out := stdout3.String()
	if !strings.Contains(out, "Repo Zero-Leak Audit") || !strings.Contains(out, "pico_serial") ||
		!strings.Contains(out, "leak.txt:1") {
		t.Fatalf("human report missing table/locations:\n%s", out)
	}
	if strings.Contains(out, qaSerial()) {
		t.Fatalf("human report echoed raw serial:\n%s", out)
	}
	if !strings.Contains(stderr3.String(), "REPO_AUDIT_FINDINGS") {
		t.Fatalf("human stderr should carry the error code: %s", stderr3.String())
	}
}

func TestRepoAuditAllowlistSuppresses(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "fixture.txt"), "serial="+qaSerial()+"\n")
	allow := filepath.Join(dir, "allow.txt")
	writeFile(t, allow, "fixture.txt\n")

	app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
	code := executeRepo(t, app, "repo", "audit", dir, "--allowlist", allow, "--json")
	if code != cli.ExitOK {
		t.Fatalf("allowlisted audit expected exit 0, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	var report repoaudit.Report
	_ = json.Unmarshal(env.Data, &report)
	if report.Summary.Total != 0 {
		t.Fatalf("allowlist should suppress fixture hit: %+v", report.Hits)
	}

	// Missing allowlist file -> ExitValidation (2).
	app2, stdout2, _ := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
	code = executeRepo(t, app2, "repo", "audit", dir, "--allowlist", filepath.Join(dir, "missing.txt"), "--json")
	if code != cli.ExitValidation {
		t.Fatalf("missing allowlist expected exit 2, got %d: %s", code, stdout2.String())
	}
	env2 := decodeEnvelope(t, stdout2)
	if env2.Error == nil || env2.Error.Code != "ALLOWLIST_READ_FAILED" {
		t.Fatalf("expected ALLOWLIST_READ_FAILED, got %+v", env2.Error)
	}
}

func TestRepoAuditInvalidPath(t *testing.T) {
	app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
	code := executeRepo(t, app, "repo", "audit", filepath.Join(t.TempDir(), "does-not-exist"), "--json")
	if code != cli.ExitValidation {
		t.Fatalf("invalid path expected exit 2, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "AUDIT_PATH_INVALID" {
		t.Fatalf("expected AUDIT_PATH_INVALID, got %+v", env.Error)
	}
}

// stagedGitRunner builds a FakeRunner for `repo audit --staged`: the Run
// handler answers the read-only index listing probes, while the
// AttachedHandler streams staged blob contents (the audit fetches blobs through
// the streaming cli.InteractiveRunner path). listNUL/unmergedNUL are raw
// NUL-delimited git `-z` output; blobs maps raw toplevel-relative paths to
// blob contents; showErr forces a `git show` failure for a path.
func stagedGitRunner(t *testing.T, repoRoot, listNUL, unmergedNUL string, blobs map[string]string, showErr map[string]error) *cli.FakeRunner {
	t.Helper()
	runner := cli.NewFakeRunner()
	runner.Binaries["git"] = "/usr/bin/git"
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		if name != "git" {
			return cli.CmdResult{ExitCode: 1, Stderr: "unexpected binary " + name}, fmt.Errorf("unexpected %s", name)
		}
		full := strings.Join(args, " ")
		switch {
		case strings.HasPrefix(full, "-C . rev-parse --show-toplevel"):
			return cli.CmdResult{Stdout: repoRoot + "\n"}, nil
		case strings.HasPrefix(full, "-C . rev-parse --show-prefix"):
			return cli.CmdResult{Stdout: ""}, nil
		case strings.Contains(full, "diff --cached --name-only") && strings.Contains(full, "--diff-filter=U"):
			return cli.CmdResult{Stdout: unmergedNUL}, nil
		case strings.Contains(full, "diff --cached --name-only"):
			return cli.CmdResult{Stdout: listNUL}, nil
		default:
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked git: " + full}, fmt.Errorf("unmocked git: %s", full)
		}
	}
	runner.AttachedHandler = func(_ context.Context, _ io.Reader, stdout, _ io.Writer, name string, args ...string) error {
		if name != "git" {
			return fmt.Errorf("unexpected binary %s", name)
		}
		for i, a := range args {
			if a == "show" && i+1 < len(args) {
				rel := strings.TrimPrefix(args[i+1], ":")
				if err := showErr[rel]; err != nil {
					return err
				}
				content, ok := blobs[rel]
				if !ok {
					return fmt.Errorf("unmocked git show for %q", rel)
				}
				_, err := io.WriteString(stdout, content)
				return err
			}
		}
		return fmt.Errorf("unmocked attached git invocation: %v", args)
	}
	return runner
}

func TestRepoAuditStagedIndexWithFakeRunner(t *testing.T) {
	repoRoot := t.TempDir()
	writeFile(t, filepath.Join(repoRoot, "README.md"), "qa repo\n")
	serial := qaSerial()
	runner := stagedGitRunner(t, repoRoot, "staged-secret.txt\x00", "",
		map[string]string{"staged-secret.txt": "staged line serial=" + serial + "\n"}, nil)

	app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), runner)
	code := executeRepo(t, app, "repo", "audit", "--staged", "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("staged findings expected exit 1, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	var report repoaudit.Report
	if err := json.Unmarshal(env.Data, &report); err != nil {
		t.Fatal(err)
	}
	if report.Scope != "staged" || report.Root != repoRoot {
		t.Fatalf("unexpected staged report root/scope: %+v", report)
	}
	if len(report.Hits) != 1 || report.Hits[0].File != "staged-secret.txt" ||
		report.Hits[0].Line != 1 || report.Hits[0].RuleID != "pico_serial" {
		t.Fatalf("unexpected staged hits: %+v", report.Hits)
	}
	for _, call := range runner.Calls() {
		if call.Name != "git" {
			t.Fatalf("staged audit must only invoke git, got %s %v", call.Name, call.Args)
		}
		line := call.CommandLine()
		if strings.Contains(line, "commit") || strings.Contains(line, "push") || strings.Contains(line, "add ") {
			t.Fatalf("audit must not mutate git state: %s", line)
		}
	}
	// rev-parse toplevel + show-prefix, ACMR diff, U diff (Run), and one streaming show (RunAttached).
	if len(runner.Calls()) != 5 {
		t.Fatalf("expected 5 read-only git calls, got %d: %+v", len(runner.Calls()), runner.Calls())
	}

	// git missing -> ExitOffline (3) with GIT_NOT_FOUND.
	app2, stdout2, _ := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
	code = executeRepo(t, app2, "repo", "audit", "--staged", "--json")
	if code != cli.ExitOffline {
		t.Fatalf("missing git expected exit 3, got %d: %s", code, stdout2.String())
	}
	env2 := decodeEnvelope(t, stdout2)
	if env2.Error == nil || env2.Error.Code != "GIT_NOT_FOUND" {
		t.Fatalf("expected GIT_NOT_FOUND, got %+v", env2.Error)
	}
}

// TestRepoAuditStagedSpecialPaths verifies the NUL/quotePath=false decoding:
// UTF-8 and quote-containing staged names reach `git show :<raw path>` and
// their secrets are hit instead of being skipped after a C-quoted show failure.
func TestRepoAuditStagedSpecialPathsDecodeAndHit(t *testing.T) {
	repoRoot := t.TempDir()
	listNUL := "café-only.txt\x00has\"quote.txt\x00"
	blobs := map[string]string{
		"café-only.txt":  "device=" + qaSerial() + "\n",
		"has\"quote.txt": "tok=" + qaToken() + "\n",
	}
	runner := stagedGitRunner(t, repoRoot, listNUL, "", blobs, nil)
	app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), runner)
	code := executeRepo(t, app, "repo", "audit", "--staged", "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("special-path staged findings expected exit 1, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	var report repoaudit.Report
	if err := json.Unmarshal(env.Data, &report); err != nil {
		t.Fatal(err)
	}
	hitFiles := map[string]map[string]bool{}
	for _, h := range report.Hits {
		if hitFiles[h.File] == nil {
			hitFiles[h.File] = map[string]bool{}
		}
		hitFiles[h.File][h.RuleID] = true
		if strings.Contains(h.RedactedSnippet, qaSerial()) || strings.Contains(h.RedactedSnippet, qaToken()) {
			t.Fatalf("snippet leaked raw secret: %+v", h)
		}
	}
	if !hitFiles["café-only.txt"]["pico_serial"] {
		t.Fatalf("UTF-8 filename staged secret must be hit, got %+v", report.Hits)
	}
	if !hitFiles["has\"quote.txt"]["token_prefix"] {
		t.Fatalf("quoted filename staged secret must be hit, got %+v", report.Hits)
	}

	var showLines []string
	for _, call := range runner.Calls() {
		line := call.CommandLine()
		if strings.Contains(line, " show :") {
			showLines = append(showLines, line)
		}
	}
	joined := strings.Join(showLines, "\n")
	if !strings.Contains(joined, "show :café-only.txt") || !strings.Contains(joined, `show :has"quote.txt`) {
		t.Fatalf("show must address raw NUL-decoded paths: %v", showLines)
	}
	if strings.Contains(joined, `\303`) || strings.Contains(joined, `\"`) {
		t.Fatalf("show path must not carry C-style quoting/escapes: %v", showLines)
	}
}

// TestRepoAuditStagedBlobReadFailureFailsGate ensures a `git show` failure
// (e.g. unreadable/missing stage entry) makes the gate exit non-zero with a
// typed error instead of incrementing SkippedFiles and passing.
func TestRepoAuditStagedBlobReadFailureFailsGate(t *testing.T) {
	repoRoot := t.TempDir()
	runner := stagedGitRunner(t, repoRoot, "staged-secret.txt\x00", "",
		map[string]string{},
		map[string]error{"staged-secret.txt": fmt.Errorf("fatal: path 'staged-secret.txt' is in the index, but not at stage 0")})
	app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), runner)
	code := executeRepo(t, app, "repo", "audit", "--staged", "--json")
	if code == cli.ExitOK {
		t.Fatalf("unreadable staged blob must fail the gate (exit 0), stdout=%s", stdout.String())
	}
	if code != cli.ExitRuntime {
		t.Fatalf("expected exit %d for unreadable blob, got %d", cli.ExitRuntime, code)
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "REPO_AUDIT_STAGED_BLOB_UNREADABLE" {
		t.Fatalf("expected REPO_AUDIT_STAGED_BLOB_UNREADABLE, got %+v", env.Error)
	}
}

// TestRepoAuditStagedUnmergedFailsGate covers conflicted index entries that the
// ACMR listing filter excludes: the explicit --diff-filter=U probe fails closed.
func TestRepoAuditStagedUnmergedFailsGate(t *testing.T) {
	repoRoot := t.TempDir()
	runner := stagedGitRunner(t, repoRoot, "", "conflict.txt\x00", map[string]string{}, nil)
	app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), runner)
	code := executeRepo(t, app, "repo", "audit", "--staged", "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("unmerged index expected exit 1, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "REPO_AUDIT_STAGED_UNMERGED" {
		t.Fatalf("expected REPO_AUDIT_STAGED_UNMERGED, got %+v", env.Error)
	}
}

// TestRepoAuditStagedBinaryBlobSkipped mirrors the worktree NUL sniff: a staged
// blob with a NUL leading byte and secret-shaped text is counted skipped and
// produces no rule hits (no email/phone false positives).
func TestRepoAuditStagedBinaryBlobSkipped(t *testing.T) {
	repoRoot := t.TempDir()
	binaryBlob := string([]byte{0x00, 0x01}) + "x=" + qaEmail() + " tel=" + ("1" + "39" + "00000000") + "\n"
	runner := stagedGitRunner(t, repoRoot, "blob.bin\x00", "",
		map[string]string{"blob.bin": binaryBlob}, nil)
	app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), runner)
	code := executeRepo(t, app, "repo", "audit", "--staged", "--json")
	if code != cli.ExitOK {
		t.Fatalf("binary staged blob should be skipped with exit 0, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	var report repoaudit.Report
	if err := json.Unmarshal(env.Data, &report); err != nil {
		t.Fatal(err)
	}
	if report.Summary.Total != 0 || len(report.Hits) != 0 {
		t.Fatalf("binary blob must not produce hits: %+v", report.Hits)
	}
	if report.SkippedFiles != 1 || report.ScannedFiles != 0 {
		t.Fatalf("binary blob should count as skipped only: scanned=%d skipped=%d", report.ScannedFiles, report.SkippedFiles)
	}
}

// TestRepoAuditStagedLargeBinaryBlobNoDeadlock streams a binary blob larger
// than the 512-byte sniff window through the pipe path; the early binary
// classification must close the pipe and return promptly instead of blocking
// the producer goroutine.
func TestRepoAuditStagedLargeBinaryBlobNoDeadlock(t *testing.T) {
	repoRoot := t.TempDir()
	largeBinary := append([]byte{0x00, 0x01}, bytes.Repeat([]byte("A"), 256*1024)...)
	largeBinary = append(largeBinary, []byte("x="+qaEmail()+" tel="+("1"+"39"+"00000000")+"\n")...)
	runner := stagedGitRunner(t, repoRoot, "big.bin\x00", "",
		map[string]string{"big.bin": string(largeBinary)}, nil)
	app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), runner)
	done := make(chan int, 1)
	go func() { done <- executeRepo(t, app, "repo", "audit", "--staged", "--json") }()
	select {
	case code := <-done:
		if code != cli.ExitOK {
			t.Fatalf("large binary should be skipped with exit 0, got %d: %s", code, stdout.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("staged audit deadlocked on a large binary blob")
	}
	env := decodeEnvelope(t, stdout)
	var report repoaudit.Report
	if err := json.Unmarshal(env.Data, &report); err != nil {
		t.Fatal(err)
	}
	if report.SkippedFiles != 1 || report.Summary.Total != 0 {
		t.Fatalf("large binary must be skipped with no hits: %+v", report)
	}
}

// TestRepoAuditStagedPathScopePathspec verifies the optional [path] is turned
// into a toplevel-relative pathspec for the staged listing while show labels
// stay toplevel-relative.
func TestRepoAuditStagedPathScopePathspec(t *testing.T) {
	repoRoot := t.TempDir()
	srcDir := filepath.Join(repoRoot, "src")
	writeFile(t, filepath.Join(srcDir, "leak.txt"), "clean\n")
	runner := cli.NewFakeRunner()
	runner.Binaries["git"] = "/usr/bin/git"
	var diffArgs []string
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		if name != "git" {
			return cli.CmdResult{ExitCode: 1}, fmt.Errorf("unexpected %s", name)
		}
		full := strings.Join(args, " ")
		switch {
		case strings.HasPrefix(full, "-C "+srcDir+" rev-parse --show-toplevel"):
			return cli.CmdResult{Stdout: repoRoot + "\n"}, nil
		case strings.HasPrefix(full, "-C "+srcDir+" rev-parse --show-prefix"):
			return cli.CmdResult{Stdout: "src/\n"}, nil
		case strings.Contains(full, "--diff-filter=U"):
			return cli.CmdResult{Stdout: ""}, nil
		case strings.Contains(full, "diff --cached --name-only"):
			diffArgs = append([]string(nil), args...)
			return cli.CmdResult{Stdout: "src/leak.txt\x00"}, nil
		default:
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked git: " + full}, fmt.Errorf("unmocked git: %s", full)
		}
	}
	runner.AttachedHandler = func(_ context.Context, _ io.Reader, stdout, _ io.Writer, _ string, _ ...string) error {
		_, err := io.WriteString(stdout, "clean content\n")
		return err
	}
	app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), runner)
	if code := executeRepo(t, app, "repo", "audit", srcDir, "--staged", "--json"); code != cli.ExitOK {
		t.Fatalf("scoped staged clean audit expected exit 0, got %d: %s", code, stdout.String())
	}
	if len(diffArgs) == 0 {
		t.Fatal("diff listing was never called")
	}
	if got := strings.Join(diffArgs, " "); !strings.HasSuffix(got, "-- src") {
		t.Fatalf("expected pathspec suffix `-- src`, got args %v", diffArgs)
	}
	sawShow := false
	for _, call := range runner.Calls() {
		if strings.Contains(call.CommandLine(), "show :src/leak.txt") {
			sawShow = true
		}
	}
	if !sawShow {
		t.Fatalf("expected streaming show for toplevel-relative src/leak.txt: %+v", runner.Calls())
	}
}

func TestRepoAuditPathIsRegularFileMessage(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "note.txt")
	writeFile(t, file, "just a note\n")
	app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
	code := executeRepo(t, app, "repo", "audit", file, "--json")
	if code != cli.ExitValidation {
		t.Fatalf("file path expected exit 2, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "AUDIT_PATH_INVALID" {
		t.Fatalf("expected AUDIT_PATH_INVALID, got %+v", env.Error)
	}
	if strings.Contains(env.Error.Message, "<nil>") || !strings.Contains(env.Error.Message, "not a directory") {
		t.Fatalf("file-path message must be clear and must not contain <nil>: %q", env.Error.Message)
	}
}

func TestAuditReportSnippetCellSanitization(t *testing.T) {
	raw := "\tfunc main() {\n\t\treturn 1\n\t}\n"
	clean := sanitizeTableCell(raw)
	if strings.ContainsAny(clean, "\t\n\r") {
		t.Fatalf("table cell must contain no control whitespace: %q", clean)
	}
	if strings.HasPrefix(clean, " ") {
		t.Fatalf("leading whitespace must be trimmed: %q", clean)
	}

	long := "é" + strings.Repeat("a", 200)
	cut := truncateRunes(long, 140)
	if !utf8.ValidString(cut) {
		t.Fatalf("truncation must keep valid UTF-8: %q", cut)
	}
	if r := []rune(cut); len(r) > 140 || !strings.HasSuffix(cut, "...") {
		t.Fatalf("expected <=140 runes ending with ..., got %d runes", len(r))
	}
	if got := truncateRunes("short", 140); got != "short" {
		t.Fatalf("short snippet must pass through unchanged: %q", got)
	}

	// End-to-end human table: a tab-indented snippet stays one cell and the
	// raw Report snippet is untouched.
	report := repoaudit.NewReport(t.TempDir(), "worktree", nil)
	report.AddFinding(repoaudit.Finding{
		File: "internal/repo/repo_test.go", Line: 68, RuleID: "email_address", Severity: "medium",
		RedactedSnippet: "\treturn \"mail=<REDACTED_EMAIL>\"\n",
	})
	report.Finalize()
	var buf bytes.Buffer
	renderAuditReport(&buf, false, report)
	out := buf.String()
	if strings.Contains(out, "\treturn") {
		t.Fatalf("rendered table must not contain raw tab-separated snippet columns:\n%s", out)
	}
	if !strings.Contains(out, "mail=<REDACTED_EMAIL>") {
		t.Fatalf("sanitized snippet content missing from table:\n%s", out)
	}
}

func TestRedactCommandStreamJSONTextAndFile(t *testing.T) {
	serial, lanIP, tok := qaSerial(), qaLANIP(), qaToken()

	// Default pipe mode: raw redacted text on stdout, no envelope.
	in := strings.NewReader("log line " + serial + " " + lanIP + " token=" + tok + "\n")
	app, stdout, _ := newRepoTestApp(t, in, cli.NewFakeRunner())
	if code := executeRepo(t, app, "redact"); code != cli.ExitOK {
		t.Fatalf("stream redact expected exit 0, got %d: %s", code, stdout.String())
	}
	out := stdout.String()
	for _, secret := range []string{serial, lanIP, tok} {
		if strings.Contains(out, secret) {
			t.Fatalf("stream redact leaked %q: %s", secret, out)
		}
	}
	for _, marker := range []string{"<REDACTED_SERIAL>", "<REDACTED_LAN_IP>", "<REDACTED_TOKEN>"} {
		if !strings.Contains(out, marker) {
			t.Fatalf("expected marker %s in %q", marker, out)
		}
	}
	if strings.HasPrefix(strings.TrimSpace(out), "{") {
		t.Fatalf("pipe mode must emit plain text, not JSON envelope: %s", out)
	}

	// --json wraps the redacted document in the Envelope.
	app2, stdout2, _ := newRepoTestApp(t, strings.NewReader("serial="+serial+"\n"), cli.NewFakeRunner())
	if code := executeRepo(t, app2, "redact", "--json"); code != cli.ExitOK {
		t.Fatalf("json redact expected exit 0, got %d: %s", code, stdout2.String())
	}
	env := decodeEnvelope(t, stdout2)
	var res RedactResult
	if err := json.Unmarshal(env.Data, &res); err != nil {
		t.Fatal(err)
	}
	if res.Source != "stdin" || strings.Contains(res.Output, serial) || !strings.Contains(res.Output, "<REDACTED_SERIAL>") {
		t.Fatalf("unexpected redact result: %+v", res)
	}

	// --text inline (MCP-friendly).
	app3, stdout3, _ := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
	if code := executeRepo(t, app3, "redact", "--text", "mail="+qaEmail(), "--json"); code != cli.ExitOK {
		t.Fatalf("--text redact expected exit 0, got %d: %s", code, stdout3.String())
	}
	env3 := decodeEnvelope(t, stdout3)
	var res3 RedactResult
	_ = json.Unmarshal(env3.Data, &res3)
	if strings.Contains(res3.Output, qaEmail()) || !strings.Contains(res3.Output, "<REDACTED_EMAIL>") {
		t.Fatalf("--text did not redact email: %+v", res3)
	}

	// FILE positional in stream mode.
	f := filepath.Join(t.TempDir(), "device.log")
	writeFile(t, f, "serial="+serial+"\n")
	app4, stdout4, _ := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
	if code := executeRepo(t, app4, "redact", f); code != cli.ExitOK {
		t.Fatalf("file redact expected exit 0, got %d: %s", code, stdout4.String())
	}
	if strings.Contains(stdout4.String(), serial) || !strings.Contains(stdout4.String(), "<REDACTED_SERIAL>") {
		t.Fatalf("file redact output wrong: %s", stdout4.String())
	}

	// Missing file -> ExitValidation (2).
	app5, stdout5, _ := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
	code := executeRepo(t, app5, "redact", filepath.Join(t.TempDir(), "nope.log"), "--json")
	if code != cli.ExitValidation {
		t.Fatalf("missing redact file expected exit 2, got %d: %s", code, stdout5.String())
	}
	env5 := decodeEnvelope(t, stdout5)
	if env5.Error == nil || env5.Error.Code != "REDACT_FILE_NOT_FOUND" {
		t.Fatalf("expected REDACT_FILE_NOT_FOUND, got %+v", env5.Error)
	}
}

// TestRedactTextHumanModePlainText covers `redact --text` without --json: the
// stdout must be the masked inline text (pipe-filter contract), not a bare
// pretty JSON struct and not an Envelope.
func TestRedactTextHumanModePlainText(t *testing.T) {
	app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
	code := executeRepo(t, app, "redact", "--text", "mail="+qaEmail())
	if code != cli.ExitOK {
		t.Fatalf("human --text expected exit 0, got %d: %s", code, stdout.String())
	}
	out := stdout.String()
	if strings.HasPrefix(strings.TrimLeft(out, " \t\r\n"), "{") {
		t.Fatalf("human --text must emit plain redacted text, not JSON: %s", out)
	}
	if strings.Contains(out, qaEmail()) || !strings.Contains(out, "<REDACTED_EMAIL>") {
		t.Fatalf("human --text did not redact correctly: %q", out)
	}
	if out != "mail=<REDACTED_EMAIL>\n" {
		t.Fatalf("expected exactly one redacted line plus newline, got %q", out)
	}

	// The same path must also work for an ENCRYPTED PKCS#8 PEM block in plain mode.
	encBegin := "-----" + "BEGIN ENCRYPTED " + "PRIVATE " + "KEY" + "-----"
	encEnd := "-----" + "END ENCRYPTED " + "PRIVATE " + "KEY" + "-----"
	pem := encBegin + "\nMIIEoQIBADANFAKEBODY\n" + encEnd + "\n"
	app2, stdout2, _ := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
	if code := executeRepo(t, app2, "redact", "--text", pem); code != cli.ExitOK {
		t.Fatalf("human --text PEM expected exit 0, got %d: %s", code, stdout2.String())
	}
	got := stdout2.String()
	if strings.Contains(got, "MIIEoQIBADANFAKEBODY") || strings.Contains(got, "BEGIN") || strings.Contains(got, "END ") {
		t.Fatalf("human --text leaked ENCRYPTED PEM block:\n%s", got)
	}
	if strings.Count(got, "<REDACTED_PRIVATE_KEY>") != 1 {
		t.Fatalf("PEM block must collapse to exactly one marker, got:\n%s", got)
	}
}

// TestRedactTextJSONPEMTruncatedAndEncrypted covers the MCP-facing --json path:
// ENCRYPTED blocks and truncated (END-less) blocks must be fully collapsed in
// data.output with exactly one marker and no body leakage.
func TestRedactTextJSONPEMTruncatedAndEncrypted(t *testing.T) {
	encBegin := "-----" + "BEGIN ENCRYPTED " + "PRIVATE " + "KEY" + "-----"
	encEnd := "-----" + "END ENCRYPTED " + "PRIVATE " + "KEY" + "-----"
	cases := map[string]string{
		"encrypted complete":  encBegin + "\nMIIEoQIBADANFAKEBODY\n" + encEnd + "\n",
		"openssh truncated":   "-----" + "BEGIN OPENSSH " + "PRIVATE " + "KEY" + "-----\n<bodyline123>\n",
		"encrypted truncated": encBegin + "\nMIIEoQIBADANFAKEBODY\n",
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
			if code := executeRepo(t, app, "redact", "--text", input, "--json"); code != cli.ExitOK {
				t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
			}
			env := decodeEnvelope(t, stdout)
			var res RedactResult
			if err := json.Unmarshal(env.Data, &res); err != nil {
				t.Fatal(err)
			}
			out := res.Output
			for _, leaked := range []string{"MIIEoQIBADANFAKEBODY", "<bodyline123>", "BEGIN", "END "} {
				if strings.Contains(out, leaked) {
					t.Fatalf("RedactText output leaked %q: %q", leaked, out)
				}
			}
			if strings.Count(out, "<REDACTED_PRIVATE_KEY>") != 1 {
				t.Fatalf("expected exactly one PEM marker, got %q", out)
			}
		})
	}
}

// shipGitHandler builds a FakeRunner handler for the read-only git probes ship uses.
func shipGitHandler(t *testing.T, repoRoot, statusOut, stagedOut, name, email string) *cli.FakeRunner {
	t.Helper()
	runner := cli.NewFakeRunner()
	for _, bin := range []string{"git", "go", "bash", "swiftc", "gh"} {
		runner.Binaries[bin] = "/usr/bin/" + bin
	}
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		if name != "git" {
			return cli.CmdResult{ExitCode: 1, Stderr: "unexpected binary " + name}, fmt.Errorf("unexpected %s", name)
		}
		full := strings.Join(args, " ")
		switch {
		case strings.Contains(full, "rev-parse --show-toplevel"):
			return cli.CmdResult{Stdout: repoRoot + "\n"}, nil
		case strings.Contains(full, "symbolic-ref"):
			return cli.CmdResult{Stdout: "qa-branch\n"}, nil
		case strings.Contains(full, "rev-parse --abbrev-ref HEAD"):
			return cli.CmdResult{Stdout: "qa-branch\n"}, nil
		case strings.Contains(full, "config user.name"):
			return cli.CmdResult{Stdout: name + "\n"}, nil
		case strings.Contains(full, "config user.email"):
			return cli.CmdResult{Stdout: email + "\n"}, nil
		case strings.Contains(full, "status --porcelain"):
			return cli.CmdResult{Stdout: statusOut}, nil
		case strings.Contains(full, "diff --cached --name-only"):
			return cli.CmdResult{Stdout: stagedOut}, nil
		default:
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked git: " + full}, fmt.Errorf("unmocked git: %s", full)
		}
	}
	return runner
}

func decodeShipPlan(t *testing.T, stdout *bytes.Buffer) (repoEnvelope, ShipPlan) {
	t.Helper()
	env := decodeEnvelope(t, stdout)
	var plan ShipPlan
	if err := json.Unmarshal(env.Data, &plan); err != nil {
		t.Fatal(err)
	}
	return env, plan
}

func TestRepoShipDryRunHappyPathPlanOnly(t *testing.T) {
	repoRoot := t.TempDir()
	writeFile(t, filepath.Join(repoRoot, "README.md"), "# QA fictional repo\n")
	runner := shipGitHandler(t, repoRoot, " M README.md\n", "", "QA Fake", qaNoreplyEmail())
	app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), runner)

	code := executeRepo(t, app, "repo", "ship", "--dry-run", "-m", "feat(repo): qa zero-leak gate", "--json")
	if code != cli.ExitOK {
		t.Fatalf("ship dry-run expected exit 0, got %d: %s", code, stdout.String())
	}
	env, plan := decodeShipPlan(t, stdout)
	if !env.OK || !plan.Ready {
		t.Fatalf("expected ready plan, env=%+v plan blockers=%v", env, plan.Blockers)
	}
	if plan.Mode != "plan" || plan.Branch != "qa-branch" || plan.IdentityKind != "personal_github_noreply" || !plan.IdentityOK {
		t.Fatalf("unexpected plan identity/branch/mode: %+v", plan)
	}
	if len(plan.Changes) != 1 || plan.Changes[0].Path != "README.md" {
		t.Fatalf("unexpected changes: %+v", plan.Changes)
	}
	if !plan.Guard.Passed || plan.Audit.Summary.Total != 0 {
		t.Fatalf("guard/audit should pass: guard=%+v audit=%d", plan.Guard, plan.Audit.Summary.Total)
	}
	stepByName := map[string]PlannedStep{}
	for _, s := range plan.PlannedSteps {
		stepByName[s.Name] = s
	}
	commit, ok := stepByName["git_commit"]
	if !ok || !strings.Contains(commit.Command, "feat(repo): qa zero-leak gate") ||
		!strings.Contains(commit.Command, shipAttribution) {
		t.Fatalf("commit step must carry message and attribution: %+v", commit)
	}
	for _, tool := range plan.Toolchain {
		if tool.Required && !tool.Found {
			t.Fatalf("required tool %s should be found via fake PATH", tool.Name)
		}
	}
	// Plan-only: every recorded subprocess is a read-only git probe.
	for _, call := range runner.Calls() {
		if call.Name != "git" {
			t.Fatalf("ship must only shell out to git in plan mode, got %s", call.Name)
		}
		line := call.CommandLine()
		for _, forbidden := range []string{"commit", "push", "add -A", "repo create"} {
			if strings.Contains(line, forbidden) {
				t.Fatalf("ship dry-run must not execute %q: %s", forbidden, line)
			}
		}
	}
}

func TestRepoShipBlockers(t *testing.T) {
	t.Run("staged guard blocks bin and authorized_keys", func(t *testing.T) {
		repoRoot := t.TempDir()
		writeFile(t, filepath.Join(repoRoot, "README.md"), "ok\n")
		// ship lists staged paths with `diff --cached --name-only -z` (NUL-delimited).
		stagedOut := "bin/spacepro\x00authorized_keys\x00"
		runner := shipGitHandler(t, repoRoot, "", stagedOut, "QA Fake", qaNoreplyEmail())
		app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), runner)
		code := executeRepo(t, app, "repo", "ship", "--dry-run", "--json")
		if code != cli.ExitRuntime {
			t.Fatalf("blocked ship expected exit 1, got %d: %s", code, stdout.String())
		}
		env, plan := decodeShipPlan(t, stdout)
		if env.OK || env.Error == nil || env.Error.Code != "REPO_SHIP_PLAN_BLOCKED" {
			t.Fatalf("expected REPO_SHIP_PLAN_BLOCKED envelope, got %+v", env.Error)
		}
		rules := map[string]bool{}
		for _, b := range plan.Guard.Blocked {
			rules[b.Rule] = true
		}
		if !rules["BINARY_DIR"] || !rules["SSH_AUTHORIZED_KEYS"] || plan.Ready {
			t.Fatalf("expected guard blocks, got %+v ready=%v", plan.Guard.Blocked, plan.Ready)
		}
		if len(plan.StagedFiles) != 2 || plan.StagedFiles[0] != "bin/spacepro" || plan.StagedFiles[1] != "authorized_keys" {
			t.Fatalf("NUL-split staged files wrong: %+v", plan.StagedFiles)
		}
	})

	t.Run("company identity blocks", func(t *testing.T) {
		repoRoot := t.TempDir()
		writeFile(t, filepath.Join(repoRoot, "README.md"), "ok\n")
		companyEmail := "qa-dev@" + "fictional-company.example"
		runner := shipGitHandler(t, repoRoot, "", "", "Company QA", companyEmail)
		app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), runner)
		code := executeRepo(t, app, "repo", "ship", "--dry-run", "--json")
		if code != cli.ExitRuntime {
			t.Fatalf("company identity expected exit 1, got %d: %s", code, stdout.String())
		}
		_, plan := decodeShipPlan(t, stdout)
		if plan.IdentityOK || plan.IdentityKind != "company_or_custom_domain" || len(plan.Blockers) == 0 {
			t.Fatalf("expected identity blocker: %+v", plan.Identity)
		}
	})

	t.Run("audit findings block", func(t *testing.T) {
		repoRoot := t.TempDir()
		writeFile(t, filepath.Join(repoRoot, "leak.txt"), "serial="+qaSerial()+"\n")
		runner := shipGitHandler(t, repoRoot, "?? leak.txt\n", "", "QA Fake", qaNoreplyEmail())
		app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), runner)
		code := executeRepo(t, app, "repo", "ship", "--dry-run", "--json")
		if code != cli.ExitRuntime {
			t.Fatalf("audit blocker expected exit 1, got %d: %s", code, stdout.String())
		}
		_, plan := decodeShipPlan(t, stdout)
		if plan.Audit.Summary.Total == 0 || plan.Ready {
			t.Fatalf("expected audit findings to block ship: audit=%+v", plan.Audit.Summary)
		}
	})

	t.Run("create public repo requires name", func(t *testing.T) {
		runner := cli.NewFakeRunner()
		app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), runner)
		code := executeRepo(t, app, "repo", "ship", "--dry-run", "--create-public-repo", "--json")
		if code != cli.ExitValidation {
			t.Fatalf("missing name expected exit 2, got %d: %s", code, stdout.String())
		}
		env := decodeEnvelope(t, stdout)
		if env.Error == nil || env.Error.Code != "SHIP_REPO_NAME_REQUIRED" {
			t.Fatalf("expected SHIP_REPO_NAME_REQUIRED, got %+v", env.Error)
		}
		if len(runner.Calls()) != 0 {
			t.Fatalf("validation must happen before any subprocess, got %+v", runner.Calls())
		}
	})

	t.Run("push and create repo appear in plan", func(t *testing.T) {
		repoRoot := t.TempDir()
		writeFile(t, filepath.Join(repoRoot, "README.md"), "ok\n")
		runner := shipGitHandler(t, repoRoot, "", "", "QA Fake", qaNoreplyEmail())
		app, stdout, _ := newRepoTestApp(t, strings.NewReader(""), runner)
		code := executeRepo(t, app, "repo", "ship", "--dry-run", "--push",
			"--create-public-repo", "--name", "qa-public-demo", "--json")
		if code != cli.ExitOK {
			t.Fatalf("push/create plan expected exit 0, got %d: %s", code, stdout.String())
		}
		_, plan := decodeShipPlan(t, stdout)
		stepNames := map[string]PlannedStep{}
		for _, s := range plan.PlannedSteps {
			stepNames[s.Name] = s
		}
		if _, ok := stepNames["git_push"]; !ok {
			t.Fatalf("expected git_push step: %+v", plan.PlannedSteps)
		}
		gh, ok := stepNames["gh_create_public_repo"]
		if !ok || !strings.Contains(gh.Command, "gh repo create qa-public-demo --public") {
			t.Fatalf("expected gh create step with name/visibility: %+v", gh)
		}
	})
}

func TestShipPureGuardsAndIdentity(t *testing.T) {
	cases := []struct {
		path string
		rule string
	}{
		{"bin/spacepro", "BINARY_DIR"},
		{"dist/bin/tool", "BINARY_DIR"},
		{"authorized_keys", "SSH_AUTHORIZED_KEYS"},
		{"config/ssh_host_ed25519_key", "SSH_HOST_KEY"},
		{"app/release.apk", "APK_ARTIFACT"},
	}
	for _, tc := range cases {
		blocks := checkShipPath(tc.path)
		got := false
		for _, b := range blocks {
			if b.Rule == tc.rule {
				got = true
			}
		}
		if !got {
			t.Fatalf("checkShipPath(%q) expected rule %s, got %+v", tc.path, tc.rule, blocks)
		}
	}
	if blocks := checkShipPath("src/main.go"); len(blocks) != 0 {
		t.Fatalf("normal source path must not be blocked: %+v", blocks)
	}

	if kind, ok := classifyGitIdentity("Boulea7", qaNoreplyEmail()); !ok || kind != "personal_github_noreply" {
		t.Fatalf("noreply identity should be personal ok: %s %v", kind, ok)
	}
	if kind, ok := classifyGitIdentity("Dev", "dev@"+"gmail.com"); !ok || kind != "personal" {
		t.Fatalf("gmail identity should be personal: %s %v", kind, ok)
	}
	if _, ok := classifyGitIdentity("", "x@example.com"); ok {
		t.Fatal("missing name must be not-ok")
	}

	changes := parsePorcelain(" M README.md\nA  bin/app\nR  old/name.go -> new/name.go\n")
	if len(changes) != 3 {
		t.Fatalf("expected 3 parsed changes, got %+v", changes)
	}
	if changes[2].Path != "new/name.go" || changes[2].Original != "old/name.go" {
		t.Fatalf("rename parse wrong: %+v", changes[2])
	}

	// C-style quoted unicode paths in a rename pair must be unquoted on both sides.
	quotedRename := parsePorcelain("R  \"old caf\\303\\251.txt\" -> \"new caf\\303\\251.txt\"\n")
	if len(quotedRename) != 1 {
		t.Fatalf("expected 1 quoted rename change, got %+v", quotedRename)
	}
	if quotedRename[0].Path != "new café.txt" || quotedRename[0].Original != "old café.txt" {
		t.Fatalf("quoted rename must be unquoted: %+v", quotedRename[0])
	}
	quotedAdd := parsePorcelain("A  \"caf\\303\\251-only.txt\"\n")
	if len(quotedAdd) != 1 || quotedAdd[0].Path != "café-only.txt" {
		t.Fatalf("quoted add path must be unquoted: %+v", quotedAdd)
	}
}

func TestShipStepBadgeStatusMapping(t *testing.T) {
	cases := map[string]string{
		"executed": "PASS",
		"planned":  "OK",
		"blocked":  "FAIL",
		"skipped":  "SKIP",
		"":         "",
	}
	for in, want := range cases {
		if got := shipStepBadgeStatus(in); got != want {
			t.Fatalf("shipStepBadgeStatus(%q)=%q want %q", in, got, want)
		}
	}
	// Human ship table renders the mapped badge vocabulary (color=false -> brackets).
	plan := &ShipPlan{
		Audit: repoaudit.NewReport(t.TempDir(), "worktree", nil),
		PlannedSteps: []PlannedStep{
			{Name: "staged_path_guard", Status: "blocked", Command: "guard"},
			{Name: "swift_typecheck", Status: "skipped", Command: "swiftc"},
			{Name: "zero_leak_audit", Status: "executed", Command: "audit"},
		},
	}
	var buf bytes.Buffer
	renderShipPlan(&buf, false, plan)
	out := buf.String()
	for _, want := range []string{"[FAIL]", "[SKIP]", "[PASS]"} {
		if !strings.Contains(out, want) {
			t.Fatalf("ship table missing badge %s:\n%s", want, out)
		}
	}
	if strings.Contains(out, "[BLOCKED]") || strings.Contains(out, "[SKIPPED]") || strings.Contains(out, "[EXECUTED]") {
		t.Fatalf("ship table should use mapped badge vocabulary:\n%s", out)
	}
}

func TestRepoCommandsSchemaAnnotationsAndMCPExposure(t *testing.T) {
	app, _, _ := newRepoTestApp(t, strings.NewReader(""), cli.NewFakeRunner())
	root := cli.NewRootCommand(app)
	RegisterRepoCommands(root, app)
	doc, err := schema.BuildDocument(root, "")
	if err != nil {
		t.Fatal(err)
	}
	specs := map[string]schema.CommandSpec{}
	for _, c := range doc.Commands {
		specs[c.Path] = c
	}
	audit, ok := specs["repo audit"]
	if !ok {
		t.Fatal("missing repo audit in schema")
	}
	if audit.Access != "read" || audit.SafetyTier != "safe" || !audit.MCPExposed ||
		audit.MCPToolName != "spacepro_repo_audit" {
		t.Fatalf("repo audit must be read-only MCP-exposed: %+v", audit)
	}
	redact, ok := specs["redact"]
	if !ok {
		t.Fatal("missing redact in schema")
	}
	if redact.Access != "read" || !redact.MCPExposed || redact.MCPToolName != "spacepro_redact" {
		t.Fatalf("redact must be read-only MCP-exposed: %+v", redact)
	}
	if !redact.TakesArgs {
		t.Fatal("redact usage [FILE|-] must inject args array in input schema")
	}
	ship, ok := specs["repo ship"]
	if !ok {
		t.Fatal("missing repo ship in schema")
	}
	if ship.Access != "write" || ship.SafetyTier != "high_risk" || ship.MCPExposed {
		t.Fatalf("repo ship must be high-risk and MCP-hidden: %+v", ship)
	}
	if ship.MCPToolName != "spacepro_repo_ship" {
		t.Fatalf("ship tool name convention wrong: %s", ship.MCPToolName)
	}
	// The repo parent group must not be a leaf tool.
	if _, ok := specs["repo"]; ok {
		t.Fatal("repo group must not appear as a leaf command spec")
	}
}
