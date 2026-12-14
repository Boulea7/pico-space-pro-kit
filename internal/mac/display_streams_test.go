package mac

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func TestDisplayStreamLogFormats(t *testing.T) {
	const id = "4294967338"
	start := `NotifyReceiveEvent: receive event StartDisplayStreamingRequest, {proto}, json_str={"request_id":"private-fixture","streaming_params":[{"display_id":"4294967338"}]}, trailing`
	stop := `NotifyReceiveEvent: receive event StopDisplayStreamingRequest, {}, json_str={"display_ids":["4294967338"]}`
	response := `SendJsonEvent: send event StartDisplayStreamingResponse {request_id: "private-fixture" result { description: "Success" } streaming_params { display_id: "4294967338" resolution { width: 1920 } reason { description: "Success" } }}`
	encodedID := base64.StdEncoding.EncodeToString([]byte(id + "\x00"))
	stats := `NotifyReceiveEvent: receive event UpdateDesktopStreamingStatisticsEvent, {}, json_str={"content_type":"kStreamingContentDesktop","video_stream_stats":[{"description":"` + encodedID + `","frame_rate":"90"}]}`
	for _, tc := range []struct{ line, kind string }{
		{start, "requested"}, {stop, "stop_requested"}, {response, "accepted"},
		{strings.Replace(response, `reason { description: "Success"`, `reason { result_code: -1 description: "private unmatched text"`, 1), "failed"},
		{strings.Replace(response, `reason { description: "Success"`, `reason { description: "Unrecognized"`, 1), "response_unknown"},
		{stats, "desktop_stats"},
	} {
		got := sdkStreamEvents(tc.line)
		if len(got) != 1 || got[0].kind != tc.kind || got[0].token != 4294967338 {
			t.Fatalf("unexpected %s parse: %+v", tc.kind, got)
		}
	}
	for _, s := range []string{"display42", "0x2a", "42.0", "+42", "042", "18446744073709551616"} {
		if sdkDisplayToken(s) != 0 {
			t.Fatalf("accepted ambiguous display token %q", s)
		}
	}
	if rows := sdkStreamEvents(strings.Replace(stats, "kStreamingContentDesktop", "other", 1)); len(rows) != 0 {
		t.Fatal("classified non-desktop statistics")
	}
	bind := "[42|0xff]video_stream_encoder.cpp:70 OnFrame: {display_id=4294967338}, this= 0xab"
	callback := "[42|0xaa]video_stream_encoder.cpp:90 LogEncodeCallbackStats: video_info_encoder interval_ms=5000, frame_count=55, this= 0xab"
	b, c := encoderStreamEvents(bind), encoderStreamEvents(callback)
	if len(b) != 1 || len(c) != 1 || b[0].object != c[0].object || b[0].token != 4294967338 || c[0].frames != 55 || c[0].interval != 5000 {
		t.Fatal("could not link the callback to a process-scoped encoder")
	}
}

func TestDisplayStreamCLIPartialLogsAndPrivacy(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(home, "Library", "Application Support")
	sdk := filepath.Join(base, "PICO Connect TMP", "logs")
	encoder := filepath.Join(base, "PICO Streaming Service", "swan")
	for _, d := range []string{sdk, encoder} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Date(2025, 6, 7, 8, 9, 45, 0, time.FixedZone("fixture", 5*60*60))
	line := func(age int, s string) string {
		return "[" + now.Add(-time.Duration(age)*time.Second).Format("2006-01-02 15:04:05.000") + "] " + s + "\n"
	}
	start := `NotifyReceiveEvent: receive event StartDisplayStreamingRequest, {}, json_str={"request_id":"private-request","streaming_params":[{"display_id":"4294967322"},{"display_id":"4294967312"}]}`
	reply := `SendJsonEvent: send event StartDisplayStreamingResponse {request_id: "private-request" result { description: "Success" } streaming_params { display_id: "4294967322" reason { description: "Success" } } streaming_params { display_id: "4294967312" reason { description: "Success" } }}`
	stop := `NotifyReceiveEvent: receive event StopDisplayStreamingRequest, {}, json_str={"display_ids":["4294967312"]}`
	add := `NotifyReceiveEvent: receive event AddVirtualDisplayRequest, {}, json_str={"request_id":"private-add"}`
	denied := `SendJsonEvent: send event AddVirtualDisplayResponse {request_id: "private-add" result { result_code: -1 description: "unprinted reason" }}`
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(sdk, "pico_connect_sdk.1.log"), line(20, start)+line(19, reply))
	// Out-of-order control, duplicate rotated records, stale responses and a partial append.
	write(filepath.Join(sdk, "pico_connect_sdk.log"), line(4, stop)+line(19, reply)+line(3, reply)+line(8, add)+line(7, "client_impl.mm:22 AddVirtualDisplay: no more than 3")+line(6, denied)+strings.TrimSuffix(line(0, start), "\n"))
	write(filepath.Join(encoder, "ps_server.log"),
		line(11, "[20|0xff]video_stream_encoder.cpp:70 OnFrame: {display_id=4294967322}, this= 0xface")+
			line(10, "[20|0xaa]video_stream_encoder.cpp:90 LogEncodeCallbackStats: video_info_encoder interval_ms=5000, frame_count=35, this= 0xface"))
	runner := cli.NewFakeRunner()
	runner.StubContains("system_profiler", cli.CmdResult{Stdout: displayFixture(t, "profiler")}, nil)
	runner.StubContains("osascript", cli.CmdResult{Stdout: displayFixture(t, "graphics")}, nil)
	run := func(args ...string) string {
		t.Helper()
		app, out, errOut := newTestApp(runner)
		root := cli.NewRootCommand(app)
		RegisterMacCommandsWithHooks(root, app, Hooks{GOOS: "darwin", HomeDir: func() string { return home }, Now: func() time.Time { return now }})
		root.SetArgs(append([]string{"mac", "display-check"}, args...))
		if code := cli.Execute(root, app); code != 0 {
			t.Fatalf("exit %d: %s", code, errOut.String())
		}
		return out.String()
	}
	if out := run("--json"); strings.Contains(out, "stream_status") || strings.Contains(out, "last_encoder") {
		t.Fatal("the optional probe changed default output")
	}
	raw := run("--stream-status", "--no-redact", "--json")
	var env struct {
		Data displayReport `json:"data"`
	}
	if json.Unmarshal([]byte(raw), &env) != nil || env.Data.Streams == nil {
		t.Fatal("missing stream report")
	}
	s := env.Data.Streams
	if s.RecentEncoderCount != 1 || s.Displays[0].LastEncoder == nil || s.Displays[0].LastEncoder.Frames != 35 || s.Displays[1].Control != "stop_requested" || s.Displays[2].Evidence != "not_observed_in_readable_tail" {
		t.Fatalf("incorrect per-display evidence: %+v", s)
	}
	if s.LastAddition == nil || s.LastAddition.Result != "failed" || !s.LastAddition.LimitMessage {
		t.Fatal("missing independent virtual-display allocation failure")
	}
	human := run("--stream-status")
	for _, secret := range []string{home, "fixture-serial", "private-request", "private-add", "4294967", "0xface", "unprinted reason", "203.0.113.7"} {
		if strings.Contains(raw+human, secret) {
			t.Fatal("reported private log metadata")
		}
	}
	now = now.Add(time.Minute)
	if s := inspectDisplayStreams(context.Background(), home, now, []checkedDisplay{{Number: 1, cgID: 26}}); s.RecentEncoderCount != 0 || s.Displays[0].Evidence != "historical_only" || s.Displays[0].LastEncoder == nil {
		t.Fatal("historical sample described as fresh or lost")
	}
	empty := inspectDisplayStreams(context.Background(), t.TempDir(), now, []checkedDisplay{{Number: 1, cgID: 26}})
	if empty.SDK.Status != "unavailable" || empty.Encoder.Status != "unavailable" || empty.Displays[0].Evidence != "unknown" {
		t.Fatal("missing log was interpreted as zero streams")
	}
}

func TestDisplayStreamOverlappingIntervalsAndResets(t *testing.T) {
	now := time.Date(2025, 6, 7, 8, 9, 45, 0, time.UTC)
	displays := []checkedDisplay{{Number: 1, cgID: 41}, {Number: 2, cgID: 42}, {Number: 3, cgID: 43}}
	events := []streamEvent{}
	for i, d := range displays {
		object := fmt.Sprintf("fixture-%d", i)
		events = append(events, streamEvent{kind: "bind", at: now.Add(-20 * time.Second), token: uint64(d.cgID), object: object},
			streamEvent{kind: "encoded", at: now.Add(time.Duration(i-6) * time.Second), interval: 5000, frames: 3, object: object})
	}
	run := func(events []streamEvent) streamReport {
		r := streamReport{Encoder: streamSource{Status: "read", recognized: true}}
		r.summarize(displays, orderedStreamEvents(slices.Clone(events)), now)
		return r
	}
	if r := run(events); r.RecentEncoderCount != 3 || r.ThreeStreamEvidence != "three_overlapping_encoder_intervals_observed" {
		t.Fatal("missed overlapping intervals")
	}
	staggered := slices.Clone(events)
	staggered[1].at = now.Add(-18 * time.Second)
	if r := run(staggered); r.RecentEncoderCount != 3 || r.ThreeStreamEvidence == "three_overlapping_encoder_intervals_observed" {
		t.Fatal("non-overlapping active intervals combined")
	}
	for _, reset := range []string{"stop_all", "disconnected"} {
		next := append(slices.Clone(events), streamEvent{kind: reset, at: now.Add(-2 * time.Second)},
			streamEvent{kind: "encoded", at: now.Add(-time.Second), interval: 5000, frames: 3, object: "fixture-0"})
		if r := run(next); r.RecentEncoderCount != 0 || r.ThreeStreamEvidence == "three_overlapping_encoder_intervals_observed" {
			t.Fatalf("stale callback revived a stream after %s", reset)
		}
	}
	// Scoped restart invalidates that screen's object, including callbacks
	// whose reported interval starts after the new SDK response.
	restart := append(slices.Clone(events), streamEvent{kind: "stop_requested", token: 41, at: now.Add(-4 * time.Second)},
		streamEvent{kind: "requested", token: 41, request: "new", at: now.Add(-3 * time.Second)},
		streamEvent{kind: "accepted", token: 41, request: "new", at: now.Add(-2 * time.Second)},
		streamEvent{kind: "encoded", at: now, interval: 1000, frames: 4, object: "fixture-0"})
	if r := run(restart); r.RecentEncoderCount != 2 || r.Displays[0].Control != "accepted" {
		t.Fatal("reused an encoder binding across a scoped stop/start")
	}
}

func TestDisplayStreamUnknownWhenOnlyOneSourceIsReadable(t *testing.T) {
	now := time.Date(2025, 6, 7, 8, 9, 45, 0, time.UTC)
	displays := []checkedDisplay{{Number: 1, cgID: 1}, {Number: 2, cgID: 2}, {Number: 3, cgID: 3}}
	for _, tc := range []struct{ dir, file, line string }{
		{filepath.Join("PICO Connect TMP", "logs"), "pico_connect_sdk.log", `NotifyReceiveEvent: receive event StartDisplayStreamingRequest, {}, json_str={"request_id":"fixture","streaming_params":[{"display_id":"1"}]}`},
		{filepath.Join("PICO Streaming Service", "swan"), "ps_server.log", "[20|0xff]video_stream_encoder.cpp:70 OnFrame: {display_id=1}, this= 0xab"},
	} {
		home := t.TempDir()
		dir := filepath.Join(home, "Library", "Application Support", tc.dir)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, tc.file), []byte("[2025-06-07 08:09:44.000] "+tc.line+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		r := inspectDisplayStreams(t.Context(), home, now, displays)
		if !r.SDK.recognized && !r.Encoder.recognized {
			t.Fatal("fixture did not produce a readable source")
		}
		if got := r.Displays[2].Evidence; got != "unknown" {
			t.Errorf("one log source is unavailable, unmatched screen evidence = %q", got)
		}
	}
}
