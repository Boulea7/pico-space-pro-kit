# 提交你的发现 / Submit Your Findings

这份指南说明怎样把一条在 PICO Space Pro、PICO OS 6 或 `pico-space-pro-kit` 工具链上验证过的发现，变成仓库里可复用的记录。

「发现」包括：一条命令在某个版本上的真实输出、一个系统行为边界、一次网络 / 外设兼容问题、一组性能数据、一处文档勘误。故障 + 绕过办法属于「踩坑」，同样欢迎。

## 提交前先查已有资料

很多坑已经有根因和修复命令，先花两分钟搜索：

1. [文档总索引](../INDEX.md)：按主题找到相关文档。
2. [踩坑与硬件缺陷全集](../PITFALLS_AND_HARDWARE_BUGS.md)：开头有「症状 → 根因 → 修复」总览表。
3. [缺陷台账](../BUG_REPORTS.md)：按 `BUG-2026-NNN` 查状态和反馈渠道。
4. GitHub 已有 Issue / PR：按关键词、设备型号、命令名搜索。

如果已有条目，不要重复开一条：在原 Issue 下补充新证据（新版本、新设备、新复现路径），或在 PR 里补充验证结果。

## 一条好发现的标准

- **环境具体**：设备型号（如 B3110）、PICO OS / 固件版本、宿主系统、`spacepro --version`。
- **步骤可复现**：编号列出操作，命令完整可复制；写清前置条件（USB / 无线、开发者模式、是否佩戴等）。
- **事实与推测分开**：实际观察到的输出是事实；根因判断标注「推测 / 未验证」。
- **证据齐全**：脱敏后的命令输出、日志片段、截图或录屏链接；保留 `error.code` 等排障字段。
- **主动脱敏**：按下面的清单处理，并在提交时确认。

## 提交流程

```mermaid
flowchart TD
    Start["遇到异常，或验证了一个设备 / 工具行为"] --> Search["先查 docs/INDEX.md、踩坑库、缺陷台账和已有 Issue"]
    Search --> Dup{"已有相同条目？"}
    Dup -- "是" --> Add["在原 Issue 或条目下补充新证据：新版本、新设备、新复现路径"]
    Dup -- "否" --> Write["按 findings/TEMPLATE.md 整理九节内容"]
    Write --> Redact["脱敏：spacepro redact 或手工替换，逐项核对清单"]
    Redact --> Route{"选择提交方式"}
    Route -- "快速反馈" --> Form["填写 GitHub 表单 finding.yml 或 pitfall.yml"]
    Route -- "结构化档案" --> PR["Fork 仓库，新建 docs/finding-* 分支，新增 findings/FINDING-NNN-*.md 并开 PR"]
    Form --> Triage["维护者 triage：复现、分级、编号"]
    PR --> Triage
    Triage --> Verify{"证据充分且可复现？"}
    Verify -- "需要补充" --> Write
    Verify -- "确认" --> Merge["合并 findings 档案"]
    Merge --> Promote["成熟条目整理进 PITFALLS_AND_HARDWARE_BUGS.md 或 BUG_REPORTS.md"]
    Promote --> Thanks["在文档或 Release 说明中致谢"]
    Add --> End["完成"]
    Thanks --> End
```

## 路线 A：GitHub 表单（最快）

打开 [Issues 页面](https://github.com/Boulea7/pico-space-pro-kit/issues/new/choose)，按内容选表单：

- [发现记录 finding.yml](../../.github/ISSUE_TEMPLATE/finding.yml)：验证过的事实、命令行为、性能数据。
- [踩坑 pitfall.yml](../../.github/ISSUE_TEMPLATE/pitfall.yml)：故障现象、反直觉行为和绕过办法。
- [硬件问题 hardware-bug.yml](../../.github/ISSUE_TEMPLATE/hardware-bug.yml)：头显、外设、线材、采集卡等硬件或固件缺陷（不要填序列号）。
- [工具需求 tool-request.yml](../../.github/ISSUE_TEMPLATE/tool-request.yml) 与 [应用想法 app-idea.yml](../../.github/ISSUE_TEMPLATE/app-idea.yml)：不是发现，但同样欢迎。

表单字段与 [`findings/TEMPLATE.md`](../../findings/TEMPLATE.md) 的九节一一对应；末尾的脱敏确认项必须勾选。

## 路线 B：PR 提交结构化档案

适合希望把记录直接沉淀进 [`findings/`](../../findings/README.md) 目录的贡献者：

```bash
# 1. Fork 后克隆你的 fork
git clone https://github.com/<your-github-user>/pico-space-pro-kit.git
cd pico-space-pro-kit

# 2. 从最新 main 建文档分支
git checkout -b docs/finding-mac-local-network

# 3. 复制模板并填写（一条发现一个文件）
cp findings/TEMPLATE.md findings/FINDING-000-mac-local-network.md
#    编辑 findings/FINDING-000-mac-local-network.md，按九节写全

# 4. 提交前门禁
python3 -B scripts/check_markdown_links.py
./scripts/zero-leak-audit.sh

# 5. 提交并推送（提交信息用英文 Conventional Commits）
git add findings/FINDING-000-mac-local-network.md
git commit -m "docs(findings): add mac local network permission finding"
git push origin docs/finding-mac-local-network

# 6. 在 GitHub 开 PR，填写 .github/PULL_REQUEST_TEMPLATE.md 的测试与证据清单
```

PR 只放这一条发现相关的文件；不要顺手改无关文档。维护者 review 时会分配正式编号 `FINDING-NNN`，并可能要求补充复现证据。

## 脱敏清单（硬性要求）

提交前确认内容中没有：

- 设备序列号（用 `<serial>` 占位；USB 序列号常见 `PB3110…` 形式）；
- 局域网 IP、Tailscale CGNAT 地址、公网 IP、IPv6、路由器管理地址（用 `<headset-ip>` 占位；`127.0.0.1` / `::1` 可保留）；
- 手机号、邮箱、微信 / QQ 等联系方式；
- 令牌、密码、Cookie、私钥、SSH 私钥块、Wi-Fi 密码、密码管理器条目；
- 公司内部主机名 / IP / 仓库、同事真实姓名、未公开产品信息；
- 含系统用户名的本机绝对路径（改用相对路径或 `~`）；
- 截图 / 录屏里的通知、聊天、书签栏、账号头像、序列号贴纸。

设备回执和 JSON 输出可以先过 `spacepro redact`；提交前运行 `./scripts/zero-leak-audit.sh`（CI 跑同一套检查）。如果误提交了凭据，立即吊销或轮换，并按 [SECURITY.md](../../SECURITY.md) 私密报告。

## 提交之后

- 维护者会给 Issue 打 `finding` / `needs-triage` 等标签，在设备窗口或离线环境复现。
- 确认的档案合并进 `findings/`；编号和状态记录在档案的 triage 节。
- 反复出现、有通用修复的条目会被整理进 [`PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md)，需要长期跟踪的硬件 / 系统缺陷进 [`BUG_REPORTS.md`](../BUG_REPORTS.md) 并分配 `BUG-2026-NNN`。
- 贡献者会在 [CONTRIBUTORS.md](../../CONTRIBUTORS.md) 和相关 Release 说明中致谢。

安全漏洞不要走公开 Issue 或 findings 目录，请通过 [GitHub Security Advisories](https://github.com/Boulea7/pico-space-pro-kit/security/advisories/new) 私密报告，规则见 [SECURITY.md](../../SECURITY.md)。
