package cast

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// AcceptSchemaVersion is the cast acceptance report contract.
const AcceptSchemaVersion = "cast-accept/v1"

// AcceptTask is the small YAML task card consumed by `spacepro cast accept`.
// The parser supports the documented two-level indentation subset (scalars,
// quoted strings, bool/int/float, nested maps and scalar lists).
type AcceptTask struct {
	Name                string            `yaml:"name"`
	Slug                string            `yaml:"slug"`
	Source              string            `yaml:"source"`
	Transport           string            `yaml:"transport"`
	LocalPort           int               `yaml:"local_port"`
	RemotePort          int               `yaml:"remote_port"`
	Host                string            `yaml:"host"`
	DurationSec         int               `yaml:"duration_sec"`
	DiagnoseDurationSec int               `yaml:"diagnose_duration_sec"`
	Strict              bool              `yaml:"strict"`
	ObsDoctor           bool              `yaml:"obs_doctor"`
	Thresholds          MeasureThresholds `yaml:"thresholds"`
	Receiver            ReceiverTask      `yaml:"receiver"`
}

// ReceiverTask configures the second-end (receiving side) confirmation.
type ReceiverTask struct {
	Screenshot string `yaml:"screenshot"` // path to a second-end screenshot artifact
	Manual     bool   `yaml:"manual"`     // provenance: human-provided/manual capture
	Note       string `yaml:"note"`
	Label      string `yaml:"label"`
}

// DefaultAcceptTask returns the spec defaults for an acceptance run.
func DefaultAcceptTask() AcceptTask {
	return AcceptTask{
		Name:                "cast-link-accept",
		Slug:                "cast-link",
		Transport:           "usb",
		LocalPort:           defaultCastLocalPort,
		RemotePort:          defaultCastRemotePort,
		DurationSec:         30,
		DiagnoseDurationSec: 5,
		ObsDoctor:           true,
		Thresholds:          DefaultMeasureThresholds(),
		Receiver:            ReceiverTask{Label: "second-end"},
	}
}

// AcceptConfig is the resolved runtime configuration for one accept run.
type AcceptConfig struct {
	Task                 AcceptTask
	SourceOverride       string
	OutDir               string
	Strict               bool
	ReceiverShotOverride string
	ReceiverManual       bool
	Now                  func() time.Time
	HeadSHA              string
	SourceCommand        string
}

// AcceptDeps injects the four orchestrated stages for offline tests.
type AcceptDeps struct {
	Diagnose  func(ctx context.Context, opts DiagnoseOptions) (*DiagnoseReport, error)
	Measure   func(ctx context.Context, opts MeasureOptions) (*MeasureReport, error)
	OBSDoctor func(ctx context.Context) (*OBSDoctorReport, *cli.DeviceInfo)
}

// AcceptStageResult is one orchestrated stage in the accept report.
type AcceptStageResult struct {
	ID       string `json:"id"`
	Status   string `json:"status"` // ok | fail | skipped | error
	Detail   string `json:"detail,omitempty"`
	Artifact string `json:"artifact,omitempty"`
}

// ReceiverConfirm is the required second-end evidence block.
type ReceiverConfirm struct {
	SecondEndScreenshot bool   `json:"second_end_screenshot"`
	Path                string `json:"path,omitempty"`
	SHA256              string `json:"sha256,omitempty"`
	Bytes               int64  `json:"bytes,omitempty"`
	Width               int    `json:"width,omitempty"`
	Height              int    `json:"height,omitempty"`
	Manual              bool   `json:"manual"`
	Label               string `json:"label,omitempty"`
	Note                string `json:"note,omitempty"`
}

// QAEvidence is one hashed artifact attached to the claim draft.
type QAEvidence struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
	Tier   string `json:"tier"`
}

// QAClaimDraft is a qa-ledger/v1 `claim` event draft (tier receiver-confirm).
// It is written for the QA ledger workflow to verify/append; accept never
// marks the claim verified itself.
type QAClaimDraft struct {
	Schema        string       `json:"schema"`
	TS            string       `json:"ts"`
	Type          string       `json:"type"`
	ID            string       `json:"id"`
	PromptRef     string       `json:"prompt_ref"`
	Round         int          `json:"round"`
	HeadSHA       string       `json:"head_sha,omitempty"`
	Status        string       `json:"status"`
	Tier          string       `json:"tier"`
	ClaimText     string       `json:"claim_text"`
	Evidence      []QAEvidence `json:"evidence"`
	Reviewer      string       `json:"reviewer"`
	SourceCommand string       `json:"source_command,omitempty"`
}

// AcceptReport is the `spacepro cast accept` data payload and report.json body.
type AcceptReport struct {
	SchemaVersion   string              `json:"schema_version"`
	TaskName        string              `json:"task_name"`
	Slug            string              `json:"slug"`
	GeneratedAt     time.Time           `json:"generated_at"`
	EvidenceDir     string              `json:"evidence_dir"`
	Source          string              `json:"source"`
	Strict          bool                `json:"strict"`
	Stages          []AcceptStageResult `json:"stages"`
	Diagnose        *DiagnoseReport     `json:"diagnose,omitempty"`
	Measure         *MeasureReport      `json:"measure,omitempty"`
	OBSDoctor       *OBSDoctorReport    `json:"obs_doctor,omitempty"`
	ReceiverConfirm ReceiverConfirm     `json:"receiver_confirm"`
	Criteria        map[string]bool     `json:"criteria"`
	ConflictCode    string              `json:"conflict_code,omitempty"`
	Verdict         string              `json:"verdict"` // PASS | FAIL
	Followups       []string            `json:"followups"`
	QAClaimDraft    *QAClaimDraft       `json:"qa_claim_draft,omitempty"`
}

func newAcceptCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		source         string
		taskFile       string
		outDir         string
		strict         bool
		receiverShot   string
		receiverManual bool
	)

	cmd := &cobra.Command{
		Use:     "accept",
		Short:   "Orchestrate diagnose -> measure -> obs-doctor -> second-end receiver confirmation into a device-acceptance evidence report and QA claim draft",
		Example: "  spacepro cast accept --source http://127.0.0.1:13342/test.flv?abr_pts=-800 --task cast-accept.yaml --out docs/device-evidence/cast-link/20261205-0900-local --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			task := DefaultAcceptTask()
			if strings.TrimSpace(taskFile) != "" {
				raw, rerr := os.ReadFile(taskFile)
				if rerr != nil {
					return cli.ValidationError("CAST_TASK_FILE", fmt.Sprintf("Cannot read task YAML %q: %v", taskFile, rerr)).
						WithRemediation("Pass an existing YAML task card (see docs/CAST_MEASURE_ACCEPT.md).")
				}
				parsed, perr := ParseAcceptTask(raw)
				if perr != nil {
					return perr
				}
				task = *parsed
			}

			src := strings.TrimSpace(source)
			if src == "" {
				src = strings.TrimSpace(task.Source)
			}
			if src == "" {
				return cli.ValidationError("CAST_ACCEPT_SOURCE_REQUIRED", "Pass --source <flv-url|file> or set source in the task YAML.")
			}

			out := strings.TrimSpace(outDir)
			if out == "" {
				slug := strings.TrimSpace(task.Slug)
				if slug == "" {
					slug = "cast-link"
				}
				out = filepath.Join(".", fmt.Sprintf("cast-accept-%s-%s", slug, time.Now().Format("20060102-150405")))
			}

			headSHA := ""
			if res, herr := app.Runner.Run(cmd.Context(), "git", "rev-parse", "HEAD"); herr == nil {
				headSHA = strings.TrimSpace(res.Stdout)
			}
			sourceCmd := fmt.Sprintf("spacepro cast accept --source %s --task %s --out %s%s",
				src, taskFile, out, map[bool]string{true: " --strict", false: ""}[strict || task.Strict])

			cfg := AcceptConfig{
				Task:                 task,
				SourceOverride:       src,
				OutDir:               out,
				Strict:               strict || task.Strict,
				ReceiverShotOverride: strings.TrimSpace(receiverShot),
				ReceiverManual:       receiverManual,
				Now:                  hooks.Now,
				HeadSHA:              headSHA,
				SourceCommand:        sourceCmd,
			}

			var (
				rep *AcceptReport
				err error
			)
			if hooks.RunAccept != nil {
				rep, err = hooks.RunAccept(cmd.Context(), cfg)
			} else {
				deps := AcceptDeps{
					Diagnose: func(ctx context.Context, o DiagnoseOptions) (*DiagnoseReport, error) {
						return RunDiagnose(ctx, o, DiagnoseDeps{
							Runner:          app.Runner,
							HTTPClient:      hooks.httpClient(),
							DialCheck:       hooks.dialCheck,
							Now:             hooks.Now,
							SpaceProVersion: app.Version,
						})
					},
					Measure: func(ctx context.Context, o MeasureOptions) (*MeasureReport, error) {
						return RunMeasure(ctx, o, MeasureDeps{Runner: app.Runner, Now: hooks.Now})
					},
					OBSDoctor: func(ctx context.Context) (*OBSDoctorReport, *cli.DeviceInfo) {
						return RunOBSDoctor(ctx, app, hooks, task.Host, task.RemotePort)
					},
				}
				rep, err = RunAccept(cmd.Context(), cfg, deps)
			}
			if err != nil && rep == nil {
				return err
			}

			render := func(w io.Writer, color bool) { renderAcceptHuman(w, color, rep, app.Redact) }
			if err != nil {
				return app.WriteFailedResult(cmd, nil, rep, err, render)
			}
			if rep.ConflictCode != "" {
				return app.WriteFailedResult(cmd, nil, rep,
					cli.ConflictError("CAST_ACCEPT_CONFLICT",
						"cast accept stopped on a PDC vs PICO Connect/OBS mutex conflict.",
						"Resolve the single-writer conflict (quit PDC or PICO Connect/ps_server) and re-run accept.",
						"spacepro cast obs-doctor --strict --json"),
					render)
			}
			if rep.Verdict != "PASS" {
				return app.WriteFailedResult(cmd, nil, rep,
					cli.RuntimeError("CAST_ACCEPT_NOT_PASS",
						fmt.Sprintf("cast accept verdict=%s; criteria: %s", rep.Verdict, formatCriteria(rep.Criteria)), nil),
					render)
			}
			return app.WriteResult(cmd, nil, rep, render)
		},
	}

	cmd.Flags().StringVar(&source, "source", "", "FLV URL or local media file to measure (overrides task source)")
	cmd.Flags().StringVar(&taskFile, "task", "", "Acceptance task YAML (thresholds, transport, receiver config)")
	cmd.Flags().StringVar(&outDir, "out", "", "Evidence directory (default ./cast-accept-<slug>-<timestamp>)")
	cmd.Flags().BoolVar(&strict, "strict", false, "Treat OBS doctor warnings as failures")
	cmd.Flags().StringVar(&receiverShot, "receiver-shot", "", "Path to the second-end receiver screenshot (overrides task receiver.screenshot)")
	cmd.Flags().BoolVar(&receiverManual, "receiver-manual", false, "Mark the receiver confirmation as manually provided by the operator")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

// RunAccept runs the four stages, aggregates criteria, writes report.json /
// report.md and the qa claim draft, and returns the report plus the first
// hard stage error (e.g. ffmpeg missing / source unreachable) when one occurred.
func RunAccept(ctx context.Context, cfg AcceptConfig, deps AcceptDeps) (*AcceptReport, error) {
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	source := strings.TrimSpace(cfg.SourceOverride)
	if source == "" {
		source = strings.TrimSpace(cfg.Task.Source)
	}
	if source == "" {
		return nil, cli.ValidationError("CAST_ACCEPT_SOURCE_REQUIRED", "A source is required via --source or the task YAML.")
	}
	outDir := strings.TrimSpace(cfg.OutDir)
	if outDir == "" {
		d, mkErr := os.MkdirTemp("", "spacepro-cast-accept-")
		if mkErr != nil {
			return nil, cli.RuntimeError("CAST_OUT_DIR", "Could not create evidence directory.", mkErr)
		}
		outDir = d
	}
	if abs, absErr := filepath.Abs(outDir); absErr == nil {
		outDir = abs
	}
	if mkErr := os.MkdirAll(filepath.Join(outDir, "receiver"), 0o755); mkErr != nil {
		return nil, cli.RuntimeError("CAST_OUT_DIR", "Cannot create evidence directory.", mkErr)
	}

	task := cfg.Task
	rep := &AcceptReport{
		SchemaVersion: AcceptSchemaVersion,
		TaskName:      task.Name,
		Slug:          task.Slug,
		GeneratedAt:   now().UTC(),
		EvidenceDir:   outDir,
		Source:        source,
		Strict:        cfg.Strict,
		Stages:        []AcceptStageResult{},
		Criteria:      map[string]bool{},
		Followups:     []string{},
	}
	var hardErr error
	recordHard := func(err error) {
		if err != nil && hardErr == nil {
			hardErr = err
		}
	}

	// Stage 1: diagnose.
	diagOpts := DiagnoseOptions{
		Transport:   orDefault(task.Transport, "usb"),
		LocalPort:   orDefaultInt(task.LocalPort, defaultCastLocalPort),
		RemotePort:  orDefaultInt(task.RemotePort, defaultCastRemotePort),
		Host:        task.Host,
		DurationSec: orDefaultInt(task.DiagnoseDurationSec, 5),
	}
	if deps.Diagnose == nil {
		rep.Stages = append(rep.Stages, AcceptStageResult{ID: "diagnose", Status: "error", Detail: "diagnose stage runner not injected"})
	} else {
		drep, derr := deps.Diagnose(ctx, diagOpts)
		if derr != nil {
			recordHard(derr)
			rep.Stages = append(rep.Stages, AcceptStageResult{ID: "diagnose", Status: "error", Detail: cli.AsCLIError(derr).Detail.Code + ": " + derr.Error()})
		} else {
			rep.Diagnose = drep
			artifact := "diagnose.json"
			_ = writeJSONFile(filepath.Join(outDir, artifact), drep)
			status := "ok"
			detail := "verdict_code=" + drep.VerdictCode
			if drep.VerdictCode != VerdictOK {
				status = "fail"
				rep.Followups = append(rep.Followups, "diagnose:"+drep.VerdictCode)
			}
			rep.Stages = append(rep.Stages, AcceptStageResult{ID: "diagnose", Status: status, Detail: detail, Artifact: artifact})
			if drep.VerdictCode == VerdictPDCConnectConflict {
				rep.ConflictCode = VerdictPDCConnectConflict
			}
		}
	}

	// Stage 2: measure (artifacts land in <out>/measure).
	measureDir := filepath.Join(outDir, "measure")
	measOpts := MeasureOptions{
		Source:          source,
		DurationSec:     orDefaultInt(task.DurationSec, 30),
		OutDir:          measureDir,
		Thresholds:      task.Thresholds,
		SpaceProVersion: "",
	}
	if deps.Measure == nil {
		rep.Stages = append(rep.Stages, AcceptStageResult{ID: "measure", Status: "error", Detail: "measure stage runner not injected"})
	} else {
		mrep, merr := deps.Measure(ctx, measOpts)
		if merr != nil {
			recordHard(merr)
			rep.Stages = append(rep.Stages, AcceptStageResult{ID: "measure", Status: "error", Detail: cli.AsCLIError(merr).Detail.Code + ": " + merr.Error()})
		} else {
			rep.Measure = mrep
			status := "ok"
			detail := fmt.Sprintf("verdict=%s real_change_fps=%.2f black_ratio=%.4f", mrep.Verdict, mrep.Measured.RealChangeFPS, mrep.Measured.BlackRatio)
			if mrep.Verdict != "pass" {
				status = "fail"
				for _, c := range mrep.Checks {
					if !c.Pass {
						rep.Followups = append(rep.Followups, "measure-check:"+c.ID)
					}
				}
			}
			rep.Stages = append(rep.Stages, AcceptStageResult{ID: "measure", Status: status, Detail: detail, Artifact: "measure/metrics.json"})
		}
	}

	// Stage 3: obs-doctor (read-only).
	if !task.ObsDoctor {
		rep.Stages = append(rep.Stages, AcceptStageResult{ID: "obs_doctor", Status: "skipped", Detail: "disabled by task obs_doctor=false"})
		rep.Criteria["obs_doctor_ok"] = true
	} else if deps.OBSDoctor == nil {
		rep.Stages = append(rep.Stages, AcceptStageResult{ID: "obs_doctor", Status: "error", Detail: "obs-doctor stage runner not injected"})
	} else {
		orep, _ := deps.OBSDoctor(ctx)
		rep.OBSDoctor = orep
		_ = writeJSONFile(filepath.Join(outDir, "obs-doctor.json"), orep)
		status := "ok"
		if orep.Status == "conflict" {
			status = "fail"
			rep.ConflictCode = VerdictPDCConnectConflict
			rep.Followups = append(rep.Followups, "obs-doctor:conflict")
		} else if cfg.Strict && orep.Status == "warn" {
			status = "fail"
			rep.Followups = append(rep.Followups, "obs-doctor:warn-strict")
		} else if orep.Status == "warn" {
			rep.Followups = append(rep.Followups, "obs-doctor:warn")
		}
		rep.Stages = append(rep.Stages, AcceptStageResult{ID: "obs_doctor", Status: status, Detail: "status=" + orep.Status, Artifact: "obs-doctor.json"})
	}

	// Stage 4: second-end receiver screenshot / manual confirmation.
	shotPath := strings.TrimSpace(cfg.ReceiverShotOverride)
	if shotPath == "" {
		shotPath = strings.TrimSpace(task.Receiver.Screenshot)
	}
	rc := ReceiverConfirm{
		Manual: cfg.ReceiverManual || task.Receiver.Manual,
		Label:  task.Receiver.Label,
		Note:   task.Receiver.Note,
	}
	if shotPath != "" {
		info, err := ingestReceiverScreenshot(shotPath, filepath.Join(outDir, "receiver"))
		if err != nil {
			rep.Stages = append(rep.Stages, AcceptStageResult{ID: "receiver_confirm", Status: "error", Detail: err.Error()})
			rc.Note = joinNote(rc.Note, "screenshot ingest failed: "+err.Error())
		} else {
			rc.SecondEndScreenshot = true
			rc.Path = info.relPath
			rc.SHA256 = info.sha
			rc.Bytes = info.bytes
			rc.Width = info.width
			rc.Height = info.height
			rep.Stages = append(rep.Stages, AcceptStageResult{
				ID: "receiver_confirm", Status: "ok",
				Detail:   fmt.Sprintf("%s %dx%d sha256=%s", info.relPath, info.width, info.height, info.sha[:12]),
				Artifact: info.relPath,
			})
		}
	} else {
		rep.Stages = append(rep.Stages, AcceptStageResult{
			ID: "receiver_confirm", Status: "fail",
			Detail: "No second-end screenshot provided (--receiver-shot or receiver.screenshot in task YAML); manual flag alone is not primary evidence.",
		})
		if rc.Manual {
			rc.Note = joinNote(rc.Note, "operator marked manual confirmation but no screenshot artifact was attached")
		}
		rep.Followups = append(rep.Followups, "receiver-confirm:missing-screenshot")
	}
	rep.ReceiverConfirm = rc

	// Aggregate criteria.
	rep.Criteria["diagnose_ok"] = rep.Diagnose != nil && rep.Diagnose.VerdictCode == VerdictOK
	rep.Criteria["measure_pass"] = rep.Measure != nil && rep.Measure.Verdict == "pass"
	if task.ObsDoctor && rep.OBSDoctor != nil {
		obsOK := rep.OBSDoctor.Status != "conflict" && (!cfg.Strict || rep.OBSDoctor.Status != "warn")
		rep.Criteria["obs_doctor_ok"] = obsOK
	}
	rep.Criteria["receiver_confirm"] = rc.SecondEndScreenshot && rc.SHA256 != ""
	rep.Criteria["no_mutex_conflict"] = rep.ConflictCode == ""

	verdict := "PASS"
	for _, ok := range rep.Criteria {
		if !ok {
			verdict = "FAIL"
			break
		}
	}
	rep.Verdict = verdict

	// QA ledger claim draft (tier=receiver-confirm), never self-verified.
	rep.QAClaimDraft = buildQAClaimDraft(cfg, task, rep, outDir)
	if draftBytes, derr := json.MarshalIndent(rep.QAClaimDraft, "", "  "); derr == nil {
		_ = os.WriteFile(filepath.Join(outDir, "qa-claim-draft.json"), draftBytes, 0o644)
	}

	if err := writeJSONFile(filepath.Join(outDir, "report.json"), rep); err != nil {
		recordHard(cli.RuntimeError("CAST_REPORT_WRITE", "Failed to write report.json.", err))
	}
	if err := writeAcceptMarkdown(filepath.Join(outDir, "report.md"), rep); err != nil {
		recordHard(cli.RuntimeError("CAST_REPORT_WRITE", "Failed to write report.md.", err))
	}
	return rep, hardErr
}

type receiverIngest struct {
	relPath string
	sha     string
	bytes   int64
	width   int
	height  int
}

func ingestReceiverScreenshot(srcPath, receiverDir string) (*receiverIngest, error) {
	st, err := os.Stat(srcPath)
	if err != nil {
		return nil, fmt.Errorf("receiver screenshot not readable: %w", err)
	}
	if !st.Mode().IsRegular() || st.Size() == 0 {
		return nil, fmt.Errorf("receiver screenshot must be a non-empty regular file")
	}
	raw, err := os.ReadFile(srcPath)
	if err != nil {
		return nil, err
	}
	ext, w, h := sniffImage(raw)
	if ext == "" {
		return nil, fmt.Errorf("receiver screenshot is not a PNG/JPEG/GIF/WebP image")
	}
	if err := os.MkdirAll(receiverDir, 0o755); err != nil {
		return nil, err
	}
	dstName := "second-end" + ext
	dst := filepath.Join(receiverDir, dstName)
	if err := os.WriteFile(dst, raw, 0o644); err != nil {
		return nil, err
	}
	sum := sha256.Sum256(raw)
	return &receiverIngest{
		relPath: filepath.ToSlash(filepath.Join("receiver", dstName)),
		sha:     hex.EncodeToString(sum[:]),
		bytes:   int64(len(raw)),
		width:   w,
		height:  h,
	}, nil
}

func sniffImage(b []byte) (ext string, w, h int) {
	cfg, _, err := image.DecodeConfig(strings.NewReader(string(b)))
	if err == nil && cfg.Width > 0 {
		if len(b) >= 8 && bytesHasPrefix(b, []byte{0x89, 'P', 'N', 'G'}) {
			return ".png", cfg.Width, cfg.Height
		}
		if len(b) >= 3 && b[0] == 0xff && b[1] == 0xd8 && b[2] == 0xff {
			return ".jpg", cfg.Width, cfg.Height
		}
		if string(b[:3]) == "GIF" {
			return ".gif", cfg.Width, cfg.Height
		}
	}
	if len(b) >= 12 && string(b[0:4]) == "RIFF" && string(b[8:12]) == "WEBP" {
		return ".webp", 0, 0
	}
	return "", 0, 0
}

func bytesHasPrefix(b, prefix []byte) bool {
	if len(b) < len(prefix) {
		return false
	}
	for i := range prefix {
		if b[i] != prefix[i] {
			return false
		}
	}
	return true
}

func buildQAClaimDraft(cfg AcceptConfig, task AcceptTask, rep *AcceptReport, outDir string) *QAClaimDraft {
	now := rep.GeneratedAt
	slug := task.Slug
	if slug == "" {
		slug = "cast-link"
	}
	draft := &QAClaimDraft{
		Schema:        "qa-ledger/v1",
		TS:            now.UTC().Format(time.RFC3339),
		Type:          "claim",
		ID:            fmt.Sprintf("cast-accept-%s-%s", slug, now.UTC().Format("20060102T150405Z")),
		PromptRef:     "cast-measure-accept-a",
		Round:         1,
		HeadSHA:       cfg.HeadSHA,
		Status:        "unverified",
		Tier:          "receiver-confirm",
		Reviewer:      "",
		SourceCommand: cfg.SourceCommand,
		Evidence:      []QAEvidence{},
	}
	addEvidence := func(rel, tier string) {
		abs := filepath.Join(outDir, filepath.FromSlash(rel))
		sum, size, err := hashFile(abs)
		if err != nil {
			return
		}
		draft.Evidence = append(draft.Evidence, QAEvidence{Path: rel, SHA256: sum, Bytes: size, Tier: tier})
	}
	if rep.ReceiverConfirm.SecondEndScreenshot {
		addEvidence(rep.ReceiverConfirm.Path, "receiver-confirm")
	}
	addEvidence("measure/metrics.json", "offline-dsp")
	addEvidence("diagnose.json", "process-liveness")
	addEvidence("obs-doctor.json", "process-liveness")

	changeFPS := 0.0
	blackRatio := 0.0
	if rep.Measure != nil {
		changeFPS = rep.Measure.Measured.RealChangeFPS
		blackRatio = rep.Measure.Measured.BlackRatio
	}
	diagCode := "not-run"
	if rep.Diagnose != nil {
		diagCode = rep.Diagnose.VerdictCode
	}
	draft.ClaimText = fmt.Sprintf(
		"PICO Space Pro 投屏链路一跳一证验收（%s）：verdict=%s，diagnose=%s，measure=%s（real_change_fps=%.2f，black_ratio=%.4f），接收端截图=%v；本草稿为 unverified claim，需 QA ledger 复核证据哈希后 verify。",
		task.Name, rep.Verdict, diagCode, map[bool]string{true: "pass", false: "fail"}[rep.Measure != nil && rep.Measure.Verdict == "pass"],
		changeFPS, blackRatio, rep.ReceiverConfirm.SecondEndScreenshot)
	return draft
}

func hashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), size, nil
}

func writeAcceptMarkdown(path string, rep *AcceptReport) error {
	var b strings.Builder
	b.WriteString("# Cast Accept Report — 投屏链路一跳一证验收\n\n")
	fmt.Fprintf(&b, "- Schema: `%s`\n", rep.SchemaVersion)
	fmt.Fprintf(&b, "- Task: %s (`%s`)\n", rep.TaskName, rep.Slug)
	fmt.Fprintf(&b, "- Generated: %s\n", rep.GeneratedAt.Format(time.RFC3339))
	fmt.Fprintf(&b, "- Source: `%s`\n", cli.RedactString(rep.Source))
	fmt.Fprintf(&b, "- Strict: %t\n", rep.Strict)
	fmt.Fprintf(&b, "- Evidence dir: `%s`\n\n", rep.EvidenceDir)
	fmt.Fprintf(&b, "## Verdict: **%s**\n\n", rep.Verdict)
	if rep.ConflictCode != "" {
		fmt.Fprintf(&b, "Conflict code: `%s` (CLI exit 5)\n\n", rep.ConflictCode)
	}
	b.WriteString("## Criteria\n\n| Criterion | Pass |\n| --- | --- |\n")
	for _, k := range []string{"diagnose_ok", "measure_pass", "obs_doctor_ok", "receiver_confirm", "no_mutex_conflict"} {
		fmt.Fprintf(&b, "| %s | %t |\n", k, rep.Criteria[k])
	}
	b.WriteString("\n## Stages\n\n| Stage | Status | Detail | Artifact |\n| --- | --- | --- | --- |\n")
	for _, s := range rep.Stages {
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", s.ID, s.Status, cli.RedactString(s.Detail), s.Artifact)
	}
	if rep.Measure != nil {
		m := rep.Measure.Measured
		fmt.Fprintf(&b, "\n## Measure\n\n- verdict: `%s`\n- decoded_frames: %d\n- real_change_fps: %.2f (nominal %.2f not counted)\n- black_ratio: %.4f, black_segments: %d\n- freeze_segments: %d\n- stalls: %d, timestamp_gaps_p95_ms: %.1f\n- metrics_sha256: `%s`\n",
			rep.Measure.Verdict, m.DecodedFrames, m.RealChangeFPS, rep.Measure.FFProbe.FPSNominal,
			m.BlackRatio, len(m.BlackSegments), len(m.FreezeSegments), len(m.Stalls), m.TimestampGapsP95MS, rep.Measure.MetricsSHA256)
		b.WriteString("\n| Check | Pass | Detail |\n| --- | --- | --- |\n")
		for _, c := range rep.Measure.Checks {
			fmt.Fprintf(&b, "| %s | %t | %s |\n", c.ID, c.Pass, cli.RedactString(c.Detail))
		}
	}
	if rep.Diagnose != nil {
		fmt.Fprintf(&b, "\n## Diagnose\n\nverdict_code: `%s`\n\n| Stage | Status | Evidence |\n| --- | --- | --- |\n", rep.Diagnose.VerdictCode)
		for _, s := range rep.Diagnose.Stages {
			fmt.Fprintf(&b, "| %s | %s | %s |\n", s.ID, s.Status, cli.RedactString(s.Evidence))
		}
	}
	rc := rep.ReceiverConfirm
	b.WriteString("\n## Receiver confirmation (second end)\n\n")
	fmt.Fprintf(&b, "- second_end_screenshot: %t\n", rc.SecondEndScreenshot)
	if rc.Path != "" {
		fmt.Fprintf(&b, "- path: `%s`\n- sha256: `%s`\n- bytes: %d, dimensions: %dx%d\n", rc.Path, rc.SHA256, rc.Bytes, rc.Width, rc.Height)
	}
	fmt.Fprintf(&b, "- manual: %t\n", rc.Manual)
	if rc.Note != "" {
		fmt.Fprintf(&b, "- note: %s\n", cli.RedactString(rc.Note))
	}
	if rep.QAClaimDraft != nil {
		fmt.Fprintf(&b, "\n## QA ledger claim draft\n\n- File: `qa-claim-draft.json`\n- Claim id: `%s`\n- Tier: `%s`, status: `%s` (draft; not verified by this command)\n",
			rep.QAClaimDraft.ID, rep.QAClaimDraft.Tier, rep.QAClaimDraft.Status)
	}
	if len(rep.Followups) > 0 {
		b.WriteString("\n## Followups\n\n")
		for _, f := range rep.Followups {
			fmt.Fprintf(&b, "- %s\n", f)
		}
	}
	b.WriteString("\n> 本报告由 `spacepro cast accept` 生成；PASS 要求诊断 ok、量化阈值全过、OBS 无冲突且存在带哈希的接收端截图。Agent 不代用户勾选佩戴/目视结论。\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func renderAcceptHuman(w io.Writer, color bool, rep *AcceptReport, redact func(string) string) {
	if rep == nil {
		return
	}
	cli.PrintHeader(w, "Cast Link Acceptance", color)
	cli.PrintKV(w, "Verdict", cli.Badge(rep.Verdict, color))
	cli.PrintKV(w, "Source", redact(rep.Source))
	cli.PrintKV(w, "Evidence dir", rep.EvidenceDir)
	if rep.ConflictCode != "" {
		cli.PrintKV(w, "Conflict", rep.ConflictCode)
	}
	fmt.Fprintln(w)
	rows := make([][]string, 0, len(rep.Stages))
	for _, s := range rep.Stages {
		rows = append(rows, []string{cli.Badge(s.Status, color), s.ID, redact(s.Detail)})
	}
	cli.PrintTable(w, []string{"STATUS", "STAGE", "DETAIL"}, rows)
	fmt.Fprintln(w)
	for k, v := range rep.Criteria {
		cli.PrintKV(w, "criterion "+k, cli.Badge(map[bool]string{true: "PASS", false: "FAIL"}[v], color))
	}
	rc := rep.ReceiverConfirm
	if rc.SecondEndScreenshot {
		cli.PrintKV(w, "Receiver shot", fmt.Sprintf("%s sha256=%s", rc.Path, rc.SHA256[:12]))
	} else {
		cli.PrintWarning(w, "No receiver-confirm screenshot; verdict cannot be PASS.", color)
	}
	if rep.QAClaimDraft != nil {
		cli.PrintKV(w, "QA claim draft", "qa-claim-draft.json (tier=receiver-confirm, status=unverified)")
	}
}

func orDefault(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

func orDefaultInt(v, def int) int {
	if v == 0 {
		return def
	}
	return v
}

func joinNote(a, b string) string {
	if strings.TrimSpace(a) == "" {
		return b
	}
	return a + " | " + b
}

func formatCriteria(c map[string]bool) string {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	sortStrings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%t", k, c[k]))
	}
	return strings.Join(parts, ", ")
}

// ---- Minimal YAML subset parser for AcceptTask ----

type yamlLine struct {
	indent int
	text   string
	no     int
}

// ParseAcceptTask parses the documented task YAML subset into an AcceptTask.
func ParseAcceptTask(data []byte) (*AcceptTask, error) {
	lines := []yamlLine{}
	for i, raw := range strings.Split(string(data), "\n") {
		line := stripYAMLComment(raw)
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := 0
		for indent < len(line) && line[indent] == ' ' {
			indent++
		}
		lines = append(lines, yamlLine{indent: indent, text: strings.TrimSpace(line), no: i + 1})
	}
	root := map[string]any{}
	for i := 0; i < len(lines); i++ {
		ln := lines[i]
		if ln.indent != 0 || strings.HasPrefix(ln.text, "-") {
			continue
		}
		key, val, ok := splitYAMLKV(ln.text)
		if !ok {
			return nil, cli.ValidationError("CAST_TASK_YAML", fmt.Sprintf("Invalid YAML task line %d: %q (expected key: value).", ln.no, ln.text))
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if val == "" {
			// Nested map or list block.
			child := map[string]any{}
			isList := false
			list := []any{}
			j := i + 1
			for j < len(lines) && lines[j].indent > 0 {
				cl := lines[j]
				if cl.indent <= ln.indent {
					break
				}
				if strings.HasPrefix(cl.text, "- ") || cl.text == "-" {
					isList = true
					item := strings.TrimSpace(strings.TrimPrefix(cl.text, "-"))
					if item == "" {
						j++
						continue
					}
					list = append(list, parseYAMLScalar(item))
					j++
					continue
				}
				ck, cv, cok := splitYAMLKV(cl.text)
				if !cok {
					return nil, cli.ValidationError("CAST_TASK_YAML", fmt.Sprintf("Invalid nested YAML line %d: %q.", cl.no, cl.text))
				}
				child[strings.TrimSpace(ck)] = parseYAMLScalar(strings.TrimSpace(cv))
				j++
			}
			if isList {
				root[key] = list
			} else {
				root[key] = child
			}
			i = j - 1
		} else {
			root[key] = parseYAMLScalar(val)
		}
	}
	return taskFromMap(root)
}

func stripYAMLComment(line string) string {
	inSingle, inDouble := false, false
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch c {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '#':
			if !inSingle && !inDouble && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t') {
				return line[:i]
			}
		}
	}
	return line
}

func splitYAMLKV(text string) (string, string, bool) {
	inSingle, inDouble := false, false
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case ':':
			if !inSingle && !inDouble && (i+1 == len(text) || text[i+1] == ' ') {
				return text[:i], text[i+1:], true
			}
		}
	}
	return "", "", false
}

func parseYAMLScalar(v string) any {
	v = strings.TrimSpace(v)
	if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"') {
		if s, err := strconv.Unquote(v); err == nil {
			return s
		}
		return v[1 : len(v)-1]
	}
	if len(v) >= 2 && v[0] == '\'' && v[len(v)-1] == '\'' {
		return strings.ReplaceAll(v[1:len(v)-1], "''", "'")
	}
	switch strings.ToLower(v) {
	case "true", "yes", "on":
		return true
	case "false", "no", "off":
		return false
	case "null", "~", "":
		return nil
	}
	if n, err := strconv.Atoi(v); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(v, 64); err == nil {
		return f
	}
	return v
}

func taskFromMap(root map[string]any) (*AcceptTask, error) {
	t := DefaultAcceptTask()
	var err error
	if v, ok := root["name"]; ok {
		t.Name = yamlString(v)
	}
	if v, ok := root["slug"]; ok {
		t.Slug = yamlString(v)
	}
	if v, ok := root["source"]; ok {
		t.Source = yamlString(v)
	}
	if v, ok := root["transport"]; ok {
		t.Transport = strings.ToLower(yamlString(v))
	}
	if v, ok := root["local_port"]; ok {
		t.LocalPort, err = yamlInt(v)
		if err != nil {
			return nil, cli.ValidationError("CAST_TASK_YAML", "local_port must be an integer.")
		}
	}
	if v, ok := root["remote_port"]; ok {
		t.RemotePort, err = yamlInt(v)
		if err != nil {
			return nil, cli.ValidationError("CAST_TASK_YAML", "remote_port must be an integer.")
		}
	}
	if v, ok := root["host"]; ok {
		t.Host = yamlString(v)
	}
	if v, ok := root["duration_sec"]; ok {
		t.DurationSec, err = yamlInt(v)
		if err != nil {
			return nil, cli.ValidationError("CAST_TASK_YAML", "duration_sec must be an integer.")
		}
	}
	if v, ok := root["diagnose_duration_sec"]; ok {
		t.DiagnoseDurationSec, err = yamlInt(v)
		if err != nil {
			return nil, cli.ValidationError("CAST_TASK_YAML", "diagnose_duration_sec must be an integer.")
		}
	}
	if v, ok := root["strict"]; ok {
		t.Strict = yamlBool(v)
	}
	if v, ok := root["obs_doctor"]; ok {
		t.ObsDoctor = yamlBool(v)
	}
	if tm, ok := root["thresholds"].(map[string]any); ok {
		th := DefaultMeasureThresholds()
		if v, ok := tm["min_real_change_fps"]; ok {
			th.MinRealChangeFPS = yamlFloat(v)
		}
		if v, ok := tm["max_black_ratio"]; ok {
			th.MaxBlackRatio = yamlFloat(v)
		}
		if v, ok := tm["max_freeze_sec"]; ok {
			th.MaxFreezeSec = yamlFloat(v)
		}
		if v, ok := tm["max_stall_gap_ms"]; ok {
			th.MaxStallGapMS = yamlFloat(v)
		}
		t.Thresholds = th
	}
	if rm, ok := root["receiver"].(map[string]any); ok {
		if v, ok := rm["screenshot"]; ok {
			t.Receiver.Screenshot = yamlString(v)
		}
		if v, ok := rm["manual"]; ok {
			t.Receiver.Manual = yamlBool(v)
		}
		if v, ok := rm["note"]; ok {
			t.Receiver.Note = yamlString(v)
		}
		if v, ok := rm["label"]; ok {
			t.Receiver.Label = yamlString(v)
		}
	}
	if t.Transport != "usb" && t.Transport != "wifi" {
		return nil, cli.ValidationError("CAST_TASK_YAML", fmt.Sprintf("transport must be usb or wifi, got %q.", t.Transport))
	}
	return &t, nil
}

func yamlString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", x)
	}
}

func yamlBool(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		return strings.EqualFold(x, "true") || x == "1" || strings.EqualFold(x, "yes")
	case int:
		return x != 0
	case float64:
		return x != 0
	}
	return false
}

func yamlInt(v any) (int, error) {
	switch x := v.(type) {
	case int:
		return x, nil
	case float64:
		return int(x), nil
	case string:
		return strconv.Atoi(strings.TrimSpace(x))
	}
	return 0, fmt.Errorf("not an integer: %v", v)
}

func yamlFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int:
		return float64(x)
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f
	}
	return 0
}

// sortStrings is a tiny indirection so accept.go does not import sort just
// for one helper in this file's formatting path.
func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j-1] > s[j]; j-- {
			s[j-1], s[j] = s[j], s[j-1]
		}
	}
}
