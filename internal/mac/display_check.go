package mac

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

//go:embed display_modes.js
var displayModesScript string

const displayTimingNote = "Hz describes the Mac display mode. Capture, encoded video and headset presentation FPS require separate measurements."

type displaySize [2]int

func (s displaySize) valid() bool { return s[0] > 0 && s[1] > 0 }

func (s displaySize) String() string {
	if !s.valid() {
		return "unknown"
	}
	return fmt.Sprintf("%dx%d", s[0], s[1])
}

type displayMode struct {
	Pixels displaySize `json:"pixels"`
	Hz     float64     `json:"hz"`
}

type checkedDisplay struct {
	cgID               uint32
	Number             int           `json:"number"`
	Kind               string        `json:"kind"`
	Main               bool          `json:"main"`
	Mirrored           bool          `json:"mirrored,omitempty"`
	Pixels             displaySize   `json:"pixels,omitzero"`
	LooksLike          displaySize   `json:"looks_like,omitzero"`
	RefreshHz          float64       `json:"refresh_hz,omitempty"`
	ModeListAvailable  bool          `json:"mode_list_available"`
	HzAtCurrentPixels  []float64     `json:"hz_at_current_pixels,omitempty"`
	FasterAtLowerSizes []displayMode `json:"faster_at_lower_sizes,omitempty"`
}

type displayReport struct {
	Platform  string           `json:"platform"`
	Status    string           `json:"status"`
	ReadOnly  bool             `json:"read_only"`
	Displays  []checkedDisplay `json:"displays,omitempty"`
	Note      string           `json:"note"`
	Streams   *streamReport    `json:"stream_status,omitempty"`
	LogGrowth *psLogGrowth     `json:"ps_server_log_growth,omitempty"`
}

func newDisplayCheckCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var streams bool
	var sample time.Duration
	cmd := &cobra.Command{
		Use:   "display-check",
		Short: "Read physical and PICO virtual display pixels, UI scale, refresh rates and faster modes on this Mac",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("sample-log-writes") && (sample < time.Second || sample > 30*time.Second) {
				return cli.ValidationError("LOG_SAMPLE_DURATION", "Use a duration from 1s to 30s for --sample-log-writes.")
			}
			report := displayReport{Platform: hooks.goos(), ReadOnly: true}
			switch {
			case app.Options.DryRun:
				report.Status = "dry_run"
				report.Note = "Would read local system_profiler display information and query CoreGraphics for desktop modes."
				if streams {
					report.Note += " Would also read bounded tails of PICO Connect desktop and encoder logs."
				}
				if sample > 0 {
					report.Note += " Would sample the logical sizes of ps_server log files for " + sample.String() + "."
				}
			case report.Platform != "darwin":
				report.Status = "unavailable"
				report.Note = "Run this command on the Mac whose desktop is being streamed."
			default:
				ctx, cancel := context.WithTimeout(cmd.Context(), 15*time.Second+sample)
				defer cancel()
				if err := report.read(ctx, app.Runner); err != nil {
					return err
				}
				if sample > 0 {
					report.LogGrowth = samplePSLogGrowth(ctx, hooks, sample)
				}
				if streams && (report.LogGrowth == nil || report.LogGrowth.Status != "canceled") {
					report.Streams = inspectDisplayStreams(ctx, hooks.homeDir(), hooks.now(), report.Displays)
				}
			}
			return app.WriteResult(cmd, nil, report, report.render)
		},
	}
	cmd.Flags().BoolVar(&streams, "stream-status", false, "Match recent PICO Connect stream requests, stops and encoder reports to the online displays")
	cmd.Flags().DurationVar(&sample, "sample-log-writes", 0, "Sample logical ps_server log file growth for 1s to 30s. Use --stream-status to include desktop encoder counts")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// system_profiler can include hardware serials and user-assigned screen names.
// Only the fields below are read; names and transient IDs stay inside the probe.
type profilerDisplay struct {
	Name          string `json:"_name"`
	ID            string `json:"_spdisplays_displayID"`
	Pixels        string `json:"_spdisplays_pixels"`
	Resolution    string `json:"_spdisplays_resolution"`
	PixelText     string `json:"spdisplays_pixelresolution"`
	ResolutionTxt string `json:"spdisplays_resolution"`
	RefreshRate   string `json:"spdisplays_refresh_rate"`
	DisplayType   string `json:"spdisplays_display_type"`
	Connection    string `json:"spdisplays_connection_type"`
	Online        string `json:"spdisplays_online"`
	Main          string `json:"spdisplays_main"`
	Mirror        string `json:"spdisplays_mirror"`
}

var displaySizePattern = regexp.MustCompile(`(?i)\b([1-9][0-9]{0,4})\s*[x×]\s*([1-9][0-9]{0,4})\b`)
var displayRatePattern = regexp.MustCompile(`(?i)(?:@|^)\s*([0-9]+(?:[.,][0-9]+)?)\s*hz\b`)

func profileSize(fields ...string) displaySize {
	for _, field := range fields {
		if m := displaySizePattern.FindStringSubmatch(field); m != nil {
			w, _ := strconv.Atoi(m[1])
			h, _ := strconv.Atoi(m[2])
			return displaySize{w, h}
		}
	}
	return displaySize{}
}

func profileHz(fields ...string) float64 {
	for _, field := range fields {
		if m := displayRatePattern.FindStringSubmatch(field); m != nil {
			hz, _ := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
			return hz
		}
	}
	return 0
}

func (p profilerDisplay) kind() string {
	connection := strings.ToLower(p.Connection + " " + p.DisplayType)
	label := strings.ToLower(p.Name) + " " + connection
	if strings.Contains(label, "pico") && (strings.Contains(label, "streaming display") || strings.Contains(label, "virtual display")) {
		return "pico_virtual"
	}
	for _, marker := range []string{"virtual", "airplay", "sidecar", "screen sharing"} {
		if strings.Contains(label, marker) {
			return "other_virtual"
		}
	}
	for _, marker := range []string{"internal", "built-in", "builtin", "displayport", "hdmi", "thunderbolt", "dvi", "vga"} {
		if strings.Contains(connection, marker) {
			return "physical"
		}
	}
	// Some macOS versions omit the connection type even for a wired monitor.
	if p.Name != "" {
		return "likely_physical"
	}
	return "unknown"
}

type graphicsDisplay struct {
	ID        uint32        `json:"id"`
	Pixels    displaySize   `json:"pixels"`
	LooksLike displaySize   `json:"looks_like"`
	Hz        float64       `json:"hz"`
	Modes     []displayMode `json:"modes"`
}

func (r *displayReport) read(ctx context.Context, runner cli.CommandRunner) error {
	profile, err := runner.Run(ctx, "/usr/sbin/system_profiler", "SPDisplaysDataType", "-json")
	if err != nil {
		return cli.RuntimeError("DISPLAY_PROFILE_UNAVAILABLE", "macOS could not read the local display inventory.", err)
	}
	var inventory struct {
		GPUs []struct {
			Displays []profilerDisplay `json:"spdisplays_ndrvs"`
		} `json:"SPDisplaysDataType"`
	}
	if err := json.Unmarshal([]byte(profile.Stdout), &inventory); err != nil || inventory.GPUs == nil {
		return cli.RuntimeError("DISPLAY_PROFILE_INVALID", "macOS returned an unreadable display inventory.", err)
	}

	ids := make([]uint32, 0)
	for _, gpu := range inventory.GPUs {
		for _, p := range gpu.Displays {
			if p.Online == "spdisplays_no" || p.Online == "spdisplays_off" {
				continue
			}
			// system_profiler writes display IDs in hexadecimal, including digit-only IDs.
			id, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(p.ID), "0x"), 16, 32)
			if err != nil {
				id = 0
			}
			ids = append(ids, uint32(id))
			r.Displays = append(r.Displays, checkedDisplay{
				cgID:      uint32(id),
				Number:    len(r.Displays) + 1,
				Kind:      p.kind(),
				Main:      p.Main == "spdisplays_yes",
				Mirrored:  p.Mirror == "spdisplays_on",
				Pixels:    profileSize(p.Pixels, p.PixelText),
				LooksLike: profileSize(p.Resolution, p.ResolutionTxt),
				RefreshHz: profileHz(p.Resolution, p.ResolutionTxt, p.RefreshRate),
			})
		}
	}
	if len(r.Displays) == 0 {
		r.Status, r.Note = "no_displays", "macOS reported no online displays."
		return nil
	}
	snapshots := readGraphicsModes(ctx, runner, ids)
	r.Status, r.Note = "ok", displayTimingNote
	for i := range r.Displays {
		d := &r.Displays[i]
		if cg, ok := snapshots[ids[i]]; ok {
			if cg.Pixels.valid() && cg.LooksLike.valid() {
				// A zero CoreGraphics rate is common on adaptive displays. Keep
				// a profiler rate only if the two samples still describe the same mode.
				if cg.Hz > 0 || cg.Pixels != d.Pixels || cg.LooksLike != d.LooksLike {
					d.RefreshHz = cg.Hz
				}
				d.Pixels, d.LooksLike = cg.Pixels, cg.LooksLike
			}
			d.summarizeModes(cg.Modes)
		}
		if len(d.HzAtCurrentPixels) == 0 || d.RefreshHz <= 0 || !d.LooksLike.valid() {
			r.Status = "partial"
		}
	}
	return nil
}

func readGraphicsModes(ctx context.Context, runner cli.CommandRunner, ids []uint32) map[uint32]graphicsDisplay {
	var idArgs []string
	for _, id := range ids {
		if id != 0 {
			idArgs = append(idArgs, strconv.FormatUint(uint64(id), 10))
		}
	}
	if len(idArgs) == 0 {
		return nil
	}
	args := append([]string{"-l", "JavaScript", "-e", displayModesScript}, idArgs...)
	res, err := runner.Run(ctx, "/usr/bin/osascript", args...)
	var rows []graphicsDisplay
	if err != nil || json.Unmarshal([]byte(res.Stdout), &rows) != nil {
		return nil
	}
	byID := make(map[uint32]graphicsDisplay, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}
	return byID
}

func (d *checkedDisplay) summarizeModes(modes []displayMode) {
	d.ModeListAvailable = len(modes) > 0
	peak := make(map[displaySize]float64)
	for _, m := range modes {
		if !m.Pixels.valid() || m.Hz <= 0 {
			continue
		}
		hz := math.Round(m.Hz*1000) / 1000
		if m.Pixels == d.Pixels {
			d.HzAtCurrentPixels = append(d.HzAtCurrentPixels, hz)
		}
		peak[m.Pixels] = max(peak[m.Pixels], hz)
	}
	slices.Sort(d.HzAtCurrentPixels)
	d.HzAtCurrentPixels = slices.Compact(d.HzAtCurrentPixels)
	if !d.Pixels.valid() || d.RefreshHz <= 0 {
		return
	}

	// Keep the largest lower resolution for each meaningful gain in refresh,
	// preserving the aspect ratio and any faster option at the original size.
	fastest := max(d.RefreshHz, peak[d.Pixels])
	var smaller []displayMode
	for size, hz := range peak {
		if size[0] < d.Pixels[0] && size[0]*d.Pixels[1] == size[1]*d.Pixels[0] && hz > fastest {
			smaller = append(smaller, displayMode{Pixels: size, Hz: hz})
		}
	}
	sort.Slice(smaller, func(i, j int) bool { return smaller[i].Pixels[0] > smaller[j].Pixels[0] })
	for _, m := range smaller {
		// A 59.94 to 60 Hz variant alone does not justify a lower resolution.
		if m.Hz > fastest+0.5 {
			d.FasterAtLowerSizes = append(d.FasterAtLowerSizes, m)
			fastest = m.Hz
		}
	}
}

func hzText(hz float64) string {
	if hz <= 0 {
		return "unreported"
	}
	return strconv.FormatFloat(math.Round(hz*1000)/1000, 'f', -1, 64)
}

func (r displayReport) render(w io.Writer, color bool) {
	cli.PrintHeader(w, "Mac display modes", color)
	if len(r.Displays) > 0 {
		var rows [][]string
		for _, d := range r.Displays {
			label := strconv.Itoa(d.Number)
			if d.Main {
				label += " (main)"
			}
			if d.Mirrored {
				label += " (mirrored)"
			}
			var rates []string
			for _, hz := range d.HzAtCurrentPixels {
				rates = append(rates, hzText(hz))
			}
			atSize := strings.Join(rates, ", ")
			if !d.ModeListAvailable {
				atSize = "unavailable"
			} else if atSize == "" {
				atSize = "unreported"
			}
			kind := strings.ReplaceAll(d.Kind, "_", " ")
			if d.Kind == "pico_virtual" {
				kind = "PICO virtual"
			}
			rows = append(rows, []string{label, kind, d.Pixels.String(), d.LooksLike.String(), hzText(d.RefreshHz), atSize})
		}
		cli.PrintTable(w, []string{"DISPLAY", "PATH", "MODE PIXELS", "LOOKS LIKE", "CURRENT HZ", "HZ AT THESE PIXELS"}, rows)
		for _, d := range r.Displays {
			if len(d.FasterAtLowerSizes) > 0 {
				var options []string
				for _, m := range d.FasterAtLowerSizes {
					options = append(options, fmt.Sprintf("%s @ %s Hz", m.Pixels, hzText(m.Hz)))
				}
				fmt.Fprintf(w, "Display %d faster modes: %s\n", d.Number, strings.Join(options, ", "))
			}
		}
	}
	cli.PrintHint(w, r.Note, color)
	if r.Streams != nil {
		r.Streams.render(w, color)
	}
	if r.LogGrowth != nil {
		r.LogGrowth.render(w)
	}
}
