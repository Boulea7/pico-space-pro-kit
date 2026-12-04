package xr

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestWakeShot(t *testing.T) {
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewGray(image.Rect(0, 0, 24, 12))); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, power, window, payload, size string
		code                               int
	}{
		{"valid", "Awake", "", img.String(), "24x12", 0},
		{"asleep", "Asleep", "", img.String(), "", 5},
		{"secure", "Awake", "mCurrentFocus=Window{aa u0 A}\nWindow #0 Window{aa u0 A}:\n fl=SECURE", img.String(), "", 5},
		{"text", "Awake", "", "Failed to take take screenshot. Capturing failed.", "", 1},
		{"truncated", "Awake", "", img.String()[:img.Len()-10], "", 1},
		{"dimensions", "Awake", "", img.String(), "16x8", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := cli.NewFakeRunner()
			r.StubContains("devices -l", cli.CmdResult{Stdout: "fixture device"}, nil)
			r.StubContains("KEYCODE_WAKEUP", cli.CmdResult{}, nil)
			r.StubContains("dumpsys power", cli.CmdResult{Stdout: "mWakefulness=" + tc.power}, nil)
			r.StubContains("dumpsys window", cli.CmdResult{Stdout: tc.window}, nil)
			r.StubContains("screencap", cli.CmdResult{Stdout: tc.payload}, nil)
			dst := filepath.Join(t.TempDir(), "shot.png")
			if err := os.WriteFile(dst, []byte("previous"), 0600); err != nil {
				t.Fatal(err)
			}
			app, out, _ := newXRTestApp(r)
			root := cli.NewRootCommand(app)
			RegisterXRCommands(root, app)
			root.SetArgs([]string{"xr", "wake-shot", "--json", "--confirm", "--size", tc.size, "--out", dst})
			if code := cli.Execute(root, app); code != tc.code {
				t.Fatalf("exit %d: %s", code, out)
			}
			raw, err := os.ReadFile(dst)
			if err != nil {
				t.Fatal(err)
			}
			if tc.code != 0 && string(raw) != "previous" {
				t.Fatal("failed capture replaced previous file")
			}
			if tc.code == 0 && !bytes.Equal(raw, img.Bytes()) {
				t.Fatal("PNG changed")
			}
		})
	}
}

func TestSoakMarkdownGate(t *testing.T) {
	start := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	temp := 32.1
	checked := true
	src := SoakTestResult{Package: "dev.test.app", Passed: true, PIDStable: true, DurationSec: 1800, IntervalSec: 30}
	for i := 0; i <= 60; i++ {
		src.Samples = append(src.Samples, SoakSample{Timestamp: start.Add(time.Duration(i) * 30 * time.Second).Format(time.RFC3339), PID: "123", Alive: true, TotalPSSKB: int64(1000 + i), BatteryC: &temp, EventsChecked: &checked})
	}
	for _, mode := range []string{"pass", "short", "crash", "anr", "legacy", "gap", "planned", "bad-date"} {
		t.Run(mode, func(t *testing.T) {
			r := src
			r.Samples = append([]SoakSample(nil), src.Samples...)
			switch mode {
			case "short":
				r.Samples = r.Samples[:60]
			case "crash":
				r.Samples[3].FatalHits = 1
			case "anr":
				r.Samples[3].ANRHits = 1
			case "legacy":
				r.Samples[0].EventsChecked = nil
				r.Samples[0].BatteryC = nil
			case "gap":
				r.Samples = append(r.Samples[:1], r.Samples[15:]...)
			case "planned":
				r.DryRun = true
			case "bad-date":
				r.Samples[3].Timestamp = "bad"
			}
			raw, err := json.Marshal(buildSoakReport(r, SoakCriteria{}, nil, "pass"))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "soak.json")
			if err = os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
			app, out, _ := newXRTestApp(cli.NewFakeRunner())
			root := cli.NewRootCommand(app)
			RegisterXRCommands(root, app)
			root.SetArgs([]string{"xr", "soak-report", path, "--json"})
			code := cli.Execute(root, app)
			if mode == "bad-date" {
				if code != 2 {
					t.Fatal(code)
				}
				return
			}
			var e struct{ Data soakMarkdown }
			if err = json.Unmarshal(out.Bytes(), &e); err != nil {
				t.Fatal(err)
			}
			if code != 0 || e.Data.Gate != (mode == "pass") || !strings.Contains(e.Data.Markdown, "32.1") || !strings.Contains(e.Data.Markdown, "PSS") {
				t.Fatal(out)
			}
		})
	}
}
