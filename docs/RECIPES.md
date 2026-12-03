# Recipe Library & Offline Docs Search · 配方库与离线文档检索

`spacepro recipe` turns verified, repeatable workflows into declarative YAML
sequences that agents and humans can discover, preview, and run with one
command. `spacepro docs search` provides offline full-text search over the same
repository's Markdown knowledge base. Both are read-first, MCP-aware, and
built into the static binary.

`spacepro recipe` 把已验证的工作流固化为 `recipes/*.yaml` 声明式命令序列；
`spacepro docs search` 在随二进制打包的 `docs/` 与 `skills/` Markdown 中做
离线全文检索。两者都遵循统一 Envelope、确定性退出码与安全分级契约。

## Quick Start · 快速开始

```bash
# List the built-in recipe library (JSON for agents)
spacepro recipe list --json
spacepro recipe list --tag wireless

# Inspect one recipe: resolved command paths, tiers and parameters (no execution)
spacepro recipe show device-health-check --json

# Always preview the resolved plan first (no subprocess is spawned)
spacepro recipe run device-health-check --dry-run --json

# Run the read-only recipe for real
spacepro recipe run device-health-check --json

# Wireless status patrol (single read-only command)
spacepro recipe run wireless-status-patrol --json

# Parameterised APK delivery verification: preview then run
spacepro recipe run apk-delivery-verify \
  --set package=com.example.app \
  --set apk=./build/app/outputs/apk/release/app.apk \
  --dry-run --json
spacepro recipe run apk-delivery-verify \
  --set package=com.example.app \
  --set apk=./build/app/outputs/apk/release/app.apk \
  --json

# Search the embedded documentation corpus
spacepro docs search "UsbFfs reverse" --limit 10 --json
spacepro docs search recipe --scope skills
```

Human TTY output renders a plan/result table with `[PLAN]` / `[OK]` /
`[FAILED]` badges (`cli.Badge` uppercases the JSON `status` values
`planned` / `ok` / `failed`); `--json` returns the canonical Envelope with
`data.steps[]`.

## Built-in Recipes · 内置配方

The first three recipes are deliberately **read-only** (every step is annotated
`safe` and maps to a read-only `spacepro` command). They never install, push,
start, stop, or change device or host state.

| Recipe ID | Purpose | Steps (existing subcommands) |
| :--- | :--- | :--- |
| `device-health-check` | New-device acceptance / 新设备体检 | `doctor` → `system root-check` |
| `apk-delivery-verify` | APK delivery digest check / APK 交付核验 | `system verify-apk --package {{package}} --apk {{apk}}` |
| `wireless-status-patrol` | Wireless status patrol / 无线状态巡检 | `wireless status` |

Recipe source files live at [`../recipes/`](../recipes/) and are embedded into
the binary with `go:embed` (see [`../assets.go`](../assets.go)). The embedded
library always matches the source revision the binary was built from, so a
copied `spacepro` binary works from any working directory without a checkout.

## Recipe File Format · 配方格式

Recipes are YAML (`.yaml`/`.yml`; JSON `.json` is also accepted) at
`recipes/<id>.yaml`. A recipe only contains **argv arrays referencing
registered `spacepro` subcommands** — there is no shell string, no arbitrary
executable, and no network fetch.

```yaml
id: my-recipe                 # required, kebab-case ^[a-z0-9][a-z0-9-]*$
title: Human-readable title  # required
description: One or two sentences for agents and the list table
tags: [health, wireless]      # optional, used by `recipe list --tag`
requires_device: true         # optional hint; steps still resolve themselves
source_doc: docs/RECIPES.md  # optional provenance pointer
verified_at: "2026-12-04"    # optional verification date

params:                       # optional parameters rendered into step argv
  - name: package
    description: Installed Android package ID
    required: true
  - name: mode
    default: fast             # optional default

steps:
  - name: What this step does
    command: ["system", "verify-apk", "--package", "{{package}}", "--apk", "{{apk}}"]
    tier: safe                # safe | modify | high_risk
    expect: "packages[0].status is base_match"
```

### Fields

- `id` — stable identifier used by `recipe show <id>` / `recipe run <id>`;
  duplicate ids fail library loading.
- `steps[].command` — the argv after `spacepro`. The command path must resolve
  in the live Cobra tree **and target a runnable leaf command** (a handler that
  emits an Envelope). Command groups such as `wireless` or `mcp` only print
  help and are rejected at validation with `RECIPE_STEP_NOT_RUNNABLE` (exit 2),
  before the plan or confirmation stage; unknown paths return
  `RECIPE_COMMAND_UNKNOWN`. `AnnotateNoMCP` leaves such as `mcp tools` remain
  valid because their handlers still emit an Envelope. Flags and positional
  arguments are passed through to the same handlers used by the CLI and MCP.
- `steps[].tier` — the recipe author's safety declaration. The engine also
  reads the resolved command's own annotation and uses the **higher** tier; a
  recipe cannot declare `safe` for a command annotated `modify` or
  `high_risk` (validation returns `RECIPE_TIER_MISMATCH`).
- `params` / `{{name}}` — parameters are supplied with repeatable
  `--set key=value` on `recipe show` and `recipe run`. Defaults apply; missing
  required parameters fail with `RECIPE_PARAM_MISSING` (exit 2) and a
  remediation/next-command hint. An optional parameter referenced by a
  placeholder must likewise have a `default` or be supplied via `--set` at
  run time; a declared-but-unvalued optional parameter returns the same
  `RECIPE_PARAM_MISSING` with `Pass --set <name>=<value> ...` remediation,
  while a placeholder name absent from `params` is reported as an undefined
  parameter. `recipe show` without values still prints the templates and lists
  missing required parameters.

## Safety Tiers and Confirmation Layering · 安全分级与确认分层

The recipe runner computes the recipe's maximum effective tier and applies the
repository's standard Agent-friendly safety contract — the Top 15
`spacepro recipe` / `spacepro docs search` proposal recorded in the handoff
CLI proposals:

| Max step tier | Behaviour of `recipe run` |
| :--- | :--- |
| `safe` | Executes immediately; no confirmation. These recipes are MCP read tools (`spacepro_recipe_list`, `spacepro_recipe_show`; `spacepro_docs_search`). |
| `modify` | Requires `--confirm` / `-y`, or a TTY `y` answer. Non-interactive invocation without the flag exits `4` (`CONFIRMATION_REQUIRED`) and executes **no** step. |
| `high_risk` | Same gate; the `recipe run` command itself is annotated `high_risk` and is only exposed by `mcp serve --allow-write` with `dry_run`/`confirm` schema properties. |

`--dry-run` renders the resolved commands and per-step tiers and returns `0`
before any confirmation or subprocess. The confirmation gate runs after the
plan is built and before the first step; on approval the isolated step trees
receive `--confirm` (and the selected `--device` serial) so nested command
guards do not re-prompt in the captured non-TTY executor.

Execution is **in-process**: each step builds a fresh `cli.App` + Cobra tree
(the same isolation pattern as `mcp` `tools/call`), forces `--json`, captures
the single Envelope, and records `{index, name, command, tier, status,
exit_code, error}` in `data.steps[]`. Steps run sequentially; the first
failing step stops the recipe and the recipe envelope re-emits the step's
stable error code and deterministic exit code (`0..6`). With global
`--ndjson`, one `recipe_step` event is written per completed step followed by
the final envelope.

A step may invoke `recipe run <id>` to compose recipes. The runner carries the
active recipe chain through the execution context and enforces a recursion
budget: a recipe id already active in the chain fails with `RECIPE_CYCLE`
(exit 2, with the `A -> B -> A` chain in the message), and a chain deeper than
16 concurrent recipe runs fails with `RECIPE_DEPTH_EXCEEDED` (exit 2). Both
are rejected before the nested plan is built, so authored cycles terminate
deterministically instead of exhausting the stack.

All output passes the default redaction layer (serials, LAN/Tailscale IPs,
tokens, keys); the nested step envelopes are captured and only the recipe's
projected step records are returned.

## Writing a New Recipe · 编写新配方

1. Run `spacepro schema --json` (or `spacepro mcp tools`) and pick existing
   registered subcommands. Recipe steps may only call those paths.
2. Add `recipes/<your-id>.yaml` with honest tiers. Prefer read-only recipes for
   the built-in library; any step that changes state must be `modify` or
   `high_risk` and the recipe must pass the confirmation matrix.
3. Validate structurally and against the tree: `go test ./internal/recipe/...
   ./cmd/spacepro/...` includes tests that load every embedded recipe and
   resolve every step against the full command tree.
4. Because recipes are embedded at build time, rebuild the binary
   (`make build-spacepro`) after adding or editing a YAML file.
5. Add unit coverage for parsing, parameter rendering, and the dry-run /
   confirmation paths using an injectable executor and `cli.FakeRunner`; never
   point tests at the real headset with write operations.

User-level recipe overrides (`~/.config/spacepro/recipes/*.yaml`) are a
planned extension of the library loader; this round ships the embedded
repository library plus injectable `recipe.Hooks.RecipeFS` for tests and
downstream distributions.

## Offline Docs Search · 离线文档检索

`spacepro docs search <query> [--limit N] [--scope all|docs|skills] [--json]`
searches the embedded Markdown corpus:

- Corpus: `docs/*.md` (the top-level guides) and `skills/*/SKILL.md`, packed
  with `//go:embed` in [`../assets.go`](../assets.go). Binary assets under
  `docs/media` are excluded.
- Why embedding: the search must work offline, from any caller cwd, and from
  an installed binary; embedding guarantees the indexed text matches the
  binary's source revision. A runtime repository-root read would silently
  search a different checkout or fail outside the repo.
- Query semantics: whitespace-separated terms are AND-matched
  case-insensitively on lines. Ranking rewards term frequency, exact-phrase
  matches, and heading matches. Fenced code blocks are not treated as
  headings.
- Each hit returns `{path, title_path, line, snippet, score}`; `title_path` is
  the enclosing Markdown heading chain (for example
  `PITFALLS... > 二、有线/无线... > 2.1 UsbFfs...`). `--limit` defaults to 20
  and is capped at 200.
- The command is annotated read-only and is exposed as the MCP tool
  `spacepro_docs_search` in the default read-only set.

The search index covers documentation only; executable scripts under
`scripts/` and handoff proposals are not part of the embedded corpus in this
round. Use `spacepro schema --json` for the authoritative command list and
`spacepro skill export` for the compact agent manifest.
