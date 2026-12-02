package wireless

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// SettingsProbeEntry reports the resolvability of a hidden AOSP Developer/Wireless Debugging entry.
type SettingsProbeEntry struct {
	ID          string `json:"id"`
	Target      string `json:"target"`
	ProbeKind   string `json:"probe_kind"` // action | component | subsettings_fragment
	Resolved    bool   `json:"resolved"`
	Component   string `json:"component,omitempty"`
	LaunchCmd   string `json:"launch_cmd"`
	RawResponse string `json:"raw_response,omitempty"`
}

// ProbeSettingsResult is the payload returned by `spacepro wireless probe-settings`.
type ProbeSettingsResult struct {
	Probes            []SettingsProbeEntry `json:"probes"`
	RecommendedTarget string               `json:"recommended_target,omitempty"`
	Launched          bool                 `json:"launched"`
	DryRun            bool                 `json:"dry_run,omitempty"`
}

func newProbeSettingsCmd(app *cli.App) *cobra.Command {
	var launch bool
	cmd := &cobra.Command{
		Use:   "probe-settings",
		Short: "Probe hidden AOSP Developer Options & Wireless Debugging Settings intents/fragments",
		Long:  "Safely probes APPLICATION_DEVELOPMENT_SETTINGS, WIRELESS_DEBUGGING_SETTINGS, DevelopmentSettingsDashboardActivity, and SubSettings WirelessDebuggingFragment via `cmd package resolve-activity` without disrupting foreground XR apps (pass --launch to open the best resolved target).",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			type probeSpec struct {
				id         string
				target     string
				kind       string
				resolveCmd string
				launchCmd  string
			}
			specs := []probeSpec{
				{
					id:         "application_development_settings",
					target:     "android.settings.APPLICATION_DEVELOPMENT_SETTINGS",
					kind:       "action",
					resolveCmd: "cmd package resolve-activity --brief -a android.settings.APPLICATION_DEVELOPMENT_SETTINGS 2>/dev/null || true",
					launchCmd:  "am start -a android.settings.APPLICATION_DEVELOPMENT_SETTINGS",
				},
				{
					id:         "wireless_debugging_settings",
					target:     "android.settings.WIRELESS_DEBUGGING_SETTINGS",
					kind:       "action",
					resolveCmd: "cmd package resolve-activity --brief -a android.settings.WIRELESS_DEBUGGING_SETTINGS 2>/dev/null || true",
					launchCmd:  "am start -a android.settings.WIRELESS_DEBUGGING_SETTINGS",
				},
				{
					id:         "development_settings_dashboard",
					target:     "com.android.settings/.DevelopmentSettingsDashboardActivity",
					kind:       "component",
					resolveCmd: "cmd package resolve-activity --brief -n com.android.settings/.DevelopmentSettingsDashboardActivity 2>/dev/null || true",
					launchCmd:  "am start -n com.android.settings/.DevelopmentSettingsDashboardActivity",
				},
				{
					id:         "subsettings_wireless_fragment",
					target:     "com.android.settings/.SubSettings (WirelessDebuggingFragment)",
					kind:       "subsettings_fragment",
					resolveCmd: "cmd package resolve-activity --brief -n com.android.settings/.SubSettings 2>/dev/null || true",
					launchCmd:  "am start -n com.android.settings/.SubSettings --es :settings:show_fragment com.android.settings.development.wireless.WirelessDebuggingFragment",
				},
			}

			res := ProbeSettingsResult{
				Probes: make([]SettingsProbeEntry, 0, len(specs)),
				DryRun: app.Options.DryRun,
			}

			var bestLaunch string
			for _, sp := range specs {
				out, _ := client.Shell(ctx, sp.resolveCmd)
				comp := parseResolvedComponent(out)
				resolved := comp != ""
				res.Probes = append(res.Probes, SettingsProbeEntry{
					ID:          sp.id,
					Target:      sp.target,
					ProbeKind:   sp.kind,
					Resolved:    resolved,
					Component:   comp,
					LaunchCmd:   "adb shell " + sp.launchCmd,
					RawResponse: out,
				})
				// Prefer Wireless Debugging direct routes over generic Developer Options.
				if resolved && (res.RecommendedTarget == "" || sp.id == "wireless_debugging_settings" || sp.id == "subsettings_wireless_fragment") {
					res.RecommendedTarget = sp.id
					bestLaunch = sp.launchCmd
				}
			}

			if launch && bestLaunch != "" {
				if !app.Options.DryRun {
					if err := app.RequireConfirm("launch hidden AOSP Wireless Debugging settings activity on headset", "spacepro wireless probe-settings --launch --confirm"); err != nil {
						return err
					}
					if _, err := client.Shell(ctx, bestLaunch); err != nil {
						return err
					}
					res.Launched = true
				}
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Hidden AOSP Wireless Debugging Settings Probe", color)
				rows := make([][]string, 0, len(res.Probes))
				for _, p := range res.Probes {
					status := "SKIP"
					if p.Resolved {
						status = "OK"
					}
					comp := p.Component
					if comp == "" {
						comp = "(unresolved)"
					}
					rows = append(rows, []string{cli.Badge(status, color), p.Target, comp})
				}
				cli.PrintTable(w, []string{"STATE", "TARGET", "COMPONENT"}, rows)
				if res.RecommendedTarget != "" {
					cli.PrintHint(w, fmt.Sprintf("Best resolved target: %s (use --launch --confirm to open on headset)", res.RecommendedTarget), color)
				}
			})
		},
	}
	cmd.Flags().BoolVar(&launch, "launch", false, "Launch the best resolved Wireless Debugging settings screen on the headset")
	cli.AnnotateReadOnly(cmd)
	// Exclude from MCP because --launch invokes `am start` on the headset.
	cli.AnnotateNoMCP(cmd)
	return cmd
}

func parseResolvedComponent(out string) string {
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "priority=") || strings.Contains(line, "No activity found") {
			continue
		}
		if strings.Contains(line, "/") {
			return line
		}
	}
	return ""
}
