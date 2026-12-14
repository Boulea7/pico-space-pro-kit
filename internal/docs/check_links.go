// Package docs implements documentation maintenance commands: Markdown link,
// anchor and code-fence verification that mirrors the CI Python gate in
// .github/workflows/ci.yml while adding GitHub-style anchor checks.
package docs

import (
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// LinkIssue describes one broken or unverifiable Markdown reference.
type LinkIssue struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Target string `json:"target"`
	Reason string `json:"reason"`
}

// FenceIssue describes an unbalanced code fence.
type FenceIssue struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Reason string `json:"reason"`
}

// CheckLinksResult is the structured report for `spacepro docs check-links`.
type CheckLinksResult struct {
	Root           string       `json:"root"`
	FilesChecked   int          `json:"files_checked"`
	LinksChecked   int          `json:"links_checked"`
	AnchorsChecked int          `json:"anchors_checked,omitempty"`
	CheckAnchors   bool         `json:"check_anchors"`
	Broken         []LinkIssue  `json:"broken"`
	MissingAnchors []LinkIssue  `json:"missing_anchors"`
	FenceIssues    []FenceIssue `json:"fence_issues"`
	OK             bool         `json:"ok"`
}

var (
	// linkRe matches inline Markdown links and the link part of images
	// (![alt](target) is matched starting at "[alt](target)").
	linkRe = regexp.MustCompile(`\[([^\]]*)\]\(([^)]+)\)`)
	// fenceRe matches opening/closing code fences (backticks or tildes, 3+).
	fenceRe = regexp.MustCompile("^(\\s*)(`{3,}|~{3,})(.*)$")
	// inlineCodeRe strips inline code spans so code examples are not parsed as links.
	inlineCodeRe = regexp.MustCompile("`[^`]*`")
	// headingRe captures ATX heading text (leading 0-3 spaces, 1-6 hashes).
	headingRe    = regexp.MustCompile(`^\s{0,3}#{1,6}(?:[ \t]+(.+?))?[ \t]*#*[ \t]*$`)
	idAttrRe     = regexp.MustCompile(`\bid\s*=\s*"([^"]+)"`)
	nameAttrRe   = regexp.MustCompile(`\bname\s*=\s*"([^"]+)"`)
	lineRefRe    = regexp.MustCompile(`^(.*):(\d+)$`)
	lineAnchorRe = regexp.MustCompile(`^L(\d+)$`)
)

// RegisterDocsCommands registers the `spacepro docs` group on root.
func RegisterDocsCommands(root *cobra.Command, app *cli.App) {
	docsCmd := docsGroup(root)
	docsCmd.AddCommand(newCheckLinksCmd(app))
}

// docsGroup returns the shared `spacepro docs` group, creating it on first use.
// Several packages attach leaves to this group, so registration must not add a
// second top-level `docs` command.
func docsGroup(root *cobra.Command) *cobra.Command {
	for _, c := range root.Commands() {
		if c.Name() == "docs" {
			return c
		}
	}
	g := cli.NewGroupCommand("docs", "Documentation tools: offline search and Markdown checks", "Documentation tools for people and agents: offline full-text search over the bundled docs/ and skills/ Markdown, and read-only Markdown link, anchor and code-fence checks.")
	root.AddCommand(g)
	return g
}

func newCheckLinksCmd(app *cli.App) *cobra.Command {
	var (
		rootDir      string
		checkAnchors bool
	)
	cmd := &cobra.Command{
		Use:     "check-links [path...]",
		Short:   "Check Markdown relative links, heading anchors, and code-fence pairing",
		Example: "  spacepro docs check-links --json\n  spacepro docs check-links README.md docs/QA_GALLERY.md --check-anchors",
		Args:    cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			rootAbs, err := filepath.Abs(rootDir)
			if err != nil {
				return cli.ValidationError("DOCS_ROOT_INVALID", fmt.Sprintf("Invalid --root %q: %v", rootDir, err))
			}
			files, err := resolveMarkdownTargets(args, rootAbs)
			if err != nil {
				return err
			}

			res := &CheckLinksResult{
				Root:           rootAbs,
				CheckAnchors:   checkAnchors,
				Broken:         []LinkIssue{},
				MissingAnchors: []LinkIssue{},
				FenceIssues:    []FenceIssue{},
			}
			anchorCache := map[string]map[string]bool{}

			for _, file := range files {
				broken, missingAnchors, fences, links, anchors, scanErr := scanMarkdownFile(file, checkAnchors, anchorCache)
				if scanErr != nil {
					return cli.RuntimeError("DOCS_READ_FAILED", fmt.Sprintf("Cannot read %s: %v", file, scanErr), scanErr)
				}
				label := displayLabel(file, rootAbs)
				res.FilesChecked++
				res.LinksChecked += links
				res.AnchorsChecked += anchors
				for i := range broken {
					broken[i].File = label
					res.Broken = append(res.Broken, broken[i])
				}
				for i := range missingAnchors {
					missingAnchors[i].File = label
					res.MissingAnchors = append(res.MissingAnchors, missingAnchors[i])
				}
				for i := range fences {
					fences[i].File = label
					res.FenceIssues = append(res.FenceIssues, fences[i])
				}
			}

			res.OK = len(res.Broken) == 0 && len(res.MissingAnchors) == 0 && len(res.FenceIssues) == 0
			render := func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Markdown Link & Fence Check", color)
				cli.PrintKV(w, "Root", res.Root)
				cli.PrintKV(w, "Files checked", strconv.Itoa(res.FilesChecked))
				cli.PrintKV(w, "Links checked", strconv.Itoa(res.LinksChecked))
				if checkAnchors {
					cli.PrintKV(w, "Anchors checked", strconv.Itoa(res.AnchorsChecked))
				}
				if res.OK {
					cli.PrintKV(w, "Result", cli.Badge("OK", color)+" all links, anchors and fences resolve")
					cli.PrintHint(w, "The same relative-link rules run in .github/workflows/ci.yml (Python fallback).", color)
					return
				}
				cli.PrintKV(w, "Result", cli.Badge("FAIL", color)+fmt.Sprintf(" %d broken, %d missing anchors, %d fence issues",
					len(res.Broken), len(res.MissingAnchors), len(res.FenceIssues)))
				rows := make([][]string, 0, len(res.Broken)+len(res.MissingAnchors)+len(res.FenceIssues))
				for _, b := range res.Broken {
					rows = append(rows, []string{fmt.Sprintf("%s:%d", b.File, b.Line), "BROKEN", b.Target, b.Reason})
				}
				for _, a := range res.MissingAnchors {
					rows = append(rows, []string{fmt.Sprintf("%s:%d", a.File, a.Line), "ANCHOR", a.Target, a.Reason})
				}
				for _, f := range res.FenceIssues {
					rows = append(rows, []string{fmt.Sprintf("%s:%d", f.File, f.Line), "FENCE", "-", f.Reason})
				}
				cli.PrintTable(w, []string{"LOCATION", "KIND", "TARGET", "REASON"}, rows)
			}

			if !res.OK {
				err := cli.ValidationError(
					"MARKDOWN_LINKS_BROKEN",
					fmt.Sprintf("Markdown check failed: %d broken link(s), %d missing anchor(s), %d code-fence issue(s).",
						len(res.Broken), len(res.MissingAnchors), len(res.FenceIssues)),
				).WithRemediation("Fix the reported targets/anchors or balance the code fences; then re-run `spacepro docs check-links`.")
				return app.WriteFailedResult(cmd, nil, res, err, render)
			}
			return app.WriteResult(cmd, nil, res, render)
		},
	}

	cmd.Flags().StringVar(&rootDir, "root", ".", "Base directory for default scan targets and relative file labels")
	cmd.Flags().BoolVar(&checkAnchors, "check-anchors", true, "Verify #heading anchors against GitHub-style slugs in target Markdown")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// resolveMarkdownTargets expands explicit files/directories or the CI-compatible
// default set (README.md, docs/*.md, skills/**/*.md) under rootAbs.
func resolveMarkdownTargets(args []string, rootAbs string) ([]string, error) {
	var paths []string
	if len(args) == 0 {
		if p := filepath.Join(rootAbs, "README.md"); isRegularFile(p) {
			paths = append(paths, p)
		}
		if docsMatches, err := filepath.Glob(filepath.Join(rootAbs, "docs", "*.md")); err == nil {
			paths = append(paths, docsMatches...)
		}
		_ = filepath.WalkDir(filepath.Join(rootAbs, "skills"), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // Missing skills/ directory is fine for arbitrary --root values.
			}
			if d.IsDir() {
				if d.Name() != "." && strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if isMarkdownName(d.Name()) {
				paths = append(paths, path)
			}
			return nil
		})
		if len(paths) == 0 {
			return nil, cli.ValidationError(
				"DOCS_NO_MARKDOWN",
				fmt.Sprintf("No Markdown targets found under %q (expected README.md, docs/*.md or skills/**/*.md).", rootAbs),
			).WithRemediation("Pass Markdown files or directories explicitly, or run from the repository root.")
		}
	} else {
		for _, arg := range args {
			abs, err := filepath.Abs(arg)
			if err != nil {
				return nil, cli.ValidationError("DOCS_PATH_INVALID", fmt.Sprintf("Cannot resolve path %q: %v", arg, err))
			}
			st, err := os.Stat(abs)
			if err != nil {
				return nil, cli.ValidationError("DOCS_PATH_NOT_FOUND", fmt.Sprintf("Path %q does not exist: %v", arg, err)).
					WithRemediation("Pass an existing Markdown file or directory.")
			}
			if !st.IsDir() {
				paths = append(paths, abs)
				continue
			}
			err = filepath.WalkDir(abs, func(path string, d fs.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if d.IsDir() {
					if d.Name() != "." && strings.HasPrefix(d.Name(), ".") {
						return filepath.SkipDir
					}
					return nil
				}
				if isMarkdownName(d.Name()) {
					paths = append(paths, path)
				}
				return nil
			})
			if err != nil {
				return nil, cli.RuntimeError("DOCS_WALK_FAILED", fmt.Sprintf("Cannot scan directory %q: %v", arg, err), err)
			}
		}
	}

	seen := map[string]bool{}
	unique := make([]string, 0, len(paths))
	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			abs = p
		}
		if seen[abs] {
			continue
		}
		seen[abs] = true
		unique = append(unique, abs)
	}
	sort.Strings(unique)
	return unique, nil
}

func isMarkdownName(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".markdown")
}

func isRegularFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}

func displayLabel(absFile, rootAbs string) string {
	if rel, err := filepath.Rel(rootAbs, absFile); err == nil && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != ".." {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(absFile)
}

// scanMarkdownFile runs the CI-compatible link scan plus anchor and fence checks.
// It returns broken links, missing anchors, fence issues, and counters.
func scanMarkdownFile(path string, checkAnchors bool, anchorCache map[string]map[string]bool) ([]LinkIssue, []LinkIssue, []FenceIssue, int, int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, nil, 0, 0, err
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")

	var broken []LinkIssue
	var missingAnchors []LinkIssue
	var fences []FenceIssue
	linksChecked := 0
	anchorsChecked := 0

	inFence := false
	fenceChar := byte(0)
	fenceLen := 0
	fenceOpenLine := 0

	for idx, rawLine := range lines {
		lineNo := idx + 1
		line := strings.TrimSuffix(rawLine, "\r")
		if m := fenceRe.FindStringSubmatch(line); m != nil {
			marker := m[2]
			ch := marker[0]
			length := len(marker)
			if !inFence {
				inFence = true
				fenceChar = ch
				fenceLen = length
				fenceOpenLine = lineNo
			} else if ch == fenceChar && length >= fenceLen && strings.TrimSpace(m[3]) == "" {
				inFence = false
			}
			continue
		}
		if inFence {
			continue
		}

		cleaned := inlineCodeRe.ReplaceAllString(line, "")
		for _, lm := range linkRe.FindAllStringSubmatchIndex(cleaned, -1) {
			targetRaw := strings.TrimSpace(cleaned[lm[4]:lm[5]])
			dest := splitLinkDestination(targetRaw)
			if dest == "" || isSkippedDestination(dest) {
				continue
			}
			linksChecked++

			pathPart, fragment := splitDestination(dest)
			targetPath, lineRef, resolveOK := resolveLinkTarget(path, pathPart)
			if !resolveOK {
				broken = append(broken, LinkIssue{
					Line: lineNo, Target: dest,
					Reason: "target file does not exist: " + filepath.ToSlash(filepath.Join(filepath.Dir(path), pathPart)),
				})
				continue
			}

			if lineRef > 0 {
				if n, err := countLines(targetPath); err == nil && lineRef > n {
					missingAnchors = append(missingAnchors, LinkIssue{
						Line: lineNo, Target: dest,
						Reason: fmt.Sprintf("line reference :%d exceeds %s length of %d lines", lineRef, filepath.Base(targetPath), n),
					})
					anchorsChecked++
				}
				continue
			}

			if !checkAnchors || fragment == "" {
				continue
			}
			// Heading anchors only exist in Markdown targets; fragments on
			// binary/other files (e.g. media#...) cannot be verified here.
			if pathPart != "" && !isMarkdownName(filepath.Base(targetPath)) {
				continue
			}
			anchorsChecked++
			// GitHub-style line anchors such as #L42 reference a source line.
			if lm := lineAnchorRe.FindStringSubmatch(fragment); lm != nil {
				anchorLine, _ := strconv.Atoi(lm[1])
				if n, err := countLines(targetPath); err == nil && anchorLine > n {
					missingAnchors = append(missingAnchors, LinkIssue{
						Line: lineNo, Target: dest,
						Reason: fmt.Sprintf("line anchor #L%d exceeds %s length of %d lines", anchorLine, filepath.Base(targetPath), n),
					})
				}
				continue
			}
			wanted := SlugifyAnchor(fragment)
			slugs, err := anchorIndex(targetPath, anchorCache)
			if err != nil {
				missingAnchors = append(missingAnchors, LinkIssue{
					Line: lineNo, Target: dest, Reason: "cannot read anchor target: " + err.Error(),
				})
				continue
			}
			if !slugs[wanted] && !slugs[strings.TrimSpace(fragment)] {
				missingAnchors = append(missingAnchors, LinkIssue{
					Line: lineNo, Target: dest,
					Reason: fmt.Sprintf("anchor %q not found (slug %q) in %s", fragment, wanted, filepath.Base(targetPath)),
				})
			}
		}
	}

	if inFence {
		fences = append(fences, FenceIssue{
			Line:   fenceOpenLine,
			Reason: fmt.Sprintf("code fence opened with %q is not closed before end of file", strings.Repeat(string(fenceChar), fenceLen)),
		})
	}
	return broken, missingAnchors, fences, linksChecked, anchorsChecked, nil
}

// splitLinkDestination extracts the destination from inside link parentheses,
// supporting `<path with spaces>` and an optional trailing title.
func splitLinkDestination(inner string) string {
	s := strings.TrimSpace(inner)
	if strings.HasPrefix(s, "<") {
		if end := strings.IndexByte(s[1:], '>'); end >= 0 {
			return s[1 : 1+end]
		}
	}
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

// isSkippedDestination mirrors the CI skip set and adds non-file schemes.
func isSkippedDestination(dest string) bool {
	lower := strings.ToLower(dest)
	switch {
	case dest == "#" || strings.HasPrefix(dest, "#"):
		// Pure same-document fragment: anchor checking handles it when enabled.
		return false
	case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"),
		strings.HasPrefix(lower, "mailto:"), strings.HasPrefix(lower, "tel:"),
		strings.HasPrefix(lower, "ftp://"), strings.HasPrefix(lower, "data:"),
		strings.HasPrefix(lower, "javascript:"), strings.HasPrefix(dest, "//"):
		return true
	default:
		return false
	}
}

// splitDestination separates the path, query and fragment and percent-decodes
// the path and fragment the same way the Python gate uses urllib.parse.unquote.
func splitDestination(dest string) (pathPart, fragment string) {
	pathPart = dest
	if i := strings.IndexByte(dest, '#'); i >= 0 {
		pathPart = dest[:i]
		fragment = dest[i+1:]
	}
	if i := strings.IndexByte(pathPart, '?'); i >= 0 {
		pathPart = pathPart[:i]
	}
	if decoded, err := url.PathUnescape(pathPart); err == nil {
		pathPart = decoded
	}
	if decoded, err := url.PathUnescape(fragment); err == nil {
		fragment = decoded
	}
	return pathPart, fragment
}

// resolveLinkTarget resolves a relative path against the linking file's directory.
// It also accepts the `file.md:42` line-reference suffix when the file exists.
func resolveLinkTarget(mdFile, pathPart string) (targetPath string, lineRef int, ok bool) {
	if strings.TrimSpace(pathPart) == "" {
		return mdFile, 0, true
	}
	candidate := filepath.Clean(filepath.Join(filepath.Dir(mdFile), filepath.FromSlash(pathPart)))
	if st, err := os.Stat(candidate); err == nil {
		if st.IsDir() {
			return candidate, 0, true
		}
		return candidate, 0, true
	}
	if m := lineRefRe.FindStringSubmatch(pathPart); m != nil {
		lineFile := filepath.Clean(filepath.Join(filepath.Dir(mdFile), filepath.FromSlash(m[1])))
		if st, err := os.Stat(lineFile); err == nil && st.Mode().IsRegular() {
			n, _ := strconv.Atoi(m[2])
			return lineFile, n, true
		}
	}
	return candidate, 0, false
}

func countLines(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strings.Count(string(data), "\n") + ifNonEmpty(string(data)), nil
}

func ifNonEmpty(s string) int {
	if len(s) > 0 && !strings.HasSuffix(s, "\n") {
		return 1
	}
	return 0
}

// anchorIndex builds (and caches) the set of valid anchor slugs for a Markdown file.
func anchorIndex(path string, cache map[string]map[string]bool) (map[string]bool, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if slugs, ok := cache[abs]; ok {
		return slugs, nil
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	slugs := map[string]bool{}
	inFence := false
	fenceChar := byte(0)
	fenceLen := 0
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimSuffix(rawLine, "\r")
		if m := fenceRe.FindStringSubmatch(line); m != nil {
			marker := m[2]
			ch := marker[0]
			length := len(marker)
			if !inFence {
				inFence = true
				fenceChar = ch
				fenceLen = length
			} else if ch == fenceChar && length >= fenceLen && strings.TrimSpace(m[3]) == "" {
				inFence = false
			}
			continue
		}
		if inFence {
			continue
		}
		if hm := headingRe.FindStringSubmatch(line); hm != nil && hm[1] != "" {
			slugs[SlugifyAnchor(hm[1])] = true
		}
		for _, re := range []*regexp.Regexp{idAttrRe, nameAttrRe} {
			for _, m := range re.FindAllStringSubmatch(line, -1) {
				slugs[m[1]] = true
				slugs[SlugifyAnchor(m[1])] = true
			}
		}
	}
	cache[abs] = slugs
	return slugs, nil
}

// SlugifyAnchor converts a heading or explicit anchor to the GitHub-style slug
// used in Markdown fragment links: lowercase, drop punctuation, map each run of
// whitespace to a hyphen (so "A / B" keeps the double hyphen GitHub produces).
func SlugifyAnchor(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		case r == '-' || r == '_':
			b.WriteRune(r)
		case unicode.IsSpace(r):
			b.WriteByte('-')
		default:
			// Punctuation (including CJK full-width punctuation) is removed.
		}
	}
	return b.String()
}
