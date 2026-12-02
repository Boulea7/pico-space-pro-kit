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
		"doctor", "wireless", "xr", "system",
		"cast", "gaming", "mac", "captions",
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
		"system root-check",
		"system sensors",
		"system phantom-fix",
		"system audio-doctor",
		"system support-bundle",
		"system preflight",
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
		"captions run",
		"captions status",
		"captions speakers",
		"captions enroll",
		"captions stream",
		"schema",
		"skill export",
		"mcp serve",
	} {
		if !paths[mustExist] {
			t.Fatalf("expected command %q registered in unified spacepro schema, got: %v", mustExist, paths)
		}
	}
}
