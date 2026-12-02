package schema

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func buildSampleTree(app *cli.App) *cobra.Command {
	root := cli.NewRootCommand(app)

	docCmd := &cobra.Command{
		Use:   "doctor",
		Short: "Run diagnostics",
		RunE:  func(cmd *cobra.Command, _ []string) error { return nil },
	}
	cli.AnnotateReadOnly(docCmd)
	root.AddCommand(docCmd)

	sysCmd := &cobra.Command{Use: "system", Short: "System tools"}
	pfCmd := &cobra.Command{
		Use:   "phantom-fix",
		Short: "Disable phantom process killer",
		RunE:  func(cmd *cobra.Command, _ []string) error { return nil },
	}
	pfCmd.Flags().Bool("status", false, "Read-only status")
	cli.AnnotateMutating(pfCmd, true)
	sysCmd.AddCommand(pfCmd)
	root.AddCommand(sysCmd)

	RegisterSchemaCommands(root, app)
	return root
}

func TestSchemaJSONAndSubcommandFilter(t *testing.T) {
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Out:    &stdout,
		ErrOut: &stderr,
		Getenv: func(string) string { return "" },
	}
	root := buildSampleTree(app)
	root.SetArgs([]string{"schema", "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}

	var env struct {
		OK   bool     `json:"ok"`
		Data Document `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !env.OK || len(env.Data.ExitCodes) != 7 || len(env.Data.Commands) < 2 {
		t.Fatalf("unexpected schema document: %+v", env.Data)
	}

	// Filtered subcommand lookup
	stdout.Reset()
	root2 := buildSampleTree(app)
	root2.SetArgs([]string{"schema", "system", "phantom-fix", "--json"})
	if code := cli.Execute(root2, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}
	var filtered struct {
		Data Document `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &filtered); err != nil {
		t.Fatal(err)
	}
	if len(filtered.Data.Commands) != 1 || filtered.Data.Commands[0].MCPToolName != "spacepro_system_phantom_fix" || !filtered.Data.Commands[0].RequiresConfirm {
		t.Fatalf("unexpected filtered schema: %+v", filtered.Data.Commands)
	}

	// Unknown subcommand -> ExitValidation (2)
	stdout.Reset()
	root3 := buildSampleTree(app)
	root3.SetArgs([]string{"schema", "does-not-exist", "--json"})
	if code := cli.Execute(root3, app); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation (2), got %d", code)
	}
}

func TestSkillExportAllTargetsAndValidation(t *testing.T) {
	outDir := t.TempDir()
	var stdout, stderr bytes.Buffer
	app := &cli.App{
		Out:    &stdout,
		ErrOut: &stderr,
		Getenv: func(string) string { return "" },
	}
	root := buildSampleTree(app)
	root.SetArgs([]string{"skill", "export", "--target", "all", "--out", outDir, "--json"})
	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("expected exit 0, got %d: %s", code, stdout.String())
	}

	for _, rel := range []string{
		"claude-code/spacepro/SKILL.md",
		"codex/spacepro/SKILL.md",
		"antigravity/spacepro/SKILL.md",
		"cursor/spacepro.mdc",
	} {
		data, err := os.ReadFile(filepath.Join(outDir, rel))
		if err != nil {
			t.Fatalf("missing exported skill %s: %v", rel, err)
		}
		text := string(data)
		if !strings.Contains(text, "spacepro") || !strings.Contains(text, "--json") {
			t.Fatalf("exported skill %s missing expected guidance", rel)
		}
	}

	// Invalid target -> ExitValidation (2)
	stdout.Reset()
	root2 := buildSampleTree(app)
	root2.SetArgs([]string{"skill", "export", "--target", "invalid-agent", "--json"})
	if code := cli.Execute(root2, app); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation (2), got %d", code)
	}
}
