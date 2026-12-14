package mac

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newPSServerCheckTestRoot(runner cli.CommandRunner, hooks Hooks) (*cli.App, *cobra.Command, *bytes.Buffer, *bytes.Buffer) {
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
	macGroup := cli.NewGroupCommand("mac", "mac group", "")
	macGroup.AddCommand(newPSServerCheckCmd(app, hooks))
	root.AddCommand(macGroup)
	return app, root, &out, &errOut
}

func TestMacPSServerCheckDetectsAllFourPitfalls(t *testing.T) {
	homeDir := t.TempDir()
	logDir := psServerLogDir(homeDir)
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Build a ps_server.log containing VideoToolboxEncoder proactive_drop deadlock AND idle spam density (>1 MB/s over 2s).
	var logBuf strings.Builder
	logBuf.WriteString("[2026-12-15 01:00:00.000] VideoToolboxEncoder::SessionCallback dropped nullptr frame without incrementing completed_seq\n")
	logBuf.WriteString("[2026-12-15 01:00:00.500] VideoToolboxEncoder proactive_drop submitted_seq=101 completed_seq=99\n")
	logBuf.WriteString("[2026-12-15 01:00:01.000] VideoToolboxEncoder proactive_drop submitted_seq=103 completed_seq=99\n")
	// Add ~2.4 MB of idle broadcast log spam across 2 seconds -> ~1.2 MB/s while 0 active encoders!
	padLine := "[2026-12-15 01:00:01.500] discovery broadcast loop idle tick " + strings.Repeat("x", 900) + "\n"
	for range 2600 {
		logBuf.WriteString(padLine)
	}
	logBuf.WriteString("[2026-12-15 01:00:02.000] discovery broadcast loop end\n")
	if err := os.WriteFile(filepath.Join(logDir, "ps_server.log"), []byte(logBuf.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	runner := cli.NewFakeRunner()
	// 2. Phantom PICO Display (non-virtual physical DP display left behind with HPD stuck high).
	runner.StubContains("SPDisplaysDataType", cli.CmdResult{
		Stdout: `{
			"SPDisplaysDataType": [{
				"spdisplays_ndrvs": [
					{
						"_name": "Studio Display",
						"_spdisplays_pixels": "5120 x 2880",
						"spdisplays_connection_type": "spdisplays_displayport",
						"spdisplays_online": "spdisplays_yes"
					},
					{
						"_name": "PICO Display",
						"_spdisplays_pixels": "3840 x 2160",
						"spdisplays_refresh_rate": "90 Hz",
						"spdisplays_connection_type": "spdisplays_displayport",
						"spdisplays_online": "spdisplays_yes"
					}
				]
			}]
		}`,
	}, nil)

	// 3. USB 2.0 480Mbps downgrade on PICO VID 0x2d40 (matching ParseUSBProfilerJSON schema).
	runner.StubContains("SPUSBDataType", cli.CmdResult{
		Stdout: `{
			"SPUSBDataType": [{
				"_name": "USB31Bus",
				"devices": [{
					"_name": "PICO Space Pro",
					"vendor_id": "0x2d40",
					"product_id": "0x00c5",
					"speed": 480000000
				}]
			}]
		}`,
	}, nil)

	// 4b. Stale PICO Connect version 20.6.7 build 2 (< 20.6.7 (4) hotfix).
	runner.StubContains("CFBundleShortVersionString", cli.CmdResult{Stdout: "20.6.7\n"}, nil)
	runner.StubContains("CFBundleVersion", cli.CmdResult{Stdout: "2\n"}, nil)

	hooks := Hooks{
		GOOS:       "darwin",
		HomeDir:    func() string { return homeDir },
		Now:        func() time.Time { return time.Date(2026, 12, 15, 1, 0, 5, 0, time.UTC) },
		PathExists: func(p string) bool { return strings.Contains(p, "PICO Connect.app") },
	}

	app, root, out, _ := newPSServerCheckTestRoot(runner, hooks)
	cmdObj, _, err := root.Find([]string{"mac", "ps-server-check"})
	if err != nil || cli.IsMutating(cmdObj) {
		t.Fatalf("expected mac ps-server-check read-only (err=%v)", err)
	}

	root.SetArgs([]string{"mac", "ps-server-check", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, out.String())
	}

	var env struct {
		OK   bool                `json:"ok"`
		Data PSServerCheckReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, out.String())
	}
	d := env.Data
	if !env.OK || d.Status != "fail" {
		t.Fatalf("expected status=fail when pitfalls present, got %+v", d)
	}
	if !d.Deadlock.DeadlockDetected || d.Deadlock.ProactiveDropCount != 2 {
		t.Fatalf("expected VideoToolboxEncoder deadlock with 2 proactive_drop hits, got %+v", d.Deadlock)
	}
	if !d.PhantomDisplay.PhantomDisplayDetected || len(d.PhantomDisplay.PhantomDisplays) != 1 {
		t.Fatalf("expected phantom PICO Display detected, got %+v", d.PhantomDisplay)
	}
	if !d.USB.USB2DowngradeDetected {
		t.Fatalf("expected USB 2.0 480Mbps downgrade detected, got %+v", d.USB)
	}
	if !d.LogSpam.LogSpamDetected {
		t.Fatalf("expected idle log spam detected, got %+v", d.LogSpam)
	}
	if !d.Version.StaleVersionDetected || d.Version.ShortVersion != "20.6.7" || d.Version.BundleVersion != "2" {
		t.Fatalf("expected stale version 20.6.7 (2) detected, got %+v", d.Version)
	}
}

func TestMacPSServerCheckHealthySetupAndVersionComparator(t *testing.T) {
	homeDir := t.TempDir()
	logDir := psServerLogDir(homeDir)
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(logDir, "ps_server.log"), []byte(
		"[2026-12-15 01:00:00.000] [1234|0x1]video_stream_encoder.cpp: LogEncodeCallbackStats: video_info_encoder this=0xabc interval_ms=1000 frame_count=90\n"+
			"[2026-12-15 01:00:10.000] steady streaming heartbeat\n",
	), 0o644); err != nil {
		t.Fatal(err)
	}

	runner := cli.NewFakeRunner()
	// Virtual PICO Streaming Display must NOT false-positive as phantom DP PICO Display!
	runner.StubContains("SPDisplaysDataType", cli.CmdResult{
		Stdout: `{
			"SPDisplaysDataType": [{
				"spdisplays_ndrvs": [{
					"_name": "PICO Streaming Display",
					"_spdisplays_pixels": "3840 x 2160",
					"spdisplays_refresh_rate": "90 Hz",
					"spdisplays_connection_type": "spdisplays_virtual",
					"spdisplays_online": "spdisplays_yes"
				}]
			}]
		}`,
	}, nil)
	runner.StubContains("SPUSBDataType", cli.CmdResult{
		Stdout: `{
			"SPUSBDataType": [{
				"_name": "USB31Bus",
				"devices": [{
					"_name": "PICO Space Pro",
					"vendor_id": "0x2d40",
					"product_id": "0x00c5",
					"speed": 10000000000
				}]
			}]
		}`,
	}, nil)
	runner.StubContains("CFBundleShortVersionString", cli.CmdResult{Stdout: "20.6.7\n"}, nil)
	runner.StubContains("CFBundleVersion", cli.CmdResult{Stdout: "4\n"}, nil)

	hooks := Hooks{
		GOOS:       "darwin",
		HomeDir:    func() string { return homeDir },
		Now:        func() time.Time { return time.Date(2026, 12, 15, 1, 0, 15, 0, time.UTC) },
		PathExists: func(p string) bool { return strings.Contains(p, "PICO Connect.app") },
		Sleep:      func(_ context.Context, _ time.Duration) error { return nil },
	}

	app, root, out, _ := newPSServerCheckTestRoot(runner, hooks)
	root.SetArgs([]string{"mac", "ps-server-check", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, out.String())
	}

	var env struct {
		OK   bool                `json:"ok"`
		Data PSServerCheckReport `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	d := env.Data
	if !env.OK || d.Status != "ok" || d.Deadlock.DeadlockDetected || d.PhantomDisplay.PhantomDisplayDetected || d.USB.USB2DowngradeDetected || d.LogSpam.LogSpamDetected || d.Version.StaleVersionDetected {
		t.Fatalf("expected all-clear ok report, got %+v", d)
	}
	if d.PhantomDisplay.VirtualStreamingCount != 1 {
		t.Fatalf("expected 1 virtual streaming display counted, got %+v", d.PhantomDisplay)
	}

	// Verify version comparator boundary cases.
	cases := []struct {
		short, build string
		wantStale    bool
	}{
		{"20.6.6", "9", true},
		{"20.6.7", "1", true},
		{"20.6.7", "3", true},
		{"20.6.7 (3)", "", true},
		{"20.6.7", "4", false},
		{"20.6.7 (4)", "", false},
		{"20.6.7.9", "", false},
		{"20.7.3", "1", false},
		{"20.7.5", "", false},
	}
	for _, tc := range cases {
		if got := isStalePICOConnectVersion(tc.short, tc.build); got != tc.wantStale {
			t.Errorf("isStalePICOConnectVersion(%q, %q) = %v, want %v", tc.short, tc.build, got, tc.wantStale)
		}
	}
}
