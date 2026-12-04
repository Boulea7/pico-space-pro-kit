---
name: Bug report / 缺陷报告
about: Report a CLI, MCP, installer, docs or example defect with redacted evidence
title: "[Bug] <one-line summary>"
---

<!--
请不要在本 Issue 中粘贴密码、令牌、Cookie、密钥、IP 地址、设备序列号、
内部主机/群名/人名或本机绝对路径。设备回执请先用 `spacepro redact`
或 `--json` 输出后人工脱敏。
-->

## 环境 / Environment

- spacepro 版本（`spacepro --version`，或 `spacepro doctor --json` 中的版本字段）：
- 宿主操作系统与架构（例如 macOS arm64 / Windows x64 / Linux amd64）：
- 源码运行时的 Go 版本（如适用）：
- 设备信息（如涉及）：型号、PICO OS 版本、固件锁状态；**不要填写序列号**
- 相关外部组件版本（adb / pico-cli / Node.js / Java / Gradle，如适用）：

## 复现步骤 / Steps to reproduce

1.
2.
3.

## 期望行为 / Expected behavior

## 实际行为 / Actual behavior

- 退出码（0–6 的确定性退出码）：
- 人类可读输出或 JSON Envelope（脱敏后粘贴；请保留 `error.code` 与 `error.category`）：

```text
<paste redacted output here>
```

## 脱敏与零泄漏确认 / Redaction checklist

- [ ] 已移除凭据、Token、Cookie、密钥
- [ ] 已移除 IP 地址、设备序列号、内部主机/群名/人名
- [ ] 已移除本机绝对路径（可用临时目录或相对路径描述）
- [ ] 如运行过 `./scripts/zero-leak-audit.sh`，相关命中已处理或已在交接单说明

## 诊断信息 / Diagnostics

- `spacepro doctor` 的脱敏输出要点：
- 相关日志或临时文件的描述（不要贴本机绝对路径）：
- 是否可稳定复现（稳定 / 偶发 / 仅特定设备或网络）：

## 修复验收 / Acceptance for the fix

- 计划补充的离线回归测试（FakeRunner / 夹具 / 表驱动用例）：
- 期望的错误码或退出码（如行为契约变化）：
- 是否需要真机复验（如是，注明对应 KIT_BACKLOG 的 `Txx` / U 项）：
