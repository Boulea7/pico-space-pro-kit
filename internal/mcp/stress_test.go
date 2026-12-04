package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// TestMCPRuntimeProductionDefaultsPinned pins the T55 runtime policy constants
// documented in the serve command help and the backlog acceptance: 120s per
// call, 4 concurrent calls, 256 KiB output cap, 16 MiB image cap, 5s progress
// heartbeat. Changing any default is an intentional contract change.
func TestMCPRuntimeProductionDefaultsPinned(t *testing.T) {
	cfg := (&Server{}).config()
	if cfg.callTimeout != defaultCallTimeout || defaultCallTimeout != 120*time.Second {
		t.Fatalf("call timeout default=%v want 120s", cfg.callTimeout)
	}
	if cfg.maxConcurrency != defaultMaxConcurrency || defaultMaxConcurrency != 4 {
		t.Fatalf("concurrency default=%d want 4", cfg.maxConcurrency)
	}
	if cfg.maxOutputBytes != defaultMaxOutputBytes || defaultMaxOutputBytes != 256*1024 {
		t.Fatalf("output cap default=%d want 262144", cfg.maxOutputBytes)
	}
	if cfg.maxImageBytes != defaultMaxImageBytes || defaultMaxImageBytes != 16*1024*1024 {
		t.Fatalf("image cap default=%d want 16MiB", cfg.maxImageBytes)
	}
	if cfg.progressInterval != defaultProgressInterval || defaultProgressInterval != 5*time.Second {
		t.Fatalf("progress interval default=%v want 5s", cfg.progressInterval)
	}
}

// TestMCPRuntimeStressMixedLoad drives a sustained mixed workload through the
// real ServeStdio loop: 48 read-only calls (the runtime caps execution at 4
// and queues the rest), ping frames interleaved on the responsive read loop,
// progress tokens, and five cancellations of queued/early calls. Every request
// must receive exactly one terminal frame and every physical line must remain
// valid JSON-RPC. The test is fast and deterministic enough for
// `go test -race -count=20 ./internal/mcp/...` (T55 stress gate).
func TestMCPRuntimeStressMixedLoad(t *testing.T) {
	runner := cli.NewFakeRunner()
	var handlerCalls atomic.Int64
	runner.Handler = func(ctx context.Context, _ []string, name string, _ ...string) (cli.CmdResult, error) {
		if name != "slow-cmd" {
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked " + name}, fmt.Errorf("unmocked command: %s", name)
		}
		handlerCalls.Add(1)
		select {
		case <-time.After(2 * time.Millisecond):
			return cli.CmdResult{Stdout: "stress-ok"}, nil
		case <-ctx.Done():
			return cli.CmdResult{}, ctx.Err()
		}
	}

	srv := &Server{
		BuildRoot:        buildSlowTestRoot,
		Runner:           runner,
		Version:          "test",
		MaxConcurrency:   4,
		MaxOutputBytes:   defaultMaxOutputBytes,
		CallTimeout:      30 * time.Second,
		ProgressInterval: 10 * time.Millisecond,
	}
	h := startMCPHarness(t, srv)
	defer h.close(t)

	const totalCalls = 48
	for i := 1; i <= totalCalls; i++ {
		h.call(i, "spacepro_slow", map[string]any{"blob-size": 128},
			map[string]any{"progressToken": fmt.Sprintf("stress-tok-%d", i)})
	}
	// Pings are answered inline on the read loop while workers are busy.
	const pingBase = 1000
	for i := 0; i < 12; i++ {
		h.sendJSON(t, map[string]any{"jsonrpc": "2.0", "id": pingBase + i, "method": "ping"})
	}
	// Cancel five late ids; they are mostly queued behind the cap, but a couple
	// may already be running, so either terminal outcome is accepted below.
	cancelledIDs := map[int]bool{40: true, 41: true, 42: true, 43: true, 44: true}
	for id := range cancelledIDs {
		h.cancelRequest(id)
	}

	// Every call id gets a terminal response.
	for i := 1; i <= totalCalls; i++ {
		f := h.waitResponse(t, i, 15*time.Second)
		res := decodeCallResult(t, f)
		text := res.Content[0]["text"].(string)
		if cancelledIDs[i] {
			if res.IsError {
				if !strings.Contains(text, "MCP_CALL_CANCELLED") {
					t.Fatalf("cancelled id %d returned unexpected error: %s", i, text)
				}
				continue
			}
			// Cancel raced a completed call: the successful blob must be intact.
			if !strings.Contains(text, strings.Repeat("Z", 64)) {
				t.Fatalf("raced-cancel id %d lost payload: %s", i, truncateForTest(text, 200))
			}
			continue
		}
		if res.IsError {
			t.Fatalf("call %d unexpectedly failed: %s", i, text)
		}
		if !strings.Contains(text, strings.Repeat("Z", 64)) {
			t.Fatalf("call %d missing blob payload: %s", i, truncateForTest(text, 200))
		}
	}

	// Every ping is answered with an empty result even under load.
	for i := 0; i < 12; i++ {
		f := h.waitResponse(t, pingBase+i, 5*time.Second)
		if f.Error != nil {
			t.Fatalf("ping %d failed under load: %+v", i, f.Error)
		}
		if strings.TrimSpace(string(f.Result)) != "{}" {
			t.Fatalf("ping %d result=%s", i, string(f.Result))
		}
	}

	// All physical frames must be complete, parseable JSON-RPC (no interleaving).
	for _, line := range h.rawLinesSnapshot() {
		var f wireFrame
		if err := json.Unmarshal([]byte(line), &f); err != nil {
			t.Fatalf("corrupt physical frame under stress: %v line=%q", err, truncateForTest(line, 200))
		}
	}
	if got := handlerCalls.Load(); got <= 0 || got > totalCalls {
		t.Fatalf("handler call count=%d outside (0,%d]", got, totalCalls)
	}
}

// TestMCPRuntimeRepeatedSessionsConverge opens and closes many ServeStdio
// sessions against the same server config, proving goroutines/tickers from
// progress reporters and call workers do not outlive stdin EOF.
func TestMCPRuntimeRepeatedSessionsConverge(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.Handler = func(ctx context.Context, _ []string, name string, _ ...string) (cli.CmdResult, error) {
		if name != "slow-cmd" {
			return cli.CmdResult{ExitCode: 1}, fmt.Errorf("unmocked %s", name)
		}
		select {
		case <-time.After(time.Millisecond):
			return cli.CmdResult{Stdout: "ok"}, nil
		case <-ctx.Done():
			return cli.CmdResult{}, ctx.Err()
		}
	}
	srv := &Server{
		BuildRoot:        buildSlowTestRoot,
		Runner:           runner,
		Version:          "test",
		MaxConcurrency:   4,
		ProgressInterval: time.Millisecond,
	}
	for session := 0; session < 10; session++ {
		h := startMCPHarness(t, srv)
		h.call(1, "spacepro_slow", nil, map[string]any{"progressToken": "tok"})
		f := h.waitResponse(t, 1, 5*time.Second)
		res := decodeCallResult(t, f)
		if res.IsError {
			t.Fatalf("session %d call failed: %+v", session, res.Content)
		}
		h.sendJSON(t, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "ping"})
		if pf := h.waitResponse(t, 2, 3*time.Second); pf.Error != nil {
			t.Fatalf("session %d ping failed: %+v", session, pf.Error)
		}
		h.close(t) // waits for ServeStdio to return after stdin EOF
	}
}
