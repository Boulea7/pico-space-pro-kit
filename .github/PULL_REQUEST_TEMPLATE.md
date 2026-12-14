<!--
Thanks for contributing to pico-space-pro-kit. / 感谢贡献。
See CONTRIBUTING.md for the intake channels, dev/test commands, English
commit message style and the privacy/redaction rules.
Please fill every section that applies. The checklist is the maintainer's
acceptance evidence for the six-zone partition workflow (A 内核/集成,
B Go 设备域, C Android 示例, D Web 示例, E 文档, F 脚本/守护进程).
Do NOT paste passwords, tokens, cookies, keys, IP addresses, device serial
numbers, internal host/group/person names, or local absolute paths into this
PR, tests, fixtures or docs. Redact device receipts with `spacepro redact`.
-->

## 变更摘要 / Summary

- 待办任务编号（`docs/iterate/KIT_BACKLOG.md` 中的 `Txx`）或关联 Issue：
- 所属分区 / Partition（A / B / C / D / E / F）：
- 变更内容与动机 / What changed and why：
- 关联 PR / 交接单（如 `docs/iterate/contracts/` 下的契约）：

## 变更类型 / Type

- [ ] `feat` 新命令 / 新 MCP 工具 / 新能力
- [ ] `fix` 缺陷修复
- [ ] `test` 测试补强（不弱化、不删除既有测试）
- [ ] `docs` 文档 / 技能 / 模板
- [ ] `build` / `ci` / 发布工程
- [ ] `refactor` 无行为变化重构

## 测试证据 / Test evidence

<!-- Paste the exact commands you ran and their pass counts. New features
     must ship with offline tests using FakeRunner / fixtures; never connect
     tests to a real adb device. -->

- [ ] `go vet ./...`
- [ ] `go test -count=1 ./...`（并发、锁、MCP 运行时相关改动加 `-race`）
- [ ] `make mcp-counts-check`（改动 MCP 暴露面或 `Mutating`/只读注解时必跑）
- [ ] `./scripts/zero-leak-audit.sh`
- [ ] 文档/链接改动：`bin/spacepro docs check-links`（或 `python3 -B scripts/check_markdown_links.py`）
- [ ] spatial-lint / Web 示例：`npm --prefix tools/spatial-lint test`、`make lint-spatial`，以及对应 `node --test` 套件
- [ ] Android 示例（C 区）：`JAVA_HOME=<temurin-21> ANDROID_HOME=<Android SDK> ./gradlew --offline --max-workers=2 testDebugUnitTest`
- [ ] Shell 脚本（F 区）：`bash -n scripts/<file>.sh` 并评审 `--dry-run` 全段输出
- [ ] 聚合门禁：`make test`
- 实际结果（命令 + 通过包/用例数 + 失败项）/ Actual results：

## 真机证据 / Real-device evidence

<!-- Device-facing changes require real-device evidence collected in the
     user's time window; agents must not check acceptance boxes on the user's
     behalf. Serial numbers and network addresses must be redacted. -->

- 设备型号 / PICO OS 版本 / 固件锁状态（不要填写序列号）：
- 执行的命令与脱敏 JSON 回执（可先 `spacepro redact`，或使用 `--json` 后人工脱敏）：
- 对应验收项（`docs/DEVICE_ACCEPTANCE_SPEC.md` 约定的八步 runbook；若该文档尚未进入本分支，引用 KIT_BACKLOG 中对应 `Txx` 的验收行）：
- 标注「真机待验」的剩余项 / Pending real-device verification：

## MCP 计数与契约 / MCP counts and contract

<!-- The read-only/total tool counts are single-sourced from the command
     registry and pinned in cmd/spacepro/testdata/mcp_counts.json. Never
     hand-edit counts in docs. -->

- [ ] 本 PR 未改变 MCP 工具暴露面或读写分类
- [ ] 若有变化：已运行 `make mcp-counts-update` 并提交 golden 文件 `cmd/spacepro/testdata/mcp_counts.json`
- [ ] `spacepro mcp counts --json` 真值变化：read_only `____` -> `____`，total `____` -> `____`（以命令输出为准）
- [ ] 新增/修改的错误码、Envelope 字段或退出码已有契约测试固定

## 分区边界与交接 / Partition scope and handoff

- [ ] 所有改动均在本任务声明的分区目录范围内
- [ ] 需要跨分区或改共享装配（`cmd/spacepro/main.go` 注册行、`.github/workflows/ci.yml`、`README.md`、`skills/`）时，已在 `docs/iterate/contracts/` 写交接单，由属主分区在集成轨落地，未越界直接修改
- [ ] 本轮禁区未被触碰：`examples/` 中他区示例、`scripts/`、`cmd/spacepro-sshd/`（除非本任务明确归属 F 区）

## 提交与保密策略 / Commit and secrecy policy

- [ ] 每个任务一个提交，主题以任务编号开头（例如 `T60: add PR and issue templates`）
- [ ] 提交信息不含 `Co-Authored-By` 或任何其他尾注行（项目策略；不要添加 GitHub 自动生成的 co-author trailer）
- [ ] 提交、测试与夹具中不含凭据、密钥、Cookie、Token、IP、设备序列号、内部主机/群名/人名或本机绝对路径；公开文档中的内部细节统一写「见私有笔记」
- [ ] 未执行推送、建标签、建/改 Release、加远程等外部写操作（除非维护者在任务中明确授权）

## 截图与录屏 / Screenshots and recordings

<!-- UI / example changes: attach headless or isolated-environment captures;
     ensure no personal information, bookmarks, or real serials are visible. -->

- [ ] 截图/录屏已附或已归档到约定目录，且通过脱敏检查
