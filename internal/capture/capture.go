// Package capture provides honest validation for screenshot artifacts produced by
// `spacepro xr capture-shot` and `spacepro device ready`.
//
// Background (2026-12-05 incident): on PICO Space Pro (PICO OS 6, Spatial Engine
// compositor, Display 0 FLAG_SECURE), raw `adb exec-out screencap -p` exits 0
// but writes the 50-byte ASCII failure text
//
//	Failed to take take screenshot. Capturing failed.\n
//
// to stdout. The old capture-shot path wrote those bytes straight to a `.png`
// file and returned envelope ok:true, so 15 automated install/probe runs
// collected "screenshots" that were not images at all. This package is the
// single validator that turns such false successes into structured failures.
package capture

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"math"
	"os"
	"strings"
)

// Error codes shared by capture-shot and device ready.
const (
	// ErrorCodeInvalid means the artifact is not a decodable PNG (bad magic,
	// truncated IHDR/IDAT, JPEG renamed to .png, ...).
	ErrorCodeInvalid = "SCREENCAP_INVALID"
	// ErrorCodeSentinel means the artifact is the device's ASCII screencap
	// failure sentinel (e.g. the 50-byte "Failed to take ... Capturing failed.").
	ErrorCodeSentinel = "SCREENCAP_SENTINEL"
)

// RemediationForCode returns the operator-facing next-step advice for a
// validation error code. It is shared by `xr capture-shot` and `device ready`
// so agents receive consistent guidance.
func RemediationForCode(code string) string {
	switch code {
	case ErrorCodeSentinel:
		return "Screencap returned the device failure sentinel (ASCII text instead of PNG): wake the headset with KEYCODE_WAKEUP, put it on so the proximity sensor reports worn, and ensure the secure/spatial display is active; then retry `spacepro xr capture-shot` or run `spacepro device ready`."
	case ErrorCodeInvalid:
		return "Artifact is not a valid PNG (bad magic, truncation, or JPEG/text renamed to .png): check the ADB transport with `spacepro device ready`, run `spacepro device reconnect --confirm`, and retry; use `--no-validate` only for diagnostics."
	default:
		return "Run `spacepro device ready --json` to inspect transport, power/wear state, and the screenshot probe."
	}
}

// PNGSignature is the canonical 8-byte PNG magic number.
var PNGSignature = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}

// sentinelPrefixLimit bounds how many leading bytes are scanned for the
// failure phrase. Real sentinels are tiny text files; a valid PNG's compressed
// payload never contains these ASCII markers in its header region.
const sentinelPrefixLimit = 2048

// Report is the machine-readable validation result attached to capture results.
type Report struct {
	ValidPNG      bool    `json:"valid_png"`
	MagicOK       bool    `json:"magic_ok"`
	IHDROK        bool    `json:"ihdr_ok,omitempty"`
	Width         int     `json:"width"`
	Height        int     `json:"height"`
	Bytes         int64   `json:"bytes"`
	PixelVariance float64 `json:"pixel_variance,omitempty"`
	DecodeOK      bool    `json:"decode_ok,omitempty"`
	Sentinel      bool    `json:"sentinel,omitempty"`
	ErrorCode     string  `json:"error_code,omitempty"`
	Message       string  `json:"message,omitempty"`
}

// Options controls validation strictness and the optional pixel-variance probe.
type Options struct {
	// ComputeVariance decodes the PNG and reports luminance variance so blank
	// or frozen frames can be distinguished from real captures.
	ComputeVariance bool
	// RequireDecode treats a PNG with valid magic+IHDR but undecodable/truncated
	// image data as invalid. The CLI gate uses this.
	RequireDecode bool
}

// DefaultOptions is the strict gate used by the CLI: header + full decode +
// pixel variance.
func DefaultOptions() Options {
	return Options{ComputeVariance: true, RequireDecode: true}
}

// LenientHeaderOptions validates only magic + IHDR (no decode). Useful for
// fast probes where dimension metadata is enough.
func LenientHeaderOptions() Options {
	return Options{ComputeVariance: false, RequireDecode: false}
}

// IsSentinel reports whether data contains the device screencap failure phrase.
// It matches both the exact 50-byte ROM output
// ("Failed to take take screenshot. Capturing failed.\n", with the duplicated
// "take" as emitted by the PICO screencap wrapper) and the canonical prose
// variant "Failed to take screenshot. Capturing failed.".
func IsSentinel(data []byte) bool {
	limit := len(data)
	if limit > sentinelPrefixLimit {
		limit = sentinelPrefixLimit
	}
	normalized := strings.ToLower(string(data[:limit]))
	return strings.Contains(normalized, "capturing failed") &&
		strings.Contains(normalized, "screenshot") &&
		strings.Contains(normalized, "failed to take")
}

// ValidateBytes validates an in-memory screenshot artifact.
func ValidateBytes(data []byte, opts Options) Report {
	r := Report{Bytes: int64(len(data))}

	if len(data) >= len(PNGSignature) && bytes.Equal(data[:len(PNGSignature)], PNGSignature) {
		r.MagicOK = true
	}

	if !r.MagicOK {
		if IsSentinel(data) {
			r.Sentinel = true
			r.ErrorCode = ErrorCodeSentinel
			r.Message = "screencap returned the device failure sentinel (ASCII text) instead of a PNG; raw adb screencap is blocked on the secure/spatial display"
			return r
		}
		r.ErrorCode = ErrorCodeInvalid
		r.Message = "artifact does not start with the PNG magic signature (file may be JPEG/text/error output renamed to .png)"
		return r
	}

	// IHDR layout after the 8-byte signature:
	//   4 bytes chunk length (13), 4 bytes "IHDR", 4 bytes width, 4 bytes height, ...
	if len(data) >= 24 && bytes.Equal(data[12:16], []byte("IHDR")) {
		width := binary.BigEndian.Uint32(data[16:20])
		height := binary.BigEndian.Uint32(data[20:24])
		if width > 0 && height > 0 && width <= 0x7FFFFFFF && height <= 0x7FFFFFFF {
			r.IHDROK = true
			r.Width = int(width)
			r.Height = int(height)
		}
	}
	if !r.IHDROK {
		r.ErrorCode = ErrorCodeInvalid
		r.Message = "PNG magic is present but IHDR width/height are missing or truncated"
		return r
	}

	if opts.ComputeVariance || opts.RequireDecode {
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			r.DecodeOK = false
			if opts.RequireDecode {
				r.ErrorCode = ErrorCodeInvalid
				r.Message = "PNG header is valid but image data cannot be decoded: " + err.Error()
				return r
			}
		} else {
			r.DecodeOK = true
			if opts.ComputeVariance {
				r.PixelVariance = PixelVariance(img)
			}
		}
	}

	r.ValidPNG = true
	return r
}

// ValidateFile reads path and validates its contents. The raw bytes are also
// returned so callers can quarantine or re-inspect without a second read.
func ValidateFile(path string, opts Options) (Report, []byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Report{}, nil, err
	}
	return ValidateBytes(data, opts), data, nil
}

// Quarantine renames an invalid artifact to "<path>.invalid" so a failed capture
// can never be mistaken for a real screenshot by downstream tooling. On POSIX
// os.Rename atomically replaces an existing destination file.
func Quarantine(path string) (string, error) {
	invalid := path + ".invalid"
	if err := os.Rename(path, invalid); err != nil {
		return "", err
	}
	return invalid, nil
}

// PixelVariance computes the population variance of sampled luma values in
// [0,1]. It samples at most a 64x64 grid (4096 pixels), which is plenty to
// distinguish a blank/frozen frame (variance ~0) from a real spatial capture.
func PixelVariance(img image.Image) float64 {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return 0
	}
	stepX := w / 64
	if stepX < 1 {
		stepX = 1
	}
	stepY := h / 64
	if stepY < 1 {
		stepY = 1
	}

	var sum, sumSq float64
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			rr, gg, bb, _ := img.At(x, y).RGBA()
			luma := (0.299*float64(rr) + 0.587*float64(gg) + 0.114*float64(bb)) / 65535.0
			sum += luma
			sumSq += luma * luma
			n++
		}
	}
	if n == 0 {
		return 0
	}
	mean := sum / float64(n)
	variance := sumSq/float64(n) - mean*mean
	if variance < 0 {
		variance = 0
	}
	return math.Round(variance*1_000_000) / 1_000_000
}
