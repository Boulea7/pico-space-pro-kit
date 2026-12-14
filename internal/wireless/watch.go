package wireless

import (
	"context"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/spf13/cobra"
)

type watchState struct {
	State     string `json:"state"`
	Transport string `json:"transport"`
	Wireless  string `json:"wireless"`
	USB       string `json:"usb"`
}

func watchSnapshot(devices []adb.Device, pin, target string) watchState {
	s := watchState{State: "offline", Transport: "none", Wireless: "missing", USB: "missing"}
	if target == "" {
		s.Wireless = "unselected"
	}
	usbCount := 0
	for _, d := range devices {
		switch {
		case d.Serial == target:
			s.Wireless = d.State
		case d.Transport == "usb" && (pin == "" || pin == d.Serial):
			usbCount++
			s.USB = d.State
		}
	}
	if usbCount > 1 {
		s.USB = "ambiguous"
	}
	switch {
	case s.Wireless == "device":
		s.State, s.Transport = "online", "wireless"
	case s.USB == "device":
		s.State, s.Transport = "online", "usb"
	case s.USB == "ambiguous":
		s.State = "ambiguous"
	case s.USB == "unauthorized" || s.Wireless == "unauthorized":
		s.State = "unauthorized"
	}
	return s
}

func observeWatch(ctx context.Context, client *adb.Client, target string) (watchState, []adb.Device) {
	devices, err := client.Devices(ctx)
	if err != nil {
		return watchState{State: "unavailable", Transport: "none", Wireless: "unknown", USB: "unknown"}, nil
	}
	return watchSnapshot(devices, client.Serial, target), devices
}

func recoverWatch(ctx context.Context, client *adb.Client, target string, s watchState, devices []adb.Device) bool {
	if s.State == "unavailable" {
		return false
	}
	retried := false
	if s.USB == "offline" {
		for _, d := range devices {
			if d.Transport == "usb" && d.State == "offline" && (client.Serial == "" || client.Serial == d.Serial) {
				_, _ = client.WithSerial(d.Serial).Run(ctx, "reconnect")
				retried = true
			}
		}
	}
	if target != "" && (s.Wireless == "offline" || s.Wireless == "missing") {
		// Remove only the stale target; resetting the server would also drop USB mappings.
		if s.Wireless == "offline" {
			_, _ = client.RunRaw(ctx, "disconnect", target)
		}
		_, _ = client.Connect(ctx, target)
		retried = true
	}
	return retried
}

func newWatchCmd(app *cli.App) *cobra.Command {
	var interval time.Duration
	var polls, port int
	cmd := &cobra.Command{
		Use:   "watch",
		Short: "Watch USB and wireless ADB transitions and reconnect the selected transport",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// A watch is a stream, including its terminal error or dry-run envelope.
			previous := app.Options.NDJSON
			app.Options.NDJSON = true
			defer func() { app.Options.NDJSON = previous }()
			if err := runWatch(cmd, app, interval, polls, port); err != nil {
				return app.WriteFailedResult(cmd, nil, nil, err, nil)
			}
			return nil
		},
	}
	cmd.Flags().DurationVar(&interval, "interval", 3*time.Second, "Delay between polls")
	cmd.Flags().IntVar(&polls, "count", 0, "Number of polls (0 watches until interrupted)")
	cmd.Flags().IntVar(&port, "adb-local-port", defaultADBLocalPort, "Wireless ADB bridge port")
	cli.AnnotateMutating(cmd, true)
	cli.AnnotateNoMCP(cmd)
	return cmd
}

func runWatch(cmd *cobra.Command, app *cli.App, interval time.Duration, polls, port int) error {
	if polls < 0 || interval <= 0 || port < 1 || port > 65535 {
		return cli.ValidationError("INVALID_WATCH_OPTIONS", "Use a positive interval, valid bridge port and nonnegative poll count.")
	}
	if app.Options.DryRun {
		return app.WriteResult(cmd, nil, map[string]any{"dry_run": true, "actions": []string{"observe transports", "reconnect offline target", "verify transport list"}}, nil)
	}
	if err := app.RequireConfirm("monitor and reconnect the ADB transport", "spacepro wireless watch --confirm"); err != nil {
		return err
	}
	client := adb.NewClient(app.Runner, app.DeviceSerial())
	if !client.Available() {
		return cli.OfflineError("ADB_NOT_FOUND", "Install Android platform-tools.")
	}
	target := net.JoinHostPort(net.IPv4(127, 0, 0, 1).String(), strconv.Itoa(port))
	pin := client.Serial

	if pin != "" {
		if _, _, err := net.SplitHostPort(pin); err == nil || strings.Contains(pin, "._adb") {
			target = pin
		} else {
			target = ""

		}
	}
	last := watchState{}
	emit := func(s watchState) error {
		if s == last {
			return nil
		}
		last = s
		return app.WriteNDJSON(cli.Envelope{OK: true, SchemaVersion: cli.SchemaVersion, Command: cli.CommandName(cmd), Data: s})
	}
	for i := 0; polls == 0 || i < polls; i++ {
		ctx := cmd.Context()
		if ctx.Err() != nil {
			return nil
		}
		poll, cancel := context.WithTimeout(ctx, 8*time.Second)
		s, devs := observeWatch(poll, client, target)
		if err := emit(s); err != nil {
			cancel()
			return err
		}
		if recoverWatch(poll, client, target, s, devs) {
			// Only a fresh device listing confirms the result of a reconnect attempt.
			s, _ = observeWatch(poll, client, target)
			if err := emit(s); err != nil {
				cancel()
				return err
			}
		}
		cancel()
		if polls > 0 && i+1 == polls {
			break
		}
		if adb.Wait(ctx, interval) != nil {
			return nil
		}
	}
	if last.State == "unauthorized" {
		return cli.AuthError("ADB_UNAUTHORIZED", "ADB authorization is pending.", "Accept the debugging prompt on the headset.")
	}
	if last.State == "ambiguous" {
		return cli.ValidationError("MULTIPLE_DEVICES", "Use --device to select a transport.")
	}
	if last.State != "online" {
		return cli.OfflineError("WATCH_OFFLINE", "No selected transport is online.")
	}
	return nil
}
