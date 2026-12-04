package mac

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// TestWatchCheckReportsSharingdWatchPairingEvidence verifies the read-only sharingd
// probes (AutoUnlockWatchCurrentlyInList / AutoUnlockLastSeenWatchDate) upgrade the
// Apple Watch item to pairing_present_needs_toggle_confirm when the master
// AutoUnlockEnabled key is not exposed by the current macOS release.
func TestWatchCheckReportsSharingdWatchPairingEvidence(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("sw_vers -productVersion", cli.CmdResult{Stdout: "27.0.1\n"}, nil)
	runner.StubContains("ControllerPowerState", cli.CmdResult{Stdout: "1\n"}, nil)
	// AutoUnlockEnabled is intentionally NOT stubbed: on the real host this key is absent,
	// so the runner returns an unmocked error and the probe degrades gracefully.
	runner.StubContains("AutoUnlockWatchCurrentlyInList", cli.CmdResult{Stdout: "1\n"}, nil)
	runner.StubContains("AutoUnlockLastSeenWatchDate", cli.CmdResult{Stdout: "2026-12-01 00:00:00 +0000\n"}, nil)

	hooks := Hooks{
		GOOS:    "darwin",
		HomeDir: func() string { return "/Users/tester" },
		PathExists: func(p string) bool {
			return p == "/Applications/1Password.app" ||
				p == "/System/Applications/iPhone Mirroring.app"
		},
		ReadFile: func(string) ([]byte, error) { return nil, errors.New("not found") },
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
	if env.Data.AppleWatchAutoUnlock != "pairing_present_needs_toggle_confirm" {
		t.Fatalf("expected pairing_present_needs_toggle_confirm, got %q", env.Data.AppleWatchAutoUnlock)
	}
	if !env.Data.AppleWatchPairedInList {
		t.Fatalf("expected apple_watch_paired_in_list=true: %+v", env.Data)
	}
	if env.Data.AppleWatchLastSeenDate != "2026-12-01 00:00:00 +0000" {
		t.Fatalf("unexpected last-seen date: %q", env.Data.AppleWatchLastSeenDate)
	}

	var evidenceItem *AuditItem
	for i := range env.Data.Checks {
		c := env.Data.Checks[i]
		if c.Name == "apple_watch_auto_unlock" {
			evidenceItem = &env.Data.Checks[i]
		}
	}
	if evidenceItem == nil {
		t.Fatalf("missing apple_watch_auto_unlock check: %+v", env.Data.Checks)
	}
	if evidenceItem.Status != "warn" {
		t.Fatalf("expected warn status (toggle needs visual confirmation), got %q", evidenceItem.Status)
	}
	if !strings.Contains(evidenceItem.Summary, "AutoUnlockWatchCurrentlyInList=true") ||
		!strings.Contains(evidenceItem.Summary, "AutoUnlockLastSeenWatchDate=") {
		t.Fatalf("summary must carry sharingd evidence fields: %s", evidenceItem.Summary)
	}
	if !strings.Contains(evidenceItem.Remediation, "keepawake install") {
		t.Fatalf("remediation should point at the CLI install path: %s", evidenceItem.Remediation)
	}

	// Every sharingd/Bluetooth probe is a read-only `defaults read`; no write verbs.
	for _, call := range runner.Calls() {
		if call.Name != "defaults" && call.Name != "sw_vers" && call.Name != "op" {
			t.Fatalf("unexpected non-read-only runner call: %s %v", call.Name, call.Args)
		}
		if call.Name == "defaults" && len(call.Args) > 0 && call.Args[0] != "read" {
			t.Fatalf("watch-check must only run `defaults read`, got %+v", call.Args)
		}
	}
}

// TestWatchCheckSharingdListAbsentFallsBackToSystemSettings keeps the old conservative
// degradation when sharingd exposes neither the list flag nor a last-seen date.
func TestWatchCheckSharingdListAbsentFallsBackToSystemSettings(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("sw_vers -productVersion", cli.CmdResult{Stdout: "27.0.1\n"}, nil)
	runner.StubContains("ControllerPowerState", cli.CmdResult{Stdout: "1\n"}, nil)
	runner.StubContains("AutoUnlockWatchCurrentlyInList", cli.CmdResult{Stdout: "0\n"}, nil)
	runner.StubContains("AutoUnlockLastSeenWatchDate", cli.CmdResult{Stdout: ""}, nil)

	hooks := Hooks{
		GOOS:       "darwin",
		HomeDir:    func() string { return "/Users/tester" },
		PathExists: func(string) bool { return false },
		ReadFile:   func(string) ([]byte, error) { return nil, errors.New("not found") },
	}

	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"mac", "watch-check", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; out=%s", code, out.String())
	}
	var env struct {
		Data WatchCheckReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if env.Data.AppleWatchAutoUnlock != "check_system_settings" {
		t.Fatalf("expected check_system_settings fallback, got %q", env.Data.AppleWatchAutoUnlock)
	}
	if env.Data.AppleWatchPairedInList {
		t.Fatalf("expected paired list false when flag is 0")
	}
}

// TestWatchCheckBluetoothOffReportsDistinctEnum covers the Bluetooth=off
// subcase: with no sharingd pairing evidence the top-level enum must be the
// distinguishable bluetooth_off (not the generic check_system_settings) so
// enum-routing agents get the precise enable-Bluetooth remediation.
func TestWatchCheckBluetoothOffReportsDistinctEnum(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("sw_vers -productVersion", cli.CmdResult{Stdout: "27.0.1\n"}, nil)
	runner.StubContains("ControllerPowerState", cli.CmdResult{Stdout: "0\n"}, nil)
	// sharingd AutoUnlockEnabled / list / last-seen keys are intentionally absent:
	// the fake runner returns unmocked errors and the probes degrade gracefully.

	hooks := Hooks{
		GOOS:       "darwin",
		HomeDir:    func() string { return "/Users/tester" },
		PathExists: func(string) bool { return false },
		ReadFile:   func(string) ([]byte, error) { return nil, errors.New("not found") },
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
	if env.Data.AppleWatchAutoUnlock != "bluetooth_off" {
		t.Fatalf("expected bluetooth_off enum, got %q", env.Data.AppleWatchAutoUnlock)
	}

	var item *AuditItem
	for i := range env.Data.Checks {
		if env.Data.Checks[i].Name == "apple_watch_auto_unlock" {
			item = &env.Data.Checks[i]
		}
	}
	if item == nil {
		t.Fatalf("missing apple_watch_auto_unlock check: %+v", env.Data.Checks)
	}
	if item.Status != "warn" || !strings.Contains(item.Remediation, "Enable Bluetooth") {
		t.Fatalf("expected warn item with enable-Bluetooth remediation, got %+v", item)
	}
}
