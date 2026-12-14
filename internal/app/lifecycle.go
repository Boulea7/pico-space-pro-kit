package app

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// InstallResult is the structured payload for `spacepro app install`.
type InstallResult struct {
	DryRun          bool           `json:"dry_run"`
	APK             APKInfo        `json:"apk"`
	Replace         bool           `json:"replace"`
	GrantAll        bool           `json:"grant_all"`
	Diff            *VersionDiff   `json:"version_diff,omitempty"`
	PlannedCommands []string       `json:"planned_commands"`
	Applied         bool           `json:"applied"`
	InstallOutput   string         `json:"install_output,omitempty"`
	After           *PackageDetail `json:"after,omitempty"`
}

func newInstallCmd(app *cli.App) *cobra.Command {
	var (
		replace  bool
		grantAll bool
	)
	cmd := &cobra.Command{
		Use:   "install <apk>",
		Short: "Validate an APK, compare its version with the installed one, and install it (--replace/--grant-all)",
		Long: "Inspects the APK with aapt2 or apkanalyzer when available (zip AndroidManifest fallback), " +
			"compares package/version against the headset, prints the diff and the exact adb command, then " +
			"installs after --confirm. Use --dry-run to preview without touching the device.\n\n" +
			"Scope: this command accepts a single regular APK with the version-diff/confirm gate. For split " +
			"APKs, .apks/.xapk bundles, directories of APKs, the 16 KB ELF pre-check, or downgrade installs " +
			"(`adb install -d`), use `spacepro offline sideload <apk-or-dir...> [--allow-downgrade] " +
			"[--grant-permissions]`; its --grant-permissions passes the same `adb install -g` as this command's --grant-all.",
		Example: "  spacepro app install ./build/app.apk --replace --grant-all --dry-run --json\n" +
			"  spacepro app install ./build/app.apk --replace --confirm",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			apkPath := args[0]
			ctx := cmd.Context()

			apkInfo, err := InspectAPK(ctx, app.Runner, apkPath)
			if err != nil {
				return err
			}

			client, devInfo, err := resolveAppClient(cmd, app)
			if err != nil {
				return err
			}

			res := InstallResult{
				DryRun:          app.Options.DryRun,
				APK:             apkInfo,
				Replace:         replace,
				GrantAll:        grantAll,
				PlannedCommands: []string{},
			}

			// Compare against the installed version when the package id is known.
			if apkInfo.Package != "" {
				installed, _, qerr := queryPackageDetail(ctx, client, apkInfo.Package)
				if qerr != nil {
					return qerr
				}
				diff := CompareVersions(apkInfo, installed)
				res.Diff = &diff
			} else {
				res.Diff = &VersionDiff{Relation: "unknown", Note: "Local APK package id could not be read; skipping pre-install version comparison."}
			}

			installArgs := []string{"install"}
			if replace {
				installArgs = append(installArgs, "-r")
			}
			if grantAll {
				installArgs = append(installArgs, "-g")
			}
			installArgs = append(installArgs, apkPath)
			res.PlannedCommands = append(res.PlannedCommands, plannedArgvLine(client, installArgs...))

			if app.Options.DryRun {
				return renderInstall(cmd, app, devInfo, res)
			}
			if err := confirmOrPlan(app, false,
				fmt.Sprintf("install APK %s%s", apkPath, installFlagsSuffix(replace, grantAll)),
				"spacepro app install <apk> --replace --confirm"); err != nil {
				return err
			}

			runRes, runErr := client.Run(ctx, installArgs...)
			ok, msg := ParseInstallOutput(runRes.Stdout + "\n" + runRes.Stderr)
			res.InstallOutput = strings.TrimSpace(msg)
			if runErr != nil || !ok {
				failErr := cli.RuntimeError("APP_INSTALL_FAILED",
					fmt.Sprintf("adb install failed for %s: %s", apkPath, firstNonEmpty(runRes.Stderr, runRes.Stdout, msg)), runErr)
				return app.WriteFailedResult(cmd, devInfo, res, failErr, func(w io.Writer, color bool) {
					renderInstallHuman(app, w, color, res)
				})
			}

			res.Applied = true
			if apkInfo.Package != "" {
				if after, _, qerr := queryPackageDetail(ctx, client, apkInfo.Package); qerr == nil {
					res.After = &after
				}
			}
			return renderInstall(cmd, app, devInfo, res)
		},
	}

	cmd.Flags().BoolVar(&replace, "replace", false, "Replace the existing application (adb install -r)")
	cmd.Flags().BoolVar(&grantAll, "grant-all", false, "Grant all runtime permissions at install time (adb install -g)")
	cli.AnnotateMutating(cmd, true)
	return cmd
}

func installFlagsSuffix(replace, grantAll bool) string {
	var flags []string
	if replace {
		flags = append(flags, "--replace")
	}
	if grantAll {
		flags = append(flags, "--grant-all")
	}
	if len(flags) == 0 {
		return ""
	}
	return " (" + strings.Join(flags, " ") + ")"
}

// ParseInstallOutput interprets `adb install` stdout/stderr.
func ParseInstallOutput(out string) (bool, string) {
	s := strings.TrimSpace(out)
	low := strings.ToLower(s)
	if strings.Contains(low, "failure [") || strings.Contains(low, "failure:") {
		for _, line := range strings.Split(s, "\n") {
			if strings.Contains(strings.ToLower(line), "failure") {
				return false, strings.TrimSpace(line)
			}
		}
		return false, s
	}
	if strings.Contains(s, "Success") {
		return true, "Success"
	}
	if strings.Contains(low, "error:") {
		for _, line := range strings.Split(s, "\n") {
			if strings.Contains(strings.ToLower(line), "error:") {
				return false, strings.TrimSpace(line)
			}
		}
	}
	if s == "" {
		return false, "adb install returned no output"
	}
	return false, s
}

func renderInstall(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res InstallResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		renderInstallHuman(app, w, color, res)
	})
}

func renderInstallHuman(app *cli.App, w io.Writer, color bool, res InstallResult) {
	title := "App Install"
	if res.DryRun {
		title += " (Dry Run)"
	} else if res.Applied {
		title += " (Applied)"
	}
	cli.PrintHeader(w, title, color)
	cli.PrintKV(w, "APK", res.APK.Path)
	cli.PrintKV(w, "Package", dashIfEmpty(res.APK.Package))
	cli.PrintKV(w, "Local version", fmt.Sprintf("%s (code %d, %s)", dashIfEmpty(res.APK.VersionName), res.APK.VersionCode, humanBytes(res.APK.SizeBytes)))
	if res.Diff != nil {
		cli.PrintKV(w, "Version relation", res.Diff.Relation)
		cli.PrintKV(w, "Installed version", fmt.Sprintf("%s (code %d)", dashIfEmpty(res.Diff.InstalledVersionName), res.Diff.InstalledVersionCode))
		if res.Diff.Note != "" {
			cli.PrintHint(w, res.Diff.Note, color)
		}
	}
	cli.PrintKV(w, "Flags", fmt.Sprintf("replace=%t grant-all=%t", res.Replace, res.GrantAll))
	if res.Applied {
		cli.Badge("OK", color)
		fmt.Fprintln(w, "Install result: Success")
		if res.After != nil {
			cli.PrintKV(w, "After version", fmt.Sprintf("%s (code %d)", res.After.VersionName, res.After.VersionCode))
		}
	} else {
		fmt.Fprintln(w, "Planned commands:")
		for _, c := range res.PlannedCommands {
			fmt.Fprintf(w, "  %s\n", app.Redact(c))
		}
	}
	if res.InstallOutput != "" && !res.Applied {
		cli.PrintWarning(w, res.InstallOutput, color)
	}
	for _, warn := range res.APK.Warnings {
		cli.PrintWarning(w, warn, color)
	}
}

// LaunchResult is the structured payload for `spacepro app launch`.
type LaunchResult struct {
	DryRun            bool     `json:"dry_run"`
	Package           string   `json:"package"`
	Activity          string   `json:"activity"`
	RequestedActivity string   `json:"requested_activity,omitempty"`
	PlannedCommands   []string `json:"planned_commands"`
	Applied           bool     `json:"applied"`
	Status            string   `json:"status,omitempty"`
	LaunchState       string   `json:"launch_state,omitempty"`
	TotalTimeMS       int64    `json:"total_time_ms,omitempty"`
	WaitTimeMS        int64    `json:"wait_time_ms,omitempty"`
	Output            string   `json:"output,omitempty"`
}

func newLaunchCmd(app *cli.App) *cobra.Command {
	var activity string
	cmd := &cobra.Command{
		Use:   "launch <pkg>",
		Short: "Launch a package's launcher activity (or --activity component) via am start -W",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pkg := strings.TrimSpace(args[0])
			if err := validatePackageName(pkg); err != nil {
				return err
			}
			ctx := cmd.Context()
			client, devInfo, err := resolveAppClient(cmd, app)
			if err != nil {
				return err
			}

			component := ""
			if strings.TrimSpace(activity) != "" {
				component, err = NormalizeComponent(pkg, activity)
				if err != nil {
					return err
				}
			} else {
				component, err = queryLaunchActivity(ctx, client, pkg)
				if err != nil {
					return err
				}
				if component == "" {
					return cli.ValidationError("LAUNCH_ACTIVITY_NOT_FOUND", "No launcher activity resolved for "+pkg+". Pass --activity <component>.")
				}
			}

			// Quote the component for the device-side /bin/sh: Android internal
			// class names may contain `$` (e.g. pkg/.Main$Inner), which mksh
			// would otherwise expand as a variable.
			shellFragment := "am start -W -n " + shellQuote(component)
			res := LaunchResult{
				DryRun:            app.Options.DryRun,
				Package:           pkg,
				Activity:          component,
				RequestedActivity: strings.TrimSpace(activity),
				PlannedCommands:   []string{plannedShellLine(client, shellFragment)},
			}

			if app.Options.DryRun {
				return renderLaunch(cmd, app, devInfo, res)
			}
			if err := confirmOrPlan(app, false, "launch app "+pkg+" ("+component+")",
				"spacepro app launch "+pkg+" --confirm"); err != nil {
				return err
			}

			runRes, err := client.ShellResult(ctx, shellFragment)
			res.Output = strings.TrimSpace(runRes.Stdout)
			if err != nil {
				return err
			}
			timing := ParseAMStartOutput(runRes.Stdout)
			res.Status = timing.Status
			res.LaunchState = timing.LaunchState
			res.TotalTimeMS = timing.TotalTimeMS
			res.WaitTimeMS = timing.WaitTimeMS
			if !amStartSucceeded(timing) {
				detail := firstNonEmpty(timing.Error, res.Output)
				failErr := cli.RuntimeError("APP_LAUNCH_FAILED", "am start failed: "+detail, nil)
				return app.WriteFailedResult(cmd, devInfo, res, failErr, func(w io.Writer, color bool) {
					renderLaunchHuman(app, w, color, res)
				})
			}
			res.Applied = true
			return renderLaunch(cmd, app, devInfo, res)
		},
	}

	cmd.Flags().StringVar(&activity, "activity", "", "Activity class or component (e.g. .MainActivity or pkg/.MainActivity); defaults to the resolved launcher activity")
	cli.AnnotateMutating(cmd, true)
	return cmd
}

// AMStartTiming is parsed from `am start -W` output. Its JSON tags keep the
// snake_case Envelope contract shared with LaunchResult (AcceptReport.Launch
// embeds this type).
type AMStartTiming struct {
	Status      string `json:"status,omitempty"`
	LaunchState string `json:"launch_state,omitempty"`
	Activity    string `json:"activity,omitempty"`
	TotalTimeMS int64  `json:"total_time_ms,omitempty"`
	WaitTimeMS  int64  `json:"wait_time_ms,omitempty"`
	Error       string `json:"error,omitempty"`
}

var (
	amStatusRe = regexpMust(`Status:\s*(\S+)`)
	amStateRe  = regexpMust(`LaunchState:\s*(\S+)`)
	amTotalRe  = regexpMust(`TotalTime:\s*(\d+)`)
	amWaitRe   = regexpMust(`WaitTime:\s*(\d+)`)
	amActRe    = regexpMust(`Activity:\s*(\S+)`)
)

// amStartSucceeded reports whether `am start -W` produced a successful Status
// line. Success is exactly Status=ok (case-insensitive): a missing Status is
// a failure too, because a failed am invocation (missing activity, permission
// denied) often prints only an `Error:`/Exception block while adb exits 0.
func amStartSucceeded(t AMStartTiming) bool {
	return strings.EqualFold(strings.TrimSpace(t.Status), "ok")
}

// ParseAMStartOutput parses `am start -W` stdout. When no Status line is
// present but the output carries an am/Java error marker, the first such line
// is captured in Error so callers can emit a structured launch failure.
func ParseAMStartOutput(out string) AMStartTiming {
	var t AMStartTiming
	if m := amStatusRe.FindStringSubmatch(out); m != nil {
		t.Status = m[1]
	}
	if m := amStateRe.FindStringSubmatch(out); m != nil {
		t.LaunchState = m[1]
	}
	if m := amTotalRe.FindStringSubmatch(out); m != nil {
		t.TotalTimeMS, _ = parseInt64(m[1])
	}
	if m := amWaitRe.FindStringSubmatch(out); m != nil {
		t.WaitTimeMS, _ = parseInt64(m[1])
	}
	if m := amActRe.FindStringSubmatch(out); m != nil {
		t.Activity = m[1]
	}
	if t.Status == "" {
		t.Error = firstAMStartErrorLine(out)
	}
	return t
}

// firstAMStartErrorLine returns the first line that looks like an `am start`
// failure: an `Error:` prefix, a Java Exception, or a "does not exist" message.
func firstAMStartErrorLine(out string) string {
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		low := strings.ToLower(line)
		if strings.HasPrefix(low, "error:") || strings.Contains(low, "exception") ||
			strings.Contains(low, "does not exist") {
			return line
		}
	}
	return ""
}

func renderLaunch(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res LaunchResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		renderLaunchHuman(app, w, color, res)
	})
}

func renderLaunchHuman(app *cli.App, w io.Writer, color bool, res LaunchResult) {
	title := "App Launch"
	if res.DryRun {
		title += " (Dry Run)"
	} else if res.Applied {
		title += " (Launched)"
	}
	cli.PrintHeader(w, title, color)
	cli.PrintKV(w, "Package", res.Package)
	cli.PrintKV(w, "Activity", res.Activity)
	if res.Applied {
		cli.PrintKV(w, "Status", dashIfEmpty(res.Status))
		cli.PrintKV(w, "Launch state", dashIfEmpty(res.LaunchState))
		cli.PrintKV(w, "Total time", fmt.Sprintf("%d ms", res.TotalTimeMS))
		cli.PrintKV(w, "Wait time", fmt.Sprintf("%d ms", res.WaitTimeMS))
	} else {
		fmt.Fprintln(w, "Planned commands:")
		for _, c := range res.PlannedCommands {
			fmt.Fprintf(w, "  %s\n", app.Redact(c))
		}
	}
}

// StopResult is the structured payload for `spacepro app stop`.
type StopResult struct {
	DryRun          bool     `json:"dry_run"`
	Package         string   `json:"package"`
	PlannedCommands []string `json:"planned_commands"`
	Applied         bool     `json:"applied"`
	BeforeStopped   *bool    `json:"before_stopped,omitempty"`
	AfterStopped    *bool    `json:"after_stopped,omitempty"`
	Output          string   `json:"output,omitempty"`
}

func newStopCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stop <pkg>",
		Short: "Force-stop a running package (am force-stop)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pkg := strings.TrimSpace(args[0])
			if err := validatePackageName(pkg); err != nil {
				return err
			}
			ctx := cmd.Context()
			client, devInfo, err := resolveAppClient(cmd, app)
			if err != nil {
				return err
			}

			before, installed, qerr := queryPackageDetail(ctx, client, pkg)
			if qerr != nil {
				return qerr
			}
			if !installed {
				return cli.ValidationError("PACKAGE_NOT_INSTALLED", pkg+" is not installed; nothing to stop.").
					WithNextCommands("spacepro app list --filter " + pkg)
			}
			beforeStopped := before.Stopped

			fragment := "am force-stop " + pkg
			res := StopResult{
				DryRun:          app.Options.DryRun,
				Package:         pkg,
				PlannedCommands: []string{plannedShellLine(client, fragment)},
				BeforeStopped:   &beforeStopped,
			}

			if app.Options.DryRun {
				return renderStop(cmd, app, devInfo, res)
			}
			if err := confirmOrPlan(app, false, "force-stop app "+pkg,
				"spacepro app stop "+pkg+" --confirm"); err != nil {
				return err
			}

			runRes, err := client.ShellResult(ctx, fragment)
			res.Output = strings.TrimSpace(runRes.Stdout)
			if err != nil {
				return err
			}
			res.Applied = true
			if after, _, qerr := queryPackageDetail(ctx, client, pkg); qerr == nil {
				afterStopped := after.Stopped
				res.AfterStopped = &afterStopped
			}
			return renderStop(cmd, app, devInfo, res)
		},
	}
	cli.AnnotateMutating(cmd, true)
	return cmd
}

func renderStop(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res StopResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		title := "App Force-Stop"
		if res.DryRun {
			title += " (Dry Run)"
		}
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "Package", res.Package)
		if res.BeforeStopped != nil {
			cli.PrintKV(w, "Stopped before", fmt.Sprintf("%t", *res.BeforeStopped))
		}
		if res.Applied {
			cli.PrintKV(w, "Result", "force-stop issued")
			if res.AfterStopped != nil {
				cli.PrintKV(w, "Stopped after", fmt.Sprintf("%t", *res.AfterStopped))
			}
		} else {
			fmt.Fprintln(w, "Planned commands:")
			for _, c := range res.PlannedCommands {
				fmt.Fprintf(w, "  %s\n", app.Redact(c))
			}
		}
	})
}

// UninstallResult is the structured payload for `spacepro app uninstall`.
type UninstallResult struct {
	DryRun          bool     `json:"dry_run"`
	Package         string   `json:"package"`
	KeepData        bool     `json:"keep_data"`
	PlannedCommands []string `json:"planned_commands"`
	Applied         bool     `json:"applied"`
	Output          string   `json:"output,omitempty"`
	InstalledAfter  bool     `json:"installed_after"`
}

func newUninstallCmd(app *cli.App) *cobra.Command {
	var keepData bool
	cmd := &cobra.Command{
		Use:   "uninstall <pkg>",
		Short: "Uninstall a package (pm uninstall); --keep-data keeps app data/cache (pm uninstall -k)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pkg := strings.TrimSpace(args[0])
			if err := validatePackageName(pkg); err != nil {
				return err
			}
			ctx := cmd.Context()
			client, devInfo, err := resolveAppClient(cmd, app)
			if err != nil {
				return err
			}

			paths, err := queryPMPaths(ctx, client, pkg)
			if err != nil {
				return err
			}
			if len(paths) == 0 {
				return cli.ValidationError("PACKAGE_NOT_INSTALLED", pkg+" is not installed; nothing to uninstall.").
					WithNextCommands("spacepro app list --filter " + pkg)
			}

			fragment := "pm uninstall"
			if keepData {
				fragment += " -k"
			}
			fragment += " " + pkg
			res := UninstallResult{
				DryRun:          app.Options.DryRun,
				Package:         pkg,
				KeepData:        keepData,
				PlannedCommands: []string{plannedShellLine(client, fragment)},
			}

			if app.Options.DryRun {
				return renderUninstall(cmd, app, devInfo, res)
			}
			if err := confirmOrPlan(app, false,
				fmt.Sprintf("uninstall app %s%s", pkg, map[bool]string{true: " (keeping data)", false: ""}[keepData]),
				"spacepro app uninstall "+pkg+" --confirm"); err != nil {
				return err
			}

			runRes, err := client.ShellResult(ctx, fragment)
			res.Output = strings.TrimSpace(runRes.Stdout)
			ok, msg := ParsePMResult(runRes.Stdout)
			if err != nil || !ok {
				failErr := cli.RuntimeError("APP_UNINSTALL_FAILED", "pm uninstall failed for "+pkg+": "+firstNonEmpty(runRes.Stderr, runRes.Stdout, msg), err)
				return app.WriteFailedResult(cmd, devInfo, res, failErr, func(w io.Writer, color bool) {
					renderUninstallHuman(app, w, color, res)
				})
			}
			res.Applied = true
			afterPaths, _ := queryPMPaths(ctx, client, pkg)
			res.InstalledAfter = len(afterPaths) > 0
			return renderUninstall(cmd, app, devInfo, res)
		},
	}

	cmd.Flags().BoolVar(&keepData, "keep-data", false, "Keep app data and cache directories (pm uninstall -k)")
	cli.AnnotateMutating(cmd, true)
	return cmd
}

func renderUninstall(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res UninstallResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		renderUninstallHuman(app, w, color, res)
	})
}

func renderUninstallHuman(app *cli.App, w io.Writer, color bool, res UninstallResult) {
	title := "App Uninstall"
	if res.DryRun {
		title += " (Dry Run)"
	}
	cli.PrintHeader(w, title, color)
	cli.PrintKV(w, "Package", res.Package)
	cli.PrintKV(w, "Keep data", fmt.Sprintf("%t", res.KeepData))
	if res.Applied {
		cli.PrintKV(w, "Result", "Uninstalled"+map[bool]string{true: " (data kept)", false: ""}[res.KeepData])
		cli.PrintKV(w, "Still installed after", fmt.Sprintf("%t", res.InstalledAfter))
	} else {
		fmt.Fprintln(w, "Planned commands:")
		for _, c := range res.PlannedCommands {
			fmt.Fprintf(w, "  %s\n", app.Redact(c))
		}
	}
}

// ClearResult is the structured payload for `spacepro app clear`.
type ClearResult struct {
	DryRun          bool     `json:"dry_run"`
	Package         string   `json:"package"`
	PlannedCommands []string `json:"planned_commands"`
	Applied         bool     `json:"applied"`
	Output          string   `json:"output,omitempty"`
}

func newClearCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clear <pkg>",
		Short: "Clear all app data and cache (pm clear)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pkg := strings.TrimSpace(args[0])
			if err := validatePackageName(pkg); err != nil {
				return err
			}
			ctx := cmd.Context()
			client, devInfo, err := resolveAppClient(cmd, app)
			if err != nil {
				return err
			}

			paths, err := queryPMPaths(ctx, client, pkg)
			if err != nil {
				return err
			}
			if len(paths) == 0 {
				return cli.ValidationError("PACKAGE_NOT_INSTALLED", pkg+" is not installed; nothing to clear.")
			}

			fragment := "pm clear " + pkg
			res := ClearResult{
				DryRun:          app.Options.DryRun,
				Package:         pkg,
				PlannedCommands: []string{plannedShellLine(client, fragment)},
			}

			if app.Options.DryRun {
				return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
					renderClearHuman(app, w, color, res)
				})
			}
			if err := confirmOrPlan(app, false, "clear all data for app "+pkg+" (pm clear)",
				"spacepro app clear "+pkg+" --confirm"); err != nil {
				return err
			}

			runRes, err := client.ShellResult(ctx, fragment)
			res.Output = strings.TrimSpace(runRes.Stdout)
			ok, msg := ParsePMResult(runRes.Stdout)
			if err != nil || !ok {
				failErr := cli.RuntimeError("APP_CLEAR_FAILED", "pm clear failed for "+pkg+": "+firstNonEmpty(runRes.Stderr, runRes.Stdout, msg), err)
				return app.WriteFailedResult(cmd, devInfo, res, failErr, func(w io.Writer, color bool) {
					renderClearHuman(app, w, color, res)
				})
			}
			res.Applied = true
			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				renderClearHuman(app, w, color, res)
			})
		},
	}
	cli.AnnotateMutating(cmd, true)
	return cmd
}

func renderClearHuman(app *cli.App, w io.Writer, color bool, res ClearResult) {
	title := "Clear App Data"
	if res.DryRun {
		title += " (Dry Run)"
	}
	cli.PrintHeader(w, title, color)
	cli.PrintKV(w, "Package", res.Package)
	if res.Applied {
		cli.PrintKV(w, "Result", "Data cleared ("+res.Output+")")
	} else {
		fmt.Fprintln(w, "Planned commands:")
		for _, c := range res.PlannedCommands {
			fmt.Fprintf(w, "  %s\n", app.Redact(c))
		}
	}
}

// GrantItem is one permission grant step.
type GrantItem struct {
	Permission    string `json:"permission"`
	GrantedBefore bool   `json:"granted_before"`
	Planned       bool   `json:"planned"`
	// Status is the per-item outcome: planned (dry-run or not attempted yet),
	// ok (pm grant succeeded), or failed (pm grant errored).
	Status       string `json:"status"`
	GrantedAfter bool   `json:"granted_after,omitempty"`
	Output       string `json:"output,omitempty"`
}

// GrantResult is the structured payload for `spacepro app grant`.
type GrantResult struct {
	DryRun          bool        `json:"dry_run"`
	Package         string      `json:"package"`
	Grants          []GrantItem `json:"grants"`
	PlannedCommands []string    `json:"planned_commands"`
	Applied         bool        `json:"applied"`
}

func newGrantCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "grant <pkg> <perm...>",
		Short: "Grant one or more Android permissions to a package (pm grant)",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			pkg := strings.TrimSpace(args[0])
			if err := validatePackageName(pkg); err != nil {
				return err
			}
			perms := make([]string, 0, len(args)-1)
			for _, p := range args[1:] {
				p = strings.TrimSpace(p)
				if err := validatePermissionName(p); err != nil {
					return err
				}
				perms = append(perms, p)
			}

			ctx := cmd.Context()
			client, devInfo, err := resolveAppClient(cmd, app)
			if err != nil {
				return err
			}

			before, installed, qerr := queryPackageDetail(ctx, client, pkg)
			if qerr != nil {
				return qerr
			}
			if !installed {
				return cli.ValidationError("PACKAGE_NOT_INSTALLED", pkg+" is not installed; cannot grant permissions.")
			}
			beforeMap := permissionGrantMap(before)

			res := GrantResult{
				DryRun:          app.Options.DryRun,
				Package:         pkg,
				Grants:          make([]GrantItem, 0, len(perms)),
				PlannedCommands: []string{},
			}
			for _, perm := range perms {
				fragment := "pm grant " + pkg + " " + perm
				res.PlannedCommands = append(res.PlannedCommands, plannedShellLine(client, fragment))
				res.Grants = append(res.Grants, GrantItem{
					Permission:    perm,
					GrantedBefore: beforeMap[perm],
					Planned:       true,
					Status:        "planned",
				})
			}

			if app.Options.DryRun {
				return renderGrant(cmd, app, devInfo, res)
			}
			nextGrantCmd := "spacepro app grant " + pkg + " " + strings.Join(perms, " ") + " --confirm"
			if err := confirmOrPlan(app, false,
				fmt.Sprintf("grant %d permission(s) to app %s", len(perms), pkg),
				nextGrantCmd); err != nil {
				return err
			}

			var firstFail error
			for i, perm := range perms {
				fragment := "pm grant " + pkg + " " + perm
				runRes, gerr := client.ShellResult(ctx, fragment)
				combined := strings.TrimSpace(runRes.Stdout + "\n" + runRes.Stderr)
				res.Grants[i].Output = strings.TrimSpace(runRes.Stdout)
				ok, msg := ParsePMResult(combined)
				if gerr != nil || !ok {
					failDetail := firstNonEmpty(runRes.Stderr, runRes.Stdout, msg)
					firstFail = cli.RuntimeError("APP_GRANT_FAILED",
						fmt.Sprintf("pm grant %s to %s failed: %s", perm, pkg, failDetail), gerr)
					res.Grants[i].Planned = false
					res.Grants[i].Status = "failed"
					res.Grants[i].Output = failDetail
					break
				}
				res.Grants[i].Planned = false
				res.Grants[i].Status = "ok"
				res.Grants[i].GrantedAfter = true
			}
			if firstFail != nil {
				return app.WriteFailedResult(cmd, devInfo, res, firstFail, func(w io.Writer, color bool) {
					renderGrantHuman(app, w, color, res)
				})
			}

			res.Applied = true
			if after, _, qerr := queryPackageDetail(ctx, client, pkg); qerr == nil {
				afterMap := permissionGrantMap(after)
				for i := range res.Grants {
					res.Grants[i].GrantedAfter = afterMap[res.Grants[i].Permission]
				}
			}
			return renderGrant(cmd, app, devInfo, res)
		},
	}
	cli.AnnotateMutating(cmd, true)
	return cmd
}

func renderGrant(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res GrantResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		renderGrantHuman(app, w, color, res)
	})
}

func renderGrantHuman(app *cli.App, w io.Writer, color bool, res GrantResult) {
	title := "Grant Permissions"
	if res.DryRun {
		title += " (Dry Run)"
	} else if res.Applied {
		title += " (Applied)"
	} else if hasFailedGrant(res.Grants) {
		title += " (Partial Failure)"
	}
	cli.PrintHeader(w, title, color)
	cli.PrintKV(w, "Package", res.Package)
	rows := make([][]string, 0, len(res.Grants))
	for _, g := range res.Grants {
		badge, state := grantRowBadgeAndState(g, color)
		rows = append(rows, []string{badge, g.Permission, fmt.Sprintf("before=%t", g.GrantedBefore), state})
	}
	cli.PrintTable(w, []string{"STATE", "PERMISSION", "BEFORE", "AFTER"}, rows)
	for _, g := range res.Grants {
		if g.Status == "failed" && strings.TrimSpace(g.Output) != "" {
			fmt.Fprintf(w, "%s %s: %s\n", cli.Badge("FAIL", color), g.Permission, app.Redact(g.Output))
		}
	}
	if !res.Applied {
		fmt.Fprintln(w, "Planned commands:")
		for _, c := range res.PlannedCommands {
			fmt.Fprintf(w, "  %s\n", app.Redact(c))
		}
	}
}

// grantRowBadgeAndState maps one GrantItem to its table badge and AFTER-state
// cell. Per-item status matters for batch partial failures: earlier grants
// succeeded while a later one failed and the loop broke. Successful items carry
// GrantedAfter from the in-loop result (and are refreshed from dumpsys on the
// full-success path).
func grantRowBadgeAndState(g GrantItem, color bool) (badge, state string) {
	switch g.Status {
	case "ok":
		badge = cli.Badge("OK", color)
		if g.GrantedAfter {
			state = "granted"
		} else {
			state = "not-granted"
		}
	case "failed":
		badge = cli.Badge("FAIL", color)
		state = "failed"
	default:
		badge = cli.Badge("WARN", color)
		state = "planned"
	}
	return badge, state
}

func hasFailedGrant(grants []GrantItem) bool {
	for _, g := range grants {
		if g.Status == "failed" {
			return true
		}
	}
	return false
}

// ParsePMResult interprets `pm uninstall` / `pm clear` / `pm grant` output.
// Success is the literal "Success" line; pm grant is silent on success.
func ParsePMResult(out string) (bool, string) {
	s := strings.TrimSpace(out)
	if s == "" {
		return true, "ok" // pm grant prints nothing on success
	}
	low := strings.ToLower(s)
	if strings.Contains(low, "failure") || strings.Contains(low, "exception") || strings.Contains(low, "error:") {
		for _, line := range strings.Split(s, "\n") {
			l := strings.ToLower(line)
			if strings.Contains(l, "failure") || strings.Contains(l, "exception") || strings.Contains(l, "error:") {
				return false, strings.TrimSpace(line)
			}
		}
		return false, s
	}
	if strings.Contains(s, "Success") {
		return true, "Success"
	}
	// pm grant success is empty; any other non-empty output is treated as informational success.
	return true, s
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for x := n / unit; x >= unit; x /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
