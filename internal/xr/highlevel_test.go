package xr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const hlStatusJSONFixture = `{
  "model": "B3110",
  "android_version": "16",
  "build_id": "OS6.3.0-20261120",
  "security_patch": "2026-11-05",
  "screen_off_timeout_ms": 600000,
  "battery": {"level": 87, "status": 2},
  "toggles": {"wifi": "on", "bluetooth": "off"}
}`

const hlStatusWrapperFixture = `{"code":0,"data":{"result":{"modelName":"Space Pro","androidVersion":"16","level":"72","batteryStatus":3,"screenOffTimeout":120000}}}`

const hlStatusShellFixture = `model=B3110-TEST
android=16
patch=2026-11-05
build=OS6.3.0-TEST
timeout=600000
  level: 87
  status: 2
`

func TestHLPlanBuilders(t *testing.T) {
	if got := hlSystemStatusArgs("FAKE-SERIAL-1"); len(got) != 7 || got[0] != "app-function" || got[2] != "status" || got[len(got)-1] != "FAKE-SERIAL-1" {
		t.Fatalf("system status args wrong: %v", got)
	}
	if got := hlTimeoutOffArgs(""); len(got) != 6 || got[2] != "timeout" || got[3] != "off" {
		t.Fatalf("timeout-off args wrong: %v", got)
	}
	if got := hlRecenterArgs("S"); len(got) != 7 || got[1] != "view" || got[2] != "recenter" {
		t.Fatalf("recenter args wrong: %v", got)
	}
	getArgs := hlClipboardGetArgs("")
	if !containsAll(getArgs, "system_control.query_clipboard_text") {
		t.Fatalf("clipboard get args wrong: %v", getArgs)
	}
	setArgs, err := hlClipboardSetArgs("hello 世界", "")
	if err != nil {
		t.Fatal(err)
	}
	if !containsAll(setArgs, "system_control.copy_text_to_clipboard") {
		t.Fatalf("clipboard set args wrong: %v", setArgs)
	}
	paramsIdx := indexOf(setArgs, "--params")
	if paramsIdx < 0 {
		t.Fatalf("missing --params in %v", setArgs)
	}
	var params map[string]string
	if err := json.Unmarshal([]byte(setArgs[paramsIdx+1]), &params); err != nil {
		t.Fatalf("params not JSON: %v (%s)", err, setArgs[paramsIdx+1])
	}
	if params["text"] != "hello 世界" {
		t.Fatalf("params text wrong: %+v", params)
	}
}

func TestParseSystemStatusJSONFixtures(t *testing.T) {
	res := ParseSystemStatusJSON(hlStatusJSONFixture)
	if res.Source != "pico-cli" || res.Model != "B3110" || res.AndroidVersion != "16" ||
		res.SecurityPatch != "2026-11-05" || res.ScreenOffTimeoutMs != 600000 ||
		res.BatteryLevel != 87 || res.BatteryStatus != "charging" {
		t.Fatalf("bare status parse wrong: %+v", res)
	}
	if res.Toggles["wifi"] != "on" || res.Toggles["bluetooth"] != "off" {
		t.Fatalf("toggles wrong: %+v", res.Toggles)
	}

	wrapped := ParseSystemStatusJSON(hlStatusWrapperFixture)
	if wrapped.Model != "Space Pro" || wrapped.AndroidVersion != "16" ||
		wrapped.BatteryLevel != 72 || wrapped.BatteryStatus != "discharging" ||
		wrapped.ScreenOffTimeoutMs != 120000 {
		t.Fatalf("wrapped status parse wrong: %+v", wrapped)
	}

	if got := ParseSystemStatusJSON("not json"); got.Model != "" || got.Source != "pico-cli" {
		t.Fatalf("non-JSON should yield empty pico result: %+v", got)
	}
}

func TestParseSystemStatusShellFixture(t *testing.T) {
	res := ParseSystemStatusShell(hlStatusShellFixture)
	if res.Source != "adb-shell" || res.Model != "B3110-TEST" || res.AndroidVersion != "16" ||
		res.SecurityPatch != "2026-11-05" || res.BuildID != "OS6.3.0-TEST" ||
		res.ScreenOffTimeoutMs != 600000 || res.BatteryLevel != 87 || res.BatteryStatus != "charging" {
		t.Fatalf("shell status parse wrong: %+v", res)
	}
}

func TestParseClipboardTextShapes(t *testing.T) {
	cases := map[string]string{
		`{"text":"copied value"}`:                          "copied value",
		`{"data":{"clipboard_text":"nested"}}`:             "nested",
		`{"result":{"content":"deep"}}`:                    "deep",
		`{"clipboardText":"camel"}`:                         "camel",
		`plain clipboard output`:                           "plain clipboard output",
		``:                                                  "",
		`{"text":""}`:                                       "",
	}
	for raw, want := range cases {
		if got := ParseClipboardText(raw); got != want {
			t.Fatalf("ParseClipboardText(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestParseAdbKeyCode(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want int
		ok   bool
	}{
		{"BACK", 4, true},
		{"back", 4, true},
		{"KEYCODE_HOME", 3, true},
		{"enter", 66, true},
		{"DPAD_CENTER", 23, true},
		{"187", 187, true},
		{"0", 0, true},
		{"", 0, false},
		{"notakey", 0, false},
		{"9999", 0, false},
	} {
		got, ok := ParseAdbKeyCode(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Fatalf("ParseAdbKeyCode(%q) = (%d,%v), want (%d,%v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestShellQuoteAndTapValidation(t *testing.T) {
	if got := ShellQuote("hello world"); got != "'hello world'" {
		t.Fatalf("ShellQuote spaces = %q", got)
	}
	if got := ShellQuote("a'b"); got != `'a'\''b'` {
		t.Fatalf("ShellQuote quote = %q", got)
	}
	if err := ValidateTapCoords(100, 200); err != nil {
		t.Fatalf("valid coords rejected: %v", err)
	}
	if err := ValidateTapCoords(-1, 0); err == nil {
		t.Fatal("negative coords must fail")
	}
	if err := ValidateTapCoords(0, 99999); err == nil {
		t.Fatal("out-of-range coords must fail")
	}
}

func TestHLSystemStatusCommandPicoAndFallback(t *testing.T) {
	serial := "FAKE-T38-STATUS-01"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	// pico-cli is in FakeRunner.Binaries but unmocked -> handler falls back
	// to the ADB bundle, which matches the dumpsys battery substring.
	runner.StubContains("dumpsys battery", cli.CmdResult{Stdout: hlStatusShellFixture}, nil)

	app, out, _ := newXRTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	root.SetArgs([]string{"xr", "system", "status", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("system status exit=%d out=%s", code, out.String())
	}
	var env struct {
		OK   bool                  `json:"ok"`
		Data HighLevelStatusResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || env.Data.Source != "adb-shell" || env.Data.Model != "B3110-TEST" || env.Data.BatteryLevel != 87 {
		t.Fatalf("unexpected fallback status: %+v", env.Data)
	}

	// Pico path succeeds when stubbed.
	runner2 := cli.NewFakeRunner()
	runner2.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner2.StubContains("app-function system status", cli.CmdResult{Stdout: hlStatusJSONFixture}, nil)
	app2, out2, _ := newXRTestApp(runner2)
	root2 := cli.NewRootCommand(app2)
	RegisterXRCommands(root2, app2)
	root2.SetArgs([]string{"xr", "system", "status", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("pico status exit=%d out=%s", code, out2.String())
	}
	var env2 struct {
		Data HighLevelStatusResult `json:"data"`
	}
	if err := json.Unmarshal(out2.Bytes(), &env2); err != nil {
		t.Fatal(err)
	}
	if env2.Data.Source != "pico-cli" || env2.Data.Model != "B3110" || env2.Data.Toggles["wifi"] != "on" {
		t.Fatalf("unexpected pico status: %+v", env2.Data)
	}
}

func TestHLTimeoutOffGateAndApply(t *testing.T) {
	// Dry run: plan only, zero subprocess calls.
	appDry, outDry, _ := newXRTestApp(cli.NewFakeRunner())
	rootDry := cli.NewRootCommand(appDry)
	RegisterXRCommands(rootDry, appDry)
	rootDry.SetArgs([]string{"xr", "system", "timeout-off", "--dry-run", "--json"})
	if code := cli.Execute(rootDry, appDry); code != cli.ExitOK {
		t.Fatalf("dry-run exit=%d out=%s", code, outDry.String())
	}
	var dryEnv struct {
		Data HighLevelActionResult `json:"data"`
	}
	if err := json.Unmarshal(outDry.Bytes(), &dryEnv); err != nil {
		t.Fatal(err)
	}
	if !dryEnv.Data.DryRun || !containsAll(dryEnv.Data.Command, "system", "timeout", "off") {
		t.Fatalf("unexpected dry-run plan: %+v", dryEnv.Data)
	}

	// Non-TTY without --confirm -> exit 4 and no pico invocation.
	runnerGate := cli.NewFakeRunner()
	appGate, outGate, _ := newXRTestApp(runnerGate)
	rootGate := cli.NewRootCommand(appGate)
	RegisterXRCommands(rootGate, appGate)
	rootGate.SetArgs([]string{"xr", "system", "timeout-off", "--json"})
	if code := cli.Execute(rootGate, appGate); code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected exit 4, got %d: %s", code, outGate.String())
	}
	for _, call := range runnerGate.Calls() {
		if call.Name == "pico-cli" {
			t.Fatalf("pico-cli must not run before confirmation: %+v", runnerGate.Calls())
		}
	}

	// Approved apply.
	runnerOK := cli.NewFakeRunner()
	runnerOK.StubContains("app-function system timeout off", cli.CmdResult{Stdout: `{"ok":true}`}, nil)
	appOK, outOK, _ := newXRTestApp(runnerOK)
	rootOK := cli.NewRootCommand(appOK)
	RegisterXRCommands(rootOK, appOK)
	rootOK.SetArgs([]string{"xr", "system", "timeout-off", "--confirm", "--json"})
	if code := cli.Execute(rootOK, appOK); code != cli.ExitOK {
		t.Fatalf("approved timeout-off exit=%d out=%s", code, outOK.String())
	}
	var okEnv struct {
		Data HighLevelActionResult `json:"data"`
	}
	if err := json.Unmarshal(outOK.Bytes(), &okEnv); err != nil {
		t.Fatal(err)
	}
	if !okEnv.Data.Output.(map[string]any)["ok"].(bool) {
		t.Fatalf("expected parsed output, got %+v", okEnv.Data)
	}
	found := false
	for _, call := range runnerOK.Calls() {
		if call.Name == "pico-cli" && containsAll(call.Args, "system", "timeout", "off") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected pico timeout-off call: %+v", runnerOK.Calls())
	}
}

func TestHLRecenterAndClipboardCommands(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubContains("app-function view recenter", cli.CmdResult{Stdout: `{"recentered":true}`}, nil)
	runner.StubContains("query_clipboard_text", cli.CmdResult{Stdout: `{"text":"clipboard-fixture"}`}, nil)
	runner.StubContains("copy_text_to_clipboard", cli.CmdResult{Stdout: `{"copied":true}`}, nil)

	// recenter dry-run then apply.
	appDry, outDry, _ := newXRTestApp(runner)
	rootDry := cli.NewRootCommand(appDry)
	RegisterXRCommands(rootDry, appDry)
	rootDry.SetArgs([]string{"xr", "view", "recenter", "--dry-run", "--json"})
	if code := cli.Execute(rootDry, appDry); code != cli.ExitOK || !strings.Contains(outDry.String(), `"dry_run": true`) {
		t.Fatalf("recenter dry-run failed: code? out=%s", outDry.String())
	}
	appRec, outRec, _ := newXRTestApp(runner)
	rootRec := cli.NewRootCommand(appRec)
	RegisterXRCommands(rootRec, appRec)
	rootRec.SetArgs([]string{"xr", "view", "recenter", "--json"})
	if code := cli.Execute(rootRec, appRec); code != cli.ExitOK {
		t.Fatalf("recenter exit=%d out=%s", code, outRec.String())
	}

	// clipboard get.
	appGet, outGet, _ := newXRTestApp(runner)
	rootGet := cli.NewRootCommand(appGet)
	RegisterXRCommands(rootGet, appGet)
	rootGet.SetArgs([]string{"xr", "clipboard", "get", "--json"})
	if code := cli.Execute(rootGet, appGet); code != cli.ExitOK {
		t.Fatalf("clipboard get exit=%d out=%s", code, outGet.String())
	}
	var getEnv struct {
		Data ClipboardResult `json:"data"`
	}
	if err := json.Unmarshal(outGet.Bytes(), &getEnv); err != nil {
		t.Fatal(err)
	}
	if getEnv.Data.Text != "clipboard-fixture" || getEnv.Data.Chars != len("clipboard-fixture") {
		t.Fatalf("clipboard get wrong: %+v", getEnv.Data)
	}

	// clipboard set empty -> validation exit 2.
	appEmpty, _, _ := newXRTestApp(runner)
	rootEmpty := cli.NewRootCommand(appEmpty)
	RegisterXRCommands(rootEmpty, appEmpty)
	rootEmpty.SetArgs([]string{"xr", "clipboard", "set", "--text", "  ", "--json"})
	if code := cli.Execute(rootEmpty, appEmpty); code != cli.ExitValidation {
		t.Fatalf("empty clipboard text expected exit 2, got %d", code)
	}

	// clipboard set apply records the params.
	appSet, outSet, _ := newXRTestApp(runner)
	rootSet := cli.NewRootCommand(appSet)
	RegisterXRCommands(rootSet, appSet)
	rootSet.SetArgs([]string{"xr", "clipboard", "set", "--text", "note-123", "--json"})
	if code := cli.Execute(rootSet, appSet); code != cli.ExitOK {
		t.Fatalf("clipboard set exit=%d out=%s", code, outSet.String())
	}
	foundParams := false
	for _, call := range runner.Calls() {
		if call.Name != "pico-cli" {
			continue
		}
		for i, a := range call.Args {
			if a == "--params" && i+1 < len(call.Args) && strings.Contains(call.Args[i+1], "note-123") {
				foundParams = true
			}
		}
	}
	if !foundParams {
		t.Fatalf("clipboard set params not recorded: %+v", runner.Calls())
	}
}

func TestHLScreenshotAndInputCommands(t *testing.T) {
	serial := "FAKE-T38-INPUT-01"
	pngBytes := []byte("\x89PNG\r\n\x1a\nFAKEPNGDATA")
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("exec-out screencap", cli.CmdResult{Stdout: string(pngBytes)}, nil)
	runner.StubContains("input keyevent", cli.CmdResult{}, nil)
	runner.StubContains("input text", cli.CmdResult{}, nil)
	runner.StubContains("input tap", cli.CmdResult{}, nil)

	// screenshot writes the captured bytes to the requested path.
	shotPath := filepath.Join(t.TempDir(), "shot.png")
	appShot, outShot, _ := newXRTestApp(runner)
	rootShot := cli.NewRootCommand(appShot)
	RegisterXRCommands(rootShot, appShot)
	rootShot.SetArgs([]string{"xr", "screenshot", "--out", shotPath, "--json"})
	if code := cli.Execute(rootShot, appShot); code != cli.ExitOK {
		t.Fatalf("screenshot exit=%d out=%s", code, outShot.String())
	}
	var shotEnv struct {
		Data ScreenshotResult `json:"data"`
	}
	if err := json.Unmarshal(outShot.Bytes(), &shotEnv); err != nil {
		t.Fatal(err)
	}
	if shotEnv.Data.Bytes != int64(len(pngBytes)) {
		t.Fatalf("screenshot bytes = %d want %d", shotEnv.Data.Bytes, len(pngBytes))
	}
	gotBytes, err := os.ReadFile(shotPath)
	if err != nil || string(gotBytes) != string(pngBytes) {
		t.Fatalf("screenshot file mismatch: %v", err)
	}

	// input key BACK -> keyevent 4 applied.
	appKey, outKey, _ := newXRTestApp(runner)
	rootKey := cli.NewRootCommand(appKey)
	RegisterXRCommands(rootKey, appKey)
	rootKey.SetArgs([]string{"xr", "input", "key", "BACK", "--json"})
	if code := cli.Execute(rootKey, appKey); code != cli.ExitOK {
		t.Fatalf("input key exit=%d out=%s", code, outKey.String())
	}
	keyCalled := false
	for _, call := range runner.Calls() {
		if strings.Contains(call.CommandLine(), "input keyevent 4") {
			keyCalled = true
		}
	}
	if !keyCalled {
		t.Fatalf("expected keyevent 4 call: %+v", runner.Calls())
	}

	// invalid key name -> validation exit 2.
	appBadKey, _, _ := newXRTestApp(runner)
	rootBadKey := cli.NewRootCommand(appBadKey)
	RegisterXRCommands(rootBadKey, appBadKey)
	rootBadKey.SetArgs([]string{"xr", "input", "key", "NOPE", "--json"})
	if code := cli.Execute(rootBadKey, appBadKey); code != cli.ExitValidation {
		t.Fatalf("invalid key expected exit 2, got %d", code)
	}

	// input text with spaces is shell-quoted.
	appText, outText, _ := newXRTestApp(runner)
	rootText := cli.NewRootCommand(appText)
	RegisterXRCommands(rootText, appText)
	rootText.SetArgs([]string{"xr", "input", "text", "hello world", "--dry-run", "--json"})
	if code := cli.Execute(rootText, appText); code != cli.ExitOK {
		t.Fatalf("input text dry-run exit=%d out=%s", code, outText.String())
	}
	if !strings.Contains(outText.String(), `input text 'hello world'`) {
		t.Fatalf("expected shell-quoted text command in %s", outText.String())
	}

	// input tap dry-run and applied.
	appTapDry, outTapDry, _ := newXRTestApp(runner)
	rootTapDry := cli.NewRootCommand(appTapDry)
	RegisterXRCommands(rootTapDry, appTapDry)
	rootTapDry.SetArgs([]string{"xr", "input", "tap", "--x", "100", "--y", "200", "--dry-run", "--json"})
	if code := cli.Execute(rootTapDry, appTapDry); code != cli.ExitOK || !strings.Contains(outTapDry.String(), "input tap 100 200") {
		t.Fatalf("tap dry-run wrong: code? out=%s", outTapDry.String())
	}
	appTap, outTap, _ := newXRTestApp(runner)
	rootTap := cli.NewRootCommand(appTap)
	RegisterXRCommands(rootTap, appTap)
	rootTap.SetArgs([]string{"xr", "input", "tap", "--x", "100", "--y", "200", "--json"})
	if code := cli.Execute(rootTap, appTap); code != cli.ExitOK {
		t.Fatalf("tap apply exit=%d out=%s", code, outTap.String())
	}

	// tap missing required coords -> usage/validation exit 2.
	appTapMissing, _, _ := newXRTestApp(runner)
	rootTapMissing := cli.NewRootCommand(appTapMissing)
	RegisterXRCommands(rootTapMissing, appTapMissing)
	rootTapMissing.SetArgs([]string{"xr", "input", "tap", "--json"})
	if code := cli.Execute(rootTapMissing, appTapMissing); code != cli.ExitValidation {
		t.Fatalf("tap missing coords expected exit 2, got %d", code)
	}
}

func TestT38AnnotationMatrix(t *testing.T) {
	app, _, _ := newXRTestApp(cli.NewFakeRunner())
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)

	readOnly := []string{
		"xr system status",
		"xr screenshot",
		"xr clipboard get",
	}
	mutating := []string{
		"xr system timeout-off",
		"xr view recenter",
		"xr clipboard set",
		"xr input text",
		"xr input key",
		"xr input tap",
		// Legacy mixed-action leaves reclassified fail-closed.
		"xr interact",
		"xr spatialml",
		"xr emulator",
		"xr capture-shot",
	}
	for _, path := range readOnly {
		c, _, err := root.Find(strings.Fields(path))
		if err != nil || c == nil {
			t.Fatalf("command %s missing: %v", path, err)
		}
		if cli.IsMutating(c) {
			t.Fatalf("%s must be annotated read-only", path)
		}
	}
	for _, path := range mutating {
		c, _, err := root.Find(strings.Fields(path))
		if err != nil || c == nil {
			t.Fatalf("command %s missing: %v", path, err)
		}
		if !cli.IsMutating(c) {
			t.Fatalf("%s must be annotated mutating (MCP readonly gate)", path)
		}
	}
}

func containsAll(haystack []string, needles ...string) bool {
	joined := strings.Join(haystack, "\x00")
	for _, n := range needles {
		if !strings.Contains(joined, n) {
			return false
		}
	}
	return true
}

func indexOf(xs []string, want string) int {
	for i, x := range xs {
		if x == want {
			return i
		}
	}
	return -1
}
