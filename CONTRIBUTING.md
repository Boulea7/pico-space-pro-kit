# 贡献指南 / Contributing Guide

本仓库是 **pico-space-pro-kit**：面向 PICO Space Pro（机型 `B3110`，PICO OS 6 / Android 16）的开源工程套件与现场知识库，包含 Go 编写的 `spacepro` CLI 与 MCP 服务、无线桥接与守护脚本、`spatial-lint` 空间 UI 检查器、可复现示例，以及持续维护的缺陷库和踩坑记录。

欢迎任何形式的贡献：一条验证过的发现、一个踩坑记录、一个工具需求、一个硬件问题、一个应用想法，或者一个代码/文档修复。

- 中文是本仓库的主要写作语言，技术术语和命令保留英文。
- 文末有 [English summary](#english-summary)。
- 参与本仓库即表示你同意遵守 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)。
- 安全漏洞不要走公开 Issue，见 [SECURITY.md](SECURITY.md)。

---

## 一、我们需要哪四类输入

| 你想提交的内容 | 用哪个入口 | 说明 |
| :--- | :--- | :--- |
| **发现（Finding）**：在真机或工具链上验证过的事实、命令、行为边界、性能数据 | [`.github/ISSUE_TEMPLATE/finding.yml`](.github/ISSUE_TEMPLATE/finding.yml) | 重点是「可复现、有证据」，例如某条 adb / `spacepro` 命令在某版本上的实际输出 |
| **踩坑（Pitfall）**：遇到的故障、异常、反直觉行为，以及你的绕过办法 | [`.github/ISSUE_TEMPLATE/pitfall.yml`](.github/ISSUE_TEMPLATE/pitfall.yml) | 成熟条目会被维护者整理进 [`docs/PITFALLS_AND_HARDWARE_BUGS.md`](docs/PITFALLS_AND_HARDWARE_BUGS.md) |
| **工具需求（Tool request）**：想要的 CLI 命令、MCP 工具、脚本或自动化 | [`.github/ISSUE_TEMPLATE/tool-request.yml`](.github/ISSUE_TEMPLATE/tool-request.yml) | 写清谁在用（人类 TTY / AI Agent / CI / 设备端脚本）和期望的输入输出 |
| **硬件问题（Hardware bug）**：头显、计算盒、外设、线材、采集卡、麦克风等硬件或固件缺陷 | [`.github/ISSUE_TEMPLATE/hardware-bug.yml`](.github/ISSUE_TEMPLATE/hardware-bug.yml) | 不要填设备序列号；外设型号和连接方式比序列号更有用 |
| **应用想法（App idea）**：围绕 Space Pro 的新应用、新玩法或开源平替想法 | [`.github/ISSUE_TEMPLATE/app-idea.yml`](.github/ISSUE_TEMPLATE/app-idea.yml) | 好想法会进入 [`docs/IDEAS.md`](docs/IDEAS.md) 与选题评估 |
| **代码 / 文档 / 示例修复** | Pull Request | 流程见第三节 |

另外两个已有表单继续服务于工程缺陷与功能建议：

- CLI / MCP / 安装脚本 / 文档 / 示例的缺陷：[`bug_report.md`](.github/ISSUE_TEMPLATE/bug_report.md)
- 新命令、新 MCP 工具、新能力的功能建议：[`feature_request.md`](.github/ISSUE_TEMPLATE/feature_request.md)

如果你的内容不适合任何表单，Issue 选择页始终保留空白 Issue 入口（`blank_issues_enabled: true`）。

### 提交前先查已有资料

很多坑已经有根因和一键修复，提交前请先搜索：

- [`docs/PITFALLS_AND_HARDWARE_BUGS.md`](docs/PITFALLS_AND_HARDWARE_BUGS.md)：缺陷库与踩坑全集（开头有「症状 -> 根因 -> 修复」总览表）
- [`docs/IDEAS.md`](docs/IDEAS.md)：应用想法与可行性评估
- [`docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md)：社区实战工作流
- 已有 Issue 和 PR（按关键词、设备型号、命令名搜索）

重复提交不会加快处理，但补充新证据（新版本、新设备、新复现路径）非常有价值。

### 一条好的社区提交长什么样

1. **环境具体**：设备型号、PICO OS / 固件版本、宿主系统、`spacepro --version`。
2. **步骤可复现**：编号列出操作，命令完整可复制；输出贴脱敏后的原文。
3. **区分事实与推测**：你实际观察到什么，和你猜测的根因分开写。没验证的结论明说「未验证」。
4. **证据齐全**：命令输出、日志片段、截图、录屏；截图先检查没有通知、书签、序列号等隐私。
5. **主动脱敏**：按第四节清单处理，并在表单末尾勾选脱敏确认。

---

## 二、开发环境

代码主体是 Go（`go.mod` 声明 Go 1.24，CI 使用 Go 1.24），另有 Node.js 写的 `spatial-lint`、Shell 脚本、Swift 守护程序和 Android / Web 示例。

必需：

- [Go](https://go.dev/) 1.24+
- [Node.js](https://nodejs.org/) 18+（仅 `tools/spatial-lint` 测试需要，零运行时依赖）
- Bash（macOS / Linux 自带；Windows 上用 WSL 或 Git Bash 跑脚本检查）

按需：

- JDK 21 与 Android SDK（构建 `examples/` 下的 Android 示例时）
- `ruby`（仅用于本地校验 YAML；没有也可以用任意 YAML 解析器）
- `swiftc`（macOS 上类型检查 `tools/spatial-cast/spatial_cast.swift`）
- `ffmpeg`（部分录制相关测试需要）

克隆后先构建一次：

```bash
make build
./bin/spacepro --version
./bin/spacepro doctor --json
```

大部分测试使用 FakeRunner 和合成夹具，**不需要真机，也不允许把测试连到真实 adb 设备**。涉及真机的验收由维护者在自己的设备窗口完成；贡献者可以在 PR 里标注「真机待验」，不要替维护者勾选真机验收项。

---

## 三、构建、测试与提交 PR

### 常用命令

```bash
# 构建 host CLI 与 linux/arm64 的 spacepro-sshd
make build

# Go 静态检查与测试
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...          # 并发、锁、MCP 运行时相关改动必须加 -race

# 聚合门禁（go vet + go test -race + spatial-lint 测试 + 示例 lint
# + 所有 shell 脚本 bash -n + Swift 类型检查 + Python 编译检查）
make test

# MCP 工具计数单一来源台账（改动 MCP 暴露面或读写分类时必跑）
make mcp-counts-check
make mcp-counts-update               # 计数确实变化时，更新 golden 文件
                                      # cmd/spacepro/testdata/mcp_counts.json

# 空间 UI 规则检查器
npm --prefix tools/spatial-lint test
make lint-spatial

# Shell 脚本语法
bash -n scripts/<your-script>.sh
bash -n install.sh

# 公开仓库零泄漏扫描（工作区 + 暂存区）
./scripts/zero-leak-audit.sh

# Markdown 链接检查
python3 -B scripts/check_markdown_links.py
# 或构建后：./bin/spacepro docs check-links

# Android 示例（如改动 examples/ 下 Kotlin / Compose 工程）
JAVA_HOME=<JDK-21 路径> ANDROID_HOME=<Android SDK 路径> \
  ./gradlew --offline --max-workers=2 testDebugUnitTest
```

提交 PR 前至少跑与改动相关的门禁；改了 Go 代码就跑 `go vet ./...` 和 `go test -count=1 ./...`，改了 MCP 面就跑 `make mcp-counts-check`，改了脚本就 `bash -n` 并走查 `--dry-run` 输出。PR 模板里有完整的测试证据清单，按实际运行结果填写，不要照抄未执行的命令。

### 分支与流程

1. Fork 仓库并克隆你的 fork。
2. 从最新 `main` 建分支，命名按类型来：`feat/<short-topic>`、`fix/<short-topic>`、`docs/<short-topic>`、`test/<short-topic>`。
3. 一个分支 / 一个 PR 只做一件事；无关的格式化、重命名请拆开。
4. 按上面的命令验证，补齐离线回归测试（新行为要有表驱动 / 夹具测试，不允许删测试来过关）。
5. 推送你的分支，在 GitHub 上开 PR，填写 [`.github/PULL_REQUEST_TEMPLATE.md`](.github/PULL_REQUEST_TEMPLATE.md)。
6. CI 全绿、维护者 review 通过后合并。

### 提交信息

- 提交信息用**英文**，简洁说明改了什么（what and why），一行主题 + 必要时正文。
- 推荐使用 Conventional Commits 前缀：`feat:`、`fix:`、`docs:`、`test:`、`refactor:`、`build:`、`ci:`、`chore:`。
- 示例：
  - `fix(mac): mute guard re-applies CoreAudio mute after ps_server reconnect`
  - `docs(community): add finding and pitfall issue forms`
  - `feat(mcp): expose wireless doctor as read-only tool`
- 主题行建议不超过 72 个字符；正文解释动机和契约变化，不要贴大段日志。

---

## 四、隐私与脱敏规则（硬性要求）

本仓库是公开仓库，所有 Issue、PR、评论、测试夹具、文档、截图和提交历史都可能被所有人看到。提交前必须确认不含以下内容：

- **设备序列号**：`adb devices` 里的序列号（USB 通道常见 `PB3110...` 形式）、设备标签照片上的序列号；用 `<serial>` 占位。
- **网络地址**：局域网 IP、Tailscale CGNAT 地址、公网 IP、IPv6 地址、路由器管理地址；用 `<headset-ip>` 占位。
- **个人联系方式**：手机号、邮箱、微信 / QQ / 微信号。
- **凭据与密钥**：密码、各类访问令牌（GitHub Token、API Key 等）、Cookie、私钥、SSH 私钥块、Wi-Fi 密码、密码管理器条目内容。
- **公司内部信息**：公司内部主机名 / IP / 仓库路径、内部文档、同事真实姓名、未公开的产品信息。
- **本机绝对路径**：形如用户目录下的绝对路径（包含你的系统用户名）；改用相对路径或 `~` 描述，例如写 `~/.ssh/config.d/spacepro.conf` 而不是 `/Users/<用户名>/.ssh/...`。
- **截图 / 录屏中的隐私**：通知内容、聊天窗口、浏览器书签栏、文件名、账号头像、序列号贴纸。

工具帮助：

- 设备回执和 JSON 输出先过 `spacepro redact`，或用 `--json` 输出后人工脱敏，保留 `error.code` / `error.category` 等排障字段。
- 提交前运行 `./scripts/zero-leak-audit.sh`，它同时扫描工作区和暂存区。
- Issue 表单末尾有「是否已脱敏」确认项；没有完成脱敏的提交会被要求补充处理。

如果发现凭据已经误提交：**立即吊销或轮换该凭据**（删除文件或新开一个删除提交并不能让历史中的密钥失效），然后按 [SECURITY.md](SECURITY.md) 的私密渠道报告。

---

## 五、内容与写作约定

- 中文优先，直白写清楚操作和结论；不堆形容词，不用「赋能」「打造」「一站式」「极致」这类空话。
- 明确区分三类陈述：**已验证事实**（给出命令 / 证据 / 日期）、**官方说法**（链接官方文档）、**推测**（标注「推测」「未验证」）。
- 第三方产品、应用和 IP 名称只在兼容性、对比和引用必要时出现；本仓库自有产品文案不使用第三方 IP 名称。
- 新增文档要加入正确的相对链接；改动文档后跑链接检查。
- 引用外部项目时给出可访问的开源仓库链接，不要引用任何内部服务。

---

## 六、行为准则与安全

- 社区互动遵循 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)（Contributor Covenant 中文版精简）。
- 发现安全漏洞请按 [SECURITY.md](SECURITY.md) 通过 GitHub Security Advisories 私密报告，不要开公开 Issue。
- 维护者是 [Boulea7](https://github.com/Boulea7)；仓库的维护者与工具致谢见 [CONTRIBUTORS.md](CONTRIBUTORS.md)，引用本仓库可用 [CITATION.cff](CITATION.cff)。

---

## English summary

**What we need.** Contributions to `pico-space-pro-kit` come in five intake channels, each with a Chinese GitHub Issue Form under `.github/ISSUE_TEMPLATE/`: verified **findings** (`finding.yml`), field **pitfalls** with workarounds (`pitfall.yml`), **tool requests** for CLI/MCP/script work (`tool-request.yml`), **hardware bugs** for the PICO Space Pro B3110 and peripherals (`hardware-bug.yml`), and **app ideas** (`app-idea.yml`). Code, test and docs fixes go through a pull request using `.github/PULL_REQUEST_TEMPLATE.md`. The existing `bug_report.md` and `feature_request.md` forms remain for CLI/MCP defects and feature proposals.

**Before you file.** Search `docs/PITFALLS_AND_HARDWARE_BUGS.md`, `docs/IDEAS.md` and existing issues first. A good report has the device model, PICO OS/firmware version, host OS, `spacepro --version`, numbered reproducible steps, expected vs. actual behavior, redacted evidence, and an explicit redaction confirmation.

**Development.** Go 1.24+ and Node.js 18+ are required; JDK 21 + Android SDK are optional for Android examples. Build with `make build`; run `go vet ./...`, `go test -count=1 ./...` (add `-race` for concurrency/MCP changes), `make test` for the full gate, `make mcp-counts-check` after any MCP surface change, `npm --prefix tools/spatial-lint test` and `make lint-spatial` for the linter, `bash -n` on changed shell scripts, and `./scripts/zero-leak-audit.sh` before committing. Tests use fakes and fixtures; never point tests at a real adb device.

**Commits.** Write commit messages in English, concise and focused on what changed; Conventional Commits prefixes (`feat:`, `fix:`, `docs:`, `test:`, `refactor:`, `build:`, `ci:`) are recommended. One commit or PR per logical change.

**Privacy is a hard rule.** Never commit device serial numbers, IP addresses, phone numbers, email addresses, tokens, passwords, cookies, private keys, Wi-Fi credentials, corporate internal information, or absolute home-directory paths. Use placeholders such as `<serial>` and `<headset-ip>`, redact device output with `spacepro redact`, and run `./scripts/zero-leak-audit.sh`. If a secret is committed, rotate it immediately and report privately per `SECURITY.md`.

**Conduct and security.** Participation is governed by `CODE_OF_CONDUCT.md`. Report security vulnerabilities privately through GitHub Security Advisories as described in `SECURITY.md`; do not open public issues for them.
