package xr

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// T39: PICO Connect (com.picovr.picostreamassistant) multi-screen add/remove
// and headset->PC keyboard/mouse reverse control, productized as first-class
// `spacepro xr connect` commands over the seven documented App Functions
// (docs/APP_FUNCTIONS_CATALOG.md, "com.picovr.picostreamassistant（7 项）"):
//
//	pico_connect.add_screen                    (extra)
//	pico_connect.minimize_screen               (screen_id, extra)
//	pico_connect.toggle_mouse_keyboard_control (enable*, extra)
//	pico_connect.start_streaming               (extra)
//	pico_connect.desktop_streaming             (extra)
//	pico_connect.game_streaming                (extra)
//	pico_connect.stop_streaming                (extra, hard-blocked)
//
// The fourth-screen allocation cap is a known field observation
// (docs/MAC_THREE_DISPLAY_FIELD_REPORT.md: three 4K90 virtual screens stable,
// the fourth add returns -1 after ~2s); the official conclusion is tracked
// with the user's support case (U6). Real-device JSON receipts are 真机待验.

// ConnectScreen is one display enumerated while PICO Connect is active.
type ConnectScreen struct {
	Name      string `json:"name"`
	UniqueID  string `json:"unique_id,omitempty"`
	Type      string `json:"type,omitempty"`
	State     string `json:"state,omitempty"`
	Streaming bool   `json:"streaming"`
	Raw       string `json:"raw,omitempty"`
}

// ConnectStatusResult is the payload for `spacepro xr connect status`.
type ConnectStatusResult struct {
	SubscriberActive bool            `json:"subscriber_active"`
	Processes        []string        `json:"processes,omitempty"`
	ScreenCount      int             `json:"screen_count"`
	StreamingScreens int             `json:"streaming_screen_count"`
	Screens          []ConnectScreen `json:"screens"`
	MouseKeyboard    string          `json:"mouse_keyboard_reverse,omitempty"` // unknown | on | off
	Source           string          `json:"source"`
	Note             string          `json:"note,omitempty"`
}

// ConnectActionResult is the payload for the seven connect action leaves.
type ConnectActionResult struct {
	DryRun             bool           `json:"dry_run,omitempty"`
	Kind               string         `json:"kind"`
	AppFunction        string         `json:"app_function"`
	Params             map[string]any `json:"params,omitempty"`
	Command            []string       `json:"command"`
	Stdout             string         `json:"stdout,omitempty"`
	Output             any            `json:"output,omitempty"`
	ScreenLimitReached bool           `json:"screen_limit_reached,omitempty"`
	LimitReason        string         `json:"limit_reason,omitempty"`
	Note               string         `json:"note,omitempty"`
}

var (
	reDisplayInfoLine = regexp.MustCompile(`DisplayDeviceInfo\{([^}]*)\}`)
	reQuotedName      = regexp.MustCompile(`^"([^"]+)"`)
	reAttrUniqueID    = regexp.MustCompile(`uniqueId="([^"]*)"`)
	reAttrType        = regexp.MustCompile(`,\s*type\s+([A-Z_]+)`)
	reAttrState       = regexp.MustCompile(`,\s*state\s+([A-Z_]+)`)
)

// ParseConnectScreens extracts display records from `dumpsys display`
// DisplayDeviceInfo lines, flagging PICO Streaming Display virtual screens.
func ParseConnectScreens(raw string) []ConnectScreen {
	var screens []ConnectScreen
	for _, line := range strings.Split(raw, "\n") {
		m := reDisplayInfoLine.FindStringSubmatch(line)
		if len(m) != 2 {
			continue
		}
		body := m[1]
		s := ConnectScreen{Raw: strings.TrimSpace(line)}
		if nm := reQuotedName.FindStringSubmatch(body); len(nm) == 2 {
			s.Name = nm[1]
		}
		if u := reAttrUniqueID.FindStringSubmatch(body); len(u) == 2 {
			s.UniqueID = u[1]
		}
		if t := reAttrType.FindStringSubmatch(body); len(t) == 2 {
			s.Type = t[1]
		}
		if st := reAttrState.FindStringSubmatch(body); len(st) == 2 {
			s.State = st[1]
		}
		low := strings.ToLower(s.Name)
		s.Streaming = strings.Contains(low, "streaming") || strings.Contains(low, "pico")
		screens = append(screens, s)
	}
	return screens
}

// ScreenLimitKeywords mark the fourth-screen allocation cap in an App
// Function response (English/Chinese vendor wording tolerated).
var screenLimitKeywords = []string{
	"limit reached", "allocation limit", "screen limit", "max screen",
	"too many screens", "screen allocation", "分配上限", "屏幕上限", "已达上限",
}

// DetectScreenLimit reports whether an add_screen response indicates the
// per-session screen allocation cap.
func DetectScreenLimit(raw string) (bool, string) {
	low := strings.ToLower(raw)
	for _, kw := range screenLimitKeywords {
		if strings.Contains(low, strings.ToLower(kw)) {
			return true, kw
		}
	}
	// The field observation recorded a create call returning -1 at the cap.
	if strings.Contains(low, `"code":-1`) && (strings.Contains(low, "screen") || strings.Contains(low, "display")) {
		return true, `"code":-1 with screen context`
	}
	return false, ""
}

func newConnectCmd(app *cli.App) *cobra.Command {
	g := cli.NewGroupCommand(
		"connect",
		"PICO Connect multi-screen add/minimize and headset-to-PC keyboard/mouse reverse control",
		"First-class wrappers over the seven com.picovr.picostreamassistant App Functions; stop_streaming is always refused to protect an active desktop session.",
	)
	g.AddCommand(
		newConnectStatusCmd(app),
		newConnectAddScreenCmd(app),
		newConnectMinimizeScreenCmd(app),
		newConnectMouseKeyboardCmd(app),
		newConnectStartCmd(app),
		newConnectDesktopCmd(app),
		newConnectGameCmd(app),
		newConnectStopCmd(app),
	)
	return g
}

func newConnectStatusCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Inspect PICO Connect subscriber process and enumerated streaming screens",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			psOut, _ := client.Shell(ctx, `ps -A -o name 2>/dev/null | grep -E 'picostreamassistant|ps_server' || true`)
			dispOut, _ := client.Shell(ctx, `dumpsys display 2>/dev/null | grep -F 'DisplayDeviceInfo{' || true`)

			procs := []string{}
			for _, p := range strings.Split(psOut, "\n") {
				if p = strings.TrimSpace(p); p != "" {
					procs = append(procs, p)
				}
			}
			screens := ParseConnectScreens(dispOut)
			streaming := 0
			for _, s := range screens {
				if s.Streaming {
					streaming++
				}
			}
			res := ConnectStatusResult{
				SubscriberActive: len(procs) > 0,
				Processes:        procs,
				ScreenCount:      len(screens),
				StreamingScreens: streaming,
				Screens:          screens,
				MouseKeyboard:    "unknown",
				Source:           "adb ps + dumpsys display",
				Note:             "Reverse keyboard/mouse state is not exposed by the seven App Functions; use `xr connect mouse-keyboard --enable true|false` to set it. Live receipts are 真机待验.",
			}
			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Connect Status", color)
				cli.PrintKV(w, "Subscriber process", cli.Badge(boolWord(res.SubscriberActive), color))
				cli.PrintKV(w, "Processes", strings.Join(res.Processes, ", "))
				cli.PrintKV(w, "Displays / streaming screens", fmt.Sprintf("%d / %d", res.ScreenCount, res.StreamingScreens))
				rows := make([][]string, 0, len(screens))
				for _, s := range screens {
					rows = append(rows, []string{s.Name, s.UniqueID, s.Type, s.State, cli.Badge(boolWord(s.Streaming), color)})
				}
				cli.PrintTable(w, []string{"DISPLAY", "UNIQUE ID", "TYPE", "STATE", "STREAMING"}, rows)
				cli.PrintKV(w, "Mouse/keyboard reverse", res.MouseKeyboard)
				cli.PrintHint(w, res.Note, color)
			})
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// runConnectAction executes one of the seven connect App Functions through
// pico-cli with dry-run, missing-binary and output parsing handled uniformly.
func runConnectAction(cmd *cobra.Command, app *cli.App, kind, fn string, params map[string]any, dryRun bool) error {
	ctx := cmd.Context()
	var paramsJSON string
	if len(params) > 0 {
		b, err := json.Marshal(params)
		if err != nil {
			return cli.ValidationError("CONNECT_PARAMS_FAILED", err.Error())
		}
		paramsJSON = string(b)
	}
	args := hlAppFunctionExecuteArgs(fn, paramsJSON, app.DeviceSerial())
	res := ConnectActionResult{
		DryRun:      dryRun || app.Options.DryRun,
		Kind:        kind,
		AppFunction: fn,
		Params:      params,
		Command:     append([]string{"pico-cli"}, args...),
	}
	if res.DryRun {
		return renderConnectAction(cmd, app, nil, res)
	}
	if _, err := app.Runner.LookPath("pico-cli"); err != nil {
		return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
			WithRemediation("Install via `npm install -g @picoxr/pico-cli`.")
	}
	out, err := app.Runner.Run(ctx, "pico-cli", args...)
	if err != nil {
		return cli.RuntimeError("CONNECT_ACTION_FAILED",
			fmt.Sprintf("pico-cli %s failed: %s", fn, strings.TrimSpace(out.Stderr)), err)
	}
	res.Stdout = strings.TrimSpace(out.Stdout)
	var parsed any
	if json.Unmarshal([]byte(res.Stdout), &parsed) == nil {
		res.Output = parsed
	}
	if kind == "add-screen" {
		if limited, reason := DetectScreenLimit(res.Stdout); limited {
			res.ScreenLimitReached = true
			res.LimitReason = reason
			res.Note = "The per-session screen allocation cap appears reached; do not retry in a loop. Record the JSON receipt for the official support case (U6)."
		}
	}
	return renderConnectAction(cmd, app, nil, res)
}

func renderConnectAction(cmd *cobra.Command, app *cli.App, dev *cli.DeviceInfo, res ConnectActionResult) error {
	return app.WriteResult(cmd, dev, res, func(w io.Writer, color bool) {
		title := "PICO Connect Action: " + res.Kind
		if res.DryRun {
			title = "PICO Connect Action Plan (Dry Run): " + res.Kind
		}
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "App Function", res.AppFunction)
		cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
		if len(res.Params) > 0 {
			pb, _ := json.Marshal(res.Params)
			cli.PrintKV(w, "Params", string(pb))
		}
		if res.ScreenLimitReached {
			cli.PrintWarning(w, "Screen allocation limit reached ("+res.LimitReason+").", color)
		}
		if res.Note != "" {
			cli.PrintHint(w, res.Note, color)
		}
		if res.Stdout != "" {
			fmt.Fprintln(w, app.Redact(res.Stdout))
		}
	})
}

func newConnectAddScreenCmd(app *cli.App) *cobra.Command {
	var extra string
	cmd := &cobra.Command{
		Use:   "add-screen",
		Short: "Add a screen/window to the active PICO Connect desktop stream (pico_connect.add_screen; detects the fourth-screen cap)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			params := map[string]any{}
			if strings.TrimSpace(extra) != "" {
				params["extra"] = extra
			}
			return runConnectAction(cmd, app, "add-screen", "pico_connect.add_screen", params, false)
		},
	}
	cmd.Flags().StringVar(&extra, "extra", "", "Optional opaque extra parameter forwarded to the App Function")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newConnectMinimizeScreenCmd(app *cli.App) *cobra.Command {
	var screenID string
	cmd := &cobra.Command{
		Use:   "minimize-screen [--screen-id ID]",
		Short: "Minimize/collapse a PICO Connect screen (pico_connect.minimize_screen; omit --screen-id for the current screen)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			params := map[string]any{}
			if strings.TrimSpace(screenID) != "" {
				params["screen_id"] = screenID
			}
			return runConnectAction(cmd, app, "minimize-screen", "pico_connect.minimize_screen", params, false)
		},
	}
	cmd.Flags().StringVar(&screenID, "screen-id", "", "Target screen/window id (default: current screen)")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newConnectMouseKeyboardCmd(app *cli.App) *cobra.Command {
	var enable string
	cmd := &cobra.Command{
		Use:   "mouse-keyboard --enable true|false",
		Short: "Enable/disable headset-to-PC keyboard/mouse reverse control during desktop stream (pico_connect.toggle_mouse_keyboard_control)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			switch strings.ToLower(strings.TrimSpace(enable)) {
			case "true", "1", "on":
				return runConnectAction(cmd, app, "toggle-mouse-keyboard", "pico_connect.toggle_mouse_keyboard_control",
					map[string]any{"enable": true}, false)
			case "false", "0", "off":
				return runConnectAction(cmd, app, "toggle-mouse-keyboard", "pico_connect.toggle_mouse_keyboard_control",
					map[string]any{"enable": false}, false)
			default:
				return cli.ValidationError("INVALID_ENABLE", fmt.Sprintf("--enable must be true|false (got %q).", enable))
			}
		},
	}
	cmd.Flags().StringVar(&enable, "enable", "", "Reverse control state: true | false (required)")
	_ = cmd.MarkFlagRequired("enable")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newConnectStartCmd(app *cli.App) *cobra.Command {
	var extra string
	cmd := &cobra.Command{
		Use:   "start [--extra JSON]",
		Short: "Start PICO Connect streaming to a discovered computer (pico_connect.start_streaming)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			params := map[string]any{}
			if strings.TrimSpace(extra) != "" {
				var v any
				if err := json.Unmarshal([]byte(extra), &v); err != nil {
					return cli.ValidationError("INVALID_EXTRA_JSON", "--extra must be valid JSON.")
				}
				params["extra"] = v
			}
			return runConnectAction(cmd, app, "start-streaming", "pico_connect.start_streaming", params, false)
		},
	}
	cmd.Flags().StringVar(&extra, "extra", "", "Optional JSON extra parameter")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newConnectDesktopCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "desktop",
		Short: "Return to desktop streaming while keeping the PC connection (pico_connect.desktop_streaming)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runConnectAction(cmd, app, "desktop-streaming", "pico_connect.desktop_streaming", map[string]any{}, false)
		},
	}
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newConnectGameCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "game",
		Short: "Enter game streaming mode (pico_connect.game_streaming)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runConnectAction(cmd, app, "game-streaming", "pico_connect.game_streaming", map[string]any{}, false)
		},
	}
	cli.AnnotateMutating(cmd, false)
	return cmd
}

// newConnectStopCmd deliberately never executes stop_streaming: severing the
// user's active desktop session is a manual in-headset action. This mirrors
// the hard guard in `xr app-function run pico_connect.stop_streaming`.
func newConnectStopCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stop",
		Short: "Refuse to stop PICO Connect automatically (use the headset UI to end a session)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cli.ConflictError(
				"PICO_CONNECT_STOP_BLOCKED",
				"Refusing to execute pico_connect.stop_streaming: stopping PICO Connect severs the user's active desktop session.",
				"Disconnect from inside the headset UI manually if you truly want to end PICO Connect streaming.",
			)
		},
	}
	cli.AnnotateMutating(cmd, true)
	return cmd
}
