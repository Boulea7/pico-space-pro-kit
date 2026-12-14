package device

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
)

// ChangeKind classifies a diff entry.
const (
	ChangeChanged = "changed"
	ChangeAdded   = "added"
	ChangeRemoved = "removed"
)

// Change is one scalar field difference between two snapshots.
type Change struct {
	Section string `json:"section"`
	Field   string `json:"field"`
	Kind    string `json:"kind"`
	From    any    `json:"from,omitempty"`
	To      any    `json:"to,omitempty"`
}

// PackageChange is a watched-package version difference.
type PackageChange struct {
	Package     string `json:"package"`
	Kind        string `json:"kind"`
	FromVersion string `json:"from_version,omitempty"`
	ToVersion   string `json:"to_version,omitempty"`
}

// DiffReport is the structured payload of `spacepro device diff`.
type DiffReport struct {
	FromPath        string          `json:"from_path"`
	ToPath          string          `json:"to_path"`
	FromCollectedAt *time.Time      `json:"from_collected_at,omitempty"`
	ToCollectedAt   *time.Time      `json:"to_collected_at,omitempty"`
	FromHealth      string          `json:"from_health,omitempty"`
	ToHealth        string          `json:"to_health,omitempty"`
	ChangeCount     int             `json:"change_count"`
	Changes         []Change        `json:"changes"`
	PackageChanges  []PackageChange `json:"package_changes,omitempty"`
}

// LoadSnapshotFile reads a snapshot artifact produced by `device snapshot
// --out`. It accepts both the raw Snapshot JSON and a full spacepro Envelope
// (`{"ok":true,"data":{...}}`) so agents can diff captured stdout directly.
func LoadSnapshotFile(path string) (*Snapshot, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read snapshot %q: %w", path, err)
	}
	return ParseSnapshotArtifact(raw)
}

// ParseSnapshotArtifact decodes either a raw snapshot or an Envelope-wrapped
// snapshot.
func ParseSnapshotArtifact(raw []byte) (*Snapshot, error) {
	var probe struct {
		OK   *bool           `json:"ok"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, fmt.Errorf("invalid snapshot JSON: %w", err)
	}
	if probe.OK != nil && len(probe.Data) > 0 {
		var s Snapshot
		if err := json.Unmarshal(probe.Data, &s); err != nil {
			return nil, fmt.Errorf("invalid envelope data in snapshot: %w", err)
		}
		return &s, nil
	}
	var s Snapshot
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("invalid snapshot JSON: %w", err)
	}
	if s.SchemaVersion == "" && s.CollectedAt.IsZero() {
		return nil, fmt.Errorf("file is neither a device snapshot nor a spacepro Envelope")
	}
	return &s, nil
}

// DiffSnapshots compares two snapshots and returns the ordered change report.
func DiffSnapshots(from, to *Snapshot, fromPath, toPath string) *DiffReport {
	d := &DiffReport{
		FromPath:        fromPath,
		ToPath:          toPath,
		FromCollectedAt: &from.CollectedAt,
		ToCollectedAt:   &to.CollectedAt,
		FromHealth:      from.Health.Status,
		ToHealth:        to.Health.Status,
		Changes:         []Change{},
	}

	add := func(section, field string, fromVal, toVal any) {
		if equalAny(fromVal, toVal) {
			return
		}
		kind := ChangeChanged
		if isZeroValue(fromVal) {
			kind = ChangeAdded
		} else if isZeroValue(toVal) {
			kind = ChangeRemoved
		}
		d.Changes = append(d.Changes, Change{Section: section, Field: field, Kind: kind, From: fromVal, To: toVal})
	}

	// Identity / firmware.
	fi, ti := from.Identity, to.Identity
	add("identity", "model", fi.Model, ti.Model)
	add("identity", "pico_product_name", fi.PICOProductName, ti.PICOProductName)
	add("identity", "build_display_id", fi.BuildDisplayID, ti.BuildDisplayID)
	add("identity", "build_fingerprint", fi.BuildFingerprint, ti.BuildFingerprint)
	add("identity", "android_release", fi.AndroidRelease, ti.AndroidRelease)
	add("identity", "sdk", fi.SDK, ti.SDK)
	add("identity", "security_patch", fi.SecurityPatch, ti.SecurityPatch)
	add("identity", "boot_flash_locked", intPtrValue(fi.BootFlashLocked), intPtrValue(ti.BootFlashLocked))
	add("identity", "debuggable", intPtrValue(fi.Debuggable), intPtrValue(ti.Debuggable))

	// Transport.
	ft, tt := from.Transport, to.Transport
	add("transport", "active_transport", ft.ActiveTransport, tt.ActiveTransport)
	add("transport", "usb_online", ft.USBOnline, tt.USBOnline)
	add("transport", "wifi_online", ft.WiFiOnline, tt.WiFiOnline)
	add("transport", "unauthorized", ft.Unauthorized, tt.Unauthorized)

	// Focus.
	add("focus", "component", from.Focus.Component, to.Focus.Component)

	// Battery.
	if from.Battery != nil && to.Battery != nil {
		add("battery", "level", from.Battery.Level, to.Battery.Level)
		add("battery", "temperature_c", round1(from.Battery.TemperatureC), round1(to.Battery.TemperatureC))
		add("battery", "status", from.Battery.StatusLabel, to.Battery.StatusLabel)
		add("battery", "health", from.Battery.HealthLabel, to.Battery.HealthLabel)
	} else {
		add("battery", "present", from.Battery != nil, to.Battery != nil)
	}

	// Thermal.
	if from.Thermal != nil && to.Thermal != nil {
		add("thermal", "status", from.Thermal.StatusLabel, to.Thermal.StatusLabel)
		add("thermal", "skin_c", round1(from.Thermal.SkinC), round1(to.Thermal.SkinC))
		add("thermal", "max_cpu_c", round1(from.Thermal.MaxCPUC), round1(to.Thermal.MaxCPUC))
		add("thermal", "max_gpu_c", round1(from.Thermal.MaxGPUC), round1(to.Thermal.MaxGPUC))
	} else {
		add("thermal", "present", from.Thermal != nil, to.Thermal != nil)
	}

	// Storage.
	if from.Storage != nil && to.Storage != nil {
		add("storage", "data_free_percent", round1(from.Storage.DataFreePercent), round1(to.Storage.DataFreePercent))
		add("storage", "data_free_kb", from.Storage.DataFreeKB, to.Storage.DataFreeKB)
	} else {
		add("storage", "present", from.Storage != nil, to.Storage != nil)
	}

	// Wi-Fi / MLO signature.
	add("wifi", "band", wifiBandSig(from.WiFi), wifiBandSig(to.WiFi))
	add("wifi", "link_speed_mbps", wifiLinkSig(from.WiFi), wifiLinkSig(to.WiFi))
	add("wifi", "mlo_links", wifiMLOsig(from.WiFi), wifiMLOsig(to.WiFi))

	// ANR counts.
	add("anr", "trace_files", len(from.ANR.TraceFiles), len(to.ANR.TraceFiles))
	add("anr", "events", len(from.ANR.Events), len(to.ANR.Events))
	add("anr", "recent_watched", len(from.ANR.RecentWatched), len(to.ANR.RecentWatched))

	// Host bridge.
	add("host_health", "launch_agent_state", from.HostHealth.LaunchAgentState, to.HostHealth.LaunchAgentState)
	add("host_health", "core_ports_open", corePortSig(from.HostHealth), corePortSig(to.HostHealth))

	// Overall verdict and per-check status map.
	add("health", "status", from.Health.Status, to.Health.Status)
	add("health", "checks", checkStatusSig(from.Health), checkStatusSig(to.Health))

	// Package versions.
	d.PackageChanges = diffPackages(from.Packages.Watched, to.Packages.Watched)
	for _, pc := range d.PackageChanges {
		d.Changes = append(d.Changes, Change{
			Section: "packages", Field: pc.Package, Kind: pc.Kind,
			From: pc.FromVersion, To: pc.ToVersion,
		})
	}

	d.ChangeCount = len(d.Changes)
	return d
}

func diffPackages(from, to []PackageVersion) []PackageChange {
	fm := make(map[string]PackageVersion, len(from))
	tm := make(map[string]PackageVersion, len(to))
	for _, p := range from {
		fm[p.Package] = p
	}
	for _, p := range to {
		tm[p.Package] = p
	}
	var out []PackageChange
	for pkg, fp := range fm {
		tp, ok := tm[pkg]
		switch {
		case !ok:
			out = append(out, PackageChange{Package: pkg, Kind: ChangeRemoved, FromVersion: versionLabel(fp)})
		case fp.VersionName != tp.VersionName || fp.VersionCode != tp.VersionCode:
			out = append(out, PackageChange{
				Package: pkg, Kind: ChangeChanged,
				FromVersion: versionLabel(fp), ToVersion: versionLabel(tp),
			})
		}
	}
	for pkg, tp := range tm {
		if _, ok := fm[pkg]; !ok {
			out = append(out, PackageChange{Package: pkg, Kind: ChangeAdded, ToVersion: versionLabel(tp)})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Package < out[j].Package })
	return out
}

func versionLabel(p PackageVersion) string {
	if p.VersionName != "" {
		return p.VersionName
	}
	if p.VersionCode > 0 {
		return fmt.Sprintf("code-%d", p.VersionCode)
	}
	return "unknown"
}

func wifiBandSig(ws *adb.WiFiStatus) string {
	if ws == nil {
		return ""
	}
	return ws.Band
}

func wifiLinkSig(ws *adb.WiFiStatus) int {
	if ws == nil {
		return 0
	}
	return ws.LinkSpeedMbps
}

// wifiMLOsig is a compact stable signature of the affiliated MLO links so a
// rate/channel change shows up in diffs without embedding raw radio records.
func wifiMLOsig(ws *adb.WiFiStatus) string {
	if ws == nil || len(ws.AffiliatedMLOLinks) == 0 {
		return ""
	}
	parts := make([]string, 0, len(ws.AffiliatedMLOLinks))
	for _, l := range ws.AffiliatedMLOLinks {
		rx, tx := "-", "-"
		if l.RxPHYMbps != nil {
			rx = fmt.Sprintf("%d", *l.RxPHYMbps)
		}
		if l.TxPHYMbps != nil {
			tx = fmt.Sprintf("%d", *l.TxPHYMbps)
		}
		parts = append(parts, fmt.Sprintf("%s/%s/ch%d/rx%s/tx%s", l.State, l.Band, l.Channel, rx, tx))
	}
	sort.Strings(parts)
	return strings.Join(parts, ";")
}

func corePortSig(h HostHealth) string {
	var open []int
	for _, p := range h.Ports {
		if p.Open && strings.HasPrefix(p.Role, "bridge-") {
			open = append(open, p.Port)
		}
	}
	sort.Ints(open)
	return intsCSV(open)
}

func checkStatusSig(h HealthReport) string {
	var parts []string
	for _, c := range h.Checks {
		parts = append(parts, c.ID+"="+c.Status)
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

func intPtrValue(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func round1(f float64) float64 {
	return float64(int(f*10+0.5)) / 10
}

func intsCSV(xs []int) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = fmt.Sprintf("%d", x)
	}
	return strings.Join(parts, ",")
}

func equalAny(a, b any) bool {
	return fmt.Sprintf("%v", a) == fmt.Sprintf("%v", b)
}

func isZeroValue(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return x == ""
	case int:
		return x == 0
	case float64:
		return x == 0
	case bool:
		return !x
	default:
		return false
	}
}
