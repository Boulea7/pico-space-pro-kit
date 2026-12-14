# 社区发现档案 / Community Findings

这个目录存放社区提交、经维护者整理的**结构化发现记录**：在 PICO Space Pro、PICO OS 6 或本套件工具链上验证过的事实、行为边界、命令输出和性能数据。

一条合格的发现必须可复现、有证据，并区分「实测到的事实」和「推测的原因」。写作与脱敏要求见 [TEMPLATE.md](TEMPLATE.md) 和[提交指南](../docs/community/SUBMIT_YOUR_FINDINGS.md)。

## 三个入口怎么分工

| 你想做的事 | 入口 | 说明 |
| :--- | :--- | :--- |
| 快速报一条发现 | [GitHub 发现表单](../.github/ISSUE_TEMPLATE/finding.yml) | 结构化字段 + 脱敏确认，适合不想写 Markdown 文件的人 |
| 报故障现象和绕过办法 | [GitHub 踩坑表单](../.github/ISSUE_TEMPLATE/pitfall.yml) | 成熟条目会被整理进踩坑库 |
| 提交一条结构化档案（PR） | 复制 [TEMPLATE.md](TEMPLATE.md) 为 `FINDING-NNN-<slug>.md` | 本目录的正式档案，走 PR review |
| 查已经沉淀的坑 | [踩坑与硬件缺陷全集](../docs/PITFALLS_AND_HARDWARE_BUGS.md) | 「症状 → 根因 → 修复」总览表 + 分条工程记录 |
| 查缺陷编号与状态 | [缺陷台账](../docs/BUG_REPORTS.md) | `BUG-2026-NNN` 登记册 |
| 看完整提交流程 | [提交你的发现](../docs/community/SUBMIT_YOUR_FINDINGS.md) | 流程图、PR 步骤、脱敏清单、triage 去向 |

提交前请先搜索上面的坑库、台账和已有 Issue：重复提交不会加快处理，但给旧条目补充新版本、新设备或新复现路径的证据非常有价值。

## 编号与文件约定

- `FINDING-NNN-<英文短 slug>.md`：真实社区发现。编号由维护者在 triage 时分配；PR 阶段可先用 `FINDING-000-<slug>.md` 占位，合并前由维护者改号。
- `EXAMPLE-NNN.md`：用仓内已验证条目改写的填写示例，用来演示模板，不占用发现编号。
- 每条记录必须包含模板的九节：标题、设备 / 系统版本、类别、现象、原因 / 证据、绕过办法、验证方法、是否脱敏、来源。
- 文件名用小写英文、数字和连字符；一条记录只讲一个发现。

## 档案索引

| 文件 | 类别 | 内容 | 状态 |
| :--- | :--- | :--- | :--- |
| [EXAMPLE-001.md](EXAMPLE-001.md) | 网络 / macOS 权限 | macOS 本地网络隐私墙静默拦截未签名工具的 `No route to host`，用 `tailcat` 回环 `127.0.0.1` 端口绕过 | 填写示例，源自 [`docs/PITFALLS_AND_HARDWARE_BUGS.md`](../docs/PITFALLS_AND_HARDWARE_BUGS.md) §2.2 |

## 隐私是硬规则

本仓库是公开仓库，档案文件、截图和提交历史所有人可见。提交前必须移除设备序列号、私网 / Tailscale / 公网 IP、手机号、邮箱、令牌、密码、私钥、Wi-Fi 密码、公司内部信息和含系统用户名的本机绝对路径；设备回执可先过 `spacepro redact`，提交前跑 `./scripts/zero-leak-audit.sh`。完整清单见 [CONTRIBUTING.md](../CONTRIBUTING.md) 第四节。

安全漏洞不要写进本目录或公开 Issue，请按 [SECURITY.md](../SECURITY.md) 通过 GitHub Security Advisories 私密报告。
