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

// fixedAcceptNow is the deterministic pipeline clock used by accept tests so
// the logcat time window is stable against the real wall clock. It sits just
// before the 12-04 10:00 fixtures used by the crash/clean logcat constants.
var fixedAcceptNow = time.Date(2026, 12, 4, 9, 59, 0, 0, time.Local)

func noopSleepHooks() AppHooks {
	return AppHooks{
		Sleep: func(time.Duration) {},
		Now:   func() time.Time { return fixedAcceptNow },
	}
}

// acceptHandlerConfig configures acceptCustomHandler fixtures.
type acceptHandlerConfig struct {
	logcat   string
	launch   string
	resolve  string
	badging  string
	sequence *[]string
}

// acceptCustomHandler routes the accept pipeline with configurable launch /
// resolve / logcat / aapt2 outputs; empty values fall back to the standard
// fixtures. It records the same coarse stage sequence as acceptHandler.
func acceptCustomHandler(t *testing.T, cfg acceptHandlerConfig) func(context.Context, []string, string, ...string) (cli.CmdResult, error) {
	t.Helper()
	logcat := cfg.logcat
	if logcat == "" {
		logcat = cleanLogcatFixture
	}
	launchOut := cfg.launch
	if launchOut == "" {
		launchOut = amStartFixture
	}
	resolveOut := cfg.resolve
	if resolveOut == "" {
		resolveOut = resolveActivityFixture
	}
	return func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		full := name + " " + strings.Join(args, " ")
		switch {
		case strings.Contains(full, "aapt2 dump badging"):
			if cfg.badging != "" {
				return cli.CmdResult{Stdout: cfg.badging}, nil
			}
			return cli.CmdResult{ExitCode: 1, Stderr: "aapt2 unmocked"}, fmt.Errorf("aapt2 unmocked")
		case strings.Contains(full, "devices -l"):
			*cfg.sequence = append(*cfg.sequence, "devices")
			return cli.CmdResult{Stdout: devicesOutput}, nil
		case strings.Contains(full, "pm path"):
			*cfg.sequence = append(*cfg.sequence, "pm-path")
			return cli.CmdResult{Stdout: demoPMPath}, nil
		case strings.Contains(full, "dumpsys package"):
			*cfg.sequence = append(*cfg.sequence, "dumpsys")
			return cli.CmdResult{Stdout: dumpFixtureDemo("false", "0.9.0", 9)}, nil
		case strings.Contains(full, "resolve-activity"):
			*cfg.sequence = append(*cfg.sequence, "resolve")
			return cli.CmdResult{Stdout: resolveOut}, nil
		case strings.Contains(full, "install -r"):
			*cfg.sequence = append(*cfg.sequence, "install")
			return cli.CmdResult{Stdout: "Performing Streamed Install\nSuccess\n"}, nil
		case strings.Contains(full, "am start -W"):
			*cfg.sequence = append(*cfg.sequence, "launch")
			return cli.CmdResult{Stdout: launchOut}, nil
		case strings.Contains(full, "exec-out screencap"):
			*cfg.sequence = append(*cfg.sequence, "screenshot")
			return cli.CmdResult{Stdout: string(fakePNG)}, nil
		case strings.Contains(full, "logcat -d"):
			*cfg.sequence = append(*cfg.sequence, "logcat")
			return cli.CmdResult{Stdout: logcat}, nil
		default:
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked " + full}, fmt.Errorf("unmocked %s", full)
		}
	}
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

// staleOnlyCrashLogcat holds same-package FATAL/ANR blocks timestamped well
// before the fixed pipeline clock (09:59).
const staleOnlyCrashLogcat = "" +
	"12-04 08:00:00.000  2000  2002 E AndroidRuntime: FATAL EXCEPTION: main\n" +
	"12-04 08:00:00.001  2000  2002 E AndroidRuntime: Process: com.demo.app, PID: 2000\n" +
	"12-04 08:00:00.002  2000  2002 E AndroidRuntime: java.lang.RuntimeException: old stale crash\n" +
	"12-04 08:00:00.003  2000  2002 E AndroidRuntime: \tat com.demo.app.MainActivity.onCreate(MainActivity.kt:42)\n" +
	"12-04 08:00:01.000  1000  1001 W ActivityManager: ANR in com.demo.app (com.demo.app/.MainActivity)\n" +
	"12-04 08:00:01.001  1000  1001 W ActivityManager: PID: 2000\n" +
	"12-04 08:00:01.002  1000  1001 W ActivityManager: Reason: old stale ANR\n"

func TestAcceptStaleCrashesBeforeWindowAreIgnored(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML)
	shot := filepath.Join(t.TempDir(), "accept-stale.png")
	var sequence []string
	runner := cli.NewFakeRunner()
	runner.Handler = acceptCustomHandler(t, acceptHandlerConfig{
		logcat:   staleOnlyCrashLogcat,
		sequence: &sequence,
	})

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, noopSleepHooks(),
		"app", "accept", apk, "--device", mockSerial,
		"--wait", "1ms", "--shot", shot, "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("stale-crash acceptance should pass exit 0, got %d: %s", code, stdout.String())
	}
	env, report := decodeAppData[AcceptReport](t, stdout)
	if !env.OK || !report.Healthy {
		t.Fatalf("stale ring-buffer crashes must not fail this run: env=%+v report=%+v", env.Error, report)
	}
	if len(report.Crashes) != 0 || len(report.ANRs) != 0 {
		t.Fatalf("old same-package FATAL/ANR must be outside the window: %+v %+v", report.Crashes, report.ANRs)
	}
	if countStage(sequence, "logcat") != 1 || countStage(sequence, "launch") != 1 {
		t.Fatalf("pipeline stages missing: %v", sequence)
	}
}

func TestAcceptLaunchErrorOnlyReturnsAcceptLaunchFailed(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML)
	shot := filepath.Join(t.TempDir(), "accept-launch-fail.png")
	var sequence []string
	runner := cli.NewFakeRunner()
	runner.Handler = acceptCustomHandler(t, acceptHandlerConfig{
		launch:   "Error: Activity class {com.demo.app/.MainActivity} does not exist.\n",
		sequence: &sequence,
	})

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, noopSleepHooks(),
		"app", "accept", apk, "--device", mockSerial,
		"--wait", "1ms", "--shot", shot, "--confirm", "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("error-only accept launch expected exit 1, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "APP_ACCEPT_LAUNCH_FAILED" {
		t.Fatalf("expected APP_ACCEPT_LAUNCH_FAILED, got %+v", env.Error)
	}
	var report AcceptReport
	raw, _ := json.Marshal(env.Data)
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	if report.Healthy {
		t.Fatal("report must be unhealthy when launch fails")
	}
	if report.Launch == nil || report.Launch.Status != "" || !strings.Contains(report.Launch.Error, "does not exist") {
		t.Fatalf("launch timing should capture error-only output: %+v", report.Launch)
	}
	if len(report.Steps) < 3 || report.Steps[2].Name != "launch" || report.Steps[2].Status != "fail" {
		t.Fatalf("launch step should be fail: %+v", report.Steps)
	}
	// The pipeline must stop at launch: no screenshot/logcat stages.
	if countStage(sequence, "screenshot") != 0 || countStage(sequence, "logcat") != 0 {
		t.Fatalf("pipeline must stop after launch failure, sequence=%v", sequence)
	}
}

func TestAcceptDryRunComposesAPKLaunchClass(t *testing.T) {
	cases := []struct {
		name          string
		badging       string
		wantClass     string
		wantComponent string
	}{
		{
			name: "aapt2 full class same package prefix",
			badging: "package: name='com.demo.app' versionCode='10' versionName='1.0.0' platformBuildVersionName='16'\n" +
				"sdkVersion:'35'\n" +
				"launchable-activity: name='com.demo.app.MainActivity' label='Demo' icon=''\n",
			wantClass:     "com.demo.app.MainActivity",
			wantComponent: "com.demo.app/com.demo.app.MainActivity",
		},
		{
			name: "real device persona shape",
			badging: "package: name='com.example.persona.spacepro' versionCode='1' versionName='V1.0.0'\n" +
				"launchable-activity: name='persona.spacepro.platform.LaunchActivity' label='Persona'\n",
			wantClass:     "persona.spacepro.platform.LaunchActivity",
			wantComponent: "com.example.persona.spacepro/persona.spacepro.platform.LaunchActivity",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			apk := makeTestAPK(t, demoManifestXML)
			shot := filepath.Join(t.TempDir(), "accept-compose.png")
			var sequence []string
			runner := cli.NewFakeRunner()
			runner.Binaries["aapt2"] = "/usr/bin/aapt2"
			// Device resolve returns nothing pre-install; the APK badging class
			// is the only component source for the plan.
			runner.Handler = acceptCustomHandler(t, acceptHandlerConfig{
				badging:  tc.badging,
				resolve:  "No activity found\n",
				sequence: &sequence,
			})

			app, stdout, _ := newAppTestApp(t, runner)
			code := executeApp(t, app, noopSleepHooks(),
				"app", "accept", apk, "--device", mockSerial,
				"--wait", "1ms", "--shot", shot, "--dry-run", "--json")
			if code != cli.ExitOK {
				t.Fatalf("dry-run expected exit 0, got %d: %s", code, stdout.String())
			}
			_, report := decodeAppData[AcceptReport](t, stdout)
			if report.APK.Tool != "aapt2" || report.APK.LaunchActivity != tc.wantClass {
				t.Fatalf("aapt2 metadata wrong: tool=%q launch=%q", report.APK.Tool, report.APK.LaunchActivity)
			}
			if len(report.PlannedCommands) < 2 {
				t.Fatalf("planned commands missing: %+v", report.PlannedCommands)
			}
			launchPlan := report.PlannedCommands[1]
			if !strings.Contains(launchPlan, "am start -W -n "+tc.wantComponent) {
				t.Fatalf("launch plan must use composed component %q: %q", tc.wantComponent, launchPlan)
			}
			if strings.Contains(launchPlan, "/."+tc.wantClass) {
				t.Fatalf("full class must not be prefixed with /.: %q", launchPlan)
			}
			if !strings.Contains(report.Steps[2].Detail, tc.wantComponent) {
				t.Fatalf("launch step detail should carry composed component: %+v", report.Steps[2])
			}
			if countStage(sequence, "resolve") < 1 {
				t.Fatalf("pre-plan resolve should still run: %v", sequence)
			}
		})
	}
}

func TestAcceptDryRunUnresolvedComponentMarksResolvedAfterInstall(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML) // plain manifest without a launch activity
	shot := filepath.Join(t.TempDir(), "accept-pending.png")
	var sequence []string
	runner := cli.NewFakeRunner() // no aapt2/apkanalyzer binaries -> zip manifest path
	runner.Handler = acceptCustomHandler(t, acceptHandlerConfig{
		resolve:  "No activity found\n",
		sequence: &sequence,
	})

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, noopSleepHooks(),
		"app", "accept", apk, "--device", mockSerial,
		"--wait", "1ms", "--shot", shot, "--dry-run", "--json")
	if code != cli.ExitOK {
		t.Fatalf("dry-run expected exit 0, got %d: %s", code, stdout.String())
	}
	_, report := decodeAppData[AcceptReport](t, stdout)
	if report.APK.LaunchActivity != "" {
		t.Fatalf("zip fixture has no launch activity, got %q", report.APK.LaunchActivity)
	}
	if report.Steps[2].Name != "launch" || report.Steps[2].Status != "planned" {
		t.Fatalf("launch step should be planned: %+v", report.Steps[2])
	}
	if !strings.Contains(report.Steps[2].Detail, "resolved-after-install") {
		t.Fatalf("launch step must mark resolved-after-install: %q", report.Steps[2].Detail)
	}
	joined := strings.Join(report.PlannedCommands, "\n")
	if strings.Contains(joined, "am start -W -n") {
		t.Fatalf("plan must not emit an empty/broken am start fragment: %s", joined)
	}
	if !strings.Contains(report.PlannedCommands[1], "resolve-activity") {
		t.Fatalf("pending plan should show the post-install resolve probe: %q", report.PlannedCommands[1])
	}
}

// TestAcceptLaunchTimingSnakeCaseJSON asserts data.launch uses the repository
// snake_case Envelope contract (launch.total_time_ms = 412), which decoding
// into the Go struct could not catch because encoding/json matches case
// insensitively.
func TestAcceptLaunchTimingSnakeCaseJSON(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML)
	shot := filepath.Join(t.TempDir(), "accept-snake.png")
	var sequence []string
	runner := cli.NewFakeRunner()
	runner.Handler = acceptHandler(t, cleanLogcatFixture, &sequence)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, noopSleepHooks(),
		"app", "accept", apk, "--device", mockSerial,
		"--wait", "1ms", "--shot", shot, "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("happy path expected exit 0, got %d: %s", code, stdout.String())
	}
	var envelope map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	data, ok := envelope["data"].(map[string]any)
	if !ok {
		t.Fatalf("data missing or not object: %T", envelope["data"])
	}
	launch, ok := data["launch"].(map[string]any)
	if !ok {
		t.Fatalf("launch missing or not object: %v", data["launch"])
	}
	if launch["total_time_ms"] != float64(412) {
		t.Fatalf("launch.total_time_ms = %v, want 412", launch["total_time_ms"])
	}
	if launch["status"] != "ok" || launch["launch_state"] != "COLD" ||
		launch["activity"] != "com.demo.app/.MainActivity" || launch["wait_time_ms"] != float64(430) {
		t.Fatalf("snake_case launch fields wrong: %+v", launch)
	}
	for _, pascal := range []string{"TotalTimeMS", "WaitTimeMS", "LaunchState", "Activity", "Status"} {
		if _, exists := launch[pascal]; exists {
			t.Fatalf("PascalCase key %q must not appear in launch JSON: %+v", pascal, launch)
		}
	}
}
