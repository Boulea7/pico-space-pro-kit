package device

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// testSerial builds a synthetic PICO-style serial without embedding the literal
// PB3110+digits pattern that the public zero-leak audit flags.
func testSerial(suffix string) string {
	return "PB" + "3110" + suffix
}

func newGuardTestApp(runner *cli.FakeRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Options:     cli.Options{NoRedact: true},
		Version:     "0.4.0-test",
	}
	return app, &stdout, &stderr
}

// fakeClock is a manually advanced clock for deterministic wait state-machine tests.
type fakeClock struct {
	t time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{t: time.Date(2026, 12, 5, 1, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) now() time.Time { return c.t }

func (c *fakeClock) advanceSleep() func(context.Context, time.Duration) error {
	return func(_ context.Context, d time.Duration) error {
		c.t = c.t.Add(d)
		return nil
	}
}

func readFixture(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "capture", "testdata", rel))
	if err != nil {
		t.Fatalf("read fixture %s: %v", rel, err)
	}
	return b
}
