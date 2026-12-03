package app

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

var fakePNG = append(append([]byte{}, pngSignature...), []byte("FAKE-PNG-PAYLOAD-BYTES")...)

// acceptHandler routes the full accept pipeline's adb calls to fixtures and
// records a coarse ordered sequence of pipeline stages.
func acceptHandler(t *testing.T, logcat string, sequence *[]string) func(context.Context, []string, string, ...string) (cli.CmdResult, error) {
	t.Helper()
	return func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		full := name + " " + strings.Join(args, " ")
		switch {
		case strings.Contains(full, "devices -l"):
			*sequence = append(*sequence, "devices")
			return cli.CmdResult{Stdout: devicesOutput}, nil
		case strings.Contains(full, "pm path"):
			*sequence = append(*sequence, "pm-path")
			return cli.CmdResult{Stdout: demoPMPath}, nil
		case strings.Contains(full, "dumpsys package"):
			*sequence = append(*sequence, "dumpsys")
			return cli.CmdResult{Stdout: dumpFixtureDemo("false", "0.9.0", 9)}, nil
		case strings.Contains(full, "resolve-activity"):
			*sequence = append(*sequence, "resolve")
			return cli.CmdResult{Stdout: resolveActivityFixture}, nil
		case strings.Contains(full, "install -r"):
			*sequence = append(*sequence, "install")
			return cli.CmdResult{Stdout: "Performing Streamed Install\nSuccess\n"}, nil
		case strings.Contains(full, "am start -W"):
			*sequence = append(*sequence, "launch")
			return cli.CmdResult{Stdout: amStartFixture}, nil
		case strings.Contains(full, "exec-out screencap"):
			*sequence = append(*sequence, "screenshot")
			return cli.CmdResult{Stdout: string(fakePNG)}, nil
		case strings.Contains(full, "logcat -d"):
			*sequence = append(*sequence, "logcat")
			return cli.CmdResult{Stdout: logcat}, nil
		default:
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked " + full}, fmt.Errorf("unmocked %s", full)
		}
	}
}

func noopSleepHooks() AppHooks {
	return AppHooks{Sleep: func(time.Duration) {}}
}

func TestAcceptDryRunPlanWithoutWrites(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML)
	shot := filepath.Join(t.TempDir(), "should-not-exist.png")
	var sequence []string
	runner := cli.NewFakeRunner()
	runner.Handler = acceptHandler(t, cleanLogcatFixture, &sequence)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, noopSleepHooks(),
		"app", "accept", apk, "--device", mockSerial,
		"--wait", "1ms", "--shot", shot, "--dry-run", "--json")
	if code != cli.ExitOK {
		t.Fatalf("accept dry-run expected exit 0, got %d: %s", code, stdout.String())
	}
	env, report := decodeAppData[AcceptReport](t, stdout)
	if !env.OK || !report.DryRun || !report.Healthy {
		t.Fatalf("dry-run report wrong: ok=%v dry=%v healthy=%v err=%+v", env.OK, report.DryRun, report.Healthy, env.Error)
	}
	if report.Package != "com.demo.app" || report.APK.Tool != "zip-manifest" {
		t.Fatalf("report apk/package wrong: %+v", report.APK)
	}
	if report.VersionDiff == nil || report.VersionDiff.Relation != "upgrade" {
		t.Fatalf("expected upgrade diff, got %+v", report.VersionDiff)
	}
	if report.Screenshot == nil || !report.Screenshot.Planned {
		t.Fatalf("screenshot should be planned: %+v", report.Screenshot)
	}
	if _, err := os.Stat(shot); !os.IsNotExist(err) {
		t.Fatalf("dry-run must not write screenshot, stat err=%v", err)
	}
	// Only read-only stages ran.
	for _, stage := range sequence {
		switch stage {
		case "install", "launch", "screenshot", "logcat":
			t.Fatalf("dry-run executed write/pipeline stage %q; sequence=%v", stage, sequence)
		}
	}
	assertNoWriteCall(t, runner.Calls(), "install -r", "am start", "screencap", "logcat -d")
}

func TestAcceptHappyPathPipelineOrchestration(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML)
	shotDir := t.TempDir()
	shot := filepath.Join(shotDir, "accept.png")
	var sequence []string
	runner := cli.NewFakeRunner()
	runner.Handler = acceptHandler(t, cleanLogcatFixture, &sequence)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, noopSleepHooks(),
		"app", "accept", apk, "--device", mockSerial,
		"--wait", "1ms", "--shot", shot, "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("accept happy path expected exit 0, got %d: %s", code, stdout.String())
	}
	env, report := decodeAppData[AcceptReport](t, stdout)
	if !env.OK || !report.Healthy {
		t.Fatalf("expected healthy OK report, env err=%+v report=%+v", env.Error, report)
	}
	if len(report.Crashes) != 0 || len(report.ANRs) != 0 {
		t.Fatalf("clean logcat should yield no crashes: %+v %+v", report.Crashes, report.ANRs)
	}
	if report.Launch == nil || report.Launch.TotalTimeMS != 412 {
		t.Fatalf("launch timing missing: %+v", report.Launch)
	}
	if report.Screenshot == nil || !report.Screenshot.PNG || report.Screenshot.Bytes != len(fakePNG) {
		t.Fatalf("screenshot report wrong: %+v", report.Screenshot)
	}
	got, err := os.ReadFile(shot)
	if err != nil {
		t.Fatalf("screenshot file not written: %v", err)
	}
	if !strings.HasPrefix(string(got), string(pngSignature)) {
		t.Fatalf("screenshot file missing PNG signature: %x", got[:min(8, len(got))])
	}

	// Pipeline ordering: install -> launch -> screenshot -> logcat.
	idx := func(stage string) int {
		for i, s := range sequence {
			if s == stage {
				return i
			}
		}
		return -1
	}
	iInstall, iLaunch, iShot, iLog := idx("install"), idx("launch"), idx("screenshot"), idx("logcat")
	if iInstall < 0 || iLaunch < 0 || iShot < 0 || iLog < 0 {
		t.Fatalf("missing pipeline stages in sequence %v", sequence)
	}
	if !(iInstall < iLaunch && iLaunch < iShot && iShot < iLog) {
		t.Fatalf("pipeline order wrong: %v", sequence)
	}
	// The launcher is resolved both before planning and after install.
	if countStage(sequence, "resolve") < 2 {
		t.Fatalf("expected resolve before plan and after install, sequence=%v", sequence)
	}

	// The recorded install argv carries --replace and the APK path.
	var installArgv []string
	for _, argv := range adbArgvCalls(runner.Calls()) {
		for i, a := range argv {
			if a == "install" && i+2 < len(argv) && argv[i+1] == "-r" {
				installArgv = argv
			}
		}
	}
	if installArgv == nil {
		t.Fatalf("install -r argv not found in calls: %+v", runner.Calls())
	}
}

func TestAcceptCrashAndANRReturnsFailedEnvelope(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML)
	shot := filepath.Join(t.TempDir(), "accept-crash.png")
	var sequence []string
	runner := cli.NewFakeRunner()
	runner.Handler = acceptHandler(t, crashLogcatFixture, &sequence)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, noopSleepHooks(),
		"app", "accept", apk, "--device", mockSerial,
		"--wait", "1ms", "--shot", shot, "--confirm", "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("crash acceptance expected exit 1, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "APP_ACCEPTANCE_FAILED" {
		t.Fatalf("expected APP_ACCEPTANCE_FAILED, got %+v", env.Error)
	}
	var report AcceptReport
	raw, _ := json.Marshal(env.Data)
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	if report.Healthy {
		t.Fatal("report must be unhealthy")
	}
	if len(report.Crashes) != 1 || len(report.ANRs) != 1 {
		t.Fatalf("expected 1 fatal + 1 ANR attributed, got %d/%d", len(report.Crashes), len(report.ANRs))
	}
	if report.Crashes[0].Package != "com.demo.app" || !strings.Contains(strings.Join(report.Crashes[0].Lines, "\n"), "RuntimeException: boom") {
		t.Fatalf("crash report content wrong: %+v", report.Crashes[0])
	}
	// Screenshot is still captured even when the app crashes.
	if _, err := os.Stat(shot); err != nil {
		t.Fatalf("screenshot should still be written on crash path: %v", err)
	}
}

func TestAcceptWithoutConfirmExit4AndNoPipelineWrites(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML)
	var sequence []string
	runner := cli.NewFakeRunner()
	runner.Handler = acceptHandler(t, cleanLogcatFixture, &sequence)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, noopSleepHooks(),
		"app", "accept", apk, "--device", mockSerial, "--wait", "1ms", "--json")
	if code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected exit 4, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "CONFIRMATION_REQUIRED" {
		t.Fatalf("expected CONFIRMATION_REQUIRED, got %+v", env.Error)
	}
	for _, stage := range sequence {
		if stage == "install" || stage == "launch" || stage == "screenshot" || stage == "logcat" {
			t.Fatalf("pipeline stage %q ran before confirmation: %v", stage, sequence)
		}
	}
}

func TestAcceptUnknownPackageExit2(t *testing.T) {
	// A zip APK whose manifest yields no package id triggers validation before
	// any device resolution.
	dir := t.TempDir()
	apk := filepath.Join(dir, "nopkg.apk")
	f, err := os.Create(apk)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, _ := zw.Create("AndroidManifest.xml")
	_, _ = io.WriteString(w, "<manifest xmlns:android=\"http://schemas.android.com/apk/res/android\"></manifest>")
	_ = zw.Close()
	_ = f.Close()

	runner := cli.NewFakeRunner()
	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, noopSleepHooks(), "app", "accept", apk, "--json")
	if code != cli.ExitValidation {
		t.Fatalf("expected exit 2 for unknown package, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "APK_PACKAGE_UNKNOWN" {
		t.Fatalf("expected APK_PACKAGE_UNKNOWN, got %+v", env.Error)
	}
}

func countStage(seq []string, want string) int {
	n := 0
	for _, s := range seq {
		if s == want {
			n++
		}
	}
	return n
}
