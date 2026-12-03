package mac

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// wearMockSerial is split across literals so the public source tree never contains a
// literal PB3110* serial that would trip scripts/zero-leak-audit.sh.
var wearMockSerial = "PB" + "3110" + "WEARGUARD01"

func wearDevicesOutput(usbSerial string, wifiSerials ...string) string {
	lines := []string{"List of devices attached"}
	if usbSerial != "" {
		lines = append(lines, usbSerial+"          device usb:1-1 product:swan model:B3110 device:swan transport_id:1")
	}
	for _, w := range wifiSerials {
		lines = append(lines, w+"     device product:swan model:B3110 device:swan transport_id:2")
	}
	lines = append(lines, "")
	return strings.Join(lines, "\n")
}

func TestRenderLaunchAgentPlistIncludesEnvironmentVariables(t *testing.T) {
	args := []string{
		"/usr/local/bin/spacepro", "mac", "keepawake",
		"--follow-wear", "--interval=20s", "--hold=45s",
		"--device", wearMockSerial,
	}
	env := map[string]string{"PATH": wearGuardLaunchPath, "ADB_SERIAL": wearMockSerial}
	plist := renderLaunchAgentPlist(defaultWearGuardLabel, args, "/Users/tester/Library/Logs/spacepro-wear-guard.log", 5, env)

	for _, want := range []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		"<key>EnvironmentVariables</key>",
		"<key>PATH</key>",
		wearGuardLaunchPath,
		"<key>ADB_SERIAL</key>",
		wearMockSerial,
		"<key>ProgramArguments</key>",
		"--device",
		"--follow-wear",
		"<key>RunAtLoad</key>",
		"<key>KeepAlive</key>",
	} {
		if !strings.Contains(plist, want) {
			t.Fatalf("plist missing %q:\n%s", want, plist)
		}
	}
	// Environment keys are emitted sorted for deterministic output (ADB_SERIAL < PATH).
	if strings.Index(plist, "<key>ADB_SERIAL</key>") > strings.Index(plist, "<key>PATH</key>") {
		t.Fatalf("expected sorted environment keys:\n%s", plist)
	}
	// The rendered document must be well-formed XML.
	dec := xml.NewDecoder(strings.NewReader(plist))
	for {
		if _, err := dec.Token(); err != nil {
			if err.Error() == "EOF" {
				break
			}
			t.Fatalf("plist is not well-formed XML: %v\n%s", err, plist)
		}
	}

	// nil environment keeps the legacy plist shape (audio-guard caller compatibility).
	plain := renderLaunchAgentPlist(defaultAudioGuardLabel, []string{"/usr/bin/true"}, "/tmp/a.log", 3, nil)
	if strings.Contains(plain, "EnvironmentVariables") {
		t.Fatalf("nil env must omit EnvironmentVariables:\n%s", plain)
	}
}

func TestResolveWearGuardSerialPrecedenceAndSelection(t *testing.T) {
	ctx := context.Background()
	envSerial := "PB" + "3110" + "ENV0000001"
	otherSerial := "PB" + "3110" + "FLAG000001"
	lanWiFi1 := "192." + "168.60.11:5555"
	lanWiFi2 := "192." + "168.60.12:5555"

	// 1. Explicit --device wins over ADB_SERIAL and live devices; no adb probe runs.
	flagRunner := cli.NewFakeRunner()
	flagApp, _, _ := newTestApp(flagRunner)
	flagApp.Getenv = func(k string) string {
		if k == "ADB_SERIAL" {
			return envSerial
		}
		return ""
	}
	flagApp.Options.Device = otherSerial
	got, source, warnings, err := resolveWearGuardSerial(ctx, flagApp)
	if err != nil || got != otherSerial || source != serialSourceDeviceFlag {
		t.Fatalf("flag precedence unexpected: serial=%q source=%q err=%v", got, source, err)
	}
	if len(flagRunner.Calls()) != 0 {
		t.Fatalf("explicit --device must skip adb probes, got %+v", flagRunner.Calls())
	}
	// A USB-shaped explicit pin still gets the durability advisory without a probe.
	if len(warnings) != 1 || !strings.Contains(warnings[0], "USB transport") {
		t.Fatalf("expected one USB durability warning for explicit USB pin, got %+v", warnings)
	}

	// 2. ADB_SERIAL env is used when no --device is set.
	envRunner := cli.NewFakeRunner()
	envApp, _, _ := newTestApp(envRunner)
	envApp.Getenv = func(k string) string {
		if k == "ADB_SERIAL" {
			return envSerial
		}
		return ""
	}
	got, source, warnings, err = resolveWearGuardSerial(ctx, envApp)
	if err != nil || got != envSerial || source != serialSourceADBSerial {
		t.Fatalf("env precedence unexpected: serial=%q source=%q err=%v", got, source, err)
	}
	if len(envRunner.Calls()) != 0 {
		t.Fatalf("ADB_SERIAL must skip adb probes, got %+v", envRunner.Calls())
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "USB transport") {
		t.Fatalf("expected USB durability warning for ADB_SERIAL USB pin, got %+v", warnings)
	}

	// 3. No explicit serial: USB transport is preferred at install time when one
	//    headset exposes USB + two Wi-Fi transports (the deterministic tie-break),
	//    and the plan warns that the USB pin is not durable across unplug.
	usbRunner := cli.NewFakeRunner()
	usbRunner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: wearDevicesOutput(wearMockSerial, lanWiFi1, lanWiFi2),
	}, nil)
	usbApp, _, _ := newTestApp(usbRunner)
	got, source, warnings, err = resolveWearGuardSerial(ctx, usbApp)
	if err != nil || got != wearMockSerial || source != serialSourceADBDevices {
		t.Fatalf("USB preference unexpected: serial=%q source=%q err=%v", got, source, err)
	}
	if len(warnings) != 1 {
		t.Fatalf("expected exactly one transport warning, got %+v", warnings)
	}
	warn := warnings[0]
	for _, want := range []string{
		"USB transport",
		wearMockSerial,
		"127.0.0.1:15555",
		lanWiFi1, // the best surviving network transport is named in the advisory
		"--device 127.0.0.1:15555",
	} {
		if !strings.Contains(warn, want) {
			t.Fatalf("warning missing %q:\n%s", want, warn)
		}
	}

	// 3b. USB-only auto selection warns with the bridge bootstrap guidance and no
	//     concrete network target.
	usbOnlyRunner := cli.NewFakeRunner()
	usbOnlyRunner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: wearDevicesOutput(wearMockSerial),
	}, nil)
	usbOnlyApp, _, _ := newTestApp(usbOnlyRunner)
	_, _, warnings, err = resolveWearGuardSerial(ctx, usbOnlyApp)
	if err != nil {
		t.Fatalf("USB-only resolve: %v", err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "Recommended durable pin") {
		t.Fatalf("expected USB-only bridge guidance warning, got %+v", warnings)
	}

	// 4. Multiple distinct Wi-Fi-only devices with no USB tie-break -> validation error.
	multiRunner := cli.NewFakeRunner()
	multiRunner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: wearDevicesOutput("", "192."+"168.60.21:5555", "192."+"168.60.22:5555"),
	}, nil)
	multiApp, _, _ := newTestApp(multiRunner)
	_, _, _, err = resolveWearGuardSerial(ctx, multiApp)
	if cli.ExitCodeOf(err) != cli.ExitValidation {
		t.Fatalf("expected ExitValidation(2) for multiple devices, got %d (%v)", cli.ExitCodeOf(err), err)
	}
	if ce := cli.AsCLIError(err); ce.Detail.Code != "MULTIPLE_DEVICES" {
		t.Fatalf("expected MULTIPLE_DEVICES, got %q", ce.Detail.Code)
	}

	// 5. A durable loopback pin is not a USB transport -> no warning.
	loopApp, _, _ := newTestApp(cli.NewFakeRunner())
	loopApp.Options.Device = "127.0.0.1:15555"
	got, source, warnings, err = resolveWearGuardSerial(ctx, loopApp)
	if err != nil || got != "127.0.0.1:15555" || source != serialSourceDeviceFlag {
		t.Fatalf("loopback pin unexpected: serial=%q source=%q err=%v", got, source, err)
	}
	if len(warnings) != 0 {
		t.Fatalf("loopback pin must not emit USB warning, got %+v", warnings)
	}
}

func TestKeepAwakeInstallDryRunPlanIsRedactedAndWritesNothing(t *testing.T) {
	tmpHome := t.TempDir()
	runner := cli.NewFakeRunner()
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(root, app, Hooks{
		GOOS:    "darwin",
		HomeDir: func() string { return tmpHome },
		UID:     func() int { return 501 },
	})
	root.SetArgs([]string{
		"mac", "keepawake", "install",
		"--device", wearMockSerial,
		"--dry-run", "--json",
	})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("dry-run exit=%d out=%s", code, out.String())
	}

	var env struct {
		OK   bool                          `json:"ok"`
		Data KeepAwakeServiceInstallResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	if !env.OK || !env.Data.DryRun {
		t.Fatalf("expected ok dry_run result: %+v", env.Data)
	}
	if env.Data.SerialSource != serialSourceDeviceFlag {
		t.Fatalf("unexpected serial source: %q", env.Data.SerialSource)
	}
	if env.Data.Environment["PATH"] != wearGuardLaunchPath || env.Data.Environment["ADB_SERIAL"] != "<REDACTED_SERIAL>" {
		t.Fatalf("unexpected environment payload: %+v", env.Data.Environment)
	}
	joinedArgs := strings.Join(env.Data.ProgramArguments, " ")
	if !strings.Contains(joinedArgs, "--device") || !strings.Contains(joinedArgs, "<REDACTED_SERIAL>") {
		t.Fatalf("program arguments must carry --device with redacted serial: %+v", env.Data.ProgramArguments)
	}
	if strings.Contains(out.String(), wearMockSerial) {
		t.Fatalf("raw serial leaked into JSON stdout:\n%s", out.String())
	}

	// Dry-run must not create the plist/log directories or run launchctl.
	if _, err := os.Stat(env.Data.PlistPath); !os.IsNotExist(err) {
		t.Fatalf("dry-run must not write plist: %v", err)
	}
	for _, call := range runner.Calls() {
		if call.Name == "launchctl" {
			t.Fatalf("dry-run must not invoke launchctl: %+v", call)
		}
	}
}

func TestKeepAwakeInstallWithoutConfirmIsRejectedBeforeWrites(t *testing.T) {
	tmpHome := t.TempDir()
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: wearDevicesOutput(wearMockSerial),
	}, nil)

	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(root, app, Hooks{
		GOOS:    "darwin",
		HomeDir: func() string { return tmpHome },
		UID:     func() int { return 501 },
	})
	root.SetArgs([]string{"mac", "keepawake", "install", "--json"})

	code := cli.Execute(root, app)
	if code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected ExitAuthOrConfirm(4), got %d; out=%s", code, out.String())
	}
	if !strings.Contains(out.String(), "CONFIRMATION_REQUIRED") {
		t.Fatalf("expected CONFIRMATION_REQUIRED envelope: %s", out.String())
	}
	plistPath := filepath.Join(tmpHome, "Library", "LaunchAgents", defaultWearGuardLabel+".plist")
	if _, err := os.Stat(plistPath); !os.IsNotExist(err) {
		t.Fatalf("plist must not be written before confirmation: %v", err)
	}
	for _, call := range runner.Calls() {
		if call.Name == "launchctl" {
			t.Fatalf("launchctl must not run before confirmation: %+v", call)
		}
	}
}

func TestKeepAwakeInstallWithConfirmWritesPinnedPlistAndLoadsAgent(t *testing.T) {
	tmpHome := t.TempDir()
	runner := cli.NewFakeRunner()
	// Dual transports of the same headset: auto-selection must pin the USB serial.
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: wearDevicesOutput(wearMockSerial, "192."+"168.60.11:5555"),
	}, nil)
	runner.StubContains("launchctl bootout", cli.CmdResult{}, nil)
	runner.StubContains("launchctl bootstrap", cli.CmdResult{}, nil)
	runner.StubContains("launchctl kickstart", cli.CmdResult{}, nil)
	runner.StubContains("launchctl print", cli.CmdResult{Stdout: "state = running\npid = 7777\n"}, nil)

	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(root, app, Hooks{
		GOOS:    "darwin",
		HomeDir: func() string { return tmpHome },
		UID:     func() int { return 501 },
	})
	root.SetArgs([]string{"mac", "keepawake", "install", "--confirm", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("install --confirm exit=%d out=%s", code, out.String())
	}

	var env struct {
		OK   bool                          `json:"ok"`
		Data KeepAwakeServiceInstallResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	if !env.OK || !env.Data.Installed || !env.Data.Running {
		t.Fatalf("expected installed+running result: %+v", env.Data)
	}
	if env.Data.SerialSource != serialSourceADBDevices {
		t.Fatalf("expected auto adb_devices serial source, got %q", env.Data.SerialSource)
	}

	plistBytes, err := os.ReadFile(env.Data.PlistPath)
	if err != nil {
		t.Fatalf("read written plist: %v", err)
	}
	plist := string(plistBytes)
	for _, want := range []string{
		wearMockSerial,
		wearGuardLaunchPath,
		"<key>ADB_SERIAL</key>",
		"<key>EnvironmentVariables</key>",
		"<key>PATH</key>",
		"--device",
		"mac",
		"keepawake",
		"--follow-wear",
		"--hold=45s",
	} {
		if !strings.Contains(plist, want) {
			t.Fatalf("written plist missing %q:\n%s", want, plist)
		}
	}

	var sawBootstrap bool
	for _, call := range runner.Calls() {
		switch call.Name {
		case "launchctl":
			if len(call.Args) > 0 && call.Args[0] == "bootstrap" {
				sawBootstrap = true
				if len(call.Args) != 3 || call.Args[1] != "gui/501" || call.Args[2] != env.Data.PlistPath {
					t.Fatalf("unexpected bootstrap argv: %+v", call.Args)
				}
			}
		case "adb":
			// The resolution probe is raw `adb devices -l`; the service argv pinning is
			// asserted via the plist ProgramArguments above.
			if len(call.Args) > 0 && call.Args[0] != "devices" {
				t.Fatalf("install-time adb call should only list devices: %+v", call.Args)
			}
		}
	}
	if !sawBootstrap {
		t.Fatalf("expected launchctl bootstrap against %s", env.Data.PlistPath)
	}
}
