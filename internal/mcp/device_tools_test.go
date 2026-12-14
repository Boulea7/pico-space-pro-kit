package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/device"
)

func buildDeviceMCPTestRoot(app *cli.App) *cobra.Command {
	root := cli.NewRootCommand(app)
	device.RegisterDeviceCommands(root, app)
	return root
}

const mcpDeviceSerial = "PB" + "3110" + "MCPDEV01"

func newDeviceMCPServer(t *testing.T, allowWrite bool) (*Server, *cli.FakeRunner) {
	t.Helper()
	runner := cli.NewFakeRunner()
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		if name == "launchctl" {
			return cli.CmdResult{Stdout: "state = running\npid = 7\n"}, nil
		}
		if name != "adb" {
			return cli.CmdResult{ExitCode: 1, Stderr: "unexpected"}, nil
		}
		if len(args) > 0 && args[0] == "devices" {
			return cli.CmdResult{Stdout: "List of devices attached\n" + mcpDeviceSerial + " device model:B3110 product:swan transport_id:3\n"}, nil
		}
		frag := ""
		for i, a := range args {
			if a == "shell" && i+1 < len(args) {
				frag = args[i+1]
			}
		}
		switch {
		case strings.Contains(frag, "getprop"):
			return cli.CmdResult{Stdout: "ro.product.model=B3110\nro.build.display.id=6.3.0\nro.build.version.sdk=36\nro.serialno=" + mcpDeviceSerial + "\nro.debuggable=0\nro.boot.flash.locked=1\n"}, nil
		case strings.Contains(frag, "pm list packages -3"):
			return cli.CmdResult{Stdout: "package:com.demo.app\n"}, nil
		case strings.Contains(frag, "dumpsys package"):
			return cli.CmdResult{Stdout: "  Package [com.demo.app] (aa):\n    versionCode=1\n    versionName=1.0.0\n"}, nil
		case strings.Contains(frag, "dumpsys activity activities"):
			return cli.CmdResult{Stdout: "  ResumedActivity: ActivityRecord{1 u0 com.demo.app/.Main t1}\n"}, nil
		case strings.Contains(frag, "dumpsys battery"):
			return cli.CmdResult{Stdout: "  level: 90\n  temperature: 280\n  status: 5\n  health: 2\n  present: true\n"}, nil
		case strings.Contains(frag, "dumpsys thermalservice"):
			return cli.CmdResult{Stdout: "Thermal Status: 0\n\tTemperature{mValue=31.0, mType=3, mName=skin, mStatus=0}\n"}, nil
		case strings.Contains(frag, "dumpsys diskstats"):
			return cli.CmdResult{Stdout: "Data-Free: 100000K / 200000K total = 50% free\n"}, nil
		case strings.Contains(frag, "ip -4 -o addr show wlan0"):
			return cli.CmdResult{Stdout: "10." + "0.0.7"}, nil
		case strings.Contains(frag, "cmd wifi status"), strings.Contains(frag, "dumpsys wifi"):
			return cli.CmdResult{Stdout: "Wifi is connected\nFrequency: 5220MHz Link speed: 1200Mbps\nRSSI: -50\n"}, nil
		case strings.Contains(frag, "ls -lt /data/anr"):
			return cli.CmdResult{Stdout: "total 0\n"}, nil
		case strings.Contains(frag, "Subject:"):
			return cli.CmdResult{Stdout: ""}, nil
		case strings.Contains(frag, "dumpsys activity exit-info"):
			return cli.CmdResult{Stdout: "ACTIVITY MANAGER PROCESS EXIT INFO\n"}, nil
		}
		return cli.CmdResult{ExitCode: 1, Stderr: "unmocked: " + frag}, nil
	}
	srv := &Server{
		AllowWrite: allowWrite,
		BuildRoot:  buildDeviceMCPTestRoot,
		Runner:     runner,
		Version:    "0.4.0-test",
	}
	return srv, runner
}

func deviceMCPCall(t *testing.T, srv *Server, name string, args map[string]any) *callToolResult {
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

func TestMCPDeviceToolsExposedReadOnly(t *testing.T) {
	srv, _ := newDeviceMCPServer(t, false)

	listResp := srv.HandleMessage(context.Background(),
		[]byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	if listResp == nil || listResp.Error != nil {
		t.Fatalf("tools/list failed: %+v", listResp.Error)
	}
	listRaw, _ := json.Marshal(listResp.Result)
	for _, tool := range []string{"spacepro_device_snapshot", "spacepro_device_diff"} {
		if !strings.Contains(string(listRaw), tool) {
			t.Fatalf("readonly MCP list must include %s: %s", tool, listRaw)
		}
	}
	// Both device tools are read-only hints.
	var listed struct {
		Tools []mcpTool `json:"tools"`
	}
	listBytes, _ := json.Marshal(listResp.Result)
	if err := json.Unmarshal(listBytes, &listed); err != nil {
		t.Fatal(err)
	}
	for _, tool := range listed.Tools {
		if strings.HasPrefix(tool.Name, "spacepro_device_") {
			if ro, _ := tool.Annotations["readOnlyHint"].(bool); !ro {
				t.Fatalf("%s must carry readOnlyHint=true: %+v", tool.Name, tool.Annotations)
			}
		}
	}

	// A full snapshot call through MCP returns a valid OK Envelope and never
	// leaks the mock serial (redaction runs inside the shared handler).
	call := deviceMCPCall(t, srv, "spacepro_device_snapshot", map[string]any{})
	if call.IsError {
		t.Fatalf("device snapshot MCP call should succeed: %s", call.Content[0]["text"])
	}
	text := call.Content[0]["text"].(string)
	var env cli.Envelope
	if err := json.Unmarshal([]byte(text), &env); err != nil || !env.OK {
		t.Fatalf("MCP snapshot text is not an OK envelope: %v %s", err, text)
	}
	if strings.Contains(text, mcpDeviceSerial) {
		t.Fatalf("MCP snapshot leaked serial: %s", text)
	}
}

func TestMCPDeviceSnapshotDryRunViaBridge(t *testing.T) {
	srv, runner := newDeviceMCPServer(t, false)
	call := deviceMCPCall(t, srv, "spacepro_device_snapshot", map[string]any{"dry_run": true})
	if call.IsError {
		t.Fatalf("dry-run MCP call should succeed: %s", call.Content[0]["text"])
	}
	text := call.Content[0]["text"].(string)
	var env cli.Envelope
	if err := json.Unmarshal([]byte(text), &env); err != nil || !env.OK {
		t.Fatalf("dry-run MCP text not OK envelope: %v %s", err, text)
	}
	if !strings.Contains(text, "Collection Plan") && !strings.Contains(text, "planned") {
		// JSON plan payload uses command entries; assert the recipe marker.
		if !strings.Contains(text, "dumpsys battery") {
			t.Fatalf("dry-run envelope should contain the collection recipe: %s", text)
		}
	}
	for _, c := range runner.Calls() {
		if strings.Contains(c.CommandLine(), "dumpsys battery") || strings.Contains(c.CommandLine(), "getprop") {
			t.Fatalf("dry-run must not execute probes, got: %s", c.CommandLine())
		}
	}
}
