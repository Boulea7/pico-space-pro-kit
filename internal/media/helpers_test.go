package media

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// fakeOCR is a deterministic OCRProvider for gate/CLI adjudication tests.
type fakeOCR struct {
	blocks []OCRBlock
	avail  bool
	err    error
	calls  [][]string
}

func (f *fakeOCR) Recognize(_ context.Context, images []string) ([]OCRBlock, error) {
	f.calls = append(f.calls, append([]string(nil), images...))
	if f.err != nil {
		return nil, f.err
	}
	return f.blocks, nil
}

func (f *fakeOCR) Available(context.Context) bool { return f.avail }

// writePNG writes a deterministic PNG with a per-pixel gradient plus optional
// solid overlay so pixel variance/black-ratio assertions are stable.
func writePNG(t *testing.T, path string, w, h int, mode string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var c color.RGBA
			switch mode {
			case "black":
				c = color.RGBA{R: 0, G: 0, B: 0, A: 255}
			case "white":
				c = color.RGBA{R: 255, G: 255, B: 255, A: 255}
			case "red":
				c = color.RGBA{R: 220, G: 30, B: 30, A: 255}
			case "blue":
				c = color.RGBA{R: 30, G: 60, B: 220, A: 255}
			case "checker":
				// High-contrast 16px checkerboard: strong horizontal/vertical
				// gradients so perceptual hashes differ from a smooth gradient.
				if ((x/16)+(y/16))%2 == 0 {
					c = color.RGBA{R: 240, G: 240, B: 240, A: 255}
				} else {
					c = color.RGBA{R: 10, G: 10, B: 10, A: 255}
				}
			default: // gradient: high variance, non-black
				c = color.RGBA{
					R: uint8((x * 255) / maxInt(1, w-1)),
					G: uint8((y * 255) / maxInt(1, h-1)),
					B: uint8(((x + y) * 127) / maxInt(1, w+h-2)),
					A: 255,
				}
			}
			img.SetRGBA(x, y, c)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create %s: %v", path, err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode png %s: %v", path, err)
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func ffmpegAvailable(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not found in PATH; skipping real-fixture media test")
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe not found in PATH; skipping real-fixture media test")
	}
	return p
}

func runFFmpeg(t *testing.T, args ...string) {
	t.Helper()
	ff := ffmpegAvailable(t)
	cmd := exec.Command(ff, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("ffmpeg %v failed: %v\n%s", args, err, stderr.String())
	}
}

// videoFixtures holds paths to offline lavfi-generated clips.
type videoFixtures struct {
	Black   string // 2s pure black 320x240@30
	Testsrc string // 2s moving testsrc 320x240@30
	Freeze  string // 1s testsrc + 2s static blue (freeze segment)
	Rot180  string // testsrc remuxed with Display Matrix rotation -180
}

// makeVideoFixtures generates all video fixtures with ffmpeg lavfi. The clips
// are deterministic and require no device or network.
func makeVideoFixtures(t *testing.T, dir string) videoFixtures {
	t.Helper()
	fx := videoFixtures{
		Black:   filepath.Join(dir, "black.mp4"),
		Testsrc: filepath.Join(dir, "testsrc.mp4"),
		Freeze:  filepath.Join(dir, "freeze.mp4"),
		Rot180:  filepath.Join(dir, "rot180.mp4"),
	}
	common := []string{"-y", "-hide_banner", "-loglevel", "error"}
	runFFmpeg(t, append(append([]string{}, common...),
		"-f", "lavfi", "-i", "color=c=black:s=320x240:r=30:d=2",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", fx.Black)...)
	runFFmpeg(t, append(append([]string{}, common...),
		"-f", "lavfi", "-i", "testsrc=size=320x240:rate=30:duration=2",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", fx.Testsrc)...)
	runFFmpeg(t, append(append([]string{}, common...),
		"-f", "lavfi", "-i", "testsrc=size=320x240:rate=30:duration=1",
		"-f", "lavfi", "-i", "color=c=blue:s=320x240:r=30:d=2",
		"-filter_complex", "[0:v][1:v]concat=n=2:v=1:a=0[out]",
		"-map", "[out]", "-c:v", "libx264", "-pix_fmt", "yuv420p", fx.Freeze)...)
	base := filepath.Join(dir, "rot-base.mp4")
	runFFmpeg(t, append(append([]string{}, common...),
		"-f", "lavfi", "-i", "testsrc=size=320x240:rate=30:duration=1",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", base)...)
	// -display_rotation is an input-side option in ffmpeg 9; it writes a
	// Display Matrix side data entry with rotation=-180.
	runFFmpeg(t, append(append([]string{}, common...),
		"-display_rotation:v:0", "180", "-i", base,
		"-c", "copy", fx.Rot180)...)
	return fx
}

func swiftAvailable(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("Swift Vision OCR integration test runs on macOS only")
	}
	p, err := exec.LookPath("swift")
	if err != nil {
		t.Skip("swift not found in PATH; skipping Vision OCR integration test")
	}
	return p
}

// stubToolRunner returns a FakeRunner that advertises ffmpeg/ffprobe so the
// gate's tool check passes; no subprocess is spawned for PNG-only flows.
// swift is intentionally absent so OCR auto-degrades unless a fake provider is
// injected.
func stubToolRunner() *cli.FakeRunner {
	fr := cli.NewFakeRunner()
	fr.Binaries["ffprobe"] = "/usr/bin/ffprobe"
	fr.Binaries["ffmpeg"] = "/usr/bin/ffmpeg"
	return fr
}
