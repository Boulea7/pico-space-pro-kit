package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// MCP install target identifiers accepted by `spacepro mcp install --target`.
const (
	installTargetClaudeCode    = "claude-code"
	installTargetProject       = "project"
	installTargetCursor        = "cursor"
	installTargetClaudeDesktop = "claude-desktop"
	installTargetCodex         = "codex"
	installTargetAntigravity   = "antigravity"
	installTargetGemini        = "gemini"
	installTargetAll           = "all"

	installFormatJSON = "json"
	installFormatTOML = "toml"
)

// installTargetNames is the user-facing target list used in validation errors.
var installTargetNames = []string{
	installTargetClaudeCode, installTargetProject, installTargetCursor,
	installTargetClaudeDesktop, installTargetCodex, installTargetAntigravity,
	installTargetGemini, installTargetAll,
}

// serverNameRe validates the MCP server key used in mcpServers / [mcp_servers.*].
var serverNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

// InstallHooks injects host paths and filesystem operations so the install
// flow is fully testable offline against t.TempDir() homes (mirrors the
// wireless Hooks pattern).
type InstallHooks struct {
	GOOS       string
	HomeDir    func() string
	WorkingDir func() string
	Executable func() (string, error)
	Now        func() time.Time
	ReadFile   func(name string) ([]byte, error)
	WriteFile  func(name string, data []byte, perm os.FileMode) error
	MkdirAll   func(path string, perm os.FileMode) error
	Stat       func(name string) (os.FileInfo, error)
	// Probe performs the `mcp status --probe` post-mount handshake smoke.
	// Nil resolves to OSHandshakeProber (real subprocess); tests inject a fake.
	Probe HandshakeProber
	// ProbeTimeout bounds one handshake probe; zero resolves to
	// DefaultHandshakeTimeout.
	ProbeTimeout time.Duration
	// AgentTools optionally reports the official pico-cli agent-tool mounts
	// (T36/B-zone seam). Nil skips the agent_tools section in `mcp status`.
	AgentTools AgentToolInspector
}

func (h InstallHooks) withDefaults() InstallHooks {
	if h.GOOS == "" {
		h.GOOS = runtime.GOOS
	}
	if h.HomeDir == nil {
		h.HomeDir = func() string { d, _ := os.UserHomeDir(); return d }
	}
	if h.WorkingDir == nil {
		h.WorkingDir = func() string { d, _ := os.Getwd(); return d }
	}
	if h.Executable == nil {
		h.Executable = os.Executable
	}
	if h.Now == nil {
		h.Now = time.Now
	}
	if h.ReadFile == nil {
		h.ReadFile = os.ReadFile
	}
	if h.WriteFile == nil {
		h.WriteFile = func(name string, data []byte, perm os.FileMode) error {
			return os.WriteFile(name, data, perm)
		}
	}
	if h.MkdirAll == nil {
		h.MkdirAll = os.MkdirAll
	}
	if h.Stat == nil {
		h.Stat = os.Stat
	}
	if h.Probe == nil {
		h.Probe = OSHandshakeProber{}
	}
	if h.ProbeTimeout <= 0 {
		h.ProbeTimeout = DefaultHandshakeTimeout
	}
	return h
}

func (h InstallHooks) home() string                { return h.HomeDir() }
func (h InstallHooks) cwd() string                 { return h.WorkingDir() }
func (h InstallHooks) now() time.Time              { return h.Now() }
func (h InstallHooks) executable() (string, error) { return h.Executable() }

// MCPInstallTargetResult describes one config file touched (or planned) by install.
type MCPInstallTargetResult struct {
	Target     string   `json:"target"`
	Format     string   `json:"format"` // json | toml
	ConfigPath string   `json:"config_path"`
	Action     string   `json:"action"` // add | update | none
	Status     string   `json:"status"` // planned | added | updated | unchanged
	Existed    bool     `json:"existed"`
	Changed    bool     `json:"changed"`
	BackupPath string   `json:"backup_path,omitempty"`
	ServerName string   `json:"server_name"`
	Command    string   `json:"command"`
	Args       []string `json:"args"`
	Warnings   []string `json:"warnings,omitempty"`
}

// MCPInstallStep is one human/agent-readable plan or apply step.
type MCPInstallStep struct {
	Name   string `json:"name"`
	Status string `json:"status"` // planned | ok | skipped
	Detail string `json:"detail"`
}

// MCPInstallResult is the Envelope data payload for `spacepro mcp install`.
type MCPInstallResult struct {
	DryRun       bool                     `json:"dry_run"`
	Binary       string                   `json:"binary"`
	BinarySource string                   `json:"binary_source"` // flag | env | executable | repo-bin
	Mode         string                   `json:"mode"`          // readonly | allow-write
	ServerName   string                   `json:"server_name"`
	Targets      []MCPInstallTargetResult `json:"targets"`
	ChangedCount int                      `json:"changed_count"`
	BackupPaths  []string                 `json:"backup_paths,omitempty"`
	Steps        []MCPInstallStep         `json:"steps,omitempty"`
	Warnings     []string                 `json:"warnings,omitempty"`
	NextCommands []string                 `json:"next_commands,omitempty"`
}

// installTarget is the resolved destination for one client config.
type installTarget struct {
	ID       string
	Label    string
	Format   string
	Path     string
	FileMode os.FileMode // mode used when creating a new config file
	DirMode  os.FileMode // mode used when creating missing parent directories
}

// targetForID resolves a named client target to its conventional config path.
func targetForID(id, goos, home, cwd string) (installTarget, bool) {
	switch id {
	case installTargetClaudeCode:
		return installTarget{
			ID: id, Label: "Claude Code user config", Format: installFormatJSON,
			Path: filepath.Join(home, ".claude.json"), FileMode: 0o600, DirMode: 0o700,
		}, true
	case installTargetProject:
		return installTarget{
			ID: id, Label: "Claude Code project config (.mcp.json)", Format: installFormatJSON,
			Path: filepath.Join(cwd, ".mcp.json"), FileMode: 0o644, DirMode: 0o755,
		}, true
	case installTargetCursor:
		return installTarget{
			ID: id, Label: "Cursor MCP config", Format: installFormatJSON,
			Path: filepath.Join(home, ".cursor", "mcp.json"), FileMode: 0o600, DirMode: 0o755,
		}, true
	case installTargetClaudeDesktop:
		path := filepath.Join(home, ".config", "Claude", "claude_desktop_config.json")
		dirMode := os.FileMode(0o755)
		switch goos {
		case "darwin":
			path = filepath.Join(home, "Library", "Application Support", "Claude", "claude_desktop_config.json")
		case "windows":
			path = filepath.Join(home, "AppData", "Roaming", "Claude", "claude_desktop_config.json")
		}
		return installTarget{
			ID: id, Label: "Claude Desktop config", Format: installFormatJSON,
			Path: path, FileMode: 0o600, DirMode: dirMode,
		}, true
	case installTargetCodex:
		return installTarget{
			ID: id, Label: "Codex CLI config", Format: installFormatTOML,
			Path: filepath.Join(home, ".codex", "config.toml"), FileMode: 0o600, DirMode: 0o700,
		}, true
	case installTargetAntigravity:
		return installTarget{
			ID: id, Label: "Antigravity MCP config", Format: installFormatJSON,
			Path: filepath.Join(home, ".gemini", "antigravity", "mcp_config.json"), FileMode: 0o600, DirMode: 0o755,
		}, true
	case installTargetGemini:
		return installTarget{
			ID: id, Label: "Gemini CLI MCP config", Format: installFormatJSON,
			Path: filepath.Join(home, ".gemini", "config", "mcp_config.json"), FileMode: 0o600, DirMode: 0o755,
		}, true
	default:
		return installTarget{}, false
	}
}

// resolveInstallTargets parses --target (comma-separated, with "all") or a
// single explicit --config file.
func resolveInstallTargets(h InstallHooks, targetSpec, configPath string) ([]installTarget, error) {
	if p := strings.TrimSpace(configPath); p != "" {
		format := installFormatJSON
		if strings.EqualFold(filepath.Ext(p), ".toml") {
			format = installFormatTOML
		}
		return []installTarget{{
			ID: "custom", Label: "Explicit config file", Format: format,
			Path: p, FileMode: 0o600, DirMode: 0o755,
		}}, nil
	}

	spec := strings.TrimSpace(targetSpec)
	if spec == "" {
		spec = installTargetClaudeCode
	}
	home, cwd := h.home(), h.cwd()
	var targets []installTarget
	seen := map[string]bool{}
	add := func(t installTarget) {
		if seen[t.ID] {
			return
		}
		seen[t.ID] = true
		targets = append(targets, t)
	}
	for _, raw := range strings.Split(spec, ",") {
		name := strings.ToLower(strings.TrimSpace(raw))
		if name == "" {
			continue
		}
		if name == installTargetAll {
			for _, id := range []string{
				installTargetClaudeCode, installTargetCursor,
				installTargetClaudeDesktop, installTargetCodex,
			} {
				if t, ok := targetForID(id, h.GOOS, home, cwd); ok {
					add(t)
				}
			}
			continue
		}
		t, ok := targetForID(name, h.GOOS, home, cwd)
		if !ok {
			return nil, cli.ValidationError(
				"INVALID_INSTALL_TARGET",
				fmt.Sprintf("Unsupported MCP install target %q.", name),
			).WithRemediation(
				"Valid targets: " + strings.Join(installTargetNames, ", ") + "; or pass --config <path> for any JSON/TOML client config.",
			).WithNextCommands("spacepro mcp install --help")
		}
		add(t)
	}
	if len(targets) == 0 {
		return nil, cli.ValidationError("INVALID_INSTALL_TARGET", "No MCP install target selected.")
	}
	return targets, nil
}

// resolveInstallBinary picks the stable spacepro path to register. Precedence:
// --binary, SPACEPRO_BINARY, the running executable (unless `go run`'s
// ephemeral build cache), ./bin/spacepro from the working directory, then the
// running executable as a last resort.
func resolveInstallBinary(h InstallHooks, flagBinary string, getenv func(string) string) (string, string, []string) {
	var warnings []string
	var ephemeralExe string
	if b := strings.TrimSpace(flagBinary); b != "" {
		if abs, err := filepath.Abs(b); err == nil {
			b = abs
		}
		return b, "flag", warnings
	}
	if getenv != nil {
		if b := strings.TrimSpace(getenv("SPACEPRO_BINARY")); b != "" {
			if abs, err := filepath.Abs(b); err == nil {
				b = abs
			}
			return b, "env", warnings
		}
	}
	if exe, err := h.executable(); err == nil {
		if abs, aerr := filepath.Abs(exe); aerr == nil && !strings.Contains(abs, "go-build") {
			return abs, "executable", warnings
		} else if aerr == nil {
			// Remember the temporary `go run` binary as a last-resort candidate.
			ephemeralExe = abs
		}
	}
	candidate := filepath.Join(h.cwd(), "bin", "spacepro")
	if info, err := h.Stat(candidate); err == nil && !info.IsDir() {
		return candidate, "repo-bin", warnings
	}
	if ephemeralExe != "" {
		warnings = append(warnings, "The running binary is a temporary `go run` build and ./bin/spacepro was not found; run `make build` or pass --binary for a stable registered path.")
		return ephemeralExe, "executable-ephemeral", warnings
	}
	warnings = append(warnings, "Could not resolve the spacepro binary path; registering `spacepro` from PATH.")
	return "spacepro", "path", warnings
}

// installServeArgs returns the exact argv registered for the chosen MCP mode.
func installServeArgs(mode string) []string {
	if mode == "allow-write" {
		return []string{"mcp", "serve", "--allow-write"}
	}
	return []string{"mcp", "serve", "--readonly"}
}

// targetPlan holds the computed result plus the bytes to write/apply.
type targetPlan struct {
	result     MCPInstallTargetResult
	target     installTarget
	newContent []byte
	oldContent []byte
}

// planInstallTarget reads the existing config and computes the merged content
// without touching the filesystem. Corrupt configs fail fast so the command
// never overwrites unparseable user configuration.
func planInstallTarget(h InstallHooks, t installTarget, name, binary, mode string) (*targetPlan, error) {
	args := installServeArgs(mode)
	res := MCPInstallTargetResult{
		Target:     t.ID,
		Format:     t.Format,
		ConfigPath: t.Path,
		Status:     "planned",
		ServerName: name,
		Command:    binary,
		Args:       args,
	}

	old, readErr := h.ReadFile(t.Path)
	switch {
	case readErr == nil:
		res.Existed = true
	case os.IsNotExist(readErr):
		res.Existed = false
	default:
		return nil, cli.RuntimeError("MCP_CONFIG_READ_FAILED",
			fmt.Sprintf("Cannot read %s: %v", t.Path, readErr), readErr)
	}

	var newContent []byte
	switch t.Format {
	case installFormatTOML:
		block := renderCodexServerBlock(name, binary, args)
		merged, changed, found := mergeCodexServerBlock(string(old), name, block)
		newContent = []byte(merged)
		res.Changed = changed
		switch {
		case !found:
			res.Action = "add"
		case changed:
			res.Action = "update"
		default:
			res.Action = "none"
		}
	default:
		doc := map[string]any{}
		if res.Existed {
			if err := json.Unmarshal(old, &doc); err != nil {
				return nil, cli.RuntimeError("MCP_CONFIG_PARSE_FAILED",
					fmt.Sprintf("Invalid JSON in %s; refusing to overwrite: %v", t.Path, err), err,
				).WithRemediation("Repair the file or restore it from a backup, then re-run `spacepro mcp install`.")
			}
		}
		servers, _ := doc["mcpServers"].(map[string]any)
		if servers == nil {
			servers = map[string]any{}
			doc["mcpServers"] = servers
		}
		existing, exists := servers[name]
		mergedEntry := map[string]any{}
		if em, ok := existing.(map[string]any); ok {
			for k, v := range em {
				mergedEntry[k] = v // preserve client-specific keys such as env
			}
		}
		mergedEntry["command"] = binary
		mergedEntry["args"] = anySlice(args)
		servers[name] = mergedEntry

		switch {
		case !exists:
			res.Action = "add"
			res.Changed = true
		case !jsonSemanticEqual(existing, mergedEntry):
			res.Action = "update"
			res.Changed = true
		default:
			res.Action = "none"
		}

		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(doc); err != nil {
			return nil, cli.RuntimeError("MCP_CONFIG_ENCODE_FAILED", err.Error(), err)
		}
		newContent = buf.Bytes()
	}

	return &targetPlan{result: res, target: t, newContent: newContent, oldContent: old}, nil
}

// applyInstallPlan writes the merged config and a timestamped backup of the
// previous content for every changed existing file.
func applyInstallPlan(h InstallHooks, p *targetPlan) error {
	if p.result.Action == "none" {
		p.result.Status = "unchanged"
		return nil
	}
	if p.result.Existed && len(p.oldContent) > 0 {
		backupPath := p.target.Path + ".bak-" + h.now().UTC().Format("20060102T150405Z")
		if err := h.WriteFile(backupPath, p.oldContent, 0o600); err != nil {
			return cli.RuntimeError("MCP_CONFIG_BACKUP_FAILED",
				fmt.Sprintf("Cannot back up %s: %v", p.target.Path, err), err)
		}
		p.result.BackupPath = backupPath
	}
	if err := h.MkdirAll(filepath.Dir(p.target.Path), p.target.DirMode); err != nil {
		return cli.RuntimeError("MCP_CONFIG_MKDIR_FAILED",
			fmt.Sprintf("Cannot create directory for %s: %v", p.target.Path, err), err)
	}
	if err := h.WriteFile(p.target.Path, p.newContent, p.target.FileMode); err != nil {
		return cli.RuntimeError("MCP_CONFIG_WRITE_FAILED",
			fmt.Sprintf("Cannot write %s: %v", p.target.Path, err), err)
	}
	if p.result.Action == "add" {
		p.result.Status = "added"
	} else {
		p.result.Status = "updated"
	}
	return nil
}

func anySlice(in []string) []any {
	out := make([]any, len(in))
	for i, s := range in {
		out[i] = s
	}
	return out
}

func jsonSemanticEqual(a, b any) bool {
	ab, errA := json.Marshal(a)
	bb, errB := json.Marshal(b)
	if errA != nil || errB != nil {
		return false
	}
	return bytes.Equal(ab, bb)
}

// renderCodexServerBlock renders the Codex CLI TOML table for one server.
func renderCodexServerBlock(name, command string, args []string) string {
	quotedArgs := make([]string, 0, len(args))
	for _, a := range args {
		quotedArgs = append(quotedArgs, strconv.Quote(a))
	}
	return fmt.Sprintf(
		"[mcp_servers.%s]\ncommand = %s\nargs = [%s]\n",
		name, strconv.Quote(command), strings.Join(quotedArgs, ", "),
	)
}

// mergeCodexServerBlock replaces the exact `[mcp_servers.<name>]` table body
// (up to the next table header, so sibling `[mcp_servers.<name>.env]` tables
// are preserved) or appends the block when the table is absent.
func mergeCodexServerBlock(existing, name, block string) (merged string, changed bool, found bool) {
	header := "[mcp_servers." + name + "]"
	newBlock := strings.TrimRight(block, "\n")

	// Work on the body without a single trailing newline; output always ends
	// with one newline so repeated merges converge.
	body := strings.TrimSuffix(existing, "\n")
	lines := strings.Split(body, "\n")
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(strings.TrimSuffix(line, "\r")) == header {
			start = i
			break
		}
	}
	if start == -1 {
		prefix := ""
		if strings.TrimSpace(body) != "" {
			prefix = body + "\n\n"
		}
		return prefix + newBlock + "\n", true, false
	}

	end := len(lines)
	for j := start + 1; j < len(lines); j++ {
		trimmed := strings.TrimSpace(strings.TrimSuffix(lines[j], "\r"))
		if strings.HasPrefix(trimmed, "[") {
			end = j
			break
		}
	}
	oldBlock := strings.Join(lines[start:end], "\n")
	out := make([]string, 0, len(lines)+3)
	out = append(out, lines[:start]...)
	out = append(out, strings.Split(newBlock, "\n")...)
	out = append(out, lines[end:]...)
	return strings.Join(out, "\n") + "\n", oldBlock != newBlock, true
}

// newInstallCmd builds `spacepro mcp install`.
func newInstallCmd(app *cli.App, hooks InstallHooks) *cobra.Command {
	hooks = hooks.withDefaults()

	var (
		targetFlag string
		configFlag string
		binaryFlag string
		modeFlag   string
		nameFlag   string
	)

	cmd := &cobra.Command{
		Use:   "install",
		Short: "Register the spacepro stdio MCP server in local AI-agent config files (Claude Code, Codex, Cursor, Claude Desktop, Antigravity, Gemini)",
		Long: "Merges the canonical `spacepro mcp serve` entry into one or more local MCP client configs:\n" +
			"  claude-code      ~/.claude.json (top-level mcpServers, user scope)\n" +
			"  project          ./.mcp.json in the current directory (team-shared)\n" +
			"  cursor           ~/.cursor/mcp.json\n" +
			"  claude-desktop   ~/Library/Application Support/Claude/claude_desktop_config.json (macOS)\n" +
			"  codex            ~/.codex/config.toml ([mcp_servers.spacepro])\n" +
			"  antigravity      ~/.gemini/antigravity/mcp_config.json\n" +
			"  gemini           ~/.gemini/config/mcp_config.json\n" +
			"  all              claude-code + cursor + claude-desktop + codex\n" +
			"Pass --config <path> to merge any other JSON mcpServers file or Codex-style TOML.\n\n" +
			"Existing entries and unrelated keys/tables are preserved; changed files get a\n" +
			"timestamped `.bak-<UTC>` backup. The command only writes host config and never\n" +
			"touches the headset. Preview with --dry-run; real writes require --confirm/--yes\n" +
			"(or an interactive y/N prompt). The command is intentionally not exposed as an MCP tool.",
		Args: cobra.NoArgs,
		Example: "  spacepro mcp install --dry-run --json\n" +
			"  spacepro mcp install --target claude-code --binary \"$(pwd)/bin/spacepro\" --confirm\n" +
			"  spacepro mcp install --target all --mode allow-write --confirm\n" +
			"  spacepro mcp install --config ~/.gemini/antigravity/mcp_config.json --confirm",
		RunE: func(cmd *cobra.Command, _ []string) error {
			mode := strings.ToLower(strings.TrimSpace(modeFlag))
			if mode != "readonly" && mode != "allow-write" {
				return cli.ValidationError("INVALID_MCP_MODE",
					fmt.Sprintf("Invalid --mode %q (expected readonly or allow-write).", modeFlag))
			}
			name := strings.TrimSpace(nameFlag)
			if !serverNameRe.MatchString(name) {
				return cli.ValidationError("INVALID_MCP_SERVER_NAME",
					fmt.Sprintf("Invalid --name %q: use 1..64 letters, digits, '-' or '_', starting with a letter or digit.", nameFlag))
			}
			targets, err := resolveInstallTargets(hooks, targetFlag, configFlag)
			if err != nil {
				return err
			}
			binary, source, binWarnings := resolveInstallBinary(hooks, binaryFlag, app.Getenv)

			res := MCPInstallResult{
				DryRun:       app.Options.DryRun,
				Binary:       binary,
				BinarySource: source,
				Mode:         mode,
				ServerName:   name,
				Targets:      []MCPInstallTargetResult{},
				Steps:        []MCPInstallStep{},
				Warnings:     append([]string{}, binWarnings...),
				NextCommands: []string{"spacepro mcp tools --json", "spacepro mcp serve --readonly"},
			}

			plans := make([]*targetPlan, 0, len(targets))
			for _, t := range targets {
				plan, perr := planInstallTarget(hooks, t, name, binary, mode)
				if perr != nil {
					return perr
				}
				plans = append(plans, plan)
				res.Steps = append(res.Steps, MCPInstallStep{
					Name:   t.ID,
					Status: "planned",
					Detail: fmt.Sprintf("%s %s (%s)", plan.result.Action, t.Path, t.Format),
				})
			}
			for _, p := range plans {
				res.Targets = append(res.Targets, p.result)
				if p.result.Changed {
					res.ChangedCount++
				}
			}

			render := func(w io.Writer, color bool) {
				renderMCPInstallResult(w, color, res)
			}

			if app.Options.DryRun {
				for i := range res.Targets {
					res.Targets[i].Status = "planned"
				}
				return app.WriteResult(cmd, nil, res, render)
			}

			// Idempotent convergence: nothing changes -> success without a confirm gate.
			if res.ChangedCount == 0 {
				for i := range res.Targets {
					res.Targets[i].Status = "unchanged"
				}
				for i := range res.Steps {
					res.Steps[i].Status = "ok"
				}
				return app.WriteResult(cmd, nil, res, render)
			}

			if err := app.RequireConfirm(
				fmt.Sprintf("register the %q MCP server in %d local config file(s)", name, res.ChangedCount),
				"spacepro mcp install --dry-run",
			); err != nil {
				return err
			}

			res.BackupPaths = []string{}
			for i, p := range plans {
				if err := applyInstallPlan(hooks, p); err != nil {
					return err
				}
				res.Targets[i] = p.result
				if p.result.BackupPath != "" {
					res.BackupPaths = append(res.BackupPaths, p.result.BackupPath)
				}
				res.Steps[i].Status = "ok"
			}
			return app.WriteResult(cmd, nil, res, render)
		},
	}

	cmd.Flags().StringVar(&targetFlag, "target", installTargetClaudeCode,
		"Config target: claude-code | project | cursor | claude-desktop | codex | antigravity | gemini | all (comma-separated)")
	cmd.Flags().StringVar(&configFlag, "config", "",
		"Write this exact config file instead of a named target (JSON mcpServers, or Codex TOML when the extension is .toml)")
	cmd.Flags().StringVar(&binaryFlag, "binary", "",
		"Absolute path to the spacepro binary to register (default: running executable, ./bin/spacepro, or SPACEPRO_BINARY)")
	cmd.Flags().StringVar(&modeFlag, "mode", "readonly",
		"MCP serve mode to register: readonly (safest) or allow-write")
	cmd.Flags().StringVar(&nameFlag, "name", "spacepro",
		"MCP server key name in mcpServers / [mcp_servers.<name>]")

	cli.AnnotateMutating(cmd, true)
	cli.AnnotateNoMCP(cmd)
	return cmd
}

// renderMCPInstallResult renders the human TTY view; JSON consumers use the Envelope.
func renderMCPInstallResult(w io.Writer, color bool, res MCPInstallResult) {
	title := "spacepro MCP Server Registered"
	if res.DryRun {
		title = "spacepro MCP Install Plan (Dry Run)"
	} else if res.ChangedCount == 0 {
		title = "spacepro MCP Server Already Configured"
	}
	cli.PrintHeader(w, title, color)
	cli.PrintKV(w, "Server", res.ServerName)
	cli.PrintKV(w, "Mode", res.Mode)
	cli.PrintKV(w, "Binary", fmt.Sprintf("%s (source: %s)", res.Binary, res.BinarySource))
	cli.PrintKV(w, "Changed targets", fmt.Sprintf("%d", res.ChangedCount))

	rows := make([][]string, 0, len(res.Targets))
	for _, t := range res.Targets {
		rows = append(rows, []string{
			cli.Badge(t.Status, color), t.Target, t.Action, t.ConfigPath,
		})
	}
	cli.PrintTable(w, []string{"STATUS", "TARGET", "ACTION", "CONFIG PATH"}, rows)
	for _, bp := range res.BackupPaths {
		cli.PrintKV(w, "Backup", bp)
	}
	for _, warn := range res.Warnings {
		cli.PrintWarning(w, warn, color)
	}
	if res.DryRun {
		cli.PrintHint(w, "Review the plan, then re-run without --dry-run and add --confirm (or answer y on the prompt).", color)
	} else if res.ChangedCount > 0 {
		cli.PrintHint(w, "Restart the AI agent (or open a new session) to load the server; verify with `spacepro mcp tools --json`.", color)
	}
}
