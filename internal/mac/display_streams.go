package mac

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const streamFreshness = 30 * time.Second

type encoderSample struct {
	EndedAt    string `json:"ended_at"`
	IntervalMs int    `json:"interval_ms"`
	Frames     int    `json:"frames"`
}

type displayStream struct {
	Number       int            `json:"number"`
	Control      string         `json:"last_control"`
	ControlAt    string         `json:"last_control_at,omitempty"`
	LastStatsAt  string         `json:"last_desktop_stats_at,omitempty"`
	LastActivity string         `json:"last_activity_at,omitempty"`
	LastEncoder  *encoderSample `json:"last_encoder,omitempty"`
	Evidence     string         `json:"evidence"`

	token    uint64
	request  string
	control  time.Time
	stats    time.Time
	activity time.Time
	window   []streamWindow
}

type streamWindow struct{ start, end time.Time }

type streamReport struct {
	ObservedAt          string           `json:"observed_at"`
	RecentSeconds       int              `json:"recent_seconds"`
	SDK                 streamSource     `json:"sdk"`
	Encoder             streamSource     `json:"encoder"`
	Displays            []displayStream  `json:"displays"`
	RecentEncoderCount  int              `json:"recent_encoder_count"`
	ThreeStreamEvidence string           `json:"three_stream_evidence"`
	LastAddition        *displayAddition `json:"last_virtual_display_addition,omitempty"`
}

type displayAddition struct {
	Result       string `json:"result"`
	At           string `json:"at"`
	LimitMessage bool   `json:"three_display_limit_logged_during_request,omitempty"`
}

func streamStamp(at time.Time) string { return at.Format(time.RFC3339Nano) }

func inspectDisplayStreams(ctx context.Context, home string, now time.Time, displays []checkedDisplay) *streamReport {
	r := &streamReport{ObservedAt: streamStamp(now), RecentSeconds: int(streamFreshness.Seconds())}
	if home == "" {
		r.SDK.Status, r.Encoder.Status = "unavailable", "unavailable"
		r.summarize(displays, nil, now)
		return r
	}
	base := filepath.Join(home, "Library", "Application Support")
	sdk, sdkSource := readStreamSource(ctx, filepath.Join(base, "PICO Connect TMP", "logs"), "pico_connect_sdk", now.Location(), sdkStreamEvents)
	encoder, encoderSource := readStreamSource(ctx, filepath.Join(base, "PICO Streaming Service", "swan"), "ps_server", now.Location(), encoderStreamEvents)
	r.SDK, r.Encoder = sdkSource, encoderSource
	r.summarize(displays, orderedStreamEvents(append(sdk, encoder...)), now)
	return r
}

func (d *displayStream) setControl(kind string, at time.Time) {
	d.Control, d.ControlAt, d.control = kind, streamStamp(at), at
}

func (d *displayStream) closed() bool {
	return d.Control == "stop_requested" || d.Control == "disconnected" || d.Control == "failed"
}

func (r *streamReport) summarize(displays []checkedDisplay, events []streamEvent, now time.Time) {
	r.Displays = make([]displayStream, len(displays))
	byID := make(map[uint32]*displayStream, len(displays))
	for i, d := range displays {
		r.Displays[i] = displayStream{Number: d.Number, Control: "unobserved"}
		if d.cgID != 0 {
			byID[d.cgID] = &r.Displays[i]
		}
	}
	bindings := make(map[string]streamEvent)
	pendingAdd := make(map[string]time.Time)
	var limitMessage time.Time
	resetSeen := false
	for _, event := range events {
		if event.at.After(now) {
			continue
		}
		switch event.kind {
		case "add_requested":
			pendingAdd[event.request] = event.at
			limitMessage = time.Time{}
			r.LastAddition = &displayAddition{Result: "requested", At: streamStamp(event.at)}
			continue
		case "add_limit_three":
			// This diagnostic has no request ID. Attribute only within one
			// outstanding add, between its request and correlated failed reply.
			if len(pendingAdd) == 1 {
				limitMessage = event.at
			}
			continue
		case "add_accepted", "add_failed", "add_unknown":
			requested, ok := pendingAdd[event.request]
			if ok {
				r.LastAddition = &displayAddition{Result: strings.TrimPrefix(event.kind, "add_"), At: streamStamp(event.at)}
				r.LastAddition.LimitMessage = event.kind == "add_failed" && len(pendingAdd) == 1 &&
					!limitMessage.Before(requested) && event.at.Sub(requested) < 10*time.Second
				delete(pendingAdd, event.request)
			}
			limitMessage = time.Time{}
			continue
		case "stop_all", "disconnected":
			clear(bindings)
			resetSeen = true
			if event.kind == "disconnected" {
				clear(pendingAdd)
			}
			for _, d := range byID {
				if d.token != 0 {
					d.request, d.window = "", nil
					kind := event.kind
					if kind == "stop_all" {
						kind = "stop_requested"
					}
					d.setControl(kind, event.at)
					d.activity = event.at
				}
			}
			continue
		case "bind":
			// Handles can be reused. Replace the binding even for an offline
			// display, which also invalidates any older online association.
			bindings[event.object] = event
			continue
		case "encoded":
			bind, ok := bindings[event.object]
			if !ok || event.at.Sub(bind.at) > streamFreshness {
				continue
			}
			event.token = bind.token
		}
		d := byID[uint32(event.token)]
		if d == nil {
			continue
		}
		if resetSeen && d.token == 0 && (event.kind == "accepted" || event.kind == "failed" || event.kind == "response_unknown") {
			continue
		}
		if d.token != 0 && d.token != event.token {
			// Recycled CG IDs can refer to a different SDK display. A new
			// scoped start is the only control event that establishes a new epoch.
			if event.kind != "requested" {
				continue
			}
			*d = displayStream{Number: d.Number, Control: "unobserved"}
		}
		if event.kind == "requested" || event.kind == "stop_requested" {
			// A new request can replace the encoder object. Require a fresh
			// display binding before attributing another interval to this source.
			for key, bind := range bindings {
				if uint32(bind.token) == uint32(event.token) {
					delete(bindings, key)
				}
			}
		}
		d.token = event.token
		d.observe(event, now)
	}
	bothSourcesRead := r.SDK.Status == "read" && r.SDK.recognized && r.Encoder.Status == "read" && r.Encoder.recognized
	for i := range r.Displays {
		d := &r.Displays[i]
		d.Evidence = d.classify(now, bothSourcesRead)
		if d.Evidence == "recent_encoder_frames" {
			r.RecentEncoderCount++
		}
		if !d.activity.IsZero() {
			d.LastActivity = streamStamp(d.activity)
		}
	}
	switch {
	case len(displays) < 3:
		r.ThreeStreamEvidence = "fewer_than_three_displays_enumerated"
	case recentTriple(r.Displays):
		r.ThreeStreamEvidence = "three_overlapping_encoder_intervals_observed"
	case r.Encoder.Status == "read" && r.Encoder.recognized:
		r.ThreeStreamEvidence = "three_overlapping_encoder_intervals_not_observed"
	default:
		r.ThreeStreamEvidence = "unknown"
	}
}

func (d *displayStream) observe(e streamEvent, now time.Time) {
	switch e.kind {
	case "requested":
		d.request, d.window = e.request, nil
		d.setControl(e.kind, e.at)
	case "stop_requested":
		d.request, d.window = "", nil
		d.setControl(e.kind, e.at)
	case "accepted", "failed", "response_unknown":
		// A delayed response to an old start must not reopen a stopped stream.
		if d.Control != "unobserved" && (d.Control != "requested" || d.request != e.request) {
			return
		}
		d.request = e.request
		d.setControl(e.kind, e.at)
	case "desktop_stats":
		d.stats, d.LastStatsAt = e.at, streamStamp(e.at)
	case "encoded":
		d.LastEncoder = &encoderSample{EndedAt: streamStamp(e.at), IntervalMs: e.interval, Frames: e.frames}
		start := e.at.Add(-time.Duration(e.interval) * time.Millisecond)
		// Intervals crossing a new request or stop cannot establish concurrent streams.
		if !d.closed() && e.frames > 0 && !start.Before(d.control) && !start.Before(now.Add(-streamFreshness)) {
			d.window = append(d.window, streamWindow{start, e.at})
		}
	}
	d.activity = e.at
}

func (d displayStream) classify(now time.Time, bothSourcesRead bool) string {
	switch {
	case d.closed():
		return "last_control_" + d.Control
	case len(d.window) != 0:
		return "recent_encoder_frames"
	case !d.stats.IsZero() && !d.stats.Before(d.control) && now.Sub(d.stats) <= streamFreshness:
		return "recent_desktop_stats_only"
	case !d.activity.IsZero() && now.Sub(d.activity) > streamFreshness:
		return "historical_only"
	case !d.activity.IsZero():
		return "last_observation_only"
	case bothSourcesRead:
		return "not_observed_in_readable_tail"
	default:
		return "unknown"
	}
}

func recentTriple(displays []displayStream) bool {
	// Coalesce each screen's intervals first so overlapping callbacks from one
	// encoder can never be counted as two screens. Touching endpoints do not overlap.
	type edge struct {
		at    time.Time
		delta int
	}
	var edges []edge
	for _, d := range displays {
		windows := d.window
		slices.SortFunc(windows, func(a, b streamWindow) int { return a.start.Compare(b.start) })
		for i := 0; i < len(windows); {
			w := windows[i]
			i++
			for i < len(windows) && !windows[i].start.After(w.end) {
				if windows[i].end.After(w.end) {
					w.end = windows[i].end
				}
				i++
			}
			edges = append(edges, edge{w.start, 1}, edge{w.end, -1})
		}
	}
	slices.SortFunc(edges, func(a, b edge) int {
		if n := a.at.Compare(b.at); n != 0 {
			return n
		}
		return a.delta - b.delta
	})
	n := 0
	for _, e := range edges {
		n += e.delta
		if n >= 3 {
			return true
		}
	}
	return false
}

func (r *streamReport) render(w io.Writer, color bool) {
	cli.PrintHeader(w, "PICO Connect stream evidence", color)
	var rows [][]string
	for _, d := range r.Displays {
		enc := "unobserved"
		if d.LastEncoder != nil {
			enc = fmt.Sprintf("%d frames / %.3g s", d.LastEncoder.Frames, float64(d.LastEncoder.IntervalMs)/1000)
		}
		when := d.LastActivity
		if when == "" {
			when = "unobserved"
		}
		rows = append(rows, []string{strconv.Itoa(d.Number), d.Control, enc, when, strings.ReplaceAll(d.Evidence, "_", " ")})
	}
	cli.PrintTable(w, []string{"DISPLAY", "LAST CONTROL", "LAST ENCODER", "LAST OBSERVATION", "EVIDENCE"}, rows)
	fmt.Fprintf(w, "Recent encoder output: %d of %d displays (%d s). SDK %s, encoder %s.\n",
		r.RecentEncoderCount, len(r.Displays), r.RecentSeconds, r.SDK.Status, r.Encoder.Status)
	if a := r.LastAddition; a != nil {
		fmt.Fprintf(w, "Last new virtual display request: %s at %s.\n", a.Result, a.At)
		if a.LimitMessage {
			cli.PrintHint(w, "PICO logged its three-display allocation limit during this request to create another display.", color)
		}
	}
	cli.PrintHint(w, strings.ReplaceAll(r.ThreeStreamEvidence, "_", " ")+". Headset delivery and presentation require receiver measurements.", color)
}
