package build

import (
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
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

// ScanJUnitReports walks the given test-results directories for Gradle
// TEST-*.xml reports and aggregates them. Unreadable or malformed files are
// skipped so a stray report cannot fail an otherwise successful build.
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
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return nil
			}
			stats, parseErr := ParseJUnitXML(data)
			if parseErr != nil {
				return nil
			}
			agg.Total += stats.Total
			agg.Passed += stats.Passed
			agg.Failed += stats.Failed
			agg.Skipped += stats.Skipped
			agg.Errors += stats.Errors
			agg.Reports = append(agg.Reports, path)
			return nil
		})
	}
	return agg
}

// readFileTail returns the last maxBytes of a file as a string (best effort).
func readFileTail(path string, maxBytes int64) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return ""
	}
	size := info.Size()
	start := int64(0)
	if size > maxBytes {
		start = size - maxBytes
	}
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return ""
	}
	buf := make([]byte, maxBytes)
	n, _ := f.Read(buf)
	return string(buf[:n])
}
