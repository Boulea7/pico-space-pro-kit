package qa

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// cliRun is the captured result of executing the qa command tree through the
// real cli.Execute entrypoint (the same mapping used by cmd/spacepro/main.go).
type cliRun struct {
	exit   int
	stdout string
	stderr string
	env    struct {
		OK    bool             `json:"ok"`
		Error *cli.ErrorDetail `json:"error"`
		Data  json.RawMessage  `json:"data"`
	}
}

func runQACommand(t *testing.T, args ...string) cliRun {
	t.Helper()
	var out, errOut bytes.Buffer
	runner := cli.NewFakeRunner()
	runner.Handler = func(_ context.Context, _ []string, name string, _ ...string) (cli.CmdResult, error) {
		// detectHeadSHA asks git for the current checkout HEAD; return a fixed
		// synthetic SHA so drift behavior is deterministic and offline.
		if name == "git" {
			return cli.CmdResult{Stdout: fixedHeadA + "\n"}, nil
		}
		return cli.CmdResult{ExitCode: 1, Stderr: "unmocked command"}, fmt.Errorf("unmocked command %s", name)
	}
	app := &cli.App{
		Options:     cli.Options{JSON: true},
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &out,
		ErrOut:      &errOut,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "test",
		RawArgs:     args,
	}
	root := cli.NewRootCommand(app)
	RegisterQACommands(root, app)
	root.SetArgs(args)
	exit := cli.Execute(root, app)

	r := cliRun{exit: exit, stdout: out.String(), stderr: errOut.String()}
	// In JSON mode every path emits exactly one Envelope on stdout.
	_ = json.Unmarshal([]byte(r.stdout), &r.env)
	return r
}

func decodeData[T any](t *testing.T, r cliRun) T {
	t.Helper()
	var v T
	if len(r.env.Data) == 0 {
		t.Fatalf("no data payload in stdout: %s", r.stdout)
	}
	if err := json.Unmarshal(r.env.Data, &v); err != nil {
		t.Fatalf("decode data %s: %v", string(r.env.Data), err)
	}
	return v
}

func TestCLIQAFullFlowClaimMatrixReconcileReportLifecycle(t *testing.T) {
	chdirTemp(t)
	writeTestFile(t, "docs/qa/evidence/cli-shot.txt", "cli evidence bytes\n")
	writeTestFile(t, "prompts.jsonl",
		"{\"id\":\"P-CLI-1\",\"prompt\":\"CLI flow prompt\",\"acceptance\":[\"ok\"]}\n")

	// 1. claim add (spec flag surface).
	claimArgs := []string{
		"qa", "claim", "add",
		"--id", "QA-CLI-1",
		"--prompt-ref", "P-CLI-1",
		"--round", "1",
		"--head-sha", fixedHeadA,
		"--status", "verified",
		"--tier", "device-capture",
		"--evidence", "docs/qa/evidence/cli-shot.txt",
		"--reviewer", "qa-agent",
		"--claim-text", "CLI end-to-end claim with hashed evidence",
		"--json",
	}
	r := runQACommand(t, claimArgs...)
	if r.exit != 0 || !r.env.OK {
		t.Fatalf("claim add exit=%d ok=%v stderr=%s stdout=%s", r.exit, r.env.OK, r.stderr, r.stdout)
	}
	added := decodeData[ClaimAddResult](t, r)
	if !added.Appended || len(added.Evidence) != 1 || added.Evidence[0].SHA256 == "" {
		t.Fatalf("claim add result wrong: %+v", added)
	}
	if _, err := os.Stat("docs/qa/ledger.jsonl"); err != nil {
		t.Fatalf("ledger file should exist after claim add: %v", err)
	}

	// 2. matrix import under the required `qa matrix import` path.
	rm := runQACommand(t, "qa", "matrix", "import", "prompts.jsonl",
		"--out", "docs/qa/matrix.json", "--json")
	if rm.exit != 0 || !rm.env.OK {
		t.Fatalf("matrix import exit=%d stderr=%s stdout=%s", rm.exit, rm.stderr, rm.stdout)
	}
	mi := decodeData[MatrixImportResult](t, rm)
	if mi.Prompts != 1 {
		t.Fatalf("matrix prompts = %d, want 1", mi.Prompts)
	}

	// 3. reconcile: green, coverage 1/1, current HEAD from mocked git matches.
	rr := runQACommand(t, "qa", "reconcile", "--json")
	if rr.exit != 0 || !rr.env.OK {
		t.Fatalf("reconcile exit=%d stderr=%s stdout=%s", rr.exit, rr.stderr, rr.stdout)
	}
	rep := decodeData[ReconcileReport](t, rr)
	if rep.Verdict != VerdictReconciled {
		t.Fatalf("reconcile verdict=%q hard=%v", rep.Verdict, rep.HardFailures)
	}
	if rep.Matrix.Prompts != 1 || rep.Matrix.Covered != 1 {
		t.Fatalf("matrix coverage wrong: %+v", rep.Matrix)
	}
	if rep.CurrentHead != fixedHeadA {
		t.Fatalf("current_head = %q, want mocked %s", rep.CurrentHead, fixedHeadA)
	}
	if len(rep.Checks) != 1 || !rep.Checks[0].OK {
		t.Fatalf("expected one clean check: %+v", rep.Checks)
	}

	// 4. report renders and is written.
	rp := runQACommand(t, "qa", "report", "--out", "docs/qa/REPORT.md", "--json")
	if rp.exit != 0 || !rp.env.OK {
		t.Fatalf("report exit=%d stderr=%s stdout=%s", rp.exit, rp.stderr, rp.stdout)
	}
	repRes := decodeData[ReportResult](t, rp)
	if repRes.Bytes <= 0 || repRes.Verdict != VerdictReconciled {
		t.Fatalf("report result wrong: %+v", repRes)
	}
	if info, err := os.Stat("docs/qa/REPORT.md"); err != nil || info.Size() != int64(repRes.Bytes) {
		t.Fatalf("REPORT.md size mismatch: info=%v err=%v resultBytes=%d", info, err, repRes.Bytes)
	}

	// 5. lifecycle events append and remain consistent.
	for _, args := range [][]string{
		{"qa", "note", "--id", "QA-CLI-1", "--note", "CLI smoke note", "--json"},
		{"qa", "verify", "--id", "QA-CLI-1", "--reviewer", "qa-agent", "--reason", "re-reviewed", "--json"},
		{"qa", "waive", "--id", "QA-CLI-1", "--reviewer", "qa-lead", "--reason", "documented exception", "--json"},
	} {
		rl := runQACommand(t, args...)
		if rl.exit != 0 || !rl.env.OK {
			t.Fatalf("lifecycle %v exit=%d stderr=%s stdout=%s", args[1], rl.exit, rl.stderr, rl.stdout)
		}
		lr := decodeData[LifecycleResult](t, rl)
		if !lr.Appended {
			t.Fatalf("lifecycle event not appended: %+v", lr)
		}
	}

	// The ledger now has claim + matrix? no: claim + note + verify + waive = 4 events.
	loaded, err := LoadLedger("docs/qa/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Events) != 4 {
		t.Fatalf("ledger events = %d, want 4", len(loaded.Events))
	}
	c := loaded.ClaimsInOrder()[0]
	if c.Status != StatusVerified || !c.Waived {
		t.Fatalf("final claim state wrong: status=%s waived=%v", c.Status, c.Waived)
	}
}

func TestCLIReconcileContradictionExitOne(t *testing.T) {
	chdirTemp(t)
	writeTestFile(t, "docs/qa/evidence/cli-bad.txt", "original\n")
	r := runQACommand(t, "qa", "claim", "add",
		"--id", "QA-CLI-BAD", "--prompt-ref", "P-X", "--round", "1",
		"--head-sha", fixedHeadA, "--status", "verified", "--tier", "host-jvm",
		"--evidence", "docs/qa/evidence/cli-bad.txt",
		"--reviewer", "qa-agent", "--claim-text", "will be tampered", "--json")
	if r.exit != 0 {
		t.Fatalf("setup claim failed: %s", r.stdout)
	}
	if err := os.WriteFile("docs/qa/evidence/cli-bad.txt", []byte("tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rr := runQACommand(t, "qa", "reconcile", "--json")
	if rr.exit != 1 {
		t.Fatalf("contradiction exit = %d, want 1; stdout=%s stderr=%s", rr.exit, rr.stdout, rr.stderr)
	}
	if rr.env.OK || rr.env.Error == nil || rr.env.Error.Code != "QA_RECONCILE_CONTRADICTION" {
		t.Fatalf("expected contradiction envelope, got ok=%v err=%+v", rr.env.OK, rr.env.Error)
	}
	rep := decodeData[ReconcileReport](t, rr)
	if rep.Verdict != VerdictContradiction || len(rep.HardFailures) == 0 {
		t.Fatalf("contradiction payload wrong: verdict=%s hard=%v", rep.Verdict, rep.HardFailures)
	}
}

func TestCLIMissingLedgerExitThree(t *testing.T) {
	chdirTemp(t)
	r := runQACommand(t, "qa", "reconcile", "--ledger", "docs/qa/never-created.jsonl", "--json")
	if r.exit != 3 {
		t.Fatalf("missing ledger exit = %d, want 3; stdout=%s", r.exit, r.stdout)
	}
	if rr := r.env.Error; rr == nil || !strings.HasPrefix(rr.Code, "QA_LEDGER") {
		t.Fatalf("expected QA_LEDGER* error, got %+v", r.env.Error)
	}
}

func TestCLIInvalidStatusExitTwo(t *testing.T) {
	chdirTemp(t)
	writeTestFile(t, "evidence.txt", "x\n")
	r := runQACommand(t, "qa", "claim", "add",
		"--id", "QA-BAD", "--prompt-ref", "P-1", "--round", "1",
		"--head-sha", fixedHeadA, "--status", "bogus", "--tier", "host-jvm",
		"--evidence", "evidence.txt", "--reviewer", "qa-agent",
		"--claim-text", "bad status", "--json")
	if r.exit != 2 {
		t.Fatalf("invalid status exit = %d, want 2; stdout=%s", r.exit, r.stdout)
	}
	if r.env.Error == nil || r.env.Error.Code != "INVALID_CLAIM_STATUS" {
		t.Fatalf("expected INVALID_CLAIM_STATUS, got %+v", r.env.Error)
	}
}

func TestCLIMatrixImportMissingInputExitTwo(t *testing.T) {
	chdirTemp(t)
	r := runQACommand(t, "qa", "matrix", "import", "no-such-prompts.jsonl", "--json")
	if r.exit != 2 {
		t.Fatalf("matrix missing input exit = %d, want 2; stdout=%s", r.exit, r.stdout)
	}
	if r.env.Error == nil || r.env.Error.Code != "QA_MATRIX_INPUT_INVALID" {
		t.Fatalf("expected QA_MATRIX_INPUT_INVALID, got %+v", r.env.Error)
	}
}

func TestCLIClaimAddDryRunDoesNotWrite(t *testing.T) {
	chdirTemp(t)
	writeTestFile(t, "evidence.txt", "dry run evidence\n")
	r := runQACommand(t, "qa", "claim", "add",
		"--id", "QA-DRY", "--prompt-ref", "P-1", "--round", "1",
		"--head-sha", fixedHeadA, "--status", "verified", "--tier", "host-jvm",
		"--evidence", "evidence.txt", "--reviewer", "qa-agent",
		"--claim-text", "dry run claim", "--dry-run", "--json")
	if r.exit != 0 || !r.env.OK {
		t.Fatalf("dry-run exit=%d stdout=%s stderr=%s", r.exit, r.stdout, r.stderr)
	}
	added := decodeData[ClaimAddResult](t, r)
	if !added.DryRun || added.Appended {
		t.Fatalf("dry-run result must not be appended: %+v", added)
	}
	if _, err := os.Stat("docs/qa/ledger.jsonl"); !os.IsNotExist(err) {
		t.Fatalf("dry-run must not create ledger, stat err=%v", err)
	}
}

func TestCLIWaiveRequiresReason(t *testing.T) {
	chdirTemp(t)
	r := runQACommand(t, "qa", "waive", "--id", "QA-X", "--reviewer", "qa-lead", "--json")
	// Cobra marks --reason required, so parse/required validation maps to exit 2.
	if r.exit != 2 {
		t.Fatalf("waive without reason exit = %d, want 2; stdout=%s", r.exit, r.stdout)
	}
}
