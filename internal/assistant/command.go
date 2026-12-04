package assistant

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// CatalogResult is the payload for `assistant catalog` (mounted as
// `spacepro xr assistant catalog` by the B-zone xr tree).
type CatalogResult struct {
	Package    string         `json:"package"`
	Total      int            `json:"total"`
	Matched    int            `json:"matched"`
	TierCounts map[string]int `json:"tier_counts"`
	Entries    []CatalogEntry `json:"entries"`
	Source     string         `json:"source"`
}

// IntentResult is the payload for `assistant intents`.
type IntentResult struct {
	Query   string   `json:"query"`
	Count   int      `json:"count"`
	Intents []Intent `json:"intents"`
	Note    string   `json:"note,omitempty"`
}

// ObserveResult is the payload for `assistant observe` (vui.observe).
type ObserveResult struct {
	DryRun   bool           `json:"dry_run,omitempty"`
	Function string         `json:"function"`
	Params   map[string]any `json:"params"`
	Command  []string       `json:"command"`
	Stdout   string         `json:"stdout,omitempty"`
	Output   any            `json:"output,omitempty"`
}

// NewAssistantGroup builds the `assistant` command group. B-zone mounts it
// under `xr` (path `xr assistant`) from internal/xr/xr.go; A-zone may instead
// call RegisterAssistantCommands on the root during main.go integration.
func NewAssistantGroup(app *cli.App) *cobra.Command {
	group := cli.NewGroupCommand(
		"assistant",
		"PICO Assistant/VUI and on-device AI Kernel read-only directory, intent map and ViewTree observe probe",
		"Static 104-function com.pico.assistant catalog from the real-device App Functions export, bilingual keyword/shortcut intent matching, and the read-only vui.observe probe.",
	)
	group.AddCommand(newCatalogCmd(app), newIntentsCmd(app), newObserveCmd(app))
	return group
}

// RegisterAssistantCommands attaches the top-level `assistant` group to root.
// Zone A owns cmd/spacepro/main.go; the handoff is docs/iterate/contracts/B-T52.md.
// The B worktree already mounts the same group under `xr` via xr.go, so A
// should not register both mounts in the integrated tree.
func RegisterAssistantCommands(root *cobra.Command, app *cli.App) {
	root.AddCommand(NewAssistantGroup(app))
}

func newCatalogCmd(app *cli.App) *cobra.Command {
	var query, tier string
	var enabledOnly bool
	cmd := &cobra.Command{
		Use:   "catalog",
		Short: "Query the static 104-function com.pico.assistant App Function directory",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if tier != "" && tier != "all" && tier != "safe" && tier != "modify" && tier != "high_risk" {
				return cli.ValidationError("INVALID_TIER", fmt.Sprintf("--tier must be all|safe|modify|high_risk (got %q).", tier))
			}
			matched := QueryCatalog(AssistantCatalog, CatalogFilter{Query: query, Tier: tier, EnabledOnly: enabledOnly})
			res := CatalogResult{
				Package:    "com.pico.assistant",
				Total:      len(AssistantCatalog),
				Matched:    len(matched),
				TierCounts: CatalogStats(AssistantCatalog),
				Entries:    matched,
				Source:     "docs/APP_FUNCTIONS_CATALOG.md (real-device export, PICO OS 6.3.0)",
			}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Assistant App Functions (104)", color)
				cli.PrintKV(w, "Total / Matched", fmt.Sprintf("%d / %d", res.Total, res.Matched))
				cli.PrintKV(w, "Tier counts", fmt.Sprintf("safe=%d modify=%d high_risk=%d",
					res.TierCounts["safe"], res.TierCounts["modify"], res.TierCounts["high_risk"]))
				rows := make([][]string, 0, len(matched))
				for _, e := range matched {
					rows = append(rows, []string{e.Tier, e.Name, strings.Join(e.Required, ","), strings.Join(e.Optional, ",")})
				}
				cli.PrintTable(w, []string{"TIER", "FUNCTION", "REQUIRED", "OPTIONAL"}, rows)
			})
		},
	}
	cmd.Flags().StringVar(&query, "query", "", "Substring filter on function or parameter names")
	cmd.Flags().StringVar(&tier, "tier", "all", "Safety tier filter: all | safe | modify | high_risk")
	cmd.Flags().BoolVar(&enabledOnly, "enabled-only", false, "Only functions enabledByDefault=Y")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newIntentsCmd(app *cli.App) *cobra.Command {
	var query string
	cmd := &cobra.Command{
		Use:   "intents",
		Short: "Match bilingual voice/shortcut phrases to catalog App Functions (keyword recognition contract)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			matched := MatchIntents(query)
			res := IntentResult{
				Query: query, Count: len(matched), Intents: matched,
				Note: "Substring phrase matching is the offline recognition contract; live VAD/keyword spotting on the headset is 真机待验.",
			}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Assistant Voice / Shortcut Intents", color)
				cli.PrintKV(w, "Query", emptyOr(query, "(all)"))
				cli.PrintKV(w, "Matches", strconvI(len(matched)))
				rows := make([][]string, 0, len(matched))
				for _, in := range matched {
					rows = append(rows, []string{in.Keyword, strings.Join(in.Phrases, " / "), in.Function, in.Tier})
				}
				cli.PrintTable(w, []string{"KEYWORD", "PHRASES (ZH/EN)", "FUNCTION", "TIER"}, rows)
				cli.PrintHint(w, res.Note, color)
			})
		},
	}
	cmd.Flags().StringVar(&query, "query", "", "Voice phrase or keyword to match (empty lists the map)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newObserveCmd(app *cli.App) *cobra.Command {
	var taskID, windowID, extraJSON string
	cmd := &cobra.Command{
		Use:   "observe --task-id ID --window-id ID",
		Short: "Read a frozen window ViewTree via the read-only vui.observe App Function (pico-cli)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if strings.TrimSpace(taskID) == "" || strings.TrimSpace(windowID) == "" {
				return cli.ValidationError("OBSERVE_PARAMS_REQUIRED", "--task-id and --window-id are required for vui.observe.")
			}
			params := map[string]any{"task_id": taskID, "window_id": windowID}
			if strings.TrimSpace(extraJSON) != "" {
				var extra any
				if err := json.Unmarshal([]byte(extraJSON), &extra); err != nil {
					return cli.ValidationError("INVALID_EXTRA_JSON", "--extra must be valid JSON.")
				}
				params["extra"] = extra
			}
			pb, _ := json.Marshal(params)
			args := []string{"app-function", "execute", "--function", "vui.observe", "--format", "json", "--params", string(pb)}
			if serial := app.DeviceSerial(); serial != "" {
				args = append(args, "--device", serial)
			}
			res := ObserveResult{Function: "vui.observe", Params: params, Command: append([]string{"pico-cli"}, args...)}
			if app.Options.DryRun {
				res.DryRun = true
				return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "VUI Observe Plan (Dry Run)", color)
					cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
				})
			}
			if _, err := app.Runner.LookPath("pico-cli"); err != nil {
				return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
					WithRemediation("Install via `npm install -g @picoxr/pico-cli`.")
			}
			out, err := app.Runner.Run(ctx, "pico-cli", args...)
			if err != nil {
				return cli.RuntimeError("VUI_OBSERVE_FAILED", fmt.Sprintf("pico-cli vui.observe failed: %s", strings.TrimSpace(out.Stderr)), err)
			}
			res.Stdout = strings.TrimSpace(out.Stdout)
			var parsed any
			if json.Unmarshal([]byte(res.Stdout), &parsed) == nil {
				res.Output = parsed
			}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "VUI ViewTree Observe", color)
				cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
				if res.Stdout != "" {
					fmt.Fprintln(w, app.Redact(res.Stdout))
				}
			})
		},
	}
	cmd.Flags().StringVar(&taskID, "task-id", "", "VUI multi-step task id (required)")
	cmd.Flags().StringVar(&windowID, "window-id", "", "Frozen window id (required)")
	cmd.Flags().StringVar(&extraJSON, "extra", "", "Optional JSON extra parameters")
	_ = cmd.MarkFlagRequired("task-id")
	_ = cmd.MarkFlagRequired("window-id")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func emptyOr(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

func strconvI(n int) string {
	return fmt.Sprintf("%d", n)
}
