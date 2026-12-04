package app

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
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
	Kind      string   `json:"kind"` // fatal | anr
	Package   string   `json:"package"`
	Title     string   `json:"title"`
	Timestamp string   `json:"timestamp,omitempty"` // threadtime prefix, e.g. "12-04 10:00:02.000"
	Lines     []string `json:"lines"`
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

// logcatTsPrefixRe captures the threadtime line prefix "MM-DD HH:MM:SS.mmm".
var logcatTsPrefixRe = regexp.MustCompile(`^(\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}\.\d{3})`)

// logcatMessage splits a threadtime logcat line into tag and message.
func logcatMessage(line string) (tag, message string) {
	if m := logcatLineRe.FindStringSubmatch(line); m != nil {
		return strings.TrimSpace(m[1]), m[2]
	}
	return "", line
}

// parseLogcatTimestamp parses a threadtime prefix ("MM-DD HH:MM:SS.mmm").
// Threadtime omits the year, so the year is inferred from ref (the pipeline
// window start); a December timestamp that lands more than a day after ref is
// treated as a stale line from the previous year (a January acceptance run
// over a ring buffer that still holds December logs).
func parseLogcatTimestamp(prefix string, ref time.Time) (time.Time, bool) {
	m := logcatTsPrefixRe.FindStringSubmatch(prefix)
	if m == nil {
		return time.Time{}, false
	}
	parts := strings.Fields(m[1]) // ["MM-DD", "HH:MM:SS.mmm"]
	if len(parts) != 2 {
		return time.Time{}, false
	}
	dateParts := strings.Split(parts[0], "-")
	clockParts := strings.Split(parts[1], ":")
	if len(dateParts) != 2 || len(clockParts) != 3 {
		return time.Time{}, false
	}
	month, err1 := strconv.Atoi(dateParts[0])
	day, err2 := strconv.Atoi(dateParts[1])
	hour, err3 := strconv.Atoi(clockParts[0])
	minute, err4 := strconv.Atoi(clockParts[1])
	secMS := strings.SplitN(clockParts[2], ".", 2)
	second, err5 := strconv.Atoi(secMS[0])
	milli := 0
	if len(secMS) == 2 {
		milli, _ = strconv.Atoi(secMS[1])
	}
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil || err5 != nil {
		return time.Time{}, false
	}
	ts := time.Date(ref.Year(), time.Month(month), day, hour, minute, second, milli*1e6, time.Local)
	if ts.After(ref.Add(24 * time.Hour)) {
		ts = ts.AddDate(-1, 0, 0)
	}
	return ts, true
}

// crashBlockWindow returns the raw timestamp prefix and whether the block
// starting on headerLine falls inside the acceptance window [since, +inf).
// A zero since disables the bound (pure parser callers). Unparseable
// timestamps keep the block rather than dropping a real crash on a format
// variation.
func crashBlockWindow(headerLine string, since time.Time) (rawTS string, inWindow bool) {
	m := logcatTsPrefixRe.FindStringSubmatch(headerLine)
	if m != nil {
		rawTS = m[1]
	}
	if since.IsZero() {
		return rawTS, true
	}
	ts, ok := parseLogcatTimestamp(headerLine, since)
	if !ok {
		return rawTS, true
	}
	return rawTS, !ts.Before(since)
}

// ParseCrashReports extracts package-attributed FATAL exceptions and ANR
// blocks from `logcat -d -v threadtime` output. When since is non-zero, blocks
// whose threadtime header predates the acceptance run (stale ring-buffer
// history from earlier debugging sessions) are discarded so the gate counts
// only events from this run's time window.
func ParseCrashReports(logcat, pkg string, since time.Time) (fatal []CrashReport, anr []CrashReport) {
	fatal = []CrashReport{}
	anr = []CrashReport{}
	lines := strings.Split(strings.ReplaceAll(logcat, "\r", ""), "\n")

	for i := 0; i < len(lines); i++ {
		tsRaw, inWindow := crashBlockWindow(lines[i], since)
		_, msg := logcatMessage(lines[i])
		if strings.Contains(msg, "FATAL EXCEPTION") {
			block := collectFatalBlock(lines, i)
			if inWindow && (pkg == "" || strings.Contains(strings.Join(block, "\n"), pkg)) {
				title := strings.TrimSpace(strings.TrimPrefix(msg, "FATAL EXCEPTION"))
				title = strings.TrimPrefix(title, ":")
				fatal = append(fatal, CrashReport{
					Kind:      "fatal",
					Package:   pkg,
					Title:     firstLine(title),
					Timestamp: tsRaw,
					Lines:     capLines(block, 60),
				})
			}
			i += len(block) - 1
			continue
		}
		if strings.Contains(msg, "ANR in ") && (pkg == "" || strings.Contains(msg, pkg)) {
			block := collectANRBlock(lines, i)
			if inWindow {
				anr = append(anr, CrashReport{
					Kind:      "anr",
					Package:   pkg,
					Title:     strings.TrimSpace(msg),
					Timestamp: tsRaw,
					Lines:     capLines(block, 40),
				})
			}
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
// The collection cap matches capLines(block, 40) and the documented per-block limit.
func collectANRBlock(lines []string, start int) []string {
	block := []string{strings.TrimSpace(lines[start])}
	for j := start + 1; j < len(lines) && len(block) < 40; j++ {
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

// resolveAcceptComponent resolves the launch component for the accept pipeline.
// The device's resolve-activity is authoritative (returns a full pkg/class
// component); when it is empty (fresh APK not installed yet, or no launcher
// activity), the APK badging launchable-activity class is composed with the
// APK package via ComposeComponent. It returns "" when neither source yields a
// legal component; the caller then plans a resolved-after-install step or
// fails with APP_ACCEPT_NO_ACTIVITY.
func resolveAcceptComponent(ctx context.Context, client *adb.Client, info APKInfo) (string, error) {
	component, err := queryLaunchActivity(ctx, client, info.Package)
	if err != nil {
		return "", err
	}
	if component != "" {
		return component, nil
	}
	return ComposeComponent(info.Package, info.LaunchActivity), nil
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
			"  6. scan `logcat -d -v threadtime` for the package's FATAL exceptions and ANRs;\n" +
			"     only blocks timestamped at/after the launch window start count, so stale crashes\n" +
			"     left in the persistent ring buffer from earlier sessions are not attributed to this run.\n\n" +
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

			// Resolve the launcher component before planning so the plan is
			// concrete. Device resolve-activity is authoritative; for a fresh
			// APK that is not installed yet, compose the APK badging activity
			// class (aapt2 reports a class name, not a pkg/class component).
			component, err := resolveAcceptComponent(ctx, client, apkInfo)
			if err != nil {
				return err
			}
			componentKnown := component != ""

			installArgs := []string{"install", "-r", apkPath}
			installLine := plannedArgvLine(client, installArgs...)
			var launchLine, launchStepDetail string
			if componentKnown {
				// Quote for the device shell (internal classes may contain `$`).
				launchFragment := "am start -W -n " + shellQuote(component)
				launchLine = plannedShellLine(client, launchFragment)
				launchStepDetail = launchLine
			} else {
				// No legal component known pre-install (e.g. zip manifest without
				// a launchable-activity). The confirmed pipeline re-resolves after
				// install and fails with APP_ACCEPT_NO_ACTIVITY if still unknown;
				// show that probe instead of a broken `am start -W -n ` line.
				resolveLine := plannedShellLine(client, "cmd package resolve-activity --brief "+apkInfo.Package)
				launchLine = resolveLine
				launchStepDetail = "resolved-after-install: am start -W -n <component from cmd package resolve-activity>; probe: " + resolveLine
			}
			shotLine := plannedArgvLine(client, "exec-out", "screencap", "-p") + " > " + shellQuote(shotPath)
			logcatLine := plannedShellLine(client, "logcat -d -v threadtime")
			report.PlannedCommands = []string{installLine, launchLine, shotLine, logcatLine}
			report.Screenshot = &ScreenshotReport{Path: shotPath, Planned: true, Command: shotLine}

			report.Steps = append(report.Steps,
				AcceptStep{Name: "apk_inspect", Status: "ok", Detail: fmt.Sprintf("%s via %s", apkInfo.Package, apkInfo.Tool)},
				AcceptStep{Name: "install_replace", Status: "planned", Detail: installLine},
				AcceptStep{Name: "launch", Status: "planned", Detail: launchStepDetail},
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
			component, err = resolveAcceptComponent(ctx, client, apkInfo)
			if err != nil {
				return err
			}
			if component == "" {
				report.Steps[2] = AcceptStep{Name: "launch", Status: "fail", Detail: "no launcher activity resolved after install and APK badging has no usable launchable-activity"}
				report.Healthy = false
				failErr := cli.ValidationError("APP_ACCEPT_NO_ACTIVITY", "No launcher activity resolved for "+apkInfo.Package+" after install.")
				return app.WriteFailedResult(cmd, devInfo, report, failErr, acceptHumanRenderer(app, report))
			}
			// Window start for the crash gate: only logcat blocks at/after this
			// instant belong to this acceptance run.
			crashSince := hooks.Now()
			launchFragment := "am start -W -n " + shellQuote(component)
			launchRes, lerr := client.ShellResult(ctx, launchFragment)
			timing := ParseAMStartOutput(launchRes.Stdout)
			report.Launch = &timing
			if lerr != nil || !amStartSucceeded(timing) {
				launchDetail := firstNonEmpty(timing.Error, strings.TrimSpace(launchRes.Stdout), strings.TrimSpace(launchRes.Stderr))
				report.Steps[2] = AcceptStep{Name: "launch", Status: "fail", Detail: launchDetail}
				report.Healthy = false
				failErr := cli.RuntimeError("APP_ACCEPT_LAUNCH_FAILED", "Acceptance launch failed: "+launchDetail, lerr)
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
			fatals, anrs := ParseCrashReports(logOut, apkInfo.Package, crashSince)
			report.Crashes = fatals
			report.ANRs = anrs
			report.Steps[5] = AcceptStep{Name: "logcat_scan", Status: "ok", Detail: fmt.Sprintf("fatals=%d anrs=%d (logcat %d bytes, window since %s)", len(fatals), len(anrs), len(logOut), crashSince.Format("01-02 15:04:05.000"))}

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
