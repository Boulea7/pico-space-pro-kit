package mac

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newTestApp(runner *cli.FakeRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var out, errOut bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &out,
		ErrOut:      &errOut,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "test",
	}
	return app, &out, &errOut
}

type fakeAssertionCtrl struct {
	mu           sync.Mutex
	active       bool
	holdCalls    []int
	releaseCalls int
}

func (f *fakeAssertionCtrl) Hold(_ context.Context, holdSeconds int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.active = true
	f.holdCalls = append(f.holdCalls, holdSeconds)
	return nil
}

func (f *fakeAssertionCtrl) Release() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.active {
		f.releaseCalls++
	}
	f.active = false
	return nil
}

func (f *fakeAssertionCtrl) Active() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.active
}

func TestWatchCheckReadOnlyFullAudit(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.Binaries["op"] = "/opt/homebrew/bin/op"
	runner.StubExact("sw_vers -productVersion", cli.CmdResult{Stdout: "15.4\n"}, nil)
	runner.StubContains("ControllerPowerState", cli.CmdResult{Stdout: "1\n"}, nil)
	runner.StubContains("AutoUnlockEnabled", cli.CmdResult{Stdout: "1\n"}, nil)
	runner.StubExact("op --version", cli.CmdResult{Stdout: "2.31.0\n"}, nil)

	hooks := Hooks{
		GOOS:    "darwin",
		HomeDir: func() string { return "/Users/tester" },
		PathExists: func(p string) bool {
			return p == "/Applications/1Password.app" ||
				p == "/System/Applications/iPhone Mirroring.app" ||
				strings.HasSuffix(p, "agent.sock")
		},
		ReadFile: func(p string) ([]byte, error) {
			if p == "/etc/pam.d/sudo_local" {
				return []byte("# sudo_local\nauth sufficient pam_tid.so\n"), nil
			}
			return nil, errors.New("not found")
		},
	}

	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"mac", "watch-check", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; out=%s", code, out.String())
	}

	var env struct {
		OK   bool             `json:"ok"`
		Data WatchCheckReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	if !env.Data.ReadOnly || env.Data.AppleWatchAutoUnlock != "enabled" || !env.Data.SudoLocalConfigured {
		t.Fatalf("unexpected watch-check report: %+v", env.Data)
	}
	if !env.Data.OnePasswordApp || env.Data.OnePasswordCLI != "2.31.0" || !env.Data.OnePasswordSSHAgent {
		t.Fatalf("expected 1Password Watch/CLI/SSH agent ready: %+v", env.Data)
	}
	if !env.Data.IPhoneMirroringReady || !strings.Contains(env.Data.SecureEnclaveNote, "Secure Enclave") {
		t.Fatalf("expected iPhone Mirroring + Secure Enclave boundary note: %+v", env.Data)
	}
}

func TestKeepAwakeFollowWearHoldsAndReleasesImmediatelyWhenDoffed(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.Binaries["caffeinate"] = "/usr/bin/caffeinate"

	// Simulate sequence: tick 1 worn -> tick 2 doffed -> tick 3 worn -> tick 4 offline.
	responses := []struct {
		out string
		err error
	}{
		{out: "  mProximityPositive=true\n"},
		{out: "  mProximityPositive=false\n"},
		{out: "  mProximityPositive=true\n"},
		{err: errors.New("device offline")},
	}
	idx := 0
	runner.Handler = func(ctx context.Context, env []string, name string, args ...string) (cli.CmdResult, error) {
		if name == "adb" && strings.Contains(strings.Join(args, " "), "mProximityPositive") {
			cur := responses[idx]
			idx++
			if cur.err != nil {
				return cli.CmdResult{ExitCode: 1, Stderr: cur.err.Error()}, cur.err
			}
			return cli.CmdResult{Stdout: cur.out}, nil
		}
		return cli.CmdResult{}, nil
	}

	ctrl := &fakeAssertionCtrl{}
	hooks := Hooks{
		GOOS:             "darwin",
		NewAssertionCtrl: func() AssertionController { return ctrl },
		Sleep:            func(ctx context.Context, d time.Duration) error { return nil },
		Now:              func() time.Time { return time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC) },
	}

	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"mac", "keepawake", "--follow-wear", "--interval", "20s", "--hold", "45s", "--max-ticks", "4", "--ndjson"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; out=%s", code, out.String())
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 NDJSON events, got %d:\n%s", len(lines), out.String())
	}

	var events []KeepAwakeEvent
	for _, l := range lines {
		var ev KeepAwakeEvent
		if err := json.Unmarshal([]byte(l), &ev); err != nil {
			t.Fatalf("invalid NDJSON line %q: %v", l, err)
		}
		events = append(events, ev)
	}

	// Tick 1: worn -> hold (45s)
	if events[0].State != "worn" || events[0].Action != "hold" || !events[0].HoldingLock {
		t.Fatalf("tick 1 unexpected: %+v", events[0])
	}
	// Tick 2: doffed -> IMMEDIATE release!
	if events[1].State != "doffed" || events[1].Action != "release" || events[1].HoldingLock {
		t.Fatalf("tick 2 expected immediate release when doffed: %+v", events[1])
	}
	// Tick 3: worn -> hold again
	if events[2].State != "worn" || events[2].Action != "hold" || !events[2].HoldingLock {
		t.Fatalf("tick 3 unexpected: %+v", events[2])
	}
	// Tick 4: offline -> IMMEDIATE release!
	if events[3].State != "offline" || events[3].Action != "release" || events[3].HoldingLock {
		t.Fatalf("tick 4 expected immediate release on offline: %+v", events[3])
	}

	if ctrl.Active() {
		t.Fatalf("expected caffeinate lock released on exit")
	}
	if len(ctrl.holdCalls) != 2 || ctrl.holdCalls[0] != 45 || ctrl.holdCalls[1] != 45 {
		t.Fatalf("expected two 45s hold calls, got %v", ctrl.holdCalls)
	}
	if ctrl.releaseCalls != 2 {
		t.Fatalf("expected 2 release transitions (doffed + offline), got %d", ctrl.releaseCalls)
	}
}

func TestMacUnknownSubcommandReturnsValidationError(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterMacCommands(root, app)
	root.SetArgs([]string{"mac", "typo", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation(2), got %d; out=%s", code, out.String())
	}
	if !strings.Contains(out.String(), `"UNKNOWN_COMMAND"`) {
		t.Fatalf("expected UNKNOWN_COMMAND JSON error: %s", out.String())
	}
}
