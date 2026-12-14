package mcp

import (
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/schema"
)

func TestCountReportFromSpecs(t *testing.T) {
	specs := []schema.CommandSpec{
		{Path: "device snapshot", MCPExposed: true, Mutating: false, MCPToolName: "spacepro_device_snapshot"},
		{Path: "device diff", MCPExposed: true, Mutating: false, MCPToolName: "spacepro_device_diff"},
		{Path: "app install", MCPExposed: true, Mutating: true, MCPToolName: "spacepro_app_install"},
		{Path: "redact", MCPExposed: true, Mutating: false, MCPToolName: "spacepro_redact"},
		// Not MCP-exposed (host config writer / CLI-only orchestration): must be ignored.
		{Path: "mcp install", MCPExposed: false, Mutating: true},
		{Path: "repo ship", MCPExposed: false, Mutating: true},
	}
	r := CountReportFromSpecs(specs)
	if r.ReadOnly != 3 || r.Write != 1 || r.Total != 4 {
		t.Fatalf("unexpected totals: %+v", r)
	}
	if got := r.Groups["device"]; got != (GroupCount{ReadOnly: 2, Write: 0, Total: 2}) {
		t.Fatalf("device group = %+v", got)
	}
	if got := r.Groups["app"]; got != (GroupCount{ReadOnly: 0, Write: 1, Total: 1}) {
		t.Fatalf("app group = %+v", got)
	}
	if got := r.Groups["redact"]; got != (GroupCount{ReadOnly: 1, Write: 0, Total: 1}) {
		t.Fatalf("redact group = %+v", got)
	}
}

// TestCountReportDriftFails documents the gate property required by T05:
// adding one MCP-exposed tool changes the dynamic report, so a pinned ledger
// comparison (cmd/spacepro/testdata/mcp_counts.json) goes red until regenerated.
func TestCountReportDriftFails(t *testing.T) {
	base := []schema.CommandSpec{
		{Path: "xr capture-shot", MCPExposed: true, Mutating: false},
	}
	before := CountReportFromSpecs(base)
	withNewTool := append(append([]schema.CommandSpec{}, base...),
		schema.CommandSpec{Path: "xr eye-probe", MCPExposed: true, Mutating: false})
	after := CountReportFromSpecs(withNewTool)
	if after.Total != before.Total+1 || after.ReadOnly != before.ReadOnly+1 {
		t.Fatalf("expected added read-only tool to move counts: before=%+v after=%+v", before, after)
	}
}

func TestCountReportTable(t *testing.T) {
	r := CountReportFromSpecs([]schema.CommandSpec{
		{Path: "docs search", MCPExposed: true, Mutating: false},
		{Path: "qa gallery build", MCPExposed: true, Mutating: true},
	})
	table := r.Table()
	for _, want := range []string{"GROUP", "docs", "qa", "TOTAL", "1", "2"} {
		if !strings.Contains(table, want) {
			t.Fatalf("table missing %q:\n%s", want, table)
		}
	}
}
