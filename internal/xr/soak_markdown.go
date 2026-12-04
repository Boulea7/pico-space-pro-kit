package xr

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/spf13/cobra"
)

func readSoak(raw []byte) (SoakTestResult, error) {
	var input struct {
		Schema  string          `json:"schema_version"`
		Verdict string          `json:"verdict"`
		Command string          `json:"command"`
		OK      bool            `json:"ok"`
		Result  *SoakTestResult `json:"result"`
		Data    *SoakTestResult `json:"data"`
	}
	err := json.Unmarshal(raw, &input)
	if err == nil && input.Command == "xr soak-test" {
		if input.Schema == SoakReportSchemaVersion && input.Result != nil {
			r := *input.Result
			switch input.Verdict {
			case "pass", "fail":
				return r, nil
			case "planned":
				r.DryRun = true
				return r, nil
			}
		}
		if input.Schema == cli.SchemaVersion && input.OK && input.Data != nil {
			return *input.Data, nil
		}
	}
	return SoakTestResult{}, cli.ValidationError("INVALID_SOAK_REPORT", "Expected an xr soak-test --report file or its JSON envelope.")
}

type soakMarkdown struct {
	Markdown string `json:"markdown"`
	Gate     bool   `json:"crash_free_30m"`
}

func summarizeSamples(r SoakTestResult) (soakMarkdown, error) {
	if !validAndroidPackage(r.Package) {
		return soakMarkdown{}, cli.ValidationError("INVALID_SOAK_PACKAGE", "Soak report contains no valid Android package.")
	}
	var first, last time.Time
	var fatal, anr int
	var rows strings.Builder
	var startPSS, endPSS int64
	healthy := !r.DryRun && r.PIDStable && !r.CrashDetected && !r.ANRDetected && r.IntervalSec > 0
	legacy := false
	for i, s := range r.Samples {
		t, err := time.Parse(time.RFC3339Nano, s.Timestamp)
		if err != nil || (i > 0 && t.Before(last)) || s.FatalHits < 0 || s.ANRHits < 0 {
			return soakMarkdown{}, cli.ValidationError("INVALID_SOAK_SAMPLE", "Invalid timestamp, sample order or event count.")
		}
		if i == 0 {
			first = t
		} else if t.Sub(last).Seconds() > float64(r.IntervalSec)*2+2 {
			healthy = false
		}
		last = t
		if !s.Alive || s.PID == "" || s.PID != r.Samples[0].PID {
			healthy = false
		}
		if s.EventsChecked == nil {
			legacy = true
		} else if !*s.EventsChecked {
			healthy = false
		}
		fatal += s.FatalHits
		anr += s.ANRHits
		pss, temp := "—", "—"
		if s.TotalPSSKB > 0 {
			if startPSS == 0 {
				startPSS = s.TotalPSSKB
			}
			endPSS = s.TotalPSSKB
			pss = fmt.Sprint(s.TotalPSSKB)
		}
		if s.BatteryC != nil {
			temp = fmt.Sprintf("%.1f", *s.BatteryC)
		}
		fmt.Fprintf(&rows, "| %.0f | %s | %d | %d | %s |\n", t.Sub(first).Seconds(), pss, s.FatalHits, s.ANRHits, temp)
	}
	span := last.Sub(first)
	pass := healthy && !legacy && fatal == 0 && anr == 0 && span >= 30*time.Minute
	gate := "未达到"
	if pass {
		gate = "达到"
	}
	var md strings.Builder
	fmt.Fprintf(&md, "# %s 长测报告\n\n30 分钟无崩溃门槛：**%s**。采样跨度 %.0f 秒，共 %d 次采样。\n\n", r.Package, gate, span.Seconds(), len(r.Samples))
	fmt.Fprintf(&md, "崩溃 %d，ANR %d。", fatal, anr)
	if legacy {
		fmt.Fprint(&md, "旧版采样为滚动日志命中数，可能重复或包含其他包，无法确认完整门槛。")
	}
	if startPSS > 0 {
		fmt.Fprintf(&md, " PSS 从 %d 到 %d KiB（%+d KiB）。", startPSS, endPSS, endPSS-startPSS)
	}
	fmt.Fprint(&md, "\n\n| 经过秒数 | PSS (KiB) | 崩溃 | ANR | 电池温度 (°C) |\n|---:|---:|---:|---:|---:|\n")
	md.WriteString(rows.String())
	return soakMarkdown{md.String(), pass}, nil
}

func newSoakReportCmd(app *cli.App) *cobra.Command {
	var input string
	cmd := &cobra.Command{
		Use:   "soak-report [report.json]",
		Short: "Render soak-test samples as a Markdown acceptance report",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := input
			if len(args) == 1 && path == "" {
				path = args[0]
			} else if path == "" || len(args) > 0 {
				return cli.ValidationError("INVALID_SOAK_INPUT", "Pass exactly one report file.")
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return cli.ValidationError("SOAK_INPUT_UNREADABLE", "Cannot read soak report file.")
			}
			r, err := readSoak(raw)
			if err != nil {
				return err
			}
			report, err := summarizeSamples(r)
			if err != nil {
				return err
			}
			return app.WriteResult(cmd, nil, report, func(w io.Writer, _ bool) { fmt.Fprint(w, report.Markdown) })
		},
	}
	cmd.Flags().StringVar(&input, "input", "", "Versioned soak-test report or JSON envelope")
	cli.AnnotateReadOnly(cmd)
	return cmd
}
