package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

// DefaultHandshakeTimeout bounds the post-install stdio handshake smoke
// (`spacepro mcp status --probe`). It is intentionally short: a healthy local
// server answers initialize/ping/tools-list in milliseconds.
const DefaultHandshakeTimeout = 5 * time.Second

// HandshakeReport is the verified result of a stdio MCP handshake against a
// registered server entry.
type HandshakeReport struct {
	ProtocolVersion string `json:"protocol_version"`
	ServerName      string `json:"server_name"`
	ServerVersion   string `json:"server_version"`
	ToolCount       int    `json:"tool_count"`
}

// HandshakeProber spawns (or otherwise drives) a registered MCP server command
// and verifies the initialize / ping / tools-list exchange. Unit tests inject
// a fake; the production wiring uses OSHandshakeProber.
type HandshakeProber interface {
	Probe(ctx context.Context, command string, args []string, timeout time.Duration) (*HandshakeReport, error)
}

// OSHandshakeProber runs the registered command as a subprocess with
// newline-delimited JSON-RPC over stdin/stdout, exactly like an MCP client.
type OSHandshakeProber struct{}

// Probe implements HandshakeProber against os/exec. The child is killed when
// the context or the handshake deadline expires; a successful exchange closes
// stdin so the server's read loop reaches EOF and exits cleanly.
func (OSHandshakeProber) Probe(ctx context.Context, command string, args []string, timeout time.Duration) (*HandshakeReport, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return nil, fmt.Errorf("empty MCP server command")
	}
	if timeout <= 0 {
		timeout = DefaultHandshakeTimeout
	}
	// Give process startup and reaping a little room beyond the frame deadline.
	runCtx, cancelRun := context.WithTimeout(ctx, timeout+2*time.Second)
	defer cancelRun()

	cmd := exec.CommandContext(runCtx, command, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("open stdin pipe for %s: %w", command, err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("open stdout pipe for %s: %w", command, err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &limitedBuffer{buf: &stderr, limit: 4096}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start MCP server %s: %w", command, err)
	}

	report, hErr := handshakeExchange(runCtx, stdout, stdin, timeout)
	_ = stdin.Close()
	waitErr := cmd.Wait()

	if hErr != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail != "" {
			return nil, fmt.Errorf("%w (server stderr: %s)", hErr, truncateForMessage(detail, 300))
		}
		return nil, hErr
	}
	if waitErr != nil {
		// The handshake itself succeeded; a non-zero exit after stdin EOF is
		// still worth surfacing (e.g. the server crashed during shutdown).
		detail := strings.TrimSpace(stderr.String())
		if detail != "" {
			return report, fmt.Errorf("handshake succeeded but server exited: %w (stderr: %s)", waitErr, truncateForMessage(detail, 300))
		}
		return report, fmt.Errorf("handshake succeeded but server exited: %w", waitErr)
	}
	return report, nil
}

// limitedBuffer keeps at most limit bytes so a chatty or looping child cannot
// make the status probe accumulate unbounded stderr.
type limitedBuffer struct {
	buf   *bytes.Buffer
	limit int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.buf.Len() >= b.limit {
		return len(p), nil // discard but report full write so the child never blocks
	}
	remaining := b.limit - b.buf.Len()
	if len(p) > remaining {
		p = p[:remaining]
	}
	return b.buf.Write(p)
}

func truncateForMessage(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// handshakeFrame is the subset of a JSON-RPC frame needed by the smoke
// exchange; Result stays raw so callers decode the typed payload themselves.
type handshakeFrame struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// handshakeExchange drives the minimal MCP client handshake over arbitrary
// streams. It is split from OSHandshakeProber so the protocol logic is fully
// testable with in-memory pipes and a fake peer.
func handshakeExchange(ctx context.Context, reader io.Reader, writer io.Writer, timeout time.Duration) (*HandshakeReport, error) {
	if timeout <= 0 {
		timeout = DefaultHandshakeTimeout
	}
	hctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	br := bufio.NewReader(reader)
	writeFrame := func(v any) error {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		b = append(b, '\n')
		_, err = writer.Write(b)
		return err
	}
	readFrame := func() (handshakeFrame, error) {
		type lineResult struct {
			line string
			err  error
		}
		ch := make(chan lineResult, 1)
		go func() {
			line, err := br.ReadString('\n')
			ch <- lineResult{line: line, err: err}
		}()
		select {
		case lr := <-ch:
			if lr.err != nil && lr.line == "" {
				return handshakeFrame{}, lr.err
			}
			var f handshakeFrame
			if err := json.Unmarshal([]byte(strings.TrimSpace(lr.line)), &f); err != nil {
				return handshakeFrame{}, fmt.Errorf("decode handshake frame: %w (line=%q)", err, truncateForMessage(lr.line, 200))
			}
			return f, nil
		case <-hctx.Done():
			return handshakeFrame{}, fmt.Errorf("handshake frame timed out after %s: %w", timeout, hctx.Err())
		}
	}

	// 1. initialize
	if err := writeFrame(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "spacepro-mcp-status", "version": "1"},
		},
	}); err != nil {
		return nil, fmt.Errorf("write initialize: %w", err)
	}
	initFrame, err := readFrame()
	if err != nil {
		return nil, err
	}
	if initFrame.Error != nil {
		return nil, fmt.Errorf("initialize rejected: code=%d message=%s", initFrame.Error.Code, initFrame.Error.Message)
	}
	var initResult struct {
		ProtocolVersion string `json:"protocolVersion"`
		ServerInfo      struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
	}
	if err := json.Unmarshal(initFrame.Result, &initResult); err != nil {
		return nil, fmt.Errorf("decode initialize result: %w", err)
	}
	if initResult.ServerInfo.Name == "" {
		return nil, fmt.Errorf("initialize result missing serverInfo.name")
	}

	// 2. ping proves the server's read loop and dispatch are alive.
	if err := writeFrame(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "ping"}); err != nil {
		return nil, fmt.Errorf("write ping: %w", err)
	}
	pingFrame, err := readFrame()
	if err != nil {
		return nil, err
	}
	if pingFrame.Error != nil {
		return nil, fmt.Errorf("ping rejected: code=%d message=%s", pingFrame.Error.Code, pingFrame.Error.Message)
	}

	// 3. tools/list gives the mounted catalog size as a smoke signal.
	report := &HandshakeReport{
		ProtocolVersion: initResult.ProtocolVersion,
		ServerName:      initResult.ServerInfo.Name,
		ServerVersion:   initResult.ServerInfo.Version,
	}
	if err := writeFrame(map[string]any{"jsonrpc": "2.0", "id": 3, "method": "tools/list"}); err != nil {
		return nil, fmt.Errorf("write tools/list: %w", err)
	}
	listFrame, err := readFrame()
	if err != nil {
		return nil, err
	}
	if listFrame.Error != nil {
		return nil, fmt.Errorf("tools/list rejected: code=%d message=%s", listFrame.Error.Code, listFrame.Error.Message)
	}
	var listResult struct {
		Tools []json.RawMessage `json:"tools"`
	}
	if err := json.Unmarshal(listFrame.Result, &listResult); err != nil {
		return nil, fmt.Errorf("decode tools/list result: %w", err)
	}
	report.ToolCount = len(listResult.Tools)
	return report, nil
}
