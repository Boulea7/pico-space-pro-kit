package xr

// Contest multi-window orchestration for the 12-19 contest acceptance chain
// (three spatial windows: main stage, metrics/captions HUD, reference side
// window). The layout is a fixed, versioned preset so fixture tests and the
// F-zone acceptance runbook can rely on stable window ids and action order.
//
// The worldspace App Function names/params follow the same vocabulary as the
// built-in `xr workspace` presets. Exact on-device enum acceptance for the
// bottom/right placement values is part of the real-headset acceptance pass
// (marked 真机待验 in docs/iterate/contracts/B-T18.md); the offline contract
// here is the deterministic plan and its command mapping.

// ContestLayoutName is the stable preset identifier accepted by `xr workspace`.
const ContestLayoutName = "contest"

// Window role labels for the fixed contest layout.
const (
	ContestRoleMain = "main"
	ContestRoleHUD  = "hud"
	ContestRoleSide = "side"
)

// Fixed window ids used by the contest layout. They are stable across runs so
// the soak/acceptance tooling can correlate per-window state.
const (
	ContestWindowMain = "contest-main"
	ContestWindowHUD  = "contest-hud"
	ContestWindowSide = "contest-side"
)

// LayoutWindow describes one arranged spatial window and its ordered actions.
type LayoutWindow struct {
	Role      string            `json:"role"`
	WindowID  string            `json:"window_id"`
	Label     string            `json:"label"`
	Placement string            `json:"placement"` // center | bottom | right
	DistanceM float64           `json:"distance_m"`
	Scale     string            `json:"scale"` // small | medium | large
	Actions   []WorkspaceAction `json:"actions"`
}

// WindowLayoutPlan is the deterministic multi-window orchestration plan.
type WindowLayoutPlan struct {
	Layout      string         `json:"layout"`
	Description string         `json:"description"`
	Windows     []LayoutWindow `json:"windows"`
	// Actions is the flattened, ordered action list across all windows.
	Actions []WorkspaceAction `json:"actions"`
}

// BuildContestWindowLayout returns the fixed three-window contest layout.
func BuildContestWindowLayout() WindowLayoutPlan {
	main := LayoutWindow{
		Role:      ContestRoleMain,
		WindowID:  ContestWindowMain,
		Label:     "Contest main stage (primary XR app)",
		Placement: "center",
		DistanceM: 1.8,
		Scale:     "large",
		Actions: []WorkspaceAction{
			{Function: "view.recenter", Package: "com.pico.assistant", Params: map[string]any{}, Status: "planned"},
			{Function: "worldspace.set_window_position_in_fov", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": ContestWindowMain, "position": "center"}, Status: "planned"},
			{Function: "worldspace.set_window_distance", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": ContestWindowMain, "direction": "farther", "level": 1}, Status: "planned"},
			{Function: "worldspace.resize_window", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": ContestWindowMain, "direction": "larger", "level": 2}, Status: "planned"},
		},
	}
	hud := LayoutWindow{
		Role:      ContestRoleHUD,
		WindowID:  ContestWindowHUD,
		Label:     "Soak metrics / live captions HUD (bottom arc)",
		Placement: "bottom",
		DistanceM: 1.5,
		Scale:     "medium",
		Actions: []WorkspaceAction{
			{Function: "worldspace.set_window_position_in_fov", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": ContestWindowHUD, "position": "bottom"}, Status: "planned"},
			{Function: "worldspace.resize_window", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": ContestWindowHUD, "direction": "smaller", "level": 1}, Status: "planned"},
		},
	}
	side := LayoutWindow{
		Role:      ContestRoleSide,
		WindowID:  ContestWindowSide,
		Label:     "Reference / second app window (right arc)",
		Placement: "right",
		DistanceM: 1.7,
		Scale:     "medium",
		Actions: []WorkspaceAction{
			{Function: "worldspace.set_window_position_in_fov", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": ContestWindowSide, "position": "right"}, Status: "planned"},
			{Function: "worldspace.set_window_distance", Package: "com.picoxr.worldspace", Params: map[string]any{"window_id": ContestWindowSide, "direction": "farther", "level": 2}, Status: "planned"},
		},
	}

	windows := []LayoutWindow{main, hud, side}
	actions := make([]WorkspaceAction, 0, 8)
	for _, w := range windows {
		actions = append(actions, w.Actions...)
	}

	return WindowLayoutPlan{
		Layout: ContestLayoutName + "-3window",
		Description: "Contest H1 fixed three-window layout: large centered main stage at 1.8m, " +
			"bottom-arc metrics/captions HUD at 1.5m, and a right-arc reference window at 1.7m; " +
			"pair with `spacepro xr soak-test --duration 1800 --interval 30 --report <file>`.",
		Windows: windows,
		Actions: actions,
	}
}

// contestPresetDescription is the short human description used by the workspace preset table.
const contestPresetDescription = "Contest H1 multi-window chain: main stage + bottom HUD + right reference (fixed window ids)"
