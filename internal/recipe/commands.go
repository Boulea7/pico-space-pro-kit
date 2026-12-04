package recipe

import (
	"fmt"
	"io/fs"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Hooks injects the recipe library source and/or step executor for tests and
// alternate distributions. Production wiring supplies BuildRoot so steps run
// through the real Cobra tree.
type Hooks struct {
	// RecipeFS overrides the embedded recipes/*.yaml library.
	RecipeFS fs.FS
	// Executor overrides in-process step execution (used by unit tests).
	Executor Executor
	// BuildRoot builds the real command tree for the default Cobra executor.
	BuildRoot RootBuilder
}

// RegisterRecipeCommands attaches the `spacepro recipe` group.
func RegisterRecipeCommands(root *cobra.Command, app *cli.App) {
	RegisterRecipeCommandsWithHooks(root, app, Hooks{})
}

// RegisterRecipeCommandsWithHooks attaches the `spacepro recipe` group with hooks.
func RegisterRecipeCommandsWithHooks(root *cobra.Command, app *cli.App, hooks Hooks) {
	recipeCmd := cli.NewGroupCommand(
		"recipe",
		"Declarative, safety-tiered command sequences from recipes/*.yaml",
		"List, inspect and run built-in recipes. A recipe only references registered spacepro subcommands "+
			"(argv arrays, never shell strings). Each step carries a safety tier; recipes containing modify or "+
			"high_risk steps follow the standard confirmation layering, and `--dry-run` prints the resolved plan.",
	)

	var listTag string
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List built-in recipes with step counts and maximum safety tier",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			library, err := loadLibrary(hooks)
			if err != nil {
				return err
			}
			tag := strings.ToLower(strings.TrimSpace(listTag))
			summaries := make([]RecipeSummary, 0, len(library))
			for _, r := range library {
				if tag != "" && !r.HasTag(tag) {
					continue
				}
				summaries = append(summaries, NewSummary(r))
			}
			result := ListResult{Count: len(summaries), Tag: listTag, Recipes: summaries}
			return app.WriteResult(cmd, nil, &result, nil)
		},
	}
	listCmd.Flags().StringVar(&listTag, "tag", "", "Filter recipes by tag (case-insensitive)")
	cli.AnnotateReadOnly(listCmd)

	var showSets []string
	showCmd := &cobra.Command{
		Use:     "show <id>",
		Short:   "Show a recipe's steps, parameters and resolved safety tiers without executing it",
		Example: "  spacepro recipe show device-health-check --json\n  spacepro recipe show apk-delivery-verify --set package=com.example.app --set apk=./app.apk",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			library, err := loadLibrary(hooks)
			if err != nil {
				return err
			}
			r, err := FindRecipe(library, args[0])
			if err != nil {
				return err
			}
			if err := r.ValidateAgainstRoot(root); err != nil {
				return err
			}
			values, missing, err := ResolveParams(r, showSets, false)
			if err != nil {
				return err
			}
			r.MissingParams = missing
			for i := range r.Steps {
				step := &r.Steps[i]
				resolvedCmd, path := ResolveStepCommand(root, step.Command)
				step.ResolvedPath = path
				step.CLITier = TierOfCommand(resolvedCmd)
				step.EffectiveTier = MaxTier(step.Tier, step.CLITier)
				if len(showSets) > 0 {
					step.RenderedCommand = RenderCommandLenient(step.Command, values)
				}
			}
			return app.WriteResult(cmd, nil, r, nil)
		},
	}
	showCmd.Flags().StringArrayVar(&showSets, "set", nil, "Set a recipe parameter as key=value (repeatable; renders concrete commands)")
	cli.AnnotateReadOnly(showCmd)

	var runSets []string
	runCmd := &cobra.Command{
		Use:     "run <id>",
		Short:   "Run a recipe's steps in order through the same Cobra handlers",
		Long:    "Loads recipes/*.yaml (embedded in the binary), renders parameters, validates every step against the registered command tree, prints the plan with --dry-run, enforces confirmation for recipes containing modify/high_risk steps, and executes each step in-process with a captured --json envelope. A failing step stops the recipe and propagates the step's deterministic exit code.",
		Example: "  spacepro recipe run device-health-check --dry-run --json\n  spacepro recipe run wireless-status-patrol --json\n  spacepro recipe run apk-delivery-verify --set package=com.example.app --set apk=./app.apk --confirm",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRecipe(cmd, app, root, hooks, args[0], runSets)
		},
	}
	runCmd.Flags().StringArrayVar(&runSets, "set", nil, "Set a recipe parameter as key=value (repeatable)")
	// The run entry point can orchestrate write-tier recipes, so it is exposed
	// only in MCP --allow-write mode and gains dry_run/confirm schema props.
	// The actual confirmation gate is dynamic per recipe max tier.
	cli.AnnotateMutating(runCmd, true)

	recipeCmd.AddCommand(listCmd, showCmd, runCmd)
	root.AddCommand(recipeCmd)
}

func loadLibrary(hooks Hooks) ([]*Recipe, error) {
	if hooks.RecipeFS != nil {
		return LoadLibrary(hooks.RecipeFS)
	}
	return EmbeddedLibrary()
}

func runRecipe(cmd *cobra.Command, app *cli.App, root *cobra.Command, hooks Hooks, id string, sets []string) error {
	ctx := cmd.Context()

	library, err := loadLibrary(hooks)
	if err != nil {
		return err
	}
	r, err := FindRecipe(library, id)
	if err != nil {
		return err
	}
	// Join the recursion budget carried by an outer recipe run (if any). This
	// rejects cycles and bounds nested `recipe run` chains before planning.
	ctx, err = enterRecipeRun(ctx, r.ID)
	if err != nil {
		return err
	}
	if err := r.ValidateAgainstRoot(root); err != nil {
		return err
	}
	values, _, err := ResolveParams(r, sets, true)
	if err != nil {
		return err
	}

	// Resolve and render the full plan before any confirmation or execution.
	steps := make([]StepResult, 0, len(r.Steps))
	maxTier := TierSafe
	for i, step := range r.Steps {
		argv, renderErr := RenderRecipeCommand(r, step.Command, values)
		if renderErr != nil {
			return renderErr
		}
		resolvedCmd, path := ResolveStepCommand(root, step.Command)
		cliTier := TierOfCommand(resolvedCmd)
		effective := MaxTier(step.Tier, cliTier)
		if TierRank(effective) > TierRank(maxTier) {
			maxTier = effective
		}
		steps = append(steps, StepResult{
			Index:         i + 1,
			Name:          step.Name,
			Command:       argv,
			CommandLine:   "spacepro " + strings.Join(argv, " "),
			Tier:          step.Tier,
			EffectiveTier: effective,
			CommandPath:   path,
			Status:        "planned",
		})
	}

	result := &RunResult{
		RecipeID:        r.ID,
		Title:           r.Title,
		DryRun:          app.Options.DryRun,
		MaxTier:         maxTier,
		PlannedCommands: make([]string, 0, len(steps)),
		Steps:           steps,
	}
	for _, step := range steps {
		result.PlannedCommands = append(result.PlannedCommands, step.CommandLine)
	}

	// Dry run never touches the runner or executes a step.
	if app.Options.DryRun {
		return app.WriteResult(cmd, nil, result, nil)
	}

	// Confirmation layering: only recipes with modify/high_risk steps gate.
	approved := app.Confirmed()
	if TierRank(maxTier) > TierRank(TierSafe) {
		action := fmt.Sprintf("run recipe %q (%d step(s), maximum safety tier %s)", r.ID, len(r.Steps), maxTier)
		nextCmd := fmt.Sprintf("spacepro recipe run %s --confirm", r.ID)
		if err := app.RequireConfirm(action, nextCmd); err != nil {
			return err
		}
		result.Confirmed = true
		// The gate passed (flag or TTY answer); let isolated step trees skip
		// their own non-interactive confirmation guard via --confirm.
		approved = true
	}

	executor := hooks.Executor
	if executor == nil {
		if hooks.BuildRoot == nil {
			return cli.RuntimeError("RECIPE_EXECUTOR_UNAVAILABLE",
				"Recipe runner has no Cobra root builder or injected executor.", nil)
		}
		executor = NewCobraExecutor(hooks.BuildRoot, app.Runner, app.Getenv, app.Version)
	}

	var device *cli.DeviceInfo
	for i := range result.Steps {
		step := &result.Steps[i]
		argv := append([]string{}, step.Command...)
		// Propagate the selected device and approval to the isolated step tree.
		if serial := app.DeviceSerial(); serial != "" {
			argv = append(argv, "--device", serial)
		}
		if approved {
			argv = append(argv, "--confirm")
		}

		env, code, execErr := executor(ctx, argv)
		if execErr != nil {
			step.Status = "failed"
			step.ExitCode = cli.ExitRuntime
			failErr := cli.RuntimeError("RECIPE_STEP_EXECUTION_FAILED",
				fmt.Sprintf("Step %d (%s) could not be executed in-process: %v", step.Index, step.CommandPath, execErr), execErr)
			return app.WriteFailedResult(cmd, device, result, failErr, nil)
		}

		step.ExitCode = code
		if env != nil && env.Device != nil {
			device = env.Device
			result.Device = device
		}
		if env != nil && env.Error != nil {
			step.Error = env.Error
		}
		if env == nil || !env.OK {
			step.Status = "failed"
			stepErr := stepCLIError(step, env, code)
			return app.WriteFailedResult(cmd, device, result, stepErr, nil)
		}

		step.Status = "ok"
		if app.Format() == "ndjson" {
			_ = app.WriteNDJSON(map[string]any{
				"event":  "recipe_step",
				"recipe": r.ID,
				"step":   step,
			})
		}
	}

	result.Completed = true
	return app.WriteResult(cmd, device, result, nil)
}

// stepCLIError converts a captured step envelope failure into a CLIError that
// preserves the step's deterministic exit code and stable machine code.
func stepCLIError(step *StepResult, env *Envelope, code int) *cli.CLIError {
	if env != nil && env.Error != nil {
		ce := cli.NewError(code, env.Error.Code, env.Error.Message)
		ce.Detail.Category = env.Error.Category
		ce.Detail.Retryable = env.Error.Retryable
		ce.Detail.RequiresUserAction = env.Error.RequiresUserAction
		ce.Detail.Remediation = env.Error.Remediation
		ce.Detail.NextCommands = env.Error.NextCommands
		return ce
	}
	return cli.NewError(code, "RECIPE_STEP_FAILED",
		fmt.Sprintf("Recipe step %d (%s) failed with exit code %d.", step.Index, step.CommandPath, code))
}
