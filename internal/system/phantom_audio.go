package system

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const phantomTargetLimit = "2147483647"

// PhantomFixResult is the structured payload for `spacepro system phantom-fix`.
type PhantomFixResult struct {
	DryRun                  bool     `json:"dry_run,omitempty"`
	StatusOnly              bool     `json:"status_only,omitempty"`
	Applied                 bool     `json:"applied"`
	MaxPhantomBefore        string   `json:"max_phantom_before"`
	MaxPhantomAfter         string   `json:"max_phantom_after,omitempty"`
	MonitorEnabledBefore    string   `json:"monitor_enabled_before"`
	MonitorEnabledAfter     string   `json:"monitor_enabled_after,omitempty"`
	PlannedCommands         []string `json:"planned_commands"`
}

func newPhantomFixCmd(app *cli.App) *cobra.Command {
	var statusOnly bool
	cmd := &cobra.Command{
		Use:   "phantom-fix",
		Short: "Disable Android 16 phantom process killer (max_phantom_processes=2147483647) so sshd/tailcat stay alive",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			beforeLimit, _ := client.Shell(ctx, "device_config get activity_manager max_phantom_processes 2>/dev/null || true")
			beforeMonitor, _ := client.Shell(ctx, "settings get global settings_enable_monitor_phantom_procs 2>/dev/null || true")

			planned := []string{
				"adb shell device_config set_sync_disabled_for_tests persistent",
				"adb shell device_config put activity_manager max_phantom_processes " + phantomTargetLimit,
				"adb shell settings put global settings_enable_monitor_phantom_procs false",
			}

			res := PhantomFixResult{
				DryRun:               app.Options.DryRun,
				StatusOnly:           statusOnly,
				MaxPhantomBefore:     strings.TrimSpace(beforeLimit),
				MonitorEnabledBefore: strings.TrimSpace(beforeMonitor),
				PlannedCommands:      planned,
			}

			if statusOnly || app.Options.DryRun {
				return renderPhantomFix(cmd, app, devInfo, res)
			}

			if err := app.RequireConfirm(
				"update Android 16 activity_manager max_phantom_processes=2147483647 and disable phantom monitor",
				"spacepro system phantom-fix --confirm",
			); err != nil {
				return err
			}

			if _, err := client.Shell(ctx, "device_config set_sync_disabled_for_tests persistent"); err != nil {
				return err
			}
			if _, err := client.Shell(ctx, "device_config put activity_manager max_phantom_processes "+phantomTargetLimit); err != nil {
				return err
			}
			if _, err := client.Shell(ctx, "settings put global settings_enable_monitor_phantom_procs false"); err != nil {
				return err
			}

			afterLimit, _ := client.Shell(ctx, "device_config get activity_manager max_phantom_processes 2>/dev/null || true")
			afterMonitor, _ := client.Shell(ctx, "settings get global settings_enable_monitor_phantom_procs 2>/dev/null || true")
			res.MaxPhantomAfter = strings.TrimSpace(afterLimit)
			res.MonitorEnabledAfter = strings.TrimSpace(afterMonitor)
			res.Applied = true

			return renderPhantomFix(cmd, app, devInfo, res)
		},
	}

	cmd.Flags().BoolVar(&statusOnly, "status", false, "Read current phantom process configuration without modifying it")
	cli.AnnotateMutating(cmd, true)
	return cmd
}

func renderPhantomFix(cmd *cobra.Command, app *cli.App, devInfo *cli.DeviceInfo, res PhantomFixResult) error {
	return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
		title := "Android 16 Phantom Process Fix"
		if res.DryRun {
			title += " (Dry Run)"
		} else if res.StatusOnly {
			title += " (Status Only)"
		}
		cli.PrintHeader(w, title, color)
		cli.PrintKV(w, "max_phantom (before)", emptyOrUnset(res.MaxPhantomBefore))
		cli.PrintKV(w, "monitor (before)", emptyOrUnset(res.MonitorEnabledBefore))
		if res.Applied {
			cli.PrintKV(w, "max_phantom (after)", emptyOrUnset(res.MaxPhantomAfter))
			cli.PrintKV(w, "monitor (after)", emptyOrUnset(res.MonitorEnabledAfter))
		} else {
			fmt.Fprintln(w, "Planned commands:")
			for _, c := range res.PlannedCommands {
				fmt.Fprintf(w, "  %s\n", c)
			}
		}
	})
}

// AudioFinding represents one audio routing or echo issue detected by `spacepro system audio-doctor`.
type AudioFinding struct {
	ID          string `json:"id"`
	Severity    string `json:"severity"` // ok | warn | fail
	Summary     string `json:"summary"`
	Remediation string `json:"remediation,omitempty"`
}

// AudioDoctorResult is the read-only diagnostic payload for `spacepro system audio-doctor`.
type AudioDoctorResult struct {
	StreamMusicMuted     bool           `json:"stream_music_muted"`
	StreamMusicDevices   string         `json:"stream_music_devices,omitempty"`
	USBAudioHijack       bool           `json:"usb_audio_hijack"`
	RemoteSubmixActive   bool           `json:"remote_submix_active"`
	PicoCastActive       bool           `json:"pico_cast_active"`
	EchoSplitRisk        bool           `json:"echo_split_risk"`
	Findings             []AudioFinding `json:"findings"`
	RawStreamMusicBlock  string         `json:"raw_stream_music_block,omitempty"`
}

func newAudioDoctorCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "audio-doctor",
		Short: "Diagnose stuck STREAM_MUSIC mute/routing, USB-C controller audio hijack, and headset mic echo splits",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			streamBlock, _ := client.Shell(ctx, `dumpsys audio 2>/dev/null | awk '/^- STREAM_MUSIC:/{s=1} s{print; if(/Volume Group:/){s=0}}' || true`)
			usbAudioOut, _ := client.Shell(ctx, `dumpsys audio 2>/dev/null | grep -iE 'usb_headset|usb_device|dualsense|wireless controller|remote_submix|AUDIO_DEVICE_OUT_USB' | head -n 20 || true`)
			castOut, _ := client.Shell(ctx, `dumpsys display 2>/dev/null | grep -i 'ScreenCastThread-display' || true`)

			res := AnalyzeAudioDump(streamBlock, usbAudioOut, castOut)

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Space Pro Audio Doctor", color)
				cli.PrintKV(w, "STREAM_MUSIC Muted", fmt.Sprintf("%t", res.StreamMusicMuted))
				cli.PrintKV(w, "Active Output Devices", emptyOrUnset(res.StreamMusicDevices))
				cli.PrintKV(w, "USB-C Audio Hijack", fmt.Sprintf("%t", res.USBAudioHijack))
				cli.PrintKV(w, "Echo-Split Risk", fmt.Sprintf("%t", res.EchoSplitRisk))
				rows := make([][]string, 0, len(res.Findings))
				for _, f := range res.Findings {
					rows = append(rows, []string{cli.Badge(f.Severity, color), f.ID, f.Summary})
				}
				cli.PrintTable(w, []string{"STATUS", "CHECK", "DIAGNOSIS"}, rows)
				for _, f := range res.Findings {
					if f.Remediation != "" && f.Severity != "ok" {
						cli.PrintHint(w, fmt.Sprintf("[%s] %s", f.ID, f.Remediation), color)
					}
				}
			})
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// AnalyzeAudioDump evaluates dumpsys audio/display slices for stuck STREAM_MUSIC, USB-C hijack, and echo splits.
func AnalyzeAudioDump(streamBlock, usbAudioOut, castOut string) AudioDoctorResult {
	res := AudioDoctorResult{
		RawStreamMusicBlock: strings.TrimSpace(streamBlock),
		Findings:            []AudioFinding{},
	}

	lowStream := strings.ToLower(streamBlock)
	lowUSB := strings.ToLower(usbAudioOut)
	res.StreamMusicMuted = strings.Contains(lowStream, "muted: true") || strings.Contains(lowStream, "mute count: 1")
	res.RemoteSubmixActive = strings.Contains(lowStream, "remote_submix") || strings.Contains(lowUSB, "remote_submix")
	res.USBAudioHijack = strings.Contains(lowStream, "usb_headset") || strings.Contains(lowStream, "usb_device") ||
		strings.Contains(lowUSB, "dualsense") || strings.Contains(lowUSB, "wireless controller")
	res.PicoCastActive = strings.TrimSpace(castOut) != ""

	for _, line := range strings.Split(streamBlock, "\n") {
		if strings.Contains(line, "Devices:") {
			res.StreamMusicDevices = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "Devices:"))
			break
		}
	}

	// Finding 1: Stuck STREAM_MUSIC mute / scrcpy audio steal
	if res.StreamMusicMuted || res.RemoteSubmixActive {
		res.Findings = append(res.Findings, AudioFinding{
			ID:          "stream_music_route",
			Severity:    "fail",
			Summary:     fmt.Sprintf("STREAM_MUSIC audio disrupted (muted=%t, remote_submix=%t) — likely caused by scrcpy without --no-audio.", res.StreamMusicMuted, res.RemoteSubmixActive),
			Remediation: "Always invoke `scrcpy --no-audio` (via `spacepro cast camera`). Toggle media volume or reconnect speaker routing on headset to recover STREAM_MUSIC.",
		})
	} else {
		res.Findings = append(res.Findings, AudioFinding{
			ID:       "stream_music_route",
			Severity: "ok",
			Summary:  fmt.Sprintf("STREAM_MUSIC unmuted and clean (devices: %s)", emptyOrUnset(res.StreamMusicDevices)),
		})
	}

	// Finding 2: USB-C Controller (DualSense) Audio Hijack
	if res.USBAudioHijack {
		res.Findings = append(res.Findings, AudioFinding{
			ID:          "usbc_controller_hijack",
			Severity:    "warn",
			Summary:     "USB-C audio sink detected (e.g. DualSense USB-C OTG controller hijacking headset speaker output).",
			Remediation: "Switch active media output back to headset speakers or disable USB audio routing in Developer Options while using USB-C controllers.",
		})
	} else {
		res.Findings = append(res.Findings, AudioFinding{
			ID:       "usbc_controller_hijack",
			Severity: "ok",
			Summary:  "No USB-C controller audio hijack detected",
		})
	}

	// Finding 3: Headset Mic / OBS FLV Meeting Echo Split
	if res.PicoCastActive && !res.StreamMusicMuted {
		res.EchoSplitRisk = true
		res.Findings = append(res.Findings, AudioFinding{
			ID:          "meeting_echo_split",
			Severity:    "warn",
			Summary:     "PICO Cast (ScreenCastThread-display) is active alongside live headset speaker audio — risk of meeting echo feedback.",
			Remediation: "Mute the OBS HTTP-FLV media source and uncheck 'Share Audio' in Feishu/Zoom when screen-sharing the OBS projector; keep voice on a single physical microphone.",
		})
	} else {
		res.Findings = append(res.Findings, AudioFinding{
			ID:       "meeting_echo_split",
			Severity: "ok",
			Summary:  "No active casting echo-split conflict detected",
		})
	}

	return res
}

func emptyOrUnset(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(unset)"
	}
	return strings.TrimSpace(s)
}
