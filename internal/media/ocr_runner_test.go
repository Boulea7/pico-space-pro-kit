package media

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// TestSwiftVisionOCRFakeRunner injects a fixed Vision JSON payload through
// cli.FakeRunner and verifies the provider flattens blocks with image tags.
func TestSwiftVisionOCRFakeRunner(t *testing.T) {
	fr := stubToolRunner()
	fr.Binaries["swift"] = "/usr/bin/swift"
	canned := `[
  {"image":"/tmp/ocr-pii.png","blocks":[
    {"text":"qa-test@example.com","confidence":0.99,"bbox":{"x":0.10,"y":0.20,"w":0.40,"h":0.06}},
    {"text":"Serial: SN-FAKE-2026-0001","confidence":0.97,"bbox":{"x":0.10,"y":0.30,"w":0.50,"h":0.06}}
  ]},
  {"image":"/tmp/empty.png","blocks":[],"error":"cannot_load_image"}
]`
	fr.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		if name != "swift" {
			t.Fatalf("unexpected command %s", name)
		}
		if len(args) < 1 || !strings.HasSuffix(args[0], ".swift") {
			t.Fatalf("expected swift <script.swift> ..., got %v", args)
		}
		return cli.CmdResult{Stdout: canned, ExitCode: 0}, nil
	}
	o := NewSwiftVisionOCR(fr)
	if !o.Available(context.Background()) {
		t.Fatal("swift should be advertised available")
	}
	blocks, err := o.Recognize(context.Background(), []string{"/tmp/ocr-pii.png", "/tmp/empty.png"})
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 2 {
		t.Fatalf("blocks = %d, want 2: %+v", len(blocks), blocks)
	}
	if blocks[0].Image != "/tmp/ocr-pii.png" || blocks[0].BBox.Width != 0.40 {
		t.Fatalf("block propagation wrong: %+v", blocks[0])
	}
	hits := AdjudicateBlocks(blocks, nil)
	kinds := map[string]bool{}
	for _, h := range hits {
		kinds[h.Kind] = true
	}
	if !kinds[OCRKindPII] || !kinds[OCRKindSerial] {
		t.Fatalf("expected pii+serial adjudication, got %+v", hits)
	}
}

// TestSwiftVisionOCRUnavailable verifies graceful unavailable reporting when
// swift is not on the runner's PATH.
func TestSwiftVisionOCRUnavailable(t *testing.T) {
	fr := cli.NewFakeRunner() // only adb/pico-cli/ssh advertised
	o := NewSwiftVisionOCR(fr)
	if o.Available(context.Background()) {
		t.Fatal("swift must be unavailable with the default FakeRunner binaries")
	}
	if _, err := o.Recognize(context.Background(), []string{"x.png"}); err == nil {
		t.Fatal("Recognize should fail when swift is missing")
	}
}

// TestRealSwiftVisionFixtures compiles and runs the CoreText fixture generator
// and the embedded Vision helper against synthetic PII/serial images. It only
// runs on macOS with swift present; Linux CI skips it.
func TestRealSwiftVisionFixtures(t *testing.T) {
	swift := swiftAvailable(t)
	dir := t.TempDir()
	gen := filepath.Join("testdata", "make_ocr_fixtures.swift")
	cmd := exec.Command(swift, gen, dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generate OCR fixtures: %v\n%s", err, out)
	}
	piiImg := filepath.Join(dir, "ocr-pii.png")
	secretImg := filepath.Join(dir, "ocr-secret.png")

	o := NewSwiftVisionOCR(cli.OSRunner{})
	if !o.Available(context.Background()) {
		t.Skip("SwiftVisionOCR reports unavailable despite swift on PATH")
	}
	blocks, err := o.Recognize(context.Background(), []string{piiImg, secretImg})
	if err != nil {
		t.Fatalf("Vision OCR helper failed: %v", err)
	}
	if len(blocks) == 0 {
		t.Fatal("Vision returned no blocks from generated fixtures")
	}
	hits := AdjudicateBlocks(blocks, nil)
	kinds := map[string]int{}
	for _, h := range hits {
		kinds[h.Kind]++
		if h.Kind == OCRKindPII || h.Kind == OCRKindSerial || h.Kind == OCRKindSecret {
			if strings.Contains(h.Redacted, "qa-test@example.com") ||
				strings.Contains(h.Redacted, "SN-FAKE-2026-0001") ||
				strings.Contains(h.Redacted, "AKIAIOSFODNN7EXAMPLE") {
				t.Fatalf("raw sensitive text leaked into redacted hit: %+v", h)
			}
		}
	}
	t.Logf("real Vision adjudication kinds: %+v", kinds)
	if kinds[OCRKindPII] == 0 {
		t.Errorf("expected PII hit (fake email/IP) from real Vision OCR")
	}
	if kinds[OCRKindSerial] == 0 {
		t.Errorf("expected serial hit (SN-FAKE-2026-0001) from real Vision OCR")
	}
	if kinds[OCRKindSecret] == 0 {
		t.Errorf("expected secret hit (AWS example key / fragment token) from real Vision OCR")
	}
}
