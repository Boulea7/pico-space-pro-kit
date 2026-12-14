package mac

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// AssertionController manages a macOS `caffeinate -diu -t <hold>` sleep assertion
// so wear-state keepawake can immediately release the lock the instant the headset is doffed.
type AssertionController interface {
	Hold(ctx context.Context, holdSeconds int) error
	Release() error
	Active() bool
}

type osCaffeinateController struct {
	mu  sync.Mutex
	cmd *exec.Cmd
}

func (c *osCaffeinateController) Hold(ctx context.Context, holdSeconds int) error {
	_ = c.Release()
	c.mu.Lock()
	defer c.mu.Unlock()
	cmd := exec.CommandContext(ctx, "caffeinate", "-diu", "-t", strconv.Itoa(holdSeconds))
	if err := cmd.Start(); err != nil {
		return err
	}
	c.cmd = cmd
	go func(started *exec.Cmd) {
		_ = started.Wait()
		c.mu.Lock()
		if c.cmd == started {
			c.cmd = nil
		}
		c.mu.Unlock()
	}(cmd)
	return nil
}

func (c *osCaffeinateController) Release() error {
	c.mu.Lock()
	cmd := c.cmd
	c.cmd = nil
	c.mu.Unlock()
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	_ = cmd.Process.Kill()
	return nil
}

func (c *osCaffeinateController) Active() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cmd != nil
}

// Hooks allows deterministic offline testing of macOS audits, audio-guard, and keepawake loops.
type Hooks struct {
	GOOS             string
	HomeDir          func() string
	UID              func() int
	ReadFile         func(path string) ([]byte, error)
	WriteFile        func(path string, data []byte, perm os.FileMode) error
	MkdirAll         func(path string, perm os.FileMode) error
	RemoveFile       func(path string) error
	PathExists       func(path string) bool
	NewAssertionCtrl func() AssertionController
	Sleep            func(ctx context.Context, d time.Duration) error
	Now              func() time.Time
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

func (h Hooks) readFile(path string) ([]byte, error) {
	if h.ReadFile != nil {
		return h.ReadFile(path)
	}
	return os.ReadFile(path)
}

func (h Hooks) writeFile(path string, data []byte, perm os.FileMode) error {
	if h.WriteFile != nil {
		return h.WriteFile(path, data, perm)
	}
	return os.WriteFile(path, data, perm)
}

func (h Hooks) mkdirAll(path string, perm os.FileMode) error {
	if h.MkdirAll != nil {
		return h.MkdirAll(path, perm)
	}
	return os.MkdirAll(path, perm)
}

func (h Hooks) removeFile(path string) error {
	if h.RemoveFile != nil {
		return h.RemoveFile(path)
	}
	return os.Remove(path)
}

func (h Hooks) pathExists(path string) bool {
	if h.PathExists != nil {
		return h.PathExists(path)
	}
	_, err := os.Stat(path)
	return err == nil
}

func (h Hooks) newAssertionCtrl() AssertionController {
	if h.NewAssertionCtrl != nil {
		return h.NewAssertionCtrl()
	}
	return &osCaffeinateController{}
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

func (h Hooks) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

// RegisterMacCommands registers `spacepro mac` and its subcommands on root.
func RegisterMacCommands(root *cobra.Command, app *cli.App) {
	RegisterMacCommandsWithHooks(root, app, defaultHooks)
}

// RegisterMacCommandsWithHooks registers mac commands with injectable test hooks.
func RegisterMacCommandsWithHooks(root *cobra.Command, app *cli.App, hooks Hooks) {
	macCmd := cli.NewGroupCommand(
		"mac",
		"macOS display modes, CoreAudio mic guard, Apple Watch / 1Password / PAM unlock audit, and wear-state keepawake",
		"",
	)

	// T17: every mac leaf drives macOS-only subsystems. On Windows/Linux the
	// group stays registered (stable tree, schema and MCP catalog) but leaf
	// invocation fails with MACOS_ONLY instead of opaque missing-binary noise.
	installMacPlatformGuard(macCmd, hooks)

	macCmd.AddCommand(
		newDisplayCheckCmd(app, hooks),
		newConnectDoctorCmd(app, hooks),
		newReplugDrillCmd(app, hooks),
		newPSServerCheckCmd(app, hooks),
		newWatchCheckCmd(app, hooks),
		newKeepAwakeCmd(app, hooks),
		newAudioGuardCmd(app, hooks),
	)

	root.AddCommand(macCmd)
}

// AuditItem describes one read-only macOS audit check.
type AuditItem struct {
	Name        string `json:"name"`
	Status      string `json:"status"` // ok | warn | info
	Summary     string `json:"summary"`
	Remediation string `json:"remediation,omitempty"`
}

// WatchCheckReport is returned by `spacepro mac watch-check`.
type WatchCheckReport struct {
	Platform               string      `json:"platform"`
	MacOSVersion           string      `json:"macos_version,omitempty"`
	ReadOnly               bool        `json:"read_only"`
	AppleWatchAutoUnlock   string      `json:"apple_watch_auto_unlock"` // enabled | pairing_present_needs_toggle_confirm | bluetooth_off | check_system_settings | unavailable
	AppleWatchPairedInList bool        `json:"apple_watch_paired_in_list"`
	AppleWatchLastSeenDate string      `json:"apple_watch_last_seen_date,omitempty"`
	OnePasswordApp         bool        `json:"onepassword_app_installed"`
	OnePasswordCLI         string      `json:"onepassword_cli_version,omitempty"`
	OnePasswordSSHAgent    bool        `json:"onepassword_ssh_agent_socket"`
	SudoLocalConfigured    bool        `json:"sudo_local_configured"`
	SudoLocalModules       []string    `json:"sudo_local_modules,omitempty"`
	IPhoneMirroringReady   bool        `json:"iphone_mirroring_ready"`
	SecureEnclaveNote      string      `json:"secure_enclave_boundary_note"`
	Checks                 []AuditItem `json:"checks"`
}

const secureEnclaveBoundaryNote = "Strict security boundary: Apple Secure Enclave biometrics (Face ID, Keychain, banking/payment sheets, and iPhone Mirroring unlock) are never bypassed or automated. Use only Apple/1Password-sanctioned Apple Watch Auto Unlock, 1Password Watch/CLI biometric sessions, and update-safe /etc/pam.d/sudo_local."

func newWatchCheckCmd(app *cli.App, hooks Hooks) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "watch-check",
		Short: "Strictly read-only audit of Apple Watch Auto Unlock (sharingd Watch list/last-seen evidence), 1Password Watch/CLI, /etc/pam.d/sudo_local, and iPhone Mirroring Secure Enclave boundaries",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			report := WatchCheckReport{
				Platform:             hooks.goos(),
				ReadOnly:             true,
				AppleWatchAutoUnlock: "check_system_settings",
				SecureEnclaveNote:    secureEnclaveBoundaryNote,
			}

			if hooks.goos() != "darwin" {
				report.AppleWatchAutoUnlock = "unavailable"
				report.Checks = append(report.Checks, AuditItem{
					Name:    "platform",
					Status:  "info",
					Summary: fmt.Sprintf("Running on %s; Apple Watch / PAM sudo_local / iPhone Mirroring checks target macOS (darwin).", hooks.goos()),
				})
				return writeWatchCheck(cmd, app, report)
			}

			// 1. macOS version (for iPhone Mirroring >= 15.0 & sudo_local support >= 14.0).
			var majorVer int
			if res, err := app.Runner.Run(ctx, "sw_vers", "-productVersion"); err == nil {
				report.MacOSVersion = strings.TrimSpace(res.Stdout)
				parts := strings.Split(report.MacOSVersion, ".")
				if len(parts) > 0 {
					majorVer, _ = strconv.Atoi(parts[0])
				}
			}

			// 2. Apple Watch Auto Unlock (strictly read-only defaults/Bluetooth/sharingd probe).
			btState := "unknown"
			if res, err := app.Runner.Run(ctx, "defaults", "read", "/Library/Preferences/com.apple.Bluetooth", "ControllerPowerState"); err == nil {
				switch strings.TrimSpace(res.Stdout) {
				case "1":
					btState = "on"
				case "0":
					btState = "off"
				}
			}
			autoUnlockEnabled := ""
			if res, err := app.Runner.Run(ctx, "defaults", "read", "com.apple.sharingd", "AutoUnlockEnabled"); err == nil {
				autoUnlockEnabled = strings.TrimSpace(res.Stdout)
			}
			// sharingd keeps the paired Watch list and last-seen date. These keys are readable
			// on macOS releases where the master AutoUnlockEnabled toggle is not exposed.
			watchInList := false
			if res, err := app.Runner.Run(ctx, "defaults", "read", "com.apple.sharingd", "AutoUnlockWatchCurrentlyInList"); err == nil {
				watchInList = strings.TrimSpace(res.Stdout) == "1"
			}
			lastSeenWatchDate := ""
			if res, err := app.Runner.Run(ctx, "defaults", "read", "com.apple.sharingd", "AutoUnlockLastSeenWatchDate"); err == nil {
				lastSeenWatchDate = strings.TrimSpace(res.Stdout)
			}
			report.AppleWatchPairedInList = watchInList
			report.AppleWatchLastSeenDate = lastSeenWatchDate

			switch {
			case autoUnlockEnabled == "1":
				report.AppleWatchAutoUnlock = "enabled"
				report.Checks = append(report.Checks, AuditItem{
					Name:    "apple_watch_auto_unlock",
					Status:  "ok",
					Summary: fmt.Sprintf("Apple Watch Auto Unlock preference detected as enabled (Bluetooth=%s, watch_in_list=%t, last_seen=%s).", btState, watchInList, lastSeenWatchDate),
				})
			case watchInList || lastSeenWatchDate != "":
				// Pairing evidence is present, but the master toggle cannot be read via defaults
				// on this macOS version: the user must visually confirm the switch and complete
				// one real Watch unlock before the chain counts as accepted.
				report.AppleWatchAutoUnlock = "pairing_present_needs_toggle_confirm"
				report.Checks = append(report.Checks, AuditItem{
					Name:        "apple_watch_auto_unlock",
					Status:      "warn",
					Summary:     fmt.Sprintf("Apple Watch is in the sharingd Auto Unlock list (AutoUnlockWatchCurrentlyInList=%t, AutoUnlockLastSeenWatchDate=%q, Bluetooth=%s). The master toggle is not readable via defaults on this macOS version; confirm it ON in System Settings and do one real Watch unlock.", watchInList, lastSeenWatchDate, btState),
					Remediation: "System Settings -> Touch ID & Password -> Apple Watch: turn ON 'Use Apple Watch to unlock your Mac'; lock the Mac and unlock once with the Watch. Then install the wear guard: `spacepro mac keepawake install --dry-run --json` followed by `spacepro mac keepawake install --confirm`.",
				})
			case btState == "off":
				// Distinct top-level enum so agents routing only on
				// apple_watch_auto_unlock get the precise Bluetooth remediation
				// instead of the generic check_system_settings table row.
				report.AppleWatchAutoUnlock = "bluetooth_off"
				report.Checks = append(report.Checks, AuditItem{
					Name:        "apple_watch_auto_unlock",
					Status:      "warn",
					Summary:     "Bluetooth ControllerPowerState is 0 (off); Apple Watch Auto Unlock requires Bluetooth + Wi-Fi enabled.",
					Remediation: "Enable Bluetooth and verify System Settings -> Touch ID & Password -> 'Use Apple Watch to unlock your applications and your Mac' is ON.",
				})
			default:
				report.Checks = append(report.Checks, AuditItem{
					Name:        "apple_watch_auto_unlock",
					Status:      "info",
					Summary:     fmt.Sprintf("Apple Watch Auto Unlock state is System Settings protected (Bluetooth=%s, strictly read-only audit).", btState),
					Remediation: "Verify System Settings -> Touch ID & Password -> 'Use Apple Watch to unlock your applications and your Mac' is ON.",
				})
			}

			// 3. 1Password Watch / CLI (`op`) & SSH Agent integration (read-only, zero vault access).
			home := hooks.homeDir()
			report.OnePasswordApp = hooks.pathExists("/Applications/1Password.app")
			if _, err := app.Runner.LookPath("op"); err == nil {
				if res, rerr := app.Runner.Run(ctx, "op", "--version"); rerr == nil {
					report.OnePasswordCLI = strings.TrimSpace(res.Stdout)
				}
			}
			opSock := filepath.Join(home, "Library", "Group Containers", "2BUA8C4S2C.com.1password", "t", "agent.sock")
			report.OnePasswordSSHAgent = hooks.pathExists(opSock)

			switch {
			case report.OnePasswordApp && report.OnePasswordCLI != "":
				report.Checks = append(report.Checks, AuditItem{
					Name:    "onepassword_watch_cli",
					Status:  "ok",
					Summary: fmt.Sprintf("1Password.app installed, op CLI %s available, SSH Agent socket=%v (use Watch unlock + 10m/12h biometric CLI session).", report.OnePasswordCLI, report.OnePasswordSSHAgent),
				})
			case report.OnePasswordApp:
				report.Checks = append(report.Checks, AuditItem{
					Name:        "onepassword_watch_cli",
					Status:      "warn",
					Summary:     "1Password.app installed, but `op` CLI not found in PATH.",
					Remediation: "Install 1Password CLI (`brew install 1password-cli`) and enable 'Unlock using Apple Watch' + 'Integrate with 1Password CLI' in 1Password Settings.",
				})
			default:
				report.Checks = append(report.Checks, AuditItem{
					Name:        "onepassword_watch_cli",
					Status:      "info",
					Summary:     "1Password.app not found under /Applications; skipped Watch/CLI check.",
					Remediation: "Install 1Password for Mac and enable Apple Watch unlock + CLI biometric integration if you use 1Password while wearing Space Pro.",
				})
			}

			// 4. Update-safe `/etc/pam.d/sudo_local` audit (strictly read-only).
			pamBytes, pamErr := hooks.readFile("/etc/pam.d/sudo_local")
			if pamErr == nil {
				modules := parseSudoLocalModules(string(pamBytes))
				report.SudoLocalModules = modules
				if len(modules) > 0 {
					report.SudoLocalConfigured = true
					report.Checks = append(report.Checks, AuditItem{
						Name:    "pam_sudo_local",
						Status:  "ok",
						Summary: fmt.Sprintf("Update-safe /etc/pam.d/sudo_local active with: %s.", strings.Join(modules, ", ")),
					})
				} else {
					report.Checks = append(report.Checks, AuditItem{
						Name:        "pam_sudo_local",
						Status:      "warn",
						Summary:     "/etc/pam.d/sudo_local exists but no pam_tid.so or pam_watchid.so auth line is uncommented.",
						Remediation: "Uncomment `auth sufficient pam_tid.so` in /etc/pam.d/sudo_local (copied from /etc/pam.d/sudo_local.template) for Touch ID / Watch sudo approval.",
					})
				}
			} else {
				hasTemplate := hooks.pathExists("/etc/pam.d/sudo_local.template")
				remediation := "Create update-safe /etc/pam.d/sudo_local from /etc/pam.d/sudo_local.template and uncomment `auth sufficient pam_tid.so` (never edit /etc/pam.d/sudo directly)."
				if !hasTemplate {
					remediation = "Add `auth sufficient pam_tid.so` to /etc/pam.d/sudo_local (macOS Sonoma+ update-safe PAM include)."
				}
				report.Checks = append(report.Checks, AuditItem{
					Name:        "pam_sudo_local",
					Status:      "warn",
					Summary:     "/etc/pam.d/sudo_local not present (sudo requires password typing while wearing Space Pro).",
					Remediation: remediation,
				})
			}

			// 5. iPhone Mirroring & Secure Enclave boundaries.
			hasMirrorApp := hooks.pathExists("/System/Applications/iPhone Mirroring.app")
			report.IPhoneMirroringReady = hasMirrorApp && (majorVer == 0 || majorVer >= 15)
			if report.IPhoneMirroringReady {
				report.Checks = append(report.Checks, AuditItem{
					Name:    "iphone_mirroring_and_secure_enclave",
					Status:  "ok",
					Summary: fmt.Sprintf("iPhone Mirroring.app available (macOS %s). Secure Enclave Face ID / payment / keychain prompts remain strictly hardware-gated (never bypassed).", report.MacOSVersion),
				})
			} else {
				report.Checks = append(report.Checks, AuditItem{
					Name:        "iphone_mirroring_and_secure_enclave",
					Status:      "info",
					Summary:     fmt.Sprintf("iPhone Mirroring not ready (macOS %q, app=%v). Secure Enclave boundaries remain strictly enforced.", report.MacOSVersion, hasMirrorApp),
					Remediation: "macOS 15+ (Sequoia or newer) with iPhone Mirroring.app enables viewing iPhone inside your Mac virtual display while preserving Secure Enclave boundaries.",
				})
			}

			return writeWatchCheck(cmd, app, report)
		},
	}

	cli.AnnotateReadOnly(cmd)
	return cmd
}

func parseSudoLocalModules(content string) []string {
	var modules []string
	seen := map[string]bool{}
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[0] != "auth" {
			continue
		}
		mod := fields[2]
		if strings.Contains(mod, "pam_tid") || strings.Contains(mod, "pam_watchid") {
			if !seen[mod] {
				seen[mod] = true
				modules = append(modules, mod)
			}
		}
	}
	return modules
}

func writeWatchCheck(cmd *cobra.Command, app *cli.App, report WatchCheckReport) error {
	return app.WriteResult(cmd, nil, report, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "macOS Watch / 1Password / PAM Audit (Strictly Read-Only)", color)
		if report.MacOSVersion != "" {
			cli.PrintKV(w, "macOS Version", report.MacOSVersion)
		}
		cli.PrintKV(w, "Mode", "read-only (zero system mutations)")
		cli.PrintKV(w, "Apple Watch Auto Unlock", report.AppleWatchAutoUnlock)
		if report.AppleWatchPairedInList || report.AppleWatchLastSeenDate != "" {
			cli.PrintKV(w, "Watch In Unlock List", fmt.Sprintf("%t (last seen %s)", report.AppleWatchPairedInList, report.AppleWatchLastSeenDate))
		}
		fmt.Fprintln(w)
		rows := make([][]string, 0, len(report.Checks))
		for _, c := range report.Checks {
			rows = append(rows, []string{cli.Badge(c.Status, color), c.Name, c.Summary})
		}
		cli.PrintTable(w, []string{"STATUS", "CHECK", "SUMMARY"}, rows)
		for _, c := range report.Checks {
			if c.Remediation != "" && c.Status != "ok" {
				cli.PrintHint(w, c.Name+": "+c.Remediation, color)
			}
		}
		fmt.Fprintln(w)
		cli.PrintHint(w, report.SecureEnclaveNote, color)
	})
}

// KeepAwakeEvent is emitted per poll tick in `spacepro mac keepawake`.
type KeepAwakeEvent struct {
	Timestamp         string `json:"timestamp"`
	Tick              int    `json:"tick"`
	FollowWear        bool   `json:"follow_wear"`
	State             string `json:"state"` // worn | doffed | offline | static
	ProximityPositive bool   `json:"proximity_positive"`
	HoldingLock       bool   `json:"holding_lock"`
	Action            string `json:"action"` // hold | release | noop
	HoldSeconds       int    `json:"hold_seconds"`
	DryRun            bool   `json:"dry_run"`
	RawProximity      string `json:"raw_proximity,omitempty"`
	Serial            string `json:"serial,omitempty"`    // ADB serial actually used this tick (redacted in JSON by default)
	Transport         string `json:"transport,omitempty"` // usb | wifi | loopback
	Rerouted          bool   `json:"rerouted,omitempty"`  // poller failed over to a surviving transport this tick
}

func newKeepAwakeCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		followWear bool
		interval   time.Duration
		hold       time.Duration
		once       bool
		maxTicks   int
	)

	cmd := &cobra.Command{
		Use:   "keepawake",
		Short: "Hold macOS caffeinate -diu synced with Space Pro wear state (mProximityPositive), releasing immediately when doffed",
		RunE: func(cmd *cobra.Command, args []string) error {
			if interval < time.Second && maxTicks == 0 && !once {
				return cli.ValidationError("INVALID_INTERVAL", "Poll --interval must be >= 1s.")
			}
			holdSec := int(hold.Seconds())
			if holdSec < 5 {
				return cli.ValidationError("INVALID_HOLD", "Caffeinate --hold must be >= 5s (default 45s).")
			}
			if hooks.goos() != "darwin" && !app.Options.DryRun {
				return cli.OfflineError("MACOS_ONLY", "`spacepro mac keepawake` uses macOS `caffeinate` and is supported on darwin only.").
					WithRemediation("Use --dry-run on non-macOS hosts to preview wear-state transitions.")
			}
			if !app.Options.DryRun {
				if _, err := app.Runner.LookPath("caffeinate"); err != nil {
					return cli.OfflineError("CAFFEINATE_NOT_FOUND", "`caffeinate` binary was not found in PATH.").
						WithRemediation("Run on macOS where /usr/bin/caffeinate is available.")
				}
			}

			ctx := cmd.Context()
			ctrl := hooks.newAssertionCtrl()
			// Always guarantee immediate lock release on exit/cancel/signal.
			defer func() {
				_ = ctrl.Release()
			}()

			// The poller starts from the pinned serial (the installed agent passes
			// --device and ADB_SERIAL) and re-resolves/fails over when that transport
			// disappears (e.g. USB unplug) instead of staying offline forever.
			poller := newWearPoller(app.Runner, app.DeviceSerial())
			if once {
				maxTicks = 1
			}

			var events []KeepAwakeEvent
			tick := 0
			for {
				tick++
				ev := KeepAwakeEvent{
					Timestamp:   hooks.now().UTC().Format(time.RFC3339),
					Tick:        tick,
					FollowWear:  followWear,
					HoldSeconds: holdSec,
					DryRun:      app.Options.DryRun,
				}

				if !followWear {
					ev.State = "static"
					ev.Action = "hold"
					if !app.Options.DryRun {
						if err := ctrl.Hold(ctx, holdSec); err != nil {
							return cli.RuntimeError("CAFFEINATE_FAILED", fmt.Sprintf("Failed to launch caffeinate: %v", err), err)
						}
						ev.HoldingLock = ctrl.Active()
					}
				} else {
					probe := poller.Probe(ctx)
					ev.RawProximity = probe.Raw
					ev.Serial = probe.Serial
					ev.Transport = probe.Transport
					ev.Rerouted = probe.Rerouted
					switch {
					case probe.Err != nil:
						ev.State = "offline"
						if ctrl.Active() {
							_ = ctrl.Release()
							ev.Action = "release"
						} else {
							ev.Action = "noop"
						}
						ev.HoldingLock = false
					case probe.Worn:
						ev.State = "worn"
						ev.ProximityPositive = true
						ev.Action = "hold"
						if !app.Options.DryRun {
							if herr := ctrl.Hold(ctx, holdSec); herr != nil {
								return cli.RuntimeError("CAFFEINATE_FAILED", fmt.Sprintf("Failed to renew caffeinate: %v", herr), herr)
							}
							ev.HoldingLock = ctrl.Active()
						}
					default:
						ev.State = "doffed"
						ev.ProximityPositive = false
						if ctrl.Active() {
							_ = ctrl.Release()
							ev.Action = "release"
						} else {
							ev.Action = "noop"
						}
						ev.HoldingLock = false
					}
				}

				events = append(events, ev)

				switch app.Format() {
				case "ndjson":
					if err := app.WriteNDJSON(ev); err != nil {
						return err
					}
				case "human":
					serialLabel := app.Redact(ev.Serial)
					if serialLabel == "" {
						serialLabel = "-"
					}
					reroute := ""
					if ev.Rerouted {
						reroute = " rerouted"
					}
					fmt.Fprintf(app.Out, "[%s] tick=%d state=%s proximity=%v action=%s holding=%v serial=%s transport=%s%s (caffeinate -diu -t %d)\n",
						ev.Timestamp, ev.Tick, ev.State, ev.ProximityPositive, ev.Action, ev.HoldingLock,
						serialLabel, ev.Transport, reroute, ev.HoldSeconds)
				}

				if maxTicks > 0 && tick >= maxTicks {
					break
				}
				if err := hooks.sleep(ctx, interval); err != nil {
					break
				}
			}

			// Immediately release before writing final JSON summary.
			_ = ctrl.Release()

			if app.Format() == "json" {
				return app.WriteResult(cmd, nil, map[string]any{
					"follow_wear":   followWear,
					"interval_sec":  int(interval.Seconds()),
					"hold_seconds":  holdSec,
					"released_exit": !ctrl.Active(),
					"events":        events,
				}, nil)
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&followWear, "follow-wear", true, "Poll headset mProximityPositive and hold caffeinate ONLY while worn (immediately release when doffed)")
	cmd.Flags().DurationVar(&interval, "interval", 20*time.Second, "Wear-state polling interval (default 20s)")
	cmd.Flags().DurationVar(&hold, "hold", 45*time.Second, "Per-refresh caffeinate -diu -t duration (default 45s)")
	cmd.Flags().BoolVar(&once, "once", false, "Run a single wear-state check tick and exit cleanly")
	cmd.Flags().IntVar(&maxTicks, "max-ticks", 0, "Stop cleanly after N poll ticks (0 = run until interrupted)")
	cli.AnnotateMutating(cmd, false)
	cli.AnnotateNoMCP(cmd)
	attachKeepAwakeServiceSubcommands(cmd, app, hooks)
	return cmd
}
