package adb

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestMLOUsesPerLinkBandEvidence(t *testing.T) {
	const prefix = "Frequency: 2412MHz, Link speed: 258Mbps, AP MLO Affiliated links: "
	for _, tc := range []struct {
		name, link, band, source string
		mhz                      int
	}{
		{"channel alone", "MloLink{channel: 149, state: MLO_LINK_STATE_ACTIVE}", "unknown", "active_mlo", 0},
		{"band alone", "MloLink{6GHz, state: ACTIVE}", "unknown", "active_mlo", 0},
		{"per-link frequency", "MloLink{Frequency: 5975 MHz, state: ACTIVE}", "6GHz", "active_mlo", 5975},
		{"6 GHz channel 149", "MloLink{6GHz, channel: 149, state: ACTIVE}", "6GHz", "active_mlo", 6695},
		{"6 GHz special channel", "MloLink{6GHz, channel: 2, state: ACTIVE}", "6GHz", "active_mlo", 5935},
		{"2.4 GHz channel 2", "MloLink{2.4GHz, channel: 2, state: ACTIVE}", "2.4GHz", "active_mlo", 2417},
		{"invalid channel pair", "MloLink{2.4GHz, channel: 149, state: ACTIVE}", "unknown", "active_mlo", 0},
		{"conflicting link fields", "MloLink{6GHz, channel: 149, Frequency: 5745 MHz, state: ACTIVE}", "unknown", "active_mlo", 0},
		{"invalid frequency", "MloLink{Frequency: 7123MHz, state: ACTIVE}", "unknown", "active_mlo", 0},
		{"only inactive links", "MloLink{6GHz, channel: 149, state: IDLE}", "unknown", "unavailable", 0},
		{"active alongside idle", "MloLink{6GHz, channel: 149, state: IDLE}, MloLink{5GHz, channel: 44, state: ACTIVE}", "5GHz", "active_mlo", 5220},
		{"multiple active bands", "MloLink{5GHz, channel: 149, state: ACTIVE}, MloLink{6GHz, channel: 149, state: ACTIVE}", "mixed", "active_mlo", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ws := ParseWiFiStatus("", prefix+tc.link)
			if ws.Band != tc.band || ws.FrequencyMHz != tc.mhz || ws.BandSource != tc.source || ws.LinkSpeedMbps != 0 {
				t.Fatalf("unexpected effective radio: %+v", ws)
			}
			if ws.ReportedFrequencyMHz != 2412 || len(ws.AffiliatedMLOLinks) == 0 {
				t.Fatalf("lost Android or MLO record: %+v", ws)
			}
		})
	}
}

func TestWiFiUnknownRatesAndOlderFirmware(t *testing.T) {
	ws := ParseWiFiStatus("", "Frequency: 5745MHz, Max Supported Tx Link speed: 2401Mbps, Tx Link speed: 866Mbps, Rx Link speed: -1Mbps")
	if ws.Band != "5GHz" || ws.BandSource != "reported_frequency" || ws.LinkSpeedMbps != 866 || ws.ReportedRxPHYMbps != nil {
		t.Fatalf("unexpected non-MLO fallback: %+v", ws)
	}
	single := ParseWiFiStatus("", "Frequency: 5745MHz, Link speed: 0Mbps")
	if single.ReportedLinkMbps == nil || *single.ReportedLinkMbps != 0 || single.ReportedTxPHYMbps != nil {
		t.Fatalf("legacy link speed zero became unavailable: %+v", single)
	}

	ws = ParseWiFiStatus("", "MloLink{5GHz, channel: 44, state: ACTIVE, Rx Link speed: 0Mbps, Tx Link speed: -1Mbps, RSSI: -127}")
	link := ws.AffiliatedMLOLinks[0]
	if link.RxPHYMbps == nil || *link.RxPHYMbps != 0 || link.TxPHYMbps != nil || link.RSSIDBm != nil {
		t.Fatalf("unknown values must remain distinguishable from zero: %+v", link)
	}
}

func TestWiFiUsesCurrentDumpsysRecordWhenNeeded(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubContains("ip -4 -o", cli.CmdResult{}, nil)
	runner.StubContains("cmd wifi status", cli.CmdResult{Stdout: "Wi-Fi standard: 11be, Frequency: 2412MHz"}, nil)
	runner.StubContains("dumpsys wifi", cli.CmdResult{Stdout: "mWifiInfo SSID: <unknown ssid>, Supplicant state: COMPLETED, Wi-Fi standard: 11be, Frequency: 2412MHz, AP MLO Affiliated links: [MloLink{5GHz, channel: 44, state: MLO_LINK_STATE_ACTIVE}]"}, nil)
	ws, err := NewClient(runner, "").WiFiStatus(context.Background())
	if err != nil || !ws.Connected || ws.Band != "5GHz" || ws.FrequencyMHz != 5220 {
		t.Fatalf("current mWifiInfo fallback: %+v, %v", ws, err)
	}

	disabled := cli.NewFakeRunner()
	disabled.StubContains("ip -4 -o", cli.CmdResult{Stdout: "192.0.2.1"}, nil)
	disabled.StubContains("cmd wifi status", cli.CmdResult{Stdout: "Wifi is enabled\nWifi is not connected"}, nil)
	ws, err = NewClient(disabled, "").WiFiStatus(context.Background())
	if err != nil || ws.Connected || ws.Band != "unknown" || len(disabled.Calls()) != 2 {
		t.Fatalf("disconnected snapshot: %+v, %v", ws, err)
	}
}

func TestWiFiSelectsPrimaryClientAndRedactsFailure(t *testing.T) {
	const record = "Wi-Fi standard: 11be, Frequency: 2412MHz, MloLink{5GHz, channel: 44, state: ACTIVE}"
	const multi = "==== ClientModeManager instance: secondary ====\nWifi is not connected\n" +
		"==== ClientModeManager instance: ROLE_CLIENT_PRIMARY ====\nWifi is connected to \"Test\"\nWifiInfo: " +
		record + "\nNetworkCapabilities: " + record
	runner := cli.NewFakeRunner()
	runner.StubContains("ip -4 -o", cli.CmdResult{}, nil)
	runner.StubContains("cmd wifi status", cli.CmdResult{Stdout: multi}, nil)
	ws, err := NewClient(runner, "").WiFiStatus(context.Background())
	if err != nil || !ws.Connected || ws.Band != "5GHz" || len(ws.AffiliatedMLOLinks) != 1 {
		t.Fatalf("expected only primary WifiInfo: %+v, %v", ws, err)
	}

	broken := cli.NewFakeRunner()
	broken.StubContains("ip -4 -o", cli.CmdResult{}, nil)
	broken.StubContains("cmd wifi status", cli.CmdResult{Stdout: "SSID: TestPrivateValue, device offline"}, errors.New("exit 1"))
	_, err = NewClient(broken, "").WiFiStatus(context.Background())
	if cli.ExitCodeOf(err) != cli.ExitOffline || strings.Contains(err.Error(), "TestPrivateValue") {
		t.Fatalf("expected a sanitized offline error, got %v", err)
	}
}
