package wireless

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Each pipe models one connection to one server, including transport selection.
func mockDoctorADB(t *testing.T, answer func(context.Context, string, uint64) (string, error)) func(context.Context, string, string) (net.Conn, error) {
	t.Helper()
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		if network != "tcp" {
			t.Fatalf("network = %q", network)
		}
		client, server := net.Pipe()
		readRequest := func() string {
			var length [4]byte
			if _, err := io.ReadFull(server, length[:]); err != nil {
				t.Errorf("request length: %v", err)
				return ""
			}
			n, err := strconv.ParseUint(string(length[:]), 16, 16)
			if err != nil {
				t.Errorf("invalid request length: %v", err)
				return ""
			}
			buf := make([]byte, n)
			if _, err := io.ReadFull(server, buf); err != nil {
				t.Errorf("request body: %v", err)
				return ""
			}
			return string(buf)
		}
		go func() {
			defer server.Close()
			service := readRequest()
			var id uint64
			if service != "host:devices-l" {
				num, ok := strings.CutPrefix(service, "host:transport-id:")
				var err error
				if id, err = strconv.ParseUint(num, 10, 64); !ok || err != nil || id == 0 {
					t.Errorf("unexpected ADB service %q", service)
					return
				}
				_, _ = io.WriteString(server, "OKAY")
				if readRequest() != "shell:"+doctorIdentityShell {
					t.Error("transport switched without the fixed identity probe")
					return
				}
			}
			body, err := answer(ctx, addr, id)
			switch {
			case errors.Is(err, context.DeadlineExceeded):
				<-ctx.Done()
			case err != nil:
				_, _ = io.WriteString(server, "FAIL0000")
			case id == 0:
				_, _ = fmt.Fprintf(server, "OKAY%04x%s", len(body), body)
			default:
				_, _ = io.WriteString(server, "OKAY"+body)
			}
		}()
		return client, nil
	}
}

func TestDoctorADBServerConfiguration(t *testing.T) {
	for _, tc := range []struct {
		name, socket, host, port, flag, want string
		flagSet                              bool
	}{
		{name: "default", want: "127.0.0.1:5037"},
		{name: "port only socket", socket: "tcp:5038", want: "127.0.0.1:5038"},
		{name: "socket over legacy environment", socket: "tcp:localhost:5038", host: "remote.example", port: "9000", want: "127.0.0.1:5038"},
		{name: "IPv6 socket", socket: "tcp:[::1]:5038", want: "[::1]:5038"},
		{name: "loopback address", host: "::1", port: "5038", want: "[::1]:5038"},
		{name: "configured port", port: "5038", want: "127.0.0.1:5038"},
		{name: "explicit port over environment", socket: "tcp:remote.example:9999", flagSet: true, flag: "5038", want: "127.0.0.1:5038"},
		{name: "nonlocal name", socket: "tcp:remote.example:5038"},
		{name: "nonlocal address", host: "192.0.2.9", port: "5038"},
		{name: "unspecified", socket: "tcp:0.0.0.0:5038"},
		{name: "missing host", socket: "tcp::5038"},
		{name: "filesystem", socket: "localfilesystem:/tmp/adb"},
		{name: "bad IPv6", socket: "tcp:::1:5038"},
		{name: "bad port", port: "address"},
		{name: "no port", flagSet: true},
		{name: "zero", flagSet: true, flag: "0"},
		{name: "overflow", flagSet: true, flag: "65536"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			vars := map[string]string{"ADB_SERVER_SOCKET": tc.socket, "ANDROID_ADB_SERVER_ADDRESS": tc.host, "ANDROID_ADB_SERVER_PORT": tc.port}
			s, err := resolveDoctorADBServer(func(k string) string { return vars[k] }, tc.flag, tc.flagSet)
			if tc.want == "" {
				if err == nil {
					t.Fatal("unsafe or invalid ADB configuration was accepted")
				}
			} else if err != nil || s.address() != tc.want {
				t.Fatalf("got %+v, %v; want %s", s, err, tc.want)
			}
		})
	}
}

func TestDoctorADBServerScopesTransportID(t *testing.T) {
	const target, other = "FIXTURE-PICO-A", "FIXTURE-PICO-B"
	serialFile := filepath.Join(t.TempDir(), "reference")
	if err := os.WriteFile(serialFile, []byte(target), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, defaultSerial, socket, flag string
		port                              uint16
		selected                          uint64
	}{
		{"empty default", "", "", "", 5037, 0},
		{"another headset with the same ID", other, "", "", 5037, 0},
		{"explicit flag", other, "", "5038", 5038, 1},
		{"explicit environment", other, "tcp:127.0.0.1:5038", "", 5038, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, out, errOut := newWirelessTestApp(cli.NewFakeRunner())
			app.Getenv = func(k string) string {
				if k == "ADB_SERVER_SOCKET" {
					return tc.socket
				}
				return ""
			}
			wantAddr := fmt.Sprintf("127.0.0.1:%d", tc.port)
			dial := mockDoctorADB(t, func(_ context.Context, addr string, id uint64) (string, error) {
				if addr != wantAddr {
					t.Errorf("unexpected connection to %s", addr)
					return "", errors.New("wrong server")
				}
				serial := target
				if addr == "127.0.0.1:5037" {
					serial = tc.defaultSerial
				}
				if serial == "" {
					return "", nil
				}
				if id == 0 {
					return serial + " device model:B3110 transport_id:1\n", nil
				}
				if id != 1 {
					t.Errorf("unexpected transport %d", id)
				}
				return "B3110\n" + doctorSerialDigest(serial), nil
			})
			root := cli.NewRootCommand(app)
			RegisterWirelessCommandsWithHooks(root, app, Hooks{DialADBServer: dial})
			args := []string{"wireless", "doctor", "--serial-file", serialFile, "--json"}
			if tc.flag != "" {
				args = append(args, "--adb-server-port", tc.flag)
			} else {
				args = append(args, "--adb-paths")
			}
			root.SetArgs(args)
			if code := cli.Execute(root, app); code != cli.ExitOK {
				t.Fatalf("exit %d", code)
			}
			var env struct{ Data doctorADBPaths }
			if err := json.Unmarshal(out.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			p := env.Data
			if p.Server.address() != wantAddr || p.Listing != "ok" || p.SelectedTransportID != tc.selected {
				t.Fatalf("unexpected selection %+v", p)
			}
			if tc.selected != 0 {
				if p.SelectedADBCommand != "adb -H 127.0.0.1 -P 5038 -t 1" {
					t.Errorf("unbound transport selector %q", p.SelectedADBCommand)
				}
			} else if p.SelectedADBCommand != "" {
				t.Errorf("unexpected selector %q", p.SelectedADBCommand)
			}
			if len(app.Runner.(*cli.FakeRunner).Calls()) != 0 || strings.Contains(out.String()+errOut.String(), "FIXTURE-PICO") {
				t.Fatal("diagnostic invoked a process or leaked identity")
			}
		})
	}
}

func TestDoctorADBRejectsRemoteBeforeConnecting(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, out, errOut := newWirelessTestApp(runner)
	app.Getenv = func(k string) string {
		if k == "ADB_SERVER_SOCKET" {
			return "tcp:elsewhere.example:5038"
		}
		return ""
	}
	root := cli.NewRootCommand(app)
	RegisterWirelessCommandsWithHooks(root, app, Hooks{DialADBServer: func(context.Context, string, string) (net.Conn, error) {
		t.Fatal("attempted a connection for a remote server")
		return nil, nil
	}})
	root.SetArgs([]string{"wireless", "doctor", "--adb-paths", "--json"})
	if code := cli.Execute(root, app); code == cli.ExitOK || len(runner.Calls()) != 0 || strings.Contains(out.String()+errOut.String(), "elsewhere.example") {
		t.Fatal("remote ADB configuration was not rejected privately")
	}
}

func TestDoctorListsOnlyLocalADBListenersWithoutDialing(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.Binaries["lsof"] = "/usr/sbin/lsof"
	runner.StubExact("lsof -nP -a -u 501 -c adb -iTCP -sTCP:LISTEN -Fpcn", cli.CmdResult{Stdout: "p100\ncadb\nn127.0.0.1:5038\nn127.0.0.1:5038\nn192.0.2.9:9000\nn*:9001\np101\ncadb-helper\nn127.0.0.1:9002\np102\ncadb\nn[::1]:5037\n"}, nil)
	app, out, _ := newWirelessTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterWirelessCommandsWithHooks(root, app, Hooks{UID: func() int { return 501 }, DialADBServer: func(context.Context, string, string) (net.Conn, error) {
		t.Fatal("listener inventory dialed a port")
		return nil, nil
	}})
	root.SetArgs([]string{"wireless", "doctor", "--list-adb-servers", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("exit %d", code)
	}
	var env struct {
		Data struct{ Servers []doctorServerEndpoint }
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	want := []doctorServerEndpoint{{Host: "::1", Port: 5037}, {Host: "127.0.0.1", Port: 5038}}
	if !slices.Equal(env.Data.Servers, want) || len(runner.Calls()) != 1 {
		t.Fatalf("unexpected inventory %+v", env.Data.Servers)
	}
}
