// Package device implements the `spacepro device` command group: a strictly
// read-only, repeatable snapshot of the live PICO Space Pro baseline
// (transport, identity properties, watched package versions, foreground focus,
// battery, thermal, storage, Wi-Fi/MLO, ANR evidence, and Mac-side bridge
// LaunchAgent/port health) plus a local snapshot diff for handoff and
// attribution.
//
// Every device probe is a read-only adb invocation (getprop / pm list /
// dumpsys / ls); the package never issues install, launch, stop, settings put,
// or any other mutating command. All device and host access goes through
// internal/cli.CommandRunner and injectable hooks so the full collection and
// health logic is unit-testable with cli.FakeRunner.
package device

import (
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
)

// SnapshotSchemaVersion is the version of the snapshot artifact contract
// written by `device snapshot --out` and consumed by `device diff`.
const SnapshotSchemaVersion = "device-snapshot/1"

// DefaultAgentLabel is the user LaunchAgent installed by
// `spacepro wireless bridge-install`.
const DefaultAgentLabel = "com.boulea7.spacepro-wireless"

// Health status labels used by HealthCheck.Status and HealthReport.Status.
const (
	StatusOK       = "ok"
	StatusWarn     = "warn"
	StatusCritical = "critical"
	StatusSkip     = "skip"
)

// DefaultWatchPackages is the project's own kit/test packages, the companion
// product apps, and the infrastructure packages whose versions and ANRs matter
// for pre-queue health checks and cross-time attribution.
//
// Package names are public identifiers (not secrets); the device serial and
// LAN addresses attached to a snapshot are redacted by the CLI Envelope layer
// unless --no-redact is passed.
var DefaultWatchPackages = []string{
	// spacepro kit first-party apps and their test variants
	"dev.spacepro.orbitcourier",
	"dev.spacepro.orbitcourier.test",
	"dev.spacepro.stereoviewer",
	"dev.spacepro.stereoviewer.test",
	"dev.spacepro.tracing",
	"dev.spacepro.tracing.test",
	"dev.spacepro.measure",
	"dev.spacepro.measure.test",
	"dev.spacepro.trackerharness",
	"com.example.spacepro",
	// Companion spatial products
	"dev.buffin.spatial",
	"dev.buffin.spatial.qa32",
	"com.example.persona.spacepro",
	"com.nwverse.openlark.spacepro",
	"dev.holovoice.xr.debug",
	"dev.netsight.mr",
	"dev.gazedrop.xr",
	"dev.neoncoaster.xr",
	"dev.picospace.echogarden",
	"dev.picospace.echogarden.smoke",
	"dev.picospace.postcards",
	// Connectivity / streaming / paid reference apps
	"com.follow.clash",
	"com.tailscale.ipn",
	"com.picovr.picostreamassistant",
	"com.woodfordxr.depthray",
}

// coreBridgePorts are the loopback ports owned by the wireless LaunchAgent
// bridge (see internal/wireless/bridge.go).
var coreBridgePorts = []PortProbe{
	{Port: 15555, Role: "bridge-adb"},
	{Port: 12222, Role: "bridge-ssh"},
	{Port: 13342, Role: "bridge-cast"},
}

// companionPorts are the reverse-tunnel ports of the companion spatial daemons.
// They are informational: a closed companion port is not a snapshot failure.
var companionPorts = []PortProbe{
	{Port: 3333, Role: "companion-openlark"},
	{Port: 8081, Role: "companion-openlark"},
	{Port: 18660, Role: "companion-persona"},
	{Port: 18662, Role: "companion-persona"},
	{Port: 19514, Role: "companion-buffin"},
	{Port: 9477, Role: "companion-netsight"},
	{Port: 9488, Role: "companion-holovoice"},
	{Port: 9499, Role: "companion-gazedrop"},
}

// Options configures one snapshot collection run.
type Options struct {
	WatchPackages   []string
	AllPackages     bool
	ANRWindow       time.Duration
	SkipHost        bool
	AgentLabel      string
	FailOnUnhealthy bool
}

// HostInfo describes the Mac running spacepro.
type HostInfo struct {
	OS   string `json:"os"`
	Arch string `json:"arch"`
}

// TransportReport summarizes `adb devices -l` and the deterministic selection.
type TransportReport struct {
	ActiveSerial              string      `json:"active_serial,omitempty"`
	ActiveTransport           string      `json:"active_transport,omitempty"`
	ActiveState               string      `json:"active_state,omitempty"`
	USBOnline                 int         `json:"usb_online"`
	WiFiOnline                int         `json:"wifi_online"`
	OtherOnline               int         `json:"other_online"`
	Unauthorized              int         `json:"unauthorized"`
	MultiTransportSameHeadset bool        `json:"multi_transport_same_headset"`
	Selection                 string      `json:"selection,omitempty"`
	Devices                   []DeviceRef `json:"devices"`
}

// DeviceRef is the JSON-safe subset of adb.Device carried in a snapshot.
type DeviceRef struct {
	Serial      string `json:"serial"`
	State       string `json:"state"`
	Transport   string `json:"transport"`
	Model       string `json:"model,omitempty"`
	Product     string `json:"product,omitempty"`
	DeviceID    string `json:"device_id,omitempty"`
	TransportID string `json:"transport_id,omitempty"`
}

// Identity holds the key `getprop` baseline for the headset.
type Identity struct {
	Model            string `json:"model,omitempty"`
	Brand            string `json:"brand,omitempty"`
	Manufacturer     string `json:"manufacturer,omitempty"`
	Product          string `json:"product,omitempty"`
	Device           string `json:"device,omitempty"`
	PICOProductName  string `json:"pico_product_name,omitempty"`
	BuildDisplayID   string `json:"build_display_id,omitempty"`
	BuildFingerprint string `json:"build_fingerprint,omitempty"`
	AndroidRelease   string `json:"android_release,omitempty"`
	SDK              int    `json:"sdk,omitempty"`
	SecurityPatch    string `json:"security_patch,omitempty"`
	Serial           string `json:"serial,omitempty"`
	BootFlashLocked  *int   `json:"boot_flash_locked,omitempty"`
	Debuggable       *int   `json:"debuggable,omitempty"`
	ABI              string `json:"abi,omitempty"`
	Error            string `json:"error,omitempty"`
}

// PackageVersion is one parsed package version record.
type PackageVersion struct {
	Package      string `json:"package"`
	VersionName  string `json:"version_name,omitempty"`
	VersionCode  int64  `json:"version_code,omitempty"`
	FirstInstall string `json:"first_install_time,omitempty"`
	LastUpdate   string `json:"last_update_time,omitempty"`
}

// PackagesReport is the package baseline section.
type PackagesReport struct {
	ThirdPartyCount    int              `json:"third_party_count"`
	ThirdPartyPackages []string         `json:"third_party_packages,omitempty"`
	Watch              []string         `json:"watch"`
	Watched            []PackageVersion `json:"watched"`
	Missing            []string         `json:"missing,omitempty"`
	All                []PackageVersion `json:"all,omitempty"`
	Error              string           `json:"error,omitempty"`
}

// FocusInfo records the foreground/resumed component at collection time.
type FocusInfo struct {
	Package   string `json:"package,omitempty"`
	Activity  string `json:"activity,omitempty"`
	Component string `json:"component,omitempty"`
	Source    string `json:"source,omitempty"`
}

// BatteryInfo is the parsed `dumpsys battery` record. Temperatures are Celsius.
type BatteryInfo struct {
	Level          int     `json:"level"`
	Scale          int     `json:"scale,omitempty"`
	TemperatureC   float64 `json:"temperature_c"`
	TemperatureRaw int     `json:"temperature_raw,omitempty"`
	Status         int     `json:"status"`
	StatusLabel    string  `json:"status_label"`
	Health         int     `json:"health"`
	HealthLabel    string  `json:"health_label"`
	Present        bool    `json:"present"`
	ACPowered      bool    `json:"ac_powered"`
	USBPowered     bool    `json:"usb_powered"`
	DockPowered    bool    `json:"dock_powered"`
	VoltageMV      int     `json:"voltage_mv,omitempty"`
}

// ThermalTemp is one cached Temperature entry from `dumpsys thermalservice`.
type ThermalTemp struct {
	Name   string  `json:"name"`
	Type   int     `json:"type"`
	ValueC float64 `json:"value_c"`
	Status int     `json:"status"`
}

// ThermalInfo is the parsed thermal service state with aggregated hotspots.
type ThermalInfo struct {
	Status       int           `json:"status"`
	StatusLabel  string        `json:"status_label"`
	SkinC        float64       `json:"skin_c,omitempty"`
	BatteryC     float64       `json:"battery_c,omitempty"`
	MaxCPUC      float64       `json:"max_cpu_c,omitempty"`
	MaxGPUC      float64       `json:"max_gpu_c,omitempty"`
	Temperatures []ThermalTemp `json:"temperatures,omitempty"`
}

// StorageInfo is the parsed `dumpsys diskstats` data partition.
type StorageInfo struct {
	DataFreeKB      int64   `json:"data_free_kb"`
	DataTotalKB     int64   `json:"data_total_kb"`
	DataFreePercent float64 `json:"data_free_percent"`
	SystemFreeKB    int64   `json:"system_free_kb,omitempty"`
	SystemTotalKB   int64   `json:"system_total_kb,omitempty"`
	MetadataFreeKB  int64   `json:"metadata_free_kb,omitempty"`
	MetadataTotalKB int64   `json:"metadata_total_kb,omitempty"`
	AppSizeBytes    int64   `json:"app_size_bytes,omitempty"`
}

// ANRTraceFile is one entry of `ls -lt /data/anr`.
type ANRTraceFile struct {
	Name      string     `json:"name"`
	SizeBytes int64      `json:"size_bytes"`
	Modified  string     `json:"modified"`
	Timestamp *time.Time `json:"timestamp,omitempty"`
}

// ANREvent is one parsed ANR signal from a trace Subject line or exit-info.
type ANREvent struct {
	Source    string     `json:"source"` // anr_trace_subject | exit_info
	Package   string     `json:"package,omitempty"`
	Activity  string     `json:"activity,omitempty"`
	Reason    string     `json:"reason,omitempty"`
	Timestamp *time.Time `json:"timestamp,omitempty"`
	Trace     string     `json:"trace,omitempty"`
	File      string     `json:"file,omitempty"`
}

// ANRReport is the ANR evidence section.
type ANRReport struct {
	TraceFiles    []ANRTraceFile `json:"trace_files"`
	Events        []ANREvent     `json:"events"`
	WindowHours   int            `json:"window_hours"`
	RecentWatched []ANREvent     `json:"recent_watched_anrs,omitempty"`
	Error         string         `json:"error,omitempty"`
}

// PortProbe is one loopback TCP port checked on the host.
type PortProbe struct {
	Port int    `json:"port"`
	Role string `json:"role"`
	Open bool   `json:"open"`
}

// HostHealth is the Mac-side bridge/LaunchAgent section.
type HostHealth struct {
	Platform          string      `json:"platform"`
	Checked           bool        `json:"checked"`
	SkippedReason     string      `json:"skipped_reason,omitempty"`
	LaunchAgentLabel  string      `json:"launch_agent_label,omitempty"`
	LaunchAgentLoaded bool        `json:"launch_agent_loaded"`
	LaunchAgentState  string      `json:"launch_agent_state,omitempty"`
	Ports             []PortProbe `json:"ports"`
}

// HealthCheck is one evaluated patrol finding.
type HealthCheck struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Status      string         `json:"status"`
	Summary     string         `json:"summary"`
	Remediation string         `json:"remediation,omitempty"`
	Details     map[string]any `json:"details,omitempty"`
}

// HealthReport is the overall verdict and per-check findings.
type HealthReport struct {
	Status      string        `json:"status"`
	Counts      HealthCounts  `json:"counts"`
	Checks      []HealthCheck `json:"checks"`
	Conclusions []string      `json:"conclusions"`
}

// HealthCounts counts checks by status.
type HealthCounts struct {
	OK       int `json:"ok"`
	Warn     int `json:"warn"`
	Critical int `json:"critical"`
	Skip     int `json:"skip"`
}

// Snapshot is the canonical `spacepro device snapshot` artifact.
type Snapshot struct {
	SchemaVersion    string          `json:"schema_version"`
	CollectedAt      time.Time       `json:"collected_at"`
	Host             HostInfo        `json:"host"`
	Transport        TransportReport `json:"transport"`
	Identity         Identity        `json:"identity"`
	Packages         PackagesReport  `json:"packages"`
	Focus            FocusInfo       `json:"focus"`
	Battery          *BatteryInfo    `json:"battery,omitempty"`
	Thermal          *ThermalInfo    `json:"thermal,omitempty"`
	Storage          *StorageInfo    `json:"storage,omitempty"`
	WiFi             *adb.WiFiStatus `json:"wifi,omitempty"`
	ANR              ANRReport       `json:"anr"`
	HostHealth       HostHealth      `json:"host_health"`
	Health           HealthReport    `json:"health"`
	CollectionErrors []string        `json:"collection_errors,omitempty"`
}

// PlannedCommand is one read-only probe in a --dry-run collection plan.
type PlannedCommand struct {
	Step     int    `json:"step"`
	Target   string `json:"target"` // adb | host
	Kind     string `json:"kind"`   // devices | shell | launchctl | tcp-dial
	ReadOnly bool   `json:"read_only"`
	Command  string `json:"command"`
}

// SnapshotPlan is the `device snapshot --dry-run` payload.
type SnapshotPlan struct {
	DryRun       bool             `json:"dry_run"`
	ReadOnly     bool             `json:"read_only"`
	DeviceSerial string           `json:"device_serial,omitempty"`
	Commands     []PlannedCommand `json:"commands"`
	Notes        []string         `json:"notes"`
}
