package mac

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestAudioGuardSwiftTypechecksOnDarwin(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("CoreAudio Swift typecheck runs on darwin only")
	}
	swiftc, err := exec.LookPath("swiftc")
	if err != nil {
		t.Skip("swiftc not available")
	}
	tmpSwift := filepath.Join(t.TempDir(), "spacepro-mic-guard.swift")
	if err := os.WriteFile(tmpSwift, []byte(AudioGuardSwiftSource), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(swiftc, "-typecheck", "-framework", "CoreAudio", "-framework", "Foundation", tmpSwift).CombinedOutput()
	if err != nil {
		t.Fatalf("embedded AudioGuardSwiftSource failed swiftc -typecheck: %v\n%s", err, string(out))
	}
}

func TestAudioGuardAuditDetectsPICOConnectHijackAndMutedMic(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("ps -axo comm", cli.CmdResult{Stdout: "PICO Connect\nps_server\n"}, nil)
	runner.StubContains("--audit-json", cli.CmdResult{
		Stdout: `{
			"defaultInputID": 101,
			"defaultInputUID": "PicoVirtualMicrophone_UID",
			"defaultInputName": "PICO 虚拟麦克风",
			"defaultIsDenied": true,
			"preferredFound": true,
			"preferredName": "Studio USB Mic",
			"preferredMuted": true,
			"preferredVolume": 0.0,
			"inputs": [
				{"id": 101, "uid": "PicoVirtualMicrophone_UID", "name": "PICO 虚拟麦克风", "isDefaultInput": true, "isDenied": true, "isPreferred": false},
				{"id": 108, "uid": "USB:StudioMic", "name": "Studio USB Mic", "isDefaultInput": false, "isDenied": false, "isPreferred": true, "muted": true, "volume": 0.0}
			]
		}`,
	}, nil)

	tmpHome := t.TempDir()
	picoSettings := filepath.Join(tmpHome, "Library", "Application Support", "PICO Connect TMP", "settings.json")
	guardBin := filepath.Join(tmpHome, ".local", "bin", "spacepro-mic-guard")

	hooks := Hooks{
		GOOS:    "darwin",
		HomeDir: func() string { return tmpHome },
		UID:     func() int { return 501 },
		PathExists: func(p string) bool {
			return p == guardBin
		},
		ReadFile: func(p string) ([]byte, error) {
			if p == picoSettings {
				return []byte(`{"audio":{"mic":false,"volume":80,"output":"hmd","changeDefaultMic":true}}`), nil
			}
			return nil, os.ErrNotExist
		},
	}

	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"mac", "audio-guard", "audit", "--prefer-mic", "Studio USB Mic", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; out=%s", code, out.String())
	}
	var env struct {
		OK   bool                  `json:"ok"`
		Data AudioGuardAuditReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	if !env.OK || env.Data.Status != "fail" {
		t.Fatalf("expected status=fail for hijacked+muted mic, got %+v", env.Data)
	}
	if !env.Data.PICOConnectRunning || env.Data.PICOConnectSettings.ChangeDefaultMic == nil || !*env.Data.PICOConnectSettings.ChangeDefaultMic {
		t.Fatalf("expected PICO Connect changeDefaultMic=true detected: %+v", env.Data.PICOConnectSettings)
	}
	if !env.Data.CoreAudio.DefaultIsDenied || env.Data.CoreAudio.PreferredMuted == nil || !*env.Data.CoreAudio.PreferredMuted {
		t.Fatalf("expected hijacked default input & muted preferred mic: %+v", env.Data.CoreAudio)
	}
}

func TestAudioGuardInstallStatusAndUninstallFlow(t *testing.T) {
	tmpHome := t.TempDir()
	picoDir := filepath.Join(tmpHome, "Library", "Application Support", "PICO Connect TMP")
	if err := os.MkdirAll(picoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	picoFile := filepath.Join(picoDir, "settings.json")
	if err := os.WriteFile(picoFile, []byte(`{"audio":{"changeDefaultMic":true,"volume":80}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	runner := cli.NewFakeRunner()
	runner.Binaries["swiftc"] = "/usr/bin/swiftc"
	runner.StubContains("swiftc -O", cli.CmdResult{}, nil)
	runner.StubContains("launchctl bootout", cli.CmdResult{}, nil)
	runner.StubContains("launchctl bootstrap", cli.CmdResult{}, nil)
	runner.StubContains("launchctl kickstart", cli.CmdResult{}, nil)
	runner.StubContains("launchctl print", cli.CmdResult{Stdout: "state = running\npid = 4242\n"}, nil)

	hooks := Hooks{
		GOOS:    "darwin",
		HomeDir: func() string { return tmpHome },
		UID:     func() int { return 501 },
	}

	// 1. Install with --fix-pico-settings
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"mac", "audio-guard", "install", "--prefer-mic", "BOYA CastMic S60", "--fix-pico-settings", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("install failed exit=%d out=%s", code, out.String())
	}
	var instEnv struct {
		OK   bool                    `json:"ok"`
		Data AudioGuardInstallResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &instEnv); err != nil {
		t.Fatal(err)
	}
	if !instEnv.Data.Installed || !instEnv.Data.Running || !instEnv.Data.PICOSettingsFixed {
		t.Fatalf("unexpected install result: %+v", instEnv.Data)
	}

	plistBytes, err := os.ReadFile(instEnv.Data.PlistPath)
	if err != nil || !strings.Contains(string(plistBytes), "BOYA CastMic S60") {
		t.Fatalf("expected LaunchAgent plist with --prefer-mic arg, got err=%v content=%s", err, string(plistBytes))
	}
	patchedSettings, err := os.ReadFile(picoFile)
	if err != nil || !strings.Contains(string(patchedSettings), `"changeDefaultMic": false`) {
		t.Fatalf("expected changeDefaultMic patched to false, got %s", string(patchedSettings))
	}

	// 2. Status reflects running LaunchAgent
	app2, out2, _ := newTestApp(runner)
	root2 := cli.NewRootCommand(app2)
	RegisterMacCommandsWithHooks(root2, app2, hooks)
	root2.SetArgs([]string{"mac", "audio-guard", "status", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("status failed exit=%d out=%s", code, out2.String())
	}
	var stEnv struct {
		OK   bool                   `json:"ok"`
		Data AudioGuardStatusReport `json:"data"`
	}
	if err := json.Unmarshal(out2.Bytes(), &stEnv); err != nil {
		t.Fatal(err)
	}
	if !stEnv.Data.Running || stEnv.Data.PID != 4242 {
		t.Fatalf("expected running PID 4242, got %+v", stEnv.Data)
	}

	// 3. Uninstall without --confirm in non-TTY -> ExitAuthOrConfirm (4)
	app3, out3, _ := newTestApp(runner)
	root3 := cli.NewRootCommand(app3)
	RegisterMacCommandsWithHooks(root3, app3, hooks)
	root3.SetArgs([]string{"mac", "audio-guard", "uninstall", "--json"})
	if code := cli.Execute(root3, app3); code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected ExitAuthOrConfirm(4), got %d; out=%s", code, out3.String())
	}

	// 4. Uninstall with --confirm removes plist cleanly
	app4, out4, _ := newTestApp(runner)
	root4 := cli.NewRootCommand(app4)
	RegisterMacCommandsWithHooks(root4, app4, hooks)
	root4.SetArgs([]string{"mac", "audio-guard", "uninstall", "--confirm", "--json"})
	if code := cli.Execute(root4, app4); code != cli.ExitOK {
		t.Fatalf("uninstall --confirm failed exit=%d out=%s", code, out4.String())
	}
	if _, err := os.Stat(instEnv.Data.PlistPath); !os.IsNotExist(err) {
		t.Fatalf("expected plist removed after uninstall")
	}
}
