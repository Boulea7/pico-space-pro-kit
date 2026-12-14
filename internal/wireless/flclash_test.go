package wireless

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestFlClashPrivateStagingCLI(t *testing.T) {
	fixture := []byte("mixed-port: 7890\nrules: [MATCH,DIRECT]\n")
	digest := fmt.Sprintf("%x", sha256.Sum256(fixture))
	path := filepath.Join(t.TempDir(), "private-profile-name.yaml")
	if err := os.WriteFile(path, fixture, 0600); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, present, readback, want string
		args                          []string
		writes, pushes                int
		code                          int
	}{
		{"status", "absent", "", "unobserved", []string{"status"}, 0, 0, 0},
		{"plan", "absent", "", "planned", []string{"stage", "--profile", path, "--dry-run"}, 0, 0, 0},
		{"confirmation", "absent", "", "CONFIRM", []string{"stage", "--profile", path}, 0, 0, cli.ExitAuthOrConfirm},
		{"new", "absent", digest, "verified", []string{"stage", "--profile", path, "--confirm"}, 3, 1, 0},
		{"repeat", digest, digest, "already_verified", []string{"stage", "--profile", path, "--confirm"}, 0, 0, 0},
		{"damaged", "absent", "wrong", "FLCLASH_VERIFY_FAILED", []string{"stage", "--profile", path, "--confirm"}, 2, 1, cli.ExitRuntime},
		{"priorConflict", "wrong", "", "FLCLASH_STAGING_CONFLICT", []string{"stage", "--profile", path, "--confirm"}, 0, 0, cli.ExitConflict},
	} {
		t.Run(test.name, func(t *testing.T) {
			runner := cli.NewFakeRunner()
			writes, pushes := 0, 0
			runner.Handler = func(_ context.Context, _ []string, _ string, args ...string) (cli.CmdResult, error) {
				out := ""
				switch {
				case strings.Join(args, " ") == "devices -l":
					out = "List of devices attached\nprivate-test-serial device model:B3110 transport_id:1"
				case len(args) == 4 && args[2] == "shell":
					q := args[3]
					switch {
					case strings.Contains(q, "pm list packages"):
						out = "installed stopped none"
					case strings.HasPrefix(q, "if [ -f "):
						out = test.present
					case strings.HasPrefix(q, "sha256sum"):
						out = test.readback
					case strings.HasPrefix(q, "umask "), strings.HasPrefix(q, "mv "), strings.HasPrefix(q, "rm -f "):
						writes++
						if !strings.Contains(q, flClashStageDir) {
							t.Fatalf("unscoped write %q", q)
						}
					default:
						t.Fatalf("unexpected device command %q", q)
					}
				case len(args) == 5 && args[2] == "push":
					pushes++
					data, err := os.ReadFile(args[3])
					if err != nil || !bytes.Equal(data, fixture) || args[3] == path || !strings.HasPrefix(args[4], flClashStageDir+"/.partial-") {
						t.Fatal("staging did not use an isolated snapshot and scoped destination")
					}
				default:
					t.Fatalf("unexpected adb command %q", args)
				}
				return cli.CmdResult{Stdout: out}, nil
			}
			app, stdout, stderr := newWirelessTestApp(runner)
			root := cli.NewRootCommand(app)
			RegisterWirelessCommands(root, app)
			root.SetArgs(append(append([]string{"wireless", "flclash"}, test.args...), "--json", "--no-redact"))
			code := cli.Execute(root, app)
			out := stdout.String() + stderr.String()
			if code != test.code || !strings.Contains(out, test.want) || writes != test.writes || pushes != test.pushes {
				t.Fatalf("exit %d output %s writes %d pushes %d", code, out, writes, pushes)
			}
			for _, private := range []string{digest, path, filepath.Base(path), "private-test-serial", string(fixture)} {
				if strings.Contains(out, private) {
					t.Fatal("private input appeared in output")
				}
			}
		})
	}
}

func TestFlClashProbeHTTPConnectAndTLS(t *testing.T) {
	endpoint := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodHead {
			t.Errorf("method %s", req.Method)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer endpoint.Close()
	roots := x509.NewCertPool()
	roots.AddCert(endpoint.Certificate())
	for _, tt := range []struct {
		name      string
		connect   int
		trust     bool
		wantHTTPS bool
	}{
		{"success", 200, true, true}, {"certificateRejected", 200, false, false}, {"proxyAuthRequired", 407, true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			runner := cli.NewFakeRunner()
			runner.AttachedHandler = func(_ context.Context, stdin io.Reader, stdout, _ io.Writer, _ string, args ...string) error {
				if strings.Join(args, " ") != "-s local-test shell -T toybox nc -w 8 127.0.0.1 7890" {
					return errors.New("unexpected transport")
				}
				buf := bufio.NewReader(stdin)
				req, err := http.ReadRequest(buf)
				if err != nil || req.Method != http.MethodConnect {
					return errors.New("missing CONNECT")
				}
				if tt.connect != 200 {
					_, err = fmt.Fprint(stdout, "HTTP/1.1 407 Proxy Authentication Required\r\nContent-Length: 0\r\n\r\n")
					return err
				}
				conn, err := net.Dial("tcp", endpoint.Listener.Addr().String())
				if err != nil {
					return err
				}
				defer conn.Close()
				if _, err = fmt.Fprint(stdout, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
					return err
				}
				go func() { _, _ = io.Copy(conn, buf) }()
				_, err = io.Copy(stdout, conn)
				return err
			}
			trust := roots
			if !tt.trust {
				trust = x509.NewCertPool()
			}
			result, err := probeFlClash(context.Background(), adb.NewClient(runner, "local-test"), runner, 7890, endpoint.URL, trust)
			if result.ProxyConnectStatus != tt.connect || result.VerifiedTLS != tt.wantHTTPS || (err == nil) != tt.wantHTTPS || result.RuleSelection != "unobserved" {
				t.Fatalf("unexpected probe %s: %+v %v", strconv.Itoa(tt.connect), result, err)
			}
			if tt.wantHTTPS && result.HTTPSStatus != 204 {
				t.Fatalf("HTTPS status %d", result.HTTPSStatus)
			}
		})
	}
}

func TestFlClashRequiresOneExplicitTargetAcrossTransports(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{Stdout: "List of devices attached\nprivate-usb device usb:1 model:B3110\nprivate-wifi:1234 device model:B3110\n"}, nil)
	runner.StubContains("pm list packages", cli.CmdResult{Stdout: "installed stopped none"}, nil)
	for _, target := range []string{"", "private-usb", "missing-private-serial"} {
		app, stdout, _ := newWirelessTestApp(runner)
		args := []string{"wireless", "flclash", "status", "--json", "--no-redact"}
		if target != "" {
			args = append(args, "--device", target)
		}
		root := cli.NewRootCommand(app)
		RegisterWirelessCommands(root, app)
		root.SetArgs(args)
		code := cli.Execute(root, app)
		if (code == cli.ExitOK) != (target == "private-usb") || strings.Contains(stdout.String(), "private-usb") || strings.Contains(stdout.String(), "private-wifi") || strings.Contains(stdout.String(), "missing-private-serial") {
			t.Fatalf("target acceptance or privacy failed (exit %d): %s", code, stdout.String())
		}
	}
}
