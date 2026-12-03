// Package recipe implements declarative, safety-tiered command sequences
// stored as recipes/*.yaml (or *.json) and executed in-process through the
// same Cobra command tree as the interactive CLI and MCP server.
package recipe

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	spaceprokit "github.com/Boulea7/pico-space-pro-kit"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// SafetyTier is the declared risk level of a recipe step.
type SafetyTier string

const (
	// TierSafe only invokes read-only commands; no confirmation needed.
	TierSafe SafetyTier = "safe"
	// TierModify invokes state-changing commands that do not require --confirm
	// at the command level; recipe runs still gate the whole recipe.
	TierModify SafetyTier = "modify"
	// TierHighRisk invokes high-risk commands that require explicit confirmation.
	TierHighRisk SafetyTier = "high_risk"
)

// Param declares a recipe parameter rendered into step command argv.
type Param struct {
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
	Default     string `yaml:"default,omitempty" json:"default,omitempty"`
	Required    bool   `yaml:"required,omitempty" json:"required,omitempty"`
}

// Step is one declared command invocation inside a recipe. Command is the argv
// after the `spacepro` binary; it may contain {{param}} placeholders.
type Step struct {
	Name    string     `yaml:"name" json:"name"`
	Command []string   `yaml:"command" json:"command"`
	Tier    SafetyTier `yaml:"tier" json:"tier"`
	Expect  string     `yaml:"expect,omitempty" json:"expect,omitempty"`

	// Resolved metadata populated by validation/show/run (not parsed from YAML).
	ResolvedPath    string     `yaml:"-" json:"resolved_path,omitempty"`
	CLITier         SafetyTier `yaml:"-" json:"cli_tier,omitempty"`
	EffectiveTier   SafetyTier `yaml:"-" json:"effective_tier,omitempty"`
	RenderedCommand []string   `yaml:"-" json:"rendered_command,omitempty"`
}

// Recipe is a declarative command sequence.
type Recipe struct {
	ID             string   `yaml:"id" json:"id"`
	Title          string   `yaml:"title" json:"title"`
	Description    string   `yaml:"description,omitempty" json:"description,omitempty"`
	Tags           []string `yaml:"tags,omitempty" json:"tags,omitempty"`
	SourceDoc      string   `yaml:"source_doc,omitempty" json:"source_doc,omitempty"`
	VerifiedAt     string   `yaml:"verified_at,omitempty" json:"verified_at,omitempty"`
	RequiresDevice bool     `yaml:"requires_device,omitempty" json:"requires_device,omitempty"`
	Params         []Param  `yaml:"params,omitempty" json:"params,omitempty"`
	Steps          []Step   `yaml:"steps" json:"steps"`

	// Source is the library file name the recipe was loaded from.
	Source string `yaml:"-" json:"source,omitempty"`
	// MissingParams lists required parameters without values during lenient show.
	MissingParams []string `yaml:"-" json:"missing_params,omitempty"`
}

var (
	recipeIDRe    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	paramNameRe   = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
	placeholderRe = regexp.MustCompile(`{{\s*([a-zA-Z_][a-zA-Z0-9_]*)\s*}}`)
)

// TierRank orders safety tiers for max/confirmation decisions.
func TierRank(t SafetyTier) int {
	switch t {
	case TierHighRisk:
		return 2
	case TierModify:
		return 1
	default:
		return 0
	}
}

// ValidTier reports whether t is one of the supported tiers.
func ValidTier(t SafetyTier) bool {
	return t == TierSafe || t == TierModify || t == TierHighRisk
}

// MaxTier returns the highest tier among the given tiers (safe when empty).
func MaxTier(tiers ...SafetyTier) SafetyTier {
	max := TierSafe
	for _, t := range tiers {
		if TierRank(t) > TierRank(max) {
			max = t
		}
	}
	return max
}

// MaxTierOf returns the highest declared step tier in the recipe.
func (r *Recipe) MaxTierOf() SafetyTier {
	tiers := make([]SafetyTier, 0, len(r.Steps))
	for _, s := range r.Steps {
		tiers = append(tiers, s.Tier)
	}
	return MaxTier(tiers...)
}

// HasTag reports whether the recipe carries the given tag (case-insensitive).
func (r *Recipe) HasTag(tag string) bool {
	want := strings.ToLower(strings.TrimSpace(tag))
	if want == "" {
		return true
	}
	for _, t := range r.Tags {
		if strings.ToLower(strings.TrimSpace(t)) == want {
			return true
		}
	}
	return false
}

// EmbeddedLibrary loads the built-in recipes shipped via go:embed.
func EmbeddedLibrary() ([]*Recipe, error) {
	sub, err := fs.Sub(spaceprokit.RecipeFS, "recipes")
	if err != nil {
		return nil, cli.RuntimeError("RECIPE_LIBRARY_EMBED_FAILED", "Embedded recipe library is unavailable: "+err.Error(), err)
	}
	return LoadLibrary(sub)
}

// LoadLibrary loads every *.yaml/*.yml/*.json recipe from fsys root.
func LoadLibrary(fsys fs.FS) ([]*Recipe, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, cli.RuntimeError("RECIPE_LIBRARY_READ_FAILED", "Failed to read recipe library: "+err.Error(), err)
	}
	recipes := make([]*Recipe, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := strings.ToLower(path.Ext(name))
		if ext != ".yaml" && ext != ".yml" && ext != ".json" {
			continue
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, cli.RuntimeError("RECIPE_FILE_READ_FAILED", fmt.Sprintf("Cannot read recipe %s: %v", name, err), err)
		}
		r, err := ParseRecipe(data, ext, name)
		if err != nil {
			return nil, err
		}
		recipes = append(recipes, r)
	}
	sort.Slice(recipes, func(i, j int) bool { return recipes[i].ID < recipes[j].ID })

	seen := map[string]string{}
	for _, r := range recipes {
		if prev, ok := seen[r.ID]; ok {
			return nil, cli.ValidationError("RECIPE_DUPLICATE_ID",
				fmt.Sprintf("Duplicate recipe id %q in %s and %s.", r.ID, prev, r.Source))
		}
		seen[r.ID] = r.Source
	}
	return recipes, nil
}

// ParseRecipe parses one recipe document and validates its structure.
func ParseRecipe(data []byte, ext, source string) (*Recipe, error) {
	var r Recipe
	switch ext {
	case ".json":
		if err := json.Unmarshal(data, &r); err != nil {
			return nil, cli.ValidationError("RECIPE_PARSE_FAILED", fmt.Sprintf("Invalid JSON recipe %s: %v", source, err))
		}
	default:
		if err := yaml.Unmarshal(data, &r); err != nil {
			return nil, cli.ValidationError("RECIPE_PARSE_FAILED", fmt.Sprintf("Invalid YAML recipe %s: %v", source, err))
		}
	}
	r.Source = source
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return &r, nil
}

// Validate checks the recipe's structural contract.
func (r *Recipe) Validate() error {
	if strings.TrimSpace(r.ID) == "" {
		return cli.ValidationError("RECIPE_INVALID", "Recipe is missing the required `id` field.")
	}
	if !recipeIDRe.MatchString(r.ID) {
		return cli.ValidationError("RECIPE_INVALID_ID",
			fmt.Sprintf("Recipe id %q must match %s (lowercase letters, digits and hyphens).", r.ID, recipeIDRe.String()))
	}
	if strings.TrimSpace(r.Title) == "" {
		return cli.ValidationError("RECIPE_INVALID", fmt.Sprintf("Recipe %q is missing `title`.", r.ID))
	}
	if len(r.Steps) == 0 {
		return cli.ValidationError("RECIPE_NO_STEPS", fmt.Sprintf("Recipe %q must declare at least one step.", r.ID))
	}
	paramNames := map[string]bool{}
	for _, p := range r.Params {
		if !paramNameRe.MatchString(p.Name) {
			return cli.ValidationError("RECIPE_PARAM_INVALID",
				fmt.Sprintf("Recipe %q declares invalid parameter name %q.", r.ID, p.Name))
		}
		if paramNames[p.Name] {
			return cli.ValidationError("RECIPE_PARAM_DUPLICATE",
				fmt.Sprintf("Recipe %q declares parameter %q more than once.", r.ID, p.Name))
		}
		paramNames[p.Name] = true
	}
	for i, step := range r.Steps {
		if len(step.Command) == 0 {
			return cli.ValidationError("RECIPE_STEP_EMPTY",
				fmt.Sprintf("Recipe %q step %d has an empty command.", r.ID, i+1))
		}
		for _, tok := range step.Command {
			if strings.TrimSpace(tok) == "" {
				return cli.ValidationError("RECIPE_STEP_EMPTY",
					fmt.Sprintf("Recipe %q step %d contains an empty command token.", r.ID, i+1))
			}
		}
		if step.Tier == "" {
			step.Tier = TierSafe
			r.Steps[i].Tier = TierSafe
		}
		if !ValidTier(step.Tier) {
			return cli.ValidationError("RECIPE_TIER_INVALID",
				fmt.Sprintf("Recipe %q step %d declares unsupported tier %q (safe | modify | high_risk).", r.ID, i+1, step.Tier))
		}
	}
	return nil
}

// FindRecipe returns the recipe with the given id or a validation error.
func FindRecipe(lib []*Recipe, id string) (*Recipe, error) {
	for _, r := range lib {
		if r.ID == id {
			return r, nil
		}
	}
	ids := make([]string, 0, len(lib))
	for _, r := range lib {
		ids = append(ids, r.ID)
	}
	return nil, cli.ValidationError("RECIPE_NOT_FOUND",
		fmt.Sprintf("No recipe with id %q. Available: %s.", id, strings.Join(ids, ", "))).
		WithRemediation("Run `spacepro recipe list --json` to list recipe ids and tags.").
		WithNextCommands("spacepro recipe list")
}

// ResolveParams builds the parameter value map from defaults and repeated
// --set key=value flags. When strictRequired is true, missing required
// parameters produce a validation error.
func ResolveParams(r *Recipe, sets []string, strictRequired bool) (map[string]string, []string, error) {
	values := map[string]string{}
	declared := map[string]Param{}
	for _, p := range r.Params {
		declared[p.Name] = p
		if p.Default != "" {
			values[p.Name] = p.Default
		}
	}
	for _, set := range sets {
		key, value, ok := strings.Cut(set, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return nil, nil, cli.ValidationError("RECIPE_SET_INVALID",
				fmt.Sprintf("--set expects key=value, got %q.", set)).
				WithRemediation("Repeat --set for each parameter, e.g. --set package=com.example.app.")
		}
		if _, ok := declared[key]; !ok {
			return nil, nil, cli.ValidationError("RECIPE_PARAM_UNKNOWN",
				fmt.Sprintf("Recipe %q has no parameter %q.", r.ID, key)).
				WithNextCommands(fmt.Sprintf("spacepro recipe show %s", r.ID))
		}
		values[key] = value
	}
	var missing []string
	for _, p := range r.Params {
		if p.Required && strings.TrimSpace(values[p.Name]) == "" {
			missing = append(missing, p.Name)
		}
	}
	if strictRequired && len(missing) > 0 {
		flags := make([]string, 0, len(missing))
		for _, name := range missing {
			flags = append(flags, "--set "+name+"=<value>")
		}
		return nil, missing, cli.ValidationError("RECIPE_PARAM_MISSING",
			fmt.Sprintf("Recipe %q requires parameter(s) %s.", r.ID, strings.Join(missing, ", "))).
			WithRemediation(fmt.Sprintf("Supply them on the command line: spacepro recipe run %s %s --dry-run", r.ID, strings.Join(flags, " ")))
	}
	return values, missing, nil
}

// RenderCommand substitutes {{param}} placeholders in every argv token.
func RenderCommand(command []string, values map[string]string) ([]string, error) {
	return renderCommand(command, values, nil, "")
}

// RenderRecipeCommand renders a recipe step for execution with the recipe's
// declared parameter set. A placeholder naming a declared parameter that has
// no resolved value (optional, no default, not supplied via --set) gets an
// actionable RECIPE_PARAM_MISSING with remediation; a name absent from the
// declared params is an authoring error ("undefined parameter").
func RenderRecipeCommand(r *Recipe, command []string, values map[string]string) ([]string, error) {
	declared := make(map[string]bool, len(r.Params))
	for _, p := range r.Params {
		declared[p.Name] = true
	}
	return renderCommand(command, values, declared, r.ID)
}

// RenderCommandLenient substitutes known placeholders and leaves unresolved
// {{name}} tokens untouched (used by `recipe show` without all parameters).
func RenderCommandLenient(command []string, values map[string]string) []string {
	out := make([]string, 0, len(command))
	for _, token := range command {
		out = append(out, placeholderRe.ReplaceAllStringFunc(token, func(match string) string {
			name := placeholderRe.FindStringSubmatch(match)[1]
			if v, ok := values[name]; ok {
				return v
			}
			return match
		}))
	}
	return out
}

func renderCommand(command []string, values map[string]string, declared map[string]bool, recipeID string) ([]string, error) {
	out := make([]string, 0, len(command))
	for _, token := range command {
		rendered, err := renderToken(token, values, declared, recipeID)
		if err != nil {
			return nil, err
		}
		out = append(out, rendered)
	}
	return out, nil
}

func renderToken(token string, values map[string]string, declared map[string]bool, recipeID string) (string, error) {
	var renderErr error
	rendered := placeholderRe.ReplaceAllStringFunc(token, func(match string) string {
		name := placeholderRe.FindStringSubmatch(match)[1]
		value, ok := values[name]
		if !ok {
			if declared[name] {
				renderErr = cli.ValidationError("RECIPE_PARAM_MISSING",
					fmt.Sprintf("Recipe %q references declared parameter %q without a value: it is optional, has no default, and was not supplied with --set.", recipeID, name)).
					WithRemediation(fmt.Sprintf("Pass --set %s=<value> to `spacepro recipe run %s`, or set a default for parameter %q in the recipe params.", name, recipeID, name)).
					WithNextCommands(fmt.Sprintf("spacepro recipe run %s --set %s=<value>", recipeID, name))
			} else {
				renderErr = cli.ValidationError("RECIPE_PARAM_MISSING",
					fmt.Sprintf("Recipe command references undefined parameter %q.", name)).
					WithRemediation("Declare the parameter in the recipe `params` list or correct the {{...}} placeholder name.")
			}
			return match
		}
		return value
	})
	if renderErr != nil {
		return "", renderErr
	}
	return rendered, nil
}

// ResolveStepCommand resolves a recipe step's command path in the live Cobra
// tree. Template tokens in flag-value positions are handled by Cobra's flag
// stripping; the returned command is the resolved leaf/group.
func ResolveStepCommand(root *cobra.Command, command []string) (*cobra.Command, string) {
	if root == nil || len(command) == 0 {
		return nil, ""
	}
	cmd, _, err := root.Find(append([]string(nil), command...))
	if err != nil || cmd == nil {
		return nil, ""
	}
	path := cli.CommandName(cmd)
	if path == "" || path == root.Name() {
		return nil, ""
	}
	return cmd, path
}

// isRunnableLeaf reports whether cmd is a concrete handler that can emit an
// Envelope when executed by the recipe executor. Command groups (help-only,
// including cli.NewGroupCommand whose GroupRunE prints help) and commands
// without any Run handler are not valid recipe targets. AnnotateNoMCP leaves
// such as `mcp tools` stay allowed because their RunE still emits an Envelope.
func isRunnableLeaf(cmd *cobra.Command) bool {
	if cmd == nil {
		return false
	}
	if cli.IsGroup(cmd) {
		return false
	}
	return cmd.RunE != nil || cmd.Run != nil
}

// TierOfCommand reads the safety annotation of a resolved command.
func TierOfCommand(cmd *cobra.Command) SafetyTier {
	if cmd == nil || cmd.Annotations == nil {
		return TierSafe
	}
	if t := SafetyTier(cmd.Annotations[cli.AnnotationSafetyTier]); ValidTier(t) {
		return t
	}
	if cli.IsMutating(cmd) {
		if cli.RequiresConfirm(cmd) {
			return TierHighRisk
		}
		return TierModify
	}
	return TierSafe
}

// ValidateAgainstRoot verifies every step references a registered command and
// that the declared tier is not lower than the command's own safety annotation
// (a recipe must never downgrade a mutating command's risk).
func (r *Recipe) ValidateAgainstRoot(root *cobra.Command) error {
	for i, step := range r.Steps {
		cmd, path := ResolveStepCommand(root, step.Command)
		if cmd == nil {
			return cli.ValidationError("RECIPE_COMMAND_UNKNOWN",
				fmt.Sprintf("Recipe %q step %d references an unregistered command: %s.",
					r.ID, i+1, strings.Join(step.Command, " "))).
				WithRemediation("Recipe steps must reference existing `spacepro` subcommands; run `spacepro schema --json` for the command list.")
		}
		if !isRunnableLeaf(cmd) {
			return cli.ValidationError("RECIPE_STEP_NOT_RUNNABLE",
				fmt.Sprintf("Recipe %q step %d resolves to %q, which is a command group or has no runnable handler; recipe steps must target a leaf command that emits a JSON Envelope.",
					r.ID, i+1, path)).
				WithRemediation("Point the step at a concrete subcommand; run `spacepro schema --json` or `spacepro mcp tools` to list runnable command paths. Groups only print help.").
				WithNextCommands("spacepro schema --json")
		}
		cliTier := TierOfCommand(cmd)
		if TierRank(step.Tier) < TierRank(cliTier) {
			return cli.ValidationError("RECIPE_TIER_MISMATCH",
				fmt.Sprintf("Recipe %q step %d (%s) declares tier %q but the registered command is tier %q.",
					r.ID, i+1, path, step.Tier, cliTier)).
				WithRemediation("Raise the recipe step tier to at least the command's annotated safety tier.")
		}
	}
	return nil
}
