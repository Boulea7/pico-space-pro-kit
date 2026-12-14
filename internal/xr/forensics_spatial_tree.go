package xr

import (
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

var otaForensicsProps = []string{
	"ro.pui.build.version",
	"ro.pvr.internal.version",
	"ro.boot.slot_suffix",
	"ro.boot.bootreason",
	"persist.sys.boot.reason.history",
	"ro.product.model",
	"ro.build.version.release",
	"ro.build.version.security_patch",
	"ro.product.cpu.abilist32",
	"ro.product.cpu.pagesize.max",
}

// BootReasonEvent is one entry parsed from `persist.sys.boot.reason.history`.
type BootReasonEvent struct {
	Reason    string `json:"reason"`
	Timestamp int64  `json:"timestamp,omitempty"`
	Raw       string `json:"raw"`
}

// ForensicsFinding is one structured alert or advisory emitted by `xr ota-forensics`.
type ForensicsFinding struct {
	ID          string `json:"id"`
	Severity    string `json:"severity"` // ok | info | warn | critical
	Summary     string `json:"summary"`
	Remediation string `json:"remediation,omitempty"`
}

// BatteryForensics holds parsed `dumpsys battery` telemetry and Swan throttling classification.
type BatteryForensics struct {
	LevelPercent     *int     `json:"level_percent,omitempty"`
	Status           string   `json:"status,omitempty"`
	ACPowered        *bool    `json:"ac_powered,omitempty"`
	USBPowered       *bool    `json:"usb_powered,omitempty"`
	TemperatureC     *float64 `json:"temperature_c,omitempty"`
	VoltageMV        *int     `json:"voltage_mv,omitempty"`
	ThrottleTier     string   `json:"throttle_tier"` // none | L1 | L2 | L3 | unknown
	ThrottleDetail   string   `json:"throttle_detail"`
	ChargingCapNote  string   `json:"charging_cap_note"`
}

// PowerForensics holds parsed `dumpsys power` wakefulness and proximity state.
type PowerForensics struct {
	Wakefulness       string `json:"wakefulness,omitempty"`
	ProximityPositive *bool  `json:"proximity_positive,omitempty"`
	HMDWakeLockActive bool   `json:"hmd_wakelock_active,omitempty"`
}

// OTAForensicsReport is the structured JSON payload of `spacepro xr ota-forensics`.
type OTAForensicsReport struct {
	DryRun               bool               `json:"dry_run,omitempty"`
	Status               string             `json:"status"` // ok | warn | critical | dry_run
	Model                string             `json:"model,omitempty"`
	AndroidRelease       string             `json:"android_release,omitempty"`
	SecurityPatch        string             `json:"security_patch,omitempty"`
	PUIBuildVersion      string             `json:"pui_build_version,omitempty"`
	PVRInternalVersion   string             `json:"pvr_internal_version,omitempty"`
	SlotSuffix           string             `json:"slot_suffix,omitempty"`
	BootReason           string             `json:"boot_reason,omitempty"`
	BootReasonHistory    []BootReasonEvent  `json:"boot_reason_history,omitempty"`
	ABIList32            string             `json:"abilist32"`
	Pure64Bit            bool               `json:"pure_64bit"`
	PageSizeMax          string             `json:"pagesize_max,omitempty"`
	SilentOTAFlipSuspect bool               `json:"silent_ota_flip_suspect"`
	ShellRebootDetected  bool               `json:"shell_reboot_detected"`
	ShipModeDetected     bool               `json:"ship_mode_detected"`
	Battery              BatteryForensics   `json:"battery"`
	Power                PowerForensics     `json:"power"`
	ChargingNotes        []string           `json:"charging_notes"`
	Findings             []ForensicsFinding `json:"findings"`
}

func newOTAForensicsCmd(app *cli.App) *cobra.Command {
	var (
		expectedSlot  string
		expectedBuild string
	)

	cmd := &cobra.Command{
		Use:   "ota-forensics",
		Short: "Read-only A/B slot, silent OTA, Ship Mode/shell reboot, battery throttle tier (L1/L2/L3), and power forensics",
		Long: "Reads read-only PICO Space Pro system properties, `dumpsys battery`, and `dumpsys power` to detect:\n" +
			"  - Silent A/B OTA slot flips (which reset wireless ADB :5555 and wipe /data/local/tmp daemons)\n" +
			"  - Unexpected `reboot,shell` or `shutdown,shell` (Qualcomm Ship Mode) events\n" +
			"  - Swan low-battery throttling tiers (L1 <=20%, L2 <=10% disabling 2D supersampling, L3 <=5%)\n" +
			"  - Screen-ON 36W vs Screen-OFF 100W USB-PD charging behavior and wear/wakefulness state.",
		Example: "  spacepro xr ota-forensics --json\n" +
			"  spacepro xr ota-forensics --expected-slot _b --json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if app.Options.DryRun {
				plan := OTAForensicsReport{
					DryRun: true,
					Status: "dry_run",
					ChargingNotes: []string{
						"Would read read-only props (" + strings.Join(otaForensicsProps, ", ") + "), dumpsys battery, and dumpsys power.",
					},
				}
				return app.WriteResult(cmd, nil, plan, renderOTAForensicsHuman(app, plan))
			}

			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			props, err := client.GetProps(ctx, otaForensicsProps...)
			if err != nil {
				return err
			}
			batteryOut, _ := client.Shell(ctx, "dumpsys battery 2>/dev/null || true")
			powerOut, _ := client.Shell(ctx, "dumpsys power 2>/dev/null | grep -Ei 'mWakefulness=|mProximityPositive=|hmd_power_manager|Wake Locks:|PARTIAL_WAKE_LOCK' | head -n 40 || true")

			report := AnalyzeOTAForensics(props, batteryOut, powerOut, strings.TrimSpace(expectedSlot), strings.TrimSpace(expectedBuild))
			return app.WriteResult(cmd, devInfo, report, renderOTAForensicsHuman(app, report))
		},
	}

	cmd.Flags().StringVar(&expectedSlot, "expected-slot", "", "Expected A/B slot suffix (_a or _b) to flag silent OTA slot flips")
	cmd.Flags().StringVar(&expectedBuild, "expected-build", "", "Expected ro.pui.build.version or ro.pvr.internal.version baseline")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// AnalyzeOTAForensics evaluates read-only props, battery dump, and power dump into a structured report.
func AnalyzeOTAForensics(props map[string]string, batteryOut, powerOut, expectedSlot, expectedBuild string) OTAForensicsReport {
	r := OTAForensicsReport{
		Status:             "ok",
		Model:              strings.TrimSpace(props["ro.product.model"]),
		AndroidRelease:     strings.TrimSpace(props["ro.build.version.release"]),
		SecurityPatch:      strings.TrimSpace(props["ro.build.version.security_patch"]),
		PUIBuildVersion:    strings.TrimSpace(props["ro.pui.build.version"]),
		PVRInternalVersion: strings.TrimSpace(props["ro.pvr.internal.version"]),
		SlotSuffix:         strings.TrimSpace(props["ro.boot.slot_suffix"]),
		BootReason:         strings.TrimSpace(props["ro.boot.bootreason"]),
		ABIList32:          strings.TrimSpace(props["ro.product.cpu.abilist32"]),
		PageSizeMax:        strings.TrimSpace(props["ro.product.cpu.pagesize.max"]),
	}
	r.Pure64Bit = r.ABIList32 == ""
	r.BootReasonHistory = parseBootReasonHistory(props["persist.sys.boot.reason.history"])
	r.Battery = parseBatteryForensics(batteryOut)
	r.Power = parsePowerForensics(powerOut)

	// 1. Silent A/B slot / OTA flip detection.
	var otaReasons []string
	if expectedSlot != "" && r.SlotSuffix != "" && r.SlotSuffix != expectedSlot {
		otaReasons = append(otaReasons, fmt.Sprintf("slot_suffix changed from %s to %s", expectedSlot, r.SlotSuffix))
	}
	if expectedBuild != "" && expectedBuild != r.PUIBuildVersion && expectedBuild != r.PVRInternalVersion {
		otaReasons = append(otaReasons, fmt.Sprintf("build drifted from %s (pui=%q, pvr=%q)", expectedBuild, r.PUIBuildVersion, r.PVRInternalVersion))
	}
	if isOTAReason(r.BootReason) {
		otaReasons = append(otaReasons, fmt.Sprintf("ro.boot.bootreason=%q indicates OTA/recovery boot", r.BootReason))
	}
	for _, ev := range r.BootReasonHistory {
		if isOTAReason(ev.Reason) {
			otaReasons = append(otaReasons, fmt.Sprintf("boot history contains OTA marker %q", ev.Raw))
			break
		}
	}
	if len(otaReasons) > 0 {
		r.SilentOTAFlipSuspect = true
		r.Findings = append(r.Findings, ForensicsFinding{
			ID:       "silent_ab_ota_flip",
			Severity: "warn",
			Summary:  "A/B OTA slot flip or update boot detected: " + strings.Join(otaReasons, "; "),
			Remediation: "A/B OTA resets adbd to USB-only (:5555 closed) and clears /data/local/tmp daemons (tailcat/spacepro-sshd). " +
				"Re-bootstrap over USB (`spacepro wireless bootstrap`) and re-verify SDK/runtime baseline.",
		})
	} else {
		r.Findings = append(r.Findings, ForensicsFinding{
			ID:       "ab_slot_state",
			Severity: "ok",
			Summary:  fmt.Sprintf("Active slot %q (pui=%q, pvr=%q) with no silent OTA flip detected.", fallbackStr(r.SlotSuffix, "unknown"), fallbackStr(r.PUIBuildVersion, "unknown"), fallbackStr(r.PVRInternalVersion, "unknown")),
		})
	}

	// 2. Unexpected reboot,shell / shutdown,shell (Ship Mode!) detection.
	var shellEvents []string
	checkShellReason := func(src, reason string) {
		lower := strings.ToLower(strings.TrimSpace(reason))
		if strings.Contains(lower, "shutdown,shell") {
			r.ShipModeDetected = true
			shellEvents = append(shellEvents, fmt.Sprintf("%s=%q (Ship Mode / forced shell power-off)", src, reason))
		} else if strings.Contains(lower, "reboot,shell") {
			r.ShellRebootDetected = true
			shellEvents = append(shellEvents, fmt.Sprintf("%s=%q (unexpected shell reboot)", src, reason))
		}
	}
	checkShellReason("ro.boot.bootreason", r.BootReason)
	for _, ev := range r.BootReasonHistory {
		checkShellReason("boot.reason.history", ev.Reason)
	}
	if r.ShipModeDetected {
		r.Findings = append(r.Findings, ForensicsFinding{
			ID:       "ship_mode_shutdown_shell",
			Severity: "critical",
			Summary:  "Detected `shutdown,shell` (Qualcomm Ship Mode / forced shell shutdown): " + strings.Join(shellEvents, "; "),
			Remediation: "Check whether an unguarded agent/script executed `cmd cit device enter-ship-mode` or `reboot -p`. " +
				"Recover Ship Mode by plugging USB-C power and holding the power button 10-20s (no user data is wiped), and coordinate sessions with `spacepro device lock acquire`.",
		})
	} else if r.ShellRebootDetected {
		r.Findings = append(r.Findings, ForensicsFinding{
			ID:       "unexpected_reboot_shell",
			Severity: "warn",
			Summary:  "Detected `reboot,shell` in boot reason history: " + strings.Join(shellEvents, "; "),
			Remediation: "Shell-initiated reboots clear wireless ADB (`adb tcpip 5555`) and `/data/local/tmp` daemons. " +
				"Acquire an advisory lease (`spacepro device lock acquire`) before running multi-session diagnostics.",
		})
	}

	// 3. Low-battery throttling tier findings.
	switch r.Battery.ThrottleTier {
	case "L3":
		r.Findings = append(r.Findings, ForensicsFinding{
			ID:          "low_battery_throttle_l3",
			Severity:    "critical",
			Summary:     fmt.Sprintf("Battery %d%% -> Swan Low-Battery Tier L3 (<=5%%): %s", *r.Battery.LevelPercent, r.Battery.ThrottleDetail),
			Remediation: "Plug in a >=65W USB-PD charger immediately; benchmarks, 90Hz playback, and 2D clarity are severely throttled at L3.",
		})
	case "L2":
		r.Findings = append(r.Findings, ForensicsFinding{
			ID:          "low_battery_throttle_l2",
			Severity:    "warn",
			Summary:     fmt.Sprintf("Battery %d%% -> Swan Low-Battery Tier L2 (<=10%%): %s", *r.Battery.LevelPercent, r.Battery.ThrottleDetail),
			Remediation: "Plug in a charger above 20% before judging visual quality; L2 disables 2D window supersampling and causes sudden shimmer/flicker.",
		})
	case "L1":
		r.Findings = append(r.Findings, ForensicsFinding{
			ID:          "low_battery_throttle_l1",
			Severity:    "warn",
			Summary:     fmt.Sprintf("Battery %d%% -> Swan Low-Battery Tier L1 (<=20%%): %s", *r.Battery.LevelPercent, r.Battery.ThrottleDetail),
			Remediation: "Charge above 20% to restore full brightness (1.0x), 90Hz cinema mode, and uncapped CPU boost.",
		})
	case "none":
		r.Findings = append(r.Findings, ForensicsFinding{
			ID:      "battery_throttle_none",
			Severity: "ok",
			Summary: fmt.Sprintf("Battery %d%% -> normal performance tier (no Swan low-battery throttling).", *r.Battery.LevelPercent),
		})
	}

	// 4. Backpack / unworn wakelock check.
	if r.Power.HMDWakeLockActive && r.Power.ProximityPositive != nil && !*r.Power.ProximityPositive {
		r.Findings = append(r.Findings, ForensicsFinding{
			ID:          "unworn_hmd_wakelock",
			Severity:    "warn",
			Summary:     "Unworn headset (`mProximityPositive=false`) still holds `soc:hmd_power_manager` wakelock (~2.6W draw risk in enclosed bag).",
			Remediation: "Power off completely before packing the headset in a backpack or closed case.",
		})
	}

	// 5. Screen-ON 36W vs Screen-OFF 100W charging notes.
	r.ChargingNotes = append(r.ChargingNotes,
		"Screen-ON charging caps at USB-PD 12V/3A (~36W) for thermal headroom; Screen-OFF / powered-OFF accepts 90-100W with a PD 3.1 charger.",
	)
	if strings.EqualFold(r.Power.Wakefulness, "Awake") {
		r.Battery.ChargingCapNote = "Screen is Awake: active USB-PD charging cap is ~36W (12V/3A); turn screen off or power off for 90-100W fast charging."
		r.ChargingNotes = append(r.ChargingNotes, r.Battery.ChargingCapNote)
	} else if r.Power.Wakefulness != "" {
		r.Battery.ChargingCapNote = fmt.Sprintf("Screen wakefulness is %s: headset can negotiate up to 90-100W with a compatible PD 3.1 charger.", r.Power.Wakefulness)
		r.ChargingNotes = append(r.ChargingNotes, r.Battery.ChargingCapNote)
	} else {
		r.Battery.ChargingCapNote = r.ChargingNotes[0]
	}
	if r.Battery.ACPowered != nil && *r.Battery.ACPowered && r.Battery.USBPowered != nil && !*r.Battery.USBPowered {
		r.ChargingNotes = append(r.ChargingNotes,
			"AC powered=true with USB powered=false reflects USB-PD charger classification, NOT USB data link absence; verify USB data via ioreg/adb.",
		)
	}

	// Compute overall verdict.
	for _, f := range r.Findings {
		if f.Severity == "critical" {
			r.Status = "critical"
			break
		}
		if f.Severity == "warn" && r.Status == "ok" {
			r.Status = "warn"
		}
	}

	return r
}

func parseBootReasonHistory(raw string) []BootReasonEvent {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	// History lines can be newline- or whitespace-separated entries like `reboot,shell,1764885956`.
	var events []BootReasonEvent
	for _, line := range strings.FieldsFunc(raw, func(r rune) bool { return r == '\n' || r == '\r' || r == ';' }) {
		entry := strings.TrimSpace(line)
		if entry == "" {
			continue
		}
		ev := BootReasonEvent{Reason: entry, Raw: entry}
		if lastComma := strings.LastIndex(entry, ","); lastComma > 0 {
			if ts, err := strconv.ParseInt(strings.TrimSpace(entry[lastComma+1:]), 10, 64); err == nil && ts > 1_000_000_000 {
				ev.Timestamp = ts
				ev.Reason = strings.TrimSpace(entry[:lastComma])
			}
		}
		events = append(events, ev)
	}
	return events
}

func isOTAReason(reason string) bool {
	lower := strings.ToLower(strings.TrimSpace(reason))
	return strings.Contains(lower, ",ota") ||
		strings.Contains(lower, "update_engine") ||
		strings.Contains(lower, "reboot,recovery") ||
		strings.Contains(lower, "slot_flip")
}

func parseBatteryForensics(out string) BatteryForensics {
	bf := BatteryForensics{
		ThrottleTier:   "unknown",
		ThrottleDetail: "battery telemetry unavailable",
	}
	fields := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		line = strings.TrimSpace(line)
		if k, v, ok := strings.Cut(line, ":"); ok {
			fields[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
		}
	}

	statuses := [...]string{"", "unknown", "charging", "discharging", "not_charging", "full"}
	if code, err := strconv.Atoi(fields["status"]); err == nil && code > 0 && code < len(statuses) {
		bf.Status = statuses[code]
	}
	if v, ok := fields["ac powered"]; ok && (v == "true" || v == "false") {
		b := v == "true"
		bf.ACPowered = &b
	}
	if v, ok := fields["usb powered"]; ok && (v == "true" || v == "false") {
		b := v == "true"
		bf.USBPowered = &b
	}
	if tenths, err := strconv.Atoi(fields["temperature"]); err == nil {
		temp := float64(tenths) / 10.0
		bf.TemperatureC = &temp
	}
	if mv, err := strconv.Atoi(fields["voltage"]); err == nil && mv > 0 {
		bf.VoltageMV = &mv
	}

	level, lerr := strconv.Atoi(fields["level"])
	scale, serr := strconv.Atoi(fields["scale"])
	if lerr == nil && serr == nil && scale > 0 && level >= 0 && level <= scale {
		pct := (level * 100) / scale
		bf.LevelPercent = &pct
		switch {
		case pct <= 5:
			bf.ThrottleTier = "L3"
			bf.ThrottleDetail = "brightness x0.73, global 72Hz if >28W load, CPU Big 1.9G / Prime 1.4G, GPU boost capped 826M"
		case pct <= 10:
			bf.ThrottleTier = "L2"
			bf.ThrottleDetail = "brightness x0.81, FullSpace 72Hz, CPU Big 2.4G / Prime 1.4G, 2D windows drop FPS/res & disable supersampling"
		case pct <= 20:
			bf.ThrottleTier = "L1"
			bf.ThrottleDetail = "brightness x0.90, single-window cinema 72Hz, CPU Big 2.7G / Prime 1.4G, WorldSpace particles reduced"
		default:
			bf.ThrottleTier = "none"
			bf.ThrottleDetail = "normal power envelope (>20% battery)"
		}
	}
	return bf
}

var (
	wakefulnessRe = regexp.MustCompile(`(?i)\bmWakefulness\s*=\s*([A-Za-z]+)`)
	proximityRe   = regexp.MustCompile(`(?i)\bmProximityPositive\s*=\s*(true|false)`)
)

func parsePowerForensics(out string) PowerForensics {
	pf := PowerForensics{}
	if m := wakefulnessRe.FindStringSubmatch(out); m != nil {
		pf.Wakefulness = m[1]
	}
	if m := proximityRe.FindStringSubmatch(out); m != nil {
		b := strings.EqualFold(m[1], "true")
		pf.ProximityPositive = &b
	}
	if strings.Contains(out, "soc:hmd_power_manager") {
		pf.HMDWakeLockActive = true
	}
	return pf
}

func renderOTAForensicsHuman(app *cli.App, r OTAForensicsReport) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "PICO Space Pro OTA & Power Forensics", color)
		cli.PrintKV(w, "Status", cli.Badge(r.Status, color))
		if r.DryRun {
			for _, n := range r.ChargingNotes {
				cli.PrintHint(w, n, color)
			}
			return
		}
		cli.PrintKV(w, "Model / Android", fmt.Sprintf("%s · Android %s (SPL %s)", fallbackStr(r.Model, "unknown"), fallbackStr(r.AndroidRelease, "?"), fallbackStr(r.SecurityPatch, "?")))
		cli.PrintKV(w, "PUI / PVR Build", fmt.Sprintf("%s / %s", fallbackStr(r.PUIBuildVersion, "unknown"), fallbackStr(r.PVRInternalVersion, "unknown")))
		cli.PrintKV(w, "Slot / BootReason", fmt.Sprintf("slot=%s · bootreason=%s", fallbackStr(r.SlotSuffix, "unknown"), fallbackStr(r.BootReason, "unknown")))
		cli.PrintKV(w, "ABI / PageSize", fmt.Sprintf("pure64=%t (abilist32=%q) · pagesize.max=%s", r.Pure64Bit, r.ABIList32, fallbackStr(r.PageSizeMax, "unknown")))
		if r.Battery.LevelPercent != nil {
			cli.PrintKV(w, "Battery / Throttle", fmt.Sprintf("%d%% (%s) · tier=%s", *r.Battery.LevelPercent, fallbackStr(r.Battery.Status, "unknown"), r.Battery.ThrottleTier))
		}
		if r.Power.Wakefulness != "" {
			prox := "unknown"
			if r.Power.ProximityPositive != nil {
				prox = strconv.FormatBool(*r.Power.ProximityPositive)
			}
			cli.PrintKV(w, "Power / Wear", fmt.Sprintf("wakefulness=%s · proximity=%s", r.Power.Wakefulness, prox))
		}
		if len(r.Findings) > 0 {
			rows := make([][]string, 0, len(r.Findings))
			for _, f := range r.Findings {
				rows = append(rows, []string{cli.Badge(f.Severity, color), f.ID, f.Summary})
			}
			cli.PrintTable(w, []string{"SEVERITY", "FINDING", "SUMMARY"}, rows)
		}
		for _, n := range r.ChargingNotes {
			cli.PrintHint(w, n, color)
		}
	}
}

// --- `spacepro xr spatial-tree` ---

// SpatialBounds represents a parsed screen/container rectangle.
type SpatialBounds struct {
	Left   int    `json:"left"`
	Top    int    `json:"top"`
	Right  int    `json:"right"`
	Bottom int    `json:"bottom"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Raw    string `json:"raw,omitempty"`
}

// SpatialWindowNode is one parsed `SpaceAccessibilityWindowInfo` or enriched `dumpsys window` entry.
type SpatialWindowNode struct {
	ContainerID string         `json:"container_id,omitempty"`
	WindowID    string         `json:"window_id,omitempty"`
	PackageName string         `json:"package_name,omitempty"`
	Title       string         `json:"title,omitempty"`
	Type        string         `json:"type,omitempty"`
	LayerID     int            `json:"layer_id"`
	Freeform    bool           `json:"freeform"`
	CaptionBar  bool           `json:"caption_bar"`
	Bounds      *SpatialBounds `json:"bounds,omitempty"`
	DisplayID   int            `json:"display_id"`
	Focused     bool           `json:"focused"`
	Active      bool           `json:"active,omitempty"`
	Source      string         `json:"source"` // accessibility | window
}

// OcclusionFinding describes a detected passthrough or lower-layer panel occlusion.
type OcclusionFinding struct {
	DisplayID        int     `json:"display_id"`
	OccludingWindow  string  `json:"occluding_window"`
	OccludedTarget   string  `json:"occluded_target"`
	OverlapRatio     float64 `json:"overlap_ratio"`
	Summary          string  `json:"summary"`
	Remediation      string  `json:"remediation"`
}

// SpatialTreeReport is the structured payload of `spacepro xr spatial-tree`.
type SpatialTreeReport struct {
	DryRun            bool                `json:"dry_run,omitempty"`
	Status            string              `json:"status"` // ok | warn | dry_run
	PackageFilter     string              `json:"package_filter,omitempty"`
	WindowCount       int                 `json:"window_count"`
	DisplayIDs        []int               `json:"display_ids,omitempty"`
	FocusedPackage    string              `json:"focused_package,omitempty"`
	FocusedDisplayID  *int                `json:"focused_display_id,omitempty"`
	Windows           []SpatialWindowNode `json:"windows"`
	OccludedPanels    []OcclusionFinding  `json:"occluded_panels,omitempty"`
	DisplayMismatches []string            `json:"display_mismatches,omitempty"`
	Warnings          []string            `json:"warnings,omitempty"`
}

func newSpatialTreeCmd(app *cli.App) *cobra.Command {
	var pkgFilter string

	cmd := &cobra.Command{
		Use:   "spatial-tree",
		Short: "Zero-root parser of SpaceAccessibilityWindowInfo and dumpsys window to inspect spatial containers, occlusion, and virtual display IDs",
		Long: "Parses read-only `dumpsys accessibility` (SpaceAccessibilityWindowInfo) and `dumpsys window` without root access. " +
			"Extracts containerId, packageName, layerId, freeform, captionBar, bounds, displayId, and focused state, and automatically flags " +
			"occluded MR passthrough panels and mismatched virtual display IDs.",
		Example: "  spacepro xr spatial-tree --json\n" +
			"  spacepro xr spatial-tree --package dev.example.mrapp --json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if app.Options.DryRun {
				plan := SpatialTreeReport{
					DryRun:        true,
					Status:        "dry_run",
					PackageFilter: strings.TrimSpace(pkgFilter),
					Windows:       []SpatialWindowNode{},
					Warnings:      []string{"Would run read-only `dumpsys accessibility` and `dumpsys window windows` over ADB."},
				}
				return app.WriteResult(cmd, nil, plan, renderSpatialTreeHuman(app, plan))
			}

			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			a11yOut, _ := client.Shell(ctx, "dumpsys accessibility 2>/dev/null || true")
			winOut, _ := client.Shell(ctx, "dumpsys window windows 2>/dev/null || dumpsys window 2>/dev/null || true")

			report := ParseSpatialTree(a11yOut, winOut, strings.TrimSpace(pkgFilter))
			return app.WriteResult(cmd, devInfo, report, renderSpatialTreeHuman(app, report))
		},
	}

	cmd.Flags().StringVar(&pkgFilter, "package", "", "Filter spatial windows to a specific Android package name")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

var (
	spaceWinHeaderRe  = regexp.MustCompile(`(?:SpaceAccessibilityWindowInfo|AccessibilityWindowInfo)\s*[\[{]`)
	kvContainerIDRe   = regexp.MustCompile(`\bcontainerId\s*[:=]\s*([^\s,}\]]+)`)
	kvWindowIDRe      = regexp.MustCompile(`\b(?:windowId|id)\s*[:=]\s*([^\s,}\]]+)`)
	kvPackageNameRe   = regexp.MustCompile(`\b(?:packageName|pkg)\s*[:=]\s*([A-Za-z0-9_.$]+)`)
	kvTitleRe         = regexp.MustCompile(`\btitle\s*[:=]\s*(?:"([^"]*)"|([^,}\]]+))`)
	kvTypeRe          = regexp.MustCompile(`\btype\s*[:=]\s*([A-Za-z0-9_]+)`)
	kvLayerIDRe       = regexp.MustCompile(`\b(?:layerId|layer)\s*[:=]\s*(-?\d+)`)
	kvDisplayIDRe     = regexp.MustCompile(`\bdisplayId\s*[:=]\s*(-?\d+)`)
	kvFreeformRe      = regexp.MustCompile(`\b(?:isFreeform|freeform)\s*[:=]\s*(true|false)`)
	kvCaptionBarRe    = regexp.MustCompile(`\b(?:hasCaptionBar|captionBar)\s*[:=]\s*(true|false)`)
	kvFocusedRe       = regexp.MustCompile(`\b(?:focused|isFocused)\s*[:=]\s*(true|false)`)
	kvActiveRe        = regexp.MustCompile(`\b(?:active|isActive)\s*[:=]\s*(true|false)`)
	rectParenBoundsRe = regexp.MustCompile(`Rect\(\s*(-?\d+)\s*,\s*(-?\d+)\s*-\s*(-?\d+)\s*,\s*(-?\d+)\s*\)`)
	rectBrackBoundsRe = regexp.MustCompile(`\[\s*(-?\d+)\s*,\s*(-?\d+)\s*\]\s*\[\s*(-?\d+)\s*,\s*(-?\d+)\s*\]`)

	winBlockHeaderRe = regexp.MustCompile(`^\s*Window #\d+\s+Window\{[0-9a-fA-F]+\s+u\d+\s+([^}]+)\}:`)
	winCurrentFocRe  = regexp.MustCompile(`mCurrentFocus=Window\{[0-9a-fA-F]+\s+u\d+\s+([^}]+)\}`)
	winDisplayRe     = regexp.MustCompile(`\bmDisplayId\s*=\s*(\d+)|\bdisplayId\s*=\s*(\d+)`)
	winFrameRe       = regexp.MustCompile(`(?:mFrame|Frames:\s*containing)=\[\s*(-?\d+)\s*,\s*(-?\d+)\s*\]\s*\[\s*(-?\d+)\s*,\s*(-?\d+)\s*\]`)
	winLayerRe       = regexp.MustCompile(`\bmBaseLayer\s*=\s*(\d+)|\bLayer\s*=\s*(\d+)`)
)

// ParseSpatialTree parses `dumpsys accessibility` and `dumpsys window` outputs into structured
// spatial window nodes plus occlusion and virtual-display mismatch diagnostics.
func ParseSpatialTree(a11yOut, windowOut, pkgFilter string) SpatialTreeReport {
	report := SpatialTreeReport{
		Status:        "ok",
		PackageFilter: pkgFilter,
		Windows:       []SpatialWindowNode{},
	}

	// 1. Parse SpaceAccessibilityWindowInfo entries from dumpsys accessibility.
	a11yNodes := parseA11yWindows(a11yOut)

	// 2. Parse dumpsys window for focused window and fallback/enrichment.
	winNodes, focusedPkg, focusedDisplay := parseDumpsysWindows(windowOut)
	report.FocusedPackage = focusedPkg
	report.FocusedDisplayID = focusedDisplay

	// Merge: prefer SpaceAccessibilityWindowInfo nodes when available; enrich missing fields from window dump.
	nodes := a11yNodes
	if len(nodes) == 0 {
		nodes = winNodes
	} else if len(winNodes) > 0 {
		winByPkg := map[string]SpatialWindowNode{}
		for _, wn := range winNodes {
			if wn.PackageName != "" {
				if _, exists := winByPkg[wn.PackageName]; !exists || wn.Focused {
					winByPkg[wn.PackageName] = wn
				}
			}
		}
		for i := range nodes {
			if nodes[i].PackageName == "" && nodes[i].Title != "" {
				if pkg := extractPackageToken(nodes[i].Title); pkg != "" {
					nodes[i].PackageName = pkg
				}
			}
			if wn, ok := winByPkg[nodes[i].PackageName]; ok {
				if nodes[i].Bounds == nil && wn.Bounds != nil {
					nodes[i].Bounds = wn.Bounds
				}
				if !nodes[i].Focused && wn.Focused && nodes[i].DisplayID == wn.DisplayID {
					nodes[i].Focused = true
				}
			}
		}
	}

	// Apply optional --package filter.
	if pkgFilter != "" {
		filtered := make([]SpatialWindowNode, 0, len(nodes))
		for _, n := range nodes {
			if n.PackageName == pkgFilter || strings.Contains(n.Title, pkgFilter) {
				filtered = append(filtered, n)
			}
		}
		nodes = filtered
	}

	// Collect unique sorted display IDs and focused metadata.
	displaySet := map[int]bool{}
	for _, n := range nodes {
		displaySet[n.DisplayID] = true
		if n.Focused {
			if report.FocusedPackage == "" && n.PackageName != "" {
				report.FocusedPackage = n.PackageName
			}
			if report.FocusedDisplayID == nil {
				d := n.DisplayID
				report.FocusedDisplayID = &d
			}
		}
	}
	for d := range displaySet {
		report.DisplayIDs = append(report.DisplayIDs, d)
	}
	sort.Ints(report.DisplayIDs)

	report.Windows = nodes
	report.WindowCount = len(nodes)

	// 3. Detect occluded passthrough / lower-layer spatial panels.
	report.OccludedPanels = detectOccludedPanels(nodes)
	for _, occ := range report.OccludedPanels {
		report.Warnings = append(report.Warnings, occ.Summary)
	}

	// 4. Detect mismatched virtual display IDs.
	report.DisplayMismatches = detectVirtualDisplayMismatches(nodes, report.FocusedDisplayID)
	report.Warnings = append(report.Warnings, report.DisplayMismatches...)

	if len(report.Warnings) > 0 {
		report.Status = "warn"
	}
	return report
}

func parseA11yWindows(raw string) []SpatialWindowNode {
	var nodes []SpatialWindowNode
	lines := strings.Split(strings.ReplaceAll(raw, "\r", ""), "\n")

	var currentBlock strings.Builder
	inBlock := false
	flushBlock := func() {
		if !inBlock {
			return
		}
		text := currentBlock.String()
		currentBlock.Reset()
		inBlock = false
		if node, ok := parseSingleA11yBlock(text); ok {
			nodes = append(nodes, node)
		}
	}

	for _, line := range lines {
		if spaceWinHeaderRe.MatchString(line) {
			flushBlock()
			inBlock = true
			currentBlock.WriteString(line)
			currentBlock.WriteByte('\n')
			if strings.Contains(line, "}") || strings.Contains(line, "]") {
				// If the entire object closed on the same line, flush right away.
				if strings.Count(line, "{") <= strings.Count(line, "}") &&
					strings.Count(line, "[") <= strings.Count(line, "]") {
					flushBlock()
				}
			}
			continue
		}
		if inBlock {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				flushBlock()
				continue
			}
			currentBlock.WriteString(" ")
			currentBlock.WriteString(trimmed)
			if strings.HasSuffix(trimmed, "}") || strings.HasSuffix(trimmed, "]") {
				flushBlock()
			}
		}
	}
	flushBlock()
	return nodes
}

func parseSingleA11yBlock(text string) (SpatialWindowNode, bool) {
	node := SpatialWindowNode{Source: "accessibility"}
	matched := false

	if m := kvContainerIDRe.FindStringSubmatch(text); m != nil {
		node.ContainerID = strings.Trim(m[1], `"'`)
		matched = true
	}
	if m := kvWindowIDRe.FindStringSubmatch(text); m != nil {
		node.WindowID = strings.Trim(m[1], `"'`)
		matched = true
	}
	if m := kvPackageNameRe.FindStringSubmatch(text); m != nil {
		node.PackageName = m[1]
		matched = true
	}
	if m := kvTitleRe.FindStringSubmatch(text); m != nil {
		title := m[1]
		if title == "" {
			title = m[2]
		}
		node.Title = strings.TrimSpace(title)
		matched = true
	}
	if m := kvTypeRe.FindStringSubmatch(text); m != nil {
		node.Type = m[1]
	}
	if m := kvLayerIDRe.FindStringSubmatch(text); m != nil {
		node.LayerID, _ = strconv.Atoi(m[1])
		matched = true
	}
	if m := kvDisplayIDRe.FindStringSubmatch(text); m != nil {
		node.DisplayID, _ = strconv.Atoi(m[1])
		matched = true
	}
	if m := kvFreeformRe.FindStringSubmatch(text); m != nil {
		node.Freeform = strings.EqualFold(m[1], "true")
		matched = true
	}
	if m := kvCaptionBarRe.FindStringSubmatch(text); m != nil {
		node.CaptionBar = strings.EqualFold(m[1], "true")
		matched = true
	}
	if m := kvFocusedRe.FindStringSubmatch(text); m != nil {
		node.Focused = strings.EqualFold(m[1], "true")
		matched = true
	}
	if m := kvActiveRe.FindStringSubmatch(text); m != nil {
		node.Active = strings.EqualFold(m[1], "true")
	}
	if b := parseBounds(text); b != nil {
		node.Bounds = b
		matched = true
	}

	return node, matched
}

func parseDumpsysWindows(raw string) ([]SpatialWindowNode, string, *int) {
	var nodes []SpatialWindowNode
	var focusedTitle, focusedPkg string
	var focusedDisplay *int

	if m := winCurrentFocRe.FindStringSubmatch(raw); m != nil {
		focusedTitle = strings.TrimSpace(m[1])
		focusedPkg = extractPackageToken(focusedTitle)
	}

	var cur *SpatialWindowNode
	flush := func() {
		if cur != nil {
			nodes = append(nodes, *cur)
			cur = nil
		}
	}

	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r", ""), "\n") {
		if m := winBlockHeaderRe.FindStringSubmatch(line); m != nil {
			flush()
			title := strings.TrimSpace(m[1])
			pkg := extractPackageToken(title)
			cur = &SpatialWindowNode{
				Title:       title,
				PackageName: pkg,
				Focused:     focusedTitle != "" && title == focusedTitle,
				Source:      "window",
			}
			continue
		}
		if cur == nil {
			continue
		}
		if m := winDisplayRe.FindStringSubmatch(line); m != nil {
			val := m[1]
			if val == "" {
				val = m[2]
			}
			cur.DisplayID, _ = strconv.Atoi(val)
			if cur.Focused {
				d := cur.DisplayID
				focusedDisplay = &d
			}
		}
		if cur.Bounds == nil {
			if m := winFrameRe.FindStringSubmatch(line); m != nil {
				cur.Bounds = makeBounds(m[1], m[2], m[3], m[4], m[0])
			}
		}
		if m := winLayerRe.FindStringSubmatch(line); m != nil {
			val := m[1]
			if val == "" {
				val = m[2]
			}
			cur.LayerID, _ = strconv.Atoi(val)
		}
		if strings.Contains(line, "WINDOWING_MODE_FREEFORM") {
			cur.Freeform = true
		}
		if strings.Contains(line, "isOnScreen=true") {
			cur.Active = true
		}
	}
	flush()
	return nodes, focusedPkg, focusedDisplay
}

func parseBounds(text string) *SpatialBounds {
	if m := rectParenBoundsRe.FindStringSubmatch(text); m != nil {
		return makeBounds(m[1], m[2], m[3], m[4], m[0])
	}
	if m := rectBrackBoundsRe.FindStringSubmatch(text); m != nil {
		return makeBounds(m[1], m[2], m[3], m[4], m[0])
	}
	return nil
}

func makeBounds(lStr, tStr, rStr, bStr, raw string) *SpatialBounds {
	l, _ := strconv.Atoi(lStr)
	t, _ := strconv.Atoi(tStr)
	r, _ := strconv.Atoi(rStr)
	b, _ := strconv.Atoi(bStr)
	w := r - l
	h := b - t
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return &SpatialBounds{
		Left:   l,
		Top:    t,
		Right:  r,
		Bottom: b,
		Width:  w,
		Height: h,
		Raw:    raw,
	}
}

func extractPackageToken(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if slash := strings.IndexByte(s, '/'); slash > 0 {
		s = s[:slash]
	}
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return ""
	}
	tok := fields[0]
	if strings.Contains(tok, ".") {
		return tok
	}
	return ""
}

func detectOccludedPanels(nodes []SpatialWindowNode) []OcclusionFinding {
	var findings []OcclusionFinding
	for i := range nodes {
		upper := nodes[i]
		if upper.Bounds == nil || upper.Bounds.Width == 0 || upper.Bounds.Height == 0 {
			continue
		}
		for j := range nodes {
			if i == j {
				continue
			}
			lower := nodes[j]
			if upper.DisplayID != lower.DisplayID {
				continue
			}
			if upper.LayerID <= lower.LayerID {
				continue
			}
			if lower.Bounds == nil || lower.Bounds.Width == 0 || lower.Bounds.Height == 0 {
				continue
			}
			overlap := rectOverlapRatio(upper.Bounds, lower.Bounds)
			if overlap < 0.50 {
				continue
			}
			lowerLabel := windowLabel(lower)
			upperLabel := windowLabel(upper)
			isMRTarget := isPassthroughOrSpatialTarget(lower)
			if !isMRTarget && !upper.Freeform && !upper.CaptionBar {
				continue
			}
			kind := "spatial window"
			if isMRTarget {
				kind = "MR/passthrough container"
			}
			findings = append(findings, OcclusionFinding{
				DisplayID:       upper.DisplayID,
				OccludingWindow: upperLabel,
				OccludedTarget:  lowerLabel,
				OverlapRatio:    overlap,
				Summary: fmt.Sprintf(
					"Occluded %s on displayId=%d: higher-layer panel %s (layer=%d, freeform=%t) overlaps %.0f%% of %s (layer=%d).",
					kind, upper.DisplayID, upperLabel, upper.LayerID, upper.Freeform, overlap*100, lowerLabel, lower.LayerID,
				),
				Remediation: "Auto-retract or reposition 2D gallery/pairing panels when entering MR passthrough or FullSpace mode so the wearer's center FOV is unobstructed.",
			})
		}
	}
	return findings
}

func isPassthroughOrSpatialTarget(n SpatialWindowNode) bool {
	joined := strings.ToLower(n.ContainerID + " " + n.Title + " " + n.Type + " " + n.PackageName)
	return strings.Contains(joined, "passthrough") ||
		strings.Contains(joined, "immersive") ||
		strings.Contains(joined, "spatial") ||
		strings.Contains(joined, "xr") ||
		strings.Contains(joined, "openxr") ||
		(!n.Freeform && !n.CaptionBar && n.Bounds != nil && n.Bounds.Width >= 1920)
}

func rectOverlapRatio(upper, lower *SpatialBounds) float64 {
	x1 := max(upper.Left, lower.Left)
	y1 := max(upper.Top, lower.Top)
	x2 := min(upper.Right, lower.Right)
	y2 := min(upper.Bottom, lower.Bottom)
	if x2 <= x1 || y2 <= y1 {
		return 0
	}
	interArea := float64(x2-x1) * float64(y2-y1)
	lowerArea := float64(lower.Width) * float64(lower.Height)
	if lowerArea <= 0 {
		return 0
	}
	return interArea / lowerArea
}

func detectVirtualDisplayMismatches(nodes []SpatialWindowNode, focusedDisplay *int) []string {
	var warnings []string

	// 1. Focused window lives on a non-zero virtual display ID.
	if focusedDisplay != nil && *focusedDisplay != 0 {
		warnings = append(warnings, fmt.Sprintf(
			"Focused spatial window is rendered on virtual displayId=%d (not primary displayId=0); default screencap/OBS capture targeting displayId=0 may show static or unrelated frames.",
			*focusedDisplay,
		))
	}

	// 2. Single package split across multiple display IDs.
	pkgDisplays := map[string]map[int]bool{}
	for _, n := range nodes {
		if n.PackageName == "" {
			continue
		}
		if pkgDisplays[n.PackageName] == nil {
			pkgDisplays[n.PackageName] = map[int]bool{}
		}
		pkgDisplays[n.PackageName][n.DisplayID] = true
	}
	var pkgs []string
	for p := range pkgDisplays {
		pkgs = append(pkgs, p)
	}
	sort.Strings(pkgs)
	for _, p := range pkgs {
		if len(pkgDisplays[p]) > 1 {
			var ids []string
			var nums []int
			for d := range pkgDisplays[p] {
				nums = append(nums, d)
			}
			sort.Ints(nums)
			for _, d := range nums {
				ids = append(ids, strconv.Itoa(d))
			}
			warnings = append(warnings, fmt.Sprintf(
				"Mismatched virtual display IDs for package %s: windows span displayIds [%s] — verify target displayId before capture/casting.",
				p, strings.Join(ids, ", "),
			))
		}
	}

	return warnings
}

func windowLabel(n SpatialWindowNode) string {
	if n.ContainerID != "" && n.PackageName != "" {
		return fmt.Sprintf("%s(%s)", n.PackageName, n.ContainerID)
	}
	if n.PackageName != "" {
		return n.PackageName
	}
	if n.ContainerID != "" {
		return n.ContainerID
	}
	if n.Title != "" {
		return n.Title
	}
	return "window"
}

func fallbackStr(val, def string) string {
	if strings.TrimSpace(val) == "" {
		return def
	}
	return val
}

func renderSpatialTreeHuman(app *cli.App, r SpatialTreeReport) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "PICO OS 6 Spatial Window Tree (Zero-Root)", color)
		cli.PrintKV(w, "Status", cli.Badge(r.Status, color))
		cli.PrintKV(w, "Windows", fmt.Sprintf("%d", r.WindowCount))
		if len(r.DisplayIDs) > 0 {
			ids := make([]string, 0, len(r.DisplayIDs))
			for _, d := range r.DisplayIDs {
				ids = append(ids, strconv.Itoa(d))
			}
			cli.PrintKV(w, "Display IDs", strings.Join(ids, ", "))
		}
		if r.FocusedPackage != "" {
			cli.PrintKV(w, "Focused package", r.FocusedPackage)
		}
		if len(r.Windows) > 0 {
			rows := make([][]string, 0, len(r.Windows))
			for _, n := range r.Windows {
				boundsStr := "n/a"
				if n.Bounds != nil {
					boundsStr = fmt.Sprintf("[%d,%d][%d,%d] (%dx%d)", n.Bounds.Left, n.Bounds.Top, n.Bounds.Right, n.Bounds.Bottom, n.Bounds.Width, n.Bounds.Height)
				}
				rows = append(rows, []string{
					fallbackStr(n.ContainerID, "-"),
					fallbackStr(n.PackageName, "-"),
					strconv.Itoa(n.LayerID),
					strconv.Itoa(n.DisplayID),
					strconv.FormatBool(n.Freeform),
					strconv.FormatBool(n.CaptionBar),
					strconv.FormatBool(n.Focused),
					boundsStr,
				})
			}
			cli.PrintTable(w, []string{"CONTAINER", "PACKAGE", "LAYER", "DISPLAY", "FREEFORM", "CAPTION", "FOCUSED", "BOUNDS"}, rows)
		}
		for _, warn := range r.Warnings {
			cli.PrintWarning(w, app.Redact(warn), color)
		}
	}
}
