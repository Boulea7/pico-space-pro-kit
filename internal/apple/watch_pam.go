package apple

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const (
	sudoLocalPath         = "/etc/pam.d/sudo_local"
	sudoLocalTemplatePath = "/etc/pam.d/sudo_local.template"
	sudoPAMPath           = "/etc/pam.d/sudo"
)

// WatchPAMPlan describes the read-only remediation plan for /etc/pam.d/sudo_local.
// `spacepro apple watch-pam` never executes `sudo` or mutates /etc/pam.d/*.
type WatchPAMPlan struct {
	TargetPath      string   `json:"target_path"`
	IncludeWatchID  bool     `json:"include_watchid"`
	WatchIDLibPath  string   `json:"watchid_lib_path,omitempty"`
	ProposedContent string   `json:"proposed_content"`
	UnifiedDiff     string   `json:"unified_diff"`
	BackupCommand   string   `json:"backup_command"`
	ApplyCommands   []string `json:"apply_commands"`
	RollbackCommand string   `json:"rollback_command"`
	VerifyCommand   string   `json:"verify_command"`
	SafetyNote      string   `json:"safety_note"`
}

// WatchPAMReport is returned by `spacepro apple watch-pam`.
type WatchPAMReport struct {
	Platform            string        `json:"platform"`
	ReadOnly            bool          `json:"read_only"`
	SudoIncludesLocal   bool          `json:"sudo_includes_local"`
	SudoLocalExists     bool          `json:"sudo_local_exists"`
	TemplateExists      bool          `json:"template_exists"`
	PamTIDEnabled       bool          `json:"pam_tid_enabled"`
	PamWatchIDEnabled   bool          `json:"pam_watchid_enabled"`
	PamWatchIDAvailable string        `json:"pam_watchid_available,omitempty"`
	PamReattachEnabled  bool          `json:"pam_reattach_enabled"`
	ActiveModules       []string      `json:"active_modules,omitempty"`
	Checks              []AuditItem   `json:"checks"`
	Plan                *WatchPAMPlan `json:"plan,omitempty"`
	SecurityNote        string        `json:"security_note"`
}

func newWatchPAMCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var (
		showPlan       bool
		includeWatchID bool
	)

	cmd := &cobra.Command{
		Use:   "watch-pam",
		Short: "Strictly read-only audit and safe --plan diff generator for macOS /etc/pam.d/sudo_local (pam_tid.so / optional pam_watchid.so)",
		Long: "Audits update-safe macOS PAM sudo configuration (/etc/pam.d/sudo_local) so sudo can be approved via Touch ID / Apple Watch while wearing PICO Space Pro. Strictly read-only: never executes sudo or modifies system files.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			report := auditWatchPAM(hooks, showPlan, includeWatchID)
			return app.WriteResult(cmd, nil, report, func(w io.Writer, color bool) {
				renderWatchPAMHuman(w, report, color)
			})
		},
	}

	cmd.Flags().BoolVar(&showPlan, "plan", false, "Generate an update-safe /etc/pam.d/sudo_local unified diff plus manual backup, apply, and rollback commands (never runs sudo)")
	cmd.Flags().BoolVar(&includeWatchID, "include-watchid", false, "Include optional pam_watchid.so in the generated --plan alongside Apple's built-in pam_tid.so")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

type pamAuditDetails struct {
	SudoIncludesLocal   bool
	SudoLocalExists     bool
	SudoLocalRaw        string
	TemplateExists      bool
	ActiveModules       []string
	PamTIDEnabled       bool
	PamWatchIDEnabled   bool
	PamReattachEnabled  bool
	PamWatchIDAvailable string
}

func collectPAMAudit(hooks Hooks) pamAuditDetails {
	var d pamAuditDetails

	if sudoRaw, err := hooks.readFile(sudoPAMPath); err == nil {
		for _, rawLine := range strings.Split(string(sudoRaw), "\n") {
			line := strings.TrimSpace(rawLine)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) >= 3 && fields[0] == "auth" && fields[1] == "include" && fields[2] == "sudo_local" {
				d.SudoIncludesLocal = true
				break
			}
		}
	}

	d.TemplateExists = hooks.pathExists(sudoLocalTemplatePath)

	for _, candidate := range []string{
		"/opt/homebrew/lib/pam/pam_watchid.so",
		"/usr/local/lib/pam/pam_watchid.so",
		"/usr/lib/pam/pam_watchid.so",
	} {
		if hooks.pathExists(candidate) {
			d.PamWatchIDAvailable = candidate
			break
		}
	}

	if raw, err := hooks.readFile(sudoLocalPath); err == nil {
		d.SudoLocalExists = true
		d.SudoLocalRaw = string(raw)
		d.ActiveModules = parseSudoLocalModules(d.SudoLocalRaw)
		for _, m := range d.ActiveModules {
			lower := strings.ToLower(m)
			if strings.Contains(lower, "pam_tid") {
				d.PamTIDEnabled = true
			}
			if strings.Contains(lower, "pam_watchid") {
				d.PamWatchIDEnabled = true
			}
			if strings.Contains(lower, "pam_reattach") {
				d.PamReattachEnabled = true
			}
		}
	}

	return d
}

// parseSudoLocalModules returns uncommented auth PAM module names/paths in /etc/pam.d/sudo_local.
func parseSudoLocalModules(content string) []string {
	var modules []string
	seen := map[string]bool{}
	for _, raw := range strings.Split(strings.ReplaceAll(content, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[0] != "auth" {
			continue
		}
		mod := fields[2]
		lower := strings.ToLower(mod)
		if strings.Contains(lower, "pam_tid") || strings.Contains(lower, "pam_watchid") || strings.Contains(lower, "pam_reattach") {
			if !seen[mod] {
				seen[mod] = true
				modules = append(modules, mod)
			}
		}
	}
	return modules
}

func auditWatchPAM(hooks Hooks, showPlan, includeWatchID bool) WatchPAMReport {
	report := WatchPAMReport{
		Platform:     hooks.goos(),
		ReadOnly:     true,
		SecurityNote: "Read-only PAM audit: `spacepro` never runs `sudo` or writes to /etc/pam.d/. Keep an open sudo shell while applying manual PAM edits and never modify /etc/pam.d/sudo directly.",
	}

	if hooks.goos() != "darwin" {
		report.Checks = append(report.Checks, AuditItem{
			Name:    "platform",
			Status:  "skipped",
			Summary: fmt.Sprintf("Running on %s; /etc/pam.d/sudo_local Touch ID / Apple Watch PAM checks apply to macOS (darwin) only.", hooks.goos()),
		})
		if showPlan {
			report.Plan = buildWatchPAMPlan(pamAuditDetails{}, includeWatchID)
		}
		return report
	}

	d := collectPAMAudit(hooks)
	report.SudoIncludesLocal = d.SudoIncludesLocal
	report.SudoLocalExists = d.SudoLocalExists
	report.TemplateExists = d.TemplateExists
	report.PamTIDEnabled = d.PamTIDEnabled
	report.PamWatchIDEnabled = d.PamWatchIDEnabled
	report.PamWatchIDAvailable = d.PamWatchIDAvailable
	report.PamReattachEnabled = d.PamReattachEnabled
	report.ActiveModules = d.ActiveModules

	if d.SudoIncludesLocal {
		report.Checks = append(report.Checks, AuditItem{
			Name:    "sudo_include_hook",
			Status:  "ok",
			Summary: "/etc/pam.d/sudo includes update-safe `sudo_local` (macOS 14+ standard).",
		})
	} else {
		report.Checks = append(report.Checks, AuditItem{
			Name:        "sudo_include_hook",
			Status:      "warn",
			Summary:     "/etc/pam.d/sudo does not show `auth include sudo_local` (older macOS or custom PAM file).",
			Remediation: "Upgrade to macOS 14+ (Sonoma or newer) for update-safe /etc/pam.d/sudo_local support; avoid editing /etc/pam.d/sudo directly.",
		})
	}

	switch {
	case d.PamTIDEnabled && d.PamWatchIDEnabled:
		report.Checks = append(report.Checks, AuditItem{
			Name:    "sudo_local_modules",
			Status:  "ok",
			Summary: fmt.Sprintf("/etc/pam.d/sudo_local enables both Touch ID (pam_tid.so) and Watch ID (pam_watchid.so): %s.", strings.Join(d.ActiveModules, ", ")),
		})
	case d.PamTIDEnabled:
		report.Checks = append(report.Checks, AuditItem{
			Name:    "sudo_local_modules",
			Status:  "ok",
			Summary: fmt.Sprintf("/etc/pam.d/sudo_local enables pam_tid.so (%s). On modern macOS with Apple Watch Auto Unlock enabled, pam_tid.so supports both Touch ID and Apple Watch sudo approval.", strings.Join(d.ActiveModules, ", ")),
		})
	case d.PamWatchIDEnabled:
		report.Checks = append(report.Checks, AuditItem{
			Name:        "sudo_local_modules",
			Status:      "ok",
			Summary:     fmt.Sprintf("/etc/pam.d/sudo_local enables pam_watchid.so (%s).", strings.Join(d.ActiveModules, ", ")),
			Remediation: "Consider also enabling Apple's built-in `auth sufficient pam_tid.so` as fallback.",
		})
	case d.SudoLocalExists:
		report.Checks = append(report.Checks, AuditItem{
			Name:        "sudo_local_modules",
			Status:      "warn",
			Summary:     "/etc/pam.d/sudo_local exists, but neither pam_tid.so nor pam_watchid.so is uncommented.",
			Remediation: "Run `spacepro apple watch-pam --plan` to inspect the exact diff and manual install commands.",
		})
	default:
		report.Checks = append(report.Checks, AuditItem{
			Name:        "sudo_local_modules",
			Status:      "warn",
			Summary:     "/etc/pam.d/sudo_local does not exist; sudo requires typing your password while wearing Space Pro.",
			Remediation: "Run `spacepro apple watch-pam --plan` to generate an update-safe /etc/pam.d/sudo_local plan and rollback steps.",
		})
	}

	if d.PamReattachEnabled {
		report.Checks = append(report.Checks, AuditItem{
			Name:    "tmux_reattach",
			Status:  "ok",
			Summary: "pam_reattach.so is configured in /etc/pam.d/sudo_local (Touch ID / Watch sudo also works inside tmux/screen).",
		})
	} else {
		report.Checks = append(report.Checks, AuditItem{
			Name:        "tmux_reattach",
			Status:      "info",
			Summary:     "pam_reattach.so not enabled (optional; only needed if you run sudo inside tmux/screen sessions).",
			Remediation: "Optional for tmux users: `brew install pam-reattach` and add `auth optional /opt/homebrew/lib/pam/pam_reattach.so` above `pam_tid.so`.",
		})
	}

	if showPlan {
		report.Plan = buildWatchPAMPlan(d, includeWatchID)
	}

	return report
}

func buildWatchPAMPlan(d pamAuditDetails, includeWatchID bool) *WatchPAMPlan {
	var lines []string
	lines = append(lines, "# sudo_local: local config file which survives system update and is included for sudo")
	lines = append(lines, "# Managed manually by user (generated by `spacepro apple watch-pam --plan`)")
	watchLib := d.PamWatchIDAvailable
	if includeWatchID {
		if watchLib == "" {
			watchLib = "/opt/homebrew/lib/pam/pam_watchid.so"
		}
		lines = append(lines, fmt.Sprintf("auth       sufficient     %s", watchLib))
	}
	lines = append(lines, "auth       sufficient     pam_tid.so")
	proposed := strings.Join(lines, "\n") + "\n"

	diff := buildSimpleUnifiedDiff(sudoLocalPath, d.SudoLocalRaw, proposed)

	backupCmd := "sudo cp -p /etc/pam.d/sudo_local \"/etc/pam.d/sudo_local.bak.$(date +%Y%m%d%H%M%S)\""
	rollbackCmd := "sudo mv /etc/pam.d/sudo_local.bak.<TIMESTAMP> /etc/pam.d/sudo_local"
	if !d.SudoLocalExists {
		backupCmd = "# No existing /etc/pam.d/sudo_local to back up (creating new update-safe include file)"
		rollbackCmd = "sudo rm -f /etc/pam.d/sudo_local"
	}

	var applyCmds []string
	if d.SudoLocalExists {
		applyCmds = append(applyCmds, backupCmd)
	}
	if !includeWatchID && d.TemplateExists && !d.SudoLocalExists {
		applyCmds = append(applyCmds,
			"sed 's/^#auth/auth/' /etc/pam.d/sudo_local.template | sudo tee /etc/pam.d/sudo_local >/dev/null",
			"sudo chmod 0444 /etc/pam.d/sudo_local && sudo chown root:wheel /etc/pam.d/sudo_local",
		)
	} else {
		var printfLines []string
		for _, l := range lines {
			printfLines = append(printfLines, l)
		}
		applyCmds = append(applyCmds,
			fmt.Sprintf("sudo tee /etc/pam.d/sudo_local >/dev/null <<'EOF'\n%sEOF", strings.Join(printfLines, "\n")+"\n"),
			"sudo chmod 0444 /etc/pam.d/sudo_local && sudo chown root:wheel /etc/pam.d/sudo_local",
		)
	}

	return &WatchPAMPlan{
		TargetPath:      sudoLocalPath,
		IncludeWatchID:  includeWatchID,
		WatchIDLibPath:  watchLib,
		ProposedContent: proposed,
		UnifiedDiff:     diff,
		BackupCommand:   backupCmd,
		ApplyCommands:   applyCmds,
		RollbackCommand: rollbackCmd,
		VerifyCommand:   "sudo -k && sudo -v",
		SafetyNote:      "Open a second terminal with `sudo -s` BEFORE editing /etc/pam.d/sudo_local so you can roll back immediately if needed. Never edit /etc/pam.d/sudo directly.",
	}
}

func buildSimpleUnifiedDiff(path, before, after string) string {
	beforeTrim := strings.TrimRight(strings.ReplaceAll(before, "\r", ""), "\n")
	afterTrim := strings.TrimRight(strings.ReplaceAll(after, "\r", ""), "\n")
	if beforeTrim == afterTrim {
		return "# No changes needed: /etc/pam.d/sudo_local already matches proposed content.\n"
	}

	var beforeLines, afterLines []string
	if beforeTrim != "" {
		beforeLines = strings.Split(beforeTrim, "\n")
	}
	if afterTrim != "" {
		afterLines = strings.Split(afterTrim, "\n")
	}

	var b strings.Builder
	fmt.Fprintf(&b, "--- %s (current)\n", path)
	fmt.Fprintf(&b, "+++ %s (proposed)\n", path)
	fmt.Fprintf(&b, "@@ -1,%d +1,%d @@\n", len(beforeLines), len(afterLines))
	for _, l := range beforeLines {
		fmt.Fprintf(&b, "-%s\n", l)
	}
	for _, l := range afterLines {
		fmt.Fprintf(&b, "+%s\n", l)
	}
	return b.String()
}

func renderWatchPAMHuman(w io.Writer, r WatchPAMReport, color bool) {
	cli.PrintHeader(w, "macOS Apple Watch / Touch ID sudo_local PAM Audit (Read-Only)", color)
	cli.PrintKV(w, "Platform", r.Platform)
	cli.PrintKV(w, "Mode", "read-only (never executes sudo)")
	cli.PrintKV(w, "sudo_local Exists", fmt.Sprintf("%t", r.SudoLocalExists))
	cli.PrintKV(w, "pam_tid.so", fmt.Sprintf("%t", r.PamTIDEnabled))
	cli.PrintKV(w, "pam_watchid.so", fmt.Sprintf("%t", r.PamWatchIDEnabled))
	if r.PamWatchIDAvailable != "" {
		cli.PrintKV(w, "pam_watchid Library", r.PamWatchIDAvailable)
	}
	fmt.Fprintln(w)

	rows := make([][]string, 0, len(r.Checks))
	for _, c := range r.Checks {
		rows = append(rows, []string{cli.Badge(c.Status, color), c.Name, c.Summary})
	}
	cli.PrintTable(w, []string{"STATUS", "CHECK", "SUMMARY"}, rows)

	for _, c := range r.Checks {
		if c.Remediation != "" && c.Status != "ok" {
			cli.PrintHint(w, c.Name+": "+c.Remediation, color)
		}
	}

	if r.Plan != nil {
		fmt.Fprintln(w)
		cli.PrintHeader(w, "Manual Remediation Plan (/etc/pam.d/sudo_local)", color)
		fmt.Fprint(w, r.Plan.UnifiedDiff)
		fmt.Fprintln(w)
		cli.PrintKV(w, "Backup", r.Plan.BackupCommand)
		for i, cmd := range r.Plan.ApplyCommands {
			cli.PrintKV(w, fmt.Sprintf("Apply [%d]", i+1), cmd)
		}
		cli.PrintKV(w, "Verify", r.Plan.VerifyCommand)
		cli.PrintKV(w, "Rollback", r.Plan.RollbackCommand)
		cli.PrintHint(w, r.Plan.SafetyNote, color)
	}
	fmt.Fprintln(w)
	cli.PrintHint(w, r.SecurityNote, color)
}
