package xr

import (
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// T50: first-class display mode / HDR / refresh-rate query and switch.
// Parsing is pure and fixture-tested; the switch uses the AOSP-standard
// `settings put system peak_refresh_rate` path with a readback. The exact
// PICO OS 6 settings key and the 19-mode panel matrix are verified on the
// real headset (真机待验, see docs/iterate/contracts/B-T50.md).

// DisplayMode is one parsed display mode.
type DisplayMode struct {
	ID        int      `json:"id"`
	Width     int      `json:"width"`
	Height    int      `json:"height"`
	RefreshHz float64  `json:"refresh_hz"`
	HDR       []string `json:"hdr,omitempty"`
	Raw       string   `json:"raw,omitempty"`
}

// DisplayStatusResult is the payload for `spacepro xr display status`.
type DisplayStatusResult struct {
	Current      *DisplayMode  `json:"current,omitempty"`
	Modes        []DisplayMode `json:"modes"`
	RefreshRates []float64     `json:"refresh_rates"`
	HDRTypes     []string      `json:"hdr_types,omitempty"`
	WideColor    bool          `json:"wide_color"`
	Source       string        `json:"source"`
}

// DisplaySetResult is the payload for `spacepro xr display set`.
type DisplaySetResult struct {
	DryRun             bool         `json:"dry_run,omitempty"`
	RequestedRefreshHz float64      `json:"requested_refresh_hz"`
	RequestedWidth     int          `json:"requested_width,omitempty"`
	RequestedHeight    int          `json:"requested_height,omitempty"`
	MatchedMode        *DisplayMode `json:"matched_mode,omitempty"`
	Commands           []string     `json:"commands"`
	Applied            bool         `json:"applied"`
	Readback           string       `json:"readback,omitempty"`
	Note               string       `json:"note,omitempty"`
}

var (
	// DisplayMode{id=0, width=3840, height=2160, refreshRate=90.0}
	reDisplayModeBlock = regexp.MustCompile(`DisplayMode\{([^}]*)\}`)
	reModeID           = regexp.MustCompile(`id=(\d+)`)
	reModeWidth        = regexp.MustCompile(`width=(\d+)`)
	reModeHeight       = regexp.MustCompile(`height=(\d+)`)
	reModeRefresh      = regexp.MustCompile(`refreshRate=([0-9]+(?:\.[0-9]+)?)`)
	// Loose forms: 3840x2160@90.0, 3840x2160 90.0 fps, "mode 0: 3840x2160 90.000004 fps".
	reWxHRefresh    = regexp.MustCompile(`(\d{3,5})x(\d{3,5})[@ ]([0-9]+(?:\.[0-9]+)?)`)
	reCurrentModeID = regexp.MustCompile(`modeId=(\d+)`)
	reHDRTypesList  = regexp.MustCompile(`mSupportedHdrTypes=\[([0-9,\s]+)\]`)
	reWideColor     = regexp.MustCompile(`Device supports wide color:\s*1`)
)

// ParseHDRTypes maps the Android HDR type bit codes to names (1 Dolby Vision,
// 2 HDR10, 3 HLG, 4 HDR10+).
func ParseHDRTypes(raw string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range reHDRTypesList.FindAllStringSubmatch(raw, -1) {
		for _, tok := range strings.Split(m[1], ",") {
			name := map[string]string{
				"1": "Dolby Vision",
				"2": "HDR10",
				"3": "HLG",
				"4": "HDR10+",
			}[strings.TrimSpace(tok)]
			if name != "" && !seen[name] {
				seen[name] = true
				out = append(out, name)
			}
		}
	}
	return out
}

// ParseDisplayModes extracts display modes from dumpsys display /
// SurfaceFlinger text, tolerating both the structured DisplayMode{...} form
// and loose WxH@Hz tokens. Duplicates (same resolution and rounded rate) are
// collapsed; results are sorted by resolution then refresh rate.
func ParseDisplayModes(raw string) []DisplayMode {
	byKey := map[string]DisplayMode{}
	add := func(m DisplayMode) {
		if m.Width <= 0 || m.Height <= 0 || m.RefreshHz <= 0 {
			return
		}
		key := fmt.Sprintf("%dx%d@%.1f", m.Width, m.Height, math.Round(m.RefreshHz*10)/10)
		if existing, ok := byKey[key]; ok {
			if m.ID != 0 && existing.ID == 0 {
				existing.ID = m.ID
				byKey[key] = existing
			}
			return
		}
		byKey[key] = m
	}

	for _, block := range reDisplayModeBlock.FindAllStringSubmatch(raw, -1) {
		body := block[1]
		m := DisplayMode{Raw: strings.TrimSpace(block[0])}
		if v := reModeID.FindStringSubmatch(body); len(v) == 2 {
			m.ID, _ = strconv.Atoi(v[1])
		}
		if v := reModeWidth.FindStringSubmatch(body); len(v) == 2 {
			m.Width, _ = strconv.Atoi(v[1])
		}
		if v := reModeHeight.FindStringSubmatch(body); len(v) == 2 {
			m.Height, _ = strconv.Atoi(v[1])
		}
		if v := reModeRefresh.FindStringSubmatch(body); len(v) == 2 {
			m.RefreshHz, _ = strconv.ParseFloat(v[1], 64)
		}
		add(m)
	}

	for _, m := range reWxHRefresh.FindAllStringSubmatch(raw, -1) {
		w, _ := strconv.Atoi(m[1])
		h, _ := strconv.Atoi(m[2])
		hz, _ := strconv.ParseFloat(m[3], 64)
		add(DisplayMode{Width: w, Height: h, RefreshHz: hz})
	}

	modes := make([]DisplayMode, 0, len(byKey))
	for _, m := range byKey {
		modes = append(modes, m)
	}
	sort.Slice(modes, func(i, j int) bool {
		if modes[i].Width != modes[j].Width {
			return modes[i].Width < modes[j].Width
		}
		if modes[i].Height != modes[j].Height {
			return modes[i].Height < modes[j].Height
		}
		return modes[i].RefreshHz < modes[j].RefreshHz
	})
	return modes
}

// ParseCurrentModeID returns the modeId from a DisplayDeviceInfo line.
func ParseCurrentModeID(raw string) int {
	m := reCurrentModeID.FindStringSubmatch(raw)
	if len(m) != 2 {
		return 0
	}
	id, _ := strconv.Atoi(m[1])
	return id
}

// SummarizeRefreshRates returns sorted unique rounded refresh rates.
func SummarizeRefreshRates(modes []DisplayMode) []float64 {
	seen := map[float64]bool{}
	var rates []float64
	for _, m := range modes {
		r := math.Round(m.RefreshHz*10) / 10
		if !seen[r] {
			seen[r] = true
			rates = append(rates, r)
		}
	}
	sort.Float64s(rates)
	return rates
}

// FindMatchingMode finds a mode matching the requested refresh (within 0.6 Hz
// to absorb 89.999996-style readings) and optional dimensions.
func FindMatchingMode(modes []DisplayMode, refresh float64, width, height int) *DisplayMode {
	var best *DisplayMode
	bestDelta := 0.6
	for i := range modes {
		m := &modes[i]
		delta := math.Abs(m.RefreshHz - refresh)
		if delta > bestDelta {
			continue
		}
		if width > 0 && m.Width != width {
			continue
		}
		if height > 0 && m.Height != height {
			continue
		}
		if best == nil || delta < bestDelta {
			best = m
			bestDelta = delta
		}
	}
	return best
}

func newDisplayCmd(app *cli.App) *cobra.Command {
	displayCmd := cli.NewGroupCommand(
		"display",
		"First-class headset display modes, HDR formats, wide-color and refresh-rate query/switch",
		"Parse the panel mode matrix from dumpsys display / SurfaceFlinger and switch the peak refresh rate with validation, confirmation gate, and readback.",
	)
	displayCmd.AddCommand(newDisplayStatusCmd(app), newDisplaySetCmd(app))
	return displayCmd
}

func newDisplayStatusCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "List display modes, refresh rates, HDR types, and wide-color support",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			dispOut, _ := client.Shell(ctx, `dumpsys display 2>/dev/null | grep -E 'DisplayDeviceInfo|DisplayMode|modeId' | head -n 80 || true`)
			sfOut, _ := client.Shell(ctx, `dumpsys SurfaceFlinger 2>/dev/null | grep -E 'Device supports wide color:|mSupportedHdrTypes|refresh' | head -n 40 || true`)

			modes := ParseDisplayModes(dispOut + "\n" + sfOut)
			hdr := ParseHDRTypes(dispOut + "\n" + sfOut)
			res := DisplayStatusResult{
				Modes:        modes,
				RefreshRates: SummarizeRefreshRates(modes),
				HDRTypes:     hdr,
				WideColor:    reWideColor.MatchString(sfOut),
				Source:       "dumpsys display + SurfaceFlinger",
			}
			if curID := ParseCurrentModeID(dispOut); curID != 0 {
				for i := range modes {
					if modes[i].ID == curID {
						cur := modes[i]
						res.Current = &cur
						break
					}
				}
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Space Pro Display Modes & HDR", color)
				if res.Current != nil {
					cli.PrintKV(w, "Current", fmt.Sprintf("mode#%d %dx%d @ %.1fHz", res.Current.ID, res.Current.Width, res.Current.Height, res.Current.RefreshHz))
				} else {
					cli.PrintKV(w, "Current", "not identified from modeId")
				}
				cli.PrintKV(w, "Refresh rates", formatRates(res.RefreshRates))
				cli.PrintKV(w, "HDR types", strings.Join(res.HDRTypes, ", "))
				cli.PrintKV(w, "Wide color", fmt.Sprintf("%t", res.WideColor))
				rows := make([][]string, 0, len(modes))
				for _, m := range modes {
					rows = append(rows, []string{strconv.Itoa(m.ID), fmt.Sprintf("%dx%d", m.Width, m.Height), strconv.FormatFloat(m.RefreshHz, 'f', 2, 64), strings.Join(m.HDR, ",")})
				}
				cli.PrintTable(w, []string{"MODE ID", "RESOLUTION", "REFRESH HZ", "HDR"}, rows)
			})
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newDisplaySetCmd(app *cli.App) *cobra.Command {
	var (
		refreshHz float64
		width     int
		height    int
	)
	cmd := &cobra.Command{
		Use:   "set --refresh <hz> [--width W] [--height H]",
		Short: "Validate and switch the headset peak refresh rate (AOSP settings path with readback; confirmation required)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if refreshHz < 24 || refreshHz > 240 {
				return cli.ValidationError("INVALID_REFRESH_RATE", fmt.Sprintf("--refresh must be between 24 and 240 Hz (got %.1f).", refreshHz))
			}
			hzToken := strconv.FormatFloat(refreshHz, 'f', -1, 64)
			putCmd := "settings put system peak_refresh_rate " + hzToken
			getCmd := "settings get system peak_refresh_rate"
			res := DisplaySetResult{
				RequestedRefreshHz: refreshHz,
				RequestedWidth:     width,
				RequestedHeight:    height,
				Commands:           []string{"adb shell " + putCmd, "adb shell " + getCmd},
				Note:               "The AOSP peak_refresh_rate key is used; the PICO OS 6 specific key/profile is verified on the real headset (真机待验).",
			}

			if app.Options.DryRun {
				res.DryRun = true
				return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "Display Refresh Switch Plan (Dry Run)", color)
					cli.PrintKV(w, "Requested", fmt.Sprintf("%.0f Hz", refreshHz))
					for _, c := range res.Commands {
						cli.PrintKV(w, "Command", c)
					}
				})
			}

			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			dispOut, _ := client.Shell(ctx, `dumpsys display 2>/dev/null | grep -E 'DisplayDeviceInfo|DisplayMode|modeId' | head -n 80 || true`)
			modes := ParseDisplayModes(dispOut)
			if len(modes) > 0 {
				match := FindMatchingMode(modes, refreshHz, width, height)
				if match == nil {
					return cli.ValidationError("INVALID_REFRESH_RATE",
						fmt.Sprintf("Requested %.0f Hz%s is not among the parsed display modes: %s.",
							refreshHz, dimensionSuffix(width, height), formatRates(SummarizeRefreshRates(modes)))).
						WithRemediation("Run `spacepro xr display status --json` to list supported rates.")
				}
				res.MatchedMode = match
			}

			nextCmd := fmt.Sprintf("spacepro xr display set --refresh %s --confirm", hzToken)
			if err := app.RequireConfirm(fmt.Sprintf("switch the headset display refresh rate to %.0f Hz", refreshHz), nextCmd); err != nil {
				return err
			}

			if _, err := client.Shell(ctx, putCmd); err != nil {
				return cli.RuntimeError("DISPLAY_SET_FAILED", fmt.Sprintf("settings put peak_refresh_rate failed: %s", strings.TrimSpace(err.Error())), err)
			}
			readback, _ := client.Shell(ctx, getCmd)
			res.Applied = true
			res.Readback = strings.TrimSpace(readback)

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Display Refresh Rate Switch", color)
				cli.PrintKV(w, "Requested", fmt.Sprintf("%.0f Hz", refreshHz))
				if res.MatchedMode != nil {
					cli.PrintKV(w, "Matched mode", fmt.Sprintf("#%d %dx%d @ %.2fHz", res.MatchedMode.ID, res.MatchedMode.Width, res.MatchedMode.Height, res.MatchedMode.RefreshHz))
				}
				cli.PrintKV(w, "Applied", cli.Badge("OK", color))
				cli.PrintKV(w, "Readback", emptyFallbackXR(res.Readback, "(empty)"))
				cli.PrintHint(w, res.Note, color)
			})
		},
	}
	cmd.Flags().Float64Var(&refreshHz, "refresh", 0, "Target refresh rate in Hz (required, e.g. 72 | 75 | 90 | 120)")
	cmd.Flags().IntVar(&width, "width", 0, "Optional target mode width for disambiguation")
	cmd.Flags().IntVar(&height, "height", 0, "Optional target mode height for disambiguation")
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func formatRates(rates []float64) string {
	parts := make([]string, 0, len(rates))
	for _, r := range rates {
		parts = append(parts, strconv.FormatFloat(r, 'f', -1, 64))
	}
	return strings.Join(parts, ", ")
}

func dimensionSuffix(w, h int) string {
	if w > 0 && h > 0 {
		return fmt.Sprintf(" at %dx%d", w, h)
	}
	return ""
}

func emptyFallbackXR(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}
