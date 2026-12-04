package xr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func testAnchor(id, kind string, pos [3]float64, q [4]float64, conf float64) Anchor {
	return Anchor{
		ID: id, Name: "anchor-" + id, Kind: kind,
		Pose:       AnchorPose{Position: pos, Orientation: q},
		Confidence: conf, Persistent: true, Source: "fixture",
		CreatedAt:  "2026-12-04T00:00:00Z",
	}
}

func TestAnchorValidation(t *testing.T) {
	good := testAnchor("a1", "spatial", [3]float64{1, 2, 3}, [4]float64{0, 0, 0, 1}, 0.9)
	if err := ValidateAnchor(good); err != nil {
		t.Fatalf("good anchor rejected: %v", err)
	}
	bad := good
	bad.ID = ""
	if err := ValidateAnchor(bad); err == nil {
		t.Fatal("empty id must fail")
	}
	bad = good
	bad.Kind = "hologram"
	if err := ValidateAnchor(bad); err == nil {
		t.Fatal("invalid kind must fail")
	}
	bad = good
	bad.Confidence = 1.5
	if err := ValidateAnchor(bad); err == nil {
		t.Fatal("confidence out of range must fail")
	}
	bad = good
	bad.Pose.Orientation = [4]float64{0, 0, 0, 0}
	if err := ValidateAnchor(bad); err == nil {
		t.Fatal("zero quaternion must fail")
	}
	img := testAnchor("img1", "image", [3]float64{}, [4]float64{0, 0, 0, 1}, 0.8)
	if err := ValidateAnchor(img); err == nil {
		t.Fatal("image anchor without image-target must fail")
	}
	img.ImageTarget = "poster-room-3"
	if err := ValidateAnchor(img); err != nil {
		t.Fatalf("image anchor with target rejected: %v", err)
	}
}

func TestPoseDriftAndRelocalization(t *testing.T) {
	idQ := [4]float64{0, 0, 0, 1}
	stored := testAnchor("a1", "spatial", [3]float64{0, 0, 0}, idQ, 0.95)

	// Identical pose -> zero drift, relocalized.
	pos, ang := PoseDrift(stored.Pose, stored.Pose)
	if pos != 0 || ang != 0 {
		t.Fatalf("identical drift = (%v,%v)", pos, ang)
	}
	r := EvaluateRelocalization(stored, RelocalizationSample{ID: "a1", Pose: stored.Pose, Confidence: 0.95}, DefaultDriftThresholds())
	if r.Status != "relocalized" {
		t.Fatalf("identical sample status = %s (%+v)", r.Status, r)
	}

	// 0.2 m translation -> drifted.
	drifted := stored
	drifted.Pose.Position = [3]float64{0.2, 0, 0}
	r = EvaluateRelocalization(stored, RelocalizationSample{ID: "a1", Pose: drifted.Pose, Confidence: 0.9}, DefaultDriftThresholds())
	if r.Status != "drifted" || r.PositionDriftM != 0.2 {
		t.Fatalf("0.2m sample = %+v", r)
	}

	// 1 m translation -> lost.
	lost := stored
	lost.Pose.Position = [3]float64{1, 0, 0}
	r = EvaluateRelocalization(stored, RelocalizationSample{ID: "a1", Pose: lost.Pose, Confidence: 0.9}, DefaultDriftThresholds())
	if r.Status != "lost" {
		t.Fatalf("1m sample status = %s", r.Status)
	}

	// 180 degree yaw quaternion (0,0,1,0) vs identity -> ~180 deg -> lost.
	yaw180 := AnchorPose{Position: [3]float64{}, Orientation: [4]float64{0, 0, 1, 0}}
	_, ang = PoseDrift(stored.Pose, yaw180)
	if ang < 179 || ang > 181 {
		t.Fatalf("180 yaw angular drift = %.2f", ang)
	}
	r = EvaluateRelocalization(stored, RelocalizationSample{ID: "a1", Pose: yaw180, Confidence: 0.9}, DefaultDriftThresholds())
	if r.Status != "lost" {
		t.Fatalf("180deg sample status = %s", r.Status)
	}

	// Low confidence -> lost regardless of pose.
	r = EvaluateRelocalization(stored, RelocalizationSample{ID: "a1", Pose: stored.Pose, Confidence: 0.1}, DefaultDriftThresholds())
	if r.Status != "lost" {
		t.Fatalf("low confidence status = %s", r.Status)
	}
}

func TestAnchorLedgerMergeExportImport(t *testing.T) {
	dir := t.TempDir()
	store := filepath.Join(dir, "anchors.json")
	a1 := testAnchor("a1", "spatial", [3]float64{1, 0, 0}, [4]float64{0, 0, 0, 1}, 0.9)
	a2 := testAnchor("a2", "image", [3]float64{0, 1, 0}, [4]float64{0, 0, 0, 1}, 0.8)
	a2.ImageTarget = "room-poster"
	ledger := &AnchorLedger{Anchors: []Anchor{a1}}
	if err := SaveLedger(store, ledger); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadLedger(store)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Anchors) != 1 || loaded.SchemaVersion != cli.SchemaVersion {
		t.Fatalf("ledger load wrong: %+v", loaded)
	}

	merged, added, updated := MergeAnchors(loaded.Anchors, []Anchor{a2, NormalizeAnchor(a1, "2026-12-04T01:00:00Z")})
	if added != 1 || updated != 1 || len(merged) != 2 {
		t.Fatalf("merge counts added=%d updated=%d len=%d", added, updated, len(merged))
	}
	// Merged sorted by ID.
	if merged[0].ID != "a1" || merged[1].ID != "a2" {
		t.Fatalf("merge order wrong: %s,%s", merged[0].ID, merged[1].ID)
	}

	// CSV export contains header and both IDs.
	csvBytes, err := ExportAnchors(merged, "csv", "test-app")
	if err != nil {
		t.Fatal(err)
	}
	csvText := string(csvBytes)
	if !strings.HasPrefix(csvText, "id,name,kind,") || !strings.Contains(csvText, "a1") || !strings.Contains(csvText, "room-poster") {
		t.Fatalf("csv export wrong:\n%s", csvText)
	}

	// Bundle export -> ParseAnchorImport round-trip.
	bundleBytes, err := ExportAnchors(merged, "bundle", "test-app")
	if err != nil {
		t.Fatal(err)
	}
	var bundle AnchorBundle
	if err := json.Unmarshal(bundleBytes, &bundle); err != nil {
		t.Fatal(err)
	}
	if bundle.Format != anchorBundleFormat || len(bundle.Anchors) != 2 {
		t.Fatalf("bundle wrong: %+v", bundle)
	}
	imported, appID, err := ParseAnchorImport(bundleBytes)
	if err != nil || len(imported) != 2 || appID != "test-app" {
		t.Fatalf("bundle import wrong: n=%d app=%q err=%v", len(imported), appID, err)
	}
	// Plain ledger JSON also imports.
	ledgerBytes, _ := ExportAnchors(merged, "json", "")
	if _, _, err := ParseAnchorImport(ledgerBytes); err != nil {
		t.Fatalf("ledger import failed: %v", err)
	}
	// Bad format.
	if _, err := ExportAnchors(merged, "pdf", ""); err == nil {
		t.Fatal("invalid export format must error")
	}
}

func TestAnchorsCommandsLifecycle(t *testing.T) {
	store := filepath.Join(t.TempDir(), "ledger", "anchors.json")

	// list on missing store -> exit 0 with store_exists=false and empty anchors.
	appList, outList, _ := newXRTestApp(cli.NewFakeRunner())
	rootList := cli.NewRootCommand(appList)
	RegisterXRCommands(rootList, appList)
	rootList.SetArgs([]string{"xr", "anchors", "list", "--store", store, "--json"})
	if code := cli.Execute(rootList, appList); code != cli.ExitOK {
		t.Fatalf("list missing exit=%d out=%s", code, outList.String())
	}
	var listEnv struct {
		Data anchorListResult `json:"data"`
	}
	if err := json.Unmarshal(outList.Bytes(), &listEnv); err != nil {
		t.Fatal(err)
	}
	if listEnv.Data.StoreExists || listEnv.Data.Matched != 0 || listEnv.Data.Note == "" {
		t.Fatalf("missing-store list wrong: %+v", listEnv.Data)
	}

	// add dry-run does not create the store.
	appDry, outDry, _ := newXRTestApp(cli.NewFakeRunner())
	rootDry := cli.NewRootCommand(appDry)
	RegisterXRCommands(rootDry, appDry)
	rootDry.SetArgs([]string{"xr", "anchors", "add", "--store", store, "--id", "room-anchor-1",
		"--name", "Doorway", "--kind", "spatial", "--x", "1.5", "--y", "0", "--z", "-2",
		"--confidence", "0.92", "--dry-run", "--json"})
	if code := cli.Execute(rootDry, appDry); code != cli.ExitOK {
		t.Fatalf("add dry-run exit=%d out=%s", code, outDry.String())
	}
	if _, err := os.Stat(store); !os.IsNotExist(err) {
		t.Fatalf("dry-run must not write store, stat err=%v", err)
	}

	// add invalid image anchor without target -> exit 2.
	appBad, _, _ := newXRTestApp(cli.NewFakeRunner())
	rootBad := cli.NewRootCommand(appBad)
	RegisterXRCommands(rootBad, appBad)
	rootBad.SetArgs([]string{"xr", "anchors", "add", "--store", store, "--id", "img-bad", "--kind", "image", "--json"})
	if code := cli.Execute(rootBad, appBad); code != cli.ExitValidation {
		t.Fatalf("image without target expected exit 2, got %d", code)
	}

	// Real add (spatial + image) persists.
	for _, argv := range [][]string{
		{"xr", "anchors", "add", "--store", store, "--id", "room-anchor-1", "--name", "Doorway", "--kind", "spatial", "--x", "1.5", "--z", "-2", "--json"},
		{"xr", "anchors", "add", "--store", store, "--id", "poster-1", "--name", "Poster", "--kind", "image", "--image-target", "room-poster-3", "--json"},
	} {
		appAdd, outAdd, _ := newXRTestApp(cli.NewFakeRunner())
		rootAdd := cli.NewRootCommand(appAdd)
		RegisterXRCommands(rootAdd, appAdd)
		rootAdd.SetArgs(argv)
		if code := cli.Execute(rootAdd, appAdd); code != cli.ExitOK {
			t.Fatalf("add %v exit=%d out=%s", argv, code, outAdd.String())
		}
	}

	// list with kind filter.
	appList2, outList2, _ := newXRTestApp(cli.NewFakeRunner())
	rootList2 := cli.NewRootCommand(appList2)
	RegisterXRCommands(rootList2, appList2)
	rootList2.SetArgs([]string{"xr", "anchors", "list", "--store", store, "--kind", "image", "--json"})
	if code := cli.Execute(rootList2, appList2); code != cli.ExitOK {
		t.Fatalf("filtered list exit=%d out=%s", code, outList2.String())
	}
	var list2 struct {
		Data anchorListResult `json:"data"`
	}
	if err := json.Unmarshal(outList2.Bytes(), &list2); err != nil {
		t.Fatal(err)
	}
	if list2.Data.Total != 2 || list2.Data.Matched != 1 || list2.Data.Anchors[0].ID != "poster-1" {
		t.Fatalf("kind filter wrong: %+v", list2.Data)
	}

	// export bundle to file.
	bundleOut := filepath.Join(t.TempDir(), "share.json")
	appExp, outExp, _ := newXRTestApp(cli.NewFakeRunner())
	rootExp := cli.NewRootCommand(appExp)
	RegisterXRCommands(rootExp, appExp)
	rootExp.SetArgs([]string{"xr", "anchors", "export", "--store", store, "--out", bundleOut, "--format", "bundle", "--json"})
	if code := cli.Execute(rootExp, appExp); code != cli.ExitOK {
		t.Fatalf("export exit=%d out=%s", code, outExp.String())
	}
	bundleBytes, err := os.ReadFile(bundleOut)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(bundleBytes), anchorBundleFormat) {
		t.Fatal("exported bundle missing format marker")
	}

	// import the bundle into a second store (merge path via command).
	store2 := filepath.Join(t.TempDir(), "ledger2.json")
	appImp, outImp, _ := newXRTestApp(cli.NewFakeRunner())
	rootImp := cli.NewRootCommand(appImp)
	RegisterXRCommands(rootImp, appImp)
	rootImp.SetArgs([]string{"xr", "anchors", "import", "--file", bundleOut, "--store", store2, "--json"})
	if code := cli.Execute(rootImp, appImp); code != cli.ExitOK {
		t.Fatalf("import exit=%d out=%s", code, outImp.String())
	}
	var impEnv struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(outImp.Bytes(), &impEnv); err != nil {
		t.Fatal(err)
	}
	if impEnv.Data["added"].(float64) != 2 {
		t.Fatalf("import should add 2, got %+v", impEnv.Data)
	}

	// share one anchor.
	shareOut := filepath.Join(t.TempDir(), "one.json")
	appShare, outShare, _ := newXRTestApp(cli.NewFakeRunner())
	rootShare := cli.NewRootCommand(appShare)
	RegisterXRCommands(rootShare, appShare)
	rootShare.SetArgs([]string{"xr", "anchors", "share", "--store", store, "--id", "poster-1", "--out", shareOut, "--json"})
	if code := cli.Execute(rootShare, appShare); code != cli.ExitOK {
		t.Fatalf("share exit=%d out=%s", code, outShare.String())
	}
	shareBytes, _ := os.ReadFile(shareOut)
	var shareBundle AnchorBundle
	if err := json.Unmarshal(shareBytes, &shareBundle); err != nil || len(shareBundle.Anchors) != 1 || shareBundle.Anchors[0].ID != "poster-1" {
		t.Fatalf("share bundle wrong: %v %s", err, string(shareBytes))
	}
	// share missing id -> validation/conflict error (exit 2 via ValidationError).
	appShareBad, _, _ := newXRTestApp(cli.NewFakeRunner())
	rootShareBad := cli.NewRootCommand(appShareBad)
	RegisterXRCommands(rootShareBad, appShareBad)
	rootShareBad.SetArgs([]string{"xr", "anchors", "share", "--store", store, "--id", "ghost", "--out", filepath.Join(t.TempDir(), "x.json"), "--json"})
	if code := cli.Execute(rootShareBad, appShareBad); code != cli.ExitValidation {
		t.Fatalf("share missing id expected exit 2, got %d", code)
	}

	// relocalize samples: one good (identity pose of room-anchor-1 at 1.5,0,-2),
	// one drifted, one unknown id.
	samples := RelocalizationFile{Samples: []RelocalizationSample{
		{ID: "room-anchor-1", Pose: AnchorPose{Position: [3]float64{1.5, 0, -2}, Orientation: [4]float64{0, 0, 0, 1}}, Confidence: 0.95},
		{ID: "poster-1", Pose: AnchorPose{Position: [3]float64{0.9, 0, 0}, Orientation: [4]float64{0, 0, 0, 1}}, Confidence: 0.9},
		{ID: "ghost", Pose: AnchorPose{}, Confidence: 0.9},
	}}
	samplePath := filepath.Join(t.TempDir(), "samples.json")
	sb, _ := json.Marshal(samples)
	if err := os.WriteFile(samplePath, sb, 0o644); err != nil {
		t.Fatal(err)
	}
	appRel, outRel, _ := newXRTestApp(cli.NewFakeRunner())
	rootRel := cli.NewRootCommand(appRel)
	RegisterXRCommands(rootRel, appRel)
	rootRel.SetArgs([]string{"xr", "anchors", "relocalize", "--store", store, "--samples", samplePath, "--json"})
	if code := cli.Execute(rootRel, appRel); code != cli.ExitOK {
		t.Fatalf("relocalize exit=%d out=%s", code, outRel.String())
	}
	var relEnv struct {
		Data struct {
			Results []RelocalizationResult `json:"results"`
			Counts  map[string]int         `json:"counts"`
		} `json:"data"`
	}
	if err := json.Unmarshal(outRel.Bytes(), &relEnv); err != nil {
		t.Fatal(err)
	}
	if len(relEnv.Data.Results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(relEnv.Data.Results))
	}
	statusByID := map[string]string{}
	for _, r := range relEnv.Data.Results {
		statusByID[r.AnchorID] = r.Status
	}
	if statusByID["room-anchor-1"] != "relocalized" {
		t.Fatalf("room-anchor-1 should relocalize, got %s", statusByID["room-anchor-1"])
	}
	if statusByID["poster-1"] != "lost" && statusByID["poster-1"] != "drifted" {
		t.Fatalf("poster-1 sample at ~1.35m should be drifted/lost, got %s", statusByID["poster-1"])
	}
	if statusByID["ghost"] != "not_found" {
		t.Fatalf("ghost should be not_found, got %s", statusByID["ghost"])
	}
}

func TestAnchorsAnnotationMatrix(t *testing.T) {
	app, _, _ := newXRTestApp(cli.NewFakeRunner())
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	readOnly := []string{"xr anchors list", "xr anchors export", "xr anchors share", "xr anchors relocalize"}
	mutating := []string{"xr anchors add", "xr anchors import"}
	for _, p := range readOnly {
		c, _, err := root.Find(strings.Fields(p))
		if err != nil || c == nil {
			t.Fatalf("%s missing: %v", p, err)
		}
		if cli.IsMutating(c) {
			t.Fatalf("%s must be read-only", p)
		}
	}
	for _, p := range mutating {
		c, _, err := root.Find(strings.Fields(p))
		if err != nil || c == nil {
			t.Fatalf("%s missing: %v", p, err)
		}
		if !cli.IsMutating(c) {
			t.Fatalf("%s must be mutating", p)
		}
	}
}
