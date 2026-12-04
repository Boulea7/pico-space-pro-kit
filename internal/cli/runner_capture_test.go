package cli

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// TestCappedBufferRetainsHeadAndDrains verifies the memory bound itself:
// regardless of how much output is written, the retained prefix never exceeds
// the cap while every byte is counted and consumed.
func TestCappedBufferRetainsHeadAndDrains(t *testing.T) {
	b := newCappedBuffer(100)
	head := strings.Repeat("A", 100)
	if _, err := b.Write([]byte(head)); err != nil {
		t.Fatal(err)
	}
	if b.String() != head || b.total != 100 || b.truncated {
		t.Fatalf("exact-cap write wrong: len=%d total=%d trunc=%v", b.buf.Len(), b.total, b.truncated)
	}

	// A large chunk crossing the cap keeps exactly the first 100 bytes.
	b2 := newCappedBuffer(100)
	chunk := []byte(strings.Repeat("B", 300))
	n, err := b2.Write(chunk)
	if err != nil || n != len(chunk) {
		t.Fatalf("Write must consume all input even when discarding: n=%d err=%v", n, err)
	}
	if got := b2.String(); got != strings.Repeat("B", 100) {
		t.Fatalf("retained head len=%d want 100 B's", len(got))
	}
	if b2.total != 300 || !b2.truncated {
		t.Fatalf("metadata wrong: total=%d trunc=%v", b2.total, b2.truncated)
	}

	// Further writes after the cap are discarded but counted.
	if n, _ := b2.Write([]byte("tail")); n != 4 {
		t.Fatalf("post-cap write consumed=%d want 4", n)
	}
	if b2.total != 304 || b2.String() != strings.Repeat("B", 100) {
		t.Fatalf("post-cap writes must not grow the buffer: total=%d len=%d", b2.total, b2.buf.Len())
	}

	// Non-positive limit falls back to the production default.
	if got := newCappedBuffer(0).limit; got != DefaultCapturedOutputLimit {
		t.Fatalf("zero limit resolved to %d want %d", got, DefaultCapturedOutputLimit)
	}
}

// TestOSRunnerBoundedLargeStdout asserts the T56 memory protection end to end
// with a real subprocess emitting 5 MiB: the captured string is capped, the
// total byte count is exact, and the child still exits successfully (output was
// drained, not blocked).
func TestOSRunnerBoundedLargeStdout(t *testing.T) {
	const outBytes = 5 << 20 // 5 MiB
	res, err := OSRunner{}.RunWithEnvBounded(
		context.Background(), nil, 64*1024,
		"sh", "-c", "yes 0123456789abcdef | head -c "+strconv.Itoa(outBytes),
	)
	if err != nil {
		t.Fatalf("large stdout command failed: %v (stderr=%s)", err, res.Stderr)
	}
	if res.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", res.ExitCode, res.Stderr)
	}
	if len(res.Stdout) > 64*1024 {
		t.Fatalf("captured stdout len=%d exceeds 64KiB cap", len(res.Stdout))
	}
	if len(res.Stdout) != 64*1024 {
		t.Fatalf("expected exactly the 64KiB head retained, got %d", len(res.Stdout))
	}
	if !res.StdoutTruncated {
		t.Fatal("expected StdoutTruncated=true for 5MiB output")
	}
	if res.StdoutBytes != outBytes {
		t.Fatalf("total stdout bytes=%d want %d", res.StdoutBytes, outBytes)
	}
	if !strings.HasPrefix(res.Stdout, "0123456789abcdef") {
		t.Fatalf("retained output must be the intact head: %q", res.Stdout[:32])
	}
}

// TestOSRunnerBoundedLargeStderr covers the stderr cap path.
func TestOSRunnerBoundedLargeStderr(t *testing.T) {
	const errBytes = 1 << 20 // 1 MiB
	res, err := OSRunner{}.RunWithEnvBounded(
		context.Background(), nil, 4096,
		"sh", "-c", "yes e | head -c "+strconv.Itoa(errBytes)+" >&2",
	)
	if err != nil {
		t.Fatalf("large stderr command failed: %v", err)
	}
	if len(res.Stderr) != 4096 || !res.StderrTruncated || res.StderrBytes != errBytes {
		t.Fatalf("stderr cap wrong: len=%d trunc=%v total=%d", len(res.Stderr), res.StderrTruncated, res.StderrBytes)
	}
	if res.Stdout != "" || res.StdoutBytes != 0 {
		t.Fatalf("stdout should be empty, got %q (%d bytes)", res.Stdout, res.StdoutBytes)
	}
}

// TestOSRunnerDefaultPathIsBounded pins the production RunWithEnv default:
// a 20 MiB stream must never be fully retained in memory.
func TestOSRunnerDefaultPathIsBounded(t *testing.T) {
	const outBytes = 20 << 20 // 20 MiB
	res, err := OSRunner{}.Run(
		context.Background(), "sh", "-c", "yes 0123456789abcdef | head -c "+strconv.Itoa(outBytes),
	)
	if err != nil {
		t.Fatalf("default-path large command failed: %v", err)
	}
	if len(res.Stdout) != DefaultCapturedOutputLimit {
		t.Fatalf("default capture len=%d want cap %d", len(res.Stdout), DefaultCapturedOutputLimit)
	}
	if !res.StdoutTruncated || res.StdoutBytes != outBytes {
		t.Fatalf("default truncation metadata wrong: trunc=%v total=%d", res.StdoutTruncated, res.StdoutBytes)
	}
	// The combined in-memory capture is bounded by two caps.
	if len(res.Stdout)+len(res.Stderr) > 2*DefaultCapturedOutputLimit {
		t.Fatalf("combined capture %d exceeds 2*cap", len(res.Stdout)+len(res.Stderr))
	}
}

// TestOSRunnerSmallOutputAndExitCodePreserved guards behavior compatibility:
// normal output is returned whole and non-zero exit codes map as before.
func TestOSRunnerSmallOutputAndExitCodePreserved(t *testing.T) {
	res, err := OSRunner{}.Run(context.Background(), "sh", "-c", "printf 'hello-out'; printf 'hello-err' >&2; exit 7")
	if err == nil {
		t.Fatal("expected an ExitError for exit 7")
	}
	if res.ExitCode != 7 {
		t.Fatalf("ExitCode=%d want 7", res.ExitCode)
	}
	if res.Stdout != "hello-out" || res.Stderr != "hello-err" {
		t.Fatalf("output mismatch: stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	if res.StdoutTruncated || res.StderrTruncated || res.StdoutBytes != 9 || res.StderrBytes != 9 {
		t.Fatalf("small output must not be marked truncated: %+v", res)
	}

	ok, err := OSRunner{}.Run(context.Background(), "sh", "-c", "printf ok")
	if err != nil || ok.ExitCode != 0 || ok.Stdout != "ok" {
		t.Fatalf("successful command wrong: res=%+v err=%v", ok, err)
	}
}

// TestOSRunnerBoundedConcurrentLargeOutputs ensures the stateless runner and
// per-call capped buffers are race-safe under parallel large streams.
func TestOSRunnerBoundedConcurrentLargeOutputs(t *testing.T) {
	const goroutines = 4
	var wg sync.WaitGroup
	errCh := make(chan error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := OSRunner{}.RunWithEnvBounded(
				context.Background(), nil, 32*1024,
				"sh", "-c", "yes 0123456789abcdef | head -c 2097152",
			)
			if err != nil {
				errCh <- err
				return
			}
			if len(res.Stdout) != 32*1024 || !res.StdoutTruncated || res.StdoutBytes != 2<<20 {
				errCh <- &captureAssertError{msg: "bad bounded result", res: res}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent capture failure: %v", err)
	}
}

type captureAssertError struct {
	msg string
	res CmdResult
}

func (e *captureAssertError) Error() string {
	return e.msg + ": len=" + strconv.Itoa(len(e.res.Stdout)) +
		" total=" + strconv.FormatInt(e.res.StdoutBytes, 10)
}
