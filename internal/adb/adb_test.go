package adb

import (
	"context"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestParseDevicesAndResolveSelection(t *testing.T) {
	serial := "PB" + "3110" + "MOCK0001"
	wifiTarget := "192." + "168.50.10:5555"

	raw := strings.Join([]string{
		"List of devices attached",
		serial + "          device usb:1-1 product:swan model:B3110 device:swan transport_id:1",
		wifiTarget + "     device product:swan model:B3110 device:swan transport_id:2",
		"",
	}, "\n")

	devs := ParseDevicesOutput(raw)
	if len(devs) != 2 {
		t.Fatalf("expected 2 devices, got %d", len(devs))
	}
	if devs[0].Transport != "usb" || devs[0].Model != "B3110" {
		t.Fatalf("unexpected first device: %+v", devs[0])
	}
	if devs[1].Transport != "wifi" {
		t.Fatalf("expected wifi transport for ip:port, got: %+v", devs[1])
	}

	// Prefer single USB transport when both USB & Wi-Fi entries exist for the headset.
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{Stdout: raw}, nil)
	c := NewClient(runner, "")
	resolved, err := c.ResolveDevice(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resolved.Serial != serial || resolved.Transport != "usb" {
		t.Fatalf("expected USB device selected, got %+v", resolved)
	}

	// No devices -> ExitOffline (3)
	emptyRunner := cli.NewFakeRunner()
	emptyRunner.StubExact("adb devices -l", cli.CmdResult{Stdout: "List of devices attached\n\n"}, nil)
	_, err = NewClient(emptyRunner, "").ResolveDevice(context.Background())
	if cli.ExitCodeOf(err) != cli.ExitOffline {
		t.Fatalf("expected ExitOffline (3), got %d (%v)", cli.ExitCodeOf(err), err)
	}

	// Unauthorized device -> ExitAuthOrConfirm (4)
	unauthRunner := cli.NewFakeRunner()
	unauthRunner.StubExact("adb devices -l", cli.CmdResult{Stdout: "List of devices attached\n" + serial + " unauthorized\n"}, nil)
	_, err = NewClient(unauthRunner, "").ResolveDevice(context.Background())
	if cli.ExitCodeOf(err) != cli.ExitAuthOrConfirm {
		t.Fatalf("expected ExitAuthOrConfirm (4), got %d (%v)", cli.ExitCodeOf(err), err)
	}

	// Missing adb binary -> ExitOffline (3)
	noADB := &cli.FakeRunner{Binaries: map[string]string{}}
	_, err = NewClient(noADB, "").Devices(context.Background())
	if cli.ExitCodeOf(err) != cli.ExitOffline {
		t.Fatalf("expected ExitOffline (3) when adb missing, got %d", cli.ExitCodeOf(err))
	}
}

func TestParseWiFiStatusAndBands(t *testing.T) {
	if ParseWiFiBand(2437) != "2.4GHz" {
		t.Fatalf("expected 2.4GHz")
	}
	if ParseWiFiBand(5180) != "5GHz" {
		t.Fatalf("expected 5GHz")
	}
	if ParseWiFiBand(6175) != "6GHz" {
		t.Fatalf("expected 6GHz")
	}

	ip := "192." + "168.10.22"
	statusOut := `Wifi is enabled
Wifi is connected to "LabWiFi"
SSID: "LabWiFi", BSSID: aa:bb:cc:dd:ee:ff, RSSI: -52, Link speed: 258Mbps, Tx Link speed: 258Mbps, Frequency: 2437MHz`
	ws := ParseWiFiStatus(ip, statusOut)
	if !ws.Connected || ws.IPv4 != ip || ws.Band != "2.4GHz" || ws.FrequencyMHz != 2437 || ws.LinkSpeedMbps != 258 || ws.RSSI != -52 {
		t.Fatalf("unexpected parsed wifi status: %+v", ws)
	}
}

func TestProximityPositive(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubContains("dumpsys power", cli.CmdResult{Stdout: "  mProximityPositive=true"}, nil)
	worn, _, err := NewClient(runner, "").ProximityPositive(context.Background())
	if err != nil || !worn {
		t.Fatalf("expected worn=true, got worn=%v err=%v", worn, err)
	}
}

func TestResolveBinaryFallbackPrecedence(t *testing.T) {
	// PATH resolves bare adb -> keep the stable "adb" argv name (test stubs and exec PATH).
	pathRunner := cli.NewFakeRunner()
	if got := ResolveBinary(pathRunner); got != "adb" {
		t.Fatalf("expected bare adb when PATH resolves, got %q", got)
	}

	// Minimal launchd-style PATH with no adb on PATH but Homebrew fallback present.
	homebrew := &cli.FakeRunner{Binaries: map[string]string{
		"/opt/homebrew/bin/adb": "/opt/homebrew/bin/adb",
	}}
	if got := ResolveBinary(homebrew); got != "/opt/homebrew/bin/adb" {
		t.Fatalf("expected /opt/homebrew/bin/adb fallback, got %q", got)
	}

	// Intel Homebrew / platform-tools fallback only.
	intel := &cli.FakeRunner{Binaries: map[string]string{
		"/usr/local/bin/adb": "/usr/local/bin/adb",
	}}
	if got := ResolveBinary(intel); got != "/usr/local/bin/adb" {
		t.Fatalf("expected /usr/local/bin/adb fallback, got %q", got)
	}

	// Nothing resolvable -> last-resort bare name so ADB_NOT_FOUND remediation fires.
	missing := &cli.FakeRunner{Binaries: map[string]string{}}
	if got := ResolveBinary(missing); got != "adb" {
		t.Fatalf("expected last-resort adb name, got %q", got)
	}
}

func TestClientRunsViaFallbackAdbAndNotFoundRemediation(t *testing.T) {
	serial := "PB" + "3110" + "FALLBACK01"
	raw := strings.Join([]string{
		"List of devices attached",
		serial + "          device usb:1-1 product:swan model:B3110 device:swan transport_id:1",
		"",
	}, "\n")

	runner := &cli.FakeRunner{Binaries: map[string]string{
		"/opt/homebrew/bin/adb": "/opt/homebrew/bin/adb",
	}}
	runner.StubExact("/opt/homebrew/bin/adb devices -l", cli.CmdResult{Stdout: raw}, nil)

	c := NewClient(runner, "")
	if c.Binary != "/opt/homebrew/bin/adb" {
		t.Fatalf("expected client pinned to fallback binary, got %q", c.Binary)
	}
	devs, err := c.Devices(context.Background())
	if err != nil {
		t.Fatalf("fallback adb devices failed: %v", err)
	}
	if len(devs) != 1 || devs[0].Serial != serial || devs[0].Transport != "usb" {
		t.Fatalf("unexpected devices: %+v", devs)
	}
	calls := runner.Calls()
	if len(calls) != 1 || calls[0].Name != "/opt/homebrew/bin/adb" {
		t.Fatalf("expected exactly one recorded call via fallback path, got %+v", calls)
	}

	// No adb anywhere -> ExitOffline (3) ADB_NOT_FOUND with concrete fix hints.
	missing := &cli.FakeRunner{Binaries: map[string]string{}}
	_, err = NewClient(missing, "").Devices(context.Background())
	if cli.ExitCodeOf(err) != cli.ExitOffline {
		t.Fatalf("expected ExitOffline (3), got %d (%v)", cli.ExitCodeOf(err), err)
	}
	ce := cli.AsCLIError(err)
	if ce.Detail.Code != "ADB_NOT_FOUND" {
		t.Fatalf("expected ADB_NOT_FOUND code, got %q", ce.Detail.Code)
	}
	fullHint := ce.Detail.Message + "\n" + ce.Detail.Remediation
	if !strings.Contains(fullHint, "/opt/homebrew/bin/adb") ||
		!strings.Contains(fullHint, "/usr/local/bin/adb") ||
		!strings.Contains(ce.Detail.Remediation, "keepawake install") {
		t.Fatalf("ADB_NOT_FOUND hint must name fallback paths and the install fix: %s", fullHint)
	}
	if len(ce.Detail.NextCommands) == 0 || ce.Detail.NextCommands[0] != "spacepro doctor" {
		t.Fatalf("expected next commands starting with spacepro doctor, got %+v", ce.Detail.NextCommands)
	}
}
