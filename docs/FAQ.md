# PICO Space Pro Kit 常见问题（FAQ）

> **核验基线：2026-12-05。** 本页回答 `pico-space-pro-kit`（`spacepro` CLI / stdio MCP、免 Root 无线桥接、`spatial-lint` 规则器与工程文档库）最常见的 14 个问题。
> 数字口径与证据分级（真机实测 / 官方公开 / 待复测 / 未验证线索）见 [docs 总索引](README.md)，术语对照见 [GLOSSARY.md](GLOSSARY.md)。
> 本页只给直接答案与深度文档入口，细节请点链接，不在此复制长文。

## 问题索引

1. [这是什么？和官方 `@picoxr/pico-cli` 1.0.0、PICO Connect 什么关系？](#q1)
2. [支持哪些设备？旧款 PICO 能用吗？](#q2)
3. [需要 Root 吗？PICO Space Pro 能 Root 吗？](#q3)
4. [必须买京东磁吸镜片或扩展坞吗？](#q4)
5. [3342 和 13342 两个端口有什么区别？](#q5)
6. [MCP 工具到底是 61 个还是 33 个？](#q6)
7. [怎么把 spacepro 接到 Claude Code / Codex 等 MCP 客户端？](#q7)
8. [spatial-lint 的 30 条规则是什么？怎么跑？](#q8)
9. [为什么 `github.com/Boulea7/open-lark`、`persona`、`buffin` 是 404？](#q9)
10. [无线连接失败怎么排查？](#q10)
11. [文档里的真机数字（294 函数 / 170 扩展 / 6.96 ms / 基准）可信吗？](#q11)
12. [怎么跑测试、本地链接检查和泄漏检查？](#q12)
13. [隐私脱敏和 zero-leak 审计覆盖什么？](#q13)
14. [如何贡献代码或报告 bug？](#q14)

---

### Q1

**这是什么？和官方 `@picoxr/pico-cli` 1.0.0、PICO Connect 什么关系？** `pico-space-pro-kit` 是面向**量产锁机 PICO Space Pro**（型号 `B3110` / 高通 `SM8850P` / PICO OS 6 / Android 16）的 Agent-First 工程套件：一个 Go 编写的 `spacepro` 超级 CLI（项目口径 13 个命令组，外加独立的 `doctor` 顶层审计；`--help` 共列 14 个非内置命令）加 stdio MCP 服务（v0.3.0 实测 61 个工具），外加免 Root 无线桥接（`spacepro-sshd` + tailcat）、macOS CoreAudio 护麦与保活、`spatial-lint` 30 条规则、7 个技术栈 examples 和整套工程文档。

它是 **value-add 编排层**，不重新实现设备协议：底层调用 `adb` 与官方 [`@picoxr/pico-cli@1.0.0`](https://www.npmjs.com/package/@picoxr/pico-cli)（2026-12-05 npm latest 核验为 1.0.0），并与官方 PICO Connect（PICO 互联，[官网](https://www.picoxr.com/cn/software/pico-connect)）共存。官方工具提供设备能力与串流，本套件把这些能力组织成带 JSON envelope、退出码、脱敏和安全护栏的稳定契约，供人和 AI Agent 调用；同时明确禁止杀掉 PICO Connect 的 `ps_server`、禁止与 PDC 投屏接管并发。

深入阅读：[根 README](../README.md) · [工具链与工作流](getting-started/TOOLCHAIN_AND_WORKFLOWS.md) · [spacepro 技能契约](../skills/spacepro/SKILL.md)

### Q2

**支持哪些设备？旧款 PICO 能用吗？** 主力且唯一完整验收的对象是**量产零售 PICO Space Pro**：机型标识 `B3110`、平台 `SM8850P`（主板代号 `canoe`、设备代号 `swan`）、PICO OS 6（实测 `6.3.0`）、Android 16（SDK 36）、GKI 内核 `6.12.58`，中国大陆 GMS-Free 固件。

旧款 PICO 设备（Neo 3、PICO 4 / PICO 4 Pro 等）上，通用 ADB、官方 `pico-cli` 与部分只读命令**可能可以运行**，但 Android 16 TLS 无线调试、16 KB ELF 预检、294 项 App Functions、170 个 OpenXR 扩展计数、内存与延迟数字全部针对 B3110 真机采集，**未在旧机型验收**。在旧设备上遇到属性、端口或行为差异，以 `./bin/spacepro doctor` 和 `./bin/spacepro system root-check --json` 的实测输出为准。

深入阅读：[SM8850P 离线硬件基线](device-field-notes/SM8850P_OFFLINE_BENCHMARKS.md) · [内置工具与架构](spatial-development/BUILTIN_TOOLS_AND_ARCHITECTURE.md) · [Root 与 Bootloader 专题](root/ROOT_AND_BOOTLOADER.md)

### Q3

**需要 Root 吗？PICO Space Pro 能 Root 吗？** **不需要 Root，本套件全部功能都在官方锁机态运行。** 关于“能不能 Root”，2026-12-05 的只读核查 verdict 是一句话：量产 B3110 的 Bootloader 处于硬件锁定（`ro.boot.flash.locked=1`、`ro.boot.verifiedbootstate=green`、`ro.boot.vbmeta.device_state=locked`、`ro.debuggable=0`、SELinux Enforcing），截至该日**没有公开解锁 Token 或官方工程解锁通道**。

本项目的立场是**不绕过锁机**：不提供 exploit、不指导盲目 `fastboot flashing unlock` 或刷未签名 `init_boot`；[`scripts/spacepro-root-helper.sh`](../scripts/spacepro-root-helper.sh) 的 `flash` 子命令有双重锁状态闸门，只在设备已真正解锁（`flash.locked=0` 且 verifiedbootstate 为 `orange`）时才生成 slot-aware fastboot 命令，锁机即 ABORT。锁机态的能力底座是可写可 exec 的 `/data/local/tmp`（f2fs），在上面常驻纯静态 Go 的 `spacepro-sshd` 与 tailcat 即可。未来若官方放开解锁，Android 16 GKI 6.12.58 的 A/B `init_boot` 理论上可适配 Magisk/KernelSU——文档记录的是核查路径，不是解锁教程。

深入阅读：[Root 与 Bootloader 专题](root/ROOT_AND_BOOTLOADER.md) · [锁机边界与四层无线架构](networking/WIRELESS_AND_NETWORKING.md) · 运行 `./bin/spacepro system root-check`

### Q4

**必须买京东磁吸镜片或扩展坞吗？** **都不必须。** 官方磁吸近视镜片是可选配件，作用是替代框架眼镜、保护 Pancake 镜片并保持眼动追踪 / ETAF 精度；PICO Connectivity Dock（DP-PCVR 扩展坞公测）面向需要 DisplayPort 直连 PCVR 或多显示输出的用户。普通开发、ADB 无线桥接、MCP 接线、spatial-lint 和 examples 验证只需要一根全功能 USB-C 数据线（首次引导）和 Wi-Fi。

官方软件（PICO Connect、PICO Developer Center、`@picoxr/pico-cli`）均免费；官方与配件链接、扩展坞公测问卷的注意事项（个人专属问卷 URL 不要公开分享）统一放在工具链文档和零基础手册中。入口页 README 不再放带货链接与价格推荐。

深入阅读：[工具链与工作流（含官方/配件链接）](getting-started/TOOLCHAIN_AND_WORKFLOWS.md) · [Agent 零基础上手手册](getting-started/AGENT_ONBOARDING_PLAYBOOK.md) · [PICO Connect 官网](https://www.picoxr.com/cn/software/pico-connect)

### Q5

**3342 和 13342 两个端口有什么区别？** 它们是**同一个 PicoCast HTTP-FLV 服务的两端**：`3342` 是头显设备端监听的端口（设备上的 PicoCast，提供 `3840×2160@30` HTTP-FLV）；`13342` 是 Mac 上的回环入口 `127.0.0.1:13342`，由 `wireless bridge-install` 安装的 tailcat forward LaunchAgent（或手工 `adb forward tcp:13342 tcp:3342`）映射到设备 `:3342`。所以 OBS / ffmpeg 拉流地址是 `http://127.0.0.1:13342/test.flv?abr_pts=-800`，而不是设备上的 3342。

同一套“设备端口 → Mac 回环端口（加 10000）”约定还有两组，容易混淆的根源是把设备端端口和主机回环端口并列书写：

| 服务 | 设备端端口 | Mac 回环入口 | 典型用法 |
| :--- | :--- | :--- | :--- |
| ADB（`tcpip` / TLS 无线调试） | `:5555` | `127.0.0.1:15555` | `adb -s 127.0.0.1:15555 devices` |
| `spacepro-sshd` | `:2222` | `127.0.0.1:12222` | `ssh -p 12222 shell@127.0.0.1` |
| PicoCast HTTP-FLV | `:3342` | `127.0.0.1:13342` | `http://127.0.0.1:13342/test.flv?abr_pts=-800` |

纯 Wi-Fi 同网段时也可以直接访问 `http://<headset-ip>:3342/...`，但 macOS「本地网络」隐私权限可能拦截 OBS 等桌面 App；走回环映射可绕过该限制。注意方向相反的 `adb reverse` / `ssh -R` 是把 Mac 上的伴随应用端口映射进头显，见 Q10 与 [GLOSSARY](GLOSSARY.md)。

深入阅读：[无线与网络](networking/WIRELESS_AND_NETWORKING.md) · [投屏与避坑](device-field-notes/PITFALLS_AND_HARDWARE_BUGS.md)

### Q6

**MCP 工具到底是 61 个还是 33 个？** **两个数字都对，取决于启动参数。** `spacepro mcp serve` 默认 `--readonly`（该标志默认 `true`），只暴露 **33 个只读工具**（工具注解 `readOnlyHint=true`）；显式加 `--allow-write` 后工具目录为 **61 个 = 33 个 read + 28 个 write**。以上计数在 v0.3.0 二进制上用 `mcp tools --json` 实测复核（`count` 分别为 33 和 61）。

写工具对应 CLI 中标注 `[W]` / `[W!]` 的变更类命令，仍受 `--dry-run` 预览、`--confirm` 确认和退出码 4（需要确认）约束；MCP 服务在未传 `--allow-write` 时会直接阻断变更类调用。随时可用 `./bin/spacepro mcp tools`（人类表）或 `./bin/spacepro mcp tools --allow-write --json`（机器目录）核对，工具名遵循 `spacepro_<命令组>_<子命令>`（连字符转下划线）。

深入阅读：[spacepro 技能契约](../skills/spacepro/SKILL.md) · [术语表：MCP](GLOSSARY.md)

### Q7

**怎么把 spacepro 接到 Claude Code / Codex 等 MCP 客户端？** 先 `make build` 生成 `bin/spacepro`，然后在客户端的 MCP 配置里加入最小 stdio 服务（Claude Code、Codex、Cursor、Antigravity 等兼容同一 `mcpServers` 结构；`command` 必须是二进制的**绝对路径**）：

```json
{
  "mcpServers": {
    "spacepro": {
      "command": "/绝对路径/pico-space-pro-kit/bin/spacepro",
      "args": ["mcp", "serve", "--readonly"]
    }
  }
}
```

建议先用默认 `--readonly`（33 个只读工具）；确认 Agent 需要自主执行安装、改设置等变更时，再把参数换成 `["mcp", "serve", "--allow-write"]`。

此外可以把技能说明导出到客户端技能目录：`./bin/spacepro skill export --target claude-code --out <技能目录>`，`--target` 支持 `claude-code`、`codex`、`antigravity`、`cursor`、`all`。**导出长版与签入紧凑 SKILL 的区别**：仓内签入的 [`skills/spacepro/SKILL.md`](../skills/spacepro/SKILL.md) 是随仓库评审维护的紧凑契约（当前 65 行、约 880 词，命令组、退出码、8 条硬护栏）；导出器按目标客户端生成更长的版本（v0.3.0 的 `claude-code` 产物实测 1451 词 / 10,718 字节，含更多接线与示例说明）。MCP 提供“能调用什么”，SKILL 提供“何时、按什么护栏调用”，两者互补。

深入阅读：[Zero-to-Hero 手册 Phase 4](../skills/spacepro-zero-to-hero/SKILL.md) · [Agent 零基础上手手册](getting-started/AGENT_ONBOARDING_PLAYBOOK.md)

### Q8

**spatial-lint 的 30 条规则是什么？怎么跑？** `spatial-lint` 是仓内自带的**零依赖 Node.js（>=18）静态规则器**，把 PICO 官方空间 UI 反例和 visionOS → PICO OS 6 迁移 / 平台规范编码为 **30 条规则**：

- **`CE-001`–`CE-016`（16 条）**：空间 UI 反例，例如不透明窗板替代 Cloud Crystal 玻璃（CE-001）、过细/过小字体（CE-002）、表头与数据列锚错位（CE-003）、重复标题栏（CE-004）、滚动容器缺 `min-height: 0`（CE-008）、用裸 `div`/`Box.clickable` 重造标准控件（CE-010）、弹窗缺关闭生命周期（CE-011）等。
- **`SP-*`（14 条）**：平台与工程门禁，包括 `SP-MANIFEST-001/002`（`xr_main_scene` 与 `baseplate_visibility: hidden`）、`SP-A11Y-001`（禁止打开即 autoFocus 键盘陷阱）、`SP-ERG-001/002/003`（60px/60dp 命中区、16/24px 间距、hover 布局抖动）、`SP-ANDROID-001..004`（空间元数据、arm64/16KB 打包、权限与 vibelab 一致、release cleartext）、`SP-PXRC-R1001`（R1001 图标不透明红线）、`SP-VIBELAB-001`（素材尺寸）、`SP-ELF-16K`（ELF `p_align >= 0x4000`）、`SP-WEBSPATIAL-001`（Ornament 禁用顶部锚点）。

运行方式：`node tools/spatial-lint/cli.mjs --strict <目录>`（`--strict` 下 warning 也导致失败，适合 CI）；`--json` 输出机器结果，`--rules` 列出全部规则；可用 `// spatial-lint-disable-next-line <规则ID>` 做单行豁免。2026-12-05 复跑：`--strict examples/` 扫描 49 个文件为 0 error / 0 warning，`npm --prefix tools/spatial-lint test` 34 个测试全部通过。

深入阅读：[spatial-lint README](../tools/spatial-lint/README.md) · [分发与商店规范](spatial-development/DISTRIBUTION_AND_STORE.md) · [全栈空间开发路线](spatial-development/SPATIAL_DEV_ROUTES.md)

### Q9

**为什么 `github.com/Boulea7/open-lark`、`persona`、`buffin` 是 404？** 因为这三个是**私有 / 本地伴随项目，没有公开 GitHub 仓库**：按权威台账口径，OpenLark 是个人 Lark/飞书本地助手（含本地 API 与配套脚本），Persona 是私有空间 AI 伙伴项目，Buffin 是私有伴随项目。Zero-to-Hero 手册里的自动配对脚本（如 `open-lark/scripts/spacepro-provision-local.sh`、`persona/scripts/spacepro-auto-pair.sh`）属于这些兄弟仓，不在本 kit 仓内。

**kit 本身独立可用**：CLI、MCP、无线桥接、spatial-lint、examples 与文档都不依赖这三个仓；它们只在 Zero-to-Hero 手册的全生态自动配对（provisioning）流程中作为可选伴随应用出现。公开生态的权威台账是 **20 个公开伴随仓**（`netsight-mr` + 19 个 `*-xr`，含 NetSight MR `:9477`、HoloVoice XR `:9488`、GazeDrop XR `:9499` 等）。[`scripts/verify-all-repos.sh`](../scripts/verify-all-repos.sh) 的 8 仓验收矩阵 = kit 自身 + 这 3 个私有兄弟 + 4 个早期公开仓；全新 clone 后它报这 3 个仓缺失是预期行为，该脚本是维护者全量生态验收工具，不是普通用户的安装前提。

深入阅读：[伴随应用台账（20 公开仓 + 3 私有项目说明）](ecosystem/COMPANION_APPS_CATALOG.md) · [根 README 生态画廊](../README.md)

### Q10

**无线连接失败怎么排查？** 按固定顺序做只读诊断：先 `./bin/spacepro doctor`（USB / Wi-Fi 频段 / pico-cli / PDC 与 PICO Connect 冲突 / VPN / Mac Watch 总览），再 `./bin/spacepro wireless status`（频段、ADB TCP/TLS 端口、`spacepro-sshd`、tailcat、mDNS），最后 `./bin/spacepro wireless doctor`（桥接 LaunchAgent、SSH 别名、UsbFfs 回归核查）。

常见根因与处置：数据线是充电线或头显未授权 USB 调试（重新插线并在头显内点“一律允许”）；头显驻留 2.4 GHz（把路由器 SSID 拆分并锁定 5/6 GHz）；macOS 本地网络隐私静默拦截未签名进程（改用 tailcat 回环 `127.0.0.1:{15555,12222,13342}`）；Android 16 Phantom Process Killer 杀掉后台守护（`./bin/spacepro system phantom-fix --confirm`）；FlClash TUN 与官方 Tailscale 抢 Android 唯一 `VpnService`（二选一，或用不占 VPN 的 sshd/tailcat）；整机重启后设备端 `:5555` 复位，改用 Android 16 TLS 无线调试或重跑 `./bin/spacepro wireless bootstrap`。

一条最重要的禁令：**无线 parity 运行时绝不要对 USB 串口执行 `adb reverse`**——这会把设备端隧道覆写到 `UsbFfs` 传输，拔掉 USB 时全部反向端口被清空。反向隧道只能绑在无线 `127.0.0.1:15555` 上，或走 `spacepro-sshd` 的 `ssh -R`。

深入阅读：[无线与网络（四层架构）](networking/WIRELESS_AND_NETWORKING.md) · [Mac 连接排障决策树](device-field-notes/MAC_CONNECTION_TROUBLESHOOTING.md) · [实战缺陷库](device-field-notes/PITFALLS_AND_HARDWARE_BUGS.md) · [Zero-to-Hero Phase 2](../skills/spacepro-zero-to-hero/SKILL.md)

### Q11

**文档里的真机数字（294 函数 / 170 扩展 / 6.96 ms / 基准）可信吗？** 按证据分级看，不能把所有数字当成同一强度的结论：

- **仓内可复现的工程计数**：61/33 个 MCP 工具、30 条 lint 规则、49 个 examples 文件 0 error、34 个 lint 测试、13 个命令组。本次整理 FAQ 时已实际构建 v0.3.0 CLI 并复跑 lint 与测试，计数与文档一致。
- **真机只读采集事实**：294 个 App Functions / 14 个包（`pico-cli app-function list` 导出脱敏）、170 个 OpenXR 扩展（提取 `libpxrruntime.so`）、锁机属性、内存与 UFS 基线。文档标注了采集命令与核验基线（2026-12-02 至 05，PICO OS `6.3.0`），可用 `spacepro xr app-function list`、`spacepro xr openxr-probe`、`spacepro system root-check` 独立复跑。
- **环境相关现场值与工程估算**：`~6.96 ms` 是同一局域网内 tailcat UDP P2P 往返的一次现场测量（记录在缺陷库），是该网络条件下的实测值，不是通用延迟保证；离线推理的 tok/s / RTF 类数字，基准文档明确区分“真机采集”与“可复现基准命令 / 预算”，没有杜撰未经实跑的性能数。

证据口径分四级：**真机实测 / 官方公开 / 待复测 / 未验证线索**。本页整理时只核验了文档与代码、CLI 的自洽性、计数和链接，**没有连接头显重新采集设备数据**；赛事日期、价格、软件版本等强时效信息请按 2026-12-05 基线日期复核。

深入阅读：[docs 总索引（核验基线与证据口径）](README.md) · [离线 AI 硬件基准](device-field-notes/SM8850P_OFFLINE_BENCHMARKS.md) · [App Functions 目录](spatial-development/APP_FUNCTIONS_CATALOG.md) · [内置工具与架构](spatial-development/BUILTIN_TOOLS_AND_ARCHITECTURE.md)

### Q12

**如何跑测试与本地链接 / 泄漏检查？** 仓库有三道本地门禁，提交前建议全部通过：

```bash
make test                      # go vet + go test -race ./... + spatial-lint 测试 +
                               # --strict examples/ + 全部脚本 bash -n + Swift typecheck + py_compile
bash scripts/check-local-links.sh   # 递归检查 README 与 docs/ skills/ tools/ examples/ 的本地相对链接
./scripts/zero-leak-audit.sh   # 序列号 / 内网 IP / token / 私钥泄漏审计
```

单独跑 spatial-lint 测试与扫描：`npm --prefix tools/spatial-lint test` 和 `node tools/spatial-lint/cli.mjs --strict examples/`。链接检查器递归覆盖 README、`docs/`、`skills/`、`tools/` 与 `examples/` 的本地相对链接，已纳入 CI 与 `make test`，也可单独运行 `make check-links`。

深入阅读：[Makefile](../Makefile) · [链接检查脚本](../scripts/check-local-links.sh) · [零泄漏审计脚本](../scripts/zero-leak-audit.sh) · [CI 工作流](../.github/workflows/ci.yml)

### Q13

**隐私 / 脱敏与 zero-leak 审计覆盖什么？** 分运行时和提交前两层。运行时，`--json` 输出的 envelope **默认开启 redact**（实现见 `internal/cli/redact.go`），自动掩码设备序列号（`PB3110` 开头的完整串）、RFC1918 内网地址、Tailscale CGNAT 地址、token 与私钥材料；只有在本机调试且明确加 `--no-redact` 时才输出原值。

提交前，[`scripts/zero-leak-audit.sh`](../scripts/zero-leak-audit.sh) 同时扫描工作树（已跟踪 + 未跟踪但未被 ignore 的文件）和 git 暂存区，覆盖：PICO 序列号模式、CGNAT 网段、RFC1918 私有 IPv4、常见 token 前缀（GitHub / Tailscale / OpenAI 风格）、私钥块与 SSH 公钥材料。命中时只报告 `文件:行号`，**不回显密钥内容**。文档写作的脱敏惯例是：IP 用 `<headset-ip>` 之类占位符、序列号写成 `PB3110****` 掩码、不写本机绝对路径、真实姓名、个人邮箱手机号、机器名与公司内部系统名；官方公开联系邮箱（如 `service@picoxr.com`）属于可保留的公开信息。

深入阅读：[zero-leak-audit 脚本](../scripts/zero-leak-audit.sh) · [SKILL 硬护栏](../skills/spacepro/SKILL.md) · [docs 总索引](README.md)

### Q14

**如何贡献 / 报 bug？** 欢迎四类贡献：给 `spatial-lint` 加规则或反例、扩展 `spacepro` CLI / MCP 工具、完善 `examples/` 技术栈样例、补充或修正文档与现场笔记。开始前请读 [`CONTRIBUTING.md`](../CONTRIBUTING.md) 与 [PR 模板](../.github/pull_request_template.md)；报 bug 用 GitHub Issues 的 [bug 报告表单](../.github/ISSUE_TEMPLATE/bug_report.yml)，新功能用 feature 请求表单。

安全漏洞不要开公开 issue，按 [`SECURITY.md`](../SECURITY.md) 的 GitHub private advisory 路径私密报告；使用与分流见 [`SUPPORT.md`](../SUPPORT.md)。提交前请本地过一遍 Q12 的三道门禁；使用 AI 辅助生成的代码或文档，需要在 PR 模板中如实披露。

深入阅读：[贡献指南](../CONTRIBUTING.md) · [Issue 模板目录](../.github/ISSUE_TEMPLATE/bug_report.yml) · [根 README 贡献章节](../README.md)

---

## 相关页面

- [docs 总索引](README.md)：分组导航、三条阅读路径、三张架构图与证据口径说明
- [GLOSSARY 术语表](GLOSSARY.md)：约 45 条中英术语，按主题分组
- [Root 与 Bootloader 专题](root/ROOT_AND_BOOTLOADER.md)：B3110 锁机核查与未来路径
- [伴随应用台账](ecosystem/COMPANION_APPS_CATALOG.md)：20 个公开仓库与 3 个私有伴随项目
- [根 README](../README.md)：30 秒快速开始、能力矩阵与架构图
