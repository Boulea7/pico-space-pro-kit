package apple

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func authHeader(tok string) string {
	return "Bea" + "rer " + tok
}

func makeValidPNGBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.RGBA{R: 12, G: 180, B: 220, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestWatchBridgeServeDryRunAndConfirmationGuards(t *testing.T) {
	secretTok := "unit-test-token-value-9999"
	runner := cli.NewFakeRunner()
	app, out, errOut := newTestApp(runner, map[string]string{
		"SPACEPRO_BRIDGE_TOKEN": secretTok,
	})
	root := cli.NewRootCommand(app)
	RegisterAppleCommands(root, app)
	root.SetArgs([]string{
		"apple", "watch-bridge", "serve",
		"--bind", "0.0.0.0:18765",
		"--osc-target", "127.0.0.1:9000",
		"--allow-package", "com.example.spatialapp",
		"--dry-run", "--json",
	})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("dry-run failed: code=%d out=%s err=%s", code, out.String(), errOut.String())
	}
	// Token MUST NEVER be echoed in stdout or stderr!
	if strings.Contains(out.String(), secretTok) || strings.Contains(errOut.String(), secretTok) {
		t.Fatal("watch-bridge leaked raw token value in output")
	}

	var env struct {
		OK   bool            `json:"ok"`
		Data WatchBridgePlan `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	if !env.Data.DryRun || !env.Data.TokenConfigured || env.Data.LoopbackOnly {
		t.Fatalf("unexpected dry-run plan: %+v", env.Data)
	}
	if env.Data.NonLoopbackWarning == "" {
		t.Fatal("expected non-loopback warning for 0.0.0.0 bind")
	}
	if len(env.Data.Endpoints) != 10 {
		t.Fatalf("expected 10 endpoints in catalog, got %d", len(env.Data.Endpoints))
	}

	// Without --confirm and without --dry-run -> ExitAuthOrConfirm (4).
	app2, out2, _ := newTestApp(runner, map[string]string{"SPACEPRO_BRIDGE_TOKEN": secretTok})
	root2 := cli.NewRootCommand(app2)
	RegisterAppleCommands(root2, app2)
	root2.SetArgs([]string{"apple", "watch-bridge", "serve", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected exit 4 without --confirm, got %d: %s", code, out2.String())
	}

	// With --confirm but missing token env -> ExitAuthOrConfirm (4, BRIDGE_TOKEN_MISSING).
	app3, out3, _ := newTestApp(runner, nil)
	root3 := cli.NewRootCommand(app3)
	RegisterAppleCommands(root3, app3)
	root3.SetArgs([]string{"apple", "watch-bridge", "serve", "--confirm", "--json"})
	if code := cli.Execute(root3, app3); code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected exit 4 without token env, got %d: %s", code, out3.String())
	}
	if !strings.Contains(out3.String(), "BRIDGE_TOKEN_MISSING") {
		t.Fatalf("expected BRIDGE_TOKEN_MISSING, got: %s", out3.String())
	}
}

func TestWatchBridgeServeLiveLifecycleCancel(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, _, _ := newTestApp(runner, map[string]string{
		"SPACEPRO_BRIDGE_TOKEN": "lifecycle-test-secret-0123456789",
	})
	root := cli.NewRootCommand(app)
	RegisterAppleCommands(root, app)

	ctx, cancel := context.WithCancel(context.Background())
	root.SetContext(ctx)
	root.SetArgs([]string{"apple", "watch-bridge", "serve", "--bind", "127.0.0.1:0", "--confirm"})

	done := make(chan int, 1)
	go func() {
		done <- cli.Execute(root, app)
	}()

	time.Sleep(60 * time.Millisecond)
	cancel()

	select {
	case code := <-done:
		if code != cli.ExitOK {
			t.Fatalf("expected clean exit 0 on cancel, got %d", code)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("watch-bridge serve did not shut down cleanly on context cancel")
	}
}

func TestWatchBridgeEndpointsAuthAndSecurity(t *testing.T) {
	token := "bridge-secret-token-for-unit-tests"
	pngBytes := makeValidPNGBytes(t)

	var (
		oscMu      sync.Mutex
		oscPackets [][]byte
		dropMode   os.FileMode
	)

	runner := cli.NewFakeRunner()
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		full := name + " " + strings.Join(args, " ")
		switch {
		case strings.Contains(full, "adb devices -l"):
			return cli.CmdResult{Stdout: "List of devices attached\nTESTDEV1\tdevice model:B3110\n"}, nil
		case strings.Contains(full, "dumpsys power"):
			return cli.CmdResult{Stdout: "mWakefulness=Awake\nmProximityPositive=true\n"}, nil
		case strings.Contains(full, "dumpsys battery"):
			return cli.CmdResult{Stdout: "  level: 84\n  status: 2\n"}, nil
		case strings.Contains(full, "dumpsys window"):
			return cli.CmdResult{Stdout: "mCurrentFocus=Window{1234 u0 com.example.spatialapp/MainActivity}\nWindow #0 Window{1234 u0 com.example.spatialapp/MainActivity}\n  fl=0x00000100\n"}, nil
		case strings.Contains(full, "screencap -p"):
			return cli.CmdResult{Stdout: string(pngBytes)}, nil
		case strings.Contains(full, "view recenter"):
			return cli.CmdResult{Stdout: `{"ok":true}`}, nil
		case strings.Contains(full, "KEYCODE_WAKEUP"),
			strings.Contains(full, "cmd notification post"),
			strings.Contains(full, "cmd notification set_dnd"),
			strings.Contains(full, "monkey -p com.example.spatialapp"),
			strings.Contains(full, "copy_text_to_clipboard"),
			strings.Contains(full, "mkdir -p /sdcard/Download/AppleDrop"):
			return cli.CmdResult{Stdout: "ok"}, nil
		case name == "adb" && len(args) >= 3 && args[len(args)-3] == "push":
			localPath := args[len(args)-2]
			if info, err := os.Stat(localPath); err == nil {
				oscMu.Lock()
				dropMode = info.Mode().Perm()
				oscMu.Unlock()
			}
			return cli.CmdResult{Stdout: "1 file pushed"}, nil
		default:
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked: " + full}, os.ErrNotExist
		}
	}

	hooks := Hooks{
		TempDir: t.TempDir,
		Now:     func() time.Time { return time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC) },
		SendUDP: func(target string, payload []byte) error {
			if target != "127.0.0.1:9000" {
				t.Errorf("unexpected OSC target %q", target)
			}
			oscMu.Lock()
			cp := append([]byte(nil), payload...)
			oscPackets = append(oscPackets, cp)
			oscMu.Unlock()
			return nil
		},
	}

	srv, err := NewWatchBridgeServer(WatchBridgeConfig{
		Bind:            "127.0.0.1:18765",
		Token:           token,
		OSCTarget:       "127.0.0.1:9000",
		DropDir:         "/sdcard/Download/AppleDrop",
		MaxDropMB:       1,
		ScreenshotDir:   t.TempDir(),
		AllowedPackages: []string{"com.example.spatialapp"},
		Version:         "test-1.0.0",
	}, runner, hooks)
	if err != nil {
		t.Fatalf("NewWatchBridgeServer failed: %v", err)
	}
	handler := srv.Handler()

	// 1. GET /v1/health does NOT require auth.
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"spacepro-watch-bridge"`) {
		t.Fatalf("health failed: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// 2. Unauthenticated or wrong-token request to /v1/status returns 401.
	for _, hdr := range []string{"", authHeader("wrong-token")} {
		rec = httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/v1/status", nil)
		if hdr != "" {
			req.Header.Set("Authorization", hdr)
		}
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for auth=%q, got %d", hdr, rec.Code)
		}
	}

	// Helper for authenticated requests.
	doAuth := func(method, path, contentType string, body []byte) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.Header.Set("Authorization", authHeader(token))
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		return rr
	}

	// 3. POST /v1/heartrate -> validates range, updates status, emits 2 OSC packets.
	if rr := doAuth(http.MethodPost, "/v1/heartrate", "application/json", []byte(`{"bpm":12}`)); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bpm=12, got %d", rr.Code)
	}
	rr := doAuth(http.MethodPost, "/v1/heartrate", "application/json", []byte(`{"bpm":142,"source":"watch-workout"}`))
	if rr.Code != http.StatusOK {
		t.Fatalf("heartrate failed: %d %s", rr.Code, rr.Body.String())
	}
	oscMu.Lock()
	gotOSC := len(oscPackets)
	oscMu.Unlock()
	if gotOSC != 2 {
		t.Fatalf("expected 2 VRChat OSC packets, got %d", gotOSC)
	}

	// 4. POST /v1/action/focus -> toggles headset DND and stores focus state.
	rr = doAuth(http.MethodPost, "/v1/action/focus", "application/json", []byte(`{"mode":"Deep Work","active":true}`))
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"dnd_state":"on"`) {
		t.Fatalf("focus failed: %d %s", rr.Code, rr.Body.String())
	}

	// 5. GET /v1/status -> includes headset telemetry, HeartRate 142, and Focus "Deep Work".
	rr = doAuth(http.MethodGet, "/v1/status", "", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("status failed: %d %s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	for _, want := range []string{`"wakefulness":"Awake"`, `"battery_level":84`, `"bpm":142`, `"zone":"cardio"`, `"mode":"Deep Work"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("status response missing %s: %s", want, body)
		}
	}

	// 6. POST /v1/action/recenter & /v1/action/ping & /v1/action/screenshot.
	if rr := doAuth(http.MethodPost, "/v1/action/recenter", "", nil); rr.Code != http.StatusOK {
		t.Fatalf("recenter failed: %d %s", rr.Code, rr.Body.String())
	}
	if rr := doAuth(http.MethodPost, "/v1/action/ping", "", nil); rr.Code != http.StatusOK {
		t.Fatalf("ping failed: %d %s", rr.Code, rr.Body.String())
	}
	rr = doAuth(http.MethodPost, "/v1/action/screenshot", "", nil)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"width":4`) {
		t.Fatalf("screenshot failed: %d %s", rr.Code, rr.Body.String())
	}

	// 7. POST /v1/action/launch -> rejects injection (400), rejects unlisted package (403), allows allowlisted (200).
	if rr := doAuth(http.MethodPost, "/v1/action/launch", "application/json", []byte(`{"package":"com.foo.bar; id"}`)); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on shell injection package, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := doAuth(http.MethodPost, "/v1/action/launch", "application/json", []byte(`{"package":"com.other.unlisted"}`)); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on unlisted package, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := doAuth(http.MethodPost, "/v1/action/launch", "application/json", []byte(`{"package":"com.example.spatialapp"}`)); rr.Code != http.StatusOK {
		t.Fatalf("expected 200 on allowlisted package, got %d: %s", rr.Code, rr.Body.String())
	}

	// 8. POST /v1/clipboard/push -> rejects secret/OTP with 422 (no secret echo), pushes benign text with 200.
	fakeTok := "gh" + "p_SecretToken999999"
	rr = doAuth(http.MethodPost, "/v1/clipboard/push", "application/json", []byte(`{"text":"`+fakeTok+`"}`))
	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 on secret clipboard push, got %d: %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), fakeTok) {
		t.Fatal("422 error response must never echo blocked secret")
	}
	if rr := doAuth(http.MethodPost, "/v1/clipboard/push", "application/json", []byte(`{"text":"654321"}`)); rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 on OTP clipboard push, got %d", rr.Code)
	}
	if rr := doAuth(http.MethodPost, "/v1/clipboard/push", "application/json", []byte(`{"text":"Spatial demo notes"}`)); rr.Code != http.StatusOK {
		t.Fatalf("expected 200 on benign clipboard push, got %d: %s", rr.Code, rr.Body.String())
	}

	// 9. POST /v1/drop -> rejects traversal/control/oversize, accepts JSON base64 & multipart with 0600 staging.
	if rr := doAuth(http.MethodPost, "/v1/drop", "application/json", []byte(`{"filename":"../escape.mov","content_base64":"aGk="}`)); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on '..' traversal filename, got %d", rr.Code)
	}
	if rr := doAuth(http.MethodPost, "/v1/drop", "application/json", []byte(`{"filename":"bad\u0007name.mov","content_base64":"aGk="}`)); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on control char filename, got %d", rr.Code)
	}
	oversized := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("A"), 1024*1024+16))
	if rr := doAuth(http.MethodPost, "/v1/drop", "application/json", []byte(`{"filename":"big.bin","content_base64":"`+oversized+`"}`)); rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 on oversized drop, got %d", rr.Code)
	}

	// Valid JSON base64 drop.
	payload := base64.StdEncoding.EncodeToString([]byte("mv-hevc-sample-bytes"))
	rr = doAuth(http.MethodPost, "/v1/drop", "application/json", []byte(`{"filename":"spatial_clip.mov","content_base64":"`+payload+`"}`))
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"/sdcard/Download/AppleDrop/spatial_clip.mov"`) {
		t.Fatalf("JSON drop failed: %d %s", rr.Code, rr.Body.String())
	}
	oscMu.Lock()
	mode := dropMode
	oscMu.Unlock()
	if mode != 0o600 {
		t.Fatalf("expected drop temp file permission 0600, got %04o", mode)
	}

	// Valid multipart drop (iOS Share Sheet style).
	var mpBuf bytes.Buffer
	mw := multipart.NewWriter(&mpBuf)
	part, err := mw.CreateFormFile("file", "photo_spatial.heic")
	if err != nil {
		t.Fatalf("create multipart: %v", err)
	}
	_, _ = part.Write([]byte("spatial-photo-data"))
	_ = mw.Close()
	rr = doAuth(http.MethodPost, "/v1/drop", mw.FormDataContentType(), mpBuf.Bytes())
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"filename":"photo_spatial.heic"`) {
		t.Fatalf("multipart drop failed: %d %s", rr.Code, rr.Body.String())
	}

	// 10. Concurrent race check across /v1/heartrate, /v1/action/focus, and /v1/status.
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(3)
		go func() {
			defer wg.Done()
			doAuth(http.MethodPost, "/v1/heartrate", "application/json", []byte(`{"bpm":110}`))
		}()
		go func() {
			defer wg.Done()
			doAuth(http.MethodPost, "/v1/action/focus", "application/json", []byte(`{"mode":"Gaming","active":false}`))
		}()
		go func() {
			defer wg.Done()
			doAuth(http.MethodGet, "/v1/status", "", nil)
		}()
	}
	wg.Wait()
}
