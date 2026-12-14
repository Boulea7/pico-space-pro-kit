package mac

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// TestMacGroupNonDarwinReturnsMacOSOnly pins the T17 platform-isolation
// contract: the mac command group stays registered on every operating system
// (so the tree, schema document and MCP catalog are stable), but invoking any
// macOS-only leaf on a non-darwin host fails with the stable MACOS_ONLY error
// and exit code 1 before a single runner probe is issued. The injected
// Hooks.GOOS lets the Linux CI runner exercise the Windows/Linux degradation
// path without cross-compiling or a Windows host (real Windows verification is
// tracked as U7).
func TestMacGroupNonDarwinReturnsMacOSOnly(t *testing.T) {
	leaves := [][]string{
		{"mac", "display-check", "--json"},
		{"mac", "watch-check", "--json"},
		{"mac", "keepawake", "status", "--json"},
		{"mac", "audio-guard", "status", "--json"},
	}
	for _, platform := range []string{"windows", "linux"} {
		for _, argv := range leaves {
			runner := cli.NewFakeRunner()
			app, out, errOut := newTestApp(runner)
			root := cli.NewRootCommand(app)
			RegisterMacCommandsWithHooks(root, app, Hooks{GOOS: platform})
			root.SetArgs(argv)

			code := cli.Execute(root, app)
			combined := out.String() + errOut.String()
			if code != cli.ExitRuntime {
				t.Fatalf("%s %v: exit code = %d want %d; output=%s", platform, argv, code, cli.ExitRuntime, combined)
			}

			var env struct {
				OK    bool `json:"ok"`
				Error struct {
					Code        string `json:"code"`
					Category    string `json:"category"`
					Message     string `json:"message"`
					Remediation string `json:"remediation"`
				} `json:"error"`
			}
			if err := json.Unmarshal([]byte(combined), &env); err != nil {
				t.Fatalf("%s %v: output is not a JSON envelope: %v; output=%s", platform, argv, err, combined)
			}
			if env.OK {
				t.Fatalf("%s %v: expected ok=false failure envelope", platform, argv)
			}
			if env.Error.Code != MacOnlyErrorCode {
				t.Fatalf("%s %v: error code = %q want %q; envelope=%s", platform, argv, env.Error.Code, MacOnlyErrorCode, combined)
			}
			if env.Error.Category != cli.CategoryRuntime {
				t.Fatalf("%s %v: category = %q want %q", platform, argv, env.Error.Category, cli.CategoryRuntime)
			}
			if !strings.Contains(strings.ToLower(env.Error.Message), "macos") {
				t.Fatalf("%s %v: message must explicitly name macOS: %s", platform, argv, env.Error.Message)
			}
			if env.Error.Remediation == "" {
				t.Fatalf("%s %v: expected remediation guidance in the error envelope", platform, argv)
			}
			if len(runner.Calls()) != 0 {
				t.Fatalf("%s %v: guard must run before any command probe, got %d runner calls", platform, argv, len(runner.Calls()))
			}
		}
	}
}

// TestMacGroupDarwinGuardAllowsDryRun proves the guard is a no-op on the
// darwin-injected path so existing macOS behavior and tests are unchanged.
func TestMacGroupDarwinGuardAllowsDryRun(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	RegisterMacCommandsWithHooks(root, app, Hooks{GOOS: "darwin"})
	root.SetArgs([]string{"mac", "display-check", "--dry-run", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitOK {
		t.Fatalf("darwin dry-run exit=%d output=%s", code, out.String())
	}
	var env struct {
		OK   bool `json:"ok"`
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("dry-run output is not a JSON envelope: %v; output=%s", err, out.String())
	}
	if !env.OK || env.Data.Status != "dry_run" {
		t.Fatalf("expected ok dry_run report after the guard passed: %s", out.String())
	}
}

// TestMacGroupUnknownSubcommandKeepsValidationError ensures the platform guard
// does not hijack the group's own unknown-command routing (which must remain
// ExitValidation/UNKNOWN_COMMAND on every host).
func TestMacGroupUnknownSubcommandKeepsValidationError(t *testing.T) {
	runner := cli.NewFakeRunner()
	app, out, _ := newTestApp(runner)
	root := cli.NewRootCommand(app)
	// Default hooks resolve GOOS to the test host; the assertion is about
	// routing, so the guard must bypass the group command itself regardless.
	RegisterMacCommands(root, app)
	root.SetArgs([]string{"mac", "typo", "--json"})

	if code := cli.Execute(root, app); code != cli.ExitValidation {
		t.Fatalf("expected ExitValidation(%d), got %d; output=%s", cli.ExitValidation, code, out.String())
	}
	if !strings.Contains(out.String(), `"UNKNOWN_COMMAND"`) {
		t.Fatalf("expected UNKNOWN_COMMAND JSON error: %s", out.String())
	}
}
