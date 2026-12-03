package mcp

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/schema"
)

// installTestHooks builds hooks rooted at two temp directories: home for
// client configs and cwd for the project (.mcp.json) target.
func installTestHooks(t *testing.T) (InstallHooks, string, string) {
	t.Helper()
	home := t.TempDir()
	cwd := t.TempDir()
	h := InstallHooks{
		GOOS:       "darwin",
		HomeDir:    func() string { return home },
		WorkingDir: func() string { return cwd },
		Executable: func() (string, error) { return "/opt/spacepro/bin/spacepro", nil },
		Now:        func() time.Time { return time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC) },
	}
	return h, home, cwd
}

func executeMCPInstall(t *testing.T, hooks InstallHooks, args ...string) (int, bytes.Buffer, bytes.Buffer) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      cli.NewFakeRunner(),
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "test",
	}
	root := cli.NewRootCommand(app)
	builder := func(a *cli.App) *cobra.Command { return cli.NewRootCommand(a) }
	RegisterMCPCommandsWithHooks(root, app, builder, hooks)
	root.SetArgs(append([]string{"mcp", "install"}, args...))
	code := cli.Execute(root, app)
	return code, stdout, stderr
}

type installEnvelope struct {
	OK      bool             `json:"ok"`
	Command string           `json:"command"`
	Data    MCPInstallResult `json:"data"`
	Error   *cli.ErrorDetail `json:"error"`
}

func decodeInstallEnvelope(t *testing.T, stdout bytes.Buffer) installEnvelope {
	t.Helper()
	var env installEnvelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("decode install envelope: %v\nstdout=%s", err, stdout.String())
	}
	return env
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func TestMCPInstallDryRunPlansWithoutWrites(t *testing.T) {
	h, home, _ := installTestHooks(t)
	code, stdout, stderr := executeMCPInstall(t, h,
		"--target", "claude-code", "--binary", "/opt/spacepro/spacepro",
		"--mode", "readonly", "--dry-run", "--json")
	if code != cli.ExitOK {
		t.Fatalf("dry-run exit=%d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	env := decodeInstallEnvelope(t, stdout)
	if !env.OK || !env.Data.DryRun {
		t.Fatalf("expected OK dry-run envelope: %+v", env)
	}
	if len(env.Data.Targets) != 1 {
		t.Fatalf("expected 1 target, got %d: %+v", len(env.Data.Targets), env.Data.Targets)
	}
	tr := env.Data.Targets[0]
	if tr.Status != "planned" || tr.Action != "add" || !tr.Changed {
		t.Fatalf("expected planned/add/changed, got %+v", tr)
	}
	if want := filepath.Join(home, ".claude.json"); tr.ConfigPath != want {
		t.Fatalf("config path=%q want %q", tr.ConfigPath, want)
	}
	if tr.Command != "/opt/spacepro/spacepro" {
		t.Fatalf("command=%q", tr.Command)
	}
	if want := []string{"mcp", "serve", "--readonly"}; !reflect.DeepEqual(tr.Args, want) {
		t.Fatalf("args=%v want %v", tr.Args, want)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude.json")); !os.IsNotExist(err) {
		t.Fatalf("dry-run must not create config, stat err=%v", err)
	}
	if len(env.Data.BackupPaths) != 0 {
		t.Fatalf("dry-run must not create backups: %v", env.Data.BackupPaths)
	}

	// allow-write mode renders the write flag.
	code, stdout, _ = executeMCPInstall(t, h,
		"--target", "project", "--binary", "/opt/spacepro/spacepro",
		"--mode", "allow-write", "--dry-run", "--json")
	if code != cli.ExitOK {
		t.Fatalf("allow-write dry-run exit=%d: %s", code, stdout.String())
	}
	env = decodeInstallEnvelope(t, stdout)
	if got := env.Data.Targets[0].Args; !reflect.DeepEqual(got, []string{"mcp", "serve", "--allow-write"}) {
		t.Fatalf("allow-write args=%v", got)
	}
}

func TestMCPInstallConfirmGateNonTTY(t *testing.T) {
	h, home, _ := installTestHooks(t)
	code, stdout, _ := executeMCPInstall(t, h,
		"--target", "claude-code", "--binary", "/opt/spacepro/spacepro", "--json")
	if code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected exit 4 without confirm, got %d stdout=%s", code, stdout.String())
	}
	env := decodeInstallEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "CONFIRMATION_REQUIRED" {
		t.Fatalf("expected CONFIRMATION_REQUIRED error, got %+v", env.Error)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude.json")); !os.IsNotExist(err) {
		t.Fatalf("config must not be written before confirmation, stat err=%v", err)
	}
}

func TestMCPInstallApplyJSONMergeBackupAndIdempotency(t *testing.T) {
	h, home, _ := installTestHooks(t)
	cfg := filepath.Join(home, ".claude.json")
	original := `{
  "mcpServers": {
    "open-lark": {"command": "olk", "args": ["serve"]}
  },
  "projects": {"/tmp/proj": {"mcpServers": {}}}
}`
	if err := os.WriteFile(cfg, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := executeMCPInstall(t, h,
		"--target", "claude-code", "--binary", "/opt/spacepro/spacepro", "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("apply exit=%d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	env := decodeInstallEnvelope(t, stdout)
	if env.Data.ChangedCount != 1 || len(env.Data.Targets) != 1 {
		t.Fatalf("expected 1 changed target: %+v", env.Data)
	}
	tr := env.Data.Targets[0]
	if tr.Status != "added" || tr.Action != "add" || tr.BackupPath == "" {
		t.Fatalf("expected added with backup, got %+v", tr)
	}
	wantBackup := cfg + ".bak-20261204T000000Z"
	if tr.BackupPath != wantBackup {
		t.Fatalf("backup=%q want %q", tr.BackupPath, wantBackup)
	}
	if got := readFileString(t, wantBackup); got != original {
		t.Fatalf("backup content mismatch:\n%s", got)
	}

	var doc map[string]any
	if err := json.Unmarshal([]byte(readFileString(t, cfg)), &doc); err != nil {
		t.Fatalf("written config invalid JSON: %v", err)
	}
	servers := doc["mcpServers"].(map[string]any)
	sp := servers["spacepro"].(map[string]any)
	if sp["command"] != "/opt/spacepro/spacepro" {
		t.Fatalf("spacepro command=%v", sp["command"])
	}
	args := sp["args"].([]any)
	if len(args) != 3 || args[2] != "--readonly" {
		t.Fatalf("spacepro args=%v", args)
	}
	if _, ok := servers["open-lark"]; !ok {
		t.Fatal("existing open-lark server was dropped")
	}
	if _, ok := doc["projects"]; !ok {
		t.Fatal("unrelated top-level projects key was dropped")
	}

	// Second run without --confirm converges to unchanged and exits 0.
	code, stdout, _ = executeMCPInstall(t, h,
		"--target", "claude-code", "--binary", "/opt/spacepro/spacepro", "--json")
	if code != cli.ExitOK {
		t.Fatalf("idempotent run exit=%d stdout=%s", code, stdout.String())
	}
	env = decodeInstallEnvelope(t, stdout)
	if env.Data.ChangedCount != 0 || env.Data.Targets[0].Status != "unchanged" {
		t.Fatalf("expected unchanged convergence: %+v", env.Data.Targets)
	}
}

func TestMCPInstallUpdatePreservesExtraEntryKeys(t *testing.T) {
	h, home, _ := installTestHooks(t)
	cfg := filepath.Join(home, ".claude.json")
	original := `{"mcpServers":{"spacepro":{"command":"/old/spacepro","args":["mcp","serve"],"env":{"SPACEPRO_LOG":"1"}}}}`
	if err := os.WriteFile(cfg, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ := executeMCPInstall(t, h,
		"--target", "claude-code", "--binary", "/opt/spacepro/spacepro",
		"--mode", "allow-write", "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("update exit=%d stdout=%s", code, stdout.String())
	}
	env := decodeInstallEnvelope(t, stdout)
	tr := env.Data.Targets[0]
	if tr.Action != "update" || tr.Status != "updated" {
		t.Fatalf("expected update/updated, got %+v", tr)
	}
	var doc map[string]any
	_ = json.Unmarshal([]byte(readFileString(t, cfg)), &doc)
	sp := doc["mcpServers"].(map[string]any)["spacepro"].(map[string]any)
	if sp["command"] != "/opt/spacepro/spacepro" {
		t.Fatalf("command not updated: %v", sp["command"])
	}
	args := sp["args"].([]any)
	if args[2] != "--allow-write" {
		t.Fatalf("mode not updated: %v", args)
	}
	envMap, ok := sp["env"].(map[string]any)
	if !ok || envMap["SPACEPRO_LOG"] != "1" {
		t.Fatalf("client-specific env key was not preserved: %+v", sp)
	}
	if _, err := os.Stat(cfg + ".bak-20261204T000000Z"); err != nil {
		t.Fatalf("expected timestamped backup: %v", err)
	}
}

func TestMCPInstallCodexTOMLMergeAndIdempotency(t *testing.T) {
	h, home, _ := installTestHooks(t)
	cfg := filepath.Join(home, ".codex", "config.toml")
	original := "[mcp_servers.open-lark]\ncommand = \"olk\"\n\n" +
		"[mcp_servers.node_repl]\ncommand = \"node-repl\"\n\n" +
		"[mcp_servers.node_repl.env]\nFOO = \"bar\"\n"
	if err := os.MkdirAll(filepath.Dir(cfg), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := executeMCPInstall(t, h,
		"--target", "codex", "--binary", "/opt/spacepro/spacepro", "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("codex install exit=%d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	env := decodeInstallEnvelope(t, stdout)
	if env.Data.Targets[0].Format != "toml" || env.Data.Targets[0].Action != "add" {
		t.Fatalf("unexpected codex target result: %+v", env.Data.Targets[0])
	}
	content := readFileString(t, cfg)
	if !strings.Contains(content, "[mcp_servers.spacepro]\ncommand = \"/opt/spacepro/spacepro\"\nargs = [\"mcp\", \"serve\", \"--readonly\"]") {
		t.Fatalf("codex block missing or malformed:\n%s", content)
	}
	for _, want := range []string{
		"[mcp_servers.open-lark]",
		"[mcp_servers.node_repl]",
		"[mcp_servers.node_repl.env]",
		`FOO = "bar"`,
	} {
		if !strings.Contains(content, want) {
			t.Fatalf("existing TOML content %q was lost:\n%s", want, content)
		}
	}

	// Idempotent re-run without confirm.
	code, stdout, _ = executeMCPInstall(t, h,
		"--target", "codex", "--binary", "/opt/spacepro/spacepro", "--json")
	if code != cli.ExitOK {
		t.Fatalf("codex idempotent exit=%d stdout=%s", code, stdout.String())
	}
	env = decodeInstallEnvelope(t, stdout)
	if env.Data.ChangedCount != 0 {
		t.Fatalf("codex re-run should be unchanged: %+v", env.Data.Targets)
	}

	// Updating the parent table must preserve a pre-existing [mcp_servers.spacepro.env].
	withEnv := content + "[mcp_servers.spacepro.env]\nKEEP = \"1\"\n"
	if err := os.WriteFile(cfg, []byte(withEnv), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ = executeMCPInstall(t, h,
		"--target", "codex", "--binary", "/opt/spacepro/spacepro",
		"--mode", "allow-write", "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("codex update exit=%d stdout=%s", code, stdout.String())
	}
	updated := readFileString(t, cfg)
	if !strings.Contains(updated, `args = ["mcp", "serve", "--allow-write"]`) {
		t.Fatalf("codex mode update missing:\n%s", updated)
	}
	if !strings.Contains(updated, "[mcp_servers.spacepro.env]\nKEEP = \"1\"") {
		t.Fatalf("spacepro.env sub-table was destroyed:\n%s", updated)
	}
}

func TestMCPInstallAllTargets(t *testing.T) {
	h, home, _ := installTestHooks(t)
	code, stdout, stderr := executeMCPInstall(t, h,
		"--target", "all", "--binary", "/opt/spacepro/spacepro", "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("all targets exit=%d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	env := decodeInstallEnvelope(t, stdout)
	gotIDs := map[string]bool{}
	for _, tr := range env.Data.Targets {
		gotIDs[tr.Target] = true
		if tr.Status != "added" {
			t.Fatalf("target %s status=%s", tr.Target, tr.Status)
		}
	}
	for _, id := range []string{"claude-code", "cursor", "claude-desktop", "codex"} {
		if !gotIDs[id] {
			t.Fatalf("all should include %s, got %v", id, gotIDs)
		}
	}

	jsonFiles := map[string]string{
		"claude-code":    filepath.Join(home, ".claude.json"),
		"cursor":         filepath.Join(home, ".cursor", "mcp.json"),
		"claude-desktop": filepath.Join(home, "Library", "Application Support", "Claude", "claude_desktop_config.json"),
	}
	for id, path := range jsonFiles {
		var doc map[string]any
		if err := json.Unmarshal([]byte(readFileString(t, path)), &doc); err != nil {
			t.Fatalf("%s config invalid: %v", id, err)
		}
		sp := doc["mcpServers"].(map[string]any)["spacepro"].(map[string]any)
		if sp["command"] != "/opt/spacepro/spacepro" {
			t.Fatalf("%s spacepro entry wrong: %+v", id, sp)
		}
	}
	codex := readFileString(t, filepath.Join(home, ".codex", "config.toml"))
	if !strings.Contains(codex, "[mcp_servers.spacepro]") {
		t.Fatalf("codex config missing spacepro table:\n%s", codex)
	}
}

func TestMCPInstallConfigFlagCustomFormats(t *testing.T) {
	dir := t.TempDir()
	h, _, _ := installTestHooks(t)

	jsonCfg := filepath.Join(dir, "agent.json")
	code, stdout, _ := executeMCPInstall(t, h,
		"--config", jsonCfg, "--binary", "/opt/spacepro/spacepro", "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("custom json exit=%d stdout=%s", code, stdout.String())
	}
	env := decodeInstallEnvelope(t, stdout)
	if env.Data.Targets[0].Target != "custom" || env.Data.Targets[0].Format != "json" {
		t.Fatalf("custom json target result: %+v", env.Data.Targets[0])
	}
	var doc map[string]any
	_ = json.Unmarshal([]byte(readFileString(t, jsonCfg)), &doc)
	if doc["mcpServers"] == nil {
		t.Fatal("custom JSON config missing mcpServers")
	}

	tomlCfg := filepath.Join(dir, "agent.toml")
	code, stdout, _ = executeMCPInstall(t, h,
		"--config", tomlCfg, "--binary", "/opt/spacepro/spacepro", "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("custom toml exit=%d stdout=%s", code, stdout.String())
	}
	if content := readFileString(t, tomlCfg); !strings.Contains(content, "[mcp_servers.spacepro]") {
		t.Fatalf("custom TOML config wrong:\n%s", content)
	}
}

func TestMCPInstallInvalidArguments(t *testing.T) {
	h, _, _ := installTestHooks(t)
	cases := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"bad target", []string{"--target", "nope", "--json"}, cli.ExitValidation, "INVALID_INSTALL_TARGET"},
		{"bad mode", []string{"--mode", "turbo", "--json"}, cli.ExitValidation, "INVALID_MCP_MODE"},
		{"bad name", []string{"--name", "bad name!", "--json"}, cli.ExitValidation, "INVALID_MCP_SERVER_NAME"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, _ := executeMCPInstall(t, h, tc.args...)
			if code != tc.code {
				t.Fatalf("exit=%d want %d stdout=%s", code, tc.code, stdout.String())
			}
			env := decodeInstallEnvelope(t, stdout)
			if env.Error == nil || env.Error.Code != tc.want {
				t.Fatalf("error code=%v want %s", env.Error, tc.want)
			}
		})
	}
}

func TestMCPInstallCorruptJSONRefused(t *testing.T) {
	h, home, _ := installTestHooks(t)
	cfg := filepath.Join(home, ".claude.json")
	corrupt := "{not valid json"
	if err := os.WriteFile(cfg, []byte(corrupt), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ := executeMCPInstall(t, h,
		"--target", "claude-code", "--binary", "/opt/spacepro/spacepro", "--confirm", "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("corrupt config should exit 1, got %d stdout=%s", code, stdout.String())
	}
	env := decodeInstallEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "MCP_CONFIG_PARSE_FAILED" {
		t.Fatalf("expected MCP_CONFIG_PARSE_FAILED, got %+v", env.Error)
	}
	if got := readFileString(t, cfg); got != corrupt {
		t.Fatalf("corrupt file must not be overwritten:\n%s", got)
	}
	matches, _ := filepath.Glob(cfg + ".bak-*")
	if len(matches) != 0 {
		t.Fatalf("no backup should be made before parse refusal: %v", matches)
	}
}

func TestMCPInstallHumanOutput(t *testing.T) {
	h, _, _ := installTestHooks(t)
	code, stdout, stderr := executeMCPInstall(t, h,
		"--target", "claude-code", "--binary", "/opt/spacepro/spacepro", "--dry-run")
	if code != cli.ExitOK {
		t.Fatalf("human dry-run exit=%d stderr=%s", code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "MCP Install Plan") || !strings.Contains(out, "claude-code") {
		t.Fatalf("human renderer missing plan content:\n%s", out)
	}
}

func TestMCPInstallAnnotationAndSchemaBoundary(t *testing.T) {
	h, _, _ := installTestHooks(t)
	var stdout bytes.Buffer
	app := &cli.App{
		Runner:      cli.NewFakeRunner(),
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &bytes.Buffer{},
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "test",
	}
	root := cli.NewRootCommand(app)
	RegisterMCPCommandsWithHooks(root, app, func(a *cli.App) *cobra.Command { return cli.NewRootCommand(a) }, h)

	doc, err := schema.BuildDocument(root, "mcp install")
	if err != nil {
		t.Fatalf("BuildDocument: %v", err)
	}
	if len(doc.Commands) != 1 {
		t.Fatalf("expected exactly mcp install spec, got %d", len(doc.Commands))
	}
	spec := doc.Commands[0]
	if spec.Path != "mcp install" || spec.MCPToolName != "spacepro_mcp_install" {
		t.Fatalf("unexpected spec path/tool: %s / %s", spec.Path, spec.MCPToolName)
	}
	if spec.MCPExposed {
		t.Fatal("mcp install must be annotated mcp_exposed=false (host config writer)")
	}
	if !spec.Mutating || !spec.RequiresConfirm || spec.SafetyTier != "high_risk" {
		t.Fatalf("install should be mutating/high_risk/requires_confirm: %+v", spec)
	}

	// The mcp group still exposes serve/tools as before; install is excluded.
	full, err := schema.BuildDocument(root, "")
	if err != nil {
		t.Fatalf("full BuildDocument: %v", err)
	}
	for _, c := range full.Commands {
		if c.Path == "mcp install" && c.MCPExposed {
			t.Fatal("mcp install leaked into MCP-exposed commands")
		}
	}
}

func TestMergeCodexServerBlock(t *testing.T) {
	block := renderCodexServerBlock("spacepro", "/bin/spacepro", []string{"mcp", "serve", "--readonly"})

	// Append to empty file.
	merged, changed, found := mergeCodexServerBlock("", "spacepro", block)
	if found || !changed || !strings.Contains(merged, "[mcp_servers.spacepro]") {
		t.Fatalf("append empty failed: found=%v changed=%v merged=%q", found, changed, merged)
	}

	// Idempotent re-merge of the produced content.
	merged2, changed2, found2 := mergeCodexServerBlock(merged, "spacepro", block)
	if !found2 || changed2 {
		t.Fatalf("re-merge should be found and unchanged: found=%v changed=%v", found2, changed2)
	}
	if merged2 != merged {
		t.Fatalf("re-merge not byte-stable:\nfirst:\n%s\nsecond:\n%s", merged, merged2)
	}

	// Replace body while preserving a sibling env sub-table.
	existing := "[mcp_servers.spacepro]\ncommand = \"old\"\nargs = [\"mcp\", \"serve\"]\n\n[mcp_servers.spacepro.env]\nKEEP = \"1\"\n"
	newBlock := renderCodexServerBlock("spacepro", "/new/spacepro", []string{"mcp", "serve", "--allow-write"})
	merged3, changed3, found3 := mergeCodexServerBlock(existing, "spacepro", newBlock)
	if !found3 || !changed3 {
		t.Fatalf("replace should find and change: found=%v changed=%v", found3, changed3)
	}
	if !strings.Contains(merged3, `/new/spacepro`) || !strings.Contains(merged3, "--allow-write") {
		t.Fatalf("replaced block missing new values:\n%s", merged3)
	}
	if !strings.Contains(merged3, "[mcp_servers.spacepro.env]\nKEEP = \"1\"") {
		t.Fatalf("sibling env table lost:\n%s", merged3)
	}
}
