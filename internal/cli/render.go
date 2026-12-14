package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// PrintHeader writes a clean section title for human TTY output.
func PrintHeader(w io.Writer, title string, color bool) {
	if color {
		fmt.Fprintf(w, "\x1b[1;36m=== %s ===\x1b[0m\n", title)
		return
	}
	fmt.Fprintf(w, "=== %s ===\n", title)
}

// PrintKV writes an aligned key-value line.
func PrintKV(w io.Writer, key, value string) {
	fmt.Fprintf(w, "  %-22s %s\n", key+":", value)
}

// PrintWarning writes a highlighted warning line.
func PrintWarning(w io.Writer, msg string, color bool) {
	if color {
		fmt.Fprintf(w, "\x1b[33;1mWARN:\x1b[0m %s\n", msg)
		return
	}
	fmt.Fprintf(w, "WARN: %s\n", msg)
}

// PrintHint writes a concise remediation/next-step hint.
func PrintHint(w io.Writer, msg string, color bool) {
	if color {
		fmt.Fprintf(w, "\x1b[2mHint: %s\x1b[0m\n", msg)
		return
	}
	fmt.Fprintf(w, "Hint: %s\n", msg)
}

// Badge formats an OK / WARN / FAIL status label with optional ANSI color.
func Badge(status string, color bool) string {
	upper := strings.ToUpper(strings.TrimSpace(status))
	if !color {
		return "[" + upper + "]"
	}
	switch upper {
	case "OK", "PASS", "READY", "CONNECTED", "ACTIVE", "EXECUTED":
		return "\x1b[32;1m[" + upper + "]\x1b[0m"
	case "WARN", "WARNING", "DEGRADED", "SKIP", "SKIPPED":
		return "\x1b[33;1m[" + upper + "]\x1b[0m"
	case "FAIL", "ERROR", "CONFLICT", "OFFLINE", "LOCKED", "BLOCKED":
		return "\x1b[31;1m[" + upper + "]\x1b[0m"
	default:
		return "\x1b[36;1m[" + upper + "]\x1b[0m"
	}
}

// PrintTable writes an aligned plain-text table using tabwriter.
func PrintTable(w io.Writer, headers []string, rows [][]string) {
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	if len(headers) > 0 {
		fmt.Fprintln(tw, strings.Join(headers, "\t"))
		seps := make([]string, len(headers))
		for i, h := range headers {
			seps[i] = strings.Repeat("-", max(3, len(h)))
		}
		fmt.Fprintln(tw, strings.Join(seps, "\t"))
	}
	for _, r := range rows {
		fmt.Fprintln(tw, strings.Join(r, "\t"))
	}
	_ = tw.Flush()
}
