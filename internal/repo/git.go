package repo

import (
	"context"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// gitConfig reads a single git config key (e.g. user.name) pinned to repoDir.
// A missing key or non-zero exit yields an empty string rather than an error:
// the ship planner reports identity as unknown and adds a blocker.
func gitConfig(ctx context.Context, runner cli.CommandRunner, repoDir, key string) string {
	res, err := runner.Run(ctx, "git", "-C", repoDir, "config", key)
	if err != nil {
		return ""
	}
	if res.ExitCode != 0 {
		return ""
	}
	return strings.TrimSpace(res.Stdout)
}
