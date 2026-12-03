package wireless

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestPrivatePickerRequiresVerifiedIdenticalAPK(t *testing.T) {
	fixture := []byte("synthetic reviewed artifact")
	digest := fmt.Sprintf("%x", sha256.Sum256(fixture))
	path := filepath.Join(t.TempDir(), "picker.apk")
	if err := os.WriteFile(path, fixture, 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name      string
		signature bool
		remote    string
		accepted  bool
	}{
		{"matches", true, digest, true}, {"differentSignedBuild", true, "different", false}, {"unsigned", false, digest, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runner := cli.NewFakeRunner()
			runner.Binaries["apksigner"] = "apksigner"
			calls := 0
			runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
				calls++
				switch name {
				case "apksigner":
					got, err := os.ReadFile(args[1])
					if args[0] != "verify" || err != nil || string(got) != string(fixture) {
						t.Fatal("signature verifier received different bytes")
					}
					if !tc.signature {
						return cli.CmdResult{}, fmt.Errorf("synthetic invalid signature")
					}
					return cli.CmdResult{}, nil
				case "adb":
					if !strings.Contains(strings.Join(args, " "), "pm path dev.spacepro.privateprofile.qa") {
						t.Fatal("unexpected command during APK verification")
					}
					return cli.CmdResult{Stdout: tc.remote}, nil
				default:
					t.Fatalf("unexpected tool %s", name)
					return cli.CmdResult{}, nil
				}
			}
			app, _, _ := newWirelessTestApp(runner)
			err := verifyPrivatePicker(context.Background(), app, adb.NewClient(runner, "fixture"), path)
			if (err == nil) != tc.accepted || (!tc.signature && calls != 1) {
				t.Fatalf("unexpected trust result %v calls %d", err, calls)
			}
		})
	}
}

func TestPrivatePickerHandoffAndCleanup(t *testing.T) {
	data := []byte("rules: [MATCH,DIRECT]\n")
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	path := filepath.Join(t.TempDir(), "private-name.yaml")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, commit, read, want string
		timeout                  time.Duration
		accepted                 bool
	}{
		{"complete", "2735", "end", "read_to_end", time.Second, true},
		{"closed", "2735", "closed", "opened_and_closed", time.Second, true},
		{"busy", "occupied", "", "", time.Second, false},
		{"mismatch", "mismatch", "", "", time.Second, false},
		{"noPicker", "2735", "waiting", "", 15 * time.Millisecond, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runner := cli.NewFakeRunner()
			cleaned, streamed := false, false
			runner.AttachedHandler = func(_ context.Context, stdin io.Reader, stdout, stderr io.Writer, _ string, args ...string) error {
				got, err := io.ReadAll(stdin)
				cmd := strings.Join(args, " ")
				if err != nil || string(got) != string(data) || !strings.Contains(cmd, "run-as "+privatePickerPackage) || !strings.Contains(cmd, "umask 077") || strings.Contains(cmd, "Download") {
					t.Fatal("private stdin handoff failed")
				}
				streamed = true
				return nil
			}
			runner.Handler = func(_ context.Context, _ []string, _ string, args ...string) (cli.CmdResult, error) {
				cmd := strings.Join(args, " ")
				switch {
				case strings.Contains(cmd, "rmdir files/.pickup-lock; fi; rm -f "):
					cleaned = true
				case strings.Contains(cmd, "mkdir files/.pickup-lock"):
					if !streamed || !strings.Contains(cmd, digest) {
						t.Fatal("unguarded file handoff")
					}
					return cli.CmdResult{Stdout: tc.commit}, nil
				case strings.Contains(cmd, "files/end-2735"):
					return cli.CmdResult{Stdout: tc.read}, nil
				default:
					t.Fatalf("unexpected shell command %q", cmd)
				}
				return cli.CmdResult{}, nil
			}
			app, stdout, stderr := newWirelessTestApp(runner)
			result, err := handoffFlClashPicker(context.Background(), app, adb.NewClient(runner, "fixture"), path, digest, tc.timeout)
			if (err == nil) != tc.accepted || result != tc.want || !cleaned || !streamed {
				t.Fatalf("outcome %q %v cleanup %v", result, err, cleaned)
			}
			output := stdout.String() + stderr.String()
			if strings.Contains(output, string(data)) || strings.Contains(output, digest) || strings.Contains(output, path) {
				t.Fatal("private content entered output")
			}
		})
	}
}
