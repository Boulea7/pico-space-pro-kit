package repo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/repoaudit"
)

// auditExitFindings is the deterministic exit code for a gate with hits.
// The zero-leak shell gate has always exited 1 on findings; CI treats any
// non-zero as failure, and 1 keeps the runtime/gate semantics.
const auditExitFindings = cli.ExitRuntime

func newAuditCmd(app *cli.App) *cobra.Command {
	var (
		staged    bool
		allowlist string
	)

	cmd := &cobra.Command{
		Use:   "audit [path]",
		Short: "Scan a repository (working tree or staged index) for leaked secrets and PII",
		Long: "Native Go replacement/extension of scripts/zero-leak-audit.sh. Reports " +
			"file:line with stable rule ids and redacted snippets only (raw matches are never " +
			"echoed). Exits 1 when any finding is present. Use --staged to scan only the git " +
			"index, or --allowlist <file> for glob patterns (one per line) to suppress known " +
			"intentional fixtures.",
		Example: `  spacepro repo audit . --json
  spacepro repo audit --staged
  spacepro repo audit ./src --allowlist scripts/repo-audit-allowlist.txt`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "."
			if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
				target = args[0]
			}
			info, err := os.Stat(target)
			if err != nil || !info.IsDir() {
				return cli.ValidationError(
					"AUDIT_PATH_INVALID",
					fmt.Sprintf("Audit path %q is not an accessible directory: %v", target, err),
				).WithRemediation("Pass an existing repository or directory path, e.g. `spacepro repo audit .`.")
			}

			patterns, err := repoaudit.LoadAllowlist(allowlist)
			if err != nil {
				return cli.ValidationError("ALLOWLIST_READ_FAILED", err.Error()).
					WithRemediation("The allowlist file must contain one glob pattern per line; '#' comments and blank lines are ignored.")
			}

			var report *repoaudit.Report
			if staged {
				report, err = scanStagedIndex(cmd.Context(), app.Runner, target, patterns)
			} else {
				report, err = repoaudit.ScanDir(target, repoaudit.Options{
					Root:      target,
					Scope:     "worktree",
					Allowlist: patterns,
				})
			}
			if err != nil {
				// Preserve typed CLI errors (e.g. GIT_NOT_FOUND -> exit 3,
				// NOT_A_GIT_REPOSITORY -> exit 2) instead of flattening them
				// into a generic runtime failure.
				var ce *cli.CLIError
				if errors.As(err, &ce) {
					return err
				}
				return cli.RuntimeError("REPO_AUDIT_SCAN_FAILED", err.Error(), err).
					WithRemediation("Check the path and permissions, or use --staged inside a git repository.")
			}

			render := func(w io.Writer, color bool) { renderAuditReport(w, color, report) }
			if report.Summary.Total > 0 {
				gateErr := cli.NewError(
					auditExitFindings,
					"REPO_AUDIT_FINDINGS",
					fmt.Sprintf("Zero-leak audit found %d finding(s) (%d high, %d medium) in %d scanned file(s).",
						report.Summary.Total, report.Summary.High, report.Summary.Medium, report.ScannedFiles),
				).WithRemediation("Mask the reported lines with `spacepro redact` or remove the secret, then re-run `spacepro repo audit`.")
				return app.WriteFailedResult(cmd, nil, report, gateErr, render)
			}
			return app.WriteResult(cmd, nil, report, render)
		},
	}

	cmd.Flags().BoolVar(&staged, "staged", false, "Scan only the git staged index (catches secrets added with git add)")
	cmd.Flags().StringVar(&allowlist, "allowlist", "", "File with allowlist glob patterns (one per line, '#' comments)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// renderAuditReport prints the compact human gate view: summary header, a
// file:line/rule table with redacted snippets, and a final verdict line.
func renderAuditReport(w io.Writer, color bool, r *repoaudit.Report) {
	cli.PrintHeader(w, "Repo Zero-Leak Audit", color)
	cli.PrintKV(w, "Root", r.Root)
	cli.PrintKV(w, "Scope", r.Scope)
	cli.PrintKV(w, "Scanned files", fmt.Sprintf("%d", r.ScannedFiles))
	if r.SkippedFiles > 0 {
		cli.PrintKV(w, "Skipped (binary/unreadable)", fmt.Sprintf("%d", r.SkippedFiles))
	}
	if len(r.Allowlist) > 0 {
		cli.PrintKV(w, "Allowlist patterns", fmt.Sprintf("%d", len(r.Allowlist)))
	}
	if len(r.Hits) == 0 {
		fmt.Fprintf(w, "\n%s No leaks found across %d file(s).\n", cli.Badge("PASS", color), r.ScannedFiles)
		return
	}

	rows := make([][]string, 0, len(r.Hits))
	for _, h := range r.Hits {
		snippet := h.RedactedSnippet
		if len(snippet) > 140 {
			snippet = snippet[:137] + "..."
		}
		rows = append(rows, []string{
			fmt.Sprintf("%s:%d", h.File, h.Line),
			h.RuleID,
			h.Severity,
			snippet,
		})
	}
	cli.PrintTable(w, []string{"LOCATION", "RULE", "SEVERITY", "REDACTED SNIPPET"}, rows)
	fmt.Fprintf(w, "\n%s %d finding(s): %d high, %d medium, %d low.\n",
		cli.Badge("FAIL", color), r.Summary.Total, r.Summary.High, r.Summary.Medium, r.Summary.Low)
	cli.PrintHint(w, "Snippets are already redacted; fix the source lines and re-run the audit.", color)
}

// scanStagedIndex scans the blobs currently in the git index. It uses
// `git -C <target>` so the audit path need not be the process working dir.
func scanStagedIndex(ctx context.Context, runner cli.CommandRunner, target string, allowlist []string) (*repoaudit.Report, error) {
	if _, err := runner.LookPath("git"); err != nil {
		return nil, cli.OfflineError(
			"GIT_NOT_FOUND",
			"`git` is required for --staged audit but was not found on PATH.",
		).WithRemediation("Install Git, or run `spacepro repo audit` without --staged to scan the working tree.")
	}

	top, err := gitOutput(ctx, runner, target, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, cli.ValidationError(
			"NOT_A_GIT_REPOSITORY",
			fmt.Sprintf("No git repository at %q: %v", target, err),
		).WithRemediation("Run the audit inside a git checkout or pass a directory path for a working-tree scan.")
	}
	root := strings.TrimSpace(top)

	list, err := gitOutput(ctx, runner, root, "diff", "--cached", "--name-only", "--diff-filter=ACMR")
	if err != nil {
		return nil, cli.RuntimeError("GIT_STAGED_LIST_FAILED", "git diff --cached --name-only failed", err)
	}

	report := repoaudit.NewReport(root, "staged", allowlist)
	for _, rel := range splitNonEmptyLines(list) {
		rel = strings.TrimSpace(rel)
		if rel == "" || repoaudit.Allowlisted(rel, allowlist) {
			continue
		}
		blob, err := gitOutput(ctx, runner, root, "show", ":"+rel)
		if err != nil {
			// A staged path that cannot be read as a blob (e.g. unmerged) is
			// skipped rather than silently passing the gate.
			report.SkippedFiles++
			continue
		}
		hits, scanned, scanErr := repoaudit.ScanReader(rel, strings.NewReader(blob), repoaudit.DefaultRules())
		if scanErr != nil {
			report.SkippedFiles++
			continue
		}
		if scanned {
			report.ScannedFiles++
		}
		for _, h := range hits {
			report.AddFinding(h)
		}
	}
	report.Finalize()
	return report, nil
}

// gitOutput runs a git command pinned to repository dir via `git -C`.
func gitOutput(ctx context.Context, runner cli.CommandRunner, dir string, args ...string) (string, error) {
	full := append([]string{"-C", dir}, args...)
	res, err := runner.Run(ctx, "git", full...)
	if err != nil {
		if res.Stderr != "" {
			return "", fmt.Errorf("%s", strings.TrimSpace(res.Stderr))
		}
		return "", err
	}
	if res.ExitCode != 0 {
		msg := strings.TrimSpace(res.Stderr)
		if msg == "" {
			msg = fmt.Sprintf("git %s exited %d", strings.Join(args, " "), res.ExitCode)
		}
		return "", fmt.Errorf("%s", msg)
	}
	return res.Stdout, nil
}

func splitNonEmptyLines(s string) []string {
	raw := strings.Split(s, "\n")
	out := make([]string, 0, len(raw))
	for _, line := range raw {
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	return out
}
