package qa

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Check is one named assertion in a gallery build/verify report.
type Check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
}

// PlannedAction describes one filesystem/tool action in --dry-run output.
type PlannedAction struct {
	Kind   string `json:"kind"` // mkdir | copy | thumbnail | thumbnail-skip | write-html | write-index-json
	From   string `json:"from,omitempty"`
	To     string `json:"to,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// GalleryBuildResult is the Envelope data for `spacepro qa gallery build`.
type GalleryBuildResult struct {
	DryRun          bool            `json:"dry_run"`
	CheckOnly       bool            `json:"check_only"`
	ManifestPath    string          `json:"manifest_path"`
	Workdir         string          `json:"workdir"`
	OutDir          string          `json:"out_dir"`
	Title           string          `json:"title"`
	Apps            int             `json:"apps"`
	Media           int             `json:"media"`
	Images          int             `json:"images"`
	Videos          int             `json:"videos"`
	OtherMedia      int             `json:"other_media"`
	Thumbnails      int             `json:"thumbnails"`
	ThumbnailTool   string          `json:"thumbnail_tool,omitempty"`
	Categories      map[string]int  `json:"categories"`
	HTMLPath        string          `json:"html_path,omitempty"`
	HTMLBytes       int64           `json:"html_bytes,omitempty"`
	HTMLSHA256      string          `json:"html_sha256,omitempty"`
	IndexJSONPath   string          `json:"index_json_path,omitempty"`
	IndexJSONBytes  int64           `json:"index_json_bytes,omitempty"`
	IndexJSONSHA256 string          `json:"index_json_sha256,omitempty"`
	Checks          []Check         `json:"checks"`
	Planned         []PlannedAction `json:"planned,omitempty"`
	Warnings        []string        `json:"warnings,omitempty"`
	Gallery         *GalleryIndex   `json:"gallery,omitempty"`
}

// GalleryIndex is the deterministic index.json artifact.
type GalleryIndex struct {
	SchemaVersion string         `json:"schema_version"`
	Generator     string         `json:"generator"`
	Title         string         `json:"title"`
	Subtitle      string         `json:"subtitle,omitempty"`
	Date          string         `json:"date,omitempty"`
	Counts        GalleryCounts  `json:"counts"`
	Categories    map[string]int `json:"categories"`
	Apps          []AppIndex     `json:"apps"`
}

// GalleryCounts summarizes media kinds.
type GalleryCounts struct {
	Apps       int `json:"apps"`
	Media      int `json:"media"`
	Images     int `json:"images"`
	Videos     int `json:"videos"`
	OtherMedia int `json:"other_media"`
	Thumbnails int `json:"thumbnails"`
}

// AppIndex is one app section in index.json.
type AppIndex struct {
	ID             string       `json:"id"`
	Name           string       `json:"name"`
	SourceCategory string       `json:"source_category"`
	CategoryLabel  string       `json:"source_category_label"`
	Description    string       `json:"description,omitempty"`
	Media          []MediaIndex `json:"media"`
}

// MediaIndex is one media item in index.json. Paths are relative to the out dir.
type MediaIndex struct {
	ID                  string `json:"id"`
	Title               string `json:"title"`
	Caption             string `json:"caption,omitempty"`
	SourceCategory      string `json:"source_category"`
	SourceCategoryLabel string `json:"source_category_label"`
	Kind                string `json:"kind"`
	SourceFile          string `json:"source_file"`
	AssetPath           string `json:"asset_path"`
	ThumbPath           string `json:"thumb_path,omitempty"`
	SHA256              string `json:"sha256"`
	Bytes               int64  `json:"bytes"`
	Width               int    `json:"width,omitempty"`
	Height              int    `json:"height,omitempty"`
	ThumbSHA256         string `json:"thumb_sha256,omitempty"`
	ThumbBytes          int64  `json:"thumb_bytes,omitempty"`
}

// BuildOptions configures one gallery build invocation.
type BuildOptions struct {
	ManifestPath string
	OutDir       string
	Workdir      string
	ThumbWidth   int
	CheckOnly    bool
	DryRun       bool
	Runner       cli.CommandRunner
}

type mediaPlan struct {
	app        *AppManifest
	appIndex   int
	appSlug    string
	item       *MediaManifest
	mi         int
	category   string
	label      string
	srcAbs     string
	srcRel     string
	sha        string
	size       int64
	isImage    bool
	kind       string
	width      int
	height     int
	assetRel   string
	thumbRel   string
	assetName  string
	thumbSHA   string
	thumbBytes int64
}

type appPlan struct {
	app   *AppManifest
	index int
	slug  string
	cat   string
	label string
	items []*mediaPlan
}

// RunGalleryBuild validates the manifest and either checks, plans (dry-run),
// or materializes the gallery. It returns a populated result and a *cli.CLIError
// for validation/assertion failures (the result carries the report for the
// failure Envelope).
func RunGalleryBuild(ctx context.Context, opts BuildOptions) (*GalleryBuildResult, error) {
	res := &GalleryBuildResult{
		Categories: map[string]int{},
		Checks:     []Check{},
		Planned:    []PlannedAction{},
		Warnings:   []string{},
	}
	addCheck := func(name string, ok bool, detail string) {
		res.Checks = append(res.Checks, Check{Name: name, OK: ok, Detail: detail})
	}
	failures := []string{}
	fail := func(name, detail string) {
		addCheck(name, false, detail)
		failures = append(failures, name+": "+detail)
	}

	if strings.TrimSpace(opts.ManifestPath) == "" {
		return res, cli.ValidationError("GALLERY_MANIFEST_REQUIRED", "--manifest is required (gallery.yaml or gallery.json).")
	}
	if strings.TrimSpace(opts.OutDir) == "" {
		return res, cli.ValidationError("GALLERY_OUT_REQUIRED", "--out <dir> is required for the generated gallery.")
	}
	if opts.ThumbWidth < 0 {
		return res, cli.ValidationError("GALLERY_THUMB_WIDTH", "--thumb-width must be zero (disabled) or a positive pixel width.")
	}

	manifest, err := LoadManifest(opts.ManifestPath)
	if err != nil {
		return res, cli.ValidationError("GALLERY_MANIFEST_INVALID", err.Error()).
			WithRemediation("Use the documented manifest schema in docs/QA_GALLERY.md (apps[].media[].file with category labels).")
	}
	manifestAbs, err := filepath.Abs(opts.ManifestPath)
	if err != nil {
		return res, cli.ValidationError("GALLERY_MANIFEST_PATH", fmt.Sprintf("Cannot resolve manifest path: %v", err))
	}
	assetRoot := strings.TrimSpace(opts.Workdir)
	if assetRoot == "" {
		assetRoot = filepath.Dir(manifestAbs)
	}
	assetRootAbs, err := filepath.Abs(assetRoot)
	if err != nil {
		return res, cli.ValidationError("GALLERY_WORKDIR_INVALID", fmt.Sprintf("Cannot resolve --workdir: %v", err))
	}
	outAbs, err := filepath.Abs(opts.OutDir)
	if err != nil {
		return res, cli.ValidationError("GALLERY_OUT_INVALID", fmt.Sprintf("Cannot resolve --out: %v", err))
	}
	if st, statErr := os.Stat(outAbs); statErr == nil && !st.IsDir() {
		return res, cli.ValidationError("GALLERY_OUT_NOT_DIR", fmt.Sprintf("--out %q exists and is not a directory.", outAbs))
	}

	res.ManifestPath = manifestAbs
	res.Workdir = assetRootAbs
	res.OutDir = outAbs
	res.CheckOnly = opts.CheckOnly
	res.DryRun = opts.DryRun
	res.Title = firstNonEmpty(manifest.Title, "QA Gallery")

	if len(manifest.Apps) == 0 {
		fail("manifest_apps", "manifest must declare at least one app")
	}

	// sips is the only optional host tool; absence disables thumbnails.
	sipsPath, sipsErr := opts.Runner.LookPath("sips")
	sipsAvailable := sipsErr == nil && sipsPath != ""
	if opts.ThumbWidth > 0 && !sipsAvailable {
		res.Warnings = append(res.Warnings, "sips not found on PATH; thumbnails skipped (originals are still copied).")
	}
	if sipsAvailable && opts.ThumbWidth > 0 {
		res.ThumbnailTool = "sips"
	}

	apps := make([]*appPlan, 0, len(manifest.Apps))
	index := &GalleryIndex{
		SchemaVersion: GallerySchemaVersion,
		Generator:     "spacepro qa gallery build",
		Title:         res.Title,
		Subtitle:      strings.TrimSpace(manifest.Subtitle),
		Date:          strings.TrimSpace(manifest.Date),
		Categories:    map[string]int{},
		Apps:          []AppIndex{},
	}

	totalMedia, totalImages, totalVideos, totalOther := 0, 0, 0, 0
	declaredMedia := 0
	seenSlugs := map[string]bool{}

	for ai := range manifest.Apps {
		app := &manifest.Apps[ai]
		appName := firstNonEmpty(app.Name, app.ID)
		if appName == "" {
			fail("app_identity", fmt.Sprintf("app #%d has neither id nor name", ai+1))
			continue
		}
		// Allocate a unique slug: keep the natural slug as the base and on
		// collision try base-2, base-3, ... re-checking the seen set each time.
		// A one-shot suffix could itself equal an earlier app's natural slug
		// (e.g. ids x-3, x, x), which would make two apps share asset paths.
		baseSlug := slugifyAsset(firstNonEmpty(app.ID, app.Name))
		if baseSlug == "" {
			baseSlug = fmt.Sprintf("app-%d", ai+1)
		}
		slug := baseSlug
		for n := 2; seenSlugs[slug]; n++ {
			slug = fmt.Sprintf("%s-%d", baseSlug, n)
		}
		seenSlugs[slug] = true

		cat, ok := NormalizeCategory(firstNonEmpty(app.Category, app.SourceCategory))
		if !ok {
			fail("source_category", fmt.Sprintf("app %q has missing or invalid source category %q (allowed: real-device/真机, desktop/桌面, render/渲染, composite/合成)", appName, app.Category))
		}
		if len(app.Media) == 0 {
			fail("app_media_count", fmt.Sprintf("app %q declares no media items", appName))
		}

		ap := &appPlan{app: app, index: ai, slug: slug, cat: cat, label: CategoryLabels[cat]}
		appIndex := AppIndex{
			ID:             slug,
			Name:           appName,
			SourceCategory: cat,
			CategoryLabel:  CategoryLabels[cat],
			Description:    strings.TrimSpace(app.Description),
			Media:          []MediaIndex{},
		}

		for mi := range app.Media {
			m := &app.Media[mi]
			declaredMedia++
			srcRel := strings.TrimSpace(m.File)
			if srcRel == "" {
				fail("media_file", fmt.Sprintf("app %q media #%d has empty file", appName, mi+1))
				continue
			}
			srcAbs := filepath.Join(assetRootAbs, filepath.FromSlash(srcRel))
			st, statErr := os.Stat(srcAbs)
			if statErr != nil || !st.Mode().IsRegular() {
				fail("media_file_exists", fmt.Sprintf("%s: %v", srcRel, statErr))
				continue
			}
			mcat, mok := NormalizeCategory(firstNonEmpty(m.Category, app.Category, app.SourceCategory))
			if !mok {
				fail("source_category", fmt.Sprintf("media %q (%s) has missing or invalid source category %q", m.Title, srcRel, m.Category))
				continue
			}
			sum, hashErr := hashFileSHA256(srcAbs)
			if hashErr != nil {
				fail("media_hash", fmt.Sprintf("%s: %v", srcRel, hashErr))
				continue
			}
			ext := strings.ToLower(filepath.Ext(srcRel))
			isImage := isImageExtension(ext)
			kind := mediaKind(ext, m.Kind)
			width, height := imageDimensions(srcAbs, isImage)
			base := strings.TrimSuffix(filepath.Base(srcRel), filepath.Ext(srcRel))
			assetName := fmt.Sprintf("%02d-%s%s", mi+1, slugifyAsset(base), ext)
			assetRel := filepath.ToSlash(filepath.Join("assets", slug, assetName))
			thumbRel := filepath.ToSlash(filepath.Join("thumbs", slug, assetName))
			title := firstNonEmpty(m.Title, base)

			mp := &mediaPlan{
				app: app, appIndex: ai, appSlug: slug, item: m, mi: mi,
				category: mcat, label: CategoryLabels[mcat],
				srcAbs: srcAbs, srcRel: filepath.ToSlash(srcRel),
				sha: sum, size: st.Size(), isImage: isImage, kind: kind,
				width: width, height: height,
				assetRel: assetRel, thumbRel: thumbRel, assetName: assetName,
			}
			ap.items = append(ap.items, mp)

			appIndex.Media = append(appIndex.Media, MediaIndex{
				ID:                  fmt.Sprintf("%s-m%02d", slug, mi+1),
				Title:               title,
				Caption:             strings.TrimSpace(m.Caption),
				SourceCategory:      mcat,
				SourceCategoryLabel: CategoryLabels[mcat],
				Kind:                kind,
				SourceFile:          filepath.ToSlash(srcRel),
				AssetPath:           assetRel,
				ThumbPath:           "",
				SHA256:              sum,
				Bytes:               st.Size(),
				Width:               width,
				Height:              height,
			})

			totalMedia++
			index.Categories[mcat]++
			res.Categories[mcat]++
			switch kind {
			case "image":
				totalImages++
			case "video":
				totalVideos++
			default:
				totalOther++
			}
		}

		index.Apps = append(index.Apps, appIndex)
		apps = append(apps, ap)
	}

	res.Apps = len(manifest.Apps)
	res.Media = declaredMedia
	res.Images = totalImages
	res.Videos = totalVideos
	res.OtherMedia = totalOther
	index.Counts = GalleryCounts{Apps: len(index.Apps), Media: totalMedia, Images: totalImages, Videos: totalVideos, OtherMedia: totalOther}

	addCheck("manifest_counts", len(manifest.Apps) > 0 && declaredMedia > 0,
		fmt.Sprintf("apps=%d media=%d images=%d videos=%d", res.Apps, res.Media, totalImages, totalVideos))
	addCheck("media_files_exist", !checkFailed(res.Checks, "media_file_exists", "media_file"),
		fmt.Sprintf("%d referenced media file(s) present under %s", totalMedia, assetRootAbs))
	addCheck("source_categories_complete", !checkFailed(res.Checks, "source_category"),
		fmt.Sprintf("categories: %s", formatCategoryCounts(res.Categories)))
	addCheck("media_hashes", !checkFailed(res.Checks, "media_hash"),
		fmt.Sprintf("sha256 computed for %d media file(s)", totalMedia))

	if len(failures) > 0 {
		res.Gallery = index
		return res, cli.ValidationError("GALLERY_ASSERT_FAILED",
			fmt.Sprintf("Gallery manifest assertions failed with %d issue(s).", len(failures))).
			WithRemediation("Fix the manifest/media paths/categories listed in data.checks, then re-run the build.")
	}

	// --check: validate only; additionally verify an existing output if present.
	if opts.CheckOnly {
		if err := verifyExistingOutput(outAbs, index, res, addCheck); err != nil {
			return res, err
		}
		res.Gallery = index
		return res, nil
	}

	// --dry-run: emit the deterministic plan without touching the output dir.
	if opts.DryRun {
		res.Planned = buildPlan(outAbs, apps, opts.ThumbWidth, sipsAvailable)
		addCheck("dry_run_plan", true, fmt.Sprintf("%d planned action(s); no files written", len(res.Planned)))
		res.Gallery = index
		return res, nil
	}

	// Real build: materialize directories, copies, thumbnails, index and HTML.
	if err := os.MkdirAll(outAbs, 0o755); err != nil {
		return res, cli.RuntimeError("GALLERY_OUT_MKDIR_FAILED", fmt.Sprintf("Cannot create output dir %s: %v", outAbs, err), err)
	}
	for _, ap := range apps {
		if err := os.MkdirAll(filepath.Join(outAbs, "assets", ap.slug), 0o755); err != nil {
			return res, cli.RuntimeError("GALLERY_ASSET_MKDIR_FAILED", err.Error(), err)
		}
		if opts.ThumbWidth > 0 && sipsAvailable {
			if err := os.MkdirAll(filepath.Join(outAbs, "thumbs", ap.slug), 0o755); err != nil {
				return res, cli.RuntimeError("GALLERY_THUMB_MKDIR_FAILED", err.Error(), err)
			}
		}
	}

	thumbCount := 0
	for _, ap := range apps {
		for _, mp := range ap.items {
			dstAbs := filepath.Join(outAbs, filepath.FromSlash(mp.assetRel))
			if err := copyFileVerified(mp.srcAbs, dstAbs, mp.sha); err != nil {
				return res, cli.RuntimeError("GALLERY_COPY_FAILED", fmt.Sprintf("copy %s -> %s: %v", mp.srcRel, mp.assetRel, err), err)
			}
			// Hash the destination independently to prove the copy is intact.
			dstSum, err := hashFileSHA256(dstAbs)
			if err != nil || !strings.EqualFold(dstSum, mp.sha) {
				return res, cli.RuntimeError("GALLERY_COPY_HASH_MISMATCH",
					fmt.Sprintf("Copied asset hash mismatch for %s (source %s, copy %s).", mp.assetRel, mp.sha, dstSum), nil)
			}

			if mp.isImage && opts.ThumbWidth > 0 && sipsAvailable {
				thumbAbs := filepath.Join(outAbs, filepath.FromSlash(mp.thumbRel))
				thumbErr := runSipsThumbnail(ctx, opts.Runner, mp.srcAbs, thumbAbs, opts.ThumbWidth)
				if thumbErr != nil {
					res.Warnings = append(res.Warnings, fmt.Sprintf("thumbnail for %s skipped: %v", mp.srcRel, thumbErr))
					continue
				}
				if st, statErr := os.Stat(thumbAbs); statErr == nil && st.Mode().IsRegular() {
					tsum, _ := hashFileSHA256(thumbAbs)
					mp.thumbSHA = tsum
					mp.thumbBytes = st.Size()
					thumbCount++
					// Mirror thumbnail metadata into the index model.
					for ai := range index.Apps {
						if index.Apps[ai].ID != ap.slug {
							continue
						}
						for mi := range index.Apps[ai].Media {
							if index.Apps[ai].Media[mi].ID == fmt.Sprintf("%s-m%02d", ap.slug, mp.mi+1) {
								index.Apps[ai].Media[mi].ThumbPath = mp.thumbRel
								index.Apps[ai].Media[mi].ThumbSHA256 = tsum
								index.Apps[ai].Media[mi].ThumbBytes = st.Size()
							}
						}
					}
				} else {
					res.Warnings = append(res.Warnings, fmt.Sprintf("thumbnail for %s produced no file; skipped", mp.srcRel))
				}
			}
		}
	}
	// Defense in depth: re-hash every destination asset against the FINAL
	// index record after the whole copy loop. Per-copy verification only proves
	// each copy matched its own source at copy time; if two plans ever share an
	// AssetPath, the later copy overwrites the earlier and this final pass
	// catches the divergence as GALLERY_COPY_HASH_MISMATCH instead of reporting
	// a successful build with a corrupted index.
	for _, app := range index.Apps {
		for _, m := range app.Media {
			dstAbs := filepath.Join(outAbs, filepath.FromSlash(m.AssetPath))
			dstSum, err := hashFileSHA256(dstAbs)
			if err != nil || !strings.EqualFold(dstSum, m.SHA256) {
				return res, cli.RuntimeError("GALLERY_COPY_HASH_MISMATCH",
					fmt.Sprintf("Final asset hash mismatch for %s (index sha %s, disk sha %s); a same-path overwrite may have occurred.",
						m.AssetPath, m.SHA256, dstSum), nil)
			}
		}
	}

	res.Thumbnails = thumbCount
	index.Counts.Thumbnails = thumbCount

	indexBytes, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return res, cli.RuntimeError("GALLERY_INDEX_ENCODE_FAILED", err.Error(), err)
	}
	indexBytes = append(indexBytes, '\n')
	indexPath := filepath.Join(outAbs, "index.json")
	if err := os.WriteFile(indexPath, indexBytes, 0o644); err != nil {
		return res, cli.RuntimeError("GALLERY_INDEX_WRITE_FAILED", err.Error(), err)
	}
	res.IndexJSONPath = indexPath
	res.IndexJSONBytes = int64(len(indexBytes))
	res.IndexJSONSHA256, _ = sha256Hex(indexBytes)

	htmlBytes, err := renderGalleryHTML(index)
	if err != nil {
		return res, cli.RuntimeError("GALLERY_HTML_RENDER_FAILED", err.Error(), err)
	}
	htmlPath := filepath.Join(outAbs, "index.html")
	if err := os.WriteFile(htmlPath, htmlBytes, 0o644); err != nil {
		return res, cli.RuntimeError("GALLERY_HTML_WRITE_FAILED", err.Error(), err)
	}
	res.HTMLPath = htmlPath
	res.HTMLBytes = int64(len(htmlBytes))
	res.HTMLSHA256, _ = sha256Hex(htmlBytes)

	// Post-build structural and consistency assertions.
	addCheck("output_files_written", true, "index.html and index.json written")
	addCheck("asset_hash_match", true, fmt.Sprintf("%d copied asset(s) match source sha256", totalMedia))
	addCheck("thumbnail_policy", true, fmt.Sprintf("%d thumbnail(s) generated via %s; %d image(s) without thumb",
		thumbCount, thumbnailToolName(sipsAvailable, opts.ThumbWidth), countImagesWithoutThumb(apps, thumbCount)))
	if err := assertIndexConsistent(indexPath, index, res, addCheck); err != nil {
		return res, err
	}
	if err := assertHTMLStructure(htmlBytes, index, addCheck); err != nil {
		return res, err
	}

	res.Gallery = index
	return res, nil
}

// thumbnailToolName reports the thumbnail backend used for the report.
func thumbnailToolName(sipsAvailable bool, width int) string {
	if width > 0 && sipsAvailable {
		return "sips"
	}
	return "none"
}

func countImagesWithoutThumb(apps []*appPlan, thumbCount int) int {
	images := 0
	for _, ap := range apps {
		for _, mp := range ap.items {
			if mp.isImage {
				images++
			}
		}
	}
	return images - thumbCount
}

func checkFailed(checks []Check, names ...string) bool {
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	for _, c := range checks {
		if want[c.Name] && !c.OK {
			return true
		}
	}
	return false
}

func formatCategoryCounts(counts map[string]int) string {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", k, counts[k]))
	}
	return strings.Join(parts, ", ")
}

// verifyExistingOutput checks an existing --out gallery against the model
// freshly planned from the current manifest. It verifies the on-disk index.json
// is a field-level match for the manifest-derived model, re-hashes every asset
// at the NEW model's path against the current source SHA-256, checks recorded
// thumbnails, and confirms index.html exists and references the current
// sections/assets. Any drift fails with GALLERY_CHECK_FAILED (exit 2).
func verifyExistingOutput(outAbs string, fresh *GalleryIndex, res *GalleryBuildResult, addCheck func(string, bool, string)) error {
	indexPath := filepath.Join(outAbs, "index.json")
	data, err := os.ReadFile(indexPath)
	if err != nil {
		addCheck("existing_output", true, "no existing index.json; manifest validation only")
		return nil
	}
	var existing GalleryIndex
	if err := json.Unmarshal(data, &existing); err != nil {
		addCheck("existing_index_matches", false, "existing index.json is invalid: "+err.Error())
		return cli.ValidationError("GALLERY_CHECK_FAILED", "Existing output index.json cannot be parsed.").
			WithRemediation("Run `spacepro qa gallery build` without --check to regenerate the gallery.")
	}

	// Thumbnail metadata is only produced in the build path; merge the recorded
	// thumb fields onto the fresh model so the HTML render comparison below
	// mirrors a real build (image cards point at thumbs/ when present).
	mergeExistingThumbMetadata(fresh, &existing)

	diffs := compareGalleryIndex(&existing, fresh)
	addCheck("existing_index_matches", len(diffs) == 0, syncIndexDetail(fresh, diffs))

	assetProblems, thumbProblems := verifyExistingAssets(outAbs, fresh, &existing)
	assetTotal := 0
	for _, app := range fresh.Apps {
		assetTotal += len(app.Media)
	}
	addCheck("existing_assets_present", assetProblems == 0 && thumbProblems == 0,
		fmt.Sprintf("%d/%d planned asset(s) match current manifest source hashes; %d thumbnail problem(s)",
			assetTotal-assetProblems, assetTotal, thumbProblems))

	htmlOK, htmlDetail := verifyExistingHTML(outAbs, fresh)
	addCheck("existing_html_matches", htmlOK, htmlDetail)

	if len(diffs) > 0 || assetProblems > 0 || thumbProblems > 0 || !htmlOK {
		return cli.ValidationError("GALLERY_CHECK_FAILED", "--check found the existing gallery out of sync with the manifest.").
			WithRemediation("Run `spacepro qa gallery build --manifest ... --out ...` to rebuild idempotently.")
	}
	return nil
}

// mergeExistingThumbMetadata copies recorded thumbnail fields from the existing
// index onto matching fresh media records (matched by app/media id).
func mergeExistingThumbMetadata(fresh, existing *GalleryIndex) {
	thumbs := map[string]MediaIndex{}
	for _, app := range existing.Apps {
		for _, m := range app.Media {
			thumbs[app.ID+"\x00"+m.ID] = m
		}
	}
	for i := range fresh.Apps {
		for j := range fresh.Apps[i].Media {
			m := &fresh.Apps[i].Media[j]
			if old, ok := thumbs[fresh.Apps[i].ID+"\x00"+m.ID]; ok {
				m.ThumbPath = old.ThumbPath
				m.ThumbSHA256 = old.ThumbSHA256
				m.ThumbBytes = old.ThumbBytes
			}
		}
	}
}

// compareGalleryIndex returns human-readable differences between the on-disk
// index and the freshly built manifest model. Build-path-only thumbnail
// metadata and counts.thumbnails are excluded; thumb files are verified
// separately by verifyExistingAssets.
func compareGalleryIndex(existing, fresh *GalleryIndex) []string {
	var diffs []string
	addDiff := func(format string, args ...any) {
		diffs = append(diffs, fmt.Sprintf(format, args...))
	}
	if existing.SchemaVersion != fresh.SchemaVersion {
		addDiff("schema_version: existing %q vs manifest %q", existing.SchemaVersion, fresh.SchemaVersion)
	}
	if existing.Title != fresh.Title {
		addDiff("title: existing %q vs manifest %q", existing.Title, fresh.Title)
	}
	if existing.Subtitle != fresh.Subtitle {
		addDiff("subtitle: existing %q vs manifest %q", existing.Subtitle, fresh.Subtitle)
	}
	if existing.Date != fresh.Date {
		addDiff("date: existing %q vs manifest %q", existing.Date, fresh.Date)
	}
	if existing.Counts.Apps != fresh.Counts.Apps || existing.Counts.Media != fresh.Counts.Media ||
		existing.Counts.Images != fresh.Counts.Images || existing.Counts.Videos != fresh.Counts.Videos ||
		existing.Counts.OtherMedia != fresh.Counts.OtherMedia {
		addDiff("counts: existing apps=%d media=%d images=%d videos=%d other=%d vs manifest apps=%d media=%d images=%d videos=%d other=%d",
			existing.Counts.Apps, existing.Counts.Media, existing.Counts.Images, existing.Counts.Videos, existing.Counts.OtherMedia,
			fresh.Counts.Apps, fresh.Counts.Media, fresh.Counts.Images, fresh.Counts.Videos, fresh.Counts.OtherMedia)
	}
	if len(existing.Apps) != len(fresh.Apps) {
		addDiff("apps: existing %d vs manifest %d", len(existing.Apps), len(fresh.Apps))
	}
	for i := 0; i < len(existing.Apps) && i < len(fresh.Apps); i++ {
		ea, fa := existing.Apps[i], fresh.Apps[i]
		ap := fmt.Sprintf("app[%d]", i+1)
		if ea.ID != fa.ID {
			addDiff("%s id/slug: existing %q vs manifest %q", ap, ea.ID, fa.ID)
		}
		if ea.Name != fa.Name {
			addDiff("%s name: existing %q vs manifest %q", ap, ea.Name, fa.Name)
		}
		if ea.SourceCategory != fa.SourceCategory {
			addDiff("%s source_category: existing %q vs manifest %q", ap, ea.SourceCategory, fa.SourceCategory)
		}
		if ea.CategoryLabel != fa.CategoryLabel {
			addDiff("%s source_category_label: existing %q vs manifest %q", ap, ea.CategoryLabel, fa.CategoryLabel)
		}
		if ea.Description != fa.Description {
			addDiff("%s description: existing %q vs manifest %q", ap, ea.Description, fa.Description)
		}
		if len(ea.Media) != len(fa.Media) {
			addDiff("%s media count: existing %d vs manifest %d", ap, len(ea.Media), len(fa.Media))
		}
		for j := 0; j < len(ea.Media) && j < len(fa.Media); j++ {
			em, fm := ea.Media[j], fa.Media[j]
			mp := fmt.Sprintf("%s media[%d]", ap, j+1)
			if em.ID != fm.ID {
				addDiff("%s id: existing %q vs manifest %q", mp, em.ID, fm.ID)
			}
			if em.Title != fm.Title {
				addDiff("%s title: existing %q vs manifest %q", mp, em.Title, fm.Title)
			}
			if em.Caption != fm.Caption {
				addDiff("%s caption: existing %q vs manifest %q", mp, em.Caption, fm.Caption)
			}
			if em.SourceCategory != fm.SourceCategory {
				addDiff("%s source_category: existing %q vs manifest %q", mp, em.SourceCategory, fm.SourceCategory)
			}
			if em.SourceCategoryLabel != fm.SourceCategoryLabel {
				addDiff("%s source_category_label: existing %q vs manifest %q", mp, em.SourceCategoryLabel, fm.SourceCategoryLabel)
			}
			if em.Kind != fm.Kind {
				addDiff("%s kind: existing %q vs manifest %q", mp, em.Kind, fm.Kind)
			}
			if em.SourceFile != fm.SourceFile {
				addDiff("%s source_file: existing %q vs manifest %q", mp, em.SourceFile, fm.SourceFile)
			}
			if em.AssetPath != fm.AssetPath {
				addDiff("%s asset_path: existing %q vs manifest %q", mp, em.AssetPath, fm.AssetPath)
			}
			if !strings.EqualFold(em.SHA256, fm.SHA256) {
				addDiff("%s sha256: existing index %s vs current source %s", mp, em.SHA256, fm.SHA256)
			}
			if em.Bytes != fm.Bytes {
				addDiff("%s bytes: existing %d vs current source %d", mp, em.Bytes, fm.Bytes)
			}
			if em.Width != fm.Width {
				addDiff("%s width: existing %d vs %d", mp, em.Width, fm.Width)
			}
			if em.Height != fm.Height {
				addDiff("%s height: existing %d vs %d", mp, em.Height, fm.Height)
			}
		}
	}
	return diffs
}

func syncIndexDetail(fresh *GalleryIndex, diffs []string) string {
	if len(diffs) == 0 {
		return fmt.Sprintf("existing index.json matches current manifest: apps=%d media=%d", fresh.Counts.Apps, fresh.Counts.Media)
	}
	limit := len(diffs)
	if limit > 6 {
		limit = 6
	}
	detail := fmt.Sprintf("%d manifest sync difference(s): %s", len(diffs), strings.Join(diffs[:limit], "; "))
	if len(diffs) > limit {
		detail += fmt.Sprintf("; ... (+%d more)", len(diffs)-limit)
	}
	return detail
}

// verifyExistingAssets re-hashes every asset at the fresh model's AssetPath
// against the fresh (current source) SHA-256, and checks recorded thumbnail
// files against the existing index's thumb hashes. It returns problem counts.
func verifyExistingAssets(outAbs string, fresh, existing *GalleryIndex) (assetProblems, thumbProblems int) {
	for _, app := range fresh.Apps {
		for _, m := range app.Media {
			assetPath := filepath.Join(outAbs, filepath.FromSlash(m.AssetPath))
			st, statErr := os.Stat(assetPath)
			if statErr != nil || !st.Mode().IsRegular() {
				assetProblems++
				continue
			}
			sum, hashErr := hashFileSHA256(assetPath)
			if hashErr != nil || !strings.EqualFold(sum, m.SHA256) {
				assetProblems++
			}
		}
	}
	for _, app := range existing.Apps {
		for _, m := range app.Media {
			if strings.TrimSpace(m.ThumbPath) == "" {
				continue
			}
			thumbPath := filepath.Join(outAbs, filepath.FromSlash(m.ThumbPath))
			st, statErr := os.Stat(thumbPath)
			if statErr != nil || !st.Mode().IsRegular() {
				thumbProblems++
				continue
			}
			sum, hashErr := hashFileSHA256(thumbPath)
			if hashErr != nil || (m.ThumbSHA256 != "" && !strings.EqualFold(sum, m.ThumbSHA256)) {
				thumbProblems++
			}
		}
	}
	return assetProblems, thumbProblems
}

// verifyExistingHTML confirms index.html exists and is either the exact
// deterministic render of the synced model or at least contains every current
// app section and asset reference.
func verifyExistingHTML(outAbs string, fresh *GalleryIndex) (bool, string) {
	htmlPath := filepath.Join(outAbs, "index.html")
	raw, err := os.ReadFile(htmlPath)
	if err != nil {
		return false, "index.html missing or unreadable: " + err.Error()
	}
	expected, err := renderGalleryHTML(fresh)
	if err != nil {
		return false, "cannot render expected index.html: " + err.Error()
	}
	if bytes.Equal(raw, expected) {
		return true, "index.html is the deterministic render of the current manifest model"
	}
	s := string(raw)
	missing := []string{}
	for _, app := range fresh.Apps {
		if !strings.Contains(s, `id="app-`+app.ID+`"`) {
			missing = append(missing, "app section "+app.ID)
		}
		for _, m := range app.Media {
			if !strings.Contains(s, m.AssetPath) {
				missing = append(missing, "asset ref "+m.AssetPath)
			}
		}
	}
	if len(missing) == 0 {
		return true, "index.html contains all current app sections and asset references (bytes differ from the current render)"
	}
	return false, "index.html stale; missing: " + strings.Join(missing, ", ")
}

func assertIndexConsistent(indexPath string, index *GalleryIndex, res *GalleryBuildResult, addCheck func(string, bool, string)) error {
	data, err := os.ReadFile(indexPath)
	if err != nil {
		return cli.RuntimeError("GALLERY_INDEX_VERIFY_FAILED", err.Error(), err)
	}
	var reparsed GalleryIndex
	if err := json.Unmarshal(data, &reparsed); err != nil {
		addCheck("index_json_valid", false, err.Error())
		return cli.RuntimeError("GALLERY_INDEX_VERIFY_FAILED", "written index.json is not valid JSON", err)
	}
	ok := reparsed.Counts.Apps == index.Counts.Apps && reparsed.Counts.Media == index.Counts.Media
	addCheck("index_json_valid", ok, fmt.Sprintf("index.json reports apps=%d media=%d", reparsed.Counts.Apps, reparsed.Counts.Media))
	if !ok {
		return cli.ValidationError("GALLERY_ASSERT_FAILED", "index.json counts do not match the built model.")
	}
	return nil
}

func assertHTMLStructure(html []byte, index *GalleryIndex, addCheck func(string, bool, string)) error {
	s := string(html)
	required := []string{
		`id="lightbox"`, `role="dialog"`, `aria-pressed`, `ArrowLeft`, `ArrowRight`,
		`Escape`, `prefers-reduced-motion`, `id="filter-bar"`,
	}
	missing := []string{}
	for _, token := range required {
		if !strings.Contains(s, token) {
			missing = append(missing, token)
		}
	}
	hasVideo, hasFile := false, false
	for _, app := range index.Apps {
		if !strings.Contains(s, `id="app-`+app.ID+`"`) {
			missing = append(missing, "app section "+app.ID)
		}
		for _, m := range app.Media {
			if !strings.Contains(s, m.AssetPath) {
				missing = append(missing, "asset ref "+m.AssetPath)
			}
			switch m.Kind {
			case "video":
				hasVideo = true
			case "file":
				hasFile = true
			}
		}
	}
	if hasVideo && !strings.Contains(s, "<video") {
		missing = append(missing, "video element for video-kind media")
	}
	if hasFile && !strings.Contains(s, "download") {
		missing = append(missing, "download link for file-kind media")
	}
	ok := len(missing) == 0
	addCheck("html_structure", ok, map[bool]string{true: "accessible lightbox, filters, keyboard nav and all app/media references present", false: "missing: " + strings.Join(missing, ", ")}[ok])
	if !ok {
		return cli.ValidationError("GALLERY_HTML_ASSERT_FAILED", "Generated HTML failed structural self-check: "+strings.Join(missing, ", "))
	}
	return nil
}

func buildPlan(outAbs string, apps []*appPlan, thumbWidth int, sipsAvailable bool) []PlannedAction {
	plan := []PlannedAction{
		{Kind: "mkdir", To: outAbs, Detail: "create output directory"},
	}
	for _, ap := range apps {
		plan = append(plan, PlannedAction{Kind: "mkdir", To: filepath.Join(outAbs, "assets", ap.slug)})
		if thumbWidth > 0 && sipsAvailable {
			plan = append(plan, PlannedAction{Kind: "mkdir", To: filepath.Join(outAbs, "thumbs", ap.slug)})
		}
		for _, mp := range ap.items {
			plan = append(plan, PlannedAction{
				Kind: "copy", From: mp.srcAbs, To: filepath.Join(outAbs, filepath.FromSlash(mp.assetRel)),
				Detail: fmt.Sprintf("sha256:%s", mp.sha[:12]),
			})
			if mp.isImage && thumbWidth > 0 {
				thumbTo := filepath.Join(outAbs, filepath.FromSlash(mp.thumbRel))
				if sipsAvailable {
					plan = append(plan, PlannedAction{
						Kind: "thumbnail", From: mp.srcAbs, To: thumbTo,
						Detail: fmt.Sprintf("sips -Z %d (max dimension)", thumbWidth),
					})
				} else {
					plan = append(plan, PlannedAction{Kind: "thumbnail-skip", From: mp.srcAbs, To: thumbTo, Detail: "sips not available"})
				}
			}
		}
	}
	plan = append(plan,
		PlannedAction{Kind: "write-index-json", To: filepath.Join(outAbs, "index.json")},
		PlannedAction{Kind: "write-html", To: filepath.Join(outAbs, "index.html")},
	)
	return plan
}

func runSipsThumbnail(ctx context.Context, runner cli.CommandRunner, src, dst string, width int) error {
	if runner == nil {
		return fmt.Errorf("command runner is nil")
	}
	res, err := runner.Run(ctx, "sips", "-Z", strconv.Itoa(width), src, "--out", dst)
	if err != nil {
		if res.ExitCode != 0 || res.Stderr != "" {
			return fmt.Errorf("sips exited %d: %s", res.ExitCode, strings.TrimSpace(res.Stderr))
		}
		return err
	}
	if res.ExitCode != 0 {
		return fmt.Errorf("sips exited %d: %s", res.ExitCode, strings.TrimSpace(res.Stderr))
	}
	return nil
}

func copyFileVerified(src, dst, expectedSHA string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func hashFileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func sha256Hex(b []byte) (string, error) {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// imageDimensions best-effort decodes raster dimensions using the stdlib image
// codecs (PNG/JPEG/GIF). Unsupported formats return 0,0.
func imageDimensions(path string, isImage bool) (int, int) {
	if !isImage {
		return 0, 0
	}
	f, err := os.Open(path)
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

func isImageExtension(ext string) bool {
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".tif", ".tiff", ".heic", ".heif":
		return true
	default:
		return false
	}
}

func isVideoExtension(ext string) bool {
	switch ext {
	case ".mp4", ".mov", ".m4v", ".webm", ".mkv", ".avi", ".3gp":
		return true
	default:
		return false
	}
}

func mediaKind(ext, explicit string) string {
	switch strings.ToLower(strings.TrimSpace(explicit)) {
	case "image", "photo", "picture":
		return "image"
	case "video", "clip", "movie":
		return "video"
	}
	if isImageExtension(ext) {
		return "image"
	}
	if isVideoExtension(ext) {
		return "video"
	}
	return "file"
}

// galleryTemplate is the self-contained accessible static gallery page.
var galleryTemplate = template.Must(template.New("gallery").Parse(`<!doctype html>
<html lang="{{.Lang}}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}{{if .Subtitle}} — {{.Subtitle}}{{end}}</title>
<style>
  :root { color-scheme: light dark; --bg:#0f1115; --panel:#171a21; --card:#1d212b; --text:#e8eaed; --muted:#9aa0aa; --accent:#7aa2f7; --border:#2a2f3a; }
  @media (prefers-color-scheme: light) { :root { --bg:#f6f7f9; --panel:#ffffff; --card:#ffffff; --text:#1a1d24; --muted:#5c6470; --accent:#2f6fed; --border:#dfe3ea; } }
  * { box-sizing: border-box; }
  body { margin:0; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "PingFang SC", "Noto Sans CJK SC", sans-serif; background:var(--bg); color:var(--text); line-height:1.55; }
  header { padding: 28px 24px 12px; max-width: 1280px; margin: 0 auto; }
  h1 { margin: 0 0 4px; font-size: 28px; }
  .subtitle { color: var(--muted); margin: 0; }
  .meta { color: var(--muted); font-size: 13px; margin-top: 8px; }
  main { max-width: 1280px; margin: 0 auto; padding: 8px 24px 64px; }
  .filters { display:flex; flex-wrap:wrap; gap:8px; margin: 16px 0 24px; }
  .chip { border:1px solid var(--border); background:var(--panel); color:var(--text); border-radius:999px; padding:6px 14px; font-size:13px; cursor:pointer; }
  .chip[aria-pressed="true"] { background:var(--accent); border-color:var(--accent); color:#fff; }
  section.app { margin-bottom: 40px; }
  .app-head { display:flex; align-items:baseline; gap:12px; flex-wrap:wrap; border-bottom:1px solid var(--border); padding-bottom:8px; margin-bottom:16px; }
  .app-head h2 { font-size: 20px; margin:0; }
  .app-desc { color:var(--muted); font-size:14px; margin: 4px 0 0; flex-basis:100%; }
  .grid { display:grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap:16px; }
  figure.media-item { margin:0; background:var(--card); border:1px solid var(--border); border-radius:14px; overflow:hidden; display:flex; flex-direction:column; }
  figure.media-item[hidden] { display:none; }
  .media-card { display:block; width:100%; padding:0; border:0; background:transparent; color:inherit; cursor:zoom-in; text-align:left; font:inherit; }
  .media-card:focus-visible { outline: 3px solid var(--accent); outline-offset: -3px; }
  .media-card img { display:block; width:100%; height:180px; object-fit:cover; background:#0002; }
  .media-video { display:block; width:100%; height:180px; object-fit:cover; background:#000; }
  .media-card-trigger { cursor:zoom-in; }
  .card-open { display:block; margin-top:6px; font-size:12px; font-weight:600; color:var(--accent); }
  .media-file { display:block; width:100%; padding:0; border:0; background:transparent; color:inherit; text-align:left; text-decoration:none; font:inherit; cursor:pointer; }
  .media-file:focus-visible { outline: 3px solid var(--accent); outline-offset: -3px; }
  .media-file-preview { display:flex; align-items:center; justify-content:center; gap:10px; height:180px; background:var(--panel); color:var(--muted); }
  .media-file-glyph { font-size:40px; line-height:1; }
  .media-file-label { font-size:13px; font-weight:600; letter-spacing:.04em; text-transform:uppercase; }
  .media-file .card-open { color:var(--accent); }
  .card-body { padding:10px 12px 12px; }
  .card-title { display:block; font-weight:600; font-size:14px; margin-bottom:6px; }
  .badge { display:inline-block; font-size:11px; font-weight:700; letter-spacing:.02em; padding:2px 8px; border-radius:999px; border:1px solid var(--border); color:var(--muted); }
  .badge.cat-real-device { color:#7ee787; border-color:#2ea04355; }
  .badge.cat-desktop { color:#79c0ff; border-color:#1f6feb55; }
  .badge.cat-render { color:#d2a8ff; border-color:#8957e555; }
  .badge.cat-composite { color:#ffa657; border-color:#db6d2855; }
  figcaption { padding: 0 12px 12px; color:var(--muted); font-size:12.5px; }
  .lightbox { position:fixed; inset:0; z-index:50; display:flex; align-items:center; justify-content:center; }
  .lightbox[hidden] { display:none; }
  .lb-backdrop { position:absolute; inset:0; background:rgba(0,0,0,.82); }
  .lb-panel { position:relative; z-index:1; max-width:min(1100px, 94vw); max-height:92vh; display:flex; flex-direction:column; align-items:center; gap:10px; }
  .lb-panel img, .lb-panel video { max-width:94vw; max-height:72vh; border-radius:10px; box-shadow:0 12px 48px #000a; background:#000; }
  .lb-meta { text-align:center; color:#f0f2f5; max-width:80vw; }
  .lb-meta h2 { font-size:17px; margin:0 0 4px; }
  .lb-meta p { margin:0 0 6px; color:#c6ccd6; font-size:13.5px; }
  .lb-close, .lb-nav { position:absolute; z-index:2; border:1px solid #ffffff33; background:#1118; color:#fff; border-radius:999px; width:44px; height:44px; font-size:22px; cursor:pointer; }
  .lb-close { top:-8px; right:-8px; }
  .lb-prev { left:-8px; top:38%; }
  .lb-next { right:-8px; top:38%; }
  .lb-close:focus-visible, .lb-nav:focus-visible { outline:3px solid var(--accent); }
  footer { max-width:1280px; margin:0 auto; padding:0 24px 40px; color:var(--muted); font-size:12.5px; }
  @media (prefers-reduced-motion: reduce) { * { transition:none !important; animation:none !important; } }
</style>
</head>
<body>
<header>
  <h1>{{.Title}}</h1>
  {{if .Subtitle}}<p class="subtitle">{{.Subtitle}}</p>{{end}}
  <p class="meta">{{if .Date}}{{.Date}} · {{end}}{{.Counts.Apps}} apps · {{.Counts.Media}} media items ({{.Counts.Images}} images{{if .Counts.Videos}}, {{.Counts.Videos}} videos{{end}}) · generated by <code>spacepro qa gallery build</code></p>
</header>
<main>
  <div class="filters" id="filter-bar" role="group" aria-label="Filter media by source category">
    <button type="button" class="chip" data-filter="all" aria-pressed="true">All ({{.Counts.Media}})</button>
    {{range .CategoryChips}}<button type="button" class="chip" data-filter="{{.Category}}" aria-pressed="false">{{.Label}} ({{.Count}})</button>{{end}}
  </div>
  {{range .Apps}}
  <section class="app" id="app-{{.ID}}" aria-labelledby="app-title-{{.ID}}">
    <div class="app-head">
      <h2 id="app-title-{{.ID}}">{{.Name}}</h2>
      <span class="badge {{.SourceCategory}}">{{.CategoryLabel}}</span>
    </div>
    {{if .Description}}<p class="app-desc">{{.Description}}</p>{{end}}
    <div class="grid">
      {{range .Media}}
      <figure class="media-item" data-category="{{.SourceCategory}}" data-kind="{{.Kind}}">
        {{if eq .Kind "video"}}
        <video class="media-video" controls preload="metadata" src="{{.AssetPath}}"{{if .ThumbPath}} poster="{{.ThumbPath}}"{{end}}></video>
        <button type="button" class="media-card media-card-trigger" aria-haspopup="dialog"
          data-full="{{.AssetPath}}" data-kind="video" data-title="{{.Title}}" data-caption="{{.Caption}}" data-category-label="{{.SourceCategoryLabel}}"{{if .ThumbPath}} data-poster="{{.ThumbPath}}"{{end}}>
          <span class="card-body"><span class="card-title">{{.Title}}</span><span class="badge cat-{{.SourceCategory}}">{{.SourceCategoryLabel}}</span><span class="card-open">Open video in lightbox</span></span>
        </button>
        {{else if eq .Kind "file"}}
        <a class="media-file" href="{{.AssetPath}}" download>
          <span class="media-file-preview" aria-hidden="true"><span class="media-file-glyph">&#128196;</span><span class="media-file-label">Download</span></span>
          <span class="card-body"><span class="card-title">{{.Title}}</span><span class="badge cat-{{.SourceCategory}}">{{.SourceCategoryLabel}}</span><span class="card-open">Download file</span></span>
        </a>
        {{else}}
        <button type="button" class="media-card" aria-haspopup="dialog"
          data-full="{{.AssetPath}}" data-kind="image" data-title="{{.Title}}" data-caption="{{.Caption}}" data-category-label="{{.SourceCategoryLabel}}">
          <img src="{{if .ThumbPath}}{{.ThumbPath}}{{else}}{{.AssetPath}}{{end}}" alt="{{.Title}}" loading="lazy"{{if .Width}} width="{{.Width}}" height="{{.Height}}"{{end}}>
          <span class="card-body"><span class="card-title">{{.Title}}</span><span class="badge cat-{{.SourceCategory}}">{{.SourceCategoryLabel}}</span></span>
        </button>
        {{end}}
        {{if .Caption}}<figcaption>{{.Caption}}</figcaption>{{end}}
      </figure>
      {{end}}
    </div>
  </section>
  {{end}}
</main>
<footer>Static evidence gallery · relative assets · keyboard: ArrowLeft/ArrowRight navigate, Escape closes · source categories: real-device (真机), desktop (桌面), render (渲染), composite (合成).</footer>
<div class="lightbox" id="lightbox" role="dialog" aria-modal="true" aria-labelledby="lb-title" hidden>
  <div class="lb-backdrop" data-close></div>
  <div class="lb-panel">
    <button type="button" class="lb-close" id="lb-close" aria-label="Close dialog (Escape)">&times;</button>
    <button type="button" class="lb-nav lb-prev" id="lb-prev" aria-label="Previous media (Arrow Left)">&#8592;</button>
    <img id="lb-image" alt="" hidden>
    <video id="lb-video" controls preload="metadata" hidden></video>
    <button type="button" class="lb-nav lb-next" id="lb-next" aria-label="Next media (Arrow Right)">&#8594;</button>
    <div class="lb-meta">
      <h2 id="lb-title"></h2>
      <p id="lb-caption"></p>
      <span class="badge" id="lb-category"></span>
    </div>
  </div>
</div>
<script>
(function () {
  var chips = Array.prototype.slice.call(document.querySelectorAll('.chip'));
  var cards = Array.prototype.slice.call(document.querySelectorAll('.media-card'));
  var lightbox = document.getElementById('lightbox');
  var lbImage = document.getElementById('lb-image');
  var lbVideo = document.getElementById('lb-video');
  var lbTitle = document.getElementById('lb-title');
  var lbCaption = document.getElementById('lb-caption');
  var lbCategory = document.getElementById('lb-category');
  var lbClose = document.getElementById('lb-close');
  var lbPrev = document.getElementById('lb-prev');
  var lbNext = document.getElementById('lb-next');
  var lastTrigger = null;
  var openIndex = -1;

  function visibleCards() {
    return cards.filter(function (card) {
      var item = card.closest('.media-item');
      return item && !item.hidden;
    });
  }
  // Stop and reset the lightbox video so audio does not keep playing after
  // close or when stepping to another item.
  function stopLightboxMedia() {
    if (lbVideo && !lbVideo.hidden) {
      lbVideo.pause();
      try { lbVideo.currentTime = 0; } catch (err) {}
    }
  }
  function render() {
    var list = visibleCards();
    if (openIndex < 0 || openIndex >= list.length) { openIndex = 0; }
    var card = list[openIndex];
    if (!card) { return; }
    stopLightboxMedia();
    var kind = card.getAttribute('data-kind') || 'image';
    var src = card.getAttribute('data-full');
    var title = card.getAttribute('data-title') || '';
    if (kind === 'video') {
      lbImage.hidden = true;
      lbImage.removeAttribute('src');
      lbVideo.hidden = false;
      lbVideo.src = src;
      var poster = card.getAttribute('data-poster');
      if (poster) { lbVideo.setAttribute('poster', poster); } else { lbVideo.removeAttribute('poster'); }
    } else {
      lbVideo.hidden = true;
      lbVideo.pause();
      lbVideo.removeAttribute('src');
      lbImage.hidden = false;
      lbImage.src = src;
      lbImage.alt = title;
    }
    lbTitle.textContent = title;
    lbCaption.textContent = card.getAttribute('data-caption') || '';
    lbCategory.textContent = card.getAttribute('data-category-label') || '';
  }
  function openCard(card) {
    lastTrigger = card;
    openIndex = visibleCards().indexOf(card);
    lightbox.hidden = false;
    render();
    lbClose.focus();
  }
  function closeLightbox() {
    lightbox.hidden = true;
    stopLightboxMedia();
    if (lastTrigger && typeof lastTrigger.focus === 'function') { lastTrigger.focus(); }
  }
  function step(delta) {
    var list = visibleCards();
    if (!list.length) { return; }
    openIndex = (openIndex + delta + list.length) % list.length;
    render();
  }

  cards.forEach(function (card) {
    card.addEventListener('click', function () { openCard(card); });
  });
  lbClose.addEventListener('click', closeLightbox);
  lbPrev.addEventListener('click', function () { step(-1); });
  lbNext.addEventListener('click', function () { step(1); });
  lightbox.addEventListener('click', function (event) {
    if (event.target.hasAttribute('data-close') || event.target === lightbox) { closeLightbox(); }
  });
  document.addEventListener('keydown', function (event) {
    if (lightbox.hidden) { return; }
    if (event.key === 'Escape') { event.preventDefault(); closeLightbox(); }
    else if (event.key === 'ArrowLeft') { event.preventDefault(); step(-1); }
    else if (event.key === 'ArrowRight') { event.preventDefault(); step(1); }
  });

  chips.forEach(function (chip) {
    chip.addEventListener('click', function () {
      var filter = chip.getAttribute('data-filter');
      chips.forEach(function (other) {
        other.setAttribute('aria-pressed', other === chip ? 'true' : 'false');
      });
      document.querySelectorAll('.media-item').forEach(function (item) {
        item.hidden = !(filter === 'all' || item.getAttribute('data-category') === filter);
      });
    });
  });
})();
</script>
</body>
</html>`))

type categoryChip struct {
	Category string
	Label    string
	Count    int
}

type htmlModel struct {
	Lang          string
	Title         string
	Subtitle      string
	Date          string
	Counts        GalleryCounts
	Apps          []AppIndex
	CategoryChips []categoryChip
}

// htmlLang chooses the document language from the manifest header text. The
// gallery is bilingual by design (category labels and footer carry both
// languages), but the header title/subtitle/date drive screen-reader
// pronunciation and browser translation; any Han character marks zh-CN.
func htmlLang(index *GalleryIndex) string {
	for _, r := range index.Title + index.Subtitle + index.Date {
		if unicode.Is(unicode.Han, r) {
			return "zh-CN"
		}
	}
	return "en"
}

func renderGalleryHTML(index *GalleryIndex) ([]byte, error) {
	order := []string{CategoryRealDevice, CategoryDesktop, CategoryRender, CategoryComposite}
	chips := []categoryChip{}
	for _, cat := range order {
		if n := index.Categories[cat]; n > 0 {
			chips = append(chips, categoryChip{Category: cat, Label: CategoryLabels[cat], Count: n})
		}
	}
	model := htmlModel{
		Lang:          htmlLang(index),
		Title:         index.Title,
		Subtitle:      index.Subtitle,
		Date:          index.Date,
		Counts:        index.Counts,
		Apps:          index.Apps,
		CategoryChips: chips,
	}
	var buf strings.Builder
	if err := galleryTemplate.Execute(&buf, model); err != nil {
		return nil, err
	}
	return []byte(buf.String()), nil
}
