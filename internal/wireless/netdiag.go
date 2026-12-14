package wireless

import (
	"net"
	"sort"
	"strconv"
	"strings"
)

// ListeningPort is one LISTEN socket parsed from /proc/net/tcp{,6}.
//
// The previous implementation parsed the table on the headset with an awk
// script using gawk-only `strtonum("0x" ...)`. Toybox awk on PICO OS 6 does
// not implement strtonum, so the pipeline failed silently (stderr suppressed)
// and `wireless status` always reported an empty listening_ports list. The
// device now only cats the proc tables and all hex decoding happens here in
// Go, which is deterministic and unit-testable with captured samples.
type ListeningPort struct {
	Port         int    `json:"port"`
	Proto        string `json:"proto"` // tcp | tcp6
	State        string `json:"state"` // raw hex state (0A = LISTEN)
	LocalAddress string `json:"local_address"`
}

// MDNSService is one structured `adb mdns services` advertisement.
type MDNSService struct {
	Name   string `json:"name"`
	Target string `json:"target"` // host:port as printed by adb
	Host   string `json:"host,omitempty"`
	Port   int    `json:"port,omitempty"`
}

// ParseProcNetTCPListeners parses concatenated `/proc/net/tcp` and
// `/proc/net/tcp6` content. Only LISTEN (state 0A) sockets are returned.
// The address column is `HEXIP:HEXPORT`; IPv4 rows carry an 8-hex-char
// address and IPv6 rows a 32-hex-char address, which lets the concatenated
// stream be classified without source markers.
func ParseProcNetTCPListeners(raw string) []ListeningPort {
	var out []ListeningPort
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r", ""), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		local := fields[1]
		if local == "local_address" || !strings.Contains(local, ":") {
			continue // header row
		}
		state := strings.ToUpper(fields[3])
		if state != "0A" {
			continue
		}
		ipHex, portHex, ok := strings.Cut(local, ":")
		if !ok {
			continue
		}
		port, err := strconv.ParseInt(portHex, 16, 64)
		if err != nil || port <= 0 || port > 65535 {
			continue
		}
		proto := "tcp"
		switch len(ipHex) {
		case 32:
			proto = "tcp6"
		case 8:
			proto = "tcp"
		default:
			proto = "tcp" // unknown width; keep the row with the default family
		}
		key := proto + ":" + strconv.Itoa(int(port))
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, ListeningPort{
			Port:         int(port),
			Proto:        proto,
			State:        state,
			LocalAddress: local,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Port != out[j].Port {
			return out[i].Port < out[j].Port
		}
		return out[i].Proto < out[j].Proto
	})
	return out
}

// UniqueListeningPorts returns the sorted unique decimal port numbers across
// both TCP families (the contract shape for WirelessStatusResult.ListeningPorts).
func UniqueListeningPorts(listeners []ListeningPort) []string {
	seen := map[int]bool{}
	ports := make([]int, 0, len(listeners))
	for _, l := range listeners {
		if !seen[l.Port] {
			seen[l.Port] = true
			ports = append(ports, l.Port)
		}
	}
	sort.Ints(ports)
	out := make([]string, 0, len(ports))
	for _, p := range ports {
		out = append(out, strconv.Itoa(p))
	}
	return out
}

// ParseMDNSServices parses `adb mdns services` output tolerantly across adb
// versions. The last whitespace-separated field is the advertised
// `host:port` target; all preceding fields are joined as the service name
// (some builds print the instance and service type as separate columns).
// Header lines and rows without a parseable host:port target are skipped.
func ParseMDNSServices(raw string) []MDNSService {
	var out []MDNSService
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r", ""), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "List of discovered") {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 2 {
			continue
		}
		target := fields[len(fields)-1]
		host, portStr, err := net.SplitHostPort(target)
		if err != nil {
			continue
		}
		port, err := strconv.Atoi(portStr)
		if err != nil || port <= 0 || port > 65535 {
			continue
		}
		name := strings.Join(fields[:len(fields)-1], " ")
		out = append(out, MDNSService{
			Name:   name,
			Target: target,
			Host:   host,
			Port:   port,
		})
	}
	return out
}
