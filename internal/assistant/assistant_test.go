package assistant

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newAssistantTestApp(runner *cli.FakeRunner) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "0.3.0-test",
	}
	return app, &stdout, &stderr
}

func executeAssistant(t *testing.T, app *cli.App, argv []string) int {
	t.Helper()
	root := cli.NewRootCommand(app)
	RegisterAssistantCommands(root, app)
	root.SetArgs(argv)
	return cli.Execute(root, app)
}

func TestAssistantCatalogCompleteness(t *testing.T) {
	if len(AssistantCatalog) != 104 {
		t.Fatalf("catalog entries = %d, want 104", len(AssistantCatalog))
	}
	seen := map[string]bool{}
	counts := map[string]int{}
	for _, e := range AssistantCatalog {
		if e.Name == "" {
			t.Fatal("empty catalog entry name")
		}
		if seen[e.Name] {
			t.Fatalf("duplicate catalog function %q", e.Name)
		}
		seen[e.Name] = true
		switch e.Tier {
		case "safe", "modify", "high_risk":
			counts[e.Tier]++
		default:
			t.Fatalf("entry %q has invalid tier %q", e.Name, e.Tier)
		}
	}
	// The com.pico.assistant section has exactly 5 read-only and 5 high-risk
	// rows in docs/APP_FUNCTIONS_CATALOG.md.
	if counts["safe"] != 5 || counts["high_risk"] != 5 || counts["modify"] != 94 {
		t.Fatalf("tier counts wrong: %+v", counts)
	}
	// Spot-check the load-bearing names and required params.
	byName := map[string]CatalogEntry{}
	for _, e := range AssistantCatalog {
		byName[e.Name] = e
	}
	obs := byName["vui.observe"]
	if len(obs.Required) != 2 || obs.Required[0] != "task_id" || obs.Required[1] != "window_id" {
		t.Fatalf("vui.observe required params wrong: %+v", obs)
	}
	if obs.Tier != "safe" {
		t.Fatalf("vui.observe must be safe, got %s", obs.Tier)
	}
	if byName["system_control.reboot"].Tier != "high_risk" {
		t.Fatal("system_control.reboot must be high_risk in the assistant catalog")
	}
	if _, ok := byName["pico_feedback.submit"]; ok {
		t.Fatal("pico_feedback.submit belongs to com.bytedance.os.feedback, not the assistant package catalog")
	}
	if byName["system_control.query_clipboard_text"].Tier != "safe" {
		t.Fatal("clipboard query must be safe")
	}
}

func TestQueryCatalog(t *testing.T) {
	clip := QueryCatalog(AssistantCatalog, CatalogFilter{Query: "clipboard"})
	names := map[string]bool{}
	for _, e := range clip {
		names[e.Name] = true
	}
	if len(clip) != 3 || !names["system_control.query_clipboard_text"] ||
		!names["system_control.copy_text_to_clipboard"] || !names["system_control.paste_text_from_clipboard"] {
		t.Fatalf("clipboard query wrong: %+v", clip)
	}
	safe := QueryCatalog(AssistantCatalog, CatalogFilter{Tier: "safe"})
	if len(safe) != 5 {
		t.Fatalf("safe filter = %d, want 5", len(safe))
	}
	high := QueryCatalog(AssistantCatalog, CatalogFilter{Tier: "high_risk"})
	if len(high) != 5 {
		t.Fatalf("high_risk filter = %d, want 5", len(high))
	}
	// Parameter-name query.
	mode := QueryCatalog(AssistantCatalog, CatalogFilter{Query: "mode"})
	found := false
	for _, e := range mode {
		if e.Name == "assistant.set_pico_assistant_perception_mode" {
			found = true
		}
	}
	if !found {
		t.Fatal("query on required param 'mode' should find perception mode")
	}
}

func TestMatchIntents(t *testing.T) {
	if all := MatchIntents(""); len(all) != len(VoiceIntents) {
		t.Fatalf("empty query should return all %d intents, got %d", len(VoiceIntents), len(all))
	}
	zh := MatchIntents("帮我截图")
	if len(zh) == 0 || zh[0].Function != "system_control.screenshot" {
		t.Fatalf("Chinese screenshot intent wrong: %+v", zh)
	}
	en := MatchIntents("please reboot the headset now")
	if len(en) == 0 || en[0].Function != "system_control.reboot" || en[0].Tier != "high_risk" {
		t.Fatalf("English reboot intent wrong: %+v", en)
	}
	clip := MatchIntents("read clipboard")
	ok := false
	for _, in := range clip {
		if in.Function == "system_control.query_clipboard_text" && in.ReadOnly {
			ok = true
		}
	}
	if !ok {
		t.Fatalf("clipboard read intent missing: %+v", clip)
	}
	if none := MatchIntents("zzzz-no-such-command"); len(none) != 0 {
		t.Fatalf("unknown query should match nothing, got %+v", none)
	}
}

func TestAssistantCatalogCommand(t *testing.T) {
	app, out, _ := newAssistantTestApp(cli.NewFakeRunner())
	code := executeAssistant(t, app, []string{"assistant", "catalog", "--tier", "safe", "--json"})
	if code != cli.ExitOK {
		t.Fatalf("catalog safe exit=%d out=%s", code, out.String())
	}
	var env struct {
		OK   bool          `json:"ok"`
		Data CatalogResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || env.Data.Total != 104 || env.Data.Matched != 5 || env.Data.Package != "com.pico.assistant" {
		t.Fatalf("catalog command wrong: %+v", env.Data)
	}

	// Invalid tier -> validation exit 2.
	appBad, outBad, _ := newAssistantTestApp(cli.NewFakeRunner())
	if code := executeAssistant(t, appBad, []string{"assistant", "catalog", "--tier", "nope", "--json"}); code != cli.ExitValidation {
		t.Fatalf("invalid tier expected exit 2, got %d: %s", code, outBad.String())
	}

	// Query command.
	appQ, outQ, _ := newAssistantTestApp(cli.NewFakeRunner())
	if code := executeAssistant(t, appQ, []string{"assistant", "catalog", "--query", "vui", "--json"}); code != cli.ExitOK {
		t.Fatalf("catalog query exit=%d out=%s", code, outQ.String())
	}
	var qEnv struct {
		Data CatalogResult `json:"data"`
	}
	if err := json.Unmarshal(outQ.Bytes(), &qEnv); err != nil {
		t.Fatal(err)
	}
	if qEnv.Data.Matched != 4 { // vui.execute, vui.finish, vui.observe, vui.request_authorization
		t.Fatalf("vui query matched %d, want 4: %+v", qEnv.Data.Matched, qEnv.Data.Entries)
	}
}

func TestAssistantIntentsCommand(t *testing.T) {
	app, out, _ := newAssistantTestApp(cli.NewFakeRunner())
	code := executeAssistant(t, app, []string{"assistant", "intents", "--query", "截图", "--json"})
	if code != cli.ExitOK {
		t.Fatalf("intents exit=%d out=%s", code, out.String())
	}
	var env struct {
		Data IntentResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.Count == 0 || env.Data.Intents[0].Function != "system_control.screenshot" {
		t.Fatalf("intents command wrong: %+v", env.Data)
	}
}

func TestAssistantObserveCommand(t *testing.T) {
	// Missing required flags -> exit 2.
	appMissing, outMissing, _ := newAssistantTestApp(cli.NewFakeRunner())
	if code := executeAssistant(t, appMissing, []string{"assistant", "observe", "--json"}); code != cli.ExitValidation {
		t.Fatalf("observe missing flags expected exit 2, got %d: %s", code, outMissing.String())
	}

	// Dry-run: plan only, no subprocess.
	runnerDry := cli.NewFakeRunner()
	appDry, outDry, _ := newAssistantTestApp(runnerDry)
	if code := executeAssistant(t, appDry, []string{"assistant", "observe", "--task-id", "task-1", "--window-id", "win-2", "--dry-run", "--json"}); code != cli.ExitOK {
		t.Fatalf("observe dry-run exit=%d out=%s", code, outDry.String())
	}
	if len(runnerDry.Calls()) != 0 {
		t.Fatalf("dry-run must not invoke runner: %+v", runnerDry.Calls())
	}
	if !strings.Contains(outDry.String(), "vui.observe") || !strings.Contains(outDry.String(), "task-1") {
		t.Fatalf("dry-run plan missing params: %s", outDry.String())
	}

	// Apply with faked pico-cli ViewTree JSON.
	runner := cli.NewFakeRunner()
	runner.StubContains("vui.observe", cli.CmdResult{Stdout: `{"viewTree":{"nodes":[]}}`}, nil)
	app, out, _ := newAssistantTestApp(runner)
	if code := executeAssistant(t, app, []string{"assistant", "observe", "--task-id", "task-1", "--window-id", "win-2", "--json"}); code != cli.ExitOK {
		t.Fatalf("observe apply exit=%d out=%s", code, out.String())
	}
	var env struct {
		Data ObserveResult `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.Function != "vui.observe" || env.Data.Output == nil {
		t.Fatalf("observe result wrong: %+v", env.Data)
	}
	found := false
	for _, call := range runner.Calls() {
		if call.Name == "pico-cli" {
			for i, a := range call.Args {
				if a == "--params" && i+1 < len(call.Args) && strings.Contains(call.Args[i+1], `"task_id":"task-1"`) {
					found = true
				}
			}
		}
	}
	if !found {
		t.Fatalf("observe params not recorded: %+v", runner.Calls())
	}

	// Missing pico-cli -> exit 3.
	runnerMissing := cli.NewFakeRunner()
	runnerMissing.Binaries["pico-cli"] = ""
	appMiss, outMiss, _ := newAssistantTestApp(runnerMissing)
	if code := executeAssistant(t, appMiss, []string{"assistant", "observe", "--task-id", "t", "--window-id", "w", "--json"}); code != cli.ExitOffline {
		t.Fatalf("missing pico-cli expected exit 3, got %d: %s", code, outMiss.String())
	}
}

func TestAssistantGroupAnnotations(t *testing.T) {
	app, _, _ := newAssistantTestApp(cli.NewFakeRunner())
	root := cli.NewRootCommand(app)
	RegisterAssistantCommands(root, app)
	for _, path := range []string{"assistant catalog", "assistant intents", "assistant observe"} {
		c, _, err := root.Find(strings.Fields(path))
		if err != nil || c == nil {
			t.Fatalf("%s missing: %v", path, err)
		}
		if cli.IsMutating(c) {
			t.Fatalf("%s must be read-only", path)
		}
	}
	// The group itself is a group command.
	g, _, err := root.Find([]string{"assistant"})
	if err != nil || g == nil {
		t.Fatalf("assistant group missing: %v", err)
	}
	if !cli.IsGroup(g) {
		t.Fatal("assistant must be registered as a group")
	}
}

// Ensure the group builder returns a usable cobra command tree.
func TestNewAssistantGroupType(t *testing.T) {
	app, _, _ := newAssistantTestApp(cli.NewFakeRunner())
	g := NewAssistantGroup(app)
	var _ *cobra.Command = g
	if g.Name() != "assistant" || len(g.Commands()) != 3 {
		t.Fatalf("assistant group wrong: name=%s children=%d", g.Name(), len(g.Commands()))
	}
}
