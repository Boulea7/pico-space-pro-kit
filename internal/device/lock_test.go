package device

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

func newLockTestRoot(hooks Hooks) (*cli.App, *cobra.Command, *bytes.Buffer, *bytes.Buffer) {
	var out, errOut bytes.Buffer
	app := &cli.App{
		Runner:      cli.NewFakeRunner(),
		In:          strings.NewReader(""),
		Out:         &out,
		ErrOut:      &errOut,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "test",
	}
	root := cli.NewRootCommand(app)
	devGroup := cli.NewGroupCommand("device", "device group", "")
	devGroup.AddCommand(newLockCmd(app, hooks))
	root.AddCommand(devGroup)
	return app, root, &out, &errOut
}

func TestDeviceLockLifecycleConflictExpiryAndPermissions(t *testing.T) {
	leaseFile := filepath.Join(t.TempDir(), "state", "device-lease.json")
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	hooks := Hooks{Now: func() time.Time { return now }}

	// 1. Initial status -> unlocked.
	app, root, out, _ := newLockTestRoot(hooks)
	root.SetArgs([]string{"device", "lock", "status", "--lease-file", leaseFile, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("status unlocked failed: code=%d out=%s", code, out.String())
	}
	var stEnv struct {
		OK   bool              `json:"ok"`
		Data LeaseStatusResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &stEnv); err != nil {
		t.Fatal(err)
	}
	if stEnv.Data.Locked || stEnv.Data.Stale {
		t.Fatalf("expected unlocked non-stale initial state, got %+v", stEnv.Data)
	}

	// 2. Acquire by codex-qa with 15m TTL -> creates 0600 file.
	app, root, out, _ = newLockTestRoot(hooks)
	root.SetArgs([]string{"device", "lock", "acquire", "--owner", "codex-qa", "--intent", "qa", "--ttl", "15m", "--lease-file", leaseFile, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("acquire failed: code=%d out=%s", code, out.String())
	}
	info, err := os.Stat(leaseFile)
	if err != nil {
		t.Fatalf("stat lease file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("expected lease file mode 0600, got %04o", perm)
	}

	// 3. Status shows locked by codex-qa.
	app, root, out, _ = newLockTestRoot(hooks)
	root.SetArgs([]string{"device", "lock", "status", "--lease-file", leaseFile, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("status locked failed: code=%d out=%s", code, out.String())
	}
	if err := json.Unmarshal(out.Bytes(), &stEnv); err != nil {
		t.Fatal(err)
	}
	if !stEnv.Data.Locked || stEnv.Data.Stale || stEnv.Data.Owner != "codex-qa" || stEnv.Data.Intent != "qa" || stEnv.Data.PID <= 0 {
		t.Fatalf("unexpected locked status: %+v", stEnv.Data)
	}

	// 4. Another owner (claude-root) tries to acquire -> DEVICE_LEASE_CONFLICT exit 5!
	app, root, out, _ = newLockTestRoot(hooks)
	root.SetArgs([]string{"device", "lock", "acquire", "--owner", "claude-root", "--intent", "reboot", "--lease-file", leaseFile, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitConflict {
		t.Fatalf("expected ExitConflict(5), got %d: %s", code, out.String())
	}
	var errEnv struct {
		OK    bool             `json:"ok"`
		Error *cli.ErrorDetail `json:"error"`
	}
	if err := json.Unmarshal(out.Bytes(), &errEnv); err != nil {
		t.Fatal(err)
	}
	if errEnv.OK || errEnv.Error == nil || errEnv.Error.Code != "DEVICE_LEASE_CONFLICT" {
		t.Fatalf("expected DEVICE_LEASE_CONFLICT error, got %+v", errEnv)
	}

	// 5. Same owner renews cleanly.
	app, root, out, _ = newLockTestRoot(hooks)
	root.SetArgs([]string{"device", "lock", "acquire", "--owner", "codex-qa", "--intent", "install", "--ttl", "10m", "--lease-file", leaseFile, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("same-owner renew failed: code=%d out=%s", code, out.String())
	}
	var mutEnv struct {
		OK   bool                `json:"ok"`
		Data LeaseMutationResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &mutEnv); err != nil {
		t.Fatal(err)
	}
	if !mutEnv.Data.Renewed || mutEnv.Data.Intent != "install" {
		t.Fatalf("expected renewed lease with intent=install, got %+v", mutEnv.Data)
	}

	// 6. Wrong owner tries to release without --force -> DEVICE_LEASE_CONFLICT exit 5!
	app, root, out, _ = newLockTestRoot(hooks)
	root.SetArgs([]string{"device", "lock", "release", "--owner", "other-agent", "--lease-file", leaseFile, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitConflict {
		t.Fatalf("expected ExitConflict(5) on wrong owner release, got %d: %s", code, out.String())
	}

	// 7. Advance clock past TTL -> status reports stale=true, locked=false; another owner can now acquire cleanly.
	now = now.Add(11 * time.Minute)
	app, root, out, _ = newLockTestRoot(hooks)
	root.SetArgs([]string{"device", "lock", "status", "--lease-file", leaseFile, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("status stale failed: code=%d out=%s", code, out.String())
	}
	if err := json.Unmarshal(out.Bytes(), &stEnv); err != nil {
		t.Fatal(err)
	}
	if stEnv.Data.Locked || !stEnv.Data.Stale {
		t.Fatalf("expected stale=true locked=false after TTL, got %+v", stEnv.Data)
	}

	app, root, out, _ = newLockTestRoot(hooks)
	root.SetArgs([]string{"device", "lock", "acquire", "--owner", "claude-build", "--intent", "flash", "--lease-file", leaseFile, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("acquire over stale lease failed: code=%d out=%s", code, out.String())
	}
	if err := json.Unmarshal(out.Bytes(), &mutEnv); err != nil {
		t.Fatal(err)
	}
	if !mutEnv.Data.ReplacedStale || mutEnv.Data.Owner != "claude-build" {
		t.Fatalf("expected replaced_stale=true owner=claude-build, got %+v", mutEnv.Data)
	}

	// 8. Matching owner releases cleanly.
	app, root, out, _ = newLockTestRoot(hooks)
	root.SetArgs([]string{"device", "lock", "release", "--owner", "claude-build", "--lease-file", leaseFile, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("release failed: code=%d out=%s", code, out.String())
	}
	if _, err := os.Stat(leaseFile); !os.IsNotExist(err) {
		t.Fatalf("expected lease file removed after release, stat err=%v", err)
	}
}

func TestDeviceLockForceOverrideValidationAndAnnotations(t *testing.T) {
	leaseFile := filepath.Join(t.TempDir(), "device-lease.json")
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	hooks := Hooks{Now: func() time.Time { return now }}

	// Verify annotations on status / acquire / release.
	app, root, _, _ := newLockTestRoot(hooks)
	statusCmd, _, _ := root.Find([]string{"device", "lock", "status"})
	acquireCmd, _, _ := root.Find([]string{"device", "lock", "acquire"})
	releaseCmd, _, _ := root.Find([]string{"device", "lock", "release"})
	if cli.IsMutating(statusCmd) {
		t.Fatalf("lock status must be read-only")
	}
	if !cli.IsMutating(acquireCmd) || cli.RequiresConfirm(acquireCmd) {
		t.Fatalf("lock acquire must be AnnotateMutating(cmd, false)")
	}
	if !cli.IsMutating(releaseCmd) || cli.RequiresConfirm(releaseCmd) {
		t.Fatalf("lock release must be AnnotateMutating(cmd, false)")
	}

	// Invalid intent -> ExitValidation (2).
	app, root, out, _ := newLockTestRoot(hooks)
	root.SetArgs([]string{"device", "lock", "acquire", "--owner", "a1", "--intent", "ship-mode", "--lease-file", leaseFile, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation(2), got %d: %s", code, out.String())
	}

	// Acquire, then force override by another owner, then force release.
	app, root, out, _ = newLockTestRoot(hooks)
	root.SetArgs([]string{"device", "lock", "acquire", "--owner", "a1", "--intent", "read-only", "--lease-file", leaseFile, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("acquire a1 failed: %d %s", code, out.String())
	}

	app, root, out, _ = newLockTestRoot(hooks)
	root.SetArgs([]string{"device", "lock", "acquire", "--owner", "a2", "--intent", "reboot", "--force", "--lease-file", leaseFile, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("force acquire a2 failed: %d %s", code, out.String())
	}

	app, root, out, _ = newLockTestRoot(hooks)
	root.SetArgs([]string{"device", "lock", "release", "--force", "--lease-file", leaseFile, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("force release failed: %d %s", code, out.String())
	}
}
