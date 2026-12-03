package gazedrop

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const defaultGazeDropURL = "http://127.0.0.1:9499"

// DaemonProcess abstracts a spawned `gazedropd` process for tests.
type DaemonProcess interface {
	PID() int
	Stop() error
}

type osDaemonProcess struct {
	cmd *exec.Cmd
}

func (p *osDaemonProcess) PID() int {
	if p.cmd != nil && p.cmd.Process != nil {
		return p.cmd.Process.Pid
	}
	return 0
}

func (p *osDaemonProcess) Stop() error {
	if p.cmd != nil && p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
		_ = p.cmd.Wait()
	}
	return nil
}

// Hooks allows deterministic offline testing of `spacepro gazedrop`.
type Hooks struct {
	HTTPClient    *http.Client
	SpawnDaemon   func(ctx context.Context, bin string, args []string, detach bool) (DaemonProcess, error)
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

func (h Hooks) spawnDaemon(ctx context.Context, bin string, args []string, detach bool) (DaemonProcess, error) {
	if h.SpawnDaemon != nil {
		return h.SpawnDaemon(ctx, bin, args, detach)
	}
	var cmd *exec.Cmd
	if detach {
		cmd = exec.Command(bin, args...)
		cmd.Stdin = nil
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
	} else {
		cmd = exec.CommandContext(ctx, bin, args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	if detach {
		go func() { _ = cmd.Wait() }()
	}
	return &osDaemonProcess{cmd: cmd}, nil
}

// RegisterGazeDropCommands registers `spacepro gazedrop {run,status,peers,send,tunnel}` on root.
func RegisterGazeDropCommands(root *cobra.Command, app *cli.App) {
	RegisterGazeDropCommandsWithHooks(root, app, defaultHooks)
}

// RegisterGazeDropCommandsWithHooks registers gazedrop commands with injectable test hooks.
func RegisterGazeDropCommandsWithHooks(root *cobra.Command, app *cli.App, hooks Hooks) {
	var baseURL string

	gdCmd := cli.NewGroupCommand(
		"gazedrop",
		"Manage GazeDrop XR (`gazedropd` :9499): LAN Kiroshi peer radar, file & Agent Context Capsule beaming, and wireless reverse tunnel",
		"",
	)
	gdCmd.PersistentFlags().StringVar(&baseURL, "url", "", "GazeDrop daemon base URL (default: GAZEDROP_URL or http://127.0.0.1:9499)")

	resolveURL := func() string {
		if strings.TrimSpace(baseURL) != "" {
			return strings.TrimRight(strings.TrimSpace(baseURL), "/")
		}
		if app.Getenv != nil {
			if env := strings.TrimSpace(app.Getenv("GAZEDROP_URL")); env != "" {
				return strings.TrimRight(env, "/")
			}
		}
		return defaultGazeDropURL
	}

	gdCmd.AddCommand(
		newRunCmd(app, hooks, resolveURL),
		newStatusCmd(app, hooks, resolveURL),
		newPeersCmd(app, hooks, resolveURL),
		newSendCmd(app, hooks, resolveURL),
		newTunnelCmd(app),
	)

	root.AddCommand(gdCmd)
}

// Wire types aligned 1:1 with GazeDrop XR v1 (`gazedrop-xr/docs/PROTOCOL.md`).

type ActiveAgent struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name,omitempty"`
	Status      string `json:"status,omitempty"`
	RepoName    string `json:"repo_name,omitempty"`
	Branch      string `json:"branch,omitempty"`
}

type IdentityCard struct {
	PeerID       string        `json:"peer_id"`
	DisplayName  string        `json:"display_name"`
	DeviceKind   string        `json:"device_kind"`
	AvatarColor  string        `json:"avatar_color,omitempty"`
	Hostname     string        `json:"hostname,omitempty"`
	Addresses    []string      `json:"addresses,omitempty"`
	Port         int           `json:"port,omitempty"`
	ActiveAgents []ActiveAgent `json:"active_agents,omitempty"`
	Capabilities []string      `json:"capabilities,omitempty"`
	Source       string        `json:"source,omitempty"`
}

type GazeSession struct {
	SessionID string `json:"session_id"`
	PeerID    string `json:"peer_id"`
	PeerName  string `json:"peer_name,omitempty"`
	Sigil     string `json:"sigil"`
	Status    string `json:"status"`
}

type HealthResponse struct {
	OK        bool           `json:"ok"`
	Version   string         `json:"version,omitempty"`
	PeerID    string         `json:"peer_id,omitempty"`
	Listen    string         `json:"listen,omitempty"`
	Peers     int            `json:"peers_count,omitempty"`
	Raw       map[string]any `json:"raw,omitempty"`
}

type StatusResult struct {
	URL          string          `json:"url"`
	Reachable    bool            `json:"reachable"`
	DaemonBinary string          `json:"daemon_binary,omitempty"`
	Health       *HealthResponse `json:"health,omitempty"`
	Self         *IdentityCard   `json:"self,omitempty"`
	Hint         string          `json:"hint,omitempty"`
}

type PeersResult struct {
	URL               string         `json:"url"`
	Self              *IdentityCard  `json:"self,omitempty"`
	Count             int            `json:"count"`
	Peers             []IdentityCard `json:"peers"`
	Sessions          []GazeSession  `json:"sessions,omitempty"`
	PendingInboxCount int            `json:"pending_inbox_count"`
	MDNSServices      []string       `json:"mdns_services,omitempty"`
}

type RunResult struct {
	DryRun         bool            `json:"dry_run"`
	URL            string          `json:"url"`
	Listen         string          `json:"listen"`
	DaemonBinary   string          `json:"daemon_binary,omitempty"`
	DaemonArgs     []string        `json:"daemon_args"`
	AlreadyRunning bool            `json:"already_running"`
	Detached       bool            `json:"detached"`
	PID            int             `json:"pid,omitempty"`
	Health         *HealthResponse `json:"health,omitempty"`
}

type SendResult struct {
	DryRun       bool           `json:"dry_run"`
	URL          string         `json:"url"`
	Endpoint     string         `json:"endpoint"`
	Kind         string         `json:"kind"` // file | capsule
	PeerID       string         `json:"peer_id,omitempty"`
	TargetURL    string         `json:"target_url,omitempty"`
	FilePath     string         `json:"file_path,omitempty"`
	SizeBytes    int64          `json:"size_bytes,omitempty"`
	SHA256       string         `json:"sha256,omitempty"`
	CWD          string         `json:"cwd,omitempty"`
	PromptIntent string         `json:"prompt_intent,omitempty"`
	Response     map[string]any `json:"response,omitempty"`
}

type TunnelResult struct {
	DryRun       bool     `json:"dry_run"`
	Mode         string   `json:"mode"`
	Action       string   `json:"action"`
	Port         int      `json:"port"`
	DeviceSerial string   `json:"device_serial,omitempty"`
	SSHHost      string   `json:"ssh_host,omitempty"`
	Command      []string `json:"command"`
	USBFFSWarn   string   `json:"usbffs_warning,omitempty"`
}

func discoverBinary(app *cli.App, hooks Hooks, explicit string) string {
	if strings.TrimSpace(explicit) != "" {
		return strings.TrimSpace(explicit)
	}
	if app.Getenv != nil {
		if envBin := strings.TrimSpace(app.Getenv("GAZEDROP_BIN")); envBin != "" {
			return envBin
		}
	}
	if p, err := app.Runner.LookPath("gazedropd"); err == nil && p != "" {
		return p
	}
	home := hooks.homeDir()
	candidates := []string{
		"../gazedrop-xr/daemon/bin/gazedropd",
		"../gazedrop-xr/daemon/gazedropd",
	}
	if home != "" {
		candidates = append(candidates,
			filepath.Join(home, "Developer", "Personal", "gazedrop-xr", "daemon", "bin", "gazedropd"),
			filepath.Join(home, "Developer", "Personal", "gazedrop-xr", "daemon", "gazedropd"),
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
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return HealthResponse{}, err
	}
	var h HealthResponse
	_ = json.Unmarshal(raw, &h)
	var m map[string]any
	if json.Unmarshal(raw, &m) == nil {
		h.Raw = m
		if !h.OK {
			if st, ok := m["status"].(string); ok && strings.EqualFold(st, "ok") {
				h.OK = true
			}
		}
	}
	return h, nil
}

func fetchSelf(ctx context.Context, client *http.Client, baseURL string) *IdentityCard {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/v1/self", nil)
	if err != nil {
		return nil
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil
	}
	var card IdentityCard
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&card) == nil && card.PeerID != "" {
		return &card
	}
	return nil
}

func newStatusCmd(app *cli.App, hooks Hooks, resolveURL func() string) *cobra.Command {
	var requireRunning bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Check GazeDrop XR daemon (`gazedropd` :9499) health, local IdentityCard, and discovered binary",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			u := resolveURL()
			bin := discoverBinary(app, hooks, "")
			res := StatusResult{
				URL:          u,
				DaemonBinary: bin,
			}
			h, err := fetchHealth(ctx, hooks.httpClient(), u)
			if err != nil {
				res.Hint = "GazeDrop daemon is not reachable. Start it with `spacepro gazedrop run --detach`."
				if requireRunning {
					return cli.OfflineError("GAZEDROP_UNREACHABLE", fmt.Sprintf("gazedropd at %s is unreachable: %v", app.Redact(u), err)).
						WithRemediation("Run `spacepro gazedrop run --detach` or build `gazedropd` from `Boulea7/gazedrop-xr`.")
				}
			} else {
				res.Reachable = true
				res.Health = &h
				res.Self = fetchSelf(ctx, hooks.httpClient(), u)
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "GazeDrop XR Daemon Status", color)
				cli.PrintKV(w, "Daemon URL", app.Redact(res.URL))
				if res.Reachable && res.Health != nil {
					cli.PrintKV(w, "State", cli.Badge("ACTIVE", color)+" "+res.Health.Version)
					if res.Self != nil {
						cli.PrintKV(w, "Self Identity", fmt.Sprintf("%s (%s, %s)", res.Self.DisplayName, res.Self.PeerID, res.Self.DeviceKind))
					}
				} else {
					cli.PrintKV(w, "State", cli.Badge("OFFLINE", color))
					if res.DaemonBinary != "" {
						cli.PrintKV(w, "Binary", res.DaemonBinary)
					}
					cli.PrintHint(w, res.Hint, color)
				}
			})
		},
	}
	cmd.Flags().BoolVar(&requireRunning, "require-running", false, "Exit with code 3 (Offline) if daemon is unreachable")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newPeersCmd(app *cli.App, hooks Hooks, resolveURL func() string) *cobra.Command {
	var mdnsTimeout time.Duration
	cmd := &cobra.Command{
		Use:   "peers",
		Short: "List discovered GazeDrop XR LAN peers, active AI agents, Gaze-Lock sessions, and pending inbox count",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			u := resolveURL()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, u+"/api/v1/peers", nil)
			if err != nil {
				return cli.RuntimeError("PEERS_REQ_ERROR", "Failed to construct peers request.", err)
			}
			resp, err := hooks.httpClient().Do(req)
			if err != nil {
				// Optional mDNS browse fallback when gazedropd isn't running locally.
				var mdnsLines []string
				if _, lerr := app.Runner.LookPath("dns-sd"); lerr == nil {
					tctx, cancel := context.WithTimeout(ctx, mdnsTimeout)
					defer cancel()
					out, _ := app.Runner.Run(tctx, "dns-sd", "-B", "_gazedrop._tcp", "local.")
					for _, line := range strings.Split(out.Stdout, "\n") {
						if strings.Contains(line, "_gazedrop._tcp") {
							mdnsLines = append(mdnsLines, strings.TrimSpace(line))
						}
					}
				}
				if len(mdnsLines) > 0 {
					res := PeersResult{URL: u, MDNSServices: mdnsLines, Peers: []IdentityCard{}}
					return app.WriteResult(cmd, nil, res, nil)
				}
				return cli.OfflineError("GAZEDROP_UNREACHABLE", fmt.Sprintf("Failed to reach gazedropd at %s: %v", app.Redact(u), err)).
					WithRemediation("Start the daemon with `spacepro gazedrop run --detach`.")
			}
			defer resp.Body.Close()
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return cli.RuntimeError("PEERS_HTTP_ERROR", fmt.Sprintf("GET /api/v1/peers returned HTTP %d.", resp.StatusCode), nil)
			}

			var payload struct {
				Self              *IdentityCard  `json:"self"`
				Peers             []IdentityCard `json:"peers"`
				Sessions          []GazeSession  `json:"sessions"`
				PendingInboxCount int            `json:"pending_inbox_count"`
			}
			if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&payload); err != nil {
				return cli.RuntimeError("PEERS_DECODE_ERROR", "Failed to decode /api/v1/peers response.", err)
			}

			res := PeersResult{
				URL:               u,
				Self:              payload.Self,
				Count:             len(payload.Peers),
				Peers:             payload.Peers,
				Sessions:          payload.Sessions,
				PendingInboxCount: payload.PendingInboxCount,
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, fmt.Sprintf("GazeDrop XR Peers (%d online, %d inbox pending)", res.Count, res.PendingInboxCount), color)
				rows := make([][]string, 0, len(res.Peers))
				for _, p := range res.Peers {
					agents := make([]string, 0, len(p.ActiveAgents))
					for _, a := range p.ActiveAgents {
						agents = append(agents, a.Name)
					}
					rows = append(rows, []string{p.PeerID, p.DisplayName, p.DeviceKind, strings.Join(agents, ", "), strings.Join(p.Capabilities, ",")})
				}
				cli.PrintTable(w, []string{"PEER ID", "NAME", "KIND", "ACTIVE AGENTS", "CAPABILITIES"}, rows)
			})
		},
	}
	cmd.Flags().DurationVar(&mdnsTimeout, "mdns-timeout", 2*time.Second, "Timeout for fallback mDNS `_gazedrop._tcp` browse")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newRunCmd(app *cli.App, hooks Hooks, resolveURL func() string) *cobra.Command {
	var (
		listen    string
		name      string
		daemonBin string
		detach    bool
	)
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Discover and launch `gazedropd` (:9499) (auto-detaches in --json/MCP mode once healthy)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			u := resolveURL()
			if strings.TrimSpace(listen) != "" && u == defaultGazeDropURL && listen != ":9499" {
				if strings.HasPrefix(listen, ":") {
					u = "http://127.0.0.1" + listen
				} else {
					u = "http://" + listen
				}
			}

			bin := discoverBinary(app, hooks, daemonBin)
			args := []string{"--listen", listen}
			if strings.TrimSpace(name) != "" {
				args = append(args, "--name", strings.TrimSpace(name))
			}

			effectiveDetach := detach || app.IsJSON()
			res := RunResult{
				DryRun:       app.Options.DryRun,
				URL:          u,
				Listen:       listen,
				DaemonBinary: bin,
				DaemonArgs:   args,
				Detached:     effectiveDetach,
			}

			if h, err := fetchHealth(ctx, hooks.httpClient(), u); err == nil {
				res.AlreadyRunning = true
				res.Health = &h
				return renderGazeDropRun(cmd, app, res)
			}

			if app.Options.DryRun {
				return renderGazeDropRun(cmd, app, res)
			}

			if bin == "" {
				return cli.OfflineError("GAZEDROP_BIN_NOT_FOUND", "gazedropd binary not found in PATH, GAZEDROP_BIN, or sibling gazedrop-xr repo.").
					WithRemediation("Build it in gazedrop-xr (`cd daemon && go build -o bin/gazedropd ./cmd/gazedropd`) or pass `--daemon-bin`.")
			}

			proc, err := hooks.spawnDaemon(ctx, bin, args, effectiveDetach)
			if err != nil {
				return cli.RuntimeError("GAZEDROP_LAUNCH_FAILED", fmt.Sprintf("Failed to launch %s: %v", bin, err), err)
			}
			res.PID = proc.PID()

			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				if h, herr := fetchHealth(ctx, hooks.httpClient(), u); herr == nil {
					res.Health = &h
					break
				}
				select {
				case <-ctx.Done():
					if !effectiveDetach {
						_ = proc.Stop()
					}
					return nil
				case <-time.After(hooks.readyPollWait()):
				}
			}
			if res.Health == nil {
				if !effectiveDetach {
					_ = proc.Stop()
				}
				return cli.OfflineError("GAZEDROP_START_TIMEOUT", fmt.Sprintf("Started %s (pid=%d) but %s/api/v1/health did not become ready within 5s.", bin, res.PID, app.Redact(u)))
			}

			if !effectiveDetach {
				_ = renderGazeDropRun(cmd, app, res)
				<-ctx.Done()
				_ = proc.Stop()
				return nil
			}
			return renderGazeDropRun(cmd, app, res)
		},
	}

	cmd.Flags().StringVar(&listen, "listen", ":9499", "Listen address for gazedropd")
	cmd.Flags().StringVar(&name, "name", "", "Optional display name for this GazeDrop node")
	cmd.Flags().StringVar(&daemonBin, "daemon-bin", "", "Explicit path to gazedropd binary")
	cmd.Flags().BoolVar(&detach, "detach", false, "Start daemon detached and return once /api/v1/health is ready")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func renderGazeDropRun(cmd *cobra.Command, app *cli.App, res RunResult) error {
	return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
		title := "GazeDrop XR Daemon Ready"
		if res.DryRun {
			title = "GazeDrop XR Daemon Plan (Dry Run)"
		}
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "URL", app.Redact(res.URL))
		cli.PrintKV(w, "Binary", res.DaemonBinary)
		cli.PrintKV(w, "Already Running", fmt.Sprintf("%t", res.AlreadyRunning))
		if res.PID > 0 {
			cli.PrintKV(w, "PID", strconv.Itoa(res.PID))
		}
	})
}

func newSendCmd(app *cli.App, hooks Hooks, resolveURL func() string) *cobra.Command {
	var (
		peerID      string
		targetURL   string
		filePath    string
		capsulePath string
		cwd         string
		intent      string
		summary     string
		targetAgent string
	)
	cmd := &cobra.Command{
		Use:   "send",
		Short: "Beam a local file or Trisolaran Agent Context Capsule (`.agctx.json`) to a peer via `gazedropd`",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if strings.TrimSpace(peerID) == "" && strings.TrimSpace(targetURL) == "" {
				return cli.ValidationError("MISSING_PEER", "Specify --peer <peer_id> or --target-url <http://host:9499>.")
			}

			isFile := strings.TrimSpace(filePath) != ""
			isCapsule := strings.TrimSpace(capsulePath) != "" || strings.TrimSpace(cwd) != "" || strings.TrimSpace(intent) != ""
			if isFile == isCapsule {
				return cli.ValidationError("INVALID_PAYLOAD_SELECTION", "Provide EITHER --file <path> OR --capsule <file> / --cwd <dir> --intent <prompt>.")
			}

			u := resolveURL()
			reqBody := map[string]any{}
			if strings.TrimSpace(peerID) != "" {
				reqBody["peer_id"] = strings.TrimSpace(peerID)
			}
			if strings.TrimSpace(targetURL) != "" {
				reqBody["target_url"] = strings.TrimSpace(targetURL)
			}

			res := SendResult{
				DryRun:       app.Options.DryRun,
				URL:          u,
				PeerID:       strings.TrimSpace(peerID),
				TargetURL:    strings.TrimSpace(targetURL),
				CWD:          strings.TrimSpace(cwd),
				PromptIntent: strings.TrimSpace(intent),
			}

			if isFile {
				absFile, err := filepath.Abs(filePath)
				if err != nil {
					return cli.ValidationError("INVALID_FILE", fmt.Sprintf("Invalid --file %q: %v", filePath, err))
				}
				raw, err := os.ReadFile(absFile)
				if err != nil {
					return cli.ValidationError("FILE_READ_FAILED", fmt.Sprintf("Failed to read %s: %v", absFile, err))
				}
				sum := sha256.Sum256(raw)
				res.Kind = "file"
				res.Endpoint = u + "/api/v1/beam/file"
				res.FilePath = absFile
				res.SizeBytes = int64(len(raw))
				res.SHA256 = hex.EncodeToString(sum[:])

				reqBody["file_path"] = absFile
				reqBody["filename"] = filepath.Base(absFile)
				reqBody["kind"] = "file"
				if len(raw) <= 4<<20 {
					reqBody["content_base64"] = base64.StdEncoding.EncodeToString(raw)
				}
			} else {
				res.Kind = "capsule"
				res.Endpoint = u + "/api/v1/beam/capsule"
				if strings.TrimSpace(capsulePath) != "" {
					raw, err := os.ReadFile(capsulePath)
					if err != nil {
						return cli.ValidationError("CAPSULE_READ_FAILED", fmt.Sprintf("Failed to read capsule %s: %v", capsulePath, err))
					}
					var capObj map[string]any
					if err := json.Unmarshal(raw, &capObj); err != nil {
						return cli.ValidationError("CAPSULE_JSON_INVALID", fmt.Sprintf("Invalid JSON in %s: %v", capsulePath, err))
					}
					reqBody["capsule"] = capObj
				} else {
					if strings.TrimSpace(cwd) != "" {
						absCWD, _ := filepath.Abs(cwd)
						reqBody["cwd"] = absCWD
						res.CWD = absCWD
					}
					if strings.TrimSpace(intent) != "" {
						reqBody["prompt_intent"] = strings.TrimSpace(intent)
					}
					if strings.TrimSpace(summary) != "" {
						reqBody["summary"] = strings.TrimSpace(summary)
					}
					if strings.TrimSpace(targetAgent) != "" {
						reqBody["target_agent"] = strings.TrimSpace(targetAgent)
					}
				}
			}

			if !app.Options.DryRun {
				payload, _ := json.Marshal(reqBody)
				req, err := http.NewRequestWithContext(ctx, http.MethodPost, res.Endpoint, bytes.NewReader(payload))
				if err != nil {
					return cli.RuntimeError("SEND_REQ_ERROR", "Failed to build GazeDrop send request.", err)
				}
				req.Header.Set("Content-Type", "application/json")
				resp, err := hooks.httpClient().Do(req)
				if err != nil {
					return cli.OfflineError("GAZEDROP_UNREACHABLE", fmt.Sprintf("Failed to reach %s: %v", app.Redact(res.Endpoint), err)).
						WithRemediation("Start the daemon with `spacepro gazedrop run --detach`.")
				}
				defer resp.Body.Close()
				body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
				if resp.StatusCode < 200 || resp.StatusCode >= 300 {
					return cli.RuntimeError("GAZEDROP_SEND_HTTP_ERROR", fmt.Sprintf("POST %s returned HTTP %d: %s", res.Endpoint, resp.StatusCode, strings.TrimSpace(string(body))), nil)
				}
				var parsed map[string]any
				if json.Unmarshal(body, &parsed) == nil {
					res.Response = parsed
				}
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				title := "GazeDrop Beam Sent"
				if res.DryRun {
					title = "GazeDrop Beam Plan (Dry Run)"
				}
				cli.PrintHeader(w, title, color)
				cli.PrintKV(w, "Kind", res.Kind)
				cli.PrintKV(w, "Endpoint", app.Redact(res.Endpoint))
				if res.PeerID != "" {
					cli.PrintKV(w, "Peer ID", res.PeerID)
				}
				if res.FilePath != "" {
					cli.PrintKV(w, "File", fmt.Sprintf("%s (%d bytes, sha256=%s)", res.FilePath, res.SizeBytes, res.SHA256[:12]))
				}
				if res.PromptIntent != "" {
					cli.PrintKV(w, "Prompt Intent", res.PromptIntent)
				}
			})
		},
	}

	cmd.Flags().StringVar(&peerID, "peer", "", "Target peer_id discovered by `spacepro gazedrop peers`")
	cmd.Flags().StringVar(&targetURL, "target-url", "", "Optional explicit peer URL (http://<host>:9499)")
	cmd.Flags().StringVar(&filePath, "file", "", "Local file or screenshot path to beam")
	cmd.Flags().StringVar(&capsulePath, "capsule", "", "Pre-built .agctx.json Context Capsule file to beam")
	cmd.Flags().StringVar(&cwd, "cwd", "", "Workspace directory to pack into a redacted Agent Context Capsule")
	cmd.Flags().StringVar(&intent, "intent", "", "Prompt intent for receiver AI Agent handoff")
	cmd.Flags().StringVar(&summary, "summary", "", "Optional capsule summary")
	cmd.Flags().StringVar(&targetAgent, "target-agent", "", "Preferred receiver AI agent (claude-code|codex|antigravity|persona|buffin)")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newTunnelCmd(app *cli.App) *cobra.Command {
	var (
		mode    string
		port    int
		sshHost string
		remove  bool
	)
	cmd := &cobra.Command{
		Use:   "tunnel",
		Short: "Expose local GazeDrop XR daemon (:9499) to PICO Space Pro via wireless ADB reverse or `ssh -R`",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			mode = strings.ToLower(strings.TrimSpace(mode))
			if mode != "adb" && mode != "ssh" {
				return cli.ValidationError("INVALID_TUNNEL_MODE", fmt.Sprintf("Unsupported --mode %q (expected adb or ssh).", mode))
			}
			if port < 1 || port > 65535 {
				return cli.ValidationError("INVALID_PORT", "Port must be within 1..65535.")
			}

			action := "enable"
			if remove {
				action = "remove"
			}
			res := TunnelResult{
				DryRun:  app.Options.DryRun,
				Mode:    mode,
				Action:  action,
				Port:    port,
				SSHHost: sshHost,
			}

			if mode == "adb" {
				base := adb.NewClient(app.Runner, app.DeviceSerial())
				targetClient, dev, warn, err := resolvePreferWirelessADB(ctx, base)
				if err != nil {
					return err
				}
				devInfo := adb.ToDeviceInfo(dev, "")
				app.SetLastDevice(devInfo)
				res.DeviceSerial = dev.Serial
				res.USBFFSWarn = warn

				spec := fmt.Sprintf("tcp:%d", port)
				if remove {
					res.Command = []string{"adb", "-s", dev.Serial, "reverse", "--remove", spec}
					if !app.Options.DryRun {
						if err := targetClient.ReverseRemove(ctx, spec); err != nil {
							return err
						}
					}
				} else {
					res.Command = []string{"adb", "-s", dev.Serial, "reverse", spec, spec}
					if !app.Options.DryRun {
						if err := targetClient.Reverse(ctx, spec, spec); err != nil {
							return err
						}
					}
				}
				return renderGazeDropTunnel(cmd, app, devInfo, res)
			}

			if remove {
				return cli.ValidationError("SSH_REMOVE_UNSUPPORTED", "--remove applies only to --mode adb.")
			}
			sshArgs := []string{"-f", "-N", "-o", "BatchMode=yes", "-o", "ExitOnForwardFailure=yes", "-o", "ServerAliveInterval=15", "-R", fmt.Sprintf("127.0.0.1:%d:127.0.0.1:%d", port, port), sshHost}
			res.Command = append([]string{"ssh"}, sshArgs...)
			if !app.Options.DryRun {
				if out, err := app.Runner.Run(ctx, "ssh", sshArgs...); err != nil {
					return cli.RuntimeError("SSH_TUNNEL_FAILED", fmt.Sprintf("ssh -R tunnel failed: %s", strings.TrimSpace(out.Stderr)), err)
				}
			}
			return renderGazeDropTunnel(cmd, app, nil, res)
		},
	}

	cmd.Flags().StringVar(&mode, "mode", "adb", "Tunnel mode: adb (prefers wireless TCP transport) or ssh (`ssh -R` via spacepro-sshd)")
	cmd.Flags().IntVar(&port, "port", 9499, "GazeDrop XR daemon TCP port")
	cmd.Flags().StringVar(&sshHost, "ssh-host", "spacepro", "SSH Host alias when --mode ssh")
	cmd.Flags().BoolVar(&remove, "remove", false, "Remove existing adb reverse mapping")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func resolvePreferWirelessADB(ctx context.Context, base *adb.Client) (*adb.Client, adb.Device, string, error) {
	if base.Serial != "" {
		c, d, err := base.ResolveClient(ctx)
		if err != nil {
			return nil, d, "", err
		}
		warn := ""
		if d.Transport == "usb" {
			warn = "Using USB ADB transport; unplugging USB will drop UsbFfs reverse mappings."
		}
		return c, d, warn, nil
	}
	devices, err := base.Devices(ctx)
	if err != nil {
		return nil, adb.Device{}, "", err
	}
	for _, d := range devices {
		if d.State == "device" && d.Serial == "127.0.0.1:15555" {
			return base.WithSerial(d.Serial), d, "", nil
		}
	}
	for _, d := range devices {
		if d.State == "device" && d.Transport == "wifi" {
			return base.WithSerial(d.Serial), d, "", nil
		}
	}
	c, d, err := base.ResolveClient(ctx)
	if err != nil {
		return nil, d, "", err
	}
	warn := ""
	if d.Transport == "usb" {
		warn = "No wireless ADB target found; using USB ADB (UsbFfs reverse mappings will drop when USB is unplugged)."
	}
	return c, d, warn, nil
}

func renderGazeDropTunnel(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res TunnelResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "GazeDrop XR Reverse Tunnel", color)
		cli.PrintKV(w, "Mode / Action", fmt.Sprintf("%s / %s", res.Mode, res.Action))
		cli.PrintKV(w, "Port", fmt.Sprintf("127.0.0.1:%d", res.Port))
		cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
		if res.USBFFSWarn != "" {
			cli.PrintWarning(w, res.USBFFSWarn, color)
		}
	})
}
