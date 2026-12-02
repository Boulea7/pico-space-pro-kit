package wireless

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newWirelessTestApp(runner *cli.FakeRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.2.0",
	}
	return app, &stdout, &stderr
}

func TestProbeSettingsAllFourTargetsAndLaunchConfirmGuard(t *testing.T) {
	serial := "PB" + "3110" + "WIRE0001"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("APPLICATION_DEVELOPMENT_SETTINGS", cli.CmdResult{
		Stdout: "priority=0 preferredOrder=0\ncom.android.settings/.DevelopmentSettingsDashboardActivity\n",
	}, nil)
	runner.StubContains("WIRELESS_DEBUGGING_SETTINGS", cli.CmdResult{
		Stdout: "No activity found\n",
	}, nil)
	runner.StubContains("DevelopmentSettingsDashboardActivity", cli.CmdResult{
		Stdout: "com.android.settings/.DevelopmentSettingsDashboardActivity\n",
	}, nil)
	runner.StubContains("com.android.settings/.SubSettings", cli.CmdResult{
		Stdout: "com.android.settings/.SubSettings\n",
	}, nil)

	app, stdout, _ := newWirelessTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterWirelessCommands(root, app)
	root.SetArgs([]string{"wireless", "probe-settings", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}

	var env struct {
		OK   bool                `json:"ok"`
		Data ProbeSettingsResult `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !env.OK || len(env.Data.Probes) != 4 {
		t.Fatalf("expected 4 probes, got: %+v", env)
	}
	if env.Data.RecommendedTarget != "subsettings_wireless_fragment" {
		t.Fatalf("expected subsettings_wireless_fragment recommendation, got %q", env.Data.RecommendedTarget)
	}

	// Launching in non-TTY without --confirm must fail with ExitAuthOrConfirm (4).
	app2, stdout2, _ := newWirelessTestApp(runner)
	root2 := cli.NewRootCommand(app2)
	RegisterWirelessCommands(root2, app2)
	root2.SetArgs([]string{"wireless", "probe-settings", "--launch", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected exit 4 on --launch without --confirm, got %d: %s", code, stdout2.String())
	}
}

func TestBootstrapDryRun24GHzWarningAndFlClashGuard(t *testing.T) {
	serial := "PB" + "3110" + "WIRE0002"
	lanIP := "192." + "168.88.15"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("ip -4 -o addr show wlan0", cli.CmdResult{Stdout: lanIP}, nil)
	runner.StubContains("cmd wifi status", cli.CmdResult{
		Stdout: "Wifi is connected to \"Home24\"\nFrequency: 2437MHz Link speed: 258Mbps",
	}, nil)

	// 1. Dry-run detects 2.4GHz band and redacts LAN IP in JSON output.
	app, stdout, _ := newWirelessTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterWirelessCommands(root, app)
	root.SetArgs([]string{"wireless", "bootstrap", "--dry-run", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}
	if strings.Contains(stdout.String(), lanIP) || strings.Contains(stdout.String(), serial) {
		t.Fatalf("expected serial and LAN IP redacted in JSON output: %s", stdout.String())
	}

	var env struct {
		OK   bool            `json:"ok"`
		Data BootstrapResult `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !env.Data.DryRun || env.Data.WiFiBand != "2.4GHz" || len(env.Data.Warnings) == 0 {
		t.Fatalf("expected dry-run + 2.4GHz warning, got %+v", env.Data)
	}

	// 2. Rejects FlClash YAML containing desktop filesystem paths -> ExitValidation (2).
	badYAML := filepath.Join(t.TempDir(), "bad-flclash.yaml")
	if err := os.WriteFile(badYAML, []byte("external-ui: /Users/alice/clash-ui\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	app2, stdout2, _ := newWirelessTestApp(runner)
	root2 := cli.NewRootCommand(app2)
	RegisterWirelessCommands(root2, app2)
	root2.SetArgs([]string{"wireless", "bootstrap", "--flclash-profile", badYAML, "--dry-run", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation (2) for desktop path in FlClash profile, got %d: %s", code, stdout2.String())
	}

	// 3. Full mocked execution (adb tcpip + spacepro-sshd + tailcat + pico-cli + sanitized FlClash YAML).
	tmp := t.TempDir()
	sshdStub := filepath.Join(tmp, "spacepro-sshd-arm64")
	tailcatStub := filepath.Join(tmp, "tailcat-linux-arm64")
	authStub := filepath.Join(tmp, "authorized_keys")
	goodYAML := filepath.Join(tmp, "sanitized.yaml")
	peerOut := filepath.Join(tmp, "spacepro.addr")
	_ = os.WriteFile(sshdStub, []byte("ELF-stub"), 0o755)
	_ = os.WriteFile(tailcatStub, []byte("ELF-stub"), 0o755)
	_ = os.WriteFile(authStub, []byte("ecdsa-test-key mock@host\n"), 0o600)
	_ = os.WriteFile(goodYAML, []byte("mixed-port: 7890\nmode: rule\n"), 0o600)

	fullRunner := cli.NewFakeRunner()
	fullRunner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	fullRunner.StubContains("ip -4 -o addr show wlan0", cli.CmdResult{Stdout: lanIP}, nil)
	fullRunner.StubContains("cmd wifi status", cli.CmdResult{
		Stdout: "Wifi is connected to \"Lab5G\"\nFrequency: 5745MHz Link speed: 1200Mbps",
	}, nil)
	fullRunner.StubContains("tcpip 5555", cli.CmdResult{Stdout: "restarting in TCP mode port: 5555"}, nil)
	fullRunner.StubContains("connect "+lanIP+":5555", cli.CmdResult{Stdout: "connected to " + lanIP + ":5555"}, nil)
	fullRunner.StubContains("tailcat.addr", cli.CmdResult{Stdout: "tailcat://mock-peer-id"}, nil)
	fullRunner.StubContains("pico-cli device connect", cli.CmdResult{Stdout: "ok"}, nil)
	fullRunner.StubContains("adb", cli.CmdResult{Stdout: "ok"}, nil)

	app3, stdout3, _ := newWirelessTestApp(fullRunner)
	root3 := cli.NewRootCommand(app3)
	RegisterWirelessCommands(root3, app3)
	root3.SetArgs([]string{
		"wireless", "bootstrap",
		"--sshd-bin", sshdStub,
		"--tailcat-bin", tailcatStub,
		"--authorized-keys", authStub,
		"--flclash-profile", goodYAML,
		"--save-tailcat-peer", peerOut,
		"--json",
	})
	if code := cli.Execute(root3, app3); code != cli.ExitOK {
		t.Fatalf("expected full mocked bootstrap exit 0, got %d: %s", code, stdout3.String())
	}
	var env3 struct {
		OK   bool            `json:"ok"`
		Data BootstrapResult `json:"data"`
	}
	if err := json.Unmarshal(stdout3.Bytes(), &env3); err != nil {
		t.Fatal(err)
	}
	if !env3.OK || env3.Data.WiFiBand != "5GHz" || env3.Data.FlClashSyncedTo != "/sdcard/Download/FlClash-Sync/sanitized.yaml" {
		t.Fatalf("unexpected full bootstrap result: %+v", env3.Data)
	}
	savedPeer, err := os.ReadFile(peerOut)
	if err != nil || strings.TrimSpace(string(savedPeer)) != "tailcat://mock-peer-id" {
		t.Fatalf("expected saved tailcat peer address, got %q err=%v", string(savedPeer), err)
	}
}

func TestTLSEnableAndStatusAndReverseTunnel(t *testing.T) {
	serial := "PB" + "3110" + "WIRE0003"
	lanIP := "192." + "168.77.88"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("ip -4 -o addr show wlan0", cli.CmdResult{Stdout: lanIP}, nil)
	runner.StubContains("cmd wifi status", cli.CmdResult{
		Stdout: "Wifi is connected to \"Lab5G\"\nFrequency: 5180MHz Link speed: 1200Mbps",
	}, nil)
	runner.StubContains("settings put global adb_wifi_enabled 1", cli.CmdResult{}, nil)
	runner.StubContains("settings get global adb_wifi_enabled", cli.CmdResult{Stdout: "1"}, nil)
	runner.StubContains("getprop service.adb.tls.port", cli.CmdResult{Stdout: "38451"}, nil)
	runner.StubExact("adb mdns services", cli.CmdResult{
		Stdout: "List of discovered mdns services\nadb-mock\t_adb-tls-connect._tcp\t" + lanIP + ":38451\n",
	}, nil)
	runner.StubContains("reverse tcp:8080 tcp:8080", cli.CmdResult{}, nil)

	app, stdout, _ := newWirelessTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterWirelessCommands(root, app)
	root.SetArgs([]string{"wireless", "tls-enable", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}
	var env struct {
		OK   bool            `json:"ok"`
		Data TLSEnableResult `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if env.Data.TLSPort != "38451" || env.Data.ADBWifiEnabled != "1" || len(env.Data.MDNSServices) != 1 {
		t.Fatalf("unexpected tls-enable result: %+v", env.Data)
	}

	// Reverse tunnel adb mode
	app2, stdout2, _ := newWirelessTestApp(runner)
	root2 := cli.NewRootCommand(app2)
	RegisterWirelessCommands(root2, app2)
	root2.SetArgs([]string{"wireless", "reverse-tunnel", "--mode", "adb", "--remote-port", "8080", "--local-port", "8080", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout2.String())
	}
}
