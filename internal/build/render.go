package build

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// buildHumanRenderer renders the compact human TTY view for both success and
// failed BuildResult payloads (the failure envelope additionally prints the
// CLI error summary on stderr via WriteFailedResult).
func buildHumanRenderer(app *cli.App, r *BuildResult) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		title := "App Build"
		if r.DryRun {
			title = "App Build Plan (Dry Run)"
		}
		cli.PrintHeader(w, title, color)

		badge := "OK"
		switch r.Status {
		case "failed":
			badge = "FAIL"
		case "planned":
			badge = "PLAN"
		}
		fmt.Fprintf(w, "%s  %s\n", cli.Badge(badge, color), r.Status)
		cli.PrintKV(w, "Project", r.Project)
		cli.PrintKV(w, "Target", r.Target)
		if r.Variant != "" {
			cli.PrintKV(w, "Variant", r.Variant)
		}
		cli.PrintKV(w, "Tasks", strings.Join(r.Tasks, ","))
		if r.JDK != "" {
			cli.PrintKV(w, "JDK", r.JDK)
		} else if r.Target == targetAndroid {
			cli.PrintKV(w, "JDK", "auto (prefer 17, then 21)")
		}
		if r.Offline {
			cli.PrintKV(w, "Offline", "true")
		}
		if r.LockPath != "" {
			cli.PrintKV(w, "Lock", r.LockPath)
		}
		if r.LogPath != "" {
			cli.PrintKV(w, "Log", r.LogPath)
		}

		if len(r.Env) > 0 {
			cli.PrintHeader(w, "Injected environment", color)
			keys := make([]string, 0, len(r.Env))
			for k := range r.Env {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				v := r.Env[k]
				if k == "PATH" && len(v) > 160 {
					v = v[:157] + "..."
				}
				cli.PrintKV(w, k, app.Redact(v))
			}
		}

		if len(r.Stages) > 0 {
			cli.PrintHeader(w, "Commands / stages", color)
			for _, st := range r.Stages {
				statusBadge := "OK"
				switch st.Status {
				case "failed":
					statusBadge = "FAIL"
				case "planned":
					statusBadge = "PLAN"
				case "start":
					statusBadge = "RUN"
				}
				fmt.Fprintf(w, "  %s %s\n", cli.Badge(statusBadge, color), st.Name)
				if len(st.Command) > 0 {
					fmt.Fprintf(w, "    $ %s\n", app.Redact(strings.Join(st.Command, " ")))
				}
				if st.Detail != "" {
					detail := st.Detail
					if len(detail) > 300 {
						detail = detail[:297] + "..."
					}
					for _, line := range strings.Split(detail, "\n") {
						fmt.Fprintf(w, "      %s\n", app.Redact(line))
					}
				}
			}
		}

		if r.Tests != nil && r.Tests.Total > 0 {
			cli.PrintHeader(w, "Tests (JUnit)", color)
			cli.PrintKV(w, "Total", fmt.Sprint(r.Tests.Total))
			cli.PrintKV(w, "Passed", fmt.Sprint(r.Tests.Passed))
			cli.PrintKV(w, "Failed", fmt.Sprint(r.Tests.Failed))
			cli.PrintKV(w, "Skipped", fmt.Sprint(r.Tests.Skipped))
			if r.Tests.Errors > 0 {
				cli.PrintKV(w, "Errors", fmt.Sprint(r.Tests.Errors))
			}
			if r.Tests.Failed+r.Tests.Errors > 0 {
				cli.PrintWarning(w, fmt.Sprintf("%d test(s) failed", r.Tests.Failed+r.Tests.Errors), color)
			}
		}

		if len(r.Artifacts) > 0 {
			cli.PrintHeader(w, "Artifacts", color)
			rows := make([][]string, 0, len(r.Artifacts))
			for _, a := range r.Artifacts {
				sha := a.SHA256
				if len(sha) > 16 {
					sha = sha[:16] + "..."
				}
				pkg := a.Package
				if pkg == "" {
					pkg = "-"
				}
				rows = append(rows, []string{a.Kind, a.Variant, pkg, fmt.Sprintf("%d", a.Bytes), sha, a.Path})
			}
			cli.PrintTable(w, []string{"KIND", "VARIANT", "PACKAGE", "BYTES", "SHA256", "PATH"}, rows)
		}

		if r.LogTail != "" {
			cli.PrintHeader(w, "Build log tail", color)
			fmt.Fprintln(w, app.Redact(r.LogTail))
		}

		if r.Status == "failed" && r.LogPath != "" {
			cli.PrintHint(w, "Full log: "+r.LogPath, color)
		}
		if r.DryRun {
			cli.PrintHint(w, "Re-run without --dry-run to acquire the project lock and execute the build.", color)
		}
	}
}
