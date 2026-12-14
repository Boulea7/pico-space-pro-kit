// Package feedback implements the official PICO feedback / ticket command
// chain (T44): a bilingual report template, local preview generation with
// deep redaction, and a preview-then-approval submit path that invokes the
// high-risk `pico_feedback.submit` App Function through pico-cli.
//
// Safety contract:
//   - `feedback report` only renders/writes a local preview; it never calls a
//     subprocess.
//   - `feedback submit` always writes the preview first and then requires an
//     explicit approval (--confirm/--yes, or a TTY y/N prompt). Non-interactive
//     runs without the flag exit 4 instead of sending.
//   - The actual send is a user action (workflow item U6); the Agent only
//     prepares the preview and, when the user has approved in-session, runs
//     the mapped command with FakeRunner-free production runner.
package feedback

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Report is the structured feedback payload. Free-text fields are user content
// and are redacted before the preview file is written.
type Report struct {
	ID          string `json:"id"`
	Category    string `json:"category"`
	Title       string `json:"title"`
	Summary     string `json:"summary"`
	Steps       string `json:"steps,omitempty"`
	Expected    string `json:"expected,omitempty"`
	Actual      string `json:"actual,omitempty"`
	DeviceModel string `json:"device_model,omitempty"`
	OSVersion   string `json:"os_version,omitempty"`
	AppVersion  string `json:"app_version,omitempty"`
	Language    string `json:"language,omitempty"` // zh | en | both
	CreatedAt   string `json:"created_at,omitempty"`
}

// Category labels are bilingual so the rendered template is usable for the
// official PICO feedback channel regardless of the reporter's language.
var categoryLabels = map[string][2]string{
	"display":     {"Display / refresh / HDR", "显示 / 刷新率 / HDR"},
	"multiwindow": {"Multi-window / PICO Connect", "多窗口 / PICO Connect"},
	"wireless":    {"Wireless debugging / networking", "无线调试 / 网络"},
	"cast":        {"Casting / FLV / sample-check", "投屏 / FLV / 样片检测"},
	"audio":       {"Audio / microphone", "音频 / 麦克风"},
	"tracking":    {"Controllers / Motion Tracker / tracking", "手柄 / Motion Tracker / 追踪"},
	"spatialml":   {"SpatialML / NPU / LiteRT", "SpatialML / NPU / LiteRT"},
	"other":       {"Other", "其他"},
}

// Categories returns the closed category set in stable order.
func Categories() []string {
	return []string{"display", "multiwindow", "wireless", "cast", "audio", "tracking", "spatialml", "other"}
}

// ValidCategory reports whether c is in the closed set.
func ValidCategory(c string) bool {
	_, ok := categoryLabels[strings.ToLower(strings.TrimSpace(c))]
	return ok
}

// Validate checks the required fields and closed vocabularies.
func (r Report) Validate() error {
	if strings.TrimSpace(r.Title) == "" {
		return cli.ValidationError("FEEDBACK_TITLE_REQUIRED", "Pass --title with a short report title.")
	}
	if strings.TrimSpace(r.Summary) == "" {
		return cli.ValidationError("FEEDBACK_SUMMARY_REQUIRED", "Pass --summary describing the problem.")
	}
	if !ValidCategory(r.Category) {
		return cli.ValidationError("FEEDBACK_INVALID_CATEGORY",
			fmt.Sprintf("Invalid --category %q (expected one of %s).", r.Category, strings.Join(Categories(), "|")))
	}
	switch strings.ToLower(strings.TrimSpace(r.Language)) {
	case "", "zh", "en", "both":
	default:
		return cli.ValidationError("FEEDBACK_INVALID_LANG",
			fmt.Sprintf("Invalid --lang %q (expected zh | en | both).", r.Language))
	}
	return nil
}

// NewReportID builds a local, non-personal report id from a timestamp.
func NewReportID(now time.Time) string {
	return "FB-" + now.UTC().Format("20060102T150405Z")
}

// Normalize fills defaults (id, category, language, timestamp) and
// lowercases the category/language vocabularies.
func (r *Report) Normalize(now time.Time) {
	r.Category = strings.ToLower(strings.TrimSpace(r.Category))
	if r.Category == "" {
		r.Category = "other"
	}
	r.Language = strings.ToLower(strings.TrimSpace(r.Language))
	if r.Language == "" {
		r.Language = "both"
	}
	if strings.TrimSpace(r.ID) == "" {
		r.ID = NewReportID(now)
	}
	if strings.TrimSpace(r.CreatedAt) == "" {
		r.CreatedAt = now.UTC().Format(time.RFC3339)
	}
}

// RenderMarkdown renders the bilingual report template. Headings carry both
// English and Chinese labels; user content is inserted verbatim (redaction is
// applied by the command layer before writing/sending).
func RenderMarkdown(r Report) string {
	labels, ok := categoryLabels[r.Category]
	if !ok {
		labels = categoryLabels["other"]
	}
	enCat, zhCat := labels[0], labels[1]
	var b strings.Builder
	b.WriteString("# Space Pro Feedback Report / PICO Space Pro 反馈报告\n\n")
	fmt.Fprintf(&b, "- Report ID / 报告编号: `%s`\n", r.ID)
	fmt.Fprintf(&b, "- Category / 分类: %s / %s (`%s`)\n", enCat, zhCat, r.Category)
	fmt.Fprintf(&b, "- Created / 生成时间 (UTC): %s\n", r.CreatedAt)
	if r.DeviceModel != "" || r.OSVersion != "" || r.AppVersion != "" {
		fmt.Fprintf(&b, "- Device / 设备: model=%s os=%s app=%s\n",
			emptyDash(r.DeviceModel), emptyDash(r.OSVersion), emptyDash(r.AppVersion))
	}
	b.WriteString("\n## Summary / 问题概述\n\n")
	b.WriteString(strings.TrimSpace(r.Title) + "\n\n")
	b.WriteString(strings.TrimSpace(r.Summary) + "\n\n")
	b.WriteString("## Reproduction Steps / 复现步骤\n\n")
	if strings.TrimSpace(r.Steps) != "" {
		b.WriteString(strings.TrimSpace(r.Steps) + "\n")
	} else {
		b.WriteString("(not provided / 未提供)\n")
	}
	b.WriteString("\n## Expected Result / 预期结果\n\n")
	b.WriteString(emptyOr(r.Expected, "(not provided / 未提供)") + "\n")
	b.WriteString("\n## Actual Result / 实际结果\n\n")
	b.WriteString(emptyOr(r.Actual, "(not provided / 未提供)") + "\n")
	b.WriteString("\n---\n")
	b.WriteString("Privacy / 隐私: This preview is generated locally by spacepro. " +
		"Device serials, private IP addresses, tokens and keys are redacted before the file is written or the report is sent. " +
		"本预览由 spacepro 在本机生成；设备序列号、内网地址、令牌与密钥在落盘和发送前均经脱敏。\n")
	return b.String()
}

// SubmitParams builds the JSON params object for the high-risk
// pico_feedback.submit App Function. The exact server-side param schema is
// confirmed against the live 294-function catalog during the real-device
// acceptance pass (see docs/iterate/contracts/B-T44.md).
func SubmitParams(r Report) map[string]any {
	return map[string]any{
		"report_id":    r.ID,
		"category":     r.Category,
		"title":        r.Title,
		"content":      RenderMarkdown(r),
		"device_model": r.DeviceModel,
		"os_version":   r.OSVersion,
		"app_version":  r.AppVersion,
		"language":     r.Language,
	}
}

// SubmitArgs returns the pico-cli argv for submitting the report via the
// classified high-risk App Function pico_feedback.submit.
func SubmitArgs(r Report) []string {
	params, _ := json.Marshal(SubmitParams(r))
	return []string{
		"app-function", "execute",
		"--function", "pico_feedback.submit",
		"--format", "json",
		"--params", string(params),
	}
}

func emptyOr(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return strings.TrimSpace(s)
}

func emptyDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}
