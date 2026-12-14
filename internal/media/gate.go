package media

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// ocrJob links one OCR input image (possibly a temp video frame) back to the
// gated source file and an optional video timestamp.
type ocrJob struct {
	ImagePath  string
	SourcePath string
	AtSec      float64
}

// RunGate executes the full media gate over the given input paths. Inputs may
// be files or directories (with opts.Recursive). The returned report is always
// populated per file; blocking verdicts are carried in the report rather than
// returned as Go errors so callers can render the complete evidence envelope.
//
// Global failures (ffmpeg/ffprobe missing, unreadable input roots, corrupt
// manifest) are returned as errors and mapped by the CLI to deterministic exit
// codes.
func RunGate(ctx context.Context, e *Engine, inputs []string, opts Options) (*GateReport, error) {
	if opts.BlackRatioMax <= 0 || opts.BlackRatioMax > 1 {
		opts.BlackRatioMax = DefaultOptions().BlackRatioMax
	}
	if opts.FreezeMinSec < 0 {
		opts.FreezeMinSec = DefaultOptions().FreezeMinSec
	}
	framesOpts := DefaultFramesOptions()
	if opts.FrameSampleFPS > 0 {
		framesOpts.SampleFPS = opts.FrameSampleFPS
	}
	if opts.FrameSampleWidth > 0 {
		framesOpts.SampleWidth = opts.FrameSampleWidth
	}
	ocrFrameCount := opts.VideoOCRFrames
	if ocrFrameCount <= 0 {
		ocrFrameCount = 8
	}

	paths, err := ResolveInputs(inputs, opts.Recursive)
	if err != nil {
		return nil, err
	}

	manifest := NewManifest()
	manifestExisted := false
	if strings.TrimSpace(opts.ManifestPath) != "" {
		manifest, manifestExisted, err = LoadManifest(opts.ManifestPath)
		if err != nil {
			return nil, err
		}
	}
	allowlist, err := LoadAllowlist(opts.AllowlistPath)
	if err != nil {
		return nil, err
	}
	brandLexicon := e.BrandLexicon
	if brandLexicon == nil {
		brandLexicon, err = LoadBrandLexicon(opts.BrandLexiconPath)
		if err != nil {
			return nil, err
		}
	} else if strings.TrimSpace(opts.BrandLexiconPath) != "" {
		brandLexicon, err = LoadBrandLexicon(opts.BrandLexiconPath)
		if err != nil {
			return nil, err
		}
	}

	// ffmpeg/ffprobe are required for video assertions and WebP/HEIC decode
	// fallback. Their absence is exit code 3 per the media-gate contract.
	if err := e.CheckTools(ctx); err != nil {
		return nil, err
	}

	ocrStatus := e.ResolveOCR(ctx, opts.OCRMode)

	report := &GateReport{
		Command:     "media gate",
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		CI:          opts.CI,
		Options: GateOptions{
			Recursive:     opts.Recursive,
			OCRMode:       ocrStatus.Mode,
			BlackRatioMax: opts.BlackRatioMax,
			FreezeMinSec:  opts.FreezeMinSec,
			Allowlist:     opts.AllowlistPath,
			BrandLexicon:  opts.BrandLexiconPath,
		},
		Files:    []*FileReport{},
		Warnings: []string{},
	}
	if ocrStatus.Warning != "" {
		report.Warnings = append(report.Warnings, ocrStatus.Warning)
	}
	if strings.TrimSpace(opts.ManifestPath) == "" {
		report.Warnings = append(report.Warnings, "no --manifest provided; every file is treated as new (use --manifest for review-ledger enforcement)")
	}
	if opts.CI && strings.TrimSpace(opts.ManifestPath) == "" {
		report.Warnings = append(report.Warnings, "--ci without --manifest: all media will be blocked as unregistered")
	}
	if opts.CI && strings.TrimSpace(opts.ManifestPath) != "" && !manifestExisted {
		report.Warnings = append(report.Warnings, "manifest file does not exist yet; create it with `spacepro media hash-register ... --confirm`")
	}
	if opts.ContactSheetOut != "" {
		// Contact sheet is produced after analysis from the decodable images.
	}

	var jobs []ocrJob
	var cleanups []func()
	defer func() {
		for _, c := range cleanups {
			c()
		}
	}()

	for _, p := range paths {
		r, fileJobs, cleanup := e.analyzeGateFile(ctx, p, opts, framesOpts, ocrStatus.Enabled, ocrFrameCount)
		// Parsers return nil slices when no segments are found; the JSON
		// contract always emits arrays (not null).
		if r.BlackSegments == nil {
			r.BlackSegments = []Segment{}
		}
		if r.FreezeSegments == nil {
			r.FreezeSegments = []Segment{}
		}
		report.Files = append(report.Files, r)
		jobs = append(jobs, fileJobs...)
		if cleanup != nil {
			cleanups = append(cleanups, cleanup)
		}
	}

	// Batch OCR across all images and extracted video frames. Raw blocks stay
	// inside this function; only adjudicated redacted hits reach the report.
	if ocrStatus.Enabled && len(jobs) > 0 && e.OCR != nil {
		imagePaths := make([]string, 0, len(jobs))
		jobByImage := make(map[string]ocrJob, len(jobs))
		for _, j := range jobs {
			imagePaths = append(imagePaths, j.ImagePath)
			jobByImage[j.ImagePath] = j
		}
		blocks, oerr := e.OCR.Recognize(ctx, imagePaths)
		if oerr != nil {
			report.Warnings = append(report.Warnings, "OCR recognition failed: "+truncate(oerr.Error(), 200))
		} else {
			for i := range blocks {
				if j, ok := jobByImage[blocks[i].Image]; ok {
					blocks[i].AtSec = j.AtSec
					blocks[i].Image = j.SourcePath
				}
			}
			hits := AdjudicateBlocks(blocks, brandLexicon)
			hitsBySource := map[string][]OCRHit{}
			for _, h := range hits {
				hitsBySource[h.Source] = append(hitsBySource[h.Source], h)
			}
			for _, r := range report.Files {
				r.OCRAvailable = ocrStatus.Available
				hs := hitsBySource[r.Path]
				if hs == nil {
					hs = []OCRHit{}
				}
				r.OCRHits = hs
				for _, h := range hs {
					severity := SeverityWarn
					if blockingOCRKinds[h.Kind] {
						severity = SeverityBlock
					}
					detail := fmt.Sprintf("%s finding: %s at bbox(x=%.3f,y=%.3f,w=%.3f,h=%.3f)",
						h.Kind, h.Redacted, h.BBox.X, h.BBox.Y, h.BBox.Width, h.BBox.Height)
					if h.AtSec > 0 {
						detail += fmt.Sprintf(" @%.2fs", h.AtSec)
					}
					addCheck(r, "ocr-"+h.Kind, severity, false, detail)
				}
			}
		}
	}
	for _, r := range report.Files {
		r.OCRAvailable = ocrStatus.Available
		if r.OCRHits == nil {
			r.OCRHits = []OCRHit{}
		}
	}

	// Manifest ledger classification.
	for _, r := range report.Files {
		mr := manifest.Match(r.Path, r.SHA256)
		r.ManifestStatus = mr.Status
		switch mr.Status {
		case ManifestRegistered:
			conclusion := ""
			if mr.Entry != nil {
				conclusion = mr.Entry.Conclusion
			}
			addCheck(r, "manifest", SeverityInfo, true, "sha256 present in review manifest"+conclusionSuffix(conclusion))
			if conclusion == "rejected" {
				addCheck(r, "manifest-rejected", SeverityBlock, false, "manifest conclusion is 'rejected' for this exact hash")
			}
		case ManifestChanged:
			addCheck(r, "manifest-changed", SeverityBlock, false,
				"sha256 differs from the registered entry at this path; the evidence changed after review — re-review and re-register")
		case ManifestNew:
			if allowlist.Allowed(r.Path, r.SHA256) {
				addCheck(r, "allowlist", SeverityInfo, true, "hash or path covered by --allowlist")
			} else if opts.CI {
				addCheck(r, "manifest-unregistered", SeverityBlock, false,
					"media is not in the review manifest; in --ci context register reviewed media with `spacepro media hash-register --manifest ... --reviewer ... --confirm`")
			} else {
				addCheck(r, "manifest-unregistered", SeverityWarn, false,
					"media is not in the review manifest (advisory locally; pass --ci to make registration a hard gate)")
			}
		}
	}

	// Identical-hash pair detection: the before/after byte-identical evidence
	// fraud pattern is a hard block even when both hashes are registered.
	groups := DetectPairs(report.Files)
	byPath := make(map[string]*FileReport, len(report.Files))
	for _, r := range report.Files {
		byPath[r.Path] = r
	}
	pairGroups := 0
	for _, g := range groups {
		pairedNames := append([]string(nil), g.Paths...)
		for _, p := range g.Paths {
			r := byPath[p]
			if r == nil {
				continue
			}
			var others []string
			for _, q := range pairedNames {
				if q != p {
					others = append(others, q)
				}
			}
			r.PairedWith = strings.Join(others, ",")
			if g.BeforeAfter {
				r.ManifestStatus = ManifestIdenticalPair
				addCheck(r, "identical-pair", SeverityBlock, false, fmt.Sprintf(
					"byte-identical (sha256 %s) to before/after-named evidence %s; pixels never changed — record the fix as behavioural and do not label this as pixel-fixed evidence",
					truncate(g.SHA, 12), strings.Join(others, ", ")))
			} else {
				addCheck(r, "duplicate-hash", SeverityWarn, false,
					"byte-identical copy of "+strings.Join(others, ", "))
			}
		}
		if g.BeforeAfter {
			pairGroups++
		}
	}

	// Verdicts and summary.
	sum := Summary{}
	for _, r := range report.Files {
		finalizeVerdict(r)
		sum.Total++
		if r.Verdict == VerdictPass {
			sum.Pass++
		} else {
			sum.Fail++
			sum.Blocking++
		}
		sum.OCRHits += len(r.OCRHits)
		if hasFailedCheck(r, "black-frame") {
			sum.BlackFiles++
		}
		if hasFailedCheck(r, "freeze-stall") {
			sum.FreezeFiles++
		}
		switch r.ManifestStatus {
		case ManifestNew:
			if !containsCheck(r, "allowlist") {
				sum.Unregistered++
			}
		case ManifestChanged:
			sum.Changed++
		}
	}
	sum.Pairs = pairGroups
	report.Summary = sum
	report.Gate.Passed = sum.Blocking == 0
	if !report.Gate.Passed {
		report.Gate.Reason = fmt.Sprintf("%d of %d media file(s) failed hard gate checks", sum.Blocking, sum.Total)
	}
	if opts.ManifestPath != "" {
		report.Manifest = &ManifestSummary{
			Path:    opts.ManifestPath,
			Entries: len(manifest.Entries),
			Loaded:  manifestExisted,
		}
	}
	return report, nil
}

// analyzeGateFile runs all per-file technical assertions and returns the
// report plus OCR jobs and a cleanup func for any extracted video frames.
func (e *Engine) analyzeGateFile(ctx context.Context, path string, opts Options, fo FramesOptions, ocrEnabled bool, ocrFrameCount int) (*FileReport, []ocrJob, func()) {
	cleanup := func() {}
	r := &FileReport{
		Path:           path,
		MediaType:      MediaTypeUnknown,
		OCRHits:        []OCRHit{},
		Checks:         []Check{},
		BlackSegments:  []Segment{},
		FreezeSegments: []Segment{},
		ManifestStatus: ManifestNew,
	}

	sha, size, err := HashFile(path)
	if err != nil {
		addCheck(r, "hash", SeverityBlock, false, "cannot hash file: "+truncate(err.Error(), 160))
		return r, nil, cleanup
	}
	r.SHA256 = sha
	r.Bytes = size

	head, _ := ReadMagic(path)
	mediaType, format := MagicKind(head)
	r.MediaType = mediaType
	addCheck(r, "media-magic", SeverityInfo, true, "magic="+format)

	var jobs []ocrJob

	switch mediaType {
	case MediaTypeImage:
		img, metrics, derr := e.decodeImageFile(ctx, path)
		if derr != nil {
			r.Decodable = false
			addCheck(r, "media-decodable", SeverityBlock, false, "image decode failed: "+truncate(derr.Error(), 160))
			return r, jobs, cleanup
		}
		r.Decodable = true
		r.Width = metrics.Width
		r.Height = metrics.Height
		r.BlackRatio = metrics.BlackRatio
		_ = img
		addCheck(r, "media-decodable", SeverityBlock, true,
			fmt.Sprintf("%s %dx%d", format, metrics.Width, metrics.Height))
		addCheck(r, "black-frame", SeverityBlock, metrics.BlackRatio <= opts.BlackRatioMax,
			fmt.Sprintf("black_pixel_ratio=%.3f threshold=%.2f", metrics.BlackRatio, opts.BlackRatioMax))
		if metrics.Variance >= 0 && metrics.Variance < 4 {
			addCheck(r, "low-variance", SeverityWarn, false,
				fmt.Sprintf("near-constant pixels (luma variance=%.1f); possible blank/placeholder image", metrics.Variance))
		}
		r.EXIF = ParseJPEGEXIF(path)
		if ori, ok := OrientationFromEXIF(r.EXIF); ok {
			r.Orientation = ori
			if ori == "normal" {
				addCheck(r, "orientation", SeverityInfo, true, "EXIF orientation=normal")
			} else {
				addCheck(r, "orientation", SeverityWarn, false, "EXIF orientation="+ori)
			}
		} else {
			addCheck(r, "orientation", SeverityInfo, true, "orientation=normal")
		}
		if ocrEnabled {
			jobs = append(jobs, ocrJob{ImagePath: path, SourcePath: path})
		}

	case MediaTypeVideo:
		p, perr := e.ProbeVideo(ctx, path)
		if perr != nil {
			r.Decodable = false
			addCheck(r, "media-decodable", SeverityBlock, false, "video probe failed: "+truncate(perr.Error(), 160))
			return r, jobs, cleanup
		}
		r.Decodable = true
		r.Width = p.Width
		r.Height = p.Height
		r.DurationSec = p.DurationSec
		r.FPS = p.FPS
		r.Codec = p.Codec
		r.FrameCount = p.FrameCount
		r.Orientation = p.Orientation
		addCheck(r, "media-decodable", SeverityBlock, true, fmt.Sprintf(
			"%s %dx%d duration=%.2fs fps=%.2f frames=%d", p.Codec, p.Width, p.Height, p.DurationSec, p.FPS, p.FrameCount))
		if p.Orientation == "normal" {
			addCheck(r, "orientation", SeverityInfo, true, "orientation=normal")
		} else {
			addCheck(r, "orientation", SeverityWarn, false, "signalled orientation="+p.Orientation)
		}

		blacks, berr := e.DetectBlack(ctx, path, fo.BlackMinSec, fo.BlackPixTh)
		if berr != nil {
			addCheck(r, "black-detect", SeverityWarn, false, truncate(berr.Error(), 160))
		} else {
			r.BlackSegments = blacks
			r.BlackRatio = SegmentsRatio(blacks, p.DurationSec)
			addCheck(r, "black-frame", SeverityBlock, r.BlackRatio <= opts.BlackRatioMax,
				fmt.Sprintf("black_ratio=%.3f over %.2fs (%d segment(s)); threshold=%.2f",
					r.BlackRatio, p.DurationSec, len(blacks), opts.BlackRatioMax))
		}

		freezes, ferr := e.DetectFreeze(ctx, path, opts.FreezeMinSec)
		if ferr != nil {
			addCheck(r, "freeze-detect", SeverityWarn, false, truncate(ferr.Error(), 160))
		} else {
			freezes = CloseOpenFreeze(freezes, p.DurationSec)
			r.FreezeSegments = freezes
			longest := LongestSegment(freezes)
			addCheck(r, "freeze-stall", SeverityBlock, longest < opts.FreezeMinSec,
				fmt.Sprintf("longest_freeze=%.2fs min_block=%.2fs segments=%d",
					longest, opts.FreezeMinSec, len(freezes)))
		}

		diff, derr := e.FrameDiffs(ctx, path, fo.SampleFPS, fo.SampleWidth)
		if derr != nil {
			addCheck(r, "frame-delta", SeverityWarn, false, truncate(derr.Error(), 160))
		} else {
			r.MeanFrameDelta = diff.MeanDelta
			r.MaxStallMS = diff.MaxStallMS
			addCheck(r, "frame-delta", SeverityInfo, true, fmt.Sprintf(
				"mean_adjacent_delta=%.3f max_stall=%dms sampled_frames=%d",
				diff.MeanDelta, diff.MaxStallMS, diff.SampleFrames))
			thresholdMS := int64(opts.FreezeMinSec*1000 + 0.5)
			if thresholdMS > 0 && diff.MaxStallMS >= thresholdMS {
				addCheck(r, "stall-run", SeverityWarn, false,
					fmt.Sprintf("near-identical sampled run lasted %dms (>= %dms)", diff.MaxStallMS, thresholdMS))
			}
		}

		if ocrEnabled {
			frames, frameCleanup, ferr := e.ExtractVideoFrames(ctx, path, ocrFrameCount)
			if ferr != nil {
				addCheck(r, "ocr-frames", SeverityWarn, false, truncate(ferr.Error(), 160))
			} else {
				cleanup = frameCleanup
				for _, f := range frames {
					jobs = append(jobs, ocrJob{ImagePath: f.Path, SourcePath: path, AtSec: f.AtSec})
				}
			}
		}

	default:
		r.Decodable = false
		addCheck(r, "media-decodable", SeverityBlock, false,
			"unrecognized media magic (format="+format+"); not a decodable image or video")
	}

	return r, jobs, cleanup
}

// hasFailedCheck reports whether a check with the given id exists and failed.
func hasFailedCheck(r *FileReport, id string) bool {
	for _, c := range r.Checks {
		if c.ID == id && !c.Pass {
			return true
		}
	}
	return false
}

func conclusionSuffix(conclusion string) string {
	switch strings.TrimSpace(conclusion) {
	case "":
		return ""
	case "approved":
		return " (conclusion=approved)"
	case "rejected":
		return " (conclusion=rejected)"
	case "needs-redaction":
		return " (conclusion=needs-redaction)"
	default:
		return " (conclusion=" + conclusion + ")"
	}
}
