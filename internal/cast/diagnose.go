package cast

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Diagnose schema / stage identifiers (stable machine contract).
const (
	DiagnoseSchemaVersion = "cast-diagnose/v1"

	StageLoopbackForward  = "loopback_forward"
	StageForwardHealth    = "forward_health"
	StageWakeBusinessCode = "wake_business_code"
	StageCastPage         = "cast_page"
	StageMediaGet         = "media_get"
	StageFLVTags          = "flv_tags"
	StageSampleDecode     = "sample_decode"

	VerdictOK                 = "ok"
	VerdictWakeOKMedia404     = "wake_ok_media_404"
	VerdictSingleSlotBusy     = "single_slot_busy"
	VerdictPDCConnectConflict = "pdc_connect_conflict"
	VerdictWiFi24GBottleneck  = "wifi_24g_bottleneck"
	VerdictForwardMissing     = "forward_missing"
	VerdictFLVStall           = "flv_stall"
	VerdictWakeBusinessError  = "wake_business_error"
)

const (
	diagnoseMediaProbeBytes = 2 << 20
	diagnoseHTTPTimeout     = 6 * time.Second
	diagnoseMediaTimeout    = 5 * time.Second
	diagnoseDialTimeout     = 2 * time.Second
)

// DiagnoseStage is one ordered probe in the cast link chain.
type DiagnoseStage struct {
	ID       string         `json:"id"`
	Status   string         `json:"status"` // ok | fail | warn | skipped | error
	Evidence string         `json:"evidence"`
	Detail   map[string]any `json:"detail,omitempty"`
}

// Remediation is one actionable follow-up with a risk label.
type Remediation struct {
	Code    string `json:"code"`
	Command string `json:"command"`
	Risk    string `json:"risk"` // safe | modify | high_risk
}

// MutexConflictInfo summarizes the PDC vs PICO Connect single-writer conflict.
type MutexConflictInfo struct {
	PDCRunning         bool   `json:"pdc_running"`
	PICOConnectRunning bool   `json:"pico_connect_running"`
	HeadsetPSServer    bool   `json:"headset_ps_server_active"`
	Conflict           bool   `json:"mutex_conflict"`
	Evidence           string `json:"evidence,omitempty"`
}

// DiagnoseReport is the `spacepro cast diagnose` data payload.
type DiagnoseReport struct {
	SchemaVersion string             `json:"schema_version"`
	StartedAt     time.Time          `json:"started_at"`
	DurationSec   int                `json:"duration_sec"`
	Transport     string             `json:"transport"`
	Target        string             `json:"target,omitempty"`
	BaseURL       string             `json:"base_url,omitempty"`
	Stages        []DiagnoseStage    `json:"stages"`
	VerdictCode   string             `json:"verdict_code"`
	Remediation   []Remediation      `json:"remediation"`
	PitRefs       []string           `json:"pit_refs"`
	Conflict      *MutexConflictInfo `json:"conflict,omitempty"`
	ToolVersions  ToolVersions       `json:"tool_versions,omitempty"`
}

// DiagnoseOptions configures one diagnosis run.
type DiagnoseOptions struct {
	Transport   string // usb | wifi
	LocalPort   int
	RemotePort  int
	Host        string
	DurationSec int
	Serial      string
	// BaseURL overrides transport resolution (used by offline tests and
	// advanced loopback probes such as httptest fixtures).
	BaseURL string
}

// SampleDecodeResult is the bounded ffmpeg decode sampling of the media URL.
type SampleDecodeResult struct {
	Frames      int    `json:"frames"`
	DurationSec int    `json:"duration_sec"`
	FFmpegFound bool   `json:"ffmpeg_found"`
	Evidence    string `json:"evidence"`
}

// DiagnoseDeps wires injectable probes for offline table tests.
type DiagnoseDeps struct {
	Runner          cli.CommandRunner
	HTTPClient      *http.Client
	DialCheck       func(ctx context.Context, addr string) error
	Now             func() time.Time
	SpaceProVersion string
	SampleDecode    func(ctx context.Context, mediaURL string, durationSec int) (SampleDecodeResult, error)
}

// Pitfall references grounding the verdict codes in the repo field notes.
var (
	pitRefWakeMedia404 = []string{
		"docs/DEVELOPER_FIELD_NOTES.md#投屏返回-http-200obs-仍然只有静帧",
		"docs/PITFALLS_AND_HARDWARE_BUGS.md (PicoCast :3342 /test.flv?abr_pts=-800)",
	}
	pitRefSingleSlot = []string{
		"docs/DEVICE_ACCEPTANCE_SPEC.md#43-队列规则单一写入者",
		"docs/PITFALLS_AND_HARDWARE_BUGS.md (FLV 断流与单槽占用)",
	}
	pitRefConflict = []string{
		"docs/PITFALLS_AND_HARDWARE_BUGS.md §1.1/§3.5 (PDC 与 PICO Connect ps_server 互斥)",
		"skills/spacepro/SKILL.md (never run PDC cast takeover concurrently with PICO Connect)",
	}
	pitRefWiFi24 = []string{
		"docs/PITFALLS_AND_HARDWARE_BUGS.md §2.5 (2.4GHz/DFS/AWDL 周期卡顿)",
		"docs/WIRELESS_AND_NETWORKING.md (4K HTTP-FLV 需 5/6GHz)",
	}
	pitRefForward = []string{
		"docs/PITFALLS_AND_HARDWARE_BUGS.md §2.1 (UsbFfs / adb forward)",
		"docs/DEVICE_ACCEPTANCE_SPEC.md (USB forward tcp:13342 -> tcp:3342)",
	}
	pitRefFLVStall = []string{
		"docs/CAST_SAMPLE_CHECK.md (real picture changes vs nominal fps)",
		"docs/DEVELOPER_FIELD_NOTES.md#画面有多少张真正发生了变化",
	}
)

func newDiagnoseCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		transport   string
		localPort   int
		remotePort  int
		host        string
		durationSec int
	)

	cmd := &cobra.Command{
		Use:   "diagnose",
		Short: "One-hop diagnosis of the cast chain: adb forward, TCP health, wake business code, /cast page, media GET, FLV tags, sample decode",
		Example: "  spacepro cast diagnose --transport usb --local-port 13342 --duration-sec 5 --json\n" +
			"  spacepro cast diagnose --transport wifi --host 203.0.113.10 --remote-port 3342 --json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			transport = strings.ToLower(strings.TrimSpace(transport))
			if transport != "usb" && transport != "wifi" {
				return cli.ValidationError("INVALID_TRANSPORT", fmt.Sprintf("Unsupported --transport %q (expected usb or wifi).", transport)).
					WithRemediation("Pass --transport usb or --transport wifi.")
			}
			if localPort <= 0 || localPort > 65535 || remotePort <= 0 || remotePort > 65535 {
				return cli.ValidationError("INVALID_PORT", "Ports must be between 1 and 65535.")
			}
			if durationSec < 1 || durationSec > 120 {
				return cli.ValidationError("CAST_DIAGNOSE_DURATION", "--duration-sec must be between 1 and 120 seconds.")
			}
			opts := DiagnoseOptions{
				Transport:   transport,
				LocalPort:   localPort,
				RemotePort:  remotePort,
				Host:        strings.TrimSpace(host),
				DurationSec: durationSec,
				Serial:      app.DeviceSerial(),
			}
			var (
				rep *DiagnoseReport
				err error
			)
			if hooks.RunDiagnose != nil {
				rep, err = hooks.RunDiagnose(cmd.Context(), opts)
			} else {
				rep, err = RunDiagnose(cmd.Context(), opts, DiagnoseDeps{
					Runner:          app.Runner,
					HTTPClient:      hooks.httpClient(),
					DialCheck:       hooks.dialCheck,
					Now:             hooks.Now,
					SpaceProVersion: app.Version,
				})
			}
			if err != nil {
				return err
			}

			render := func(w io.Writer, color bool) { renderDiagnoseHuman(w, color, rep, app.Redact) }
			if rep.VerdictCode == VerdictOK {
				return app.WriteResult(cmd, nil, rep, render)
			}
			if rep.VerdictCode == VerdictPDCConnectConflict {
				return app.WriteFailedResult(cmd, nil, rep,
					cli.ConflictError("CAST_PDC_CONNECT_CONFLICT",
						"cast diagnose found a PDC vs PICO Connect (ps_server) mutex conflict; the single cast slot is contested.",
						"Quit PDC or PICO Connect/ps_server, then re-run `spacepro cast diagnose --json`.",
						"spacepro cast obs-doctor --strict --json"),
					render)
			}
			return app.WriteFailedResult(cmd, nil, rep,
				cli.RuntimeError("CAST_DIAGNOSE_FAILED",
					fmt.Sprintf("cast diagnose verdict_code=%s; see stages and remediation.", rep.VerdictCode), nil),
				render)
		},
	}

	cmd.Flags().StringVar(&transport, "transport", "usb", "Cast transport to diagnose: usb or wifi")
	cmd.Flags().IntVar(&localPort, "local-port", defaultCastLocalPort, "Local TCP port of the USB adb forward")
	cmd.Flags().IntVar(&remotePort, "remote-port", defaultCastRemotePort, "Headset PicoCast HTTP port")
	cmd.Flags().StringVar(&host, "host", "", "Headset LAN host/IP for --transport wifi (auto-detected via ADB if omitted)")
	cmd.Flags().IntVar(&durationSec, "duration-sec", 5, "Seconds of ffmpeg sample decode for the final stage (1..120)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// RunDiagnose executes the seven-stage one-hop diagnosis and decides the
// stable verdict_code plus remediation.
func RunDiagnose(ctx context.Context, opts DiagnoseOptions, deps DiagnoseDeps) (*DiagnoseReport, error) {
	if opts.Transport != "usb" && opts.Transport != "wifi" {
		return nil, cli.ValidationError("INVALID_TRANSPORT", "transport must be usb or wifi.")
	}
	if opts.LocalPort <= 0 || opts.RemotePort <= 0 {
		return nil, cli.ValidationError("INVALID_PORT", "ports must be positive.")
	}
	now := deps.Now
	if now == nil {
		now = time.Now
	}
	runner := deps.Runner
	if runner == nil {
		runner = cli.OSRunner{}
	}
	httpClient := deps.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: diagnoseHTTPTimeout}
	}
	dial := deps.DialCheck
	if dial == nil {
		d := net.Dialer{Timeout: diagnoseDialTimeout}
		dial = func(c context.Context, addr string) error {
			conn, err := d.DialContext(c, "tcp", addr)
			if err != nil {
				return err
			}
			_ = conn.Close()
			return nil
		}
	}
	sampleDecode := deps.SampleDecode
	if sampleDecode == nil {
		sampleDecode = func(c context.Context, mediaURL string, dur int) (SampleDecodeResult, error) {
			return runFFmpegSampleDecode(c, runner, mediaURL, dur)
		}
	}

	rep := &DiagnoseReport{
		SchemaVersion: DiagnoseSchemaVersion,
		StartedAt:     now().UTC(),
		DurationSec:   opts.DurationSec,
		Transport:     opts.Transport,
		Stages:        []DiagnoseStage{},
		Remediation:   []Remediation{},
		PitRefs:       []string{},
	}

	// Resolve the HTTP base URL and the dial address.
	baseURL, dialAddr, wifi := resolveDiagnoseTarget(ctx, opts, runner, rep)
	rep.BaseURL = baseURL
	rep.Target = dialAddr

	// Cross-cutting mutex conflict probe (exit 5 class).
	conflict := detectCastMutexConflict(ctx, runner, opts.Serial)
	rep.Conflict = conflict

	// Stage 1: loopback adb forward (USB only).
	forwardRuleFound := false
	if opts.BaseURL != "" {
		rep.Stages = append(rep.Stages, DiagnoseStage{
			ID: StageLoopbackForward, Status: "skipped",
			Evidence: "BaseURL override in use; adb forward stage bypassed.",
		})
	} else if opts.Transport == "wifi" {
		rep.Stages = append(rep.Stages, DiagnoseStage{
			ID: StageLoopbackForward, Status: "skipped",
			Evidence: "Wi-Fi transport reaches the headset LAN address directly; no `adb forward` loopback is used.",
			Detail:   map[string]any{"wifi_band": wifi.Band, "frequency_mhz": wifi.FrequencyMHz, "link_speed_mbps": wifi.LinkSpeedMbps},
		})
	} else {
		client := adb.NewClient(runner, opts.Serial)
		lines, ferr := client.ForwardList(ctx)
		if ferr != nil {
			rep.Stages = append(rep.Stages, DiagnoseStage{
				ID: StageLoopbackForward, Status: "error",
				Evidence: "`adb forward --list` failed: " + truncate(ferr.Error(), 300),
			})
		} else {
			localSpec := fmt.Sprintf("tcp:%d", opts.LocalPort)
			remoteSpec := fmt.Sprintf("tcp:%d", opts.RemotePort)
			for _, line := range lines {
				if strings.Contains(line, localSpec) && strings.Contains(line, remoteSpec) {
					forwardRuleFound = true
					break
				}
			}
			if forwardRuleFound {
				rep.Stages = append(rep.Stages, DiagnoseStage{
					ID: StageLoopbackForward, Status: "ok",
					Evidence: fmt.Sprintf("adb forward rule present: %s -> %s", localSpec, remoteSpec),
					Detail:   map[string]any{"rule": localSpec + " -> " + remoteSpec},
				})
			} else {
				rep.Stages = append(rep.Stages, DiagnoseStage{
					ID: StageLoopbackForward, Status: "fail",
					Evidence: fmt.Sprintf("No adb forward rule matching %s -> %s in `adb forward --list` (%d line(s)).", localSpec, remoteSpec, len(lines)),
					Detail:   map[string]any{"forward_lines": lines},
				})
			}
		}
	}

	// Stage 2: TCP health to the local forward / LAN endpoint.
	healthOK := false
	if dialAddr == "" {
		rep.Stages = append(rep.Stages, DiagnoseStage{
			ID: StageForwardHealth, Status: "error",
			Evidence: "Could not resolve a target address (no host and no ADB Wi-Fi IP).",
		})
	} else if err := dial(ctx, dialAddr); err != nil {
		rep.Stages = append(rep.Stages, DiagnoseStage{
			ID: StageForwardHealth, Status: "fail",
			Evidence: fmt.Sprintf("TCP dial %s failed: %v", dialAddr, err),
		})
	} else {
		healthOK = true
		rep.Stages = append(rep.Stages, DiagnoseStage{
			ID: StageForwardHealth, Status: "ok",
			Evidence: fmt.Sprintf("TCP connect to %s succeeded (PicoCast port accepting).", dialAddr),
		})
	}

	// Stage 3: wake business code.
	wakeStatus, businessCode, wakeOK := probeWakeBusinessCode(ctx, httpClient, baseURL)
	rep.Stages = append(rep.Stages, wakeStage(wakeStatus, businessCode, wakeOK))

	// Stage 4: /cast page.
	pageStatus, pageBytes, pageMarker := probeCastPage(ctx, httpClient, baseURL)
	pageStatusKind := "ok"
	if pageStatus < 200 || pageStatus >= 400 {
		pageStatusKind = "warn"
	}
	rep.Stages = append(rep.Stages, DiagnoseStage{
		ID: StageCastPage, Status: pageStatusKind,
		Evidence: fmt.Sprintf("GET /cast -> HTTP %d, %d bytes, cast-marker=%v", pageStatus, pageBytes, pageMarker),
		Detail:   map[string]any{"http_status": pageStatus, "bytes": pageBytes, "cast_marker": pageMarker},
	})

	// Stage 5+6: media GET and FLV tag scan share one bounded response.
	mediaURL := baseURL + "/test.flv?abr_pts=-800"
	mediaStatus, scan, mediaBodyErr := probeMediaAndFLV(ctx, httpClient, mediaURL)
	mediaStage := DiagnoseStage{ID: StageMediaGet}
	if mediaBodyErr != nil && mediaStatus == 0 {
		mediaStage.Status = "fail"
		mediaStage.Evidence = "GET " + mediaURL + " request failed: " + truncate(mediaBodyErr.Error(), 300)
	} else {
		mediaStage.Detail = map[string]any{"http_status": mediaStatus, "bytes_read": scan.BytesRead}
		if mediaStatus >= 200 && mediaStatus < 300 {
			mediaStage.Status = "ok"
			mediaStage.Evidence = fmt.Sprintf("GET /test.flv?abr_pts=-800 -> HTTP %d; read %d bytes", mediaStatus, scan.BytesRead)
		} else {
			mediaStage.Status = "fail"
			mediaStage.Evidence = fmt.Sprintf("GET /test.flv?abr_pts=-800 -> HTTP %d (media path not served)", mediaStatus)
		}
	}
	rep.Stages = append(rep.Stages, mediaStage)

	flvStage := DiagnoseStage{ID: StageFLVTags}
	if mediaStatus >= 200 && mediaStatus < 300 {
		flvStage.Detail = map[string]any{
			"valid_header":      scan.ValidHeader,
			"status":            scan.Status,
			"tags":              scan.Tags,
			"video_tags":        scan.VideoTags,
			"coded_video_tags":  scan.CodedVideoTags,
			"first_video_codec": scan.FirstVideoCodec,
		}
		switch scan.Status {
		case "video_packet":
			flvStage.Status = "ok"
			flvStage.Evidence = fmt.Sprintf("FLV header valid; %d tag(s), %d video tag(s), %d coded video tag(s) (%s)",
				scan.Tags, scan.VideoTags, scan.CodedVideoTags, scan.FirstVideoCodec)
		case "not_flv", "invalid_flv":
			flvStage.Status = "fail"
			flvStage.Evidence = "Media response is not a valid FLV stream: " + scan.Status
		default:
			flvStage.Status = "fail"
			flvStage.Evidence = fmt.Sprintf("No complete coded video tag within %d bytes (scan status=%s, tags=%d, video=%d).",
				diagnoseMediaProbeBytes, scan.Status, scan.Tags, scan.VideoTags)
		}
	} else {
		flvStage.Status = "skipped"
		flvStage.Evidence = "Media GET did not return 2xx; FLV tag scan skipped."
	}
	rep.Stages = append(rep.Stages, flvStage)

	// Stage 7: bounded ffmpeg sample decode.
	decodeStage := DiagnoseStage{ID: StageSampleDecode}
	if mediaStatus >= 200 && mediaStatus < 300 && scan.CodedVideoTags > 0 {
		sr, derr := sampleDecode(ctx, mediaURL, opts.DurationSec)
		if derr != nil {
			decodeStage.Status = "error"
			decodeStage.Evidence = "sample decode failed: " + truncate(derr.Error(), 300)
		} else {
			decodeStage.Detail = map[string]any{"frames": sr.Frames, "ffmpeg_found": sr.FFmpegFound, "duration_sec": opts.DurationSec}
			decodeStage.Evidence = sr.Evidence
			if !sr.FFmpegFound {
				decodeStage.Status = "skipped"
			} else if sr.Frames > 0 {
				decodeStage.Status = "ok"
			} else {
				decodeStage.Status = "fail"
			}
		}
	} else {
		decodeStage.Status = "skipped"
		decodeStage.Evidence = "No coded FLV video tag; sample decode skipped."
	}
	rep.Stages = append(rep.Stages, decodeStage)

	// Verdict aggregation with a stable priority order.
	decideDiagnoseVerdict(rep, opts, conflict, forwardRuleFound, healthOK, wakeStatus, businessCode, wakeOK, mediaStatus, scan)

	rep.ToolVersions = ToolVersions{SpacePro: deps.SpaceProVersion}
	if v := toolVersion(ctx, runner, "ffmpeg"); v != "unknown" {
		rep.ToolVersions.FFmpeg = v
	}
	return rep, nil
}

func resolveDiagnoseTarget(ctx context.Context, opts DiagnoseOptions, runner cli.CommandRunner, rep *DiagnoseReport) (baseURL, dialAddr string, wifi adb.WiFiStatus) {
	if strings.TrimSpace(opts.BaseURL) != "" {
		base := strings.TrimRight(strings.TrimSpace(opts.BaseURL), "/")
		u, err := url.Parse(base)
		if err == nil && u.Host != "" {
			host := u.Hostname()
			port := u.Port()
			if port == "" {
				if u.Scheme == "https" {
					port = "443"
				} else {
					port = strconv.Itoa(opts.RemotePort)
				}
			}
			dialAddr = net.JoinHostPort(host, port)
		}
		return base, dialAddr, wifi
	}

	client := adb.NewClient(runner, opts.Serial)
	if opts.Transport == "usb" {
		baseURL = fmt.Sprintf("http://127.0.0.1:%d", opts.LocalPort)
		dialAddr = net.JoinHostPort("127.0.0.1", strconv.Itoa(opts.LocalPort))
		// Best-effort Wi-Fi metadata for evidence (2.4G warning only applies
		// to wifi transport; keep the call cheap and ignore failures).
		if ws, err := client.WiFiStatus(ctx); err == nil {
			wifi = ws
		}
		return baseURL, dialAddr, wifi
	}

	host := strings.TrimSpace(opts.Host)
	// Always sample Wi-Fi metadata best-effort: the 2.4GHz verdict needs the
	// band even when the operator pins --host explicitly.
	if ws, err := client.WiFiStatus(ctx); err == nil {
		wifi = ws
		if host == "" {
			host = strings.TrimSpace(ws.IPv4)
		}
	}
	if host == "" {
		// Last resort: dial the configured remote port on loopback so the
		// health stage fails clearly instead of resolving an empty address.
		host = "127.0.0.1"
	}
	baseURL = fmt.Sprintf("http://%s:%d", host, opts.RemotePort)
	dialAddr = net.JoinHostPort(host, strconv.Itoa(opts.RemotePort))
	return baseURL, dialAddr, wifi
}

func detectCastMutexConflict(ctx context.Context, runner cli.CommandRunner, serial string) *MutexConflictInfo {
	info := &MutexConflictInfo{}
	if res, err := runner.Run(ctx, "ps", "-eo", "pid,comm,args"); err == nil {
		low := strings.ToLower(res.Stdout)
		info.PDCRunning = strings.Contains(low, "pico developer center") || strings.Contains(low, "picodevelopercenter")
		info.PICOConnectRunning = strings.Contains(low, "pico connect") || strings.Contains(low, "ps_server")
	}
	client := adb.NewClient(runner, serial)
	if hps, err := client.Shell(ctx, `ps -A -o pid,name 2>/dev/null || true`); err == nil {
		if strings.Contains(hps, "ps_server") || strings.Contains(hps, "picostreamassistant") {
			info.HeadsetPSServer = true
		}
	}
	info.Conflict = info.PDCRunning && (info.PICOConnectRunning || info.HeadsetPSServer)
	if info.Conflict {
		info.Evidence = "Host ps shows PICO Developer Center together with PICO Connect/ps_server (or headset ps_server)."
	}
	return info
}

func probeWakeBusinessCode(ctx context.Context, client *http.Client, baseURL string) (httpStatus int, businessCode *int, ok bool) {
	bodyBytes, _ := json.Marshal(castInitiativePayload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/cast_initiative", bytes.NewReader(bodyBytes))
	if err != nil {
		return 0, nil, false
	}
	req.Header.Set("Content-Type", "application/json")
	cctx, cancel := context.WithTimeout(ctx, diagnoseHTTPTimeout)
	defer cancel()
	req = req.WithContext(cctx)
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, false
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	httpStatus = resp.StatusCode
	var parsed struct {
		Code *int `json:"code"`
	}
	if json.Unmarshal(raw, &parsed) == nil && parsed.Code != nil {
		businessCode = parsed.Code
	}
	ok = resp.StatusCode >= 200 && resp.StatusCode < 300
	return httpStatus, businessCode, ok
}

func wakeStage(httpStatus int, code *int, httpOK bool) DiagnoseStage {
	st := DiagnoseStage{ID: StageWakeBusinessCode, Detail: map[string]any{"http_status": httpStatus}}
	if code != nil {
		st.Detail["business_code"] = *code
	}
	switch {
	case httpStatus == 0:
		st.Status = "fail"
		st.Evidence = "POST /api/cast_initiative request failed (endpoint unreachable)."
	case !httpOK:
		st.Status = "fail"
		st.Evidence = fmt.Sprintf("POST /api/cast_initiative returned HTTP %d.", httpStatus)
	case code != nil && *code == 0:
		st.Status = "ok"
		st.Evidence = fmt.Sprintf("Wake HTTP %d and business code 0 (cast initiative accepted).", httpStatus)
	case code != nil:
		st.Status = "warn"
		st.Evidence = fmt.Sprintf("Wake HTTP %d but business code %d (non-zero; session state/busy signal).", httpStatus, *code)
	default:
		st.Status = "warn"
		st.Evidence = fmt.Sprintf("Wake HTTP %d but response carried no parseable business code.", httpStatus)
	}
	return st
}

func probeCastPage(ctx context.Context, client *http.Client, baseURL string) (status int, nbytes int64, marker bool) {
	cctx, cancel := context.WithTimeout(ctx, diagnoseHTTPTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, baseURL+"/cast", nil)
	if err != nil {
		return 0, 0, false
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, 0, false
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	return resp.StatusCode, int64(len(raw)), bytes.Contains(bytes.ToLower(raw), []byte("cast"))
}

func probeMediaAndFLV(ctx context.Context, client *http.Client, mediaURL string) (int, *FLVTagScan, error) {
	cctx, cancel := context.WithTimeout(ctx, diagnoseMediaTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, mediaURL, nil)
	if err != nil {
		return 0, &FLVTagScan{Status: "request_failed"}, err
	}
	req.Header.Set("Accept-Encoding", "identity")
	req.Close = true
	// Do not follow redirects: an idle media URL may redirect to a session page.
	one := &http.Client{
		Transport:     client.Transport,
		Timeout:       diagnoseMediaTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := one.Do(req)
	if err != nil {
		return 0, &FLVTagScan{Status: "request_failed"}, err
	}
	defer resp.Body.Close()
	scan, scanErr := ScanFLVTags(resp.Body, diagnoseMediaProbeBytes)
	if scanErr != nil {
		return resp.StatusCode, scan, scanErr
	}
	return resp.StatusCode, scan, nil
}

func runFFmpegSampleDecode(ctx context.Context, runner cli.CommandRunner, mediaURL string, durationSec int) (SampleDecodeResult, error) {
	res := SampleDecodeResult{DurationSec: durationSec}
	if _, err := runner.LookPath("ffmpeg"); err != nil {
		res.FFmpegFound = false
		res.Evidence = "ffmpeg not found in PATH; sample decode stage skipped."
		return res, nil
	}
	res.FFmpegFound = true
	args := []string{
		"-nostdin", "-v", "info",
		"-t", strconv.Itoa(durationSec),
		"-i", mediaURL,
		"-map", "0:v:0", "-an",
		"-f", "null", "-",
	}
	out, err := runner.Run(ctx, "ffmpeg", args...)
	stderr := strings.ReplaceAll(out.Stderr, "\r", "\n")
	frames := parseLastFrameCount(stderr)
	res.Frames = frames
	if err != nil && frames == 0 {
		res.Evidence = fmt.Sprintf("ffmpeg sample decode exited %d with 0 frames: %s", out.ExitCode, truncate(stderr, 300))
		return res, nil
	}
	res.Evidence = fmt.Sprintf("ffmpeg decoded %d video frame(s) in %ds sample window.", frames, durationSec)
	return res, nil
}

var reFFmpegFrame = regexp.MustCompile(`frame=\s*([0-9]+)`)

func parseLastFrameCount(log string) int {
	matches := reFFmpegFrame.FindAllStringSubmatch(log, -1)
	if len(matches) == 0 {
		return 0
	}
	n, _ := strconv.Atoi(matches[len(matches)-1][1])
	return n
}

// decideDiagnoseVerdict applies the incident-grounded priority mapping.
func decideDiagnoseVerdict(rep *DiagnoseReport, opts DiagnoseOptions, conflict *MutexConflictInfo,
	forwardRuleFound, healthOK bool, wakeStatus int, businessCode *int, wakeHTTPOK bool,
	mediaStatus int, scan *FLVTagScan) {

	// 1. Mutual-exclusion conflict wins with exit code 5.
	if conflict != nil && conflict.Conflict {
		rep.VerdictCode = VerdictPDCConnectConflict
		rep.Remediation = []Remediation{
			{Code: "obs_doctor_strict", Command: "spacepro cast obs-doctor --strict --json", Risk: "safe"},
			{Code: "resolve_mutex", Command: "Quit PICO Developer Center OR stop PICO Connect / ps_server, then re-run diagnose", Risk: "high_risk"},
		}
		rep.PitRefs = append([]string{}, pitRefConflict...)
		return
	}

	// 2. USB loopback/health missing.
	if opts.Transport == "usb" && (!forwardRuleFound || !healthOK) {
		rep.VerdictCode = VerdictForwardMissing
		rep.Remediation = []Remediation{
			{Code: "adb_forward", Command: fmt.Sprintf("spacepro cast flv-start --transport usb --local-port %d --remote-port %d --json", opts.LocalPort, opts.RemotePort), Risk: "modify"},
			{Code: "manual_forward", Command: fmt.Sprintf("adb forward tcp:%d tcp:%d", opts.LocalPort, opts.RemotePort), Risk: "modify"},
			{Code: "check_device", Command: "spacepro doctor --json", Risk: "safe"},
		}
		rep.PitRefs = append([]string{}, pitRefForward...)
		return
	}

	// 3. Wi-Fi 2.4GHz bottleneck (evidence from ADB Wi-Fi status).
	if opts.Transport == "wifi" {
		for _, st := range rep.Stages {
			if st.ID == StageLoopbackForward {
				if band, _ := st.Detail["wifi_band"].(string); band == "2.4GHz" {
					rep.VerdictCode = VerdictWiFi24GBottleneck
					rep.Remediation = []Remediation{
						{Code: "lock_5ghz", Command: "Move Space Pro to a 5GHz/6GHz SSID (avoid 2.4GHz band steering) and retry", Risk: "modify"},
						{Code: "wifi_cast", Command: fmt.Sprintf("spacepro cast flv-start --transport wifi --host %s --remote-port %d --json", opts.Host, opts.RemotePort), Risk: "modify"},
						{Code: "diagnose", Command: "spacepro cast diagnose --transport wifi --json", Risk: "safe"},
					}
					rep.PitRefs = append([]string{}, pitRefWiFi24...)
					return
				}
			}
		}
	}

	// 4. Wake business code: busy / non-zero session state.
	if wakeStatus == 0 || !wakeHTTPOK {
		// Health passed but wake is unreachable: treat as forward/service gap.
		rep.VerdictCode = VerdictForwardMissing
		rep.Remediation = []Remediation{
			{Code: "retry_wake", Command: "Re-enter the headset /cast page, tap 建立投屏 and complete the on-headset confirmation, then re-run diagnose", Risk: "safe"},
			{Code: "flv_start", Command: "spacepro cast flv-start --transport " + opts.Transport + " --json", Risk: "modify"},
		}
		rep.PitRefs = append([]string{}, pitRefForward...)
		return
	}
	if businessCode != nil && *businessCode != 0 {
		rep.VerdictCode = VerdictSingleSlotBusy
		rep.Remediation = []Remediation{
			{Code: "free_slot", Command: "Close other cast consumers (OBS media source, PDC takeover, PICO Connect virtual screens) and retry the /cast session", Risk: "modify"},
			{Code: "obs_doctor", Command: "spacepro cast obs-doctor --json", Risk: "safe"},
			{Code: "rediagnose", Command: "spacepro cast diagnose --transport " + opts.Transport + " --json", Risk: "safe"},
		}
		rep.PitRefs = append([]string{}, pitRefSingleSlot...)
		return
	}

	// 5. The 2026-12-04 incident: wake business code 0 but media path 404.
	if mediaStatus == 404 {
		rep.VerdictCode = VerdictWakeOKMedia404
		rep.Remediation = []Remediation{
			{Code: "reenter_cast_page", Command: "From the headset 投屏 entry open /cast, tap 建立投屏 and complete the system confirmation; the page only reports success after the player emits a play event", Risk: "safe"},
			{Code: "measure_media", Command: fmt.Sprintf("spacepro cast measure --source http://127.0.0.1:%d/test.flv?abr_pts=-800 --duration-sec 10 --json", opts.LocalPort), Risk: "safe"},
			{Code: "diagnose", Command: "spacepro cast diagnose --transport " + opts.Transport + " --json", Risk: "safe"},
		}
		rep.PitRefs = append([]string{}, pitRefWakeMedia404...)
		return
	}
	if mediaStatus >= 400 {
		rep.VerdictCode = VerdictWakeBusinessError
		rep.Remediation = []Remediation{
			{Code: "check_media_path", Command: "Verify the firmware media path (this build serves /test.flv?abr_pts=-800) and re-run after a fresh cast session", Risk: "safe"},
			{Code: "diagnose", Command: "spacepro cast diagnose --transport " + opts.Transport + " --json", Risk: "safe"},
		}
		rep.PitRefs = append([]string{}, pitRefWakeMedia404...)
		return
	}

	// 6. Media 200 but no coded video tags or zero decoded frames => stall.
	flvOK := scan != nil && scan.Status == "video_packet"
	decodeOK := true
	for _, st := range rep.Stages {
		if st.ID == StageSampleDecode && st.Status == "fail" {
			decodeOK = false
		}
	}
	if !flvOK || !decodeOK {
		rep.VerdictCode = VerdictFLVStall
		rep.Remediation = []Remediation{
			{Code: "measure", Command: fmt.Sprintf("spacepro cast measure --source http://127.0.0.1:%d/test.flv?abr_pts=-800 --duration-sec 30 --out cast-measure --json", opts.LocalPort), Risk: "safe"},
			{Code: "check_encoder", Command: "Check headset encoder state and whether another cast source already ended the slot; re-establish the cast session", Risk: "modify"},
			{Code: "obs_doctor", Command: "spacepro cast obs-doctor --json", Risk: "safe"},
		}
		rep.PitRefs = append([]string{}, pitRefFLVStall...)
		return
	}

	rep.VerdictCode = VerdictOK
	rep.Remediation = []Remediation{
		{Code: "measure", Command: fmt.Sprintf("spacepro cast measure --source http://127.0.0.1:%d/test.flv?abr_pts=-800 --duration-sec 30 --json", opts.LocalPort), Risk: "safe"},
	}
	rep.PitRefs = append([]string{}, pitRefFLVStall...)
}

func renderDiagnoseHuman(w io.Writer, color bool, rep *DiagnoseReport, redact func(string) string) {
	cli.PrintHeader(w, "Cast Link One-Hop Diagnosis", color)
	cli.PrintKV(w, "Verdict", cli.Badge(rep.VerdictCode, color))
	cli.PrintKV(w, "Transport", rep.Transport)
	if rep.BaseURL != "" {
		cli.PrintKV(w, "Base URL", redact(rep.BaseURL))
	}
	if rep.Target != "" {
		cli.PrintKV(w, "Target", redact(rep.Target))
	}
	cli.PrintKV(w, "Started", rep.StartedAt.Format(time.RFC3339))
	fmt.Fprintln(w)
	rows := make([][]string, 0, len(rep.Stages))
	for _, s := range rep.Stages {
		rows = append(rows, []string{cli.Badge(s.Status, color), s.ID, redact(s.Evidence)})
	}
	cli.PrintTable(w, []string{"STATUS", "STAGE", "EVIDENCE"}, rows)
	if rep.Conflict != nil && rep.Conflict.Conflict {
		cli.PrintWarning(w, "PDC vs PICO Connect mutex conflict detected (exit 5).", color)
	}
	if len(rep.Remediation) > 0 {
		fmt.Fprintln(w)
		cli.PrintHeader(w, "Remediation", color)
		for _, r := range rep.Remediation {
			cli.PrintKV(w, r.Code+" ["+r.Risk+"]", redact(r.Command))
		}
	}
	if len(rep.PitRefs) > 0 {
		fmt.Fprintln(w)
		cli.PrintHint(w, "Pit references: "+strings.Join(rep.PitRefs, " | "), color)
	}
}
