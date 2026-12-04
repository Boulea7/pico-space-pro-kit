package xr

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// T46: spatial anchors — ledger, persistence, portable sharing bundles, and
// relocalization validation (including image-room / dynamic-object targets).
//
// The headset-side anchor runtime is OpenXR XR_EXT_spatial_anchor (enumerated
// by `spacepro xr openxr-probe`); the per-application anchor cap is 1024 on
// PICO OS 6 and is verified on real hardware (真机待验). This package owns the
// kit-side anchor ledger and the deterministic validation/export chain that
// agents and acceptance scripts use offline; device create/query calls are
// wired by the apps / future device probe and recorded in
// docs/iterate/contracts/B-T46.md.

// AnchorPose is a 6DoF pose: position in metres and orientation as a
// unit quaternion (x, y, z, w).
type AnchorPose struct {
	Position    [3]float64 `json:"position"`
	Orientation [4]float64 `json:"orientation"`
}

// Anchor is one persisted spatial anchor.
type Anchor struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Kind        string     `json:"kind"` // spatial | image | object
	RoomID      string     `json:"room_id,omitempty"`
	ImageTarget string     `json:"image_target,omitempty"`
	Pose        AnchorPose `json:"pose"`
	Confidence  float64    `json:"confidence"`
	Persistent  bool       `json:"persistent"`
	Shared      bool       `json:"shared"`
	CreatedAt   string     `json:"created_at"`
	UpdatedAt   string     `json:"updated_at,omitempty"`
	Source      string     `json:"source,omitempty"` // ledger | openxr | pico-cli | fixture
	Notes       string     `json:"notes,omitempty"`
}

// AnchorLedger is the on-disk / interchange anchor collection.
type AnchorLedger struct {
	SchemaVersion string   `json:"schema_version"`
	AppID         string   `json:"app_id,omitempty"`
	UpdatedAt     string   `json:"updated_at"`
	Anchors       []Anchor `json:"anchors"`
}

// AnchorBundle is the portable sharing envelope (export/import/share).
type AnchorBundle struct {
	Format        string   `json:"format"` // spacepro-anchor-bundle/1
	SchemaVersion string   `json:"schema_version"`
	ExportedAt    string   `json:"exported_at"`
	AppID         string   `json:"app_id,omitempty"`
	Anchors       []Anchor `json:"anchors"`
}

// DriftThresholds defines relocalization pass/warn/lost boundaries.
type DriftThresholds struct {
	PositionWarnM  float64 `json:"position_warn_m"`
	PositionLostM  float64 `json:"position_lost_m"`
	AngularWarnDeg float64 `json:"angular_warn_deg"`
	AngularLostDeg float64 `json:"angular_lost_deg"`
	MinConfidence  float64 `json:"min_confidence"`
}

// DefaultDriftThresholds are the kit defaults for anchor relocalization.
func DefaultDriftThresholds() DriftThresholds {
	return DriftThresholds{
		PositionWarnM:  0.10,
		PositionLostM:  0.50,
		AngularWarnDeg: 10,
		AngularLostDeg: 30,
		MinConfidence:  0.30,
	}
}

// RelocalizationResult is the validation outcome for one anchor sample.
type RelocalizationResult struct {
	AnchorID        string          `json:"anchor_id"`
	Status          string          `json:"status"` // relocalized | drifted | lost | not_found
	PositionDriftM  float64         `json:"position_drift_m"`
	AngularDriftDeg float64         `json:"angular_drift_deg"`
	Confidence      float64         `json:"confidence"`
	Thresholds      DriftThresholds `json:"thresholds"`
	Note            string          `json:"note,omitempty"`
}

// RelocalizationSample is one observed pose for an anchor.
type RelocalizationSample struct {
	ID         string     `json:"id"`
	Pose       AnchorPose `json:"pose"`
	Confidence float64    `json:"confidence"`
}

// RelocalizationFile is the sample file format for `xr anchors relocalize`.
type RelocalizationFile struct {
	Samples []RelocalizationSample `json:"samples"`
}

const anchorBundleFormat = "spacepro-anchor-bundle/1"

// ValidAnchorKinds is the closed set of anchor kinds.
var ValidAnchorKinds = map[string]bool{"spatial": true, "image": true, "object": true}

// ValidateAnchor checks an anchor's required fields and value ranges.
func ValidateAnchor(a Anchor) error {
	if strings.TrimSpace(a.ID) == "" {
		return cli.ValidationError("ANCHOR_ID_REQUIRED", "anchor id must not be empty.")
	}
	if !ValidAnchorKinds[strings.ToLower(strings.TrimSpace(a.Kind))] {
		return cli.ValidationError("INVALID_ANCHOR_KIND",
			fmt.Sprintf("anchor %q kind %q invalid (expected spatial|image|object).", a.ID, a.Kind))
	}
	if a.Confidence < 0 || a.Confidence > 1 {
		return cli.ValidationError("INVALID_ANCHOR_CONFIDENCE",
			fmt.Sprintf("anchor %q confidence must be within 0..1 (got %.2f).", a.ID, a.Confidence))
	}
	q := a.Pose.Orientation
	norm := math.Sqrt(q[0]*q[0] + q[1]*q[1] + q[2]*q[2] + q[3]*q[3])
	if norm < 1e-6 {
		return cli.ValidationError("INVALID_ANCHOR_QUATERNION",
			fmt.Sprintf("anchor %q orientation quaternion must be non-zero (x,y,z,w).", a.ID))
	}
	for _, p := range a.Pose.Position {
		if math.IsNaN(p) || math.IsInf(p, 0) {
			return cli.ValidationError("INVALID_ANCHOR_POSITION", fmt.Sprintf("anchor %q position contains non-finite value.", a.ID))
		}
	}
	if strings.EqualFold(a.Kind, "image") && strings.TrimSpace(a.ImageTarget) == "" {
		return cli.ValidationError("IMAGE_TARGET_REQUIRED",
			fmt.Sprintf("image anchor %q requires --image-target (the tracked image/room target name).", a.ID))
	}
	return nil
}

// NormalizeAnchor lowercases the kind and fills timestamps/source defaults.
func NormalizeAnchor(a Anchor, now string) Anchor {
	a.Kind = strings.ToLower(strings.TrimSpace(a.Kind))
	a.ID = strings.TrimSpace(a.ID)
	a.Name = strings.TrimSpace(a.Name)
	if a.CreatedAt == "" {
		a.CreatedAt = now
	}
	a.UpdatedAt = now
	if a.Source == "" {
		a.Source = "ledger"
	}
	return a
}

// LoadLedger reads an anchor ledger. A missing file is reported by the caller
// via os.IsNotExist; this function does not fabricate an empty ledger.
func LoadLedger(path string) (*AnchorLedger, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var ledger AnchorLedger
	if err := json.Unmarshal(data, &ledger); err != nil {
		return nil, fmt.Errorf("parse anchor ledger %s: %w", path, err)
	}
	if ledger.SchemaVersion == "" {
		ledger.SchemaVersion = cli.SchemaVersion
	}
	if ledger.Anchors == nil {
		ledger.Anchors = []Anchor{}
	}
	return &ledger, nil
}

// SaveLedger writes the ledger as pretty JSON (0644, parent dirs 0755).
func SaveLedger(path string, ledger *AnchorLedger) error {
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	ledger.SchemaVersion = cli.SchemaVersion
	if ledger.UpdatedAt == "" {
		ledger.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	data, err := json.MarshalIndent(ledger, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// MergeAnchors merges incoming anchors into existing by ID (incoming wins).
// Returns the merged slice plus added/updated counts.
func MergeAnchors(existing, incoming []Anchor) ([]Anchor, int, int) {
	byID := make(map[string]int, len(existing))
	merged := make([]Anchor, len(existing))
	copy(merged, existing)
	for i, a := range merged {
		byID[a.ID] = i
	}
	added, updated := 0, 0
	for _, in := range incoming {
		if idx, ok := byID[in.ID]; ok {
			in.CreatedAt = merged[idx].CreatedAt
			merged[idx] = in
			updated++
		} else {
			byID[in.ID] = len(merged)
			merged = append(merged, in)
			added++
		}
	}
	sort.Slice(merged, func(i, j int) bool { return merged[i].ID < merged[j].ID })
	return merged, added, updated
}

// PoseDrift returns Euclidean position drift in metres and the quaternion
// angular difference in degrees (shortest arc).
func PoseDrift(stored, observed AnchorPose) (positionM, angularDeg float64) {
	dx := stored.Position[0] - observed.Position[0]
	dy := stored.Position[1] - observed.Position[1]
	dz := stored.Position[2] - observed.Position[2]
	positionM = math.Sqrt(dx*dx + dy*dy + dz*dz)
	q1 := stored.Orientation
	q2 := observed.Orientation
	dot := q1[0]*q2[0] + q1[1]*q2[1] + q1[2]*q2[2] + q1[3]*q2[3]
	dot = math.Abs(dot)
	if dot > 1 {
		dot = 1
	}
	angularDeg = 2 * math.Acos(dot) * 180 / math.Pi
	return positionM, angularDeg
}

// EvaluateRelocalization classifies one observed sample against a stored
// anchor using the given thresholds.
func EvaluateRelocalization(stored Anchor, sample RelocalizationSample, th DriftThresholds) RelocalizationResult {
	res := RelocalizationResult{AnchorID: stored.ID, Thresholds: th, Confidence: sample.Confidence}
	pos, ang := PoseDrift(stored.Pose, sample.Pose)
	res.PositionDriftM = round3(pos)
	res.AngularDriftDeg = round1(ang)
	switch {
	case sample.Confidence < th.MinConfidence:
		res.Status = "lost"
		res.Note = fmt.Sprintf("observation confidence %.2f below min %.2f", sample.Confidence, th.MinConfidence)
	case pos > th.PositionLostM || ang > th.AngularLostDeg:
		res.Status = "lost"
		res.Note = "pose drift exceeds lost thresholds"
	case pos > th.PositionWarnM || ang > th.AngularWarnDeg:
		res.Status = "drifted"
		res.Note = "pose drift exceeds warn thresholds; offer one-tap recalibration"
	default:
		res.Status = "relocalized"
	}
	return res
}

func round3(v float64) float64 { return math.Round(v*1000) / 1000 }

// ExportAnchors renders anchors in the requested format: json (ledger),
// bundle (share envelope), or csv.
func ExportAnchors(anchors []Anchor, format, appID string) ([]byte, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "json", "ledger":
		ledger := AnchorLedger{SchemaVersion: cli.SchemaVersion, AppID: appID, UpdatedAt: time.Now().UTC().Format(time.RFC3339), Anchors: anchors}
		return json.MarshalIndent(ledger, "", "  ")
	case "bundle", "share":
		bundle := AnchorBundle{
			Format:        anchorBundleFormat,
			SchemaVersion: cli.SchemaVersion,
			ExportedAt:    time.Now().UTC().Format(time.RFC3339),
			AppID:         appID,
			Anchors:       anchors,
		}
		return json.MarshalIndent(bundle, "", "  ")
	case "csv":
		var b strings.Builder
		w := csv.NewWriter(&b)
		_ = w.Write([]string{"id", "name", "kind", "room_id", "image_target", "x", "y", "z", "qx", "qy", "qz", "qw", "confidence", "persistent", "shared", "created_at"})
		for _, a := range anchors {
			_ = w.Write([]string{
				a.ID, a.Name, a.Kind, a.RoomID, a.ImageTarget,
				strconv.FormatFloat(a.Pose.Position[0], 'f', 4, 64),
				strconv.FormatFloat(a.Pose.Position[1], 'f', 4, 64),
				strconv.FormatFloat(a.Pose.Position[2], 'f', 4, 64),
				strconv.FormatFloat(a.Pose.Orientation[0], 'f', 5, 64),
				strconv.FormatFloat(a.Pose.Orientation[1], 'f', 5, 64),
				strconv.FormatFloat(a.Pose.Orientation[2], 'f', 5, 64),
				strconv.FormatFloat(a.Pose.Orientation[3], 'f', 5, 64),
				strconv.FormatFloat(a.Confidence, 'f', 2, 64),
				strconv.FormatBool(a.Persistent), strconv.FormatBool(a.Shared), a.CreatedAt,
			})
		}
		w.Flush()
		return []byte(b.String()), nil
	default:
		return nil, cli.ValidationError("INVALID_EXPORT_FORMAT", fmt.Sprintf("format %q invalid (expected json|bundle|csv).", format))
	}
}

// ParseAnchorImport accepts a ledger JSON or a share bundle and returns anchors.
func ParseAnchorImport(data []byte) ([]Anchor, string, error) {
	var bundle AnchorBundle
	if err := json.Unmarshal(data, &bundle); err == nil && bundle.Format == anchorBundleFormat {
		return bundle.Anchors, bundle.AppID, nil
	}
	var ledger AnchorLedger
	if err := json.Unmarshal(data, &ledger); err != nil {
		return nil, "", fmt.Errorf("parse anchor import: %w", err)
	}
	return ledger.Anchors, ledger.AppID, nil
}

// DefaultAnchorStore is the kit-local ledger path used when --store is omitted.
func DefaultAnchorStore() string { return filepath.Join(".", "spacepro-anchors.json") }

// --- command tree -----------------------------------------------------------

func newAnchorsCmd(app *cli.App) *cobra.Command {
	g := cli.NewGroupCommand(
		"anchors",
		"Spatial anchor ledger: list, add, import/export/share bundles, and relocalization validation",
		"Kit-side persistence and portable sharing for XR_EXT_spatial_anchor data; device runtime and the 1024-per-app cap are verified on real hardware (真机待验).",
	)
	g.AddCommand(
		newAnchorsListCmd(app),
		newAnchorsAddCmd(app),
		newAnchorsImportCmd(app),
		newAnchorsExportCmd(app),
		newAnchorsShareCmd(app),
		newAnchorsRelocalizeCmd(app),
	)
	return g
}

type anchorListResult struct {
	Store       string   `json:"store"`
	StoreExists bool     `json:"store_exists"`
	Total       int      `json:"total"`
	Matched     int      `json:"matched"`
	KindFilter  string   `json:"kind_filter,omitempty"`
	Anchors     []Anchor `json:"anchors"`
	Note        string   `json:"note,omitempty"`
}

func loadAnchorStoreOrEmpty(path string) (*AnchorLedger, bool, error) {
	ledger, err := LoadLedger(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &AnchorLedger{SchemaVersion: cli.SchemaVersion, Anchors: []Anchor{}}, false, nil
		}
		return nil, false, err
	}
	return ledger, true, nil
}

func newAnchorsListCmd(app *cli.App) *cobra.Command {
	var store, kindFilter string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List anchors in the local ledger (filter by kind spatial|image|object)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if kindFilter != "" && !ValidAnchorKinds[strings.ToLower(kindFilter)] {
				return cli.ValidationError("INVALID_ANCHOR_KIND", fmt.Sprintf("--kind must be spatial|image|object (got %q).", kindFilter))
			}
			if strings.TrimSpace(store) == "" {
				store = DefaultAnchorStore()
			}
			ledger, exists, err := loadAnchorStoreOrEmpty(store)
			if err != nil {
				return cli.RuntimeError("ANCHOR_STORE_READ_FAILED", err.Error(), err)
			}
			matched := make([]Anchor, 0, len(ledger.Anchors))
			for _, a := range ledger.Anchors {
				if kindFilter == "" || strings.EqualFold(a.Kind, kindFilter) {
					matched = append(matched, a)
				}
			}
			res := anchorListResult{
				Store: store, StoreExists: exists, Total: len(ledger.Anchors),
				Matched: len(matched), KindFilter: strings.ToLower(kindFilter), Anchors: matched,
			}
			if !exists {
				res.Note = "No ledger at this path yet; create one with `spacepro xr anchors add` or `xr anchors import`."
			}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Spatial Anchors", color)
				cli.PrintKV(w, "Store", store)
				cli.PrintKV(w, "Total / Matched", fmt.Sprintf("%d / %d", res.Total, res.Matched))
				rows := make([][]string, 0, len(matched))
				for _, a := range matched {
					rows = append(rows, []string{a.ID, a.Kind, a.Name, a.RoomID,
						fmt.Sprintf("%.2f,%.2f,%.2f", a.Pose.Position[0], a.Pose.Position[1], a.Pose.Position[2]),
						strconv.FormatFloat(a.Confidence, 'f', 2, 64),
						cli.Badge(boolWord(a.Persistent), color), cli.Badge(boolWord(a.Shared), color)})
				}
				cli.PrintTable(w, []string{"ID", "KIND", "NAME", "ROOM", "POS (m)", "CONF", "PERSIST", "SHARED"}, rows)
				if res.Note != "" {
					cli.PrintHint(w, res.Note, color)
				}
			})
		},
	}
	cmd.Flags().StringVar(&store, "store", "", "Ledger JSON path (default ./spacepro-anchors.json)")
	cmd.Flags().StringVar(&kindFilter, "kind", "", "Filter by kind: spatial | image | object")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newAnchorsAddCmd(app *cli.App) *cobra.Command {
	var (
		store, id, name, kind, room, imageTarget, source, notes string
		x, y, z, qx, qy, qz, qw, confidence                        float64
		persistent, shared                                         bool
	)
	cmd := &cobra.Command{
		Use:   "add --id ID --kind spatial|image|object [pose flags]",
		Short: "Validate and add an anchor to the local ledger (persistence); dry-run previews without writing",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(store) == "" {
				store = DefaultAnchorStore()
			}
			a := Anchor{
				ID: id, Name: name, Kind: kind, RoomID: room, ImageTarget: imageTarget,
				Pose:       AnchorPose{Position: [3]float64{x, y, z}, Orientation: [4]float64{qx, qy, qz, qw}},
				Confidence: confidence, Persistent: persistent, Shared: shared,
				Source: source, Notes: notes,
			}
			now := time.Now().UTC().Format(time.RFC3339)
			a = NormalizeAnchor(a, now)
			if err := ValidateAnchor(a); err != nil {
				return err
			}
			if app.Options.DryRun {
				return app.WriteResult(cmd, nil, map[string]any{"dry_run": true, "store": store, "anchor": a}, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "Anchor Add Plan (Dry Run)", color)
					cli.PrintKV(w, "Store", store)
					cli.PrintKV(w, "Anchor", a.ID+" ("+a.Kind+")")
				})
			}
			ledger, _, err := loadAnchorStoreOrEmpty(store)
			if err != nil {
				return cli.RuntimeError("ANCHOR_STORE_READ_FAILED", err.Error(), err)
			}
			merged, added, updated := MergeAnchors(ledger.Anchors, []Anchor{a})
			ledger.Anchors = merged
			if err := SaveLedger(store, ledger); err != nil {
				return cli.RuntimeError("ANCHOR_STORE_WRITE_FAILED", err.Error(), err)
			}
			res := map[string]any{"store": store, "anchor": a, "added": added, "updated": updated, "total": len(merged)}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Anchor Persisted", color)
				cli.PrintKV(w, "Store", store)
				cli.PrintKV(w, "Anchor", a.ID+" ("+a.Kind+")")
				cli.PrintKV(w, "Added/Updated", fmt.Sprintf("%d/%d (total %d)", added, updated, len(merged)))
			})
		},
	}
	cmd.Flags().StringVar(&store, "store", "", "Ledger JSON path (default ./spacepro-anchors.json)")
	cmd.Flags().StringVar(&id, "id", "", "Anchor ID (required)")
	cmd.Flags().StringVar(&name, "name", "", "Human-readable anchor name")
	cmd.Flags().StringVar(&kind, "kind", "spatial", "Anchor kind: spatial | image | object")
	cmd.Flags().StringVar(&room, "room", "", "Room / map identifier")
	cmd.Flags().StringVar(&imageTarget, "image-target", "", "Image target name for kind=image (dynamic image-room tracking)")
	cmd.Flags().Float64Var(&x, "x", 0, "Position X in metres")
	cmd.Flags().Float64Var(&y, "y", 0, "Position Y in metres")
	cmd.Flags().Float64Var(&z, "z", 0, "Position Z in metres")
	cmd.Flags().Float64Var(&qx, "qx", 0, "Orientation quaternion X")
	cmd.Flags().Float64Var(&qy, "qy", 0, "Orientation quaternion Y")
	cmd.Flags().Float64Var(&qz, "qz", 0, "Orientation quaternion Z")
	cmd.Flags().Float64Var(&qw, "qw", 1, "Orientation quaternion W (default identity)")
	cmd.Flags().Float64Var(&confidence, "confidence", 0.9, "Tracking confidence 0..1")
	cmd.Flags().BoolVar(&persistent, "persistent", true, "Mark anchor as persistent across sessions")
	cmd.Flags().BoolVar(&shared, "shared", false, "Mark anchor as shared via bundle/cloud")
	cmd.Flags().StringVar(&source, "source", "ledger", "Provenance: ledger | openxr | pico-cli | fixture")
	cmd.Flags().StringVar(&notes, "notes", "", "Optional notes")
	_ = cmd.MarkFlagRequired("id")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newAnchorsImportCmd(app *cli.App) *cobra.Command {
	var file, store string
	cmd := &cobra.Command{
		Use:   "import --file PATH",
		Short: "Import a ledger or share bundle and merge anchors into the local store",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(file) == "" {
				return cli.ValidationError("IMPORT_FILE_REQUIRED", "--file is required (ledger JSON or spacepro-anchor-bundle).")
			}
			data, err := os.ReadFile(file)
			if err != nil {
				return cli.RuntimeError("ANCHOR_IMPORT_READ_FAILED", err.Error(), err)
			}
			incoming, appID, err := ParseAnchorImport(data)
			if err != nil {
				return cli.ValidationError("ANCHOR_IMPORT_INVALID", err.Error())
			}
			now := time.Now().UTC().Format(time.RFC3339)
			for i := range incoming {
				incoming[i] = NormalizeAnchor(incoming[i], now)
				if verr := ValidateAnchor(incoming[i]); verr != nil {
					return verr
				}
			}
			if strings.TrimSpace(store) == "" {
				store = DefaultAnchorStore()
			}
			if app.Options.DryRun {
				return app.WriteResult(cmd, nil, map[string]any{"dry_run": true, "file": file, "store": store, "incoming": len(incoming)}, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "Anchor Import Plan (Dry Run)", color)
					cli.PrintKV(w, "File", file)
					cli.PrintKV(w, "Anchors", strconv.Itoa(len(incoming)))
				})
			}
			ledger, _, err := loadAnchorStoreOrEmpty(store)
			if err != nil {
				return cli.RuntimeError("ANCHOR_STORE_READ_FAILED", err.Error(), err)
			}
			if ledger.AppID == "" {
				ledger.AppID = appID
			}
			merged, added, updated := MergeAnchors(ledger.Anchors, incoming)
			ledger.Anchors = merged
			if err := SaveLedger(store, ledger); err != nil {
				return cli.RuntimeError("ANCHOR_STORE_WRITE_FAILED", err.Error(), err)
			}
			res := map[string]any{"file": file, "store": store, "incoming": len(incoming), "added": added, "updated": updated, "total": len(merged)}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Anchors Imported", color)
				cli.PrintKV(w, "Added / Updated", fmt.Sprintf("%d / %d", added, updated))
				cli.PrintKV(w, "Store total", strconv.Itoa(len(merged)))
			})
		},
	}
	cmd.Flags().StringVar(&file, "file", "", "Ledger or bundle JSON to import (required)")
	cmd.Flags().StringVar(&store, "store", "", "Target ledger path (default ./spacepro-anchors.json)")
	_ = cmd.MarkFlagRequired("file")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newAnchorsExportCmd(app *cli.App) *cobra.Command {
	var store, out, format string
	cmd := &cobra.Command{
		Use:   "export --out PATH [--format json|bundle|csv]",
		Short: "Export the anchor ledger to JSON ledger, portable share bundle, or CSV",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(store) == "" {
				store = DefaultAnchorStore()
			}
			ledger, exists, err := loadAnchorStoreOrEmpty(store)
			if err != nil {
				return cli.RuntimeError("ANCHOR_STORE_READ_FAILED", err.Error(), err)
			}
			data, err := ExportAnchors(ledger.Anchors, format, ledger.AppID)
			if err != nil {
				return err
			}
			if strings.TrimSpace(out) == "" {
				return app.WriteResult(cmd, nil, map[string]any{"format": format, "anchors": len(ledger.Anchors), "export": string(data), "store_exists": exists},
					func(w io.Writer, color bool) { fmt.Fprintln(w, string(data)) })
			}
			if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil && filepath.Dir(out) != "." {
				return cli.RuntimeError("ANCHOR_EXPORT_WRITE_FAILED", err.Error(), err)
			}
			if err := os.WriteFile(out, data, 0o644); err != nil {
				return cli.RuntimeError("ANCHOR_EXPORT_WRITE_FAILED", err.Error(), err)
			}
			res := map[string]any{"out": out, "format": strings.ToLower(format), "anchors": len(ledger.Anchors), "bytes": len(data)}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Anchors Exported", color)
				cli.PrintKV(w, "Output", out)
				cli.PrintKV(w, "Format", strings.ToLower(format))
				cli.PrintKV(w, "Anchors", strconv.Itoa(len(ledger.Anchors)))
			})
		},
	}
	cmd.Flags().StringVar(&store, "store", "", "Ledger JSON path (default ./spacepro-anchors.json)")
	cmd.Flags().StringVar(&out, "out", "", "Destination file (omit to print to stdout)")
	cmd.Flags().StringVar(&format, "format", "json", "Export format: json | bundle | csv")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newAnchorsShareCmd(app *cli.App) *cobra.Command {
	var store, id, out string
	cmd := &cobra.Command{
		Use:   "share --id ID --out PATH",
		Short: "Write a portable share bundle for one anchor (hand to another device/app via import)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(id) == "" {
				return cli.ValidationError("ANCHOR_ID_REQUIRED", "--id is required.")
			}
			if strings.TrimSpace(out) == "" {
				return cli.ValidationError("SHARE_OUT_REQUIRED", "--out is required for the share bundle.")
			}
			if strings.TrimSpace(store) == "" {
				store = DefaultAnchorStore()
			}
			ledger, _, err := loadAnchorStoreOrEmpty(store)
			if err != nil {
				return cli.RuntimeError("ANCHOR_STORE_READ_FAILED", err.Error(), err)
			}
			var target *Anchor
			for i := range ledger.Anchors {
				if ledger.Anchors[i].ID == id {
					target = &ledger.Anchors[i]
					break
				}
			}
			if target == nil {
				return cli.ValidationError("ANCHOR_NOT_FOUND", fmt.Sprintf("anchor %q not found in %s.", id, store)).
					WithRemediation("Run `spacepro xr anchors list --store <path>` to see available IDs.")
			}
			target.Shared = true
			data, err := ExportAnchors([]Anchor{*target}, "bundle", ledger.AppID)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil && filepath.Dir(out) != "." {
				return cli.RuntimeError("ANCHOR_SHARE_WRITE_FAILED", err.Error(), err)
			}
			if err := os.WriteFile(out, data, 0o644); err != nil {
				return cli.RuntimeError("ANCHOR_SHARE_WRITE_FAILED", err.Error(), err)
			}
			res := map[string]any{"id": id, "out": out, "format": anchorBundleFormat, "bytes": len(data),
				"note": "Bundle is the offline sharing format; device/cloud anchor sharing on PICO is 真机待验."}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Anchor Share Bundle", color)
				cli.PrintKV(w, "Anchor", id)
				cli.PrintKV(w, "Output", out)
				cli.PrintHint(w, "Import on the other side with `spacepro xr anchors import --file <bundle>`.", color)
			})
		},
	}
	cmd.Flags().StringVar(&store, "store", "", "Ledger JSON path (default ./spacepro-anchors.json)")
	cmd.Flags().StringVar(&id, "id", "", "Anchor ID to share (required)")
	cmd.Flags().StringVar(&out, "out", "", "Share bundle output path (required)")
	_ = cmd.MarkFlagRequired("id")
	_ = cmd.MarkFlagRequired("out")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newAnchorsRelocalizeCmd(app *cli.App) *cobra.Command {
	var store, samplesPath string
	cmd := &cobra.Command{
		Use:   "relocalize --samples FILE",
		Short: "Validate stored anchors against fresh pose samples (relocalized/drifted/lost)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(samplesPath) == "" {
				return cli.ValidationError("SAMPLES_REQUIRED", "--samples is required (JSON {\"samples\":[...]}).")
			}
			data, err := os.ReadFile(samplesPath)
			if err != nil {
				return cli.RuntimeError("SAMPLES_READ_FAILED", err.Error(), err)
			}
			var sf RelocalizationFile
			if err := json.Unmarshal(data, &sf); err != nil {
				return cli.ValidationError("SAMPLES_INVALID", fmt.Sprintf("invalid samples JSON: %v", err))
			}
			if strings.TrimSpace(store) == "" {
				store = DefaultAnchorStore()
			}
			ledger, _, err := loadAnchorStoreOrEmpty(store)
			if err != nil {
				return cli.RuntimeError("ANCHOR_STORE_READ_FAILED", err.Error(), err)
			}
			byID := map[string]Anchor{}
			for _, a := range ledger.Anchors {
				byID[a.ID] = a
			}
			th := DefaultDriftThresholds()
			results := make([]RelocalizationResult, 0, len(sf.Samples))
			counts := map[string]int{}
			for _, s := range sf.Samples {
				stored, ok := byID[s.ID]
				if !ok {
					r := RelocalizationResult{AnchorID: s.ID, Status: "not_found", Confidence: s.Confidence, Thresholds: th,
						Note: "sample references an anchor absent from the ledger"}
					results = append(results, r)
					counts["not_found"]++
					continue
				}
				r := EvaluateRelocalization(stored, s, th)
				results = append(results, r)
				counts[r.Status]++
			}
			payload := map[string]any{
				"store": store, "samples": len(sf.Samples), "results": results, "counts": counts,
				"thresholds": th,
			}
			return app.WriteResult(cmd, nil, payload, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Anchor Relocalization Check", color)
				cli.PrintKV(w, "Samples", strconv.Itoa(len(sf.Samples)))
				cli.PrintKV(w, "Counts", fmt.Sprintf("relocalized=%d drifted=%d lost=%d not_found=%d",
					counts["relocalized"], counts["drifted"], counts["lost"], counts["not_found"]))
				rows := make([][]string, 0, len(results))
				for _, r := range results {
					rows = append(rows, []string{r.AnchorID, r.Status,
						fmt.Sprintf("%.3f", r.PositionDriftM), fmt.Sprintf("%.1f", r.AngularDriftDeg),
						strconv.FormatFloat(r.Confidence, 'f', 2, 64)})
				}
				cli.PrintTable(w, []string{"ANCHOR", "STATUS", "POS DRIFT M", "ANG DRIFT DEG", "CONF"}, rows)
			})
		},
	}
	cmd.Flags().StringVar(&store, "store", "", "Ledger JSON path (default ./spacepro-anchors.json)")
	cmd.Flags().StringVar(&samplesPath, "samples", "", "Relocalization samples JSON file (required)")
	_ = cmd.MarkFlagRequired("samples")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func boolWord(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
