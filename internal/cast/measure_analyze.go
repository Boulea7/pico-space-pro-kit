package cast

import (
	"image"
	"image/jpeg"
	"math"
	"os"
	"path/filepath"
	"sort"
)

// Analysis grid. Frames are scaled by ffmpeg to this RGB grid before they reach
// Go, so 4K sources cost the same analysis budget as small fixtures. The grid
// is deliberately small: per-pixel mean differences at 320x180 separate
// moving test patterns from H.264 static-frame noise (calibrated against
// ffmpeg signalstats YDIF on the repository fixture set).
const (
	analysisWidth  = 320
	analysisHeight = 180

	// frameChangeDeltaMin is the mean 8-bit luma difference per pixel
	// (0..255) at/above which an adjacent pair is a real picture change.
	frameChangeDeltaMin = 0.15
	// blackPixelLumaMax classifies one pixel as black (luma <= ~0.094*255).
	blackPixelLumaMax = 24.0
	// blackFrameRatioMin matches ffmpeg blackdetect picture_black_ratio_th.
	blackFrameRatioMin = 0.98
	// segmentMinSec drops one- or two-frame runs from segment lists.
	segmentMinSec = 0.1
	// stallGapReportMinMS records PTS gaps larger than ~3 nominal frames.
	stallGapReportMinMS = 100.0

	contactTileCount = 12
	contactTileW     = analysisWidth
	contactTileH     = analysisHeight
)

// TimeSegment is a [start,end] interval in source presentation seconds.
type TimeSegment struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// Stall records one abnormal presentation-timestamp gap. ts is the PTS at
// which the gap starts (the last frame before the missing interval).
type Stall struct {
	TS    float64 `json:"ts"`
	GapMS float64 `json:"gap_ms"`
}

// MeasuredMetrics is the quantitative result of decoding the source.
type MeasuredMetrics struct {
	DecodedFrames      int           `json:"decoded_frames"`
	RealChangeFPS      float64       `json:"real_change_fps"`
	BlackRatio         float64       `json:"black_ratio"`
	BlackSegments      []TimeSegment `json:"black_segments"`
	FreezeSegments     []TimeSegment `json:"freeze_segments"`
	Stalls             []Stall       `json:"stalls"`
	MeanFrameDelta     float64       `json:"mean_frame_delta"`
	OrientationHint    string        `json:"orientation_hint"`
	TimestampGapsP95MS float64       `json:"timestamp_gaps_p95_ms"`
}

// streamAnalyzer consumes decoded RGB24 frames in presentation order.
type streamAnalyzer struct {
	width  int
	height int

	nominalFPS float64
	frameDur   float64

	n           int
	prevLuma    []float64
	curLuma     []float64
	deltaSum    float64
	changeEdges int

	blackPixelsTotal int64
	totalPixels      int64
	blackFrames      int

	gapMS []float64

	blackSegments  []TimeSegment
	freezeSegments []TimeSegment
	stalls         []Stall

	inBlack    bool
	blackStart int

	inFreeze    bool
	freezeStart int

	prevBlack  bool
	lastPTSVal float64
	pts        []float64

	// Contact-sheet candidates kept at an even stride.
	sheetStride     int
	sheetCandidates [][]byte
	sheetPTS        []float64
}

func newStreamAnalyzer(nominalFPS float64, estimatedFrames int) *streamAnalyzer {
	if nominalFPS <= 0 || math.IsNaN(nominalFPS) {
		nominalFPS = 30
	}
	stride := 1
	if estimatedFrames > contactTileCount {
		stride = int(math.Ceil(float64(estimatedFrames) / float64(contactTileCount)))
		if stride < 1 {
			stride = 1
		}
	}
	return &streamAnalyzer{
		width:          analysisWidth,
		height:         analysisHeight,
		nominalFPS:     nominalFPS,
		frameDur:       1 / nominalFPS,
		prevLuma:       make([]float64, analysisWidth*analysisHeight),
		curLuma:        make([]float64, analysisWidth*analysisHeight),
		sheetStride:    stride,
		blackSegments:  []TimeSegment{},
		freezeSegments: []TimeSegment{},
		stalls:         []Stall{},
		gapMS:          []float64{},
	}
}

// observe ingests one RGB24 frame (length width*height*3) with its PTS seconds.
func (a *streamAnalyzer) observe(rgb []byte, pts float64) {
	w, h := a.width, a.height
	pixels := w * h
	a.n++
	idx := a.n - 1
	a.pts = append(a.pts, pts)

	// Luma and per-pixel black classification.
	blackPixels := 0
	for p := 0; p < pixels; p++ {
		r := float64(rgb[p*3])
		g := float64(rgb[p*3+1])
		b := float64(rgb[p*3+2])
		y := 0.299*r + 0.587*g + 0.114*b
		a.curLuma[p] = y
		if y <= blackPixelLumaMax {
			blackPixels++
		}
	}
	a.blackPixelsTotal += int64(blackPixels)
	a.totalPixels += int64(pixels)
	blackRatio := float64(blackPixels) / float64(pixels)
	isBlack := blackRatio >= blackFrameRatioMin
	if isBlack {
		a.blackFrames++
	}

	// Frame-to-frame mean luma delta.
	delta := 0.0
	if idx > 0 {
		sum := 0.0
		for p := 0; p < pixels; p++ {
			d := a.curLuma[p] - a.prevLuma[p]
			if d < 0 {
				d = -d
			}
			sum += d
		}
		delta = sum / float64(pixels)
		a.deltaSum += delta
		if delta >= frameChangeDeltaMin {
			a.changeEdges++
		}

		prevPTS := a.lastPTS()
		gap := pts - prevPTS
		gapMS := gap * 1000
		if gapMS < 0 {
			gapMS = 0
		}
		a.gapMS = append(a.gapMS, gapMS)
		if gapMS >= stallGapReportMinMS {
			a.stalls = append(a.stalls, Stall{
				TS:    roundTo(prevPTS, 3),
				GapMS: roundTo(gapMS, 1),
			})
		}

		// Freeze run: consecutive static edges over non-black pictures.
		static := delta < frameChangeDeltaMin
		bothNonBlack := !a.prevBlack && !isBlack
		if static && bothNonBlack {
			if !a.inFreeze {
				a.inFreeze = true
				a.freezeStart = idx - 1 // first frame of the held picture
			}
		} else if a.inFreeze {
			a.closeFreeze(idx - 1)
		}
	}

	// Black run tracking.
	if isBlack && !a.inBlack {
		a.inBlack = true
		a.blackStart = idx
	} else if !isBlack && a.inBlack {
		a.closeBlack(idx - 1)
	}

	// Contact-sheet candidate sampling at the precomputed stride.
	if idx%a.sheetStride == 0 && len(a.sheetCandidates) < contactTileCount*2 {
		cp := make([]byte, len(rgb))
		copy(cp, rgb)
		a.sheetCandidates = append(a.sheetCandidates, cp)
		a.sheetPTS = append(a.sheetPTS, pts)
	}

	copy(a.prevLuma, a.curLuma)
	a.prevBlack = isBlack
	a.lastPTSVal = pts
}

// prevBlack / lastPTSVal are kept as fields via the embedded state below.
// (Declared explicitly in the struct to keep observe readable.)

func (a *streamAnalyzer) lastPTS() float64 { return a.lastPTSVal }

func (a *streamAnalyzer) closeBlack(lastIdx int) {
	startPTS := a.ptsAt(a.blackStart)
	endPTS := a.ptsAt(lastIdx) + a.frameDur
	a.inBlack = false
	if endPTS-startPTS >= segmentMinSec {
		a.blackSegments = append(a.blackSegments, TimeSegment{
			Start: roundTo(startPTS, 3),
			End:   roundTo(endPTS, 3),
		})
	}
}

func (a *streamAnalyzer) closeFreeze(lastFrameIdx int) {
	startPTS := a.ptsAt(a.freezeStart)
	endPTS := a.ptsAt(lastFrameIdx) + a.frameDur
	a.inFreeze = false
	if endPTS-startPTS >= segmentMinSec {
		seg := TimeSegment{
			Start: roundTo(startPTS, 3),
			End:   roundTo(endPTS, 3),
		}
		// Merge adjacent freeze segments separated only by a single keyframe
		// quantization edge (<= 1.5 frame durations) so different ffmpeg/x264
		// builds report one contiguous static run instead of splitting at IDR.
		if n := len(a.freezeSegments); n > 0 && seg.Start-a.freezeSegments[n-1].End <= a.frameDur*1.5 {
			a.freezeSegments[n-1].End = seg.End
			return
		}
		a.freezeSegments = append(a.freezeSegments, seg)
	}
}

// ptsAt returns the PTS of a frame index. The decoder pairs PTS values by
// order; when PTS metadata is unavailable the nominal cadence is used.
func (a *streamAnalyzer) ptsAt(idx int) float64 {
	if idx >= 0 && idx < len(a.pts) {
		return a.pts[idx]
	}
	return float64(idx) * a.frameDur
}

// finish closes open runs and computes the final metrics.
func (a *streamAnalyzer) finish(orientation string) *MeasuredMetrics {
	if a.inBlack {
		a.closeBlack(a.n - 1)
	}
	if a.inFreeze {
		a.closeFreeze(a.n - 1)
	}

	m := &MeasuredMetrics{
		DecodedFrames:   a.n,
		BlackSegments:   a.blackSegments,
		FreezeSegments:  a.freezeSegments,
		Stalls:          a.stalls,
		OrientationHint: orientation,
	}
	if m.OrientationHint == "" {
		m.OrientationHint = "none"
	}
	if a.totalPixels > 0 {
		// black_ratio is the timeline share of fully-black frames (the cast
		// failure mode), not the average near-black pixel share: test patterns
		// and dark UI legitimately contain large black regions.
		m.BlackRatio = roundTo(float64(a.blackFrames)/float64(a.n), 4)
	}
	if a.n > 1 {
		m.MeanFrameDelta = roundTo(a.deltaSum/float64(a.n-1), 3)
		span := 0.0
		if len(a.pts) >= a.n && a.pts[a.n-1] > a.pts[0] {
			span = a.pts[a.n-1] - a.pts[0]
		} else {
			span = float64(a.n-1) * a.frameDur
		}
		if span > 0 {
			m.RealChangeFPS = roundTo(float64(a.changeEdges)/span, 2)
		}
		m.TimestampGapsP95MS = roundTo(percentile(a.gapMS, 0.95), 2)
	}
	return m
}

// writeContactSheet composes up to 12 sampled RGB frames into one JPEG sheet.
// It returns the sheet path and decoded dimensions for evidence checks.
func (a *streamAnalyzer) writeContactSheet(outDir string) (string, int, int, int64, error) {
	if len(a.sheetCandidates) == 0 {
		return "", 0, 0, 0, nil
	}
	tiles := a.sheetCandidates
	if len(tiles) > contactTileCount {
		// Evenly subsample the candidates to exactly contactTileCount.
		picked := make([][]byte, 0, contactTileCount)
		for i := 0; i < contactTileCount; i++ {
			idx := int(math.Round(float64(i) * float64(len(tiles)-1) / float64(contactTileCount-1)))
			picked = append(picked, tiles[idx])
		}
		tiles = picked
	}
	n := len(tiles)
	cols := 4
	if n < 8 {
		cols = 3
	}
	if n <= 3 {
		cols = n
	}
	rows := (n + cols - 1) / cols
	sheetW := cols * contactTileW
	sheetH := rows * contactTileH
	img := image.NewRGBA(image.Rect(0, 0, sheetW, sheetH))
	// Fill background black (RGBA zero value is transparent; set opaque black).
	for i := range img.Pix {
		img.Pix[i] = 0
	}
	for t, rgb := range tiles {
		cx := (t % cols) * contactTileW
		cy := (t / cols) * contactTileH
		for y := 0; y < contactTileH; y++ {
			for x := 0; x < contactTileW; x++ {
				src := (y*contactTileW + x) * 3
				dst := ((cy+y)*sheetW + (cx + x)) * 4
				img.Pix[dst] = rgb[src]
				img.Pix[dst+1] = rgb[src+1]
				img.Pix[dst+2] = rgb[src+2]
				img.Pix[dst+3] = 255
			}
		}
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", 0, 0, 0, err
	}
	path := filepath.Join(outDir, "contact-sheet-01.jpg")
	f, err := os.Create(path)
	if err != nil {
		return "", 0, 0, 0, err
	}
	defer f.Close()
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 82}); err != nil {
		return "", 0, 0, 0, err
	}
	st, err := os.Stat(path)
	if err != nil {
		return "", 0, 0, 0, err
	}
	if cf, err := os.Open(path); err == nil {
		cfg, _, derr := image.DecodeConfig(cf)
		_ = cf.Close()
		if derr == nil {
			return path, cfg.Width, cfg.Height, st.Size(), nil
		}
	}
	return path, sheetW, sheetH, st.Size(), nil
}

func percentile(sortedValues []float64, p float64) float64 {
	if len(sortedValues) == 0 {
		return 0
	}
	v := append([]float64(nil), sortedValues...)
	sort.Float64s(v)
	if len(v) == 1 {
		return v[0]
	}
	pos := p * float64(len(v)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return v[lo]
	}
	frac := pos - float64(lo)
	return v[lo]*(1-frac) + v[hi]*frac
}

func roundTo(v float64, digits int) float64 {
	pow := math.Pow(10, float64(digits))
	return math.Round(v*pow) / pow
}
