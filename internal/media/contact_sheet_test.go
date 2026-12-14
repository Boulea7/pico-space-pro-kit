package media

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestBuildContactSheet(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	var paths []string
	for i, mode := range []string{"gradient", "red", "blue"} {
		p := filepath.Join(dir, "img-"+string(rune('a'+i))+".png")
		writePNG(t, p, 320, 200, mode)
		paths = append(paths, p)
	}
	out := filepath.Join(dir, "sheet.png")
	eng := NewEngine(nil) // PNG fast path needs no runner
	rep, err := eng.BuildContactSheet(ctx, paths, out, DefaultContactSheetOptions())
	if err != nil {
		t.Fatalf("BuildContactSheet: %v", err)
	}
	if rep.Cols != 3 || rep.Rows != 1 || len(rep.Tiles) != 3 {
		t.Fatalf("layout = cols=%d rows=%d tiles=%d", rep.Cols, rep.Rows, len(rep.Tiles))
	}
	if rep.Width <= 0 || rep.Height <= 0 || rep.Bytes <= 0 || len(rep.SHA256) != 64 {
		t.Fatalf("report incomplete: %+v", rep)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatalf("sheet not written: %v", err)
	}
	defer f.Close()
	cfg, err := png.DecodeConfig(f)
	if err != nil {
		t.Fatalf("sheet is not a valid PNG: %v", err)
	}
	if cfg.Width != rep.Width || cfg.Height != rep.Height {
		t.Fatalf("sheet dimensions %dx%d != report %dx%d", cfg.Width, cfg.Height, rep.Width, rep.Height)
	}
	for i, tile := range rep.Tiles {
		if tile.Index != i+1 || tile.Path != paths[i] || tile.SHA256 == "" {
			t.Fatalf("tile %d wrong: %+v", i, tile)
		}
	}
	// Re-running with 6 images and 4 cols gives 4x2 grid.
	more := append(append([]string{}, paths...), paths...)
	out2 := filepath.Join(dir, "sheet2.png")
	rep2, err := eng.BuildContactSheet(ctx, more, out2, ContactSheetOptions{Cols: 4})
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Cols != 4 || rep2.Rows != 2 || len(rep2.Tiles) != 6 {
		t.Fatalf("6-image grid = %dx%d tiles=%d", rep2.Cols, rep2.Rows, len(rep2.Tiles))
	}
}

func TestBuildContactSheetRejectsFakeArtifact(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "sheet.png")
	eng := NewEngine(nil)
	_, err := eng.BuildContactSheet(context.Background(), []string{filepath.Join("testdata", "fake.png")}, out, DefaultContactSheetOptions())
	if err == nil {
		t.Fatal("expected decode error for fake.png")
	}
}

func TestContactSheetEmptyInputs(t *testing.T) {
	eng := NewEngine(nil)
	if _, err := eng.BuildContactSheet(context.Background(), nil, "x.png", DefaultContactSheetOptions()); err == nil {
		t.Fatal("expected error for empty inputs")
	}
}
