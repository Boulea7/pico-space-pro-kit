package picocli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// StatusResult is the payload for `spacepro pico-cli status`.
type StatusResult struct {
	Installation
	SurfaceTotal    int      `json:"surface_total"`
	SurfaceReadOnly int      `json:"surface_read_only"`
	SurfaceWrite    int      `json:"surface_write"`
	Capabilities    []string `json:"capabilities"`
	InstallCommand  string   `json:"install_command"`
	InstallGuide    []string `json:"install_guide"`
}

// SurfaceResult is the payload for `spacepro pico-cli surface`.
type SurfaceResult struct {
	Count        int            `json:"count"`
	Capabilities []SurfaceEntry `json:"capabilities"`
}

// GuideResult is the payload for `spacepro pico-cli guide`.
type GuideResult struct {
	InstallCommand string   `json:"install_command"`
	VerifyCommand  string   `json:"verify_command"`
	Steps          []string `json:"steps"`
}

// RunResult is the payload for `spacepro pico-cli run <capability>`.
type RunResult struct {
	Capability string   `json:"capability"`
	Command    []string `json:"command"`
	DryRun     bool     `json:"dry_run,omitempty"`
	Stdout     string   `json:"stdout,omitempty"`
	Data       any      `json:"data,omitempty"`
}

// RegisterPicoCLICommands attaches the `spacepro pico-cli` adapter group.
// Assembly in cmd/spacepro/main.go is owned by zone A; the handoff contract
// is docs/iterate/contracts/B-T36.md.
func RegisterPicoCLICommands(root *cobra.Command, app *cli.App) {
	group := cli.NewGroupCommand(
		"pico-cli",
		"First-class adapter for the official PICO pico-cli: PATH/version detection, command-surface map, install guide, and mapped execution",
		"Detect the official @picoxr/pico-cli installation, inspect the curated capability-to-argv surface used by spacepro, follow install guidance, or run a mapped capability through the same JSON Envelope contract.",
	)

	group.AddCommand(
		newStatusCmd(app),
		newSurfaceCmd(app),
		newGuideCmd(app),
		newRunCmd(app),
	)

	root.AddCommand(group)
}

func newStatusCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Detect pico-cli in PATH, read its version, and summarize the adapted command surface",
		RunE: func(cmd *cobra.Command, _ []string) error {
			inst := Detect(cmd.Context(), app.Runner)
			entries := DefaultSurface()
			caps := make([]string, 0, len(entries))
			readOnly, write := 0, 0
			for _, e := range entries {
				caps = append(caps, e.Capability)
				if e.ReadOnly {
					readOnly++
				}
				if e.Mutating {
					write++
				}
			}
			res := StatusResult{
				Installation:    *inst,
				SurfaceTotal:    len(entries),
				SurfaceReadOnly: readOnly,
				SurfaceWrite:    write,
				Capabilities:    caps,
				InstallCommand:  InstallCommand,
				InstallGuide:    InstallGuide(),
			}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Official PICO pico-cli Adapter Status", color)
				if res.Installed {
					cli.PrintKV(w, "Installed", cli.Badge("OK", color)+" "+res.Path)
					cli.PrintKV(w, "Version", emptyFallback(res.Version, "(unparseable)"))
					if res.VersionRaw != "" && res.Version == "" {
						cli.PrintKV(w, "Version probe raw", app.Redact(res.VersionRaw))
					}
				} else {
					cli.PrintKV(w, "Installed", cli.Badge("MISSING", color))
					cli.PrintHint(w, MissingRemediation(), color)
				}
				cli.PrintKV(w, "Command surface", fmt.Sprintf("%d capabilities (%d read-only, %d write)", res.SurfaceTotal, res.SurfaceReadOnly, res.SurfaceWrite))
				cli.PrintKV(w, "Capabilities", strings.Join(res.Capabilities, ", "))
			})
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newSurfaceCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "surface [capability]",
		Short: "List the curated pico-cli capability-to-argv map (optionally one capability)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			entries := DefaultSurface()
			if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
				cap := strings.TrimSpace(args[0])
				entry, ok := SurfaceMap()[cap]
				if !ok {
					return cli.ValidationError("UNKNOWN_PICO_CLI_CAPABILITY",
						fmt.Sprintf("Unknown capability %q. Run `spacepro pico-cli surface --json` for the full map.", cap))
				}
				entries = []SurfaceEntry{entry}
			}
			res := SurfaceResult{Count: len(entries), Capabilities: entries}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO pico-cli Command Surface Map", color)
				rows := make([][]string, 0, len(entries))
				for _, e := range entries {
					access := "read"
					if e.Mutating {
						access = "write"
					}
					rows = append(rows, []string{e.Capability, access, strings.Join(e.Path, " "), e.Description})
				}
				cli.PrintTable(w, []string{"CAPABILITY", "ACCESS", "PICO-CLI ARGV", "DESCRIPTION"}, rows)
			})
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newGuideCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "guide",
		Short: "Show official pico-cli install and PATH guidance",
		RunE: func(cmd *cobra.Command, _ []string) error {
			res := GuideResult{
				InstallCommand: InstallCommand,
				VerifyCommand:  "pico-cli --version",
				Steps:          InstallGuide(),
			}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "Install Official PICO pico-cli", color)
				for i, step := range res.Steps {
					fmt.Fprintf(w, "%d. %s\n", i+1, step)
				}
			})
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newRunCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run <capability> [-- pico-cli extra args...]",
		Short: "Run a mapped pico-cli capability through the adapter (use `--` to forward sub-actions and flags)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			capability := strings.TrimSpace(args[0])
			extra := args[1:]
			argv, err := BuildArgs(capability, extra...)
			if err != nil {
				return cli.ValidationError("UNKNOWN_PICO_CLI_CAPABILITY", err.Error())
			}

			res := RunResult{
				Capability: capability,
				Command:    append([]string{"pico-cli"}, argv...),
				DryRun:     app.Options.DryRun,
			}

			if app.Options.DryRun {
				return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
					cli.PrintHeader(w, "pico-cli Adapter Plan (Dry Run)", color)
					cli.PrintKV(w, "Capability", res.Capability)
					cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
				})
			}

			if _, err := app.Runner.LookPath("pico-cli"); err != nil {
				return cli.OfflineError("PICO_CLI_NOT_FOUND", "pico-cli not found in PATH.").
					WithRemediation(MissingRemediation())
			}
			out, err := app.Runner.Run(ctx, "pico-cli", argv...)
			if err != nil {
				return cli.RuntimeError("PICO_CLI_ADAPTER_FAILED",
					fmt.Sprintf("pico-cli %s failed: %s", capability, strings.TrimSpace(out.Stderr)), err)
			}
			res.Stdout = strings.TrimSpace(out.Stdout)
			var parsed any
			if json.Unmarshal([]byte(res.Stdout), &parsed) == nil {
				res.Data = parsed
			}
			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "pico-cli Adapter: "+res.Capability, color)
				cli.PrintKV(w, "Command", app.Redact(strings.Join(res.Command, " ")))
				if res.Stdout != "" {
					fmt.Fprintln(w, app.Redact(res.Stdout))
				}
			})
		},
	}
	cli.AnnotateMutating(cmd, false)
	return cmd
}

func emptyFallback(val, fallback string) string {
	if strings.TrimSpace(val) == "" {
		return fallback
	}
	return val
}
