package qa

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestLedgerAppendAndMaterializeLifecycle(t *testing.T) {
	dir := t.TempDir()
	ledgerPath := filepath.Join(dir, "nested", "ledger.jsonl")

	l := OpenLedger(ledgerPath)
	l.SetClock(fixedClock)

	ev := claimEvent("QA-LIFE-1", "P-1", 1, fixedHeadA, StatusUnverified, TierHostJVM,
		"initial unverified claim", "qa-agent", nil)
	if err := l.AppendEvent(ev); err != nil {
		t.Fatalf("append claim: %v", err)
	}
	if err := l.AppendEvent(Event{TS: Timestamp(fixedClock()), Type: EventVerify, ID: "QA-LIFE-1",
		Reviewer: "qa-reviewer", Reason: "evidence reviewed"}); err != nil {
		t.Fatalf("append verify: %v", err)
	}
	if err := l.AppendEvent(Event{TS: Timestamp(fixedClock()), Type: EventWaive, ID: "QA-LIFE-1",
		Reviewer: "qa-lead", Reason: "known device flake, tracked separately"}); err != nil {
		t.Fatalf("append waive: %v", err)
	}
	if err := l.AppendEvent(Event{TS: Timestamp(fixedClock()), Type: EventNote,
		ID: "QA-LIFE-1", Note: "campaign context note"}); err != nil {
		t.Fatalf("append note: %v", err)
	}

	loaded, err := LoadLedger(ledgerPath)
	if err != nil {
		t.Fatalf("LoadLedger: %v", err)
	}
	if got := len(loaded.Events); got != 4 {
		t.Fatalf("events = %d, want 4", got)
	}
	claims := loaded.ClaimsInOrder()
	if len(claims) != 1 {
		t.Fatalf("claims = %d, want 1", len(claims))
	}
	c := claims[0]
	if c.ID != "QA-LIFE-1" || c.PromptRef != "P-1" || c.Round != 1 {
		t.Fatalf("materialized identity wrong: %+v", c)
	}
	if c.Status != StatusVerified {
		t.Fatalf("status after verify = %q, want verified", c.Status)
	}
	if c.Reviewer != "qa-reviewer" {
		t.Fatalf("reviewer after verify = %q, want qa-reviewer", c.Reviewer)
	}
	if c.VerifiedAt != Timestamp(fixedClock()) {
		t.Fatalf("verified_at = %q", c.VerifiedAt)
	}
	if !c.Waived || c.WaiverReason != "known device flake, tracked separately" || c.WaiverReviewer != "qa-lead" {
		t.Fatalf("waiver not materialized: %+v", c)
	}
	if c.EventCount != 3 { // claim + verify + waive mutate/count the claim
		t.Fatalf("event_count = %d, want 3", c.EventCount)
	}

	// The file must be one JSON object per line (append-only JSONL).
	f, err := os.Open(ledgerPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	lines := 0
	for sc.Scan() {
		if len(sc.Bytes()) > 0 {
			lines++
		}
	}
	if lines != 4 {
		t.Fatalf("physical non-empty lines = %d, want 4", lines)
	}
}

func TestLedgerMissingFileIsTyped(t *testing.T) {
	_, err := LoadLedger(filepath.Join(t.TempDir(), "absent.jsonl"))
	if !errors.Is(err, ErrLedgerMissing) {
		t.Fatalf("expected ErrLedgerMissing, got %v", err)
	}
}

func TestLedgerAppendRejectsBadEvents(t *testing.T) {
	l := OpenLedger(filepath.Join(t.TempDir(), "ledger.jsonl"))
	if err := l.AppendEvent(Event{Type: ""}); err == nil {
		t.Fatal("empty type must fail")
	}
	var se *SchemaError
	if err := l.AppendEvent(Event{Type: "teleport"}); !errors.As(err, &se) {
		t.Fatalf("unknown type must be *SchemaError, got %v", err)
	}
}

func TestLoadLedgerSchemaCorruption(t *testing.T) {
	cases := []struct {
		name     string
		content  string
		wantLine int
	}{
		{"invalid JSON", "{not json}\n", 1},
		{"bad second line", "{\"ts\":\"2026-01-01T00:00:00Z\",\"type\":\"note\"}\n{broken\n", 2},
		{"missing ts", "{\"type\":\"note\"}\n", 1},
		{"unknown type", "{\"ts\":\"2026-01-01T00:00:00Z\",\"type\":\"frobnicate\"}\n", 1},
		{"claim missing id", "{\"ts\":\"2026-01-01T00:00:00Z\",\"type\":\"claim\"}\n", 1},
		{"verify unknown claim", "{\"ts\":\"2026-01-01T00:00:00Z\",\"type\":\"verify\",\"id\":\"GHOST\"}\n", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "ledger.jsonl")
			if err := os.WriteFile(path, []byte(tc.content), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := LoadLedger(path)
			var se *SchemaError
			if !errors.As(err, &se) {
				t.Fatalf("expected *SchemaError, got %v", err)
			}
			if se.Line != tc.wantLine {
				t.Fatalf("schema error line = %d, want %d (err: %v)", se.Line, tc.wantLine, err)
			}
		})
	}
}

func TestLedgerUnreadablePathIsTyped(t *testing.T) {
	// A regular file used as a directory component makes ReadFile fail with
	// ENOTDIR, which must surface as *UnreadableError (CLI exit 3).
	root := t.TempDir()
	blocker := filepath.Join(root, "not-a-dir")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(blocker, "ledger.jsonl")
	_, err := LoadLedger(bad)
	var ue *UnreadableError
	if !errors.As(err, &ue) {
		t.Fatalf("expected *UnreadableError, got %v", err)
	}
}

// TestLedgerConcurrentAppendAtomic hammers the same ledger from many goroutines
// using independent Ledger handles (separate in-process mutexes) so the POSIX
// flock + single O_APPEND write path is exercised. Every line must remain a
// complete, parseable JSON event and no event may be lost or interleaved.
func TestLedgerConcurrentAppendAtomic(t *testing.T) {
	ledgerPath := filepath.Join(t.TempDir(), "concurrent.jsonl")

	const goroutines = 24
	const perGoroutine = 40
	var wg sync.WaitGroup
	errCh := make(chan error, goroutines)

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			l := OpenLedger(ledgerPath) // each goroutine owns its handle/mutex
			for i := 0; i < perGoroutine; i++ {
				id := fmt.Sprintf("QA-CONC-%03d-%03d", g, i)
				ev := Event{
					TS:        Timestamp(fixedClock()),
					Type:      EventClaim,
					ID:        id,
					PromptRef: "P-CONC",
					Status:    StatusUnverified,
					Tier:      TierHostJVM,
					ClaimText: fmt.Sprintf("concurrent claim %s payload-%s", id, "x"),
					Reviewer:  "concurrency-test",
				}
				if err := l.AppendEvent(ev); err != nil {
					errCh <- fmt.Errorf("g=%d i=%d: %w", g, i, err)
					return
				}
			}
		}(g)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}

	loaded, err := LoadLedger(ledgerPath)
	if err != nil {
		t.Fatalf("ledger after concurrent appends is corrupt: %v", err)
	}
	want := goroutines * perGoroutine
	if got := len(loaded.Events); got != want {
		t.Fatalf("events = %d, want %d", got, want)
	}
	if got := len(loaded.Claims); got != want {
		t.Fatalf("unique claims = %d, want %d", got, want)
	}
	if got := len(loaded.ClaimOrder); got != want {
		t.Fatalf("claim order = %d, want %d", got, want)
	}

	// Every physical line must be non-empty and parse as one event; LoadLedger
	// already guarantees this, but count lines explicitly to catch truncation.
	raw, err := os.ReadFile(ledgerPath)
	if err != nil {
		t.Fatal(err)
	}
	lineCount := 0
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		if len(sc.Bytes()) > 0 {
			lineCount++
		}
	}
	if lineCount != want {
		t.Fatalf("physical lines = %d, want %d (interleaved/partial writes?)", lineCount, want)
	}
}
