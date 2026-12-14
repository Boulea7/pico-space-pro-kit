package wireless

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

type doctorServerEndpoint struct {
	Host string `json:"host"`
	Port uint16 `json:"port"`
}

func (s doctorServerEndpoint) address() string {
	return net.JoinHostPort(s.Host, strconv.Itoa(int(s.Port)))
}

func resolveDoctorADBServer(getenv func(string) string, flagPort string, flagSet bool) (doctorServerEndpoint, error) {
	const loopback = "127.0.0.1"
	host, port := loopback, "5037"
	if flagSet {
		// An explicit port always selects this machine, regardless of the caller's ADB environment.
		port = flagPort
	} else if getenv != nil {
		if socket := getenv("ADB_SERVER_SOCKET"); socket != "" {
			spec, tcp := strings.CutPrefix(socket, "tcp:")
			if !tcp {
				return doctorServerEndpoint{}, invalidDoctorADBServer()
			}
			port = spec
			if strings.Contains(spec, ":") {
				var err error
				host, port, err = net.SplitHostPort(spec)
				if err != nil || host == "" {
					return doctorServerEndpoint{}, invalidDoctorADBServer()
				}
			}
		} else {
			if address := getenv("ANDROID_ADB_SERVER_ADDRESS"); address != "" {
				host = address
			}
			if configured := getenv("ANDROID_ADB_SERVER_PORT"); configured != "" {
				port = configured
			}
		}
	}
	if strings.EqualFold(host, "localhost") {
		host = loopback
	}
	ip, err := netip.ParseAddr(host)
	n, portErr := strconv.ParseUint(port, 10, 16)
	if err != nil || ip.Zone() != "" || !ip.Unmap().IsLoopback() || portErr != nil || n == 0 {
		return doctorServerEndpoint{}, invalidDoctorADBServer()
	}
	return doctorServerEndpoint{Host: ip.Unmap().String(), Port: uint16(n)}, nil
}

func invalidDoctorADBServer() error {
	return cli.ValidationError("ADB_SERVER_NOT_LOCAL", "Select a loopback TCP ADB server with a port from 1 to 65535, for example --adb-server-port 5038.")
}

// Send only the ADB listing or the fixed identity probe. The adb executable can start a
// missing daemon or restart a different version, even when the command is read-only.
func (s doctorServerEndpoint) read(ctx context.Context, hooks Hooks, transportID uint64) (string, error) {
	dial := hooks.DialADBServer
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	conn, err := dial(ctx, "tcp", s.address())
	if err != nil {
		return "", err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return "", err
		}
	}

	if transportID == 0 {
		if err := doctorADBRequest(conn, "host:devices-l"); err != nil {
			return "", err
		}
		var length [4]byte
		if _, err := io.ReadFull(conn, length[:]); err != nil {
			return "", err
		}
		n, err := strconv.ParseUint(string(length[:]), 16, 16)
		if err != nil {
			return "", errors.New("invalid ADB listing length")
		}
		b := make([]byte, n)
		_, err = io.ReadFull(conn, b)
		return string(b), err
	}
	// The transport selection and shell request must share this exact server connection.
	if err := doctorADBRequest(conn, "host:transport-id:"+strconv.FormatUint(transportID, 10)); err != nil {
		return "", err
	}
	if err := doctorADBRequest(conn, "shell:"+doctorIdentityShell); err != nil {
		return "", err
	}
	b, err := io.ReadAll(io.LimitReader(conn, 513))
	if len(b) > 512 {
		return "", errors.New("unexpected ADB identity reply length")
	}
	return string(b), err
}

func doctorADBRequest(conn net.Conn, service string) error {
	if _, err := fmt.Fprintf(conn, "%04x%s", len(service), service); err != nil {
		return err
	}
	var status [4]byte
	if _, err := io.ReadFull(conn, status[:]); err != nil {
		return err
	}
	if string(status[:]) != "OKAY" {
		return errors.New("ADB server rejected the read-only request")
	}
	return nil
}

func listDoctorADBServers(cmd *cobra.Command, app *cli.App, hooks Hooks) error {
	if _, err := app.Runner.LookPath("lsof"); err != nil {
		return cli.RuntimeError("ADB_LISTENER_INVENTORY_UNAVAILABLE", "Local listener discovery requires lsof. Select a known port with --adb-server-port.", nil)
	}
	ctx, stop := context.WithTimeout(cmd.Context(), 3*time.Second)
	defer stop()
	// lsof intersects these filters. It reads kernel records without dialing candidate ports.
	list, err := app.Runner.Run(ctx, "lsof", "-nP", "-a", "-u", strconv.Itoa(hooks.uid()), "-c", "adb", "-iTCP", "-sTCP:LISTEN", "-Fpcn")
	if err != nil && (ctx.Err() != nil || list.ExitCode != 1 || list.Stderr != "" || list.Stdout != "") {
		return cli.RuntimeError("ADB_LISTENER_INVENTORY_UNAVAILABLE", "Could not list local ADB listeners with lsof. Select a known port with --adb-server-port.", nil)
	}
	servers := []doctorServerEndpoint{}
	isADB := false
	for _, field := range strings.Split(list.Stdout, "\n") {
		switch {
		case strings.HasPrefix(field, "p"):
			isADB = false
		case strings.HasPrefix(field, "c"):
			isADB = field == "cadb"
		case isADB && strings.HasPrefix(field, "n"):
			ap, err := netip.ParseAddrPort(field[1:])
			if err == nil && ap.Port() != 0 && ap.Addr().Zone() == "" && ap.Addr().Unmap().IsLoopback() {
				servers = append(servers, doctorServerEndpoint{Host: ap.Addr().Unmap().String(), Port: ap.Port()})
			}
		}
	}
	slices.SortFunc(servers, func(a, b doctorServerEndpoint) int {
		if a.Port != b.Port {
			return int(a.Port) - int(b.Port)
		}
		return strings.Compare(a.Host, b.Host)
	})
	servers = slices.Compact(servers)
	return app.WriteResult(cmd, nil, struct {
		Servers []doctorServerEndpoint `json:"servers"`
	}{servers}, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "Local ADB listeners", color)
		if len(servers) == 0 {
			cli.PrintHint(w, "No loopback ADB listener was visible for this user.", color)
		}
		for _, server := range servers {
			fmt.Fprintf(w, "%s\n", server.address())
		}
	})
}
