package recipe

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newRecipeTestApp(t *testing.T) (*cli.App, *bytes.Buffer) {
	t.Helper()
	var out bytes.Buffer
	app := &cli.App{
		Runner:      cli.NewFakeRunner(),
		In:          strings.NewReader(""),
		Out:         &out,
		ErrOut:      &bytes.Buffer{},
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "test",
	}
	return app, &out
}

// recordingExecutor returns an Executor that records handler-level argv and
// returns a canned envelope.
func recordingExecutor(calls *[][]string, mu *sync.Mutex, fail bool) Executor {
	return func(_ context.Context, argv []string) (*Envelope, int, error) {
		mu.Lock()
		*calls = append(*calls, append([]string(nil), argv...))
		mu.Unlock()
		if fail {
			return &Envelope{
				OK:      false,
				Command: "recipe list",
				Error:   &cli.ErrorDetail{Code: "FAKE_STEP_FAIL", Message: "synthetic step failure"},
			}, cli.ExitRuntime, nil
		}
		return &Envelope{OK: true, Command: "recipe list", Device: &cli.DeviceInfo{State: "device"}}, cli.ExitOK, nil
	}
}

func registerTestTree(app *cli.App, fsys fstest.MapFS, exec Executor) *cobra.Command {
	root := cli.NewRootCommand(app)
	hooks := Hooks{}
	if fsys != nil {
		hooks.RecipeFS = fsys
	}
	if exec != nil {
		hooks.Executor = exec
	}
	RegisterRecipeCommandsWithHooks(root, app, hooks)
	return root
}

func demoFS(t *testing.T) fstest.MapFS {
	t.Helper()
	fsys := fstest.MapFS{}
	// Parse the simple "name: |" block fixture by writing explicit files.
	fsys["safe-demo.yaml"] = &fstest.MapFile{Data: []byte(`id: safe-demo
title: Safe demo
tags: [demo, safe]
steps:
  - name: List recipes
    command: ["recipe", "list"]
    tier: safe
`)}
	fsys["modify-demo.yaml"] = &fstest.MapFile{Data: []byte(`id: modify-demo
title: Modify demo
tags: [demo]
steps:
  - name: List recipes at declared modify tier
    command: ["recipe", "list"]
    tier: modify
`)}
	fsys["highrisk-demo.yaml"] = &fstest.MapFile{Data: []byte(`id: highrisk-demo
title: High risk demo
tags: [demo, risk]
steps:
  - name: Run the recipe command (annotated high_risk)
    command: ["recipe", "run", "safe-demo"]
    tier: high_risk
`)}
	fsys["param-demo.yaml"] = &fstest.MapFile{Data: []byte(`id: param-demo
title: Parameter demo
tags: [demo]
params:
  - name: target
    description: recipe id to show
    required: true
  - name: mode
    default: fast
steps:
  - name: Show target recipe
    command: ["recipe", "show", "{{target}}", "--set", "mode={{mode}}"]
    tier: safe
`)}
	return fsys
}

func decodeEnvelope(t *testing.T, out *bytes.Buffer) struct {
	OK    bool             `json:"ok"`
	Data  json.RawMessage  `json:"data"`
	Error *cli.ErrorDetail `json:"error"`
} {
	t.Helper()
	var env struct {
		OK    bool             `json:"ok"`
		Data  json.RawMessage  `json:"data"`
		Error *cli.ErrorDetail `json:"error"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid envelope %q: %v", out.String(), err)
	}
	return env
}

func TestEmbeddedLibraryParsesAndValidatesAgainstRealPaths(t *testing.T) {
	lib, err := EmbeddedLibrary()
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, r := range lib {
		if err := r.Validate(); err != nil {
			t.Fatalf("embedded recipe %s invalid: %v", r.ID, err)
		}
		ids[r.ID] = true
		if r.MaxTierOf() != TierSafe {
			t.Fatalf("shipped recipe %s must be all-safe, got %s", r.ID, r.MaxTierOf())
		}
	}
	for _, want := range []string{"device-health-check", "apk-delivery-verify", "wireless-status-patrol"} {
		if !ids[want] {
			t.Fatalf("missing embedded recipe %q in %v", want, ids)
		}
	}

	// Build a tree with the real recipe group plus stub commands mirroring the
	// paths/annotations the shipped recipes reference.
	app, _ := newRecipeTestApp(t)
	root := cli.NewRootCommand(app)
	RegisterRecipeCommands(root, app)
	addReadOnlyStub(root, "doctor")
	system := cli.NewGroupCommand("system", "system", "")
	root.AddCommand(system)
	addReadOnlyStub(system, "root-check")
	verify := &cobra.Command{Use: "verify-apk", RunE: func(*cobra.Command, []string) error { return nil }}
	verify.Flags().StringArray("package", nil, "")
	verify.Flags().StringArray("apk", nil, "")
	cli.AnnotateReadOnly(verify)
	system.AddCommand(verify)
	wireless := cli.NewGroupCommand("wireless", "wireless", "")
	root.AddCommand(wireless)
	addReadOnlyStub(wireless, "status")

	for _, r := range lib {
		if err := r.ValidateAgainstRoot(root); err != nil {
			t.Fatalf("embedded recipe %s does not resolve in the command tree: %v", r.ID, err)
		}
	}
}

func addReadOnlyStub(parent *cobra.Command, name string) {
	cmd := &cobra.Command{Use: name, RunE: func(*cobra.Command, []string) error { return nil }}
	cli.AnnotateReadOnly(cmd)
	parent.AddCommand(cmd)
}

func TestLoadLibraryRejectsBadRecipes(t *testing.T) {
	badYAML := fstest.MapFS{"bad.yaml": &fstest.MapFile{Data: []byte("id: [unclosed\nsteps: [")}}
	if _, err := LoadLibrary(badYAML); err == nil || cli.AsCLIError(err).Detail.Code != "RECIPE_PARSE_FAILED" {
		t.Fatalf("expected RECIPE_PARSE_FAILED, got %v", err)
	}

	dup := fstest.MapFS{
		"a.yaml": &fstest.MapFile{Data: []byte("id: same\ntitle: A\nsteps:\n  - command: [\"recipe\", \"list\"]\n    tier: safe\n")},
		"b.yaml": &fstest.MapFile{Data: []byte("id: same\ntitle: B\nsteps:\n  - command: [\"recipe\", \"list\"]\n    tier: safe\n")},
	}
	if _, err := LoadLibrary(dup); err == nil || cli.AsCLIError(err).Detail.Code != "RECIPE_DUPLICATE_ID" {
		t.Fatalf("expected RECIPE_DUPLICATE_ID, got %v", err)
	}

	jsonRecipe := fstest.MapFS{"ok.json": &fstest.MapFile{Data: []byte(`{"id":"json-one","title":"JSON","steps":[{"name":"x","command":["recipe","list"],"tier":"safe"}]}`)}}
	lib, err := LoadLibrary(jsonRecipe)
	if err != nil || len(lib) != 1 || lib[0].ID != "json-one" {
		t.Fatalf("JSON recipe parse failed: %+v %v", lib, err)
	}

	invalidTier := fstest.MapFS{"t.yaml": &fstest.MapFile{Data: []byte("id: t\ntitle: T\nsteps:\n  - command: [\"recipe\", \"list\"]\n    tier: superuser\n")}}
	if _, err := LoadLibrary(invalidTier); err == nil || cli.AsCLIError(err).Detail.Code != "RECIPE_TIER_INVALID" {
		t.Fatalf("expected RECIPE_TIER_INVALID, got %v", err)
	}
}

func TestParamResolutionAndRendering(t *testing.T) {
	r := &Recipe{ID: "param-demo", Params: []Param{
		{Name: "target", Required: true},
		{Name: "mode", Default: "fast"},
	}, Steps: []Step{{Command: []string{"recipe", "show", "{{target}}", "--set", "mode={{mode}}"}}}}

	values, missing, err := ResolveParams(r, nil, true)
	if err == nil || cli.AsCLIError(err).Detail.Code != "RECIPE_PARAM_MISSING" || len(missing) != 1 || missing[0] != "target" {
		t.Fatalf("strict missing param: values=%v missing=%v err=%v", values, missing, err)
	}

	values, _, err = ResolveParams(r, []string{"target=safe-demo"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if values["target"] != "safe-demo" || values["mode"] != "fast" {
		t.Fatalf("defaults/sets wrong: %+v", values)
	}
	rendered, err := RenderCommand(r.Steps[0].Command, values)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"recipe", "show", "safe-demo", "--set", "mode=fast"}
	if strings.Join(rendered, "|") != strings.Join(want, "|") {
		t.Fatalf("rendered argv mismatch: %+v", rendered)
	}

	if _, _, err := ResolveParams(r, []string{"no-equals"}, true); err == nil || cli.AsCLIError(err).Detail.Code != "RECIPE_SET_INVALID" {
		t.Fatalf("expected RECIPE_SET_INVALID, got %v", err)
	}
	if _, _, err := ResolveParams(r, []string{"unknown=x"}, true); err == nil || cli.AsCLIError(err).Detail.Code != "RECIPE_PARAM_UNKNOWN" {
		t.Fatalf("expected RECIPE_PARAM_UNKNOWN, got %v", err)
	}

	// Lenient show path keeps unresolved placeholders visible.
	lenientValues, missing, err := ResolveParams(r, nil, false)
	if err != nil || len(missing) != 1 {
		t.Fatalf("lenient resolve: %v %v", missing, err)
	}
	lenient := RenderCommandLenient(r.Steps[0].Command, lenientValues)
	if lenient[2] != "{{target}}" || lenient[4] != "mode=fast" {
		t.Fatalf("lenient rendering should keep missing template and apply defaults: %+v", lenient)
	}
}

func TestRecipeListCommandWithTagFilter(t *testing.T) {
	app, out := newRecipeTestApp(t)
	var mu sync.Mutex
	var calls [][]string
	root := registerTestTree(app, demoFS(t), recordingExecutor(&calls, &mu, false))

	root.SetArgs([]string{"recipe", "list", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("list exit %d: %s", code, out.String())
	}
	env := decodeEnvelope(t, out)
	var list ListResult
	if err := json.Unmarshal(env.Data, &list); err != nil {
		t.Fatal(err)
	}
	if list.Count != 4 {
		t.Fatalf("expected 4 recipes, got %d", list.Count)
	}

	app2, out2 := newRecipeTestApp(t)
	root2 := registerTestTree(app2, demoFS(t), nil)
	root2.SetArgs([]string{"recipe", "list", "--tag", "safe", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitOK {
		t.Fatalf("tag list exit %d: %s", code, out2.String())
	}
	var tagged ListResult
	if err := json.Unmarshal(decodeEnvelope(t, out2).Data, &tagged); err != nil {
		t.Fatal(err)
	}
	if tagged.Count != 1 || tagged.Recipes[0].ID != "safe-demo" {
		t.Fatalf("tag filter wrong: %+v", tagged.Recipes)
	}

	// Human mode renders the table.
	app3, out3 := newRecipeTestApp(t)
	root3 := registerTestTree(app3, demoFS(t), nil)
	root3.SetArgs([]string{"recipe", "list"})
	if code := cli.Execute(root3, app3); code != cli.ExitOK {
		t.Fatalf("human list exit %d: %s", code, out3.String())
	}
	if !strings.Contains(out3.String(), "safe-demo") || !strings.Contains(out3.String(), "MAX TIER") {
		t.Fatalf("human list missing table content: %s", out3.String())
	}
}

func TestRecipeRunConfirmationLayeringAndDryRun(t *testing.T) {
	scenarios := []struct {
		name        string
		args        []string
		ttty        bool
		stdin       string
		wantCode    int
		wantCalls   int
		wantConfirm bool
		wantCode2   string
	}{
		{name: "safe runs without confirm", args: []string{"recipe", "run", "safe-demo", "--json"}, wantCode: cli.ExitOK, wantCalls: 1},
		{name: "modify blocked non-tty", args: []string{"recipe", "run", "modify-demo", "--json"}, wantCode: cli.ExitAuthOrConfirm, wantCalls: 0, wantCode2: "CONFIRMATION_REQUIRED"},
		{name: "modify dry-run plans only", args: []string{"recipe", "run", "modify-demo", "--dry-run", "--json"}, wantCode: cli.ExitOK, wantCalls: 0},
		{name: "modify confirmed runs", args: []string{"recipe", "run", "modify-demo", "--confirm", "--json"}, wantCode: cli.ExitOK, wantCalls: 1, wantConfirm: true},
		{name: "highrisk blocked non-tty", args: []string{"recipe", "run", "highrisk-demo", "--json"}, wantCode: cli.ExitAuthOrConfirm, wantCalls: 0, wantCode2: "CONFIRMATION_REQUIRED"},
		{name: "highrisk confirmed runs", args: []string{"recipe", "run", "highrisk-demo", "--confirm", "--json"}, wantCode: cli.ExitOK, wantCalls: 1, wantConfirm: true},
		{name: "tty yes approves", args: []string{"recipe", "run", "modify-demo", "--json"}, ttty: true, stdin: "y\n", wantCode: cli.ExitOK, wantCalls: 1, wantConfirm: true},
		{name: "tty no declines", args: []string{"recipe", "run", "modify-demo", "--json"}, ttty: true, stdin: "n\n", wantCode: cli.ExitAuthOrConfirm, wantCalls: 0, wantCode2: "CONFIRMATION_DECLINED"},
		{name: "unknown recipe", args: []string{"recipe", "run", "nope", "--json"}, wantCode: cli.ExitValidation, wantCalls: 0, wantCode2: "RECIPE_NOT_FOUND"},
		{name: "missing required param", args: []string{"recipe", "run", "param-demo", "--json"}, wantCode: cli.ExitValidation, wantCalls: 0, wantCode2: "RECIPE_PARAM_MISSING"},
		{name: "param supplied renders", args: []string{"recipe", "run", "param-demo", "--set", "target=safe-demo", "--json"}, wantCode: cli.ExitOK, wantCalls: 1},
	}

	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			app, out := newRecipeTestApp(t)
			if sc.ttty {
				app.IsStdinTTY = func() bool { return true }
				app.In = strings.NewReader(sc.stdin)
			}
			var mu sync.Mutex
			var calls [][]string
			root := registerTestTree(app, demoFS(t), recordingExecutor(&calls, &mu, false))
			root.SetArgs(sc.args)
			code := cli.Execute(root, app)
			if code != sc.wantCode {
				t.Fatalf("exit code = %d, want %d; output: %s", code, sc.wantCode, out.String())
			}
			mu.Lock()
			gotCalls := len(calls)
			var lastArgv []string
			if gotCalls > 0 {
				lastArgv = calls[gotCalls-1]
			}
			mu.Unlock()
			if gotCalls != sc.wantCalls {
				t.Fatalf("executor calls = %d, want %d (calls=%v)", gotCalls, sc.wantCalls, calls)
			}
			if sc.wantCode2 != "" {
				env := decodeEnvelope(t, out)
				if env.Error == nil || env.Error.Code != sc.wantCode2 {
					t.Fatalf("error code = %+v, want %s; output %s", env.Error, sc.wantCode2, out.String())
				}
			}
			if sc.wantConfirm && gotCalls > 0 {
				found := false
				for _, a := range lastArgv {
					if a == "--confirm" {
						found = true
					}
				}
				if !found {
					t.Fatalf("approved step argv missing --confirm: %+v", lastArgv)
				}
			}
			if sc.name == "modify dry-run plans only" {
				var run RunResult
				if err := json.Unmarshal(decodeEnvelope(t, out).Data, &run); err != nil {
					t.Fatal(err)
				}
				if !run.DryRun || len(run.Steps) != 1 || run.Steps[0].Status != "planned" || len(run.PlannedCommands) != 1 {
					t.Fatalf("dry-run payload wrong: %+v", run)
				}
				if !strings.Contains(run.PlannedCommands[0], "spacepro recipe list") {
					t.Fatalf("planned command wrong: %q", run.PlannedCommands[0])
				}
			}
			if sc.name == "param supplied renders" && gotCalls == 1 {
				want := []string{"recipe", "show", "safe-demo", "--set", "mode=fast"}
				if strings.Join(lastArgv, "|") != strings.Join(want, "|") {
					t.Fatalf("rendered step argv = %+v, want %+v", lastArgv, want)
				}
			}
			if sc.name == "safe runs without confirm" && gotCalls == 1 {
				for _, a := range lastArgv {
					if a == "--confirm" {
						t.Fatalf("safe recipe must not propagate --confirm: %+v", lastArgv)
					}
				}
			}
		})
	}
}

func TestRecipeRunStepFailurePropagatesExitCode(t *testing.T) {
	app, out := newRecipeTestApp(t)
	var calls [][]string
	root := registerTestTree(app, demoFS(t), recordingExecutor(&calls, &sync.Mutex{}, true))
	root.SetArgs([]string{"recipe", "run", "safe-demo", "--json"})
	code := cli.Execute(root, app)
	if code != cli.ExitRuntime {
		t.Fatalf("expected propagated exit 1, got %d: %s", code, out.String())
	}
	env := decodeEnvelope(t, out)
	if env.Error == nil || env.Error.Code != "FAKE_STEP_FAIL" {
		t.Fatalf("expected step error code preserved, got %+v", env.Error)
	}
	var run RunResult
	if err := json.Unmarshal(env.Data, &run); err != nil {
		t.Fatal(err)
	}
	if len(run.Steps) != 1 || run.Steps[0].Status != "failed" || run.Completed {
		t.Fatalf("failed run payload wrong: %+v", run.Steps)
	}
}

func TestRecipeShowResolvesTiers(t *testing.T) {
	app, out := newRecipeTestApp(t)
	root := registerTestTree(app, demoFS(t), nil)
	root.SetArgs([]string{"recipe", "show", "modify-demo", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("show exit %d: %s", code, out.String())
	}
	var r Recipe
	if err := json.Unmarshal(decodeEnvelope(t, out).Data, &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Steps) != 1 || r.Steps[0].ResolvedPath != "recipe list" || r.Steps[0].EffectiveTier != TierModify {
		t.Fatalf("show resolution wrong: %+v", r.Steps)
	}
}

func TestValidateAgainstRootRejectsUnknownAndDowngrade(t *testing.T) {
	app, _ := newRecipeTestApp(t)
	root := cli.NewRootCommand(app)
	RegisterRecipeCommands(root, app)

	unknown := &Recipe{ID: "x", Steps: []Step{{Command: []string{"no-such-command"}, Tier: TierSafe}}}
	if err := unknown.ValidateAgainstRoot(root); err == nil || cli.AsCLIError(err).Detail.Code != "RECIPE_COMMAND_UNKNOWN" {
		t.Fatalf("expected RECIPE_COMMAND_UNKNOWN, got %v", err)
	}

	// recipe run is annotated high_risk; declaring safe is a downgrade.
	downgrade := &Recipe{ID: "x", Steps: []Step{{Command: []string{"recipe", "run", "safe-demo"}, Tier: TierSafe}}}
	if err := downgrade.ValidateAgainstRoot(root); err == nil || cli.AsCLIError(err).Detail.Code != "RECIPE_TIER_MISMATCH" {
		t.Fatalf("expected RECIPE_TIER_MISMATCH, got %v", err)
	}
}

func TestNewCobraExecutorCapturesEnvelope(t *testing.T) {
	build := func(app *cli.App) *cobra.Command {
		root := cli.NewRootCommand(app)
		echo := &cobra.Command{
			Use: "zz-echo",
			RunE: func(cmd *cobra.Command, _ []string) error {
				return app.WriteResult(cmd, nil, map[string]any{"hello": "world"}, nil)
			},
		}
		cli.AnnotateReadOnly(echo)
		root.AddCommand(echo)

		fail := &cobra.Command{
			Use: "zz-fail",
			RunE: func(cmd *cobra.Command, _ []string) error {
				return app.WriteFailedResult(cmd, nil, nil, cli.ValidationError("ZZ_FAIL", "synthetic"), nil)
			},
		}
		cli.AnnotateReadOnly(fail)
		root.AddCommand(fail)
		return root
	}

	exec := NewCobraExecutor(build, cli.NewFakeRunner(), func(string) string { return "" }, "test")

	env, code, err := exec(context.Background(), []string{"zz-echo"})
	if err != nil || code != cli.ExitOK || env == nil || !env.OK || env.Command != "zz-echo" {
		t.Fatalf("echo executor result: env=%+v code=%d err=%v", env, code, err)
	}
	var data map[string]string
	if err := json.Unmarshal(env.Data, &data); err != nil || data["hello"] != "world" {
		t.Fatalf("captured data wrong: %s %v", env.Data, err)
	}

	env, code, err = exec(context.Background(), []string{"zz-fail"})
	if err != nil || code != cli.ExitValidation || env == nil || env.OK || env.Error == nil || env.Error.Code != "ZZ_FAIL" {
		t.Fatalf("fail executor result: env=%+v code=%d err=%v", env, code, err)
	}
}

func TestValidateAgainstRootRejectsGroupsAndNonRunnableSteps(t *testing.T) {
	app, _ := newRecipeTestApp(t)
	root := cli.NewRootCommand(app)
	RegisterRecipeCommands(root, app)

	// A real command group: cli.NewGroupCommand installs GroupRunE but is
	// annotated as a group and only prints help.
	wireless := cli.NewGroupCommand("wireless", "Wireless commands", "")
	root.AddCommand(wireless)
	addReadOnlyStub(wireless, "status")

	// A bare parent with no Run handler and a child is also not a leaf.
	bare := &cobra.Command{Use: "bare-group"}
	bare.AddCommand(&cobra.Command{Use: "leaf", RunE: func(*cobra.Command, []string) error { return nil }})
	root.AddCommand(bare)

	// An AnnotateNoMCP leaf with a real RunE still emits an Envelope and must
	// remain a valid recipe target (e.g. `mcp tools`).
	noMCPLeaf := &cobra.Command{
		Use: "zz-no-mcp-tools",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return app.WriteResult(cmd, nil, map[string]any{"tools": []string{}}, nil)
		},
	}
	cli.AnnotateReadOnly(noMCPLeaf)
	cli.AnnotateNoMCP(noMCPLeaf)
	root.AddCommand(noMCPLeaf)

	groupRecipe := &Recipe{ID: "group-step", Steps: []Step{{Command: []string{"wireless"}, Tier: TierSafe}}}
	err := groupRecipe.ValidateAgainstRoot(root)
	if err == nil || cli.AsCLIError(err).Detail.Code != "RECIPE_STEP_NOT_RUNNABLE" {
		t.Fatalf("group step expected RECIPE_STEP_NOT_RUNNABLE, got %v", err)
	}
	if ce := cli.AsCLIError(err); ce.ExitCode != cli.ExitValidation {
		t.Fatalf("group step expected exit code %d, got %d", cli.ExitValidation, ce.ExitCode)
	}

	bareRecipe := &Recipe{ID: "bare-group-step", Steps: []Step{{Command: []string{"bare-group"}, Tier: TierSafe}}}
	if err := bareRecipe.ValidateAgainstRoot(root); err == nil || cli.AsCLIError(err).Detail.Code != "RECIPE_STEP_NOT_RUNNABLE" {
		t.Fatalf("handler-less parent expected RECIPE_STEP_NOT_RUNNABLE, got %v", err)
	}

	noMCPRecipe := &Recipe{ID: "nomcp-leaf", Steps: []Step{{Command: []string{"zz-no-mcp-tools"}, Tier: TierSafe}}}
	if err := noMCPRecipe.ValidateAgainstRoot(root); err != nil {
		t.Fatalf("AnnotateNoMCP runnable leaf must stay valid: %v", err)
	}
}

func TestRecipeGroupStepRejectedByShowAndDryRun(t *testing.T) {
	fsys := fstest.MapFS{
		"group-demo.yaml": &fstest.MapFile{Data: []byte(`id: group-demo
title: Group target demo
steps:
  - name: Point at a help-only group
    command: ["wireless"]
    tier: safe
`)},
	}

	// `recipe show` validates against the tree and exits 2 with the code.
	app, out := newRecipeTestApp(t)
	root := registerTestTree(app, fsys, nil)
	wireless := cli.NewGroupCommand("wireless", "Wireless commands", "")
	root.AddCommand(wireless)
	addReadOnlyStub(wireless, "status")
	root.SetArgs([]string{"recipe", "show", "group-demo", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitValidation {
		t.Fatalf("show group recipe exit %d, want %d: %s", code, cli.ExitValidation, out.String())
	}
	env := decodeEnvelope(t, out)
	if env.Error == nil || env.Error.Code != "RECIPE_STEP_NOT_RUNNABLE" {
		t.Fatalf("show expected RECIPE_STEP_NOT_RUNNABLE, got %+v; output %s", env.Error, out.String())
	}

	// `recipe run --dry-run` fails the same validation before any executor call.
	var mu sync.Mutex
	var calls [][]string
	app2, out2 := newRecipeTestApp(t)
	root2 := registerTestTree(app2, fsys, recordingExecutor(&calls, &mu, false))
	wireless2 := cli.NewGroupCommand("wireless", "Wireless commands", "")
	root2.AddCommand(wireless2)
	addReadOnlyStub(wireless2, "status")
	root2.SetArgs([]string{"recipe", "run", "group-demo", "--dry-run", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitValidation {
		t.Fatalf("dry-run group recipe exit %d, want %d: %s", code, cli.ExitValidation, out2.String())
	}
	env2 := decodeEnvelope(t, out2)
	if env2.Error == nil || env2.Error.Code != "RECIPE_STEP_NOT_RUNNABLE" {
		t.Fatalf("dry-run expected RECIPE_STEP_NOT_RUNNABLE, got %+v; output %s", env2.Error, out2.String())
	}
	mu.Lock()
	gotCalls := len(calls)
	mu.Unlock()
	if gotCalls != 0 {
		t.Fatalf("validation failure must not execute steps, got %d executor calls", gotCalls)
	}
}

func TestOptionalDeclaredParamWithoutValueIsActionable(t *testing.T) {
	r := &Recipe{ID: "optional-param", Params: []Param{
		{Name: "mode", Description: "optional tag filter"},
	}, Steps: []Step{{Command: []string{"recipe", "list", "--tag", "{{mode}}"}}}}

	// Strict resolution has no required parameters, so it does not seed the
	// optional parameter or fail at the required-parameter gate.
	values, missing, err := ResolveParams(r, nil, true)
	if err != nil {
		t.Fatalf("optional-only recipe should pass required resolution: %v", err)
	}
	if len(missing) != 0 || len(values) != 0 {
		t.Fatalf("unset optional param must not be seeded: values=%v missing=%v", values, missing)
	}

	_, err = RenderRecipeCommand(r, r.Steps[0].Command, values)
	if err == nil {
		t.Fatal("expected RECIPE_PARAM_MISSING for a declared optional without value")
	}
	ce := cli.AsCLIError(err)
	if ce.Detail.Code != "RECIPE_PARAM_MISSING" || ce.ExitCode != cli.ExitValidation {
		t.Fatalf("wrong error: %+v", ce)
	}
	if !strings.Contains(ce.Detail.Message, "declared parameter \"mode\"") {
		t.Fatalf("message should distinguish a declared parameter: %s", ce.Detail.Message)
	}
	if ce.Detail.Remediation == "" || len(ce.Detail.NextCommands) == 0 {
		t.Fatalf("expected remediation and next command, got %+v", ce.Detail)
	}
	if want := "spacepro recipe run optional-param --set mode=<value>"; ce.Detail.NextCommands[0] != want {
		t.Fatalf("next command = %q, want %q", ce.Detail.NextCommands[0], want)
	}

	// A placeholder that names no declared parameter keeps the undefined message.
	_, err = RenderRecipeCommand(r, []string{"recipe", "list", "{{ghost}}"}, values)
	ce = cli.AsCLIError(err)
	if ce == nil || ce.Detail.Code != "RECIPE_PARAM_MISSING" ||
		!strings.Contains(ce.Detail.Message, `undefined parameter "ghost"`) {
		t.Fatalf("expected undefined-parameter error, got %v", err)
	}

	// Supplying the optional value renders the command normally.
	values2, _, err := ResolveParams(r, []string{"mode=fast"}, true)
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := RenderRecipeCommand(r, r.Steps[0].Command, values2)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(rendered, "|") != "recipe|list|--tag|fast" {
		t.Fatalf("rendered argv mismatch: %+v", rendered)
	}

	// End-to-end `recipe run` returns exit 2 with the enhanced envelope.
	fsys := fstest.MapFS{
		"opt-demo.yaml": &fstest.MapFile{Data: []byte(`id: opt-demo
title: Optional param demo
params:
  - name: mode
    description: optional tag filter
steps:
  - name: List recipes by tag
    command: ["recipe", "list", "--tag", "{{mode}}"]
    tier: safe
`)},
	}
	var mu sync.Mutex
	var calls [][]string
	app, out := newRecipeTestApp(t)
	root := registerTestTree(app, fsys, recordingExecutor(&calls, &mu, false))
	root.SetArgs([]string{"recipe", "run", "opt-demo", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitValidation {
		t.Fatalf("optional param run exit %d, want %d: %s", code, cli.ExitValidation, out.String())
	}
	env := decodeEnvelope(t, out)
	if env.Error == nil || env.Error.Code != "RECIPE_PARAM_MISSING" || env.Error.Remediation == "" {
		t.Fatalf("expected enhanced RECIPE_PARAM_MISSING envelope, got %+v; output %s", env.Error, out.String())
	}
	mu.Lock()
	gotCalls := len(calls)
	mu.Unlock()
	if gotCalls != 0 {
		t.Fatalf("render failure must not execute steps, got %d calls", gotCalls)
	}
}

// newRecursiveRecipeTree builds a minimal Cobra tree whose recipe hooks use the
// same MapFS and a self-referential RootBuilder, mirroring production wiring
// (cmd/spacepro builds recipe with BuildRoot: buildRoot).
func newRecursiveRecipeTree(t *testing.T, fsys fstest.MapFS) (*cli.App, *bytes.Buffer, *cobra.Command) {
	t.Helper()
	app, out := newRecipeTestApp(t)
	var build RootBuilder
	build = func(child *cli.App) *cobra.Command {
		root := cli.NewRootCommand(child)
		hooks := Hooks{RecipeFS: fsys, BuildRoot: build}
		RegisterRecipeCommandsWithHooks(root, child, hooks)
		return root
	}
	return app, out, build(app)
}

// executeWithTimeout runs cli.Execute in a goroutine so a recursion-guard
// regression fails the test instead of hanging the suite.
func executeWithTimeout(t *testing.T, root *cobra.Command, app *cli.App, timeout time.Duration) int {
	t.Helper()
	done := make(chan int, 1)
	go func() {
		done <- cli.Execute(root, app)
	}()
	select {
	case code := <-done:
		return code
	case <-time.After(timeout):
		t.Fatalf("command did not finish within %s (possible recipe recursion blow-up)", timeout)
		return -1
	}
}

func TestRecipeRunCycleDetectedWithRealExecutor(t *testing.T) {
	fsys := fstest.MapFS{
		"cycle-self.yaml": &fstest.MapFile{Data: []byte(`id: cycle-self
title: Self cycle
steps:
  - name: Re-enter the same recipe
    command: ["recipe", "run", "cycle-self"]
    tier: high_risk
`)},
		"cycle-a.yaml": &fstest.MapFile{Data: []byte(`id: cycle-a
title: Cycle A
steps:
  - name: Invoke B
    command: ["recipe", "run", "cycle-b"]
    tier: high_risk
`)},
		"cycle-b.yaml": &fstest.MapFile{Data: []byte(`id: cycle-b
title: Cycle B
steps:
  - name: Invoke A
    command: ["recipe", "run", "cycle-a"]
    tier: high_risk
`)},
	}

	for _, tc := range []struct {
		id   string
		want string
	}{
		{id: "cycle-self", want: "RECIPE_CYCLE"},
		{id: "cycle-a", want: "RECIPE_CYCLE"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			app, out, root := newRecursiveRecipeTree(t, fsys)
			root.SetArgs([]string{"recipe", "run", tc.id, "--confirm", "--json"})
			code := executeWithTimeout(t, root, app, 15*time.Second)
			if code != cli.ExitValidation {
				t.Fatalf("cycle run exit %d, want %d: %s", code, cli.ExitValidation, out.String())
			}
			env := decodeEnvelope(t, out)
			if env.Error == nil || env.Error.Code != tc.want {
				t.Fatalf("expected %s envelope, got %+v; output %s", tc.want, env.Error, out.String())
			}
			if env.Error.Remediation == "" {
				t.Fatalf("cycle error should carry remediation: %+v", env.Error)
			}
		})
	}
}

func TestRecipeRunDepthCapBounded(t *testing.T) {
	fsys := fstest.MapFS{}
	chain := maxRecipeNestingDepth + 2
	for i := 0; i < chain; i++ {
		var body string
		if i < chain-1 {
			body = fmt.Sprintf(`id: depth-%d
title: Depth %d
steps:
  - name: Invoke next depth
    command: ["recipe", "run", "depth-%d"]
    tier: high_risk
`, i, i, i+1)
		} else {
			body = fmt.Sprintf(`id: depth-%d
title: Depth %d
steps:
  - name: Terminal read-only step
    command: ["recipe", "list"]
    tier: safe
`, i, i)
		}
		fsys[fmt.Sprintf("depth-%d.yaml", i)] = &fstest.MapFile{Data: []byte(body)}
	}

	app, out, root := newRecursiveRecipeTree(t, fsys)
	root.SetArgs([]string{"recipe", "run", "depth-0", "--confirm", "--json"})
	code := executeWithTimeout(t, root, app, 30*time.Second)
	if code != cli.ExitValidation {
		t.Fatalf("depth chain exit %d, want %d: %s", code, cli.ExitValidation, out.String())
	}
	env := decodeEnvelope(t, out)
	if env.Error == nil || env.Error.Code != "RECIPE_DEPTH_EXCEEDED" {
		t.Fatalf("expected RECIPE_DEPTH_EXCEEDED, got %+v; output %s", env.Error, out.String())
	}
}

func TestRunResultHumanBadgeLabels(t *testing.T) {
	completed := &RunResult{
		DryRun:    false,
		Completed: true,
		Steps: []StepResult{
			{Index: 1, Name: "ok step", Status: "ok", EffectiveTier: TierSafe, CommandLine: "spacepro recipe list"},
			{Index: 2, Name: "failed step", Status: "failed", EffectiveTier: TierSafe, CommandLine: "spacepro recipe run x"},
		},
	}
	var out bytes.Buffer
	completed.RenderHuman(&out, false)
	human := out.String()
	if !strings.Contains(human, "[OK]") || !strings.Contains(human, "[FAILED]") {
		t.Fatalf("expected [OK] and [FAILED] badges, got: %s", human)
	}
	if strings.Contains(human, "[FAIL]") {
		t.Fatalf("failed status must render as [FAILED], not [FAIL]: %s", human)
	}

	plan := &RunResult{
		DryRun: true,
		Title:  "Plan",
		Steps: []StepResult{{
			Index: 1, Name: "planned step", Status: "planned", EffectiveTier: TierSafe,
			Command: []string{"recipe", "list"},
		}},
	}
	var planOut bytes.Buffer
	plan.RenderHuman(&planOut, false)
	if !strings.Contains(planOut.String(), "[PLAN]") {
		t.Fatalf("expected [PLAN] badge, got: %s", planOut.String())
	}
}
