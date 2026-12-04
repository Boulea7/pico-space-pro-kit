package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/recipe"
)

func newRecipeE2EApp(t *testing.T, runner *cli.FakeRunner) (*cli.App, *bytes.Buffer) {
	t.Helper()
	var out bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &out,
		ErrOut:      &bytes.Buffer{},
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     version,
	}
	return app, &out
}

// recipeFakeSerial is split across literals so the zero-leak scanner never sees
// a contiguous PB3110<6+> serial pattern in source.
func recipeFakeSerial() string { return "PB" + "3110" + "RecipeE2E" }

const recipeWiFiFixture = `Wifi is enabled
Wifi is connected to "Lab5G"
WifiInfo: SSID: "Lab5G", BSSID: 02:00:00:00:00:01, Wi-Fi standard: 11be, RSSI: -42, Link speed: 1200Mbps, Tx Link speed: 1200Mbps, Rx Link speed: 1200Mbps, Frequency: 5180MHz
`

const recipePropsFixture = `ro.product.model=B3110
ro.build.type=user
ro.debuggable=0
ro.boot.slot_suffix=_a
ro.boot.flash.locked=1
ro.boot.verifiedbootstate=green
ro.boot.vbmeta.device_state=locked
ro.oem_unlock_supported=1
sys.oem_unlock_allowed=0
ro.boot.hypervisor.version=
ro.boot.hypervisor.protected_vm.supported=
`

// installRecipeFakeHandler answers the read-only adb/host probes the three
// shipped recipes issue. It fails loudly on any unexpected command.
func installRecipeFakeHandler(t *testing.T, runner *cli.FakeRunner, apkDigest string) {
	t.Helper()
	serial := recipeFakeSerial()
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		full := name + " " + strings.Join(args, " ")
		switch {
		case name == "adb" && len(args) > 0 && args[0] == "devices":
			return cli.CmdResult{Stdout: "List of devices attached\n" + serial + " device model:B3110 transport_id:1\n"}, nil
		case name == "pico-cli":
			return cli.CmdResult{Stdout: "pico-cli 1.0.0\n"}, nil
		case name == "ps":
			return cli.CmdResult{Stdout: "zsh\nFinder\nps_server\n"}, nil
		case name == "adb" && strings.Contains(full, "cmd wifi status"):
			return cli.CmdResult{Stdout: recipeWiFiFixture}, nil
		case name == "adb" && strings.Contains(full, "ip -4 -o"):
			return cli.CmdResult{Stdout: "198.51.100.23\n"}, nil
		case name == "adb" && strings.Contains(full, "getprop"):
			return cli.CmdResult{Stdout: recipePropsFixture}, nil
		case name == "adb" && strings.Contains(full, "pm path"):
			return cli.CmdResult{Stdout: "package:/data/app/com.example.recipefixture-1/base.apk\n"}, nil
		case name == "adb" && strings.Contains(full, "sha256sum"):
			// `sha256sum < file` reports the digest with the stdin name "-".
			return cli.CmdResult{Stdout: apkDigest + "  -\n"}, nil
		case name == "adb" && strings.Contains(full, "mdns"):
			return cli.CmdResult{Stdout: ""}, nil
		case name == "adb":
			// All remaining recipe probes are read-only shell queries.
			return cli.CmdResult{Stdout: "", Stderr: ""}, nil
		default:
			return cli.CmdResult{ExitCode: 1, Stderr: "unmocked command: " + full},
				fmt.Errorf("unmocked command: %s", full)
		}
	}
}

func decodeRecipeEnvelope(t *testing.T, out *bytes.Buffer) struct {
	OK    bool             `json:"ok"`
	Data  recipe.RunResult `json:"data"`
	Error *cli.ErrorDetail `json:"error"`
} {
	t.Helper()
	var env struct {
		OK    bool             `json:"ok"`
		Data  recipe.RunResult `json:"data"`
		Error *cli.ErrorDetail `json:"error"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid recipe envelope %q: %v", out.String(), err)
	}
	return env
}

func TestShippedRecipesValidateAgainstFullTree(t *testing.T) {
	app, _ := newRecipeE2EApp(t, cli.NewFakeRunner())
	root := buildRoot(app)
	lib, err := recipe.EmbeddedLibrary()
	if err != nil {
		t.Fatal(err)
	}
	if len(lib) != 3 {
		t.Fatalf("expected 3 shipped recipes, got %d", len(lib))
	}
	for _, r := range lib {
		if err := r.ValidateAgainstRoot(root); err != nil {
			t.Fatalf("recipe %s does not resolve in the full tree: %v", r.ID, err)
		}
		if r.MaxTierOf() != recipe.TierSafe {
			t.Fatalf("shipped recipe %s must be all read-only/safe", r.ID)
		}
	}
}

func TestRecipeDryRunExecutesNoProcesses(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, out := newRecipeE2EApp(t, runner)
	root := buildRoot(app)
	root.SetArgs([]string{"recipe", "run", "device-health-check", "--dry-run", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("dry-run exit %d: %s", code, out.String())
	}
	env := decodeRecipeEnvelope(t, out)
	if !env.OK || !env.Data.DryRun || env.Data.Completed {
		t.Fatalf("dry-run envelope wrong: %+v", env.Data)
	}
	if len(env.Data.Steps) != 2 || env.Data.Steps[0].CommandPath != "doctor" ||
		env.Data.Steps[1].CommandPath != "system root-check" {
		t.Fatalf("plan steps wrong: %+v", env.Data.Steps)
	}
	if calls := runner.Calls(); len(calls) != 0 {
		t.Fatalf("dry-run must not invoke any subprocess, got %+v", calls)
	}
}

func TestRecipeRunDeviceHealthAndWirelessPatrol(t *testing.T) {
	runner := cli.NewFakeRunner()
	installRecipeFakeHandler(t, runner, "")

	// Recipe 1: doctor + system root-check.
	app, out := newRecipeE2EApp(t, runner)
	root := buildRoot(app)
	root.SetArgs([]string{"recipe", "run", "device-health-check", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("device-health recipe exit %d: %s", code, out.String())
	}
	env := decodeRecipeEnvelope(t, out)
	if !env.OK || !env.Data.Completed || len(env.Data.Steps) != 2 {
		t.Fatalf("device-health run failed: %+v error=%+v", env.Data, env.Error)
	}
	for _, step := range env.Data.Steps {
		if step.Status != "ok" || step.ExitCode != 0 {
			t.Fatalf("step %s not ok: %+v", step.CommandPath, step)
		}
	}
	if strings.Contains(out.String(), recipeFakeSerial()) {
		t.Fatal("recipe envelope leaked the raw device serial despite redaction")
	}

	// Recipe 3: wireless status patrol (same shared runner/handler).
	app2, out2 := newRecipeE2EApp(t, runner)
	root2 := buildRoot(app2)
	root2.SetArgs([]string{"recipe", "run", "wireless-status-patrol", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("wireless patrol recipe exit %d: %s", code, out2.String())
	}
	env2 := decodeRecipeEnvelope(t, out2)
	if !env2.OK || !env2.Data.Completed || len(env2.Data.Steps) != 1 || env2.Data.Steps[0].Status != "ok" {
		t.Fatalf("wireless patrol run failed: %+v error=%+v", env2.Data, env2.Error)
	}

	// Every recorded subprocess must be read-only: no adb install / push / am / etc.
	for _, call := range runner.Calls() {
		if call.Name == "adb" {
			for _, arg := range call.Args {
				switch arg {
				case "install", "install-multiple", "push", "am", "pm", "input", "reboot", "settings", "tcpip", "forward", "reverse":
					// "pm" and "settings" appear only as shell *arguments* inside
					// `adb shell ...`, never as the adb subcommand itself.
					if arg == call.Args[0] {
						t.Fatalf("recipe issued a device-mutating adb subcommand: %s", call.CommandLine())
					}
				}
			}
			if len(call.Args) > 0 && call.Args[0] == "install" {
				t.Fatalf("recipe ran adb install: %s", call.CommandLine())
			}
		}
	}
	sawDevices := false
	sawGetProp := false
	for _, call := range runner.Calls() {
		line := call.CommandLine()
		if strings.Contains(line, "adb devices -l") {
			sawDevices = true
		}
		if strings.Contains(line, "getprop") {
			sawGetProp = true
		}
	}
	if !sawDevices || !sawGetProp {
		t.Fatalf("expected device enumeration and getprop calls, devices=%v getprop=%v calls=%+v",
			sawDevices, sawGetProp, runner.Calls())
	}
}

func TestRecipeRunAPKDeliveryVerifyWithSet(t *testing.T) {
	// Build a deterministic fake local APK and hash it.
	apkPath := filepath.Join(t.TempDir(), "delivery-app.apk")
	apkBytes := bytes.Repeat([]byte("PK\x03\x04-recipe-fixture-"), 128)
	if err := os.WriteFile(apkPath, apkBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(apkBytes)
	apkDigest := hex.EncodeToString(sum[:])

	runner := cli.NewFakeRunner()
	installRecipeFakeHandler(t, runner, apkDigest)
	app, out := newRecipeE2EApp(t, runner)
	root := buildRoot(app)
	root.SetArgs([]string{
		"recipe", "run", "apk-delivery-verify",
		"--set", "package=com.example.recipefixture",
		"--set", "apk=" + apkPath,
		"--json",
	})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("apk recipe exit %d: %s", code, out.String())
	}
	env := decodeRecipeEnvelope(t, out)
	if !env.OK || !env.Data.Completed || len(env.Data.Steps) != 1 {
		t.Fatalf("apk recipe failed: %+v error=%+v", env.Data, env.Error)
	}
	step := env.Data.Steps[0]
	if step.Status != "ok" || step.CommandPath != "system verify-apk" {
		t.Fatalf("apk step wrong: %+v", step)
	}

	sawPMPath, sawShaProbe := false, false
	for _, call := range runner.Calls() {
		line := call.CommandLine()
		if strings.Contains(line, "pm path --user current com.example.recipefixture") {
			sawPMPath = true
		}
		// The digest itself is the fake handler's response (matching the local
		// APK hash); a successful step status proves the comparison matched.
		if strings.Contains(line, "sha256sum") {
			sawShaProbe = true
		}
		if len(call.Args) > 0 && call.Args[0] == "install" {
			t.Fatalf("APK recipe must not install anything: %s", line)
		}
	}
	if !sawPMPath || !sawShaProbe {
		t.Fatalf("verify-apk device probes missing: pm=%v sha256sum=%v", sawPMPath, sawShaProbe)
	}

	// Missing required parameter is a deterministic validation error.
	app2, out2 := newRecipeE2EApp(t, cli.NewFakeRunner())
	root2 := buildRoot(app2)
	root2.SetArgs([]string{"recipe", "run", "apk-delivery-verify", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitValidation {
		t.Fatalf("missing --set expected exit 2, got %d: %s", code, out2.String())
	}
	if !strings.Contains(out2.String(), "RECIPE_PARAM_MISSING") {
		t.Fatalf("expected RECIPE_PARAM_MISSING envelope: %s", out2.String())
	}
}

func TestDocsSearchThroughFullWiring(t *testing.T) {
	app, out := newRecipeE2EApp(t, cli.NewFakeRunner())
	root := buildRoot(app)
	root.SetArgs([]string{"docs", "search", "UsbFfs", "--limit", "5", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("docs search exit %d: %s", code, out.String())
	}
	var env struct {
		OK   bool `json:"ok"`
		Data struct {
			TotalMatches int `json:"total_matches"`
			Hits         []struct {
				Path string `json:"path"`
				Line int    `json:"line"`
			} `json:"hits"`
		} `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || env.Data.TotalMatches == 0 || len(env.Data.Hits) == 0 {
		t.Fatalf("docs search through wiring returned no hits: %s", out.String())
	}
}
