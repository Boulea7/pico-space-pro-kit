# A-T01 合并台账：PR #2–#11 本地串行集成（第一轮，分区 A）

- 任务：T01（11 个 PR 串行合并为集成分支，每步跑门禁并记录 MCP 计数台账）
- 执行 worktree：分区 A 工作树，分支 `claude/kit-A`
- 基点：`9e9a46c`（本地集成基线，等于 PR #1 head `564f960` 之上的 13 个当日验证/修复提交；PR #1 本身即基线分支，其评审修复内容已在基点内）
- 方式：仅本地 `git merge --no-ff` 各 PR 的 GitHub head（fetch 后与 `gh pr list` 的 head OID 逐一核对一致）；未推送、未建标签、未评论/关闭任何 PR。
- 合并顺序与每步实测计数（`spacepro mcp tools --json` 默认只读 / `--allow-write` 全量；Envelope `data.count`）：

| 步骤 | PR | head | 合并提交 | 只读 | 总数 | 计数变化与处理 |
|---|---|---|---|---:|---:|---|
| 基线 | PR #1 线 | `9e9a46c` | — | 39 | 68 | README 正文 68/39 与实测一致；横幅旧数 64 已在后续冲突解析中去手写化 |
| 1 | #2 mcp install | `2fda148` | `ebed79d` | 39 | 68 | `mcp install` 标记 `MCPExposed=false`，零增量；其 main_test 断言保留 |
| 2 | #7 wear-guard | `dcea377` | `e38b07a` | 39 | 68 | 仅 mac/adb/scripts/CI 加固与测试，无新 MCP 工具；`bash -n` 通过 |
| 3 | #5 MCP 并发运行时 | `8b3b66b` | `c22c658` | 39 | 68 | server.go 与 #2 的 install 装配自动合并成功（`RegisterMCPCommandsWithHooks` 保留 `newInstallCmd`）；mcp/schema/cmd 测试绿 |
| 4 | #3 device snapshot/diff | `6c711c6` | `954163d` | 41 | 70 | +2 只读（`device_snapshot`、`device_diff`）；#3 自带 41/70 硬断言与实测一致 |
| 5 | #6 apk audit/compare | `93febee` | `414c072` | 43 | 72 | +2 只读；硬断言顺延 41/70→43/72 |
| 6 | #8 repo audit/redact | `099e048` | `b0815cc` | 45 | 74 | +2 只读（`repo_audit`、`redact`）；`repo ship` 按设计不暴露 MCP（负向断言保留）；断言顺延→45/74 |
| 7 | #4 app 生命周期 | `1501572` | `8327bdc` | 47 | 83 | +9（list/info 只读 2；install/launch/stop/uninstall/clear/grant/accept 写 7）；断言→47/83 |
| 8 | #11 app build/toolchain | `7371f0a` | `17e2711` | 48 | 85 | +2（`toolchain_resolve` 只读；`app_build` 写）；断言→48/85；app 组共享见下 |
| 9 | #9 recipe/docs search | `226a3d9` | `8d8ae2c` | 51 | 89 | +4（`docs_search`、`recipe_list`、`recipe_show` 只读 3；`recipe_run` 写 1）；断言→51/89 |
| 10 | #10 qa gallery/docs check-links | `e94ae1c` | `a663eb4` | **52** | **91** | +2（`docs_check_links` 只读；`qa_gallery_build` 写）；断言→52/91。与待办 V2 算术区间（约 52–53 / 91–92）一致，以实测为准 |

最终真值（T05 动态门禁固化）：**只读 52 / 总数 91**（写工具 39）。

## 冲突解法台账（语义冲突，非纯文本）

1. **共享 `app` 命令组（#4 + #11）**：#4 的 `internal/app.RegisterAppCommands` 先在 `cmd/spacepro/main.go` 注册并创建顶层 `app` 组（9 个生命周期叶子）；#11 的 `internal/build.RegisterAppCommands` 自带 `appGroup(root)` 复用助手（按名查找已有 `app` 组，不存在才创建），因此 `app build` 正确挂到同一组。已实测 `spacepro app --help` 同时列出 9 个生命周期子命令与 `build`，`spacepro app build --help` 正常。main.go 中两个包的 import 与注册行全部保留。
2. **共享 `docs` 命令组（#9 + #10）**：#9 的 `internal/docssearch.RegisterDocsCommands` 先注册并创建 `docs` 组（`search`）；#10 的 `internal/docs.RegisterDocsCommands` 同样带 `docsGroup(root)` 复用助手，`check-links` 挂入同一组；`qa gallery build` 为独立 `qa` 组。已实测 `docs --help` 同时含 search 与 check-links 描述。
3. **`installedAPKPaths` 签名漂移（基线 13 提交 vs #6）**：基点上的当日多用户验证提交把 `internal/system/verify_apk.go` 的 `installedAPKPaths(ctx, client, pkg)` 泛化为 `(..., pkg, user)`，命令形态为 `pm path --user <user> <pkg>`（默认调用传 `"current"`）；#6 新包 `internal/system/apk_audit.go` 两处仍按旧 3 参调用，导致编译失败。解法：两处调用补 `"current"`，与 #6 自带 fixture 期望的 `pm path --user current <pkg>` 完全一致，#6 全部 apk_audit/apk_compare 测试与基线 verify-apk/launcher 测试均通过。
4. **MCP 测试助手重复定义（#5 运行时重写 vs #10 新测试）**：#10 的 `internal/mcp/qa_docs_test.go` 自带 5 参 `mcpCall(t, srv, id, name, args)`，与 #4 `app_tools_test.go` 的 4 参共享 `mcpCall(t, srv, name, args)`（#5 并发运行时测试 harness 体系）重名且签名不兼容。解法：删除 qa_docs_test.go 的重复 helper，3 个调用点改用共享 4 参 helper（请求 id 固定为 1，测试为同步 HandleMessage 序列，语义等价）；`mcpListRaw` 保留。`internal/mcp` 全量测试通过。
5. **CI 链接检查步骤（#7 内联增强 vs #10 门禁化）**：`.github/workflows/ci.yml` docs job 冲突中，HEAD 侧是带围栏配对计数的内联 Python heredoc，#10 侧改为先构建 `bin/spacepro` 再跑 `spacepro docs check-links`（Go 门禁，含链接/锚点/围栏）并以 `scripts/check_markdown_links.py` 为无二进制回退。解法：采用 #10 步骤（Go 检查器是超集，且 #10 已把 `scripts/check_markdown_links.py` 纳入 Python 语法检查）；YAML 经 Ruby YAML 解析通过，三个 job 结构完整。T04 将在此基础上扩展触发器与门禁。
6. **文档计数漂移（README.md、skills/spacepro/SKILL.md 多轮冲突）**：每个 PR 都把计数改成自己分支栈上的 interim 值（64/68/39/70/41/72/77/40/72/42 等）。冲突解析一律保留各方新增的功能描述与表格行（并集），对纯计数句改为不写死数字、指向 `make mcp-counts` 单一真值；残留的手写计数位置移交 E 区 T06，清单见 `A-T06-mcp-counts.md`。
7. 其余冲突（main_test.go 三处期望列表、README 文档索引/命令表/包清单、SKILL frontmatter/护栏/命令组/示例、`docs/AGENT_ONBOARDING_PLAYBOOK.md` FAQ 与地图、`skills/spacepro-zero-to-hero/SKILL.md` 知识表）均为同区域追加，按并集保留全部条目并重新编号护栏项。

## 本步门禁实测（合并完成后）

- `go vet ./...`：通过（exit 0）。
- `go test -race -count=1 ./...`：**通过（RACE_EXIT=0，26 个包全部 ok，无 FAIL / DATA RACE / panic）**，日志留存于执行环境临时目录。
- 各合并步目标包 `go test -count=1`（cmd/spacepro、internal/mcp、internal/device、internal/system、internal/repo、internal/repoaudit、internal/cli、internal/app、internal/build、internal/toolchain、internal/recipe、internal/docssearch、internal/docs、internal/qa、internal/mac、internal/adb）：每步均 ok。
- `npm --prefix tools/spatial-lint test`：34/34 通过。
- `node tools/spatial-lint/cli.mjs --strict examples/`：扫描 156 文件，0 error / 0 warning。
- `for s in scripts/*.sh; do bash -n "$s"; done`：全部通过。
- `python3 -B -m py_compile examples/spatialml-litert/inspect_litert_pipeline.py scripts/check_markdown_links.py`：通过。
- `spacepro docs check-links`（合并后 Go 门禁）：exit 0，broken/missing_anchors/fence_issues 均为 0；`scripts/check_markdown_links.py` 回退：252 个本地链接 / 36 个 Markdown 文件全部通过。
- `./scripts/zero-leak-audit.sh`：**未通过（基线既有问题，非本次合并引入）**，详见 `A-T01-zero-leak-fixture.md` 交接单。
- GitHub CI：按本轮规则不推送，未触发；T04 负责把 CI 触发器扩展到功能集成分支并补齐作业。

## 提交序列（本地，均在 `claude/kit-A`，无 Co-Authored-By 尾注）

`ebed79d` #2 → `e38b07a` #7 → `c22c658` #5 → `954163d` #3 → `414c072` #6 → `b0815cc` #8 → `8327bdc` #4 → `17e2711` #11 → `8d8ae2c` #9 → `a663eb4` #10（每个 merge commit 主题均以 `T01:` 开头）。备份分支 `kit-A-pre-T01` 指向基点 `9e9a46c`，供回退。
