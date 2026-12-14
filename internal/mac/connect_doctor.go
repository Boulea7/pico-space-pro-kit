package mac

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// ConnectDoctor constants and JSON contract (see workflow spec mac-connect-doctor variant a).
const (
	connectDoctorTool = "mac-connect-doctor"
	connectDoctorDoc  = "docs/MAC_CONNECTION_TROUBLESHOOTING.md"

	checkOK      = "ok"
	checkWarn    = "warn"
	checkFail    = "fail"
	checkUnknown = "unknown"
	checkSkipped = "skipped"

	severityFail = "fail"
	severityWarn = "warn"
	severityInfo = "info"
)

// DoctorNextStep is one recommended action attached to a check or branch.
type DoctorNextStep struct {
	Cmd  string `json:"cmd"`
	Why  string `json:"why"`
	Risk string `json:"risk"` // read-only | reversible | manual
}

// DoctorCheck is one collected evidence item in the JSON report.
type DoctorCheck struct {
	ID              string           `json:"id"`
	Title           string           `json:"title"`
	Status          string           `json:"status"` // ok|warn|fail|unknown|skipped
	Command         string           `json:"command,omitempty"`
	EvidenceSummary string           `json:"evidence_summary"`
	BranchID        string           `json:"branch_id,omitempty"`
	NextSteps       []DoctorNextStep `json:"next_steps,omitempty"`
	Evidence        any              `json:"evidence,omitempty"`
}

// DoctorBranch is one of the seven §4 symptom branches B1..B7.
type DoctorBranch struct {
	ID         string           `json:"id"`
	Symptom    string           `json:"symptom"`
	Matched    bool             `json:"matched"`
	Confidence string           `json:"confidence,omitempty"` // high|medium|low
	Severity   string           `json:"severity,omitempty"`   // fail|warn|info
	DocRef     string           `json:"doc_ref"`
	Reason     string           `json:"reason,omitempty"`
	Reasons    []string         `json:"reasons,omitempty"`
	NextSteps  []DoctorNextStep `json:"next_steps,omitempty"`
}

// DoctorVerdict is the aggregate triage conclusion.
type DoctorVerdict struct {
	Level           string   `json:"level"` // ok|warn|fail
	MatchedBranches []string `json:"matched_branches"`
	CollectorHealth string   `json:"collector_health"` // full|partial|unavailable
	Summary         string   `json:"summary"`
}

// DoctorRemediation is an ordered actionable recommendation.
type DoctorRemediation struct {
	Priority int    `json:"priority"`
	BranchID string `json:"branch_id,omitempty"`
	Action   string `json:"action"`
	Cmd      string `json:"cmd,omitempty"`
	Risk     string `json:"risk"`
	DocRef   string `json:"doc_ref"`
}

// DoctorHost is the host baseline.
type DoctorHost struct {
	MacOSVersion string `json:"macos_version,omitempty"`
	Arch         string `json:"arch,omitempty"`
}

// ConnectDoctorReport is the `spacepro mac connect-doctor` JSON data payload.
type ConnectDoctorReport struct {
	GeneratedAt     string              `json:"generated_at"`
	Tool            string              `json:"tool"`
	DocRef          string              `json:"doc_ref"`
	Host            DoctorHost          `json:"host"`
	NoADB           bool                `json:"no_adb,omitempty"`
	Checks          []DoctorCheck       `json:"checks"`
	Branches        []DoctorBranch      `json:"branches"`
	Verdict         DoctorVerdict       `json:"verdict"`
	Remediation     []DoctorRemediation `json:"remediation"`
	Artifacts       []string            `json:"artifacts,omitempty"`
	CollectorErrors []string            `json:"collector_errors,omitempty"`
}

type branchCatalogEntry struct {
	ID         string
	Symptom    string
	DocSection string
	Steps      []DoctorNextStep
}

// branchCatalog is the table-driven mapping from the seven §4 symptom rows to
// decision-tree branches B1..B7 (MAC_CONNECTION_TROUBLESHOOTING.md §4/§5).
var branchCatalog = []branchCatalogEntry{
	{
		ID:         "B1",
		Symptom:    "Mac「系统信息 → USB」树里完全没有 Pico/Space Pro，或链路协商停在 480 Mb/s（USB 2.0 误档）",
		DocSection: "§5.1 分支一：Mac 完全识别不到头显（USB 树无 Pico）",
		Steps: []DoctorNextStep{
			{Cmd: "system_profiler SPUSBDataType -json", Why: "查看 USB 树中 PICO VID 0x2d40 的 PID 与协商速率；macOS 27 空 JSON 时用 ioreg 回退。", Risk: "read-only"},
			{Cmd: "ioreg -p IOUSB -l -w0 | grep -i -B2 -A12 pico", Why: "system_profiler 为空时的回退取证，确认 idVendor=11584(0x2d40) 与 UsbLinkSpeed。", Risk: "read-only"},
			{Cmd: "按 docs/MAC_CONNECTION_TROUBLESHOOTING.md §3 执行九步拔插序列（换全功能线、插后置雷雳 5 口、480M 时旋转 C 头 180°）", Why: "排除纯充电线、SuperSpeed 差分对单面导通、前置低带宽口与无源 Hub。", Risk: "manual"},
		},
	},
	{
		ID:         "B2",
		Symptom:    "USB 树有 Pico，但 adb devices 为空 / unauthorized / offline",
		DocSection: "§5.2 分支二：USB 树有设备，但 adb 或 PICO Connect 不认",
		Steps: []DoctorNextStep{
			{Cmd: "adb devices -l", Why: "确认五状态（空/unauthorized/offline/device/多 transport）。", Risk: "read-only"},
			{Cmd: "adb kill-server && adb start-server", Why: "重置 adb server，排除其他工具独占 USB。", Risk: "reversible"},
			{Cmd: "戴上头显，在「允许 USB 调试」弹窗勾选「一律允许」并确定", Why: "unauthorized 是头显侧授权未确认；必要时在开发者选项撤销授权后重插。", Risk: "manual"},
			{Cmd: "按 §3 重插数据线，观察 PID 是否从 0x00c1 变为 0x00c5 并出现 ADB 接口 ff/42/01", Why: "ADB 接口在开启 USB 调试并授权后才出现。", Risk: "manual"},
		},
	},
	{
		ID:         "B3",
		Symptom:    "adb 能看到头显，但 PICO Connect 设备列表为空/连不上（版本错轨、防火墙拦截、TCC 权限、PDC 互斥、进程异常）",
		DocSection: "§5.3 分支三：PICO Connect 看不到设备 / 连不上",
		Steps: []DoctorNextStep{
			{Cmd: "adb -s <serial> shell dumpsys package com.picovr.picostreamassistant | grep -E 'versionName|versionCode'", Why: "核对头显端互联应用与 Mac Connect 同属 20.6.x 轨道；多 transport 必须 -s。", Risk: "read-only"},
			{Cmd: "/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate && /usr/libexec/ApplicationFirewall/socketfilterfw --listapps | grep -i -A1 pico", Why: "确认防火墙未拦截 PICO Connect 与 ps_server 传入连接。", Risk: "read-only"},
			{Cmd: "在系统设置 → 隐私与安全性核对屏幕录制/麦克风/辅助功能/本地网络四项权限", Why: "权限缺失是「App 能开但看不到/采不到」的常见静默原因。", Risk: "manual"},
			{Cmd: "Cmd+Q 退出 PICO Connect 后重新打开；必要时 pkill -f 'PICO Streaming Service'（重开 App 会重新拉起）", Why: "重启 Connect 会话与 ps_server。", Risk: "reversible"},
			{Cmd: "彻底退出 PICO Developer Center 1.5.1 与其他 scrcpy/PicoCast 会话", Why: "PDC 与 Connect 争抢同一 ps_server 句柄，并发导致断连。", Risk: "manual"},
		},
	},
	{
		ID:         "B4",
		Symptom:    "PICO Connect 能连，但 Mac 只有 1–2 块 PICO Streaming Display，头显里屏数不对",
		DocSection: "§5.4 分支四：只有两块屏 / 第三块虚拟屏开不出",
		Steps: []DoctorNextStep{
			{Cmd: "spacepro mac display-check --json", Why: "区分 Mac 枚举层（应有 3 块 PICO Streaming Display）与头显订阅层。", Risk: "read-only"},
			{Cmd: "spacepro mac display-check --stream-status --json", Why: "查看每块屏 start/accept/fail/stop 与三屏分配上限标记。", Risk: "read-only"},
			{Cmd: "在坞上切到 USB-C 档并等待满 3 分钟重建后再数屏；系统设置 → 显示器把 PICO Streaming Display 设为扩展桌面", Why: "HDMI 档现场为 1 物理 4K30 + 2 虚拟 4K90；USB-C 档目标 3 块 4K90；官方上限三屏，勿反复点「添加屏幕」。", Risk: "manual"},
		},
	},
	{
		ID:         "B5",
		Symptom:    "系统设置 → 声音里没有 PICO 虚拟扬声器/麦克风，或外接 USB 麦突然无声/被静音",
		DocSection: "§5.5 分支五：音频设备缺失或音频异常",
		Steps: []DoctorNextStep{
			{Cmd: "spacepro mac audio-guard audit --prefer-mic \"<你的 USB 麦名>\" --json", Why: "审计 settings.json changeDefaultMic、CoreAudio 默认输入与静音状态。", Risk: "read-only"},
			{Cmd: "若缺 PICO 虚拟音频设备：按 §7 重装 PICO Connect 并重启 Mac（重装会装两个 HAL 驱动）", Why: "HAL 驱动未装好/更新后未加载时声音列表无 PICO 设备。", Risk: "manual"},
			{Cmd: "在 PICO Connect 界面关闭「自动切换默认麦克风」，或运行 spacepro mac audio-guard install --prefer-mic \"<麦名>\" --fix-pico-settings --confirm", Why: "changeDefaultMic=true 会在重连时把默认输入切到 PICO 虚拟麦并硬件静音外接麦。", Risk: "reversible"},
		},
	},
	{
		ID:         "B6",
		Symptom:    "无线模式下 Connect 找不到设备而 USB 正常（频段/本地网络/防火墙/TUN 代理/AP 隔离）",
		DocSection: "§4 症状表第 6 行 + §5.3 第 5 步 + §6",
		Steps: []DoctorNextStep{
			{Cmd: "spacepro wireless status --json", Why: "查看头显 Wi-Fi 频段（优先 5/6 GHz）、链路速率与 ADB 无线端口。", Risk: "read-only"},
			{Cmd: "ping <headset-ip>", Why: "只读连通性测试；No route to host 可能是本地网络隐私墙或 AP 隔离。", Risk: "read-only"},
			{Cmd: "临时关闭代理/VPN 的 TUN 模式或确认局域网网段直连；关闭路由器 AP/客户端隔离", Why: "VPN/TUN 与 AP 隔离会拦截 UDP 发现。", Risk: "manual"},
			{Cmd: "在系统设置 → 隐私与安全性 → 本地网络确认 PICO Connect 已开启", Why: "无线发现与 LAN TCP 通道的必填权限。", Risk: "manual"},
		},
	},
	{
		ID:         "B7",
		Symptom:    "切坞输入档后短暂黑屏/显示列表为空（重建期正常现象）",
		DocSection: "§2.2 坞三档实测 + §3 第 8 步",
		Steps: []DoctorNextStep{
			{Cmd: "等待满 3 分钟（现场重建 46–235 秒：46–48s 列表空 → 约 48s 临时 1080p60 → 116s 三屏重建 → 235–362s 稳定 4K90）", Why: "切档后桌面重建期间反复拔插会打断恢复。", Risk: "manual"},
			{Cmd: "spacepro mac display-check --json", Why: "3 分钟后复查屏数与模式。", Risk: "read-only"},
		},
	},
}

// EvaluateDoctor maps the raw evidence bundle to checks, seven branches,
// verdict and remediation. It is pure (no command execution) so the branch
// mapping is fully table-testable with fixtures.
func EvaluateDoctor(c *DoctorCollection, now time.Time) *ConnectDoctorReport {
	r := &ConnectDoctorReport{
		GeneratedAt:     now.UTC().Format(time.RFC3339),
		Tool:            connectDoctorTool,
		DocRef:          connectDoctorDoc,
		Host:            c.Host,
		Checks:          []DoctorCheck{},
		Branches:        buildBranches(),
		Remediation:     []DoctorRemediation{},
		CollectorErrors: append([]string(nil), c.Errors...),
	}
	r.NoADB = c.ADB.Skipped

	branchByID := map[string]*DoctorBranch{}
	for i := range r.Branches {
		branchByID[r.Branches[i].ID] = &r.Branches[i]
	}

	r.Checks = append(r.Checks, checkHost(c))
	r.Checks = append(r.Checks, checkUSB(c, branchByID["B1"]))
	r.Checks = append(r.Checks, checkThunderbolt(c))
	r.Checks = append(r.Checks, checkMacVersions(c, branchByID["B3"]))
	r.Checks = append(r.Checks, checkHeadsetVersion(c, branchByID["B3"]))
	r.Checks = append(r.Checks, checkADB(c, branchByID["B2"]))
	r.Checks = append(r.Checks, checkFirewall(c, branchByID["B3"]))
	r.Checks = append(r.Checks, checkProcesses(c, branchByID["B3"]))
	r.Checks = append(r.Checks, checkCodesign(c))
	r.Checks = append(r.Checks, checkTCC(c, branchByID["B3"]))
	r.Checks = append(r.Checks, checkDisplayAgg(c, branchByID["B4"], branchByID["B7"]))
	r.Checks = append(r.Checks, checkAudioAgg(c, branchByID["B5"]))
	r.Checks = append(r.Checks, checkWirelessAgg(c, branchByID["B6"]))

	matched := []string{}
	// Verdict level is strictly the JSON-contract enum ok|warn|fail. Branch
	// severity "info" (e.g. B7 dock rebuild window) escalates an all-clear
	// verdict to warn but never to fail/exit-1.
	level := checkOK
	for _, b := range r.Branches {
		if !b.Matched {
			continue
		}
		matched = append(matched, b.ID)
		switch b.Severity {
		case severityFail:
			level = checkFail
		case severityWarn:
			if level != checkFail {
				level = checkWarn
			}
		case severityInfo:
			if level == checkOK {
				level = checkWarn
			}
		}
	}
	if len(matched) == 0 {
		level = checkOK
	}
	health := c.CollectorHealth()
	summary := buildVerdictSummary(matched, level, health, c)
	r.Verdict = DoctorVerdict{
		Level:           level,
		MatchedBranches: matched,
		CollectorHealth: health,
		Summary:         summary,
	}
	r.Remediation = buildRemediation(r.Branches)
	return r
}

func buildBranches() []DoctorBranch {
	out := make([]DoctorBranch, 0, len(branchCatalog))
	for _, e := range branchCatalog {
		out = append(out, DoctorBranch{
			ID: e.ID, Symptom: e.Symptom, Matched: false,
			DocRef:    connectDoctorDoc + " " + e.DocSection,
			NextSteps: append([]DoctorNextStep(nil), e.Steps...),
		})
	}
	return out
}

func severityRank(s string) int {
	switch s {
	case severityFail:
		return 3
	case severityWarn:
		return 2
	case severityInfo:
		return 1
	default:
		return 0
	}
}

func buildVerdictSummary(matched []string, level, health string, c *DoctorCollection) string {
	if health == "unavailable" {
		return "采集器整体不可用：未取得任何 macOS/设备证据（可能运行在非 macOS 或系统命令缺失）；请在 macOS 上运行或检查 PATH。"
	}
	if len(matched) == 0 {
		return "未命中 §4 七类症状分支：USB 枚举、三端版本、adb、防火墙/进程/签名与聚合快照均未发现硬性故障；TCC 四项仍需人工核对。"
	}
	return fmt.Sprintf("命中分支 %s（最高级别 %s，采集完整度 %s）；按各分支下一步处理后重跑本命令验收。",
		strings.Join(matched, "、"), level, health)
}

func buildRemediation(branches []DoctorBranch) []DoctorRemediation {
	var out []DoctorRemediation
	prio := 1
	for _, b := range branches {
		if !b.Matched {
			continue
		}
		for i, step := range b.NextSteps {
			if i >= 3 {
				break
			}
			out = append(out, DoctorRemediation{
				Priority: prio, BranchID: b.ID, Action: step.Why,
				Cmd: step.Cmd, Risk: step.Risk, DocRef: b.DocRef,
			})
			prio++
		}
	}
	// Always surface the manual TCC checklist when it could not be read.
	if len(out) == 0 {
		out = append(out, DoctorRemediation{
			Priority: 1, Action: "按 docs/MAC_CONNECTION_TROUBLESHOOTING.md §6 人工核对屏幕录制/麦克风/辅助功能/本地网络四项权限与防火墙。",
			Risk: "manual", DocRef: connectDoctorDoc + " §6",
		})
	}
	return out
}

// --- per-check builders -----------------------------------------------------

func checkHost(c *DoctorCollection) DoctorCheck {
	chk := DoctorCheck{
		ID: "C01", Title: "主机基线：macOS 版本与架构",
		Command:         "sw_vers -productVersion; uname -m",
		Evidence:        c.Host,
		EvidenceSummary: fmt.Sprintf("macOS %s (%s)", c.Host.MacOSVersion, c.Host.Arch),
	}
	if c.HostOK {
		chk.Status = checkOK
	} else {
		chk.Status = checkUnknown
		chk.EvidenceSummary = "无法读取 macOS 版本（sw_vers 不可用）"
	}
	return chk
}

func checkUSB(c *DoctorCollection, b1 *DoctorBranch) DoctorCheck {
	chk := DoctorCheck{
		ID: "C02", Title: "USB 设备树：PICO VID/PID/协商速率/拓扑",
		Command:   "system_profiler SPUSBDataType -json（空树回退 ioreg -p IOUSB -l -w0）",
		BranchID:  "B1",
		Evidence:  c.USB,
		NextSteps: branchSteps("B1"),
	}
	if !c.USB.Available {
		chk.Status = checkUnknown
		chk.EvidenceSummary = "USB 采集器不可用：" + c.USB.Error
		return chk
	}
	if len(c.USB.PICODevices) == 0 {
		chk.Status = checkFail
		chk.EvidenceSummary = fmt.Sprintf("USB 树（来源 %s，解析 %d 个设备节点）未发现 VID 0x2d40 PICO/Space Pro%s",
			c.USB.Source, c.USB.NodeCount, profilerEmptyNote(c.USB.ProfilerEmpty))
		markBranch(b1, true, "high", severityFail, chk.EvidenceSummary)
		return chk
	}
	var summaries []string
	hard480 := false
	for _, d := range c.USB.PICODevices {
		s := fmt.Sprintf("%s VID=%s PID=%s 速率=%s（%s）接口=%s 拓扑=%s",
			d.ProductName, d.VIDHex, d.PIDHex, d.SpeedLabel, d.Source, interfaceKinds(d), d.Topology)
		summaries = append(summaries, s)
		if d.SpeedTier == "high480" {
			hard480 = true
		}
	}
	chk.EvidenceSummary = strings.Join(summaries, " | ")
	if hard480 {
		chk.Status = checkFail
		markBranch(b1, true, "high", severityFail, "PICO USB 链路协商在 480 Mb/s（USB 2.0 误档）："+chk.EvidenceSummary)
	} else {
		chk.Status = checkOK
	}
	return chk
}

func profilerEmptyNote(empty bool) string {
	if empty {
		return "；system_profiler JSON 为空树，已回退 ioreg"
	}
	return ""
}

func interfaceKinds(d USBDevice) string {
	kinds := []string{}
	for _, i := range d.Interfaces {
		kinds = append(kinds, i.Kind+fmt.Sprintf("(%s/%d/%d)", i.ClassHex, i.SubClass, i.Protocol))
	}
	if len(kinds) == 0 {
		return "无接口明细"
	}
	return strings.Join(kinds, ",")
}

func checkThunderbolt(c *DoctorCollection) DoctorCheck {
	chk := DoctorCheck{
		ID: "C03", Title: "雷雳/USB4 拓扑与端口状态",
		Command:  "system_profiler SPThunderboltDataType -json",
		Evidence: c.TB,
	}
	if !c.TB.Available {
		chk.Status = checkUnknown
		chk.EvidenceSummary = "Thunderbolt 采集不可用：" + c.TB.Error
		return chk
	}
	parts := []string{}
	for _, p := range c.TB.Ports {
		seg := p.Name
		if p.Speed != "" {
			seg += " " + p.Speed
		}
		if p.Status != "" {
			seg += " [" + p.Status + "]"
		}
		if p.ConnectedDevice != "" {
			seg += " -> " + p.ConnectedDevice
		}
		parts = append(parts, seg)
	}
	chk.Status = checkOK
	chk.EvidenceSummary = fmt.Sprintf("%d 个雷雳总线/端口：%s", len(c.TB.Ports), strings.Join(parts, "；"))
	return chk
}

func checkMacVersions(c *DoctorCollection, b3 *DoctorBranch) DoctorCheck {
	chk := DoctorCheck{
		ID: "C04", Title: "Mac 端版本基线：PICO Connect 20.6.x / Streaming Service 2.5.x / PDC",
		Command:   `defaults read "<App>/Contents/Info.plist" CFBundleShortVersionString`,
		BranchID:  "B3",
		Evidence:  c.Versions,
		NextSteps: branchSteps("B3"),
	}
	var parts []string
	hard := false
	if c.Versions.Connect == nil || !c.Versions.Connect.Found {
		chk.Status = checkFail
		parts = append(parts, "未发现 /Applications/PICO Connect.app（mdfind 也无结果）")
		markBranch(b3, true, "high", severityFail, "Mac 端 PICO Connect.app 未安装或不在标准路径")
	} else {
		cv := c.Versions.Connect
		seg := fmt.Sprintf("PICO Connect %s（%s，轨道 %s）", cv.Version, cv.Source, connectTrack)
		parts = append(parts, seg)
		if cv.TrackOK != nil && !*cv.TrackOK {
			hard = true
			markBranch(b3, true, "high", severityFail, fmt.Sprintf("Mac 端 PICO Connect 版本 %s 不在 20.6.x 基线轨道", cv.Version))
		}
	}
	if c.Versions.Streaming != nil {
		sv := c.Versions.Streaming
		if sv.Found {
			seg := fmt.Sprintf("PICO Streaming Service %s（独立 %s 轨道，勿与 20.6.7 对齐）", sv.Version, streamingTrack)
			parts = append(parts, seg)
			if sv.TrackOK != nil && !*sv.TrackOK {
				parts = append(parts, "警告：Streaming Service 版本不在 2.5.x 轨道")
			}
		} else {
			parts = append(parts, "PICO Streaming Service.app 未发现（ps_server/HAL 可能缺失，关联 B5）")
		}
	}
	if c.Versions.PDC != nil && c.Versions.PDC.Found {
		parts = append(parts, fmt.Sprintf("PICO Developer Center %s（互斥软件）", c.Versions.PDC.Version))
	}
	chk.EvidenceSummary = strings.Join(parts, "；")
	if chk.Status == "" {
		if hard {
			chk.Status = checkFail
		} else {
			chk.Status = checkOK
		}
	}
	return chk
}

func checkHeadsetVersion(c *DoctorCollection, b3 *DoctorBranch) DoctorCheck {
	chk := DoctorCheck{
		ID: "C05", Title: "头显端 PICO 互联版本（com.picovr.picostreamassistant）",
		Command:   "adb -s <serial> shell dumpsys package com.picovr.picostreamassistant",
		BranchID:  "B3",
		Evidence:  c.ADB.Headset,
		NextSteps: branchSteps("B3"),
	}
	if c.ADB.Skipped {
		chk.Status = checkSkipped
		chk.EvidenceSummary = "已按 --no-adb 跳过"
		return chk
	}
	if c.ADB.Headset == nil {
		chk.Status = checkUnknown
		chk.EvidenceSummary = "未能读取头显 picostreamassistant 版本（无在线 device 或 adb 不可用）"
		return chk
	}
	h := c.ADB.Headset
	chk.EvidenceSummary = fmt.Sprintf("versionName=%s versionCode=%s serial=%s", h.VersionName, h.VersionCode, h.Serial)
	if TrackMatch(h.VersionName, connectTrack) {
		chk.Status = checkOK
	} else {
		chk.Status = checkFail
		markBranch(b3, true, "high", severityFail, fmt.Sprintf("头显端 PICO 互联 versionName=%s 不在 20.6.x 轨道", h.VersionName))
	}
	// Cross-track mismatch with the Mac app.
	if c.Versions.Connect != nil && c.Versions.Connect.Found && c.Versions.Connect.Version != "" {
		macMM := majorMinor(c.Versions.Connect.Version)
		hmdMM := majorMinor(h.VersionName)
		if macMM != "" && hmdMM != "" && macMM != hmdMM {
			chk.Status = checkFail
			markBranch(b3, true, "high", severityFail, fmt.Sprintf("Mac Connect %s 与头显互联 %s 主.次版本轨道不一致（%s vs %s）",
				c.Versions.Connect.Version, h.VersionName, macMM, hmdMM))
		}
	}
	return chk
}

func majorMinor(v string) string {
	parts := strings.Split(strings.TrimSpace(v), ".")
	if len(parts) < 2 {
		return ""
	}
	return parts[0] + "." + parts[1]
}

func checkADB(c *DoctorCollection, b2 *DoctorBranch) DoctorCheck {
	chk := DoctorCheck{
		ID: "C06", Title: "adb devices -l 五状态与多 transport",
		Command:   "adb devices -l",
		BranchID:  "B2",
		Evidence:  c.ADB,
		NextSteps: branchSteps("B2"),
	}
	if c.ADB.Skipped {
		chk.Status = checkSkipped
		chk.EvidenceSummary = "已按 --no-adb 跳过"
		return chk
	}
	if !c.ADB.Available {
		chk.Status = checkUnknown
		chk.EvidenceSummary = c.ADB.Error
		return chk
	}
	cells := []string{}
	for _, d := range c.ADB.Devices {
		cells = append(cells, fmt.Sprintf("%s/%s/%s", cli.RedactString(d.Serial), d.State, d.Transport))
	}
	chk.EvidenceSummary = fmt.Sprintf("state=%s usb_state=%s transports=[%s]", c.ADB.State, c.ADB.USBState, strings.Join(cells, ", "))

	usbPICO := len(c.USB.PICODevices) > 0
	switch c.ADB.USBState {
	case "unauthorized":
		chk.Status = checkFail
		markBranch(b2, true, "high", severityFail, "USB transport adb 状态 unauthorized：头显内调试授权未确认")
	case "offline":
		chk.Status = checkFail
		markBranch(b2, true, "high", severityFail, "USB transport adb 状态 offline：拔插/重启 adb/换线或重启头显")
	case "device":
		chk.Status = checkOK
		if c.ADB.MultiTransport {
			chk.EvidenceSummary += "；存在多 transport（USB+环回/LAN），脚本指定设备须显式 -s"
		}
	default:
		switch c.ADB.State {
		case "none":
			if usbPICO {
				chk.Status = checkFail
				markBranch(b2, true, "medium", severityFail, "USB 树见 PICO 但 adb 列表为空：检查 ADB 接口/PID 0x00c1→0x00c5、adb server 独占")
			} else {
				chk.Status = checkWarn
				chk.EvidenceSummary += "；adb 无设备且 USB 树无 PICO（主分支为 B1）"
			}
		case "unauthorized", "offline":
			// Only wireless/loopback entries carry the bad state: stale transport,
			// not the USB link. Report warn without matching B2.
			chk.Status = checkWarn
			chk.EvidenceSummary += "；异常状态仅出现在无线/环回 transport（可能是残留连接，可用 adb disconnect 清理）"
		case "mixed":
			chk.Status = checkWarn
		default:
			chk.Status = checkUnknown
		}
	}
	return chk
}

func checkFirewall(c *DoctorCollection, b3 *DoctorBranch) DoctorCheck {
	chk := DoctorCheck{
		ID: "C07", Title: "macOS 防火墙全局态与 PICO 应用规则",
		Command:   "/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate; --listapps",
		BranchID:  "B3",
		Evidence:  c.Firewall,
		NextSteps: branchSteps("B3"),
	}
	if !c.Firewall.Available {
		chk.Status = checkUnknown
		chk.EvidenceSummary = "socketfilterfw 不可用：" + c.Firewall.Error
		return chk
	}
	if !c.Firewall.GlobalEnabled {
		chk.Status = checkOK
		chk.EvidenceSummary = "防火墙关闭（State=0），不拦截 PICO 传入连接"
		return chk
	}
	if c.Firewall.PICOBlocked {
		chk.Status = checkFail
		blocked := []string{}
		for _, r := range c.Firewall.PICORules {
			if r.Action == "block" {
				blocked = append(blocked, r.Path)
			}
		}
		chk.EvidenceSummary = "防火墙开启且 PICO 规则为拒绝：" + strings.Join(blocked, "; ")
		markBranch(b3, true, "high", severityFail, "socketfilterfw 中 PICO Connect/ps_server 被设为 Block incoming connections")
		return chk
	}
	if len(c.Firewall.PICORules) > 0 {
		allows := []string{}
		for _, r := range c.Firewall.PICORules {
			allows = append(allows, r.PICOComponent+":"+r.Action)
		}
		chk.Status = checkOK
		chk.EvidenceSummary = "防火墙开启（State=1）；PICO 规则：" + strings.Join(allows, ", ")
		return chk
	}
	chk.Status = checkWarn
	chk.EvidenceSummary = "防火墙开启但 --listapps 未见 PICO 规则；若首次弹窗被拒绝，需在防火墙选项放行 PICO Connect 与 ps_server"
	return chk
}

func checkProcesses(c *DoctorCollection, b3 *DoctorBranch) DoctorCheck {
	chk := DoctorCheck{
		ID: "C08", Title: "关键进程：PICO Connect / ps_server / PDC 互斥",
		Command:  `pgrep -fl "PICO Connect.app|/ps_server"; pgrep -fl "PICO Developer Center"`,
		BranchID: "B3",
		Evidence: c.Processes,
	}
	if !c.Processes.Available {
		chk.Status = checkUnknown
		chk.EvidenceSummary = "pgrep 采集不可用"
		return chk
	}
	parts := []string{}
	if c.Processes.ConnectRunning {
		parts = append(parts, "PICO Connect 运行中")
	} else {
		parts = append(parts, "PICO Connect 未运行")
	}
	if c.Processes.PSServerRunning {
		parts = append(parts, "ps_server 运行中")
	}
	if c.Processes.PDCRunning {
		parts = append(parts, "PICO Developer Center 运行中（互斥）")
	}
	chk.EvidenceSummary = strings.Join(parts, "；")
	switch {
	case c.Processes.PDCRunning && (c.Processes.ConnectRunning || c.Processes.PSServerRunning):
		chk.Status = checkWarn
		markBranch(b3, true, "medium", severityWarn, "PICO Developer Center 与 PICO Connect/ps_server 同时运行，争抢同一串流句柄（§3.5 互斥）")
	case c.Processes.PDCRunning:
		chk.Status = checkWarn
		markBranch(b3, true, "low", severityWarn, "PICO Developer Center 正在运行；排查 Connect 时应先退出 PDC")
	case !c.Processes.ConnectRunning && !c.Processes.PSServerRunning:
		chk.Status = checkWarn
		markBranch(b3, true, "low", severityWarn, "PICO Connect 与 ps_server 均未运行；请先启动 PICO Connect 再复现")
	default:
		chk.Status = checkOK
	}
	return chk
}

func checkCodesign(c *DoctorCollection) DoctorCheck {
	chk := DoctorCheck{
		ID: "C09", Title: "PICO Connect 代码签名主体校验",
		Command:  "codesign -dv /Applications/PICO Connect.app",
		Evidence: c.Codesign,
	}
	if !c.Codesign.Available {
		chk.Status = checkUnknown
		chk.EvidenceSummary = "codesign 未取得签名信息（App 可能未安装）"
		return chk
	}
	csParts := []string{}
	if c.Codesign.Identifier != "" {
		csParts = append(csParts, "Identifier="+c.Codesign.Identifier)
	}
	if c.Codesign.TeamID != "" {
		csParts = append(csParts, "TeamIdentifier="+c.Codesign.TeamID)
	}
	if c.Codesign.Authority != "" {
		csParts = append(csParts, "Authority="+c.Codesign.Authority)
	}
	chk.EvidenceSummary = strings.Join(csParts, " ")
	if c.Codesign.Trusted {
		chk.Status = checkOK
	} else if c.Codesign.TeamID != "" {
		chk.Status = checkWarn
		chk.EvidenceSummary += "；TeamID 与 PICO 主体 Y3N9MZ2AHY 不一致，请核对安装包来源（仅 picoxr.com 官方 DMG）"
	} else {
		chk.Status = checkUnknown
	}
	return chk
}

func checkTCC(c *DoctorCollection, b3 *DoctorBranch) DoctorCheck {
	chk := DoctorCheck{
		ID: "C10", Title: "TCC 四项权限清单（屏幕录制/麦克风/辅助功能/本地网络）",
		Command:  "sqlite3 ~/Library/Application Support/com.apple.TCC/TCC.db \"select ...\"（不可读则人工核对）",
		BranchID: "B3",
		Evidence: c.TCC,
	}
	manual := 0
	denied := []string{}
	for _, item := range c.TCC.Items {
		if item.Status == "manual" || item.Status == "unknown" {
			manual++
		}
		if item.Status == "denied" {
			denied = append(denied, item.Label)
		}
	}
	chk.EvidenceSummary = c.TCC.Note
	if len(denied) > 0 {
		chk.Status = checkFail
		chk.EvidenceSummary += "；TCC 明确拒绝：" + strings.Join(denied, "、")
		markBranch(b3, true, "high", severityFail, "TCC 权限被拒绝："+strings.Join(denied, "、"))
	} else if c.TCC.Readable {
		chk.Status = checkOK
		chk.EvidenceSummary += "；四项均有 TCC 记录"
	} else {
		chk.Status = checkUnknown
		chk.EvidenceSummary += fmt.Sprintf("；%d 项需人工核对", manual)
	}
	return chk
}

func checkDisplayAgg(c *DoctorCollection, b4, b7 *DoctorBranch) DoctorCheck {
	snap := c.Aggregates.Display
	chk := DoctorCheck{
		ID: "C11", Title: "聚合 mac display-check --json（虚拟屏数量/模式）",
		Command:   "spacepro mac display-check --json",
		BranchID:  "B4",
		Evidence:  snap,
		NextSteps: append(branchSteps("B4"), branchSteps("B7")...),
	}
	if snap == nil || !snap.Ran {
		chk.Status = checkUnknown
		chk.EvidenceSummary = "display-check 聚合未执行"
		return chk
	}
	if !snap.OK || snap.Display == nil {
		chk.Status = checkUnknown
		chk.EvidenceSummary = "display-check 不可用或返回非 Envelope：" + snap.Error
		return chk
	}
	d := snap.Display
	chk.EvidenceSummary = d.Summary
	switch {
	case d.Status == "no_displays" || (d.Status == "partial" && d.PICOCount == 0):
		chk.Status = checkWarn
		markBranch(b7, true, "medium", severityInfo, "display-check 显示列表为空（status="+d.Status+"）；若刚切换坞输入档，属 46–235 秒重建期，等满 3 分钟")
	case d.PICOCount >= 1 && d.PICOCount <= 2:
		chk.Status = checkWarn
		markBranch(b4, true, "high", severityWarn, fmt.Sprintf("仅枚举到 %d 块 PICO Streaming Display（目标 3 块）", d.PICOCount))
	case d.PICOCount >= 3:
		chk.Status = checkOK
	default:
		chk.Status = checkWarn
	}
	return chk
}

func checkAudioAgg(c *DoctorCollection, b5 *DoctorBranch) DoctorCheck {
	snap := c.Aggregates.Audio
	chk := DoctorCheck{
		ID: "C12", Title: "聚合 mac audio-guard audit --json（PICO 虚拟音频/抢麦）",
		Command:   `spacepro mac audio-guard audit --prefer-mic "<麦名>" --json`,
		BranchID:  "B5",
		Evidence:  snap,
		NextSteps: branchSteps("B5"),
	}
	if snap == nil || !snap.Ran {
		chk.Status = checkUnknown
		chk.EvidenceSummary = "audio-guard 聚合未执行"
		return chk
	}
	if !snap.OK || snap.Audio == nil {
		chk.Status = checkUnknown
		chk.EvidenceSummary = "audio-guard 不可用或返回非 Envelope：" + snap.Error
		return chk
	}
	a := snap.Audio
	chk.EvidenceSummary = a.Summary
	switch a.Status {
	case "fail":
		chk.Status = checkFail
		markBranch(b5, true, "high", severityFail, "audio-guard 审计失败："+strings.Join(a.CheckSummaries, "；"))
	case "warn":
		chk.Status = checkWarn
		markBranch(b5, true, "high", severityWarn, "audio-guard 告警："+strings.Join(a.CheckSummaries, "；"))
	default:
		chk.Status = checkOK
	}
	return chk
}

func checkWirelessAgg(c *DoctorCollection, b6 *DoctorBranch) DoctorCheck {
	snap := c.Aggregates.Wireless
	chk := DoctorCheck{
		ID: "C13", Title: "聚合 wireless status --json（频段/链路）",
		Command:   "spacepro wireless status --json",
		BranchID:  "B6",
		Evidence:  snap,
		NextSteps: branchSteps("B6"),
	}
	if snap == nil || !snap.Ran {
		chk.Status = checkUnknown
		chk.EvidenceSummary = "wireless status 聚合未执行"
		return chk
	}
	if !snap.OK || snap.Wireless == nil {
		chk.Status = checkUnknown
		chk.EvidenceSummary = "wireless status 不可用或返回非 Envelope：" + snap.Error
		return chk
	}
	w := snap.Wireless
	chk.EvidenceSummary = w.Summary
	if w.Band == "2.4GHz" || strings.Contains(w.BandWarning, "2.4") {
		chk.Status = checkWarn
		markBranch(b6, true, "medium", severityWarn, fmt.Sprintf("头显 Wi-Fi 在 2.4 GHz（%d MHz / %d Mbps），双频合一或信号可能导致发现失败", w.FrequencyMHz, w.LinkSpeed))
	} else if w.Band == "5GHz" || w.Band == "6GHz" {
		chk.Status = checkOK
	} else {
		chk.Status = checkUnknown
	}
	return chk
}

func markBranch(b *DoctorBranch, matched bool, confidence, severity, reason string) {
	if b == nil {
		return
	}
	if !matched {
		return
	}
	b.Matched = true
	if confidenceRank(confidence) > confidenceRank(b.Confidence) {
		b.Confidence = confidence
	}
	if severityRank(severity) > severityRank(b.Severity) {
		b.Severity = severity
	}
	if reason != "" {
		b.Reasons = append(b.Reasons, reason)
	}
	if b.Reason == "" && reason != "" {
		b.Reason = reason
	}
}

func confidenceRank(s string) int {
	switch s {
	case "high":
		return 3
	case "medium":
		return 2
	case "low":
		return 1
	default:
		return 0
	}
}

func branchSteps(id string) []DoctorNextStep {
	for _, e := range branchCatalog {
		if e.ID == id {
			return append([]DoctorNextStep(nil), e.Steps...)
		}
	}
	return nil
}

// --- command ----------------------------------------------------------------

func newConnectDoctorCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		noADB  bool
		outDir string
	)
	cmd := &cobra.Command{
		Use:   "connect-doctor",
		Short: "Read-only Mac connection decision-tree triage for PICO Space Pro (USB VID/PID/rate, three-track versions, adb states, firewall, processes, codesign, TCC checklist, aggregated display/audio/wireless)",
		Long: `connect-doctor operationalizes docs/MAC_CONNECTION_TROUBLESHOOTING.md §4/§5:
it collects macOS USB/ioreg/Thunderbolt evidence, PICO Connect / Streaming Service /
PDC versions, adb device states and headset package version, socketfilterfw state,
PICO processes, codesign identity, the four TCC permission checklist items, and
aggregates mac display-check / mac audio-guard audit / wireless status.

All collection is strictly read-only. Exit codes: 0 no fail branch; 1 a fail branch
matched (480 Mb/s fallback, version track mismatch, firewall block, adb offline, ...);
2 invalid arguments; 3 the collector plane is entirely unavailable (partial evidence
still produces JSON and branch-based exit codes).`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			coll := CollectDoctor(ctx, app, hooks, DoctorCollectOptions{NoADB: noADB})
			report := EvaluateDoctor(coll, hooks.now())
			report.NoADB = noADB

			if strings.TrimSpace(outDir) != "" {
				paths, werr := writeDoctorArtifacts(hooks, outDir, report)
				if werr != nil {
					return cli.RuntimeError("DOCTOR_OUT_WRITE_FAILED", "failed to write --out artifacts: "+werr.Error(), werr)
				}
				report.Artifacts = paths
			}

			// Exit-code contract: 3 when the collector plane is entirely dead
			// (no evidence can be trusted); partial evidence still yields JSON
			// and branch-based 0/1 codes below.
			if report.Verdict.CollectorHealth == "unavailable" {
				ce := cli.OfflineError("CONNECT_DOCTOR_COLLECTORS_UNAVAILABLE",
					"所有只读采集器均不可用（非 macOS 或系统命令缺失）；未取得证据，无法分诊。").
					WithRemediation("在 macOS 主机运行本命令，并确认 system_profiler/ioreg/adb 等命令在 PATH 中。")
				return app.WriteFailedResult(cmd, nil, report, ce, report.RenderHuman)
			}
			if report.Verdict.Level == severityFail {
				ce := cli.NewError(cli.ExitRuntime, "CONNECT_DOCTOR_FAIL_BRANCH",
					"Mac 连接决策树命中 fail 分支: "+strings.Join(report.Verdict.MatchedBranches, ", ")).
					WithRemediation("按 JSON/人类输出中命中文档分支的 next_steps 处理；完整手册见 docs/MAC_CONNECTION_TROUBLESHOOTING.md。").
					WithNextCommands("spacepro mac replug-drill --topology A-direct --rounds 1", "spacepro mac display-check --json")
				return app.WriteFailedResult(cmd, nil, report, ce, report.RenderHuman)
			}
			return app.WriteResult(cmd, nil, report, report.RenderHuman)
		},
	}
	cmd.Flags().BoolVar(&noADB, "no-adb", false, "Skip adb collection (adb devices and headset package version)")
	cmd.Flags().StringVar(&outDir, "out", "", "Write redacted JSON + Markdown evidence artifacts into this directory")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// writeDoctorArtifacts writes the redacted JSON report and a Markdown triage
// report into outDir. File names carry the injected clock timestamp.
func writeDoctorArtifacts(hooks Hooks, outDir string, report *ConnectDoctorReport) ([]string, error) {
	if err := hooks.mkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	stamp := hooks.now().Format("20060102-150405")
	base := "connect-doctor-" + stamp
	jsonPath := filepath.Join(outDir, base+".json")
	mdPath := filepath.Join(outDir, base+".md")

	redacted := cli.RedactValue(report)
	jb, err := json.MarshalIndent(redacted, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := hooks.writeFile(jsonPath, append(jb, '\n'), 0o644); err != nil {
		return nil, err
	}
	var md strings.Builder
	report.RenderMarkdown(&md)
	if err := hooks.writeFile(mdPath, []byte(cli.RedactString(md.String())), 0o644); err != nil {
		return nil, err
	}
	return []string{jsonPath, mdPath}, nil
}
