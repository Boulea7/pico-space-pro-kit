package media

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// MediaHooks injects test doubles into command construction. Production wiring
// uses the default Swift Vision OCR provider backed by app.Runner.
type MediaHooks struct {
	// NewOCR overrides the OCR provider (tests inject a fixed-result fake).
	NewOCR func(r ToolRunner) OCRProvider
}

// RegisterMediaCommands registers the `spacepro media` command group and all
// seven subcommands on root. Commands are auto-exposed as MCP tools by the
// schema/MCP introspection layer.
func RegisterMediaCommands(root *cobra.Command, app *cli.App) {
	RegisterMediaCommandsWithHooks(root, app, MediaHooks{})
}

// RegisterMediaCommandsWithHooks is the testable registration entry point.
func RegisterMediaCommandsWithHooks(root *cobra.Command, app *cli.App, hooks MediaHooks) {
	mediaCmd := cli.NewGroupCommand(
		"media",
		"Pixel-level privacy and QC hard gate for store evidence and QA media (OCR/black-frame/hash manifest/identical pairs)",
		`media combines SHA-256 review manifests, magic-byte/decode checks, ffprobe/ffmpeg
video assertions (black frames, freezes, adjacent-frame delta, orientation),
macOS Vision OCR with Go-side secret/PII/serial adjudication (raw text is never
printed), identical before/after byte-pair detection, a pure-Go contact sheet,
and optional icon provenance perceptual-hash comparison.

Exit codes: 0 pass/registered, 1 blocking findings, 2 bad arguments,
3 missing ffmpeg/Swift or undecodable media, 4 manifest write not verified.`,
	)

	mediaCmd.AddCommand(
		newGateCmd(app, hooks),
		newHashRegisterCmd(app),
		newProbeCmd(app, hooks),
		newFramesCmd(app, hooks),
		newOCRCmd(app, hooks),
		newContactSheetCmd(app, hooks),
		newIconProvenanceCmd(app, hooks),
	)

	root.AddCommand(mediaCmd)
}

func newEngine(app *cli.App, hooks MediaHooks) *Engine {
	e := NewEngine(app.Runner)
	if hooks.NewOCR != nil {
		e.OCR = hooks.NewOCR(app.Runner)
	}
	return e
}

// mapMediaError maps package sentinel errors to the media-gate exit contract.
func mapMediaError(err error) *cli.CLIError {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrToolMissing):
		return cli.NewError(3, "MEDIA_TOOL_MISSING", err.Error()).
			WithRemediation("Install ffmpeg/ffprobe (e.g. `brew install ffmpeg`); OCR additionally needs /usr/bin/swift from Xcode Command Line Tools (`xcode-select --install`).")
	case errors.Is(err, ErrUndecodable):
		return cli.NewError(3, "MEDIA_UNDECODABLE", err.Error()).
			WithRemediation("Verify the file is a real image/video and that ffmpeg can decode it; explicit files with unknown magic are still reported.")
	case errors.Is(err, ErrManifestWrite):
		return cli.NewError(4, "MANIFEST_WRITE_UNVERIFIED", err.Error()).
			WithRemediation("Check the manifest directory permissions and free disk space, then re-run hash-register with --confirm.")
	case errors.Is(err, ErrIconProvenanceInput):
		return cli.ValidationError("ICON_PROVENANCE_INPUT", err.Error())
	case isNotExist(err):
		return cli.ValidationError("MEDIA_INPUT_NOT_FOUND", err.Error()).
			WithRemediation("Pass existing file/directory paths; directories are walked for known media extensions unless --recursive is set.")
	default:
		return cli.AsCLIError(err)
	}
}

// ---- media gate -------------------------------------------------------------

func newGateCmd(app *cli.App, hooks MediaHooks) *cobra.Command {
	var (
		recursive       bool
		manifestPath    string
		allowlistPath   string
		ocrForceOn      bool
		ocrForceOff     bool
		blackThreshold  float64
		freezeMinSec    float64
		contactSheetOut string
		ci              bool
		brandLexicon    string
	)
	cmd := &cobra.Command{
		Use:   "gate <files-or-dirs...>",
		Short: "Run the pixel privacy + QC hard gate over media files",
		Long: `Gate hashes every input, verifies magic/decode, runs image pixel
statistics and video black/freeze/frame-delta/orientation assertions, adjudicates
Vision OCR for secrets/PII/serials/brands/QA markers, classifies files against
the SHA-256 review manifest and allowlist, and blocks byte-identical
before/after pairs masquerading as fixed evidence.

In --ci mode every unregistered file is a blocking failure. Without --ci,
unregistered files are advisory warnings. The command exits 1 when the report
contains blocking findings; the full report is still emitted in the JSON
Envelope data payload.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if blackThreshold < 0 || blackThreshold > 1 {
				return cli.ValidationError("INVALID_FLAG", "--black-threshold must be between 0 and 1").
					WithRemediation("Use a black pixel/time ratio such as 0.5 (default).")
			}
			if freezeMinSec < 0 {
				return cli.ValidationError("INVALID_FLAG", "--freeze-min-sec must be non-negative")
			}
			mode := "auto"
			switch {
			case ocrForceOff:
				mode = "off"
			case ocrForceOn:
				mode = "on"
			}
			opts := DefaultOptions()
			opts.Recursive = recursive
			opts.ManifestPath = manifestPath
			opts.AllowlistPath = allowlistPath
			opts.OCRMode = mode
			opts.BlackRatioMax = blackThreshold
			opts.FreezeMinSec = freezeMinSec
			opts.CI = ci
			opts.BrandLexiconPath = brandLexicon
			opts.ContactSheetOut = contactSheetOut

			eng := newEngine(app, hooks)
			rep, err := RunGate(cmd.Context(), eng, args, opts)
			if err != nil {
				return mapMediaError(err)
			}

			if strings.TrimSpace(contactSheetOut) != "" {
				imagePaths := make([]string, 0, len(rep.Files))
				for _, f := range rep.Files {
					if f.MediaType == MediaTypeImage && f.Decodable {
						imagePaths = append(imagePaths, f.Path)
					}
				}
				if len(imagePaths) == 0 {
					return app.WriteFailedResult(cmd, nil, rep, cli.ValidationError(
						"CONTACT_SHEET_NO_IMAGES",
						"--contact-sheet-out was set but no decodable images were found in the gate inputs"),
						renderGateHuman(rep))
				}
				cs, cerr := eng.BuildContactSheet(cmd.Context(), imagePaths, contactSheetOut, DefaultContactSheetOptions())
				if cerr != nil {
					return app.WriteFailedResult(cmd, nil, rep, mapMediaError(cerr), renderGateHuman(rep))
				}
				rep.ContactSheet = cs
			}

			// Undecodable media is exit 3 per the contract, even though the
			// per-file report also carries a blocking decode check.
			for _, f := range rep.Files {
				if containsCheck(f, "media-decodable") && hasFailedCheck(f, "media-decodable") {
					ce := cli.NewError(3, "MEDIA_UNDECODABLE",
						fmt.Sprintf("%d media file(s) could not be decoded; first: %s", countUndecodable(rep), firstUndecodable(rep))).
						WithRemediation("Replace the artifact with a real media file or fix the capture pipeline; a text error message saved as .png is not evidence.")
					return app.WriteFailedResult(cmd, nil, rep, ce, renderGateHuman(rep))
				}
			}

			if !rep.Gate.Passed {
				ce := cli.NewError(1, "MEDIA_GATE_BLOCKING", rep.Gate.Reason).
					WithRemediation("Review the failing checks and ocr_hits in data.files; register reviewed media with `spacepro media hash-register --confirm`, redact PII/secrets, or replace black/frozen evidence.")
				return app.WriteFailedResult(cmd, nil, rep, ce, renderGateHuman(rep))
			}
			return app.WriteResult(cmd, nil, rep, renderGateHuman(rep))
		},
	}

	cmd.Flags().BoolVarP(&recursive, "recursive", "r", false, "Recurse into directories (only known media extensions are walked)")
	cmd.Flags().StringVar(&manifestPath, "manifest", "", "SHA-256 review manifest JSON (default: none; all files treated as new)")
	cmd.Flags().StringVar(&allowlistPath, "allowlist", "", "Allowlist file: sha256 hashes, globs, or path/basename patterns (one per line)")
	cmd.Flags().BoolVar(&ocrForceOn, "ocr", false, "Force Vision OCR on (macOS default is auto when swift is available)")
	cmd.Flags().BoolVar(&ocrForceOff, "no-ocr", false, "Disable OCR entirely")
	cmd.Flags().Float64Var(&blackThreshold, "black-threshold", DefaultOptions().BlackRatioMax, "Maximum allowed black ratio (0..1) for images and video time coverage")
	cmd.Flags().Float64Var(&freezeMinSec, "freeze-min-sec", DefaultOptions().FreezeMinSec, "Minimum freeze segment length in seconds that counts as a blocking stall")
	cmd.Flags().StringVar(&contactSheetOut, "contact-sheet-out", "", "Also render a numbered contact sheet PNG of decodable images to this path")
	cmd.Flags().BoolVar(&ci, "ci", false, "CI/PR/Release context: unregistered media is a blocking failure")
	cmd.Flags().StringVar(&brandLexicon, "brand-lexicon", "", "Optional brand/IP marker lexicon (one marker per line; built-in NetSight set otherwise)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func countUndecodable(rep *GateReport) int {
	n := 0
	for _, f := range rep.Files {
		if hasFailedCheck(f, "media-decodable") {
			n++
		}
	}
	return n
}

func firstUndecodable(rep *GateReport) string {
	for _, f := range rep.Files {
		if hasFailedCheck(f, "media-decodable") {
			return f.Path
		}
	}
	return ""
}

// ---- media hash-register ----------------------------------------------------

// HashRegisterReport is the `media hash-register` payload.
type HashRegisterReport struct {
	Manifest   string           `json:"manifest"`
	Existed    bool             `json:"existed"`
	DryRun     bool             `json:"dry_run"`
	Reviewer   string           `json:"reviewer"`
	Date       string           `json:"date"`
	Purpose    string           `json:"purpose,omitempty"`
	Conclusion string           `json:"conclusion"`
	Registered []RegisteredFile `json:"registered"`
	Entries    int              `json:"entries"`
	Saved      bool             `json:"saved"`
	Verified   bool             `json:"verified,omitempty"`
}

func newHashRegisterCmd(app *cli.App) *cobra.Command {
	var (
		manifestPath string
		reviewer     string
		date         string
		purpose      string
		conclusion   string
	)
	cmd := &cobra.Command{
		Use:   "hash-register <files...>",
		Short: "Atomically register reviewed media SHA-256 hashes in the review manifest",
		Long: `Hashes each file and merges it into the manifest keyed by SHA-256 with
reviewer, date, purpose and conclusion. Writes go through a same-directory
temp file + rename (0600) and are read back to verify the entry count.

This is a mutating ledger operation and requires --confirm/--yes (or an
interactive y/N prompt). Use the global --dry-run flag to preview the merge
without writing.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(reviewer) == "" {
				return cli.ValidationError("REVIEWER_REQUIRED", "--reviewer is required (e.g. a CI bot name or human reviewer id)")
			}
			switch conclusion {
			case "approved", "rejected", "needs-redaction":
			default:
				return cli.ValidationError("INVALID_CONCLUSION", "--conclusion must be one of approved|rejected|needs-redaction")
			}
			if !app.Options.DryRun {
				if err := app.RequireConfirm(
					fmt.Sprintf("register %d media hash(es) into manifest %s", len(args), manifestPath),
					fmt.Sprintf("spacepro media hash-register %s --manifest %s --reviewer %s --confirm",
						strings.Join(args, " "), manifestPath, reviewer)); err != nil {
					return err
				}
			}

			m, existed, err := LoadManifest(manifestPath)
			if err != nil {
				return mapMediaError(err)
			}
			registered, err := m.RegisterFiles(args, reviewer, date, purpose, conclusion)
			if err != nil {
				return mapMediaError(err)
			}
			rep := &HashRegisterReport{
				Manifest:   manifestPath,
				Existed:    existed,
				DryRun:     app.Options.DryRun,
				Reviewer:   reviewer,
				Date:       date,
				Purpose:    purpose,
				Conclusion: conclusion,
				Registered: registered,
				Entries:    len(m.Entries),
				Saved:      false,
			}
			if app.Options.DryRun {
				return app.WriteResult(cmd, nil, rep, renderHashRegisterHuman(rep))
			}
			if err := m.SaveAtomic(manifestPath); err != nil {
				code := "MANIFEST_WRITE_FAILED"
				if errors.Is(err, ErrManifestWrite) {
					code = "MANIFEST_WRITE_UNVERIFIED"
				}
				ce := cli.NewError(4, code, err.Error()).
					WithRemediation("The manifest was not safely persisted; fix permissions/disk and re-run the same hash-register command with --confirm.")
				return app.WriteFailedResult(cmd, nil, rep, ce, renderHashRegisterHuman(rep))
			}
			rep.Saved = true
			rep.Verified = true
			return app.WriteResult(cmd, nil, rep, renderHashRegisterHuman(rep))
		},
	}
	cmd.Flags().StringVar(&manifestPath, "manifest", "media-manifest.json", "Manifest JSON path (created atomically if missing)")
	cmd.Flags().StringVar(&reviewer, "reviewer", "", "Reviewer id/name recorded for every hash (required)")
	cmd.Flags().StringVar(&date, "date", "", "Review date YYYY-MM-DD (default: today UTC)")
	cmd.Flags().StringVar(&purpose, "purpose", "", "Review purpose, e.g. store-listing-2026-12 or pr-10-gallery")
	cmd.Flags().StringVar(&conclusion, "conclusion", "approved", "Review conclusion: approved|rejected|needs-redaction")
	_ = cmd.MarkFlagRequired("reviewer")
	cli.AnnotateMutating(cmd, true)
	return cmd
}

// ---- media probe ------------------------------------------------------------

func newProbeCmd(app *cli.App, hooks MediaHooks) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "probe <file>",
		Short: "Probe one media file: hash, magic, decodeability, dimensions, EXIF/ffprobe metadata",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			eng := newEngine(app, hooks)
			rep, err := eng.ProbeFile(cmd.Context(), args[0])
			if err != nil {
				return app.WriteFailedResult(cmd, nil, rep, mapMediaError(err), renderProbeHuman(rep))
			}
			if !rep.Decodable {
				ce := cli.NewError(3, "MEDIA_UNDECODABLE",
					fmt.Sprintf("%s is not a decodable media file (media_type=%s)", rep.Path, rep.MediaType))
				return app.WriteFailedResult(cmd, nil, rep, ce, renderProbeHuman(rep))
			}
			return app.WriteResult(cmd, nil, rep, renderProbeHuman(rep))
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// ---- media frames -----------------------------------------------------------

func newFramesCmd(app *cli.App, hooks MediaHooks) *cobra.Command {
	var (
		freezeMinSec float64
		sampleFPS    float64
		sampleWidth  int
	)
	cmd := &cobra.Command{
		Use:   "frames <video>",
		Short: "Analyze video black segments, freezes, adjacent-frame delta and orientation",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if freezeMinSec < 0 || sampleFPS <= 0 || sampleWidth <= 0 {
				return cli.ValidationError("INVALID_FLAG", "freeze-min-sec must be >= 0; sample-fps/sample-width must be positive")
			}
			eng := newEngine(app, hooks)
			opts := DefaultFramesOptions()
			opts.FreezeMinSec = freezeMinSec
			opts.SampleFPS = sampleFPS
			opts.SampleWidth = sampleWidth
			rep, err := eng.AnalyzeFrames(cmd.Context(), args[0], opts)
			if err != nil {
				return app.WriteFailedResult(cmd, nil, nil, mapMediaError(err), nil)
			}
			return app.WriteResult(cmd, nil, rep, renderFramesHuman(rep))
		},
	}
	cmd.Flags().Float64Var(&freezeMinSec, "freeze-min-sec", DefaultOptions().FreezeMinSec, "Minimum freeze duration (s) reported by freezedetect")
	cmd.Flags().Float64Var(&sampleFPS, "sample-fps", DefaultFramesOptions().SampleFPS, "Grayscale frame sampling rate for delta/stall analysis")
	cmd.Flags().IntVar(&sampleWidth, "sample-width", DefaultFramesOptions().SampleWidth, "Sampled frame width in pixels (height derived)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// ---- media ocr --------------------------------------------------------------

func newOCRCmd(app *cli.App, hooks MediaHooks) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ocr <image...>",
		Short: "Run Vision OCR and adjudicate secret/PII/serial/brand/QA markers (raw text never printed)",
		Long: `Runs the embedded macOS Swift Vision helper over the given images and
adjudicates the recognized text in Go. The JSON payload contains only redacted
hits with normalized bounding boxes and per-image block counts; raw recognized
text is never serialized. Blocking kinds (secret, pii, serial) yield exit 1.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			eng := newEngine(app, hooks)
			if eng.OCR == nil || !eng.OCR.Available(cmd.Context()) {
				ce := cli.NewError(3, "OCR_ENGINE_UNAVAILABLE",
					"Swift Vision OCR is unavailable on this host (swift not found)").
					WithRemediation("Install Xcode Command Line Tools with `xcode-select --install` on macOS, or use `spacepro media gate --no-ocr`.")
				return app.WriteFailedResult(cmd, nil, nil, ce, nil)
			}
			blocks, err := eng.OCR.Recognize(cmd.Context(), args)
			if err != nil {
				ce := cli.NewError(3, "MEDIA_OCR_FAILED", err.Error()).
					WithRemediation("Check that the image paths are readable and that `swift` can compile the embedded Vision helper.")
				return app.WriteFailedResult(cmd, nil, nil, ce, nil)
			}
			hits := AdjudicateBlocks(blocks, eng.BrandLexicon)
			hitsBySource := map[string][]OCRHit{}
			for _, h := range hits {
				hitsBySource[h.Source] = append(hitsBySource[h.Source], h)
			}
			blockCountByImage := map[string]int{}
			for _, b := range blocks {
				blockCountByImage[b.Image]++
			}
			images := make([]OCRImageResult, 0, len(args))
			blocking := 0
			for _, p := range args {
				hs := hitsBySource[p]
				if hs == nil {
					hs = []OCRHit{}
				}
				for _, h := range hs {
					if blockingOCRKinds[h.Kind] {
						blocking++
					}
				}
				images = append(images, OCRImageResult{
					Path:         p,
					OCRAvailable: true,
					BlockCount:   blockCountByImage[p],
					Hits:         hs,
				})
			}
			rep := &OCRReport{Engine: "swift-vision+go-adjudication", Images: images, Hits: hits}
			if rep.Hits == nil {
				rep.Hits = []OCRHit{}
			}
			if blocking > 0 {
				ce := cli.NewError(1, "MEDIA_OCR_BLOCKING",
					fmt.Sprintf("%d blocking OCR hit(s) (secret/PII/serial) across %d image(s)", blocking, len(args))).
					WithRemediation("Redact or remove the flagged content before publishing; re-run after fixes. Raw OCR text is intentionally not shown.")
				return app.WriteFailedResult(cmd, nil, rep, ce, renderOCRHuman(rep))
			}
			return app.WriteResult(cmd, nil, rep, renderOCRHuman(rep))
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// ---- media contact-sheet ----------------------------------------------------

func newContactSheetCmd(app *cli.App, hooks MediaHooks) *cobra.Command {
	var (
		out  string
		cols int
	)
	cmd := &cobra.Command{
		Use:   "contact-sheet <images...>",
		Short: "Build a numbered PNG contact sheet with index/hash labels and a tile manifest",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(out) == "" {
				return cli.ValidationError("OUT_REQUIRED", "--out <sheet.png> is required")
			}
			if cols <= 0 {
				return cli.ValidationError("INVALID_FLAG", "--cols must be positive")
			}
			eng := newEngine(app, hooks)
			opts := DefaultContactSheetOptions()
			opts.Cols = cols
			rep, err := eng.BuildContactSheet(cmd.Context(), args, out, opts)
			if err != nil {
				return app.WriteFailedResult(cmd, nil, nil, mapMediaError(err), nil)
			}
			return app.WriteResult(cmd, nil, rep, renderContactSheetHuman(rep))
		},
	}
	cmd.Flags().StringVar(&out, "out", "", "Output PNG path (required)")
	cmd.Flags().IntVar(&cols, "cols", DefaultContactSheetOptions().Cols, "Number of grid columns")
	_ = cmd.MarkFlagRequired("out")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// ---- media icon-provenance --------------------------------------------------

func newIconProvenanceCmd(app *cli.App, hooks MediaHooks) *cobra.Command {
	var (
		appName   string
		repo      string
		source    string
		generated string
		apk       string
		threshold int
	)
	cmd := &cobra.Command{
		Use:   "icon-provenance",
		Short: "Compare an authoritative icon source against a pico-cli-generated/aapt2-read-back icon via dHash",
		Long: `Optional provenance check. Offline deterministic mode: pass --source and
--generated image files and compare their 64-bit difference hashes. Pipeline
mode: pass --repo (local app checkout) to discover the authoritative launcher
icon, --app to invoke ` + "`pico-cli project icon`" + ` for generation, and --apk
to run ` + "`aapt2 dump badging`" + ` for package read-back.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if threshold < 0 || threshold > 64 {
				return cli.ValidationError("INVALID_FLAG", "--threshold must be between 0 and 64 Hamming distance")
			}
			if strings.TrimSpace(source) == "" && strings.TrimSpace(repo) == "" {
				return cli.ValidationError("ICON_PROVENANCE_INPUT",
					"provide --source <authoritative icon> and --generated <icon>, or --repo <local app checkout>")
			}
			if strings.TrimSpace(generated) == "" && strings.TrimSpace(appName) == "" && strings.TrimSpace(source) != "" {
				return cli.ValidationError("ICON_PROVENANCE_GENERATED_REQUIRED",
					"provide --generated <generated/read-back icon>, or set --app so pico-cli can generate it")
			}
			eng := newEngine(app, hooks)
			rep, err := RunIconProvenance(cmd.Context(), eng, IconProvenanceOptions{
				App: appName, Repo: repo, Source: source, Generated: generated,
				APK: apk, Threshold: threshold,
			})
			if err != nil {
				return app.WriteFailedResult(cmd, nil, rep, mapMediaError(err), renderIconHuman(rep))
			}
			if !rep.Passed {
				ce := cli.NewError(1, "ICON_PROVENANCE_MISMATCH",
					fmt.Sprintf("icon perceptual-hash mismatch: %d result(s) beyond threshold %d", len(rep.Results), threshold))
				return app.WriteFailedResult(cmd, nil, rep, ce, renderIconHuman(rep))
			}
			return app.WriteResult(cmd, nil, rep, renderIconHuman(rep))
		},
	}
	cmd.Flags().StringVar(&appName, "app", "", "PICO app id/name for `pico-cli project icon` generation")
	cmd.Flags().StringVar(&repo, "repo", "", "Local app checkout directory used to discover the authoritative icon")
	cmd.Flags().StringVar(&source, "source", "", "Authoritative icon image (PNG/WebP)")
	cmd.Flags().StringVar(&generated, "generated", "", "Generated or APK-read-back icon image to compare")
	cmd.Flags().StringVar(&apk, "apk", "", "Built APK for optional aapt2 dump badging package read-back")
	cmd.Flags().IntVar(&threshold, "threshold", DefaultIconHashThreshold, "Maximum dHash Hamming distance (0..64) for a match")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// ---- Human renderers --------------------------------------------------------

func renderGateHuman(rep *GateReport) func(io.Writer, bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "Media Gate", color)
		cli.PrintKV(w, "Files", fmt.Sprintf("total=%d pass=%d fail=%d blocking=%d",
			rep.Summary.Total, rep.Summary.Pass, rep.Summary.Fail, rep.Summary.Blocking))
		cli.PrintKV(w, "CI", fmt.Sprintf("%t", rep.CI))
		if rep.Manifest != nil {
			cli.PrintKV(w, "Manifest", fmt.Sprintf("%s (%d entries, loaded=%t)", rep.Manifest.Path, rep.Manifest.Entries, rep.Manifest.Loaded))
		}
		cli.PrintKV(w, "Gate", cli.Badge(map[bool]string{true: "PASS", false: "FAIL"}[rep.Gate.Passed], color)+" "+rep.Gate.Reason)
		if rep.Summary.Unregistered > 0 || rep.Summary.Changed > 0 || rep.Summary.Pairs > 0 {
			cli.PrintKV(w, "Ledger", fmt.Sprintf("new=%d changed=%d identical_pairs=%d",
				rep.Summary.Unregistered, rep.Summary.Changed, rep.Summary.Pairs))
		}
		for _, warn := range rep.Warnings {
			cli.PrintWarning(w, warn, color)
		}
		for _, f := range rep.Files {
			fmt.Fprintf(w, "\n%s %s  %s  %d bytes  sha=%s\n",
				cli.Badge(f.Verdict, color), f.Path, f.MediaType, f.Bytes, truncate(f.SHA256, 12))
			if f.Width > 0 && f.Height > 0 {
				meta := fmt.Sprintf("%dx%d", f.Width, f.Height)
				if f.DurationSec > 0 {
					meta += fmt.Sprintf(" %.2fs %.1ffps %s", f.DurationSec, f.FPS, f.Codec)
				}
				fmt.Fprintf(w, "    %s black=%.3f", meta, f.BlackRatio)
				if len(f.FreezeSegments) > 0 {
					fmt.Fprintf(w, " freezes=%d", len(f.FreezeSegments))
				}
				if f.Orientation != "" {
					fmt.Fprintf(w, " orient=%s", f.Orientation)
				}
				fmt.Fprintln(w)
			}
			for _, h := range f.OCRHits {
				fmt.Fprintf(w, "    OCR %-7s %s bbox=(%.2f,%.2f,%.2f,%.2f)\n",
					h.Kind, h.Redacted, h.BBox.X, h.BBox.Y, h.BBox.Width, h.BBox.Height)
			}
			for _, c := range f.Checks {
				if c.Pass && c.Severity == SeverityInfo {
					continue
				}
				mark := "ok"
				if !c.Pass {
					mark = "FAIL"
				} else if c.Severity == SeverityWarn {
					mark = "warn"
				}
				fmt.Fprintf(w, "    [%s] %s: %s\n", mark, c.ID, c.Detail)
			}
		}
		if rep.ContactSheet != nil {
			cs := rep.ContactSheet
			fmt.Fprintf(w, "\nContact sheet: %s (%dx%d, %d tiles, sha=%s)\n",
				cs.Out, cs.Width, cs.Height, len(cs.Tiles), truncate(cs.SHA256, 12))
		}
	}
}

func renderHashRegisterHuman(rep *HashRegisterReport) func(io.Writer, bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "Media Manifest Registration", color)
		cli.PrintKV(w, "Manifest", rep.Manifest)
		cli.PrintKV(w, "Reviewer", rep.Reviewer)
		cli.PrintKV(w, "Conclusion", rep.Conclusion)
		if rep.Purpose != "" {
			cli.PrintKV(w, "Purpose", rep.Purpose)
		}
		if rep.DryRun {
			cli.PrintWarning(w, "DRY RUN — no manifest written (drop --dry-run and pass --confirm to persist)", color)
		} else if rep.Saved {
			cli.PrintKV(w, "Saved", cli.Badge("OK", color)+fmt.Sprintf(" atomically; read-back verified, %d entries", rep.Entries))
		}
		for _, rf := range rep.Registered {
			fmt.Fprintf(w, "  %s  %10d  %s\n", truncate(rf.SHA256, 16), rf.Bytes, rf.Path)
		}
	}
}

func renderProbeHuman(rep *ProbeReport) func(io.Writer, bool) {
	return func(w io.Writer, color bool) {
		if rep == nil {
			return
		}
		cli.PrintHeader(w, "Media Probe", color)
		cli.PrintKV(w, "Path", rep.Path)
		cli.PrintKV(w, "SHA-256", rep.SHA256)
		cli.PrintKV(w, "Bytes", fmt.Sprintf("%d", rep.Bytes))
		cli.PrintKV(w, "Type", rep.MediaType)
		cli.PrintKV(w, "Decodable", cli.Badge(map[bool]string{true: "OK", false: "FAIL"}[rep.Decodable], color))
		if rep.Width > 0 {
			cli.PrintKV(w, "Dimensions", fmt.Sprintf("%dx%d", rep.Width, rep.Height))
		}
		if rep.DurationSec > 0 {
			cli.PrintKV(w, "Video", fmt.Sprintf("%s %.2fs %.2ffps frames=%d orientation=%s",
				rep.Codec, rep.DurationSec, rep.FPS, rep.FrameCount, rep.Orientation))
		}
		if len(rep.EXIF) > 0 {
			cli.PrintKV(w, "EXIF", fmt.Sprintf("%v", rep.EXIF))
		}
	}
}

func renderFramesHuman(rep *FramesReport) func(io.Writer, bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "Video Frame QC", color)
		cli.PrintKV(w, "Path", rep.Path)
		cli.PrintKV(w, "Dimensions", fmt.Sprintf("%dx%d", rep.Width, rep.Height))
		cli.PrintKV(w, "Duration/FPS", fmt.Sprintf("%.2fs %.2ffps frames=%d", rep.DurationSec, rep.FPS, rep.FrameCount))
		cli.PrintKV(w, "Orientation", rep.Orientation)
		cli.PrintKV(w, "Black ratio", fmt.Sprintf("%.4f (%d segments)", rep.BlackRatio, len(rep.BlackSegments)))
		for _, s := range rep.BlackSegments {
			fmt.Fprintf(w, "  black  %.3f -> %.3f (%.3fs)\n", s.Start, s.End, s.Duration)
		}
		cli.PrintKV(w, "Freeze segments", fmt.Sprintf("%d", len(rep.FreezeSegments)))
		for _, s := range rep.FreezeSegments {
			fmt.Fprintf(w, "  freeze %.3f -> %.3f (%.3fs)\n", s.Start, s.End, s.Duration)
		}
		cli.PrintKV(w, "Frame delta", fmt.Sprintf("mean=%.4f max_stall=%dms samples=%d @%.0ffps",
			rep.MeanFrameDelta, rep.MaxStallMS, rep.SampleFrames, rep.SampleFPS))
	}
}

func renderOCRHuman(rep *OCRReport) func(io.Writer, bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "Media OCR Adjudication", color)
		cli.PrintKV(w, "Engine", rep.Engine)
		for _, img := range rep.Images {
			fmt.Fprintf(w, "\n%s  blocks=%d hits=%d\n", img.Path, img.BlockCount, len(img.Hits))
			for _, h := range img.Hits {
				sev := "warn"
				if blockingOCRKinds[h.Kind] {
					sev = "BLOCK"
				}
				fmt.Fprintf(w, "  [%s] %-7s conf=%.2f %s bbox=(%.2f,%.2f,%.2f,%.2f)\n",
					sev, h.Kind, h.Confidence, h.Redacted, h.BBox.X, h.BBox.Y, h.BBox.Width, h.BBox.Height)
			}
		}
	}
}

func renderContactSheetHuman(rep *ContactSheetReport) func(io.Writer, bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "Contact Sheet", color)
		cli.PrintKV(w, "Output", rep.Out)
		cli.PrintKV(w, "Size", fmt.Sprintf("%dx%d PNG, %d bytes", rep.Width, rep.Height, rep.Bytes))
		cli.PrintKV(w, "Grid", fmt.Sprintf("%d cols x %d rows, cell=%dpx", rep.Cols, rep.Rows, rep.Cell))
		cli.PrintKV(w, "SHA-256", rep.SHA256)
		for _, t := range rep.Tiles {
			fmt.Fprintf(w, "  #%02d %s  %dx%d  %s\n", t.Index, t.Path, t.Width, t.Height, truncate(t.SHA256, 12))
		}
	}
}

func renderIconHuman(rep *IconProvenanceReport) func(io.Writer, bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "Icon Provenance", color)
		if rep.App != "" {
			cli.PrintKV(w, "App", rep.App)
		}
		if rep.Repo != "" {
			cli.PrintKV(w, "Repo", rep.Repo)
		}
		if rep.APK != "" {
			cli.PrintKV(w, "APK", rep.APK)
		}
		if rep.Package != "" {
			cli.PrintKV(w, "Package", rep.Package)
		}
		cli.PrintKV(w, "Verdict", cli.Badge(map[bool]string{true: "MATCH", false: "MISMATCH"}[rep.Passed], color))
		for _, r := range rep.Results {
			fmt.Fprintf(w, "  source    %s\n    %s\n", r.Source, r.SourcePHash)
			fmt.Fprintf(w, "  generated %s\n    %s\n", r.Generated, r.GeneratedPHash)
			fmt.Fprintf(w, "  dHash Hamming distance=%d threshold=%d method=%s match=%t\n",
				r.HammingDist, r.Threshold, r.Method, r.Match)
			if r.Note != "" {
				cli.PrintHint(w, r.Note, color)
			}
		}
		for _, n := range rep.Notes {
			cli.PrintWarning(w, n, color)
		}
	}
}
