// Package repo implements the public-repository zero-leak gate commands:
// `spacepro repo audit` (file/line rule scan), `spacepro repo ship` (read-only
// shipping plan), and the top-level `spacepro redact` streaming filter.
package repo

import (
	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// RegisterRepoCommands attaches the `spacepro repo` group and the top-level
// `spacepro redact` filter to the root command.
func RegisterRepoCommands(root *cobra.Command, app *cli.App) {
	repoCmd := cli.NewGroupCommand(
		"repo",
		"Public-repository zero-leak audit and safe shipping plan",
		"Gate public commits on the same secret-pattern set as the Envelope redactor: "+
			"scan the working tree or the staged index for serials, private IPs, tokens, keys, "+
			"Wi-Fi credentials, local paths, emails and phone numbers, and preview the ship plan.",
	)

	repoCmd.AddCommand(
		newAuditCmd(app),
		newShipCmd(app),
	)

	root.AddCommand(repoCmd)
	root.AddCommand(newRedactCmd(app))
}
