package media

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ManifestKind is the stable manifest type marker.
const ManifestKind = "spacepro-media-manifest"

// ManifestVersion is the current manifest schema version.
const ManifestVersion = 1

// ManifestEntry is one reviewed media hash record.
type ManifestEntry struct {
	Path       string `json:"path"`
	Bytes      int64  `json:"bytes"`
	Conclusion string `json:"conclusion"` // approved | rejected | needs-redaction
	Reviewer   string `json:"reviewer"`
	Date       string `json:"date"` // YYYY-MM-DD
	Purpose    string `json:"purpose,omitempty"`
	Note       string `json:"note,omitempty"`
}

// Manifest is the sha256 -> review record ledger.
type Manifest struct {
	Version   int                      `json:"version"`
	Kind      string                   `json:"kind"`
	UpdatedAt string                   `json:"updated_at"`
	Entries   map[string]ManifestEntry `json:"entries"`
}

// NewManifest returns an empty initialized manifest.
func NewManifest() *Manifest {
	return &Manifest{
		Version:   ManifestVersion,
		Kind:      ManifestKind,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		Entries:   map[string]ManifestEntry{},
	}
}

// LoadManifest reads a manifest. A missing file yields an empty manifest with
// Existed=false so callers can distinguish "no ledger yet" from corruption.
func LoadManifest(path string) (m *Manifest, existed bool, err error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewManifest(), false, nil
		}
		return nil, false, err
	}
	m = NewManifest()
	if err := json.Unmarshal(b, m); err != nil {
		return nil, true, fmt.Errorf("parse manifest %s: %w", path, err)
	}
	if m.Entries == nil {
		m.Entries = map[string]ManifestEntry{}
	}
	if m.Kind == "" {
		m.Kind = ManifestKind
	}
	return m, true, nil
}

// SaveAtomic writes the manifest via a same-directory temp file + rename and
// reads it back to verify the persisted entry count. Permissions are 0600
// (review ledgers may contain reviewer names and internal paths).
func (m *Manifest) SaveAtomic(path string) error {
	m.Version = ManifestVersion
	m.Kind = ManifestKind
	m.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	dir := filepath.Dir(path)
	if dir == "" {
		dir = "."
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".media-manifest-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if _, err := tmp.Write(b); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		cleanup()
		return err
	}
	// Read-back confirmation: the task's exit-4 path covers manifest write
	// confirmation problems.
	got, _, err := LoadManifest(path)
	if err != nil {
		return fmt.Errorf("%w: readback failed: %v", ErrManifestWrite, err)
	}
	if len(got.Entries) != len(m.Entries) {
		return fmt.Errorf("%w: entry count %d != %d after rename", ErrManifestWrite, len(got.Entries), len(m.Entries))
	}
	return nil
}

// MatchResult describes how a file relates to the manifest.
type MatchResult struct {
	Status string // registered | changed | new
	Entry  *ManifestEntry
}

// Match classifies a file by sha first, then by recorded path (to detect a
// one-byte mutation of a registered evidence file).
func (m *Manifest) Match(path, sha string) MatchResult {
	if m == nil {
		return MatchResult{Status: ManifestNew}
	}
	if e, ok := m.Entries[sha]; ok {
		entry := e
		return MatchResult{Status: ManifestRegistered, Entry: &entry}
	}
	cleanArg := cleanPathKey(path)
	absArg, _ := filepath.Abs(path)
	for _, e := range m.Entries {
		cleanEntry := cleanPathKey(e.Path)
		absEntry, _ := filepath.Abs(e.Path)
		if cleanArg != "" && (cleanArg == cleanEntry || (absArg != "" && absArg == absEntry)) {
			entry := e
			return MatchResult{Status: ManifestChanged, Entry: &entry}
		}
	}
	return MatchResult{Status: ManifestNew}
}

func cleanPathKey(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	return filepath.Clean(p)
}

// RegisteredFile is the result of hashing one file for hash-register.
type RegisteredFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

// RegisterFiles hashes files and merges them into the manifest under their
// sha256 keys. Existing entries for unchanged hashes are preserved.
func (m *Manifest) RegisterFiles(files []string, reviewer, date, purpose, conclusion string) ([]RegisteredFile, error) {
	if strings.TrimSpace(reviewer) == "" {
		return nil, fmt.Errorf("reviewer is required")
	}
	if strings.TrimSpace(date) == "" {
		date = time.Now().Format("2006-01-02")
	}
	if strings.TrimSpace(conclusion) == "" {
		conclusion = "approved"
	}
	out := make([]RegisteredFile, 0, len(files))
	for _, p := range files {
		sha, size, err := HashFile(p)
		if err != nil {
			return out, fmt.Errorf("hash %s: %w", p, err)
		}
		rf := RegisteredFile{Path: p, SHA256: sha, Bytes: size}
		out = append(out, rf)
		m.Entries[sha] = ManifestEntry{
			Path:       p,
			Bytes:      size,
			Conclusion: conclusion,
			Reviewer:   reviewer,
			Date:       date,
			Purpose:    purpose,
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// Allowlist holds approved unregistered hashes and path glob patterns.
type Allowlist struct {
	Hashes   map[string]bool
	Patterns []string
	Raw      []string
}

// LoadAllowlist reads an allowlist file: one sha256 (optionally `sha256:`
// prefixed), glob pattern, or path/basename per non-comment line.
func LoadAllowlist(path string) (*Allowlist, error) {
	if strings.TrimSpace(path) == "" {
		return &Allowlist{Hashes: map[string]bool{}}, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read allowlist %s: %w", path, err)
	}
	al := &Allowlist{Hashes: map[string]bool{}}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		al.Raw = append(al.Raw, line)
		key := strings.TrimPrefix(strings.TrimPrefix(line, "sha256:"), "SHA256:")
		if isHexSHA256(key) {
			al.Hashes[strings.ToLower(key)] = true
			continue
		}
		al.Patterns = append(al.Patterns, line)
	}
	return al, nil
}

func isHexSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// Allowed reports whether a file hash/path is covered by the allowlist.
func (al *Allowlist) Allowed(path, sha string) bool {
	if al == nil {
		return false
	}
	if al.Hashes[strings.ToLower(sha)] {
		return true
	}
	base := filepath.Base(path)
	for _, pat := range al.Patterns {
		if matched, err := filepath.Match(pat, path); err == nil && matched {
			return true
		}
		if matched, err := filepath.Match(pat, base); err == nil && matched {
			return true
		}
		// A pattern with a separator (e.g. "shots/*.png") is relative to the
		// repo root; match it against every suffix of an absolute/relative
		// argument path so callers may pass either form.
		if strings.Contains(pat, string(filepath.Separator)) || strings.Contains(pat, "/") {
			suffix := path
			for {
				if matched, err := filepath.Match(pat, suffix); err == nil && matched {
					return true
				}
				idx := strings.IndexByte(suffix, '/')
				if idx < 0 {
					break
				}
				suffix = suffix[idx+1:]
			}
		}
		if pat == path || pat == base || strings.Contains(path, pat) {
			return true
		}
	}
	return false
}
