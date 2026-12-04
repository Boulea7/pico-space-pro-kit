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
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/schema"
)

// RootBuilder builds a fresh isolated Cobra command tree bound to app.
type RootBuilder func(app *cli.App) *cobra.Command

// Server exposes spacepro commands as a thin stdio JSON-RPC 2.0 MCP server.
//
// The stdio loop (ServeStdio) decouples frame reading from tool execution:
// tools/call runs in its own goroutine behind a concurrency semaphore, while
// initialize/ping/tools/list and notifications are handled on the read loop.
// Every outbound frame is serialized by frameWriter so JSON-RPC frames never
// interleave. Direct HandleMessage calls keep the synchronous in-process API
// used by unit tests and embedders.
type Server struct {
	AllowWrite bool
	BuildRoot  RootBuilder
	Runner     cli.CommandRunner
	Getenv     func(string) string
	Version    string

	// CallTimeout is the per-tool execution deadline (handler/subprocess
	// time only; queue and per-device lock wait are excluded). Zero resolves
	// to SPACEPRO_MCP_TIMEOUT or the 120s default; a tool annotation
	// (spacepro.mcp_timeout) overrides it per tool.
	CallTimeout time.Duration
	// MaxConcurrency bounds simultaneous tool calls. Zero resolves to
	// SPACEPRO_MCP_MAX_CONCURRENCY or 4; excess calls queue.
	MaxConcurrency int
	// MaxOutputBytes caps a single text result before truncation. Zero resolves
	// to SPACEPRO_MCP_MAX_OUTPUT_BYTES or 256 KiB.
	MaxOutputBytes int
	// MaxImageBytes caps an inline base64 screenshot image (default 16 MiB).
	MaxImageBytes int
	// ProgressInterval is the notifications/progress heartbeat cadence
	// (default 5s; tests shorten it).
	ProgressInterval time.Duration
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
	// Meta carries MCP request metadata such as progressToken.
	Meta map[string]any `json:"_meta,omitempty"`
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
		readonly       bool
		allowWrite     bool
		timeout        time.Duration
		maxConcurrency int
		maxOutputBytes int
	)
	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "Run stdio JSON-RPC 2.0 MCP server (defaults to --readonly)",
		Long: "Exposes spacepro subcommands over stdio MCP wrapping the exact same Cobra handlers with --json envelopes. " +
			"Mutating commands are blocked unless --allow-write is explicitly passed. " +
			"Calls run concurrently with a 120s per-call execution timeout (SPACEPRO_MCP_TIMEOUT; queue and device-lock wait excluded), a 4-call concurrency cap " +
			"(SPACEPRO_MCP_MAX_CONCURRENCY), per-device write serialization, 256KiB output truncation " +
			"(SPACEPRO_MCP_MAX_OUTPUT_BYTES), cancellation via notifications/cancelled, and progress notifications.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("readonly") && readonly && allowWrite {
				return cli.ValidationError("CONFLICTING_MCP_FLAGS", "Cannot pass both --readonly=true and --allow-write=true.")
			}
			srv := &Server{
				AllowWrite:     allowWrite,
				BuildRoot:      builder,
				Runner:         app.Runner,
				Getenv:         app.Getenv,
				Version:        app.Version,
				CallTimeout:    timeout,
				MaxConcurrency: maxConcurrency,
				MaxOutputBytes: maxOutputBytes,
			}
			return srv.ServeStdio(cmd.Context(), app.In, app.Out)
		},
	}

	serveCmd.Flags().BoolVar(&readonly, "readonly", true, "Expose read-only commands only (default)")
	serveCmd.Flags().BoolVar(&allowWrite, "allow-write", false, "Allow invoking mutating spacepro commands via MCP")
	serveCmd.Flags().Var(&durationOrSecondsFlag{dst: &timeout}, "timeout",
		"Per-tool execution timeout as a Go duration (30s, 2m) or plain seconds (180); default 120s or SPACEPRO_MCP_TIMEOUT")
	serveCmd.Flags().IntVar(&maxConcurrency, "max-concurrency", 0, "Maximum concurrent tool calls, excess queue (default 4 or SPACEPRO_MCP_MAX_CONCURRENCY)")
	serveCmd.Flags().IntVar(&maxOutputBytes, "max-output-bytes", 0, "Maximum text result bytes before truncation (default 262144 or SPACEPRO_MCP_MAX_OUTPUT_BYTES)")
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

	// countsCmd prints the single-source count truth table derived from the
	// same registry projection as `mcp tools`. It is itself CLI-only (NoMCP) so
	// it never changes the catalog it reports. `make mcp-counts` wraps it.
	countsCmd := &cobra.Command{
		Use:   "counts",
		Short: "Print the MCP tool count truth table (read-only/write/total per group)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			srv := &Server{
				AllowWrite: true,
				BuildRoot:  builder,
				Runner:     app.Runner,
				Getenv:     app.Getenv,
				Version:    app.Version,
			}
			specs, err := srv.introspectCommands()
			if err != nil {
				return cli.RuntimeError("MCP_COUNTS_FAILED", err.Error(), err)
			}
			report := CountReportFromSpecs(specs)
			payload := map[string]any{"counts": report}
			return app.WriteResult(cmd, nil, payload, func(w io.Writer, _ bool) {
				fmt.Fprint(w, report.Table())
			})
		},
	}
	cli.AnnotateReadOnly(countsCmd)
	cli.AnnotateNoMCP(countsCmd)

	mcpCmd.AddCommand(serveCmd, toolsCmd, countsCmd, newInstallCmd(app, installHooks), newStatusCmd(app, installHooks))
	root.AddCommand(mcpCmd)
}

// ServeStdio reads JSON-RPC 2.0 requests (newline-delimited or Content-Length
// framed) and writes JSON-RPC responses. The read loop stays responsive while
// tools/call executions run concurrently in goroutines.
func (s *Server) ServeStdio(ctx context.Context, in io.Reader, out io.Writer) error {
	cfg := s.config()
	loopCtx, cancelLoop := context.WithCancel(ctx)
	defer cancelLoop()

	rt := &stdioRuntime{
		srv:     s,
		cfg:     cfg,
		out:     &frameWriter{w: out},
		sem:     make(chan struct{}, cfg.maxConcurrency),
		devices: newDeviceLockSet(),
		cancels: newCallCancelRegistry(),
		ctx:     loopCtx,
	}

	reader := bufio.NewReader(in)
	var readErr error
	for {
		raw, err := readRPCFrame(reader)
		if err != nil {
			if err != io.EOF {
				readErr = err
			}
			break
		}
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		rt.handleFrame(raw)
	}

	// stdin closed or the read failed: cancel in-flight calls (which propagates
	// to their subprocesses) and wait for their framed terminal responses.
	cancelLoop()
	rt.wg.Wait()
	return readErr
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

// handleFrame dispatches one decoded wire message on the read loop.
func (rt *stdioRuntime) handleFrame(raw []byte) {
	var req rpcRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		_ = rt.out.writeJSON(&rpcResponse{
			JSONRPC: "2.0",
			Error:   &rpcError{Code: -32700, Message: "Parse error: " + err.Error()},
		})
		return
	}

	if req.ID == nil {
		if strings.HasPrefix(req.Method, "notifications/") {
			rt.handleNotification(&req)
			return
		}
		_ = rt.out.writeJSON(&rpcResponse{
			JSONRPC: "2.0",
			Error:   &rpcError{Code: -32601, Message: "Method not found: " + req.Method},
		})
		return
	}

	// Tool calls are decoupled from the read loop; all other requests are
	// cheap and answered inline so ping/list stay responsive under load.
	if req.Method == "tools/call" {
		rt.startCall(&req)
		return
	}

	resp := rt.srv.handleRequest(rt.ctx, &req)
	if resp != nil {
		_ = rt.out.writeJSON(resp)
	}
}

// handleNotification processes client notifications. Only cancellation needs
// action; all other notifications (initialized, progress, ...) are ignored.
func (rt *stdioRuntime) handleNotification(req *rpcRequest) {
	if req.Method != "notifications/cancelled" {
		return
	}
	var params struct {
		RequestID any    `json:"requestId"`
		Reason    string `json:"reason,omitempty"`
	}
	if err := json.Unmarshal(req.Params, &params); err != nil || params.RequestID == nil {
		return
	}
	rt.cancels.cancel(rpcIDKey(params.RequestID))
}

// startCall runs one tools/call in a goroutine: registry for cancellation,
// global concurrency semaphore, per-device write lock, and per-call timeout
// that starts only once the handler is ready to execute.
func (rt *stdioRuntime) startCall(req *rpcRequest) {
	params, rpcErr := parseCallParams(req.Params)
	if rpcErr != nil {
		rt.writeResponse(req.ID, nil, rpcErr)
		return
	}

	// Create the cancellation handle and register it on the read-loop
	// goroutine BEFORE launching the worker. handleFrame/handleNotification
	// run on this same loop, and the next frame (a back-to-back
	// notifications/cancelled) is read only after startCall returns, so the
	// registry entry is guaranteed to exist when the cancel is dispatched.
	// Registering inside the worker raced an already-buffered cancel frame.
	idKey := rpcIDKey(req.ID)
	callCtx, cancelCall := context.WithCancel(rt.ctx)
	rt.cancels.add(idKey, cancelCall)

	rt.wg.Add(1)
	go func() {
		defer rt.wg.Done()
		defer rt.cancels.remove(idKey)
		defer cancelCall()

		spec, rpcErr := rt.srv.resolveTool(params.Name)
		if rpcErr != nil {
			rt.writeResponse(req.ID, nil, rpcErr)
			return
		}

		// Queue and per-device lock waits respond only to client cancellation
		// (or loop shutdown); the execution timeout is created after both are
		// acquired so queueing never consumes the per-call budget.
		select {
		case rt.sem <- struct{}{}:
			defer func() { <-rt.sem }()
		case <-callCtx.Done():
			rt.writeResponse(req.ID, abortedCallResult(callCtx.Err()), nil)
			return
		}

		// Serialize mutating calls targeting the same device.
		if spec.Mutating {
			key := rt.deviceLockBucket(callCtx, *params)
			unlock, err := rt.devices.acquire(callCtx, key)
			if err != nil {
				rt.writeResponse(req.ID, abortedCallResult(callCtx.Err()), nil)
				return
			}
			defer unlock()
		}

		execCtx, cancelTimeout := context.WithTimeout(callCtx, rt.srv.timeoutFor(spec, rt.cfg))
		defer cancelTimeout()

		prog := rt.newProgress(params)
		if prog != nil {
			defer prog.stop()
		}

		result, rpcErr := rt.srv.executeResolved(execCtx, spec, *params, prog, rt.cfg)
		rt.writeResponse(req.ID, result, rpcErr)
	}()
}

func (rt *stdioRuntime) writeResponse(id any, result *callToolResult, rpcErr *rpcError) {
	_ = rt.out.writeJSON(&rpcResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
		Error:   rpcErr,
	})
}

// HandleMessage processes a single JSON-RPC 2.0 message synchronously and
// returns nil for notifications. It is the in-process/test entry point; the
// production stdio loop uses ServeStdio's concurrent runtime instead.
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

	return s.handleRequest(ctx, &req)
}

// handleRequest dispatches a request with a non-nil id.
func (s *Server) handleRequest(ctx context.Context, req *rpcRequest) *rpcResponse {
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
		params, rpcErr := parseCallParams(req.Params)
		if rpcErr != nil {
			return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: rpcErr}
		}
		result, rpcErr := s.invokeTool(ctx, *params)
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  result,
			Error:   rpcErr,
		}

	default:
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "Method not found: " + req.Method},
		}
	}
}

// invokeTool is the synchronous tools/call path used by HandleMessage:
// resolve the tool, apply its timeout, and execute the shared handler pipeline.
func (s *Server) invokeTool(parent context.Context, params callToolParams) (*callToolResult, *rpcError) {
	spec, rpcErr := s.resolveTool(params.Name)
	if rpcErr != nil {
		return nil, rpcErr
	}
	cfg := s.config()
	ctx, cancel := context.WithTimeout(parent, s.timeoutFor(spec, cfg))
	defer cancel()
	return s.executeResolved(ctx, spec, params, nil, cfg)
}

func parseCallParams(raw json.RawMessage) (*callToolParams, *rpcError) {
	var params callToolParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return nil, &rpcError{Code: -32602, Message: "Invalid params: " + err.Error()}
	}
	return &params, nil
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

// resolveTool finds an exposed MCP tool spec by its wire name.
func (s *Server) resolveTool(name string) (*schema.CommandSpec, *rpcError) {
	specs, err := s.introspectCommands()
	if err != nil {
		return nil, &rpcError{Code: -32603, Message: err.Error()}
	}
	for i := range specs {
		if specs[i].MCPToolName == name && specs[i].MCPExposed {
			return &specs[i], nil
		}
	}
	return nil, &rpcError{Code: -32602, Message: fmt.Sprintf("Unknown or non-MCP tool: %q", name)}
}

// executeResolved rebuilds the argv for the matched tool, runs the exact same
// Cobra handler tree with a fresh isolated App, and post-processes the output
// (timeout/cancel synthesis, image content, size truncation).
func (s *Server) executeResolved(ctx context.Context, matched *schema.CommandSpec, params callToolParams, prog *progressReporter, cfg mcpConfig) (*callToolResult, *rpcError) {
	if matched.Mutating && !s.AllowWrite {
		return readonlyBlockedResult(matched), nil
	}

	argv, buildErr := buildArgvFromToolCall(*matched, params.Arguments)
	if buildErr != nil {
		return nil, &rpcError{Code: -32602, Message: buildErr.Error()}
	}

	if prog != nil {
		prog.start(matched.MCPToolName)
	}

	var stdout, stderr bytes.Buffer
	callApp := s.newCallApp(&stdout, &stderr)
	root := s.BuildRoot(callApp)
	root.SetArgs(argv)
	root.SetContext(ctx)

	exitCode := cli.Execute(root, callApp)

	// A deadline or cancellation wins over any partial envelope the handler
	// managed to render; the propagated context already killed child processes.
	if err := ctx.Err(); err != nil {
		return abortedCallResult(err), nil
	}

	text := strings.TrimSpace(stdout.String())
	if text == "" {
		text = strings.TrimSpace(stderr.String())
	}

	result := &callToolResult{
		Content: []map[string]any{textContent(text)},
		IsError: exitCode != cli.ExitOK,
	}

	// Image enrichment parses the intact Envelope before text truncation.
	s.appendImageContent(result, text, cfg.maxImageBytes)

	if capped, truncated := truncateText(text, cfg.maxOutputBytes); truncated {
		result.Content[0]["text"] = capped
	}
	return result, nil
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
		// The device selector also drives the per-device lock bucket; a
		// non-string value must be rejected as invalid params instead of
		// falling back to ADB_SERIAL while argv passes fmt.Sprint(val).
		if k == "device" {
			device, ok := val.(string)
			if !ok {
				return nil, fmt.Errorf("argument %q must be a string (ADB serial or host:port)", k)
			}
			argv = append(argv, "--device", device)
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
