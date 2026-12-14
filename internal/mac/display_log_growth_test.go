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

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestPSLogGrowthMetadata(t *testing.T) {
	for _, tc := range []struct {
		name, status string
		want         int64 // -1 means no byte or rate result
		steps        int
		rotate, cut  bool
	}{
		{"unchanged", "observed", 0, 2, false, false},
		{"append", "observed", 7, 2, false, false},
		{"rename_and_append", "observed", 13, 2, true, false},
		{"truncate_then_append", "partial", 4, 2, false, true},
		{"copy_and_truncate", "partial", 4, 2, false, true},
		{"new_active", "observed", 7, 1, false, false},
		{"no_files", "no_files", -1, 1, false, false},
		{"missing_directory", "no_files", -1, 1, false, false},
		{"unavailable_metadata", "unavailable", -1, 1, false, false},
		{"symlink", "unavailable", -1, 1, false, false},
		{"hard_links", "observed", 3, 1, false, false},
		{"active_lost", "partial", -1, 1, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			dir := psServerLogDir(home)
			current := filepath.Join(dir, "ps_server.log")
			previous := filepath.Join(dir, "ps_server.1.log")
			now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
			check := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			if tc.name != "missing_directory" {
				check(os.MkdirAll(dir, 0o700))
			}
			switch tc.name {
			case "missing_directory":
			case "no_files", "new_active":
				check(os.WriteFile(filepath.Join(dir, "ps_server.private.log"), []byte("unrelated"), 0o600))
			case "unavailable_metadata":
				check(os.Remove(dir))
				check(os.WriteFile(dir, []byte("not a directory"), 0o600))
			case "symlink":
				secret := filepath.Join(home, "private-unrelated")
				check(os.WriteFile(secret, []byte("private-contents"), 0o600))
				check(os.Symlink(secret, current))
			default:
				check(os.WriteFile(current, []byte("existing10"), 0o600))
				if tc.name == "hard_links" {
					check(os.Link(current, previous))
				}
			}
			tick := 0
			hooks := Hooks{HomeDir: func() string { return home }, Now: func() time.Time { return now }}
			hooks.Sleep = func(_ context.Context, d time.Duration) error {
				tick++
				now = now.Add(d)
				switch tc.name {
				case "append":
					check(os.Truncate(current, int64(10+tick*3+1)))
				case "rename_and_append":
					if tick == 1 {
						check(os.Truncate(current, 14))
						check(os.Rename(current, previous))
						check(os.WriteFile(current, []byte("newer!"), 0o600))
					} else {
						check(os.Truncate(current, 9))
					}
				case "truncate_then_append", "copy_and_truncate":
					if tick == 1 {
						if tc.name == "copy_and_truncate" {
							check(os.WriteFile(previous, bytes.Repeat([]byte{'x'}, 10), 0o600))
						}
						check(os.Truncate(current, 2))
					} else {
						check(os.Truncate(current, 6))
					}
				case "new_active":
					check(os.WriteFile(current, []byte("created"), 0o600))
				case "hard_links":
					check(os.Truncate(current, 13))
				case "active_lost":
					check(os.Remove(current))
				}
				return nil
			}
			got := samplePSLogGrowth(context.Background(), hooks, time.Duration(tc.steps)*time.Second)
			if got.Status != tc.status || got.Rotated != tc.rotate || got.Truncated != tc.cut || got.Elapsed != int64(tc.steps*1000) || tick != tc.steps {
				t.Fatalf("unexpected report %+v", got)
			}
			if tc.want < 0 {
				if got.Bytes != nil || got.Rate != nil {
					t.Fatal("unknown growth reported as a number")
				}
			} else if got.Bytes == nil || *got.Bytes != tc.want || got.Rate == nil || *got.Rate != float64(tc.want)/float64(tc.steps) {
				t.Fatalf("growth/rate mismatch: %+v", got)
			}
		})
	}
}

func TestPSLogGrowthCLIAndCancellation(t *testing.T) {
	for _, tc := range []struct {
		name        string
		args        []string
		waits, code int
	}{
		{"default", nil, 0, 0},
		{"existing_stream_status", []string{"--stream-status"}, 0, 0},
		{"metadata_only", []string{"--sample-log-writes", "1500ms"}, 2, 0},
		{"combined", []string{"--stream-status", "--sample-log-writes", "2s"}, 2, 0},
		{"dry_run", []string{"--dry-run", "--sample-log-writes", "5s"}, 0, 0},
		{"not_mac", []string{"--sample-log-writes", "5s"}, 0, cli.ExitRuntime},
		{"zero", []string{"--sample-log-writes=0s"}, 0, cli.ExitValidation},
		{"too_short", []string{"--sample-log-writes=750ms"}, 0, cli.ExitValidation},
		{"negative", []string{"--sample-log-writes=-1s"}, 0, cli.ExitValidation},
		{"too_long", []string{"--sample-log-writes=30.01s"}, 0, cli.ExitValidation},
		{"invalid", []string{"--sample-log-writes=second"}, 0, cli.ExitValidation},
		{"canceled", []string{"--stream-status", "--sample-log-writes", "30s"}, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			path := filepath.Join(psServerLogDir(home), "ps_server.log")
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("private log body\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			runner := cli.NewFakeRunner()
			runner.StubContains("system_profiler", cli.CmdResult{Stdout: displayFixture(t, "profiler")}, nil)
			runner.StubContains("osascript", cli.CmdResult{Stdout: displayFixture(t, "graphics")}, nil)
			app, out, errOut := newTestApp(runner)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			hooks := Hooks{GOOS: "darwin", HomeDir: func() string { return home }}
			if tc.name == "not_mac" {
				hooks.GOOS = "linux"
			}
			now := time.Unix(0, 0)
			hooks.Now = func() time.Time { return now }
			waits := 0
			hooks.Sleep = func(ctx context.Context, d time.Duration) error {
				waits++
				now = now.Add(d)
				if tc.name == "canceled" {
					cancel()
					return ctx.Err()
				}
				return nil
			}
			root := cli.NewRootCommand(app)
			RegisterMacCommandsWithHooks(root, app, hooks)
			root.SetContext(ctx)
			root.SetArgs(append([]string{"mac", "display-check", "--json", "--no-redact"}, tc.args...))
			code := cli.Execute(root, app)
			if code != tc.code || waits != tc.waits {
				t.Fatalf("exit %d/waits %d, want %d/%d: %s", code, waits, tc.code, tc.waits, out)
			}
			if (tc.code != 0 || tc.name == "dry_run" || tc.name == "not_mac") && len(runner.Calls()) != 0 {
				t.Fatal("unnecessary probe")
			}
			if strings.Contains(out.String()+errOut.String(), home) || strings.Contains(out.String()+errOut.String(), "private log body") {
				t.Fatal("private path or content exposed")
			}
			if code != 0 {
				return
			}
			var env struct{ Data displayReport }
			if err := json.Unmarshal(out.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			r := env.Data
			if tc.waits == 0 && r.LogGrowth != nil {
				t.Fatal("default or dry-run returned a sample")
			}
			switch tc.name {
			case "combined", "metadata_only":
				if r.LogGrowth == nil || r.LogGrowth.Status != "observed" || r.LogGrowth.Bytes == nil || *r.LogGrowth.Bytes != 0 {
					t.Fatal("missing genuine zero growth")
				}
				if (tc.name == "combined") != (r.Streams != nil) {
					t.Fatal("changed stream-status opt-in")
				}
				if r.Streams != nil && r.Streams.ObservedAt != streamStamp(now) {
					t.Fatal("encoder evidence did not align with the sample end")
				}
			case "canceled":
				if r.LogGrowth == nil || r.LogGrowth.Status != "canceled" || r.LogGrowth.Bytes != nil || r.Streams != nil {
					t.Fatal("canceled interval reported a measurement")
				}
			}
		})
	}
}

func TestPSLogGrowthUsesMeasuredTimeAndResumesAfterAnUnreadableInterval(t *testing.T) {
	home := t.TempDir()
	dir := psServerLogDir(home)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	current := filepath.Join(dir, "ps_server.log")
	if err := os.WriteFile(current, []byte("base"), 0o600); err != nil {
		t.Fatal(err)
	}
	n := 0
	now := time.Unix(0, 0)
	hooks := Hooks{HomeDir: func() string { return home }, Now: func() time.Time { return now }}
	hooks.Sleep = func(_ context.Context, d time.Duration) error {
		n++
		now = now.Add(d + 250*time.Millisecond)
		gap := filepath.Join(dir, "ps_server.1.log")
		if n == 1 {
			return os.Symlink("unreadable-target", gap)
		}
		if err := os.Remove(gap); err != nil {
			return err
		}
		return os.Truncate(current, 14)
	}
	r := samplePSLogGrowth(context.Background(), hooks, 2*time.Second)
	if r.Status != "partial" || r.Elapsed != 2500 || r.EndedAt != streamStamp(now) || r.Bytes == nil || *r.Bytes != 10 || r.Rate == nil || *r.Rate != 4 {
		t.Fatalf("failed to preserve observed growth across a metadata gap: %+v", r)
	}
	var out bytes.Buffer
	r.render(&out)
	if !strings.Contains(out.String(), "10 bytes over 2.50 s") || !strings.Contains(out.String(), "partial") || strings.Contains(out.String(), home) {
		t.Fatalf("human view lost sample scope: %s", &out)
	}
}

func TestDisplayStreamStatusKeepsItsResultWhenAnInventoryEndsAtCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	runner := cli.NewFakeRunner()
	runner.Handler = func(_ context.Context, _ []string, name string, _ ...string) (cli.CmdResult, error) {
		if name == "/usr/sbin/system_profiler" {
			return cli.CmdResult{Stdout: displayFixture(t, "profiler")}, nil
		}
		if name != "/usr/bin/osascript" {
			t.Fatalf("unexpected command %s", name)
		}
		cancel()
		return cli.CmdResult{Stdout: displayFixture(t, "graphics")}, nil
	}
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	home := t.TempDir()
	RegisterMacCommandsWithHooks(root, app, Hooks{GOOS: "darwin", HomeDir: func() string { return home }})
	root.SetContext(ctx)
	root.SetArgs([]string{"mac", "display-check", "--stream-status", "--json"})
	if code := cli.Execute(root, app); code != 0 {
		t.Fatalf("exit %d", code)
	}
	var env struct{ Data displayReport }
	if err := json.Unmarshal(out.Bytes(), &env); err != nil || env.Data.Streams == nil || env.Data.LogGrowth != nil {
		t.Fatal("existing stream status lost its partial result")
	}
}
