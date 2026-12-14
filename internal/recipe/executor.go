package recipe

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Envelope is the subset of cli.Envelope captured from an in-process step run.
type Envelope struct {
	OK      bool             `json:"ok"`
	Command string           `json:"command"`
	Device  *cli.DeviceInfo  `json:"device,omitempty"`
	Error   *cli.ErrorDetail `json:"error,omitempty"`
	Data    json.RawMessage  `json:"data,omitempty"`
}

// Executor runs one rendered step argv through the CLI tree and returns the
// captured JSON envelope plus the process exit code cli.Execute reported.
type Executor func(ctx context.Context, argv []string) (*Envelope, int, error)

// RootBuilder builds a fresh Cobra command tree bound to a fresh App. This is
// the same isolation pattern used by the MCP server's tools/call handler.
type RootBuilder func(app *cli.App) *cobra.Command

// NewCobraExecutor executes recipe steps in-process: each step gets a fresh App
// with captured stdout/stderr and a fresh root built by build, forces --json,
// and parses the single Envelope the step handler emits. The shared runner is
// injected so production uses OSRunner and tests use FakeRunner.
func NewCobraExecutor(build RootBuilder, runner cli.CommandRunner, getenv func(string) string, version string) Executor {
	return func(ctx context.Context, argv []string) (*Envelope, int, error) {
		var stdout, stderr bytes.Buffer
		envGetenv := getenv
		if envGetenv == nil {
			envGetenv = func(string) string { return "" }
		}
		child := &cli.App{
			Runner:      runner,
			In:          strings.NewReader(""),
			Out:         &stdout,
			ErrOut:      &stderr,
			Getenv:      envGetenv,
			IsStdinTTY:  func() bool { return false },
			IsStdoutTTY: func() bool { return false },
			Version:     version,
		}
		if child.Runner == nil {
			child.Runner = cli.OSRunner{}
		}

		root := build(child)
		stepArgv := append(append([]string{}, argv...), "--json")
		root.SetArgs(stepArgv)
		root.SetContext(ctx)
		code := cli.Execute(root, child)

		text := bytes.TrimSpace(stdout.Bytes())
		if len(text) == 0 {
			return nil, code, fmt.Errorf("step %q produced no JSON envelope (stderr: %s)",
				strings.Join(argv, " "), strings.TrimSpace(stderr.String()))
		}
		var env Envelope
		if err := json.Unmarshal(text, &env); err != nil {
			return nil, code, fmt.Errorf("parse step envelope for %q: %w", strings.Join(argv, " "), err)
		}
		return &env, code, nil
	}
}
