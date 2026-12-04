package wireless

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestDoctorPathScope(t *testing.T) {
	const shared = "100."
	for serial, want := range map[string]string{
		shared + "63.255.255:5555": "", shared + "64.0.0:5555": "private_network",
		shared + "127.255.255:5555": "private_network", shared + "128.0.0:5555": "",
		"[::ffff:" + shared + "101.102.103]:5555": "private_network", "[::1]:5555": "loopback",
		"test.local:5555": "private_network", "public.example:5555": "",
		"pair._adb-tls-pairing._tcp.": "", "connect._adb-tls-connect._tcp.local.": "private_network",
	} {
		if got := doctorPathKind(adb.Device{Serial: serial, Transport: "wifi"}); got != want {
			t.Errorf("scope for %q = %q, want %q", serial, got, want)
		}
	}
}

func TestDoctorADBPathsStaleBridgeAndVerifiedPrivateTransport(t *testing.T) {
	const target, other = "TEST-HEADSET-A", "TEST-HEADSET-B"
	const lan = "192.168."
	const ip, bridge, foreign = lan + "27.101:52525", "127.0.0.1:15555", "198.51.100.64:5555"
	listing := strings.Join([]string{
		bridge + " device model:B3110 transport_id:5",
		ip + " device model:B3110 transport_id:6",
		"[fd00::15]:5555 device model:B3110 transport_id:7",
		target + " offline transport_id:8",
		lan + "23.3:5555 unauthorized transport_id:9",
		foreign + " device model:B3110 transport_id:10",
		"emulator-5554 device transport_id:11",
		lan + "23.4:5555 device model:B3110 transport_id:12",
		lan + "23.5:5555 device model:B3110",
	}, "\n")
	serialFile := filepath.Join(t.TempDir(), "private-serial")
	if err := os.WriteFile(serialFile, []byte(target+"\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"json", "human"} {
		t.Run(format, func(t *testing.T) {
			runner := cli.NewFakeRunner()
			var calls []string
			var callsMu sync.Mutex
			dial := mockDoctorADB(t, func(ctx context.Context, addr string, id uint64) (string, error) {
				if addr != "127.0.0.1:5037" {
					t.Errorf("unregistered server %s", addr)
				}
				if d, ok := ctx.Deadline(); !ok || time.Until(d) > doctorADBTimeout {
					t.Error("missing ADB probe deadline")
				}
				callsMu.Lock()
				defer callsMu.Unlock()
				if id == 0 {
					calls = append(calls, "list")
					return listing, nil
				}
				calls = append(calls, strconv.FormatUint(id, 10))
				switch id {
				case 5:
					return "", context.DeadlineExceeded
				case 6:
					return "B3110\r\n" + doctorSerialDigest(target) + "\r\n", nil
				case 7:
					return "B3110\n" + doctorSerialDigest(other), nil
				case 12:
					return "other_model", nil
				default:
					t.Errorf("probed unexpected transport %d", id)
					return "", errors.New("unexpected transport")
				}
			})
			app, out, errOut := newWirelessTestApp(runner)
			root := cli.NewRootCommand(app)
			RegisterWirelessCommandsWithHooks(root, app, Hooks{DialADBServer: dial})
			args := []string{"wireless", "doctor", "--adb-paths", "--serial-file", serialFile, "--no-redact"}
			if format == "json" {
				args = append(args, "--json")
			}
			root.SetArgs(args)
			if code := cli.Execute(root, app); code != cli.ExitOK {
				t.Fatalf("exit %d", code)
			}
			callsMu.Lock()
			recorded := slices.Clone(calls)
			callsMu.Unlock()
			if !slices.Equal(recorded, []string{"list", "5", "6", "7", "12"}) {
				t.Fatalf("unexpected calls %v", recorded)
			}
			for _, value := range []string{target, other, ip, foreign, bridge, serialFile, "fd00::", doctorSerialDigest(target), doctorSerialDigest(other)} {
				if strings.Contains(out.String()+errOut.String(), value) {
					t.Fatal("output exposed a device or reference identifier")
				}
			}
			if format == "human" {
				if !strings.Contains(out.String(), "adb -H 127.0.0.1 -P 5037 -t 6") || !strings.Contains(out.String(), "timeout") {
					t.Fatal("missing usable transport or stale bridge status")
				}
				return
			}
			var env struct{ Data doctorADBPaths }
			if err := json.Unmarshal(out.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			got := env.Data
			if got.Server.Port != 5037 || got.SelectedADBCommand != "adb -H 127.0.0.1 -P 5037 -t 6" || got.Listing != "ok" || got.Reference != "serial_file" || got.SelectedTransportID != 6 || len(got.Paths) != 7 {
				t.Fatalf("unexpected routing decision %+v", got)
			}
			want := []struct{ kind, state, shell, identity string }{
				{"loopback", "device", "timeout", "unverified"}, {"private_network", "device", "responsive", "matched"},
				{"private_network", "device", "responsive", "different_headset"}, {"usb", "offline", "not_checked", "unverified"},
				{"private_network", "unauthorized", "not_checked", "unverified"}, {"private_network", "device", "responsive", "other_model"},
				{"private_network", "device", "missing_transport_id", "unverified"},
			}
			for i, w := range want {
				p := got.Paths[i]
				if p.Kind != w.kind || p.State != w.state || p.Shell != w.shell || p.Identity != w.identity {
					t.Fatalf("path %d: %+v", i, p)
				}
			}
		})
	}
}

func TestDoctorPathReferences(t *testing.T) {
	lan := adb.Device{Serial: "adb-private._adb-tls-connect._tcp.", Transport: "wifi", TransportID: "3", State: "device"}
	usb := adb.Device{Serial: "headset-one", Transport: "usb", TransportID: "1", State: "device"}
	usb2 := adb.Device{Serial: "headset-two", Transport: "usb", TransportID: "2", State: "device"}
	query := func(ctx context.Context, id uint64) (string, error) {
		serial := usb.Serial
		if id == 2 {
			serial = usb2.Serial
		}
		return "B3110\n" + doctorSerialDigest(serial), nil
	}
	for _, tc := range []struct {
		name, selected, reference string
		list                      []adb.Device
		id                        uint64
	}{
		{"known_usb", "", "verified_usb", []adb.Device{lan, usb}, 1},
		{"lan_without_reference", "", "none", []adb.Device{lan}, 0},
		{"two_physical_headsets", "", "multiple_usb_headsets", []adb.Device{usb, usb2, lan}, 0},
		{"explicit_existing_route", lan.Serial, "selected_transport", []adb.Device{usb2, lan}, 3},
		{"specified_route_unavailable", "missing", "selected_transport", []adb.Device{usb}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := doctorADBPaths{Reference: "none"}
			report.inspect(context.Background(), query, tc.list, "", tc.selected)
			if report.Reference != tc.reference || report.SelectedTransportID != tc.id {
				t.Fatalf("unexpected reference or selected transport %+v", report)
			}
			if tc.name == "known_usb" && report.Paths[0].Identity != "matched" {
				t.Fatal("registered mDNS route failed comparison with the cable")
			}
		})
	}
}

func TestDoctorADBPathsOfflineServerAndInvalidReference(t *testing.T) {
	app, out, _ := newWirelessTestApp(cli.NewFakeRunner())
	root := cli.NewRootCommand(app)
	dials := 0
	RegisterWirelessCommandsWithHooks(root, app, Hooks{DialADBServer: func(_ context.Context, network, address string) (net.Conn, error) {
		dials++
		if network != "tcp" || address != "127.0.0.1:5038" {
			t.Fatalf("unexpected fallback to %s %s", network, address)
		}
		return nil, errors.New("offline")
	}})
	root.SetArgs([]string{"wireless", "doctor", "--adb-server-port", "5038", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK || !strings.Contains(out.String(), `"listing_status": "unavailable"`) || len(app.Runner.(*cli.FakeRunner).Calls()) != 0 || dials != 1 {
		t.Fatalf("offline server invoked a command or returned the wrong status: %s", out)
	}
	privateDir := t.TempDir()
	for i, content := range []string{"", "one\ntwo", strings.Repeat("a", 1025)} {
		path := filepath.Join(privateDir, string(rune('a'+i)))
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := readDoctorReference(path); err == nil || strings.Contains(err.Error(), path) {
			t.Fatal("invalid identity file accepted or path disclosed")
		}
	}
}

func TestDoctorIdentityShellProducesOnlyModelAndHash(t *testing.T) {
	if _, err := exec.LookPath("sha256sum"); err != nil {
		t.Skip("host lacks Android shell's sha256sum")
	}
	const hw = "fixture-only-id"
	for _, test := range []struct{ model, want string }{
		{"B3110", "B3110\n" + doctorSerialDigest(hw)},
		{"PICO Space Pro", "B3110\n" + doctorSerialDigest(hw)},
		{"different", "other_model"},
		{"", "model_unavailable"},
	} {
		program := `getprop() { case "$1" in ro.product.model) printf %s "$FIXTURE_MODEL" ;; ro.serialno) printf %s "$FIXTURE_SERIAL" ;; esac; }
` + doctorIdentityShell
		cmd := exec.Command("sh", "-c", program)
		cmd.Env = append(os.Environ(), "FIXTURE_MODEL="+test.model, "FIXTURE_SERIAL="+hw)
		data, err := cmd.Output()
		if err != nil || strings.TrimSpace(string(data)) != test.want {
			t.Fatalf("unexpected shell output for model %q", test.model)
		}
	}
}
