package media

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

type cliEnvelope struct {
	OK      bool             `json:"ok"`
	Command string           `json:"command"`
	Error   *cli.ErrorDetail `json:"error"`
	Data    json.RawMessage  `json:"data"`
}

func runMediaCLI(t *testing.T, runner cli.CommandRunner, hooks MediaHooks, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      runner,
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     "test",
	}
	root := cli.NewRootCommand(app)
	RegisterMediaCommandsWithHooks(root, app, hooks)
	root.SetArgs(args)
	code := cli.Execute(root, app)
	return code, stdout.String(), stderr.String()
}

func parseCLIEnvelope(t *testing.T, out string) cliEnvelope {
	t.Helper()
	var env cliEnvelope
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &env); err != nil {
		t.Fatalf("parse envelope: %v\nstdout=%s", err, out)
	}
	return env
}

func decodeData[T any](t *testing.T, env cliEnvelope) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(env.Data, &v); err != nil {
		t.Fatalf("decode data: %v\nraw=%s", err, string(env.Data))
	}
	return v
}

func TestCLIGateManifestLifecycle(t *testing.T) {
	dir := t.TempDir()
	png := dir + "/evidence.png"
	mp := dir + "/media-manifest.json"
	writePNG(t, png, 64, 48, "gradient")
	runner := stubToolRunner()

	// hash-register with --confirm -> exit 0, saved + verified.
	code, out, errOut := runMediaCLI(t, runner, MediaHooks{},
		"media", "hash-register", png, "--manifest", mp,
		"--reviewer", "ci-bot", "--purpose", "cli-test", "--confirm", "--json")
	if code != cli.ExitOK {
		t.Fatalf("hash-register exit=%d stderr=%s out=%s", code, errOut, out)
	}
	env := parseCLIEnvelope(t, out)
	if !env.OK {
		t.Fatalf("hash-register envelope not ok: %+v", env.Error)
	}
	reg := decodeData[HashRegisterReport](t, env)
	if !reg.Saved || !reg.Verified || reg.Entries != 1 || len(reg.Registered) != 1 {
		t.Fatalf("register report wrong: %+v", reg)
	}

	// gate on registered file -> exit 0, status registered.
	code, out, errOut = runMediaCLI(t, runner, MediaHooks{},
		"media", "gate", png, "--manifest", mp, "--json")
	if code != cli.ExitOK {
		t.Fatalf("registered gate exit=%d stderr=%s out=%s", code, errOut, out)
	}
	env = parseCLIEnvelope(t, out)
	gate := decodeData[GateReport](t, env)
	if !gate.Gate.Passed || gate.Files[0].ManifestStatus != ManifestRegistered {
		t.Fatalf("registered gate wrong: passed=%t status=%s", gate.Gate.Passed, gate.Files[0].ManifestStatus)
	}

	// Mutate one byte at the same path -> changed -> exit 1 with report data.
	af, err := openFileAppend(png)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := af.WriteString("Z"); err != nil {
		t.Fatal(err)
	}
	af.Close()
	code, out, errOut = runMediaCLI(t, runner, MediaHooks{},
		"media", "gate", png, "--manifest", mp, "--json")
	if code != 1 {
		t.Fatalf("changed gate exit=%d, want 1; stderr=%s", code, errOut)
	}
	env = parseCLIEnvelope(t, out)
	if env.OK || env.Error == nil || env.Error.Code != "MEDIA_GATE_BLOCKING" {
		t.Fatalf("changed envelope wrong: ok=%v error=%+v", env.OK, env.Error)
	}
	gate = decodeData[GateReport](t, env)
	if gate.Files[0].ManifestStatus != ManifestChanged || gate.Summary.Changed != 1 {
		t.Fatalf("changed report wrong: status=%s summary=%+v", gate.Files[0].ManifestStatus, gate.Summary)
	}
}

func TestCLIGateCIUnregisteredAndPair(t *testing.T) {
	dir := t.TempDir()
	newPNG := dir + "/new.png"
	writePNG(t, newPNG, 48, 48, "gradient")
	runner := stubToolRunner()

	code, out, _ := runMediaCLI(t, runner, MediaHooks{},
		"media", "gate", newPNG, "--ci", "--manifest", dir+"/m.json", "--json")
	if code != 1 {
		t.Fatalf("CI unregistered exit=%d want 1", code)
	}
	env := parseCLIEnvelope(t, out)
	if env.Error == nil || env.Error.Code != "MEDIA_GATE_BLOCKING" {
		t.Fatalf("CI envelope error = %+v", env.Error)
	}
	gate := decodeData[GateReport](t, env)
	if gate.Summary.Unregistered != 1 {
		t.Fatalf("unregistered summary = %+v", gate.Summary)
	}

	before := dir + "/shot-before.png"
	after := dir + "/shot-after.png"
	writePNG(t, before, 48, 48, "gradient")
	copyFile(t, before, after)
	code, out, _ = runMediaCLI(t, runner, MediaHooks{},
		"media", "gate", before, after, "--json")
	if code != 1 {
		t.Fatalf("pair gate exit=%d want 1", code)
	}
	env = parseCLIEnvelope(t, out)
	gate = decodeData[GateReport](t, env)
	if gate.Summary.Pairs != 1 {
		t.Fatalf("pair summary = %+v", gate.Summary)
	}
	for _, f := range gate.Files {
		if f.ManifestStatus != ManifestIdenticalPair {
			t.Fatalf("pair status %s = %q", f.Path, f.ManifestStatus)
		}
	}
}

func TestCLIHashRegisterConfirmAndArgs(t *testing.T) {
	dir := t.TempDir()
	png := dir + "/a.png"
	writePNG(t, png, 16, 16, "gradient")
	runner := stubToolRunner()

	// Non-interactive without --confirm -> exit 4.
	code, out, _ := runMediaCLI(t, runner, MediaHooks{},
		"media", "hash-register", png, "--manifest", dir+"/m.json",
		"--reviewer", "bot", "--json")
	if code != cli.ExitAuthOrConfirm {
		t.Fatalf("confirm exit=%d want 4", code)
	}
	env := parseCLIEnvelope(t, out)
	if env.Error == nil || env.Error.Code != "CONFIRMATION_REQUIRED" {
		t.Fatalf("confirm envelope = %+v", env.Error)
	}

	// gate with no files -> exit 2 usage.
	code, out, _ = runMediaCLI(t, runner, MediaHooks{}, "media", "gate", "--json")
	if code != cli.ExitValidation {
		t.Fatalf("no-args gate exit=%d want 2", code)
	}
	env = parseCLIEnvelope(t, out)
	if env.Error == nil || env.Error.Code != "INVALID_USAGE" {
		t.Fatalf("usage envelope = %+v", env.Error)
	}

	// Unknown media subcommand -> exit 2 via group RunE.
	code, _, _ = runMediaCLI(t, runner, MediaHooks{}, "media", "frobnicate")
	if code != cli.ExitValidation {
		t.Fatalf("unknown subcommand exit=%d want 2", code)
	}
}

func TestCLIProbeFakePNGExit3(t *testing.T) {
	code, out, _ := runMediaCLI(t, cli.NewFakeRunner(), MediaHooks{},
		"media", "probe", "testdata/fake.png", "--json")
	if code != 3 {
		t.Fatalf("probe fake.png exit=%d want 3", code)
	}
	env := parseCLIEnvelope(t, out)
	if env.Error == nil || env.Error.Code != "MEDIA_UNDECODABLE" {
		t.Fatalf("probe error envelope = %+v", env.Error)
	}
	rep := decodeData[ProbeReport](t, env)
	if rep.MediaType != MediaTypeUnknown || rep.Decodable {
		t.Fatalf("probe report = %+v", rep)
	}
}

func TestCLIContactSheetAndIcon(t *testing.T) {
	dir := t.TempDir()
	a := dir + "/a.png"
	b := dir + "/b.png"
	writePNG(t, a, 120, 90, "gradient")
	writePNG(t, b, 120, 90, "red")
	sheet := dir + "/sheet.png"
	runner := stubToolRunner()

	code, out, errOut := runMediaCLI(t, runner, MediaHooks{},
		"media", "contact-sheet", a, b, "--out", sheet, "--cols", "2", "--json")
	if code != 0 {
		t.Fatalf("contact-sheet exit=%d stderr=%s", code, errOut)
	}
	env := parseCLIEnvelope(t, out)
	cs := decodeData[ContactSheetReport](t, env)
	if cs.Cols != 2 || len(cs.Tiles) != 2 {
		t.Fatalf("sheet report = %+v", cs)
	}
	if _, err := os.Stat(sheet); err != nil {
		t.Fatalf("sheet file missing: %v", err)
	}

	// Icon provenance identical copy -> match exit 0.
	copyIcon := dir + "/icon-copy.png"
	copyFile(t, a, copyIcon)
	code, out, _ = runMediaCLI(t, runner, MediaHooks{},
		"media", "icon-provenance", "--source", a, "--generated", copyIcon,
		"--threshold", "8", "--json")
	if code != 0 {
		t.Fatalf("icon match exit=%d out=%s", code, out)
	}
	env = parseCLIEnvelope(t, out)
	icon := decodeData[IconProvenanceReport](t, env)
	if !icon.Passed || icon.Results[0].HammingDist != 0 {
		t.Fatalf("icon report = %+v", icon)
	}

	// Different icons -> mismatch exit 1.
	code, out, _ = runMediaCLI(t, runner, MediaHooks{},
		"media", "icon-provenance", "--source", a, "--generated", b,
		"--threshold", "8", "--json")
	if code != 1 {
		t.Fatalf("icon mismatch exit=%d want 1", code)
	}
	env = parseCLIEnvelope(t, out)
	if env.Error == nil || env.Error.Code != "ICON_PROVENANCE_MISMATCH" {
		t.Fatalf("icon mismatch envelope = %+v", env.Error)
	}
}

func TestCLIOCRFakeHookAndUnavailable(t *testing.T) {
	dir := t.TempDir()
	img := dir + "/label.png"
	writePNG(t, img, 100, 50, "gradient")
	rawEmail := "qa-test@example.com"
	fake := &fakeOCR{
		avail: true,
		blocks: []OCRBlock{{
			Text:       rawEmail,
			Confidence: 0.99,
			BBox:       BBox{X: 0.1, Y: 0.1, Width: 0.5, Height: 0.1},
			Image:      img,
		}},
	}
	hooks := MediaHooks{NewOCR: func(ToolRunner) OCRProvider { return fake }}

	code, out, _ := runMediaCLI(t, stubToolRunner(), hooks,
		"media", "ocr", img, "--json")
	if code != 1 {
		t.Fatalf("ocr blocking exit=%d want 1; out=%s", code, out)
	}
	env := parseCLIEnvelope(t, out)
	if env.Error == nil || env.Error.Code != "MEDIA_OCR_BLOCKING" {
		t.Fatalf("ocr envelope = %+v", env.Error)
	}
	rep := decodeData[OCRReport](t, env)
	if len(rep.Hits) != 1 || rep.Hits[0].Kind != OCRKindPII {
		t.Fatalf("ocr report = %+v", rep)
	}
	if strings.Contains(out, rawEmail) {
		t.Fatalf("raw OCR text leaked into CLI stdout: %s", out)
	}

	// Production Swift provider with no swift binary -> exit 3.
	code, out, _ = runMediaCLI(t, cli.NewFakeRunner(), MediaHooks{},
		"media", "ocr", img, "--json")
	if code != 3 {
		t.Fatalf("ocr unavailable exit=%d want 3", code)
	}
	env = parseCLIEnvelope(t, out)
	if env.Error == nil || env.Error.Code != "OCR_ENGINE_UNAVAILABLE" {
		t.Fatalf("ocr unavailable envelope = %+v", env.Error)
	}
}

func TestCLIFramesRealVideo(t *testing.T) {
	dir := t.TempDir()
	fx := makeVideoFixtures(t, dir)

	code, out, errOut := runMediaCLI(t, cli.OSRunner{}, MediaHooks{},
		"media", "frames", fx.Testsrc, "--json")
	if code != 0 {
		t.Fatalf("frames testsrc exit=%d stderr=%s", code, errOut)
	}
	env := parseCLIEnvelope(t, out)
	fr := decodeData[FramesReport](t, env)
	if fr.SampleFrames < 2 || fr.MeanFrameDelta <= 0 {
		t.Fatalf("frames report wrong: %+v", fr)
	}

	code, out, _ = runMediaCLI(t, cli.OSRunner{}, MediaHooks{},
		"media", "frames", fx.Freeze, "--freeze-min-sec", "0.5", "--json")
	if code != 0 {
		t.Fatalf("frames freeze exit=%d", code)
	}
	env = parseCLIEnvelope(t, out)
	fr = decodeData[FramesReport](t, env)
	if len(fr.FreezeSegments) == 0 {
		t.Fatalf("frames freeze report has no segments: %+v", fr)
	}
}

func TestCLIMediaHelpListsSubcommands(t *testing.T) {
	code, out, _ := runMediaCLI(t, stubToolRunner(), MediaHooks{}, "media", "--help")
	if code != 0 {
		t.Fatalf("media --help exit=%d", code)
	}
	for _, want := range []string{"gate", "hash-register", "probe", "frames", "ocr", "contact-sheet", "icon-provenance"} {
		if !strings.Contains(out, want) {
			t.Fatalf("media help missing %q:\n%s", want, out)
		}
	}
}

// Ensure the cobra command tree built by the package registers all seven leaves.
func TestMediaCommandTreeShape(t *testing.T) {
	var stdout bytes.Buffer
	app := &cli.App{
		Runner:      stubToolRunner(),
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &bytes.Buffer{},
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
	}
	root := cli.NewRootCommand(app)
	RegisterMediaCommands(root, app)
	media, _, err := root.Find([]string{"media"})
	if err != nil || media == nil {
		t.Fatalf("find media group: %v", err)
	}
	names := map[string]bool{}
	for _, c := range media.Commands() {
		names[c.Name()] = true
		if !cli.IsMCPExposed(c) {
			t.Errorf("subcommand %s should be MCP-exposed", c.Name())
		}
	}
	for _, want := range []string{"gate", "hash-register", "probe", "frames", "ocr", "contact-sheet", "icon-provenance"} {
		if !names[want] {
			t.Errorf("missing media subcommand %s", want)
		}
	}
	hashCmd, _, _ := root.Find([]string{"media", "hash-register"})
	if !cli.RequiresConfirm(hashCmd) || !cli.IsMutating(hashCmd) {
		t.Fatal("hash-register must be annotated mutating + confirm-required")
	}
}
