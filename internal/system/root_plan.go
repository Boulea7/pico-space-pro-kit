package system

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// T42 root safety package: verdict-aware root planning, host-side partition
// backup with a SHA256 manifest, and verified rollback step generation.
//
// Boundary (per the workflow rules): this command never performs unlock,
// flash, or root exploitation. The backup stage only reads partition images
// from the device and writes them under the user-chosen backup directory;
// rollback stage verifies the manifest and emits the restore commands. Actual
// device write/root execution stays with the user and the F-zone root helper
// (scripts/spacepro-root-helper.sh, T43) under explicit authorization.

// RootBackupSchemaVersion is the versioned backup manifest contract.
const RootBackupSchemaVersion = "spacepro.root-backup/v1"

// RootPlanResult is the payload for `spacepro system root-plan`.
type RootPlanResult struct {
	Stage         string              `json:"stage"` // plan | backup | rollback
	Verdict       string              `json:"verdict"`
	BackupDir     string              `json:"backup_dir"`
	DryRun        bool                `json:"dry_run,omitempty"`
	Plan          RootSafetyPlan      `json:"plan"`
	Manifest      *RootBackupManifest `json:"manifest,omitempty"`
	RollbackSteps []RootPlanStep      `json:"rollback_steps,omitempty"`
}

// RootSafetyPlan is the deterministic, reviewable root workflow plan.
type RootSafetyPlan struct {
	Verdict   string         `json:"verdict"` // locked_retail | unlocked | unknown
	BackupDir string         `json:"backup_dir"`
	DualGates []string       `json:"dual_gates"`
	Warnings  []string       `json:"warnings"`
	Steps     []RootPlanStep `json:"steps"`
}

// RootPlanStep is one ordered plan step.
type RootPlanStep struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Kind    string   `json:"kind"` // read | backup | manual | write | verify
	Risk    string   `json:"risk"` // safe | modify | high_risk
	Command []string `json:"command,omitempty"`
	Detail  string   `json:"detail,omitempty"`
}

// RootBackupRecord describes one backed-up partition image.
type RootBackupRecord struct {
	Partition string `json:"partition"`      // logical name, e.g. boot
	Slot      string `json:"slot,omitempty"` // e.g. _a
	Remote    string `json:"remote"`
	File      string `json:"file"` // basename inside BackupDir
	SHA256    string `json:"sha256"`
	Bytes     int64  `json:"bytes"`
}

// RootBackupManifest is written to <BackupDir>/root-backup-manifest.json.
type RootBackupManifest struct {
	SchemaVersion string             `json:"schema_version"`
	CreatedAt     string             `json:"created_at"`
	DeviceModel   string             `json:"device_model,omitempty"`
	Verdict       string             `json:"verdict"`
	BackupDir     string             `json:"backup_dir"`
	Records       []RootBackupRecord `json:"records"`
}

// rootPartitionSpecs are the A/B partitions a root patch typically touches.
func rootPartitionSpecs() []string {
	return []string{"boot", "init_boot", "vbmeta"}
}

// rootVerdictFromProps mirrors the root-check verdict rules.
func rootVerdictFromProps(props map[string]string) string {
	if props["ro.boot.flash.locked"] == "0" && strings.EqualFold(props["ro.boot.verifiedbootstate"], "orange") {
		return "unlocked"
	}
	if strings.TrimSpace(props["ro.boot.flash.locked"]) != "" || strings.TrimSpace(props["ro.boot.verifiedbootstate"]) != "" {
		return "locked_retail"
	}
	return "unknown"
}

// BuildRootSafetyPlan constructs the deterministic plan for a verdict.
func BuildRootSafetyPlan(verdict, backupDir, slot string) RootSafetyPlan {
	plan := RootSafetyPlan{
		Verdict:   verdict,
		BackupDir: backupDir,
		DualGates: []string{
			"Gate 1 (approval): re-run with --confirm or --yes; on an interactive TTY the command prompts and waits for y/N. Non-interactive runs exit 4 instead of approving.",
			"Gate 2 (risk acknowledgment): pass --ack-root-risk to confirm you understand bootloader unlock wipes data, may void warranty, and a bad flash can brick the headset.",
		},
		Warnings: []string{
			"Bootloader unlock erases all user data and may void the device warranty.",
			"On locked retail PICO OS 6 builds, Microdroid/Gunyah pVM watchdog resets can interrupt root-adjacent work; prefer the rootless /data/local/tmp spacepro-sshd + tailcat bridge unless root is required.",
			"spacepro only plans and backs up; unlock/flash/root execution is performed by the user or the F-zone root helper after explicit authorization.",
		},
		Steps: []RootPlanStep{
			{
				ID: "preflight-root-check", Title: "Read-only bootloader/AVB/SELinux audit",
				Kind: "read", Risk: "safe",
				Command: []string{"spacepro", "system", "root-check", "--json"},
				Detail:  "Confirms ro.boot.flash.locked, verifiedbootstate, vbmeta state, and AVF/hypervisor status.",
			},
		},
	}

	if verdict == "locked_retail" {
		plan.Steps = append(plan.Steps, RootPlanStep{
			ID: "unlock-bootloader", Title: "Unlock bootloader (user physical confirmation, data wipe)",
			Kind: "manual", Risk: "high_risk",
			Command: []string{"adb", "reboot", "bootloader"},
			Detail:  "Then run `fastboot flashing unlock` and confirm on the headset. This wipes /data; Agent never executes this step.",
		})
	}

	for _, part := range rootPartitionSpecs() {
		label := part + slot
		remote := "/dev/block/by-name/" + label
		plan.Steps = append(plan.Steps, RootPlanStep{
			ID: "backup-" + label, Title: "Back up " + label + " partition image to host",
			Kind: "backup", Risk: "safe",
			Command: []string{"adb", "exec-out", fmt.Sprintf("dd if=%s bs=1M 2>/dev/null", remote)},
			Detail:  fmt.Sprintf("Host artifact: %s/%s.img; the backup stage hashes it into root-backup-manifest.json.", backupDir, label),
		})
	}

	plan.Steps = append(plan.Steps,
		RootPlanStep{
			ID: "patch-boot-image", Title: "Patch the boot/init_boot image with the chosen root method on the host",
			Kind: "manual", Risk: "high_risk",
			Detail: "Use the user-owned root toolchain (e.g. Magisk patch) on the backed-up image; the F-zone scripts/spacepro-root-helper.sh provides check/dry-run orchestration (T43). Verify the patched image against the backup manifest before flashing.",
		},
		RootPlanStep{
			ID: "flash-patched-boot", Title: "Flash patched image(s) in fastboot",
			Kind: "write", Risk: "high_risk",
			Command: []string{"fastboot", "flash", "boot" + slot, backupDir + "/boot" + slot + "-patched.img"},
			Detail:  "Repeat for init_boot/vbmeta only if the chosen root method requires it; a wrong image can brick the device.",
		},
		RootPlanStep{
			ID: "verify-root", Title: "Verify unlocked/root state and re-run the read-only audit",
			Kind: "verify", Risk: "safe",
			Command: []string{"spacepro", "system", "root-check", "--require-unlocked", "--json"},
		},
		RootPlanStep{
			ID: "rollback", Title: "Verify backup and generate rollback commands",
			Kind: "write", Risk: "high_risk",
			Command: []string{"spacepro", "system", "root-plan", "--stage", "rollback", "--backup-dir", backupDir, "--confirm", "--ack-root-risk"},
			Detail:  "Rollback verifies SHA256 of every artifact and emits fastboot restore steps from the manifest.",
		},
	)
	return plan
}

// WriteRootBackupManifest persists the manifest with restrictive permissions.
func WriteRootBackupManifest(dir string, m *RootBackupManifest) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create backup dir: %w", err)
	}
	if m.SchemaVersion == "" {
		m.SchemaVersion = RootBackupSchemaVersion
	}
	if m.CreatedAt == "" {
		m.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("encode manifest: %w", err)
	}
	b = append(b, '\n')
	if err := os.WriteFile(filepath.Join(dir, "root-backup-manifest.json"), b, 0o600); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}
	return nil
}

// VerifyRootBackup reads the manifest and re-hashes every artifact.
func VerifyRootBackup(dir string) (*RootBackupManifest, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "root-backup-manifest.json"))
	if err != nil {
		return nil, fmt.Errorf("read root-backup-manifest.json: %w", err)
	}
	var m RootBackupManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("parse root-backup-manifest.json: %w", err)
	}
	for _, r := range m.Records {
		sum, n, err := hashFile(filepath.Join(dir, r.File))
		if err != nil {
			return nil, fmt.Errorf("backup artifact %s unreadable: %w", r.File, err)
		}
		if sum != r.SHA256 || n != r.Bytes {
			return nil, fmt.Errorf("backup artifact %s checksum or size mismatch", r.File)
		}
	}
	return &m, nil
}

func hashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", n, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// BuildRollbackSteps turns a verified manifest into ordered restore steps.
func BuildRollbackSteps(m *RootBackupManifest) []RootPlanStep {
	steps := []RootPlanStep{
		{
			ID: "rollback-verify", Title: "Manifest verified; enter fastboot and restore images",
			Kind: "verify", Risk: "safe",
			Command: []string{"adb", "reboot", "bootloader"},
		},
	}
	for _, r := range m.Records {
		label := r.Partition + r.Slot
		steps = append(steps, RootPlanStep{
			ID:      "restore-" + label,
			Title:   "Restore " + label + " from verified backup",
			Kind:    "write",
			Risk:    "high_risk",
			Command: []string{"fastboot", "flash", label, filepath.Join(m.BackupDir, r.File)},
			Detail:  fmt.Sprintf("SHA256 %s, %d bytes", r.SHA256, r.Bytes),
		})
	}
	return steps
}

func executeRootBackup(ctx context.Context, client *adb.Client, dir, verdict, model, slot string) (*RootBackupManifest, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, cli.RuntimeError("ROOT_BACKUP_DIR_FAILED", fmt.Sprintf("Cannot create backup directory %s: %v", dir, err), err)
	}
	m := &RootBackupManifest{
		SchemaVersion: RootBackupSchemaVersion,
		CreatedAt:     time.Now().UTC().Format(time.RFC3339),
		DeviceModel:   model,
		Verdict:       verdict,
		BackupDir:     dir,
		Records:       []RootBackupRecord{},
	}
	for _, part := range rootPartitionSpecs() {
		label := part + slot
		remote := "/dev/block/by-name/" + label
		file := label + ".img"
		out, err := client.Run(ctx, "exec-out", fmt.Sprintf("dd if=%s bs=1M 2>/dev/null", remote))
		if err != nil {
			return nil, cli.RuntimeError("ROOT_BACKUP_READ_FAILED",
				fmt.Sprintf("Reading partition %s failed: %s", label, strings.TrimSpace(out.Stderr)), err)
		}
		data := []byte(out.Stdout)
		path := filepath.Join(dir, file)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return nil, cli.RuntimeError("ROOT_BACKUP_WRITE_FAILED", fmt.Sprintf("Writing %s failed: %v", path, err), err)
		}
		sum := sha256.Sum256(data)
		m.Records = append(m.Records, RootBackupRecord{
			Partition: part,
			Slot:      slot,
			Remote:    remote,
			File:      file,
			SHA256:    hex.EncodeToString(sum[:]),
			Bytes:     int64(len(data)),
		})
	}
	if err := WriteRootBackupManifest(dir, m); err != nil {
		return nil, cli.RuntimeError("ROOT_BACKUP_MANIFEST_FAILED", err.Error(), err)
	}
	return m, nil
}

func newRootPlanCmd(app *cli.App) *cobra.Command {
	var (
		stage     string
		backupDir string
		ackRisk   bool
	)
	cmd := &cobra.Command{
		Use:   "root-plan",
		Short: "Root safety plan with dual gates, partition backup manifest (SHA256), and verified rollback steps (planning/backup only; no unlock or flash execution)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			switch stage {
			case "plan", "backup", "rollback":
			default:
				return cli.ValidationError("INVALID_ROOT_STAGE", fmt.Sprintf("Invalid --stage %q (expected plan|backup|rollback).", stage))
			}
			if strings.TrimSpace(backupDir) == "" {
				backupDir = filepath.Join(".", "spacepro-root-backup")
			}

			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			props, _ := client.GetProps(ctx,
				"ro.product.model",
				"ro.boot.flash.locked",
				"ro.boot.verifiedbootstate",
				"ro.boot.slot_suffix",
			)
			verdict := rootVerdictFromProps(props)
			model := props["ro.product.model"]
			slot := strings.TrimSpace(props["ro.boot.slot_suffix"])

			plan := BuildRootSafetyPlan(verdict, backupDir, slot)
			res := RootPlanResult{
				Stage:     stage,
				Verdict:   verdict,
				BackupDir: backupDir,
				Plan:      plan,
			}

			// The default plan stage and global --dry-run only read device
			// properties and render the plan; no gate or host writes.
			if app.Options.DryRun || stage == "plan" {
				res.DryRun = app.Options.DryRun
				return renderRootPlan(cmd, app, devInfo, res)
			}

			nextCmd := fmt.Sprintf("spacepro system root-plan --stage %s --backup-dir %s --confirm --ack-root-risk", stage, backupDir)
			if err := app.RequireConfirm(fmt.Sprintf("root %s workflow (partition backup/rollback)", stage), nextCmd); err != nil {
				return err
			}
			if !ackRisk {
				return cli.ValidationError(
					"ROOT_RISK_ACK_REQUIRED",
					"Root workflows need the second gate: pass --ack-root-risk to acknowledge data-wipe, warranty, and brick risks.",
				).WithRemediation("Review the plan with `spacepro system root-plan --json`, then re-run with --confirm --ack-root-risk.")
			}

			switch stage {
			case "backup":
				manifest, err := executeRootBackup(ctx, client, backupDir, verdict, model, slot)
				if err != nil {
					return err
				}
				res.Manifest = manifest
			case "rollback":
				manifest, err := VerifyRootBackup(backupDir)
				if err != nil {
					return cli.ValidationError("ROOT_BACKUP_INVALID", err.Error()).
						WithRemediation("Run the backup stage first: `spacepro system root-plan --stage backup --confirm --ack-root-risk --backup-dir <dir>`.")
				}
				res.Manifest = manifest
				res.RollbackSteps = BuildRollbackSteps(manifest)
			}

			return renderRootPlan(cmd, app, devInfo, res)
		},
	}

	cmd.Flags().StringVar(&stage, "stage", "plan", "Workflow stage: plan | backup | rollback")
	cmd.Flags().StringVar(&backupDir, "backup-dir", "", "Directory for partition images and root-backup-manifest.json (default ./spacepro-root-backup)")
	cmd.Flags().BoolVar(&ackRisk, "ack-root-risk", false, "Second gate: acknowledge root data-wipe/warranty/brick risks")
	// Root workflow is high-risk surface: never expose the command as a
	// read-only MCP tool; the MCP readonly gate blocks it via this annotation.
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func renderRootPlan(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res RootPlanResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "PICO Space Pro Root Safety Plan ("+res.Stage+")", color)
		badge := "UNKNOWN"
		switch res.Verdict {
		case "unlocked":
			badge = "UNLOCKED"
		case "locked_retail":
			badge = "LOCKED RETAIL"
		}
		cli.PrintKV(w, "Verdict", cli.Badge(badge, color))
		cli.PrintKV(w, "Backup directory", res.BackupDir)
		for _, g := range res.Plan.DualGates {
			cli.PrintHint(w, "Gate: "+g, color)
		}
		for _, warn := range res.Plan.Warnings {
			cli.PrintWarning(w, warn, color)
		}
		rows := make([][]string, 0, len(res.Plan.Steps))
		for _, s := range res.Plan.Steps {
			cmdLine := strings.Join(s.Command, " ")
			if cmdLine == "" {
				cmdLine = s.Detail
			}
			rows = append(rows, []string{cli.Badge(s.Risk, color), s.ID, s.Kind, cmdLine})
		}
		cli.PrintTable(w, []string{"RISK", "STEP", "KIND", "COMMAND / NOTE"}, rows)
		if res.Manifest != nil {
			cli.PrintKV(w, "Manifest", RootBackupSchemaVersion+" with "+fmt.Sprint(len(res.Manifest.Records))+" records")
			for _, r := range res.Manifest.Records {
				cli.PrintKV(w, "  "+r.File, fmt.Sprintf("%d bytes sha256=%s", r.Bytes, r.SHA256[:12]+"..."))
			}
		}
		if len(res.RollbackSteps) > 0 {
			cli.PrintHeader(w, "Rollback Commands (verified)", color)
			for _, s := range res.RollbackSteps {
				fmt.Fprintf(w, "  %s\n", app.Redact(strings.Join(s.Command, " ")))
			}
		}
	})
}
