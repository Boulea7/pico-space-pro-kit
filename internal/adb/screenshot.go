package adb

import (
	"context"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

var wakeState = regexp.MustCompile(`(?m)^\s*mWakefulness=(\w+)\b`)

func (c *Client) Wakefulness(ctx context.Context) (string, error) {
	out, err := c.Shell(ctx, "dumpsys power")
	if err != nil {
		return "", err
	}
	m := wakeState.FindStringSubmatch(out)
	if m == nil {
		return "", cli.RuntimeError("WAKE_STATE_UNKNOWN", "Android did not report mWakefulness.", nil)
	}
	return m[1], nil
}

func (c *Client) Wake(ctx context.Context) error {
	if _, err := c.Shell(ctx, "input keyevent KEYCODE_WAKEUP"); err != nil {
		return err
	}
	deadline, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	for {
		state, err := c.Wakefulness(deadline)
		if err != nil {
			return err
		}
		if state == "Awake" {
			return nil
		}
		select {
		case <-deadline.Done():
			return cli.ConflictError("HEADSET_ASLEEP", "Headset did not reach mWakefulness=Awake.", "Put on the headset and retry.")
		case <-time.After(200 * time.Millisecond):
		}
	}
}

var focusID = regexp.MustCompile(`mCurrentFocus=Window\{([^ }]+)`)
var windowID = regexp.MustCompile(`^Window #\d+ Window\{([^ }]+)`)
var secureFlag = regexp.MustCompile(`\b(?:FLAG_)?SECURE\b`)
var numericFlags = regexp.MustCompile(`\bfl=(?:0x|#)([[:xdigit:]]+)`)

// Match flags on the focused window only. Background secure windows often remain in the dump.
func focusedSecure(dump string) bool {
	focus := focusID.FindStringSubmatch(dump)
	if focus == nil {
		return false
	}
	active := false
	for _, line := range strings.Split(dump, "\n") {
		line = strings.TrimSpace(line)
		if m := windowID.FindStringSubmatch(line); m != nil {
			active = m[1] == focus[1]
			continue
		}
		if active && strings.Contains(line, "fl=") {
			if secureFlag.MatchString(line) {
				return true
			}
			if m := numericFlags.FindStringSubmatch(line); m != nil {
				flags, _ := strconv.ParseUint(m[1], 16, 64)
				if flags&0x2000 != 0 {
					return true
				}
			}
		}
	}
	return false
}

type Screenshot struct {
	File   string `json:"file"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// CapturePNG publishes only complete, decodable images, even when screencap exits zero with text.
func (c *Client) CapturePNG(ctx context.Context, path string, wantW, wantH int) (Screenshot, error) {
	var shot Screenshot
	windows, err := c.ShellResult(ctx, "dumpsys window")
	if err != nil {
		return shot, err
	}
	if windows.StdoutTruncated {
		return shot, cli.RuntimeError("WINDOW_STATE_INCOMPLETE", "Android window dump was truncated; cannot check the focused window.", nil)
	}
	if focusedSecure(windows.Stdout) {
		return shot, cli.ConflictError("CAPTURE_SECURE", "The focused window uses FLAG_SECURE.", "Switch to a capturable foreground window.")
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".spacepro-shot-*")
	if err != nil {
		return shot, cli.RuntimeError("SHOT_WRITE_FAILED", "Cannot create the screenshot in the output directory.", err)
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	args := []string{"exec-out", "screencap", "-p"}
	if stream, ok := c.Runner.(cli.StreamingRunner); ok {
		_, err = stream.RunWithEnvStream(ctx, nil, tmp, io.Discard, c.bin(), c.Args(args...)...)
	} else {
		var res cli.CmdResult
		res, err = c.Run(ctx, args...)
		if err == nil {
			_, err = io.WriteString(tmp, res.Stdout)
		}
	}
	if err != nil {
		return shot, cli.RuntimeError("CAPTURE_FAILED", "screencap failed. Check wakefulness and foreground FLAG_SECURE protection.", err)
	}
	if _, err = tmp.Seek(0, io.SeekStart); err != nil {
		return shot, err
	}
	cfg, err := png.DecodeConfig(tmp)
	if err != nil {
		return shot, cli.RuntimeError("INVALID_SCREENSHOT", "screencap returned no valid PNG header. Check headset sleep and FLAG_SECURE.", err)
	}
	if cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width) > 32_000_000/int64(cfg.Height) || (wantW > 0 && (cfg.Width != wantW || cfg.Height != wantH)) {
		return shot, cli.ValidationError("SCREENSHOT_RESOLUTION", "PNG dimensions exceed the capture limit or differ from the requested size.")
	}
	if _, err = tmp.Seek(0, io.SeekStart); err == nil {
		_, err = png.Decode(tmp)
	}
	if err != nil {
		return shot, cli.RuntimeError("INVALID_SCREENSHOT", "screencap returned an incomplete or corrupt PNG.", err)
	}
	if err = tmp.Close(); err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		return shot, cli.RuntimeError("SHOT_WRITE_FAILED", "Could not publish the verified PNG.", err)
	}
	return Screenshot{filepath.Base(path), cfg.Width, cfg.Height}, nil
}

func ParseShotSize(size string) (int, int, error) {
	if size == "" {
		return 0, 0, nil
	}
	w, h, ok := strings.Cut(size, "x")
	width, e := strconv.Atoi(w)
	height, f := strconv.Atoi(h)
	if !ok || e != nil || f != nil || width <= 0 || height <= 0 {
		return 0, 0, cli.ValidationError("INVALID_SIZE", "Use a positive width and height such as 1920x1080.")
	}
	return width, height, nil
}
