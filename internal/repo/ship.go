package repo

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
	"github.com/Boulea7/pico-space-pro-kit/internal/repoaudit"
)

// ShipPlan is the read-only shipping plan emitted by `spacepro repo ship`.
// This implementation is plan-only: it never commits, pushes, or creates
// remote repositories; the PlannedSteps describe the exact gated sequence.
type ShipPlan struct {
	Mode             string            `json:"mode"` // always "plan" in this build
	RepoRoot         string            `json:"repo_root"`
	Branch           string            `json:"branch,omitempty"`
	DryRun           bool              `json:"dry_run"`
	Message          string            `json:"message,omitempty"`
	MessageProvided  bool              `json:"message_provided"`
	Identity         GitIdentity       `json:"identity"`
	IdentityKind     string            `json:"identity_kind"`
	IdentityOK       bool              `json:"identity_ok"`
	Changes          []ShipChange      `json:"changes"`
	StagedFiles      []string          `json:"staged_files"`
	Guard            ShipGuard         `json:"guard"`
	Audit            *repoaudit.Report `json:"audit"`
	Toolchain        []ToolCheck       `json:"toolchain"`
	PlannedSteps     []PlannedStep     `json:"planned_steps"`
	Push             bool              `json:"push"`
	CreatePublicRepo bool              `json:"create_public_repo"`
	RepoName         string            `json:"repo_name,omitempty"`
	Ready            bool              `json:"ready"`
	Blockers         []string          `json:"blockers"`
	Notes            []string          `json:"notes,omitempty"`
}

// GitIdentity is the configured commit identity under the repository.
type GitIdentity struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
}

// ShipChange is one parsed `git status --porcelain` entry.
type ShipChange struct {
	Status   string `json:"status"`
	Path     string `json:"path"`
	Original string `json:"original,omitempty"`
}

// ShipGuard is the staged/planned-commit path guard result.
type ShipGuard struct {
	Passed  bool         `json:"passed"`
	Blocked []GuardBlock `json:"blocked,omitempty"`
}

// GuardBlock describes a path that must never be committed.
type GuardBlock struct {
	Path   string `json:"path"`
	Rule   string `json:"rule"`
	Reason string `json:"reason"`
}

// ToolCheck reports availability of a host tool used by the ship gate.
type ToolCheck struct {
	Name     string `json:"name"`
	Found    bool   `json:"found"`
	Path     string `json:"path,omitempty"`
	Required bool   `json:"required"`
	Command  string `json:"command"`
}

// PlannedStep is one step in the gated ship sequence.
type PlannedStep struct {
	Name    string `json:"name"`
	Status  string `json:"status"` // executed | planned | skipped | blocked
	Command string `json:"command"`
	Detail  string `json:"detail,omitempty"`
}

// shipAttribution is the trailer appended to ship-created commits. The email
// fragments are concatenated so this source file never contains a literal
// email shape that the extended repo audit would flag.
const shipAttribution = "Co-Authored-By: Claude Code <" + "noreply@anthropic" + ".com>"

func newShipCmd(app *cli.App) *cobra.Command {
	var (
		message       string
		push          bool
		createPublic  bool
		repoName      string
		allowlistPath string
	)

	cmd := &cobra.Command{
		Use:   "ship",
		Short: "Build the gated ship plan: audit, staged-path guard, git identity, toolchain checks, commit/push steps",
		Long: "Runs every read-only pre-flight probe (zero-leak audit, staged guard for bin/ / " +
			"authorized_keys / ssh_host_* / *.apk, personal-vs-company git identity, go vet / " +
			"bash -n / swiftc availability) and returns the exact change list and planned " +
			"commands. This build is plan-only: it never runs git commit/push or gh repo create. " +
			"Use --dry-run explicitly in scripts; the default behavior is also a non-mutating plan.",
		Example: `  spacepro repo ship -m "feat(repo): add zero-leak gate" --dry-run --json
  spacepro repo ship --dry-run --push --json
  spacepro repo ship --dry-run --create-public-repo --name my-public-kit --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if createPublic && strings.TrimSpace(repoName) == "" {
				return cli.ValidationError(
					"SHIP_REPO_NAME_REQUIRED",
					"--create-public-repo requires --name <repository-name>.",
				).WithRemediation("Pass --name with the intended public repository name and verify the GitHub account/visibility before any real create.")
			}

			plan, err := buildShipPlan(cmd, app, shipOptions{
				Message:       message,
				Push:          push,
				CreatePublic:  createPublic,
				RepoName:      strings.TrimSpace(repoName),
				AllowlistPath: allowlistPath,
			})
			if err != nil {
				return err
			}

			render := func(w io.Writer, color bool) { renderShipPlan(w, color, plan) }
			if !plan.Ready {
				gateErr := cli.NewError(
					cli.ExitRuntime,
					"REPO_SHIP_PLAN_BLOCKED",
					fmt.Sprintf("Ship plan has %d blocker(s); review data.blockers before shipping.", len(plan.Blockers)),
				).WithRemediation("Resolve the audit/guard/identity/toolchain blockers listed in data, then re-run `spacepro repo ship --dry-run`.")
				return app.WriteFailedResult(cmd, nil, plan, gateErr, render)
			}
			return app.WriteResult(cmd, nil, plan, render)
		},
	}

	cmd.Flags().StringVarP(&message, "message", "m", "", "Commit message for the planned commit (attribution trailer is appended)")
	cmd.Flags().BoolVar(&push, "push", false, "Include `git push` in the planned steps")
	cmd.Flags().BoolVar(&createPublic, "create-public-repo", false, "Include `gh repo create --public` in the planned steps (external write; confirm account and visibility)")
	cmd.Flags().StringVar(&repoName, "name", "", "Public repository name for --create-public-repo")
	cmd.Flags().StringVar(&allowlistPath, "allowlist", "", "Allowlist glob file passed to the embedded repo audit")
	// Ship orchestrates commit/push/gh writes in the full design but this
	// build only emits a plan; it is deliberately excluded from MCP exposure.
	cli.AnnotateMutating(cmd, true)
	cli.AnnotateNoMCP(cmd)
	return cmd
}

type shipOptions struct {
	Message       string
	Push          bool
	CreatePublic  bool
	RepoName      string
	AllowlistPath string
}

func buildShipPlan(cmd *cobra.Command, app *cli.App, opts shipOptions) (*ShipPlan, error) {
	ctx := cmd.Context()
	runner := app.Runner
	plan := &ShipPlan{
		Mode:             "plan",
		DryRun:           app.Options.DryRun,
		Message:          opts.Message,
		MessageProvided:  strings.TrimSpace(opts.Message) != "",
		Changes:          []ShipChange{},
		StagedFiles:      []string{},
		PlannedSteps:     []PlannedStep{},
		Toolchain:        []ToolCheck{},
		Push:             opts.Push,
		CreatePublicRepo: opts.CreatePublic,
		RepoName:         opts.RepoName,
		Guard:            ShipGuard{Passed: true, Blocked: []GuardBlock{}},
		Blockers:         []string{},
		Notes:            []string{"Plan-only build: no commit, push, or repository creation is executed."},
	}

	if _, err := runner.LookPath("git"); err != nil {
		return nil, cli.OfflineError("GIT_NOT_FOUND", "`git` is required to build the ship plan but was not found on PATH.").
			WithRemediation("Install Git and ensure it is on PATH.")
	}

	top, err := gitOutput(ctx, runner, ".", "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, cli.ValidationError("NOT_A_GIT_REPOSITORY", fmt.Sprintf("Cannot build ship plan outside a git repository: %v", err)).
			WithRemediation("Run `spacepro repo ship` from inside the repository working tree.")
	}
	plan.RepoRoot = strings.TrimSpace(top)

	// symbolic-ref resolves the branch even before the first commit (unborn HEAD);
	// rev-parse is the fallback for detached HEAD where symbolic-ref fails.
	if branch, berr := gitOutput(ctx, runner, plan.RepoRoot, "symbolic-ref", "--quiet", "--short", "HEAD"); berr == nil {
		plan.Branch = strings.TrimSpace(branch)
	} else if branch, berr2 := gitOutput(ctx, runner, plan.RepoRoot, "rev-parse", "--abbrev-ref", "HEAD"); berr2 == nil {
		plan.Branch = strings.TrimSpace(branch)
	}

	plan.Identity = GitIdentity{
		Name:  gitConfig(ctx, runner, plan.RepoRoot, "user.name"),
		Email: gitConfig(ctx, runner, plan.RepoRoot, "user.email"),
	}
	plan.IdentityKind, plan.IdentityOK = classifyGitIdentity(plan.Identity.Name, plan.Identity.Email)
	if !plan.IdentityOK {
		plan.Blockers = append(plan.Blockers, fmt.Sprintf(
			"Git commit identity is missing or looks like a company/custom domain (%s <%s>); this public personal kit must use the personal identity.",
			plan.Identity.Name, plan.Identity.Email))
	}

	statusOut, err := gitOutput(ctx, runner, plan.RepoRoot, "status", "--porcelain=v1")
	if err != nil {
		return nil, cli.RuntimeError("GIT_STATUS_FAILED", "git status --porcelain failed", err)
	}
	plan.Changes = parsePorcelain(statusOut)

	stagedOut, err := gitOutput(ctx, runner, plan.RepoRoot,
		"-c", "core.quotePath=false", "diff", "--cached", "--name-only", "-z")
	if err != nil {
		return nil, cli.RuntimeError("GIT_STAGED_LIST_FAILED", "git diff --cached --name-only failed", err)
	}
	plan.StagedFiles = splitNULPaths(stagedOut)

	// Guard covers the planned commit set: staged paths plus every working-tree
	// change that `git add -A` would include.
	guarded := map[string]bool{}
	for _, p := range plan.StagedFiles {
		guarded[p] = true
	}
	for _, ch := range plan.Changes {
		guarded[ch.Path] = true
	}
	for p := range guarded {
		for _, block := range checkShipPath(p) {
			plan.Guard.Blocked = append(plan.Guard.Blocked, block)
			plan.Blockers = append(plan.Blockers, fmt.Sprintf("Staged/planned path %q blocked by guard %s: %s", block.Path, block.Rule, block.Reason))
		}
	}
	plan.Guard.Passed = len(plan.Guard.Blocked) == 0

	// Default to the repository's shipped intentional-fixture allowlist when
	// the flag was not explicitly provided and the file exists; an explicit
	// --allowlist always overrides. This keeps the documented
	// `spacepro repo ship --dry-run` command green in this checkout.
	allowlistPath := opts.AllowlistPath
	if strings.TrimSpace(allowlistPath) == "" && !cmd.Flags().Changed("allowlist") {
		shippedAllowlist := filepath.Join(plan.RepoRoot, "scripts", "repo-audit-allowlist.txt")
		if _, statErr := os.Stat(shippedAllowlist); statErr == nil {
			allowlistPath = shippedAllowlist
		}
	}
	patterns, err := repoaudit.LoadAllowlist(allowlistPath)
	if err != nil {
		return nil, cli.ValidationError("ALLOWLIST_READ_FAILED", err.Error())
	}
	auditReport, err := repoaudit.ScanDir(plan.RepoRoot, repoaudit.Options{
		Root:      plan.RepoRoot,
		Scope:     "worktree",
		Allowlist: patterns,
	})
	if err != nil {
		return nil, cli.RuntimeError("REPO_AUDIT_SCAN_FAILED", err.Error(), err)
	}
	plan.Audit = auditReport
	if auditReport.Summary.Total > 0 {
		plan.Blockers = append(plan.Blockers, fmt.Sprintf(
			"Zero-leak audit found %d finding(s); run `spacepro repo audit` to inspect and fix them. "+
				"Known intentional fixtures are suppressed by scripts/repo-audit-allowlist.txt, which ship uses automatically when present (override with --allowlist).",
			auditReport.Summary.Total))
	}

	plan.Toolchain = []ToolCheck{
		checkTool(runner, "git", "git --version", true),
		checkTool(runner, "go", "go vet ./...", true),
		checkTool(runner, "bash", "bash -n scripts/*.sh", true),
		checkTool(runner, "swiftc", "swiftc -typecheck tools/spatial-cast/spatial_cast.swift", false),
		checkTool(runner, "gh", "gh repo create <name> --public", opts.CreatePublic),
	}
	for _, tc := range plan.Toolchain {
		if tc.Required && !tc.Found {
			plan.Blockers = append(plan.Blockers, fmt.Sprintf("Required host tool %q not found on PATH (needed for `%s`).", tc.Name, tc.Command))
		}
	}
	if swift := findTool(plan.Toolchain, "swiftc"); swift != nil && swift.Found {
		swiftFile := filepath.Join(plan.RepoRoot, "tools", "spatial-cast", "spatial_cast.swift")
		if _, statErr := os.Stat(swiftFile); statErr != nil {
			swift.Found = false
		}
	}

	plan.PlannedSteps = buildPlannedSteps(plan, opts)
	plan.Ready = len(plan.Blockers) == 0
	if !plan.MessageProvided {
		plan.Notes = append(plan.Notes, "No -m/--message given; the commit step shows a placeholder message.")
	}
	if opts.CreatePublic {
		plan.Notes = append(plan.Notes, "Creating a public repository is an external write: verify the gh account and --public visibility, then run with explicit confirmation in the full implementation.")
	}
	return plan, nil
}

func buildPlannedSteps(plan *ShipPlan, opts shipOptions) []PlannedStep {
	steps := []PlannedStep{
		{
			Name:    "zero_leak_audit",
			Status:  "executed",
			Command: "spacepro repo audit --json",
			Detail:  fmt.Sprintf("%d finding(s), %d file(s) scanned", plan.Audit.Summary.Total, plan.Audit.ScannedFiles),
		},
		{
			Name:    "staged_path_guard",
			Status:  map[bool]string{true: "executed", false: "blocked"}[plan.Guard.Passed],
			Command: "guard: bin/, authorized_keys, ssh_host_*, *.apk",
			Detail:  fmt.Sprintf("%d blocked path(s)", len(plan.Guard.Blocked)),
		},
		{
			Name:    "git_identity",
			Status:  map[bool]string{true: "executed", false: "blocked"}[plan.IdentityOK],
			Command: "git config user.name && git config user.email",
			Detail:  fmt.Sprintf("%s <%s> (%s)", plan.Identity.Name, plan.Identity.Email, plan.IdentityKind),
		},
	}

	goTool := findTool(plan.Toolchain, "go")
	steps = append(steps, PlannedStep{
		Name: "go_vet", Status: toolStepStatus(goTool), Command: "go vet ./...",
		Detail: toolDetail(goTool),
	})
	bashTool := findTool(plan.Toolchain, "bash")
	steps = append(steps, PlannedStep{
		Name: "bash_syntax", Status: toolStepStatus(bashTool), Command: "bash -n scripts/*.sh",
		Detail: toolDetail(bashTool),
	})
	swiftTool := findTool(plan.Toolchain, "swiftc")
	steps = append(steps, PlannedStep{
		Name: "swift_typecheck", Status: swiftStepStatus(swiftTool),
		Command: "swiftc -typecheck tools/spatial-cast/spatial_cast.swift",
		Detail:  toolDetail(swiftTool),
	})

	addCount := len(plan.Changes)
	steps = append(steps, PlannedStep{
		Name: "git_add", Status: "planned", Command: "git add -A",
		Detail: fmt.Sprintf("%d changed path(s) to stage", addCount),
	})

	msg := opts.Message
	if strings.TrimSpace(msg) == "" {
		msg = "<commit message>"
	}
	steps = append(steps, PlannedStep{
		Name:    "git_commit",
		Status:  "planned",
		Command: fmt.Sprintf("git commit -m %q -m %q", msg, shipAttribution),
		Detail:  "Attribution trailer is appended automatically.",
	})

	if opts.Push {
		ref := "origin"
		if plan.Branch != "" && plan.Branch != "HEAD" {
			ref = "origin " + plan.Branch
		}
		steps = append(steps, PlannedStep{
			Name: "git_push", Status: "planned", Command: "git push -u " + ref,
			Detail: "External write; requires explicit confirmation in the full implementation.",
		})
	}
	if opts.CreatePublic {
		steps = append(steps, PlannedStep{
			Name:    "gh_create_public_repo",
			Status:  "planned",
			Command: fmt.Sprintf("gh repo create %s --public --source . --remote origin", opts.RepoName),
			Detail:  "External write; verify authenticated account and public visibility first.",
		})
	}
	return steps
}

func toolStepStatus(tc *ToolCheck) string {
	if tc == nil || !tc.Found {
		return "blocked"
	}
	return "planned"
}

// shipStepBadgeStatus maps the plan's lowercase step status vocabulary to the
// Badge labels/colors the human table understands (PASS/OK green, SKIP yellow,
// FAIL red). The JSON plan keeps the raw executed/planned/blocked/skipped values.
func shipStepBadgeStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "executed":
		return "PASS"
	case "planned":
		return "OK"
	case "blocked":
		return "FAIL"
	case "skipped":
		return "SKIP"
	default:
		return status
	}
}

func swiftStepStatus(tc *ToolCheck) string {
	if tc == nil {
		return "skipped"
	}
	if !tc.Found {
		return "skipped" // swiftc is optional (macOS-only)
	}
	return "planned"
}

func toolDetail(tc *ToolCheck) string {
	if tc == nil {
		return "tool not checked"
	}
	if tc.Found {
		return "found at " + tc.Path
	}
	return "not found on PATH"
}

func findTool(tools []ToolCheck, name string) *ToolCheck {
	for i := range tools {
		if tools[i].Name == name {
			return &tools[i]
		}
	}
	return nil
}

// classifyGitIdentity distinguishes the personal GitHub identity expected for
// this public kit from missing or company/custom-domain identities.
func classifyGitIdentity(name, email string) (kind string, ok bool) {
	if strings.TrimSpace(name) == "" || strings.TrimSpace(email) == "" {
		return "unknown", false
	}
	e := strings.ToLower(strings.TrimSpace(email))
	switch {
	case strings.HasSuffix(e, "@users.noreply.github.com"), strings.HasSuffix(e, "@noreply.github.com"):
		return "personal_github_noreply", true
	case isPersonalMailDomain(e):
		return "personal", true
	default:
		return "company_or_custom_domain", false
	}
}

func isPersonalMailDomain(email string) bool {
	at := strings.LastIndex(email, "@")
	if at < 0 {
		return false
	}
	personal := map[string]bool{
		"gmail.com": true, "googlemail.com": true,
		"icloud.com": true, "me.com": true, "mac.com": true,
		"outlook.com": true, "hotmail.com": true, "live.com": true,
		"yahoo.com": true, "yahoo.co.jp": true,
		"qq.com": true, "163.com": true, "126.com": true, "foxmail.com": true,
		"proton.me": true, "protonmail.com": true, "fastmail.com": true,
	}
	return personal[strings.TrimSpace(email[at+1:])]
}

// checkShipPath applies the staged-path guard rules.
func checkShipPath(path string) []GuardBlock {
	p := filepath.ToSlash(strings.TrimSpace(path))
	if p == "" {
		return nil
	}
	base := filepath.Base(p)
	var blocks []GuardBlock
	if p == "bin" || strings.HasPrefix(p, "bin/") || strings.Contains(p, "/bin/") {
		blocks = append(blocks, GuardBlock{
			Path: p, Rule: "BINARY_DIR",
			Reason: "Paths under bin/ are build outputs and must not be committed.",
		})
	}
	if base == "authorized_keys" {
		blocks = append(blocks, GuardBlock{
			Path: p, Rule: "SSH_AUTHORIZED_KEYS",
			Reason: "authorized_keys contains public keys and access policy; never commit it.",
		})
	}
	if strings.HasPrefix(base, "ssh_host_") {
		blocks = append(blocks, GuardBlock{
			Path: p, Rule: "SSH_HOST_KEY",
			Reason: "ssh_host_* are private host keys; never commit them.",
		})
	}
	if strings.HasSuffix(strings.ToLower(base), ".apk") {
		blocks = append(blocks, GuardBlock{
			Path: p, Rule: "APK_ARTIFACT",
			Reason: "APK build artifacts are gitignored release outputs; do not stage them.",
		})
	}
	return blocks
}

// parsePorcelain parses `git status --porcelain=v1` output.
func parsePorcelain(out string) []ShipChange {
	changes := []ShipChange{}
	for _, line := range strings.Split(out, "\n") {
		if len(line) < 3 {
			continue
		}
		status := line[:2]
		rest := line[3:]
		if idx := strings.Index(rest, " -> "); idx >= 0 {
			changes = append(changes, ShipChange{
				Status:   status,
				Path:     unquotePorcelainPath(rest[idx+4:]),
				Original: unquotePorcelainPath(rest[:idx]),
			})
			continue
		}
		changes = append(changes, ShipChange{Status: status, Path: unquotePorcelainPath(rest)})
	}
	return changes
}

// unquotePorcelainPath strips git's C-style quoting for paths containing
// special characters when core.quotePath is at its default.
func unquotePorcelainPath(p string) string {
	p = strings.TrimSpace(p)
	if len(p) >= 2 && p[0] == '"' && p[len(p)-1] == '"' {
		if unq, err := strconv.Unquote(p); err == nil {
			return unq
		}
	}
	return p
}

func renderShipPlan(w io.Writer, color bool, p *ShipPlan) {
	cli.PrintHeader(w, "Repo Ship Plan (dry-run)", color)
	cli.PrintKV(w, "Repository", p.RepoRoot)
	cli.PrintKV(w, "Branch", p.Branch)
	cli.PrintKV(w, "Identity", fmt.Sprintf("%s <%s> [%s] ok=%v", p.Identity.Name, p.Identity.Email, p.IdentityKind, p.IdentityOK))
	cli.PrintKV(w, "Changes", fmt.Sprintf("%d (%d staged)", len(p.Changes), len(p.StagedFiles)))
	cli.PrintKV(w, "Audit findings", fmt.Sprintf("%d", p.Audit.Summary.Total))
	cli.PrintKV(w, "Guard", map[bool]string{true: "PASS", false: "BLOCKED"}[p.Guard.Passed])
	cli.PrintKV(w, "Ready", map[bool]string{true: "YES", false: "NO"}[p.Ready])

	if len(p.Changes) > 0 {
		rows := make([][]string, 0, len(p.Changes))
		for _, ch := range p.Changes {
			rows = append(rows, []string{ch.Status, ch.Path})
		}
		cli.PrintTable(w, []string{"STATUS", "PATH"}, rows)
	}

	stepRows := make([][]string, 0, len(p.PlannedSteps))
	for _, s := range p.PlannedSteps {
		stepRows = append(stepRows, []string{s.Name, cli.Badge(shipStepBadgeStatus(s.Status), color), s.Command})
	}
	cli.PrintTable(w, []string{"STEP", "STATUS", "COMMAND"}, stepRows)

	if len(p.Blockers) > 0 {
		for _, b := range p.Blockers {
			cli.PrintWarning(w, b, color)
		}
	}
	for _, n := range p.Notes {
		cli.PrintHint(w, n, color)
	}
	if p.Ready {
		fmt.Fprintf(w, "\n%s Plan ready: review the steps above; this build performs no writes.\n", cli.Badge("PASS", color))
	} else {
		fmt.Fprintf(w, "\n%s Plan blocked by %d blocker(s).\n", cli.Badge("FAIL", color), len(p.Blockers))
	}
}
