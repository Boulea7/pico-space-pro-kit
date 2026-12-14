// Package assistant is the T52 domain for the PICO Assistant / VUI and the
// on-device AI Kernel surface: the static 104-function directory of the
// com.pico.assistant App Functions (captured on a real PICO Space Pro running
// PICO OS 6.3.0 / Android 16, see docs/APP_FUNCTIONS_CATALOG.md), read-only
// catalog/intent queries, and the vui.observe ViewTree probe mapping.
//
// The package is offline-testable through cli.CommandRunner / cli.FakeRunner.
// Live VAD / keyword-spotting / shortcut recognition on the headset is a
// real-device probe (真机待验, U3); the keyword/shortcut intent map here is the
// deterministic recognition contract used by agents and acceptance scripts.
package assistant

import (
	"strings"
)

// CatalogEntry is one static com.pico.assistant App Function.
type CatalogEntry struct {
	Name     string   `json:"name"`
	Required []string `json:"required_params,omitempty"`
	Optional []string `json:"optional_params,omitempty"`
	Enabled  bool     `json:"enabled"`
	Tier     string   `json:"tier"` // safe | modify | high_risk
}

// CatalogFilter narrows the directory query.
type CatalogFilter struct {
	Query       string
	Tier        string // all | safe | modify | high_risk
	EnabledOnly bool
}

// QueryCatalog returns entries matching the filter (substring on name and
// parameter names, case-insensitive).
func QueryCatalog(entries []CatalogEntry, f CatalogFilter) []CatalogEntry {
	q := strings.ToLower(strings.TrimSpace(f.Query))
	tier := strings.ToLower(strings.TrimSpace(f.Tier))
	if tier == "" {
		tier = "all"
	}
	out := make([]CatalogEntry, 0, len(entries))
	for _, e := range entries {
		if f.EnabledOnly && !e.Enabled {
			continue
		}
		if tier != "all" && e.Tier != tier {
			continue
		}
		if q != "" && !entryMatchesQuery(e, q) {
			continue
		}
		out = append(out, e)
	}
	return out
}

func entryMatchesQuery(e CatalogEntry, q string) bool {
	if strings.Contains(strings.ToLower(e.Name), q) {
		return true
	}
	for _, p := range append(append([]string{}, e.Required...), e.Optional...) {
		if strings.Contains(strings.ToLower(p), q) {
			return true
		}
	}
	return false
}

// CatalogStats counts entries by safety tier.
func CatalogStats(entries []CatalogEntry) map[string]int {
	counts := map[string]int{"safe": 0, "modify": 0, "high_risk": 0}
	for _, e := range entries {
		counts[e.Tier]++
	}
	return counts
}

// Intent is a voice/shortcut recognition target mapped to a catalog function.
type Intent struct {
	Keyword  string   `json:"keyword"`
	Phrases  []string `json:"phrases"`
	Function string   `json:"function"`
	Tier     string   `json:"tier"`
	ReadOnly bool     `json:"read_only"`
}

// VoiceIntents is the curated keyword/shortcut map. Phrases are bilingual
// (Chinese voice commands and English agent phrases); matching is substring
// based and intentionally conservative.
var VoiceIntents = []Intent{
	{Keyword: "screenshot", Phrases: []string{"截图", "截屏", "screenshot", "capture screen"}, Function: "system_control.screenshot", Tier: "modify"},
	{Keyword: "recenter", Phrases: []string{"回正", "视角回正", "recenter", "reset view", "reposition view"}, Function: "system_control.reposition_view", Tier: "modify"},
	{Keyword: "copy-clipboard", Phrases: []string{"复制到剪贴板", "copy to clipboard", "copy text"}, Function: "system_control.copy_text_to_clipboard", Tier: "modify"},
	{Keyword: "read-clipboard", Phrases: []string{"剪贴板内容", "读取剪贴板", "read clipboard", "clipboard text"}, Function: "system_control.query_clipboard_text", Tier: "safe", ReadOnly: true},
	{Keyword: "paste", Phrases: []string{"粘贴", "paste"}, Function: "system_control.paste_text_from_clipboard", Tier: "modify"},
	{Keyword: "wifi", Phrases: []string{"wifi", "wi-fi", "无线网络", "无线局域网"}, Function: "system_control.toggle_wifi", Tier: "modify"},
	{Keyword: "bluetooth", Phrases: []string{"蓝牙", "bluetooth"}, Function: "system_control.toggle_bluetooth", Tier: "modify"},
	{Keyword: "brightness", Phrases: []string{"亮度", "brightness"}, Function: "system_control.adjust_brightness", Tier: "modify"},
	{Keyword: "volume", Phrases: []string{"音量", "volume"}, Function: "system_control.adjust_volume", Tier: "modify"},
	{Keyword: "mute-assistant-mic", Phrases: []string{"静音麦克风", "关闭麦克风", "mute microphone", "mute assistant mic"}, Function: "assistant.mute_pico_assistant_microphone", Tier: "modify"},
	{Keyword: "perception-mode", Phrases: []string{"感知模式", "环境感知", "perception mode"}, Function: "assistant.set_pico_assistant_perception_mode", Tier: "modify"},
	{Keyword: "close-assistant", Phrases: []string{"关闭助手", "关闭语音助手", "close assistant"}, Function: "system_control.close_pico_assistant", Tier: "modify"},
	{Keyword: "recalibrate-eye", Phrases: []string{"眼动校准", "眼睛追踪校准", "recalibrate eye", "eye tracking calibration"}, Function: "system_control.recalibrate_eye_tracking", Tier: "modify"},
	{Keyword: "recalibrate-hand", Phrases: []string{"手部追踪校准", "手势校准", "recalibrate hand", "hand tracking calibration"}, Function: "system_control.recalibrate_hand_tracking", Tier: "modify"},
	{Keyword: "recalibrate-room", Phrases: []string{"空间校准", "房间校准", "recalibrate room"}, Function: "system_control.recalibrate_room", Tier: "modify"},
	{Keyword: "screen-timeout", Phrases: []string{"熄屏超时", "屏幕超时", "sleep timeout", "screen timeout"}, Function: "system_control.set_screen_timeout", Tier: "modify"},
	{Keyword: "power-off", Phrases: []string{"关机", "关闭电源", "power off", "shutdown"}, Function: "system_control.power_off", Tier: "high_risk"},
	{Keyword: "reboot", Phrases: []string{"重启", "重新启动", "reboot", "restart"}, Function: "system_control.reboot", Tier: "high_risk"},
	{Keyword: "about-device", Phrases: []string{"关于设备", "设备信息", "about device"}, Function: "system_control.open_about_device", Tier: "safe", ReadOnly: true},
	{Keyword: "battery", Phrases: []string{"电量", "电池", "battery level"}, Function: "system_control.query_system_battery_status", Tier: "safe", ReadOnly: true},
	{Keyword: "system-status", Phrases: []string{"系统状态", "系统开关", "system status", "toggle status"}, Function: "system_control.query_system_toggle_status", Tier: "safe", ReadOnly: true},
	{Keyword: "vui-observe", Phrases: []string{"界面树", "视图树", "viewtree", "observe ui", "vui observe"}, Function: "vui.observe", Tier: "safe", ReadOnly: true},
	{Keyword: "feedback", Phrases: []string{"反馈", "问题反馈", "open feedback"}, Function: "system_control.open_feedback", Tier: "modify"},
	{Keyword: "open-website", Phrases: []string{"打开网址", "打开网页", "open website", "open url"}, Function: "system_control.open_website", Tier: "modify"},
}

// MatchIntents returns intents whose keyword or any phrase appears in query
// (case-insensitive). An empty query returns the full intent map.
func MatchIntents(query string) []Intent {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		out := make([]Intent, len(VoiceIntents))
		copy(out, VoiceIntents)
		return out
	}
	var out []Intent
	for _, in := range VoiceIntents {
		kLow := strings.ToLower(in.Keyword)
		fLow := strings.ToLower(in.Function)
		// Match slug/function tokens in either direction so both natural
		// phrases and agent-supplied schema names resolve.
		if strings.Contains(q, kLow) || strings.Contains(q, fLow) ||
			strings.Contains(kLow, q) || strings.Contains(fLow, q) {
			out = append(out, in)
			continue
		}
		for _, p := range in.Phrases {
			if strings.Contains(q, strings.ToLower(p)) {
				out = append(out, in)
				break
			}
		}
	}
	return out
}
