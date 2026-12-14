package media

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
)

// ContactSheetOptions controls the pure-Go contact sheet layout.
type ContactSheetOptions struct {
	Cols        int // number of columns (default 4; clamped to image count)
	CellWidth   int // thumbnail area width in px
	ImageHeight int // thumbnail area height in px
	LabelHeight int // label strip height in px
	Padding     int // outer and inter-cell padding in px
}

// DefaultContactSheetOptions returns the QC sheet layout defaults.
func DefaultContactSheetOptions() ContactSheetOptions {
	return ContactSheetOptions{
		Cols:        4,
		CellWidth:   320,
		ImageHeight: 180,
		LabelHeight: 24,
		Padding:     10,
	}
}

// BuildContactSheet decodes every input image, lays numbered thumbnails into a
// grid with an index + sha256-prefix label, and writes a PNG. The returned
// tiles map each sheet cell back to its source path and hash (the manifest
// side of the contact-sheet/manifest evidence pattern).
func (e *Engine) BuildContactSheet(ctx context.Context, images []string, out string, opts ContactSheetOptions) (*ContactSheetReport, error) {
	if len(images) == 0 {
		return nil, fmt.Errorf("contact sheet requires at least one image")
	}
	if opts.Cols <= 0 {
		opts.Cols = 4
	}
	if opts.CellWidth <= 0 {
		opts.CellWidth = 320
	}
	if opts.ImageHeight <= 0 {
		opts.ImageHeight = 180
	}
	if opts.LabelHeight <= 0 {
		opts.LabelHeight = 24
	}
	if opts.Padding < 0 {
		opts.Padding = 10
	}
	cols := opts.Cols
	if cols > len(images) {
		cols = len(images)
	}
	rows := (len(images) + cols - 1) / cols
	cellH := opts.ImageHeight + opts.LabelHeight
	W := opts.Padding + cols*(opts.CellWidth+opts.Padding)
	H := opts.Padding + rows*(cellH+opts.Padding)

	canvas := image.NewRGBA(image.Rect(0, 0, W, H))
	fillRect(canvas, canvas.Bounds(), color.RGBA{R: 16, G: 17, B: 20, A: 255})

	tiles := make([]ContactTile, 0, len(images))
	for i, p := range images {
		sha, size, herr := HashFile(p)
		if herr != nil {
			return nil, fmt.Errorf("hash %s: %w", p, herr)
		}
		img, metrics, derr := e.decodeImageFile(ctx, p)
		if derr != nil {
			return nil, fmt.Errorf("%w: contact sheet cannot decode %s: %v", ErrUndecodable, p, derr)
		}
		col := i % cols
		row := i / cols
		cx := opts.Padding + col*(opts.CellWidth+opts.Padding)
		cy := opts.Padding + row*(cellH+opts.Padding)

		// Cell frame and image well.
		fillRect(canvas, image.Rect(cx, cy, cx+opts.CellWidth, cy+opts.ImageHeight),
			color.RGBA{R: 0, G: 0, B: 0, A: 255})
		drawRectBorder(canvas, image.Rect(cx, cy, cx+opts.CellWidth, cy+cellH),
			color.RGBA{R: 70, G: 74, B: 84, A: 255})

		thumb := fitThumbnail(img, opts.CellWidth-8, opts.ImageHeight-8)
		tb := thumb.Bounds()
		tx := cx + (opts.CellWidth-tb.Dx())/2
		ty := cy + (opts.ImageHeight-tb.Dy())/2
		drawImageAt(canvas, thumb, tx, ty)

		// Label strip.
		labelY := cy + opts.ImageHeight
		fillRect(canvas, image.Rect(cx, labelY, cx+opts.CellWidth, labelY+opts.LabelHeight),
			color.RGBA{R: 30, G: 32, B: 38, A: 255})
		label := fmt.Sprintf("#%02d %s", i+1, strings.ToUpper(sha[:8]))
		drawBitmapText(canvas, label, cx+6, labelY+5, 2,
			color.RGBA{R: 224, G: 228, B: 236, A: 255})

		tiles = append(tiles, ContactTile{
			Index:  i + 1,
			Path:   p,
			SHA256: sha,
			Width:  metrics.Width,
			Height: metrics.Height,
		})
		_ = size
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, canvas); err != nil {
		return nil, fmt.Errorf("encode contact sheet PNG: %w", err)
	}
	sum := sha256.Sum256(buf.Bytes())
	if err := ensureParentDir(out); err != nil {
		return nil, fmt.Errorf("create output directory for %s: %w", out, err)
	}
	if err := os.WriteFile(out, buf.Bytes(), 0o644); err != nil {
		return nil, fmt.Errorf("write contact sheet %s: %w", out, err)
	}
	return &ContactSheetReport{
		Out:    out,
		Bytes:  int64(buf.Len()),
		SHA256: hex.EncodeToString(sum[:]),
		Width:  W,
		Height: H,
		Cols:   cols,
		Rows:   rows,
		Cell:   opts.CellWidth,
		Tiles:  tiles,
	}, nil
}

// fitThumbnail scales src to fit within maxW x maxH preserving aspect ratio.
// Downscaling uses area averaging; upscaling uses nearest neighbour.
func fitThumbnail(src image.Image, maxW, maxH int) *image.RGBA {
	b := src.Bounds()
	iw, ih := b.Dx(), b.Dy()
	if iw <= 0 || ih <= 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	scale := minFloat(float64(maxW)/float64(iw), float64(maxH)/float64(ih))
	dw := max(1, int(float64(iw)*scale+0.5))
	dh := max(1, int(float64(ih)*scale+0.5))
	if dw > maxW {
		dw = maxW
	}
	if dh > maxH {
		dh = maxH
	}
	if scale >= 1 {
		return nearestScale(src, dw, dh)
	}
	return areaScale(src, dw, dh)
}

func nearestScale(src image.Image, dw, dh int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	b := src.Bounds()
	for y := 0; y < dh; y++ {
		sy := b.Min.Y + int(float64(y)*float64(b.Dy())/float64(dh))
		for x := 0; x < dw; x++ {
			sx := b.Min.X + int(float64(x)*float64(b.Dx())/float64(dw))
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}

// areaScale averages source pixels over each destination pixel's source rect.
func areaScale(src image.Image, dw, dh int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	b := src.Bounds()
	for dy := 0; dy < dh; dy++ {
		sy0 := b.Min.Y + dy*b.Dy()/dh
		sy1 := b.Min.Y + (dy+1)*b.Dy()/dh
		if sy1 <= sy0 {
			sy1 = sy0 + 1
		}
		for dx := 0; dx < dw; dx++ {
			sx0 := b.Min.X + dx*b.Dx()/dw
			sx1 := b.Min.X + (dx+1)*b.Dx()/dw
			if sx1 <= sx0 {
				sx1 = sx0 + 1
			}
			var rr, gg, bb, aa uint64
			n := 0
			for sy := sy0; sy < sy1; sy++ {
				for sx := sx0; sx < sx1; sx++ {
					r, g, bl, a := src.At(sx, sy).RGBA()
					rr += uint64(r)
					gg += uint64(g)
					bb += uint64(bl)
					aa += uint64(a)
					n++
				}
			}
			if n == 0 {
				n = 1
			}
			dst.SetRGBA(dx, dy, color.RGBA{
				R: uint8((rr / uint64(n)) >> 8),
				G: uint8((gg / uint64(n)) >> 8),
				B: uint8((bb / uint64(n)) >> 8),
				A: uint8((aa / uint64(n)) >> 8),
			})
		}
	}
	return dst
}

func fillRect(dst *image.RGBA, r image.Rectangle, c color.Color) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if image.Pt(x, y).In(dst.Bounds()) {
				dst.Set(x, y, c)
			}
		}
	}
}

func drawRectBorder(dst *image.RGBA, r image.Rectangle, c color.Color) {
	for x := r.Min.X; x < r.Max.X; x++ {
		dst.Set(x, r.Min.Y, c)
		dst.Set(x, r.Max.Y-1, c)
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		dst.Set(r.Min.X, y, c)
		dst.Set(r.Max.X-1, y, c)
	}
}

func drawImageAt(dst *image.RGBA, src image.Image, ox, oy int) {
	b := src.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dx, dy := ox+(x-b.Min.X), oy+(y-b.Min.Y)
			if image.Pt(dx, dy).In(dst.Bounds()) {
				dst.Set(dx, dy, src.At(x, y))
			}
		}
	}
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// bitmapFont is a compact 5x7 font covering the contact-sheet label alphabet:
// '#', digits, uppercase hex A-F and space. Each glyph is seven rows of five
// cells ('#' = lit). Labels carry only the tile index and a hash prefix; the
// full filename mapping lives in ContactSheetReport.Tiles.
var bitmapFont = map[rune][7]string{
	' ': {".....", ".....", ".....", ".....", ".....", ".....", "....."},
	'#': {".#.#.", ".#.#.", "#####", ".#.#.", "#####", ".#.#.", ".#.#."},
	'0': {".###.", "#...#", "#..##", "#.#.#", "##..#", "#...#", ".###."},
	'1': {"..#..", ".##..", "..#..", "..#..", "..#..", "..#..", ".###."},
	'2': {".###.", "#...#", "....#", "...#.", "..#..", ".#...", "#####"},
	'3': {".###.", "#...#", "....#", "..##.", "....#", "#...#", ".###."},
	'4': {"...#.", "..##.", ".#.#.", "#..#.", "#####", "...#.", "...#."},
	'5': {"#####", "#....", "####.", "....#", "....#", "#...#", ".###."},
	'6': {"..##.", ".#...", "#....", "####.", "#...#", "#...#", ".###."},
	'7': {"#####", "....#", "...#.", "..#..", ".#...", ".#...", ".#..."},
	'8': {".###.", "#...#", "#...#", ".###.", "#...#", "#...#", ".###."},
	'9': {".###.", "#...#", "#...#", ".####", "....#", "...#.", ".##.."},
	'A': {".###.", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	'B': {"####.", "#...#", "#...#", "####.", "#...#", "#...#", "####."},
	'C': {".###.", "#...#", "#....", "#....", "#....", "#...#", ".###."},
	'D': {"####.", "#...#", "#...#", "#...#", "#...#", "#...#", "####."},
	'E': {"#####", "#....", "#....", "####.", "#....", "#....", "#####"},
	'F': {"#####", "#....", "#....", "####.", "#....", "#....", "#...."},
}

// drawBitmapText draws text with the embedded 5x7 font at integer scale.
func drawBitmapText(dst *image.RGBA, text string, x, y, scale int, c color.Color) {
	if scale <= 0 {
		scale = 1
	}
	cr, cg, cb, ca := c.RGBA()
	for _, r := range text {
		glyph, ok := bitmapFont[r]
		if !ok {
			glyph = bitmapFont[' ']
		}
		for row := 0; row < 7; row++ {
			for col := 0; col < 5; col++ {
				if glyph[row][col] != '#' {
					continue
				}
				for sy := 0; sy < scale; sy++ {
					for sx := 0; sx < scale; sx++ {
						px, py := x+col*scale+sx, y+row*scale+sy
						if image.Pt(px, py).In(dst.Bounds()) {
							dst.SetRGBA(px, py, color.RGBA{
								R: uint8(cr >> 8), G: uint8(cg >> 8),
								B: uint8(cb >> 8), A: uint8(ca >> 8),
							})
						}
					}
				}
			}
		}
		x += 6 * scale // 5 columns + 1 spacing
	}
}
