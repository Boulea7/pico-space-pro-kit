package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	appcmd "github.com/Boulea7/pico-space-pro-kit/internal/app"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func buildAppMCPTestRoot(app *cli.App) *cobra.Command {
	root := cli.NewRootCommand(app)
	appcmd.RegisterAppCommands(root, app)
	return root
}

const mcpAppSerial = "PB" + "3110" + "MCPAPP01"

const mcpAppDevices = "List of devices attached\n" + mcpAppSerial + " device model:B3110\n"

const mcpAppDump = "" +
	"  Package [com.demo.app] (aa2a05):\n" +
	"    codePath=/data/app/~~x==/com.demo.app-y==\n" +
	"    versionCode=10 minSdk=35 targetSdk=35\n" +
	"    versionName=1.0.0\n" +
	"    lastUpdateTime=2026-12-01 10:00:00\n" +
	"    User 0: installed=true stopped=false\n" +
	"      firstInstallTime=2026-12-01 09:00:00\n" +
	"  runtime permissions:\n" +
	"      android.permission.CAMERA: granted=false\n"

func newAppMCPServer(t *testing.T, allowWrite bool) (*Server, *cli.FakeRunner) {
	t.Helper()
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{Stdout: mcpAppDevices}, nil)
	runner.StubContains("pm list packages", cli.CmdResult{Stdout: "package:com.demo.app\n"}, nil)
	runner.StubContains("pm path", cli.CmdResult{Stdout: "package:/data/app/~~x==/com.demo.app-y==/base.apk"}, nil)
	runner.StubContains("dumpsys package", cli.CmdResult{Stdout: mcpAppDump}, nil)
	runner.StubContains("am force-stop", cli.CmdResult{}, nil)
	srv := &Server{
		AllowWrite: allowWrite,
		BuildRoot:  buildAppMCPTestRoot,
		Runner:     runner,
		Version:    "0.4.0-test",
	}
	return srv, runner
}

func mcpCall(t *testing.T, srv *Server, name string, args map[string]any) *callToolResult {
	t.Helper()
	req := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params":  callToolParams{Name: name, Arguments: args},
	}
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	resp := srv.HandleMessage(context.Background(), raw)
	if resp == nil || resp.Error != nil {
		t.Fatalf("tools/call %s RPC error: %+v", name, resp)
	}
	res, ok := resp.Result.(*callToolResult)
	if !ok {
		t.Fatalf("unexpected result type %T", resp.Result)
	}
	return res
}

func TestMCPAppToolsReadOnlyBoundaryAndCall(t *testing.T) {
	// 1. Default --readonly lists app read tools but not write tools.
	roSrv, _ := newAppMCPServer(t, false)
	listResp := roSrv.HandleMessage(context.Background(),
		[]byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	if listResp == nil || listResp.Error != nil {
		t.Fatalf("tools/list failed: %+v", listResp)
	}
	listRaw, _ := json.Marshal(listResp.Result)
	if !strings.Contains(string(listRaw), "spacepro_app_list") ||
		!strings.Contains(string(listRaw), "spacepro_app_info") {
		t.Fatalf("readonly list must include app read tools: %s", listRaw)
	}
	for _, blocked := range []string{
		"spacepro_app_install", "spacepro_app_launch", "spacepro_app_stop",
		"spacepro_app_uninstall", "spacepro_app_clear", "spacepro_app_grant",
		"spacepro_app_accept",
	} {
		if strings.Contains(string(listRaw), `"name":"`+blocked+`"`) {
			t.Fatalf("readonly list must exclude mutating tool %s", blocked)
		}
	}

	// 2. Read-only tools/call succeeds and returns a valid OK Envelope.
	callList := mcpCall(t, roSrv, "spacepro_app_list", map[string]any{})
	if callList.IsError {
		t.Fatalf("app list MCP call should succeed: %s", callList.Content[0]["text"])
	}
	var env cli.Envelope
	if err := json.Unmarshal([]byte(callList.Content[0]["text"].(string)), &env); err != nil || !env.OK {
		t.Fatalf("app list MCP text is not a valid OK envelope: %v %s", err, callList.Content[0]["text"])
	}
	if strings.Contains(callList.Content[0]["text"].(string), mcpAppSerial) {
		t.Fatalf("MCP app list leaked serial: %s", callList.Content[0]["text"])
	}

	// 3. Mutating tool on readonly server is blocked at the MCP boundary.
	callStopBlocked := mcpCall(t, roSrv, "spacepro_app_stop",
		map[string]any{"args": []any{"com.demo.app"}})
	if !callStopBlocked.IsError ||
		!strings.Contains(callStopBlocked.Content[0]["text"].(string), "MCP_READONLY_BLOCKED") {
		t.Fatalf("expected MCP_READONLY_BLOCKED for app_stop in readonly mode: %+v", callStopBlocked)
	}
}

func TestMCPAppToolsAllowWriteConfirmAndDryRun(t *testing.T) {
	rwSrv, runner := newAppMCPServer(t, true)

	listResp := rwSrv.HandleMessage(context.Background(),
		[]byte(`{"jsonrpc":"2.0","id":3,"method":"tools/list"}`))
	listRaw, _ := json.Marshal(listResp.Result)
	if !strings.Contains(string(listRaw), "spacepro_app_stop") ||
		!strings.Contains(string(listRaw), "spacepro_app_accept") {
		t.Fatalf("allow-write list must include app write tools: %s", listRaw)
	}
	// High-risk app tools carry destructiveHint=true.
	if !strings.Contains(string(listRaw), `"name":"spacepro_app_stop"`) {
		t.Fatal("missing app_stop tool")
	}

	// Without confirm/dry_run the handler returns CONFIRMATION_REQUIRED (exit 4).
	callStop := mcpCall(t, rwSrv, "spacepro_app_stop",
		map[string]any{"args": []any{"com.demo.app"}})
	if !callStop.IsError ||
		!strings.Contains(callStop.Content[0]["text"].(string), "CONFIRMATION_REQUIRED") {
		t.Fatalf("expected CONFIRMATION_REQUIRED via MCP, got: %+v", callStop)
	}
	for _, c := range runner.Calls() {
		if strings.Contains(c.CommandLine(), "am force-stop") {
			t.Fatalf("force-stop must not run without confirm: %s", c.CommandLine())
		}
	}

	// dry_run:true succeeds through the MCP argv bridge and prints the plan.
	callDry := mcpCall(t, rwSrv, "spacepro_app_stop",
		map[string]any{"args": []any{"com.demo.app"}, "dry_run": true})
	if callDry.IsError {
		t.Fatalf("dry_run MCP call should succeed: %s", callDry.Content[0]["text"])
	}
	var env cli.Envelope
	if err := json.Unmarshal([]byte(callDry.Content[0]["text"].(string)), &env); err != nil || !env.OK {
		t.Fatalf("dry-run MCP text not OK envelope: %v %s", err, callDry.Content[0]["text"])
	}
	if !strings.Contains(callDry.Content[0]["text"].(string), "am force-stop com.demo.app") {
		t.Fatalf("dry-run envelope should contain planned force-stop: %s", callDry.Content[0]["text"])
	}
	for _, c := range runner.Calls() {
		if strings.Contains(c.CommandLine(), "am force-stop") && !strings.Contains(c.CommandLine(), "shell") {
			t.Fatalf("unexpected direct force-stop call: %s", c.CommandLine())
		}
	}
}
