package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/build"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/system"
	"github.com/Boulea7/pico-space-pro-kit/internal/toolchain"
	"github.com/Boulea7/pico-space-pro-kit/internal/wireless"
)

func buildMCPTestRoot(app *cli.App) *cobra.Command {
	root := cli.NewRootCommand(app)
	system.RegisterDoctorCommand(root, app)
	system.RegisterSystemCommands(root, app)
	wireless.RegisterWirelessCommands(root, app)
	toolchain.RegisterToolchainCommands(root, app)
	build.RegisterAppCommands(root, app)
	return root
}

func TestMCPReadOnlyVsAllowWriteAndToolsCall(t *testing.T) {
	serial := "PB" + "3110" + "MCP00001"
	lanIP := "192." + "168.99.12"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("ip -4 -o addr show wlan0", cli.CmdResult{Stdout: lanIP}, nil)
	runner.StubContains("cmd wifi status", cli.CmdResult{
		Stdout: "Wifi is connected to \"Lab5G\"\nFrequency: 5180MHz Link speed: 1200Mbps",
	}, nil)
	runner.StubExact("pico-cli --version", cli.CmdResult{Stdout: "1.0.0"}, nil)
	runner.StubExact("ps -axo comm", cli.CmdResult{Stdout: ""}, nil)
	runner.StubContains("ps -A -o name", cli.CmdResult{Stdout: ""}, nil)
	runner.StubContains("com\\.follow\\.clash", cli.CmdResult{Stdout: "---PROC---\n---TUN---\n"}, nil)
	runner.StubContains("device_config get activity_manager max_phantom_processes", cli.CmdResult{Stdout: "32"}, nil)
	runner.StubContains("settings get global settings_enable_monitor_phantom_procs", cli.CmdResult{Stdout: "true"}, nil)

	// 1. Default --readonly server
	roSrv := &Server{
		AllowWrite: false,
		BuildRoot:  buildMCPTestRoot,
		Runner:     runner,
		Version:    "0.2.0",
	}

	initResp := roSrv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`))
	if initResp == nil || initResp.Error != nil {
		t.Fatalf("initialize failed: %+v", initResp)
	}

	// Notification produces nil response.
	if notif := roSrv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)); notif != nil {
		t.Fatalf("expected nil response for notification, got %+v", notif)
	}

	// tools/list in --readonly excludes mutating phantom-fix, includes read-only doctor & root-check.
	listResp := roSrv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	if listResp == nil || listResp.Error != nil {
		t.Fatalf("tools/list failed: %+v", listResp)
	}
	listRaw, _ := json.Marshal(listResp.Result)
	if !strings.Contains(string(listRaw), "spacepro_doctor") || !strings.Contains(string(listRaw), "spacepro_system_root_check") {
		t.Fatalf("expected read-only tools in readonly list: %s", string(listRaw))
	}
	if strings.Contains(string(listRaw), "spacepro_system_phantom_fix") {
		t.Fatalf("mutating tool must NOT appear in --readonly tools/list: %s", string(listRaw))
	}
	if strings.Contains(string(listRaw), "spacepro_wireless_probe_settings") || strings.Contains(string(listRaw), "spacepro_system_support_bundle") {
		t.Fatalf("probe-settings and support-bundle must NOT appear in MCP tools/list: %s", string(listRaw))
	}
	// Group commands must NEVER appear in MCP tools/list either.
	if strings.Contains(string(listRaw), `"name":"spacepro_system"`) || strings.Contains(string(listRaw), `"name":"spacepro_wireless"`) {
		t.Fatalf("parent group commands must NOT appear in MCP tools/list: %s", string(listRaw))
	}

	// tools/call on read-only spacepro_doctor succeeds and returns redacted JSON envelope.
	callDoc := roSrv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"spacepro_doctor","arguments":{}}}`))
	if callDoc == nil || callDoc.Error != nil {
		t.Fatalf("tools/call spacepro_doctor failed: %+v", callDoc)
	}
	resDoc := callDoc.Result.(*callToolResult)
	if resDoc.IsError {
		t.Fatalf("expected isError=false for spacepro_doctor, got: %+v", resDoc)
	}
	text := resDoc.Content[0]["text"].(string)
	if strings.Contains(text, serial) || strings.Contains(text, lanIP) {
		t.Fatalf("MCP tool output leaked serial or LAN IP: %s", text)
	}
	var env cli.Envelope
	if err := json.Unmarshal([]byte(text), &env); err != nil || !env.OK {
		t.Fatalf("expected valid OK Envelope in MCP text content, got err=%v text=%s", err, text)
	}

	// Security boundary: invoking mutating tool on --readonly server is blocked cleanly!
	callMut := roSrv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"spacepro_system_phantom_fix","arguments":{"confirm":true}}}`))
	resMut := callMut.Result.(*callToolResult)
	if !resMut.IsError || !strings.Contains(resMut.Content[0]["text"].(string), "MCP_READONLY_BLOCKED") {
		t.Fatalf("expected MCP_READONLY_BLOCKED error in readonly mode, got: %+v", resMut)
	}

	// 2. --allow-write exposes mutating tools and still enforces --dry-run / --confirm!
	rwSrv := &Server{
		AllowWrite: true,
		BuildRoot:  buildMCPTestRoot,
		Runner:     runner,
		Version:    "0.2.0",
	}
	rwList := rwSrv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":5,"method":"tools/list"}`))
	rwListRaw, _ := json.Marshal(rwList.Result)
	if !strings.Contains(string(rwListRaw), "spacepro_system_phantom_fix") {
		t.Fatalf("expected mutating tool listed under --allow-write: %s", string(rwListRaw))
	}

	// Calling phantom-fix without confirm (and without dry_run) returns isError=true (exit 4 CONFIRMATION_REQUIRED).
	noConf := rwSrv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"spacepro_system_phantom_fix","arguments":{}}}`))
	noConfRes := noConf.Result.(*callToolResult)
	if !noConfRes.IsError || !strings.Contains(noConfRes.Content[0]["text"].(string), "CONFIRMATION_REQUIRED") {
		t.Fatalf("expected CONFIRMATION_REQUIRED when confirm omitted, got: %+v", noConfRes)
	}

	// Calling phantom-fix with dry_run:true succeeds cleanly.
	dryCall := rwSrv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"spacepro_system_phantom_fix","arguments":{"dry_run":true}}}`))
	dryRes := dryCall.Result.(*callToolResult)
	if dryRes.IsError {
		t.Fatalf("expected dry_run=true to succeed, got: %+v", dryRes)
	}
}

func TestMCPServeStdioBothFramings(t *testing.T) {
	srv := &Server{
		AllowWrite: false,
		BuildRoot:  buildMCPTestRoot,
		Runner:     cli.NewFakeRunner(),
		Version:    "0.2.0",
	}
	msg1 := `{"jsonrpc":"2.0","id":10,"method":"ping"}`
	msg2 := `{"jsonrpc":"2.0","id":11,"method":"ping"}`
	framed := fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(msg2), msg2)

	in := strings.NewReader(msg1 + "\n" + framed)
	var out bytes.Buffer
	if err := srv.ServeStdio(context.Background(), in, &out); err != nil {
		t.Fatalf("ServeStdio failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 JSON-RPC responses, got %d: %s", len(lines), out.String())
	}
}

func TestMCPFlclashStageInputSchemaContract(t *testing.T) {
	srv := &Server{
		AllowWrite: true,
		BuildRoot:  buildMCPTestRoot,
		Runner:     cli.NewFakeRunner(),
		Version:    "test",
	}
	tools, err := srv.listTools()
	if err != nil {
		t.Fatalf("listTools: %v", err)
	}
	var stage *mcpTool
	for i := range tools {
		if tools[i].Name == "spacepro_wireless_flclash_stage" {
			stage = &tools[i]
		}
	}
	if stage == nil {
		t.Fatal("spacepro_wireless_flclash_stage must be listed under --allow-write")
	}
	props, ok := stage.InputSchema["properties"].(map[string]any)
	if !ok {
		t.Fatalf("inputSchema properties missing: %+v", stage.InputSchema)
	}
	if _, phantom := props["args"]; phantom {
		t.Fatalf("stage tool must not advertise phantom args: %+v", props)
	}
	if _, ok := props["profile"]; !ok {
		t.Fatalf("stage tool must advertise profile flag: %+v", props)
	}
	required, ok := stage.InputSchema["required"].([]string)
	if !ok || len(required) != 1 || required[0] != "profile" {
		t.Fatalf("stage inputSchema required = %v, want [profile]", stage.InputSchema["required"])
	}

	// The same tool is absent from the default read-only catalog because it
	// is mutating.
	ro := &Server{BuildRoot: buildMCPTestRoot, Runner: cli.NewFakeRunner(), Version: "test"}
	roTools, err := ro.listTools()
	if err != nil {
		t.Fatalf("readonly listTools: %v", err)
	}
	for _, tool := range roTools {
		if tool.Name == "spacepro_wireless_flclash_stage" {
			t.Fatal("mutating flclash stage must not appear in readonly catalog")
		}
	}
}

func TestMCPToolsSubcommandListsReadOnlyAndAllowWrite(t *testing.T) {
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      cli.NewFakeRunner(),
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.3.0",
	}
	root := buildMCPTestRoot(app)
	RegisterMCPCommands(root, app, buildMCPTestRoot)
	root.SetArgs([]string{"mcp", "tools", "--allow-write", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("mcp tools exit=%d out=%s", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), "spacepro_wireless_doctor") || !strings.Contains(stdout.String(), "spacepro_wireless_up") {
		t.Fatalf("expected new wireless MCP tools listed: %s", stdout.String())
	}
}
