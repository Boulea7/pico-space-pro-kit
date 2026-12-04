package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/schema"
)

// RootBuilder builds a fresh isolated Cobra command tree bound to app.
type RootBuilder func(app *cli.App) *cobra.Command

// Server exposes spacepro commands as a thin stdio JSON-RPC 2.0 MCP server.
type Server struct {
	AllowWrite bool
	BuildRoot  RootBuilder
	Runner     cli.CommandRunner
	Getenv     func(string) string
	Version    string
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type mcpTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations map[string]any `json:"annotations,omitempty"`
}

type callToolParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments,omitempty"`
}

type callToolResult struct {
	Content []map[string]any `json:"content"`
	IsError bool             `json:"isError"`
}

// RegisterMCPCommands attaches `spacepro mcp serve [--readonly|--allow-write]`,
// `spacepro mcp tools`, and `spacepro mcp install` to root.
func RegisterMCPCommands(root *cobra.Command, app *cli.App, builder RootBuilder) {
	RegisterMCPCommandsWithHooks(root, app, builder, InstallHooks{})
}

// RegisterMCPCommandsWithHooks attaches the mcp command tree with injectable
// install hooks (offline tests point HomeDir/FS at t.TempDir()).
func RegisterMCPCommandsWithHooks(root *cobra.Command, app *cli.App, builder RootBuilder, installHooks InstallHooks) {
	mcpCmd := cli.NewGroupCommand(
		"mcp",
		"Thin stdio JSON-RPC 2.0 MCP server wrapping spacepro handlers",
		"",
	)

	var (
		readonly   bool
		allowWrite bool
	)
	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "Run stdio JSON-RPC 2.0 MCP server (defaults to --readonly)",
		Long:  "Exposes spacepro subcommands over stdio MCP wrapping the exact same Cobra handlers with --json envelopes. Mutating commands are blocked unless --allow-write is explicitly passed.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("readonly") && readonly && allowWrite {
				return cli.ValidationError("CONFLICTING_MCP_FLAGS", "Cannot pass both --readonly=true and --allow-write=true.")
			}
			srv := &Server{
				AllowWrite: allowWrite,
				BuildRoot:  builder,
				Runner:     app.Runner,
				Getenv:     app.Getenv,
				Version:    app.Version,
			}
			return srv.ServeStdio(cmd.Context(), app.In, app.Out)
		},
	}

	serveCmd.Flags().BoolVar(&readonly, "readonly", true, "Expose read-only commands only (default)")
	serveCmd.Flags().BoolVar(&allowWrite, "allow-write", false, "Allow invoking mutating spacepro commands via MCP")
	cli.AnnotateReadOnly(serveCmd)
	cli.AnnotateNoMCP(serveCmd)

	var listAllowWrite bool
	toolsCmd := &cobra.Command{
		Use:   "tools",
		Short: "List all structured MCP tools exposed by `spacepro mcp serve`",
		RunE: func(cmd *cobra.Command, _ []string) error {
			srv := &Server{
				AllowWrite: listAllowWrite,
				BuildRoot:  builder,
				Runner:     app.Runner,
				Getenv:     app.Getenv,
				Version:    app.Version,
			}
			tools, err := srv.listTools()
			if err != nil {
				return cli.RuntimeError("MCP_TOOLS_LIST_FAILED", err.Error(), err)
			}
			payload := map[string]any{
				"allow_write": listAllowWrite,
				"count":       len(tools),
				"tools":       tools,
			}
			return app.WriteResult(cmd, nil, payload, func(w io.Writer, color bool) {
				mode := "readonly"
				if listAllowWrite {
					mode = "allow-write"
				}
				cli.PrintHeader(w, fmt.Sprintf("spacepro MCP Tools (%s, %d tools)", mode, len(tools)), color)
				rows := make([][]string, 0, len(tools))
				for _, t := range tools {
					access := "read"
					if ro, ok := t.Annotations["readOnlyHint"].(bool); ok && !ro {
						access = "write"
					}
					rows = append(rows, []string{t.Name, access, t.Description})
				}
				cli.PrintTable(w, []string{"TOOL NAME", "ACCESS", "DESCRIPTION"}, rows)
			})
		},
	}
	toolsCmd.Flags().BoolVar(&listAllowWrite, "allow-write", false, "Include mutating write tools in the listing")
	cli.AnnotateReadOnly(toolsCmd)
	cli.AnnotateNoMCP(toolsCmd)

	mcpCmd.AddCommand(serveCmd, toolsCmd, newInstallCmd(app, installHooks))
	root.AddCommand(mcpCmd)
}

// ServeStdio reads JSON-RPC 2.0 requests (newline-delimited or Content-Length framed) and writes JSON-RPC responses.
func (s *Server) ServeStdio(ctx context.Context, in io.Reader, out io.Writer) error {
	reader := bufio.NewReader(in)
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		raw, err := readRPCFrame(reader)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		resp := s.HandleMessage(ctx, raw)
		if resp == nil {
			continue
		}
		encoded, err := json.Marshal(resp)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(out, string(encoded)); err != nil {
			return err
		}
	}
}

func readRPCFrame(r *bufio.Reader) ([]byte, error) {
	line, err := r.ReadString('\n')
	if err != nil && len(line) == 0 {
		return nil, err
	}
	trimmed := strings.TrimSpace(line)
	// Support optional LSP-style Content-Length framing if a client uses it.
	if strings.HasPrefix(strings.ToLower(trimmed), "content-length:") {
		lengthStr := strings.TrimSpace(strings.SplitN(trimmed, ":", 2)[1])
		n, perr := strconv.Atoi(lengthStr)
		if perr != nil || n < 0 {
			return nil, fmt.Errorf("invalid Content-Length: %q", trimmed)
		}
		// Consume remaining headers until blank line.
		for {
			hdr, herr := r.ReadString('\n')
			if herr != nil {
				return nil, herr
			}
			if strings.TrimSpace(hdr) == "" {
				break
			}
		}
		buf := make([]byte, n)
		if _, rerr := io.ReadFull(r, buf); rerr != nil {
			return nil, rerr
		}
		return buf, nil
	}
	return []byte(trimmed), nil
}

// HandleMessage processes a single JSON-RPC 2.0 message and returns nil for notifications.
func (s *Server) HandleMessage(ctx context.Context, raw []byte) *rpcResponse {
	var req rpcRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return &rpcResponse{
			JSONRPC: "2.0",
			Error:   &rpcError{Code: -32700, Message: "Parse error: " + err.Error()},
		}
	}

	// Notifications have no ID and receive no response.
	if req.ID == nil && strings.HasPrefix(req.Method, "notifications/") {
		return nil
	}

	switch req.Method {
	case "initialize":
		ver := s.Version
		if ver == "" {
			ver = "0.3.0"
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]any{
					"tools": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    "spacepro",
					"version": ver,
				},
			},
		}

	case "ping":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{},
		}

	case "tools/list":
		tools, err := s.listTools()
		if err != nil {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32603, Message: err.Error()},
			}
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"tools": tools,
			},
		}

	case "tools/call":
		var params callToolParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32602, Message: "Invalid params: " + err.Error()},
			}
		}
		result, rpcErr := s.callTool(ctx, params)
		if rpcErr != nil {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   rpcErr,
			}
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  result,
		}

	default:
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "Method not found: " + req.Method},
		}
	}
}

func (s *Server) introspectCommands() ([]schema.CommandSpec, error) {
	if s.BuildRoot == nil {
		return nil, fmt.Errorf("MCP server BuildRoot is nil")
	}
	probeApp := s.newCallApp(&bytes.Buffer{}, &bytes.Buffer{})
	root := s.BuildRoot(probeApp)
	doc, err := schema.BuildDocument(root, "")
	if err != nil {
		return nil, err
	}
	return doc.Commands, nil
}

func (s *Server) listTools() ([]mcpTool, error) {
	specs, err := s.introspectCommands()
	if err != nil {
		return nil, err
	}
	tools := make([]mcpTool, 0, len(specs))
	for _, spec := range specs {
		if !spec.MCPExposed {
			continue
		}
		if spec.Mutating && !s.AllowWrite {
			continue
		}
		tools = append(tools, mcpTool{
			Name:        spec.MCPToolName,
			Description: spec.Short,
			InputSchema: spec.InputSchema,
			Annotations: map[string]any{
				"readOnlyHint":    !spec.Mutating,
				"destructiveHint": spec.RequiresConfirm,
				"idempotentHint":  !spec.Mutating,
			},
		})
	}
	return tools, nil
}

func (s *Server) callTool(ctx context.Context, params callToolParams) (*callToolResult, *rpcError) {
	specs, err := s.introspectCommands()
	if err != nil {
		return nil, &rpcError{Code: -32603, Message: err.Error()}
	}

	var matched *schema.CommandSpec
	for i := range specs {
		if specs[i].MCPToolName == params.Name && specs[i].MCPExposed {
			matched = &specs[i]
			break
		}
	}
	if matched == nil {
		return nil, &rpcError{Code: -32602, Message: fmt.Sprintf("Unknown or non-MCP tool: %q", params.Name)}
	}
	if matched.Mutating && !s.AllowWrite {
		errEnv := cli.Envelope{
			OK:            false,
			SchemaVersion: cli.SchemaVersion,
			Command:       matched.Path,
			Error: &cli.ErrorDetail{
				Code:               "MCP_READONLY_BLOCKED",
				Category:           cli.CategoryAuthConfirm,
				Message:            fmt.Sprintf("Tool %q is mutating and blocked while MCP server runs in --readonly mode.", matched.MCPToolName),
				RequiresUserAction: true,
				Remediation:        "Restart the MCP server with `spacepro mcp serve --allow-write` to permit mutating commands.",
			},
		}
		b, _ := json.Marshal(errEnv)
		return &callToolResult{
			Content: []map[string]any{{"type": "text", "text": string(b)}},
			IsError: true,
		}, nil
	}

	argv, buildErr := buildArgvFromToolCall(*matched, params.Arguments)
	if buildErr != nil {
		return nil, &rpcError{Code: -32602, Message: buildErr.Error()}
	}

	var stdout, stderr bytes.Buffer
	callApp := s.newCallApp(&stdout, &stderr)
	root := s.BuildRoot(callApp)
	root.SetArgs(argv)
	root.SetContext(ctx)

	exitCode := cli.Execute(root, callApp)
	text := strings.TrimSpace(stdout.String())
	if text == "" {
		text = strings.TrimSpace(stderr.String())
	}
	return &callToolResult{
		Content: []map[string]any{{"type": "text", "text": text}},
		IsError: exitCode != cli.ExitOK,
	}, nil
}

func (s *Server) newCallApp(out, errOut io.Writer) *cli.App {
	runner := s.Runner
	if runner == nil {
		runner = cli.OSRunner{}
	}
	getenv := s.Getenv
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	ver := s.Version
	if ver == "" {
		ver = "0.3.0"
	}
	return &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         out,
		ErrOut:      errOut,
		Getenv:      getenv,
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     ver,
	}
}

func buildArgvFromToolCall(spec schema.CommandSpec, arguments map[string]any) ([]string, error) {
	argv := strings.Fields(spec.Path)
	argv = append(argv, "--json")

	if len(arguments) == 0 {
		return argv, nil
	}

	allowedFlags := map[string]string{
		"device":  "string",
		"dry_run": "bool",
		"confirm": "bool",
	}
	for _, f := range spec.Flags {
		allowedFlags[f.Name] = f.Type
	}

	keys := make([]string, 0, len(arguments))
	for k := range arguments {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var posArgs []string
	for _, k := range keys {
		val := arguments[k]
		if k == "args" {
			slice, ok := val.([]any)
			if !ok {
				return nil, fmt.Errorf("argument 'args' must be an array of strings")
			}
			for _, item := range slice {
				posArgs = append(posArgs, fmt.Sprint(item))
			}
			continue
		}
		flagType, ok := allowedFlags[k]
		if !ok {
			return nil, fmt.Errorf("unknown argument %q for tool %q", k, spec.MCPToolName)
		}
		flagName := k
		if k == "dry_run" {
			flagName = "dry-run"
		}
		switch flagType {
		case "bool":
			bv, ok := val.(bool)
			if !ok {
				return nil, fmt.Errorf("argument %q must be boolean", k)
			}
			argv = append(argv, fmt.Sprintf("--%s=%t", flagName, bv))
		case "stringSlice", "stringArray":
			slice, ok := val.([]any)
			if !ok {
				return nil, fmt.Errorf("argument %q must be an array", k)
			}
			for _, item := range slice {
				argv = append(argv, "--"+flagName, fmt.Sprint(item))
			}
		default:
			argv = append(argv, "--"+flagName, fmt.Sprint(val))
		}
	}

	argv = append(argv, posArgs...)
	return argv, nil
}
