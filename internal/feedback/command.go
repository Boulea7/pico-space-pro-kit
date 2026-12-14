package feedback

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// ReportResult is the payload for `spacepro feedback report`.
type ReportResult struct {
	Report        Report   `json:"report"`
	Markdown      string   `json:"markdown"`
	ReportPath    string   `json:"report_path,omitempty"`
	SubmitCommand []string `json:"submit_command"`
}

// SubmitResult is the payload for `spacepro feedback submit`.
type SubmitResult struct {
	ReportResult
	Sent   bool   `json:"sent"`
	Stdout string `json:"stdout,omitempty"`
	Data   any    `json:"data,omitempty"`
}

// reportOptions holds the shared content flags for report/submit.
type reportOptions struct {
	category    string
	title       string
	summary     string
	steps       string
	expected    string
	actual      string
	deviceModel string
	osVersion   string
	appVersion  string
	lang        string
	out         string
}

func (o *reportOptions) toReport() Report {
	return Report{
		Category:    o.category,
		Title:       o.title,
		Summary:     o.summary,
		Steps:       o.steps,
		Expected:    o.expected,
		Actual:      o.actual,
		DeviceModel: o.deviceModel,
		OSVersion:   o.osVersion,
		AppVersion:  o.appVersion,
		Language:    o.lang,
	}
}

func bindReportFlags(cmd *cobra.Command, o *reportOptions) {
	cmd.Flags().StringVar(&o.category, "category", "other", "Feedback category: display|multiwindow|wireless|cast|audio|tracking|spatialml|other")
	cmd.Flags().StringVar(&o.title, "title", "", "Short title (required)")
	cmd.Flags().StringVar(&o.summary, "summary", "", "Problem summary (required)")
	cmd.Flags().StringVar(&o.steps, "steps", "", "Reproduction steps (multiline supported)")
	cmd.Flags().StringVar(&o.expected, "expected", "", "Expected result")
	cmd.Flags().StringVar(&o.actual, "actual", "", "Actual result")
	cmd.Flags().StringVar(&o.deviceModel, "device-model", "", "Device model (optional)")
	cmd.Flags().StringVar(&o.osVersion, "os-version", "", "PICO OS version (optional)")
	cmd.Flags().StringVar(&o.appVersion, "app-version", "", "App/spacepro version (optional)")
	cmd.Flags().StringVar(&o.lang, "lang", "both", "Template language labels: zh | en | both")
	cmd.Flags().StringVar(&o.out, "out", "", "Write the Markdown preview to this path (report command; submit defaults to ./spacepro-feedback-<id>.md)")
}

// RegisterFeedbackCommands attaches the `spacepro feedback` group. Assembly in
// cmd/spacepro/main.go is owned by zone A; handoff contract is
// docs/iterate/contracts/B-T44.md.
func RegisterFeedbackCommands(root *cobra.Command, app *cli.App) {
	group := cli.NewGroupCommand(
		"feedback",
		"Bilingual PICO feedback/ticket chain: redacted local preview and approval-gated official submission",
		"Generate a bilingual (中文/English) feedback report from structured fields, write a redacted Markdown preview, and only submit to pico_feedback.submit after explicit --confirm/--yes or a TTY confirmation.",
	)
	group.AddCommand(newReportCmd(app), newSubmitCmd(app))
	root.AddCommand(group)
}

func newReportCmd(app *cli.App) *cobra.Command {
	var o reportOptions
	cmd := &cobra.Command{
		Use:   "report",
		Short: "Render a bilingual feedback report preview (local only, never sends)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			r := o.toReport()
			r.Normalize(time.Now())
			if err := r.Validate(); err != nil {
				return err
			}
			md := RenderMarkdown(r)
			res := ReportResult{
				Report:        r,
				Markdown:      md,
				SubmitCommand: append([]string{"pico-cli"}, SubmitArgs(r)...),
			}
			if strings.TrimSpace(o.out) != "" {
				path, err := writePreview(o.out, md)
				if err != nil {
					return cli.RuntimeError("FEEDBACK_PREVIEW_WRITE_FAILED", err.Error(), err)
				}
				res.ReportPath = path
			}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				fmt.Fprintln(w, app.Redact(md))
				if res.ReportPath != "" {
					cli.PrintHint(w, "Preview written to "+res.ReportPath+". Review it, then send with `spacepro feedback submit ... --yes`.", color)
				}
			})
		},
	}
	bindReportFlags(cmd, &o)
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newSubmitCmd(app *cli.App) *cobra.Command {
	var o reportOptions
	cmd := &cobra.Command{
		Use:   "submit",
		Short: "Write the redacted bilingual preview, then submit via pico_feedback.submit after explicit approval (--confirm/--yes or TTY prompt)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			r := o.toReport()
			r.Normalize(time.Now())
			if err := r.Validate(); err != nil {
				return err
			}
			md := RenderMarkdown(r)

			previewPath := strings.TrimSpace(o.out)
			if previewPath == "" {
				previewPath = filepath.Join(".", fmt.Sprintf("spacepro-feedback-%s.md", r.ID))
			}
			path, err := writePreview(previewPath, md)
			if err != nil {
				return cli.RuntimeError("FEEDBACK_PREVIEW_WRITE_FAILED", err.Error(), err)
			}

			nextCmd := fmt.Sprintf("spacepro feedback submit --category %s --title %q --summary %q --out %s --yes",
				r.Category, r.Title, r.Summary, path)
			if err := app.RequireConfirm("submit the feedback report to the official PICO feedback channel (pico_feedback.submit)", nextCmd); err != nil {
				return err
			}

			if _, err := app.Runner.LookPath("pico-cli"); err != nil {
				return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
					WithRemediation("Install via `npm install -g @picoxr/pico-cli` and ensure the npm global bin directory is on PATH.")
			}
			out, err := app.Runner.Run(ctx, "pico-cli", SubmitArgs(r)...)
			if err != nil {
				return cli.RuntimeError("FEEDBACK_SUBMIT_FAILED",
					fmt.Sprintf("pico-cli pico_feedback.submit failed: %s", strings.TrimSpace(out.Stderr)), err)
			}

			res := SubmitResult{
				ReportResult: ReportResult{
					Report:        r,
					Markdown:      md,
					ReportPath:    path,
					SubmitCommand: append([]string{"pico-cli"}, SubmitArgs(r)...),
				},
				Sent:   true,
				Stdout: strings.TrimSpace(out.Stdout),
			}
			var parsed any
			if json.Unmarshal([]byte(res.Stdout), &parsed) == nil {
				res.Data = parsed
			}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Feedback Submitted", color)
				cli.PrintKV(w, "Report ID", r.ID)
				cli.PrintKV(w, "Preview", path)
				cli.PrintKV(w, "Result", cli.Badge("SENT", color))
				if res.Stdout != "" {
					fmt.Fprintln(w, app.Redact(res.Stdout))
				}
			})
		},
	}
	bindReportFlags(cmd, &o)
	cli.AnnotateMutating(cmd, true)
	return cmd
}

// writePreview writes the redacted Markdown preview (0644, parent dirs 0755)
// and returns the path actually used.
func writePreview(path, markdown string) (string, error) {
	redacted := cli.RedactString(markdown)
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
	}
	if err := os.WriteFile(path, []byte(redacted), 0o644); err != nil {
		return "", err
	}
	return path, nil
}
