package recipe

import (
	"context"
	"fmt"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// maxRecipeNestingDepth bounds concurrently active `recipe run` invocations in
// one in-process execution chain. The outermost `recipe run` counts as depth 1.
// Each nested step builds a fresh Cobra tree, so an authored cycle or an overly
// long chain would otherwise recurse until stack exhaustion.
const maxRecipeNestingDepth = 16

// recipeRunState tracks the active recipe ids along a nested `recipe run`
// chain. It is carried through context.Context: runRecipe derives a state
// context and passes it to the Executor, and NewCobraExecutor propagates that
// context onto the fresh step Cobra tree, where the nested runRecipe reads it
// back via cmd.Context().
type recipeRunState struct {
	ids []string
}

type recipeRunContextKey struct{}

func recipeRunStateFromContext(ctx context.Context) *recipeRunState {
	state, _ := ctx.Value(recipeRunContextKey{}).(*recipeRunState)
	return state
}

// enterRecipeRun registers id as the active recipe for the current run chain
// and returns a context carrying the extended state for downstream step
// executors. A repeated id is a deterministic RECIPE_CYCLE error; exceeding
// maxRecipeNestingDepth is a deterministic RECIPE_DEPTH_EXCEEDED error. Both
// are validation failures (exit 2) raised before the plan is built or any step
// executes.
func enterRecipeRun(ctx context.Context, id string) (context.Context, error) {
	state := recipeRunStateFromContext(ctx)
	if state == nil {
		state = &recipeRunState{}
	}
	chain := append(append([]string{}, state.ids...), id)

	for _, active := range state.ids {
		if active == id {
			return ctx, cli.ValidationError("RECIPE_CYCLE",
				fmt.Sprintf("Recipe %q contains a nested `recipe run` cycle: %s.", id, strings.Join(chain, " -> "))).
				WithRemediation("Remove the nested `recipe run` step that closes the cycle, or split the workflow into acyclic recipes.").
				WithNextCommands(fmt.Sprintf("spacepro recipe show %s", id))
		}
	}
	if len(state.ids) >= maxRecipeNestingDepth {
		return ctx, cli.ValidationError("RECIPE_DEPTH_EXCEEDED",
			fmt.Sprintf("Recipe nesting depth exceeds the limit of %d active recipe runs (chain: %s).",
				maxRecipeNestingDepth, strings.Join(chain, " -> "))).
			WithRemediation("Flatten the nested recipe chain into a single recipe or reduce the number of nested `recipe run` steps.")
	}

	next := &recipeRunState{ids: chain}
	return context.WithValue(ctx, recipeRunContextKey{}, next), nil
}
