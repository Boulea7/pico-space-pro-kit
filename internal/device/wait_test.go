package device

import (
	"context"
	"testing"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// scriptedPoll returns a Poll that serves TargetSnapshots from a sequence and
// records how many times it was called.
type scriptedPoll struct {
	snaps []TargetSnapshot
	calls int
}

func (s *scriptedPoll) poll(_ context.Context) (TargetSnapshot, error) {
	i := s.calls
	s.calls++
	if i >= len(s.snaps) {
		return s.snaps[len(s.snaps)-1], nil
	}
	return s.snaps[i], nil
}

func eventTypes(evs []WaitEvent) []string {
	out := make([]string, len(evs))
	for i, e := range evs {
		out[i] = e.Event
	}
	return out
}

func TestRunWaitOfflineToOnlineSequence(t *testing.T) {
	clock := newFakeClock()
	seq := &scriptedPoll{snaps: []TargetSnapshot{
		{Online: false, Serial: "192.0.2.10:15555", Transport: "wifi", State: "offline"},
		{Online: false, Serial: "192.0.2.10:15555", Transport: "wifi", State: "offline"},
		{Online: true, Serial: "192.0.2.10:15555", Transport: "wifi", State: "device"},
	}}
	var streamed []WaitEvent
	cfg := WaitConfig{
		Transport: "wifi",
		Timeout:   60_000_000_000, // 60s
		Interval:  10_000_000_000, // 10s
		Now:       clock.now,
		Sleep:     clock.advanceSleep(),
		Poll:      seq.poll,
		Emit:      func(ev WaitEvent) error { streamed = append(streamed, ev); return nil },
	}

	sum, err := RunWait(context.Background(), cfg)
	if err != nil {
		t.Fatalf("expected online recovery, got err=%v", err)
	}
	if sum.FinalState != FinalOnline {
		t.Errorf("FinalState=%q want online", sum.FinalState)
	}
	if sum.Transitions != 1 {
		t.Errorf("Transitions=%d want 1", sum.Transitions)
	}
	if sum.WaitedSec != 20 {
		t.Errorf("WaitedSec=%v want 20 (two 10s fake sleeps)", sum.WaitedSec)
	}
	wantOrder := []string{EventOffline, EventReconnecting, EventReconnecting, EventOnline}
	if got := eventTypes(sum.Events); !equalStrings(got, wantOrder) {
		t.Errorf("event order=%v want %v", got, wantOrder)
	}
	if got := eventTypes(streamed); !equalStrings(got, wantOrder) {
		t.Errorf("streamed order=%v want %v", got, wantOrder)
	}
	// The online event carries the target identity and final attempt number.
	last := sum.Events[len(sum.Events)-1]
	if last.Attempt != 3 || last.Serial != "192.0.2.10:15555" || last.Transport != "wifi" {
		t.Errorf("unexpected terminal event: %+v", last)
	}
	if seq.calls != 3 {
		t.Errorf("poll calls=%d want 3", seq.calls)
	}
}

func TestRunWaitTimeoutSequence(t *testing.T) {
	clock := newFakeClock()
	seq := &scriptedPoll{snaps: []TargetSnapshot{
		{Online: false, Serial: testSerial("XR000041"), Transport: "usb", State: "offline"},
	}}
	cfg := WaitConfig{
		Transport: "usb",
		Timeout:   30_000_000_000,
		Interval:  10_000_000_000,
		Now:       clock.now,
		Sleep:     clock.advanceSleep(),
		Poll:      seq.poll,
	}

	sum, err := RunWait(context.Background(), cfg)
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if code := cli.ExitCodeOf(err); code != cli.ExitOffline {
		t.Errorf("exit code=%d want %d (err=%v)", code, cli.ExitOffline, err)
	}
	var ce *cli.CLIError
	if !asCLIError(err, &ce) || ce.Detail.Code != "WAIT_TIMEOUT" {
		t.Fatalf("expected WAIT_TIMEOUT CLIError, got %v", err)
	}
	if sum.FinalState != FinalTimeout {
		t.Errorf("FinalState=%q want timeout", sum.FinalState)
	}
	if sum.WaitedSec != 30 {
		t.Errorf("WaitedSec=%v want 30", sum.WaitedSec)
	}
	types := eventTypes(sum.Events)
	if len(types) == 0 || types[len(types)-1] != EventTimeout {
		t.Fatalf("last event must be timeout, got %v", types)
	}
	// offline baseline + reconnecting heartbeats on retries + terminal timeout.
	if types[0] != EventOffline {
		t.Errorf("first event=%q want offline", types[0])
	}
	reconnecting := 0
	for _, e := range types {
		if e == EventReconnecting {
			reconnecting++
		}
	}
	if reconnecting < 2 {
		t.Errorf("expected >=2 reconnecting heartbeats, got %v (%v)", reconnecting, types)
	}
}

func TestRunWaitImmediateOnline(t *testing.T) {
	clock := newFakeClock()
	seq := &scriptedPoll{snaps: []TargetSnapshot{
		{Online: true, Serial: testSerial("XR000042"), Transport: "usb", State: "device"},
	}}
	cfg := WaitConfig{
		Transport: "any", Timeout: time.Hour, Interval: 10_000_000_000,
		Now: clock.now, Sleep: clock.advanceSleep(), Poll: seq.poll,
	}
	sum, err := RunWait(context.Background(), cfg)
	if err != nil {
		t.Fatalf("immediate online should succeed: %v", err)
	}
	if sum.FinalState != FinalOnline || sum.Transitions != 0 || sum.WaitedSec != 0 {
		t.Errorf("unexpected immediate summary: %+v", sum)
	}
	if got := eventTypes(sum.Events); !equalStrings(got, []string{EventOnline}) {
		t.Errorf("events=%v want [online]", got)
	}
}

func TestRunWaitPollErrorPropagates(t *testing.T) {
	clock := newFakeClock()
	cfg := WaitConfig{
		Transport: "any", Timeout: time.Hour, Interval: 10_000_000_000,
		Now: clock.now, Sleep: clock.advanceSleep(),
		Poll: func(context.Context) (TargetSnapshot, error) {
			return TargetSnapshot{}, cli.OfflineError("ADB_NOT_FOUND", "adb binary missing")
		},
	}
	_, err := RunWait(context.Background(), cfg)
	if err == nil || cli.ExitCodeOf(err) != cli.ExitOffline {
		t.Fatalf("expected offline error from poll, got %v", err)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func asCLIError(err error, target **cli.CLIError) bool {
	for err != nil {
		if ce, ok := err.(*cli.CLIError); ok {
			*target = ce
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
