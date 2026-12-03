package repo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/repoaudit"
)

// auditExitFindings is the deterministic exit code for a gate with hits.
// The zero-leak shell gate has always exited 1 on findings; CI treats any
// non-zero as failure, and 1 keeps the runtime/gate semantics.
const auditExitFindings = cli.ExitRuntime

// maxStagedBlobBytes bounds the captured-string fallback for staged blobs when
// the runner does not support streaming. The streaming path has no whole-blob
// buffer: ScanReader caps each line at repoaudit.maxLineBytes.
const maxStagedBlobBytes = 64 << 20 // 64 MiB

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
			"index (the optional path scopes the index listing to that directory), or " +
			"--allowlist <file> for glob patterns (one per line) to suppress known " +
			"intentional fixtures.",
		Example: `  spacepro repo audit . --json
  spacepro repo audit --staged --allowlist scripts/repo-audit-allowlist.txt
  spacepro repo audit ./src --allowlist scripts/repo-audit-allowlist.txt`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "."
			if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
				target = args[0]
			}
			info, err := os.Stat(target)
			if err != nil {
				return cli.ValidationError(
					"AUDIT_PATH_INVALID",
					fmt.Sprintf("Audit path %q is not accessible: %v", target, err),
				).WithRemediation("Pass an existing repository or directory path, e.g. `spacepro repo audit .`.")
			}
			if !info.IsDir() {
				return cli.ValidationError(
					"AUDIT_PATH_INVALID",
					fmt.Sprintf("Audit path %q is not a directory; pass an existing directory (e.g. `.`).", target),
				).WithRemediation("`spacepro repo audit` scans directories; for a single file use `spacepro redact <file>`.")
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
		// Table cells must not contain tab/control characters (tabwriter would
		// split them into extra columns); the JSON Report keeps the raw snippet.
		snippet := truncateRunes(sanitizeTableCell(h.RedactedSnippet), 140)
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

// sanitizeTableCell replaces control characters (notably tabs from indented
// source lines) with spaces and trims surrounding whitespace so a snippet is
// a single tabwriter cell.
func sanitizeTableCell(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsControl(r) {
			b.WriteRune(' ')
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

// truncateRunes truncates s to at most max runes, appending "..." when cut, so
// multibyte UTF-8 sequences are never split.
func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 3 {
		return string(r[:max])
	}
	return string(r[:max-3]) + "..."
}

// scanStagedIndex scans the blobs currently in the git index. It uses
// `git -C <target>` so the audit path need not be the process working dir.
// Paths are listed NUL-delimited with core.quotePath=false so non-ASCII,
// quote, backslash and newline-containing names decode exactly; every blob
// read failure fails the gate instead of being silently skipped.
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

	// Scope the index listing to the requested directory when it is a
	// subdirectory of the checkout. `rev-parse --show-prefix` reports the
	// target directory relative to the git toplevel (empty at the root).
	prefixOut, err := gitOutput(ctx, runner, target, "rev-parse", "--show-prefix")
	if err != nil {
		return nil, cli.RuntimeError("GIT_PREFIX_FAILED", "git rev-parse --show-prefix failed", err)
	}
	prefix := strings.Trim(strings.TrimSpace(prefixOut), "/")
	var pathspec []string
	if prefix != "" {
		pathspec = []string{"--", prefix}
	}

	// -z emits raw NUL-separated paths and core.quotePath=false disables
	// C-style quoting; together they preserve every special character.
	listArgs := []string{
		"-c", "core.quotePath=false",
		"diff", "--cached", "--name-only", "-z", "--diff-filter=ACMR",
	}
	listArgs = append(listArgs, pathspec...)
	list, err := gitOutput(ctx, runner, root, listArgs...)
	if err != nil {
		return nil, cli.RuntimeError("GIT_STAGED_LIST_FAILED", "git diff --cached --name-only failed", err)
	}

	// Unmerged (conflicted) index entries are excluded by --diff-filter=ACMR.
	// A conflicted index is not a coherent staged commit, so fail closed with
	// an actionable message rather than scanning only the mergeable entries.
	unmergedArgs := []string{
		"-c", "core.quotePath=false",
		"diff", "--cached", "--name-only", "-z", "--diff-filter=U",
	}
	unmergedArgs = append(unmergedArgs, pathspec...)
	unmergedOut, err := gitOutput(ctx, runner, root, unmergedArgs...)
	if err != nil {
		return nil, cli.RuntimeError("GIT_UNMERGED_LIST_FAILED", "git diff --cached --diff-filter=U failed", err)
	}
	if unmerged := splitNULPaths(unmergedOut); len(unmerged) > 0 {
		return nil, cli.RuntimeError(
			"REPO_AUDIT_STAGED_UNMERGED",
			fmt.Sprintf("Staged index has %d unmerged (conflicted) path(s): %s.",
				len(unmerged), strings.Join(unmerged, ", ")),
			nil,
		).WithRemediation("Resolve the merge/rebase conflicts and `git add` the resolved files, then re-run `spacepro repo audit --staged`.")
	}

	report := repoaudit.NewReport(root, "staged", allowlist)
	rules := repoaudit.DefaultRules()
	for _, rel := range splitNULPaths(list) {
		if rel == "" || repoaudit.Allowlisted(rel, allowlist) {
			continue
		}
		hits, scanned, binary, scanErr := scanStagedBlob(ctx, runner, root, rel, rules)
		if scanErr != nil {
			return nil, scanErr
		}
		if binary {
			// Binary blobs (NUL in the leading window) are ignored like
			// `git grep --cached -I` and the working-tree binary sniff.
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

// scanStagedBlob fetches one staged blob (git show :<toplevel-relative path>)
// and scans it. When the runner supports attached streaming the blob is piped
// straight into the binary-sniffing scanner so large blobs are not fully
// buffered; otherwise the captured-string path applies a size cap. A git read
// failure is returned as a typed CLIError so the gate exits non-zero.
func scanStagedBlob(ctx context.Context, runner cli.CommandRunner, root, rel string, rules []repoaudit.Rule) (hits []repoaudit.Finding, scanned bool, binary bool, err error) {
	gitArgs := []string{"-C", root, "show", ":" + rel}

	if ir, ok := runner.(cli.InteractiveRunner); ok {
		pr, pw := io.Pipe()
		var stderrBuf bytes.Buffer
		runDone := make(chan error, 1)
		go func() {
			runDone <- ir.RunAttached(ctx, nil, pw, &stderrBuf, "git", gitArgs...)
			_ = pw.Close()
		}()
		hits, scanned, binary, scanErr := repoaudit.ScanContent(rel, pr, rules)
		// Close the read side before waiting for the producer: a binary blob is
		// classified after the 512-byte sniff and a scan error may stop early,
		// so an un-drained pipe would otherwise block a large git write forever.
		// The resulting broken-pipe/git error is ignored for the binary case.
		_ = pr.Close()
		gitErr := <-runDone
		if scanErr != nil {
			return nil, false, false, cli.RuntimeError("REPO_AUDIT_STAGED_SCAN_FAILED",
				fmt.Sprintf("scan staged blob %q failed: %v", rel, scanErr), scanErr)
		}
		if binary {
			return hits, scanned, true, nil
		}
		if gitErr != nil {
			return nil, false, false, stagedBlobUnreadableError(rel, strings.TrimSpace(stderrBuf.String()), gitErr)
		}
		return hits, scanned, false, nil
	}

	blob, showErr := gitOutput(ctx, runner, root, "show", ":"+rel)
	if showErr != nil {
		return nil, false, false, stagedBlobUnreadableError(rel, showErr.Error(), showErr)
	}
	if len(blob) > maxStagedBlobBytes {
		return nil, false, false, cli.RuntimeError(
			"REPO_AUDIT_STAGED_BLOB_TOO_LARGE",
			fmt.Sprintf("Staged blob %q is %d bytes, exceeding the %d-byte scan limit; "+
				"use a streaming-capable runner or scan the working tree.", rel, len(blob), maxStagedBlobBytes),
			nil,
		).WithRemediation("Split the staged change into smaller files or add the large asset to the allowlist/ignore rules.")
	}
	hits, scanned, binary, err = repoaudit.ScanContent(rel, strings.NewReader(blob), rules)
	if err != nil {
		return nil, false, false, cli.RuntimeError("REPO_AUDIT_STAGED_SCAN_FAILED",
			fmt.Sprintf("scan staged blob %q failed: %v", rel, err), err)
	}
	return hits, scanned, binary, nil
}

// stagedBlobUnreadableError builds the fail-closed error for a staged blob
// that git cannot read (bad path decoding, missing stage-0 entry, etc.).
func stagedBlobUnreadableError(rel, detail string, cause error) *cli.CLIError {
	if strings.TrimSpace(detail) == "" && cause != nil {
		detail = cause.Error()
	}
	return cli.RuntimeError(
		"REPO_AUDIT_STAGED_BLOB_UNREADABLE",
		fmt.Sprintf("Cannot read staged blob %q: %s", rel, detail),
		cause,
	).WithRemediation("Check the index state (e.g. resolve unmerged entries) and re-run `spacepro repo audit --staged`; a staged entry that cannot be scanned must not pass the gate.")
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

// splitNULPaths splits NUL-delimited git output (`-z`) into raw paths,
// dropping the trailing empty record after the final NUL.
func splitNULPaths(out string) []string {
	paths := []string{}
	for _, p := range strings.Split(out, "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	return paths
}
