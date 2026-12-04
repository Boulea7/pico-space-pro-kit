package xr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// SceneInspectResult is returned by `spacepro xr scene-inspect`.
type SceneInspectResult struct {
	DryRun  bool     `json:"dry_run,omitempty"`
	Action  string   `json:"action"`
	Command []string `json:"command"`
	Data    any      `json:"data,omitempty"`
	Stdout  string   `json:"stdout,omitempty"`
}

func newSceneInspectCmd(app *cli.App) *cobra.Command {
	var (
		action  string
		pkg     string
		pid     int
		entity  int
		limit   int
		refresh bool
		outPath string
		format  string
	)

	cmd := &cobra.Command{
		Use:   "scene-inspect",
		Short: "Inspect live PICO OS 6 Spatial Entity-Component scenes via `pico-cli scene-inspector`",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			action = strings.ToLower(strings.TrimSpace(action))
			switch action {
			case "hierarchy", "status", "events", "start", "stop", "export":
			default:
				return cli.ValidationError("INVALID_SCENE_ACTION", fmt.Sprintf("Unsupported --action %q (expected hierarchy|status|events|start|stop|export).", action))
			}

			args := []string{"scene-inspector"}
			switch action {
			case "hierarchy":
				args = append(args, "hierarchy", "--format", format)
				if refresh {
					args = append(args, "--refresh")
				}
			case "status":
				args = append(args, "status")
			case "events":
				args = append(args, "events", "read", "--limit", strconv.Itoa(limit))
				if entity > 0 {
					args = append(args, "--entity", strconv.Itoa(entity))
				}
			case "start":
				args = append(args, "start")
				if serial := app.DeviceSerial(); serial != "" {
					args = append(args, "--device", serial)
				}
				if strings.TrimSpace(pkg) != "" {
					args = append(args, "--package", strings.TrimSpace(pkg))
				}
				if pid > 0 {
					args = append(args, "--pid", strconv.Itoa(pid))
				}
			case "stop":
				args = append(args, "stop")
			case "export":
				args = append(args, "export")
				if entity > 0 {
					args = append(args, "--entity", strconv.Itoa(entity))
				}
				if strings.TrimSpace(outPath) != "" {
					args = append(args, "--out", strings.TrimSpace(outPath))
				}
			}

			res := SceneInspectResult{
				DryRun:  app.Options.DryRun,
				Action:  action,
				Command: append([]string{"pico-cli"}, args...),
			}

			if !app.Options.DryRun {
				if _, err := app.Runner.LookPath("pico-cli"); err != nil {
					return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
						WithRemediation("Install via `npm install -g @picoxr/pico-cli`.")
				}
				out, err := app.Runner.Run(ctx, "pico-cli", args...)
				if err != nil {
					return cli.RuntimeError("SCENE_INSPECT_FAILED", fmt.Sprintf("pico-cli scene-inspector failed: %s", strings.TrimSpace(out.Stderr)), err)
				}
				res.Stdout = strings.TrimSpace(out.Stdout)
				var parsed any
				if json.Unmarshal([]byte(res.Stdout), &parsed) == nil {
					res.Data = parsed
				}
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Scene Inspector ("+res.Action+")", color)
				cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
				if res.Stdout != "" {
					fmt.Fprintln(w, app.Redact(res.Stdout))
				}
			})
		},
	}

	cmd.Flags().StringVar(&action, "action", "hierarchy", "Scene Inspector action: hierarchy | status | events | start | stop | export")
	cmd.Flags().StringVar(&pkg, "package", "", "Target debuggable Spatial package name (for --action start)")
	cmd.Flags().IntVar(&pid, "pid", 0, "Optional process PID (for --action start)")
	cmd.Flags().IntVar(&entity, "entity", 0, "Optional entity ID (for events/export)")
	cmd.Flags().IntVar(&limit, "limit", 20, "Event read limit (for --action events)")
	cmd.Flags().BoolVar(&refresh, "refresh", true, "Refresh live EC snapshot (for --action hierarchy)")
	cmd.Flags().StringVar(&outPath, "out", "", "USDZ output path (for --action export)")
	cmd.Flags().StringVar(&format, "format", "json", "Output format passed to pico-cli (json | plain)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// A11yAuditResult is returned by `spacepro xr a11y-audit`.
type A11yAuditResult struct {
	DryRun  bool     `json:"dry_run,omitempty"`
	Mode    string   `json:"mode"`
	Command []string `json:"command"`
	Data    any      `json:"data,omitempty"`
	Stdout  string   `json:"stdout,omitempty"`
}

func newA11yAuditCmd(app *cli.App) *cobra.Command {
	var (
		mode     string
		project  string
		pkg      string
		contract string
		format   string
	)
	cmd := &cobra.Command{
		Use:   "a11y-audit",
		Short: "Run Contract-driven Spatial Accessibility audits via `pico-cli accessibility` (runtime-audit|project-audit|inventory)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			mode = strings.ToLower(strings.TrimSpace(mode))
			switch mode {
			case "runtime-audit", "project-audit", "inventory":
			default:
				return cli.ValidationError("INVALID_A11Y_MODE", fmt.Sprintf("Unsupported --mode %q (expected runtime-audit|project-audit|inventory).", mode))
			}

			args := []string{"accessibility", mode}
			if serial := app.DeviceSerial(); serial != "" && mode == "runtime-audit" {
				args = append(args, "--device", serial)
			}
			if strings.TrimSpace(project) != "" {
				args = append(args, "--project", strings.TrimSpace(project))
			}
			if strings.TrimSpace(pkg) != "" {
				args = append(args, "--package", strings.TrimSpace(pkg))
			}
			if strings.TrimSpace(contract) != "" {
				args = append(args, "--contract", strings.TrimSpace(contract))
			}
			if strings.TrimSpace(format) != "" {
				args = append(args, "--format", strings.TrimSpace(format))
			}

			res := A11yAuditResult{
				DryRun:  app.Options.DryRun,
				Mode:    mode,
				Command: append([]string{"pico-cli"}, args...),
			}

			if !app.Options.DryRun {
				if _, err := app.Runner.LookPath("pico-cli"); err != nil {
					return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
						WithRemediation("Install via `npm install -g @picoxr/pico-cli`.")
				}
				out, err := app.Runner.Run(ctx, "pico-cli", args...)
				if err != nil {
					return cli.RuntimeError("A11Y_AUDIT_FAILED", fmt.Sprintf("pico-cli accessibility %s failed: %s", mode, strings.TrimSpace(out.Stderr)), err)
				}
				res.Stdout = strings.TrimSpace(out.Stdout)
				var parsed any
				if json.Unmarshal([]byte(res.Stdout), &parsed) == nil {
					res.Data = parsed
				}
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Spatial Accessibility Audit ("+res.Mode+")", color)
				cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
				if res.Stdout != "" {
					fmt.Fprintln(w, app.Redact(res.Stdout))
				}
			})
		},
	}

	cmd.Flags().StringVar(&mode, "mode", "runtime-audit", "Audit mode: runtime-audit | project-audit | inventory")
	cmd.Flags().StringVar(&project, "project", "", "Project directory (for project-audit/inventory)")
	cmd.Flags().StringVar(&pkg, "package", "", "Target package name (for runtime-audit)")
	cmd.Flags().StringVar(&contract, "contract", "", "Path to versioned A11Y Contract file")
	cmd.Flags().StringVar(&format, "format", "json", "Format passed to pico-cli (json | plain)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// CaptureShotResult is returned by `spacepro xr capture-shot`.
type CaptureShotResult struct {
	DryRun      bool     `json:"dry_run,omitempty"`
	Backend     string   `json:"backend"` // pico-cli | adb-screencap
	OutPath     string   `json:"out_path"`
	Size        string   `json:"size"`
	Spatial     bool     `json:"spatial"`
	Bytes       int64    `json:"bytes,omitempty"`
	Command     []string `json:"command"`
	Stdout      string   `json:"stdout,omitempty"`
	FallbackMsg string   `json:"fallback_note,omitempty"`
}

func newCaptureShotCmd(app *cli.App) *cobra.Command {
	var (
		outPath     string
		size        string
		spatial     bool
		layerID     string
		pkg         string
		launch      bool
		replace     bool
		fallbackADB bool
	)

	cmd := &cobra.Command{
		Use:   "capture-shot",
		Short: "Capture a real spatial FOV PNG screenshot via `pico-cli capture screenshot --spatial` (with optional ADB fallback)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if strings.TrimSpace(outPath) == "" {
				outPath = "./spacepro-spatial-shot.png"
			}
			serial := app.DeviceSerial()
			var devInfo *cli.DeviceInfo
			if serial == "" && !app.Options.DryRun {
				if _, dev, err := adb.NewClient(app.Runner, "").ResolveClient(ctx); err == nil {
					serial = dev.Serial
					devInfo = adb.ToDeviceInfo(dev, "")
					app.SetLastDevice(devInfo)
				}
			}

			args := []string{"capture", "screenshot", "--out", outPath}
			if serial != "" {
				args = append(args, "--device", serial)
			}
			if spatial {
				args = append(args, "--spatial")
				if strings.TrimSpace(size) != "" {
					args = append(args, "--size", strings.TrimSpace(size))
				}
				if strings.TrimSpace(layerID) != "" {
					args = append(args, "--layer-id", strings.TrimSpace(layerID))
				}
			}
			if replace {
				args = append(args, "--replace")
			}
			if strings.TrimSpace(pkg) != "" {
				args = append(args, "--package", strings.TrimSpace(pkg))
			}
			if launch {
				args = append(args, "--launch")
			}

			res := CaptureShotResult{
				DryRun:  app.Options.DryRun,
				Backend: "pico-cli",
				OutPath: outPath,
				Size:    size,
				Spatial: spatial,
				Command: append([]string{"pico-cli"}, args...),
			}

			if !app.Options.DryRun {
				_, picoErr := app.Runner.LookPath("pico-cli")
				if picoErr == nil {
					out, rerr := app.Runner.Run(ctx, "pico-cli", args...)
					if rerr == nil {
						res.Stdout = strings.TrimSpace(out.Stdout)
						if st, serr := os.Stat(outPath); serr == nil {
							res.Bytes = st.Size()
						}
						return renderCaptureShot(cmd, app, devInfo, res)
					}
					if !fallbackADB {
						return cli.RuntimeError("CAPTURE_SHOT_FAILED", fmt.Sprintf("pico-cli capture screenshot failed: %s", strings.TrimSpace(out.Stderr)), rerr)
					}
					res.FallbackMsg = "pico-cli capture failed; fell back to adb exec-out screencap -p"
				} else if !fallbackADB {
					return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
						WithRemediation("Install via `npm install -g @picoxr/pico-cli` or pass `--fallback-adb`.")
				} else {
					res.FallbackMsg = "pico-cli not in PATH; fell back to adb exec-out screencap -p"
				}

				client, dev, err := adb.NewClient(app.Runner, serial).ResolveClient(ctx)
				if err != nil {
					return err
				}
				devInfo = adb.ToDeviceInfo(dev, "")
				app.SetLastDevice(devInfo)
				adbArgs := client.Args("exec-out", "screencap", "-p")
				res.Backend = "adb-screencap"
				res.Command = append([]string{"adb"}, adbArgs...)
				out, err := client.Run(ctx, "exec-out", "screencap", "-p")
				if err != nil {
					return cli.RuntimeError("ADB_SCREENCAP_FAILED", fmt.Sprintf("adb screencap failed: %s", strings.TrimSpace(out.Stderr)), err)
				}
				if err := os.WriteFile(outPath, []byte(out.Stdout), 0o644); err != nil {
					return cli.RuntimeError("WRITE_SHOT_FAILED", fmt.Sprintf("Failed writing screenshot to %s: %v", outPath, err), err)
				}
				res.Bytes = int64(len(out.Stdout))
			}

			return renderCaptureShot(cmd, app, devInfo, res)
		},
	}

	cmd.Flags().StringVar(&outPath, "out", "./spacepro-spatial-shot.png", "Destination PNG screenshot path")
	cmd.Flags().StringVar(&size, "size", "1920x1080", "Spatial screencap resolution WxH")
	cmd.Flags().BoolVar(&spatial, "spatial", true, "Use device spatial FOV screencap (--spatial)")
	cmd.Flags().StringVar(&layerID, "layer-id", "", "Optional ROM surface containerId (omit for full FOV)")
	cmd.Flags().StringVar(&pkg, "package", "", "Optional subject package name")
	cmd.Flags().BoolVar(&launch, "launch", false, "Launch --package before capturing")
	cmd.Flags().BoolVar(&replace, "replace", true, "Replace existing screenshot file")
	cmd.Flags().BoolVar(&fallbackADB, "fallback-adb", true, "Fall back to `adb exec-out screencap -p` if pico-cli fails")
	// T38: capture-shot can launch a package (--launch) and writes host files;
	// classify the whole leaf as mutating so MCP --readonly blocks it. The
	// read-only first-class capture path is `spacepro xr screenshot`.
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func renderCaptureShot(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res CaptureShotResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "PICO Space Pro Spatial Screenshot", color)
		cli.PrintKV(w, "Backend", res.Backend)
		cli.PrintKV(w, "Output", res.OutPath)
		if res.Bytes > 0 {
			cli.PrintKV(w, "Size", fmt.Sprintf("%d bytes", res.Bytes))
		}
		cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
		if res.FallbackMsg != "" {
			cli.PrintHint(w, res.FallbackMsg, color)
		}
	})
}

// CaptureVideoResult is returned by `spacepro xr capture-video`.
type CaptureVideoResult struct {
	DryRun         bool     `json:"dry_run,omitempty"`
	FLVURL         string   `json:"flv_url"`
	OutPath        string   `json:"out_path"`
	PreviewGIFPath string   `json:"preview_gif_path,omitempty"`
	DurationSec    int      `json:"duration_sec"`
	CRF            int      `json:"crf"`
	WakeOK         bool     `json:"wake_ok"`
	Bytes          int64    `json:"bytes,omitempty"`
	Command        []string `json:"command"`
	PreviewCommand []string `json:"preview_command,omitempty"`
}

func newCaptureVideoCmd(app *cli.App) *cobra.Command {
	var (
		outPath    string
		duration   int
		flvURL     string
		wake       bool
		crf        int
		fps        int
		scale      string
		previewGIF string
	)

	cmd := &cobra.Command{
		Use:   "capture-video",
		Short: "Record real on-headset 4K VR demo clips directly from Space Pro HTTP-FLV (:13342) via ffmpeg",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if duration < 1 || duration > 300 {
				return cli.ValidationError("INVALID_DURATION", fmt.Sprintf("--duration must be between 1 and 300 seconds (got %d).", duration))
			}
			if crf < 0 || crf > 51 {
				return cli.ValidationError("INVALID_CRF", fmt.Sprintf("--crf must be between 0 and 51 (got %d).", crf))
			}

			ffArgs := []string{"-y", "-i", flvURL, "-t", strconv.Itoa(duration)}
			var vf []string
			if strings.TrimSpace(scale) != "" {
				vf = append(vf, "scale="+strings.TrimSpace(scale))
			}
			if fps > 0 {
				vf = append(vf, "fps="+strconv.Itoa(fps))
			}
			if len(vf) > 0 {
				ffArgs = append(ffArgs, "-vf", strings.Join(vf, ","))
			}
			ffArgs = append(ffArgs, "-c:v", "libx264", "-crf", strconv.Itoa(crf), "-pix_fmt", "yuv420p", "-movflags", "+faststart", outPath)

			res := CaptureVideoResult{
				DryRun:         app.Options.DryRun,
				FLVURL:         flvURL,
				OutPath:        outPath,
				PreviewGIFPath: previewGIF,
				DurationSec:    duration,
				CRF:            crf,
				Command:        append([]string{"ffmpeg"}, ffArgs...),
			}

			var previewArgs []string
			if strings.TrimSpace(previewGIF) != "" {
				previewArgs = []string{"-y", "-i", outPath, "-vf", "fps=12,scale=960:-1:flags=lanczos", previewGIF}
				res.PreviewCommand = append([]string{"ffmpeg"}, previewArgs...)
			}

			if !app.Options.DryRun {
				if _, err := app.Runner.LookPath("ffmpeg"); err != nil {
					return cli.OfflineError("FFMPEG_NOT_FOUND", "ffmpeg binary was not found in PATH.").
						WithRemediation("Install ffmpeg (`brew install ffmpeg`) and re-run.")
				}

				if wake {
					if idx := strings.Index(flvURL, "/test.flv"); idx > 0 {
						wakeURL := flvURL[:idx] + "/api/cast_initiative"
						payload, _ := json.Marshal(map[string]any{
							"userAgent": "mozilla/5.0", "browser": "Chrome", "browserVersion": "158.0.0.0",
							"osName": "mac", "osVersion": "10.15.7", "deviceName": "", "platform": "Macintosh",
							"clientHeight": 1080, "clientWidth": 1920, "isOnLine": true, "language": "zh-CN", "timeInterval": 16,
						})
						client := &http.Client{Timeout: 5 * time.Second}
						if req, rerr := http.NewRequestWithContext(ctx, http.MethodPost, wakeURL, bytes.NewReader(payload)); rerr == nil {
							req.Header.Set("Content-Type", "application/json")
							if resp, derr := client.Do(req); derr == nil {
								_ = resp.Body.Close()
								res.WakeOK = resp.StatusCode >= 200 && resp.StatusCode < 300
							}
						}
					}
				}

				out, err := app.Runner.Run(ctx, "ffmpeg", ffArgs...)
				if err != nil {
					return cli.RuntimeError("FFMPEG_CAPTURE_FAILED", fmt.Sprintf("ffmpeg VR video recording failed: %s", strings.TrimSpace(out.Stderr)), err)
				}
				if st, serr := os.Stat(outPath); serr == nil {
					res.Bytes = st.Size()
				}
				if len(previewArgs) > 0 {
					if pOut, perr := app.Runner.Run(ctx, "ffmpeg", previewArgs...); perr != nil {
						return cli.RuntimeError("FFMPEG_PREVIEW_FAILED", fmt.Sprintf("Preview GIF/WebP generation failed: %s", strings.TrimSpace(pOut.Stderr)), perr)
					}
				}
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				title := "PICO Space Pro 4K VR Demo Recording"
				if res.DryRun {
					title += " (Dry Run)"
				}
				cli.PrintHeader(w, title, color)
				cli.PrintKV(w, "FLV Stream", app.Redact(res.FLVURL))
				cli.PrintKV(w, "Duration / CRF", fmt.Sprintf("%ds (crf=%d)", res.DurationSec, res.CRF))
				cli.PrintKV(w, "Output MP4", res.OutPath)
				if res.PreviewGIFPath != "" {
					cli.PrintKV(w, "Preview", res.PreviewGIFPath)
				}
				cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
			})
		},
	}

	cmd.Flags().StringVar(&outPath, "out", "./spacepro-vr-demo.mp4", "Output MP4 file path")
	cmd.Flags().IntVar(&duration, "duration", 12, "Recording duration in seconds (1..300)")
	cmd.Flags().StringVar(&flvURL, "flv-url", "http://127.0.0.1:13342/test.flv?abr_pts=-800", "PICO Space Pro HTTP-FLV stream URL")
	cmd.Flags().BoolVar(&wake, "wake", true, "Send POST /api/cast_initiative before starting ffmpeg")
	cmd.Flags().IntVar(&crf, "crf", 22, "libx264 Constant Rate Factor (0..51, lower is higher quality)")
	cmd.Flags().IntVar(&fps, "fps", 0, "Optional output frame rate cap")
	cmd.Flags().StringVar(&scale, "scale", "", "Optional ffmpeg scale filter (e.g. 1920:-2)")
	cmd.Flags().StringVar(&previewGIF, "preview-gif", "", "Optional compressed preview GIF/WebP path generated from recorded MP4")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

// InputProbeResult summarizes 6DoF Space Controller + 3-point waist/ankle motion tracker hardware readiness.
type InputProbeResult struct {
	TrackingStatus      string          `json:"tracking_status,omitempty"`
	ControllerSnapshot  string          `json:"controller_snapshot,omitempty"`
	CoproTransferSize   string          `json:"copro_transfer_size,omitempty"`
	OpenXRExtensions    map[string]bool `json:"openxr_extensions"`
	ReadyForControllers bool            `json:"ready_for_controllers"`
	ReadyForTrackers    bool            `json:"ready_for_trackers"`
}

func newInputProbeCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "input-probe",
		Short: "Read-only Day-1 probe for 6DoF Space Controllers and waist/ankle motion trackers (`pvrtracking_inject` + `gtestSwan` + OpenXR body/controller extensions)",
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
			coproOut, _ := client.Shell(ctx, `gtestSwan --gtest_filter=CoproTransferService.PrintSize 2>/dev/null || true`)
			extOut, _ := client.Shell(ctx, `strings /system_ext/lib64/libpxrruntime.so /vendor/lib64/libpxrruntime.so 2>/dev/null | grep -oE 'XR_(BD_ultra_controller_interaction|BD_body_tracking|PICO_body_tracking2|EXT_hand_tracking)' | sort -u || true`)

			exts := map[string]bool{
				"XR_BD_ultra_controller_interaction": false,
				"XR_BD_body_tracking":                false,
				"XR_PICO_body_tracking2":             false,
				"XR_EXT_hand_tracking":               false,
			}
			for _, line := range strings.Split(extOut, "\n") {
				t := strings.TrimSpace(line)
				if _, ok := exts[t]; ok {
					exts[t] = true
				}
			}

			res := InputProbeResult{
				TrackingStatus:      strings.TrimSpace(statusOut),
				ControllerSnapshot:  strings.TrimSpace(ctrlOut),
				CoproTransferSize:   strings.TrimSpace(coproOut),
				OpenXRExtensions:    exts,
				ReadyForControllers: exts["XR_BD_ultra_controller_interaction"] || resHasContent(ctrlOut),
				ReadyForTrackers:    exts["XR_BD_body_tracking"] || exts["XR_PICO_body_tracking2"],
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Space Pro 6DoF Controller & Motion Tracker Probe", color)
				cli.PrintKV(w, "Controllers Ready", fmt.Sprintf("%t", res.ReadyForControllers))
				cli.PrintKV(w, "Body Trackers Ready", fmt.Sprintf("%t", res.ReadyForTrackers))
				for k, v := range res.OpenXRExtensions {
					cli.PrintKV(w, k, fmt.Sprintf("%t", v))
				}
				if res.TrackingStatus != "" {
					cli.PrintKV(w, "Tracking Status", res.TrackingStatus)
				}
			})
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func resHasContent(s string) bool {
	return strings.TrimSpace(s) != ""
}

// SoakSample records one point-in-time health check during `spacepro xr soak-test`.
type SoakSample struct {
	SampleIndex    int      `json:"sample_index"`
	Timestamp      string   `json:"timestamp"`
	PID            string   `json:"pid"`
	Alive          bool     `json:"alive"`
	TotalPSSKB     int64    `json:"total_pss_kb"`
	FatalHits      int      `json:"fatal_hits"`
	ANRHits        int      `json:"anr_hits"`
	BatteryC       *float64 `json:"battery_c,omitempty"`
	EventsChecked  *bool    `json:"events_checked,omitempty"`
	FramesRendered int64    `json:"frames_rendered,omitempty"`
	JankyFrames    int64    `json:"janky_frames,omitempty"`
	FPS            float64  `json:"fps,omitempty"`
}

// SoakTestResult summarizes the contest 30-min crash-free soak test.
type SoakTestResult struct {
	DryRun         bool         `json:"dry_run,omitempty"`
	Package        string       `json:"package"`
	DurationSec    int          `json:"duration_sec"`
	IntervalSec    int          `json:"interval_sec"`
	Passed         bool         `json:"passed"`
	PIDStable      bool         `json:"pid_stable"`
	CrashDetected  bool         `json:"crash_detected"`
	ANRDetected    bool         `json:"anr_detected"`
	StartPSSKB     int64        `json:"start_pss_kb"`
	EndPSSKB       int64        `json:"end_pss_kb"`
	PSSGrowthPct   float64      `json:"pss_growth_pct"`
	AvgFPS         float64      `json:"avg_fps,omitempty"`
	MinFPS         float64      `json:"min_fps,omitempty"`
	ReportPath     string       `json:"report_path,omitempty"`
	Samples        []SoakSample `json:"samples"`
	FailureReasons []string     `json:"failure_reasons,omitempty"`
	Warnings       []string     `json:"warnings,omitempty"`
}

var batteryTemperature = regexp.MustCompile(`(?m)^\s*temperature:\s*(-?\d+)\s*$`)

func parseBatteryC(raw string) *float64 {
	m := batteryTemperature.FindStringSubmatch(raw)
	if m == nil {
		return nil
	}
	n, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return nil
	}
	n /= 10
	return &n
}

func newSoakTestCmd(app *cli.App) *cobra.Command {
	var (
		pkg             string
		durationSec     int
		intervalSec     int
		maxSamples      int
		reportPath      string
		minFPS          float64
		maxPSSGrowthPct float64
	)
	cmd := &cobra.Command{
		Use:   "soak-test",
		Short: "Contest crash-free soak test polling PID survival, dumpsys meminfo PSS trend, gfxinfo FPS, and logcat FATAL/ANR over wireless/USB ADB; writes a versioned JSON acceptance report",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			pkg = strings.TrimSpace(pkg)
			if pkg == "" {
				return cli.ValidationError("MISSING_PACKAGE", "Pass --package <android.package.name>.")
			}
			if !validAndroidPackage(pkg) {
				return cli.ValidationError("INVALID_PACKAGE", fmt.Sprintf("Invalid --package %q (expected a dotted Android package name).", pkg))
			}
			if durationSec < 1 {
				return cli.ValidationError("INVALID_DURATION", "--duration must be >= 1 second.")
			}
			if intervalSec < 1 {
				return cli.ValidationError("INVALID_INTERVAL", "--interval must be >= 1 second.")
			}
			if minFPS < 0 {
				return cli.ValidationError("INVALID_MIN_FPS", "--min-fps must be >= 0.")
			}
			if maxPSSGrowthPct < 0 {
				return cli.ValidationError("INVALID_PSS_GATE", "--max-pss-growth-pct must be >= 0.")
			}
			criteria := SoakCriteria{MaxPSSGrowthPct: maxPSSGrowthPct, MinFPS: minFPS}

			totalSamples := maxSamples
			if totalSamples <= 0 {
				totalSamples = 2 + (durationSec-1)/intervalSec
			}

			res := SoakTestResult{
				DryRun:      app.Options.DryRun,
				Package:     pkg,
				DurationSec: durationSec,
				IntervalSec: intervalSec,
				Passed:      true,
				PIDStable:   true,
				Samples:     []SoakSample{},
			}

			if app.Options.DryRun {
				if reportPath != "" {
					report := buildSoakReport(res, criteria, nil, "planned")
					if err := writeSoakReport(reportPath, report, app.Options.NoRedact); err != nil {
						return cli.RuntimeError("SOAK_REPORT_WRITE_FAILED", err.Error(), err)
					}
					res.ReportPath = reportPath
				}
				return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "Contest Soak Test Plan (Dry Run)", color)
					cli.PrintKV(w, "Package", res.Package)
					cli.PrintKV(w, "Duration / Interval", fmt.Sprintf("%ds every %ds (%d samples)", res.DurationSec, res.IntervalSec, totalSamples))
					if reportPath != "" {
						cli.PrintKV(w, "Report", reportPath+" (planned template)")
					}
				})
			}

			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			logStart, _ := client.LogTime(ctx)
			var initialPID string
			for i := 1; i <= totalSamples; i++ {
				pidOut, _ := client.Shell(ctx, fmt.Sprintf("pidof %s 2>/dev/null || true", pkg))
				pid := strings.Fields(strings.TrimSpace(pidOut))
				curPID := ""
				if len(pid) > 0 {
					curPID = pid[0]
				}
				memOut, _ := client.Shell(ctx, fmt.Sprintf("dumpsys meminfo %s 2>/dev/null | grep -E 'TOTAL\\s+(PSS:|[0-9]+)' | head -n 2 || true", pkg))
				gfxOut, _ := client.Shell(ctx, fmt.Sprintf("dumpsys gfxinfo %s 2>/dev/null | grep -E 'Total frames rendered|Janky frames' | head -n 4 || true", pkg))
				logEnd, clockErr := client.LogTime(ctx)
				fatalCnt, anrCnt, logErr := client.AppEvents(ctx, pkg, logStart, logEnd)
				logStart = logEnd
				checked := clockErr == nil && logErr == nil
				if !checked {
					res.Passed = false
					res.FailureReasons = append(res.FailureReasons, fmt.Sprintf("sample %d: crash/ANR log interval unavailable", i))
				}
				battery, _ := client.Shell(ctx, "dumpsys battery")
				totalFrames, jankyFrames := parseGfxInfoCounters(gfxOut)
				sample := SoakSample{
					SampleIndex:    i,
					Timestamp:      time.Now().UTC().Format(time.RFC3339Nano),
					PID:            curPID,
					Alive:          curPID != "",
					TotalPSSKB:     adb.TotalPSSKB(memOut),
					FatalHits:      fatalCnt,
					ANRHits:        anrCnt,
					EventsChecked:  &checked,
					BatteryC:       parseBatteryC(battery),
					FramesRendered: totalFrames,
					JankyFrames:    jankyFrames,
				}
				res.Samples = append(res.Samples, sample)

				if !sample.Alive {
					res.Passed = false
					res.PIDStable = false
					res.FailureReasons = append(res.FailureReasons, fmt.Sprintf("sample %d: package %s not running (pidof empty)", i, pkg))
				} else if initialPID == "" {
					initialPID = curPID
				} else if curPID != initialPID {
					res.Passed = false
					res.PIDStable = false
					res.FailureReasons = append(res.FailureReasons, fmt.Sprintf("sample %d: PID restarted (%s -> %s)", i, initialPID, curPID))
				}
				if fatalCnt > 0 {
					res.CrashDetected = true
					res.Passed = false
				}
				if anrCnt > 0 {
					res.ANRDetected = true
					res.Passed = false
				}

				delay := intervalSec
				if maxSamples <= 0 && i == totalSamples-1 && durationSec%intervalSec != 0 {
					delay = durationSec % intervalSec
				}
				if i < totalSamples && !waitSoakInterval(ctx, time.Duration(delay)*time.Second) {
					res.Passed = false
					res.FailureReasons = append(res.FailureReasons, "sampling interrupted")
					break
				}
			}

			finalizeSoakResult(&res, criteria)

			verdict := "pass"
			if !res.Passed {
				verdict = "fail"
			}
			if reportPath != "" {
				report := buildSoakReport(res, criteria, devInfo, verdict)
				if err := writeSoakReport(reportPath, report, app.Options.NoRedact); err != nil {
					return cli.RuntimeError("SOAK_REPORT_WRITE_FAILED", err.Error(), err)
				}
				res.ReportPath = reportPath
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Space Pro Soak Test", color)
				status := "PASS"
				if !res.Passed {
					status = "FAIL"
				}
				cli.PrintKV(w, "Result", cli.Badge(status, color))
				cli.PrintKV(w, "Package", res.Package)
				cli.PrintKV(w, "Samples / PID Stable", fmt.Sprintf("%d (stable=%t)", len(res.Samples), res.PIDStable))
				cli.PrintKV(w, "PSS Trend", fmt.Sprintf("%d KB -> %d KB (%.1f%%)", res.StartPSSKB, res.EndPSSKB, res.PSSGrowthPct))
				if res.AvgFPS > 0 || res.MinFPS > 0 {
					cli.PrintKV(w, "FPS", fmt.Sprintf("avg %.1f / min %.1f", res.AvgFPS, res.MinFPS))
				}
				if res.ReportPath != "" {
					cli.PrintKV(w, "Acceptance Report", res.ReportPath+" ("+SoakReportSchemaVersion+")")
				}
				for _, reason := range res.FailureReasons {
					cli.PrintWarning(w, reason, color)
				}
				for _, warn := range res.Warnings {
					cli.PrintHint(w, warn, color)
				}
			})
		},
	}

	cmd.Flags().StringVar(&pkg, "package", "", "Target Android package name (required)")
	cmd.Flags().IntVar(&durationSec, "duration", 1800, "Total soak test duration in seconds (default 1800s = 30 min contest gate)")
	cmd.Flags().IntVar(&intervalSec, "interval", 30, "Polling interval in seconds")
	cmd.Flags().IntVar(&maxSamples, "max-samples", 0, "Optional explicit sample count cap (overrides duration/interval)")
	cmd.Flags().StringVar(&reportPath, "report", "", "Write a versioned JSON acceptance report to this path (consumed by the acceptance runbook)")
	cmd.Flags().Float64Var(&minFPS, "min-fps", 0, "Optional average FPS gate from gfxinfo counters (0 = disabled)")
	cmd.Flags().Float64Var(&maxPSSGrowthPct, "max-pss-growth-pct", 0, "Optional PSS growth gate percent across the run (0 = disabled)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// PicoCLIWrapperResult is returned by `xr interact`, `xr spatialml`, `xr scaffold`, and `xr emulator`.
type PicoCLIWrapperResult struct {
	DryRun  bool     `json:"dry_run,omitempty"`
	Command []string `json:"command"`
	Data    any      `json:"data,omitempty"`
	Stdout  string   `json:"stdout,omitempty"`
}

func runPicoCLIWrapper(ctx context.Context, cmd *cobra.Command, app *cli.App, title string, args []string) error {
	res := PicoCLIWrapperResult{
		DryRun:  app.Options.DryRun,
		Command: append([]string{"pico-cli"}, args...),
	}
	if !app.Options.DryRun {
		if _, err := app.Runner.LookPath("pico-cli"); err != nil {
			return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
				WithRemediation("Install via `npm install -g @picoxr/pico-cli`.")
		}
		out, err := app.Runner.Run(ctx, "pico-cli", args...)
		if err != nil {
			return cli.RuntimeError("PICO_CLI_FAILED", fmt.Sprintf("pico-cli %s failed: %s", args[0], strings.TrimSpace(out.Stderr)), err)
		}
		res.Stdout = strings.TrimSpace(out.Stdout)
		var parsed any
		if json.Unmarshal([]byte(res.Stdout), &parsed) == nil {
			res.Data = parsed
		}
	}
	return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
		if res.Stdout != "" {
			fmt.Fprintln(w, app.Redact(res.Stdout))
		}
	})
}

func newInteractCmd(app *cli.App) *cobra.Command {
	var (
		subcmd   string
		pkg      string
		text     string
		action   string
		node     string
		actionID int
		format   string
	)
	cmd := &cobra.Command{
		Use:   "interact",
		Short: "Observe and drive published Spatial semantic UI nodes via `pico-cli interact` (query|act|perform)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			subcmd = strings.ToLower(strings.TrimSpace(subcmd))
			switch subcmd {
			case "query", "act", "perform":
			default:
				return cli.ValidationError("INVALID_INTERACT_SUBCMD", fmt.Sprintf("Unsupported --mode %q (expected query|act|perform).", subcmd))
			}
			args := []string{"interact", subcmd, "--format", format}
			if serial := app.DeviceSerial(); serial != "" {
				args = append(args, "--device", serial)
			}
			if strings.TrimSpace(pkg) != "" {
				args = append(args, "--package", strings.TrimSpace(pkg))
			}
			if strings.TrimSpace(text) != "" {
				args = append(args, "--text", strings.TrimSpace(text))
			}
			if strings.TrimSpace(action) != "" {
				args = append(args, "--action", strings.TrimSpace(action))
			}
			if strings.TrimSpace(node) != "" {
				args = append(args, "--node", strings.TrimSpace(node))
			}
			if actionID > 0 {
				args = append(args, "--action-id", strconv.Itoa(actionID))
			}
			return runPicoCLIWrapper(cmd.Context(), cmd, app, "PICO Spatial Semantic Interact ("+subcmd+")", args)
		},
	}
	cmd.Flags().StringVar(&subcmd, "mode", "query", "Interact subcommand: query | act | perform")
	cmd.Flags().StringVar(&pkg, "package", "", "Target application package name")
	cmd.Flags().StringVar(&text, "text", "", "Target UI node label (for --mode act)")
	cmd.Flags().StringVar(&action, "action", "", "Semantic action name, e.g. click (for --mode act)")
	cmd.Flags().StringVar(&node, "node", "", "Explicit semantic node ID (for --mode perform)")
	cmd.Flags().IntVar(&actionID, "action-id", 0, "Android accessibility action ID (for --mode perform)")
	cmd.Flags().StringVar(&format, "format", "json", "Output format (json | plain)")
	// T38: the same leaf serves read-only `query` and write `act`/`perform`;
	// fail closed as mutating so MCP --readonly blocks the write actions.
	// Read-only semantic inspection remains available via `xr app-function
	// list` and the dedicated read probes.
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newSpatialMLCmd(app *cli.App) *cobra.Command {
	var (
		subcmd    string
		modelPath string
		extraArgs []string
	)
	cmd := &cobra.Command{
		Use:   "spatialml",
		Short: "Wrap `pico-cli spatialml` (doctor|model|pipeline|onboard|setup) for on-device LiteRT & RelaxMR workflows",
		RunE: func(cmd *cobra.Command, _ []string) error {
			subcmd = strings.ToLower(strings.TrimSpace(subcmd))
			switch subcmd {
			case "doctor", "model", "pipeline", "onboard", "setup":
			default:
				return cli.ValidationError("INVALID_SPATIALML_SUBCMD", fmt.Sprintf("Unsupported --action %q (expected doctor|model|pipeline|onboard|setup).", subcmd))
			}
			args := []string{"spatialml", subcmd}
			if subcmd == "model" && strings.TrimSpace(modelPath) != "" {
				args = append(args, "inspect", strings.TrimSpace(modelPath))
			}
			args = append(args, extraArgs...)
			return runPicoCLIWrapper(cmd.Context(), cmd, app, "PICO SpatialML ("+subcmd+")", args)
		},
	}
	cmd.Flags().StringVar(&subcmd, "action", "doctor", "SpatialML action: doctor | model | pipeline | onboard | setup")
	cmd.Flags().StringVar(&modelPath, "model", "", "Path to .tflite model file (for --action model)")
	cmd.Flags().StringSliceVar(&extraArgs, "arg", nil, "Additional arguments forwarded to pico-cli spatialml")
	// T38: doctor/model/pipeline are inspection-oriented but onboard/setup
	// mutate the device; classify the mixed leaf as mutating for the MCP gate.
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newScaffoldCmd(app *cli.App) *cobra.Command {
	var (
		subcmd    string
		platform  string
		dir       string
		extraArgs []string
	)
	cmd := &cobra.Command{
		Use:   "scaffold",
		Short: "Detect, check compatibility, configure, or create PICO Spatial projects via `pico-cli project`",
		RunE: func(cmd *cobra.Command, _ []string) error {
			subcmd = strings.ToLower(strings.TrimSpace(subcmd))
			switch subcmd {
			case "detect", "compat", "configure", "create", "icon":
			default:
				return cli.ValidationError("INVALID_SCAFFOLD_ACTION", fmt.Sprintf("Unsupported --action %q (expected detect|compat|configure|create|icon).", subcmd))
			}
			args := []string{"project", subcmd}
			if strings.TrimSpace(platform) != "" {
				args = append(args, "--platform", strings.TrimSpace(platform))
			}
			if strings.TrimSpace(dir) != "" {
				args = append(args, dir)
			}
			args = append(args, extraArgs...)
			return runPicoCLIWrapper(cmd.Context(), cmd, app, "PICO Project Scaffold ("+subcmd+")", args)
		},
	}
	cmd.Flags().StringVar(&subcmd, "action", "detect", "Project action: detect | compat | configure | create | icon")
	cmd.Flags().StringVar(&platform, "platform", "", "Optional target platform (spatial | unity | webspatial)")
	cmd.Flags().StringVar(&dir, "dir", "", "Optional project path")
	cmd.Flags().StringSliceVar(&extraArgs, "arg", nil, "Additional arguments forwarded to pico-cli project")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newEmulatorCmd(app *cli.App) *cobra.Command {
	var (
		subcmd string
		avd    string
	)
	cmd := &cobra.Command{
		Use:   "emulator",
		Short: "Inspect and manage PICO Emulator instances via `pico-cli emulator` (status|list|doctor|start|stop)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			subcmd = strings.ToLower(strings.TrimSpace(subcmd))
			switch subcmd {
			case "status", "list", "doctor", "setup", "start", "stop":
			default:
				return cli.ValidationError("INVALID_EMULATOR_ACTION", fmt.Sprintf("Unsupported --action %q (expected status|list|doctor|setup|start|stop).", subcmd))
			}
			args := []string{"emulator", subcmd}
			if strings.TrimSpace(avd) != "" {
				args = append(args, strings.TrimSpace(avd))
			}
			return runPicoCLIWrapper(cmd.Context(), cmd, app, "PICO Emulator ("+subcmd+")", args)
		},
	}
	cmd.Flags().StringVar(&subcmd, "action", "status", "Emulator action: status | list | doctor | setup | start | stop")
	cmd.Flags().StringVar(&avd, "avd", "", "Optional emulator AVD target name (for start/stop)")
	// T38: status/list/doctor are read-only but setup/start/stop change the
	// emulator state; classify the mixed leaf as mutating for the MCP gate.
	cli.AnnotateMutating(cmd, false)
	return cmd
}
