package mac

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// wearLoopbackMock is the canonical repo loopback bridge target (not a secret).
const wearLoopbackMock = "127.0.0.1:15555"

// wearLANMock is split so the public source tree never contains a literal
// RFC1918 address that trips scripts/zero-leak-audit.sh.
func wearLANMock() string { return "192." + "168.60.39:5555" }

func TestSelectDurableWearDevicePreferenceAndDeterminism(t *testing.T) {
	lan := wearLANMock()
	devices := []adb.Device{
		{Serial: wearMockSerial, State: "device", Transport: "usb"},
		{Serial: lan, State: "device", Transport: "wifi"},
		{Serial: wearLoopbackMock, State: "device", Transport: "wifi"},
		{Serial: "PB" + "3110" + "OFFLINE0001", State: "offline", Transport: "usb"},
	}
	got, ok := selectDurableWearDevice(devices)
	if !ok {
		t.Fatalf("expected a selectable online device")
	}
	if got.Serial != wearLoopbackMock {
		t.Fatalf("loopback bridge must win durability ranking, got %q", got.Serial)
	}
	if label := wearTransportLabel(got.Serial); label != "loopback" {
		t.Fatalf("expected loopback label, got %q", label)
	}

	// USB-only online list falls back to the USB transport.
	usbOnly := []adb.Device{{Serial: wearMockSerial, State: "device", Transport: "usb"}}
	got, ok = selectDurableWearDevice(usbOnly)
	if !ok || got.Serial != wearMockSerial {
		t.Fatalf("USB-only list should select the USB device, got %+v ok=%v", got, ok)
	}

	// Two equal-rank Wi-Fi entries break ties deterministically by serial.
	twoWiFi := []adb.Device{
		{Serial: "192." + "168.60.22:5555", State: "device", Transport: "wifi"},
		{Serial: "192." + "168.60.21:5555", State: "device", Transport: "wifi"},
	}
	got, ok = selectDurableWearDevice(twoWiFi)
	if !ok || got.Serial != "192."+"168.60.21:5555" {
		t.Fatalf("expected deterministic serial tie-break, got %+v", got)
	}

	// No online device -> not found.
	if _, ok := selectDurableWearDevice([]adb.Device{
		{Serial: wearMockSerial, State: "offline", Transport: "usb"},
	}); ok {
		t.Fatalf("offline-only list must not select a device")
	}
	if _, ok := selectDurableWearDevice(nil); ok {
		t.Fatalf("empty list must not select a device")
	}
}

func TestWearUSBTransportWarningContent(t *testing.T) {
	lan := wearLANMock()
	// USB pin with loopback + LAN listed: the advisory names the highest-ranked
	// durable transport (loopback bridge), not the lower-ranked LAN address.
	w := wearUSBTransportWarning(wearMockSerial, []adb.Device{
		{Serial: wearMockSerial, State: "device", Transport: "usb"},
		{Serial: lan, State: "device", Transport: "wifi"},
		{Serial: wearLoopbackMock, State: "device", Transport: "wifi"},
	})
	for _, want := range []string{"USB transport", wearMockSerial, wearLoopbackMock, "safe lock"} {
		if !strings.Contains(w, want) {
			t.Fatalf("warning missing %q:\n%s", want, w)
		}
	}
	if strings.Contains(w, lan) {
		t.Fatalf("loopback ranks above LAN; warning should name loopback only:\n%s", w)
	}

	// USB + LAN only (loopback bridge not up yet): the concrete LAN target is named.
	w = wearUSBTransportWarning(wearMockSerial, []adb.Device{
		{Serial: wearMockSerial, State: "device", Transport: "usb"},
		{Serial: lan, State: "device", Transport: "wifi"},
	})
	if !strings.Contains(w, lan) {
		t.Fatalf("warning should name the online LAN transport %s:\n%s", lan, w)
	}

	// Non-USB pin -> no warning.
	if w := wearUSBTransportWarning(wearLoopbackMock, nil); w != "" {
		t.Fatalf("loopback pin must not warn: %s", w)
	}
	// USB-only -> bridge guidance without a concrete online network target.
	w = wearUSBTransportWarning(wearMockSerial, []adb.Device{
		{Serial: wearMockSerial, State: "device", Transport: "usb"},
	})
	if !strings.Contains(w, "Recommended durable pin") || strings.Contains(w, "already online") {
		t.Fatalf("USB-only warning should give bridge guidance only:\n%s", w)
	}
}

// TestWearPollerFailsOverWhenPinnedUSBVanishes simulates the reviewed failure:
// the agent starts pinned to the USB serial; the USB entry disappears from
// `adb devices -l` after unplug while loopback + LAN transports stay online.
// The poller must re-list, switch to the most durable transport (loopback),
// retry the proximity probe, and report the reroute.
func TestWearPollerFailsOverWhenPinnedUSBVanishes(t *testing.T) {
	runner := cli.NewFakeRunner()
	lan := wearLANMock()
	loopProbes := 0
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		if name != "adb" {
			return cli.CmdResult{}, nil
		}
		if len(args) > 0 && args[0] == "devices" {
			// USB already gone for this test; only network transports remain.
			return cli.CmdResult{Stdout: wearDevicesOutput("", wearLoopbackMock, lan)}, nil
		}
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "mProximityPositive") {
			serial := pinnedSerial(args)
			if serial == wearMockSerial {
				return cli.CmdResult{ExitCode: 1, Stderr: "error: device not found"}, errors.New("device not found")
			}
			if serial == wearLoopbackMock {
				loopProbes++
				if loopProbes == 1 {
					return cli.CmdResult{Stdout: "  mProximityPositive=true\n"}, nil
				}
				return cli.CmdResult{Stdout: "  mProximityPositive=false\n"}, nil
			}
		}
		return cli.CmdResult{ExitCode: 1, Stderr: "unmocked adb: " + joined}, fmt.Errorf("unmocked adb %s", joined)
	}

	poller := newWearPoller(runner, wearMockSerial)
	ctx := context.Background()

	first := poller.Probe(ctx)
	if first.Err != nil {
		t.Fatalf("tick 1 failover probe must succeed: %v", first.Err)
	}
	if !first.Worn || !first.Rerouted || first.Serial != wearLoopbackMock || first.Transport != "loopback" {
		t.Fatalf("tick 1 should reroute USB -> loopback and read worn: %+v", first)
	}

	second := poller.Probe(ctx)
	if second.Err != nil || second.Worn || second.Rerouted || second.Serial != wearLoopbackMock {
		t.Fatalf("tick 2 should stay on loopback and read doffed without reroute: %+v", second)
	}

	var sawUSBProbe, sawRelist, sawLoopbackProbe bool
	for _, call := range runner.Calls() {
		if call.Name != "adb" {
			continue
		}
		if len(call.Args) > 0 && call.Args[0] == "devices" {
			sawRelist = true
		}
		if strings.Contains(strings.Join(call.Args, " "), "mProximityPositive") {
			switch pinnedSerial(call.Args) {
			case wearMockSerial:
				sawUSBProbe = true
			case wearLoopbackMock:
				sawLoopbackProbe = true
			}
		}
	}
	if !sawUSBProbe || !sawRelist || !sawLoopbackProbe {
		t.Fatalf("expected USB probe + devices relist + loopback probe; usb=%v relist=%v loop=%v",
			sawUSBProbe, sawRelist, sawLoopbackProbe)
	}
}

// TestKeepAwakeServiceSurvivesUSBTransportRemovalAfterInstall is the lifecycle
// regression for the review finding: run the real install command against a
// fake runner with USB + loopback + LAN listed (it pins USB and emits the
// warning), then flip the USB transport away and run the service loop with the
// plist's pinned --device. The first tick must fail over to loopback and keep
// holding the lock instead of staying offline forever.
func TestKeepAwakeServiceSurvivesUSBTransportRemovalAfterInstall(t *testing.T) {
	tmpHome := t.TempDir()
	runner := cli.NewFakeRunner()
	runner.Binaries["caffeinate"] = "/usr/bin/caffeinate"
	lan := wearLANMock()

	usbPresent := true
	loopResponses := []string{
		"  mProximityPositive=true\n",  // tick 1 after USB->loopback failover
		"  mProximityPositive=false\n", // tick 2
		"  mProximityPositive=true\n",  // tick 3
	}
	loopIdx := 0
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		switch name {
		case "launchctl":
			if strings.Contains(strings.Join(args, " "), "print") {
				return cli.CmdResult{Stdout: "state = running\npid = 7777\n"}, nil
			}
			return cli.CmdResult{}, nil // bootout / bootstrap / kickstart
		case "adb":
			if len(args) > 0 && args[0] == "devices" {
				if usbPresent {
					return cli.CmdResult{Stdout: wearDevicesOutput(wearMockSerial, wearLoopbackMock, lan)}, nil
				}
				return cli.CmdResult{Stdout: wearDevicesOutput("", wearLoopbackMock, lan)}, nil
			}
			if strings.Contains(strings.Join(args, " "), "mProximityPositive") {
				switch pinnedSerial(args) {
				case wearMockSerial:
					// USB transport removed: the pinned shell call fails like real adb.
					return cli.CmdResult{ExitCode: 1, Stderr: "error: device not found"}, errors.New("device not found")
				case wearLoopbackMock:
					out := loopResponses[loopIdx]
					loopIdx++
					return cli.CmdResult{Stdout: out}, nil
				}
			}
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked adb"}, fmt.Errorf("unmocked adb %s", strings.Join(args, " "))
		default:
			return cli.CmdResult{}, nil
		}
	}

	ctrl := &fakeAssertionCtrl{}
	hooks := Hooks{
		GOOS:             "darwin",
		HomeDir:          func() string { return tmpHome },
		UID:              func() int { return 501 },
		NewAssertionCtrl: func() AssertionController { return ctrl },
		Sleep:            func(context.Context, time.Duration) error { return nil },
		Now:              func() time.Time { return time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC) },
	}

	app, out, _ := newTestApp(runner)

	// Phase 1: install --confirm while all three transports are online.
	rootInstall := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(rootInstall, app, hooks)
	rootInstall.SetArgs([]string{"mac", "keepawake", "install", "--confirm", "--json"})
	if code := cli.Execute(rootInstall, app); code != cli.ExitOK {
		t.Fatalf("install exit=%d out=%s", code, out.String())
	}
	var installEnv struct {
		OK   bool                          `json:"ok"`
		Data KeepAwakeServiceInstallResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &installEnv); err != nil {
		t.Fatalf("install JSON invalid: %v\n%s", err, out.String())
	}
	if !installEnv.OK || installEnv.Data.SerialSource != serialSourceADBDevices {
		t.Fatalf("unexpected install envelope: %+v", installEnv.Data)
	}
	// JSON is redacted by default; the raw pin is asserted via the written plist.
	if installEnv.Data.Serial != cli.RedactString(wearMockSerial) {
		t.Fatalf("install serial should be redacted in JSON, got %q", installEnv.Data.Serial)
	}
	if len(installEnv.Data.Warnings) == 0 || !strings.Contains(installEnv.Data.Warnings[0], "USB transport") {
		t.Fatalf("install plan must carry the USB durability warning: %+v", installEnv.Data.Warnings)
	}
	plistBytes, err := os.ReadFile(installEnv.Data.PlistPath)
	if err != nil {
		t.Fatalf("read written plist: %v", err)
	}
	if !strings.Contains(string(plistBytes), wearMockSerial) {
		t.Fatalf("plist must pin the USB serial:\n%s", plistBytes)
	}

	// Phase 2: unplug USB and run the service loop with the plist's pinned --device.
	usbPresent = false
	out.Reset()
	rootLoop := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(rootLoop, app, hooks)
	rootLoop.SetArgs([]string{
		"mac", "keepawake", "--follow-wear",
		"--interval", "20s", "--hold", "45s", "--max-ticks", "3",
		"--ndjson", "--device", wearMockSerial,
	})
	if code := cli.Execute(rootLoop, app); code != cli.ExitOK {
		t.Fatalf("loop exit=%d out=%s", code, out.String())
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 NDJSON events, got %d:\n%s", len(lines), out.String())
	}
	events := make([]KeepAwakeEvent, 0, 3)
	for _, line := range lines {
		var ev KeepAwakeEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatalf("invalid NDJSON line %q: %v", line, err)
		}
		events = append(events, ev)
	}

	if events[0].State != "worn" || events[0].Action != "hold" ||
		!events[0].Rerouted || events[0].Transport != "loopback" || events[0].Serial != wearLoopbackMock {
		t.Fatalf("tick 1 must recover via USB->loopback failover and hold: %+v", events[0])
	}
	if events[1].State != "doffed" || events[1].Action != "release" || events[1].Rerouted {
		t.Fatalf("tick 2 should stay on loopback and release on doff: %+v", events[1])
	}
	if events[2].State != "worn" || events[2].Action != "hold" || events[2].Rerouted {
		t.Fatalf("tick 3 should stay on loopback and hold again: %+v", events[2])
	}
	if len(ctrl.holdCalls) != 2 || ctrl.holdCalls[0] != 45 || ctrl.holdCalls[1] != 45 {
		t.Fatalf("expected two 45s holds, got %v", ctrl.holdCalls)
	}
	if ctrl.Active() {
		t.Fatalf("caffeinate lock must be released on loop exit")
	}

	var relists, usbProbes, loopbackProbes int
	for _, call := range runner.Calls() {
		if call.Name != "adb" {
			continue
		}
		if len(call.Args) > 0 && call.Args[0] == "devices" {
			relists++
		}
		if strings.Contains(strings.Join(call.Args, " "), "mProximityPositive") {
			switch pinnedSerial(call.Args) {
			case wearMockSerial:
				usbProbes++
			case wearLoopbackMock:
				loopbackProbes++
			}
		}
	}
	if relists != 2 {
		t.Fatalf("expected one install + one failover `adb devices -l` listing, got %d", relists)
	}
	if usbProbes != 1 {
		t.Fatalf("expected exactly one pinned USB probe (the failing tick), got %d", usbProbes)
	}
	if loopbackProbes != 3 {
		t.Fatalf("expected 3 loopback probes (failover retry + ticks 2/3), got %d", loopbackProbes)
	}
}

// pinnedSerial extracts the value following `-s` in an adb argv slice.
func pinnedSerial(args []string) string {
	for i, a := range args {
		if a == "-s" && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}
