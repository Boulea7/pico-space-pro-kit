package device

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

type ndjsonEnvelopeLine struct {
	Event string           `json:"event"`
	OK    *bool            `json:"ok"`
	Data  json.RawMessage  `json:"data"`
	Error *cli.ErrorDetail `json:"error"`
}

func parseNDJSONLines(t *testing.T, out string) []ndjsonEnvelopeLine {
	t.Helper()
	var lines []ndjsonEnvelopeLine
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var ln ndjsonEnvelopeLine
		if err := json.Unmarshal([]byte(line), &ln); err != nil {
			t.Fatalf("invalid NDJSON line %q: %v", line, err)
		}
		lines = append(lines, ln)
	}
	return lines
}

func scriptedDevicesRunner(t *testing.T, deviceLines []string) (*cli.FakeRunner, *int) {
	t.Helper()
	runner := cli.NewFakeRunner()
	calls := 0
	runner.Handler = func(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
		if name == "adb" && len(args) >= 2 && args[0] == "devices" && args[1] == "-l" {
			calls++
			idx := calls - 1
			if idx >= len(deviceLines) {
				idx = len(deviceLines) - 1
			}
			return cli.CmdResult{Stdout: "List of devices attached\n" + deviceLines[idx] + "\n"}, nil
		}
		return cli.CmdResult{ExitCode: 1, Stderr: "unmocked " + name + " " + strings.Join(args, " ")},
			fmt.Errorf("unmocked command: %s %s", name, strings.Join(args, " "))
	}
	return runner, &calls
}

func executeDeviceCmd(t *testing.T, runner *cli.FakeRunner, hooks Hooks, argv ...string) (int, string, string) {
	t.Helper()
	app, stdout, stderr := newGuardTestApp(runner)
	root := cli.NewRootCommand(app)
	if hooks.Now != nil || hooks.Sleep != nil {
		RegisterDeviceCommandsWithHooks(root, app, hooks)
	} else {
		RegisterDeviceCommands(root, app)
	}
	// Keep synthetic serials/endpoints exact in JSON for assertions; redaction
	// itself is covered by internal/cli tests.
	argv = append(argv, "--no-redact")
	root.SetArgs(argv)
	code := cli.Execute(root, app)
	return code, stdout.String(), stderr.String()
}

func TestWaitCommandNDJSONOfflineToOnline(t *testing.T) {
	clock := newFakeClock()
	runner, calls := scriptedDevicesRunner(t, []string{
		"192.0.2.10:15555 offline product:swan model:B3110 device:swan transport_id:15",
		"192.0.2.10:15555 offline product:swan model:B3110 device:swan transport_id:15",
		"192.0.2.10:15555 device  product:swan model:B3110 device:swan transport_id:15",
	})
	hooks := Hooks{Now: clock.now, Sleep: clock.advanceSleep()}

	code, out, errOut := executeDeviceCmd(t, runner, hooks,
		"device", "wait", "--transport", "wifi",
		"--timeout-sec", "60", "--interval-sec", "10", "--ndjson")
	if code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d; stderr=%s stdout=%s", code, errOut, out)
	}

	lines := parseNDJSONLines(t, out)
	var events []string
	var envelope *ndjsonEnvelopeLine
	for i := range lines {
		ln := lines[i]
		if ln.Event != "" {
			events = append(events, ln.Event)
		}
		if ln.OK != nil {
			envelope = &lines[i]
		}
	}
	want := []string{EventOffline, EventReconnecting, EventReconnecting, EventOnline}
	if !equalStrings(events, want) {
		t.Fatalf("NDJSON event order=%v want %v (full=%s)", events, want, out)
	}
	if envelope == nil || envelope.OK == nil || !*envelope.OK {
		t.Fatalf("missing ok envelope terminal line: %s", out)
	}
	var summary WaitSummary
	if err := json.Unmarshal(envelope.Data, &summary); err != nil {
		t.Fatalf("unmarshal terminal summary: %v", err)
	}
	if summary.FinalState != FinalOnline || summary.Transitions != 1 {
		t.Fatalf("unexpected terminal summary: %+v", summary)
	}
	if *calls != 3 {
		t.Fatalf("devices poll calls=%d want 3", *calls)
	}
}

func TestWaitCommandNDJSONTimeout(t *testing.T) {
	clock := newFakeClock()
	runner, calls := scriptedDevicesRunner(t, []string{
		testSerial("XR000050") + " offline usb:1-2 product:swan model:B3110 device:swan transport_id:11",
	})
	hooks := Hooks{Now: clock.now, Sleep: clock.advanceSleep()}

	code, out, errOut := executeDeviceCmd(t, runner, hooks,
		"device", "wait", "--transport", "usb",
		"--timeout-sec", "30", "--interval-sec", "10", "--ndjson")
	if code != cli.ExitOffline {
		t.Fatalf("expected exit 3 on timeout, got %d; stderr=%s", code, errOut)
	}

	lines := parseNDJSONLines(t, out)
	var events []string
	var envelope *ndjsonEnvelopeLine
	for i := range lines {
		if lines[i].Event != "" {
			events = append(events, lines[i].Event)
		}
		if lines[i].OK != nil {
			envelope = &lines[i]
		}
	}
	if len(events) == 0 || events[len(events)-1] != EventTimeout {
		t.Fatalf("last NDJSON event must be timeout: %v (%s)", events, out)
	}
	if envelope == nil || envelope.OK == nil || *envelope.OK {
		t.Fatalf("terminal envelope must be ok:false: %s", out)
	}
	if envelope.Error == nil || envelope.Error.Code != "WAIT_TIMEOUT" {
		t.Fatalf("expected WAIT_TIMEOUT error detail, got %+v", envelope.Error)
	}
	if *calls < 3 {
		t.Fatalf("expected several polls before timeout, got %d", *calls)
	}
}

func TestWaitCommandJSONImmediateOnlineAndValidation(t *testing.T) {
	clock := newFakeClock()
	runner, _ := scriptedDevicesRunner(t, []string{
		testSerial("XR000051") + " device usb:1-2 product:swan model:B3110 device:swan transport_id:11",
	})
	hooks := Hooks{Now: clock.now, Sleep: clock.advanceSleep()}

	code, out, errOut := executeDeviceCmd(t, runner, hooks,
		"device", "wait", "--transport", "any", "--json")
	if code != cli.ExitOK {
		t.Fatalf("immediate online json exit=%d stderr=%s out=%s", code, errOut, out)
	}
	var env struct {
		OK   bool        `json:"ok"`
		Data WaitSummary `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("invalid json envelope: %v\n%s", err, out)
	}
	if !env.OK || env.Data.FinalState != FinalOnline {
		t.Fatalf("unexpected envelope: %+v", env)
	}

	// Invalid transport -> ExitValidation (2), no polling needed.
	runner2 := cli.NewFakeRunner()
	code, out2, _ := executeDeviceCmd(t, runner2, Hooks{}, "device", "wait", "--transport", "ble", "--json")
	if code != cli.ExitValidation {
		t.Fatalf("invalid transport exit=%d want 2: %s", code, out2)
	}
	if !strings.Contains(out2, "INVALID_TRANSPORT") {
		t.Fatalf("expected INVALID_TRANSPORT in error envelope: %s", out2)
	}

	// Non-positive timeout -> ExitValidation (2).
	code, out3, _ := executeDeviceCmd(t, cli.NewFakeRunner(), Hooks{},
		"device", "wait", "--timeout-sec", "0", "--json")
	if code != cli.ExitValidation {
		t.Fatalf("timeout=0 exit=%d want 2: %s", code, out3)
	}
}
