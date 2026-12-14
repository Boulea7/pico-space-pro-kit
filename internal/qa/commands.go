package qa

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// DefaultLedgerPath is the canonical append-only ledger location (repo root
// relative; run spacepro from the kit repository root).
const DefaultLedgerPath = "docs/qa/ledger.jsonl"

// DefaultMatrixPath is the normalized prompt matrix produced by `qa matrix import`.
const DefaultMatrixPath = "docs/qa/matrix.json"

// ClaimAddResult is the `qa claim add` Envelope data.
type ClaimAddResult struct {
	Ledger           string     `json:"ledger"`
	Appended         bool       `json:"appended"`
	DryRun           bool       `json:"dry_run,omitempty"`
	Event            Event      `json:"event"`
	Evidence         []Evidence `json:"evidence"`
	VolatileWarnings []string   `json:"volatile_warnings,omitempty"`
}

// ReportResult is the `qa report` Envelope data.
type ReportResult struct {
	Out         string           `json:"out"`
	Bytes       int              `json:"bytes"`
	SHA256      string           `json:"sha256"`
	Verdict     string           `json:"verdict"`
	Events      int              `json:"events"`
	ClaimsTotal int              `json:"claims_total"`
	Reconcile   *ReconcileReport `json:"reconcile"`
}

// registerQALedgerSubcommands attaches the ledger subcommands (claim, matrix,
// reconcile, report, verify, waive, note) to the shared `spacepro qa` group.
func registerQALedgerSubcommands(qaCmd *cobra.Command, app *cli.App) {

	claimCmd := cli.NewGroupCommand(
		"claim",
		"Append a claim to the QA ledger",
		"Claim lifecycle commands. `qa claim add` appends one self-contained claim event with hashed evidence.",
	)
	claimCmd.AddCommand(newClaimAddCmd(app))

	matrixCmd := cli.NewGroupCommand(
		"matrix",
		"Import and normalize the prompt/acceptance matrix",
		"Prompt matrix commands. `qa matrix import` reads prompts.jsonl or a directory of "+
			"*.jsonl/*.json files and writes the normalized matrix consumed by `qa reconcile` coverage.",
	)
	matrixCmd.AddCommand(newMatrixImportCmd(app))

	qaCmd.AddCommand(
		claimCmd,
		matrixCmd,
		newReconcileCmd(app),
		newReportCmd(app),
		newVerifyCmd(app),
		newWaiveCmd(app),
		newNoteCmd(app),
	)
}

// LifecycleResult is the Envelope data for `qa verify|waive|note`.
type LifecycleResult struct {
	Ledger   string `json:"ledger"`
	Appended bool   `json:"appended"`
	DryRun   bool   `json:"dry_run,omitempty"`
	Event    Event  `json:"event"`
}

func ledgerFlag(cmd *cobra.Command, target *string) {
	cmd.Flags().StringVar(target, "ledger", DefaultLedgerPath, "Append-only JSONL ledger path")
}

func baseDir() string {
	if wd, err := os.Getwd(); err == nil && wd != "" {
		return wd
	}
	return "."
}

// mapQAError translates package-level typed errors into the repo CLIError
// contract with the task's deterministic exit codes: 2 schema/parameter,
// 3 ledger/root unreadable.
func mapQAError(err error) error {
	if err == nil {
		return nil
	}
	var se *SchemaError
	if errors.As(err, &se) {
		return cli.ValidationError("QA_LEDGER_SCHEMA_CORRUPT", err.Error()).
			WithRemediation("Repair the malformed JSONL line or restore the ledger from version control; the ledger is append-only and must not be hand-edited into invalid JSON.")
	}
	var mi *MatrixInputError
	if errors.As(err, &mi) {
		return cli.ValidationError("QA_MATRIX_INPUT_INVALID", err.Error()).
			WithRemediation("Provide a JSONL file with one {id,prompt,acceptance} record per line or a directory of *.jsonl/*.json files.")
	}
	var ue *UnreadableError
	if errors.As(err, &ue) {
		return cli.NewError(cli.ExitOffline, "QA_LEDGER_UNREADABLE", err.Error()).
			WithRemediation("Check the ledger/evidence path, permissions, and that the path is not a removed temporary directory.")
	}
	if errors.Is(err, ErrLedgerMissing) {
		return cli.NewError(cli.ExitOffline, "QA_LEDGER_MISSING", err.Error()).
			WithRemediation("Create the ledger with `spacepro qa claim add ...` (it is created on first append), or pass the correct --ledger path.")
	}
	return cli.RuntimeError("QA_LEDGER_ERROR", err.Error(), err)
}

func newClaimAddCmd(app *cli.App) *cobra.Command {
	var (
		ledgerPath    string
		id            string
		promptRef     string
		round         int
		headSHA       string
		status        string
		tier          string
		evidencePaths []string
		reviewer      string
		claimText     string
		sourceCommand string
	)

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Append a claim event with hashed evidence to the QA ledger",
		Long: "Append one claim event to the append-only JSONL ledger. Each evidence path is " +
			"hashed (SHA-256 + size) at append time; relative paths resolve against the current " +
			"working directory and are stored as given (repo-relative paths are portable).",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !ValidStatuses[strings.TrimSpace(status)] {
				return cli.ValidationError("INVALID_CLAIM_STATUS",
					fmt.Sprintf("invalid --status %q: expected verified|warn|unverified", status)).
					WithNextCommands("spacepro qa claim add --help")
			}
			if !ValidTiers[strings.TrimSpace(tier)] {
				return cli.ValidationError("INVALID_EVIDENCE_TIER",
					fmt.Sprintf("invalid --tier %q: expected one of %s", tier, strings.Join(TierNames(), "|"))).
					WithNextCommands("spacepro qa claim add --help")
			}
			if strings.TrimSpace(id) == "" {
				return cli.ValidationError("INVALID_CLAIM_ID", "--id must be non-empty")
			}

			bd := baseDir()
			entries := make([]Evidence, 0, len(evidencePaths))
			warnings := make([]string, 0)
			for _, p := range evidencePaths {
				p = strings.TrimSpace(p)
				if p == "" {
					continue
				}
				ev, err := BuildEvidence(p, strings.TrimSpace(tier), bd)
				if err != nil {
					if errors.Is(err, os.ErrNotExist) {
						return cli.ValidationError("EVIDENCE_FILE_MISSING",
							fmt.Sprintf("evidence file %q does not exist or is not readable: %v", p, err)).
							WithRemediation("Capture or place the evidence artifact first; the claim must be recorded after the evidence exists and is hashable.")
					}
					return mapQAError(&UnreadableError{Path: p, Op: "hash evidence", Err: err})
				}
				entries = append(entries, ev)
				if volatile, reason := ClassifyPath(p, nil); volatile {
					warnings = append(warnings, fmt.Sprintf("evidence path %q is volatile (%s); `qa reconcile` fails verified claims on volatile paths unless --allow-volatile-path whitelists it", p, reason))
				}
			}

			ts := Timestamp(time.Now().UTC())
			src := strings.TrimSpace(sourceCommand)
			if src == "" {
				src = "spacepro qa claim add"
			}
			ev := Event{
				TS:            ts,
				Type:          EventClaim,
				ID:            strings.TrimSpace(id),
				PromptRef:     strings.TrimSpace(promptRef),
				Round:         round,
				HeadSHA:       strings.TrimSpace(headSHA),
				Status:        strings.TrimSpace(status),
				Tier:          strings.TrimSpace(tier),
				ClaimText:     strings.TrimSpace(claimText),
				Evidence:      entries,
				Reviewer:      strings.TrimSpace(reviewer),
				SourceCommand: src,
			}
			if ev.Status == StatusVerified {
				ev.VerifiedAt = ts
			}

			result := &ClaimAddResult{
				Ledger:           ledgerPath,
				Appended:         false,
				DryRun:           app.Options.DryRun,
				Event:            ev,
				Evidence:         entries,
				VolatileWarnings: warnings,
			}

			if app.Options.DryRun {
				return app.WriteResult(cmd, nil, result, func(w io.Writer, color bool) {
					renderClaimAddHuman(w, color, result, true)
				})
			}

			ledger := OpenLedger(ledgerPath)
			if err := ledger.AppendEvent(ev); err != nil {
				return mapQAError(err)
			}
			result.Appended = true

			return app.WriteResult(cmd, nil, result, func(w io.Writer, color bool) {
				renderClaimAddHuman(w, color, result, false)
			})
		},
	}

	ledgerFlag(cmd, &ledgerPath)
	cmd.Flags().StringVar(&id, "id", "", "Stable claim id (e.g. QA-KIT-001)")
	cmd.Flags().StringVar(&promptRef, "prompt-ref", "", "Prompt/matrix reference this claim answers (e.g. P-017)")
	cmd.Flags().IntVar(&round, "round", 0, "QA round / iteration number")
	cmd.Flags().StringVar(&headSHA, "head-sha", "", "Full or short git HEAD SHA at evidence capture time")
	cmd.Flags().StringVar(&status, "status", "", "Claim status: verified | warn | unverified")
	cmd.Flags().StringVar(&tier, "tier", "", "Primary evidence tier: "+strings.Join(TierNames(), "|"))
	cmd.Flags().StringSliceVar(&evidencePaths, "evidence", nil, "Evidence file path(s), comma-separated or repeated; hashed at append time")
	cmd.Flags().StringVar(&reviewer, "reviewer", "", "Reviewer identity (model name, agent, or human)")
	cmd.Flags().StringVar(&claimText, "claim-text", "", "The factual claim wording (must match evidence, not precede it)")
	cmd.Flags().StringVar(&sourceCommand, "source-command", "", "Optional provenance command (default: spacepro qa claim add)")
	_ = cmd.MarkFlagRequired("id")
	_ = cmd.MarkFlagRequired("prompt-ref")
	_ = cmd.MarkFlagRequired("head-sha")
	_ = cmd.MarkFlagRequired("status")
	_ = cmd.MarkFlagRequired("tier")
	_ = cmd.MarkFlagRequired("reviewer")
	_ = cmd.MarkFlagRequired("claim-text")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func renderClaimAddHuman(w io.Writer, color bool, r *ClaimAddResult, dryRun bool) {
	cli.PrintHeader(w, "QA Claim Ledger", color)
	mode := "appended"
	if dryRun {
		mode = "dry-run (not written)"
	}
	cli.PrintKV(w, "Ledger", r.Ledger)
	cli.PrintKV(w, "Claim", fmt.Sprintf("%s [%s] (%s)", r.Event.ID, r.Event.Status, mode))
	cli.PrintKV(w, "Prompt", r.Event.PromptRef)
	cli.PrintKV(w, "Head", r.Event.HeadSHA)
	cli.PrintKV(w, "Tier", r.Event.Tier)
	cli.PrintKV(w, "Reviewer", r.Event.Reviewer)
	fmt.Fprintf(w, "  Claim text: %s\n", r.Event.ClaimText)
	if len(r.Evidence) == 0 {
		cli.PrintWarning(w, "No evidence attached; a verified claim will fail reconcile (done_without_primary_evidence).", color)
	}
	for _, warn := range r.VolatileWarnings {
		cli.PrintWarning(w, warn, color)
	}
	rows := make([][]string, 0, len(r.Evidence))
	for _, e := range r.Evidence {
		rows = append(rows, []string{e.Path, e.Tier, fmt.Sprintf("%d", e.Bytes), e.SHA256[:12]})
	}
	if len(rows) > 0 {
		cli.PrintTable(w, []string{"EVIDENCE", "TIER", "BYTES", "SHA256(12)"}, rows)
	}
}

func newReconcileCmd(app *cli.App) *cobra.Command {
	var (
		ledgerPath    string
		matrixPath    string
		strict        bool
		allowVolatile []string
	)
	cmd := &cobra.Command{
		Use:   "reconcile",
		Short: "Rebuild claims from the ledger and verify evidence hashes, links, tiers, and matrix coverage",
		Long: "Evaluates every materialized claim: verified claims must have >=1 existing, " +
			"SHA-256-matching first-hand evidence in a non-volatile path. Exit 0 reconciled; " +
			"1 contradiction (hard evidence failure); 2 schema/parameter error; 3 ledger/root unreadable.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			head := detectHeadSHA(cmd.Context(), app)
			rep, err := Reconcile(ReconcileOptions{
				LedgerPath:     ledgerPath,
				MatrixPath:     matrixPath,
				BaseDir:        baseDir(),
				Strict:         strict,
				CurrentHeadSHA: head,
				AllowVolatile:  allowVolatile,
			})
			if err != nil {
				return mapQAError(err)
			}
			render := func(w io.Writer, color bool) { renderReconcileHuman(w, color, rep) }
			if rep.Verdict == VerdictContradiction {
				ce := cli.NewError(cli.ExitRuntime, "QA_RECONCILE_CONTRADICTION",
					fmt.Sprintf("Reconciliation contradiction: %d hard failure(s); see checks and hard_failures.", len(rep.HardFailures))).
					WithRemediation("Fix the evidence/ledger state (restore files, re-capture at the current head, or append a correcting claim/waive event), then re-run `spacepro qa reconcile`.")
				return app.WriteFailedResult(cmd, nil, rep, ce, render)
			}
			return app.WriteResult(cmd, nil, rep, render)
		},
	}
	ledgerFlag(cmd, &ledgerPath)
	cmd.Flags().StringVar(&matrixPath, "matrix", DefaultMatrixPath, "Normalized prompt matrix JSON path (coverage section)")
	cmd.Flags().BoolVar(&strict, "strict", false, "Treat warn-status claims as failures")
	cmd.Flags().StringSliceVar(&allowVolatile, "allow-volatile-path", nil, "Whitelist path prefixes exempt from the volatile-path policy (repeatable/comma)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func renderReconcileHuman(w io.Writer, color bool, rep *ReconcileReport) {
	cli.PrintHeader(w, "QA Ledger Reconcile", color)
	cli.PrintKV(w, "Ledger", rep.LedgerPath)
	cli.PrintKV(w, "Verdict", cli.Badge(rep.Verdict, color))
	cli.PrintKV(w, "Events / Claims", fmt.Sprintf("%d / %d", rep.Events, rep.ClaimsTotal))
	cli.PrintKV(w, "Status", fmt.Sprintf("verified=%d warn=%d unverified=%d",
		rep.ByStatus[StatusVerified], rep.ByStatus[StatusWarn], rep.ByStatus[StatusUnverified]))
	cli.PrintKV(w, "Matrix", fmt.Sprintf("prompts=%d covered=%d unmapped=%d",
		rep.Matrix.Prompts, rep.Matrix.Covered, rep.Matrix.Unmapped))
	if rep.CurrentHead != "" {
		cli.PrintKV(w, "Current HEAD", rep.CurrentHead)
	}
	rows := make([][]string, 0, len(rep.Checks))
	for _, ch := range rep.Checks {
		status := "ok"
		if !ch.OK {
			status = "issue"
		}
		rows = append(rows, []string{ch.ClaimID, cli.Badge(status, color), strings.Join(ch.Issues, ",")})
	}
	if len(rows) > 0 {
		cli.PrintTable(w, []string{"CLAIM", "CHECK", "ISSUES"}, rows)
	}
	broken := 0
	for _, l := range rep.Links {
		if !l.Exists || !l.SHAMatch || l.Volatile {
			broken++
			cli.PrintWarning(w, fmt.Sprintf("link %s -> %s exists=%v sha_match=%v volatile=%v",
				l.Ref, l.Target, l.Exists, l.SHAMatch, l.Volatile), color)
		}
	}
	if broken == 0 && len(rep.Links) > 0 {
		fmt.Fprintln(w, "All evidence links exist and SHA-256 matches.")
	}
	if len(rep.HardFailures) > 0 {
		cli.PrintWarning(w, fmt.Sprintf("%d hard failure(s) -> verdict contradiction (exit 1).", len(rep.HardFailures)), color)
	}
}

func newMatrixImportCmd(app *cli.App) *cobra.Command {
	var outPath string
	cmd := &cobra.Command{
		Use:   "import <prompts.jsonl|dir>",
		Short: "Import a prompts JSONL file or a directory of prompt matrices into normalized matrix JSON",
		Long: "Reads one JSON object per line ({id, prompt, acceptance:[...], round}) or a directory " +
			"of *.jsonl/*.json files (JSON arrays or {prompts:[...]} wrappers accepted), deduplicates " +
			"by prompt id, and writes the normalized matrix used by reconcile coverage.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			input := args[0]
			mf, res, err := ImportMatrix(input, outPath, app.Options.DryRun, nil)
			if err != nil {
				return mapQAError(err)
			}
			_ = mf
			render := func(w io.Writer, color bool) {
				cli.PrintHeader(w, "QA Prompt Matrix Import", color)
				cli.PrintKV(w, "Input", res.Input)
				cli.PrintKV(w, "Output", res.Out)
				cli.PrintKV(w, "Prompts", fmt.Sprintf("%d (duplicates: %d)", res.Prompts, res.Duplicates))
				cli.PrintKV(w, "Sources", fmt.Sprintf("%d file(s)", len(res.Sources)))
				if res.DryRun {
					cli.PrintWarning(w, "Dry-run: matrix not written.", color)
				}
			}
			return app.WriteResult(cmd, nil, res, render)
		},
	}
	cmd.Flags().StringVar(&outPath, "out", DefaultMatrixPath, "Normalized matrix JSON output path")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newReportCmd(app *cli.App) *cobra.Command {
	var (
		ledgerPath string
		matrixPath string
		outPath    string
	)
	cmd := &cobra.Command{
		Use:   "report",
		Short: "Render the QA Markdown report from ledger events and reconcile results (template-only)",
		Long: "Loads the ledger, runs reconciliation, and renders docs/qa/REPORT.md from a fixed " +
			"Go template. Facts are never patched with string replacements. The report is written " +
			"even when reconcile contradicts; the command exits 1 on contradiction.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			head := detectHeadSHA(cmd.Context(), app)
			loaded, err := LoadLedger(ledgerPath)
			if err != nil {
				return mapQAError(err)
			}
			matrix, err := LoadMatrix(matrixPath)
			if err != nil {
				return mapQAError(err)
			}
			rep, err := Reconcile(ReconcileOptions{
				LedgerPath:     ledgerPath,
				MatrixPath:     matrixPath,
				BaseDir:        baseDir(),
				CurrentHeadSHA: head,
			})
			if err != nil {
				return mapQAError(err)
			}
			// Reuse the already-loaded matrix coverage by rebuilding via Reconcile
			// is unnecessary; Reconcile loaded the matrix itself. `matrix` here is
			// only used to fail fast on an unreadable matrix file.
			_ = matrix

			md, err := RenderReportFor(loaded, rep)
			if err != nil {
				return cli.RuntimeError("QA_REPORT_RENDER_FAILED", err.Error(), err)
			}
			sum := sha256.Sum256(md)
			result := &ReportResult{
				Out:         outPath,
				Bytes:       len(md),
				SHA256:      hex.EncodeToString(sum[:]),
				Verdict:     rep.Verdict,
				Events:      rep.Events,
				ClaimsTotal: rep.ClaimsTotal,
				Reconcile:   rep,
			}

			if !app.Options.DryRun {
				if dir := filepath.Dir(outPath); dir != "" && dir != "." {
					if err := os.MkdirAll(dir, 0o755); err != nil {
						return cli.NewError(cli.ExitRuntime, "QA_REPORT_WRITE_FAILED",
							fmt.Sprintf("cannot create report directory %s: %v", dir, err))
					}
				}
				if err := os.WriteFile(outPath, md, 0o644); err != nil {
					return cli.NewError(cli.ExitRuntime, "QA_REPORT_WRITE_FAILED",
						fmt.Sprintf("cannot write report %s: %v", outPath, err))
				}
			}

			render := func(w io.Writer, color bool) {
				cli.PrintHeader(w, "QA Report", color)
				cli.PrintKV(w, "Output", outPath)
				cli.PrintKV(w, "Verdict", cli.Badge(rep.Verdict, color))
				cli.PrintKV(w, "Bytes / SHA256", fmt.Sprintf("%d / %s", result.Bytes, result.SHA256[:12]))
				if app.Options.DryRun {
					cli.PrintWarning(w, "Dry-run: report not written.", color)
				}
			}
			if rep.Verdict == VerdictContradiction {
				ce := cli.NewError(cli.ExitRuntime, "QA_RECONCILE_CONTRADICTION",
					fmt.Sprintf("Report rendered but reconciliation found %d hard failure(s).", len(rep.HardFailures)))
				return app.WriteFailedResult(cmd, nil, result, ce, render)
			}
			return app.WriteResult(cmd, nil, result, render)
		},
	}
	ledgerFlag(cmd, &ledgerPath)
	cmd.Flags().StringVar(&matrixPath, "matrix", DefaultMatrixPath, "Normalized prompt matrix JSON path")
	cmd.Flags().StringVar(&outPath, "out", ReportFileName, "Markdown report output path")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

// detectHeadSHA best-effort reads the current git HEAD via the injectable
// CommandRunner. Any failure (not a git repo, git missing, mocked error) yields
// "" which disables head-sha drift comparison.
func detectHeadSHA(ctx context.Context, app *cli.App) string {
	if app == nil || app.Runner == nil {
		return ""
	}
	res, err := app.Runner.Run(ctx, "git", "-C", baseDir(), "rev-parse", "HEAD")
	if err != nil {
		return ""
	}
	sha := strings.TrimSpace(res.Stdout)
	if len(sha) < 7 {
		return ""
	}
	return sha
}

// TierNames returns the six tier names in canonical order.
func TierNames() []string {
	return []string{
		TierDeviceCapture,
		TierReceiverConfirm,
		TierHostJVM,
		TierBrowserFixture,
		TierOfflineDSP,
		TierProcessLiveness,
	}
}

// writeLifecycleResult renders a verify/waive/note append result and honors
// --dry-run exactly like claim add.
func writeLifecycleResult(app *cli.App, cmd *cobra.Command, res *LifecycleResult) error {
	render := func(w io.Writer, color bool) {
		cli.PrintHeader(w, "QA Ledger Event", color)
		cli.PrintKV(w, "Ledger", res.Ledger)
		cli.PrintKV(w, "Event", fmt.Sprintf("%s/%s", res.Event.Type, res.Event.ID))
		mode := "appended"
		if res.DryRun {
			mode = "dry-run (not written)"
		}
		cli.PrintKV(w, "State", mode)
		if res.Event.Reviewer != "" {
			cli.PrintKV(w, "Reviewer", res.Event.Reviewer)
		}
		if res.Event.Reason != "" {
			cli.PrintKV(w, "Reason", res.Event.Reason)
		}
		if res.Event.Note != "" {
			cli.PrintKV(w, "Note", res.Event.Note)
		}
	}
	if app.Options.DryRun {
		return app.WriteResult(cmd, nil, res, render)
	}
	if err := OpenLedger(res.Ledger).AppendEvent(res.Event); err != nil {
		return mapQAError(err)
	}
	res.Appended = true
	return app.WriteResult(cmd, nil, res, render)
}

func newVerifyCmd(app *cli.App) *cobra.Command {
	var (
		ledgerPath string
		id         string
		reviewer   string
		reason     string
		verifiedAt string
	)
	cmd := &cobra.Command{
		Use:   "verify",
		Short: "Append a verify event that promotes an existing claim to verified",
		Long: "Appends a type=verify event referencing an existing claim id. Materialization sets the " +
			"claim status to verified and records the reviewer/time. The reconcile gate still enforces " +
			"that the claim carries existing, SHA-256-matching first-hand evidence.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id = strings.TrimSpace(id)
			if id == "" {
				return cli.ValidationError("INVALID_CLAIM_ID", "--id must be non-empty")
			}
			ts := Timestamp(time.Now().UTC())
			if va := strings.TrimSpace(verifiedAt); va != "" {
				if _, err := time.Parse(time.RFC3339, va); err != nil {
					return cli.ValidationError("INVALID_VERIFIED_AT",
						fmt.Sprintf("--verified-at must be RFC3339 (e.g. 2026-12-05T08:00:00Z): %v", err))
				}
				ts = va
			}
			ev := Event{
				TS:         Timestamp(time.Now().UTC()),
				Type:       EventVerify,
				ID:         id,
				Reviewer:   strings.TrimSpace(reviewer),
				Reason:     strings.TrimSpace(reason),
				VerifiedAt: ts,
			}
			return writeLifecycleResult(app, cmd, &LifecycleResult{
				Ledger: ledgerPath, DryRun: app.Options.DryRun, Event: ev,
			})
		},
	}
	ledgerFlag(cmd, &ledgerPath)
	cmd.Flags().StringVar(&id, "id", "", "Claim id to verify (must already exist in the ledger)")
	cmd.Flags().StringVar(&reviewer, "reviewer", "", "Reviewer identity (model name, agent, or human)")
	cmd.Flags().StringVar(&reason, "reason", "", "Verification note or evidence pointer")
	cmd.Flags().StringVar(&verifiedAt, "verified-at", "", "Optional RFC3339 verification time (default: now)")
	_ = cmd.MarkFlagRequired("id")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newWaiveCmd(app *cli.App) *cobra.Command {
	var (
		ledgerPath string
		id         string
		reviewer   string
		reason     string
	)
	cmd := &cobra.Command{
		Use:   "waive",
		Short: "Append a waive event recording a reviewed exception for a claim",
		Long: "Appends a type=waive event referencing an existing claim id with a mandatory reason and " +
			"reviewer. A waiver is an auditable exception, not evidence: reconcile still reports the " +
			"claim's evidence issues, and --strict treats warn status as failure.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id = strings.TrimSpace(id)
			if id == "" {
				return cli.ValidationError("INVALID_CLAIM_ID", "--id must be non-empty")
			}
			if strings.TrimSpace(reason) == "" {
				return cli.ValidationError("INVALID_WAIVER_REASON", "--reason is required for a waiver")
			}
			if strings.TrimSpace(reviewer) == "" {
				return cli.ValidationError("INVALID_REVIEWER", "--reviewer is required for a waiver")
			}
			ev := Event{
				TS:       Timestamp(time.Now().UTC()),
				Type:     EventWaive,
				ID:       id,
				Reviewer: strings.TrimSpace(reviewer),
				Reason:   strings.TrimSpace(reason),
			}
			return writeLifecycleResult(app, cmd, &LifecycleResult{
				Ledger: ledgerPath, DryRun: app.Options.DryRun, Event: ev,
			})
		},
	}
	ledgerFlag(cmd, &ledgerPath)
	cmd.Flags().StringVar(&id, "id", "", "Claim id to waive (must already exist in the ledger)")
	cmd.Flags().StringVar(&reviewer, "reviewer", "", "Reviewer identity granting the waiver")
	cmd.Flags().StringVar(&reason, "reason", "", "Mandatory waiver reason / scope")
	_ = cmd.MarkFlagRequired("id")
	_ = cmd.MarkFlagRequired("reviewer")
	_ = cmd.MarkFlagRequired("reason")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newNoteCmd(app *cli.App) *cobra.Command {
	var (
		ledgerPath string
		id         string
		note       string
	)
	cmd := &cobra.Command{
		Use:   "note",
		Short: "Append a free-form note event to the QA ledger",
		Long: "Appends a type=note event. Notes are preserved in the event stream and report counts but " +
			"never mutate claim status or evidence; use them for campaign context, pointers, and follow-ups.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(note) == "" {
				return cli.ValidationError("INVALID_NOTE", "--note must be non-empty")
			}
			ev := Event{
				TS:   Timestamp(time.Now().UTC()),
				Type: EventNote,
				ID:   strings.TrimSpace(id),
				Note: strings.TrimSpace(note),
			}
			return writeLifecycleResult(app, cmd, &LifecycleResult{
				Ledger: ledgerPath, DryRun: app.Options.DryRun, Event: ev,
			})
		},
	}
	ledgerFlag(cmd, &ledgerPath)
	cmd.Flags().StringVar(&id, "id", "", "Optional related claim id")
	cmd.Flags().StringVar(&note, "note", "", "Note text")
	_ = cmd.MarkFlagRequired("note")
	cli.AnnotateMutating(cmd, false)
	return cmd
}
