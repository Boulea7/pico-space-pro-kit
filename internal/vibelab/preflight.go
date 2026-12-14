// Package vibelab implements `spacepro vibelab` preflight gates for PICO Vibe Lab
// cloud builds and PICO Space Program submission readiness.
package vibelab

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const (
	// MaxAPKSizeBytes is the PICO Vibe Lab cloud/submission hard APK ceiling (100 MiB).
	MaxAPKSizeBytes int64 = 100 * 1024 * 1024
	// MaxSloganRunes is the Vibe Lab vibelab.yaml slogan length limit.
	MaxSloganRunes = 80
)

// Hooks allows deterministic clock injection in unit tests.
type Hooks struct {
	Now func() time.Time
}

// DefaultHooks returns production hooks for vibelab commands.
func DefaultHooks() Hooks {
	return Hooks{Now: time.Now}
}

func (h Hooks) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

// PreflightCheck is one evaluated compliance gate in a Vibe Lab preflight report.
type PreflightCheck struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Status      string   `json:"status"` // pass | warn | fail | info
	Blocking    bool     `json:"blocking"`
	Summary     string   `json:"summary"`
	Details     []string `json:"details,omitempty"`
	Remediation string   `json:"remediation,omitempty"`
}

// PreflightReport is the structured JSON payload of `spacepro vibelab preflight`.
type PreflightReport struct {
	DryRun          bool             `json:"dry_run,omitempty"`
	CheckedAt       time.Time        `json:"checked_at"`
	RepoDir         string           `json:"repo_dir"`
	APKPath         string           `json:"apk_path,omitempty"`
	APKAutoFound    bool             `json:"apk_auto_discovered,omitempty"`
	APKSizeBytes    int64            `json:"apk_size_bytes,omitempty"`
	AppNameYAML     string           `json:"app_name_yaml,omitempty"`
	AppNameAPK      string           `json:"app_name_apk,omitempty"`
	Verdict         string           `json:"verdict"` // pass | warn | fail | dry_run
	BlockingCount   int              `json:"blocking_count"`
	WarnCount       int              `json:"warn_count"`
	PassCount       int              `json:"pass_count"`
	SpatialWindows  int              `json:"spatial_window_indicators,omitempty"`
	SpatialFeatures []string         `json:"spatial_feature_indicators,omitempty"`
	Checks          []PreflightCheck `json:"checks"`
}

// RegisterVibeLabCommands attaches the `spacepro vibelab` command group to root.
func RegisterVibeLabCommands(root *cobra.Command, app *cli.App) {
	RegisterVibeLabCommandsWithHooks(root, app, DefaultHooks())
}

// RegisterVibeLabCommandsWithHooks attaches `spacepro vibelab` with injectable hooks.
func RegisterVibeLabCommandsWithHooks(root *cobra.Command, app *cli.App, hooks Hooks) {
	vlCmd := cli.NewGroupCommand(
		"vibelab",
		"PICO Vibe Lab cloud-build and Space Program preflight verification",
		"Validates repository structure, offline Gradle rules, vibelab.yaml contracts, AndroidManifest/ABI gates, APK freshness/parity, and spatial multi-window readiness before pushing to PICO Vibe Lab.",
	)

	vlCmd.AddCommand(newPreflightCmd(app, hooks))
	root.AddCommand(vlCmd)
}

func newPreflightCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		repoDir string
		apkPath string
		strict  bool
	)

	cmd := &cobra.Command{
		Use:   "preflight",
		Short: "Validate a repository and optional APK against PICO Vibe Lab cloud-build and Space Program gates",
		Long: "Runs deterministic offline checks matching the PICO Vibe Lab cloud builder and Space Program gates:\n" +
			"  1. Gradle project root == repository root (rejects Gradle buried under android/).\n" +
			"  2. Zero Node/Python/Network/Exec build hooks in build.gradle* / settings.gradle*.\n" +
			"  3. vibelab.yaml contract (app_name/title, slogan <=80 chars, exact 1 category/tag, asset files on disk).\n" +
			"  4. AndroidManifest experimental spatial API opt-in & 64-bit arm64-v8a-only abiFilters.\n" +
			"  5. Stale APK mtime vs app/src/main & gradle/ inputs (excluding src/test), <100 MiB size, and aapt2 app_name parity.\n" +
			"  6. Spatial multi-window / 5-star rubric advisory (>=2 spatial windows + >=2 spatial features).",
		Example: "  spacepro vibelab preflight --repo . --json\n" +
			"  spacepro vibelab preflight --repo ./my-xr-app --apk ./my-xr-app/app/build/outputs/apk/release/app-release.apk --json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repoDir = strings.TrimSpace(repoDir)
			if repoDir == "" {
				return cli.ValidationError("INVALID_REPO", "--repo must be a non-empty directory path.").
					WithRemediation("Pass --repo <path-to-project-root>.")
			}

			if app.Options.DryRun {
				plan := PreflightReport{
					DryRun:    true,
					CheckedAt: hooks.now().UTC(),
					RepoDir:   repoDir,
					APKPath:   strings.TrimSpace(apkPath),
					Verdict:   "dry_run",
					Checks: []PreflightCheck{
						{ID: "gradle_project_root", Title: "Gradle project root == repo root", Status: "info", Summary: "Would verify settings.gradle[.kts] and gradlew at repo root."},
						{ID: "gradle_offline_build_hooks", Title: "Zero Node/Python/Network build hooks", Status: "info", Summary: "Would scan build.gradle* and settings.gradle* for disallowed external/exec hooks."},
						{ID: "vibelab_yaml_contract", Title: "vibelab.yaml contract", Status: "info", Summary: "Would validate app_name, slogan <=80, exact 1 category/tag, and icon/poster/detail paths."},
						{ID: "manifest_and_abi", Title: "Manifest experimental API & 64-bit ABI", Status: "info", Summary: "Would check pico.spatial.use_experimental_api and reject 32-bit abiFilters."},
						{ID: "apk_freshness_and_parity", Title: "APK mtime freshness, <100 MiB & app_name parity", Status: "info", Summary: "Would check APK mtime vs app/src/main & gradle/ inputs, size <100 MiB, and aapt2 label parity."},
						{ID: "spatial_multiwindow_rubric", Title: "Spatial multi-window / 5-star rubric advisory", Status: "info", Summary: "Would scan source for >=2 spatial windows and >=2 spatial features."},
					},
				}
				return app.WriteResult(cmd, nil, plan, renderPreflightHuman(app, plan))
			}

			absRepo, err := filepath.Abs(repoDir)
			if err != nil {
				return cli.ValidationError("INVALID_REPO", fmt.Sprintf("Cannot resolve --repo %q: %v", repoDir, err))
			}
			st, err := os.Stat(absRepo)
			if err != nil || !st.IsDir() {
				return cli.ValidationError("INVALID_REPO", fmt.Sprintf("--repo %q does not exist or is not a directory.", repoDir)).
					WithRemediation("Pass a valid local repository root directory via --repo <dir>.")
			}

			explicitAPK := strings.TrimSpace(apkPath)
			if explicitAPK != "" {
				apkStat, aerr := os.Stat(explicitAPK)
				if aerr != nil || apkStat.IsDir() {
					return cli.ValidationError("INVALID_APK", fmt.Sprintf("--apk %q does not exist or is not a regular file.", explicitAPK)).
						WithRemediation("Build the release APK first or omit --apk for auto-discovery under app/build/outputs/apk/.")
				}
			}

			report := RunPreflight(cmd.Context(), app.Runner, hooks, PreflightOptions{
				RepoDir: absRepo,
				APKPath: explicitAPK,
				Strict:  strict,
			})

			render := renderPreflightHuman(app, report)
			if report.BlockingCount > 0 {
				gateErr := cli.RuntimeError(
					"VIBELAB_PREFLIGHT_FAILED",
					fmt.Sprintf("Vibe Lab preflight failed with %d blocking violation(s) and %d warning(s).", report.BlockingCount, report.WarnCount),
					nil,
				).WithRemediation("Resolve all blocking [FAIL] checks before submitting this repository to PICO Vibe Lab.").
					WithNextCommands(fmt.Sprintf("spacepro vibelab preflight --repo %s --json", repoDir))
				return app.WriteFailedResult(cmd, nil, report, gateErr, render)
			}
			return app.WriteResult(cmd, nil, report, render)
		},
	}

	cmd.Flags().StringVar(&repoDir, "repo", ".", "Repository root directory to inspect")
	cmd.Flags().StringVar(&apkPath, "apk", "", "Explicit APK path (defaults to newest .apk under app/build/outputs/apk/)")
	cmd.Flags().BoolVar(&strict, "strict", false, "Treat missing vibelab.yaml as a blocking failure")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// PreflightOptions configures one Vibe Lab preflight execution.
type PreflightOptions struct {
	RepoDir string
	APKPath string
	Strict  bool
}

// RunPreflight executes all six PICO Vibe Lab gates offline and returns a structured report.
func RunPreflight(ctx context.Context, runner cli.CommandRunner, hooks Hooks, opts PreflightOptions) PreflightReport {
	if runner == nil {
		runner = cli.OSRunner{}
	}
	report := PreflightReport{
		CheckedAt: hooks.now().UTC(),
		RepoDir:   opts.RepoDir,
	}

	// Gate 1: Gradle project root == repository root.
	report.Checks = append(report.Checks, checkGradleRoot(opts.RepoDir))

	// Collect Gradle files for Gates 2 & 4.
	gradleFiles := findGradleFiles(opts.RepoDir)

	// Gate 2: Zero Node/Python/Network/Exec build hooks.
	report.Checks = append(report.Checks, checkOfflineBuildHooks(opts.RepoDir, gradleFiles))

	// Gate 3: vibelab.yaml contract.
	yamlCheck, yamlAppName := checkVibeLabYAML(opts.RepoDir, opts.Strict)
	report.AppNameYAML = yamlAppName
	report.Checks = append(report.Checks, yamlCheck)

	// Gate 4: AndroidManifest experimental spatial API & 64-bit arm64-v8a-only abiFilters.
	report.Checks = append(report.Checks, checkManifestAndABI(opts.RepoDir, gradleFiles))

	// Gate 5: Stale APK mtime, <100 MiB size, and aapt2 app_name parity.
	resolvedAPK, autoFound := resolveAPKPath(opts.RepoDir, opts.APKPath)
	report.APKPath = resolvedAPK
	report.APKAutoFound = autoFound
	apkCheck, apkSize, apkLabel := checkAPKFreshnessAndParity(ctx, runner, opts.RepoDir, resolvedAPK, yamlAppName)
	report.APKSizeBytes = apkSize
	report.AppNameAPK = apkLabel
	report.Checks = append(report.Checks, apkCheck)

	// Gate 6: Spatial multi-window / 5-star rubric advisory.
	rubricCheck, winCount, features := checkSpatialRubric(opts.RepoDir)
	report.SpatialWindows = winCount
	report.SpatialFeatures = features
	report.Checks = append(report.Checks, rubricCheck)

	for _, c := range report.Checks {
		switch c.Status {
		case "fail":
			if c.Blocking {
				report.BlockingCount++
			}
		case "warn":
			report.WarnCount++
		case "pass":
			report.PassCount++
		}
	}

	switch {
	case report.BlockingCount > 0:
		report.Verdict = "fail"
	case report.WarnCount > 0:
		report.Verdict = "warn"
	default:
		report.Verdict = "pass"
	}

	return report
}

func checkGradleRoot(repoDir string) PreflightCheck {
	hasSettings := fileExists(filepath.Join(repoDir, "settings.gradle")) ||
		fileExists(filepath.Join(repoDir, "settings.gradle.kts"))
	hasGradlew := fileExists(filepath.Join(repoDir, "gradlew"))

	if hasSettings && hasGradlew {
		return PreflightCheck{
			ID:      "gradle_project_root",
			Title:   "Gradle project root == repository root",
			Status:  "pass",
			Summary: "Found root settings.gradle[.kts] and gradlew directly at repository root.",
		}
	}

	buriedInAndroid := fileExists(filepath.Join(repoDir, "android", "settings.gradle")) ||
		fileExists(filepath.Join(repoDir, "android", "settings.gradle.kts")) ||
		fileExists(filepath.Join(repoDir, "android", "gradlew"))

	var missing []string
	if !hasSettings {
		missing = append(missing, "settings.gradle or settings.gradle.kts")
	}
	if !hasGradlew {
		missing = append(missing, "gradlew")
	}

	if buriedInAndroid {
		return PreflightCheck{
			ID:       "gradle_project_root",
			Title:    "Gradle project root == repository root",
			Status:   "fail",
			Blocking: true,
			Summary:  fmt.Sprintf("Gradle project is buried under android/ (missing %s at repository root).", strings.Join(missing, " and ")),
			Details:  []string{"Detected Gradle files under android/ instead of repository root."},
			Remediation: "PICO Vibe Lab cloud builder runs `./gradlew assembleRelease` strictly at repository root. " +
				"Move settings.gradle[.kts], gradlew, and gradle/ to the repository root, or export a root-level submission wrapper repository.",
		}
	}

	return PreflightCheck{
		ID:          "gradle_project_root",
		Title:       "Gradle project root == repository root",
		Status:      "fail",
		Blocking:    true,
		Summary:     fmt.Sprintf("Missing %s directly at repository root.", strings.Join(missing, " and ")),
		Remediation: "Ensure settings.gradle (or settings.gradle.kts) and the Gradle wrapper (gradlew + gradle/wrapper/) live directly at the repository root.",
	}
}

func findGradleFiles(repoDir string) []string {
	var files []string
	seen := map[string]bool{}
	add := func(p string) {
		if fileExists(p) && !seen[p] {
			seen[p] = true
			files = append(files, p)
		}
	}

	rootNames := []string{"settings.gradle", "settings.gradle.kts", "build.gradle", "build.gradle.kts"}
	for _, n := range rootNames {
		add(filepath.Join(repoDir, n))
	}

	entries, err := os.ReadDir(repoDir)
	if err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			name := e.Name()
			if name == ".git" || name == ".gradle" || name == "build" || name == "node_modules" {
				continue
			}
			sub := filepath.Join(repoDir, name)
			for _, n := range rootNames {
				add(filepath.Join(sub, n))
			}
		}
	}
	sort.Strings(files)
	return files
}

var (
	disallowedHookPatterns = []struct {
		label string
		re    *regexp.Regexp
	}{
		{"npm/npx", regexp.MustCompile(`\b(?:npm|npx)\b`)},
		{"node", regexp.MustCompile(`(?:["']node["']|\bnode\s+[A-Za-z0-9_./-]|commandLine\s*\([^)]*\bnode\b)`)},
		{"python", regexp.MustCompile(`\b(?:python3?|pip3?)\b`)},
		{"curl/wget", regexp.MustCompile(`\b(?:curl|wget)\b`)},
		{"gradle Exec task", regexp.MustCompile(`\bExec\b|Exec::class|\bexec\s*\{|\bexecOperations\.exec\b|\bproject\.exec\b|\bcommandLine\s*\(|\bRuntime\.getRuntime\(\)\.exec\b|\bProcessBuilder\b`)},
	}
)

func checkOfflineBuildHooks(repoDir string, gradleFiles []string) PreflightCheck {
	if len(gradleFiles) == 0 {
		return PreflightCheck{
			ID:      "gradle_offline_build_hooks",
			Title:   "Zero Node/Python/Network build hooks",
			Status:  "warn",
			Summary: "No build.gradle* or settings.gradle* files found to scan for disallowed hooks.",
		}
	}

	var hits []string
	for _, path := range gradleFiles {
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		rel, _ := filepath.Rel(repoDir, path)
		cleaned := stripGradleComments(string(raw))
		lines := strings.Split(cleaned, "\n")
		for idx, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			var matchedLabels []string
			for _, p := range disallowedHookPatterns {
				if p.re.MatchString(trimmed) {
					matchedLabels = append(matchedLabels, p.label)
				}
			}
			if len(matchedLabels) > 0 {
				hits = append(hits, fmt.Sprintf("%s:%d [%s]: %s", filepath.ToSlash(rel), idx+1, strings.Join(matchedLabels, ", "), truncateSnippet(trimmed, 100)))
			}
		}
	}

	if len(hits) > 0 {
		return PreflightCheck{
			ID:       "gradle_offline_build_hooks",
			Title:    "Zero Node/Python/Network build hooks",
			Status:   "fail",
			Blocking: true,
			Summary:  fmt.Sprintf("Detected %d disallowed Node/Python/Network/Exec hook(s) in Gradle build scripts.", len(hits)),
			Details:  hits,
			Remediation: "PICO Vibe Lab builds strictly offline with `./gradlew assembleRelease` and without Node, Python, or network access. " +
				"Remove Exec/npm/python/curl/wget hooks and commit pre-generated or vendored assets directly in the repository.",
		}
	}

	return PreflightCheck{
		ID:      "gradle_offline_build_hooks",
		Title:   "Zero Node/Python/Network build hooks",
		Status:  "pass",
		Summary: fmt.Sprintf("Scanned %d Gradle file(s); no Node, Python, curl/wget, or Exec build hooks found.", len(gradleFiles)),
	}
}

// stripGradleComments replaces // and /* ... */ comment text with spaces while preserving line numbers.
func stripGradleComments(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	inBlock := false
	inLine := false
	inSingle := false
	inDouble := false

	for i := 0; i < len(src); i++ {
		c := src[i]
		next := byte(0)
		if i+1 < len(src) {
			next = src[i+1]
		}
		if inLine {
			if c == '\n' {
				inLine = false
				b.WriteByte('\n')
			} else {
				b.WriteByte(' ')
			}
			continue
		}
		if inBlock {
			if c == '*' && next == '/' {
				b.WriteString("  ")
				i++
				inBlock = false
			} else if c == '\n' {
				b.WriteByte('\n')
			} else {
				b.WriteByte(' ')
			}
			continue
		}
		if inSingle {
			b.WriteByte(c)
			if c == '\\' && i+1 < len(src) {
				i++
				b.WriteByte(src[i])
			} else if c == '\'' {
				inSingle = false
			}
			continue
		}
		if inDouble {
			b.WriteByte(c)
			if c == '\\' && i+1 < len(src) {
				i++
				b.WriteByte(src[i])
			} else if c == '"' {
				inDouble = false
			}
			continue
		}
		if c == '/' && next == '/' {
			inLine = true
			b.WriteString("  ")
			i++
			continue
		}
		if c == '/' && next == '*' {
			inBlock = true
			b.WriteString("  ")
			i++
			continue
		}
		if c == '\'' {
			inSingle = true
		} else if c == '"' {
			inDouble = true
		}
		b.WriteByte(c)
	}
	return b.String()
}

func checkVibeLabYAML(repoDir string, strict bool) (PreflightCheck, string) {
	yamlPath := filepath.Join(repoDir, "vibelab.yaml")
	if !fileExists(yamlPath) {
		alt := filepath.Join(repoDir, "vibelab.yml")
		if fileExists(alt) {
			yamlPath = alt
		} else {
			status := "warn"
			blocking := false
			if strict {
				status = "fail"
				blocking = true
			}
			return PreflightCheck{
				ID:          "vibelab_yaml_contract",
				Title:       "vibelab.yaml contract",
				Status:      status,
				Blocking:    blocking,
				Summary:     "vibelab.yaml not found at repository root.",
				Remediation: "Initialize vibelab.yaml at the repository root (e.g. `pico-release-cli-cn init`) with app_name, slogan (<=80 chars), exact 1 preset category/tag, and icon/poster/detail screenshot paths.",
			}, ""
		}
	}

	raw, err := os.ReadFile(yamlPath)
	if err != nil {
		return PreflightCheck{
			ID:       "vibelab_yaml_contract",
			Title:    "vibelab.yaml contract",
			Status:   "fail",
			Blocking: true,
			Summary:  fmt.Sprintf("Cannot read %s: %v", filepath.Base(yamlPath), err),
		}, ""
	}

	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return PreflightCheck{
			ID:          "vibelab_yaml_contract",
			Title:       "vibelab.yaml contract",
			Status:      "fail",
			Blocking:    true,
			Summary:     fmt.Sprintf("Invalid YAML syntax in %s: %v", filepath.Base(yamlPath), err),
			Remediation: "Fix YAML formatting in vibelab.yaml before submitting.",
		}, ""
	}
	if len(doc) == 0 {
		return PreflightCheck{
			ID:          "vibelab_yaml_contract",
			Title:       "vibelab.yaml contract",
			Status:      "fail",
			Blocking:    true,
			Summary:     fmt.Sprintf("%s is empty.", filepath.Base(yamlPath)),
			Remediation: "Populate app_name/title, slogan, category/tag, and icon/poster/detail screenshot paths in vibelab.yaml.",
		}, ""
	}

	var failures []string

	// 1. app_name / title non-empty.
	appName := firstYAMLString(doc,
		[]string{"app_name"},
		[]string{"title"},
		[]string{"name"},
		[]string{"app", "app_name"},
		[]string{"app", "name"},
		[]string{"app", "title"},
		[]string{"metadata", "app_name"},
		[]string{"metadata", "name"},
		[]string{"metadata", "title"},
	)
	if appName == "" {
		failures = append(failures, "app_name / title is empty or missing")
	}

	// 2. slogan non-empty and <= 80 runes.
	slogan := firstYAMLString(doc,
		[]string{"slogan"},
		[]string{"app", "slogan"},
		[]string{"metadata", "slogan"},
	)
	if slogan == "" {
		failures = append(failures, "slogan is empty or missing")
	} else if n := utf8.RuneCountInString(slogan); n > MaxSloganRunes {
		failures = append(failures, fmt.Sprintf("slogan length is %d chars (must be <= %d)", n, MaxSloganRunes))
	}

	// 3. Exact 1 preset category/tag.
	tags := extractYAMLTags(doc)
	if len(tags) != 1 {
		failures = append(failures, fmt.Sprintf("expected exact 1 preset category/tag, found %d (%s)", len(tags), strings.Join(tags, ", ")))
	}

	// 4. Icon / poster / detail screenshot paths exist on disk.
	iconPaths := extractYAMLAssetPaths(doc, []string{"icon", "icons"}, []string{"assets", "media", "app", "metadata"})
	posterPaths := extractYAMLAssetPaths(doc, []string{"poster", "posters", "wide_poster", "square_poster", "cover", "banner"}, []string{"assets", "media", "app", "metadata"})
	screenshotPaths := extractYAMLAssetPaths(doc, []string{"screenshots", "detail_screenshots", "details", "detail_images", "preview_images"}, []string{"assets", "media", "app", "metadata"})

	if len(iconPaths) == 0 {
		failures = append(failures, "icon path is missing in vibelab.yaml")
	}
	if len(posterPaths) == 0 {
		failures = append(failures, "poster path is missing in vibelab.yaml")
	}
	if len(screenshotPaths) == 0 {
		failures = append(failures, "detail screenshot path(s) missing in vibelab.yaml")
	}

	checkAssetGroup := func(kind string, paths []string) {
		for _, p := range paths {
			resolved := p
			if !filepath.IsAbs(resolved) {
				resolved = filepath.Join(repoDir, p)
			}
			st, serr := os.Stat(resolved)
			if serr != nil || st.IsDir() {
				failures = append(failures, fmt.Sprintf("missing %s file on disk: %s", kind, p))
			}
		}
	}
	checkAssetGroup("icon", iconPaths)
	checkAssetGroup("poster", posterPaths)
	checkAssetGroup("detail screenshot", screenshotPaths)

	if len(failures) > 0 {
		return PreflightCheck{
			ID:          "vibelab_yaml_contract",
			Title:       "vibelab.yaml contract",
			Status:      "fail",
			Blocking:    true,
			Summary:     fmt.Sprintf("%s has %d contract violation(s).", filepath.Base(yamlPath), len(failures)),
			Details:     failures,
			Remediation: "Fix vibelab.yaml fields (non-empty app_name/title, slogan <=80 chars, exact 1 preset category/tag, and existing icon/poster/detail screenshot paths).",
		}, appName
	}

	return PreflightCheck{
		ID:      "vibelab_yaml_contract",
		Title:   "vibelab.yaml contract",
		Status:  "pass",
		Summary: fmt.Sprintf("%s valid: app_name=%q, slogan=%d/%d chars, tag=%q, assets verified (%d icon, %d poster, %d screenshot).", filepath.Base(yamlPath), appName, utf8.RuneCountInString(slogan), MaxSloganRunes, tags[0], len(iconPaths), len(posterPaths), len(screenshotPaths)),
	}, appName
}

func lookupYAMLPath(doc map[string]any, keys []string) (any, bool) {
	var cur any = doc
	for _, k := range keys {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		v, exists := m[k]
		if !exists {
			return nil, false
		}
		cur = v
	}
	return cur, true
}

func firstYAMLString(doc map[string]any, paths ...[]string) string {
	for _, p := range paths {
		v, ok := lookupYAMLPath(doc, p)
		if !ok || v == nil {
			continue
		}
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func extractYAMLTags(doc map[string]any) []string {
	candidates := [][]string{
		{"category"}, {"categories"}, {"tag"}, {"tags"},
		{"app", "category"}, {"app", "categories"}, {"app", "tag"}, {"app", "tags"},
		{"metadata", "category"}, {"metadata", "categories"}, {"metadata", "tag"}, {"metadata", "tags"},
	}
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			return
		}
		seen[s] = true
		out = append(out, s)
	}
	for _, path := range candidates {
		v, ok := lookupYAMLPath(doc, path)
		if !ok || v == nil {
			continue
		}
		switch x := v.(type) {
		case string:
			for _, part := range strings.Split(x, ",") {
				add(part)
			}
		case []any:
			for _, item := range x {
				if s, ok := item.(string); ok {
					add(s)
				}
			}
		}
	}
	return out
}

func extractYAMLAssetPaths(doc map[string]any, fieldNames, parentContainers []string) []string {
	var paths []string
	seen := map[string]bool{}
	var collect func(v any)
	collect = func(v any) {
		switch x := v.(type) {
		case string:
			s := strings.TrimSpace(x)
			if s != "" && !seen[s] {
				seen[s] = true
				paths = append(paths, s)
			}
		case []any:
			for _, elem := range x {
				collect(elem)
			}
		case map[string]any:
			keys := make([]string, 0, len(x))
			for k := range x {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				collect(x[k])
			}
		}
	}

	for _, f := range fieldNames {
		if v, ok := lookupYAMLPath(doc, []string{f}); ok && v != nil {
			collect(v)
		}
		for _, parent := range parentContainers {
			if v, ok := lookupYAMLPath(doc, []string{parent, f}); ok && v != nil {
				collect(v)
			}
		}
	}
	return paths
}

var (
	abiFilter32BitRe = regexp.MustCompile(`\b(armeabi-v7a|armeabi|x86|mips|mips64)\b`)
	abiFilterLineRe  = regexp.MustCompile(`(?i)\babiFilters\b`)
	abiArm64Re       = regexp.MustCompile(`\barm64-v8a\b`)
	expAPIUsageRe    = regexp.MustCompile(`\b(ExperimentalSpatialApi|SpatialPanel|Subspace|Orbiter|SpatialElevation|SpatialDialog|SpatialPopup|Volume|SceneCore|com\.picoxr\.spatial|com\.bytedance\.pico\.spatial)\b`)
)

func checkManifestAndABI(repoDir string, gradleFiles []string) PreflightCheck {
	var blockingIssues []string
	var warnings []string

	// 1. Check abiFilters across Gradle scripts.
	foundABIFilters := false
	hasArm64 := false
	for _, gf := range gradleFiles {
		raw, err := os.ReadFile(gf)
		if err != nil {
			continue
		}
		rel, _ := filepath.Rel(repoDir, gf)
		cleaned := stripGradleComments(string(raw))
		for idx, line := range strings.Split(cleaned, "\n") {
			if !abiFilterLineRe.MatchString(line) && !abiFilter32BitRe.MatchString(line) {
				continue
			}
			if abiFilterLineRe.MatchString(line) {
				foundABIFilters = true
			}
			if abiArm64Re.MatchString(line) {
				hasArm64 = true
			}
			if m := abiFilter32BitRe.FindAllString(line, -1); len(m) > 0 {
				blockingIssues = append(blockingIssues, fmt.Sprintf("%s:%d includes 32-bit ABI filter(s): %s (Space Pro is pure 64-bit arm64-v8a only)", filepath.ToSlash(rel), idx+1, strings.Join(uniqueStrings(m), ", ")))
			}
		}
	}
	if !foundABIFilters {
		warnings = append(warnings, "No explicit abiFilters found in Gradle scripts; set abiFilters += listOf(\"arm64-v8a\") to prevent 32-bit .so packaging.")
	} else if !hasArm64 && len(blockingIssues) == 0 {
		warnings = append(warnings, "abiFilters found without explicit arm64-v8a entry.")
	}

	// 2. Check AndroidManifest.xml for pico.spatial.use_experimental_api.
	manifests := findManifests(repoDir)
	hasExpOptIn := false
	for _, mp := range manifests {
		raw, err := os.ReadFile(mp)
		if err != nil {
			continue
		}
		if strings.Contains(string(raw), "pico.spatial.use_experimental_api") {
			hasExpOptIn = true
			break
		}
	}

	usesExpAPI := sourceMatchesPattern(repoDir, expAPIUsageRe)
	if len(manifests) == 0 {
		warnings = append(warnings, "AndroidManifest.xml not found under app/src/main or src/main.")
	} else if usesExpAPI && !hasExpOptIn {
		warnings = append(warnings, "Source uses PICO Spatial / experimental spatial APIs without `<meta-data android:name=\"pico.spatial.use_experimental_api\" android:value=\"1\" />` in AndroidManifest.xml.")
	}

	if len(blockingIssues) > 0 {
		details := append(append([]string{}, blockingIssues...), warnings...)
		return PreflightCheck{
			ID:          "manifest_and_abi",
			Title:       "Manifest experimental API & 64-bit ABI",
			Status:      "fail",
			Blocking:    true,
			Summary:     fmt.Sprintf("Blocked by %d 32-bit ABI violation(s) (must be arm64-v8a only).", len(blockingIssues)),
			Details:     details,
			Remediation: "Restrict ndk.abiFilters strictly to `arm64-v8a` (remove armeabi-v7a/x86) and declare `pico.spatial.use_experimental_api` in AndroidManifest.xml when using experimental spatial APIs.",
		}
	}

	if len(warnings) > 0 {
		return PreflightCheck{
			ID:          "manifest_and_abi",
			Title:       "Manifest experimental API & 64-bit ABI",
			Status:      "warn",
			Summary:     fmt.Sprintf("64-bit ABI check passed with %d warning(s).", len(warnings)),
			Details:     warnings,
			Remediation: "Pin abiFilters to `arm64-v8a` and add `pico.spatial.use_experimental_api` meta-data if targeting experimental PICO Spatial SDK APIs.",
		}
	}

	return PreflightCheck{
		ID:      "manifest_and_abi",
		Title:   "Manifest experimental API & 64-bit ABI",
		Status:  "pass",
		Summary: "64-bit arm64-v8a ABI filter verified and AndroidManifest experimental spatial API opt-in is clean.",
	}
}

func findManifests(repoDir string) []string {
	candidates := []string{
		filepath.Join(repoDir, "app", "src", "main", "AndroidManifest.xml"),
		filepath.Join(repoDir, "src", "main", "AndroidManifest.xml"),
	}
	var out []string
	for _, c := range candidates {
		if fileExists(c) {
			out = append(out, c)
		}
	}
	return out
}

func sourceMatchesPattern(repoDir string, re *regexp.Regexp) bool {
	srcRoots := []string{
		filepath.Join(repoDir, "app", "src", "main"),
		filepath.Join(repoDir, "src", "main"),
	}
	matched := false
	for _, root := range srcRoots {
		if !dirExists(root) {
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || matched {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext != ".kt" && ext != ".java" && ext != ".xml" {
				return nil
			}
			raw, rerr := os.ReadFile(path)
			if rerr == nil && re.Match(raw) {
				matched = true
				return fs.SkipAll
			}
			return nil
		})
	}
	return matched
}

func resolveAPKPath(repoDir, explicitAPK string) (string, bool) {
	if explicitAPK != "" {
		abs, err := filepath.Abs(explicitAPK)
		if err == nil {
			return abs, false
		}
		return explicitAPK, false
	}

	apkDir := filepath.Join(repoDir, "app", "build", "outputs", "apk")
	if !dirExists(apkDir) {
		return "", false
	}

	var bestPath string
	var bestTime time.Time
	_ = filepath.WalkDir(apkDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".apk") {
			return nil
		}
		info, ierr := d.Info()
		if ierr != nil {
			return nil
		}
		if bestPath == "" || info.ModTime().After(bestTime) {
			bestPath = path
			bestTime = info.ModTime()
		}
		return nil
	})
	if bestPath == "" {
		return "", false
	}
	return bestPath, true
}

var (
	aapt2AppLabelRe      = regexp.MustCompile(`(?m)^application-label:'([^']*)'`)
	aapt2AppLineLabelRe  = regexp.MustCompile(`(?m)^application:\s+.*?label='([^']*)'`)
	aapt2LocaleAppLblRe  = regexp.MustCompile(`(?m)^application-label-[A-Za-z0-9_-]+:'([^']*)'`)
)

// ParseAAPT2AppLabel extracts the human application label from `aapt2 dump badging` output,
// supporting both classic `application-label:'...'` and Build-Tools 37 `application: label='...'` lines.
func ParseAAPT2AppLabel(out string) string {
	if m := aapt2AppLabelRe.FindStringSubmatch(out); m != nil && strings.TrimSpace(m[1]) != "" {
		return strings.TrimSpace(m[1])
	}
	if m := aapt2AppLineLabelRe.FindStringSubmatch(out); m != nil && strings.TrimSpace(m[1]) != "" {
		return strings.TrimSpace(m[1])
	}
	if m := aapt2LocaleAppLblRe.FindStringSubmatch(out); m != nil && strings.TrimSpace(m[1]) != "" {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func checkAPKFreshnessAndParity(ctx context.Context, runner cli.CommandRunner, repoDir, apkPath, yamlAppName string) (PreflightCheck, int64, string) {
	if apkPath == "" {
		return PreflightCheck{
			ID:      "apk_freshness_and_parity",
			Title:   "APK mtime freshness, <100 MiB & app_name parity",
			Status:  "info",
			Summary: "No APK provided or found under app/build/outputs/apk/; skipped APK freshness, size, and aapt2 parity checks.",
			Remediation: "Build the release APK (`./gradlew assembleRelease`) or pass `--apk <path>` to verify freshness, <100 MiB size, and app_name parity.",
		}, 0, ""
	}

	st, err := os.Stat(apkPath)
	if err != nil {
		return PreflightCheck{
			ID:       "apk_freshness_and_parity",
			Title:    "APK mtime freshness, <100 MiB & app_name parity",
			Status:   "fail",
			Blocking: true,
			Summary:  fmt.Sprintf("Cannot stat APK %s: %v", apkPath, err),
		}, 0, ""
	}

	apkSize := st.Size()
	apkMtime := st.ModTime()
	var failures []string
	var warnings []string

	// 1. Stale APK mtime check against app/src/main & gradle/ inputs (strictly excluding src/test).
	newestPath, newestMtime := newestBuildInputMtime(repoDir)
	if newestPath != "" && newestMtime.After(apkMtime) {
		relInput, _ := filepath.Rel(repoDir, newestPath)
		failures = append(failures, fmt.Sprintf(
			"stale APK: build input %s (%s) is newer than APK (%s)",
			filepath.ToSlash(relInput),
			newestMtime.UTC().Format(time.RFC3339),
			apkMtime.UTC().Format(time.RFC3339),
		))
	}

	// 2. APK size strictly < 100 MiB.
	if apkSize >= MaxAPKSizeBytes {
		failures = append(failures, fmt.Sprintf(
			"APK size %.2f MiB (%d bytes) exceeds or reaches Vibe Lab 100 MiB limit",
			float64(apkSize)/(1024*1024), apkSize,
		))
	}

	// 3. Optional aapt2 dump badging for app_name parity.
	var apkLabel string
	if _, lookErr := runner.LookPath("aapt2"); lookErr == nil {
		res, runErr := runner.Run(ctx, "aapt2", "dump", "badging", apkPath)
		if runErr == nil && res.ExitCode == 0 {
			apkLabel = ParseAAPT2AppLabel(res.Stdout)
			if apkLabel == "" {
				warnings = append(warnings, "aapt2 dump badging succeeded but no application-label was parsed.")
			} else if yamlAppName != "" && apkLabel != yamlAppName {
				failures = append(failures, fmt.Sprintf(
					"app_name mismatch: vibelab.yaml has %q but APK aapt2 badging reports %q",
					yamlAppName, apkLabel,
				))
			}
		} else {
			warnings = append(warnings, "aapt2 dump badging failed; skipped APK app_name parity verification.")
		}
	} else {
		warnings = append(warnings, "aapt2 not found in PATH; skipped APK app_name parity check.")
	}

	if len(failures) > 0 {
		details := append(append([]string{}, failures...), warnings...)
		return PreflightCheck{
			ID:          "apk_freshness_and_parity",
			Title:       "APK mtime freshness, <100 MiB & app_name parity",
			Status:      "fail",
			Blocking:    true,
			Summary:     fmt.Sprintf("APK gate failed with %d blocking issue(s).", len(failures)),
			Details:     details,
			Remediation: "Rebuild the APK (`./gradlew assembleRelease`), keep APK size <100 MiB (arm64-v8a only), and align AndroidManifest/strings.xml app_name with vibelab.yaml.",
		}, apkSize, apkLabel
	}

	sizeMiB := float64(apkSize) / (1024 * 1024)
	if len(warnings) > 0 {
		return PreflightCheck{
			ID:      "apk_freshness_and_parity",
			Title:   "APK mtime freshness, <100 MiB & app_name parity",
			Status:  "warn",
			Summary: fmt.Sprintf("APK fresh and %.2f MiB (<100 MiB), with %d advisory warning(s).", sizeMiB, len(warnings)),
			Details: warnings,
		}, apkSize, apkLabel
	}

	summary := fmt.Sprintf("APK fresh and %.2f MiB (<100 MiB).", sizeMiB)
	if apkLabel != "" {
		summary = fmt.Sprintf("APK fresh, %.2f MiB (<100 MiB), and aapt2 app_name=%q matches vibelab.yaml.", sizeMiB, apkLabel)
	}
	return PreflightCheck{
		ID:      "apk_freshness_and_parity",
		Title:   "APK mtime freshness, <100 MiB & app_name parity",
		Status:  "pass",
		Summary: summary,
	}, apkSize, apkLabel
}

func newestBuildInputMtime(repoDir string) (string, time.Time) {
	var newestPath string
	var newestTime time.Time

	considerFile := func(path string, info fs.FileInfo) {
		if info == nil || info.IsDir() {
			return
		}
		if newestPath == "" || info.ModTime().After(newestTime) {
			newestPath = path
			newestTime = info.ModTime()
		}
	}

	// Explicit root & app build scripts (excluding docs/tests).
	directFiles := []string{
		filepath.Join(repoDir, "settings.gradle"),
		filepath.Join(repoDir, "settings.gradle.kts"),
		filepath.Join(repoDir, "build.gradle"),
		filepath.Join(repoDir, "build.gradle.kts"),
		filepath.Join(repoDir, "gradle.properties"),
		filepath.Join(repoDir, "app", "build.gradle"),
		filepath.Join(repoDir, "app", "build.gradle.kts"),
		filepath.Join(repoDir, "app", "proguard-rules.pro"),
	}
	for _, f := range directFiles {
		if info, err := os.Stat(f); err == nil {
			considerFile(f, info)
		}
	}

	// Build-input directories: strictly app/src/main, src/main, and gradle/ (never src/test or src/androidTest).
	inputDirs := []string{
		filepath.Join(repoDir, "app", "src", "main"),
		filepath.Join(repoDir, "src", "main"),
		filepath.Join(repoDir, "gradle"),
	}
	for _, dir := range inputDirs {
		if !dirExists(dir) {
			continue
		}
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				name := d.Name()
				if name == "test" || name == "androidTest" || name == "build" || name == ".gradle" || name == ".git" {
					return filepath.SkipDir
				}
				return nil
			}
			info, ierr := d.Info()
			if ierr == nil {
				considerFile(path, info)
			}
			return nil
		})
	}
	return newestPath, newestTime
}

var (
	spatialWindowPatterns = []struct {
		name string
		re   *regexp.Regexp
	}{
		{"SpatialPanel", regexp.MustCompile(`\bSpatialPanel\b`)},
		{"Volume/Volumetric", regexp.MustCompile(`\b(?:Volume|Volumetric|Subspace)\b`)},
		{"Orbiter/SpatialDialog", regexp.MustCompile(`\b(?:Orbiter|SpatialDialog|SpatialPopup)\b`)},
		{"Multi-window Activity launch", regexp.MustCompile(`\b(?:FLAG_ACTIVITY_LAUNCH_ADJACENT|openWindow|DefaultWindowContainer|WindowContainer|resizeableActivity)\b`)},
		{"WebSpatial window", regexp.MustCompile(`\b(?:window\.open|xr-spatial|--xr-back)\b`)},
	}

	spatialFeaturePatterns = []struct {
		name string
		re   *regexp.Regexp
	}{
		{"eye/gaze tracking", regexp.MustCompile(`(?i)\b(?:XR_EXT_eye_gaze_interaction|eyeGaze|gazeTarget|gazeHover|eyeTracking)\b`)},
		{"hand tracking/pinch", regexp.MustCompile(`(?i)\b(?:XR_EXT_hand_tracking|handTracking|pinchGesture|onPinch|HandJoint)\b`)},
		{"MR passthrough / space mode", regexp.MustCompile(`(?i)\b(?:XR_FB_passthrough|passthrough|FullSpace|HomeSpace|WorldSpace|requestFullSpaceMode)\b`)},
		{"spatial anchors / depth / 3D", regexp.MustCompile(`(?i)\b(?:XR_EXT_spatial_anchor|XR_META_environment_depth|SpatialAnchor|SpatialElevation|SpatialAudio|ModelEntity|SceneCore|\.glb|\.gltf)\b`)},
	}

	manifestActivityRe = regexp.MustCompile(`<activity\b`)
)

func checkSpatialRubric(repoDir string) (PreflightCheck, int, []string) {
	windowSignals := map[string]bool{}
	featureSignals := map[string]bool{}
	activityCount := 0

	for _, mp := range findManifests(repoDir) {
		if raw, err := os.ReadFile(mp); err == nil {
			activityCount += len(manifestActivityRe.FindAll(raw, -1))
			if strings.Contains(string(raw), "resizeableActivity") {
				windowSignals["resizeableActivity"] = true
			}
		}
	}

	srcRoots := []string{
		filepath.Join(repoDir, "app", "src", "main"),
		filepath.Join(repoDir, "src", "main"),
	}
	for _, root := range srcRoots {
		if !dirExists(root) {
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			switch ext {
			case ".kt", ".java", ".xml", ".ts", ".tsx", ".js", ".jsx", ".cpp", ".h":
			default:
				return nil
			}
			raw, rerr := os.ReadFile(path)
			if rerr != nil {
				return nil
			}
			for _, wp := range spatialWindowPatterns {
				if wp.re.Match(raw) {
					windowSignals[wp.name] = true
				}
			}
			for _, fp := range spatialFeaturePatterns {
				if fp.re.Match(raw) {
					featureSignals[fp.name] = true
				}
			}
			return nil
		})
	}

	// Count effective spatial window indicators (distinct spatial window constructs or declared activities).
	winCount := len(windowSignals)
	if activityCount > winCount {
		winCount = activityCount
	}

	features := make([]string, 0, len(featureSignals))
	for f := range featureSignals {
		features = append(features, f)
	}
	sort.Strings(features)

	windows := make([]string, 0, len(windowSignals))
	for w := range windowSignals {
		windows = append(windows, w)
	}
	sort.Strings(windows)

	if winCount >= 2 && len(features) >= 2 {
		return PreflightCheck{
			ID:      "spatial_multiwindow_rubric",
			Title:   "Spatial multi-window / 5-star rubric advisory",
			Status:  "pass",
			Summary: fmt.Sprintf("Detected %d spatial window indicator(s) and %d spatial feature(s) (meets Vibe Lab 3*+ baseline of >=2 windows + >=2 features).", winCount, len(features)),
			Details: []string{
				"Window indicators: " + strings.Join(windows, ", "),
				"Spatial features: " + strings.Join(features, ", "),
			},
		}, winCount, features
	}

	return PreflightCheck{
		ID:      "spatial_multiwindow_rubric",
		Title:   "Spatial multi-window / 5-star rubric advisory",
		Status:  "warn",
		Summary: fmt.Sprintf("Advisory: detected %d spatial window indicator(s) and %d spatial feature(s) (Vibe Lab 3*+ / Space Program requires >=2 spatial windows + >=2 spatial features).", winCount, len(features)),
		Details: []string{
			fmt.Sprintf("Activities in manifest: %d; window indicators: [%s]", activityCount, strings.Join(windows, ", ")),
			fmt.Sprintf("Spatial features: [%s]", strings.Join(features, ", ")),
		},
		Remediation: "Add multi-window support (e.g. secondary SpatialPanel/Volume/Orbiter or adjacent Activity) and at least two spatial features (eye/gaze, hand pinch, MR passthrough, or 3D/anchors/spatial audio).",
	}, winCount, features
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func dirExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

func truncateSnippet(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func renderPreflightHuman(app *cli.App, r PreflightReport) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "PICO Vibe Lab Preflight", color)
		cli.PrintKV(w, "Repository", app.Redact(r.RepoDir))
		if r.APKPath != "" {
			cli.PrintKV(w, "APK", app.Redact(r.APKPath))
		}
		cli.PrintKV(w, "Verdict", fmt.Sprintf("%s  (blocking=%d warn=%d pass=%d)", cli.Badge(r.Verdict, color), r.BlockingCount, r.WarnCount, r.PassCount))
		rows := make([][]string, 0, len(r.Checks))
		for _, c := range r.Checks {
			rows = append(rows, []string{cli.Badge(c.Status, color), c.ID, c.Summary})
		}
		cli.PrintTable(w, []string{"STATUS", "CHECK", "SUMMARY"}, rows)
		for _, c := range r.Checks {
			if c.Status == "fail" || c.Status == "warn" {
				for _, d := range c.Details {
					fmt.Fprintf(w, "  - [%s] %s\n", c.ID, app.Redact(d))
				}
				if c.Remediation != "" {
					cli.PrintHint(w, fmt.Sprintf("[%s] %s", c.ID, c.Remediation), color)
				}
			}
		}
	}
}
