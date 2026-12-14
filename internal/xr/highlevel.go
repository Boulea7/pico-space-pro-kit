package xr

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// T38: first-class high-level PICO OS 6 App Function commands.
//
// The 294-item App Function catalog (docs/APP_FUNCTIONS_CATALOG.md, captured
// on a real headset) documents five stable pico-cli high-level shortcuts:
//
//	pico-cli app-function system status      (read-only ROM/display/battery)
//	pico-cli app-function system timeout off (screen-timeout policy)
//	pico-cli app-function view recenter      (view recenter)
//	pico-cli app-function screenshot         (system screenshot)
//	pico-cli app-function clipboard          (read/write clipboard)
//	pico-cli app-function input              (type into focused field)
//
// This file promotes the ones the kit automation chain needs into dedicated
// `spacepro xr ...` leaves with precise read/write annotations, pure
// fixture-tested parsers/plan builders, and FakeRunner coverage. The legacy
// mixed-action wrappers (`xr interact`, `xr emulator`, `xr spatialml`,
// `xr capture-shot`) are reclassified as mutating so the default MCP
// --readonly gate blocks their write actions (MCP_READONLY_BLOCKED).
//
// Real-device parity of the pico-cli shortcut argv and the clipboard /
// timeout payload schemas is marked 真机待验 in docs/iterate/contracts/B-T38.md.

// HighLevelStatusResult is the payload for `spacepro xr system status`.
type HighLevelStatusResult struct {
	Source             string            `json:"source"` // pico-cli | adb-shell
	AppFunction        string            `json:"app_function,omitempty"`
	Model              string            `json:"model,omitempty"`
	AndroidVersion     string            `json:"android_version,omitempty"`
	BuildID            string            `json:"build_id,omitempty"`
	SecurityPatch      string            `json:"security_patch,omitempty"`
	ScreenOffTimeoutMs int               `json:"screen_off_timeout_ms,omitempty"`
	BatteryLevel       int               `json:"battery_level,omitempty"`
	BatteryStatus      string            `json:"battery_status,omitempty"`
	Toggles            map[string]string `json:"toggles,omitempty"`
	Command            []string          `json:"command,omitempty"`
	Raw                any               `json:"raw,omitempty"`
}

// HighLevelActionResult is the payload for the pico-cli-backed write/read
// high-level leaves (timeout-off, recenter, clipboard).
type HighLevelActionResult struct {
	DryRun      bool     `json:"dry_run,omitempty"`
	Kind        string   `json:"kind"`
	AppFunction string   `json:"app_function,omitempty"`
	Command     []string `json:"command"`
	Stdout      string   `json:"stdout,omitempty"`
	Output      any      `json:"output,omitempty"`
	Note        string   `json:"note,omitempty"`
}

// ScreenshotResult is the payload for `spacepro xr screenshot`.
type ScreenshotResult struct {
	DryRun  bool     `json:"dry_run,omitempty"`
	Backend string   `json:"backend"` // adb-screencap
	OutPath string   `json:"out_path"`
	Bytes   int64    `json:"bytes,omitempty"`
	Command []string `json:"command"`
	Note    string   `json:"note,omitempty"`
}

// InputResult is the payload for `spacepro xr input {text,key,tap}`.
type InputResult struct {
	DryRun  bool     `json:"dry_run,omitempty"`
	Action  string   `json:"action"` // text | key | tap
	Target  string   `json:"target"`
	Command []string `json:"command"`
	Applied bool     `json:"applied"`
}

// ClipboardResult is the payload for `spacepro xr clipboard get/set`.
type ClipboardResult struct {
	DryRun      bool     `json:"dry_run,omitempty"`
	Action      string   `json:"action"` // get | set
	AppFunction string   `json:"app_function"`
	Text        string   `json:"text,omitempty"`
	Chars       int      `json:"chars,omitempty"`
	Command     []string `json:"command"`
	Output      any      `json:"output,omitempty"`
}

// --- pure plan builders -----------------------------------------------------

// hlSystemStatusArgs builds the documented read-only system status shortcut.
func hlSystemStatusArgs(serial string) []string {
	args := []string{"app-function", "system", "status", "--format", "json"}
	if serial != "" {
		args = append(args, "--device", serial)
	}
	return args
}

// hlTimeoutOffArgs builds the documented `system timeout off` shortcut.
func hlTimeoutOffArgs(serial string) []string {
	args := []string{"app-function", "system", "timeout", "off", "--format", "json"}
	if serial != "" {
		args = append(args, "--device", serial)
	}
	return args
}

// hlRecenterArgs builds the documented view-recenter shortcut.
func hlRecenterArgs(serial string) []string {
	args := []string{"app-function", "view", "recenter", "--format", "json"}
	if serial != "" {
		args = append(args, "--device", serial)
	}
	return args
}

// hlAppFunctionExecuteArgs builds a generic `app-function execute` argv.
func hlAppFunctionExecuteArgs(fn, paramsJSON, serial string) []string {
	args := []string{"app-function", "execute", "--function", fn, "--format", "json"}
	if strings.TrimSpace(paramsJSON) != "" {
		args = append(args, "--params", paramsJSON)
	}
	if serial != "" {
		args = append(args, "--device", serial)
	}
	return args
}

// hlClipboardGetArgs wraps system_control.query_clipboard_text.
func hlClipboardGetArgs(serial string) []string {
	return hlAppFunctionExecuteArgs("system_control.query_clipboard_text", "", serial)
}

// hlClipboardSetArgs wraps system_control.copy_text_to_clipboard with a
// JSON-encoded {"text": ...} parameter object.
func hlClipboardSetArgs(text, serial string) ([]string, error) {
	params, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		return nil, err
	}
	return hlAppFunctionExecuteArgs("system_control.copy_text_to_clipboard", string(params), serial), nil
}

// hlStatusShellBundle is the single adb shell round-trip used as the
// pico-cli-missing fallback for `xr system status`.
const hlStatusShellBundle = `echo "model=$(getprop ro.product.model)"; ` +
	`echo "android=$(getprop ro.build.version.release)"; ` +
	`echo "patch=$(getprop ro.build.version.security_patch)"; ` +
	`echo "build=$(getprop ro.build.display.id)"; ` +
	`echo "timeout=$(settings get system screen_off_timeout)"; ` +
	`dumpsys battery 2>/dev/null | grep -E '^[[:space:]]*(level|status):' | head -4`

// ParseSystemStatusJSON tolerantly extracts status fields from a pico-cli
// `app-function system status --format json` response. It accepts a bare
// object or common wrappers (data/result) and a mix of snake/camel keys.
func ParseSystemStatusJSON(raw string) HighLevelStatusResult {
	res := HighLevelStatusResult{Source: "pico-cli"}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return res
	}
	var top any
	if err := json.Unmarshal([]byte(raw), &top); err != nil {
		return res
	}
	res.Raw = top
	m := asMap(top)
	if m == nil {
		return res
	}
	// Unwrap common response envelopes ({"data":{"result":{...}}}) until the
	// map carries identifying status fields or the nesting runs out.
	for depth := 0; depth < 4 && m != nil; depth++ {
		if hlFirstString(m, "model", "modelName", "deviceModel", "product") != "" ||
			firstInt(m, "battery_level", "level", "screen_off_timeout_ms", "screenOffTimeout") != 0 {
			break
		}
		inner := firstMap(m, "data", "result", "status")
		if inner == nil {
			break
		}
		m = inner
	}

	res.Model = hlFirstString(m, "model", "modelName", "deviceModel", "product", "ro.product.model")
	res.AndroidVersion = hlFirstString(m, "android_version", "androidVersion", "android", "version_release", "os_version")
	res.BuildID = hlFirstString(m, "build_id", "buildId", "build", "display_id", "ro.build.display.id")
	res.SecurityPatch = hlFirstString(m, "security_patch", "securityPatch", "patch", "security_patch_date")
	res.ScreenOffTimeoutMs = firstInt(m, "screen_off_timeout_ms", "screenOffTimeoutMs", "screen_off_timeout", "screenOffTimeout", "timeout_ms")
	res.BatteryLevel = firstInt(m, "battery_level", "batteryLevel", "level", "percent")
	if bm := firstMap(m, "battery"); bm != nil {
		if res.BatteryLevel == 0 {
			res.BatteryLevel = firstInt(bm, "level", "battery_level", "percent")
		}
		if bs := batteryStatusName(firstInt(bm, "status", "state")); bs != "" {
			res.BatteryStatus = bs
		}
	}
	if res.BatteryStatus == "" {
		if bs := batteryStatusName(firstInt(m, "battery_status_code", "batteryStatus", "battery_status")); bs != "" {
			res.BatteryStatus = bs
		}
	}
	if res.BatteryStatus == "" {
		if s := hlFirstString(m, "battery_status_text", "batteryStatusName", "chargingState", "charging_state", "batteryStatusText"); s != "" {
			res.BatteryStatus = s
		}
	}
	if tg := firstMap(m, "toggles", "toggle_status"); tg != nil {
		res.Toggles = make(map[string]string, len(tg))
		for k, v := range tg {
			res.Toggles[k] = fmt.Sprint(v)
		}
	}
	return res
}

// ParseSystemStatusShell parses the key=value echo lines and battery dump
// produced by hlStatusShellBundle.
func ParseSystemStatusShell(raw string) HighLevelStatusResult {
	res := HighLevelStatusResult{Source: "adb-shell"}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if k, v, ok := strings.Cut(line, "="); ok {
			k = strings.TrimSpace(k)
			v = strings.TrimSpace(v)
			switch k {
			case "model":
				res.Model = v
			case "android":
				res.AndroidVersion = v
			case "patch":
				res.SecurityPatch = v
			case "build":
				res.BuildID = v
			case "timeout":
				if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 {
					res.ScreenOffTimeoutMs = n
				}
			}
			continue
		}
		// Battery dump lines: "  level: 87" / "  status: 2".
		if k, v, ok := strings.Cut(line, ":"); ok {
			switch strings.TrimSpace(strings.ToLower(k)) {
			case "level":
				if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
					res.BatteryLevel = n
				}
			case "status":
				if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
					res.BatteryStatus = batteryStatusName(n)
				}
			}
		}
	}
	return res
}

// batteryStatusName maps Android BatteryManager status codes to stable names.
func batteryStatusName(code int) string {
	switch code {
	case 1:
		return "unknown"
	case 2:
		return "charging"
	case 3:
		return "discharging"
	case 4:
		return "not_charging"
	case 5:
		return "full"
	default:
		return ""
	}
}

// ParseClipboardText extracts the plain-text item from a clipboard App
// Function response, tolerating wrapper shapes and plain-text output.
func ParseClipboardText(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return raw
	}
	var walk func(any) (string, bool)
	walk = func(x any) (string, bool) {
		switch t := x.(type) {
		case string:
			if strings.TrimSpace(t) != "" {
				return t, true
			}
		case map[string]any:
			for _, key := range []string{"text", "clipboard_text", "clipboardText", "content", "value", "clipboard", "message", "result"} {
				if s, ok := t[key].(string); ok && strings.TrimSpace(s) != "" {
					return s, true
				}
			}
			for _, key := range []string{"data", "result"} {
				if child, ok := t[key]; ok {
					if s, found := walk(child); found {
						return s, true
					}
				}
			}
		}
		return "", false
	}
	s, _ := walk(v)
	return s
}

// adbKeyCodeNames maps stable symbolic key names to Android keycodes.
var adbKeyCodeNames = map[string]int{
	"home":             3,
	"back":             4,
	"menu":             82,
	"enter":            66,
	"power":            26,
	"camera":           27,
	"search":           84,
	"volume_up":        24,
	"volume_down":      25,
	"volume_mute":      164,
	"dpup":             19,
	"dpdown":           20,
	"dpleft":           21,
	"dpright":          22,
	"dpcenter":         23,
	"dpad_up":          19,
	"dpad_down":        20,
	"dpad_left":        21,
	"dpad_right":       22,
	"dpad_center":      23,
	"tab":              61,
	"space":            62,
	"delete":           67,
	"del":              67,
	"recent":           187,
	"app_switch":       187,
	"media_play_pause": 85,
	"media_next":       87,
	"media_previous":   88,
}

// ParseAdbKeyCode resolves a numeric keycode or symbolic name (with optional
// KEYCODE_ prefix) to an Android keyevent code.
func ParseAdbKeyCode(s string) (int, bool) {
	t := strings.ToLower(strings.TrimSpace(s))
	if t == "" {
		return 0, false
	}
	if n, err := strconv.Atoi(t); err == nil {
		if n >= 0 && n <= 300 {
			return n, true
		}
		return 0, false
	}
	t = strings.TrimPrefix(t, "keycode_")
	if n, ok := adbKeyCodeNames[t]; ok {
		return n, true
	}
	return 0, false
}

// ShellQuote quotes a single argument for the device-side /bin/sh used by
// `adb shell <command string>` (single-quote wrapping with embedded quote
// escaping).
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// ValidateTapCoords validates tap coordinates against a generous headset
// panel bound.
func ValidateTapCoords(x, y int) error {
	if x < 0 || y < 0 || x > 20000 || y > 20000 {
		return cli.ValidationError("INVALID_TAP_COORDS",
			fmt.Sprintf("tap coordinates must be within 0..20000 (got x=%d y=%d).", x, y))
	}
	return nil
}

// --- command tree -----------------------------------------------------------

func newHLSystemCmd(app *cli.App) *cobra.Command {
	g := cli.NewGroupCommand(
		"system",
		"First-class PICO OS 6 system App Functions: status and screen-timeout policy",
		"Stable high-level wrappers over the 294-item PICO OS 6 App Function catalog (docs/APP_FUNCTIONS_CATALOG.md).",
	)
	g.AddCommand(newHLSystemStatusCmd(app), newHLSystemTimeoutOffCmd(app))
	return g
}

func newHLViewCmd(app *cli.App) *cobra.Command {
	g := cli.NewGroupCommand(
		"view",
		"First-class view App Functions (recenter)",
		"",
	)
	g.AddCommand(newHLRecenterCmd(app))
	return g
}

func newHLClipboardCmd(app *cli.App) *cobra.Command {
	g := cli.NewGroupCommand(
		"clipboard",
		"Read or write the PICO system clipboard via App Functions",
		"",
	)
	g.AddCommand(newHLClipboardGetCmd(app), newHLClipboardSetCmd(app))
	return g
}

func newHLInputCmd(app *cli.App) *cobra.Command {
	g := cli.NewGroupCommand(
		"input",
		"Inject text, key events, and taps into the focused headset UI via ADB",
		"Use only on a device you own or are explicitly authorized to automate; these actions drive the foreground UI.",
	)
	g.AddCommand(newHLInputTextCmd(app), newHLInputKeyCmd(app), newHLInputTapCmd(app))
	return g
}

func newHLSystemStatusCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Query ROM/display/battery/system-toggle status (pico-cli system status with ADB fallback)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)
			serial := dev.Serial

			res := HighLevelStatusResult{}
			// Primary path: official pico-cli high-level shortcut.
			if _, lookErr := app.Runner.LookPath("pico-cli"); lookErr == nil {
				args := hlSystemStatusArgs(serial)
				out, runErr := app.Runner.Run(ctx, "pico-cli", args...)
				if runErr == nil && strings.TrimSpace(out.Stdout) != "" {
					parsed := ParseSystemStatusJSON(out.Stdout)
					parsed.Command = append([]string{"pico-cli"}, args...)
					parsed.AppFunction = "system_control.query_system_toggle_status"
					res = parsed
					return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
						renderHLStatus(w, color, res)
					})
				}
			}

			// Fallback: stable AOSP getprop/settings/dumpsys bundle.
			raw, shellErr := client.Shell(ctx, hlStatusShellBundle)
			if shellErr != nil {
				return shellErr
			}
			res = ParseSystemStatusShell(raw)
			res.Command = client.Args("shell", hlStatusShellBundle)
			res.Command = append([]string{"adb"}, res.Command...)
			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				renderHLStatus(w, color, res)
			})
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func renderHLStatus(w io.Writer, color bool, res HighLevelStatusResult) {
	cli.PrintHeader(w, "PICO System Status", color)
	cli.PrintKV(w, "Source", res.Source)
	if res.Model != "" {
		cli.PrintKV(w, "Model", res.Model)
	}
	if res.AndroidVersion != "" {
		cli.PrintKV(w, "Android", res.AndroidVersion)
	}
	if res.BuildID != "" {
		cli.PrintKV(w, "Build", res.BuildID)
	}
	if res.SecurityPatch != "" {
		cli.PrintKV(w, "Security patch", res.SecurityPatch)
	}
	if res.ScreenOffTimeoutMs > 0 {
		cli.PrintKV(w, "Screen-off timeout", fmt.Sprintf("%d ms", res.ScreenOffTimeoutMs))
	}
	if res.BatteryLevel > 0 || res.BatteryStatus != "" {
		cli.PrintKV(w, "Battery", fmt.Sprintf("%d%% (%s)", res.BatteryLevel, emptyFallbackXR(res.BatteryStatus, "unknown")))
	}
	if len(res.Toggles) > 0 {
		rows := make([][]string, 0, len(res.Toggles))
		for k, v := range res.Toggles {
			rows = append(rows, []string{k, v})
		}
		cli.PrintTable(w, []string{"TOGGLE", "VALUE"}, rows)
	}
}

func newHLSystemTimeoutOffCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "timeout-off",
		Short: "Turn off the screen-timeout sleep policy so the headset stays awake (pico-cli system timeout off; confirmation required)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			args := hlTimeoutOffArgs(app.DeviceSerial())
			res := HighLevelActionResult{
				Kind:        "system-timeout-off",
				AppFunction: "system_control.set_screen_timeout",
				Command:     append([]string{"pico-cli"}, args...),
				Note:        "Maps to the documented `pico-cli app-function system timeout off` shortcut; exact payload semantics verified on real hardware (真机待验).",
			}
			if app.Options.DryRun {
				res.DryRun = true
				return renderHLAction(cmd, app, nil, res)
			}
			nextCmd := "spacepro xr system timeout-off --confirm"
			if err := app.RequireConfirm("disable the headset screen-timeout sleep policy", nextCmd); err != nil {
				return err
			}
			if _, err := app.Runner.LookPath("pico-cli"); err != nil {
				return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
					WithRemediation("Install via `npm install -g @picoxr/pico-cli`.")
			}
			out, err := app.Runner.Run(ctx, "pico-cli", args...)
			if err != nil {
				return cli.RuntimeError("SYSTEM_TIMEOUT_OFF_FAILED",
					fmt.Sprintf("pico-cli system timeout off failed: %s", strings.TrimSpace(out.Stderr)), err)
			}
			res.Stdout = strings.TrimSpace(out.Stdout)
			var parsed any
			if json.Unmarshal([]byte(res.Stdout), &parsed) == nil {
				res.Output = parsed
			}
			return renderHLAction(cmd, app, nil, res)
		},
	}
	cli.AnnotateMutating(cmd, true)
	return cmd
}

func newHLRecenterCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recenter",
		Short: "Recenter the headset view (pico-cli view recenter)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			args := hlRecenterArgs(app.DeviceSerial())
			res := HighLevelActionResult{
				Kind:        "view-recenter",
				AppFunction: "system_control.reposition_view",
				Command:     append([]string{"pico-cli"}, args...),
			}
			if app.Options.DryRun {
				res.DryRun = true
				return renderHLAction(cmd, app, nil, res)
			}
			if _, err := app.Runner.LookPath("pico-cli"); err != nil {
				return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
					WithRemediation("Install via `npm install -g @picoxr/pico-cli`.")
			}
			out, err := app.Runner.Run(ctx, "pico-cli", args...)
			if err != nil {
				return cli.RuntimeError("VIEW_RECENTER_FAILED",
					fmt.Sprintf("pico-cli view recenter failed: %s", strings.TrimSpace(out.Stderr)), err)
			}
			res.Stdout = strings.TrimSpace(out.Stdout)
			var parsed any
			if json.Unmarshal([]byte(res.Stdout), &parsed) == nil {
				res.Output = parsed
			}
			return renderHLAction(cmd, app, nil, res)
		},
	}
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newHLScreenshotCmd(app *cli.App) *cobra.Command {
	var outPath string
	cmd := &cobra.Command{
		Use:   "screenshot [--out PATH]",
		Short: "Capture a system screenshot to a local PNG via `adb exec-out screencap -p` (read-only device capture)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if strings.TrimSpace(outPath) == "" {
				outPath = filepath.Join(".", "spacepro-xr-screenshot.png")
			}
			res := ScreenshotResult{
				DryRun:  app.Options.DryRun,
				Backend: "adb-screencap",
				OutPath: outPath,
				Command: []string{"adb", "exec-out", "screencap", "-p"},
				Note:    "Device framebuffer is read only; no device state changes. For spatial FOV captures use `spacepro xr capture-shot`.",
			}
			if app.Options.DryRun {
				return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "System Screenshot Plan (Dry Run)", color)
					cli.PrintKV(w, "Output", outPath)
					cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
				})
			}

			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)
			res.Command = append([]string{"adb"}, client.Args("exec-out", "screencap", "-p")...)

			out, err := client.Run(ctx, "exec-out", "screencap", "-p")
			if err != nil {
				return cli.RuntimeError("SCREENSHOT_FAILED", fmt.Sprintf("adb screencap failed: %s", strings.TrimSpace(out.Stderr)), err)
			}
			if len(out.Stdout) == 0 {
				return cli.RuntimeError("SCREENSHOT_EMPTY", "screencap returned no image bytes", nil)
			}
			if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil && filepath.Dir(outPath) != "." {
				return cli.RuntimeError("SCREENSHOT_WRITE_FAILED", fmt.Sprintf("cannot create output directory: %v", err), err)
			}
			if err := os.WriteFile(outPath, []byte(out.Stdout), 0o644); err != nil {
				return cli.RuntimeError("SCREENSHOT_WRITE_FAILED", fmt.Sprintf("failed writing screenshot to %s: %v", outPath, err), err)
			}
			res.Bytes = int64(len(out.Stdout))
			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "System Screenshot Saved", color)
				cli.PrintKV(w, "Output", outPath)
				cli.PrintKV(w, "Bytes", strconv.FormatInt(res.Bytes, 10))
				cli.PrintKV(w, "Backend", res.Backend)
			})
		},
	}
	cmd.Flags().StringVar(&outPath, "out", "", "Destination PNG path (default ./spacepro-xr-screenshot.png)")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newHLClipboardGetCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Read the latest plain-text system clipboard item (system_control.query_clipboard_text)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			args := hlClipboardGetArgs(app.DeviceSerial())
			res := ClipboardResult{
				Action:      "get",
				AppFunction: "system_control.query_clipboard_text",
				Command:     append([]string{"pico-cli"}, args...),
			}
			if app.Options.DryRun {
				res.DryRun = true
				return renderHLClipboard(cmd, app, nil, res)
			}
			if _, err := app.Runner.LookPath("pico-cli"); err != nil {
				return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
					WithRemediation("Install via `npm install -g @picoxr/pico-cli`.")
			}
			out, err := app.Runner.Run(ctx, "pico-cli", args...)
			if err != nil {
				return cli.RuntimeError("CLIPBOARD_GET_FAILED",
					fmt.Sprintf("clipboard query failed: %s", strings.TrimSpace(out.Stderr)), err)
			}
			res.Text = ParseClipboardText(out.Stdout)
			res.Chars = len([]rune(res.Text))
			var parsed any
			if json.Unmarshal([]byte(strings.TrimSpace(out.Stdout)), &parsed) == nil {
				res.Output = parsed
			}
			return renderHLClipboard(cmd, app, nil, res)
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newHLClipboardSetCmd(app *cli.App) *cobra.Command {
	var text string
	cmd := &cobra.Command{
		Use:   "set --text <text>",
		Short: "Copy text to the system clipboard (system_control.copy_text_to_clipboard)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if strings.TrimSpace(text) == "" {
				return cli.ValidationError("EMPTY_CLIPBOARD_TEXT", "--text must not be empty.")
			}
			args, err := hlClipboardSetArgs(text, app.DeviceSerial())
			if err != nil {
				return cli.ValidationError("CLIPBOARD_PARAMS_FAILED", err.Error())
			}
			res := ClipboardResult{
				Action:      "set",
				AppFunction: "system_control.copy_text_to_clipboard",
				Text:        text,
				Chars:       len([]rune(text)),
				Command:     append([]string{"pico-cli"}, args...),
			}
			if app.Options.DryRun {
				res.DryRun = true
				return renderHLClipboard(cmd, app, nil, res)
			}
			if _, err := app.Runner.LookPath("pico-cli"); err != nil {
				return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
					WithRemediation("Install via `npm install -g @picoxr/pico-cli`.")
			}
			out, err := app.Runner.Run(ctx, "pico-cli", args...)
			if err != nil {
				return cli.RuntimeError("CLIPBOARD_SET_FAILED",
					fmt.Sprintf("clipboard set failed: %s", strings.TrimSpace(out.Stderr)), err)
			}
			var parsed any
			if json.Unmarshal([]byte(strings.TrimSpace(out.Stdout)), &parsed) == nil {
				res.Output = parsed
			}
			return renderHLClipboard(cmd, app, nil, res)
		},
	}
	cmd.Flags().StringVar(&text, "text", "", "Text to copy to the system clipboard (required)")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newHLInputTextCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "text <text>",
		Short: "Type text into the focused editable field via `adb shell input text` (shell-quoted)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			text := args[0]
			shellCmd := "input text " + ShellQuote(text)
			res := InputResult{
				Action:  "text",
				Target:  text,
				Command: []string{"adb", "shell", shellCmd},
			}
			if app.Options.DryRun {
				res.DryRun = true
				return renderHLInput(cmd, app, nil, res)
			}
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)
			res.Command = append([]string{"adb"}, client.Args("shell", shellCmd)...)
			if _, err := client.Shell(ctx, shellCmd); err != nil {
				return cli.RuntimeError("INPUT_TEXT_FAILED", fmt.Sprintf("adb input text failed: %s", err.Error()), err)
			}
			res.Applied = true
			return renderHLInput(cmd, app, devInfo, res)
		},
	}
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newHLInputKeyCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "key <keycode|name>",
		Short: "Send one Android key event via `adb shell input keyevent` (e.g. BACK, HOME, ENTER, 4)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			code, ok := ParseAdbKeyCode(args[0])
			if !ok {
				return cli.ValidationError("INVALID_KEYCODE",
					fmt.Sprintf("Unknown key %q: pass a numeric Android keycode or a name such as BACK/HOME/ENTER/DPAD_CENTER.", args[0]))
			}
			shellCmd := "input keyevent " + strconv.Itoa(code)
			res := InputResult{
				Action:  "key",
				Target:  args[0],
				Command: []string{"adb", "shell", shellCmd},
			}
			if app.Options.DryRun {
				res.DryRun = true
				return renderHLInput(cmd, app, nil, res)
			}
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)
			res.Command = append([]string{"adb"}, client.Args("shell", shellCmd)...)
			if _, err := client.Shell(ctx, shellCmd); err != nil {
				return cli.RuntimeError("INPUT_KEY_FAILED", fmt.Sprintf("adb input keyevent failed: %s", err.Error()), err)
			}
			res.Applied = true
			return renderHLInput(cmd, app, devInfo, res)
		},
	}
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func newHLInputTapCmd(app *cli.App) *cobra.Command {
	var x, y int
	cmd := &cobra.Command{
		Use:   "tap --x <px> --y <px>",
		Short: "Tap a panel coordinate via `adb shell input tap`",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if err := ValidateTapCoords(x, y); err != nil {
				return err
			}
			shellCmd := fmt.Sprintf("input tap %d %d", x, y)
			res := InputResult{
				Action:  "tap",
				Target:  fmt.Sprintf("%d,%d", x, y),
				Command: []string{"adb", "shell", shellCmd},
			}
			if app.Options.DryRun {
				res.DryRun = true
				return renderHLInput(cmd, app, nil, res)
			}
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)
			res.Command = append([]string{"adb"}, client.Args("shell", shellCmd)...)
			if _, err := client.Shell(ctx, shellCmd); err != nil {
				return cli.RuntimeError("INPUT_TAP_FAILED", fmt.Sprintf("adb input tap failed: %s", err.Error()), err)
			}
			res.Applied = true
			return renderHLInput(cmd, app, devInfo, res)
		},
	}
	cmd.Flags().IntVar(&x, "x", -1, "Tap X coordinate in pixels (required, >= 0)")
	cmd.Flags().IntVar(&y, "y", -1, "Tap Y coordinate in pixels (required, >= 0)")
	_ = cmd.MarkFlagRequired("x")
	_ = cmd.MarkFlagRequired("y")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func renderHLAction(cmd *cobra.Command, app *cli.App, dev *cli.DeviceInfo, res HighLevelActionResult) error {
	return app.WriteResult(cmd, dev, res, func(w io.Writer, color bool) {
		title := "High-Level App Function"
		if res.DryRun {
			title = "High-Level App Function Plan (Dry Run)"
		}
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "Kind", res.Kind)
		if res.AppFunction != "" {
			cli.PrintKV(w, "App Function", res.AppFunction)
		}
		cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
		if res.Note != "" {
			cli.PrintHint(w, res.Note, color)
		}
		if res.Stdout != "" {
			fmt.Fprintln(w, app.Redact(res.Stdout))
		}
	})
}

func renderHLClipboard(cmd *cobra.Command, app *cli.App, dev *cli.DeviceInfo, res ClipboardResult) error {
	return app.WriteResult(cmd, dev, res, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "PICO System Clipboard ("+res.Action+")", color)
		cli.PrintKV(w, "App Function", res.AppFunction)
		cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
		if res.Action == "get" {
			cli.PrintKV(w, "Text", emptyFallbackXR(res.Text, "(empty or unparseable)"))
			cli.PrintKV(w, "Chars", strconv.Itoa(res.Chars))
		} else {
			cli.PrintKV(w, "Chars", strconv.Itoa(res.Chars))
			if res.DryRun {
				cli.PrintHint(w, "Dry run: clipboard not modified.", color)
			}
		}
	})
}

func renderHLInput(cmd *cobra.Command, app *cli.App, dev *cli.DeviceInfo, res InputResult) error {
	return app.WriteResult(cmd, dev, res, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "PICO Input Injection ("+res.Action+")", color)
		cli.PrintKV(w, "Target", res.Target)
		cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
		if res.DryRun {
			cli.PrintHint(w, "Dry run: no input sent.", color)
		} else {
			cli.PrintKV(w, "Applied", cli.Badge("OK", color))
		}
	})
}

// --- small map helpers ------------------------------------------------------

func asMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return nil
}

func firstMap(m map[string]any, keys ...string) map[string]any {
	for _, k := range keys {
		if child, ok := m[k].(map[string]any); ok {
			return child
		}
	}
	return nil
}

func hlFirstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		switch v := m[k].(type) {
		case string:
			if strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64)
		case int:
			return strconv.Itoa(v)
		case json.Number:
			return v.String()
		}
	}
	return ""
}

func firstInt(m map[string]any, keys ...string) int {
	for _, k := range keys {
		switch v := m[k].(type) {
		case float64:
			return int(v)
		case int:
			return v
		case string:
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				return n
			}
		case json.Number:
			if n, err := v.Int64(); err == nil {
				return int(n)
			}
		}
	}
	return 0
}
