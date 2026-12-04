package build

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// TestStats is the aggregated JUnit test summary returned in BuildResult.
type TestStats struct {
	Total   int      `json:"total"`
	Passed  int      `json:"passed"`
	Failed  int      `json:"failed"`
	Skipped int      `json:"skipped"`
	Errors  int      `json:"errors,omitempty"`
	Reports []string `json:"reports,omitempty"`
}

type junitSuite struct {
	Name     string `xml:"name,attr"`
	Tests    int    `xml:"tests,attr"`
	Failures int    `xml:"failures,attr"`
	Errors   int    `xml:"errors,attr"`
	Skipped  int    `xml:"skipped,attr"`
}

// junitDocument handles both Gradle's per-class <testsuite> root and a
// wrapping <testsuites> document. Top-level attr fields populate when the
// root element itself is <testsuite>; nested Suites populate for <testsuites>.
type junitDocument struct {
	XMLName  xml.Name     `xml:""`
	Tests    int          `xml:"tests,attr"`
	Failures int          `xml:"failures,attr"`
	Errors   int          `xml:"errors,attr"`
	Skipped  int          `xml:"skipped,attr"`
	Suites   []junitSuite `xml:"testsuite"`
}

// ParseJUnitXML parses a single JUnit XML report into aggregated stats.
func ParseJUnitXML(data []byte) (*TestStats, error) {
	var doc junitDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	suites := doc.Suites
	if len(suites) == 0 && (doc.Tests > 0 || doc.Failures > 0 || doc.Errors > 0 || doc.Skipped > 0 || doc.XMLName.Local == "testsuite") {
		suites = []junitSuite{{
			Tests:    doc.Tests,
			Failures: doc.Failures,
			Errors:   doc.Errors,
			Skipped:  doc.Skipped,
		}}
	}
	return statsFromSuites(suites), nil
}

func statsFromSuites(suites []junitSuite) *TestStats {
	stats := &TestStats{}
	for _, s := range suites {
		stats.Total += s.Tests
		stats.Failed += s.Failures
		stats.Errors += s.Errors
		stats.Skipped += s.Skipped
	}
	stats.Passed = stats.Total - stats.Failed - stats.Errors - stats.Skipped
	if stats.Passed < 0 {
		stats.Passed = 0
	}
	return stats
}

// ScanJUnitReports walks the given test-results directories recursively for
// Gradle TEST-*.xml reports and aggregates them. Unreadable or malformed
// files are skipped so a stray report cannot fail an otherwise successful
// build. Build orchestration uses ScanScopedJUnitReports instead so stale or
// other-variant reports cannot leak into the current run's verdict.
func ScanJUnitReports(roots ...string) *TestStats {
	agg := &TestStats{Reports: []string{}}
	for _, root := range roots {
		if strings.TrimSpace(root) == "" {
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if !strings.HasPrefix(d.Name(), "TEST-") || !strings.HasSuffix(d.Name(), ".xml") {
				return nil
			}
			aggregateJUnitFile(agg, path)
			return nil
		})
	}
	return agg
}

// listJUnitReportFiles lists TEST-*.xml files directly inside dir (Gradle
// writes one flat directory per test task/variant, e.g.
// test-results/testDebugUnitTest/). It never descends into sibling variant
// directories.
func listJUnitReportFiles(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, "TEST-") && strings.HasSuffix(name, ".xml") {
			out = append(out, filepath.Join(dir, name))
		}
	}
	sort.Strings(out)
	return out
}

// SnapshotJUnitReports records path -> modification time for the TEST-*.xml
// reports currently sitting in the given task-specific directories. Call it
// immediately before executing build stages; post-build aggregation then
// counts only reports this run created or refreshed.
func SnapshotJUnitReports(dirs ...string) map[string]time.Time {
	snapshot := make(map[string]time.Time)
	for _, dir := range dirs {
		for _, path := range listJUnitReportFiles(dir) {
			if info, err := os.Stat(path); err == nil {
				snapshot[path] = info.ModTime()
			}
		}
	}
	return snapshot
}

// ScanScopedJUnitReports aggregates TEST-*.xml from the exact task/variant
// directories implied by this run. When snapshot is non-nil, reports whose
// path and modtime are unchanged from the pre-run snapshot are skipped, so
// leftover XML from an earlier run (or a compile failure before tests ran)
// cannot produce a false TESTS_FAILED.
func ScanScopedJUnitReports(dirs []string, snapshot map[string]time.Time) *TestStats {
	agg := &TestStats{Reports: []string{}}
	for _, dir := range dirs {
		for _, path := range listJUnitReportFiles(dir) {
			info, err := os.Stat(path)
			if err != nil {
				continue
			}
			if snapshot != nil {
				if old, ok := snapshot[path]; ok && old.Equal(info.ModTime()) {
					continue
				}
			}
			aggregateJUnitFile(agg, path)
		}
	}
	return agg
}

// aggregateJUnitFile parses one report and adds its totals to agg.
func aggregateJUnitFile(agg *TestStats, path string) {
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		return
	}
	stats, parseErr := ParseJUnitXML(data)
	if parseErr != nil {
		return
	}
	agg.Total += stats.Total
	agg.Passed += stats.Passed
	agg.Failed += stats.Failed
	agg.Skipped += stats.Skipped
	agg.Errors += stats.Errors
	agg.Reports = append(agg.Reports, path)
}
