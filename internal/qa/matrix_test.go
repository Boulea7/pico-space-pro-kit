package qa

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestImportMatrixJSONLAndCoverage(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "prompts.jsonl")
	content := "" +
		`{"id":"P-001","prompt":"Capture a headset screenshot","acceptance":["png exists","hash recorded"],"round":1}` + "\n" +
		`{"id":"P-002","ref":"ALIAS-2","prompt":"Run host JVM tests","acceptance":["go test passes"],"round":1}` + "\n" +
		`{"id":"P-003","prompt":"Offline DSP inference","acceptance":["output tensor"],"round":2}` + "\n"
	writeTestFile(t, input, content)
	out := filepath.Join(dir, "docs", "qa", "matrix.json")

	mf, res, err := ImportMatrix(input, out, false, fixedClock)
	if err != nil {
		t.Fatalf("ImportMatrix: %v", err)
	}
	if res.Prompts != 3 || res.Duplicates != 0 {
		t.Fatalf("result prompts=%d dupes=%d", res.Prompts, res.Duplicates)
	}
	if len(mf.Prompts) != 3 || mf.SchemaVersion != LedgerSchemaVersion {
		t.Fatalf("normalized matrix wrong: %+v", mf)
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatalf("matrix output not written: %v", err)
	}
	loaded, err := LoadMatrix(out)
	if err != nil {
		t.Fatalf("LoadMatrix: %v", err)
	}

	claims := []*Claim{
		{ID: "C1", PromptRef: "P-001"},
		{ID: "C2", PromptRef: "ALIAS-2"}, // alias ref on P-002 must cover it
		{ID: "C3", PromptRef: "P-ORPHAN"},
	}
	cov := loaded.Coverage(claims)
	if cov.Prompts != 3 || cov.Covered != 2 || cov.Unmapped != 1 {
		t.Fatalf("coverage = %+v, want prompts=3 covered=2 unmapped=1", cov)
	}
	if len(cov.UnmappedRefs) != 1 || cov.UnmappedRefs[0] != "P-003" {
		t.Fatalf("unmapped refs = %v, want [P-003]", cov.UnmappedRefs)
	}
	if len(cov.OrphanRefs) != 1 || cov.OrphanRefs[0] != "P-ORPHAN" {
		t.Fatalf("orphan refs = %v", cov.OrphanRefs)
	}
}

func TestImportMatrixDirectoryDedupAndWrappers(t *testing.T) {
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "prompts-dir")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// JSONL with P-1 and P-2.
	writeTestFile(t, filepath.Join(srcDir, "a.jsonl"),
		"{\"id\":\"P-1\",\"prompt\":\"one\"}\n{\"id\":\"P-2\",\"prompt\":\"two\"}\n")
	// JSON array with duplicate P-2 and new P-3.
	writeTestFile(t, filepath.Join(srcDir, "b.json"),
		`[{"id":"P-2","prompt":"two restated"},{"id":"P-3","prompt":"three"}]`)
	// Wrapper object with prompts array P-4.
	writeTestFile(t, filepath.Join(srcDir, "c.json"),
		`{"prompts":[{"id":"P-4","prompt":"four"}]}`)
	// A non-matrix file must be ignored by the directory walk.
	writeTestFile(t, filepath.Join(srcDir, "notes.txt"), "not a matrix\n")

	out := filepath.Join(dir, "matrix.json")
	mf, res, err := ImportMatrix(srcDir, out, false, fixedClock)
	if err != nil {
		t.Fatalf("ImportMatrix dir: %v", err)
	}
	if res.Prompts != 4 {
		t.Fatalf("prompts = %d, want 4 (dedup by id)", res.Prompts)
	}
	if res.Duplicates != 1 {
		t.Fatalf("duplicates = %d, want 1", res.Duplicates)
	}
	if len(res.Sources) != 3 {
		t.Fatalf("sources = %d, want 3 matrix files: %v", len(res.Sources), res.Sources)
	}
	ids := map[string]bool{}
	for _, p := range mf.Prompts {
		ids[p.ID] = true
		if p.Source == "" {
			t.Fatalf("prompt %s missing source", p.ID)
		}
	}
	for _, want := range []string{"P-1", "P-2", "P-3", "P-4"} {
		if !ids[want] {
			t.Fatalf("missing normalized prompt %s", want)
		}
	}
	// Later source wins for the duplicate: b.json restates P-2.
	for _, p := range mf.Prompts {
		if p.ID == "P-2" && p.Prompt != "two restated" {
			t.Fatalf("duplicate resolution should let later source win, got %q", p.Prompt)
		}
	}
}

func TestImportMatrixDryRunWritesNothing(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "p.jsonl")
	writeTestFile(t, input, "{\"id\":\"P-1\",\"prompt\":\"x\"}\n")
	out := filepath.Join(dir, "should-not-exist", "matrix.json")

	mf, res, err := ImportMatrix(input, out, true, fixedClock)
	if err != nil {
		t.Fatal(err)
	}
	if !res.DryRun || mf == nil || len(mf.Prompts) != 1 {
		t.Fatalf("dry-run result wrong: mf=%v res=%+v", mf != nil, res)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("dry-run must not write output, stat err=%v", err)
	}
}

func TestImportMatrixErrors(t *testing.T) {
	dir := t.TempDir()

	_, _, err := ImportMatrix(filepath.Join(dir, "missing.jsonl"), filepath.Join(dir, "m.json"), false, fixedClock)
	var mi *MatrixInputError
	if !errors.As(err, &mi) {
		t.Fatalf("missing input should be *MatrixInputError, got %v", err)
	}

	bad := filepath.Join(dir, "bad.jsonl")
	writeTestFile(t, bad, "{not valid json}\n")
	_, _, err = ImportMatrix(bad, filepath.Join(dir, "m.json"), false, fixedClock)
	if !errors.As(err, &mi) {
		t.Fatalf("malformed JSONL should be *MatrixInputError, got %v", err)
	}

	missingID := filepath.Join(dir, "noid.jsonl")
	writeTestFile(t, missingID, "{\"prompt\":\"no id here\"}\n")
	_, _, err = ImportMatrix(missingID, filepath.Join(dir, "m.json"), false, fixedClock)
	if !errors.As(err, &mi) {
		t.Fatalf("record without id should be *MatrixInputError, got %v", err)
	}
}

func TestLoadMatrixMissingIsEmpty(t *testing.T) {
	mf, err := LoadMatrix(filepath.Join(t.TempDir(), "no-matrix.json"))
	if err != nil {
		t.Fatalf("missing matrix should load as empty, got %v", err)
	}
	if len(mf.Prompts) != 0 {
		t.Fatalf("expected empty matrix, got %d prompts", len(mf.Prompts))
	}
	cov := mf.Coverage([]*Claim{{ID: "c", PromptRef: "P-1"}})
	if cov.Prompts != 0 || cov.Covered != 0 || cov.Unmapped != 0 {
		t.Fatalf("empty matrix coverage wrong: %+v", cov)
	}
}
