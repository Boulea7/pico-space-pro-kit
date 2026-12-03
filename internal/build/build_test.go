package build

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/toolchain"
)

const passingJUnit = `<?xml version="1.0" encoding="UTF-8"?>
<testsuite name="com.example.FooTest" tests="2" skipped="1" failures="0" errors="0">
  <testcase name="a" classname="com.example.FooTest" time="0.1"/>
  <testcase name="b" classname="com.example.FooTest" time="0.2">
    <skipped/>
  </testcase>
</testsuite>`

const failingJUnit = `<?xml version="1.0" encoding="UTF-8"?>
<testsuite name="com.example.FooTest" tests="2" skipped="0" failures="1" errors="0">
  <testcase name="a" classname="com.example.FooTest" time="0.1"/>
  <testcase name="b" classname="com.example.FooTest" time="0.2">
    <failure message="expected 1 but was 2">assertion failed</failure>
  </testcase>
</testsuite>`

type buildFixture struct {
	home     string
	cache    string
	project  string
	sdkRoot  string
	apkPath  string
	apkData  []byte
	junitXML string
}

func writeTestFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func newAndroidFixture(t *testing.T, junitXML string, apkData []byte) *buildFixture {
	t.Helper()
	root := t.TempDir()
	fx := &buildFixture{
		home:    filepath.Join(root, "home"),
		cache:   filepath.Join(root, "cache"),
		project: filepath.Join(root, "project"),
	}

	// Fake JDK installs discovered via the temp HOME mise layout.
	writeTestFile(t, filepath.Join(fx.home, ".local/share/mise/installs/java/temurin-17.0.21.1+2/bin/java"), "dummy", 0o644)
	writeTestFile(t, filepath.Join(fx.home, ".local/share/mise/installs/java/temurin-21.0.13.1+2.0.LTS/bin/java"), "dummy", 0o644)

	// Fake Android SDK.
	fx.sdkRoot = filepath.Join(fx.home, "Library/Android/sdk")
	writeTestFile(t, filepath.Join(fx.sdkRoot, "platform-tools/adb"), "dummy", 0o644)
	writeTestFile(t, filepath.Join(fx.sdkRoot, "build-tools/35.0.0/aapt2"), "dummy", 0o644)
	writeTestFile(t, filepath.Join(fx.sdkRoot, "platforms/android-35/android.jar"), "dummy", 0o644)

	// Minimal Gradle project.
	writeTestFile(t, filepath.Join(fx.project, "gradlew"), "#!/bin/sh\nexit 0\n", 0o755)
	writeTestFile(t, filepath.Join(fx.project, "settings.gradle.kts"), `rootProject.name = "vibelab-starter"`+"\n", 0o644)
	writeTestFile(t, filepath.Join(fx.project, "build.gradle.kts"), `plugins { id("com.android.application") }`+"\n", 0o644)
	writeTestFile(t, filepath.Join(fx.project, "gradle/wrapper/gradle-wrapper.properties"),
		"distributionUrl=https\\://services.gradle.org/distributions/gradle-8.13-bin.zip\n", 0o644)

	// JUnit XML is produced by the fake Gradle run (see writeGradleJUnitReports)
	// into the variant-specific test-results directory, mirroring real Gradle.
	// Stale/other-variant reports are added explicitly by regression tests.
	fx.junitXML = junitXML

	// Pre-existing APK artifact with deterministic bytes.
	if apkData == nil {
		apkData = []byte("fake-apk-bytes-for-sha256-test-0123456789")
	}
	fx.apkData = apkData
	fx.apkPath = filepath.Join(fx.project, "app/build/outputs/apk/debug/app-debug.apk")
	writeTestFile(t, fx.apkPath, string(apkData), 0o644)
	return fx
}

func newGoFixture(t *testing.T) (project, binary string) {
	t.Helper()
	project = filepath.Join(t.TempDir(), "goapp")
	writeTestFile(t, filepath.Join(project, "go.mod"), "module example.com/fakegoapp\n\ngo 1.24\n", 0o644)
	binary = filepath.Join(project, "build", "fakegoapp")
	writeTestFile(t, binary, "fake-go-binary-bytes", 0o755)
	return project, binary
}

type buildHarness struct {
	t       *testing.T
	fx      *buildFixture
	runner  *cli.FakeRunner
	app     *cli.App
	out     bytes.Buffer
	errOut  bytes.Buffer
	gradle  cli.CmdResult
	gradleE error
	goFail  bool
}

func newBuildHarness(t *testing.T, fx *buildFixture) *buildHarness {
	t.Helper()
	h := &buildHarness{t: t, fx: fx, runner: cli.NewFakeRunner()}
	h.runner.Handler = h.handle
	h.gradle = cli.CmdResult{
		ExitCode: 0,
		Stdout:   "BUILD SUCCESSFUL in 1s\n> Task :app:testDebugUnitTest\n> Task :app:assembleDebug\n",
	}
	h.app = &cli.App{
		Runner: h.runner,
		In:     strings.NewReader(""),
		Out:    &h.out,
		ErrOut: &h.errOut,
		Getenv: func(key string) string {
			switch key {
			case "HOME":
				return fx.home
			case "SPACEPRO_CACHE_DIR":
				return fx.cache
			default:
				return ""
			}
		},
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.3.0",
	}
	return h
}

func (h *buildHarness) handle(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
	base := filepath.Base(name)
	switch {
	case base == "java" || strings.HasSuffix(name, "/bin/java"):
		if strings.Contains(name, "temurin-21") {
			return cli.CmdResult{Stderr: `openjdk version "21.0.13" 2025-01-21` + "\n"}, nil
		}
		return cli.CmdResult{Stderr: `openjdk version "17.0.21" 2024-07-16` + "\n"}, nil
	case base == "adb":
		return cli.CmdResult{Stdout: "Android Debug Bridge version 1.0.41\nVersion 35.0.0-1234\n"}, nil
	case base == "pico-cli":
		return cli.CmdResult{Stdout: "1.0.0\n"}, nil
	case base == "aapt2":
		return cli.CmdResult{Stdout: "package: name='com.example.vibelab' versionCode='1' versionName='0.1.0'\n"}, nil
	case strings.HasSuffix(name, "gradlew"):
		h.writeGradleJUnitReports(args)
		return h.gradle, h.gradleE
	case base == "go":
		if h.goFail && containsArg(args, "test") {
			return cli.CmdResult{ExitCode: 1, Stdout: "--- FAIL: TestSomething\nFAIL\nexit status 1\n"}, nil
		}
		return cli.CmdResult{ExitCode: 0, Stdout: "ok  example.com/fakegoapp  0.12s\n"}, nil
	default:
		return cli.CmdResult{ExitCode: 1, Stderr: "unmocked command: " + name + " " + strings.Join(args, " ")},
			fmt.Errorf("unmocked command %s", name)
	}
}

func containsArg(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}

// writeGradleJUnitReports simulates Gradle emitting the fixture JUnit XML into
// the test-results/<TaskName> directory for every UnitTest task in the argv.
// Files are created during the (fake) stage run, so the pre-run snapshot sees
// them as new reports.
func (h *buildHarness) writeGradleJUnitReports(args []string) {
	if h.fx == nil || strings.TrimSpace(h.fx.junitXML) == "" {
		return
	}
	for _, a := range args {
		if !strings.Contains(a, "UnitTest") {
			continue
		}
		reportPath := filepath.Join(h.fx.project, "app", "build", "test-results", a, "TEST-com.example.FooTest.xml")
		writeTestFile(h.t, reportPath, h.fx.junitXML, 0o644)
	}
}

// writeStaleJUnitReport places a TEST-*.xml report with an old modification
// time, simulating a leftover from a previous build or another variant.
func writeStaleJUnitReport(t *testing.T, project, taskDir, fileName, xml string) string {
	t.Helper()
	path := filepath.Join(project, "app", "build", "test-results", taskDir, fileName)
	writeTestFile(t, path, xml, 0o644)
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatalf("chtimes stale report: %v", err)
	}
	return path
}

func (h *buildHarness) run(args ...string) int {
	root := cli.NewRootCommand(h.app)
	RegisterAppCommands(root, h.app)
	root.SetArgs(append([]string{"app", "build"}, args...))
	return cli.Execute(root, h.app)
}

type buildEnvelope struct {
	OK    bool             `json:"ok"`
	Data  BuildResult      `json:"data"`
	Error *cli.ErrorDetail `json:"error"`
}

func decodeBuildEnvelope(t *testing.T, h *buildHarness) buildEnvelope {
	t.Helper()
	var env buildEnvelope
	if err := json.Unmarshal(h.out.Bytes(), &env); err != nil {
		t.Fatalf("decode build envelope: %v\nstdout=%s\nstderr=%s", err, h.out.String(), h.errOut.String())
	}
	return env
}

func sha256Hex(t *testing.T, data []byte) string {
	t.Helper()
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestMapAndroidTask(t *testing.T) {
	cases := []struct {
		task    string
		variant string
		want    string
	}{
		{"test", "debug", "testDebugUnitTest"},
		{"test", "release", "testReleaseUnitTest"},
		{"assemble", "debug", "assembleDebug"},
		{"assemble", "release", "assembleRelease"},
		{"lint", "debug", "lintDebug"},
		{"  test  ", "Debug", "testDebugUnitTest"},
		{"customTask", "debug", "customTask"},
	}
	for _, tc := range cases {
		if got := mapAndroidTask(tc.task, tc.variant); got != tc.want {
			t.Errorf("mapAndroidTask(%q,%q)=%q want %q", tc.task, tc.variant, got, tc.want)
		}
	}
}

func TestDetectTargetAndValidation(t *testing.T) {
	fx := newAndroidFixture(t, passingJUnit, nil)
	if target, err := detectTarget("", fx.project); err != nil || target != targetAndroid {
		t.Fatalf("android auto-detect = %q, %v", target, err)
	}
	if target, err := detectTarget("android", fx.project); err != nil || target != targetAndroid {
		t.Fatalf("explicit android = %q, %v", target, err)
	}
	if _, err := detectTarget("ios", fx.project); cli.ExitCodeOf(err) != cli.ExitValidation {
		t.Fatalf("invalid target should exit 2, got %v", err)
	}
	if _, err := detectTarget("go", fx.project); cli.ExitCodeOf(err) != cli.ExitValidation {
		t.Fatalf("go on android project should exit 2, got %v", err)
	}
	goProject, _ := newGoFixture(t)
	if target, err := detectTarget("", goProject); err != nil || target != targetGo {
		t.Fatalf("go auto-detect = %q, %v", target, err)
	}
	empty := t.TempDir()
	if _, err := detectTarget("", empty); cli.ExitCodeOf(err) != cli.ExitValidation {
		t.Fatalf("empty project should be NO_BUILD_SYSTEM exit 2, got %v", err)
	}
	both := t.TempDir()
	writeTestFile(t, filepath.Join(both, "go.mod"), "module x\n", 0o644)
	writeTestFile(t, filepath.Join(both, "gradlew"), "#!/bin/sh\n", 0o755)
	if _, err := detectTarget("", both); cli.ExitCodeOf(err) != cli.ExitValidation {
		t.Fatalf("ambiguous project should exit 2, got %v", err)
	}
	if _, err := validateProject(filepath.Join(t.TempDir(), "missing")); cli.ExitCodeOf(err) != cli.ExitValidation {
		t.Fatalf("missing project dir should exit 2, got %v", err)
	}
	if got := goBinaryName(goProject); got != "fakegoapp" {
		t.Fatalf("goBinaryName = %q want fakegoapp", got)
	}
	if got := sanitizeName("My Cool App/v1"); got != "My-Cool-App-v1" {
		t.Fatalf("sanitizeName = %q", got)
	}
	if tasks := parseTaskList(" test, assemble ,,,lint "); len(tasks) != 3 || tasks[0] != "test" || tasks[2] != "lint" {
		t.Fatalf("parseTaskList wrong: %v", tasks)
	}
}

func TestAppBuildDryRunPrintsPlanWithoutExecuting(t *testing.T) {
	fx := newAndroidFixture(t, passingJUnit, nil)
	h := newBuildHarness(t, fx)
	code := h.run("--project", fx.project, "--jdk", "17", "--dry-run", "--json")
	if code != cli.ExitOK {
		t.Fatalf("dry-run exit=%d stderr=%s stdout=%s", code, h.errOut.String(), h.out.String())
	}
	env := decodeBuildEnvelope(t, h)
	if !env.OK {
		t.Fatalf("expected ok envelope: %+v", env.Error)
	}
	r := env.Data
	if !r.DryRun || r.Status != "planned" || r.Target != "android" || r.Variant != "debug" {
		t.Fatalf("unexpected dry-run result: %+v", r)
	}
	if len(r.Tasks) != 2 || r.Tasks[0] != "test" || r.Tasks[1] != "assemble" {
		t.Fatalf("default tasks wrong: %v", r.Tasks)
	}
	if len(r.Commands) != 1 || len(r.Command) == 0 {
		t.Fatalf("expected one android command, got %+v", r.Commands)
	}
	argv := r.Command
	if argv[0] != filepath.Join(fx.project, "gradlew") {
		t.Fatalf("primary command should be project gradlew, got %q", argv[0])
	}
	joined := strings.Join(argv, " ")
	for _, want := range []string{"-p", fx.project, "testDebugUnitTest", "assembleDebug", "--console=plain"} {
		if !containsArg(argv, want) && !strings.Contains(joined, want) {
			t.Fatalf("planned argv missing %q: %v", want, argv)
		}
	}
	if containsArg(argv, "--offline") {
		t.Fatalf("offline flag must not appear without --offline: %v", argv)
	}
	if r.Env["JAVA_HOME"] == "" || !strings.Contains(r.Env["JAVA_HOME"], "temurin-17") {
		t.Fatalf("JAVA_HOME not resolved to JDK17: %+v", r.Env)
	}
	if r.Env["ANDROID_HOME"] != fx.sdkRoot || r.Env["ANDROID_SDK_ROOT"] != fx.sdkRoot {
		t.Fatalf("Android env wrong: %+v", r.Env)
	}
	if !strings.Contains(r.Env["PATH"], filepath.Join(r.Env["JAVA_HOME"], "bin")) ||
		!strings.Contains(r.Env["PATH"], filepath.Join(fx.sdkRoot, "platform-tools")) {
		t.Fatalf("PATH prepend missing: %s", r.Env["PATH"])
	}
	if !strings.HasPrefix(r.LockPath, filepath.Join(fx.cache, "locks", "build-")) || !strings.HasSuffix(r.LockPath, ".lock") {
		t.Fatalf("lock path wrong: %s", r.LockPath)
	}
	if r.LogPath != "" {
		t.Fatalf("dry-run must not create a log path: %s", r.LogPath)
	}
	for _, c := range h.runner.Calls() {
		if strings.HasSuffix(c.Name, "gradlew") {
			t.Fatalf("dry-run must not execute gradlew, recorded: %+v", c)
		}
	}
	if _, err := os.Stat(r.LockPath); !os.IsNotExist(err) {
		t.Fatalf("dry-run must not create the lock file, stat err=%v", err)
	}

	// --offline is reflected in the planned argv.
	h2 := newBuildHarness(t, fx)
	code = h2.run("--project", fx.project, "--jdk", "21", "--dry-run", "--offline", "--json")
	if code != cli.ExitOK {
		t.Fatalf("offline dry-run exit=%d: %s", code, h2.errOut.String())
	}
	env2 := decodeBuildEnvelope(t, h2)
	if !containsArg(env2.Data.Command, "--offline") {
		t.Fatalf("expected --offline in argv: %v", env2.Data.Command)
	}
	if !strings.Contains(env2.Data.Env["JAVA_HOME"], "temurin-21") {
		t.Fatalf("--jdk 21 should select temurin-21: %s", env2.Data.Env["JAVA_HOME"])
	}
}

func TestAppBuildAndroidSuccessReportsTestsAndAPK(t *testing.T) {
	apkData := []byte("unique-apk-bytes-for-hash-" + strings.Repeat("a", 32))
	fx := newAndroidFixture(t, passingJUnit, apkData)
	h := newBuildHarness(t, fx)
	logDir := filepath.Join(t.TempDir(), "custom-logs")
	code := h.run("--project", fx.project, "--jdk", "17", "--log-dir", logDir, "--json")
	if code != cli.ExitOK {
		t.Fatalf("build exit=%d stderr=%s stdout=%s", code, h.errOut.String(), h.out.String())
	}
	env := decodeBuildEnvelope(t, h)
	if !env.OK || env.Error != nil {
		t.Fatalf("expected success envelope: %+v", env.Error)
	}
	r := env.Data
	if r.Status != "success" {
		t.Fatalf("status = %q, summary=%s", r.Status, r.Summary)
	}
	if r.Tests == nil || r.Tests.Total != 2 || r.Tests.Passed != 1 || r.Tests.Skipped != 1 || r.Tests.Failed != 0 {
		t.Fatalf("test stats wrong: %+v", r.Tests)
	}
	if len(r.Artifacts) != 1 {
		t.Fatalf("expected 1 APK artifact, got %+v", r.Artifacts)
	}
	art := r.Artifacts[0]
	if art.Kind != "apk" || art.Variant != "debug" || art.Path != fx.apkPath {
		t.Fatalf("artifact identity wrong: %+v", art)
	}
	if art.Bytes != int64(len(apkData)) || art.SHA256 != sha256Hex(t, apkData) {
		t.Fatalf("artifact hash/size wrong: bytes=%d sha=%s", art.Bytes, art.SHA256)
	}
	if art.Package != "com.example.vibelab" {
		t.Fatalf("package from aapt2 wrong: %q", art.Package)
	}
	if r.LogPath == "" || !strings.HasPrefix(r.LogPath, logDir) {
		t.Fatalf("log path should live under --log-dir %s: %s", logDir, r.LogPath)
	}
	logContent, err := os.ReadFile(r.LogPath)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	if !strings.Contains(string(logContent), "BUILD SUCCESSFUL") || !strings.Contains(string(logContent), "testDebugUnitTest") {
		t.Fatalf("log missing build output/command:\n%s", string(logContent))
	}
	if _, err := os.Stat(r.LockPath); err != nil {
		t.Fatalf("lock file should exist during/after build: %v", err)
	}
	// Lock is released after the command returns.
	if busy, err := TryAcquireLock(r.LockPath); err != nil {
		t.Fatalf("lock should be released after build: %v", err)
	} else {
		_ = busy.Release()
	}

	var gradleCall *cli.RecordedCall
	var aaptCall *cli.RecordedCall
	calls := h.runner.Calls()
	for i := range calls {
		c := calls[i]
		if strings.HasSuffix(c.Name, "gradlew") {
			gradleCall = &calls[i]
		}
		if filepath.Base(c.Name) == "aapt2" {
			aaptCall = &calls[i]
		}
	}
	if gradleCall == nil {
		t.Fatalf("gradlew was never invoked: %+v", calls)
	}
	if !containsArg(gradleCall.Args, "testDebugUnitTest") || !containsArg(gradleCall.Args, "assembleDebug") {
		t.Fatalf("gradle args wrong: %v", gradleCall.Args)
	}
	sawJDKEnv := false
	for _, e := range gradleCall.Env {
		if strings.HasPrefix(e, "JAVA_HOME=") && strings.Contains(e, "temurin-17") {
			sawJDKEnv = true
		}
	}
	if !sawJDKEnv {
		t.Fatalf("gradle call missing injected JAVA_HOME env: %+v", gradleCall.Env)
	}
	if aaptCall == nil || len(aaptCall.Args) < 3 || aaptCall.Args[0] != "dump" || aaptCall.Args[1] != "badging" || aaptCall.Args[2] != fx.apkPath {
		t.Fatalf("aapt2 badging call wrong: %+v", aaptCall)
	}
}

func TestAppBuildTestFailureMapsToExit1(t *testing.T) {
	fx := newAndroidFixture(t, failingJUnit, nil)
	h := newBuildHarness(t, fx)
	h.gradle = cli.CmdResult{ExitCode: 1, Stderr: "FAILURE: Build failed with an exception.\n> Task :app:testDebugUnitTest FAILED\n"}
	code := h.run("--project", fx.project, "--jdk", "17", "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("test failure should map to exit 1 (TESTS_FAILED code), got %d stderr=%s", code, h.errOut.String())
	}
	env := decodeBuildEnvelope(t, h)
	if env.OK || env.Error == nil || env.Error.Code != "TESTS_FAILED" {
		t.Fatalf("expected TESTS_FAILED envelope, got ok=%v error=%+v", env.OK, env.Error)
	}
	if env.Error.Category != cli.CategoryRuntime {
		t.Fatalf("TESTS_FAILED category should be runtime, got %q", env.Error.Category)
	}
	if env.Data.Status != "failed" || env.Data.Tests == nil || env.Data.Tests.Failed != 1 {
		t.Fatalf("failure result data wrong: %+v tests=%+v", env.Data.Status, env.Data.Tests)
	}
	if env.Data.LogPath == "" {
		t.Fatal("failure envelope must carry log_path")
	}
	logContent, err := os.ReadFile(env.Data.LogPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(logContent), "testDebugUnitTest FAILED") {
		t.Fatalf("log should contain failure summary: %s", string(logContent))
	}
}

func TestAppBuildCompileFailureMapsToExit1(t *testing.T) {
	fx := newAndroidFixture(t, passingJUnit, nil)
	h := newBuildHarness(t, fx)
	h.gradle = cli.CmdResult{ExitCode: 1, Stderr: "e: file:App.kt:42:5 Unresolved reference: foo\nBUILD FAILED"}
	code := h.run("--project", fx.project, "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("build failure should map to exit 1, got %d", code)
	}
	env := decodeBuildEnvelope(t, h)
	if env.OK || env.Error == nil || env.Error.Code != "BUILD_FAILED" {
		t.Fatalf("expected BUILD_FAILED, got %+v", env.Error)
	}
	if !strings.Contains(env.Data.LogTail, "Unresolved reference") {
		t.Fatalf("log tail should carry failure summary: %q", env.Data.LogTail)
	}
}

func TestAppBuildMissingToolchainExit3(t *testing.T) {
	fx := newAndroidFixture(t, passingJUnit, nil)
	h := newBuildHarness(t, fx)

	// Planning boundary with an empty resolved report -> TOOLCHAIN_MISSING.
	_, err := planBuild(h.app, Options{Project: fx.project, Variant: variantDebug, Tasks: "test,assemble"},
		fx.project, targetAndroid, []string{"test", "assemble"}, fx.cache, filepath.Join(fx.cache, "logs"),
		LockPath(fx.cache, fx.project), &toolchain.Report{})
	if cli.ExitCodeOf(err) != cli.ExitOffline {
		t.Fatalf("empty toolchain report should yield exit 3, got %v", err)
	}
	if ce := cli.AsCLIError(err); ce.Detail.Code != "TOOLCHAIN_MISSING" {
		t.Fatalf("expected TOOLCHAIN_MISSING code, got %+v", ce.Detail)
	}

	// Command-level: a Go project with no `go` binary in the fake runner -> exit 3.
	goProject, _ := newGoFixture(t)
	gh := newBuildHarness(t, &buildFixture{home: t.TempDir(), cache: t.TempDir(), project: goProject})
	gh.runner.Binaries = map[string]string{}
	code := gh.run("--project", goProject, "--target", "go", "--tasks", "test", "--json")
	if code != cli.ExitOffline {
		t.Fatalf("missing go toolchain should exit 3, got %d stdout=%s", code, gh.out.String())
	}
	env := decodeBuildEnvelope(t, gh)
	if env.Error == nil || env.Error.Code != "TOOLCHAIN_MISSING" {
		t.Fatalf("expected TOOLCHAIN_MISSING envelope, got %+v", env.Error)
	}
}

func TestAppBuildGoSuccess(t *testing.T) {
	project, binary := newGoFixture(t)
	binaryData, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	fx := &buildFixture{home: t.TempDir(), cache: t.TempDir(), project: project}
	h := newBuildHarness(t, fx)
	h.runner.Binaries["go"] = "/usr/local/bin/go"
	code := h.run("--project", project, "--target", "go", "--tasks", "test,assemble", "--json")
	if code != cli.ExitOK {
		t.Fatalf("go build exit=%d stderr=%s stdout=%s", code, h.errOut.String(), h.out.String())
	}
	env := decodeBuildEnvelope(t, h)
	if !env.OK {
		t.Fatalf("go build failed envelope: %+v", env.Error)
	}
	r := env.Data
	if r.Target != "go" || len(r.Stages) != 2 || r.Stages[0].Name != "go-test" || r.Stages[1].Name != "go-build" {
		t.Fatalf("go stages wrong: %+v", r.Stages)
	}
	testArgv := r.Commands[0]
	if testArgv[1] != "test" || !containsArg(testArgv, "-C") || !containsArg(testArgv, project) || !containsArg(testArgv, "./...") {
		t.Fatalf("go test argv wrong: %v", testArgv)
	}
	buildArgv := r.Commands[1]
	for _, want := range []string{"build", "-trimpath", "-ldflags=-s -w", "-o", binary, "."} {
		if !containsArg(buildArgv, want) {
			t.Fatalf("go build argv missing %q: %v", want, buildArgv)
		}
	}
	if r.Env["CGO_ENABLED"] != "0" {
		t.Fatalf("CGO_ENABLED must be pinned to 0: %+v", r.Env)
	}
	if len(r.Artifacts) != 1 || r.Artifacts[0].Kind != "binary" || r.Artifacts[0].Path != binary {
		t.Fatalf("go artifact wrong: %+v", r.Artifacts)
	}
	if r.Artifacts[0].SHA256 != sha256Hex(t, binaryData) {
		t.Fatalf("go binary hash wrong")
	}
	sawGoTest, sawGoBuild := false, false
	for _, c := range h.runner.Calls() {
		if filepath.Base(c.Name) != "go" {
			continue
		}
		if containsArg(c.Args, "test") {
			sawGoTest = true
		}
		if containsArg(c.Args, "build") {
			sawGoBuild = true
		}
	}
	if !sawGoTest || !sawGoBuild {
		t.Fatalf("expected go test and go build calls, calls=%+v", h.runner.Calls())
	}
}

func TestAppBuildGoTestFailureExit1(t *testing.T) {
	project, _ := newGoFixture(t)
	fx := &buildFixture{home: t.TempDir(), cache: t.TempDir(), project: project}
	h := newBuildHarness(t, fx)
	h.runner.Binaries["go"] = "/usr/local/bin/go"
	h.goFail = true
	code := h.run("--project", project, "--target", "go", "--tasks", "test", "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("go test failure should exit 1, got %d", code)
	}
	env := decodeBuildEnvelope(t, h)
	if env.Error == nil || env.Error.Code != "TESTS_FAILED" {
		t.Fatalf("expected TESTS_FAILED, got %+v", env.Error)
	}
}

func TestAppBuildNDJSONStreamEndsWithEnvelope(t *testing.T) {
	fx := newAndroidFixture(t, passingJUnit, nil)
	h := newBuildHarness(t, fx)
	code := h.run("--project", fx.project, "--jdk", "17", "--ndjson")
	if code != cli.ExitOK {
		t.Fatalf("ndjson build exit=%d stderr=%s", code, h.errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(h.out.String()), "\n")
	if len(lines) < 2 {
		t.Fatalf("expected phase events plus final envelope, got %d lines: %s", len(lines), h.out.String())
	}
	sawPhase := false
	for i, line := range lines {
		var obj map[string]any
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			t.Fatalf("line %d not JSON: %v (%s)", i, err, line)
		}
		if i < len(lines)-1 {
			if obj["type"] == "phase" {
				sawPhase = true
			}
		} else {
			if obj["schema_version"] != cli.SchemaVersion || obj["ok"] != true {
				t.Fatalf("last line must be the OK envelope: %s", line)
			}
			data, _ := obj["data"].(map[string]any)
			if data["status"] != "success" {
				t.Fatalf("final envelope data status wrong: %s", line)
			}
		}
	}
	if !sawPhase {
		t.Fatalf("expected at least one phase event line: %s", h.out.String())
	}
}

func TestAppBuildFlagValidationExit2(t *testing.T) {
	fx := newAndroidFixture(t, passingJUnit, nil)

	h := newBuildHarness(t, fx)
	code := h.run("--json") // missing required --project
	if code != cli.ExitValidation {
		t.Fatalf("missing --project should exit 2, got %d", code)
	}
	var env buildEnvelope
	if err := json.Unmarshal(h.out.Bytes(), &env); err != nil || env.Error == nil || env.Error.Code != "INVALID_USAGE" {
		t.Fatalf("expected INVALID_USAGE envelope, err=%v out=%s", err, h.out.String())
	}

	h2 := newBuildHarness(t, fx)
	code = h2.run("--project", fx.project, "--variant", "beta", "--json")
	if code != cli.ExitValidation {
		t.Fatalf("invalid variant should exit 2, got %d", code)
	}
	env2 := decodeBuildEnvelope(t, h2)
	if env2.Error == nil || env2.Error.Code != "INVALID_VARIANT" {
		t.Fatalf("expected INVALID_VARIANT, got %+v", env2.Error)
	}

	h3 := newBuildHarness(t, fx)
	code = h3.run("--project", fx.project, "--jdk", "11", "--json")
	if code != cli.ExitValidation {
		t.Fatalf("invalid jdk should exit 2, got %d", code)
	}
	env3 := decodeBuildEnvelope(t, h3)
	if env3.Error == nil || env3.Error.Code != "INVALID_JDK" {
		t.Fatalf("expected INVALID_JDK, got %+v", env3.Error)
	}

	h4 := newBuildHarness(t, fx)
	missing := filepath.Join(t.TempDir(), "nope")
	code = h4.run("--project", missing, "--json")
	if code != cli.ExitValidation {
		t.Fatalf("nonexistent project should exit 2, got %d", code)
	}
	env4 := decodeBuildEnvelope(t, h4)
	if env4.Error == nil || env4.Error.Code != "PROJECT_DIR_NOT_FOUND" {
		t.Fatalf("expected PROJECT_DIR_NOT_FOUND, got %+v", env4.Error)
	}
}
