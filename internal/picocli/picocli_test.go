package picocli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newPicoTestApp(runner *cli.FakeRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.3.0",
	}
	return app, &stdout, &stderr
}

func executePico(t *testing.T, runner *cli.FakeRunner, argv ...string) (int, string) {
	t.Helper()
	app, out, _ := newPicoTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterPicoCLICommands(root, app)
	root.SetArgs(argv)
	code := cli.Execute(root, app)
	return code, out.String()
}

func TestParseVersionFixtures(t *testing.T) {
	cases := map[string]string{
		"0.4.2":                               "0.4.2",
		"pico-cli version 1.2.3":              "1.2.3",
		"@picoxr/pico-cli/0.3.1 darwin-arm64": "0.3.1",
		"v2.0.0-rc.1":                         "2.0.0-rc.1",
		"no version here":                     "",
		"":                                    "",
	}
	for raw, want := range cases {
		if got := ParseVersion(raw); got != want {
			t.Errorf("ParseVersion(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestDefaultSurfaceMapping(t *testing.T) {
	entries := DefaultSurface()
	if len(entries) < 10 {
		t.Fatalf("expected a broad curated surface, got %d entries", len(entries))
	}
	seen := map[string]bool{}
	readOnly, write := 0, 0
	for _, e := range entries {
		if e.Capability == "" || len(e.Path) == 0 {
			t.Fatalf("entry missing capability/path: %+v", e)
		}
		if seen[e.Capability] {
			t.Fatalf("duplicate capability %q", e.Capability)
		}
		seen[e.Capability] = true
		if e.ReadOnly {
			readOnly++
		}
		if e.Mutating {
			write++
		}
		if e.ReadOnly == e.Mutating {
			t.Fatalf("capability %q must be exactly read-only or mutating", e.Capability)
		}
		args, err := BuildArgs(e.Capability)
		if err != nil {
			t.Fatalf("BuildArgs(%s): %v", e.Capability, err)
		}
		if strings.Join(args, " ") != strings.Join(e.Path, " ") {
			t.Fatalf("BuildArgs(%s) = %v, want catalog path %v", e.Capability, args, e.Path)
		}
	}
	if readOnly == 0 || write == 0 {
		t.Fatalf("surface must include both read and write capabilities: ro=%d write=%d", readOnly, write)
	}

	// Extra tokens are appended (sub-action / flags).
	args, err := BuildArgs("scene-inspector", "hierarchy", "--format", "json")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"scene-inspector", "hierarchy", "--format", "json"}
	if strings.Join(args, "|") != strings.Join(want, "|") {
		t.Fatalf("extra args not appended: %v", args)
	}
	if _, err := BuildArgs("does-not-exist"); err == nil {
		t.Fatal("unknown capability must error")
	}
}

func TestDetectWithFakeRunner(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("pico-cli --version", cli.CmdResult{
		Stdout: "@picoxr/pico-cli/0.4.2 darwin-arm64 node-v20.10.0\n",
	}, nil)
	inst := Detect(context.Background(), runner)
	if !inst.Installed || inst.Version != "0.4.2" || inst.Path == "" {
		t.Fatalf("unexpected detection: %+v", inst)
	}

	// Missing binary: no error, Installed=false with a note.
	missing := cli.NewFakeRunner()
	missing.Binaries = map[string]string{}
	inst2 := Detect(context.Background(), missing)
	if inst2.Installed || inst2.ProbeNote == "" {
		t.Fatalf("expected not-installed detection with note, got %+v", inst2)
	}
}

func TestPicoCLIStatusContract(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubExact("pico-cli --version", cli.CmdResult{Stdout: "pico-cli v0.9.0\n"}, nil)
	code, out := executePico(t, runner, "pico-cli", "status", "--json")
	if code != cli.ExitOK {
		t.Fatalf("status exit=%d out=%s", code, out)
	}
	var env struct {
		OK   bool         `json:"ok"`
		Data StatusResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || !env.Data.Installed || env.Data.Version != "0.9.0" {
		t.Fatalf("unexpected status envelope: %+v", env.Data)
	}
	if env.Data.SurfaceTotal != len(DefaultSurface()) || env.Data.SurfaceTotal == 0 {
		t.Fatalf("surface count mismatch: %+v", env.Data)
	}
	if env.Data.InstallCommand != InstallCommand || len(env.Data.InstallGuide) < 3 {
		t.Fatalf("install guidance missing: %+v", env.Data)
	}
	if !contains(env.Data.Capabilities, "app-function-execute") {
		t.Fatalf("capabilities missing catalog entries: %v", env.Data.Capabilities)
	}

	// Not-installed status still exits OK and reports guidance.
	missing := cli.NewFakeRunner()
	missing.Binaries = map[string]string{}
	code2, out2 := executePico(t, missing, "pico-cli", "status", "--json")
	if code2 != cli.ExitOK {
		t.Fatalf("missing-binary status should be diagnostic exit 0, got %d: %s", code2, out2)
	}
	var env2 struct {
		Data StatusResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out2), &env2); err != nil {
		t.Fatal(err)
	}
	if env2.Data.Installed || !strings.Contains(env2.Data.InstallCommand, OfficialNPMPackage) {
		t.Fatalf("expected installed=false with install command: %+v", env2.Data)
	}
}

func TestPicoCLISurfaceAndGuideContract(t *testing.T) {
	runner := cli.NewFakeRunner()
	code, out := executePico(t, runner, "pico-cli", "surface", "interact", "--json")
	if code != cli.ExitOK {
		t.Fatalf("surface filter exit=%d out=%s", code, out)
	}
	var env struct {
		Data SurfaceResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.Count != 1 || env.Data.Capabilities[0].Capability != "interact" || !env.Data.Capabilities[0].Mutating {
		t.Fatalf("unexpected filtered surface: %+v", env.Data)
	}

	// Unknown capability -> ExitValidation (2).
	codeBad, _ := executePico(t, cli.NewFakeRunner(), "pico-cli", "surface", "nope", "--json")
	if codeBad != cli.ExitValidation {
		t.Fatalf("expected ExitValidation for unknown capability, got %d", codeBad)
	}

	// Guide payload.
	codeG, outG := executePico(t, cli.NewFakeRunner(), "pico-cli", "guide", "--json")
	if codeG != cli.ExitOK {
		t.Fatalf("guide exit=%d out=%s", codeG, outG)
	}
	var guide struct {
		Data GuideResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(outG), &guide); err != nil {
		t.Fatal(err)
	}
	if guide.Data.InstallCommand != InstallCommand || guide.Data.VerifyCommand != "pico-cli --version" || len(guide.Data.Steps) < 3 {
		t.Fatalf("unexpected guide payload: %+v", guide.Data)
	}
}

func TestPicoCLIRunMappingAndDryRun(t *testing.T) {
	runner := cli.NewFakeRunner()
	runner.StubContains("pico-cli app-function list", cli.CmdResult{Stdout: `{"functions":[]}`}, nil)
	code, out := executePico(t, runner, "pico-cli", "run", "app-function-list", "--json")
	if code != cli.ExitOK {
		t.Fatalf("run exit=%d out=%s", code, out)
	}
	var env struct {
		Data RunResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatal(err)
	}
	wantCmd := []string{"pico-cli", "app-function", "list", "--format", "json"}
	if strings.Join(env.Data.Command, "|") != strings.Join(wantCmd, "|") {
		t.Fatalf("command mapping wrong: %v", env.Data.Command)
	}
	if env.Data.Data == nil {
		t.Fatalf("expected parsed JSON data from fixture")
	}
	calls := runner.Calls()
	if len(calls) != 1 || calls[0].Name != "pico-cli" || strings.Join(calls[0].Args, " ") != "app-function list --format json" {
		t.Fatalf("expected one mapped pico-cli call, got %+v", calls)
	}

	// Forwarded extras after `--` reach the subprocess.
	runner2 := cli.NewFakeRunner()
	runner2.StubContains("pico-cli scene-inspector hierarchy", cli.CmdResult{Stdout: `{"entities":3}`}, nil)
	code2, out2 := executePico(t, runner2,
		"pico-cli", "run", "scene-inspector", "--json", "--", "hierarchy", "--format", "json")
	if code2 != cli.ExitOK {
		t.Fatalf("run with extras exit=%d out=%s", code2, out2)
	}
	var env2 struct {
		Data RunResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out2), &env2); err != nil {
		t.Fatal(err)
	}
	if !contains(env2.Data.Command, "hierarchy") || !contains(env2.Data.Command, "--format") {
		t.Fatalf("forwarded args missing from command: %v", env2.Data.Command)
	}

	// Dry-run plans without any subprocess call.
	runner3 := cli.NewFakeRunner()
	code3, out3 := executePico(t, runner3, "pico-cli", "run", "url-launch", "--dry-run", "--json")
	if code3 != cli.ExitOK {
		t.Fatalf("dry-run exit=%d out=%s", code3, out3)
	}
	var env3 struct {
		Data RunResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out3), &env3); err != nil {
		t.Fatal(err)
	}
	if !env3.Data.DryRun || len(runner3.Calls()) != 0 {
		t.Fatalf("dry-run must not invoke pico-cli: %+v calls=%d", env3.Data, len(runner3.Calls()))
	}

	// Missing binary on a real run -> ExitOffline (3) with PICO_CLI_NOT_FOUND.
	missing := cli.NewFakeRunner()
	missing.Binaries = map[string]string{}
	code4, out4 := executePico(t, missing, "pico-cli", "run", "app-function-list", "--json")
	if code4 != cli.ExitOffline {
		t.Fatalf("expected ExitOffline (3), got %d: %s", code4, out4)
	}
	if !strings.Contains(out4, "PICO_CLI_NOT_FOUND") {
		t.Fatalf("expected PICO_CLI_NOT_FOUND envelope: %s", out4)
	}

	// Unknown capability -> ExitValidation.
	code5, _ := executePico(t, cli.NewFakeRunner(), "pico-cli", "run", "bogus", "--json")
	if code5 != cli.ExitValidation {
		t.Fatalf("expected ExitValidation, got %d", code5)
	}
}

func TestRegisterPicoCLICommandsTree(t *testing.T) {
	app, _, _ := newPicoTestApp(cli.NewFakeRunner())
	root := cli.NewRootCommand(app)
	RegisterPicoCLICommands(root, app)
	for _, path := range [][]string{
		{"pico-cli", "status"},
		{"pico-cli", "surface"},
		{"pico-cli", "guide"},
		{"pico-cli", "run"},
	} {
		cmd, _, err := root.Find(path)
		if err != nil || cmd == nil {
			t.Fatalf("command path %v not registered: %v", path, err)
		}
	}
	runCmd, _, _ := root.Find([]string{"pico-cli", "run"})
	if !cli.IsMutating(runCmd) {
		t.Fatal("pico-cli run must carry the mutating annotation for MCP readonly gating")
	}
	statusCmd, _, _ := root.Find([]string{"pico-cli", "status"})
	if cli.IsMutating(statusCmd) {
		t.Fatal("pico-cli status must be read-only")
	}
}

func contains(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}
