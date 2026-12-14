package media

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func gateOpts(mutate func(*Options)) Options {
	o := DefaultOptions()
	o.OCRMode = "off"
	if mutate != nil {
		mutate(&o)
	}
	return o
}

// TestGateRealVideoAssertions runs the full gate against offline ffmpeg lavfi
// clips and verifies black/freeze/orientation/frame-delta assertions.
func TestGateRealVideoAssertions(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	fx := makeVideoFixtures(t, dir)
	eng := NewEngine(cli.OSRunner{})

	t.Run("black clip blocks on black ratio", func(t *testing.T) {
		rep, err := RunGate(ctx, eng, []string{fx.Black}, gateOpts(func(o *Options) {
			o.BlackRatioMax = 0.5
		}))
		if err != nil {
			t.Fatal(err)
		}
		f := rep.Files[0]
		if f.MediaType != MediaTypeVideo || !f.Decodable {
			t.Fatalf("black clip report wrong: type=%s decodable=%t", f.MediaType, f.Decodable)
		}
		if len(f.BlackSegments) == 0 {
			t.Fatal("expected black segments from blackdetect")
		}
		if f.BlackRatio <= 0.5 {
			t.Fatalf("black ratio = %.3f, want > 0.5", f.BlackRatio)
		}
		if !hasFailedCheck(f, "black-frame") {
			t.Fatalf("black-frame check should fail: %+v", f.Checks)
		}
		if rep.Summary.BlackFiles != 1 || rep.Gate.Passed {
			t.Fatalf("summary=%+v gate=%+v", rep.Summary, rep.Gate)
		}
	})

	t.Run("testsrc motion clip passes content checks", func(t *testing.T) {
		rep, err := RunGate(ctx, eng, []string{fx.Testsrc}, gateOpts(nil))
		if err != nil {
			t.Fatal(err)
		}
		f := rep.Files[0]
		if f.MeanFrameDelta <= 0 {
			t.Fatalf("expected positive mean frame delta, got %.4f", f.MeanFrameDelta)
		}
		if hasFailedCheck(f, "black-frame") {
			t.Fatalf("testsrc should not fail black check: %+v", f.Checks)
		}
		if hasFailedCheck(f, "freeze-stall") {
			t.Fatalf("testsrc should not fail freeze check: %+v", f.Checks)
		}
		if !rep.Gate.Passed {
			t.Fatalf("testsrc gate should pass (no manifest => advisory): %+v", f.Checks)
		}
		// Empty segment arrays must serialize as [] not null (contract).
		raw, _ := json.Marshal(rep)
		if !strings.Contains(string(raw), `"black_segments":[]`) || !strings.Contains(string(raw), `"freeze_segments":[]`) {
			t.Fatalf("empty segments must encode as []: %s", raw)
		}
	})

	t.Run("freeze clip blocks on long static segment", func(t *testing.T) {
		rep, err := RunGate(ctx, eng, []string{fx.Freeze}, gateOpts(func(o *Options) {
			o.FreezeMinSec = 0.5
		}))
		if err != nil {
			t.Fatal(err)
		}
		f := rep.Files[0]
		if len(f.FreezeSegments) == 0 {
			t.Fatal("expected freeze segments from freezedetect")
		}
		longest := LongestSegment(f.FreezeSegments)
		if longest < 1.5 {
			t.Fatalf("longest freeze = %.2fs, want ~2s static blue segment", longest)
		}
		if !hasFailedCheck(f, "freeze-stall") {
			t.Fatalf("freeze-stall check should fail: %+v", f.Checks)
		}
		if rep.Summary.FreezeFiles != 1 || rep.Gate.Passed {
			t.Fatalf("summary=%+v gate=%+v", rep.Summary, rep.Gate)
		}
	})

	t.Run("rotated clip reports orientation 180", func(t *testing.T) {
		rep, err := RunGate(ctx, eng, []string{fx.Rot180}, gateOpts(nil))
		if err != nil {
			t.Fatal(err)
		}
		f := rep.Files[0]
		if f.Orientation != "180" {
			t.Fatalf("orientation = %q, want 180 (checks=%+v)", f.Orientation, f.Checks)
		}
	})
}

// TestGateManifestLifecycle covers register -> pass -> one-byte mutation ->
// changed block, entirely through the library API.
func TestGateManifestLifecycle(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	png := filepath.Join(dir, "evidence.png")
	writePNG(t, png, 96, 64, "gradient")
	mp := filepath.Join(dir, "media-manifest.json")
	eng := &Engine{Runner: stubToolRunner(), BrandLexicon: defaultBrandLexicon}

	opts := gateOpts(func(o *Options) { o.ManifestPath = mp })

	// No manifest yet: new file is advisory locally -> gate passes.
	rep, err := RunGate(ctx, eng, []string{png}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Files[0].ManifestStatus != ManifestNew || !rep.Gate.Passed {
		t.Fatalf("initial run: status=%s passed=%t", rep.Files[0].ManifestStatus, rep.Gate.Passed)
	}

	// Register the reviewed hash atomically.
	m := NewManifest()
	if _, err := m.RegisterFiles([]string{png}, "ci-bot", "2026-12-05", "thesis-evidence", "approved"); err != nil {
		t.Fatal(err)
	}
	if err := m.SaveAtomic(mp); err != nil {
		t.Fatal(err)
	}

	// Registered -> gate passes.
	rep, err = RunGate(ctx, eng, []string{png}, opts)
	if err != nil {
		t.Fatal(err)
	}
	f := rep.Files[0]
	if f.ManifestStatus != ManifestRegistered || !rep.Gate.Passed {
		t.Fatalf("registered run: status=%s passed=%t checks=%+v", f.ManifestStatus, rep.Gate.Passed, f.Checks)
	}

	// Append one byte at the same path (PNG still decodes) -> changed block.
	af, err := openFileAppend(png)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := af.WriteString("Z"); err != nil {
		t.Fatal(err)
	}
	af.Close()
	rep, err = RunGate(ctx, eng, []string{png}, opts)
	if err != nil {
		t.Fatal(err)
	}
	f = rep.Files[0]
	if f.ManifestStatus != ManifestChanged {
		t.Fatalf("mutated run status = %q, want changed", f.ManifestStatus)
	}
	if !hasFailedCheck(f, "manifest-changed") || rep.Gate.Passed {
		t.Fatalf("changed file must block: gate=%+v checks=%+v", rep.Gate, f.Checks)
	}
	if rep.Summary.Changed != 1 || rep.Summary.Blocking != 1 {
		t.Fatalf("summary = %+v", rep.Summary)
	}
}

// TestGateCIUnregisteredAndAllowlist verifies --ci enforcement and the
// allowlist exemption.
func TestGateCIUnregisteredAndAllowlist(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	png := filepath.Join(dir, "store-shot.png")
	writePNG(t, png, 64, 64, "gradient")
	sha, _, _ := HashFile(png)
	eng := &Engine{Runner: stubToolRunner(), BrandLexicon: defaultBrandLexicon}

	ciOpts := gateOpts(func(o *Options) { o.CI = true })
	rep, err := RunGate(ctx, eng, []string{png}, ciOpts)
	if err != nil {
		t.Fatal(err)
	}
	f := rep.Files[0]
	if !hasFailedCheck(f, "manifest-unregistered") || rep.Gate.Passed || rep.Summary.Unregistered != 1 {
		t.Fatalf("CI unregistered must block: gate=%+v summary=%+v checks=%+v", rep.Gate, rep.Summary, f.Checks)
	}

	// Allowlist by sha exempts the file even in CI.
	al := filepath.Join(dir, "allow.txt")
	if err := writeFile(al, sha+"\n"); err != nil {
		t.Fatal(err)
	}
	alOpts := gateOpts(func(o *Options) { o.CI = true; o.AllowlistPath = al })
	rep, err = RunGate(ctx, eng, []string{png}, alOpts)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Gate.Passed {
		t.Fatalf("allowlisted file should pass CI: %+v", rep.Files[0].Checks)
	}
}

// TestGateIdenticalBeforeAfterPair is the core evidence-fraud regression.
func TestGateIdenticalBeforeAfterPair(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	before := filepath.Join(dir, "shot-before-fix.png")
	after := filepath.Join(dir, "shot-after-fix.png")
	writePNG(t, before, 80, 60, "gradient")
	copyFile(t, before, after)

	eng := &Engine{Runner: stubToolRunner(), BrandLexicon: defaultBrandLexicon}
	rep, err := RunGate(ctx, eng, []string{before, after}, gateOpts(nil))
	if err != nil {
		t.Fatal(err)
	}
	if rep.Summary.Pairs != 1 || rep.Gate.Passed {
		t.Fatalf("pair gate: summary=%+v gate=%+v", rep.Summary, rep.Gate)
	}
	for _, f := range rep.Files {
		if f.ManifestStatus != ManifestIdenticalPair {
			t.Fatalf("%s status = %q, want identical_pair", f.Path, f.ManifestStatus)
		}
		if f.PairedWith == "" || !hasFailedCheck(f, "identical-pair") {
			t.Fatalf("%s missing pair linkage/check: paired=%q checks=%+v", f.Path, f.PairedWith, f.Checks)
		}
	}
	// The report JSON must carry the contract shape.
	raw, _ := json.Marshal(rep)
	var shape map[string]any
	if err := json.Unmarshal(raw, &shape); err != nil {
		t.Fatal(err)
	}
	data := shape // RunGate report itself is the data payload at package level
	if _, ok := data["files"]; !ok {
		t.Fatal("report JSON missing files")
	}
	if _, ok := data["gate"]; !ok {
		t.Fatal("report JSON missing gate")
	}
}

// TestGateOCRFakeAdjudication verifies OCR hits flow into blocking checks and
// the serialized report never contains raw recognized text.
func TestGateOCRFakeAdjudication(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	img := filepath.Join(dir, "label.png")
	writePNG(t, img, 120, 60, "gradient")
	rawEmail := "qa-test@example.com"
	fake := &fakeOCR{
		avail: true,
		blocks: []OCRBlock{{
			Text:       "device label " + rawEmail + " SN-FAKE-2026-0001",
			Confidence: 0.99,
			BBox:       BBox{X: 0.05, Y: 0.1, Width: 0.8, Height: 0.1},
			Image:      img,
		}},
	}
	eng := &Engine{Runner: stubToolRunner(), OCR: fake, BrandLexicon: defaultBrandLexicon}
	opts := DefaultOptions()
	opts.OCRMode = "auto"

	rep, err := RunGate(ctx, eng, []string{img}, opts)
	if err != nil {
		t.Fatal(err)
	}
	f := rep.Files[0]
	if len(f.OCRHits) < 2 {
		t.Fatalf("expected pii+serial hits, got %+v", f.OCRHits)
	}
	kinds := map[string]bool{}
	for _, h := range f.OCRHits {
		kinds[h.Kind] = true
	}
	if !kinds[OCRKindPII] || !kinds[OCRKindSerial] {
		t.Fatalf("kinds = %+v", kinds)
	}
	if !hasFailedCheck(f, "ocr-pii") || !hasFailedCheck(f, "ocr-serial") {
		t.Fatalf("OCR blocking checks missing: %+v", f.Checks)
	}
	if rep.Gate.Passed {
		t.Fatal("OCR secret/PII/serial must block the gate")
	}
	raw, _ := json.Marshal(rep)
	if strings.Contains(string(raw), rawEmail) || strings.Contains(string(raw), "SN-FAKE-2026-0001") {
		t.Fatalf("raw OCR text leaked into gate JSON: %s", raw)
	}
	if len(fake.calls) != 1 || len(fake.calls[0]) != 1 || fake.calls[0][0] != img {
		t.Fatalf("OCR provider calls = %+v", fake.calls)
	}
}

// TestGateUnknownTextFileIsDecodableFailure covers the fake.png incident
// artifact through the gate report (CLI maps this to exit 3).
func TestGateUnknownTextFile(t *testing.T) {
	ctx := context.Background()
	eng := &Engine{Runner: stubToolRunner(), BrandLexicon: defaultBrandLexicon}
	rep, err := RunGate(ctx, eng, []string{filepath.Join("testdata", "fake.png")}, gateOpts(nil))
	if err != nil {
		t.Fatal(err)
	}
	f := rep.Files[0]
	if f.MediaType != MediaTypeUnknown || f.Decodable {
		t.Fatalf("fake.png should be unknown/undecodable: %+v", f)
	}
	if !hasFailedCheck(f, "media-decodable") || f.Verdict != VerdictFail {
		t.Fatalf("fake.png must fail decode check/verdict: %+v", f.Checks)
	}
}
