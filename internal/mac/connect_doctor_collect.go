package mac

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// DoctorCollectOptions controls which collectors run.
type DoctorCollectOptions struct {
	NoADB bool
}

// USBCollection is the normalized USB plane evidence.
type USBCollection struct {
	Available     bool        `json:"available"`
	Source        string      `json:"source,omitempty"` // system_profiler_json | ioreg
	ProfilerEmpty bool        `json:"profiler_empty,omitempty"`
	NodeCount     int         `json:"node_count,omitempty"`
	PICODevices   []USBDevice `json:"pico_devices,omitempty"`
	AllDevices    []USBDevice `json:"all_devices,omitempty"`
	Error         string      `json:"error,omitempty"`
}

// TBPort is one Thunderbolt/USB4 receptacle summary.
type TBPort struct {
	Name            string `json:"name"`
	Speed           string `json:"speed,omitempty"`
	Status          string `json:"status,omitempty"`
	ConnectedDevice string `json:"connected_device,omitempty"`
}

// TBCollection is the SPThunderboltDataType summary.
type TBCollection struct {
	Available bool     `json:"available"`
	Ports     []TBPort `json:"ports,omitempty"`
	Error     string   `json:"error,omitempty"`
}

// AppVersionInfo is one macOS PICO app version baseline entry.
type AppVersionInfo struct {
	Role          string `json:"role"` // pico_connect | streaming_service | pdc
	Name          string `json:"name"`
	Path          string `json:"path"`
	BundleID      string `json:"bundle_id,omitempty"`
	Version       string `json:"version,omitempty"`
	Found         bool   `json:"found"`
	TrackExpected string `json:"track_expected,omitempty"`
	TrackOK       *bool  `json:"track_ok,omitempty"`
	Source        string `json:"source,omitempty"` // defaults_read | plist_fallback | mdfind
}

// VersionCollection holds the three-track version baseline.
type VersionCollection struct {
	Connect   *AppVersionInfo `json:"connect,omitempty"`
	Streaming *AppVersionInfo `json:"streaming,omitempty"`
	PDC       *AppVersionInfo `json:"pdc,omitempty"`
	Errors    []string        `json:"errors,omitempty"`
}

// HeadsetVersionInfo is the headset-side PICO interconnect version.
type HeadsetVersionInfo struct {
	Serial      string `json:"serial"`
	VersionName string `json:"version_name"`
	VersionCode string `json:"version_code,omitempty"`
}

// ADBCollection is the normalized `adb devices -l` + package version evidence.
type ADBCollection struct {
	Skipped        bool                `json:"skipped,omitempty"`
	Available      bool                `json:"available"`
	Devices        []adb.Device        `json:"devices,omitempty"`
	State          string              `json:"state"` // none|device|unauthorized|offline|mixed|unavailable|skipped
	USBState       string              `json:"usb_state,omitempty"`
	HasPICOSerial  bool                `json:"has_pico_serial,omitempty"`
	MultiTransport bool                `json:"multi_transport,omitempty"`
	Headset        *HeadsetVersionInfo `json:"headset,omitempty"`
	Error          string              `json:"error,omitempty"`
}

// FirewallCollection is the socketfilterfw evidence.
type FirewallCollection struct {
	Available     bool           `json:"available"`
	GlobalEnabled bool           `json:"global_enabled"`
	GlobalRaw     string         `json:"global_raw,omitempty"`
	Rules         []FirewallRule `json:"rules,omitempty"`
	PICORules     []FirewallRule `json:"pico_rules,omitempty"`
	PICOBlocked   bool           `json:"pico_blocked"`
	Error         string         `json:"error,omitempty"`
}

// ProcessCollection is the pgrep evidence for Connect/ps_server/PDC.
type ProcessCollection struct {
	Available       bool          `json:"available"`
	ConnectRunning  bool          `json:"connect_running"`
	PSServerRunning bool          `json:"ps_server_running"`
	PDCRunning      bool          `json:"pdc_running"`
	Processes       []ProcessInfo `json:"processes,omitempty"`
	Error           string        `json:"error,omitempty"`
}

// CodesignCollection is the codesign identity evidence.
type CodesignCollection struct {
	Available  bool   `json:"available"`
	AppPath    string `json:"app_path"`
	Identifier string `json:"identifier,omitempty"`
	TeamID     string `json:"team_id,omitempty"`
	Authority  string `json:"authority,omitempty"`
	Trusted    bool   `json:"trusted"`
	Error      string `json:"error,omitempty"`
}

// TCCEntry is one readable TCC access row.
type TCCEntry struct {
	Service   string `json:"service"`
	Client    string `json:"client"`
	AuthValue int    `json:"auth_value"`
	State     string `json:"state"` // granted|denied|limited|unknown
}

// TCCItemCheck is one of the four manual permission checklist items.
type TCCItemCheck struct {
	Service      string `json:"service"`
	Label        string `json:"label"`
	SettingsPath string `json:"settings_path"`
	Purpose      string `json:"purpose"`
	Status       string `json:"status"` // granted|denied|manual|unknown
}

// TCCCollection is the TCC probe + four-item manual checklist.
type TCCCollection struct {
	Readable bool           `json:"readable"`
	Entries  []TCCEntry     `json:"entries,omitempty"`
	Items    []TCCItemCheck `json:"items"`
	Note     string         `json:"note"`
}

// DisplayAgg is the parsed `mac display-check --json` data.
type DisplayAgg struct {
	Status    string           `json:"status"`
	PICOCount int              `json:"pico_count"`
	Displays  []DisplayAggItem `json:"displays,omitempty"`
	Summary   string           `json:"summary"`
}

// DisplayAggItem is one display from the aggregate snapshot.
type DisplayAggItem struct {
	Number    int      `json:"number"`
	Kind      string   `json:"kind"`
	Name      string   `json:"name,omitempty"`
	Pixels    FlexSize `json:"pixels"`
	RefreshHz float64  `json:"refresh_hz"`
}

// AudioAgg is the parsed `mac audio-guard audit --json` data.
type AudioAgg struct {
	Status           string   `json:"status"`
	PICOAudioDevices int      `json:"pico_audio_devices"`
	ChangeDefaultMic *bool    `json:"change_default_mic,omitempty"`
	PreferredMuted   *bool    `json:"preferred_muted,omitempty"`
	CheckSummaries   []string `json:"check_summaries,omitempty"`
	Summary          string   `json:"summary"`
}

// WirelessAgg is the parsed `wireless status --json` data (no SSID retained).
type WirelessAgg struct {
	Band         string `json:"band"`
	FrequencyMHz int    `json:"frequency_mhz"`
	LinkSpeed    int    `json:"link_speed_mbps"`
	IPv4         string `json:"ipv4,omitempty"`
	BandWarning  string `json:"band_warning,omitempty"`
	Summary      string `json:"summary"`
}

// AggregateSnapshot wraps one aggregated sibling CLI command.
type AggregateSnapshot struct {
	Name     string       `json:"name"`
	Args     []string     `json:"args"`
	Ran      bool         `json:"ran"`
	OK       bool         `json:"ok"`
	ExitCode int          `json:"exit_code,omitempty"`
	Status   string       `json:"status,omitempty"`
	Summary  string       `json:"summary,omitempty"`
	Error    string       `json:"error,omitempty"`
	Display  *DisplayAgg  `json:"display,omitempty"`
	Audio    *AudioAgg    `json:"audio,omitempty"`
	Wireless *WirelessAgg `json:"wireless,omitempty"`
}

// AggregateCollection holds the three aggregated sibling snapshots.
type AggregateCollection struct {
	Display  *AggregateSnapshot `json:"display,omitempty"`
	Audio    *AggregateSnapshot `json:"audio,omitempty"`
	Wireless *AggregateSnapshot `json:"wireless,omitempty"`
}

// DoctorCollection is the full raw evidence bundle for the decision engine.
type DoctorCollection struct {
	Host       DoctorHost          `json:"host"`
	HostOK     bool                `json:"host_ok"`
	USB        USBCollection       `json:"usb"`
	TB         TBCollection        `json:"thunderbolt"`
	Versions   VersionCollection   `json:"versions"`
	ADB        ADBCollection       `json:"adb"`
	Firewall   FirewallCollection  `json:"firewall"`
	Processes  ProcessCollection   `json:"processes"`
	Codesign   CodesignCollection  `json:"codesign"`
	TCC        TCCCollection       `json:"tcc"`
	Aggregates AggregateCollection `json:"aggregates"`
	Errors     []string            `json:"collector_errors,omitempty"`
}

// CollectorHealth reports whether the evidence plane is usable.
func (c *DoctorCollection) CollectorHealth() string {
	core := 0
	if c.HostOK {
		core++
	}
	if c.USB.Available {
		core++
	}
	if c.Versions.Connect != nil && c.Versions.Connect.Found {
		core++
	}
	if c.ADB.Skipped {
		core += 2 // adb intentionally absent; its plane is not required
	} else if c.ADB.Available {
		core++
	}
	if c.Firewall.Available {
		core++
	}
	if c.Processes.Available {
		core++
	}
	if c.Codesign.Available {
		core++
	}
	if core == 0 {
		return "unavailable"
	}
	if core < 5 {
		return "partial"
	}
	return "full"
}

// CollectDoctor runs every read-only collector and returns the evidence bundle.
// Collectors never return errors to the caller: each failure is captured in the
// corresponding collection so the decision engine can emit `unknown` checks.
func CollectDoctor(ctx context.Context, app *cli.App, hooks Hooks, opts DoctorCollectOptions) *DoctorCollection {
	c := &DoctorCollection{}

	c.Host, c.HostOK = collectHost(ctx, app)
	c.USB = collectUSB(ctx, app)
	c.TB = collectThunderbolt(ctx, app)
	c.Versions = collectVersions(ctx, app, hooks)
	c.ADB = collectADB(ctx, app, opts.NoADB)
	c.Firewall = collectFirewall(ctx, app)
	c.Processes = collectProcesses(ctx, app)
	c.Codesign = collectCodesign(ctx, app)
	c.TCC = collectTCC(ctx, app, hooks)
	c.Aggregates = collectAggregates(ctx, app)

	if c.USB.Error != "" {
		c.Errors = append(c.Errors, "usb: "+c.USB.Error)
	}
	if c.ADB.Error != "" {
		c.Errors = append(c.Errors, "adb: "+c.ADB.Error)
	}
	return c
}

func collectHost(ctx context.Context, app *cli.App) (DoctorHost, bool) {
	h := DoctorHost{}
	ok := false
	if res, err := app.Runner.Run(ctx, "sw_vers", "-productVersion"); err == nil {
		h.MacOSVersion = strings.TrimSpace(res.Stdout)
		if h.MacOSVersion != "" {
			ok = true
		}
	}
	if res, err := app.Runner.Run(ctx, "uname", "-m"); err == nil {
		h.Arch = strings.TrimSpace(res.Stdout)
	}
	return h, ok
}

func collectUSB(ctx context.Context, app *cli.App) USBCollection {
	u := USBCollection{}

	// Primary: system_profiler JSON. On macOS 27 the USB plane may serialize as
	// {"SPUSBDataType": []}; treat an empty plane as a fallback trigger.
	if res, err := app.Runner.Run(ctx, "system_profiler", "SPUSBDataType", "-json"); err == nil && res.ExitCode == 0 {
		raw := strings.TrimSpace(res.Stdout)
		if raw != "" {
			devs, empty, perr := ParseUSBProfilerJSON(raw)
			if perr == nil && !empty {
				u.Available = true
				u.Source = "system_profiler_json"
				u.AllDevices = devs
				u.NodeCount = len(devs)
				for _, d := range devs {
					if d.IsPICO {
						u.PICODevices = append(u.PICODevices, d)
					}
				}
				return u
			}
			if perr == nil && empty {
				u.ProfilerEmpty = true
			}
		}
	}

	// Fallback: ioreg IOUSB plane (text plist-ish output).
	if res, err := app.Runner.Run(ctx, "ioreg", "-p", "IOUSB", "-l", "-w0"); err == nil && res.ExitCode == 0 {
		raw := strings.TrimSpace(res.Stdout)
		if raw != "" {
			devs := ParseIOREGUSB(raw)
			u.Available = true
			u.Source = "ioreg"
			u.AllDevices = devs
			u.NodeCount = len(devs)
			for _, d := range devs {
				if d.IsPICO {
					u.PICODevices = append(u.PICODevices, d)
				}
			}
			return u
		}
	}

	u.Available = false
	u.Error = "system_profiler SPUSBDataType -json and ioreg -p IOUSB both failed or returned no data"
	return u
}

func collectThunderbolt(ctx context.Context, app *cli.App) TBCollection {
	t := TBCollection{}
	res, err := app.Runner.Run(ctx, "system_profiler", "SPThunderboltDataType", "-json")
	if err != nil || res.ExitCode != 0 {
		t.Error = "SPThunderboltDataType unavailable"
		return t
	}
	var doc struct {
		Buses []map[string]any `json:"SPThunderboltDataType"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &doc); err != nil {
		t.Error = "SPThunderboltDataType JSON parse failed"
		return t
	}
	t.Available = true
	for _, bus := range doc.Buses {
		port := TBPort{Name: asString(bus["_name"])}
		// Receptacle tag key varies by port index (receptacle_0_tag / receptacle_1_tag ...).
		for k, v := range bus {
			if strings.HasPrefix(k, "receptacle_") {
				if m, ok := v.(map[string]any); ok {
					port.Speed = asString(m["current_speed_key"])
					port.Status = asString(m["receptacle_status_key"])
					if devs, ok := bus["_items"].([]any); ok && len(devs) > 0 {
						if d0, ok := devs[0].(map[string]any); ok {
							port.ConnectedDevice = asString(d0["device_name_key"])
						}
					}
				}
			}
		}
		t.Ports = append(t.Ports, port)
	}
	return t
}

func collectVersions(ctx context.Context, app *cli.App, hooks Hooks) VersionCollection {
	v := VersionCollection{}
	v.Connect = collectAppVersion(ctx, app, hooks, appVersionSpec{
		Role: "pico_connect", Name: "PICO Connect",
		Path: "/Applications/PICO Connect.app", BundleID: expectedConnectID,
		Track: connectTrack, MDFindQuery: "kMDItemCFBundleIdentifier == '" + expectedConnectID + "'",
	})
	v.Streaming = collectAppVersion(ctx, app, hooks, appVersionSpec{
		Role: "streaming_service", Name: "PICO Streaming Service",
		Path: "/Library/Application Support/PICO Streaming Service.app", BundleID: expectedStreamID,
		Track: streamingTrack, MDFindQuery: "kMDItemCFBundleIdentifier == '" + expectedStreamID + "'",
	})
	v.PDC = collectAppVersion(ctx, app, hooks, appVersionSpec{
		Role: "pdc", Name: "PICO Developer Center",
		Path: "/Applications/PICO Developer Center.app", BundleID: "",
		Track: "", MDFindQuery: "kMDItemFSName == 'PICO Developer Center.app'",
	})
	return v
}

type appVersionSpec struct {
	Role, Name, Path, BundleID, Track, MDFindQuery string
}

func collectAppVersion(ctx context.Context, app *cli.App, hooks Hooks, spec appVersionSpec) *AppVersionInfo {
	info := &AppVersionInfo{Role: spec.Role, Name: spec.Name, Path: spec.Path, BundleID: spec.BundleID, TrackExpected: spec.Track}

	appPath := spec.Path
	if !hooks.pathExists(appPath) {
		// Standard path missing: ask Spotlight (read-only) before declaring absent.
		if res, err := app.Runner.Run(ctx, "mdfind", spec.MDFindQuery); err == nil {
			for _, line := range strings.Split(res.Stdout, "\n") {
				p := strings.TrimSpace(line)
				if strings.HasSuffix(p, ".app") && hooks.pathExists(p) {
					appPath = p
					info.Path = p
					break
				}
			}
		}
	}
	if !hooks.pathExists(appPath) {
		info.Found = false
		return info
	}
	info.Found = true

	plistPath := filepath.Join(appPath, "Contents", "Info.plist")
	if res, err := app.Runner.Run(ctx, "defaults", "read", plistPath, "CFBundleShortVersionString"); err == nil && res.ExitCode == 0 {
		info.Version = strings.TrimSpace(res.Stdout)
		info.Source = "defaults_read"
	}
	if info.Version == "" {
		if data, rerr := hooks.readFile(plistPath); rerr == nil {
			info.Version = ParsePlistShortVersion(data)
			if info.Version != "" {
				info.Source = "plist_fallback"
			}
		}
	}
	if spec.Track != "" && info.Version != "" {
		ok := TrackMatch(info.Version, spec.Track)
		info.TrackOK = &ok
	}
	return info
}

func collectADB(ctx context.Context, app *cli.App, skip bool) ADBCollection {
	a := ADBCollection{}
	if skip {
		a.Skipped = true
		a.State = "skipped"
		return a
	}
	if _, err := app.Runner.LookPath("adb"); err != nil {
		a.Available = false
		a.State = "unavailable"
		a.Error = "adb not found in PATH (install android-platform-tools: brew install android-platform-tools)"
		return a
	}
	a.Available = true
	res, err := app.Runner.Run(ctx, "adb", "devices", "-l")
	if err != nil || res.ExitCode != 0 {
		a.State = "unavailable"
		a.Error = "adb devices -l failed: " + strings.TrimSpace(res.Stderr)
		return a
	}
	a.Devices = adb.ParseDevicesOutput(res.Stdout)
	switch {
	case len(a.Devices) == 0:
		a.State = "none"
	default:
		states := map[string]int{}
		for _, d := range a.Devices {
			states[d.State]++
			if strings.Contains(d.Serial, "PB3110") {
				a.HasPICOSerial = true
			}
		}
		if len(states) == 1 {
			for s := range states {
				a.State = s
			}
		} else {
			a.State = "mixed"
		}
		usbCount, wifiCount := 0, 0
		for _, d := range a.Devices {
			if d.Transport == "usb" {
				usbCount++
				if a.USBState == "" {
					a.USBState = d.State
				}
			} else {
				wifiCount++
			}
		}
		a.MultiTransport = usbCount > 0 && wifiCount > 0 || len(a.Devices) > 1
	}

	// Headset-side interconnect version: prefer an authorized USB device.
	serial := ""
	for _, d := range a.Devices {
		if d.Transport == "usb" && d.State == "device" {
			serial = d.Serial
			break
		}
	}
	if serial == "" {
		for _, d := range a.Devices {
			if d.State == "device" {
				serial = d.Serial
				break
			}
		}
	}
	if serial != "" {
		vr, verr := app.Runner.Run(ctx, "adb", "-s", serial, "shell", "dumpsys", "package", headsetPkg)
		if verr == nil && vr.ExitCode == 0 {
			name, code := ParseHeadsetPackageVersion(vr.Stdout)
			if name != "" {
				a.Headset = &HeadsetVersionInfo{Serial: cli.RedactString(serial), VersionName: name, VersionCode: code}
			}
		}
	}
	return a
}

func collectFirewall(ctx context.Context, app *cli.App) FirewallCollection {
	f := FirewallCollection{}
	gres, err := app.Runner.Run(ctx, "/usr/libexec/ApplicationFirewall/socketfilterfw", "--getglobalstate")
	if err != nil || gres.ExitCode != 0 {
		f.Error = "socketfilterfw --getglobalstate failed"
		return f
	}
	f.Available = true
	f.GlobalRaw = strings.TrimSpace(gres.Stdout)
	f.GlobalEnabled, _ = ParseFirewallGlobal(gres.Stdout)

	lres, lerr := app.Runner.Run(ctx, "/usr/libexec/ApplicationFirewall/socketfilterfw", "--listapps")
	if lerr == nil && lres.ExitCode == 0 {
		f.Rules = ParseSocketFilterList(lres.Stdout)
		for _, r := range f.Rules {
			if r.PICOComponent != "" {
				f.PICORules = append(f.PICORules, r)
				if r.Action == "block" {
					f.PICOBlocked = true
				}
			}
		}
	}
	return f
}

func collectProcesses(ctx context.Context, app *cli.App) ProcessCollection {
	p := ProcessCollection{}
	all := map[int]ProcessInfo{}
	if res, err := app.Runner.Run(ctx, "pgrep", "-fl", "PICO Connect.app|/ps_server"); err == nil && res.ExitCode == 0 {
		p.Available = true
		for _, pi := range ParsePGREPLines(res.Stdout) {
			all[pi.PID] = pi
			switch pi.Kind {
			case "connect":
				p.ConnectRunning = true
			case "ps_server":
				p.PSServerRunning = true
			}
		}
	}
	if res, err := app.Runner.Run(ctx, "pgrep", "-fl", "PICO Developer Center"); err == nil && res.ExitCode == 0 {
		p.Available = true
		for _, pi := range ParsePGREPLines(res.Stdout) {
			all[pi.PID] = pi
			if pi.Kind == "pdc" {
				p.PDCRunning = true
			}
		}
	}
	for _, pi := range all {
		p.Processes = append(p.Processes, pi)
	}
	return p
}

func collectCodesign(ctx context.Context, app *cli.App) CodesignCollection {
	cs := CodesignCollection{AppPath: "/Applications/PICO Connect.app"}
	res, err := app.Runner.Run(ctx, "codesign", "-dv", cs.AppPath)
	// codesign prints identity details to stderr and exits 0 on success.
	combined := res.Stdout + "\n" + res.Stderr
	if err != nil && strings.TrimSpace(combined) == "" {
		cs.Error = "codesign -dv failed"
		return cs
	}
	info := ParseCodesignDV(combined)
	cs.Identifier = info.Identifier
	cs.TeamID = info.TeamID
	cs.Authority = info.Authority
	cs.Available = info.Identifier != "" || info.TeamID != ""
	cs.Trusted = cs.TeamID == picoTeamID && cs.Identifier == expectedConnectID
	return cs
}

func collectTCC(ctx context.Context, app *cli.App, hooks Hooks) TCCCollection {
	t := TCCCollection{Items: tccChecklist()}
	home := hooks.homeDir()
	dbPath := filepath.Join(home, "Library", "Application Support", "com.apple.TCC", "TCC.db")
	query := "select service,client,auth_value from access where client like '%picoconnect%' or client like '%pico%';"
	res, err := app.Runner.Run(ctx, "sqlite3", dbPath, query)
	if err != nil || res.ExitCode != 0 || strings.Contains(res.Stdout, "unable to open") || strings.Contains(res.Stderr, "unable to open") {
		t.Readable = false
		t.Note = "TCC.db 不可读（SIP/隐私保护或 macOS 27 路径变化）；四项权限按清单在系统设置人工核对，不要直接改 TCC 数据库。"
		for i := range t.Items {
			t.Items[i].Status = "manual"
		}
		return t
	}
	t.Readable = true
	for _, line := range strings.Split(strings.TrimSpace(res.Stdout), "\n") {
		parts := strings.Split(line, "|")
		if len(parts) < 3 {
			continue
		}
		auth := 0
		fmt.Sscanf(strings.TrimSpace(parts[2]), "%d", &auth)
		state := "unknown"
		switch auth {
		case 2:
			state = "granted"
		case 0:
			state = "denied"
		case 3:
			state = "limited"
		}
		t.Entries = append(t.Entries, TCCEntry{
			Service: strings.TrimSpace(parts[0]), Client: strings.TrimSpace(parts[1]),
			AuthValue: auth, State: state,
		})
	}
	for i := range t.Items {
		for _, e := range t.Entries {
			if e.Service == t.Items[i].Service && strings.Contains(e.Client, "picoconnect") {
				t.Items[i].Status = e.State
				break
			}
		}
	}
	t.Note = "TCC.db 只读查询成功；auth_value 2=允许、0=拒绝、3=受限。"
	return t
}

func tccChecklist() []TCCItemCheck {
	return []TCCItemCheck{
		{Service: "kTCCServiceScreenCapture", Label: "屏幕录制", SettingsPath: "系统设置 → 隐私与安全性 → 屏幕录制 → PICO Connect", Purpose: "采集 Mac 桌面以生成 PICO Streaming Display 虚拟屏；缺失表现为虚拟屏黑屏/无画面。", Status: "manual"},
		{Service: "kTCCServiceMicrophone", Label: "麦克风", SettingsPath: "系统设置 → 隐私与安全性 → 麦克风 → PICO Connect", Purpose: "头显麦克风回传/语音；缺失表现为头显麦无输入。", Status: "manual"},
		{Service: "kTCCServiceAccessibility", Label: "辅助功能", SettingsPath: "系统设置 → 隐私与安全性 → 辅助功能 → PICO Connect", Purpose: "键鼠反向控制与跨屏输入；缺失表现为头显内无法用 Mac 键鼠操作桌面。", Status: "manual"},
		{Service: "kTCCServiceLocalNetwork", Label: "本地网络", SettingsPath: "系统设置 → 隐私与安全性 → 本地网络 → PICO Connect", Purpose: "局域网设备发现与 LAN TCP 通道；缺失表现为无线模式找不到设备。", Status: "manual"},
	}
}

func collectAggregates(ctx context.Context, app *cli.App) AggregateCollection {
	a := AggregateCollection{}
	a.Display = runAggregate(ctx, app, "display-check", []string{"mac", "display-check"})
	a.Audio = runAggregate(ctx, app, "audio-guard", []string{"mac", "audio-guard", "audit"})
	a.Wireless = runAggregate(ctx, app, "wireless-status", []string{"wireless", "status"})
	return a
}

// runAggregate invokes the sibling spacepro subcommand as a read-only JSON
// Envelope and parses its data. The self binary is located via os.Executable
// with a PATH "spacepro" fallback; tests inject a FakeRunner so no real
// subprocess is ever spawned.
func runAggregate(ctx context.Context, app *cli.App, name string, args []string) *AggregateSnapshot {
	snap := &AggregateSnapshot{Name: name, Args: append([]string(nil), args...)}
	self, err := os.Executable()
	if err != nil || strings.TrimSpace(self) == "" {
		if p, lerr := app.Runner.LookPath("spacepro"); lerr == nil {
			self = p
		}
	}
	if strings.TrimSpace(self) == "" {
		snap.Error = "cannot locate spacepro binary for aggregation"
		return snap
	}
	fullArgs := append(append([]string(nil), args...), "--json")
	res, rerr := app.Runner.Run(ctx, self, fullArgs...)
	snap.Ran = true
	snap.ExitCode = res.ExitCode
	if rerr != nil && res.Stdout == "" {
		snap.Error = "aggregate command failed: " + strings.TrimSpace(res.Stderr)
		return snap
	}
	var env struct {
		OK      bool            `json:"ok"`
		Command string          `json:"command"`
		Data    json.RawMessage `json:"data"`
		Error   *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if jerr := json.Unmarshal([]byte(res.Stdout), &env); jerr != nil {
		snap.Error = "aggregate output is not a JSON Envelope: " + jerr.Error()
		return snap
	}
	snap.OK = env.OK
	if env.Error != nil && !env.OK {
		snap.Error = env.Error.Code + ": " + env.Error.Message
	}
	switch name {
	case "display-check":
		snap.Display = parseDisplayAgg(env.Data)
		if snap.Display != nil {
			snap.Status = snap.Display.Status
			snap.Summary = snap.Display.Summary
		}
	case "audio-guard":
		snap.Audio = parseAudioAgg(env.Data)
		if snap.Audio != nil {
			snap.Status = snap.Audio.Status
			snap.Summary = snap.Audio.Summary
		}
	case "wireless-status":
		snap.Wireless = parseWirelessAgg(env.Data)
		if snap.Wireless != nil {
			snap.Status = snap.Wireless.Band
			snap.Summary = snap.Wireless.Summary
		}
	}
	return snap
}

func parseDisplayAgg(raw json.RawMessage) *DisplayAgg {
	if len(raw) == 0 {
		return nil
	}
	var d DisplayAgg
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil
	}
	for _, item := range d.Displays {
		if item.Kind == "pico_virtual" || isPICOName(item.Name) {
			d.PICOCount++
		}
	}
	parts := []string{fmt.Sprintf("status=%s", d.Status)}
	if d.PICOCount > 0 {
		modes := []string{}
		for _, item := range d.Displays {
			if item.Kind == "pico_virtual" || isPICOName(item.Name) {
				hz := ""
				if item.RefreshHz > 0 {
					hz = fmt.Sprintf("@%gHz", item.RefreshHz)
				}
				modes = append(modes, item.Pixels.String()+hz)
			}
		}
		parts = append(parts, fmt.Sprintf("PICO Streaming Display ×%d (%s)", d.PICOCount, strings.Join(modes, ", ")))
	} else {
		parts = append(parts, "无 PICO Streaming Display")
	}
	d.Summary = strings.Join(parts, "；")
	return &d
}

func parseAudioAgg(raw json.RawMessage) *AudioAgg {
	if len(raw) == 0 {
		return nil
	}
	var d AudioAgg
	var probe struct {
		Status              string `json:"status"`
		PICOConnectSettings *struct {
			ChangeDefaultMic *bool `json:"change_default_mic"`
		} `json:"pico_connect_settings"`
		CoreAudio *struct {
			PreferredMuted *bool `json:"preferred_muted"`
			Inputs         []struct {
				Name string `json:"name"`
			} `json:"inputs"`
		} `json:"core_audio"`
		Checks []struct {
			Name    string `json:"name"`
			Status  string `json:"status"`
			Summary string `json:"summary"`
		} `json:"checks"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil
	}
	d.Status = probe.Status
	if probe.PICOConnectSettings != nil {
		d.ChangeDefaultMic = probe.PICOConnectSettings.ChangeDefaultMic
	}
	if probe.CoreAudio != nil {
		d.PreferredMuted = probe.CoreAudio.PreferredMuted
		for _, in := range probe.CoreAudio.Inputs {
			if isPICOName(in.Name) {
				d.PICOAudioDevices++
			}
		}
	}
	for _, chk := range probe.Checks {
		if chk.Summary != "" {
			d.CheckSummaries = append(d.CheckSummaries, chk.Summary)
			if strings.Contains(chk.Summary, "PICO 虚拟扬声器") || strings.Contains(chk.Summary, "PICO 虚拟麦克风") {
				d.PICOAudioDevices += 2
			}
		}
	}
	d.Summary = fmt.Sprintf("audio-guard status=%s；PICO 音频设备线索=%d", d.Status, d.PICOAudioDevices)
	if d.ChangeDefaultMic != nil && *d.ChangeDefaultMic {
		d.Summary += "；changeDefaultMic=true"
	}
	if d.PreferredMuted != nil && *d.PreferredMuted {
		d.Summary += "；首选麦被静音"
	}
	return &d
}

func parseWirelessAgg(raw json.RawMessage) *WirelessAgg {
	if len(raw) == 0 {
		return nil
	}
	var probe struct {
		WiFi *struct {
			Connected    bool   `json:"connected"`
			IPv4         string `json:"ipv4"`
			FrequencyMHz int    `json:"frequency_mhz"`
			Band         string `json:"band"`
			LinkSpeed    int    `json:"link_speed_mbps"`
		} `json:"wifi"`
		BandWarning string `json:"band_warning"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil || probe.WiFi == nil {
		return nil
	}
	w := &WirelessAgg{
		Band:         probe.WiFi.Band,
		FrequencyMHz: probe.WiFi.FrequencyMHz,
		LinkSpeed:    probe.WiFi.LinkSpeed,
		IPv4:         probe.WiFi.IPv4,
		BandWarning:  probe.BandWarning,
	}
	w.Summary = fmt.Sprintf("wireless status: band=%s freq=%dMHz link=%dMbps", w.Band, w.FrequencyMHz, w.LinkSpeed)
	if w.BandWarning != "" {
		w.Summary += "；" + w.BandWarning
	}
	return w
}
