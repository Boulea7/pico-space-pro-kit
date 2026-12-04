// Package docssearch provides offline full-text search over the Markdown
// corpus embedded in the spacepro binary (repository docs/ and skills/).
package docssearch

import (
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	spaceprokit "github.com/Boulea7/pico-space-pro-kit"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const (
	// ScopeAll searches both docs/ and skills/ Markdown.
	ScopeAll = "all"
	// ScopeDocs restricts hits to docs/*.md.
	ScopeDocs = "docs"
	// ScopeSkills restricts hits to skills/*/SKILL.md.
	ScopeSkills = "skills"

	// DefaultLimit is the default maximum number of returned hits.
	DefaultLimit = 20
	// MaxLimit caps the requested limit to keep output bounded.
	MaxLimit = 200
)

// Hit is one matching line in a Markdown document.
type Hit struct {
	Path      string `json:"path"`
	TitlePath string `json:"title_path,omitempty"`
	Line      int    `json:"line"`
	Snippet   string `json:"snippet"`
	Score     int    `json:"score"`
}

// Result is the structured payload of `spacepro docs search`.
type Result struct {
	Query        string `json:"query"`
	Scope        string `json:"scope"`
	Limit        int    `json:"limit"`
	TotalMatches int    `json:"total_matches"`
	ScannedFiles int    `json:"scanned_files"`
	MatchedFiles int    `json:"matched_files"`
	Hits         []Hit  `json:"hits"`
}

// DocFile is one Markdown document with its slash-separated repository path.
type DocFile struct {
	Path    string
	Content []byte
}

// Source supplies the Markdown corpus. FSSource is the production implementation;
// tests may supply an in-memory source.
type Source interface {
	MarkdownFiles() ([]DocFile, error)
}

// FSSource reads Markdown files from an fs.FS (typically the go:embed FS).
type FSSource struct {
	FS fs.FS
}

// MarkdownFiles walks the FS and returns every *.md file in sorted path order.
func (s FSSource) MarkdownFiles() ([]DocFile, error) {
	if s.FS == nil {
		return nil, fmt.Errorf("docs source FS is nil")
	}
	var files []DocFile
	err := fs.WalkDir(s.FS, ".", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(p), ".md") {
			return nil
		}
		data, readErr := fs.ReadFile(s.FS, p)
		if readErr != nil {
			return readErr
		}
		files = append(files, DocFile{Path: path.Clean(p), Content: data})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

// DefaultSource returns the embedded repository Markdown corpus.
func DefaultSource() Source {
	return FSSource{FS: spaceprokit.DocsMarkdownFS}
}

// Options controls a search.
type Options struct {
	Limit int
	Scope string
}

type heading struct {
	level int
	title string
}

var (
	headingRe = regexp.MustCompile(`^(#{1,6})[ \t]+(.+?)[ \t#]*$`)
	fenceRe   = regexp.MustCompile(`^\s*(` + "`" + `{3,}|~{3,})`)
)

// Search runs a case-insensitive AND search over the query terms. Every term
// must appear on a line; phrase and heading matches rank higher.
func Search(src Source, query string, opts Options) (*Result, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, cli.ValidationError("DOCS_QUERY_EMPTY", "Provide a non-empty search query.")
	}
	scope := strings.ToLower(strings.TrimSpace(opts.Scope))
	if scope == "" {
		scope = ScopeAll
	}
	if scope != ScopeAll && scope != ScopeDocs && scope != ScopeSkills {
		return nil, cli.ValidationError("DOCS_SCOPE_INVALID",
			fmt.Sprintf("Invalid --scope %q (expected all | docs | skills).", opts.Scope))
	}
	limit := opts.Limit
	if limit <= 0 {
		return nil, cli.ValidationError("DOCS_LIMIT_INVALID", "--limit must be a positive integer.")
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}

	files, err := src.MarkdownFiles()
	if err != nil {
		return nil, cli.RuntimeError("DOCS_INDEX_READ_FAILED", "Failed to read the Markdown corpus: "+err.Error(), err)
	}

	terms := strings.Fields(strings.ToLower(q))
	phrase := strings.ToLower(q)
	res := &Result{Query: q, Scope: scope, Limit: limit, Hits: []Hit{}}
	matchedFiles := map[string]bool{}
	var allHits []Hit

	for _, f := range files {
		if !scopeMatches(scope, f.Path) {
			continue
		}
		res.ScannedFiles++
		hits := searchFile(f, terms, phrase)
		if len(hits) > 0 {
			matchedFiles[f.Path] = true
			allHits = append(allHits, hits...)
		}
	}

	res.MatchedFiles = len(matchedFiles)
	res.TotalMatches = len(allHits)
	sort.SliceStable(allHits, func(i, j int) bool {
		if allHits[i].Score != allHits[j].Score {
			return allHits[i].Score > allHits[j].Score
		}
		if allHits[i].Path != allHits[j].Path {
			return allHits[i].Path < allHits[j].Path
		}
		return allHits[i].Line < allHits[j].Line
	})
	if len(allHits) > limit {
		allHits = allHits[:limit]
	}
	if allHits == nil {
		allHits = []Hit{}
	}
	res.Hits = allHits
	return res, nil
}

func scopeMatches(scope, filePath string) bool {
	switch scope {
	case ScopeDocs:
		return strings.HasPrefix(filePath, "docs/")
	case ScopeSkills:
		return strings.HasPrefix(filePath, "skills/")
	default:
		return true
	}
}

func searchFile(f DocFile, terms []string, phrase string) []Hit {
	lines := strings.Split(strings.ReplaceAll(string(f.Content), "\r\n", "\n"), "\n")
	var stack []heading
	inFence := false
	fenceMarker := ""
	var hits []Hit

	for i, raw := range lines {
		lineNo := i + 1
		line := strings.TrimRight(raw, "\r")

		if m := fenceRe.FindStringSubmatch(line); m != nil {
			marker := string(m[1][0])
			if !inFence {
				inFence = true
				fenceMarker = marker
			} else if marker == fenceMarker {
				inFence = false
				fenceMarker = ""
			}
		}

		isHeading := false
		if !inFence {
			if m := headingRe.FindStringSubmatch(line); m != nil {
				isHeading = true
				level := len(m[1])
				title := strings.TrimSpace(m[2])
				for len(stack) > 0 && stack[len(stack)-1].level >= level {
					stack = stack[:len(stack)-1]
				}
				stack = append(stack, heading{level: level, title: title})
			}
		}

		low := strings.ToLower(line)
		score := 0
		matchedAll := true
		for _, term := range terms {
			count := strings.Count(low, term)
			if count == 0 {
				matchedAll = false
				break
			}
			score += count * 2
		}
		if !matchedAll {
			continue
		}
		if strings.Contains(low, phrase) {
			score += 10
		}
		if isHeading {
			score += 8
		}
		titlePath := headingPath(stack)
		titleLow := strings.ToLower(titlePath)
		for _, term := range terms {
			if strings.Contains(titleLow, term) {
				score++
			}
		}

		hits = append(hits, Hit{
			Path:      f.Path,
			TitlePath: titlePath,
			Line:      lineNo,
			Snippet:   snippet(line, terms),
			Score:     score,
		})
	}
	return hits
}

func headingPath(stack []heading) string {
	parts := make([]string, 0, len(stack))
	for _, h := range stack {
		parts = append(parts, h.title)
	}
	return strings.Join(parts, " > ")
}

// snippet returns the trimmed matching line, windowed around the earliest term
// occurrence when the line is very long.
func snippet(line string, terms []string) string {
	trimmed := strings.TrimSpace(line)
	runes := []rune(trimmed)
	const maxRunes = 220
	if len(runes) <= maxRunes {
		return trimmed
	}
	low := strings.ToLower(trimmed)
	firstByte := len(trimmed)
	for _, term := range terms {
		if idx := strings.Index(low, strings.ToLower(term)); idx >= 0 && idx < firstByte {
			firstByte = idx
		}
	}
	firstRune := utf8.RuneCountInString(trimmed[:firstByte])
	start := firstRune - 90
	if start < 0 {
		start = 0
	}
	end := start + maxRunes
	if end > len(runes) {
		end = len(runes)
		start = end - maxRunes
		if start < 0 {
			start = 0
		}
	}
	var b strings.Builder
	if start > 0 {
		b.WriteString("…")
	}
	b.WriteString(string(runes[start:end]))
	if end < len(runes) {
		b.WriteString("…")
	}
	return b.String()
}

// RenderHuman prints the search report for human TTY output.
func (r *Result) RenderHuman(w io.Writer, color bool) {
	cli.PrintHeader(w, fmt.Sprintf("Docs search: %q", r.Query), color)
	fmt.Fprintf(w, "%d matching line(s) across %d/%d scanned Markdown file(s)",
		r.TotalMatches, r.MatchedFiles, r.ScannedFiles)
	if r.TotalMatches > len(r.Hits) {
		fmt.Fprintf(w, " — showing %d (raise --limit for more)", len(r.Hits))
	}
	fmt.Fprintln(w)
	for _, h := range r.Hits {
		location := fmt.Sprintf("%s:%d", h.Path, h.Line)
		if color {
			fmt.Fprintf(w, "\x1b[1;36m%s\x1b[0m", location)
		} else {
			fmt.Fprint(w, location)
		}
		if h.TitlePath != "" {
			fmt.Fprintf(w, "  %s", h.TitlePath)
		}
		fmt.Fprintln(w)
		fmt.Fprintf(w, "  %s\n", h.Snippet)
	}
	if len(r.Hits) == 0 {
		cli.PrintHint(w, "No matches. Try fewer or different terms, or browse docs/ and skills/ directly.", color)
	}
}
