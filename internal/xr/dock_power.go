package xr

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Keep only battery summary fields on the device. Vendor dumps may contain identifiers.
const dockPowerProbe = `dumpsys battery 2>/dev/null | grep -Ei '^[[:space:]]*(\(?UPDATES STOPPED|(AC powered|USB powered|Wireless powered|Dock powered|status|temperature|level|scale):)'
if read -r up idle < /proc/uptime; then printf 'uptime: %s\n' "$up"; fi
for p in sys.boot.reason ro.boot.bootreason ro.kernel.qemu ro.boot.qemu; do printf '%s: %s\n' "$p" "$(getprop "$p" 2>/dev/null)"; done`

const dockPowerNote = "Headset-side Android readings from one sample. Battery source flags do not measure dock input watts or a USB-PD contract."

// DockHeadsetPower contains only power fields exposed by Android for the selected headset.
type DockHeadsetPower struct {
	SampledAt        time.Time       `json:"sampled_at"`
	BatteryReading   string          `json:"battery_reading"`
	BatteryStatus    string          `json:"battery_status,omitempty"`
	PowerSources     map[string]bool `json:"power_sources,omitempty"`
	BatteryPercent   *float64        `json:"battery_percent,omitempty"`
	BatteryTempC     *float64        `json:"battery_temperature_c,omitempty"`
	UptimeSeconds    *uint64         `json:"uptime_seconds,omitempty"`
	BootReason       string          `json:"boot_reason,omitempty"`
	BootReasonSource string          `json:"boot_reason_source,omitempty"`
	Note             string          `json:"note"`
}

var dockPowerSources = []string{"ac", "usb", "wireless", "dock"}
var dockBootReason = regexp.MustCompile(`^[a-zA-Z0-9_.,-]{1,128}$`)

func readDockHeadsetPower(ctx context.Context, client *adb.Client) DockHeadsetPower {
	at := time.Now().UTC()
	out, _ := client.Shell(ctx, dockPowerProbe)
	sample := DockHeadsetPower{SampledAt: at, BatteryReading: "unavailable", PowerSources: make(map[string]bool), Note: dockPowerNote}
	fields := make(map[string]string)
	overridden := false
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(strings.TrimPrefix(line, "("), "UPDATES STOPPED") {
			overridden = true
			continue
		}
		if k, v, ok := strings.Cut(line, ":"); ok {
			fields[strings.ToLower(k)] = strings.TrimSpace(v)
		}
	}

	statuses := [...]string{"", "unknown", "charging", "discharging", "not_charging", "full"}
	if code, err := strconv.Atoi(fields["status"]); err == nil && code > 0 && code < len(statuses) {
		sample.BatteryStatus = statuses[code]
	}
	for _, source := range dockPowerSources {
		if v := fields[source+" powered"]; v == "true" || v == "false" {
			sample.PowerSources[source] = v == "true"
		}
	}
	if tenths, err := strconv.Atoi(fields["temperature"]); err == nil {
		temp := float64(tenths) / 10
		sample.BatteryTempC = &temp
	}
	level, levelErr := strconv.Atoi(fields["level"])
	scale, scaleErr := strconv.Atoi(fields["scale"])
	if levelErr == nil && scaleErr == nil && scale > 0 && level >= 0 && level <= scale {
		percent := float64(level) * 100 / float64(scale)
		sample.BatteryPercent = &percent
	}
	if sample.BatteryStatus != "" || len(sample.PowerSources) > 0 || sample.BatteryTempC != nil || sample.BatteryPercent != nil {
		switch {
		case overridden:
			sample.BatteryReading = "simulated_override"
		case fields["ro.kernel.qemu"] == "1" || fields["ro.boot.qemu"] == "1":
			sample.BatteryReading = "simulated_emulator"
		default:
			sample.BatteryReading = "reported"
		}
	}
	seconds, _, _ := strings.Cut(fields["uptime"], ".")
	if uptime, err := strconv.ParseUint(seconds, 10, 64); err == nil {
		sample.UptimeSeconds = &uptime
	}
	for _, prop := range []string{"sys.boot.reason", "ro.boot.bootreason"} {
		if reason := fields[prop]; dockBootReason.MatchString(reason) {
			sample.BootReason, sample.BootReasonSource = reason, prop
			break
		}
	}
	return sample
}

func (s DockHeadsetPower) print(w io.Writer) {
	cli.PrintKV(w, "Headset power sample", s.SampledAt.Format(time.RFC3339)+" ("+s.BatteryReading+")")
	if s.BatteryStatus != "" {
		cli.PrintKV(w, "Headset battery status", s.BatteryStatus)
	}
	if len(s.PowerSources) > 0 {
		var flags []string
		for _, source := range dockPowerSources {
			if powered, ok := s.PowerSources[source]; ok {
				flags = append(flags, fmt.Sprintf("%s=%t", source, powered))
			}
		}
		cli.PrintKV(w, "Headset power sources", strings.Join(flags, ", "))
	}
	if s.BatteryPercent != nil {
		cli.PrintKV(w, "Headset battery level", fmt.Sprintf("%g%%", *s.BatteryPercent))
	}
	if s.BatteryTempC != nil {
		cli.PrintKV(w, "Headset battery temperature", fmt.Sprintf("%.1f °C", *s.BatteryTempC))
	}
	if s.UptimeSeconds != nil {
		cli.PrintKV(w, "Headset uptime", fmt.Sprintf("%d s", *s.UptimeSeconds))
	}
	if s.BootReason != "" {
		cli.PrintKV(w, "Headset boot reason", fmt.Sprintf("%s (%s)", s.BootReason, s.BootReasonSource))
	}
	cli.PrintKV(w, "Power sampling note", s.Note)
}
