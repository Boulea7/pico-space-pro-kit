package cast

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// MeasureSchemaVersion identifies the cast measure JSON contract.
const MeasureSchemaVersion = "cast-measure/v1"

// Default measure acceptance thresholds (spec cast-measure-accept-a).
const (
	defaultMinRealChangeFPS = 30.0
	defaultMaxBlackRatio    = 0.01
	defaultMaxFreezeSec     = 0.5
	defaultMaxStallGapMS    = 1000.0
)

// MeasureThresholds are the pass/fail gates for the measured link.
type MeasureThresholds struct {
	MinRealChangeFPS float64 `json:"min_real_change_fps"`
	MaxBlackRatio    float64 `json:"max_black_ratio"`
	MaxFreezeSec     float64 `json:"max_freeze_sec"`
	MaxStallGapMS    float64 `json:"max_stall_gap_ms"`
}

// DefaultMeasureThresholds returns the spec thresholds.
func DefaultMeasureThresholds() MeasureThresholds {
	return MeasureThresholds{
		MinRealChangeFPS: defaultMinRealChangeFPS,
		MaxBlackRatio:    defaultMaxBlackRatio,
		MaxFreezeSec:     defaultMaxFreezeSec,
		MaxStallGapMS:    defaultMaxStallGapMS,
	}
}

// FFProbeInfo is the container/stream metadata from ffprobe. Nominal frame
// rate is reported separately from the measured real-change rate.
type FFProbeInfo struct {
	Codec           string  `json:"codec"`
	Width           int     `json:"width"`
	Height          int     `json:"height"`
	FPSNominal      float64 `json:"fps_nominal"`
	FPSRate         string  `json:"fps_rate,omitempty"`
	FrameCount      int     `json:"frame_count"`
	DurationSec     float64 `json:"duration_sec,omitempty"`
	Audio           string  `json:"audio"`
	OrientationHint string  `json:"orientation_hint"`
}

// MeasureCheck is one deterministic pass/fail gate.
type MeasureCheck struct {
	ID     string `json:"id"`
	Pass   bool   `json:"pass"`
	Detail string `json:"detail"`
}

// ToolVersions records the measurement toolchain for reproducibility.
type ToolVersions struct {
	FFmpeg   string `json:"ffmpeg"`
	FFprobe  string `json:"ffprobe,omitempty"`
	SpacePro string `json:"spacepro"`
}

// ContactSheetInfo describes a generated contact sheet artifact.
type ContactSheetInfo struct {
	Path   string `json:"path"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Bytes  int64  `json:"bytes"`
}

// MeasureReport is the `spacepro cast measure` data payload.
type MeasureReport struct {
	SchemaVersion string             `json:"schema_version"`
	Source        string             `json:"source"`
	SourceKind    string             `json:"source_kind"` // url | file
	StartedAt     time.Time          `json:"started_at"`
	DurationSec   int                `json:"duration_sec"`
	OutDir        string             `json:"out_dir,omitempty"`
	FFProbe       FFProbeInfo        `json:"ffprobe"`
	Measured      MeasuredMetrics    `json:"measured"`
	Thresholds    MeasureThresholds  `json:"thresholds"`
	Checks        []MeasureCheck     `json:"checks"`
	ContactSheet  []string           `json:"contact_sheet"`
	SheetInfo     []ContactSheetInfo `json:"contact_sheet_info,omitempty"`
	MetricsSHA256 string             `json:"metrics_sha256"`
	ToolVersions  ToolVersions       `json:"tool_versions"`
	Verdict       string             `json:"verdict"` // pass | fail
}

// MeasureOptions configures one measurement run.
type MeasureOptions struct {
	Source          string
	DurationSec     int // 0 = whole local file; >0 limits the ffmpeg pull window
	OutDir          string
	Thresholds      MeasureThresholds
	SpaceProVersion string
}

// MeasureDeps wires subprocess/clock dependencies for offline testing.
type MeasureDeps struct {
	Runner cli.CommandRunner
	Now    func() time.Time
}

var reShowInfoPTS = regexp.MustCompile(`pts_time:([0-9]+(?:\.[0-9]+)?)`)
var reFFmpegVersion = regexp.MustCompile(`ffmpeg version ([^ \r\n]+)`)

type ffprobeDocument struct {
	Streams []struct {
		Index        int    `json:"index"`
		CodecType    string `json:"codec_type"`
		CodecName    string `json:"codec_name"`
		Width        int    `json:"width"`
		Height       int    `json:"height"`
		RFrameRate   string `json:"r_frame_rate"`
		AvgFrameRate string `json:"avg_frame_rate"`
		NbFrames     string `json:"nb_frames"`
		SideDataList []struct {
			SideDataType string   `json:"side_data_type"`
			Rotation     *float64 `json:"rotation"`
		} `json:"side_data_list"`
		Tags struct {
			Rotate string `json:"rotate"`
		} `json:"tags"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

func newMeasureCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		source      string
		durationSec int
		outDir      string
		minChange   float64
		maxBlack    float64
		maxFreeze   float64
		maxStallMS  float64
	)

	cmd := &cobra.Command{
		Use:   "measure",
		Short: "Quantify the real changing-frame rate, black/freeze segments and PTS stalls of a cast FLV URL or local clip",
		Example: "  spacepro cast measure --source http://127.0.0.1:13342/test.flv?abr_pts=-800 --duration-sec 30 --out cast-measure --json\n" +
			"  spacepro cast measure --source sample.mp4 --out ./evidence --json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(source) == "" {
				return cli.ValidationError("CAST_MEASURE_SOURCE_REQUIRED", "Pass --source with an HTTP-FLV/HTTP video URL or a local media file.")
			}
			if durationSec < 0 || durationSec > 3600 {
				return cli.ValidationError("CAST_MEASURE_DURATION", "--duration-sec must be between 0 and 3600 seconds.")
			}
			th := DefaultMeasureThresholds()
			if minChange > 0 {
				if minChange > 120 {
					return cli.ValidationError("CAST_MEASURE_THRESHOLD", "--min-real-change-fps must be at most 120.")
				}
				th.MinRealChangeFPS = minChange
			}
			if maxBlack > 0 {
				if maxBlack > 1 {
					return cli.ValidationError("CAST_MEASURE_THRESHOLD", "--max-black-ratio must be between 0 and 1.")
				}
				th.MaxBlackRatio = maxBlack
			}
			if maxFreeze > 0 {
				th.MaxFreezeSec = maxFreeze
			}
			if maxStallMS > 0 {
				th.MaxStallGapMS = maxStallMS
			}

			opts := MeasureOptions{
				Source:          strings.TrimSpace(source),
				DurationSec:     durationSec,
				OutDir:          strings.TrimSpace(outDir),
				Thresholds:      th,
				SpaceProVersion: app.Version,
			}

			var (
				rep *MeasureReport
				err error
			)
			if hooks.RunMeasure != nil {
				rep, err = hooks.RunMeasure(cmd.Context(), opts)
			} else {
				rep, err = RunMeasure(cmd.Context(), opts, MeasureDeps{Runner: app.Runner, Now: hooks.Now})
			}
			if err != nil {
				return err
			}

			render := func(w io.Writer, color bool) { renderMeasureHuman(w, color, rep, app.Redact) }
			if rep.Verdict != "pass" {
				failed := 0
				for _, c := range rep.Checks {
					if !c.Pass {
						failed++
					}
				}
				return app.WriteFailedResult(cmd, nil, rep,
					cli.RuntimeError("CAST_MEASURE_THRESHOLD_FAILED",
						fmt.Sprintf("cast measure verdict=fail: %d of %d check(s) failed (real_change_fps=%.2f, black_ratio=%.4f).",
							failed, len(rep.Checks), rep.Measured.RealChangeFPS, rep.Measured.BlackRatio), nil),
					render)
			}
			return app.WriteResult(cmd, nil, rep, render)
		},
	}

	cmd.Flags().StringVar(&source, "source", "", "FLV/HTTP video URL (pulled through ffmpeg) or a local media file path")
	cmd.Flags().IntVar(&durationSec, "duration-sec", 30, "Limit the URL pull/analysis window in seconds (0 = whole local file)")
	cmd.Flags().StringVar(&outDir, "out", "", "Evidence directory for metrics.json and contact sheets (default: ./cast-measure-<timestamp>)")
	cmd.Flags().Float64Var(&minChange, "min-real-change-fps", 0, "Override min_real_change_fps threshold (default 30)")
	cmd.Flags().Float64Var(&maxBlack, "max-black-ratio", 0, "Override max_black_ratio threshold (default 0.01)")
	cmd.Flags().Float64Var(&maxFreeze, "max-freeze-sec", 0, "Override max_freeze_sec threshold (default 0.5)")
	cmd.Flags().Float64Var(&maxStallMS, "max-stall-gap-ms", 0, "Override max_stall_gap_ms threshold (default 1000)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// RunMeasure executes the full measure pipeline and writes metrics.json plus
// contact sheets into the output directory.
func RunMeasure(ctx context.Context, opts MeasureOptions, deps MeasureDeps) (*MeasureReport, error) {
	if strings.TrimSpace(opts.Source) == "" {
		return nil, cli.ValidationError("CAST_MEASURE_SOURCE_REQUIRED", "Pass --source with a media URL or local file.")
	}
	if opts.DurationSec < 0 || opts.DurationSec > 3600 {
		return nil, cli.ValidationError("CAST_MEASURE_DURATION", "--duration-sec must be 0..3600.")
	}
	th := opts.Thresholds
	if th == (MeasureThresholds{}) {
		th = DefaultMeasureThresholds()
	}
	now := deps.Now
	if now == nil {
		now = time.Now
	}
	runner := deps.Runner
	if runner == nil {
		runner = cli.OSRunner{}
	}

	if _, err := runner.LookPath("ffmpeg"); err != nil {
		return nil, cli.NewError(cli.ExitAuthOrConfirm, "CAST_FFMPEG_MISSING",
			"ffmpeg was not found in PATH; cast measure requires FFmpeg (ffmpeg + ffprobe).").
			WithRemediation("Install FFmpeg (e.g. `brew install ffmpeg`) and retry.")
	}
	if _, err := runner.LookPath("ffprobe"); err != nil {
		return nil, cli.NewError(cli.ExitAuthOrConfirm, "CAST_FFMPEG_MISSING",
			"ffprobe was not found in PATH; cast measure requires FFmpeg (ffmpeg + ffprobe).").
			WithRemediation("Install FFmpeg (e.g. `brew install ffmpeg`) and retry.")
	}

	source := strings.TrimSpace(opts.Source)
	sourceKind := "file"
	if strings.Contains(source, "://") {
		sourceKind = "url"
	}
	if sourceKind == "file" {
		st, err := os.Stat(source)
		if err != nil || !st.Mode().IsRegular() {
			return nil, cli.OfflineError("CAST_SOURCE_UNREACHABLE",
				fmt.Sprintf("Local source is not a readable regular file: %s", source)).
				WithCause(err).
				WithRemediation("Pass an existing local recording or an absolute http(s):// FLV URL.")
		}
	}

	// Bound the whole pipeline: live pulls are paced by the server; the window
	// plus a generous decode/probe margin must never hang an agent run.
	timeout := 120 * time.Second
	if opts.DurationSec > 0 {
		timeout = time.Duration(opts.DurationSec+90) * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	startedAt := now().UTC()
	probe, err := probeMediaSource(ctx, runner, source)
	if err != nil {
		return nil, sourceUnreachableError(sourceKind, "ffprobe could not read the source", err)
	}

	outDir := strings.TrimSpace(opts.OutDir)
	if outDir == "" {
		d, mkErr := os.MkdirTemp("", "spacepro-cast-measure-")
		if mkErr != nil {
			return nil, cli.RuntimeError("CAST_OUT_DIR", "Could not create a temporary output directory.", mkErr)
		}
		outDir = d
	}
	if abs, absErr := filepath.Abs(outDir); absErr == nil {
		outDir = abs
	}
	if mkErr := os.MkdirAll(outDir, 0o755); mkErr != nil {
		return nil, cli.RuntimeError("CAST_OUT_DIR", fmt.Sprintf("Cannot create output directory %s: %v", outDir, mkErr), mkErr)
	}

	estimatedFrames := probe.FrameCount
	if estimatedFrames <= 0 {
		if opts.DurationSec > 0 {
			estimatedFrames = int(probe.FPSNominal * float64(opts.DurationSec))
		} else if probe.DurationSec > 0 {
			estimatedFrames = int(probe.DurationSec * probe.FPSNominal)
		}
	}

	metrics, sheets, err := decodeAndAnalyze(ctx, source, opts.DurationSec, probe, estimatedFrames, outDir)
	if err != nil {
		return nil, sourceUnreachableError(sourceKind, "ffmpeg decode/frame analysis failed", err)
	}
	if metrics.DecodedFrames == 0 {
		return nil, cli.OfflineError("CAST_SOURCE_NO_FRAMES",
			"ffmpeg decoded zero video frames from the source; the link may be up but carries no video.").
			WithRemediation("Run `spacepro cast diagnose --json` to inspect wake/media/FLV stages.")
	}
	metrics.OrientationHint = probe.OrientationHint

	versions := ToolVersions{
		FFmpeg:   toolVersion(ctx, runner, "ffmpeg"),
		FFprobe:  toolVersion(ctx, runner, "ffprobe"),
		SpacePro: opts.SpaceProVersion,
	}

	rep := &MeasureReport{
		SchemaVersion: MeasureSchemaVersion,
		Source:        source,
		SourceKind:    sourceKind,
		StartedAt:     startedAt,
		DurationSec:   opts.DurationSec,
		OutDir:        outDir,
		FFProbe:       *probe,
		Measured:      *metrics,
		Thresholds:    th,
		ContactSheet:  make([]string, 0, len(sheets)),
		SheetInfo:     sheets,
		ToolVersions:  versions,
	}
	for _, s := range sheets {
		rep.ContactSheet = append(rep.ContactSheet, s.Path)
	}
	rep.Checks = buildMeasureChecks(rep, sheets)
	rep.MetricsSHA256 = HashMeasureMetrics(rep.FFProbe, rep.Measured, rep.Thresholds, rep.Checks)
	rep.Verdict = VerdictFromChecks(rep.Checks)

	if err := writeJSONFile(filepath.Join(outDir, "metrics.json"), rep); err != nil {
		return nil, cli.RuntimeError("CAST_REPORT_WRITE", "Failed to write metrics.json.", err)
	}
	return rep, nil
}

// HashMeasureMetrics returns the deterministic SHA-256 over the canonical
// measurement payload (probe + measured metrics + thresholds + checks),
// excluding artifact paths, timestamps and tool versions.
func HashMeasureMetrics(p FFProbeInfo, m MeasuredMetrics, th MeasureThresholds, checks []MeasureCheck) string {
	payload := struct {
		FFProbe    FFProbeInfo       `json:"ffprobe"`
		Measured   MeasuredMetrics   `json:"measured"`
		Thresholds MeasureThresholds `json:"thresholds"`
		Checks     []MeasureCheck    `json:"checks"`
	}{p, m, th, checks}
	b, _ := json.Marshal(payload)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// VerdictFromChecks returns "pass" only when every check passes.
func VerdictFromChecks(checks []MeasureCheck) string {
	for _, c := range checks {
		if !c.Pass {
			return "fail"
		}
	}
	return "pass"
}

func buildMeasureChecks(rep *MeasureReport, sheets []ContactSheetInfo) []MeasureCheck {
	p := rep.FFProbe
	m := rep.Measured
	th := rep.Thresholds

	longestFreeze := 0.0
	for _, seg := range m.FreezeSegments {
		if d := seg.End - seg.Start; d > longestFreeze {
			longestFreeze = d
		}
	}
	maxGap := 0.0
	for _, st := range m.Stalls {
		if st.GapMS > maxGap {
			maxGap = st.GapMS
		}
	}

	checks := []MeasureCheck{
		{
			ID:   "ffprobe_video",
			Pass: p.Codec != "" && p.Width > 0 && p.Height > 0,
			Detail: fmt.Sprintf("%s %dx%d nominal %.2f fps (%s), container frames=%d, audio=%s, orientation=%s",
				p.Codec, p.Width, p.Height, p.FPSNominal, p.FPSRate, p.FrameCount, p.Audio, p.OrientationHint),
		},
		{
			ID:     "decoded_frames",
			Pass:   m.DecodedFrames > 0,
			Detail: fmt.Sprintf("ffmpeg decoded %d video frames at the %dx%d analysis grid", m.DecodedFrames, analysisWidth, analysisHeight),
		},
		{
			ID:   "real_change_fps",
			Pass: m.RealChangeFPS >= th.MinRealChangeFPS,
			Detail: fmt.Sprintf("real changing-frame rate %.2f fps (gate >= %.0f); container nominal %.2f fps is scheduling only and is not counted as real change",
				m.RealChangeFPS, th.MinRealChangeFPS, p.FPSNominal),
		},
		{
			ID:   "black_ratio",
			Pass: m.BlackRatio <= th.MaxBlackRatio,
			Detail: fmt.Sprintf("fully-black frame share %.4f (gate <= %.2f; per-pixel black regions in test patterns/dark UI are not counted); %d black segment(s)",
				m.BlackRatio, th.MaxBlackRatio, len(m.BlackSegments)),
		},
		{
			ID:   "freeze_segments",
			Pass: longestFreeze <= th.MaxFreezeSec,
			Detail: fmt.Sprintf("longest unchanged run %.3fs across %d freeze segment(s) (gate <= %.1fs)",
				longestFreeze, len(m.FreezeSegments), th.MaxFreezeSec),
		},
		{
			ID:   "stall_gap",
			Pass: maxGap <= th.MaxStallGapMS,
			Detail: fmt.Sprintf("largest presentation-timestamp gap %.1f ms across %d stall(s) (gate <= %.0f ms); inter-frame p95 %.1f ms",
				maxGap, len(m.Stalls), th.MaxStallGapMS, m.TimestampGapsP95MS),
		},
	}
	if len(sheets) > 0 && sheets[0].Width > 0 && sheets[0].Height > 0 && sheets[0].Bytes > 0 {
		s := sheets[0]
		checks = append(checks, MeasureCheck{
			ID:     "contact_sheet",
			Pass:   true,
			Detail: fmt.Sprintf("%s %dx%d %d bytes (JPEG contact sheet, %d sampled tiles)", filepath.Base(s.Path), s.Width, s.Height, s.Bytes, contactTileCount),
		})
	} else {
		checks = append(checks, MeasureCheck{
			ID:     "contact_sheet",
			Pass:   false,
			Detail: "contact sheet was not produced or failed dimension validation",
		})
	}
	return checks
}

func probeMediaSource(ctx context.Context, runner cli.CommandRunner, source string) (*FFProbeInfo, error) {
	args := []string{
		"-v", "error",
		"-show_entries", "stream=index,codec_type,codec_name,width,height,r_frame_rate,avg_frame_rate,nb_frames:stream_side_data_list",
		"-show_entries", "format=duration",
		"-of", "json",
		source,
	}
	res, err := runner.Run(ctx, "ffprobe", args...)
	if err != nil && strings.TrimSpace(res.Stdout) == "" {
		return nil, err
	}
	var doc ffprobeDocument
	if jerr := json.Unmarshal([]byte(res.Stdout), &doc); jerr != nil {
		return nil, fmt.Errorf("ffprobe JSON parse failed: %w (stderr: %s)", jerr, truncate(res.Stderr, 512))
	}
	info := &FFProbeInfo{Audio: "none", OrientationHint: "none"}
	if d, perr := strconv.ParseFloat(strings.TrimSpace(doc.Format.Duration), 64); perr == nil {
		info.DurationSec = d
	}
	for _, st := range doc.Streams {
		if st.CodecType == "audio" && info.Audio == "none" {
			info.Audio = st.CodecName
		}
		if st.CodecType != "video" || info.Codec != "" {
			continue
		}
		info.Codec = st.CodecName
		info.Width = st.Width
		info.Height = st.Height
		info.FPSRate = st.RFrameRate
		info.FPSNominal = parseFrameRate(st.RFrameRate)
		if info.FPSNominal <= 0 {
			info.FPSNominal = parseFrameRate(st.AvgFrameRate)
			info.FPSRate = st.AvgFrameRate
		}
		if n, perr := strconv.Atoi(strings.TrimSpace(st.NbFrames)); perr == nil && n > 0 {
			info.FrameCount = n
		}
		info.OrientationHint = parseOrientation(st.SideDataList, st.Tags.Rotate)
	}
	if info.Codec == "" {
		return nil, fmt.Errorf("ffprobe found no video stream (stderr: %s)", truncate(res.Stderr, 512))
	}
	return info, nil
}

func parseFrameRate(rate string) float64 {
	rate = strings.TrimSpace(rate)
	if rate == "" || rate == "N/A" {
		return 0
	}
	if num, den, ok := strings.Cut(rate, "/"); ok {
		n, e1 := strconv.ParseFloat(strings.TrimSpace(num), 64)
		d, e2 := strconv.ParseFloat(strings.TrimSpace(den), 64)
		if e1 == nil && e2 == nil && d > 0 {
			return n / d
		}
		return 0
	}
	v, err := strconv.ParseFloat(rate, 64)
	if err != nil {
		return 0
	}
	return v
}

func parseOrientation(sideData []struct {
	SideDataType string   `json:"side_data_type"`
	Rotation     *float64 `json:"rotation"`
}, legacyRotate string) string {
	rot := 0.0
	found := false
	for _, sd := range sideData {
		if sd.Rotation != nil {
			rot = *sd.Rotation
			found = true
			break
		}
	}
	if !found && strings.TrimSpace(legacyRotate) != "" {
		if v, err := strconv.ParseFloat(strings.TrimSpace(legacyRotate), 64); err == nil {
			rot = v
			found = true
		}
	}
	if !found {
		return "none"
	}
	norm := int(mathRound(rot)) % 360
	if norm < 0 {
		norm += 360
	}
	if norm == 0 || norm == 360 {
		return "none"
	}
	return fmt.Sprintf("rotate_%d", norm)
}

func mathRound(v float64) int {
	return int(roundTo(v, 0))
}

func toolVersion(ctx context.Context, runner cli.CommandRunner, tool string) string {
	res, err := runner.Run(ctx, tool, "-version")
	if err != nil && res.Stdout == "" {
		return "unknown"
	}
	first := res.Stdout
	if i := strings.IndexByte(first, '\n'); i >= 0 {
		first = first[:i]
	}
	if m := reFFmpegVersion.FindStringSubmatch(first); len(m) == 2 {
		return m[1]
	}
	return strings.TrimSpace(first)
}

// decodeAndAnalyze runs ffmpeg to RGB24 frames on the analysis grid, pairs
// showinfo PTS values with frame order, and aggregates metrics + sheet.
func decodeAndAnalyze(ctx context.Context, source string, durationSec int, probe *FFProbeInfo, estimatedFrames int, outDir string) (*MeasuredMetrics, []ContactSheetInfo, error) {
	analyzer := newStreamAnalyzer(probe.FPSNominal, estimatedFrames)

	args := []string{"-nostdin", "-hide_banner", "-loglevel", "info"}
	if durationSec > 0 {
		args = append(args, "-t", strconv.Itoa(durationSec))
	}
	args = append(args,
		"-i", source,
		"-map", "0:v:0", "-an",
		"-vf", fmt.Sprintf("scale=%d:%d:flags=area,showinfo", analysisWidth, analysisHeight),
		"-fps_mode", "passthrough",
		"-f", "rawvideo", "-pix_fmt", "rgb24", "-",
	)

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return nil, nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, nil, err
	}

	ptsCh := make(chan float64)
	var stderrBuf bytes.Buffer
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(ptsCh)
		sc := bufio.NewScanner(stderrPipe)
		sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
		for sc.Scan() {
			line := sc.Text()
			stderrBuf.WriteString(line)
			stderrBuf.WriteByte('\n')
			if m := reShowInfoPTS.FindStringSubmatch(line); len(m) == 2 {
				if t, perr := strconv.ParseFloat(m[1], 64); perr == nil {
					ptsCh <- t
				}
			}
		}
	}()

	frameSize := analysisWidth * analysisHeight * 3
	frameBuf := make([]byte, frameSize)
	readErr := error(nil)
	for {
		_, rerr := io.ReadFull(stdout, frameBuf)
		if rerr != nil {
			if rerr == io.EOF || rerr == io.ErrUnexpectedEOF {
				break
			}
			readErr = rerr
			break
		}
		var pts float64
		select {
		case p, ok := <-ptsCh:
			if ok {
				pts = p
			} else {
				pts = float64(analyzer.n) * analyzer.frameDur
			}
		case <-ctx.Done():
			readErr = ctx.Err()
			break
		}
		if readErr != nil {
			break
		}
		analyzer.observe(frameBuf, pts)
	}
	_ = stdout.Close()
	waitErr := cmd.Wait()
	wg.Wait()

	if readErr != nil {
		return nil, nil, fmt.Errorf("reading decoded frames: %w", readErr)
	}
	if analyzer.n == 0 {
		return nil, nil, fmt.Errorf("ffmpeg produced no frames (exit=%v): %s", waitErr, truncate(stderrBuf.String(), 800))
	}
	metrics := analyzer.finish(probe.OrientationHint)

	sheetPath, sw, sh, sb, sheetErr := analyzer.writeContactSheet(outDir)
	sheets := []ContactSheetInfo{}
	if sheetErr == nil && sheetPath != "" {
		sheets = append(sheets, ContactSheetInfo{Path: sheetPath, Width: sw, Height: sh, Bytes: sb})
	}
	if waitErr != nil {
		// Partial decode with frames is still measurable; surface the ffmpeg
		// tail in the first check detail via a returned warning is unnecessary:
		// zero-frame is the hard failure above. Keep the error for callers that
		// want it through the report checks later.
		_ = waitErr
	}
	return metrics, sheets, nil
}

func sourceUnreachableError(kind, msg string, cause error) *cli.CLIError {
	code := "CAST_SOURCE_UNREACHABLE"
	if kind == "file" {
		code = "CAST_SOURCE_READ_FAILED"
	}
	return cli.OfflineError(code, msg+": "+truncate(cause.Error(), 300)).
		WithCause(cause).
		WithRemediation("Verify the source path/URL, that ffmpeg can open it, and for live FLV run `spacepro cast diagnose --json`.")
}

func writeJSONFile(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func truncate(s string, n int) string {
	s = strings.ReplaceAll(s, "\r", " ")
	if len(s) <= n {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(s[:n]) + "…"
}

func renderMeasureHuman(w io.Writer, color bool, rep *MeasureReport, redact func(string) string) {
	cli.PrintHeader(w, "Cast Link Quantitative Measure", color)
	cli.PrintKV(w, "Verdict", cli.Badge(rep.Verdict, color))
	cli.PrintKV(w, "Source", redact(rep.Source))
	cli.PrintKV(w, "Started", rep.StartedAt.Format(time.RFC3339))
	cli.PrintKV(w, "Window", fmt.Sprintf("%d s", rep.DurationSec))
	p := rep.FFProbe
	cli.PrintKV(w, "Container", fmt.Sprintf("%s %dx%d nominal %.2f fps (%s), frames=%d, audio=%s, orientation=%s",
		p.Codec, p.Width, p.Height, p.FPSNominal, p.FPSRate, p.FrameCount, p.Audio, p.OrientationHint))
	m := rep.Measured
	cli.PrintKV(w, "Decoded frames", strconv.Itoa(m.DecodedFrames))
	cli.PrintKV(w, "Real change fps", fmt.Sprintf("%.2f (gate >= %.0f; nominal %.2f not counted)", m.RealChangeFPS, rep.Thresholds.MinRealChangeFPS, p.FPSNominal))
	cli.PrintKV(w, "Black ratio", fmt.Sprintf("%.4f (gate <= %.2f), segments=%d", m.BlackRatio, rep.Thresholds.MaxBlackRatio, len(m.BlackSegments)))
	cli.PrintKV(w, "Freeze segments", fmt.Sprintf("%d (longest gate %.1fs)", len(m.FreezeSegments), rep.Thresholds.MaxFreezeSec))
	cli.PrintKV(w, "Stalls", fmt.Sprintf("%d (max gap gate %.0f ms), p95 interval %.1f ms", len(m.Stalls), rep.Thresholds.MaxStallGapMS, m.TimestampGapsP95MS))
	cli.PrintKV(w, "Mean frame delta", fmt.Sprintf("%.3f / 255", m.MeanFrameDelta))
	if len(rep.ContactSheet) > 0 {
		cli.PrintKV(w, "Contact sheet", redact(rep.ContactSheet[0]))
	}
	cli.PrintKV(w, "Metrics sha256", rep.MetricsSHA256)
	cli.PrintKV(w, "Tool versions", fmt.Sprintf("ffmpeg %s / spacepro %s", rep.ToolVersions.FFmpeg, rep.ToolVersions.SpacePro))
	fmt.Fprintln(w)
	rows := make([][]string, 0, len(rep.Checks))
	for _, c := range rep.Checks {
		rows = append(rows, []string{cli.Badge(map[bool]string{true: "PASS", false: "FAIL"}[c.Pass], color), c.ID, c.Detail})
	}
	cli.PrintTable(w, []string{"RESULT", "CHECK", "DETAIL"}, rows)
}
