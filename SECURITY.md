# 安全策略 / Security Policy

## 私下报告安全问题

如果你发现 `pico-space-pro-kit` 中的安全漏洞、凭据泄漏、不安全默认配置或供应链问题，**请不要在公开 Issue、PR 或评论中披露**。

请使用 GitHub Security Advisories 的私密报告入口：

**<https://github.com/Boulea7/pico-space-pro-kit/security/advisories/new>**

这是本仓库唯一的漏洞报告渠道，不提供邮箱。报告时请尽量包含：

- 问题类型（命令注入、路径穿越、凭据泄漏、不安全默认值、依赖风险、脚本任意执行等）；
- 影响组件与版本：`spacepro --version`、Commit 号、操作系统与架构；
- 复现步骤或最小演示（PoC），以及预期与实际行为；
- 影响评估：能否触及设备、网络、凭据或其他用户；
- 你建议的修复方向（如有）。

报告中的证据同样需要脱敏：不要包含真实令牌、密码、私钥、设备序列号、IP 地址或个人信息，用 `<token>`、`<serial>`、`<headset-ip>` 等占位符代替。

## 响应与披露

- 维护者会尽快确认收到报告（通常在数日内），并评估影响、修复和发布安排。
- 这是个人维护的开源项目，没有正式 SLA，但每一份报告都会被认真处理。
- 修复发布后，我们会在 GitHub Security Advisory 和 Release Notes 中说明问题与致谢（除非报告者希望匿名）。
- 在修复可用之前，请不要公开细节或利用该问题访问超出验证范围的系统。

## 支持的版本

| 版本 | 安全修复 |
| :--- | :--- |
| 最新 Release（当前 `v0.3.x`）与 `main` 分支 | 是 |
| 更早的 Release | 请先升级到最新版再报告 |

## 安全范围

本策略覆盖：

- `cmd/spacepro`（CLI 与 `spacepro mcp serve` MCP 服务）与 `cmd/spacepro-sshd`；
- `scripts/`、`install.sh`、`tools/spatial-lint`、`tools/spatial-cast`；
- `examples/` 中的构建脚本、清单与配置；
- `.github/workflows/` 中的 CI / Release 配置。

以下不在本仓库安全策略范围内，请联系对应厂商或项目：

- PICO 官方固件、PICO OS、PICO CLI 与官方开发者插件本身的漏洞；
- 第三方应用（串流、AI 运行时、开源依赖等）的漏洞；
- 需要物理接触已解锁或被篡改设备才能利用的问题；
- 你自己环境中的凭据管理失误（但如果仓库文档或脚本引导了不安全做法，欢迎报告）。

## 误提交密钥怎么办

如果发现令牌、私钥、密码或其他凭据被提交到了公开仓库历史：

1. **立即吊销或轮换该凭据**——删除文件或新增一个删除提交不能让 Git 历史中的密钥失效，爬虫和缓存可能已经抓取；
2. 通过上面的私密入口告知维护者，说明凭据类型和大致暴露时间；
3. 维护者会评估是否需要清理历史，并在必要时发布说明。

提交前请运行 `./scripts/zero-leak-audit.sh`，并参考 [CONTRIBUTING.md](CONTRIBUTING.md) 的隐私规则。

## 安全研究约定

欢迎负责任的安全研究：只在证明问题所必需的范围内操作，不破坏数据、不影响服务和其他用户、不访问无关信息。我们不会对善意研究采取法律行动。

---

## English

Report security vulnerabilities **privately** through GitHub Security Advisories: <https://github.com/Boulea7/pico-space-pro-kit/security/advisories/new>. There is no email contact. Do not open public issues for vulnerabilities. Include the affected component and version, reproduction steps, impact, and redacted evidence. The latest release (`v0.3.x`) and `main` receive fixes; this is a personal open-source project without an SLA. If a secret was committed, rotate or revoke it immediately and report via the advisory channel. See [CONTRIBUTING.md](CONTRIBUTING.md) for the full privacy and redaction rules.
