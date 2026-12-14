package app

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// readStubs registers the common read-only device queries a write command needs.
func readStubs(runner *cli.FakeRunner, pkg string) {
	stubDevice(runner)
	runner.StubContains("pm path", cli.CmdResult{Stdout: demoPMPath}, nil)
	runner.StubContains("dumpsys package", cli.CmdResult{
		Stdout: dumpFixtureDemo("false", "0.9.0", 9),
	}, nil)
	runner.StubContains("resolve-activity", cli.CmdResult{Stdout: resolveActivityFixture}, nil)
}

func TestInstallDryRunPlanHasNoWriteCall(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML)
	runner := cli.NewFakeRunner()
	readStubs(runner, "com.demo.app")

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "install", apk,
		"--device", mockSerial, "--replace", "--grant-all", "--dry-run", "--json")
	if code != cli.ExitOK {
		t.Fatalf("dry-run expected exit 0, got %d: %s", code, stdout.String())
	}
	env, data := decodeAppData[InstallResult](t, stdout)
	if !env.OK || !data.DryRun || data.Applied {
		t.Fatalf("unexpected install dry-run data: %+v", data)
	}
	if data.Diff == nil || data.Diff.Relation != "upgrade" {
		t.Fatalf("expected upgrade diff (local 10 vs installed 9), got %+v", data.Diff)
	}
	if len(data.PlannedCommands) != 1 || !strings.Contains(data.PlannedCommands[0], "install") ||
		!strings.Contains(data.PlannedCommands[0], "-r") || !strings.Contains(data.PlannedCommands[0], "-g") {
		t.Fatalf("planned install command wrong: %+v", data.PlannedCommands)
	}
	assertNoWriteCall(t, runner.Calls(), " install ", "install -r")
	// The install argv must never appear as a recorded adb subcommand.
	for _, argv := range adbArgvCalls(runner.Calls()) {
		for _, a := range argv {
			if a == "install" {
				t.Fatalf("install argv recorded during dry-run: %v", argv)
			}
		}
	}
}

func TestInstallRequiresConfirmExit4(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML)
	runner := cli.NewFakeRunner()
	readStubs(runner, "com.demo.app")

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "install", apk,
		"--device", mockSerial, "--replace", "--json")
	if code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected exit 4, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "CONFIRMATION_REQUIRED" {
		t.Fatalf("expected CONFIRMATION_REQUIRED, got %+v", env.Error)
	}
	for _, argv := range adbArgvCalls(runner.Calls()) {
		for _, a := range argv {
			if a == "install" {
				t.Fatalf("install argv recorded without confirm: %v", argv)
			}
		}
	}
}

func TestInstallConfirmedArgvAndDiff(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML)
	runner := cli.NewFakeRunner()
	readStubs(runner, "com.demo.app")
	runner.StubContains("install -r", cli.CmdResult{
		Stdout: "Performing Streamed Install\nSuccess\n",
	}, nil)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "install", apk,
		"--device", mockSerial, "--replace", "--grant-all", "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("confirmed install expected exit 0, got %d: %s", code, stdout.String())
	}
	_, data := decodeAppData[InstallResult](t, stdout)
	if !data.Applied || !strings.Contains(data.InstallOutput, "Success") {
		t.Fatalf("install not applied: %+v", data)
	}
	wantArgv := []string{"-s", mockSerial, "install", "-r", "-g", apk}
	var gotArgv []string
	for _, argv := range adbArgvCalls(runner.Calls()) {
		if len(argv) > 2 && argv[2] == "install" {
			gotArgv = argv
		}
	}
	if !reflect.DeepEqual(gotArgv, wantArgv) {
		t.Fatalf("install argv = %v, want %v", gotArgv, wantArgv)
	}
}

func TestInstallFailureRendersFailedEnvelope(t *testing.T) {
	apk := makeTestAPK(t, demoManifestXML)
	runner := cli.NewFakeRunner()
	readStubs(runner, "com.demo.app")
	runner.StubContains("install -r", cli.CmdResult{
		Stdout: "Performing Streamed Install\nFailure [INSTALL_FAILED_UPDATE_INCOMPATIBLE]\n",
	}, nil)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "install", apk,
		"--device", mockSerial, "--replace", "--confirm", "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("expected exit 1, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "APP_INSTALL_FAILED" {
		t.Fatalf("expected APP_INSTALL_FAILED, got %+v", env.Error)
	}
	var data InstallResult
	raw, _ := json.Marshal(env.Data)
	_ = json.Unmarshal(raw, &data)
	if data.Applied {
		t.Fatal("failed install must not be marked applied")
	}
}

func TestLaunchConfirmedTimingAndActivityFlag(t *testing.T) {
	runner := cli.NewFakeRunner()
	stubDevice(runner)
	runner.StubContains("resolve-activity", cli.CmdResult{Stdout: resolveActivityFixture}, nil)
	runner.StubContains("am start -W", cli.CmdResult{Stdout: amStartFixture}, nil)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "launch", "com.demo.app",
		"--device", mockSerial, "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("launch expected exit 0, got %d: %s", code, stdout.String())
	}
	_, data := decodeAppData[LaunchResult](t, stdout)
	if !data.Applied || data.TotalTimeMS != 412 || data.LaunchState != "COLD" ||
		data.Activity != "com.demo.app/.MainActivity" {
		t.Fatalf("launch result wrong: %+v", data)
	}
	fragments := shellFragments(runner.Calls())
	if !containsFragment(fragments, "am start -W -n com.demo.app/.MainActivity") {
		t.Fatalf("launch argv missing, fragments=%v", fragments)
	}

	// --activity .Other bypasses resolve and normalizes to pkg/.Other.
	runner2 := cli.NewFakeRunner()
	stubDevice(runner2)
	runner2.StubContains("am start -W", cli.CmdResult{Stdout: amStartFixture}, nil)
	app2, stdout2, _ := newAppTestApp(t, runner2)
	code = executeApp(t, app2, AppHooks{}, "app", "launch", "com.demo.app",
		"--device", mockSerial, "--activity", ".OtherActivity", "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("launch --activity expected exit 0, got %d: %s", code, stdout2.String())
	}
	fragments2 := shellFragments(runner2.Calls())
	if !containsFragment(fragments2, "am start -W -n com.demo.app/.OtherActivity") {
		t.Fatalf("activity flag argv wrong: %v", fragments2)
	}
}

func TestStopConfirmedWithBeforeAfterState(t *testing.T) {
	runner := cli.NewFakeRunner()
	dumpsysCount := 0
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		full := name + " " + strings.Join(args, " ")
		switch {
		case strings.Contains(full, "devices -l"):
			return cli.CmdResult{Stdout: devicesOutput}, nil
		case strings.Contains(full, "pm path"):
			return cli.CmdResult{Stdout: demoPMPath}, nil
		case strings.Contains(full, "dumpsys package"):
			dumpsysCount++
			stopped := "false"
			if dumpsysCount >= 2 {
				stopped = "true"
			}
			return cli.CmdResult{Stdout: dumpFixtureDemo(stopped, "1.0.0", 10)}, nil
		case strings.Contains(full, "am force-stop"):
			return cli.CmdResult{}, nil
		default:
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked " + full}, fmt.Errorf("unmocked %s", full)
		}
	}

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "stop", "com.demo.app",
		"--device", mockSerial, "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("stop expected exit 0, got %d: %s", code, stdout.String())
	}
	_, data := decodeAppData[StopResult](t, stdout)
	if !data.Applied || data.BeforeStopped == nil || *data.BeforeStopped ||
		data.AfterStopped == nil || !*data.AfterStopped {
		t.Fatalf("stop before/after wrong: %+v", data)
	}
	if !containsFragment(shellFragments(runner.Calls()), "am force-stop com.demo.app") {
		t.Fatalf("force-stop argv missing: %v", shellFragments(runner.Calls()))
	}
}

func TestUninstallKeepDataArgv(t *testing.T) {
	runner := cli.NewFakeRunner()
	readStubs(runner, "com.demo.app")
	runner.StubContains("pm uninstall", cli.CmdResult{Stdout: "Success\n"}, nil)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "uninstall", "com.demo.app",
		"--device", mockSerial, "--keep-data", "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("uninstall expected exit 0, got %d: %s", code, stdout.String())
	}
	_, data := decodeAppData[UninstallResult](t, stdout)
	if !data.Applied || !data.KeepData {
		t.Fatalf("uninstall result wrong: %+v", data)
	}
	if !containsFragment(shellFragments(runner.Calls()), "pm uninstall -k com.demo.app") {
		t.Fatalf("uninstall -k argv missing: %v", shellFragments(runner.Calls()))
	}

	// Without --keep-data the fragment has no -k.
	runner2 := cli.NewFakeRunner()
	readStubs(runner2, "com.demo.app")
	runner2.StubContains("pm uninstall", cli.CmdResult{Stdout: "Success\n"}, nil)
	app2, stdout2, _ := newAppTestApp(t, runner2)
	code = executeApp(t, app2, AppHooks{}, "app", "uninstall", "com.demo.app",
		"--device", mockSerial, "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("uninstall expected exit 0, got %d: %s", code, stdout2.String())
	}
	if !containsFragment(shellFragments(runner2.Calls()), "pm uninstall com.demo.app") {
		t.Fatalf("uninstall argv missing: %v", shellFragments(runner2.Calls()))
	}
}

func TestClearConfirmedArgv(t *testing.T) {
	runner := cli.NewFakeRunner()
	readStubs(runner, "com.demo.app")
	runner.StubContains("pm clear", cli.CmdResult{Stdout: "Success\n"}, nil)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "clear", "com.demo.app",
		"--device", mockSerial, "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("clear expected exit 0, got %d: %s", code, stdout.String())
	}
	_, data := decodeAppData[ClearResult](t, stdout)
	if !data.Applied {
		t.Fatalf("clear not applied: %+v", data)
	}
	if !containsFragment(shellFragments(runner.Calls()), "pm clear com.demo.app") {
		t.Fatalf("pm clear argv missing: %v", shellFragments(runner.Calls()))
	}
}

func TestGrantConfirmedBatchOrderAndAfterState(t *testing.T) {
	runner := cli.NewFakeRunner()
	dumpsysCount := 0
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		full := name + " " + strings.Join(args, " ")
		switch {
		case strings.Contains(full, "devices -l"):
			return cli.CmdResult{Stdout: devicesOutput}, nil
		case strings.Contains(full, "pm path"):
			return cli.CmdResult{Stdout: demoPMPath}, nil
		case strings.Contains(full, "dumpsys package"):
			dumpsysCount++
			if dumpsysCount == 1 {
				return cli.CmdResult{Stdout: dumpFixtureDemo("false", "1.0.0", 10)}, nil
			}
			return cli.CmdResult{Stdout: strings.ReplaceAll(dumpFixtureDemo("false", "1.0.0", 10), "granted=false", "granted=true")}, nil
		case strings.Contains(full, "pm grant"):
			return cli.CmdResult{}, nil
		default:
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked " + full}, fmt.Errorf("unmocked %s", full)
		}
	}

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "grant", "com.demo.app",
		"android.permission.CAMERA", "android.permission.RECORD_AUDIO",
		"--device", mockSerial, "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("grant expected exit 0, got %d: %s", code, stdout.String())
	}
	_, data := decodeAppData[GrantResult](t, stdout)
	if !data.Applied || len(data.Grants) != 2 {
		t.Fatalf("grant result wrong: %+v", data)
	}
	if data.Grants[0].GrantedBefore || data.Grants[0].GrantedAfter != true {
		t.Fatalf("grant state propagation wrong: %+v", data.Grants)
	}
	fragments := shellFragments(runner.Calls())
	want1 := "pm grant com.demo.app android.permission.CAMERA"
	want2 := "pm grant com.demo.app android.permission.RECORD_AUDIO"
	i1 := fragmentIndex(fragments, want1)
	i2 := fragmentIndex(fragments, want2)
	if i1 < 0 || i2 < 0 || i1 > i2 {
		t.Fatalf("grant argv order wrong: fragments=%v", fragments)
	}
}

// TestWriteCommandsRequireConfirmMatrix verifies every mutating leaf returns
// exit 4 without --confirm on a non-TTY and issues no write adb call.
func TestWriteCommandsRequireConfirmMatrix(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		markers []string
		stub    func(r *cli.FakeRunner)
	}{
		{
			name:    "stop",
			args:    []string{"app", "stop", "com.demo.app"},
			markers: []string{"am force-stop"},
			stub:    func(r *cli.FakeRunner) { readStubs(r, "com.demo.app") },
		},
		{
			name:    "uninstall",
			args:    []string{"app", "uninstall", "com.demo.app"},
			markers: []string{"pm uninstall"},
			stub:    func(r *cli.FakeRunner) { readStubs(r, "com.demo.app") },
		},
		{
			name:    "clear",
			args:    []string{"app", "clear", "com.demo.app"},
			markers: []string{"pm clear"},
			stub:    func(r *cli.FakeRunner) { readStubs(r, "com.demo.app") },
		},
		{
			name:    "launch",
			args:    []string{"app", "launch", "com.demo.app"},
			markers: []string{"am start"},
			stub: func(r *cli.FakeRunner) {
				stubDevice(r)
				r.StubContains("resolve-activity", cli.CmdResult{Stdout: resolveActivityFixture}, nil)
			},
		},
		{
			name:    "grant",
			args:    []string{"app", "grant", "com.demo.app", "android.permission.CAMERA"},
			markers: []string{"pm grant"},
			stub:    func(r *cli.FakeRunner) { readStubs(r, "com.demo.app") },
		},
		{
			name:    "install",
			args:    []string{"app", "install", "dummy.apk"},
			markers: []string{"install -r", " install "},
			stub: func(r *cli.FakeRunner) {
				stubDevice(r)
				r.StubContains("pm path", cli.CmdResult{Stdout: demoPMPath}, nil)
				r.StubContains("dumpsys package", cli.CmdResult{Stdout: dumpFixtureDemo("false", "0.9.0", 9)}, nil)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name+"-needs-confirm", func(t *testing.T) {
			runner := cli.NewFakeRunner()
			tc.stub(runner)
			apk := ""
			if tc.name == "install" {
				apk = makeTestAPK(t, demoManifestXML)
				tc.args[2] = apk
			}
			app, stdout, _ := newAppTestApp(t, runner)
			args := append(append([]string{}, tc.args...), "--device", mockSerial, "--json")
			code := executeApp(t, app, AppHooks{}, args...)
			if code != cli.ExitAuthOrConfirm {
				t.Fatalf("expected exit 4, got %d: %s", code, stdout.String())
			}
			env := decodeEnvelope(t, stdout)
			if env.Error == nil || env.Error.Code != "CONFIRMATION_REQUIRED" {
				t.Fatalf("expected CONFIRMATION_REQUIRED, got %+v", env.Error)
			}
			assertNoWriteCall(t, runner.Calls(), tc.markers...)
		})
	}
}

// TestWriteCommandsDryRunMatrix verifies --dry-run exits 0 and never issues
// the mutating adb call for each lifecycle leaf.
func TestWriteCommandsDryRunMatrix(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		markers []string
		stub    func(r *cli.FakeRunner)
	}{
		{"stop", []string{"app", "stop", "com.demo.app"}, []string{"am force-stop"}, func(r *cli.FakeRunner) { readStubs(r, "com.demo.app") }},
		{"uninstall", []string{"app", "uninstall", "com.demo.app"}, []string{"pm uninstall"}, func(r *cli.FakeRunner) { readStubs(r, "com.demo.app") }},
		{"clear", []string{"app", "clear", "com.demo.app"}, []string{"pm clear"}, func(r *cli.FakeRunner) { readStubs(r, "com.demo.app") }},
		{"launch", []string{"app", "launch", "com.demo.app"}, []string{"am start"}, func(r *cli.FakeRunner) {
			stubDevice(r)
			r.StubContains("resolve-activity", cli.CmdResult{Stdout: resolveActivityFixture}, nil)
		}},
		{"grant", []string{"app", "grant", "com.demo.app", "android.permission.CAMERA"}, []string{"pm grant"}, func(r *cli.FakeRunner) { readStubs(r, "com.demo.app") }},
	}
	for _, tc := range cases {
		t.Run(tc.name+"-dry-run", func(t *testing.T) {
			runner := cli.NewFakeRunner()
			tc.stub(runner)
			app, stdout, _ := newAppTestApp(t, runner)
			args := append(append([]string{}, tc.args...), "--device", mockSerial, "--dry-run", "--json")
			code := executeApp(t, app, AppHooks{}, args...)
			if code != cli.ExitOK {
				t.Fatalf("dry-run expected exit 0, got %d: %s", code, stdout.String())
			}
			env := decodeEnvelope(t, stdout)
			if !env.OK {
				t.Fatalf("dry-run envelope not OK: %+v", env.Error)
			}
			assertNoWriteCall(t, runner.Calls(), tc.markers...)
		})
	}
}

func containsFragment(fragments []string, want string) bool {
	return fragmentIndex(fragments, want) >= 0
}

func fragmentIndex(fragments []string, want string) int {
	for i, f := range fragments {
		if f == want {
			return i
		}
	}
	return -1
}

// TestLaunchErrorOnlyOutputFailsStructured covers the common `am start -W`
// failure shape: only an `Error: ... does not exist.` line, no Status row, and
// the FakeRunner returns nil error (mirroring adb shell not propagating the
// remote am exit code). The command must exit 1 with APP_LAUNCH_FAILED and
// applied=false instead of a false success.
func TestLaunchErrorOnlyOutputFailsStructured(t *testing.T) {
	runner := cli.NewFakeRunner()
	stubDevice(runner)
	runner.StubContains("resolve-activity", cli.CmdResult{Stdout: resolveActivityFixture}, nil)
	runner.StubContains("am start -W", cli.CmdResult{
		Stdout: "Error: Activity class {com.demo.app/.MainActivity} does not exist.\n",
	}, nil)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "launch", "com.demo.app",
		"--device", mockSerial, "--confirm", "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("error-only launch expected exit 1, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "APP_LAUNCH_FAILED" {
		t.Fatalf("expected APP_LAUNCH_FAILED envelope, got %+v", env.Error)
	}
	var data LaunchResult
	raw, _ := json.Marshal(env.Data)
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	if data.Applied {
		t.Fatal("failed launch must not be applied")
	}
	if data.Status != "" {
		t.Fatalf("Status should stay empty for error-only output, got %q", data.Status)
	}
	if !strings.Contains(data.Output, "does not exist") {
		t.Fatalf("launch output should carry the am error: %q", data.Output)
	}
}

// TestLaunchInternalClassComponentIsShellQuoted verifies Android internal
// class components containing `$` are single-quoted in the device shell
// fragment so mksh does not expand `$Inner`.
func TestLaunchInternalClassComponentIsShellQuoted(t *testing.T) {
	runner := cli.NewFakeRunner()
	stubDevice(runner)
	runner.StubContains("am start -W", cli.CmdResult{Stdout: amStartFixture}, nil)

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "launch", "com.demo.app",
		"--device", mockSerial, "--activity", "com.demo.app/.Main$Inner",
		"--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("internal-class launch expected exit 0, got %d: %s", code, stdout.String())
	}
	_, data := decodeAppData[LaunchResult](t, stdout)
	if data.Activity != "com.demo.app/.Main$Inner" {
		t.Fatalf("activity echoed wrong: %q", data.Activity)
	}
	fragments := shellFragments(runner.Calls())
	want := "am start -W -n 'com.demo.app/.Main$Inner'"
	if !containsFragment(fragments, want) {
		t.Fatalf("expected quoted fragment %q in %v", want, fragments)
	}
}

// TestGrantPartialFailurePerItemStatus verifies a batch where the first grant
// succeeds and the second (a non-runtime permission) fails with a
// SecurityException: the envelope is APP_GRANT_FAILED exit 1, the first item
// is status=ok/planned=false and the failed item is status=failed with its
// output; unattempted items would remain planned.
func TestGrantPartialFailurePerItemStatus(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		full := name + " " + strings.Join(args, " ")
		switch {
		case strings.Contains(full, "devices -l"):
			return cli.CmdResult{Stdout: devicesOutput}, nil
		case strings.Contains(full, "pm path"):
			return cli.CmdResult{Stdout: demoPMPath}, nil
		case strings.Contains(full, "dumpsys package"):
			return cli.CmdResult{Stdout: dumpFixtureDemo("false", "1.0.0", 10)}, nil
		case strings.Contains(full, "pm grant"):
			if strings.Contains(full, "android.permission.INTERNET") {
				return cli.CmdResult{Stdout: "java.lang.SecurityException: Permission android.permission.INTERNET is not a changeable permission type\n"}, nil
			}
			return cli.CmdResult{}, nil // CAMERA grant silent success
		default:
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked " + full}, fmt.Errorf("unmocked %s", full)
		}
	}

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "grant", "com.demo.app",
		"android.permission.CAMERA", "android.permission.INTERNET",
		"--device", mockSerial, "--confirm", "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("partial grant failure expected exit 1, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "APP_GRANT_FAILED" {
		t.Fatalf("expected APP_GRANT_FAILED, got %+v", env.Error)
	}
	var data GrantResult
	raw, _ := json.Marshal(env.Data)
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	if data.Applied {
		t.Fatal("partial failure must not set Applied")
	}
	if len(data.Grants) != 2 {
		t.Fatalf("expected 2 grant items, got %+v", data.Grants)
	}
	okItem, failItem := data.Grants[0], data.Grants[1]
	if okItem.Permission != "android.permission.CAMERA" || okItem.Status != "ok" || okItem.Planned {
		t.Fatalf("first grant should be ok/not-planned: %+v", okItem)
	}
	if failItem.Permission != "android.permission.INTERNET" || failItem.Status != "failed" || failItem.Planned {
		t.Fatalf("failed grant should be status=failed and not planned: %+v", failItem)
	}
	if !strings.Contains(failItem.Output, "SecurityException") {
		t.Fatalf("failed item should carry the error output: %+v", failItem)
	}
	// Snake_case per-item status is present in the raw JSON map.
	var rawMap map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &rawMap); err != nil {
		t.Fatal(err)
	}
	dataMap := rawMap["data"].(map[string]any)
	grantsMap := dataMap["grants"].([]any)
	second := grantsMap[1].(map[string]any)
	if second["status"] != "failed" {
		t.Fatalf("expected snake_case status=failed in raw JSON, got %v", second["status"])
	}
}

// TestGrantPartialFailureHumanRender checks the human table renders per-item
// OK/FAIL badges and the failed item's output instead of hardcoding OK/planned.
func TestGrantPartialFailureHumanRender(t *testing.T) {
	res := GrantResult{
		Package: "com.demo.app",
		Grants: []GrantItem{
			{Permission: "android.permission.CAMERA", GrantedBefore: false, Planned: false, Status: "ok", GrantedAfter: true},
			{Permission: "android.permission.INTERNET", GrantedBefore: true, Planned: false, Status: "failed",
				Output: "java.lang.SecurityException: not a changeable permission type"},
			{Permission: "android.permission.RECORD_AUDIO", GrantedBefore: false, Planned: true, Status: "planned"},
		},
	}
	var buf strings.Builder
	renderGrantHuman(&cli.App{}, &buf, false, res)
	out := buf.String()
	for _, want := range []string{
		"[OK]", "android.permission.CAMERA", "granted",
		"[FAIL]", "android.permission.INTERNET", "failed", "SecurityException",
		"[WARN]", "android.permission.RECORD_AUDIO", "planned",
		"Partial Failure",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("human grant output missing %q\noutput:\n%s", want, out)
		}
	}
}

// TestGrantConfirmationNextCommandIsConcrete asserts the CONFIRMATION_REQUIRED
// envelope's next_commands is a directly re-runnable command with the real
// package and permissions instead of the `<perm...>` placeholder.
func TestGrantConfirmationNextCommandIsConcrete(t *testing.T) {
	runner := cli.NewFakeRunner()
	readStubs(runner, "com.demo.app")

	app, stdout, _ := newAppTestApp(t, runner)
	code := executeApp(t, app, AppHooks{}, "app", "grant", "com.demo.app",
		"android.permission.CAMERA", "android.permission.INTERNET",
		"--device", mockSerial, "--json")
	if code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected exit 4, got %d: %s", code, stdout.String())
	}
	env := decodeEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "CONFIRMATION_REQUIRED" {
		t.Fatalf("expected CONFIRMATION_REQUIRED, got %+v", env.Error)
	}
	want := "spacepro app grant com.demo.app android.permission.CAMERA android.permission.INTERNET --confirm"
	if len(env.Error.NextCommands) != 1 || env.Error.NextCommands[0] != want {
		t.Fatalf("next_commands = %v, want [%s]", env.Error.NextCommands, want)
	}
}
