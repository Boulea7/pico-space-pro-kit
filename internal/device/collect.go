package device

import (
	"context"
	"fmt"
	"net"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// identityProps are the one-round-trip getprop baseline properties.
var identityProps = []string{
	"ro.product.model",
	"ro.product.brand",
	"ro.product.manufacturer",
	"ro.product.name",
	"ro.product.device",
	"ro.pxr.product.name",
	"ro.build.display.id",
	"ro.build.fingerprint",
	"ro.build.version.release",
	"ro.build.version.sdk",
	"ro.build.version.security_patch",
	"ro.serialno",
	"ro.boot.flash.locked",
	"ro.debuggable",
	"ro.product.cpu.abi",
}

// Hooks injects host-side dependencies for deterministic unit tests.
type Hooks struct {
	// Now supplies the snapshot timestamp; defaults to time.Now.
	Now func() time.Time
	// DialTCP probes a loopback TCP port; defaults to a 1s net.Dialer.
	DialTCP func(ctx context.Context, addr string) error
	// UID supplies the current user id for `launchctl print gui/<uid>/...`;
	// defaults to os.Getuid.
	UID func() int
	// Sleep supplies an interruptible timer for `device wait`; defaults to defaultWaitSleep.
	Sleep func(ctx context.Context, d time.Duration) error
	// GOOS names the host operating system for the host-bridge checks;
	// defaults to runtime.GOOS. Tests pin it so results do not depend on the
	// machine running them.
	GOOS string
}

// DefaultHooks returns production clock and interruptible sleep hooks.
func DefaultHooks() Hooks {
	return Hooks{Now: time.Now, Sleep: defaultWaitSleep}
}

// Collector runs the read-only snapshot recipe against one resolved device.
type Collector struct {
	Client *adb.Client
	Runner cli.CommandRunner
	Opts   Options
	Hooks  Hooks
}

// NewCollector constructs a Collector with defaulted hooks and options.
func NewCollector(client *adb.Client, runner cli.CommandRunner, opts Options, hooks Hooks) *Collector {
	if runner == nil {
		runner = cli.OSRunner{}
	}
	if len(opts.WatchPackages) == 0 {
		opts.WatchPackages = append([]string(nil), DefaultWatchPackages...)
	}
	if opts.ANRWindow <= 0 {
		opts.ANRWindow = 168 * time.Hour // 7 days
	}
	if strings.TrimSpace(opts.AgentLabel) == "" {
		opts.AgentLabel = DefaultAgentLabel
	}
	if hooks.Now == nil {
		hooks.Now = time.Now
	}
	if hooks.DialTCP == nil {
		hooks.DialTCP = defaultDialTCP
	}
	if hooks.UID == nil {
		hooks.UID = os.Getuid
	}
	if hooks.GOOS == "" {
		hooks.GOOS = runtime.GOOS
	}
	return &Collector{Client: client, Runner: runner, Opts: opts, Hooks: hooks}
}

func defaultDialTCP(ctx context.Context, addr string) error {
	d := net.Dialer{Timeout: 1000 * time.Millisecond}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	return conn.Close()
}

// WatchSet returns the configured watched package set.
func (c *Collector) WatchSet() map[string]bool {
	set := make(map[string]bool, len(c.Opts.WatchPackages))
	for _, p := range c.Opts.WatchPackages {
		if p != "" {
			set[p] = true
		}
	}
	return set
}

// Collect runs every read-only probe and evaluates the health verdict.
// Device resolution itself is performed by the command before calling Collect;
// individual section failures are recorded on the snapshot instead of aborting.
func (c *Collector) Collect(ctx context.Context, devices []adb.Device, active adb.Device, selection string) *Snapshot {
	now := c.Hooks.Now()
	snap := &Snapshot{
		SchemaVersion: SnapshotSchemaVersion,
		CollectedAt:   now.UTC(),
		Host:          HostInfo{OS: c.Hooks.GOOS, Arch: runtime.GOARCH},
		Transport:     buildTransport(devices, active, selection),
		Packages: PackagesReport{
			Watch: append([]string(nil), c.Opts.WatchPackages...),
		},
		ANR: ANRReport{WindowHours: int(c.Opts.ANRWindow / time.Hour)},
	}

	c.collectIdentity(ctx, snap)
	c.collectPackages(ctx, snap)
	c.collectFocus(ctx, snap)
	c.collectBattery(ctx, snap)
	c.collectThermal(ctx, snap)
	c.collectStorage(ctx, snap)
	c.collectWiFi(ctx, snap)
	c.collectANR(ctx, snap)
	c.collectHost(ctx, snap)

	snap.ANR.RecentWatched = RecentWatchedANRs(snap.ANR.Events, c.WatchSet(), c.Opts.ANRWindow, snap.CollectedAt)
	snap.Health = EvaluateHealth(snap)
	return snap
}

func (c *Collector) addError(snap *Snapshot, section, format string, args ...any) {
	msg := section + ": " + fmt.Sprintf(format, args...)
	snap.CollectionErrors = append(snap.CollectionErrors, msg)
}

func buildTransport(devices []adb.Device, active adb.Device, selection string) TransportReport {
	t := TransportReport{
		ActiveSerial:    active.Serial,
		ActiveTransport: active.Transport,
		ActiveState:     active.State,
		Selection:       selection,
		Devices:         make([]DeviceRef, 0, len(devices)),
	}
	usbModels := map[string]bool{}
	wifiSameModel := false
	for _, d := range devices {
		t.Devices = append(t.Devices, DeviceRef{
			Serial: d.Serial, State: d.State, Transport: d.Transport,
			Model: d.Model, Product: d.Product, DeviceID: d.DeviceID, TransportID: d.TransportID,
		})
		if d.State != "device" {
			if d.State == "unauthorized" {
				t.Unauthorized++
			}
			continue
		}
		switch {
		case strings.HasPrefix(d.Serial, "emulator-"):
			t.OtherOnline++
		case d.Transport == "wifi" || strings.Contains(d.Serial, ":"):
			t.WiFiOnline++
			if d.Model != "" {
				for m := range usbModels {
					if m == d.Model {
						wifiSameModel = true
					}
				}
			}
		default:
			t.USBOnline++
			if d.Model != "" {
				usbModels[d.Model] = true
			}
		}
	}
	t.MultiTransportSameHeadset = t.USBOnline >= 1 && t.WiFiOnline >= 1 && wifiSameModel
	return t
}

func (c *Collector) collectIdentity(ctx context.Context, snap *Snapshot) {
	props, err := c.Client.GetProps(ctx, identityProps...)
	if err != nil {
		snap.Identity.Error = err.Error()
		c.addError(snap, "identity", "%v", err)
		return
	}
	id := Identity{
		Model:            props["ro.product.model"],
		Brand:            props["ro.product.brand"],
		Manufacturer:     props["ro.product.manufacturer"],
		Product:          props["ro.product.name"],
		Device:           props["ro.product.device"],
		PICOProductName:  props["ro.pxr.product.name"],
		BuildDisplayID:   props["ro.build.display.id"],
		BuildFingerprint: props["ro.build.fingerprint"],
		AndroidRelease:   props["ro.build.version.release"],
		SecurityPatch:    props["ro.build.version.security_patch"],
		Serial:           props["ro.serialno"],
		ABI:              props["ro.product.cpu.abi"],
	}
	if n, err := strconv.Atoi(props["ro.build.version.sdk"]); err == nil {
		id.SDK = n
	}
	if n, err := strconv.Atoi(props["ro.boot.flash.locked"]); err == nil {
		id.BootFlashLocked = &n
	}
	if n, err := strconv.Atoi(props["ro.debuggable"]); err == nil {
		id.Debuggable = &n
	}
	snap.Identity = id
}

func (c *Collector) collectPackages(ctx context.Context, snap *Snapshot) {
	listOut, err := c.Client.Shell(ctx, "pm list packages -3")
	if err != nil {
		snap.Packages.Error = "pm list packages -3 failed: " + err.Error()
		c.addError(snap, "packages", "%v", err)
	} else {
		names := ParsePackageListNames(listOut)
		snap.Packages.ThirdPartyCount = len(names)
		snap.Packages.ThirdPartyPackages = names
	}

	dumpOut, err := c.Client.Shell(ctx, "dumpsys package")
	if err != nil {
		snap.Packages.Error = firstNonEmpty(snap.Packages.Error, "dumpsys package failed: "+err.Error())
		c.addError(snap, "packages", "%v", err)
		return
	}
	watch := c.WatchSet()
	rows := ParsePackageDump(dumpOut, watch)
	byName := make(map[string]PackageVersion, len(rows))
	for _, r := range rows {
		byName[r.Package] = r
	}
	for _, pkg := range c.Opts.WatchPackages {
		if v, ok := byName[pkg]; ok {
			snap.Packages.Watched = append(snap.Packages.Watched, v)
		} else {
			snap.Packages.Missing = append(snap.Packages.Missing, pkg)
		}
	}
	sort.Slice(snap.Packages.Watched, func(i, j int) bool { return snap.Packages.Watched[i].Package < snap.Packages.Watched[j].Package })
	if c.Opts.AllPackages {
		snap.Packages.All = ParsePackageDump(dumpOut, nil)
	}
}

func (c *Collector) collectFocus(ctx context.Context, snap *Snapshot) {
	out, err := c.Client.Shell(ctx, "dumpsys activity activities")
	if err != nil {
		c.addError(snap, "focus", "%v", err)
		return
	}
	snap.Focus = ParseFocus(out)
}

func (c *Collector) collectBattery(ctx context.Context, snap *Snapshot) {
	out, err := c.Client.Shell(ctx, "dumpsys battery")
	if err != nil {
		c.addError(snap, "battery", "%v", err)
		return
	}
	snap.Battery = ParseBattery(out)
}

func (c *Collector) collectThermal(ctx context.Context, snap *Snapshot) {
	out, err := c.Client.Shell(ctx, "dumpsys thermalservice")
	if err != nil {
		c.addError(snap, "thermal", "%v", err)
		return
	}
	snap.Thermal = ParseThermal(out)
}

func (c *Collector) collectStorage(ctx context.Context, snap *Snapshot) {
	out, err := c.Client.Shell(ctx, "dumpsys diskstats")
	if err != nil {
		c.addError(snap, "storage", "%v", err)
		return
	}
	snap.Storage = ParseDiskStats(out)
}

func (c *Collector) collectWiFi(ctx context.Context, snap *Snapshot) {
	ws, err := c.Client.WiFiStatus(ctx)
	if err != nil {
		c.addError(snap, "wifi", "%v", err)
		return
	}
	snap.WiFi = &ws
}

func (c *Collector) collectANR(ctx context.Context, snap *Snapshot) {
	lsOut, err := c.Client.Shell(ctx, "ls -lt /data/anr 2>/dev/null || true")
	if err != nil {
		snap.ANR.Error = "ls /data/anr failed: " + err.Error()
		c.addError(snap, "anr", "%v", err)
	} else {
		snap.ANR.TraceFiles = ParseANRTraceList(lsOut)
	}

	subjectOut, err := c.Client.Shell(ctx, `grep -H -E '^Subject:' /data/anr/anr_* 2>/dev/null || true`)
	if err != nil {
		c.addError(snap, "anr", "subject grep: %v", err)
	} else {
		snap.ANR.Events = append(snap.ANR.Events, ParseANRSubjects(subjectOut)...)
	}

	exitOut, err := c.Client.Shell(ctx, "dumpsys activity exit-info")
	if err != nil {
		c.addError(snap, "anr", "exit-info: %v", err)
	} else {
		snap.ANR.Events = append(snap.ANR.Events, ParseANRExitInfo(exitOut)...)
	}
	// De-duplicate events that describe the same ANR (trace Subject + exit-info).
	snap.ANR.Events = dedupeANREvents(snap.ANR.Events)
}

func dedupeANREvents(events []ANREvent) []ANREvent {
	seen := make(map[string]bool)
	out := make([]ANREvent, 0, len(events))
	for _, ev := range events {
		key := ev.Package + "|" + ev.Activity + "|" + ev.File
		if ev.Timestamp != nil {
			key += "|" + ev.Timestamp.Format("2006-01-02 15:04")
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, ev)
	}
	return out
}

func (c *Collector) collectHost(ctx context.Context, snap *Snapshot) {
	h := HostHealth{Platform: c.Hooks.GOOS, Ports: []PortProbe{}}
	if c.Opts.SkipHost {
		h.Checked = false
		h.SkippedReason = "--no-host"
		snap.HostHealth = h
		return
	}
	if c.Hooks.GOOS != "darwin" {
		h.Checked = false
		h.SkippedReason = "host bridge checks apply to macOS (darwin)"
		snap.HostHealth = h
		return
	}
	h.Checked = true
	h.LaunchAgentLabel = c.Opts.AgentLabel
	uid := c.Hooks.UID()
	svc := "gui/" + strconv.Itoa(uid) + "/" + c.Opts.AgentLabel
	if res, err := c.Runner.Run(ctx, "launchctl", "print", svc); err == nil {
		h.LaunchAgentLoaded = true
		if strings.Contains(res.Stdout, "state = running") {
			h.LaunchAgentState = "running"
		} else if strings.Contains(res.Stdout, "state =") {
			h.LaunchAgentState = "loaded"
		}
	} else {
		h.LaunchAgentState = "not-loaded"
	}

	probes := append([]PortProbe(nil), coreBridgePorts...)
	probes = append(probes, companionPorts...)
	for i := range probes {
		addr := fmt.Sprintf("127.0.0.1:%d", probes[i].Port)
		if err := c.Hooks.DialTCP(ctx, addr); err == nil {
			probes[i].Open = true
		}
	}
	h.Ports = probes
	snap.HostHealth = h
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// RecentWatchedANRs returns ANR events for watched packages inside the window
// ending at now. Events without a parseable timestamp are excluded from the
// time-windowed verdict (they remain in the full Events list).
func RecentWatchedANRs(events []ANREvent, watch map[string]bool, window time.Duration, now time.Time) []ANREvent {
	var out []ANREvent
	for _, ev := range events {
		if !watch[ev.Package] || ev.Timestamp == nil {
			continue
		}
		age := now.Sub(*ev.Timestamp)
		if age >= 0 && age <= window {
			out = append(out, ev)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Timestamp.After(*out[j].Timestamp) })
	return out
}

// EvaluateHealth derives the overall verdict and per-check findings from a
// collected snapshot. It is pure so thresholds are unit-testable.
func EvaluateHealth(s *Snapshot) HealthReport {
	h := HealthReport{Checks: []HealthCheck{}, Conclusions: []string{}}
	add := func(c HealthCheck) { h.Checks = append(h.Checks, c) }

	add(evalTransport(s))
	add(evalIdentity(s))
	add(evalBattery(s))
	add(evalThermal(s))
	add(evalStorage(s))
	add(evalWiFi(s))
	add(evalPackages(s))
	add(evalANR(s))
	add(evalHost(s))
	if len(s.CollectionErrors) > 0 {
		add(HealthCheck{
			ID: "collection_errors", Title: "Collection Errors", Status: StatusWarn,
			Summary: fmt.Sprintf("%d read-only probe(s) returned errors; see collection_errors", len(s.CollectionErrors)),
			Details: map[string]any{"errors": s.CollectionErrors},
		})
	}

	for _, c := range h.Checks {
		switch c.Status {
		case StatusOK:
			h.Counts.OK++
		case StatusWarn:
			h.Counts.Warn++
		case StatusCritical:
			h.Counts.Critical++
		default:
			h.Counts.Skip++
		}
	}
	h.Status = StatusOK
	switch {
	case h.Counts.Critical > 0:
		h.Status = StatusCritical
	case h.Counts.Warn > 0:
		h.Status = StatusWarn
	}
	h.Conclusions = append(h.Conclusions, fmt.Sprintf(
		"Overall health: %s (%d critical, %d warn, %d ok, %d skip).",
		strings.ToUpper(h.Status), h.Counts.Critical, h.Counts.Warn, h.Counts.OK, h.Counts.Skip))
	for _, c := range h.Checks {
		if c.Status == StatusWarn || c.Status == StatusCritical {
			h.Conclusions = append(h.Conclusions, fmt.Sprintf("[%s] %s: %s", strings.ToUpper(c.Status), c.Title, c.Summary))
		}
	}
	if h.Status == StatusOK {
		h.Conclusions = append(h.Conclusions, "All snapshot health checks passed; the device baseline is ready for handoff or a device queue.")
	}
	return h
}

func evalTransport(s *Snapshot) HealthCheck {
	t := s.Transport
	return HealthCheck{
		ID:     "transport",
		Title:  "ADB Transport",
		Status: StatusOK,
		Summary: fmt.Sprintf("Active %s transport; %d USB + %d Wi-Fi online, %d unauthorized",
			t.ActiveTransport, t.USBOnline, t.WiFiOnline, t.Unauthorized),
		Details: map[string]any{
			"active_transport":             t.ActiveTransport,
			"usb_online":                   t.USBOnline,
			"wifi_online":                  t.WiFiOnline,
			"other_online":                 t.OtherOnline,
			"unauthorized":                 t.Unauthorized,
			"multi_transport_same_headset": t.MultiTransportSameHeadset,
			"selection":                    t.Selection,
		},
	}
}

func evalIdentity(s *Snapshot) HealthCheck {
	id := s.Identity
	if id.Error != "" {
		return HealthCheck{ID: "firmware", Title: "Firmware / Identity", Status: StatusWarn, Summary: "Could not read device properties: " + id.Error}
	}
	c := HealthCheck{
		ID:     "firmware",
		Title:  "Firmware / Identity",
		Status: StatusOK,
		Summary: fmt.Sprintf("%s %s (%s), PICO OS build %s, Android %s SDK %d, patch %s",
			id.Brand, id.Model, id.Product, id.BuildDisplayID, id.AndroidRelease, id.SDK, id.SecurityPatch),
		Details: map[string]any{
			"model": id.Model, "pico_product_name": id.PICOProductName,
			"build_display_id": id.BuildDisplayID, "android_release": id.AndroidRelease,
			"sdk": id.SDK, "security_patch": id.SecurityPatch, "abi": id.ABI,
		},
	}
	if id.Model != "" && id.Model != "B3110" {
		c.Status = StatusWarn
		c.Summary = fmt.Sprintf("Unexpected model %q (field baseline is B3110); %s", id.Model, c.Summary)
	}
	if id.Debuggable != nil && *id.Debuggable == 1 {
		c.Status = StatusWarn
		c.Remediation = "ro.debuggable=1 indicates a debug build; use the retail firmware for acceptance evidence."
	}
	if id.BootFlashLocked != nil && *id.BootFlashLocked == 0 {
		c.Status = StatusWarn
		c.Remediation = "Bootloader is unlocked (ro.boot.flash.locked=0); acceptance baselines should use the locked retail firmware."
	}
	return c
}

func evalBattery(s *Snapshot) HealthCheck {
	b := s.Battery
	if b == nil {
		return HealthCheck{ID: "battery", Title: "Battery", Status: StatusSkip, Summary: "dumpsys battery unavailable"}
	}
	c := HealthCheck{
		ID:     "battery",
		Title:  "Battery",
		Status: StatusOK,
		Summary: fmt.Sprintf("%d%%, %.1f C, status=%s, health=%s, power=%s",
			b.Level, b.TemperatureC, b.StatusLabel, b.HealthLabel, powerSource(b)),
		Details: map[string]any{
			"level": b.Level, "temperature_c": b.TemperatureC,
			"status": b.StatusLabel, "health": b.HealthLabel,
			"ac_powered": b.ACPowered, "usb_powered": b.USBPowered, "dock_powered": b.DockPowered,
		},
	}
	switch {
	case b.Level > 0 && b.Level < 15:
		c.Status = StatusCritical
		c.Remediation = "Charge the headset before the next device queue or recording session."
	case b.Level < 30:
		c.Status = StatusWarn
		c.Remediation = "Battery below 30%; connect USB-C or the dock."
	}
	switch {
	case b.TemperatureC >= 50:
		c.Status = StatusCritical
	case b.TemperatureC >= 45:
		if c.Status == StatusOK {
			c.Status = StatusWarn
		}
	}
	switch b.Health {
	case 4, 5:
		c.Status = StatusCritical
	case 3, 6, 7:
		if c.Status == StatusOK {
			c.Status = StatusWarn
		}
	}
	return c
}

func powerSource(b *BatteryInfo) string {
	switch {
	case b.DockPowered:
		return "dock"
	case b.ACPowered:
		return "ac"
	case b.USBPowered:
		return "usb"
	default:
		return "battery"
	}
}

func evalThermal(s *Snapshot) HealthCheck {
	t := s.Thermal
	if t == nil {
		return HealthCheck{ID: "thermal", Title: "Thermal", Status: StatusSkip, Summary: "dumpsys thermalservice unavailable"}
	}
	c := HealthCheck{
		ID:     "thermal",
		Title:  "Thermal",
		Status: StatusOK,
		Summary: fmt.Sprintf("Thermal status %s (%d); skin %.1f C, battery %.1f C, max CPU %.1f C, max GPU %.1f C",
			t.StatusLabel, t.Status, t.SkinC, t.BatteryC, t.MaxCPUC, t.MaxGPUC),
		Details: map[string]any{
			"status": t.Status, "status_label": t.StatusLabel,
			"skin_c": t.SkinC, "battery_c": t.BatteryC,
			"max_cpu_c": t.MaxCPUC, "max_gpu_c": t.MaxGPUC,
		},
	}
	switch {
	case t.Status >= 3:
		c.Status = StatusCritical
		c.Remediation = "SoC thermal throttling is severe; pause workloads and let the headset cool."
	case t.Status >= 1:
		c.Status = StatusWarn
	}
	switch {
	case t.SkinC >= 47:
		c.Status = StatusCritical
	case t.SkinC >= 43 && c.Status == StatusOK:
		c.Status = StatusWarn
	}
	return c
}

func evalStorage(s *Snapshot) HealthCheck {
	st := s.Storage
	if st == nil {
		return HealthCheck{ID: "storage", Title: "Storage", Status: StatusSkip, Summary: "dumpsys diskstats unavailable"}
	}
	c := HealthCheck{
		ID:      "storage",
		Title:   "Storage",
		Status:  StatusOK,
		Summary: fmt.Sprintf("Data partition %.1f%% free (%s of %s)", st.DataFreePercent, formatKB(st.DataFreeKB), formatKB(st.DataTotalKB)),
		Details: map[string]any{
			"data_free_kb": st.DataFreeKB, "data_total_kb": st.DataTotalKB,
			"data_free_percent": st.DataFreePercent, "app_size_bytes": st.AppSizeBytes,
		},
	}
	switch {
	case st.DataFreePercent < 10:
		c.Status = StatusCritical
		c.Remediation = "Data partition nearly full; remove old QA APKs/media before sideloading."
	case st.DataFreePercent < 20:
		c.Status = StatusWarn
	}
	return c
}

func evalWiFi(s *Snapshot) HealthCheck {
	ws := s.WiFi
	if ws == nil {
		return HealthCheck{ID: "wifi", Title: "Wi-Fi / MLO", Status: StatusSkip, Summary: "Wi-Fi status unavailable"}
	}
	c := HealthCheck{
		ID:      "wifi",
		Title:   "Wi-Fi / MLO",
		Status:  StatusOK,
		Summary: wifiSummary(ws),
		Details: map[string]any{
			"connected": ws.Connected, "band": ws.Band, "frequency_mhz": ws.FrequencyMHz,
			"link_speed_mbps": ws.LinkSpeedMbps, "rssi_dbm": ws.RSSI,
			"mlo_links": len(ws.AffiliatedMLOLinks),
		},
	}
	if !ws.Connected || ws.IPv4 == "" {
		c.Status = StatusWarn
		c.Remediation = "Headset wlan0 has no IPv4; connect Wi-Fi for untethered ADB/streaming."
		return c
	}
	if ws.Band == "2.4GHz" {
		c.Status = StatusWarn
		c.Remediation = "Headset is on 2.4 GHz; use a dedicated 5/6 GHz SSID for 4K FLV and multi-screen streaming."
	}
	if ws.RSSI != 0 && ws.RSSI <= -75 && c.Status == StatusOK {
		c.Status = StatusWarn
		c.Remediation = fmt.Sprintf("Weak Wi-Fi RSSI (%d dBm); move closer to the AP or use 5/6 GHz.", ws.RSSI)
	}
	return c
}

func wifiSummary(ws *adb.WiFiStatus) string {
	if len(ws.AffiliatedMLOLinks) > 0 {
		active := 0
		maxTx := 0
		for _, l := range ws.AffiliatedMLOLinks {
			if l.State == "ACTIVE" {
				active++
				if l.TxPHYMbps != nil && *l.TxPHYMbps > maxTx {
					maxTx = *l.TxPHYMbps
				}
			}
		}
		return fmt.Sprintf("Wi-Fi %s MLO: %d active link(s), max TX PHY %d Mbps, RSSI %d dBm",
			ws.Band, active, maxTx, ws.RSSI)
	}
	return fmt.Sprintf("Wi-Fi %s %d MHz, link %d Mbps, RSSI %d dBm", ws.Band, ws.FrequencyMHz, ws.LinkSpeedMbps, ws.RSSI)
}

func evalPackages(s *Snapshot) HealthCheck {
	p := s.Packages
	if p.Error != "" && len(p.Watched) == 0 {
		return HealthCheck{ID: "packages", Title: "Watched Packages", Status: StatusWarn, Summary: "Package baseline collection failed: " + p.Error}
	}
	c := HealthCheck{
		ID:     "packages",
		Title:  "Watched Packages",
		Status: StatusOK,
		Summary: fmt.Sprintf("%d/%d watched packages with versions; %d third-party packages installed",
			len(p.Watched), len(p.Watch), p.ThirdPartyCount),
		Details: map[string]any{
			"watched_installed": len(p.Watched), "watched_total": len(p.Watch),
			"missing": p.Missing, "third_party_count": p.ThirdPartyCount,
		},
	}
	if len(p.Missing) == len(p.Watch) && len(p.Watch) > 0 {
		c.Status = StatusWarn
		c.Summary = "None of the watched packages are installed on this device"
	}
	return c
}

func evalANR(s *Snapshot) HealthCheck {
	a := s.ANR
	if a.Error != "" && len(a.Events) == 0 && len(a.TraceFiles) == 0 {
		return HealthCheck{ID: "anr", Title: "ANR Evidence", Status: StatusWarn, Summary: "ANR evidence collection failed: " + a.Error}
	}
	if len(a.RecentWatched) > 0 {
		parts := make([]string, 0, 3)
		for i, ev := range a.RecentWatched {
			if i >= 3 {
				break
			}
			when := "unknown time"
			if ev.Timestamp != nil {
				when = ev.Timestamp.Format("01-02 15:04")
			}
			parts = append(parts, fmt.Sprintf("%s@%s", ev.Package, when))
		}
		return HealthCheck{
			ID:          "anr",
			Title:       "ANR Evidence",
			Status:      StatusCritical,
			Summary:     fmt.Sprintf("%d recent ANR event(s) in watched packages within %dh: %s", len(a.RecentWatched), a.WindowHours, strings.Join(parts, ", ")),
			Remediation: "Inspect /data/anr traces and `dumpsys activity exit-info`; fix or quarantine the crashing package before queue acceptance.",
			Details:     map[string]any{"recent_watched": a.RecentWatched, "trace_files": len(a.TraceFiles), "events": len(a.Events)},
		}
	}
	if len(a.Events) > 0 || len(a.TraceFiles) > 0 {
		return HealthCheck{
			ID:     "anr",
			Title:  "ANR Evidence",
			Status: StatusWarn,
			Summary: fmt.Sprintf("%d ANR trace file(s) and %d parsed event(s) outside the %dh watched window or in other packages",
				len(a.TraceFiles), len(a.Events), a.WindowHours),
			Details: map[string]any{"trace_files": len(a.TraceFiles), "events": len(a.Events)},
		}
	}
	return HealthCheck{ID: "anr", Title: "ANR Evidence", Status: StatusOK, Summary: "No ANR trace files or ANR exit records found"}
}

func evalHost(s *Snapshot) HealthCheck {
	h := s.HostHealth
	if !h.Checked {
		return HealthCheck{ID: "host_bridge", Title: "Mac Bridge / LaunchAgent", Status: StatusSkip, Summary: "Host bridge checks skipped: " + h.SkippedReason}
	}
	coreOpen, companionOpen := 0, 0
	for _, p := range h.Ports {
		if !p.Open {
			continue
		}
		if strings.HasPrefix(p.Role, "bridge-") {
			coreOpen++
		} else {
			companionOpen++
		}
	}
	coreTotal := len(coreBridgePorts)
	c := HealthCheck{
		ID:     "host_bridge",
		Title:  "Mac Bridge / LaunchAgent",
		Status: StatusOK,
		Summary: fmt.Sprintf("LaunchAgent %s %s; core bridge ports %d/%d open; companion ports %d/%d open",
			h.LaunchAgentLabel, h.LaunchAgentState, coreOpen, coreTotal, companionOpen, len(companionPorts)),
		Details: map[string]any{
			"launch_agent_loaded": h.LaunchAgentLoaded,
			"launch_agent_state":  h.LaunchAgentState,
			"ports":               h.Ports,
		},
	}
	if !h.LaunchAgentLoaded || h.LaunchAgentState != "running" || coreOpen < coreTotal {
		c.Status = StatusWarn
		c.Remediation = "Run `spacepro wireless bridge-install` and `spacepro wireless up`, then check ~/Library/Logs/spacepro-wireless.log."
	}
	return c
}

// formatKB renders Android kilobyte counts as a human GiB/MiB string.
func formatKB(kb int64) string {
	const (
		mib = 1024
		gib = 1024 * 1024
	)
	switch {
	case kb >= gib:
		return fmt.Sprintf("%.1f GiB", float64(kb)/gib)
	case kb >= mib:
		return fmt.Sprintf("%.0f MiB", float64(kb)/mib)
	default:
		return fmt.Sprintf("%d KiB", kb)
	}
}

// BuildPlan returns the deterministic read-only collection recipe for
// `device snapshot --dry-run` without executing any probe.
func BuildPlan(explicitSerial string) *SnapshotPlan {
	plan := &SnapshotPlan{
		DryRun:       true,
		ReadOnly:     true,
		DeviceSerial: strings.TrimSpace(explicitSerial),
		Commands:     []PlannedCommand{},
		Notes: []string{
			"All device probes are read-only: getprop, pm list packages, dumpsys, and ls.",
			"No install/uninstall/am start/force-stop/input/reboot/settings put is ever issued by this command.",
			"The collector resolves the active device with the same deterministic USB-preferred logic as every other spacepro command.",
			"`--out` and `--markdown-out` only write local report files on the Mac; `device diff` only reads local snapshot files.",
		},
	}
	serialToken := "<resolved-serial>"
	if plan.DeviceSerial != "" {
		serialToken = plan.DeviceSerial
	}
	steps := []PlannedCommand{
		{Target: "adb", Kind: "devices", ReadOnly: true, Command: "adb devices -l  # enumerate all transports"},
		{Target: "adb", Kind: "shell", ReadOnly: true, Command: fmt.Sprintf("adb -s %s shell getprop <identity props>  # model/build/SDK/serial/lock", serialToken)},
		{Target: "adb", Kind: "shell", ReadOnly: true, Command: fmt.Sprintf("adb -s %s shell pm list packages -3  # third-party package count/names", serialToken)},
		{Target: "adb", Kind: "shell", ReadOnly: true, Command: fmt.Sprintf("adb -s %s shell dumpsys package  # watched package versions/times", serialToken)},
		{Target: "adb", Kind: "shell", ReadOnly: true, Command: fmt.Sprintf("adb -s %s shell dumpsys activity activities  # resumed/focused component", serialToken)},
		{Target: "adb", Kind: "shell", ReadOnly: true, Command: fmt.Sprintf("adb -s %s shell dumpsys battery  # level/temperature/health", serialToken)},
		{Target: "adb", Kind: "shell", ReadOnly: true, Command: fmt.Sprintf("adb -s %s shell dumpsys thermalservice  # thermal status + hotspots", serialToken)},
		{Target: "adb", Kind: "shell", ReadOnly: true, Command: fmt.Sprintf("adb -s %s shell dumpsys diskstats  # data partition free", serialToken)},
		{Target: "adb", Kind: "shell", ReadOnly: true, Command: fmt.Sprintf("adb -s %s shell `ip -4 addr show wlan0` + `cmd wifi status` (+dumpsys wifi fallback)  # MLO rates", serialToken)},
		{Target: "adb", Kind: "shell", ReadOnly: true, Command: fmt.Sprintf("adb -s %s shell ls -lt /data/anr  # ANR trace files", serialToken)},
		{Target: "adb", Kind: "shell", ReadOnly: true, Command: fmt.Sprintf("adb -s %s shell grep -H '^Subject:' /data/anr/anr_*  # ANR subjects", serialToken)},
		{Target: "adb", Kind: "shell", ReadOnly: true, Command: fmt.Sprintf("adb -s %s shell dumpsys activity exit-info  # reason=6 ANR records", serialToken)},
		{Target: "host", Kind: "launchctl", ReadOnly: true, Command: "launchctl print gui/<uid>/com.boulea7.spacepro-wireless  # bridge LaunchAgent state (macOS)"},
		{Target: "host", Kind: "tcp-dial", ReadOnly: true, Command: "TCP dial 127.0.0.1:{15555,12222,13342,3333,8081,18660,18662,19514,9477,9488,9499}  # loopback port health"},
	}
	for i := range steps {
		steps[i].Step = i + 1
		plan.Commands = append(plan.Commands, steps[i])
	}
	return plan
}
