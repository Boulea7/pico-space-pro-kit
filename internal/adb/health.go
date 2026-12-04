package adb

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

var deviceEpoch = regexp.MustCompile(`^[0-9]{1,12}\.[0-9]{3}$`)

func (c *Client) LogTime(ctx context.Context) (string, error) {
	out, err := c.Shell(ctx, "date +%s.%3N")
	if err != nil {
		return "", err
	}
	if !deviceEpoch.MatchString(out) {
		return "", cli.RuntimeError("DEVICE_CLOCK_UNKNOWN", "Cannot read device time for the log interval.", nil)
	}
	return out, nil
}

// Android event records identify the process even after its PID disappears.
// Adjacent half-open intervals avoid counting an event at a sample boundary twice.
func (c *Client) AppEvents(ctx context.Context, pkg, start, end string) (int, int, error) {
	if !deviceEpoch.MatchString(start) || !deviceEpoch.MatchString(end) || end < start {
		return 0, 0, cli.RuntimeError("LOG_INTERVAL_INVALID", "Device log interval is invalid.", nil)
	}
	out, err := c.ShellResult(ctx, "logcat -d -b events -v epoch -T "+start+" am_crash:I am_anr:I '*:S'")
	if err != nil {
		return 0, 0, err
	}
	if out.StdoutTruncated || out.Stderr != "" || out.ExitCode != 0 {
		return 0, 0, cli.RuntimeError("APP_EVENTS_INCOMPLETE", "Could not read the complete Android event interval.", nil)
	}
	crashes, anrs := 0, 0
	for _, line := range strings.Split(out.Stdout, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] < start || fields[0] >= end {
			continue
		}
		header, body, ok := strings.Cut(line, ":[")
		if !ok {
			header, body, ok = strings.Cut(line, ": [")
		}
		record := strings.Split(body, ",")
		if !ok || len(record) < 3 {
			continue
		}
		name := strings.TrimSpace(record[2])
		if name != pkg && !strings.HasPrefix(name, pkg+":") {
			continue
		}
		tags := strings.Fields(header)
		if len(tags) == 0 {
			continue
		}
		switch tags[len(tags)-1] {
		case "am_crash":
			crashes++
		case "am_anr":
			anrs++
		}
	}
	return crashes, anrs, nil
}

var totalPSS = regexp.MustCompile(`TOTAL\s+PSS:\s*(\d+)|TOTAL\s+(\d+)\s+\d+`)

func TotalPSSKB(raw string) int64 {
	m := totalPSS.FindStringSubmatch(raw)
	if m == nil {
		return 0
	}
	n, _ := strconv.ParseInt(m[1]+m[2], 10, 64)
	return n
}

func Wait(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
