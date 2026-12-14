package qa

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fixedClock is the deterministic clock used by golden and table-driven tests so
// rendered timestamps and hashes are stable across platforms and runs.
func fixedClock() time.Time {
	return time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
}

// Deterministic 40-hex SHAs used as synthetic head_sha values. They are
// fictional commit ids and contain no machine or repository information.
const (
	fixedHeadA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	fixedHeadB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	fixedHeadC = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
)

// chdirTemp creates a fresh temporary workspace and changes the process working
// directory into it for the duration of the test, restoring the original
// directory on cleanup. QA package tests never run in parallel, so process-wide
// chdir is safe. Relative ledger/evidence paths then resolve exactly as they do
// for a user running `spacepro` from a repository root.
func chdirTemp(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir %s: %v", dir, err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	return dir
}

// writeTestFile creates parent directories and writes content with 0644.
func writeTestFile(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

// mustBuildEvidence hashes ref against baseDir and fails the test on error.
func mustBuildEvidence(t *testing.T, ref, tier, baseDir string) Evidence {
	t.Helper()
	ev, err := BuildEvidence(ref, tier, baseDir)
	if err != nil {
		t.Fatalf("BuildEvidence(%q, %q, %q): %v", ref, tier, baseDir, err)
	}
	return ev
}

// appendEventFixed appends ev through a ledger handle whose clock is fixed.
func appendEventFixed(t *testing.T, ledgerPath string, ev Event) {
	t.Helper()
	l := OpenLedger(ledgerPath)
	l.SetClock(fixedClock)
	if err := l.AppendEvent(ev); err != nil {
		t.Fatalf("append event %s: %v", ev.Type, err)
	}
}

// claimEvent is a convenience constructor for a self-contained claim event.
func claimEvent(id, promptRef string, round int, headSHA, status, tier, text, reviewer string, evidence []Evidence) Event {
	return Event{
		TS:            Timestamp(fixedClock()),
		Type:          EventClaim,
		ID:            id,
		PromptRef:     promptRef,
		Round:         round,
		HeadSHA:       headSHA,
		Status:        status,
		Tier:          tier,
		ClaimText:     text,
		Evidence:      evidence,
		Reviewer:      reviewer,
		VerifiedAt:    Timestamp(fixedClock()),
		SourceCommand: "qa test fixture",
	}
}

// issueSet returns the set of issue codes attached to a claim check.
func issueSet(ch ReconcileCheck) map[string]bool {
	out := make(map[string]bool, len(ch.Issues))
	for _, code := range ch.Issues {
		out[code] = true
	}
	return out
}

// checkFor returns the check for claimID or fails the test.
func checkFor(t *testing.T, rep *ReconcileReport, claimID string) ReconcileCheck {
	t.Helper()
	for _, ch := range rep.Checks {
		if ch.ClaimID == claimID {
			return ch
		}
	}
	t.Fatalf("no check for claim %q (have %d checks)", claimID, len(rep.Checks))
	return ReconcileCheck{}
}
