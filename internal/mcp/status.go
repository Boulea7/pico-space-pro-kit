package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// MCPStatusTarget is the mount state of the spacepro server key in one agent
// config file.
type MCPStatusTarget struct {
	Target     string `json:"target"`
	Label      string `json:"label"`
	Format     string `json:"format"` // json | toml
	ConfigPath string `json:"config_path"`

	ConfigExists bool   `json:"config_exists"`
	Registered   bool   `json:"registered"`
	ServerName   string `json:"server_name"`

	// Registered entry as written in the config.
	Command string   `json:"command,omitempty"`
	Args    []string `json:"args,omitempty"`
	Mode    string   `json:"mode,omitempty"` // readonly | allow-write | custom

	// Drift detection against the binary this status run would register.
	MatchesCurrentBinary bool `json:"matches_current_binary"`

	// Optional handshake smoke (`--probe`).
	Probed      bool             `json:"probed,omitempty"`
	Healthy     *bool            `json:"healthy,omitempty"`
	ProbeReport *HandshakeReport `json:"probe_report,omitempty"`
	ProbeError  string           `json:"probe_error,omitempty"`

	// Non-fatal inspection problems (unreadable file, corrupt config).
	ReadError  string `json:"read_error,omitempty"`
	ParseError string `json:"parse_error,omitempty"`
}

// MCPStatusResult is the Envelope data payload for `spacepro mcp status`.
type MCPStatusResult struct {
	ServerName    string            `json:"server_name"`
	CurrentBinary string            `json:"current_binary"`
	BinarySource  string            `json:"binary_source"`
	Probe         bool              `json:"probe"`
	Targets       []MCPStatusTarget `json:"targets"`

	ConfiguredCount int `json:"configured_count"`
	RegisteredCount int `json:"registered_count"`
	DriftCount      int `json:"drift_count"`
	ProbedCount     int `json:"probed_count"`
	HealthyCount    int `json:"healthy_count"`
	UnhealthyCount  int `json:"unhealthy_count"`

	// AgentTools carries the optional view of mounts performed by the official
	// pico-cli `setup --agent-tool` path. It is populated only when the
	// assembly wires an AgentToolInspector (the B-zone internal/picocli adapter,
	// T36); nil in the default A-zone wiring.
	AgentTools     []AgentToolMount `json:"agent_tools,omitempty"`
	AgentToolError string           `json:"agent_tool_error,omitempty"`

	NextCommands []string `json:"next_commands,omitempty"`
}

// AgentToolMount is one agent mount reported by the official pico-cli
// agent-tool integration. The shape is the cross-zone contract consumed by
// `mcp status`; the B-zone picocli adapter owns detection and parsing.
type AgentToolMount struct {
	Agent      string `json:"agent"`
	ConfigPath string `json:"config_path,omitempty"`
	Registered bool   `json:"registered"`
	Detail     string `json:"detail,omitempty"`
}

// AgentToolInspector is the optional seam for the official pico-cli
// `setup --agent-tool` mount surface (T36/B zone). A nil inspector skips the
// section; a failing inspection is reported as AgentToolError without failing
// the status command.
type AgentToolInspector interface {
	InspectAgentTools(ctx context.Context) ([]AgentToolMount, error)
}

// statusTargetIDs is the full mount surface inspected by `mcp status`: the
// Claude Code user config, the team-shared project .mcp.json scope, and the
// six external agent integrations (Claude Code user scope, Cursor, Claude
// Desktop, Codex, Antigravity, Gemini).
var statusTargetIDs = []string{
	installTargetClaudeCode,
	installTargetProject,
	installTargetCursor,
	installTargetClaudeDesktop,
	installTargetCodex,
	installTargetAntigravity,
	installTargetGemini,
}

// resolveStatusTargets resolves `mcp status --target`; with no selector it
// returns every known config surface (read-only inspection must not default to
// a single agent the way install defaults to claude-code).
func resolveStatusTargets(h InstallHooks, targetSpec, configPath string) ([]installTarget, error) {
	if p := strings.TrimSpace(configPath); p != "" {
		return resolveInstallTargets(h, "", p)
	}
	spec := strings.TrimSpace(targetSpec)
	home, cwd := h.home(), h.cwd()

	expand := func(names []string) ([]installTarget, error) {
		var targets []installTarget
		seen := map[string]bool{}
		add := func(t installTarget) {
			if seen[t.ID] {
				return
			}
			seen[t.ID] = true
			targets = append(targets, t)
		}
		for _, name := range names {
			name = strings.ToLower(strings.TrimSpace(name))
			if name == "" {
				continue
			}
			if name == installTargetAll {
				for _, id := range statusTargetIDs {
					if t, ok := targetForID(id, h.GOOS, home, cwd); ok {
						add(t)
					}
				}
				continue
			}
			t, ok := targetForID(name, h.GOOS, home, cwd)
			if !ok {
				return nil, cli.ValidationError(
					"INVALID_STATUS_TARGET",
					fmt.Sprintf("Unsupported MCP status target %q.", name),
				).WithRemediation(
					"Valid targets: " + strings.Join(installTargetNames, ", ") + "; or pass --config <path> for any JSON/TOML client config.",
				).WithNextCommands("spacepro mcp status --help")
			}
			add(t)
		}
		if len(targets) == 0 {
			return nil, cli.ValidationError("INVALID_STATUS_TARGET", "No MCP status target selected.")
		}
		return targets, nil
	}

	if spec == "" {
		return expand(statusTargetIDs)
	}
	return expand(strings.Split(spec, ","))
}

// inspectMCPServerConfig extracts the named server entry from one config file.
func inspectMCPServerConfig(t installTarget, name string, raw []byte) (command string, args []string, found bool, mode string, err error) {
	if t.Format == installFormatTOML {
		command, args, found, err = inspectCodexServerBlock(string(raw), name)
	} else {
		command, args, found, err = inspectJSONServer(raw, name)
	}
	if err != nil {
		return "", nil, false, "", err
	}
	return command, args, found, modeFromServeArgs(args), nil
}

// inspectJSONServer reads mcpServers.<name> from a JSON client config.
func inspectJSONServer(raw []byte, name string) (string, []string, bool, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return "", nil, false, err
	}
	servers, _ := doc["mcpServers"].(map[string]any)
	entry, ok := servers[name].(map[string]any)
	if !ok {
		return "", nil, false, nil
	}
	command, _ := entry["command"].(string)
	var args []string
	if rawArgs, ok := entry["args"].([]any); ok {
		for _, a := range rawArgs {
			if s, ok := a.(string); ok {
				args = append(args, s)
			}
		}
	}
	return command, args, true, nil
}

// inspectCodexServerBlock reads command/args from the exact
// [mcp_servers.<name>] TOML table (same table-boundary rule as the merger).
func inspectCodexServerBlock(existing, name string) (string, []string, bool, error) {
	header := "[mcp_servers." + name + "]"
	lines := strings.Split(strings.TrimSuffix(existing, "\n"), "\n")
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(strings.TrimSuffix(line, "\r")) == header {
			start = i
			break
		}
	}
	if start == -1 {
		return "", nil, false, nil
	}
	end := len(lines)
	for j := start + 1; j < len(lines); j++ {
		trimmed := strings.TrimSpace(strings.TrimSuffix(lines[j], "\r"))
		if strings.HasPrefix(trimmed, "[") {
			end = j
			break
		}
	}
	var command string
	var args []string
	for _, line := range lines[start+1 : end] {
		trimmed := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		key, val, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "command":
			if u, err := strconv.Unquote(strings.TrimSpace(val)); err == nil {
				command = u
			} else {
				command = strings.TrimSpace(val)
			}
		case "args":
			args = parseTOMLStringArray(strings.TrimSpace(val))
		}
	}
	return command, args, true, nil
}

// parseTOMLStringArray parses a simple ["a", "b"] array of quoted strings.
func parseTOMLStringArray(val string) []string {
	val = strings.TrimSpace(val)
	val = strings.TrimPrefix(val, "[")
	val = strings.TrimSuffix(val, "]")
	var out []string
	for _, part := range strings.Split(val, ",") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if u, err := strconv.Unquote(p); err == nil {
			out = append(out, u)
		} else {
			out = append(out, p)
		}
	}
	return out
}

// modeFromServeArgs classifies the registered argv. `spacepro mcp serve`
// defaults to readonly when neither flag is present (the --readonly flag
// defaults to true), so a bare serve entry is reported as readonly.
func modeFromServeArgs(args []string) string {
	hasServe := false
	for _, a := range args {
		if a == "serve" {
			hasServe = true
		}
		if a == "--allow-write" || strings.HasPrefix(a, "--allow-write=") {
			return "allow-write"
		}
	}
	if hasServe {
		return "readonly"
	}
	return "custom"
}

// sameRegisteredBinary reports whether the config's command path identifies
// the same spacepro binary as the one this run would register. Absolute paths
// are cleaned; a bare command is resolved through the runner's PATH lookup.
func sameRegisteredBinary(registered, current string, runner cli.CommandRunner) bool {
	registered = strings.TrimSpace(registered)
	current = strings.TrimSpace(current)
	if registered == "" || current == "" {
		return false
	}
	if registered == current {
		return true
	}
	ra, errR := filepath.Abs(registered)
	ca, errC := filepath.Abs(current)
	if errR == nil && errC == nil && filepath.Clean(ra) == filepath.Clean(ca) {
		return true
	}
	if !strings.Contains(registered, string(filepath.Separator)) && runner != nil {
		if resolved, err := runner.LookPath(registered); err == nil {
			if rp, err := filepath.Abs(resolved); err == nil && errC == nil && filepath.Clean(rp) == filepath.Clean(ca) {
				return true
			}
		}
	}
	return false
}

// newStatusCmd builds `spacepro mcp status`.
func newStatusCmd(app *cli.App, hooks InstallHooks) *cobra.Command {
	hooks = hooks.withDefaults()

	var (
		targetFlag   string
		configFlag   string
		nameFlag     string
		binaryFlag   string
		probe        bool
		probeTimeout time.Duration
	)

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show where the spacepro MCP server is mounted across local AI-agent configs and verify the handshake",
		Long: "Read-only mount audit for the same config surfaces `spacepro mcp install` writes:\n" +
			"  claude-code      ~/.claude.json (top-level mcpServers, user scope)\n" +
			"  project          ./.mcp.json in the current directory (team-shared)\n" +
			"  cursor           ~/.cursor/mcp.json\n" +
			"  claude-desktop   Claude Desktop config (platform path)\n" +
			"  codex            ~/.codex/config.toml ([mcp_servers.spacepro])\n" +
			"  antigravity      ~/.gemini/antigravity/mcp_config.json\n" +
			"  gemini           ~/.gemini/config/mcp_config.json\n\n" +
			"For every surface it reports whether the server key exists, the registered\n" +
			"command/mode, and whether that command matches the binary this build would\n" +
			"register (drift detection). With --probe it spawns each registered server and\n" +
			"performs the initialize/ping/tools-list handshake smoke. The command never\n" +
			"writes config and is not exposed as an MCP tool. Pair it with\n" +
			"`spacepro skill export --target all` to also install the agent guidance files.",
		Args: cobra.NoArgs,
		Example: "  spacepro mcp status --json\n" +
			"  spacepro mcp status --target claude-code,codex --probe\n" +
			"  spacepro mcp status --probe --probe-timeout 10s",
		RunE: func(cmd *cobra.Command, _ []string) error {
			name := strings.TrimSpace(nameFlag)
			if !serverNameRe.MatchString(name) {
				return cli.ValidationError("INVALID_MCP_SERVER_NAME",
					fmt.Sprintf("Invalid --name %q: use 1..64 letters, digits, '-' or '_', starting with a letter or digit.", nameFlag))
			}
			targets, err := resolveStatusTargets(hooks, targetFlag, configFlag)
			if err != nil {
				return err
			}
			currentBinary, source, binWarnings := resolveInstallBinary(hooks, binaryFlag, app.Getenv)
			timeout := probeTimeout
			if timeout <= 0 {
				timeout = hooks.ProbeTimeout
			}

			res := MCPStatusResult{
				ServerName:    name,
				CurrentBinary: currentBinary,
				BinarySource:  source,
				Probe:         probe,
				Targets:       make([]MCPStatusTarget, 0, len(targets)),
			}

			for _, t := range targets {
				st := MCPStatusTarget{
					Target:     t.ID,
					Label:      t.Label,
					Format:     t.Format,
					ConfigPath: t.Path,
					ServerName: name,
				}
				raw, readErr := hooks.ReadFile(t.Path)
				if readErr != nil {
					if !os.IsNotExist(readErr) {
						st.ReadError = readErr.Error()
					}
					res.Targets = append(res.Targets, st)
					continue
				}
				st.ConfigExists = true
				res.ConfiguredCount++

				command, args, found, mode, perr := inspectMCPServerConfig(t, name, raw)
				if perr != nil {
					st.ParseError = perr.Error()
					res.Targets = append(res.Targets, st)
					continue
				}
				if !found {
					res.Targets = append(res.Targets, st)
					continue
				}

				st.Registered = true
				st.Command = command
				st.Args = args
				st.Mode = mode
				st.MatchesCurrentBinary = sameRegisteredBinary(command, currentBinary, app.Runner)
				res.RegisteredCount++
				if !st.MatchesCurrentBinary {
					res.DriftCount++
				}

				if probe {
					st.Probed = true
					res.ProbedCount++
					report, perr := hooks.Probe.Probe(cmd.Context(), command, args, timeout)
					healthy := perr == nil
					st.Healthy = &healthy
					if perr != nil {
						st.ProbeError = perr.Error()
						res.UnhealthyCount++
					} else {
						st.ProbeReport = report
						res.HealthyCount++
					}
				}
				res.Targets = append(res.Targets, st)
			}

			// Optional cross-zone seam: official pico-cli agent-tool mounts.
			if hooks.AgentTools != nil {
				mounts, aErr := hooks.AgentTools.InspectAgentTools(cmd.Context())
				if aErr != nil {
					res.AgentToolError = aErr.Error()
				} else {
					res.AgentTools = mounts
				}
			}

			res.NextCommands = buildStatusNextCommands(res)
			render := func(w io.Writer, color bool) {
				renderMCPStatusResult(w, color, res, binWarnings)
			}
			return app.WriteResult(cmd, nil, res, render)
		},
	}

	cmd.Flags().StringVar(&targetFlag, "target", "",
		"Config target(s) to inspect, comma-separated (default: all known surfaces): claude-code | project | cursor | claude-desktop | codex | antigravity | gemini | all")
	cmd.Flags().StringVar(&configFlag, "config", "",
		"Inspect this exact config file instead of named targets (JSON mcpServers, or Codex TOML when the extension is .toml)")
	cmd.Flags().StringVar(&nameFlag, "name", "spacepro",
		"MCP server key name to look for in mcpServers / [mcp_servers.<name>]")
	cmd.Flags().StringVar(&binaryFlag, "binary", "",
		"spacepro binary path used for drift comparison (default: running executable, ./bin/spacepro, or SPACEPRO_BINARY)")
	cmd.Flags().BoolVar(&probe, "probe", false,
		"Spawn each registered server and verify the initialize/ping/tools-list handshake")
	cmd.Flags().Var(&durationOrSecondsFlag{dst: &probeTimeout}, "probe-timeout",
		"Per-server handshake timeout as a Go duration (5s) or plain seconds (10); default 5s")

	cli.AnnotateReadOnly(cmd)
	cli.AnnotateNoMCP(cmd)
	return cmd
}

// buildStatusNextCommands produces actionable follow-ups from the audit.
func buildStatusNextCommands(res MCPStatusResult) []string {
	var next []string
	if res.RegisteredCount == 0 {
		next = append(next, "spacepro mcp install --target all --dry-run --json")
		next = append(next, "spacepro mcp install --target claude-code --confirm")
	} else if res.DriftCount > 0 {
		next = append(next, "spacepro mcp install --target all --binary <path-to-spacepro> --confirm")
	}
	if res.Probe && res.UnhealthyCount > 0 {
		next = append(next, "Inspect the reported probe_error; run the registered command directly to see its stderr")
	}
	next = append(next, "spacepro mcp tools --json")
	next = append(next, "spacepro skill export --target all")
	return next
}

// renderMCPStatusResult renders the human TTY view; JSON consumers use Envelope.
func renderMCPStatusResult(w io.Writer, color bool, res MCPStatusResult, warnings []string) {
	cli.PrintHeader(w, "spacepro MCP Agent Mount Status", color)
	cli.PrintKV(w, "Server", res.ServerName)
	cli.PrintKV(w, "Current binary", fmt.Sprintf("%s (source: %s)", res.CurrentBinary, res.BinarySource))
	cli.PrintKV(w, "Registered surfaces", fmt.Sprintf("%d/%d configs", res.RegisteredCount, len(res.Targets)))
	if res.DriftCount > 0 {
		cli.PrintKV(w, "Binary drift", fmt.Sprintf("%d registered entry/entries point elsewhere", res.DriftCount))
	}
	if res.Probe {
		cli.PrintKV(w, "Handshake", fmt.Sprintf("%d healthy, %d unhealthy of %d probed", res.HealthyCount, res.UnhealthyCount, res.ProbedCount))
	}

	rows := make([][]string, 0, len(res.Targets))
	for _, t := range res.Targets {
		status := "missing"
		switch {
		case t.ReadError != "" || t.ParseError != "":
			status = "error"
		case t.Registered:
			status = "registered"
		case t.ConfigExists:
			status = "absent"
		}
		binaryState := "-"
		if t.Registered {
			if t.MatchesCurrentBinary {
				binaryState = "matches"
			} else {
				binaryState = "drift"
			}
		}
		probeState := "-"
		if t.Probed {
			switch {
			case t.Healthy != nil && *t.Healthy && t.ProbeReport != nil:
				probeState = fmt.Sprintf("healthy %s tools=%d", t.ProbeReport.ServerVersion, t.ProbeReport.ToolCount)
			case t.ProbeError != "":
				probeState = "unhealthy: " + truncateForMessage(t.ProbeError, 80)
			default:
				probeState = "unhealthy"
			}
		}
		mode := t.Mode
		if mode == "" {
			mode = "-"
		}
		rows = append(rows, []string{
			cli.Badge(status, color), t.Target, mode, binaryState, probeState, t.ConfigPath,
		})
	}
	cli.PrintTable(w, []string{"STATUS", "TARGET", "MODE", "BINARY", "HANDSHAKE", "CONFIG PATH"}, rows)

	if len(res.AgentTools) > 0 || res.AgentToolError != "" {
		cli.PrintHeader(w, "Official pico-cli agent-tool mounts", color)
		if res.AgentToolError != "" {
			cli.PrintWarning(w, "agent-tool inspection failed: "+res.AgentToolError, color)
		}
		atRows := make([][]string, 0, len(res.AgentTools))
		for _, m := range res.AgentTools {
			state := "missing"
			if m.Registered {
				state = "registered"
			}
			detail := m.Detail
			if detail == "" {
				detail = m.ConfigPath
			}
			atRows = append(atRows, []string{cli.Badge(state, color), m.Agent, detail})
		}
		cli.PrintTable(w, []string{"STATUS", "AGENT", "DETAIL"}, atRows)
	}

	for _, t := range res.Targets {
		if t.ReadError != "" {
			cli.PrintWarning(w, fmt.Sprintf("%s: cannot read config: %s", t.Target, t.ReadError), color)
		}
		if t.ParseError != "" {
			cli.PrintWarning(w, fmt.Sprintf("%s: config parse failed: %s", t.Target, t.ParseError), color)
		}
		if t.Registered && !t.MatchesCurrentBinary {
			cli.PrintWarning(w, fmt.Sprintf("%s registers %q but this build resolves to %q", t.Target, t.Command, res.CurrentBinary), color)
		}
		if t.ProbeError != "" {
			cli.PrintWarning(w, fmt.Sprintf("%s handshake failed: %s", t.Target, t.ProbeError), color)
		}
	}
	for _, warn := range warnings {
		cli.PrintWarning(w, warn, color)
	}
	if res.RegisteredCount == 0 {
		cli.PrintHint(w, "No agent config registers the server yet; preview with `spacepro mcp install --dry-run`, then apply with --confirm.", color)
	} else {
		cli.PrintHint(w, "Restart the AI agent (or open a new session) after install/update; run `spacepro mcp status --probe` to verify the handshake.", color)
	}
}
