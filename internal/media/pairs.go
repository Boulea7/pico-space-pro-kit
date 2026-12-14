package media

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// beforeMarkers / afterMarkers identify the evidence-fraud pattern where a
// "before fix" and "after fix" screenshot are byte-identical.
var beforeMarkers = []string{
	"before", "pre-fix", "prefixed", "prior", "old", "orig", "original", "b4",
	"修复前", "改前", "修改前", "处理前", "打码前",
}

var afterMarkers = []string{
	"after", "post-fix", "postfixed", "fixed", "fix", "new", "updated", "result", "a4",
	"修复后", "改后", "修改后", "处理后", "打码后", "已修复",
}

// PairGroup is a set of resolved files sharing one SHA-256.
type PairGroup struct {
	SHA   string
	Paths []string
	// BeforeAfter is true when the group contains both before- and after-named
	// members (the byte-identical "fixed evidence" fraud pattern).
	BeforeAfter bool
}

// DetectPairs groups report paths by hash and flags before/after pairs.
// reports must already carry SHA256 and Path.
func DetectPairs(files []*FileReport) []PairGroup {
	byHash := map[string][]string{}
	for _, f := range files {
		if f.SHA256 == "" {
			continue
		}
		byHash[f.SHA256] = append(byHash[f.SHA256], f.Path)
	}
	groups := make([]PairGroup, 0, len(byHash))
	for sha, paths := range byHash {
		if len(paths) < 2 {
			continue
		}
		sort.Strings(paths)
		g := PairGroup{SHA: sha, Paths: paths, BeforeAfter: hasBeforeAndAfter(paths)}
		groups = append(groups, g)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].SHA < groups[j].SHA })
	return groups
}

func hasBeforeAndAfter(paths []string) bool {
	hasBefore, hasAfter := false, false
	for _, p := range paths {
		low := strings.ToLower(filepath.Base(p))
		for _, m := range beforeMarkers {
			if strings.Contains(low, strings.ToLower(m)) {
				hasBefore = true
			}
		}
		for _, m := range afterMarkers {
			if strings.Contains(low, strings.ToLower(m)) {
				hasAfter = true
			}
		}
	}
	return hasBefore && hasAfter
}

// ResolveInputs expands user-supplied paths (files and directories) into a
// sorted, deduplicated list of media file paths. Explicit file arguments are
// kept even when their extension is unknown (the magic/decode checks then flag
// artifacts such as a 50-byte text file named fake.png). Directory walks only
// include known media extensions unless recursive is false and the directory
// contains... (top-level media only).
func ResolveInputs(inputs []string, recursive bool) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		abs, err := filepath.Abs(p)
		if err != nil {
			abs = filepath.Clean(p)
		}
		key := abs
		if !seen[key] {
			seen[key] = true
			out = append(out, p)
		}
	}
	for _, in := range inputs {
		in = strings.TrimSpace(in)
		if in == "" {
			continue
		}
		info, err := os.Stat(in)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			add(in)
			continue
		}
		if recursive {
			err := filepath.WalkDir(in, func(path string, d os.DirEntry, werr error) error {
				if werr != nil {
					return werr
				}
				if d.IsDir() {
					return nil
				}
				if IsMediaExtension(path) {
					add(path)
				}
				return nil
			})
			if err != nil {
				return nil, err
			}
			continue
		}
		entries, err := os.ReadDir(in)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			p := filepath.Join(in, e.Name())
			if IsMediaExtension(p) {
				add(p)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}
