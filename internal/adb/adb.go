package adb

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Device represents an entry parsed from `adb devices -l`.
type Device struct {
	Serial      string `json:"serial"`
	State       string `json:"state"`     // device | offline | unauthorized | recovery
	Transport   string `json:"transport"` // usb | wifi
	Model       string `json:"model,omitempty"`
	Product     string `json:"product,omitempty"`
	DeviceID    string `json:"device_id,omitempty"`
	TransportID string `json:"transport_id,omitempty"`
}

// WiFiStatus holds parsed wlan0 and `cmd wifi status` diagnostics.
type WiFiStatus struct {
	Connected     bool   `json:"connected"`
	SSID          string `json:"ssid,omitempty"`
	IPv4          string `json:"ipv4,omitempty"`
	FrequencyMHz  int    `json:"frequency_mhz,omitempty"`
	Band          string `json:"band,omitempty"` // 2.4GHz | 5GHz | 6GHz | unknown
	LinkSpeedMbps int    `json:"link_speed_mbps,omitempty"`
	RSSI          int    `json:"rssi,omitempty"`
	Raw           string `json:"raw,omitempty"`
}

// Client wraps ADB operations on top of cli.CommandRunner for full offline testability.
type Client struct {
	Runner cli.CommandRunner
	Serial string
	Binary string
}

// NewClient constructs an ADB client using runner and an optional target serial.
func NewClient(runner cli.CommandRunner, serial string) *Client {
	if runner == nil {
		runner = cli.OSRunner{}
	}
	return &Client{
		Runner: runner,
		Serial: strings.TrimSpace(serial),
		Binary: "adb",
	}
}

func (c *Client) bin() string {
	if c.Binary != "" {
		return c.Binary
	}
	return "adb"
}

// WithSerial returns a shallow copy pinned to a specific device serial.
func (c *Client) WithSerial(serial string) *Client {
	cp := *c
	cp.Serial = strings.TrimSpace(serial)
	return &cp
}

// Available reports whether `adb` exists in PATH.
func (c *Client) Available() bool {
	_, err := c.Runner.LookPath(c.bin())
	return err == nil
}

// Args returns argv prefixed with `-s <serial>` when Serial is configured.
func (c *Client) Args(extra ...string) []string {
	if c.Serial != "" {
		out := make([]string, 0, len(extra)+2)
		out = append(out, "-s", c.Serial)
		return append(out, extra...)
	}
	return append([]string(nil), extra...)
}

// Run executes `adb [-s serial] <args...>`.
func (c *Client) Run(ctx context.Context, args ...string) (cli.CmdResult, error) {
	if !c.Available() {
		return cli.CmdResult{ExitCode: 127}, cli.OfflineError("ADB_NOT_FOUND", "adb binary was not found in PATH.").
			WithRemediation("Install Android platform-tools (e.g. `brew install android-platform-tools`) and ensure `adb` is in PATH.")
	}
	return c.Runner.Run(ctx, c.bin(), c.Args(args...)...)
}

// RunRaw executes `adb <args...>` without injecting `-s <serial>`.
func (c *Client) RunRaw(ctx context.Context, args ...string) (cli.CmdResult, error) {
	if !c.Available() {
		return cli.CmdResult{ExitCode: 127}, cli.OfflineError("ADB_NOT_FOUND", "adb binary was not found in PATH.").
			WithRemediation("Install Android platform-tools (e.g. `brew install android-platform-tools`) and ensure `adb` is in PATH.")
	}
	return c.Runner.Run(ctx, c.bin(), args...)
}

// Devices parses `adb devices -l`.
func (c *Client) Devices(ctx context.Context) ([]Device, error) {
	res, err := c.RunRaw(ctx, "devices", "-l")
	if err != nil {
		if _, ok := err.(*cli.CLIError); ok {
			return nil, err
		}
		return nil, cli.OfflineError("ADB_DEVICES_FAILED", fmt.Sprintf("Failed to query adb devices: %s", strings.TrimSpace(res.Stderr))).
			WithCause(err).
			WithRemediation("Run `adb start-server` and reconnect PICO Space Pro via USB or Wi-Fi.")
	}
	return ParseDevicesOutput(res.Stdout), nil
}

// ResolveDevice selects the target online device or returns deterministic offline/auth/validation errors.
func (c *Client) ResolveDevice(ctx context.Context) (Device, error) {
	devices, err := c.Devices(ctx)
	if err != nil {
		return Device{}, err
	}

	if c.Serial != "" {
		for _, d := range devices {
			if d.Serial == c.Serial {
				if d.State == "unauthorized" {
					return d, cli.AuthError(
						"ADB_UNAUTHORIZED",
						fmt.Sprintf("ADB device %s is unauthorized.", cli.RedactString(d.Serial)),
						"Put on PICO Space Pro and accept the 'Allow USB debugging' prompt.",
						"spacepro doctor",
					)
				}
				if d.State != "device" {
					return d, cli.OfflineError(
						"DEVICE_OFFLINE",
						fmt.Sprintf("ADB device %s is in state %q (expected \"device\").", cli.RedactString(d.Serial), d.State),
					).WithRemediation("Reconnect USB-C or run `spacepro wireless bootstrap` / `adb reconnect`.")
				}
				return d, nil
			}
		}
		return Device{}, cli.OfflineError(
			"DEVICE_NOT_FOUND",
			fmt.Sprintf("Requested ADB device %q is not connected.", cli.RedactString(c.Serial)),
		).WithRemediation("Check `adb devices -l` or omit `--device` to auto-select the active headset.").
			WithNextCommands("spacepro doctor")
	}

	var online []Device
	var unauthorized []Device
	for _, d := range devices {
		switch d.State {
		case "device":
			online = append(online, d)
		case "unauthorized":
			unauthorized = append(unauthorized, d)
		}
	}

	if len(online) == 0 {
		if len(unauthorized) > 0 {
			return unauthorized[0], cli.AuthError(
				"ADB_UNAUTHORIZED",
				"PICO Space Pro is connected via ADB but unauthorized.",
				"Wear the headset and tap Allow on the USB/Wireless Debugging authorization dialog.",
				"spacepro doctor",
			)
		}
		return Device{}, cli.OfflineError("NO_DEVICE", "No online ADB device detected.").
			WithRemediation("Connect PICO Space Pro via USB-C (3 seconds is enough to bootstrap Wi-Fi) or connect over wireless ADB.").
			WithNextCommands("spacepro doctor", "spacepro wireless bootstrap --dry-run")
	}

	if len(online) == 1 {
		return online[0], nil
	}

	// If both USB and Wi-Fi transports of one headset are active, prefer the single USB transport deterministically.
	var usbOnline []Device
	for _, d := range online {
		if d.Transport == "usb" {
			usbOnline = append(usbOnline, d)
		}
	}
	if len(usbOnline) == 1 {
		return usbOnline[0], nil
	}

	return Device{}, cli.ValidationError(
		"MULTIPLE_DEVICES",
		fmt.Sprintf("Multiple online ADB devices (%d) found; pass --device <serial> or set ADB_SERIAL.", len(online)),
	).WithRemediation("Select a specific device with `--device <serial>`.").
		WithNextCommands("adb devices -l", "spacepro doctor")
}

// ResolveClient resolves the active device and returns a pinned Client alongside its Device metadata.
func (c *Client) ResolveClient(ctx context.Context) (*Client, Device, error) {
	dev, err := c.ResolveDevice(ctx)
	if err != nil {
		return c, dev, err
	}
	return c.WithSerial(dev.Serial), dev, nil
}

// State executes `adb [-s serial] get-state`.
func (c *Client) State(ctx context.Context) (string, error) {
	res, err := c.Run(ctx, "get-state")
	if err != nil {
		if _, ok := err.(*cli.CLIError); ok {
			return "", err
		}
		return "", cli.OfflineError("DEVICE_OFFLINE", "Headset is offline or unreachable via ADB.").
			WithCause(err).
			WithRemediation("Verify USB-C cable or Wi-Fi ADB connection and run `spacepro doctor`.")
	}
	return strings.TrimSpace(res.Stdout), nil
}

// Shell executes `adb [-s serial] shell <cmd>` and returns trimmed stdout (with CR stripped).
func (c *Client) Shell(ctx context.Context, cmd string) (string, error) {
	res, err := c.ShellResult(ctx, cmd)
	if err != nil {
		return res.Stdout, err
	}
	return res.Stdout, nil
}

// ShellResult executes `adb [-s serial] shell <cmd>` and returns the full CmdResult.
func (c *Client) ShellResult(ctx context.Context, cmd string) (cli.CmdResult, error) {
	res, err := c.Run(ctx, "shell", cmd)
	res.Stdout = strings.TrimSpace(strings.ReplaceAll(res.Stdout, "\r", ""))
	res.Stderr = strings.TrimSpace(strings.ReplaceAll(res.Stderr, "\r", ""))
	if err != nil {
		if _, ok := err.(*cli.CLIError); ok {
			return res, err
		}
		msg := res.Stderr
		if msg == "" {
			msg = res.Stdout
		}
		if strings.Contains(strings.ToLower(msg), "device offline") ||
			strings.Contains(strings.ToLower(msg), "no devices/emulators found") ||
			strings.Contains(strings.ToLower(msg), "not found") && strings.Contains(strings.ToLower(msg), "device") {
			return res, cli.OfflineError("DEVICE_OFFLINE", msg).WithCause(err)
		}
		if strings.Contains(strings.ToLower(msg), "unauthorized") {
			return res, cli.AuthError("ADB_UNAUTHORIZED", msg, "Approve the ADB debugging prompt on the headset.")
		}
		return res, cli.RuntimeError("ADB_SHELL_FAILED", fmt.Sprintf("adb shell failed: %s", msg), err)
	}
	return res, nil
}

// GetProp fetches a single Android system property.
func (c *Client) GetProp(ctx context.Context, prop string) (string, error) {
	out, err := c.Shell(ctx, fmt.Sprintf("getprop %s", prop))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// GetProps fetches multiple Android system properties in one shell round-trip.
func (c *Client) GetProps(ctx context.Context, props ...string) (map[string]string, error) {
	if len(props) == 0 {
		return map[string]string{}, nil
	}
	var b strings.Builder
	for _, p := range props {
		fmt.Fprintf(&b, "printf '%s=%%s\\n' \"$(getprop %s)\"; ", p, p)
	}
	out, err := c.Shell(ctx, b.String())
	if err != nil {
		return nil, err
	}
	result := make(map[string]string, len(props))
	for _, line := range strings.Split(out, "\n") {
		if k, v, ok := strings.Cut(line, "="); ok {
			result[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return result, nil
}

func (c *Client) Forward(ctx context.Context, local, remote string) error {
	_, err := c.Run(ctx, "forward", local, remote)
	return err
}

func (c *Client) ForwardList(ctx context.Context) ([]string, error) {
	res, err := c.Run(ctx, "forward", "--list")
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, line := range strings.Split(strings.ReplaceAll(res.Stdout, "\r", ""), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

func (c *Client) Reverse(ctx context.Context, remote, local string) error {
	_, err := c.Run(ctx, "reverse", remote, local)
	return err
}

func (c *Client) ReverseRemove(ctx context.Context, remote string) error {
	_, err := c.Run(ctx, "reverse", "--remove", remote)
	return err
}

func (c *Client) Push(ctx context.Context, localPath, remotePath string) error {
	res, err := c.Run(ctx, "push", localPath, remotePath)
	if err != nil {
		if _, ok := err.(*cli.CLIError); ok {
			return err
		}
		return cli.RuntimeError("ADB_PUSH_FAILED", fmt.Sprintf("adb push failed: %s", strings.TrimSpace(res.Stderr)), err)
	}
	return nil
}

func (c *Client) Pull(ctx context.Context, remotePath, localPath string) error {
	res, err := c.Run(ctx, "pull", remotePath, localPath)
	if err != nil {
		if _, ok := err.(*cli.CLIError); ok {
			return err
		}
		return cli.RuntimeError("ADB_PULL_FAILED", fmt.Sprintf("adb pull failed: %s", strings.TrimSpace(res.Stderr)), err)
	}
	return nil
}

func (c *Client) Install(ctx context.Context, apkPath string, replace bool) (string, error) {
	args := []string{"install"}
	if replace {
		args = append(args, "-r")
	}
	args = append(args, apkPath)
	res, err := c.Run(ctx, args...)
	if err != nil {
		if _, ok := err.(*cli.CLIError); ok {
			return res.Stdout, err
		}
		return res.Stdout, cli.RuntimeError("ADB_INSTALL_FAILED", fmt.Sprintf("adb install failed: %s %s", strings.TrimSpace(res.Stdout), strings.TrimSpace(res.Stderr)), err)
	}
	return strings.TrimSpace(res.Stdout), nil
}

func (c *Client) TCPIP(ctx context.Context, port int) error {
	res, err := c.Run(ctx, "tcpip", strconv.Itoa(port))
	if err != nil {
		if _, ok := err.(*cli.CLIError); ok {
			return err
		}
		return cli.RuntimeError("ADB_TCPIP_FAILED", fmt.Sprintf("adb tcpip %d failed: %s", port, strings.TrimSpace(res.Stderr)), err)
	}
	return nil
}

func (c *Client) Connect(ctx context.Context, target string) (string, error) {
	res, err := c.RunRaw(ctx, "connect", target)
	out := strings.TrimSpace(res.Stdout)
	if err != nil {
		if _, ok := err.(*cli.CLIError); ok {
			return out, err
		}
		return out, cli.OfflineError("ADB_CONNECT_FAILED", fmt.Sprintf("adb connect %s failed: %s", cli.RedactString(target), out)).WithCause(err)
	}
	lower := strings.ToLower(out)
	if strings.Contains(lower, "failed") || strings.Contains(lower, "unable to connect") || strings.Contains(lower, "cannot connect") {
		return out, cli.OfflineError("ADB_CONNECT_FAILED", fmt.Sprintf("adb connect failed: %s", cli.RedactString(out)))
	}
	return out, nil
}

func (c *Client) MDNSServices(ctx context.Context) (string, error) {
	res, err := c.RunRaw(ctx, "mdns", "services")
	if err != nil {
		if _, ok := err.(*cli.CLIError); ok {
			return "", err
		}
		return "", cli.RuntimeError("ADB_MDNS_FAILED", fmt.Sprintf("adb mdns services failed: %s", strings.TrimSpace(res.Stderr)), err)
	}
	return strings.TrimSpace(strings.ReplaceAll(res.Stdout, "\r", "")), nil
}

// WiFiStatus inspects headset wlan0 IPv4 and `cmd wifi status` (frequency, band, link speed, RSSI).
func (c *Client) WiFiStatus(ctx context.Context) (WiFiStatus, error) {
	ipOut, err := c.Shell(ctx, `ip -4 -o addr show wlan0 2>/dev/null | awk '{split($4,a,"/"); print a[1]; exit}'`)
	if err != nil {
		return WiFiStatus{}, err
	}
	statusOut, _ := c.Shell(ctx, `cmd wifi status 2>/dev/null || true`)
	ws := ParseWiFiStatus(strings.TrimSpace(ipOut), statusOut)
	return ws, nil
}

// ProximityPositive checks whether the headset is currently worn (`mProximityPositive=true`).
func (c *Client) ProximityPositive(ctx context.Context) (bool, string, error) {
	out, err := c.Shell(ctx, `dumpsys power 2>/dev/null | grep -m1 'mProximityPositive=' || true`)
	if err != nil {
		return false, "", err
	}
	raw := strings.TrimSpace(out)
	if strings.Contains(raw, "mProximityPositive=true") {
		return true, raw, nil
	}
	if strings.Contains(raw, "mProximityPositive=false") {
		return false, raw, nil
	}
	return false, raw, nil
}

// ToDeviceInfo builds a cli.DeviceInfo struct suitable for Envelope.Device.
func ToDeviceInfo(d Device, lanIP string) *cli.DeviceInfo {
	if d.Serial == "" && d.State == "" {
		return nil
	}
	return &cli.DeviceInfo{
		Serial:    d.Serial,
		Model:     d.Model,
		Transport: d.Transport,
		State:     d.State,
		LANIP:     lanIP,
	}
}

// ParseDevicesOutput parses `adb devices -l` stdout into Device records.
func ParseDevicesOutput(out string) []Device {
	var devices []Device
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "List of devices") || strings.HasPrefix(line, "*") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		serial := fields[0]
		state := fields[1]
		transport := "usb"
		if strings.Contains(serial, ":") || strings.Contains(serial, "._adb") {
			transport = "wifi"
		}
		dev := Device{
			Serial:    serial,
			State:     state,
			Transport: transport,
		}
		for _, kv := range fields[2:] {
			k, v, ok := strings.Cut(kv, ":")
			if !ok {
				continue
			}
			switch k {
			case "model":
				dev.Model = v
			case "product":
				dev.Product = v
			case "device":
				dev.DeviceID = v
			case "transport_id":
				dev.TransportID = v
			}
		}
		devices = append(devices, dev)
	}
	return devices
}

var (
	reFreq      = regexp.MustCompile(`(?i)Frequency:\s*(\d+)\s*MHz`)
	reLinkSpeed = regexp.MustCompile(`(?i)(?:Link speed|Tx Link speed):\s*(\d+)\s*Mbps`)
	reRSSI      = regexp.MustCompile(`(?i)RSSI:\s*(-?\d+)`)
	reSSID      = regexp.MustCompile(`(?i)SSID:\s*"([^"]*)"`)
)

// ParseWiFiStatus parses wlan0 IPv4 and `cmd wifi status` output.
func ParseWiFiStatus(ipv4, statusOut string) WiFiStatus {
	ws := WiFiStatus{
		IPv4: strings.TrimSpace(ipv4),
		Band: "unknown",
		Raw:  strings.TrimSpace(statusOut),
	}
	if ws.IPv4 != "" || strings.Contains(strings.ToLower(statusOut), "connected to") {
		ws.Connected = true
	}
	if m := reFreq.FindStringSubmatch(statusOut); len(m) == 2 {
		if f, err := strconv.Atoi(m[1]); err == nil {
			ws.FrequencyMHz = f
			ws.Band = ParseWiFiBand(f)
		}
	}
	if m := reLinkSpeed.FindStringSubmatch(statusOut); len(m) == 2 {
		if spd, err := strconv.Atoi(m[1]); err == nil {
			ws.LinkSpeedMbps = spd
		}
	}
	if m := reRSSI.FindStringSubmatch(statusOut); len(m) == 2 {
		if rssi, err := strconv.Atoi(m[1]); err == nil {
			ws.RSSI = rssi
		}
	}
	if m := reSSID.FindStringSubmatch(statusOut); len(m) == 2 {
		ws.SSID = m[1]
	}
	return ws
}

// ParseWiFiBand classifies a Wi-Fi center frequency in MHz as 2.4GHz, 5GHz, or 6GHz.
func ParseWiFiBand(freqMHz int) string {
	switch {
	case freqMHz >= 2400 && freqMHz <= 2500:
		return "2.4GHz"
	case freqMHz >= 4900 && freqMHz <= 5900:
		return "5GHz"
	case freqMHz >= 5925 && freqMHz <= 7125:
		return "6GHz"
	default:
		return "unknown"
	}
}
