package wireless

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestWatchReselectAndReconnect(t *testing.T) {
	r := cli.NewFakeRunner()
	target := net.JoinHostPort(net.IPv4(127, 0, 0, 1).String(), "15555")
	samples := []string{"fixture device\n" + target + " offline", "fixture device\n" + target + " device", target + " device", target + " device"}
	n := 0
	var actions []string
	r.Handler = func(_ context.Context, _ []string, _ string, args ...string) (cli.CmdResult, error) {
		switch args[0] {
		case "devices":
			if n >= len(samples) {
				t.Fatal("extra poll")
			}
			out := samples[n]
			n++
			return cli.CmdResult{Stdout: out}, nil
		case "disconnect", "connect":
			if len(args) != 2 || args[1] != target {
				t.Fatal(args)
			}
			actions = append(actions, args[0])
			return cli.CmdResult{}, nil
		}
		return cli.CmdResult{}, fmt.Errorf("unexpected args: %v", args)
	}
	app, out, _ := newWirelessTestApp(r)
	root := cli.NewRootCommand(app)
	RegisterWirelessCommands(root, app)
	root.SetArgs([]string{"wireless", "watch", "--confirm", "--count", "3", "--interval", "1ms", "--ndjson"})
	if code := cli.Execute(root, app); code != 0 {
		t.Fatalf("%d: %s", code, out)
	}
	if strings.Join(actions, " ") != "disconnect connect" || n != 4 {
		t.Fatalf("actions %v, samples %d", actions, n)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 || strings.Contains(out.String(), target) {
		t.Fatal(out)
	}
	for i, line := range lines {
		var env struct{ Data watchState }
		if err := json.Unmarshal([]byte(line), &env); err != nil {
			t.Fatal(err)
		}
		if env.Data.Transport != []string{"usb", "wireless", "wireless"}[i] {
			t.Fatal(env)
		}
	}
}

func TestWatchDoesNotTrustConnectExitStatus(t *testing.T) {
	r := cli.NewFakeRunner()
	r.StubContains("devices -l", cli.CmdResult{}, nil)
	r.StubContains("connect bridge.test:", cli.CmdResult{Stdout: "connected"}, nil)
	app, out, _ := newWirelessTestApp(r)
	root := cli.NewRootCommand(app)
	RegisterWirelessCommands(root, app)
	root.SetArgs([]string{"wireless", "watch", "--device", "bridge.test:5555", "--confirm", "--count", "1", "--ndjson"})
	if code := cli.Execute(root, app); code != 3 || strings.Contains(out.String(), "\"online\"") {
		t.Fatalf("%d: %s", code, out)
	}
}

func TestWatchPinnedUSBOffline(t *testing.T) {
	r := cli.NewFakeRunner()
	polls := 0
	r.Handler = func(_ context.Context, _ []string, _ string, args ...string) (cli.CmdResult, error) {
		switch strings.Join(args, " ") {
		case "devices -l":
			polls++
			state := "offline"
			if polls > 1 {
				state = "device"
			}
			return cli.CmdResult{Stdout: "fixture " + state + "\nbridge.test:5555 device"}, nil
		case "-s fixture reconnect":
			return cli.CmdResult{}, nil
		default:
			t.Fatal(args)
			return cli.CmdResult{}, nil
		}
	}
	app, out, _ := newWirelessTestApp(r)
	root := cli.NewRootCommand(app)
	RegisterWirelessCommands(root, app)
	root.SetArgs([]string{"wireless", "watch", "--device", "fixture", "--confirm", "--count", "1"})
	if code := cli.Execute(root, app); code != 0 || polls != 2 || strings.Count(out.String(), "\n") != 2 || strings.Contains(out.String(), "fixture") {
		t.Fatalf("%d: %s", code, out)
	}
}
