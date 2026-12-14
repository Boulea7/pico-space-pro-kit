package media

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"image"
	_ "image/gif"  // register GIF decoder for image.Decode
	_ "image/jpeg" // register JPEG decoder for image.Decode
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// HashFile returns the SHA-256 hex digest and byte size of a file.
func HashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), size, nil
}

// MagicKind classifies a file from its leading bytes (extension-independent).
// It returns media_type image|video|unknown and a short format label.
func MagicKind(head []byte) (mediaType, format string) {
	if len(head) == 0 {
		return MediaTypeUnknown, "empty"
	}
	switch {
	case bytes.HasPrefix(head, []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}):
		return MediaTypeImage, "png"
	case bytes.HasPrefix(head, []byte{0xFF, 0xD8, 0xFF}):
		return MediaTypeImage, "jpeg"
	case bytes.HasPrefix(head, []byte("GIF87a")) || bytes.HasPrefix(head, []byte("GIF89a")):
		return MediaTypeImage, "gif"
	case len(head) >= 12 && bytes.Equal(head[0:4], []byte("RIFF")) && bytes.Equal(head[8:12], []byte("WEBP")):
		return MediaTypeImage, "webp"
	case len(head) >= 12 && bytes.Equal(head[4:8], []byte("ftyp")):
		brand := strings.TrimSpace(string(head[8:12]))
		switch brand {
		case "heic", "heix", "hevc", "mif1", "msf1":
			return MediaTypeImage, "heic"
		default:
			return MediaTypeVideo, "mp4" // ftyp covers mp4/mov/m4v and most QuickTime
		}
	case bytes.HasPrefix(head, []byte{0x1A, 0x45, 0xDF, 0xA3}):
		return MediaTypeVideo, "mkv" // Matroska/WebM
	case len(head) >= 12 && bytes.Equal(head[0:4], []byte("RIFF")) && bytes.Equal(head[8:12], []byte("AVI ")):
		return MediaTypeVideo, "avi"
	case bytes.HasPrefix(head, []byte("BM")):
		return MediaTypeImage, "bmp"
	case bytes.HasPrefix(head, []byte("II*\x00")) || bytes.HasPrefix(head, []byte("MM\x00*")):
		return MediaTypeImage, "tiff"
	}
	// Text-based incident artifacts (e.g. a 50-byte "Failed to take screenshot"
	// message saved as fake.png) stay unknown and fail decode.
	if isMostlyText(head) {
		return MediaTypeUnknown, "text"
	}
	return MediaTypeUnknown, "unknown"
}

func isMostlyText(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	printable := 0
	for _, c := range b {
		if c == '\n' || c == '\r' || c == '\t' || (c >= 0x20 && c <= 0x7E) {
			printable++
		}
	}
	return printable*100/len(b) >= 90
}

// ReadMagic reads the first 64 bytes of a file for magic classification.
func ReadMagic(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	head := make([]byte, 64)
	n, err := io.ReadFull(f, head)
	if err == io.EOF || err == io.ErrUnexpectedEOF {
		return head[:n], nil
	}
	if err != nil {
		return nil, err
	}
	return head, nil
}

// ImageMetrics holds cheap pixel statistics for a decoded still image.
type ImageMetrics struct {
	Width      int
	Height     int
	BlackRatio float64 // fraction of pixels with luma < blackLuma
	MeanLuma   float64 // 0..255
	Variance   float64 // luma variance
}

const blackLumaThreshold = 26 // matches ffmpeg blackdetect pix_th=0.10 (~25.5)

// DecodeImage decodes PNG/JPEG/GIF via the stdlib registered decoders.
func DecodeImage(r io.Reader) (image.Image, error) {
	img, _, err := image.Decode(r)
	return img, err
}

// ImagePixelMetrics computes black ratio / mean / variance over an image,
// sampling at most maxSamples pixels for very large frames.
func ImagePixelMetrics(img image.Image) ImageMetrics {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	m := ImageMetrics{Width: w, Height: h}
	if w == 0 || h == 0 {
		return m
	}
	// Step sampling keeps 4K screenshots cheap while preserving ratios.
	step := 1
	total := w * h
	if total > 4_000_000 {
		step = 2
		if total/(step*step) > 4_000_000 {
			step = 4
		}
	}
	var sum, sumSq float64
	n := 0
	black := 0
	for y := b.Min.Y; y < b.Max.Y; y += step {
		for x := b.Min.X; x < b.Max.X; x += step {
			r, g, bl, _ := img.At(x, y).RGBA()
			luma := 0.299*float64(r>>8) + 0.587*float64(g>>8) + 0.114*float64(bl>>8)
			sum += luma
			sumSq += luma * luma
			n++
			if luma < blackLumaThreshold {
				black++
			}
		}
	}
	if n > 0 {
		m.MeanLuma = sum / float64(n)
		mean := m.MeanLuma
		m.Variance = sumSq/float64(n) - mean*mean
		if m.Variance < 0 {
			m.Variance = 0
		}
		m.BlackRatio = float64(black) / float64(n)
	}
	return m
}

// DecodeConfigSafe returns width/height for PNG/JPEG without full decode.
func DecodeConfigSafe(path string) (int, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0, err
	}
	return cfg.Width, cfg.Height, nil
}

// ParseJPEGEXIF extracts a small, safe subset of JPEG EXIF metadata
// (orientation, make, model, software, datetime). It is best-effort and never
// returns GPS coordinates or raw tags beyond these display fields.
func ParseJPEGEXIF(path string) map[string]any {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var buf [64 * 1024]byte
	n, _ := f.Read(buf[:])
	data := buf[:n]
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return nil
	}
	// Walk JPEG markers to find APP1 (0xFFE1) with "Exif\0\0".
	pos := 2
	for pos+4 < len(data) {
		if data[pos] != 0xFF {
			pos++
			continue
		}
		marker := data[pos+1]
		if marker == 0xD9 || marker == 0xDA { // EOI / SOS: stop
			break
		}
		segLen := int(binary.BigEndian.Uint16(data[pos+2 : pos+4]))
		if segLen < 2 || pos+2+segLen > len(data) {
			break
		}
		if marker == 0xE1 && bytes.HasPrefix(data[pos+4:pos+2+segLen], []byte("Exif\x00\x00")) {
			tiff := data[pos+4+6 : pos+2+segLen]
			return parseTIFFTags(tiff)
		}
		pos += 2 + segLen
	}
	return nil
}

func parseTIFFTags(tiff []byte) map[string]any {
	if len(tiff) < 8 {
		return nil
	}
	var order binary.ByteOrder = binary.BigEndian
	switch {
	case bytes.HasPrefix(tiff, []byte("II\x2a\x00")):
		order = binary.LittleEndian
	case bytes.HasPrefix(tiff, []byte("MM\x00\x2a")):
		order = binary.BigEndian
	default:
		return nil
	}
	ifdOff := int(order.Uint32(tiff[4:8]))
	out := map[string]any{}
	readIFD(tiff, order, ifdOff, out, 0)
	// EXIF sub-IFD may carry DateTimeOriginal etc.; we only read the main IFD
	// subset which covers Make/Model/Software/DateTime/Orientation.
	if len(out) == 0 {
		return nil
	}
	return out
}

func readIFD(tiff []byte, order binary.ByteOrder, off int, out map[string]any, depth int) {
	if depth > 2 || off <= 0 || off+2 > len(tiff) {
		return
	}
	count := int(order.Uint16(tiff[off : off+2]))
	entryStart := off + 2
	for i := 0; i < count; i++ {
		e := entryStart + i*12
		if e+12 > len(tiff) {
			break
		}
		tag := order.Uint16(tiff[e : e+2])
		typ := order.Uint16(tiff[e+2 : e+4])
		cnt := int(order.Uint32(tiff[e+4 : e+8]))
		valBytes := tiff[e+8 : e+12]
		switch tag {
		case 0x010F: // Make
			if s, ok := readTIFFString(tiff, order, typ, cnt, valBytes); ok {
				out["make"] = s
			}
		case 0x0110: // Model
			if s, ok := readTIFFString(tiff, order, typ, cnt, valBytes); ok {
				out["model"] = s
			}
		case 0x0131: // Software
			if s, ok := readTIFFString(tiff, order, typ, cnt, valBytes); ok {
				out["software"] = s
			}
		case 0x0132: // DateTime
			if s, ok := readTIFFString(tiff, order, typ, cnt, valBytes); ok {
				out["datetime"] = s
			}
		case 0x0112: // Orientation
			if typ == 3 && cnt >= 1 {
				out["orientation_exif"] = int(order.Uint16(valBytes[:2]))
			}
		case 0x8769: // ExifIFD pointer
			if typ == 4 {
				sub := int(order.Uint32(valBytes))
				readIFD(tiff, order, sub, out, depth+1)
			}
		}
	}
}

func readTIFFString(tiff []byte, order binary.ByteOrder, typ uint16, cnt int, valField []byte) (string, bool) {
	// ASCII type is 2; values <= 4 bytes live in the value field, else at offset.
	var raw []byte
	if cnt <= 4 {
		raw = valField[:cnt]
	} else {
		off := int(order.Uint32(valField))
		if off < 0 || off+cnt > len(tiff) {
			return "", false
		}
		raw = tiff[off : off+cnt]
	}
	s := strings.TrimRight(string(raw), "\x00")
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
	}
	return s, true
}

// mediaExtensions lists extensions treated as media during directory walks.
var mediaExtensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
	".bmp": true, ".tif": true, ".tiff": true, ".heic": true, ".heif": true,
	".mp4": true, ".mov": true, ".m4v": true, ".mkv": true, ".webm": true,
	".avi": true, ".3gp": true, ".mts": true, ".m2ts": true,
}

// IsMediaExtension reports whether a path has a known media extension.
func IsMediaExtension(path string) bool {
	return mediaExtensions[strings.ToLower(filepath.Ext(path))]
}

// decodeImageFile decodes a still image, using the stdlib decoders for
// PNG/JPEG/GIF and ffmpeg transcoding for WebP/HEIC/BMP/TIFF when needed.
func (e *Engine) decodeImageFile(ctx context.Context, path string) (image.Image, ImageMetrics, error) {
	head, err := ReadMagic(path)
	if err != nil {
		return nil, ImageMetrics{}, err
	}
	mt, format := MagicKind(head)
	if mt != MediaTypeImage {
		return nil, ImageMetrics{}, ErrNotImage
	}
	// Fast path: stdlib registered decoders.
	if format == "png" || format == "jpeg" || format == "gif" {
		f, err := os.Open(path)
		if err != nil {
			return nil, ImageMetrics{}, err
		}
		img, derr := DecodeImage(f)
		f.Close()
		if derr == nil {
			return img, ImagePixelMetrics(img), nil
		}
		// Fall through to ffmpeg transcode for unusual variants.
	}
	// Slow path: transcode first frame to a temporary PNG via ffmpeg.
	pngPath, cleanup, err := e.transcodeFirstFramePNG(ctx, path)
	if err != nil {
		return nil, ImageMetrics{}, err
	}
	defer cleanup()
	f, err := os.Open(pngPath)
	if err != nil {
		return nil, ImageMetrics{}, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, ImageMetrics{}, err
	}
	return img, ImagePixelMetrics(img), nil
}
