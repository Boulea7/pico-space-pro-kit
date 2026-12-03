package captions

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const defaultHoloVoiceURL = "http://127.0.0.1:9488"

// DaemonProcess abstracts a spawned local `holovoice-daemon` child process for testability.
type DaemonProcess interface {
	Stdout() io.Reader
	Stop() error
}

type osDaemonProcess struct {
	cmd    *exec.Cmd
	stdout io.ReadCloser
}

func (p *osDaemonProcess) Stdout() io.Reader {
	return p.stdout
}

func (p *osDaemonProcess) Stop() error {
	if p.cmd != nil && p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
		_ = p.cmd.Wait()
	}
	return nil
}

// Hooks allows deterministic offline testing of daemon discovery, launch, and HTTP/WS/SSE streaming.
type Hooks struct {
	HTTPClient    *http.Client
	SpawnDaemon   func(ctx context.Context, bin string, args []string) (DaemonProcess, error)
	StatFile      func(path string) (os.FileInfo, error)
	HomeDir       func() string
	ReadyPollWait time.Duration
}

var defaultHooks = Hooks{}

func (h Hooks) httpClient() *http.Client {
	if h.HTTPClient != nil {
		return h.HTTPClient
	}
	return &http.Client{Timeout: 10 * time.Second}
}

func (h Hooks) streamHTTPClient() *http.Client {
	if h.HTTPClient != nil {
		cp := *h.HTTPClient
		cp.Timeout = 0
		return &cp
	}
	return &http.Client{Timeout: 0}
}

func (h Hooks) spawnDaemon(ctx context.Context, bin string, args []string) (DaemonProcess, error) {
	if h.SpawnDaemon != nil {
		return h.SpawnDaemon(ctx, bin, args)
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &osDaemonProcess{cmd: cmd, stdout: stdout}, nil
}

func (h Hooks) statFile(path string) (os.FileInfo, error) {
	if h.StatFile != nil {
		return h.StatFile(path)
	}
	return os.Stat(path)
}

func (h Hooks) homeDir() string {
	if h.HomeDir != nil {
		return h.HomeDir()
	}
	d, _ := os.UserHomeDir()
	return d
}

func (h Hooks) readyPollWait() time.Duration {
	if h.ReadyPollWait > 0 {
		return h.ReadyPollWait
	}
	return 150 * time.Millisecond
}

// RegisterCaptionsCommands registers `spacepro captions` and its subcommands on root.
func RegisterCaptionsCommands(root *cobra.Command, app *cli.App) {
	RegisterCaptionsCommandsWithHooks(root, app, defaultHooks)
}

// RegisterCaptionsCommandsWithHooks registers captions commands with injectable test hooks.
func RegisterCaptionsCommandsWithHooks(root *cobra.Command, app *cli.App, hooks Hooks) {
	var baseURL string

	captionsCmd := cli.NewGroupCommand(
		"captions",
		"HoloVoice XR live speaker-attributed captions (run, status, speakers, enroll, stream)",
		"",
	)
	captionsCmd.PersistentFlags().StringVar(&baseURL, "url", "", "HoloVoice daemon base URL (default: HOLOVOICE_URL or http://127.0.0.1:9488)")

	resolveURL := func() string {
		if strings.TrimSpace(baseURL) != "" {
			return strings.TrimRight(strings.TrimSpace(baseURL), "/")
		}
		if app.Getenv != nil {
			if env := strings.TrimSpace(app.Getenv("HOLOVOICE_URL")); env != "" {
				return strings.TrimRight(env, "/")
			}
		}
		return defaultHoloVoiceURL
	}

	captionsCmd.AddCommand(
		newRunCmd(app, hooks, resolveURL),
		newStatusCmd(app, hooks, resolveURL),
		newSpeakersCmd(app, hooks, resolveURL),
		newEnrollCmd(app, hooks, resolveURL),
		newStreamCmd(app, hooks, resolveURL),
	)

	root.AddCommand(captionsCmd)
}

// Wire types aligned with HoloVoice XR v1 contract (`:9488`).

type Anchor struct {
	AzimuthDeg   float64 `json:"azimuth_deg"`
	ElevationDeg float64 `json:"elevation_deg"`
	DistanceM    float64 `json:"distance_m"`
	Pinned       bool    `json:"pinned"`
	X            float64 `json:"x,omitempty"`
	Y            float64 `json:"y,omitempty"`
	Z            float64 `json:"z,omitempty"`
}

type Speaker struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Role        string  `json:"role"` // self | interlocutor
	ColorHex    string  `json:"color_hex,omitempty"`
	Enrolled    bool    `json:"enrolled"`
	Confidence  float64 `json:"confidence"`
	Anchor      Anchor  `json:"anchor"`
	Active      bool    `json:"active"`
	LastSpokeMS int64   `json:"last_spoke_ms,omitempty"`
}

type CaptionSegment struct {
	ID          string  `json:"id"`
	UtteranceID string  `json:"utterance_id,omitempty"`
	SpeakerID   string  `json:"speaker_id"`
	SpeakerName string  `json:"speaker_name"`
	IsSelf      bool    `json:"is_self"`
	Text        string  `json:"text"`
	Translation string  `json:"translation,omitempty"`
	Lang        string  `json:"lang,omitempty"`
	TargetLang  string  `json:"target_lang,omitempty"`
	IsFinal     bool    `json:"is_final"`
	Confidence  float64 `json:"confidence"`
	Emotion     string  `json:"emotion,omitempty"`
	StartMS     int64   `json:"start_ms,omitempty"`
	EndMS       int64   `json:"end_ms,omitempty"`
	Anchor      *Anchor `json:"anchor,omitempty"`
}

type HealthResponse struct {
	OK                 bool            `json:"ok"`
	Version            string          `json:"version,omitempty"`
	Provider           string          `json:"provider,omitempty"`
	Running            bool            `json:"running"`
	SampleRateHZ       int             `json:"sample_rate_hz,omitempty"`
	WSPath             string          `json:"ws_path,omitempty"`
	SSEPath            string          `json:"sse_path,omitempty"`
	SpeakersCount      int             `json:"speakers_count,omitempty"`
	SegmentsCount      int             `json:"segments_count,omitempty"`
	ProvidersReady     map[string]bool `json:"providers_ready,omitempty"`
	ProvidersAvailable map[string]bool `json:"providers_available,omitempty"`
}

// EffectiveProviders merges providers_ready and providers_available booleans (zero secrets).
func (h HealthResponse) EffectiveProviders() map[string]bool {
	out := map[string]bool{}
	for k, v := range h.ProvidersAvailable {
		out[k] = v
	}
	for k, v := range h.ProvidersReady {
		out[k] = v
	}
	return out
}

type CaptionEvent struct {
	Type     string           `json:"type"` // snapshot | caption.partial | caption.final | speaker.updated | provider.status | pong
	TSMS     int64            `json:"ts_ms,omitempty"`
	Provider string           `json:"provider,omitempty"`
	Status   string           `json:"status,omitempty"`
	Message  string           `json:"message,omitempty"`
	Segment  *CaptionSegment  `json:"segment,omitempty"`
	Speaker  *Speaker         `json:"speaker,omitempty"`
	Speakers []Speaker        `json:"speakers,omitempty"`
	Segments []CaptionSegment `json:"segments,omitempty"`
}

type StatusResult struct {
	URL            string          `json:"url"`
	Reachable      bool            `json:"reachable"`
	Running        bool            `json:"running"`
	DaemonBinary   string          `json:"daemon_binary,omitempty"`
	Health         *HealthResponse `json:"health,omitempty"`
	ProvidersReady map[string]bool `json:"providers_ready,omitempty"`
	Hint           string          `json:"hint,omitempty"`
}

func validateProvider(p string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(p))
	switch norm {
	case "local", "openai", "doubao", "deepgram", "demo":
		return norm, nil
	default:
		return "", cli.ValidationError(
			"INVALID_PROVIDER",
			fmt.Sprintf("Unsupported --provider %q (expected local, openai, doubao, or deepgram).", p),
		).WithRemediation("Use --provider local (on-device/Mac sherpa-onnx/whisper worker) or cloud openai/doubao/deepgram.")
	}
}

func checkProviderCredentials(app *cli.App, provider string) error {
	getenv := func(k string) string {
		if app.Getenv == nil {
			return ""
		}
		return strings.TrimSpace(app.Getenv(k))
	}
	switch provider {
	case "openai":
		if getenv("OPENAI_API_KEY") == "" {
			return cli.AuthError(
				"MISSING_PROVIDER_CREDENTIALS",
				"Provider 'openai' requires OPENAI_API_KEY in the environment.",
				"Export OPENAI_API_KEY (never hardcode keys) or run with `--provider local`.",
				"spacepro captions run --provider local",
			)
		}
	case "doubao":
		hasAPIKey := getenv("DOUBAO_API_KEY") != ""
		hasLegacyPair := getenv("DOUBAO_APP_KEY") != "" && getenv("DOUBAO_ACCESS_KEY") != ""
		if !hasAPIKey && !hasLegacyPair {
			return cli.AuthError(
				"MISSING_PROVIDER_CREDENTIALS",
				"Provider 'doubao' requires DOUBAO_API_KEY (or DOUBAO_APP_KEY + DOUBAO_ACCESS_KEY) in the environment.",
				"Export Volcengine Doubao credentials via env vars or run with `--provider local`.",
				"spacepro captions run --provider local",
			)
		}
	case "deepgram":
		if getenv("DEEPGRAM_API_KEY") == "" {
			return cli.AuthError(
				"MISSING_PROVIDER_CREDENTIALS",
				"Provider 'deepgram' requires DEEPGRAM_API_KEY in the environment.",
				"Export DEEPGRAM_API_KEY or run with `--provider local`.",
				"spacepro captions run --provider local",
			)
		}
	}
	return nil
}

func discoverDaemonBinary(app *cli.App, hooks Hooks, explicit string) string {
	if strings.TrimSpace(explicit) != "" {
		return strings.TrimSpace(explicit)
	}
	if app.Getenv != nil {
		if envBin := strings.TrimSpace(app.Getenv("HOLOVOICE_BIN")); envBin != "" {
			return envBin
		}
	}
	if p, err := app.Runner.LookPath("holovoice-daemon"); err == nil && p != "" {
		return p
	}
	home := hooks.homeDir()
	candidates := []string{
		"../holovoice-xr/engine/holovoice-daemon",
		"../holovoice-xr/engine/bin/holovoice-daemon",
		"../holovoice-xr/bin/holovoice-daemon",
	}
	if home != "" {
		candidates = append(candidates,
			filepath.Join(home, "Developer", "Personal", "holovoice-xr", "engine", "holovoice-daemon"),
			filepath.Join(home, "Developer", "Personal", "holovoice-xr", "engine", "bin", "holovoice-daemon"),
			filepath.Join(home, "Developer", "Personal", "holovoice-xr", "bin", "holovoice-daemon"),
		)
	}
	for _, c := range candidates {
		if st, err := hooks.statFile(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

func fetchHealth(ctx context.Context, client *http.Client, baseURL string) (HealthResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/v1/health", nil)
	if err != nil {
		return HealthResponse{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return HealthResponse{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return HealthResponse{}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var h HealthResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&h); err != nil {
		return HealthResponse{}, err
	}
	return h, nil
}

func patchProvider(ctx context.Context, client *http.Client, baseURL, provider string) error {
	payload, _ := json.Marshal(map[string]any{"provider": provider})
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, baseURL+"/api/v1/config", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return nil
}

func newStatusCmd(app *cli.App, hooks Hooks, resolveURL func() string) *cobra.Command {
	var requireRunning bool

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Check HoloVoice XR daemon health, active ASR provider, and speaker count",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			u := resolveURL()
			bin := discoverDaemonBinary(app, hooks, "")

			res := StatusResult{
				URL:          u,
				DaemonBinary: bin,
			}

			health, err := fetchHealth(ctx, hooks.httpClient(), u)
			if err != nil {
				res.Hint = "HoloVoice daemon is not reachable. Start it with: spacepro captions run --provider local --detach"
				if requireRunning {
					return cli.OfflineError("HOLOVOICE_UNREACHABLE", fmt.Sprintf("HoloVoice daemon at %s is unreachable: %v", u, err)).
						WithRemediation("Run `spacepro captions run --provider local --detach` or start `holovoice-daemon --provider local --listen :9488`.")
				}
			} else {
				res.Reachable = true
				res.Running = health.Running || health.OK
				res.Health = &health
				res.ProvidersReady = health.EffectiveProviders()
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "HoloVoice XR Captions Status", color)
				cli.PrintKV(w, "Daemon URL", app.Redact(res.URL))
				if res.Reachable && res.Health != nil {
					cli.PrintKV(w, "State", cli.Badge("ACTIVE", color)+fmt.Sprintf(" v%s", res.Health.Version))
					cli.PrintKV(w, "Provider", res.Health.Provider)
					cli.PrintKV(w, "Speakers / Segments", fmt.Sprintf("%d speakers, %d segments", res.Health.SpeakersCount, res.Health.SegmentsCount))
					cli.PrintKV(w, "WS / SSE Paths", fmt.Sprintf("%s | %s", res.Health.WSPath, res.Health.SSEPath))
					if len(res.ProvidersReady) > 0 {
						parts := make([]string, 0, len(res.ProvidersReady))
						for _, p := range []string{"local", "openai", "doubao", "deepgram"} {
							if ready, ok := res.ProvidersReady[p]; ok {
								state := "env-needed"
								if ready {
									state = "ready"
								}
								parts = append(parts, fmt.Sprintf("%s=%s", p, state))
							}
						}
						cli.PrintKV(w, "Providers", strings.Join(parts, ", "))
					}
				} else {
					cli.PrintKV(w, "State", cli.Badge("OFFLINE", color))
					if res.DaemonBinary != "" {
						cli.PrintKV(w, "Discovered Binary", res.DaemonBinary)
					}
					cli.PrintHint(w, res.Hint, color)
				}
			})
		},
	}

	cmd.Flags().BoolVar(&requireRunning, "require-running", false, "Exit with code 3 (Offline) if daemon is not reachable")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

type SpeakersResult struct {
	URL      string    `json:"url"`
	Count    int       `json:"count"`
	Speakers []Speaker `json:"speakers"`
}

func newSpeakersCmd(app *cli.App, hooks Hooks, resolveURL func() string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "speakers",
		Short: "List enrolled speakers, voiceprint confidence, and 3D spatial anchors from HoloVoice daemon",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			u := resolveURL()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, u+"/api/v1/speakers", nil)
			if err != nil {
				return cli.RuntimeError("SPEAKERS_REQUEST_ERROR", "Failed to build speakers request.", err)
			}
			resp, err := hooks.httpClient().Do(req)
			if err != nil {
				return cli.OfflineError("HOLOVOICE_UNREACHABLE", fmt.Sprintf("Failed to connect to HoloVoice daemon at %s: %v", u, err)).
					WithRemediation("Start the daemon with `spacepro captions run --provider local --detach`.")
			}
			defer resp.Body.Close()
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return cli.RuntimeError("SPEAKERS_HTTP_ERROR", fmt.Sprintf("GET /api/v1/speakers returned HTTP %d.", resp.StatusCode), nil)
			}

			var payload struct {
				Speakers []Speaker `json:"speakers"`
			}
			if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&payload); err != nil {
				return cli.RuntimeError("SPEAKERS_DECODE_ERROR", "Failed to decode speakers response.", err)
			}

			res := SpeakersResult{
				URL:      u,
				Count:    len(payload.Speakers),
				Speakers: payload.Speakers,
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, fmt.Sprintf("HoloVoice Speakers (%d)", res.Count), color)
				rows := make([][]string, 0, len(res.Speakers))
				for _, s := range res.Speakers {
					anchor := fmt.Sprintf("az=%.0f° el=%.0f° d=%.1fm", s.Anchor.AzimuthDeg, s.Anchor.ElevationDeg, s.Anchor.DistanceM)
					if s.Anchor.Pinned {
						anchor += " [pin]"
					}
					rows = append(rows, []string{
						s.ID,
						s.Name,
						s.Role,
						fmt.Sprintf("%v", s.Enrolled),
						fmt.Sprintf("%.0f%%", s.Confidence*100),
						anchor,
					})
				}
				cli.PrintTable(w, []string{"ID", "NAME", "ROLE", "ENROLLED", "CONF", "3D ANCHOR"}, rows)
			})
		},
	}

	cli.AnnotateReadOnly(cmd)
	return cmd
}

type EnrollResult struct {
	URL        string   `json:"url"`
	DryRun     bool     `json:"dry_run"`
	SpeakerID  string   `json:"speaker_id"`
	Name       string   `json:"name"`
	Role       string   `json:"role"`
	DurationMS int      `json:"duration_ms"`
	SampleRate int      `json:"sample_rate_hz"`
	AudioSrc   string   `json:"audio_source"` // pcm_file | live_mic
	HasPCM     bool     `json:"has_pcm"`
	PCMBytes   int      `json:"pcm_bytes,omitempty"`
	Speaker    *Speaker `json:"speaker,omitempty"`
}

func newEnrollCmd(app *cli.App, hooks Hooks, resolveURL func() string) *cobra.Command {
	var (
		speakerID  string
		name       string
		role       string
		durationMS int
		pcmFile    string
		captureMic bool
		micDevice  string
		sampleRate int
	)

	cmd := &cobra.Command{
		Use:   "enroll",
		Short: "Enroll a real 3-second voiceprint profile (Self or Interlocutor) from --pcm-file or live --capture-mic",
		RunE: func(cmd *cobra.Command, args []string) error {
			role = strings.ToLower(strings.TrimSpace(role))
			if role != "self" && role != "interlocutor" {
				return cli.ValidationError("INVALID_ROLE", fmt.Sprintf("Unsupported --role %q (expected self or interlocutor).", role))
			}
			if durationMS < 500 || durationMS > 30000 {
				return cli.ValidationError("INVALID_DURATION", "Expected --duration-ms between 500 and 30000.")
			}

			hasPCMFile := strings.TrimSpace(pcmFile) != ""
			if !hasPCMFile && !captureMic {
				return cli.ValidationError(
					"REAL_PCM_REQUIRED",
					"Real voiceprint enrollment requires real audio input: pass --pcm-file <raw-pcm16-mono.pcm> or --capture-mic (synthetic/empty enrollment is disabled).",
				).WithRemediation("Record a live 3s voiceprint with `spacepro captions enroll --capture-mic` or supply `--pcm-file <path>`.")
			}

			u := resolveURL()
			bodyMap := map[string]any{
				"speaker_id":     speakerID,
				"name":           name,
				"role":           role,
				"duration_ms":    durationMS,
				"sample_rate_hz": sampleRate,
			}

			audioSrc := "live_mic"
			hasPCM := false
			pcmBytes := 0
			if hasPCMFile {
				audioSrc = "pcm_file"
				raw, err := os.ReadFile(pcmFile)
				if err != nil {
					return cli.ValidationError("PCM_FILE_READ_ERROR", fmt.Sprintf("Failed to read --pcm-file %q: %v", pcmFile, err))
				}
				if len(raw) == 0 {
					return cli.ValidationError("EMPTY_PCM_FILE", fmt.Sprintf("--pcm-file %q is empty; provide real 16-bit PCM audio samples.", pcmFile))
				}
				bodyMap["pcm_b64"] = base64.StdEncoding.EncodeToString(raw)
				hasPCM = true
				pcmBytes = len(raw)
			} else if !app.Options.DryRun {
				raw, err := captureMicPCM16(cmd.Context(), app.Runner, durationMS, sampleRate, micDevice)
				if err != nil {
					return err
				}
				bodyMap["pcm_b64"] = base64.StdEncoding.EncodeToString(raw)
				hasPCM = true
				pcmBytes = len(raw)
			}

			res := EnrollResult{
				URL:        u,
				DryRun:     app.Options.DryRun,
				SpeakerID:  speakerID,
				Name:       name,
				Role:       role,
				DurationMS: durationMS,
				SampleRate: sampleRate,
				AudioSrc:   audioSrc,
				HasPCM:     hasPCM,
				PCMBytes:   pcmBytes,
			}

			if !app.Options.DryRun {
				reqBytes, _ := json.Marshal(bodyMap)
				req, err := http.NewRequestWithContext(cmd.Context(), http.MethodPost, u+"/api/v1/speakers/enroll", bytes.NewReader(reqBytes))
				if err != nil {
					return cli.RuntimeError("ENROLL_REQUEST_ERROR", "Failed to build enroll request.", err)
				}
				req.Header.Set("Content-Type", "application/json")
				resp, err := hooks.httpClient().Do(req)
				if err != nil {
					return cli.OfflineError("HOLOVOICE_UNREACHABLE", fmt.Sprintf("Failed to reach HoloVoice daemon at %s: %v", u, err)).
						WithRemediation("Start the daemon with `spacepro captions run --provider local --detach`.")
				}
				defer resp.Body.Close()
				if resp.StatusCode < 200 || resp.StatusCode >= 300 {
					raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
					return cli.RuntimeError("ENROLL_HTTP_ERROR", fmt.Sprintf("POST /api/v1/speakers/enroll returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw))), nil)
				}
				var out struct {
					OK      bool    `json:"ok"`
					Speaker Speaker `json:"speaker"`
				}
				if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
					return cli.RuntimeError("ENROLL_DECODE_ERROR", "Failed to decode enroll response.", err)
				}
				res.Speaker = &out.Speaker
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "HoloVoice Speaker Voiceprint Enrollment", color)
				cli.PrintKV(w, "Endpoint", app.Redact(res.URL+"/api/v1/speakers/enroll"))
				cli.PrintKV(w, "Speaker", fmt.Sprintf("%s (%s, role=%s)", res.Name, res.SpeakerID, res.Role))
				cli.PrintKV(w, "Audio Input", fmt.Sprintf("%s · %dms @ %dHz (%d bytes)", res.AudioSrc, res.DurationMS, res.SampleRate, res.PCMBytes))
				if res.DryRun {
					cli.PrintKV(w, "Status", "dry-run (not submitted)")
				} else if res.Speaker != nil {
					cli.PrintKV(w, "Status", cli.Badge("OK", color)+fmt.Sprintf(" enrolled=%v confidence=%.0f%%", res.Speaker.Enrolled, res.Speaker.Confidence*100))
				}
			})
		},
	}

	cmd.Flags().StringVar(&speakerID, "speaker-id", "me", "Target speaker ID")
	cmd.Flags().StringVar(&name, "name", "Me", "Display name for enrolled speaker")
	cmd.Flags().StringVar(&role, "role", "self", "Speaker role: self or interlocutor")
	cmd.Flags().IntVar(&durationMS, "duration-ms", 3000, "Voiceprint enrollment window in milliseconds")
	cmd.Flags().StringVar(&pcmFile, "pcm-file", "", "Raw PCM16 LE mono audio file to upload as pcm_b64 (required unless --capture-mic)")
	cmd.Flags().BoolVar(&captureMic, "capture-mic", false, "Capture real live microphone PCM16 audio via ffmpeg/rec for enrollment")
	cmd.Flags().StringVar(&micDevice, "mic-device", ":default", "Audio capture input identifier for ffmpeg avfoundation (default :default)")
	cmd.Flags().IntVar(&sampleRate, "sample-rate", 16000, "PCM sample rate in Hz")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func captureMicPCM16(ctx context.Context, runner cli.CommandRunner, durationMS, sampleRate int, micDevice string) ([]byte, error) {
	secStr := fmt.Sprintf("%.2f", float64(durationMS)/1000.0)
	if _, err := runner.LookPath("ffmpeg"); err == nil {
		tmp, err := os.CreateTemp("", "spacepro-enroll-*.pcm")
		if err != nil {
			return nil, cli.RuntimeError("TEMP_PCM_FAILED", "Failed creating temp PCM file.", err)
		}
		tmpPath := tmp.Name()
		_ = tmp.Close()
		defer os.Remove(tmpPath)

		res, rerr := runner.Run(ctx, "ffmpeg", "-y", "-f", "avfoundation", "-i", micDevice, "-t", secStr, "-ac", "1", "-ar", fmt.Sprintf("%d", sampleRate), "-f", "s16le", tmpPath)
		if rerr != nil {
			return nil, cli.RuntimeError("MIC_CAPTURE_FAILED", fmt.Sprintf("Failed to capture live microphone audio via ffmpeg: %s", strings.TrimSpace(res.Stderr)), rerr)
		}
		data, rerr := os.ReadFile(tmpPath)
		if rerr != nil || len(data) == 0 {
			return nil, cli.RuntimeError("MIC_CAPTURE_EMPTY", "Microphone capture produced 0 bytes of PCM audio.", rerr)
		}
		return data, nil
	}
	return nil, cli.OfflineError("MIC_RECORDER_NOT_FOUND", "Live --capture-mic requires `ffmpeg` in PATH.").
		WithRemediation("Install ffmpeg (`brew install ffmpeg`) or supply a recorded raw PCM16 file with `--pcm-file`.")
}

type streamOptions struct {
	BaseURL   string
	Transport string // auto | ws | sse
	Provider  string
	FinalOnly bool
	Speaker   string
	MaxEvents int
}

func newStreamCmd(app *cli.App, hooks Hooks, resolveURL func() string) *cobra.Command {
	var opts streamOptions

	cmd := &cobra.Command{
		Use:   "stream",
		Short: "Connect to HoloVoice WS /ws/captions or SSE /api/v1/events and render live speaker-attributed captions",
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.BaseURL = resolveURL()
			if opts.Provider != "" {
				p, err := validateProvider(opts.Provider)
				if err != nil {
					return err
				}
				opts.Provider = p
			}
			opts.Transport = strings.ToLower(strings.TrimSpace(opts.Transport))
			if opts.Transport != "auto" && opts.Transport != "ws" && opts.Transport != "sse" {
				return cli.ValidationError("INVALID_TRANSPORT", fmt.Sprintf("Unsupported --transport %q (expected auto, ws, or sse).", opts.Transport))
			}
			return streamCaptions(cmd.Context(), app, hooks, opts)
		},
	}

	cmd.Flags().StringVar(&opts.Transport, "transport", "auto", "Stream transport: auto (WS with SSE fallback), ws, or sse")
	cmd.Flags().StringVar(&opts.Provider, "provider", "", "Optional ASR provider switch before streaming (local|openai|doubao|deepgram)")
	cmd.Flags().BoolVar(&opts.FinalOnly, "final-only", false, "Emit only finalized captions (skip caption.partial hypotheses)")
	cmd.Flags().StringVar(&opts.Speaker, "speaker", "", "Filter captions to a specific speaker_id")
	cmd.Flags().IntVar(&opts.MaxEvents, "max-events", 0, "Stop cleanly after emitting N matching events (0 = stream until EOF/Ctrl-C)")
	cli.AnnotateReadOnly(cmd)
	cli.AnnotateNoMCP(cmd)
	return cmd
}

type RunPlanResult struct {
	Provider      string   `json:"provider"`
	URL           string   `json:"url"`
	WSURL         string   `json:"ws_url"`
	SSEURL        string   `json:"sse_url"`
	Listen        string   `json:"listen"`
	NoHTTP        bool     `json:"no_http"`
	Detached      bool     `json:"detached"`
	DaemonBinary  string   `json:"daemon_binary,omitempty"`
	DaemonArgs    []string `json:"daemon_args"`
	AlreadyUp     bool     `json:"already_running"`
	DryRun        bool     `json:"dry_run"`
}

func newRunCmd(app *cli.App, hooks Hooks, resolveURL func() string) *cobra.Command {
	var (
		provider     string
		listen       string
		daemonBin    string
		noHTTP       bool
		detach       bool
		transport    string
		finalOnly    bool
		speaker      string
		maxEvents    int
		forceSpawn   bool
	)

	cmd := &cobra.Command{
		Use:   "run",
		Short: "Discover or launch holovoice-daemon (--provider local|openai|doubao|deepgram) and stream or detach",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			p, err := validateProvider(provider)
			if err != nil {
				return err
			}
			provider = p

			transport = strings.ToLower(strings.TrimSpace(transport))
			if transport != "auto" && transport != "ws" && transport != "sse" {
				return cli.ValidationError("INVALID_TRANSPORT", fmt.Sprintf("Unsupported --transport %q (expected auto, ws, or sse).", transport))
			}

			if !app.Options.DryRun {
				if err := checkProviderCredentials(app, provider); err != nil {
					return err
				}
			}

			u := resolveURL()
			if strings.TrimSpace(listen) != "" && u == defaultHoloVoiceURL && listen != ":9488" {
				u = listenToHTTPURL(listen)
			}

			bin := discoverDaemonBinary(app, hooks, daemonBin)
			daemonArgs := []string{"--provider", provider, "--listen", listen}
			if noHTTP {
				daemonArgs = append(daemonArgs, "--no-http", "--ndjson")
			}

			alreadyUp := false
			if !noHTTP && !forceSpawn {
				if _, herr := fetchHealth(ctx, hooks.httpClient(), u); herr == nil {
					alreadyUp = true
				}
			}

			effectiveDetach := detach || (!noHTTP && app.Format() == "json")

			if app.Options.DryRun {
				plan := RunPlanResult{
					Provider:     provider,
					URL:          u,
					WSURL:        httpToWSURL(u) + "/ws/captions",
					SSEURL:       u + "/api/v1/events",
					Listen:       listen,
					NoHTTP:       noHTTP,
					Detached:     effectiveDetach,
					DaemonBinary: bin,
					DaemonArgs:   daemonArgs,
					AlreadyUp:    alreadyUp,
					DryRun:       true,
				}
				return app.WriteResult(cmd, nil, plan, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "HoloVoice XR Captions Run Plan (Dry-Run)", color)
					cli.PrintKV(w, "Provider", plan.Provider)
					cli.PrintKV(w, "Daemon Running", fmt.Sprintf("%v", plan.AlreadyUp))
					if plan.DaemonBinary != "" {
						cli.PrintKV(w, "Launch Command", plan.DaemonBinary+" "+strings.Join(plan.DaemonArgs, " "))
					} else {
						cli.PrintKV(w, "Launch Command", "holovoice-daemon "+strings.Join(plan.DaemonArgs, " ")+" (binary not found yet)")
					}
					cli.PrintKV(w, "WS / SSE", fmt.Sprintf("%s | %s", app.Redact(plan.WSURL), app.Redact(plan.SSEURL)))
				})
			}

			var spawned DaemonProcess
			if !alreadyUp {
				if bin == "" {
					return cli.OfflineError(
						"HOLOVOICE_DAEMON_NOT_FOUND",
						"holovoice-daemon is not running and binary was not found in PATH, HOLOVOICE_BIN, or ../holovoice-xr/engine/holovoice-daemon.",
					).WithRemediation("Build `holovoice-daemon` from `Boulea7/holovoice-xr` (`cd engine && go build -o holovoice-daemon ./cmd/holovoice-daemon`) or set HOLOVOICE_BIN / --daemon-bin.")
				}
				var proc DaemonProcess
				var serr error
				if effectiveDetach && hooks.SpawnDaemon == nil {
					dcmd := exec.Command(bin, daemonArgs...)
					dcmd.Stdin = nil
					dcmd.Stdout = io.Discard
					dcmd.Stderr = io.Discard
					serr = dcmd.Start()
					if serr == nil {
						go func() { _ = dcmd.Wait() }()
						proc = &osDaemonProcess{cmd: dcmd}
					}
				} else {
					proc, serr = hooks.spawnDaemon(ctx, bin, daemonArgs)
				}
				if serr != nil {
					return cli.RuntimeError("HOLOVOICE_LAUNCH_FAILED", fmt.Sprintf("Failed to launch %s: %v", bin, serr), serr)
				}
				spawned = proc
				if !effectiveDetach {
					defer func() {
						_ = spawned.Stop()
					}()
				}

				// Pure stdio NDJSON mode (`--no-http --ndjson`).
				if noHTTP {
					return consumeNDJSONStream(ctx, app, spawned.Stdout(), streamOptions{
						FinalOnly: finalOnly,
						Speaker:   speaker,
						MaxEvents: maxEvents,
					})
				}

				// Wait briefly for HTTP health readiness.
				deadline := time.Now().Add(5 * time.Second)
				ready := false
				for time.Now().Before(deadline) {
					if _, herr := fetchHealth(ctx, hooks.httpClient(), u); herr == nil {
						ready = true
						break
					}
					select {
					case <-ctx.Done():
						return nil
					case <-time.After(hooks.readyPollWait()):
					}
				}
				if !ready {
					if spawned != nil {
						_ = spawned.Stop()
					}
					return cli.OfflineError("HOLOVOICE_START_TIMEOUT", fmt.Sprintf("Launched %s but %s/api/v1/health did not become ready within 5s.", bin, u))
				}
			}

			if effectiveDetach {
				plan := RunPlanResult{
					Provider:     provider,
					URL:          u,
					WSURL:        httpToWSURL(u) + "/ws/captions",
					SSEURL:       u + "/api/v1/events",
					Listen:       listen,
					NoHTTP:       noHTTP,
					Detached:     true,
					DaemonBinary: bin,
					DaemonArgs:   daemonArgs,
					AlreadyUp:    alreadyUp,
				}
				return app.WriteResult(cmd, nil, plan, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "HoloVoice XR Daemon Running", color)
					cli.PrintKV(w, "Provider", plan.Provider)
					cli.PrintKV(w, "URL", app.Redact(plan.URL))
				})
			}

			return streamCaptions(ctx, app, hooks, streamOptions{
				BaseURL:   u,
				Transport: transport,
				Provider:  provider,
				FinalOnly: finalOnly,
				Speaker:   speaker,
				MaxEvents: maxEvents,
			})
		},
	}

	cmd.Flags().StringVar(&provider, "provider", "local", "ASR provider: local, openai, doubao, or deepgram")
	cmd.Flags().StringVar(&listen, "listen", ":9488", "Listen address passed to holovoice-daemon")
	cmd.Flags().StringVar(&daemonBin, "daemon-bin", "", "Explicit path to holovoice-daemon binary")
	cmd.Flags().BoolVar(&noHTTP, "no-http", false, "Run holovoice-daemon in pure stdio NDJSON mode without HTTP server")
	cmd.Flags().BoolVar(&detach, "detach", false, "Start holovoice-daemon detached and return once /api/v1/health is ready (default in --json/MCP mode)")
	cmd.Flags().StringVar(&transport, "transport", "auto", "Stream transport: auto (WS -> SSE fallback), ws, or sse")
	cmd.Flags().BoolVar(&finalOnly, "final-only", false, "Show only caption.final utterances")
	cmd.Flags().StringVar(&speaker, "speaker", "", "Filter captions by speaker_id")
	cmd.Flags().IntVar(&maxEvents, "max-events", 0, "Stop cleanly after N emitted events (0 = unlimited)")
	cmd.Flags().BoolVar(&forceSpawn, "force-spawn", false, "Spawn a new daemon even if one is reachable on --url")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func listenToHTTPURL(listen string) string {
	if strings.HasPrefix(listen, ":") {
		return "http://127.0.0.1" + listen
	}
	if strings.HasPrefix(listen, "http://") || strings.HasPrefix(listen, "https://") {
		return strings.TrimRight(listen, "/")
	}
	return "http://" + listen
}

func httpToWSURL(httpURL string) string {
	u, err := url.Parse(httpURL)
	if err != nil {
		return strings.Replace(httpURL, "http", "ws", 1)
	}
	if u.Scheme == "https" {
		u.Scheme = "wss"
	} else {
		u.Scheme = "ws"
	}
	return strings.TrimRight(u.String(), "/")
}

func streamCaptions(ctx context.Context, app *cli.App, hooks Hooks, opts streamOptions) error {
	if opts.Provider != "" && !app.Options.DryRun {
		// Best-effort provider switch via REST before connecting (never mutates under --dry-run).
		_ = patchProvider(ctx, hooks.httpClient(), opts.BaseURL, opts.Provider)
	}

	if opts.Transport == "ws" || opts.Transport == "auto" {
		err := streamViaWebSocket(ctx, app, opts)
		if err == nil {
			return nil
		}
		if opts.Transport == "ws" || ctx.Err() != nil {
			return cli.OfflineError("WS_CAPTIONS_FAILED", fmt.Sprintf("WebSocket stream %s/ws/captions failed: %v", httpToWSURL(opts.BaseURL), err)).
				WithCause(err).
				WithRemediation("Verify holovoice-daemon is running or retry with `--transport sse`.")
		}
		// Auto mode falls back transparently to SSE /api/v1/events.
	}

	if err := streamViaSSE(ctx, app, hooks, opts); err != nil && ctx.Err() == nil {
		return cli.OfflineError("SSE_CAPTIONS_FAILED", fmt.Sprintf("SSE stream %s/api/v1/events failed: %v", opts.BaseURL, err)).
			WithCause(err).
			WithRemediation("Start the daemon with `spacepro captions run --provider local --detach`.")
	}
	return nil
}

func streamViaWebSocket(ctx context.Context, app *cli.App, opts streamOptions) error {
	wsURL := httpToWSURL(opts.BaseURL) + "/ws/captions"
	ws, err := dialWebSocket(ctx, wsURL)
	if err != nil {
		return err
	}
	defer ws.Close()

	// Ensure context cancellation unblocks ReadText immediately.
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			_ = ws.Close()
		case <-done:
		}
	}()

	if opts.Provider != "" && !app.Options.DryRun {
		sel, _ := json.Marshal(map[string]any{"type": "provider.select", "provider": opts.Provider})
		_ = ws.WriteText(sel)
	}

	emitted := 0
	for {
		raw, err := ws.ReadText()
		if err != nil {
			if errors.Is(err, io.EOF) || ctx.Err() != nil {
				return nil
			}
			return err
		}
		var ev CaptionEvent
		if err := json.Unmarshal(raw, &ev); err != nil {
			continue
		}
		if shouldEmitEvent(ev, opts) {
			if err := emitCaptionEvent(app, ev); err != nil {
				return err
			}
			emitted++
			if opts.MaxEvents > 0 && emitted >= opts.MaxEvents {
				return nil
			}
		}
	}
}

func streamViaSSE(ctx context.Context, app *cli.App, hooks Hooks, opts streamOptions) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, opts.BaseURL+"/api/v1/events", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")
	resp, err := hooks.streamHTTPClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<20)

	var dataLines []string
	emitted := 0

	flush := func() (bool, error) {
		if len(dataLines) == 0 {
			return false, nil
		}
		payload := strings.Join(dataLines, "\n")
		dataLines = dataLines[:0]

		var ev CaptionEvent
		if err := json.Unmarshal([]byte(payload), &ev); err != nil {
			return false, nil
		}
		if shouldEmitEvent(ev, opts) {
			if err := emitCaptionEvent(app, ev); err != nil {
				return false, err
			}
			emitted++
			if opts.MaxEvents > 0 && emitted >= opts.MaxEvents {
				return true, nil
			}
		}
		return false, nil
	}

	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if line == "" {
			stop, err := flush()
			if err != nil {
				return err
			}
			if stop {
				return nil
			}
			continue
		}
		if strings.HasPrefix(line, "data:") {
			dataLines = append(dataLines, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
	_, err = flush()
	if err != nil {
		return err
	}
	return scanner.Err()
}

func consumeNDJSONStream(ctx context.Context, app *cli.App, r io.Reader, opts streamOptions) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<20)
	emitted := 0
	for scanner.Scan() {
		if ctx.Err() != nil {
			return nil
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var ev CaptionEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			continue
		}
		if shouldEmitEvent(ev, opts) {
			if err := emitCaptionEvent(app, ev); err != nil {
				return err
			}
			emitted++
			if opts.MaxEvents > 0 && emitted >= opts.MaxEvents {
				return nil
			}
		}
	}
	return scanner.Err()
}

func shouldEmitEvent(ev CaptionEvent, opts streamOptions) bool {
	switch ev.Type {
	case "caption.partial":
		if opts.FinalOnly {
			return false
		}
		return matchesSpeaker(ev.Segment, opts.Speaker)
	case "caption.final":
		return matchesSpeaker(ev.Segment, opts.Speaker)
	case "provider.status", "speaker.updated":
		return opts.Speaker == "" && !opts.FinalOnly
	default:
		return false
	}
}

func matchesSpeaker(seg *CaptionSegment, filter string) bool {
	if seg == nil {
		return false
	}
	if strings.TrimSpace(filter) == "" {
		return true
	}
	return strings.EqualFold(seg.SpeakerID, strings.TrimSpace(filter))
}

func emitCaptionEvent(app *cli.App, ev CaptionEvent) error {
	if app.IsJSON() {
		return app.WriteNDJSON(ev)
	}
	color := app.UseColor()
	switch ev.Type {
	case "caption.partial", "caption.final":
		seg := ev.Segment
		if seg == nil {
			return nil
		}
		marker := "~"
		if ev.Type == "caption.final" || seg.IsFinal {
			marker = "●"
		}
		speakerLabel := seg.SpeakerName
		if speakerLabel == "" {
			speakerLabel = seg.SpeakerID
		}
		if seg.IsSelf {
			speakerLabel += " (self)"
		}
		az := ""
		if seg.Anchor != nil {
			az = fmt.Sprintf(" [az=%.0f°]", seg.Anchor.AzimuthDeg)
		}
		conf := ""
		if seg.Confidence > 0 {
			conf = fmt.Sprintf(" (%.0f%%)", seg.Confidence*100)
		}
		if color {
			code := "36"
			if seg.IsSelf {
				code = "32"
			}
			fmt.Fprintf(app.Out, "%s \x1b[1;%sm[%s]\x1b[0m%s%s %s\n", marker, code, speakerLabel, az, conf, seg.Text)
		} else {
			fmt.Fprintf(app.Out, "%s [%s]%s%s %s\n", marker, speakerLabel, az, conf, seg.Text)
		}
		if seg.Translation != "" {
			fmt.Fprintf(app.Out, "    ↳ %s\n", seg.Translation)
		}
	case "provider.status":
		fmt.Fprintf(app.Out, "[provider:%s] %s %s\n", ev.Provider, ev.Status, ev.Message)
	case "speaker.updated":
		if ev.Speaker != nil {
			fmt.Fprintf(app.Out, "[speaker:%s] %s (enrolled=%v)\n", ev.Speaker.ID, ev.Speaker.Name, ev.Speaker.Enrolled)
		}
	}
	return nil
}
