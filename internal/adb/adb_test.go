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
