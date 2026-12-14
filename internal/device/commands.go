package device

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// RegisterDeviceCommands attaches the `spacepro device` command tree to root.
func RegisterDeviceCommands(root *cobra.Command, app *cli.App) {
	RegisterDeviceCommandsWithHooks(root, app, DefaultHooks())
}

// RegisterDeviceCommandsWithHooks attaches the `spacepro device` tree with
// injected host hooks (used by unit tests).
func RegisterDeviceCommandsWithHooks(root *cobra.Command, app *cli.App, hooks Hooks) {
	deviceCmd := cli.NewGroupCommand(
		"device",
		"Capture a read-only PICO Space Pro baseline snapshot and compare snapshots over time",
		"Repeatable, agent-friendly device inspection for handoff and attribution.\n\n"+
			"`spacepro device snapshot` collects transport, getprop identity, watched package\n"+
			"versions, foreground focus, battery, thermal, disk, Wi-Fi/MLO, ANR evidence, and the\n"+
			"Mac-side wireless LaunchAgent/loopback port health, then evaluates a redacted JSON\n"+
			"Envelope plus a Markdown health conclusion. Every device probe is read-only\n"+
			"(getprop / pm list / dumpsys / ls); use --dry-run to preview the exact recipe.\n"+
			"`spacepro device diff <a.json> <b.json>` compares two snapshot artifacts locally.",
	)

	deviceCmd.AddCommand(
		newSnapshotCmd(app, hooks),
		newDiffCmd(app),
		newReadyCmd(app),
		newWaitCmd(app, hooks),
		newReconnectCmd(app),
		newLockCmd(app, hooks),
	)

	root.AddCommand(deviceCmd)
}

func newSnapshotCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		watch           []string
		allPackages     bool
		anrWindow       time.Duration
		noHost          bool
		agentLabel      string
		outPath         string
		markdownOutPath string
		failUnhealthy   bool
	)

	cmd := &cobra.Command{
		Use:   "snapshot",
		Short: "Collect a read-only device baseline and evaluate health (transport, props, packages, focus, battery, thermal, storage, Wi-Fi/MLO, ANR, host ports)",
		Long: "Runs a bounded set of read-only adb probes against the resolved PICO Space Pro and " +
			"returns a structured Snapshot with per-check health verdicts and conclusions. The JSON " +
			"Envelope is redacted by default (serials/LAN IPs); pass --no-redact to keep identifiers. " +
			"Use --out to save the snapshot JSON and --markdown-out to save the Markdown report. " +
			"--dry-run prints the collection recipe without executing any probe. " +
			"--fail-on-unhealthy exits 1 DEVICE_HEALTH_CRITICAL when the verdict is critical (default: exit 0).",
		Example: "  spacepro device snapshot --json\n" +
			"  spacepro device snapshot --watch com.example.myapp --anr-window 72h --json\n" +
			"  spacepro device snapshot --out ./snap-$(date +%F).json --markdown-out ./snap.md\n" +
			"  spacepro device snapshot --dry-run --json",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()

			if app.Options.DryRun {
				plan := BuildPlan(app.DeviceSerial())
				return app.WriteResult(cmd, nil, plan, renderPlanHuman(app, plan))
			}

			base := adb.NewClient(app.Runner, app.DeviceSerial())
			devices, err := base.Devices(ctx)
			if err != nil {
				return err
			}
			client, dev, err := base.ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			opts := Options{
				WatchPackages:   append(append([]string{}, DefaultWatchPackages...), watch...),
				AllPackages:     allPackages,
				ANRWindow:       anrWindow,
				SkipHost:        noHost,
				AgentLabel:      agentLabel,
				FailOnUnhealthy: failUnhealthy,
			}
			collector := NewCollector(client, app.Runner, opts, hooks)
			snap := collector.Collect(ctx, devices, dev, selectionReason(devices, app.DeviceSerial()))

			if err := writeSnapshotArtifacts(app, snap, outPath, markdownOutPath); err != nil {
				return err
			}

			render := renderSnapshotHuman(app, snap)
			if failUnhealthy && snap.Health.Status == StatusCritical {
				gateErr := cli.RuntimeError(
					"DEVICE_HEALTH_CRITICAL",
					fmt.Sprintf("Device snapshot health is CRITICAL: %d critical check(s), %d warn(s).",
						snap.Health.Counts.Critical, snap.Health.Counts.Warn),
					nil,
				).WithRemediation("Review the ANR/thermal/battery/storage findings in the snapshot and resolve them before the next device queue.").
					WithNextCommands("spacepro device snapshot --json", "spacepro doctor")
				return app.WriteFailedResult(cmd, devInfo, snap, gateErr, render)
			}
			return app.WriteResult(cmd, devInfo, snap, render)
		},
	}

	cmd.Flags().StringSliceVar(&watch, "watch", nil, "Extra package names to track (in addition to the built-in kit/companion watchlist); repeatable or comma-separated")
	cmd.Flags().BoolVar(&allPackages, "all-packages", false, "Include version records for every installed package (default: watched packages only)")
	cmd.Flags().DurationVar(&anrWindow, "anr-window", 168*time.Hour, "Time window for recent watched-package ANR events (e.g. 24h, 72h, 168h)")
	cmd.Flags().BoolVar(&noHost, "no-host", false, "Skip Mac-side LaunchAgent and loopback port health checks")
	cmd.Flags().StringVar(&agentLabel, "launch-agent-label", DefaultAgentLabel, "macOS LaunchAgent label to inspect for host bridge health")
	cmd.Flags().StringVar(&outPath, "out", "", "Write the redacted snapshot JSON to this file (use --no-redact for raw identifiers)")
	cmd.Flags().StringVar(&markdownOutPath, "markdown-out", "", "Write the Markdown health report to this file")
	cmd.Flags().BoolVar(&failUnhealthy, "fail-on-unhealthy", false, "Exit 1 DEVICE_HEALTH_CRITICAL when any health check is critical")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newDiffCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "diff <snapshot-a> <snapshot-b>",
		Short: "Compare two device snapshot JSON artifacts and report changed identity, versions, telemetry, ANR, and health",
		Long: "Loads two files written by `spacepro device snapshot --out` (or full --json Envelope " +
			"captures) and emits a structured change report. The comparison is fully local and never " +
			"touches the headset.",
		Example: "  spacepro device diff ./snap-2026-12-03.json ./snap-2026-12-04.json --json",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			from, err := LoadSnapshotFile(strings.TrimSpace(args[0]))
			if err != nil {
				return cli.ValidationError("SNAPSHOT_LOAD_FAILED", err.Error()).
					WithRemediation("Pass two JSON files produced by `spacepro device snapshot --out` or `--json`.").
					WithNextCommands("spacepro device snapshot --help")
			}
			to, err := LoadSnapshotFile(strings.TrimSpace(args[1]))
			if err != nil {
				return cli.ValidationError("SNAPSHOT_LOAD_FAILED", err.Error()).
					WithRemediation("Pass two JSON files produced by `spacepro device snapshot --out` or `--json`.").
					WithNextCommands("spacepro device snapshot --help")
			}
			report := DiffSnapshots(from, to, args[0], args[1])
			return app.WriteResult(cmd, nil, report, renderDiffHuman(app, report))
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

// selectionReason mirrors adb.ResolveDevice's deterministic selection rules.
func selectionReason(devices []adb.Device, explicitSerial string) string {
	if strings.TrimSpace(explicitSerial) != "" {
		return "explicit-device"
	}
	online, usb := 0, 0
	for _, d := range devices {
		if d.State != "device" {
			continue
		}
		online++
		if d.Transport == "usb" && !strings.HasPrefix(d.Serial, "emulator-") {
			usb++
		}
	}
	switch {
	case online == 1:
		return "single-online"
	case usb == 1:
		return "unique-usb-preferred"
	default:
		return "multiple-online"
	}
}

// writeSnapshotArtifacts persists the optional local report files. File writes
// are host-side only; snapshot content is redacted unless --no-redact is set.
func writeSnapshotArtifacts(app *cli.App, snap *Snapshot, jsonPath, mdPath string) error {
	if strings.TrimSpace(jsonPath) != "" {
		payload := any(snap)
		if !app.Options.NoRedact {
			payload = cli.RedactValue(snap)
		}
		b, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return cli.RuntimeError("SNAPSHOT_WRITE_FAILED", "encode snapshot JSON: "+err.Error(), err)
		}
		if err := os.WriteFile(jsonPath, b, 0o600); err != nil {
			return cli.RuntimeError("SNAPSHOT_WRITE_FAILED", "write snapshot file: "+err.Error(), err)
		}
	}
	if strings.TrimSpace(mdPath) != "" {
		md := RenderMarkdown(snap)
		if !app.Options.NoRedact {
			md = app.Redact(md)
		}
		if err := os.WriteFile(mdPath, []byte(md), 0o600); err != nil {
			return cli.RuntimeError("SNAPSHOT_WRITE_FAILED", "write Markdown report: "+err.Error(), err)
		}
	}
	return nil
}

func renderPlanHuman(app *cli.App, plan *SnapshotPlan) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "Device Snapshot Collection Plan (dry-run)", color)
		serial := plan.DeviceSerial
		if serial == "" {
			serial = "auto (USB-preferred)"
		}
		cli.PrintKV(w, "Target serial", app.Redact(serial))
		cli.PrintKV(w, "Device writes", "none (read-only recipe)")
		rows := make([][]string, 0, len(plan.Commands))
		for _, c := range plan.Commands {
			rows = append(rows, []string{fmt.Sprintf("%d", c.Step), c.Target, c.Kind, c.Command})
		}
		cli.PrintTable(w, []string{"#", "TARGET", "KIND", "COMMAND / PROBE"}, rows)
		for _, n := range plan.Notes {
			cli.PrintHint(w, n, color)
		}
		cli.PrintHint(w, "No probe was executed. Re-run without --dry-run to collect the snapshot.", color)
	}
}

func renderSnapshotHuman(app *cli.App, s *Snapshot) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "PICO Space Pro Device Snapshot", color)
		verdict := cli.Badge(s.Health.Status, color)
		cli.PrintKV(w, "Collected (UTC)", s.CollectedAt.Format("2006-01-02 15:04:05"))
		cli.PrintKV(w, "Overall health", fmt.Sprintf("%s  (%d critical / %d warn / %d ok / %d skip)",
			verdict, s.Health.Counts.Critical, s.Health.Counts.Warn, s.Health.Counts.OK, s.Health.Counts.Skip))
		id := s.Identity
		cli.PrintKV(w, "Device", fmt.Sprintf("%s %s (%s) · %s · build %s · Android %s SDK %d",
			id.Brand, id.Model, id.Product, id.PICOProductName, id.BuildDisplayID, id.AndroidRelease, id.SDK))
		cli.PrintKV(w, "Serial", app.Redact(id.Serial))
		t := s.Transport
		cli.PrintKV(w, "Transport", fmt.Sprintf("active=%s (%s); USB %d / Wi-Fi %d / other %d; selection=%s",
			t.ActiveTransport, app.Redact(t.ActiveSerial), t.USBOnline, t.WiFiOnline, t.OtherOnline, t.Selection))

		cli.PrintHeader(w, "Health Checks", color)
		rows := make([][]string, 0, len(s.Health.Checks))
		for _, c := range s.Health.Checks {
			rows = append(rows, []string{cli.Badge(c.Status, color), c.Title, app.Redact(c.Summary)})
		}
		cli.PrintTable(w, []string{"STATUS", "CHECK", "SUMMARY"}, rows)

		cli.PrintHeader(w, "Conclusions", color)
		for _, c := range s.Health.Conclusions {
			fmt.Fprintf(w, "  - %s\n", app.Redact(c))
		}

		if len(s.Packages.Watched) > 0 {
			cli.PrintHeader(w, "Watched Packages", color)
			pkgRows := make([][]string, 0, len(s.Packages.Watched))
			for _, p := range s.Packages.Watched {
				pkgRows = append(pkgRows, []string{p.Package, dash(p.VersionName), fmt.Sprintf("%d", p.VersionCode)})
			}
			cli.PrintTable(w, []string{"PACKAGE", "VERSION", "CODE"}, pkgRows)
		}
		if len(s.ANR.RecentWatched) > 0 {
			cli.PrintWarning(w, fmt.Sprintf("%d recent watched-package ANR event(s); see --json or --markdown-out for details.",
				len(s.ANR.RecentWatched)), color)
		}
		cli.PrintHint(w, "Use `--json` for the full Envelope, `--markdown-out report.md` for the Markdown report, and `spacepro device diff a.json b.json` to compare snapshots.", color)
	}
}

func renderDiffHuman(app *cli.App, d *DiffReport) func(w io.Writer, color bool) {
	return func(w io.Writer, color bool) {
		cli.PrintHeader(w, "Device Snapshot Diff", color)
		fromAt, toAt := "-", "-"
		if d.FromCollectedAt != nil {
			fromAt = d.FromCollectedAt.Format("2006-01-02 15:04")
		}
		if d.ToCollectedAt != nil {
			toAt = d.ToCollectedAt.Format("2006-01-02 15:04")
		}
		cli.PrintKV(w, "From", fmt.Sprintf("%s (%s, health=%s)", d.FromPath, fromAt, d.FromHealth))
		cli.PrintKV(w, "To", fmt.Sprintf("%s (%s, health=%s)", d.ToPath, toAt, d.ToHealth))
		cli.PrintKV(w, "Changes", fmt.Sprintf("%d (package changes: %d)", d.ChangeCount, len(d.PackageChanges)))
		if len(d.Changes) == 0 {
			cli.PrintHint(w, "No differences detected between the two snapshots.", color)
			return
		}
		rows := make([][]string, 0, len(d.Changes))
		for _, c := range d.Changes {
			rows = append(rows, []string{c.Section, c.Field, cli.Badge(c.Kind, color), fmt.Sprint(c.From), fmt.Sprint(c.To)})
		}
		cli.PrintTable(w, []string{"SECTION", "FIELD", "KIND", "FROM", "TO"}, rows)
	}
}

func dash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}
