package build

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// TestAppBuildHumanDryRunRender covers the human TTY plan path (no --json):
// the renderer must print the plan title, resolved environment and stages.
func TestAppBuildHumanDryRunRender(t *testing.T) {
	fx := newAndroidFixture(t, passingJUnit, nil)
	h := newBuildHarness(t, fx)
	code := h.run("--project", fx.project, "--jdk", "17", "--dry-run")
	if code != cli.ExitOK {
		t.Fatalf("human dry-run exit=%d stderr=%s stdout=%s", code, h.errOut.String(), h.out.String())
	}
	out := h.out.String()
	for _, want := range []string{
		"App Build Plan",
		"Injected environment",
		"JAVA_HOME",
		"ANDROID_HOME",
		"Commands / stages",
		"testDebugUnitTest",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("human dry-run output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b[") {
		t.Errorf("color must be disabled for a non-TTY app:\n%s", out)
	}
}

// TestAppBuildHumanSuccessRender covers the full human success view including
// the Tests and Artifacts sections, plus stderr phase progress lines. The
// long injected PATH exercises the byte-truncation branch in the renderer.
func TestAppBuildHumanSuccessRender(t *testing.T) {
	fx := newAndroidFixture(t, passingJUnit, nil)
	h := newBuildHarness(t, fx)
	code := h.run("--project", fx.project, "--jdk", "17")
	if code != cli.ExitOK {
		t.Fatalf("human success exit=%d stderr=%s stdout=%s", code, h.errOut.String(), h.out.String())
	}
	out := h.out.String()
	for _, want := range []string{
		"=== App Build ===",
		"Tests (JUnit)",
		"Artifacts",
		"app-debug.apk",
		"Injected environment",
		"[OK]",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("human success output missing %q:\n%s", want, out)
		}
	}
	errOut := h.errOut.String()
	for _, want := range []string{"[RUN] gradle", "[OK] gradle"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("human progress stderr missing %q:\n%s", want, errOut)
		}
	}
}

// TestAppBuildHumanFailureRender covers the human failure view: the report
// renders the failing Tests section on stdout while the error summary and
// phase progress (including exit code) go to stderr, with exit 1.
func TestAppBuildHumanFailureRender(t *testing.T) {
	fx := newAndroidFixture(t, failingJUnit, nil)
	h := newBuildHarness(t, fx)
	h.gradle = cli.CmdResult{ExitCode: 1, Stderr: "FAILURE: Build failed with an exception.\n> Task :app:testDebugUnitTest FAILED\n"}
	code := h.run("--project", fx.project, "--jdk", "17")
	if code != cli.ExitRuntime {
		t.Fatalf("human test failure exit=%d want %d", code, cli.ExitRuntime)
	}
	out := h.out.String()
	for _, want := range []string{"=== App Build ===", "Tests (JUnit)", "Failed", "[FAIL]"} {
		if !strings.Contains(out, want) {
			t.Errorf("human failure stdout missing %q:\n%s", want, out)
		}
	}
	errOut := h.errOut.String()
	for _, want := range []string{"[RUN] gradle", "[FAIL] gradle", "TESTS_FAILED", "exit 1"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("human failure stderr missing %q:\n%s", want, errOut)
		}
	}
}

// TestBuildHumanRendererTruncationNoPanic exercises every byte-slice
// truncation in the renderer (PATH, stage detail, SHA-256) in both plain and
// color modes with oversized values.
func TestBuildHumanRendererTruncationNoPanic(t *testing.T) {
	r := &BuildResult{
		Status:  "failed",
		Target:  targetAndroid,
		Variant: variantDebug,
		Tasks:   []string{"test"},
		Env:     map[string]string{"PATH": strings.Repeat("/very/long/path/segment/", 20), "JAVA_HOME": "/jdk"},
		Stages: []StageRecord{{
			Name: "gradle", Status: "failed", Detail: strings.Repeat("x", 500),
			Command: []string{"gradlew", "testDebugUnitTest"},
		}},
		Tests:     &TestStats{Total: 3, Passed: 1, Failed: 2},
		Artifacts: []Artifact{{Kind: "apk", Variant: "debug", Package: "com.x", Bytes: 1, SHA256: strings.Repeat("a", 80), Path: "/tmp/app.apk"}},
		LogTail:   strings.Repeat("y", 5000),
		LogPath:   "/tmp/build.log",
	}
	for _, color := range []bool{false, true} {
		var buf bytes.Buffer
		buildHumanRenderer(&cli.App{}, r)(&buf, color)
		if buf.Len() == 0 {
			t.Fatalf("color=%v renderer produced no output", color)
		}
	}

	r.DryRun = true
	r.Status = "planned"
	var buf bytes.Buffer
	buildHumanRenderer(&cli.App{}, r)(&buf, false)
	if !strings.Contains(buf.String(), "App Build Plan") {
		t.Fatalf("dry-run title missing from rendered output:\n%s", buf.String())
	}
}
