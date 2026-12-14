package mac

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const (
	psCheckTailBytes          int64   = 4 << 20 // 4 MiB bounded tail per rotated log file
	psIdleSpamThresholdBytesS float64 = 1.0 * 1e6 // 1.0 MB/s while idle (known loop hits ~9 MB/s)
	psIdleSpamBurstBytes      int64   = 50 * 1e6  // 50 MB accumulated in <= 60s while idle
)

// PSServerCheckItem is one evaluated pitfall check in `spacepro mac ps-server-check`.
type PSServerCheckItem struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Status      string   `json:"status"` // ok | warn | fail | info
	Summary     string   `json:"summary"`
	Details     []string `json:"details,omitempty"`
	Remediation string   `json:"remediation,omitempty"`
}

// VideoToolboxDeadlockInfo summarizes VideoToolboxEncoder stall/deadlock signatures in ps_server logs.
type VideoToolboxDeadlockInfo struct {
	LogDir             string   `json:"log_dir,omitempty"`
	LogsScanned        int      `json:"logs_scanned"`
	DeadlockDetected   bool     `json:"deadlock_detected"`
	ProactiveDropCount int      `json:"proactive_drop_count"`
	EncoderDropStalls  int      `json:"encoder_drop_stalls"`
	SampleLines        []string `json:"sample_lines,omitempty"`
}

// PhantomDisplayInfo summarizes HPD-stuck-high phantom `PICO Display` detection.
type PhantomDisplayInfo struct {
	ProfilerAvailable      bool     `json:"profiler_available"`
	ActiveDPSession        bool     `json:"active_dp_session"`
	VirtualStreamingCount  int      `json:"virtual_streaming_count"`
	PhantomDisplays        []string `json:"phantom_displays,omitempty"`
	PhantomDisplayDetected bool     `json:"phantom_display_detected"`
}

// USB2DowngradeInfo summarizes USB 2.0 480Mbps enumeration downgrade detection.
type USB2DowngradeInfo struct {
	Source                string      `json:"source,omitempty"`
	PICODevices           []USBDevice `json:"pico_devices,omitempty"`
	USB2DowngradeDetected bool        `json:"usb2_downgrade_detected"`
}

// PSLogSpamInfo summarizes idle ps_server high-rate disk logging (~9 MB/s loop).
type PSLogSpamInfo struct {
	LogDir                string       `json:"log_dir,omitempty"`
	TotalLogBytes         int64        `json:"total_log_bytes"`
	ActiveDesktopEncoders int          `json:"active_desktop_encoders"`
	EstimatedBytesPerSec  *float64     `json:"estimated_bytes_per_sec,omitempty"`
	SampledGrowth         *psLogGrowth `json:"sampled_growth,omitempty"`
	LogSpamDetected       bool         `json:"log_spam_detected"`
}

// ConnectVersionCheckInfo summarizes PICO Connect version vs macOS 20.6.7 (4) jitter hotfix.
type ConnectVersionCheckInfo struct {
	Found                bool   `json:"found"`
	Path                 string `json:"path,omitempty"`
	ShortVersion         string `json:"short_version,omitempty"`
	BundleVersion        string `json:"bundle_version,omitempty"`
	StreamingVersion     string `json:"streaming_service_version,omitempty"`
	MinimumRecommended   string `json:"minimum_recommended"`
	StaleVersionDetected bool   `json:"stale_version_detected"`
}

// PSServerCheckReport is the structured JSON payload of `spacepro mac ps-server-check`.
type PSServerCheckReport struct {
	DryRun         bool                     `json:"dry_run,omitempty"`
	Platform       string                   `json:"platform"`
	ReadOnly       bool                     `json:"read_only"`
	Status         string                   `json:"status"` // ok | warn | fail | unavailable | dry_run
	Deadlock       VideoToolboxDeadlockInfo `json:"videotoolbox_deadlock"`
	PhantomDisplay PhantomDisplayInfo       `json:"phantom_display"`
	USB            USB2DowngradeInfo        `json:"usb_speed"`
	LogSpam        PSLogSpamInfo            `json:"log_spam"`
	Version        ConnectVersionCheckInfo  `json:"pico_connect_version"`
	Checks         []PSServerCheckItem      `json:"checks"`
}

func newPSServerCheckCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		logDir    string
		sampleDur time.Duration
	)

	cmd := &cobra.Command{
		Use:   "ps-server-check",
		Short: "Detect top macOS PICO Connect / ps_server pitfalls: VideoToolboxEncoder deadlock, phantom PICO Display, USB 2.0 480Mbps downgrade, idle log spam, and stale version",
		Long: "Read-only macOS diagnostic automating detection of the top four PICO Connect / ps_server issues:\n" +
			"  1. VideoToolboxEncoder permanent deadlock (`proactive_drop` / repeated encoder drop stalls in ps_server logs).\n" +
			"  2. Phantom `PICO Display` left behind by HPD-stuck-high after exiting DP mode (via SPDisplaysDataType).\n" +
			"  3. USB 2.0 480Mbps downgrade caused by plugging USB-C before launching PICO Connect (or using USB-2.0 cable).\n" +
			"  4. Idle ps_server high-rate log spam (~9 MB/s) & stale PICO Connect version (< 20.6.7 (4) post-sleep jitter).",
		Example: "  spacepro mac ps-server-check --json\n" +
			"  spacepro mac ps-server-check --sample-log-writes 3s --json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("sample-log-writes") && (sampleDur < time.Second || sampleDur > 30*time.Second) {
				return cli.ValidationError("LOG_SAMPLE_DURATION", "Use a duration from 1s to 30s for --sample-log-writes.")
			}

			resolvedLogDir := strings.TrimSpace(logDir)
			if resolvedLogDir == "" && hooks.homeDir() != "" {
				resolvedLogDir = psServerLogDir(hooks.homeDir())
			}

			if app.Options.DryRun {
				plan := PSServerCheckReport{
					DryRun:   true,
					Platform: hooks.goos(),
					ReadOnly: true,
					Status:   "dry_run",
					Deadlock: VideoToolboxDeadlockInfo{LogDir: resolvedLogDir},
					LogSpam:  PSLogSpamInfo{LogDir: resolvedLogDir},
					Version:  ConnectVersionCheckInfo{MinimumRecommended: "20.6.7 (4)"},
					Checks: []PSServerCheckItem{
						{ID: "videotoolbox_deadlock", Title: "VideoToolboxEncoder deadlock", Status: "info", Summary: "Would scan bounded tails of ps_server*.log for proactive_drop / encoder stall signatures."},
						{ID: "phantom_pico_display", Title: "Phantom PICO Display (HPD stuck high)", Status: "info", Summary: "Would inspect system_profiler SPDisplaysDataType for non-virtual PICO Display with no active DP session."},
						{ID: "usb2_480mbps_downgrade", Title: "USB 2.0 480Mbps downgrade", Status: "info", Summary: "Would inspect SPUSBDataType / ioreg IOUSB for PICO VID 0x2d40 link speed."},
						{ID: "ps_server_log_spam", Title: "ps_server idle log spam (~9 MB/s)", Status: "info", Summary: "Would inspect ps_server log growth/density when desktop encoders are idle."},
						{ID: "pico_connect_version", Title: "PICO Connect version (>= 20.6.7 (4))", Status: "info", Summary: "Would inspect PICO Connect CFBundleShortVersionString and CFBundleVersion."},
					},
				}
				return app.WriteResult(cmd, nil, plan, renderPSServerCheckHuman(app, plan))
			}

			if hooks.goos() != "darwin" {
				unavail := PSServerCheckReport{
					Platform: hooks.goos(),
					ReadOnly: true,
					Status:   "unavailable",
					Version:  ConnectVersionCheckInfo{MinimumRecommended: "20.6.7 (4)"},
					Checks: []PSServerCheckItem{
						{
							ID:          "platform",
							Title:       "macOS host required",
							Status:      "info",
							Summary:     fmt.Sprintf("Current host platform is %q; ps-server-check inspects macOS PICO Connect / ps_server.", hooks.goos()),
							Remediation: "Run `spacepro mac ps-server-check` on the macOS host running PICO Connect.",
						},
					},
				}
				return app.WriteResult(cmd, nil, unavail, renderPSServerCheckHuman(app, unavail))
			}

			ctx, cancel := context.WithTimeout(cmd.Context(), 20*time.Second+sampleDur)
			defer cancel()

			report := RunPSServerCheck(ctx, app, hooks, resolvedLogDir, sampleDur)
			return app.WriteResult(cmd, nil, report, renderPSServerCheckHuman(app, report))
		},
	}

	cmd.Flags().StringVar(&logDir, "log-dir", "", "Override ps_server log directory (default: ~/Library/Application Support/PICO Streaming Service/swan)")
	cmd.Flags().DurationVar(&sampleDur, "sample-log-writes", 0, "Optional live sampling duration (1s..30s) for ps_server log byte growth rate")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// RunPSServerCheck executes all four macOS PICO Connect / ps_server pitfall checks read-only.
func RunPSServerCheck(ctx context.Context, app *cli.App, hooks Hooks, logDir string, sampleDur time.Duration) PSServerCheckReport {
	report := PSServerCheckReport{
		Platform: hooks.goos(),
		ReadOnly: true,
		Status:   "ok",
		Version:  ConnectVersionCheckInfo{MinimumRecommended: "20.6.7 (4)"},
	}

	// 1. Scan ps_server logs for VideoToolboxEncoder deadlock + log density + active DP/encoder clues.
	logScan := scanPSServerLogs(logDir, hooks)
	report.Deadlock = logScan.deadlock
	report.LogSpam = logScan.logSpam

	if logScan.deadlock.DeadlockDetected {
		report.Checks = append(report.Checks, PSServerCheckItem{
			ID:      "videotoolbox_deadlock",
			Title:   "VideoToolboxEncoder deadlock",
			Status:  "fail",
			Summary: fmt.Sprintf("Detected VideoToolboxEncoder deadlock signatures in ps_server logs (proactive_drop=%d, stall_lines=%d).", logScan.deadlock.ProactiveDropCount, logScan.deadlock.EncoderDropStalls),
			Details: logScan.deadlock.SampleLines,
			Remediation: "Disconnect and reconnect PICO Connect to recreate the VideoToolboxEncoder instance. " +
				"Root cause: ps_server 2.5.6.7 drops nullptr frames in SessionCallback without incrementing completed_seq, causing permanent proactive_drop freeze while input keeps working.",
		})
	} else if logScan.deadlock.LogsScanned == 0 {
		report.Checks = append(report.Checks, PSServerCheckItem{
			ID:      "videotoolbox_deadlock",
			Title:   "VideoToolboxEncoder deadlock",
			Status:  "info",
			Summary: "No ps_server.log files found to scan for VideoToolboxEncoder deadlock signatures.",
		})
	} else {
		report.Checks = append(report.Checks, PSServerCheckItem{
			ID:      "videotoolbox_deadlock",
			Title:   "VideoToolboxEncoder deadlock",
			Status:  "ok",
			Summary: fmt.Sprintf("Scanned %d ps_server log file(s); no proactive_drop or VideoToolboxEncoder deadlock signatures found.", logScan.deadlock.LogsScanned),
		})
	}

	// 2. Phantom PICO Display check (HPD-stuck-high after exiting DP mode).
	report.PhantomDisplay = checkPhantomPICODisplay(ctx, app, logScan.activeDPSession)
	if report.PhantomDisplay.PhantomDisplayDetected {
		report.Checks = append(report.Checks, PSServerCheckItem{
			ID:      "phantom_pico_display",
			Title:   "Phantom PICO Display (HPD stuck high)",
			Status:  "fail",
			Summary: fmt.Sprintf("Detected phantom non-virtual PICO Display (%s) while no active DP session is running.", strings.Join(report.PhantomDisplay.PhantomDisplays, ", ")),
			Details: report.PhantomDisplay.PhantomDisplays,
			Remediation: "Physically unplug and replug the USB-C cable to force USB-C DP Alt Mode HPD drop (headset powered off LT7911 bridge with HPD stuck high). " +
				"Reboot headset or restart PICO Connect if DP/USB streaming remains broken.",
		})
	} else if !report.PhantomDisplay.ProfilerAvailable {
		report.Checks = append(report.Checks, PSServerCheckItem{
			ID:      "phantom_pico_display",
			Title:   "Phantom PICO Display (HPD stuck high)",
			Status:  "info",
			Summary: "system_profiler SPDisplaysDataType unavailable; skipped phantom PICO Display check.",
		})
	} else {
		report.Checks = append(report.Checks, PSServerCheckItem{
			ID:      "phantom_pico_display",
			Title:   "Phantom PICO Display (HPD stuck high)",
			Status:  "ok",
			Summary: fmt.Sprintf("No phantom physical PICO Display detected (virtual PICO Streaming Displays=%d, active_dp=%t).", report.PhantomDisplay.VirtualStreamingCount, report.PhantomDisplay.ActiveDPSession),
		})
	}

	// 3. USB 2.0 480Mbps downgrade check (reusing internal/mac collectUSB).
	usbCol := collectUSB(ctx, app)
	report.USB = USB2DowngradeInfo{
		Source:      usbCol.Source,
		PICODevices: usbCol.PICODevices,
	}
	var usb2Details []string
	for _, d := range usbCol.PICODevices {
		if d.SpeedTier == "high480" || d.SpeedTier == "full12" || d.SpeedTier == "low" {
			report.USB.USB2DowngradeDetected = true
			usb2Details = append(usb2Details, fmt.Sprintf("%s (VID=%s PID=%s) negotiated at %s (%s)", d.Name, d.VIDHex, d.PIDHex, d.SpeedLabel, d.SpeedTier))
		}
	}
	if report.USB.USB2DowngradeDetected {
		report.Checks = append(report.Checks, PSServerCheckItem{
			ID:      "usb2_480mbps_downgrade",
			Title:   "USB 2.0 480Mbps downgrade",
			Status:  "fail",
			Summary: fmt.Sprintf("PICO headset enumerated at USB 2.0/low speed (%s) instead of USB 3.x (5/10 Gb/s).", strings.Join(usb2Details, "; ")),
			Details: usb2Details,
			Remediation: "Unplug the USB-C cable, launch PICO Connect FIRST, then replug a full-feature USB 3.x / Thunderbolt 4+ cable. " +
				"Plugging the cable before launching PICO Connect (or using the in-box 60W USB-2.0-only charging cable) downgrades the link to 480 Mb/s.",
		})
	} else if len(usbCol.PICODevices) == 0 {
		report.Checks = append(report.Checks, PSServerCheckItem{
			ID:      "usb2_480mbps_downgrade",
			Title:   "USB 2.0 480Mbps downgrade",
			Status:  "info",
			Summary: "No PICO USB device (VID 0x2d40) currently enumerated on this Mac.",
		})
	} else {
		var speeds []string
		for _, d := range usbCol.PICODevices {
			speeds = append(speeds, fmt.Sprintf("%s (%s)", d.Name, d.SpeedLabel))
		}
		report.Checks = append(report.Checks, PSServerCheckItem{
			ID:      "usb2_480mbps_downgrade",
			Title:   "USB 2.0 480Mbps downgrade",
			Status:  "ok",
			Summary: "PICO USB link negotiated at SuperSpeed: " + strings.Join(speeds, ", "),
		})
	}

	// 4a. ps_server idle high-rate log spam (~9 MB/s).
	if sampleDur > 0 && logDir != "" {
		growth := samplePSLogGrowthInDir(ctx, hooks, logDir, sampleDur)
		report.LogSpam.SampledGrowth = growth
		if growth != nil && growth.Rate != nil && report.LogSpam.ActiveDesktopEncoders == 0 && *growth.Rate >= psIdleSpamThresholdBytesS {
			report.LogSpam.LogSpamDetected = true
		}
	}
	if report.LogSpam.LogSpamDetected {
		rateStr := "high idle volume"
		if report.LogSpam.SampledGrowth != nil && report.LogSpam.SampledGrowth.Rate != nil {
			rateStr = fmt.Sprintf("%.2f MB/s sampled", *report.LogSpam.SampledGrowth.Rate/1e6)
		} else if report.LogSpam.EstimatedBytesPerSec != nil {
			rateStr = fmt.Sprintf("%.2f MB/s estimated", *report.LogSpam.EstimatedBytesPerSec/1e6)
		}
		report.Checks = append(report.Checks, PSServerCheckItem{
			ID:      "ps_server_log_spam",
			Title:   "ps_server idle high-rate log spam",
			Status:  "warn",
			Summary: fmt.Sprintf("ps_server is writing high-rate idle logs (%s, total=%.1f MB, active_encoders=%d).", rateStr, float64(report.LogSpam.TotalLogBytes)/1e6, report.LogSpam.ActiveDesktopEncoders),
			Remediation: "PICO Streaming Service (20.6.7) can loop device discovery logging at ~9 MB/s even when 0 desktop encoders are active. " +
				"Restart PICO Connect / PICO Streaming Service or quit it when not streaming to avoid SSD wear and desktop stutters.",
		})
	} else {
		report.Checks = append(report.Checks, PSServerCheckItem{
			ID:      "ps_server_log_spam",
			Title:   "ps_server idle high-rate log spam",
			Status:  "ok",
			Summary: fmt.Sprintf("No idle ps_server log spam detected (total=%.1f MB, active_encoders=%d).", float64(report.LogSpam.TotalLogBytes)/1e6, report.LogSpam.ActiveDesktopEncoders),
		})
	}

	// 4b. Stale PICO Connect version (< 20.6.7 (4) macOS post-sleep vertical jitter warning).
	report.Version = checkPICOConnectVersion(ctx, app, hooks)
	if report.Version.StaleVersionDetected {
		report.Checks = append(report.Checks, PSServerCheckItem{
			ID:      "pico_connect_version",
			Title:   "PICO Connect version (>= 20.6.7 (4))",
			Status:  "warn",
			Summary: fmt.Sprintf("Stale macOS PICO Connect %s (build %s) detected (< 20.6.7 (4) hotfix).", report.Version.ShortVersion, fallbackMacStr(report.Version.BundleVersion, "unknown")),
			Remediation: "Upgrade macOS PICO Connect to v20.6.7 (4) (`PICOConnect-v20.6.7-darwin-universal-CN (4).dmg`) or newer to fix post-sleep virtual screen vertical jitter.",
		})
	} else if !report.Version.Found {
		report.Checks = append(report.Checks, PSServerCheckItem{
			ID:      "pico_connect_version",
			Title:   "PICO Connect version (>= 20.6.7 (4))",
			Status:  "info",
			Summary: "PICO Connect.app not found in standard /Applications or Spotlight paths.",
		})
	} else {
		report.Checks = append(report.Checks, PSServerCheckItem{
			ID:      "pico_connect_version",
			Title:   "PICO Connect version (>= 20.6.7 (4))",
			Status:  "ok",
			Summary: fmt.Sprintf("PICO Connect %s (build %s) meets >= 20.6.7 (4) macOS post-sleep jitter baseline.", report.Version.ShortVersion, fallbackMacStr(report.Version.BundleVersion, "n/a")),
		})
	}

	// Roll up overall report status.
	for _, c := range report.Checks {
		if c.Status == "fail" {
			report.Status = "fail"
			break
		}
		if c.Status == "warn" && report.Status == "ok" {
			report.Status = "warn"
		}
	}
	return report
}

type psLogScanSummary struct {
	deadlock        VideoToolboxDeadlockInfo
	logSpam         PSLogSpamInfo
	activeDPSession bool
}

var (
	vtDeadlockLineRe   = regexp.MustCompile(`(?i)(proactive_drop|VideoToolboxEncoder.*(?:drop|nullptr|SessionCallback|completed_seq|submitted_seq|stall|deadlock)|encoder.*(?:drop\s+stall|permanent.*drop))`)
	dpSessionActiveRe  = regexp.MustCompile(`(?i)(dp[_-]?pcvr.*(?:connected|started|active)|StartDPStreaming|DisplayPort.*session.*active)`)
	dpSessionStoppedRe = regexp.MustCompile(`(?i)(dp[_-]?pcvr.*(?:stopped|disconnected|closed)|StopDPStreaming|NotifyConnectionDisconnected)`)
)

func scanPSServerLogs(logDir string, hooks Hooks) psLogScanSummary {
	out := psLogScanSummary{
		deadlock: VideoToolboxDeadlockInfo{LogDir: logDir},
		logSpam:  PSLogSpamInfo{LogDir: logDir},
	}
	if strings.TrimSpace(logDir) == "" {
		return out
	}

	// Count total ps_server*.log bytes across directory.
	if files, ok := psLogSizes(logDir); ok {
		for _, f := range files {
			out.logSpam.TotalLogBytes += f.Size()
		}
	}

	loc := hooks.now().Location()
	activeEncoders := map[string]bool{}
	var earliest, latest time.Time
	var currentLogBytes int64

	for _, name := range []string{"ps_server.1.log", "ps_server.log"} {
		full := filepath.Join(logDir, name)
		f, err := os.Open(full)
		if err != nil {
			continue
		}
		info, serr := f.Stat()
		if serr != nil || !info.Mode().IsRegular() {
			_ = f.Close()
			continue
		}
		out.deadlock.LogsScanned++
		if name == "ps_server.log" {
			currentLogBytes = info.Size()
		}

		start := max(int64(0), info.Size()-psCheckTailBytes)
		reader := bufio.NewReaderSize(io.NewSectionReader(f, start, info.Size()-start), 64<<10)
		if start > 0 {
			_, _ = reader.ReadSlice('\n') // discard partial leading line
		}

		for {
			lineBytes, rerr := reader.ReadBytes('\n')
			if len(lineBytes) > 0 {
				line := strings.TrimSpace(string(lineBytes))
				if at, ok := streamLogTime(lineBytes, loc); ok {
					if name == "ps_server.log" {
						if earliest.IsZero() || at.Before(earliest) {
							earliest = at
						}
						if latest.IsZero() || at.After(latest) {
							latest = at
						}
					}
				}
				lower := strings.ToLower(line)
				if strings.Contains(lower, "proactive_drop") {
					out.deadlock.ProactiveDropCount++
					if len(out.deadlock.SampleLines) < 5 {
						out.deadlock.SampleLines = append(out.deadlock.SampleLines, cli.RedactString(truncateMacLine(line, 160)))
					}
				} else if (strings.Contains(line, "VideoToolboxEncoder") || strings.Contains(lower, "drop stall")) && vtDeadlockLineRe.MatchString(line) {
					out.deadlock.EncoderDropStalls++
					if len(out.deadlock.SampleLines) < 5 {
						out.deadlock.SampleLines = append(out.deadlock.SampleLines, cli.RedactString(truncateMacLine(line, 160)))
					}
				}
				if (strings.Contains(lower, "dp") || strings.Contains(lower, "displayport")) && dpSessionActiveRe.MatchString(line) {
					out.activeDPSession = true
				}
				if (strings.Contains(lower, "dp") || strings.Contains(line, "NotifyConnectionDisconnected")) && dpSessionStoppedRe.MatchString(line) {
					out.activeDPSession = false
					clear(activeEncoders)
				}
				if strings.Contains(line, "video_stream_encoder.cpp:") || strings.Contains(line, "NotifyConnectionDisconnected:") {
					for _, ev := range encoderStreamEvents(line) {
						if ev.kind == "encoded" && ev.frames > 0 && ev.object != "" {
							activeEncoders[ev.object] = true
						} else if ev.kind == "disconnected" {
							clear(activeEncoders)
						}
					}
				}
			}
			if rerr != nil {
				break
			}
		}
		_ = f.Close()
	}

	out.deadlock.DeadlockDetected = out.deadlock.ProactiveDropCount > 0 || out.deadlock.EncoderDropStalls >= 3
	out.logSpam.ActiveDesktopEncoders = len(activeEncoders)

	// Estimate byte rate from current ps_server.log timestamp span when tail covers the file.
	if currentLogBytes > 0 && !earliest.IsZero() && !latest.IsZero() && latest.After(earliest) {
		spanSec := latest.Sub(earliest).Seconds()
		measuredBytes := min(currentLogBytes, psCheckTailBytes)
		if spanSec >= 1.0 {
			rate := float64(measuredBytes) / spanSec
			out.logSpam.EstimatedBytesPerSec = &rate
			if out.logSpam.ActiveDesktopEncoders == 0 && (rate >= psIdleSpamThresholdBytesS || (currentLogBytes >= psIdleSpamBurstBytes && spanSec <= 60)) {
				out.logSpam.LogSpamDetected = true
			}
		}
	}
	return out
}

func checkPhantomPICODisplay(ctx context.Context, app *cli.App, activeDPSession bool) PhantomDisplayInfo {
	info := PhantomDisplayInfo{ActiveDPSession: activeDPSession}

	res, err := app.Runner.Run(ctx, "system_profiler", "SPDisplaysDataType", "-json")
	if err != nil || res.ExitCode != 0 || strings.TrimSpace(res.Stdout) == "" {
		res, err = app.Runner.Run(ctx, "/usr/sbin/system_profiler", "SPDisplaysDataType", "-json")
		if err != nil || res.ExitCode != 0 || strings.TrimSpace(res.Stdout) == "" {
			return info
		}
	}

	var inventory struct {
		GPUs []struct {
			Displays []profilerDisplay `json:"spdisplays_ndrvs"`
		} `json:"SPDisplaysDataType"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &inventory); err != nil || inventory.GPUs == nil {
		return info
	}
	info.ProfilerAvailable = true

	for _, gpu := range inventory.GPUs {
		for _, d := range gpu.Displays {
			if d.Online == "spdisplays_no" || d.Online == "spdisplays_off" {
				continue
			}
			nameLower := strings.ToLower(strings.TrimSpace(d.Name))
			if !strings.Contains(nameLower, "pico") {
				continue
			}
			if d.kind() == "pico_virtual" {
				info.VirtualStreamingCount++
				continue
			}
			// Non-virtual PICO Display (e.g. "PICO Display" 4K90 over USB-C DP Alt Mode).
			desc := strings.TrimSpace(d.Name)
			if sz := profileSize(d.Pixels, d.PixelText, d.Resolution, d.ResolutionTxt); sz.valid() {
				desc += " " + sz.String()
			}
			if hz := profileHz(d.Resolution, d.ResolutionTxt, d.RefreshRate); hz > 0 {
				desc += fmt.Sprintf("@%.0fHz", hz)
			}
			info.PhantomDisplays = append(info.PhantomDisplays, desc)
		}
	}

	if len(info.PhantomDisplays) > 0 && !activeDPSession {
		info.PhantomDisplayDetected = true
	}
	return info
}

var plistBundleVersionRe = regexp.MustCompile(`<key>CFBundleVersion</key>\s*<string>([^<]+)</string>`)

func checkPICOConnectVersion(ctx context.Context, app *cli.App, hooks Hooks) ConnectVersionCheckInfo {
	out := ConnectVersionCheckInfo{MinimumRecommended: "20.6.7 (4)"}
	vers := collectVersions(ctx, app, hooks)
	if vers.Streaming != nil && vers.Streaming.Found {
		out.StreamingVersion = vers.Streaming.Version
	}
	if vers.Connect == nil || !vers.Connect.Found {
		return out
	}

	out.Found = true
	out.Path = vers.Connect.Path
	out.ShortVersion = strings.TrimSpace(vers.Connect.Version)

	plistPath := filepath.Join(vers.Connect.Path, "Contents", "Info.plist")
	if res, err := app.Runner.Run(ctx, "defaults", "read", plistPath, "CFBundleVersion"); err == nil && res.ExitCode == 0 {
		out.BundleVersion = strings.TrimSpace(res.Stdout)
	}
	if out.BundleVersion == "" {
		if raw, err := hooks.readFile(plistPath); err == nil {
			if m := plistBundleVersionRe.FindSubmatch(raw); len(m) == 2 {
				out.BundleVersion = strings.TrimSpace(string(m[1]))
			}
		}
	}

	out.StaleVersionDetected = isStalePICOConnectVersion(out.ShortVersion, out.BundleVersion)
	return out
}

// isStalePICOConnectVersion returns true if PICO Connect is older than 20.6.7 (4),
// the Dec 6 macOS hotfix resolving post-sleep virtual display vertical jitter.
func isStalePICOConnectVersion(shortVer, bundleVer string) bool {
	shortVer = strings.TrimSpace(shortVer)
	if shortVer == "" {
		return false
	}

	// Extract optional parenthesized hotfix build like "20.6.7 (3)".
	inlineBuild := -1
	if m := regexp.MustCompile(`\((\d+)\)`).FindStringSubmatch(shortVer); len(m) == 2 {
		if n, err := strconv.Atoi(m[1]); err == nil {
			inlineBuild = n
		}
	}

	parts := parseVersionNumbers(shortVer)
	if len(parts) < 3 {
		return false
	}
	// Compare major.minor.patch against 20.6.7.
	cmp := compareVersionTriplet(parts[0], parts[1], parts[2], 20, 6, 7)
	if cmp < 0 {
		return true
	}
	if cmp > 0 {
		return false
	}
	// Version is 20.6.7.*; check 4th numeric component (e.g. 20.6.7.9 >= 4) or build number (< 4).
	if len(parts) >= 4 {
		return parts[3] < 4
	}
	if inlineBuild >= 0 {
		return inlineBuild < 4
	}
	if bv := strings.TrimSpace(bundleVer); bv != "" {
		if n, err := strconv.Atoi(bv); err == nil && n > 0 && n < 100 {
			return n < 4
		}
	}
	return false
}

func parseVersionNumbers(v string) []int {
	// Strip parenthesized build suffix before splitting dotted components.
	if idx := strings.IndexByte(v, '('); idx >= 0 {
		v = v[:idx]
	}
	v = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(v), "v"), "V")
	rawParts := strings.Split(v, ".")
	var out []int
	for _, p := range rawParts {
		digits := regexp.MustCompile(`^\d+`).FindString(strings.TrimSpace(p))
		if digits == "" {
			break
		}
		n, err := strconv.Atoi(digits)
		if err != nil {
			break
		}
		out = append(out, n)
	}
	return out
}

func compareVersionTriplet(a1, a2, a3, b1, b2, b3 int) int {
	if a1 != b1 {
		if a1 < b1 {
			return -1
		}
		return 1
	}
	if a2 != b2 {
		if a2 < b2 {
			return -1
		}
		return 1
	}
	if a3 != b3 {
		if a3 < b3 {
			return -1
		}
		return 1
	}
	return 0
}

func samplePSLogGrowthInDir(ctx context.Context, hooks Hooks, dir string, duration time.Duration) *psLogGrowth {
	// Delegate to existing samplePSLogGrowth when inspecting the standard home log dir.
	if hooks.homeDir() != "" && filepath.Clean(dir) == filepath.Clean(psServerLogDir(hooks.homeDir())) {
		return samplePSLogGrowth(ctx, hooks, duration)
	}
	// Otherwise run the same bounded stat diff directly against dir.
	r := &psLogGrowth{Status: "unavailable", Requested: duration.Milliseconds()}
	start := hooks.now()
	before, ok := psLogSizes(dir)
	if !ok {
		return r
	}
	if err := hooks.sleep(ctx, duration); err != nil {
		r.Status = "canceled"
		return r
	}
	after, ok2 := psLogSizes(dir)
	if !ok2 {
		r.Status = "partial"
		return r
	}
	var beforeTotal, afterTotal int64
	for _, f := range before {
		beforeTotal += f.Size()
	}
	for _, f := range after {
		afterTotal += f.Size()
	}
	delta := afterTotal - beforeTotal
	if delta < 0 {
		delta = 0
		r.Truncated = true
	}
	elapsed := hooks.now().Sub(start)
	r.Elapsed = elapsed.Milliseconds()
	r.Bytes = &delta
	r.Status = "observed"
	if elapsed > 0 {
		rate := float64(delta) / elapsed.Seconds()
		r.Rate = &rate
	}
	return r
}

func fallbackMacStr(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

func truncateMacLine(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func renderPSServerCheckHuman(app *cli.App, r PSServerCheckReport) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "macOS PICO Connect / ps_server Health Check", color)
		cli.PrintKV(w, "Status", cli.Badge(r.Status, color))
		cli.PrintKV(w, "Platform", r.Platform)
		if r.Version.Found {
			cli.PrintKV(w, "PICO Connect", fmt.Sprintf("%s (build %s)", r.Version.ShortVersion, fallbackMacStr(r.Version.BundleVersion, "n/a")))
		}
		if len(r.Checks) > 0 {
			rows := make([][]string, 0, len(r.Checks))
			for _, c := range r.Checks {
				rows = append(rows, []string{cli.Badge(c.Status, color), c.ID, app.Redact(c.Summary)})
			}
			cli.PrintTable(w, []string{"STATUS", "CHECK", "SUMMARY"}, rows)
			for _, c := range r.Checks {
				if (c.Status == "fail" || c.Status == "warn") && c.Remediation != "" {
					cli.PrintHint(w, fmt.Sprintf("[%s] %s", c.ID, c.Remediation), color)
				}
			}
		}
	}
}
