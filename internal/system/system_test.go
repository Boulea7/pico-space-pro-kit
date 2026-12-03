package system

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newSystemTestApp(runner *cli.FakeRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.2.0",
	}
	return app, &stdout, &stderr
}

func TestDoctorConflictsAndBandWarning(t *testing.T) {
	serial := "PB" + "3110" + "DOC00001"
	lanIP := "192." + "168.31.44"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("ip -4 -o addr show wlan0", cli.CmdResult{Stdout: lanIP}, nil)
	runner.StubContains("cmd wifi status", cli.CmdResult{
		Stdout: "Wifi is connected to \"DualBand\"\nFrequency: 2437MHz Link speed: 258Mbps",
	}, nil)
	runner.StubExact("pico-cli --version", cli.CmdResult{Stdout: "1.0.0"}, nil)
	// Host running BOTH PDC and PICO Connect!
	runner.StubExact("ps -axo comm", cli.CmdResult{
		Stdout: "/Applications/PICO Developer Center.app/Contents/MacOS/PICO Developer Center\n/Applications/PICO Connect.app/Contents/MacOS/PICO Connect\n",
	}, nil)
	// Device running BOTH FlClash and Tailscale simultaneously!
	runner.StubContains("com\\.follow\\.clash", cli.CmdResult{
		Stdout: "package:com.follow.clash\npackage:com.tailscale.ipn\n---PROC---\ncom.follow.clash\ncom.tailscale.ipn\n---TUN---\ntun0: <UP>\n",
	}, nil)
	runner.StubContains("picostreamassistant|developerhubservice", cli.CmdResult{Stdout: "ps_server\ncom.picovr.picostreamassistant\n"}, nil)

	// Default mode: exits 0 with full report including both conflicts and 2.4GHz warning, and redacted output!
	app, stdout, _ := newSystemTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterDoctorCommand(root, app)
	root.SetArgs([]string{"doctor", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}
	if strings.Contains(stdout.String(), serial) || strings.Contains(stdout.String(), lanIP) {
		t.Fatalf("expected redacted serial/IP in doctor JSON: %s", stdout.String())
	}
	var env struct {
		OK   bool         `json:"ok"`
		Data DoctorReport `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if len(env.Data.Conflicts) != 2 || env.Data.Summary.Conflict != 2 {
		t.Fatalf("expected 2 conflicts (PDC vs PICO Connect + FlClash vs Tailscale), got: %+v", env.Data)
	}

	// --fail-on-conflict -> ExitConflict (5)
	app2, stdout2, _ := newSystemTestApp(runner)
	root2 := cli.NewRootCommand(app2)
	RegisterDoctorCommand(root2, app2)
	root2.SetArgs([]string{"doctor", "--fail-on-conflict", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitConflict {
		t.Fatalf("expected ExitConflict (5), got %d: %s", code, stdout2.String())
	}
}

func TestRootCheckLockedRetailExit6(t *testing.T) {
	serial := "PB" + "3110" + "ROOT0001"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("getprop ro.product.model", cli.CmdResult{
		Stdout: strings.Join([]string{
			"ro.product.model=B3110",
			"ro.build.type=user",
			"ro.debuggable=0",
			"ro.boot.slot_suffix=_a",
			"ro.boot.flash.locked=1",
			"ro.boot.verifiedbootstate=green",
			"ro.boot.vbmeta.device_state=locked",
			"ro.boot.hypervisor.version=gunyah",
			"ro.boot.hypervisor.protected_vm.supported=true",
		}, "\n"),
	}, nil)
	runner.StubContains("getenforce", cli.CmdResult{Stdout: "Enforcing"}, nil)
	runner.StubContains("uname -rm", cli.CmdResult{Stdout: "6.12.58 aarch64"}, nil)
	runner.StubContains("vm info", cli.CmdResult{Stdout: "Only protected VMs are supported."}, nil)
	runner.StubContains("pm list packages -d", cli.CmdResult{Stdout: "package:com.android.virtualization.terminal"}, nil)
	runner.StubContains("/dev/block/by-name", cli.CmdResult{Stdout: "/dev/block/by-name/init_boot_a"}, nil)

	// Read-only audit returns exit 0 with locked_retail verdict.
	app, stdout, _ := newSystemTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterSystemCommands(root, app)
	root.SetArgs([]string{"system", "root-check", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}
	var env struct {
		Data RootCheckResult `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.Data.BootloaderLocked || env.Data.Verdict != "locked_retail" || env.Data.HypervisorVersion != "gunyah" {
		t.Fatalf("unexpected root-check result: %+v", env.Data)
	}

	// --require-unlocked returns ExitLockedRetail (6)!
	app2, stdout2, _ := newSystemTestApp(runner)
	root2 := cli.NewRootCommand(app2)
	RegisterSystemCommands(root2, app2)
	root2.SetArgs([]string{"system", "root-check", "--require-unlocked", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitLockedRetail {
		t.Fatalf("expected ExitLockedRetail (6), got %d: %s", code, stdout2.String())
	}
}

func TestSensorsAndPhantomFixConfirmGuard(t *testing.T) {
	serial := "PB" + "3110" + "SENS0001"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("SensorTest getcaminfo", cli.CmdResult{
		Stdout: strings.Join([]string{
			"info: 1, RAW8, 640, 480, 0, OG0VE1B",
			"info: 32768, RAW8, 640, 480, 0, OV02C1B",
			"info: 16, NV12, 2720, 3056, 90, RGB_LEFT",
			"info: 256, RAW16, 672, 1200, 0, IMX611",
			"info: 2097152, NV12, 3840, 1440, 270, DP_IN0",
			"info: 2097152, 36, 2880, 1080, 270, , 0, 0.",
			"info: 4194304, 36, 5760, 2160, 270, , 0, 0.",
		}, "\n"),
	}, nil)
	runner.StubContains("dumpsys display", cli.CmdResult{
		Stdout: "DisplayDeviceInfo{renderFrameRate 90.00, hdrCapabilities HdrCapabilities{mSupportedHdrTypes=[1, 2, 3]}, hdrSdrRatio 2.0}",
	}, nil)
	runner.StubContains("dumpsys SurfaceFlinger", cli.CmdResult{
		Stdout: "Device supports wide color: 1\nresolution=4160x2176\nresolution=7104x3840",
	}, nil)
	runner.StubContains("device_config get activity_manager max_phantom_processes", cli.CmdResult{Stdout: "32"}, nil)
	runner.StubContains("settings get global settings_enable_monitor_phantom_procs", cli.CmdResult{Stdout: "true"}, nil)
	runner.StubContains("device_config set_sync_disabled_for_tests", cli.CmdResult{}, nil)
	runner.StubContains("device_config put activity_manager max_phantom_processes", cli.CmdResult{}, nil)
	runner.StubContains("settings put global settings_enable_monitor_phantom_procs", cli.CmdResult{}, nil)

	// sensors
	app, stdout, _ := newSystemTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterSystemCommands(root, app)
	root.SetArgs([]string{"system", "sensors", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}
	var sensEnv struct {
		Data SensorsResult `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &sensEnv); err != nil {
		t.Fatal(err)
	}
	if sensEnv.Data.TotalStreams != 7 || sensEnv.Data.RoleCounts["dtof"] != 1 || sensEnv.Data.Display.RenderFrameRateHz != 90.0 || !sensEnv.Data.Display.WideColor {
		t.Fatalf("unexpected sensors data: %+v", sensEnv.Data)
	}
	if sensEnv.Data.RoleCounts["dp_in"] != 3 {
		t.Fatalf("expected the named and unnamed dock modes, got %v", sensEnv.Data.RoleCounts)
	}
	for _, mode := range sensEnv.Data.Cameras[5:] {
		if mode.SensorName != "" || mode.Rotation != 270 || mode.Role != "dp_in" {
			t.Fatalf("unexpected fields for unnamed dock mode: %+v", mode)
		}
	}

	// phantom-fix without --confirm in non-TTY -> ExitAuthOrConfirm (4)
	appPF, stdoutPF, _ := newSystemTestApp(runner)
	rootPF := cli.NewRootCommand(appPF)
	RegisterSystemCommands(rootPF, appPF)
	rootPF.SetArgs([]string{"system", "phantom-fix", "--json"})
	if code := cli.Execute(rootPF, appPF); code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected exit 4 without --confirm, got %d: %s", code, stdoutPF.String())
	}

	// phantom-fix with --confirm applies cleanly!
	appPF2, stdoutPF2, _ := newSystemTestApp(runner)
	rootPF2 := cli.NewRootCommand(appPF2)
	RegisterSystemCommands(rootPF2, appPF2)
	rootPF2.SetArgs([]string{"system", "phantom-fix", "--confirm", "--json"})
	if code := cli.Execute(rootPF2, appPF2); code != cli.ExitOK {
		t.Fatalf("expected exit 0 with --confirm, got %d: %s", code, stdoutPF2.String())
	}
}

func TestAudioDoctorDiagnostics(t *testing.T) {
	badStream := "- STREAM_MUSIC:\n   Muted: true\n   Devices: remote_submix, usb_headset\n   Volume Group: music"
	badUSB := "DualSense Wireless Controller AUDIO_DEVICE_OUT_USB_HEADSET"
	castActive := "DisplayDeviceInfo{\"ScreenCastThread-display\"}"

	res := AnalyzeAudioDump(badStream, badUSB, castActive)
	if !res.StreamMusicMuted || !res.RemoteSubmixActive || !res.USBAudioHijack {
		t.Fatalf("expected stream mute, remote_submix, and USB audio hijack detected: %+v", res)
	}

	// Unmuted + PICO Cast active triggers echo-split warning.
	echoStream := "- STREAM_MUSIC:\n   Muted: false\n   Devices: speaker\n   Volume Group: music"
	resEcho := AnalyzeAudioDump(echoStream, "", castActive)
	if !resEcho.EchoSplitRisk {
		t.Fatalf("expected echo_split_risk=true when PICO Cast is active with unmuted speakers")
	}
}

func TestSupportBundleZeroLeakRedaction(t *testing.T) {
	serial := "PB" + "3110" + "ZIP00001"
	otherSerial := "ZX99887766AA"
	lanIP := "192." + "168.55.66"
	tsIP := "100." + "88.99.11"
	tok := "gh" + "p_SecretLeakToken999999"
	ssid := "MyPrivateHomeWiFi"
	bssid := "aa:bb:cc:dd:ee:ff"

	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n" + otherSerial + " offline model:OtherDev\n",
	}, nil)
	runner.StubExact("pico-cli --version", cli.CmdResult{Stdout: "1.0.0"}, nil)
	runner.StubContains("shell", cli.CmdResult{
		Stdout: "Wifi is connected to \"" + ssid + "\"\nSSID: \"" + ssid + "\", BSSID: " + bssid + "\nserial=" + serial + " lan=" + lanIP + " ts=" + tsIP + " tok=" + tok,
	}, nil)

	outZip := filepath.Join(t.TempDir(), "bundle.zip")
	app, stdout, _ := newSystemTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterSystemCommands(root, app)
	// Even if user passes --no-redact, support-bundle MUST still redact every file inside the zip!
	root.SetArgs([]string{"system", "support-bundle", "--out", outZip, "--no-redact", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}

	zr, err := zip.OpenReader(outZip)
	if err != nil {
		t.Fatalf("failed to open generated zip: %v", err)
	}
	defer zr.Close()

	hasManifest := false
	for _, f := range zr.File {
		if f.Name == "manifest.json" {
			hasManifest = true
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(rc)
		_ = rc.Close()
		body := string(raw)
		for _, leaked := range []string{serial, otherSerial, lanIP, tsIP, tok, ssid, bssid} {
			if strings.Contains(body, leaked) {
				t.Fatalf("LEAK DETECTED in support bundle entry %s: found %q", f.Name, leaked)
			}
		}
	}
	if !hasManifest {
		t.Fatalf("expected manifest.json in support bundle zip")
	}
}

func TestPreflightIconR1001AndPosters(t *testing.T) {
	dir := t.TempDir()

	// Create 1024x1024 opaque PNG (valid PXRC-R1001).
	goodIcon := filepath.Join(dir, "icon_good.png")
	writeSolidPNG(t, goodIcon, 1024, 1024, color.NRGBA{R: 16, G: 24, B: 48, A: 255}, false)

	// Create 1024x1024 PNG with transparent center pixel (invalid PXRC-R1001).
	badIcon := filepath.Join(dir, "icon_bad.png")
	writeSolidPNG(t, badIcon, 1024, 1024, color.NRGBA{R: 16, G: 24, B: 48, A: 255}, true)

	checkGood := inspectIconR1001(goodIcon)
	if checkGood.Status != "ok" {
		t.Fatalf("expected opaque 1024x1024 icon to pass PXRC-R1001, got: %+v", checkGood)
	}
	checkBad := inspectIconR1001(badIcon)
	if checkBad.Status != "fail" {
		t.Fatalf("expected transparent center pixel to fail PXRC-R1001, got: %+v", checkBad)
	}

	// Failing gate via CLI returns non-zero (ExitValidation=2) and ONE valid JSON Envelope (never double-printed!).
	appFail, stdoutFail, _ := newSystemTestApp(cli.NewFakeRunner())
	rootFail := cli.NewRootCommand(appFail)
	RegisterSystemCommands(rootFail, appFail)
	rootFail.SetArgs([]string{"system", "preflight", "--icon-bg", badIcon, "--json"})
	if code := cli.Execute(rootFail, appFail); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation (2) on failed preflight gate, got %d: %s", code, stdoutFail.String())
	}
	var failEnv struct {
		OK    bool             `json:"ok"`
		Data  PreflightResult  `json:"data"`
		Error *cli.ErrorDetail `json:"error"`
	}
	if err := json.Unmarshal(stdoutFail.Bytes(), &failEnv); err != nil {
		t.Fatalf("stdout must be a single valid JSON envelope (no duplicate print): %v\nstdout=%s", err, stdoutFail.String())
	}
	if failEnv.OK || failEnv.Data.Passed || failEnv.Error == nil || failEnv.Error.Code != "PREFLIGHT_GATE_FAILED" {
		t.Fatalf("unexpected failed preflight envelope: %+v", failEnv)
	}

	// Corrupt .so inside APK MUST fail apk_elf_16kb (never silently skipped) and exit non-zero!
	corruptAPK := filepath.Join(dir, "corrupt.apk")
	zf, err := os.Create(corruptAPK)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	w, err := zw.Create("lib/arm64-v8a/libbroken.so")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("not-an-elf-binary"))
	_ = zw.Close()
	_ = zf.Close()

	appCorrupt, stdoutCorrupt, _ := newSystemTestApp(cli.NewFakeRunner())
	rootCorrupt := cli.NewRootCommand(appCorrupt)
	RegisterSystemCommands(rootCorrupt, appCorrupt)
	rootCorrupt.SetArgs([]string{"system", "preflight", "--apk", corruptAPK, "--json"})
	if code := cli.Execute(rootCorrupt, appCorrupt); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation (2) for corrupt .so in APK, got %d: %s", code, stdoutCorrupt.String())
	}
	if !strings.Contains(stdoutCorrupt.String(), "unreadable/corrupt ELF .so") {
		t.Fatalf("expected corrupt ELF failure detail in output: %s", stdoutCorrupt.String())
	}

	// Missing input file fails fast with ExitValidation (2).
	appMissing, stdoutMissing, _ := newSystemTestApp(cli.NewFakeRunner())
	rootMissing := cli.NewRootCommand(appMissing)
	RegisterSystemCommands(rootMissing, appMissing)
	rootMissing.SetArgs([]string{"system", "preflight", "--apk", filepath.Join(dir, "does-not-exist.apk"), "--json"})
	if code := cli.Execute(rootMissing, appMissing); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation (2) for missing APK, got %d: %s", code, stdoutMissing.String())
	}
}

func writeSolidPNG(t *testing.T, path string, w, h int, c color.NRGBA, pokeTransparentCenter bool) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	if pokeTransparentCenter {
		img.SetNRGBA(w/2, h/2, color.NRGBA{R: 0, G: 0, B: 0, A: 128})
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
