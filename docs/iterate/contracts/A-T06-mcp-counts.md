# 交接单 A-T06：MCP 工具计数真值与文档统一（致 E 区）

- 来源任务：T05（A 区，同源动态门禁 + `make mcp-counts`）产出真值；T06（E 区）负责 README / SKILL / 发布说明文案统一。
- 适用分支：A 区集成分支 `claude/kit-A`（T01 已把 PR #2–#11 全部本地合入；本单路径相对该分支）。

## 实测真值（2026-12-04，合并后树 `a663eb4`）

- 默认只读目录：**52** 个工具（`spacepro mcp tools --json` 的 `data.count`）。
- 含写工具全量：**91** 个（`spacepro mcp tools --json --allow-write` 的 `data.count`）。
- 写工具 39 个；Envelope `schema_version` 不变。
- 分组真值表与每工具 readOnlyHint 由 `make mcp-counts` 输出（T05 落地后）；机器可读 JSON 可直接用上述两条命令的 `data.tools`。
- 计数随合并栈的演进台账见 `A-T01-merge-ledger.md` 表格（39/68 基线 → 52/91 终值）。

## A 区在 T01 冲突解析中已做的文案处理

- `README.md` 横幅中文句、英文能力行、MCP 第 3 条、`skills/spacepro/SKILL.md` 的 Machine & MCP Contract 与运行时契约段：所有冲突中的手写计数（64/61/68/39/70/41/77/40/72/42/43/74/45/83/47/85/48/89/51 等 interim 值）已改为不写死数字，统一表述为「计数以 `make mcp-counts` 输出为准 / the single-source output of `make mcp-counts`」。
- 已对 `README.md`、`skills/spacepro/SKILL.md`、`skills/spacepro-zero-to-hero/SKILL.md` 做残留扫描：未发现 `N MCP tools` / `N 项工具` / `N read-only tools` 类手写计数句。
- 各 PR 带入的功能描述、命令表行、护栏条目、示例均按并集保留，未删内容。

## 请 E 区在 T06 中完成

1. 在 E 区分支（基点为合并前基线）做 T06 时，不要重新引入任何手写总数；合并 A 区集成线后，以 `make mcp-counts` 输出核对 README/SKILL 措辞；若要在门面展示数字，使用 `52 read-only / 91 total` 并注明生成命令。
2. 检查 `docs/` 下被各 PR 带入的长文（尤其 `docs/AGENT_ONBOARDING_PLAYBOOK.md` 的 MCP 运行时契约段、`docs/REPO_AUDIT_AND_SHIP.md`、`docs/QA_GALLERY.md`、`docs/RECIPES.md`、`docs/DEVICE_SNAPSHOT.md`、`docs/APP_LIFECYCLE.md`、`docs/APK_AUDIT.md`、`docs/MAC_WATCH_1PASSWORD_UNLOCK.md`）中可能残留的分支栈 interim 计数（如「39-tool server」「68 tools」），统一改为引用 `make mcp-counts` 或终值 52/91。
3. 发布说明（v0.3.0 Release 文案在 GitHub Release，仓内若有发布说明文件）的 61 等旧数，由用户授权发布环节（U2/T62）更新；A 区 T62 会让发布产物说明取 T05 真值。
4. 验收：Markdown 本地链接检查（CI docs job 同款，现已是 `spacepro docs check-links` + `scripts/check_markdown_links.py` 回退）通过；零泄漏审计通过（注意另有 `A-T01-zero-leak-fixture.md` 的既有红灯需 F/D 处理）。
