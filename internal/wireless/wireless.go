package wireless

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const (
	remoteSSHDir     = "/data/local/tmp/.spacepro-ssh"
	remoteSSHDBin    = "/data/local/tmp/spacepro-sshd"
	remoteTailcatBin = "/data/local/tmp/tailcat"
)

// embeddedSSHDBinary may be populated by an optional embed_sshd build tag.
var embeddedSSHDBinary []byte

// RegisterWirelessCommands attaches the `spacepro wireless` command tree.
func RegisterWirelessCommands(root *cobra.Command, app *cli.App) {
	RegisterWirelessCommandsWithHooks(root, app, defaultHooks)
}

// RegisterWirelessCommandsWithHooks registers wireless commands with injectable test hooks.
func RegisterWirelessCommandsWithHooks(root *cobra.Command, app *cli.App, hooks Hooks) {
	wirelessCmd := cli.NewGroupCommand(
		"wireless",
		"Untethered Wi-Fi ADB, Wireless Debugging TLS, rootless SSH, tailcat LaunchAgent bridge, and reverse tunnels",
		"Manage 4-layer locked-retail wireless control on PICO Space Pro (PICO OS 6 / Android 16): hidden Settings probes, 3-second USB bootstrap, persistent LaunchAgent tailcat bridge (`bridge-install`/`up`/`doctor`), TLS ADB, spacepro-sshd (:2222 with tcpip-forward), and reverse tunnels.",
	)

	wirelessCmd.AddCommand(
		newProbeSettingsCmd(app),
		newBootstrapCmd(app),
		newFlClashCmd(app),
		newBridgeInstallCmd(app, hooks),
		newUpCmd(app, hooks),
		newDoctorCmd(app, hooks),
		newTLSEnableCmd(app),
		newStatusCmd(app),
		newLANCheckCmd(app),
		newWatchCmd(app),
		newSSHCmd(app),
		newTailcatShellCmd(app),
		newReverseTunnelCmd(app),
	)

	root.AddCommand(wirelessCmd)
}

func validateFlClashProfile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return cli.ValidationError("FLCLASH_PROFILE_UNREADABLE", fmt.Sprintf("Cannot read FlClash profile %q: %v", path, err))
	}
	content := string(data)
	for _, forbidden := range []string{"/Users/", "/home/", `C:\Users\`} {
		if strings.Contains(content, forbidden) {
			return cli.ValidationError(
				"FLCLASH_DESKTOP_PATH_FORBIDDEN",
				fmt.Sprintf("Refusing to push %q: contains desktop filesystem path %q (must be self-contained for Android).", path, forbidden),
			).WithRemediation("Sanitize desktop paths out of the YAML profile before syncing to PICO Space Pro.")
		}
	}
	// Guard against accidentally syncing PEM private keys or unredacted desktop tokens inside YAML.
	pemMarker := "-----" + "BEGIN "
	if strings.Contains(content, pemMarker) && strings.Contains(content, "PRIVATE KEY-----") {
		return cli.ValidationError(
			"FLCLASH_SECRET_FORBIDDEN",
			fmt.Sprintf("Refusing to push %q: contains embedded private key material.", path),
		).WithRemediation("Remove embedded private keys from the FlClash profile before syncing.")
	}
	return nil
}

func findLocalBinary(explicitPath, defaultRel string) (string, bool) {
	if explicitPath != "" {
		if st, err := os.Stat(explicitPath); err == nil && !st.IsDir() {
			return explicitPath, true
		}
		return explicitPath, false
	}
	candidates := []string{defaultRel}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, filepath.Base(defaultRel)),
			filepath.Join(dir, "..", defaultRel),
		)
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c, true
		}
	}
	return defaultRel, false
}

func ensureSSHDBinary(ctx context.Context, runner cli.CommandRunner, explicitPath string) (path string, cleanup func(), source string, err error) {
	cleanup = func() {}
	if p, ok := findLocalBinary(explicitPath, filepath.Join("bin", "spacepro-sshd-arm64")); ok {
		return p, cleanup, "local_file", nil
	}
	if len(embeddedSSHDBinary) > 0 {
		tmp, err := os.CreateTemp("", "spacepro-sshd-arm64-*")
		if err != nil {
			return "", cleanup, "", cli.RuntimeError("SSHD_TEMP_FAILED", "Failed to unpack embedded spacepro-sshd", err)
		}
		if _, err := tmp.Write(embeddedSSHDBinary); err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
			return "", cleanup, "", cli.RuntimeError("SSHD_TEMP_FAILED", "Failed to write embedded spacepro-sshd", err)
		}
		_ = tmp.Close()
		return tmp.Name(), func() { _ = os.Remove(tmp.Name()) }, "embedded", nil
	}
	if explicitPath != "" {
		return "", cleanup, "", cli.ValidationError("SSHD_BIN_NOT_FOUND", fmt.Sprintf("Specified --sshd-bin not found: %s", explicitPath))
	}
	// Fallback: cross-compile ./cmd/spacepro-sshd at runtime if Go toolchain & repo source are present.
	if _, statErr := os.Stat(filepath.Join("cmd", "spacepro-sshd", "main.go")); statErr == nil {
		if _, lookErr := runner.LookPath("go"); lookErr == nil {
			outPath := filepath.Join("bin", "spacepro-sshd-arm64")
			_ = os.MkdirAll("bin", 0o755)
			res, buildErr := runner.RunWithEnv(
				ctx,
				[]string{"GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0"},
				"go", "build", "-trimpath", "-ldflags=-s -w", "-o", outPath, "./cmd/spacepro-sshd",
			)
			if buildErr != nil {
				return "", cleanup, "", cli.RuntimeError("SSHD_BUILD_FAILED", fmt.Sprintf("Failed to cross-compile spacepro-sshd: %s", strings.TrimSpace(res.Stderr)), buildErr)
			}
			return outPath, cleanup, "runtime_build", nil
		}
	}
	return "", cleanup, "", cli.OfflineError("SSHD_BIN_MISSING", "spacepro-sshd-arm64 binary not found and could not be built locally.").
		WithRemediation("Build it with `make build-sshd` or pass `--sshd-bin /path/to/spacepro-sshd-arm64`.")
}

func collectAuthorizedKeys(explicitPath string) (tmpFile string, keyCount int, cleanup func(), err error) {
	cleanup = func() {}
	if explicitPath != "" {
		data, rerr := os.ReadFile(explicitPath)
		if rerr != nil {
			return "", 0, cleanup, cli.ValidationError("AUTH_KEYS_UNREADABLE", fmt.Sprintf("Cannot read authorized_keys file %q: %v", explicitPath, rerr))
		}
		count := 0
		for _, line := range strings.Split(string(data), "\n") {
			t := strings.TrimSpace(line)
			if t != "" && !strings.HasPrefix(t, "#") {
				count++
			}
		}
		if count == 0 {
			return "", 0, cleanup, cli.ValidationError("AUTH_KEYS_EMPTY", fmt.Sprintf("No public keys found in %q.", explicitPath))
		}
		return explicitPath, count, cleanup, nil
	}

	home, herr := os.UserHomeDir()
	if herr != nil {
		return "", 0, cleanup, cli.RuntimeError("HOME_DIR_ERROR", "Cannot determine user home directory for ~/.ssh/*.pub", herr)
	}
	matches, _ := filepath.Glob(filepath.Join(home, ".ssh", "*.pub"))
	if len(matches) == 0 {
		return "", 0, cleanup, cli.ValidationError("NO_SSH_PUBKEYS", "No *.pub keys found under ~/.ssh; generate one with `ssh-keygen -t ed25519` or pass `--authorized-keys`.")
	}

	tmp, err := os.CreateTemp("", "spacepro-authkeys-*")
	if err != nil {
		return "", 0, cleanup, cli.RuntimeError("TMP_AUTHKEYS_FAILED", "Failed to create temporary authorized_keys file", err)
	}
	var buf strings.Builder
	for _, m := range matches {
		b, rerr := os.ReadFile(m)
		if rerr != nil {
			continue
		}
		text := strings.TrimSpace(string(b))
		if text != "" {
			buf.WriteString(text)
			buf.WriteByte('\n')
			keyCount++
		}
	}
	if keyCount == 0 {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return "", 0, cleanup, cli.ValidationError("NO_SSH_PUBKEYS", "No non-empty *.pub keys found under ~/.ssh.")
	}
	if _, err := tmp.WriteString(buf.String()); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return "", 0, cleanup, cli.RuntimeError("TMP_AUTHKEYS_FAILED", "Failed to write temporary authorized_keys file", err)
	}
	_ = tmp.Close()
	return tmp.Name(), keyCount, func() { _ = os.Remove(tmp.Name()) }, nil
}
