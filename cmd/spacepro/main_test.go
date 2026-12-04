package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/schema"
)

func TestFullSpaceproCommandTreeWiring(t *testing.T) {
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      cli.NewFakeRunner(),
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     version,
	}

	root := buildRoot(app)

	expectedTop := []string{
		"doctor", "wireless", "xr", "system", "device", "app",
		"cast", "gaming", "mac", "captions",
		"netdeck", "gazedrop", "offline",
		"repo", "redact", "toolchain", "docs", "recipe", "qa",
		"schema", "skill", "mcp",
	}
	foundTop := map[string]bool{}
	for _, c := range root.Commands() {
		foundTop[c.Name()] = true
	}
	for _, want := range expectedTop {
		if !foundTop[want] {
			t.Fatalf("missing top-level command %q in buildRoot", want)
		}
	}

	// Execute `spacepro schema --json` and verify commands from BOTH cli-core and cli-modules appear!
	root.SetArgs([]string{"schema", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("spacepro schema --json failed with exit %d: %s", code, stdout.String())
	}

	var env struct {
		OK   bool            `json:"ok"`
		Data schema.Document `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("invalid schema JSON: %v", err)
	}
	paths := map[string]bool{}
	for _, c := range env.Data.Commands {
		paths[c.Path] = true
	}
	for _, mustExist := range []string{
		"doctor",
		"wireless probe-settings",
		"wireless bootstrap",
		"wireless bridge-install",
		"wireless up",
		"wireless doctor",
		"wireless tls-enable",
		"wireless status",
		"wireless ssh",
		"wireless tailcat-shell",
		"wireless reverse-tunnel",
		"xr openxr-probe",
		"xr app-function list",
		"xr app-function run",
		"xr webspatial-dev",
		"xr perfetto",
		"xr workspace",
		"xr dock-status",
		"xr scene-inspect",
		"xr a11y-audit",
		"xr capture-shot",
		"xr capture-video",
		"xr input-probe",
		"xr soak-test",
		"xr interact",
		"xr spatialml",
		"xr scaffold",
		"xr emulator",
		"system root-check",
		"system sensors",
		"system phantom-fix",
		"system audio-doctor",
		"system verify-apk",
		"system apk-audit",
		"system apk-compare",
		"system support-bundle",
		"system preflight",
		"device snapshot",
		"device diff",
		"app list",
		"app info",
		"app install",
		"app launch",
		"app stop",
		"app uninstall",
		"app clear",
		"app grant",
		"app accept",
		"cast flv-start",
		"cast camera",
		"cast spatial-shot",
		"cast obs-doctor",
		"gaming audit",
		"gaming install",
		"gaming controller-check",
		"gaming uvc-check",
		"mac watch-check",
		"mac keepawake",
		"mac keepawake status",
		"mac keepawake install",
		"mac keepawake uninstall",
		"mac audio-guard status",
		"mac audio-guard audit",
		"mac audio-guard install",
		"mac audio-guard uninstall",
		"captions run",
		"captions status",
		"captions speakers",
		"captions enroll",
		"captions stream",
		"netdeck run",
		"netdeck status",
		"netdeck discover",
		"netdeck tunnel",
		"gazedrop run",
		"gazedrop status",
		"gazedrop peers",
		"gazedrop send",
		"gazedrop tunnel",
		"offline probe",
		"offline tunnel",
		"offline sideload",
		"repo audit",
		"repo ship",
		"redact",
		"toolchain resolve",
		"app build",
		"docs search",
		"recipe list",
		"recipe show",
		"recipe run",
		"docs check-links",
		"qa gallery build",
		"schema",
		"skill export",
		"mcp serve",
		"mcp tools",
		"mcp install",
	} {
		if !paths[mustExist] {
			t.Fatalf("expected command %q registered in unified spacepro schema, got: %v", mustExist, paths)
		}
	}

	// `mcp install` is a host-config writer: it is in the schema (with its
	// high_risk/confirm annotation) but must never be derived as an MCP tool,
	// so the default 39 / allow-write 68 tool counts stay unchanged.
	var installSpec schema.CommandSpec
	foundInstall := false
	for _, c := range env.Data.Commands {
		if c.Path == "mcp install" {
			installSpec, foundInstall = c, true
			break
		}
	}
	if !foundInstall {
		t.Fatal("mcp install missing from schema document")
	}
	if installSpec.MCPExposed {
		t.Fatalf("mcp install must be MCP-exposed=false, got %+v", installSpec)
	}
	if !installSpec.Mutating || !installSpec.RequiresConfirm || installSpec.SafetyTier != "high_risk" {
		t.Fatalf("mcp install should be annotated mutating/high_risk/requires_confirm: %+v", installSpec)
	}

	// Verify MCP exposure for all new v0.3.0 read/write tools and group persistent --url propagation.
	mcpTools := map[string]schema.CommandSpec{}
	for _, c := range env.Data.Commands {
		if c.MCPExposed {
			mcpTools[c.MCPToolName] = c
		}
	}
	for _, wantMCP := range []string{
		"spacepro_device_snapshot",
		"spacepro_device_diff",
		"spacepro_system_apk_audit",
		"spacepro_system_apk_compare",
		"spacepro_app_list",
		"spacepro_app_info",
		"spacepro_app_install",
		"spacepro_app_launch",
		"spacepro_app_stop",
		"spacepro_app_uninstall",
		"spacepro_app_clear",
		"spacepro_app_grant",
		"spacepro_app_accept",
		"spacepro_mac_audio_guard_status",
		"spacepro_mac_audio_guard_audit",
		"spacepro_mac_audio_guard_install",
		"spacepro_mac_audio_guard_uninstall",
		"spacepro_mac_keepawake_status",
		"spacepro_mac_keepawake_install",
		"spacepro_mac_keepawake_uninstall",
		"spacepro_wireless_bridge_install",
		"spacepro_wireless_up",
		"spacepro_wireless_doctor",
		"spacepro_netdeck_run",
		"spacepro_netdeck_status",
		"spacepro_netdeck_discover",
		"spacepro_netdeck_tunnel",
		"spacepro_gazedrop_run",
		"spacepro_gazedrop_status",
		"spacepro_gazedrop_peers",
		"spacepro_gazedrop_send",
		"spacepro_gazedrop_tunnel",
		"spacepro_offline_probe",
		"spacepro_offline_tunnel",
		"spacepro_offline_sideload",
		"spacepro_xr_scene_inspect",
		"spacepro_xr_a11y_audit",
		"spacepro_xr_capture_shot",
		"spacepro_xr_capture_video",
		"spacepro_xr_input_probe",
		"spacepro_xr_soak_test",
		"spacepro_xr_interact",
		"spacepro_xr_spatialml",
		"spacepro_xr_scaffold",
		"spacepro_xr_emulator",
		"spacepro_captions_status",
		"spacepro_captions_speakers",
		"spacepro_captions_enroll",
		"spacepro_captions_run",
		"spacepro_repo_audit",
		"spacepro_redact",
		"spacepro_toolchain_resolve",
		"spacepro_app_build",
		"spacepro_docs_search",
		"spacepro_recipe_list",
		"spacepro_recipe_show",
		"spacepro_recipe_run",
		"spacepro_docs_check_links",
		"spacepro_qa_gallery_build",
	} {
		if _, ok := mcpTools[wantMCP]; !ok {
			t.Fatalf("expected MCP tool %q exposed in spacepro mcp", wantMCP)
		}
	}
	// `repo ship` is an orchestration command that stays out of MCP exposure
	// (plan-only in this build; future commit/push is high-risk and CLI-only).
	if _, ok := mcpTools["spacepro_repo_ship"]; ok {
		t.Fatalf("spacepro_repo_ship must not be exposed as an MCP tool")
	}
	for _, urlTool := range []string{"spacepro_captions_status", "spacepro_netdeck_status", "spacepro_gazedrop_status"} {
		props, _ := mcpTools[urlTool].InputSchema["properties"].(map[string]any)
		if _, ok := props["url"]; !ok {
			t.Fatalf("expected inherited --url flag in MCP InputSchema for %s, got %+v", urlTool, props)
		}
	}

	// README/MCP contract: read-only tools by default, all tools with --allow-write.
	// T01 serial-merge ledger renumbers this block as PRs stack; T05 replaces
	// the constants with the single-source dynamic count gate.
	var mcpReadOnly, mcpAll int
	for _, c := range env.Data.Commands {
		if !c.MCPExposed {
			continue
		}
		mcpAll++
		if !c.Mutating {
			mcpReadOnly++
		}
	}
	if mcpReadOnly != 52 || mcpAll != 91 {
		t.Fatalf("MCP tool counts changed: readonly=%d allow-write=%d (want 52/91)", mcpReadOnly, mcpAll)
	}
}
