package cast

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// OBSProjectorFileReport records scan and optional cleanup results for one OBS scene collection JSON.
type OBSProjectorFileReport struct {
	Path                string `json:"path"`
	HasSavedProjectors  bool   `json:"has_saved_projectors"`
	ProjectorCount      int    `json:"projector_count"`
	NeedsClean          bool   `json:"needs_clean"`
	Cleaned             bool   `json:"cleaned,omitempty"`
	BackupPath          string `json:"backup_path,omitempty"`
	VerifiedReadBack    bool   `json:"verified_read_back,omitempty"`
	PreservedKeyCount   int    `json:"preserved_key_count,omitempty"`
	ParseError          string `json:"parse_error,omitempty"`
}

// OBSCleanProjectorsReport is the structured payload of `spacepro cast obs-clean-projectors`.
type OBSCleanProjectorsReport struct {
	DryRun          bool                     `json:"dry_run"`
	PreviewOnly     bool                     `json:"preview_only"`
	Mutated         bool                     `json:"mutated"`
	Clean           bool                     `json:"clean"`
	ScenesDir       string                   `json:"scenes_dir,omitempty"`
	ScannedFiles    int                      `json:"scanned_files"`
	AffectedFiles   int                      `json:"affected_files"`
	TotalProjectors int                      `json:"total_projectors"`
	CleanedFiles    int                      `json:"cleaned_files"`
	Files           []OBSProjectorFileReport `json:"files"`
	Note            string                   `json:"note,omitempty"`
}

func newOBSCleanProjectorsCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var sceneFile string

	cmd := &cobra.Command{
		Use:   "obs-clean-projectors",
		Short: "Detect and safely remove orphaned OBS saved_projectors entries that spawn persistent black windows on macOS",
		Long: "Scans OBS Studio scene collection JSON files under `<obs-config>/basic/scenes/*.json` (or `--scene-file`) " +
			"for orphaned `saved_projectors` arrays that cause OBS on macOS to reopen persistent borderless black projector windows after HTTP-FLV disconnects.\n\n" +
			"Use `--dry-run` (or omit `--confirm`) to preview affected files safely without modifying disk. " +
			"With `--confirm` (or `--yes`), writes a timestamped `.bak` backup first, removes `saved_projectors` cleanly while preserving all other JSON keys, and verifies read-back.",
		Example: "  spacepro cast obs-clean-projectors --dry-run --json\n" +
			"  spacepro cast obs-clean-projectors --scene-file ./scenes/PICO.json --confirm --json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			targetPaths, scenesDir, err := resolveOBSSceneFiles(hooks, strings.TrimSpace(sceneFile))
			if err != nil {
				return err
			}

			report := OBSCleanProjectorsReport{
				DryRun:       app.Options.DryRun,
				PreviewOnly:  app.Options.DryRun || !app.Confirmed(),
				ScenesDir:    scenesDir,
				ScannedFiles: len(targetPaths),
				Files:        make([]OBSProjectorFileReport, 0, len(targetPaths)),
			}

			type pendingClean struct {
				idx      int
				rawBytes []byte
				doc      map[string]any
				origKeys []string
			}
			var pending []pendingClean

			for _, path := range targetPaths {
				fRep, raw, doc, origKeys := inspectOBSSceneFile(hooks, path)
				idx := len(report.Files)
				report.Files = append(report.Files, fRep)
				if fRep.NeedsClean {
					report.AffectedFiles++
					report.TotalProjectors += fRep.ProjectorCount
					pending = append(pending, pendingClean{
						idx:      idx,
						rawBytes: raw,
						doc:      doc,
						origKeys: origKeys,
					})
				}
			}

			if len(targetPaths) == 0 {
				report.Clean = true
				report.Note = "No OBS scene collection *.json files found to inspect."
				return app.WriteResult(cmd, nil, report, renderOBSCleanProjectorsHuman(app, report))
			}

			if report.AffectedFiles == 0 {
				report.Clean = true
				report.PreviewOnly = app.Options.DryRun
				report.Note = "No orphaned saved_projectors entries detected across scanned OBS scene collections."
				return app.WriteResult(cmd, nil, report, renderOBSCleanProjectorsHuman(app, report))
			}

			render := renderOBSCleanProjectorsHuman(app, report)

			if app.Options.DryRun {
				report.Note = fmt.Sprintf("Dry-run preview: %d file(s) contain %d orphaned saved_projectors entry(ies). Re-run with --confirm to back up and clean.", report.AffectedFiles, report.TotalProjectors)
				return app.WriteResult(cmd, nil, report, renderOBSCleanProjectorsHuman(app, report))
			}

			nextCmd := "spacepro cast obs-clean-projectors --confirm"
			if strings.TrimSpace(sceneFile) != "" {
				nextCmd = fmt.Sprintf("spacepro cast obs-clean-projectors --scene-file %s --confirm", strings.TrimSpace(sceneFile))
			}
			if err := app.RequireConfirm(
				fmt.Sprintf("back up and remove orphaned saved_projectors from %d OBS scene file(s) (%d projector entry/entries)", report.AffectedFiles, report.TotalProjectors),
				nextCmd,
			); err != nil {
				report.PreviewOnly = true
				report.Note = "Preview only: no OBS scene files were modified. Re-run with --confirm to create timestamped .bak backups and remove saved_projectors."
				return app.WriteFailedResult(cmd, nil, report, err, renderOBSCleanProjectorsHuman(app, report))
			}

			now := time.Now().UTC()
			if hooks.Now != nil {
				now = hooks.Now().UTC()
			}
			stamp := now.Format("20060102-150405")

			for _, item := range pending {
				fRep := &report.Files[item.idx]
				bakPath, err := cleanOBSSceneFile(fRep.Path, item.rawBytes, item.doc, item.origKeys, stamp)
				if err != nil {
					return app.WriteFailedResult(cmd, nil, report, err, render)
				}
				fRep.BackupPath = bakPath
				fRep.Cleaned = true
				fRep.VerifiedReadBack = true
				fRep.PreservedKeyCount = len(item.origKeys) - 1
				report.CleanedFiles++
			}

			report.PreviewOnly = false
			report.Mutated = report.CleanedFiles > 0
			report.Clean = report.CleanedFiles == report.AffectedFiles
			report.Note = fmt.Sprintf("Backed up and cleaned saved_projectors in %d OBS scene file(s); read-back verified.", report.CleanedFiles)
			return app.WriteResult(cmd, nil, report, renderOBSCleanProjectorsHuman(app, report))
		},
	}

	cmd.Flags().StringVar(&sceneFile, "scene-file", "", "Explicit OBS scene collection JSON file to inspect/clean (default: <obs-config>/basic/scenes/*.json)")
	cli.AnnotateMutating(cmd, true)
	return cmd
}

func resolveOBSSceneFiles(hooks Hooks, explicitFile string) ([]string, string, error) {
	if explicitFile != "" {
		st, err := os.Stat(explicitFile)
		if err != nil || st.IsDir() {
			return nil, filepath.Dir(explicitFile), cli.ValidationError(
				"INVALID_SCENE_FILE",
				fmt.Sprintf("--scene-file %q does not exist or is not a regular file.", explicitFile),
			).WithRemediation("Pass an existing OBS scene collection .json file or omit --scene-file to scan basic/scenes/*.json.")
		}
		return []string{explicitFile}, filepath.Dir(explicitFile), nil
	}

	obsDir := hooks.obsConfigDir()
	if strings.TrimSpace(obsDir) == "" {
		return nil, "", cli.RuntimeError("OBS_CONFIG_DIR_UNAVAILABLE", "Cannot determine OBS Studio configuration directory.", nil).
			WithRemediation("Pass --scene-file <path-to-scene.json> explicitly.")
	}
	scenesDir := filepath.Join(obsDir, "basic", "scenes")
	entries, err := hooks.readDir(scenesDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, scenesDir, nil
		}
		return nil, scenesDir, cli.RuntimeError("OBS_SCENES_READ_FAILED", fmt.Sprintf("Cannot read OBS scenes directory %s: %v", scenesDir, err), err)
	}

	var paths []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(strings.ToLower(name), ".json") && !strings.HasSuffix(strings.ToLower(name), ".json.bak") {
			paths = append(paths, filepath.Join(scenesDir, name))
		}
	}
	sort.Strings(paths)
	return paths, scenesDir, nil
}

func inspectOBSSceneFile(hooks Hooks, path string) (OBSProjectorFileReport, []byte, map[string]any, []string) {
	rep := OBSProjectorFileReport{Path: path}
	raw, err := hooks.readFile(path)
	if err != nil {
		rep.ParseError = fmt.Sprintf("read error: %v", err)
		return rep, nil, nil, nil
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var doc map[string]any
	if err := dec.Decode(&doc); err != nil {
		rep.ParseError = fmt.Sprintf("invalid JSON: %v", err)
		return rep, raw, nil, nil
	}

	origKeys := make([]string, 0, len(doc))
	for k := range doc {
		origKeys = append(origKeys, k)
	}
	sort.Strings(origKeys)

	val, exists := doc["saved_projectors"]
	if !exists || val == nil {
		return rep, raw, doc, origKeys
	}

	rep.HasSavedProjectors = true
	switch arr := val.(type) {
	case []any:
		rep.ProjectorCount = len(arr)
		rep.NeedsClean = len(arr) > 0
	default:
		// Non-array non-null saved_projectors value is also malformed/orphaned.
		rep.ProjectorCount = 1
		rep.NeedsClean = true
	}
	return rep, raw, doc, origKeys
}

func cleanOBSSceneFile(path string, origRaw []byte, doc map[string]any, origKeys []string, stamp string) (string, error) {
	// 1. Write timestamped .bak backup BEFORE mutating the scene file.
	bakPath := fmt.Sprintf("%s.%s.bak", path, stamp)
	mode := os.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	if err := os.WriteFile(bakPath, origRaw, mode); err != nil {
		return "", cli.RuntimeError("OBS_BACKUP_FAILED", fmt.Sprintf("Failed to write backup %s: %v", bakPath, err), err)
	}

	// 2. Remove saved_projectors while preserving every other top-level key.
	cleanedDoc := make(map[string]any, len(doc))
	for k, v := range doc {
		if k == "saved_projectors" {
			continue
		}
		cleanedDoc[k] = v
	}

	encoded, err := json.MarshalIndent(cleanedDoc, "", "  ")
	if err != nil {
		return bakPath, cli.RuntimeError("OBS_ENCODE_FAILED", fmt.Sprintf("Failed to encode cleaned OBS JSON %s: %v", path, err), err)
	}
	encoded = append(encoded, '\n')

	// 3. Atomic write (temp file in same directory + rename).
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".obs-scene-*.tmp")
	if err != nil {
		return bakPath, cli.RuntimeError("OBS_WRITE_FAILED", fmt.Sprintf("Failed to create temp scene file in %s: %v", dir, err), err)
	}
	tmpPath := tmp.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return bakPath, cli.RuntimeError("OBS_WRITE_FAILED", fmt.Sprintf("Failed to chmod temp scene file: %v", err), err)
	}
	if _, err := tmp.Write(encoded); err != nil {
		_ = tmp.Close()
		return bakPath, cli.RuntimeError("OBS_WRITE_FAILED", fmt.Sprintf("Failed to write temp scene file: %v", err), err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return bakPath, cli.RuntimeError("OBS_WRITE_FAILED", fmt.Sprintf("Failed to sync temp scene file: %v", err), err)
	}
	if err := tmp.Close(); err != nil {
		return bakPath, cli.RuntimeError("OBS_WRITE_FAILED", fmt.Sprintf("Failed to close temp scene file: %v", err), err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return bakPath, cli.RuntimeError("OBS_WRITE_FAILED", fmt.Sprintf("Failed to replace OBS scene file %s: %v", path, err), err)
	}
	cleanupTmp = false

	// 4. Verify read-back: valid JSON, saved_projectors absent, all other top-level keys preserved.
	verifyRaw, err := os.ReadFile(path)
	if err != nil {
		return bakPath, cli.RuntimeError("OBS_VERIFY_FAILED", fmt.Sprintf("Read-back failed for %s (backup saved at %s): %v", path, bakPath, err), err)
	}
	dec := json.NewDecoder(bytes.NewReader(verifyRaw))
	dec.UseNumber()
	var verifyDoc map[string]any
	if err := dec.Decode(&verifyDoc); err != nil {
		return bakPath, cli.RuntimeError("OBS_VERIFY_FAILED", fmt.Sprintf("Read-back JSON invalid for %s (restore from %s): %v", path, bakPath, err), err)
	}
	if _, stillHas := verifyDoc["saved_projectors"]; stillHas {
		return bakPath, cli.RuntimeError("OBS_VERIFY_FAILED", fmt.Sprintf("Read-back verification failed: saved_projectors still present in %s.", path), nil)
	}
	for _, k := range origKeys {
		if k == "saved_projectors" {
			continue
		}
		if _, ok := verifyDoc[k]; !ok {
			return bakPath, cli.RuntimeError("OBS_VERIFY_FAILED", fmt.Sprintf("Read-back verification failed: key %q missing after cleanup (restore from %s).", k, bakPath), nil)
		}
	}

	return bakPath, nil
}

func renderOBSCleanProjectorsHuman(app *cli.App, r OBSCleanProjectorsReport) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "OBS Orphaned Projectors Check / Cleanup", color)
		if r.ScenesDir != "" {
			cli.PrintKV(w, "Scenes dir", app.Redact(r.ScenesDir))
		}
		cli.PrintKV(w, "Scanned files", fmt.Sprintf("%d", r.ScannedFiles))
		cli.PrintKV(w, "Affected files", fmt.Sprintf("%d (%d saved_projectors entries)", r.AffectedFiles, r.TotalProjectors))
		cli.PrintKV(w, "Mutated", fmt.Sprintf("%t (cleaned=%d)", r.Mutated, r.CleanedFiles))

		if len(r.Files) > 0 {
			rows := make([][]string, 0, len(r.Files))
			for _, f := range r.Files {
				status := "OK"
				switch {
				case f.ParseError != "":
					status = "ERROR"
				case f.Cleaned:
					status = "CLEANED"
				case f.NeedsClean:
					status = "ORPHANED"
				}
				rows = append(rows, []string{
					cli.Badge(status, color),
					filepath.Base(f.Path),
					fmt.Sprintf("%d", f.ProjectorCount),
					filepath.Base(f.BackupPath),
				})
			}
			cli.PrintTable(w, []string{"STATUS", "SCENE FILE", "PROJECTORS", "BACKUP"}, rows)
		}
		if r.Note != "" {
			cli.PrintHint(w, r.Note, color)
		}
	}
}
