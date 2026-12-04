package wireless

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Hash on the headset so neither a subprocess argument nor its reply contains the hardware serial.
const doctorIdentityShell = `case "$(getprop ro.product.model)" in
  B3110|'PICO Space Pro'|PICO_Space_Pro) printf 'B3110\n' ;;
  '') echo model_unavailable; exit 0 ;;
  *) echo other_model; exit 0 ;;
esac
serial=$(getprop ro.serialno)
case "$serial" in ''|unknown|UNKNOWN|null) exit 0 ;; esac
digest=$(printf %s "$serial" | sha256sum 2>/dev/null) && printf '%.64s\n' "$digest"
exit 0`

type doctorADBPath struct {
	Kind        string `json:"kind"`
	TransportID uint64 `json:"transport_id,omitempty"`
	State       string `json:"transport_state"`
	Shell       string `json:"shell_status"`
	Identity    string `json:"identity_status"`
	digest      string
}

type doctorADBPaths struct {
	Server              doctorServerEndpoint `json:"adb_server"`
	Listing             string               `json:"listing_status"`
	Reference           string               `json:"identity_reference"`
	SelectedTransportID uint64               `json:"selected_transport_id,omitempty"`
	SelectedADBCommand  string               `json:"selected_adb_command,omitempty"`
	Paths               []doctorADBPath      `json:"paths"`
}

// RFC 6598 shared address space is also used by private overlay networks.
var sharedADBRange = netip.PrefixFrom(netip.AddrFrom4([4]byte{100, 64, 0, 0}), 10)

func doctorPathKind(d adb.Device) string {
	s := strings.ToLower(strings.TrimSuffix(d.Serial, "."))
	if strings.HasPrefix(s, "emulator-") || d.Serial == "" {
		return ""
	}
	if d.Transport == "usb" {
		return "usb"
	}
	for _, suffix := range []string{"._adb-tls-connect._tcp", "._adb._tcp"} {
		if strings.HasSuffix(strings.TrimSuffix(s, ".local"), suffix) {
			return "private_network"
		}
	}
	if strings.HasPrefix(s, "localhost:") {
		s = "127.0.0.1:" + strings.TrimPrefix(s, "localhost:")
	}
	if host, port, err := net.SplitHostPort(s); err == nil && strings.HasSuffix(host, ".local") {
		n, err := strconv.ParseUint(port, 10, 16)
		if err == nil && n > 0 {
			return "private_network"
		}
	}
	ap, err := netip.ParseAddrPort(s)
	if err != nil || ap.Port() == 0 {
		return ""
	}
	ip := ap.Addr().Unmap()
	switch {
	case ip.IsLoopback():
		return "loopback"
	case ip.IsPrivate() || ip.IsLinkLocalUnicast() || sharedADBRange.Contains(ip):
		return "private_network"
	default:
		return ""
	}
}

func doctorSerialDigest(s string) string {
	d := sha256.Sum256([]byte(s))
	return hex.EncodeToString(d[:])
}

func readDoctorReference(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1024 {
		return "", cli.ValidationError("ADB_IDENTITY_FILE", "The local reference must contain one headset hardware serial.")
	}
	file, err := os.Open(path)
	if err == nil {
		defer file.Close()
		if opened, statErr := file.Stat(); statErr == nil && os.SameFile(info, opened) {
			data, readErr := io.ReadAll(io.LimitReader(file, 1025))
			s := strings.TrimSpace(string(data))
			if readErr == nil && len(data) <= 1024 && s != "" && !strings.ContainsAny(s, " \t\r\n\x00") {
				return doctorSerialDigest(s), nil
			}
		}
	}
	return "", cli.ValidationError("ADB_IDENTITY_FILE", "The local reference must contain one headset hardware serial.")
}

func runDoctorADBPaths(cmd *cobra.Command, app *cli.App, hooks Hooks, serialFile string, server doctorServerEndpoint) error {
	ref := ""
	report := doctorADBPaths{Server: server, Listing: "unavailable", Reference: "none", Paths: []doctorADBPath{}}
	if serialFile != "" {
		var err error
		ref, err = readDoctorReference(serialFile)
		if err != nil {
			return err
		}
		report.Reference = "serial_file"
	}
	query := func(ctx context.Context, transportID uint64) (string, error) {
		return server.read(ctx, hooks, transportID)
	}
	listCtx, stop := context.WithTimeout(cmd.Context(), doctorADBTimeout)
	listed, err := query(listCtx, 0)
	available := err == nil && listCtx.Err() == nil
	stop()
	if available {
		report.Listing = "ok"
		report.inspect(cmd.Context(), query, adb.ParseDevicesOutput(listed), ref, app.DeviceSerial())
		if report.SelectedTransportID != 0 {
			report.SelectedADBCommand = fmt.Sprintf("adb -H %s -P %d -t %d", server.Host, server.Port, report.SelectedTransportID)
		}
	}
	return app.WriteResult(cmd, nil, report, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "Registered ADB paths", color)
		cli.PrintKV(w, "Local ADB server", server.address())
		cli.PrintKV(w, "Local ADB listing", report.Listing)
		cli.PrintKV(w, "Identity reference", report.Reference)
		var rows [][]string
		for _, path := range report.Paths {
			id := "—"
			if path.TransportID != 0 {
				id = strconv.FormatUint(path.TransportID, 10)
			}
			rows = append(rows, []string{path.Kind, id, path.State, path.Shell, path.Identity})
		}
		cli.PrintTable(w, []string{"PATH", "LOCAL ID", "ADB", "SHELL", "HEADSET"}, rows)
		if report.SelectedTransportID != 0 {
			cli.PrintKV(w, "Verified ADB selector", report.SelectedADBCommand)
		} else if report.Reference == "none" || report.Reference == "multiple_usb_headsets" {
			cli.PrintHint(w, "Use --serial-file with a known local hardware serial to match paths without a USB reference.", color)
		}
	})
}

type doctorADBQuery func(context.Context, uint64) (string, error)

func (report *doctorADBPaths) inspect(ctx context.Context, query doctorADBQuery, devices []adb.Device, ref, selectedSerial string) {
	var usbRef, selectedRef string
	for _, d := range devices {
		kind := doctorPathKind(d)
		if kind == "" {
			continue
		}
		id, err := strconv.ParseUint(d.TransportID, 10, 64)
		if err != nil {
			id = 0
		}
		path := doctorADBPath{Kind: kind, TransportID: id, State: "other", Shell: "not_checked", Identity: "unverified"}
		switch d.State {
		case "device", "offline", "unauthorized", "recovery", "sideload", "bootloader":
			path.State = d.State
		}
		if path.State == "device" {
			switch {
			case id == 0:
				path.Shell = "missing_transport_id"
			case ctx.Err() != nil:
				path.Shell = "canceled"
			default:
				probeDoctorPath(ctx, query, &path)
			}
		}
		report.Paths = append(report.Paths, path)
		if path.digest == "" {
			continue
		}
		if d.Serial == selectedSerial {
			selectedRef = path.digest
		}
		if kind == "usb" && doctorSerialDigest(d.Serial) == path.digest {
			if usbRef == "" {
				usbRef = path.digest
			} else if usbRef != path.digest {
				usbRef = "ambiguous"
			}
		}
	}
	if ref == "" {
		switch {
		case selectedSerial != "":
			ref, report.Reference = selectedRef, "selected_transport"
		case usbRef == "ambiguous":
			report.Reference = "multiple_usb_headsets"
		case usbRef != "":
			ref, report.Reference = usbRef, "verified_usb"
		}
	}
	// Prefer a verified cable, then LAN, then relay. A listing or a model alone cannot select a device.
	priority := map[string]int{"usb": 1, "private_network": 2, "loopback": 3}
	best := 4
	for i := range report.Paths {
		p := &report.Paths[i]
		if p.digest == "" || ref == "" {
			continue
		}
		if p.digest != ref {
			p.Identity = "different_headset"
			continue
		}
		p.Identity = "matched"
		if priority[p.Kind] < best {
			best, report.SelectedTransportID = priority[p.Kind], p.TransportID
		}
	}
}

func probeDoctorPath(ctx context.Context, query doctorADBQuery, path *doctorADBPath) {
	probeCtx, stop := context.WithTimeout(ctx, doctorADBTimeout)
	defer stop()
	replyText, err := query(probeCtx, path.TransportID)
	switch {
	case errors.Is(probeCtx.Err(), context.DeadlineExceeded) || os.IsTimeout(err):
		path.Shell = "timeout"
	case err != nil || probeCtx.Err() != nil:
		path.Shell = "failed"
	default:
		reply := strings.Fields(replyText)
		if len(reply) == 0 {
			path.Shell = "unexpected_reply"
			return
		}
		path.Shell = "responsive"
		switch {
		case len(reply) == 1 && reply[0] == "other_model":
			path.Identity = "other_model"
		case len(reply) == 1 && reply[0] == "model_unavailable":
			path.Identity = "model_unavailable"
		case len(reply) == 1 && reply[0] == "B3110":
			path.Identity = "hardware_id_unavailable"
		case len(reply) == 2 && reply[0] == "B3110" && len(reply[1]) == sha256.Size*2:
			if _, err := hex.DecodeString(reply[1]); err == nil {
				path.Identity, path.digest = "b3110_no_reference", strings.ToLower(reply[1])
				return
			}
			fallthrough
		default:
			path.Shell = "unexpected_reply"
		}
	}
}
