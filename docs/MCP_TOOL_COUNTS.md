# MCP Tool Count Ledger · MCP 工具计数真值表

> This file is the single reference for the MCP tool counts quoted in `README.md`, `skills/spacepro/SKILL.md`, `skills/spacepro-zero-to-hero/SKILL.md`, and release notes.
> 本文件是 README、两份 `skills/` 技能文档与发布说明中 MCP 工具数量的唯一引用台账。
>
> The MCP catalog is derived dynamically from the Cobra command tree (`internal/mcp/server.go`). Hand-written counts drift whenever commands are added or merged; **the command output is always the source of truth**.
> 工具目录由 Cobra 命令树动态派生，任何手写数字都会在命令增删或分支合并后漂移；**真值永远以命令实测输出为准**。

## 1. Reproduce the counts · 复现命令

```bash
# Default catalog: read-only tools only (annotations.readOnlyHint == true)
spacepro mcp tools --json

# Full catalog, including mutating tools
spacepro mcp tools --allow-write --json
```

In the JSON envelope, `data.count` equals `len(data.tools)`. Classify each tool by `data.tools[].annotations.readOnlyHint`. A one-line count check:

```bash
spacepro mcp tools --allow-write --json \
  | python3 -c 'import json,sys; t=json.load(sys.stdin)["data"]["tools"]; print(len(t), sum(1 for x in t if x["annotations"]["readOnlyHint"]))'
# prints: <total> <read-only>
```

## 2. Measured baseline · 基线实测

- Measurement date: **2026-12-04**
- Base revision: `9e9a46c` (`feat/white-spatial-starters`, the shared partition base for the first parallel iteration)
- Binary: built from this tree with `go build ./cmd/spacepro`
- Result: **68 tools total · 39 read-only · 29 mutating · 68 unique tool names (no duplicates)**

| Command group (`spacepro_<group>_*`) | Total tools | Read-only |
| :--- | ---: | ---: |
| `captions` | 4 | 2 |
| `cast` | 5 | 3 |
| `doctor` | 1 | 1 |
| `gaming` | 4 | 3 |
| `gazedrop` | 5 | 2 |
| `mac` | 9 | 5 |
| `netdeck` | 4 | 2 |
| `offline` | 3 | 1 |
| `system` | 6 | 5 |
| `wireless` | 10 | 4 |
| `xr` | 17 | 11 |
| **Total** | **68** | **39** |

Notes:

- `spacepro schema`, `spacepro skill export`, and the `spacepro mcp` family itself are introspection/transport commands and do not register MCP tools; `spacepro gaming demo` is a CLI-only preview launcher.
- Tool names map `spacepro <group> <subcommand>` to `spacepro_<group>_<subcommand>` with hyphens converted to underscores.
- The default `spacepro mcp serve` exposes exactly the 39 read-only tools; `--allow-write` (or `mcp serve --allow-write`) exposes all 68.

## 3. Drift rule · 防漂移规则

1. Every count in user-facing docs must match either this ledger or a fresh `mcp tools --json` measurement. Do not edit a number in README/SKILL/release notes without updating this ledger in the same change.
2. When feature branches with new command groups are integrated, re-run the commands above on the integration branch and rewrite the table with the new date and revision. Expected movement is recorded in the iteration handoff notes; no final count is hard-coded in the planning backlog.
3. The CLI test suite keeps the catalog count under a dynamic registry gate (total and read-only accumulated from the registry rather than hard-coded assertions); `make mcp-counts` prints the machine-readable truth table. Documentation counts are accepted only when they agree with that output.
4. GitHub Release notes for already-published releases are historical artifacts; stale counts there are corrected in the next release notes / release rebuild, not by rewriting published releases without explicit authorization.

## 4. Change history · 变更记录

| Date | Revision | Total | Read-only | Change |
| :--- | :--- | ---: | ---: | :--- |
| 2026-12-04 | `9e9a46c` | 68 | 39 | First ledger entry; README banner corrected from the stale hand-written `64` to the measured truth. |
