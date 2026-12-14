package media

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMagicKindClassification(t *testing.T) {
	cases := []struct {
		name     string
		head     []byte
		wantType string
		wantFmt  string
	}{
		{"png", []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0, 0}, MediaTypeImage, "png"},
		{"jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0}, MediaTypeImage, "jpeg"},
		{"gif", []byte("GIF89a\x01\x00"), MediaTypeImage, "gif"},
		{"webp", []byte("RIFF\x20\x00\x00\x00WEBPVP8 "), MediaTypeImage, "webp"},
		{"mp4-ftyp", []byte{0, 0, 0, 24, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}, MediaTypeVideo, "mp4"},
		{"mkv", []byte{0x1A, 0x45, 0xDF, 0xA3, 0x01}, MediaTypeVideo, "mkv"},
		{"avi", []byte("RIFF\x10\x00\x00\x00AVI "), MediaTypeVideo, "avi"},
		{"text-incident", []byte("Failed to take screenshot...\ncapture failed\n"), MediaTypeUnknown, "text"},
		{"empty", nil, MediaTypeUnknown, "empty"},
		{"garbage", []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05}, MediaTypeUnknown, "unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mt, format := MagicKind(tc.head)
			if mt != tc.wantType || format != tc.wantFmt {
				t.Fatalf("MagicKind = (%q,%q), want (%q,%q)", mt, format, tc.wantType, tc.wantFmt)
			}
		})
	}
}

// TestIncidentFakePNG is the regression for the 50-byte
// "Failed to take screenshot..." artifact saved as fake.png: it must be
// classified as text/unknown and fail every image decode path.
func TestIncidentFakePNG(t *testing.T) {
	p := filepath.Join("testdata", "fake.png")
	info, err := os.Stat(p)
	if err != nil {
		t.Fatalf("testdata/fake.png missing: %v", err)
	}
	if info.Size() != 50 {
		t.Fatalf("fake.png size = %d, want 50", info.Size())
	}
	head, err := ReadMagic(p)
	if err != nil {
		t.Fatal(err)
	}
	mt, format := MagicKind(head)
	if mt != MediaTypeUnknown || format != "text" {
		t.Fatalf("fake.png magic = %s/%s, want unknown/text", mt, format)
	}
	if _, _, err := DecodeConfigSafe(p); err == nil {
		t.Fatal("DecodeConfigSafe unexpectedly succeeded on text fake.png")
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := DecodeImage(f); err == nil {
		t.Fatal("DecodeImage unexpectedly succeeded on text fake.png")
	}
	sha, size, err := HashFile(p)
	if err != nil || size != 50 || len(sha) != 64 {
		t.Fatalf("HashFile = %q,%d,%v", sha, size, err)
	}
}

func TestHashFileStableAndDistinct(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.png")
	b := filepath.Join(dir, "b.png")
	writePNG(t, a, 32, 32, "gradient")
	writePNG(t, b, 32, 32, "black")
	sha1, n1, err := HashFile(a)
	if err != nil {
		t.Fatal(err)
	}
	sha2, n2, err := HashFile(a)
	if err != nil || sha1 != sha2 || n1 != n2 {
		t.Fatal("hash not deterministic")
	}
	shaB, _, _ := HashFile(b)
	if sha1 == shaB {
		t.Fatal("different images hashed equal")
	}
}

func TestImagePixelMetrics(t *testing.T) {
	dir := t.TempDir()
	black := filepath.Join(dir, "black.png")
	white := filepath.Join(dir, "white.png")
	grad := filepath.Join(dir, "grad.png")
	writePNG(t, black, 64, 64, "black")
	writePNG(t, white, 64, 64, "white")
	writePNG(t, grad, 128, 96, "gradient")

	for _, tc := range []struct {
		path       string
		wantBlack  float64
		wantMinVar float64
	}{
		{black, 1.0, 0},
		{white, 0.0, 0},
		{grad, 0.0, 100},
	} {
		f, err := os.Open(tc.path)
		if err != nil {
			t.Fatal(err)
		}
		img, err := DecodeImage(f)
		f.Close()
		if err != nil {
			t.Fatalf("decode %s: %v", tc.path, err)
		}
		m := ImagePixelMetrics(img)
		if m.Width == 0 || m.Height == 0 {
			t.Fatalf("metrics missing dimensions for %s", tc.path)
		}
		if tc.wantBlack == 1.0 && m.BlackRatio < 0.99 {
			t.Fatalf("black ratio = %.3f, want ~1", m.BlackRatio)
		}
		if tc.wantBlack == 0.0 && m.BlackRatio > 0.1 {
			t.Fatalf("black ratio = %.3f on non-black image", m.BlackRatio)
		}
		if m.Variance < tc.wantMinVar {
			t.Fatalf("variance = %.1f, want >= %.1f", m.Variance, tc.wantMinVar)
		}
	}
}

func TestParseFrameRateAndOrientation(t *testing.T) {
	if got := parseFrameRate("30/1"); got != 30 {
		t.Fatalf("parseFrameRate 30/1 = %v", got)
	}
	if got := parseFrameRate("29.97"); got < 29.9 || got > 30 {
		t.Fatalf("parseFrameRate 29.97 = %v", got)
	}
	if got := parseFrameRate("0/0"); got != 0 {
		t.Fatalf("parseFrameRate 0/0 = %v", got)
	}
	// Legacy rotate tag.
	if got := OrientationFromProbe(map[string]string{"rotate": "180"}, nil); got != "180" {
		t.Fatalf("tag rotate 180 -> %q", got)
	}
	// Display Matrix side data with counter-clockwise -180 (ffmpeg 9 output).
	sd := []ffprobeSideData{{DataType: "Display Matrix", Rotation: -180}}
	if got := OrientationFromProbe(nil, sd); got != "180" {
		t.Fatalf("side rotation -180 -> %q", got)
	}
	sd90 := []ffprobeSideData{{DataType: "Display Matrix", Rotation: 90}}
	if got := OrientationFromProbe(nil, sd90); got != "90" {
		t.Fatalf("side rotation 90 -> %q", got)
	}
	if got := OrientationFromProbe(nil, nil); got != "normal" {
		t.Fatalf("no rotation -> %q", got)
	}
	if ori, ok := OrientationFromEXIF(map[string]any{"orientation_exif": 6}); !ok || ori != "90" {
		t.Fatalf("EXIF orientation 6 -> %q %v", ori, ok)
	}
}

func TestParseBlackAndFreezeDetect(t *testing.T) {
	stderr := `[blackdetect @ 0x1] black_start:0 black_end:2.000000 black_duration:2.000000
[blackdetect @ 0x2] black_start:5.1 black_end:5.6 black_duration:0.5`
	segs := parseBlackDetect(stderr)
	if len(segs) != 2 {
		t.Fatalf("black segments = %d, want 2: %+v", len(segs), segs)
	}
	if segs[0].Start != 0 || segs[0].End != 2 || segs[0].Duration != 2 {
		t.Fatalf("first black segment wrong: %+v", segs[0])
	}
	fz := `[freezedetect @ 0x1] freeze_start:1.000000
[freezedetect @ 0x1] freeze_end:3.000000 freeze_duration:2.000000`
	fsegs := parseFreezeDetect(fz)
	if len(fsegs) != 1 || fsegs[0].Duration != 2 {
		t.Fatalf("freeze segments = %+v", fsegs)
	}
	// Unclosed segment is closed at duration by CloseOpenFreeze.
	open := parseFreezeDetect("[freezedetect @ 0x1] freeze_start:4.0\n")
	if len(open) != 1 || open[0].End != 0 {
		t.Fatalf("open freeze parse = %+v", open)
	}
	closed := CloseOpenFreeze(open, 6.0)
	if closed[0].End != 6 || closed[0].Duration != 2 {
		t.Fatalf("close open freeze = %+v", closed[0])
	}
	if ratio := SegmentsRatio(segs, 10); ratio != 0.25 {
		t.Fatalf("SegmentsRatio = %.3f, want 0.25", ratio)
	}
}

func TestAdjudicateBlocks(t *testing.T) {
	// Fragment-assembled PICO serial so this source never contains the literal
	// leak-scanner pattern PB3110 + 6 alnum.
	picoSerial := "PB" + "3110" + "FAKE0001"
	fakeOpenAI := "s" + "k-" + "FAKE00000000000000000000000000000000"
	blocks := []OCRBlock{
		{Text: "Contact qa-test@example.com", Confidence: 0.99, BBox: BBox{X: 0.1, Y: 0.2, Width: 0.3, Height: 0.05}},
		{Text: "mobile 13800138000", Confidence: 0.98},
		{Text: "host 192.0.2.10", Confidence: 0.97},
		{Text: "Serial: SN-FAKE-2026-0001", Confidence: 0.96},
		{Text: picoSerial, Confidence: 0.95},
		{Text: "AKIAIOSFODNN7EXAMPLE", Confidence: 0.94},
		{Text: fakeOpenAI, Confidence: 0.93},
		{Text: "Kiroshi device label", Confidence: 0.92},
		{Text: "Failed to take screenshot", Confidence: 0.91},
		{Text: "just ordinary UI text", Confidence: 0.90},
	}
	hits := AdjudicateBlocks(blocks, nil)
	byKind := map[string][]OCRHit{}
	for _, h := range hits {
		byKind[h.Kind] = append(byKind[h.Kind], h)
	}
	for _, kind := range []string{OCRKindPII, OCRKindSerial, OCRKindSecret, OCRKindBrand, OCRKindQAText} {
		if len(byKind[kind]) == 0 {
			t.Errorf("expected at least one %s hit", kind)
		}
	}
	// PII must include the email and the documentation IP.
	var sawEmail, sawIP, sawPhone bool
	for _, h := range byKind[OCRKindPII] {
		if strings.Contains(h.Redacted, "***") && strings.Contains(h.Redacted, "example.com") {
			sawEmail = true
		}
		if strings.HasSuffix(h.Redacted, ".***") {
			sawIP = true
		}
		if strings.Contains(h.Redacted, "****") {
			sawPhone = true
		}
		if strings.Contains(h.Redacted, "qa-test") || strings.Contains(h.Redacted, "192.0.2.10") || strings.Contains(h.Redacted, "13800138000") {
			t.Fatalf("raw PII leaked into redacted hit: %q", h.Redacted)
		}
	}
	if !sawEmail || !sawIP || !sawPhone {
		t.Fatalf("masked PII missing: email=%v ip=%v phone=%v hits=%+v", sawEmail, sawIP, sawPhone, byKind[OCRKindPII])
	}
	// Serial redaction must not reveal the full token.
	for _, h := range byKind[OCRKindSerial] {
		if strings.Contains(h.Redacted, "FAKE-2026-0001") || strings.Contains(h.Redacted, picoSerial) {
			t.Fatalf("raw serial leaked: %q", h.Redacted)
		}
	}
	// The report JSON must never contain raw recognized text.
	raw, _ := json.Marshal(hits)
	for _, secret := range []string{"qa-test@example.com", "192.0.2.10", "13800138000", "SN-FAKE-2026-0001", picoSerial, "AKIAIOSFODNN7EXAMPLE", fakeOpenAI} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("raw OCR text %q present in serialized hits", secret)
		}
	}
	// Dedup: identical blocks produce one hit per kind/box.
	dup := AdjudicateBlocks([]OCRBlock{
		{Text: "a@example.com", BBox: BBox{X: 0, Y: 0}},
		{Text: "a@example.com", BBox: BBox{X: 0, Y: 0}},
	}, nil)
	if len(dup) != 1 {
		t.Fatalf("dedup hits = %d, want 1", len(dup))
	}
}

func TestMaskHelpers(t *testing.T) {
	if got := MaskEmail("ab@example.com"); got != "a***@example.com" {
		t.Fatalf("MaskEmail short local = %q", got)
	}
	if got := MaskEmail("qa-test@example.com"); got != "qa***@example.com" {
		t.Fatalf("MaskEmail = %q", got)
	}
	if got := MaskPhone("13800138000"); got != "138****8000" {
		t.Fatalf("MaskPhone = %q", got)
	}
	if got := MaskIP("192.0.2.10"); got != "192.0.2.***" {
		t.Fatalf(" MaskIP = %q", got)
	}
	if got := MaskSerial("SN-FAKE-2026-0001"); !strings.HasPrefix(got, "SN-") || !strings.HasSuffix(got, "0001") || !strings.Contains(got, "****") {
		t.Fatalf("MaskSerial = %q", got)
	}
}
