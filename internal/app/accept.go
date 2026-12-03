package app

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// AcceptStep is one pipeline step and its outcome.
type AcceptStep struct {
	Name   string `json:"name"`
	Status string `json:"status"` // planned | ok | warn | fail | skipped
	Detail string `json:"detail,omitempty"`
}

// ScreenshotReport describes the screencap artifact.
type ScreenshotReport struct {
	Path    string `json:"path"`
	Bytes   int    `json:"bytes,omitempty"`
	PNG     bool   `json:"png,omitempty"`
	Planned bool   `json:"planned,omitempty"`
	Command string `json:"command,omitempty"`
}

// CrashReport is one FATAL exception or ANR block attributed to the package.
type CrashReport struct {
	Kind    string   `json:"kind"` // fatal | anr
	Package string   `json:"package"`
	Title   string   `json:"title"`
	Lines   []string `json:"lines"`
}

// AcceptReport is the structured one-click acceptance report.
type AcceptReport struct {
	DryRun          bool              `json:"dry_run"`
	APK             APKInfo           `json:"apk"`
	Package         string            `json:"package"`
	VersionDiff     *VersionDiff      `json:"version_diff,omitempty"`
	Steps           []AcceptStep      `json:"steps"`
	PlannedCommands []string          `json:"planned_commands"`
	InstallOutput   string            `json:"install_output,omitempty"`
	Launch          *AMStartTiming    `json:"launch,omitempty"`
	WaitMS          int64             `json:"wait_ms"`
	Screenshot      *ScreenshotReport `json:"screenshot,omitempty"`
	LogcatBytes     int               `json:"logcat_bytes,omitempty"`
	Crashes         []CrashReport     `json:"crashes"`
	ANRs            []CrashReport     `json:"anrs"`
	Healthy         bool              `json:"healthy"`
	Warnings        []string          `json:"warnings,omitempty"`
}

var pngSignature = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}

var logcatLineRe = regexp.MustCompile(`^\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}\.\d{3}\s+\d+\s+\d+\s+[VDIWEF]\s+([^:]+):\s?(.*)$`)

// logcatMessage splits a threadtime logcat line into tag and message.
func logcatMessage(line string) (tag, message string) {
	if m := logcatLineRe.FindStringSubmatch(line); m != nil {
		return strings.TrimSpace(m[1]), m[2]
	}
	return "", line
}

// ParseCrashReports extracts package-attributed FATAL exceptions and ANR
// blocks from `logcat -d -v threadtime` output.
func ParseCrashReports(logcat, pkg string) (fatal []CrashReport, anr []CrashReport) {
	fatal = []CrashReport{}
	anr = []CrashReport{}
	lines := strings.Split(strings.ReplaceAll(logcat, "\r", ""), "\n")

	for i := 0; i < len(lines); i++ {
		_, msg := logcatMessage(lines[i])
		if strings.Contains(msg, "FATAL EXCEPTION") {
			block := collectFatalBlock(lines, i)
			if pkg == "" || strings.Contains(strings.Join(block, "\n"), pkg) {
				title := strings.TrimSpace(strings.TrimPrefix(msg, "FATAL EXCEPTION"))
				title = strings.TrimPrefix(title, ":")
				fatal = append(fatal, CrashReport{
					Kind:    "fatal",
					Package: pkg,
					Title:   firstLine(title),
					Lines:   capLines(block, 60),
				})
			}
			i += len(block) - 1
			continue
		}
		if strings.Contains(msg, "ANR in ") && (pkg == "" || strings.Contains(msg, pkg)) {
			block := collectANRBlock(lines, i)
			anr = append(anr, CrashReport{
				Kind:    "anr",
				Package: pkg,
				Title:   strings.TrimSpace(msg),
				Lines:   capLines(block, 40),
			})
			i += len(block) - 1
		}
	}
	return fatal, anr
}

// collectFatalBlock gathers the FATAL header plus contiguous stack-trace lines.
func collectFatalBlock(lines []string, start int) []string {
	block := []string{strings.TrimSpace(lines[start])}
	for j := start + 1; j < len(lines) && len(block) < 60; j++ {
		tag, msg := logcatMessage(lines[j])
		trimmed := strings.TrimSpace(msg)
		if isStackTraceContinuation(tag, msg, trimmed) {
			block = append(block, strings.TrimRight(lines[j], " \t"))
			continue
		}
		break
	}
	return block
}

func isStackTraceContinuation(tag, msg, trimmed string) bool {
	if tag == "AndroidRuntime" {
		if strings.HasPrefix(trimmed, "at ") || strings.HasPrefix(trimmed, "\tat") ||
			strings.HasPrefix(trimmed, "Caused by:") || strings.HasPrefix(trimmed, "Suppressed:") ||
			strings.HasPrefix(trimmed, "Process:") || strings.HasPrefix(trimmed, "PID:") ||
			strings.HasPrefix(trimmed, "java.") || strings.HasPrefix(trimmed, "android.") ||
			strings.HasPrefix(trimmed, "kotlin") || strings.HasPrefix(trimmed, "com.") ||
			strings.HasPrefix(trimmed, "org.") || strings.HasPrefix(trimmed, "dalvik.") ||
			strings.HasPrefix(trimmed, "libcore.") || trimmed == "" {
			return true
		}
	}
	// Stack frames sometimes lose the tag prefix in compact dumps.
	if strings.HasPrefix(trimmed, "at ") && strings.Contains(trimmed, "(") {
		return true
	}
	return false
}

// collectANRBlock gathers the ANR header and following ActivityManager detail lines.
func collectANRBlock(lines []string, start int) []string {
	block := []string{strings.TrimSpace(lines[start])}
	for j := start + 1; j < len(lines) && len(block) < 20; j++ {
		tag, msg := logcatMessage(lines[j])
		trimmed := strings.TrimSpace(msg)
		if tag == "ActivityManager" && trimmed != "" {
			block = append(block, strings.TrimRight(lines[j], " \t"))
			continue
		}
		if strings.HasPrefix(trimmed, "Reason:") || strings.HasPrefix(trimmed, "Load:") ||
			strings.HasPrefix(trimmed, "CPU usage") || strings.HasPrefix(trimmed, "Cmd line:") ||
			strings.HasPrefix(trimmed, "PID:") {
			block = append(block, strings.TrimRight(lines[j], " \t"))
			continue
		}
		break
	}
	return block
}

func capLines(in []string, max int) []string {
	if len(in) <= max {
		return in
	}
	return append(append([]string{}, in[:max]...), fmt.Sprintf("... (%d more lines)", len(in)-max))
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}

func newAcceptCmd(app *cli.App, hooks AppHooks) *cobra.Command {
	var (
		wait time.Duration
		shot string
	)
	cmd := &cobra.Command{
		Use:   "accept <apk>",
		Short: "One-click acceptance pipeline: install --replace, launch, wait, screenshot, and FATAL/ANR logcat report",
		Long: "Runs the full app acceptance flow against the selected headset:\n" +
			"  1. validate the APK and compare versions,\n" +
			"  2. `adb install -r` (replace),\n" +
			"  3. resolve and `am start -W` the launcher activity (records TotalTime),\n" +
			"  4. wait --wait (default 8s) for startup,\n" +
			"  5. `adb exec-out screencap -p` to --shot (default ./spacepro-accept-<pkg>-<unix>.png),\n" +
			"  6. scan `logcat -d` for the package's FATAL exceptions and ANRs.\n\n" +
			"Exits 1 with an APP_ACCEPTANCE_FAILED envelope when the launch fails or crashes/ANRs are found.",
		Example: "  spacepro app accept ./build/app.apk --wait 8s --shot ./accept.png --confirm --json\n" +
			"  spacepro app accept ./build/app.apk --dry-run --json",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			apkPath := args[0]
			ctx := cmd.Context()

			apkInfo, err := InspectAPK(ctx, app.Runner, apkPath)
			if err != nil {
				return err
			}
			if apkInfo.Package == "" {
				return cli.ValidationError("APK_PACKAGE_UNKNOWN",
					"Cannot attribute launch/crash data without the APK package id; install aapt2/apkanalyzer or use an APK with a readable manifest.")
			}

			client, devInfo, err := resolveAppClient(cmd, app)
			if err != nil {
				return err
			}

			shotPath := strings.TrimSpace(shot)
			if shotPath == "" {
				shotPath = fmt.Sprintf("spacepro-accept-%s-%d.png", apkInfo.Package, hooks.Now().Unix())
			}

			report := &AcceptReport{
				DryRun:   app.Options.DryRun,
				APK:      apkInfo,
				Package:  apkInfo.Package,
				WaitMS:   wait.Milliseconds(),
				Steps:    []AcceptStep{},
				Crashes:  []CrashReport{},
				ANRs:     []CrashReport{},
				Warnings: []string{},
			}

			// Version comparison (read-only).
			installed, _, qerr := queryPackageDetail(ctx, client, apkInfo.Package)
			if qerr != nil {
				return qerr
			}
			diff := CompareVersions(apkInfo, installed)
			report.VersionDiff = &diff

			// Resolve the launcher component before planning so the plan is concrete.
			component, err := queryLaunchActivity(ctx, client, apkInfo.Package)
			if err != nil {
				return err
			}
			if component == "" {
				// Fresh install may not have a resolvable activity yet in the fake/edge case;
				// the real run re-resolves after install. For planning use the APK badging activity.
				component = apkInfo.LaunchActivity
			}

			installArgs := []string{"install", "-r", apkPath}
			installLine := plannedArgvLine(client, installArgs...)
			launchFragment := "am start -W -n " + component
			launchLine := plannedShellLine(client, launchFragment)
			shotLine := plannedArgvLine(client, "exec-out", "screencap", "-p") + " > " + shellQuote(shotPath)
			logcatLine := plannedShellLine(client, "logcat -d -v threadtime")
			report.PlannedCommands = []string{installLine, launchLine, shotLine, logcatLine}
			report.Screenshot = &ScreenshotReport{Path: shotPath, Planned: true, Command: shotLine}

			report.Steps = append(report.Steps,
				AcceptStep{Name: "apk_inspect", Status: "ok", Detail: fmt.Sprintf("%s via %s", apkInfo.Package, apkInfo.Tool)},
				AcceptStep{Name: "install_replace", Status: "planned", Detail: installLine},
				AcceptStep{Name: "launch", Status: "planned", Detail: launchLine},
				AcceptStep{Name: "wait", Status: "planned", Detail: fmt.Sprintf("sleep %s", wait)},
				AcceptStep{Name: "screenshot", Status: "planned", Detail: shotLine},
				AcceptStep{Name: "logcat_scan", Status: "planned", Detail: logcatLine},
			)

			if app.Options.DryRun {
				report.Healthy = true
				return renderAccept(cmd, app, devInfo, report)
			}

			if err := app.RequireConfirm(
				fmt.Sprintf("run the app acceptance pipeline for %s (install --replace, launch, %s wait, screenshot, logcat scan)", apkPath, wait),
				"spacepro app accept <apk> --wait 8s --shot out.png --confirm",
			); err != nil {
				return err
			}

			// Step 1: install --replace.
			installRes, ierr := client.Run(ctx, installArgs...)
			installOK, installMsg := ParseInstallOutput(installRes.Stdout + "\n" + installRes.Stderr)
			report.InstallOutput = strings.TrimSpace(installMsg)
			if ierr != nil || !installOK {
				report.Steps[1] = AcceptStep{Name: "install_replace", Status: "fail", Detail: firstNonEmpty(installRes.Stderr, installRes.Stdout, installMsg)}
				report.Healthy = false
				failErr := cli.RuntimeError("APP_ACCEPT_INSTALL_FAILED", "Acceptance install failed: "+report.InstallOutput, ierr)
				return app.WriteFailedResult(cmd, devInfo, report, failErr, acceptHumanRenderer(app, report))
			}
			report.Steps[1] = AcceptStep{Name: "install_replace", Status: "ok", Detail: report.InstallOutput}

			// Step 2: re-resolve and launch with -W timing.
			component, err = queryLaunchActivity(ctx, client, apkInfo.Package)
			if err != nil {
				return err
			}
			if component == "" {
				component = apkInfo.LaunchActivity
			}
			if component == "" {
				report.Steps[2] = AcceptStep{Name: "launch", Status: "fail", Detail: "no launcher activity resolved after install"}
				report.Healthy = false
				failErr := cli.ValidationError("APP_ACCEPT_NO_ACTIVITY", "No launcher activity resolved for "+apkInfo.Package+" after install.")
				return app.WriteFailedResult(cmd, devInfo, report, failErr, acceptHumanRenderer(app, report))
			}
			launchRes, lerr := client.ShellResult(ctx, "am start -W -n "+component)
			timing := ParseAMStartOutput(launchRes.Stdout)
			report.Launch = &timing
			if lerr != nil || (timing.Status != "" && !strings.EqualFold(timing.Status, "ok")) {
				report.Steps[2] = AcceptStep{Name: "launch", Status: "fail", Detail: strings.TrimSpace(launchRes.Stdout)}
				report.Healthy = false
				failErr := cli.RuntimeError("APP_ACCEPT_LAUNCH_FAILED", "Acceptance launch failed: "+strings.TrimSpace(launchRes.Stdout), lerr)
				return app.WriteFailedResult(cmd, devInfo, report, failErr, acceptHumanRenderer(app, report))
			}
			report.Steps[2] = AcceptStep{Name: "launch", Status: "ok", Detail: fmt.Sprintf("%s cold=%s total=%dms", component, timing.LaunchState, timing.TotalTimeMS)}

			// Step 3: settle wait.
			hooks.Sleep(wait)
			report.Steps[3] = AcceptStep{Name: "wait", Status: "ok", Detail: wait.String()}

			// Step 4: screenshot via exec-out (binary PNG on stdout).
			shotRes, serr := client.Run(ctx, "exec-out", "screencap", "-p")
			if serr != nil {
				report.Steps[4] = AcceptStep{Name: "screenshot", Status: "warn", Detail: serr.Error()}
				report.Warnings = append(report.Warnings, "screencap failed: "+serr.Error())
				report.Screenshot = &ScreenshotReport{Path: shotPath, Command: shotLine}
			} else {
				pngBytes := []byte(shotRes.Stdout)
				isPNG := bytes.HasPrefix(pngBytes, pngSignature)
				if werr := hooks.WriteFile(shotPath, pngBytes); werr != nil {
					report.Steps[4] = AcceptStep{Name: "screenshot", Status: "warn", Detail: werr.Error()}
					report.Warnings = append(report.Warnings, "cannot write screenshot: "+werr.Error())
				} else {
					report.Screenshot = &ScreenshotReport{Path: shotPath, Bytes: len(pngBytes), PNG: isPNG, Command: shotLine}
					status := "ok"
					if !isPNG {
						status = "warn"
						report.Warnings = append(report.Warnings, "screencap output did not start with a PNG signature")
					}
					report.Steps[4] = AcceptStep{Name: "screenshot", Status: status, Detail: fmt.Sprintf("%d bytes png=%t", len(pngBytes), isPNG)}
				}
			}

			// Step 5: logcat dump and FATAL/ANR attribution.
			logOut, lcErr := client.Shell(ctx, "logcat -d -v threadtime")
			if lcErr != nil {
				report.Steps[5] = AcceptStep{Name: "logcat_scan", Status: "fail", Detail: lcErr.Error()}
				report.Healthy = false
				failErr := cli.RuntimeError("APP_ACCEPT_LOGCAT_FAILED", "Could not read logcat: "+lcErr.Error(), lcErr)
				return app.WriteFailedResult(cmd, devInfo, report, failErr, acceptHumanRenderer(app, report))
			}
			report.LogcatBytes = len(logOut)
			fatals, anrs := ParseCrashReports(logOut, apkInfo.Package)
			report.Crashes = fatals
			report.ANRs = anrs
			report.Steps[5] = AcceptStep{Name: "logcat_scan", Status: "ok", Detail: fmt.Sprintf("fatals=%d anrs=%d (logcat %d bytes)", len(fatals), len(anrs), len(logOut))}

			report.Healthy = len(fatals) == 0 && len(anrs) == 0
			if !report.Healthy {
				failErr := cli.RuntimeError("APP_ACCEPTANCE_FAILED",
					fmt.Sprintf("Acceptance of %s found %d FATAL exception(s) and %d ANR(s).", apkInfo.Package, len(fatals), len(anrs)), nil)
				return app.WriteFailedResult(cmd, devInfo, report, failErr, acceptHumanRenderer(app, report))
			}

			return renderAccept(cmd, app, devInfo, report)
		},
	}

	cmd.Flags().DurationVar(&wait, "wait", 8*time.Second, "Settle time after launch before screenshot and logcat scan (e.g. 8s, 500ms)")
	cmd.Flags().StringVar(&shot, "shot", "", "Screenshot output PNG path (default: ./spacepro-accept-<pkg>-<unix>.png)")
	cli.AnnotateMutating(cmd, true)
	return cmd
}

func renderAccept(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, report *AcceptReport) error {
	return app.WriteResult(cmd, devInfo, report, acceptHumanRenderer(app, report))
}

func acceptHumanRenderer(app *cli.App, report *AcceptReport) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		title := "App Acceptance Report"
		if report.DryRun {
			title += " (Dry Run Plan)"
		} else if report.Healthy {
			title += " (PASS)"
		} else {
			title += " (FAIL)"
		}
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "Package", report.Package)
		cli.PrintKV(w, "APK", report.APK.Path)
		if report.VersionDiff != nil {
			cli.PrintKV(w, "Version relation", report.VersionDiff.Relation)
			cli.PrintKV(w, "Local / Installed", fmt.Sprintf("%s(code %d) / %s(code %d)",
				dashIfEmpty(report.APK.VersionName), report.APK.VersionCode,
				dashIfEmpty(report.VersionDiff.InstalledVersionName), report.VersionDiff.InstalledVersionCode))
		}
		for _, step := range report.Steps {
			badge := "OK"
			switch step.Status {
			case "planned":
				badge = "WARN"
			case "fail":
				badge = "FAIL"
			case "warn":
				badge = "WARN"
			case "skipped":
				badge = "SKIP"
			}
			cli.PrintKV(w, step.Name, cli.Badge(badge, color)+" "+app.Redact(step.Detail))
		}
		if report.Launch != nil {
			cli.PrintKV(w, "Launch total time", fmt.Sprintf("%d ms (%s)", report.Launch.TotalTimeMS, report.Launch.LaunchState))
		}
		if report.Screenshot != nil {
			cli.PrintKV(w, "Screenshot", fmt.Sprintf("%s (%d bytes, png=%t)", report.Screenshot.Path, report.Screenshot.Bytes, report.Screenshot.PNG))
		}
		cli.PrintKV(w, "FATAL", fmt.Sprintf("%d", len(report.Crashes)))
		cli.PrintKV(w, "ANR", fmt.Sprintf("%d", len(report.ANRs)))
		for _, c := range report.Crashes {
			fmt.Fprintf(w, "\n%s FATAL: %s\n", cli.Badge("FAIL", color), c.Title)
			for _, l := range c.Lines {
				fmt.Fprintf(w, "  %s\n", l)
			}
		}
		for _, a := range report.ANRs {
			fmt.Fprintf(w, "\n%s ANR: %s\n", cli.Badge("FAIL", color), a.Title)
			for _, l := range a.Lines {
				fmt.Fprintf(w, "  %s\n", l)
			}
		}
		if report.DryRun {
			fmt.Fprintln(w, "Planned commands:")
			for _, c := range report.PlannedCommands {
				fmt.Fprintf(w, "  %s\n", app.Redact(c))
			}
		}
		for _, warn := range report.Warnings {
			cli.PrintWarning(w, warn, color)
		}
	}
}
