---
name: Feature request / 功能建议
about: Propose a new CLI command, MCP tool, installer path, doc or example capability
title: "[Feature] <one-line summary>"
---

## 场景与问题 / Problem and scenario

<!-- Describe the real workflow, who runs it (human TTY, AI agent via MCP,
     CI, or device-side script), and what is blocked today. -->

- 使用场景 / Workflow：
- 当前 workaround 及其痛点 / Current workaround and pain points：
- 相关现场记录或坑库条目（`docs/PITFALLS_AND_HARDWARE_BUGS.md` 中的锚点，如适用）：

## 期望方案 / Proposed behavior

- 命令面（例如 `spacepro <group> <command> [flags] --json`）：
- 输出契约（Envelope `data` 字段、错误码、退出码）：
- 是否暴露为 MCP 工具：
  - [ ] 否（仅人类 CLI）
  - [ ] 是，只读（`readOnlyHint: true`）
  - [ ] 是，写操作（`Mutating`，需要确认门 / SafetyTier）
- 面向用户文案的中英文要求：

## 验收标准 / Acceptance criteria

- 离线测试（FakeRunner / 合成夹具 / 表驱动）覆盖的用例：
- `make mcp-counts-check` 与 golden `cmd/spacepro/testdata/mcp_counts.json` 的计数变化（如涉及）：
- `go vet ./...` 与 `go test -count=1 ./...`（并发改动加 `-race`）：
- 真机验收项（如需真机，明确标注「真机待验」并对应 KIT_BACKLOG 的 `Txx` / U 项；Agent 不代勾）：
- 文档 / 技能 / README 索引更新点（归属 E 区时写明交接）：

## 分区与任务归属 / Partition and task mapping

- 建议分区（A 内核/集成 · B Go 设备域 · C Android 示例 · D Web 示例 · E 文档 · F 脚本/sshd）：
- 对应 `docs/iterate/KIT_BACKLOG.md` 任务号（`Txx`）或新任务建议：
- 跨分区接缝（共享注册行、CI 接线、契约文件）：

## 隐私与安全 / Privacy and security

- 是否接触设备数据、网络、凭据或个人信息：
- 脱敏与零泄漏要求（`./scripts/zero-leak-audit.sh`、`spacepro redact`）：
- 是否涉及外部写操作（推送、Release、建仓、发送反馈）——这些必须由用户明确授权：
