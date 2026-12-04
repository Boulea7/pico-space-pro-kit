package repo

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/repoaudit"
)

// RedactResult is the JSON/NDJSON payload for `spacepro redact --json`.
// In the default human/pipe mode the command writes raw redacted text to
// stdout instead of an Envelope so it can be used as a shell filter.
type RedactResult struct {
	Source      string `json:"source"` // stdin | --text | <file>
	InputBytes  int    `json:"input_bytes"`
	OutputBytes int    `json:"output_bytes"`
	Rules       int    `json:"rules"`
	Output      string `json:"output"`
}

func newRedactCmd(app *cli.App) *cobra.Command {
	var text string

	cmd := &cobra.Command{
		Use:   "redact [FILE|-]",
		Short: "Stream-redact serials, private IPs, tokens, keys, Wi-Fi secrets, paths, emails and phones",
		Long: "Streaming stdin/file -> stdout filter using the same extended rule set as " +
			"`spacepro repo audit`. In default mode output is plain redacted text suitable for " +
			"pipes; pass --json for an Envelope containing the redacted document. Use --text to " +
			"redact an inline string (handy for MCP callers whose stdin is empty).",
		Example: `  cat device-log.txt | spacepro redact
  spacepro redact ./notes.log > ./notes.redacted.log
  # Adjacent quoted fragments concatenate in the shell; the assembled value matches the rules.
  spacepro redact --text "serial=PB3110""QAFAKE001" --json`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// --text takes precedence and keeps the command usable from MCP
			// (the MCP call App has an empty stdin reader).
			if strings.TrimSpace(text) != "" {
				out := repoaudit.RedactText(text)
				if app.IsJSON() {
					res := RedactResult{
						Source:      "--text",
						InputBytes:  len(text),
						OutputBytes: len(out),
						Rules:       len(repoaudit.DefaultRules()),
						Output:      out,
					}
					return app.WriteResult(cmd, nil, res, nil)
				}
				// Human/pipe mode: behave like the stdin/FILE filter and write
				// the redacted inline text directly (no Envelope, no struct JSON).
				_, err := fmt.Fprintln(app.Out, out)
				return err
			}

			var in io.Reader = app.In
			source := "stdin"
			if len(args) == 1 && args[0] != "-" {
				f, err := os.Open(args[0])
				if err != nil {
					return cli.ValidationError(
						"REDACT_FILE_NOT_FOUND",
						fmt.Sprintf("Cannot open redact input file %q: %v", args[0], err),
					).WithRemediation("Pass an existing file path, '-' for stdin, or pipe content into `spacepro redact`.")
				}
				defer f.Close()
				in = f
				source = args[0]
			}

			if app.IsJSON() {
				raw, err := io.ReadAll(in)
				if err != nil {
					return cli.RuntimeError("REDACT_READ_FAILED", err.Error(), err)
				}
				out := repoaudit.RedactText(string(raw))
				res := RedactResult{
					Source:      source,
					InputBytes:  len(raw),
					OutputBytes: len(out),
					Rules:       len(repoaudit.DefaultRules()),
					Output:      out,
				}
				return app.WriteResult(cmd, nil, res, nil)
			}

			// Raw streaming filter path: never wrap in an Envelope.
			if err := repoaudit.StreamRedact(in, app.Out); err != nil {
				return cli.RuntimeError("REDACT_STREAM_FAILED", err.Error(), err)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&text, "text", "", "Redact this inline string instead of reading stdin/FILE")
	cli.AnnotateReadOnly(cmd)
	return cmd
}
