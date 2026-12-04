package build

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// TestAppBuildAssembleOnlyIgnoresStaleJUnit is the core regression for the
// stale-report false failure: a pre-existing failing TEST-*.xml from an
// earlier debug test run must not affect an assemble-only build.
func TestAppBuildAssembleOnlyIgnoresStaleJUnit(t *testing.T) {
	fx := newAndroidFixture(t, passingJUnit, nil)
	stale := writeStaleJUnitReport(t, fx.project, "testDebugUnitTest",
		"TEST-com.old.StaleTest.xml", failingJUnit)

	h := newBuildHarness(t, fx)
	h.gradle = cli.CmdResult{ExitCode: 0, Stdout: "BUILD SUCCESSFUL in 1s\n> Task :app:assembleDebug\n"}
	code := h.run("--project", fx.project, "--variant", "debug", "--tasks", "assemble", "--jdk", "17", "--json")
	if code != cli.ExitOK {
		t.Fatalf("assemble-only with stale failing XML must exit 0, got %d stderr=%s stdout=%s",
			code, h.errOut.String(), h.out.String())
	}
	env := decodeBuildEnvelope(t, h)
	if !env.OK || env.Error != nil {
		t.Fatalf("expected ok envelope, got %+v", env.Error)
	}
	if env.Data.Tests != nil {
		t.Fatalf("assemble-only must not collect JUnit stats: %+v", env.Data.Tests)
	}
	if _, err := os.Stat(stale); err != nil {
		t.Fatalf("stale report should be left untouched: %v", err)
	}
}

// TestAppBuildCrossVariantReportsExcluded verifies a debug build only
// aggregates testDebugUnitTest reports; a stale failing release report in
// testReleaseUnitTest must not count.
func TestAppBuildCrossVariantReportsExcluded(t *testing.T) {
	fx := newAndroidFixture(t, passingJUnit, nil)
	writeStaleJUnitReport(t, fx.project, "testReleaseUnitTest",
		"TEST-com.old.ReleaseStale.xml", failingJUnit)

	h := newBuildHarness(t, fx)
	code := h.run("--project", fx.project, "--variant", "debug", "--tasks", "test,assemble", "--jdk", "17", "--json")
	if code != cli.ExitOK {
		t.Fatalf("debug build with stale release report must exit 0, got %d stderr=%s stdout=%s",
			code, h.errOut.String(), h.out.String())
	}
	env := decodeBuildEnvelope(t, h)
	if !env.OK || env.Error != nil {
		t.Fatalf("expected ok envelope, got %+v", env.Error)
	}
	if env.Data.Tests == nil || env.Data.Tests.Total != 2 || env.Data.Tests.Failed != 0 || env.Data.Tests.Passed != 1 {
		t.Fatalf("debug build should count only the fresh debug report: %+v", env.Data.Tests)
	}
	sawDebug := false
	for _, report := range env.Data.Tests.Reports {
		if strings.Contains(report, "testReleaseUnitTest") {
			t.Fatalf("release-variant report leaked into debug build: %s", report)
		}
		if strings.HasSuffix(report, filepath.Join("testDebugUnitTest", "TEST-com.example.FooTest.xml")) {
			sawDebug = true
		}
	}
	if !sawDebug {
		t.Fatalf("fresh debug report missing from reports: %v", env.Data.Tests.Reports)
	}
}

// TestAppBuildStaleSameVariantReportFilteredBySnapshot covers the
// compile-failure/NO-SOURCE shape: the test task is requested but no report
// is produced or refreshed this run, so an unchanged old failing XML in the
// same variant directory must not trigger TESTS_FAILED.
func TestAppBuildStaleSameVariantReportFilteredBySnapshot(t *testing.T) {
	fx := newAndroidFixture(t, failingJUnit, nil)
	fx.junitXML = "" // fake Gradle does not (re)write reports this run
	writeStaleJUnitReport(t, fx.project, "testDebugUnitTest",
		"TEST-com.old.Stale.xml", failingJUnit)

	h := newBuildHarness(t, fx)
	h.gradle = cli.CmdResult{ExitCode: 0, Stdout: "BUILD SUCCESSFUL\n> Task :app:testDebugUnitTest NO-SOURCE\n"}
	code := h.run("--project", fx.project, "--tasks", "test,assemble", "--json")
	if code != cli.ExitOK {
		t.Fatalf("unchanged stale report must not fail the build, got %d stderr=%s", code, h.errOut.String())
	}
	env := decodeBuildEnvelope(t, h)
	if !env.OK {
		t.Fatalf("expected ok envelope: %+v", env.Error)
	}
	if env.Data.Tests == nil {
		t.Fatal("test tasks should still produce a (zero) TestStats payload")
	}
	if env.Data.Tests.Total != 0 || env.Data.Tests.Failed != 0 || len(env.Data.Tests.Reports) != 0 {
		t.Fatalf("unchanged same-variant stale report must be filtered: %+v", env.Data.Tests)
	}
}

// TestAppBuildFlagValidationBeforeDetection ensures invalid flags return
// their INVALID_* code even when the project directory has no build markers.
func TestAppBuildFlagValidationBeforeDetection(t *testing.T) {
	empty := t.TempDir()
	cases := []struct {
		name     string
		args     []string
		wantCode string
	}{
		{"invalid variant", []string{"--project", empty, "--variant", "beta", "--json"}, "INVALID_VARIANT"},
		{"invalid jdk", []string{"--project", empty, "--jdk", "9", "--json"}, "INVALID_JDK"},
		{"empty tasks", []string{"--project", empty, "--tasks", " , ", "--json"}, "EMPTY_TASKS"},
		{"invalid target", []string{"--project", empty, "--target", "ios", "--json"}, "INVALID_TARGET"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fx := newAndroidFixture(t, passingJUnit, nil)
			h := newBuildHarness(t, fx)
			code := h.run(tc.args...)
			if code != cli.ExitValidation {
				t.Fatalf("exit=%d want %d; stderr=%s", code, cli.ExitValidation, h.errOut.String())
			}
			env := decodeBuildEnvelope(t, h)
			if env.Error == nil || env.Error.Code != tc.wantCode {
				t.Fatalf("error=%+v want code %s", env.Error, tc.wantCode)
			}
		})
	}
}

func TestExpandHomePath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		in   string
		want string
	}{
		{"~", home},
		{"~/", home},
		{"~/logs-x", filepath.Join(home, "logs-x")},
		{"/abs/path", "/abs/path"},
		{"relative/path", "relative/path"},
		{"~other/x", "~other/x"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := expandHomePath(tc.in); got != tc.want {
			t.Errorf("expandHomePath(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestAppBuildTildePathsPassedLiterally verifies MCP/JSON-style arguments
// containing a literal "~" (no shell expansion) resolve against HOME for both
// --project and --log-dir, and never create a literal "~" directory in cwd.
func TestAppBuildTildePathsPassedLiterally(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	project := filepath.Join(home, "android-app")
	t.Setenv("HOME", home)

	writeTestFile(t, filepath.Join(home, ".local/share/mise/installs/java/temurin-17.0.21.1+2/bin/java"), "dummy", 0o644)
	sdkRoot := filepath.Join(home, "Library/Android/sdk")
	writeTestFile(t, filepath.Join(sdkRoot, "platform-tools/adb"), "dummy", 0o644)
	writeTestFile(t, filepath.Join(sdkRoot, "build-tools/35.0.0/aapt2"), "dummy", 0o644)
	writeTestFile(t, filepath.Join(sdkRoot, "platforms/android-35/android.jar"), "dummy", 0o644)
	writeTestFile(t, filepath.Join(project, "gradlew"), "#!/bin/sh\nexit 0\n", 0o755)
	writeTestFile(t, filepath.Join(project, "settings.gradle.kts"), `rootProject.name = "tilde-app"`+"\n", 0o644)
	writeTestFile(t, filepath.Join(project, "build.gradle.kts"), `plugins { id("com.android.application") }`+"\n", 0o644)
	writeTestFile(t, filepath.Join(project, "gradle/wrapper/gradle-wrapper.properties"),
		"distributionUrl=https\\://services.gradle.org/distributions/gradle-8.13-bin.zip\n", 0o644)

	fx := &buildFixture{home: home, cache: filepath.Join(root, "cache"), project: project, sdkRoot: sdkRoot}
	h := newBuildHarness(t, fx)
	code := h.run("--project", "~/android-app", "--jdk", "17", "--log-dir", "~/build-logs", "--json")
	if code != cli.ExitOK {
		t.Fatalf("tilde-path build exit=%d stderr=%s stdout=%s", code, h.errOut.String(), h.out.String())
	}
	env := decodeBuildEnvelope(t, h)
	if !env.OK || env.Error != nil {
		t.Fatalf("expected ok envelope: %+v", env.Error)
	}
	if env.Data.Project != project {
		t.Fatalf("project = %q want expanded %q", env.Data.Project, project)
	}
	wantLogDir := filepath.Join(home, "build-logs")
	if !strings.HasPrefix(env.Data.LogPath, wantLogDir+string(os.PathSeparator)) {
		t.Fatalf("log path %q not under tilde-expanded %q", env.Data.LogPath, wantLogDir)
	}
	if _, err := os.Stat(env.Data.LogPath); err != nil {
		t.Fatalf("expanded log file missing: %v", err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cwd, "~")); !os.IsNotExist(err) {
		t.Fatalf("literal ~ directory created in process cwd %s: %v", cwd, err)
	}
}

func TestBuildLogFileNameShapeAndUniqueness(t *testing.T) {
	now := time.Date(2026, 12, 4, 15, 4, 5, 0, time.UTC)
	got := buildLogFileName("/home/tester/Projects/app", targetAndroid, variantDebug, now, "a1b2c3d4", "9f3k2m")
	want := "build-app-android-debug-20261204-150405-a1b2c3d4-9f3k2m.log"
	if got != want {
		t.Fatalf("android log name = %q want %q", got, want)
	}
	goName := buildLogFileName("/home/tester/Projects/my-go-cli", targetGo, "", now, "deadbeef", "abc123")
	if wantGo := "build-my-go-cli-go-20261204-150405-deadbeef-abc123.log"; goName != wantGo {
		t.Fatalf("go log name = %q want %q", goName, wantGo)
	}
	s1, s2 := randomLogSuffix(), randomLogSuffix()
	if len(s1) != 6 || s1 == s2 {
		t.Fatalf("random suffixes should be 6 hex chars and unique: %q %q", s1, s2)
	}
}

// TestAppBuildGoOmitsAndroidOnlyFlags ensures Go results do not echo
// --variant/--jdk and the log name has no variant segment.
func TestAppBuildGoOmitsAndroidOnlyFlags(t *testing.T) {
	project, _ := newGoFixture(t)
	fx := &buildFixture{home: t.TempDir(), cache: t.TempDir(), project: project}
	h := newBuildHarness(t, fx)
	h.runner.Binaries["go"] = "/usr/local/bin/go"
	code := h.run("--project", project, "--target", "go", "--variant", "release", "--jdk", "17",
		"--tasks", "test,assemble", "--json")
	if code != cli.ExitOK {
		t.Fatalf("go build exit=%d stderr=%s", code, h.errOut.String())
	}
	env := decodeBuildEnvelope(t, h)
	if env.Data.Variant != "" {
		t.Fatalf("go result must not echo variant, got %q", env.Data.Variant)
	}
	if env.Data.JDK != "" {
		t.Fatalf("go result must not echo jdk, got %q", env.Data.JDK)
	}
	base := filepath.Base(env.Data.LogPath)
	if strings.Contains(base, "release") || !strings.Contains(base, "-go-") {
		t.Fatalf("go log name should omit the variant segment: %s", base)
	}
}

// streamingFakeRunner wraps the FakeRunner and additionally implements
// cli.StreamingRunner, simulating a runner that tees output live.
type streamingFakeRunner struct {
	*cli.FakeRunner
	streamCalls int
}

func (r *streamingFakeRunner) RunWithEnvStream(ctx context.Context, env []string, stdout, stderr io.Writer, name string, args ...string) (cli.CmdResult, error) {
	r.streamCalls++
	res, err := r.FakeRunner.RunWithEnv(ctx, env, name, args...)
	if res.Stdout != "" {
		_, _ = io.WriteString(stdout, res.Stdout)
	}
	if res.Stderr != "" {
		_, _ = io.WriteString(stderr, res.Stderr)
	}
	return cli.CmdResult{ExitCode: res.ExitCode}, err
}

// TestAppBuildStreamingRunnerTeesToLog verifies the optional streaming path
// delivers stage output to the live log file (with framing) and the capture
// buffer used for log_tail.
func TestAppBuildStreamingRunnerTeesToLog(t *testing.T) {
	fx := newAndroidFixture(t, passingJUnit, nil)
	h := newBuildHarness(t, fx)
	sr := &streamingFakeRunner{FakeRunner: h.runner}
	h.app.Runner = sr
	logDir := filepath.Join(t.TempDir(), "logs")

	code := h.run("--project", fx.project, "--jdk", "17", "--log-dir", logDir, "--json")
	if code != cli.ExitOK {
		t.Fatalf("streaming build exit=%d stderr=%s stdout=%s", code, h.errOut.String(), h.out.String())
	}
	if sr.streamCalls != 1 {
		t.Fatalf("expected the streaming runner to handle the gradle stage once, got %d", sr.streamCalls)
	}
	env := decodeBuildEnvelope(t, h)
	logContent, err := os.ReadFile(env.Data.LogPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(logContent), "BUILD SUCCESSFUL") {
		t.Fatalf("streamed log missing stage output:\n%s", logContent)
	}
	if !strings.Contains(string(logContent), "[exit=0]") {
		t.Fatalf("streamed log missing exit marker:\n%s", logContent)
	}
	if !strings.Contains(env.Data.LogTail, "BUILD SUCCESSFUL") {
		t.Fatalf("captured log tail missing stage output: %q", env.Data.LogTail)
	}
}
