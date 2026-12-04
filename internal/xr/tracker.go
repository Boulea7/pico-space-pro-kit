package xr

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// T47: PICO Motion Tracker (ankle pair + waist version) and Space Controller
// HyperSense haptics as first-class `spacepro xr tracker` commands.
//
// Grounding: docs/CONTROLLERS_AND_TRACKERS.md — 2.4 GHz link at 200 Hz,
// half-body 14 joints (index 0–13) / full-body 24 joints (0–23), 1–3
// independent object trackers, ~5 s single-glance calibration, magnetometer
// drift warnings near speakers/metal, and HyperSense LRA 50–500 Hz with
// amplitude 0..1 / duration 0..65535 ms. The live 200 Hz joint stream and the
// one-shot haptic pulse are OpenXR/Spatial-SDK runtime calls (app/harness
// side, T25/C zone); this package ships the catalog, fixture parsers,
// stream statistics, magnetic-warning decision matrix and validated haptic
// recipes with FakeRunner/temp-file tests. Real hardware results are 真机待验.

// JointInfo is one standard BodyTrackerRole joint index.
type JointInfo struct {
	Index   int    `json:"index"`
	Role    string `json:"role"`
	OpenXR  string `json:"openxr,omitempty"`
	Anatomy string `json:"anatomy"`
	Mode    string `json:"mode"` // half (0-13) | full (14-23 only in full set)
}

// BodyJoints is the canonical 24-joint PICO body tracking index table.
var BodyJoints = []JointInfo{
	{0, "Pelvis", "XR_BODY_JOINT_PELVIS_BD", "Pelvis / root (biggest gain from waist tracker)", "half"},
	{1, "LEFT_HIP", "XR_BODY_JOINT_LEFT_HIP_BD", "Left hip", "half"},
	{2, "RIGHT_HIP", "XR_BODY_JOINT_RIGHT_HIP_BD", "Right hip", "half"},
	{3, "SPINE1", "", "Lower spine", "half"},
	{4, "LEFT_KNEE", "", "Left knee", "half"},
	{5, "RIGHT_KNEE", "", "Right knee", "half"},
	{6, "SPINE2", "", "Mid spine", "half"},
	{7, "LEFT_ANKLE", "", "Left ankle (ankle tracker anchor)", "half"},
	{8, "RIGHT_ANKLE", "", "Right ankle (ankle tracker anchor)", "half"},
	{9, "SPINE3", "", "Upper spine / chest", "half"},
	{10, "LEFT_FOOT", "", "Left foot (step events)", "half"},
	{11, "RIGHT_FOOT", "", "Right foot (step events)", "half"},
	{12, "NECK", "", "Neck", "half"},
	{13, "LEFT_COLLAR", "", "Left collar", "half"},
	{14, "RIGHT_COLLAR", "", "Right collar", "full"},
	{15, "HEAD", "", "Head (driven by HMD 6DoF)", "full"},
	{16, "LEFT_SHOULDER", "", "Left shoulder", "full"},
	{17, "RIGHT_SHOULDER", "", "Right shoulder", "full"},
	{18, "LEFT_ELBOW", "", "Left elbow", "full"},
	{19, "RIGHT_ELBOW", "", "Right elbow", "full"},
	{20, "LEFT_WRIST", "", "Left wrist", "full"},
	{21, "RIGHT_WRIST", "", "Right wrist", "full"},
	{22, "LEFT_HAND", "", "Left hand (controller / hand tracking)", "full"},
	{23, "RIGHT_HAND", "", "Right hand (controller / hand tracking)", "full"},
}

// JointCatalog returns the joints for a mode ("half" → 14, "full"/"" → 24).
func JointCatalog(mode string) []JointInfo {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "half" || mode == "14" {
		out := make([]JointInfo, 0, 14)
		for _, j := range BodyJoints {
			if j.Index <= 13 {
				out = append(out, j)
			}
		}
		return out
	}
	out := make([]JointInfo, len(BodyJoints))
	copy(out, BodyJoints)
	return out
}

// TrackerDevice is one parsed tracker/controller telemetry line.
type TrackerDevice struct {
	Kind        string  `json:"kind"` // tracker | controller
	Index       int     `json:"index,omitempty"`
	Hand        string  `json:"hand,omitempty"`
	Link        string  `json:"link,omitempty"`
	Battery     int     `json:"battery,omitempty"`
	MagAnomaly  float64 `json:"mag_anomaly,omitempty"`
	MagUT       float64 `json:"mag_uT,omitempty"`
	YawDriftDeg float64 `json:"yaw_drift_deg,omitempty"`
	Raw         string  `json:"raw,omitempty"`
}

// MagneticWarning is the interference/drift assessment for one device.
type MagneticWarning struct {
	DeviceID string `json:"device_id"`
	Level    string `json:"level"` // high | medium
	Reason   string `json:"reason"`
	Advice   string `json:"advice"`
}

// TrackerStatusResult is the payload for `spacepro xr tracker status`.
type TrackerStatusResult struct {
	RawStatus        string            `json:"raw_status,omitempty"`
	RawControllers   string            `json:"raw_controllers,omitempty"`
	Trackers         []TrackerDevice   `json:"trackers"`
	Controllers      []TrackerDevice   `json:"controllers"`
	Warnings         []MagneticWarning `json:"warnings,omitempty"`
	MagneticInterf   bool              `json:"magnetic_interference"`
	BodyJointCatalog int               `json:"body_joint_catalog"`
	StreamHz         int               `json:"stream_hz"`
	Ready            bool              `json:"ready"`
	Source           string            `json:"source"`
	Note             string            `json:"note,omitempty"`
}

var reKVToken = regexp.MustCompile(`([A-Za-z_][A-Za-z0-9_]*)=([^\s]+)`)

// ParseTrackerDevices parses key=value telemetry lines. The exact vendor
// format of pvrtracking_inject is 真机待验; this tolerant parser consumes the
// kit fixture contract (e.g.
// `tracker id=0 role=left_ankle link=connected battery=82 mag_anomaly=0.1 yaw_drift_deg=1.2`).
func ParseTrackerDevices(raw, kind string) []TrackerDevice {
	var out []TrackerDevice
	for _, line := range strings.Split(raw, "\n") {
		low := strings.ToLower(line)
		if !strings.Contains(low, kind) {
			continue
		}
		kvs := map[string]string{}
		for _, m := range reKVToken.FindAllStringSubmatch(line, -1) {
			kvs[strings.ToLower(m[1])] = m[2]
		}
		if len(kvs) == 0 {
			continue
		}
		d := TrackerDevice{Kind: kind, Raw: strings.TrimSpace(line)}
		if v, ok := kvs["id"]; ok {
			d.Index, _ = strconv.Atoi(v)
		}
		if v, ok := kvs["hand"]; ok {
			d.Hand = strings.ToLower(v)
		}
		if v, ok := kvs["link"]; ok {
			d.Link = strings.ToLower(v)
		} else if v, ok := kvs["connected"]; ok {
			if v == "true" || v == "1" {
				d.Link = "connected"
			}
		}
		if v, ok := kvs["battery"]; ok {
			d.Battery, _ = strconv.Atoi(strings.TrimSuffix(v, "%"))
		}
		if v, ok := kvs["mag_anomaly"]; ok {
			d.MagAnomaly, _ = strconv.ParseFloat(v, 64)
		}
		if v, ok := kvs["mag_ut"]; ok {
			d.MagUT, _ = strconv.ParseFloat(v, 64)
		}
		if v, ok := kvs["yaw_drift_deg"]; ok {
			d.YawDriftDeg, _ = strconv.ParseFloat(v, 64)
		} else if v, ok := kvs["yaw_drift"]; ok {
			d.YawDriftDeg, _ = strconv.ParseFloat(v, 64)
		}
		out = append(out, d)
	}
	return out
}

// EvaluateMagneticWarnings applies the kit drift/interference decision matrix.
// Thresholds are conservative defaults to be calibrated on real hardware.
func EvaluateMagneticWarnings(devices []TrackerDevice) []MagneticWarning {
	var warns []MagneticWarning
	for _, d := range devices {
		id := d.Kind
		if d.Hand != "" {
			id += "-" + d.Hand
		} else {
			id += "-" + strconv.Itoa(d.Index)
		}
		switch {
		case d.MagAnomaly >= 0.7 || d.MagUT > 100:
			warns = append(warns, MagneticWarning{
				DeviceID: id, Level: "high",
				Reason: fmt.Sprintf("magnetic anomaly (anomaly=%.2f, mag_uT=%.1f) suggests a strong nearby magnet", d.MagAnomaly, d.MagUT),
				Advice: "Move the tracker away from speaker magnets, metal belt clips or the host PC; run the 5-second recalibration.",
			})
		case d.YawDriftDeg >= 5:
			warns = append(warns, MagneticWarning{
				DeviceID: id, Level: "medium",
				Reason: fmt.Sprintf("IMU yaw drift %.1f deg accumulated", d.YawDriftDeg),
				Advice: "Expose the tracker IR LEDs to the HMD cameras for ~1 second or trigger one-tap recalibration; do not restart the app.",
			})
		}
	}
	return warns
}

// JointFrame is one captured joint-stream frame (JSONL).
type JointFrame struct {
	Seq         int                   `json:"seq"`
	TimestampMs int64                 `json:"ts_ms"`
	Joints      map[string][3]float64 `json:"joints"`
}

// FrameGap records a timestamp gap larger than the 200 Hz nominal cadence.
type FrameGap struct {
	AfterSeq int   `json:"after_seq"`
	DeltaMs  int64 `json:"delta_ms"`
}

// StreamStats summarizes a captured joint stream.
type StreamStats struct {
	Mode                string     `json:"mode"`
	Frames              int        `json:"frames"`
	DurationMs          int64      `json:"duration_ms"`
	MeasuredHz          float64    `json:"measured_hz"`
	ExpectedHz          int        `json:"expected_hz"`
	RateDeviationPct    float64    `json:"rate_deviation_pct"`
	JointsMin           int        `json:"joints_min"`
	JointsMax           int        `json:"joints_max"`
	MissingJointIndices []int      `json:"missing_joint_indices,omitempty"`
	Gaps                []FrameGap `json:"gaps,omitempty"`
	Warnings            []string   `json:"warnings,omitempty"`
}

// AnalyzeJointStream computes cadence/completeness statistics for captured
// frames. mode "half" expects joints 0–13, "full" (default) expects 0–23.
func AnalyzeJointStream(frames []JointFrame, mode string) StreamStats {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "half" || mode == "14" {
		mode = "half"
	} else {
		mode = "full"
	}
	expected := JointCatalog(mode)
	stats := StreamStats{Mode: mode, Frames: len(frames), ExpectedHz: 200, JointsMin: math.MaxInt, JointsMax: 0}
	if len(frames) == 0 {
		stats.JointsMin = 0
		stats.Warnings = append(stats.Warnings, "no frames in capture")
		return stats
	}
	last := frames[len(frames)-1]
	first := frames[0]
	stats.DurationMs = last.TimestampMs - first.TimestampMs
	for _, f := range frames {
		n := len(f.Joints)
		if n < stats.JointsMin {
			stats.JointsMin = n
		}
		if n > stats.JointsMax {
			stats.JointsMax = n
		}
	}
	if stats.JointsMin == math.MaxInt {
		stats.JointsMin = 0
	}
	if len(frames) >= 2 && stats.DurationMs > 0 {
		stats.MeasuredHz = round2(float64(len(frames)-1) * 1000 / float64(stats.DurationMs))
		stats.RateDeviationPct = round2(math.Abs(stats.MeasuredHz-200) / 200 * 100)
		if stats.RateDeviationPct > 10 {
			stats.Warnings = append(stats.Warnings, fmt.Sprintf("measured %.1f Hz deviates >10%% from 200 Hz target", stats.MeasuredHz))
		}
	}
	// Missing indices in the final frame.
	present := map[int]bool{}
	for k := range last.Joints {
		if idx, err := strconv.Atoi(k); err == nil {
			present[idx] = true
		}
	}
	for _, j := range expected {
		if !present[j.Index] {
			stats.MissingJointIndices = append(stats.MissingJointIndices, j.Index)
		}
	}
	sort.Ints(stats.MissingJointIndices)
	if len(stats.MissingJointIndices) > 0 {
		stats.Warnings = append(stats.Warnings, fmt.Sprintf("final frame missing %d expected joints", len(stats.MissingJointIndices)))
	}
	// Gaps at >25 ms (nominal 5 ms at 200 Hz).
	for i := 1; i < len(frames); i++ {
		delta := frames[i].TimestampMs - frames[i-1].TimestampMs
		if delta > 25 {
			stats.Gaps = append(stats.Gaps, FrameGap{AfterSeq: frames[i-1].Seq, DeltaMs: delta})
		}
	}
	if len(stats.Gaps) > 0 {
		stats.Warnings = append(stats.Warnings, fmt.Sprintf("%d cadence gap(s) >25 ms", len(stats.Gaps)))
	}
	return stats
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// ParseJointStreamFile reads JSONL joint frames.
func ParseJointStreamFile(path string) ([]JointFrame, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var frames []JointFrame
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var fr JointFrame
		if err := json.Unmarshal([]byte(line), &fr); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		frames = append(frames, fr)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return frames, nil
}

// HapticRecipe is a validated HyperSense pulse specification ready for the
// OpenXR / Unity / Kotlin haptic bridge in the app layer.
type HapticRecipe struct {
	Hand             string  `json:"hand"`
	Amplitude        float64 `json:"amplitude"`
	DurationMs       int     `json:"duration_ms"`
	FrequencyHz      int     `json:"frequency_hz"`
	OpenXRFrequency  float64 `json:"openxr_frequency_hz"`
	OpenXRDurationNs int64   `json:"openxr_duration_ns"`
	UnityCall        string  `json:"unity_call"`
	KotlinNote       string  `json:"kotlin_note"`
	AntiFatigue      string  `json:"anti_fatigue"`
}

// BuildHapticRecipe validates a HyperSense pulse against the hardware spec
// (50–500 Hz, 0–65535 ms, amplitude 0–1) and renders the cross-stack call.
func BuildHapticRecipe(hand string, amplitude float64, durationMs, frequencyHz int) (*HapticRecipe, error) {
	hand = strings.ToLower(strings.TrimSpace(hand))
	if hand != "left" && hand != "right" {
		return nil, cli.ValidationError("INVALID_HAND", fmt.Sprintf("--hand must be left|right (got %q).", hand))
	}
	if amplitude < 0 || amplitude > 1 {
		return nil, cli.ValidationError("INVALID_HAPTIC_AMPLITUDE", fmt.Sprintf("--amplitude must be within 0..1 (got %.2f).", amplitude))
	}
	if frequencyHz < 50 || frequencyHz > 500 {
		return nil, cli.ValidationError("INVALID_HAPTIC_FREQUENCY", fmt.Sprintf("--frequency-hz must be within 50..500 (got %d).", frequencyHz))
	}
	if durationMs < 0 || durationMs > 65535 {
		return nil, cli.ValidationError("INVALID_HAPTIC_DURATION", fmt.Sprintf("--duration-ms must be within 0..65535 (got %d).", durationMs))
	}
	if durationMs == 0 && amplitude != 0 {
		return nil, cli.ValidationError("HAPTIC_DURATION_ZERO", "duration 0 is the stop pulse and requires --amplitude 0.")
	}
	handType := "RightController"
	path := "/user/hand/right/output/haptic"
	if hand == "left" {
		handType = "LeftController"
		path = "/user/hand/left/output/haptic"
	}
	return &HapticRecipe{
		Hand: hand, Amplitude: amplitude, DurationMs: durationMs, FrequencyHz: frequencyHz,
		OpenXRFrequency:  float64(frequencyHz),
		OpenXRDurationNs: int64(durationMs) * 1_000_000,
		UnityCall:        fmt.Sprintf("PXR_Input.SendHapticImpulse(PXR_Input.VibrateType.%s, %.2ff, %d, %d);", handType, amplitude, durationMs, frequencyHz),
		KotlinNote:       fmt.Sprintf("xrApplyHapticFeedback on action path %s with XrHapticVibration{frequency=%dHz, duration=%dns, amplitude=%.2f}; use rememberSpatialHapticFeedback() in Compose.", path, frequencyHz, int64(durationMs)*1_000_000, amplitude),
		AntiFatigue:      "Emit one short pulse only on discrete state transitions (lock/submit/snap/reject); never buzz on ray hover; respect the system haptics switch and audio focus.",
	}, nil
}

func newTrackerCmd(app *cli.App) *cobra.Command {
	g := cli.NewGroupCommand(
		"tracker",
		"PICO Motion Tracker body/object tracking, 24-joint stream analysis, calibration guidance, magnetic-drift warnings and HyperSense haptic recipes",
		"Offline catalog/parsers/recipes plus read-only device probes; live 200 Hz joint streams and haptic firing run in the app/OpenXR layer (真机待验).",
	)
	g.AddCommand(
		newTrackerStatusCmd(app),
		newTrackerJointsCmd(app),
		newTrackerStreamCmd(app),
		newTrackerCalibrateCmd(app),
		newTrackerHapticCmd(app),
	)
	return g
}

func newTrackerJointsCmd(app *cli.App) *cobra.Command {
	var mode string
	cmd := &cobra.Command{
		Use:   "joints",
		Short: "List the canonical PICO body-tracking joint index table (14 half-body or 24 full-body)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if mode != "" && mode != "full" && mode != "half" && mode != "14" && mode != "24" {
				return cli.ValidationError("INVALID_JOINT_MODE", fmt.Sprintf("--mode must be full|half (got %q).", mode))
			}
			joints := JointCatalog(mode)
			return app.WriteResult(cmd, nil, map[string]any{"mode": modeOrFull(mode), "count": len(joints), "joints": joints},
				func(w io.Writer, color bool) {
					cli.PrintHeader(w, "PICO Body Tracking Joints ("+strconv.Itoa(len(joints))+")", color)
					rows := make([][]string, 0, len(joints))
					for _, j := range joints {
						rows = append(rows, []string{strconv.Itoa(j.Index), j.Role, j.OpenXR, j.Anatomy, j.Mode})
					}
					cli.PrintTable(w, []string{"INDEX", "ROLE", "OPENXR", "ANATOMY", "MODE"}, rows)
				})
		},
	}
	cmd.Flags().StringVar(&mode, "mode", "full", "Joint set: full (24, default) | half (14)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func modeOrFull(mode string) string {
	if mode == "half" || mode == "14" {
		return "half"
	}
	return "full"
}

func newTrackerStatusCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Probe Motion Tracker/controller link, battery and magnetic-drift telemetry (pvrtracking_inject)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)
			statusOut, _ := client.Shell(ctx, `pvrtracking_inject status 2>/dev/null || true`)
			ctrlOut, _ := client.Shell(ctx, `pvrtracking_inject get-controller 2>/dev/null || true`)

			trackers := ParseTrackerDevices(statusOut+"\n"+ctrlOut, "tracker")
			controllers := ParseTrackerDevices(ctrlOut+"\n"+statusOut, "controller")
			warnings := EvaluateMagneticWarnings(trackers)
			res := TrackerStatusResult{
				RawStatus:        strings.TrimSpace(statusOut),
				RawControllers:   strings.TrimSpace(ctrlOut),
				Trackers:         trackers,
				Controllers:      controllers,
				Warnings:         warnings,
				MagneticInterf:   len(warnings) > 0,
				BodyJointCatalog: len(BodyJoints),
				StreamHz:         200,
				Ready:            len(trackers) > 0 || len(controllers) > 0 || strings.Contains(statusOut, "tracking=ok"),
				Source:           "adb pvrtracking_inject",
				Note:             "Structured key=value telemetry is the kit fixture contract; real vendor fields and thresholds are 真机待验.",
			}
			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Motion Tracker & Controller Status", color)
				cli.PrintKV(w, "Devices parsed", fmt.Sprintf("trackers=%d controllers=%d", len(trackers), len(controllers)))
				cli.PrintKV(w, "Magnetic interference", cli.Badge(boolWord(res.MagneticInterf), color))
				for _, tw := range warnings {
					cli.PrintWarning(w, tw.Level+": "+tw.DeviceID+" — "+tw.Reason, color)
					cli.PrintHint(w, tw.Advice, color)
				}
				if res.RawStatus != "" {
					fmt.Fprintln(w, app.Redact(res.RawStatus))
				}
			})
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newTrackerStreamCmd(app *cli.App) *cobra.Command {
	var file, mode string
	cmd := &cobra.Command{
		Use:   "stream --file PATH",
		Short: "Analyze a captured 200 Hz joint JSONL stream for cadence, completeness and gaps",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(file) == "" {
				return cli.ValidationError("STREAM_FILE_REQUIRED", "--file is required (JSONL frames with seq/ts_ms/joints).")
			}
			frames, err := ParseJointStreamFile(file)
			if err != nil {
				return cli.RuntimeError("JOINT_STREAM_READ_FAILED", err.Error(), err)
			}
			stats := AnalyzeJointStream(frames, mode)
			return app.WriteResult(cmd, nil, stats, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Joint Stream Analysis ("+stats.Mode+", target 200 Hz)", color)
				cli.PrintKV(w, "Frames", strconv.Itoa(stats.Frames))
				cli.PrintKV(w, "Duration", fmt.Sprintf("%d ms", stats.DurationMs))
				cli.PrintKV(w, "Measured rate", fmt.Sprintf("%.1f Hz (deviation %.1f%%)", stats.MeasuredHz, stats.RateDeviationPct))
				cli.PrintKV(w, "Joints/frame", fmt.Sprintf("%d..%d", stats.JointsMin, stats.JointsMax))
				if len(stats.MissingJointIndices) > 0 {
					cli.PrintKV(w, "Missing joints", intsToString(stats.MissingJointIndices))
				}
				for _, g := range stats.Gaps {
					cli.PrintWarning(w, fmt.Sprintf("gap after seq %d: %d ms", g.AfterSeq, g.DeltaMs), color)
				}
				for _, warn := range stats.Warnings {
					cli.PrintHint(w, warn, color)
				}
			})
		},
	}
	cmd.Flags().StringVar(&file, "file", "", "Captured joint stream JSONL (required)")
	cmd.Flags().StringVar(&mode, "mode", "full", "Expected joint set: full (24) | half (14)")
	_ = cmd.MarkFlagRequired("file")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newTrackerCalibrateCmd(app *cli.App) *cobra.Command {
	var durationSec int
	cmd := &cobra.Command{
		Use:   "calibrate [--duration-sec 5]",
		Short: "Guide the ~5-second single-glance tracker calibration with a readiness probe",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if durationSec < 1 || durationSec > 60 {
				return cli.ValidationError("INVALID_CALIBRATION_DURATION", fmt.Sprintf("--duration-sec must be within 1..60 (got %d); the documented calibration takes about 5 s.", durationSec))
			}
			ctx := cmd.Context()
			var status *TrackerStatusResult
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err == nil {
				devInfo := adb.ToDeviceInfo(dev, "")
				app.SetLastDevice(devInfo)
				statusOut, _ := client.Shell(ctx, `pvrtracking_inject status 2>/dev/null || true`)
				trackers := ParseTrackerDevices(statusOut, "tracker")
				warnings := EvaluateMagneticWarnings(trackers)
				status = &TrackerStatusResult{Trackers: trackers, Warnings: warnings, MagneticInterf: len(warnings) > 0, RawStatus: strings.TrimSpace(statusOut)}
			}
			steps := []string{
				"Confirm the ankle pair and optional waist tracker are paired over 2.4 GHz and charged (see status probe).",
				"Stand naturally upright inside the Guardian safety boundary.",
				"Look down at the ankle/waist trackers so the HMD 6DoF cameras see each tracker's active IR LEDs (12 per tracker).",
				"Start calibration in the PICO Motion Tracker app, or call PXR_MotionTracking.StartMotionTrackerCalibApp() from the harness; it takes about 5 seconds.",
				"Pass the user height / BodyTrackingBoneLength into StartBodyTracking so virtual feet do not float or clip the floor.",
				"After calibration, run `spacepro xr tracker stream --file <capture.jsonl>` and `xr tracker status` to confirm 24 joints at ~200 Hz and no magnetic warning.",
			}
			payload := map[string]any{
				"duration_sec": durationSec,
				"steps":        steps,
				"readiness":    status,
				"note":         "The CLI guides and checks readiness; the actual calibration UI/API runs on the headset and is a real-device acceptance step (真机待验, U3).",
			}
			return app.WriteResult(cmd, nil, payload, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Motion Tracker 5-Second Calibration", color)
				cli.PrintKV(w, "Expected duration", fmt.Sprintf("%d s", durationSec))
				for i, s := range steps {
					fmt.Fprintf(w, "  %d. %s\n", i+1, s)
				}
				if status != nil {
					cli.PrintKV(w, "Trackers detected", strconv.Itoa(len(status.Trackers)))
					if status.MagneticInterf {
						cli.PrintWarning(w, "Magnetic interference warning present before calibration.", color)
					}
				}
			})
		},
	}
	cmd.Flags().IntVar(&durationSec, "duration-sec", 5, "Calibration duration in seconds (documented ~5)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newTrackerHapticCmd(app *cli.App) *cobra.Command {
	var hand string
	var amplitude float64
	var durationMs, frequencyHz int
	cmd := &cobra.Command{
		Use:   "haptic --hand left|right --amplitude 0..1 --duration-ms N --frequency-hz 50..500",
		Short: "Validate and render a HyperSense LRA pulse recipe (OpenXR/Unity/Kotlin) for a discrete state transition",
		RunE: func(cmd *cobra.Command, _ []string) error {
			recipe, err := BuildHapticRecipe(hand, amplitude, durationMs, frequencyHz)
			if err != nil {
				return err
			}
			return app.WriteResult(cmd, nil, recipe, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "HyperSense Haptic Recipe", color)
				cli.PrintKV(w, "Hand", recipe.Hand)
				cli.PrintKV(w, "Pulse", fmt.Sprintf("amplitude=%.2f duration=%dms frequency=%dHz", recipe.Amplitude, recipe.DurationMs, recipe.FrequencyHz))
				cli.PrintKV(w, "Unity", recipe.UnityCall)
				fmt.Fprintln(w, recipe.KotlinNote)
				cli.PrintHint(w, recipe.AntiFatigue, color)
			})
		},
	}
	cmd.Flags().StringVar(&hand, "hand", "", "Controller hand: left | right (required)")
	cmd.Flags().Float64Var(&amplitude, "amplitude", 0.45, "Amplitude 0..1")
	cmd.Flags().IntVar(&durationMs, "duration-ms", 18, "Duration in ms (0 = stop pulse with amplitude 0)")
	cmd.Flags().IntVar(&frequencyHz, "frequency-hz", 170, "LRA frequency 50..500 Hz (170 = crisp confirm)")
	_ = cmd.MarkFlagRequired("hand")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func intsToString(xs []int) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ",")
}
