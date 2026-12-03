package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/docs"
	"github.com/Boulea7/pico-space-pro-kit/internal/qa"
)

func buildDocsQATestRoot(app *cli.App) *cobra.Command {
	root := cli.NewRootCommand(app)
	docs.RegisterDocsCommands(root, app)
	qa.RegisterQACommands(root, app)
	return root
}

func mcpCall(t *testing.T, srv *Server, id int, name string, args map[string]any) *callToolResult {
	t.Helper()
	req := map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      name,
			"arguments": args,
		},
	}
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	resp := srv.HandleMessage(context.Background(), raw)
	if resp == nil {
		t.Fatal("nil response")
	}
	if resp.Error != nil {
		t.Fatalf("json-rpc error: %+v", resp.Error)
	}
	result, ok := resp.Result.(*callToolResult)
	if !ok {
		t.Fatalf("unexpected result type %T", resp.Result)
	}
	return result
}

func mcpListRaw(t *testing.T, srv *Server) string {
	t.Helper()
	resp := srv.HandleMessage(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	if resp == nil || resp.Error != nil {
		t.Fatalf("tools/list failed: %+v", resp)
	}
	raw, err := json.Marshal(resp.Result)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestMCPDocsCheckLinksAndQAGalleryVisibilityAndCall(t *testing.T) {
	dir := t.TempDir()
	// Markdown fixture for the read-only docs tool.
	if err := os.WriteFile(filepath.Join(dir, "doc.md"), []byte("# Intro\n\n[other](other.md#section)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "other.md"), []byte("# Other\n\n## Section\n\nText.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Gallery manifest + media for the write tool (fake runner -> no sips).
	mediaDir := filepath.Join(dir, "media")
	if err := os.MkdirAll(mediaDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mediaDir, "shot.png"), []byte("not-a-real-png-but-copied"), 0o644); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(dir, "gallery.yaml")
	manifest := "title: MCP Gallery\napps:\n  - id: mcp-app\n    name: MCP App\n    category: real-device\n    media:\n      - file: media/shot.png\n        title: Shot\n"
	if err := os.WriteFile(manifestPath, []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	galleryOut := filepath.Join(dir, "gallery-out")

	runner := cli.NewFakeRunner()

	// 1. Read-only server: docs tool listed and callable; gallery write hidden.
	roSrv := &Server{AllowWrite: false, BuildRoot: buildDocsQATestRoot, Runner: runner, Version: "0.3.0"}
	listRaw := mcpListRaw(t, roSrv)
	if !strings.Contains(listRaw, "spacepro_docs_check_links") {
		t.Fatalf("readonly list must include spacepro_docs_check_links: %s", listRaw)
	}
	if strings.Contains(listRaw, "spacepro_qa_gallery_build") {
		t.Fatalf("mutating gallery tool must be hidden in readonly list: %s", listRaw)
	}

	docRes := mcpCall(t, roSrv, 2, "spacepro_docs_check_links", map[string]any{
		"args": []string{dir},
	})
	if docRes.IsError {
		t.Fatalf("docs check-links MCP call should succeed: %+v", docRes)
	}
	docText := docRes.Content[0]["text"].(string)
	if !strings.Contains(docText, `"ok": true`) || !strings.Contains(docText, "docs check-links") {
		t.Fatalf("docs MCP text not an OK envelope: %s", docText)
	}

	blocked := mcpCall(t, roSrv, 3, "spacepro_qa_gallery_build", map[string]any{
		"manifest": manifestPath,
		"out":      galleryOut,
	})
	if !blocked.IsError || !strings.Contains(blocked.Content[0]["text"].(string), "MCP_READONLY_BLOCKED") {
		t.Fatalf("gallery build on readonly server must be blocked: %+v", blocked)
	}
	if _, err := os.Stat(galleryOut); !os.IsNotExist(err) {
		t.Fatal("readonly-blocked gallery call must not write output")
	}

	// 2. Allow-write server: gallery tool listed and the same handler builds.
	rwSrv := &Server{AllowWrite: true, BuildRoot: buildDocsQATestRoot, Runner: runner, Version: "0.3.0"}
	rwList := mcpListRaw(t, rwSrv)
	if !strings.Contains(rwList, "spacepro_qa_gallery_build") {
		t.Fatalf("allow-write list must include spacepro_qa_gallery_build: %s", rwList)
	}
	galRes := mcpCall(t, rwSrv, 4, "spacepro_qa_gallery_build", map[string]any{
		"manifest": manifestPath,
		"out":      galleryOut,
	})
	if galRes.IsError {
		t.Fatalf("gallery build MCP call should succeed: %+v", galRes)
	}
	galText := galRes.Content[0]["text"].(string)
	if !strings.Contains(galText, `"ok": true`) || !strings.Contains(galText, "qa gallery build") {
		t.Fatalf("gallery MCP text not an OK envelope: %s", galText)
	}
	if _, err := os.Stat(filepath.Join(galleryOut, "index.html")); err != nil {
		t.Fatalf("MCP gallery build should write index.html: %v", err)
	}
	if _, err := os.Stat(filepath.Join(galleryOut, "index.json")); err != nil {
		t.Fatalf("MCP gallery build should write index.json: %v", err)
	}
}
