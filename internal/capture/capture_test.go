package capture

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateBytesTable(t *testing.T) {
	// Fixtures live in testdata/; the sentinel is the byte-identical 50-byte
	// artifact recovered from the 2026-12-05 15-repo incident (sha256
	// 9db9aa8d…41035f, all twelve collected "PNGs" were identical).
	cases := []struct {
		name           string
		fixture        string // relative to testdata; empty for inline
		inline         []byte
		opts           Options
		wantValid      bool
		wantMagic      bool
		wantSentinel   bool
		wantCode       string
		wantWidth      int
		wantHeight     int
		wantVarianceGt float64
	}{
		{
			name:         "real 50-byte device sentinel",
			fixture:      "sentinel-50b.png",
			opts:         DefaultOptions(),
			wantValid:    false,
			wantMagic:    false,
			wantSentinel: true,
			wantCode:     ErrorCodeSentinel,
		},
		{
			name:         "canonical prose sentinel without duplicate take",
			fixture:      "sentinel-prose-variant.txt",
			opts:         DefaultOptions(),
			wantValid:    false,
			wantMagic:    false,
			wantSentinel: true,
			wantCode:     ErrorCodeSentinel,
		},
		{
			name:       "valid 1x1 PNG",
			fixture:    "pixel-1x1.png",
			opts:       DefaultOptions(),
			wantValid:  true,
			wantMagic:  true,
			wantWidth:  1,
			wantHeight: 1,
		},
		{
			name:           "valid 32x24 gradient PNG with variance",
			fixture:        "pixel-32x24.png",
			opts:           DefaultOptions(),
			wantValid:      true,
			wantMagic:      true,
			wantWidth:      32,
			wantHeight:     24,
			wantVarianceGt: 0.001,
		},
		{
			name:       "valid 1920x1080 PNG dimensions",
			fixture:    "pixel-1920x1080.png",
			opts:       DefaultOptions(),
			wantValid:  true,
			wantMagic:  true,
			wantWidth:  1920,
			wantHeight: 1080,
		},
		{
			name:      "truncated mid-IHDR PNG",
			fixture:   "truncated.png",
			opts:      DefaultOptions(),
			wantValid: false,
			wantMagic: true,
			wantCode:  ErrorCodeInvalid,
		},
		{
			name:      "complete IHDR but no IDAT fails strict decode",
			fixture:   "truncated-after-ihdr.png",
			opts:      DefaultOptions(),
			wantValid: false,
			wantMagic: true,
			wantCode:  ErrorCodeInvalid,
		},
		{
			name:       "complete IHDR accepted by header-only options",
			fixture:    "truncated-after-ihdr.png",
			opts:       LenientHeaderOptions(),
			wantValid:  true,
			wantMagic:  true,
			wantWidth:  32,
			wantHeight: 24,
		},
		{
			name:      "JPEG bytes renamed to .png",
			fixture:   "jpeg-renamed.png",
			opts:      DefaultOptions(),
			wantValid: false,
			wantMagic: false,
			wantCode:  ErrorCodeInvalid,
		},
		{
			name:      "empty artifact",
			inline:    []byte{},
			opts:      DefaultOptions(),
			wantValid: false,
			wantCode:  ErrorCodeInvalid,
		},
		{
			name:      "random binary with PNG-ish prefix only",
			inline:    append(append([]byte{}, PNGSignature...), 0, 0, 0, 0),
			opts:      DefaultOptions(),
			wantValid: false,
			wantMagic: true,
			wantCode:  ErrorCodeInvalid,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var data []byte
			if tc.fixture != "" {
				b, err := os.ReadFile(filepath.Join("testdata", tc.fixture))
				if err != nil {
					t.Fatalf("read fixture %s: %v", tc.fixture, err)
				}
				data = b
			} else {
				data = tc.inline
			}

			r := ValidateBytes(data, tc.opts)
			if r.ValidPNG != tc.wantValid {
				t.Errorf("ValidPNG=%v want %v (code=%s msg=%s)", r.ValidPNG, tc.wantValid, r.ErrorCode, r.Message)
			}
			if r.MagicOK != tc.wantMagic {
				t.Errorf("MagicOK=%v want %v", r.MagicOK, tc.wantMagic)
			}
			if r.Sentinel != tc.wantSentinel {
				t.Errorf("Sentinel=%v want %v", r.Sentinel, tc.wantSentinel)
			}
			if tc.wantCode != "" && r.ErrorCode != tc.wantCode {
				t.Errorf("ErrorCode=%q want %q (msg=%s)", r.ErrorCode, tc.wantCode, r.Message)
			}
			if tc.wantWidth != 0 && r.Width != tc.wantWidth {
				t.Errorf("Width=%d want %d", r.Width, tc.wantWidth)
			}
			if tc.wantHeight != 0 && r.Height != tc.wantHeight {
				t.Errorf("Height=%d want %d", r.Height, tc.wantHeight)
			}
			if tc.wantVarianceGt > 0 && !(r.PixelVariance > tc.wantVarianceGt) {
				t.Errorf("PixelVariance=%v want > %v", r.PixelVariance, tc.wantVarianceGt)
			}
			if r.Bytes != int64(len(data)) {
				t.Errorf("Bytes=%d want %d", r.Bytes, len(data))
			}
		})
	}
}

func TestRealSentinelFixtureIsExactlyFiftyBytes(t *testing.T) {
	info, err := os.Stat(filepath.Join("testdata", "sentinel-50b.png"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != 50 {
		t.Fatalf("real sentinel fixture size=%d want 50", info.Size())
	}
	data, err := os.ReadFile(filepath.Join("testdata", "sentinel-50b.png"))
	if err != nil {
		t.Fatal(err)
	}
	want := "Failed to take take screenshot. Capturing failed.\n"
	if string(data) != want {
		t.Fatalf("sentinel content mismatch: %q", string(data))
	}
}

func TestQuarantineRenamesInvalidArtifact(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "shot.png")
	sentinel, err := os.ReadFile(filepath.Join("testdata", "sentinel-50b.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, sentinel, 0o644); err != nil {
		t.Fatal(err)
	}

	report := ValidateBytes(sentinel, DefaultOptions())
	if report.ValidPNG {
		t.Fatalf("sentinel must not validate as PNG: %+v", report)
	}

	invalidPath, err := Quarantine(target)
	if err != nil {
		t.Fatalf("Quarantine: %v", err)
	}
	if invalidPath != target+".invalid" {
		t.Fatalf("quarantine path=%q want %q", invalidPath, target+".invalid")
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("original fake .png still exists (stat err=%v)", err)
	}
	q, err := os.ReadFile(invalidPath)
	if err != nil {
		t.Fatalf("quarantined file unreadable: %v", err)
	}
	if string(q) != string(sentinel) {
		t.Fatal("quarantined bytes differ from original sentinel")
	}

	// Quarantine is idempotent-ish: renaming again overwrites the stale .invalid.
	if err := os.WriteFile(target, sentinel, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Quarantine(target); err != nil {
		t.Fatalf("second Quarantine: %v", err)
	}
}

func TestValidateFileMissing(t *testing.T) {
	if _, _, err := ValidateFile(filepath.Join(t.TempDir(), "nope.png"), DefaultOptions()); err == nil {
		t.Fatal("expected error for missing file")
	}
}
