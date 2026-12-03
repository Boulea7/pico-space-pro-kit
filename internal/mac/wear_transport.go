package mac

import (
	"context"
	"fmt"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Wear-agent transport durability.
//
// The installed wear-guard LaunchAgent pins one ADB serial in argv and
// ADB_SERIAL at install time. On the documented daily workflow the USB-C cable
// is unplugged after the wireless bridge is bootstrapped, so a USB-shaped serial
// vanishes from `adb devices` while the 127.0.0.1:15555 loopback bridge and the
// LAN Wi-Fi transport keep polling. The poller below re-resolves and fails over
// instead of staying offline forever; install-time warnings steer untethered
// users toward a durable pin.
const wearLoopbackPort = "15555"

// wearTransportLabel classifies a serial the same way `adb devices -l` parsing
// does, plus an explicit "loopback" class for the tailcat/WireGuard bridge.
func wearTransportLabel(serial string) string {
	s := strings.TrimSpace(serial)
	switch {
	case s == "":
		return ""
	case strings.HasPrefix(s, "127.0.0.1:") || strings.HasPrefix(s, "localhost:"):
		return "loopback"
	case strings.Contains(s, ":") || strings.Contains(s, "._adb"):
		return "wifi"
	default:
		return "usb"
	}
}

// isUSBWearSerial reports whether a serial is a USB transport serial (a bare
// device serial with no host:port or mDNS suffix), mirroring adb.ParseDevicesOutput.
func isUSBWearSerial(serial string) bool {
	return wearTransportLabel(serial) == "usb"
}

// wearTransportRank is a lower-is-better durability ranking for a long-lived
// agent that must survive USB unplug: loopback bridge first, direct Wi-Fi next,
// USB last.
func wearTransportRank(serial string) int {
	switch wearTransportLabel(serial) {
	case "loopback":
		return 0
	case "wifi":
		return 1
	default:
		return 2
	}
}

// wearSerialOnline reports whether the pinned serial still has an online
// (`state=device`) entry in the latest `adb devices -l` list. An empty pin means
// the client was never pinned and there is nothing to lose.
func wearSerialOnline(devices []adb.Device, serial string) bool {
	serial = strings.TrimSpace(serial)
	if serial == "" {
		return true
	}
	for _, d := range devices {
		if d.Serial == serial && d.State == "device" {
			return true
		}
	}
	return false
}

// selectDurableWearDevice picks the most durable online transport from a device
// list. Unlike adb.Client.ResolveDevice it never rejects a multi-transport set:
// during a failover the agent must keep polling whichever surviving transport is
// available. Ties break deterministically by serial string.
func selectDurableWearDevice(devices []adb.Device) (adb.Device, bool) {
	var best adb.Device
	found := false
	bestRank := 99
	for _, d := range devices {
		if d.State != "device" {
			continue
		}
		rank := wearTransportRank(d.Serial)
		if !found || rank < bestRank || (rank == bestRank && d.Serial < best.Serial) {
			best = d
			bestRank = rank
			found = true
		}
	}
	return best, found
}

// firstDurableNetworkSerial returns the best online non-USB serial other than the
// pinned one, or "" when no network transport is currently listed.
func firstDurableNetworkSerial(devices []adb.Device, pinned string) string {
	best := ""
	bestRank := 99
	for _, d := range devices {
		if d.State != "device" || d.Serial == strings.TrimSpace(pinned) || isUSBWearSerial(d.Serial) {
			continue
		}
		rank := wearTransportRank(d.Serial)
		if rank < bestRank || (rank == bestRank && d.Serial < best) {
			best = d.Serial
			bestRank = rank
		}
	}
	return best
}

// wearUSBTransportWarning builds the install-plan advisory for a USB-pinned
// serial. It returns "" for non-USB pins. The message embeds raw serials/IPs;
// callers render it through cli.RedactString in human mode and the JSON encoder
// redacts it unless --no-redact is set.
func wearUSBTransportWarning(serial string, devices []adb.Device) string {
	serial = strings.TrimSpace(serial)
	if !isUSBWearSerial(serial) {
		return ""
	}
	var b strings.Builder
	b.WriteString("Pinned serial ")
	b.WriteString(serial)
	b.WriteString(" uses the USB transport, which disappears from `adb devices` when the USB-C cable is unplugged. ")
	b.WriteString("The wear loop re-lists transports and fails over to a surviving 127.0.0.1:")
	b.WriteString(wearLoopbackPort)
	b.WriteString(" loopback or <headset-ip>:5555 Wi-Fi transport within one poll interval; if no network transport remains it records offline and releases caffeinate (safe lock). ")
	if durable := firstDurableNetworkSerial(devices, serial); durable != "" {
		fmt.Fprintf(&b, "A durable network transport is already online (%s); for a fully untethered agent reinstall with `spacepro mac keepawake install --device %s --confirm`. ", durable, durable)
	}
	b.WriteString("Recommended durable pin: `spacepro mac keepawake install --device 127.0.0.1:")
	b.WriteString(wearLoopbackPort)
	b.WriteString(" --confirm` (loopback bridge; run `spacepro wireless bridge-install` and `spacepro wireless up` first) or `--device <headset-ip>:5555`.")
	return b.String()
}

// wearProbe is one wear-state probe result with the transport actually used.
type wearProbe struct {
	Worn      bool
	Raw       string
	Serial    string
	Transport string
	Rerouted  bool
	Err       error
}

// wearPoller wraps the adb wear probe with transport-loss failover. It is used
// by the long-running `mac keepawake --follow-wear` loop (and the installed
// LaunchAgent invoking it with a pinned --device). The loop is single-goroutine,
// so no locking is needed.
type wearPoller struct {
	runner    cli.CommandRunner
	serial    string
	transport string
	client    *adb.Client
}

func newWearPoller(runner cli.CommandRunner, serial string) *wearPoller {
	serial = strings.TrimSpace(serial)
	return &wearPoller{
		runner:    runner,
		serial:    serial,
		transport: wearTransportLabel(serial),
		client:    adb.NewClient(runner, serial),
	}
}

// Probe runs one mProximityPositive check. When the pinned serial has vanished
// from `adb devices -l`, it re-resolves the most durable surviving transport and
// retries once; Rerouted reports that failover on this tick. Any other failure
// (transient probe error with the pin still present, no replacement transport,
// or a failed retry) is returned to the state machine, which takes the safe
// offline/release path.
func (p *wearPoller) Probe(ctx context.Context) wearProbe {
	worn, raw, err := p.client.ProximityPositive(ctx)
	if err == nil {
		return wearProbe{Worn: worn, Raw: raw, Serial: p.serial, Transport: p.transport}
	}

	devices, listErr := p.client.Devices(ctx)
	if listErr != nil || wearSerialOnline(devices, p.serial) {
		return wearProbe{Raw: raw, Serial: p.serial, Transport: p.transport, Err: err}
	}
	next, ok := selectDurableWearDevice(devices)
	if !ok || strings.TrimSpace(next.Serial) == p.serial {
		return wearProbe{Raw: raw, Serial: p.serial, Transport: p.transport, Err: err}
	}

	p.serial = strings.TrimSpace(next.Serial)
	p.transport = wearTransportLabel(p.serial)
	p.client = adb.NewClient(p.runner, p.serial)
	worn, raw, err = p.client.ProximityPositive(ctx)
	return wearProbe{
		Worn:      worn,
		Raw:       raw,
		Serial:    p.serial,
		Transport: p.transport,
		Rerouted:  true,
		Err:       err,
	}
}
