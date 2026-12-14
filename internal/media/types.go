// Package media implements the spacepro `media` group: a pixel-level privacy and
// QC hard gate for store evidence and QA media.
//
// It is built from three real incidents:
//   - a WebP hero preview containing unredacted real person names / personal
//     device labels reached a public main branch and a release tag;
//   - two before/after screenshots with byte-identical SHA-256 were committed as
//     "fixed" evidence even though the pixels never changed (the fix was
//     behavioural);
//   - hundreds of reviewed media files were scattered across /tmp with no
//     manifest, so review conclusions could not be re-checked in CI.
//
// The gate combines content hashing, magic-byte/decode checks, ffprobe/ffmpeg
// video assertions (black frames, freezes, adjacent-frame delta, orientation),
// macOS Vision OCR (embedded Swift helper) with Go-side secret/PII adjudication,
// an atomic SHA-256 review manifest, identical-before/after pair detection, and a
// pure-Go contact sheet. All subprocess access goes through cli.CommandRunner so
// every behaviour is unit-testable offline with a FakeRunner.
package media

import (
	"context"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Media type labels used in JSON reports.
const (
	MediaTypeImage   = "image"
	MediaTypeVideo   = "video"
	MediaTypeUnknown = "unknown"
)

// Manifest status values for a gated file.
const (
	ManifestNew           = "new"
	ManifestRegistered    = "registered"
	ManifestChanged       = "changed"
	ManifestIdenticalPair = "identical_pair"
)

// Verdict values.
const (
	VerdictPass = "pass"
	VerdictFail = "fail"
)

// Check severities. A check with severity "block" and pass=false fails the gate.
const (
	SeverityBlock = "block"
	SeverityWarn  = "warn"
	SeverityInfo  = "info"
)

// OCR hit kinds (the adjudication vocabulary).
const (
	OCRKindSecret = "secret"
	OCRKindPII    = "pii"
	OCRKindSerial = "serial"
	OCRKindBrand  = "brand"
	OCRKindQAText = "qa_text"
)

// Blocking OCR kinds: any hit of these kinds fails the gate.
var blockingOCRKinds = map[string]bool{
	OCRKindSecret: true,
	OCRKindPII:    true,
	OCRKindSerial: true,
}

// ToolRunner is the subprocess abstraction satisfied by cli.CommandRunner and
// *cli.FakeRunner.
type ToolRunner interface {
	Run(ctx context.Context, name string, args ...string) (cli.CmdResult, error)
	LookPath(file string) (string, error)
}

// BBox is a normalized bounding box with top-left origin, each component in 0..1.
type BBox struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"w"`
	Height float64 `json:"h"`
}

// Segment is a time interval in seconds.
type Segment struct {
	Start    float64 `json:"start"`
	End      float64 `json:"end"`
	Duration float64 `json:"duration"`
}

// Check is one machine-readable gate assertion.
type Check struct {
	ID       string `json:"id"`
	Severity string `json:"severity"`
	Pass     bool   `json:"pass"`
	Detail   string `json:"detail"`
}

// OCRHit is an adjudicated OCR finding. The raw recognized text is never stored
// here; Redacted carries a masked representation safe for envelopes and logs.
type OCRHit struct {
	Kind       string  `json:"kind"`
	Confidence float64 `json:"confidence"`
	BBox       BBox    `json:"bbox"`
	Redacted   string  `json:"redacted"`
	AtSec      float64 `json:"at_sec,omitempty"`
	Source     string  `json:"source,omitempty"`
}

// OCRBlock is one raw text block returned by the Vision helper. It stays inside
// the process and is only fed to the adjudicator.
type OCRBlock struct {
	Text       string  `json:"text"`
	Confidence float64 `json:"confidence"`
	BBox       BBox    `json:"bbox"`
	Image      string  `json:"image,omitempty"`
	AtSec      float64 `json:"at_sec,omitempty"`
}

// OCRProvider abstracts the OCR engine (production: Swift Vision; tests: fake).
type OCRProvider interface {
	// Recognize runs OCR on the given image paths and returns raw blocks.
	Recognize(ctx context.Context, images []string) ([]OCRBlock, error)
	// Available reports whether the OCR engine can run on this host.
	Available(ctx context.Context) bool
}

// Options configures a gate run.
type Options struct {
	Recursive        bool
	ManifestPath     string
	AllowlistPath    string
	OCRMode          string // "auto" | "on" | "off"
	BlackRatioMax    float64
	FreezeMinSec     float64
	ContactSheetOut  string
	CI               bool
	BrandLexiconPath string
	VideoOCRFrames   int
	FrameSampleFPS   float64
	FrameSampleWidth int
	NoColor          bool
}

// DefaultOptions returns the documented gate defaults.
func DefaultOptions() Options {
	return Options{
		OCRMode:          "auto",
		BlackRatioMax:    0.5,
		FreezeMinSec:     0.5,
		VideoOCRFrames:   8,
		FrameSampleFPS:   10,
		FrameSampleWidth: 64,
	}
}

// FileReport is the per-file JSON record.
type FileReport struct {
	Path           string         `json:"path"`
	SHA256         string         `json:"sha256"`
	Bytes          int64          `json:"bytes"`
	MediaType      string         `json:"media_type"`
	Decodable      bool           `json:"decodable"`
	Width          int            `json:"width,omitempty"`
	Height         int            `json:"height,omitempty"`
	DurationSec    float64        `json:"duration_sec,omitempty"`
	FPS            float64        `json:"fps,omitempty"`
	Codec          string         `json:"codec,omitempty"`
	FrameCount     int            `json:"frame_count,omitempty"`
	BlackRatio     float64        `json:"black_ratio"`
	BlackSegments  []Segment      `json:"black_segments"`
	FreezeSegments []Segment      `json:"freeze_segments"`
	MeanFrameDelta float64        `json:"mean_frame_delta,omitempty"`
	MaxStallMS     int64          `json:"max_stall_ms,omitempty"`
	Orientation    string         `json:"orientation,omitempty"`
	OCRAvailable   bool           `json:"ocr_available"`
	OCRHits        []OCRHit       `json:"ocr_hits"`
	EXIF           map[string]any `json:"exif,omitempty"`
	ManifestStatus string         `json:"manifest_status"`
	PairedWith     string         `json:"paired_with,omitempty"`
	Checks         []Check        `json:"checks"`
	Verdict        string         `json:"verdict"`
}

// Summary aggregates file verdicts and blocking findings.
type Summary struct {
	Total        int `json:"total"`
	Pass         int `json:"pass"`
	Fail         int `json:"fail"`
	Blocking     int `json:"blocking"`
	OCRHits      int `json:"ocr_hits"`
	BlackFiles   int `json:"black_files"`
	FreezeFiles  int `json:"freeze_files"`
	Unregistered int `json:"unregistered"`
	Changed      int `json:"changed"`
	Pairs        int `json:"identical_pairs"`
}

// GateVerdict is the top-level gate decision.
type GateVerdict struct {
	Passed bool   `json:"passed"`
	Reason string `json:"reason,omitempty"`
}

// GateReport is the canonical `media gate` data payload.
type GateReport struct {
	Command      string              `json:"command"`
	GeneratedAt  string              `json:"generated_at"`
	CI           bool                `json:"ci"`
	Options      GateOptions         `json:"options"`
	Manifest     *ManifestSummary    `json:"manifest,omitempty"`
	Files        []*FileReport       `json:"files"`
	Summary      Summary             `json:"summary"`
	Gate         GateVerdict         `json:"gate"`
	ContactSheet *ContactSheetReport `json:"contact_sheet,omitempty"`
	Warnings     []string            `json:"warnings,omitempty"`
}

// GateOptions is the echoed effective option set.
type GateOptions struct {
	Recursive     bool    `json:"recursive"`
	OCRMode       string  `json:"ocr_mode"`
	BlackRatioMax float64 `json:"black_ratio_max"`
	FreezeMinSec  float64 `json:"freeze_min_sec"`
	Allowlist     string  `json:"allowlist,omitempty"`
	BrandLexicon  string  `json:"brand_lexicon,omitempty"`
}

// ManifestSummary describes the loaded review manifest.
type ManifestSummary struct {
	Path    string `json:"path"`
	Entries int    `json:"entries"`
	Loaded  bool   `json:"loaded"`
}

// ProbeReport is the `media probe` payload.
type ProbeReport struct {
	Path        string         `json:"path"`
	SHA256      string         `json:"sha256"`
	Bytes       int64          `json:"bytes"`
	MediaType   string         `json:"media_type"`
	Decodable   bool           `json:"decodable"`
	Width       int            `json:"width,omitempty"`
	Height      int            `json:"height,omitempty"`
	DurationSec float64        `json:"duration_sec,omitempty"`
	FPS         float64        `json:"fps,omitempty"`
	Codec       string         `json:"codec,omitempty"`
	FrameCount  int            `json:"frame_count,omitempty"`
	Orientation string         `json:"orientation,omitempty"`
	EXIF        map[string]any `json:"exif,omitempty"`
	ProbeRaw    map[string]any `json:"probe_raw,omitempty"`
}

// FramesReport is the `media frames` payload.
type FramesReport struct {
	Path           string    `json:"path"`
	MediaType      string    `json:"media_type"`
	Decodable      bool      `json:"decodable"`
	Width          int       `json:"width,omitempty"`
	Height         int       `json:"height,omitempty"`
	DurationSec    float64   `json:"duration_sec,omitempty"`
	FPS            float64   `json:"fps,omitempty"`
	FrameCount     int       `json:"frame_count,omitempty"`
	Orientation    string    `json:"orientation,omitempty"`
	BlackRatio     float64   `json:"black_ratio"`
	BlackSegments  []Segment `json:"black_segments"`
	FreezeSegments []Segment `json:"freeze_segments"`
	MeanFrameDelta float64   `json:"mean_frame_delta"`
	MaxStallMS     int64     `json:"max_stall_ms"`
	SampleFPS      float64   `json:"sample_fps"`
	SampleFrames   int       `json:"sample_frames"`
}

// OCRImageResult is one image's adjudicated OCR output for `media ocr`.
type OCRImageResult struct {
	Path         string     `json:"path"`
	OCRAvailable bool       `json:"ocr_available"`
	BlockCount   int        `json:"block_count,omitempty"`
	Hits         []OCRHit   `json:"hits"`
	Blocks       []OCRBlock `json:"blocks,omitempty"` // only with --raw
	Error        string     `json:"error,omitempty"`
}

// OCRReport is the `media ocr` payload.
type OCRReport struct {
	Engine string           `json:"engine"`
	Images []OCRImageResult `json:"images"`
	Hits   []OCRHit         `json:"hits"`
}

// ContactTile maps one sheet cell back to its source file.
type ContactTile struct {
	Index  int    `json:"index"`
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// ContactSheetReport is the `media contact-sheet` payload.
type ContactSheetReport struct {
	Out    string        `json:"out"`
	Bytes  int64         `json:"bytes"`
	SHA256 string        `json:"sha256"`
	Width  int           `json:"width"`
	Height int           `json:"height"`
	Cols   int           `json:"cols"`
	Rows   int           `json:"rows"`
	Cell   int           `json:"cell"`
	Tiles  []ContactTile `json:"tiles"`
}

// IconCompareResult is one source-vs-generated icon comparison.
type IconCompareResult struct {
	Source         string `json:"source"`
	Generated      string `json:"generated"`
	SourceSHA      string `json:"source_sha256"`
	GeneratedSHA   string `json:"generated_sha256,omitempty"`
	SourcePHash    string `json:"source_phash"`
	GeneratedPHash string `json:"generated_phash,omitempty"`
	HammingDist    int    `json:"hamming_distance"`
	Threshold      int    `json:"threshold"`
	Match          bool   `json:"match"`
	Method         string `json:"method"`
	Note           string `json:"note,omitempty"`
}

// IconProvenanceReport is the `media icon-provenance` payload.
type IconProvenanceReport struct {
	App       string              `json:"app,omitempty"`
	Repo      string              `json:"repo,omitempty"`
	Generated bool                `json:"generated_by_pico_cli"`
	APK       string              `json:"apk,omitempty"`
	Package   string              `json:"package,omitempty"`
	Results   []IconCompareResult `json:"results"`
	Notes     []string            `json:"notes,omitempty"`
	Passed    bool                `json:"passed"`
}
