package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeJUnitReport(t *testing.T, path, xml string, modTime time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(xml), 0o644); err != nil {
		t.Fatal(err)
	}
	if !modTime.IsZero() {
		if err := os.Chtimes(path, modTime, modTime); err != nil {
			t.Fatal(err)
		}
	}
}

// TestScanScopedJUnitReportsSnapshot models the real run sequence: stale
// reports exist before the run and are snapshotted; the run only adds or
// refreshes reports, which are the only ones aggregated.
func TestScanScopedJUnitReportsSnapshot(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "app", "build", "test-results", "testDebugUnitTest")
	stale := filepath.Join(dir, "TEST-com.old.Stale.xml")
	writeJUnitReport(t, stale, failingJUnit, time.Now().Add(-2*time.Hour))

	// Snapshot before the stage runs: only the stale report is known.
	snapshot := SnapshotJUnitReports(dir)
	if len(snapshot) != 1 {
		t.Fatalf("snapshot should contain the stale report: %v", snapshot)
	}

	// The fake/real test task produces a fresh passing report.
	fresh := filepath.Join(dir, "TEST-com.example.FooTest.xml")
	writeJUnitReport(t, fresh, passingJUnit, time.Now())

	stats := ScanScopedJUnitReports([]string{dir}, snapshot)
	if stats.Total != 2 || stats.Passed != 1 || stats.Skipped != 1 || stats.Failed != 0 {
		t.Fatalf("only the fresh report should count: %+v", stats)
	}
	if len(stats.Reports) != 1 || stats.Reports[0] != fresh {
		t.Fatalf("reports should list only the fresh file: %v", stats.Reports)
	}

	// Re-snapshot the settled directory and scan without any changes: every
	// report is unchanged from the snapshot and must be filtered.
	settled := SnapshotJUnitReports(dir)
	empty := ScanScopedJUnitReports([]string{dir}, settled)
	if empty.Total != 0 || len(empty.Reports) != 0 {
		t.Fatalf("unchanged reports must be filtered: %+v", empty)
	}
}

// TestScanScopedJUnitReportsChangedReport covers Gradle overwriting an
// existing TEST-*.xml for the same test class during the run: the modtime
// change makes the report count even though its path was in the snapshot.
func TestScanScopedJUnitReportsChangedReport(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "testDebugUnitTest")
	report := filepath.Join(dir, "TEST-com.example.FooTest.xml")
	writeJUnitReport(t, report, passingJUnit, time.Now().Add(-time.Hour))
	snapshot := SnapshotJUnitReports(dir)

	writeJUnitReport(t, report, failingJUnit, time.Now())
	stats := ScanScopedJUnitReports([]string{dir}, snapshot)
	if stats.Total != 2 || stats.Failed != 1 || stats.Passed != 1 || len(stats.Reports) != 1 {
		t.Fatalf("refreshed report should be aggregated: %+v reports=%v", stats, stats.Reports)
	}
}

// TestScanScopedJUnitReportsExactDir verifies the scanner reads only the
// exact task directory and never recurses into sibling variant directories.
func TestScanScopedJUnitReportsExactDir(t *testing.T) {
	root := t.TempDir()
	debugDir := filepath.Join(root, "app", "build", "test-results", "testDebugUnitTest")
	releaseDir := filepath.Join(root, "app", "build", "test-results", "testReleaseUnitTest")
	writeJUnitReport(t, filepath.Join(debugDir, "TEST-com.Debug.xml"), passingJUnit, time.Now())
	writeJUnitReport(t, filepath.Join(releaseDir, "TEST-com.Release.xml"), failingJUnit, time.Now())

	stats := ScanScopedJUnitReports([]string{debugDir}, nil)
	if stats.Total != 2 || stats.Failed != 0 || len(stats.Reports) != 1 {
		t.Fatalf("debug-only scan wrong: %+v reports=%v", stats, stats.Reports)
	}
	if !strings.HasSuffix(stats.Reports[0], filepath.Join("testDebugUnitTest", "TEST-com.Debug.xml")) {
		t.Fatalf("expected debug report path, got %s", stats.Reports[0])
	}

	// Both explicit dirs (app module + root project style) aggregate together.
	stats = ScanScopedJUnitReports([]string{debugDir, releaseDir}, nil)
	if stats.Total != 4 || stats.Failed != 1 || len(stats.Reports) != 2 {
		t.Fatalf("two-dir scan wrong: %+v reports=%v", stats, stats.Reports)
	}
}

func TestAndroidTestReportDirsScope(t *testing.T) {
	project := "/tmp/proj"
	dirs := androidTestReportDirs([]string{"assemble"}, "debug", project, targetAndroid)
	if len(dirs) != 0 {
		t.Fatalf("assemble-only must yield no JUnit dirs: %v", dirs)
	}
	dirs = androidTestReportDirs([]string{"lint"}, "debug", project, targetAndroid)
	if len(dirs) != 0 {
		t.Fatalf("lint-only must yield no JUnit dirs: %v", dirs)
	}
	dirs = androidTestReportDirs([]string{"test", "assemble"}, "debug", project, targetAndroid)
	if len(dirs) != 2 {
		t.Fatalf("test+assemble debug should map to app+root debug dirs, got %v", dirs)
	}
	want := filepath.Join(project, "app", "build", "test-results", "testDebugUnitTest")
	if dirs[0] != want {
		t.Fatalf("first dir = %q want %q", dirs[0], want)
	}
	dirsRelease := androidTestReportDirs([]string{"test"}, "release", project, targetAndroid)
	if !strings.Contains(dirsRelease[0], "testReleaseUnitTest") {
		t.Fatalf("release scope wrong: %v", dirsRelease)
	}
	// A raw custom UnitTest task is used verbatim as the directory name.
	dirsCustom := androidTestReportDirs([]string{"testMyVariantUnitTest"}, "debug", project, targetAndroid)
	if !strings.Contains(dirsCustom[0], "testMyVariantUnitTest") {
		t.Fatalf("custom unit test task dir wrong: %v", dirsCustom)
	}
	// Go targets never produce Android JUnit scopes.
	if got := androidTestReportDirs([]string{"test"}, "debug", project, targetGo); len(got) != 0 {
		t.Fatalf("go target must have no android junit dirs: %v", got)
	}
}

func TestParseJUnitXMLGradleSuite(t *testing.T) {
	xml := `<?xml version="1.0" encoding="UTF-8"?>
<testsuite name="com.example.FooTest" tests="3" skipped="1" failures="1" errors="0" timestamp="2026-12-04T00:00:00">
  <testcase name="a" classname="com.example.FooTest" time="0.1"/>
  <testcase name="b" classname="com.example.FooTest" time="0.2">
    <failure message="boom">expected true</failure>
  </testcase>
  <testcase name="c" classname="com.example.FooTest" time="0.0">
    <skipped/>
  </testcase>
</testsuite>`
	stats, err := ParseJUnitXML([]byte(xml))
	if err != nil {
		t.Fatal(err)
	}
	if stats.Total != 3 || stats.Failed != 1 || stats.Errors != 0 || stats.Skipped != 1 || stats.Passed != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestParseJUnitXMLTestsuitesWrapper(t *testing.T) {
	xml := `<?xml version="1.0" encoding="UTF-8"?>
<testsuites>
  <testsuite name="A" tests="2" failures="0" errors="1" skipped="0"/>
  <testsuite name="B" tests="4" failures="2" errors="0" skipped="1"/>
</testsuites>`
	stats, err := ParseJUnitXML([]byte(xml))
	if err != nil {
		t.Fatal(err)
	}
	if stats.Total != 6 || stats.Failed != 2 || stats.Errors != 1 || stats.Skipped != 1 || stats.Passed != 2 {
		t.Fatalf("unexpected aggregated stats: %+v", stats)
	}
}

func TestParseJUnitXMLMalformed(t *testing.T) {
	if _, err := ParseJUnitXML([]byte("<testsuite><unclosed>")); err == nil {
		t.Fatal("expected XML parse error")
	}
}

func TestScanJUnitReports(t *testing.T) {
	dir := t.TempDir()
	results := filepath.Join(dir, "test-results", "testDebugUnitTest")
	if err := os.MkdirAll(results, 0o755); err != nil {
		t.Fatal(err)
	}
	good := `<?xml version="1.0"?><testsuite tests="2" failures="0" errors="0" skipped="0"/>`
	if err := os.WriteFile(filepath.Join(results, "TEST-com.Example.xml"), []byte(good), 0o644); err != nil {
		t.Fatal(err)
	}
	// Non-JUnit / non-TEST files must be ignored.
	if err := os.WriteFile(filepath.Join(results, "binary-results.bin"), []byte("xxxx"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(results, "OTHER.xml"), []byte(good), 0o644); err != nil {
		t.Fatal(err)
	}
	// A malformed report is skipped, not fatal.
	if err := os.WriteFile(filepath.Join(results, "TEST-broken.xml"), []byte("<nope"), 0o644); err != nil {
		t.Fatal(err)
	}
	stats := ScanJUnitReports(results)
	if stats.Total != 2 || stats.Passed != 2 || len(stats.Reports) != 1 {
		t.Fatalf("scan stats wrong: %+v reports=%v", stats, stats.Reports)
	}
}
