package xr

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const connectDisplayFixture = `DisplayDeviceInfo{"Built-in Screen": uniqueId="local:0", 3840 x 2160, state ON, type INTERNAL}
DisplayDeviceInfo{"PICO Streaming Display 0": uniqueId="virtual:0", 3840 x 2160, state ON, type VIRTUAL}
DisplayDeviceInfo{"PICO Streaming Display 1": uniqueId="virtual:1", 3840 x 2160, state ON, type VIRTUAL}
DisplayDeviceInfo{"PICO Streaming Display 2": uniqueId="virtual:2", 2560 x 1440, state ON, type VIRTUAL}
`

func TestParseConnectScreens(t *testing.T) {
	screens := ParseConnectScreens(connectDisplayFixture)
	if len(screens) != 4 {
		t.Fatalf("expected 4 displays, got %d: %+v", len(screens), screens)
	}
	streaming := 0
	for _, s := range screens {
		if s.Streaming {
			streaming++
			if s.Type != "VIRTUAL" || s.State != "ON" {
				t.Fatalf("streaming screen attrs wrong: %+v", s)
			}
		}
	}
	if streaming != 3 {
		t.Fatalf("expected 3 streaming screens, got %d", streaming)
	}
	if screens[1].Name != "PICO Streaming Display 0" || screens[1].UniqueID != "virtual:0" {
		t.Fatalf("first streaming screen wrong: %+v", screens[1])
	}
}

func TestDetectScreenLimit(t *testing.T) {
	cases := []struct {
		raw  string
		want bool
	}{
		{`{"ok":true,"screen_id":2}`, false},
		{`{"code":-1,"message":"screen allocation limit reached, max 3 screens"}`, true},
		{`{"error":"已达屏幕分配上限，无法添加第四块屏"}`, true},
		{`{"prompt":"add_screen: limit reached"}`, true},
		{`{"code":0,"data":{"added":true}}`, false},
	}
	for _, tc := range cases {
		got, reason := DetectScreenLimit(tc.raw)
		if got != tc.want {
			t.Fatalf("DetectScreenLimit(%q) = %v (%q), want %v", tc.raw, got, reason, tc.want)
		}
	}
}

func TestConnectStatusCommand(t *testing.T) {
	serial := "FAKE-T39-CONNECT-01"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("picostreamassistant", cli.CmdResult{Stdout: "com.picovr.picostreamassistant\n"}, nil)
	runner.StubContains("DisplayDeviceInfo{", cli.CmdResult{Stdout: connectDisplayFixture}, nil)

	app, out, _ := newXRTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	root.SetArgs([]string{"xr", "connect", "status", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("connect status exit=%d out=%s", code, out.String())
	}
	var env struct {
		OK   bool                 `json:"ok"`
		Data ConnectStatusResult  `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || !env.Data.SubscriberActive || env.Data.ScreenCount != 4 || env.Data.StreamingScreens != 3 {
		t.Fatalf("unexpected connect status: %+v", env.Data)
	}
}

func TestConnectActionsDryRunAndMapping(t *testing.T) {
	// Dry-run for every action: no subprocess calls, correct function mapping.
	cases := []struct {
		argv     []string
		fnSubstr string
	}{
		{[]string{"xr", "connect", "add-screen", "--dry-run", "--json"}, "pico_connect.add_screen"},
		{[]string{"xr", "connect", "minimize-screen", "--screen-id", "1", "--dry-run", "--json"}, "pico_connect.minimize_screen"},
		{[]string{"xr", "connect", "mouse-keyboard", "--enable", "true", "--dry-run", "--json"}, "pico_connect.toggle_mouse_keyboard_control"},
		{[]string{"xr", "connect", "mouse-keyboard", "--enable", "false", "--dry-run", "--json"}, "pico_connect.toggle_mouse_keyboard_control"},
		{[]string{"xr", "connect", "start", "--dry-run", "--json"}, "pico_connect.start_streaming"},
		{[]string{"xr", "connect", "desktop", "--dry-run", "--json"}, "pico_connect.desktop_streaming"},
		{[]string{"xr", "connect", "game", "--dry-run", "--json"}, "pico_connect.game_streaming"},
	}
	for _, tc := range cases {
		app, out, _ := newXRTestApp(cli.NewFakeRunner())
		root := cli.NewRootCommand(app)
		RegisterXRCommands(root, app)
		root.SetArgs(tc.argv)
		if code := cli.Execute(root, app); code != cli.ExitOK {
			t.Fatalf("%v exit=%d out=%s", tc.argv, code, out.String())
		}
		if !strings.Contains(out.String(), tc.fnSubstr) {
			t.Fatalf("%v output missing %s: %s", tc.argv, tc.fnSubstr, out.String())
		}
		if strings.Contains(out.String(), `"dry_run": true`) == false {
			t.Fatalf("%v expected dry_run flag in envelope", tc.argv)
		}
	}

	// Invalid --enable value -> validation exit 2.
	appBad, _, _ := newXRTestApp(cli.NewFakeRunner())
	rootBad := cli.NewRootCommand(appBad)
	RegisterXRCommands(rootBad, appBad)
	rootBad.SetArgs([]string{"xr", "connect", "mouse-keyboard", "--enable", "maybe", "--json"})
	if code := cli.Execute(rootBad, appBad); code != cli.ExitValidation {
		t.Fatalf("invalid enable expected exit 2, got %d", code)
	}
}

func TestConnectAddScreenLimitAndApply(t *testing.T) {
	// Limit response -> structured flag, exit 0 (the action itself succeeded;
	// the cap is a device-side business outcome).
	runnerLimit := cli.NewFakeRunner()
	runnerLimit.StubContains("pico_connect.add_screen", cli.CmdResult{
		Stdout: `{"code":-1,"message":"screen allocation limit reached (max 3)"}`,
	}, nil)
	appLimit, outLimit, _ := newXRTestApp(runnerLimit)
	rootLimit := cli.NewRootCommand(appLimit)
	RegisterXRCommands(rootLimit, appLimit)
	rootLimit.SetArgs([]string{"xr", "connect", "add-screen", "--json"})
	if code := cli.Execute(rootLimit, appLimit); code != cli.ExitOK {
		t.Fatalf("add-screen limit exit=%d out=%s", code, outLimit.String())
	}
	var limitEnv struct {
		Data ConnectActionResult `json:"data"`
	}
	if err := json.Unmarshal(outLimit.Bytes(), &limitEnv); err != nil {
		t.Fatal(err)
	}
	if !limitEnv.Data.ScreenLimitReached || limitEnv.Data.LimitReason == "" {
		t.Fatalf("expected screen limit detection: %+v", limitEnv.Data)
	}

	// Success response with params forwarded (mouse-keyboard enable=true).
	runnerOK := cli.NewFakeRunner()
	runnerOK.StubContains("toggle_mouse_keyboard_control", cli.CmdResult{Stdout: `{"enabled":true}`}, nil)
	appOK, outOK, _ := newXRTestApp(runnerOK)
	rootOK := cli.NewRootCommand(appOK)
	RegisterXRCommands(rootOK, appOK)
	rootOK.SetArgs([]string{"xr", "connect", "mouse-keyboard", "--enable", "true", "--json"})
	if code := cli.Execute(rootOK, appOK); code != cli.ExitOK {
		t.Fatalf("mouse-keyboard apply exit=%d out=%s", code, outOK.String())
	}
	foundParams := false
	for _, call := range runnerOK.Calls() {
		if call.Name != "pico-cli" {
			continue
		}
		for i, a := range call.Args {
			if a == "--params" && i+1 < len(call.Args) && strings.Contains(call.Args[i+1], `"enable":true`) {
				foundParams = true
			}
		}
	}
	if !foundParams {
		t.Fatalf("expected enable=true params call: %+v", runnerOK.Calls())
	}

	// Missing pico-cli -> ExitOffline (3).
	runnerMissing := cli.NewFakeRunner()
	runnerMissing.Binaries["pico-cli"] = ""
	appMiss, outMiss, _ := newXRTestApp(runnerMissing)
	rootMiss := cli.NewRootCommand(appMiss)
	RegisterXRCommands(rootMiss, appMiss)
	rootMiss.SetArgs([]string{"xr", "connect", "game", "--json"})
	if code := cli.Execute(rootMiss, appMiss); code != cli.ExitOffline {
		t.Fatalf("missing pico-cli expected exit 3, got %d: %s", code, outMiss.String())
	}
}

func TestConnectStopAlwaysBlocked(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, out, _ := newXRTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	// Even with --confirm/--yes the first-class stop refuses.
	root.SetArgs([]string{"xr", "connect", "stop", "--confirm", "--yes", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitConflict {
		t.Fatalf("connect stop expected ExitConflict (5), got %d: %s", code, out.String())
	}
	for _, call := range runner.Calls() {
		if call.Name == "pico-cli" {
			t.Fatalf("stop must never invoke pico-cli: %+v", runner.Calls())
		}
	}
	if !strings.Contains(out.String(), "PICO_CONNECT_STOP_BLOCKED") {
		t.Fatalf("expected block code in envelope: %s", out.String())
	}
}

func TestConnectAnnotationMatrix(t *testing.T) {
	app, _, _ := newXRTestApp(cli.NewFakeRunner())
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	readOnly := []string{"xr connect status"}
	mutating := []string{
		"xr connect add-screen", "xr connect minimize-screen", "xr connect mouse-keyboard",
		"xr connect start", "xr connect desktop", "xr connect game", "xr connect stop",
	}
	for _, p := range readOnly {
		c, _, err := root.Find(strings.Fields(p))
		if err != nil || c == nil {
			t.Fatalf("%s missing: %v", p, err)
		}
		if cli.IsMutating(c) {
			t.Fatalf("%s must be read-only", p)
		}
	}
	for _, p := range mutating {
		c, _, err := root.Find(strings.Fields(p))
		if err != nil || c == nil {
			t.Fatalf("%s missing: %v", p, err)
		}
		if !cli.IsMutating(c) {
			t.Fatalf("%s must be mutating", p)
		}
	}
}
