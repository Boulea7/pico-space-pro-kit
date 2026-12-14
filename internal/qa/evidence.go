package qa

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ResolveEvidencePath resolves a recorded evidence reference. Absolute refs
// are used as-is; relative refs are resolved against baseDir (the repo root in
// CLI use, or an explicit fixture root in tests).
func ResolveEvidencePath(ref, baseDir string) string {
	ref = strings.TrimSpace(ref)
	if filepath.IsAbs(ref) {
		return filepath.Clean(ref)
	}
	if baseDir == "" {
		baseDir = "."
	}
	return filepath.Clean(filepath.Join(baseDir, ref))
}

// ClassifyPath reports whether a recorded evidence path is a volatile /
// machine-specific form that must not back a durable claim. The policy rejects:
//   - /tmp and /private/tmp (macOS /tmp symlinks here)
//   - /var/folders and /private/var/folders (macOS per-user temp)
//   - ~/Downloads (and any ~/Downloads form)
//   - /Users/<name>/... absolute home paths (machine-specific absolute form)
//
// Whitelist prefixes (--allow-volatile-path) exempt explicit, reviewed paths.
// Relative, repo-portable references (e.g. docs/qa/evidence/x.png) are never
// volatile.
func ClassifyPath(ref string, allowPrefixes []string) (volatile bool, reason string) {
	clean := filepath.Clean(strings.TrimSpace(ref))
	if clean == "." || clean == "" {
		return false, ""
	}

	for _, allow := range allowPrefixes {
		a := filepath.Clean(strings.TrimSpace(allow))
		if a == "" {
			continue
		}
		if pathHasPrefix(clean, a) {
			return false, ""
		}
	}

	switch {
	case clean == "/tmp" || pathHasPrefix(clean, "/tmp/"):
		return true, "path under /tmp is volatile"
	case clean == "/private/tmp" || pathHasPrefix(clean, "/private/tmp/"):
		return true, "path under /private/tmp is volatile"
	case clean == "/var/folders" || pathHasPrefix(clean, "/var/folders/"):
		return true, "path under /var/folders is volatile"
	case clean == "/private/var/folders" || pathHasPrefix(clean, "/private/var/folders/"):
		return true, "path under /private/var/folders is volatile"
	case clean == "~/Downloads" || pathHasPrefix(clean, "~/Downloads/"):
		return true, "path under ~/Downloads is volatile"
	case isHomeAbsolute(clean):
		return true, "absolute /Users/<name> path is machine-specific and non-portable"
	}
	// Also catch a literal Downloads segment directly under a home directory
	// expressed as /Users/<name>/Downloads/... (covered by isHomeAbsolute above).
	return false, ""
}

// isHomeAbsolute matches /Users/<name> and anything beneath it.
func isHomeAbsolute(p string) bool {
	parts := strings.Split(filepath.ToSlash(p), "/")
	// ["", "Users", "<name>", ...]
	return len(parts) >= 3 && parts[0] == "" && strings.EqualFold(parts[1], "Users") && parts[2] != ""
}

// pathHasPrefix reports whether p equals prefix or lives beneath it, using
// path-separator boundaries so `/tmp2` does not match `/tmp`.
func pathHasPrefix(p, prefix string) bool {
	p = filepath.Clean(p)
	prefix = filepath.Clean(prefix)
	if p == prefix {
		return true
	}
	return strings.HasPrefix(p, prefix+string(filepath.Separator))
}

// HashFile returns the lowercase hex SHA-256 and size in bytes of a regular file.
func HashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		return "", 0, err
	}
	if st.IsDir() {
		return "", 0, fmt.Errorf("%s is a directory, expected an evidence file", path)
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), st.Size(), nil
}

// bytesSHA256Hex returns the lowercase hex SHA-256 of in-memory bytes.
func bytesSHA256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// BuildEvidence hashes one evidence reference and returns the ledger entry.
// tier is inherited from the claim's primary tier when the caller does not
// supply a per-item tier.
func BuildEvidence(ref, tier, baseDir string) (Evidence, error) {
	resolved := ResolveEvidencePath(ref, baseDir)
	sum, size, err := HashFile(resolved)
	if err != nil {
		return Evidence{}, err
	}
	itemTier := tier
	if itemTier == "" {
		itemTier = TierHostJVM
	}
	return Evidence{
		Path:   strings.TrimSpace(ref),
		SHA256: sum,
		Bytes:  size,
		Tier:   itemTier,
	}, nil
}

// SHAsEqual compares recorded and recomputed hashes case-insensitively.
func SHAsEqual(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b)) && strings.TrimSpace(a) != ""
}

// HeadSHAsMatch reports whether a recorded head SHA and the current checkout
// SHA refer to the same commit. It accepts full SHAs and unambiguous short
// prefixes (>=7 hex chars) in either direction.
func HeadSHAsMatch(recorded, current string) bool {
	r := strings.ToLower(strings.TrimSpace(recorded))
	c := strings.ToLower(strings.TrimSpace(current))
	if r == "" || c == "" {
		return true // no comparison possible; drift check is skipped by caller
	}
	if r == c {
		return true
	}
	if len(r) >= 7 && strings.HasPrefix(c, r) {
		return true
	}
	if len(c) >= 7 && strings.HasPrefix(r, c) {
		return true
	}
	return false
}
