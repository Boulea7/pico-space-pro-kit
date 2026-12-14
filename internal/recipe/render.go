package recipe

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// RecipeSummary is the compact list entry.
type RecipeSummary struct {
	ID             string     `json:"id"`
	Title          string     `json:"title"`
	Description    string     `json:"description,omitempty"`
	Tags           []string   `json:"tags,omitempty"`
	Steps          int        `json:"steps"`
	MaxTier        SafetyTier `json:"max_tier"`
	RequiresDevice bool       `json:"requires_device"`
	Params         []Param    `json:"params,omitempty"`
	Source         string     `json:"source,omitempty"`
}

// ListResult is the payload of `spacepro recipe list`.
type ListResult struct {
	Count   int             `json:"count"`
	Tag     string          `json:"tag,omitempty"`
	Recipes []RecipeSummary `json:"recipes"`
}

// NewSummary projects a Recipe into a ListResult entry.
func NewSummary(r *Recipe) RecipeSummary {
	return RecipeSummary{
		ID:             r.ID,
		Title:          r.Title,
		Description:    r.Description,
		Tags:           r.Tags,
		Steps:          len(r.Steps),
		MaxTier:        r.MaxTierOf(),
		RequiresDevice: r.RequiresDevice,
		Params:         r.Params,
		Source:         r.Source,
	}
}

// StepResult records the planned or executed state of one recipe step.
type StepResult struct {
	Index         int              `json:"index"`
	Name          string           `json:"name"`
	Command       []string         `json:"command"`
	CommandLine   string           `json:"command_line"`
	Tier          SafetyTier       `json:"tier"`
	EffectiveTier SafetyTier       `json:"effective_tier"`
	CommandPath   string           `json:"command_path,omitempty"`
	Status        string           `json:"status"` // planned | ok | failed
	ExitCode      int              `json:"exit_code,omitempty"`
	Error         *cli.ErrorDetail `json:"error,omitempty"`
}

// RunResult is the payload of `spacepro recipe run`.
type RunResult struct {
	RecipeID        string          `json:"recipe_id"`
	Title           string          `json:"title"`
	DryRun          bool            `json:"dry_run"`
	Confirmed       bool            `json:"confirmed,omitempty"`
	MaxTier         SafetyTier      `json:"max_tier"`
	Completed       bool            `json:"completed"`
	PlannedCommands []string        `json:"planned_commands"`
	Steps           []StepResult    `json:"steps"`
	Device          *cli.DeviceInfo `json:"device,omitempty"`
}

// RenderHuman renders `recipe list` for a human TTY.
func (r *ListResult) RenderHuman(w io.Writer, color bool) {
	title := fmt.Sprintf("Recipes (%d)", r.Count)
	if r.Tag != "" {
		title += " — tag: " + r.Tag
	}
	cli.PrintHeader(w, title, color)
	rows := make([][]string, 0, len(r.Recipes))
	for _, rc := range r.Recipes {
		rows = append(rows, []string{
			rc.ID,
			string(rc.MaxTier),
			strconv.Itoa(rc.Steps),
			strings.Join(rc.Tags, ","),
			rc.Title,
		})
	}
	cli.PrintTable(w, []string{"ID", "MAX TIER", "STEPS", "TAGS", "TITLE"}, rows)
	cli.PrintHint(w, "`spacepro recipe show <id>` inspects steps; `spacepro recipe run <id> --dry-run` previews the plan.", color)
}

// RenderHuman renders `recipe show` for a human TTY.
func (r *Recipe) RenderHuman(w io.Writer, color bool) {
	cli.PrintHeader(w, "Recipe: "+r.Title, color)
	cli.PrintKV(w, "ID", r.ID)
	if r.Description != "" {
		cli.PrintKV(w, "Description", strings.Join(strings.Fields(r.Description), " "))
	}
	if len(r.Tags) > 0 {
		cli.PrintKV(w, "Tags", strings.Join(r.Tags, ", "))
	}
	cli.PrintKV(w, "Requires device", strconv.FormatBool(r.RequiresDevice))
	if r.SourceDoc != "" {
		cli.PrintKV(w, "Source doc", r.SourceDoc)
	}
	if r.VerifiedAt != "" {
		cli.PrintKV(w, "Verified at", r.VerifiedAt)
	}
	if len(r.Params) > 0 {
		cli.PrintKV(w, "Parameters", "")
		for _, p := range r.Params {
			required := "optional"
			if p.Required {
				required = "required"
			}
			def := ""
			if p.Default != "" {
				def = fmt.Sprintf(" (default %q)", p.Default)
			}
			fmt.Fprintf(w, "    --set %s=<%s> [%s]%s — %s\n", p.Name, p.Name, required, def, p.Description)
		}
	}
	if len(r.MissingParams) > 0 {
		cli.PrintWarning(w, "Missing required --set values: "+strings.Join(r.MissingParams, ", "), color)
	}
	fmt.Fprintln(w)
	for i, step := range r.Steps {
		tier := step.EffectiveTier
		if tier == "" {
			tier = step.Tier
		}
		fmt.Fprintf(w, "%d. %s  [%s]\n", i+1, step.Name, tier)
		command := step.Command
		if len(step.RenderedCommand) > 0 {
			command = step.RenderedCommand
		}
		fmt.Fprintf(w, "    $ spacepro %s\n", strings.Join(command, " "))
		if step.ResolvedPath != "" {
			cli.PrintKV(w, "Resolved command", step.ResolvedPath)
		}
		if step.Expect != "" {
			fmt.Fprintf(w, "    expect: %s\n", step.Expect)
		}
	}
	cli.PrintHint(w, fmt.Sprintf("Preview without side effects: spacepro recipe run %s --dry-run", r.ID), color)
}

// RenderHuman renders `recipe run` plan/result for a human TTY.
func (r *RunResult) RenderHuman(w io.Writer, color bool) {
	if r.DryRun {
		cli.PrintHeader(w, "Recipe plan (dry run): "+r.Title, color)
		cli.PrintKV(w, "Recipe ID", r.RecipeID)
		cli.PrintKV(w, "Maximum tier", string(r.MaxTier))
		for _, step := range r.Steps {
			fmt.Fprintf(w, "  %s %d. %s [%s]\n",
				cli.Badge("PLAN", color), step.Index, step.Name, step.EffectiveTier)
			fmt.Fprintf(w, "      spacepro %s\n", strings.Join(step.Command, " "))
		}
		cli.PrintWarning(w, "Dry run: no recipe step was executed.", color)
		if TierRank(r.MaxTier) > TierRank(TierSafe) {
			cli.PrintHint(w, "Review the plan, then re-run with --confirm (or -y) to execute modify/high_risk steps.", color)
		} else {
			cli.PrintHint(w, "All steps are read-only; re-run without --dry-run to execute.", color)
		}
		return
	}

	cli.PrintHeader(w, "Recipe run: "+r.Title, color)
	for _, step := range r.Steps {
		fmt.Fprintf(w, "  %s %d. %s [%s]  %s\n",
			cli.Badge(step.Status, color), step.Index, step.Name, step.EffectiveTier, step.CommandLine)
		if step.Error != nil {
			fmt.Fprintf(w, "      %s: %s\n", step.Error.Code, step.Error.Message)
		}
	}
	if r.Completed {
		fmt.Fprintf(w, "\nRecipe %s completed: %d/%d step(s) succeeded.\n",
			r.RecipeID, len(r.Steps), len(r.Steps))
	}
}
