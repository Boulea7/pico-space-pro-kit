# PICO Space Pro Kit 常见问题（FAQ）

> **核验基线：`2026-12-15`**。本页集中回答 `pico-space-pro-kit` 工具套件以及 **PICO Space Pro 首发两周（12-02 → 12-15）** 开发者与用户最高频的 **24 个问题**。  
> 术语对照见 [`GLOSSARY.md`](GLOSSARY.md)，首发两周社区综述与 20 条辟谣见 [`COMMUNITY_INTELLIGENCE_202612.md`](COMMUNITY_INTELLIGENCE_202612.md)，结构化坑库见 [`pitfalls/registry.yaml`](pitfalls/registry.yaml)。

## 问题索引

### 工具套件与开发基础（Q1–Q14）
1. [这是什么？和官方 `@picoxr/pico-cli` 1.0.0、PICO Connect 什么关系？](#q1)
2. [支持哪些设备？旧款 PICO 能用吗？](#q2)
3. [需要 Root 吗？零售版 PICO Space Pro 的锁机边界是什么？](#q3)
4. [必须买官方蔡司磁吸镜片或扩展坞吗？](#q4)
5. [3342 和 13342 两个端口有什么区别？](#q5)
6. [MCP 工具到底有多少个？怎么核对实时真值？](#q6)
7. [怎么把 `spacepro` 接到 Claude Code / Codex / Cursor / Antigravity 等 MCP 客户端？](#q7)
8. [`spatial-lint` 的 30 条规则是什么？怎么跑？](#q8)
9. [为什么 `open-lark`、`persona`、`buffin` 的 GitHub 伴随链接不可公开访问？](#q9)
10. [无线连接失败怎么排查？](#q10)
11. [文档里的真机数字（294 函数 / 170 扩展 / 6.96 ms / 基准）如何分级采信？](#q11)
12. [怎么跑测试、本地链接检查和零泄漏审计？](#q12)
13. [隐私脱敏和 `zero-leak` 审计覆盖什么？](#q13)
14. [如何贡献代码、提交实测发现或报告 Bug？](#q14)

### 首发两周高频硬件、系统与生态问答（Q15–Q24）
15. [Space Pro 支持 Widevine L1 吗？侧载 Netflix / Disney+ 能看 4K 吗？](#q15)
16. [闪存到底是 UFS 3.1 还是 UFS 4.1？头显本体到底有没有风扇？](#q16)
17. [为什么标称 100 W 快充，实测亮屏只有 36 W？有线串流怎么防掉电？](#q17)
18. [Switch 2 和 PS5 怎么接 Space Pro？为什么裸 USB-C 线接 Switch 2 黑屏？](#q18)
19. [官方蔡司磁吸近视镜片怎么买更快？装上后一定要扫码校准吗？](#q19)
20. [旧款 PICO 3 / PICO 4 / PICO 4 Ultra 的手柄能通用吗？](#q20)
21. [玩商店老游戏闪屏（72 Hz）或镜片中央有白晕怎么办？](#q21)
22. [为什么透视看手机感觉发糊？为什么装了磁吸镜片后戴遮光罩会“吹眼睛”？](#q22)
23. [戴着头显怎么优雅地和 Mac / iPhone / Apple Watch 联动？](#q23)
24. [Vibe Lab 和正式 PICO Store 有什么区别？2026 大赛截止到什么时候？](#q24)

---

### Q1

**这是什么？和官方 `@picoxr/pico-cli` 1.0.0、PICO Connect 什么关系？**  
`pico-space-pro-kit` 是面向**量产锁机版 PICO Space Pro**（机型 `B3110` / 高通 `SM8850P` / PICO OS 6 / Android 16）的开源 Agent-First 工程套件：包含 Go 静态 `spacepro` 超级 CLI 与内置 stdio MCP 服务、免 Root 四层无线桥接（`spacepro-sshd` + `tailcat`）、零轮询 macOS CoreAudio 护麦与佩戴保活守护、`spatial-lint` 30 条空间 UI 规则、7 套技术栈示例及全量现场工程知识库。

它是**编排与质量门禁增强层**，不重新发明底层协议：复用 `adb` 与官方 [`@picoxr/pico-cli@1.0.0`](https://www.npmjs.com/package/@picoxr/pico-cli)，并与官方 Swan 分支 PICO Connect（`v20.6.7.8`，[官网](https://www.picoxr.com/cn/software/pico-connect)）和平共存。工具链内置统一 JSON 信封、退出码 `0..6`、默认脱敏与防冲突护栏（禁止随意终止正在使用的 `ps_server` 或与 PDC 投屏并发）。

深入阅读：[根 README](../README.md) · [工具链与工作流](TOOLCHAIN_AND_WORKFLOWS.md) · [spacepro 技能契约](../skills/spacepro/SKILL.md)

### Q2

**支持哪些设备？旧款 PICO 能用吗？**  
唯一完整验收的对象是**零售量产版 PICO Space Pro**（`B3110` / `SM8850P` / 代号 `swan` / PICO OS `6.3.0`–`6.3.1` / Android 16 SDK 36 / Linux `6.12.58`，国行 GMS-Free 固件）。

旧款机型（Neo 3 / PICO 4 / PICO 4 Ultra）上通用 ADB 与部分只读查询可能可用，但 Android 16 16 KB ELF 预检、294 项 App Functions、170 项 OpenXR 扩展、73 路热遥测与无线延迟数字均只在 B3110 验收。跨机型使用请以 `./bin/spacepro doctor` 实测为准。

深入阅读：[SM8850P 离线硬件基线](SM8850P_OFFLINE_BENCHMARKS.md) · [内置工具与架构](BUILTIN_TOOLS_AND_ARCHITECTURE.md)

### Q3

**需要 Root 吗？零售版 PICO Space Pro 的锁机边界是什么？**  
**不需要 Root，本套件全部能力都在官方锁机态运行。** 量产 `B3110` 的 Bootloader 为硬件锁定态（`ro.boot.flash.locked=1`、`verifiedbootstate=green`、`ro.debuggable=0`、SELinux Enforcing），无公开官方解锁通道。本仓库**不提供、不鼓励任何绕过锁机或漏洞利用手段**；锁机态免 Root 能力建立在可执行分区 `/data/local/tmp` 托管静态 Go 二进制（`spacepro-sshd` + `tailcat`）之上。

深入阅读：[锁机边界与四层无线架构](WIRELESS_AND_NETWORKING.md) · 运行 `./bin/spacepro system root-check`

### Q4

**必须买官方蔡司磁吸镜片或扩展坞吗？**  
**都不强制。** 普通开发、无线桥接、MCP 接线、应用侧载与 `spatial-lint` 只需要一根 **USB 3.0+ 全功能数据线**（首次 3 秒引导，注意原装 60 W 充电线仅支持 USB 2.0）和 5 GHz Wi-Fi。但若你是近视用户（哪怕仅 50° 近视或散光）或计划长期重度办公，强烈建议配磁吸近视插片替代框架眼镜（保护价值 ¥3,700 的曲面 Pancake 镜片并保障眼动精度）；需要主机 4K90 有线接入或无损 DP-PCVR 时再考虑官方扩展坞（预计 `2027-01` 初上市）或经验证的第三方线材。

深入阅读：[配件与硬件兼容矩阵](ACCESSORIES_AND_HARDWARE_MATRIX.md) · [工具链与工作流](TOOLCHAIN_AND_WORKFLOWS.md)

### Q5

**3342 和 13342 两个端口有什么区别？**  
它们是**同一个 PicoCast HTTP-FLV 投屏服务的两端**：`:3342` 是头显端监听端口，`127.0.0.1:13342` 是 Mac 端经 `tailcat forward`（或 `adb forward`）映射后的本机回环入口。本套件统一采用「Mac 回环端口 = 设备端口 + 10000」约定：

| 服务 | 设备端端口 | Mac 回环入口 | 典型用法 |
| :--- | :--- | :--- | :--- |
| ADB（`tcpip` 无线调试） | `:5555` | `127.0.0.1:15555` | `adb -s 127.0.0.1:15555 devices` |
| `spacepro-sshd`（`ssh -R`） | `:2222` | `127.0.0.1:12222` | `ssh -p 12222 shell@127.0.0.1` |
| PicoCast HTTP-FLV（4K30） | `:3342` | `127.0.0.1:13342` | `http://127.0.0.1:13342/test.flv?abr_pts=-800` |

走本机 `127.0.0.1` 回环可彻底规避 macOS 本地网络隐私墙静默拦截（`No route to host`）。

深入阅读：[无线与网络](WIRELESS_AND_NETWORKING.md) · [实战缺陷库](PITFALLS_AND_HARDWARE_BUGS.md)

### Q6

**MCP 工具到底有多少个？怎么核对实时真值？**  
MCP 工具目录由 Go Cobra 命令树动态派生，**随仓库集成迭代增长，始终以所装二进制的实时输出为唯一真值**（已发布的 `v0.3.0` 历史包为 33 只读 / 61 总计；当前统一集成主干已扩展至 **136+ 工具**，按组台账见 [`MCP_TOOL_COUNTS.md`](MCP_TOOL_COUNTS.md)）。

`spacepro mcp serve` 默认开启 `--readonly`（仅暴露 `readOnlyHint=true` 的只读工具），显式传 `--allow-write` 才会开放变更类工具（写工具仍受 `--dry-run` 与 `--confirm` 约束）。随时运行以下命令查询你本机二进制的准确计数：

```bash
./bin/spacepro mcp tools --json                # 默认只读目录
./bin/spacepro mcp tools --allow-write --json  # 全量目录（含写工具）
./bin/spacepro mcp counts --json               # 按组统计真值表
```

深入阅读：[MCP 工具计数真值台账](MCP_TOOL_COUNTS.md) · [spacepro 技能契约](../skills/spacepro/SKILL.md)

### Q7

**怎么把 `spacepro` 接到 Claude Code / Codex / Cursor / Antigravity 等 MCP 客户端？**  
构建出 `bin/spacepro` 后，直接用内置安装器一键合并配置（保留原有其他服务器并自动生成 `.bak` 备份）：

```bash
./bin/spacepro mcp install --target claude-code --binary "$(pwd)/bin/spacepro" --dry-run
./bin/spacepro mcp install --target claude-code --binary "$(pwd)/bin/spacepro" --confirm
# 其他内置目标：project / codex / cursor / claude-desktop / antigravity / gemini / all
```

同时可运行 `./bin/spacepro skill export --target <client> --out <dir>` 导出配套技能说明。MCP 负责“提供哪些工具”，SKILL 负责“按什么护栏调用”。

深入阅读：[Agent 零基础上手手册](AGENT_ONBOARDING_PLAYBOOK.md) · [Zero-to-Hero 技能](../skills/spacepro-zero-to-hero/SKILL.md)

### Q8

**`spatial-lint` 的 30 条规则是什么？怎么跑？**  
`tools/spatial-lint/` 是零依赖 Node.js（>=18）静态检查器，内置 **30 条规则**：
- **`CE-001`–`CE-016`（16 条）**：官方 PICO 空间 UI 反例（禁用不透明白/黑大底板替代 Cloud Crystal 玻璃、防细小字体、防双标题栏、滚动容器 `min-height: 0`、弹窗关闭闭环等）；
- **`SP-*`（14 条）**：WebSpatial `app.webmanifest`、`autoFocus` 键盘陷阱、`>=60px/60dp` 眼手命中区、`Ornament` 禁用顶部锚点、`arm64-v8a` + 16 KB ELF 页对齐、`PXRC-Package-R1001` 图标不透明红线与 Vibe Lab 海报尺寸。

运行：`node tools/spatial-lint/cli.mjs --strict examples/` 与 `npm --prefix tools/spatial-lint test`。

深入阅读：[spatial-lint README](../tools/spatial-lint/README.md) · [分发与商店规范](DISTRIBUTION_AND_STORE.md)

### Q9

**为什么 `open-lark`、`persona`、`buffin` 的 GitHub 伴随链接不可公开访问？**  
这三个属于私有/本地伴随项目，未在公共 GitHub 公开托管。**`pico-space-pro-kit` 本身 100% 独立可用**：CLI、MCP、无线桥接、`spatial-lint`、`examples/` 与所有公开文档都不依赖私有伴随仓。公开生态还包含 `netsight-mr`、`holovoice-xr`、`gazedrop-xr`、`neon-coaster-xr`、`pico-photo-portal` 等公开开源仓库，以及 [`ECOSYSTEM_TOOLS_AND_IDEAS.md`](ECOSYSTEM_TOOLS_AND_IDEAS.md) 收录的 30+ 社区公开项目。

深入阅读：[根 README 伴随生态章节](../README.md#companion-open-source-spatial-ecosystem) · [开源工具目录](ECOSYSTEM_TOOLS_AND_IDEAS.md)

### Q10

**无线连接失败怎么排查？**  
按固定只读顺序定位：`spacepro doctor` → `spacepro wireless status` → `spacepro wireless doctor --list-adb-servers`。

六大常见根因：
1. 插了仅走 USB 2.0 的充电线或头显未点「一律允许 USB 调试」；
2. 宿主机存在双本地 ADB Server（`5037` vs `5038`），需加 `--adb-server-port`；
3. 路由器双频合一把头显踢到 2.4 GHz 或 DFS 信道断流（请拆分独立 5 GHz 非 DFS SSID）；
4. macOS 本地网络隐私墙静默拦截（请走 `tailcat` 回环 `127.0.0.1:{15555,12222,13342}`）；
5. Android 16 幽灵进程机制强杀后台守护（跑 `spacepro system phantom-fix --confirm`）；
6. **在无线模式下误对 USB 串口执行 `adb reverse`**（会覆写为 `UsbFfs`，拔线即全断！请只绑无线端或用 `spacepro-sshd` `ssh -R`）。

深入阅读：[无线与网络](WIRELESS_AND_NETWORKING.md) · [Mac 连接诊断](MAC_CONNECT_DOCTOR.md) · [实战缺陷库](PITFALLS_AND_HARDWARE_BUGS.md)

### Q11

**文档里的真机数字（294 函数 / 170 扩展 / 6.96 ms / 基准）如何分级采信？**  
本仓库所有结论严格区分来源标签：
- **`[官方口径 / Official]`**：PICO 官网规格、SDK 发行说明与官方公开答复（如 UFS 3.1、OS `6.4.0` 排期、平台边界）；
- **`[本仓库实测 / Field Verified]`**：在量产 `B3110` 真机上直接采集并可复跑命令复现的数据（如 294 项 App Functions、170 项 OpenXR 扩展、73 路热传感、3 颗主动风扇、局域网 `tailcat` 现场往返 `~6.96 ms`、单流 64 MiB `775.2 Mbps` 吞吐）；
- **`[社区实测 / Community]`**：公开购机用户与第三方开发者实测样本（标注适用条件，非所有环境的绝对保证）。

深入阅读：[SM8850P 离线基准](SM8850P_OFFLINE_BENCHMARKS.md) · [App Functions 目录](APP_FUNCTIONS_CATALOG.md) · [社区情报综述](COMMUNITY_INTELLIGENCE_202612.md)

### Q12

**怎么跑测试、本地链接检查和零泄漏审计？**  
提交 PR 前建议依次通过以下三道本地门禁：

```bash
make test                               # go vet + go test -race + spatial-lint + 脚本语法检查
python3 scripts/check_markdown_links.py # 或 ./bin/spacepro docs check-links --check-anchors
./scripts/zero-leak-audit.sh            # 序列号 / 私网 IP / Token / 私钥零泄漏审计（同步触发 repo audit）
```

深入阅读：[Makefile](../Makefile) · [仓库零泄漏门禁](REPO_AUDIT_AND_SHIP.md) · [CI 工作流](../.github/workflows/ci.yml)

### Q13

**隐私脱敏和 `zero-leak` 审计覆盖什么？**  
分运行时与提交前双层：运行时，`spacepro` 所有 TTY / `--json` / MCP / support-bundle 输出**默认开启脱敏**（掩码设备序列号、RFC1918/CGNAT 地址、Token、私钥与本机敏感路径，除非本机显式传 `--no-redact`）；提交前，`scripts/zero-leak-audit.sh` 与 `spacepro repo audit` 同时扫描工作树与暂存区，只报 `文件:行号` 与规则 ID，绝不回显明文密钥。

深入阅读：[仓库审计与发布门禁](REPO_AUDIT_AND_SHIP.md) · [隐私与安全策略](../SECURITY.md)

### Q14

**如何贡献代码、提交实测发现或报告 Bug？**  
欢迎四类贡献：补充新固件/配件实测到 [`findings/`](../findings/README.md)、给 `docs/pitfalls/registry.yaml` 新增缺陷、扩展 `spacepro` CLI / `spatial-lint` 规则，或提交新示例与修复。开始前请阅读 [`CONTRIBUTING.md`](../CONTRIBUTING.md) 与 [PR 模板](../.github/PULL_REQUEST_TEMPLATE.md)；提 Bug 用 [bug 报告模板](../.github/ISSUE_TEMPLATE/bug_report.md)，提新实测用 [finding 表单](../.github/ISSUE_TEMPLATE/finding.yml)，安全漏洞请按 [`SECURITY.md`](../SECURITY.md) 走私密通告通道。

---

### Q15

**Space Pro 支持 Widevine L1 吗？侧载 Netflix / Disney+ 能看 4K 吗？** `[官方口径 / Official]`  
**当前零售机仅支持 Widevine L3（不支持 L1）。** 尽管工程测试阶段曾出现 L1 认证记录，官方人员已于 2026-12-04 明确更正：现阶段国行与海外零售硬件均锁定 **Widevine L3**，侧载 Netflix、Disney+、Apple TV+ 等海外流媒体客户端会被限制为标清（仅经专项合作适配的 YouTube 除外）。高画质私人影院建议走本地/NAS 片源 + `Reality NAS Player` / `Astra Player` / `FNTV-PSP`。

深入阅读：[20 条传言权威核查表](COMMUNITY_INTELLIGENCE_202612.md#五20-条高频传言误区与过时信息权威核查表fact-check)

### Q16

**闪存到底是 UFS 3.1 还是 UFS 4.1？头显本体到底有没有风扇？** `[官方口径 / Official]` + `[本仓库实测 / Field Verified]`  
1. **闪存为 UFS 3.1**：PICO 官网规格页明确标注 `256 GB / 512 GB UFS 3.1`（搭配 16 GB LPDDR5X），UFS 4.0/4.1 属早期误传；
2. **全机共有 3 颗主动风扇（头显有风扇！）**：官方备件表公开列明头戴风扇（¥810）与计算盒风扇（¥750），本仓库真机遥测进一步确认由 **1 颗头显风扇 + 2 颗计算盒风扇**（共 73 路温控传感）构成。切勿堵住进出风口或将运行中的计算盒塞进封闭口袋。

深入阅读：[社区情报综述](COMMUNITY_INTELLIGENCE_202612.md) · [配件与备件参考](ACCESSORIES_AND_HARDWARE_MATRIX.md)

### Q17

**为什么标称 100 W 快充，实测亮屏只有 36 W？有线串流怎么防掉电？** `[官方口径 / Official]` + `[社区实测 / Community]`  
这是正常的温控充电策略：**亮屏工作态充电功率上限锁定 PD 3.0 `12V / 3A`（~36 W）**，已高于满载约 23–28 W 的整机功耗，可以边用边回满 100%；**息屏或关机状态下**使用兼容 100 W PD 3.1 充电头才开放 **90–100 W** 快充。普通电脑 USB-C 口仅供电 15 W 必然掉电；有线 USB 串流零掉电可选 **AMVR LC6（5 m，36 W，仅 USB 不支持 DP）** 配 65 W PD 充电头，或改用 5 GHz Wi-Fi 无线串流 + 独立 65 W 充电头。**严禁使用 >9 V 双向供电分线器**（易向 PC 反向灌电）。

深入阅读：[配件与供电矩阵](ACCESSORIES_AND_HARDWARE_MATRIX.md#一核心供电与接口物理铁律先读这四条少花冤枉钱)

### Q18

**Switch 2 和 PS5 怎么接 Space Pro？为什么裸 USB-C 线接 Switch 2 黑屏？** `[官方口径 / Official]` + `[社区实测 / Community]`  
- **Switch 2**：Nintendo Switch 2 强制私有 USB-C 底座握手，**任何普通全功能 USB-C 线直连必黑屏**。可用方案：(1) 官方指南验证的 **GUERMOK Switch 2 专用一线通 + >60 W PD 充电器**；(2) 官方 Switch 2 底座 HDMI → 供电 HDMI 转 C 适配器；(3) 升级过 Switch 2 固件的便携坞（如 VITURE Pro Mobile Dock）。
- **PS5 / Xbox**：使用带侧边供电的 **HDMI 母转 Type-C 母有源适配器**（如官方列表中的优籁特 ULT-unite，**切勿配其捆绑的 USB4 套装线**，应配标准 USB-C 3.1 全功能线或雷电 4 线），或使用 MS2130 UVC 采集棒（需在 PS5 关 HDCP），亦可等待 **2027 年 1 月初**上市的官方 PICO 互联扩展坞。

深入阅读：[外接主机与扩展坞矩阵](ACCESSORIES_AND_HARDWARE_MATRIX.md#22-官方扩展坞-vs-第三方-dp-pcvr-线主机转接器与雷电-5-坞)

### Q19

**官方蔡司磁吸近视镜片怎么买更快？装上后一定要扫码校准吗？** `[官方口径 / Official]` + `[社区实测 / Community]`  
**一定要扫码校准！** 装入蔡司磁吸插片后，必须到头显设置中选择磁吸镜片并扫描包装内的**加密二维码**，系统才会切换对应的光学畸变与眼动追踪补偿参数。购买渠道方面，京东授权店常因人工电话二次确认“镌刻参数”导致排期延误 4–10+ 天；社区实测**「卡尔蔡司」官方微信小程序**或**蔡司天猫官方旗舰店**审核与发货普遍更稳更快（尤其对高散光订单）。

深入阅读：[近视镜片选购与避坑矩阵](ACCESSORIES_AND_HARDWARE_MATRIX.md#四近视--散光磁吸镜片矩阵强烈建议替代框架眼镜)

### Q20

**旧款 PICO 3 / PICO 4 / PICO 4 Ultra 的手柄能通用吗？** `[官方口径 / Official]`  
**仅 PICO 4 Ultra 的无环手柄可以兼容**（配对到 Space Pro 并升级固件即可使用）；**PICO Neo 3 与初版 PICO 4 带追踪光环的手柄完全不兼容**。体感追踪器同样仅兼容 **Motion Tracker 2.0**（且不可与 PICO Smartype 键盘同时使用）。

深入阅读：[外设与手柄兼容表](ACCESSORIES_AND_HARDWARE_MATRIX.md#六键盘鼠标手柄追踪器与红外补光灯)

### Q21

**玩商店老游戏闪屏（72 Hz）或镜片中央有白晕怎么办？** `[官方口径 / Official]`  
1. **72 Hz 频闪**：部分旧版商店游戏为省电锁 72 Hz，在纯白画面呈日光灯闪烁感——打开「设置 → 开发者选项 → **性能调试工具**」，将该应用覆写为 **90 Hz** 即可立解。
2. **镜片中央白晕**：高频原因是**出厂镜片保护膜残留胶水（残胶）**而非光学模组不良——用干燥或微湿**纯净水**的超细拭镜布彻底擦净（**绝对禁止使用酒精！**）。

深入阅读：[实战缺陷库 §4.1](PITFALLS_AND_HARDWARE_BUGS.md#pit-72hz-flicker)

### Q22

**为什么透视看手机感觉发糊？为什么装了磁吸镜片后戴遮光罩会“吹眼睛”？** `[官方口径 / Official]` + `[社区实测 / Community]`  
1. **透视发糊**：Space Pro VR 虚拟屏约 45 PPD，但 VST 摄像头透视约 **35 PPD**；近距（20–30 cm）看手机还会触发 **VAC（辐辏调节冲突）**，加上室内 LED 频闪与轻度未矫正散光。请通过**录屏回放对比**自测（不要用“闭单眼”测试，因为左眼是默认主对焦眼，闭左眼会破坏自动对焦），建议将手机移至 **35–50 cm** 并保证充足自然光。
2. **遮光罩吹眼睛**：取下框架眼镜换成磁吸镜片后，头显散热风扇风道经硅胶遮光罩鼻缝直吹角膜导致眼干——办公时直接**摘掉磁吸遮光罩**改用开放式佩戴，暗房观影时轻塞鼻缝即可缓解。

深入阅读：[社区情报 §3.1–3.2](COMMUNITY_INTELLIGENCE_202612.md#31-佩戴舒适度遮光罩气流与卫生维护) · [实战缺陷库 §4.1](PITFALLS_AND_HARDWARE_BUGS.md#pit-vst-vac-autofocus)

### Q23

**戴着头显怎么优雅地和 Mac / iPhone / Apple Watch 联动？** `[本仓库实测 / Field Verified]`  
核心原则是**零越狱、不关闭 SIP、以 Mac 本地守护为中枢**：
- **Apple Watch 自动解锁 Mac**：走 BLE + Wi-Fi 测距而非 Face ID，戴着 Space Pro 天然可用，配合 `spacepro mac watch-check` 与 `spacepro mac keepawake` 实现佩戴保活、摘机锁屏；
- **Apple Watch 快捷遥控与心率 HUD**：因 watchOS 禁用 BLE 外设（`CBPeripheralManager`）且 **Apple TN3135** 拦截原始 Wi-Fi UDP/TCP，必须通过 Watch Shortcuts / watchOS `URLSession` 发 HTTP/WebSocket 到 Mac 桥接，再由 Mac 转发至头显；
- **通用剪贴板、AirDrop 式快传与 MV-HEVC 空间视频**：均可通过 Mac 桥接 + 头显原生 MV-HEVC 解码实现（同步剪贴板务必过滤 `ConcealedType` 防止 1Password 密码泄露）。

深入阅读：[Apple 生态与 Apple Watch 桥接完整指南](APPLE_ECOSYSTEM_AND_WATCH_BRIDGE.md) · [Mac × Watch × 1Password 解锁实战](MAC_WATCH_1PASSWORD_UNLOCK.md)

### Q24

**Vibe Lab 和正式 PICO Store 有什么区别？2026 大赛截止到什么时候？** `[官方口径 / Official]`  
- **Vibe Lab** 是面向个人与 AI/Vibe-coded 空间应用的极速展示商店：**免商业 ICP 与游戏版号**、审核约 24 小时，但仅支持 **GitHub 仓库 + 40 位 Commit SHA 云端离线构建**（强制根目录 Gradle、无 Node/Python、`<100 MiB`、`arm64-v8a` + 16 KB ELF、`R1001` 图标，且 **3★ 起需 ≥2 空间窗口 + ≥2 空间特性**）；
- **PICO Store（含 Early Access）** 面向正式商业发布，支持付费买断与 IAP，需完成组织主体认证与 PXRC 审核（注：纯付费买断无内购游戏不要求版号）；
- **2026–2027 大赛时间线（2026-12-15 状态）**：金陀螺奖已于 `12-06` 截止；**PICO Space Program 2026 中国区大赛**截止 **`2026-12-19 09:00 UTC+8`**（决赛 `12-26` 北京）；海外 Global Devpost 赛区截止 **`2027-02-01`**。

深入阅读：[打包、Vibe Lab 云构建红线与商店提审](DISTRIBUTION_AND_STORE.md) · [竞赛与激励指南](CONTESTS_AND_AWARDS.md)

---

## 相关页面

- [根 README](../README.md) · [English README](../README.en.md)
- [社区两周实测与 20 条辟谣表](COMMUNITY_INTELLIGENCE_202612.md)
- [配件与硬件兼容矩阵](ACCESSORIES_AND_HARDWARE_MATRIX.md)
- [开源工具目录与未实现生态空白](ECOSYSTEM_TOOLS_AND_IDEAS.md)
- [GLOSSARY 中英术语表](GLOSSARY.md)
- [公开待办与路线图](TODO_ROADMAP.md)
