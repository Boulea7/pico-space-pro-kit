package xr

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/mcp"
)

// t38BuildXRRoot builds an isolated root containing only the xr command tree,
// exactly as the MCP server builds a fresh root per introspection/call.
func t38BuildXRRoot(app *cli.App) *cobra.Command {
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	return root
}

type t38MCPContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type t38MCPCallResult struct {
	Content []t38MCPContent `json:"content"`
	IsError bool            `json:"isError"`
}

func t38CallTool(t *testing.T, srv *mcp.Server, id int, tool string, args map[string]any) t38MCPCallResult {
	t.Helper()
	req := map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      tool,
			"arguments": args,
		},
	}
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	resp := srv.HandleMessage(context.Background(), raw)
	if resp == nil {
		t.Fatalf("nil response for %s", tool)
	}
	if resp.Error != nil {
		t.Fatalf("JSON-RPC error for %s: code=%d message=%s", tool, resp.Error.Code, resp.Error.Message)
	}
	b, err := json.Marshal(resp.Result)
	if err != nil {
		t.Fatal(err)
	}
	var cr t38MCPCallResult
	if err := json.Unmarshal(b, &cr); err != nil {
		t.Fatalf("decode call result for %s: %v (%s)", tool, err, string(b))
	}
	return cr
}

// TestT38MCPReadOnlyBlocksEveryWriteAction is the acceptance table for T38:
// every write-capable xr leaf (including the legacy mixed-action wrappers
// whose write sub-actions previously bypassed the readonly gate) must return
// the deterministic MCP_READONLY_BLOCKED envelope on a default readonly server.
func TestT38MCPReadOnlyBlocksEveryWriteAction(t *testing.T) {
	srv := &mcp.Server{
		AllowWrite: false,
		BuildRoot:  t38BuildXRRoot,
		Runner:     cli.NewFakeRunner(),
		Version:    "t38-test",
	}

	cases := []struct {
		name string
		tool string
		args map[string]any
	}{
		{"interact act", "spacepro_xr_interact", map[string]any{"mode": "act", "package": "com.example.x", "text": "OK", "action": "click"}},
		{"interact perform", "spacepro_xr_interact", map[string]any{"mode": "perform", "node": "node-1", "action_id": 1}},
		{"emulator start", "spacepro_xr_emulator", map[string]any{"action": "start", "avd": "PICO-AVD"}},
		{"emulator stop", "spacepro_xr_emulator", map[string]any{"action": "stop"}},
		{"spatialml setup", "spacepro_xr_spatialml", map[string]any{"action": "setup"}},
		{"capture-shot launch", "spacepro_xr_capture_shot", map[string]any{"launch": true, "package": "com.example.x"}},
		{"app-function run reboot", "spacepro_xr_app_function_run", map[string]any{"args": []any{"system_control.reboot"}, "confirm": true}},
		{"system timeout-off", "spacepro_xr_system_timeout_off", map[string]any{"confirm": true}},
		{"view recenter", "spacepro_xr_view_recenter", map[string]any{}},
		{"clipboard set", "spacepro_xr_clipboard_set", map[string]any{"text": "t38-clipboard"}},
		{"input text", "spacepro_xr_input_text", map[string]any{"args": []any{"hello"}}},
		{"input key", "spacepro_xr_input_key", map[string]any{"args": []any{"BACK"}}},
		{"input tap", "spacepro_xr_input_tap", map[string]any{"x": float64(100), "y": float64(200)}},
	}

	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cr := t38CallTool(t, srv, i+1, tc.tool, tc.args)
			if !cr.IsError || len(cr.Content) == 0 {
				t.Fatalf("%s: expected isError result, got %+v", tc.name, cr)
			}
			if !strings.Contains(cr.Content[0].Text, "MCP_READONLY_BLOCKED") {
				t.Fatalf("%s: expected MCP_READONLY_BLOCKED, got text=%s", tc.name, cr.Content[0].Text)
			}
		})
	}
}

// TestT38MCPReadOnlyListsAndRunsReadLeaves verifies the new read-only
// high-level leaves are exposed and executable through the readonly MCP
// server, while the reclassified mixed write leaves are absent from tools/list.
func TestT38MCPReadOnlyListsAndRunsReadLeaves(t *testing.T) {
	serial := "FAKE-T38-MCP-STATUS"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("dumpsys battery", cli.CmdResult{Stdout: hlStatusShellFixture}, nil)

	srv := &mcp.Server{
		AllowWrite: false,
		BuildRoot:  t38BuildXRRoot,
		Runner:     runner,
		Version:    "t38-test",
	}

	listResp := srv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	if listResp == nil || listResp.Error != nil {
		t.Fatalf("tools/list failed: %+v", listResp)
	}
	listRaw, _ := json.Marshal(listResp.Result)
	listStr := string(listRaw)
	for _, want := range []string{
		"spacepro_xr_system_status",
		"spacepro_xr_screenshot",
		"spacepro_xr_clipboard_get",
	} {
		if !strings.Contains(listStr, want) {
			t.Fatalf("readonly tools/list must include %s: %s", want, listStr)
		}
	}
	for _, gone := range []string{
		"spacepro_xr_interact",
		"spacepro_xr_emulator",
		"spacepro_xr_spatialml",
		"spacepro_xr_capture_shot",
		"spacepro_xr_system_timeout_off",
		"spacepro_xr_clipboard_set",
		"spacepro_xr_input_key",
		"spacepro_xr_input_tap",
		"spacepro_xr_input_text",
	} {
		if strings.Contains(listStr, `"name":"`+gone+`"`) {
			t.Fatalf("mutating tool %s must be hidden from readonly tools/list", gone)
		}
	}

	// Read-only system status executes through MCP and returns the OK envelope.
	cr := t38CallTool(t, srv, 2, "spacepro_xr_system_status", map[string]any{})
	if cr.IsError {
		t.Fatalf("system status via readonly MCP must succeed: %+v", cr)
	}
	text := cr.Content[0].Text
	if !strings.Contains(text, `"ok": true`) || !strings.Contains(text, `"source": "adb-shell"`) ||
		!strings.Contains(text, `"battery_level": 87`) {
		t.Fatalf("unexpected system status MCP text: %s", text)
	}
}

// TestT38MCPAllowWriteRunsInputKey proves the annotation gate is the only
// blocker: with --allow-write the same tool call reaches the FakeRunner.
func TestT38MCPAllowWriteRunsInputKey(t *testing.T) {
	serial := "FAKE-T38-MCP-WRITE"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("input keyevent", cli.CmdResult{}, nil)

	srv := &mcp.Server{
		AllowWrite: true,
		BuildRoot:  t38BuildXRRoot,
		Runner:     runner,
		Version:    "t38-test",
	}
	cr := t38CallTool(t, srv, 1, "spacepro_xr_input_key", map[string]any{"args": []any{"BACK"}})
	if cr.IsError {
		t.Fatalf("allow-write input key should succeed: %+v", cr)
	}
	if !strings.Contains(cr.Content[0].Text, `"applied": true`) {
		t.Fatalf("expected applied=true envelope: %s", cr.Content[0].Text)
	}
	found := false
	for _, call := range runner.Calls() {
		if strings.Contains(call.CommandLine(), "input keyevent 4") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected keyevent 4 via MCP call: %+v", runner.Calls())
	}
}
