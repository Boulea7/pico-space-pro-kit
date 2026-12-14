// Package toolchain discovers the local build toolchain (JDK, Android SDK,
// Gradle, media and companion CLIs) and reports paths, versions and
// eval-able environment exports for reproducible `spacepro app build` runs.
package toolchain

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// ToolInfo describes one discovered host executable.
type ToolInfo struct {
	Found       bool   `json:"found"`
	Path        string `json:"path,omitempty"`
	Version     string `json:"version,omitempty"`
	Source      string `json:"source,omitempty"`
	ResolvedVia string `json:"resolved_via,omitempty"`
}

// JDKInfo describes one discovered Java Development Kit installation.
type JDKInfo struct {
	Home    string `json:"home,omitempty"`
	JavaBin string `json:"java_bin,omitempty"`
	Version string `json:"version,omitempty"`
	Major   int    `json:"major,omitempty"`
	Source  string `json:"source,omitempty"`
}

// AndroidSDKInfo describes discovered Android SDK roots and their contents.
type AndroidSDKInfo struct {
	Root       string   `json:"root,omitempty"`
	Roots      []string `json:"roots,omitempty"`
	Platforms  []string `json:"platforms,omitempty"`
	BuildTools []string `json:"build_tools,omitempty"`
	AdbPath    string   `json:"adb_path,omitempty"`
}

// GradleInfo describes the Gradle wrapper found in the working directory
// and/or a Gradle installation on PATH.
type GradleInfo struct {
	Path           string `json:"path,omitempty"`
	Version        string `json:"version,omitempty"`
	WrapperVersion string `json:"wrapper_version,omitempty"`
	WrapperPath    string `json:"wrapper_path,omitempty"`
}

// Report is the structured payload of `spacepro toolchain resolve`.
type Report struct {
	HostOS     string         `json:"host_os"`
	HostArch   string         `json:"host_arch"`
	Adb        ToolInfo       `json:"adb"`
	AndroidSDK AndroidSDKInfo `json:"android_sdk"`
	JDK        JDKInfo        `json:"jdk"`
	JDKs       []JDKInfo      `json:"jdks,omitempty"`
	Gradle     GradleInfo     `json:"gradle"`
	Scrcpy     ToolInfo       `json:"scrcpy"`
	Ffmpeg     ToolInfo       `json:"ffmpeg"`
	Ffprobe    ToolInfo       `json:"ffprobe"`
	Cwebp      ToolInfo       `json:"cwebp"`
	Magick     ToolInfo       `json:"magick"`
	Inkscape   ToolInfo       `json:"inkscape"`
	Tailcat    ToolInfo       `json:"tailcat"`
	PicoCLI    ToolInfo       `json:"pico_cli"`
	EgoQA      ToolInfo       `json:"ego_qa"`
	Node       ToolInfo       `json:"node"`
	Python     ToolInfo       `json:"python"`
	Exports    []string       `json:"exports"`
	Missing    []string       `json:"missing,omitempty"`
}

// Resolver performs read-only toolchain discovery through an injectable
// CommandRunner so every probe is testable with cli.FakeRunner.
type Resolver struct {
	Runner cli.CommandRunner
	Getenv func(string) string
	// Home overrides the user home directory (tests). Empty => $HOME / os.UserHomeDir.
	Home string
	// WorkDir overrides the working directory used for Gradle wrapper detection.
	WorkDir string
	// ProbeTimeout bounds every `--version` probe. Defaults to 4s.
	ProbeTimeout time.Duration
}

// NewResolver builds a Resolver backed by the given runner and environment lookup.
func NewResolver(runner cli.CommandRunner, getenv func(string) string) *Resolver {
	return &Resolver{Runner: runner, Getenv: getenv, ProbeTimeout: 4 * time.Second}
}

func (r *Resolver) env(key string) string {
	if r.Getenv != nil {
		return strings.TrimSpace(r.Getenv(key))
	}
	return ""
}

func (r *Resolver) timeout() time.Duration {
	if r.ProbeTimeout > 0 {
		return r.ProbeTimeout
	}
	return 4 * time.Second
}

func (r *Resolver) homeDir() string {
	if strings.TrimSpace(r.Home) != "" {
		return r.Home
	}
	if h := r.env("HOME"); h != "" {
		return h
	}
	if h, err := os.UserHomeDir(); err == nil {
		return h
	}
	return ""
}

func (r *Resolver) workDir() string {
	if strings.TrimSpace(r.WorkDir) != "" {
		return r.WorkDir
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return ""
}

// Resolve discovers the full toolchain. Discovery is best-effort: missing
// tools are reported with found=false instead of failing the command.
func (r *Resolver) Resolve(ctx context.Context) *Report {
	if r.Runner == nil {
		r.Runner = cli.OSRunner{}
	}
	home := r.homeDir()
	rep := &Report{
		HostOS:   runtime.GOOS,
		HostArch: runtime.GOARCH,
		JDKs:     []JDKInfo{},
		Exports:  []string{},
	}

	rep.AndroidSDK = r.discoverAndroidSDK(home)
	rep.JDKs = r.discoverJDKs(ctx, home)
	rep.JDK = selectDefaultJDK(rep.JDKs, r.env("JAVA_HOME"))

	rep.Adb = r.resolveTool(ctx, "adb", []string{"version"}, ParseADBVersion, rep.AndroidSDK.AdbPath)
	rep.Gradle = r.resolveGradle(ctx, home)
	rep.Scrcpy = r.resolveTool(ctx, "scrcpy", []string{"--version"}, ParseScrcpyVersion)
	rep.Ffmpeg = r.resolveTool(ctx, "ffmpeg", []string{"-version"}, ParseFFmpegVersion)
	rep.Ffprobe = r.resolveTool(ctx, "ffprobe", []string{"-version"}, ParseFFprobeVersion)
	rep.Cwebp = r.resolveTool(ctx, "cwebp", []string{"-version"}, ParseCwebpVersion)
	rep.Magick = r.resolveTool(ctx, "magick", []string{"--version"}, ParseMagickVersion)
	rep.Inkscape = r.resolveTool(ctx, "inkscape", []string{"--version"}, ParseInkscapeVersion)
	rep.Tailcat = r.resolveTool(ctx, "tailcat", []string{"--version"}, ParseGenericVersion)
	rep.PicoCLI = r.resolveTool(ctx, "pico-cli", []string{"--version"}, ParseGenericVersion)
	rep.PicoCLI.ResolvedVia = rep.PicoCLI.Source
	rep.EgoQA = r.resolveTool(ctx, "ego-qa", []string{"--version"}, ParseGenericVersion)
	rep.Node = r.resolveTool(ctx, "node", []string{"--version"}, ParseNodeVersion)
	rep.Python = r.resolvePython(ctx)

	rep.Exports = BuildExports(rep)
	rep.Missing = collectMissing(rep)
	return rep
}

// candidate is one discovered executable location with its discovery channel.
type candidate struct {
	path   string
	source string
}

// findCandidates implements the documented discovery order:
// environment/PATH -> mise shims -> Homebrew -> standard directories ->
// QA date-directory tooling node_modules/.bin (last resort).
func (r *Resolver) findCandidates(bin string, extra ...string) []candidate {
	var out []candidate
	seen := map[string]bool{}
	add := func(path, source string) {
		path = strings.TrimSpace(path)
		if path == "" {
			return
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			abs = path
		}
		if seen[abs] {
			return
		}
		seen[abs] = true
		out = append(out, candidate{path: path, source: source})
	}

	// 1. PATH lookup through the runner (FakeRunner can stub it).
	if p, err := r.Runner.LookPath(bin); err == nil && strings.TrimSpace(p) != "" {
		add(p, "path")
	}

	home := r.homeDir()
	// 2. mise shims.
	for _, shimDir := range []string{
		filepath.Join(home, ".local", "share", "mise", "shims"),
		filepath.Join(home, ".mise", "shims"),
	} {
		add(filepath.Join(shimDir, bin), "mise-shim")
	}

	// 3. Homebrew prefixes (Apple Silicon then Intel).
	for _, brewBin := range []string{"/opt/homebrew/bin", "/usr/local/bin"} {
		add(filepath.Join(brewBin, bin), "homebrew")
	}

	// 4. Caller-supplied standard locations (e.g. Android SDK platform-tools).
	for _, p := range extra {
		add(p, "standard")
	}

	// 5. Last-resort QA worker tooling directories.
	for _, pattern := range r.qaToolingGlobs(bin) {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		sort.Strings(matches)
		for _, m := range matches {
			add(m, "qa-tooling")
		}
	}
	return out
}

// qaToolingGlobs bounds the last-resort search for binaries bundled inside
// dated QA worker directories' tooling/node_modules/.bin.
func (r *Resolver) qaToolingGlobs(bin string) []string {
	home := r.homeDir()
	if home == "" {
		return nil
	}
	return []string{
		filepath.Join(home, ".cache", "ego-qa", "*", "tooling", "node_modules", ".bin", bin),
		filepath.Join(home, ".agents", "qa-*", "tooling", "node_modules", ".bin", bin),
		filepath.Join(home, "Developer", "Personal", "qa-*", "tooling", "node_modules", ".bin", bin),
	}
}

// resolveTool finds bin and probes its version with the given arguments.
func (r *Resolver) resolveTool(ctx context.Context, bin string, versionArgs []string, parse func(string) string, extra ...string) ToolInfo {
	cands := r.findCandidates(bin, extra...)
	for _, c := range cands {
		if !fileExists(c.path) && c.source != "path" {
			continue
		}
		info := ToolInfo{Found: true, Path: c.path, Source: c.source}
		out := r.probeOutput(ctx, c.path, versionArgs...)
		info.Version = parse(out)
		return info
	}
	return ToolInfo{Found: false}
}

// resolvePython checks python3 before the legacy python name.
func (r *Resolver) resolvePython(ctx context.Context) ToolInfo {
	for _, bin := range []string{"python3", "python"} {
		info := r.resolveTool(ctx, bin, []string{"--version"}, ParsePythonVersion)
		if info.Found {
			return info
		}
	}
	return ToolInfo{Found: false}
}

func (r *Resolver) probeOutput(ctx context.Context, name string, args ...string) string {
	pctx, cancel := context.WithTimeout(ctx, r.timeout())
	defer cancel()
	res, _ := r.Runner.Run(pctx, name, args...)
	return res.Stdout + "\n" + res.Stderr
}

func (r *Resolver) discoverAndroidSDK(home string) AndroidSDKInfo {
	var roots []string
	seen := map[string]bool{}
	addRoot := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		if strings.HasPrefix(p, "~/") {
			p = filepath.Join(home, strings.TrimPrefix(p, "~/"))
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			abs = p
		}
		if seen[abs] {
			return
		}
		info, err := os.Stat(abs)
		if err != nil || !info.IsDir() {
			return
		}
		seen[abs] = true
		roots = append(roots, abs)
	}

	addRoot(r.env("ANDROID_HOME"))
	addRoot(r.env("ANDROID_SDK_ROOT"))
	addRoot(filepath.Join(home, "Library", "Android", "sdk"))
	addRoot(filepath.Join(home, "Android", "Sdk"))
	addRoot("/opt/android-sdk")
	addRoot("/usr/local/share/android-sdk")
	addRoot("/usr/lib/android-sdk")

	sdk := AndroidSDKInfo{Roots: roots, Platforms: []string{}, BuildTools: []string{}}
	var platforms, buildTools []string
	best := ""
	for _, root := range roots {
		hasPlatforms := dirExists(filepath.Join(root, "platforms"))
		hasBuildTools := dirExists(filepath.Join(root, "build-tools"))
		if best == "" && (hasPlatforms || hasBuildTools) {
			best = root
		}
		platforms = append(platforms, listSubDirs(filepath.Join(root, "platforms"))...)
		buildTools = append(buildTools, listSubDirs(filepath.Join(root, "build-tools"))...)
	}
	if best == "" && len(roots) > 0 {
		best = roots[0]
	}
	sdk.Root = best
	sdk.Platforms = dedupSorted(platforms)
	sdk.BuildTools = dedupSorted(buildTools)
	if best != "" {
		adbPath := filepath.Join(best, "platform-tools", "adb")
		if fileExists(adbPath) {
			sdk.AdbPath = adbPath
		}
	}
	return sdk
}

func (r *Resolver) discoverJDKs(ctx context.Context, home string) []JDKInfo {
	var jdks []JDKInfo
	seen := map[string]bool{}
	add := func(homeDir, source string) {
		homeDir = strings.TrimSpace(homeDir)
		if homeDir == "" {
			return
		}
		abs, err := filepath.Abs(homeDir)
		if err != nil {
			abs = homeDir
		}
		if seen[abs] {
			return
		}
		javaBin := filepath.Join(abs, "bin", "java")
		if !fileExists(javaBin) {
			return
		}
		seen[abs] = true
		info := JDKInfo{Home: abs, JavaBin: javaBin, Source: source}
		info.Version = ParseJavaVersion(r.probeOutput(ctx, javaBin, "-version"))
		info.Major = JavaMajor(info.Version)
		if info.Major == 0 {
			info.Major = MajorFromPath(abs)
		}
		jdks = append(jdks, info)
	}

	// 1. JAVA_HOME environment variable.
	add(r.env("JAVA_HOME"), "env")

	// 2. java on PATH (home may be unknown for mise shims).
	if p, err := r.Runner.LookPath("java"); err == nil && strings.TrimSpace(p) != "" {
		info := JDKInfo{JavaBin: p, Source: "path"}
		info.Version = ParseJavaVersion(r.probeOutput(ctx, p, "-version"))
		info.Major = JavaMajor(info.Version)
		if resolved, err := filepath.EvalSymlinks(p); err == nil {
			// A Homebrew or standard JDK symlink often points into <home>/bin/java.
			if strings.HasSuffix(resolved, filepath.Join("bin", "java")) {
				info.Home = filepath.Dir(filepath.Dir(resolved))
				if info.Major == 0 {
					info.Major = MajorFromPath(info.Home)
				}
			}
		}
		jdks = append(jdks, info)
	}

	// 3. mise installed JDKs (versioned directories plus aliases/symlinks).
	for _, base := range []string{
		filepath.Join(home, ".local", "share", "mise", "installs", "java"),
		filepath.Join(home, ".mise", "installs", "java"),
	} {
		entries, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, e := range entries {
			add(filepath.Join(base, e.Name()), "mise-install")
		}
	}

	// 4. Homebrew openjdk formulae.
	for _, pattern := range []string{
		"/opt/homebrew/opt/openjdk@*/libexec/openjdk.jdk/Contents/Home",
		"/opt/homebrew/opt/openjdk/libexec/openjdk.jdk/Contents/Home",
		"/usr/local/opt/openjdk@*/libexec/openjdk.jdk/Contents/Home",
		"/usr/local/opt/openjdk/libexec/openjdk.jdk/Contents/Home",
	} {
		matches, _ := filepath.Glob(pattern)
		for _, m := range matches {
			add(m, "homebrew")
		}
	}

	// 5. Standard macOS JVM bundles and Android Studio JBR.
	for _, pattern := range []string{
		"/Library/Java/JavaVirtualMachines/*.jdk/Contents/Home",
		"/Library/Java/JavaVirtualMachines/*/Contents/Home",
		"/Applications/Android Studio.app/Contents/jbr/Contents/Home",
		"/Applications/Android Studio Preview.app/Contents/jbr/Contents/Home",
	} {
		matches, _ := filepath.Glob(pattern)
		for _, m := range matches {
			add(m, "standard")
		}
	}

	// Prefer newer majors first while keeping discovery order stable within a major.
	sort.SliceStable(jdks, func(i, j int) bool {
		return jdks[i].Major > jdks[j].Major
	})
	return jdks
}

func (r *Resolver) resolveGradle(ctx context.Context, home string) GradleInfo {
	g := GradleInfo{}
	wd := r.workDir()
	wrapperProps := filepath.Join(wd, "gradle", "wrapper", "gradle-wrapper.properties")
	if data, err := os.ReadFile(wrapperProps); err == nil {
		g.WrapperPath = wrapperProps
		g.WrapperVersion = ParseWrapperVersion(string(data))
	}
	info := r.resolveTool(ctx, "gradle", []string{"--version"}, ParseGradleVersion)
	if info.Found {
		g.Path = info.Path
		g.Version = info.Version
	}
	return g
}

// selectDefaultJDK returns the active JAVA_HOME JDK when it was discovered,
// otherwise the highest-major discovered JDK (list is major-sorted).
func selectDefaultJDK(jdks []JDKInfo, envHome string) JDKInfo {
	if strings.TrimSpace(envHome) != "" {
		abs, err := filepath.Abs(envHome)
		if err != nil {
			abs = envHome
		}
		for _, j := range jdks {
			if j.Home == abs {
				return j
			}
		}
	}
	for _, j := range jdks {
		if j.Home != "" {
			return j
		}
	}
	if len(jdks) > 0 {
		return jdks[0]
	}
	return JDKInfo{}
}

// SelectBuildJDK picks the JDK for an Android/Gradle build.
// requested is "" (auto: prefer 17 then 21), "17", or "21".
func SelectBuildJDK(jdks []JDKInfo, requested string) (JDKInfo, error) {
	wanted := 0
	if requested != "" {
		n, err := strconv.Atoi(requested)
		if err != nil || (n != 17 && n != 21) {
			return JDKInfo{}, cli.ValidationError("INVALID_JDK", fmt.Sprintf("Invalid --jdk %q (expected 17 or 21).", requested))
		}
		wanted = n
	}
	pick := func(major int) (JDKInfo, bool) {
		for _, j := range jdks {
			if j.Home != "" && j.Major == major {
				return j, true
			}
		}
		return JDKInfo{}, false
	}
	if wanted != 0 {
		if j, ok := pick(wanted); ok {
			return j, nil
		}
		return JDKInfo{}, cli.OfflineError("TOOLCHAIN_MISSING",
			fmt.Sprintf("JDK %d was requested but no matching installation was discovered.", wanted)).
			WithRemediation(fmt.Sprintf("Install a Temurin JDK %d via mise (`mise install java@temurin-%d`) or Homebrew (`brew install openjdk@%d`), then re-run `spacepro toolchain resolve --json`.", wanted, wanted, wanted)).
			WithNextCommands("spacepro toolchain resolve --json")
	}
	for _, major := range []int{17, 21} {
		if j, ok := pick(major); ok {
			return j, nil
		}
	}
	return JDKInfo{}, cli.OfflineError("TOOLCHAIN_MISSING", "No JDK 17 or 21 installation was discovered for the Android Gradle build.").
		WithRemediation("Install Temurin JDK 17 or 21 via mise (`mise install java@temurin-17`) or Android Studio, then run `spacepro toolchain resolve --json`.").
		WithNextCommands("spacepro toolchain resolve --json")
}

// BuildExports renders eval-able shell export lines for the resolved toolchain.
func BuildExports(rep *Report) []string {
	lines := []string{}
	if rep.JDK.Home != "" {
		lines = append(lines, "export JAVA_HOME="+strconv.Quote(rep.JDK.Home))
	}
	if rep.AndroidSDK.Root != "" {
		lines = append(lines, "export ANDROID_HOME="+strconv.Quote(rep.AndroidSDK.Root))
		lines = append(lines, "export ANDROID_SDK_ROOT="+strconv.Quote(rep.AndroidSDK.Root))
	}
	var pathParts []string
	if rep.JDK.Home != "" {
		pathParts = append(pathParts, filepath.Join(rep.JDK.Home, "bin"))
	}
	if rep.AndroidSDK.AdbPath != "" {
		pathParts = append(pathParts, filepath.Dir(rep.AndroidSDK.AdbPath))
	}
	if len(pathParts) > 0 {
		lines = append(lines, "export PATH="+strconv.Quote(strings.Join(pathParts, string(os.PathListSeparator)))+":$PATH")
	}
	return lines
}

func collectMissing(rep *Report) []string {
	var missing []string
	if !rep.Adb.Found {
		missing = append(missing, "adb")
	}
	if rep.JDK.Home == "" {
		missing = append(missing, "jdk")
	}
	if rep.AndroidSDK.Root == "" {
		missing = append(missing, "android-sdk")
	}
	if rep.Gradle.Path == "" && rep.Gradle.WrapperVersion == "" {
		missing = append(missing, "gradle")
	}
	return missing
}

// --- pure version parsers (table-tested) ---

var (
	reADBVersion    = regexp.MustCompile(`(?m)^Version\s+([0-9]+\.[0-9]+\.[0-9]+)`)
	reADBDebug      = regexp.MustCompile(`Android Debug Bridge version\s+([0-9.]+)`)
	reJavaVersion   = regexp.MustCompile(`version\s+"([^"]+)"`)
	reGradleVersion = regexp.MustCompile(`(?m)^Gradle\s+([0-9][0-9A-Za-z.\-]*)`)
	reScrcpyVersion = regexp.MustCompile(`(?i)scrcpy\s+v?([0-9]+\.[0-9]+(?:\.[0-9]+)?)`)
	reFFmpegVersion = regexp.MustCompile(`(?i)ffmpeg\s+version\s+([0-9][0-9A-Za-z.\-]*)`)
	reFFprobeVer    = regexp.MustCompile(`(?i)ffprobe\s+version\s+([0-9][0-9A-Za-z.\-]*)`)
	reCwebpVersion  = regexp.MustCompile(`(?i)cwebp\s+([0-9]+\.[0-9]+(?:\.[0-9]+)?)`)
	reMagickVersion = regexp.MustCompile(`ImageMagick\s+([0-9]+\.[0-9]+(?:\.[0-9]+)?(?:-[0-9]+)?)`)
	reInkscapeVer   = regexp.MustCompile(`(?i)inkscape\s+([0-9]+\.[0-9]+(?:\.[0-9]+)?)`)
	reNodeVersion   = regexp.MustCompile(`^v?([0-9]+\.[0-9]+\.[0-9]+)`)
	rePythonVersion = regexp.MustCompile(`Python\s+([0-9]+\.[0-9]+\.[0-9]+)`)
	reSemver        = regexp.MustCompile(`([0-9]+\.[0-9]+(?:\.[0-9]+)?)`)
	reWrapperVer    = regexp.MustCompile(`gradle-([0-9][0-9A-Za-z.\-]*)-bin\.zip`)
	reJDKSegment    = regexp.MustCompile(`(?:temurin-|openjdk@?|jdk-|java-)?([0-9]{1,2})(?:[._-]|$)`)
	reJDKMarker     = regexp.MustCompile(`(?:temurin-|openjdk@|jdk-|java-)([0-9]{1,2})`)
)

// ParseADBVersion extracts the platform-tools version (e.g. "37.0.3") from
// `adb version` output, falling back to the bridge protocol version.
func ParseADBVersion(out string) string {
	if m := reADBVersion.FindStringSubmatch(out); len(m) == 2 {
		return m[1]
	}
	if m := reADBDebug.FindStringSubmatch(out); len(m) == 2 {
		return m[1]
	}
	return ""
}

// ParseJavaVersion extracts the version string from `java -version` output.
func ParseJavaVersion(out string) string {
	if m := reJavaVersion.FindStringSubmatch(out); len(m) == 2 {
		return m[1]
	}
	return ""
}

// JavaMajor returns the major Java version (17 for "17.0.21", 8 for "1.8.0_392").
func JavaMajor(version string) int {
	v := strings.TrimPrefix(strings.TrimSpace(version), "v")
	if v == "" {
		return 0
	}
	parts := strings.SplitN(v, ".", 3)
	if len(parts) >= 2 && parts[0] == "1" {
		if n, err := strconv.Atoi(leadingDigits(parts[1])); err == nil {
			return n
		}
	}
	if n, err := strconv.Atoi(leadingDigits(parts[0])); err == nil {
		return n
	}
	return 0
}

// MajorFromPath infers the JDK major version from any segment of an
// installation path (e.g. .../openjdk@17/.../Home or .../temurin-21.jdk/...).
func MajorFromPath(home string) int {
	for _, seg := range strings.Split(filepath.ToSlash(home), "/") {
		if n := majorFromJDKSegment(seg); n > 0 {
			return n
		}
	}
	return 0
}

func majorFromJDKSegment(seg string) int {
	// Explicit version markers are authoritative.
	if m := reJDKMarker.FindStringSubmatch(seg); len(m) == 2 {
		if n, err := strconv.Atoi(m[1]); err == nil && n >= 1 && n <= 99 {
			return n
		}
	}
	// A segment that starts with the major version (e.g. "17.0.21" or "17").
	if m := reJDKSegment.FindStringSubmatch(seg); len(m) == 2 {
		if n, err := strconv.Atoi(m[1]); err == nil && n >= 1 && n <= 99 {
			return n
		}
	}
	return 0
}

// ParseWrapperVersion extracts the Gradle version from
// gradle/wrapper/gradle-wrapper.properties content.
func ParseWrapperVersion(props string) string {
	if m := reWrapperVer.FindStringSubmatch(props); len(m) == 2 {
		return m[1]
	}
	return ""
}

func ParseGradleVersion(out string) string {
	if m := reGradleVersion.FindStringSubmatch(out); len(m) == 2 {
		return m[1]
	}
	return ParseGenericVersion(out)
}

func ParseScrcpyVersion(out string) string {
	if m := reScrcpyVersion.FindStringSubmatch(out); len(m) == 2 {
		return m[1]
	}
	return ParseGenericVersion(out)
}

func ParseFFmpegVersion(out string) string {
	if m := reFFmpegVersion.FindStringSubmatch(out); len(m) == 2 {
		return m[1]
	}
	return ParseGenericVersion(out)
}

func ParseFFprobeVersion(out string) string {
	if m := reFFprobeVer.FindStringSubmatch(out); len(m) == 2 {
		return m[1]
	}
	return ParseGenericVersion(out)
}

func ParseCwebpVersion(out string) string {
	if m := reCwebpVersion.FindStringSubmatch(out); len(m) == 2 {
		return m[1]
	}
	return ParseGenericVersion(out)
}

func ParseMagickVersion(out string) string {
	if m := reMagickVersion.FindStringSubmatch(out); len(m) == 2 {
		return m[1]
	}
	return ParseGenericVersion(out)
}

func ParseInkscapeVersion(out string) string {
	if m := reInkscapeVer.FindStringSubmatch(out); len(m) == 2 {
		return m[1]
	}
	return ParseGenericVersion(out)
}

func ParseNodeVersion(out string) string {
	line := strings.TrimSpace(firstLine(out))
	if m := reNodeVersion.FindStringSubmatch(line); len(m) == 2 {
		return m[1]
	}
	return ParseGenericVersion(out)
}

func ParsePythonVersion(out string) string {
	if m := rePythonVersion.FindStringSubmatch(out); len(m) == 2 {
		return m[1]
	}
	return ParseGenericVersion(out)
}

// ParseGenericVersion extracts the first semver-like token from version output.
func ParseGenericVersion(out string) string {
	if m := reSemver.FindStringSubmatch(out); len(m) == 2 {
		return m[1]
	}
	return ""
}

func leadingDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
			continue
		}
		break
	}
	return b.String()
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func dirExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

func listSubDirs(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		} else if e.Type()&os.ModeSymlink != 0 {
			if info, err := os.Stat(filepath.Join(dir, e.Name())); err == nil && info.IsDir() {
				names = append(names, e.Name())
			}
		}
	}
	return names
}

func dedupSorted(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// RegisterToolchainCommands attaches the `spacepro toolchain` command group.
func RegisterToolchainCommands(root *cobra.Command, app *cli.App) {
	group := cli.NewGroupCommand(
		"toolchain",
		"Discover the local build toolchain and emit reproducible environment exports",
		"Read-only discovery of adb, Android SDK, JDK 17/21, Gradle wrapper, and companion "+
			"media/CLI tools. Output is the single spacepro JSON Envelope; `--export` prints "+
			"eval-able shell lines for JAVA_HOME / ANDROID_HOME / PATH.",
	)
	group.AddCommand(newResolveCmd(app))
	root.AddCommand(group)
}

func newResolveCmd(app *cli.App) *cobra.Command {
	var exportOnly bool
	cmd := &cobra.Command{
		Use:   "resolve",
		Short: "Resolve local toolchain paths and versions for reproducible builds",
		Long: "Discovers tools in documented order (environment variables, PATH, mise shims/installs, " +
			"Homebrew, standard directories, then QA tooling node_modules/.bin) and probes each version " +
			"with a short timeout. Missing tools are reported with found=false; the command never mutates the host.",
		Example: "  spacepro toolchain resolve --json\n" +
			"  eval \"$(spacepro toolchain resolve --export)\"\n" +
			"  spacepro toolchain resolve --export",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			resolver := NewResolver(app.Runner, app.Getenv)
			report := resolver.Resolve(cmd.Context())
			return app.WriteResult(cmd, nil, report, func(w io.Writer, color bool) {
				RenderResolveHuman(w, color, report, exportOnly)
			})
		},
	}
	// Avoid backticks in Usage: pflag's UnquoteUsage treats the first
	// backtick fragment as the flag placeholder name, which would render the
	// whole eval command as the type column in --help.
	cmd.Flags().BoolVar(&exportOnly, "export", false, "Print eval-able shell export lines only (usage: eval \"$(spacepro toolchain resolve --export)\")")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// RenderResolveHuman renders the human TTY view of a resolve report.
func RenderResolveHuman(w io.Writer, color bool, rep *Report, exportOnly bool) {
	if exportOnly {
		for _, line := range rep.Exports {
			fmt.Fprintln(w, line)
		}
		return
	}

	cli.PrintHeader(w, "Toolchain Resolve", color)
	cli.PrintKV(w, "Host", fmt.Sprintf("%s/%s", rep.HostOS, rep.HostArch))
	renderToolKV(w, "adb", rep.Adb, color)
	renderToolKV(w, "scrcpy", rep.Scrcpy, color)
	renderToolKV(w, "ffmpeg", rep.Ffmpeg, color)
	renderToolKV(w, "ffprobe", rep.Ffprobe, color)
	renderToolKV(w, "cwebp", rep.Cwebp, color)
	renderToolKV(w, "magick", rep.Magick, color)
	renderToolKV(w, "inkscape", rep.Inkscape, color)
	renderToolKV(w, "tailcat", rep.Tailcat, color)
	renderToolKV(w, "pico-cli", rep.PicoCLI, color)
	renderToolKV(w, "ego-qa", rep.EgoQA, color)
	renderToolKV(w, "node", rep.Node, color)
	renderToolKV(w, "python", rep.Python, color)

	cli.PrintHeader(w, "JDKs", color)
	if len(rep.JDKs) == 0 {
		cli.PrintWarning(w, "No JDK discovered (set JAVA_HOME or install via mise).", color)
	} else {
		rows := make([][]string, 0, len(rep.JDKs))
		for _, j := range rep.JDKs {
			rows = append(rows, []string{strconv.Itoa(j.Major), j.Version, j.Source, j.Home})
		}
		cli.PrintTable(w, []string{"MAJOR", "VERSION", "SOURCE", "HOME"}, rows)
	}

	cli.PrintHeader(w, "Android SDK", color)
	cli.PrintKV(w, "Root", rep.AndroidSDK.Root)
	cli.PrintKV(w, "Platforms", strings.Join(rep.AndroidSDK.Platforms, ", "))
	cli.PrintKV(w, "Build tools", strings.Join(rep.AndroidSDK.BuildTools, ", "))
	cli.PrintKV(w, "adb", rep.AndroidSDK.AdbPath)

	cli.PrintHeader(w, "Gradle", color)
	cli.PrintKV(w, "Wrapper", rep.Gradle.WrapperVersion)
	cli.PrintKV(w, "Installed", rep.Gradle.Version)
	cli.PrintKV(w, "Path", rep.Gradle.Path)

	if len(rep.Missing) > 0 {
		cli.PrintWarning(w, "Core toolchain missing: "+strings.Join(rep.Missing, ", "), color)
	}
	cli.PrintHint(w, "Inject the resolved environment with: eval \"$(spacepro toolchain resolve --export)\"", color)
}

func renderToolKV(w io.Writer, key string, t ToolInfo, color bool) {
	if !t.Found {
		cli.PrintKV(w, key, cli.Badge("MISSING", color)+" not found")
		return
	}
	version := t.Version
	if version == "" {
		version = "version unknown"
	}
	cli.PrintKV(w, key, fmt.Sprintf("%s %s (%s)", cli.Badge("OK", color), version, t.Path))
}
