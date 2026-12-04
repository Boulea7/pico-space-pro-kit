package device

import (
	"fmt"
	"strings"
)

// RenderMarkdown renders the full snapshot as a Markdown report suitable for
// `device snapshot --markdown-out` and for handoff documents. The caller is
// responsible for applying cli.RedactString when default redaction is enabled.
func RenderMarkdown(s *Snapshot) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# PICO Space Pro Device Snapshot\n\n")
	fmt.Fprintf(&b, "- Collected at (UTC): `%s`\n", s.CollectedAt.Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&b, "- Host: %s/%s\n", s.Host.OS, s.Host.Arch)
	fmt.Fprintf(&b, "- Overall health: **%s** (%d critical / %d warn / %d ok / %d skip)\n\n",
		strings.ToUpper(s.Health.Status), s.Health.Counts.Critical, s.Health.Counts.Warn,
		s.Health.Counts.OK, s.Health.Counts.Skip)

	b.WriteString("## Health Conclusions\n\n")
	for _, c := range s.Health.Conclusions {
		fmt.Fprintf(&b, "- %s\n", c)
	}
	b.WriteString("\n")

	b.WriteString("## Health Checks\n\n")
	b.WriteString("| Status | Check | Summary | Remediation |\n")
	b.WriteString("| :--- | :--- | :--- | :--- |\n")
	for _, c := range s.Health.Checks {
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n",
			mdCell(c.Status), mdCell(c.Title), mdCell(c.Summary), mdCell(c.Remediation))
	}
	b.WriteString("\n")

	id := s.Identity
	b.WriteString("## Device Identity (getprop)\n\n")
	b.WriteString("| Property | Value |\n| :--- | :--- |\n")
	writeKV := func(k, v string) { fmt.Fprintf(&b, "| %s | %s |\n", k, mdCell(v)) }
	writeKV("model", id.Model)
	writeKV("brand / manufacturer", id.Brand+" / "+id.Manufacturer)
	writeKV("product / device", id.Product+" / "+id.Device)
	writeKV("PICO product name", id.PICOProductName)
	writeKV("build display id", id.BuildDisplayID)
	writeKV("build fingerprint", id.BuildFingerprint)
	writeKV("Android release / SDK", fmt.Sprintf("%s / %d", id.AndroidRelease, id.SDK))
	writeKV("security patch", id.SecurityPatch)
	writeKV("serial", id.Serial)
	if id.BootFlashLocked != nil {
		writeKV("ro.boot.flash.locked", fmt.Sprintf("%d", *id.BootFlashLocked))
	}
	if id.Debuggable != nil {
		writeKV("ro.debuggable", fmt.Sprintf("%d", *id.Debuggable))
	}
	writeKV("ABI", id.ABI)
	if id.Error != "" {
		writeKV("error", id.Error)
	}
	b.WriteString("\n")

	t := s.Transport
	b.WriteString("## ADB Transport\n\n")
	fmt.Fprintf(&b, "Active: `%s` (%s) via %s; selection: %s. Online counts: %d USB, %d Wi-Fi, %d other; %d unauthorized.\n\n",
		t.ActiveSerial, t.ActiveState, t.ActiveTransport, t.Selection, t.USBOnline, t.WiFiOnline, t.OtherOnline, t.Unauthorized)
	b.WriteString("| Serial | State | Transport | Model | Product | Transport ID |\n| :--- | :--- | :--- | :--- | :--- | :--- |\n")
	for _, d := range t.Devices {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n",
			mdCell(d.Serial), mdCell(d.State), mdCell(d.Transport), mdCell(d.Model), mdCell(d.Product), mdCell(d.TransportID))
	}
	b.WriteString("\n")

	p := s.Packages
	b.WriteString("## Watched Packages\n\n")
	fmt.Fprintf(&b, "Third-party packages installed: **%d**; watched: **%d/%d**.\n\n", p.ThirdPartyCount, len(p.Watched), len(p.Watch))
	if len(p.Missing) > 0 {
		fmt.Fprintf(&b, "Missing watched packages: `%s`\n\n", strings.Join(p.Missing, "`, `"))
	}
	b.WriteString("| Package | Version Name | Version Code | First Install | Last Update |\n| :--- | :--- | :--- | :--- | :--- |\n")
	for _, pkg := range p.Watched {
		fmt.Fprintf(&b, "| %s | %s | %d | %s | %s |\n",
			mdCell(pkg.Package), mdCell(pkg.VersionName), pkg.VersionCode, mdCell(pkg.FirstInstall), mdCell(pkg.LastUpdate))
	}
	b.WriteString("\n")

	if s.Focus.Package != "" {
		b.WriteString("## Foreground Focus\n\n")
		fmt.Fprintf(&b, "- Source: %s\n- Component: `%s`\n\n", s.Focus.Source, s.Focus.Component)
	}

	if s.Battery != nil {
		bat := s.Battery
		b.WriteString("## Battery\n\n")
		fmt.Fprintf(&b, "- Level: **%d%%** (scale %d); temperature: **%.1f C** (raw %d)\n", bat.Level, bat.Scale, bat.TemperatureC, bat.TemperatureRaw)
		fmt.Fprintf(&b, "- Status: %s (%d); health: %s (%d); present: %t\n", bat.StatusLabel, bat.Status, bat.HealthLabel, bat.Health, bat.Present)
		fmt.Fprintf(&b, "- Power: AC=%t USB=%t Dock=%t; voltage: %d mV\n\n", bat.ACPowered, bat.USBPowered, bat.DockPowered, bat.VoltageMV)
	}

	if s.Thermal != nil {
		th := s.Thermal
		b.WriteString("## Thermal\n\n")
		fmt.Fprintf(&b, "- Thermal status: **%s** (%d)\n", th.StatusLabel, th.Status)
		fmt.Fprintf(&b, "- Skin: %.1f C; battery: %.1f C; max CPU: %.1f C; max GPU: %.1f C\n\n",
			th.SkinC, th.BatteryC, th.MaxCPUC, th.MaxGPUC)
	}

	if s.Storage != nil {
		st := s.Storage
		b.WriteString("## Storage (dumpsys diskstats)\n\n")
		fmt.Fprintf(&b, "- Data: **%.1f%% free** (%s free / %s total)\n", st.DataFreePercent, formatKB(st.DataFreeKB), formatKB(st.DataTotalKB))
		if st.SystemTotalKB > 0 {
			fmt.Fprintf(&b, "- System: %s free / %s total\n", formatKB(st.SystemFreeKB), formatKB(st.SystemTotalKB))
		}
		if st.MetadataTotalKB > 0 {
			fmt.Fprintf(&b, "- Metadata: %s free / %s total\n", formatKB(st.MetadataFreeKB), formatKB(st.MetadataTotalKB))
		}
		fmt.Fprintf(&b, "- App size: %d bytes\n\n", st.AppSizeBytes)
	}

	if s.WiFi != nil {
		ws := s.WiFi
		b.WriteString("## Wi-Fi / MLO\n\n")
		fmt.Fprintf(&b, "- Connected: %t; IPv4: `%s`; band: %s; frequency: %d MHz; link: %d Mbps; RSSI: %d dBm\n",
			ws.Connected, ws.IPv4, ws.Band, ws.FrequencyMHz, ws.LinkSpeedMbps, ws.RSSI)
		if len(ws.AffiliatedMLOLinks) > 0 {
			b.WriteString("\n| State | Band | Channel | Frequency MHz | RX PHY Mbps | TX PHY Mbps | RSSI dBm |\n")
			b.WriteString("| :--- | :--- | :--- | :--- | :--- | :--- | :--- |\n")
			for _, l := range ws.AffiliatedMLOLinks {
				rx, tx := "-", "-"
				if l.RxPHYMbps != nil {
					rx = fmt.Sprintf("%d", *l.RxPHYMbps)
				}
				if l.TxPHYMbps != nil {
					tx = fmt.Sprintf("%d", *l.TxPHYMbps)
				}
				rssi := "-"
				if l.RSSIDBm != nil {
					rssi = fmt.Sprintf("%d", *l.RSSIDBm)
				}
				b.WriteString(fmt.Sprintf("| %s | %s | %d | %d | %s | %s | %s |\n",
					mdCell(l.State), mdCell(l.Band), l.Channel, l.FrequencyMHz, rx, tx, rssi))
			}
		}
		b.WriteString("\n")
	}

	b.WriteString("## ANR Evidence\n\n")
	fmt.Fprintf(&b, "Trace files in `/data/anr`: **%d**; parsed events: **%d**; recent watched-package ANRs (window %dh): **%d**.\n\n",
		len(s.ANR.TraceFiles), len(s.ANR.Events), s.ANR.WindowHours, len(s.ANR.RecentWatched))
	if len(s.ANR.TraceFiles) > 0 {
		b.WriteString("| Trace file | Size bytes | Modified |\n| :--- | :--- | :--- |\n")
		for _, f := range s.ANR.TraceFiles {
			fmt.Fprintf(&b, "| %s | %d | %s |\n", mdCell(f.Name), f.SizeBytes, mdCell(f.Modified))
		}
		b.WriteString("\n")
	}
	if len(s.ANR.RecentWatched) > 0 {
		b.WriteString("Recent watched-package ANRs:\n\n")
		for _, ev := range s.ANR.RecentWatched {
			when := "unknown time"
			if ev.Timestamp != nil {
				when = ev.Timestamp.Format("2006-01-02 15:04:05")
			}
			fmt.Fprintf(&b, "- `%s/%s` at %s (%s): %s\n", ev.Package, ev.Activity, when, ev.Source, mdCell(ev.Reason))
		}
		b.WriteString("\n")
	}

	h := s.HostHealth
	b.WriteString("## Mac Bridge Health\n\n")
	if !h.Checked {
		fmt.Fprintf(&b, "Skipped: %s\n\n", h.SkippedReason)
	} else {
		fmt.Fprintf(&b, "- LaunchAgent `%s`: loaded=%t state=%s\n", h.LaunchAgentLabel, h.LaunchAgentLoaded, h.LaunchAgentState)
		b.WriteString("\n| Port | Role | Open |\n| :--- | :--- | :--- |\n")
		for _, p := range h.Ports {
			fmt.Fprintf(&b, "| %d | %s | %t |\n", p.Port, mdCell(p.Role), p.Open)
		}
		b.WriteString("\n")
	}

	if len(s.CollectionErrors) > 0 {
		b.WriteString("## Collection Errors\n\n")
		for _, e := range s.CollectionErrors {
			fmt.Fprintf(&b, "- %s\n", mdCell(e))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// mdCell escapes the minimal Markdown table hazards (pipes and newlines).
func mdCell(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", "")
	return strings.TrimSpace(s)
}
