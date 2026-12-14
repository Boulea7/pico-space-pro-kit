package mac

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const doctorFixtureDir = "testdata/connectdoctor"

func doctorFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(doctorFixtureDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return string(b)
}

// doctorFixtureConfig selects the captured real-output fixtures used by the
// FakeExec runner. Empty fields fall back to the healthy baseline fixtures.
type doctorFixtureConfig struct {
	USBProfiler string // raw system_profiler SPUSBDataType -json
	IOREG       string // raw ioreg -p IOUSB -l -w0
	TB          string // raw SPThunderboltDataType -json
	ADBDevices  string // raw adb devices -l
	Headset     string // raw dumpsys package picostreamassistant
	FWGlobal    string // socketfilterfw --getglobalstate
	FWList      string // socketfilterfw --listapps
	PGConnect   string // pgrep -fl "PICO Connect.app|/ps_server"
	PGPDC       string // pgrep -fl "PICO Developer Center" (empty = not running)
	Codesign    string // codesign -dv combined output
	TCC         string // sqlite3 TCC.db output (empty = unreadable -> manual checklist)
	DisplayAgg  string // Envelope JSON of mac display-check --json
	AudioAgg    string // Envelope JSON of mac audio-guard audit --json
	WirelessAgg string // Envelope JSON of wireless status --json
}

func healthyDoctorFixtureConfig(t *testing.T) doctorFixtureConfig {
	t.Helper()
	return doctorFixtureConfig{
		USBProfiler: doctorFixture(t, "usb_profiler_pid00c5_10g.json"),
		IOREG:       doctorFixture(t, "ioreg_io_usb_pico_c5.txt"),
		TB:          doctorFixture(t, "thunderbolt.json"),
		ADBDevices:  doctorFixture(t, "adb_devices_device_usb.txt"),
		Headset:     doctorFixture(t, "dumpsys_picostreamassistant.txt"),
		FWGlobal:    doctorFixture(t, "firewall_global_on.txt"),
		FWList:      doctorFixture(t, "firewall_listapps_pico_allow.txt"),
		PGConnect:   doctorFixture(t, "pgrep_pico_connect.txt"),
		PGPDC:       "", // PICO Developer Center not running in the healthy baseline
		Codesign:    doctorFixture(t, "codesign_pico.txt"),
		TCC:         "",
		DisplayAgg:  doctorFixture(t, "agg_display_3x4k90.json"),
		AudioAgg:    doctorFixture(t, "agg_audio_ok.json"),
		WirelessAgg: doctorFixture(t, "agg_wireless_5g.json"),
	}
}

// newDoctorFixtureRunner injects captured command outputs through the same
// cli.CommandRunner seam the production collectors use. No real subprocess is
// ever spawned for the collector commands; sibling aggregates are intercepted
// by their argument signature because the runner name is the test binary.
func newDoctorFixtureRunner(cfg doctorFixtureConfig) *cli.FakeRunner {
	r := cli.NewFakeRunner()
	r.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		joined := strings.Join(args, " ")
		cmdline := name + " " + joined
		switch {
		case name == "sw_vers":
			return cli.CmdResult{Stdout: "27.0.1\n"}, nil
		case name == "uname":
			return cli.CmdResult{Stdout: "arm64\n"}, nil
		case name == "system_profiler" && len(args) > 0 && args[0] == "SPUSBDataType":
			return cli.CmdResult{ExitCode: 0, Stdout: cfg.USBProfiler}, nil
		case name == "ioreg":
			return cli.CmdResult{ExitCode: 0, Stdout: cfg.IOREG}, nil
		case name == "system_profiler" && strings.Contains(joined, "SPThunderboltDataType"):
			return cli.CmdResult{ExitCode: 0, Stdout: cfg.TB}, nil
		case name == "mdfind":
			return cli.CmdResult{ExitCode: 0, Stdout: ""}, nil
		case name == "defaults" && len(args) >= 2 && args[0] == "read":
			switch {
			case strings.Contains(args[1], "PICO Connect.app"):
				return cli.CmdResult{Stdout: "20.6.7\n"}, nil
			case strings.Contains(args[1], "PICO Streaming Service.app"):
				return cli.CmdResult{Stdout: "2.5.6.7\n"}, nil
			case strings.Contains(args[1], "PICO Developer Center.app"):
				return cli.CmdResult{Stdout: "1.5.1\n"}, nil
			}
			return cli.CmdResult{ExitCode: 1, Stderr: "unexpected plist path"}, fmt.Errorf("unexpected defaults path %q", args[1])
		case name == "adb" && len(args) > 0 && args[0] == "devices":
			return cli.CmdResult{ExitCode: 0, Stdout: cfg.ADBDevices}, nil
		case name == "adb" && strings.Contains(cmdline, "dumpsys package"):
			return cli.CmdResult{ExitCode: 0, Stdout: cfg.Headset}, nil
		case name == "/usr/libexec/ApplicationFirewall/socketfilterfw" && strings.Contains(joined, "--getglobalstate"):
			return cli.CmdResult{ExitCode: 0, Stdout: cfg.FWGlobal}, nil
		case name == "/usr/libexec/ApplicationFirewall/socketfilterfw" && strings.Contains(joined, "--listapps"):
			return cli.CmdResult{ExitCode: 0, Stdout: cfg.FWList}, nil
		case name == "pgrep":
			pattern := ""
			if len(args) >= 2 {
				pattern = args[len(args)-1]
			}
			if strings.Contains(pattern, "Developer Center") {
				return cli.CmdResult{ExitCode: 0, Stdout: cfg.PGPDC}, nil
			}
			return cli.CmdResult{ExitCode: 0, Stdout: cfg.PGConnect}, nil
		case name == "codesign":
			// codesign prints identity details on stderr.
			return cli.CmdResult{ExitCode: 0, Stderr: cfg.Codesign}, nil
		case name == "sqlite3":
			if cfg.TCC != "" {
				return cli.CmdResult{ExitCode: 0, Stdout: cfg.TCC}, nil
			}
			return cli.CmdResult{ExitCode: 1, Stderr: "Error: unable to open database file"},
				fmt.Errorf("sqlite3: unable to open TCC.db")
		case strings.Contains(joined, "display-check"):
			return cli.CmdResult{ExitCode: 0, Stdout: cfg.DisplayAgg}, nil
		case strings.Contains(joined, "audio-guard"):
			return cli.CmdResult{ExitCode: 0, Stdout: cfg.AudioAgg}, nil
		case strings.Contains(joined, "status") && strings.Contains(joined, "wireless"):
			return cli.CmdResult{ExitCode: 0, Stdout: cfg.WirelessAgg}, nil
		default:
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked command: " + cmdline},
				fmt.Errorf("unmocked command: %s", cmdline)
		}
	}
	return r
}

func doctorTestHooks() Hooks {
	return Hooks{
		GOOS:    "darwin",
		HomeDir: func() string { return "/Users/tester" },
		Now:     func() time.Time { return time.Date(2026, 12, 5, 1, 2, 3, 0, time.UTC) },
		PathExists: func(p string) bool {
			return strings.Contains(p, "PICO Connect.app") ||
				strings.Contains(p, "PICO Streaming Service.app") ||
				strings.Contains(p, "PICO Developer Center.app")
		},
	}
}

type doctorEnvelope struct {
	OK    bool `json:"ok"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
	Data ConnectDoctorReport `json:"data"`
}

func executeDoctorCLI(t *testing.T, runner *cli.FakeRunner, hooks Hooks, extraArgs ...string) (int, doctorEnvelope, string) {
	t.Helper()
	app, out, errOut := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(root, app, hooks)
	args := append([]string{"mac", "connect-doctor", "--json"}, extraArgs...)
	root.SetArgs(args)
	code := cli.Execute(root, app)
	var env doctorEnvelope
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("expected JSON Envelope on stdout (code=%d): %v\nstdout=%s\nstderr=%s", code, err, out.String(), errOut.String())
	}
	return code, env, errOut.String()
}

// --- parser fixture tests ---------------------------------------------------

func TestParseUSBProfilerJSONFixtures(t *testing.T) {
	tests := []struct {
		file      string
		wantPICO  int
		wantVID   int
		wantPID   int
		wantTier  string
		wantLabel string
		wantADB   bool
		wantCSP   bool
		wantMTP   bool
		wantEmpty bool
		wantTotal int
	}{
		{file: "usb_profiler_pid00c5_10g.json", wantPICO: 1, wantVID: 0x2d40, wantPID: 0x00c5, wantTier: "superplus10", wantLabel: "10 Gb/s", wantADB: true, wantCSP: true, wantMTP: true, wantTotal: 1},
		{file: "usb_profiler_pid00c1_10g.json", wantPICO: 1, wantVID: 0x2d40, wantPID: 0x00c1, wantTier: "superplus10", wantLabel: "10 Gb/s", wantADB: false, wantCSP: true, wantMTP: true, wantTotal: 1},
		{file: "usb_profiler_pid00c5_480m.json", wantPICO: 1, wantVID: 0x2d40, wantPID: 0x00c5, wantTier: "high480", wantLabel: "480 Mb/s", wantADB: true, wantCSP: true, wantMTP: false, wantTotal: 1},
		{file: "usb_profiler_empty.json", wantEmpty: true, wantTotal: 0},
		{file: "usb_profiler_no_pico.json", wantPICO: 0, wantTotal: 3},
	}
	for _, tc := range tests {
		t.Run(tc.file, func(t *testing.T) {
			devs, empty, err := ParseUSBProfilerJSON(doctorFixture(t, tc.file))
			if err != nil {
				t.Fatalf("ParseUSBProfilerJSON: %v", err)
			}
			if empty != tc.wantEmpty {
				t.Fatalf("empty=%v want %v", empty, tc.wantEmpty)
			}
			if len(devs) != tc.wantTotal {
				t.Fatalf("parsed %d devices, want %d: %+v", len(devs), tc.wantTotal, devs)
			}
			pico := 0
			for _, d := range devs {
				if d.IsPICO {
					pico++
					if d.VID != tc.wantVID || d.PID != tc.wantPID {
						t.Fatalf("VID/PID = %#x/%#x want %#x/%#x", d.VID, d.PID, tc.wantVID, tc.wantPID)
					}
					if d.SpeedTier != tc.wantTier || d.SpeedLabel != tc.wantLabel {
						t.Fatalf("speed = %s/%s want %s/%s", d.SpeedLabel, d.SpeedTier, tc.wantLabel, tc.wantTier)
					}
					if d.HasADBInterface != tc.wantADB || d.HasCSPInterface != tc.wantCSP || d.HasMTPInterface != tc.wantMTP {
						t.Fatalf("interfaces adb=%v csp=%v mtp=%v want adb=%v csp=%v mtp=%v",
							d.HasADBInterface, d.HasCSPInterface, d.HasMTPInterface, tc.wantADB, tc.wantCSP, tc.wantMTP)
					}
					if d.VIDHex != fmt.Sprintf("0x%04x", tc.wantVID) || d.PIDHex != fmt.Sprintf("0x%04x", tc.wantPID) {
						t.Fatalf("hex ids = %s/%s", d.VIDHex, d.PIDHex)
					}
				}
			}
			if pico != tc.wantPICO {
				t.Fatalf("PICO devices=%d want %d", pico, tc.wantPICO)
			}
		})
	}
}

func TestParseIOREGUSBFixtures(t *testing.T) {
	t.Run("pico c5 captured format", func(t *testing.T) {
		devs := ParseIOREGUSB(doctorFixture(t, "ioreg_io_usb_pico_c5.txt"))
		var pico *USBDevice
		for i := range devs {
			if devs[i].IsPICO {
				pico = &devs[i]
			}
		}
		if pico == nil {
			t.Fatalf("expected PICO device in %d parsed nodes: %+v", len(devs), devs)
		}
		if pico.VID != picoUSBVID || pico.PID != 0x00c5 {
			t.Fatalf("ids = %#x/%#x want 0x2d40/0x00c5", pico.VID, pico.PID)
		}
		if pico.SpeedTier != "superplus10" || pico.SpeedLabel != "10 Gb/s" {
			t.Fatalf("speed = %s/%s", pico.SpeedLabel, pico.SpeedTier)
		}
		if !pico.HasADBInterface || !pico.HasCSPInterface || !pico.HasMTPInterface {
			t.Fatalf("interfaces not classified: %+v", pico.Interfaces)
		}
	})
	t.Run("no pico tree", func(t *testing.T) {
		devs := ParseIOREGUSB(doctorFixture(t, "ioreg_io_usb_no_pico.txt"))
		for _, d := range devs {
			if d.IsPICO {
				t.Fatalf("unexpected PICO device: %+v", d)
			}
		}
		if len(devs) < 3 {
			t.Fatalf("expected hub/hub/mic devices, got %d: %+v", len(devs), devs)
		}
	})
	t.Run("macos27 pipe-prefixed format", func(t *testing.T) {
		// Regression for the live macOS 27.0.1 output shape: child headers may
		// be prefixed with a tree pipe ("  | +-o ...") and property blocks use
		// deep, irregular indentation. The sanitized fixture also proves the
		// Apple "Mac" USB node (0x05ac:0x1905, 480M) is not mistaken for PICO.
		devs := ParseIOREGUSB(doctorFixture(t, "ioreg_io_usb_macos27_format.txt"))
		var pico, macNode *USBDevice
		for i := range devs {
			switch {
			case devs[i].IsPICO:
				pico = &devs[i]
			case devs[i].Name == "Mac":
				macNode = &devs[i]
			}
		}
		if pico == nil {
			t.Fatalf("PICO not parsed from macOS27-format fixture: %+v", devs)
		}
		if pico.VID != 0x2d40 || pico.PID != 0x00c5 || pico.SpeedTier != "superplus10" {
			t.Fatalf("pico identity/speed wrong: %+v", pico)
		}
		if !pico.HasADBInterface {
			t.Fatalf("ADB interface missing in macOS27 format: %+v", pico.Interfaces)
		}
		if macNode == nil {
			t.Fatalf("Apple Mac node not parsed: %+v", devs)
		}
		if macNode.VID != 0x05ac || macNode.PID != 0x1905 || macNode.SpeedTier != "high480" || macNode.IsPICO {
			t.Fatalf("Mac node misclassified: %+v", macNode)
		}
	})
}

func TestParseADBDevicesFixtures(t *testing.T) {
	tests := []struct {
		file       string
		wantCount  int
		wantState  string
		wantTrans  string
		wantSerial string
	}{
		{file: "adb_devices_device_usb.txt", wantCount: 1, wantState: "device", wantTrans: "usb", wantSerial: "PB3110****"},
		{file: "adb_devices_offline_usb.txt", wantCount: 1, wantState: "offline", wantTrans: "usb"},
		{file: "adb_devices_unauthorized.txt", wantCount: 1, wantState: "unauthorized", wantTrans: "usb"},
		{file: "adb_devices_empty.txt", wantCount: 0},
		{file: "adb_devices_multi_transport.txt", wantCount: 3, wantState: "device"},
		{file: "adb_devices_stale_loopback_offline.txt", wantCount: 1, wantState: "offline", wantTrans: "wifi", wantSerial: "127.0.0.1:15555"},
	}
	for _, tc := range tests {
		t.Run(tc.file, func(t *testing.T) {
			devs := adb.ParseDevicesOutput(doctorFixture(t, tc.file))
			if len(devs) != tc.wantCount {
				t.Fatalf("got %d devices want %d: %+v", len(devs), tc.wantCount, devs)
			}
			if tc.wantCount == 0 {
				return
			}
			d0 := devs[0]
			if d0.State != tc.wantState {
				t.Fatalf("state=%q want %q", d0.State, tc.wantState)
			}
			if tc.wantTrans != "" && d0.Transport != tc.wantTrans {
				t.Fatalf("transport=%q want %q", d0.Transport, tc.wantTrans)
			}
			if tc.wantSerial != "" && d0.Serial != tc.wantSerial {
				t.Fatalf("serial=%q want %q", d0.Serial, tc.wantSerial)
			}
		})
	}
}

func TestParsePlistAndTextFixtures(t *testing.T) {
	if v := ParsePlistShortVersion([]byte(doctorFixture(t, "PICOConnect-Info.plist"))); v != "20.6.7" {
		t.Fatalf("Connect plist version=%q", v)
	}
	if v := ParsePlistShortVersion([]byte(doctorFixture(t, "PICOStreamingService-Info.plist"))); v != "2.5.6.7" {
		t.Fatalf("Streaming plist version=%q", v)
	}
	if v := ParsePlistShortVersion([]byte(doctorFixture(t, "PICODevCenter-Info.plist"))); v != "1.5.1" {
		t.Fatalf("PDC plist version=%q", v)
	}

	if enabled, present := ParseFirewallGlobal(doctorFixture(t, "firewall_global_on.txt")); !enabled || !present {
		t.Fatalf("global on not parsed: enabled=%v present=%v", enabled, present)
	}
	if enabled, present := ParseFirewallGlobal(doctorFixture(t, "firewall_global_off.txt")); enabled || !present {
		t.Fatalf("global off not parsed: enabled=%v present=%v", enabled, present)
	}

	allow := ParseSocketFilterList(doctorFixture(t, "firewall_listapps_pico_allow.txt"))
	var allowConnect, allowPS bool
	for _, r := range allow {
		if r.PICOComponent == "connect" && r.Action == "allow" {
			allowConnect = true
		}
		if r.PICOComponent == "ps_server" && r.Action == "allow" {
			allowPS = true
		}
	}
	if !allowConnect || !allowPS {
		t.Fatalf("expected allow rules for connect+ps_server: %+v", allow)
	}
	block := ParseSocketFilterList(doctorFixture(t, "firewall_listapps_pico_block.txt"))
	blocked := 0
	for _, r := range block {
		if r.PICOComponent != "" && r.Action == "block" {
			blocked++
		}
	}
	if blocked != 2 {
		t.Fatalf("expected 2 blocked PICO rules, got %d: %+v", blocked, block)
	}

	pg := ParsePGREPLines(doctorFixture(t, "pgrep_pico_connect.txt"))
	kinds := map[string]bool{}
	for _, p := range pg {
		kinds[p.Kind] = true
	}
	if !kinds["connect"] || !kinds["ps_server"] {
		t.Fatalf("pgrep connect fixture kinds=%v", kinds)
	}
	pdc := ParsePGREPLines(doctorFixture(t, "pgrep_pdc.txt"))
	if len(pdc) != 1 || pdc[0].Kind != "pdc" {
		t.Fatalf("pgrep pdc fixture=%+v", pdc)
	}

	cs := ParseCodesignDV(doctorFixture(t, "codesign_pico.txt"))
	if cs.Identifier != expectedConnectID || cs.TeamID != picoTeamID {
		t.Fatalf("codesign identity=%+v", cs)
	}
	if !strings.Contains(cs.Authority, "Beijing Pico Technology") {
		t.Fatalf("codesign authority=%q", cs.Authority)
	}

	name, code := ParseHeadsetPackageVersion(doctorFixture(t, "dumpsys_picostreamassistant.txt"))
	if name != "20.6.7" || code != "2006007000" {
		t.Fatalf("headset version=%s/%s", name, code)
	}
}

func TestTrackMatchTable(t *testing.T) {
	tests := []struct {
		version string
		track   string
		want    bool
	}{
		{"20.6.7", connectTrack, true},
		{"20.6.7.8", connectTrack, true},
		{"20.6", connectTrack, true},
		{"20.5.1", connectTrack, false},
		{"20.7.0", connectTrack, false},
		{"2.5.6.7", streamingTrack, true},
		{"2.5.6.7", connectTrack, false},
		{"1.5.1", "", false},
		{"", connectTrack, false},
	}
	for _, tc := range tests {
		if got := TrackMatch(tc.version, tc.track); got != tc.want {
			t.Errorf("TrackMatch(%q,%q)=%v want %v", tc.version, tc.track, got, tc.want)
		}
	}
}

// --- table-driven seven-branch mapping (pure evaluation) --------------------

func boolPtr(b bool) *bool { return &b }

func healthyDoctorCollection() *DoctorCollection {
	usbDev := USBDevice{
		Name: "PICO Space Pro", ProductName: "PICO Space Pro", VendorName: "Pico",
		VID: picoUSBVID, PID: 0x00c5, VIDHex: "0x2d40", PIDHex: "0x00c5",
		SpeedBPS: 10_000_000_000, SpeedLabel: "10 Gb/s", SpeedTier: "superplus10",
		Source: "system_profiler_json", IsPICO: true,
		Interfaces: []USBInterface{
			{Class: 255, SubClass: 255, Protocol: 0, ClassHex: "0xff", Kind: "csp"},
			{Class: 6, SubClass: 1, Protocol: 1, ClassHex: "0x06", Kind: "mtp"},
			{Class: 255, SubClass: 66, Protocol: 1, ClassHex: "0xff", Kind: "adb"},
		},
		HasADBInterface: true, HasCSPInterface: true, HasMTPInterface: true,
	}
	return &DoctorCollection{
		Host:   DoctorHost{MacOSVersion: "27.0.1", Arch: "arm64"},
		HostOK: true,
		USB:    USBCollection{Available: true, Source: "system_profiler_json", NodeCount: 1, PICODevices: []USBDevice{usbDev}, AllDevices: []USBDevice{usbDev}},
		TB:     TBCollection{Available: true, Ports: []TBPort{{Name: "thunderboltusb4_bus_0", Speed: "Up to 120 Gb/s", Status: "receptacle_connected", ConnectedDevice: "PICO Space Pro Dock"}}},
		Versions: VersionCollection{
			Connect:   &AppVersionInfo{Role: "pico_connect", Name: "PICO Connect", Found: true, Version: "20.6.7", TrackExpected: connectTrack, TrackOK: boolPtr(true), Source: "defaults_read"},
			Streaming: &AppVersionInfo{Role: "streaming_service", Name: "PICO Streaming Service", Found: true, Version: "2.5.6.7", TrackExpected: streamingTrack, TrackOK: boolPtr(true), Source: "defaults_read"},
			PDC:       &AppVersionInfo{Role: "pdc", Name: "PICO Developer Center", Found: true, Version: "1.5.1"},
		},
		ADB: ADBCollection{
			Available: true, State: "device", USBState: "device", MultiTransport: false,
			Devices: []adb.Device{{Serial: "PB3110****", State: "device", Transport: "usb"}},
			Headset: &HeadsetVersionInfo{Serial: "PB3110****", VersionName: "20.6.7", VersionCode: "2006007000"},
		},
		Firewall: FirewallCollection{
			Available: true, GlobalEnabled: true,
			PICORules: []FirewallRule{
				{Path: "/Applications/PICO Connect.app/Contents/MacOS/PICO Connect", Action: "allow", PICOComponent: "connect"},
				{Path: "/Library/Application Support/PICO Streaming Service.app/Contents/MacOS/ps_server", Action: "allow", PICOComponent: "ps_server"},
			},
		},
		Processes: ProcessCollection{Available: true, ConnectRunning: true, PSServerRunning: true},
		Codesign:  CodesignCollection{Available: true, AppPath: "/Applications/PICO Connect.app", Identifier: expectedConnectID, TeamID: picoTeamID, Trusted: true},
		TCC:       TCCCollection{Readable: false, Items: tccChecklist(), Note: "manual checklist"},
		Aggregates: AggregateCollection{
			Display:  &AggregateSnapshot{Ran: true, OK: true, Name: "display-check", Display: &DisplayAgg{Status: "ok", PICOCount: 3, Summary: "status=ok；PICO Streaming Display ×3"}},
			Audio:    &AggregateSnapshot{Ran: true, OK: true, Name: "audio-guard", Audio: &AudioAgg{Status: "ok", Summary: "audio-guard status=ok"}},
			Wireless: &AggregateSnapshot{Ran: true, OK: true, Name: "wireless-status", Wireless: &WirelessAgg{Band: "5GHz", FrequencyMHz: 5180, LinkSpeed: 866, Summary: "band=5GHz"}},
		},
	}
}

func branchMap(r *ConnectDoctorReport) map[string]*DoctorBranch {
	m := map[string]*DoctorBranch{}
	for i := range r.Branches {
		m[r.Branches[i].ID] = &r.Branches[i]
	}
	return m
}

func TestEvaluateDoctorBranchMappingTable(t *testing.T) {
	now := time.Date(2026, 12, 5, 2, 0, 0, 0, time.UTC)
	tests := []struct {
		name         string
		mutate       func(c *DoctorCollection)
		wantBranches []string
		wantLevel    string
	}{
		{name: "healthy baseline matches no branch", mutate: func(c *DoctorCollection) {}, wantLevel: checkOK},
		{name: "B1 usb tree has no PICO", mutate: func(c *DoctorCollection) {
			c.USB.PICODevices = nil
			c.USB.AllDevices = nil
			c.USB.Source = "ioreg"
			c.USB.NodeCount = 4
		}, wantBranches: []string{"B1"}, wantLevel: checkFail},
		{name: "B1 480Mb/s fallback is hard fail", mutate: func(c *DoctorCollection) {
			c.USB.PICODevices[0].SpeedBPS = 480_000_000
			c.USB.PICODevices[0].SpeedLabel = "480 Mb/s"
			c.USB.PICODevices[0].SpeedTier = "high480"
		}, wantBranches: []string{"B1"}, wantLevel: checkFail},
		{name: "B2 usb unauthorized", mutate: func(c *DoctorCollection) {
			c.ADB.State = "unauthorized"
			c.ADB.USBState = "unauthorized"
		}, wantBranches: []string{"B2"}, wantLevel: checkFail},
		{name: "B2 usb offline", mutate: func(c *DoctorCollection) {
			c.ADB.State = "offline"
			c.ADB.USBState = "offline"
		}, wantBranches: []string{"B2"}, wantLevel: checkFail},
		{name: "B2 adb empty while USB sees PICO", mutate: func(c *DoctorCollection) {
			c.ADB.State = "none"
			c.ADB.USBState = ""
			c.ADB.Headset = nil
			c.ADB.Devices = nil
		}, wantBranches: []string{"B2"}, wantLevel: checkFail},
		{name: "B3 mac Connect wrong track", mutate: func(c *DoctorCollection) {
			c.Versions.Connect.Version = "20.5.0"
			c.Versions.Connect.TrackOK = boolPtr(false)
		}, wantBranches: []string{"B3"}, wantLevel: checkFail},
		{name: "B3 headset interconnect wrong track", mutate: func(c *DoctorCollection) {
			c.ADB.Headset.VersionName = "20.5.1"
		}, wantBranches: []string{"B3"}, wantLevel: checkFail},
		{name: "B3 firewall blocks PICO", mutate: func(c *DoctorCollection) {
			c.Firewall.PICOBlocked = true
			c.Firewall.PICORules = []FirewallRule{
				{Path: "/Applications/PICO Connect.app/Contents/MacOS/PICO Connect", Action: "block", PICOComponent: "connect"},
				{Path: "/Library/Application Support/PICO Streaming Service.app/Contents/MacOS/ps_server", Action: "block", PICOComponent: "ps_server"},
			}
		}, wantBranches: []string{"B3"}, wantLevel: checkFail},
		{name: "B3 PDC mutex is warn not fail", mutate: func(c *DoctorCollection) {
			c.Processes.PDCRunning = true
		}, wantBranches: []string{"B3"}, wantLevel: checkWarn},
		{name: "B4 only two PICO displays", mutate: func(c *DoctorCollection) {
			c.Aggregates.Display.Display.Status = "partial"
			c.Aggregates.Display.Display.PICOCount = 2
		}, wantBranches: []string{"B4"}, wantLevel: checkWarn},
		{name: "B7 empty display list during dock rebuild", mutate: func(c *DoctorCollection) {
			c.Aggregates.Display.Display.Status = "no_displays"
			c.Aggregates.Display.Display.PICOCount = 0
		}, wantBranches: []string{"B7"}, wantLevel: checkWarn},
		{name: "B5 audio guard fail", mutate: func(c *DoctorCollection) {
			c.Aggregates.Audio.Audio.Status = "fail"
			c.Aggregates.Audio.Audio.CheckSummaries = []string{"PICO 虚拟扬声器 / PICO 虚拟麦克风 absent"}
		}, wantBranches: []string{"B5"}, wantLevel: checkFail},
		{name: "B5 audio warn mic hijack", mutate: func(c *DoctorCollection) {
			c.Aggregates.Audio.Audio.Status = "warn"
		}, wantBranches: []string{"B5"}, wantLevel: checkWarn},
		{name: "B6 headset on 2.4GHz", mutate: func(c *DoctorCollection) {
			c.Aggregates.Wireless.Wireless.Band = "2.4GHz"
			c.Aggregates.Wireless.Wireless.FrequencyMHz = 2437
			c.Aggregates.Wireless.Wireless.LinkSpeed = 144
		}, wantBranches: []string{"B6"}, wantLevel: checkWarn},
		{name: "stale loopback offline does not match B2", mutate: func(c *DoctorCollection) {
			c.ADB.State = "offline"
			c.ADB.USBState = ""
			c.ADB.Devices = []adb.Device{{Serial: "127.0.0.1:15555", State: "offline", Transport: "wifi"}}
			c.ADB.Headset = nil
		}, wantLevel: checkOK},
		{name: "combined B1 plus B3", mutate: func(c *DoctorCollection) {
			c.USB.PICODevices = nil
			c.Firewall.PICOBlocked = true
			c.Firewall.PICORules = []FirewallRule{{Path: "/Applications/PICO Connect.app", Action: "block", PICOComponent: "connect"}}
		}, wantBranches: []string{"B1", "B3"}, wantLevel: checkFail},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			coll := healthyDoctorCollection()
			tc.mutate(coll)
			r := EvaluateDoctor(coll, now)
			got := []string{}
			for _, b := range r.Branches {
				if b.Matched {
					got = append(got, b.ID)
					if b.Confidence == "" {
						t.Errorf("branch %s matched without confidence", b.ID)
					}
					if b.DocRef == "" || !strings.Contains(b.DocRef, "MAC_CONNECTION_TROUBLESHOOTING.md") {
						t.Errorf("branch %s missing doc ref: %q", b.ID, b.DocRef)
					}
					if len(b.NextSteps) == 0 {
						t.Errorf("branch %s matched without next steps", b.ID)
					}
				}
			}
			if strings.Join(got, ",") != strings.Join(tc.wantBranches, ",") {
				t.Fatalf("matched branches=%v want %v; verdict=%+v", got, tc.wantBranches, r.Verdict)
			}
			if r.Verdict.Level != tc.wantLevel {
				t.Fatalf("verdict level=%q want %q (matched=%v)", r.Verdict.Level, tc.wantLevel, r.Verdict.MatchedBranches)
			}
			if r.Verdict.Level != checkOK && r.Verdict.Level != checkWarn && r.Verdict.Level != checkFail {
				t.Fatalf("verdict level outside contract enum: %q", r.Verdict.Level)
			}
			if r.GeneratedAt != now.UTC().Format(time.RFC3339) {
				t.Fatalf("generated_at=%q", r.GeneratedAt)
			}
		})
	}
}

// --- full collection + CLI FakeExec assertions -----------------------------

func TestCollectDoctorHealthyFixtureBundle(t *testing.T) {
	runner := newDoctorFixtureRunner(healthyDoctorFixtureConfig(t))
	app, _, _ := newTestApp(runner)
	hooks := doctorTestHooks()
	coll := CollectDoctor(context.Background(), app, hooks, DoctorCollectOptions{})

	if !coll.HostOK || coll.Host.MacOSVersion != "27.0.1" || coll.Host.Arch != "arm64" {
		t.Fatalf("host collection=%+v ok=%v", coll.Host, coll.HostOK)
	}
	if !coll.USB.Available || coll.USB.Source != "system_profiler_json" || len(coll.USB.PICODevices) != 1 {
		t.Fatalf("USB collection=%+v", coll.USB)
	}
	pico := coll.USB.PICODevices[0]
	if pico.VID != picoUSBVID || pico.PID != 0x00c5 || pico.SpeedTier != "superplus10" || !pico.HasADBInterface {
		t.Fatalf("normalized PICO USB device wrong: %+v", pico)
	}
	if coll.Versions.Connect == nil || coll.Versions.Connect.Version != "20.6.7" || coll.Versions.Connect.TrackOK == nil || !*coll.Versions.Connect.TrackOK {
		t.Fatalf("Connect version collection=%+v", coll.Versions.Connect)
	}
	if coll.Versions.Streaming == nil || coll.Versions.Streaming.Version != "2.5.6.7" {
		t.Fatalf("Streaming version collection=%+v", coll.Versions.Streaming)
	}
	if !coll.ADB.Available || coll.ADB.USBState != "device" || coll.ADB.Headset == nil || coll.ADB.Headset.VersionName != "20.6.7" {
		t.Fatalf("ADB collection=%+v headset=%+v", coll.ADB, coll.ADB.Headset)
	}
	if !coll.Firewall.Available || !coll.Firewall.GlobalEnabled || coll.Firewall.PICOBlocked {
		t.Fatalf("firewall collection=%+v", coll.Firewall)
	}
	if !coll.Processes.ConnectRunning || !coll.Processes.PSServerRunning || coll.Processes.PDCRunning {
		t.Fatalf("process collection=%+v", coll.Processes)
	}
	if !coll.Codesign.Available || !coll.Codesign.Trusted {
		t.Fatalf("codesign collection=%+v", coll.Codesign)
	}
	if coll.TCC.Readable || len(coll.TCC.Items) != 4 {
		t.Fatalf("TCC should be manual 4-item checklist when db unreadable: %+v", coll.TCC)
	}
	if coll.Aggregates.Display == nil || !coll.Aggregates.Display.OK || coll.Aggregates.Display.Display.PICOCount != 3 {
		t.Fatalf("display aggregate=%+v", coll.Aggregates.Display)
	}
	if coll.Aggregates.Audio == nil || !coll.Aggregates.Audio.OK || coll.Aggregates.Audio.Audio.Status != "ok" {
		t.Fatalf("audio aggregate=%+v", coll.Aggregates.Audio)
	}
	if coll.Aggregates.Wireless == nil || coll.Aggregates.Wireless.Wireless.Band != "5GHz" {
		t.Fatalf("wireless aggregate=%+v", coll.Aggregates.Wireless)
	}
	if health := coll.CollectorHealth(); health != "full" {
		t.Fatalf("collector health=%q want full", health)
	}
}

func TestConnectDoctorCLIHealthyExit0AndReadOnlyCalls(t *testing.T) {
	runner := newDoctorFixtureRunner(healthyDoctorFixtureConfig(t))
	code, env, _ := executeDoctorCLI(t, runner, doctorTestHooks())
	if code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; error=%+v", code, env.Error)
	}
	if !env.OK {
		t.Fatalf("envelope not ok: %+v", env.Error)
	}
	r := env.Data
	if r.Verdict.Level != checkOK || len(r.Verdict.MatchedBranches) != 0 {
		t.Fatalf("healthy verdict=%+v branches=%+v", r.Verdict, r.Verdict.MatchedBranches)
	}
	if len(r.Checks) != 13 {
		t.Fatalf("expected 13 checks, got %d", len(r.Checks))
	}
	// FakeExec injection assertions: the expected read-only collectors ran.
	calls := runner.Calls()
	has := func(sub string) bool {
		for _, c := range calls {
			if strings.Contains(c.CommandLine(), sub) {
				return true
			}
		}
		return false
	}
	for _, want := range []string{
		"system_profiler SPUSBDataType -json",
		"system_profiler SPThunderboltDataType -json",
		"defaults read",
		"adb devices -l",
		"dumpsys package com.picovr.picostreamassistant",
		"socketfilterfw --getglobalstate",
		"socketfilterfw --listapps",
		"pgrep -fl PICO Connect.app|/ps_server",
		"codesign -dv",
	} {
		if !has(want) {
			t.Errorf("expected FakeRunner call containing %q; calls=%v", want, calls)
		}
	}
	if !has("display-check") || !has("audio-guard") || !has("wireless status") {
		t.Errorf("expected aggregated sibling calls; calls=%v", calls)
	}
	// Read-only safety: the doctor must never execute mutating/recovery commands.
	for _, c := range calls {
		cl := c.CommandLine()
		for _, forbidden := range []string{"kill-server", "start-server", "pkill", "--confirm", "socketfilterfw --add", "socketfilterfw --remove", "rm "} {
			if strings.Contains(cl, forbidden) {
				t.Errorf("doctor invoked mutating/forbidden command %q", cl)
			}
		}
	}
}

func TestConnectDoctorCLI480MExit1MatchesB1(t *testing.T) {
	cfg := healthyDoctorFixtureConfig(t)
	cfg.USBProfiler = doctorFixture(t, "usb_profiler_pid00c5_480m.json")
	runner := newDoctorFixtureRunner(cfg)
	code, env, _ := executeDoctorCLI(t, runner, doctorTestHooks())
	if code != cli.ExitRuntime {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if env.Error == nil || env.Error.Code != "CONNECT_DOCTOR_FAIL_BRANCH" {
		t.Fatalf("expected CONNECT_DOCTOR_FAIL_BRANCH error, got %+v", env.Error)
	}
	if !containsString(env.Data.Verdict.MatchedBranches, "B1") || env.Data.Verdict.Level != checkFail {
		t.Fatalf("expected B1 fail verdict, got level=%s branches=%v", env.Data.Verdict.Level, env.Data.Verdict.MatchedBranches)
	}
	var c02 *DoctorCheck
	for i := range env.Data.Checks {
		if env.Data.Checks[i].ID == "C02" {
			c02 = &env.Data.Checks[i]
		}
	}
	if c02 == nil || c02.Status != checkFail || !strings.Contains(c02.EvidenceSummary, "480 Mb/s") {
		t.Fatalf("C02 should be fail with 480M evidence: %+v", c02)
	}
}

func TestConnectDoctorCLIFirewallBlockExit1MatchesB3(t *testing.T) {
	cfg := healthyDoctorFixtureConfig(t)
	cfg.FWGlobal = doctorFixture(t, "firewall_global_on.txt")
	cfg.FWList = doctorFixture(t, "firewall_listapps_pico_block.txt")
	runner := newDoctorFixtureRunner(cfg)
	code, env, _ := executeDoctorCLI(t, runner, doctorTestHooks())
	if code != cli.ExitRuntime || env.Error == nil || env.Error.Code != "CONNECT_DOCTOR_FAIL_BRANCH" {
		t.Fatalf("expected rc1 fail-branch envelope, code=%d err=%+v", code, env.Error)
	}
	if !containsString(env.Data.Verdict.MatchedBranches, "B3") {
		t.Fatalf("expected B3 matched, got %v", env.Data.Verdict.MatchedBranches)
	}
}

func TestConnectDoctorCLIADBOfflineExit1MatchesB2(t *testing.T) {
	cfg := healthyDoctorFixtureConfig(t)
	cfg.ADBDevices = doctorFixture(t, "adb_devices_offline_usb.txt")
	runner := newDoctorFixtureRunner(cfg)
	code, env, _ := executeDoctorCLI(t, runner, doctorTestHooks())
	if code != cli.ExitRuntime {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if !containsString(env.Data.Verdict.MatchedBranches, "B2") {
		t.Fatalf("expected B2 matched, got %v", env.Data.Verdict.MatchedBranches)
	}
}

func TestConnectDoctorCLINoADBSkipsADBPlane(t *testing.T) {
	runner := newDoctorFixtureRunner(healthyDoctorFixtureConfig(t))
	code, env, _ := executeDoctorCLI(t, runner, doctorTestHooks(), "--no-adb")
	if code != cli.ExitOK {
		t.Fatalf("expected exit 0 with --no-adb, got %d err=%+v", code, env.Error)
	}
	if !env.Data.NoADB {
		t.Fatalf("report NoADB flag not set")
	}
	for _, c := range env.Data.Checks {
		if c.ID == "C06" && c.Status != checkSkipped {
			t.Fatalf("C06 should be skipped, got %s", c.Status)
		}
		if c.ID == "C05" && c.Status != checkSkipped {
			t.Fatalf("C05 should be skipped, got %s", c.Status)
		}
	}
	for _, c := range runner.Calls() {
		if c.Name == "adb" {
			t.Fatalf("--no-adb still invoked adb: %s", c.CommandLine())
		}
	}
}

func TestConnectDoctorCLICollectorsUnavailableExit3(t *testing.T) {
	// Dead collector plane: every command fails and no binaries are on PATH.
	runner := cli.NewFakeRunner()
	runner.Binaries = map[string]string{}
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		return cli.CmdResult{ExitCode: 1, Stderr: "missing"}, fmt.Errorf("no such command: %s", name)
	}
	hooks := Hooks{
		GOOS:       "darwin",
		HomeDir:    func() string { return "/home/tester" },
		Now:        func() time.Time { return time.Date(2026, 12, 5, 1, 2, 3, 0, time.UTC) },
		PathExists: func(string) bool { return false },
	}
	code, env, _ := executeDoctorCLI(t, runner, hooks)
	if code != cli.ExitOffline {
		t.Fatalf("expected exit 3 (collectors unavailable), got %d", code)
	}
	if env.Error == nil || env.Error.Code != "CONNECT_DOCTOR_COLLECTORS_UNAVAILABLE" {
		t.Fatalf("expected COLLECTORS_UNAVAILABLE error, got %+v", env.Error)
	}
	if env.Data.Verdict.CollectorHealth != "unavailable" {
		t.Fatalf("health=%q want unavailable", env.Data.Verdict.CollectorHealth)
	}
	if len(env.Data.Checks) != 13 {
		t.Fatalf("partial JSON report should still contain 13 checks, got %d", len(env.Data.Checks))
	}
}

func TestConnectDoctorCLIOutWritesRedactedArtifacts(t *testing.T) {
	dir := t.TempDir()
	runner := newDoctorFixtureRunner(healthyDoctorFixtureConfig(t))
	hooks := doctorTestHooks()
	hooks.Now = func() time.Time { return time.Date(2026, 12, 5, 1, 2, 3, 0, time.UTC) }
	code, env, _ := executeDoctorCLI(t, runner, hooks, "--out", dir)
	if code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d err=%+v", code, env.Error)
	}
	if len(env.Data.Artifacts) != 2 {
		t.Fatalf("expected 2 artifact paths, got %v", env.Data.Artifacts)
	}
	for _, p := range env.Data.Artifacts {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("artifact missing %s: %v", p, err)
		}
	}
	jsonPath := env.Data.Artifacts[0]
	if !strings.HasSuffix(jsonPath, ".json") {
		t.Fatalf("first artifact should be JSON: %s", jsonPath)
	}
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	var report ConnectDoctorReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatalf("artifact JSON not a report: %v", err)
	}
	if report.Tool != connectDoctorTool || len(report.Checks) != 13 {
		t.Fatalf("artifact report unexpected: tool=%s checks=%d", report.Tool, len(report.Checks))
	}
	mdPath := env.Data.Artifacts[1]
	md, err := os.ReadFile(mdPath)
	if err != nil {
		t.Fatal(err)
	}
	mdText := string(md)
	for _, want := range []string{"Mac 连接决策树分诊报告", "B1", "B7", "MAC_CONNECTION_TROUBLESHOOTING.md", "优先处理清单"} {
		if !strings.Contains(mdText, want) {
			t.Errorf("markdown artifact missing %q", want)
		}
	}
	// Artifacts must not contain fixture-private-looking absolute home paths
	// or the synthetic RFC1918 ranges; fixtures already use 192.0.2.x.
	if strings.Contains(mdText, "/Users/") {
		t.Errorf("markdown artifact leaks home absolute path")
	}
}

func TestConnectDoctorHumanRenderContainsBranches(t *testing.T) {
	cfg := healthyDoctorFixtureConfig(t)
	cfg.USBProfiler = doctorFixture(t, "usb_profiler_pid00c5_480m.json")
	runner := newDoctorFixtureRunner(cfg)
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(root, app, doctorTestHooks())
	root.SetArgs([]string{"mac", "connect-doctor"}) // human output, no --json
	if code := cli.Execute(root, app); code != cli.ExitRuntime {
		t.Fatalf("expected rc1 for fail branch in human mode, got %d", code)
	}
	text := out.String()
	for _, want := range []string{"Mac 连接决策树分诊", "B1", "480 Mb/s", "下一步", "MAC_CONNECTION_TROUBLESHOOTING.md"} {
		if !strings.Contains(text, want) {
			t.Errorf("human output missing %q\n%s", want, text)
		}
	}
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
