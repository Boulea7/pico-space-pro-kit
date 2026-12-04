package repo

import (
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// checkTool probes PATH for a host tool and records the planned gate command.
func checkTool(runner cli.CommandRunner, name, command string, required bool) ToolCheck {
	path, err := runner.LookPath(name)
	tc := ToolCheck{
		Name:     name,
		Found:    err == nil,
		Required: required,
		Command:  command,
	}
	if err == nil {
		tc.Path = path
	}
	return tc
}
