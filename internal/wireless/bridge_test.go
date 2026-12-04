package wireless

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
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
	runner.StubExact("adb -s 127.0.0.1:15555 shell echo "+doctorShellReply, cli.CmdResult{Stdout: doctorShellReply + "\r\n"}, nil)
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
	if docEnv.Data.Status != "ok" || !docEnv.Data.SSHConfigBypass1P || !docEnv.Data.WirelessADBOnline || docEnv.Data.USBFFSReverseHazard ||
		docEnv.Data.WirelessADBState != "device" || docEnv.Data.HeadsetShellStatus != "responsive" || !docEnv.Data.USBFFSReverseChecked {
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
	hazRunner.StubExact("adb -s 127.0.0.1:15555 shell echo "+doctorShellReply, cli.CmdResult{Stdout: doctorShellReply + "\r\n"}, nil)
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
	if !hazEnv.Data.USBFFSReverseChecked || !hazEnv.Data.USBFFSReverseHazard || hazEnv.Data.Status != "warn" {
		t.Fatalf("expected UsbFfs hazard warning, got %+v", hazEnv.Data)
	}
}

func TestWirelessDoctorOpenRelayWithUnresponsiveHeadset(t *testing.T) {
	const serial = "127.0.0.1:15555"
	runner := cli.NewFakeRunner()
	runner.Binaries["tailcat"] = "/fixture/tailcat"
	runner.Handler = func(ctx context.Context, env []string, name string, args ...string) (cli.CmdResult, error) {
		limit, bounded := ctx.Deadline()
		if !bounded {
			t.Fatalf("unbounded child command %s %v", name, args)
		}
		switch {
		case name == "/fixture/tailcat":
			return cli.CmdResult{Stdout: "fixture-public"}, nil
		case name == "adb" && slices.Equal(args, []string{"devices", "-l"}):
			return cli.CmdResult{Stdout: "List of devices attached\n" + serial + " device model:B3110\n"}, nil
		case name == "adb" && slices.Equal(args, []string{"-s", serial, "shell", "echo " + doctorShellReply}):
			if time.Until(limit) > doctorADBTimeout {
				t.Fatal("headset shell lacks its own short deadline")
			}
			// Model the deadline expiring even though the Mac ADB server still lists the transport.
			return cli.CmdResult{ExitCode: 1}, context.DeadlineExceeded
		case name == "ssh":
			if time.Until(limit) > doctorSSHTimeout || !slices.Contains(args, "BatchMode=yes") ||
				!slices.Contains(env, "SSH_ASKPASS_REQUIRE=never") || slices.Contains(args, "IdentityAgent=none") {
				t.Fatal("ordinary noninteractive SSH agent or bounded SSH round trip not preserved")
			}
			return cli.CmdResult{ExitCode: 1}, context.DeadlineExceeded
		default:
			t.Fatalf("unexpected command after stale transport: %s %v", name, args)
			return cli.CmdResult{}, nil
		}
	}
	app, stdout, _ := newWirelessTestApp(runner)
	app.Getenv = func(k string) string {
		if k == "SSH_AUTH_SOCK" {
			return "/fixture/ordinary-agent.sock"
		}
		return ""
	}
	home := t.TempDir()
	for file, content := range map[string]string{".ssh/config.d/spacepro.conf": "Host spacepro\n IdentityAgent none\n UseKeychain yes\n", ".config/spacepro/tailcat.addr": "fixture\n"} {
		path := filepath.Join(home, file)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root := cli.NewRootCommand(app)
	RegisterWirelessCommandsWithHooks(root, app, Hooks{GOOS: "linux", HomeDir: func() string { return home }, DialTCP: func(context.Context, string) error { return nil }})
	root.SetArgs([]string{"wireless", "doctor", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("diagnostic envelope exit %d: %s", code, stdout)
	}
	var env struct {
		Data WirelessDoctorResult `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	got := env.Data
	if len(got.BridgePortsOpen) != 3 || !got.BridgePortsOpen[15555] || !got.BridgePortsOpen[12222] || !got.BridgePortsOpen[13342] ||
		got.WirelessADBState != "device" || got.HeadsetShellStatus != "timeout" || got.WirelessADBOnline || got.USBFFSReverseChecked ||
		got.USBFFSReverseHazard || got.PhantomLimit != "" || got.SSHReachable || got.Status != "fail" {
		t.Fatalf("stale relay misreported: %+v", got)
	}
	for _, check := range got.Checks {
		if check.Name == "usbffs_reverse_guard" && check.Status == "ok" {
			t.Fatal("listed an unmeasured reverse guard as clear")
		}
	}
}

func TestWirelessDoctorADBPartialResults(t *testing.T) {
	const serial = "127.0.0.1:15555"
	for _, tc := range []struct {
		name, listing, reply, shellState      string
		reverseFails, shellOK, reverseChecked bool
	}{
		{"unlisted", "elsewhere device", "", "not_checked", false, false, false},
		{"unauthorized", serial + " unauthorized", "", "not_checked", false, false, false},
		{"unexpected_reply", serial + " device", "other", "unexpected_reply", false, false, false},
		{"failed_reverse_read", serial + " device", doctorShellReply, "responsive", true, true, false},
		{"empty_reverse_list", serial + " device", doctorShellReply, "responsive", false, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runner := cli.NewFakeRunner()
			runner.StubExact("adb devices -l", cli.CmdResult{Stdout: tc.listing + "\n"}, nil)
			runner.StubExact("adb -s "+serial+" shell echo "+doctorShellReply, cli.CmdResult{Stdout: tc.reply}, nil)
			var err error
			if tc.reverseFails {
				err = errors.New("fixture read failed")
			}
			runner.StubExact("adb -s "+serial+" reverse --list", cli.CmdResult{}, err)
			runner.StubContains("max_phantom_processes", cli.CmdResult{Stdout: defaultPhantomLimit}, nil)
			var res WirelessDoctorResult
			checks := doctorADBChecks(context.Background(), runner, serial, &res)
			if res.WirelessADBOnline != tc.shellOK || res.HeadsetShellStatus != tc.shellState || res.USBFFSReverseChecked != tc.reverseChecked {
				t.Fatalf("unexpected checks: %+v, %+v", res, checks)
			}
			for _, c := range runner.Calls() {
				if !tc.shellOK && (slices.Contains(c.Args, "reverse") || strings.Contains(c.CommandLine(), "max_phantom_processes")) {
					t.Fatal("headset metadata requested before a real shell response")
				}
			}
			for _, c := range checks {
				if c.Name == "usbffs_reverse_guard" && (c.Status == "ok") != tc.reverseChecked {
					t.Fatalf("incorrect certainty: %+v", c)
				}
			}
		})
	}
}

func TestWirelessDoctorShellCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	runner := cli.NewFakeRunner()
	runner.Handler = func(c context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		if name == "adb" && slices.Equal(args, []string{"devices", "-l"}) {
			return cli.CmdResult{Stdout: "127.0.0.1:15555 device\n"}, nil
		}
		if name != "adb" || !slices.Equal(args, []string{"-s", "127.0.0.1:15555", "shell", "echo " + doctorShellReply}) {
			t.Fatalf("unexpected invocation %s %v", name, args)
		}
		select {
		case <-c.Done():
			return cli.CmdResult{}, c.Err()
		case <-time.After(time.Second):
			t.Fatal("headset shell ignored the caller cancellation")
			return cli.CmdResult{}, nil
		}
	}
	var res WirelessDoctorResult
	doctorADBChecks(ctx, runner, "127.0.0.1:15555", &res)
	if res.HeadsetShellStatus != "timeout" || res.WirelessADBOnline || res.USBFFSReverseChecked {
		t.Fatalf("unverified link reported: %+v", res)
	}
}

func TestWirelessDoctorSSHRespectsConfiguredNoninteractiveCredentials(t *testing.T) {
	for _, tc := range []struct {
		name, platform, socket, identity string
		bypass                           bool
	}{
		{"normal_linux_agent", "linux", "/run/ssh-agent.sock", "SSH_AUTH_SOCK", false},
		{"mac_preconfigured_keychain", "darwin", "/tmp/mac-default-agent.sock", "none", false},
		{"onepassword_socket", "darwin", "/fixture/.1password/agent.sock", "SSH_AUTH_SOCK", true},
		{"explicit_onepassword_agent", "linux", "/run/ssh-agent.sock", "~/.1password/agent.sock", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			cfg := filepath.Join(home, "config")
			if err := os.WriteFile(cfg, []byte("Host spacepro\n  IdentityAgent "+tc.identity+"\n  UseKeychain yes\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			runner := cli.NewFakeRunner()
			runner.StubExact("adb devices -l", cli.CmdResult{Stdout: "List of devices attached\n"}, nil)
			runner.StubContains("ssh -T", cli.CmdResult{}, nil)
			app, out, _ := newWirelessTestApp(runner)
			app.Getenv = func(k string) string {
				if k == "SSH_AUTH_SOCK" {
					return tc.socket
				}
				return ""
			}
			root := cli.NewRootCommand(app)
			RegisterWirelessCommandsWithHooks(root, app, Hooks{GOOS: tc.platform, HomeDir: func() string { return home }, DialTCP: func(context.Context, string) error { return nil }})
			root.SetArgs([]string{"wireless", "doctor", "--json", "--ssh-config", cfg})
			if code := cli.Execute(root, app); code != cli.ExitOK {
				t.Fatalf("doctor %d: %s", code, out)
			}
			var env struct {
				Data WirelessDoctorResult `json:"data"`
			}
			if err := json.Unmarshal(out.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			if !env.Data.SSHReachable || !env.Data.SSHConfigUseKeychain {
				t.Fatalf("configured SSH not measured: %+v", env.Data)
			}
			var sshCalls int
			for _, c := range runner.Calls() {
				if c.Name != "ssh" {
					continue
				}
				sshCalls++
				if slices.Contains(c.Args, "IdentityAgent=none") != tc.bypass || slices.Contains(c.Args, "UseKeychain=no") ||
					!slices.Contains(c.Args, "BatchMode=yes") || !slices.Contains(c.Args, "ClearAllForwardings=yes") ||
					!slices.Contains(c.Args, "StrictHostKeyChecking=yes") || !slices.Contains(c.Env, "SSH_ASKPASS_REQUIRE=never") {
					t.Fatalf("wrong credential/connection scope: %+v", c)
				}
			}
			if sshCalls != 1 || strings.Contains(out.String(), "bypassed the configured 1Password agent") != tc.bypass {
				t.Fatalf("probe scope not preserved in result: %s", out)
			}
		})
	}
}
