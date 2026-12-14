# Repository Zero-Leak Gate: `spacepro repo audit`, `spacepro redact`, `spacepro repo ship`

Public repositories of PICO ecosystem work are scanned before every push for device
serials, private/Tailscale IPs, key material, tokens, Wi-Fi credentials, local home
paths, email addresses and phone numbers. This document describes the native Go gate
that replaces the long ad-hoc `sed`/`grep` one-liners and shares its rule set with the
Envelope redactor in `internal/cli/redact.go`.

The implementation lives in:

- `internal/repoaudit/` — rule table, line scanner, directory walk, allowlist, streaming redactor.
- `internal/repo/` — the `repo audit` / `repo ship` Cobra commands and the top-level `redact` filter.
- `scripts/zero-leak-audit.sh` — the original grep gate; it delegates to `bin/spacepro repo audit`
  when a built binary exists and otherwise runs its self-contained five-pattern fallback.
- `scripts/repo-audit-allowlist.txt` — this repository's allowlist of intentional fixtures and
  canonical pattern files.

## `spacepro repo audit`

```bash
# Scan a directory (default: current directory), human report on stdout.
spacepro repo audit .

# Machine-readable Envelope; hits are carried in data.hits with ok=false and exit 1.
spacepro repo audit . --json

# Scan only the git index (secrets added with `git add`, even if the worktree changed).
# The allowlist is applied to staged paths too; pass it whenever the repo ships one.
spacepro repo audit --staged --allowlist scripts/repo-audit-allowlist.txt

# In --staged mode the optional path scopes the index listing to that directory
# (a pathspec relative to the git toplevel); without it the whole index is scanned.
spacepro repo audit ./src --staged --json

# Suppress known intentional fixtures via glob patterns (one per line).
spacepro repo audit . --allowlist scripts/repo-audit-allowlist.txt
```

Output contract for each hit:

```json
{
  "file": "src/notes.txt",
  "line": 12,
  "rule": "pico_serial",
  "severity": "high",
  "description": "PICO Space Pro device serial",
  "redacted_snippet": "device serial is <REDACTED_SERIAL>"
}
```

The command never echoes the raw matched line: `redacted_snippet` is masked by the same
rule set, and the Envelope layer applies `cli.RedactValue` as a second pass. Exit codes:

| Exit | Meaning |
| :---: | :--- |
| `0` | No findings |
| `1` | Findings present (`REPO_AUDIT_FINDINGS`, CI-friendly gate failure) |
| `2` | Invalid path, unreadable allowlist, or bad arguments |
| `3` | `--staged` requested but `git` is missing (`GIT_NOT_FOUND`) |

`--staged` invokes only read-only git probes (`rev-parse --show-toplevel`,
`rev-parse --show-prefix`, `diff --cached --name-only -z` with
`core.quotePath=false`, a `--diff-filter=U` unmerged check, and streaming
`show :<path>` blobs) through the shared `cli.CommandRunner` abstraction; it
never mutates the index. Paths are NUL-delimited and unquoted, so names with
non-ASCII characters, quotes, backslashes or newlines decode exactly and the
matching `git show :<path>` always addresses the real index entry. A staged
blob that cannot be read (or an unmerged/conflicted index) fails the gate with
a non-zero exit instead of being skipped. Binary blobs (NUL in the first 512
bytes) are counted as skipped and not rule-scanned, matching `git grep
--cached -I`. The working-tree walk skips `.git` (including the worktree
`.git` pointer file), `node_modules` and `build`, does not follow symlinks,
and skips binary files (NUL sniff, equivalent to `grep -I`).

### Rule ids

| Rule id | Severity | Matches |
| :--- | :---: | :--- |
| `private_key_marker` | high | PEM private-key block begin markers of the form `BEGIN <type> PRIVATE KEY` with `<type>` one of `RSA` / `OPENSSH` / `EC` / `DSA` / `ENCRYPTED` (PKCS#8 encrypted blocks), or no type prefix for the bare PKCS#8 form |
| `ssh_public_key` | high | `ssh-ed25519` / `ssh-rsa` / `ecdsa-...` public key lines |
| `pico_serial` | high | `PB3110` + 6+ alphanumerics (PICO Space Pro serial prefix) |
| `bearer_token` | high | `Bearer <credential>` headers |
| `token_prefix` | high | Known token prefixes: GitHub `ghp…` / `gho…` / `github_pat…`, Tailscale `tskey…`, and `sk-…` API keys (the compiled regex enforces the full prefix plus secret body) |
| `internal_url` | high | Internal corporate document URLs |
| `tailscale_cgnat_ip` | high | Tailscale CGNAT IPv4 `/10` block |
| `rfc1918_ip` | high | RFC 1918 IPv4 (`10/8`, `172.16/12`, `192.168/16`) |
| `ipv6_private` | medium | IPv6 ULA (`fc00::/7`) and link-local (`fe80::`) |
| `personal_path` | medium | Absolute `/Users/<name>/...` home paths |
| `email_address` | medium | Email addresses |
| `phone_cn_mobile` | medium | Chinese mainland mobile numbers (`1[3-9]` + 9 digits) |
| `wifi_credential` | high | `password` / `psk` / `passphrase` assignments with a 6+ char value |

The core rows reuse the compiled rules from `internal/cli/redact.go`
(`cli.DefaultRedactionRules()`), so Envelope redaction and the audit gate cannot drift.
Rule patterns in source are assembled from concatenated fragments so the scanner does not
flag the rule definitions themselves.

### Allowlist file

Each non-comment line is a glob matched against the audit root-relative path; patterns
without `/` also match the file base name. Blank lines and `#` comments are ignored.
The repository ships `scripts/repo-audit-allowlist.txt` for files that intentionally contain
fictional fixtures (unit tests) or the canonical scanner patterns (`scripts/zero-leak-audit.sh`,
and the embedded sshd OpenSSH keepalive protocol constant).

### Hook and `make` integration

```bash
# .git/hooks/pre-push (or a husky/lint-staged equivalent)
#!/usr/bin/env bash
set -euo pipefail
spacepro repo audit --allowlist scripts/repo-audit-allowlist.txt
spacepro repo audit --staged --allowlist scripts/repo-audit-allowlist.txt
```

The same `--allowlist` file is honored by the staged scan (patterns match
toplevel-relative staged paths), so intentional fixtures that are part of the
index do not fail the hook.

`make audit` runs `scripts/zero-leak-audit.sh`; after `make build` the script uses the
native Go gate automatically. CI runs the same script in the docs/security job.

## `spacepro redact`

A streaming stdin/file to stdout filter with the extended rule set:

```bash
# Pipe any log through it (replaces ad-hoc sed token masking).
cat device-log.txt | spacepro redact > device-log.redacted.txt

# Redact a file to stdout.
spacepro redact ./capture.log

# Explicit stdin marker.
some-command | spacepro redact -

# Machine form: Envelope with the redacted document in data.output.
# Adjacent quoted fragments concatenate in bash/zsh; the assembled value matches
# the serial rule while the documented source line itself stays split.
echo "serial=PB3110""QAFAKE001" | spacepro redact --json
# -> data.output contains: serial=<REDACTED_SERIAL>

# Inline string (useful from MCP callers whose stdin is empty).
# Splitting the prefix across adjacent quotes keeps this doc source free of a
# literal token prefix; bash concatenates the fragments at runtime.
spacepro redact --text "token=gh""p_QaFakeTokenValue123456" --json
# -> data.output contains: token=<REDACTED_TOKEN>

# Without --json, --text is a plain-text filter too (stdout is the redacted string).
spacepro redact --text "serial=PB3110""QAFAKE001"
# -> serial=<REDACTED_SERIAL>
```

In default mode the command writes plain redacted text directly to stdout (no Envelope),
so it composes with pipes and redirects; this applies to stdin/FILE and to `--text` without
`--json`. The streaming reader is line-oriented but keeps PEM block state: a private-key
block is replaced wholesale by one `<REDACTED_PRIVATE_KEY>` marker and its base64 body
lines are suppressed, including a truncated block that never reaches its END marker.
`--json` reads the full input and returns
`{source, input_bytes, output_bytes, rules, output}` through the standard Envelope;
whole-document redaction applies the same PEM block collapse (complete or truncated)
before the shared rule set.

`redact` is annotated read-only (`safe`) and is exposed as the MCP tool
`spacepro_redact`; MCP callers pass a file via the `args` array or the `text` flag.

## `spacepro repo ship --dry-run`

The shipping orchestrator is implemented as a **plan-only** command in this revision: it
performs every read-only pre-flight probe and returns the exact change list and planned
commands, but never runs `git commit`, `git push`, or `gh repo create`.

```bash
# In this repository ship automatically uses scripts/repo-audit-allowlist.txt
# when --allowlist is not passed and that file exists; pass it explicitly elsewhere.
spacepro repo ship --dry-run -m "feat(repo): add zero-leak gate" --json
spacepro repo ship --dry-run --allowlist scripts/repo-audit-allowlist.txt --push --json
spacepro repo ship --dry-run --create-public-repo --name <public-repo-name> --json
```

The plan (`data` in the Envelope) contains:

- `repo_root`, `branch` (from `git rev-parse`).
- `identity` / `identity_kind` / `identity_ok`: `git config user.name/email` classified as
  `personal_github_noreply`, `personal` (common personal mail domains), or
  `company_or_custom_domain` (a blocker for this public personal kit).
- `changes` from `git status --porcelain=v1` (including rename pairs) and `staged_files`.
- `guard` result for the planned commit set. The path guard blocks:
  - anything under a `bin/` directory (`BINARY_DIR`),
  - basename `authorized_keys` (`SSH_AUTHORIZED_KEYS`),
  - basenames prefixed `ssh_host_` (`SSH_HOST_KEY`),
  - `*.apk` artifacts (`APK_ARTIFACT`).
- `audit`: the full `repo audit` report. When `--allowlist` is omitted and
  `<repo_root>/scripts/repo-audit-allowlist.txt` exists, ship uses it
  automatically; an explicit `--allowlist` overrides the default.
- `toolchain`: `git`/`go`/`bash` required, `swiftc` and `gh` optional/contextual, via
  `CommandRunner.LookPath`.
- `planned_steps`: ordered `zero_leak_audit` (executed), `staged_path_guard` (executed),
  `git_identity` (executed), `go_vet` (`go vet ./...`), `bash_syntax`
  (`bash -n scripts/*.sh`), `swift_typecheck` (when the Swift cast tool exists),
  `git_add` (`git add -A`), `git_commit` (message plus the
  `Co-Authored-By` trailer), and optionally `git_push` / `gh_create_public_repo`.
- `ready` and `blockers`. When any blocker exists the command exits `1` with
  `REPO_SHIP_PLAN_BLOCKED` and still returns the full plan as `data`.

`repo ship` is annotated `high_risk` (requires confirmation in the full design) and
explicitly excluded from MCP exposure (`spacepro_repo_ship` does not appear in
`mcp tools` or the stdio MCP catalog). External writes (`push`, `gh repo create --public`)
remain CLI-only and require explicit account/visibility verification plus `--confirm` in
later revisions.

## Testing and safety notes

- Unit tests live in `internal/repoaudit/repoaudit_test.go` and `internal/repo/repo_test.go`;
  they use `cli.FakeRunner` for all git interaction and `t.TempDir()` fixtures. No test
  touches the connected headset or any real device.
- Every "secret" sample is obviously fictional and assembled from string fragments
  (`"PB" + "3110" + ...`) so the repository zero-leak scanners do not flag test sources.
- Verification commands: `go vet ./...`, `go test -race ./...`, `bash -n scripts/*.sh`,
  and `./scripts/zero-leak-audit.sh`.
