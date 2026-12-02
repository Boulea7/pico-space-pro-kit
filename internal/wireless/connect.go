package wireless

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// SSHResult reports SSH execution or dry-run details for `spacepro wireless ssh`.
type SSHResult struct {
	DryRun   bool     `json:"dry_run,omitempty"`
	Via      string   `json:"via"`
	Target   string   `json:"target"`
	Port     int      `json:"port"`
	Command  []string `json:"command"`
	Stdout   string   `json:"stdout,omitempty"`
	Stderr   string   `json:"stderr,omitempty"`
	ExitCode int      `json:"exit_code"`
}

func newSSHCmd(app *cli.App) *cobra.Command {
	var (
		port      int
		localPort int
		user      string
		host      string
		via       string
		identity  string
	)
	cmd := &cobra.Command{
		Use:   "ssh [-- <remote command...>]",
		Short: "Connect to rootless spacepro-sshd (:2222) over LAN or ADB USB forward",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			if _, err := app.Runner.LookPath("ssh"); err != nil {
				return cli.OfflineError("SSH_NOT_FOUND", "ssh client binary not found in PATH.")
			}

			var devInfo *cli.DeviceInfo
			targetHost := host
			targetPort := port
			resolvedVia := via

			if targetHost == "" {
				client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
				if err != nil {
					return err
				}
				ws, _ := client.WiFiStatus(ctx)
				devInfo = adb.ToDeviceInfo(dev, ws.IPv4)
				app.SetLastDevice(devInfo)

				if via == "usb" || (via == "auto" && (ws.IPv4 == "" || dev.Transport == "usb")) {
					resolvedVia = "usb_forward"
					targetHost = "127.0.0.1"
					targetPort = localPort
					if !app.Options.DryRun {
						if err := client.Forward(ctx, fmt.Sprintf("tcp:%d", localPort), fmt.Sprintf("tcp:%d", port)); err != nil {
							return err
						}
					}
				} else {
					resolvedVia = "lan"
					targetHost = ws.IPv4
					targetPort = port
				}
			} else if resolvedVia == "auto" {
				resolvedVia = "direct"
			}

			sshArgs := []string{}
			if identity != "" {
				sshArgs = append(sshArgs, "-i", identity)
			}
			sshArgs = append(sshArgs,
				"-p", strconv.Itoa(targetPort),
				"-o", "StrictHostKeyChecking=accept-new",
				"-o", "ConnectTimeout=5",
				fmt.Sprintf("%s@%s", user, targetHost),
			)
			if len(args) > 0 {
				sshArgs = append(sshArgs, strings.Join(args, " "))
			}

			fullCmd := append([]string{"ssh"}, sshArgs...)
			if app.Options.DryRun {
				res := SSHResult{
					DryRun:  true,
					Via:     resolvedVia,
					Target:  fmt.Sprintf("%s@%s:%d", user, targetHost, targetPort),
					Port:    targetPort,
					Command: fullCmd,
				}
				return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "SSH Plan (Dry Run)", color)
					cli.PrintKV(w, "Via", res.Via)
					cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
				})
			}

			// Non-interactive command execution or JSON mode captures stdout/stderr cleanly.
			if len(args) > 0 || app.IsJSON() {
				nonIntArgs := append([]string{"-o", "BatchMode=yes"}, sshArgs...)
				cmdRes, err := app.Runner.Run(ctx, "ssh", nonIntArgs...)
				res := SSHResult{
					Via:      resolvedVia,
					Target:   fmt.Sprintf("%s@%s:%d", user, targetHost, targetPort),
					Port:     targetPort,
					Command:  append([]string{"ssh"}, nonIntArgs...),
					Stdout:   cmdRes.Stdout,
					Stderr:   cmdRes.Stderr,
					ExitCode: cmdRes.ExitCode,
				}
				if err != nil {
					return cli.RuntimeError("SSH_EXEC_FAILED", fmt.Sprintf("SSH command exited with code %d: %s", cmdRes.ExitCode, strings.TrimSpace(cmdRes.Stderr)), err)
				}
				return app.WriteResult(cmd, devInfo, res, func(w io.Writer, _ bool) {
					fmt.Fprint(w, res.Stdout)
				})
			}

			// Interactive PTY session
			if ir, ok := app.Runner.(cli.InteractiveRunner); ok {
				return ir.RunAttached(ctx, app.In, app.Out, app.ErrOut, "ssh", sshArgs...)
			}
			_, err := app.Runner.Run(ctx, "ssh", sshArgs...)
			return err
		},
	}

	cmd.Flags().IntVar(&port, "port", 2222, "Remote spacepro-sshd port on headset")
	cmd.Flags().IntVar(&localPort, "local-port", 2222, "Local forwarded port when using USB forward")
	cmd.Flags().StringVar(&user, "user", "shell", "SSH username on headset")
	cmd.Flags().StringVar(&host, "host", "", "Explicit target host/IP (auto-resolved via ADB if omitted)")
	cmd.Flags().StringVar(&via, "via", "auto", "Connection path: auto | usb | lan")
	cmd.Flags().StringVar(&identity, "identity", "", "Path to SSH private key file")

	cli.AnnotateMutating(cmd, false)
	cli.AnnotateNoMCP(cmd)
	return cmd
}

// TailcatShellResult reports peer resolution and command plan for `spacepro wireless tailcat-shell`.
type TailcatShellResult struct {
	DryRun        bool     `json:"dry_run,omitempty"`
	PeerAddr      string   `json:"peer_addr"`
	LocalPort     int      `json:"local_port"`
	RemotePort    int      `json:"remote_port"`
	ForwardCmd    []string `json:"forward_cmd"`
	SSHFollowup   string   `json:"ssh_followup"`
	TailcatFound  bool     `json:"tailcat_found"`
}

func newTailcatShellCmd(app *cli.App) *cobra.Command {
	var (
		peer       string
		peerFile   string
		localPort  int
		remotePort int
	)
	cmd := &cobra.Command{
		Use:   "tailcat-shell",
		Short: "Open a P2P WireGuard tailcat tunnel to the headset spacepro-sshd (coexists with FlClash TUN)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			resolvedPeer := strings.TrimSpace(peer)
			if resolvedPeer == "" && peerFile != "" {
				if b, err := os.ReadFile(peerFile); err == nil {
					resolvedPeer = strings.TrimSpace(string(b))
				}
			}
			if resolvedPeer == "" {
				if home, err := os.UserHomeDir(); err == nil {
					defaultFile := filepath.Join(home, ".config", "tailcat", "peers", "spacepro.addr")
					if b, err := os.ReadFile(defaultFile); err == nil {
						resolvedPeer = strings.TrimSpace(string(b))
					}
				}
			}
			var devInfo *cli.DeviceInfo
			if resolvedPeer == "" {
				client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
				if err == nil {
					devInfo = adb.ToDeviceInfo(dev, "")
					app.SetLastDevice(devInfo)
					if out, serr := client.Shell(ctx, fmt.Sprintf("cat '%s/tailcat.addr' 2>/dev/null || true", remoteSSHDir)); serr == nil {
						resolvedPeer = strings.TrimSpace(out)
					}
				}
			}

			if resolvedPeer == "" {
				return cli.OfflineError("TAILCAT_PEER_NOT_FOUND", "Could not resolve headset tailcat peer address.").
					WithRemediation("Run `spacepro wireless bootstrap` first, or pass `--peer <tailcat-addr>`.").
					WithNextCommands("spacepro wireless bootstrap --dry-run", "spacepro wireless status")
			}

			_, tcErr := app.Runner.LookPath("tailcat")
			forwardSpec := fmt.Sprintf("%d:%d", localPort, remotePort)
			fwdCmd := []string{"tailcat", "forward", resolvedPeer, forwardSpec}
			res := TailcatShellResult{
				DryRun:       app.Options.DryRun,
				PeerAddr:     resolvedPeer,
				LocalPort:    localPort,
				RemotePort:   remotePort,
				ForwardCmd:   fwdCmd,
				SSHFollowup:  fmt.Sprintf("ssh -p %d shell@127.0.0.1", localPort),
				TailcatFound: tcErr == nil,
			}

			if app.Options.DryRun || app.IsJSON() {
				return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "Tailcat P2P WireGuard Shell", color)
					cli.PrintKV(w, "Peer", app.Redact(res.PeerAddr))
					cli.PrintKV(w, "Forward Command", app.Redact(strings.Join(res.ForwardCmd, " ")))
					cli.PrintKV(w, "SSH Follow-up", res.SSHFollowup)
				})
			}

			if tcErr != nil {
				return cli.OfflineError("TAILCAT_NOT_FOUND", "Local `tailcat` binary not found in PATH.").
					WithRemediation("Install desktop tailcat (`go install github.com/tailscale/tailcat/cmd/tailcat@latest`) and re-run.")
			}
			if ir, ok := app.Runner.(cli.InteractiveRunner); ok {
				return ir.RunAttached(ctx, app.In, app.Out, app.ErrOut, fwdCmd[0], fwdCmd[1:]...)
			}
			_, err := app.Runner.Run(ctx, fwdCmd[0], fwdCmd[1:]...)
			return err
		},
	}

	cmd.Flags().StringVar(&peer, "peer", "", "Headset tailcat peer address")
	cmd.Flags().StringVar(&peerFile, "peer-file", "", "File containing headset tailcat peer address")
	cmd.Flags().IntVar(&localPort, "local-port", 12222, "Local forwarded TCP port")
	cmd.Flags().IntVar(&remotePort, "remote-port", 2222, "Remote spacepro-sshd port on headset")

	cli.AnnotateMutating(cmd, false)
	cli.AnnotateNoMCP(cmd)
	return cmd
}

// ReverseTunnelResult reports an ADB or outbound SSH reverse tunnel configuration.
type ReverseTunnelResult struct {
	DryRun     bool     `json:"dry_run,omitempty"`
	Mode       string   `json:"mode"` // adb | ssh
	Action     string   `json:"action"` // enable | remove | plan
	RemotePort int      `json:"remote_port"`
	LocalPort  int      `json:"local_port"`
	Target     string   `json:"target,omitempty"`
	Command    []string `json:"command"`
}

func newReverseTunnelCmd(app *cli.App) *cobra.Command {
	var (
		mode       string
		remotePort int
		localPort  int
		target     string
		remove     bool
	)
	cmd := &cobra.Command{
		Use:   "reverse-tunnel",
		Short: "Expose a host local service to the headset via `adb reverse` or outbound `ssh -R` tunnel",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if mode != "adb" && mode != "ssh" {
				return cli.ValidationError("INVALID_TUNNEL_MODE", fmt.Sprintf("Invalid --mode %q (expected 'adb' or 'ssh').", mode))
			}
			if remotePort < 1 || remotePort > 65535 || localPort < 1 || localPort > 65535 {
				return cli.ValidationError("INVALID_PORT", "Ports must be within 1..65535.")
			}

			if mode == "adb" {
				client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
				if err != nil {
					return err
				}
				devInfo := adb.ToDeviceInfo(dev, "")
				app.SetLastDevice(devInfo)

				specRemote := fmt.Sprintf("tcp:%d", remotePort)
				specLocal := fmt.Sprintf("tcp:%d", localPort)
				action := "enable"
				fullCmd := []string{"adb", "reverse", specRemote, specLocal}
				if remove {
					action = "remove"
					fullCmd = []string{"adb", "reverse", "--remove", specRemote}
				}
				res := ReverseTunnelResult{
					DryRun:     app.Options.DryRun,
					Mode:       "adb",
					Action:     action,
					RemotePort: remotePort,
					LocalPort:  localPort,
					Command:    fullCmd,
				}
				if !app.Options.DryRun {
					if remove {
						if err := client.ReverseRemove(ctx, specRemote); err != nil {
							return err
						}
					} else {
						if err := client.Reverse(ctx, specRemote, specLocal); err != nil {
							return err
						}
					}
				}
				return renderReverseTunnel(cmd, app, devInfo, res)
			}

			// Outbound SSH -R mode
			if strings.TrimSpace(target) == "" {
				return cli.ValidationError("MISSING_SSH_TARGET", "SSH reverse tunnel requires --target <user@host>.")
			}
			sshCmd := []string{
				"ssh", "-N",
				"-o", "ServerAliveInterval=30",
				"-o", "ExitOnForwardFailure=yes",
				"-R", fmt.Sprintf("%d:127.0.0.1:%d", remotePort, localPort),
				target,
			}
			res := ReverseTunnelResult{
				DryRun:     app.Options.DryRun,
				Mode:       "ssh",
				Action:     "enable",
				RemotePort: remotePort,
				LocalPort:  localPort,
				Target:     target,
				Command:    sshCmd,
			}
			if app.Options.DryRun || app.IsJSON() {
				res.Action = "plan"
				return renderReverseTunnel(cmd, app, nil, res)
			}
			if ir, ok := app.Runner.(cli.InteractiveRunner); ok {
				return ir.RunAttached(ctx, app.In, app.Out, app.ErrOut, sshCmd[0], sshCmd[1:]...)
			}
			_, err := app.Runner.Run(ctx, sshCmd[0], sshCmd[1:]...)
			return err
		},
	}

	cmd.Flags().StringVar(&mode, "mode", "adb", "Tunnel mode: adb | ssh")
	cmd.Flags().IntVar(&remotePort, "remote-port", 8080, "Port exposed on remote side (headset for adb mode, server for ssh mode)")
	cmd.Flags().IntVar(&localPort, "local-port", 8080, "Local host TCP port to forward")
	cmd.Flags().StringVar(&target, "target", "", "Remote SSH target (<user@host>) when --mode ssh")
	cmd.Flags().BoolVar(&remove, "remove", false, "Remove existing `adb reverse` mapping")

	cli.AnnotateMutating(cmd, false)
	return cmd
}

func renderReverseTunnel(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res ReverseTunnelResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		cli.PrintHeader(w, "Reverse Tunnel", color)
		cli.PrintKV(w, "Mode", res.Mode)
		cli.PrintKV(w, "Action", res.Action)
		cli.PrintKV(w, "Mapping", fmt.Sprintf("remote:%d -> local:%d", res.RemotePort, res.LocalPort))
		cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
	})
}
