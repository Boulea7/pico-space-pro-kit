package cast

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const (
	// Only standalone media demuxers may open the selected local file.
	sampleFormats    = "flv,matroska,webm,mov,mp4,m4a,3gp,3g2,mj2,mpegts,avi"
	sampleFrameLimit = 4096
	motionThreshold  = 1.0 // Mean 8-bit difference in any Y, U or V plane.
	audioThresholdDB = -50.0
	audioRate        = 48000
	stallSeconds     = 1.0
)

type sampleVideo struct {
	Width        int     `json:"width"`
	Height       int     `json:"height"`
	Frames       int     `json:"frames"`
	Changes      int     `json:"picture_changes"`
	Span         float64 `json:"pts_span_seconds"`
	ChangeFPS    float64 `json:"picture_changes_per_second"`
	RepeatedPTS  int     `json:"repeated_pts"`
	BackwardsPTS int     `json:"backwards_pts"`
	LongestGap   float64 `json:"longest_pts_gap_seconds"`
	LongestStill float64 `json:"longest_unchanged_seconds"`
}

type sampleAudio struct {
	Status       string  `json:"status"`
	Tracks       int     `json:"tracks"`
	Selected     int     `json:"selected_track"`
	Blocks       int     `json:"blocks"`
	Active       int     `json:"blocks_above_threshold"`
	LongestQuiet float64 `json:"longest_quiet_or_missing_seconds"`
}

type sampleReport struct {
	Status       string      `json:"status"`
	Window       int         `json:"window_limit_seconds"`
	Observed     float64     `json:"sampled_seconds"`
	MinMotionFPS float64     `json:"min_motion_fps"`
	MinWidth     int         `json:"min_width,omitempty"`
	MinHeight    int         `json:"min_height,omitempty"`
	RequireAudio bool        `json:"require_audio"`
	Video        sampleVideo `json:"video"`
	Audio        sampleAudio `json:"audio"`
	Receiver     string      `json:"receiver_observation"`
}

type mediaStream struct {
	Index       int
	Type        string `json:"codec_type"`
	Width       int
	Height      int
	Disposition struct {
		AttachedPic int `json:"attached_pic"`
	}
}

func newSampleCheckCmd(app *cli.App) *cobra.Command {
	var sample, minSize string
	var options sampleReport
	cmd := &cobra.Command{
		Use:     "sample-check",
		Short:   "Check a local moving test clip for decoded picture changes, timestamp stalls and sound",
		Example: "  spacepro cast sample-check --sample receiver.mkv --min-size 1920x1080 --min-motion-fps 25 --require-audio --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			report := options
			if strings.TrimSpace(sample) == "" || strings.Contains(sample, "://") {
				return cli.ValidationError("CAST_LOCAL_SAMPLE_REQUIRED", "Pass --sample with a local recording file.")
			}
			if minSize != "" {
				w, h, ok := strings.Cut(minSize, "x")
				width, ew := strconv.Atoi(w)
				height, eh := strconv.Atoi(h)
				if !ok || ew != nil || eh != nil || width < 1 || height < 1 {
					return cli.ValidationError("CAST_SAMPLE_SIZE", "Pass a minimum size such as 1920x1080.")
				}
				report.MinWidth, report.MinHeight = width, height
			}
			if report.Audio.Selected < 1 {
				return cli.ValidationError("CAST_AUDIO_TRACK", "Audio track numbering starts at 1.")
			}
			if report.Window < 1 || report.Window > 30 || math.IsNaN(report.MinMotionFPS) || report.MinMotionFPS <= 0 || report.MinMotionFPS > 120 {
				return cli.ValidationError("CAST_SAMPLE_LIMITS", "Choose a window of 1–30 seconds and a minimum motion rate above zero and at most 120.")
			}
			report.Status = "not_checked"
			report.Audio.Status = "not_checked"
			report.Receiver = "not_observed"
			render := func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Local cast sample", color)
				cli.PrintKV(w, "Sample", report.Status)
				v := report.Video
				cli.PrintKV(w, "Video", fmt.Sprintf("%dx%d, %d decoded, %d picture changes in %.3f s (%.2f/s)", v.Width, v.Height, v.Frames, v.Changes, v.Span, v.ChangeFPS))
				cli.PrintKV(w, "Presentation", fmt.Sprintf("%d repeated / %d backwards PTS, largest gap %.3f s, longest hold %.3f s", v.RepeatedPTS, v.BackwardsPTS, v.LongestGap, v.LongestStill))
				a := report.Audio
				cli.PrintKV(w, "Audio", fmt.Sprintf("%s, %d/%d active blocks, longest quiet or missing interval %.3f s", a.Status, a.Active, a.Blocks, a.LongestQuiet))
				cli.PrintKV(w, "Meeting recipient and microphone identity", "require independent observation")
			}
			if app.Options.DryRun {
				return app.WriteResult(cmd, nil, report, render)
			}
			path, err := filepath.Abs(sample)
			if err != nil {
				return cli.ValidationError("CAST_SAMPLE_PATH", "Could not resolve the local recording path.")
			}
			info, err := os.Stat(path)
			if err != nil || !info.Mode().IsRegular() {
				return cli.ValidationError("CAST_SAMPLE_FILE", "Choose an existing regular recording file.")
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 60*time.Second)
			defer cancel()
			if err := report.analyze(ctx, app.Runner, path); err != nil {
				return app.WriteFailedResult(cmd, nil, report, err, render)
			}
			return app.WriteResult(cmd, nil, report, render)
		},
	}
	cmd.Flags().StringVar(&sample, "sample", "", "Existing local FLV, MP4/MOV, MKV/WebM, TS or AVI recording")
	cmd.Flags().IntVar(&options.Window, "seconds", 10, "Analyze up to this many seconds from the start (1–30)")
	cmd.Flags().StringVar(&minSize, "min-size", "", "Require at least this decoded width and height, for example 1920x1080")
	cmd.Flags().Float64Var(&options.MinMotionFPS, "min-motion-fps", 1, "Required average number of visibly changing frames per second of a moving test pattern")
	cmd.Flags().IntVar(&options.Audio.Selected, "audio-track", 1, "Audio track to inspect, numbered from 1 (OBS recordings may have multiple tracks)")
	cmd.Flags().BoolVar(&options.RequireAudio, "require-audio", false, "Require test audio above -50 dBFS with no 1-second quiet or missing interval")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func (r *sampleReport) analyze(ctx context.Context, runner cli.CommandRunner, path string) error {
	for _, tool := range []string{"ffprobe", "ffmpeg"} {
		if _, err := runner.LookPath(tool); err != nil {
			return cli.OfflineError("CAST_DECODER_MISSING", tool+" is required to inspect a local recording.").WithRemediation("Install FFmpeg including ffprobe, then retry.")
		}
	}
	r.Status = "decode_unconfirmed"
	options := []string{"-v", "error", "-protocol_whitelist", "file", "-format_whitelist", sampleFormats}
	probe, err := runner.Run(ctx, "ffprobe", append(options, "-show_entries", "stream=index,codec_type,width,height:stream_disposition=attached_pic:format=duration", "-of", "json", path)...)
	var metadata struct {
		Streams []mediaStream
		Format  struct{ Duration string }
	}
	if err != nil || json.Unmarshal([]byte(probe.Stdout), &metadata) != nil {
		return cli.RuntimeError("CAST_SAMPLE_PROBE", "The local media container could not be read.", err)
	}
	decode := func(stream int, args ...string) (string, error) {
		input := append([]string{"-nostdin", "-xerror", "-copyts", "-start_at_zero", "-filter_threads", "1", "-threads", "2"}, options...)
		input = append(input, "-t", strconv.Itoa(r.Window), "-i", path, "-map", fmt.Sprintf("0:%d", stream))
		input = append(input, args...)
		out, err := runner.Run(ctx, "ffmpeg", append(input, "-f", "null", "-")...)
		return out.Stdout, err
	}
	video, audio := -1, -1
	for _, s := range metadata.Streams {
		if s.Type == "video" && s.Disposition.AttachedPic == 0 && video == -1 {
			video = s.Index
			r.Video.Width, r.Video.Height = s.Width, s.Height
		}
		if s.Type == "audio" {
			r.Audio.Tracks++
			if r.Audio.Tracks == r.Audio.Selected {
				audio = s.Index
			}
		}
	}
	if r.Audio.Selected > 1 && audio == -1 {
		r.Status = "invalid_audio_track"
		r.Audio.Status = "selected_track_missing"
		return cli.ValidationError("CAST_AUDIO_TRACK", fmt.Sprintf("The recording contains %d audio track(s).", r.Audio.Tracks))
	}
	if video == -1 {
		r.Status = "video_missing"
		return cli.RuntimeError("CAST_SAMPLE_VIDEO", "The recording contains no video track.", nil)
	}
	// Compare decoded frames before the output muxer can duplicate or retime them.
	metrics, err := decode(video, "-vf", "scale=160:90:flags=area,format=yuv444p,metadata=mode=delete,signalstats,metadata=mode=print:file=-", "-fps_mode", "passthrough", "-frames:v", strconv.Itoa(sampleFrameLimit))
	if err != nil {
		return cli.RuntimeError("CAST_VIDEO_DECODE", "Could not decode the selected video within the sampling limits.", err)
	}
	frames, err := readMeasurements(metrics, false)
	if err != nil {
		return cli.RuntimeError("CAST_VIDEO_TIMESTAMPS", "Decoded video lacks usable timing or picture measurements.", err)
	}
	var blocks []measurement
	r.Audio.Status = "track_missing"
	if audio >= 0 {
		r.Audio.Status = "decode_unconfirmed"
		// RMS classifies blocks. Sample-level silence boundaries also catch a full
		// second of silence that starts and ends inside two otherwise active blocks.
		const audioFilter = "aresample=48000,asetnsamples=n=4800:p=0,ametadata=mode=delete," +
			"silencedetect=noise=-50dB:duration=0.1," +
			"astats=metadata=1:reset=1:measure_perchannel=none:measure_overall=RMS_level+Number_of_samples,ametadata=mode=print:file=-"
		metrics, err := decode(audio, "-af", audioFilter)
		if err != nil {
			return cli.RuntimeError("CAST_AUDIO_DECODE", "Could not decode the selected audio track.", err)
		}
		blocks, err = readMeasurements(metrics, true)
		if err != nil {
			return cli.RuntimeError("CAST_AUDIO_LEVELS", "Decoded audio lacks usable timing or level measurements.", err)
		}
	}
	// A video stream can end early while OBS keeps writing audio to the file.
	end, durationErr := strconv.ParseFloat(metadata.Format.Duration, 64)
	if durationErr != nil || end < 0 || math.IsNaN(end) || math.IsInf(end, 0) {
		end = 0
	}
	if len(frames) > 0 {
		end = max(end, frames[len(frames)-1].at)
	}
	if len(blocks) > 0 {
		end = max(end, blocks[len(blocks)-1].at+blocks[len(blocks)-1].duration)
	}
	r.Observed = rounded(min(float64(r.Window), end))
	r.Video.measure(frames, r.Observed)
	if audio >= 0 {
		r.Audio.measure(blocks, r.Observed)
	} else {
		r.Audio.LongestQuiet = r.Observed
	}
	v := r.Video
	switch {
	case v.Frames == sampleFrameLimit:
		r.Status = "frame_limit"
	case v.Width < r.MinWidth || v.Height < r.MinHeight:
		r.Status = "resolution_below_target"
	case v.RepeatedPTS > 0 || v.BackwardsPTS > 0:
		r.Status = "nonadvancing_timestamps"
	case v.Frames < 2 || v.Span < 0.8:
		r.Status = "insufficient_video"
	case v.Changes == 0:
		r.Status = "unchanged_picture"
	case v.LongestGap >= stallSeconds || v.LongestStill >= stallSeconds:
		r.Status = "video_stall"
	// Allow one millisecond of container timestamp quantization across the window.
	case float64(v.Changes) < r.MinMotionFPS*(v.Span-0.001):
		r.Status = "motion_below_target"
	case r.RequireAudio && r.Audio.Status != "signal_present":
		r.Status = "audio_requirement_unsatisfied"
	default:
		r.Status = "sample_meets_thresholds"
		return nil
	}
	return cli.RuntimeError("CAST_SAMPLE_BELOW_TARGET", "Local sample did not meet the requested motion and sound checks: "+r.Status+".", nil)
}

type measurement struct {
	at, value, duration      float64
	silenceStart, silenceEnd *float64
	fields                   int
}

func readMeasurements(output string, audio bool) ([]measurement, error) {
	var frames []measurement
	for line := range strings.SplitSeq(output, "\n") {
		if strings.HasPrefix(line, "frame:") {
			_, t, ok := strings.Cut(line, "pts_time:")
			ts, err := strconv.ParseFloat(strings.TrimSpace(t), 64)
			if !ok || err != nil || math.IsNaN(ts) || math.IsInf(ts, 0) {
				return nil, fmt.Errorf("missing presentation timestamp")
			}
			frames = append(frames, measurement{at: ts})
			continue
		}
		key, raw, ok := strings.Cut(line, "=")
		isAudio := key == "lavfi.astats.Overall.RMS_level" || key == "lavfi.astats.Overall.Number_of_samples" ||
			key == "lavfi.silence_start" || key == "lavfi.silence_end"
		isVideo := key == "lavfi.signalstats.YDIF" || key == "lavfi.signalstats.UDIF" || key == "lavfi.signalstats.VDIF"
		if !ok || len(frames) == 0 || !(audio && isAudio || !audio && isVideo) {
			continue
		}
		n, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 1) || (!audio && (n < 0 || n > 255)) {
			return nil, fmt.Errorf("invalid decoded frame measurement")
		}
		f := &frames[len(frames)-1]
		// Silence events carry their own source timestamps, independently of
		// the output block on which FFmpeg attaches that metadata.
		switch key {
		case "lavfi.silence_start", "lavfi.silence_end":
			if math.IsInf(n, 0) {
				return nil, fmt.Errorf("invalid silence timestamp")
			}
			if key == "lavfi.silence_start" {
				f.silenceStart = &n
			} else {
				f.silenceEnd = &n
			}
		case "lavfi.astats.Overall.Number_of_samples":
			if n < 1 || n > 4800 {
				return nil, fmt.Errorf("invalid audio block sample count")
			}
			f.duration = n / audioRate
			f.fields++
		default:
			f.fields++
			if audio || n > f.value {
				f.value = n
			}
		}
	}
	expected := 3
	if audio {
		expected = 2
	}
	for _, f := range frames {
		if f.fields != expected {
			return nil, fmt.Errorf("incomplete decoded frame measurement")
		}
	}
	return frames, nil
}

func rounded(value float64) float64 { return math.Round(value*1000) / 1000 }

func (v *sampleVideo) measure(frames []measurement, end float64) {
	v.Frames = len(frames)
	if len(frames) == 0 {
		return
	}
	lastChange := frames[0].at
	v.LongestStill = max(0, lastChange)
	for i, f := range frames[1:] {
		gap := f.at - frames[i].at
		v.LongestGap = max(v.LongestGap, gap)
		v.LongestStill = max(v.LongestStill, f.at-lastChange)
		switch {
		case gap == 0:
			v.RepeatedPTS++
		case gap < 0:
			v.BackwardsPTS++
		case f.value >= motionThreshold:
			v.Changes++
			lastChange = f.at
		}
	}
	v.LongestStill = rounded(max(v.LongestStill, end-lastChange))
	v.LongestGap = rounded(v.LongestGap)
	v.Span = rounded(frames[len(frames)-1].at - frames[0].at)
	if v.Span > 0 {
		v.ChangeFPS = rounded(float64(v.Changes) / v.Span)
	}
}

func (a *sampleAudio) measure(blocks []measurement, end float64) {
	a.Status = "below_threshold"
	lastActive := 0.0
	var openSilence *float64
	for _, b := range blocks {
		if b.at+b.duration <= 0 || b.at >= end {
			continue
		}
		a.Blocks++
		if b.silenceStart != nil {
			openSilence = b.silenceStart
		}
		if b.silenceEnd != nil && openSilence != nil {
			a.LongestQuiet = max(a.LongestQuiet, min(end, *b.silenceEnd)-max(0, *openSilence))
			openSilence = nil
		}
		if b.value < audioThresholdDB {
			continue
		}
		a.Active++
		a.LongestQuiet = max(a.LongestQuiet, b.at-lastActive)
		lastActive = max(lastActive, b.at+b.duration)
	}
	// FFmpeg can reach EOF during silence without emitting a silence_end event.
	if openSilence != nil {
		a.LongestQuiet = max(a.LongestQuiet, end-max(0, *openSilence))
	}
	a.LongestQuiet = rounded(max(a.LongestQuiet, end-lastActive))
	if a.Active > 0 {
		a.Status = "signal_present"
		if a.LongestQuiet >= stallSeconds {
			a.Status = "signal_with_gaps"
		}
	}
}
