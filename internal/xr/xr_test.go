package xr

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newXRTestApp(runner *cli.FakeRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.2.0",
	}
	return app, &stdout, &stderr
}

func TestOpenXRProbeAndDockStatus(t *testing.T) {
	serial := "PB" + "3110" + "XR000001"
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{
		Stdout: "List of devices attached\n" + serial + " device model:B3110\n",
	}, nil)
	runner.StubContains("active_runtime.json", cli.CmdResult{
		Stdout: `{"runtime":{"library_path":"libopenxr_forwardloader.so"}}`,
	}, nil)
	runner.StubContains("dumpsys package", cli.CmdResult{
		Stdout: "com.pico.xr.openxr_runtime=2.2.0\ncom.pico.spatial.runtime=6.3.0.0\ncom.pico.mrservice=1.2.0\n",
	}, nil)
	runner.StubContains("libpxrruntime.so", cli.CmdResult{
		Stdout: strings.Join([]string{
			"XR_FB_passthrough",
			"XR_META_environment_depth",
			"XR_EXT_spatial_anchor",
			"XR_EXT_hand_tracking",
			"XR_PICO_secure_mixed_reality",
		}, "\n"),
	}, nil)
	runner.StubContains("SensorTest getcaminfo", cli.CmdResult{
		Stdout: strings.Join([]string{
			"info: 2097152, NV12, 3840, 1440, 270, DP_IN0",
			"info: 2097152, 36, 2880, 1080, 270, , 0, 0.",
			"info: 4194304, 36, 5760, 2160, 270, , 0, 0.",
			"RET: 0",
		}, "\n"),
	}, nil)
	runner.StubContains("/sys/class/typec", cli.CmdResult{Stdout: "data_role=host"}, nil)
	runner.StubContains("dumpsys display", cli.CmdResult{Stdout: strings.Join([]string{
		`DisplayDeviceInfo{"Built-in Screen": uniqueId="local:0", type INTERNAL, state ON}`,
		`DisplayDeviceInfo{"Spatial Window": uniqueId="virtual:1", type VIRTUAL, state ON}`,
		`DisplayDeviceInfo{"Desk": uniqueId="local:1", type EXTERNAL, state ON}`,
		`DisplayDeviceInfo{"Television": uniqueId="local:2", type HDMI, state ON}`,
		`DisplayDeviceInfo{"Wireless display": uniqueId="wifi:0", type WIFI, state ON}`,
	}, "\n")}, nil)
	runner.StubContains("ps -A -o name", cli.CmdResult{Stdout: "com.picovr.picostreamassistant"}, nil)

	// openxr-probe
	app, stdout, _ := newXRTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	root.SetArgs([]string{"xr", "openxr-probe", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}
	var probeEnv struct {
		OK   bool              `json:"ok"`
		Data OpenXRProbeResult `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &probeEnv); err != nil {
		t.Fatal(err)
	}
	if probeEnv.Data.ExtensionCount != 5 || len(probeEnv.Data.Categories["spatial_ml_render"]) != 1 {
		t.Fatalf("unexpected openxr probe data: %+v", probeEnv.Data)
	}

	// dock-status
	app2, stdout2, _ := newXRTestApp(runner)
	root2 := cli.NewRootCommand(app2)
	RegisterXRCommands(root2, app2)
	root2.SetArgs([]string{"xr", "dock-status", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout2.String())
	}
	var dockEnv struct {
		OK   bool             `json:"ok"`
		Data DockStatusResult `json:"data"`
	}
	if err := json.Unmarshal(stdout2.Bytes(), &dockEnv); err != nil {
		t.Fatal(err)
	}
	if !dockEnv.Data.HALListingAvailable || !dockEnv.Data.ReadyForWiredDock || !dockEnv.Data.Channels[0].Detected || !dockEnv.Data.Channels[1].Detected {
		t.Fatalf("expected both DP_IN0 and DP_IN1 detected: %+v", dockEnv.Data)
	}
	if dockEnv.Data.SourceSignal != "unmeasured" {
		t.Fatalf("unexpected source signal from a HAL capability listing: %q", dockEnv.Data.SourceSignal)
	}
	if !slices.Contains(dockEnv.Data.Channels[0].Resolutions, "2880x1080") ||
		!slices.Contains(dockEnv.Data.Channels[1].Resolutions, "5760x2160") {
		t.Fatalf("missing unnamed dock modes: %+v", dockEnv.Data.Channels)
	}
	displays := dockEnv.Data.ExternalDisplays
	if len(displays) != 3 || !strings.Contains(displays[0], "Desk") ||
		!strings.Contains(displays[1], "Television") || !strings.Contains(displays[2], "Wireless display") {
		t.Fatalf("unexpected external display devices: %v", displays)
	}
}

func TestDockChannelsWithoutInputModes(t *testing.T) {
	for _, tc := range []struct {
		name, listing string
		available     bool
	}{
		{"other camera modes returned", "info: 256, NV12, 320, 240, 90, IMX611\nRET: 0", true},
		{"sensor listing unavailable", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runner := cli.NewFakeRunner()
			runner.StubExact("adb devices -l", cli.CmdResult{Stdout: "List of devices attached\nTESTDEV001 device usb:1-1"}, nil)
			if tc.listing != "" {
				runner.StubContains("SensorTest getcaminfo", cli.CmdResult{Stdout: tc.listing}, nil)
			}
			app, out, _ := newXRTestApp(runner)
			root := cli.NewRootCommand(app)
			RegisterXRCommands(root, app)
			root.SetArgs([]string{"xr", "dock-status", "--json"})
			if code := cli.Execute(root, app); code != cli.ExitOK {
				t.Fatalf("unexpected exit %d", code)
			}
			var env struct {
				Data DockStatusResult `json:"data"`
			}
			if err := json.Unmarshal(out.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			if env.Data.HALListingAvailable != tc.available || env.Data.ReadyForWiredDock || env.Data.SourceSignal != "unmeasured" {
				t.Fatalf("unexpected dock probe: %+v", env.Data)
			}
		})
	}
}

func TestAppFunctionSafetyTiersAndGuards(t *testing.T) {
	if ClassifyAppFunctionTier("system_control.query_system_battery_status") != "safe" {
		t.Fatalf("expected safe tier")
	}
	if ClassifyAppFunctionTier("worldspace.set_window_distance") != "modify" {
		t.Fatalf("expected modify tier")
	}
	if ClassifyAppFunctionTier("system_control.reboot") != "high_risk" {
		t.Fatalf("expected high_risk tier")
	}
	if ClassifyAppFunctionTier("pico_connect.stop_streaming") != "high_risk" {
		t.Fatalf("expected high_risk tier for stop_streaming")
	}

	runner := cli.NewFakeRunner()
	runner.StubContains("pico-cli app-function list", cli.CmdResult{
		Stdout: `{"functions":[
			{"schemaName":"system_control.query_system_battery_status","packageName":"com.pico.assistant"},
			{"schemaName":"worldspace.set_window_distance","packageName":"com.picoxr.worldspace"},
			{"schemaName":"system_control.reboot","packageName":"com.picoxr.systemui"}
		]}`,
	}, nil)
	runner.StubContains("pico-cli app-function execute", cli.CmdResult{
		Stdout: `{"status":"ok"}`,
	}, nil)

	// 1. list
	app, stdout, _ := newXRTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	root.SetArgs([]string{"xr", "app-function", "list", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}
	var listEnv struct {
		Data AppFunctionListResult `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &listEnv); err != nil {
		t.Fatal(err)
	}
	if listEnv.Data.Total != 3 || listEnv.Data.TierCounts["safe"] != 1 || listEnv.Data.TierCounts["high_risk"] != 1 {
		t.Fatalf("unexpected tier counts: %+v", listEnv.Data)
	}

	// 2. Hard block pico_connect.stop_streaming -> ExitConflict (5)
	appStop, stdoutStop, _ := newXRTestApp(runner)
	rootStop := cli.NewRootCommand(appStop)
	RegisterXRCommands(rootStop, appStop)
	rootStop.SetArgs([]string{"xr", "app-function", "run", "pico_connect.stop_streaming", "--confirm", "--json"})
	if code := cli.Execute(rootStop, appStop); code != cli.ExitConflict {
		t.Fatalf("expected ExitConflict (5) for pico_connect.stop_streaming, got %d: %s", code, stdoutStop.String())
	}

	// 3. High-risk function without --confirm in non-TTY -> ExitAuthOrConfirm (4)
	appReboot, stdoutReboot, _ := newXRTestApp(runner)
	rootReboot := cli.NewRootCommand(appReboot)
	RegisterXRCommands(rootReboot, appReboot)
	rootReboot.SetArgs([]string{"xr", "app-function", "run", "system_control.reboot", "--json"})
	if code := cli.Execute(rootReboot, appReboot); code != cli.ExitAuthOrConfirm {
		t.Fatalf("expected ExitAuthOrConfirm (4) for high-risk reboot without --confirm, got %d: %s", code, stdoutReboot.String())
	}

	// 4. High-risk function with --dry-run succeeds safely without calling pico-cli!
	appDry, stdoutDry, _ := newXRTestApp(runner)
	rootDry := cli.NewRootCommand(appDry)
	RegisterXRCommands(rootDry, appDry)
	rootDry.SetArgs([]string{"xr", "app-function", "run", "system_control.reboot", "--dry-run", "--json"})
	if code := cli.Execute(rootDry, appDry); code != cli.ExitOK {
		t.Fatalf("expected exit 0 on dry-run, got %d: %s", code, stdoutDry.String())
	}
}

func TestWorkspacePresetsAndPerfettoValidation(t *testing.T) {
	runner := cli.NewFakeRunner()
	for _, preset := range []string{"coding", "meeting", "focus", "recall"} {
		app, stdout, _ := newXRTestApp(runner)
		root := cli.NewRootCommand(app)
		RegisterXRCommands(root, app)
		root.SetArgs([]string{"xr", "workspace", preset, "--dry-run", "--json"})
		if code := cli.Execute(root, app); code != cli.ExitOK {
			t.Fatalf("preset %s dry-run failed with %d: %s", preset, code, stdout.String())
		}
		var env struct {
			OK   bool            `json:"ok"`
			Data WorkspaceResult `json:"data"`
		}
		if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
			t.Fatal(err)
		}
		if len(env.Data.Actions) < 2 {
			t.Fatalf("expected >=2 actions for preset %s, got %+v", preset, env.Data)
		}
	}

	// Invalid preset -> ExitValidation (2)
	appBad, _, _ := newXRTestApp(runner)
	rootBad := cli.NewRootCommand(appBad)
	RegisterXRCommands(rootBad, appBad)
	rootBad.SetArgs([]string{"xr", "workspace", "unknown-preset", "--json"})
	if code := cli.Execute(rootBad, appBad); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation (2), got %d", code)
	}

	// Perfetto dry-run & validation
	appPerf, stdoutPerf, _ := newXRTestApp(runner)
	rootPerf := cli.NewRootCommand(appPerf)
	RegisterXRCommands(rootPerf, appPerf)
	rootPerf.SetArgs([]string{"xr", "perfetto", "--package", "com.example.xr", "--duration", "15", "--dry-run", "--json"})
	if code := cli.Execute(rootPerf, appPerf); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdoutPerf.String())
	}

	appPerfBad, _, _ := newXRTestApp(runner)
	rootPerfBad := cli.NewRootCommand(appPerfBad)
	RegisterXRCommands(rootPerfBad, appPerfBad)
	rootPerfBad.SetArgs([]string{"xr", "perfetto", "--duration", "999", "--package", "com.example.xr", "--json"})
	if code := cli.Execute(rootPerfBad, appPerfBad); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation (2) for duration > 300, got %d", code)
	}
}
