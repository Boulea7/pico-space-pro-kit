package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/mcp"
	"github.com/Boulea7/pico-space-pro-kit/internal/schema"
)

// updateMCPCounts regenerates testdata/mcp_counts.json from the live registry.
// Usage: go test ./cmd/spacepro/ -run TestFullSpaceproCommandTreeWiring -args -update-mcp-counts
var updateMCPCounts = flag.Bool("update-mcp-counts", false, "regenerate cmd/spacepro/testdata/mcp_counts.json")

const mcpCountsGoldenPath = "testdata/mcp_counts.json"

// assertMCPCountGolden derives the count report from the registry specs and
// compares it with the checked-in golden ledger. Adding or removing an
// MCP-exposed command changes the report and fails this gate until the ledger
// is regenerated with `make mcp-counts-update`.
func assertMCPCountGolden(t *testing.T, specs []schema.CommandSpec) mcp.CountReport {
	t.Helper()
	report := mcp.CountReportFromSpecs(specs)

	if *updateMCPCounts {
		if err := os.MkdirAll(filepath.Dir(mcpCountsGoldenPath), 0o755); err != nil {
			t.Fatal(err)
		}
		raw, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		raw = append(raw, '\n')
		if err := os.WriteFile(mcpCountsGoldenPath, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("updated %s: read_only=%d total=%d", mcpCountsGoldenPath, report.ReadOnly, report.Total)
		return report
	}

	raw, err := os.ReadFile(mcpCountsGoldenPath)
	if err != nil {
		t.Fatalf("read %s: %v (run `make mcp-counts-update` to generate)", mcpCountsGoldenPath, err)
	}
	var golden mcp.CountReport
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatalf("parse %s: %v", mcpCountsGoldenPath, err)
	}
	if !reflect.DeepEqual(report, golden) {
		t.Fatalf("MCP count ledger drift: registry reports read_only=%d write=%d total=%d groups=%v; "+
			"golden %s reports read_only=%d write=%d total=%d groups=%v. "+
			"If the tool catalog change is intentional, run `make mcp-counts-update` and commit the regenerated ledger.",
			report.ReadOnly, report.Write, report.Total, report.Groups,
			mcpCountsGoldenPath, golden.ReadOnly, golden.Write, golden.Total, golden.Groups)
	}
	return report
}

// TestMCPCountGoldenGate walks the real assembled command tree and pins the
// single-source count ledger. It is the T05 replacement for the old hardcoded
// 41/70-style assertions in TestFullSpaceproCommandTreeWiring.
func TestMCPCountGoldenGate(t *testing.T) {
	app := &cli.App{
		Runner:      cli.NewFakeRunner(),
		In:          strings.NewReader(""),
		Out:         &bytes.Buffer{},
		ErrOut:      &bytes.Buffer{},
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     version,
	}
	root := buildRoot(app)
	doc, err := schema.BuildDocument(root, "")
	if err != nil {
		t.Fatalf("schema.BuildDocument: %v", err)
	}
	report := assertMCPCountGolden(t, doc.Commands)
	if report.ReadOnly <= 0 || report.Total <= report.ReadOnly {
		t.Fatalf("implausible count report: %+v", report)
	}
}

// TestMCPCountCLIMatchesRegistry exercises the shipped `spacepro mcp tools`
// projection end to end: the JSON counts must equal the registry-derived
// golden split for both the default readonly catalog and --allow-write.
func TestMCPCountCLIMatchesRegistry(t *testing.T) {
	goldenRaw, err := os.ReadFile(mcpCountsGoldenPath)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var golden mcp.CountReport
	if err := json.Unmarshal(goldenRaw, &golden); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name       string
		args       []string
		wantCount  int
		wantAllow  bool
	}{
		{name: "readonly", args: []string{"mcp", "tools", "--json"}, wantCount: golden.ReadOnly},
		{name: "allow-write", args: []string{"mcp", "tools", "--json", "--allow-write"}, wantCount: golden.Total},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			app := &cli.App{
				Runner:      cli.NewFakeRunner(),
				In:          strings.NewReader(""),
				Out:         &stdout,
				ErrOut:      &stderr,
				Getenv:      func(string) string { return "" },
				IsStdinTTY:  func() bool { return false },
				IsStdoutTTY: func() bool { return false },
				Version:     version,
			}
			root := buildRoot(app)
			root.SetArgs(tc.args)
			if code := cli.Execute(root, app); code != cli.ExitOK {
				t.Fatalf("mcp tools exited %d: %s stderr=%s", code, stdout.String(), stderr.String())
			}
			var env struct {
				OK   bool `json:"ok"`
				Data struct {
					AllowWrite bool `json:"allow_write"`
					Count      int  `json:"count"`
				} `json:"data"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
				t.Fatalf("invalid envelope: %v\nstdout=%s", err, stdout.String())
			}
			if !env.OK {
				t.Fatalf("envelope ok=false: %s", stdout.String())
			}
			if env.Data.Count != tc.wantCount {
				t.Fatalf("mcp tools count=%d want golden %d", env.Data.Count, tc.wantCount)
			}
		})
	}
}

// TestMCPCountsCommandPrintsTruthTable runs `spacepro mcp counts` and checks
// the human table contains the TOTAL row with the golden total.
func TestMCPCountsCommandPrintsTruthTable(t *testing.T) {
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Runner:      cli.NewFakeRunner(),
		In:          strings.NewReader(""),
		Out:         &stdout,
		ErrOut:      &stderr,
		Getenv:      func(string) string { return "" },
		IsStdinTTY:  func() bool { return false },
		IsStdoutTTY: func() bool { return false },
		Version:     version,
	}
	root := buildRoot(app)
	root.SetArgs([]string{"mcp", "counts"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("mcp counts exited %d: %s stderr=%s", code, stdout.String(), stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "MCP tool counts") || !strings.Contains(out, "TOTAL") {
		t.Fatalf("truth table missing header/total row:\n%s", out)
	}
	goldenRaw, err := os.ReadFile(mcpCountsGoldenPath)
	if err != nil {
		t.Fatal(err)
	}
	var golden mcp.CountReport
	if err := json.Unmarshal(goldenRaw, &golden); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, strconv.Itoa(golden.Total)) {
		t.Fatalf("table does not show golden total %d:\n%s", golden.Total, out)
	}
}
