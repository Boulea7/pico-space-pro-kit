package device

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Pure parsers for the read-only Android/Mac outputs consumed by a snapshot.
// Every parser is deterministic and covered by table-driven unit tests; raw
// dumps are never retained in the snapshot.

var (
	batteryLevelRe   = regexp.MustCompile(`(?m)^\s*level:\s*(\d+)\s*$`)
	batteryScaleRe   = regexp.MustCompile(`(?m)^\s*scale:\s*(\d+)\s*$`)
	batteryTempRe    = regexp.MustCompile(`(?m)^\s*temperature:\s*(-?\d+)\s*$`)
	batteryStatusRe  = regexp.MustCompile(`(?m)^\s*status:\s*(\d+)\s*$`)
	batteryHealthRe  = regexp.MustCompile(`(?m)^\s*health:\s*(\d+)\s*$`)
	batteryPresentRe = regexp.MustCompile(`(?m)^\s*present:\s*(true|false)\s*$`)
	batteryVoltageRe = regexp.MustCompile(`(?m)^\s*voltage:\s*(\d+)\s*$`)
	poweredRe        = regexp.MustCompile(`(?m)^\s*(AC|USB|Wireless|Dock) powered:\s*(true|false)\s*$`)

	thermalStatusRe = regexp.MustCompile(`(?m)^Thermal Status:\s*(\d+)\s*$`)
	thermalTempRe   = regexp.MustCompile(`Temperature\{mValue=([-\d.]+),\s*mType=(\d+),\s*mName=([^,}]+?),\s*mStatus=(\d+)\}`)

	diskDataRe     = regexp.MustCompile(`Data-Free:\s*(\d+)K\s*/\s*(\d+)K total\s*=\s*(\d+)%\s*free`)
	diskSystemRe   = regexp.MustCompile(`System-Free:\s*(\d+)K\s*/\s*(\d+)K total\s*=\s*(\d+)%\s*free`)
	diskMetadataRe = regexp.MustCompile(`Metadata-Free:\s*(\d+)K\s*/\s*(\d+)K total\s*=\s*(\d+)%\s*free`)
	diskAppSizeRe  = regexp.MustCompile(`(?m)^App Size:\s*(\d+)\s*$`)

	resumedRe      = regexp.MustCompile(`ResumedActivity:\s*ActivityRecord\{[^}]*?\bu0\s+([A-Za-z][\w.]*)/([\w.$][\w.$]*)`)
	focusedAppRe   = regexp.MustCompile(`mFocusedApp=ActivityRecord\{[^}]*?\bu0\s+([A-Za-z][\w.]*)/([\w.$][\w.$]*)`)
	currentFocusRe = regexp.MustCompile(`mCurrentFocus=Window\{[^}]*?\s([A-Za-z][\w.]*)/([\w.$][\w.$]*)`)

	anrLsRe       = regexp.MustCompile(`^[-d][rwxstST-]{9}\s+\d+\s+\S+\s+\S+\s+(\d+)\s+(\d{4}-\d{2}-\d{2})\s+(\d{2}:\d{2})\s+(anr_\S+)\s*$`)
	anrNameTimeRe = regexp.MustCompile(`anr_(\d{4})-(\d{2})-(\d{2})-(\d{2})-(\d{2})-(\d{2})-(\d{3})`)
	anrSubjectRe  = regexp.MustCompile(`^(?:(?P<file>[^:\s]+):)?Subject:\s*(?P<subject>.*)$`)
	componentRe   = regexp.MustCompile(`([A-Za-z][\w.]*)/([\w.$][\w.$]*)`)

	pkgBlockRe      = regexp.MustCompile(`^  Package \[([^\]]+)\]`)
	pkgVersionRe    = regexp.MustCompile(`versionName=([^\s]+)`)
	pkgCodeRe       = regexp.MustCompile(`versionCode=(\d+)`)
	pkgFirstRe      = regexp.MustCompile(`firstInstallTime=(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2})`)
	pkgLastRe       = regexp.MustCompile(`lastUpdateTime=(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2})`)
	exitPkgRe       = regexp.MustCompile(`(?m)^[ \t]*package:[ \t]*(\S+)[ \t]*$`)
	exitBlockRe     = regexp.MustCompile(`ApplicationExitInfo #\d+:`)
	exitTimestampRe = regexp.MustCompile(`timestamp=(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3})`)
	exitProcessRe   = regexp.MustCompile(`process=(\S+)\s+reason=6 \(ANR\)`)
	exitDescRe      = regexp.MustCompile(`description=(.*?)\s+state=`)
	exitTraceRe     = regexp.MustCompile(`trace=(\S+)`)
)

// Battery status/health labels follow android.os.BatteryManager constants.
func batteryStatusLabel(code int) string {
	switch code {
	case 1:
		return "unknown"
	case 2:
		return "charging"
	case 3:
		return "discharging"
	case 4:
		return "not-charging"
	case 5:
		return "full"
	default:
		return "unknown"
	}
}

func batteryHealthLabel(code int) string {
	switch code {
	case 1:
		return "unknown"
	case 2:
		return "good"
	case 3:
		return "overheat"
	case 4:
		return "dead"
	case 5:
		return "over-voltage"
	case 6:
		return "unspecified-failure"
	case 7:
		return "cold"
	default:
		return "unknown"
	}
}

// Thermal status labels follow android.os.ThermalStatus.
func thermalStatusLabel(code int) string {
	switch code {
	case 0:
		return "none"
	case 1:
		return "light"
	case 2:
		return "moderate"
	case 3:
		return "severe"
	case 4:
		return "critical"
	case 5:
		return "emergency"
	case 6:
		return "shutdown"
	default:
		return "unknown"
	}
}

func intSubmatch(re *regexp.Regexp, s string) int {
	m := re.FindStringSubmatch(s)
	if len(m) < 2 {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// ParseBattery parses `dumpsys battery` stdout.
func ParseBattery(out string) *BatteryInfo {
	if !strings.Contains(out, "Current Battery Service state") && !batteryLevelRe.MatchString(out) {
		return nil
	}
	b := &BatteryInfo{
		Level:          intSubmatch(batteryLevelRe, out),
		Scale:          intSubmatch(batteryScaleRe, out),
		TemperatureRaw: intSubmatch(batteryTempRe, out),
		Status:         intSubmatch(batteryStatusRe, out),
		Health:         intSubmatch(batteryHealthRe, out),
		VoltageMV:      intSubmatch(batteryVoltageRe, out),
	}
	b.TemperatureC = float64(b.TemperatureRaw) / 10.0
	b.StatusLabel = batteryStatusLabel(b.Status)
	b.HealthLabel = batteryHealthLabel(b.Health)
	if m := batteryPresentRe.FindStringSubmatch(out); len(m) == 2 {
		b.Present = m[1] == "true"
	}
	for _, m := range poweredRe.FindAllStringSubmatch(out, -1) {
		on := m[2] == "true"
		switch m[1] {
		case "AC":
			b.ACPowered = on
		case "USB":
			b.USBPowered = on
		case "Dock":
			b.DockPowered = on
		}
	}
	return b
}

// ParseThermal parses `dumpsys thermalservice` stdout and aggregates hotspots.
func ParseThermal(out string) *ThermalInfo {
	if !thermalStatusRe.MatchString(out) && !strings.Contains(out, "Cached temperatures") {
		return nil
	}
	t := &ThermalInfo{Status: intSubmatch(thermalStatusRe, out)}
	t.StatusLabel = thermalStatusLabel(t.Status)
	for _, m := range thermalTempRe.FindAllStringSubmatch(out, -1) {
		value, _ := strconv.ParseFloat(m[1], 64)
		typ, _ := strconv.Atoi(m[2])
		status, _ := strconv.Atoi(m[4])
		entry := ThermalTemp{Name: strings.TrimSpace(m[3]), Type: typ, ValueC: value, Status: status}
		t.Temperatures = append(t.Temperatures, entry)
		switch {
		case entry.Name == "skin":
			t.SkinC = value
		case entry.Name == "battery":
			t.BatteryC = value
		case strings.HasPrefix(entry.Name, "CPU"):
			if value > t.MaxCPUC {
				t.MaxCPUC = value
			}
		case strings.HasPrefix(entry.Name, "GPU"):
			if value > t.MaxGPUC {
				t.MaxGPUC = value
			}
		}
	}
	return t
}

// ParseDiskStats parses `dumpsys diskstats` stdout. K values are Android's
// kilobyte units (1024-based as printed by the framework).
func ParseDiskStats(out string) *StorageInfo {
	m := diskDataRe.FindStringSubmatch(out)
	if m == nil {
		return nil
	}
	s := &StorageInfo{}
	s.DataFreeKB, _ = strconv.ParseInt(m[1], 10, 64)
	s.DataTotalKB, _ = strconv.ParseInt(m[2], 10, 64)
	pct, _ := strconv.Atoi(m[3])
	s.DataFreePercent = float64(pct)
	if s.DataTotalKB > 0 {
		s.DataFreePercent = float64(s.DataFreeKB) / float64(s.DataTotalKB) * 100
	}
	if sm := diskSystemRe.FindStringSubmatch(out); sm != nil {
		s.SystemFreeKB, _ = strconv.ParseInt(sm[1], 10, 64)
		s.SystemTotalKB, _ = strconv.ParseInt(sm[2], 10, 64)
	}
	if mm := diskMetadataRe.FindStringSubmatch(out); mm != nil {
		s.MetadataFreeKB, _ = strconv.ParseInt(mm[1], 10, 64)
		s.MetadataTotalKB, _ = strconv.ParseInt(mm[2], 10, 64)
	}
	s.AppSizeBytes = int64(intSubmatch(diskAppSizeRe, out))
	return s
}

// ParseFocus extracts the foreground component from activity/window dumps.
func ParseFocus(out string) FocusInfo {
	if m := resumedRe.FindStringSubmatch(out); m != nil {
		return FocusInfo{Package: m[1], Activity: m[2], Component: m[1] + "/" + m[2], Source: "resumed_activity"}
	}
	if m := focusedAppRe.FindStringSubmatch(out); m != nil {
		return FocusInfo{Package: m[1], Activity: m[2], Component: m[1] + "/" + m[2], Source: "focused_app"}
	}
	if m := currentFocusRe.FindStringSubmatch(out); m != nil {
		return FocusInfo{Package: m[1], Activity: m[2], Component: m[1] + "/" + m[2], Source: "current_focus"}
	}
	return FocusInfo{}
}

// ParseANRTraceList parses `ls -lt /data/anr` output (toybox ISO dates and the
// classic `Mon DD HH:MM` form are both accepted where possible).
func ParseANRTraceList(out string) []ANRTraceFile {
	var files []ANRTraceFile
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "total ") {
			continue
		}
		if m := anrLsRe.FindStringSubmatch(line); m != nil {
			size, _ := strconv.ParseInt(m[1], 10, 64)
			name := m[4]
			modified := m[2] + " " + m[3]
			f := ANRTraceFile{Name: name, SizeBytes: size, Modified: modified}
			if ts := parseANRFileNameTime(name); ts != nil {
				f.Timestamp = ts
			}
			files = append(files, f)
			continue
		}
		// Fallback: any anr_<timestamp> token on a listing line.
		if name := extractANRName(line); name != "" {
			files = append(files, ANRTraceFile{Name: name, Modified: strings.TrimSpace(line), Timestamp: parseANRFileNameTime(name)})
		}
	}
	if files == nil {
		files = []ANRTraceFile{}
	}
	return files
}

func extractANRName(line string) string {
	for _, field := range strings.Fields(line) {
		if strings.HasPrefix(field, "anr_") && anrNameTimeRe.MatchString(field) {
			return field
		}
	}
	return ""
}

// parseANRFileNameTime parses the embedded `anr_2026-12-03-13-34-29-079` stamp
// as device-local time (the headset and the Mac share the field timezone).
func parseANRFileNameTime(name string) *time.Time {
	m := anrNameTimeRe.FindStringSubmatch(name)
	if m == nil {
		return nil
	}
	// Groups: year, month, day, hour, minute, second, millis. The filename
	// separates the millisecond field with a dash; the time layout needs a dot.
	ts := fmt.Sprintf("%s-%s-%s-%s-%s-%s.%s", m[1], m[2], m[3], m[4], m[5], m[6], m[7])
	t, err := time.ParseInLocation("2006-01-02-15-04-05.000", ts, time.Local)
	if err != nil {
		return nil
	}
	return &t
}

// ParseANRSubjects parses `grep -H -E '^Subject:' /data/anr/anr_*` output.
func ParseANRSubjects(out string) []ANREvent {
	var events []ANREvent
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		m := anrSubjectRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		file := m[1]
		subject := strings.TrimSpace(m[anrSubjectRe.SubexpIndex("subject")])
		ev := ANREvent{Source: "anr_trace_subject", Reason: subject, File: file}
		if file != "" {
			base := file
			if idx := strings.LastIndex(base, "/"); idx >= 0 {
				base = base[idx+1:]
			}
			ev.File = base
			ev.Timestamp = parseANRFileNameTime(base)
		}
		if cm := componentRe.FindStringSubmatch(subject); cm != nil {
			ev.Package = cm[1]
			ev.Activity = cm[2]
		}
		events = append(events, ev)
	}
	if events == nil {
		events = []ANREvent{}
	}
	return events
}

// ParseANRExitInfo parses `dumpsys activity exit-info` and keeps only
// ApplicationExitInfo records with reason=6 (ANR).
func ParseANRExitInfo(out string) []ANREvent {
	var events []ANREvent
	// Split into per-package sections, then per-ApplicationExitInfo blocks.
	pkgMatches := exitPkgRe.FindAllStringSubmatchIndex(out, -1)
	for i, pm := range pkgMatches {
		pkg := out[pm[2]:pm[3]]
		sectionStart := pm[1]
		sectionEnd := len(out)
		if i+1 < len(pkgMatches) {
			sectionEnd = pkgMatches[i+1][0]
		}
		section := out[sectionStart:sectionEnd]
		blocks := exitBlockRe.Split(section, -1)
		for _, block := range blocks[1:] {
			if !exitProcessRe.MatchString(block) {
				continue
			}
			ev := ANREvent{Source: "exit_info", Package: pkg}
			if m := exitProcessRe.FindStringSubmatch(block); m != nil {
				ev.Package = m[1]
			}
			if m := exitTimestampRe.FindStringSubmatch(block); m != nil {
				if t, err := time.ParseInLocation("2006-01-02 15:04:05.000", m[1], time.Local); err == nil {
					ev.Timestamp = &t
				}
			}
			if m := exitDescRe.FindStringSubmatch(block); m != nil {
				ev.Reason = strings.TrimSpace(m[1])
				if cm := componentRe.FindStringSubmatch(ev.Reason); cm != nil {
					ev.Package = cm[1]
					ev.Activity = cm[2]
				}
			}
			if m := exitTraceRe.FindStringSubmatch(block); m != nil {
				ev.Trace = m[1]
				if idx := strings.LastIndex(m[1], "/"); idx >= 0 {
					ev.File = strings.TrimSuffix(m[1][idx+1:], ".gz")
				}
			}
			events = append(events, ev)
		}
	}
	if events == nil {
		events = []ANREvent{}
	}
	return events
}

// ParsePackageDump parses a full `dumpsys package` dump and returns version
// records for the requested watch set (or every package when watch is empty).
func ParsePackageDump(out string, watch map[string]bool) []PackageVersion {
	var rows []PackageVersion
	var cur *PackageVersion
	flush := func() {
		if cur == nil {
			return
		}
		if watch == nil || len(watch) == 0 || watch[cur.Package] {
			rows = append(rows, *cur)
		}
		cur = nil
	}
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		line := strings.TrimRight(raw, "")
		if m := pkgBlockRe.FindStringSubmatch(line); m != nil {
			flush()
			cur = &PackageVersion{Package: m[1]}
			continue
		}
		if cur == nil {
			continue
		}
		if m := pkgCodeRe.FindStringSubmatch(line); m != nil && cur.VersionCode == 0 {
			cur.VersionCode, _ = strconv.ParseInt(m[1], 10, 64)
		}
		if m := pkgVersionRe.FindStringSubmatch(line); m != nil && cur.VersionName == "" {
			if m[1] != "null" {
				cur.VersionName = m[1]
			}
		}
		if m := pkgFirstRe.FindStringSubmatch(line); m != nil && cur.FirstInstall == "" {
			cur.FirstInstall = m[1]
		}
		if m := pkgLastRe.FindStringSubmatch(line); m != nil && cur.LastUpdate == "" {
			cur.LastUpdate = m[1]
		}
	}
	flush()
	sortPackageVersions(rows)
	return rows
}

func sortPackageVersions(rows []PackageVersion) {
	// Insertion-free deterministic sort via sort package would add an import;
	// the dump order is already stable, but callers expect alphabetical output.
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && rows[j-1].Package > rows[j].Package; j-- {
			rows[j-1], rows[j] = rows[j], rows[j-1]
		}
	}
}

// ParsePackageListNames parses `pm list packages` / `-3` output into names.
func ParsePackageListNames(out string) []string {
	var names []string
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if !strings.HasPrefix(line, "package:") {
			continue
		}
		rest := strings.TrimPrefix(line, "package:")
		// `pm list packages -f` prints package:/path/base.apk=com.example.app.
		if idx := strings.LastIndex(rest, "="); idx >= 0 {
			rest = rest[idx+1:]
		}
		if rest != "" {
			names = append(names, rest)
		}
	}
	if names == nil {
		names = []string{}
	}
	return names
}
