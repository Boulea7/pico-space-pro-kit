package wireless

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// realistic /proc/net/tcp + tcp6 sample captured in the field shape (hex
// addresses/ports, state 0A = LISTEN). Ports are encoded as hex:
// 5555=0x15B3, 2222=0x08AE, 13342=0x341E.
const procNetFixture = `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007A:15B3 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 1001 1 0000000000000000 100 0 0 10 0
   1: 00000000:08AE 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 1002 1 0000000000000000 100 0 0 10 0
   2: 00000000:341E 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 1003 1 0000000000000000 100 0 0 10 0
   3: 0100007A:15B3 0200000A:9ABC 01 00000000:00000000 00:00000000 00000000  1000        0 1004 1 0000000000000000 100 0 0 10 0
   4: 00000000000000000000000000000000:15B3 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 1005 1 0000000000000000 100 0 0 10 0
`

const mdnsFixture = "List of discovered mdns services\n" +
	"adb-R5CN0000000A._adb-tls-connect._tcp\t192.0.2.20:38451\n" +
	"adb-mock\t_adb-tls-connect._tcp\t192.0.2.21:38452\n"

func TestParseProcNetTCPListenersFixture(t *testing.T) {
	listeners := ParseProcNetTCPListeners(procNetFixture)
	// Rows 0,1,2,4 are LISTEN; row 3 is ESTABLISHED (01) and must be skipped.
	if len(listeners) != 4 {
		t.Fatalf("expected 4 listeners, got %d: %+v", len(listeners), listeners)
	}
	byKey := map[string]ListeningPort{}
	for _, l := range listeners {
		byKey[l.Proto+":"+strconv.Itoa(l.Port)] = l
	}
	if l, ok := byKey["tcp:5555"]; !ok || l.LocalAddress != "0100007A:15B3" || l.State != "0A" {
		t.Fatalf("missing loopback tcp 5555: %+v", byKey)
	}
	if l, ok := byKey["tcp:2222"]; !ok || l.LocalAddress != "00000000:08AE" {
		t.Fatalf("missing wildcard tcp 2222 (spacepro-sshd): %+v", byKey)
	}
	if _, ok := byKey["tcp:13342"]; !ok {
		t.Fatalf("missing cast port 13342: %+v", byKey)
	}
	if l, ok := byKey["tcp6:5555"]; !ok || l.LocalAddress != "00000000000000000000000000000000:15B3" {
		t.Fatalf("missing wildcard tcp6 5555: %+v", byKey)
	}
	ports := UniqueListeningPorts(listeners)
	want := []string{"2222", "5555", "13342"}
	if strings.Join(ports, ",") != strings.Join(want, ",") {
		t.Fatalf("unique sorted ports = %v, want %v", ports, want)
	}

	if got := ParseProcNetTCPListeners(""); len(got) != 0 {
		t.Fatalf("empty input must yield no listeners, got %+v", got)
	}
}

func TestParseProcNetTCPListenersGenerated(t *testing.T) {
	// Build rows dynamically to cover arbitrary hex port encoding and dedup.
	var sb strings.Builder
	sb.WriteString("  sl  local_address rem_address   st ...\n")
	ports := []int{5555, 2222, 12345, 65535}
	for i, p := range ports {
		hexPort := strings.ToUpper(fmt.Sprintf("%04X", p))
		fmt.Fprintf(&sb, "  %d: 00000000:%s 00000000:0000 0A x\n", i, hexPort)
	}
	// Duplicate same family/port (e.g. repeated table line) must dedup.
	fmt.Fprintf(&sb, "  9: 00000000:15B3 00000000:0000 0A x\n")
	// Bad port hex / out of range must be skipped.
	fmt.Fprintf(&sb, "  8: 00000000:ZZZZ 00000000:0000 0A x\n")

	listeners := ParseProcNetTCPListeners(sb.String())
	if len(listeners) != 4 {
		t.Fatalf("expected 4 unique listeners, got %d: %+v", len(listeners), listeners)
	}
	gotPorts := UniqueListeningPorts(listeners)
	if strings.Join(gotPorts, ",") != "2222,5555,12345,65535" {
		t.Fatalf("unexpected sorted ports: %v", gotPorts)
	}
}

func TestParseMDNSServicesVariants(t *testing.T) {
	entries := ParseMDNSServices(mdnsFixture)
	if len(entries) != 2 {
		t.Fatalf("expected 2 mdns entries, got %d: %+v", len(entries), entries)
	}
	if entries[0].Name != "adb-R5CN0000000A._adb-tls-connect._tcp" ||
		entries[0].Target != "192.0.2.20:38451" || entries[0].Host != "192.0.2.20" || entries[0].Port != 38451 {
		t.Fatalf("unexpected two-column entry: %+v", entries[0])
	}
	if entries[1].Name != "adb-mock _adb-tls-connect._tcp" || entries[1].Port != 38452 || entries[1].Host != "192.0.2.21" {
		t.Fatalf("unexpected three-column entry: %+v", entries[1])
	}

	// Header-only and malformed rows produce no structured entries.
	onlyHeader := "List of discovered mdns services\nfixture._adb-tls-connect._tcp\n"
	if got := ParseMDNSServices(onlyHeader); len(got) != 0 {
		t.Fatalf("header-only/portless rows must not parse as entries: %+v", got)
	}
	// IPv6 target form.
	v6 := "adb-ipv6._adb-tls-connect._tcp\t[2001:db8::1]:38451\n"
	v6Entries := ParseMDNSServices(v6)
	if len(v6Entries) != 1 || v6Entries[0].Host != "2001:db8::1" || v6Entries[0].Port != 38451 {
		t.Fatalf("ipv6 mdns target parse failed: %+v", v6Entries)
	}
}

func TestWirelessStatusParsesToyboxSafePortsAndMDNS(t *testing.T) {
	serial := "PB" + "3110" + "WIRE40001"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("cat /proc/net/tcp", cli.CmdResult{Stdout: procNetFixture}, nil)
	runner.StubExact("adb mdns services", cli.CmdResult{Stdout: mdnsFixture}, nil)

	app, stdout, _ := newWirelessTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterWirelessCommands(root, app)
	root.SetArgs([]string{"wireless", "status", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("wireless status exit=%d out=%s", code, stdout.String())
	}
	var env struct {
		OK   bool                 `json:"ok"`
		Data WirelessStatusResult `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK {
		t.Fatalf("envelope not ok: %s", stdout.String())
	}
	if strings.Join(env.Data.ListeningPorts, ",") != "2222,5555,13342" {
		t.Fatalf("listening_ports fell back/empty: %+v", env.Data.ListeningPorts)
	}
	if len(env.Data.PortDetails) != 4 {
		t.Fatalf("expected 4 port details, got %+v", env.Data.PortDetails)
	}
	if len(env.Data.MDNSEntries) != 2 || env.Data.MDNSEntries[0].Port != 38451 {
		t.Fatalf("mdns_entries not parsed: %+v", env.Data.MDNSEntries)
	}
	if len(env.Data.MDNSServices) != 2 {
		t.Fatalf("raw mdns_services lines should be preserved: %v", env.Data.MDNSServices)
	}

	// Regression guard: the device-side probe must be the toybox-safe cat,
	// never the gawk-only strtonum pipeline that silently returned nothing.
	foundProcProbe := false
	for _, call := range runner.Calls() {
		line := call.Name + " " + strings.Join(call.Args, " ")
		if strings.Contains(line, "/proc/net/tcp") {
			foundProcProbe = true
			if !strings.Contains(line, "cat /proc/net/tcp") {
				t.Fatalf("expected cat-based proc probe, got: %s", line)
			}
			if strings.Contains(line, "strtonum") || strings.Contains(line, "awk") {
				t.Fatalf("toybox-incompatible awk/strtonum probe returned: %s", line)
			}
		}
	}
	if !foundProcProbe {
		t.Fatal("status did not probe /proc/net/tcp at all")
	}
}
