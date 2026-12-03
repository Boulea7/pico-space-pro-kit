package wireless

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestBridgeInstallWritesLaunchAgentAnd1PasswordBypassSSHConfig(t *testing.T) {
	tmpHome := t.TempDir()
	_ = os.MkdirAll(filepath.Join(tmpHome, ".ssh"), 0o700)
	_ = os.WriteFile(filepath.Join(tmpHome, ".ssh", "config"), []byte("Include config.d/*\n"), 0o600)
	_ = os.WriteFile(filepath.Join(tmpHome, ".ssh", "id_ed25519"), []byte("stub-key"), 0o600)

	runner := cli.NewFakeRunner()
	runner.Binaries["tailcat"] = "/opt/homebrew/bin/tailcat"
	runner.StubContains("printpub", cli.CmdResult{Stdout: "tc_pub_mock_key_12345\n"}, nil)

	hooks := Hooks{
		GOOS:    "darwin",
		HomeDir: func() string { return tmpHome },
		UID:     func() int { return 501 },
	}

	app, stdout, _ := newWirelessTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterWirelessCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"wireless", "bridge-install", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("bridge-install exit=%d out=%s", code, stdout.String())
	}

	var env struct {
		OK   bool                `json:"ok"`
		Data BridgeInstallResult `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !env.OK || !env.Data.ClientKeyReady || !env.Data.SSHIncludePresent {
		t.Fatalf("unexpected bridge-install result: %+v", env.Data)
	}

	sshCfg, err := os.ReadFile(env.Data.SSHConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sshCfg), "IdentityAgent none") || !strings.Contains(string(sshCfg), "UseKeychain yes") {
		t.Fatalf("expected IdentityAgent none & UseKeychain yes in spacepro.conf, got:\n%s", string(sshCfg))
	}

	scriptBytes, err := os.ReadFile(env.Data.BridgeScriptPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(scriptBytes), "forward \\\n  --bind=127.0.0.1") {
		t.Fatalf("expected --bind=127.0.0.1 in bridge script, got:\n%s", string(scriptBytes))
	}
}

func TestWirelessUpAndDoctorDetectUsbFfsAndVerifyParity(t *testing.T) {
	tmpHome := t.TempDir()
	addrFile := filepath.Join(tmpHome, ".config", "spacepro", "tailcat.addr")
	plistFile := filepath.Join(tmpHome, "Library", "LaunchAgents", defaultWirelessLabel+".plist")
	sshConf := filepath.Join(tmpHome, ".ssh", "config.d", "spacepro.conf")
	_ = os.MkdirAll(filepath.Dir(addrFile), 0o700)
	_ = os.MkdirAll(filepath.Dir(plistFile), 0o755)
	_ = os.MkdirAll(filepath.Dir(sshConf), 0o700)
	_ = os.WriteFile(addrFile, []byte("tailcat://mock-headset-node\n"), 0o600)
	_ = os.WriteFile(plistFile, []byte("<plist/>"), 0o644)
	_ = os.WriteFile(sshConf, []byte("Host spacepro\n    IdentityAgent none\n    UseKeychain yes\n"), 0o600)

	castSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer castSrv.Close()

	runner := cli.NewFakeRunner()
	runner.Binaries["tailcat"] = "/opt/homebrew/bin/tailcat"
	runner.StubContains("printpub", cli.CmdResult{Stdout: "tc_pub_mock_key\n"}, nil)
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n127.0.0.1:15555 device model:B3110\n",
	}, nil)
	runner.StubContains("launchctl print", cli.CmdResult{Stdout: "state = running\npid = 999\n"}, nil)
	runner.StubContains("launchctl kickstart", cli.CmdResult{}, nil)
	runner.StubContains("adb connect 127.0.0.1:15555", cli.CmdResult{Stdout: "connected to 127.0.0.1:15555"}, nil)
	runner.StubContains("reverse tcp:", cli.CmdResult{}, nil)
	runner.StubContains("reverse --list", cli.CmdResult{Stdout: "host-24 tcp:3333 tcp:3333\nhost-24 tcp:9499 tcp:9499\n"}, nil)
	runner.StubContains("max_phantom_processes", cli.CmdResult{Stdout: "2147483647"}, nil)
	runner.StubContains("ssh -T", cli.CmdResult{Stdout: "SSH OK: B3110 6.6.89\n"}, nil)

	hooks := Hooks{
		GOOS:       "darwin",
		HomeDir:    func() string { return tmpHome },
		UID:        func() int { return 501 },
		DialTCP:    func(ctx context.Context, addr string) error { return nil },
		HTTPClient: castSrv.Client(),
		Sleep:      func(ctx context.Context, d time.Duration) error { return nil },
	}

	// 1. `spacepro wireless up` (no USB attached, wireless-only mode + 8 reverse ports)
	app, stdout, _ := newWirelessTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterWirelessCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"wireless", "up", "--skip-cast-check", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("wireless up exit=%d out=%s", code, stdout.String())
	}
	var upEnv struct {
		OK   bool             `json:"ok"`
		Data WirelessUpResult `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &upEnv); err != nil {
		t.Fatal(err)
	}
	if !upEnv.OK || !upEnv.Data.SSHOK || upEnv.Data.USBFFSConflict || len(upEnv.Data.ReversePorts) != 8 {
		t.Fatalf("unexpected wireless up result: %+v", upEnv.Data)
	}

	// 2. `spacepro wireless up --tunnel-mode ssh-r` opens wireless ssh -R tunnels
	runner.StubContains("ssh -f -N", cli.CmdResult{}, nil)
	appSSH, outSSH, _ := newWirelessTestApp(runner)
	rootSSH := cli.NewRootCommand(appSSH)
	RegisterWirelessCommandsWithHooks(rootSSH, appSSH, hooks)
	rootSSH.SetArgs([]string{"wireless", "up", "--tunnel-mode", "ssh-r", "--reverse-ports", "3333,9499", "--skip-cast-check", "--json"})
	if code := cli.Execute(rootSSH, appSSH); code != cli.ExitOK {
		t.Fatalf("wireless up ssh-r exit=%d out=%s", code, outSSH.String())
	}

	// 3. `spacepro wireless doctor` reports OK on healthy stack
	appDoc, outDoc, _ := newWirelessTestApp(runner)
	rootDoc := cli.NewRootCommand(appDoc)
	RegisterWirelessCommandsWithHooks(rootDoc, appDoc, hooks)
	rootDoc.SetArgs([]string{"wireless", "doctor", "--json"})
	if code := cli.Execute(rootDoc, appDoc); code != cli.ExitOK {
		t.Fatalf("wireless doctor exit=%d out=%s", code, outDoc.String())
	}
	var docEnv struct {
		OK   bool                 `json:"ok"`
		Data WirelessDoctorResult `json:"data"`
	}
	if err := json.Unmarshal(outDoc.Bytes(), &docEnv); err != nil {
		t.Fatal(err)
	}
	if docEnv.Data.Status != "ok" || !docEnv.Data.SSHConfigBypass1P || !docEnv.Data.WirelessADBOnline || docEnv.Data.USBFFSReverseHazard {
		t.Fatalf("unexpected healthy doctor result: %+v", docEnv.Data)
	}

	// 4. `spacepro wireless doctor` flags UsbFfs reverse hazard!
	hazRunner := cli.NewFakeRunner()
	hazRunner.Binaries["tailcat"] = "/opt/homebrew/bin/tailcat"
	hazRunner.StubContains("printpub", cli.CmdResult{Stdout: "tc_pub_mock_key\n"}, nil)
	hazRunner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n127.0.0.1:15555 device model:B3110\n",
	}, nil)
	hazRunner.StubContains("launchctl print", cli.CmdResult{Stdout: "state = running\npid = 999\n"}, nil)
	hazRunner.StubContains("reverse --list", cli.CmdResult{Stdout: "UsbFfs tcp:3333 tcp:3333\n"}, nil)
	hazRunner.StubContains("max_phantom_processes", cli.CmdResult{Stdout: "2147483647"}, nil)
	hazRunner.StubContains("ssh -T", cli.CmdResult{Stdout: "SSH OK\n"}, nil)
	appHaz, outHaz, _ := newWirelessTestApp(hazRunner)
	rootHaz := cli.NewRootCommand(appHaz)
	RegisterWirelessCommandsWithHooks(rootHaz, appHaz, hooks)
	rootHaz.SetArgs([]string{"wireless", "doctor", "--json"})
	if code := cli.Execute(rootHaz, appHaz); code != cli.ExitOK {
		t.Fatalf("doctor hazard exit=%d out=%s", code, outHaz.String())
	}
	var hazEnv struct {
		Data WirelessDoctorResult `json:"data"`
	}
	_ = json.Unmarshal(outHaz.Bytes(), &hazEnv)
	if !hazEnv.Data.USBFFSReverseHazard || hazEnv.Data.Status != "warn" {
		t.Fatalf("expected UsbFfs hazard warning, got %+v", hazEnv.Data)
	}
}
