package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/schema"
)

// fakeStatusProber is the offline HandshakeProber double for status tests.
type fakeStatusProber struct {
	mu      sync.Mutex
	reports map[string]*HandshakeReport
	errs    map[string]error
	calls   []fakeProbeCall
}

type fakeProbeCall struct {
	Command string
	Args    []string
	Timeout time.Duration
}

func newFakeStatusProber() *fakeStatusProber {
	return &fakeStatusProber{
		reports: map[string]*HandshakeReport{},
		errs:    map[string]error{},
	}
}

func (f *fakeStatusProber) Probe(_ context.Context, command string, args []string, timeout time.Duration) (*HandshakeReport, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, fakeProbeCall{Command: command, Args: append([]string(nil), args...), Timeout: timeout})
	if err := f.errs[command]; err != nil {
		return nil, err
	}
	if r, ok := f.reports[command]; ok {
		return r, nil
	}
	return &HandshakeReport{ProtocolVersion: "2024-11-05", ServerName: "spacepro", ServerVersion: "test-1.2.3", ToolCount: 91}, nil
}

func (f *fakeStatusProber) snapshotCalls() []fakeProbeCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]fakeProbeCall, len(f.calls))
	copy(out, f.calls)
	return out
}

type statusEnvelope struct {
	OK      bool             `json:"ok"`
	Command string           `json:"command"`
	Data    MCPStatusResult  `json:"data"`
	Error   *cli.ErrorDetail `json:"error"`
}

func executeMCPStatus(t *testing.T, hooks InstallHooks, args ...string) (int, bytes.Buffer, bytes.Buffer) {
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
	root.SetArgs(append([]string{"mcp", "status"}, args...))
	code := cli.Execute(root, app)
	return code, stdout, stderr
}

func decodeStatusEnvelope(t *testing.T, stdout bytes.Buffer) statusEnvelope {
	t.Helper()
	var env statusEnvelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("decode status envelope: %v\nstdout=%s", err, stdout.String())
	}
	return env
}

func statusTargetByID(env MCPStatusResult, id string) MCPStatusTarget {
	for _, t := range env.Targets {
		if t.Target == id {
			return t
		}
	}
	return MCPStatusTarget{}
}

func writeStatusConfig(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestMCPStatusAllSurfacesMissing(t *testing.T) {
	h, home, cwd := installTestHooks(t)
	prober := newFakeStatusProber()
	h.Probe = prober

	code, stdout, stderr := executeMCPStatus(t, h, "--json")
	if code != cli.ExitOK {
		t.Fatalf("status exit=%d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	env := decodeStatusEnvelope(t, stdout)
	if !env.OK {
		t.Fatalf("expected ok envelope: %+v", env.Error)
	}
	if len(env.Data.Targets) != len(statusTargetIDs) {
		t.Fatalf("expected %d surfaces, got %d", len(statusTargetIDs), len(env.Data.Targets))
	}
	for _, st := range env.Data.Targets {
		if st.ConfigExists || st.Registered {
			t.Fatalf("fresh temp HOME must show %s unconfigured: %+v", st.Target, st)
		}
		if !strings.HasPrefix(st.ConfigPath, home) && st.Target != installTargetProject {
			t.Fatalf("target %s path %q outside temp home %q", st.Target, st.ConfigPath, home)
		}
	}
	project := statusTargetByID(env.Data, installTargetProject)
	if !strings.HasPrefix(project.ConfigPath, cwd) {
		t.Fatalf("project target path %q outside temp cwd %q", project.ConfigPath, cwd)
	}
	if env.Data.RegisteredCount != 0 || env.Data.ConfiguredCount != 0 || env.Data.DriftCount != 0 {
		t.Fatalf("expected zero counts, got %+v", env.Data)
	}
	if len(prober.snapshotCalls()) != 0 {
		t.Fatal("probe must not run without --probe")
	}
	if len(env.Data.NextCommands) == 0 || !strings.Contains(strings.Join(env.Data.NextCommands, " "), "mcp install") {
		t.Fatalf("missing install guidance: %v", env.Data.NextCommands)
	}

	// Human output lists the audit title and every agent surface.
	code, stdout, _ = executeMCPStatus(t, h)
	if code != cli.ExitOK {
		t.Fatalf("human status exit=%d: %s", code, stdout.String())
	}
	out := stdout.String()
	for _, want := range []string{"spacepro MCP Agent Mount Status", "claude-code", "codex", "gemini", "antigravity", "cursor", "claude-desktop", "project"} {
		if !strings.Contains(out, want) {
			t.Fatalf("human output missing %q:\n%s", want, out)
		}
	}
}

func TestMCPStatusDetectsJSONTOMLModesAndDrift(t *testing.T) {
	h, home, cwd := installTestHooks(t)
	h.Probe = newFakeStatusProber()
	binary := "/opt/spacepro/bin/spacepro"

	writeStatusConfig(t, filepath.Join(home, ".claude.json"), `{
  "mcpServers": {
    "spacepro": {
      "command": "`+binary+`",
      "args": ["mcp", "serve", "--readonly"],
      "env": {"SPACEPRO_MCP_TIMEOUT": "30s"}
    },
    "other-agent": {"command": "other", "args": []}
  }
}`)
	writeStatusConfig(t, filepath.Join(home, ".cursor", "mcp.json"), `{
  "mcpServers": {
    "spacepro": {"command": "`+binary+`", "args": ["mcp", "serve", "--allow-write"]}
  }
}`)
	writeStatusConfig(t, filepath.Join(home, ".codex", "config.toml"),
		"[mcp_servers.spacepro]\n"+
			"command = \""+binary+"\"\n"+
			"args = [\"mcp\", \"serve\", \"--readonly\"]\n\n"+
			"[mcp_servers.spacepro.env]\n"+
			"KEEP = \"1\"\n")
	writeStatusConfig(t, filepath.Join(home, ".gemini", "antigravity", "mcp_config.json"), `{
  "mcpServers": {
    "spacepro": {"command": "/old/checkout/bin/spacepro", "args": ["mcp", "serve"]}
  }
}`)
	writeStatusConfig(t, filepath.Join(cwd, ".mcp.json"), `{
  "mcpServers": {
    "spacepro": {"command": "`+binary+`", "args": ["mcp", "serve", "--readonly"]}
  }
}`)

	code, stdout, stderr := executeMCPStatus(t, h, "--json", "--binary", binary)
	if code != cli.ExitOK {
		t.Fatalf("status exit=%d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	env := decodeStatusEnvelope(t, stdout)
	if !env.OK {
		t.Fatalf("status envelope error: %+v", env.Error)
	}
	if env.Data.RegisteredCount != 5 {
		t.Fatalf("expected 5 registered surfaces, got %d: %+v", env.Data.RegisteredCount, env.Data.Targets)
	}
	if env.Data.ConfiguredCount != 5 {
		t.Fatalf("expected 5 existing configs, got %d", env.Data.ConfiguredCount)
	}
	if env.Data.DriftCount != 1 {
		t.Fatalf("expected exactly 1 drift (antigravity old path), got %d", env.Data.DriftCount)
	}

	cc := statusTargetByID(env.Data, installTargetClaudeCode)
	if !cc.Registered || cc.Mode != "readonly" || !cc.MatchesCurrentBinary {
		t.Fatalf("claude-code target wrong: %+v", cc)
	}
	if want := []string{"mcp", "serve", "--readonly"}; !reflect.DeepEqual(cc.Args, want) {
		t.Fatalf("claude-code args=%v want %v", cc.Args, want)
	}
	cursor := statusTargetByID(env.Data, installTargetCursor)
	if cursor.Mode != "allow-write" || !cursor.MatchesCurrentBinary {
		t.Fatalf("cursor target wrong: %+v", cursor)
	}
	codex := statusTargetByID(env.Data, installTargetCodex)
	if !codex.Registered || codex.Command != binary || codex.Mode != "readonly" || !codex.MatchesCurrentBinary {
		t.Fatalf("codex TOML target wrong: %+v", codex)
	}
	if want := []string{"mcp", "serve", "--readonly"}; !reflect.DeepEqual(codex.Args, want) {
		t.Fatalf("codex args=%v", codex.Args)
	}
	ag := statusTargetByID(env.Data, installTargetAntigravity)
	if !ag.Registered || ag.MatchesCurrentBinary || ag.Mode != "readonly" {
		t.Fatalf("antigravity drift target wrong: %+v", ag)
	}
	proj := statusTargetByID(env.Data, installTargetProject)
	if !proj.Registered || !proj.MatchesCurrentBinary {
		t.Fatalf("project target wrong: %+v", proj)
	}
	// Surfaces without a config or without the key stay unregistered.
	for _, id := range []string{installTargetClaudeDesktop, installTargetGemini} {
		st := statusTargetByID(env.Data, id)
		if st.ConfigExists || st.Registered {
			t.Fatalf("%s should be absent, got %+v", id, st)
		}
	}

	// Human output flags the drift with a warning.
	code, stdout, _ = executeMCPStatus(t, h)
	if code != cli.ExitOK {
		t.Fatalf("human status exit=%d", code)
	}
	if !strings.Contains(stdout.String(), "drift") || !strings.Contains(stdout.String(), "/old/checkout/bin/spacepro") {
		t.Fatalf("human output should report drift and old path:\n%s", stdout.String())
	}
}

func TestMCPStatusProbeWithFakeProber(t *testing.T) {
	h, home, _ := installTestHooks(t)
	prober := newFakeStatusProber()
	h.Probe = prober
	binary := "/opt/spacepro/bin/spacepro"
	writeStatusConfig(t, filepath.Join(home, ".claude.json"), `{
  "mcpServers": {
    "spacepro": {"command": "`+binary+`", "args": ["mcp", "serve", "--readonly"]}
  }
}`)

	code, stdout, stderr := executeMCPStatus(t, h, "--json", "--probe", "--binary", binary, "--probe-timeout", "7s")
	if code != cli.ExitOK {
		t.Fatalf("probe status exit=%d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	env := decodeStatusEnvelope(t, stdout)
	if !env.OK {
		t.Fatalf("envelope error: %+v", env.Error)
	}
	if !env.Data.Probe || env.Data.ProbedCount != 1 || env.Data.HealthyCount != 1 || env.Data.UnhealthyCount != 0 {
		t.Fatalf("unexpected probe counts: %+v", env.Data)
	}
	cc := statusTargetByID(env.Data, installTargetClaudeCode)
	if !cc.Probed || cc.Healthy == nil || !*cc.Healthy || cc.ProbeReport == nil {
		t.Fatalf("expected healthy probe report: %+v", cc)
	}
	if cc.ProbeReport.ServerName != "spacepro" || cc.ProbeReport.ServerVersion != "test-1.2.3" || cc.ProbeReport.ToolCount != 91 {
		t.Fatalf("probe report wrong: %+v", cc.ProbeReport)
	}
	calls := prober.snapshotCalls()
	if len(calls) != 1 {
		t.Fatalf("expected one probe call, got %d", len(calls))
	}
	if calls[0].Command != binary || !reflect.DeepEqual(calls[0].Args, []string{"mcp", "serve", "--readonly"}) {
		t.Fatalf("probe call target wrong: %+v", calls[0])
	}
	if calls[0].Timeout != 7*time.Second {
		t.Fatalf("probe timeout=%v want 7s", calls[0].Timeout)
	}

	// A failing handshake is a diagnostic result, not a command failure.
	prober.errs["/broken/spacepro"] = fmt.Errorf("handshake frame timed out after 2s")
	h2, _, cwd2 := installTestHooks(t)
	h2.Probe = prober
	writeStatusConfig(t, filepath.Join(cwd2, ".mcp.json"), `{
  "mcpServers": {
    "spacepro": {"command": "/broken/spacepro", "args": ["mcp", "serve"]}
  }
}`)
	code, stdout, _ = executeMCPStatus(t, h2, "--json", "--probe", "--target", "project")
	if code != cli.ExitOK {
		t.Fatalf("unhealthy probe must still exit 0, got %d stdout=%s", code, stdout.String())
	}
	env2 := decodeStatusEnvelope(t, stdout)
	proj := statusTargetByID(env2.Data, installTargetProject)
	if proj.Healthy == nil || *proj.Healthy || proj.ProbeError == "" {
		t.Fatalf("expected unhealthy target with probe error: %+v", proj)
	}
	if env2.Data.UnhealthyCount != 1 || env2.Data.HealthyCount != 0 {
		t.Fatalf("expected one unhealthy, got %+v", env2.Data)
	}
}

func TestMCPStatusInvalidArguments(t *testing.T) {
	h, _, _ := installTestHooks(t)
	h.Probe = newFakeStatusProber()

	code, stdout, _ := executeMCPStatus(t, h, "--target", "bogus-agent", "--json")
	if code != cli.ExitValidation {
		t.Fatalf("invalid target exit=%d want %d", code, cli.ExitValidation)
	}
	env := decodeStatusEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "INVALID_STATUS_TARGET" {
		t.Fatalf("expected INVALID_STATUS_TARGET, got %+v", env.Error)
	}

	code, stdout, _ = executeMCPStatus(t, h, "--name", "bad name!", "--json")
	if code != cli.ExitValidation {
		t.Fatalf("bad name exit=%d want %d", code, cli.ExitValidation)
	}
	env = decodeStatusEnvelope(t, stdout)
	if env.Error == nil || env.Error.Code != "INVALID_MCP_SERVER_NAME" {
		t.Fatalf("expected INVALID_MCP_SERVER_NAME, got %+v", env.Error)
	}

	// Bad probe timeout syntax is a flag validation error.
	code, _, stderr := executeMCPStatus(t, h, "--probe-timeout", "not-a-duration")
	if code != cli.ExitValidation {
		t.Fatalf("bad timeout exit=%d want validation; stderr=%s", code, stderr.String())
	}
}

func TestMCPStatusCorruptConfigReported(t *testing.T) {
	h, home, _ := installTestHooks(t)
	h.Probe = newFakeStatusProber()
	writeStatusConfig(t, filepath.Join(home, ".claude.json"), "{not valid json")

	code, stdout, stderr := executeMCPStatus(t, h, "--json", "--target", "claude-code")
	if code != cli.ExitOK {
		t.Fatalf("corrupt config is a per-target diagnostic, exit=%d stderr=%s", code, stderr.String())
	}
	env := decodeStatusEnvelope(t, stdout)
	cc := statusTargetByID(env.Data, installTargetClaudeCode)
	if cc.ParseError == "" || cc.Registered || cc.ConfigExists != true {
		t.Fatalf("expected parse error on existing corrupt config: %+v", cc)
	}
	if !strings.Contains(cc.ParseError, "invalid character") {
		t.Fatalf("parse error should mention JSON decode: %q", cc.ParseError)
	}
}

func TestMCPStatusConfigFlagCustomTOML(t *testing.T) {
	h, _, _ := installTestHooks(t)
	h.Probe = newFakeStatusProber()
	cfg := filepath.Join(t.TempDir(), "custom-mcp.toml")
	writeStatusConfig(t, cfg, "[mcp_servers.spacepro]\ncommand = \"/opt/spacepro/bin/spacepro\"\nargs = [\"mcp\", \"serve\", \"--allow-write\"]\n")

	code, stdout, stderr := executeMCPStatus(t, h, "--json", "--config", cfg, "--binary", "/opt/spacepro/bin/spacepro")
	if code != cli.ExitOK {
		t.Fatalf("custom config status exit=%d stderr=%s", code, stderr.String())
	}
	env := decodeStatusEnvelope(t, stdout)
	if len(env.Data.Targets) != 1 {
		t.Fatalf("expected one custom target, got %d", len(env.Data.Targets))
	}
	st := env.Data.Targets[0]
	if st.Format != installFormatTOML || !st.Registered || st.Mode != "allow-write" || !st.MatchesCurrentBinary {
		t.Fatalf("custom TOML target wrong: %+v", st)
	}
}

func TestMCPStatusSchemaBoundary(t *testing.T) {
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

	doc, err := schema.BuildDocument(root, "mcp status")
	if err != nil {
		t.Fatalf("BuildDocument: %v", err)
	}
	if len(doc.Commands) != 1 {
		t.Fatalf("expected exactly mcp status spec, got %d", len(doc.Commands))
	}
	spec := doc.Commands[0]
	if spec.Path != "mcp status" || spec.MCPToolName != "spacepro_mcp_status" {
		t.Fatalf("unexpected spec path/tool: %s / %s", spec.Path, spec.MCPToolName)
	}
	if spec.MCPExposed {
		t.Fatal("mcp status must be MCP-exposed=false (host config diagnostic)")
	}
	if spec.Mutating {
		t.Fatal("mcp status must be read-only annotated")
	}

	full, err := schema.BuildDocument(root, "")
	if err != nil {
		t.Fatalf("full BuildDocument: %v", err)
	}
	for _, c := range full.Commands {
		if c.Path == "mcp status" && c.MCPExposed {
			t.Fatal("mcp status leaked into MCP-exposed catalog")
		}
	}
}

// TestHandshakeExchangeFakePeer drives the protocol exchange against an
// in-memory JSON-RPC peer, covering the success path and error/timeout paths.
func TestHandshakeExchangeFakePeer(t *testing.T) {
	client, server := net.Pipe()
	t.Cleanup(func() { _ = client.Close() })
	t.Cleanup(func() { _ = server.Close() })

	peerDone := make(chan struct{})
	go func() {
		defer close(peerDone)
		sc := bufio.NewScanner(server)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			var req map[string]any
			if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
				return
			}
			id, _ := req["id"].(float64)
			method, _ := req["method"].(string)
			var resp any
			switch method {
			case "initialize":
				resp = map[string]any{
					"jsonrpc": "2.0", "id": int(id),
					"result": map[string]any{
						"protocolVersion": "2024-11-05",
						"serverInfo":      map[string]any{"name": "fake-spacepro", "version": "9.9.9"},
					},
				}
			case "ping":
				resp = map[string]any{"jsonrpc": "2.0", "id": int(id), "result": map[string]any{}}
			case "tools/list":
				resp = map[string]any{
					"jsonrpc": "2.0", "id": int(id),
					"result": map[string]any{"tools": []any{map[string]any{"name": "a"}, map[string]any{"name": "b"}, map[string]any{"name": "c"}}},
				}
			default:
				resp = map[string]any{"jsonrpc": "2.0", "id": int(id), "error": map[string]any{"code": -32601, "message": "no"}}
			}
			b, _ := json.Marshal(resp)
			b = append(b, '\n')
			if _, err := server.Write(b); err != nil {
				return
			}
		}
	}()

	report, err := handshakeExchange(context.Background(), client, client, 3*time.Second)
	if err != nil {
		t.Fatalf("handshakeExchange: %v", err)
	}
	if report.ServerName != "fake-spacepro" || report.ServerVersion != "9.9.9" || report.ProtocolVersion != "2024-11-05" || report.ToolCount != 3 {
		t.Fatalf("unexpected report: %+v", report)
	}
	_ = client.Close()
	<-peerDone
}

func TestHandshakeExchangeRejectsRPCErrorAndTimeout(t *testing.T) {
	// Peer that rejects initialize.
	client, server := net.Pipe()
	t.Cleanup(func() { _ = client.Close() })
	go func() {
		sc := bufio.NewScanner(server)
		if sc.Scan() {
			_, _ = server.Write([]byte(`{"jsonrpc":"2.0","id":1,"error":{"code":-32603,"message":"boom-init"}}` + "\n"))
		}
		_ = server.Close()
	}()
	if _, err := handshakeExchange(context.Background(), client, client, 2*time.Second); err == nil || !strings.Contains(err.Error(), "initialize rejected") {
		t.Fatalf("expected initialize rejection, got %v", err)
	}
	_ = client.Close()

	// Peer that accepts frames but never answers: the deadline must fire.
	client2, server2 := net.Pipe()
	t.Cleanup(func() { _ = client2.Close() })
	t.Cleanup(func() { _ = server2.Close() })
	go func() {
		sc := bufio.NewScanner(server2)
		for sc.Scan() { // drain requests, never reply
		}
	}()
	start := time.Now()
	_, err := handshakeExchange(context.Background(), client2, client2, 120*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("timeout took too long: %v", elapsed)
	}
	_ = client2.Close()
}

// TestOSHandshakeProberAgainstBuiltBinary runs the real subprocess prober
// against the repository-built bin/spacepro when present. It is skipped in a
// clean checkout before `make build-spacepro`; local and CI-after-build runs
// exercise the full OS exec/pipe path.
func TestOSHandshakeProberAgainstBuiltBinary(t *testing.T) {
	bin := filepath.Join("..", "..", "bin", "spacepro")
	if _, err := os.Stat(bin); err != nil {
		t.Skipf("bin/spacepro not built (%v); run `make build-spacepro`", err)
	}
	report, err := OSHandshakeProber{}.Probe(context.Background(), bin, []string{"mcp", "serve", "--readonly"}, 20*time.Second)
	if err != nil {
		t.Fatalf("OSHandshakeProber against %s: %v", bin, err)
	}
	if report.ServerName != "spacepro" {
		t.Fatalf("server name=%q want spacepro", report.ServerName)
	}
	if report.ToolCount <= 0 {
		t.Fatal("expected tools/list to report a positive catalog")
	}
	t.Logf("real handshake OK: version=%s tools=%d protocol=%s", report.ServerVersion, report.ToolCount, report.ProtocolVersion)
}

// TestMCPInstallThenStatusClosedLoop exercises the T37 mount闭环: install
// writes the four "all" targets with backups/confirmation, then status reads
// them back as registered/matching and the injected prober verifies each.
func TestMCPInstallThenStatusClosedLoop(t *testing.T) {
	h, _, _ := installTestHooks(t)
	prober := newFakeStatusProber()
	h.Probe = prober
	binary := "/opt/spacepro/bin/spacepro"

	code, stdout, stderr := executeMCPInstall(t, h,
		"--target", "all", "--binary", binary, "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("install all exit=%d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	instEnv := decodeInstallEnvelope(t, stdout)
	if instEnv.Data.ChangedCount != 4 {
		t.Fatalf("install all should change 4 targets, got %d: %+v", instEnv.Data.ChangedCount, instEnv.Data.Targets)
	}
	for _, tr := range instEnv.Data.Targets {
		if tr.BackupPath == "" {
			// New files have no previous content to back up; that is expected
			// for a fresh temp HOME. Existing-file backup behavior is covered
			// by TestMCPInstallApplyJSONMergeBackupAndIdempotency.
			continue
		}
	}

	// Status without probe: every installed surface is registered and matches.
	code, stdout, _ = executeMCPStatus(t, h, "--json", "--binary", binary)
	if code != cli.ExitOK {
		t.Fatalf("status exit=%d stdout=%s", code, stdout.String())
	}
	stEnv := decodeStatusEnvelope(t, stdout)
	if stEnv.Data.RegisteredCount != 4 || stEnv.Data.DriftCount != 0 {
		t.Fatalf("expected 4 registered / 0 drift, got registered=%d drift=%d",
			stEnv.Data.RegisteredCount, stEnv.Data.DriftCount)
	}
	for _, id := range []string{
		installTargetClaudeCode, installTargetCursor,
		installTargetClaudeDesktop, installTargetCodex,
	} {
		st := statusTargetByID(stEnv.Data, id)
		if !st.Registered || !st.MatchesCurrentBinary || st.Mode != "readonly" {
			t.Fatalf("installed target %s not read back correctly: %+v", id, st)
		}
	}
	// The three surfaces not covered by install's "all" stay unregistered.
	for _, id := range []string{installTargetProject, installTargetAntigravity, installTargetGemini} {
		if st := statusTargetByID(stEnv.Data, id); st.Registered {
			t.Fatalf("%s should not be registered after install --target all", id)
		}
	}

	// Status --probe drives the handshake for each registered entry.
	code, stdout, _ = executeMCPStatus(t, h, "--json", "--probe", "--binary", binary)
	if code != cli.ExitOK {
		t.Fatalf("status --probe exit=%d stdout=%s", code, stdout.String())
	}
	probeEnv := decodeStatusEnvelope(t, stdout)
	if probeEnv.Data.ProbedCount != 4 || probeEnv.Data.HealthyCount != 4 || probeEnv.Data.UnhealthyCount != 0 {
		t.Fatalf("expected 4 healthy probes, got %+v", probeEnv.Data)
	}
	calls := prober.snapshotCalls()
	if len(calls) != 4 {
		t.Fatalf("expected 4 prober calls, got %d: %+v", len(calls), calls)
	}
	for _, c := range calls {
		if c.Command != binary {
			t.Fatalf("probe command=%q want %q", c.Command, binary)
		}
		if !reflect.DeepEqual(c.Args, []string{"mcp", "serve", "--readonly"}) {
			t.Fatalf("probe args=%v", c.Args)
		}
	}
}

// fakeAgentToolInspector is the B-zone seam double for official pico-cli
// agent-tool mount detection.
type fakeAgentToolInspector struct {
	mounts []AgentToolMount
	err    error
	calls  int
}

func (f *fakeAgentToolInspector) InspectAgentTools(_ context.Context) ([]AgentToolMount, error) {
	f.calls++
	return f.mounts, f.err
}

func TestMCPStatusAgentToolSeam(t *testing.T) {
	h, _, _ := installTestHooks(t)
	h.Probe = newFakeStatusProber()
	inspector := &fakeAgentToolInspector{
		mounts: []AgentToolMount{
			{Agent: "claude-code", ConfigPath: "/tmp/other/.claude.json", Registered: true, Detail: "registered by pico-cli setup --agent-tool"},
			{Agent: "cursor", Registered: false},
		},
	}
	h.AgentTools = inspector

	code, stdout, stderr := executeMCPStatus(t, h, "--json")
	if code != cli.ExitOK {
		t.Fatalf("status with agent-tool seam exit=%d stderr=%s", code, stderr.String())
	}
	env := decodeStatusEnvelope(t, stdout)
	if inspector.calls != 1 {
		t.Fatalf("inspector calls=%d want 1", inspector.calls)
	}
	if len(env.Data.AgentTools) != 2 || env.Data.AgentTools[0].Agent != "claude-code" || !env.Data.AgentTools[0].Registered {
		t.Fatalf("agent tools not projected: %+v", env.Data.AgentTools)
	}

	// Inspector failure is non-fatal and surfaced as agent_tool_error.
	bad := &fakeAgentToolInspector{err: fmt.Errorf("pico-cli not found")}
	h2, _, _ := installTestHooks(t)
	h2.Probe = newFakeStatusProber()
	h2.AgentTools = bad
	code, stdout, _ = executeMCPStatus(t, h2, "--json")
	if code != cli.ExitOK {
		t.Fatalf("agent-tool inspection error must not fail status, got %d", code)
	}
	env2 := decodeStatusEnvelope(t, stdout)
	if env2.Data.AgentToolError == "" || !strings.Contains(env2.Data.AgentToolError, "pico-cli not found") {
		t.Fatalf("expected agent_tool_error, got %q", env2.Data.AgentToolError)
	}

	// Human output renders the agent-tool section when mounts exist.
	code, stdout, _ = executeMCPStatus(t, h)
	if code != cli.ExitOK {
		t.Fatalf("human status exit=%d", code)
	}
	if !strings.Contains(stdout.String(), "Official pico-cli agent-tool mounts") ||
		!strings.Contains(stdout.String(), "registered by pico-cli setup") {
		t.Fatalf("human output missing agent-tool section:\n%s", stdout.String())
	}
}
