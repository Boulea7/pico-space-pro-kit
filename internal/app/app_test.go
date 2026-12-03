package app

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Test serial/IP fragments are concatenated so the repository zero-leak audit
// never sees a literal device serial or LAN address in source.
const mockSerial = "PB" + "3110" + "MOCK01"

const devicesOutput = "List of devices attached\n" + mockSerial + " device model:B3110 device:swan transport_id:3\n"

const demoPMPath = "package:/data/app/~~abcDEF==/com.demo.app-xyz123==/base.apk"

// dumpFixtureDemo is a realistic `dumpsys package com.demo.app` slice.
func dumpFixtureDemo(stopped string, versionName string, versionCode int64) string {
	return strings.Join([]string{
		"  Package [com.demo.app] (aa2a05):",
		"    codePath=/data/app/~~abcDEF==/com.demo.app-xyz123==",
		"    primaryCpuAbi=arm64-v8a",
		fmt.Sprintf("    versionCode=%d minSdk=35 targetSdk=35", versionCode),
		"    versionName=" + versionName,
		"    lastUpdateTime=2026-12-01 10:00:00",
		"    pkgFlags=[ DEBUGGABLE HAS_CODE ALLOW_CLEAR_USER_DATA ]",
		"    User 0: ceDataInode=43237 installed=true hidden=false suspended=false distractionFlags=0 stopped=" + stopped + " notLaunched=false enabled=0",
		"      firstInstallTime=2026-12-01 09:00:00",
		"  install permissions:",
		"      android.permission.INTERNET: granted=true",
		"  runtime permissions:",
		"        android.permission.CAMERA: granted=false, flags=[ USER_SENSITIVE_WHEN_GRANTED]",
		"        android.permission.RECORD_AUDIO: granted=false, flags=[]",
	}, "\n")
}

const dumpFixtureTwo = "" +
	"  Package [com.demo.app] (aa2a05):\n" +
	"    versionCode=10 minSdk=35 targetSdk=35\n" +
	"    versionName=1.0.0\n" +
	"    lastUpdateTime=2026-12-01 10:00:00\n" +
	"    User 0: installed=true stopped=false\n" +
	"      firstInstallTime=2026-12-01 09:00:00\n" +
	"  runtime permissions:\n" +
	"      android.permission.CAMERA: granted=true\n" +
	"  Package [com.other.pkg] (bb1101):\n" +
	"    versionCode=2 minSdk=34 targetSdk=34\n" +
	"    versionName=2.3.4\n" +
	"    lastUpdateTime=2026-11-20 08:30:00\n" +
	"    User 0: installed=true stopped=true\n" +
	"      firstInstallTime=2026-11-19 08:30:00\n"

const resolveActivityFixture = "priority=0 preferredOrder=0 match=0x108000 specificIndex=-1 isDefault=false\n" +
	"com.demo.app/.MainActivity\n"

const lsLongFixture = "-rw-r--r-- 1 system system 12345678 2026-12-01 10:00 /data/app/~~abcDEF==/com.demo.app-xyz123==/base.apk\n"

const amStartFixture = "Starting: Intent { cmp=com.demo.app/.MainActivity }\n" +
	"Status: ok\n" +
	"LaunchState: COLD\n" +
	"Activity: com.demo.app/.MainActivity\n" +
	"TotalTime: 412\n" +
	"WaitTime: 430\n" +
	"Complete\n"

const cleanLogcatFixture = "12-04 10:00:00.000  1000  1001 I ActivityManager: Start proc 2000:com.demo.app/u0a100\n" +
	"12-04 10:00:01.000  2000  2001 I com.demo.app: MainActivity resumed\n"

const crashLogcatFixture = "12-04 10:00:02.000  2000  2002 E AndroidRuntime: FATAL EXCEPTION: main\n" +
	"12-04 10:00:02.001  2000  2002 E AndroidRuntime: Process: com.demo.app, PID: 2000\n" +
	"12-04 10:00:02.002  2000  2002 E AndroidRuntime: java.lang.RuntimeException: boom\n" +
	"12-04 10:00:02.003  2000  2002 E AndroidRuntime: \tat com.demo.app.MainActivity.onCreate(MainActivity.kt:42)\n" +
	"12-04 10:00:02.004  2000  2002 E AndroidRuntime: \tat android.app.Activity.performCreate(Activity.java:9000)\n" +
	"12-04 10:00:03.000  1000  1001 W ActivityManager: ANR in com.demo.app (com.demo.app/.MainActivity)\n" +
	"12-04 10:00:03.001  1000  1001 W ActivityManager: PID: 2000\n" +
	"12-04 10:00:03.002  1000  1001 W ActivityManager: Reason: Input dispatching timed out (no focused window)\n" +
	"12-04 10:00:03.003  1000  1001 W ActivityManager: Load: 5.0 / 4.0 / 3.0\n" +
	"12-04 10:00:04.000  3000  3001 E AndroidRuntime: FATAL EXCEPTION: main\n" +
	"12-04 10:00:04.001  3000  3001 E AndroidRuntime: Process: com.other.pkg, PID: 3000\n" +
	"12-04 10:00:04.002  3000  3001 E AndroidRuntime: java.lang.IllegalState: other crash\n"

const demoManifestXML = `<?xml version="1.0" encoding="utf-8"?>
<manifest xmlns:android="http://schemas.android.com/apk/res/android"
    package="com.demo.app"
    android:versionCode="10"
    android:versionName="1.0.0">
    <application android:label="Demo"/>
</manifest>
`

func newAppTestApp(t *testing.T, runner *cli.FakeRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.4.0-test",
	}
	return app, &stdout, &stderr
}

func executeApp(t *testing.T, app *cli.App, hooks AppHooks, args ...string) int {
	t.Helper()
	root := cli.NewRootCommand(app)
	RegisterAppCommandsWithHooks(root, app, hooks)
	root.SetArgs(args)
	return cli.Execute(root, app)
}

func decodeEnvelope(t *testing.T, stdout *bytes.Buffer) cli.Envelope {
	t.Helper()
	var env cli.Envelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("invalid envelope JSON: %v\nstdout=%s", err, stdout.String())
	}
	return env
}

func decodeAppData[T any](t *testing.T, stdout *bytes.Buffer) (cli.Envelope, T) {
	t.Helper()
	env := decodeEnvelope(t, stdout)
	var data T
	if env.Data != nil {
		raw, err := json.Marshal(env.Data)
		if err != nil {
			t.Fatalf("marshal data: %v", err)
		}
		if err := json.Unmarshal(raw, &data); err != nil {
			t.Fatalf("decode data into %T: %v\nraw=%s", data, err, string(raw))
		}
	}
	return env, data
}

// shellFragments returns the `adb -s <serial> shell <cmd>` command fragments
// recorded by the FakeRunner.
func shellFragments(calls []cli.RecordedCall) []string {
	var out []string
	for _, c := range calls {
		if c.Name == "adb" && len(c.Args) >= 4 && c.Args[len(c.Args)-2] == "shell" {
			out = append(out, c.Args[len(c.Args)-1])
		}
	}
	return out
}

// adbArgvCalls returns recorded adb invocations as full argv slices.
func adbArgvCalls(calls []cli.RecordedCall) [][]string {
	var out [][]string
	for _, c := range calls {
		if c.Name == "adb" {
			out = append(out, append([]string(nil), c.Args...))
		}
	}
	return out
}

func assertNoWriteCall(t *testing.T, calls []cli.RecordedCall, markers ...string) {
	t.Helper()
	for _, c := range calls {
		line := c.CommandLine()
		for _, m := range markers {
			if strings.Contains(line, m) {
				t.Fatalf("expected no write call containing %q, but recorded: %s", m, line)
			}
		}
	}
}

// makeTestAPK writes a minimal zip APK with a plain-text AndroidManifest.
func makeTestAPK(t *testing.T, manifest string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test-app.apk")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("AndroidManifest.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, manifest); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func stubDevice(runner *cli.FakeRunner) {
	runner.StubExact("adb devices -l", cli.CmdResult{Stdout: devicesOutput}, nil)
}

func TestAppListJSONAndEnrichment(t *testing.T) {
	runner := cli.NewFakeRunner()
	stubDevice(runner)
	runner.StubContains("pm list packages", cli.CmdResult{
		Stdout: "package:com.demo.app\npackage:com.other.pkg\n",
	}, nil)
	runner.StubContains("dumpsys package", cli.CmdResult{Stdout: dumpFixtureTwo}, nil)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "list", "--device", mockSerial, "--json")
	if code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}
	env, data := decodeAppData[ListResult](t, stdout)
	if !env.OK || env.Error != nil {
		t.Fatalf("expected OK envelope: %+v", env.Error)
	}
	if data.Total != 2 || len(data.Packages) != 2 {
		t.Fatalf("expected 2 packages, got %+v", data)
	}
	var demo *Package
	for i := range data.Packages {
		if data.Packages[i].Name == "com.demo.app" {
			demo = &data.Packages[i]
		}
	}
	if demo == nil {
		t.Fatalf("com.demo.app missing from %+v", data.Packages)
	}
	if demo.VersionName != "1.0.0" || demo.VersionCode != 10 || demo.InstallTime != "2026-12-01 09:00:00" {
		t.Fatalf("enrichment wrong: %+v", demo)
	}
	if strings.Contains(stdout.String(), mockSerial) {
		t.Fatalf("serial leaked in JSON: %s", stdout.String())
	}
	if len(shellFragments(runner.Calls())) == 0 {
		t.Fatal("expected shell calls recorded")
	}
}

func TestAppListThirdPartyAndFilter(t *testing.T) {
	runner := cli.NewFakeRunner()
	stubDevice(runner)
	runner.StubContains("pm list packages", cli.CmdResult{
		Stdout: "package:com.demo.app\npackage:com.other.pkg\n",
	}, nil)
	runner.StubContains("dumpsys package", cli.CmdResult{Stdout: dumpFixtureTwo}, nil)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "list", "--device", mockSerial,
		"--third-party", "--filter", "demo", "--json")
	if code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}
	_, data := decodeAppData[ListResult](t, stdout)
	if !data.ThirdParty || data.Filter != "demo" || data.Total != 1 || data.Packages[0].Name != "com.demo.app" {
		t.Fatalf("filter/third-party result wrong: %+v", data)
	}
	listCmd := firstPmListFragment(t, runner.Calls())
	if listCmd != "pm list packages -3" {
		t.Fatalf("pm shell must be exactly %q (filter stays Go-side), got %q", "pm list packages -3", listCmd)
	}
	if strings.Contains(listCmd, "demo") {
		t.Fatalf("filter must not be forwarded to pm: %q", listCmd)
	}
}

// TestAppListFilterCaseInsensitiveGoSide verifies mixed/upper-case filters
// match despite pm's own case-sensitive positional filtering: the pm shell
// carries no filter at all and the Go-side Contains folds case.
func TestAppListFilterCaseInsensitiveGoSide(t *testing.T) {
	pkgList := "package:com.example.persona.spacepro\npackage:com.demo.app\npackage:com.other.pkg\n"
	for _, filter := range []string{"SpacePro", "SPACEPRO", "spacepro"} {
		runner := cli.NewFakeRunner()
		stubDevice(runner)
		runner.StubContains("pm list packages", cli.CmdResult{Stdout: pkgList}, nil)
		runner.StubContains("dumpsys package", cli.CmdResult{Stdout: dumpFixtureTwo}, nil)

		app, stdout, _ := newAppTestApp(t, runner)
		code := executeApp(t, app, AppHooks{}, "app", "list", "--device", mockSerial,
			"--filter", filter, "--json")
		if code != cli.ExitOK {
			t.Fatalf("filter %q expected exit 0, got %d: %s", filter, code, stdout.String())
		}
		_, data := decodeAppData[ListResult](t, stdout)
		if data.Total != 1 || len(data.Packages) != 1 || data.Packages[0].Name != "com.example.persona.spacepro" {
			t.Fatalf("filter %q should match only persona.spacepro case-insensitively: %+v", filter, data)
		}
		listCmd := firstPmListFragment(t, runner.Calls())
		if listCmd != "pm list packages" {
			t.Fatalf("filter %q must not be passed to pm; pm fragment=%q", filter, listCmd)
		}
	}
}

func firstPmListFragment(t *testing.T, calls []cli.RecordedCall) string {
	t.Helper()
	for _, f := range shellFragments(calls) {
		if strings.HasPrefix(f, "pm list packages") {
			return f
		}
	}
	t.Fatalf("no pm list packages shell fragment in calls: %+v", calls)
	return ""
}

// TestAppGroupLongHelpHasNoBrokenYLine guards the user-visible group help
// against the earlier `(or an interactive\ny)` escaping defect that rendered a
// stray "y)" line break in `spacepro app --help` and `spacepro schema`.
func TestAppGroupLongHelpHasNoBrokenYLine(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, _, _ := newAppTestApp(t, runner)
	root := cli.NewRootCommand(app)
	RegisterAppCommandsWithHooks(root, app, AppHooks{})
	var appCmd *cobra.Command
	for _, c := range root.Commands() {
		if c.Name() == "app" {
			appCmd = c
		}
	}
	if appCmd == nil {
		t.Fatal("app command not registered")
	}
	if strings.Contains(appCmd.Long, "interactive\ny)") || strings.Contains(appCmd.Long, `interactive\ny`) {
		t.Fatalf("app Long still contains broken interactive/y escape: %q", appCmd.Long)
	}
	if !strings.Contains(appCmd.Long, "[y/N] prompt") {
		t.Fatalf("app Long should contain the clean [y/N] wording: %q", appCmd.Long)
	}
}

func TestAppListNoDeviceExit3(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{Stdout: "List of devices attached\n"}, nil)
	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "list", "--json")
	if code != cli.ExitOffline {
		t.Fatalf("expected exit 3, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.OK || env.Error == nil || env.Error.Code != "NO_DEVICE" {
		t.Fatalf("expected NO_DEVICE error envelope, got %+v", env.Error)
	}
}

func TestAppInfoFullReport(t *testing.T) {
	runner := cli.NewFakeRunner()
	stubDevice(runner)
	runner.StubContains("pm path", cli.CmdResult{Stdout: demoPMPath}, nil)
	runner.StubContains("dumpsys package", cli.CmdResult{Stdout: dumpFixtureDemo("false", "1.0.0", 10)}, nil)
	runner.StubContains("ls -l", cli.CmdResult{Stdout: lsLongFixture}, nil)
	runner.StubContains("resolve-activity", cli.CmdResult{Stdout: resolveActivityFixture}, nil)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "info", "com.demo.app", "--device", mockSerial, "--json")
	if code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}
	env, data := decodeAppData[AppInfoResult](t, stdout)
	if !env.OK {
		t.Fatalf("envelope not OK: %+v", env.Error)
	}
	if data.MainActivity != "com.demo.app/.MainActivity" {
		t.Fatalf("main activity wrong: %q", data.MainActivity)
	}
	if data.APKSizeBytes != 12345678 || data.APKModified != "2026-12-01 10:00" {
		t.Fatalf("apk stat wrong: %d %q", data.APKSizeBytes, data.APKModified)
	}
	if data.Detail == nil || data.Detail.VersionName != "1.0.0" || data.Detail.VersionCode != 10 {
		t.Fatalf("detail wrong: %+v", data.Detail)
	}
	if len(data.Permissions) != 3 {
		t.Fatalf("expected 3 permission states, got %+v", data.Permissions)
	}
	var cam *PermissionState
	for i := range data.Permissions {
		if data.Permissions[i].Name == "android.permission.CAMERA" {
			cam = &data.Permissions[i]
		}
	}
	if cam == nil || cam.Granted || cam.Section != "runtime" {
		t.Fatalf("CAMERA state wrong: %+v", cam)
	}
}

func TestAppInfoMissingPackageExit2(t *testing.T) {
	runner := cli.NewFakeRunner()
	stubDevice(runner)
	runner.StubContains("pm path", cli.CmdResult{ExitCode: 1}, nil)
	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "info", "com.absent.app", "--device", mockSerial, "--json")
	if code != cli.ExitValidation {
		t.Fatalf("expected exit 2, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "PACKAGE_NOT_INSTALLED" {
		t.Fatalf("expected PACKAGE_NOT_INSTALLED, got %+v", env.Error)
	}
	// Exactly one JSON envelope on stdout.
	if strings.Count(strings.TrimSpace(stdout.String()), `"schema_version"`) != 1 {
		t.Fatalf("expected exactly one envelope, got: %s", stdout.String())
	}
}

func TestAppInvalidPackageAndMissingArgsExit2(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "info", "bad pkg!", "--json")
	if code != cli.ExitValidation {
		t.Fatalf("invalid package: expected exit 2, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "INVALID_PACKAGE_NAME" {
		t.Fatalf("expected INVALID_PACKAGE_NAME, got %+v", env.Error)
	}

	app2, stdout2, _ := newAppTestApp(t, cli.NewFakeRunner())
	code = executeApp(t, app2, AppHooks{}, "app", "grant", "com.demo.app", "--json")
	if code != cli.ExitValidation {
		t.Fatalf("grant missing perm: expected exit 2, got %d: %s", code, stdout2.String())
	}
}
