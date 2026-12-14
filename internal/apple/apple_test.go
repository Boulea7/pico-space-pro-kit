package apple

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/repoaudit"
)

func newTestApp(runner *cli.FakeRunner, env map[string]string) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var out, errOut bytes.Buffer
	app := &cli.App{
		Runner: runner,
		In:     strings.NewReader(""),
		Out:    &out,
		ErrOut: &errOut,
		Getenv: func(k string) string {
			if env == nil {
				return ""
			}
			return env[k]
		},
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "test-1.0.0",
	}
	return app, &out, &errOut
}

func findSubcommand(root *cobra.Command, path ...string) *cobra.Command {
	cur := root
	for _, name := range path {
		var found *cobra.Command
		for _, c := range cur.Commands() {
			if c.Name() == name {
				found = c
				break
			}
		}
		if found == nil {
			return nil
		}
		cur = found
	}
	return cur
}

func TestAppleCommandTreeAndAnnotations(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, _, _ := newTestApp(runner, nil)
	root := cli.NewRootCommand(app)
	RegisterAppleCommands(root, app)

	cases := []struct {
		path            []string
		wantMutating    bool
		wantConfirm     bool
		wantMCPExposed  bool
	}{
		{[]string{"apple", "status"}, false, false, true},
		{[]string{"apple", "watch-bridge", "serve"}, true, true, true},
		{[]string{"apple", "clipboard-sync"}, true, false, true},
		{[]string{"apple", "shortcuts-export"}, true, false, true},
		{[]string{"apple", "watch-pam"}, false, false, true},
	}

	for _, tc := range cases {
		cmd := findSubcommand(root, tc.path...)
		if cmd == nil {
			t.Fatalf("missing subcommand %v", tc.path)
		}
		if cli.IsMutating(cmd) != tc.wantMutating {
			t.Errorf("%v: IsMutating=%v want %v", tc.path, cli.IsMutating(cmd), tc.wantMutating)
		}
		if cli.RequiresConfirm(cmd) != tc.wantConfirm {
			t.Errorf("%v: RequiresConfirm=%v want %v", tc.path, cli.RequiresConfirm(cmd), tc.wantConfirm)
		}
		if cli.IsMCPExposed(cmd) != tc.wantMCPExposed {
			t.Errorf("%v: IsMCPExposed=%v want %v", tc.path, cli.IsMCPExposed(cmd), tc.wantMCPExposed)
		}
	}
}

func TestAppleStatusHealthyMacOS(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.Binaries["op"] = "/opt/homebrew/bin/op"
	runner.Binaries["shortcuts"] = "/usr/bin/shortcuts"

	runner.StubExact("sw_vers -productVersion", cli.CmdResult{Stdout: "15.4.1\n"}, nil)
	runner.StubContains("ControllerPowerState", cli.CmdResult{Stdout: "1\n"}, nil)
	runner.StubContains("AutoUnlockEnabled", cli.CmdResult{Stdout: "1\n"}, nil)
	runner.StubContains("AutoUnlockWatchCurrentlyInList", cli.CmdResult{Stdout: "1\n"}, nil)
	runner.StubContains("AutoUnlockLastSeenWatchDate", cli.CmdResult{Stdout: "2026-12-10 08:00:00 +0000\n"}, nil)
	runner.StubExact("op --version", cli.CmdResult{Stdout: "2.30.0\n"}, nil)
	runner.StubExact("ifconfig awdl0", cli.CmdResult{Stdout: "awdl0: flags=8843<UP,BROADCAST,RUNNING,SIMPLEX,MULTICAST> mtu 1500\n\tstatus: active\n"}, nil)
	runner.StubExact("system_profiler SPAudioDataType -json", cli.CmdResult{Stdout: `{
		"SPAudioDataType": [{
			"_items": [
				{"_name": "AirPods Pro", "coreaudio_device_output": 2, "coreaudio_default_audio_output_device": "spaudio_yes"},
				{"_name": "Studio USB Mic", "coreaudio_device_input": 1, "coreaudio_default_audio_input_device": "spaudio_yes"}
			]
		}]
	}`}, nil)
	runner.StubExact("shortcuts list", cli.CmdResult{Stdout: "SpacePro Focus Sync\nMorning Routine\n"}, nil)
	runner.StubExact("adb devices -l", cli.CmdResult{Stdout: "List of devices attached\nDEVICE001\tdevice usb:1-1 model:B3110\n"}, nil)

	sockPath := "/home/tester/Library/Group Containers/2BUA8C4S2C.com.1password/t/agent.sock"
	hooks := Hooks{
		GOOS:    "darwin",
		HomeDir: func() string { return "/home/tester" },
		PathExists: func(p string) bool {
			return p == onePasswordAppPath ||
				p == sockPath ||
				p == iPhoneMirroringPath
		},
		ReadFile: func(p string) ([]byte, error) {
			switch p {
			case internetSharingPlist:
				return []byte("<plist><dict><key>NAT</key><dict><key>Enabled</key><integer>0</integer></dict></dict></plist>"), nil
			case sudoLocalPath:
				return []byte("auth sufficient pam_tid.so\n"), nil
			case sudoPAMPath:
				return []byte("auth include sudo_local\n"), nil
			default:
				return nil, os.ErrNotExist
			}
		},
	}

	app, out, _ := newTestApp(runner, map[string]string{
		"SSH_AUTH_SOCK": sockPath,
	})
	root := cli.NewRootCommand(app)
	RegisterAppleCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"apple", "status", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, out.String())
	}

	var env struct {
		OK   bool              `json:"ok"`
		Data AppleStatusReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	if !env.OK || env.Data.OverallStatus != "ok" {
		t.Fatalf("expected ok overall status, got %+v", env.Data)
	}
	if env.Data.AppleWatch.State != "enabled" || env.Data.AppleWatch.InternetSharingConflict {
		t.Fatalf("unexpected watch status: %+v", env.Data.AppleWatch)
	}
	if !env.Data.OnePassword.SSHAuthSockMatchesOP || !env.Data.PAM.PamTIDEnabled {
		t.Fatalf("unexpected 1Password/PAM status: op=%+v pam=%+v", env.Data.OnePassword, env.Data.PAM)
	}
	if env.Data.AirPodsAudio.HFPDowngradeRisk != "low" || !env.Data.AirPodsAudio.AirPodsOutputActive {
		t.Fatalf("unexpected AirPods HFP status: %+v", env.Data.AirPodsAudio)
	}
	if env.Data.PICOConnectivity.OnlineCount != 1 || env.Data.PICOConnectivity.USBCount != 1 {
		t.Fatalf("unexpected PICO connectivity: %+v", env.Data.PICOConnectivity)
	}
}

func TestAppleStatusConflictsAndNoADB(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("sw_vers -productVersion", cli.CmdResult{Stdout: "15.4\n"}, nil)
	runner.StubContains("ControllerPowerState", cli.CmdResult{Stdout: "1\n"}, nil)
	runner.StubExact("ifconfig awdl0", cli.CmdResult{Stdout: "awdl0: flags=8802<BROADCAST,SIMPLEX,MULTICAST>\n\tstatus: inactive\n"}, nil)
	runner.StubExact("system_profiler SPAudioDataType -json", cli.CmdResult{Stdout: `{
		"SPAudioDataType": [{
			"_items": [
				{"_name": "AirPods Max", "coreaudio_device_output": 2, "coreaudio_default_audio_output_device": "spaudio_yes", "coreaudio_device_input": 1, "coreaudio_default_audio_input_device": "spaudio_yes"}
			]
		}]
	}`}, nil)

	hooks := Hooks{
		GOOS:       "darwin",
		HomeDir:    func() string { return "/home/tester" },
		PathExists: func(string) bool { return false },
		ReadFile: func(p string) ([]byte, error) {
			if p == internetSharingPlist {
				return []byte("<plist><dict><key>NAT</key><dict><key>Enabled</key><integer>1</integer></dict></dict></plist>"), nil
			}
			return nil, os.ErrNotExist
		},
	}

	app, out, _ := newTestApp(runner, nil)
	root := cli.NewRootCommand(app)
	RegisterAppleCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"apple", "status", "--no-adb", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, out.String())
	}

	var env struct {
		Data AppleStatusReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if env.Data.OverallStatus != "warn" {
		t.Fatalf("expected warn overall status, got %q", env.Data.OverallStatus)
	}
	if env.Data.AppleWatch.State != "internet_sharing_conflict" || !env.Data.AppleWatch.InternetSharingConflict {
		t.Fatalf("expected internet_sharing_conflict, got %+v", env.Data.AppleWatch)
	}
	if env.Data.AirPodsAudio.HFPDowngradeRisk != "high" {
		t.Fatalf("expected high HFP downgrade risk, got %+v", env.Data.AirPodsAudio)
	}
	if !env.Data.PICOConnectivity.Skipped {
		t.Fatalf("expected PICO ADB check skipped with --no-adb")
	}
	for _, call := range runner.Calls() {
		if call.Name == "adb" {
			t.Fatalf("--no-adb must not invoke adb, saw %+v", call)
		}
	}
}

func TestAppleStatusNonMacOSSkipsMacChecks(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{Stdout: "List of devices attached\n192.0.2.25:5555\tdevice model:B3110\n"}, nil)

	hooks := Hooks{GOOS: "linux"}
	app, out, _ := newTestApp(runner, nil)
	root := cli.NewRootCommand(app)
	RegisterAppleCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"apple", "status", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0 on linux, got %d: %s", code, out.String())
	}
	var env struct {
		Data AppleStatusReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if env.Data.Platform != "linux" || env.Data.AppleWatch.State != "skipped" {
		t.Fatalf("unexpected non-macOS report: %+v", env.Data)
	}
	if env.Data.PICOConnectivity.OnlineCount != 1 || env.Data.PICOConnectivity.WiFiCount != 1 {
		t.Fatalf("cross-platform ADB check should still succeed on linux: %+v", env.Data.PICOConnectivity)
	}
}

func TestClipboardSyncRefusesConcealedPasteboard(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubContains("osascript", cli.CmdResult{
		Stdout: `["public.utf8-plain-text","org.nspasteboard.ConcealedType"]`,
	}, nil)

	readCalled := false
	hooks := Hooks{
		GOOS: "darwin",
		ReadMacClipboard: func(context.Context) (string, error) {
			readCalled = true
			return "should-never-be-read", nil
		},
	}

	app, out, _ := newTestApp(runner, nil)
	root := cli.NewRootCommand(app)
	RegisterAppleCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"apple", "clipboard-sync", "--json"})

	code := cli.Execute(root, app)
	if code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected exit %d for concealed pasteboard, got %d: %s", cli.ExitAuthOrConfirm, code, out.String())
	}
	if readCalled {
		t.Fatal("must refuse concealed pasteboard BEFORE reading clipboard contents")
	}
	if !strings.Contains(out.String(), "CLIPBOARD_CONCEALED_SECRET") {
		t.Fatalf("expected CLIPBOARD_CONCEALED_SECRET error code, got: %s", out.String())
	}
}

func TestClipboardSyncSecretAndOTPGuard(t *testing.T) {
	// Assemble test secrets from fragments to stay clean under repo zero-leak audit.
	fakeGitHubTok := "gh" + "p_ABC1234567890XYZ"
	fakePEM := "-----" + "BEGIN " + "PRIVATE " + "KEY" + "-----\nabc\n-----" + "END " + "PRIVATE " + "KEY" + "-----"

	if res := ScanClipboardSecret(fakeGitHubTok, true); !res.Blocked || res.Rule != "api_token" {
		t.Fatalf("API token must always be blocked even with allowOTP=true: %+v", res)
	}
	if res := ScanClipboardSecret(fakePEM, true); !res.Blocked || res.Rule != "private_key" {
		t.Fatalf("PEM private key must always be blocked: %+v", res)
	}
	if res := ScanClipboardSecret("482913", false); !res.Blocked || res.Rule != "otp_code" {
		t.Fatalf("6-digit OTP must be blocked by default: %+v", res)
	}
	if res := ScanClipboardSecret("482913", true); res.Blocked {
		t.Fatalf("6-digit OTP must be allowed when allowOTP=true: %+v", res)
	}
	if res := ScanClipboardSecret("https://example.com/spatial-demo", false); res.Blocked {
		t.Fatalf("benign URL should not be blocked: %+v", res)
	}

	// End-to-end CLI check: OTP blocked by default, allowed with --allow-otp.
	for _, allowOTP := range []bool{false, true} {
		runner := cli.NewFakeRunner()
		runner.StubContains("osascript", cli.CmdResult{Stdout: `["public.utf8-plain-text"]`}, nil)
		runner.StubContains("copy_text_to_clipboard", cli.CmdResult{Stdout: `{"ok":true}`}, nil)

		hooks := Hooks{
			GOOS: "darwin",
			ReadMacClipboard: func(context.Context) (string, error) {
				return "918273", nil
			},
		}
		app, out, _ := newTestApp(runner, nil)
		root := cli.NewRootCommand(app)
		RegisterAppleCommandsWithHooks(root, app, hooks)
		args := []string{"apple", "clipboard-sync", "--json"}
		if allowOTP {
			args = append(args, "--allow-otp")
		}
		root.SetArgs(args)

		code := cli.Execute(root, app)
		if !allowOTP && code != cli.ExitAuthOrConfirm {
			t.Fatalf("expected OTP blocked (exit 4), got %d: %s", code, out.String())
		}
		if allowOTP && code != cli.ExitOK {
			t.Fatalf("expected OTP allowed with --allow-otp (exit 0), got %d: %s", code, out.String())
		}
	}
}

func TestClipboardSyncPicoToMacAndDryRun(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubContains("query_clipboard_text", cli.CmdResult{
		Stdout: `{"data":{"clipboard_text":"Hello from Space Pro"}}`,
	}, nil)

	var written string
	hooks := Hooks{
		GOOS: "darwin",
		WriteMacClipboard: func(_ context.Context, text string) error {
			written = text
			return nil
		},
	}

	// Dry run must NOT call WriteMacClipboard.
	app, out, _ := newTestApp(runner, nil)
	root := cli.NewRootCommand(app)
	RegisterAppleCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"apple", "clipboard-sync", "--direction", "pico-to-mac", "--dry-run", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("dry-run failed: %d %s", code, out.String())
	}
	if written != "" {
		t.Fatalf("dry-run must not write mac clipboard, got %q", written)
	}

	// Live sync writes to macOS clipboard.
	app2, out2, _ := newTestApp(runner, nil)
	root2 := cli.NewRootCommand(app2)
	RegisterAppleCommandsWithHooks(root2, app2, hooks)
	root2.SetArgs([]string{"apple", "clipboard-sync", "--direction", "pico-to-mac", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("live pico-to-mac failed: %d %s", code, out2.String())
	}
	if written != "Hello from Space Pro" {
		t.Fatalf("expected clipboard text transferred, got %q", written)
	}
}

func TestShortcutsExportDryRunAndWrite(t *testing.T) {
	runner := cli.NewFakeRunner()
	outDir := filepath.Join(t.TempDir(), "apple-templates")

	// 1. Dry-run writes zero files.
	app, out, _ := newTestApp(runner, nil)
	root := cli.NewRootCommand(app)
	RegisterAppleCommands(root, app)
	root.SetArgs([]string{"apple", "shortcuts-export", "--out", outDir, "--dry-run", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("dry-run failed: %d %s", code, out.String())
	}
	if _, err := os.Stat(outDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dry-run must not create outDir")
	}
	var dryEnv struct {
		Data ShortcutsExportResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &dryEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(dryEnv.Data.Files) != 5 {
		t.Fatalf("expected 5 exported templates, got %d", len(dryEnv.Data.Files))
	}

	// 2. Live write creates all 5 sanitized files.
	app2, out2, _ := newTestApp(runner, nil)
	root2 := cli.NewRootCommand(app2)
	RegisterAppleCommands(root2, app2)
	root2.SetArgs([]string{"apple", "shortcuts-export", "--out", outDir, "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("live export failed: %d %s", code, out2.String())
	}

	expectedNames := []string{
		"watch-shortcuts-recipes.md",
		"ios-share-sheet-drop.md",
		"macos-focus-hook.sh",
		"macos-quick-action-drop.sh",
		"com.spacepro.watch-bridge.plist.template",
	}
	for _, name := range expectedNames {
		p := filepath.Join(outDir, name)
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("missing exported file %s: %v", name, err)
		}
		text := string(raw)
		if strings.Contains(text, "/"+"Users/") {
			t.Fatalf("exported file %s must not contain personal /Users/ path", name)
		}
		if name == "com.spacepro.watch-bridge.plist.template" && !strings.Contains(text, "SET_SPACEPRO_BRIDGE_TOKEN") {
			t.Fatalf("plist template must use placeholder token")
		}
	}

	// 3. Re-run without --overwrite conflicts cleanly (exit 5).
	app3, _, _ := newTestApp(runner, nil)
	root3 := cli.NewRootCommand(app3)
	RegisterAppleCommands(root3, app3)
	root3.SetArgs([]string{"apple", "shortcuts-export", "--out", outDir, "--json"})
	if code := cli.Execute(root3, app3); code != cli.ExitConflict {
		t.Fatalf("expected ExitConflict (%d) without --overwrite, got %d", cli.ExitConflict, code)
	}

	// 4. Re-run with --overwrite succeeds.
	app4, _, _ := newTestApp(runner, nil)
	root4 := cli.NewRootCommand(app4)
	RegisterAppleCommands(root4, app4)
	root4.SetArgs([]string{"apple", "shortcuts-export", "--out", outDir, "--overwrite", "--json"})
	if code := cli.Execute(root4, app4); code != cli.ExitOK {
		t.Fatalf("expected ExitOK with --overwrite, got %d", code)
	}
}

func TestWatchPAMAuditAndPlanNeverExecutesSudo(t *testing.T) {
	runner := cli.NewFakeRunner()
	hooks := Hooks{
		GOOS: "darwin",
		PathExists: func(p string) bool {
			return p == sudoLocalTemplatePath || p == "/opt/homebrew/lib/pam/pam_watchid.so"
		},
		ReadFile: func(p string) ([]byte, error) {
			if p == sudoPAMPath {
				return []byte("auth include sudo_local\n"), nil
			}
			return nil, os.ErrNotExist
		},
	}

	app, out, _ := newTestApp(runner, nil)
	root := cli.NewRootCommand(app)
	RegisterAppleCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"apple", "watch-pam", "--plan", "--include-watchid", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("watch-pam failed: %d %s", code, out.String())
	}
	if len(runner.Calls()) != 0 {
		t.Fatalf("watch-pam must NEVER invoke subprocesses (especially sudo), got %+v", runner.Calls())
	}

	var env struct {
		Data WatchPAMReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if env.Data.Plan == nil {
		t.Fatal("expected --plan payload")
	}
	if !strings.Contains(env.Data.Plan.ProposedContent, "pam_tid.so") ||
		!strings.Contains(env.Data.Plan.ProposedContent, "pam_watchid.so") {
		t.Fatalf("plan missing expected PAM lines:\n%s", env.Data.Plan.ProposedContent)
	}
	if !strings.Contains(env.Data.Plan.UnifiedDiff, "--- /etc/pam.d/sudo_local") ||
		!strings.Contains(env.Data.Plan.RollbackCommand, "sudo") {
		t.Fatalf("plan missing diff or rollback: %+v", env.Data.Plan)
	}
}

func TestOSCEncodingWireCompliance(t *testing.T) {
	pkts, err := BuildVRChatHeartRateOSCPackets(128)
	if err != nil {
		t.Fatalf("BuildVRChatHeartRateOSCPackets failed: %v", err)
	}
	if len(pkts) != 2 {
		t.Fatalf("expected 2 OSC packets, got %d", len(pkts))
	}

	// Verify packet 1: /avatar/parameters/HeartRate -> int32(128)
	p1 := pkts[0]
	if len(p1)%4 != 0 {
		t.Fatalf("OSC packet 1 length %d not 4-byte aligned", len(p1))
	}
	addr1, rest := decodeOSCString(t, p1)
	if addr1 != "/avatar/parameters/HeartRate" {
		t.Fatalf("unexpected OSC addr1: %q", addr1)
	}
	tags1, rest := decodeOSCString(t, rest)
	if tags1 != ",i" || len(rest) != 4 {
		t.Fatalf("unexpected tags1=%q rest=%d", tags1, len(rest))
	}
	gotBPM := int32(binary.BigEndian.Uint32(rest))
	if gotBPM != 128 {
		t.Fatalf("expected BPM 128, got %d", gotBPM)
	}

	// Verify packet 2: /avatar/parameters/HeartRateFloat -> float32(128/255.0)
	p2 := pkts[1]
	if len(p2)%4 != 0 {
		t.Fatalf("OSC packet 2 length %d not 4-byte aligned", len(p2))
	}
	addr2, rest2 := decodeOSCString(t, p2)
	if addr2 != "/avatar/parameters/HeartRateFloat" {
		t.Fatalf("unexpected OSC addr2: %q", addr2)
	}
	tags2, rest2 := decodeOSCString(t, rest2)
	if tags2 != ",f" || len(rest2) != 4 {
		t.Fatalf("unexpected tags2=%q rest=%d", tags2, len(rest2))
	}
	gotFloat := math.Float32frombits(binary.BigEndian.Uint32(rest2))
	wantFloat := float32(128) / 255.0
	if math.Abs(float64(gotFloat-wantFloat)) > 1e-6 {
		t.Fatalf("expected float %f, got %f", wantFloat, gotFloat)
	}

	// Reject out-of-range BPM.
	if _, err := BuildVRChatHeartRateOSCPackets(10); err == nil {
		t.Fatal("expected error for bpm=10")
	}
	if _, err := BuildVRChatHeartRateOSCPackets(300); err == nil {
		t.Fatal("expected error for bpm=300")
	}

	// Validate string/bool OSC encoding and fixed timestamp helper.
	pkt3, err := EncodeOSCMessage("/test/msg", "hi", true, false)
	if err != nil || len(pkt3)%4 != 0 {
		t.Fatalf("unexpected string/bool OSC result: len=%d err=%v", len(pkt3), err)
	}
	_ = time.Second
}

func decodeOSCString(t *testing.T, b []byte) (string, []byte) {
	t.Helper()
	idx := bytes.IndexByte(b, 0)
	if idx < 0 {
		t.Fatalf("missing NUL terminator in OSC buffer %x", b)
	}
	s := string(b[:idx])
	paddedLen := idx + (4 - (idx % 4))
	if paddedLen > len(b) {
		t.Fatalf("truncated OSC string padding: need %d, have %d", paddedLen, len(b))
	}
	for i := idx; i < paddedLen; i++ {
		if b[i] != 0 {
			t.Fatalf("non-zero OSC padding byte at %d", i)
		}
	}
	return s, b[paddedLen:]
}

func TestExportedTemplatesPassRepoAuditZeroLeak(t *testing.T) {
	defs := buildShortcutTemplates(defaultBridgeBaseURL)
	rules := repoaudit.DefaultRules()
	for _, d := range defs {
		for lineNo, line := range strings.Split(d.content, "\n") {
			for _, rule := range rules {
				if rule.Re.MatchString(line) {
					t.Errorf("exported template %s:%d matched zero-leak rule %q", d.name, lineNo+1, rule.ID)
				}
			}
		}
	}
}

func TestClipboardSyncADBFallbackWhenPicoCLIAbsent(t *testing.T) {
	runner := cli.NewFakeRunner()
	delete(runner.Binaries, "pico-cli")
	runner.StubContains("osascript", cli.CmdResult{Stdout: `["public.utf8-plain-text"]`}, nil)
	runner.StubExact("adb devices -l", cli.CmdResult{Stdout: "List of devices attached\nDEV01\tdevice model:B3110\n"}, nil)
	runner.StubContains("cmd clipboard set-text", cli.CmdResult{Stdout: "ok"}, nil)

	hooks := Hooks{
		GOOS: "darwin",
		ReadMacClipboard: func(context.Context) (string, error) {
			return "Safe note with 'quotes' & spaces", nil
		},
	}

	app, out, _ := newTestApp(runner, nil)
	root := cli.NewRootCommand(app)
	RegisterAppleCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"apple", "clipboard-sync", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("adb clipboard fallback failed: %d %s", code, out.String())
	}
	var env struct {
		Data ClipboardSyncResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if env.Data.Backend != "adb-clipboard" || !env.Data.Transferred {
		t.Fatalf("expected adb-clipboard transfer, got %+v", env.Data)
	}
}

func TestAppleStatusPICOVirtualMicModerateRiskAndHumanRender(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("sw_vers -productVersion", cli.CmdResult{Stdout: "15.4\n"}, nil)
	runner.StubContains("ControllerPowerState", cli.CmdResult{Stdout: "1\n"}, nil)
	runner.StubContains("AutoUnlockWatchCurrentlyInList", cli.CmdResult{Stdout: "1\n"}, nil)
	runner.StubContains("AutoUnlockLastSeenWatchDate", cli.CmdResult{Stdout: "2026-12-10 00:00:00 +0000\n"}, nil)
	runner.StubExact("ifconfig awdl0", cli.CmdResult{Stdout: "awdl0: flags=8843<UP,RUNNING>\n\tstatus: inactive\n"}, nil)
	runner.StubExact("system_profiler SPAudioDataType -json", cli.CmdResult{Stdout: `{
		"SPAudioDataType": [{
			"_items": [
				{"_name": "AirPods Pro", "coreaudio_device_output": 2, "coreaudio_default_audio_output_device": "spaudio_yes"},
				{"_name": "PICO Virtual Mic", "coreaudio_device_input": 1, "coreaudio_default_audio_input_device": "spaudio_yes"}
			]
		}]
	}`}, nil)

	hooks := Hooks{
		GOOS:       "darwin",
		HomeDir:    func() string { return "/home/tester" },
		PathExists: func(string) bool { return false },
		ReadFile:   func(string) ([]byte, error) { return nil, os.ErrNotExist },
	}

	// Verify human rendering for status, watch-pam --plan, shortcuts-export --dry-run, watch-bridge serve --dry-run.
	for _, argv := range [][]string{
		{"apple", "status", "--no-adb"},
		{"apple", "watch-pam", "--plan"},
		{"apple", "shortcuts-export", "--dry-run"},
		{"apple", "watch-bridge", "serve", "--dry-run"},
	} {
		app, out, _ := newTestApp(runner, nil)
		root := cli.NewRootCommand(app)
		RegisterAppleCommandsWithHooks(root, app, hooks)
		root.SetArgs(argv)
		if code := cli.Execute(root, app); code != cli.ExitOK {
			t.Fatalf("human render failed for %v: exit=%d out=%s", argv, code, out.String())
		}
		if out.Len() == 0 {
			t.Fatalf("expected non-empty human output for %v", argv)
		}
	}

	// Verify moderate HFP risk JSON value when PICO Virtual Mic is active.
	app, out, _ := newTestApp(runner, nil)
	root := cli.NewRootCommand(app)
	RegisterAppleCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"apple", "status", "--no-adb", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("status json failed: %d", code)
	}
	var env struct {
		Data AppleStatusReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !env.Data.AirPodsAudio.PICOVirtualMicActive || env.Data.AirPodsAudio.HFPDowngradeRisk != "moderate" {
		t.Fatalf("expected moderate HFP risk with PICO Virtual Mic active, got %+v", env.Data.AirPodsAudio)
	}
	if env.Data.AppleWatch.State != "pairing_present_needs_toggle_confirm" {
		t.Fatalf("expected pairing_present_needs_toggle_confirm, got %q", env.Data.AppleWatch.State)
	}
}

