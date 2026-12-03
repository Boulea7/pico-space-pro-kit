package docssearch

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

type memorySource struct{ files []DocFile }

func (m memorySource) MarkdownFiles() ([]DocFile, error) { return m.files, nil }

func testApp() (*cli.App, *bytes.Buffer) {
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

func sampleSource() Source {
	return memorySource{files: []DocFile{
		{Path: "docs/alpha.md", Content: []byte(`# Alpha Guide

Intro line about wireless.

## Wireless Status

The wireless status command reports MLO rates.
Another line mentioning wireless and status together.

### Deep Section

A unique term zephyrion appears here.
`)},
		{Path: "docs/beta.md", Content: []byte("# Beta\n\nUnrelated content.\n")},
		{Path: "skills/spacepro/SKILL.md", Content: []byte(`---
name: spacepro
---

# Skill Reference

Use the recipe command for repeatable workflows.
`)},
	}}
}

func TestSearchRankingTitlesAndLimit(t *testing.T) {
	res, err := Search(sampleSource(), "wireless status", Options{Limit: 10, Scope: ScopeAll})
	if err != nil {
		t.Fatal(err)
	}
	if res.TotalMatches != 3 {
		t.Fatalf("expected 3 matching lines, got %d: %+v", res.TotalMatches, res.Hits)
	}
	if res.ScannedFiles != 3 || res.MatchedFiles != 1 {
		t.Fatalf("scan counts wrong: %+v", res)
	}
	// The heading line "## Wireless Status" carries phrase + heading bonus and ranks first.
	first := res.Hits[0]
	if first.Path != "docs/alpha.md" || first.Line != 5 {
		t.Fatalf("unexpected top hit: %+v", first)
	}
	if !strings.Contains(first.TitlePath, "Alpha Guide") || !strings.Contains(first.TitlePath, "Wireless Status") {
		t.Fatalf("title path missing heading chain: %q", first.TitlePath)
	}
	if first.Snippet == "" || first.Score <= 0 {
		t.Fatalf("snippet/score missing: %+v", first)
	}

	limited, err := Search(sampleSource(), "wireless", Options{Limit: 1, Scope: ScopeAll})
	if err != nil {
		t.Fatal(err)
	}
	if len(limited.Hits) != 1 || limited.Limit != 1 {
		t.Fatalf("limit not applied: %+v", limited.Hits)
	}
}

func TestSearchScopeFilter(t *testing.T) {
	docsOnly, err := Search(sampleSource(), "recipe", Options{Limit: 10, Scope: ScopeDocs})
	if err != nil {
		t.Fatal(err)
	}
	if docsOnly.TotalMatches != 0 || docsOnly.Hits == nil || len(docsOnly.Hits) != 0 {
		t.Fatalf("docs scope should exclude skills hit: %+v", docsOnly)
	}
	skillsOnly, err := Search(sampleSource(), "recipe", Options{Limit: 10, Scope: ScopeSkills})
	if err != nil {
		t.Fatal(err)
	}
	if skillsOnly.TotalMatches != 1 || skillsOnly.Hits[0].Path != "skills/spacepro/SKILL.md" {
		t.Fatalf("skills scope mismatch: %+v", skillsOnly)
	}
}

func TestSearchValidationAndEmptyResult(t *testing.T) {
	if _, err := Search(sampleSource(), "   ", Options{Limit: 10}); err == nil {
		t.Fatal("empty query must error")
	} else if ce := cli.AsCLIError(err); ce.ExitCode != cli.ExitValidation || ce.Detail.Code != "DOCS_QUERY_EMPTY" {
		t.Fatalf("unexpected empty-query error: %+v", ce)
	}
	if _, err := Search(sampleSource(), "x", Options{Limit: 10, Scope: "nope"}); err == nil {
		t.Fatal("bad scope must error")
	} else if ce := cli.AsCLIError(err); ce.Detail.Code != "DOCS_SCOPE_INVALID" {
		t.Fatalf("unexpected scope error: %+v", ce)
	}
	if _, err := Search(sampleSource(), "x", Options{Limit: 0}); err == nil {
		t.Fatal("limit 0 must error")
	}
	res, err := Search(sampleSource(), "definitely-absent-term-zzz", Options{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if res.Hits == nil || len(res.Hits) != 0 || res.TotalMatches != 0 {
		t.Fatalf("zero hits must be an empty non-nil slice: %+v", res.Hits)
	}
}

func TestSearchSkipsFencedCommentHeadings(t *testing.T) {
	src := memorySource{files: []DocFile{{Path: "docs/code.md", Content: []byte("# Real Title\n\n```bash\n# fake heading inside fence\nspacepro doctor\n```\n\nspacepro doctor again\n")}}}
	res, err := Search(src, "doctor", Options{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range res.Hits {
		if strings.Contains(h.TitlePath, "fake heading") {
			t.Fatalf("fenced comment leaked into title path: %+v", h)
		}
	}
}

func TestDocsSearchCommandJSONAndErrors(t *testing.T) {
	app, out := testApp()
	root := cli.NewRootCommand(app)
	RegisterDocsCommandsWithHooks(root, app, Hooks{Source: sampleSource()})

	root.SetArgs([]string{"docs", "search", "zephyrion", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("search exit %d: %s", code, out.String())
	}
	var env struct {
		OK   bool   `json:"ok"`
		Data Result `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || len(env.Data.Hits) != 1 || env.Data.Hits[0].Line != 12 {
		t.Fatalf("unexpected envelope: %+v", env.Data)
	}

	// Missing query argument -> exit 2.
	app2, out2 := testApp()
	root2 := cli.NewRootCommand(app2)
	RegisterDocsCommandsWithHooks(root2, app2, Hooks{Source: sampleSource()})
	root2.SetArgs([]string{"docs", "search", "--json"})
	if code := cli.Execute(root2, app2); code != cli.ExitValidation {
		t.Fatalf("missing query expected exit 2, got %d: %s", code, out2.String())
	}

	// Invalid limit -> exit 2.
	app3, out3 := testApp()
	root3 := cli.NewRootCommand(app3)
	RegisterDocsCommandsWithHooks(root3, app3, Hooks{Source: sampleSource()})
	root3.SetArgs([]string{"docs", "search", "x", "--limit", "0", "--json"})
	if code := cli.Execute(root3, app3); code != cli.ExitValidation {
		t.Fatalf("limit 0 expected exit 2, got %d: %s", code, out3.String())
	}
}

func TestDocsSearchEmbeddedCorpus(t *testing.T) {
	res, err := Search(DefaultSource(), "UsbFfs", Options{Limit: 10, Scope: ScopeAll})
	if err != nil {
		t.Fatal(err)
	}
	if res.TotalMatches == 0 {
		t.Fatal("embedded corpus should contain UsbFfs hits")
	}
	for _, h := range res.Hits {
		if !strings.HasPrefix(h.Path, "docs/") && !strings.HasPrefix(h.Path, "skills/") {
			t.Fatalf("hit outside embedded roots: %s", h.Path)
		}
		if h.Line <= 0 || h.Snippet == "" {
			t.Fatalf("malformed hit: %+v", h)
		}
	}

	// The command wired to the real embedded source works end to end.
	app, out := testApp()
	root := cli.NewRootCommand(app)
	RegisterDocsCommands(root, app)
	root.SetArgs([]string{"docs", "search", "doctor", "--limit", "5", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("embedded CLI search exit %d: %s", code, out.String())
	}
	var env struct {
		OK   bool   `json:"ok"`
		Data Result `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.OK || len(env.Data.Hits) == 0 {
		t.Fatalf("embedded CLI search returned no hits: %s", out.String())
	}
}

func TestFSSourceReadsMapFS(t *testing.T) {
	fsys := fstest.MapFS{
		"docs/one.md":  &fstest.MapFile{Data: []byte("# One\n\nhello mapfs\n")},
		"docs/two.txt": &fstest.MapFile{Data: []byte("not markdown")},
	}
	files, err := FSSource{FS: fsys}.MarkdownFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Path != "docs/one.md" {
		t.Fatalf("expected only markdown files, got %+v", files)
	}
}
