// Package apple provides official-API-only, non-jailbreak Apple Ecosystem and
// Apple Watch companion workflows for PICO Space Pro (PICO OS 6 / Android 16).
//
// Security & platform boundary:
//   - Never bypasses Apple Secure Enclave biometrics (Face ID, Keychain, Apple Pay,
//     or iPhone Mirroring hardware gates) and never disables SIP or runs `sudo`.
//   - Anchors watchOS and iOS companion flows on a user-owned Mac HTTP/JSON bridge
//     to stay inside Apple TN3135 (watchOS blocks raw UDP/TCP NWConnection and
//     CBPeripheralManager) and Apple Watch Shortcuts' 3-5s wrist-drop budget.
//   - Protects macOS Universal Clipboard transfers against NSPasteboard concealed /
//     transient / auto-generated markers and common credential / OTP patterns.
package apple

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const appleSecurityBoundaryNote = "Strict security boundary: Apple Secure Enclave biometrics (Face ID, Keychain, payment sheets, and iPhone Mirroring DRM/capture layers) are never bypassed. watchOS communicates via URLSession HTTP/JSON within Apple TN3135; sudo PAM changes are audit/plan-only and never auto-executed."

// Hooks allows deterministic, 100% offline testing on macOS and non-macOS hosts.
type Hooks struct {
	GOOS              string
	HomeDir           func() string
	ReadFile          func(path string) ([]byte, error)
	WriteFile         func(path string, data []byte, perm os.FileMode) error
	MkdirAll          func(path string, perm os.FileMode) error
	PathExists        func(path string) bool
	Now               func() time.Time
	TempDir           func() string
	Listen            func(network, address string) (net.Listener, error)
	SendUDP           func(target string, payload []byte) error
	ReadMacClipboard  func(ctx context.Context) (string, error)
	WriteMacClipboard func(ctx context.Context, text string) error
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

func (h Hooks) pathExists(path string) bool {
	if h.PathExists != nil {
		return h.PathExists(path)
	}
	_, err := os.Stat(path)
	return err == nil
}

func (h Hooks) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

func (h Hooks) tempDir() string {
	if h.TempDir != nil {
		return h.TempDir()
	}
	return os.TempDir()
}

func (h Hooks) listen(network, address string) (net.Listener, error) {
	if h.Listen != nil {
		return h.Listen(network, address)
	}
	return net.Listen(network, address)
}

func (h Hooks) sendUDP(target string, payload []byte) error {
	if h.SendUDP != nil {
		return h.SendUDP(target, payload)
	}
	conn, err := net.DialTimeout("udp", target, 2*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_, err = conn.Write(payload)
	return err
}

func (h Hooks) readMacClipboard(ctx context.Context, runner cli.CommandRunner) (string, error) {
	if h.ReadMacClipboard != nil {
		return h.ReadMacClipboard(ctx)
	}
	res, err := runner.Run(ctx, "pbpaste")
	if err != nil {
		return "", err
	}
	return res.Stdout, nil
}

func (h Hooks) writeMacClipboard(ctx context.Context, runner cli.CommandRunner, text string) error {
	if h.WriteMacClipboard != nil {
		return h.WriteMacClipboard(ctx, text)
	}
	if ir, ok := runner.(cli.InteractiveRunner); ok {
		var stdout, stderr bytes.Buffer
		if err := ir.RunAttached(ctx, strings.NewReader(text), &stdout, &stderr, "pbcopy"); err != nil {
			msg := strings.TrimSpace(stderr.String())
			if msg != "" {
				return fmt.Errorf("pbcopy failed: %s: %w", msg, err)
			}
			return err
		}
		return nil
	}
	cmd := exec.CommandContext(ctx, "pbcopy")
	cmd.Stdin = strings.NewReader(text)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("pbcopy failed: %s: %w", strings.TrimSpace(stderr.String()), err)
	}
	return nil
}

// AuditItem describes one structured readiness or audit check.
type AuditItem struct {
	Name        string `json:"name"`
	Status      string `json:"status"` // ok | warn | info | fail | skipped
	Summary     string `json:"summary"`
	Remediation string `json:"remediation,omitempty"`
}

// RegisterAppleCommands registers `spacepro apple` and its subcommands on root.
func RegisterAppleCommands(root *cobra.Command, app *cli.App) {
	RegisterAppleCommandsWithHooks(root, app, defaultHooks)
}

// RegisterAppleCommandsWithHooks registers `spacepro apple` with injectable test hooks.
func RegisterAppleCommandsWithHooks(root *cobra.Command, app *cli.App, hooks Hooks) {
	appleCmd := cli.NewGroupCommand(
		"apple",
		"Apple Ecosystem & Apple Watch companion bridge: readiness doctor, authenticated Watch HTTP/OSC bridge, secret-guarded clipboard sync, Shortcuts templates, and sudo_local PAM audit",
		"Non-jailbreak, official-API-only companion workflows bridging macOS, Apple Watch, iPhone, AirPods, and 1Password with PICO Space Pro.",
	)

	appleCmd.AddCommand(
		newStatusCmd(app, hooks),
		newWatchBridgeCmd(app, hooks),
		newClipboardSyncCmd(app, hooks),
		newShortcutsExportCmd(app, hooks),
		newWatchPAMCmd(app, hooks),
	)

	root.AddCommand(appleCmd)
}
