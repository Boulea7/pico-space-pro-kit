package mac

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const replugDrillTool = "mac-replug-drill"

// ReplugTopology describes one of the four drill topologies from §8.1.
type ReplugTopology struct {
	ID               string `json:"id"`    // A-direct | dock-usbc | dock-hdmi | cold
	Label            string `json:"label"` // 13-column table value
	Title            string `json:"title"`
	CablePortDefault string `json:"cable_port_default"`
	TriggerDefault   string `json:"trigger_default"`
	Expected         string `json:"expected"`
}

var replugTopologies = map[string]ReplugTopology{
	"A-direct": {
		ID: "A-direct", Label: "A直连",
		Title:            "拓扑 A：Mac 雷雳 5 / USB-C 直连 Space Pro 外置计算盒",
		CablePortDefault: "全功能 USB-C/雷雳数据线（支持 USB 3.x/DP Alt Mode）；Mac 后置雷雳 5/USB-C 口；目标协商 5/10 Gb/s，拒绝 480 Mb/s 误档",
		TriggerDefault:   "例行演练",
		Expected:         "Connect USB CSP+LAN 双通道；目标 3 块 PICO Streaming Display 3840×2160@90（直连三屏待演练确认）；ADB PID 0x00c5",
	},
	"dock-usbc": {
		ID: "dock-usbc", Label: "B-USB-C",
		Title:            "拓扑 B：官方 PICO 互联扩展坞 · USB-C 档",
		CablePortDefault: "Mac 后置雷雳 5 经全功能 USB-C 数据线接坞 USB-C 输入（承载 Connect USB 通道）；坞供电口接 PD 电源；勿拔坞→计算盒专用线",
		TriggerDefault:   "例行演练",
		Expected:         "USB 10 Gb/s；稳定后 3 块 3840×2160@90 PICO Streaming Display；切档重建需等 3 分钟",
	},
	"dock-hdmi": {
		ID: "dock-hdmi", Label: "B-HDMI",
		Title:            "拓扑 B：官方坞 · HDMI 档（HDMI 视频线 + Mac→坞 USB-C 数据线）",
		CablePortDefault: "Mac 后置 HDMI 2.1 → 坞 HDMI IN（实测 EDID 锁 4K29.999/CTA 4K30 画像）；另接 Mac 后置雷雳 5 → 坞 USB-C 数据线承载 Connect",
		TriggerDefault:   "例行演练",
		Expected:         "1 块物理 4K30 屏 + 互联虚拟屏（现场 2 块 3840×2160@90；HDMI 档虚拟屏数量待复测）",
	},
	"cold": {
		ID: "cold", Label: "冷恢复",
		Title:            "冷恢复：Mac 或头显计算盒重启后的首次识别",
		CablePortDefault: "按所选基础拓扑（A-direct / dock-usbc / dock-hdmi）接线；演练前重启 Mac 或计算盒，确认计算盒供电与头显唤醒",
		TriggerDefault:   "重启后",
		Expected:         "冷启动后按基础拓扑预期恢复；记录从开机到 Connect 识别的总耗时",
	},
}

var replugTopologyOrder = []string{"A-direct", "dock-usbc", "dock-hdmi", "cold"}

// ReplugRecordRow is the 13-column §8.1 drill record row.
type ReplugRecordRow struct {
	No              int    `json:"no"`
	DateTime        string `json:"date_time"`
	Topology        string `json:"topology"`
	CablePort       string `json:"cable_port"`
	Trigger         string `json:"trigger"`
	USBTree         string `json:"usb_vid_pid_speed"`
	ADB             string `json:"adb_state"`
	ConnectIdentify string `json:"connect_identify"`
	Displays        string `json:"displays"`
	Audio           string `json:"audio"`
	RecoveryAction  string `json:"recovery_action"`
	TotalElapsed    string `json:"total_elapsed"`
	Evidence        string `json:"evidence"`

	// Structured extras for JSON consumers (not extra Markdown columns).
	ConnectIdentified bool  `json:"connect_identified,omitempty"`
	ConnectElapsedMS  int64 `json:"connect_elapsed_ms,omitempty"`
	TotalElapsedMS    int64 `json:"total_elapsed_ms,omitempty"`
}

// ReplugEvent is one JSONL timeline event.
type ReplugEvent struct {
	Type      string           `json:"type"` // run_start | step | row | run_end
	RunID     string           `json:"run_id"`
	Topology  string           `json:"topology"`
	Round     int              `json:"round,omitempty"`
	Step      int              `json:"step,omitempty"`
	StepTitle string           `json:"step_title,omitempty"`
	ElapsedMS int64            `json:"elapsed_ms"`
	Ts        string           `json:"ts"`
	Auto      bool             `json:"auto"`
	Message   string           `json:"message,omitempty"`
	Command   string           `json:"command,omitempty"`
	Snapshots *DrillSnapshots  `json:"snapshots,omitempty"`
	Row       *ReplugRecordRow `json:"row,omitempty"`
	JSONLPath string           `json:"jsonl_path,omitempty"`
	MDPath    string           `json:"markdown_path,omitempty"`
}

// DrillUSBSnapshot is the compact USB snapshot for a drill checkpoint.
type DrillUSBSnapshot struct {
	Available bool        `json:"available"`
	Source    string      `json:"source,omitempty"`
	PICOFound bool        `json:"pico_found"`
	Summary   string      `json:"summary"`
	Devices   []USBDevice `json:"devices,omitempty"`
}

// DrillADBSnapshot is the compact adb snapshot for a drill checkpoint.
type DrillADBSnapshot struct {
	Available bool         `json:"available"`
	State     string       `json:"state"`
	USBState  string       `json:"usb_state,omitempty"`
	Devices   []adb.Device `json:"devices,omitempty"`
}

// DrillSnapshots bundles the four required snapshot planes at a checkpoint.
type DrillSnapshots struct {
	CollectedAt string             `json:"collected_at"`
	Checkpoint  string             `json:"checkpoint"` // baseline|after_unplug|after_replug|acceptance
	USB         *DrillUSBSnapshot  `json:"usb"`
	ADB         *DrillADBSnapshot  `json:"adb"`
	Display     *AggregateSnapshot `json:"display"`
	Audio       *AggregateSnapshot `json:"audio"`
}

// ReplugDrillSummary is the run summary.
type ReplugDrillSummary struct {
	RoundsCompleted int `json:"rounds_completed"`
	RowsWritten     int `json:"rows_written"`
	JSONLEvents     int `json:"jsonl_events"`
}

// ReplugDrillReport is the `spacepro mac replug-drill --json` data payload.
type ReplugDrillReport struct {
	GeneratedAt  string             `json:"generated_at"`
	Tool         string             `json:"tool"`
	Topology     ReplugTopology     `json:"topology"`
	Rounds       int                `json:"rounds"`
	TTY          bool               `json:"tty"`
	JSONLPath    string             `json:"jsonl_path,omitempty"`
	MarkdownPath string             `json:"markdown_path,omitempty"`
	Rows         []ReplugRecordRow  `json:"rows"`
	Events       []ReplugEvent      `json:"events"`
	Summary      ReplugDrillSummary `json:"summary"`
}

// drillStep is one of the nine §3 standard recovery sequence steps.
type drillStep struct {
	N          int
	Title      string
	Detail     string
	Cmd        string
	Risk       string
	WaitSec    int
	Checkpoint string // baseline|after_unplug|after_replug|acceptance
}

var replugSteps = []drillStep{
	{N: 1, Title: "确认头显侧在线", Detail: "计算盒开机、头显唤醒（戴上或靠近触发佩戴传感器）；电量过低先接供电，低电量可能降刷/条纹。", Checkpoint: "baseline"},
	{N: 2, Title: "退出 Mac 端 PICO Connect", Detail: "在 PICO Connect 窗口按 Cmd+Q（只关窗口不算退出）；可选确认服务进程。", Cmd: `pgrep -fl "PICO Connect.app|/ps_server"`, Risk: "read-only"},
	{N: 3, Title: "（可选）重置 adb", Detail: "排查 ADB 识别时执行；不影响 PICO Connect 自身 CSP 通道。", Cmd: "adb kill-server", Risk: "reversible"},
	{N: 4, Title: "拔线", Detail: "A 拓扑拔 Mac 端 C 线；B 拓扑拔 Mac→坞的 USB-C 数据线（HDMI/DP 视频线按需保留）。不要拔坞→计算盒专用线，不要在串流负载中插拔坞供电口。", Checkpoint: "after_unplug"},
	{N: 5, Title: "等待 5–10 秒让 USB 总线复位", Detail: "不要省略等待。", WaitSec: 8},
	{N: 6, Title: "检查线缆与端口", Detail: "确认是全功能数据线；C 头插入 Mac 后置雷雳 5 口；若该线有单面导通史（停在 480 Mb/s），把 USB-C 插头旋转 180° 重插。"},
	{N: 7, Title: "重插并授权", Detail: "插好后戴上头显；若弹出「允许 USB 调试吗？」，勾选「一律允许使用这台计算机进行调试」并确定。", Checkpoint: "after_replug"},
	{N: 8, Title: "启动 PICO Connect 并等待重建", Detail: "打开 App，等待设备列表出现；首次枚举后再等 30–60 秒让虚拟屏重建；刚切换坞输入档总等待延长到 3 分钟（现场 116–235 秒三屏重建）。"},
	{N: 9, Title: "验收三件套", Detail: "adb devices -l 应见 PB3110**** 状态 device；display-check 枚举 PICO Streaming Display；system_profiler/ioreg 见 VID 0x2d40 与协商速率。", Cmd: "spacepro mac display-check --json", Risk: "read-only", Checkpoint: "acceptance"},
}

const recordTableTitle = "# PICO Space Pro Mac 拔插恢复演练记录表（13 列，对应 MAC_CONNECTION_TROUBLESHOOTING.md §8.1）\n\n" +
	"> 填写纪律：序列号只写 `PB3110****`，IP 只写文档地址 `192.0.2.x`，不写 Wi-Fi 名称/密码、本机绝对路径或邮箱。建议至少 6 次演练：A 直连 2 次（含 1 次换线/换口）、B-USB-C 2 次、B-HDMI 1 次、冷恢复 1 次。\n\n"

var recordTableHeaders = []string{
	"#", "日期时间", "拓扑/坞输入档", "线缆与 Mac 端口", "触发场景",
	"USB 树结果（VID/PID/速率）", "adb devices 结果", "Connect 识别（是/否；约耗时）",
	"虚拟屏（数量；分辨率@刷新率）", "音频设备", "关键恢复动作", "恢复总耗时", "备注/证据文件",
}

// RenderRecordTable renders the 13-column Markdown table (header + separator + rows).
func RenderRecordTable(rows []ReplugRecordRow) string {
	var b strings.Builder
	b.WriteString("| " + strings.Join(recordTableHeaders, " | ") + " |\n")
	seps := make([]string, len(recordTableHeaders))
	for i := range seps {
		seps[i] = "---"
	}
	b.WriteString("| " + strings.Join(seps, " | ") + " |\n")
	for _, r := range rows {
		b.WriteString(RenderRecordRowLine(r) + "\n")
	}
	return b.String()
}

// RenderRecordRowLine renders one 13-column table row.
func RenderRecordRowLine(r ReplugRecordRow) string {
	cells := []string{
		strconv.Itoa(r.No),
		r.DateTime,
		r.Topology,
		r.CablePort,
		r.Trigger,
		r.USBTree,
		r.ADB,
		r.ConnectIdentify,
		r.Displays,
		r.Audio,
		r.RecoveryAction,
		r.TotalElapsed,
		r.Evidence,
	}
	for i, c := range cells {
		cells[i] = mdCell(c)
	}
	return "| " + strings.Join(cells, " | ") + " |"
}

var markdownRowNoRe = regexp.MustCompile(`^\|\s*(\d+)\s*\|`)

func countMarkdownDataRows(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	n := 0
	for _, line := range strings.Split(string(data), "\n") {
		if markdownRowNoRe.MatchString(line) {
			n++
		}
	}
	return n
}

func appendJSONLEvents(path string, events []ReplugEvent) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	for _, ev := range events {
		redacted := cli.RedactValue(ev)
		b, err := json.Marshal(redacted)
		if err != nil {
			return err
		}
		if _, err := f.Write(append(b, '\n')); err != nil {
			return err
		}
	}
	return nil
}

// appendMarkdownRows creates the cumulative 13-column table on first run or
// appends only new row lines on subsequent runs.
func appendMarkdownRows(path string, rows []ReplugRecordRow) error {
	info, err := os.Stat(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	exists := err == nil && !info.IsDir() && info.Size() > 0
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if !exists {
		if _, err := f.WriteString(recordTableTitle); err != nil {
			return err
		}
		if _, err := f.WriteString(RenderRecordTable(rows)); err != nil {
			return err
		}
		return nil
	}
	for _, r := range rows {
		if _, err := f.WriteString(RenderRecordRowLine(r) + "\n"); err != nil {
			return err
		}
	}
	return nil
}

func newReplugDrillCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		topology string
		rounds   int
		outDir   string
	)
	cmd := &cobra.Command{
		Use:   "replug-drill",
		Short: "Guided Mac↔PICO Space Pro replug recovery drill with timed 9-step sequence, USB/adb/display/audio snapshots, JSONL timeline and 13-column Markdown record table",
		Long: `replug-drill turns docs/MAC_CONNECTION_TROUBLESHOOTING.md §3 (nine-step recovery
sequence) and §8.1 (13-column drill record) into a structured exercise.

TTY (interactive): prints each of the nine steps, times your confirmation per step,
and snapshots USB/adb/display/audio at checkpoints. Non-TTY (agents/CI): walks the
same sequence automatically and snapshots at baseline / after-unplug / after-replug /
acceptance checkpoints.

All device/host collection is read-only; the tool never unplugs anything or runs
mutating adb/settings commands itself. With --out DIR it appends replug-drill.jsonl
and maintains the cumulative replug-drill-records.md 13-column table.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			topo, ok := replugTopologies[topology]
			if !ok {
				return cli.ValidationError("INVALID_TOPOLOGY",
					fmt.Sprintf("--topology must be one of %s, got %q", strings.Join(replugTopologyOrder, "|"), topology)).
					WithRemediation("Choose A-direct (Mac direct to compute box), dock-usbc (dock USB-C档), dock-hdmi (dock HDMI档), or cold (post-restart recovery).")
			}
			if rounds < 1 || rounds > 50 {
				return cli.ValidationError("INVALID_ROUNDS", fmt.Sprintf("--rounds must be between 1 and 50, got %d", rounds))
			}
			report, err := runReplugDrill(cmd.Context(), app, hooks, topo, rounds, outDir)
			if err != nil {
				return err
			}
			return app.WriteResult(cmd, nil, report, report.RenderHuman)
		},
	}
	cmd.Flags().StringVar(&topology, "topology", "", "Drill topology: A-direct | dock-usbc | dock-hdmi | cold (required)")
	cmd.Flags().IntVar(&rounds, "rounds", 1, "Number of drill rounds to record (doc recommends at least 6 across topologies)")
	cmd.Flags().StringVar(&outDir, "out", "", "Directory for replug-drill.jsonl (append) and replug-drill-records.md (cumulative 13-column table)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func runReplugDrill(ctx context.Context, app *cli.App, hooks Hooks, topo ReplugTopology, rounds int, outDir string) (*ReplugDrillReport, error) {
	now := hooks.now()
	tty := app.IsStdinTTY != nil && app.IsStdinTTY()
	runID := "run-" + now.Format("20060102T150405.000000000")
	report := &ReplugDrillReport{
		GeneratedAt: now.UTC().Format(time.RFC3339),
		Tool:        replugDrillTool,
		Topology:    topo,
		Rounds:      rounds,
		TTY:         tty,
		Rows:        []ReplugRecordRow{},
		Events:      []ReplugEvent{},
	}

	jsonlPath, mdPath := "", ""
	if strings.TrimSpace(outDir) != "" {
		if err := hooks.mkdirAll(outDir, 0o755); err != nil {
			return nil, cli.RuntimeError("DRILL_OUT_MKDIR_FAILED", "cannot create --out directory: "+err.Error(), err)
		}
		jsonlPath = filepath.Join(outDir, "replug-drill.jsonl")
		mdPath = filepath.Join(outDir, "replug-drill-records.md")
		report.JSONLPath = jsonlPath
		report.MarkdownPath = mdPath
	}

	startEvent := ReplugEvent{
		Type: "run_start", RunID: runID, Topology: topo.ID, Ts: hooks.now().Format(time.RFC3339),
		Auto: !tty, Message: fmt.Sprintf("drill start topology=%s rounds=%d tty=%v", topo.ID, rounds, tty),
		JSONLPath: jsonlPath, MDPath: mdPath,
	}
	report.Events = append(report.Events, startEvent)
	if jsonlPath != "" {
		if err := appendJSONLEvents(jsonlPath, []ReplugEvent{startEvent}); err != nil {
			return nil, cli.RuntimeError("DRILL_JSONL_WRITE_FAILED", err.Error(), err)
		}
	}

	existingRows := 0
	if mdPath != "" {
		existingRows = countMarkdownDataRows(mdPath)
	}

	prompter := newDrillPrompter(app)
	for round := 1; round <= rounds; round++ {
		var row ReplugRecordRow
		var events []ReplugEvent
		var err error
		if tty {
			row, events, err = runDrillRoundTTY(ctx, app, hooks, prompter, runID, topo, round)
		} else {
			row, events, err = runDrillRoundAuto(ctx, app, hooks, runID, topo, round)
		}
		if err != nil {
			return nil, err
		}
		row.No = existingRows + round
		row.DateTime = hooks.now().Format("2006-01-02 15:04 MST")
		report.Rows = append(report.Rows, row)
		report.Events = append(report.Events, events...)

		rowEvent := ReplugEvent{
			Type: "row", RunID: runID, Topology: topo.ID, Round: round,
			Ts: hooks.now().Format(time.RFC3339), Auto: !tty, Row: &row,
		}
		report.Events = append(report.Events, rowEvent)
		eventsToWrite := append(append([]ReplugEvent{}, events...), rowEvent)
		if jsonlPath != "" {
			if err := appendJSONLEvents(jsonlPath, eventsToWrite); err != nil {
				return nil, cli.RuntimeError("DRILL_JSONL_WRITE_FAILED", err.Error(), err)
			}
		}
		if mdPath != "" {
			if err := appendMarkdownRows(mdPath, []ReplugRecordRow{row}); err != nil {
				return nil, cli.RuntimeError("DRILL_MD_WRITE_FAILED", err.Error(), err)
			}
		}
	}

	endEvent := ReplugEvent{
		Type: "run_end", RunID: runID, Topology: topo.ID, Ts: hooks.now().Format(time.RFC3339),
		Auto: !tty, Message: fmt.Sprintf("drill complete rows=%d", rounds),
		JSONLPath: jsonlPath, MDPath: mdPath,
	}
	report.Events = append(report.Events, endEvent)
	if jsonlPath != "" {
		if err := appendJSONLEvents(jsonlPath, []ReplugEvent{endEvent}); err != nil {
			return nil, cli.RuntimeError("DRILL_JSONL_WRITE_FAILED", err.Error(), err)
		}
	}
	report.Summary = ReplugDrillSummary{RoundsCompleted: rounds, RowsWritten: len(report.Rows), JSONLEvents: len(report.Events)}
	return report, nil
}

type drillPrompter struct {
	reader *bufio.Reader
	out    io.Writer
}

func newDrillPrompter(app *cli.App) *drillPrompter {
	out := app.Out
	if app.IsJSON() {
		out = app.ErrOut // keep stdout a pure JSON Envelope in --json TTY sessions
	}
	return &drillPrompter{reader: bufio.NewReader(app.In), out: out}
}

// ask prints a prompt and returns the trimmed answer (EOF -> empty).
func (p *drillPrompter) ask(format string, args ...any) string {
	fmt.Fprintf(p.out, format, args...)
	line, err := p.reader.ReadString('\n')
	if err != nil && line == "" {
		return ""
	}
	return strings.TrimSpace(line)
}

func runDrillRoundAuto(ctx context.Context, app *cli.App, hooks Hooks, runID string, topo ReplugTopology, round int) (ReplugRecordRow, []ReplugEvent, error) {
	events := []ReplugEvent{}
	roundStart := time.Now()
	var acceptance *DrillSnapshots
	var connectElapsed int64
	connectIdentified := false

	for _, step := range replugSteps {
		t0 := time.Now()
		ev := ReplugEvent{
			Type: "step", RunID: runID, Topology: topo.ID, Round: round, Step: step.N,
			StepTitle: step.Title, Ts: hooks.now().Format(time.RFC3339), Auto: true,
			Message: step.Detail, Command: step.Cmd,
		}
		if step.WaitSec > 0 {
			_ = hooks.sleep(ctx, time.Duration(step.WaitSec)*time.Second)
		}
		if step.Checkpoint != "" {
			snaps := takeDrillSnapshots(ctx, app, hooks, step.Checkpoint)
			ev.Snapshots = snaps
			if step.Checkpoint == "acceptance" {
				acceptance = snaps
				connectIdentified = drillConnectIdentified(snaps)
			}
		}
		ev.ElapsedMS = time.Since(t0).Milliseconds()
		events = append(events, ev)
	}
	totalMS := time.Since(roundStart).Milliseconds()

	row := buildRecordRow(topo, round, hooks.now(), acceptance, ReplugRowInput{
		CablePort: topo.CablePortDefault, Trigger: topo.TriggerDefault,
		RecoveryAction:    "按 §3 九步标准序列自动快照（物理拔插由操作者/Agent 执行）",
		Evidence:          "replug-drill.jsonl 本轮 step/snapshot 事件",
		ConnectIdentified: connectIdentified, ConnectElapsedMS: connectElapsed,
		TotalElapsedMS: totalMS, Auto: true,
	})
	return row, events, nil
}

func runDrillRoundTTY(ctx context.Context, app *cli.App, hooks Hooks, p *drillPrompter, runID string, topo ReplugTopology, round int) (ReplugRecordRow, []ReplugEvent, error) {
	events := []ReplugEvent{}
	roundStart := time.Now()
	fmt.Fprintf(p.out, "\n===== 演练第 %d 轮 · %s =====\n", round, topo.Title)
	fmt.Fprintf(p.out, "拓扑预期：%s\n", topo.Expected)

	cable := topo.CablePortDefault
	trigger := topo.TriggerDefault
	if ans := p.ask("线缆与 Mac 端口备注（回车用默认：%s）: ", truncateRunes(cable, 60)); ans != "" {
		cable = ans
	}
	if ans := p.ask("触发场景（回车=%s；可填 故障恢复/重启后 等）: ", trigger); ans != "" {
		trigger = ans
	}

	var acceptance *DrillSnapshots
	connectIdentified := false
	var connectElapsedMS int64

	for _, step := range replugSteps {
		t0 := time.Now()
		fmt.Fprintf(p.out, "\n[步骤 %d/9] %s\n", step.N, step.Title)
		fmt.Fprintf(p.out, "  %s\n", step.Detail)
		if step.Cmd != "" {
			fmt.Fprintf(p.out, "  建议命令（%s）: %s\n", step.Risk, step.Cmd)
		}
		answer := p.ask("  完成本步后按回车继续（输入 n 标记未完成）: ")
		stepMS := time.Since(t0).Milliseconds()

		ev := ReplugEvent{
			Type: "step", RunID: runID, Topology: topo.ID, Round: round, Step: step.N,
			StepTitle: step.Title, ElapsedMS: stepMS, Ts: hooks.now().Format(time.RFC3339), Auto: false,
			Message: step.Detail, Command: step.Cmd,
		}
		if strings.EqualFold(strings.TrimSpace(answer), "n") {
			ev.Message += "；操作者标记本步未完成"
		}
		if step.N == 8 {
			connectElapsedMS = stepMS
			connectIdentified = !strings.EqualFold(strings.TrimSpace(answer), "n")
		}
		if step.Checkpoint != "" {
			snaps := takeDrillSnapshots(ctx, app, hooks, step.Checkpoint)
			ev.Snapshots = snaps
			printSnapshotBrief(p.out, snaps)
			if step.Checkpoint == "acceptance" {
				acceptance = snaps
				if !connectIdentified {
					connectIdentified = drillConnectIdentified(snaps)
				}
			}
		}
		events = append(events, ev)
	}

	action := p.ask("\n关键恢复动作（回车=按 §3 标准序列恢复）: ")
	if action == "" {
		action = "按 §3 九步标准序列完成拔插与授权"
	}
	evidence := p.ask("证据文件/备注（回车留空，将记录 JSONL 事件）: ")
	if evidence == "" {
		evidence = "replug-drill.jsonl 本轮事件与快照"
	}
	totalMS := time.Since(roundStart).Milliseconds()

	row := buildRecordRow(topo, round, hooks.now(), acceptance, ReplugRowInput{
		CablePort: cable, Trigger: trigger, RecoveryAction: action, Evidence: evidence,
		ConnectIdentified: connectIdentified, ConnectElapsedMS: connectElapsedMS,
		TotalElapsedMS: totalMS, Auto: false,
	})
	return row, events, nil
}

// ReplugRowInput carries the timing/override inputs for row construction.
type ReplugRowInput struct {
	CablePort         string
	Trigger           string
	RecoveryAction    string
	Evidence          string
	ConnectIdentified bool
	ConnectElapsedMS  int64
	TotalElapsedMS    int64
	Auto              bool
}

func buildRecordRow(topo ReplugTopology, round int, now time.Time, snaps *DrillSnapshots, in ReplugRowInput) ReplugRecordRow {
	row := ReplugRecordRow{
		No:                round,
		DateTime:          now.Format("2006-01-02 15:04 MST"),
		Topology:          topo.Label,
		CablePort:         in.CablePort,
		Trigger:           in.Trigger,
		USBTree:           "快照缺失",
		ADB:               "快照缺失",
		ConnectIdentify:   "未计时",
		Displays:          "快照缺失",
		Audio:             "快照缺失",
		RecoveryAction:    in.RecoveryAction,
		TotalElapsed:      formatDurationMS(in.TotalElapsedMS),
		Evidence:          in.Evidence,
		ConnectIdentified: in.ConnectIdentified,
		ConnectElapsedMS:  in.ConnectElapsedMS,
		TotalElapsedMS:    in.TotalElapsedMS,
	}
	if snaps != nil {
		row.USBTree = cli.RedactString(usbSnapshotCell(snaps.USB))
		row.ADB = cli.RedactString(adbSnapshotCell(snaps.ADB))
		row.Displays = displaySnapshotCell(snaps.Display)
		row.Audio = audioSnapshotCell(snaps.Audio)
	}
	if in.Auto {
		if in.ConnectIdentified {
			row.ConnectIdentify = "是（非 TTY 自动快照判定，未人工计时）"
		} else {
			row.ConnectIdentify = "否（自动快照未见 Connect/设备证据）"
		}
	} else {
		if in.ConnectIdentified {
			row.ConnectIdentify = fmt.Sprintf("是；步骤 8 计时约 %s", formatDurationMS(in.ConnectElapsedMS))
		} else {
			row.ConnectIdentify = "否（操作者标记未识别）"
		}
	}
	return row
}

func formatDurationMS(ms int64) string {
	if ms <= 0 {
		return "0s"
	}
	d := time.Duration(ms) * time.Millisecond
	if d < time.Second {
		return fmt.Sprintf("%dms", ms)
	}
	return d.Round(time.Second).String()
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func takeDrillSnapshots(ctx context.Context, app *cli.App, hooks Hooks, checkpoint string) *DrillSnapshots {
	snaps := &DrillSnapshots{CollectedAt: hooks.now().Format(time.RFC3339), Checkpoint: checkpoint}

	usb := collectUSB(ctx, app)
	us := &DrillUSBSnapshot{Available: usb.Available, Source: usb.Source, Devices: usb.AllDevices}
	if usb.Available {
		us.PICOFound = len(usb.PICODevices) > 0
		us.Summary = usbCellFromCollection(usb)
	} else {
		us.Summary = "USB 采集不可用：" + usb.Error
	}
	snaps.USB = us

	adbSnap := &DrillADBSnapshot{}
	if _, err := app.Runner.LookPath("adb"); err == nil {
		adbSnap.Available = true
		if res, rerr := app.Runner.Run(ctx, "adb", "devices", "-l"); rerr == nil && res.ExitCode == 0 {
			adbSnap.Devices = adb.ParseDevicesOutput(res.Stdout)
			adbSnap.State = classifyADBState(adbSnap.Devices)
			for _, d := range adbSnap.Devices {
				if d.Transport == "usb" && adbSnap.USBState == "" {
					adbSnap.USBState = d.State
				}
			}
		} else {
			adbSnap.State = "unavailable"
		}
	} else {
		adbSnap.State = "unavailable"
	}
	snaps.ADB = adbSnap

	snaps.Display = runAggregate(ctx, app, "display-check", []string{"mac", "display-check"})
	snaps.Audio = runAggregate(ctx, app, "audio-guard", []string{"mac", "audio-guard", "audit"})
	return snaps
}

func classifyADBState(devs []adb.Device) string {
	if len(devs) == 0 {
		return "none"
	}
	states := map[string]int{}
	for _, d := range devs {
		states[d.State]++
	}
	if len(states) == 1 {
		for s := range states {
			return s
		}
	}
	return "mixed"
}

func usbCellFromCollection(u USBCollection) string {
	if len(u.PICODevices) == 0 {
		return fmt.Sprintf("未见 PICO（来源 %s，%d 节点）", u.Source, u.NodeCount)
	}
	parts := []string{}
	for _, d := range u.PICODevices {
		parts = append(parts, fmt.Sprintf("见 PICO VID=%s PID=%s 速率=%s 接口[%s]",
			d.VIDHex, d.PIDHex, d.SpeedLabel, interfaceKinds(d)))
	}
	return strings.Join(parts, "；")
}

func usbSnapshotCell(u *DrillUSBSnapshot) string {
	if u == nil {
		return "USB 快照缺失"
	}
	return u.Summary
}

func adbSnapshotCell(a *DrillADBSnapshot) string {
	if a == nil {
		return "adb 快照缺失"
	}
	if !a.Available {
		return "adb 不在 PATH"
	}
	if len(a.Devices) == 0 {
		return "列表为空"
	}
	cells := []string{}
	for _, d := range a.Devices {
		cells = append(cells, fmt.Sprintf("%s:%s/%s", cli.RedactString(d.Serial), d.State, d.Transport))
	}
	return fmt.Sprintf("state=%s usb=%s [%s]", a.State, a.USBState, strings.Join(cells, ", "))
}

func displaySnapshotCell(s *AggregateSnapshot) string {
	if s == nil || !s.Ran || s.Display == nil {
		return "display-check 不可用"
	}
	d := s.Display
	if d.PICOCount > 0 {
		modes := []string{}
		for _, item := range d.Displays {
			if item.Kind == "pico_virtual" {
				hz := ""
				if item.RefreshHz > 0 {
					hz = fmt.Sprintf("@%gHz", item.RefreshHz)
				}
				modes = append(modes, item.Pixels.String()+hz)
			}
		}
		return fmt.Sprintf("%d 块 PICO Streaming Display（%s）；status=%s", d.PICOCount, strings.Join(modes, ", "), d.Status)
	}
	return fmt.Sprintf("无 PICO 虚拟屏；status=%s", d.Status)
}

func audioSnapshotCell(s *AggregateSnapshot) string {
	if s == nil || !s.Ran || s.Audio == nil {
		return "audio-guard 不可用"
	}
	return s.Audio.Summary
}

func drillConnectIdentified(snaps *DrillSnapshots) bool {
	if snaps == nil {
		return false
	}
	if snaps.ADB != nil {
		for _, d := range snaps.ADB.Devices {
			if d.Transport == "usb" && d.State == "device" {
				return true
			}
		}
	}
	if snaps.Display != nil && snaps.Display.Display != nil && snaps.Display.Display.PICOCount > 0 {
		return true
	}
	return false
}

func printSnapshotBrief(w io.Writer, snaps *DrillSnapshots) {
	if snaps == nil {
		return
	}
	fmt.Fprintf(w, "  [快照 %s] USB: %s\n", snaps.Checkpoint, oneLine(usbSnapshotCell(snaps.USB), 120))
	fmt.Fprintf(w, "  [快照 %s] ADB: %s\n", snaps.Checkpoint, oneLine(adbSnapshotCell(snaps.ADB), 120))
	fmt.Fprintf(w, "  [快照 %s] 显示: %s\n", snaps.Checkpoint, oneLine(displaySnapshotCell(snaps.Display), 120))
	fmt.Fprintf(w, "  [快照 %s] 音频: %s\n", snaps.Checkpoint, oneLine(audioSnapshotCell(snaps.Audio), 120))
}

// RenderHuman renders the drill report as a compact terminal summary plus the
// full 13-column record table.
func (r *ReplugDrillReport) RenderHuman(w io.Writer, color bool) {
	cli.PrintHeader(w, "拔插恢复演练 · mac-replug-drill", color)
	cli.PrintKV(w, "拓扑", r.Topology.ID+" ("+r.Topology.Label+")")
	cli.PrintKV(w, "模式", map[bool]string{true: "TTY 交互式引导计时", false: "非 TTY 按序列自动快照"}[r.TTY])
	cli.PrintKV(w, "轮数", strconv.Itoa(r.Rounds))
	if r.JSONLPath != "" {
		cli.PrintKV(w, "JSONL", r.JSONLPath)
		cli.PrintKV(w, "记录表", r.MarkdownPath)
	}
	fmt.Fprintln(w)
	rows := make([][]string, 0, len(r.Rows))
	for _, row := range r.Rows {
		rows = append(rows, []string{
			strconv.Itoa(row.No), row.DateTime, row.Topology,
			oneLine(row.CablePort, 30), oneLine(row.USBTree, 40), oneLine(row.ADB, 30),
			oneLine(row.ConnectIdentify, 24), oneLine(row.Displays, 34), oneLine(row.Audio, 28),
			oneLine(row.RecoveryAction, 28), row.TotalElapsed, oneLine(row.Evidence, 24),
		})
	}
	cli.PrintTable(w, []string{"#", "时间", "拓扑", "线缆/端口", "USB", "ADB", "Connect", "虚拟屏", "音频", "恢复动作", "总耗时", "证据"}, rows)
	fmt.Fprintln(w)
	cli.PrintHint(w, "完整 13 列 Markdown 表与 JSONL 时间线见 --out 目录；演练纪律与通过标准见 docs/MAC_CONNECTION_TROUBLESHOOTING.md §8.3。", color)
}
