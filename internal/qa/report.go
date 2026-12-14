package qa

import (
	"bytes"
	"fmt"
	"sort"
	"text/template"
)

// ClaimReportRow joins a materialized claim with its reconcile check and the
// evidence links for that claim, so the report template renders only
// structured ledger/reconcile fields.
type ClaimReportRow struct {
	Claim
	Check ReconcileCheck
	Links []Link
}

// ReportData is the sole input to the REPORT.md template. The report is never
// patched with string replacements: every fact comes from the ledger events
// and the reconcile result.
type ReportData struct {
	GeneratedAt  string
	LedgerPath   string
	Events       int
	ClaimsTotal  int
	Verdict      string
	Strict       bool
	CurrentHead  string
	ByStatus     map[string]int
	ByTier       map[string]int
	TierRows     []TierCount
	EventTypes   map[string]int
	Matrix       MatrixStatus
	Rows         []ClaimReportRow
	HardFailures []string
}

// TierCount is one stable-ordered tier distribution row.
type TierCount struct {
	Name  string
	Count int
}

const reportTemplate = `# QA 声明—证据对账报告 (QA Ledger Reconcile Report)

- 生成时间 (Generated at): {{.GeneratedAt}}
- 台账 (Ledger): ` + "`{{.LedgerPath}}`" + `
- 事件数 (Events): {{.Events}}；声明数 (Claims): {{.ClaimsTotal}}
- 对账结论 (Verdict): **{{.Verdict}}**{{if .Strict}}（--strict：warn 计失败）{{end}}{{if .CurrentHead}}
- 当前 HEAD: ` + "`{{.CurrentHead}}`" + `{{end}}

## 1. 三态统计 (Status)

| 状态 | 数量 |
| --- | --- |
| verified | {{index .ByStatus "verified"}} |
| warn | {{index .ByStatus "warn"}} |
| unverified | {{index .ByStatus "unverified"}} |

事件类型分布 (Event types):{{range $kind, $n := .EventTypes}} ` + "`{{$kind}}`" + `={{$n}}{{end}}

## 2. 证据层级分布 (Tier)

| Tier | 声明数 |
| --- | --- |
{{range .TierRows}}| {{.Name}} | {{.Count}} |
{{else}}| (无) | 0 |
{{end}}
## 3. 提示词矩阵覆盖 (Prompt Matrix)

- 提示词总数 (prompts): {{.Matrix.Prompts}}
- 已被声明覆盖 (covered): {{.Matrix.Covered}}
- 未映射 (unmapped): {{.Matrix.Unmapped}}{{if .Matrix.UnmappedRefs}}
- 矩阵中尚无声明覆盖的 prompt:{{range .Matrix.UnmappedRefs}} ` + "`{{.}}`" + `{{end}}{{end}}{{if .Matrix.OrphanRefs}}
- 台账中存在但矩阵未收录的 prompt_ref:{{range .Matrix.OrphanRefs}} ` + "`{{.}}`" + `{{end}}{{end}}

## 4. 声明明细 (Claims)

{{range .Rows}}### {{.ID}} — {{.Status}}

- prompt_ref: ` + "`{{.PromptRef}}`" + `；round: {{.Round}}；head_sha: ` + "`{{.HeadSHA}}`" + `
- tier: {{.Tier}}；reviewer: {{.Reviewer}}{{if .VerifiedAt}}；verified_at: {{.VerifiedAt}}{{end}}{{if .SourceCommand}}
- source_command: ` + "`{{.SourceCommand}}`" + `{{end}}
- 声明文本 (claim_text): {{.ClaimText}}
- 对账检查: ok={{.Check.OK}}{{if .Check.Issues}}；issues:{{range .Check.Issues}} ` + "`{{.}}`" + `{{end}}{{else}}；issues: 无{{end}}
- 证据 (evidence):

| # | path | tier | bytes | sha256(12) | exists | sha_match | volatile |
| --- | --- | --- | --- | --- | --- | --- | --- |
{{$row := .}}{{range $i, $ev := .Evidence}}{{$link := indexLink $row.Links $ev.Path}}| {{addOne $i}} | ` + "`{{$ev.Path}}`" + ` | {{$ev.Tier}} | {{$ev.Bytes}} | ` + "`{{shortSHA $ev.SHA256}}`" + ` | {{linkExists $link}} | {{linkSHAMatch $link}} | {{linkVolatile $link}} |
{{else}}| - | (无证据) | - | 0 | - | - | - | - |
{{end}}{{if .Waived}}
- 豁免 (waived): {{.WaiverReviewer}} — {{.WaiverReason}}
{{end}}
{{end}}

## 5. 硬失败清单 (Hard Failures)

{{if .HardFailures}}{{range .HardFailures}}- {{.}}
{{end}}{{else}}无。所有 verified 声明均挂有存在且哈希一致的一手证据。
{{end}}

---

本报告由 ` + "`spacepro qa report`" + ` 依据台账事件与对账结果经模板渲染生成；禁止用字符串补丁改写事实。
This report is generated from the append-only QA ledger by ` + "`spacepro qa report`" + `; facts come only from ledger events and reconcile checks.
`

var reportTmpl = template.Must(template.New("qa-report").Funcs(template.FuncMap{
	"addOne": func(i int) int { return i + 1 },
	"shortSHA": func(s string) string {
		if len(s) > 12 {
			return s[:12]
		}
		return s
	},
	"indexLink": func(links []Link, target string) *Link {
		for i := range links {
			if links[i].Target == target {
				return &links[i]
			}
		}
		return nil
	},
	"linkExists": func(l *Link) string {
		if l == nil {
			return "n/a"
		}
		if l.Exists {
			return "yes"
		}
		return "NO"
	},
	"linkSHAMatch": func(l *Link) string {
		if l == nil || !l.Exists {
			return "n/a"
		}
		if l.SHAMatch {
			return "yes"
		}
		return "NO"
	},
	"linkVolatile": func(l *Link) string {
		if l == nil {
			return "n/a"
		}
		if l.Volatile {
			return "YES"
		}
		return "no"
	},
}).Parse(reportTemplate))

// BuildReportData joins loaded ledger state with a reconcile report.
func BuildReportData(loaded *LoadResult, rep *ReconcileReport) ReportData {
	data := ReportData{
		GeneratedAt:  rep.GeneratedAt,
		LedgerPath:   rep.LedgerPath,
		Events:       rep.Events,
		ClaimsTotal:  rep.ClaimsTotal,
		Verdict:      rep.Verdict,
		Strict:       rep.Strict,
		CurrentHead:  rep.CurrentHead,
		ByStatus:     rep.ByStatus,
		ByTier:       rep.ByTier,
		EventTypes:   map[string]int{},
		Matrix:       rep.Matrix,
		HardFailures: rep.HardFailures,
		Rows:         []ClaimReportRow{},
	}
	for _, ev := range loaded.Events {
		data.EventTypes[ev.Type]++
	}
	for tier, n := range rep.ByTier {
		data.TierRows = append(data.TierRows, TierCount{Name: tier, Count: n})
	}
	sort.Slice(data.TierRows, func(i, j int) bool { return data.TierRows[i].Name < data.TierRows[j].Name })

	checkByID := map[string]ReconcileCheck{}
	for _, ch := range rep.Checks {
		checkByID[ch.ClaimID] = ch
	}
	linksByClaim := map[string][]Link{}
	for _, l := range rep.Links {
		linksByClaim[l.Ref] = append(linksByClaim[l.Ref], l)
	}
	for _, c := range loaded.ClaimsInOrder() {
		row := ClaimReportRow{Claim: *c}
		if ch, ok := checkByID[c.ID]; ok {
			row.Check = ch
		} else {
			row.Check = ReconcileCheck{ClaimID: c.ID, OK: true, Issues: []string{}}
		}
		row.Links = linksByClaim[c.ID]
		data.Rows = append(data.Rows, row)
	}
	return data
}

// RenderReport renders the Markdown report from structured data.
func RenderReport(data ReportData) ([]byte, error) {
	var buf bytes.Buffer
	if err := reportTmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("render qa report template: %w", err)
	}
	return buf.Bytes(), nil
}

// RenderReportFor is the convenience path used by the CLI and tests.
func RenderReportFor(loaded *LoadResult, rep *ReconcileReport) ([]byte, error) {
	return RenderReport(BuildReportData(loaded, rep))
}

// ReportFileName is the canonical default report output path.
const ReportFileName = "docs/qa/REPORT.md"
