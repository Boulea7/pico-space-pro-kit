package qa

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

type galleryEnvelope struct {
	OK      bool               `json:"ok"`
	Command string             `json:"command"`
	Data    GalleryBuildResult `json:"data"`
	Error   *cli.ErrorDetail   `json:"error"`
}

func runGalleryCommand(t *testing.T, runner cli.CommandRunner, argv ...string) (int, galleryEnvelope, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.3.0",
	}
	root := cli.NewRootCommand(app)
	RegisterQACommands(root, app)
	root.SetArgs(argv)
	code := cli.Execute(root, app)
	var env galleryEnvelope
	if len(bytes.TrimSpace(stdout.Bytes())) > 0 {
		if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
			t.Fatalf("invalid gallery envelope JSON: %v\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
		}
	}
	return code, env, stderr.String()
}

func writeTestPNG(t *testing.T, path string, w, h int, c color.Color) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func writeGalleryFixture(t *testing.T, dir, manifestName, manifestContent string, media map[string][]byte) {
	t.Helper()
	for rel, content := range media {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, manifestName), []byte(manifestContent), 0o644); err != nil {
		t.Fatal(err)
	}
}

func sampleGalleryYAML() string {
	return `title: Test QA Gallery
subtitle: Unit fixture
date: 2026-12-04
apps:
  - id: netsight-mr
    name: NetSight MR
    category: real-device
    description: On-device evidence
    media:
      - file: shots/main.png
        title: Main panel
        caption: Captured on the headset
      - file: shots/desktop.png
        title: Desktop comparison
        category: desktop
  - id: render-app
    name: Render App
    category: render
    media:
      - file: shots/clip.mp4
        title: Render clip
        caption: Offline render output
`
}

func sha256File(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func allChecksOK(t *testing.T, env galleryEnvelope) {
	t.Helper()
	for _, c := range env.Data.Checks {
		if !c.OK {
			t.Errorf("check %s failed: %s", c.Name, c.Detail)
		}
	}
}

func TestGalleryBuildSuccessFakeRunnerSkipsSips(t *testing.T) {
	dir := t.TempDir()
	writeTestPNG(t, filepath.Join(dir, "shots", "main.png"), 16, 12, color.RGBA{R: 200, G: 30, B: 30, A: 255})
	writeTestPNG(t, filepath.Join(dir, "shots", "desktop.png"), 32, 24, color.RGBA{R: 30, G: 90, B: 200, A: 255})
	if err := os.WriteFile(filepath.Join(dir, "shots", "clip.mp4"), []byte("FAKE-MP4-BYTES"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeGalleryFixture(t, dir, "gallery.yaml", sampleGalleryYAML(), nil)

	out := filepath.Join(dir, "gallery-out")
	runner := cli.NewFakeRunner() // no sips binary -> thumbnails skipped deterministically
	code, env, stderr := runGalleryCommand(t, runner,
		"qa", "gallery", "build",
		"--manifest", filepath.Join(dir, "gallery.yaml"),
		"--out", out,
		"--json")
	if code != cli.ExitOK {
		t.Fatalf("build exit=%d stderr=%s envelope=%+v", code, stderr, env.Error)
	}
	if !env.OK || env.Command != "qa gallery build" {
		t.Fatalf("unexpected envelope: ok=%v command=%q", env.OK, env.Command)
	}
	r := env.Data
	if r.Apps != 2 || r.Media != 3 || r.Images != 2 || r.Videos != 1 || r.OtherMedia != 0 {
		t.Fatalf("counts wrong: apps=%d media=%d images=%d videos=%d other=%d", r.Apps, r.Media, r.Images, r.Videos, r.OtherMedia)
	}
	if r.Thumbnails != 0 || r.ThumbnailTool != "" {
		t.Fatalf("expected no thumbnails with fake runner, got %d tool=%q warnings=%v", r.Thumbnails, r.ThumbnailTool, r.Warnings)
	}
	if len(r.Categories) != 3 || r.Categories[CategoryRealDevice] != 1 || r.Categories[CategoryDesktop] != 1 || r.Categories[CategoryRender] != 1 {
		t.Fatalf("category counts wrong: %+v", r.Categories)
	}
	allChecksOK(t, env)

	// Artifacts exist.
	htmlPath := filepath.Join(out, "index.html")
	indexPath := filepath.Join(out, "index.json")
	for _, p := range []string{htmlPath, indexPath,
		filepath.Join(out, "assets", "netsight-mr", "01-main.png"),
		filepath.Join(out, "assets", "netsight-mr", "02-desktop.png"),
		filepath.Join(out, "assets", "render-app", "01-clip.mp4")} {
		if st, err := os.Stat(p); err != nil || !st.Mode().IsRegular() {
			t.Errorf("expected artifact %s to exist: %v", p, err)
		}
	}

	// index.json is valid and carries counts + hashes + dimensions.
	var index GalleryIndex
	indexBytes, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(indexBytes, &index); err != nil {
		t.Fatalf("index.json invalid: %v", err)
	}
	if index.SchemaVersion != GallerySchemaVersion || index.Counts.Media != 3 || index.Counts.Apps != 2 {
		t.Fatalf("index header/counts wrong: %+v", index.Counts)
	}
	mainMedia := index.Apps[0].Media[0]
	if mainMedia.Width != 16 || mainMedia.Height != 12 {
		t.Errorf("PNG dimensions not decoded: %dx%d", mainMedia.Width, mainMedia.Height)
	}
	if mainMedia.SHA256 != sha256File(t, filepath.Join(dir, "shots", "main.png")) {
		t.Error("index sha256 does not match source file")
	}
	if mainMedia.SHA256 != sha256File(t, filepath.Join(out, mainMedia.AssetPath)) {
		t.Error("copied asset sha256 does not match index record")
	}
	if mainMedia.SourceCategory != CategoryRealDevice || mainMedia.SourceCategoryLabel == "" {
		t.Errorf("category annotation missing: %+v", mainMedia)
	}

	// HTML contains the accessibility/structure contract and every asset ref.
	html, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{`id="lightbox"`, `role="dialog"`, `aria-pressed`, "ArrowLeft", "ArrowRight", "Escape", "prefers-reduced-motion", `id="app-netsight-mr"`, mainMedia.AssetPath} {
		if !bytes.Contains(html, []byte(token)) {
			t.Errorf("index.html missing %q", token)
		}
	}

	// The clip.mp4 media (kind=video) must render as a playable <video>,
	// never as a broken <img> pointing at the mp4.
	clipPath := "assets/render-app/01-clip.mp4"
	if !bytes.Contains(html, []byte("<video")) {
		t.Error("index.html must contain a <video> element for the mp4 media")
	}
	if !bytes.Contains(html, []byte(`id="lb-video"`)) {
		t.Error("lightbox must contain a <video id=\"lb-video\"> element")
	}
	if !bytes.Contains(html, []byte(`data-kind="video"`)) {
		t.Error("video card/lightbox trigger must carry data-kind=\"video\"")
	}
	if !bytes.Contains(html, []byte(`data-kind="image"`)) {
		t.Error("image cards must carry data-kind=\"image\" for the lightbox branch")
	}
	if bytes.Contains(html, []byte(`<img src="`+clipPath)) {
		t.Errorf("mp4 asset %s must not be rendered inside an <img>", clipPath)
	}
	if !bytes.Contains(html, []byte(clipPath)) {
		t.Errorf("index.html must reference the video asset %s", clipPath)
	}
}

func TestGalleryBuildSipsInvocationRecorded(t *testing.T) {
	dir := t.TempDir()
	writeTestPNG(t, filepath.Join(dir, "shots", "a.png"), 8, 8, color.Black)
	writeGalleryFixture(t, dir, "gallery.yaml", `title: Sips Test
apps:
  - id: sip-app
    name: Sips App
    category: desktop
    media:
      - file: shots/a.png
        title: A
`, nil)
	out := filepath.Join(dir, "out")
	runner := cli.NewFakeRunner()
	runner.Binaries["sips"] = "/usr/bin/sips"
	runner.StubContains("sips -Z", cli.CmdResult{Stdout: "dummy"}, nil)

	code, env, stderr := runGalleryCommand(t, runner,
		"qa", "gallery", "build", "--manifest", filepath.Join(dir, "gallery.yaml"),
		"--out", out, "--thumb-width", "180", "--json")
	if code != cli.ExitOK {
		t.Fatalf("exit=%d stderr=%s err=%+v", code, stderr, env.Error)
	}
	calls := runner.Calls()
	var sipsCall *cli.RecordedCall
	for i := range calls {
		if calls[i].Name == "sips" {
			sipsCall = &calls[i]
			break
		}
	}
	if sipsCall == nil {
		t.Fatalf("expected a sips subprocess call, got %+v", calls)
	}
	joined := strings.Join(sipsCall.Args, " ")
	if !strings.Contains(joined, "-Z") || !strings.Contains(joined, "180") || !strings.Contains(joined, "--out") {
		t.Fatalf("sips argv wrong: %v", sipsCall.Args)
	}
}

func TestGalleryBuildRealSipsThumbnail(t *testing.T) {
	if _, err := (cli.OSRunner{}).LookPath("sips"); err != nil {
		t.Skip("sips not available on this host; thumbnail path covered by fake-runner test")
	}
	dir := t.TempDir()
	writeTestPNG(t, filepath.Join(dir, "shots", "big.png"), 120, 80, color.RGBA{R: 10, G: 120, B: 200, A: 255})
	writeGalleryFixture(t, dir, "gallery.yaml", `title: Real Sips
apps:
  - id: real-sips
    name: Real Sips
    category: real-device
    media:
      - file: shots/big.png
        title: Big
`, nil)
	out := filepath.Join(dir, "out")
	code, env, stderr := runGalleryCommand(t, cli.OSRunner{},
		"qa", "gallery", "build", "--manifest", filepath.Join(dir, "gallery.yaml"),
		"--out", out, "--json")
	if code != cli.ExitOK {
		t.Fatalf("real sips build exit=%d stderr=%s err=%+v", code, stderr, env.Error)
	}
	if env.Data.Thumbnails != 1 || env.Data.ThumbnailTool != "sips" {
		t.Fatalf("expected 1 real thumbnail via sips, got %d tool=%q warnings=%v", env.Data.Thumbnails, env.Data.ThumbnailTool, env.Data.Warnings)
	}
	thumb := filepath.Join(out, "thumbs", "real-sips", "01-big.png")
	st, err := os.Stat(thumb)
	if err != nil || st.Size() == 0 {
		t.Fatalf("thumbnail file missing/empty: %v", err)
	}
	var index GalleryIndex
	raw, _ := os.ReadFile(filepath.Join(out, "index.json"))
	if err := json.Unmarshal(raw, &index); err != nil {
		t.Fatal(err)
	}
	m := index.Apps[0].Media[0]
	if m.ThumbPath == "" || m.ThumbSHA256 == "" || m.ThumbBytes != st.Size() {
		t.Fatalf("thumbnail metadata not recorded: %+v", m)
	}
	if m.ThumbSHA256 != sha256File(t, thumb) {
		t.Error("thumb sha256 mismatch")
	}
}

func TestGalleryCheckOnlyWritesNothingAndVerifiesExisting(t *testing.T) {
	dir := t.TempDir()
	writeTestPNG(t, filepath.Join(dir, "shots", "main.png"), 16, 12, color.RGBA{R: 200, G: 30, B: 30, A: 255})
	writeTestPNG(t, filepath.Join(dir, "shots", "desktop.png"), 32, 24, color.RGBA{R: 30, G: 90, B: 200, A: 255})
	if err := os.WriteFile(filepath.Join(dir, "shots", "clip.mp4"), []byte("FAKE-MP4-BYTES"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeGalleryFixture(t, dir, "gallery.yaml", sampleGalleryYAML(), nil)

	out := filepath.Join(dir, "check-out")
	runner := cli.NewFakeRunner()

	// --check on a missing output: validation only, no directory created.
	code, env, stderr := runGalleryCommand(t, runner,
		"qa", "gallery", "build", "--manifest", filepath.Join(dir, "gallery.yaml"),
		"--out", out, "--check", "--json")
	if code != cli.ExitOK {
		t.Fatalf("check fresh exit=%d stderr=%s err=%+v", code, stderr, env.Error)
	}
	if !env.Data.CheckOnly {
		t.Fatal("expected check_only=true")
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("--check must not create out dir, stat err=%v", err)
	}

	// Real build, then --check against the existing output must pass.
	code, env, stderr = runGalleryCommand(t, runner,
		"qa", "gallery", "build", "--manifest", filepath.Join(dir, "gallery.yaml"),
		"--out", out, "--json")
	if code != cli.ExitOK {
		t.Fatalf("build exit=%d stderr=%s err=%+v", code, stderr, env.Error)
	}
	code, env, stderr = runGalleryCommand(t, runner,
		"qa", "gallery", "build", "--manifest", filepath.Join(dir, "gallery.yaml"),
		"--out", out, "--check", "--json")
	if code != cli.ExitOK {
		t.Fatalf("check existing exit=%d stderr=%s err=%+v", code, stderr, env.Error)
	}
	var matched bool
	for _, c := range env.Data.Checks {
		if c.Name == "existing_index_matches" && c.OK {
			matched = true
		}
	}
	if !matched {
		t.Fatalf("expected existing_index_matches OK: %+v", env.Data.Checks)
	}

	// Corrupt index.json -> --check fails with exit 2.
	if err := os.WriteFile(filepath.Join(out, "index.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, env, _ = runGalleryCommand(t, runner,
		"qa", "gallery", "build", "--manifest", filepath.Join(dir, "gallery.yaml"),
		"--out", out, "--check", "--json")
	if code != cli.ExitValidation || env.Error == nil || env.Error.Code != "GALLERY_CHECK_FAILED" {
		t.Fatalf("corrupt index should yield GALLERY_CHECK_FAILED exit 2, got code=%d err=%+v", code, env.Error)
	}
}

func TestGalleryDryRunPlansWithoutWritesOrCalls(t *testing.T) {
	dir := t.TempDir()
	writeTestPNG(t, filepath.Join(dir, "shots", "a.png"), 8, 8, color.Black)
	writeGalleryFixture(t, dir, "gallery.yaml", `title: Dry
apps:
  - id: dry-app
    name: Dry App
    category: real-device
    media:
      - file: shots/a.png
        title: A
`, nil)
	out := filepath.Join(dir, "dry-out")
	runner := cli.NewFakeRunner()
	code, env, stderr := runGalleryCommand(t, runner,
		"qa", "gallery", "build", "--manifest", filepath.Join(dir, "gallery.yaml"),
		"--out", out, "--dry-run", "--json")
	if code != cli.ExitOK {
		t.Fatalf("dry-run exit=%d stderr=%s err=%+v", code, stderr, env.Error)
	}
	if !env.Data.DryRun || len(env.Data.Planned) == 0 {
		t.Fatalf("expected dry-run plan: %+v", env.Data)
	}
	kinds := map[string]bool{}
	for _, a := range env.Data.Planned {
		kinds[a.Kind] = true
	}
	for _, want := range []string{"copy", "write-html", "write-index-json", "thumbnail-skip"} {
		if !kinds[want] {
			t.Errorf("plan missing action kind %q: %+v", want, env.Data.Planned)
		}
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("dry-run must not create out dir: %v", err)
	}
	if calls := runner.Calls(); len(calls) != 0 {
		t.Fatalf("dry-run must not spawn subprocesses, got %+v", calls)
	}
}

func TestGalleryBuildMissingMediaAndBadCategory(t *testing.T) {
	dir := t.TempDir()
	writeGalleryFixture(t, dir, "missing.yaml", `title: Missing
apps:
  - id: m
    name: M
    category: real-device
    media:
      - file: shots/absent.png
        title: Gone
`, nil)
	out := filepath.Join(dir, "out-missing")
	code, env, _ := runGalleryCommand(t, cli.NewFakeRunner(),
		"qa", "gallery", "build", "--manifest", filepath.Join(dir, "missing.yaml"),
		"--out", out, "--json")
	if code != cli.ExitValidation || env.Error == nil || env.Error.Code != "GALLERY_ASSERT_FAILED" {
		t.Fatalf("missing media: expected GALLERY_ASSERT_FAILED/2, got code=%d err=%+v", code, env.Error)
	}
	var sawMissing bool
	for _, c := range env.Data.Checks {
		if c.Name == "media_file_exists" && !c.OK {
			sawMissing = true
		}
	}
	if !sawMissing {
		t.Fatalf("expected failed media_file_exists check: %+v", env.Data.Checks)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("failed validation must not create output directory")
	}

	writeGalleryFixture(t, dir, "badcat.yaml", `title: Bad Cat
apps:
  - id: bc
    name: BC
    category: mystery-category
    media:
      - file: gallery.yaml
        title: Self
`, nil)
	code, env, _ = runGalleryCommand(t, cli.NewFakeRunner(),
		"qa", "gallery", "build", "--manifest", filepath.Join(dir, "badcat.yaml"),
		"--out", filepath.Join(dir, "out-badcat"), "--json")
	if code != cli.ExitValidation || env.Error == nil || env.Error.Code != "GALLERY_ASSERT_FAILED" {
		t.Fatalf("bad category: expected GALLERY_ASSERT_FAILED/2, got code=%d err=%+v", code, env.Error)
	}
}

func TestGalleryBuildIdempotentByteStable(t *testing.T) {
	dir := t.TempDir()
	writeTestPNG(t, filepath.Join(dir, "shots", "a.png"), 10, 10, color.RGBA{1, 2, 3, 255})
	writeGalleryFixture(t, dir, "gallery.yaml", `title: Idempotent
apps:
  - id: idem
    name: Idem
    category: composite
    media:
      - file: shots/a.png
        title: A
`, nil)
	out := filepath.Join(dir, "idem-out")
	argv := []string{"qa", "gallery", "build", "--manifest", filepath.Join(dir, "gallery.yaml"), "--out", out, "--json"}
	if code, env, stderr := runGalleryCommand(t, cli.NewFakeRunner(), argv...); code != cli.ExitOK {
		t.Fatalf("first build exit=%d stderr=%s err=%+v", code, stderr, env.Error)
	}
	html1, _ := os.ReadFile(filepath.Join(out, "index.html"))
	json1, _ := os.ReadFile(filepath.Join(out, "index.json"))
	if code, env, stderr := runGalleryCommand(t, cli.NewFakeRunner(), argv...); code != cli.ExitOK {
		t.Fatalf("second build exit=%d stderr=%s err=%+v", code, stderr, env.Error)
	}
	html2, _ := os.ReadFile(filepath.Join(out, "index.html"))
	json2, _ := os.ReadFile(filepath.Join(out, "index.json"))
	if !bytes.Equal(html1, html2) {
		t.Error("index.html differs between repeated builds (not idempotent)")
	}
	if !bytes.Equal(json1, json2) {
		t.Error("index.json differs between repeated builds (not idempotent)")
	}
}

func TestGalleryBuildJSONManifestAndMissingFlags(t *testing.T) {
	dir := t.TempDir()
	writeTestPNG(t, filepath.Join(dir, "shots", "a.png"), 4, 4, color.RGBA{R: 30, G: 80, B: 220, A: 255})
	manifest := map[string]any{
		"title": "JSON Gallery",
		"apps": []map[string]any{{
			"id": "json-app", "name": "JSON App", "category": "desktop",
			"media": []map[string]any{{"file": "shots/a.png", "title": "JSON shot"}},
		}},
	}
	raw, _ := json.Marshal(manifest)
	if err := os.WriteFile(filepath.Join(dir, "gallery.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	code, env, stderr := runGalleryCommand(t, cli.NewFakeRunner(),
		"qa", "gallery", "build", "--manifest", filepath.Join(dir, "gallery.json"),
		"--out", filepath.Join(dir, "json-out"), "--json")
	if code != cli.ExitOK {
		t.Fatalf("json build exit=%d stderr=%s err=%+v", code, stderr, env.Error)
	}
	if env.Data.Apps != 1 || env.Data.Media != 1 {
		t.Fatalf("json manifest counts wrong: %+v", env.Data)
	}

	// Missing required flags -> cobra validation exit 2.
	code, _, _ = runGalleryCommand(t, cli.NewFakeRunner(), "qa", "gallery", "build", "--json")
	if code != cli.ExitValidation {
		t.Fatalf("missing required flags should exit 2, got %d", code)
	}

	// Positional arguments are rejected (all inputs are flags).
	code, _, _ = runGalleryCommand(t, cli.NewFakeRunner(),
		"qa", "gallery", "build", "extra-positional",
		"--manifest", filepath.Join(dir, "gallery.json"), "--out", filepath.Join(dir, "x"), "--json")
	if code != cli.ExitValidation {
		t.Fatalf("positional arg should exit 2, got %d", code)
	}
}

// TestGallerySlugCollisionAllocatesUniqueSlugs reproduces the x-3 / x / x
// manifest where the old one-shot suffix assigned app #3 the slug x-3 and
// overwrote app #1's asset. The allocator must loop until every slug is unique.
func TestGallerySlugCollisionAllocatesUniqueSlugs(t *testing.T) {
	dir := t.TempDir()
	// Three distinct source files sharing the basename a.png in different dirs.
	writeTestPNG(t, filepath.Join(dir, "media1", "a.png"), 8, 8, color.RGBA{R: 200, G: 10, B: 10, A: 255})
	writeTestPNG(t, filepath.Join(dir, "media2", "a.png"), 8, 8, color.RGBA{R: 10, G: 200, B: 10, A: 255})
	writeTestPNG(t, filepath.Join(dir, "media3", "a.png"), 8, 8, color.RGBA{R: 10, G: 10, B: 200, A: 255})
	manifest := `title: Slug Collision
apps:
  - id: x-3
    name: X Three
    category: real-device
    media:
      - file: media1/a.png
        title: A1
  - id: x
    name: X One
    category: desktop
    media:
      - file: media2/a.png
        title: A2
  - id: x
    name: X Two
    category: render
    media:
      - file: media3/a.png
        title: A3
`
	manifestPath := filepath.Join(dir, "gallery.yaml")
	if err := os.WriteFile(manifestPath, []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "gallery-out")
	runner := cli.NewFakeRunner()
	code, env, stderr := runGalleryCommand(t, runner,
		"qa", "gallery", "build", "--manifest", manifestPath, "--out", out, "--json")
	if code != cli.ExitOK {
		t.Fatalf("collision build exit=%d stderr=%s envelope=%+v", code, stderr, env.Error)
	}
	allChecksOK(t, env)

	indexBytes, err := os.ReadFile(filepath.Join(out, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	var index GalleryIndex
	if err := json.Unmarshal(indexBytes, &index); err != nil {
		t.Fatalf("index.json invalid: %v", err)
	}
	if len(index.Apps) != 3 {
		t.Fatalf("apps = %d, want 3", len(index.Apps))
	}
	wantSlugs := []string{"x-3", "x", "x-2"}
	seenAppIDs := map[string]bool{}
	seenAssetPaths := map[string]bool{}
	for i, app := range index.Apps {
		if app.ID != wantSlugs[i] {
			t.Errorf("app[%d].ID = %q, want %q", i, app.ID, wantSlugs[i])
		}
		if seenAppIDs[app.ID] {
			t.Errorf("duplicate app section id %q", app.ID)
		}
		seenAppIDs[app.ID] = true
		if len(app.Media) != 1 {
			t.Fatalf("app %q media = %d, want 1", app.ID, len(app.Media))
		}
		m := app.Media[0]
		if seenAssetPaths[m.AssetPath] {
			t.Errorf("duplicate AssetPath %q across apps", m.AssetPath)
		}
		seenAssetPaths[m.AssetPath] = true
		diskSHA := sha256File(t, filepath.Join(out, m.AssetPath))
		if diskSHA != m.SHA256 {
			t.Errorf("asset %s disk sha %s != index record %s (same-path overwrite?)", m.AssetPath, diskSHA, m.SHA256)
		}
		srcSHA := sha256File(t, filepath.Join(dir, m.SourceFile))
		if srcSHA != m.SHA256 {
			t.Errorf("source %s sha %s != index record %s", m.SourceFile, srcSHA, m.SHA256)
		}
	}
	if len(seenAssetPaths) != 3 {
		t.Fatalf("unique AssetPaths = %d, want 3: %v", len(seenAssetPaths), seenAssetPaths)
	}

	html, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if n := bytes.Count(html, []byte(`id="app-x-3"`)); n != 1 {
		t.Errorf(`index.html must contain exactly one id="app-x-3" section, got %d`, n)
	}
	for _, token := range []string{`id="app-x"`, `id="app-x-2"`,
		`assets/x-3/01-a.png`, `assets/x/01-a.png`, `assets/x-2/01-a.png`} {
		if !bytes.Contains(html, []byte(token)) {
			t.Errorf("index.html missing %q", token)
		}
	}

	// The freshly built gallery must pass the manifest-sync --check gate.
	code, env, stderr = runGalleryCommand(t, runner,
		"qa", "gallery", "build", "--manifest", manifestPath, "--out", out, "--check", "--json")
	if code != cli.ExitOK {
		t.Fatalf("post-collision --check exit=%d stderr=%s err=%+v checks=%+v", code, stderr, env.Error, env.Data.Checks)
	}
	allChecksOK(t, env)
}

// TestGalleryCheckDetectsManifestDrift locks the --check sync gate: stale
// source bytes, a changed manifest title, and an added media item must all
// fail with GALLERY_CHECK_FAILED and exit 2.
func TestGalleryCheckDetectsManifestDrift(t *testing.T) {
	newDriftFixture := func(t *testing.T) (manifestPath, out string, runner cli.CommandRunner) {
		t.Helper()
		dir := t.TempDir()
		writeTestPNG(t, filepath.Join(dir, "shots", "a.png"), 12, 12, color.RGBA{R: 10, G: 20, B: 30, A: 255})
		manifest := `title: Drift Gallery
subtitle: Stable
date: 2026-12-04
apps:
  - id: drift-app
    name: Drift App
    category: real-device
    media:
      - file: shots/a.png
        title: A
`
		manifestPath = filepath.Join(dir, "gallery.yaml")
		if err := os.WriteFile(manifestPath, []byte(manifest), 0o644); err != nil {
			t.Fatal(err)
		}
		out = filepath.Join(dir, "out")
		runner = cli.NewFakeRunner()
		code, env, stderr := runGalleryCommand(t, runner,
			"qa", "gallery", "build", "--manifest", manifestPath, "--out", out, "--json")
		if code != cli.ExitOK {
			t.Fatalf("setup build exit=%d stderr=%s err=%+v", code, stderr, env.Error)
		}
		return manifestPath, out, runner
	}
	runCheck := func(t *testing.T, runner cli.CommandRunner, manifestPath, out string) (int, galleryEnvelope) {
		t.Helper()
		code, env, stderr := runGalleryCommand(t, runner,
			"qa", "gallery", "build", "--manifest", manifestPath, "--out", out, "--check", "--json")
		if code != cli.ExitValidation || env.Error == nil || env.Error.Code != "GALLERY_CHECK_FAILED" {
			t.Fatalf("expected GALLERY_CHECK_FAILED/exit 2, got code=%d err=%+v stderr=%s checks=%+v",
				code, env.Error, stderr, env.Data.Checks)
		}
		return code, env
	}

	t.Run("changed source bytes", func(t *testing.T) {
		manifestPath, out, runner := newDriftFixture(t)
		dir := filepath.Dir(manifestPath)
		writeTestPNG(t, filepath.Join(dir, "shots", "a.png"), 12, 12, color.RGBA{R: 200, G: 200, B: 200, A: 255})
		_, env := runCheck(t, runner, manifestPath, out)
		var sawSyncFailure bool
		for _, c := range env.Data.Checks {
			if (c.Name == "existing_index_matches" || c.Name == "existing_assets_present") && !c.OK {
				sawSyncFailure = true
			}
		}
		if !sawSyncFailure {
			t.Fatalf("expected a sync/asset check failure after source bytes changed: %+v", env.Data.Checks)
		}
	})

	t.Run("changed manifest title", func(t *testing.T) {
		manifestPath, out, runner := newDriftFixture(t)
		changed := strings.ReplaceAll(mustReadFile(t, manifestPath), "title: Drift Gallery", "title: Drift Gallery Changed")
		if err := os.WriteFile(manifestPath, []byte(changed), 0o644); err != nil {
			t.Fatal(err)
		}
		_, env := runCheck(t, runner, manifestPath, out)
		var titleDiff bool
		for _, c := range env.Data.Checks {
			if c.Name == "existing_index_matches" && !c.OK && strings.Contains(c.Detail, "title") {
				titleDiff = true
			}
		}
		if !titleDiff {
			t.Fatalf("expected existing_index_matches detail to report title drift: %+v", env.Data.Checks)
		}
	})

	t.Run("added media item", func(t *testing.T) {
		manifestPath, out, runner := newDriftFixture(t)
		dir := filepath.Dir(manifestPath)
		writeTestPNG(t, filepath.Join(dir, "shots", "b.png"), 8, 8, color.RGBA{R: 1, G: 2, B: 3, A: 255})
		changed := mustReadFile(t, manifestPath) + `      - file: shots/b.png
        title: B
`
		if err := os.WriteFile(manifestPath, []byte(changed), 0o644); err != nil {
			t.Fatal(err)
		}
		runCheck(t, runner, manifestPath, out)
	})
}

func mustReadFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestGalleryBuildRendersVideoAndFileKinds covers non-image media rendering:
// video gets a real <video> card plus lightbox video element; other files get
// a download anchor instead of a broken <img>.
func TestGalleryBuildRendersVideoAndFileKinds(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "shots"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shots", "clip.mp4"), []byte("FAKE-MP4-BYTES"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shots", "notes.pdf"), []byte("%PDF-1.4 fake"), 0o644); err != nil {
		t.Fatal(err)
	}
	manifest := `title: Media Kinds
apps:
  - id: kinds-app
    name: Kinds App
    category: real-device
    media:
      - file: shots/clip.mp4
        title: Clip
      - file: shots/notes.pdf
        title: Notes
`
	manifestPath := filepath.Join(dir, "gallery.yaml")
	if err := os.WriteFile(manifestPath, []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	code, env, stderr := runGalleryCommand(t, cli.NewFakeRunner(),
		"qa", "gallery", "build", "--manifest", manifestPath, "--out", out, "--json")
	if code != cli.ExitOK {
		t.Fatalf("build exit=%d stderr=%s err=%+v", code, stderr, env.Error)
	}
	if env.Data.Videos != 1 || env.Data.OtherMedia != 1 {
		t.Fatalf("kind counts wrong: videos=%d other=%d", env.Data.Videos, env.Data.OtherMedia)
	}
	allChecksOK(t, env)
	html, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(html)
	for _, want := range []string{
		`<video class="media-video"`,
		`controls preload="metadata"`,
		`src="assets/kinds-app/01-clip.mp4"`,
		`data-kind="video"`,
		`id="lb-video"`,
		`class="media-file"`,
		`href="assets/kinds-app/02-notes.pdf"`,
		`download`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("index.html missing %q", want)
		}
	}
	if strings.Contains(s, `<img src="assets/kinds-app/01-clip.mp4"`) {
		t.Error("mp4 must not be rendered as an <img>")
	}
	if strings.Contains(s, `<img src="assets/kinds-app/02-notes.pdf"`) {
		t.Error("pdf must not be rendered as an <img>")
	}
}

// TestGalleryHTMLLangDetection asserts the page lang follows CJK content in the
// manifest header and defaults to English.
func TestGalleryHTMLLangDetection(t *testing.T) {
	cases := []struct {
		name  string
		title string
		lang  string
	}{
		{name: "chinese title", title: "中文 QA 画册", lang: `lang="zh-CN"`},
		{name: "english title", title: "English QA Gallery", lang: `lang="en"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeTestPNG(t, filepath.Join(dir, "shots", "a.png"), 6, 6, color.Black)
			manifest := "title: " + tc.title + "\napps:\n" +
				"  - id: lang-app\n    name: Lang App\n    category: desktop\n" +
				"    media:\n      - file: shots/a.png\n        title: A\n"
			manifestPath := filepath.Join(dir, "gallery.yaml")
			if err := os.WriteFile(manifestPath, []byte(manifest), 0o644); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(dir, "out")
			code, env, stderr := runGalleryCommand(t, cli.NewFakeRunner(),
				"qa", "gallery", "build", "--manifest", manifestPath, "--out", out, "--json")
			if code != cli.ExitOK {
				t.Fatalf("build exit=%d stderr=%s err=%+v", code, stderr, env.Error)
			}
			html, err := os.ReadFile(filepath.Join(out, "index.html"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(html, []byte(`<html `+tc.lang)) {
				t.Errorf("expected <html %s> in index.html", tc.lang)
			}
		})
	}
}
