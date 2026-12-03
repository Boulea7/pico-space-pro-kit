// Package build implements `spacepro app build`: reproducible Android (Gradle)
// and Go builds with resolved toolchain environment, per-project flock,
// file logs, JUnit test statistics and APK/binary artifact manifests.
package build

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/toolchain"
)

const (
	targetAndroid  = "android"
	targetGo       = "go"
	variantDebug   = "debug"
	variantRelease = "release"

	logTailMaxBytes = 4000
)

// Options are the local flags of `spacepro app build`.
type Options struct {
	Project string
	Target  string
	Variant string
	Tasks   string
	JDK     string
	Offline bool
	LogDir  string
}

// StageRecord describes one executed (or planned) build stage.
type StageRecord struct {
	Name       string   `json:"name"`
	Command    []string `json:"command,omitempty"`
	Status     string   `json:"status"` // planned | start | ok | failed | skipped
	ExitCode   int      `json:"exit_code,omitempty"`
	DurationMS int64    `json:"duration_ms,omitempty"`
	Detail     string   `json:"detail,omitempty"`
}

// Artifact describes a produced APK or Go binary with content identity.
type Artifact struct {
	Kind    string `json:"kind"` // apk | binary
	Variant string `json:"variant,omitempty"`
	Path    string `json:"path"`
	Bytes   int64  `json:"bytes"`
	SHA256  string `json:"sha256"`
	Package string `json:"package,omitempty"`
}

// BuildResult is the structured payload of `spacepro app build`.
type BuildResult struct {
	Project   string            `json:"project"`
	Target    string            `json:"target"`
	Variant   string            `json:"variant"`
	Tasks     []string          `json:"tasks"`
	JDK       string            `json:"jdk,omitempty"`
	Offline   bool              `json:"offline,omitempty"`
	DryRun    bool              `json:"dry_run,omitempty"`
	Status    string            `json:"status"` // planned | success | failed
	CacheDir  string            `json:"cache_dir,omitempty"`
	LockPath  string            `json:"lock_path,omitempty"`
	LogPath   string            `json:"log_path,omitempty"`
	LogTail   string            `json:"log_tail,omitempty"`
	Env       map[string]string `json:"environment,omitempty"`
	Command   []string          `json:"command,omitempty"`
	Commands  [][]string        `json:"commands,omitempty"`
	Stages    []StageRecord     `json:"stages,omitempty"`
	Tests     *TestStats        `json:"tests,omitempty"`
	Artifacts []Artifact        `json:"artifacts,omitempty"`
	Toolchain *toolchain.Report `json:"toolchain,omitempty"`
	Summary   string            `json:"summary,omitempty"`
}

// phaseEvent is one NDJSON stream line emitted while a build runs.
type phaseEvent struct {
	Type       string `json:"type"`
	Phase      string `json:"phase"`
	Status     string `json:"status,omitempty"`
	Name       string `json:"name,omitempty"`
	ExitCode   int    `json:"exit_code,omitempty"`
	DurationMS int64  `json:"duration_ms,omitempty"`
	Message    string `json:"message,omitempty"`
}

type plannedStage struct {
	Name    string
	Command []string
	Env     []string
}

type buildPlan struct {
	result   BuildResult
	stages   []plannedStage
	logDir   string
	goBinary string
}

// RegisterAppCommands attaches the `spacepro app` command group.
func RegisterAppCommands(root *cobra.Command, app *cli.App) {
	group := cli.NewGroupCommand(
		"app",
		"Build, inspect and package PICO Space Pro applications",
		"Application build orchestration for Android/Gradle projects (with JUnit stats and APK "+
			"artifact manifests) and Go projects (reproducible CGO_ENABLED=0 builds).",
	)
	group.AddCommand(newBuildCmd(app))
	root.AddCommand(group)
}

func newBuildCmd(app *cli.App) *cobra.Command {
	var opts Options
	cmd := &cobra.Command{
		Use:   "build",
		Short: "Build an Android (Gradle) or Go project with resolved toolchain, lock, logs and reports",
		Long: "Resolves the local toolchain via the same discovery as `spacepro toolchain resolve`, injects " +
			"JAVA_HOME / ANDROID_HOME, serializes builds of the same project with a flock under " +
			"~/.cache/spacepro/locks, writes a full log under ~/.cache/spacepro/logs, parses JUnit XML " +
			"for test totals, and reports APK/binary path, bytes and SHA-256.\n\n" +
			"Default runs the build synchronously. Use --dry-run to print the resolved environment and argv " +
			"without acquiring the lock or running any build process.",
		Example: "  spacepro app build --project ~/Developer/Personal/vibelab-starter --jdk 17 --json\n" +
			"  spacepro app build --project ./my-go-cli --target go --tasks test,assemble --dry-run\n" +
			"  spacepro app build --project ./app --variant release --tasks assemble --offline --ndjson",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runBuild(cmd, app, opts)
		},
	}
	cmd.Flags().StringVar(&opts.Project, "project", "", "Project directory containing gradlew/build.gradle* or go.mod (required)")
	cmd.Flags().StringVar(&opts.Target, "target", "", "Build target: android|go (default: auto-detect from project files)")
	cmd.Flags().StringVar(&opts.Variant, "variant", variantDebug, "Android build variant: debug|release")
	cmd.Flags().StringVar(&opts.Tasks, "tasks", "test,assemble", "Comma-separated tasks: test,assemble,lint (mapped per target) or raw task names")
	cmd.Flags().StringVar(&opts.JDK, "jdk", "", "JDK major for Android/Gradle: 17|21 (default: prefer 17, then 21)")
	cmd.Flags().BoolVar(&opts.Offline, "offline", false, "Pass --offline to Gradle (use only cached dependencies)")
	cmd.Flags().StringVar(&opts.LogDir, "log-dir", "", "Directory for build logs (default: ~/.cache/spacepro/logs)")
	_ = cmd.MarkFlagRequired("project")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func runBuild(cmd *cobra.Command, app *cli.App, opts Options) error {
	ctx := cmd.Context()
	if app.Runner == nil {
		app.Runner = cli.OSRunner{}
	}

	projectAbs, err := validateProject(opts.Project)
	if err != nil {
		return err
	}
	target, err := detectTarget(opts.Target, projectAbs)
	if err != nil {
		return err
	}
	if opts.Variant != variantDebug && opts.Variant != variantRelease {
		return cli.ValidationError("INVALID_VARIANT", fmt.Sprintf("Invalid --variant %q (expected debug|release).", opts.Variant))
	}
	if opts.JDK != "" && opts.JDK != "17" && opts.JDK != "21" {
		return cli.ValidationError("INVALID_JDK", fmt.Sprintf("Invalid --jdk %q (expected 17|21).", opts.JDK))
	}
	tasks := parseTaskList(opts.Tasks)
	if len(tasks) == 0 {
		return cli.ValidationError("EMPTY_TASKS", "--tasks must contain at least one task (e.g. test,assemble).")
	}

	cacheDir := resolveCacheDir(app)
	logDir := strings.TrimSpace(opts.LogDir)
	if logDir == "" {
		logDir = filepath.Join(cacheDir, "logs")
	} else if !filepath.IsAbs(logDir) {
		logDir, _ = filepath.Abs(logDir)
	}
	lockPath := LockPath(cacheDir, projectAbs)

	resolver := toolchain.NewResolver(app.Runner, app.Getenv)
	tcReport := resolver.Resolve(ctx)

	plan, err := planBuild(app, opts, projectAbs, target, tasks, cacheDir, logDir, lockPath, tcReport)
	if err != nil {
		return err
	}
	result := &plan.result
	result.Toolchain = tcReport

	emitPhase(app, phaseEvent{Type: "phase", Phase: "resolve", Status: "ok", Name: target, Message: result.Summary})

	if app.Options.DryRun {
		result.DryRun = true
		result.Status = "planned"
		result.Summary = "Dry-run plan: resolved environment and commands only; no lock acquired and no build process executed."
		for _, st := range plan.stages {
			result.Stages = append(result.Stages, StageRecord{
				Name:    st.Name,
				Command: append([]string(nil), st.Command...),
				Status:  "planned",
			})
		}
		emitPhase(app, phaseEvent{Type: "phase", Phase: "plan", Status: "planned"})
		return app.WriteResult(cmd, nil, result, buildHumanRenderer(app, result))
	}

	lock, err := AcquireLock(lockPath)
	if err != nil {
		return cli.RuntimeError("BUILD_LOCK_FAILED", err.Error(), err)
	}
	defer func() { _ = lock.Release() }()
	result.LockPath = lockPath
	emitPhase(app, phaseEvent{Type: "phase", Phase: "lock", Status: "ok", Message: lockPath})

	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return cli.RuntimeError("LOG_DIR_FAILED", fmt.Sprintf("Cannot create log directory %s: %v", logDir, err), err)
	}
	logPath := filepath.Join(logDir, fmt.Sprintf("build-%s-%s-%s-%s.log",
		sanitizeName(filepath.Base(projectAbs)), target, opts.Variant, time.Now().Format("20060102-150405")))
	logFile, err := os.Create(logPath)
	if err != nil {
		return cli.RuntimeError("LOG_FILE_FAILED", fmt.Sprintf("Cannot create build log %s: %v", logPath, err), err)
	}
	defer logFile.Close()
	result.LogPath = logPath
	writeLogHeader(logFile, result)

	if target == targetGo && plan.goBinary != "" {
		if err := ensureGoOutputDir(plan.goBinary); err != nil {
			return cli.RuntimeError("BUILD_OUTPUT_DIR_FAILED", fmt.Sprintf("Cannot create Go output directory: %v", err), err)
		}
	}

	var outputBuilder strings.Builder
	var failure *stageFailure
	for i := range plan.stages {
		st := plan.stages[i]
		rec := StageRecord{Name: st.Name, Command: append([]string(nil), st.Command...), Status: "start"}
		result.Stages = append(result.Stages, rec)
		emitPhase(app, phaseEvent{Type: "phase", Phase: "stage", Status: "start", Name: st.Name})

		start := time.Now()
		res, runErr := app.Runner.RunWithEnv(ctx, st.Env, st.Command[0], st.Command[1:]...)
		rec.DurationMS = time.Since(start).Milliseconds()
		rec.ExitCode = res.ExitCode
		outputBuilder.WriteString(res.Stdout)
		outputBuilder.WriteString(res.Stderr)
		writeStageLog(logFile, st, res)

		if runErr != nil || res.ExitCode != 0 {
			rec.Status = "failed"
			rec.Detail = firstNonEmpty(strings.TrimSpace(res.Stderr), strings.TrimSpace(res.Stdout), errText(runErr))
			result.Stages[len(result.Stages)-1] = rec
			failure = &stageFailure{name: st.Name, exitCode: res.ExitCode, output: res.Stdout + "\n" + res.Stderr, err: runErr}
			emitPhase(app, phaseEvent{Type: "phase", Phase: "stage", Status: "failed", Name: st.Name, ExitCode: res.ExitCode})
			break
		}
		rec.Status = "ok"
		result.Stages[len(result.Stages)-1] = rec
		emitPhase(app, phaseEvent{Type: "phase", Phase: "stage", Status: "ok", Name: st.Name, DurationMS: rec.DurationMS})
	}
	_ = logFile.Close()

	// Collect reports and artifacts regardless of stage outcome so the failure
	// envelope carries test totals and any produced APKs.
	if target == targetAndroid {
		result.Tests = ScanJUnitReports(
			filepath.Join(projectAbs, "app", "build", "test-results"),
			filepath.Join(projectAbs, "build", "test-results"),
		)
		result.Artifacts = collectAndroidArtifacts(ctx, app.Runner, tcReport, projectAbs, opts.Variant)
	} else {
		result.Artifacts = collectGoArtifacts(plan.goBinary)
	}
	emitPhase(app, phaseEvent{Type: "phase", Phase: "reports", Status: "ok", Message: reportSummary(result)})

	result.LogTail = cli.RedactString(tailString(outputBuilder.String(), logTailMaxBytes))

	if failure != nil {
		result.Status = "failed"
		buildErr := classifyFailure(target, failure, result.Tests, logPath)
		result.Summary = buildErr.Detail.Message
		return app.WriteFailedResult(cmd, nil, result, buildErr, buildHumanRenderer(app, result))
	}

	// A Gradle run can exit 0 while JUnit reports failures (e.g. ignoreFailures).
	if result.Tests != nil && result.Tests.Failed+result.Tests.Errors > 0 {
		result.Status = "failed"
		buildErr := cli.NewError(cli.ExitConflict, "TESTS_FAILED",
			fmt.Sprintf("Tests failed: %d failed, %d errors, %d skipped (log: %s).",
				result.Tests.Failed, result.Tests.Errors, result.Tests.Skipped, logPath)).
			WithRemediation("Inspect the JUnit XML reports under build/test-results and the build log tail, fix the failing tests, then re-run `spacepro app build`.")
		result.Summary = buildErr.Detail.Message
		return app.WriteFailedResult(cmd, nil, result, buildErr, buildHumanRenderer(app, result))
	}

	result.Status = "success"
	result.Summary = fmt.Sprintf("%s %s build succeeded: %d stage(s), %d artifact(s)", target, opts.Variant, len(result.Stages), len(result.Artifacts))
	if result.Tests != nil && result.Tests.Total > 0 {
		result.Summary += fmt.Sprintf(", tests %d/%d passed", result.Tests.Passed, result.Tests.Total)
	}
	return app.WriteResult(cmd, nil, result, buildHumanRenderer(app, result))
}

type stageFailure struct {
	name     string
	exitCode int
	output   string
	err      error
}

func classifyFailure(target string, f *stageFailure, tests *TestStats, logPath string) *cli.CLIError {
	if target == targetAndroid && tests != nil && tests.Failed+tests.Errors > 0 {
		return cli.NewError(cli.ExitConflict, "TESTS_FAILED",
			fmt.Sprintf("Android tests failed: %d failed, %d errors (log: %s).", tests.Failed, tests.Errors, logPath)).
			WithRemediation("Inspect the JUnit XML reports and the build log tail; fix the failing tests before shipping the APK.")
	}
	if target == targetGo && f.name == "go-test" {
		return cli.NewError(cli.ExitConflict, "TESTS_FAILED",
			fmt.Sprintf("Go tests failed in stage %q (exit %d, log: %s).", f.name, f.exitCode, logPath)).
			WithRemediation("Inspect the Go test output in the build log and fix the failing tests.")
	}
	return cli.RuntimeError("BUILD_FAILED",
		fmt.Sprintf("Build stage %q failed with exit code %d (log: %s).", f.name, f.exitCode, logPath), f.err).
		WithRemediation("Open the build log for the compiler/tool error; fix the project and re-run `spacepro app build`.")
}

// planBuild resolves the concrete argv and injected environment for the target.
func planBuild(app *cli.App, opts Options, projectAbs, target string, tasks []string, cacheDir, logDir, lockPath string, tc *toolchain.Report) (*buildPlan, error) {
	result := BuildResult{
		Project:   projectAbs,
		Target:    target,
		Variant:   opts.Variant,
		Tasks:     append([]string(nil), tasks...),
		JDK:       opts.JDK,
		Offline:   opts.Offline,
		CacheDir:  cacheDir,
		LockPath:  lockPath,
		Env:       map[string]string{},
		Stages:    []StageRecord{},
		Artifacts: []Artifact{},
		Commands:  [][]string{},
	}
	plan := &buildPlan{result: result, logDir: logDir}

	inheritedPath := app.Getenv("PATH")
	if strings.TrimSpace(inheritedPath) == "" {
		inheritedPath = os.Getenv("PATH")
	}

	if target == targetAndroid {
		if tc.AndroidSDK.Root == "" {
			return nil, cli.OfflineError("TOOLCHAIN_MISSING", "Android SDK not found (set ANDROID_HOME/ANDROID_SDK_ROOT or install ~/Library/Android/sdk).").
				WithRemediation("Install Android SDK platform-tools, platforms and build-tools (Android Studio or `brew install --cask android-commandlinetools`), then run `spacepro toolchain resolve --json`.").
				WithNextCommands("spacepro toolchain resolve --json")
		}
		jdk, err := toolchain.SelectBuildJDK(tc.JDKs, opts.JDK)
		if err != nil {
			return nil, err
		}
		result.Env["JAVA_HOME"] = jdk.Home
		result.Env["ANDROID_HOME"] = tc.AndroidSDK.Root
		result.Env["ANDROID_SDK_ROOT"] = tc.AndroidSDK.Root
		result.Env["PATH"] = filepath.Join(jdk.Home, "bin") + string(os.PathListSeparator) +
			filepath.Join(tc.AndroidSDK.Root, "platform-tools") + string(os.PathListSeparator) + inheritedPath

		gradleCmd, err := androidGradleCommand(app, projectAbs)
		if err != nil {
			return nil, err
		}
		args := []string{"-p", projectAbs}
		for _, t := range tasks {
			args = append(args, mapAndroidTask(t, opts.Variant))
		}
		args = append(args, "--console=plain")
		if opts.Offline {
			args = append(args, "--offline")
		}
		argv := append(gradleCmd, args...)
		envEntries := envMapToEntries(result.Env)
		plan.stages = []plannedStage{{Name: "gradle", Command: argv, Env: envEntries}}
	} else {
		goPath, err := app.Runner.LookPath("go")
		if err != nil || strings.TrimSpace(goPath) == "" {
			return nil, cli.OfflineError("TOOLCHAIN_MISSING", "Go toolchain not found in PATH.").
				WithRemediation("Install Go 1.24+ (e.g. `mise install go` or https://go.dev/dl/) and run `spacepro toolchain resolve --json`.").
				WithNextCommands("spacepro toolchain resolve --json")
		}
		result.Env["CGO_ENABLED"] = "0"
		result.Env["GOFLAGS"] = "-trimpath"
		goEnv := envMapToEntries(result.Env)
		binName := goBinaryName(projectAbs)
		plan.goBinary = filepath.Join(projectAbs, "build", binName)

		for _, t := range tasks {
			switch strings.ToLower(strings.TrimSpace(t)) {
			case "test":
				argv := []string{goPath, "test", "-C", projectAbs, "./..."}
				plan.stages = append(plan.stages, plannedStage{Name: "go-test", Command: argv, Env: goEnv})
			case "assemble", "build":
				argv := []string{goPath, "build", "-C", projectAbs, "-trimpath", "-ldflags=-s -w", "-o", plan.goBinary, "."}
				plan.stages = append(plan.stages, plannedStage{Name: "go-build", Command: argv, Env: goEnv})
			default:
				// Raw Go tool/task token, e.g. `vet` -> `go vet -C <dir> ./...`.
				argv := []string{goPath, t, "-C", projectAbs, "./..."}
				plan.stages = append(plan.stages, plannedStage{Name: "go-" + strings.ToLower(t), Command: argv, Env: goEnv})
			}
		}
		if len(plan.stages) == 0 {
			return nil, cli.ValidationError("EMPTY_TASKS", "--tasks must contain at least one task.")
		}
	}

	for _, st := range plan.stages {
		plan.result.Commands = append(plan.result.Commands, append([]string(nil), st.Command...))
	}
	plan.result.Command = append([]string(nil), plan.stages[0].Command...)
	return plan, nil
}

func androidGradleCommand(app *cli.App, projectAbs string) ([]string, error) {
	wrapper := filepath.Join(projectAbs, "gradlew")
	if fileExists(wrapper) {
		return []string{wrapper}, nil
	}
	gradlePath, err := app.Runner.LookPath("gradle")
	if err != nil || strings.TrimSpace(gradlePath) == "" {
		return nil, cli.OfflineError("TOOLCHAIN_MISSING", "Neither the Gradle wrapper (./gradlew) nor a `gradle` binary on PATH was found.").
			WithRemediation("Generate the wrapper with `gradle wrapper` in the project, or install Gradle (`brew install gradle` / mise).").
			WithNextCommands("spacepro toolchain resolve --json")
	}
	return []string{gradlePath}, nil
}

// mapAndroidTask maps logical task names to variant-specific Gradle tasks.
// Unknown tokens are passed through verbatim as raw Gradle task names.
func mapAndroidTask(task, variant string) string {
	vc := strings.ToUpper(variant[:1]) + variant[1:]
	switch strings.ToLower(strings.TrimSpace(task)) {
	case "test":
		return "test" + vc + "UnitTest"
	case "assemble":
		return "assemble" + vc
	case "lint":
		return "lint" + vc
	default:
		return strings.TrimSpace(task)
	}
}

func validateProject(dir string) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", cli.ValidationError("PROJECT_REQUIRED", "--project must point at a project directory.")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", cli.ValidationError("INVALID_PROJECT_DIR", fmt.Sprintf("Cannot resolve project path %q: %v", dir, err))
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return "", cli.ValidationError("PROJECT_DIR_NOT_FOUND",
			fmt.Sprintf("Project directory does not exist or is not a directory: %s", dir)).
			WithRemediation("Pass the repository root containing gradlew/build.gradle.kts (Android) or go.mod (Go).")
	}
	return abs, nil
}

func detectTarget(explicit, projectAbs string) (string, error) {
	if strings.TrimSpace(explicit) != "" {
		if explicit != targetAndroid && explicit != targetGo {
			return "", cli.ValidationError("INVALID_TARGET", fmt.Sprintf("Invalid --target %q (expected android|go).", explicit))
		}
		if !targetMarkersPresent(explicit, projectAbs) {
			marker := "Gradle wrapper or build.gradle*"
			if explicit == targetGo {
				marker = "go.mod"
			}
			return "", cli.ValidationError("TARGET_NOT_DETECTED",
				fmt.Sprintf("--target %s requested but no %s found in %s.", explicit, marker, projectAbs))
		}
		return explicit, nil
	}
	hasAndroid := hasAndroidMarkers(projectAbs)
	hasGo := fileExists(filepath.Join(projectAbs, "go.mod"))
	switch {
	case hasAndroid && !hasGo:
		return targetAndroid, nil
	case hasGo && !hasAndroid:
		return targetGo, nil
	case hasAndroid && hasGo:
		return "", cli.ValidationError("TARGET_AMBIGUOUS",
			"Project contains both Gradle and Go build files; pass --target android or --target go explicitly.")
	default:
		return "", cli.ValidationError("NO_BUILD_SYSTEM",
			"No Gradle (gradlew/build.gradle*) or Go (go.mod) build files found in the project directory.").
			WithRemediation("Pass --target explicitly or point --project at the repository root.")
	}
}

func targetMarkersPresent(target, projectAbs string) bool {
	if target == targetAndroid {
		return hasAndroidMarkers(projectAbs)
	}
	return fileExists(filepath.Join(projectAbs, "go.mod"))
}

func hasAndroidMarkers(projectAbs string) bool {
	for _, name := range []string{"gradlew", "build.gradle", "build.gradle.kts", "settings.gradle", "settings.gradle.kts"} {
		if fileExists(filepath.Join(projectAbs, name)) {
			return true
		}
	}
	return false
}

func parseTaskList(raw string) []string {
	var tasks []string
	for _, t := range strings.Split(raw, ",") {
		if t = strings.TrimSpace(t); t != "" {
			tasks = append(tasks, t)
		}
	}
	return tasks
}

func resolveCacheDir(app *cli.App) string {
	if app.Getenv != nil {
		if v := strings.TrimSpace(app.Getenv("SPACEPRO_CACHE_DIR")); v != "" {
			return v
		}
		if h := strings.TrimSpace(app.Getenv("HOME")); h != "" {
			return filepath.Join(h, ".cache", "spacepro")
		}
	}
	if h, err := os.UserHomeDir(); err == nil {
		return filepath.Join(h, ".cache", "spacepro")
	}
	return filepath.Join(os.TempDir(), "spacepro-cache")
}

func goBinaryName(projectAbs string) string {
	if data, err := os.ReadFile(filepath.Join(projectAbs, "go.mod")); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "module ") {
				mod := strings.TrimSpace(strings.TrimPrefix(line, "module"))
				if mod != "" {
					return sanitizeName(filepath.Base(mod))
				}
			}
		}
	}
	return sanitizeName(filepath.Base(projectAbs))
}

func sanitizeName(s string) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-.")
	if out == "" {
		return "build"
	}
	return out
}

func envMapToEntries(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	entries := make([]string, 0, len(keys))
	for _, k := range keys {
		entries = append(entries, k+"="+m[k])
	}
	return entries
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func tailString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return "...(truncated)...\n" + s[len(s)-max:]
}

func reportSummary(r *BuildResult) string {
	if r.Tests != nil && r.Tests.Total > 0 {
		return fmt.Sprintf("tests=%d total (%d failed, %d skipped); artifacts=%d", r.Tests.Total, r.Tests.Failed+r.Tests.Errors, r.Tests.Skipped, len(r.Artifacts))
	}
	return fmt.Sprintf("artifacts=%d", len(r.Artifacts))
}

func emitPhase(app *cli.App, ev phaseEvent) {
	if app.Format() == "ndjson" {
		_ = app.WriteNDJSON(ev)
	}
}

func writeLogHeader(f *os.File, r *BuildResult) {
	fmt.Fprintf(f, "# spacepro app build log\n")
	fmt.Fprintf(f, "# time: %s\n", time.Now().UTC().Format(time.RFC3339))
	fmt.Fprintf(f, "# project: %s\n", cli.RedactString(r.Project))
	fmt.Fprintf(f, "# target: %s variant: %s tasks: %s\n", r.Target, r.Variant, strings.Join(r.Tasks, ","))
	for _, c := range r.Commands {
		fmt.Fprintf(f, "# command: %s\n", cli.RedactString(strings.Join(c, " ")))
	}
	keys := make([]string, 0, len(r.Env))
	for k := range r.Env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(f, "# env %s=%s\n", k, cli.RedactString(r.Env[k]))
	}
}

func writeStageLog(f *os.File, st plannedStage, res cli.CmdResult) {
	fmt.Fprintf(f, "\n$ %s\n", cli.RedactString(strings.Join(st.Command, " ")))
	for _, e := range st.Env {
		fmt.Fprintf(f, "# env %s\n", cli.RedactString(e))
	}
	if res.Stdout != "" {
		fmt.Fprint(f, cli.RedactString(res.Stdout))
	}
	if res.Stderr != "" {
		fmt.Fprintf(f, "\n[stderr]\n%s", cli.RedactString(res.Stderr))
	}
	fmt.Fprintf(f, "\n[exit=%d]\n", res.ExitCode)
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
