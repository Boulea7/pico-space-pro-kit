package wireless

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestWirelessStatusMLOThroughCLI(t *testing.T) {
	const status = `Wifi is enabled
Wifi is connected to "Test Radio"
WifiInfo: SSID: "Test Radio", BSSID: 02:00:00:00:00:01, Wi-Fi standard: 11be, RSSI: -42, Link speed: 258Mbps, Tx Link speed: 258Mbps, Rx Link speed: 129Mbps, Frequency: 2412MHz, AP MLO Affiliated links: [MloLink{5GHz, channel: 149, id: 0, state: MLO_LINK_STATE_ACTIVE, RSSI: -17, Rx Link speed: 0Mbps, Tx Link speed: 0Mbps, AP MAC Address: 02:00:00:00:00:02}, MloLink{5GHz, channel: 44, id: 1, state: MLO_LINK_STATE_ACTIVE, RSSI: -21, Rx Link speed: 2401Mbps, Tx Link speed: 1921Mbps, STA MAC Address: 02:00:00:00:00:03}]
other vendor diagnostics: TestPrivateValue`
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{Stdout: "List of devices attached\nradio-test-serial device model:B3110\n"}, nil)
	runner.StubContains("ip -4 -o", cli.CmdResult{Stdout: "192.0.2.9"}, nil)
	runner.StubContains("cmd wifi status", cli.CmdResult{Stdout: status}, nil)

	for _, focus := range []bool{true, false} {
		app, stdout, _ := newWirelessTestApp(runner)
		root := cli.NewRootCommand(app)
		RegisterWirelessCommands(root, app)
		args := []string{"wireless", "status", "--json", "--no-redact"}
		if focus {
			args = append(args, "--wifi-only")
		}
		root.SetArgs(args)
		if code := cli.Execute(root, app); code != cli.ExitOK {
			t.Fatalf("exit %d: %s", code, stdout.String())
		}
		var result struct {
			Data WirelessStatusResult `json:"data"`
		}
		if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		ws := result.Data.WiFi
		if ws == nil || result.Data.WiFiErrorCode != "" || ws.Band != "5GHz" || ws.Standard != "11be" || ws.FrequencyMHz != 5220 || ws.LinkSpeedMbps != 1921 ||
			ws.ReportedFrequencyMHz != 2412 || len(ws.AffiliatedMLOLinks) != 2 || result.Data.BandWarning != "" {
			t.Fatalf("effective/Android summary mismatch: %+v", ws)
		}
		first, second := ws.AffiliatedMLOLinks[0], ws.AffiliatedMLOLinks[1]
		if first.Channel != 44 || first.State != "ACTIVE" || first.RxPHYMbps == nil || *first.RxPHYMbps != 2401 ||
			second.Channel != 149 || second.RxPHYMbps == nil || *second.RxPHYMbps != 0 || second.TxPHYMbps == nil || *second.TxPHYMbps != 0 {
			t.Fatalf("per-link rates or ordering: %+v", ws.AffiliatedMLOLinks)
		}
		forbidden := []string{"Test Radio", "02:00:00", "TestPrivateValue", `"raw"`, `"ssid"`}
		if focus {
			forbidden = append(forbidden, "192.0.2.9", "radio-test-serial", `"devices"`)
			if calls := runner.Calls(); len(calls) != 3 {
				t.Fatalf("radio-only mode should read devices, wlan0 and Wi-Fi once: %+v", calls)
			}
		}
		for _, s := range forbidden {
			if strings.Contains(stdout.String(), s) {
				t.Fatalf("wireless status exposed %q", s)
			}
		}
	}
}

func TestWiFiOnlySelectionErrorOmitsIdentifier(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{Stdout: "List of devices attached\n"}, nil)
	app, stdout, _ := newWirelessTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterWirelessCommands(root, app)
	root.SetArgs([]string{"wireless", "status", "--wifi-only", "--device", "fixture-private-serial", "--no-redact", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOffline || !strings.Contains(stdout.String(), "DEVICE_NOT_FOUND") ||
		strings.Contains(stdout.String(), "fixture-private-serial") {
		t.Fatalf("expected anonymous device selection error, exit %d, %s", code, stdout.String())
	}
}

func TestWirelessStatusContinuesAfterWiFiReadFailure(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{Stdout: "List of devices attached\nradio-test-serial device model:B3110\n"}, nil)
	runner.StubContains("ip -4 -o", cli.CmdResult{Stdout: "192.0.2.9"}, nil)
	runner.StubContains("cmd wifi status", cli.CmdResult{Stdout: "SSID: PrivateFixtureNetwork"}, errors.New("broken read"))
	runner.StubContains("getprop service.adb.tcp.port", cli.CmdResult{Stdout: "service.adb.tcp.port=5555\nservice.adb.tls.port=38451"}, nil)
	runner.StubContains("ps -A -o pid,name", cli.CmdResult{Stdout: "4242 spacepro-sshd"}, nil)
	runner.StubExact("adb mdns services", cli.CmdResult{Stdout: "List of discovered mdns services\nfixture._adb-tls-connect._tcp"}, nil)

	for _, tc := range []struct {
		name string
		args []string
		exit int
		want []string
	}{
		{"full JSON", []string{"--json"}, cli.ExitOK, []string{
			`"ok": true`, `"wifi": null`, `"wifi_error_code": "ADB_SHELL_FAILED"`,
			`"adb_tls_port": "38451"`, `"sshd_running": true`, "fixture._adb-tls-connect._tcp",
		}},
		{"full terminal", nil, cli.ExitOK, []string{"unavailable (ADB_SHELL_FAILED)", "tls=38451", "running=true pid=4242", "1 discovered"}},
		{"Wi-Fi only JSON", []string{"--wifi-only", "--json"}, cli.ExitRuntime, []string{`"ok": false`, `"code": "ADB_SHELL_FAILED"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, stdout, stderr := newWirelessTestApp(runner)
			app.IsStdoutTTY = func() bool { return len(tc.args) == 0 }
			root := cli.NewRootCommand(app)
			RegisterWirelessCommands(root, app)
			root.SetArgs(append([]string{"wireless", "status", "--no-redact"}, tc.args...))
			code := cli.Execute(root, app)
			output := stdout.String() + stderr.String()
			if code != tc.exit || strings.Contains(output, "PrivateFixtureNetwork") || strings.Contains(output, `"connected": false`) {
				t.Fatalf("unexpected result, exit %d, %s", code, output)
			}
			for _, want := range tc.want {
				if !strings.Contains(output, want) {
					t.Errorf("missing %q in %s", want, output)
				}
			}
		})
	}
}
