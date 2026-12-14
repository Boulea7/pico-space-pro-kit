package xr

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// WebSpatialDevResult is the structured payload for `spacepro xr webspatial-dev`.
type WebSpatialDevResult struct {
	DryRun             bool     `json:"dry_run,omitempty"`
	Dir                string   `json:"dir"`
	Port               int      `json:"port"`
	ManifestPath       string   `json:"manifest_path"`
	ManifestAutoDetect bool     `json:"manifest_auto_detected"`
	ManifestURL        string   `json:"manifest_url"`
	Reversed           bool     `json:"reversed"`
	Launched           bool     `json:"launched"`
	Served             bool     `json:"served"`
	Commands           []string `json:"commands"`
}

func detectWebSpatialManifest(absDir string) string {
	candidates := []string{"app.webmanifest", "manifest.webmanifest", "manifest.json"}
	searchDirs := []string{absDir, filepath.Join(absDir, "public"), filepath.Join(absDir, "dist")}
	for _, base := range searchDirs {
		for _, name := range candidates {
			if st, err := os.Stat(filepath.Join(base, name)); err == nil && !st.IsDir() {
				return "/" + name
			}
		}
	}
	return "/app.webmanifest"
}

func newWebSpatialDevCmd(app *cli.App) *cobra.Command {
	var (
		dir      string
		port     int
		manifest string
		launch   bool
		noServe  bool
	)
	cmd := &cobra.Command{
		Use:   "webspatial-dev",
		Short: "Serve a local WebSpatial app over `adb reverse` and launch via `pico-cli url launch` (auto-detects /app.webmanifest vs /manifest.json)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if port < 1024 || port > 65535 {
				return cli.ValidationError("INVALID_PORT", fmt.Sprintf("Invalid --port %d (must be 1024..65535).", port))
			}
			absDir, err := filepath.Abs(dir)
			if err != nil {
				return cli.ValidationError("INVALID_DIR", fmt.Sprintf("Invalid --dir %q: %v", dir, err))
			}
			if !noServe {
				st, serr := os.Stat(absDir)
				if serr != nil || !st.IsDir() {
					return cli.ValidationError("DIR_NOT_FOUND", fmt.Sprintf("WebSpatial directory not found: %s", absDir))
				}
			}

			autoDetected := false
			resolvedManifest := strings.TrimSpace(manifest)
			if resolvedManifest == "" || strings.EqualFold(resolvedManifest, "auto") {
				resolvedManifest = detectWebSpatialManifest(absDir)
				autoDetected = true
			}
			if !strings.HasPrefix(resolvedManifest, "/") {
				resolvedManifest = "/" + resolvedManifest
			}

			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			manifestURL := fmt.Sprintf("http://localhost:%d%s", port, resolvedManifest)
			cmds := []string{
				fmt.Sprintf("adb reverse tcp:%d tcp:%d", port, port),
			}
			if launch {
				cmds = append(cmds, fmt.Sprintf("pico-cli url launch --manifest-url %s", manifestURL))
			}

			res := WebSpatialDevResult{
				DryRun:             app.Options.DryRun,
				Dir:                absDir,
				Port:               port,
				ManifestPath:       resolvedManifest,
				ManifestAutoDetect: autoDetected,
				ManifestURL:        manifestURL,
				Commands:           cmds,
			}

			if app.Options.DryRun {
				return renderWebSpatialDev(cmd, app, devInfo, res)
			}

			spec := fmt.Sprintf("tcp:%d", port)
			if err := client.Reverse(ctx, spec, spec); err != nil {
				return err
			}
			res.Reversed = true

			var srv *http.Server
			var ln net.Listener
			if !noServe {
				ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
				if err != nil {
					_ = client.ReverseRemove(ctx, spec)
					return cli.ConflictError("PORT_IN_USE", fmt.Sprintf("127.0.0.1:%d is already in use: %v", port, err), "Pass --no-serve to reuse your running dev server (e.g. Vite) or choose another --port.")
				}
				srv = &http.Server{
					Handler:           http.FileServer(http.Dir(absDir)),
					ReadHeaderTimeout: 10 * time.Second,
				}
				go func() { _ = srv.Serve(ln) }()
				res.Served = true
			}

			if launch {
				if _, lerr := app.Runner.LookPath("pico-cli"); lerr == nil {
					launchArgs := []string{"url", "launch", "--manifest-url", manifestURL}
					if serial := app.DeviceSerial(); serial != "" {
						launchArgs = append(launchArgs, "--device", serial)
					}
					if _, rerr := app.Runner.Run(ctx, "pico-cli", launchArgs...); rerr == nil {
						res.Launched = true
					}
				}
			}

			// In JSON/no-serve mode return immediately (caller manages lifecycle);
			// in human serve mode wait until context cancellation then clean up cleanly.
			if noServe || app.IsJSON() {
				if srv != nil {
					_ = srv.Shutdown(context.Background())
				}
				return renderWebSpatialDev(cmd, app, devInfo, res)
			}

			if err := renderWebSpatialDev(cmd, app, devInfo, res); err != nil {
				_ = srv.Shutdown(context.Background())
				_ = client.ReverseRemove(context.Background(), spec)
				return err
			}

			<-ctx.Done()
			_ = srv.Shutdown(context.Background())
			_ = client.ReverseRemove(context.Background(), spec)
			return nil
		},
	}

	cmd.Flags().StringVar(&dir, "dir", "examples/webxr-webspatial", "Local static directory to serve")
	cmd.Flags().IntVar(&port, "port", 8080, "Local and reversed headset localhost port")
	cmd.Flags().StringVar(&manifest, "manifest", "", "Manifest path relative to server root (auto-detects /app.webmanifest, /manifest.webmanifest, or /manifest.json if omitted)")
	cmd.Flags().BoolVar(&launch, "launch", true, "Launch manifest URL on headset via pico-cli")
	cmd.Flags().BoolVar(&noServe, "no-serve", false, "Only configure adb reverse and launch (reuse existing Vite/HTTP dev server)")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func renderWebSpatialDev(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res WebSpatialDevResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		title := "WebSpatial Dev Tunnel Ready"
		if res.DryRun {
			title = "WebSpatial Dev Plan (Dry Run)"
		}
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "Directory", res.Dir)
		cli.PrintKV(w, "Headset URL", res.ManifestURL)
		cli.PrintKV(w, "adb reverse", fmt.Sprintf("%t (tcp:%d -> tcp:%d)", res.Reversed, res.Port, res.Port))
		cli.PrintKV(w, "pico-cli launch", fmt.Sprintf("%t", res.Launched))
	})
}

// PerfettoResult is the structured payload for `spacepro xr perfetto`.
type PerfettoResult struct {
	DryRun      bool     `json:"dry_run,omitempty"`
	Package     string   `json:"package"`
	DurationSec int      `json:"duration_sec"`
	OutputPath  string   `json:"output_path"`
	Command     []string `json:"command"`
	ViewerURL   string   `json:"viewer_url"`
	Stdout      string   `json:"stdout,omitempty"`
}

func newPerfettoCmd(app *cli.App) *cobra.Command {
	var (
		pkg         string
		durationSec int
		outputPath  string
	)
	cmd := &cobra.Command{
		Use:   "perfetto",
		Short: "Capture a Perfetto XR performance trace via `pico-cli perf trace record`",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if strings.TrimSpace(pkg) == "" {
				return cli.ValidationError("MISSING_PACKAGE", "Pass --package <android.package.name> to record a Perfetto trace.")
			}
			if durationSec < 1 || durationSec > 300 {
				return cli.ValidationError("INVALID_DURATION", fmt.Sprintf("--duration must be between 1 and 300 seconds (got %d).", durationSec))
			}

			args := []string{
				"perf", "trace", "record",
				"--package", pkg,
				"--duration", strconv.Itoa(durationSec),
				"--output", outputPath,
			}
			if serial := app.DeviceSerial(); serial != "" {
				args = append(args, "--device", serial)
			}

			res := PerfettoResult{
				DryRun:      app.Options.DryRun,
				Package:     pkg,
				DurationSec: durationSec,
				OutputPath:  outputPath,
				Command:     append([]string{"pico-cli"}, args...),
				ViewerURL:   "https://ui.perfetto.dev",
			}

			if !app.Options.DryRun {
				if _, err := app.Runner.LookPath("pico-cli"); err != nil {
					return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
						WithRemediation("Install via `npm install -g @picoxr/pico-cli`.")
				}
				runRes, err := app.Runner.Run(ctx, "pico-cli", args...)
				if err != nil {
					return cli.RuntimeError("PERFETTO_RECORD_FAILED", fmt.Sprintf("Perfetto trace failed: %s", strings.TrimSpace(runRes.Stderr)), err)
				}
				res.Stdout = strings.TrimSpace(runRes.Stdout)
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				title := "Perfetto Trace Recorded"
				if res.DryRun {
					title = "Perfetto Trace Plan (Dry Run)"
				}
				cli.PrintHeader(w, title, color)
				cli.PrintKV(w, "Package", res.Package)
				cli.PrintKV(w, "Duration", fmt.Sprintf("%ds", res.DurationSec))
				cli.PrintKV(w, "Output", res.OutputPath)
				cli.PrintKV(w, "Viewer", res.ViewerURL)
			})
		},
	}

	cmd.Flags().StringVar(&pkg, "package", "", "Target Android/XR package name (required)")
	cmd.Flags().IntVar(&durationSec, "duration", 10, "Trace duration in seconds (1..300)")
	cmd.Flags().StringVar(&outputPath, "output", "./spacepro-trace.perfetto-trace", "Output Perfetto trace path")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

// WorkspaceAction represents one WorldSpace App Function step in a spatial preset.
type WorkspaceAction struct {
	Function string         `json:"function"`
	Package  string         `json:"package"`
	Params   map[string]any `json:"params,omitempty"`
	Status   string         `json:"status"` // ok | planned | warn
	Detail   string         `json:"detail,omitempty"`
}

// WorkspaceResult is the structured payload for `spacepro xr workspace <preset>`.
type WorkspaceResult struct {
	Preset      string            `json:"preset"`
	Description string            `json:"description"`
	DryRun      bool              `json:"dry_run,omitempty"`
	Actions     []WorkspaceAction `json:"actions"`
	// Windows is populated for the multi-window contest preset (and any future
	// layout presets) so callers can correlate per-window plans.
	Windows []LayoutWindow `json:"windows,omitempty"`
}

func newWorkspaceCmd(app *cli.App) *cobra.Command {
	var windowID string
	cmd := &cobra.Command{
		Use:   "workspace <coding|meeting|focus|recall|contest>",
		Short: "Apply ergonomic spatial window presets via PICO OS 6 worldspace.set_window_* App Functions (contest = fixed 3-window H1 layout)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			preset := strings.ToLower(strings.TrimSpace(args[0]))
			if windowID == "" {
				windowID = "active"
			}

			desc, actions, windows, ok := buildWorkspacePlan(preset, windowID)
			if !ok {
				return cli.ValidationError(
					"INVALID_WORKSPACE_PRESET",
					fmt.Sprintf("Unknown workspace preset %q (expected coding | meeting | focus | recall | contest).", preset),
				)
			}

			res := WorkspaceResult{
				Preset:      preset,
				Description: desc,
				DryRun:      app.Options.DryRun,
				Actions:     actions,
				Windows:     windows,
			}

			if !app.Options.DryRun {
				if _, err := app.Runner.LookPath("pico-cli"); err != nil {
					return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
						WithRemediation("Install via `npm install -g @picoxr/pico-cli`.")
				}
				for i := range res.Actions {
					act := &res.Actions[i]
					paramsBytes, _ := json.Marshal(act.Params)
					pArgs := buildPicoAppFunctionArgs(act.Function, act.Package, string(paramsBytes), app.DeviceSerial())
					out, err := app.Runner.Run(ctx, "pico-cli", pArgs...)
					if err != nil {
						act.Status = "warn"
						act.Detail = strings.TrimSpace(out.Stderr)
					} else {
						act.Status = "ok"
						act.Detail = strings.TrimSpace(out.Stdout)
					}
				}
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				title := fmt.Sprintf("Spatial Workspace Preset: %s", res.Preset)
				if res.DryRun {
					title += " (Dry Run)"
				}
				cli.PrintHeader(w, title, color)
				cli.PrintKV(w, "Profile", res.Description)
				rows := make([][]string, 0, len(res.Actions))
				for _, a := range res.Actions {
					p, _ := json.Marshal(a.Params)
					rows = append(rows, []string{cli.Badge(a.Status, color), a.Function, string(p)})
				}
				cli.PrintTable(w, []string{"STATE", "WORLDSPACE ACTION", "PARAMS"}, rows)
			})
		},
	}

	cmd.Flags().StringVar(&windowID, "window-id", "active", "Target window ID for worldspace.set_window_* actions (ignored by the fixed multi-window contest preset)")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

// buildWorkspacePreset keeps the original three-value builder for callers that
// only need the flat action list.
func buildWorkspacePreset(preset, windowID string) (string, []WorkspaceAction, bool) {
	desc, actions, _, ok := buildWorkspacePlan(preset, windowID)
	return desc, actions, ok
}

// buildWorkspacePlan resolves a preset into its description, ordered actions,
// and optional per-window layout (only the contest preset today).
func buildWorkspacePlan(preset, windowID string) (string, []WorkspaceAction, []LayoutWindow, bool) {
	switch preset {
	case ContestLayoutName:
		plan := BuildContestWindowLayout()
		return contestPresetDescription, plan.Actions, plan.Windows, true
	case "coding":
		return "Wide centered workstation (1.8m distance, large scale, passthrough aware)", []WorkspaceAction{
			{Function: "worldspace.set_window_position_in_fov", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": windowID, "position": "center"}, Status: "planned"},
			{Function: "worldspace.set_window_distance", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": windowID, "direction": "farther", "level": 1}, Status: "planned"},
			{Function: "worldspace.resize_window", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": windowID, "direction": "larger", "level": 2}, Status: "planned"},
		}, nil, true
	case "meeting":
		return "Eye-level collaboration layout with unobstructed bottom-arc space for live captions", []WorkspaceAction{
			{Function: "view.recenter", Package: "com.pico.assistant", Params: map[string]any{}, Status: "planned"},
			{Function: "worldspace.set_window_position_in_fov", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": windowID, "position": "center"}, Status: "planned"},
			{Function: "worldspace.set_window_distance", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": windowID, "direction": "farther", "level": 2}, Status: "planned"},
		}, nil, true
	case "focus":
		return "Single-window deep focus with calm immersive environment and DND", []WorkspaceAction{
			{Function: "worldspace.set_window_position_in_fov", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": windowID, "position": "center"}, Status: "planned"},
			{Function: "worldspace.resize_window", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": windowID, "direction": "larger", "level": 1}, Status: "planned"},
			{Function: "worldspace.switch_system_scene", Package: "com.picoxr.worldspace", Params: map[string]any{"scene": "focus"}, Status: "planned"},
			{Function: "system_control.open_no_disturb_mode", Package: "com.pico.assistant", Params: map[string]any{"mode": "on"}, Status: "planned"},
		}, nil, true
	case "recall":
		return "Recenter viewpoint and pull workspace back into the ±33.5° ergonomic FOV arc", []WorkspaceAction{
			{Function: "view.recenter", Package: "com.pico.assistant", Params: map[string]any{}, Status: "planned"},
			{Function: "worldspace.set_window_position_in_fov", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": windowID, "position": "center"}, Status: "planned"},
		}, nil, true
	default:
		return "", nil, nil, false
	}
}

// DockChannel describes one DP_IN external display capture channel.
type DockChannel struct {
	Name        string   `json:"name"`
	ModuleID    string   `json:"module_id"`
	Detected    bool     `json:"detected"`
	Resolutions []string `json:"resolutions,omitempty"`
}

// DockStatusResult is the read-only payload returned by `spacepro xr dock-status`.
type DockStatusResult struct {
	Channels            []DockChannel     `json:"channels"`
	HALListingAvailable bool              `json:"hal_listing_available"`
	TypeCStatus         string            `json:"typec_status,omitempty"`
	ExternalDisplays    []string          `json:"external_displays"`
	SubscriberActive    bool              `json:"pico_connect_subscriber_active"`
	ReadyForWiredDock   bool              `json:"ready_for_wired_dock"`
	SourceSignal        string            `json:"source_signal"`
	HeadsetPower        *DockHeadsetPower `json:"headset_power,omitempty"`
}

var reCamInfoLine = regexp.MustCompile(`info:\s*(\d+),\s*([^,]+),\s*(\d+),\s*(\d+),\s*(\d+),\s*([^,]*)`)
var reExternalDisplayType = regexp.MustCompile(`,\s*type\s+(EXTERNAL|HDMI|WIFI)\s*[,}]`)

func newDockStatusCmd(app *cli.App) *cobra.Command {
	var power bool
	cmd := &cobra.Command{
		Use:   "dock-status",
		Short: "Inspect DP/HDMI/USB-C external video dock channels (DP_IN0 / DP_IN1)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			camInfo, camErr := client.Shell(ctx, `/system_ext/bin/SensorTest getcaminfo`)
			if camErr != nil {
				camInfo = ""
			}
			typecOut, _ := client.Shell(ctx, `for f in /sys/class/typec/port*/data_role /sys/class/typec/port*/power_role /sys/class/typec/port*/mode; do [ -r "$f" ] && printf '%s=%s ' "$f" "$(cat "$f" 2>/dev/null)"; done; echo`)
			dispOut, _ := client.Shell(ctx, `dumpsys display 2>/dev/null | grep -F 'DisplayDeviceInfo{' || true`)
			psOut, _ := client.Shell(ctx, `ps -A -o name 2>/dev/null | grep -E 'picostreamassistant|ps_server' || true`)

			dp0 := DockChannel{Name: "DP_IN0", ModuleID: "2097152"}
			dp1 := DockChannel{Name: "DP_IN1", ModuleID: "4194304"}
			seen0 := map[string]bool{}
			seen1 := map[string]bool{}
			halListingAvailable := false

			for _, line := range strings.Split(camInfo, "\n") {
				m := reCamInfoLine.FindStringSubmatch(line)
				if len(m) < 7 {
					continue
				}
				halListingAvailable = true
				modID, w, h, sensor := m[1], m[3], m[4], strings.TrimSpace(m[6])
				resStr := w + "x" + h
				if modID == "2097152" || strings.EqualFold(sensor, "DP_IN0") {
					dp0.Detected = true
					if !seen0[resStr] {
						seen0[resStr] = true
						dp0.Resolutions = append(dp0.Resolutions, resStr)
					}
				}
				if modID == "4194304" || strings.EqualFold(sensor, "DP_IN1") {
					dp1.Detected = true
					if !seen1[resStr] {
						seen1[resStr] = true
						dp1.Resolutions = append(dp1.Resolutions, resStr)
					}
				}
			}

			var extDisps []string
			for _, line := range strings.Split(dispOut, "\n") {
				_, fields, ok := strings.Cut(line, `":`)
				if ok && reExternalDisplayType.MatchString(fields) {
					extDisps = append(extDisps, strings.TrimSpace(line))
				}
			}

			res := DockStatusResult{
				Channels:            []DockChannel{dp0, dp1},
				HALListingAvailable: halListingAvailable,
				TypeCStatus:         strings.TrimSpace(typecOut),
				ExternalDisplays:    extDisps,
				SubscriberActive:    strings.Contains(psOut, "picostreamassistant") || strings.Contains(psOut, "ps_server"),
				ReadyForWiredDock:   dp0.Detected || dp1.Detected,
				SourceSignal:        "unmeasured",
			}
			if power {
				sample := readDockHeadsetPower(ctx, client)
				res.HeadsetPower = &sample
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "DP / HDMI / USB-C Dock Status", color)
				rows := make([][]string, 0, len(res.Channels))
				for _, ch := range res.Channels {
					st := "NOT LISTED"
					if !res.HALListingAvailable {
						st = "UNKNOWN"
					} else if ch.Detected {
						st = "LISTED"
					}
					rows = append(rows, []string{cli.Badge(st, color), ch.Name, ch.ModuleID, strings.Join(ch.Resolutions, ", ")})
				}
				cli.PrintTable(w, []string{"HAL ENUMERATION", "CHANNEL", "MODULE_ID", "SUPPORTED MODES"}, rows)
				cli.PrintKV(w, "Incoming video signal", res.SourceSignal)
				cli.PrintKV(w, "Android external display outputs", fmt.Sprint(len(res.ExternalDisplays)))
				cli.PrintKV(w, "PICO Connect process running", fmt.Sprintf("%t", res.SubscriberActive))
				if res.TypeCStatus != "" {
					cli.PrintKV(w, "USB-C Roles", res.TypeCStatus)
				}
				if res.HeadsetPower != nil {
					res.HeadsetPower.print(w)
				}
			})
		},
	}
	cmd.Flags().BoolVar(&power, "power", false, "Include headset battery, charging sources, temperature, uptime and boot reason")
	cli.AnnotateReadOnly(cmd)
	return cmd
}
