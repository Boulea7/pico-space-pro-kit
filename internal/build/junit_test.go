package build

import (
	"os"
	"path/filepath"
	"testing"
)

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
