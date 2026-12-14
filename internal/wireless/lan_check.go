package wireless

import (
	"context"
	"fmt"
	"io"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

type lanCheckHooks struct {
	dialTCP      func(ctx context.Context, addr string) error
	detectHostIP func() string
}

func defaultLANCheckHooks() lanCheckHooks {
	return lanCheckHooks{
		dialTCP: func(ctx context.Context, addr string) error {
			d := net.Dialer{Timeout: 2 * time.Second}
			conn, err := d.DialContext(ctx, "tcp", addr)
			if err != nil {
				return err
			}
			return conn.Close()
		},
		detectHostIP: detectPrimaryLocalIPv4,
	}
}

// LANProbeResult captures one direction of the headset <-> host reachability probe.
type LANProbeResult struct {
	Direction string `json:"direction"` // headset_to_host | host_to_headset
	Method    string `json:"method"`    // tcp | icmp | skipped
	Target    string `json:"target,omitempty"`
	Reachable *bool  `json:"reachable,omitempty"`
	Detail    string `json:"detail,omitempty"`
}

// LANCheckFinding is one diagnostic item in `spacepro wireless lan-check`.
type LANCheckFinding struct {
	ID          string `json:"id"`
	Status      string `json:"status"` // ok | warn | info
	Summary     string `json:"summary"`
	Remediation string `json:"remediation,omitempty"`
}

// LANCheckReport is the structured payload of `spacepro wireless lan-check`.
type LANCheckReport struct {
	DryRun              bool              `json:"dry_run,omitempty"`
	Status              string            `json:"status"` // ok | warn | asymmetric | dry_run
	HeadsetIP           string            `json:"headset_ip,omitempty"`
	HostIP              string            `json:"host_ip,omitempty"`
	HostPort            int               `json:"host_port,omitempty"`
	HeadsetPort         int               `json:"headset_port"`
	WiFi                adb.WiFiStatus    `json:"wifi"`
	BandBottleneck      bool              `json:"band_bottleneck"`
	OutboundProbe       LANProbeResult    `json:"outbound_probe"`
	InboundProbe        LANProbeResult    `json:"inbound_probe"`
	AsymmetryDetected   bool              `json:"asymmetry_detected"`
	TopologyVerdict     string            `json:"topology_verdict"` // bidirectional_ok | asymmetric_egress_only | inbound_blocked | outbound_blocked | incomplete
	RecommendedTopology string            `json:"recommended_topology,omitempty"`
	VPNActive           bool              `json:"vpn_active"`
	VPNDetails          []string          `json:"vpn_details,omitempty"`
	AppBackgroundPolicy bool              `json:"app_background_policy_restricted"`
	NetPolicyDetails    []string          `json:"netpolicy_details,omitempty"`
	Checks              []LANCheckFinding `json:"checks"`
}

func newLANCheckCmd(app *cli.App) *cobra.Command {
	return newLANCheckCmdWithHooks(app, defaultLANCheckHooks())
}

func newLANCheckCmdWithHooks(app *cli.App, hooks lanCheckHooks) *cobra.Command {
	var (
		hostPort    int
		headsetPort int
		hostIP      string
		pkgFilter   string
	)

	cmd := &cobra.Command{
		Use:   "lan-check",
		Short: "Probe bidirectional LAN asymmetry (headset outbound vs host inbound), Wi-Fi band/MLO bottlenecks, VpnService, and APP_BACKGROUND netpolicy",
		Long: "Diagnoses PICO Space Pro LAN connectivity pitfalls without mutating headset or host state:\n" +
			"  - Reads headset wlan0 IPv4, Wi-Fi band, link speed, and Wi-Fi 7 MLO links (flagging 2.4GHz bottlenecks)\n" +
			"  - Probes headset -> host outbound reachability vs host -> headset inbound TCP reachability\n" +
			"  - Detects active Android VpnService (dumpsys connectivity) and APP_BACKGROUND netpolicy restrictions (dumpsys netpolicy)\n" +
			"  - Recommends reverse-pull topology when headset outbound succeeds while host inbound fails.",
		Example: "  spacepro wireless lan-check --json\n" +
			"  spacepro wireless lan-check --host-port 8765 --headset-port 3342 --json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if hostPort < 0 || hostPort > 65535 {
				return cli.ValidationError("INVALID_PORT", fmt.Sprintf("--host-port must be between 0 and 65535 (got %d).", hostPort))
			}
			if headsetPort <= 0 || headsetPort > 65535 {
				return cli.ValidationError("INVALID_PORT", fmt.Sprintf("--headset-port must be between 1 and 65535 (got %d).", headsetPort))
			}

			resolvedHostIP := strings.TrimSpace(hostIP)
			if resolvedHostIP != "" {
				ip := net.ParseIP(resolvedHostIP)
				if ip == nil || ip.To4() == nil {
					return cli.ValidationError("INVALID_HOST_IP", fmt.Sprintf("--host-ip %q is not a valid IPv4 address.", resolvedHostIP))
				}
				resolvedHostIP = ip.To4().String()
			} else if hooks.detectHostIP != nil {
				resolvedHostIP = hooks.detectHostIP()
			}

			if app.Options.DryRun {
				plan := LANCheckReport{
					DryRun:      true,
					Status:      "dry_run",
					HostIP:      resolvedHostIP,
					HostPort:    hostPort,
					HeadsetPort: headsetPort,
					Checks: []LANCheckFinding{
						{ID: "wifi_mlo", Status: "info", Summary: "Would query wlan0 IPv4, Wi-Fi band/frequency, and MLO links via adb shell."},
						{ID: "bidirectional_probe", Status: "info", Summary: "Would test headset->host outbound reachability and host->headset inbound TCP reachability."},
						{ID: "vpn_netpolicy", Status: "info", Summary: "Would inspect dumpsys connectivity for VpnService and dumpsys netpolicy for APP_BACKGROUND."},
					},
				}
				return app.WriteResult(cmd, nil, plan, renderLANCheckHuman(app, plan))
			}

			ctx := cmd.Context()
			pinned, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}

			ws, err := pinned.WiFiStatus(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, ws.IPv4)
			app.SetLastDevice(devInfo)

			report := LANCheckReport{
				Status:      "ok",
				HeadsetIP:   ws.IPv4,
				HostIP:      resolvedHostIP,
				HostPort:    hostPort,
				HeadsetPort: headsetPort,
				WiFi:        ws,
			}

			// 1. Evaluate Wi-Fi band / MLO bottleneck.
			evaluateWiFiBandCheck(&report)

			// 2. Outbound probe (headset -> host).
			report.OutboundProbe = probeHeadsetOutbound(ctx, pinned, resolvedHostIP, hostPort)

			// 3. Inbound probe (host -> headset).
			report.InboundProbe = probeHostInbound(ctx, hooks, ws.IPv4, headsetPort)

			// 4. Evaluate bidirectional asymmetry & topology recommendation.
			evaluateLANAsymmetry(&report)

			// 5. Active Android VpnService check (`dumpsys connectivity`).
			connOut, _ := pinned.Shell(ctx, `dumpsys connectivity 2>/dev/null | grep -Ei 'TRANSPORT_VPN|VpnInfo|NetworkAgentInfo.*VPN|Active default network|InterfaceName:' | head -n 50 || true`)
			evaluateVPNCheck(&report, connOut)

			// 6. `APP_BACKGROUND` netpolicy restriction check (`dumpsys netpolicy`).
			netPolOut, _ := pinned.Shell(ctx, `dumpsys netpolicy 2>/dev/null | grep -Ei 'APP_BACKGROUND|RESTRICT_BACKGROUND|REJECT_METERED_BACKGROUND|UID_POLICY|BlockedReasons' | head -n 60 || true`)
			evaluateNetPolicyCheck(&report, netPolOut, strings.TrimSpace(pkgFilter))

			// Compute final verdict.
			if report.AsymmetryDetected {
				report.Status = "asymmetric"
			} else {
				for _, c := range report.Checks {
					if c.Status == "warn" {
						report.Status = "warn"
						break
					}
				}
			}

			return app.WriteResult(cmd, devInfo, report, renderLANCheckHuman(app, report))
		},
	}

	cmd.Flags().IntVar(&hostPort, "host-port", 0, "Host TCP port for headset->host outbound reachability check (0 = ICMP ping fallback)")
	cmd.Flags().IntVar(&headsetPort, "headset-port", 3342, "Headset TCP port for host->headset inbound reachability check (default: 3342 PicoCast)")
	cmd.Flags().StringVar(&hostIP, "host-ip", "", "Explicit host/Mac IPv4 address for outbound headset probe (auto-detected if omitted)")
	cmd.Flags().StringVar(&pkgFilter, "package", "", "Optional package name hint for netpolicy inspection")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func evaluateWiFiBandCheck(r *LANCheckReport) {
	ws := r.WiFi
	if !ws.Connected || ws.IPv4 == "" {
		r.Checks = append(r.Checks, LANCheckFinding{
			ID:          "wifi_interface",
			Status:      "warn",
			Summary:     "Headset wlan0 has no IPv4 address or Wi-Fi is disconnected.",
			Remediation: "Connect Space Pro to a 5 GHz or 6 GHz Wi-Fi network before running LAN companion services.",
		})
		return
	}

	// Check 2.4GHz or low PHY rate bottleneck (accounting for MLO links).
	active5Or6 := false
	active24Only := ws.Band == "2.4GHz"
	for _, link := range ws.AffiliatedMLOLinks {
		if link.State == "ACTIVE" && (link.Band == "5GHz" || link.Band == "6GHz") {
			active5Or6 = true
		}
	}
	if active5Or6 {
		active24Only = false
	}

	lowSpeed := ws.LinkSpeedMbps > 0 && ws.LinkSpeedMbps < 300
	if active24Only || lowSpeed {
		r.BandBottleneck = true
		r.Checks = append(r.Checks, LANCheckFinding{
			ID:          "wifi_band_bottleneck",
			Status:      "warn",
			Summary:     fmt.Sprintf("Wi-Fi bottleneck detected: band=%s freq=%dMHz link=%dMbps standard=%s.", ws.Band, ws.FrequencyMHz, ws.LinkSpeedMbps, fallbackWiFi(ws.Standard)),
			Remediation: "Split merged 2.4G+5G SSIDs on the router and lock Space Pro to a clean 5 GHz (160 MHz) or 6 GHz channel; disable TWT/MLO if random disconnects occur.",
		})
		return
	}

	r.Checks = append(r.Checks, LANCheckFinding{
		ID:      "wifi_band_ok",
		Status:  "ok",
		Summary: fmt.Sprintf("Headset Wi-Fi healthy: band=%s (%s), freq=%dMHz, link=%dMbps, MLO links=%d.", ws.Band, ws.BandSource, ws.FrequencyMHz, ws.LinkSpeedMbps, len(ws.AffiliatedMLOLinks)),
	})
}

func probeHeadsetOutbound(ctx context.Context, client *adb.Client, hostIP string, hostPort int) LANProbeResult {
	if hostIP == "" {
		return LANProbeResult{
			Direction: "headset_to_host",
			Method:    "skipped",
			Detail:    "Host LAN IPv4 could not be auto-detected; pass --host-ip <ipv4> to probe headset outbound reachability.",
		}
	}

	if hostPort > 0 {
		target := net.JoinHostPort(hostIP, strconv.Itoa(hostPort))
		// Portable read-only TCP reachability check inside Android shell (toybox nc / curl / bash /dev/tcp).
		probeScript := fmt.Sprintf(
			`if command -v nc >/dev/null 2>&1; then nc -z -w 2 %s %d >/dev/null 2>&1 && echo OUTBOUND_OK || echo OUTBOUND_FAIL; `+
				`elif command -v curl >/dev/null 2>&1; then curl -s --connect-timeout 2 telnet://%s:%d >/dev/null 2>&1 && echo OUTBOUND_OK || echo OUTBOUND_FAIL; `+
				`else echo OUTBOUND_TOOL_MISSING; fi`,
			hostIP, hostPort, hostIP, hostPort,
		)
		out, err := client.Shell(ctx, probeScript)
		if err != nil {
			ok := false
			return LANProbeResult{Direction: "headset_to_host", Method: "tcp", Target: target, Reachable: &ok, Detail: err.Error()}
		}
		if strings.Contains(out, "OUTBOUND_OK") {
			ok := true
			return LANProbeResult{Direction: "headset_to_host", Method: "tcp", Target: target, Reachable: &ok, Detail: "Headset connected to host TCP port."}
		}
		if strings.Contains(out, "OUTBOUND_TOOL_MISSING") {
			return LANProbeResult{Direction: "headset_to_host", Method: "skipped", Target: target, Detail: "Neither nc nor curl available in headset shell for TCP probe."}
		}
		ok := false
		return LANProbeResult{Direction: "headset_to_host", Method: "tcp", Target: target, Reachable: &ok, Detail: "Headset failed to connect to host TCP port."}
	}

	// ICMP fallback when --host-port is 0.
	out, err := client.Shell(ctx, fmt.Sprintf("ping -c 1 -W 2 %s >/dev/null 2>&1 && echo PING_OK || echo PING_FAIL", hostIP))
	if err != nil {
		ok := false
		return LANProbeResult{Direction: "headset_to_host", Method: "icmp", Target: hostIP, Reachable: &ok, Detail: err.Error()}
	}
	ok := strings.Contains(out, "PING_OK")
	detail := "Headset ping to host succeeded."
	if !ok {
		detail = "Headset ping to host timed out or failed."
	}
	return LANProbeResult{Direction: "headset_to_host", Method: "icmp", Target: hostIP, Reachable: &ok, Detail: detail}
}

func probeHostInbound(ctx context.Context, hooks lanCheckHooks, headsetIP string, headsetPort int) LANProbeResult {
	if strings.TrimSpace(headsetIP) == "" {
		return LANProbeResult{
			Direction: "host_to_headset",
			Method:    "skipped",
			Detail:    "Headset wlan0 IPv4 unavailable; skipped host->headset inbound TCP probe.",
		}
	}
	target := net.JoinHostPort(headsetIP, strconv.Itoa(headsetPort))
	dial := hooks.dialTCP
	if dial == nil {
		dial = defaultLANCheckHooks().dialTCP
	}
	if err := dial(ctx, target); err != nil {
		ok := false
		return LANProbeResult{
			Direction: "host_to_headset",
			Method:    "tcp",
			Target:    target,
			Reachable: &ok,
			Detail:    err.Error(),
		}
	}
	ok := true
	return LANProbeResult{
		Direction: "host_to_headset",
		Method:    "tcp",
		Target:    target,
		Reachable: &ok,
		Detail:    "Host connected to headset inbound TCP port.",
	}
}

func evaluateLANAsymmetry(r *LANCheckReport) {
	outOK := r.OutboundProbe.Reachable != nil && *r.OutboundProbe.Reachable
	outFail := r.OutboundProbe.Reachable != nil && !*r.OutboundProbe.Reachable
	inOK := r.InboundProbe.Reachable != nil && *r.InboundProbe.Reachable
	inFail := r.InboundProbe.Reachable != nil && !*r.InboundProbe.Reachable

	switch {
	case outOK && inFail:
		r.AsymmetryDetected = true
		r.TopologyVerdict = "asymmetric_egress_only"
		r.RecommendedTopology = "reverse-pull"
		r.Checks = append(r.Checks, LANCheckFinding{
			ID:      "lan_ingress_asymmetry",
			Status:  "warn",
			Summary: fmt.Sprintf("Bidirectional LAN asymmetry detected: headset reaches host outbound (%s), but host CANNOT reach headset inbound (%s).", r.OutboundProbe.Target, r.InboundProbe.Target),
			Remediation: "Use reverse-pull topology (verified on PICO Space Pro): advertise Mac/phone over mDNS or fixed host relay and let the headset initiate outbound HTTP/WebSocket pull connections instead of binding an inbound headset server port. Also check macOS System Settings -> Privacy & Security -> Local Network.",
		})
	case inFail && !outFail:
		r.TopologyVerdict = "inbound_blocked"
		r.RecommendedTopology = "reverse-pull"
		r.Checks = append(r.Checks, LANCheckFinding{
			ID:      "lan_inbound_blocked",
			Status:  "warn",
			Summary: fmt.Sprintf("Host could not reach headset inbound port %s (%s).", r.InboundProbe.Target, r.InboundProbe.Detail),
			Remediation: "Prefer reverse-pull topology (headset connects outbound to host), verify the target service is listening on the headset, or grant macOS Local Network access.",
		})
	case outFail && inOK:
		r.AsymmetryDetected = true
		r.TopologyVerdict = "outbound_blocked"
		r.RecommendedTopology = "check-host-firewall"
		r.Checks = append(r.Checks, LANCheckFinding{
			ID:          "lan_outbound_blocked",
			Status:      "warn",
			Summary:     fmt.Sprintf("Host reaches headset inbound (%s), but headset failed to reach host outbound (%s).", r.InboundProbe.Target, r.OutboundProbe.Target),
			Remediation: "Check macOS Application Firewall / host listener binding (bind 0.0.0.0, not 127.0.0.1) and verify no VPN intercepts LAN routes.",
		})
	case outOK && inOK:
		r.TopologyVerdict = "bidirectional_ok"
		r.RecommendedTopology = "direct-or-reverse-pull"
		r.Checks = append(r.Checks, LANCheckFinding{
			ID:      "lan_bidirectional_ok",
			Status:  "ok",
			Summary: fmt.Sprintf("Bidirectional LAN reachability succeeded (outbound %s & inbound %s).", r.OutboundProbe.Target, r.InboundProbe.Target),
		})
	default:
		r.TopologyVerdict = "incomplete"
		r.Checks = append(r.Checks, LANCheckFinding{
			ID:          "lan_probe_incomplete",
			Status:      "info",
			Summary:     "Bidirectional probe incomplete (missing host IP or headset Wi-Fi IP).",
			Remediation: "Pass --host-ip <ipv4> --host-port <port> --headset-port <port> to run a full bidirectional asymmetry test.",
		})
	}
}

var vpnLineRe = regexp.MustCompile(`(?i)(TRANSPORT_VPN|VpnInfo|tun\d+|com\.follow\.clash|com\.tailscale\.ipn|feilian)`)

func evaluateVPNCheck(r *LANCheckReport, connOut string) {
	var hits []string
	for _, line := range strings.Split(strings.ReplaceAll(connOut, "\r", ""), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if vpnLineRe.MatchString(trimmed) {
			hits = append(hits, trimmed)
		}
	}
	if len(hits) > 0 {
		r.VPNActive = true
		r.VPNDetails = hits
		r.Checks = append(r.Checks, LANCheckFinding{
			ID:          "android_vpn_service",
			Status:      "warn",
			Summary:     fmt.Sprintf("Active Android VpnService / TUN route detected (%d matching connectivity record(s)).", len(hits)),
			Remediation: "Ensure LAN subnets and mDNS bypass the VPN tunnel; Android allows only one VpnService and VPN routing/100ms handshake timeouts can break LAN peer discovery and PICO Connect.",
		})
		return
	}
	r.Checks = append(r.Checks, LANCheckFinding{
		ID:      "android_vpn_service",
		Status:  "ok",
		Summary: "No active Android VpnService detected in dumpsys connectivity.",
	})
}

var appBackgroundPolicyRe = regexp.MustCompile(`(?i)(APP_BACKGROUND|RESTRICT_BACKGROUND|REJECT_METERED_BACKGROUND|BLOCKED_REASON_APP_BACKGROUND)`)

func evaluateNetPolicyCheck(r *LANCheckReport, netPolOut, pkgFilter string) {
	var hits []string
	for _, line := range strings.Split(strings.ReplaceAll(netPolOut, "\r", ""), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if appBackgroundPolicyRe.MatchString(trimmed) {
			if pkgFilter == "" || strings.Contains(trimmed, pkgFilter) || !strings.Contains(trimmed, "package=") {
				hits = append(hits, trimmed)
			}
		}
	}
	if len(hits) > 0 {
		r.AppBackgroundPolicy = true
		r.NetPolicyDetails = hits
		r.Checks = append(r.Checks, LANCheckFinding{
			ID:          "netpolicy_app_background",
			Status:      "warn",
			Summary:     fmt.Sprintf("Detected APP_BACKGROUND / background netpolicy restrictions (%d line(s) in dumpsys netpolicy).", len(hits)),
			Remediation: "PICO OS 6 blocks background UDP DNS/sockets with EPERM under APP_BACKGROUND netpolicy. Run a foreground shortService FGS (or keep the companion activity in foreground) rather than misdiagnosing as DNS/VPN failure.",
		})
		return
	}
	r.Checks = append(r.Checks, LANCheckFinding{
		ID:      "netpolicy_app_background",
		Status:  "ok",
		Summary: "No APP_BACKGROUND netpolicy restrictions detected in dumpsys netpolicy output.",
	})
}

func detectPrimaryLocalIPv4() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, aerr := iface.Addrs()
		if aerr != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok || ipNet.IP == nil {
				continue
			}
			v4 := ipNet.IP.To4()
			if v4 == nil || v4.IsLoopback() || v4.IsLinkLocalUnicast() {
				continue
			}
			return v4.String()
		}
	}
	return ""
}

func fallbackWiFi(s string) string {
	if strings.TrimSpace(s) == "" {
		return "unknown"
	}
	return s
}

func renderLANCheckHuman(app *cli.App, r LANCheckReport) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "PICO Space Pro Bidirectional LAN Asymmetry Check", color)
		cli.PrintKV(w, "Status", cli.Badge(r.Status, color))
		if r.HeadsetIP != "" {
			cli.PrintKV(w, "Headset wlan0 IP", app.Redact(r.HeadsetIP))
		}
		if r.HostIP != "" {
			cli.PrintKV(w, "Host LAN IP", app.Redact(r.HostIP))
		}
		if r.TopologyVerdict != "" {
			cli.PrintKV(w, "Topology verdict", r.TopologyVerdict)
		}
		if r.RecommendedTopology != "" {
			cli.PrintKV(w, "Recommended", r.RecommendedTopology)
		}
		if !r.DryRun {
			printWiFiStatus(w, r.WiFi)
		}
		if len(r.Checks) > 0 {
			rows := make([][]string, 0, len(r.Checks))
			for _, c := range r.Checks {
				rows = append(rows, []string{cli.Badge(c.Status, color), c.ID, app.Redact(c.Summary)})
			}
			cli.PrintTable(w, []string{"STATUS", "CHECK", "SUMMARY"}, rows)
			for _, c := range r.Checks {
				if c.Status == "warn" && c.Remediation != "" {
					cli.PrintHint(w, fmt.Sprintf("[%s] %s", c.ID, c.Remediation), color)
				}
			}
		}
	}
}
