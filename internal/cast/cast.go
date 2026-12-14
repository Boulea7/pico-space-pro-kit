package cast

import (
	"bytes"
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

const (
	defaultCastRemotePort = 3342
	defaultCastLocalPort  = 13342
	defaultABRPTS         = -800
	defaultSpatialPort    = 18999
)

// Hooks allows deterministic offline unit testing without modifying production behavior.
type Hooks struct {
	HTTPClient    *http.Client
	OBSConfigDir  func() string
	DialCheck     func(ctx context.Context, addr string) error
	ReadFile      func(path string) ([]byte, error)
	ReadDir      func(path string) ([]os.DirEntry, error)
	Now          func() time.Time
	GOOS         string
	RunMeasure   func(ctx context.Context, opts MeasureOptions) (*MeasureReport, error)
	RunDiagnose  func(ctx context.Context, opts DiagnoseOptions) (*DiagnoseReport, error)
	RunAccept    func(ctx context.Context, cfg AcceptConfig) (*AcceptReport, error)
}

var defaultHooks = Hooks{}

func (h Hooks) httpClient() *http.Client {
	if h.HTTPClient != nil {
		return h.HTTPClient
	}
	return &http.Client{Timeout: 6 * time.Second}
}

func (h Hooks) obsConfigDir() string {
	if h.OBSConfigDir != nil {
		return h.OBSConfigDir()
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Library", "Application Support", "obs-studio")
}

func (h Hooks) dialCheck(ctx context.Context, addr string) error {
	if h.DialCheck != nil {
		return h.DialCheck(ctx, addr)
	}
	d := net.Dialer{Timeout: 2 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	_ = conn.Close()
	return nil
}

func (h Hooks) readDir(path string) ([]os.DirEntry, error) {
	if h.ReadDir != nil {
		return h.ReadDir(path)
	}
	return os.ReadDir(path)
}

func (h Hooks) readFile(path string) ([]byte, error) {
	if h.ReadFile != nil {
		return h.ReadFile(path)
	}
	return os.ReadFile(path)
}

// RegisterCastCommands registers `spacepro cast` and its subcommands on root.
func RegisterCastCommands(root *cobra.Command, app *cli.App) {
	RegisterCastCommandsWithHooks(root, app, defaultHooks)
}

// RegisterCastCommandsWithHooks registers cast commands with injectable test hooks.
func RegisterCastCommandsWithHooks(root *cobra.Command, app *cli.App, hooks Hooks) {
	castCmd := cli.NewGroupCommand(
		"cast",
		"4K HTTP-FLV casting, scrcpy VST camera (no-audio guarded), spatial screenshots, and OBS diagnostics",
		"",
	)

	castCmd.AddCommand(
		newFLVStartCmd(app, hooks),
		newFLVCheckCmd(app, hooks),
		newSampleCheckCmd(app),
		newCameraCmd(app),
		newSpatialShotCmd(app),
		newOBSDoctorCmd(app, hooks),
		newOBSCleanProjectorsCmd(app, hooks),
		newMeasureCmd(app, hooks),
		newDiagnoseCmd(app, hooks),
		newAcceptCmd(app, hooks),
	)

	root.AddCommand(castCmd)
}

// OBSSetupGuide summarizes verified OBS 4K HTTP-FLV media source and meeting-share settings.
type OBSSetupGuide struct {
	CanvasAndOutput   string   `json:"canvas_and_output"`
	SourceType        string   `json:"source_type"`
	InputURL          string   `json:"input_url"`
	HWDecode          bool     `json:"hw_decode"`
	BufferingMB       int      `json:"buffering_mb"`
	ReconnectDelaySec int      `json:"reconnect_delay_sec"`
	CloseWhenInactive bool     `json:"close_when_inactive"`
	SharpnessFilter   float64  `json:"sharpness_filter_v2"`
	MuteSourceInOBS   bool     `json:"mute_source_in_obs"`
	Notes             []string `json:"notes"`
}

// FLVStartResult is returned by `spacepro cast flv-start`.
type FLVStartResult struct {
	Transport      string        `json:"transport"`
	DryRun         bool          `json:"dry_run"`
	ForwardRule    string        `json:"forward_rule,omitempty"`
	ForwardActive  bool          `json:"forward_active,omitempty"`
	WakeURL        string        `json:"wake_url"`
	WakeSkipped    bool          `json:"wake_skipped"`
	WakeStatusCode int           `json:"wake_status_code,omitempty"`
	WakeResponse   string        `json:"wake_response,omitempty"`
	FLVURL         string        `json:"flv_url"`
	MediaStatus    string        `json:"media_status"`
	WiFiBand       string        `json:"wifi_band,omitempty"`
	WiFiFreqMHz    int           `json:"wifi_frequency_mhz,omitempty"`
	WiFiLinkMbps   int           `json:"wifi_link_speed_mbps,omitempty"`
	Warnings       []string      `json:"warnings,omitempty"`
	OBSSetup       OBSSetupGuide `json:"obs_setup"`
}

var castInitiativePayload = map[string]any{
	"userAgent":      "mozilla/5.0",
	"browser":        "Chrome",
	"browserVersion": "158.0.0.0",
	"osName":         "mac",
	"osVersion":      "10.15.7",
	"deviceName":     "",
	"platform":       "Macintosh",
	"clientHeight":   1080,
	"clientWidth":    1920,
	"isOnLine":       true,
	"language":       "zh-CN",
	"timeInterval":   16,
}

func newFLVStartCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		transport  string
		localPort  int
		remotePort int
		host       string
		abrPTS     int
		skipWake   bool
	)

	cmd := &cobra.Command{
		Use:   "flv-start",
		Short: "Request a PicoCast session over USB or Wi-Fi and print OBS setup",
		RunE: func(cmd *cobra.Command, args []string) error {
			transport = strings.ToLower(strings.TrimSpace(transport))
			if transport != "usb" && transport != "wifi" {
				return cli.ValidationError("INVALID_TRANSPORT", fmt.Sprintf("Unsupported --transport %q (expected usb or wifi).", transport)).
					WithRemediation("Pass --transport usb or --transport wifi.")
			}
			if localPort <= 0 || localPort > 65535 || remotePort <= 0 || remotePort > 65535 {
				return cli.ValidationError("INVALID_PORT", "Ports must be between 1 and 65535.")
			}

			ctx := cmd.Context()
			baseClient := adb.NewClient(app.Runner, app.DeviceSerial())

			var (
				pinned     *adb.Client
				dev        adb.Device
				devInfo    *cli.DeviceInfo
				wifiStatus adb.WiFiStatus
				warnings   []string
			)

			// Resolve ADB device unless wifi --host was explicitly passed while offline or --dry-run.
			if c, d, err := baseClient.ResolveClient(ctx); err == nil {
				if transport == "usb" && d.Transport != "usb" {
					return cli.ValidationError("USB_DEVICE_REQUIRED", "USB casting requires a headset connected through USB ADB.").
						WithRemediation("Select the wired device with --device, or use --transport wifi.")
				}
				pinned = c
				dev = d
				if ws, werr := pinned.WiFiStatus(ctx); werr == nil {
					wifiStatus = ws
					devInfo = adb.ToDeviceInfo(dev, ws.IPv4)
				} else {
					devInfo = adb.ToDeviceInfo(dev, "")
				}
				app.SetLastDevice(devInfo)
			} else if transport == "usb" && !app.Options.DryRun {
				return err
			} else if transport == "wifi" && strings.TrimSpace(host) == "" && !app.Options.DryRun {
				return err
			}

			if wifiStatus.Band == "2.4GHz" {
				warnings = append(warnings, fmt.Sprintf(
					"Headset Wi-Fi is on 2.4GHz (%d MHz, %d Mbps). 4K HTTP-FLV (~15 Mbps) + desktop streaming can stall on 2.4GHz; lock Space Pro to 5GHz or 6GHz.",
					wifiStatus.FrequencyMHz, wifiStatus.LinkSpeedMbps,
				))
			}

			res := FLVStartResult{
				Transport:   transport,
				MediaStatus: "not_checked",
				DryRun:      app.Options.DryRun,
				WakeSkipped: skipWake || app.Options.DryRun,
				WiFiBand:    wifiStatus.Band,
				WiFiFreqMHz: wifiStatus.FrequencyMHz,
				WiFiLinkMbps: wifiStatus.LinkSpeedMbps,
			}

			var baseURL string
			if transport == "usb" {
				localSpec := fmt.Sprintf("tcp:%d", localPort)
				remoteSpec := fmt.Sprintf("tcp:%d", remotePort)
				res.ForwardRule = localSpec + " -> " + remoteSpec

				if pinned != nil {
					active, err := ensureCastForward(ctx, pinned, localSpec, remoteSpec, app.Options.DryRun)
					if err != nil {
						return err
					}
					res.ForwardActive = active
				}
				baseURL = fmt.Sprintf("http://127.0.0.1:%d", localPort)
			} else {
				targetHost := strings.TrimSpace(host)
				if targetHost == "" {
					targetHost = strings.TrimSpace(wifiStatus.IPv4)
				}
				if targetHost == "" {
					if app.Options.DryRun {
						targetHost = "<headset-lan-ip>"
					} else {
						return cli.OfflineError("HEADSET_WIFI_IP_UNKNOWN", "Could not determine headset wlan0 IPv4 for Wi-Fi HTTP-FLV cast.").
							WithRemediation("Connect Space Pro to 5GHz/6GHz Wi-Fi or pass --host <headset-ip> explicitly.")
					}
				}
				baseURL = fmt.Sprintf("http://%s:%d", targetHost, remotePort)
				warnings = append(warnings,
					"macOS Local Network permission required: allow OBS Studio in System Settings -> Privacy & Security -> Local Network (otherwise OBS logs 'MP: Failed to open media').",
				)
			}

			res.WakeURL = baseURL + "/api/cast_initiative"
			res.FLVURL = fmt.Sprintf("%s/test.flv?abr_pts=%d", baseURL, abrPTS)

			if !app.Options.DryRun && !skipWake {
				bodyBytes, _ := json.Marshal(castInitiativePayload)
				req, err := http.NewRequestWithContext(ctx, http.MethodPost, res.WakeURL, bytes.NewReader(bodyBytes))
				if err != nil {
					return cli.RuntimeError("CAST_REQUEST_BUILD_FAILED", "Failed to construct cast_initiative request.", err)
				}
				req.Header.Set("Content-Type", "application/json")
				resp, err := hooks.httpClient().Do(req)
				if err != nil {
					return cli.OfflineError("CAST_WAKE_FAILED", fmt.Sprintf("Failed to reach PicoCast endpoint %s: %v", app.Redact(res.WakeURL), err)).
						WithCause(err).
						WithRemediation("Ensure the headset is awake, PicoCast (:3342) is active, and for Wi-Fi check macOS Local Network permissions.").
						WithNextCommands("spacepro cast obs-doctor")
				}
				defer resp.Body.Close()
				rawResp, readErr := io.ReadAll(io.LimitReader(resp.Body, 4097))
				res.WakeStatusCode = resp.StatusCode
				res.WakeResponse = strings.TrimSpace(string(rawResp))
				if resp.StatusCode < 200 || resp.StatusCode >= 300 {
					return cli.RuntimeError("CAST_WAKE_HTTP_ERROR", fmt.Sprintf("PicoCast wake returned HTTP %d.", resp.StatusCode), nil)
				}
				var reply struct {
					Code *int `json:"code"`
				}
				if readErr != nil || len(rawResp) > 4096 || json.Unmarshal(rawResp, &reply) != nil || reply.Code == nil {
					return cli.RuntimeError("CAST_WAKE_UNCONFIRMED", "PicoCast did not return a valid session result.", nil)
				}
				// The device reports session conflicts inside a successful HTTP response.
				if *reply.Code != 0 {
					return cli.RuntimeError("CAST_WAKE_REJECTED", fmt.Sprintf("PicoCast rejected the session request (code %d).", *reply.Code), nil)
				}
			}

			res.Warnings = warnings
			res.OBSSetup = OBSSetupGuide{
				CanvasAndOutput:   "3840x2160 @ 30fps (OBS_BOUNDS_SCALE_INNER 1:1)",
				SourceType:        "ffmpeg_source (Media Source)",
				InputURL:          res.FLVURL,
				HWDecode:          true,
				BufferingMB:       1,
				ReconnectDelaySec: 1,
				CloseWhenInactive: transport == "wifi",
				SharpnessFilter:   0.12,
				MuteSourceInOBS:   true,
				Notes: []string{
					"Mute the HTTP-FLV ffmpeg_source in OBS Audio Mixer when sharing in meetings to prevent mic echo loops.",
					"Share the OBS Windowed Projector ('Projector - Preview') in Lark/Zoom/Meet and uncheck 'Share Audio' + 'Smooth Mode' for crisp 4K text.",
					"NEVER call obs-websocket SetVideoSettings on OBS 33.0.3 macOS (triggers Qt QBasicTimer::start crash); edit profile basic.ini while OBS is closed.",
					"Do not run PICO Developer Center (PDC) cast takeover concurrently with PICO Connect (ps_server mutex conflict).",
				},
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Space Pro 4K HTTP-FLV Cast", color)
				cli.PrintKV(w, "Transport", res.Transport)
				if res.ForwardRule != "" {
					state := "planned (dry-run)"
					if res.ForwardActive {
						state = "active"
					}
					cli.PrintKV(w, "ADB Forward", fmt.Sprintf("%s (%s)", res.ForwardRule, state))
				}
				cli.PrintKV(w, "Wake Endpoint", app.Redact(res.WakeURL))
				if !res.WakeSkipped {
					cli.PrintKV(w, "Wake HTTP", fmt.Sprintf("%d %s", res.WakeStatusCode, res.WakeResponse))
				} else {
					cli.PrintKV(w, "Wake Status", "skipped (--dry-run or --skip-wake)")
				}
				cli.PrintKV(w, "OBS FLV URL", app.Redact(res.FLVURL))
				cli.PrintKV(w, "Media packets", "not checked")
				if res.WiFiBand != "" && res.WiFiBand != "unknown" {
					cli.PrintKV(w, "Headset Wi-Fi", fmt.Sprintf("%s (%d MHz, %d Mbps)", res.WiFiBand, res.WiFiFreqMHz, res.WiFiLinkMbps))
				}
				fmt.Fprintln(w)
				cli.PrintHeader(w, "OBS 4K Media Source Setup", color)
				cli.PrintKV(w, "Canvas / Output", res.OBSSetup.CanvasAndOutput)
				cli.PrintKV(w, "Source Type", res.OBSSetup.SourceType)
				cli.PrintKV(w, "ffmpeg_source", fmt.Sprintf("hw_decode=%v buffering_mb=%d reconnect_delay_sec=%d close_when_inactive=%v",
					res.OBSSetup.HWDecode, res.OBSSetup.BufferingMB, res.OBSSetup.ReconnectDelaySec, res.OBSSetup.CloseWhenInactive))
				cli.PrintKV(w, "Filter", fmt.Sprintf("sharpness_filter_v2 = %.2f (mute source in OBS mixer)", res.OBSSetup.SharpnessFilter))
				for _, warn := range res.Warnings {
					cli.PrintWarning(w, warn, color)
				}
				for _, note := range res.OBSSetup.Notes {
					cli.PrintHint(w, note, color)
				}
			})
		},
	}

	cmd.Flags().StringVar(&transport, "transport", "usb", "Cast transport: usb or wifi")
	cmd.Flags().IntVar(&localPort, "local-port", defaultCastLocalPort, "Local TCP port for USB adb forward")
	cmd.Flags().IntVar(&remotePort, "remote-port", defaultCastRemotePort, "Headset PicoCast HTTP-FLV port")
	cmd.Flags().StringVar(&host, "host", "", "Explicit headset LAN IP/host for --transport wifi (auto-detected via ADB if omitted)")
	cmd.Flags().IntVar(&abrPTS, "abr-pts", defaultABRPTS, "HTTP-FLV abr_pts query parameter")
	cmd.Flags().BoolVar(&skipWake, "skip-wake", false, "Skip POST /api/cast_initiative wake call")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func ensureCastForward(ctx context.Context, client *adb.Client, local, remote string, dryRun bool) (bool, error) {
	check := func() (bool, error) {
		// The ADB server lists forwards for every transport, even with -s.
		lines, err := client.ForwardList(ctx)
		if err != nil {
			return false, cli.RuntimeError("ADB_FORWARD_LIST_FAILED", "Could not inspect the host's ADB forwards.", err)
		}
		for _, line := range lines {
			fields := strings.Fields(line)
			if len(fields) != 3 || fields[1] != local {
				continue
			}
			if fields[0] == client.Serial && fields[2] == remote {
				return true, nil
			}
			return false, cli.ConflictError("CAST_FORWARD_IN_USE", fmt.Sprintf("ADB listener %s is already assigned to another transport or destination.", local),
				"Choose an unused --local-port.")
		}
		return false, nil
	}
	active, err := check()
	if err != nil || active || dryRun {
		return active, err
	}
	if _, err := client.Run(ctx, "forward", "--no-rebind", local, remote); err != nil {
		// Another start may have acquired the listener after our first check.
		if active, checkErr := check(); active || checkErr != nil {
			return active, checkErr
		}
		return false, cli.RuntimeError("ADB_FORWARD_FAILED", fmt.Sprintf("Could not forward %s to %s.", local, remote), err).
			WithRemediation("Check the USB connection and choose an unused --local-port.")
	}
	return true, nil
}

// CameraOptions configures the --no-audio guarded scrcpy VST camera feed.
type CameraOptions struct {
	CameraID    string
	CameraSize  string
	CameraFPS   int
	WindowTitle string
	ExtraArgs   []string
}

var forbiddenScrcpyAudioFlags = []string{
	"--audio-source",
	"--audio-codec",
	"--audio-bit-rate",
	"--audio-buffer",
	"--audio-output-buffer",
	"--audio-dup",
	"--require-audio",
	"--no-audio=false",
}

// BuildScrcpyCameraArgs constructs a scrcpy argument slice that ALWAYS enforces `--no-audio`.
// Any attempt to pass audio-enabling flags returns a ValidationError.
func BuildScrcpyCameraArgs(serial string, opts CameraOptions) ([]string, error) {
	if opts.CameraID == "" {
		opts.CameraID = "0"
	}
	if opts.CameraSize == "" {
		opts.CameraSize = "1920x1080"
	}
	if !reResolution.MatchString(opts.CameraSize) {
		return nil, cli.ValidationError("INVALID_CAMERA_SIZE", fmt.Sprintf("Invalid --camera-size %q (expected WxH like 1920x1080).", opts.CameraSize))
	}
	if opts.CameraFPS <= 0 || opts.CameraFPS > 120 {
		return nil, cli.ValidationError("INVALID_CAMERA_FPS", fmt.Sprintf("Invalid --camera-fps %d (expected 1..120).", opts.CameraFPS))
	}

	args := make([]string, 0, 10+len(opts.ExtraArgs))
	if strings.TrimSpace(serial) != "" {
		args = append(args, "-s", strings.TrimSpace(serial))
	}
	// Hard safety guard: ALWAYS include --no-audio so scrcpy never hijacks headset STREAM_MUSIC.
	args = append(args,
		"--no-audio",
		"--video-source=camera",
		"--camera-id="+opts.CameraID,
		"--camera-size="+opts.CameraSize,
		"--camera-fps="+strconv.Itoa(opts.CameraFPS),
	)
	if strings.TrimSpace(opts.WindowTitle) != "" {
		args = append(args, "--window-title="+strings.TrimSpace(opts.WindowTitle))
	}

	for _, extra := range opts.ExtraArgs {
		trimmed := strings.TrimSpace(extra)
		if trimmed == "" || trimmed == "--no-audio" {
			continue
		}
		lower := strings.ToLower(trimmed)
		for _, bad := range forbiddenScrcpyAudioFlags {
			if lower == bad || strings.HasPrefix(lower, bad+"=") {
				return nil, cli.ValidationError(
					"SCRCPY_AUDIO_FORBIDDEN",
					fmt.Sprintf("Flag %q is blocked: scrcpy MUST always run with --no-audio on PICO Space Pro to prevent hijacking headset STREAM_MUSIC.", trimmed),
				).WithRemediation("Remove audio-forwarding flags; keep --no-audio enforced.")
			}
		}
		args = append(args, trimmed)
	}

	if err := ValidateScrcpyArgs(args); err != nil {
		return nil, err
	}
	return args, nil
}

// ValidateScrcpyArgs verifies the invariant that --no-audio is present and no audio flags exist.
func ValidateScrcpyArgs(args []string) error {
	hasNoAudio := false
	for _, a := range args {
		lower := strings.ToLower(strings.TrimSpace(a))
		if lower == "--no-audio" {
			hasNoAudio = true
		}
		for _, bad := range forbiddenScrcpyAudioFlags {
			if lower == bad || strings.HasPrefix(lower, bad+"=") {
				return cli.ValidationError("SCRCPY_AUDIO_FORBIDDEN", fmt.Sprintf("Refusing to invoke scrcpy with %q.", a))
			}
		}
	}
	if !hasNoAudio {
		return cli.ValidationError("SCRCPY_NO_AUDIO_REQUIRED", "Hard guard triggered: scrcpy invocation is missing mandatory --no-audio flag.")
	}
	return nil
}

// CameraResult is returned by `spacepro cast camera`.
type CameraResult struct {
	Binary          string   `json:"binary"`
	Args            []string `json:"args"`
	CommandLine     string   `json:"command_line"`
	NoAudioEnforced bool     `json:"no_audio_enforced"`
	DryRun          bool     `json:"dry_run"`
	Executed        bool     `json:"executed"`
	FlipNote        string   `json:"flip_note"`
}

func newCameraCmd(app *cli.App) *cobra.Command {
	var opts CameraOptions

	cmd := &cobra.Command{
		Use:   "camera",
		Short: "Launch scrcpy VST physical camera feed with mandatory --no-audio safety guard",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			serial := app.DeviceSerial()
			var devInfo *cli.DeviceInfo

			if !app.Options.DryRun {
				if _, err := app.Runner.LookPath("scrcpy"); err != nil {
					return cli.OfflineError("SCRCPY_NOT_FOUND", "scrcpy binary was not found in PATH.").
						WithRemediation("Install scrcpy (e.g. `brew install scrcpy`).")
				}
				client := adb.NewClient(app.Runner, serial)
				_, dev, err := client.ResolveClient(ctx)
				if err != nil {
					return err
				}
				serial = dev.Serial
				devInfo = adb.ToDeviceInfo(dev, "")
				app.SetLastDevice(devInfo)
			}

			scrcpyArgs, err := BuildScrcpyCameraArgs(serial, opts)
			if err != nil {
				return err
			}
			// Double-check safety invariant before ever invoking scrcpy.
			if err := ValidateScrcpyArgs(scrcpyArgs); err != nil {
				return err
			}

			res := CameraResult{
				Binary:          "scrcpy",
				Args:            scrcpyArgs,
				CommandLine:     "scrcpy " + strings.Join(scrcpyArgs, " "),
				NoAudioEnforced: true,
				DryRun:          app.Options.DryRun,
				FlipNote:        "Physical VST camera-id=0 is vertically inverted on Space Pro; apply 180° vertical flip in OBS.",
			}

			if !app.Options.DryRun {
				if ir, ok := app.Runner.(cli.InteractiveRunner); ok && !app.IsJSON() {
					if err := ir.RunAttached(ctx, app.In, app.Out, app.ErrOut, "scrcpy", scrcpyArgs...); err != nil {
						return cli.RuntimeError("SCRCPY_FAILED", fmt.Sprintf("scrcpy exited with error: %v", err), err)
					}
				} else {
					out, err := app.Runner.Run(ctx, "scrcpy", scrcpyArgs...)
					if err != nil {
						return cli.RuntimeError("SCRCPY_FAILED", fmt.Sprintf("scrcpy failed: %s", strings.TrimSpace(out.Stderr)), err)
					}
				}
				res.Executed = true
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Space Pro VST Camera (scrcpy)", color)
				cli.PrintKV(w, "Audio Guard", cli.Badge("OK", color)+" --no-audio enforced")
				cli.PrintKV(w, "Command", app.Redact(res.CommandLine))
				if res.DryRun {
					cli.PrintKV(w, "Mode", "dry-run (not executed)")
				}
				cli.PrintHint(w, res.FlipNote, color)
			})
		},
	}

	cmd.Flags().StringVar(&opts.CameraID, "camera-id", "0", "Android camera ID (0 = VST physical camera)")
	cmd.Flags().StringVar(&opts.CameraSize, "camera-size", "1920x1080", "Camera capture resolution WxH")
	cmd.Flags().IntVar(&opts.CameraFPS, "camera-fps", 30, "Camera capture frame rate")
	cmd.Flags().StringVar(&opts.WindowTitle, "window-title", "PICO Space Pro VST Camera", "scrcpy window title")
	cmd.Flags().StringSliceVar(&opts.ExtraArgs, "extra-arg", nil, "Additional safe scrcpy flags (audio flags are blocked)")
	cli.AnnotateMutating(cmd, false)
	cli.AnnotateNoMCP(cmd)
	return cmd
}

var reResolution = regexp.MustCompile(`^[1-9][0-9]{1,4}x[1-9][0-9]{1,4}$`)

// SpatialShotResult is returned by `spacepro cast spatial-shot`.
type SpatialShotResult struct {
	Mode        string   `json:"mode"`    // shot | stream
	Backend     string   `json:"backend"` // pico-cli | spatial-cast | adb
	Binary      string   `json:"binary"`
	Args        []string `json:"args"`
	CommandLine string   `json:"command_line"`
	Size        string   `json:"size"`
	OutPath     string   `json:"out_path,omitempty"`
	StreamURL   string   `json:"stream_url,omitempty"`
	DryRun      bool     `json:"dry_run"`
	Executed    bool     `json:"executed"`
	Output      string   `json:"output,omitempty"`
}

func newSpatialShotCmd(app *cli.App) *cobra.Command {
	var (
		outPath string
		size    string
		mode    string
		backend string
		bind    string
		port    int
	)

	cmd := &cobra.Command{
		Use:   "spatial-shot",
		Short: "Capture a spatial screenshot via pico-cli capture --spatial or run spatial-cast MJPEG server",
		RunE: func(cmd *cobra.Command, args []string) error {
			mode = strings.ToLower(strings.TrimSpace(mode))
			backend = strings.ToLower(strings.TrimSpace(backend))
			if mode != "shot" && mode != "stream" {
				return cli.ValidationError("INVALID_MODE", fmt.Sprintf("Unsupported --mode %q (expected shot or stream).", mode))
			}
			if backend != "auto" && backend != "pico-cli" && backend != "spatial-cast" && backend != "adb" {
				return cli.ValidationError("INVALID_BACKEND", fmt.Sprintf("Unsupported --backend %q (expected auto|pico-cli|spatial-cast|adb).", backend))
			}
			if !reResolution.MatchString(size) {
				return cli.ValidationError("INVALID_SIZE", fmt.Sprintf("Invalid --size %q (expected WxH like 1920x1080).", size))
			}
			if port <= 0 || port > 65535 {
				return cli.ValidationError("INVALID_PORT", "Invalid --port (expected 1..65535).")
			}

			ctx := cmd.Context()
			serial := app.DeviceSerial()
			var devInfo *cli.DeviceInfo
			if !app.Options.DryRun {
				client := adb.NewClient(app.Runner, serial)
				if _, dev, err := client.ResolveClient(ctx); err == nil {
					serial = dev.Serial
					devInfo = adb.ToDeviceInfo(dev, "")
					app.SetLastDevice(devInfo)
				} else if backend == "adb" {
					return err
				}
			}

			chosenBackend := backend
			if chosenBackend == "auto" {
				if mode == "stream" {
					chosenBackend = "spatial-cast"
				} else if _, err := app.Runner.LookPath("pico-cli"); err == nil {
					chosenBackend = "pico-cli"
				} else if _, err := app.Runner.LookPath("spatial-cast"); err == nil {
					chosenBackend = "spatial-cast"
				} else {
					chosenBackend = "adb"
				}
			}

			var (
				bin     string
				cmdArgs []string
			)

			res := SpatialShotResult{
				Mode:    mode,
				Backend: chosenBackend,
				Size:    size,
				DryRun:  app.Options.DryRun,
			}

			switch chosenBackend {
			case "pico-cli":
				bin = "pico-cli"
				if !app.Options.DryRun {
					if _, err := app.Runner.LookPath(bin); err != nil {
						return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
							WithRemediation("Install via `npm install -g @picoxr/pico-cli` or use `--backend spatial-cast` / `--backend adb`.")
					}
				}
				if outPath == "" {
					outPath = "spatial-shot.png"
				}
				cmdArgs = []string{"capture", "screenshot", "--spatial", "--size", size, "--out", outPath}
				if serial != "" {
					cmdArgs = append(cmdArgs, "--device", serial)
				}
				res.OutPath = outPath

			case "spatial-cast":
				bin = resolveSpatialCastBinary(app.Runner)
				if bin == "" {
					if app.Options.DryRun {
						bin = "spatial-cast"
					} else {
						return cli.OfflineError("SPATIAL_CAST_NOT_FOUND", "spatial-cast binary not found in PATH or ./bin/spatial-cast.").
							WithRemediation("Build it via `make build-cast` or use `--backend pico-cli`.")
					}
				}
				cmdArgs = []string{"--size", size, "--bind", bind, "--port", strconv.Itoa(port)}
				if serial != "" {
					cmdArgs = append(cmdArgs, "--serial", serial)
				}
				res.StreamURL = fmt.Sprintf("http://%s:%d/stream.mjpg", bind, port)

			case "adb":
				bin = "adb"
				if outPath == "" {
					outPath = "spatial-shot.jpg"
				}
				if serial != "" {
					cmdArgs = append(cmdArgs, "-s", serial)
				}
				cmdArgs = append(cmdArgs, "exec-out", "screencap", "--spatial", "--size", size, "-j")
				res.OutPath = outPath
			}

			res.Binary = bin
			res.Args = cmdArgs
			res.CommandLine = bin + " " + strings.Join(cmdArgs, " ")

			if !app.Options.DryRun {
				if chosenBackend == "spatial-cast" {
					if ir, ok := app.Runner.(cli.InteractiveRunner); ok && !app.IsJSON() {
						if err := ir.RunAttached(ctx, app.In, app.Out, app.ErrOut, bin, cmdArgs...); err != nil {
							return cli.RuntimeError("SPATIAL_CAST_FAILED", fmt.Sprintf("spatial-cast exited with error: %v", err), err)
						}
					} else {
						out, err := app.Runner.Run(ctx, bin, cmdArgs...)
						if err != nil {
							return cli.RuntimeError("SPATIAL_CAST_FAILED", fmt.Sprintf("spatial-cast failed: %s", strings.TrimSpace(out.Stderr)), err)
						}
						res.Output = strings.TrimSpace(out.Stdout)
					}
				} else if chosenBackend == "adb" {
					out, err := app.Runner.Run(ctx, bin, cmdArgs...)
					if err != nil {
						return cli.RuntimeError("SCREENCAP_FAILED", fmt.Sprintf("adb spatial screencap failed: %s", strings.TrimSpace(out.Stderr)), err)
					}
					if err := os.WriteFile(outPath, []byte(out.Stdout), 0o644); err != nil {
						return cli.RuntimeError("WRITE_SHOT_FAILED", fmt.Sprintf("Failed to write spatial shot to %s: %v", outPath, err), err)
					}
					res.Output = fmt.Sprintf("wrote %d bytes to %s", len(out.Stdout), outPath)
				} else {
					out, err := app.Runner.Run(ctx, bin, cmdArgs...)
					if err != nil {
						return cli.RuntimeError("PICO_CAPTURE_FAILED", fmt.Sprintf("pico-cli capture failed: %s", strings.TrimSpace(out.Stderr)), err)
					}
					res.Output = strings.TrimSpace(out.Stdout)
				}
				res.Executed = true
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Space Pro Spatial Capture", color)
				cli.PrintKV(w, "Mode / Backend", fmt.Sprintf("%s (%s)", res.Mode, res.Backend))
				cli.PrintKV(w, "Resolution", res.Size)
				if res.OutPath != "" {
					cli.PrintKV(w, "Output File", res.OutPath)
				}
				if res.StreamURL != "" {
					cli.PrintKV(w, "MJPEG Stream", res.StreamURL)
				}
				cli.PrintKV(w, "Command", app.Redact(res.CommandLine))
				if res.DryRun {
					cli.PrintKV(w, "Status", "dry-run (not executed)")
				} else if res.Output != "" {
					cli.PrintKV(w, "Output", res.Output)
				}
			})
		},
	}

	cmd.Flags().StringVar(&outPath, "out", "spatial-shot.png", "Destination file path for single spatial screenshot")
	cmd.Flags().StringVar(&size, "size", "1920x1080", "Capture resolution WxH")
	cmd.Flags().StringVar(&mode, "mode", "shot", "Capture mode: shot (single frame) or stream (spatial-cast MJPEG server)")
	cmd.Flags().StringVar(&backend, "backend", "auto", "Capture backend: auto|pico-cli|spatial-cast|adb")
	cmd.Flags().StringVar(&bind, "bind", "127.0.0.1", "Bind host for spatial-cast --mode stream")
	cmd.Flags().IntVar(&port, "port", defaultSpatialPort, "HTTP port for spatial-cast --mode stream")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func resolveSpatialCastBinary(runner cli.CommandRunner) string {
	if p, err := runner.LookPath("spatial-cast"); err == nil && p != "" {
		return p
	}
	for _, candidate := range []string{"./bin/spatial-cast", "bin/spatial-cast"} {
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate
		}
	}
	return ""
}

// DoctorCheck represents a single OBS doctor diagnostic check.
type DoctorCheck struct {
	Name        string `json:"name"`
	Status      string `json:"status"` // ok | warn | conflict | info
	Summary     string `json:"summary"`
	Remediation string `json:"remediation,omitempty"`
}

// OBSDoctorReport is returned by `spacepro cast obs-doctor`.
type OBSDoctorReport struct {
	Status                string        `json:"status"` // ok | warn | conflict
	OBSConfigDir          string        `json:"obs_config_dir,omitempty"`
	OBSVersion            string        `json:"obs_version,omitempty"`
	OBSRunning            bool          `json:"obs_running"`
	SentinelLocks         []string      `json:"sentinel_locks,omitempty"`
	LocalNetworkTarget    string        `json:"local_network_target,omitempty"`
	LocalNetworkReachable *bool         `json:"local_network_reachable,omitempty"`
	PDCRunning            bool          `json:"pdc_running"`
	PICOConnectRunning    bool          `json:"pico_connect_running"`
	HeadsetPSServerActive bool          `json:"headset_ps_server_active"`
	MutexConflict         bool          `json:"mutex_conflict"`
	SetVideoSettingsGuard string        `json:"set_video_settings_guard"`
	Checks                []DoctorCheck `json:"checks"`
}

var rePlistVersion = regexp.MustCompile(`(?s)<key>CFBundleShortVersionString</key>\s*<string>([^<]+)</string>`)

func newOBSDoctorCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		host       string
		remotePort int
		strict     bool
	)

	cmd := &cobra.Command{
		Use:   "obs-doctor",
		Short: "Read-only diagnostics for OBS .sentinel locks, macOS Local Network, OBS 33.0.3 crash guard, and PDC vs PICO Connect conflict",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			obsDir := hooks.obsConfigDir()
			report := OBSDoctorReport{
				Status:                "ok",
				OBSConfigDir:          obsDir,
				SetVideoSettingsGuard: "ENFORCED: Never call obs-websocket SetVideoSettings on OBS 33.0.3 macOS (triggers Qt QBasicTimer::start crash). Edit profile basic.ini while OBS is closed.",
			}

			// 1. Check OBS .sentinel crash-recovery lock files.
			sentinelDir := filepath.Join(obsDir, ".sentinel")
			if entries, err := hooks.readDir(sentinelDir); err == nil {
				for _, e := range entries {
					if strings.HasPrefix(e.Name(), "run_") {
						report.SentinelLocks = append(report.SentinelLocks, e.Name())
					}
				}
			}

			// 2. Inspect host processes for OBS, PDC, and PICO Connect / ps_server.
			psOut := ""
			if res, err := app.Runner.Run(ctx, "ps", "-eo", "pid,comm,args"); err == nil {
				psOut = res.Stdout
			}
			lowerPS := strings.ToLower(psOut)
			report.OBSRunning = strings.Contains(lowerPS, "obs.app") || strings.Contains(lowerPS, "/obs ") || strings.Contains(lowerPS, "obs-studio")
			report.PDCRunning = strings.Contains(lowerPS, "pico developer center") || strings.Contains(lowerPS, "picodevelopercenter")
			report.PICOConnectRunning = strings.Contains(lowerPS, "pico connect") || strings.Contains(lowerPS, "ps_server")

			if len(report.SentinelLocks) > 0 && !report.OBSRunning {
				report.Checks = append(report.Checks, DoctorCheck{
					Name:        "obs_sentinel_locks",
					Status:      "conflict",
					Summary:     fmt.Sprintf("Stale OBS .sentinel lock(s) found while OBS is not running: %s", strings.Join(report.SentinelLocks, ", ")),
					Remediation: fmt.Sprintf("Remove stale files under %s before launching OBS (OBS 33.0.3 ignores --disable-shutdown-check).", sentinelDir),
				})
				report.Status = "conflict"
			} else if len(report.SentinelLocks) > 0 && report.OBSRunning {
				report.Checks = append(report.Checks, DoctorCheck{
					Name:    "obs_sentinel_locks",
					Status:  "ok",
					Summary: fmt.Sprintf("OBS is running with active sentinel lock(s): %s", strings.Join(report.SentinelLocks, ", ")),
				})
			} else {
				report.Checks = append(report.Checks, DoctorCheck{
					Name:    "obs_sentinel_locks",
					Status:  "ok",
					Summary: "No stale OBS .sentinel/run_* lock files found.",
				})
			}

			// 3. Check OBS version & 33.0.3 SetVideoSettings Qt crash guard.
			if rawPlist, err := hooks.readFile("/Applications/OBS.app/Contents/Info.plist"); err == nil {
				if m := rePlistVersion.FindSubmatch(rawPlist); len(m) == 2 {
					report.OBSVersion = strings.TrimSpace(string(m[1]))
				}
			}
			obsVerSummary := "OBS SetVideoSettings crash guard active (never call obs-websocket SetVideoSettings)."
			obsVerStatus := "ok"
			if report.OBSVersion != "" {
				obsVerSummary = fmt.Sprintf("OBS %s detected — SetVideoSettings over obs-websocket is blocked to avoid macOS Qt QBasicTimer::start crash.", report.OBSVersion)
				if strings.HasPrefix(report.OBSVersion, "33.0.") {
					obsVerStatus = "warn"
				}
			}
			report.Checks = append(report.Checks, DoctorCheck{
				Name:        "obs_33_set_video_settings_guard",
				Status:      obsVerStatus,
				Summary:     obsVerSummary,
				Remediation: "Edit OBS profile basic.ini while OBS is closed to change canvas/output resolution (3840x2160 @ 30fps).",
			})
			if obsVerStatus == "warn" && report.Status == "ok" {
				report.Status = "warn"
			}

			// 4. Inspect ADB headset for Wi-Fi IP and ps_server process.
			var devInfo *cli.DeviceInfo
			targetHost := strings.TrimSpace(host)
			client := adb.NewClient(app.Runner, app.DeviceSerial())
			if pinned, dev, err := client.ResolveClient(ctx); err == nil {
				ws, _ := pinned.WiFiStatus(ctx)
				devInfo = adb.ToDeviceInfo(dev, ws.IPv4)
				app.SetLastDevice(devInfo)
				if targetHost == "" {
					targetHost = ws.IPv4
				}
				if hps, herr := pinned.Shell(ctx, `ps -A -o pid,name 2>/dev/null || true`); herr == nil {
					if strings.Contains(hps, "ps_server") || strings.Contains(hps, "picostreamassistant") {
						report.HeadsetPSServerActive = true
					}
				}
			}

			// 5. macOS Local Network reachability probe for Wi-Fi :3342.
			if targetHost != "" {
				addr := net.JoinHostPort(targetHost, strconv.Itoa(remotePort))
				report.LocalNetworkTarget = addr
				if err := hooks.dialCheck(ctx, addr); err == nil {
					ok := true
					report.LocalNetworkReachable = &ok
					report.Checks = append(report.Checks, DoctorCheck{
						Name:    "macos_local_network_reachability",
						Status:  "ok",
						Summary: fmt.Sprintf("TCP reachability to headset PicoCast %s succeeded.", app.Redact(addr)),
					})
				} else {
					ok := false
					report.LocalNetworkReachable = &ok
					report.Checks = append(report.Checks, DoctorCheck{
						Name:        "macos_local_network_reachability",
						Status:      "warn",
						Summary:     fmt.Sprintf("Could not reach headset PicoCast %s (%v).", app.Redact(addr), err),
						Remediation: "Grant Local Network access to OBS Studio & terminal in System Settings -> Privacy & Security -> Local Network, or use USB `--transport usb`.",
					})
					if report.Status == "ok" {
						report.Status = "warn"
					}
				}
			} else {
				report.Checks = append(report.Checks, DoctorCheck{
					Name:        "macos_local_network_reachability",
					Status:      "info",
					Summary:     "Headset Wi-Fi IP not detected; skipped live TCP :3342 probe (pass --host <ip> or connect ADB).",
					Remediation: "Ensure OBS Studio has Local Network permission in macOS Privacy & Security before using Wi-Fi HTTP-FLV.",
				})
			}

			// 6. PDC vs PICO Connect (ps_server) mutex conflict detection.
			if report.PDCRunning && (report.PICOConnectRunning || report.HeadsetPSServerActive) {
				report.MutexConflict = true
				report.Status = "conflict"
				report.Checks = append(report.Checks, DoctorCheck{
					Name:        "pdc_vs_pico_connect_mutex",
					Status:      "conflict",
					Summary:     "PICO Developer Center (PDC) and PICO Connect (ps_server) are active simultaneously — streaming handles conflict.",
					Remediation: "Quit PDC before using PICO Connect virtual screens, OR stop PICO Connect/ps_server before using PDC cast/streaming.",
				})
			} else {
				summary := "No PDC vs PICO Connect (ps_server) mutex conflict detected."
				if report.HeadsetPSServerActive || report.PICOConnectRunning {
					summary += " (PICO Connect active — keep PDC cast/takeover closed.)"
				}
				report.Checks = append(report.Checks, DoctorCheck{
					Name:    "pdc_vs_pico_connect_mutex",
					Status:  "ok",
					Summary: summary,
				})
			}

			if strict && report.Status == "conflict" {
				return cli.ConflictError(
					"OBS_CAST_CONFLICT",
					"OBS doctor detected a streaming/lock conflict (see checks for stale .sentinel lock or PDC vs PICO Connect ps_server mutex).",
					"Resolve stale OBS .sentinel locks or close either PDC or PICO Connect before retrying.",
					"spacepro cast obs-doctor --json",
				)
			}

			return app.WriteResult(cmd, devInfo, report, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "OBS & Cast Doctor (Read-Only)", color)
				cli.PrintKV(w, "Overall Status", cli.Badge(report.Status, color))
				if report.OBSVersion != "" {
					cli.PrintKV(w, "OBS Version", report.OBSVersion)
				}
				cli.PrintKV(w, "SetVideoSettings", "BLOCKED (macOS OBS 33.0.3 Qt crash guard)")
				fmt.Fprintln(w)
				rows := make([][]string, 0, len(report.Checks))
				for _, c := range report.Checks {
					rows = append(rows, []string{cli.Badge(c.Status, color), c.Name, c.Summary})
				}
				cli.PrintTable(w, []string{"STATUS", "CHECK", "SUMMARY"}, rows)
				for _, c := range report.Checks {
					if c.Remediation != "" && (c.Status == "warn" || c.Status == "conflict") {
						cli.PrintHint(w, c.Name+": "+c.Remediation, color)
					}
				}
			})
		},
	}

	cmd.Flags().StringVar(&host, "host", "", "Optional headset LAN IP/host to probe TCP :3342 reachability")
	cmd.Flags().IntVar(&remotePort, "remote-port", defaultCastRemotePort, "Headset PicoCast port to probe")
	cmd.Flags().BoolVar(&strict, "strict", false, "Return exit code 5 (Conflict) if stale .sentinel locks or PDC/PICO Connect conflict are detected")
	cli.AnnotateReadOnly(cmd)
	return cmd
}
