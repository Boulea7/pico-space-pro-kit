package netdeck

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newTestApp(runner *cli.FakeRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var out, errOut bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &out,
		ErrOut:      &errOut,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.3.0",
	}
	return app, &out, &errOut
}

type fakeDaemon struct{ pid int }

func (f *fakeDaemon) PID() int    { return f.pid }
func (f *fakeDaemon) Stop() error { return nil }

func TestNetDeckStatusDiscoverRunAndTunnel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/health":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": true, "service": "netdeck-bridge", "version": "0.2.0",
				"mode": "live", "auto_pair_available": true,
			})
		case "/api/v1/discovery/scan":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"devices": []DiscoveredDevice{
					{ID: "mac-1", Name: "Studio Mac", Protocol: "airplay", Host: "198.51.100.10", OnboardingStatus: "LIVE_READY", HasVideo: true},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	runner := cli.NewFakeRunner()
	hooks := Hooks{HTTPClient: srv.Client()}

	// 1. status
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterNetDeckCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"netdeck", "status", "--url", srv.URL, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("status exit=%d out=%s", code, out.String())
	}
	var stEnv struct {
		OK   bool         `json:"ok"`
		Data StatusResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &stEnv); err != nil || !stEnv.Data.Reachable {
		t.Fatalf("unexpected status: %v %+v", err, stEnv)
	}

	// 2. discover
	app2, out2, _ := newTestApp(runner)
	root2 := cli.NewRootCommand(app2)
	RegisterNetDeckCommandsWithHooks(root2, app2, hooks)
	root2.SetArgs([]string{"netdeck", "discover", "--url", srv.URL, "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("discover exit=%d out=%s", code, out2.String())
	}
	var discEnv struct {
		OK   bool           `json:"ok"`
		Data DiscoverResult `json:"data"`
	}
	if err := json.Unmarshal(out2.Bytes(), &discEnv); err != nil || discEnv.Data.Count != 1 {
		t.Fatalf("unexpected discover: %v %+v", err, discEnv)
	}

	// 3. run (dry-run when offline)
	app3, out3, _ := newTestApp(runner)
	root3 := cli.NewRootCommand(app3)
	RegisterNetDeckCommandsWithHooks(root3, app3, Hooks{
		HTTPClient: srv.Client(),
		SpawnDaemon: func(ctx context.Context, bin string, args []string, detach bool) (DaemonProcess, error) {
			return &fakeDaemon{pid: 31337}, nil
		},
	})
	root3.SetArgs([]string{"netdeck", "run", "--url", "http://127.0.0.1:19477", "--daemon-bin", "/fake/netdeck-bridge", "--dry-run", "--json"})
	if code := cli.Execute(root3, app3); code != cli.ExitOK {
		t.Fatalf("run dry-run exit=%d out=%s", code, out3.String())
	}

	// 4. tunnel prefers wireless 127.0.0.1:15555 over USB
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\nPB" + "3110" + "ND00001 device model:B3110\n127.0.0.1:15555 device model:B3110\n",
	}, nil)
	runner.StubContains("reverse tcp:9477 tcp:9477", cli.CmdResult{}, nil)
	app4, out4, _ := newTestApp(runner)
	root4 := cli.NewRootCommand(app4)
	RegisterNetDeckCommandsWithHooks(root4, app4, hooks)
	root4.SetArgs([]string{"netdeck", "tunnel", "--json"})
	if code := cli.Execute(root4, app4); code != cli.ExitOK {
		t.Fatalf("tunnel exit=%d out=%s", code, out4.String())
	}
	var tunEnv struct {
		Data TunnelResult `json:"data"`
	}
	_ = json.Unmarshal(out4.Bytes(), &tunEnv)
	if tunEnv.Data.DeviceSerial != "127.0.0.1:15555" || tunEnv.Data.USBFFSWarn != "" {
		t.Fatalf("expected wireless 127.0.0.1:15555 selected with zero UsbFfs warn, got %+v", tunEnv.Data)
	}
}
