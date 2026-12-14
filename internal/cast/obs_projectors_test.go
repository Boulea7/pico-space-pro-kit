package cast

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newOBSProjectorsTestRoot(hooks Hooks) (*cli.App, *cobra.Command, *bytes.Buffer, *bytes.Buffer) {
	app, out, errOut := newTestApp(cli.NewFakeRunner())
	root := cli.NewRootCommand(app)
	castGroup := cli.NewGroupCommand("cast", "cast group", "")
	castGroup.AddCommand(newOBSCleanProjectorsCmd(app, hooks))
	root.AddCommand(castGroup)
	return app, root, out, errOut
}

const sampleOBSSceneWithProjectors = `{
  "current_scene": "PICO 4K Cast",
  "name": "PICO Space Pro",
  "saved_projectors": [
    {
      "monitor": -1,
      "name": "PICO 4K Cast",
      "saved_projector_type": "Scene",
      "geometry": "AdnQywADAAAAAA=="
    },
    {
      "monitor": 0,
      "name": "Preview",
      "saved_projector_type": "Preview"
    }
  ],
  "sources": [
    {
      "id": "ffmpeg_source",
      "name": "PicoCast FLV",
      "settings": {
        "input": "http://127.0.0.1:13342/test.flv?abr_pts=-800",
        "buffering_mb": 1
      }
    }
  ],
  "scene_order": [
    {"name": "PICO 4K Cast"}
  ]
}
`

const sampleOBSSceneClean = `{
  "current_scene": "Clean Scene",
  "name": "Clean Profile",
  "saved_projectors": [],
  "sources": []
}
`

func TestOBSCleanProjectorsDryRunOmitConfirmAndConfirmBackupVerify(t *testing.T) {
	obsRoot := t.TempDir()
	scenesDir := filepath.Join(obsRoot, "basic", "scenes")
	if err := os.MkdirAll(scenesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dirtyPath := filepath.Join(scenesDir, "PICO_Cast.json")
	cleanPath := filepath.Join(scenesDir, "Clean.json")
	if err := os.WriteFile(dirtyPath, []byte(sampleOBSSceneWithProjectors), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cleanPath, []byte(sampleOBSSceneClean), 0o644); err != nil {
		t.Fatal(err)
	}

	fixedNow := time.Date(2026, 12, 15, 2, 3, 4, 0, time.UTC)
	hooks := Hooks{
		OBSConfigDir: func() string { return obsRoot },
		Now:          func() time.Time { return fixedNow },
	}

	// Verify annotation: mutating + requires confirm.
	_, rootCheck, _, _ := newOBSProjectorsTestRoot(hooks)
	cmdObj, _, err := rootCheck.Find([]string{"cast", "obs-clean-projectors"})
	if err != nil {
		t.Fatalf("find cmd: %v", err)
	}
	if !cli.IsMutating(cmdObj) || !cli.RequiresConfirm(cmdObj) {
		t.Fatalf("expected AnnotateMutating(cmd, true)")
	}

	// 1. --dry-run previews cleanly (exit 0) and does NOT mutate disk.
	app, root, out, _ := newOBSProjectorsTestRoot(hooks)
	root.SetArgs([]string{"cast", "obs-clean-projectors", "--dry-run", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("dry-run failed: code=%d out=%s", code, out.String())
	}
	var env struct {
		OK    bool                     `json:"ok"`
		Data  OBSCleanProjectorsReport `json:"data"`
		Error *cli.ErrorDetail         `json:"error"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || !env.Data.DryRun || env.Data.Mutated || env.Data.ScannedFiles != 2 || env.Data.AffectedFiles != 1 || env.Data.TotalProjectors != 2 {
		t.Fatalf("unexpected dry-run report: %+v", env.Data)
	}

	// 2. Omitting --confirm previews safely in Data AND returns CONFIRMATION_REQUIRED (exit 4) without mutating disk!
	app, root, out, _ = newOBSProjectorsTestRoot(hooks)
	root.SetArgs([]string{"cast", "obs-clean-projectors", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected ExitAuthOrConfirm(4) when --confirm omitted, got %d: %s", code, out.String())
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.OK || env.Error == nil || env.Error.Code != "CONFIRMATION_REQUIRED" || env.Data.Mutated || env.Data.AffectedFiles != 1 {
		t.Fatalf("unexpected unconfirmed preview envelope: %+v", env)
	}
	rawBefore, _ := os.ReadFile(dirtyPath)
	if !strings.Contains(string(rawBefore), "saved_projectors") {
		t.Fatalf("file must remain untouched before --confirm")
	}

	// 3. With --confirm: creates timestamped .bak, removes saved_projectors, preserves all other keys, verifies read-back!
	app, root, out, _ = newOBSProjectorsTestRoot(hooks)
	root.SetArgs([]string{"cast", "obs-clean-projectors", "--confirm", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("confirm clean failed: code=%d out=%s", code, out.String())
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || !env.Data.Mutated || env.Data.CleanedFiles != 1 || !env.Data.Clean {
		t.Fatalf("unexpected confirm clean report: %+v", env.Data)
	}

	expectedBak := dirtyPath + ".20261215-020304.bak"
	bakBytes, err := os.ReadFile(expectedBak)
	if err != nil {
		t.Fatalf("expected timestamped backup %s: %v", expectedBak, err)
	}
	if string(bakBytes) != sampleOBSSceneWithProjectors {
		t.Fatalf("backup content does not match original file byte-for-byte")
	}

	cleanedBytes, err := os.ReadFile(dirtyPath)
	if err != nil {
		t.Fatal(err)
	}
	var cleanedDoc map[string]any
	if err := json.Unmarshal(cleanedBytes, &cleanedDoc); err != nil {
		t.Fatalf("cleaned JSON invalid: %v", err)
	}
	if _, exists := cleanedDoc["saved_projectors"]; exists {
		t.Fatalf("saved_projectors should have been removed from %s", dirtyPath)
	}
	for _, wantKey := range []string{"current_scene", "name", "sources", "scene_order"} {
		if _, ok := cleanedDoc[wantKey]; !ok {
			t.Fatalf("expected key %q preserved after cleanup", wantKey)
		}
	}

	// 4. Re-running after clean reports clean=true, mutated=false with exit 0 even without --confirm.
	app, root, out, _ = newOBSProjectorsTestRoot(hooks)
	root.SetArgs([]string{"cast", "obs-clean-projectors", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("re-run clean failed: code=%d out=%s", code, out.String())
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || env.Data.Mutated || !env.Data.Clean || env.Data.AffectedFiles != 0 {
		t.Fatalf("expected clean no-op on second run: %+v", env.Data)
	}
}

func TestOBSCleanProjectorsExplicitSceneFileValidation(t *testing.T) {
	hooks := Hooks{OBSConfigDir: func() string { return t.TempDir() }}
	app, root, out, _ := newOBSProjectorsTestRoot(hooks)
	root.SetArgs([]string{"cast", "obs-clean-projectors", "--scene-file", filepath.Join(t.TempDir(), "missing.json"), "--json"})
	if code := cli.Execute(root, app); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation(2) for missing scene-file, got %d: %s", code, out.String())
	}
}
