package device

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/capture"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// readyScript configures a FakeRunner that scripts `adb devices -l`,
// `dumpsys power`, and `exec-out screencap -p` for `device ready`.
type readyScript struct {
	devicesOut string
	powerOut   string
	shot       []byte
	shotErr    error
}

func (s *readyScript) runner() *cli.FakeRunner {
	r := cli.NewFakeRunner()
	r.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		joined := strings.Join(args, " ")
		if name == "adb" && len(args) >= 2 && args[0] == "devices" {
			return cli.CmdResult{Stdout: s.devicesOut}, nil
		}
		if strings.Contains(joined, "dumpsys power") {
			return cli.CmdResult{Stdout: s.powerOut}, nil
		}
		if strings.Contains(joined, "exec-out") && strings.Contains(joined, "screencap") {
			res := cli.CmdResult{Stdout: string(s.shot)}
			if s.shotErr != nil {
				res.ExitCode = 1
				res.Stderr = "screencap failed"
				return res, s.shotErr
			}
			return res, nil
		}
		return cli.CmdResult{ExitCode: 1, Stderr: "unmocked " + name + " " + joined},
			fmt.Errorf("unmocked command: %s %s", name, joined)
	}
	return r
}

func parseReadyEnvelope(t *testing.T, out string) struct {
	OK    bool             `json:"ok"`
	Data  ReadyResult      `json:"data"`
	Error *cli.ErrorDetail `json:"error"`
} {
	t.Helper()
	var env struct {
		OK    bool             `json:"ok"`
		Data  ReadyResult      `json:"data"`
		Error *cli.ErrorDetail `json:"error"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("invalid ready envelope: %v\n%s", err, out)
	}
	return env
}

func readyDevicesLine(serial, state, transport string) string {
	return "List of devices attached\n" + serial + " " + state +
		" product:swan model:B3110 device:swan transport_id:11\n"
}

const readyPowerAwakeWorn = "  mWakefulness=Awake\n  mScreenOn=true\n  mProximityPositive=true\n"

func TestReadyCommandReadyWithValidPNG(t *testing.T) {
	serial := testSerial("XR000060")
	script := &readyScript{
		devicesOut: readyDevicesLine(serial, "device", "usb"),
		powerOut:   readyPowerAwakeWorn,
		shot:       readFixture(t, "pixel-32x24.png"),
	}
	code, out, errOut := executeDeviceCmd(t, script.runner(), Hooks{}, "device", "ready", "--json")
	if code != cli.ExitOK {
		t.Fatalf("ready exit=%d want 0; stderr=%s out=%s", code, errOut, out)
	}
	env := parseReadyEnvelope(t, out)
	if !env.OK {
		t.Fatalf("expected ok envelope: %s", out)
	}
	if env.Data.Level != LevelReady {
		t.Errorf("level=%q want ready (blockers=%v warnings=%v)", env.Data.Level, env.Data.Blockers, env.Data.Warnings)
	}
	if env.Data.Device.Serial != serial || env.Data.Device.State != "device" || env.Data.Device.Transport != "usb" {
		t.Errorf("device payload wrong: %+v", env.Data.Device)
	}
	if env.Data.Power.Wakefulness != "Awake" || !env.Data.Power.ScreenOn || !env.Data.Power.ProximityPositive {
		t.Errorf("power payload wrong: %+v", env.Data.Power)
	}
	p := env.Data.Probe
	if !p.Attempted || !p.ValidPNG || !p.MagicOK || p.Width != 32 || p.Height != 24 || p.Bytes <= 0 {
		t.Errorf("probe payload wrong: %+v", p)
	}
	if p.PixelVariance <= 0.001 {
		t.Errorf("pixel variance=%v want >0.001 for gradient fixture", p.PixelVariance)
	}
}

func TestReadyCommandWarnWhenNotWorn(t *testing.T) {
	serial := testSerial("XR000061")
	script := &readyScript{
		devicesOut: readyDevicesLine(serial, "device", "usb"),
		powerOut:   "mWakefulness=Awake\nmScreenOn=true\nmProximityPositive=false\n",
		shot:       readFixture(t, "pixel-1x1.png"),
	}
	code, out, errOut := executeDeviceCmd(t, script.runner(), Hooks{}, "device", "ready", "--json")
	if code != cli.ExitOK {
		t.Fatalf("warn-level ready should still exit 0, got %d: %s", code, errOut)
	}
	env := parseReadyEnvelope(t, out)
	if env.Data.Level != LevelWarn {
		t.Errorf("level=%q want warn: %+v", env.Data.Level, env.Data.Warnings)
	}
	if len(env.Data.Warnings) == 0 {
		t.Error("expected wear warning")
	}
}

func TestReadyCommandBlockedOnSentinel(t *testing.T) {
	serial := testSerial("XR000062")
	script := &readyScript{
		devicesOut: readyDevicesLine(serial, "device", "usb"),
		powerOut:   readyPowerAwakeWorn,
		shot:       readFixture(t, "sentinel-50b.png"),
	}
	code, out, errOut := executeDeviceCmd(t, script.runner(), Hooks{}, "device", "ready", "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("sentinel ready exit=%d want 1; stderr=%s", code, errOut)
	}
	env := parseReadyEnvelope(t, out)
	if env.OK {
		t.Fatalf("expected ok:false envelope: %s", out)
	}
	if env.Data.Level != LevelBlocked {
		t.Errorf("level=%q want blocked", env.Data.Level)
	}
	if env.Data.Probe.ErrorCode != capture.ErrorCodeSentinel {
		t.Errorf("probe error_code=%q want SCREENCAP_SENTINEL", env.Data.Probe.ErrorCode)
	}
	if env.Error == nil || env.Error.Code != "SCREENCAP_SENTINEL" {
		t.Errorf("envelope error code=%+v want SCREENCAP_SENTINEL", env.Error)
	}
	if len(env.Data.Remediation) == 0 {
		t.Error("expected remediation list")
	}
}

func TestReadyCommandBlockedOnJPEGRenamed(t *testing.T) {
	serial := testSerial("XR000063")
	script := &readyScript{
		devicesOut: readyDevicesLine(serial, "device", "usb"),
		powerOut:   readyPowerAwakeWorn,
		shot:       readFixture(t, "jpeg-renamed.png"),
	}
	code, out, _ := executeDeviceCmd(t, script.runner(), Hooks{}, "device", "ready", "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("jpeg fixture exit=%d want 1: %s", code, out)
	}
	env := parseReadyEnvelope(t, out)
	if env.Error == nil || env.Error.Code != "SCREENCAP_INVALID" {
		t.Errorf("error code=%+v want SCREENCAP_INVALID", env.Error)
	}
}

func TestReadyCommandNoDeviceIsOfflineExit3(t *testing.T) {
	script := &readyScript{
		devicesOut: "List of devices attached\n",
		powerOut:   "",
		shot:       nil,
	}
	code, out, errOut := executeDeviceCmd(t, script.runner(), Hooks{}, "device", "ready", "--json")
	if code != cli.ExitOffline {
		t.Fatalf("no-device ready exit=%d want 3; stderr=%s", code, errOut)
	}
	env := parseReadyEnvelope(t, out)
	if env.OK || env.Data.Level != LevelBlocked {
		t.Errorf("expected blocked ok:false, got ok=%v level=%q", env.OK, env.Data.Level)
	}
	if env.Error == nil || env.Error.Code != "NO_DEVICE" {
		t.Errorf("error=%+v want NO_DEVICE", env.Error)
	}
}
