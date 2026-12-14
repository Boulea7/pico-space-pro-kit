package mac

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// PICO USB identity recorded in docs/MAC_CONNECTION_TROUBLESHOOTING.md §5.1
// (2026-12-02 ioreg/system_profiler evidence): VID 0x2d40, PID 0x00c1 in the
// initial CSP/MTP mode and 0x00c5 after replug + ADB authorization.
const (
	picoUSBVID        = 0x2d40
	picoTeamID        = "Y3N9MZ2AHY" // Developer ID Application: Beijing Pico Technology Co., Ltd.
	connectTrack      = "20.6"       // Mac PICO Connect + headset picostreamassistant track
	streamingTrack    = "2.5"        // PICO Streaming Service (ps_server) independent track
	expectedConnectID = "com.bytedance.picoconnectpcswan.desktop"
	expectedStreamID  = "com.picoxr.streaming.swan.service"
	headsetPkg        = "com.picovr.picostreamassistant"
)

// USBInterface describes one parsed USB interface (class/subclass/protocol).
type USBInterface struct {
	Class    int    `json:"class"`
	SubClass int    `json:"subclass"`
	Protocol int    `json:"protocol"`
	ClassHex string `json:"class_hex"`
	Kind     string `json:"kind"` // adb | csp | mtp | other
	Name     string `json:"name,omitempty"`
}

// USBDevice is one PICO (or other) USB device normalized from system_profiler JSON or ioreg.
type USBDevice struct {
	Name            string         `json:"name"`
	VendorName      string         `json:"vendor_name,omitempty"`
	ProductName     string         `json:"product_name,omitempty"`
	VID             int            `json:"vid"`
	PID             int            `json:"pid"`
	VIDHex          string         `json:"vid_hex"`
	PIDHex          string         `json:"pid_hex"`
	SpeedBPS        int64          `json:"speed_bps,omitempty"`
	SpeedLabel      string         `json:"speed_label"`
	SpeedTier       string         `json:"speed_tier"` // superplus10 | super5 | high480 | full12 | low | other | unknown
	LocationID      string         `json:"location_id,omitempty"`
	SerialMasked    string         `json:"serial_masked,omitempty"`
	Topology        string         `json:"topology,omitempty"`
	Source          string         `json:"source"`
	IsPICO          bool           `json:"is_pico"`
	Interfaces      []USBInterface `json:"interfaces,omitempty"`
	HasADBInterface bool           `json:"has_adb_interface"`
	HasCSPInterface bool           `json:"has_csp_interface"`
	HasMTPInterface bool           `json:"has_mtp_interface"`
}

func isPICOName(s string) bool {
	l := strings.ToLower(s)
	return strings.Contains(l, "pico") || strings.Contains(l, "space pro")
}

// parseID accepts "0x2d40", "2d40", "11584" (decimal for 0x2d40), or numeric JSON values.
func parseID(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	case int64:
		return int(x)
	case json.Number:
		n, _ := x.Int64()
		return int(n)
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return 0
		}
		if n, err := strconv.ParseInt(s, 0, 64); err == nil {
			return int(n)
		}
		if n, err := strconv.ParseInt(strings.TrimPrefix(strings.ToLower(s), "0x"), 16, 64); err == nil {
			return int(n)
		}
	}
	return 0
}

func asString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case nil:
		return ""
	default:
		return fmt.Sprint(x)
	}
}

// classifyUSBSpeed maps a negotiated link rate (bits/s) and the ioreg Device Speed
// enum (0 low / 1 full / 2 high / 3 super / 4 superPlus) to a human label/tier.
func classifyUSBSpeed(bps int64, deviceSpeed int) (label, tier string) {
	switch {
	case bps >= 9_000_000_000:
		return "10 Gb/s", "superplus10"
	case bps >= 4_500_000_000:
		return "5 Gb/s", "super5"
	case bps >= 400_000_000 && bps < 1_000_000_000:
		return "480 Mb/s", "high480"
	case bps > 0:
		return fmt.Sprintf("%d Mb/s", bps/1_000_000), "other"
	case deviceSpeed == 4:
		return "10 Gb/s", "superplus10"
	case deviceSpeed == 3:
		return "5 Gb/s", "super5"
	case deviceSpeed == 2:
		return "480 Mb/s", "high480"
	case deviceSpeed == 1:
		return "12 Mb/s", "full12"
	case deviceSpeed == 0:
		return "1.5 Mb/s", "low"
	default:
		return "unknown", "unknown"
	}
}

func classifyUSBInterface(class, subclass, protocol int, name string) USBInterface {
	iface := USBInterface{
		Class: class, SubClass: subclass, Protocol: protocol,
		ClassHex: fmt.Sprintf("0x%02x", class), Name: name, Kind: "other",
	}
	switch {
	case class == 0xff && subclass == 0x42 && protocol == 0x01:
		iface.Kind = "adb"
	case class == 0xff && subclass == 0xff:
		iface.Kind = "csp"
	case class == 0x06 && subclass == 0x01:
		iface.Kind = "mtp"
	}
	return iface
}

func finalizeUSBDevice(d *USBDevice) {
	d.VIDHex = fmt.Sprintf("0x%04x", d.VID)
	d.PIDHex = fmt.Sprintf("0x%04x", d.PID)
	d.IsPICO = d.VID == picoUSBVID || isPICOName(d.Name+" "+d.VendorName+" "+d.ProductName)
	if d.SerialMasked != "" {
		d.SerialMasked = cli.RedactString(d.SerialMasked)
	}
	if d.SpeedLabel == "" || d.SpeedTier == "" {
		d.SpeedLabel, d.SpeedTier = classifyUSBSpeed(d.SpeedBPS, 0)
	}
	for _, iface := range d.Interfaces {
		switch iface.Kind {
		case "adb":
			d.HasADBInterface = true
		case "csp":
			d.HasCSPInterface = true
		case "mtp":
			d.HasMTPInterface = true
		}
	}
}

// ParseUSBProfilerJSON parses `system_profiler SPUSBDataType -json`.
// It returns all device nodes carrying a vendor/product id (or a PICO name),
// the empty-tree flag (macOS 27 may emit {"SPUSBDataType": []}), and an error
// only when the payload is not JSON at all.
func ParseUSBProfilerJSON(raw string) (devices []USBDevice, empty bool, err error) {
	var doc struct {
		Data []map[string]any `json:"SPUSBDataType"`
	}
	if jerr := json.Unmarshal([]byte(raw), &doc); jerr != nil {
		return nil, false, jerr
	}
	if len(doc.Data) == 0 {
		return nil, true, nil
	}
	var walk func(nodes []map[string]any, parentPath []string)
	walk = func(nodes []map[string]any, parentPath []string) {
		for _, n := range nodes {
			name := strings.TrimSpace(asString(n["_name"]))
			vid := parseID(n["vendor_id"])
			pid := parseID(n["product_id"])
			vendorName := asString(n["USB Vendor Name"])
			productName := asString(n["USB Product Name"])
			if vid != 0 || pid != 0 || isPICOName(name+" "+vendorName+" "+productName) {
				d := USBDevice{
					Name:         name,
					VendorName:   vendorName,
					ProductName:  productName,
					VID:          vid,
					PID:          pid,
					SpeedBPS:     speedValue(n["speed"]),
					LocationID:   asString(n["location_id"]),
					SerialMasked: asString(n["USB Serial Number"]),
					Topology:     strings.Join(parentPath, " > "),
					Source:       "system_profiler_json",
				}
				d.Interfaces = parseProfilerInterfaces(n["interface"])
				d.SpeedLabel, d.SpeedTier = classifyUSBSpeed(d.SpeedBPS, 0)
				finalizeUSBDevice(&d)
				devices = append(devices, d)
			}
			if kids, ok := n["devices"].([]any); ok {
				kmaps := make([]map[string]any, 0, len(kids))
				for _, k := range kids {
					if m, ok := k.(map[string]any); ok {
						kmaps = append(kmaps, m)
					}
				}
				childPath := append(append([]string{}, parentPath...), name)
				walk(kmaps, childPath)
			}
		}
	}
	walk(doc.Data, nil)
	return devices, false, nil
}

func speedValue(v any) int64 {
	switch x := v.(type) {
	case float64:
		return int64(x)
	case int64:
		return x
	case json.Number:
		n, _ := x.Int64()
		return n
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		return n
	}
	return 0
}

func parseProfilerInterfaces(v any) []USBInterface {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	var out []USBInterface
	for _, item := range arr {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		class := parseID(m["bInterfaceClass"])
		sub := parseID(m["bInterfaceSubClass"])
		proto := parseID(m["bInterfaceProtocol"])
		iface := classifyUSBInterface(class, sub, proto, asString(m["_name"]))
		out = append(out, iface)
	}
	return out
}

var ioregHeaderRe = regexp.MustCompile(`\+-o\s+(.+?)\s+<class\s+([^,>]+)`)

type ioregNode struct {
	indent   int
	name     string
	location string
	class    string
	props    map[string]string
}

var ioregPropRe = regexp.MustCompile(`"([^"]+)"\s*=\s*(.+?)\s*$`)

func parseIOREGProp(line string) (string, string, bool) {
	m := ioregPropRe.FindStringSubmatch(line)
	if m == nil {
		return "", "", false
	}
	return m[1], strings.Trim(m[2], " \t"), true
}

func ioregIntProp(props map[string]string, key string) int {
	v := strings.Trim(props[key], `"`)
	if v == "" {
		return 0
	}
	if n, err := strconv.Atoi(v); err == nil {
		return n
	}
	if n, err := strconv.ParseInt(v, 0, 64); err == nil {
		return int(n)
	}
	return 0
}

// ParseIOREGUSB parses `ioreg -p IOUSB -l -w0` text as the macOS 27 fallback
// when system_profiler returns an empty USB JSON plane.
func ParseIOREGUSB(raw string) []USBDevice {
	var nodes []ioregNode
	var cur *ioregNode
	for _, line := range strings.Split(raw, "\n") {
		if loc := ioregHeaderRe.FindStringIndex(line); loc != nil {
			m := ioregHeaderRe.FindStringSubmatch(line)
			headerCol := loc[0]
			name := strings.TrimSpace(m[1])
			loc := ""
			if at := strings.Index(name, "@"); at >= 0 {
				loc = name[at+1:]
				name = strings.TrimSpace(name[:at])
			}
			nodes = append(nodes, ioregNode{
				indent: headerCol, name: name, location: loc,
				class: strings.TrimSpace(m[2]), props: map[string]string{},
			})
			cur = &nodes[len(nodes)-1]
			continue
		}
		if cur != nil {
			if k, v, ok := parseIOREGProp(line); ok {
				cur.props[k] = v
			}
		}
	}

	// Ancestor path per node from tree indentation.
	paths := make([]string, len(nodes))
	type stackEntry struct {
		indent int
		name   string
	}
	var stack []stackEntry
	for i, n := range nodes {
		for len(stack) > 0 && stack[len(stack)-1].indent >= n.indent {
			stack = stack[:len(stack)-1]
		}
		ancestors := make([]string, len(stack))
		for j, e := range stack {
			ancestors[j] = e.name
		}
		paths[i] = strings.Join(ancestors, " > ")
		stack = append(stack, stackEntry{indent: n.indent, name: n.name})
	}

	var devices []USBDevice
	lastDevice := -1
	for i, n := range nodes {
		isDevice := strings.Contains(n.class, "IOUSBHostDevice") || n.props["idVendor"] != ""
		isInterface := strings.Contains(n.class, "IOUSBHostInterface")
		if isDevice {
			vid := ioregIntProp(n.props, "idVendor")
			pid := ioregIntProp(n.props, "idProduct")
			bps := int64(ioregIntProp(n.props, "UsbLinkSpeed"))
			devSpeed := ioregIntProp(n.props, "Device Speed")
			name := firstNonEmpty(n.props["USB Product Name"], n.props["kUSBProductString"], n.name)
			vendor := firstNonEmpty(n.props["USB Vendor Name"], n.props["kUSBVendorString"])
			d := USBDevice{
				Name:         name,
				VendorName:   vendor,
				ProductName:  n.props["USB Product Name"],
				VID:          vid,
				PID:          pid,
				SpeedBPS:     bps,
				LocationID:   n.location,
				SerialMasked: firstNonEmpty(n.props["USB Serial Number"], n.props["kUSBSerialNumberString"]),
				Topology:     paths[i],
				Source:       "ioreg",
			}
			d.SpeedLabel, d.SpeedTier = classifyUSBSpeed(bps, devSpeed)
			finalizeUSBDevice(&d)
			devices = append(devices, d)
			lastDevice = len(devices) - 1
			continue
		}
		if isInterface && lastDevice >= 0 {
			class := ioregIntProp(n.props, "bInterfaceClass")
			sub := ioregIntProp(n.props, "bInterfaceSubClass")
			proto := ioregIntProp(n.props, "bInterfaceProtocol")
			iface := classifyUSBInterface(class, sub, proto, firstNonEmpty(n.props["USB Interface Name"], n.name))
			devices[lastDevice].Interfaces = append(devices[lastDevice].Interfaces, iface)
			switch iface.Kind {
			case "adb":
				devices[lastDevice].HasADBInterface = true
			case "csp":
				devices[lastDevice].HasCSPInterface = true
			case "mtp":
				devices[lastDevice].HasMTPInterface = true
			}
		}
	}
	return devices
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.Trim(v, `"`)
		}
	}
	return ""
}

// FirewallRule is one socketfilterfw --listapps entry.
type FirewallRule struct {
	Index         int    `json:"index"`
	Path          string `json:"path"`
	Action        string `json:"action"`                   // allow | block | unknown
	PICOComponent string `json:"pico_component,omitempty"` // connect | ps_server | ""
}

func picoFirewallComponent(path string) string {
	p := strings.ToLower(path)
	switch {
	case strings.Contains(p, "pico connect.app"):
		return "connect"
	case strings.Contains(p, "pico streaming service") || strings.Contains(p, "/ps_server"):
		return "ps_server"
	default:
		return ""
	}
}

var fwEntryRe = regexp.MustCompile(`^\s*(\d+)\s*:\s*(.*?)\s*$`)
var fwActionRe = regexp.MustCompile(`\((Allow|Block) incoming connections\)`)

// ParseFirewallGlobal parses `socketfilterfw --getglobalstate`.
func ParseFirewallGlobal(raw string) (enabled bool, present bool) {
	l := strings.ToLower(raw)
	if strings.Contains(l, "state = 1") || strings.Contains(l, "firewall is enabled") {
		return true, true
	}
	if strings.Contains(l, "state = 0") || strings.Contains(l, "firewall is disabled") {
		return false, true
	}
	return false, false
}

// ParseSocketFilterList parses `socketfilterfw --listapps` output.
func ParseSocketFilterList(raw string) []FirewallRule {
	lines := strings.Split(raw, "\n")
	var rules []FirewallRule
	for i := 0; i < len(lines); i++ {
		m := fwEntryRe.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		path := strings.TrimSpace(m[2])
		if path == "" || strings.Contains(path, "Total number of apps") {
			continue
		}
		action := "unknown"
		for j := i + 1; j < len(lines) && j <= i+2; j++ {
			if am := fwActionRe.FindStringSubmatch(lines[j]); am != nil {
				action = strings.ToLower(am[1])
				break
			}
			if fwEntryRe.MatchString(lines[j]) {
				break
			}
		}
		idx, _ := strconv.Atoi(m[1])
		rules = append(rules, FirewallRule{
			Index: idx, Path: path, Action: action, PICOComponent: picoFirewallComponent(path),
		})
	}
	return rules
}

// ProcessInfo is a parsed pgrep line reduced to safe identity fields (no argv,
// so home-directory paths from Electron helper arguments never enter evidence).
type ProcessInfo struct {
	PID    int    `json:"pid"`
	Kind   string `json:"kind"` // connect | ps_server | pdc
	Binary string `json:"binary"`
}

var pgrepPIDRe = regexp.MustCompile(`^\s*(\d+)\s+`)

// ParsePGREPLines classifies `pgrep -fl` output for PICO Connect / ps_server / PDC.
func ParsePGREPLines(raw string) []ProcessInfo {
	var out []ProcessInfo
	seen := map[int]bool{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimRight(line, "\r")
		m := pgrepPIDRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		pid, _ := strconv.Atoi(m[1])
		if seen[pid] {
			continue
		}
		low := strings.ToLower(line)
		var kind, binary string
		switch {
		case strings.Contains(low, "pico developer center.app"):
			kind, binary = "pdc", "/Applications/PICO Developer Center.app/Contents/MacOS/PICO Developer Center"
		case strings.Contains(low, "pico connect.app/contents/macos/pico connect"):
			kind, binary = "connect", "/Applications/PICO Connect.app/Contents/MacOS/PICO Connect"
		case strings.Contains(low, "ps_server") || strings.Contains(low, "pico streaming service"):
			kind, binary = "ps_server", "/Library/Application Support/PICO Streaming Service.app/Contents/MacOS/ps_server"
		default:
			continue
		}
		seen[pid] = true
		out = append(out, ProcessInfo{PID: pid, Kind: kind, Binary: binary})
	}
	return out
}

// CodesignInfo is the parsed `codesign -dv` identity.
type CodesignInfo struct {
	Identifier string
	TeamID     string
	Authority  string
}

func ParseCodesignDV(raw string) CodesignInfo {
	var info CodesignInfo
	for _, line := range strings.Split(raw, "\n") {
		kv := strings.SplitN(strings.TrimSpace(line), "=", 2)
		if len(kv) != 2 {
			continue
		}
		key := strings.TrimSpace(kv[0])
		val := strings.TrimSpace(kv[1])
		switch key {
		case "Identifier":
			info.Identifier = val
		case "TeamIdentifier":
			info.TeamID = val
		case "Authority":
			if info.Authority == "" {
				info.Authority = val
			}
		}
	}
	return info
}

var (
	reVersionName = regexp.MustCompile(`versionName=([^\s]+)`)
	reVersionCode = regexp.MustCompile(`versionCode=(\d+)`)
)

// ParseHeadsetPackageVersion extracts versionName/versionCode from
// `adb shell dumpsys package com.picovr.picostreamassistant`.
func ParseHeadsetPackageVersion(raw string) (versionName, versionCode string) {
	if m := reVersionName.FindStringSubmatch(raw); m != nil {
		versionName = m[1]
	}
	if m := reVersionCode.FindStringSubmatch(raw); m != nil {
		versionCode = m[1]
	}
	return versionName, versionCode
}

var plistShortVersionRe = regexp.MustCompile(`<key>\s*CFBundleShortVersionString\s*</key>\s*<string>\s*([^<]+?)\s*</string>`)

// ParsePlistShortVersion extracts CFBundleShortVersionString from an XML plist
// (fallback when `defaults read` is unavailable).
func ParsePlistShortVersion(data []byte) string {
	m := plistShortVersionRe.FindSubmatch(data)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(string(m[1]))
}

// TrackMatch reports whether a dotted version belongs to the expected
// major.minor baseline track (e.g. "20.6.7" -> track "20.6").
func TrackMatch(version, track string) bool {
	version = strings.TrimSpace(version)
	if version == "" || track == "" {
		return false
	}
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		return strings.HasPrefix(version, track)
	}
	return parts[0]+"."+parts[1] == track
}

// FlexSize accepts a JSON [w,h] array (displaySize) or {"width","height"} object.
type FlexSize struct {
	W int `json:"w"`
	H int `json:"h"`
}

func (s *FlexSize) UnmarshalJSON(b []byte) error {
	var arr []int
	if err := json.Unmarshal(b, &arr); err == nil && len(arr) >= 2 {
		s.W, s.H = arr[0], arr[1]
		return nil
	}
	var obj struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	}
	if err := json.Unmarshal(b, &obj); err != nil {
		return err
	}
	s.W, s.H = obj.Width, obj.Height
	return nil
}

func (s FlexSize) String() string {
	if s.W <= 0 || s.H <= 0 {
		return "unknown"
	}
	return fmt.Sprintf("%dx%d", s.W, s.H)
}
