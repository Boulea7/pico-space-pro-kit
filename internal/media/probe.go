package media

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Sentinel errors for the command layer to map to deterministic exit codes.
var (
	ErrToolMissing   = errors.New("required media tool (ffmpeg/ffprobe/swift) not found in PATH")
	ErrNotImage      = errors.New("path is not a decodable still image")
	ErrUndecodable   = errors.New("media file could not be decoded")
	ErrNotVideo      = errors.New("path is not a video")
	ErrManifestWrite = errors.New("manifest write could not be verified")
)

// videoProbe is the parsed ffprobe stream subset.
type videoProbe struct {
	Codec       string
	Width       int
	Height      int
	DurationSec float64
	FPS         float64
	FrameCount  int
	Orientation string
	Raw         map[string]any
}

type ffprobeSideData struct {
	DataType      string  `json:"side_data_type"`
	Rotation      float64 `json:"rotation"`
	DisplayMatrix string  `json:"displaymatrix"`
}

type ffprobeStream struct {
	CodecName    string            `json:"codec_name"`
	CodecType    string            `json:"codec_type"`
	Width        int               `json:"width"`
	Height       int               `json:"height"`
	RFrameRate   string            `json:"r_frame_rate"`
	AvgFrameRate string            `json:"avg_frame_rate"`
	NbFrames     string            `json:"nb_frames"`
	Duration     string            `json:"duration"`
	Tags         map[string]string `json:"tags"`
	SideDataList []ffprobeSideData `json:"side_data_list"`
}

type ffprobeOutput struct {
	Streams []ffprobeStream `json:"streams"`
	Format  struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

// CheckTools verifies ffmpeg and ffprobe are reachable through the runner.
func (e *Engine) CheckTools(ctx context.Context) error {
	for _, bin := range []string{"ffprobe", "ffmpeg"} {
		if _, err := e.Runner.LookPath(bin); err != nil {
			return fmt.Errorf("%w: %s", ErrToolMissing, bin)
		}
	}
	return nil
}

// ProbeVideo runs ffprobe and extracts the video stream assertions.
func (e *Engine) ProbeVideo(ctx context.Context, path string) (*videoProbe, error) {
	res, err := e.Runner.Run(ctx, "ffprobe",
		"-v", "error", "-print_format", "json",
		"-show_format", "-show_streams", path)
	if err != nil && res.ExitCode != 0 {
		return nil, fmt.Errorf("%w: ffprobe failed: %s", ErrUndecodable, strings.TrimSpace(res.Stderr))
	}
	if strings.TrimSpace(res.Stdout) == "" {
		return nil, fmt.Errorf("%w: ffprobe returned no data for %s", ErrUndecodable, path)
	}
	var out ffprobeOutput
	if jerr := json.Unmarshal([]byte(res.Stdout), &out); jerr != nil {
		return nil, fmt.Errorf("%w: bad ffprobe JSON: %v", ErrUndecodable, jerr)
	}
	var vs *ffprobeStream
	for i := range out.Streams {
		if out.Streams[i].CodecType == "video" {
			vs = &out.Streams[i]
			break
		}
	}
	if vs == nil {
		return nil, fmt.Errorf("%w: no video stream in %s", ErrUndecodable, path)
	}
	p := &videoProbe{
		Codec:       vs.CodecName,
		Width:       vs.Width,
		Height:      vs.Height,
		Orientation: OrientationFromProbe(vs.Tags, vs.SideDataList),
		Raw:         map[string]any{},
	}
	p.DurationSec = parseFloatLoose(vs.Duration)
	if p.DurationSec == 0 {
		p.DurationSec = parseFloatLoose(out.Format.Duration)
	}
	p.FPS = parseFrameRate(vs.AvgFrameRate)
	if p.FPS == 0 {
		p.FPS = parseFrameRate(vs.RFrameRate)
	}
	p.FrameCount = parseIntLoose(vs.NbFrames)
	if p.FrameCount == 0 && p.DurationSec > 0 && p.FPS > 0 {
		p.FrameCount = int(p.DurationSec*p.FPS + 0.5)
	}
	// Preserve a compact raw view for `media probe --json` consumers.
	p.Raw["codec_name"] = vs.CodecName
	p.Raw["width"] = vs.Width
	p.Raw["height"] = vs.Height
	p.Raw["r_frame_rate"] = vs.RFrameRate
	p.Raw["avg_frame_rate"] = vs.AvgFrameRate
	p.Raw["nb_frames"] = vs.NbFrames
	if len(vs.Tags) > 0 {
		p.Raw["tags"] = vs.Tags
	}
	return p, nil
}

// OrientationFromProbe normalizes legacy rotate tags and display-matrix side
// data to "normal|90|180|270" (unknown when no rotation is signalled).
func OrientationFromProbe(tags map[string]string, sideData []ffprobeSideData) string {
	raw := 0.0
	found := false
	if tags != nil {
		if r, ok := tags["rotate"]; ok {
			if v := parseFloatLoose(r); v != 0 {
				raw = v
				found = true
			}
		}
	}
	for _, sd := range sideData {
		if sd.DataType == "Display Matrix" && sd.Rotation != 0 {
			raw = sd.Rotation
			found = true
		}
	}
	if !found {
		return "normal"
	}
	norm := ((int(mathRound(raw)) % 360) + 360) % 360
	switch norm {
	case 0:
		return "normal"
	case 90:
		return "90"
	case 180:
		return "180"
	case 270:
		return "270"
	default:
		return "unknown"
	}
}

func mathRound(v float64) int {
	if v >= 0 {
		return int(v + 0.5)
	}
	return int(v - 0.5)
}

func parseFrameRate(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "0/0" {
		return 0
	}
	if strings.Contains(s, "/") {
		parts := strings.SplitN(s, "/", 2)
		num := parseFloatLoose(parts[0])
		den := parseFloatLoose(parts[1])
		if den != 0 {
			return num / den
		}
		return 0
	}
	return parseFloatLoose(s)
}

func parseFloatLoose(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v
}

func parseIntLoose(s string) int {
	s = strings.TrimSpace(s)
	if s == "" || s == "N/A" {
		return 0
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return v
}

var (
	reBlackStart    = regexp.MustCompile(`black_start:([0-9.]+)`)
	reBlackEnd      = regexp.MustCompile(`black_end:([0-9.]+)`)
	reBlackDuration = regexp.MustCompile(`black_duration:([0-9.]+)`)
	reFreezeStart   = regexp.MustCompile(`freeze_start:\s*([0-9.]+)`)
	reFreezeEnd     = regexp.MustCompile(`freeze_end:\s*([0-9.]+)`)
	reFreezeDur     = regexp.MustCompile(`freeze_duration:\s*([0-9.]+)`)
)

// DetectBlack runs the blackdetect filter and returns black segments.
func (e *Engine) DetectBlack(ctx context.Context, path string, minDuration, pixTh float64) ([]Segment, error) {
	args := []string{"-hide_banner", "-i", path,
		"-vf", fmt.Sprintf("blackdetect=d=%.3f:pix_th=%.2f", minDuration, pixTh),
		"-an", "-f", "null", "-"}
	res, err := e.Runner.Run(ctx, "ffmpeg", args...)
	if err != nil && res.ExitCode != 0 {
		return nil, fmt.Errorf("%w: blackdetect failed: %s", ErrUndecodable, strings.TrimSpace(res.Stderr))
	}
	return parseBlackDetect(res.Stderr), nil
}

// parseBlackDetect parses ffmpeg blackdetect stderr lines.
func parseBlackDetect(stderr string) []Segment {
	var segs []Segment
	for _, line := range strings.Split(stderr, "\n") {
		if !strings.Contains(line, "blackdetect") || !strings.Contains(line, "black_start") {
			continue
		}
		start := parseFloatLoose(reBlackStart.FindStringSubmatch(line)[1])
		end := 0.0
		dur := 0.0
		if m := reBlackEnd.FindStringSubmatch(line); len(m) == 2 {
			end = parseFloatLoose(m[1])
		}
		if m := reBlackDuration.FindStringSubmatch(line); len(m) == 2 {
			dur = parseFloatLoose(m[1])
		}
		if end == 0 && dur > 0 {
			end = start + dur
		}
		if dur == 0 && end > start {
			dur = end - start
		}
		segs = append(segs, Segment{Start: start, End: end, Duration: dur})
	}
	return segs
}

// DetectFreeze runs the freezedetect filter and returns freeze segments.
// Segments that run to EOF only emit freeze_start; the caller closes them at
// the probe duration.
func (e *Engine) DetectFreeze(ctx context.Context, path string, detectMinSec float64) ([]Segment, error) {
	args := []string{"-hide_banner", "-i", path,
		"-vf", fmt.Sprintf("freezedetect=n=-60dB:d=%.3f", detectMinSec),
		"-an", "-f", "null", "-"}
	res, err := e.Runner.Run(ctx, "ffmpeg", args...)
	if err != nil && res.ExitCode != 0 {
		return nil, fmt.Errorf("%w: freezedetect failed: %s", ErrUndecodable, strings.TrimSpace(res.Stderr))
	}
	return parseFreezeDetect(res.Stderr), nil
}

// parseFreezeDetect parses freezedetect stderr, pairing start/end events.
func parseFreezeDetect(stderr string) []Segment {
	var segs []Segment
	var openStart float64
	haveOpen := false
	flush := func(end, dur float64) {
		if !haveOpen {
			return
		}
		if dur == 0 && end > openStart {
			dur = end - openStart
		}
		segs = append(segs, Segment{Start: openStart, End: end, Duration: dur})
		haveOpen = false
	}
	for _, line := range strings.Split(stderr, "\n") {
		if !strings.Contains(line, "freeze_") {
			continue
		}
		if m := reFreezeStart.FindStringSubmatch(line); len(m) == 2 {
			// A new start without a prior end closes the previous at its start.
			if haveOpen {
				flush(openStart, 0)
			}
			openStart = parseFloatLoose(m[1])
			haveOpen = true
		}
		if m := reFreezeEnd.FindStringSubmatch(line); len(m) == 2 {
			end := parseFloatLoose(m[1])
			dur := 0.0
			if dm := reFreezeDur.FindStringSubmatch(line); len(dm) == 2 {
				dur = parseFloatLoose(dm[1])
			}
			flush(end, dur)
		}
	}
	// Unclosed segment reaches EOF; caller fills end via CloseOpenFreeze.
	if haveOpen {
		segs = append(segs, Segment{Start: openStart, End: 0, Duration: 0})
	}
	return segs
}

// CloseOpenFreeze closes any freeze segment with End==0 at duration.
func CloseOpenFreeze(segs []Segment, duration float64) []Segment {
	for i := range segs {
		if segs[i].End == 0 {
			segs[i].End = duration
			segs[i].Duration = duration - segs[i].Start
			if segs[i].Duration < 0 {
				segs[i].Duration = 0
			}
		}
	}
	return segs
}

// FrameDiffResult holds adjacent-frame pixel-difference statistics.
type FrameDiffResult struct {
	SampleWidth    int
	SampleHeight   int
	SampleFrames   int
	MeanDelta      float64 // mean over pairs of mean abs luma diff (0..255)
	MaxStallMS     int64   // longest run of near-identical sampled pairs
	StallPairCount int
}

// stallDeltaThreshold is the mean per-pixel luma difference (0..255) below
// which two sampled frames count as a stall. H.264 noise on static content
// stays well under 0.5 at 64px grayscale; true motion is typically >0.8.
const stallDeltaThreshold = 0.5

// FrameDiffs extracts small grayscale frames at sampleFPS and computes
// adjacent-frame differences and stall runs entirely in Go.
func (e *Engine) FrameDiffs(ctx context.Context, path string, sampleFPS float64, width int) (*FrameDiffResult, error) {
	if sampleFPS <= 0 {
		sampleFPS = 10
	}
	if width <= 0 {
		width = 64
	}
	vf := fmt.Sprintf("fps=%.2f,scale=%d:-1,format=gray", sampleFPS, width)
	res, err := e.Runner.Run(ctx, "ffmpeg",
		"-v", "error", "-i", path, "-vf", vf,
		"-f", "rawvideo", "-",
	)
	if err != nil && res.ExitCode != 0 {
		return nil, fmt.Errorf("%w: frame extraction failed: %s", ErrUndecodable, strings.TrimSpace(res.Stderr))
	}
	raw := []byte(res.Stdout)
	// Determine sample height from the first frame using ffprobe aspect ratio.
	probe, perr := e.ProbeVideo(ctx, path)
	h := 0
	if perr == nil && probe.Width > 0 && probe.Height > 0 {
		h = int(float64(probe.Height)*float64(width)/float64(probe.Width) + 0.5)
		// scale with -1 rounds to even for yuv; raw gray has no chroma so the
		// filter output height is what matters; derive from byte length below.
	}
	if h <= 0 {
		h = width * 3 / 4
	}
	frameSize := width * h
	n := len(raw) / frameSize
	if n == 0 {
		// Try to infer height from total length and a plausible frame count.
		for candidate := h; candidate >= 1; candidate-- {
			fs := width * candidate
			if len(raw)%fs == 0 && len(raw)/fs >= 1 {
				h = candidate
				frameSize = fs
				n = len(raw) / fs
				break
			}
		}
	}
	if n < 2 {
		return &FrameDiffResult{SampleWidth: width, SampleHeight: h, SampleFrames: n}, nil
	}
	deltas := make([]float64, 0, n-1)
	stallRun := 0
	maxRun := 0
	stallPairs := 0
	var sum float64
	for i := 1; i < n; i++ {
		a := raw[(i-1)*frameSize : i*frameSize]
		b := raw[i*frameSize : (i+1)*frameSize]
		var diffSum int64
		for j := 0; j < frameSize; j++ {
			d := int(b[j]) - int(a[j])
			if d < 0 {
				d = -d
			}
			diffSum += int64(d)
		}
		mean := float64(diffSum) / float64(frameSize)
		deltas = append(deltas, mean)
		sum += mean
		if mean < stallDeltaThreshold {
			stallRun++
			stallPairs++
			if stallRun > maxRun {
				maxRun = stallRun
			}
		} else {
			stallRun = 0
		}
	}
	intervalMS := int64(1000 / sampleFPS)
	return &FrameDiffResult{
		SampleWidth:    width,
		SampleHeight:   h,
		SampleFrames:   n,
		MeanDelta:      sum / float64(len(deltas)),
		MaxStallMS:     int64(maxRun) * intervalMS,
		StallPairCount: stallPairs,
	}, nil
}

// transcodeFirstFramePNG decodes the first frame of an image/video to a temp PNG.
func (e *Engine) transcodeFirstFramePNG(ctx context.Context, path string) (string, func(), error) {
	tmp, err := os.CreateTemp("", "spacepro-media-frame-*.png")
	if err != nil {
		return "", func() {}, err
	}
	out := tmp.Name()
	_ = tmp.Close()
	res, err := e.Runner.Run(ctx, "ffmpeg",
		"-y", "-v", "error", "-i", path,
		"-frames:v", "1", "-pix_fmt", "rgb24", out)
	if err != nil && res.ExitCode != 0 {
		_ = os.Remove(out)
		return "", func() { _ = os.Remove(out) }, fmt.Errorf("%w: ffmpeg decode failed: %s", ErrUndecodable, strings.TrimSpace(res.Stderr))
	}
	if _, err := os.Stat(out); err != nil {
		return "", func() {}, fmt.Errorf("%w: no frame produced for %s", ErrUndecodable, path)
	}
	return out, func() { _ = os.Remove(out) }, nil
}

// VideoFrame is one extracted OCR frame with its approximate source timestamp.
type VideoFrame struct {
	Path  string
	AtSec float64
}

// ExtractVideoFrames extracts up to count evenly spaced frames as PNG files in
// a new temporary directory. The returned cleanup removes the directory.
func (e *Engine) ExtractVideoFrames(ctx context.Context, path string, count int) ([]VideoFrame, func(), error) {
	if count <= 0 {
		count = 8
	}
	dir, err := os.MkdirTemp("", "spacepro-media-ocr-*")
	if err != nil {
		return nil, func() {}, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	probe, perr := e.ProbeVideo(ctx, path)
	dur := 0.0
	if perr == nil {
		dur = probe.DurationSec
	}
	// Use fps selection via select filter on evenly spaced timestamps when the
	// duration is known; otherwise extract at 1 fps and take what we get.
	if dur > 0 {
		// Pick count timestamps across [0, duration], extract each with -ss.
		var frames []VideoFrame
		for i := 0; i < count; i++ {
			at := 0.0
			if count > 1 {
				at = dur * float64(i) / float64(count-1)
			}
			out := filepath.Join(dir, fmt.Sprintf("frame-%02d.png", i))
			res, rerr := e.Runner.Run(ctx, "ffmpeg",
				"-y", "-v", "error", "-ss", strconv.FormatFloat(at, 'f', 3, 64),
				"-i", path, "-frames:v", "1", out)
			if rerr != nil || res.ExitCode != 0 {
				continue
			}
			if _, statErr := os.Stat(out); statErr == nil {
				frames = append(frames, VideoFrame{Path: out, AtSec: at})
			}
		}
		if len(frames) == 0 {
			cleanup()
			return nil, func() {}, fmt.Errorf("%w: could not extract OCR frames from %s", ErrUndecodable, path)
		}
		return frames, cleanup, nil
	}
	// Fallback: grab first count frames at 1 fps.
	pat := filepath.Join(dir, "frame-%02d.png")
	res, err := e.Runner.Run(ctx, "ffmpeg", "-y", "-v", "error", "-i", path,
		"-vf", fmt.Sprintf("fps=1"), "-frames:v", strconv.Itoa(count), pat)
	if err != nil && res.ExitCode != 0 {
		cleanup()
		return nil, func() {}, fmt.Errorf("%w: frame extraction failed: %s", ErrUndecodable, strings.TrimSpace(res.Stderr))
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "frame-*.png"))
	sort.Strings(matches)
	frames := make([]VideoFrame, 0, len(matches))
	for i, m := range matches {
		frames = append(frames, VideoFrame{Path: m, AtSec: float64(i)})
	}
	if len(frames) == 0 {
		cleanup()
		return nil, func() {}, fmt.Errorf("%w: no OCR frames from %s", ErrUndecodable, path)
	}
	return frames, cleanup, nil
}
