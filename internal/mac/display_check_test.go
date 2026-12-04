package mac

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func displayFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("testdata/displays_" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func runDisplayCheck(t *testing.T, runner *cli.FakeRunner, platform string, args ...string) (string, int) {
	t.Helper()
	app, out, errOut := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(root, app, Hooks{GOOS: platform})
	cmd, _, err := root.Find([]string{"mac", "display-check"})
	if err != nil || cmd.Name() != "display-check" || cli.IsMutating(cmd) || !cli.IsMCPExposed(cmd) {
		t.Fatal("display-check missing from the read-only Mac command group")
	}
	root.SetArgs(append([]string{"mac", "display-check"}, args...))
	code := cli.Execute(root, app)
	return out.String() + errOut.String(), code
}

func displayResult(t *testing.T, runner *cli.FakeRunner, platform string, args ...string) displayReport {
	t.Helper()
	out, code := runDisplayCheck(t, runner, platform, append(args, "--json")...)
	var env struct {
		OK      bool          `json:"ok"`
		Command string        `json:"command"`
		Data    displayReport `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil || code != 0 || !env.OK || env.Command != "mac display-check" || !env.Data.ReadOnly {
		t.Fatalf("invalid envelope (exit %d): %s", code, out)
	}
	if strings.Contains(out, "203.0.113.7") || strings.Contains(out, "fixture-serial-omitted") {
		t.Fatal("display identity leaked into the report")
	}
	return env.Data
}

func TestDisplayCheckPhysicalAndVirtualModes(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("/usr/sbin/system_profiler SPDisplaysDataType -json", cli.CmdResult{Stdout: displayFixture(t, "profiler")}, nil)
	runner.StubContains("/usr/bin/osascript -l JavaScript", cli.CmdResult{Stdout: displayFixture(t, "graphics")}, nil)
	report := displayResult(t, runner, "darwin", "--no-redact")
	if report.Status != "ok" || len(report.Displays) != 3 {
		t.Fatalf("unexpected inventory: %+v", report)
	}
	main := report.Displays[0]
	if !main.Main || main.Kind != "likely_physical" || main.Pixels != (displaySize{3840, 2160}) || main.LooksLike != (displaySize{1920, 1080}) || main.RefreshHz != 30 {
		t.Fatalf("physical display: %+v", main)
	}
	if !slices.Equal(main.HzAtCurrentPixels, []float64{25, 30}) || !slices.Equal(main.FasterAtLowerSizes, []displayMode{
		{Pixels: displaySize{2560, 1440}, Hz: 60}, {Pixels: displaySize{1920, 1080}, Hz: 120},
	}) {
		t.Fatalf("incorrect capabilities at a given pixel size: %+v", main)
	}
	for _, virtual := range report.Displays[1:] {
		if virtual.Kind != "pico_virtual" || virtual.RefreshHz != 90 || !slices.Equal(virtual.HzAtCurrentPixels, []float64{90}) || len(virtual.FasterAtLowerSizes) != 0 {
			t.Fatalf("virtual display: %+v", virtual)
		}
	}
	calls := runner.Calls()
	if len(calls) != 2 || !slices.Equal(calls[1].Args[4:], []string{"26", "16", "17"}) {
		t.Fatal("expected one CoreGraphics query pinned to the online display IDs")
	}
	out, code := runDisplayCheck(t, runner, "darwin")
	for _, text := range []string{"25, 30", "2560x1440 @ 60 Hz", "1920x1080 @ 120 Hz", "PICO virtual", "headset presentation FPS"} {
		if code != 0 || !strings.Contains(out, text) {
			t.Fatalf("missing %q in human report: %s", text, out)
		}
	}
	if strings.Contains(out, "203.0.113.7") {
		t.Fatal("human report exposed a user-assigned display name")
	}
}

func TestDisplayCheckProfilerFallback(t *testing.T) {
	const profiler = `{"SPDisplaysDataType":[{"spdisplays_ndrvs":[
		{"_name":"Fixture", "_spdisplays_displayID":"ff", "spdisplays_connection_type":"spdisplays_hdmi",
		"spdisplays_pixelresolution":"3840 × 2160", "spdisplays_resolution":"1920 x 1080 @ 59,94 Hz"},
		{"spdisplays_connection_type":"spdisplays_airplay", "spdisplays_resolution":"1280 x 720 @ 48–120 Hz"}
	]}]}`
	runner := cli.NewFakeRunner()
	runner.StubContains("system_profiler", cli.CmdResult{Stdout: profiler}, nil)
	runner.StubContains("osascript", cli.CmdResult{}, errors.New("unavailable"))
	report := displayResult(t, runner, "darwin")
	first, second := report.Displays[0], report.Displays[1]
	if report.Status != "partial" || first.Kind != "physical" || first.Pixels != (displaySize{3840, 2160}) || first.RefreshHz != 59.94 || first.ModeListAvailable || len(first.HzAtCurrentPixels) != 0 {
		t.Fatalf("fallback invented or dropped a capability: %+v", report)
	}
	if second.Kind != "other_virtual" || second.Pixels.valid() || second.RefreshHz != 0 {
		t.Fatalf("guessed a physical size or a variable refresh: %+v", second)
	}
}

func TestDisplayCheckRefreshFallbackStaysOnSameMode(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubContains("system_profiler", cli.CmdResult{Stdout: displayFixture(t, "profiler")}, nil)
	runner.StubContains("osascript", cli.CmdResult{Stdout: `[
		{"id":26, "pixels":[3840,2160], "looks_like":[1920,1080], "hz":0},
		{"id":16, "pixels":[2560,1440], "looks_like":[1280,720], "hz":0}
	]`}, nil)
	report := displayResult(t, runner, "darwin")
	same, changed := report.Displays[0], report.Displays[1]
	if same.RefreshHz != 30 || changed.Pixels != (displaySize{2560, 1440}) || changed.RefreshHz != 0 {
		t.Fatalf("stale rate after a mode change: %+v", report)
	}
}

func TestDisplayCheckNoProbeAndNoDisplays(t *testing.T) {
	// T17: non-darwin hosts are rejected by the mac group PersistentPreRun
	// guard with the stable MACOS_ONLY envelope before this command runs;
	// that contract is pinned in platform_test.go for windows/linux. The
	// in-command "unavailable" branch below remains as a defensive fallback
	// for direct RunE callers.
	for _, tc := range []struct {
		platform, status string
		flags            []string
	}{
		{"darwin", "dry_run", []string{"--dry-run"}},
	} {
		runner := cli.NewFakeRunner()
		if report := displayResult(t, runner, tc.platform, tc.flags...); report.Status != tc.status || len(runner.Calls()) != 0 {
			t.Fatalf("%s: status=%s, calls=%d", tc.platform, report.Status, len(runner.Calls()))
		}
	}
	runner := cli.NewFakeRunner()
	runner.StubContains("system_profiler", cli.CmdResult{Stdout: `{"SPDisplaysDataType":[]}`}, nil)
	if report := displayResult(t, runner, "darwin"); report.Status != "no_displays" || len(runner.Calls()) != 1 {
		t.Fatalf("empty inventory: %+v", report)
	}
	broken := cli.NewFakeRunner()
	broken.StubContains("system_profiler", cli.CmdResult{Stdout: `{}`}, nil)
	if out, code := runDisplayCheck(t, broken, "darwin", "--json"); code == 0 || !strings.Contains(out, "DISPLAY_PROFILE_INVALID") {
		t.Fatalf("malformed inventory treated as headless: %s", out)
	}
}

func TestDisplayModesPreferSameSizeAndPreserveUnknown(t *testing.T) {
	d := checkedDisplay{Pixels: displaySize{3840, 2160}, RefreshHz: 30}
	d.summarizeModes([]displayMode{
		{Pixels: d.Pixels, Hz: 59.940059}, {Pixels: displaySize{2560, 1440}, Hz: 60},
		{Pixels: displaySize{1920, 1080}, Hz: 119.88},
	})
	if !slices.Equal(d.HzAtCurrentPixels, []float64{59.94}) || !slices.Equal(d.FasterAtLowerSizes, []displayMode{{Pixels: displaySize{1920, 1080}, Hz: 119.88}}) {
		t.Fatalf("unnecessary downscale or lost fractional rate: %+v", d)
	}
	adaptive := checkedDisplay{Pixels: d.Pixels}
	adaptive.summarizeModes([]displayMode{{Pixels: d.Pixels}, {Pixels: displaySize{1920, 1080}, Hz: 120}})
	if len(adaptive.FasterAtLowerSizes) != 0 || len(adaptive.HzAtCurrentPixels) != 0 {
		t.Fatal("zero mode rate reported as a measured refresh")
	}
}
