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

	// StdoutTruncated/StderrTruncated report that the buffered capture hit the
	// per-stream head cap (DefaultCapturedOutputLimit unless a bounded runner
	// method supplied another limit). Output past the cap was drained from the
	// child pipe and discarded, so the child always runs to completion; the
	// retained string is the intact head (never a mid-line marker).
	StdoutTruncated bool
	StderrTruncated bool
	// StdoutBytes/StderrBytes are the total number of bytes the child wrote
	// to each stream, including bytes discarded after the cap.
	StdoutBytes int64
	StderrBytes int64
}

// DefaultCapturedOutputLimit bounds the in-memory head retained for each of
// stdout and stderr by the buffered CommandRunner path. It is a safety net for
// the generic Run/RunWithEnv used by every domain package (including adb shell
// wrappers); commands that stream very long output (perfetto traces, full
// logcat dumps, build logs) should use StreamingRunner.RunWithEnvStream with a
// file writer instead of relying on the returned string.
const DefaultCapturedOutputLimit = 4 * 1024 * 1024 // 4 MiB per stream

// cappedBuffer retains only the first limit bytes written (the head) while
// counting and consuming every byte. Consuming discarded bytes is essential:
// os/exec copies child output through a pipe, and a writer that stopped
// reading would block the child once the pipe buffer fills.
type cappedBuffer struct {
	buf       bytes.Buffer
	limit     int
	total     int64
	truncated bool
}

func newCappedBuffer(limit int) *cappedBuffer {
	if limit <= 0 {
		limit = DefaultCapturedOutputLimit
	}
	return &cappedBuffer{limit: limit}
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	b.total += int64(len(p))
	if b.buf.Len() >= b.limit {
		b.truncated = true
		return len(p), nil
	}
	remaining := b.limit - b.buf.Len()
	if len(p) > remaining {
		_, _ = b.buf.Write(p[:remaining])
		b.truncated = true
		return len(p), nil // all input consumed; the tail is intentionally discarded
	}
	_, _ = b.buf.Write(p)
	return len(p), nil
}

func (b *cappedBuffer) String() string { return b.buf.String() }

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

func (r OSRunner) Run(ctx context.Context, name string, args ...string) (CmdResult, error) {
	return r.RunWithEnv(ctx, nil, name, args...)
}

func (r OSRunner) RunWithEnv(ctx context.Context, env []string, name string, args ...string) (CmdResult, error) {
	// T56: the default buffered path is memory-guarded. Callers that need the
	// full stream must opt into RunWithEnvStream (file/terminal writers) or
	// RunWithEnvBounded with an explicit larger cap.
	return r.RunWithEnvBounded(ctx, env, DefaultCapturedOutputLimit, name, args...)
}

// RunWithEnvBounded runs the command with stdout/stderr captured into head
// buffers capped at captureLimit bytes each. The child output is always fully
// drained; only the retained prefix is bounded. The returned CmdResult carries
// truncation flags and total byte counts so callers can detect that output was
// cut. A non-positive limit falls back to DefaultCapturedOutputLimit.
func (OSRunner) RunWithEnvBounded(ctx context.Context, env []string, captureLimit int, name string, args ...string) (CmdResult, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	stdout := newCappedBuffer(captureLimit)
	stderr := newCappedBuffer(captureLimit)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	err := cmd.Run()
	res := CmdResult{
		Stdout:          stdout.String(),
		Stderr:          stderr.String(),
		StdoutTruncated: stdout.truncated,
		StderrTruncated: stderr.truncated,
		StdoutBytes:     stdout.total,
		StderrBytes:     stderr.total,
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
