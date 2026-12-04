package docssearch

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Hooks allows injecting a custom Markdown source in tests.
type Hooks struct {
	Source Source
}

// RegisterDocsCommands attaches the `spacepro docs` command group.
func RegisterDocsCommands(root *cobra.Command, app *cli.App) {
	RegisterDocsCommandsWithHooks(root, app, Hooks{})
}

// RegisterDocsCommandsWithHooks attaches the `spacepro docs` group with injected hooks.
func RegisterDocsCommandsWithHooks(root *cobra.Command, app *cli.App, hooks Hooks) {
	docsCmd := docsGroup(root)

	var limit int
	var scope string

	searchCmd := &cobra.Command{
		Use:     "search <query>",
		Short:   "Search bundled docs and skills Markdown offline",
		Long:    "Case-insensitive AND search over whitespace-separated query terms. Hits are ranked by term frequency, exact-phrase and heading matches. Each hit includes the file, the enclosing Markdown heading path, the line number and a snippet.",
		Example: "  spacepro docs search \"UsbFfs reverse\" --limit 10 --json\n  spacepro docs search recipe --scope skills",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if limit < 1 || limit > MaxLimit {
				return cli.ValidationError("DOCS_LIMIT_INVALID",
					fmt.Sprintf("--limit must be between 1 and %d (got %d).", MaxLimit, limit))
			}
			src := hooks.Source
			if src == nil {
				src = DefaultSource()
			}
			result, err := Search(src, args[0], Options{Limit: limit, Scope: scope})
			if err != nil {
				return err
			}
			return app.WriteResult(cmd, nil, result, nil)
		},
	}
	searchCmd.Flags().IntVar(&limit, "limit", DefaultLimit, "Maximum number of hits to return (1..200)")
	searchCmd.Flags().StringVar(&scope, "scope", ScopeAll, "Corpus scope: all | docs | skills")
	cli.AnnotateReadOnly(searchCmd)

	docsCmd.AddCommand(searchCmd)
}

// docsGroup returns the shared `spacepro docs` group, creating it on first use.
// Several packages attach leaves to this group, so registration must not add a
// second top-level `docs` command.
func docsGroup(root *cobra.Command) *cobra.Command {
	for _, c := range root.Commands() {
		if c.Name() == "docs" {
			return c
		}
	}
	g := cli.NewGroupCommand("docs", "Documentation tools: offline search and Markdown checks", "Documentation tools for people and agents: offline full-text search over the bundled docs/ and skills/ Markdown, and read-only Markdown link, anchor and code-fence checks.")
	root.AddCommand(g)
	return g
}
