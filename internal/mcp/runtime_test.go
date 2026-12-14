package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/xr"
)

// Synthetic headset identities for lock-canonicalization tests, following the
// repo convention of split fragments (see internal/adb/adb_test.go). The
// concatenated runtime values never appear as contiguous literals, so the
// public zero-leak audit (scripts/zero-leak-audit.sh) stays green.
var (
	testCanonicalSerial = "PB" + "3110" + "MCPLOCK01"
	testCanonicalWiFi   = "192.168." + "10.20:5555"
)

// buildSlowTestRoot registers deterministic test-only tools whose runners are
// fully controlled by FakeRunner handlers, so concurrency/timeout/cancel
// behavior can be exercised without any device or real subprocess.
func buildSlowTestRoot(app *cli.App) *cobra.Command {
	root := cli.NewRootCommand(app)

	slow := &cobra.Command{
		Use:   "slow",
		Short: "Test-only slow read tool",
		RunE: func(cmd *cobra.Command, _ []string) error {
			blobSize, _ := cmd.Flags().GetInt("blob-size")
			if _, err := app.Runner.Run(cmd.Context(), "slow-cmd"); err != nil {
				return err
			}
			return app.WriteResult(cmd, nil, map[string]any{
				"ok":   true,
				"blob": strings.Repeat("Z", blobSize),
			}, nil)
		},
	}
	slow.Flags().Int("blob-size", 0, "Test blob size")
	cli.AnnotateReadOnly(slow)
	root.AddCommand(slow)

	writeSlow := &cobra.Command{
		Use:   "write-slow",
		Short: "Test-only slow mutating tool",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if _, err := app.Runner.Run(cmd.Context(), "write-cmd", "--device", app.DeviceSerial()); err != nil {
				return err
			}
			return app.WriteResult(cmd, nil, map[string]any{"written": true, "device": app.DeviceSerial()}, nil)
		},
	}
	cli.AnnotateMutating(writeSlow, false)
	root.AddCommand(writeSlow)

	metaSlow := &cobra.Command{
		Use:   "meta-slow",
		Short: "Test-only tool with a per-tool MCP timeout annotation",
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := app.Runner.Run(cmd.Context(), "meta-cmd")
			return err
		},
	}
	cli.AnnotateReadOnly(metaSlow)
	metaSlow.Annotations[cli.AnnotationMCPTimeout] = "1"
	root.AddCommand(metaSlow)

	return root
}

func buildMCPTestRootWithXR(app *cli.App) *cobra.Command {
	root := buildMCPTestRoot(app)
	xr.RegisterXRCommands(root, app)
	return root
}

// wireFrame is the decoded shape of any JSON-RPC frame read from the harness.
type wireFrame struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// mcpHarness drives ServeStdio over io.Pipe and records every wire frame.
type mcpHarness struct {
	t      *testing.T
	srv    *Server
	inW    *io.PipeWriter
	outR   *io.PipeReader
	done   chan error
	ctx    context.Context
	cancel context.CancelFunc

	mu       sync.Mutex
	all      []wireFrame
	rawLines []string
	signal   chan struct{}
}

func startMCPHarness(t *testing.T, srv *Server) *mcpHarness {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	h := &mcpHarness{
		t:      t,
		srv:    srv,
		inW:    inW,
		outR:   outR,
		done:   make(chan error, 1),
		ctx:    ctx,
		cancel: cancel,
		signal: make(chan struct{}, 1),
	}
	go func() { h.done <- srv.ServeStdio(ctx, inR, outW) }()
	go func() {
		sc := bufio.NewScanner(outR)
		sc.Buffer(make([]byte, 64*1024), 32*1024*1024)
		for sc.Scan() {
			line := sc.Text()
			var f wireFrame
			_ = json.Unmarshal([]byte(line), &f)
			h.mu.Lock()
			h.rawLines = append(h.rawLines, line)
			h.all = append(h.all, f)
			h.mu.Unlock()
			select {
			case h.signal <- struct{}{}:
			default:
			}
		}
	}()
	return h
}

func (h *mcpHarness) sendJSON(t *testing.T, v any) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal frame: %v", err)
	}
	if _, err := h.inW.Write(append(b, '\n')); err != nil {
		t.Fatalf("write frame: %v", err)
	}
}

func (h *mcpHarness) call(id int, name string, args map[string]any, meta map[string]any) {
	params := map[string]any{"name": name}
	if args != nil {
		params["arguments"] = args
	}
	if meta != nil {
		params["_meta"] = meta
	}
	h.sendJSON(h.t, map[string]any{"jsonrpc": "2.0", "id": id, "method": "tools/call", "params": params})
}

func (h *mcpHarness) cancelRequest(id any) {
	h.sendJSON(h.t, map[string]any{
		"jsonrpc": "2.0",
		"method":  "notifications/cancelled",
		"params":  map[string]any{"requestId": id, "reason": "test cancellation"},
	})
}

func (h *mcpHarness) waitResponse(t *testing.T, id any, timeout time.Duration) wireFrame {
	t.Helper()
	key := rpcIDKey(id)
	deadline := time.Now().Add(timeout)
	for {
		h.mu.Lock()
		for _, f := range h.all {
			if f.Method == "" && rpcIDKey(f.ID) == key {
				h.mu.Unlock()
				return f
			}
		}
		h.mu.Unlock()
		if time.Now().After(deadline) {
			h.mu.Lock()
			n := len(h.rawLines)
			h.mu.Unlock()
			t.Fatalf("timeout waiting for response id=%v (frames seen=%d)", id, n)
		}
		select {
		case <-h.signal:
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func (h *mcpHarness) waitProgress(t *testing.T, token string, min int, timeout time.Duration) []wireFrame {
	t.Helper()
	key := rpcIDKey(token)
	deadline := time.Now().Add(timeout)
	for {
		h.mu.Lock()
		var got []wireFrame
		for _, f := range h.all {
			if f.Method != "notifications/progress" {
				continue
			}
			var p struct {
				ProgressToken any `json:"progressToken"`
			}
			_ = json.Unmarshal(f.Params, &p)
			if rpcIDKey(p.ProgressToken) == key {
				got = append(got, f)
			}
		}
		h.mu.Unlock()
		if len(got) >= min {
			return got
		}
		if time.Now().After(deadline) {
			t.Fatalf("expected %d progress frames for token %q, got %d", min, token, len(got))
		}
		select {
		case <-h.signal:
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func (h *mcpHarness) rawLineCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.rawLines)
}

func (h *mcpHarness) rawLinesSnapshot() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]string, len(h.rawLines))
	copy(out, h.rawLines)
	return out
}

func (h *mcpHarness) close(t *testing.T) {
	t.Helper()
	_ = h.inW.Close()
	h.cancel()
	select {
	case err := <-h.done:
		if err != nil {
			t.Fatalf("ServeStdio exited with error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ServeStdio did not exit after stdin EOF")
	}
	_ = h.outR.Close()
}

func decodeCallResult(t *testing.T, f wireFrame) *callToolResult {
	t.Helper()
	if f.Error != nil {
		t.Fatalf("unexpected JSON-RPC error: %+v", f.Error)
	}
	var res callToolResult
	if err := json.Unmarshal(f.Result, &res); err != nil {
		t.Fatalf("decode call result: %v (raw=%s)", err, string(f.Result))
	}
	return &res
}

// blockingSlowHandler simulates a long subprocess that observes context
// cancellation, exactly like OSRunner's exec.CommandContext.
func blockingSlowHandler(started chan<- struct{}, done chan<- error) func(context.Context, []string, string, ...string) (cli.CmdResult, error) {
	return func(ctx context.Context, _ []string, name string, _ ...string) (cli.CmdResult, error) {
		if name != "slow-cmd" && name != "meta-cmd" {
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked " + name}, fmt.Errorf("unmocked command: %s", name)
		}
		select {
		case started <- struct{}{}:
		default:
		}
		<-ctx.Done()
		if done != nil {
			select {
			case done <- ctx.Err():
			default:
			}
		}
		return cli.CmdResult{}, ctx.Err()
	}
}

func TestMCPRuntimeConcurrentCallsRunInParallel(t *testing.T) {
	runner := cli.NewFakeRunner()
	var active, maxActive, startedCount atomic.Int32
	started := make(chan struct{}, 8)
	release := make(chan struct{})
	runner.Handler = func(ctx context.Context, _ []string, name string, _ ...string) (cli.CmdResult, error) {
		if name != "slow-cmd" {
			return cli.CmdResult{ExitCode: 1}, fmt.Errorf("unmocked %s", name)
		}
		cur := active.Add(1)
		for {
			old := maxActive.Load()
			if cur <= old || maxActive.CompareAndSwap(old, cur) {
				break
			}
		}
		startedCount.Add(1)
		started <- struct{}{}
		select {
		case <-release:
		case <-ctx.Done():
			active.Add(-1)
			return cli.CmdResult{}, ctx.Err()
		}
		active.Add(-1)
		return cli.CmdResult{Stdout: "slow-ok"}, nil
	}

	srv := &Server{
		AllowWrite:       false,
		BuildRoot:        buildSlowTestRoot,
		Runner:           runner,
		Version:          "test",
		MaxConcurrency:   4,
		ProgressInterval: time.Hour,
	}
	h := startMCPHarness(t, srv)
	defer h.close(t)

	for i := 1; i <= 4; i++ {
		h.call(i, "spacepro_slow", map[string]any{"blob-size": 0}, nil)
	}
	for i := 0; i < 4; i++ {
		select {
		case <-started:
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d slow calls started", i)
		}
	}
	if got := maxActive.Load(); got != 4 {
		t.Fatalf("expected 4 calls executing concurrently, max active=%d", got)
	}
	close(release)

	for i := 1; i <= 4; i++ {
		f := h.waitResponse(t, i, 5*time.Second)
		res := decodeCallResult(t, f)
		if res.IsError {
			t.Fatalf("call %d unexpectedly failed: %+v", i, res.Content)
		}
	}
}

func TestMCPRuntimeConcurrencyCapQueues(t *testing.T) {
	runner := cli.NewFakeRunner()
	var active, maxActive, startedCount atomic.Int32
	started := make(chan struct{}, 16)
	release := make(chan struct{})
	runner.Handler = func(ctx context.Context, _ []string, name string, _ ...string) (cli.CmdResult, error) {
		if name != "slow-cmd" {
			return cli.CmdResult{ExitCode: 1}, fmt.Errorf("unmocked %s", name)
		}
		cur := active.Add(1)
		for {
			old := maxActive.Load()
			if cur <= old || maxActive.CompareAndSwap(old, cur) {
				break
			}
		}
		startedCount.Add(1)
		started <- struct{}{}
		select {
		case <-release:
		case <-ctx.Done():
			active.Add(-1)
			return cli.CmdResult{}, ctx.Err()
		}
		active.Add(-1)
		return cli.CmdResult{Stdout: "slow-ok"}, nil
	}

	srv := &Server{
		BuildRoot:        buildSlowTestRoot,
		Runner:           runner,
		Version:          "test",
		MaxConcurrency:   2,
		ProgressInterval: time.Hour,
	}
	h := startMCPHarness(t, srv)
	defer h.close(t)

	for i := 1; i <= 4; i++ {
		h.call(i, "spacepro_slow", nil, nil)
	}
	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-time.After(3 * time.Second):
			t.Fatalf("expected first %d calls to start", i+1)
		}
	}
	// Give queued calls a chance to incorrectly start.
	time.Sleep(150 * time.Millisecond)
	if got := startedCount.Load(); got != 2 {
		t.Fatalf("concurrency cap=2 violated: started=%d maxActive=%d", got, maxActive.Load())
	}
	if got := maxActive.Load(); got > 2 {
		t.Fatalf("max active=%d exceeds cap 2", got)
	}

	close(release)
	for i := 1; i <= 4; i++ {
		f := h.waitResponse(t, i, 5*time.Second)
		res := decodeCallResult(t, f)
		if res.IsError {
			t.Fatalf("queued call %d failed: %+v", i, res.Content)
		}
	}
	if got := startedCount.Load(); got != 4 {
		t.Fatalf("expected all 4 calls to run after release, started=%d", got)
	}
}

func TestMCPPingAnswersDuringLongCallAndCancel(t *testing.T) {
	runner := cli.NewFakeRunner()
	started := make(chan struct{}, 1)
	cancelErr := make(chan error, 1)
	runner.Handler = blockingSlowHandler(started, cancelErr)

	srv := &Server{
		BuildRoot:        buildSlowTestRoot,
		Runner:           runner,
		Version:          "test",
		ProgressInterval: 20 * time.Millisecond,
	}
	h := startMCPHarness(t, srv)
	defer h.close(t)

	h.call(1, "spacepro_slow", nil, map[string]any{"progressToken": "tok-ping"})
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("long call never reached the runner")
	}

	// The read loop must still answer ping while the call goroutine is blocked.
	h.sendJSON(t, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "ping"})
	ping := h.waitResponse(t, 2, 3*time.Second)
	if ping.Error != nil {
		t.Fatalf("ping failed during long call: %+v", ping.Error)
	}
	if strings.TrimSpace(string(ping.Result)) != "{}" {
		t.Fatalf("unexpected ping result: %s", string(ping.Result))
	}

	// Progress notifications with the client token must arrive while running.
	progs := h.waitProgress(t, "tok-ping", 2, 3*time.Second)
	var sawHeartbeat bool
	for _, f := range progs {
		var p struct {
			Progress float64 `json:"progress"`
		}
		_ = json.Unmarshal(f.Params, &p)
		if p.Progress >= 1 {
			sawHeartbeat = true
		}
	}
	if !sawHeartbeat {
		t.Fatalf("expected a progress heartbeat (progress>=1), got %d frames", len(progs))
	}

	// Cancellation must abort the call and propagate to the subprocess context.
	h.cancelRequest(1)
	resp := h.waitResponse(t, 1, 5*time.Second)
	res := decodeCallResult(t, resp)
	if !res.IsError || !strings.Contains(res.Content[0]["text"].(string), "MCP_CALL_CANCELLED") {
		t.Fatalf("expected MCP_CALL_CANCELLED result, got: %+v", res)
	}
	select {
	case err := <-cancelErr:
		if err != context.Canceled {
			t.Fatalf("runner context error = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("runner did not observe context cancellation")
	}
}

func TestMCPTimeoutStopsCallAndKillsContext(t *testing.T) {
	runner := cli.NewFakeRunner()
	started := make(chan struct{}, 1)
	timeoutErr := make(chan error, 1)
	runner.Handler = blockingSlowHandler(started, timeoutErr)

	srv := &Server{
		BuildRoot:        buildSlowTestRoot,
		Runner:           runner,
		Version:          "test",
		CallTimeout:      150 * time.Millisecond,
		ProgressInterval: time.Hour,
	}
	h := startMCPHarness(t, srv)
	defer h.close(t)

	start := time.Now()
	h.call(1, "spacepro_slow", nil, nil)
	resp := h.waitResponse(t, 1, 5*time.Second)
	elapsed := time.Since(start)

	res := decodeCallResult(t, resp)
	if !res.IsError || !strings.Contains(res.Content[0]["text"].(string), "MCP_CALL_TIMEOUT") {
		t.Fatalf("expected MCP_CALL_TIMEOUT, got: %+v", res)
	}
	if elapsed > 3*time.Second {
		t.Fatalf("timeout took too long: %v", elapsed)
	}
	select {
	case err := <-timeoutErr:
		if err != context.DeadlineExceeded {
			t.Fatalf("runner context error = %v, want DeadlineExceeded", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("runner did not observe deadline")
	}
}

func TestMCPToolMetadataTimeoutOverride(t *testing.T) {
	runner := cli.NewFakeRunner()
	started := make(chan struct{}, 1)
	cancelErr := make(chan error, 1)
	runner.Handler = blockingSlowHandler(started, cancelErr)

	// Server default is 30s; the tool annotation sets 1s and must win.
	srv := &Server{
		BuildRoot:   buildSlowTestRoot,
		Runner:      runner,
		Version:     "test",
		CallTimeout: 30 * time.Second,
	}
	start := time.Now()
	resp := srv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"spacepro_meta_slow","arguments":{}}}`))
	elapsed := time.Since(start)
	if resp == nil || resp.Error != nil {
		t.Fatalf("unexpected rpc response: %+v", resp)
	}
	res := resp.Result.(*callToolResult)
	if !res.IsError || !strings.Contains(res.Content[0]["text"].(string), "MCP_CALL_TIMEOUT") {
		t.Fatalf("expected metadata-driven timeout, got: %+v", res)
	}
	if elapsed < 700*time.Millisecond || elapsed > 5*time.Second {
		t.Fatalf("metadata timeout elapsed=%v outside expected ~1s window", elapsed)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("meta tool never started")
	}
}

func TestMCPFramesNeverInterleavedUnderLoad(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.Handler = func(context.Context, []string, string, ...string) (cli.CmdResult, error) {
		return cli.CmdResult{Stdout: "ok"}, nil
	}
	srv := &Server{
		BuildRoot:        buildSlowTestRoot,
		Runner:           runner,
		Version:          "test",
		MaxConcurrency:   8,
		MaxOutputBytes:   16 * 1024 * 1024,
		ProgressInterval: time.Hour,
	}
	h := startMCPHarness(t, srv)
	defer h.close(t)

	const n = 20
	for i := 0; i < n; i++ {
		h.call(100+i, "spacepro_slow", map[string]any{"blob-size": 65536}, nil)
	}
	for i := 0; i < n; i++ {
		f := h.waitResponse(t, 100+i, 10*time.Second)
		res := decodeCallResult(t, f)
		if res.IsError {
			t.Fatalf("load call %d failed: %+v", i, res.Content)
		}
		text := res.Content[0]["text"].(string)
		if !strings.Contains(text, strings.Repeat("Z", 1000)) {
			t.Fatalf("call %d output missing blob payload", i)
		}
	}

	// Every physical newline-delimited frame must parse as one complete JSON-RPC
	// message; interleaved writes would produce a line that fails to unmarshal.
	lines := h.rawLinesSnapshot()
	if len(lines) < n {
		t.Fatalf("expected at least %d physical frames, got %d", n, len(lines))
	}
	ids := map[string]bool{}
	for _, line := range lines {
		var f wireFrame
		if err := json.Unmarshal([]byte(line), &f); err != nil {
			t.Fatalf("physical frame is not valid JSON-RPC (interleaving?): %v\nline prefix: %q", err, truncateForTest(line, 200))
		}
		if f.Method == "" {
			ids[rpcIDKey(f.ID)] = true
		}
	}
	for i := 0; i < n; i++ {
		if !ids[rpcIDKey(100+i)] {
			t.Fatalf("missing response frame for id %d", 100+i)
		}
	}
}

func TestFrameWriterConcurrentWritesStayAtomic(t *testing.T) {
	var buf bytes.Buffer
	fw := &frameWriter{w: &buf}
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			pad := strings.Repeat("p", 256)
			for j := 0; j < 20; j++ {
				if err := fw.writeJSON(map[string]any{"i": i, "j": j, "pad": pad}); err != nil {
					t.Errorf("write: %v", err)
					return
				}
			}
		}(i)
	}
	wg.Wait()

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 1000 {
		t.Fatalf("expected 1000 frames, got %d", len(lines))
	}
	for _, line := range lines {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("interleaved/corrupt frame: %v", err)
		}
	}
}

func TestMCPOutputTruncation(t *testing.T) {
	// Pure helper behavior.
	long := strings.Repeat("a", 1000)
	out, truncated := truncateText(long, 100)
	if !truncated || !strings.Contains(out, "Result truncated") {
		t.Fatalf("expected truncation marker, truncated=%v out tail=%q", truncated, out[len(out)-120:])
	}
	if !strings.HasPrefix(out, strings.Repeat("a", 100)) {
		t.Fatal("truncated output must retain the first limit bytes")
	}
	if out2, trunc2 := truncateText("short", 100); trunc2 || out2 != "short" {
		t.Fatalf("short input must not be truncated: %q %v", out2, trunc2)
	}
	// UTF-8 boundary safety.
	multi := strings.Repeat("é", 50) // 2 bytes each
	out3, trunc3 := truncateText(multi, 10)
	if !trunc3 || !utf8Valid(out3[:strings.Index(out3, "[spacepro")]) {
		t.Fatalf("truncation split a UTF-8 rune: %q", out3)
	}

	// End-to-end through HandleMessage with a tiny output cap.
	runner := cli.NewFakeRunner()
	runner.Handler = func(context.Context, []string, string, ...string) (cli.CmdResult, error) {
		return cli.CmdResult{Stdout: "ok"}, nil
	}
	srv := &Server{
		BuildRoot:      buildSlowTestRoot,
		Runner:         runner,
		Version:        "test",
		MaxOutputBytes: 4096,
	}
	resp := srv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"spacepro_slow","arguments":{"blob-size":100000}}}`))
	res := resp.Result.(*callToolResult)
	text := res.Content[0]["text"].(string)
	if !strings.Contains(text, "Result truncated") {
		t.Fatalf("expected truncation notice in MCP text, got length %d", len(text))
	}
	if len(text) > 100000 {
		t.Fatalf("truncated text unexpectedly larger than original: %d", len(text))
	}
}

func TestMCPConfigEnvAndPrecedence(t *testing.T) {
	srv := &Server{Getenv: func(key string) string {
		switch key {
		case "SPACEPRO_MCP_TIMEOUT":
			return "250ms"
		case "SPACEPRO_MCP_MAX_CONCURRENCY":
			return "7"
		case "SPACEPRO_MCP_MAX_OUTPUT_BYTES":
			return "4096"
		}
		return ""
	}}
	cfg := srv.config()
	if cfg.callTimeout != 250*time.Millisecond || cfg.maxConcurrency != 7 || cfg.maxOutputBytes != 4096 {
		t.Fatalf("env config not applied: %+v", cfg)
	}

	// Plain integer seconds are accepted for the timeout.
	secs := &Server{Getenv: func(string) string { return "30" }}
	if got := secs.config().callTimeout; got != 30*time.Second {
		t.Fatalf("integer-second env timeout = %v", got)
	}

	// Explicit struct fields (CLI flags/tests) win over env.
	precedence := &Server{
		CallTimeout:    time.Second,
		MaxConcurrency: 2,
		Getenv: func(key string) string {
			if key == "SPACEPRO_MCP_TIMEOUT" {
				return "99s"
			}
			return "9"
		},
	}
	cfg = precedence.config()
	if cfg.callTimeout != time.Second || cfg.maxConcurrency != 2 {
		t.Fatalf("explicit fields must win over env: %+v", cfg)
	}

	// Invalid env values fall back to defaults.
	bad := &Server{Getenv: func(string) string { return "not-a-duration" }}
	cfg = bad.config()
	if cfg.callTimeout != defaultCallTimeout || cfg.maxConcurrency != defaultMaxConcurrency || cfg.maxOutputBytes != defaultMaxOutputBytes {
		t.Fatalf("defaults not restored for invalid env: %+v", cfg)
	}
}

// TestMCPScreenshotReturnsImageContent exercises the generic MCP image
// enrichment pipeline end to end on the default read-only catalog. After T38
// the read-only framebuffer capture is `spacepro_xr_screenshot` (adb
// exec-out screencap -p); the spatial FOV `xr capture-shot` is a mixed-action
// leaf (it can launch a package via --launch) and is therefore mutating and
// allow-write only, with its readonly blocking covered by
// internal/xr/t38_mcp_gate_test.go.
func TestMCPScreenshotReturnsImageContent(t *testing.T) {
	pngBytes := encodeTestPNG(t)
	outPath := filepath.Join(t.TempDir(), "spacepro-shot.png")

	runner := cli.NewFakeRunner()
	serial := "FAKE-MCP-SCREENSHOT-01"
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("exec-out screencap", cli.CmdResult{Stdout: string(pngBytes)}, nil)

	srv := &Server{
		AllowWrite: false,
		BuildRoot:  buildMCPTestRootWithXR,
		Runner:     runner,
		Version:    "test",
	}
	req := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"spacepro_xr_screenshot","arguments":{"out":%q}}}`, outPath)
	resp := srv.HandleMessage(context.Background(), []byte(req))
	if resp == nil || resp.Error != nil {
		t.Fatalf("screenshot rpc failed: %+v", resp)
	}
	res := resp.Result.(*callToolResult)
	if res.IsError {
		t.Fatalf("screenshot failed: %+v", res.Content)
	}

	var imageBlock map[string]any
	for _, block := range res.Content {
		if block["type"] == "image" {
			imageBlock = block
		}
	}
	if imageBlock == nil {
		t.Fatalf("expected MCP image content block, content=%+v", res.Content)
	}
	if imageBlock["mimeType"] != "image/png" {
		t.Fatalf("unexpected mimeType: %v", imageBlock["mimeType"])
	}
	decoded, err := base64.StdEncoding.DecodeString(imageBlock["data"].(string))
	if err != nil {
		t.Fatalf("decode image base64: %v", err)
	}
	if !bytes.Equal(decoded, pngBytes) {
		t.Fatalf("image bytes mismatch: got %d bytes want %d", len(decoded), len(pngBytes))
	}
}

// TestMCPScreenshotWithoutRealImageStaysTextOnly ensures a non-PNG screencap
// payload never becomes an image content block; the intact Envelope text is
// still returned as the first content block.
func TestMCPScreenshotWithoutRealImageStaysTextOnly(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "fake-shot.png")
	runner := cli.NewFakeRunner()
	serial := "FAKE-MCP-SCREENSHOT-02"
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("exec-out screencap", cli.CmdResult{Stdout: "not a png payload"}, nil)

	srv := &Server{BuildRoot: buildMCPTestRootWithXR, Runner: runner, Version: "test"}
	req := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"spacepro_xr_screenshot","arguments":{"out":%q}}}`, outPath)
	resp := srv.HandleMessage(context.Background(), []byte(req))
	res := resp.Result.(*callToolResult)
	for _, block := range res.Content {
		if block["type"] == "image" {
			t.Fatalf("non-PNG payload must not become image content: %+v", block)
		}
	}
	if !strings.Contains(res.Content[0]["text"].(string), `"ok": true`) {
		t.Fatalf("expected intact Envelope text, got: %s", res.Content[0]["text"])
	}
}

func TestMCPWriteToolsSerializedPerDevice(t *testing.T) {
	var mu sync.Mutex
	active := map[string]int{}
	maxActive := map[string]int{}
	started := make(chan string, 16)
	release := make(chan struct{})

	runner := cli.NewFakeRunner()
	runner.Handler = func(ctx context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		if name != "write-cmd" {
			return cli.CmdResult{ExitCode: 1}, fmt.Errorf("unmocked %s", name)
		}
		dev := "default"
		for i, a := range args {
			if a == "--device" && i+1 < len(args) {
				dev = args[i+1]
			}
		}
		mu.Lock()
		active[dev]++
		if active[dev] > maxActive[dev] {
			maxActive[dev] = active[dev]
		}
		mu.Unlock()
		started <- dev

		select {
		case <-release:
		case <-ctx.Done():
			mu.Lock()
			active[dev]--
			mu.Unlock()
			return cli.CmdResult{}, ctx.Err()
		}
		mu.Lock()
		active[dev]--
		mu.Unlock()
		return cli.CmdResult{Stdout: "write-ok"}, nil
	}

	srv := &Server{
		AllowWrite:       true,
		BuildRoot:        buildSlowTestRoot,
		Runner:           runner,
		Version:          "test",
		MaxConcurrency:   8,
		ProgressInterval: time.Hour,
	}
	h := startMCPHarness(t, srv)
	defer h.close(t)

	// Three writes to the same device must serialize.
	for i := 1; i <= 3; i++ {
		h.call(i, "spacepro_write_slow", map[string]any{"device": "DEV-A"}, nil)
	}
	select {
	case dev := <-started:
		if dev != "DEV-A" {
			t.Fatalf("first write device=%q want DEV-A", dev)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("first DEV-A write never started")
	}
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		mu.Lock()
		cur, mx := active["DEV-A"], maxActive["DEV-A"]
		mu.Unlock()
		if cur == 1 && mx == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	sameActive, sameMax := active["DEV-A"], maxActive["DEV-A"]
	mu.Unlock()
	if sameActive != 1 || sameMax != 1 {
		t.Fatalf("same-device writes must be exclusive: active=%d max=%d", sameActive, sameMax)
	}

	// Writes to two other devices may run concurrently with DEV-A.
	h.call(10, "spacepro_write_slow", map[string]any{"device": "DEV-B"}, nil)
	h.call(11, "spacepro_write_slow", map[string]any{"device": "DEV-C"}, nil)
	seen := map[string]bool{}
	deadline = time.Now().Add(3 * time.Second)
	for len(seen) < 2 && time.Now().Before(deadline) {
		select {
		case dev := <-started:
			seen[dev] = true
		case <-time.After(20 * time.Millisecond):
		}
	}
	if !seen["DEV-B"] || !seen["DEV-C"] {
		t.Fatalf("expected DEV-B and DEV-C writes to start concurrently, seen=%v", seen)
	}
	mu.Lock()
	bMax, cMax, totalActive := maxActive["DEV-B"], maxActive["DEV-C"], active["DEV-A"]+active["DEV-B"]+active["DEV-C"]
	mu.Unlock()
	if bMax != 1 || cMax != 1 {
		t.Fatalf("per-device locks broken: DEV-B max=%d DEV-C max=%d", bMax, cMax)
	}
	if totalActive != 3 {
		t.Fatalf("expected one active write per device (3 total), got %d", totalActive)
	}

	close(release)
	for _, id := range []int{1, 2, 3, 10, 11} {
		f := h.waitResponse(t, id, 5*time.Second)
		res := decodeCallResult(t, f)
		if res.IsError {
			t.Fatalf("write call %d failed: %+v", id, res.Content)
		}
	}
}

func TestDeviceLockKeyAndImageMIME(t *testing.T) {
	params := callToolParams{Arguments: map[string]any{"device": "SERIAL-X"}}
	if got := deviceLockKey(params, func(string) string { return "ENV-SERIAL" }); got != "SERIAL-X" {
		t.Fatalf("explicit device key = %q", got)
	}
	params = callToolParams{}
	if got := deviceLockKey(params, func(string) string { return "ENV-SERIAL" }); got != "ENV-SERIAL" {
		t.Fatalf("ADB_SERIAL key = %q", got)
	}
	if got := deviceLockKey(params, nil); got != "default" {
		t.Fatalf("default key = %q", got)
	}
	png := encodeTestPNG(t)
	if mime := imageMIME(png); mime != "image/png" {
		t.Fatalf("png mime = %q", mime)
	}
	if mime := imageMIME([]byte{0xFF, 0xD8, 0xFF, 0xE0}); mime != "image/jpeg" {
		t.Fatalf("jpeg mime = %q", mime)
	}
	if mime := imageMIME([]byte("hello")); mime != "" {
		t.Fatalf("unknown mime = %q", mime)
	}
}

func TestNormalizeDeviceSelector(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"usb serial", testCanonicalSerial, testCanonicalSerial},
		{"padded usb serial", "  " + testCanonicalSerial + "  ", testCanonicalSerial},
		{"wifi host port", testCanonicalWiFi, testCanonicalWiFi},
		{"padded wifi host port", " " + testCanonicalWiFi + " ", testCanonicalWiFi},
		{"upper host normalized", "LOCALHOST:5555", "localhost:5555"},
		{"ipv6 host port", "[::1]:5555", "[::1]:5555"},
		{"empty", "", "default"},
		{"whitespace only", "   ", "default"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeDeviceSelector(tc.in); got != tc.want {
				t.Fatalf("normalizeDeviceSelector(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestDurationOrSecondsFlagAcceptsBareSeconds(t *testing.T) {
	var d time.Duration
	flag := &durationOrSecondsFlag{dst: &d}
	if flag.Type() != "duration" {
		t.Fatalf("flag type = %q, want duration", flag.Type())
	}
	for _, raw := range []string{"1", "30", "180"} {
		if err := flag.Set(raw); err != nil {
			t.Fatalf("Set(%q) unexpected error: %v", raw, err)
		}
		want := time.Duration(mustAtoiForTest(t, raw)) * time.Second
		if d != want {
			t.Fatalf("Set(%q) duration = %v, want %v", raw, d, want)
		}
	}
	if err := flag.Set("2m"); err != nil || d != 2*time.Minute {
		t.Fatalf("Set(2m) = %v, err=%v", d, err)
	}
	if flag.String() != "2m0s" {
		t.Fatalf("String() = %q, want 2m0s", flag.String())
	}
	if err := flag.Set("not-a-duration"); err == nil {
		t.Fatal("expected parse error for invalid timeout")
	}
	if err := flag.Set("0"); err == nil {
		t.Fatal("expected parse error for zero timeout")
	}
}

func mustAtoiForTest(t *testing.T, s string) int {
	t.Helper()
	n, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("atoi %q: %v", s, err)
	}
	return n
}

// TestMCPEarlyCancelBackToBackFrames is the regression test for the
// cancellation registry race: tools/call and notifications/cancelled are
// written as one coalesced batch, so the cancel frame is already buffered
// when the read loop dispatches the call. The cancel handle must be
// registered synchronously in startCall before the worker goroutine starts;
// otherwise the cancel is silently lost and the call runs to MCP_CALL_TIMEOUT.
func TestMCPEarlyCancelBackToBackFrames(t *testing.T) {
	runner := cli.NewFakeRunner()
	var mu sync.Mutex
	observedErrs := []error{}
	observed := make(chan struct{}, 64)
	runner.Handler = func(ctx context.Context, _ []string, name string, _ ...string) (cli.CmdResult, error) {
		if name != "slow-cmd" {
			return cli.CmdResult{ExitCode: 1}, fmt.Errorf("unmocked command: %s", name)
		}
		<-ctx.Done()
		mu.Lock()
		observedErrs = append(observedErrs, ctx.Err())
		mu.Unlock()
		select {
		case observed <- struct{}{}:
		default:
		}
		return cli.CmdResult{}, ctx.Err()
	}

	srv := &Server{
		BuildRoot:        buildSlowTestRoot,
		Runner:           runner,
		Version:          "test",
		CallTimeout:      2 * time.Second,
		MaxConcurrency:   8,
		ProgressInterval: time.Hour,
	}
	h := startMCPHarness(t, srv)
	defer h.close(t)

	const pairs = 24
	var batch bytes.Buffer
	for i := 1; i <= pairs; i++ {
		callFrame := map[string]any{
			"jsonrpc": "2.0", "id": i, "method": "tools/call",
			"params": map[string]any{"name": "spacepro_slow", "arguments": map[string]any{}},
		}
		cancelFrame := map[string]any{
			"jsonrpc": "2.0", "method": "notifications/cancelled",
			"params": map[string]any{"requestId": i, "reason": "back-to-back early cancel"},
		}
		cb, _ := json.Marshal(callFrame)
		nb, _ := json.Marshal(cancelFrame)
		batch.Write(cb)
		batch.WriteByte('\n')
		batch.Write(nb)
		batch.WriteByte('\n')
	}
	if _, err := h.inW.Write(batch.Bytes()); err != nil {
		t.Fatalf("write coalesced call+cancel batch: %v", err)
	}

	cancelled, timeouts := 0, 0
	for i := 1; i <= pairs; i++ {
		f := h.waitResponse(t, i, 10*time.Second)
		res := decodeCallResult(t, f)
		text := res.Content[0]["text"].(string)
		switch {
		case strings.Contains(text, "MCP_CALL_CANCELLED"):
			cancelled++
		case strings.Contains(text, "MCP_CALL_TIMEOUT"):
			timeouts++
		default:
			t.Fatalf("call %d returned unexpected terminal result: %s", i, text)
		}
	}
	if cancelled != pairs || timeouts != 0 {
		t.Fatalf("back-to-back cancel batch: cancelled=%d timeout=%d, want %d cancelled", cancelled, timeouts, pairs)
	}

	// Every runner context that was entered must observe cancellation, never
	// a deadline; at least one worker must reach the runner in this batch.
	deadline := time.Now().Add(3 * time.Second)
	for {
		mu.Lock()
		n := len(observedErrs)
		mu.Unlock()
		if n > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("runner never observed a cancelled context for the batched calls")
		}
		select {
		case <-observed:
		case <-time.After(20 * time.Millisecond):
		}
	}
	mu.Lock()
	defer mu.Unlock()
	for _, err := range observedErrs {
		if err != context.Canceled {
			t.Fatalf("runner observed context error %v, want context.Canceled", err)
		}
	}
}

// TestStartCallRegistersCancelBeforeReturn pins the ordering guarantee at the
// runtime level: immediately after startCall returns on the read loop, the
// cancel registry must contain the request id.
func TestStartCallRegistersCancelBeforeReturn(t *testing.T) {
	srv := &Server{
		BuildRoot:        buildSlowTestRoot,
		Runner:           cli.NewFakeRunner(),
		Version:          "test",
		ProgressInterval: time.Hour,
	}
	rt := &stdioRuntime{
		srv:     srv,
		cfg:     srv.config(),
		out:     &frameWriter{w: &bytes.Buffer{}},
		sem:     make(chan struct{}, 4),
		devices: newDeviceLockSet(),
		cancels: newCallCancelRegistry(),
		ctx:     context.Background(),
	}
	req := &rpcRequest{
		JSONRPC: "2.0",
		ID:      float64(1),
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"spacepro_slow","arguments":{}}`),
	}
	rt.startCall(req)
	if !rt.cancels.cancel(rpcIDKey(req.ID)) {
		t.Fatal("cancel registry missing request id immediately after startCall returned")
	}
	rt.wg.Wait()
}

// TestMCPDeviceLockCanonicalizesUSBAndWiFiSelectors proves that a USB serial
// and a host:port Wi-Fi transport addressing the same headset share one
// per-device write lock via the ro.serialno canonical identity.
func TestMCPDeviceLockCanonicalizesUSBAndWiFiSelectors(t *testing.T) {
	var mu sync.Mutex
	activeWrites, maxActiveWrites := 0, 0
	writeStarted := make(chan struct{}, 8)
	release := make(chan struct{})
	var getPropCalls atomic.Int32

	runner := cli.NewFakeRunner()
	runner.Handler = func(ctx context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		if name == "adb" {
			full := strings.Join(args, " ")
			switch {
			case full == "devices -l":
				return cli.CmdResult{Stdout: "List of devices attached\n" +
					testCanonicalSerial + " device usb:1-1 product:pico model:B3110 device_id:0 transport_id:1\n" +
					testCanonicalWiFi + " device product:pico model:B3110 device_id:0 transport_id:2\n"}, nil
			case strings.Contains(full, "getprop ro.serialno"):
				getPropCalls.Add(1)
				return cli.CmdResult{Stdout: testCanonicalSerial + "\n"}, nil
			default:
				return cli.CmdResult{ExitCode: 1}, fmt.Errorf("unmocked adb command: %s", full)
			}
		}
		if name != "write-cmd" {
			return cli.CmdResult{ExitCode: 1}, fmt.Errorf("unmocked command: %s", name)
		}
		mu.Lock()
		activeWrites++
		if activeWrites > maxActiveWrites {
			maxActiveWrites = activeWrites
		}
		mu.Unlock()
		select {
		case writeStarted <- struct{}{}:
		default:
		}
		select {
		case <-release:
		case <-ctx.Done():
			mu.Lock()
			activeWrites--
			mu.Unlock()
			return cli.CmdResult{}, ctx.Err()
		}
		mu.Lock()
		activeWrites--
		mu.Unlock()
		return cli.CmdResult{Stdout: "write-ok"}, nil
	}

	srv := &Server{
		AllowWrite:       true,
		BuildRoot:        buildSlowTestRoot,
		Runner:           runner,
		Version:          "test",
		MaxConcurrency:   8,
		ProgressInterval: time.Hour,
	}
	h := startMCPHarness(t, srv)
	defer h.close(t)

	h.call(1, "spacepro_write_slow", map[string]any{"device": testCanonicalSerial}, nil)
	h.call(2, "spacepro_write_slow", map[string]any{"device": testCanonicalWiFi}, nil)

	select {
	case <-writeStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("first canonical-device write never started")
	}
	deadline := time.Now().Add(3 * time.Second)
	for getPropCalls.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := getPropCalls.Load(); got < 2 {
		t.Fatalf("expected ro.serialno canonicalization for both selectors, getprop calls=%d", got)
	}

	// While the USB-addressed write holds the canonical lock, the Wi-Fi
	// addressed write must remain queued: global max concurrent writes is 1.
	observeDeadline := time.Now().Add(600 * time.Millisecond)
	for time.Now().Before(observeDeadline) {
		mu.Lock()
		cur, mx := activeWrites, maxActiveWrites
		mu.Unlock()
		if cur == 1 && mx == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	cur, mx := activeWrites, maxActiveWrites
	mu.Unlock()
	if mx != 1 || cur != 1 {
		t.Fatalf("USB and Wi-Fi selectors of one headset must share the device lock: active=%d max=%d", cur, mx)
	}

	close(release)
	for _, id := range []int{1, 2} {
		f := h.waitResponse(t, id, 5*time.Second)
		res := decodeCallResult(t, f)
		if res.IsError {
			t.Fatalf("canonical device write %d failed: %+v", id, res.Content)
		}
	}
}

// TestMCPDeviceArgumentMustBeString rejects non-string device selectors with
// the JSON-RPC invalid-params code instead of diverging lock key and argv.
func TestMCPDeviceArgumentMustBeString(t *testing.T) {
	runner := cli.NewFakeRunner()
	srv := &Server{
		AllowWrite: true,
		BuildRoot:  buildSlowTestRoot,
		Runner:     runner,
		Version:    "test",
	}
	for _, raw := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"spacepro_write_slow","arguments":{"device":12345}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"spacepro_slow","arguments":{"device":null}}}`,
	} {
		resp := srv.HandleMessage(context.Background(), []byte(raw))
		if resp == nil || resp.Error == nil {
			t.Fatalf("expected -32602 rpc error for non-string device, got %+v", resp)
		}
		if resp.Error.Code != -32602 {
			t.Fatalf("error code=%d want -32602: %+v", resp.Error.Code, resp.Error)
		}
	}
}

// TestMCPTimeoutExcludesQueueAndLockWait pins the timeout-budget semantics:
// the per-call deadline is created only after the concurrency slot and device
// lock are acquired. A call queued behind a long-running slot must not burn
// its (per-tool annotated) timeout while waiting; once it starts it gets a
// fresh execution budget and succeeds.
func TestMCPTimeoutExcludesQueueAndLockWait(t *testing.T) {
	runner := cli.NewFakeRunner()
	firstStarted := make(chan struct{}, 1)
	metaStarted := make(chan struct{}, 1)
	releaseFirst := make(chan struct{})
	runner.Handler = func(ctx context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		switch name {
		case "write-cmd":
			dev := ""
			for i, a := range args {
				if a == "--device" && i+1 < len(args) {
					dev = args[i+1]
				}
			}
			if dev != "DEV-Q1" {
				return cli.CmdResult{Stdout: "other-ok"}, nil
			}
			select {
			case firstStarted <- struct{}{}:
			default:
			}
			select {
			case <-releaseFirst:
			case <-ctx.Done():
			}
			return cli.CmdResult{Stdout: "q1-done"}, ctx.Err()
		case "meta-cmd":
			select {
			case metaStarted <- struct{}{}:
			default:
			}
			return cli.CmdResult{Stdout: "meta-ok"}, nil
		default:
			return cli.CmdResult{ExitCode: 1}, fmt.Errorf("unmocked command: %s", name)
		}
	}

	srv := &Server{
		AllowWrite:       true,
		BuildRoot:        buildSlowTestRoot,
		Runner:           runner,
		Version:          "test",
		CallTimeout:      5 * time.Second, // holder keeps the slot until the test releases it
		MaxConcurrency:   1,
		ProgressInterval: time.Hour,
	}
	h := startMCPHarness(t, srv)
	defer h.close(t)

	// id 1 is the long slot holder (server default 5s). Send it first and
	// wait until its runner is blocked inside the handler, which guarantees
	// it holds the single concurrency slot (and its device lock).
	h.call(1, "spacepro_write_slow", map[string]any{"device": "DEV-Q1"}, nil)
	select {
	case <-firstStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("slot holder never started")
	}

	// id 2 is meta-slow whose tool annotation sets a 1s execution timeout. It
	// is dispatched only after the holder owns the slot, so it must queue.
	h.call(2, "spacepro_meta_slow", nil, nil)

	// Wait past meta-slow's 1s timeout. With timeout-before-queue ordering the
	// queued call would already have emitted MCP_CALL_TIMEOUT; with the fix it
	// is still waiting for the slot and has produced no response.
	time.Sleep(1500 * time.Millisecond)
	h.mu.Lock()
	var queuedFrame *wireFrame
	for i := range h.all {
		f := h.all[i]
		if f.Method == "" && rpcIDKey(f.ID) == rpcIDKey(2) {
			frame := f
			queuedFrame = &frame
		}
	}
	h.mu.Unlock()
	if queuedFrame != nil {
		res := decodeCallResult(t, *queuedFrame)
		t.Fatalf("queued meta call must not time out while waiting for the slot, got: %s", res.Content[0]["text"].(string))
	}

	close(releaseFirst)

	f2 := h.waitResponse(t, 2, 5*time.Second)
	res2 := decodeCallResult(t, f2)
	if res2.IsError {
		t.Fatalf("queued meta call should run with a fresh timeout after the slot frees: %+v", res2.Content)
	}
	select {
	case <-metaStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("queued meta runner never started after slot release")
	}

	f1 := h.waitResponse(t, 1, 5*time.Second)
	res1 := decodeCallResult(t, f1)
	if res1.IsError {
		t.Fatalf("slot holder should finish successfully after release: %+v", res1.Content)
	}
}

func encodeTestPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func truncateForTest(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func utf8Valid(s string) bool {
	return strings.ToValidUTF8(s, "") == s
}
