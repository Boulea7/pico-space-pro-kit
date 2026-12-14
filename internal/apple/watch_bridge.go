package apple

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const (
	defaultBridgeBind      = "127.0.0.1:18765"
	defaultBridgeTokenEnv  = "SPACEPRO_BRIDGE_TOKEN"
	defaultBridgeDropDir   = "/sdcard/Download/AppleDrop"
	defaultBridgeMaxDropMB = 50
	maxBridgeDropMB        = 512
	watchBridgeServiceName = "spacepro-watch-bridge"
)

// EndpointSpec describes one Watch Bridge HTTP route for `--dry-run` plans and docs.
type EndpointSpec struct {
	Method       string `json:"method"`
	Path         string `json:"path"`
	AuthRequired bool   `json:"auth_required"`
	Summary      string `json:"summary"`
}

// WatchBridgePlan is returned by `spacepro apple watch-bridge serve --dry-run`.
type WatchBridgePlan struct {
	DryRun             bool           `json:"dry_run"`
	Service            string         `json:"service"`
	Bind               string         `json:"bind"`
	LoopbackOnly       bool           `json:"loopback_only"`
	NonLoopbackWarning string         `json:"non_loopback_warning,omitempty"`
	TokenEnv           string         `json:"token_env"`
	TokenConfigured    bool           `json:"token_configured"`
	TokenWeakWarning   string         `json:"token_weak_warning,omitempty"`
	OSCTarget          string         `json:"osc_target,omitempty"`
	DropDir            string         `json:"drop_dir"`
	MaxDropMB          int            `json:"max_drop_mb"`
	ScreenshotDir      string         `json:"screenshot_dir"`
	AllowedPackages    []string       `json:"allowed_packages"`
	Endpoints          []EndpointSpec `json:"endpoints"`
	SecurityGuards     []string       `json:"security_guards"`
}

// HeartRateState holds the latest validated Apple Watch heart-rate sample.
type HeartRateState struct {
	BPM       int    `json:"bpm"`
	Zone      string `json:"zone"`
	Source    string `json:"source,omitempty"`
	UpdatedAt string `json:"updated_at"`
}

// FocusState holds the latest macOS Focus / Do-Not-Disturb state pushed via Shortcuts.
type FocusState struct {
	Mode      string `json:"mode"`
	Active    bool   `json:"active"`
	UpdatedAt string `json:"updated_at"`
}

// HeadsetStatusSummary summarizes live headset telemetry for GET /v1/status.
type HeadsetStatusSummary struct {
	Connected    bool   `json:"connected"`
	Wakefulness  string `json:"wakefulness,omitempty"`
	Worn         *bool  `json:"worn,omitempty"`
	BatteryLevel *int   `json:"battery_level,omitempty"`
	Foreground   string `json:"foreground,omitempty"`
	Error        string `json:"error,omitempty"`
}

// WatchBridgeConfig configures a WatchBridgeServer instance.
type WatchBridgeConfig struct {
	Bind            string
	Token           string // Never serialized or echoed in logs/responses.
	OSCTarget       string
	DropDir         string
	MaxDropMB       int
	ScreenshotDir   string
	AllowedPackages []string
	Version         string
	DeviceSerial    string
}

// WatchBridgeServer implements the local authenticated HTTP/JSON companion bridge.
type WatchBridgeServer struct {
	cfg             WatchBridgeConfig
	tokenDigest     [32]byte
	allowedPackages map[string]struct{}
	runner          cli.CommandRunner
	hooks           Hooks

	mu        sync.RWMutex
	heartRate *HeartRateState
	focus     *FocusState
}

// NewWatchBridgeServer builds a validated WatchBridgeServer ready to serve HTTP requests.
func NewWatchBridgeServer(cfg WatchBridgeConfig, runner cli.CommandRunner, hooks Hooks) (*WatchBridgeServer, error) {
	if strings.TrimSpace(cfg.Token) == "" {
		return nil, fmt.Errorf("bridge bearer token must not be empty")
	}
	dropDir, err := ValidateDropDir(cfg.DropDir)
	if err != nil {
		return nil, err
	}
	cfg.DropDir = dropDir
	if cfg.MaxDropMB < 1 || cfg.MaxDropMB > maxBridgeDropMB {
		return nil, fmt.Errorf("max-drop-mb must be between 1 and %d", maxBridgeDropMB)
	}
	allowed := make(map[string]struct{}, len(cfg.AllowedPackages))
	for _, rawPkg := range cfg.AllowedPackages {
		pkg := strings.TrimSpace(rawPkg)
		if pkg == "" {
			continue
		}
		if err := ValidateAndroidPackageName(pkg); err != nil {
			return nil, fmt.Errorf("invalid --allow-package entry: %w", err)
		}
		allowed[pkg] = struct{}{}
	}
	if cfg.ScreenshotDir == "" {
		cfg.ScreenshotDir = filepath.Join(hooks.tempDir(), "spacepro-watch-shots")
	}
	if cfg.Version == "" {
		cfg.Version = "0.3.0"
	}
	if runner == nil {
		runner = cli.OSRunner{}
	}
	return &WatchBridgeServer{
		cfg:             cfg,
		tokenDigest:     sha256.Sum256([]byte(cfg.Token)),
		allowedPackages: allowed,
		runner:          runner,
		hooks:           hooks,
	}, nil
}

func newWatchBridgeCmd(app *cli.App, hooks Hooks) *cobra.Command {
	bridgeCmd := cli.NewGroupCommand(
		"watch-bridge",
		"Local authenticated HTTP/JSON & VRChat OSC bridge for Apple Watch Shortcuts, watchOS apps, and iOS Share Sheet",
		"Runs an authenticated local bridge built around Apple Watch Shortcuts' 3-5s wrist-drop budget and Apple TN3135 (URLSession HTTP/JSON over LAN/Tailscale).",
	)
	bridgeCmd.AddCommand(newWatchBridgeServeCmd(app, hooks))
	return bridgeCmd
}

func newWatchBridgeServeCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		bindAddr      string
		tokenEnv      string
		oscTarget     string
		dropDir       string
		maxDropMB     int
		allowPackages []string
		screenshotDir string
	)

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the authenticated Apple Watch / iOS HTTP/JSON bridge (use --dry-run to preview plan, --confirm to bind)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			host, _, err := net.SplitHostPort(strings.TrimSpace(bindAddr))
			if err != nil {
				return cli.ValidationError("INVALID_BIND_ADDR", fmt.Sprintf("Invalid --bind address %q: %v", bindAddr, err)).
					WithRemediation("Use host:port such as 127.0.0.1:18765.")
			}
			cleanDropDir, err := ValidateDropDir(dropDir)
			if err != nil {
				return cli.ValidationError("INVALID_DROP_DIR", err.Error())
			}
			if maxDropMB < 1 || maxDropMB > maxBridgeDropMB {
				return cli.ValidationError("INVALID_MAX_DROP_MB", fmt.Sprintf("--max-drop-mb must be between 1 and %d.", maxBridgeDropMB))
			}
			oscTarget = strings.TrimSpace(oscTarget)
			if oscTarget != "" {
				if _, _, oerr := net.SplitHostPort(oscTarget); oerr != nil {
					return cli.ValidationError("INVALID_OSC_TARGET", fmt.Sprintf("Invalid --osc-target %q: %v", oscTarget, oerr)).
						WithRemediation("Use UDP host:port such as 127.0.0.1:9000.")
				}
			}

			cleanedPkgs := make([]string, 0, len(allowPackages))
			seenPkg := map[string]bool{}
			for _, p := range allowPackages {
				p = strings.TrimSpace(p)
				if p == "" {
					continue
				}
				if perr := ValidateAndroidPackageName(p); perr != nil {
					return cli.ValidationError("INVALID_ALLOW_PACKAGE", perr.Error())
				}
				if !seenPkg[p] {
					seenPkg[p] = true
					cleanedPkgs = append(cleanedPkgs, p)
				}
			}
			sort.Strings(cleanedPkgs)

			tokenEnv = strings.TrimSpace(tokenEnv)
			if tokenEnv == "" {
				tokenEnv = defaultBridgeTokenEnv
			}
			token := ""
			if app.Getenv != nil {
				token = strings.TrimSpace(app.Getenv(tokenEnv))
			}

			if strings.TrimSpace(screenshotDir) == "" {
				screenshotDir = filepath.Join(hooks.tempDir(), "spacepro-watch-shots")
			}

			loopback := isLoopbackHost(host)
			nonLoopbackWarn := ""
			if !loopback {
				nonLoopbackWarn = fmt.Sprintf("Bind address %q listens on a non-loopback interface without built-in TLS. Prefer --bind 127.0.0.1:18765 behind Tailscale Serve / HTTPS reverse proxy, or restrict LAN firewall rules.", bindAddr)
			}
			weakWarn := ""
			if token != "" && len(token) < 16 {
				weakWarn = fmt.Sprintf("Token in %s is shorter than 16 characters; generate a strong secret via `openssl rand -hex 24`.", tokenEnv)
			}

			plan := WatchBridgePlan{
				DryRun:             app.Options.DryRun,
				Service:            watchBridgeServiceName,
				Bind:               strings.TrimSpace(bindAddr),
				LoopbackOnly:       loopback,
				NonLoopbackWarning: nonLoopbackWarn,
				TokenEnv:           tokenEnv,
				TokenConfigured:    token != "",
				TokenWeakWarning:   weakWarn,
				OSCTarget:          oscTarget,
				DropDir:            cleanDropDir,
				MaxDropMB:          maxDropMB,
				ScreenshotDir:      screenshotDir,
				AllowedPackages:    cleanedPkgs,
				Endpoints:          watchBridgeEndpointCatalog(),
				SecurityGuards: []string{
					"Constant-time Bearer token auth (SHA-256 + subtle.ConstantTimeCompare) on all /v1/* routes except GET /v1/health",
					"Token is read exclusively from environment variable and never logged or echoed",
					"Strict package allowlist (--allow-package) + Android package regex validation on POST /v1/action/launch",
					"Built-in secret/OTP/password guard returning HTTP 422 on POST /v1/clipboard/push",
					"Strict filename sanitization (filepath.Base, rejects '..' & control chars), size cap, and 0600 temp staging on POST /v1/drop",
					"Pure-Go OSC 1.0 UDP forwarding (/avatar/parameters/HeartRate & HeartRateFloat) when --osc-target is set",
				},
			}

			if app.Options.DryRun {
				return app.WriteResult(cmd, nil, plan, func(w io.Writer, color bool) {
					renderWatchBridgePlanHuman(w, plan, color)
				})
			}

			if err := app.RequireConfirm(
				"start Apple Watch HTTP bridge on "+plan.Bind,
				fmt.Sprintf("spacepro apple watch-bridge serve --bind %s --confirm", plan.Bind),
			); err != nil {
				return err
			}

			if token == "" {
				return cli.AuthError(
					"BRIDGE_TOKEN_MISSING",
					fmt.Sprintf("Bearer token environment variable %s is empty or unset.", tokenEnv),
					fmt.Sprintf("Generate a token (`export %s=$(openssl rand -hex 24)`) and re-run with --confirm.", tokenEnv),
					"spacepro apple watch-bridge serve --dry-run --json",
				)
			}

			srv, err := NewWatchBridgeServer(WatchBridgeConfig{
				Bind:            plan.Bind,
				Token:           token,
				OSCTarget:       oscTarget,
				DropDir:         cleanDropDir,
				MaxDropMB:       maxDropMB,
				ScreenshotDir:   screenshotDir,
				AllowedPackages: cleanedPkgs,
				Version:         app.Version,
				DeviceSerial:    app.DeviceSerial(),
			}, app.Runner, hooks)
			if err != nil {
				return cli.ValidationError("BRIDGE_INIT_FAILED", err.Error())
			}

			ln, err := hooks.listen("tcp", plan.Bind)
			if err != nil {
				return cli.RuntimeError("BRIDGE_LISTEN_FAILED", fmt.Sprintf("Failed to bind %s: %v", plan.Bind, err), err)
			}
			defer ln.Close()

			httpSrv := &http.Server{
				Handler:           srv.Handler(),
				ReadHeaderTimeout: 3 * time.Second,
				ReadTimeout:       15 * time.Second,
				WriteTimeout:      15 * time.Second,
				IdleTimeout:       30 * time.Second,
			}

			if !app.IsJSON() {
				cli.PrintHeader(app.Out, "Apple Watch Companion Bridge Running", app.UseColor())
				cli.PrintKV(app.Out, "Listen", ln.Addr().String())
				cli.PrintKV(app.Out, "Auth Env", tokenEnv+" (configured; value redacted)")
				if oscTarget != "" {
					cli.PrintKV(app.Out, "VRChat OSC Target", oscTarget)
				}
				if nonLoopbackWarn != "" {
					cli.PrintWarning(app.Out, nonLoopbackWarn, app.UseColor())
				}
				if weakWarn != "" {
					cli.PrintWarning(app.Out, weakWarn, app.UseColor())
				}
				cli.PrintHint(app.Out, "Press Ctrl+C to stop cleanly.", app.UseColor())
			}

			ctx := cmd.Context()
			errCh := make(chan error, 1)
			go func() {
				if serr := httpSrv.Serve(ln); serr != nil && !errors.Is(serr, http.ErrServerClosed) {
					errCh <- serr
					return
				}
				errCh <- nil
			}()

			select {
			case <-ctx.Done():
				shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()
				_ = httpSrv.Shutdown(shutCtx)
				<-errCh
				return nil
			case serr := <-errCh:
				if serr != nil {
					return cli.RuntimeError("BRIDGE_SERVE_FAILED", fmt.Sprintf("Watch bridge stopped with error: %v", serr), serr)
				}
				return nil
			}
		},
	}

	cmd.Flags().StringVar(&bindAddr, "bind", defaultBridgeBind, "Listen address (prefer 127.0.0.1:18765 behind Tailscale Serve / TLS)")
	cmd.Flags().StringVar(&tokenEnv, "token-env", defaultBridgeTokenEnv, "Environment variable name holding the Bearer token (never echoed)")
	cmd.Flags().StringVar(&oscTarget, "osc-target", "", "Optional UDP host:port (e.g. 127.0.0.1:9000) to forward Watch Heart Rate via OSC 1.0")
	cmd.Flags().StringVar(&dropDir, "drop-dir", defaultBridgeDropDir, "Headset destination directory for POST /v1/drop uploads")
	cmd.Flags().IntVar(&maxDropMB, "max-drop-mb", defaultBridgeMaxDropMB, "Maximum file upload size in MiB for POST /v1/drop")
	cmd.Flags().StringSliceVar(&allowPackages, "allow-package", nil, "Repeatable allowlist of Android package names permitted for POST /v1/action/launch")
	cmd.Flags().StringVar(&screenshotDir, "screenshot-dir", "", "Local directory to stage PNG screenshots captured via POST /v1/action/screenshot")
	cli.AnnotateMutating(cmd, true)
	return cmd
}

func watchBridgeEndpointCatalog() []EndpointSpec {
	return []EndpointSpec{
		{Method: "GET", Path: "/v1/health", AuthRequired: false, Summary: "Fast liveness check (<5ms)"},
		{Method: "GET", Path: "/v1/status", AuthRequired: true, Summary: "Headset wear/wake/battery/foreground + latest Watch Heart Rate & Focus state"},
		{Method: "POST", Path: "/v1/action/recenter", AuthRequired: true, Summary: "Recenter headset view via allowlisted command"},
		{Method: "POST", Path: "/v1/action/screenshot", AuthRequired: true, Summary: "Capture validated PNG screenshot via ADB into staging directory"},
		{Method: "POST", Path: "/v1/action/ping", AuthRequired: true, Summary: "Find-My-Headset wake + notification cue"},
		{Method: "POST", Path: "/v1/action/focus", AuthRequired: true, Summary: "Sync macOS Focus Automation {mode, active} -> headset Do-Not-Disturb"},
		{Method: "POST", Path: "/v1/action/launch", AuthRequired: true, Summary: "Launch ONLY allowlisted Android package name (--allow-package)"},
		{Method: "POST", Path: "/v1/clipboard/push", AuthRequired: true, Summary: "Push plaintext to headset clipboard with built-in secret/OTP guard (HTTP 422 on secrets)"},
		{Method: "POST", Path: "/v1/heartrate", AuthRequired: true, Summary: "Ingest Watch BPM (25..240) and forward VRChat OSC 1.0 UDP packets if --osc-target set"},
		{Method: "POST", Path: "/v1/drop", AuthRequired: true, Summary: "Accept multipart or base64 JSON file drop from iOS Share Sheet / Finder and push via ADB"},
	}
}

func isLoopbackHost(host string) bool {
	h := strings.TrimSpace(strings.ToLower(host))
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// Handler returns the HTTP handler with constant-time Bearer auth and all `/v1/*` routes.
func (s *WatchBridgeServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/health", s.handleHealth)
	mux.HandleFunc("/v1/status", s.requireAuth(s.handleStatus))
	mux.HandleFunc("/v1/action/recenter", s.requireAuth(s.handleRecenter))
	mux.HandleFunc("/v1/action/screenshot", s.requireAuth(s.handleScreenshot))
	mux.HandleFunc("/v1/action/ping", s.requireAuth(s.handlePing))
	mux.HandleFunc("/v1/action/focus", s.requireAuth(s.handleFocus))
	mux.HandleFunc("/v1/action/launch", s.requireAuth(s.handleLaunch))
	mux.HandleFunc("/v1/clipboard/push", s.requireAuth(s.handleClipboardPush))
	mux.HandleFunc("/v1/heartrate", s.requireAuth(s.handleHeartRate))
	mux.HandleFunc("/v1/drop", s.requireAuth(s.handleDrop))
	return mux
}

func (s *WatchBridgeServer) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
		scheme, token, ok := strings.Cut(authHeader, " ")
		if !ok || !strings.EqualFold(strings.TrimSpace(scheme), "Bearer") {
			w.Header().Set("WWW-Authenticate", `Bearer realm="spacepro-watch-bridge"`)
			writeBridgeJSON(w, http.StatusUnauthorized, map[string]any{
				"ok":    false,
				"code":  "UNAUTHORIZED",
				"error": "missing or invalid Bearer token",
			})
			return
		}
		providedDigest := sha256.Sum256([]byte(strings.TrimSpace(token)))
		if subtle.ConstantTimeCompare(providedDigest[:], s.tokenDigest[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="spacepro-watch-bridge"`)
			writeBridgeJSON(w, http.StatusUnauthorized, map[string]any{
				"ok":    false,
				"code":  "UNAUTHORIZED",
				"error": "invalid Bearer token",
			})
			return
		}
		next(w, r)
	}
}

func (s *WatchBridgeServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeBridgeMethodNotAllowed(w, http.MethodGet)
		return
	}
	writeBridgeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"service":   watchBridgeServiceName,
		"version":   s.cfg.Version,
		"timestamp": s.hooks.now().UTC().Format(time.RFC3339),
	})
}

func (s *WatchBridgeServer) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeBridgeMethodNotAllowed(w, http.MethodGet)
		return
	}
	// Keep ADB probe bounded so Apple Watch Shortcuts always finish well inside its 3-5s budget.
	probeCtx, cancel := context.WithTimeout(r.Context(), 2500*time.Millisecond)
	defer cancel()

	headset := s.probeHeadsetStatus(probeCtx)

	s.mu.RLock()
	var hrCopy *HeartRateState
	if s.heartRate != nil {
		cp := *s.heartRate
		hrCopy = &cp
	}
	var focusCopy *FocusState
	if s.focus != nil {
		cp := *s.focus
		focusCopy = &cp
	}
	s.mu.RUnlock()

	writeBridgeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"service":    watchBridgeServiceName,
		"timestamp":  s.hooks.now().UTC().Format(time.RFC3339),
		"headset":    headset,
		"heart_rate": hrCopy,
		"focus":      focusCopy,
	})
}

var (
	reWakefulness = regexp.MustCompile(`mWakefulness=(\w+)`)
	reBatteryLvl  = regexp.MustCompile(`(?m)^\s*level:\s*(\d+)`)
	reCurrentFoc  = regexp.MustCompile(`mCurrentFocus=Window\{[^\}]*\s+([^\s\}]+)\}`)
)

func (s *WatchBridgeServer) probeHeadsetStatus(ctx context.Context) HeadsetStatusSummary {
	client, _, err := adb.NewClient(s.runner, s.cfg.DeviceSerial).ResolveClient(ctx)
	if err != nil {
		return HeadsetStatusSummary{Connected: false, Error: err.Error()}
	}
	st := HeadsetStatusSummary{Connected: true}

	if out, err := client.Shell(ctx, "dumpsys power"); err == nil {
		if m := reWakefulness.FindStringSubmatch(out); m != nil {
			st.Wakefulness = m[1]
		}
		if strings.Contains(out, "mProximityPositive=true") {
			v := true
			st.Worn = &v
		} else if strings.Contains(out, "mProximityPositive=false") {
			v := false
			st.Worn = &v
		}
	}
	if out, err := client.Shell(ctx, "dumpsys battery"); err == nil {
		if m := reBatteryLvl.FindStringSubmatch(out); m != nil {
			if n, perr := strconv.Atoi(m[1]); perr == nil {
				st.BatteryLevel = &n
			}
		}
	}
	if out, err := client.Shell(ctx, "dumpsys window"); err == nil {
		if m := reCurrentFoc.FindStringSubmatch(out); m != nil {
			st.Foreground = m[1]
		}
	}
	return st
}

func (s *WatchBridgeServer) handleRecenter(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeBridgeMethodNotAllowed(w, http.MethodPost)
		return
	}
	ctx := r.Context()
	if _, err := s.runner.LookPath("pico-cli"); err == nil {
		args := []string{"app-function", "view", "recenter", "--format", "json"}
		if s.cfg.DeviceSerial != "" {
			args = append(args, "--device", s.cfg.DeviceSerial)
		}
		if _, rerr := s.runner.Run(ctx, "pico-cli", args...); rerr == nil {
			writeBridgeJSON(w, http.StatusOK, map[string]any{
				"ok":      true,
				"action":  "recenter",
				"backend": "pico-cli",
			})
			return
		}
	}

	client, _, err := adb.NewClient(s.runner, s.cfg.DeviceSerial).ResolveClient(ctx)
	if err != nil {
		writeBridgeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok":    false,
			"code":  "HEADSET_UNAVAILABLE",
			"error": err.Error(),
		})
		return
	}
	if _, err := client.Shell(ctx, "am broadcast -a com.picovr.intent.action.RECENTER"); err != nil {
		writeBridgeJSON(w, http.StatusBadGateway, map[string]any{
			"ok":    false,
			"code":  "RECENTER_FAILED",
			"error": err.Error(),
		})
		return
	}
	writeBridgeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"action":  "recenter",
		"backend": "adb-intent",
	})
}

func (s *WatchBridgeServer) handleScreenshot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeBridgeMethodNotAllowed(w, http.MethodPost)
		return
	}
	ctx := r.Context()
	client, _, err := adb.NewClient(s.runner, s.cfg.DeviceSerial).ResolveClient(ctx)
	if err != nil {
		writeBridgeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok":    false,
			"code":  "HEADSET_UNAVAILABLE",
			"error": err.Error(),
		})
		return
	}
	if err := os.MkdirAll(s.cfg.ScreenshotDir, 0o700); err != nil {
		writeBridgeJSON(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"code":  "SCREENSHOT_DIR_FAILED",
			"error": err.Error(),
		})
		return
	}
	filename := fmt.Sprintf("watch-shot-%d.png", s.hooks.now().UTC().UnixNano())
	outPath := filepath.Join(s.cfg.ScreenshotDir, filename)
	shot, err := client.CapturePNG(ctx, outPath, 0, 0)
	if err != nil {
		status := http.StatusBadGateway
		if ce := cli.AsCLIError(err); ce.ExitCode == cli.ExitConflict {
			status = http.StatusConflict
		}
		writeBridgeJSON(w, status, map[string]any{
			"ok":    false,
			"code":  "SCREENSHOT_FAILED",
			"error": err.Error(),
		})
		return
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		writeBridgeJSON(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"code":  "SCREENSHOT_READ_FAILED",
			"error": err.Error(),
		})
		return
	}
	sum := sha256.Sum256(raw)
	writeBridgeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"action":   "screenshot",
		"path":     outPath,
		"filename": shot.File,
		"width":    shot.Width,
		"height":   shot.Height,
		"bytes":    len(raw),
		"sha256":   hex.EncodeToString(sum[:]),
	})
}

func (s *WatchBridgeServer) handlePing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeBridgeMethodNotAllowed(w, http.MethodPost)
		return
	}
	ctx := r.Context()
	client, _, err := adb.NewClient(s.runner, s.cfg.DeviceSerial).ResolveClient(ctx)
	if err != nil {
		writeBridgeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok":    false,
			"code":  "HEADSET_UNAVAILABLE",
			"error": err.Error(),
		})
		return
	}
	if _, err := client.Shell(ctx, "input keyevent KEYCODE_WAKEUP"); err != nil {
		writeBridgeJSON(w, http.StatusBadGateway, map[string]any{
			"ok":    false,
			"code":  "PING_WAKE_FAILED",
			"error": err.Error(),
		})
		return
	}
	// Best-effort headset toast/notification cue (non-fatal if shell notification posting is restricted).
	_, cueErr := client.Shell(ctx, "cmd notification post -S bigtext -t 'Space Pro Ping' 'spacepro.ping' 'Find My Headset ping triggered from Apple Watch'")
	writeBridgeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"action":       "ping",
		"woke":         true,
		"cue_notified": cueErr == nil,
	})
}

func (s *WatchBridgeServer) handleFocus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeBridgeMethodNotAllowed(w, http.MethodPost)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var req struct {
		Mode   string `json:"mode"`
		Active bool   `json:"active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"code":  "INVALID_JSON",
			"error": "expected JSON body {mode: string, active: bool}",
		})
		return
	}
	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = "Do Not Disturb"
	}
	if len(mode) > 64 {
		writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"code":  "INVALID_MODE",
			"error": "focus mode must be <= 64 characters",
		})
		return
	}

	dndArg := "off"
	if req.Active {
		dndArg = "on"
	}

	updatedAt := s.hooks.now().UTC().Format(time.RFC3339)
	s.mu.Lock()
	s.focus = &FocusState{
		Mode:      mode,
		Active:    req.Active,
		UpdatedAt: updatedAt,
	}
	s.mu.Unlock()

	headsetApplied := false
	headsetErr := ""
	if client, _, err := adb.NewClient(s.runner, s.cfg.DeviceSerial).ResolveClient(r.Context()); err == nil {
		if _, serr := client.Shell(r.Context(), "cmd notification set_dnd "+dndArg); serr == nil {
			headsetApplied = true
		} else {
			headsetErr = serr.Error()
		}
	} else {
		headsetErr = err.Error()
	}

	resp := map[string]any{
		"ok":              true,
		"mode":            mode,
		"active":          req.Active,
		"dnd_state":       dndArg,
		"headset_applied": headsetApplied,
		"updated_at":      updatedAt,
	}
	if headsetErr != "" {
		resp["headset_warning"] = headsetErr
	}
	writeBridgeJSON(w, http.StatusOK, resp)
}

func (s *WatchBridgeServer) handleLaunch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeBridgeMethodNotAllowed(w, http.MethodPost)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var req struct {
		Package string `json:"package"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"code":  "INVALID_JSON",
			"error": "expected JSON body {package: string}",
		})
		return
	}
	pkg := strings.TrimSpace(req.Package)
	if err := ValidateAndroidPackageName(pkg); err != nil {
		writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"code":  "INVALID_PACKAGE_NAME",
			"error": err.Error(),
		})
		return
	}
	if _, ok := s.allowedPackages[pkg]; !ok {
		writeBridgeJSON(w, http.StatusForbidden, map[string]any{
			"ok":    false,
			"code":  "PACKAGE_NOT_ALLOWLISTED",
			"error": fmt.Sprintf("package %q is not in --allow-package allowlist", pkg),
		})
		return
	}

	client, _, err := adb.NewClient(s.runner, s.cfg.DeviceSerial).ResolveClient(r.Context())
	if err != nil {
		writeBridgeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok":    false,
			"code":  "HEADSET_UNAVAILABLE",
			"error": err.Error(),
		})
		return
	}
	// pkg is validated by strict Android package regex AND matched against exact allowlist.
	if _, err := client.Shell(r.Context(), "monkey -p "+pkg+" -c android.intent.category.LAUNCHER 1"); err != nil {
		writeBridgeJSON(w, http.StatusBadGateway, map[string]any{
			"ok":    false,
			"code":  "LAUNCH_FAILED",
			"error": err.Error(),
		})
		return
	}
	writeBridgeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"action":   "launch",
		"package":  pkg,
		"launched": true,
	})
}

func (s *WatchBridgeServer) handleClipboardPush(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeBridgeMethodNotAllowed(w, http.MethodPost)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	var req struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"code":  "INVALID_JSON",
			"error": "expected JSON body {text: string}",
		})
		return
	}
	if strings.TrimSpace(req.Text) == "" {
		writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"code":  "EMPTY_CLIPBOARD_TEXT",
			"error": "text must not be empty",
		})
		return
	}
	if len(req.Text) > defaultClipboardMaxBytes {
		writeBridgeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{
			"ok":    false,
			"code":  "CLIPBOARD_TOO_LARGE",
			"error": fmt.Sprintf("text exceeds %d bytes limit", defaultClipboardMaxBytes),
		})
		return
	}

	// Secret/OTP/password guard: reject sensitive material with HTTP 422 and never echo input.
	scan := ScanClipboardSecret(req.Text, false)
	if scan.Blocked {
		writeBridgeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"ok":     false,
			"code":   "CLIPBOARD_SECRET_BLOCKED",
			"rule":   scan.Rule,
			"error":  scan.Reason,
		})
		return
	}

	backend, err := pushHeadsetClipboard(r.Context(), s.runner, s.cfg.DeviceSerial, req.Text)
	if err != nil {
		writeBridgeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok":    false,
			"code":  "CLIPBOARD_PUSH_FAILED",
			"error": err.Error(),
		})
		return
	}

	sum := sha256.Sum256([]byte(req.Text))
	writeBridgeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"pushed":  true,
		"backend": backend,
		"bytes":   len(req.Text),
		"sha256":  hex.EncodeToString(sum[:]),
	})
}

func (s *WatchBridgeServer) handleHeartRate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeBridgeMethodNotAllowed(w, http.MethodPost)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var req struct {
		BPM    int    `json:"bpm"`
		Zone   string `json:"zone"`
		Source string `json:"source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"code":  "INVALID_JSON",
			"error": "expected JSON body {bpm: int, zone?: string, source?: string}",
		})
		return
	}
	if req.BPM < 25 || req.BPM > 240 {
		writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"code":  "INVALID_BPM",
			"error": "bpm must be in valid physiological range 25..240",
		})
		return
	}
	zone := strings.TrimSpace(req.Zone)
	if zone == "" {
		zone = classifyHeartRateZone(req.BPM)
	}
	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = "apple-watch"
	}

	updatedAt := s.hooks.now().UTC().Format(time.RFC3339)
	s.mu.Lock()
	s.heartRate = &HeartRateState{
		BPM:       req.BPM,
		Zone:      zone,
		Source:    source,
		UpdatedAt: updatedAt,
	}
	s.mu.Unlock()

	oscForwarded := false
	oscErr := ""
	if s.cfg.OSCTarget != "" {
		pkts, perr := BuildVRChatHeartRateOSCPackets(req.BPM)
		if perr != nil {
			oscErr = perr.Error()
		} else {
			allOK := true
			for _, pkt := range pkts {
				if serr := s.hooks.sendUDP(s.cfg.OSCTarget, pkt); serr != nil {
					allOK = false
					oscErr = serr.Error()
					break
				}
			}
			oscForwarded = allOK
		}
	}

	resp := map[string]any{
		"ok":            true,
		"bpm":           req.BPM,
		"zone":          zone,
		"source":        source,
		"updated_at":    updatedAt,
		"osc_forwarded": oscForwarded,
	}
	if s.cfg.OSCTarget != "" {
		resp["osc_target"] = s.cfg.OSCTarget
	}
	if oscErr != "" {
		resp["osc_error"] = oscErr
	}
	writeBridgeJSON(w, http.StatusOK, resp)
}

func classifyHeartRateZone(bpm int) string {
	switch {
	case bpm < 60:
		return "rest"
	case bpm < 100:
		return "warm_up"
	case bpm < 130:
		return "fat_burn"
	case bpm < 160:
		return "cardio"
	default:
		return "peak"
	}
}

func (s *WatchBridgeServer) handleDrop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeBridgeMethodNotAllowed(w, http.MethodPost)
		return
	}

	maxBytes := int64(s.cfg.MaxDropMB) * 1024 * 1024
	// Allow overhead for multipart boundaries or base64 encoding (~4/3x + 1 MiB framing).
	maxHTTPBody := maxBytes + maxBytes/3 + (1 << 20)
	r.Body = http.MaxBytesReader(w, r.Body, maxHTTPBody)

	ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
	var (
		rawFilename string
		data        []byte
		err         error
	)

	if strings.HasPrefix(ct, "multipart/form-data") {
		if err = r.ParseMultipartForm(4 << 20); err != nil {
			if isMaxBytesError(err) {
				writeBridgeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{
					"ok":    false,
					"code":  "DROP_TOO_LARGE",
					"error": fmt.Sprintf("upload exceeds %d MiB limit", s.cfg.MaxDropMB),
				})
				return
			}
			writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
				"ok":    false,
				"code":  "INVALID_MULTIPART",
				"error": err.Error(),
			})
			return
		}
		if r.MultipartForm != nil {
			defer r.MultipartForm.RemoveAll()
		}
		file, hdr, ferr := r.FormFile("file")
		if ferr != nil {
			writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
				"ok":    false,
				"code":  "MISSING_FILE_FIELD",
				"error": "multipart form must include a 'file' field",
			})
			return
		}
		defer file.Close()
		rawFilename = strings.TrimSpace(r.FormValue("filename"))
		if rawFilename == "" && hdr != nil {
			rawFilename = hdr.Filename
		}
		data, err = io.ReadAll(io.LimitReader(file, maxBytes+1))
		if err != nil {
			writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
				"ok":    false,
				"code":  "DROP_READ_FAILED",
				"error": err.Error(),
			})
			return
		}
	} else {
		var req struct {
			Filename      string `json:"filename"`
			ContentBase64 string `json:"content_base64"`
		}
		if derr := json.NewDecoder(r.Body).Decode(&req); derr != nil {
			if isMaxBytesError(derr) {
				writeBridgeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{
					"ok":    false,
					"code":  "DROP_TOO_LARGE",
					"error": fmt.Sprintf("upload exceeds %d MiB limit", s.cfg.MaxDropMB),
				})
				return
			}
			writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
				"ok":    false,
				"code":  "INVALID_JSON",
				"error": "expected multipart/form-data (field 'file') or JSON {filename, content_base64}",
			})
			return
		}
		rawFilename = req.Filename
		data, err = base64.StdEncoding.DecodeString(strings.TrimSpace(req.ContentBase64))
		if err != nil {
			writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
				"ok":    false,
				"code":  "INVALID_BASE64",
				"error": "content_base64 is not valid base64",
			})
			return
		}
	}

	filename, err := SanitizeDropFilename(rawFilename)
	if err != nil {
		writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"code":  "INVALID_FILENAME",
			"error": err.Error(),
		})
		return
	}
	if len(data) == 0 {
		writeBridgeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"code":  "EMPTY_PAYLOAD",
			"error": "file payload must not be empty",
		})
		return
	}
	if int64(len(data)) > maxBytes {
		writeBridgeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{
			"ok":    false,
			"code":  "DROP_TOO_LARGE",
			"error": fmt.Sprintf("decoded file (%d bytes) exceeds --max-drop-mb=%d limit", len(data), s.cfg.MaxDropMB),
		})
		return
	}

	tmpDir, err := os.MkdirTemp(s.hooks.tempDir(), "spacepro-drop-*")
	if err != nil {
		writeBridgeJSON(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"code":  "DROP_STAGE_FAILED",
			"error": err.Error(),
		})
		return
	}
	defer os.RemoveAll(tmpDir)

	localFile := filepath.Join(tmpDir, filename)
	if err := os.WriteFile(localFile, data, 0o600); err != nil {
		writeBridgeJSON(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"code":  "DROP_STAGE_WRITE_FAILED",
			"error": err.Error(),
		})
		return
	}

	client, _, err := adb.NewClient(s.runner, s.cfg.DeviceSerial).ResolveClient(r.Context())
	if err != nil {
		writeBridgeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok":    false,
			"code":  "HEADSET_UNAVAILABLE",
			"error": err.Error(),
		})
		return
	}
	if _, err := client.Shell(r.Context(), "mkdir -p "+s.cfg.DropDir); err != nil {
		writeBridgeJSON(w, http.StatusBadGateway, map[string]any{
			"ok":    false,
			"code":  "DROP_MKDIR_FAILED",
			"error": err.Error(),
		})
		return
	}
	remotePath := s.cfg.DropDir + "/" + filename
	if err := client.Push(r.Context(), localFile, remotePath); err != nil {
		writeBridgeJSON(w, http.StatusBadGateway, map[string]any{
			"ok":    false,
			"code":  "DROP_PUSH_FAILED",
			"error": err.Error(),
		})
		return
	}

	sum := sha256.Sum256(data)
	writeBridgeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"filename":    filename,
		"bytes":       len(data),
		"sha256":      hex.EncodeToString(sum[:]),
		"remote_path": remotePath,
	})
}

func isMaxBytesError(err error) bool {
	var mbe *http.MaxBytesError
	return errors.As(err, &mbe)
}

func writeBridgeMethodNotAllowed(w http.ResponseWriter, allowed string) {
	w.Header().Set("Allow", allowed)
	writeBridgeJSON(w, http.StatusMethodNotAllowed, map[string]any{
		"ok":    false,
		"code":  "METHOD_NOT_ALLOWED",
		"error": fmt.Sprintf("method not allowed; expected %s", allowed),
	})
}

func writeBridgeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func renderWatchBridgePlanHuman(w io.Writer, p WatchBridgePlan, color bool) {
	cli.PrintHeader(w, "Apple Watch Companion Bridge Plan (Dry Run)", color)
	cli.PrintKV(w, "Service", p.Service)
	cli.PrintKV(w, "Bind Address", p.Bind)
	cli.PrintKV(w, "Loopback Only", fmt.Sprintf("%t", p.LoopbackOnly))
	cli.PrintKV(w, "Auth Token Env", fmt.Sprintf("%s (configured=%t)", p.TokenEnv, p.TokenConfigured))
	if p.OSCTarget != "" {
		cli.PrintKV(w, "VRChat OSC Target", p.OSCTarget)
	}
	cli.PrintKV(w, "Drop Dir", fmt.Sprintf("%s (max %d MiB)", p.DropDir, p.MaxDropMB))
	cli.PrintKV(w, "Allowed Packages", fmt.Sprintf("%d configured", len(p.AllowedPackages)))
	if p.NonLoopbackWarning != "" {
		cli.PrintWarning(w, p.NonLoopbackWarning, color)
	}
	if p.TokenWeakWarning != "" {
		cli.PrintWarning(w, p.TokenWeakWarning, color)
	}
	fmt.Fprintln(w)
	rows := make([][]string, 0, len(p.Endpoints))
	for _, ep := range p.Endpoints {
		auth := "Bearer"
		if !ep.AuthRequired {
			auth = "none"
		}
		rows = append(rows, []string{ep.Method, ep.Path, auth, ep.Summary})
	}
	cli.PrintTable(w, []string{"METHOD", "ENDPOINT", "AUTH", "DESCRIPTION"}, rows)
	fmt.Fprintln(w)
	cli.PrintHint(w, "Dry run: no socket bound. Export "+p.TokenEnv+" and re-run with --confirm to start serving.", color)
}
