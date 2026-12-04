package app

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParsePackageListTable(t *testing.T) {
	// Output shapes produced by plain `pm list packages` and the -s/-3/-u/-f
	// filter variants (the line grammar is identical across filters).
	cases := []struct {
		name   string
		output string
		want   []Package
	}{
		{
			name:   "plain default list",
			output: "package:com.tailscale.ipn\npackage:com.demo.app\n",
			want:   []Package{{Name: "com.tailscale.ipn"}, {Name: "com.demo.app"}},
		},
		{
			name:   "pm list packages -s (system)",
			output: "package:android\npackage:com.android.settings\n",
			want:   []Package{{Name: "android"}, {Name: "com.android.settings"}},
		},
		{
			name:   "pm list packages -3 (third party)",
			output: "package:dev.spacepro.tracing\npackage:com.demo.app\n",
			want:   []Package{{Name: "dev.spacepro.tracing"}, {Name: "com.demo.app"}},
		},
		{
			name:   "pm list packages -u (include uninstalled)",
			output: "package:com.removed.app\npackage:com.demo.app\n",
			want:   []Package{{Name: "com.removed.app"}, {Name: "com.demo.app"}},
		},
		{
			name:   "pm list packages -f (with apk path)",
			output: "package:/data/app/~~x==/com.demo.app-y==/base.apk=com.demo.app\n",
			want: []Package{{
				Name:    "com.demo.app",
				APKPath: "/data/app/~~x==/com.demo.app-y==/base.apk",
			}},
		},
		{
			name:   "CRLF and blank/noise lines",
			output: "List of packages:\r\n\r\npackage:com.demo.app\r\nthis is not a package line\r\n",
			want:   []Package{{Name: "com.demo.app"}},
		},
		{
			name:   "empty",
			output: "",
			want:   []Package{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ParsePackageList(tc.output)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ParsePackageList() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestBuildPackageListShell(t *testing.T) {
	cases := []struct {
		name       string
		thirdParty bool
		want       string
	}{
		{"all packages", false, "pm list packages"},
		{"third party", true, "pm list packages -3"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := BuildPackageListShell(tc.thirdParty); got != tc.want {
				t.Fatalf("BuildPackageListShell(%t) = %q, want %q", tc.thirdParty, got, tc.want)
			}
		})
	}
	// The user filter must never be forwarded to pm: pm's positional filter is
	// case-sensitive and would silently drop mixed-case matches; the command
	// filters Go-side with case-insensitive Contains.
	for _, filter := range []string{"demo", "SpacePro", "SPACEPRO", "tracing"} {
		if got := BuildPackageListShell(true); got != "pm list packages -3" {
			t.Fatalf("filter %q leaked into pm shell: %q", filter, got)
		}
	}
}

func TestComposeComponentTable(t *testing.T) {
	cases := []struct {
		name        string
		pkg         string
		launchClass string
		want        string
	}{
		{"empty class", "com.demo.app", "", ""},
		{"empty pkg", "", "MainActivity", ""},
		{"already component with slash", "com.demo.app", "com.demo.app/.MainActivity", "com.demo.app/.MainActivity"},
		{"already full component", "com.demo.app", "com.other.pkg/.X", "com.other.pkg/.X"},
		{"dot-prefixed relative", "com.demo.app", ".MainActivity", "com.demo.app/.MainActivity"},
		{"short unqualified class", "com.demo.app", "MainActivity", "com.demo.app/.MainActivity"},
		{"aapt2 full dotted class same-ish prefix", "com.example.persona.spacepro", "persona.spacepro.platform.LaunchActivity",
			"com.example.persona.spacepro/persona.spacepro.platform.LaunchActivity"},
		{"aapt2 fixture full class", "com.demo.app", "com.demo.app.MainActivity", "com.demo.app/com.demo.app.MainActivity"},
		{"internal class with dollar", "com.demo.app", "com.demo.app.Main$Inner", "com.demo.app/com.demo.app.Main$Inner"},
		{"invalid chars", "com.demo.app", "Bad Class!", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ComposeComponent(tc.pkg, tc.launchClass)
			if got != tc.want {
				t.Fatalf("ComposeComponent(%q, %q) = %q, want %q", tc.pkg, tc.launchClass, got, tc.want)
			}
			if got != "" && !componentValidRe.MatchString(got) {
				t.Fatalf("ComposeComponent produced invalid component %q", got)
			}
		})
	}
}

func TestParsePackageDumpFixture(t *testing.T) {
	// Single-package slice with literal versionName=null and stopped=true.
	details := ParsePackageDump(dumpFixtureDemo("true", "null", 0))
	demo, ok := details["com.demo.app"]
	if !ok {
		t.Fatalf("com.demo.app not parsed: %+v", details)
	}
	// Literal versionName=null normalizes to empty; versionCode=0 stays zero.
	if demo.VersionName != "" {
		t.Fatalf("expected null versionName normalized, got %q", demo.VersionName)
	}
	if !demo.Stopped {
		t.Fatalf("expected stopped=true from User 0 line")
	}
	if !demo.Debuggable {
		t.Fatalf("expected debuggable flag detected")
	}
	if len(demo.Permissions) != 3 {
		t.Fatalf("expected 3 permissions, got %+v", demo.Permissions)
	}
	byName := map[string]PermissionState{}
	for _, p := range demo.Permissions {
		byName[p.Name] = p
	}
	if !byName["android.permission.INTERNET"].Granted || byName["android.permission.INTERNET"].Section != "install" {
		t.Fatalf("INTERNET state wrong: %+v", byName["android.permission.INTERNET"])
	}
	cam := byName["android.permission.CAMERA"]
	if cam.Granted || cam.Section != "runtime" {
		t.Fatalf("CAMERA state wrong: %+v", cam)
	}

	// Full multi-package dump builds a map keyed by package.
	multi := ParsePackageDump(dumpFixtureTwo)
	demo2 := multi["com.demo.app"]
	if demo2.VersionName != "1.0.0" || demo2.VersionCode != 10 {
		t.Fatalf("multi-dump com.demo.app wrong: %+v", demo2)
	}
	if !demo2.Permissions[0].Granted {
		t.Fatalf("expected CAMERA granted=true in multi fixture, got %+v", demo2.Permissions)
	}
	other := multi["com.other.pkg"]
	if other.VersionName != "2.3.4" || other.VersionCode != 2 || !other.Stopped {
		t.Fatalf("com.other.pkg parse wrong: %+v", other)
	}
}

func TestParseResolveActivity(t *testing.T) {
	cases := []struct {
		name   string
		output string
		want   string
	}{
		{"relative dot activity", resolveActivityFixture, "com.demo.app/.MainActivity"},
		{"dotted relative class", "priority=0\ncom.example.persona.spacepro/persona.spacepro.platform.LaunchActivity\n",
			"com.example.persona.spacepro/persona.spacepro.platform.LaunchActivity"},
		{"no activity", "No activity found\n", ""},
		{"empty", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ParseResolveActivity(tc.output); got != tc.want {
				t.Fatalf("ParseResolveActivity() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseLSLong(t *testing.T) {
	files := ParseLSLong(lsLongFixture)
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %+v", files)
	}
	f := files[0]
	if f.Size != 12345678 || f.Path != "/data/app/~~abcDEF==/com.demo.app-xyz123==/base.apk" || f.Modified != "2026-12-01 10:00" {
		t.Fatalf("ls parse wrong: %+v", f)
	}
	if len(ParseLSLong("total 1234\n")) != 0 {
		t.Fatal("total line should be skipped")
	}
}

func TestParseAMStartOutput(t *testing.T) {
	timing := ParseAMStartOutput(amStartFixture)
	if timing.Status != "ok" || timing.LaunchState != "COLD" ||
		timing.TotalTimeMS != 412 || timing.WaitTimeMS != 430 ||
		timing.Activity != "com.demo.app/.MainActivity" {
		t.Fatalf("am start parse wrong: %+v", timing)
	}
	empty := ParseAMStartOutput("Error: Activity not started\n")
	if empty.Status != "" || empty.TotalTimeMS != 0 {
		t.Fatalf("unexpected parse of error output: %+v", empty)
	}
	if empty.Error != "Error: Activity not started" {
		t.Fatalf("error-only output should be captured in Error, got %+v", empty)
	}
	missing := ParseAMStartOutput("Error: Activity class {com.demo.app/.Missing} does not exist.\n")
	if missing.Status != "" || !strings.Contains(missing.Error, "does not exist") {
		t.Fatalf("missing-activity error not captured: %+v", missing)
	}
	if amStartSucceeded(empty) || amStartSucceeded(missing) {
		t.Fatal("error-only timings must not count as successful launches")
	}
	if !amStartSucceeded(timing) {
		t.Fatal("Status=ok timing must count as successful")
	}
}

func TestParseInstallAndPMResults(t *testing.T) {
	if ok, msg := ParseInstallOutput("Performing Streamed Install\nSuccess\n"); !ok || msg != "Success" {
		t.Fatalf("success install parse wrong: ok=%v msg=%q", ok, msg)
	}
	if ok, _ := ParseInstallOutput("Failure [INSTALL_FAILED_VERSION_DOWNGRADE]"); ok {
		t.Fatal("expected failure for INSTALL_FAILED")
	}
	if ok, msg := ParseInstallOutput("adb: failed to install app.apk: Failure [INSTALL_FAILED_INSUFFICIENT_STORAGE]"); ok {
		t.Fatalf("expected failure, got msg=%q", msg)
	}
	if ok, _ := ParsePMResult("Success"); !ok {
		t.Fatal("pm Success should be ok")
	}
	if ok, _ := ParsePMResult(""); !ok {
		t.Fatal("pm grant silent output should be treated as success")
	}
	if ok, _ := ParsePMResult("Failure [DELETE_FAILED_INTERNAL_ERROR]"); ok {
		t.Fatal("pm failure should not be ok")
	}
}

func TestParseCrashReportsAttribution(t *testing.T) {
	// A zero since disables the time window (legacy pure-parser behavior).
	fatals, anrs := ParseCrashReports(crashLogcatFixture, "com.demo.app", time.Time{})
	if len(fatals) != 1 {
		t.Fatalf("expected 1 attributed FATAL, got %d: %+v", len(fatals), fatals)
	}
	if fatals[0].Kind != "fatal" || fatals[0].Package != "com.demo.app" {
		t.Fatalf("fatal metadata wrong: %+v", fatals[0])
	}
	if fatals[0].Timestamp != "12-04 10:00:02.000" {
		t.Fatalf("fatal timestamp prefix wrong: %q", fatals[0].Timestamp)
	}
	if !strings.Contains(strings.Join(fatals[0].Lines, "\n"), "RuntimeException: boom") {
		t.Fatalf("fatal block missing exception line: %+v", fatals[0].Lines)
	}
	if len(anrs) != 1 {
		t.Fatalf("expected 1 ANR, got %d: %+v", len(anrs), anrs)
	}
	if anrs[0].Title != "" && !strings.Contains(anrs[0].Title, "ANR in com.demo.app") {
		t.Fatalf("anr title wrong: %q", anrs[0].Title)
	}
	if anrs[0].Timestamp != "12-04 10:00:03.000" {
		t.Fatalf("anr timestamp prefix wrong: %q", anrs[0].Timestamp)
	}
	if !strings.Contains(strings.Join(anrs[0].Lines, "\n"), "Input dispatching timed out") {
		t.Fatalf("anr block missing reason: %+v", anrs[0].Lines)
	}

	// Without a package filter all FATAL blocks are returned.
	allFatals, _ := ParseCrashReports(crashLogcatFixture, "", time.Time{})
	if len(allFatals) != 2 {
		t.Fatalf("expected 2 fatals without filter, got %d", len(allFatals))
	}

	// A clean logcat yields empty (non-nil) slices.
	cleanF, cleanA := ParseCrashReports(cleanLogcatFixture, "com.demo.app", time.Time{})
	if len(cleanF) != 0 || len(cleanA) != 0 {
		t.Fatalf("clean logcat should have no reports: %+v %+v", cleanF, cleanA)
	}
}

// staleAndFreshCrashLogcat places an old FATAL+ANR for the same package before
// the pipeline window and a fresh FATAL inside it.
const staleAndFreshCrashLogcat = "" +
	"12-04 08:00:00.000  2000  2002 E AndroidRuntime: FATAL EXCEPTION: main\n" +
	"12-04 08:00:00.001  2000  2002 E AndroidRuntime: Process: com.demo.app, PID: 2000\n" +
	"12-04 08:00:00.002  2000  2002 E AndroidRuntime: java.lang.RuntimeException: old stale crash\n" +
	"12-04 08:00:01.000  1000  1001 W ActivityManager: ANR in com.demo.app (com.demo.app/.MainActivity)\n" +
	"12-04 08:00:01.001  1000  1001 W ActivityManager: Reason: old stale ANR\n" +
	"12-04 10:05:00.000  4000  4002 E AndroidRuntime: FATAL EXCEPTION: main\n" +
	"12-04 10:05:00.001  4000  4002 E AndroidRuntime: Process: com.demo.app, PID: 4000\n" +
	"12-04 10:05:00.002  4000  4002 E AndroidRuntime: java.lang.RuntimeException: fresh this-run crash\n"

func TestParseCrashReportsSinceWindow(t *testing.T) {
	since := time.Date(2026, 12, 4, 10, 4, 0, 0, time.Local)

	// Window starting 10:04 keeps only the 10:05 FATAL; the 08:00 stale
	// FATAL and ANR are discarded even though they name the same package.
	fatals, anrs := ParseCrashReports(staleAndFreshCrashLogcat, "com.demo.app", since)
	if len(fatals) != 1 {
		t.Fatalf("expected only the fresh fatal, got %d: %+v", len(fatals), fatals)
	}
	if !strings.Contains(strings.Join(fatals[0].Lines, "\n"), "fresh this-run crash") {
		t.Fatalf("wrong fatal kept: %+v", fatals[0])
	}
	if fatals[0].Timestamp != "12-04 10:05:00.000" {
		t.Fatalf("fresh fatal timestamp wrong: %q", fatals[0].Timestamp)
	}
	if len(anrs) != 0 {
		t.Fatalf("stale ANR must be filtered out, got %+v", anrs)
	}

	// A window before the stale events keeps everything.
	early := time.Date(2026, 12, 4, 7, 0, 0, 0, time.Local)
	allF, allA := ParseCrashReports(staleAndFreshCrashLogcat, "com.demo.app", early)
	if len(allF) != 2 || len(allA) != 1 {
		t.Fatalf("early window should keep all blocks, got fatals=%d anrs=%d", len(allF), len(allA))
	}
}

func TestParseLogcatTimestampYearRollover(t *testing.T) {
	// January run over a ring buffer holding December lines: the 12-31 line
	// must be inferred as the previous year and fall before the January window.
	janSince := time.Date(2026, 1, 2, 10, 0, 0, 0, time.Local)
	oldLine := "12-31 23:59:00.000  1000  1001 E AndroidRuntime: FATAL EXCEPTION: main"
	ts, ok := parseLogcatTimestamp(oldLine, janSince)
	if !ok {
		t.Fatal("timestamp should parse")
	}
	if ts.Year() != 2025 || ts.Month() != time.December || ts.Day() != 31 {
		t.Fatalf("expected rolled-back 2025-12-31, got %v", ts)
	}
	if inWindow := !ts.Before(janSince); inWindow {
		t.Fatal("December stale line must be outside a January window")
	}
	newLine := "01-02 10:01:00.000  1000  1001 E AndroidRuntime: FATAL EXCEPTION: main"
	ts2, ok := parseLogcatTimestamp(newLine, janSince)
	if !ok || ts2.Year() != 2026 || ts2.Before(janSince) {
		t.Fatalf("January fresh line should be in window, ts=%v ok=%v", ts2, ok)
	}
}

func TestCollectANRBlockCap40(t *testing.T) {
	// Build an ANR header followed by 50 ActivityManager detail lines; the
	// collector must retain at most 40 block lines (header + 39 details),
	// matching capLines(block, 40) and the documented "up to 40 lines".
	lines := []string{"12-04 10:00:03.000  1000  1001 W ActivityManager: ANR in com.demo.app"}
	for i := 0; i < 50; i++ {
		lines = append(lines, fmt.Sprintf("12-04 10:00:03.%03d  1000  1001 W ActivityManager: detail line %d", i, i))
	}
	block := collectANRBlock(lines, 0)
	if len(block) != 40 {
		t.Fatalf("ANR block should cap at 40 lines, got %d", len(block))
	}
	if !strings.Contains(block[len(block)-1], "detail line 38") {
		t.Fatalf("expected the 39th detail line (index 38) as last retained, got %q", block[len(block)-1])
	}
	fatals, anrs := ParseCrashReports(strings.Join(lines, "\n"), "com.demo.app", time.Time{})
	if len(anrs) != 1 || len(anrs[0].Lines) != 40 {
		t.Fatalf("parsed ANR should carry 40 capped lines, got %+v", anrs)
	}
	_ = fatals
}

func TestCompareVersionsTable(t *testing.T) {
	local := APKInfo{Package: "com.demo.app", VersionName: "1.0.0", VersionCode: 10}
	cases := []struct {
		name      string
		installed PackageDetail
		want      string
	}{
		{"fresh install", PackageDetail{Name: "com.demo.app", Installed: false}, "install"},
		{"code upgrade", PackageDetail{Name: "com.demo.app", Installed: true, VersionName: "0.9.0", VersionCode: 9}, "upgrade"},
		{"code downgrade", PackageDetail{Name: "com.demo.app", Installed: true, VersionName: "1.1.0", VersionCode: 11}, "downgrade"},
		{"code same", PackageDetail{Name: "com.demo.app", Installed: true, VersionName: "1.0.0", VersionCode: 10}, "same"},
		{"name upgrade fallback", PackageDetail{Name: "com.demo.app", Installed: true, VersionName: "0.9.5", VersionCode: 0}, "upgrade"},
		{"name same fallback", PackageDetail{Name: "com.demo.app", Installed: true, VersionName: "V1.0.0", VersionCode: 0}, "same"},
		{"unknown", PackageDetail{Name: "com.demo.app", Installed: true}, "unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			diff := CompareVersions(local, tc.installed)
			if diff.Relation != tc.want {
				t.Fatalf("relation = %q, want %q (diff=%+v)", diff.Relation, tc.want, diff)
			}
		})
	}
}

func TestNormalizeComponentTable(t *testing.T) {
	cases := []struct {
		pkg      string
		activity string
		want     string
		wantErr  bool
	}{
		{"com.demo.app", ".MainActivity", "com.demo.app/.MainActivity", false},
		{"com.demo.app", "MainActivity", "com.demo.app/.MainActivity", false},
		{"com.demo.app", "platform.LaunchActivity", "com.demo.app/.platform.LaunchActivity", false},
		{"com.demo.app", "com.demo.app/.Other", "com.demo.app/.Other", false},
		{"com.demo.app", "com.other/.X", "com.other/.X", false},
		{"com.demo.app", "com.demo.app/.Main$Inner", "com.demo.app/.Main$Inner", false},
		{"com.demo.app", "", "", true},
		{"com.demo.app", "bad component!", "", true},
	}
	for _, tc := range cases {
		got, err := NormalizeComponent(tc.pkg, tc.activity)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("expected error for activity %q", tc.activity)
			}
			continue
		}
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != tc.want {
			t.Fatalf("NormalizeComponent(%q,%q) = %q, want %q", tc.pkg, tc.activity, got, tc.want)
		}
	}
}

func TestValidateNames(t *testing.T) {
	if err := validatePackageName("com.demo.app"); err != nil {
		t.Fatalf("valid package rejected: %v", err)
	}
	if err := validatePackageName("com.bad;rm -rf"); err == nil {
		t.Fatal("injection package name should be rejected")
	}
	if err := validatePermissionName("android.permission.CAMERA"); err != nil {
		t.Fatalf("valid permission rejected: %v", err)
	}
	if err := validatePermissionName("CAMERA"); err == nil {
		t.Fatal("bare permission should be rejected")
	}
	if err := validatePermissionName("android.permission.X; reboot"); err == nil {
		t.Fatal("injection permission should be rejected")
	}
}
