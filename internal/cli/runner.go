package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// CmdResult holds captured output and exit status from a subprocess invocation.
type CmdResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// CommandRunner abstracts subprocess execution so all CLI modules are 100% testable offline.
type CommandRunner interface {
	Run(ctx context.Context, name string, args ...string) (CmdResult, error)
	RunWithEnv(ctx context.Context, env []string, name string, args ...string) (CmdResult, error)
	LookPath(file string) (string, error)
}

// StreamingRunner is an optional CommandRunner capability for long-running
// stages whose output should be teed to a live log file and/or the user's
// terminal while the process runs. Implementations deliver stdout/stderr
// chunks to the supplied writers; the returned CmdResult carries the exit
// code (output itself is owned by the writers' buffers).
type StreamingRunner interface {
	RunWithEnvStream(ctx context.Context, env []string, stdout, stderr io.Writer, name string, args ...string) (CmdResult, error)
}

// InteractiveRunner runs subprocesses attached directly to user streams (e.g., ssh, tailcat-shell).
type InteractiveRunner interface {
	RunAttached(ctx context.Context, stdin io.Reader, stdout, stderr io.Writer, name string, args ...string) error
}

// OSRunner is the production CommandRunner and InteractiveRunner backed by os/exec.
type OSRunner struct{}

func (OSRunner) Run(ctx context.Context, name string, args ...string) (CmdResult, error) {
	return (OSRunner{}).RunWithEnv(ctx, nil, name, args...)
}

func (OSRunner) RunWithEnv(ctx context.Context, env []string, name string, args ...string) (CmdResult, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	res := CmdResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			res.ExitCode = ee.ExitCode()
		} else {
			res.ExitCode = 1
		}
	}
	return res, err
}

func (OSRunner) LookPath(file string) (string, error) {
	return exec.LookPath(file)
}

// RunWithEnvStream executes the command with stdout/stderr streamed directly
// to the provided writers (typically io.MultiWriter of a capture buffer, the
// build log and the human terminal). Exit status is reported in CmdResult.
func (OSRunner) RunWithEnvStream(ctx context.Context, env []string, stdout, stderr io.Writer, name string, args ...string) (CmdResult, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	err := cmd.Run()
	res := CmdResult{}
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			res.ExitCode = ee.ExitCode()
		} else {
			res.ExitCode = 1
		}
	}
	return res, err
}

func (OSRunner) RunAttached(ctx context.Context, stdin io.Reader, stdout, stderr io.Writer, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd.Run()
}

// RecordedCall records a single invocation captured by FakeRunner.
type RecordedCall struct {
	Name string
	Args []string
	Env  []string
}

func (c RecordedCall) CommandLine() string {
	if len(c.Args) == 0 {
		return c.Name
	}
	return c.Name + " " + strings.Join(c.Args, " ")
}

type fakeRule struct {
	match func(name string, args []string) bool
	res   CmdResult
	err   error
}

// FakeRunner is a thread-safe mock CommandRunner and InteractiveRunner for offline unit tests.
type FakeRunner struct {
	mu              sync.Mutex
	Binaries        map[string]string
	Handler         func(ctx context.Context, env []string, name string, args ...string) (CmdResult, error)
	AttachedHandler func(ctx context.Context, stdin io.Reader, stdout, stderr io.Writer, name string, args ...string) error
	rules           []fakeRule
	calls           []RecordedCall
}

// NewFakeRunner returns a FakeRunner with common binaries ("adb", "pico-cli", "ssh") available by default.
func NewFakeRunner() *FakeRunner {
	return &FakeRunner{
		Binaries: map[string]string{
			"adb":      "/usr/local/bin/adb",
			"pico-cli": "/usr/local/bin/pico-cli",
			"ssh":      "/usr/bin/ssh",
		},
	}
}

// StubExact matches a command whose full "name arg1 arg2..." equals cmdline.
func (f *FakeRunner) StubExact(cmdline string, res CmdResult, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rules = append(f.rules, fakeRule{
		match: func(name string, args []string) bool {
			full := name
			if len(args) > 0 {
				full += " " + strings.Join(args, " ")
			}
			return full == cmdline
		},
		res: res,
		err: err,
	})
}

// StubContains matches a command whose full "name arg1 arg2..." contains substr.
func (f *FakeRunner) StubContains(substr string, res CmdResult, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rules = append(f.rules, fakeRule{
		match: func(name string, args []string) bool {
			full := name
			if len(args) > 0 {
				full += " " + strings.Join(args, " ")
			}
			return strings.Contains(full, substr)
		},
		res: res,
		err: err,
	})
}

// Calls returns a snapshot of all recorded invocations.
func (f *FakeRunner) Calls() []RecordedCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]RecordedCall, len(f.calls))
	copy(out, f.calls)
	return out
}

func (f *FakeRunner) Run(ctx context.Context, name string, args ...string) (CmdResult, error) {
	return f.RunWithEnv(ctx, nil, name, args...)
}

func (f *FakeRunner) RunWithEnv(ctx context.Context, env []string, name string, args ...string) (CmdResult, error) {
	f.mu.Lock()
	argsCopy := append([]string(nil), args...)
	envCopy := append([]string(nil), env...)
	f.calls = append(f.calls, RecordedCall{Name: name, Args: argsCopy, Env: envCopy})
	handler := f.Handler
	rules := append([]fakeRule(nil), f.rules...)
	f.mu.Unlock()

	if handler != nil {
		return handler(ctx, envCopy, name, argsCopy...)
	}
	for _, r := range rules {
		if r.match(name, argsCopy) {
			return r.res, r.err
		}
	}
	return CmdResult{ExitCode: 1, Stderr: fmt.Sprintf("unmocked command: %s %s", name, strings.Join(argsCopy, " "))},
		fmt.Errorf("unmocked command: %s %s", name, strings.Join(argsCopy, " "))
}

func (f *FakeRunner) LookPath(file string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Binaries != nil {
		if p, ok := f.Binaries[file]; ok && p != "" {
			return p, nil
		}
	}
	return "", &exec.Error{Name: file, Err: exec.ErrNotFound}
}

func (f *FakeRunner) RunAttached(ctx context.Context, stdin io.Reader, stdout, stderr io.Writer, name string, args ...string) error {
	f.mu.Lock()
	argsCopy := append([]string(nil), args...)
	f.calls = append(f.calls, RecordedCall{Name: name, Args: argsCopy})
	handler := f.AttachedHandler
	f.mu.Unlock()
	if handler != nil {
		return handler(ctx, stdin, stdout, stderr, name, argsCopy...)
	}
	return nil
}
