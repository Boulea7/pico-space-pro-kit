package xr

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func runDockPowerTest(t *testing.T, result string, probeErr error, flags ...string) (string, int) {
	t.Helper()
	runner := cli.NewFakeRunner()
	runner.StubExact("adb devices -l", cli.CmdResult{Stdout: "List of devices attached\nTESTUNIT device model:B3110"}, nil)
	runner.StubExact("adb -s TESTUNIT shell "+dockPowerProbe, cli.CmdResult{Stdout: result}, probeErr)
	app, out, _ := newXRTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterXRCommands(root, app)
	root.SetArgs(append([]string{"xr", "dock-status"}, flags...))
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("dock-status exited %d: %s", code, out)
	}
	count := 0
	for _, call := range runner.Calls() {
		if slices.Contains(call.Args, dockPowerProbe) {
			count++
		}
	}
	return out.String(), count
}

func TestDockHeadsetPower(t *testing.T) {
	tests := []struct {
		name, output, expected string
		probeErr               error
	}{
		{
			name:     "reported battery and current boot",
			output:   "AC powered: true\nUSB powered: false\nWireless powered: false\nstatus: 2\nlevel: 95\nscale: 200\ntemperature: 372\nuptime: 60.71\nsys.boot.reason: reboot,userrequested\nro.boot.bootreason: cold\nbattery serial: PRIVATE_TEST_VALUE",
			expected: `{"battery_reading":"reported","battery_status":"charging","power_sources":{"ac":true,"usb":false,"wireless":false},"battery_percent":47.5,"battery_temperature_c":37.2,"uptime_seconds":60,"boot_reason":"reboot,userrequested","boot_reason_source":"sys.boot.reason"}`,
		},
		{
			name:     "Android battery override and fallback boot reason",
			output:   "(UPDATES STOPPED -- use 'reset' to restart)\nUSB powered: false\nstatus: 3\nlevel: 0\nscale: 100\ntemperature: 0\nuptime: 0.13\nro.boot.bootreason: powerkey",
			expected: `{"battery_reading":"simulated_override","battery_status":"discharging","power_sources":{"usb":false},"battery_percent":0,"battery_temperature_c":0,"uptime_seconds":0,"boot_reason":"powerkey","boot_reason_source":"ro.boot.bootreason"}`,
		},
		{
			name:     "emulator even without override marker",
			output:   "ro.boot.qemu: 1\nDock powered: true\nstatus: 5",
			expected: `{"battery_reading":"simulated_emulator","battery_status":"full","power_sources":{"dock":true}}`,
		},
		{
			name:     "battery denied with remaining uptime and boot reason",
			output:   "Permission Denial: cannot dump battery\nuptime: 18.21\nsys.boot.reason: Permission denied\nro.boot.bootreason: cold",
			expected: `{"battery_reading":"unavailable","uptime_seconds":18,"boot_reason":"cold","boot_reason_source":"ro.boot.bootreason"}`,
		},
		{
			name:     "probe inaccessible",
			probeErr: errors.New("permission denied"),
			expected: `{"battery_reading":"unavailable"}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, n := runDockPowerTest(t, tc.output, tc.probeErr, "--power", "--json")
			if n != 1 {
				t.Fatalf("expected one ADB power call, got %d", n)
			}
			var env struct {
				Data struct {
					HeadsetPower map[string]any `json:"headset_power"`
				} `json:"data"`
			}
			if err := json.Unmarshal([]byte(out), &env); err != nil {
				t.Fatal(err)
			}
			data := env.Data.HeadsetPower
			sampledAt, _ := data["sampled_at"].(string)
			if _, err := time.Parse(time.RFC3339Nano, sampledAt); err != nil || data["note"] != dockPowerNote {
				t.Fatalf("missing sample time or scope: %v", data)
			}
			delete(data, "sampled_at")
			delete(data, "note")
			var want map[string]any
			if err := json.Unmarshal([]byte(tc.expected), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(data, want) || strings.Contains(out, "PRIVATE_TEST_VALUE") {
				t.Fatalf("got %v, want %v", data, want)
			}
		})
	}
}

func TestDockHeadsetPowerOptInAndHumanOutput(t *testing.T) {
	out, count := runDockPowerTest(t, "", nil, "--json")
	if count != 0 || strings.Contains(out, "headset_power") {
		t.Fatalf("default dock-status unexpectedly sampled power: %s", out)
	}
	out, _ = runDockPowerTest(t, "status: 4\ntemperature: 385\nUSB powered: true\nsys.boot.reason: cold\nuptime: 120.9", nil, "--power")
	for _, expected := range []string{"not_charging", "38.5 °C", "usb=true", "120 s", "cold (sys.boot.reason)", dockPowerNote} {
		if !strings.Contains(out, expected) {
			t.Fatalf("human output missing %q: %s", expected, out)
		}
	}
}
