package wireless

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// BootstrapStep reports the status of one step in `spacepro wireless bootstrap`.
type BootstrapStep struct {
	Name   string `json:"name"`
	Status string `json:"status"` // ok | planned | skipped | warn
	Detail string `json:"detail"`
}

// BootstrapResult is the structured payload for `spacepro wireless bootstrap`.
type BootstrapResult struct {
	DryRun          bool            `json:"dry_run"`
	LANIP           string          `json:"lan_ip,omitempty"`
	WiFiBand        string          `json:"wifi_band,omitempty"`
	FrequencyMHz    int             `json:"frequency_mhz,omitempty"`
	LinkSpeedMbps   int             `json:"link_speed_mbps,omitempty"`
	Warnings        []string        `json:"warnings,omitempty"`
	WirelessTarget  string          `json:"wireless_target,omitempty"`
	SSHPort         int             `json:"ssh_port"`
	TailcatAddr     string          `json:"tailcat_addr,omitempty"`
	FlClashSyncedTo string          `json:"flclash_synced_to,omitempty"` // Legacy location field, reports a staged file only.
	FlClashState    string          `json:"flclash_state,omitempty"`
	Steps           []BootstrapStep `json:"steps"`
	NextCommands    []string        `json:"next_commands,omitempty"`
}

func newBootstrapCmd(app *cli.App) *cobra.Command {
	var (
		tcpPort        int
		sshPort        int
		skipTCPIP      bool
		skipTailcat    bool
		flclashProfile string
		saveTailcat    string
		sshdBin        string
		tailcatBin     string
		authorizedKeys string
	)

	cmd := &cobra.Command{
		Use:   "bootstrap",
		Short: "3-second USB bootstrap: adb tcpip 5555 + spacepro-sshd (:2222) + tailcat + pico-cli Wi-Fi",
		Long:  "Turns a brief USB-C connection into persistent untethered Wi-Fi control on locked retail PICO Space Pro firmware without root.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if tcpPort < 1024 || tcpPort > 65535 {
				return cli.ValidationError("INVALID_PORT", fmt.Sprintf("Invalid --port %d (must be 1024..65535).", tcpPort))
			}
			if sshPort < 1024 || sshPort > 65535 {
				return cli.ValidationError("INVALID_SSH_PORT", fmt.Sprintf("Invalid --ssh-port %d (must be 1024..65535).", sshPort))
			}
			if flclashProfile != "" {
				if err := validateFlClashProfile(flclashProfile); err != nil {
					return err
				}
			}

			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}

			ws, err := client.WiFiStatus(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, ws.IPv4)
			app.SetLastDevice(devInfo)

			if ws.IPv4 == "" {
				return cli.OfflineError("WIFI_NO_IPV4", "Headset wlan0 has no IPv4 address.").
					WithRemediation("Connect PICO Space Pro to a 5GHz or 6GHz Wi-Fi network first.").
					WithNextCommands("spacepro doctor")
			}

			res := BootstrapResult{
				DryRun:         app.Options.DryRun,
				LANIP:          ws.IPv4,
				WiFiBand:       ws.Band,
				FrequencyMHz:   ws.FrequencyMHz,
				LinkSpeedMbps:  ws.LinkSpeedMbps,
				WirelessTarget: fmt.Sprintf("%s:%d", ws.IPv4, tcpPort),
				SSHPort:        sshPort,
				Steps:          []BootstrapStep{},
			}

			if ws.Band == "2.4GHz" {
				res.Warnings = append(res.Warnings, fmt.Sprintf(
					"Headset is on 2.4GHz Wi-Fi (%d MHz, %d Mbps). Switch to 5GHz or 6GHz before wireless 4K FLV casting or PICO Connect streaming.",
					ws.FrequencyMHz, ws.LinkSpeedMbps,
				))
			}

			// Dry-run path: plan every step cleanly without touching device state.
			if app.Options.DryRun {
				if skipTCPIP || dev.Transport == "wifi" {
					res.Steps = append(res.Steps, BootstrapStep{Name: "adb_tcpip", Status: "skipped", Detail: "Skipped (already TCP or --skip-tcpip)"})
				} else {
					res.Steps = append(res.Steps, BootstrapStep{Name: "adb_tcpip", Status: "planned", Detail: fmt.Sprintf("adb tcpip %d && adb connect %s", tcpPort, res.WirelessTarget)})
				}
				res.Steps = append(res.Steps, BootstrapStep{
					Name:   "deploy_sshd",
					Status: "planned",
					Detail: fmt.Sprintf("Push spacepro-sshd-arm64 -> %s, deploy authorized_keys, start on 0.0.0.0:%d, adb forward tcp:%d tcp:%d", remoteSSHDBin, sshPort, sshPort, sshPort),
				})
				if skipTailcat {
					res.Steps = append(res.Steps, BootstrapStep{Name: "deploy_tailcat", Status: "skipped", Detail: "Skipped via --skip-tailcat"})
				} else {
					res.Steps = append(res.Steps, BootstrapStep{Name: "deploy_tailcat", Status: "planned", Detail: fmt.Sprintf("Push tailcat-linux-arm64 -> %s and serve ssh,files,%d", remoteTailcatBin, sshPort)})
				}
				res.Steps = append(res.Steps, BootstrapStep{Name: "pico_cli_connect", Status: "planned", Detail: fmt.Sprintf("pico-cli device connect %s", res.WirelessTarget)})
				if flclashProfile != "" {
					res.FlClashState = "planned_shared_staging"
					res.Steps = append(res.Steps, BootstrapStep{Name: "flclash_profile_sync", Status: "planned", Detail: "Stage the supplied sanitized file in shared Downloads for manual import"})
				} else {
					res.Steps = append(res.Steps, BootstrapStep{Name: "flclash_profile_sync", Status: "skipped", Detail: "No --flclash-profile supplied"})
				}
				res.NextCommands = []string{
					"spacepro wireless bootstrap --confirm",
					"spacepro wireless status",
				}
				return renderBootstrap(cmd, app, devInfo, res)
			}

			// Step 1: adb tcpip & wireless connect
			activeClient := client
			if skipTCPIP || dev.Transport == "wifi" {
				res.Steps = append(res.Steps, BootstrapStep{Name: "adb_tcpip", Status: "skipped", Detail: "Already on wireless transport or --skip-tcpip set"})
			} else {
				if err := client.TCPIP(ctx, tcpPort); err != nil {
					return err
				}
				if out, cerr := client.Connect(ctx, res.WirelessTarget); cerr == nil {
					activeClient = client.WithSerial(res.WirelessTarget)
					res.Steps = append(res.Steps, BootstrapStep{Name: "adb_tcpip", Status: "ok", Detail: fmt.Sprintf("Enabled tcpip:%d and connected (%s)", tcpPort, out)})
				} else {
					res.Steps = append(res.Steps, BootstrapStep{Name: "adb_tcpip", Status: "warn", Detail: fmt.Sprintf("Enabled tcpip:%d; adb connect returned warning (%v) — continuing on existing transport", tcpPort, cerr)})
				}
			}

			// Step 2: Deploy & start spacepro-sshd (:2222)
			localSSHD, cleanupSSHD, sshdSrc, err := ensureSSHDBinary(ctx, app.Runner, sshdBin)
			if err != nil {
				return err
			}
			defer cleanupSSHD()

			authPath, keyCount, cleanupKeys, err := collectAuthorizedKeys(authorizedKeys)
			if err != nil {
				return err
			}
			defer cleanupKeys()

			if _, err := activeClient.Shell(ctx, fmt.Sprintf("mkdir -p '%s' && chmod 700 '%s'", remoteSSHDir, remoteSSHDir)); err != nil {
				return err
			}
			if err := activeClient.Push(ctx, localSSHD, remoteSSHDBin); err != nil {
				return err
			}
			if err := activeClient.Push(ctx, authPath, remoteSSHDir+"/authorized_keys"); err != nil {
				return err
			}
			startSSHD := fmt.Sprintf(
				`chmod 755 '%s' && chmod 600 '%s/authorized_keys'; `+
					`SETSID_BIN=''; command -v setsid >/dev/null 2>&1 && SETSID_BIN='setsid'; `+
					`if [ -f '%s/sshd.pid' ]; then old=$(cat '%s/sshd.pid' 2>/dev/null || true); [ -n "$old" ] && kill "$old" >/dev/null 2>&1 || true; rm -f '%s/sshd.pid'; fi; `+
					`nohup $SETSID_BIN '%s' -listen 0.0.0.0:%d -host-key '%s/ssh_host_ed25519_key' -authorized-keys '%s/authorized_keys' </dev/null >'%s/sshd.log' 2>&1 & echo $! > '%s/sshd.pid'`,
				remoteSSHDBin, remoteSSHDir,
				remoteSSHDir, remoteSSHDir, remoteSSHDir,
				remoteSSHDBin, sshPort, remoteSSHDir, remoteSSHDir, remoteSSHDir, remoteSSHDir,
			)
			if _, err := activeClient.Shell(ctx, startSSHD); err != nil {
				return err
			}
			_ = activeClient.Forward(ctx, fmt.Sprintf("tcp:%d", sshPort), fmt.Sprintf("tcp:%d", sshPort))
			res.Steps = append(res.Steps, BootstrapStep{
				Name:   "deploy_sshd",
				Status: "ok",
				Detail: fmt.Sprintf("Started spacepro-sshd (%s) on 0.0.0.0:%d with %d authorized key(s)", sshdSrc, sshPort, keyCount),
			})

			// Step 3: Deploy & start rootless tailcat
			if skipTailcat {
				res.Steps = append(res.Steps, BootstrapStep{Name: "deploy_tailcat", Status: "skipped", Detail: "Skipped via --skip-tailcat"})
			} else if tcBin, ok := findLocalBinary(tailcatBin, filepath.Join("bin", "tailcat-linux-arm64")); ok {
				if err := activeClient.Push(ctx, tcBin, remoteTailcatBin); err != nil {
					return err
				}
				startTailcat := fmt.Sprintf(
					`chmod 755 '%s'; `+
						`if [ ! -f '%s/tailcat.private.json' ]; then '%s' genkey --key='%s/tailcat.private.json' >/dev/null 2>&1 || true; fi; `+
						`if [ -f '%s/tailcat.pid' ]; then old=$(cat '%s/tailcat.pid' 2>/dev/null || true); [ -n "$old" ] && kill "$old" >/dev/null 2>&1 || true; rm -f '%s/tailcat.pid'; fi; `+
						`HOME='%s' XDG_CONFIG_HOME='%s' TAILCAT_ADDR_FILE='%s/tailcat.addr' nohup '%s' serve --key='%s/tailcat.private.json' --ssh-authorized-keys '%s/authorized_keys' --files /data/local/tmp:ro ssh,files,%d </dev/null >'%s/tailcat.log' 2>&1 & echo $! > '%s/tailcat.pid'`,
					remoteTailcatBin,
					remoteSSHDir, remoteTailcatBin, remoteSSHDir,
					remoteSSHDir, remoteSSHDir, remoteSSHDir,
					remoteSSHDir, remoteSSHDir, remoteSSHDir, remoteTailcatBin, remoteSSHDir, remoteSSHDir, sshPort, remoteSSHDir, remoteSSHDir,
				)
				if _, err := activeClient.Shell(ctx, startTailcat); err != nil {
					return err
				}
				tcAddr, _ := activeClient.Shell(ctx, fmt.Sprintf("cat '%s/tailcat.addr' 2>/dev/null || true", remoteSSHDir))
				res.TailcatAddr = strings.TrimSpace(tcAddr)
				if res.TailcatAddr != "" && saveTailcat != "" {
					_ = savePeerAddr(saveTailcat, res.TailcatAddr)
				}
				res.Steps = append(res.Steps, BootstrapStep{
					Name:   "deploy_tailcat",
					Status: "ok",
					Detail: fmt.Sprintf("Started rootless tailcat serving ssh,files,%d", sshPort),
				})
			} else {
				res.Steps = append(res.Steps, BootstrapStep{
					Name:   "deploy_tailcat",
					Status: "warn",
					Detail: "bin/tailcat-linux-arm64 not found (build with `make build-tailcat` or pass --tailcat-bin)",
				})
			}

			// Step 4: pico-cli wireless target connect
			if _, err := app.Runner.LookPath("pico-cli"); err == nil {
				if _, cerr := app.Runner.Run(ctx, "pico-cli", "device", "connect", res.WirelessTarget); cerr == nil {
					res.Steps = append(res.Steps, BootstrapStep{Name: "pico_cli_connect", Status: "ok", Detail: fmt.Sprintf("pico-cli connected %s", res.WirelessTarget)})
				} else {
					res.Steps = append(res.Steps, BootstrapStep{Name: "pico_cli_connect", Status: "warn", Detail: "pico-cli device connect returned non-zero (check `pico-cli device list`)"})
				}
			} else {
				res.Steps = append(res.Steps, BootstrapStep{Name: "pico_cli_connect", Status: "skipped", Detail: "pico-cli not installed"})
			}

			// Step 5 keeps the legacy shared-picker staging location for existing callers.
			if flclashProfile != "" {
				remoteSync := "/sdcard/Download/FlClash-Sync/" + filepath.Base(flclashProfile)
				if _, err := activeClient.Shell(ctx, "mkdir -p '/sdcard/Download/FlClash-Sync'"); err != nil {
					return err
				}
				if err := activeClient.Push(ctx, flclashProfile, remoteSync); err != nil {
					return err
				}
				res.FlClashSyncedTo = remoteSync
				res.FlClashState = "staged_in_shared_downloads"
				res.Steps = append(res.Steps, BootstrapStep{Name: "flclash_profile_sync", Status: "ok", Detail: "Staged a sanitized file in shared Downloads; import and activation require separate verification"})
			} else {
				res.Steps = append(res.Steps, BootstrapStep{Name: "flclash_profile_sync", Status: "skipped", Detail: "No --flclash-profile supplied"})
			}

			res.NextCommands = []string{
				"spacepro wireless status",
				fmt.Sprintf("spacepro wireless ssh --port %d", sshPort),
				"spacepro wireless tls-enable",
			}
			return renderBootstrap(cmd, app, devInfo, res)
		},
	}

	cmd.Flags().IntVar(&tcpPort, "port", 5555, "Wireless ADB TCP port")
	cmd.Flags().IntVar(&sshPort, "ssh-port", 2222, "Rootless spacepro-sshd listen port")
	cmd.Flags().BoolVar(&skipTCPIP, "skip-tcpip", false, "Skip `adb tcpip` and keep current transport")
	cmd.Flags().BoolVar(&skipTailcat, "skip-tailcat", false, "Skip deploying rootless tailcat")
	cmd.Flags().StringVar(&flclashProfile, "flclash-profile", "", "Legacy: stage a sanitized YAML in shared Downloads for manual import. For private delivery use wireless flclash stage")
	cmd.Flags().StringVar(&saveTailcat, "save-tailcat-peer", "", "Save discovered tailcat peer address to a local file")
	cmd.Flags().StringVar(&sshdBin, "sshd-bin", "", "Path to prebuilt linux/arm64 spacepro-sshd binary")
	cmd.Flags().StringVar(&tailcatBin, "tailcat-bin", "", "Path to prebuilt linux/arm64 tailcat binary")
	cmd.Flags().StringVar(&authorizedKeys, "authorized-keys", "", "Path to OpenSSH authorized_keys file (default: ~/.ssh/*.pub)")

	cli.AnnotateMutating(cmd, false)
	return cmd
}

func savePeerAddr(path, addr string) error {
	if err := mkdirAllForFile(path); err != nil {
		return err
	}
	return writeFile600(path, []byte(strings.TrimSpace(addr)+"\n"))
}

func renderBootstrap(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res BootstrapResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		title := "Wireless Bootstrap Complete"
		if res.DryRun {
			title = "Wireless Bootstrap Plan (Dry Run)"
		}
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "LAN IPv4", app.Redact(res.LANIP))
		cli.PrintKV(w, "Wi-Fi Band", fmt.Sprintf("%s (%d MHz, %d Mbps)", res.WiFiBand, res.FrequencyMHz, res.LinkSpeedMbps))
		cli.PrintKV(w, "Wireless ADB Target", app.Redact(res.WirelessTarget))
		cli.PrintKV(w, "Rootless SSH Port", fmt.Sprintf(":%d", res.SSHPort))
		if res.TailcatAddr != "" {
			cli.PrintKV(w, "Tailcat Peer", app.Redact(res.TailcatAddr))
		}
		for _, warn := range res.Warnings {
			cli.PrintWarning(w, app.Redact(warn), color)
		}
		rows := make([][]string, 0, len(res.Steps))
		for _, st := range res.Steps {
			rows = append(rows, []string{cli.Badge(st.Status, color), st.Name, app.Redact(st.Detail)})
		}
		cli.PrintTable(w, []string{"STATUS", "STEP", "DETAIL"}, rows)
	})
}
