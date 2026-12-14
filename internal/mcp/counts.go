package mcp

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/schema"
)

// GroupCount is the count split for one top-level command group.
type GroupCount struct {
	ReadOnly int `json:"read_only"`
	Write    int `json:"write"`
	Total    int `json:"total"`
}

// CountReport is the single-source MCP tool count truth table derived from the
// command registry (schema.CommandSpec list). Both `spacepro mcp tools` and the
// `spacepro mcp counts` reporter project this same registry; the checked-in
// golden ledger (cmd/spacepro/testdata/mcp_counts.json) is compared against it
// by the cmd/spacepro wiring tests so adding or removing an MCP tool without
// regenerating the ledger fails the gate.
type CountReport struct {
	ReadOnly int                  `json:"read_only"`
	Write    int                  `json:"write"`
	Total    int                  `json:"total"`
	Groups   map[string]GroupCount `json:"groups"`
}

// CountReportFromSpecs accumulates the MCP-exposed command specs exactly the
// way Server.listTools filters them: MCPExposed commands only, with
// Mutating=false counted as read-only. The group key is the first path segment
// of the command (e.g. "device snapshot" -> "device"; the top-level "redact"
// command -> "redact").
func CountReportFromSpecs(specs []schema.CommandSpec) CountReport {
	r := CountReport{Groups: map[string]GroupCount{}}
	for _, c := range specs {
		if !c.MCPExposed {
			continue
		}
		group := c.Path
		if fields := strings.Fields(c.Path); len(fields) > 0 {
			group = fields[0]
		}
		g := r.Groups[group]
		g.Total++
		r.Total++
		if c.Mutating {
			g.Write++
			r.Write++
		} else {
			g.ReadOnly++
			r.ReadOnly++
		}
		r.Groups[group] = g
	}
	return r
}

// Table renders the truth table as stable human-readable text (used by
// `spacepro mcp counts` and `make mcp-counts`).
func (r CountReport) Table() string {
	var b strings.Builder
	fmt.Fprintf(&b, "MCP tool counts (single source: command registry)\n")
	fmt.Fprintf(&b, "%-16s %8s %8s %8s\n", "GROUP", "READ", "WRITE", "TOTAL")
	groups := make([]string, 0, len(r.Groups))
	for g := range r.Groups {
		groups = append(groups, g)
	}
	sort.Strings(groups)
	for _, g := range groups {
		gc := r.Groups[g]
		fmt.Fprintf(&b, "%-16s %8d %8d %8d\n", g, gc.ReadOnly, gc.Write, gc.Total)
	}
	fmt.Fprintf(&b, "%-16s %8d %8d %8d\n", "TOTAL", r.ReadOnly, r.Write, r.Total)
	return b.String()
}
