package vibelab

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newVibeLabTestApp(runner cli.CommandRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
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

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func buildValidVibeLabRepo(t *testing.T) (repoDir string, apkPath string) {
	t.Helper()
	repoDir = t.TempDir()

	writeTestFile(t, filepath.Join(repoDir, "settings.gradle.kts"), `rootProject.name = "DemoSpatial"`+"\ninclude(\":app\")\n")
	writeTestFile(t, filepath.Join(repoDir, "gradlew"), "#!/bin/sh\necho gradle\n")
	writeTestFile(t, filepath.Join(repoDir, "build.gradle.kts"), "plugins {}\n")
	writeTestFile(t, filepath.Join(repoDir, "gradle", "libs.versions.toml"), "[versions]\nkotlin = \"2.1.0\"\n")
	writeTestFile(t, filepath.Join(repoDir, "app", "build.gradle.kts"), `
android {
  defaultConfig {
    ndk {
      abiFilters += listOf("arm64-v8a")
    }
  }
}
`)
	writeTestFile(t, filepath.Join(repoDir, "app", "src", "main", "AndroidManifest.xml"), `
<manifest xmlns:android="http://schemas.android.com/apk/res/android">
  <application android:label="Demo Spatial">
    <meta-data android:name="pico.spatial.use_experimental_api" android:value="1" />
    <activity android:name=".MainActivity" android:resizeableActivity="true" />
    <activity android:name=".InspectorActivity" android:resizeableActivity="true" />
  </application>
</manifest>
`)
	writeTestFile(t, filepath.Join(repoDir, "app", "src", "main", "java", "Main.kt"), `
package dev.example.demo
// Uses SpatialPanel + Orbiter + eyeGaze + handTracking + passthrough
fun render() {
    SpatialPanel {}
    Orbiter {}
    val g = "eyeGaze"
    val h = "handTracking"
    val p = "passthrough"
}
`)
	writeTestFile(t, filepath.Join(repoDir, "assets", "icon.png"), "PNGDATA")
	writeTestFile(t, filepath.Join(repoDir, "assets", "poster.png"), "PNGDATA")
	writeTestFile(t, filepath.Join(repoDir, "assets", "shot1.png"), "PNGDATA")
	writeTestFile(t, filepath.Join(repoDir, "vibelab.yaml"), `
app_name: Demo Spatial
slogan: Multi-window spatial demo for PICO Space Pro
category: productivity
icon: assets/icon.png
poster: assets/poster.png
screenshots:
  - assets/shot1.png
`)

	apkPath = filepath.Join(repoDir, "app", "build", "outputs", "apk", "release", "app-release.apk")
	writeTestFile(t, apkPath, "FAKEAPK")

	// Set APK mtime strictly newer than all inputs.
	future := time.Now().Add(2 * time.Minute)
	if err := os.Chtimes(apkPath, future, future); err != nil {
		t.Fatalf("chtimes apk: %v", err)
	}
	return repoDir, apkPath
}

func TestVibeLabPreflightFullPassWithAAPT2Parity(t *testing.T) {
	repoDir, apkPath := buildValidVibeLabRepo(t)

	// Touching a unit test under app/src/test must NOT mark the APK stale!
	testFile := filepath.Join(repoDir, "app", "src", "test", "java", "UnitTest.kt")
	writeTestFile(t, testFile, "class UnitTest {}\n")
	newerThanAPK := time.Now().Add(5 * time.Minute)
	if err := os.Chtimes(testFile, newerThanAPK, newerThanAPK); err != nil {
		t.Fatalf("chtimes test file: %v", err)
	}

	runner := cli.NewFakeRunner()
	runner.Binaries["aapt2"] = "/usr/local/bin/aapt2"
	runner.StubContains("aapt2 dump badging", cli.CmdResult{
		Stdout: "package: name='dev.example.demo' versionCode='1' versionName='1.0.0'\napplication-label:'Demo Spatial'\n",
	}, nil)

	app, out, _ := newVibeLabTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterVibeLabCommandsWithHooks(root, app, Hooks{Now: func() time.Time { return time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC) }})
	root.SetArgs([]string{"vibelab", "preflight", "--repo", repoDir, "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, out.String())
	}

	var env struct {
		OK   bool            `json:"ok"`
		Data PreflightReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, out.String())
	}
	if !env.OK || env.Data.Verdict != "pass" || env.Data.BlockingCount != 0 || env.Data.WarnCount != 0 {
		t.Fatalf("expected clean pass, got %+v", env.Data)
	}
	if env.Data.APKPath != apkPath || !env.Data.APKAutoFound {
		t.Fatalf("expected auto-discovered apk %q, got %q (auto=%v)", apkPath, env.Data.APKPath, env.Data.APKAutoFound)
	}
	if env.Data.AppNameYAML != "Demo Spatial" || env.Data.AppNameAPK != "Demo Spatial" {
		t.Fatalf("expected app_name parity, got yaml=%q apk=%q", env.Data.AppNameYAML, env.Data.AppNameAPK)
	}
}

func TestVibeLabPreflightRejectsBuriedAndroidGradleAndBuildHooks(t *testing.T) {
	repoDir := t.TempDir()
	// Gradle buried under android/ instead of repo root.
	writeTestFile(t, filepath.Join(repoDir, "android", "settings.gradle.kts"), "rootProject.name = \"Buried\"\n")
	writeTestFile(t, filepath.Join(repoDir, "android", "gradlew"), "#!/bin/sh\n")
	writeTestFile(t, filepath.Join(repoDir, "android", "build.gradle.kts"), `
// comment with npm should be ignored
tasks.register<Exec>("buildWeb") {
    commandLine("npm", "run", "build")
}
tasks.register("fetchWeights") {
    doLast { exec { commandLine("python3", "download.py") } }
}
`)

	runner := cli.NewFakeRunner()
	app, out, _ := newVibeLabTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterVibeLabCommands(root, app)
	root.SetArgs([]string{"vibelab", "preflight", "--repo", repoDir, "--json"})

	if code := cli.Execute(root, app); code != cli.ExitRuntime {
		t.Fatalf("expected exit 1, got %d: %s", code, out.String())
	}

	var env struct {
		OK    bool            `json:"ok"`
		Data  PreflightReport `json:"data"`
		Error *cli.ErrorDetail `json:"error"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, out.String())
	}
	if env.OK || env.Data.Verdict != "fail" || env.Data.BlockingCount < 2 {
		t.Fatalf("expected fail with >=2 blocking checks, got %+v", env.Data)
	}
	checks := map[string]PreflightCheck{}
	for _, c := range env.Data.Checks {
		checks[c.ID] = c
	}
	if checks["gradle_project_root"].Status != "fail" || !strings.Contains(checks["gradle_project_root"].Summary, "android/") {
		t.Fatalf("expected buried android/ failure, got %+v", checks["gradle_project_root"])
	}
	if checks["gradle_offline_build_hooks"].Status != "fail" {
		t.Fatalf("expected disallowed build hooks failure, got %+v", checks["gradle_offline_build_hooks"])
	}
}

func TestVibeLabPreflightRejectsYAML32BitABIStaleAPKAndNameMismatch(t *testing.T) {
	repoDir, apkPath := buildValidVibeLabRepo(t)

	// Break vibelab.yaml: slogan > 80 chars, 2 tags, missing poster.
	writeTestFile(t, filepath.Join(repoDir, "vibelab.yaml"), `
app_name: GazeDrop XR
slogan: This slogan is intentionally much longer than eighty characters to verify the Vibe Lab strict character ceiling gate
tags:
  - productivity
  - utilities
icon: assets/icon.png
poster: assets/missing-poster.png
screenshots:
  - assets/shot1.png
`)
	// Break ABI: add 32-bit armeabi-v7a and x86.
	writeTestFile(t, filepath.Join(repoDir, "app", "build.gradle.kts"), `
android {
  defaultConfig {
    ndk {
      abiFilters += listOf("arm64-v8a", "armeabi-v7a", "x86")
    }
  }
}
`)
	// Make app/src/main newer than APK -> stale APK!
	mainSrc := filepath.Join(repoDir, "app", "src", "main", "java", "Main.kt")
	writeTestFile(t, mainSrc, "package dev.example.demo\nfun touched() {}\n")
	newer := time.Now().Add(10 * time.Minute)
	if err := os.Chtimes(mainSrc, newer, newer); err != nil {
		t.Fatalf("chtimes mainSrc: %v", err)
	}

	runner := cli.NewFakeRunner()
	runner.Binaries["aapt2"] = "/usr/local/bin/aapt2"
	runner.StubContains("aapt2 dump badging", cli.CmdResult{
		Stdout: "package: name='dev.example.demo' versionCode='1' versionName='1.0.0'\napplication: label='GazeDrop' icon='res/icon.png'\n",
	}, nil)

	app, out, _ := newVibeLabTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterVibeLabCommands(root, app)
	root.SetArgs([]string{"vibelab", "preflight", "--repo", repoDir, "--apk", apkPath, "--json"})

	if code := cli.Execute(root, app); code != cli.ExitRuntime {
		t.Fatalf("expected exit 1, got %d: %s", code, out.String())
	}

	var env struct {
		OK   bool            `json:"ok"`
		Data PreflightReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	checks := map[string]PreflightCheck{}
	for _, c := range env.Data.Checks {
		checks[c.ID] = c
	}
	if checks["vibelab_yaml_contract"].Status != "fail" {
		t.Fatalf("expected yaml fail, got %+v", checks["vibelab_yaml_contract"])
	}
	if checks["manifest_and_abi"].Status != "fail" {
		t.Fatalf("expected 32-bit ABI fail, got %+v", checks["manifest_and_abi"])
	}
	apkJoined := strings.Join(checks["apk_freshness_and_parity"].Details, "\n")
	if checks["apk_freshness_and_parity"].Status != "fail" || !strings.Contains(apkJoined, "stale APK") || !strings.Contains(apkJoined, "app_name mismatch") {
		t.Fatalf("expected stale APK + app_name mismatch, got %+v", checks["apk_freshness_and_parity"])
	}
}

func TestVibeLabPreflightValidationErrorsAndAnnotations(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, out, _ := newVibeLabTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterVibeLabCommands(root, app)

	// Verify read-only annotation.
	preflightCmd, _, err := root.Find([]string{"vibelab", "preflight"})
	if err != nil {
		t.Fatalf("find preflight: %v", err)
	}
	if cli.IsMutating(preflightCmd) || !cli.IsMCPExposed(preflightCmd) {
		t.Fatalf("expected vibelab preflight to be read-only and MCP exposed")
	}

	// Non-existent repo -> ExitValidation (2).
	root.SetArgs([]string{"vibelab", "preflight", "--repo", filepath.Join(t.TempDir(), "does-not-exist"), "--json"})
	if code := cli.Execute(root, app); code != cli.ExitValidation {
		t.Fatalf("expected exit 2 for missing repo, got %d: %s", code, out.String())
	}
}

func TestVibeLabPreflightOversizedAPKMissingYAMLAndExperimentalAPIWarn(t *testing.T) {
	repoDir, apkPath := buildValidVibeLabRepo(t)

	// Remove vibelab.yaml -> warn by default, blocking fail under --strict.
	if err := os.Remove(filepath.Join(repoDir, "vibelab.yaml")); err != nil {
		t.Fatal(err)
	}
	// Remove pico.spatial.use_experimental_api from manifest while Main.kt still uses SpatialPanel -> warn.
	writeTestFile(t, filepath.Join(repoDir, "app", "src", "main", "AndroidManifest.xml"), `
<manifest xmlns:android="http://schemas.android.com/apk/res/android">
  <application android:label="Demo Spatial">
    <activity android:name=".MainActivity" />
  </application>
</manifest>
`)
	// Make APK sparse 100 MiB (>= MaxAPKSizeBytes -> blocking fail) and keep mtime newer than inputs.
	if err := os.Truncate(apkPath, MaxAPKSizeBytes); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(10 * time.Minute)
	if err := os.Chtimes(apkPath, future, future); err != nil {
		t.Fatal(err)
	}

	runner := cli.NewFakeRunner()
	app, out, _ := newVibeLabTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterVibeLabCommands(root, app)
	root.SetArgs([]string{"vibelab", "preflight", "--repo", repoDir, "--apk", apkPath, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitRuntime {
		t.Fatalf("expected exit 1 for 100 MiB APK, got %d: %s", code, out.String())
	}

	var env struct {
		OK   bool            `json:"ok"`
		Data PreflightReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	checks := map[string]PreflightCheck{}
	for _, c := range env.Data.Checks {
		checks[c.ID] = c
	}
	if checks["vibelab_yaml_contract"].Status != "warn" {
		t.Fatalf("expected warn for missing vibelab.yaml without --strict, got %+v", checks["vibelab_yaml_contract"])
	}
	if checks["manifest_and_abi"].Status != "warn" {
		t.Fatalf("expected warn for missing pico.spatial.use_experimental_api, got %+v", checks["manifest_and_abi"])
	}
	if checks["apk_freshness_and_parity"].Status != "fail" || !strings.Contains(strings.Join(checks["apk_freshness_and_parity"].Details, " "), "100 MiB") {
		t.Fatalf("expected 100 MiB size failure, got %+v", checks["apk_freshness_and_parity"])
	}
}

