package xr

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const displayFixture = `DisplayDeviceInfo{"Built-in Screen": uniqueId="local:0", 3840 x 2160, state ON, type INTERNAL, modeId=2, supportedModes=[DisplayMode{id=0, width=3840, height=2160, refreshRate=72.0}, DisplayMode{id=1, width=3840, height=2160, refreshRate=75.0}, DisplayMode{id=2, width=3840, height=2160, refreshRate=90.0}, DisplayMode{id=3, width=3840, height=2160, refreshRate=120.0}]}
`

const surfaceFlingerFixture = `Device supports wide color: 1
mSupportedHdrTypes=[1,2,3]
Display 0 HWC layers:
  3840x2160@90.000004 fps
`

func TestParseDisplayModesFixture(t *testing.T) {
	modes := ParseDisplayModes(displayFixture + "\n" + surfaceFlingerFixture)
	// Four DisplayMode blocks; the loose 3840x2160@90.000004 token collapses
	// into the id=2 90Hz mode via the rounded dedup key.
	if len(modes) != 4 {
		t.Fatalf("expected 4 deduped modes, got %d: %+v", len(modes), modes)
	}
	byID := map[int]DisplayMode{}
	for _, m := range modes {
		byID[m.ID] = m
	}
	if byID[2].RefreshHz != 90 || byID[2].Width != 3840 || byID[2].Height != 2160 {
		t.Fatalf("mode id=2 wrong: %+v", byID[2])
	}
	rates := SummarizeRefreshRates(modes)
	rateParts := make([]string, len(rates))
	for i, r := range rates {
		rateParts[i] = strconv.FormatFloat(r, 'f', -1, 64)
	}
	if got := strings.Join(rateParts, ","); got != "72,75,90,120" {
		t.Fatalf("refresh rates = %v", rates)
	}
	hdr := ParseHDRTypes(displayFixture + surfaceFlingerFixture)
	if strings.Join(hdr, "|") != "Dolby Vision|HDR10|HLG" {
		t.Fatalf("HDR parse wrong: %v", hdr)
	}
	if !reWideColor.MatchString(surfaceFlingerFixture) {
		t.Fatal("wide color should be detected")
	}
	if cur := ParseCurrentModeID(displayFixture); cur != 2 {
		t.Fatalf("current mode id = %d, want 2", cur)
	}

	// 19 distinct generated rates all parse and summarize.
	var sb strings.Builder
	sb.WriteString("supportedModes=[")
	for i := 0; i < 19; i++ {
		if i > 0 {
			sb.WriteString(", ")
		}
		hz := 60 + i*5
		sb.WriteString("DisplayMode{id=" + strconv.Itoa(i) + ", width=1920, height=1080, refreshRate=" + strconv.Itoa(hz) + ".0}")
	}
	sb.WriteString("]")
	generated := ParseDisplayModes(sb.String())
	if len(generated) != 19 {
		t.Fatalf("expected 19 generated modes, got %d", len(generated))
	}
	if len(SummarizeRefreshRates(generated)) != 19 {
		t.Fatal("expected 19 distinct refresh rates")
	}
}

func TestFindMatchingModeTolerance(t *testing.T) {
	modes := ParseDisplayModes(displayFixture)
	m := FindMatchingMode(modes, 90.000004, 0, 0)
	if m == nil || m.ID != 2 {
		t.Fatalf("tolerance match should find id=2 for 90.000004: %+v", m)
	}
	if m = FindMatchingMode(modes, 144, 0, 0); m != nil {
		t.Fatalf("144Hz should not match any fixture mode: %+v", m)
	}
	if m = FindMatchingMode(modes, 90, 1920, 1080); m != nil {
		t.Fatal("dimension mismatch should filter out 3840x2160 modes")
	}
}

func TestXRDisplayStatusCommand(t *testing.T) {
	serial := "PB" + "3110" + "XRDISP001"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("dumpsys display", cli.CmdResult{Stdout: displayFixture}, nil)
	runner.StubContains("dumpsys SurfaceFlinger", cli.CmdResult{Stdout: surfaceFlingerFixture}, nil)

	app, out, _ := newXRTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	root.SetArgs([]string{"xr", "display", "status", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("display status exit=%d out=%s", code, out.String())
	}
	var env struct {
		OK   bool                `json:"ok"`
		Data DisplayStatusResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || len(env.Data.Modes) != 4 || env.Data.Current == nil || env.Data.Current.ID != 2 {
		t.Fatalf("unexpected display status: %+v", env.Data)
	}
	if !env.Data.WideColor || len(env.Data.HDRTypes) != 3 {
		t.Fatalf("hdr/wide-color wrong: %+v", env.Data)
	}
}

func TestXRDisplaySetDryRunGateAndApply(t *testing.T) {
	// Dry-run: no device resolution or subprocess.
	appDry, outDry, _ := newXRTestApp(cli.NewFakeRunner())
	rootDry := cli.NewRootCommand(appDry)
	RegisterXRCommands(rootDry, appDry)
	rootDry.SetArgs([]string{"xr", "display", "set", "--refresh", "90", "--dry-run", "--json"})
	if code := cli.Execute(rootDry, appDry); code != cli.ExitOK {
		t.Fatalf("dry-run exit=%d out=%s", code, outDry.String())
	}
	var dryEnv struct {
		Data DisplaySetResult `json:"data"`
	}
	if err := json.Unmarshal(outDry.Bytes(), &dryEnv); err != nil {
		t.Fatal(err)
	}
	if !dryEnv.Data.DryRun || len(dryEnv.Data.Commands) != 2 ||
		!strings.Contains(dryEnv.Data.Commands[0], "settings put system peak_refresh_rate 90") {
		t.Fatalf("unexpected dry-run result: %+v", dryEnv.Data)
	}

	// Gate: parsed modes validate, but non-TTY without --confirm -> exit 4
	// and no settings write.
	serial := "PB" + "3110" + "XRDISP002"
	runnerGate := cli.NewFakeRunner()
	runnerGate.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runnerGate.StubContains("dumpsys display", cli.CmdResult{Stdout: displayFixture}, nil)
	appGate, outGate, _ := newXRTestApp(runnerGate)
	rootGate := cli.NewRootCommand(appGate)
	RegisterXRCommands(rootGate, appGate)
	rootGate.SetArgs([]string{"xr", "display", "set", "--refresh", "90", "--json"})
	if code := cli.Execute(rootGate, appGate); code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected ExitAuthOrConfirm (4), got %d: %s", code, outGate.String())
	}
	for _, call := range runnerGate.Calls() {
		if strings.Contains(call.CommandLine(), "settings put") {
			t.Fatalf("settings write must not happen before confirmation: %+v", runnerGate.Calls())
		}
	}

	// Invalid rate not in parsed modes -> ExitValidation (2) before the gate.
	appBad, outBad, _ := newXRTestApp(runnerGate)
	rootBad := cli.NewRootCommand(appBad)
	RegisterXRCommands(rootBad, appBad)
	rootBad.SetArgs([]string{"xr", "display", "set", "--refresh", "144", "--json"})
	if code := cli.Execute(rootBad, appBad); code != cli.ExitValidation || !strings.Contains(outBad.String(), "INVALID_REFRESH_RATE") {
		t.Fatalf("expected INVALID_REFRESH_RATE exit 2, code=%d out=%s", code, outBad.String())
	}

	// Approved apply with faked settings put/get readback.
	runnerOK := cli.NewFakeRunner()
	runnerOK.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runnerOK.StubContains("dumpsys display", cli.CmdResult{Stdout: displayFixture}, nil)
	runnerOK.StubContains("settings put system peak_refresh_rate", cli.CmdResult{}, nil)
	runnerOK.StubContains("settings get system peak_refresh_rate", cli.CmdResult{Stdout: "90"}, nil)
	appOK, outOK, _ := newXRTestApp(runnerOK)
	rootOK := cli.NewRootCommand(appOK)
	RegisterXRCommands(rootOK, appOK)
	rootOK.SetArgs([]string{"xr", "display", "set", "--refresh", "90", "--confirm", "--json"})
	if code := cli.Execute(rootOK, appOK); code != cli.ExitOK {
		t.Fatalf("approved set exit=%d out=%s", code, outOK.String())
	}
	var okEnv struct {
		Data DisplaySetResult `json:"data"`
	}
	if err := json.Unmarshal(outOK.Bytes(), &okEnv); err != nil {
		t.Fatal(err)
	}
	if !okEnv.Data.Applied || okEnv.Data.Readback != "90" || okEnv.Data.MatchedMode == nil || okEnv.Data.MatchedMode.ID != 2 {
		t.Fatalf("unexpected apply result: %+v", okEnv.Data)
	}
	foundPut := false
	for _, call := range runnerOK.Calls() {
		if strings.Contains(call.CommandLine(), "settings put system peak_refresh_rate 90") {
			foundPut = true
		}
	}
	if !foundPut {
		t.Fatalf("expected settings put call, got %+v", runnerOK.Calls())
	}
}

func TestXRDisplayCommandAnnotations(t *testing.T) {
	app, _, _ := newXRTestApp(cli.NewFakeRunner())
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	statusCmd, _, err := root.Find([]string{"xr", "display", "status"})
	if err != nil || statusCmd == nil {
		t.Fatalf("display status missing: %v", err)
	}
	setCmd, _, err := root.Find([]string{"xr", "display", "set"})
	if err != nil || setCmd == nil {
		t.Fatalf("display set missing: %v", err)
	}
	if cli.IsMutating(statusCmd) {
		t.Fatal("display status must be read-only")
	}
	if !cli.IsMutating(setCmd) {
		t.Fatal("display set must be mutating")
	}
}
