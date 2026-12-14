package device

import (
	"context"
	"fmt"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// NDJSON event names emitted by `spacepro device wait`.
const (
	EventOnline       = "online"
	EventOffline      = "offline"
	EventReconnecting = "reconnecting"
	EventTimeout      = "timeout"
)

// Terminal final-state values in WaitSummary.
const (
	FinalOnline  = "online"
	FinalTimeout = "timeout"
)

// WaitEvent is one streamed NDJSON line for `spacepro device wait --ndjson`.
type WaitEvent struct {
	TS        string `json:"ts"`
	Event     string `json:"event"`
	Serial    string `json:"serial,omitempty"`
	Transport string `json:"transport,omitempty"`
	Attempt   int    `json:"attempt"`
}

// WaitSummary is the terminal state of a wait run (also the JSON `data` payload).
type WaitSummary struct {
	WaitedSec   float64     `json:"waited_sec"`
	Transitions int         `json:"transitions"`
	FinalState  string      `json:"final_state"`
	Events      []WaitEvent `json:"events,omitempty"`
}

// TargetSnapshot is the transport-filtered best target from one device poll.
type TargetSnapshot struct {
	Online    bool
	Serial    string
	Transport string // usb | wifi
	State     string // device | offline | unauthorized | ...
}

// WaitConfig drives the wait state machine. Clock/sleep/poll are injectable so
// the offline test suite can script state sequences with a fake clock.
type WaitConfig struct {
	Transport string
	Timeout   time.Duration
	Interval  time.Duration
	Now       func() time.Time
	Sleep     func(ctx context.Context, d time.Duration) error
	Poll      func(ctx context.Context) (TargetSnapshot, error)
	// Emit, when set, receives every event as it happens (NDJSON streaming or
	// human line output). Events are always collected in WaitSummary.Events.
	Emit func(WaitEvent) error
}

// RunWait polls the target until it comes online or the timeout elapses.
// Online returns (summary, nil) with FinalState=online; timeout returns the
// summary plus a *cli.CLIError with ExitOffline (3) and code WAIT_TIMEOUT.
func RunWait(ctx context.Context, cfg WaitConfig) (WaitSummary, error) {
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	sleep := cfg.Sleep
	if sleep == nil {
		sleep = defaultWaitSleep
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = time.Hour
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 10 * time.Second
	}

	sum := WaitSummary{Events: []WaitEvent{}}
	start := now()
	deadline := start.Add(cfg.Timeout)
	attempt := 0
	haveBaseline := false
	lastOnline := false
	var lastSnap TargetSnapshot

	emit := func(ev WaitEvent) {
		ev.TS = now().UTC().Format(time.RFC3339Nano)
		sum.Events = append(sum.Events, ev)
		if cfg.Emit != nil {
			_ = cfg.Emit(ev)
		}
	}

	for {
		if err := ctx.Err(); err != nil {
			return sum, err
		}
		attempt++

		// A retry heartbeat is emitted before every re-poll while the target is
		// still offline, giving NDJSON consumers the reconnecting sequence.
		if haveBaseline && !lastOnline {
			emit(WaitEvent{
				Event:     EventReconnecting,
				Attempt:   attempt,
				Serial:    lastSnap.Serial,
				Transport: lastSnap.Transport,
			})
		}

		snap, err := cfg.Poll(ctx)
		if err != nil {
			return sum, err
		}
		lastSnap = snap
		ev := WaitEvent{Attempt: attempt, Serial: snap.Serial, Transport: snap.Transport}

		if !haveBaseline {
			haveBaseline = true
			lastOnline = snap.Online
			if snap.Online {
				ev.Event = EventOnline
				emit(ev)
				sum.FinalState = FinalOnline
				sum.WaitedSec = elapsedSeconds(now(), start)
				return sum, nil
			}
			ev.Event = EventOffline
			emit(ev)
		} else if snap.Online != lastOnline {
			sum.Transitions++
			lastOnline = snap.Online
			if snap.Online {
				ev.Event = EventOnline
				emit(ev)
				sum.FinalState = FinalOnline
				sum.WaitedSec = elapsedSeconds(now(), start)
				return sum, nil
			}
			ev.Event = EventOffline
			emit(ev)
		}

		cur := now()
		if !cur.Before(deadline) {
			emit(WaitEvent{
				Event:     EventTimeout,
				Attempt:   attempt,
				Serial:    snap.Serial,
				Transport: snap.Transport,
			})
			sum.FinalState = FinalTimeout
			sum.WaitedSec = elapsedSeconds(cur, start)
			return sum, cli.NewError(cli.ExitOffline, "WAIT_TIMEOUT",
				fmt.Sprintf("device transport=%s did not come online within %s (polls=%d, transitions=%d).",
					cfg.Transport, cfg.Timeout, attempt, sum.Transitions)).
				WithRemediation("Run `spacepro device reconnect --confirm` (check USB-C cable or the Wi-Fi ADB endpoint), then re-run `spacepro device wait`.").
				WithNextCommands("spacepro device reconnect --confirm", "spacepro device ready --json")
		}

		waitDur := cfg.Interval
		if remaining := deadline.Sub(cur); remaining < waitDur {
			waitDur = remaining
		}
		if waitDur <= 0 {
			waitDur = cfg.Interval
		}
		if err := sleep(ctx, waitDur); err != nil {
			return sum, err
		}
	}
}

func defaultWaitSleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func elapsedSeconds(now, start time.Time) float64 {
	return float64(now.Sub(start).Milliseconds()) / 1000.0
}

// SelectTarget picks the deterministic watch target from `adb devices -l`
// records. Transport filters usb|wifi|any. Among matching records an online
// ("device") one wins; when several are online the USB transport is preferred
// (same rule as adb.Client.ResolveDevice).
func SelectTarget(devs []adb.Device, transport string) TargetSnapshot {
	var filtered []adb.Device
	for _, d := range devs {
		switch transport {
		case "usb":
			if d.Transport == "usb" {
				filtered = append(filtered, d)
			}
		case "wifi":
			if d.Transport == "wifi" {
				filtered = append(filtered, d)
			}
		default:
			filtered = append(filtered, d)
		}
	}

	var fallback *adb.Device
	var online *adb.Device
	for i := range filtered {
		d := filtered[i]
		if fallback == nil {
			fallback = &d
		}
		if d.State == "device" {
			if online == nil {
				online = &d
			}
			if d.Transport == "usb" {
				online = &d
				break
			}
		}
	}
	chosen := fallback
	if online != nil {
		chosen = online
	}
	if chosen == nil {
		return TargetSnapshot{}
	}
	return TargetSnapshot{
		Online:    chosen.State == "device",
		Serial:    chosen.Serial,
		Transport: chosen.Transport,
		State:     chosen.State,
	}
}
