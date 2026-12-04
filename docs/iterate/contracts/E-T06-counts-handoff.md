# E-T06 交接单：MCP 工具计数真值闭环（致 A 区 T01 / T05 / T62）

- 任务：E 区 T06（README、`skills/spacepro/SKILL.md`、`skills/spacepro-zero-to-hero/SKILL.md` 工具数统一引用实测真值）。
- E 区提交分支：`claude/kit-E`（分区 E 专用 worktree），基点 `9e9a46c`。
- 已完成：README 横幅过期手写数「64 项」改为实测 **68 总 / 39 只读**（与正文原有 68/39 一致）；README 三处计数表述统一指向 `spacepro mcp tools --json` 真值；新增 `docs/MCP_TOOL_COUNTS.md` 按命令组真值表与防漂移规则；README 文档索引登记该台账。两份 SKILL.md 经全量检索无硬编码工具数，无需改动。

## 实测证据（E 区本轮在基点构建二进制测得）

- `go build -o <tmp>/spacepro ./cmd/spacepro` 成功。
- `<bin> mcp tools --json`：`data.count = 39`，工具数 39，全部 `readOnlyHint=true`。
- `<bin> mcp tools --allow-write --json`：`data.count = 68`，工具数 68（39 只读 + 29 写），68 个名称唯一无重复。
- 分组计数：captions 4/2、cast 5/3、doctor 1/1、gaming 4/3、gazedrop 5/2、mac 9/5、netdeck 4/2、offline 3/1、system 6/5、wireless 10/4、xr 17/11（总数/只读）。

## 需要 A 区在集成分支落地的事项

1. **T05 动态计数门禁**：`cmd/spacepro/main_test.go` 若随 PR #3/#6/#8 带入 `41/70` 之类硬断言，请按 T05 改为按注册表动态累计只读/总数，避免 T01 串行合并时计数顺延导致测试必红；`Makefile` 新增 `mcp-counts` 目标输出真值表。
2. **T01 合并后回写**：PR #2–#11 合并会改变计数（规划文档算术预期约只读 52–53 / 总 91–92，仅参考，**以集成分支 `spacepro mcp tools --json` 实测为准**）。集成完成后请把机器可读真值表留在集成分支可读取处（或在 T01 台账记录完整分组表），E 区第二轮据此回写 `docs/MCP_TOOL_COUNTS.md` 与 README；在那之前 E 区文档数字对应本轮基点真值，不提前写死合并后数字。
3. **T62 发布说明计数同源**：已发布 GitHub Release v0.3.0 说明中的「61 MCP tools」为过期数字（README 横幅旧值 64、正文 68/39 同属漂移序列）。发布产物重建与新 Release 说明由 A/T62 与用户授权流程处理，计数取 T05 真值；E 区不操作 GitHub Release。
