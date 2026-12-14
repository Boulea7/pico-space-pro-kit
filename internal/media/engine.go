package media

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Engine bundles the subprocess runner, OCR provider, and brand lexicon used by
// every media command. All external interaction goes through interfaces so the
// whole package is testable offline with cli.FakeRunner and fake OCR providers.
type Engine struct {
	Runner       ToolRunner
	OCR          OCRProvider
	BrandLexicon []string
}

// NewEngine builds the production engine: os/exec runner and the embedded
// Swift Vision OCR helper.
func NewEngine(r ToolRunner) *Engine {
	e := &Engine{Runner: r, BrandLexicon: append([]string(nil), defaultBrandLexicon...)}
	e.OCR = NewSwiftVisionOCR(r)
	return e
}

// OCRStatus reports whether OCR can run and which mode is effective.
type OCRStatus struct {
	Available bool
	Enabled   bool
	Mode      string // auto | on | off
	Warning   string
}

// ResolveOCR decides the effective OCR mode from the --ocr/--no-ocr flags and
// host capability. Vision unavailable degrades to a warning, never a hard gate
// failure (the spec's macOS default is on but CI Linux hosts have no Swift).
func (e *Engine) ResolveOCR(ctx context.Context, mode string) OCRStatus {
	if strings.TrimSpace(mode) == "" {
		mode = "auto"
	}
	st := OCRStatus{Mode: mode}
	if e.OCR != nil {
		st.Available = e.OCR.Available(ctx)
	}
	switch mode {
	case "off":
		st.Enabled = false
	case "on":
		st.Enabled = true
		if !st.Available {
			st.Warning = "OCR requested (--ocr) but the Swift Vision helper is unavailable on this host; OCR checks were skipped"
		}
	default: // auto
		st.Enabled = st.Available
		if !st.Available {
			st.Warning = "Swift Vision OCR unavailable (swift not found); OCR privacy checks skipped — install Xcode Command Line Tools on macOS to enable"
		}
	}
	return st
}

// ProbeFile builds the `media probe` report for one path: hash, magic kind,
// decodeability, image metrics/EXIF or ffprobe video assertions.
func (e *Engine) ProbeFile(ctx context.Context, path string) (*ProbeReport, error) {
	sha, size, err := HashFile(path)
	if err != nil {
		return nil, fmt.Errorf("hash %s: %w", path, err)
	}
	head, _ := ReadMagic(path)
	mediaType, format := MagicKind(head)
	rep := &ProbeReport{
		Path:      path,
		SHA256:    sha,
		Bytes:     size,
		MediaType: mediaType,
	}

	switch mediaType {
	case MediaTypeImage:
		img, metrics, derr := e.decodeImageFile(ctx, path)
		if derr == nil {
			rep.Decodable = true
			rep.Width = metrics.Width
			rep.Height = metrics.Height
			_ = img
		} else {
			// Stdlib config probe gives a clearer error for plain PNG/JPEG.
			if w, h, cerr := DecodeConfigSafe(path); cerr == nil {
				rep.Width, rep.Height, rep.Decodable = w, h, true
			}
		}
		rep.EXIF = ParseJPEGEXIF(path)
		if ori, ok := OrientationFromEXIF(rep.EXIF); ok {
			rep.Orientation = ori
		}
		if format != "" && format != "unknown" && format != "text" {
			rep.ProbeRaw = map[string]any{"format": format}
		}
	case MediaTypeVideo:
		p, perr := e.ProbeVideo(ctx, path)
		if perr != nil {
			return rep, perr
		}
		rep.Decodable = true
		rep.Width = p.Width
		rep.Height = p.Height
		rep.DurationSec = p.DurationSec
		rep.FPS = p.FPS
		rep.Codec = p.Codec
		rep.FrameCount = p.FrameCount
		rep.Orientation = p.Orientation
		rep.ProbeRaw = p.Raw
	default:
		// Unknown magic (e.g. a 50-byte text message saved as fake.png).
		rep.Decodable = false
	}
	return rep, nil
}

// FramesOptions configures the `media frames` analysis.
type FramesOptions struct {
	FreezeMinSec float64
	BlackMinSec  float64
	BlackPixTh   float64
	SampleFPS    float64
	SampleWidth  int
}

// DefaultFramesOptions returns the frame-analysis defaults shared by gate and
// the standalone frames command.
func DefaultFramesOptions() FramesOptions {
	return FramesOptions{
		FreezeMinSec: 0.5,
		BlackMinSec:  0.1,
		BlackPixTh:   0.10,
		SampleFPS:    10,
		SampleWidth:  64,
	}
}

// AnalyzeFrames runs blackdetect, freezedetect and adjacent-frame delta
// analysis for one video and returns the `media frames` payload.
func (e *Engine) AnalyzeFrames(ctx context.Context, path string, opts FramesOptions) (*FramesReport, error) {
	if err := e.CheckTools(ctx); err != nil {
		return nil, err
	}
	p, err := e.ProbeVideo(ctx, path)
	if err != nil {
		return nil, err
	}
	blacks, err := e.DetectBlack(ctx, path, opts.BlackMinSec, opts.BlackPixTh)
	if err != nil {
		return nil, err
	}
	freezes, err := e.DetectFreeze(ctx, path, opts.FreezeMinSec)
	if err != nil {
		return nil, err
	}
	freezes = CloseOpenFreeze(freezes, p.DurationSec)
	diff, err := e.FrameDiffs(ctx, path, opts.SampleFPS, opts.SampleWidth)
	if err != nil {
		return nil, err
	}
	blackRatio := SegmentsRatio(blacks, p.DurationSec)
	if blacks == nil {
		blacks = []Segment{}
	}
	if freezes == nil {
		freezes = []Segment{}
	}
	return &FramesReport{
		Path:           path,
		MediaType:      MediaTypeVideo,
		Decodable:      true,
		Width:          p.Width,
		Height:         p.Height,
		DurationSec:    p.DurationSec,
		FPS:            p.FPS,
		FrameCount:     p.FrameCount,
		Orientation:    p.Orientation,
		BlackRatio:     blackRatio,
		BlackSegments:  blacks,
		FreezeSegments: freezes,
		MeanFrameDelta: diff.MeanDelta,
		MaxStallMS:     diff.MaxStallMS,
		SampleFPS:      opts.SampleFPS,
		SampleFrames:   diff.SampleFrames,
	}, nil
}

// SegmentsRatio returns the fraction of duration covered by segments, clamped
// to [0,1]. Overlapping segments are summed (filters do not overlap in practice).
func SegmentsRatio(segs []Segment, duration float64) float64 {
	if duration <= 0 {
		var total float64
		for _, s := range segs {
			total += s.Duration
		}
		return clamp01(total)
	}
	var total float64
	for _, s := range segs {
		d := s.Duration
		if d <= 0 && s.End > s.Start {
			d = s.End - s.Start
		}
		total += d
	}
	return clamp01(total / duration)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// LongestSegment returns the longest segment duration (0 for empty).
func LongestSegment(segs []Segment) float64 {
	best := 0.0
	for _, s := range segs {
		d := s.Duration
		if d <= 0 && s.End > s.Start {
			d = s.End - s.Start
		}
		if d > best {
			best = d
		}
	}
	return best
}

// OrientationFromEXIF maps the EXIF Orientation tag (1..8) to the normalized
// orientation vocabulary used by the JSON report.
func OrientationFromEXIF(exif map[string]any) (string, bool) {
	if exif == nil {
		return "", false
	}
	v, ok := exif["orientation_exif"]
	if !ok {
		return "", false
	}
	n, ok := v.(int)
	if !ok {
		return "", false
	}
	switch n {
	case 1:
		return "normal", true
	case 3:
		return "180", true
	case 6:
		return "90", true
	case 8:
		return "270", true
	default:
		return "unknown", true
	}
}

// ensureDirForFile creates the parent directory of out when it is non-empty.
func ensureParentDir(out string) error {
	dir := filepath.Dir(out)
	if dir == "" || dir == "." {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}

// isNotExist reports whether an error is a missing-path error.
func isNotExist(err error) bool {
	return err != nil && os.IsNotExist(err)
}

// containsCheck reports whether a report has a check with the given id.
func containsCheck(r *FileReport, id string) bool {
	if r == nil {
		return false
	}
	for _, c := range r.Checks {
		if c.ID == id {
			return true
		}
	}
	return false
}

// failedBlockChecks returns the block-severity checks that did not pass.
func failedBlockChecks(r *FileReport) []Check {
	var out []Check
	for _, c := range r.Checks {
		if c.Severity == SeverityBlock && !c.Pass {
			out = append(out, c)
		}
	}
	return out
}

// addCheck appends a check, initializing the slice when needed.
func addCheck(r *FileReport, id, severity string, pass bool, detail string) {
	r.Checks = append(r.Checks, Check{ID: id, Severity: severity, Pass: pass, Detail: detail})
}

// finalizeVerdict sets r.Verdict from its block checks.
func finalizeVerdict(r *FileReport) {
	if len(failedBlockChecks(r)) > 0 {
		r.Verdict = VerdictFail
	} else {
		r.Verdict = VerdictPass
	}
}
