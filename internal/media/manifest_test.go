package media

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManifestRegisterSaveLoadMatch(t *testing.T) {
	dir := t.TempDir()
	mp := filepath.Join(dir, "nested", "media-manifest.json")
	a := filepath.Join(dir, "a.png")
	b := filepath.Join(dir, "b.png")
	writePNG(t, a, 16, 16, "gradient")
	writePNG(t, b, 16, 16, "black")

	m := NewManifest()
	regs, err := m.RegisterFiles([]string{a, b}, "ci-bot", "2026-12-05", "store-listing", "approved")
	if err != nil {
		t.Fatal(err)
	}
	if len(regs) != 2 || regs[0].SHA256 == "" {
		t.Fatalf("registered = %+v", regs)
	}
	if err := m.SaveAtomic(mp); err != nil {
		t.Fatalf("SaveAtomic: %v", err)
	}
	info, err := os.Stat(mp)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("manifest permissions = %v, want 0600", info.Mode().Perm())
	}

	loaded, existed, err := LoadManifest(mp)
	if err != nil || !existed {
		t.Fatalf("LoadManifest existed=%v err=%v", existed, err)
	}
	if loaded.Kind != ManifestKind || loaded.Version != ManifestVersion || len(loaded.Entries) != 2 {
		t.Fatalf("loaded manifest wrong: kind=%q version=%d entries=%d", loaded.Kind, loaded.Version, len(loaded.Entries))
	}
	shaA, _, _ := HashFile(a)
	if mr := loaded.Match(a, shaA); mr.Status != ManifestRegistered || mr.Entry.Reviewer != "ci-bot" {
		t.Fatalf("Match registered = %+v", mr)
	}

	// Mutate one byte at the same path: hash misses but path matches -> changed.
	f, err := os.OpenFile(a, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("X"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	newSHA, _, _ := HashFile(a)
	if newSHA == shaA {
		t.Fatal("append did not change hash")
	}
	if mr := loaded.Match(a, newSHA); mr.Status != ManifestChanged {
		t.Fatalf("after mutation Match = %q, want changed", mr.Status)
	}

	// A brand-new path is new.
	c := filepath.Join(dir, "c.png")
	writePNG(t, c, 16, 16, "white")
	shaC, _, _ := HashFile(c)
	if mr := loaded.Match(c, shaC); mr.Status != ManifestNew {
		t.Fatalf("new file Match = %q, want new", mr.Status)
	}

	// Missing manifest loads as empty with existed=false.
	empty, existed, err := LoadManifest(filepath.Join(dir, "does-not-exist.json"))
	if err != nil || existed || len(empty.Entries) != 0 {
		t.Fatalf("missing manifest: existed=%v err=%v", existed, err)
	}
}

func TestManifestRegisterRequiresReviewer(t *testing.T) {
	m := NewManifest()
	if _, err := m.RegisterFiles([]string{"x"}, "  ", "", "", ""); err == nil {
		t.Fatal("expected error for empty reviewer")
	}
}

func TestLoadAllowlist(t *testing.T) {
	dir := t.TempDir()
	alPath := filepath.Join(dir, "allow.txt")
	sha := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	content := "# comment\n" + sha + "\nsha256:" + stringsToUpper(sha) + "\nshots/*.png\n"
	if err := os.WriteFile(alPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	al, err := LoadAllowlist(alPath)
	if err != nil {
		t.Fatal(err)
	}
	if !al.Allowed("/any/path/x", sha) {
		t.Fatal("sha allowlist entry not matched (lowercasing)")
	}
	if !al.Allowed(filepath.Join(dir, "shots", "a.png"), "deadbeef") {
		t.Fatal("glob allowlist pattern not matched")
	}
	if al.Allowed("/etc/passwd", "nope") {
		t.Fatal("allowlist over-matched")
	}
	empty, err := LoadAllowlist("")
	if err != nil || empty.Allowed("x", "y") {
		t.Fatal("empty allowlist should allow nothing")
	}
}

func stringsToUpper(s string) string {
	out := []byte(s)
	for i, c := range out {
		if c >= 'a' && c <= 'f' {
			out[i] = c - 32
		}
	}
	return string(out)
}

func TestDetectPairsBeforeAfter(t *testing.T) {
	sha := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	mk := func(path string) *FileReport {
		return &FileReport{Path: path, SHA256: sha, Checks: []Check{}}
	}
	files := []*FileReport{
		mk("/evidence/shot-before.png"),
		mk("/evidence/shot-after.png"),
		mk("/evidence/other.png"),
	}
	files[2].SHA256 = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	groups := DetectPairs(files)
	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1: %+v", len(groups), groups)
	}
	if !groups[0].BeforeAfter {
		t.Fatal("expected before/after group flagged")
	}

	// Chinese markers also trigger.
	zh := []*FileReport{
		mk("/tmp/修复前截图.png"),
		mk("/tmp/修复后截图.png"),
	}
	if g := DetectPairs(zh); len(g) != 1 || !g[0].BeforeAfter {
		t.Fatalf("Chinese before/after pair not detected: %+v", g)
	}

	// Plain duplicate copies without before/after names are groups but not BA.
	dup := []*FileReport{mk("/tmp/copy-a.png"), mk("/tmp/copy-b.png")}
	g := DetectPairs(dup)
	if len(g) != 1 || g[0].BeforeAfter {
		t.Fatalf("plain duplicate should not be BeforeAfter: %+v", g)
	}
}

func TestResolveInputs(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, filepath.Join(dir, "a.png"), 8, 8, "gradient")
	writePNG(t, filepath.Join(dir, "b.jpg"), 8, 8, "gradient")
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("not media"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	writePNG(t, filepath.Join(sub, "c.png"), 8, 8, "gradient")

	// Non-recursive directory: top-level media only.
	got, err := ResolveInputs([]string{dir}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("non-recursive = %v, want a.png+b.jpg", got)
	}
	// Recursive includes sub/c.png.
	gotR, err := ResolveInputs([]string{dir}, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(gotR) != 3 {
		t.Fatalf("recursive = %v, want 3 media", gotR)
	}
	// Explicit non-media file is kept (magic/decode checks flag it).
	explicit, err := ResolveInputs([]string{filepath.Join(dir, "notes.txt")}, false)
	if err != nil || len(explicit) != 1 {
		t.Fatalf("explicit file resolution = %v err=%v", explicit, err)
	}
	// Missing path errors.
	if _, err := ResolveInputs([]string{filepath.Join(dir, "nope")}, false); err == nil {
		t.Fatal("expected error for missing input")
	}
	// Deduplication.
	dup, err := ResolveInputs([]string{filepath.Join(dir, "a.png"), filepath.Join(dir, "a.png")}, false)
	if err != nil || len(dup) != 1 {
		t.Fatalf("dedup = %v err=%v", dup, err)
	}
}
