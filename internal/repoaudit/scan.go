package repoaudit

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SkipDirs are directory base names never walked by the filesystem audit.
// .git holds object databases (binary + packed refs), node_modules/build are
// generated trees; the spec mandates exactly these three exclusions.
var SkipDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"build":        true,
}

// maxLineBytes caps a single scanned line (scanner buffer); source/config lines
// are far smaller, but the cap keeps a pathological minified file bounded.
const maxLineBytes = 16 * 1024 * 1024

// binarySniffSize is the leading byte window used for the NUL binary check,
// matching grep -I's binary detection window convention.
const binarySniffSize = 512

// Finding is one redacted leak location. Snippet is always masked; raw matched
// text is never retained.
type Finding struct {
	File            string `json:"file"`
	Line            int    `json:"line"`
	RuleID          string `json:"rule"`
	Severity        string `json:"severity"`
	Description     string `json:"description,omitempty"`
	RedactedSnippet string `json:"redacted_snippet"`
}

// Summary aggregates findings by severity and rule.
type Summary struct {
	Total  int            `json:"total"`
	High   int            `json:"high"`
	Medium int            `json:"medium"`
	Low    int            `json:"low"`
	ByRule map[string]int `json:"by_rule,omitempty"`
}

// Report is the structured `repo audit` payload.
type Report struct {
	Root         string    `json:"root"`
	Scope        string    `json:"scope"` // worktree | staged
	ScannedFiles int       `json:"scanned_files"`
	SkippedFiles int       `json:"skipped_files,omitempty"`
	Hits         []Finding `json:"hits"`
	Summary      Summary   `json:"summary"`
	Allowlist    []string  `json:"allowlist,omitempty"`
}

// Options configures a filesystem scan.
type Options struct {
	Root      string
	Scope     string
	Allowlist []string // glob patterns (repo-relative, or basename)
	Rules     []Rule   // defaults to DefaultRules()
}

// NewReport initializes an empty report with the given root/scope.
func NewReport(root, scope string, allowlist []string) *Report {
	if scope == "" {
		scope = "worktree"
	}
	return &Report{
		Root:      root,
		Scope:     scope,
		Hits:      []Finding{},
		Allowlist: append([]string(nil), allowlist...),
		Summary:   Summary{ByRule: map[string]int{}},
	}
}

// AddFinding appends a finding and updates the summary counters.
func (r *Report) AddFinding(f Finding) {
	r.Hits = append(r.Hits, f)
	r.Summary.Total++
	switch Severity(f.Severity) {
	case SeverityHigh:
		r.Summary.High++
	case SeverityMedium:
		r.Summary.Medium++
	default:
		r.Summary.Low++
	}
	if r.Summary.ByRule == nil {
		r.Summary.ByRule = map[string]int{}
	}
	r.Summary.ByRule[f.RuleID]++
}

// Finalize sorts hits deterministically (file, line, rule) so output is stable.
func (r *Report) Finalize() {
	sort.SliceStable(r.Hits, func(i, j int) bool {
		if r.Hits[i].File != r.Hits[j].File {
			return r.Hits[i].File < r.Hits[j].File
		}
		if r.Hits[i].Line != r.Hits[j].Line {
			return r.Hits[i].Line < r.Hits[j].Line
		}
		return r.Hits[i].RuleID < r.Hits[j].RuleID
	})
}

// LoadAllowlist reads an allowlist file: one glob pattern per line, blank lines
// and lines starting with '#' are ignored.
func LoadAllowlist(path string) ([]string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open allowlist %q: %w", path, err)
	}
	defer f.Close()

	var patterns []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), maxLineBytes)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, line)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read allowlist %q: %w", path, err)
	}
	return patterns, nil
}

// Allowlisted reports whether rel (slash-separated, relative to scan root)
// matches any allowlist glob. Patterns without a slash also match the base
// file name.
func Allowlisted(rel string, patterns []string) bool {
	rel = filepath.ToSlash(rel)
	base := filepath.Base(rel)
	for _, pat := range patterns {
		ok, err := filepath.Match(pat, rel)
		if err == nil && ok {
			return true
		}
		if !strings.Contains(pat, "/") {
			if okBase, err := filepath.Match(pat, base); err == nil && okBase {
				return true
			}
		}
	}
	return false
}

// ScanDir walks root and scans every regular text file not excluded by SkipDirs
// or the allowlist. Binary files (NUL in the first block) are skipped.
func ScanDir(root string, opts Options) (*Report, error) {
	rules := opts.Rules
	if len(rules) == 0 {
		rules = DefaultRules()
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve audit root %q: %w", root, err)
	}
	// Resolve a symlinked root itself (e.g. /tmp -> /private/tmp on macOS);
	// intermediate symlinks are already followed by path resolution.
	if resolved, evalErr := filepath.EvalSymlinks(absRoot); evalErr == nil {
		absRoot = resolved
	}
	report := NewReport(absRoot, opts.Scope, opts.Allowlist)

	walkErr := filepath.WalkDir(absRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			// A single unreadable entry must not abort the whole gate; count it
			// as skipped and continue.
			report.SkippedFiles++
			return nil
		}
		if d.IsDir() {
			if SkipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		// A git worktree stores a `.git` *file* pointer (gitdir: ...); skip it
		// just like the `.git` directory in a normal checkout.
		if d.Name() == ".git" {
			return nil
		}
		if !d.Type().IsRegular() {
			return nil // symlinks, devices, sockets: never follow
		}
		rel, relErr := filepath.Rel(absRoot, path)
		if relErr != nil {
			rel = d.Name()
		}
		rel = filepath.ToSlash(rel)
		if Allowlisted(rel, opts.Allowlist) {
			return nil
		}

		hits, scanned, skipped := scanFile(rel, path, rules)
		if skipped {
			report.SkippedFiles++
			return nil
		}
		if scanned {
			report.ScannedFiles++
		}
		for _, h := range hits {
			report.AddFinding(h)
		}
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}
	report.Finalize()
	return report, nil
}

// scanFile sniffs binary content and scans one regular file. The returned
// skipped flag covers unreadable/binary files (mirrors grep -I).
func scanFile(rel, path string, rules []Rule) (hits []Finding, scanned bool, skipped bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false, true
	}
	defer f.Close()

	isBinary, err := looksBinary(f)
	if err != nil || isBinary {
		return nil, false, true
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, false, true
	}
	hits, scanned, err = ScanReader(rel, f, rules)
	if err != nil {
		return nil, false, true
	}
	return hits, scanned, false
}

// looksBinary sniffs the first 512 bytes for a NUL byte (grep -I equivalent).
func looksBinary(r io.Reader) (bool, error) {
	buf := make([]byte, binarySniffSize)
	n, err := io.ReadFull(r, buf)
	if err == io.EOF || err == io.ErrUnexpectedEOF {
		return bytes.IndexByte(buf[:n], 0) >= 0, nil
	}
	if err != nil {
		return false, err
	}
	return bytes.IndexByte(buf, 0) >= 0, nil
}

// ScanContent sniffs the leading bytes for NUL (binary, grep -I semantics) and
// scans the text content with the line rules. It is the reader-based entry
// point for git staged blobs, which have no worktree path to open. The sniffed
// prefix is replayed so the first lines are scanned exactly once. It returns
// skippedBinary=true when the content is binary and no rules are evaluated.
func ScanContent(fileLabel string, r io.Reader, rules []Rule) (hits []Finding, scanned bool, skippedBinary bool, err error) {
	if len(rules) == 0 {
		rules = DefaultRules()
	}
	sniff := make([]byte, binarySniffSize)
	n, readErr := io.ReadFull(r, sniff)
	if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
		return nil, false, false, readErr
	}
	prefix := sniff[:n]
	if bytes.IndexByte(prefix, 0) >= 0 {
		return nil, false, true, nil
	}
	hits, scanned, err = ScanReader(fileLabel, io.MultiReader(bytes.NewReader(prefix), r), rules)
	return hits, scanned, false, err
}

// ScanReader scans line by line. fileLabel is recorded verbatim on findings
// (callers pass a repo-relative path). It returns the findings and whether at
// least one line was scanned.
func ScanReader(fileLabel string, r io.Reader, rules []Rule) ([]Finding, bool, error) {
	if len(rules) == 0 {
		rules = DefaultRules()
	}
	var hits []Finding
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), maxLineBytes)
	lineNo := 0
	scanned := false
	for sc.Scan() {
		lineNo++
		scanned = true
		line := sc.Text()
		for _, rule := range rules {
			if !rule.Re.MatchString(line) {
				continue
			}
			hits = append(hits, Finding{
				File:            fileLabel,
				Line:            lineNo,
				RuleID:          rule.ID,
				Severity:        string(rule.Severity),
				Description:     rule.Description,
				RedactedSnippet: RedactLine(line),
			})
		}
	}
	if err := sc.Err(); err != nil {
		return hits, scanned, err
	}
	return hits, scanned, nil
}
