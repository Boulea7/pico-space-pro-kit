package mcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/schema"
)

const (
	// defaultCallTimeout is the per-tool-call deadline when neither tool metadata,
	// SPACEPRO_MCP_TIMEOUT nor the --timeout flag overrides it.
	defaultCallTimeout = 120 * time.Second
	// defaultMaxConcurrency bounds simultaneous tools/call executions.
	defaultMaxConcurrency = 4
	// defaultMaxOutputBytes caps a single text content payload before truncation.
	defaultMaxOutputBytes = 256 * 1024
	// defaultMaxImageBytes caps an inline base64 screenshot image.
	defaultMaxImageBytes = 16 * 1024 * 1024
	// defaultProgressInterval is the heartbeat cadence for progress notifications.
	defaultProgressInterval = 5 * time.Second
)

// mcpConfig is the resolved runtime policy for one Server.
type mcpConfig struct {
	callTimeout      time.Duration
	maxConcurrency   int
	maxOutputBytes   int
	maxImageBytes    int
	progressInterval time.Duration
}

// config resolves zero-valued Server fields against environment overrides and
// built-in production defaults. Explicit Server fields (set by CLI flags or
// tests) take precedence over the environment.
func (s *Server) config() mcpConfig {
	cfg := mcpConfig{
		callTimeout:      defaultCallTimeout,
		maxConcurrency:   defaultMaxConcurrency,
		maxOutputBytes:   defaultMaxOutputBytes,
		maxImageBytes:    defaultMaxImageBytes,
		progressInterval: defaultProgressInterval,
	}
	if s.CallTimeout > 0 {
		cfg.callTimeout = s.CallTimeout
	} else if d, ok := parseDurationEnv(s.envValue("SPACEPRO_MCP_TIMEOUT")); ok {
		cfg.callTimeout = d
	}
	if s.MaxConcurrency > 0 {
		cfg.maxConcurrency = s.MaxConcurrency
	} else if n, ok := parsePositiveIntEnv(s.envValue("SPACEPRO_MCP_MAX_CONCURRENCY")); ok {
		cfg.maxConcurrency = n
	}
	if s.MaxOutputBytes > 0 {
		cfg.maxOutputBytes = s.MaxOutputBytes
	} else if n, ok := parsePositiveIntEnv(s.envValue("SPACEPRO_MCP_MAX_OUTPUT_BYTES")); ok {
		cfg.maxOutputBytes = n
	}
	if s.MaxImageBytes > 0 {
		cfg.maxImageBytes = s.MaxImageBytes
	}
	if s.ProgressInterval > 0 {
		cfg.progressInterval = s.ProgressInterval
	}
	return cfg
}

func (s *Server) envValue(key string) string {
	if s.Getenv != nil {
		return strings.TrimSpace(s.Getenv(key))
	}
	return ""
}

// timeoutFor returns the deadline for one tool call: per-tool metadata wins,
// then the resolved server/environment default.
func (s *Server) timeoutFor(spec *schema.CommandSpec, cfg mcpConfig) time.Duration {
	if spec != nil && spec.MCPTimeoutSec > 0 {
		return time.Duration(spec.MCPTimeoutSec) * time.Second
	}
	return cfg.callTimeout
}

// parseDurationEnv accepts Go durations ("90s", "2m") and plain positive
// integer seconds ("120").
func parseDurationEnv(raw string) (time.Duration, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	if d, err := time.ParseDuration(raw); err == nil && d > 0 {
		return d, true
	}
	if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second, true
	}
	return 0, false
}

func parsePositiveIntEnv(raw string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

// durationOrSecondsFlag is a pflag.Value accepting both Go durations
// ("30s", "2m") and plain positive integer seconds ("180"), reusing
// parseDurationEnv so the --timeout flag and SPACEPRO_MCP_TIMEOUT share one
// syntax instead of rejecting the README's bare-seconds example.
type durationOrSecondsFlag struct {
	dst *time.Duration
}

func (v *durationOrSecondsFlag) Set(raw string) error {
	d, ok := parseDurationEnv(raw)
	if !ok {
		return fmt.Errorf("invalid timeout %q: use a Go duration such as 30s or 2m, or plain seconds such as 180", raw)
	}
	*v.dst = d
	return nil
}

func (v *durationOrSecondsFlag) String() string {
	if v.dst == nil || *v.dst == 0 {
		return ""
	}
	return v.dst.String()
}

func (v *durationOrSecondsFlag) Type() string { return "duration" }

// frameWriter serializes every JSON-RPC frame write so concurrent call
// goroutines (responses and progress notifications) can never interleave bytes.
type frameWriter struct {
	mu  sync.Mutex
	w   io.Writer
	err error
}

func (fw *frameWriter) writeJSON(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	fw.mu.Lock()
	defer fw.mu.Unlock()
	if fw.err != nil {
		return fw.err
	}
	if _, err := fw.w.Write(b); err != nil {
		fw.err = err
		return err
	}
	if _, err := fw.w.Write([]byte{'\n'}); err != nil {
		fw.err = err
		return err
	}
	return nil
}

// rpcIDKey normalizes a JSON-RPC request id (string or number decoded as
// float64) into a stable map key shared by requests and cancelled notifications.
func rpcIDKey(id any) string {
	b, _ := json.Marshal(id)
	return string(b)
}

// callCancelRegistry tracks cancellation functions for in-flight tools/call
// requests so notifications/cancelled can abort them by request id.
type callCancelRegistry struct {
	mu      sync.Mutex
	cancels map[string]context.CancelFunc
}

func newCallCancelRegistry() *callCancelRegistry {
	return &callCancelRegistry{cancels: make(map[string]context.CancelFunc)}
}

func (r *callCancelRegistry) add(key string, cancel context.CancelFunc) {
	r.mu.Lock()
	r.cancels[key] = cancel
	r.mu.Unlock()
}

func (r *callCancelRegistry) remove(key string) {
	r.mu.Lock()
	delete(r.cancels, key)
	r.mu.Unlock()
}

func (r *callCancelRegistry) cancel(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	cancel, ok := r.cancels[key]
	if ok {
		cancel()
	}
	return ok
}

// deviceLockSet provides one exclusive lock per device key. Mutating tools
// targeting the same device run one at a time; different devices may proceed.
type deviceLockSet struct {
	mu    sync.Mutex
	locks map[string]chan struct{}
}

func newDeviceLockSet() *deviceLockSet {
	return &deviceLockSet{locks: make(map[string]chan struct{})}
}

// acquire returns a release function once the device lock is held. It aborts
// when ctx is cancelled while waiting.
func (d *deviceLockSet) acquire(ctx context.Context, key string) (func(), error) {
	d.mu.Lock()
	ch, ok := d.locks[key]
	if !ok {
		ch = make(chan struct{}, 1)
		d.locks[key] = ch
	}
	d.mu.Unlock()
	select {
	case ch <- struct{}{}:
		return func() { <-ch }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// deviceLockKey picks the raw selector that identifies the target device for
// write serialization: explicit tool argument, then ADB_SERIAL, then the
// shared "default" bucket (the common single-headset setup). The returned
// key is normalized for spelling but not yet canonicalized across transports;
// use stdioRuntime.deviceLockBucket for the identity-aware bucket.
func deviceLockKey(params callToolParams, getenv func(string) string) string {
	raw := ""
	if params.Arguments != nil {
		if serial, ok := params.Arguments["device"].(string); ok {
			raw = serial
		}
	}
	if strings.TrimSpace(raw) == "" && getenv != nil {
		raw = getenv("ADB_SERIAL")
	}
	return normalizeDeviceSelector(raw)
}

// normalizeDeviceSelector trims whitespace and normalizes a host:port Wi-Fi
// ADB target (lower-cased host, canonical port form) so equivalent spellings
// such as "192.168.x.x:5555" and " 192.168.x.x:5555 " share a bucket.
// USB serials (no port) are returned trimmed and untouched.
func normalizeDeviceSelector(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "default"
	}
	if host, port, err := net.SplitHostPort(raw); err == nil {
		return net.JoinHostPort(strings.ToLower(strings.TrimSpace(host)), strings.TrimSpace(port))
	}
	return raw
}

// deviceLockBucket returns the per-device lock key for one call. When adb is
// reachable the selector is mapped to the stable hardware serial
// (ro.serialno), so the USB serial and the host:port Wi-Fi transport of the
// same headset coalesce into one lock. Resolution is best-effort and cached
// per selector; any failure falls back to the normalized selector string,
// leaving device resolution to the handler's own error paths.
func (rt *stdioRuntime) deviceLockBucket(ctx context.Context, params callToolParams) string {
	key := deviceLockKey(params, rt.srv.Getenv)
	if key == "default" {
		return key
	}
	if cached, ok := rt.deviceIDCache.Load(key); ok {
		return cached.(string)
	}
	runner := rt.srv.Runner
	if runner == nil {
		runner = cli.OSRunner{}
	}
	client := adb.NewClient(runner, key)
	devices, err := client.Devices(ctx)
	if err != nil || len(devices) == 0 {
		return key
	}
	match := matchADBDevice(devices, key)
	if match == nil || match.State != "device" {
		return key
	}
	serialNo, err := client.WithSerial(match.Serial).GetProp(ctx, "ro.serialno")
	if err != nil {
		return key
	}
	serialNo = strings.TrimSpace(serialNo)
	if serialNo == "" {
		return key
	}
	canonical := "ro-serial:" + serialNo
	rt.deviceIDCache.Store(key, canonical)
	return canonical
}

// matchADBDevice finds the adb device entry whose serial matches the selector
// exactly or after selector normalization. It never guesses another device:
// an unmatched explicit selector is left on its raw bucket and the handler's
// own device resolution reports the not-found error.
func matchADBDevice(devices []adb.Device, selector string) *adb.Device {
	for i := range devices {
		d := &devices[i]
		if d.Serial == selector || normalizeDeviceSelector(d.Serial) == selector {
			return d
		}
	}
	return nil
}

// stdioRuntime owns the concurrent execution state of one ServeStdio session.
type stdioRuntime struct {
	srv     *Server
	cfg     mcpConfig
	out     *frameWriter
	sem     chan struct{}
	devices *deviceLockSet
	cancels *callCancelRegistry
	// deviceIDCache maps a normalized --device/ADB_SERIAL selector to its
	// canonical ro.serialno lock bucket for the lifetime of the session.
	deviceIDCache sync.Map
	wg            sync.WaitGroup
	ctx           context.Context
}

// progressReporter emits notifications/progress frames for one long call when
// the client supplied _meta.progressToken. Heartbeats are best-effort because
// the wrapped Cobra handlers expose no finer progress channel.
type progressReporter struct {
	fw       *frameWriter
	token    any
	interval time.Duration
	done     chan struct{}
	once     sync.Once
}

func (rt *stdioRuntime) newProgress(params *callToolParams) *progressReporter {
	if params == nil || params.Meta == nil {
		return nil
	}
	token, ok := params.Meta["progressToken"]
	if !ok || token == nil {
		return nil
	}
	return &progressReporter{
		fw:       rt.out,
		token:    token,
		interval: rt.cfg.progressInterval,
		done:     make(chan struct{}),
	}
}

func (p *progressReporter) start(toolName string) {
	p.send(0, "Running "+toolName)
	if p.interval <= 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(p.interval)
		defer ticker.Stop()
		beats := 0
		for {
			select {
			case <-ticker.C:
				beats++
				p.send(float64(beats), fmt.Sprintf("%s still running (%d progress heartbeat(s))", toolName, beats))
			case <-p.done:
				return
			}
		}
	}()
}

func (p *progressReporter) stop() {
	p.once.Do(func() { close(p.done) })
}

func (p *progressReporter) send(progress float64, message string) {
	_ = p.fw.writeJSON(map[string]any{
		"jsonrpc": "2.0",
		"method":  "notifications/progress",
		"params": map[string]any{
			"progressToken": p.token,
			"progress":      progress,
			"message":       message,
		},
	})
}

// textContent builds an MCP text content block.
func textContent(text string) map[string]any {
	return map[string]any{"type": "text", "text": text}
}

// truncateText caps a text payload at limit bytes and appends an explicit
// truncation notice. The cut is moved back to a UTF-8 boundary so multi-byte
// output is never split.
func truncateText(s string, limit int) (string, bool) {
	if limit <= 0 || len(s) <= limit {
		return s, false
	}
	head := s[:limit]
	for len(head) > 0 && !utf8.ValidString(head) {
		head = head[:len(head)-1]
	}
	marker := fmt.Sprintf(
		"\n\n[spacepro MCP] Result truncated: original %d bytes exceeded the %d-byte per-call output limit; first %d bytes retained. Narrow the command filters or run the CLI directly for the full result.",
		len(s), limit, len(head),
	)
	return head + marker, true
}

// imageMIME detects PNG/JPEG magic bytes so only real image payloads are
// returned as MCP image content.
func imageMIME(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}):
		return "image/png"
	case len(b) >= 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		return "image/jpeg"
	default:
		return ""
	}
}

type shotEnvelopeProbe struct {
	OK   bool `json:"ok"`
	Data struct {
		OutPath string `json:"out_path"`
	} `json:"data"`
}

// appendImageContent turns screenshot tool results (xr capture-shot and cast
// spatial-shot) into MCP image content blocks when the reported out_path is a
// real PNG/JPEG within the inline size cap. The text Envelope is kept as the
// first content block for agents that prefer structured metadata.
func (s *Server) appendImageContent(result *callToolResult, envelopeText string, maxImageBytes int) {
	var probe shotEnvelopeProbe
	if err := json.Unmarshal([]byte(envelopeText), &probe); err != nil || strings.TrimSpace(probe.Data.OutPath) == "" {
		return
	}
	path := probe.Data.OutPath
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return
	}
	if info.Size() > int64(maxImageBytes) {
		result.Content = append(result.Content, textContent(fmt.Sprintf(
			"[spacepro MCP] Screenshot at %s is %d bytes, above the %d-byte inline image cap; the Envelope reports the local file path.",
			path, info.Size(), maxImageBytes)))
		return
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	mime := imageMIME(b)
	if mime == "" {
		return
	}
	result.Content = append(result.Content, map[string]any{
		"type":     "image",
		"mimeType": mime,
		"data":     base64.StdEncoding.EncodeToString(b),
	})
}

// abortedCallResult builds the structured tool error returned when a call is
// cancelled by the client or hits its timeout. The wrapped Cobra handler and
// its subprocesses have already been signalled through the propagated context.
func abortedCallResult(err error) *callToolResult {
	code := "MCP_CALL_CANCELLED"
	message := "Tool call was cancelled via notifications/cancelled; the propagated context was cancelled and child processes were terminated."
	retryable := false
	if errors.Is(err, context.DeadlineExceeded) {
		code = "MCP_CALL_TIMEOUT"
		message = "Tool call exceeded its per-call timeout; the propagated context was cancelled and adb/other child processes were terminated."
		retryable = true
	}
	env := cli.Envelope{
		OK:            false,
		SchemaVersion: cli.SchemaVersion,
		Command:       "mcp tools/call",
		Error: &cli.ErrorDetail{
			Code:      code,
			Category:  cli.CategoryRuntime,
			Message:   message,
			Retryable: retryable,
		},
	}
	b, _ := json.Marshal(env)
	return &callToolResult{
		Content: []map[string]any{textContent(string(b))},
		IsError: true,
	}
}

func readonlyBlockedResult(matched *schema.CommandSpec) *callToolResult {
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
		Content: []map[string]any{textContent(string(b))},
		IsError: true,
	}
}
