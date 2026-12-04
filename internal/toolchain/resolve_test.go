package toolchain

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/schema"
)

func TestVersionParsers(t *testing.T) {
	cases := []struct {
		name  string
		parse func(string) string
		input string
		want  string
	}{
		{"adb platform-tools", ParseADBVersion,
			"Android Debug Bridge version 1.0.41\nVersion 37.0.3-16887417\nInstalled as /opt/homebrew/bin/adb\n", "37.0.3"},
		{"adb bridge fallback", ParseADBVersion,
			"Android Debug Bridge version 1.0.41\n", "1.0.41"},
		{"java temurin", ParseJavaVersion,
			`openjdk version "17.0.21" 2024-07-16` + "\n" +
				"OpenJDK 64-Bit Server VM Temurin-17.0.21+4 (build 17.0.21+4-LTS)\n", "17.0.21"},
		{"gradle", ParseGradleVersion,
			"Welcome to Gradle 8.13!\n\nHere are the highlights of this release:\n - ...\n\nGradle 8.13\n", "8.13"},
		{"scrcpy", ParseScrcpyVersion, "scrcpy 3.3.1\nDependencies (compiled):\n", "3.3.1"},
		{"ffmpeg", ParseFFmpegVersion, "ffmpeg version 7.1.1 Copyright (c) 2000-2025\n", "7.1.1"},
		{"ffprobe", ParseFFprobeVersion, "ffprobe version 7.1.1 Copyright (c) 2007-2025\n", "7.1.1"},
		{"cwebp", ParseCwebpVersion, "cwebp 1.5.0\n", "1.5.0"},
		{"magick", ParseMagickVersion, "Version: ImageMagick 7.1.1-38 Q16-HDRI aarch64 22685\n", "7.1.1-38"},
		{"inkscape", ParseInkscapeVersion, "Inkscape 1.4.2 (ebf0e94, 2025-05-08)\n", "1.4.2"},
		{"node", ParseNodeVersion, "v22.14.0\n", "22.14.0"},
		{"python", ParsePythonVersion, "Python 3.13.1\n", "3.13.1"},
		{"generic pico-cli", ParseGenericVersion, "1.0.0\n", "1.0.0"},
		{"wrapper props", ParseWrapperVersion,
			"distributionBase=GRADLE_USER_HOME\ndistributionUrl=https\\://services.gradle.org/distributions/gradle-8.13-bin.zip\n", "8.13"},
		{"wrapper rc", ParseWrapperVersion,
			"distributionUrl=https\\://services.gradle.org/distributions/gradle-9.9.1-rc-1-bin.zip\n", "9.9.1-rc-1"},
		{"empty", ParseADBVersion, "something unexpected\n", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.parse(tc.input); got != tc.want {
				t.Fatalf("parse() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestJavaMajorAndPath(t *testing.T) {
	for _, tc := range []struct {
		version string
		want    int
	}{
		{"17.0.21", 17},
		{"21.0.13", 21},
		{"25.0.5.1", 25},
		{"1.8.0_392", 8},
		{"", 0},
	} {
		if got := JavaMajor(tc.version); got != tc.want {
			t.Errorf("JavaMajor(%q) = %d, want %d", tc.version, got, tc.want)
		}
	}
	for _, tc := range []struct {
		home string
		want int
	}{
		{"/home/tester/.local/share/mise/installs/java/temurin-17.0.21.1+2", 17},
		{"/home/tester/.local/share/mise/installs/java/temurin-21.0.13.1+2.0.LTS", 21},
		{"/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home", 17},
		{"/Library/Java/JavaVirtualMachines/temurin-21.jdk/Contents/Home", 21},
		{"/home/tester/.local/share/mise/installs/java/temurin-latest", 0},
	} {
		if got := MajorFromPath(tc.home); got != tc.want {
			t.Errorf("MajorFromPath(%q) = %d, want %d", tc.home, got, tc.want)
		}
	}
}

func TestSelectBuildJDK(t *testing.T) {
	jdks := []JDKInfo{
		{Home: "/jdk/temurin-25", Version: "25.0.5", Major: 25, Source: "env"},
		{Home: "/jdk/temurin-21", Version: "21.0.13", Major: 21, Source: "mise-install"},
		{Home: "/jdk/temurin-17", Version: "17.0.21", Major: 17, Source: "mise-install"},
	}
	j17, err := SelectBuildJDK(jdks, "17")
	if err != nil || j17.Major != 17 {
		t.Fatalf("SelectBuildJDK(17) = %+v, %v", j17, err)
	}
	j21, err := SelectBuildJDK(jdks, "21")
	if err != nil || j21.Major != 21 {
		t.Fatalf("SelectBuildJDK(21) = %+v, %v", j21, err)
	}
	auto, err := SelectBuildJDK(jdks, "")
	if err != nil || auto.Major != 17 {
		t.Fatalf("auto SelectBuildJDK = %+v, %v (want 17 preference)", auto, err)
	}
	if _, err := SelectBuildJDK(jdks, "11"); cli.ExitCodeOf(err) != cli.ExitValidation {
		t.Fatalf("invalid jdk should exit 2, got %v", err)
	}
	if _, err := SelectBuildJDK(jdks, "19"); cli.ExitCodeOf(err) != cli.ExitValidation {
		t.Fatalf("unsupported jdk value should exit 2, got %v", err)
	}
	// Requesting 21 from a list that only contains 17 is a missing-toolchain error (exit 3).
	only17 := []JDKInfo{{Home: "/jdk/temurin-17", Version: "17.0.21", Major: 17, Source: "mise-install"}}
	if _, err := SelectBuildJDK(only17, "21"); cli.ExitCodeOf(err) != cli.ExitOffline {
		t.Fatalf("missing requested jdk should exit 3 TOOLCHAIN_MISSING, got %v", err)
	}
	_, err = SelectBuildJDK([]JDKInfo{{Home: "/jdk/25", Major: 25}}, "")
	if cli.ExitCodeOf(err) != cli.ExitOffline {
		t.Fatalf("no 17/21 should be TOOLCHAIN_MISSING exit 3, got %v", err)
	}
}

func TestBuildExportsQuotesPathsWithSpaces(t *testing.T) {
	rep := &Report{
		JDK:        JDKInfo{Home: "/Applications/Android Studio.app/Contents/jbr/Contents/Home"},
		AndroidSDK: AndroidSDKInfo{Root: "/home/tester/Library/Android/sdk", AdbPath: "/home/tester/Library/Android/sdk/platform-tools/adb"},
	}
	lines := BuildExports(rep)
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, `export JAVA_HOME="/Applications/Android Studio.app/Contents/jbr/Contents/Home"`) {
		t.Fatalf("JAVA_HOME export not quoted safely: %s", joined)
	}
	if !strings.Contains(joined, `export ANDROID_HOME="/home/tester/Library/Android/sdk"`) {
		t.Fatalf("ANDROID_HOME export missing: %s", joined)
	}
	if !strings.Contains(joined, `export PATH="/Applications/Android Studio.app/Contents/jbr/Contents/Home/bin:/home/tester/Library/Android/sdk/platform-tools":$PATH`) {
		t.Fatalf("PATH export unexpected: %s", joined)
	}
}

// makeResolveFixture builds a temp HOME with fake JDK 17/21 installs and an
// Android SDK; the FakeRunner never execs, so the dummy bin/java files only
// need to exist for directory discovery.
func makeResolveFixture(t *testing.T) (home, sdkRoot string) {
	t.Helper()
	home = t.TempDir()
	mustMkdir(t, filepath.Join(home, ".local", "share", "mise", "installs", "java", "temurin-17.0.21.1+2"))
	mustWriteFile(t, filepath.Join(home, ".local", "share", "mise", "installs", "java", "temurin-17.0.21.1+2", "bin", "java"), "dummy")
	mustMkdir(t, filepath.Join(home, ".local", "share", "mise", "installs", "java", "temurin-21.0.13.1+2.0.LTS"))
	mustWriteFile(t, filepath.Join(home, ".local", "share", "mise", "installs", "java", "temurin-21.0.13.1+2.0.LTS", "bin", "java"), "dummy")
	sdkRoot = filepath.Join(home, "Library", "Android", "sdk")
	mustMkdir(t, filepath.Join(sdkRoot, "platform-tools"))
	mustWriteFile(t, filepath.Join(sdkRoot, "platform-tools", "adb"), "dummy")
	mustMkdir(t, filepath.Join(sdkRoot, "build-tools", "35.0.0"))
	mustWriteFile(t, filepath.Join(sdkRoot, "build-tools", "35.0.0", "aapt2"), "dummy")
	mustMkdir(t, filepath.Join(sdkRoot, "platforms", "android-35"))
	return home, sdkRoot
}

func newResolveTestApp(runner *cli.FakeRunner, home string) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var out, errOut bytes.Buffer
	app := &cli.App{
		Runner: runner,
		In:     strings.NewReader(""),
		Out:    &out,
		ErrOut: &errOut,
		Getenv: func(key string) string {
			if key == "HOME" {
				return home
			}
			return ""
		},
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.3.0",
	}
	return app, &out, &errOut
}

func resolveTestHandler(ctx context.Context, env []string, name string, args ...string) (cli.CmdResult, error) {
	base := filepath.Base(name)
	switch {
	case base == "java" || strings.HasSuffix(name, "/bin/java"):
		if strings.Contains(name, "temurin-21") {
			return cli.CmdResult{Stderr: `openjdk version "21.0.13" 2025-01-21` + "\n"}, nil
		}
		return cli.CmdResult{Stderr: `openjdk version "17.0.21" 2024-07-16` + "\n"}, nil
	case base == "adb":
		return cli.CmdResult{Stdout: "Android Debug Bridge version 1.0.41\nVersion 37.0.3-16887417\n"}, nil
	case base == "pico-cli":
		return cli.CmdResult{Stdout: "1.0.0\n"}, nil
	default:
		return cli.CmdResult{ExitCode: 1, Stderr: "unmocked " + name}, nil
	}
}

func TestToolchainResolveCommandJSON(t *testing.T) {
	home, sdkRoot := makeResolveFixture(t)
	runner := cli.NewFakeRunner()
	runner.Handler = resolveTestHandler

	app, out, errOut := newResolveTestApp(runner, home)
	root := cli.NewRootCommand(app)
	RegisterToolchainCommands(root, app)
	root.SetArgs([]string{"toolchain", "resolve", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("resolve exit=%d stderr=%s stdout=%s", code, errOut.String(), out.String())
	}

	var env struct {
		OK    bool             `json:"ok"`
		Data  Report           `json:"data"`
		Error *cli.ErrorDetail `json:"error"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid envelope: %v\n%s", err, out.String())
	}
	if !env.OK || env.Error != nil {
		t.Fatalf("expected ok envelope, got %+v", env.Error)
	}
	rep := env.Data
	if rep.HostOS != runtime.GOOS || rep.HostArch != runtime.GOARCH {
		t.Fatalf("unexpected host %s/%s", rep.HostOS, rep.HostArch)
	}
	if !rep.Adb.Found || rep.Adb.Version != "37.0.3" {
		t.Fatalf("adb report wrong: %+v", rep.Adb)
	}
	if !rep.PicoCLI.Found || rep.PicoCLI.Version != "1.0.0" || rep.PicoCLI.ResolvedVia != "path" {
		t.Fatalf("pico-cli report wrong: %+v", rep.PicoCLI)
	}
	if len(rep.JDKs) != 2 {
		t.Fatalf("expected 2 discovered JDKs, got %+v", rep.JDKs)
	}
	if rep.JDKs[0].Major != 21 || rep.JDKs[1].Major != 17 {
		t.Fatalf("JDKs not major-sorted desc: %+v", rep.JDKs)
	}
	if rep.JDK.Major != 21 || !strings.Contains(rep.JDK.Home, "temurin-21") {
		t.Fatalf("default JDK wrong: %+v", rep.JDK)
	}
	if rep.AndroidSDK.Root != sdkRoot {
		t.Fatalf("sdk root = %q want %q", rep.AndroidSDK.Root, sdkRoot)
	}
	if len(rep.AndroidSDK.BuildTools) != 1 || rep.AndroidSDK.BuildTools[0] != "35.0.0" {
		t.Fatalf("build tools wrong: %+v", rep.AndroidSDK.BuildTools)
	}
	if len(rep.AndroidSDK.Platforms) != 1 || rep.AndroidSDK.Platforms[0] != "android-35" {
		t.Fatalf("platforms wrong: %+v", rep.AndroidSDK.Platforms)
	}
	if rep.AndroidSDK.AdbPath != filepath.Join(sdkRoot, "platform-tools", "adb") {
		t.Fatalf("sdk adb path wrong: %q", rep.AndroidSDK.AdbPath)
	}
	joinedExports := strings.Join(rep.Exports, "\n")
	if !strings.Contains(joinedExports, "temurin-21") || !strings.Contains(joinedExports, "ANDROID_HOME") {
		t.Fatalf("exports incomplete: %v", rep.Exports)
	}
	if len(rep.Missing) != 1 || rep.Missing[0] != "gradle" {
		t.Fatalf("expected only gradle missing, got %v", rep.Missing)
	}

	// Version probes must have gone through the runner (no direct exec in the command).
	calls := runner.Calls()
	sawJava17 := false
	for _, c := range calls {
		if strings.HasSuffix(c.Name, "temurin-17.0.21.1+2/bin/java") {
			sawJava17 = true
		}
	}
	if !sawJava17 {
		t.Fatalf("expected JDK 17 version probe via runner, calls: %+v", calls)
	}
}

func TestToolchainResolveExportHuman(t *testing.T) {
	home, _ := makeResolveFixture(t)
	runner := cli.NewFakeRunner()
	runner.Handler = resolveTestHandler
	app, out, errOut := newResolveTestApp(runner, home)
	root := cli.NewRootCommand(app)
	RegisterToolchainCommands(root, app)
	root.SetArgs([]string{"toolchain", "resolve", "--export"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("export exit=%d stderr=%s", code, errOut.String())
	}
	text := out.String()
	if strings.Contains(text, "Toolchain Resolve") {
		t.Fatalf("--export must print only eval lines, got human report:\n%s", text)
	}
	if !strings.Contains(text, "export JAVA_HOME=") || !strings.Contains(text, "export ANDROID_HOME=") {
		t.Fatalf("expected eval export lines, got:\n%s", text)
	}
}

// TestToolchainResolveHumanFullRender exercises the complete human KV/table
// renderer (the --export early-return branch is covered above).
func TestToolchainResolveHumanFullRender(t *testing.T) {
	home, _ := makeResolveFixture(t)
	runner := cli.NewFakeRunner()
	runner.Handler = resolveTestHandler
	app, out, errOut := newResolveTestApp(runner, home)
	root := cli.NewRootCommand(app)
	RegisterToolchainCommands(root, app)
	root.SetArgs([]string{"toolchain", "resolve"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("human resolve exit=%d stderr=%s", code, errOut.String())
	}
	text := out.String()
	for _, want := range []string{
		"Toolchain Resolve",
		"Host",
		"adb",
		"JDKs",
		"MAJOR",
		"VERSION",
		"SOURCE",
		"HOME",
		"Android SDK",
		"Build tools",
		"Gradle",
		"Inject the resolved environment",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("human resolve output missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "\x1b[") {
		t.Errorf("color must be disabled for a non-TTY app:\n%s", text)
	}
}

// TestToolchainResolveExportHelpUsageNoBacktickPlaceholder guards against
// pflag treating a backtick fragment in the --export Usage as the flag
// placeholder name (which rendered the whole eval command in the type column).
func TestToolchainResolveExportHelpUsageNoBacktickPlaceholder(t *testing.T) {
	app, out, errOut := newResolveTestApp(cli.NewFakeRunner(), t.TempDir())
	root := cli.NewRootCommand(app)
	RegisterToolchainCommands(root, app)
	root.SetArgs([]string{"toolchain", "resolve", "--help"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("resolve --help exit=%d stderr=%s", code, errOut.String())
	}
	help := out.String()
	if strings.Contains(help, "--export eval") {
		t.Fatalf("backtick fragment leaked into the flag placeholder column:\n%s", help)
	}
	if !strings.Contains(help, "--export") ||
		!strings.Contains(help, "Print eval-able shell export lines only") {
		t.Fatalf("--export help line missing or mangled:\n%s", help)
	}
}

func TestToolchainResolveSchemaAndMCPName(t *testing.T) {
	app, _, _ := newResolveTestApp(cli.NewFakeRunner(), t.TempDir())
	root := cli.NewRootCommand(app)
	RegisterToolchainCommands(root, app)
	doc, err := schema.BuildDocument(root, "toolchain resolve")
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Commands) != 1 {
		t.Fatalf("expected exactly toolchain resolve spec, got %d", len(doc.Commands))
	}
	spec := doc.Commands[0]
	if spec.Path != "toolchain resolve" || spec.MCPToolName != "spacepro_toolchain_resolve" {
		t.Fatalf("unexpected spec path/tool: %s / %s", spec.Path, spec.MCPToolName)
	}
	if spec.SafetyTier != "safe" || spec.Mutating || !spec.MCPExposed {
		t.Fatalf("resolve must be read-only MCP-exposed: %+v", spec)
	}
	if _, ok := spec.InputSchema["properties"].(map[string]any)["export"]; !ok {
		t.Fatalf("expected --export in MCP input schema: %+v", spec.InputSchema)
	}
}

func mustMkdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
