package cast

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newTestApp(runner *cli.FakeRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var out, errOut bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &out,
		ErrOut:      &errOut,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "test",
	}
	return app, &out, &errOut
}

func TestFLVStartUSBAnd24GHzWarning(t *testing.T) {
	woke := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/api/cast_initiative" {
			woke = true
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"code":0,"message":"success"}`)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	u, _ := url.Parse(srv.URL)
	port, _ := strconv.Atoi(u.Port())

	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\nTESTDEV001             device usb:1-1 product:B3110 model:SpacePro\n",
	}, nil)
	runner.StubContains("ip -4 -o addr show wlan0", cli.CmdResult{Stdout: "203.0.113.42\n"}, nil)
	runner.StubContains("cmd wifi status", cli.CmdResult{
		Stdout: "Wifi is connected to \"LabNet\"\nFrequency: 2437 MHz\nLink speed: 258 Mbps\nRSSI: -52\n",
	}, nil)
	runner.StubContains("forward --list", cli.CmdResult{Stdout: ""}, nil)
	runner.StubContains("forward tcp:", cli.CmdResult{Stdout: ""}, nil)

	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterCastCommandsWithHooks(root, app, Hooks{HTTPClient: srv.Client()})
	root.SetArgs([]string{"cast", "flv-start", "--transport", "usb", "--local-port", strconv.Itoa(port), "--json"})

	code := cli.Execute(root, app)
	if code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; stdout=%s", code, out.String())
	}
	if !woke {
		t.Fatalf("expected POST /api/cast_initiative to be called")
	}

	var env struct {
		OK   bool           `json:"ok"`
		Data FLVStartResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	if !env.OK || !env.Data.ForwardActive {
		t.Fatalf("expected forward_active=true, got %+v", env.Data)
	}
	if !strings.Contains(env.Data.FLVURL, "/test.flv?abr_pts=-800") {
		t.Fatalf("unexpected FLVURL: %s", env.Data.FLVURL)
	}
	if env.Data.WiFiBand != "2.4GHz" {
		t.Fatalf("expected WiFiBand=2.4GHz, got %s", env.Data.WiFiBand)
	}
	found24Warn := false
	for _, w := range env.Data.Warnings {
		if strings.Contains(w, "2.4GHz") {
			found24Warn = true
		}
	}
	if !found24Warn {
		t.Fatalf("expected 2.4GHz warning, got %v", env.Data.Warnings)
	}
}

func TestFLVStartInvalidTransportValidationError(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterCastCommands(root, app)
	root.SetArgs([]string{"cast", "flv-start", "--transport", "bluetooth", "--json"})

	code := cli.Execute(root, app)
	if code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation(2), got %d; out=%s", code, out.String())
	}
}

func TestScrcpyCameraHardNoAudioGuard(t *testing.T) {
	// 1. Default args MUST contain --no-audio.
	args, err := BuildScrcpyCameraArgs("TESTDEV001", CameraOptions{
		CameraID:   "0",
		CameraSize: "1920x1080",
		CameraFPS:  30,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	hasNoAudio := false
	for _, a := range args {
		if a == "--no-audio" {
			hasNoAudio = true
		}
	}
	if !hasNoAudio {
		t.Fatalf("mandatory --no-audio missing from scrcpy args: %v", args)
	}

	// 2. Audio-enabling extra flags MUST be blocked with ExitValidation.
	for _, bad := range []string{"--audio-source=output", "--require-audio", "--audio-dup", "--no-audio=false"} {
		_, err := BuildScrcpyCameraArgs("TESTDEV001", CameraOptions{
			CameraID:   "0",
			CameraSize: "1920x1080",
			CameraFPS:  30,
			ExtraArgs:  []string{bad},
		})
		if err == nil || cli.ExitCodeOf(err) != cli.ExitValidation {
			t.Fatalf("expected ExitValidation for %s, got err=%v", bad, err)
		}
	}

	// 3. ValidateScrcpyArgs MUST reject arg list lacking --no-audio.
	if err := ValidateScrcpyArgs([]string{"--video-source=camera"}); err == nil {
		t.Fatalf("expected ValidateScrcpyArgs to reject missing --no-audio")
	}

	// 4. Dry-run CLI execution verifies no_audio_enforced=true and zero scrcpy executions.
	runner := cli.NewFakeRunner()
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterCastCommands(root, app)
	root.SetArgs([]string{"cast", "camera", "--dry-run", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; out=%s", code, out.String())
	}
	if len(runner.Calls()) != 0 {
		t.Fatalf("expected 0 runner calls in dry-run, got %d", len(runner.Calls()))
	}
	if !strings.Contains(out.String(), `"--no-audio"`) || !strings.Contains(out.String(), `"no_audio_enforced": true`) {
		t.Fatalf("expected --no-audio in JSON output: %s", out.String())
	}
}

func TestSpatialShotPicoCLIAndDryRun(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\nTESTDEV001             device usb:1-1\n",
	}, nil)
	runner.StubContains("pico-cli capture screenshot --spatial", cli.CmdResult{Stdout: "captured"}, nil)

	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterCastCommands(root, app)
	root.SetArgs([]string{"cast", "spatial-shot", "--out", "/tmp/shot.png", "--size", "1920x1080", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; out=%s", code, out.String())
	}
	var env struct {
		OK   bool              `json:"ok"`
		Data SpatialShotResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if env.Data.Backend != "pico-cli" || !env.Data.Executed {
		t.Fatalf("unexpected spatial-shot result: %+v", env.Data)
	}
}

func TestOBSDoctorDetectsSentinelLockAndPDCConflict(t *testing.T) {
	tmpDir := t.TempDir()
	sentinelDir := filepath.Join(tmpDir, ".sentinel")
	if err := os.MkdirAll(sentinelDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sentinelDir, "run_12345"), []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}

	runner := cli.NewFakeRunner()
	runner.StubExact("ps -eo pid,comm,args", cli.CmdResult{
		Stdout: "101 PICO Developer Center /Applications/PICO Developer Center.app/Contents/MacOS/PDC\n202 PICO Connect /Applications/PICO Connect.app/Contents/MacOS/PICO Connect\n",
	}, nil)
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\nTESTDEV001             device usb:1-1\n",
	}, nil)
	runner.StubContains("ip -4 -o addr show wlan0", cli.CmdResult{Stdout: "203.0.113.42\n"}, nil)
	runner.StubContains("cmd wifi status", cli.CmdResult{Stdout: "Frequency: 5180 MHz\n"}, nil)
	runner.StubContains("ps -A -o pid,name", cli.CmdResult{Stdout: "555 ps_server\n"}, nil)

	hooks := Hooks{
		OBSConfigDir: func() string { return tmpDir },
		ReadFile: func(path string) ([]byte, error) {
			return []byte(`<plist><dict><key>CFBundleShortVersionString</key><string>33.0.3</string></dict></plist>`), nil
		},
		DialCheck: func(ctx context.Context, addr string) error {
			return errors.New("permission denied")
		},
	}

	// Non-strict mode returns full structured JSON report with conflict status.
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterCastCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"cast", "obs-doctor", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; out=%s", code, out.String())
	}
	var env struct {
		OK   bool            `json:"ok"`
		Data OBSDoctorReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	if env.Data.Status != "conflict" || !env.Data.MutexConflict {
		t.Fatalf("expected conflict status and mutex_conflict=true, got %+v", env.Data)
	}
	if len(env.Data.SentinelLocks) != 1 || env.Data.SentinelLocks[0] != "run_12345" {
		t.Fatalf("expected sentinel lock run_12345, got %v", env.Data.SentinelLocks)
	}
	if env.Data.OBSVersion != "33.0.3" {
		t.Fatalf("expected OBS version 33.0.3, got %q", env.Data.OBSVersion)
	}
	if env.Data.LocalNetworkReachable == nil || *env.Data.LocalNetworkReachable {
		t.Fatalf("expected local_network_reachable=false")
	}

	// Strict mode returns ExitConflict (5).
	app2, out2, _ := newTestApp(runner)
	root2 := cli.NewRootCommand(app2)
	RegisterCastCommandsWithHooks(root2, app2, hooks)
	root2.SetArgs([]string{"cast", "obs-doctor", "--strict", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitConflict {
		t.Fatalf("expected ExitConflict(5) in strict mode, got %d; out=%s", code, out2.String())
	}
}

func TestCastUnknownSubcommandReturnsValidationError(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterCastCommands(root, app)
	root.SetArgs([]string{"cast", "typo", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation(2), got %d; out=%s", code, out.String())
	}
	if !strings.Contains(out.String(), `"UNKNOWN_COMMAND"`) {
		t.Fatalf("expected UNKNOWN_COMMAND JSON error: %s", out.String())
	}
}
