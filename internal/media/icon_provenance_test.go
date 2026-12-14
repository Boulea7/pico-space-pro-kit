package media

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestDHashIdenticalAndDifferent(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "icon-source.png")
	b := filepath.Join(dir, "icon-generated.png")
	red := filepath.Join(dir, "gradient.png")
	blue := filepath.Join(dir, "checker.png")
	writePNG(t, a, 96, 96, "gradient")
	copyFile(t, a, b)
	writePNG(t, red, 96, 96, "gradient")
	writePNG(t, blue, 96, 96, "checker")

	eng := NewEngine(nil)
	same, err := eng.CompareIconFiles(context.Background(), a, b, DefaultIconHashThreshold)
	if err != nil {
		t.Fatal(err)
	}
	if same.HammingDist != 0 || !same.Match || same.Method != "dhash64" {
		t.Fatalf("identical icons compare wrong: %+v", same)
	}
	if same.SourcePHash != same.GeneratedPHash {
		t.Fatalf("hashes differ for identical bytes: %s vs %s", same.SourcePHash, same.GeneratedPHash)
	}
	diff, err := eng.CompareIconFiles(context.Background(), red, blue, DefaultIconHashThreshold)
	if err != nil {
		t.Fatal(err)
	}
	if diff.HammingDist <= DefaultIconHashThreshold || diff.Match {
		t.Fatalf("gradient vs checker should mismatch: dist=%d result=%+v", diff.HammingDist, diff)
	}
}

func TestDHashResizedSimilarMatches(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.png")
	small := filepath.Join(dir, "small.png")
	writePNG(t, src, 128, 128, "gradient")
	writePNG(t, small, 48, 48, "gradient")
	eng := NewEngine(nil)
	cmp, err := eng.CompareIconFiles(context.Background(), src, small, 12)
	if err != nil {
		t.Fatal(err)
	}
	// Same gradient at different sizes should be perceptually close.
	if cmp.HammingDist > 12 || !cmp.Match {
		t.Fatalf("resized same icon should match within 12: dist=%d", cmp.HammingDist)
	}
}

func TestDiscoverAuthoritativeIcon(t *testing.T) {
	dir := t.TempDir()
	hdpi := filepath.Join(dir, "app", "src", "main", "res", "mipmap-xxxhdpi", "ic_launcher.png")
	rootIcon := filepath.Join(dir, "icon.png")
	writePNG(t, hdpi, 192, 192, "gradient")
	writePNG(t, rootIcon, 64, 64, "gradient")
	got, err := DiscoverAuthoritativeIcon(dir)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(got) != filepath.Clean(hdpi) {
		t.Fatalf("discovered %s, want %s", got, hdpi)
	}

	empty := t.TempDir()
	if _, err := DiscoverAuthoritativeIcon(empty); err == nil {
		t.Fatal("expected discovery error for repo without icons")
	}
}

func TestParseBadgingPackage(t *testing.T) {
	badging := `package: name='com.example.spacepro' versionCode='42' versionName='1.2.3'
sdkVersion:'26'
application-label:'Space Pro'
`
	if got := ParseBadgingPackage(badging); got != "com.example.spacepro" {
		t.Fatalf("package = %q", got)
	}
	if got := ParseBadgingPackage("no package line"); got != "" {
		t.Fatalf("empty badging package = %q", got)
	}
}

func TestRunIconProvenanceRepoMode(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	repo := filepath.Join(dir, "app-repo")
	src := filepath.Join(repo, "app", "src", "main", "res", "mipmap-xxhdpi", "ic_launcher.png")
	writePNG(t, src, 144, 144, "gradient")
	generated := filepath.Join(dir, "generated-ic.png")
	copyFile(t, src, generated)

	eng := NewEngine(stubToolRunner())
	rep, err := RunIconProvenance(ctx, eng, IconProvenanceOptions{
		Repo: repo, Generated: generated, Threshold: 8,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Passed || len(rep.Results) != 1 {
		t.Fatalf("repo provenance report wrong: %+v", rep)
	}
	if rep.Results[0].HammingDist != 0 {
		t.Fatalf("copied icon distance = %d, want 0", rep.Results[0].HammingDist)
	}
	if len(rep.Notes) == 0 {
		t.Fatal("expected discovery note")
	}
}

func TestRunIconProvenanceInputErrors(t *testing.T) {
	eng := NewEngine(stubToolRunner())
	if _, err := RunIconProvenance(context.Background(), eng, IconProvenanceOptions{}); err == nil {
		t.Fatal("expected input error with no source/repo")
	} else if !errors.Is(err, ErrIconProvenanceInput) {
		t.Fatalf("expected ErrIconProvenanceInput wrap, got %v", err)
	}
	// Repo path that does not exist.
	if _, err := RunIconProvenance(context.Background(), eng, IconProvenanceOptions{
		Repo: filepath.Join(t.TempDir(), "missing"),
	}); err == nil || !errors.Is(err, ErrIconProvenanceInput) {
		t.Fatalf("missing repo should be input error, got %v", err)
	}
}
