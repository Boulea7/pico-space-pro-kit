package system

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func rootPlanRunner(t *testing.T, imageBytes string) *cli.FakeRunner {
	t.Helper()
	serial := "PB" + "3110" + "ROOTPLAN01"
	r := cli.NewFakeRunner()
	r.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	r.StubContains("ro.boot.flash.locked", cli.CmdResult{Stdout: strings.Join([]string{
		"ro.product.model=B3110-FIXTURE",
		"ro.boot.flash.locked=1",
		"ro.boot.verifiedbootstate=green",
		"ro.boot.slot_suffix=_a",
	}, "\n")}, nil)
	if imageBytes != "" {
		r.StubContains("exec-out dd if=", cli.CmdResult{Stdout: imageBytes}, nil)
	}
	return r
}

func runRootPlan(t *testing.T, runner *cli.FakeRunner, argv ...string) (int, string) {
	t.Helper()
	app, stdout, _ := newSystemTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterSystemCommands(root, app)
	root.SetArgs(argv)
	code := cli.Execute(root, app)
	return code, stdout.String()
}

func TestBuildRootSafetyPlanGatesAndSteps(t *testing.T) {
	locked := BuildRootSafetyPlan("locked_retail", "/tmp/root-backup", "_a")
	if locked.Verdict != "locked_retail" || len(locked.DualGates) != 2 || len(locked.Warnings) < 3 {
		t.Fatalf("plan gates/warnings incomplete: %+v", locked)
	}
	ids := map[string]bool{}
	var hasUnlock, hasBackupBoot, hasRollback bool
	for _, s := range locked.Steps {
		ids[s.ID] = true
		switch s.ID {
		case "unlock-bootloader":
			hasUnlock = true
			if s.Risk != "high_risk" || len(s.Command) == 0 || s.Command[0] != "adb" {
				t.Fatalf("unlock step must be high-risk with adb command: %+v", s)
			}
		case "backup-boot_a":
			hasBackupBoot = true
			if len(s.Command) != 3 || !strings.Contains(s.Command[2], "dd if=/dev/block/by-name/boot_a") {
				t.Fatalf("boot backup command wrong: %+v", s.Command)
			}
		case "rollback":
			hasRollback = true
		}
	}
	if !hasUnlock || !hasBackupBoot || !hasRollback {
		t.Fatalf("locked plan missing key steps: ids=%v", ids)
	}
	if !ids["backup-init_boot_a"] || !ids["backup-vbmeta_a"] {
		t.Fatalf("expected all three partition backup steps: %v", ids)
	}

	unlocked := BuildRootSafetyPlan("unlocked", "backup", "_b")
	for _, s := range unlocked.Steps {
		if s.ID == "unlock-bootloader" {
			t.Fatal("unlocked verdict should not include the unlock step")
		}
	}
	if got := rootVerdictFromProps(map[string]string{"ro.boot.flash.locked": "0", "ro.boot.verifiedbootstate": "orange"}); got != "unlocked" {
		t.Fatalf("verdict mapping wrong: %s", got)
	}
	if got := rootVerdictFromProps(map[string]string{}); got != "unknown" {
		t.Fatalf("empty props should map unknown, got %s", got)
	}
}

func TestRootBackupManifestRoundTripAndTamper(t *testing.T) {
	dir := t.TempDir()
	img := []byte("partition-image-fixture-bytes")
	imgPath := filepath.Join(dir, "boot_a.img")
	if err := os.WriteFile(imgPath, img, 0o600); err != nil {
		t.Fatal(err)
	}
	sum, n, err := hashFile(imgPath)
	if err != nil {
		t.Fatal(err)
	}
	m := &RootBackupManifest{
		DeviceModel: "B3110-FIXTURE", Verdict: "locked_retail", BackupDir: dir,
		Records: []RootBackupRecord{{
			Partition: "boot", Slot: "_a", Remote: "/dev/block/by-name/boot_a",
			File: "boot_a.img", SHA256: sum, Bytes: n,
		}},
	}
	if err := WriteRootBackupManifest(dir, m); err != nil {
		t.Fatal(err)
	}
	verified, err := VerifyRootBackup(dir)
	if err != nil {
		t.Fatalf("verify fresh manifest: %v", err)
	}
	if verified.SchemaVersion != RootBackupSchemaVersion || len(verified.Records) != 1 {
		t.Fatalf("unexpected manifest: %+v", verified)
	}
	info, _ := os.Stat(filepath.Join(dir, "root-backup-manifest.json"))
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("manifest should be 0600, got %o", info.Mode().Perm())
	}

	// Tamper the artifact -> verification fails.
	if err := os.WriteFile(imgPath, append(append([]byte{}, img...), []byte("tampered")...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyRootBackup(dir); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("expected checksum mismatch error, got %v", err)
	}

	// Missing manifest -> error.
	emptyDir := t.TempDir()
	if _, err := VerifyRootBackup(emptyDir); err == nil {
		t.Fatal("expected error for missing manifest")
	}

	steps := BuildRollbackSteps(verified)
	if len(steps) != 2 {
		t.Fatalf("expected verify + 1 restore step, got %d", len(steps))
	}
	restore := steps[1]
	if restore.Risk != "high_risk" || strings.Join(restore.Command, " ") !=
		"fastboot flash boot_a "+filepath.Join(dir, "boot_a.img") {
		t.Fatalf("rollback step wrong: %+v", restore)
	}
}

func TestRootPlanCommandDryRunAndInvalidStage(t *testing.T) {
	runner := rootPlanRunner(t, "")
	code, out := runRootPlan(t, runner, "system", "root-plan", "--dry-run", "--json")
	if code != cli.ExitOK {
		t.Fatalf("dry-run exit=%d out=%s", code, out)
	}
	var env struct {
		OK   bool           `json:"ok"`
		Data RootPlanResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || !env.Data.DryRun || env.Data.Verdict != "locked_retail" || len(env.Data.Plan.Steps) < 8 {
		t.Fatalf("unexpected dry-run result: %+v", env.Data)
	}

	codeBad, outBad := runRootPlan(t, rootPlanRunner(t, ""), "system", "root-plan", "--stage", "bogus", "--json")
	if codeBad != cli.ExitValidation || !strings.Contains(outBad, "INVALID_ROOT_STAGE") {
		t.Fatalf("expected ExitValidation INVALID_ROOT_STAGE, code=%d out=%s", codeBad, outBad)
	}
}

func TestRootPlanBackupRequiresBothGates(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "backup")

	// Gate 1: non-TTY without --confirm -> exit 4, no writes, no exec-out.
	runner := rootPlanRunner(t, "IMAGE")
	code, out := runRootPlan(t, runner, "system", "root-plan",
		"--stage", "backup", "--backup-dir", dir, "--json")
	if code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected ExitAuthOrConfirm (4), got %d: %s", code, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "root-backup-manifest.json")); !os.IsNotExist(err) {
		t.Fatalf("gate failure must not write manifest: %v", err)
	}
	for _, call := range runner.Calls() {
		if strings.Contains(call.CommandLine(), "exec-out") {
			t.Fatalf("backup must not run before approval: %+v", runner.Calls())
		}
	}

	// Gate 2: --confirm present but --ack-root-risk missing -> exit 2.
	runner2 := rootPlanRunner(t, "IMAGE")
	code2, out2 := runRootPlan(t, runner2, "system", "root-plan",
		"--stage", "backup", "--backup-dir", dir, "--confirm", "--json")
	if code2 != cli.ExitValidation || !strings.Contains(out2, "ROOT_RISK_ACK_REQUIRED") {
		t.Fatalf("expected ExitValidation ROOT_RISK_ACK_REQUIRED, code=%d out=%s", code2, out2)
	}
	if _, err := os.Stat(filepath.Join(dir, "root-backup-manifest.json")); !os.IsNotExist(err) {
		t.Fatal("ack gate failure must not write manifest")
	}
}

func TestRootPlanBackupAndRollbackFixture(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "root-backup")
	image := "ROOT-PARTITION-IMAGE-FIXTURE"
	runner := rootPlanRunner(t, image)

	code, out := runRootPlan(t, runner, "system", "root-plan",
		"--stage", "backup", "--backup-dir", dir,
		"--confirm", "--ack-root-risk", "--json")
	if code != cli.ExitOK {
		t.Fatalf("backup exit=%d out=%s", code, out)
	}
	var env struct {
		OK   bool           `json:"ok"`
		Data RootPlanResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.Manifest == nil || len(env.Data.Manifest.Records) != 3 {
		t.Fatalf("expected 3 backup records: %+v", env.Data.Manifest)
	}
	for _, r := range env.Data.Manifest.Records {
		p := filepath.Join(dir, r.File)
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("artifact %s missing: %v", r.File, err)
		}
		if string(b) != image || r.Bytes != int64(len(image)) {
			t.Fatalf("artifact content/size wrong for %s", r.File)
		}
	}
	if _, err := VerifyRootBackup(dir); err != nil {
		t.Fatalf("written manifest should verify: %v", err)
	}
	execCalls := 0
	for _, call := range runner.Calls() {
		if strings.Contains(call.CommandLine(), "exec-out dd if=") {
			execCalls++
			if !strings.Contains(call.CommandLine(), "/dev/block/by-name/") {
				t.Fatalf("dd target missing by-name path: %s", call.CommandLine())
			}
		}
	}
	if execCalls != 3 {
		t.Fatalf("expected 3 partition read calls, got %d", execCalls)
	}

	// Rollback stage verifies and emits restore steps.
	codeRB, outRB := runRootPlan(t, runner, "system", "root-plan",
		"--stage", "rollback", "--backup-dir", dir,
		"--confirm", "--ack-root-risk", "--json")
	if codeRB != cli.ExitOK {
		t.Fatalf("rollback exit=%d out=%s", codeRB, outRB)
	}
	var rbEnv struct {
		Data RootPlanResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(outRB), &rbEnv); err != nil {
		t.Fatal(err)
	}
	if len(rbEnv.Data.RollbackSteps) != 4 {
		t.Fatalf("expected verify + 3 restore steps, got %d: %+v", len(rbEnv.Data.RollbackSteps), rbEnv.Data.RollbackSteps)
	}

	// Corrupt an artifact -> rollback stage refuses with ExitValidation.
	if err := os.WriteFile(filepath.Join(dir, "boot_a.img"), []byte("corrupted"), 0o600); err != nil {
		t.Fatal(err)
	}
	codeBad, outBad := runRootPlan(t, runner, "system", "root-plan",
		"--stage", "rollback", "--backup-dir", dir,
		"--confirm", "--ack-root-risk", "--json")
	if codeBad != cli.ExitValidation || !strings.Contains(outBad, "ROOT_BACKUP_INVALID") {
		t.Fatalf("corrupt backup should yield ROOT_BACKUP_INVALID exit 2, code=%d out=%s", codeBad, outBad)
	}
}
