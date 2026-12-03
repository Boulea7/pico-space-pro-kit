package xr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestWebSpatialManifestAutoDetect(t *testing.T) {
	dir1 := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir1, "app.webmanifest"), []byte(`{}`), 0o644)
	if got := detectWebSpatialManifest(dir1); got != "/app.webmanifest" {
		t.Fatalf("expected /app.webmanifest, got %q", got)
	}

	dir2 := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir2, "manifest.json"), []byte(`{}`), 0o644)
	if got := detectWebSpatialManifest(dir2); got != "/manifest.json" {
		t.Fatalf("expected /manifest.json, got %q", got)
	}

	dir3 := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir3, "public"), 0o755)
	_ = os.WriteFile(filepath.Join(dir3, "public", "manifest.webmanifest"), []byte(`{}`), 0o644)
	if got := detectWebSpatialManifest(dir3); got != "/manifest.webmanifest" {
		t.Fatalf("expected /manifest.webmanifest, got %q", got)
	}

	// Verify command dry-run uses auto-detected manifest
	serial := "PB" + "3110" + "XR000099"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	app, out, _ := newXRTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	root.SetArgs([]string{"xr", "webspatial-dev", "--dir", dir1, "--dry-run", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("webspatial-dev dry-run exit=%d out=%s", code, out.String())
	}
	var env struct {
		Data WebSpatialDevResult `json:"data"`
	}
	_ = json.Unmarshal(out.Bytes(), &env)
	if !env.Data.ManifestAutoDetect || env.Data.ManifestPath != "/app.webmanifest" {
		t.Fatalf("expected auto-detected /app.webmanifest, got %+v", env.Data)
	}
}

func TestSceneInspectA11yCaptureInputProbeSoakAndWrappers(t *testing.T) {
	serial := "PB" + "3110" + "XR000010"
	runner := cli.NewFakeRunner()
	runner.Binaries["pico-cli"] = "/usr/local/bin/pico-cli"
	runner.Binaries["ffmpeg"] = "/opt/homebrew/bin/ffmpeg"
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("pico-cli scene-inspector hierarchy", cli.CmdResult{Stdout: `{"entities":3}`}, nil)
	runner.StubContains("pico-cli accessibility runtime-audit", cli.CmdResult{Stdout: `{"passed":true}`}, nil)
	runner.StubContains("pico-cli capture screenshot", cli.CmdResult{Stdout: "captured"}, nil)
	runner.StubContains("pico-cli interact query", cli.CmdResult{Stdout: `{"nodes":[]}`}, nil)
	runner.StubContains("pico-cli spatialml doctor", cli.CmdResult{Stdout: "ok"}, nil)
	runner.StubContains("pico-cli project detect", cli.CmdResult{Stdout: "spatial"}, nil)
	runner.StubContains("pico-cli emulator status", cli.CmdResult{Stdout: "stopped"}, nil)
	runner.StubContains("pvrtracking_inject status", cli.CmdResult{Stdout: "tracking=ok"}, nil)
	runner.StubContains("pvrtracking_inject get-controller", cli.CmdResult{Stdout: "left=connected right=connected"}, nil)
	runner.StubContains("gtestSwan", cli.CmdResult{Stdout: "CoproTransferService size=1024"}, nil)
	runner.StubContains("libpxrruntime.so", cli.CmdResult{
		Stdout: "XR_BD_ultra_controller_interaction\nXR_BD_body_tracking\nXR_PICO_body_tracking2\n",
	}, nil)
	runner.StubContains("pidof dev.netsight.mr", cli.CmdResult{Stdout: "4321"}, nil)
	runner.StubContains("dumpsys meminfo dev.netsight.mr", cli.CmdResult{Stdout: "TOTAL PSS:   128000"}, nil)
	runner.StubContains("logcat -d", cli.CmdResult{Stdout: ""}, nil)

	cases := [][]string{
		{"xr", "scene-inspect", "--json"},
		{"xr", "a11y-audit", "--package", "dev.netsight.mr", "--json"},
		{"xr", "capture-shot", "--out", filepath.Join(t.TempDir(), "shot.png"), "--json"},
		{"xr", "capture-video", "--out", filepath.Join(t.TempDir(), "demo.mp4"), "--duration", "10", "--dry-run", "--json"},
		{"xr", "input-probe", "--json"},
		{"xr", "soak-test", "--package", "dev.netsight.mr", "--max-samples", "1", "--json"},
		{"xr", "interact", "--mode", "query", "--package", "dev.netsight.mr", "--json"},
		{"xr", "spatialml", "--action", "doctor", "--json"},
		{"xr", "scaffold", "--action", "detect", "--json"},
		{"xr", "emulator", "--action", "status", "--json"},
	}

	for _, argv := range cases {
		app, out, _ := newXRTestApp(runner)
		root := cli.NewRootCommand(app)
		RegisterXRCommands(root, app)
		root.SetArgs(argv)
		if code := cli.Execute(root, app); code != cli.ExitOK {
			t.Fatalf("cmd %v failed with exit %d: %s", argv, code, out.String())
		}
		if !strings.Contains(out.String(), `"ok": true`) {
			t.Fatalf("cmd %v expected ok=true envelope: %s", argv, out.String())
		}
	}
}
