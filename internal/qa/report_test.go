package qa

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// goldenFixture builds a deterministic workspace with a ledger, evidence, and
// matrix used by the golden report test. All paths are repo-relative so the
// rendered report is byte-stable on every platform and contains no machine paths.
type goldenFixture struct {
	Dir        string
	LedgerPath string
	MatrixPath string
}

func setupGoldenWorkspace(t *testing.T) *goldenFixture {
	t.Helper()
	dir := chdirTemp(t)

	// Synthetic prompt matrix (RFC-style fictional ids; no real project data).
	writeTestFile(t, "prompts.jsonl",
		"{\"id\":\"P-GOLD-001\",\"prompt\":\"Capture the launch-flow headset screenshot\",\"acceptance\":[\"artifact exists\",\"sha256 recorded\"],\"round\":2}\n"+
			"{\"id\":\"P-GOLD-002\",\"prompt\":\"Run the host JVM QA package tests\",\"acceptance\":[\"go test ./internal/qa/... passes\"],\"round\":1}\n"+
			"{\"id\":\"P-GOLD-004\",\"prompt\":\"Capture the docs page in the headless browser fixture\",\"acceptance\":[\"fixture artifact saved\"],\"round\":1}\n")
	if _, _, err := ImportMatrix("prompts.jsonl", "docs/qa/matrix.json", false, fixedClock); err != nil {
		t.Fatalf("import golden matrix: %v", err)
	}

	shot := writeEvidence(t, dir, "docs/qa/evidence/gold-shot-001.bin", "GOLD-EVIDENCE-shot-001\n", TierDeviceCapture)
	recv := writeEvidence(t, dir, "docs/qa/evidence/gold-receiver-002.txt", "GOLD-EVIDENCE-receiver-confirm-002\n", TierReceiverConfirm)
	jvm := writeEvidence(t, dir, "docs/qa/evidence/gold-jvm-003.txt", "GOLD-EVIDENCE-host-jvm-003\n", TierHostJVM)

	appendEventFixed(t, "docs/qa/ledger.jsonl", claimEvent(
		"QA-GOLD-001", "P-GOLD-001", 2, fixedHeadA, StatusVerified, TierDeviceCapture,
		"Golden claim one: the launch-flow headset capture exists and its SHA-256 matches the ledger.",
		"qa-agent", []Evidence{shot, recv}))
	appendEventFixed(t, "docs/qa/ledger.jsonl", claimEvent(
		"QA-GOLD-002", "P-GOLD-002", 1, fixedHeadB, StatusWarn, TierHostJVM,
		"Golden claim two: host JVM tests pass while device-side confirmation is still pending.",
		"qa-reviewer-b", []Evidence{jvm}))
	appendEventFixed(t, "docs/qa/ledger.jsonl", claimEvent(
		"QA-GOLD-003", "P-GOLD-003", 1, fixedHeadC, StatusUnverified, TierBrowserFixture,
		"Golden claim three: the browser fixture capture is planned but no artifact is attached yet.",
		"qa-agent", nil))
	appendEventFixed(t, "docs/qa/ledger.jsonl", Event{
		TS: Timestamp(fixedClock()), Type: EventNote, ID: "QA-GOLD-001",
		Note: "Golden note: evidence captured inside the isolated QA workspace.",
	})

	return &goldenFixture{Dir: dir, LedgerPath: "docs/qa/ledger.jsonl", MatrixPath: "docs/qa/matrix.json"}
}

func (g *goldenFixture) render(t *testing.T) ([]byte, *LoadResult, *ReconcileReport) {
	t.Helper()
	loaded, err := LoadLedger(g.LedgerPath)
	if err != nil {
		t.Fatalf("LoadLedger: %v", err)
	}
	rep, err := Reconcile(ReconcileOptions{
		LedgerPath: g.LedgerPath,
		MatrixPath: g.MatrixPath,
		BaseDir:    ".",
		Now:        fixedClock,
	})
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	md, err := RenderReportFor(loaded, rep)
	if err != nil {
		t.Fatalf("RenderReport: %v", err)
	}
	return md, loaded, rep
}

// TestReportGolden renders the deterministic fixture and compares it byte-for-byte
// with testdata/report_golden.md. Set QA_UPDATE_GOLDEN=1 to regenerate the golden
// after an intentional template change; the regenerated file must be reviewed.
func TestReportGolden(t *testing.T) {
	pkgDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	g := setupGoldenWorkspace(t)
	md, _, rep := g.render(t)

	if rep.Verdict != VerdictReconciled {
		t.Fatalf("golden fixture must reconcile, got %q hard=%v", rep.Verdict, rep.HardFailures)
	}

	goldenFile := filepath.Join(pkgDir, "testdata", "report_golden.md")
	if os.Getenv("QA_UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(goldenFile), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(goldenFile, md, 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("golden written to %s (%d bytes)", goldenFile, len(md))
		return
	}

	want, err := os.ReadFile(goldenFile)
	if err != nil {
		t.Fatalf("read golden %s: %v (run with QA_UPDATE_GOLDEN=1 to create it)", goldenFile, err)
	}
	if !bytes.Equal(md, want) {
		t.Fatalf("report differs from golden %s\n--- actual (first diff) ---\n%s",
			goldenFile, firstLineDiff(string(want), string(md)))
	}
}

// TestReportFactsComeOnlyFromLedger asserts the template renders ledger facts
// verbatim, never embeds machine-specific paths, and reflects ledger changes:
// a string present only in a newly appended event appears after re-render,
// while strings absent from the ledger never appear.
func TestReportFactsComeOnlyFromLedger(t *testing.T) {
	g := setupGoldenWorkspace(t)
	md, _, _ := g.render(t)
	text := string(md)

	// Every distinctive ledger fact must reach the report.
	mustContain := []string{
		"QA-GOLD-001", "QA-GOLD-002", "QA-GOLD-003",
		"P-GOLD-001", "P-GOLD-002", "P-GOLD-003", "P-GOLD-004",
		"Golden claim one: the launch-flow headset capture exists and its SHA-256 matches the ledger.",
		"Golden claim two: host JVM tests pass while device-side confirmation is still pending.",
		"Golden claim three: the browser fixture capture is planned but no artifact is attached yet.",
		"qa-agent", "qa-reviewer-b",
		"docs/qa/evidence/gold-shot-001.bin",
		"docs/qa/evidence/gold-receiver-002.txt",
		"docs/qa/evidence/gold-jvm-003.txt",
		"2026-03-04T05:06:07Z",
		"P-GOLD-003", // orphan ref surfaced in matrix section
	}
	for _, s := range mustContain {
		if !strings.Contains(text, s) {
			t.Errorf("report missing ledger fact %q", s)
		}
	}

	// No machine-specific / volatile / absolute workspace strings may leak.
	for _, banned := range []string{g.Dir, "/var/folders", "/private/tmp", "/Users/", "FORGED-FACT-NOT-IN-LEDGER-9f3a"} {
		if strings.Contains(text, banned) {
			t.Errorf("report contains forbidden non-portable/non-ledger string %q", banned)
		}
	}

	// Append a new claim carrying a unique sentinel; the re-rendered report must
	// include it, proving the report is generated from the ledger rather than a
	// static patch. A never-written sentinel must stay absent.
	const newSentinel = "SENTINEL-LEDGER-ONLY-77b1"
	appendEventFixed(t, g.LedgerPath, claimEvent(
		"QA-GOLD-004", "P-GOLD-004", 1, fixedHeadA, StatusVerified, TierHostJVM,
		"Newly appended claim carrying "+newSentinel, "qa-agent",
		[]Evidence{writeEvidence(t, g.Dir, "docs/qa/evidence/gold-new-004.txt", "new artifact\n", TierHostJVM)}))
	md2, _, rep2 := g.render(t)
	text2 := string(md2)
	if !strings.Contains(text2, newSentinel) {
		t.Fatal("re-rendered report must contain the newly appended ledger sentinel")
	}
	if strings.Contains(text, newSentinel) {
		t.Fatal("previous report must not contain a fact appended later")
	}
	if strings.Contains(text2, "SENTINEL-NEVER-WRITTEN-9c2d") {
		t.Fatal("report must not contain strings that are not in the ledger")
	}
	if rep2.ClaimsTotal != 4 {
		t.Fatalf("claims after append = %d, want 4", rep2.ClaimsTotal)
	}
}

// TestRenderReportEmptyLedger checks the empty-state template renders without
// claim rows and keeps the green hard-failure wording.
func TestRenderReportEmptyLedger(t *testing.T) {
	dir := chdirTemp(t)
	ledgerPath := filepath.Join(dir, "empty.jsonl")
	if err := os.WriteFile(ledgerPath, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadLedger(ledgerPath)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Reconcile(ReconcileOptions{LedgerPath: ledgerPath, BaseDir: dir, Now: fixedClock})
	if err != nil {
		t.Fatal(err)
	}
	md, err := RenderReportFor(loaded, rep)
	if err != nil {
		t.Fatal(err)
	}
	text := string(md)
	if !strings.Contains(text, "Claims): 0") {
		t.Errorf("empty report should show 0 claims:\n%s", text)
	}
	if !strings.Contains(text, "无。所有 verified 声明均挂有存在且哈希一致的一手证据。") {
		t.Error("empty report should render the no-hard-failures sentence")
	}
	if strings.Contains(text, "QA-GOLD") {
		t.Error("empty report must not contain fixture claim ids")
	}
}

// firstLineDiff returns a compact unified-ish hint of the first differing line.
func firstLineDiff(want, got string) string {
	wl := strings.Split(want, "\n")
	gl := strings.Split(got, "\n")
	for i := 0; i < len(wl) || i < len(gl); i++ {
		var w, g string
		if i < len(wl) {
			w = wl[i]
		}
		if i < len(gl) {
			g = gl[i]
		}
		if w != g {
			return strings.Join([]string{
				"first difference at line " + strconv.Itoa(i+1),
				"golden: " + truncate(w, 200),
				"actual: " + truncate(g, 200),
			}, "\n")
		}
	}
	return "length/line-ending difference"
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "...(truncated)"
}
