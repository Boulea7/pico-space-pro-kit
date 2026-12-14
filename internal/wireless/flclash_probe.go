package wireless

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

type flClashProbe struct {
	ProxyConnectStatus int    `json:"proxy_connect_status,omitempty"`
	HTTPSStatus        int    `json:"https_status,omitempty"`
	VerifiedTLS        bool   `json:"verified_tls"`
	Inbound            string `json:"proxy_inbound"`
	RuleSelection      string `json:"rule_selection"`
	ProfileImport      string `json:"profile_import"`
}

func newFlClashProbeCmd(app *cli.App) *cobra.Command {
	var port int
	cmd := &cobra.Command{
		Use: "probe", Short: "Verify a real HTTPS request through the headset's loopback HTTP or mixed proxy", Args: cobra.NoArgs,
		Long: "Use the existing ADB connection and Android toybox nc. Send one HTTPS HEAD to example.com. The CLI validates TLS with its normal trust store. Check FlClash Connections for app ownership, rule and outbound.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if port < 1 || port > 65535 {
				return cli.ValidationError("FLCLASH_INVALID_PORT", "The local mixed or HTTP port must be between 1 and 65535.")
			}
			client, err := flClashDevice(cmd.Context(), app)
			if err != nil {
				return err
			}
			state, err := readFlClashState(cmd.Context(), client)
			if err != nil {
				return err
			}
			if !state.Installed {
				return cli.ValidationError("FLCLASH_NOT_INSTALLED", "FlClash must be installed to check its local proxy entry.")
			}
			result := flClashProbe{Inbound: "planned", RuleSelection: "unobserved", ProfileImport: "unobserved"}
			if !app.Options.DryRun {
				runner, ok := app.Runner.(cli.InteractiveRunner)
				if !ok {
					return cli.RuntimeError("FLCLASH_ADB_STREAM_UNAVAILABLE", "This ADB runner cannot open a bidirectional stream.", nil)
				}
				result, err = probeFlClash(cmd.Context(), client, runner, port, "https://example.com/", nil)
			}
			render := func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Headset loopback proxy", color)
				cli.PrintKV(w, "HTTPS inbound", result.Inbound)
				cli.PrintKV(w, "Proxy CONNECT status", strconv.Itoa(result.ProxyConnectStatus))
				cli.PrintKV(w, "TLS verified", strconv.FormatBool(result.VerifiedTLS))
				cli.PrintKV(w, "HTTPS response", strconv.Itoa(result.HTTPSStatus))
				cli.PrintHint(w, "In FlClash Connections check the matching HEAD request, rule and outbound.", color)
			}
			if err != nil {
				return app.WriteFailedResult(cmd, nil, result, err, render)
			}
			return app.WriteResult(cmd, nil, result, render)
		},
	}
	cmd.Flags().IntVar(&port, "port", 7890, "HTTP or mixed proxy port on the headset's loopback")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// Carry HTTP CONNECT and TLS directly over the already authorized USB/Wi-Fi ADB
// transport. This creates no network listener and cannot fall back to a Mac proxy.
func probeFlClash(ctx context.Context, client *adb.Client, runner cli.InteractiveRunner, port int, target string, roots *x509.CertPool) (flClashProbe, error) {
	result := flClashProbe{Inbound: "unverified", RuleSelection: "unobserved", ProfileImport: "unobserved"}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	proxyHost := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	var connectStatus atomic.Int32
	transport := &http.Transport{
		Proxy:             http.ProxyURL(&url.URL{Scheme: "http", Host: proxyHost}),
		TLSClientConfig:   &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots},
		DisableKeepAlives: true,
		OnProxyConnectResponse: func(_ context.Context, _ *url.URL, _ *http.Request, res *http.Response) error {
			connectStatus.Store(int32(res.StatusCode))
			return nil
		},
		DialContext: func(_ context.Context, _, address string) (net.Conn, error) {
			if address != proxyHost {
				return nil, fmt.Errorf("unexpected proxy address")
			}
			// An actual OS pipe lets exec observe an early nc exit even if
			// the HTTP client is still waiting for a CONNECT response.
			input, feed, err := os.Pipe()
			if err != nil {
				return nil, err
			}
			httpEnd, adbEnd := net.Pipe()
			go func() {
				defer feed.Close()
				_, _ = io.Copy(feed, adbEnd)
			}()
			go func() {
				defer input.Close()
				defer adbEnd.Close()
				_ = runner.RunAttached(ctx, input, adbEnd, io.Discard, client.Binary,
					client.Args("shell", "-T", "toybox", "nc", "-w", "8", "127.0.0.1", strconv.Itoa(port))...)
			}()
			return httpEnd, nil
		},
	}
	defer transport.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, target, nil)
	if err != nil {
		return result, cli.ValidationError("FLCLASH_PROBE_TARGET_INVALID", "The configured HTTPS test site is invalid.")
	}
	res, err := transport.RoundTrip(req)
	result.ProxyConnectStatus = int(connectStatus.Load())
	if err != nil {
		return result, cli.RuntimeError("FLCLASH_HTTPS_UNVERIFIED", "The loopback proxy did not complete a verified HTTPS request. Check FlClash's running state and mixed port.", nil)
	}
	defer res.Body.Close()
	result.HTTPSStatus = res.StatusCode
	result.VerifiedTLS = res.TLS != nil && len(res.TLS.VerifiedChains) > 0
	if result.ProxyConnectStatus != http.StatusOK || !result.VerifiedTLS {
		return result, cli.RuntimeError("FLCLASH_HTTPS_UNVERIFIED", "The local proxy response did not establish a verified TLS connection.", nil)
	}
	result.Inbound = "verified_https"
	return result, nil
}
