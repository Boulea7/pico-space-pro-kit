package docs

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

type docsEnvelope struct {
	OK      bool             `json:"ok"`
	Command string           `json:"command"`
	Data    CheckLinksResult `json:"data"`
	Error   *cli.ErrorDetail `json:"error"`
}

func newDocsTestApp() (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      cli.NewFakeRunner(),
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

func runDocsCmd(t *testing.T, argv ...string) (int, docsEnvelope, string) {
	t.Helper()
	app, out, errOut := newDocsTestApp()
	root := cli.NewRootCommand(app)
	RegisterDocsCommands(root, app)
	root.SetArgs(argv)
	code := cli.Execute(root, app)
	var env docsEnvelope
	raw := out.Bytes()
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Fatalf("invalid envelope JSON %q: %v (stderr: %s)", string(raw), err, errOut.String())
		}
	}
	return code, env, errOut.String()
}

func writeDocsFixture(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSlugifyAnchorGitHubStyle(t *testing.T) {
	cases := map[string]string{
		"Intro": "intro",
		"4. Android 16 AVF / `Gunyah` 虚拟化边界与无 Root Linux 方案（实测）": "4-android-16-avf--gunyah-虚拟化边界与无-root-linux-方案实测",
		"2.1 `UsbFfs` Reverse 覆盖 Bug（拔掉 USB 线后所有反向隧道瞬间蒸发）":       "21-usbffs-reverse-覆盖-bug拔掉-usb-线后所有反向隧道瞬间蒸发",
		"Hello   World": "hello---world",
		"已 经 支 持":       "已-经-支-持",
	}
	for in, want := range cases {
		if got := SlugifyAnchor(in); got != want {
			t.Errorf("SlugifyAnchor(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCheckLinksCleanFixture(t *testing.T) {
	dir := t.TempDir()
	writeDocsFixture(t, dir, map[string]string{
		"README.md": "# Gallery Docs\n\nSee [guide](docs/guide.md) and [中文页面](<docs/中文 页面.md>).\n\n" +
			"Same file [intro](#intro).\n\n## Intro\n\nStart.\n",
		"docs/guide.md": "# Guide\n\nBack to [README](../README.md#gallery-docs).\n\n" +
			"Angle destination [spaced](<../assets/my image.png>).\n\n" +
			"Code span `[not a link](x.md)` and fence:\n\n```markdown\n[fake](missing-in-fence.md)\n```\n",
		"docs/中文 页面.md":       "# 中文 页面\n\n![shot](../assets/shot.png)\n",
		"assets/my image.png": "PNG",
		"assets/shot.png":     "PNG",
	})

	code, env, stderr := runDocsCmd(t, "docs", "check-links", dir, "--root", dir, "--json")
	if code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stderr)
	}
	if !env.OK {
		t.Fatalf("expected ok envelope: %+v", env.Error)
	}
	r := env.Data
	if r.FilesChecked != 3 {
		t.Errorf("FilesChecked = %d, want 3", r.FilesChecked)
	}
	if len(r.Broken) != 0 {
		t.Errorf("unexpected broken links: %+v", r.Broken)
	}
	if len(r.MissingAnchors) != 0 {
		t.Errorf("unexpected missing anchors: %+v", r.MissingAnchors)
	}
	if len(r.FenceIssues) != 0 {
		t.Errorf("unexpected fence issues: %+v", r.FenceIssues)
	}
	if r.LinksChecked < 6 {
		t.Errorf("LinksChecked = %d, want at least 6 (real links only)", r.LinksChecked)
	}
	if r.AnchorsChecked != 2 {
		t.Errorf("AnchorsChecked = %d, want 2 (same-file intro + README gallery-docs)", r.AnchorsChecked)
	}
}

func TestCheckLinksBrokenFixtureReportsAllKinds(t *testing.T) {
	dir := t.TempDir()
	writeDocsFixture(t, dir, map[string]string{
		"bad.md": "# Broken\n\n[good](good.md)\n[missing](nope.md)\n" +
			"[bad anchor](bad.md#no-such-heading)\n[ok anchor](#intro)\n\n## Intro\n\n" +
			"Fence:\n\n```bash\necho open\n",
		"good.md": "# Good\n",
	})

	code, env, _ := runDocsCmd(t, "docs", "check-links", dir, "--root", dir, "--json")
	if code != cli.ExitValidation {
		t.Fatalf("expected exit %d, got %d", cli.ExitValidation, code)
	}
	if env.OK || env.Error == nil || env.Error.Code != "MARKDOWN_LINKS_BROKEN" {
		t.Fatalf("expected MARKDOWN_LINKS_BROKEN envelope, got ok=%v err=%+v", env.OK, env.Error)
	}
	r := env.Data
	if len(r.Broken) != 1 || r.Broken[0].Target != "nope.md" || r.Broken[0].Line != 4 {
		t.Errorf("broken links mismatch: %+v", r.Broken)
	}
	if len(r.MissingAnchors) != 1 || r.MissingAnchors[0].Target != "bad.md#no-such-heading" {
		t.Errorf("missing anchors mismatch: %+v", r.MissingAnchors)
	}
	if len(r.FenceIssues) != 1 || r.FenceIssues[0].Line != 12 {
		t.Errorf("fence issues mismatch: %+v", r.FenceIssues)
	}
}

func TestCheckLinksDisableAnchorChecks(t *testing.T) {
	dir := t.TempDir()
	writeDocsFixture(t, dir, map[string]string{
		"only-anchor.md": "# Title\n\n[bad](#does-not-exist)\n",
	})
	// Default: anchor failure -> exit 2.
	if code, env, _ := runDocsCmd(t, "docs", "check-links", dir, "--root", dir, "--json"); code != cli.ExitValidation || env.OK {
		t.Fatalf("default anchor check should fail: code=%d env=%+v", code, env.Error)
	}
	// --check-anchors=false: only the anchor existed as a link and it is skipped.
	code, env, stderr := runDocsCmd(t, "docs", "check-links", dir, "--root", dir, "--check-anchors=false", "--json")
	if code != cli.ExitOK {
		t.Fatalf("anchor-disabled run should pass, code=%d stderr=%s err=%+v", code, stderr, env.Error)
	}
	if env.Data.AnchorsChecked != 0 || len(env.Data.MissingAnchors) != 0 {
		t.Fatalf("anchors should not be checked: %+v", env.Data)
	}
}

func TestCheckLinksMissingPathIsValidation(t *testing.T) {
	code, _, _ := runDocsCmd(t, "docs", "check-links", filepath.Join(t.TempDir(), "absent.md"), "--json")
	if code != cli.ExitValidation {
		t.Fatalf("missing path should map to exit 2, got %d", code)
	}
}

func TestResolveMarkdownTargetsDefaults(t *testing.T) {
	root := t.TempDir()
	writeDocsFixture(t, root, map[string]string{
		"README.md":                "# R\n",
		"docs/one.md":              "# 1\n",
		"docs/sub/two.md":          "# 2\n", // docs glob is non-recursive (CI parity)
		"skills/spacepro/SKILL.md": "# S\n",
		"skills/other/SKILL.md":    "# O\n",
	})
	files, err := resolveMarkdownTargets(nil, root)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(files, "\n")
	for _, want := range []string{"README.md", filepath.Join("docs", "one.md"), filepath.Join("skills", "spacepro", "SKILL.md"), filepath.Join("skills", "other", "SKILL.md")} {
		if !strings.Contains(joined, want) {
			t.Errorf("default targets missing %s in %v", want, files)
		}
	}
	if strings.Contains(joined, filepath.Join("docs", "sub", "two.md")) {
		t.Errorf("docs/*.md must stay non-recursive to match CI: %v", files)
	}
}

func TestCheckLinksLineAnchorIssueUsesLinkSourceLine(t *testing.T) {
	dir := t.TempDir()
	writeDocsFixture(t, dir, map[string]string{
		"target.md": "# Target\n\nBody line two.\nBody line three.\n",
		"linker.md": "# Linker\n\n[bad anchor](target.md#L999)\n",
	})
	code, env, stderr := runDocsCmd(t, "docs", "check-links", dir, "--root", dir, "--json")
	if code != cli.ExitValidation {
		t.Fatalf("expected exit %d, got %d stderr=%s", cli.ExitValidation, code, stderr)
	}
	if env.Error == nil || env.Error.Code != "MARKDOWN_LINKS_BROKEN" {
		t.Fatalf("expected MARKDOWN_LINKS_BROKEN envelope, got %+v", env.Error)
	}
	if len(env.Data.MissingAnchors) != 1 {
		t.Fatalf("expected exactly 1 missing anchor, got %+v", env.Data.MissingAnchors)
	}
	got := env.Data.MissingAnchors[0]
	// The link itself is on line 3 of linker.md; 999 is the out-of-range
	// anchor target line and must not be reported as the issue location.
	if got.Line != 3 {
		t.Errorf("MissingAnchors[0].Line = %d, want 3 (link source line in linker.md)", got.Line)
	}
	if got.Target != "target.md#L999" {
		t.Errorf("Target = %q, want target.md#L999", got.Target)
	}
	if env.Data.FenceIssues == nil {
		t.Error("fence_issues must serialize as an empty array, not be omitted")
	}
}

func TestCheckLinksResultArraysAlwaysSerialized(t *testing.T) {
	dir := t.TempDir()
	writeDocsFixture(t, dir, map[string]string{
		"a.md": "# A\n\nSee [intro](#a) below.\n\n## A\n\nBody.\n",
	})
	app, out, _ := newDocsTestApp()
	root := cli.NewRootCommand(app)
	RegisterDocsCommands(root, app)
	root.SetArgs([]string{"docs", "check-links", dir, "--root", dir, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d", code)
	}
	raw := out.String()
	for _, key := range []string{`"broken": []`, `"missing_anchors": []`, `"fence_issues": []`} {
		if !strings.Contains(raw, key) {
			t.Errorf("success envelope must contain stable array key %s; raw=%s", key, raw)
		}
	}
}

func TestCheckLinksHumanRender(t *testing.T) {
	dir := t.TempDir()
	writeDocsFixture(t, dir, map[string]string{"a.md": "# A\n\n[x](missing.md)\n"})
	app, out, _ := newDocsTestApp()
	root := cli.NewRootCommand(app)
	RegisterDocsCommands(root, app)
	root.SetArgs([]string{"docs", "check-links", dir, "--root", dir})
	code := cli.Execute(root, app)
	if code != cli.ExitValidation {
		t.Fatalf("expected exit 2, got %d", code)
	}
	human := out.String()
	if !strings.Contains(human, "Markdown Link & Fence Check") || !strings.Contains(human, "BROKEN") {
		t.Fatalf("human output should render header and report table, got: %s", human)
	}
}
