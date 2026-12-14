package wireless

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newLANCheckTestRoot(runner *cli.FakeRunner, hooks lanCheckHooks) (*cli.App, *cobra.Command, *bytes.Buffer, *bytes.Buffer) {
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
	root := cli.NewRootCommand(app)
	wGroup := cli.NewGroupCommand("wireless", "wireless group", "")
	wGroup.AddCommand(newLANCheckCmdWithHooks(app, hooks))
	root.AddCommand(wGroup)
	return app, root, &out, &errOut
}

func TestWirelessLANCheckAsymmetryReversePullVPNAndNetPolicy(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\nTESTDEV001 device usb:1-1 model:B3110\n",
	}, nil)
	// Use RFC 5737 TEST-NET addresses exclusively!
	runner.StubContains("ip -4 -o addr show wlan0", cli.CmdResult{Stdout: "203.0.113.55\n"}, nil)
	runner.StubContains("cmd wifi status", cli.CmdResult{
		Stdout: "Wifi is connected to \"LabNet\"\nWifi standard: 11be\nFrequency: 2437 MHz\nLink speed: 240 Mbps\nRSSI: -54\n",
	}, nil)
	runner.StubContains("dumpsys wifi", cli.CmdResult{Stdout: ""}, nil)
	// Headset -> Host outbound TCP succeeds.
	runner.StubContains("OUTBOUND_OK", cli.CmdResult{Stdout: "OUTBOUND_OK\n"}, nil)
	// Active VpnService in dumpsys connectivity.
	runner.StubContains("dumpsys connectivity", cli.CmdResult{
		Stdout: "NetworkAgentInfo [VPN () - 104] Capabilities: TRANSPORT_VPN InterfaceName: tun0 com.follow.clash\n",
	}, nil)
	// APP_BACKGROUND netpolicy warning in dumpsys netpolicy.
	runner.StubContains("dumpsys netpolicy", cli.CmdResult{
		Stdout: "uid=10241 blockedReasons=APP_BACKGROUND (RESTRICT_BACKGROUND)\n",
	}, nil)

	// Host -> Headset inbound TCP fails (simulating Dec 9 pico-photo-portal asymmetry).
	hooks := lanCheckHooks{
		detectHostIP: func() string { return "198.51.100.10" },
		dialTCP: func(_ context.Context, addr string) error {
			return errors.New("connection refused: " + addr)
		},
	}

	app, root, out, _ := newLANCheckTestRoot(runner, hooks)
	cmdObj, _, err := root.Find([]string{"wireless", "lan-check"})
	if err != nil || cli.IsMutating(cmdObj) {
		t.Fatalf("expected wireless lan-check read-only (err=%v)", err)
	}

	root.SetArgs([]string{"wireless", "lan-check", "--host-port", "8765", "--headset-port", "8765", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, out.String())
	}

	var env struct {
		OK   bool           `json:"ok"`
		Data LANCheckReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, out.String())
	}
	d := env.Data
	if !env.OK || d.Status != "asymmetric" || !d.AsymmetryDetected || d.RecommendedTopology != "reverse-pull" {
		t.Fatalf("expected asymmetric + reverse-pull recommendation, got %+v", d)
	}
	if !d.BandBottleneck {
		t.Fatalf("expected 2.4GHz / 240Mbps band bottleneck warning, got %+v", d)
	}
	if !d.VPNActive || !d.AppBackgroundPolicy {
		t.Fatalf("expected VPNActive=true & AppBackgroundPolicy=true, got vpn=%v netpol=%v", d.VPNActive, d.AppBackgroundPolicy)
	}
}

func TestWirelessLANCheckBidirectionalCleanMLOAndValidation(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\nTESTDEV001 device usb:1-1 model:B3110\n",
	}, nil)
	runner.StubContains("ip -4 -o addr show wlan0", cli.CmdResult{Stdout: "192.0.2.21\n"}, nil)
	runner.StubContains("cmd wifi status", cli.CmdResult{
		Stdout: "Wifi is connected to \"Lab5G\"\nWifi standard: 11be\nFrequency: 5220 MHz\nLink speed: 1921 Mbps\nMloLink { state: MLO_LINK_STATE_ACTIVE, band: 5GHz, channel: 44, frequency: 5220 MHz, Rx Link speed: 1921 Mbps, Tx Link speed: 1441 Mbps, RSSI: -45 }\n",
	}, nil)
	runner.StubContains("PING_OK", cli.CmdResult{Stdout: "PING_OK\n"}, nil)
	runner.StubContains("dumpsys connectivity", cli.CmdResult{Stdout: "Active default network: 101\n"}, nil)
	runner.StubContains("dumpsys netpolicy", cli.CmdResult{Stdout: ""}, nil)

	hooks := lanCheckHooks{
		detectHostIP: func() string { return "192.0.2.10" },
		dialTCP:      func(_ context.Context, _ string) error { return nil },
	}

	app, root, out, _ := newLANCheckTestRoot(runner, hooks)
	root.SetArgs([]string{"wireless", "lan-check", "--headset-port", "3342", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, out.String())
	}

	var env struct {
		OK   bool           `json:"ok"`
		Data LANCheckReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || env.Data.Status != "ok" || env.Data.AsymmetryDetected || env.Data.BandBottleneck || env.Data.VPNActive || env.Data.AppBackgroundPolicy {
		t.Fatalf("expected clean bidirectional ok report, got %+v", env.Data)
	}
	if env.Data.TopologyVerdict != "bidirectional_ok" {
		t.Fatalf("expected bidirectional_ok, got %q", env.Data.TopologyVerdict)
	}

	// Constructor signature check: newLANCheckCmd(app) builds cleanly and rejects invalid port.
	app2, _, out2, _ := newLANCheckTestRoot(runner, hooks)
	root2 := cli.NewRootCommand(app2)
	wg2 := cli.NewGroupCommand("wireless", "wireless group", "")
	wg2.AddCommand(newLANCheckCmd(app2))
	root2.AddCommand(wg2)
	root2.SetArgs([]string{"wireless", "lan-check", "--headset-port", "99999", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation(2) for invalid port, got %d: %s", code, out2.String())
	}
}
