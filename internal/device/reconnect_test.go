package device

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// reconnectScript is a scripted FakeRunner implementing the reconnect chain's
// adb devices / reconnect / connect calls and the optional wireless-up tier.
type reconnectScript struct {
	deviceLines    []string // consumed one per `adb devices -l` probe; last repeats
	devicesCalls   int
	reconnectCalls int
	connectCalls   [][]string
	bootstrapCalls int

	connectFail   bool
	bootstrapFail bool
	reconnectFail bool
}

func (s *reconnectScript) handler(_ context.Context, _ []string, name string, args ...string) (cli.CmdResult, error) {
	joined := strings.Join(args, " ")
	switch {
	case name == "adb" && len(args) > 0 && args[0] == "devices":
		s.devicesCalls++
		idx := s.devicesCalls - 1
		if idx >= len(s.deviceLines) {
			idx = len(s.deviceLines) - 1
		}
		return cli.CmdResult{Stdout: "List of devices attached\n" + s.deviceLines[idx] + "\n"}, nil
	case name == "adb" && len(args) > 0 && args[0] == "reconnect":
		s.reconnectCalls++
		if s.reconnectFail {
			return cli.CmdResult{ExitCode: 1, Stderr: "adb: reconnect failed"}, fmt.Errorf("exit status 1")
		}
		return cli.CmdResult{Stdout: ""}, nil
	case name == "adb" && len(args) > 0 && args[0] == "connect":
		s.connectCalls = append(s.connectCalls, append([]string(nil), args...))
		target := args[len(args)-1]
		if s.connectFail {
			return cli.CmdResult{ExitCode: 1, Stdout: fmt.Sprintf("failed to connect to %s: Connection refused", target)},
				fmt.Errorf("exit status 1")
		}
		return cli.CmdResult{Stdout: "connected to " + target}, nil
	case len(args) >= 2 && args[0] == "wireless" && args[1] == "up":
		s.bootstrapCalls++
		if s.bootstrapFail {
			return cli.CmdResult{ExitCode: 1, Stdout: `{"ok":false}`}, fmt.Errorf("exit status 1")
		}
		return cli.CmdResult{Stdout: `{"ok":true,"recovered":true}`}, nil
	default:
		return cli.CmdResult{ExitCode: 1, Stderr: "unmocked " + name + " " + joined},
			fmt.Errorf("unmocked command: %s %s", name, joined)
	}
}

func (s *reconnectScript) runner() *cli.FakeRunner {
	r := cli.NewFakeRunner()
	r.Handler = s.handler
	return r
}

func parseReconnectEnvelope(t *testing.T, out string) struct {
	OK    bool             `json:"ok"`
	Data  ReconnectResult  `json:"data"`
	Error *cli.ErrorDetail `json:"error"`
} {
	t.Helper()
	var env struct {
		OK    bool             `json:"ok"`
		Data  ReconnectResult  `json:"data"`
		Error *cli.ErrorDetail `json:"error"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("invalid reconnect envelope: %v\n%s", err, out)
	}
	return env
}

func offlineLine(serial string) string {
	return serial + " offline product:swan model:B3110 device:swan transport_id:15"
}

func onlineWifiLine(serial string) string {
	return serial + " device  product:swan model:B3110 device:swan transport_id:15"
}

func onlineUSBLine(serial string) string {
	return serial + " device usb:1-2 product:swan model:B3110 device:swan transport_id:11"
}

func TestReconnectDryRunPlanMakesNoCalls(t *testing.T) {
	runner := cli.NewFakeRunner()
	code, out, errOut := executeDeviceCmd(t, runner, Hooks{}, "device", "reconnect", "--dry-run", "--json")
	if code != cli.ExitOK {
		t.Fatalf("dry-run exit=%d want 0: %s", code, errOut)
	}
	env := parseReconnectEnvelope(t, out)
	if !env.OK || !env.Data.DryRun {
		t.Fatalf("expected ok dry-run envelope: %s", out)
	}
	if len(env.Data.Steps) != 2 {
		t.Fatalf("plan steps=%d want 2: %+v", len(env.Data.Steps), env.Data.Steps)
	}
	if env.Data.Steps[0].Name != StepADBReconnect || !equalStrings(env.Data.Steps[0].Cmd, []string{"adb", "reconnect"}) {
		t.Errorf("step0 wrong: %+v", env.Data.Steps[0])
	}
	if env.Data.Steps[1].Name != StepADBConnect ||
		!equalStrings(env.Data.Steps[1].Cmd, []string{"adb", "connect", DefaultWirelessEndpoint}) {
		t.Errorf("step1 wrong (default endpoint): %+v", env.Data.Steps[1])
	}
	if len(runner.Calls()) != 0 {
		t.Fatalf("dry-run must not invoke subprocesses, got %v", runner.Calls())
	}
}

func TestReconnectRequiresConfirmExit4(t *testing.T) {
	s := &reconnectScript{deviceLines: []string{onlineUSBLine(testSerial("XR000070"))}}
	code, out, _ := executeDeviceCmd(t, s.runner(), Hooks{}, "device", "reconnect", "--json")
	if code != cli.ExitAuthOrConfirm {
		t.Fatalf("without --confirm exit=%d want 4: %s", code, out)
	}
	env := parseReconnectEnvelope(t, out)
	if env.Error == nil || env.Error.Code != "CONFIRMATION_REQUIRED" {
		t.Errorf("error=%+v want CONFIRMATION_REQUIRED", env.Error)
	}
	if s.reconnectCalls != 0 || s.devicesCalls != 0 || len(s.connectCalls) != 0 {
		t.Fatalf("confirm gate must run no steps: reconnect=%d devices=%d connect=%d",
			s.reconnectCalls, s.devicesCalls, len(s.connectCalls))
	}
}

func TestReconnectRecoversAtTier1ShortCircuits(t *testing.T) {
	serial := testSerial("XR000071")
	s := &reconnectScript{deviceLines: []string{onlineUSBLine(serial)}}
	code, out, errOut := executeDeviceCmd(t, s.runner(), Hooks{}, "device", "reconnect", "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("tier1 recovery exit=%d want 0: %s", code, errOut)
	}
	env := parseReconnectEnvelope(t, out)
	if !env.OK || !env.Data.Recovered {
		t.Fatalf("expected recovered envelope: %s", out)
	}
	if len(env.Data.Steps) != 1 || env.Data.Steps[0].Name != StepADBReconnect || !env.Data.Steps[0].OK {
		t.Fatalf("expected only successful adb-reconnect step: %+v", env.Data.Steps)
	}
	if s.reconnectCalls != 1 || len(s.connectCalls) != 0 || s.bootstrapCalls != 0 {
		t.Fatalf("success must short-circuit later tiers: reconnect=%d connect=%d bootstrap=%d",
			s.reconnectCalls, len(s.connectCalls), s.bootstrapCalls)
	}
	if env.Data.Device == nil || env.Data.Device.Serial != serial || env.Data.Device.Transport != "usb" {
		t.Errorf("recovered device payload wrong: %+v", env.Data.Device)
	}
}

func TestReconnectEscalatesToConnectAndRecovers(t *testing.T) {
	endpoint := "192.0.2.10:15555"
	s := &reconnectScript{deviceLines: []string{
		offlineLine(endpoint),
		onlineWifiLine(endpoint),
	}}
	code, out, errOut := executeDeviceCmd(t, s.runner(), Hooks{},
		"device", "reconnect", "--confirm", "--endpoint", endpoint, "--json")
	if code != cli.ExitOK {
		t.Fatalf("connect-tier recovery exit=%d want 0: %s", code, errOut)
	}
	env := parseReconnectEnvelope(t, out)
	if !env.Data.Recovered || len(env.Data.Steps) != 2 {
		t.Fatalf("expected recovery after connect with 2 steps: %+v", env.Data)
	}
	if env.Data.Steps[0].Name != StepADBReconnect || env.Data.Steps[1].Name != StepADBConnect {
		t.Errorf("step order wrong: %+v", env.Data.Steps)
	}
	if !env.Data.Steps[1].OK {
		t.Errorf("connect step should be ok: %+v", env.Data.Steps[1])
	}
	if len(s.connectCalls) != 1 || !equalStrings(s.connectCalls[0], []string{"connect", endpoint}) {
		t.Errorf("connect calls=%v want [[connect %s]]", s.connectCalls, endpoint)
	}
	if s.reconnectCalls != 1 || s.bootstrapCalls != 0 {
		t.Errorf("unexpected tier calls reconnect=%d bootstrap=%d", s.reconnectCalls, s.bootstrapCalls)
	}
}

func TestReconnectAllTiersFailReturnsExit1(t *testing.T) {
	endpoint := "192.0.2.20:15555"
	s := &reconnectScript{
		deviceLines: []string{offlineLine(endpoint)},
		connectFail: true,
	}
	code, out, errOut := executeDeviceCmd(t, s.runner(), Hooks{},
		"device", "reconnect", "--confirm", "--endpoint", endpoint, "--json")
	if code != cli.ExitRuntime {
		t.Fatalf("exhausted chain exit=%d want 1; stderr=%s", code, errOut)
	}
	env := parseReconnectEnvelope(t, out)
	if env.OK {
		t.Fatalf("expected ok:false: %s", out)
	}
	if env.Error == nil || env.Error.Code != "DEVICE_RECONNECT_FAILED" {
		t.Errorf("error=%+v want DEVICE_RECONNECT_FAILED", env.Error)
	}
	if env.Data.Recovered {
		t.Error("Recovered must be false")
	}
	if len(env.Data.Steps) != 2 || env.Data.Steps[1].OK {
		t.Errorf("expected 2 steps with failed connect: %+v", env.Data.Steps)
	}
}

func TestReconnectBootstrapTierRunsLastAndRecovers(t *testing.T) {
	endpoint := "192.0.2.30:15555"
	s := &reconnectScript{deviceLines: []string{
		offlineLine(endpoint),    // probe after adb reconnect
		offlineLine(endpoint),    // probe after adb connect
		onlineWifiLine(endpoint), // probe after wireless up
	}}
	code, out, errOut := executeDeviceCmd(t, s.runner(), Hooks{},
		"device", "reconnect", "--confirm", "--bootstrap", "--endpoint", endpoint, "--json")
	if code != cli.ExitOK {
		t.Fatalf("bootstrap recovery exit=%d want 0: %s", code, errOut)
	}
	env := parseReconnectEnvelope(t, out)
	if !env.Data.Recovered || len(env.Data.Steps) != 3 {
		t.Fatalf("expected recovery after 3 tiers: %+v", env.Data)
	}
	names := []string{env.Data.Steps[0].Name, env.Data.Steps[1].Name, env.Data.Steps[2].Name}
	if !equalStrings(names, []string{StepADBReconnect, StepADBConnect, StepWirelessUp}) {
		t.Errorf("tier order=%v", names)
	}
	bootstrapCmd := env.Data.Steps[2].Cmd
	if len(bootstrapCmd) < 3 || bootstrapCmd[1] != "wireless" || bootstrapCmd[2] != "up" {
		t.Errorf("bootstrap cmd wrong: %v", bootstrapCmd)
	}
	if s.bootstrapCalls != 1 {
		t.Errorf("bootstrap calls=%d want 1", s.bootstrapCalls)
	}
}

func TestReconnectAdbMissingHardShortCircuitsExit3(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.Binaries["adb"] = "" // LookPath fails for adb
	code, out, errOut := executeDeviceCmd(t, runner, Hooks{}, "device", "reconnect", "--confirm", "--json")
	if code != cli.ExitOffline {
		t.Fatalf("adb-missing exit=%d want 3; stderr=%s", code, errOut)
	}
	env := parseReconnectEnvelope(t, out)
	if env.Error == nil || env.Error.Code != "ADB_NOT_FOUND" {
		t.Errorf("error=%+v want ADB_NOT_FOUND", env.Error)
	}
	if len(env.Data.Steps) != 1 || env.Data.Steps[0].OK {
		t.Errorf("expected single failed first step: %+v", env.Data.Steps)
	}
}

func TestReconnectPlanIncludesBootstrapWhenRequested(t *testing.T) {
	r := &Reconnecter{Endpoint: "192.0.2.40:15555", Bootstrap: true, SelfBin: "spacepro"}
	plan := r.Plan()
	if len(plan) != 3 || plan[2].Name != StepWirelessUp {
		t.Fatalf("bootstrap plan wrong: %+v", plan)
	}
	if !equalStrings(plan[2].Cmd, []string{"spacepro", "wireless", "up", "--json"}) {
		t.Errorf("bootstrap cmd=%v", plan[2].Cmd)
	}
}
