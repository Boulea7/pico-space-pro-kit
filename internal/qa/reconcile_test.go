package qa

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// setupReconcileWorkspace creates a temp root and ledger path. Evidence files are
// written beneath root and recorded as repo-relative paths with BaseDir=root,
// which is the portable form the ledger policy requires.
func setupReconcileWorkspace(t *testing.T) (root, ledgerPath string) {
	t.Helper()
	root = t.TempDir()
	ledgerPath = filepath.Join(root, "docs", "qa", "ledger.jsonl")
	return root, ledgerPath
}

// writeEvidence writes root/<rel> and returns the relative ref plus hashed entry.
func writeEvidence(t *testing.T, root, rel, content, tier string) Evidence {
	t.Helper()
	writeTestFile(t, filepath.Join(root, rel), content)
	return mustBuildEvidence(t, rel, tier, root)
}

func reconcileWith(t *testing.T, ledgerPath, root string, opts func(*ReconcileOptions)) *ReconcileReport {
	t.Helper()
	o := ReconcileOptions{LedgerPath: ledgerPath, BaseDir: root, Now: fixedClock}
	if opts != nil {
		opts(&o)
	}
	rep, err := Reconcile(o)
	if err != nil {
		t.Fatalf("Reconcile returned unexpected error: %v", err)
	}
	return rep
}

func TestReconcileNormalPass(t *testing.T) {
	root, ledgerPath := setupReconcileWorkspace(t)
	ev1 := writeEvidence(t, root, "docs/qa/evidence/shot-001.bin", "device-capture bytes\n", TierDeviceCapture)
	ev2 := writeEvidence(t, root, "docs/qa/evidence/receiver-002.txt", "receiver confirm bytes\n", TierReceiverConfirm)

	appendEventFixed(t, ledgerPath, claimEvent("QA-OK-1", "P-001", 1, fixedHeadA,
		StatusVerified, TierDeviceCapture, "normal pass claim with two primary artifacts", "qa-agent",
		[]Evidence{ev1, ev2}))
	appendEventFixed(t, ledgerPath, claimEvent("QA-WARN-1", "P-002", 1, fixedHeadA,
		StatusWarn, TierHostJVM, "warn claim with host artifact", "qa-reviewer",
		[]Evidence{writeEvidence(t, root, "docs/qa/evidence/jvm-003.txt", "jvm output\n", TierHostJVM)}))
	appendEventFixed(t, ledgerPath, claimEvent("QA-UNV-1", "P-003", 0, "",
		StatusUnverified, TierBrowserFixture, "unverified claim without evidence yet", "qa-agent", nil))

	// Synthetic matrix: P-001 and P-002 covered, P-009 unmapped.
	matrixPath := filepath.Join(root, "docs", "qa", "matrix.json")
	matrixInput := filepath.Join(root, "prompts.jsonl")
	writeTestFile(t, matrixInput,
		"{\"id\":\"P-001\",\"prompt\":\"capture\",\"acceptance\":[\"a\"]}\n"+
			"{\"id\":\"P-002\",\"prompt\":\"jvm\",\"acceptance\":[\"b\"]}\n"+
			"{\"id\":\"P-009\",\"prompt\":\"future\",\"acceptance\":[\"c\"]}\n")
	if _, _, err := ImportMatrix(matrixInput, matrixPath, false, fixedClock); err != nil {
		t.Fatal(err)
	}

	rep := reconcileWith(t, ledgerPath, root, func(o *ReconcileOptions) { o.MatrixPath = matrixPath })

	if rep.Verdict != VerdictReconciled {
		t.Fatalf("verdict = %q, want reconciled; hard=%v", rep.Verdict, rep.HardFailures)
	}
	if rep.ClaimsTotal != 3 || rep.Events != 3 {
		t.Fatalf("counts events=%d claims=%d", rep.Events, rep.ClaimsTotal)
	}
	if rep.ByStatus[StatusVerified] != 1 || rep.ByStatus[StatusWarn] != 1 || rep.ByStatus[StatusUnverified] != 1 {
		t.Fatalf("by_status wrong: %+v", rep.ByStatus)
	}
	if rep.Matrix.Prompts != 3 || rep.Matrix.Covered != 2 || rep.Matrix.Unmapped != 1 {
		t.Fatalf("matrix coverage wrong: %+v", rep.Matrix)
	}
	if len(rep.Matrix.UnmappedRefs) != 1 || rep.Matrix.UnmappedRefs[0] != "P-009" {
		t.Fatalf("unmapped refs wrong: %v", rep.Matrix.UnmappedRefs)
	}
	if len(rep.Matrix.OrphanRefs) != 1 || rep.Matrix.OrphanRefs[0] != "P-003" {
		t.Fatalf("orphan refs wrong: %v", rep.Matrix.OrphanRefs)
	}

	ok := checkFor(t, rep, "QA-OK-1")
	if !ok.OK || len(ok.Issues) != 0 {
		t.Fatalf("QA-OK-1 should be clean, got %+v", ok)
	}
	for _, l := range rep.Links {
		if !l.Exists || !l.SHAMatch || l.Volatile {
			t.Fatalf("expected healthy link %+v", l)
		}
	}
	if len(rep.HardFailures) != 0 {
		t.Fatalf("unexpected hard failures: %v", rep.HardFailures)
	}
}

func TestReconcileTamperedBytesHashMismatch(t *testing.T) {
	root, ledgerPath := setupReconcileWorkspace(t)
	rel := "docs/qa/evidence/shot-tamper.bin"
	ev := writeEvidence(t, root, rel, "original bytes\n", TierDeviceCapture)
	appendEventFixed(t, ledgerPath, claimEvent("QA-TAMPER", "P-001", 1, fixedHeadA,
		StatusVerified, TierDeviceCapture, "claim whose evidence is later tampered", "qa-agent", []Evidence{ev}))

	// Tamper the artifact after the claim recorded its SHA-256.
	if err := os.WriteFile(filepath.Join(root, rel), []byte("tampered bytes after claim\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rep := reconcileWith(t, ledgerPath, root, nil)
	if rep.Verdict != VerdictContradiction {
		t.Fatalf("verdict = %q, want contradiction", rep.Verdict)
	}
	ch := checkFor(t, rep, "QA-TAMPER")
	if !issueSet(ch)[IssueHashMismatch] {
		t.Fatalf("issues %v must contain hash_mismatch", ch.Issues)
	}
	if ch.OK {
		t.Fatal("check must not be OK")
	}
	var link *Link
	for i := range rep.Links {
		if rep.Links[i].Ref == "QA-TAMPER" {
			link = &rep.Links[i]
		}
	}
	if link == nil || !link.Exists || link.SHAMatch {
		t.Fatalf("tampered link should exist but sha_match=false: %+v", link)
	}
	foundHard := false
	for _, h := range rep.HardFailures {
		if strings.Contains(h, IssueHashMismatch) {
			foundHard = true
		}
	}
	if !foundHard {
		t.Fatalf("hard failures %v must include hash_mismatch", rep.HardFailures)
	}
}

func TestReconcileDeletedFileFileMissing(t *testing.T) {
	root, ledgerPath := setupReconcileWorkspace(t)
	rel := "docs/qa/evidence/shot-deleted.bin"
	ev := writeEvidence(t, root, rel, "will be deleted\n", TierDeviceCapture)
	appendEventFixed(t, ledgerPath, claimEvent("QA-DELETE", "P-001", 1, fixedHeadA,
		StatusVerified, TierDeviceCapture, "claim whose evidence is removed", "qa-agent", []Evidence{ev}))

	if err := os.Remove(filepath.Join(root, rel)); err != nil {
		t.Fatal(err)
	}

	rep := reconcileWith(t, ledgerPath, root, nil)
	if rep.Verdict != VerdictContradiction {
		t.Fatalf("verdict = %q, want contradiction", rep.Verdict)
	}
	ch := checkFor(t, rep, "QA-DELETE")
	if !issueSet(ch)[IssueFileMissing] {
		t.Fatalf("issues %v must contain file_missing", ch.Issues)
	}
	link := rep.Links[0]
	if link.Exists || link.SHAMatch {
		t.Fatalf("deleted link must be exists=false sha_match=false: %+v", link)
	}
}

func TestReconcileVerifiedWithoutPrimaryEvidence(t *testing.T) {
	root, ledgerPath := setupReconcileWorkspace(t)

	t.Run("no evidence attached", func(t *testing.T) {
		appendEventFixed(t, ledgerPath, claimEvent("QA-NONE", "P-001", 1, fixedHeadA,
			StatusVerified, TierDeviceCapture, "completed wording with no evidence", "qa-agent", nil))
		rep := reconcileWith(t, ledgerPath, root, nil)
		if rep.Verdict != VerdictContradiction {
			t.Fatalf("verdict = %q, want contradiction", rep.Verdict)
		}
		ch := checkFor(t, rep, "QA-NONE")
		is := issueSet(ch)
		if !is[IssueMissingEvidence] || !is[IssueDoneWithoutPrimary] {
			t.Fatalf("issues %v must contain missing_evidence and done_without_primary_evidence", ch.Issues)
		}
	})

	t.Run("evidence with invalid tier", func(t *testing.T) {
		rel := "docs/qa/evidence/odd.txt"
		writeTestFile(t, filepath.Join(root, rel), "second-hand note\n")
		bad := Evidence{Path: rel, SHA256: bytesSHA256Hex([]byte("second-hand note\n")), Bytes: 17, Tier: "hearsay"}
		appendEventFixed(t, ledgerPath, claimEvent("QA-BADTIER", "P-002", 1, fixedHeadA,
			StatusVerified, "device-capture", "verified claim with non-primary tier", "qa-agent", []Evidence{bad}))
		rep := reconcileWith(t, ledgerPath, root, nil)
		ch := checkFor(t, rep, "QA-BADTIER")
		is := issueSet(ch)
		if !is[IssueBadTier] || !is[IssueDoneWithoutPrimary] {
			t.Fatalf("issues %v must contain bad_tier and done_without_primary_evidence", ch.Issues)
		}
		if rep.Verdict != VerdictContradiction {
			t.Fatalf("verdict = %q, want contradiction", rep.Verdict)
		}
	})
}

func TestReconcileVolatileTmpPath(t *testing.T) {
	root, ledgerPath := setupReconcileWorkspace(t)

	// Create a real artifact under /tmp so existence/hash pass and volatility is
	// the sole failing rule. The directory is created and removed by this test.
	tmpDir, err := os.MkdirTemp("/tmp", "qa-ledger-volatile-test-*")
	if err != nil {
		t.Skipf("cannot create /tmp fixture: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(tmpDir) })
	volatileFile := filepath.Join(tmpDir, "capture.bin")
	content := []byte("volatile tmp capture\n")
	if err := os.WriteFile(volatileFile, content, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := bytesSHA256Hex(content)
	ev := Evidence{Path: volatileFile, SHA256: sum, Bytes: int64(len(content)), Tier: TierDeviceCapture}
	appendEventFixed(t, ledgerPath, claimEvent("QA-VOL", "P-001", 1, fixedHeadA,
		StatusVerified, TierDeviceCapture, "claim backed by a /tmp path", "qa-agent", []Evidence{ev}))

	rep := reconcileWith(t, ledgerPath, root, nil)
	if rep.Verdict != VerdictContradiction {
		t.Fatalf("verdict = %q, want contradiction", rep.Verdict)
	}
	ch := checkFor(t, rep, "QA-VOL")
	if !issueSet(ch)[IssueVolatilePath] {
		t.Fatalf("issues %v must contain volatile_path", ch.Issues)
	}
	if len(rep.Links) != 1 || !rep.Links[0].Volatile {
		t.Fatalf("link must be flagged volatile: %+v", rep.Links)
	}
	// The file itself is healthy; only the path policy fails.
	if !rep.Links[0].Exists || !rep.Links[0].SHAMatch {
		t.Fatalf("tmp artifact should exist and hash-match: %+v", rep.Links[0])
	}

	// An explicit reviewed whitelist prefix exempts the path and restores green.
	repWhitelisted := reconcileWith(t, ledgerPath, root, func(o *ReconcileOptions) {
		o.AllowVolatile = []string{tmpDir}
	})
	if repWhitelisted.Verdict != VerdictReconciled {
		t.Fatalf("whitelisted verdict = %q, want reconciled; hard=%v",
			repWhitelisted.Verdict, repWhitelisted.HardFailures)
	}
	if repWhitelisted.Links[0].Volatile {
		t.Fatal("whitelisted link must not be volatile")
	}
}

func TestClassifyPathPolicy(t *testing.T) {
	cases := []struct {
		ref      string
		volatile bool
	}{
		{"/tmp/qa/x.bin", true},
		{"/private/tmp/qa/x.bin", true},
		{"/var/folders/ab/cd/T/x.png", true},
		{"/private/var/folders/ab/cd/T/x.png", true},
		{"~/Downloads/shot.png", true},
		{"/Users/some-developer/Developer/kit/docs/qa/e.png", true},
		{"docs/qa/evidence/shot.png", false},
		{"evidence/shot.png", false},
		{"/tmp2/not-tmp-prefix", false}, // separator boundary: /tmp2 is not /tmp
		{"", false},
	}
	for _, tc := range cases {
		got, _ := ClassifyPath(tc.ref, nil)
		if got != tc.volatile {
			t.Errorf("ClassifyPath(%q) volatile = %v, want %v", tc.ref, got, tc.volatile)
		}
	}

	// Whitelist prefix overrides the policy.
	got, _ := ClassifyPath("/var/folders/ab/cd/T/qa/x.bin", []string{"/var/folders/ab/cd/T/qa"})
	if got {
		t.Error("whitelisted prefix should be non-volatile")
	}
}

func TestReconcileStrictWarnAndHeadDrift(t *testing.T) {
	root, ledgerPath := setupReconcileWorkspace(t)
	ev := writeEvidence(t, root, "docs/qa/evidence/warn.txt", "warn artifact\n", TierHostJVM)
	appendEventFixed(t, ledgerPath, claimEvent("QA-WARN", "P-001", 1, fixedHeadA,
		StatusWarn, TierHostJVM, "warn claim", "qa-agent", []Evidence{ev}))

	// Non-strict: warn is visible but not a hard failure.
	rep := reconcileWith(t, ledgerPath, root, nil)
	if rep.Verdict != VerdictReconciled {
		t.Fatalf("non-strict verdict = %q, want reconciled", rep.Verdict)
	}
	if ch := checkFor(t, rep, "QA-WARN"); !ch.OK {
		t.Fatalf("warn check should be clean without --strict: %+v", ch)
	}

	// Strict: warn counts as failure.
	repStrict := reconcileWith(t, ledgerPath, root, func(o *ReconcileOptions) { o.Strict = true })
	if repStrict.Verdict != VerdictContradiction {
		t.Fatalf("strict verdict = %q, want contradiction", repStrict.Verdict)
	}
	if !issueSet(checkFor(t, repStrict, "QA-WARN"))[IssueStrictWarnFailure] {
		t.Fatal("strict check must carry strict_warn_failure")
	}

	// Head drift is advisory only.
	repDrift := reconcileWith(t, ledgerPath, root, func(o *ReconcileOptions) { o.CurrentHeadSHA = fixedHeadB })
	if repDrift.Verdict != VerdictReconciled {
		t.Fatalf("drift alone must not contradict, got %q hard=%v", repDrift.Verdict, repDrift.HardFailures)
	}
	if !issueSet(checkFor(t, repDrift, "QA-WARN"))[IssueHeadSHADrift] {
		t.Fatal("drifting head must add head_sha_drift issue")
	}

	if !HeadSHAsMatch(fixedHeadA, fixedHeadA[:12]) {
		t.Error("short prefix of recorded SHA should match full current SHA")
	}
	if HeadSHAsMatch(fixedHeadA, fixedHeadB) {
		t.Error("different SHAs must not match")
	}
}

func TestReconcileMissingAndUnreadableLedger(t *testing.T) {
	root := t.TempDir()
	missing := filepath.Join(root, "absent", "ledger.jsonl")
	_, err := Reconcile(ReconcileOptions{LedgerPath: missing, BaseDir: root, Now: fixedClock})
	var ue *UnreadableError
	if !errors.As(err, &ue) {
		t.Fatalf("missing ledger should map to *UnreadableError for reconcile, got %v", err)
	}

	blocker := filepath.Join(root, "blocker-file")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(blocker, "ledger.jsonl")
	_, err = Reconcile(ReconcileOptions{LedgerPath: bad, BaseDir: root, Now: fixedClock})
	if !errors.As(err, &ue) {
		t.Fatalf("unreadable ledger should be *UnreadableError, got %v", err)
	}
}
