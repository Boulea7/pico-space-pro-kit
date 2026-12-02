package schema

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// SkillExportFile records one rendered agent skill file.
type SkillExportFile struct {
	Target  string `json:"target"`
	RelPath string `json:"rel_path"`
	Written string `json:"written,omitempty"`
	Bytes   int    `json:"bytes"`
	Content string `json:"content,omitempty"`
}

// SkillExportResult is the structured payload for `spacepro skill export`.
type SkillExportResult struct {
	Target string            `json:"target"`
	DryRun bool              `json:"dry_run,omitempty"`
	OutDir string            `json:"out_dir,omitempty"`
	Files  []SkillExportFile `json:"files"`
}

var validSkillTargets = map[string]string{
	"claude-code": "claude-code/spacepro/SKILL.md",
	"codex":       "codex/spacepro/SKILL.md",
	"antigravity": "antigravity/spacepro/SKILL.md",
	"cursor":      "cursor/spacepro.mdc",
}

func newSkillCmd(root *cobra.Command, app *cli.App) *cobra.Command {
	skillCmd := cli.NewGroupCommand(
		"skill",
		"Export compact agent SKILL.md manifests for Claude Code, Codex, Antigravity, and Cursor",
		"",
	)

	var (
		target string
		outDir string
	)
	exportCmd := &cobra.Command{
		Use:   "export",
		Short: "Emit compact (<1000 tokens) SKILL.md tailored to coding agents",
		RunE: func(cmd *cobra.Command, _ []string) error {
			t := strings.ToLower(strings.TrimSpace(target))
			var targets []string
			if t == "all" {
				targets = []string{"claude-code", "codex", "antigravity", "cursor"}
			} else if _, ok := validSkillTargets[t]; ok {
				targets = []string{t}
			} else {
				return cli.ValidationError(
					"INVALID_SKILL_TARGET",
					fmt.Sprintf("Invalid --target %q (expected claude-code | codex | antigravity | cursor | all).", target),
				)
			}

			doc, err := BuildDocument(root, "")
			if err != nil {
				return err
			}

			res := SkillExportResult{
				Target: t,
				DryRun: app.Options.DryRun,
				OutDir: outDir,
				Files:  make([]SkillExportFile, 0, len(targets)),
			}

			for _, tgt := range targets {
				content := renderCompactSkill(tgt, doc)
				relPath := validSkillTargets[tgt]
				entry := SkillExportFile{
					Target:  tgt,
					RelPath: relPath,
					Bytes:   len(content),
					Content: content,
				}
				if outDir != "" && !app.Options.DryRun {
					full := filepath.Join(outDir, relPath)
					if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
						return cli.RuntimeError("SKILL_EXPORT_MKDIR_FAILED", fmt.Sprintf("Cannot create %s: %v", filepath.Dir(full), err), err)
					}
					if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
						return cli.RuntimeError("SKILL_EXPORT_WRITE_FAILED", fmt.Sprintf("Cannot write %s: %v", full, err), err)
					}
					entry.Written = full
				}
				res.Files = append(res.Files, entry)
			}

			return app.WriteResult(cmd, nil, res, func(w io.Writer, color bool) {
				if outDir == "" && len(res.Files) == 1 {
					fmt.Fprint(w, res.Files[0].Content)
					return
				}
				title := fmt.Sprintf("Exported spacepro Skill (%s)", res.Target)
				if res.DryRun {
					title += " (Dry Run)"
				}
				cli.PrintHeader(w, title, color)
				for _, f := range res.Files {
					dest := f.RelPath
					if f.Written != "" {
						dest = f.Written
					}
					cli.PrintKV(w, f.Target, fmt.Sprintf("%s (%d bytes)", dest, f.Bytes))
					if outDir == "" {
						fmt.Fprintf(w, "\n--- %s ---\n%s\n", f.Target, f.Content)
					}
				}
			})
		},
	}

	exportCmd.Flags().StringVar(&target, "target", "all", "Target agent format: claude-code | codex | antigravity | cursor | all")
	exportCmd.Flags().StringVar(&outDir, "out", "", "Optional output directory (prints to stdout when omitted)")
	cli.AnnotateReadOnly(exportCmd)
	cli.AnnotateNoMCP(exportCmd)

	skillCmd.AddCommand(exportCmd)
	return skillCmd
}

func renderCompactSkill(target string, doc *Document) string {
	var b strings.Builder
	if target == "cursor" {
		b.WriteString("---\ndescription: Operate PICO Space Pro (PICO OS 6 / Android 16) via the spacepro Super-CLI\nglobs:\nalwaysApply: false\n---\n\n")
	} else {
		b.WriteString("---\nname: spacepro\ndescription: Operate PICO Space Pro (PICO OS 6 / Android 16) via the static Go `spacepro` Super-CLI with JSON envelopes, exit codes 0..6, wireless bootstrap, OpenXR/App Functions, cast, gaming, Mac Watch, and live captions.\n---\n\n")
	}

	b.WriteString("# spacepro Super-CLI (PICO Space Pro / PICO OS 6)\n\n")
	b.WriteString("Value-add ergonomics & safety layer over `@picoxr/pico-cli` + `adb` for humans and agents.\n\n")
	b.WriteString("## Global Contract\n")
	b.WriteString("- Always pass `--json` (or `SPACEPRO_FORMAT=json`) for machine parsing; `--ndjson` for streaming (`captions`).\n")
	b.WriteString("- Envelope: `{ok, schema_version, command, device, data, error{code,category,message,retryable,requires_user_action,remediation,next_commands}}`.\n")
	b.WriteString("- Redaction is ON by default (masks serials, LAN/Tailscale IPs, tokens, keys).\n")
	b.WriteString("- Preview mutations with `--dry-run`; approve high-risk writes explicitly with `--confirm` (never hangs on non-TTY).\n")
	b.WriteString("- Exit codes: `0` ok, `1` runtime, `2` validation, `3` offline, `4` auth/confirm, `5` conflict, `6` locked retail.\n\n")

	b.WriteString("## Hard Safety Guardrails\n")
	b.WriteString("- Never stop active PICO Connect streaming (`pico_connect.stop_streaming` blocked).\n")
	b.WriteString("- Never invoke `scrcpy` without `--no-audio` (use `spacepro cast camera`).\n")
	b.WriteString("- Never call OBS `SetVideoSettings` over obs-websocket (Qt crash on OBS 33.0.3).\n")
	b.WriteString("- Android allows one `VpnService`: keep FlClash TUN + use rootless `spacepro-sshd`/`tailcat`.\n\n")

	b.WriteString("## Commands\n")
	for _, c := range doc.Commands {
		if strings.HasPrefix(c.Path, "schema") || strings.HasPrefix(c.Path, "skill") || strings.HasPrefix(c.Path, "mcp") {
			continue
		}
		tag := "R"
		if c.Mutating {
			tag = "W"
			if c.RequiresConfirm {
				tag = "W!"
			}
		}
		fmt.Fprintf(&b, "- `spacepro %s` [%s]: %s\n", c.Path, tag, c.Short)
	}
	b.WriteString("\nRun `spacepro schema [subcommand] --json` for full flag schemas or `spacepro mcp serve --readonly` for stdio MCP.\n")
	return b.String()
}
