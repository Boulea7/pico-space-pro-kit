# SpatialTerm 空间终端 — 产品与建造规格（SPEC）

> 版本：v0.1（2026-12-04）。本文件为完整建造规格，共 16 章：摘要、1 产品目标与对标、2 MVP 功能清单（17 项）、3 屏幕与键盘输入流程、4 多窗口方案、5 架构、6 依赖与许可证表、7 安全设计与数据隐私、8 性能预算、9 30 分钟 Soak 方案、10 测试计划、11 里程碑与任务分解表、12 风险与对策、13 开源许可证选择、14 上架物料与发布、15 验收标准、16 参考来源。
> 状态：实现基线候选。代码实现与本文冲突时，先改本文再改代码。
> 选题依据：`docs/clones/RANKING.md` 第 11 名 `spatialterm`（加权 3.50：D3/G3/F4/E3/X4/L5/P3），评分依据见 RANKING §3.11；排程属 RANKING §4「第三波：2027 Q1 起矩阵补全」第 9 项（M 级 4–6 周，单窗 SSH 切片 2–3 周），不占用 2026-12-19 中国区冲刺的三个主力条目。调研底稿为 `docs/research/claude-sweep/agent-xr.md`（XR 终端/Agent 驾驶舱谱系 16 个深读来源 + 20+ 仓库 API 核验）与 `docs/WIRELESS_AND_NETWORKING.md`（锁机态四层无线持久化）、`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`（Space Pro 真机架构）。
> 目标平台：PICO Space Pro（B3110 / 代号 swan / SM8850P / Android 16 / PICO OS 6.3.0，Spatial Runtime 6.3.0），PICO Spatial SDK 6.3.4（Kotlin Spatial Compose，Kotlin 2.1.20 / AGP 8.13.2 / Gradle 8.13；compileSdk/targetSdk 35、minSdk 32、仅 arm64-v8a、16 KB 页对齐）。输入以「物理蓝牙/USB 键盘 + 系统中文 IME」为主力通道，眼手/手柄用于窗口管理、主机表单与自研扩展键栏；本产品不申请眼动/手部追踪运行时权限。
> 新建产品仓（待建）：`/Users/ln/Developer/Personal/spatialterm-xr`；计划 GitHub `https://github.com/Boulea7/spatialterm-xr`；包名 `io.github.boulea7.spatialterm`；桌面标签：**空间终端**（品牌名 SpatialTerm）。发行主体、联系邮箱、隐私政策网址在发布物料中以 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位，由用户在提交前填写。
> 开源许可：产品代码与原创素材 **MIT**；终端仿真视图 vendoring 自 `jackpal/Android-Terminal-Emulator`（**Apache-2.0**，2026-12-04 经 GitHub License API 核验）；SSH 传输选 `com.github.mwiede:jsch`（**Revised BSD**，Maven Central POM 核验）；PICO Spatial SDK 为专有 EULA 平台依赖，不随仓分发二进制。严禁拷入 Termux 应用本体（GPL-3.0）、JetBrains JediTerm（LGPL-3.0，今日核验）、moshvr（GPL-3.0）等 copyleft 代码（见第 6、13 章）。
> 干净室纪律：只使用公开商店数据、公开文档、GitHub LICENSE 原文与本机已核验仓库做功能与架构分析；不反编译商业 APK，不复制任何对标应用的代码、素材、图标、文案或名称；对标产品名仅出现在本规格的功能对比表与许可台账中。公开文档不含真实主机名、IP、序列号、令牌与个人信息；网络地址一律用 `<host>`、`{{主机地址}}` 或 `<headset-ip>` 占位。

---

## 摘要

SpatialTerm 是一款**跑在 PICO Space Pro 里的多窗口终端与远程 SSH 客户端**：在 Shared Space 中同时打开多个独立空间终端窗，每窗一个 SSH 会话（连接用户自己的 Mac/Linux 开发机、云主机，或经本机 `spacepro-sshd` 环回连接头显自身的 shell），终端内核采用许可干净的 jackpal Android Terminal Emulator（Apache-2.0，Termux 的 terminal-view 即源自它），SSH 采用 mwiede/jsch（Revised BSD，零运行时依赖、活跃维护）或 Apache MINA SSHD（Apache-2.0）。密钥与密码一律经 Android Keystore 内 AES-256-GCM 主密钥加密后存入应用私有目录，**不明文落盘、不内置任何凭据、无账号无云**；首次连接固定主机指纹（TOFU + 显式确认，指纹冲突硬阻断）。输入方案按终端品类的真实使用方式设计：物理蓝牙/USB 键盘全键映射（Ctrl/Alt/Fn/方向/F1–F12 经 jackpal `TermKeyListener`），系统虚拟键盘经终端 View 的 `InputConnection.commitText` 路径上屏（源码已核验其 UTF-8 码点写入链路，中文拼音组词可提交），另配眼手/手柄可点的自研扩展键栏（Esc/Tab/Ctrl/Alt/方向/功能键/粘滞修饰键）。主控制台窗管理主机配置、密钥库、活跃会话与中文连接诊断；每个会话是稳定 id 的独立 `WindowContainer`，支持 ≥4 窗同屏与 30 次开关生命周期恒定。产品对标 PICO 国区免费但 0 评、宣称「多终端/远程服务器/本地 Termux CLI」的「空间术语」（v1.11/140 MB，2026-11-12），以及 visionOS 上已被付费验证的 Multiplex（Apache-2.0 开源空间 SSH/tmux 终端）、JarVS（$8.99/中国区 ¥58）、glas.sh（MIT 多玻璃终端）与 Quest 上的 moshvr（GPL-3.0，只作功能参照）；差异化是「Apache/BSD 全宽松许可栈 + Keystore 密钥安全 + 中文物理键盘/IME 闭环 + 原生 Spatial Compose 多窗 + 与 pico-kit/NetSight/spacepro 无线隧道工作流同构」。按 RANKING 排程，本项目为 M 级 4–6 周，先交 2–3 周单窗 SSH 切片（Slice-0），完整多窗 MVP 对齐 2027-02-01 全球 Devpost 赛区与 Vibe Lab/Early Access 长期迭代，不承诺 2026-12-19 中国区提交。

---

## 1. 产品目标与对标

### 1.1 要解决的问题

1. **开发者在头显里需要真正的终端，而不是 2D 平板拉伸窗口**：RANKING §3.11 记录 PICO 国区唯一直接对标「空间术语」（小宇杂货铺 `tech.wangyu`，商店 id `770304708263920512`，免费，v1.11、140 MB，2026-11-12 更新，**0 评**）宣称多终端、远程服务器与本地 Termux CLI，但免费且新、无口碑证据；终端是本 kit 受众（开发者）的强需求，Termux 仓库约 66k★ 证明 Android 终端生态体量（RANKING §3.11，star 数为调研口径），而 VR 内原生终端仍是小众供给。
2. **XR 终端品类在 2026 年已被跨平台验证，但 PICO 原生宽松许可方案空白**：`docs/research/claude-sweep/agent-xr.md` 记录 visionOS 侧 JarVS（App Store 美区 $8.99、中国区 ¥58，2026-03-09 上架，主机 + 头显瘦客户端、一个 worktree 一个空间窗）、Multiplex（`multiplex-term/Multiplex`，Apache-2.0，SwiftTerm + Citadel，SSH/tmux/herdr 舰队瓦片墙，2026-12-01 仍在推送）、glas.sh（MIT，多扇玻璃 SSH 窗 + Secure Enclave 密钥）、Desklings（MIT，tmux capture-pane + 空间终端审批）；Quest 侧 `neyham/moshvr`（GPL-3.0，原生 mosh/SSH + 空间工作区，2026-11-20 仍推送）。截至 2026-12-04 公开渠道未发现 PICO 平台上同形态的原生开源终端（AGENT-XR §5 空白判断）。
3. **中文输入与凭据安全是移动终端的两个系统性痛点**：RANKING §3.3 记录 AnExplorer VR Pro 的差评簇中「键盘不能输入中文」「密码不保存/需要反复填写」与 SMB/NAS 连接诊断缺失（Depthray 110 条评论中 SMB/NAS 主题 18 条）；AGENT-XR §6 归纳的 XR 客户端安全基线为「瘦客户端 + 主机执行、配对与发现分离、链路加密、最小权限、不暴露端口、零泄漏」。SpatialTerm 把这两点做成验收硬项。
4. **与本机 kit 运维工作流天然同构**：`docs/WIRELESS_AND_NETWORKING.md` 已在锁机 Space Pro 上建成四层无线持久化（TCP ADB、Android 16 无线调试、纯静态 Go `spacepro-sshd` :2222 仅公钥认证、用户态 tailcat WireGuard + 出站 `ssh -R` 反隧道）；`spacepro` CLI 已有 `wireless`/`netdeck`/`xr soak-test` 命令组（本机 `/Users/ln/.local/bin/spacepro --help` 2026-12-04 读取）。SpatialTerm 是这套「头显可被 SSH、也能 SSH 出去」工作流的头显端图形入口，服务 kit 开发者自己的头显运维与多机开发场景。
5. **矩阵与生态定位**：RANKING 给 SpatialTerm 的 X=4（多会话窗是核心价值 + NetSight/kit 联动）、L=5（选定 Apache 栈无 copyleft 动作）、P=3（开发者声誉与 kit 生态，几乎无直接收入）；它是 pico-space-pro-kit 开发者工具矩阵的自然延伸，也为 AGENT-XR「点子 5：PICO 舰队终端墙」提供原生终端内核。

### 1.2 对标产品与相邻方案事实表（2026-12-04 调研口径）

下表只归纳功能形态、许可与公开事实，不复制任何对方资产；事实来源为 RANKING §3.11/§5.1、AGENT-XR 来源表 [1]–[12] 与本次许可证 API 核验。

| 对标 / 参照（仅功能与许可对标） | 事实（来源） | SpatialTerm 的硬性功能对策 |
| --- | --- | --- |
| 空间术语（PICO 国区，`tech.wangyu`） | 免费；商店 id `770304708263920512`；v1.11 / 140 MB；2026-11-12 更新；0 评；商店宣称多终端、远程服务器、本地 Termux CLI（RANKING §3.11） | 原生 Spatial Compose 多窗 + 每窗独立 SSH 会话；终端内核许可干净可审计；Keystore 密钥；中文键盘/IME 闭环；连接诊断中文建议；MIT 开源与 30 分钟稳定证据。不做「本地 Termux 环境」宣称（MVP 不捆绑 GPL 本体），头显本机 shell 经 `spacepro-sshd` 环回获得（§5.6） |
| Termux（`termux/termux-app`） | 约 66k★ 的 Android 终端生态；仓库 LICENSE.md 声明应用本体 **GPLv3 only**，但明确例外：所用 jackpal Terminal Emulator 代码为 **Apache-2.0**，见 `terminal-view` 与 `terminal-emulator` 两个库模块（本次 curl 读取 `https://raw.githubusercontent.com/termux/termux-app/master/LICENSE.md`） | 只使用 jackpal Apache-2.0 终端视图/仿真内核（或 Termux 仓库中明确按 Apache-2.0 例外发布的两个模块的修复回移）；**不拷 Termux 应用本体、不打包其包管理/ proot 环境**；许可台账逐文件登记（第 6 章） |
| Jackpal Android-Terminal-Emulator | GitHub License API 2026-12-04 核验 `spdx_id=Apache-2.0`（LICENSE 文件，仓内另有 `MODULE_LICENSE_APACHE2`、`NOTICE`）；`emulatorview` 模块含 `EmulatorView/TermSession/TerminalEmulator/TermKeyListener` 等；上游最后提交 2020-10-20（`gh api commits` 核验，上游低活跃） | vendoring 为仓内 `:terminal-view` Android library 模块，保留 LICENSE/NOTICE 与版权头；Day2 真机 spike 验证 Android 16 + Spatial Compose `AndroidView` 嵌入；必要时从 Termux Apache-2.0 模块回移兼容性修复并记录来源 commit |
| Multiplex（visionOS/iOS，`multiplex-term/Multiplex`） | **Apache-2.0**；Swift 原生；SwiftTerm 1.99.4 vendored + Citadel 0.12.0 钉版 + swift-nio-ssh；SSH/tmux/herdr 舰队瓦片墙、Agent CLI 状态识别、`mpx bind`（QR/LAN PIN/剪贴板）、key rail/和弦/宏、IME、RNNoise 听写、SFTP、干净室 Mosh（AGENT-XR §1.2，来源 [4]–[6]） | 交互与状态模型可复刻（Apache-2.0 允许借鉴设计；Swift 代码不直接用于 Kotlin）：MVP 先做「一会话一空间窗 + 扩展键栏 + 主机指纹固定 + 中文 IME」；瓦片墙/Agent 状态语义/语音列 v1.1（§2.2） |
| JarVS（Vision Pro 商业产品） | App Store id 6759111444；美区 $8.99、中国区 ¥58；v1.5；2026-03-09 首发；卖家 Julien Fouilhe；主机端 VSCode Server + 头显瘦客户端；一个 worktree 一个空间窗；局域网自动发现 + 配对、全链路 TLS（AGENT-XR §1.1，来源 [1]–[3]） | 验证「空间多窗终端 + 远程主机执行」的付费意愿与形态；SpatialTerm 走开源免费 + 原生 Android/SSH 路线，不做 VSCode Server 主机端；连接发现/配对（mDNS + 配对码）列 v1.1 |
| glas.sh（`msitarzewski/glas.sh`） | **MIT**；预发布；多扇可调透明度玻璃 SSH 窗；SwiftTerm + Citadel；Tailscale 发现、端口转发、jump host、SFTP、Asciicast；Secure Enclave P-256 + 在场认证、主机指纹追踪（AGENT-XR §1.3，来源 [7]） | 安全设计参照：密钥硬件级保管（Android Keystore 对应 Secure Enclave）、主机指纹追踪、重连退避；玻璃终端窗视觉语言在 §3.1/§4 定义为「深色终端玻璃」，但全部原创实现 |
| moshvr（Quest，`neyham/moshvr`） | **GPL-3.0**；原生 mosh/SSH + 空间工作区 + 可选云端语音输入；2026-11-20 仍推送（AGENT-XR §2.3，来源 [12]） | 只验证「原生终端 + 空间工作区 + mosh 抗断连」方向；**不拷代码**；mosh 协议支持待赛后评估宽松许可实现（标「待核」），MVP 用 SSH keepalive + 手动重连 + 建议远端 tmux |
| Android 原生 Agent 运行时浪潮（cccodroid 等） | `greyoak111/cccodroid` Apache-2.0（112★，xterm.js 真终端 + WebView 聊天 GUI，2026-12-02 推送）；`scarif-labs/horus` MIT；`nokryong/mobile-codex` GPL-3.0（AGENT-XR §2.4 表） | 本产品 MVP 不做头显本地 Linux/Agent 运行时（PICO OS 6 后台/exec/seccomp 未验证，BUILTIN §4 记录 Microdroid 强拉会看门狗重启）；定位为 SSH 客户端，Agent 运行在用户主机上，与 AGENT-XR 主路线「头显做客户端、Mac 做主机」一致 |
