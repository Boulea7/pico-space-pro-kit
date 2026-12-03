package gazedrop

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newTestApp(runner *cli.FakeRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var out, errOut bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &out,
		ErrOut:      &errOut,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.3.0",
	}
	return app, &out, &errOut
}

func TestGazeDropStatusPeersSendAndTunnel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/health":
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "version": "0.1.0", "peer_id": "gd_self"})
		case "/api/v1/self":
			_ = json.NewEncoder(w).Encode(IdentityCard{PeerID: "gd_self", DisplayName: "Studio Mac", DeviceKind: "mac"})
		case "/api/v1/peers":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"self":                IdentityCard{PeerID: "gd_self", DisplayName: "Studio Mac", DeviceKind: "mac"},
				"peers":               []IdentityCard{{PeerID: "gd_hmd1", DisplayName: "Space Pro", DeviceKind: "pico-space-pro", Capabilities: []string{"file_beam", "context_capsule"}}},
				"sessions":            []GazeSession{{SessionID: "gs_1", PeerID: "gd_hmd1", Sigil: "◈ ⬡ △ ⌘", Status: "locked"}},
				"pending_inbox_count": 1,
			})
		case "/api/v1/beam/file":
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "transfer_id": "tx_1"})
		case "/api/v1/beam/capsule":
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "capsule_id": "cap_1", "status": "pending_approval"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	runner := cli.NewFakeRunner()
	hooks := Hooks{HTTPClient: srv.Client()}

	// 1. status
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterGazeDropCommandsWithHooks(root, app, hooks)
	root.SetArgs([]string{"gazedrop", "status", "--url", srv.URL, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("status exit=%d out=%s", code, out.String())
	}
	var stEnv struct {
		OK   bool         `json:"ok"`
		Data StatusResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &stEnv); err != nil || !stEnv.Data.Reachable || stEnv.Data.Self == nil {
		t.Fatalf("unexpected status: %v %+v", err, stEnv)
	}

	// 2. peers
	app2, out2, _ := newTestApp(runner)
	root2 := cli.NewRootCommand(app2)
	RegisterGazeDropCommandsWithHooks(root2, app2, hooks)
	root2.SetArgs([]string{"gazedrop", "peers", "--url", srv.URL, "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("peers exit=%d out=%s", code, out2.String())
	}
	var pEnv struct {
		Data PeersResult `json:"data"`
	}
	if err := json.Unmarshal(out2.Bytes(), &pEnv); err != nil || pEnv.Data.Count != 1 || pEnv.Data.PendingInboxCount != 1 {
		t.Fatalf("unexpected peers: %v %+v", err, pEnv)
	}

	// 3. send file
	sample := filepath.Join(t.TempDir(), "shot.png")
	_ = os.WriteFile(sample, []byte("PNG-BYTES"), 0o644)
	app3, out3, _ := newTestApp(runner)
	root3 := cli.NewRootCommand(app3)
	RegisterGazeDropCommandsWithHooks(root3, app3, hooks)
	root3.SetArgs([]string{"gazedrop", "send", "--url", srv.URL, "--peer", "gd_hmd1", "--file", sample, "--json"})
	if code := cli.Execute(root3, app3); code != cli.ExitOK {
		t.Fatalf("send file exit=%d out=%s", code, out3.String())
	}
	var fEnv struct {
		Data SendResult `json:"data"`
	}
	if err := json.Unmarshal(out3.Bytes(), &fEnv); err != nil || fEnv.Data.Kind != "file" || fEnv.Data.SHA256 == "" {
		t.Fatalf("unexpected send file: %v %+v", err, fEnv)
	}

	// 4. send capsule
	app4, out4, _ := newTestApp(runner)
	root4 := cli.NewRootCommand(app4)
	RegisterGazeDropCommandsWithHooks(root4, app4, hooks)
	root4.SetArgs([]string{"gazedrop", "send", "--url", srv.URL, "--peer", "gd_hmd1", "--cwd", t.TempDir(), "--intent", "Review PR", "--json"})
	if code := cli.Execute(root4, app4); code != cli.ExitOK {
		t.Fatalf("send capsule exit=%d out=%s", code, out4.String())
	}

	// 5. tunnel ssh mode dry-run
	app5, out5, _ := newTestApp(runner)
	root5 := cli.NewRootCommand(app5)
	RegisterGazeDropCommandsWithHooks(root5, app5, hooks)
	root5.SetArgs([]string{"gazedrop", "tunnel", "--mode", "ssh", "--dry-run", "--json"})
	if code := cli.Execute(root5, app5); code != cli.ExitOK {
		t.Fatalf("tunnel ssh dry-run exit=%d out=%s", code, out5.String())
	}
}
