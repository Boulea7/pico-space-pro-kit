package cli

import (
	"strings"
	"testing"
)

// TestBadgeRecognizesShipStatusVocabulary covers the status tokens emitted by
// `repo ship` planned steps: the human table maps them to PASS/OK/FAIL/SKIP at
// the call site, and Badge itself also colors the raw BLOCKED/SKIPPED/EXECUTED
// tokens instead of falling back to the default cyan.
func TestBadgeRecognizesShipStatusVocabulary(t *testing.T) {
	plain := map[string]string{
		"executed": "[EXECUTED]",
		"blocked":  "[BLOCKED]",
		"skipped":  "[SKIPPED]",
		"BLOCKED":  "[BLOCKED]",
		"SKIPPED":  "[SKIPPED]",
	}
	for in, want := range plain {
		if got := Badge(in, false); got != want {
			t.Fatalf("Badge(%q, false)=%q want %q", in, got, want)
		}
	}

	if got := Badge("BLOCKED", true); !strings.Contains(got, "\x1b[31;1m") {
		t.Fatalf("BLOCKED badge should be red: %q", got)
	}
	if got := Badge("SKIPPED", true); !strings.Contains(got, "\x1b[33;1m") {
		t.Fatalf("SKIPPED badge should be yellow: %q", got)
	}
	if got := Badge("EXECUTED", true); !strings.Contains(got, "\x1b[32;1m") {
		t.Fatalf("EXECUTED badge should be green: %q", got)
	}
}
