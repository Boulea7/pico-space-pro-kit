# MCP Tool Count Ledger · MCP 工具计数真值表

> This file is the single reference for the MCP tool counts quoted in `README.md`, `skills/spacepro/SKILL.md`, `skills/spacepro-zero-to-hero/SKILL.md`, `docs/CAPABILITY_MAP.md`, and release notes.
> 本文件是 README、两份 `skills/` 技能文档、`docs/CAPABILITY_MAP.md` 与发布说明中 MCP 工具数量的唯一引用台账。
>
> The MCP catalog is derived dynamically from the Cobra command tree (`internal/mcp/server.go`). Hand-written counts drift whenever commands are added or merged; **the command output is always the source of truth**. The enforced machine-readable golden ledger is `cmd/spacepro/testdata/mcp_counts.json`, regenerated with `make mcp-counts-update` and gated by `make mcp-counts-check`.
> 工具目录由 Cobra 命令树动态派生，任何手写数字都会在命令增删或分支合并后漂移；**真值永远以命令实测输出为准**。受测试门禁固化的机器可读黄金台账是 `cmd/spacepro/testdata/mcp_counts.json`，用 `make mcp-counts-update` 再生成、`make mcp-counts-check` 校验。

## 1. Reproduce the counts · 复现命令

```bash
# Human truth table (read / write / total per group)
make mcp-counts

# Default catalog: read-only tools only (annotations.readOnlyHint == true)
spacepro mcp tools --json

# Full catalog, including mutating tools
spacepro mcp tools --allow-write --json

# Machine-readable count report (same shape as the golden ledger)
spacepro mcp counts --json
```

In the JSON envelope, `data.count` equals `len(data.tools)`. Classify each tool by `data.tools[].annotations.readOnlyHint`. A one-line count check:

```bash
spacepro mcp tools --allow-write --json \
  | python3 -c 'import json,sys; t=json.load(sys.stdin)["data"]["tools"]; print(len(t), sum(1 for x in t if x["annotations"]["readOnlyHint"]))'
# prints: <total> <read-only>
```

## 2. Current integrated baseline · 集成分支当前实测

- Measurement date: **2026-12-04**
- Tree: the local integration branch `claude/kit-iterate` after merging zones A (`claude/kit-A`), B (`claude/kit-B`) and E (`claude/kit-E`), plus the cross-zone assembly of the B-T36 `pico-cli` and B-T44 `feedback` command groups in `cmd/spacepro/main.go`.
- Binary: built from this tree with `go build ./cmd/spacepro`; the registry report matches `cmd/spacepro/testdata/mcp_counts.json`.
- Result: **132 tools total · 70 read-only · 62 mutating · 132 unique tool names (no duplicates)**. The default `spacepro mcp serve` exposes the 70 read-only tools; `--allow-write` (or `mcp serve --allow-write`) exposes all 132.

| Command group (`spacepro_<group>_*`) | Read-only | Write | Total |
| :--- | ---: | ---: | ---: |
| `app` | 2 | 8 | 10 |
| `captions` | 2 | 2 | 4 |
| `cast` | 3 | 2 | 5 |
| `device` | 2 | 0 | 2 |
| `docs` | 2 | 0 | 2 |
| `doctor` | 1 | 0 | 1 |
| `feedback` | 1 | 1 | 2 |
| `gaming` | 3 | 1 | 4 |
| `gazedrop` | 2 | 3 | 5 |
| `mac` | 5 | 4 | 9 |
| `netdeck` | 2 | 2 | 4 |
| `offline` | 1 | 2 | 3 |
| `pico-cli` | 3 | 1 | 4 |
| `qa` | 0 | 1 | 1 |
| `recipe` | 2 | 1 | 3 |
| `redact` | 1 | 0 | 1 |
| `repo` | 1 | 0 | 1 |
| `system` | 7 | 2 | 9 |
| `toolchain` | 1 | 0 | 1 |
| `wireless` | 4 | 6 | 10 |
| `xr` | 25 | 26 | 51 |
| **Total** | **70** | **62** | **132** |

Notes:

- `spacepro schema`, `spacepro skill export`, and the `spacepro mcp` family itself are introspection/transport commands and do not register MCP tools; `spacepro mcp install` (host-config writer) and `spacepro mcp status` (read-only audit/probe) are explicitly `MCPExposed=false` / `AnnotateNoMCP`; `spacepro gaming demo` is a CLI-only preview launcher. The `spacepro schema --json` document lists 148 command entries (parent groups and meta commands included), of which 132 are MCP-exposed.
- Tool names map `spacepro <group> <subcommand>` to `spacepro_<group>_<subcommand>` with hyphens converted to underscores.
- Zone B T38 reclassified four mixed-action `xr` leaves (`interact`, `emulator`, `spatialml`, `capture-shot`) as mutating because each has write/launch sub-actions; their tools stay in the `--allow-write` catalog but are hidden from the default read-only `tools/list`. The new read-only framebuffer capture is `spacepro_xr_screenshot`.

## 3. Drift rule · 防漂移规则

1. Every count in user-facing docs must match either this ledger/golden file or a fresh `mcp tools --json` measurement. Do not edit a number in README/SKILL/release notes without updating this ledger in the same change.
2. When feature branches with new command groups are integrated, re-run the commands above on the integration branch, regenerate `cmd/spacepro/testdata/mcp_counts.json` with `make mcp-counts-update`, and rewrite the table with the new date and tree. Expected movement is recorded in the iteration handoff notes; no final count is hard-coded in the planning backlog.
3. The CLI test suite keeps the catalog count under a dynamic registry gate (`TestMCPCountGoldenGate`, `TestMCPCountCLIMatchesRegistry`, `TestMCPCountsCommandPrintsTruthTable`, and the wiring test in `cmd/spacepro/main_test.go`); total and read-only are accumulated from the registry rather than hard-coded assertions.
4. GitHub Release notes for already-published releases are historical artifacts: the published `v0.3.0` asset catalog measured **33 read-only / 61 total**; stale counts there are corrected in the next release notes / release rebuild (T62, user-authorized publish), not by rewriting published releases without explicit authorization.

## 4. Change history · 变更记录

| Date | Revision / tree | Total | Read-only | Change |
| :--- | :--- | ---: | ---: | :--- |
| 2026-12-04 | `9e9a46c` shared base | 68 | 39 | First ledger entry (E-T06); README banner corrected from the stale hand-written `64` to the measured truth. Group table: 11 groups. |
| 2026-12-04 | `claude/kit-A` tip `17db39a` (T01 PR #2–#11 + T05 gate) | 91 | 52 | Serial merge of mcp-install, wear-guard, MCP runtime hardening, device snapshot/diff, apk audit/compare, repo audit/redact, app lifecycle/build, recipe/docs search, QA gallery; golden ledger introduced. |
| 2026-12-04 | `claude/kit-iterate` integrated tree (zones A+B+E; B-T36/B-T44 assembly) | 132 | 70 | Zone B adds the T18/T36/T38/T39/T42/T44/T46/T47/T50/T51/T52 command domains (xr 17→51, system 8→9) and the integration assembly registers the `pico-cli` (+4) and `feedback` (+2) groups; E-zone docs/store gates merged. Golden ledger regenerated; this table rewritten. |
