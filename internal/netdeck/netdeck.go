package netdeck

import (
	"context"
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

const defaultNetDeckURL = "http://127.0.0.1:9477"

// DaemonProcess abstracts a launched `netdeck-bridge` process for offline tests.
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

// Hooks allows deterministic offline testing of `spacepro netdeck`.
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
	return &http.Client{Timeout: 8 * time.Second}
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

// RegisterNetDeckCommands registers `spacepro netdeck {run,status,discover,tunnel}` on root.
func RegisterNetDeckCommands(root *cobra.Command, app *cli.App) {
	RegisterNetDeckCommandsWithHooks(root, app, defaultHooks)
}

// RegisterNetDeckCommandsWithHooks registers netdeck commands with injectable test hooks.
func RegisterNetDeckCommandsWithHooks(root *cobra.Command, app *cli.App, hooks Hooks) {
	var baseURL string

	ndCmd := cli.NewGroupCommand(
		"netdeck",
		"Manage NetSight MR bridge (`netdeck-bridge` :9477): run, status, LAN discovery, and wireless/USB reverse tunnel",
		"",
	)
	ndCmd.PersistentFlags().StringVar(&baseURL, "url", "", "NetSight MR bridge base URL (default: NETDECK_URL or http://127.0.0.1:9477)")

	resolveURL := func() string {
		if strings.TrimSpace(baseURL) != "" {
			return strings.TrimRight(strings.TrimSpace(baseURL), "/")
		}
		if app.Getenv != nil {
			if env := strings.TrimSpace(app.Getenv("NETDECK_URL")); env != "" {
				return strings.TrimRight(env, "/")
			}
		}
		return defaultNetDeckURL
	}

	ndCmd.AddCommand(
		newRunCmd(app, hooks, resolveURL),
		newStatusCmd(app, hooks, resolveURL),
		newDiscoverCmd(app, hooks, resolveURL),
		newTunnelCmd(app),
	)

	root.AddCommand(ndCmd)
}

// HealthResponse captures `/api/v1/health` from `netdeck-bridge`.
type HealthResponse struct {
	OK                bool           `json:"ok"`
	Service           string         `json:"service,omitempty"`
	Version           string         `json:"version,omitempty"`
	Mode              string         `json:"mode,omitempty"`
	DevicesCount      int            `json:"devices_count,omitempty"`
	AutoPairAvailable bool           `json:"auto_pair_available,omitempty"`
	Raw               map[string]any `json:"raw,omitempty"`
}

// StatusResult is returned by `spacepro netdeck status`.
type StatusResult struct {
	URL          string          `json:"url"`
	Reachable    bool            `json:"reachable"`
	DaemonBinary string          `json:"daemon_binary,omitempty"`
	Health       *HealthResponse `json:"health,omitempty"`
	Hint         string          `json:"hint,omitempty"`
}

// DiscoveredDevice describes a real LAN/protocol device returned by NetSight MR.
type DiscoveredDevice struct {
	ID               string   `json:"id,omitempty"`
	Name             string   `json:"name"`
	Kind             string   `json:"kind,omitempty"`
	Protocol         string   `json:"protocol,omitempty"`
	Host             string   `json:"host,omitempty"`
	Port             int      `json:"port,omitempty"`
	OnboardingStatus string   `json:"onboarding_status,omitempty"`
	HasVideo         bool     `json:"has_video,omitempty"`
	PairingHint      string   `json:"pairing_hint,omitempty"`
	Vendor           string   `json:"vendor,omitempty"`
	Capabilities     []string `json:"capabilities,omitempty"`
}

// DiscoverResult is returned by `spacepro netdeck discover`.
type DiscoverResult struct {
	URL          string             `json:"url"`
	Source       string             `json:"source"` // bridge_scan | bridge_devices | mdns
	Count        int                `json:"count"`
	Devices      []DiscoveredDevice `json:"devices"`
	MDNSServices []string           `json:"mdns_services,omitempty"`
}

// RunResult is returned by `spacepro netdeck run`.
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

// TunnelResult is returned by `spacepro netdeck tunnel`.
type TunnelResult struct {
	DryRun        bool     `json:"dry_run"`
	Mode          string   `json:"mode"` // adb | ssh
	Action        string   `json:"action"` // enable | remove
	Port          int      `json:"port"`
	DeviceSerial  string   `json:"device_serial,omitempty"`
	SSHHost       string   `json:"ssh_host,omitempty"`
	Command       []string `json:"command"`
	USBFFSWarn    string   `json:"usbffs_warning,omitempty"`
}

func discoverBinary(app *cli.App, hooks Hooks, explicit string) string {
	if strings.TrimSpace(explicit) != "" {
		return strings.TrimSpace(explicit)
	}
	if app.Getenv != nil {
		if envBin := strings.TrimSpace(app.Getenv("NETDECK_BIN")); envBin != "" {
			return envBin
		}
	}
	if p, err := app.Runner.LookPath("netdeck-bridge"); err == nil && p != "" {
		return p
	}
	home := hooks.homeDir()
	candidates := []string{
		"../netsight-mr/bridge/bin/netdeck-bridge",
		"../netsight-mr/bridge/netdeck-bridge",
	}
	if home != "" {
		candidates = append(candidates,
			filepath.Join(home, "Developer", "Personal", "netsight-mr", "bridge", "bin", "netdeck-bridge"),
			filepath.Join(home, "Developer", "Personal", "netsight-mr", "bridge", "netdeck-bridge"),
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
	rawBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return HealthResponse{}, err
	}
	var h HealthResponse
	_ = json.Unmarshal(rawBytes, &h)
	var rawMap map[string]any
	if json.Unmarshal(rawBytes, &rawMap) == nil {
		h.Raw = rawMap
		if !h.OK {
			if status, ok := rawMap["status"].(string); ok && strings.EqualFold(status, "ok") {
				h.OK = true
			}
		}
	}
	return h, nil
}

func newStatusCmd(app *cli.App, hooks Hooks, resolveURL func() string) *cobra.Command {
	var requireRunning bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Check NetSight MR bridge (:9477) health, version, mode, and discovered binary path",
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
				res.Hint = "NetSight MR bridge is not reachable. Start it with `spacepro netdeck run --detach`."
				if requireRunning {
					return cli.OfflineError("NETDECK_UNREACHABLE", fmt.Sprintf("netdeck-bridge at %s is unreachable: %v", app.Redact(u), err)).
						WithRemediation("Run `spacepro netdeck run --detach` or check `netdeck-bridge --listen :9477`.")
				}
			} else {
				res.Reachable = true
				res.Health = &h
			}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "NetSight MR Bridge Status", color)
				cli.PrintKV(w, "Bridge URL", app.Redact(res.URL))
				if res.Reachable && res.Health != nil {
					cli.PrintKV(w, "State", cli.Badge("ACTIVE", color)+fmt.Sprintf(" %s %s", res.Health.Service, res.Health.Version))
					if res.Health.Mode != "" {
						cli.PrintKV(w, "Mode", res.Health.Mode)
					}
					cli.PrintKV(w, "Auto-Pair Ready", fmt.Sprintf("%t", res.Health.AutoPairAvailable))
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
	cmd.Flags().BoolVar(&requireRunning, "require-running", false, "Exit with code 3 (Offline) if bridge is unreachable")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newDiscoverCmd(app *cli.App, hooks Hooks, resolveURL func() string) *cobra.Command {
	var (
		token       string
		mdnsTimeout time.Duration
	)
	cmd := &cobra.Command{
		Use:   "discover",
		Short: "Query real LAN devices from NetSight MR bridge (`/api/v1/discovery/scan` or `/api/v1/devices`) and mDNS `_netsight._tcp`",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			u := resolveURL()
			tok := strings.TrimSpace(token)
			if tok == "" && app.Getenv != nil {
				tok = strings.TrimSpace(app.Getenv("NETDECK_TOKEN"))
			}

			res := DiscoverResult{
				URL:     u,
				Devices: []DiscoveredDevice{},
			}

			// 1. Try v2 public LAN discovery scan endpoint first (`GET /api/v1/discovery/scan`).
			if devs, ok := queryDevicesEndpoint(ctx, hooks.httpClient(), u+"/api/v1/discovery/scan", tok); ok {
				res.Source = "bridge_scan"
				res.Devices = devs
				res.Count = len(devs)
			} else if devs, ok := queryDevicesEndpoint(ctx, hooks.httpClient(), u+"/api/v1/devices", tok); ok {
				res.Source = "bridge_devices"
				res.Devices = devs
				res.Count = len(devs)
			} else {
				// 2. Fallback: probe mDNS `_netsight._tcp` if bridge is not yet running locally.
				res.Source = "mdns"
				if _, err := app.Runner.LookPath("dns-sd"); err == nil {
					tctx, cancel := context.WithTimeout(ctx, mdnsTimeout)
					defer cancel()
					out, _ := app.Runner.Run(tctx, "dns-sd", "-B", "_netsight._tcp", "local.")
					for _, line := range strings.Split(out.Stdout, "\n") {
						if strings.Contains(line, "_netsight._tcp") {
							res.MDNSServices = append(res.MDNSServices, strings.TrimSpace(line))
						}
					}
				}
				if len(res.MDNSServices) == 0 {
					return cli.OfflineError("NETDECK_DISCOVERY_UNAVAILABLE", fmt.Sprintf("NetSight MR bridge at %s is unreachable and no _netsight._tcp mDNS services found.", app.Redact(u))).
						WithRemediation("Start the bridge with `spacepro netdeck run --detach` or pass `--token <session-token>` if auth is required.")
				}
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, fmt.Sprintf("NetSight MR Discovered Devices (%d)", res.Count), color)
				cli.PrintKV(w, "Source", res.Source)
				rows := make([][]string, 0, len(res.Devices))
				for _, d := range res.Devices {
					rows = append(rows, []string{
						d.Name,
						d.Protocol,
						app.Redact(d.Host),
						d.OnboardingStatus,
						fmt.Sprintf("%t", d.HasVideo),
					})
				}
				if len(rows) > 0 {
					cli.PrintTable(w, []string{"NAME", "PROTOCOL", "HOST", "STATUS", "VIDEO"}, rows)
				}
				for _, svc := range res.MDNSServices {
					fmt.Fprintf(w, "  mDNS: %s\n", app.Redact(svc))
				}
			})
		},
	}

	cmd.Flags().StringVar(&token, "token", "", "Optional Bearer session token for authenticated /api/v1/devices (fallback: NETDECK_TOKEN)")
	cmd.Flags().DurationVar(&mdnsTimeout, "mdns-timeout", 2*time.Second, "Timeout for fallback mDNS `_netsight._tcp` browse")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func queryDevicesEndpoint(ctx context.Context, client *http.Client, endpoint, token string) ([]DiscoveredDevice, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, false
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, false
	}
	var wrapped struct {
		Devices    []DiscoveredDevice `json:"devices"`
		Discovered []DiscoveredDevice `json:"discovered"`
	}
	if json.Unmarshal(body, &wrapped) == nil {
		if len(wrapped.Devices) > 0 {
			return wrapped.Devices, true
		}
		if len(wrapped.Discovered) > 0 {
			return wrapped.Discovered, true
		}
		if strings.Contains(string(body), `"devices"`) || strings.Contains(string(body), `"discovered"`) {
			return []DiscoveredDevice{}, true
		}
	}
	var list []DiscoveredDevice
	if json.Unmarshal(body, &list) == nil {
		return list, true
	}
	return nil, false
}

func newRunCmd(app *cli.App, hooks Hooks, resolveURL func() string) *cobra.Command {
	var (
		listen     string
		configPath string
		pairCode   string
		flvURL     string
		rtspURL    string
		liveScreen bool
		mdns       bool
		daemonBin  string
		detach     bool
	)
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Discover and launch `netdeck-bridge` (:9477) in real LAN mode (auto-detaches in --json/MCP mode after health check)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			u := resolveURL()
			if strings.TrimSpace(listen) != "" && u == defaultNetDeckURL && listen != ":9477" {
				if strings.HasPrefix(listen, ":") {
					u = "http://127.0.0.1" + listen
				} else {
					u = "http://" + listen
				}
			}

			bin := discoverBinary(app, hooks, daemonBin)
			args := []string{"--listen", listen, fmt.Sprintf("--mdns=%t", mdns)}
			if strings.TrimSpace(configPath) != "" {
				args = append(args, "--config", strings.TrimSpace(configPath))
			}
			if strings.TrimSpace(pairCode) != "" {
				args = append(args, "--pair-code", strings.TrimSpace(pairCode))
			}
			if strings.TrimSpace(flvURL) != "" {
				args = append(args, "--flv-url", strings.TrimSpace(flvURL))
			}
			if strings.TrimSpace(rtspURL) != "" {
				args = append(args, "--rtsp-url", strings.TrimSpace(rtspURL))
			}
			if liveScreen {
				args = append(args, "--live-screen")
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
				return renderNetDeckRun(cmd, app, res)
			}

			if app.Options.DryRun {
				return renderNetDeckRun(cmd, app, res)
			}

			if bin == "" {
				return cli.OfflineError("NETDECK_BIN_NOT_FOUND", "netdeck-bridge binary not found in PATH, NETDECK_BIN, or sibling netsight-mr repo.").
					WithRemediation("Build it in netsight-mr (`cd bridge && go build -o bin/netdeck-bridge ./cmd/netdeck-bridge`) or pass `--daemon-bin`.")
			}

			proc, err := hooks.spawnDaemon(ctx, bin, args, effectiveDetach)
			if err != nil {
				return cli.RuntimeError("NETDECK_LAUNCH_FAILED", fmt.Sprintf("Failed to start %s: %v", bin, err), err)
			}
			res.PID = proc.PID()

			// Wait up to 5s for /api/v1/health readiness.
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
				return cli.OfflineError("NETDECK_START_TIMEOUT", fmt.Sprintf("Started %s (pid=%d) but %s/api/v1/health did not become ready within 5s.", bin, res.PID, app.Redact(u)))
			}

			if !effectiveDetach {
				_ = renderNetDeckRun(cmd, app, res)
				<-ctx.Done()
				_ = proc.Stop()
				return nil
			}
			return renderNetDeckRun(cmd, app, res)
		},
	}

	cmd.Flags().StringVar(&listen, "listen", ":9477", "Listen address for netdeck-bridge")
	cmd.Flags().StringVar(&configPath, "config", "", "Path to YAML allowlist config file")
	cmd.Flags().StringVar(&pairCode, "pair-code", "", "Optional explicit 6-digit pairing code")
	cmd.Flags().StringVar(&flvURL, "flv-url", "", "Optional OBS HTTP-FLV or MJPEG relay source URL")
	cmd.Flags().StringVar(&rtspURL, "rtsp-url", "", "Optional IP camera RTSP/RTSPS relay source URL")
	cmd.Flags().BoolVar(&liveScreen, "live-screen", false, "Capture live macOS screen frames for workstation device")
	cmd.Flags().BoolVar(&mdns, "mdns", true, "Advertise _netsight._tcp via mDNS")
	cmd.Flags().StringVar(&daemonBin, "daemon-bin", "", "Explicit path to netdeck-bridge binary")
	cmd.Flags().BoolVar(&detach, "detach", false, "Start bridge detached in background and return once /api/v1/health is ready")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func renderNetDeckRun(cmd *cobra.Command, app *cli.App, res RunResult) error {
	return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
		title := "NetSight MR Bridge Ready"
		if res.DryRun {
			title = "NetSight MR Bridge Plan (Dry Run)"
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

func newTunnelCmd(app *cli.App) *cobra.Command {
	var (
		mode    string
		port    int
		sshHost string
		remove  bool
	)
	cmd := &cobra.Command{
		Use:   "tunnel",
		Short: "Expose local NetSight MR bridge (:9477) to PICO Space Pro via wireless ADB reverse or `ssh -R`",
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
				return renderNetDeckTunnel(cmd, app, devInfo, res)
			}

			if remove {
				return cli.ValidationError("SSH_REMOVE_UNSUPPORTED", "--remove applies only to --mode adb; terminate the background ssh -R process directly.")
			}
			sshArgs := []string{"-f", "-N", "-o", "BatchMode=yes", "-o", "ExitOnForwardFailure=yes", "-o", "ServerAliveInterval=15", "-R", fmt.Sprintf("127.0.0.1:%d:127.0.0.1:%d", port, port), sshHost}
			res.Command = append([]string{"ssh"}, sshArgs...)
			if !app.Options.DryRun {
				if out, err := app.Runner.Run(ctx, "ssh", sshArgs...); err != nil {
					return cli.RuntimeError("SSH_TUNNEL_FAILED", fmt.Sprintf("ssh -R tunnel failed: %s", strings.TrimSpace(out.Stderr)), err)
				}
			}
			return renderNetDeckTunnel(cmd, app, nil, res)
		},
	}

	cmd.Flags().StringVar(&mode, "mode", "adb", "Tunnel mode: adb (prefers wireless TCP transport to avoid UsbFfs) or ssh (`ssh -R` via spacepro-sshd)")
	cmd.Flags().IntVar(&port, "port", 9477, "NetSight MR bridge TCP port")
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
			warn = "Using USB ADB transport; unplugging USB will drop UsbFfs reverse mappings. Prefer wireless `127.0.0.1:15555` or `--mode ssh`."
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

func renderNetDeckTunnel(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res TunnelResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "NetSight MR Reverse Tunnel", color)
		cli.PrintKV(w, "Mode / Action", fmt.Sprintf("%s / %s", res.Mode, res.Action))
		cli.PrintKV(w, "Port", fmt.Sprintf("127.0.0.1:%d", res.Port))
		cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
		if res.USBFFSWarn != "" {
			cli.PrintWarning(w, res.USBFFSWarn, color)
		}
	})
}
