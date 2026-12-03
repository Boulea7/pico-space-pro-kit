package schema

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// FlagSpec describes a CLI flag in machine-readable form.
type FlagSpec struct {
	Name      string `json:"name"`
	Shorthand string `json:"shorthand,omitempty"`
	Type      string `json:"type"`
	Default   string `json:"default,omitempty"`
	Usage     string `json:"usage"`
	Global    bool   `json:"global,omitempty"`
	Required  bool   `json:"required,omitempty"`
}

// CommandSpec describes a runnable leaf subcommand for `spacepro schema` and `spacepro mcp serve`.
type CommandSpec struct {
	Path            string         `json:"path"`
	MCPToolName     string         `json:"mcp_tool_name"`
	Use             string         `json:"use"`
	Short           string         `json:"short"`
	Long            string         `json:"long,omitempty"`
	Access          string         `json:"access"` // read | write
	Mutating        bool           `json:"mutating"`
	RequiresConfirm bool           `json:"requires_confirm"`
	SafetyTier      string         `json:"safety_tier"`
	MCPExposed      bool           `json:"mcp_exposed"`
	TakesArgs       bool           `json:"takes_args"`
	MCPTimeoutSec   int            `json:"mcp_timeout_sec,omitempty"`
	Flags           []FlagSpec     `json:"flags"`
	InputSchema     map[string]any `json:"input_schema"`
}

// ExitCodeSpec documents a deterministic CLI exit code (0..6).
type ExitCodeSpec struct {
	Code        int    `json:"code"`
	Category    string `json:"category"`
	Description string `json:"description"`
}

// Document is the complete machine-readable CLI schema emitted by `spacepro schema`.
type Document struct {
	SchemaVersion string         `json:"schema_version"`
	CLIVersion    string         `json:"cli_version"`
	Binary        string         `json:"binary"`
	ExitCodes     []ExitCodeSpec `json:"exit_codes"`
	GlobalFlags   []FlagSpec     `json:"global_flags"`
	Commands      []CommandSpec  `json:"commands"`
}

// ToolNameForPath converts a subcommand path like "wireless probe-settings" to "spacepro_wireless_probe_settings".
func ToolNameForPath(path string) string {
	norm := strings.TrimSpace(path)
	norm = strings.ReplaceAll(norm, " ", "_")
	norm = strings.ReplaceAll(norm, "-", "_")
	return "spacepro_" + norm
}

// StandardExitCodes returns the canonical 0..6 exit code table.
func StandardExitCodes() []ExitCodeSpec {
	return []ExitCodeSpec{
		{Code: cli.ExitOK, Category: "ok", Description: "Success"},
		{Code: cli.ExitRuntime, Category: cli.CategoryRuntime, Description: "General runtime or subprocess failure"},
		{Code: cli.ExitValidation, Category: cli.CategoryValidation, Description: "Invalid arguments, flags, or input validation error"},
		{Code: cli.ExitOffline, Category: cli.CategoryOffline, Description: "Headset offline, ADB/network unreachable, or dependency missing"},
		{Code: cli.ExitAuthOrConfirm, Category: cli.CategoryAuthConfirm, Description: "Device authorization or explicit --confirm/--yes required"},
		{Code: cli.ExitConflict, Category: cli.CategoryConflict, Description: "Mutual-exclusion conflict (e.g. PDC vs PICO Connect, dual VPN, OBS lock)"},
		{Code: cli.ExitLockedRetail, Category: cli.CategoryLockedRetail, Description: "Restricted on locked retail build (ro.boot.flash.locked=1 / ro.debuggable=0)"},
	}
}

// BuildDocument introspects the live Cobra command tree and builds a schema Document.
// If filterPath is non-empty, only commands equal to or prefixed by filterPath are returned.
func BuildDocument(root *cobra.Command, filterPath string) (*Document, error) {
	globalFlags := collectFlags(root.PersistentFlags(), true)
	var commands []CommandSpec

	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		if c.Hidden || c.Name() == "help" || c.Name() == "completion" {
			return
		}
		if c != root && !cli.IsGroup(c) && (c.RunE != nil || c.Run != nil) {
			path := cli.CommandName(c)
			if matchesFilter(path, filterPath) {
				commands = append(commands, buildCommandSpec(c, path))
			}
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(root)

	sort.Slice(commands, func(i, j int) bool {
		return commands[i].Path < commands[j].Path
	})

	if filterPath != "" && len(commands) == 0 {
		return nil, cli.ValidationError(
			"SCHEMA_SUBCOMMAND_NOT_FOUND",
			fmt.Sprintf("No spacepro subcommand matched %q.", filterPath),
		).WithRemediation("Run `spacepro schema --json` to list all registered subcommands.")
	}

	return &Document{
		SchemaVersion: cli.SchemaVersion,
		CLIVersion:    root.Version,
		Binary:        root.Name(),
		ExitCodes:     StandardExitCodes(),
		GlobalFlags:   globalFlags,
		Commands:      commands,
	}, nil
}

func matchesFilter(path, filter string) bool {
	f := strings.TrimSpace(strings.ToLower(filter))
	if f == "" {
		return true
	}
	p := strings.ToLower(path)
	return p == f || strings.HasPrefix(p, f+" ")
}

// useDeclaresPositionalArgs reports whether a Cobra Use string declares
// positional arguments. Placeholder tokens that belong to a flag value
// (e.g. the "<local.yaml>" in "stage --profile <local.yaml>") are ignored;
// only bare placeholders outside a flag's value position count as positionals.
func useDeclaresPositionalArgs(use string) bool {
	tokens := strings.Fields(use)
	for i := 1; i < len(tokens); i++ { // skip the command name token
		tok := tokens[i]
		if strings.HasPrefix(tok, "-") {
			// Inline value placeholder: "--profile=<local.yaml>".
			if eq := strings.IndexByte(tok, '='); eq >= 0 && isPlaceholderToken(tok[eq+1:]) {
				continue
			}
			// A separate placeholder immediately after a flag is its value.
			if i+1 < len(tokens) && isPlaceholderToken(tokens[i+1]) {
				i++
			}
			continue
		}
		if isPlaceholderToken(tok) {
			return true
		}
	}
	return false
}

func isPlaceholderToken(tok string) bool {
	return strings.HasPrefix(tok, "<") || strings.HasPrefix(tok, "[")
}

// flagIsRequired reports whether Cobra's MarkFlagRequired annotation marks f required.
func flagIsRequired(f *pflag.Flag) bool {
	if f.Annotations == nil {
		return false
	}
	for _, v := range f.Annotations[cobra.BashCompOneRequiredFlag] {
		if v == "true" {
			return true
		}
	}
	return false
}

func buildCommandSpec(c *cobra.Command, path string) CommandSpec {
	mutating := cli.IsMutating(c)
	reqConfirm := cli.RequiresConfirm(c)
	access := "read"
	tier := "safe"
	if mutating {
		access = "write"
		tier = "modify"
		if reqConfirm {
			tier = "high_risk"
		}
	}
	if c.Annotations != nil && c.Annotations[cli.AnnotationSafetyTier] != "" {
		tier = c.Annotations[cli.AnnotationSafetyTier]
	}
	mcpTimeoutSec := 0
	if raw := strings.TrimSpace(c.Annotations[cli.AnnotationMCPTimeout]); raw != "" {
		if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
			mcpTimeoutSec = secs
		}
	}

	localFlags := collectFlags(c.Flags(), false)
	// Also include intermediate group persistent flags (e.g. `--url` on captions/netdeck/gazedrop)
	// while excluding root global flags already modeled on Document.GlobalFlags / MCP envelope.
	rootFlagNames := map[string]bool{}
	if r := c.Root(); r != nil {
		r.PersistentFlags().VisitAll(func(f *pflag.Flag) {
			rootFlagNames[f.Name] = true
		})
	}
	seenFlag := map[string]bool{}
	for _, f := range localFlags {
		seenFlag[f.Name] = true
	}
	for p := c.Parent(); p != nil && p != c.Root(); p = p.Parent() {
		for _, pf := range collectFlags(p.PersistentFlags(), false) {
			if !rootFlagNames[pf.Name] && !seenFlag[pf.Name] {
				seenFlag[pf.Name] = true
				localFlags = append(localFlags, pf)
			}
		}
	}
	takesArgs := useDeclaresPositionalArgs(c.Use)

	props := map[string]any{
		"device": map[string]any{
			"type":        "string",
			"description": "Optional ADB device serial or host:port",
		},
	}
	if mutating {
		props["dry_run"] = map[string]any{
			"type":        "boolean",
			"description": "Preview planned operations without mutating state",
		}
		props["confirm"] = map[string]any{
			"type":        "boolean",
			"description": "Explicitly confirm mutating or high-risk operations",
		}
	}
	if takesArgs {
		props["args"] = map[string]any{
			"type":        "array",
			"items":       map[string]any{"type": "string"},
			"description": "Positional arguments matching command usage: " + c.Use,
		}
	}
	var required []string
	for _, f := range localFlags {
		props[f.Name] = flagToJSONSchema(f)
		if f.Required {
			required = append(required, f.Name)
		}
	}

	inputSchema := map[string]any{
		"type":                 "object",
		"properties":           props,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		inputSchema["required"] = required
	}

	return CommandSpec{
		Path:            path,
		MCPToolName:     ToolNameForPath(path),
		Use:             c.Use,
		Short:           c.Short,
		Long:            c.Long,
		Access:          access,
		Mutating:        mutating,
		RequiresConfirm: reqConfirm,
		SafetyTier:      tier,
		MCPExposed:      cli.IsMCPExposed(c),
		TakesArgs:       takesArgs,
		MCPTimeoutSec:   mcpTimeoutSec,
		Flags:           localFlags,
		InputSchema:     inputSchema,
	}
}

func collectFlags(fs *pflag.FlagSet, global bool) []FlagSpec {
	var out []FlagSpec
	if fs == nil {
		return out
	}
	fs.VisitAll(func(f *pflag.Flag) {
		if f.Hidden || f.Name == "help" || f.Name == "version" {
			return
		}
		out = append(out, FlagSpec{
			Name:      f.Name,
			Shorthand: f.Shorthand,
			Type:      f.Value.Type(),
			Default:   f.DefValue,
			Usage:     f.Usage,
			Global:    global,
			Required:  flagIsRequired(f),
		})
	})
	return out
}

func flagToJSONSchema(f FlagSpec) map[string]any {
	schemaType := "string"
	switch f.Type {
	case "bool":
		schemaType = "boolean"
	case "int", "int32", "int64", "uint", "uint32", "uint64":
		schemaType = "integer"
	case "float32", "float64":
		schemaType = "number"
	case "stringSlice", "stringArray":
		return map[string]any{
			"type":        "array",
			"items":       map[string]any{"type": "string"},
			"description": f.Usage,
		}
	}
	return map[string]any{
		"type":        schemaType,
		"description": f.Usage,
	}
}

// RegisterSchemaCommands attaches `spacepro schema` and `spacepro skill export` to root.
func RegisterSchemaCommands(root *cobra.Command, app *cli.App) {
	schemaCmd := &cobra.Command{
		Use:   "schema [subcommand...]",
		Short: "Inspect machine-readable CLI schema, flags, safety tiers, and exit codes (0..6)",
		RunE: func(cmd *cobra.Command, args []string) error {
			filter := strings.Join(args, " ")
			doc, err := BuildDocument(root, filter)
			if err != nil {
				return err
			}
			return app.WriteResult(cmd, nil, doc, func(w io.Writer, color bool) {
				cli.PrintHeader(w, fmt.Sprintf("spacepro Schema v%s (%d commands)", doc.SchemaVersion, len(doc.Commands)), color)
				rows := make([][]string, 0, len(doc.Commands))
				for _, c := range doc.Commands {
					rows = append(rows, []string{c.Path, c.Access, c.SafetyTier, c.MCPToolName, c.Short})
				}
				cli.PrintTable(w, []string{"COMMAND", "ACCESS", "TIER", "MCP TOOL", "DESCRIPTION"}, rows)
				cli.PrintHint(w, "Pass `--json` for full JSON Schema input definitions and exit code table.", color)
			})
		},
	}
	cli.AnnotateReadOnly(schemaCmd)
	cli.AnnotateNoMCP(schemaCmd)
	root.AddCommand(schemaCmd)

	root.AddCommand(newSkillCmd(root, app))
}
