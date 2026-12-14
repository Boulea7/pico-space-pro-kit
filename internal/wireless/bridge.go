package wireless

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const (
	defaultWirelessLabel    = "com.boulea7.spacepro-wireless"
	defaultTailcatKeyName   = "spacepro-client"
	defaultSSHHostAlias     = "spacepro"
	defaultADBLocalPort     = 15555
	defaultSSHLocalPort     = 12222
	defaultCastLocalPort    = 13342
	defaultPhantomLimit     = "2147483647"
)

// DefaultCompanionReversePorts lists all 8 PICO Space Pro companion loopback reverse ports:
// OpenLark (:3333, :8081), Persona (:18660, :18662), Buffin (:19514), NetSight MR (:9477),
// HoloVoice XR (:9488), and GazeDrop XR (:9499).
var DefaultCompanionReversePorts = []int{3333, 8081, 18660, 18662, 19514, 9477, 9488, 9499}

// Hooks allows deterministic offline testing of wireless bridge installation, startup, and doctor checks.
type Hooks struct {
	GOOS          string
	HomeDir       func() string
	UID           func() int
	DialTCP       func(ctx context.Context, addr string) error
	DialADBServer func(ctx context.Context, network, addr string) (net.Conn, error)
	HTTPClient    *http.Client
	Sleep         func(ctx context.Context, d time.Duration) error
}

var defaultHooks = Hooks{}

func (h Hooks) goos() string {
	if h.GOOS != "" {
		return h.GOOS
	}
	return runtime.GOOS
}

func (h Hooks) homeDir() string {
	if h.HomeDir != nil {
		return h.HomeDir()
	}
	d, _ := os.UserHomeDir()
	return d
}

func (h Hooks) uid() int {
	if h.UID != nil {
		return h.UID()
	}
	return os.Getuid()
}

func (h Hooks) dialTCP(ctx context.Context, addr string) error {
	if h.DialTCP != nil {
		return h.DialTCP(ctx, addr)
	}
	d := net.Dialer{Timeout: 1500 * time.Millisecond}
	c, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	_ = c.Close()
	return nil
}

func (h Hooks) httpClient() *http.Client {
	if h.HTTPClient != nil {
		return h.HTTPClient
	}
	return &http.Client{Timeout: 5 * time.Second}
}

func (h Hooks) sleep(ctx context.Context, d time.Duration) error {
	if h.Sleep != nil {
		return h.Sleep(ctx, d)
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// BridgeInstallResult is returned by `spacepro wireless bridge-install`.
type BridgeInstallResult struct {
	DryRun             bool     `json:"dry_run"`
	Platform           string   `json:"platform"`
	Label              string   `json:"label"`
	TailcatKeyName     string   `json:"tailcat_key_name"`
	TailcatBin         string   `json:"tailcat_bin,omitempty"`
	ClientKeyReady     bool     `json:"client_key_ready"`
	BridgeScriptPath   string   `json:"bridge_script_path"`
	PlistPath          string   `json:"plist_path"`
	AddrFilePath       string   `json:"addr_file_path"`
	SSHConfigPath      string   `json:"ssh_config_path"`
	SSHHostAlias       string   `json:"ssh_host_alias"`
	SSHIdentityFile    string   `json:"ssh_identity_file"`
	SSHIncludePresent  bool     `json:"ssh_include_present"`
	Ports              []string `json:"ports"`
	LaunchAgentLoaded  bool     `json:"launch_agent_loaded"`
	Warnings           []string `json:"warnings,omitempty"`
	NextCommands       []string `json:"next_commands,omitempty"`
}

func newBridgeInstallCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		keyName       string
		sshKey        string
		sshHost       string
		sshConfigPath string
		addrFile      string
		label         string
		adbLocalPort  int
		sshLocalPort  int
		castLocalPort int
	)

	cmd := &cobra.Command{
		Use:   "bridge-install",
		Short: "Install persistent tailcat LaunchAgent bridge (127.0.0.1:15555/12222/13342) and ~/.ssh/config.d/spacepro.conf (IdentityAgent none)",
		Long:  "Creates ~/.local/bin/spacepro-wireless-bridge (`tailcat forward --bind=127.0.0.1`), ~/Library/LaunchAgents/com.boulea7.spacepro-wireless.plist, and ~/.ssh/config.d/spacepro.conf with `IdentityAgent none` + `UseKeychain yes` to bypass the 1Password SSH Agent trap.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			for _, p := range []int{adbLocalPort, sshLocalPort, castLocalPort} {
				if p < 1024 || p > 65535 {
					return cli.ValidationError("INVALID_PORT", fmt.Sprintf("Local bridge port %d must be between 1024 and 65535.", p))
				}
			}

			home := hooks.homeDir()
			if addrFile == "" {
				addrFile = filepath.Join(home, ".config", "spacepro", "tailcat.addr")
			}
			if sshConfigPath == "" {
				sshConfigPath = filepath.Join(home, ".ssh", "config.d", "spacepro.conf")
			}
			bridgeScript := filepath.Join(home, ".local", "bin", "spacepro-wireless-bridge")
			plistPath := filepath.Join(home, "Library", "LaunchAgents", label+".plist")
			logPath := filepath.Join(home, "Library", "Logs", "spacepro-wireless.log")

			identityPath := strings.TrimSpace(sshKey)
			if identityPath == "" {
				identityPath = detectDefaultSSHIdentity(home)
			}

			tcBin, tcErr := app.Runner.LookPath("tailcat")
			if tcBin == "" {
				tcBin = "/opt/homebrew/bin/tailcat"
			}

			ports := []string{
				fmt.Sprintf("%d:5555", adbLocalPort),
				fmt.Sprintf("%d:2222", sshLocalPort),
				fmt.Sprintf("%d:3342", castLocalPort),
			}

			includeOK := hasSSHConfigInclude(filepath.Join(home, ".ssh", "config"))
			res := BridgeInstallResult{
				DryRun:            app.Options.DryRun,
				Platform:          hooks.goos(),
				Label:             label,
				TailcatKeyName:    keyName,
				TailcatBin:        tcBin,
				BridgeScriptPath:  bridgeScript,
				PlistPath:         plistPath,
				AddrFilePath:      addrFile,
				SSHConfigPath:     sshConfigPath,
				SSHHostAlias:      sshHost,
				SSHIdentityFile:   identityPath,
				SSHIncludePresent: includeOK,
				Ports:             ports,
				NextCommands: []string{
					"spacepro wireless up",
					"spacepro wireless doctor",
				},
			}
			if !includeOK {
				res.Warnings = append(res.Warnings, "Add `Include config.d/*` at the top of ~/.ssh/config so `ssh "+sshHost+"` loads "+sshConfigPath+" cleanly.")
			}

			if app.Options.DryRun {
				return renderBridgeInstall(cmd, app, res)
			}

			if tcErr != nil {
				return cli.OfflineError("TAILCAT_NOT_FOUND", "Local `tailcat` binary not found in PATH.").
					WithRemediation("Install desktop tailcat (`go install github.com/tailscale/tailcat/cmd/tailcat@latest` or Homebrew) and re-run.")
			}

			// Ensure tailcat client keypair exists (never prints private key).
			if pubRes, perr := app.Runner.Run(ctx, tcBin, "--key="+keyName, "printpub"); perr != nil || strings.TrimSpace(pubRes.Stdout) == "" {
				if _, gerr := app.Runner.Run(ctx, tcBin, "genkey", "--key="+keyName); gerr != nil {
					return cli.RuntimeError("TAILCAT_GENKEY_FAILED", fmt.Sprintf("Failed to create tailcat client key %q: %v", keyName, gerr), gerr)
				}
			}
			res.ClientKeyReady = true

			for _, dir := range []string{
				filepath.Dir(addrFile),
				filepath.Dir(bridgeScript),
				filepath.Dir(sshConfigPath),
				filepath.Dir(plistPath),
				filepath.Dir(logPath),
			} {
				perm := os.FileMode(0o755)
				if strings.HasSuffix(dir, ".ssh") || strings.HasSuffix(dir, "config.d") || strings.HasSuffix(dir, "spacepro") {
					perm = 0o700
				}
				if err := os.MkdirAll(dir, perm); err != nil {
					return cli.RuntimeError("MKDIR_FAILED", fmt.Sprintf("Failed to create %s: %v", dir, err), err)
				}
			}

			scriptContent := renderWirelessBridgeScript(tcBin, keyName, addrFile, adbLocalPort, sshLocalPort, castLocalPort)
			if err := os.WriteFile(bridgeScript, []byte(scriptContent), 0o700); err != nil {
				return cli.RuntimeError("WRITE_BRIDGE_SCRIPT_FAILED", fmt.Sprintf("Failed to write %s: %v", bridgeScript, err), err)
			}

			sshConfContent := renderSpaceProSSHConfig(sshHost, sshLocalPort, identityPath, hooks.goos() == "darwin")
			if err := os.WriteFile(sshConfigPath, []byte(sshConfContent), 0o600); err != nil {
				return cli.RuntimeError("WRITE_SSH_CONFIG_FAILED", fmt.Sprintf("Failed to write %s: %v", sshConfigPath, err), err)
			}

			if hooks.goos() == "darwin" {
				plistContent := renderWirelessLaunchAgentPlist(label, bridgeScript, logPath)
				if err := os.WriteFile(plistPath, []byte(plistContent), 0o644); err != nil {
					return cli.RuntimeError("WRITE_PLIST_FAILED", fmt.Sprintf("Failed to write %s: %v", plistPath, err), err)
				}
				if st, err := os.Stat(addrFile); err == nil && st.Size() > 0 {
					domain := fmt.Sprintf("gui/%d", hooks.uid())
					service := fmt.Sprintf("%s/%s", domain, label)
					if _, perr := app.Runner.Run(ctx, "launchctl", "print", service); perr != nil {
						_, _ = app.Runner.Run(ctx, "launchctl", "bootstrap", domain, plistPath)
					}
					_, _ = app.Runner.Run(ctx, "launchctl", "kickstart", "-k", service)
					res.LaunchAgentLoaded = true
				}
			} else {
				res.Warnings = append(res.Warnings, "Non-macOS host detected: bridge script and SSH config installed; start `~/.local/bin/spacepro-wireless-bridge` via systemd user service.")
			}

			return renderBridgeInstall(cmd, app, res)
		},
	}

	cmd.Flags().StringVar(&keyName, "key-name", defaultTailcatKeyName, "tailcat client key name")
	cmd.Flags().StringVar(&sshKey, "ssh-key", "", "SSH private key path for Space Pro (auto-detects ~/.ssh/id_ed25519 if omitted)")
	cmd.Flags().StringVar(&sshHost, "ssh-host", defaultSSHHostAlias, "SSH config Host alias")
	cmd.Flags().StringVar(&sshConfigPath, "ssh-config", "", "Destination SSH config path (default: ~/.ssh/config.d/spacepro.conf)")
	cmd.Flags().StringVar(&addrFile, "addr-file", "", "Path to headset tailcat.addr file (default: ~/.config/spacepro/tailcat.addr)")
	cmd.Flags().StringVar(&label, "label", defaultWirelessLabel, "macOS LaunchAgent label")
	cmd.Flags().IntVar(&adbLocalPort, "adb-local-port", defaultADBLocalPort, "Local loopback port forwarded to headset ADB :5555")
	cmd.Flags().IntVar(&sshLocalPort, "ssh-local-port", defaultSSHLocalPort, "Local loopback port forwarded to headset spacepro-sshd :2222")
	cmd.Flags().IntVar(&castLocalPort, "cast-local-port", defaultCastLocalPort, "Local loopback port forwarded to headset PicoCast :3342")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func renderBridgeInstall(cmd *cobra.Command, app *cli.App, res BridgeInstallResult) error {
	return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
		title := "Wireless Tailcat Bridge Installed"
		if res.DryRun {
			title = "Wireless Tailcat Bridge Install Plan (Dry Run)"
		}
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "Bridge Script", res.BridgeScriptPath)
		cli.PrintKV(w, "LaunchAgent", fmt.Sprintf("%s (%s)", res.Label, res.PlistPath))
		cli.PrintKV(w, "SSH Config", fmt.Sprintf("%s (Host %s, IdentityAgent none, UseKeychain yes)", res.SSHConfigPath, res.SSHHostAlias))
		cli.PrintKV(w, "Loopback Forwards", "127.0.0.1 -> "+strings.Join(res.Ports, ", "))
		for _, warn := range res.Warnings {
			cli.PrintWarning(w, warn, color)
		}
	})
}

// WirelessUpResult is returned by `spacepro wireless up`.
type WirelessUpResult struct {
	DryRun          bool            `json:"dry_run"`
	USBDetected     bool            `json:"usb_detected"`
	TunnelMode      string          `json:"tunnel_mode"` // adb | ssh-r
	WirelessTarget  string          `json:"wireless_target"`
	ReversePorts    []int           `json:"reverse_ports"`
	ReverseList     []string        `json:"reverse_list,omitempty"`
	USBFFSConflict  bool            `json:"usbffs_conflict"`
	SSHOK           bool            `json:"ssh_ok"`
	SSHOutput       string          `json:"ssh_output,omitempty"`
	CastWakeOK      bool            `json:"cast_wake_ok"`
	Steps           []BootstrapStep `json:"steps"`
	Warnings        []string        `json:"warnings,omitempty"`
}

func newUpCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		keyName        string
		addrFile       string
		label          string
		adbLocalPort   int
		sshLocalPort   int
		castLocalPort  int
		sshHost        string
		reversePorts   []string
		tunnelMode     string
		sshdBin        string
		tailcatBin     string
		authorizedKeys string
		skipCastCheck  bool
	)

	cmd := &cobra.Command{
		Use:   "up",
		Short: "Bring up full untethered Space Pro wireless bridge (phantom-fix, setsid sshd+tailcat, LaunchAgent, wireless reverse tunnels without UsbFfs overwrite)",
		Long:  "Automates verified untethered wireless setup: when USB is attached, applies max_phantom_processes=2147483647, adb tcpip 5555, setsid spacepro-sshd & tailcat serve --allow=<client-pub> --full-address --log, pulls tailcat.addr, starts the LaunchAgent bridge, connects wireless ADB 127.0.0.1:15555, and maps reverse tunnels ONLY on wireless TCP or SSH -R (never UsbFfs!).",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			tunnelMode = strings.ToLower(strings.TrimSpace(tunnelMode))
			if tunnelMode != "adb" && tunnelMode != "ssh-r" {
				return cli.ValidationError("INVALID_TUNNEL_MODE", fmt.Sprintf("Unsupported --tunnel-mode %q (expected adb or ssh-r).", tunnelMode))
			}

			ports, err := parsePortList(reversePorts, DefaultCompanionReversePorts)
			if err != nil {
				return err
			}

			home := hooks.homeDir()
			if addrFile == "" {
				addrFile = filepath.Join(home, ".config", "spacepro", "tailcat.addr")
			}
			plistPath := filepath.Join(home, "Library", "LaunchAgents", label+".plist")
			wirelessADBTarget := fmt.Sprintf("127.0.0.1:%d", adbLocalPort)

			baseADB := adb.NewClient(app.Runner, "")
			devices, _ := baseADB.Devices(ctx)

			var usbDev *adb.Device
			explicitSerial := app.DeviceSerial()
			for i := range devices {
				d := devices[i]
				if d.State != "device" {
					continue
				}
				if explicitSerial != "" && d.Serial == explicitSerial && d.Transport == "usb" {
					usbDev = &d
					break
				}
				if explicitSerial == "" && d.Transport == "usb" {
					usbDev = &d
					break
				}
			}

			res := WirelessUpResult{
				DryRun:         app.Options.DryRun,
				USBDetected:    usbDev != nil,
				TunnelMode:     tunnelMode,
				WirelessTarget: wirelessADBTarget,
				ReversePorts:   ports,
				Steps:          []BootstrapStep{},
			}

			if app.Options.DryRun {
				if usbDev != nil {
					res.Steps = append(res.Steps,
						BootstrapStep{Name: "phantom_fix", Status: "planned", Detail: "device_config set_sync_disabled_for_tests persistent && max_phantom_processes=" + defaultPhantomLimit},
						BootstrapStep{Name: "adb_tcpip", Status: "planned", Detail: "adb tcpip 5555 (if service.adb.tcp.port != 5555)"},
						BootstrapStep{Name: "headset_daemons", Status: "planned", Detail: "setsid spacepro-sshd (:2222) + setsid tailcat serve --allow=<client-pub> --full-address --log ssh,files,perf,2222,5555,3342"},
						BootstrapStep{Name: "pull_tailcat_addr", Status: "planned", Detail: "adb pull /data/local/tmp/.spacepro-ssh/tailcat.addr -> " + addrFile},
					)
				} else {
					res.Steps = append(res.Steps, BootstrapStep{Name: "usb_bootstrap", Status: "skipped", Detail: "No USB headset attached; reusing existing " + addrFile})
				}
				res.Steps = append(res.Steps,
					BootstrapStep{Name: "launch_agent", Status: "planned", Detail: fmt.Sprintf("Ensure LaunchAgent %s forwards 127.0.0.1:{%d,%d,%d}", label, adbLocalPort, sshLocalPort, castLocalPort)},
					BootstrapStep{Name: "wireless_adb", Status: "planned", Detail: "adb connect " + wirelessADBTarget},
					BootstrapStep{Name: "reverse_tunnels", Status: "planned", Detail: fmt.Sprintf("Map %d companion port(s) via %s strictly on wireless transport (zero UsbFfs overwrite)", len(ports), tunnelMode)},
					BootstrapStep{Name: "verify_ssh", Status: "planned", Detail: "ssh -T -o BatchMode=yes " + sshHost + " 'getprop ro.product.model'"},
				)
				return renderWirelessUp(cmd, app, res)
			}

			// Step 1: USB headset bootstrap when USB is attached.
			if usbDev != nil {
				usbClient := baseADB.WithSerial(usbDev.Serial)
				// 1a. Android 16 phantom process killer fix
				if _, err := usbClient.Shell(ctx, "device_config set_sync_disabled_for_tests persistent && device_config put activity_manager max_phantom_processes "+defaultPhantomLimit+" && settings put global settings_enable_monitor_phantom_procs false"); err != nil {
					return err
				}
				res.Steps = append(res.Steps, BootstrapStep{Name: "phantom_fix", Status: "ok", Detail: "Set max_phantom_processes=" + defaultPhantomLimit})

				// 1b. adb tcpip 5555 if not already enabled
				tcpPort, _ := usbClient.GetProp(ctx, "service.adb.tcp.port")
				if strings.TrimSpace(tcpPort) != "5555" {
					if err := usbClient.TCPIP(ctx, 5555); err != nil {
						return err
					}
					_ = hooks.sleep(ctx, 1500*time.Millisecond)
					_, _ = usbClient.Run(ctx, "wait-for-device")
					res.Steps = append(res.Steps, BootstrapStep{Name: "adb_tcpip", Status: "ok", Detail: "Enabled adb tcpip 5555"})
				} else {
					res.Steps = append(res.Steps, BootstrapStep{Name: "adb_tcpip", Status: "ok", Detail: "service.adb.tcp.port already 5555"})
				}

				// 1c. Client tailcat public key for --allow=<client-pub>
				tcBin, err := app.Runner.LookPath("tailcat")
				if err != nil {
					return cli.OfflineError("TAILCAT_NOT_FOUND", "Local `tailcat` binary not found in PATH.").
						WithRemediation("Install desktop tailcat and run `spacepro wireless bridge-install`.")
				}
				pubRes, err := app.Runner.Run(ctx, tcBin, "--key="+keyName, "printpub")
				if err != nil || strings.TrimSpace(pubRes.Stdout) == "" {
					return cli.OfflineError("TAILCAT_KEY_MISSING", fmt.Sprintf("Failed to read tailcat client public key for --key=%s.", keyName)).
						WithRemediation("Run `spacepro wireless bridge-install` first.")
				}
				clientPub := strings.TrimSpace(pubRes.Stdout)

				// 1d. Push binaries/authorized_keys if missing or explicitly supplied.
				if _, err := usbClient.Shell(ctx, fmt.Sprintf("mkdir -p '%s' && chmod 700 '%s'", remoteSSHDir, remoteSSHDir)); err != nil {
					return err
				}
				sshdExists, _ := usbClient.Shell(ctx, fmt.Sprintf("[ -x '%s' ] && echo yes || echo no", remoteSSHDBin))
				if sshdBin != "" || strings.TrimSpace(sshdExists) != "yes" {
					localSSHD, cleanupSSHD, _, serr := ensureSSHDBinary(ctx, app.Runner, sshdBin)
					if serr != nil {
						return serr
					}
					defer cleanupSSHD()
					if err := usbClient.Push(ctx, localSSHD, remoteSSHDBin); err != nil {
						return err
					}
				}
				authExists, _ := usbClient.Shell(ctx, fmt.Sprintf("[ -s '%s/authorized_keys' ] && echo yes || echo no", remoteSSHDir))
				if authorizedKeys != "" || strings.TrimSpace(authExists) != "yes" {
					authPath, _, cleanupKeys, kerr := collectAuthorizedKeys(authorizedKeys)
					if kerr != nil {
						return kerr
					}
					defer cleanupKeys()
					if err := usbClient.Push(ctx, authPath, remoteSSHDir+"/authorized_keys"); err != nil {
						return err
					}
				}
				tcExists, _ := usbClient.Shell(ctx, fmt.Sprintf("[ -x '%s' ] && echo yes || echo no", remoteTailcatBin))
				if tailcatBin != "" || strings.TrimSpace(tcExists) != "yes" {
					if localTC, ok := findLocalBinary(tailcatBin, filepath.Join("bin", "tailcat-linux-arm64")); ok {
						if err := usbClient.Push(ctx, localTC, remoteTailcatBin); err != nil {
							return err
						}
					}
				}

				// 1e. Start setsid spacepro-sshd + setsid tailcat serve --allow=<client-pub> --full-address --log
				startCmd := fmt.Sprintf(
					`export HOME='%s' XDG_CONFIG_HOME='%s'; chmod 755 '%s' '%s' 2>/dev/null || true; chmod 600 '%s/authorized_keys' 2>/dev/null || true; `+
						`SETSID_BIN=''; command -v setsid >/dev/null 2>&1 && SETSID_BIN='setsid'; `+
						`if [ -z "$(pidof spacepro-sshd 2>/dev/null || true)" ]; then nohup $SETSID_BIN '%s' -listen 0.0.0.0:2222 -host-key '%s/ssh_host_ed25519_key' -authorized-keys '%s/authorized_keys' </dev/null >'%s/sshd.log' 2>&1 & echo $! > '%s/sshd.pid'; fi; `+
						`if [ -z "$(pidof tailcat 2>/dev/null || true)" ] || [ ! -s '%s/tailcat.addr' ]; then for p in $(pidof tailcat 2>/dev/null || true); do kill "$p" 2>/dev/null || true; done; rm -f '%s/tailcat.addr'; TAILCAT_ADDR_FILE='%s/tailcat.addr' nohup $SETSID_BIN '%s' --key='%s/tailcat.private.json' serve --allow='%s' --full-address --log --ssh-authorized-keys='%s/authorized_keys' --files=/data/local/tmp:ro ssh,files,perf,2222,5555,3342 </dev/null >'%s/tailcat.log' 2>&1 & echo $! > '%s/tailcat.pid'; i=0; while [ $i -lt 30 ]; do [ -s '%s/tailcat.addr' ] && break; sleep 0.5; i=$((i+1)); done; fi`,
					remoteSSHDir, remoteSSHDir, remoteSSHDBin, remoteTailcatBin, remoteSSHDir,
					remoteSSHDBin, remoteSSHDir, remoteSSHDir, remoteSSHDir, remoteSSHDir,
					remoteSSHDir, remoteSSHDir, remoteSSHDir, remoteTailcatBin, remoteSSHDir, clientPub, remoteSSHDir, remoteSSHDir, remoteSSHDir, remoteSSHDir,
				)
				if _, err := usbClient.Shell(ctx, startCmd); err != nil {
					return err
				}
				res.Steps = append(res.Steps, BootstrapStep{Name: "headset_daemons", Status: "ok", Detail: "Started setsid spacepro-sshd (:2222) and tailcat serve --allow=<client-pub> --full-address --log"})

				// 1f. Pull tailcat.addr to local 0600 file
				if err := mkdirAllForFile(addrFile); err != nil {
					return cli.RuntimeError("ADDR_DIR_FAILED", fmt.Sprintf("Failed to create dir for %s: %v", addrFile, err), err)
				}
				if err := usbClient.Pull(ctx, remoteSSHDir+"/tailcat.addr", addrFile); err != nil {
					return err
				}
				_ = os.Chmod(addrFile, 0o600)
				res.Steps = append(res.Steps, BootstrapStep{Name: "pull_tailcat_addr", Status: "ok", Detail: "Pulled tailcat.addr to " + addrFile})
			} else {
				st, err := os.Stat(addrFile)
				if err != nil || st.Size() == 0 {
					return cli.OfflineError("TAILCAT_ADDR_MISSING", fmt.Sprintf("USB headset not attached and %s is missing or empty.", addrFile)).
						WithRemediation("Plug Space Pro via USB-C for 3 seconds and run `spacepro wireless up` once to bootstrap tailcat.addr.")
				}
				res.Steps = append(res.Steps, BootstrapStep{Name: "usb_bootstrap", Status: "skipped", Detail: "USB not attached; using existing tailcat.addr"})
			}

			// Step 2: Ensure macOS LaunchAgent bridge is active.
			if hooks.goos() == "darwin" {
				domain := fmt.Sprintf("gui/%d", hooks.uid())
				service := fmt.Sprintf("%s/%s", domain, label)
				if _, perr := app.Runner.Run(ctx, "launchctl", "print", service); perr != nil {
					if _, statErr := os.Stat(plistPath); statErr != nil {
						return cli.OfflineError("BRIDGE_PLIST_MISSING", fmt.Sprintf("LaunchAgent plist %s not found.", plistPath)).
							WithRemediation("Run `spacepro wireless bridge-install` first.")
					}
					if bRes, bErr := app.Runner.Run(ctx, "launchctl", "bootstrap", domain, plistPath); bErr != nil {
						return cli.RuntimeError("LAUNCHCTL_BOOTSTRAP_FAILED", fmt.Sprintf("launchctl bootstrap failed: %s", strings.TrimSpace(bRes.Stderr)), bErr)
					}
				}
				if usbDev != nil {
					_, _ = app.Runner.Run(ctx, "launchctl", "kickstart", "-k", service)
				} else {
					_, _ = app.Runner.Run(ctx, "launchctl", "kickstart", service)
				}
				res.Steps = append(res.Steps, BootstrapStep{Name: "launch_agent", Status: "ok", Detail: "LaunchAgent " + label + " active"})
			}

			// Step 3: Wait for local bridge ports 127.0.0.1:{adbLocalPort, sshLocalPort, castLocalPort}.
			requiredPorts := []int{adbLocalPort, sshLocalPort, castLocalPort}
			ready := false
			for attempt := 0; attempt < 20; attempt++ {
				allUp := true
				for _, p := range requiredPorts {
					if derr := hooks.dialTCP(ctx, fmt.Sprintf("127.0.0.1:%d", p)); derr != nil {
						allUp = false
						break
					}
				}
				if allUp {
					ready = true
					break
				}
				if err := hooks.sleep(ctx, 300*time.Millisecond); err != nil {
					return err
				}
			}
			if !ready {
				return cli.OfflineError("WIRELESS_BRIDGE_PORTS_UNREADY", fmt.Sprintf("Loopback bridge ports 127.0.0.1:{%d,%d,%d} did not open in time.", adbLocalPort, sshLocalPort, castLocalPort)).
					WithRemediation("Check ~/Library/Logs/spacepro-wireless.log and run `spacepro wireless doctor`.")
			}
			res.Steps = append(res.Steps, BootstrapStep{Name: "bridge_ports", Status: "ok", Detail: fmt.Sprintf("127.0.0.1:{%d,%d,%d} accepting connections", adbLocalPort, sshLocalPort, castLocalPort)})

			// Step 4: Connect wireless ADB (127.0.0.1:15555) and configure reverse tunnels WITHOUT UsbFfs overwrite!
			if _, err := baseADB.Connect(ctx, wirelessADBTarget); err != nil {
				return err
			}
			wirelessADB := baseADB.WithSerial(wirelessADBTarget)
			res.Steps = append(res.Steps, BootstrapStep{Name: "wireless_adb", Status: "ok", Detail: "Connected " + wirelessADBTarget})

			if tunnelMode == "adb" {
				// CRITICAL: apply adb reverse STRICTLY on the wireless TCP transport (127.0.0.1:15555), NEVER on USB serial!
				for _, p := range ports {
					spec := fmt.Sprintf("tcp:%d", p)
					if err := wirelessADB.Reverse(ctx, spec, spec); err != nil {
						return err
					}
				}
				revRes, _ := wirelessADB.Run(ctx, "reverse", "--list")
				res.ReverseList = splitNonEmptyLines(revRes.Stdout)
				for _, line := range res.ReverseList {
					if strings.Contains(line, "UsbFfs") {
						res.USBFFSConflict = true
						res.Warnings = append(res.Warnings, "Detected UsbFfs reverse binding on headset — unplugging USB will drop UsbFfs mappings! Re-run after unplugging USB or use `--tunnel-mode ssh-r`.")
						break
					}
				}
				res.Steps = append(res.Steps, BootstrapStep{Name: "reverse_tunnels", Status: "ok", Detail: fmt.Sprintf("Mapped %d port(s) on %s (non-UsbFfs TCP transport)", len(ports), wirelessADBTarget)})
			} else {
				// Wireless SSH -R reverse tunnels via spacepro-sshd tcpip-forward (100% immune to UsbFfs!).
				sshArgs := []string{
					"-f", "-N",
					"-o", "BatchMode=yes",
					"-o", "ExitOnForwardFailure=yes",
					"-o", "ServerAliveInterval=15",
				}
				for _, p := range ports {
					sshArgs = append(sshArgs, "-R", fmt.Sprintf("127.0.0.1:%d:127.0.0.1:%d", p, p))
				}
				sshArgs = append(sshArgs, sshHost)
				if sRes, serr := app.Runner.Run(ctx, "ssh", sshArgs...); serr != nil {
					return cli.RuntimeError("SSH_REVERSE_FAILED", fmt.Sprintf("Wireless ssh -R tunnel failed: %s", strings.TrimSpace(sRes.Stderr)), serr)
				}
				res.Steps = append(res.Steps, BootstrapStep{Name: "reverse_tunnels", Status: "ok", Detail: fmt.Sprintf("Opened %d wireless ssh -R reverse tunnel(s) via %s (UsbFfs-immune)", len(ports), sshHost)})
			}

			// Step 5: Verify wireless SSH batch probe.
			if sRes, serr := app.Runner.Run(ctx, "ssh", "-T", "-o", "BatchMode=yes", "-o", "ConnectTimeout=8", sshHost, `printf "SSH OK: %s %s\n" "$(getprop ro.product.model)" "$(uname -r)"`); serr == nil {
				res.SSHOK = true
				res.SSHOutput = strings.TrimSpace(sRes.Stdout)
				res.Steps = append(res.Steps, BootstrapStep{Name: "verify_ssh", Status: "ok", Detail: res.SSHOutput})
			} else {
				res.Warnings = append(res.Warnings, "Wireless SSH check failed: "+strings.TrimSpace(sRes.Stderr))
				res.Steps = append(res.Steps, BootstrapStep{Name: "verify_ssh", Status: "warn", Detail: strings.TrimSpace(sRes.Stderr)})
			}

			// Step 6: Optional wireless 4K HTTP-FLV cast API check.
			if !skipCastCheck {
				wakeURL := fmt.Sprintf("http://127.0.0.1:%d/api/cast_initiative", castLocalPort)
				payload, _ := json.Marshal(map[string]any{
					"userAgent": "mozilla/5.0", "browser": "Chrome", "browserVersion": "158.0.0.0",
					"osName": "mac", "osVersion": "10.15.7", "deviceName": "", "platform": "Macintosh",
					"clientHeight": 1080, "clientWidth": 1920, "isOnLine": true, "language": "zh-CN", "timeInterval": 16,
				})
				req, _ := http.NewRequestWithContext(ctx, http.MethodPost, wakeURL, bytes.NewReader(payload))
				req.Header.Set("Content-Type", "application/json")
				if resp, cerr := hooks.httpClient().Do(req); cerr == nil {
					_ = resp.Body.Close()
					if resp.StatusCode >= 200 && resp.StatusCode < 300 {
						res.CastWakeOK = true
						res.Steps = append(res.Steps, BootstrapStep{Name: "verify_cast", Status: "ok", Detail: "4K HTTP-FLV cast API healthy on 127.0.0.1:" + strconv.Itoa(castLocalPort)})
					}
				} else {
					res.Steps = append(res.Steps, BootstrapStep{Name: "verify_cast", Status: "warn", Detail: "Cast API wake skipped/unreachable (headset may be asleep)"})
				}
			}

			return renderWirelessUp(cmd, app, res)
		},
	}

	cmd.Flags().StringVar(&keyName, "key-name", defaultTailcatKeyName, "tailcat client key name")
	cmd.Flags().StringVar(&addrFile, "addr-file", "", "Path to headset tailcat.addr file (default: ~/.config/spacepro/tailcat.addr)")
	cmd.Flags().StringVar(&label, "label", defaultWirelessLabel, "macOS LaunchAgent label")
	cmd.Flags().IntVar(&adbLocalPort, "adb-local-port", defaultADBLocalPort, "Local loopback wireless ADB port")
	cmd.Flags().IntVar(&sshLocalPort, "ssh-local-port", defaultSSHLocalPort, "Local loopback wireless SSH port")
	cmd.Flags().IntVar(&castLocalPort, "cast-local-port", defaultCastLocalPort, "Local loopback wireless 4K cast port")
	cmd.Flags().StringVar(&sshHost, "ssh-host", defaultSSHHostAlias, "SSH Host alias from ~/.ssh/config.d/spacepro.conf")
	cmd.Flags().StringSliceVar(&reversePorts, "reverse-ports", nil, "Companion reverse ports (default: 3333,8081,18660,18662,19514,9477,9488,9499)")
	cmd.Flags().StringVar(&tunnelMode, "tunnel-mode", "adb", "Reverse tunnel transport: adb (strictly 127.0.0.1:15555 TCP, never UsbFfs) or ssh-r (spacepro-sshd tcpip-forward)")
	cmd.Flags().StringVar(&sshdBin, "sshd-bin", "", "Path to prebuilt linux/arm64 spacepro-sshd binary")
	cmd.Flags().StringVar(&tailcatBin, "tailcat-bin", "", "Path to prebuilt linux/arm64 tailcat binary")
	cmd.Flags().StringVar(&authorizedKeys, "authorized-keys", "", "Path to OpenSSH authorized_keys file (default: ~/.ssh/*.pub)")
	cmd.Flags().BoolVar(&skipCastCheck, "skip-cast-check", false, "Skip POST /api/cast_initiative check on 127.0.0.1:13342")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func renderWirelessUp(cmd *cobra.Command, app *cli.App, res WirelessUpResult) error {
	return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
		title := "Wireless Bridge Up (Safe to Unplug USB)"
		if res.DryRun {
			title = "Wireless Bridge Up Plan (Dry Run)"
		}
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "Wireless ADB", res.WirelessTarget)
		cli.PrintKV(w, "Tunnel Mode", res.TunnelMode)
		cli.PrintKV(w, "SSH Ready", fmt.Sprintf("%t", res.SSHOK))
		cli.PrintKV(w, "UsbFfs Conflict", fmt.Sprintf("%t", res.USBFFSConflict))
		rows := make([][]string, 0, len(res.Steps))
		for _, s := range res.Steps {
			rows = append(rows, []string{cli.Badge(s.Status, color), s.Name, app.Redact(s.Detail)})
		}
		cli.PrintTable(w, []string{"STATUS", "STEP", "DETAIL"}, rows)
		for _, warn := range res.Warnings {
			cli.PrintWarning(w, app.Redact(warn), color)
		}
	})
}

// DoctorCheck represents one diagnostic check in `spacepro wireless doctor`.
type DoctorCheck struct {
	Name        string `json:"name"`
	Status      string `json:"status"` // ok | warn | fail
	Summary     string `json:"summary"`
	Remediation string `json:"remediation,omitempty"`
}

// WirelessDoctorResult is returned by `spacepro wireless doctor`.
type WirelessDoctorResult struct {
	Status               string        `json:"status"` // ok | warn | fail
	LaunchAgentRunning   bool          `json:"launch_agent_running"`
	SSHConfigBypass1P    bool          `json:"ssh_config_bypass_1password"`
	SSHConfigUseKeychain bool          `json:"ssh_config_use_keychain"`
	BridgePortsOpen      map[int]bool  `json:"bridge_ports_open"`
	WirelessADBState     string        `json:"wireless_adb_state"`
	HeadsetShellStatus   string        `json:"headset_shell_status"`
	WirelessADBOnline    bool          `json:"wireless_adb_online"`
	USBFFSReverseChecked bool          `json:"usbffs_reverse_checked"`
	USBFFSReverseHazard  bool          `json:"usbffs_reverse_hazard"`
	PhantomLimit         string        `json:"phantom_limit,omitempty"`
	SSHReachable         bool          `json:"ssh_reachable"`
	Checks               []DoctorCheck `json:"checks"`
}

const (
	doctorTimeLimit  = 7 * time.Second
	doctorADBTimeout = 2 * time.Second
	doctorSSHTimeout = 3 * time.Second
	doctorShellReply = "spacepro-doctor-ok"
)

// An ADB server can keep advertising a transport after the remote headset stops responding.
func doctorADBChecks(ctx context.Context, runner cli.CommandRunner, serial string, res *WirelessDoctorResult) []DoctorCheck {
	client := adb.NewClient(runner, serial)
	res.WirelessADBState = "not_listed"
	res.HeadsetShellStatus = "not_checked"

	listCtx, cancel := context.WithTimeout(ctx, doctorADBTimeout)
	devices, err := client.Devices(listCtx)
	listExpired := listCtx.Err() != nil
	cancel()
	if err != nil || listExpired {
		res.WirelessADBState = "listing_failed"
		return []DoctorCheck{{Name: "wireless_adb", Status: "warn", Summary: "Could not read the local ADB transport list."}}
	}
	for _, device := range devices {
		if device.Serial == serial {
			res.WirelessADBState = device.State
			break
		}
	}
	if res.WirelessADBState != "device" {
		return []DoctorCheck{{Name: "wireless_adb", Status: "warn", Summary: "Selected bridge ADB transport state: " + res.WirelessADBState + ". Headset shell not checked."}}
	}

	shellCtx, cancel := context.WithTimeout(ctx, doctorADBTimeout)
	reply, err := client.Shell(shellCtx, "echo "+doctorShellReply)
	shellErr := shellCtx.Err()
	cancel()
	switch {
	case errors.Is(shellErr, context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded):
		res.HeadsetShellStatus = "timeout"
		return []DoctorCheck{{Name: "wireless_adb", Status: "fail", Summary: "ADB lists the bridge as device; the headset shell round trip timed out."}}
	case shellErr != nil || err != nil:
		res.HeadsetShellStatus = "failed"
		return []DoctorCheck{{Name: "wireless_adb", Status: "fail", Summary: "ADB lists the bridge as device; the headset shell command failed."}}
	case reply != doctorShellReply:
		res.HeadsetShellStatus = "unexpected_reply"
		return []DoctorCheck{{Name: "wireless_adb", Status: "fail", Summary: "ADB lists the bridge as device; the headset shell did not return the expected reply."}}
	}
	res.HeadsetShellStatus = "responsive"
	res.WirelessADBOnline = true
	checks := []DoctorCheck{{Name: "wireless_adb", Status: "ok", Summary: "Headset shell answered through the selected wireless ADB bridge."}}

	// Both remaining reads share a deadline in case the link drops after the shell check.
	detailCtx, cancel := context.WithTimeout(ctx, doctorADBTimeout)
	defer cancel()
	reverse, err := client.Run(detailCtx, "reverse", "--list")
	if err != nil || detailCtx.Err() != nil {
		checks = append(checks, DoctorCheck{Name: "usbffs_reverse_guard", Status: "warn", Summary: "Could not read ADB reverse mappings; UsbFfs hazard unknown."})
	} else {
		res.USBFFSReverseChecked = true
		for _, line := range splitNonEmptyLines(reverse.Stdout) {
			if strings.Contains(line, "UsbFfs") {
				res.USBFFSReverseHazard = true
				break
			}
		}
		if res.USBFFSReverseHazard {
			checks = append(checks, DoctorCheck{Name: "usbffs_reverse_guard", Status: "warn", Summary: "ADB reverse contains UsbFfs bindings that depend on USB.", Remediation: "Review the companion tunnels before unplugging USB."})
		} else {
			checks = append(checks, DoctorCheck{Name: "usbffs_reverse_guard", Status: "ok", Summary: "Read ADB reverse mappings; no UsbFfs bindings."})
		}
	}

	phantom, err := client.Shell(detailCtx, "device_config get activity_manager max_phantom_processes")
	if err != nil || detailCtx.Err() != nil {
		return append(checks, DoctorCheck{Name: "android16_phantom_limit", Status: "warn", Summary: "Could not read the Android phantom-process limit."})
	}
	res.PhantomLimit = phantom
	if phantom == defaultPhantomLimit {
		return append(checks, DoctorCheck{Name: "android16_phantom_limit", Status: "ok", Summary: "max_phantom_processes=" + defaultPhantomLimit + "."})
	}
	return append(checks, DoctorCheck{Name: "android16_phantom_limit", Status: "warn", Summary: fmt.Sprintf("max_phantom_processes=%q (Android 16 may kill background sshd/tailcat).", emptyFallback(phantom, "unset")), Remediation: "Run `spacepro system phantom-fix --confirm` or `spacepro wireless up`."})
}

func newDoctorCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		adbPaths       bool
		listADBServers bool
		adbServerPort  string
		serialFile     string
		label          string
		sshConfigPath  string
		addrFile       string
		adbLocalPort   int
		sshLocalPort   int
		castLocalPort  int
		sshHost        string
		keyName        string
	)

	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Diagnose the complete wireless parity stack (tailcat LaunchAgent, 1Password IdentityAgent bypass, UsbFfs reverse hazard, phantom limit, SSH)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if listADBServers {
				return listDoctorADBServers(cmd, app, hooks)
			}
			if adbPaths || serialFile != "" || cmd.Flags().Changed("adb-server-port") {
				endpoint, err := resolveDoctorADBServer(app.Getenv, adbServerPort, cmd.Flags().Changed("adb-server-port"))
				if err != nil {
					return err
				}
				return runDoctorADBPaths(cmd, app, hooks, serialFile, endpoint)
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), doctorTimeLimit)
			defer cancel()
			home := hooks.homeDir()
			if addrFile == "" {
				addrFile = filepath.Join(home, ".config", "spacepro", "tailcat.addr")
			}
			if sshConfigPath == "" {
				sshConfigPath = filepath.Join(home, ".ssh", "config.d", "spacepro.conf")
			}

			res := WirelessDoctorResult{
				Status:          "ok",
				BridgePortsOpen: map[int]bool{},
				Checks:          []DoctorCheck{},
			}
			mark := func(sev string) {
				if sev == "fail" {
					res.Status = "fail"
				} else if sev == "warn" && res.Status == "ok" {
					res.Status = "warn"
				}
			}

			// 1. tailcat binary + client key
			if tcBin, err := app.Runner.LookPath("tailcat"); err == nil {
				if pubRes, perr := app.Runner.Run(ctx, tcBin, "--key="+keyName, "printpub"); perr == nil && strings.TrimSpace(pubRes.Stdout) != "" {
					res.Checks = append(res.Checks, DoctorCheck{Name: "tailcat_client_key", Status: "ok", Summary: fmt.Sprintf("tailcat (%s) and client key %q ready.", tcBin, keyName)})
				} else {
					mark("warn")
					res.Checks = append(res.Checks, DoctorCheck{Name: "tailcat_client_key", Status: "warn", Summary: fmt.Sprintf("tailcat key %q not initialized.", keyName), Remediation: "Run `spacepro wireless bridge-install`."})
				}
			} else {
				mark("fail")
				res.Checks = append(res.Checks, DoctorCheck{Name: "tailcat_client_key", Status: "fail", Summary: "tailcat binary not found in PATH.", Remediation: "Install tailcat (`go install github.com/tailscale/tailcat/cmd/tailcat@latest`)."})
			}

			// 2. tailcat.addr file + 0600 permissions
			if st, err := os.Stat(addrFile); err == nil && st.Size() > 0 {
				if st.Mode().Perm()&0o077 != 0 {
					mark("warn")
					res.Checks = append(res.Checks, DoctorCheck{Name: "tailcat_addr_file", Status: "warn", Summary: fmt.Sprintf("%s has loose permissions %04o.", addrFile, st.Mode().Perm()), Remediation: "Run `chmod 600 " + addrFile + "`."})
				} else {
					res.Checks = append(res.Checks, DoctorCheck{Name: "tailcat_addr_file", Status: "ok", Summary: addrFile + " present (mode 0600, contents redacted)."})
				}
			} else {
				mark("fail")
				res.Checks = append(res.Checks, DoctorCheck{Name: "tailcat_addr_file", Status: "fail", Summary: addrFile + " missing or empty.", Remediation: "Plug Space Pro via USB once and run `spacepro wireless up`."})
			}

			// 3. LaunchAgent status (darwin)
			if hooks.goos() == "darwin" {
				service := fmt.Sprintf("gui/%d/%s", hooks.uid(), label)
				if lRes, lerr := app.Runner.Run(ctx, "launchctl", "print", service); lerr == nil && (strings.Contains(lRes.Stdout, "state = running") || reWirelessPID.MatchString(lRes.Stdout)) {
					res.LaunchAgentRunning = true
					res.Checks = append(res.Checks, DoctorCheck{Name: "launch_agent", Status: "ok", Summary: "LaunchAgent " + label + " is running."})
				} else {
					mark("warn")
					res.Checks = append(res.Checks, DoctorCheck{Name: "launch_agent", Status: "warn", Summary: "LaunchAgent " + label + " is not running.", Remediation: "Run `spacepro wireless bridge-install && spacepro wireless up`."})
				}
			}

			// 4. ~/.ssh/config.d/spacepro.conf 1Password Agent bypass audit
			onePasswordAgent := app.Getenv != nil && strings.Contains(strings.ToLower(app.Getenv("SSH_AUTH_SOCK")), "1password")
			if data, err := os.ReadFile(sshConfigPath); err == nil {
				txt := strings.ToLower(string(data))
				for _, line := range strings.Split(txt, "\n") {
					directive, _, _ := strings.Cut(line, "#")
					fields := strings.Fields(strings.Replace(directive, "=", " ", 1))
					if len(fields) >= 2 && fields[0] == "identityagent" && strings.Contains(strings.Join(fields[1:], " "), "1password") {
						onePasswordAgent = true
					}
				}
				res.SSHConfigBypass1P = strings.Contains(txt, "identityagent none")
				res.SSHConfigUseKeychain = strings.Contains(txt, "usekeychain yes")
				if res.SSHConfigBypass1P {
					res.Checks = append(res.Checks, DoctorCheck{Name: "ssh_config_1password_guard", Status: "ok", Summary: sshConfigPath + " sets `IdentityAgent none` (bypasses 1Password SSH Agent trap)."})
				} else {
					mark("warn")
					res.Checks = append(res.Checks, DoctorCheck{Name: "ssh_config_1password_guard", Status: "warn", Summary: sshConfigPath + " is missing `IdentityAgent none` (1Password SSH Agent may hijack/block non-interactive spacepro SSH).", Remediation: "Run `spacepro wireless bridge-install` to write `IdentityAgent none` + `UseKeychain yes`."})
				}
			} else {
				mark("warn")
				res.Checks = append(res.Checks, DoctorCheck{Name: "ssh_config_1password_guard", Status: "warn", Summary: sshConfigPath + " not found.", Remediation: "Run `spacepro wireless bridge-install`."})
			}

			// 5. Loopback TCP ports 127.0.0.1:{15555,12222,13342}
			allPortsUp := true
			for _, p := range []int{adbLocalPort, sshLocalPort, castLocalPort} {
				up := hooks.dialTCP(ctx, fmt.Sprintf("127.0.0.1:%d", p)) == nil
				res.BridgePortsOpen[p] = up
				if !up {
					allPortsUp = false
				}
			}
			if allPortsUp {
				res.Checks = append(res.Checks, DoctorCheck{Name: "bridge_tcp_ports", Status: "ok", Summary: fmt.Sprintf("All loopback bridge ports open: 127.0.0.1:{%d,%d,%d}.", adbLocalPort, sshLocalPort, castLocalPort)})
			} else {
				mark("fail")
				res.Checks = append(res.Checks, DoctorCheck{Name: "bridge_tcp_ports", Status: "fail", Summary: fmt.Sprintf("One or more loopback ports closed (%v).", res.BridgePortsOpen), Remediation: "Run `spacepro wireless up` and check ~/Library/Logs/spacepro-wireless.log."})
			}

			// 6. Check the headset independently of the Mac relay's listening ports.
			wirelessSerial := fmt.Sprintf("127.0.0.1:%d", adbLocalPort)
			for _, check := range doctorADBChecks(ctx, app.Runner, wirelessSerial, &res) {
				if check.Name == "wireless_adb" && check.Status != "ok" {
					check.Remediation = "Check registered USB, LAN and loopback paths with `spacepro wireless doctor --adb-paths`."
				}
				mark(check.Status)
				res.Checks = append(res.Checks, check)
			}

			// 7. ConnectTimeout ends after the SSH handshake; bound the remote command too.
			sshCtx, stopSSH := context.WithTimeout(ctx, doctorSSHTimeout)
			sshArgs := []string{"-T", "-o", "BatchMode=yes", "-o", "ConnectTimeout=2", "-o", "StrictHostKeyChecking=yes",
				"-o", "UpdateHostKeys=no", "-o", "ClearAllForwardings=yes"}
			sshScope := ""
			if onePasswordAgent {
				sshArgs = append(sshArgs, "-o", "IdentityAgent=none")
				sshScope = " This probe bypassed the configured 1Password agent."
			}
			_, sshErr := app.Runner.RunWithEnv(sshCtx, []string{"SSH_ASKPASS_REQUIRE=never"}, "ssh", append(sshArgs, sshHost, "true")...)
			sshResponsive := sshErr == nil && sshCtx.Err() == nil
			stopSSH()
			if sshResponsive {
				res.SSHReachable = true
				res.Checks = append(res.Checks, DoctorCheck{Name: "wireless_ssh", Status: "ok", Summary: "Non-interactive SSH to `" + sshHost + "` succeeded." + sshScope})
			} else {
				mark("warn")
				res.Checks = append(res.Checks, DoctorCheck{Name: "wireless_ssh", Status: "warn", Summary: "Non-interactive SSH with existing host trust to `" + sshHost + "` did not complete." + sshScope, Remediation: "Verify `spacepro wireless up` and check `ssh -v " + sshHost + "`."})
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Space Pro Wireless Bridge Doctor", color)
				cli.PrintKV(w, "Overall Status", cli.Badge(res.Status, color))
				rows := make([][]string, 0, len(res.Checks))
				for _, c := range res.Checks {
					rows = append(rows, []string{cli.Badge(c.Status, color), c.Name, app.Redact(c.Summary)})
				}
				cli.PrintTable(w, []string{"STATUS", "CHECK", "SUMMARY"}, rows)
				for _, c := range res.Checks {
					if c.Remediation != "" && c.Status != "ok" {
						cli.PrintHint(w, c.Name+": "+app.Redact(c.Remediation), color)
					}
				}
			})
		},
	}

	cmd.Flags().BoolVar(&adbPaths, "adb-paths", false, "Check registered USB, private-network and loopback ADB transports for a responsive Space Pro")
	cmd.Flags().StringVar(&adbServerPort, "adb-server-port", "", "Select an existing ADB server on IPv4 loopback (implies --adb-paths; default 5037 or a local ADB_SERVER_SOCKET / ANDROID_ADB_SERVER_PORT)")
	cmd.Flags().BoolVar(&listADBServers, "list-adb-servers", false, "List this user's loopback ADB listeners from the OS without contacting any server or headset (requires lsof)")
	cmd.Flags().StringVar(&serialFile, "serial-file", "", "Match the headset hardware serial in a local reference file (implies --adb-paths)")
	cmd.MarkFlagsMutuallyExclusive("list-adb-servers", "adb-paths")
	cmd.MarkFlagsMutuallyExclusive("list-adb-servers", "adb-server-port")
	cmd.MarkFlagsMutuallyExclusive("list-adb-servers", "serial-file")
	cmd.Flags().StringVar(&label, "label", defaultWirelessLabel, "macOS LaunchAgent label")
	cmd.Flags().StringVar(&sshConfigPath, "ssh-config", "", "SSH config file path (default: ~/.ssh/config.d/spacepro.conf)")
	cmd.Flags().StringVar(&addrFile, "addr-file", "", "Headset tailcat.addr file path (default: ~/.config/spacepro/tailcat.addr)")
	cmd.Flags().IntVar(&adbLocalPort, "adb-local-port", defaultADBLocalPort, "Local wireless ADB port")
	cmd.Flags().IntVar(&sshLocalPort, "ssh-local-port", defaultSSHLocalPort, "Local wireless SSH port")
	cmd.Flags().IntVar(&castLocalPort, "cast-local-port", defaultCastLocalPort, "Local wireless 4K cast port")
	cmd.Flags().StringVar(&sshHost, "ssh-host", defaultSSHHostAlias, "SSH config Host alias")
	cmd.Flags().StringVar(&keyName, "key-name", defaultTailcatKeyName, "tailcat client key name")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

var reWirelessPID = regexp.MustCompile(`\bpid\s*=\s*\d+`)

func detectDefaultSSHIdentity(home string) string {
	for _, name := range []string{"id_ed25519_spacepro", "id_ed25519", "id_ecdsa", "id_rsa"} {
		candidate := filepath.Join(home, ".ssh", name)
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return "~/.ssh/" + name
		}
	}
	return "~/.ssh/id_ed25519"
}

func hasSSHConfigInclude(mainConfig string) bool {
	data, err := os.ReadFile(mainConfig)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(strings.ToLower(string(data)), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "include ") && strings.Contains(t, "config.d") {
			return true
		}
	}
	return false
}

func renderWirelessBridgeScript(tcBin, keyName, addrFile string, adbLocal, sshLocal, castLocal int) string {
	return fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail

export PATH="/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin:${PATH:-}"
ADDR_FILE="%s"

if [[ ! -s "${ADDR_FILE}" ]]; then
  echo "[spacepro-wireless-bridge] missing ${ADDR_FILE}" >&2
  exit 1
fi

TC_ADDR="$(tr -d '\r\n' < "${ADDR_FILE}")"
exec "%s" --key=%s forward \
  --bind=127.0.0.1 \
  "${TC_ADDR}" \
  %d:5555 %d:2222 %d:3342
`, addrFile, tcBin, keyName, adbLocal, sshLocal, castLocal)
}

func renderSpaceProSSHConfig(hostAlias string, port int, identityFile string, darwin bool) string {
	useKeychain := ""
	if darwin {
		useKeychain = "    UseKeychain yes\n"
	}
	return fmt.Sprintf(`Host %s
    HostName 127.0.0.1
    Port %d
    User shell
    IdentityFile %s
    IdentitiesOnly yes
    IdentityAgent none
%s    ForwardAgent no
    PasswordAuthentication no
    KbdInteractiveAuthentication no
    StrictHostKeyChecking accept-new
    UserKnownHostsFile ~/.ssh/known_hosts.spacepro
    ServerAliveInterval 15
    ServerAliveCountMax 3
`, hostAlias, port, identityFile, useKeychain)
}

func xmlEscWireless(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func renderWirelessLaunchAgentPlist(label, scriptPath, logPath string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>%s</string>
    <key>ProgramArguments</key>
    <array>
        <string>%s</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>ThrottleInterval</key>
    <integer>5</integer>
    <key>StandardOutPath</key>
    <string>%s</string>
    <key>StandardErrorPath</key>
    <string>%s</string>
</dict>
</plist>
`, xmlEscWireless(label), xmlEscWireless(scriptPath), xmlEscWireless(logPath), xmlEscWireless(logPath))
}

func parsePortList(raw []string, fallback []int) ([]int, error) {
	if len(raw) == 0 {
		out := make([]int, len(fallback))
		copy(out, fallback)
		return out, nil
	}
	seen := map[int]bool{}
	var out []int
	for _, entry := range raw {
		for _, tok := range strings.Split(entry, ",") {
			t := strings.TrimSpace(tok)
			if t == "" {
				continue
			}
			p, err := strconv.Atoi(t)
			if err != nil || p < 1 || p > 65535 {
				return nil, cli.ValidationError("INVALID_PORT", fmt.Sprintf("Invalid port %q (must be 1..65535).", t))
			}
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	if len(out) == 0 {
		return nil, cli.ValidationError("INVALID_PORT", "No valid ports provided.")
	}
	return out, nil
}
