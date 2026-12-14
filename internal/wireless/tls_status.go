package wireless

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func mkdirAllForFile(path string) error {
	return os.MkdirAll(filepath.Dir(path), 0o700)
}

func writeFile600(path string, data []byte) error {
	return os.WriteFile(path, data, 0o600)
}

// TLSEnableResult is the structured payload for `spacepro wireless tls-enable`.
type TLSEnableResult struct {
	DryRun          bool     `json:"dry_run,omitempty"`
	ADBWifiEnabled  string   `json:"adb_wifi_enabled"`
	TLSPort         string   `json:"tls_port,omitempty"`
	LANIP           string   `json:"lan_ip,omitempty"`
	MDNSServices    []string `json:"mdns_services"`
	PlannedCommands []string `json:"planned_commands,omitempty"`
	NextCommands    []string `json:"next_commands,omitempty"`
}

func newTLSEnableCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tls-enable",
		Short: "Enable Android 16 Wireless Debugging TLS ADB and inspect mDNS advertisement",
		Long:  "Sets `settings put global adb_wifi_enabled 1`, reads `service.adb.tls.port`, and inspects `adb mdns services`.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			ws, _ := client.WiFiStatus(ctx)
			devInfo := adb.ToDeviceInfo(dev, ws.IPv4)
			app.SetLastDevice(devInfo)

			if app.Options.DryRun {
				curVal, _ := client.Shell(ctx, "settings get global adb_wifi_enabled 2>/dev/null || true")
				curPort, _ := client.GetProp(ctx, "service.adb.tls.port")
				mdnsOut, _ := client.MDNSServices(ctx)
				res := TLSEnableResult{
					DryRun:         true,
					ADBWifiEnabled: strings.TrimSpace(curVal),
					TLSPort:        curPort,
					LANIP:          ws.IPv4,
					MDNSServices:   splitNonEmptyLines(mdnsOut),
					PlannedCommands: []string{
						"adb shell settings put global adb_wifi_enabled 1",
						"adb shell getprop service.adb.tls.port",
						"adb mdns services",
					},
				}
				return renderTLSEnable(cmd, app, devInfo, res)
			}

			if _, err := client.Shell(ctx, "settings put global adb_wifi_enabled 1"); err != nil {
				return err
			}
			curVal, _ := client.Shell(ctx, "settings get global adb_wifi_enabled 2>/dev/null || true")
			tlsPort, _ := client.GetProp(ctx, "service.adb.tls.port")
			mdnsOut, _ := client.MDNSServices(ctx)

			res := TLSEnableResult{
				ADBWifiEnabled: strings.TrimSpace(curVal),
				TLSPort:        tlsPort,
				LANIP:          ws.IPv4,
				MDNSServices:   splitNonEmptyLines(mdnsOut),
			}
			if tlsPort != "" && tlsPort != "0" && ws.IPv4 != "" {
				res.NextCommands = []string{fmt.Sprintf("adb connect %s:%s", ws.IPv4, tlsPort)}
			} else {
				res.NextCommands = []string{"spacepro wireless probe-settings --launch --confirm"}
			}
			return renderTLSEnable(cmd, app, devInfo, res)
		},
	}
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func renderTLSEnable(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res TLSEnableResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "Wireless Debugging TLS ADB", color)
		cli.PrintKV(w, "adb_wifi_enabled", res.ADBWifiEnabled)
		cli.PrintKV(w, "service.adb.tls.port", emptyFallback(res.TLSPort, "(inactive — open Wireless Debugging once)"))
		cli.PrintKV(w, "LAN IPv4", app.Redact(emptyFallback(res.LANIP, "(none)")))
		cli.PrintKV(w, "mDNS Services", fmt.Sprintf("%d discovered", len(res.MDNSServices)))
		for _, s := range res.MDNSServices {
			fmt.Fprintf(w, "    %s\n", app.Redact(s))
		}
		if res.TLSPort == "" || res.TLSPort == "0" {
			cli.PrintHint(w, "If service.adb.tls.port stays empty on retail firmware, probe hidden Settings via `spacepro wireless probe-settings` or use `spacepro wireless bootstrap`.", color)
		}
	})
}

// WirelessStatusResult is the read-only payload returned by `spacepro wireless status`.
type WirelessStatusResult struct {
	Devices        []adb.Device    `json:"devices"`
	WiFi           *adb.WiFiStatus `json:"wifi"`
	WiFiErrorCode  string          `json:"wifi_error_code,omitempty"`
	ADBWifiEnabled string          `json:"adb_wifi_enabled"`
	ADBTCPPort     string          `json:"adb_tcp_port,omitempty"`
	ADBTLSPort     string          `json:"adb_tls_port,omitempty"`
	SSHDRunning    bool            `json:"sshd_running"`
	SSHDPID        string          `json:"sshd_pid,omitempty"`
	TailcatRunning bool            `json:"tailcat_running"`
	TailcatPID     string          `json:"tailcat_pid,omitempty"`
	TailcatAddr    string          `json:"tailcat_addr,omitempty"`
	MDNSServices   []string        `json:"mdns_services"`
	MDNSEntries    []MDNSService   `json:"mdns_entries,omitempty"`
	ListeningPorts []string        `json:"listening_ports"`
	PortDetails    []ListeningPort `json:"listening_port_details,omitempty"`
	BandWarning    string          `json:"band_warning,omitempty"`
}

func newStatusCmd(app *cli.App) *cobra.Command {
	var wifiOnly bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Inspect headset Wi-Fi and MLO link rates, ADB TCP/TLS ports, SSH, tailcat, and mDNS",
		Long:  "Inspect the current wireless connection. RX and TX PHY rates are negotiated radio link speeds in Mbps. Each affiliated MLO link has its own readings.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			base := adb.NewClient(app.Runner, app.DeviceSerial())
			client, dev, err := base.ResolveClient(ctx)
			if err != nil {
				if wifiOnly {
					safe := *cli.AsCLIError(err)
					safe.Detail.Message = "Could not select an online ADB headset for Wi-Fi diagnostics."
					return &safe
				}
				return err
			}

			ws, wifiErr := client.WiFiStatus(ctx)
			if wifiOnly {
				if wifiErr != nil {
					return wifiErr
				}
				ws.IPv4 = ""
				return app.WriteResult(cmd, nil, map[string]any{"wifi": ws}, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "Headset Wi-Fi", color)
					printWiFiStatus(w, ws)
				})
			}
			devInfo := adb.ToDeviceInfo(dev, ws.IPv4)
			app.SetLastDevice(devInfo)
			devices, err := base.Devices(ctx)
			if err != nil {
				return err
			}

			props, _ := client.GetProps(ctx, "service.adb.tcp.port", "service.adb.tls.port")
			adbWifi, _ := client.Shell(ctx, "settings get global adb_wifi_enabled 2>/dev/null || true")
			procOut, _ := client.Shell(ctx, `ps -A -o pid,name 2>/dev/null | grep -E 'spacepro-sshd|tailcat' || true`)
			tcAddr, _ := client.Shell(ctx, fmt.Sprintf("cat '%s/tailcat.addr' 2>/dev/null || true", remoteSSHDir))
			// Cat the proc tables and decode hex ports in Go: the previous
			// device-side awk used gawk-only strtonum which toybox awk lacks,
			// so listening_ports silently came back empty on the headset.
			netOut, _ := client.Shell(ctx, `cat /proc/net/tcp /proc/net/tcp6 2>/dev/null || true`)
			listeners := ParseProcNetTCPListeners(netOut)
			mdnsOut, _ := client.MDNSServices(ctx)

			res := WirelessStatusResult{
				Devices:        devices,
				ADBWifiEnabled: strings.TrimSpace(adbWifi),
				ADBTCPPort:     props["service.adb.tcp.port"],
				ADBTLSPort:     props["service.adb.tls.port"],
				TailcatAddr:    strings.TrimSpace(tcAddr),
				MDNSServices:   splitNonEmptyLines(mdnsOut),
				MDNSEntries:    ParseMDNSServices(mdnsOut),
				ListeningPorts: UniqueListeningPorts(listeners),
				PortDetails:    listeners,
			}
			for _, line := range splitNonEmptyLines(procOut) {
				fields := strings.Fields(line)
				if len(fields) < 2 {
					continue
				}
				if strings.Contains(fields[1], "spacepro-sshd") {
					res.SSHDRunning = true
					res.SSHDPID = fields[0]
				}
				if strings.Contains(fields[1], "tailcat") {
					res.TailcatRunning = true
					res.TailcatPID = fields[0]
				}
			}
			if wifiErr != nil {
				// Failure to read the radio does not invalidate the independent probes.
				res.WiFiErrorCode = cli.AsCLIError(wifiErr).Detail.Code
			} else {
				res.WiFi = &ws
				if ws.Band == "2.4GHz" {
					res.BandWarning = "The headset reports 2.4 GHz Wi-Fi."
				}
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Space Pro Wireless Status", color)
				cli.PrintKV(w, "Active Transport", fmt.Sprintf("%s (%s)", dev.Transport, dev.State))
				if res.WiFi == nil {
					cli.PrintKV(w, "Wi-Fi", "unavailable ("+res.WiFiErrorCode+")")
				} else {
					cli.PrintKV(w, "LAN IPv4", app.Redact(emptyFallback(ws.IPv4, "(none)")))
					printWiFiStatus(w, ws)
				}
				cli.PrintKV(w, "ADB TCP / TLS Port", fmt.Sprintf("tcp=%s tls=%s (adb_wifi_enabled=%s)", emptyFallback(res.ADBTCPPort, "-"), emptyFallback(res.ADBTLSPort, "-"), emptyFallback(res.ADBWifiEnabled, "-")))
				cli.PrintKV(w, "spacepro-sshd", fmt.Sprintf("running=%t pid=%s", res.SSHDRunning, emptyFallback(res.SSHDPID, "-")))
				cli.PrintKV(w, "tailcat", fmt.Sprintf("running=%t pid=%s addr=%s", res.TailcatRunning, emptyFallback(res.TailcatPID, "-"), app.Redact(emptyFallback(res.TailcatAddr, "-"))))
				if len(res.MDNSServices) > 0 {
					cli.PrintKV(w, "mDNS services", fmt.Sprintf("%d discovered", len(res.MDNSServices)))
					for _, e := range res.MDNSEntries {
						fmt.Fprintf(w, "    %s -> %s\n", app.Redact(e.Name), app.Redact(e.Target))
					}
				}
				if len(res.ListeningPorts) > 0 {
					cli.PrintKV(w, "Listening TCP Ports", strings.Join(res.ListeningPorts, ", "))
				}
				if res.BandWarning != "" {
					cli.PrintWarning(w, res.BandWarning, color)
				}
			})
		},
	}
	cmd.Flags().BoolVar(&wifiOnly, "wifi-only", false, "Show only radio measurements, omitting device and network identifiers")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func splitNonEmptyLines(s string) []string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		t := strings.TrimSpace(line)
		if t != "" && !strings.HasPrefix(t, "List of discovered") {
			out = append(out, t)
		}
	}
	return out
}

func emptyFallback(val, fallback string) string {
	if strings.TrimSpace(val) == "" {
		return fallback
	}
	return val
}
