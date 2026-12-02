package xr

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// AppFunctionEntry represents one classified PICO OS 6 App Function.
type AppFunctionEntry struct {
	Name        string `json:"name"`
	Package     string `json:"package,omitempty"`
	Tier        string `json:"tier"` // safe | modify | high_risk
	Description string `json:"description,omitempty"`
	Guarded     bool   `json:"guarded"`
}

// AppFunctionListResult is the structured payload for `spacepro xr app-function list`.
type AppFunctionListResult struct {
	Total       int                `json:"total"`
	Matched     int                `json:"matched"`
	TierCounts  map[string]int     `json:"tier_counts"`
	Functions   []AppFunctionEntry `json:"functions"`
	Source      string             `json:"source"` // pico-cli
}

// AppFunctionRunResult is the structured payload for `spacepro xr app-function run`.
type AppFunctionRunResult struct {
	Function string   `json:"function"`
	Tier     string   `json:"tier"`
	DryRun   bool     `json:"dry_run,omitempty"`
	Command  []string `json:"command"`
	Output   any      `json:"output,omitempty"`
	Warning  string   `json:"warning,omitempty"`
}

// ClassifyAppFunctionTier maps any of PICO OS 6's 294 App Functions into safe / modify / high_risk.
func ClassifyAppFunctionTier(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return "modify"
	}

	// Hard-guarded high-risk / destructive / session-interrupting operations (docs/APP_FUNCTIONS_CATALOG.md).
	highRiskExact := map[string]bool{
		"system_control.power_off":                 true,
		"system_control.reboot":                    true,
		"system_update.start_system_update":        true,
		"system_control.delete_spatial_cloud_data": true,
		"system_control.uninstall_app":             true,
		"file_manager.deleteitem":                  true,
		"file_manager.emptytrash":                  true,
		"pico_browser.clear_browsing_data":         true,
		"pico_feedback.submit":                     true,
		"pico_store.buy":                           true,
		"pico_store.download":                      true,
		"pico_store.install":                       true,
		"pico_connect.stop_streaming":              true,
		"system_control.close_all_application":     true,
	}
	if highRiskExact[n] {
		return "high_risk"
	}
	for _, prefix := range []string{
		"pico_browser.delete_history_by_",
		"pico_browser.delete_bookmarks_by_",
	} {
		if strings.HasPrefix(n, prefix) {
			return "high_risk"
		}
	}

	// Read-only queries & non-destructive inspection.
	if n == "vui.observe" || n == "system status" || n == "system_control.open_about_device" ||
		strings.Contains(n, ".query_") || strings.Contains(n, ".check_") || strings.HasPrefix(n, "query_") {
		return "safe"
	}

	return "modify"
}

func newAppFunctionCmd(app *cli.App) *cobra.Command {
	afCmd := cli.NewGroupCommand(
		"app-function",
		"Safe-tiered wrapper over @picoxr/pico-cli's 294 PICO OS 6 App Functions",
		"",
	)

	afCmd.AddCommand(
		newAppFunctionListCmd(app),
		newAppFunctionRunCmd(app),
	)
	return afCmd
}

func newAppFunctionListCmd(app *cli.App) *cobra.Command {
	var (
		pkgFilter  string
		tierFilter string
		query      string
	)
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List PICO OS 6 App Functions classified by automation safety tier (safe / modify / high_risk)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if tierFilter != "all" && tierFilter != "safe" && tierFilter != "modify" && tierFilter != "high_risk" {
				return cli.ValidationError("INVALID_TIER", fmt.Sprintf("Invalid --tier %q (expected all|safe|modify|high_risk).", tierFilter))
			}
			if _, err := app.Runner.LookPath("pico-cli"); err != nil {
				return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
					WithRemediation("Install via `npm install -g @picoxr/pico-cli`.")
			}

			args := []string{"app-function", "list", "--format", "json"}
			if serial := app.DeviceSerial(); serial != "" {
				args = append(args, "--device", serial)
			}
			res, err := app.Runner.Run(ctx, "pico-cli", args...)
			if err != nil {
				return cli.RuntimeError("PICO_CLI_LIST_FAILED", fmt.Sprintf("pico-cli app-function list failed: %s", strings.TrimSpace(res.Stderr)), err)
			}

			allEntries := parseAppFunctionListJSON(res.Stdout)
			tierCounts := map[string]int{"safe": 0, "modify": 0, "high_risk": 0}
			matched := make([]AppFunctionEntry, 0, len(allEntries))

			qLow := strings.ToLower(strings.TrimSpace(query))
			pLow := strings.ToLower(strings.TrimSpace(pkgFilter))

			for _, e := range allEntries {
				tierCounts[e.Tier]++
				if tierFilter != "all" && e.Tier != tierFilter {
					continue
				}
				if pLow != "" && !strings.Contains(strings.ToLower(e.Package), pLow) {
					continue
				}
				if qLow != "" && !strings.Contains(strings.ToLower(e.Name), qLow) && !strings.Contains(strings.ToLower(e.Description), qLow) {
					continue
				}
				matched = append(matched, e)
			}

			out := AppFunctionListResult{
				Total:      len(allEntries),
				Matched:    len(matched),
				TierCounts: tierCounts,
				Functions:  matched,
				Source:     "pico-cli",
			}

			return app.WriteResult(cmd, nil, out, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO OS 6 App Functions (Safe-Tiered)", color)
				cli.PrintKV(w, "Total / Matched", fmt.Sprintf("%d / %d (safe=%d, modify=%d, high_risk=%d)",
					out.Total, out.Matched, out.TierCounts["safe"], out.TierCounts["modify"], out.TierCounts["high_risk"]))
				rows := make([][]string, 0, min(len(out.Functions), 40))
				for i, fn := range out.Functions {
					if i >= 40 {
						break
					}
					badge := "OK"
					if fn.Tier == "modify" {
						badge = "WARN"
					} else if fn.Tier == "high_risk" {
						badge = "FAIL"
					}
					rows = append(rows, []string{cli.Badge(badge, color), fn.Tier, fn.Package, fn.Name})
				}
				cli.PrintTable(w, []string{"GUARD", "TIER", "PACKAGE", "FUNCTION"}, rows)
				if len(out.Functions) > 40 {
					cli.PrintHint(w, fmt.Sprintf("Showing first 40 of %d functions; use --query, --package, --tier, or --json for full list.", len(out.Functions)), color)
				}
			})
		},
	}

	cmd.Flags().StringVar(&pkgFilter, "package", "", "Filter by Android package name (e.g. com.picoxr.worldspace)")
	cmd.Flags().StringVar(&tierFilter, "tier", "all", "Filter by safety tier: all | safe | modify | high_risk")
	cmd.Flags().StringVar(&query, "query", "", "Filter by function name or description substring")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newAppFunctionRunCmd(app *cli.App) *cobra.Command {
	var (
		paramsJSON string
		pkgName    string
	)
	cmd := &cobra.Command{
		Use:   "run <function-name>",
		Short: "Invoke a PICO OS 6 App Function with safety-tier guardrails",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			fnName := strings.TrimSpace(args[0])
			if fnName == "" {
				return cli.ValidationError("EMPTY_FUNCTION", "Function name cannot be empty.")
			}
			if paramsJSON != "" {
				var tmp any
				if err := json.Unmarshal([]byte(paramsJSON), &tmp); err != nil {
					return cli.ValidationError("INVALID_PARAMS_JSON", fmt.Sprintf("--params must be valid JSON: %v", err))
				}
			}

			tier := ClassifyAppFunctionTier(fnName)

			// Hard safety rule: never stop PICO Connect automatically!
			if strings.EqualFold(fnName, "pico_connect.stop_streaming") {
				return cli.ConflictError(
					"PICO_CONNECT_STOP_BLOCKED",
					"Refusing to execute pico_connect.stop_streaming: stopping PICO Connect severs the user's active desktop session.",
					"Disconnect from inside the headset UI manually if you truly want to end PICO Connect streaming.",
				)
			}

			picoArgs := buildPicoAppFunctionArgs(fnName, pkgName, paramsJSON, app.DeviceSerial())
			fullCmd := append([]string{"pico-cli"}, picoArgs...)

			var warning string
			if tier == "modify" {
				warning = "State-modifying App Function: may shift foreground focus or media playback."
			} else if tier == "high_risk" {
				warning = "High-risk / irreversible App Function: explicit --confirm required."
			}

			if app.Options.DryRun {
				res := AppFunctionRunResult{
					Function: fnName,
					Tier:     tier,
					DryRun:   true,
					Command:  fullCmd,
					Warning:  warning,
				}
				return renderAppFunctionRun(cmd, app, res)
			}

			if tier == "high_risk" {
				nextCmd := fmt.Sprintf("spacepro xr app-function run %s --confirm", fnName)
				if err := app.RequireConfirm(fmt.Sprintf("execute high-risk App Function %q", fnName), nextCmd); err != nil {
					return err
				}
			}

			if _, err := app.Runner.LookPath("pico-cli"); err != nil {
				return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
					WithRemediation("Install via `npm install -g @picoxr/pico-cli`.")
			}

			runRes, err := app.Runner.Run(ctx, "pico-cli", picoArgs...)
			if err != nil {
				return cli.RuntimeError("APP_FUNCTION_EXEC_FAILED", fmt.Sprintf("pico-cli app-function failed: %s", strings.TrimSpace(runRes.Stderr)), err)
			}

			var parsedOut any = strings.TrimSpace(runRes.Stdout)
			var js any
			if json.Unmarshal([]byte(runRes.Stdout), &js) == nil {
				parsedOut = js
			}

			res := AppFunctionRunResult{
				Function: fnName,
				Tier:     tier,
				Command:  fullCmd,
				Output:   parsedOut,
				Warning:  warning,
			}
			return renderAppFunctionRun(cmd, app, res)
		},
	}

	cmd.Flags().StringVar(&paramsJSON, "params", "", "JSON object of function parameters")
	cmd.Flags().StringVar(&pkgName, "package", "", "Optional target package name for disambiguation")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func buildPicoAppFunctionArgs(fnName, pkgName, paramsJSON, serial string) []string {
	// Support high-level pico-cli shortcuts like "system status" or "view recenter" as well as raw schema names.
	var args []string
	switch strings.ToLower(strings.TrimSpace(fnName)) {
	case "system.status", "system status":
		args = []string{"app-function", "system", "status", "--format", "json"}
	case "view.recenter", "view recenter":
		args = []string{"app-function", "view", "recenter", "--format", "json"}
	default:
		args = []string{"app-function", "execute", "--function", fnName, "--format", "json"}
		if pkgName != "" {
			args = append(args, "--package", pkgName)
		}
		if paramsJSON != "" {
			args = append(args, "--params", paramsJSON)
		}
	}
	if serial != "" {
		args = append(args, "--device", serial)
	}
	return args
}

func renderAppFunctionRun(cmd *cobra.Command, app *cli.App, res AppFunctionRunResult) error {
	return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
		title := "App Function Executed"
		if res.DryRun {
			title = "App Function Plan (Dry Run)"
		}
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "Function", res.Function)
		cli.PrintKV(w, "Safety Tier", res.Tier)
		cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
		if res.Warning != "" {
			cli.PrintWarning(w, res.Warning, color)
		}
		if res.Output != nil {
			fmt.Fprintf(w, "\n%v\n", res.Output)
		}
	})
}

func parseAppFunctionListJSON(raw string) []AppFunctionEntry {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []AppFunctionEntry{}
	}

	var entries []AppFunctionEntry
	// Format A: array of objects
	var arr []map[string]any
	if err := json.Unmarshal([]byte(raw), &arr); err == nil {
		for _, obj := range arr {
			if e, ok := extractEntry(obj); ok {
				entries = append(entries, e)
			}
		}
		return entries
	}

	// Format B: wrapper object { "functions": [...] } or { "data": [...] } or { "packages": [...] }
	var wrapper map[string]any
	if err := json.Unmarshal([]byte(raw), &wrapper); err == nil {
		for _, key := range []string{"functions", "data", "items", "appFunctions"} {
			if list, ok := wrapper[key].([]any); ok {
				for _, item := range list {
					if obj, ok := item.(map[string]any); ok {
						if e, ok := extractEntry(obj); ok {
							entries = append(entries, e)
						}
					}
				}
			}
		}
		if pkgs, ok := wrapper["packages"].([]any); ok {
			for _, p := range pkgs {
				pObj, ok := p.(map[string]any)
				if !ok {
					continue
				}
				pkgName, _ := pObj["packageName"].(string)
				if pkgName == "" {
					pkgName, _ = pObj["package"].(string)
				}
				if fns, ok := pObj["functions"].([]any); ok {
					for _, f := range fns {
						if fObj, ok := f.(map[string]any); ok {
							if e, ok := extractEntry(fObj); ok {
								if e.Package == "" {
									e.Package = pkgName
								}
								entries = append(entries, e)
							}
						}
					}
				}
			}
		}
	}
	return entries
}

func extractEntry(obj map[string]any) (AppFunctionEntry, bool) {
	name := firstString(obj, "schemaName", "name", "id", "functionName")
	if name == "" {
		return AppFunctionEntry{}, false
	}
	pkg := firstString(obj, "packageName", "package")
	desc := firstString(obj, "description", "summary")
	tier := ClassifyAppFunctionTier(name)
	return AppFunctionEntry{
		Name:        name,
		Package:     pkg,
		Tier:        tier,
		Description: desc,
		Guarded:     tier == "high_risk",
	}, true
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
