package mac

import (
	"fmt"
	"io"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func oneLine(s string, max int) string {
	s = strings.NewReplacer("\n", " ", "\r", " ", "\t", " ").Replace(s)
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	s = strings.TrimSpace(s)
	if max > 0 && len([]rune(s)) > max {
		s = string([]rune(s)[:max-1]) + "…"
	}
	return s
}

// RenderHuman writes the terminal triage view: §4 branch hits with evidence and
// next steps. It implements cli.HumanRenderer.
func (r *ConnectDoctorReport) RenderHuman(w io.Writer, color bool) {
	cli.PrintHeader(w, "Mac 连接决策树分诊 · mac-connect-doctor", color)
	cli.PrintKV(w, "生成时间", r.GeneratedAt)
	cli.PrintKV(w, "macOS", r.Host.MacOSVersion+" ("+r.Host.Arch+")")
	cli.PrintKV(w, "采集完整度", r.Verdict.CollectorHealth)
	cli.PrintKV(w, "结论", cli.Badge(r.Verdict.Level, color)+" "+r.Verdict.Summary)
	fmt.Fprintln(w)

	rows := make([][]string, 0, len(r.Checks))
	for _, c := range r.Checks {
		rows = append(rows, []string{
			cli.Badge(c.Status, color), c.ID, oneLine(c.Title, 46), oneLine(c.EvidenceSummary, 96),
		})
	}
	cli.PrintTable(w, []string{"STATUS", "ID", "CHECK", "EVIDENCE"}, rows)
	fmt.Fprintln(w)

	matched := 0
	for _, b := range r.Branches {
		if !b.Matched {
			continue
		}
		matched++
		fmt.Fprintf(w, "%s %s\n", cli.Badge(b.Severity, color), b.ID+" "+b.Symptom)
		fmt.Fprintf(w, "  置信度: %s | 依据文档: %s\n", b.Confidence, b.DocRef)
		for _, reason := range b.Reasons {
			fmt.Fprintf(w, "  证据: %s\n", oneLine(reason, 200))
		}
		for _, step := range b.NextSteps {
			fmt.Fprintf(w, "  下一步 [%s]: %s\n", step.Risk, step.Cmd)
			fmt.Fprintf(w, "      为什么: %s\n", oneLine(step.Why, 160))
		}
		fmt.Fprintln(w)
	}
	if matched == 0 {
		cli.PrintHint(w, "未命中 §4 七类症状分支。若你仍有具体症状，请对照 docs/MAC_CONNECTION_TROUBLESHOOTING.md §4 表手动选择分支，或运行 `spacepro mac replug-drill --topology <A-direct|dock-usbc|dock-hdmi|cold>` 留证。", color)
		fmt.Fprintln(w)
	}

	if len(r.Remediation) > 0 {
		cli.PrintHeader(w, "优先处理清单", color)
		for _, rem := range r.Remediation {
			cmd := rem.Cmd
			if cmd == "" {
				cmd = rem.Action
			}
			fmt.Fprintf(w, "%d. [%s] %s\n", rem.Priority, rem.Risk, oneLine(cmd, 160))
		}
		fmt.Fprintln(w)
	}
	cli.PrintHint(w, "本命令全程只读；所有建议的变更动作均需你本人执行。隐私口径：序列号脱敏为 PB3110****、文档地址 IP 使用 192.0.2.x。", color)
}

// RenderMarkdown writes the same triage result as a Markdown report suitable
// for Feishu docs / repository evidence folders.
func (r *ConnectDoctorReport) RenderMarkdown(w io.Writer) {
	fmt.Fprintf(w, "# Mac 连接决策树分诊报告（mac-connect-doctor）\n\n")
	fmt.Fprintf(w, "- 生成时间：%s\n", r.GeneratedAt)
	fmt.Fprintf(w, "- 主机：macOS %s（%s）\n", r.Host.MacOSVersion, r.Host.Arch)
	fmt.Fprintf(w, "- 采集完整度：%s\n", r.Verdict.CollectorHealth)
	fmt.Fprintf(w, "- 结论级别：**%s**（命中分支：%s）\n", r.Verdict.Level, strings.Join(r.Verdict.MatchedBranches, ", "))
	fmt.Fprintf(w, "- 知识来源：`%s`（§4 七类症状表 / §5 决策树）\n\n", r.DocRef)
	fmt.Fprintf(w, "> %s\n\n", r.Verdict.Summary)

	fmt.Fprintf(w, "## 1. 采集检查（%d 项）\n\n", len(r.Checks))
	fmt.Fprintln(w, "| ID | 检查 | 状态 | 证据摘要 |")
	fmt.Fprintln(w, "| --- | --- | --- | --- |")
	for _, c := range r.Checks {
		fmt.Fprintf(w, "| %s | %s | %s | %s |\n", c.ID, mdCell(c.Title), c.Status, mdCell(c.EvidenceSummary))
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, "## 2. 分支映射（B1–B7）")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| 分支 | 症状 | 命中 | 置信度 | 级别 |")
	fmt.Fprintln(w, "| --- | --- | --- | --- | --- |")
	for _, b := range r.Branches {
		hit := "否"
		if b.Matched {
			hit = "**是**"
		}
		fmt.Fprintf(w, "| %s | %s | %s | %s | %s |\n", b.ID, mdCell(b.Symptom), hit, b.Confidence, b.Severity)
	}
	fmt.Fprintln(w)

	hitCount := 0
	for _, b := range r.Branches {
		if !b.Matched {
			continue
		}
		hitCount++
		fmt.Fprintf(w, "### %s %s（%s / %s）\n\n", b.ID, b.Symptom, b.Severity, b.Confidence)
		fmt.Fprintf(w, "- 文档定位：%s\n", b.DocRef)
		for _, reason := range b.Reasons {
			fmt.Fprintf(w, "- 证据：%s\n", mdCell(reason))
		}
		fmt.Fprintln(w)
		fmt.Fprintln(w, "| 下一步命令/动作 | 为什么 | 风险 |")
		fmt.Fprintln(w, "| --- | --- | --- |")
		for _, s := range b.NextSteps {
			fmt.Fprintf(w, "| `%s` | %s | %s |\n", mdCell(s.Cmd), mdCell(s.Why), s.Risk)
		}
		fmt.Fprintln(w)
	}
	if hitCount == 0 {
		fmt.Fprintln(w, "未命中任何分支。若问题仍可复现，请按 `docs/MAC_CONNECTION_TROUBLESHOOTING.md` §8 执行拔插演练并记录 13 列表格。")
		fmt.Fprintln(w)
	}

	fmt.Fprintln(w, "## 3. 优先处理清单")
	fmt.Fprintln(w)
	for _, rem := range r.Remediation {
		cmd := rem.Cmd
		if cmd == "" {
			cmd = rem.Action
		}
		fmt.Fprintf(w, "%d. **[%s]** %s — `%s`（%s）\n", rem.Priority, rem.BranchID, mdCell(rem.Action), mdCell(cmd), rem.Risk)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "---")
	fmt.Fprintln(w, "本报告由 `spacepro mac connect-doctor` 只读生成；序列号与 IP 已按仓库脱敏口径处理。")
}

func mdCell(s string) string {
	s = oneLine(s, 0)
	s = strings.ReplaceAll(s, "|", "\\|")
	return s
}
