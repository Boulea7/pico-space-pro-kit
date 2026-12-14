package xr

import (
	"encoding/json"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/assistant"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// TestXRAssistantMount verifies the T52 assistant package group is mounted
// under `xr assistant` through the B-owned xr tree (no cmd/spacepro change).
func TestXRAssistantMount(t *testing.T) {
	app, out, _ := newXRTestApp(cli.NewFakeRunner())
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	root.SetArgs([]string{"xr", "assistant", "catalog", "--tier", "safe", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("xr assistant catalog exit=%d out=%s", code, out.String())
	}
	var env struct {
		Data assistant.CatalogResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.Total != 104 || env.Data.Matched != 5 {
		t.Fatalf("xr-mounted assistant catalog wrong: total=%d matched=%d", env.Data.Total, env.Data.Matched)
	}

	// The group is reachable and its leaves are read-only.
	group, _, err := root.Find([]string{"xr", "assistant"})
	if err != nil || group == nil {
		t.Fatalf("xr assistant group missing: %v", err)
	}
	for _, leaf := range []string{"catalog", "intents", "observe"} {
		c, _, err := root.Find([]string{"xr", "assistant", leaf})
		if err != nil || c == nil {
			t.Fatalf("xr assistant %s missing: %v", leaf, err)
		}
		if cli.IsMutating(c) {
			t.Fatalf("xr assistant %s must be read-only", leaf)
		}
	}
}
