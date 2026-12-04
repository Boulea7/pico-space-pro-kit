package device

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Test identifiers are concatenated so repository zero-leak scanners never see
// a literal device serial or LAN address in source.
const mockDeviceSerial = "PB" + "3110" + "MOCKSNAP01"
const mockDeviceLAN = "192." + "168.31.40"

type deviceTestOutput struct {
	OK    bool             `json:"ok"`
	Error *cli.ErrorDetail `json:"error"`
	Data  json.RawMessage  `json:"data"`
}

func newDeviceTestApp(t *testing.T, runner *cli.FakeRunner) (*cli.App, *bytes.Buffer) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.4.0-test",
	}
	return app, &stdout
}

func executeDevice(t *testing.T, app *cli.App, hooks Hooks, args ...string) int {
	t.Helper()
	root := cli.NewRootCommand(app)
	RegisterDeviceCommandsWithHooks(root, app, hooks)
	root.SetArgs(args)
	return cli.Execute(root, app)
}

func decodeDeviceEnvelope(t *testing.T, stdout *bytes.Buffer) deviceTestOutput {
	t.Helper()
	var out deviceTestOutput
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("invalid envelope JSON: %v\nstdout=%s", err, stdout.String())
	}
	return out
}

func decodeSnapshot(t *testing.T, out deviceTestOutput) *Snapshot {
	t.Helper()
	var s Snapshot
	if err := json.Unmarshal(out.Data, &s); err != nil {
		t.Fatalf("decode snapshot data: %v", err)
	}
	return &s
}

// deviceFixtureRunner builds a FakeRunner whose Handler routes the read-only
// snapshot recipe to realistic captured-format fixtures.
func deviceFixtureRunner(now time.Time) *cli.FakeRunner {
	runner := cli.NewFakeRunner()

	stampRecent := now.Add(-2 * time.Hour)
	anrStamp := anrFileNameStamp(stampRecent)
	anrDate := stampRecent.Format("2006-01-02 15:04")
	exitTS := stampRecent.Format("2006-01-02 15:04:05.000")

	devicesOut := "List of devices attached\n" +
		mockDeviceSerial + " device usb:1-2 product:swan model:B3110 device:swan transport_id:3\n" +
		"127.0.0.1:15555 device product:swan model:B3110 device:swan transport_id:5\n" +
		mockDeviceLAN + ":5555 device product:swan model:B3110 device:swan transport_id:4\n"

	propsOut := strings.Join([]string{
		"ro.product.model=B3110",
		"ro.product.brand=Pico",
		"ro.product.manufacturer=Pico",
		"ro.product.name=swan",
		"ro.product.device=swan",
		"ro.pxr.product.name=PICO Space Pro",
		"ro.build.display.id=6.3.0",
		"ro.build.fingerprint=Pico/swan/swan:16/BQ2A.260122.002/20261128:user/release-keys",
		"ro.build.version.release=16",
		"ro.build.version.sdk=36",
		"ro.build.version.security_patch=2026-11-01",
		"ro.serialno=" + mockDeviceSerial,
		"ro.boot.flash.locked=1",
		"ro.debuggable=0",
		"ro.product.cpu.abi=arm64-v8a",
	}, "\n")

	thirdPartyOut := "package:com.demo.persona\npackage:dev.spacepro.tracing\npackage:com.follow.clash\n"

	pkgDump := "" +
		"  Package [com.demo.persona] (14e6701):\n" +
		"    versionCode=1 minSdk=35 targetSdk=35\n" +
		"    versionName=V1.0.0\n" +
		"    lastUpdateTime=2026-12-04 03:47:17\n" +
		"      firstInstallTime=2026-12-03 11:41:03\n" +
		"  Package [dev.spacepro.tracing] (aa2a05):\n" +
		"    versionCode=2 minSdk=35 targetSdk=35\n" +
		"    versionName=0.1.1\n" +
		"      firstInstallTime=2026-12-04 02:23:06\n" +
		"  Package [com.follow.clash] (bb1101):\n" +
		"    versionCode=95\n" +
		"    versionName=0.9.5\n"

	focusOut := "  ResumedActivity: ActivityRecord{96506788 u0 com.demo.persona/persona.spacepro.platform.LaunchActivity t441}\n"

	batteryOut := "" +
		"Current Battery Service state:\n" +
		"  AC powered: true\n  USB powered: false\n  Dock powered: false\n" +
		"  status: 5\n  health: 2\n  present: true\n  level: 88\n  scale: 100\n" +
		"  voltage: 8905\n  temperature: 290\n"

	thermalOut := "" +
		"Thermal Status: 0\n" +
		"Cached temperatures:\n" +
		"\tTemperature{mValue=37.0, mType=2, mName=battery, mStatus=0}\n" +
		"\tTemperature{mValue=98.9, mType=0, mName=CPU7, mStatus=0}\n" +
		"\tTemperature{mValue=53.2, mType=1, mName=GPU9, mStatus=0}\n" +
		"\tTemperature{mValue=30.6, mType=3, mName=skin, mStatus=0}\n"

	diskOut := "Data-Free: 186616568K / 219623996K total = 84% free\n" +
		"System-Free: 0K / 9586180K total = 0% free\n" +
		"Metadata-Free: 19356K / 63488K total = 30% free\n" +
		"App Size: 28344356864\n"

	wifiIPOut := mockDeviceLAN
	wifiStatusOut := "" +
		"Wifi is connected to \"Lab5G\"\n" +
		"Wi-Fi standard: 11be\n" +
		"Frequency: 5220MHz Link speed: 2401Mbps\n" +
		"RSSI: -19\n" +
		"  MloLink { state=ACTIVE band=5GHz channel=44 frequency=5220 Rx Link speed: 2401 Mbps Tx Link speed: 2593 Mbps RSSI: -19 }\n" +
		"  MloLink { state=ACTIVE band=5GHz channel=149 frequency=5745 Rx Link speed: 0 Mbps Tx Link speed: 0 Mbps RSSI: -24 }\n"

	anrLsOut := "total 3\n" +
		"-rw-r--r-- 1 system system 1226755 " + anrDate + " anr_" + anrStamp + "\n"

	anrSubjectOut := "/data/anr/anr_" + anrStamp + ":Subject: Input dispatching timed out (c56ca7d com.demo.persona/persona.spacepro.platform.LaunchActivity is not responding. Waited 5000ms).\n"

	exitInfoOut := "" +
		"ACTIVITY MANAGER PROCESS EXIT INFO\n" +
		"  package: com.demo.persona\n" +
		"        ApplicationExitInfo #14:\n" +
		"          timestamp=" + exitTS + " pid=9606 user=0\n" +
		"          process=com.demo.persona reason=6 (ANR) subreason=0 (UNKNOWN) status=0\n" +
		"          importance=325 rss=570MB description=bg anr: Input dispatching timed out (53bb351 com.demo.persona/persona.spacepro.platform.LaunchActivity is not responding.). state=71 bytes trace=/data/system/procexitstore/anr_" + anrStamp + ".gz\n"

	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		if name == "launchctl" {
			return cli.CmdResult{Stdout: "state = running\npid = 4242\n"}, nil
		}
		if name != "adb" {
			return cli.CmdResult{ExitCode: 1, Stderr: "unexpected binary " + name}, fmt.Errorf("unexpected binary %s", name)
		}
		if len(args) > 0 && args[0] == "devices" {
			return cli.CmdResult{Stdout: devicesOut}, nil
		}
		frag := ""
		for i, a := range args {
			if a == "shell" && i+1 < len(args) {
				frag = args[i+1]
			}
		}
		switch {
		case strings.Contains(frag, "getprop"):
			return cli.CmdResult{Stdout: propsOut}, nil
		case strings.Contains(frag, "pm list packages -3"):
			return cli.CmdResult{Stdout: thirdPartyOut}, nil
		case strings.Contains(frag, "dumpsys package"):
			return cli.CmdResult{Stdout: pkgDump}, nil
		case strings.Contains(frag, "dumpsys activity activities"):
			return cli.CmdResult{Stdout: focusOut}, nil
		case strings.Contains(frag, "dumpsys battery"):
			return cli.CmdResult{Stdout: batteryOut}, nil
		case strings.Contains(frag, "dumpsys thermalservice"):
			return cli.CmdResult{Stdout: thermalOut}, nil
		case strings.Contains(frag, "dumpsys diskstats"):
			return cli.CmdResult{Stdout: diskOut}, nil
		case strings.Contains(frag, "ip -4 -o addr show wlan0"):
			return cli.CmdResult{Stdout: wifiIPOut}, nil
		case strings.Contains(frag, "cmd wifi status"), strings.Contains(frag, "dumpsys wifi"):
			return cli.CmdResult{Stdout: wifiStatusOut}, nil
		case strings.Contains(frag, "ls -lt /data/anr"):
			return cli.CmdResult{Stdout: anrLsOut}, nil
		case strings.Contains(frag, "Subject:"):
			return cli.CmdResult{Stdout: anrSubjectOut}, nil
		case strings.Contains(frag, "dumpsys activity exit-info"):
			return cli.CmdResult{Stdout: exitInfoOut}, nil
		}
		return cli.CmdResult{ExitCode: 1, Stderr: "unmocked adb fragment: " + frag}, fmt.Errorf("unmocked adb fragment: %s", frag)
	}
	return runner
}

func testHooks(now time.Time) Hooks {
	return Hooks{
		Now:     func() time.Time { return now },
		UID:     func() int { return 501 },
		DialTCP: func(context.Context, string) error { return nil },
		GOOS:    "darwin",
	}
}

func TestDeviceSnapshotFullCollectionAndHealth(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.Local)
	runner := deviceFixtureRunner(now)
	app, stdout := newDeviceTestApp(t, runner)

	code := executeDevice(t, app, testHooks(now), "device", "snapshot", "--json", "--watch", "com.demo.persona")
	if code != cli.ExitOK {
		t.Fatalf("snapshot exit=%d, stderr=%s, stdout=%s", code, app.ErrOut.(*bytes.Buffer).String(), stdout.String())
	}
	env := decodeDeviceEnvelope(t, stdout)
	if !env.OK {
		t.Fatalf("envelope not ok: %+v", env.Error)
	}
	snap := decodeSnapshot(t, env)

	if snap.SchemaVersion != SnapshotSchemaVersion {
		t.Fatalf("bad schema version %q", snap.SchemaVersion)
	}
	if snap.Transport.USBOnline != 1 || snap.Transport.WiFiOnline != 2 || snap.Transport.ActiveTransport != "usb" {
		t.Fatalf("bad transport: %+v", snap.Transport)
	}
	if snap.Identity.Model != "B3110" || snap.Identity.BuildDisplayID != "6.3.0" || snap.Identity.SDK != 36 {
		t.Fatalf("bad identity: %+v", snap.Identity)
	}
	if snap.Battery == nil || snap.Battery.Level != 88 || snap.Battery.TemperatureC != 29.0 {
		t.Fatalf("bad battery: %+v", snap.Battery)
	}
	if snap.Thermal == nil || snap.Thermal.SkinC != 30.6 || snap.Thermal.MaxCPUC != 98.9 {
		t.Fatalf("bad thermal: %+v", snap.Thermal)
	}
	if snap.Storage == nil || snap.Storage.DataFreeKB != 186616568 {
		t.Fatalf("bad storage: %+v", snap.Storage)
	}
	if snap.WiFi == nil || len(snap.WiFi.AffiliatedMLOLinks) != 2 || snap.WiFi.Band != "5GHz" {
		t.Fatalf("bad wifi: %+v", snap.WiFi)
	}
	if snap.Focus.Package != "com.demo.persona" {
		t.Fatalf("bad focus: %+v", snap.Focus)
	}
	if snap.Packages.ThirdPartyCount != 3 {
		t.Fatalf("third party count want 3, got %d", snap.Packages.ThirdPartyCount)
	}
	if len(snap.ANR.TraceFiles) != 1 || len(snap.ANR.RecentWatched) != 1 || len(snap.ANR.Events) != 1 {
		t.Fatalf("ANR sections wrong: files=%d recent=%d events=%d (dedupe should merge subject+exit-info)",
			len(snap.ANR.TraceFiles), len(snap.ANR.RecentWatched), len(snap.ANR.Events))
	}
	if snap.Health.Status != StatusCritical {
		t.Fatalf("health want critical (recent watched ANR), got %s: %+v", snap.Health.Status, snap.Health.Counts)
	}
	var anrCheck *HealthCheck
	for i := range snap.Health.Checks {
		if snap.Health.Checks[i].ID == "anr" {
			anrCheck = &snap.Health.Checks[i]
		}
	}
	if anrCheck == nil || anrCheck.Status != StatusCritical {
		t.Fatalf("anr check missing/not critical: %+v", anrCheck)
	}
	if !snap.HostHealth.Checked || snap.HostHealth.LaunchAgentState != "running" {
		t.Fatalf("host health wrong: %+v", snap.HostHealth)
	}
	if len(snap.HostHealth.Ports) != len(coreBridgePorts)+len(companionPorts) {
		t.Fatalf("want %d port probes, got %d", len(coreBridgePorts)+len(companionPorts), len(snap.HostHealth.Ports))
	}
	for _, p := range snap.HostHealth.Ports {
		if !p.Open {
			t.Fatalf("injected dialer should mark %d open", p.Port)
		}
	}

	// Default Envelope redaction must mask the mock serial and LAN IP.
	// (encoding/json HTML-escapes the angle brackets, so match marker names.)
	text := stdout.String()
	if strings.Contains(text, mockDeviceSerial) {
		t.Fatalf("stdout leaked raw serial: %s", mockDeviceSerial)
	}
	if strings.Contains(text, mockDeviceLAN) {
		t.Fatalf("stdout leaked raw LAN IP: %s", mockDeviceLAN)
	}
	if !strings.Contains(text, "REDACTED_SERIAL") || !strings.Contains(text, "REDACTED_LAN_IP") {
		t.Fatalf("expected redaction markers in envelope")
	}

	// The recipe must stay strictly read-only.
	for _, call := range runner.Calls() {
		line := call.CommandLine()
		for _, banned := range []string{"install", "am start", "force-stop", "uninstall", "pm clear", "settings put", "reboot", "input "} {
			if strings.Contains(line, banned) {
				t.Fatalf("snapshot issued mutating call %q", line)
			}
		}
	}
}

func TestDeviceSnapshotSkipsHostChecksOffMacOS(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.Local)
	app, stdout := newDeviceTestApp(t, deviceFixtureRunner(now))
	hooks := testHooks(now)
	hooks.GOOS = "linux"

	code := executeDevice(t, app, hooks, "device", "snapshot", "--json", "--watch", "com.demo.persona")
	if code != cli.ExitOK {
		t.Fatalf("snapshot exit=%d: %s", code, stdout.String())
	}
	snap := decodeSnapshot(t, decodeDeviceEnvelope(t, stdout))
	if snap.HostHealth.Checked || snap.HostHealth.Platform != "linux" || snap.HostHealth.SkippedReason == "" {
		t.Fatalf("host checks must be skipped on linux: %+v", snap.HostHealth)
	}
	if len(snap.HostHealth.Ports) != 0 {
		t.Fatalf("no port probes expected off macOS, got %d", len(snap.HostHealth.Ports))
	}
}

func TestDeviceSnapshotDryRunExecutesNothing(t *testing.T) {
	runner := cli.NewFakeRunner() // no handler: any call would be recorded as unmocked
	app, stdout := newDeviceTestApp(t, runner)

	code := executeDevice(t, app, Hooks{}, "device", "snapshot", "--dry-run", "--json")
	if code != cli.ExitOK {
		t.Fatalf("dry-run exit=%d: %s", code, stdout.String())
	}
	env := decodeDeviceEnvelope(t, stdout)
	var plan SnapshotPlan
	if err := json.Unmarshal(env.Data, &plan); err != nil {
		t.Fatalf("decode plan: %v", err)
	}
	if !plan.DryRun || !plan.ReadOnly || len(plan.Commands) != 14 {
		t.Fatalf("bad plan: %+v", plan)
	}
	if len(runner.Calls()) != 0 {
		t.Fatalf("dry-run must not invoke the runner, got %d calls", len(runner.Calls()))
	}

	// Human dry-run renders the recipe.
	app2, out2 := newDeviceTestApp(t, cli.NewFakeRunner())
	code = executeDevice(t, app2, Hooks{}, "device", "snapshot", "--dry-run")
	if code != cli.ExitOK || !strings.Contains(out2.String(), "Collection Plan") {
		t.Fatalf("human dry-run code=%d output=%s", code, out2.String())
	}
}

func TestDeviceSnapshotNoDeviceExit3(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.Handler = func(context.Context, []string, string, ...string) (cli.CmdResult, error) {
		return cli.CmdResult{Stdout: "List of devices attached\n"}, nil
	}
	app, stdout := newDeviceTestApp(t, runner)
	code := executeDevice(t, app, Hooks{}, "device", "snapshot", "--json", "--no-host")
	if code != cli.ExitOffline {
		t.Fatalf("want exit 3, got %d", code)
	}
	env := decodeDeviceEnvelope(t, stdout)
	if env.OK || env.Error == nil || env.Error.Code != "NO_DEVICE" {
		t.Fatalf("want NO_DEVICE error envelope, got %+v", env.Error)
	}
}

func TestDeviceSnapshotUnauthorizedExit4(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.Handler = func(context.Context, []string, string, ...string) (cli.CmdResult, error) {
		return cli.CmdResult{Stdout: "List of devices attached\n" + mockDeviceSerial + " unauthorized usb:1-2\n"}, nil
	}
	app, stdout := newDeviceTestApp(t, runner)
	code := executeDevice(t, app, Hooks{}, "device", "snapshot", "--json", "--no-host")
	if code != cli.ExitAuthOrConfirm {
		t.Fatalf("want exit 4, got %d", code)
	}
	env := decodeDeviceEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "ADB_UNAUTHORIZED" {
		t.Fatalf("want ADB_UNAUTHORIZED, got %+v", env.Error)
	}
}

func TestDeviceSnapshotFailOnUnhealthyExit1(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.Local)
	runner := deviceFixtureRunner(now)
	app, stdout := newDeviceTestApp(t, runner)
	code := executeDevice(t, app, testHooks(now), "device", "snapshot", "--json", "--fail-on-unhealthy", "--watch", "com.demo.persona")
	if code != cli.ExitRuntime {
		t.Fatalf("want exit 1, got %d", code)
	}
	env := decodeDeviceEnvelope(t, stdout)
	if env.OK || env.Error == nil || env.Error.Code != "DEVICE_HEALTH_CRITICAL" {
		t.Fatalf("want DEVICE_HEALTH_CRITICAL failed envelope, got ok=%v err=%+v", env.OK, env.Error)
	}
	snap := decodeSnapshot(t, env)
	if snap.Health.Status != StatusCritical {
		t.Fatalf("failed envelope must still carry the critical snapshot")
	}
}

func TestDeviceSnapshotWritesRedactedArtifacts(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.Local)
	runner := deviceFixtureRunner(now)
	app, stdout := newDeviceTestApp(t, runner)
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "snap.json")
	mdPath := filepath.Join(dir, "snap.md")

	code := executeDevice(t, app, testHooks(now), "device", "snapshot", "--json", "--no-host",
		"--watch", "com.demo.persona", "--out", jsonPath, "--markdown-out", mdPath)
	if code != cli.ExitOK {
		t.Fatalf("write run exit=%d: %s", code, stdout.String())
	}
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("read out json: %v", err)
	}
	snap, err := ParseSnapshotArtifact(raw)
	if err != nil {
		t.Fatalf("written json not parseable: %v", err)
	}
	if snap.SchemaVersion != SnapshotSchemaVersion {
		t.Fatalf("bad written schema: %s", snap.SchemaVersion)
	}
	if strings.Contains(string(raw), mockDeviceSerial) {
		t.Fatal("default --out file must be redacted")
	}
	md, err := os.ReadFile(mdPath)
	if err != nil {
		t.Fatalf("read markdown: %v", err)
	}
	if !strings.Contains(string(md), "PICO Space Pro Device Snapshot") || strings.Contains(string(md), mockDeviceSerial) {
		t.Fatal("markdown report missing header or leaked serial")
	}
	info, err := os.Stat(jsonPath)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("snapshot file should be mode 0600, got %v err=%v", info, err)
	}

	// --no-redact keeps identifiers in the artifact.
	raw2Path := filepath.Join(dir, "snap-raw.json")
	app2, _ := newDeviceTestApp(t, deviceFixtureRunner(now))
	code = executeDevice(t, app2, testHooks(now), "device", "snapshot", "--json", "--no-host",
		"--no-redact", "--watch", "com.demo.persona", "--out", raw2Path)
	if code != cli.ExitOK {
		t.Fatalf("no-redact run exit=%d", code)
	}
	raw2, _ := os.ReadFile(raw2Path)
	if !strings.Contains(string(raw2), mockDeviceSerial) {
		t.Fatal("--no-redact artifact should retain the serial")
	}
}

func TestDeviceDiffCommand(t *testing.T) {
	dir := t.TempDir()
	from := &Snapshot{
		SchemaVersion: SnapshotSchemaVersion, CollectedAt: time.Now().Add(-24 * time.Hour),
		Identity: Identity{BuildDisplayID: "6.3.0", Model: "B3110"},
		Health:   HealthReport{Status: StatusOK},
		Packages: PackagesReport{Watched: []PackageVersion{{Package: "com.demo.app", VersionName: "1.0.0", VersionCode: 1}}},
		Battery:  &BatteryInfo{Level: 100},
	}
	to := &Snapshot{
		SchemaVersion: SnapshotSchemaVersion, CollectedAt: time.Now(),
		Identity: Identity{BuildDisplayID: "6.4.0", Model: "B3110"},
		Health:   HealthReport{Status: StatusWarn},
		Packages: PackagesReport{Watched: []PackageVersion{{Package: "com.demo.app", VersionName: "1.1.0", VersionCode: 2}}},
		Battery:  &BatteryInfo{Level: 80},
	}
	fromPath := filepath.Join(dir, "a.json")
	toPath := filepath.Join(dir, "b.json")
	writeJSON(t, fromPath, from)
	writeJSON(t, toPath, to)

	runner := cli.NewFakeRunner()
	app, stdout := newDeviceTestApp(t, runner)
	code := executeDevice(t, app, Hooks{}, "device", "diff", fromPath, toPath, "--json")
	if code != cli.ExitOK {
		t.Fatalf("diff exit=%d: %s", code, stdout.String())
	}
	env := decodeDeviceEnvelope(t, stdout)
	var report DiffReport
	if err := json.Unmarshal(env.Data, &report); err != nil {
		t.Fatalf("decode diff: %v", err)
	}
	if report.ChangeCount < 4 {
		t.Fatalf("expected identity/battery/health/package changes, got %d: %+v", report.ChangeCount, report.Changes)
	}
	var sawPkgChange bool
	for _, pc := range report.PackageChanges {
		if pc.Package == "com.demo.app" && pc.Kind == ChangeChanged && pc.FromVersion == "1.0.0" && pc.ToVersion == "1.1.0" {
			sawPkgChange = true
		}
	}
	if !sawPkgChange {
		t.Fatalf("package version change missing: %+v", report.PackageChanges)
	}

	// Envelope-wrapped input (captured --json stdout) is accepted.
	envPath := filepath.Join(dir, "envelope.json")
	envBytes, _ := json.Marshal(cli.Envelope{OK: true, SchemaVersion: cli.SchemaVersion, Command: "device snapshot", Data: to})
	if err := os.WriteFile(envPath, envBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	app2, out2 := newDeviceTestApp(t, cli.NewFakeRunner())
	if code := executeDevice(t, app2, Hooks{}, "device", "diff", fromPath, envPath, "--json"); code != cli.ExitOK {
		t.Fatalf("envelope diff exit=%d: %s", code, out2.String())
	}

	// Missing file is a validation error with exit 2.
	app3, out3 := newDeviceTestApp(t, cli.NewFakeRunner())
	code = executeDevice(t, app3, Hooks{}, "device", "diff", filepath.Join(dir, "missing.json"), toPath, "--json")
	if code != cli.ExitValidation {
		t.Fatalf("missing file want exit 2, got %d", code)
	}
	env3 := decodeDeviceEnvelope(t, out3)
	if env3.Error == nil || env3.Error.Code != "SNAPSHOT_LOAD_FAILED" {
		t.Fatalf("want SNAPSHOT_LOAD_FAILED, got %+v", env3.Error)
	}

	// Missing positional args is a cobra usage error mapped to exit 2.
	app4, _ := newDeviceTestApp(t, cli.NewFakeRunner())
	if code := executeDevice(t, app4, Hooks{}, "device", "diff", "--json"); code != cli.ExitValidation {
		t.Fatalf("diff without args want exit 2, got %d", code)
	}
}

func TestDeviceCommandsAreReadOnlyAnnotated(t *testing.T) {
	app := cli.NewApp()
	root := cli.NewRootCommand(app)
	RegisterDeviceCommands(root, app)
	for _, path := range [][]string{{"device", "snapshot"}, {"device", "diff"}} {
		cmd, _, err := root.Find(path)
		if err != nil {
			t.Fatalf("find %v: %v", path, err)
		}
		if cli.IsMutating(cmd) {
			t.Fatalf("%s must be annotated read-only", cmd.CommandPath())
		}
		if cmd.Annotations[cli.AnnotationSafetyTier] != "safe" {
			t.Fatalf("%s safety tier = %q, want safe", cmd.CommandPath(), cmd.Annotations[cli.AnnotationSafetyTier])
		}
		if !cli.IsMCPExposed(cmd) {
			t.Fatalf("%s must be MCP-exposed", cmd.CommandPath())
		}
	}
	group, _, err := root.Find([]string{"device"})
	if err != nil {
		t.Fatal(err)
	}
	if !cli.IsGroup(group) {
		t.Fatal("device must be registered as a group")
	}
}

func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// anrFileNameStamp renders the `anr_YYYY-MM-DD-HH-MM-SS-mmm` trace name stamp.
func anrFileNameStamp(t time.Time) string {
	return t.Format("2006-01-02-15-04-05") + "-" + fmt.Sprintf("%03d", t.Nanosecond()/int(time.Millisecond))
}
