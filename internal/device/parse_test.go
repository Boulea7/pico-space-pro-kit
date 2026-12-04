package device

import (
	"testing"
	"time"
)

func TestParseBatteryRealFormat(t *testing.T) {
	out := "" +
		"Current Battery Service state:\n" +
		"  AC powered: true\n" +
		"  USB powered: false\n" +
		"  Dock powered: false\n" +
		"  status: 5\n" +
		"  health: 2\n" +
		"  present: true\n" +
		"  level: 100\n" +
		"  scale: 100\n" +
		"  voltage: 8905\n" +
		"  temperature: 290\n" +
		"  technology: Li-ion\n"
	b := ParseBattery(out)
	if b == nil {
		t.Fatal("expected battery")
	}
	if b.Level != 100 || b.TemperatureRaw != 290 || b.TemperatureC != 29.0 {
		t.Fatalf("bad level/temp: %+v", b)
	}
	if b.Status != 5 || b.StatusLabel != "full" || b.Health != 2 || b.HealthLabel != "good" {
		t.Fatalf("bad status/health: %+v", b)
	}
	if !b.ACPowered || b.USBPowered || b.DockPowered || !b.Present || b.VoltageMV != 8905 {
		t.Fatalf("bad power fields: %+v", b)
	}
}

func TestParseBatteryLowAndHot(t *testing.T) {
	out := "  level: 12\n  temperature: 472\n  status: 3\n  health: 3\n  present: true\n  USB powered: true\n"
	b := ParseBattery(out)
	if b.Level != 12 || b.TemperatureC != 47.2 || b.StatusLabel != "discharging" || b.HealthLabel != "overheat" {
		t.Fatalf("unexpected: %+v", b)
	}
}

func TestParseBatteryEmpty(t *testing.T) {
	if ParseBattery("") != nil {
		t.Fatal("empty output must yield nil")
	}
}

func TestParseThermalRealFormat(t *testing.T) {
	out := "" +
		"Thermal Status: 0\n" +
		"Cached temperatures:\n" +
		"\tTemperature{mValue=37.0, mType=2, mName=battery, mStatus=0}\n" +
		"\tTemperature{mValue=98.9, mType=0, mName=CPU7, mStatus=0}\n" +
		"\tTemperature{mValue=53.2, mType=1, mName=GPU9, mStatus=0}\n" +
		"\tTemperature{mValue=40.8382, mType=3, mName=skin, mStatus=0}\n" +
		"\tTemperature{mValue=0.0, mType=6, mName=vbat, mStatus=6}\n"
	th := ParseThermal(out)
	if th == nil {
		t.Fatal("expected thermal")
	}
	if th.Status != 0 || th.StatusLabel != "none" {
		t.Fatalf("bad status: %+v", th)
	}
	if th.SkinC != 40.8382 || th.BatteryC != 37.0 || th.MaxCPUC != 98.9 || th.MaxGPUC != 53.2 {
		t.Fatalf("bad aggregates: %+v", th)
	}
	if len(th.Temperatures) != 5 {
		t.Fatalf("expected 5 entries, got %d", len(th.Temperatures))
	}
}

func TestParseThermalThrottling(t *testing.T) {
	out := "Thermal Status: 3\n\tTemperature{mValue=48.0, mType=3, mName=skin, mStatus=3}\n"
	th := ParseThermal(out)
	if th.StatusLabel != "severe" || th.SkinC != 48.0 {
		t.Fatalf("unexpected: %+v", th)
	}
}

func TestParseDiskStatsRealFormat(t *testing.T) {
	out := "" +
		"Latency: 0ms [512B Data Write]\n" +
		"Data-Free: 186616568K / 219623996K total = 84% free\n" +
		"Cache-Free: 186616568K / 219623996K total = 84% free\n" +
		"System-Free: 0K / 9586180K total = 0% free\n" +
		"Metadata-Free: 19356K / 63488K total = 30% free\n" +
		"App Size: 28344356864\n"
	st := ParseDiskStats(out)
	if st == nil {
		t.Fatal("expected storage")
	}
	if st.DataFreeKB != 186616568 || st.DataTotalKB != 219623996 {
		t.Fatalf("bad data sizes: %+v", st)
	}
	if st.DataFreePercent < 84.9 || st.DataFreePercent > 85.0 {
		t.Fatalf("free percent should be exact ratio ~84.98, got %v", st.DataFreePercent)
	}
	if st.SystemTotalKB != 9586180 || st.MetadataFreeKB != 19356 || st.AppSizeBytes != 28344356864 {
		t.Fatalf("bad auxiliary fields: %+v", st)
	}
}

func TestParseFocusVariants(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want FocusInfo
	}{
		{
			name: "resumed with dotted activity",
			out:  "  ResumedActivity: ActivityRecord{96506788 u0 com.android.settings/.Settings$VpnSettingsActivity t441}",
			want: FocusInfo{Package: "com.android.settings", Activity: ".Settings$VpnSettingsActivity", Component: "com.android.settings/.Settings$VpnSettingsActivity", Source: "resumed_activity"},
		},
		{
			name: "resumed fully qualified",
			out:  "ResumedActivity: ActivityRecord{123 u0 com.demo.persona/persona.spacepro.platform.LaunchActivity t44}",
			want: FocusInfo{Package: "com.demo.persona", Activity: "persona.spacepro.platform.LaunchActivity", Component: "com.demo.persona/persona.spacepro.platform.LaunchActivity", Source: "resumed_activity"},
		},
		{
			name: "focused app fallback",
			out:  "  mFocusedApp=ActivityRecord{96506788 u0 com.follow.clash/.MainActivity t441}",
			want: FocusInfo{Package: "com.follow.clash", Activity: ".MainActivity", Component: "com.follow.clash/.MainActivity", Source: "focused_app"},
		},
		{
			name: "current focus fallback",
			out:  "mCurrentFocus=Window{abc u0 com.example.app/com.example.app.MainActivity}",
			want: FocusInfo{Package: "com.example.app", Activity: "com.example.app.MainActivity", Component: "com.example.app/com.example.app.MainActivity", Source: "current_focus"},
		},
		{name: "empty", out: "nothing here", want: FocusInfo{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseFocus(tc.out)
			if got != tc.want {
				t.Fatalf("got %+v want %+v", got, tc.want)
			}
		})
	}
}

func TestParseANRTraceList(t *testing.T) {
	out := "" +
		"total 1768\n" +
		"-rw-r--r-- 1 system system 1226755 2026-12-03 13:34 anr_2026-12-03-13-34-29-079\n" +
		"-rw-r--r-- 1 system system  285389 2026-12-03 13:33 anr_2026-12-03-13-33-06-181\n" +
		"-rw-r--r-- 1 system system  294539 2026-12-03 13:15 anr_2026-12-03-13-15-48-172\n"
	files := ParseANRTraceList(out)
	if len(files) != 3 {
		t.Fatalf("want 3 files, got %d: %+v", len(files), files)
	}
	if files[0].Name != "anr_2026-12-03-13-34-29-079" || files[0].SizeBytes != 1226755 {
		t.Fatalf("bad first file: %+v", files[0])
	}
	if files[0].Timestamp == nil || files[0].Timestamp.Hour() != 13 || files[0].Timestamp.Minute() != 34 {
		t.Fatalf("filename timestamp not parsed: %+v", files[0].Timestamp)
	}
}

func TestParseANRSubjects(t *testing.T) {
	out := "" +
		"/data/anr/anr_2026-12-03-13-34-29-079:Subject: Input dispatching timed out (c56ca7d com.demo.persona/persona.MainActivity is not responding. Waited 5000ms for FocusEvent).\n" +
		"/data/anr/anr_2026-12-03-13-33-06-181:Subject: Input dispatching timed out (53bb351 com.demo.persona/persona.MainActivity is not responding).\n"
	events := ParseANRSubjects(out)
	if len(events) != 2 {
		t.Fatalf("want 2 events, got %d", len(events))
	}
	if events[0].Package != "com.demo.persona" || events[0].Activity != "persona.MainActivity" {
		t.Fatalf("bad component: %+v", events[0])
	}
	if events[0].Source != "anr_trace_subject" || events[0].File != "anr_2026-12-03-13-34-29-079" {
		t.Fatalf("bad source/file: %+v", events[0])
	}
	if events[0].Timestamp == nil {
		t.Fatal("expected timestamp from filename")
	}
}

func TestParseANRExitInfoANROnly(t *testing.T) {
	out := "" +
		"ACTIVITY MANAGER PROCESS EXIT INFO\n" +
		"  package: com.demo.persona\n" +
		"    Historical Process Exit for uid=10172\n" +
		"        ApplicationExitInfo #14:\n" +
		"          timestamp=2026-12-03 13:33:06.933 pid=9606 realUid=10172 user=0\n" +
		"          process=com.demo.persona reason=6 (ANR) subreason=0 (UNKNOWN) status=0\n" +
		"          importance=325 pss=0.00 rss=570MB description=bg anr: Input dispatching timed out (53bb351 com.demo.persona/persona.MainActivity is not responding.). state=71 bytes trace=/data/system/procexitstore/anr_2026-12-03-13-33-06-181.gz\n" +
		"        ApplicationExitInfo #15:\n" +
		"          timestamp=2026-12-03 13:15:48.851 pid=26522 user=0\n" +
		"          process=com.demo.persona reason=6 (ANR) status=0\n" +
		"          importance=400 rss=334MB description=bg anr: other. state=empty trace=/data/system/procexitstore/anr_2026-12-03-13-15-48-172.gz\n" +
		"  package: com.android.timeservice\n" +
		"        ApplicationExitInfo #0:\n" +
		"          timestamp=2026-12-04 03:30:45.950 pid=15921 user=0\n" +
		"          process=com.android.timeservice reason=3 (LOW_MEMORY) status=0\n" +
		"          importance=400 rss=78MB description=null state=empty trace=null\n"
	events := ParseANRExitInfo(out)
	if len(events) != 2 {
		t.Fatalf("want exactly 2 ANR events (reason=6), got %d: %+v", len(events), events)
	}
	if events[0].Package != "com.demo.persona" || events[0].Activity != "persona.MainActivity" {
		t.Fatalf("bad parsed ANR event: %+v", events[0])
	}
	if events[0].Trace != "/data/system/procexitstore/anr_2026-12-03-13-33-06-181.gz" {
		t.Fatalf("bad trace path: %q", events[0].Trace)
	}
	if events[0].Timestamp == nil || events[0].Timestamp.Year() != 2026 {
		t.Fatalf("bad timestamp: %+v", events[0].Timestamp)
	}
}

func TestParsePackageDumpWatchFilter(t *testing.T) {
	dump := "" +
		"  Package [com.demo.watched] (aa2a05):\n" +
		"    versionCode=10 minSdk=35 targetSdk=35\n" +
		"    versionName=1.2.3\n" +
		"    lastUpdateTime=2026-12-01 10:00:00\n" +
		"      firstInstallTime=2026-11-20 09:00:00\n" +
		"  Package [com.demo.other] (bb1101):\n" +
		"    versionCode=2\n" +
		"    versionName=null\n" +
		"  Package [com.demo.second] (cc2202):\n" +
		"    versionCode=7\n" +
		"    versionName=0.9\n"
	watch := map[string]bool{"com.demo.watched": true, "com.demo.second": true}
	rows := ParsePackageDump(dump, watch)
	if len(rows) != 2 {
		t.Fatalf("want 2 watched rows, got %d: %+v", len(rows), rows)
	}
	if rows[0].Package != "com.demo.second" || rows[0].VersionName != "0.9" {
		t.Fatalf("alphabetical order/parse wrong: %+v", rows[0])
	}
	if rows[1].Package != "com.demo.watched" || rows[1].VersionName != "1.2.3" || rows[1].VersionCode != 10 {
		t.Fatalf("bad watched row: %+v", rows[1])
	}
	if rows[1].FirstInstall != "2026-11-20 09:00:00" || rows[1].LastUpdate != "2026-12-01 10:00:00" {
		t.Fatalf("bad times: %+v", rows[1])
	}
	all := ParsePackageDump(dump, nil)
	if len(all) != 3 {
		t.Fatalf("unfiltered dump should return 3 rows, got %d", len(all))
	}
}

func TestParsePackageListNames(t *testing.T) {
	out := "package:com.demo.a\npackage:/data/app/x/base.apk=com.demo.b\n\npackage:com.demo.c\n"
	names := ParsePackageListNames(out)
	want := []string{"com.demo.a", "com.demo.b", "com.demo.c"}
	if len(names) != len(want) {
		t.Fatalf("got %v want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("row %d: got %q want %q (all=%v)", i, names[i], want[i], names)
		}
	}
}

func TestRecentWatchedANRsWindow(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	recent := now.Add(-2 * time.Hour)
	old := now.Add(-10 * 24 * time.Hour)
	noTime := time.Time{}
	events := []ANREvent{
		{Package: "com.watched", Timestamp: &recent},
		{Package: "com.watched", Timestamp: &old},
		{Package: "com.other", Timestamp: &recent},
		{Package: "com.watched", Timestamp: nil},
		{Package: "com.watched", Timestamp: &noTime},
	}
	watch := map[string]bool{"com.watched": true}
	got := RecentWatchedANRs(events, watch, 168*time.Hour, now)
	if len(got) != 1 || got[0].Package != "com.watched" {
		t.Fatalf("want only the recent watched event, got %+v", got)
	}
}

func TestThermalStatusLabels(t *testing.T) {
	if thermalStatusLabel(6) != "shutdown" || batteryStatusLabel(5) != "full" || batteryHealthLabel(2) != "good" {
		t.Fatal("label mapping regression")
	}
}
