package captions

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newTestApp(runner *cli.FakeRunner, env map[string]string) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var out, errOut bytes.Buffer
	app := &cli.App{
		Runner: runner,
		In:     strings.NewReader(""),
		Out:    &out,
		ErrOut: &errOut,
		Getenv: func(k string) string {
			if env != nil {
				return env[k]
			}
			return ""
		},
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "test",
	}
	return app, &out, &errOut
}

// writeServerWSFrame writes an unmasked RFC 6455 server->client text/close frame for tests.
func writeServerWSFrame(w io.Writer, opcode byte, payload []byte) error {
	var hdr [10]byte
	hdr[0] = 0x80 | (opcode & 0x0f)
	n := len(payload)
	idx := 2
	switch {
	case n < 126:
		hdr[1] = byte(n)
	case n <= 65535:
		hdr[1] = 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(n))
		idx = 4
	default:
		hdr[1] = 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(n))
		idx = 10
	}
	if _, err := w.Write(hdr[:idx]); err != nil {
		return err
	}
	if n > 0 {
		_, err := w.Write(payload)
		return err
	}
	return nil
}

func newMockHoloVoiceServer(t *testing.T, allowWS bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/health":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(HealthResponse{
				OK:            true,
				Version:       "0.1.0",
				Provider:      "demo",
				Running:       true,
				SampleRateHZ:  16000,
				WSPath:        "/ws/captions",
				SSEPath:       "/api/v1/events",
				SpeakersCount: 2,
				SegmentsCount: 4,
				ProvidersReady: map[string]bool{
					"demo":   true,
					"openai": false,
					"doubao": false,
					"local":  false,
				},
			})

		case r.Method == http.MethodPatch && r.URL.Path == "/api/v1/config":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"ok":true}`)

		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/speakers":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"speakers": []Speaker{
					{ID: "me", Name: "Me", Role: "self", Enrolled: true, Confidence: 0.96, Anchor: Anchor{AzimuthDeg: 0, ElevationDeg: -10, DistanceM: 0.8, Pinned: true}, Active: true},
					{ID: "alice", Name: "Alice", Role: "interlocutor", Enrolled: true, Confidence: 0.92, Anchor: Anchor{AzimuthDeg: -28, ElevationDeg: 2, DistanceM: 1.8}, Active: true},
				},
			})

		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/speakers/enroll":
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": true,
				"speaker": Speaker{
					ID:         fmt.Sprint(req["speaker_id"]),
					Name:       fmt.Sprint(req["name"]),
					Role:       fmt.Sprint(req["role"]),
					Enrolled:   true,
					Confidence: 0.98,
				},
			})

		case r.URL.Path == "/ws/captions":
			if !allowWS {
				http.Error(w, "ws disabled", http.StatusServiceUnavailable)
				return
			}
			secKey := r.Header.Get("Sec-WebSocket-Key")
			hj, ok := w.(http.Hijacker)
			if !ok {
				http.Error(w, "hijack unsupported", http.StatusInternalServerError)
				return
			}
			conn, rw, err := hj.Hijack()
			if err != nil {
				return
			}
			defer conn.Close()
			_, _ = fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", computeWSAccept(secKey))
			_ = rw.Flush()

			ev1, _ := json.Marshal(CaptionEvent{
				Type: "caption.partial",
				TSMS: 1000,
				Segment: &CaptionSegment{
					ID: "seg-1", SpeakerID: "alice", SpeakerName: "Alice", IsSelf: false,
					Text: "Testing spatial...", IsFinal: false, Confidence: 0.88,
					Anchor: &Anchor{AzimuthDeg: -25, DistanceM: 1.7},
				},
			})
			ev2, _ := json.Marshal(CaptionEvent{
				Type: "caption.final",
				TSMS: 2000,
				Segment: &CaptionSegment{
					ID: "seg-1", SpeakerID: "alice", SpeakerName: "Alice", IsSelf: false,
					Text: "Testing spatial subtitles on Space Pro.", Translation: "正在测试 Space Pro 空间字幕。",
					IsFinal: true, Confidence: 0.95,
					Anchor: &Anchor{AzimuthDeg: -25, DistanceM: 1.7},
				},
			})
			_ = writeServerWSFrame(conn, 0x1, ev1)
			_ = writeServerWSFrame(conn, 0x1, ev2)
			_ = writeServerWSFrame(conn, 0x8, nil)

		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/events":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher, _ := w.(http.Flusher)
			ev, _ := json.Marshal(CaptionEvent{
				Type: "caption.final",
				TSMS: 3000,
				Segment: &CaptionSegment{
					ID: "seg-sse", SpeakerID: "me", SpeakerName: "Me", IsSelf: true,
					Text: "SSE fallback works cleanly.", IsFinal: true, Confidence: 0.99,
				},
			})
			_, _ = fmt.Fprintf(w, "data: %s\n\n", ev)
			if flusher != nil {
				flusher.Flush()
			}

		default:
			http.NotFound(w, r)
		}
	}))
}

func TestCaptionsStatusSpeakersAndEnroll(t *testing.T) {
	srv := newMockHoloVoiceServer(t, true)
	defer srv.Close()

	runner := cli.NewFakeRunner()
	hooks := Hooks{HTTPClient: srv.Client()}

	// 1. status
	app, out, _ := newTestApp(runner, nil)
	root := cli.NewRootCommand(app)
	RegisterCaptionsCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"captions", "status", "--url", srv.URL, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("status exit=%d out=%s", code, out.String())
	}
	var statusEnv struct {
		OK   bool         `json:"ok"`
		Data StatusResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &statusEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !statusEnv.Data.Reachable || !statusEnv.Data.Running || !statusEnv.Data.ProvidersReady["demo"] {
		t.Fatalf("unexpected status: %+v", statusEnv.Data)
	}

	// 2. speakers
	app2, out2, _ := newTestApp(runner, nil)
	root2 := cli.NewRootCommand(app2)
	RegisterCaptionsCommandsWithHooks(root2, app2, hooks)
	root2.SetArgs([]string{"captions", "speakers", "--url", srv.URL, "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("speakers exit=%d out=%s", code, out2.String())
	}
	var spkEnv struct {
		OK   bool           `json:"ok"`
		Data SpeakersResult `json:"data"`
	}
	if err := json.Unmarshal(out2.Bytes(), &spkEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if spkEnv.Data.Count != 2 || spkEnv.Data.Speakers[0].Role != "self" {
		t.Fatalf("unexpected speakers: %+v", spkEnv.Data)
	}

	// 3. enroll with temporary PCM file
	pcmPath := filepath.Join(t.TempDir(), "sample.pcm")
	if err := os.WriteFile(pcmPath, []byte{0, 1, 2, 3}, 0o644); err != nil {
		t.Fatal(err)
	}
	app3, out3, _ := newTestApp(runner, nil)
	root3 := cli.NewRootCommand(app3)
	RegisterCaptionsCommandsWithHooks(root3, app3, hooks)
	root3.SetArgs([]string{"captions", "enroll", "--url", srv.URL, "--speaker-id", "me", "--name", "Me", "--pcm-file", pcmPath, "--json"})
	if code := cli.Execute(root3, app3); code != cli.ExitOK {
		t.Fatalf("enroll exit=%d out=%s", code, out3.String())
	}
	var enrEnv struct {
		OK   bool         `json:"ok"`
		Data EnrollResult `json:"data"`
	}
	if err := json.Unmarshal(out3.Bytes(), &enrEnv); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !enrEnv.Data.HasPCM || enrEnv.Data.Speaker == nil || !enrEnv.Data.Speaker.Enrolled {
		t.Fatalf("unexpected enroll result: %+v", enrEnv.Data)
	}
}

func TestCaptionsStreamWebSocketAndSSEFallback(t *testing.T) {
	// 1. WebSocket live NDJSON stream
	srvWS := newMockHoloVoiceServer(t, true)
	defer srvWS.Close()

	runner := cli.NewFakeRunner()
	app, out, _ := newTestApp(runner, nil)
	root := cli.NewRootCommand(app)
	RegisterCaptionsCommandsWithHooks(root, app, Hooks{HTTPClient: srvWS.Client()})
	root.SetArgs([]string{"captions", "stream", "--url", srvWS.URL, "--transport", "ws", "--ndjson", "--max-events", "2"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("ws stream exit=%d out=%s", code, out.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 NDJSON caption events, got %d:\n%s", len(lines), out.String())
	}
	var second CaptionEvent
	if err := json.Unmarshal([]byte(lines[1]), &second); err != nil {
		t.Fatalf("invalid ndjson line: %v", err)
	}
	if second.Type != "caption.final" || second.Segment == nil || second.Segment.SpeakerID != "alice" {
		t.Fatalf("unexpected ws event: %+v", second)
	}

	// 2. Auto transport falls back cleanly to SSE when WS endpoint is unavailable.
	srvSSE := newMockHoloVoiceServer(t, false)
	defer srvSSE.Close()

	app2, out2, _ := newTestApp(runner, nil)
	root2 := cli.NewRootCommand(app2)
	RegisterCaptionsCommandsWithHooks(root2, app2, Hooks{HTTPClient: srvSSE.Client()})
	root2.SetArgs([]string{"captions", "stream", "--url", srvSSE.URL, "--transport", "auto", "--final-only", "--max-events", "1"})

	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("sse fallback exit=%d out=%s", code, out2.String())
	}
	if !strings.Contains(out2.String(), "SSE fallback works cleanly.") || !strings.Contains(out2.String(), "[Me (self)]") {
		t.Fatalf("unexpected human TTY SSE output: %s", out2.String())
	}
}

type fakeDaemonProc struct {
	reader  io.Reader
	stopped bool
}

func (f *fakeDaemonProc) Stdout() io.Reader { return f.reader }
func (f *fakeDaemonProc) Stop() error       { f.stopped = true; return nil }

func TestCaptionsRunNoHTTPAndCredentialGuard(t *testing.T) {
	// 1. Missing OPENAI_API_KEY returns ExitAuthOrConfirm (4).
	runner := cli.NewFakeRunner()
	app, out, _ := newTestApp(runner, map[string]string{})
	root := cli.NewRootCommand(app)
	RegisterCaptionsCommands(root, app)
	root.SetArgs([]string{"captions", "run", "--provider", "openai", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected ExitAuthOrConfirm(4) when OPENAI_API_KEY missing, got %d; out=%s", code, out.String())
	}

	// 2. Pure stdio NDJSON mode spawns holovoice-daemon --no-http --ndjson and streams events cleanly.
	evBytes, _ := json.Marshal(CaptionEvent{
		Type: "caption.final",
		TSMS: 4000,
		Segment: &CaptionSegment{
			ID: "seg-stdio", SpeakerID: "kenji", SpeakerName: "Kenji",
			Text: "Stdio NDJSON caption pipeline verified.", IsFinal: true, Confidence: 0.94,
		},
	})
	fakeProc := &fakeDaemonProc{reader: bufio.NewReader(bytes.NewReader(append(evBytes, '\n')))}
	var spawnedArgs []string

	hooks := Hooks{
		SpawnDaemon: func(ctx context.Context, bin string, args []string) (DaemonProcess, error) {
			spawnedArgs = append([]string(nil), args...)
			return fakeProc, nil
		},
	}

	app2, out2, _ := newTestApp(runner, nil)
	root2 := cli.NewRootCommand(app2)
	RegisterCaptionsCommandsWithHooks(root2, app2, hooks)
	root2.SetArgs([]string{"captions", "run", "--provider", "demo", "--daemon-bin", "/fake/holovoice-daemon", "--no-http", "--ndjson", "--max-events", "1"})

	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("run --no-http exit=%d out=%s", code, out2.String())
	}
	if !fakeProc.stopped {
		t.Fatalf("expected spawned daemon to be stopped on exit")
	}
	if !strings.Contains(strings.Join(spawnedArgs, " "), "--no-http --ndjson") {
		t.Fatalf("expected --no-http --ndjson in daemon args, got %v", spawnedArgs)
	}
	if !strings.Contains(out2.String(), "Stdio NDJSON caption pipeline verified.") {
		t.Fatalf("missing caption in NDJSON output: %s", out2.String())
	}
}

func TestCaptionsDryRunDoesNotPatchAndTypoExits2AndEnrollRedacts(t *testing.T) {
	patchCalled := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPatch && r.URL.Path == "/api/v1/config" {
			patchCalled = true
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/api/v1/events" {
			w.Header().Set("Content-Type", "text/event-stream")
			ev, _ := json.Marshal(CaptionEvent{
				Type: "caption.final",
				TSMS: 5000,
				Segment: &CaptionSegment{
					ID: "seg-dr", SpeakerID: "me", SpeakerName: "Me", IsSelf: true,
					Text: "Dry-run safe stream.", IsFinal: true, Confidence: 0.99,
				},
			})
			_, _ = fmt.Fprintf(w, "data: %s\n\n", ev)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	runner := cli.NewFakeRunner()

	// 1. --dry-run stream with --provider MUST NOT mutate daemon via PATCH /api/v1/config.
	app, out, _ := newTestApp(runner, nil)
	root := cli.NewRootCommand(app)
	RegisterCaptionsCommandsWithHooks(root, app, Hooks{HTTPClient: srv.Client()})
	root.SetArgs([]string{"captions", "stream", "--url", srv.URL, "--transport", "sse", "--provider", "openai", "--dry-run", "--max-events", "1"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; out=%s", code, out.String())
	}
	if patchCalled {
		t.Fatalf("expected PATCH /api/v1/config NOT to be called under --dry-run")
	}

	// 2. Human enroll output redacts private IPv4 in endpoint URL (requires --capture-mic or --pcm-file).
	syntheticLAN := "http://" + "192." + "168.10.25:9488"
	app2, out2, _ := newTestApp(runner, nil)
	root2 := cli.NewRootCommand(app2)
	RegisterCaptionsCommands(root2, app2)
	root2.SetArgs([]string{"captions", "enroll", "--url", syntheticLAN, "--capture-mic", "--dry-run"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; out=%s", code, out2.String())
	}
	if strings.Contains(out2.String(), "192."+"168.10.25") {
		t.Fatalf("expected private IP redacted from human enroll output: %s", out2.String())
	}

	// 2b. Enroll without --pcm-file and without --capture-mic MUST fail with ExitValidation (2) & REAL_PCM_REQUIRED.
	appNoPCM, outNoPCM, _ := newTestApp(runner, nil)
	rootNoPCM := cli.NewRootCommand(appNoPCM)
	RegisterCaptionsCommands(rootNoPCM, appNoPCM)
	rootNoPCM.SetArgs([]string{"captions", "enroll", "--json"})
	if code := cli.Execute(rootNoPCM, appNoPCM); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation(2) when neither --pcm-file nor --capture-mic given, got %d; out=%s", code, outNoPCM.String())
	}
	if !strings.Contains(outNoPCM.String(), "REAL_PCM_REQUIRED") {
		t.Fatalf("expected REAL_PCM_REQUIRED error: %s", outNoPCM.String())
	}

	// 2c. Default provider for `captions run` is `local` (not `demo`), and discoverDaemonBinary finds ../holovoice-xr/engine/holovoice-daemon.
	fakeStat := func(p string) (os.FileInfo, error) {
		if p == "../holovoice-xr/engine/holovoice-daemon" {
			return os.Stat(os.Args[0])
		}
		return nil, os.ErrNotExist
	}
	appDef, outDef, _ := newTestApp(runner, nil)
	rootDef := cli.NewRootCommand(appDef)
	RegisterCaptionsCommandsWithHooks(rootDef, appDef, Hooks{StatFile: fakeStat})
	rootDef.SetArgs([]string{"captions", "run", "--dry-run", "--json"})
	if code := cli.Execute(rootDef, appDef); code != cli.ExitOK {
		t.Fatalf("expected exit 0 for default captions run --dry-run, got %d; out=%s", code, outDef.String())
	}
	var runEnv struct {
		Data RunPlanResult `json:"data"`
	}
	if err := json.Unmarshal(outDef.Bytes(), &runEnv); err != nil {
		t.Fatal(err)
	}
	if runEnv.Data.Provider != "local" || runEnv.Data.DaemonBinary != "../holovoice-xr/engine/holovoice-daemon" {
		t.Fatalf("expected default provider=local and sibling engine binary, got %+v", runEnv.Data)
	}

	// 3. Unknown subcommand typo returns ExitValidation (2) + JSON UNKNOWN_COMMAND.
	app3, out3, _ := newTestApp(runner, nil)
	root3 := cli.NewRootCommand(app3)
	RegisterCaptionsCommands(root3, app3)
	root3.SetArgs([]string{"captions", "typo", "--json"})
	if code := cli.Execute(root3, app3); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation(2) for typo, got %d; out=%s", code, out3.String())
	}
	if !strings.Contains(out3.String(), `"UNKNOWN_COMMAND"`) {
		t.Fatalf("expected UNKNOWN_COMMAND JSON error: %s", out3.String())
	}
}
