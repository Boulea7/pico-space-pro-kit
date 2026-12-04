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
| JarVS（Vision Pro 商业产品） | App Store id 6759111444；美区 $8.99、中国区 ¥58；v1.5；2026-03-09 首发；主机端 VSCode Server + 头显瘦客户端；一个 worktree 一个空间窗；局域网自动发现 + 配对、全链路 TLS（AGENT-XR §1.1，来源 [1]–[3]） | 验证「空间多窗终端 + 远程主机执行」的付费意愿与形态；SpatialTerm 走开源免费 + 原生 Android/SSH 路线，不做 VSCode Server 主机端；连接发现/配对（mDNS + 配对码）列 v1.1 |
| glas.sh（`msitarzewski/glas.sh`） | **MIT**；预发布；多扇可调透明度玻璃 SSH 窗；SwiftTerm + Citadel；Tailscale 发现、端口转发、jump host、SFTP、Asciicast；Secure Enclave P-256 + 在场认证、主机指纹追踪（AGENT-XR §1.3，来源 [7]） | 安全设计参照：密钥硬件级保管（Android Keystore 对应 Secure Enclave）、主机指纹追踪、重连退避；玻璃终端窗视觉语言在 §3.1/§4 定义为「深色终端玻璃」，但全部原创实现 |
| moshvr（Quest，`neyham/moshvr`） | **GPL-3.0**；原生 mosh/SSH + 空间工作区 + 可选云端语音输入；2026-11-20 仍推送（AGENT-XR §2.3，来源 [12]） | 只验证「原生终端 + 空间工作区 + mosh 抗断连」方向；**不拷代码**；mosh 协议支持待赛后评估宽松许可实现（标「待核」），MVP 用 SSH keepalive + 手动重连 + 建议远端 tmux |
| Android 原生 Agent 运行时浪潮（cccodroid 等） | `greyoak111/cccodroid` Apache-2.0（112★，xterm.js 真终端 + WebView 聊天 GUI，2026-12-02 推送）；`scarif-labs/horus` MIT；`nokryong/mobile-codex` GPL-3.0（AGENT-XR §2.4 表） | 本产品 MVP 不做头显本地 Linux/Agent 运行时（PICO OS 6 后台/exec/seccomp 未验证，BUILTIN §4 记录 Microdroid 强拉会看门狗重启）；定位为 SSH 客户端，Agent 运行在用户主机上，与 AGENT-XR 主路线「头显做客户端、Mac 做主机」一致 |

**功能等价清单（开发者可逐项验证）**：主机配置增删改查与半角地址校验；密码与 SSH 私钥经 Android Keystore 加密存储、无私文落盘、无内置凭据；首次连接主机指纹确认与冲突阻断；密码/公钥两种认证；SSH keepalive 与断线状态/手动重连；jackpal 终端仿真（ANSI 转义、UTF-8、256 色、滚动回滚、字号/配色）；蓝牙/USB 物理键盘全键映射；系统虚拟键盘中文拼音上屏；自研扩展键栏（Ctrl/Alt/Esc/Tab/方向/F 键/粘滞）；主控制台 + ≥4 个独立会话空间窗 + 设置 Subwindow + 诊断窗 + 状态胶囊；连接失败中文错误建议；中英双语即时切换；仅声明 INTERNET/网络状态权限；30 分钟多会话 soak 无崩溃/泄漏。

### 1.3 设计基调与内容边界

- 与 FocusSpace 的「夜间书桌暖灯」、TraceSpace 的「宣纸墨绿」区分：SpatialTerm 是**工程师控制台**语言——近黑蓝灰终端底（默认 `#0B0E14` 实底/`#10151F` 玻璃），正文等宽字体 `#D7E0F0`；终端 ANSI 色板用高对比现代配色（主强调青 `#4CC2FF`、成功绿 `#3FB950`、警告琥珀 `#D29922`、错误红 `#F85149`、紫 `#BC8CFF`）；主控制台品牌色用终端绿 `#39D353` 与青 `#4CC2FF` 双色调。色值在 Day5 真机对比度走查后冻结进 `TermTokens`，提供「实底高对比」「大字号（终端字号 16/20/24 sp 三档）」「减少动效」开关。
- 终端窗以**等宽网格 + 高对比文字**为绝对主角，UI  chrome 克制：窗口顶部一条细标题栏（会话别名、`user@host`、连接状态点、延迟、关闭/重开按钮），底部可收起的 KeyRail；不使用 emoji 当功能图标，图标用 PICO 6.3.4 内置 PicoIcons 或自绘 VectorDrawable（终端、钥匙、网络、窗口、齿轮）。
- 输入哲学明确：**终端是键盘密集型场景，物理键盘/系统 IME 是主力，眼手/手柄负责窗口管理、表单与 KeyRail 点按**；不承诺「纯眼手敲完整命令」，但所有管理操作（建主机、选密钥、连接、开关窗、诊断、设置）都有眼手/手柄路径，KeyRail 保证无物理键盘时也能发出 Ctrl/Alt/Esc/Tab 与功能键。
- 反馈克制：视线扫过控件零震动；仅连接成功/失败、指纹冲突、会话断开给一次 ≤20 ms 短触觉（复用矩阵自有 MIT `SpatialHapticFeedback` helper，无运行时环境 try/catch 静默，设置可关）；终端输出本身不触发触觉/音效。
- **内容与合规边界**：本产品是通用开发者工具，不内置任何主机地址、账号、密钥或演示会话；README 与示例一律使用 `example.com`、`{{主机地址}}`、`user@<host>` 等占位；不提供任何绕过认证、扫描他人主机或凭据窃取功能；连接目标完全由用户填写并对其行为负责。公开仓库与物料过 `zero-leak-audit.sh`（扫描真实 IP/序列号/私钥/令牌/个人 SSH 公钥）与 `check-ip-gate.sh`（对标产品名与第三方 IP 词在 `app/` 与仓根物料 0 命中，`docs/` 调研文档白名单）。

---

## 2. MVP 功能清单（v0.1 多窗切片，17 项）

> 每项编号即实现任务与测试追踪号，每项给一句验收标准。范围为完整多窗 MVP（RANKING M 级 4–6 周口径）；其中第 1–9、13 项构成 **Slice-0 单窗 SSH 切片（2–3 周）**，可先在 Vibe Lab/Early Access 发布并收集反馈。2.2 节为明确不做，参赛/发布版不得留半成品入口。

### 2.1 必须交付

1. **新仓与工程基线**：新建 `spatialterm-xr`（MIT LICENSE、README、`PRIVACY.md`、`vibelab.yaml`、`tools/vibelab_check.py` 从 cloudbreath-xr 复制），包名 `io.github.boulea7.spatialterm`，Kotlin 2.1.20 + AGP 8.13.2 + Gradle 8.13，本地 JDK 21 / 云构建 JDK 17，compileSdk/targetSdk 35、minSdk 32、仅 `arm64-v8a`、16 KB 页对齐、R1001 三层图标；仓库根即 Gradle 根、工程内一个 Application module + 一个 `:terminal-view` Android library module（Vibe Lab R4/R6 允许 library module，规则见 `/Users/ln/Developer/Personal/cloudbreath-xr/docs/VIBELAB_RULES.md`）；验收：`./gradlew testDebugUnitTest assembleDebug assembleRelease` 全绿，`python3 -I tools/vibelab_check.py` 无 FAIL，Space Pro 可安装/启动/退出/恢复，冷启动到主控制台可交互 ≤ 3 s。
2. **应用级单一控制器**：`SpatialTermApplication` 持有进程级 `TermController`（`StateFlow<TermState>`），统一管理主机配置、密钥库、已知主机指纹、会话表与诊断；W1 主控制台、各会话窗、诊断窗、设置 Subwindow、Augment 胶囊全部收集同一实例、只发 intent；验收：在任一表面连接/断开/改设置后其余表面状态同次重组更新，代码中不存在第二个持有会话/凭据状态的 Composable 或单例。
3. **主机配置管理**：`HostProfile`（稳定 id、备注名、`host`、`port` 默认 22、`username`、认证方式 `key`/`password`、`keyId` 或加密密码引用、可选初始命令）；表单实时校验（主机名/IPv4、端口 1–65535、检测全角句点 `。` 即时提示并提供一键替换为半角 `.`，沿用 SpatialFiles 中文表单教训，来源 `docs/clones/spatialfiles-SPEC.md` §3-F3）；增/改/删（删除走确认卡 + ≥24 dp 破坏性间距）；配置原子 JSON 持久化；验收：`HostProfileCodecTest` 往返与缺字段默认通过；杀进程后列表保留；表单非法时「连接」按钮禁用且不发起网络连接。
4. **密钥库与 Android Keystore 加密（安全核心）**：`VaultStore` + `KeystoreCipher`——Android Keystore 内生成 AES-256-GCM 主密钥（`KeyStore.getInstance("AndroidKeyStore")` + `KeyGenParameterSpec`，`setBlockModes(GCM)`、`setEncryptionPaddings(NoPadding)`）；每条密钥/密码随机 12 字节 IV，密文 + IV 存 `filesDir/spatialterm/vault.json`（tmp+fsync+rename+`.bak` 原子写）；支持导入 OpenSSH 格式私钥（`PEM 私钥头行（BEGIN 开头）` 与传统 PEM RSA/ECDSA）经 SAF `ACTION_OPEN_DOCUMENT`（不申请存储权限）或粘贴文本；密钥列表只显示备注、密钥类型与 SHA-256 指纹，不显示私钥内容；支持删除；设备无 Keystore 或密钥失效时标记「凭据不可用，请重新导入」，**不降级明文**；验收：`KeystoreCipherInstrumentedTest` 真机往返通过；`run-as` 检查私有目录与 `vault.json` 中无 `BEGIN ... PRIVATE KEY`/明文密码；`am force-stop` 后密钥条目保留且可解密连接。
5. **私钥口令与可选生物识别解锁**：导入带 passphrase 的私钥时，passphrase 可选择「仅本次输入」（内存持有到连接结束）或「加密保存」（同一 KeystoreCipher 加密，连接时解密到内存）；设置提供「启动时用生物识别/设备凭据解锁密钥库」开关，经 `androidx.biometric:biometric:1.1.0`（Apache-2.0，Google Maven POM 2026-12-04 核验 licenses 段为 Apache-2.0）实现 `BiometricPrompt`；设备未录入生物识别/凭据时开关不可用并说明，不阻断 Keystore 静态加密；验收：开启后杀进程重进需认证才能列出/使用密钥；取消认证不崩溃、不泄漏密文以外数据；认证结果不写入日志。
6. **主机指纹固定（Known Hosts）**：`KnownHostsStore` 维护 `host:port → {keyType, fingerprintSha256Base64, firstSeenAt, lastUsedAt}`；首次连接弹出指纹确认卡（显示密钥类型与 `SHA256:` 指纹、主机与端口），用户核对后「信任并连接」（TOFU）；之后连接自动校验，指纹不匹配时**硬阻断**并显示中文 MITM 警告与「删除旧指纹后重新确认」路径；设置内可查看/删除指纹；SSH 层实现 jsch `HostKeyRepository` 或在连接回调中比对；验收：`KnownHostsStoreTest` 覆盖首次写入、匹配放行、变更阻断、删除重钉；真机用两台测试主机（或同一服务器换主机密钥的测试容器）验证三种路径。
7. **SSH 连接引擎（mwiede/jsch）**：`SshSession` 封装 `com.github.mwiede:jsch`（调研日 Maven Central 最新 `2.28.9`、0.2 线末版 `0.2.26`，POM 许可均为 Revised BSD；Day1 锁定具体版本并跑 `./gradlew :app:dependencies` 记录）；支持公钥认证（Keystore 解密后的私钥字节经 jsch `Identity`/`addIdentity` 加载，支持 ed25519/rsa/ecdsa 的实际算法矩阵以真机服务器验证为准，不支持的算法给中文错误）与密码认证；连接参数含 connect timeout 10 s、`ServerAliveInterval=30`、`ServerAliveCountMax=3`；每会话独立读线程把远端字节写入 jackpal `TermSession`；状态机 `IDLE→CONNECTING→CONNECTED→DISCONNECTING→DISCONNECTED/ERROR` 经 StateFlow 暴露；验收：`SshSessionStateTest`（以 `SshTransport` 接口假实现）覆盖状态迁移、超时、认证失败、断线；真机对 macOS 自带 SSH、Linux 云主机（占位地址）、头显 `spacepro-sshd` 三类目标各连接成功一次并执行命令。
8. **终端仿真视图（vendored jackpal Apache-2.0）**：以 `:terminal-view` library module 形式 vendoring `jackpal/Android-Terminal-Emulator` 的 `emulatorview` 模块（Java，Apache-2.0，保留 `LICENSE`/`NOTICE`/`MODULE_LICENSE_APACHE2` 与来源 commit 记录），在 Spatial Compose 中用 `AndroidView` 承载其 `EmulatorView`（或 Termux 更名后的 `TerminalView`，二选一在 Day2 spike 后冻结）；接线：`TermSession` 的 `OutputStream` 接 jsch channel 输出流（键盘→SSH），SSH 读线程调 `termSession.write(bytes)`（远端→屏幕，TermSession 内部字节队列线程安全）；支持 ANSI 转义、UTF-8（源码核验 `TermSession` 内置 UTF-8 `CharsetEncoder` 与 `write(int codePoint)`）、256 色、滚动回滚（默认 5000 行）、字号 14–28 sp 与 3 套配色；验收：设备测试用管道喂入含中文、256 色、光标移动、清屏的字节流，断言屏幕文本与样式正确；真机 `vim`/`top`/`htop`/`ls --color` 全屏程序不花屏（列为 Day6 真机项）。
9. **文本选择与复制**：终端内长按或 KeyRail「选择」进入文本选择模式（优先回移 Termux `terminal-view` 的 Apache-2.0 `textselection` 能力并保留许可头；若回移成本高，MVP 提供「复制当前屏/复制回滚缓冲区」与拖拽选择的最小实现）；复制走 Android `ClipboardManager`；验收：在 `cat` 输出多屏文本后可选择/复制，粘贴到主机表单或系统备忘录内容一致；复制动作不触发任何网络。
10. **物理键盘全键映射**：蓝牙 HID 键盘与 USB/拓展坞键盘（Space Pro 实测支持 USB host 与 HID，来源 `docs/WIRELESS_AND_NETWORKING.md` §六硬件表与 `docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md` §3.2 DP/USB 通路）经终端 View 的 `onKeyDown/onKeyUp` 与 jackpal `TermKeyListener` 映射：普通字符、Enter（`\r`）、Backspace、Tab（`\t`）、Esc、Ctrl 组合（`Ctrl+C`=`\u0003`、`Ctrl+D`=`\u0004`、`Ctrl+Z` 等）、Alt/Meta、Shift、方向键与 Home/End/PageUp/PageDown/Insert/Delete、F1–F12（含终端转义序列）；Compose 根用 `onPreviewKeyEvent` 处理全局快捷键（见 3.11）；验收：真机连接至少一款蓝牙键盘与一款 USB 键盘，在 shell 中逐项核对按键字节（可用 `cat -v` 或 `showkey -a` 类远端命令验证），`Ctrl+C` 能中断 `sleep 100`。
11. **系统虚拟键盘与中文 IME 闭环**：点击终端区请求焦点并 `InputMethodManager.showSoftInput`；jackpal `EmulatorView.onCreateInputConnection` 返回的 `BaseInputConnection` 已实现 `commitText`/`setComposingText`/`finishComposingText`，提交文本经 `sendText→mapAndSend→TermSession.write(codePoint)` 以 UTF-8 发出（本次读源码核验：`/tmp` 核验副本来自 `raw.githubusercontent.com/jackpal/.../EmulatorView.java` 第 630–870 行、`TermSession.java` 第 142/293/313 行）；验收：在 PICO 系统 IME 与至少一款第三方中文 IME（如可安装）下拼音组词「你好，终端」上屏，远端 `echo` 收到正确 UTF-8 中文且无乱码；组词过程中未提交的拼音不发送。
12. **自研扩展键栏 KeyRail（虚拟按键方案）**：每个会话窗底部常驻可收起 KeyRail：`Esc`、`Tab`、`Ctrl`（点按粘滞锁定、再点取消，长按为临时修饰）、`Alt`、`Shift`、方向键十字、`PgUp/PgDn`、`Home/End`、`F1–F12`（横向滚动行）、`|`、`/`、`-`、`_`、`~` 与 `Ctrl+C`/`Ctrl+D` 快捷键；所有键 ≥ 56 dp 高、相邻 ≥ 8 dp，眼手 hover + 捏合/手柄扳机触发，按键走与物理键盘相同的 `TermKeyListener` 注入路径；修饰键状态在 KeyRail 上有明确选中态（不仅靠颜色）；验收：不接任何物理键盘，仅用眼手/手柄点 KeyRail 完成 `ls`、`vim` 中 `Esc→:q!`、`Ctrl+C` 中断、方向键翻历史命令全流程。
13. **多窗口会话拓扑**：W1 主控制台（Manifest `MainPlanarWindow`，`Form.Planar`，默认 1120×760 dp）+ 每会话一个 `WindowContainer(id="term_session_<sessionId>")`（默认 960×720 dp，`resizeType=Automatic`，最小 720×560 dp 保证终端不塌）+ 诊断窗 `term_diag`（720×640 dp）+ 设置 `Subwindow`（Right，360 dp）+ 底部 Augment 状态胶囊（活跃会话数、当前窗状态/延迟、网络类型）；会话窗由 W1「打开终端」经 `LocalSpatialNavigator.openWindowContainer` 按需创建、稳定 id 单例；验收：同时打开 ≥4 个会话窗（可连同一主机的不同会话或不同主机）同屏可见可操作；会话窗反复开关 30 次后 `dumpsys window`/`dumpsys activity activities` 中窗口与 Activity 数恒定、无重复容器、SSH 线程与文件句柄不增长。
14. **主控制台 W1**：顶部栏（品牌「SpatialTerm 空间终端」+ 语言「中/EN」+ 诊断 + 设置齿轮）；主机列表卡片（备注名、`user@host:port`、认证方式图标、最近连接时间、状态点），每张卡有「连接」主按钮与编辑/删除；「添加主机」大按钮打开表单（同窗路由或 Subwindow）；「密钥库」入口列出密钥指纹与导入；活跃会话区显示进行中的会话与「打开窗口/重连/断开」；空态引导三步（导入密钥或填密码 → 填主机 → 首次信任指纹）；验收：纯眼手路径从空库完成「添加主机（密码认证测试机）→ 连接 → 指纹确认 → 终端出现 shell 提示符 → 打开 KeyRail 输入命令」。
15. **连接诊断窗与错误建议**：`NetDiagnostics` 纯逻辑 + 平台探针：DNS 解析（`InetAddress.getAllByName`）、TCP 连通与耗时（带超时的 Socket connect）、端口可达、可选 mDNS 服务发现（`NsdManager`，用于赛后自动发现，MVP 仅做探测不做列表）；SSH 阶段错误经 `SshErrorAdvisor` 映射为完整中文句子 + 可执行下一步（超时→检查同 Wi-Fi/AP 隔离/防火墙/端口；连接被拒→核对端口与 sshd；认证失败→核对用户名/密钥/密码；指纹冲突→§2.6 流程；密钥格式错误→重新导入 OpenSSH；网络不可用→检查 Wi-Fi/隧道）；诊断结果可复制（脱敏后）；提供「在 NetSight 中查看局域网雷达」可选深链（目标包 `dev.netsight.mr`，本机 `/Users/ln/Developer/Personal/netsight-mr/android/app/build.gradle.kts` 核验 applicationId；未安装则隐藏）；验收：`SshErrorAdvisorTest` 覆盖 ≥10 种错误映射；对「关机地址、错误端口、错误凭据、正常主机」四情形真机/测试桩给出对应建议。
16. **中英双语与无障碍门禁**：`TermStrings` 双语数据类 + `TermI18n`（`StateFlow<AppLanguage>`），所有 UI 文案经键表；`res/values/strings.xml` 与 `values-en/strings.xml` 只保留 `app_name`；切换不重建 Activity；`TermTokens` 集中色值/字号/热区；可点元素 ≥ 60 dp（KeyRail 键 ≥ 56 dp 且终端区例外说明）、相邻间距 ≥ 16 dp、破坏性操作间距 ≥ 24 dp；设置提供实底高对比、终端字号三档、减少动效、触觉开关；所有可点元素有 `contentDescription`/`semantics`；验收：`I18nCompletenessTest`（zh/en 键集合一致、main 源码无遗漏中文字面量）通过；`node tools/spatial-lint/cli.mjs --strict` 0 error；大字号档下 KeyRail 与标题不截断。
17. **测试、门禁、Soak 与发布包**：`testDebugUnitTest` 覆盖第 3/4/6/7/15 项纯逻辑；`assembleDebug/assembleRelease/assembleDebugAndroidTest` 通过；产品仓自带 `scripts/check-ip-gate.sh`、`scripts/zero-leak-audit.sh`（直接复用 kit 仓脚本模式，来源 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/scripts/zero-leak-audit.sh`）、`scripts/verify-licenses.sh`（依赖许可扫描无 GPL/LGPL/AGPL；Apache-2.0/BSD/MIT/PICO EULA 白名单）；GitHub Actions 跑 JDK 21 单测 + spatial-lint；按第 9 章完成 Space Pro 真机 30 分钟多会话 soak 报告；发布包齐备 MIT LICENSE、`THIRD_PARTY_NOTICES.md`（jackpal Apache-2.0 全文与修改声明、jsch BSD 全文、AndroidX/Kotlin/JUnit、PICO SDK EULA 说明）、README（构建/安装/蓝牙键盘/中文 IME/三类连接场景/第三方许可/PICO SDK 前置）、`PRIVACY.md`（含 `{{隐私政策网址}}`）、R1001 图标与海报/详情图/实录；验收：干净克隆全绿、三门禁通过、soak 满足第 9 章通过标准；adb/安装/提交由用户本人执行（Agent 不运行 adb、不 push、不 commit）。

---

## 3. 屏幕与键盘输入流程

### 3.1 屏幕/表面清单与输入总原则

| 表面 | 形态 / id | 尺寸 / 位置 | 角色 |
| --- | --- | --- | --- |
| **W1 终端控制台** | 主 Planar `WindowContainer`，Manifest meta id `MainPlanarWindow`，`style=1 Form.Planar`，`materialbackground=1` | 默认 1120×760 dp，可拖标题栏移动、拖角缩放；首开距人约 1.5–2 m | 主机列表、添加/编辑表单、密钥库入口、活跃会话、诊断入口、设置/语言入口；应用入口 |
| **W2…Wn 会话终端窗** | 每会话独立 `WindowContainer(id="term_session_<sessionId>")`，`resizeType=Automatic`，`WindowContainerSize(960.dp, 720.dp, 0.dp)`，`WorldScale.Dynamic`，`enableMaterialBackground=true` | Shared Space 中可并排拖放；稳定 id 单例；最小 720×560 dp | jackpal 终端 View + 标题栏 + KeyRail；一个窗口一个 SSH 会话 |
| **Wd 连接诊断窗** | 独立 `WindowContainer(id="term_diag")`，720×640 dp | 可与 W1 并排 | DNS/TCP/端口/延迟探针结果、阶段错误建议、脱敏复制、NetSight 深链 |
| **设置 Subwindow** | 原生 `Subwindow(SubwindowPlacement.Right, 360.dp)`，`followViewpoints={Front,Left/Right}` | 贴 W1 右侧 | 终端字号/配色/光标、KeyRail 与修饰键行为、IME/键盘、生物识别解锁、指纹管理、触觉、语言、关于/许可 |
| **Augment 状态胶囊** | `window.Augment`（Bottom 锚点，`enableMaterialBackground = !opaqueSurfaces`） | 视野下方玻璃胶囊 | 活跃会话数、当前焦点会话 `user@host`、状态点与延迟、网络类型（Wi-Fi/隧道） |

输入总原则（与 FocusSpace SPEC §3.1 同一已验证基线，来源 `docs/clones/focusspace-SPEC.md`）：

- PICO design 控件（`Button/IconButton/Slider/Switch/TextField/分段`）内置空间输入链：注视/射线聚焦驱动 hover 与指示，裸手捏合或手柄扳机触发 `onClick`；表单 `TextField` 聚焦后唤起系统 IME；模板代码不需要自写指针手势即可走通眼手路径。
- **终端区是唯一的自定义 View 表面**：`AndroidView { EmulatorView(...) }` 承载 jackpal 终端；终端按键优先走物理键盘事件与 IME InputConnection，眼手/手柄通过 KeyRail 按钮注入同一按键路径；不在终端 Canvas 上做捏合手势。
- 不申请 `HAND_TRACKING`/`EYE_TRACKING`/`SPATIAL_DATA` 运行时权限：面板 hover 与捏合由系统输入链提供；终端不读眼动/关节数据。
- 三条通道对「管理操作」等价；对「终端字符输入」，物理键盘与系统 IME 是完整通道，KeyRail 保证无键盘时可发控制键与常用符号（但不追求眼手敲长命令）。
- 视线扫过控件零震动、零音效；触觉只在连接结果、指纹冲突、显式按钮提交时触发。

### 3.2 主流程总览（评审 3 分钟可走完 Slice-0）

```
启动 W1 控制台（空库显示三步引导：导入密钥/填密码 → 添加主机 → 信任指纹）
  → 密钥库：导入 OpenSSH 私钥（SAF 选文件或粘贴）→ Keystore 加密入库，显示 SHA-256 指纹
     （或添加主机时选「密码认证」，密码经同一 KeystoreCipher 加密保存）
  → 添加主机：备注「Mac 开发机」、host=<主机地址>、port=22、user=<用户名>
     （全角句点即时拦截；可先点「测试连接」看诊断）
  → 点「连接」→ 首次指纹确认卡（核对 SHA256 指纹）→ 信任
  → 新开 W2 会话窗：终端出现 shell 提示符；蓝牙键盘直接敲命令，或点终端唤起系统
     虚拟键盘输中文（如 echo 你好），或用底部 KeyRail 发 Esc/Ctrl/方向键
  → 再开第 2、3 个会话窗（云主机 / 头显环回 spacepro-sshd），多窗并排
  → 某会话断线：标题栏状态变红 + 胶囊提示，W1 会话卡显示错误建议与「重连」
  → 关闭会话窗 = 断开该会话并释放终端/线程；W1 仍保留主机配置与密钥
  → Esc/手柄 B 按返回优先级逐层关闭（见 3.9）
```

### 3.3 S0 启动与首屏

1. 冷启动：`SpatialTermApplication.onCreate` 初始化 `TermController`（IO 线程加载 `settings`、`hosts.json`、`vault.json`、`known_hosts.json`；主文件→`.bak`→默认）；`launch { DefaultWindowContainer { TermHome() } }` 建 W1；首帧即渲染控制台骨架与空态引导，不依赖存储/Keystore 加载。
2. W1 首屏自上而下：顶部栏（品牌 + 诊断按钮（带状态点）+ 语言「中/EN」+ 设置齿轮）；空库时中央三步引导卡（① 导入 SSH 密钥或选择密码认证 ② 添加主机 ③ 首次连接核对指纹），每步一个大按钮直达对应表单；已有配置时显示主机卡片列表与活跃会话区。
3. 无运行时权限弹窗（仅 `INTERNET`/`ACCESS_NETWORK_STATE` 普通权限与可选 `USE_BIOMETRIC`）；若 Keystore 不可用（极少数设备/策略），密钥库入口显示「本机 Keystore 不可用，无法安全保存密钥」，密码认证可选择「仅本次输入」，不提供明文持久化。
4. 首次启动显示一行可关闭的键盘提示：「连接后可使用蓝牙键盘直接输入；点终端区域唤起虚拟键盘；底部键栏可发 Ctrl/Esc/方向键」；引导不遮罩、不阻断。

### 3.4 S1 主机与密钥配置（表单 + 眼手/键盘）

1. **主机表单**（W1 内路由或宽 Subwindow）：备注名（可空，默认取 host）、主机地址（`TextField`，`inputType=TEXT`，支持系统中文 IME 但地址建议英文半角；实时校验 IPv4/主机名格式，检测到全角 `。` 立即红字提示「地址中的句点应为英文半角 `.`」并给「一键替换」）、端口（数字，默认 22，范围 1–65535）、用户名（必填）、认证方式分段（公钥/密码）；公钥模式下拉选择已导入密钥（显示备注 + 指纹后 8 位），密码模式为密码框（密文 + 显示切换）并提供「保存到本机（Keystore 加密）」开关（默认开）。
2. 表单底部：「测试连接」（走 `NetDiagnostics` + 一次 SSH 握手但不认证或按所选凭据认证，结果进诊断窗/内联状态）与「保存」；保存即原子写 `hosts.json`；密码/私钥只在保存时经 `KeystoreCipher` 加密，明文不进入 `HostProfile` 持久模型、不进 StateFlow 长期状态。
3. **密钥导入**：「导入私钥」提供两个入口——SAF 文件选择（`ACTION_OPEN_DOCUMENT`，`type="*/*"`，读取后在 IO 线程解析，上限 256 KB）与「粘贴私钥文本」多行框；解析器识别 OpenSSH 新格式与 PEM 传统格式、提取密钥类型与公钥指纹（用 jsch/自写指纹计算，JVM 可测）；带 passphrase 的密钥询问 passphrase（「仅本次」或「加密保存」）；导入成功显示密钥卡（备注、类型 `ed25519/rsa/ecdsa`、`SHA256:` 指纹、导入时间）；私钥文本在导入完成后从内存与输入框清除。
4. **密钥库管理**：密钥卡可「重命名备注」「查看指纹」「删除」（确认卡明示删除后所有使用该密钥的主机将无法公钥登录）；删除同时从 `vault.json` 移除密文并触发原子写；设置内「生物识别解锁」开关（§2.5）开启后，每次进程启动首次使用密钥前弹 `BiometricPrompt`。
5. 所有表单控件用 PICO design `TextField/Button/Switch/Segmented`，注视 hover + 捏合/扳机；物理键盘 Tab 顺序与表单字段顺序一致，`Esc` 取消编辑返回列表（有未保存修改时弹确认）。

### 3.5 S2 连接、指纹确认与会话建立

1. 在主机卡上捏合「连接」（或键盘聚焦后 `Enter`）：`TermController.connect(profileId)` 生成 `sessionId` 与 `TermSessionState.CONNECTING`，W1 卡片状态点转琥珀并显示「连接中…」；若该主机已有活跃会话，按钮变为「打开窗口」而非重复连接（同主机可开多会话时提供「再开一个会话」次按钮）。
2. 连接在单线程 IO/SSH 执行器进行：解密凭据到内存 → 构造 jsch `Session`（host/port/username）→ 注册 `KnownHostsRepository` 校验指纹 → 认证（公钥或密码）→ `openChannel("shell")`、设 PTY 类型（`xterm-256color`，列宽/行高取终端 View 网格）→ 连接 → 接线 jackpal `TermSession` 双向流 → 状态 `CONNECTED` 并经 `LocalSpatialNavigator.openWindowContainer("term_session_<id>")` 打开会话窗。
3. **首次指纹**：`KnownHostsStore` 无该 `host:port` 记录时，SSH 层拿到服务器公钥后暂停连接，W1 弹出指纹确认卡（或会话窗内覆盖卡）：「首次连接 `<host>:<port>`，服务器密钥类型 `ed25519`，指纹 `SHA256:xxxx…`。请通过可信渠道核对。」按钮「信任并连接」（主）与「取消」（次，间距 ≥24 dp）；确认后写入 known_hosts 再继续；取消则释放连接、状态回 `DISCONNECTED`。
4. **指纹冲突**：已存指纹与本次不符时不提供「仍然连接」入口，直接显示阻断卡（红色语义）：「服务器指纹与已保存记录不一致，可能是中间人攻击或服务器重装。请核对后在设置中删除旧指纹再连接。」并给「打开指纹管理」按钮；该路径有 `KnownHostsStoreTest` 与真机换钥演练。
5. 连接失败按 §3.8 错误建议呈现；凭据解密后只存在于连接调用栈与 jsch 会话对象，连接结束/失败即释放，不写入 `TermState`、不写日志、不进异常 message（异常经 `SshErrorAdvisor` 归类后只保留错误码与中文文案）。
6. 会话建立后 Augment 胶囊显示「● `<备注>` 已连接 · 延迟 23 ms」（延迟取 SSH 心跳或 TCP 建连耗时的平滑值，仅作状态参考）；短触觉一次（可关）。

### 3.6 S3 终端输入：物理键盘、系统 IME 与 KeyRail

**A. 物理蓝牙/USB 键盘（主力通道）**

- 配对与连接：在 PICO 系统蓝牙设置配对 HID 键盘（用户本人操作系统设置；应用内提供「键盘帮助」卡说明配对路径与「若蓝牙键盘无响应可改用拓展坞 USB 键盘」）；Space Pro 硬件实测支持 USB host 与 HID（`docs/WIRELESS_AND_NETWORKING.md` §六「实测支持 `android.hardware.usb.host`、PlayStation/Xbox/Switch HID」；`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md` §3.2 列 DP_IN/USB 通路）。
- 键位映射：终端 View 获得焦点后，硬件按键经 `EmulatorView.onKeyDown/onKeyUp → TermKeyListener` 生成终端字节/转义序列（源码核验 `TermKeyListener` 含 Ctrl/Fn 修饰、`KEYCODE_OFFSET=0xA00000`、F1–F12、方向、PageUp/Down、Tab 映射，来源 jackpal 仓库 `TermKeyListener.java` 第 313/424–482 行）；Compose 层在会话窗根节点用 `onPreviewKeyEvent` 拦截全局快捷键（见 3.11），其余按键交给 `AndroidView` 内 View。
- 中文输入：物理键盘上的中文输入法（如系统/第三方 IME 的拼音模式）产生的是 `InputConnection` 提交而非 KeyEvent，走 B 路径；纯英文/符号与控制键走 KeyEvent。
- 真机验收矩阵：至少一款蓝牙键盘（如用户自有蓝牙键盘）与一款 USB 键盘；用远端 `cat -v`/`showkey -a` 核对 `Ctrl+C/D/Z`、`Esc`、`Tab`、方向键 ANSI 序列、F1–F12、`Alt+` 组合；蓝牙断连/重连后按键恢复。

**B. 系统虚拟键盘与中文 IME**

- 点击终端网格区：`EmulatorView` 获焦并由 Compose 侧调用 `InputMethodManager` 显示软键盘；`onCreateInputConnection` 返回的 `BaseInputConnection` 把 `commitText` 的 Unicode 码点（含代理对）经 `TermSession.write(int)` 以 UTF-8 写入 SSH 输出流（本次核验源码链路完整，见 §2 第 11 项来源）。
- 组词期间 `setComposingText` 维护 IME 缓冲，`finishComposingText` 才发送；因此拼音候选未上屏不会进入终端；`performEditorAction` 的回车发送 `\r`。
- Day3 真机 spike（高风险项 R2）：在 PICO OS 6.3.0 上确认①点击终端能唤起系统 IME；②系统中文输入法拼音组词与候选栏可用；③提交中文在远端 `echo`/`vim` 中无乱码；④第三方 IME（若可安装）行为。结论回写本章；若系统 IME 在 Spatial 窗口内不可用或组词异常，降级方案为 KeyRail + 自研轻量虚拟键盘（含常用中文？——不做中文手写，中文输入改引导用户使用蓝牙键盘 + 主机端 tmux/粘贴；或经剪贴板粘贴中文：KeyRail「粘贴」按钮读 `ClipboardManager` 并以 UTF-8 写入会话，作为中文兜底）。

**C. 自研扩展键栏 KeyRail（眼手/手柄虚拟按键）**

- 布局：终端窗标题栏下方/底部一条可折叠键栏；第一行修饰与控制：`Esc` `Tab` `Ctrl` `Alt` `Shift` `Ctrl+C` `Ctrl+D`；第二行方向十字与 `PgUp` `PgDn` `Home` `End` `Ins` `Del`；第三行 `F1…F12` 横向滚动 + 符号 `| / - _ ~ \`；「粘贴」「选择」「字号 A- A+」「收起」。
- 修饰键采用粘滞语义：点 `Ctrl` 后进入「待组合」高亮态，再点任意字符/方向键即发送 `Ctrl+<键>` 并自动解除（可锁定模式：双击锁定，再点取消）；`Alt`/`Shift` 同理；状态用填充 + 文案（`Ctrl` 按下时键面显示 `Ctrl●`）双重表达。
- 所有 KeyRail 按键最终调用与物理键盘相同的注入入口（向 `TermKeyListener`/`TermSession` 发送对应 KeyEvent 或字节），保证三条通道结果一致；按键有 ≤12 ms 轻触觉（可关）与按压态；快速连点不丢键（事件直接入 TermSession 字节队列）。
- KeyRail 可在设置中改为「常驻底部/自动隐藏（终端获焦且物理键盘连接时隐藏）」；检测到物理键盘连接（`Configuration.hardKeyboardHidden`/`onConfigurationChanged` 或 `InputDevice` 监听）时默认自动收起以扩大终端面积，但保留一个唤出按钮。

### 3.7 S4 多会话窗口与窗口生命周期

1. 每个会话窗内容为 `SessionTerminalPane`：标题栏（会话备注、`user@host`、状态点、延迟、「重连」「在诊断中打开」「关闭窗口」）+ `AndroidView(TerminalView)`（`weight(1f)`，终端网格随窗口尺寸重算列行并通知 `TermSession`/PTY 窗口大小变化——SSH channel 支持 `sendWindowChange`，jackpal `EmulatorView` 尺寸变化回调 `TermSession` 的 `setSize`；Day4 验证 jsch `ChannelShell.setPtySize`/`sendWindowChange` 接线）+ KeyRail。
2. 窗口移动/缩放走系统标题栏与缩放柄（应用只声明 `resizeType=Automatic` 与最小尺寸）；窗口尺寸变化时节流 150 ms 重算终端行列并发送 PTY 变更，避免拖拽中高频重排。
3. 关闭会话窗：默认弹出轻确认？——MVP 决策：**关闭窗口即断开会话**（终端会话无远端持久化承诺；需要持久会话的用户按 README 指引在远端使用 `tmux`/`screen`，断开后重连 `tmux attach` 即可恢复现场，这与 AGENT-XR 中 Multiplex/Desklings 深度绑定 tmux 的行业共识一致）；标题栏「断开」与关窗同路径：发 SSH 断开、释放 channel/session、停止读线程、release TerminalView、从 `TermController.sessions` 移除；W1 活跃会话区同步更新。
4. 应用退到后台/摘头显：MVP 不做前台服务保活；Activity `onStop` 时不主动断开（SSH keepalive 维持），但 Android 后台网络/冻结策略可能导致连接中断（`docs/WIRELESS_AND_NETWORKING.md` §三记录 Android 12–16 Phantom Process Killer 与后台冻结；本应用不派生子进程，phantom 限制不直接适用，但网络冻结需真机验证）；回到前台时检查连接状态，断线则标记并提供一键重连；30 分钟 soak 包含「摘头显 2 分钟再戴回」场景。
5. 多窗资源：每个会话一个 SSH 读线程 + 一个终端 View + 字体/位图缓存；目标并发 ≥4 窗、上限 8 窗（达到上限时 W1 提示先关闭会话）；soak 核对线程数与 fd 不随开关次数增长。

### 3.8 S5 连接诊断与错误建议

- 诊断窗/内联面板按阶段执行并展示时间线：① 网络可用（`ConnectivityManager` 活动网络、Wi-Fi/其他）；② DNS 解析（主机名→地址列表，耗时）；③ TCP 连接（地址:端口，3 s 超时，耗时/失败原因）；④ SSH 握手（jsch 连接与密钥交换阶段异常归类）；⑤ 认证（公钥/密码结果）。
- `SshErrorAdvisor` 纯函数把异常/错误码映射为 `TermErrorAdvice(code, title, sentence, actions[])`，覆盖：`NETWORK_UNAVAILABLE`、`DNS_FAILED`、`TCP_TIMEOUT`（建议同 Wi-Fi/AP 隔离/端口/防火墙，引用 `docs/WIRELESS_AND_NETWORKING.md` §四「客户端隔离与 UDP 5353」同类网络知识）、`CONNECTION_REFUSED`（核对 sshd 与端口）、`HOST_KEY_MISMATCH`（→§3.5.4）、`AUTH_FAILED`（核对凭据/密钥授权）、`KEY_FORMAT_UNSUPPORTED`（重新导入 OpenSSH）、`KEX_ALGORITHM_UNSUPPORTED`（服务器过旧/库算法矩阵，记录日志并在 README 说明）、`TIMEOUT_KEEPALIVE`（断线重连）、`BIOMETRIC_LOCKED`、`KEYSTORE_UNAVAILABLE`。
- 每条建议给可执行动作按钮：「编辑主机」「重新导入密钥」「打开指纹管理」「打开诊断窗」「复制脱敏报告」；诊断报告只含主机别名/端口/错误码/耗时，**不含**主机真实地址以外的敏感信息且复制前提示；公开 issue 模板要求用户自行替换地址。
- 与 NetSight 的边界：NetSight（包 `dev.netsight.mr`，本机 `/Users/ln/Developer/Personal/netsight-mr`，MIT，Go 桥 `netdeck-bridge` 默认 `127.0.0.1:9477`、mDNS/多协议雷达，见其 `README.md` 与 `docs/PROTOCOL.md`）擅长局域网设备发现与协议雷达；SpatialTerm 只做 SSH 链路自身诊断，需要更广的网络拓扑/端口扫描时提供「打开 NetSight」深链（已安装才显示），不复制其扫描引擎、不建立构建依赖。

### 3.9 S6 返回优先级与退出

`BackHandler` + `OnBackInvokedCallback`，Activity `configChanges` 覆盖全配置不重建（与 FocusSpace/WordSpace 同一模板）：

- 会话窗获焦时 `Esc`/手柄 B：若 KeyRail 有粘滞修饰待组合，先取消修饰；否则向终端发送 `Esc` 字节（**不关闭窗口**——终端里 Esc 是常用键）；关闭会话窗用标题栏按钮或 W1 会话卡「断开」。这是终端应用与普通面板的关键差异：**Esc 默认是终端输入，不是返回**；系统返回手势/手柄 B 在会话窗内可经设置切换为「发送 Esc（默认）/关闭窗口」，默认发送 Esc。
- W1 内优先级：设置 Subwindow 打开 → 先关设置；指纹确认卡/删除确认卡/表单未保存确认 → 先关卡；主机表单编辑中 → 先退编辑；根页面再按返回 = 系统关闭应用（`Application.onStop` 强制落盘全部存储）。
- 诊断窗、密钥库管理页同理接入返回栈；手柄 B 与 Esc 在 W1/设置/卡片层走同一返回处理器。

### 3.10 输入等价映射表

| 操作 | 裸手眼手 | 手柄 | 物理键盘 |
| --- | --- | --- | --- |
| 主机/密钥/设置表单 | 注视 + 捏合 | 射线 + 扳机 | Tab 顺序 + Enter；TextField 内系统 IME |
| 连接/重连/保存 | 卡片按钮捏合 | 扳机 | 卡片聚焦 `Enter`；全局 `Ctrl+N`?（不设全局，避免与终端冲突） |
| 终端字符与命令 | KeyRail 点按（增强） | 射线点 KeyRail | 蓝牙/USB 键盘直接输入；中文经 IME 提交 |
| `Esc/Tab/Ctrl/Alt/方向/F 键` | KeyRail | KeyRail | 物理键原生映射 |
| `Ctrl+C` 中断 | KeyRail `Ctrl+C` | KeyRail | 物理 `Ctrl+C` |
| 唤起虚拟键盘 | 点终端区 | 射线点终端区 | 物理键盘存在时可不唤起 |
| 打开诊断窗 | W1 诊断按钮 | 按钮 | `D`（W1 聚焦时；会话窗内不劫持） |
| 语言切换 | 顶栏「中/EN」 | 按钮 | Tab 到按钮 Enter |
| 设置 | 齿轮 | 扳机 | `G`（W1） |
| 关闭设置/卡片 | 关闭按钮 | B | `Esc`（非终端焦点层） |
| 关闭应用 | 系统返回手势 | 系统返回/B（W1 根） | `Esc`（W1 根） |

### 3.11 文案与错误状态原则

所有提示为完整中文句子 + 可执行下一步，双语键表覆盖，典型键：`app_name`（空间终端/SpatialTerm）、`home_title`（终端控制台）、`host_add`（添加主机）、`host_address_hint`（例如 `<主机地址>`）、`addr_fullwidth_dot`（地址句点应为英文半角 `.`）、`key_import`（导入 SSH 私钥）、`key_fingerprint`（指纹 `SHA256:{fp}`）、`fp_confirm_title`（首次连接主机指纹确认）、`fp_mismatch`（主机指纹不一致，可能遭遇中间人攻击）、`conn_connecting`（正在连接 {host}…）、`conn_connected`（已连接）、`conn_failed`（连接失败：{advice}）、`ime_hint`（点终端唤起虚拟键盘；中文可直接拼音输入）、`keyrail_ctrl`（Ctrl）、`vault_locked`（密钥库已锁定，请生物识别解锁）、`keystore_unavailable`（本机 Keystore 不可用，无法安全保存凭据）、`diag_title`（连接诊断）、`session_limit`（最多同时打开 8 个会话窗）。不使用弹窗式错误打断终端；连接错误用 W1 卡片状态 + 会话窗标题栏状态 + 诊断时间线呈现。

---

## 4. 多窗口方案

### 4.1 窗口拓扑与信息架构

本产品是**纯 Planar 面板应用，不使用 Stage/Full Space**：终端网格本身是普通 Android View 渲染在 Spatial Planar 窗内；多会话价值通过「一个会话一个独立空间窗 + 一个控制台主窗」实现，可与真实房间和其他应用并存，符合大赛「多窗口是基本要求」且不依赖未验证的 Stage 多表面同屏（与 FocusSpace/云息同一拓扑决策，`docs/clones/focusspace-SPEC.md` §4.1）。

```
Shared Space（用户房间）
┌─────────────────────────────┐   ┌──────────────────────────────┐
│ W1 终端控制台 term_console    │   │ W2 会话窗 term_session_a1b2  │
│  SpatialTerm 空间终端  [诊断] │   │ ● Mac 开发机  user@<host> 23ms│
│  [中/EN] [设置]              │   │ ┌──────────────────────────┐ │
│  ┌ 主机卡片 ───────────────┐ │   │ │ $ claude --version       │ │
│  │ ● Mac 开发机  user@host │ │   │ │ 2.1.x                    │ │
│  │   ed25519 · 最近 10:24  │ │   │ │ $ █                      │ │
│  │ [连接] [编辑] [删除]    │ │   │ └──────────────────────────┘ │
│  └─────────────────────────┘ │   │ [Esc][Tab][Ctrl●][Alt][←→]…  │
│  ┌ 活跃会话 ───────────────┐ │   └──────────────────────────────┘
│  │ ● Mac 开发机   [打开窗口]│   ┌──────────────────────────────┐
│  │ ● 云主机       [打开窗口]│   │ W3 会话窗 term_session_c3d4   │
│  └─────────────────────────┘ │   │ （第二个 SSH 会话，独立线程）  │
│  密钥库：ed25519 SHA256:ab…  │   └──────────────────────────────┘
│  [导入私钥]  诊断窗 [term_diag]│        ┌─ 设置 Subwindow 360dp ─┐
└─────────────────────────────┘        │ 字号/配色/键栏/生物识别… │
   Augment 胶囊：3 会话 · 2 已连接 · Wi-Fi │ 关于 / MIT / 第三方许可 │
                                        └─────────────────────────┘
```

- W1 信息架构单屏滚动兜底：主机卡片区（`LazyColumn`/`verticalScroll`）+ 活跃会话区 + 密钥库摘要；添加/编辑主机用全屏路由或宽 Subwindow，避免在小卡片内塞表单。
- 会话窗终端区使用等宽字体（jackpal 内置位图字体仅作极小字号兜底；正式用 Android 等宽字体 `monospace` 或随仓 OFL 等宽字体，许可见第 6 章），字号 14–28 sp 三档以上连续可调；终端背景用主题色，玻璃材质仅用于标题栏/KeyRail 底板，终端网格本身用实底（保证文字对比与 ANSI 色准确，不做透明终端）。
- 窗口 id 稳定性：`term_session_<sessionId>` 的 `sessionId` 为控制器生成的短随机 id（不含主机信息）；同一 session 的窗口被系统回收后可由 W1「打开窗口」按同一 id 重新打开——但 MVP 中窗口关闭即会话结束（§3.7），因此重开 = 新建会话；id 稳定主要用于防止重复容器与生命周期核对。

### 4.2 状态共享与窗口生命周期

```
SpatialTermApplication (Application)
  └─ TermController (app 单例, StateFlow<TermState>; 主线程 Handler + 单线程 IO 执行器)
       ├─ HostStore        (filesDir/spatialterm/hosts.json：HostProfile 列表，原子写+bak)
       ├─ VaultStore       (vault.json：KeystoreCipher 加密的私钥/密码条目)
       ├─ KeystoreCipher   (Android Keystore AES-256-GCM；IV+密文；无明文降级)
       ├─ KnownHostsStore  (known_hosts.json：host:port → 类型/指纹/时间)
       ├─ TermSettings     (SharedPreferences "spatialterm_settings"：字号/配色/键栏/语言/生物识别)
       ├─ SshSessionManager (sessionId → SshSession：jsch Session/Channel + 读线程 + TermSession 桥)
       ├─ NetDiagnostics    (DNS/TCP/SSH 阶段探针 + SshErrorAdvisor 纯函数)
       └─ TermI18n         (StateFlow<AppLanguage> + TermStrings 双语键表)
W1 TermHome (DefaultWindowContainer)              ── collect TermState / 发 intent
Wn SessionTerminalPane (WindowContainer id=…)    ── collect 会话状态；持有 AndroidView(TerminalView)
Wd DiagWindow (WindowContainer id="term_diag")   ── collect 诊断时间线
设置 SettingsSubwindow                            ── 读写 TermSettings/Vault/KnownHosts
Augment 胶囊                                      ── collect 精简会话计数与状态
```

- 容器声明不自动打开：会话窗由 W1 经 `LocalSpatialNavigator.openWindowContainer(id, …)` 按需打开固定 id；禁止在 Composable 点击回调里 `new` 容器；soak 中开关 30 次用 `dumpsys window`/`dumpsys activity activities` 核对窗口数恒定（FocusSpace SPEC §4.2 同一模式）。
- 语言切换只改 `TermI18n.language` StateFlow，不调用 `AppCompatDelegate.setApplicationLocales`、不重建 Activity（矩阵既定决策，避免终端 View 与 SSH 桥重建）。
- 进程内同单例，无跨进程同步；`Application.onStop` 强制落盘 `hosts/vault/known_hosts/settings`；SSH 会话不随 `onStop` 主动关闭。
- 与系统窗口管理边界：移动/缩放走系统标题栏与缩放柄；应用只声明尺寸约束与 `resizeType`；终端网格尺寸变化转 PTY `window-change`（§3.7）。

---

## 5. 架构

### 5.1 技术栈选型：Kotlin + Spatial Compose 6.3.4 + 原生终端 View（选定），不选 WebView/xterm 为主路线

| 维度 | 原生 jackpal View + jsch（选定） | WebView + xterm.js 路线（备选/兜底） |
| --- | --- | --- |
| 终端仿真与许可 | jackpal Apache-2.0（今日 GitHub API 核验），ANSI/UTF-8/256 色/滚动成熟，Termux 终端内核同源；Java 库可直接 vendoring 为 library module | xterm.js 为 MIT（需 Day1 复核当前 LICENSE 与依赖链）；终端渲染在 WebView，需自行桥接 SSH 字节流（JavascriptInterface + 线程），cccodroid/Buffin 已验证 WebView 桥模式（AGENT-XR 来源 [25][37]） |
| 中文 IME | 已核验 `BaseInputConnection.commitText→UTF-8 write` 源码链路（§2.11） | WebView 内 IME 由 Chromium 处理，中文组词通常更顺，但 Spatial WebView/`WebViewAssetLoader` 与长连桥的生命周期需真机验证（AGENT-XR 待验证 #2） |
| SSH | mwiede/jsch Revised BSD、零依赖、Android 常用、活跃（2.28.9，2026-12-02 release）；MINA SSHD Apache-2.0 为备选但更重 | 仍需 Kotlin/Java SSH 库或自建桥；Web 侧无成熟纯 Kotlin SSH |
| 多窗与眼手 | `DefaultWindowContainer`/固定 id `WindowContainer`/Subwindow/Augment/PICO design 控件是矩阵已跑通的 6.3.4 DSL；终端作为 `AndroidView` 嵌入是标准 Compose 互操作 | WebSpatial 多窗模型不同；或普通 WebView 窗 + 原生壳，等于维护两套输入 |
| 风险 | 2020 年停更的老 View 与 Android 16/Spatial 嵌入兼容性需 Day2 spike；可回移 Termux Apache 模块修复 | WebView 性能/内存、桥接安全（Buffin 的 loopback token + 域白名单模式可参考）、云构建不调 Node 需入库前端产物 |
| 许可清洁度 | 产品 MIT + 终端 Apache-2.0 + SSH BSD + AndroidX/Kotlin Apache，全宽松；无 copyleft | xterm MIT + 同样 SSH 栈，许可同样干净，但供应链面更大 |

结论：**SpatialTerm 主仓为原生 Kotlin Spatial Compose + vendored jackpal 终端 View + mwiede/jsch**；Day2 设硬性 spike 门禁——若 `AndroidView` 嵌入 jackpal `EmulatorView` 在 Space Pro（PICO OS 6.3.0）上无法获得焦点/IME 或渲染异常且 2 个工作日内无法修复，则切换到「Compose 外壳 + 全屏 WebView + xterm.js（MIT，产物入库）+ jsch 桥」兜底路线，SPEC 回写决策；不引入游戏引擎、不引入 Termux 应用本体、不引入 JediTerm（LGPL-3.0）。

### 5.2 仓库与包结构（新建 `spatialterm-xr`，以 cloudbreath/focusspace 壳为基线）

```
spatialterm-xr/
├── LICENSE                         # MIT（产品代码与原创素材）
├── THIRD_PARTY_NOTICES.md          # jackpal Apache-2.0 全文+修改声明、jsch BSD、AndroidX/Kotlin/JUnit、PICO SDK EULA、字体 OFL
├── README.md / PRIVACY.md / vibelab.yaml
├── build.gradle.kts / settings.gradle.kts / gradle/wrapper (8.13) / gradle/libs.versions.toml
├── terminal-view/                  # :terminal-view Android library（vendored jackpal emulatorview 模块快照）
│   ├── build.gradle.kts            # com.android.library；不依赖 PICO SDK；Java 17
│   ├── LICENSE / NOTICE / MODULE_LICENSE_APACHE2   # 保留上游许可文件
│   └── src/main/java/jackpal/androidterm/emulatorview/  # EmulatorView/TermSession/TerminalEmulator/...（文件头加 SPATIALTERM-VENDOR 声明）
├── tools/  vibelab_check.py(+rules+tests，复制自 cloudbreath)、spatial-lint/(复制自 kit)、gen_*（如需图标脚本）
├── scripts/ check-ip-gate.sh / zero-leak-audit.sh / verify-licenses.sh
├── store/  图标 1024²、宽/方海报、详情图、实录视频
└── app/
    ├── build.gradle.kts
    └── src/main/
        ├── AndroidManifest.xml     # MainPlanarWindow 1120×760；term_session/term_diag 容器 meta；R1001；experimental=1；
        │                           # 权限仅 INTERNET、ACCESS_NETWORK_STATE、USE_BIOMETRIC（后两者按需）；allowBackup=false
        ├── res/ (values/strings.xml 中文默认, values-en/strings.xml 仅 app_name, drawable 自绘矢量, mipmap R1001, fonts/ 等宽 OFL)
        └── kotlin/io/github/boulea7/spatialterm/
            ├── SpatialTermApplication.kt
            ├── platform/ (TermActivity.kt, TermPrefs.kt, BiometricUnlock.kt)
            ├── app/ (TermController.kt, TermState.kt, SessionId.kt)
            ├── domain/ (HostProfile.kt, AuthMode.kt, TermModels.kt, SshErrorAdvisor.kt, Fingerprint.kt, NetError.kt)
            ├── data/ (HostStore.kt, VaultStore.kt, KeystoreCipher.kt, KnownHostsStore.kt, TermCodec.kt, AtomicJsonStore.kt)
            ├── ssh/ (SshSessionManager.kt, JschSshSession.kt, KnownHostsRepository.kt, TermSessionBridge.kt, SshTransport.kt)
            ├── terminal/ (TerminalPane.kt, TerminalViewFactory.kt, KeyRail.kt, KeyInjector.kt, TerminalTheme.kt)
            ├── diag/ (NetDiagnostics.kt, DiagTimeline.kt)
            ├── i18n/ (TermStrings.kt, TermI18n.kt)
            ├── tokens/ (TermTokens.kt)
            ├── spatial/ (SpatialHapticFeedback.kt)   # 复制自 cloudbreath-xr（MIT）
            └── ui/ (TermHome.kt, HostListCard.kt, HostForm.kt, KeyVaultScreen.kt, FingerprintConfirm.kt,
                     SessionWindow.kt, DiagWindow.kt, SettingsSubwindow.kt, StatusCapsule.kt, ConfirmDialog.kt)
        ├── test/kotlin/...         # JVM 单测
        └── androidTest/kotlin/...   # 设备测试（Keystore/终端管道/Manifest）
```

构建基线与 FocusSpace SPEC §5.2 对齐（2026-12-04 读取 cloudbreath catalog 口径）：AGP 8.13.2、Kotlin 2.1.20（Compose Compiler 插件）、core-ktx 1.13.0、appcompat 1.6.1、PICO Spatial BOM 6.3.4；新增运行时依赖仅 `com.github.mwiede:jsch`（版本 Day1 锁定，调研日最新 2.28.9）与 `androidx.biometric:biometric:1.1.0`；`compileSdk=targetSdk=35、minSdk=32`；`arm64-v8a`；`jniLibs.useLegacyPackaging=false`；仓库含 `https://artifact.bytedance.com/repository/Volcengine` 与 google/mavenCentral/gradlePluginPortal，无 `mavenLocal()`；jsch 走 Maven Central（云构建白名单公开 Maven，VIBELAB_RULES §3.2）。

### 5.3 分层、线程与渲染

- 依赖方向 `platform → ui → app(controller) → domain/data/ssh → terminal-view(jackpal)`；`domain` 为纯 Kotlin（不 import Android），错误映射/指纹格式化/编解码全部 JVM 可测；`data` 的 `KeystoreCipher` 依赖 Android Keystore，但其加解密接口抽象为 `Cipher`，JVM 测试用 AES 假实现；UI 只收集 `StateFlow` 与发 intent，不直接碰 jsch/Socket/文件。
- 线程模型：① 主线程负责 Compose/终端 View 与 StateFlow；② 单线程 IO 执行器负责 JSON 读写、Keystore 加解密、SAF 读取；③ **每个 SSH 会话一个读线程**阻塞读 channel InputStream，拿到字节后调 `TermSession.write(byte[])`（jackpal 内部 `ByteQueue` + 写线程，线程安全）；④ jsch 自身心跳线程；禁止主线程做网络/文件/Keystore 操作。会话关闭时按「关 channel → 关 session → 中断读线程（socket 关闭使阻塞读返回）→ join（带超时）→ release View」顺序释放，soak 核对线程数回落。
- 渲染：终端文字网格由 jackpal `EmulatorView` 自有 Canvas 渲染（`PaintRenderer`/`TextRenderer`，按行列绘制字形与 ANSI 样式），不经过 Compose 文本布局；Compose 只渲染外壳（标题栏/KeyRail/卡片/诊断）。每帧成本是终端脏区重绘；`EmulatorView` 已有更新回调与增量刷新；字号/配色变更走其 `setTextSize`/`setColorScheme`。
- 资源生命周期：`EmulatorView` 在 `AndroidView` 的 `onRelease`/`DisposableEffect` 中 detach 并停止更新；`TermSession` 与 SSH 会话同生命周期；剪贴板/`InputMethodManager` 焦点在窗口关闭时清理；无音频/视频资源。
- 协程：主代码沿用矩阵 Handler + Executor 模式，不直接声明协程；Compose/Spatial 传递带入的 kotlinx-coroutines 仅作运行时依赖（Apache-2.0）。

### 5.4 终端与 SSH 的桥接契约（关键接线）

```
物理键盘/IME/KeyRail
   → EmulatorView.onKey* / InputConnection.commitText / KeyInjector
   → TermKeyListener 映射为字节或转义序列
   → TermSession.mTermOut (OutputStream)
   → SshSessionBridge：termOut = channel.getOutputStream()   # 键盘字节 → SSH
SSH 远端
   → channel.getInputStream()（每会话读线程）
   → TermSession.write(bytes)  → ByteQueue → EmulatorView 重绘网格
窗口尺寸变化（节流 150ms）
   → EmulatorView 行列数 → TermSession 尺寸 → channel.setPtySize(col,row,...)/sendWindowChange
```

- PTY 类型固定 `xterm-256color`（与配色/256 色一致；真彩（24-bit）支持取决于 jackpal 版本，Day4 用 `printf '\033[38;2;…'` 真机验证；不支持则在 README 说明并降级 256 色，不影响功能）。
- 字符编码：SSH channel 字节原样透传，终端侧 UTF-8 解码（jackpal `TermSession` 默认 UTF-8 模式与 `UnicodeTranscript`）；不做任何转码，避免中文/多字节字符被截断。
- 流控与背压：依赖 jackpal ByteQueue 与 TCP/SSH 窗口；快速输出（`yes`/大日志）时终端只保留屏幕 + 回滚缓冲（5000 行可配），读线程不阻塞 SSH 接收过久——Day6 用 `yes | head -100000` 与 `cat 大文件` 验证不 ANR、内存平稳。
- 测试接缝：`SshTransport` 接口抽象 `openShell(out, in, pty)`/`close()`，JVM 单测用内存管道假传输驱动 `TermSession`（或直接测桥接字节方向）；真机用真实 SSH 服务器验收。

### 5.5 安全模块设计（详见第 7 章）

`KeystoreCipher`（Android Keystore AES-256-GCM）+ `AtomicJsonStore`（tmp+fsync+rename+`.bak`+corrupt 隔离）+ `KnownHostsStore`（指纹固定）+ `BiometricUnlock`（androidx.biometric，可选门禁）+ 日志脱敏（`TermLog` 统一包装，禁止打印密钥/密码/完整主机内容；异常只记录错误码）。安全设计对齐矩阵 SpatialFiles 已冻结的 Keystore 模式（`docs/clones/spatialfiles-SPEC.md` §7.2：Keystore AES/GCM、随机 IV、密文入 JSON、连接时内存解密、无明文降级、`allowBackup=false`），并扩展 SSH 私钥大块文本与主机指纹两类数据。

### 5.6 网络拓扑与 kit 工作流边界

SpatialTerm 作为 SSH 客户端，只主动连接用户填写的 `<host>:<port>`，适配 `docs/WIRELESS_AND_NETWORKING.md` 记录的全部既有通道（应用不感知隧道，只连 TCP 地址）：

1. **同局域网直连**：头显 Wi-Fi 与 Mac/Linux 主机同网段（Space Pro 支持 Wi-Fi 6E/7 2×2 MIMO，WIRELESS §六）；若 AP 开启客户端隔离或 UDP 5353 被拦，mDNS 发现不可用但手动 IP + 端口仍可连；诊断窗给出对应建议。
2. **USB 环回**：用户经 `adb forward tcp:<本地端口> tcp:22`（或对 `spacepro-sshd` 的 `adb forward tcp:2222 tcp:2222`）后，SpatialTerm 连 `127.0.0.1:<本地端口>`；此路径不受 Wi-Fi 波动影响。
3. **头显自运维环回（kit dogfood）**：按 WIRELESS Layer 3 部署的 `spacepro-sshd` 监听头显 `/data/local/tmp` 侧 `:2222`（Ed25519 仅公钥认证）；SpatialTerm 连 `127.0.0.1:2222` 即可在头显内获得 `shell`（UID 2000）会话，用于免 adb 的只读巡检；首次需把 SpatialTerm 生成/导入的公钥加入 `/data/local/tmp/.spacepro-ssh/authorized_keys`（由用户经 Mac/adb 完成，README 给步骤；应用不写该目录、不请求 root）。
4. **跨网**：经 tailcat（用户态 WireGuard，不占 `VpnService`，可与 FlClash TUN 共存）对端地址，或用户自建跳板/反向隧道（WIRELESS Layer 4 的 `ssh -R` 模式）；SpatialTerm 只填对应地址端口；MVP 不内置 jump host/ProxyJump（v1.1）。
5. **后台与保活边界**：不实现前台服务/本地进程；Android 16 幽灵进程查杀针对派生 zygote 子进程（WIRELESS §三），本应用无派生进程；SSH 长连靠 keepalive 与重连提示。

与矩阵其他产品的边界：与 **NetSight**（`dev.netsight.mr`，MIT）仅可选深链与诊断知识复用，无代码/构建依赖；与 **GazeDrop**（`gazedrop-xr`）MVP 不接密钥投递，v1.1 可经 SAF 接收 `Downloads/GazeDrop` 中的密钥文件（仍由用户显式导入）；与 **HoloVoice** 的语音输入/听写列 v1.1（AGENT-XR 点子 3/5 的语音通道）；与 **spacepro CLI**（本机 Go 工具）无运行时关系，README 互链工作流；与 **Persona/Buffin/Agent Deck** 类 Agent 驾驶舱不合并——SpatialTerm 是通用终端底座，未来可被其作为终端内核复用（届时再评估抽库）。

---

## 6. 依赖与许可证表

原则：运行时依赖面保持小而全宽松；终端渲染库与 SSH 库的许可证在本规格写作时（2026-12-04）经 GitHub License API、Maven POM 与上游 LICENSE 原文逐项核验；所有第三方代码许可为宽松类或平台专有 SDK（不随仓分发二进制）。

| 依赖 / 资产 | 锁定版本（Day1 复核） | 用途 | 许可证 | 核实来源（2026-12-04 核验） |
| --- | --- | --- | --- | --- |
| **jackpal/Android-Terminal-Emulator `emulatorview` 模块** | vendoring 快照（Day1 记录上游 commit SHA；上游最后提交 2020-10-20） | 终端仿真核心：`EmulatorView`/`TermSession`/`TerminalEmulator`/`TermKeyListener`/屏幕与 ANSI | **Apache-2.0** | `gh api repos/jackpal/Android-Terminal-Emulator/license` 返回 `spdx_id=Apache-2.0`、文件 `LICENSE`；仓根含 `LICENSE`、`MODULE_LICENSE_APACHE2`、`NOTICE`（`gh api contents` 列目录）；源码链路本次读 raw 文件核验（`EmulatorView.java` 1714 行、`TermSession.java` UTF-8 编码器第 142 行、`write(int)` 第 313 行） |
| Termux `terminal-view`/`terminal-emulator` 模块（仅在回移修复时参考/取代码） | termux-app `master` 快照（记录 commit） | 较新的终端 View 修复、文本选择（`textselection` 包）、手势缩放 | **Apache-2.0（例外条款）**；termux-app 应用本体为 GPL-3.0 | `https://raw.githubusercontent.com/termux/termux-app/master/LICENSE.md` 原文：「The `termux/termux-app` repository is released under GPLv3 only. ### Exceptions - Terminal Emulator for Android (jackpal) code is used which is released under Apache 2.0 license. Check `terminal-view` and `terminal-emulator` libraries.」；`gh api contents termux/termux-app/terminal-view/src/main/java/com/termux/view` 确认 `TerminalView.java/TerminalRenderer.java/TerminalViewClient.java/textselection/` 存在 |
| **`com.github.mwiede:jsch`** | 调研日 Maven Central 最新 `2.28.9`（GitHub release tag `jsch-2.28.9` 发布 2026-12-02）；0.2 线末版 `0.2.26`；Day1 二选一锁定 | SSH 客户端：密钥/密码认证、shell channel、PTY、keepalive | **Revised BSD（3 条款）** | `gh api repos/mwiede/jsch/license` 返回 `NOASSERTION`（LICENSE.txt）；curl 取 `LICENSE.txt` 原文：「JSch 0.0.* was released under the GNU LGPL license. Later, we have switched over to a BSD-style license. Copyright (c) 2002-2015 Atsuhiko Yamanaka, JCraft,Inc.」+ 三条款；Maven POM `https://repo1.maven.org/maven2/com/github/mwiede/jsch/0.2.24/jsch-0.2.24.pom` licenses 段 `<name>Revised BSD</name>` 且无依赖；`maven-metadata.xml` 确认 2.28.9 为 latest/release |
| `org.apache.sshd:sshd-core`（备选/测试用） | 最新稳定 `2.20.1`（2026-10-15 发布；maven-metadata 2026-12-04 复核；`3.0.0-M7` 为里程碑版不计稳定线） | 若 jsch 在 Android 算法矩阵不达标则切换；JVM 测试可起 loopback SSH 服务器 | **Apache-2.0** | `gh api repos/apache/mina-sshd/license` 返回 `spdx_id=Apache-2.0`、文件 `LICENSE.txt`；Maven Central `org/apache/sshd/sshd-core/maven-metadata.xml`（2026-12-04 实测 2.x 末版 2.20.1） |
| `androidx.biometric:biometric` | `1.1.0`（或 Day1 最新稳定） | 可选生物识别/设备凭据解锁密钥库 | Apache-2.0 | Google Maven POM `https://dl.google.com/dl/android/maven2/androidx/biometric/biometric/1.1.0/biometric-1.1.0.pom` licenses 段为 Apache Software License 2.0 |
| `com.pico.spatial:bom` 及 core/foundation/ui 各模块 | BOM **6.3.4** | Spatial Compose、`DefaultWindowContainer`/`WindowContainer`/`Subwindow`/Augment、PICO design 控件 | **PICO 开发者平台协议专有许可（非 OSI）**；Gradle 从 `https://artifact.bytedance.com/repository/Volcengine` 拉 AAR，本仓不提交/不再分发 SDK 二进制 | 与 FocusSpace SPEC §6 同一核验：PICO 开发者协议页 `https://developer-cn.picoxr.com/agreement/`；坐标与仓库白名单见 `/Users/ln/Developer/Personal/cloudbreath-xr/docs/VIBELAB_RULES.md` §3.2；官方样例 `Pico-Developer/PICO-Spatial-SDK-Sample-SpatialUI` LICENSE 为 Apache-2.0（仅样例） |
| Kotlin stdlib / Gradle 与 Compose 插件 | **2.1.20** | 语言运行时、Compose Compiler | Apache-2.0 | Maven Central POM 与 GitHub `JetBrains/kotlin` LICENSE（FocusSpace SPEC §6 已核验，2026-12-04） |
| `androidx.core:core-ktx` / `appcompat` / `annotation` | 1.13.0 / 1.6.1 / 1.7.0 | Kotlin 扩展、兼容 | Apache-2.0 | Google Maven POM；版本锁定读自 `/Users/ln/Developer/Personal/cloudbreath-xr/gradle/libs.versions.toml` |
| `org.jetbrains.kotlinx:kotlinx-coroutines-android`（Compose/Spatial 传递） | 解析锁定（Day1 dependencies 记录） | Compose 运行时传递依赖 | Apache-2.0 | GitHub `Kotlin/kotlinx.coroutines` LICENSE；Maven POM |
| `junit:junit` / `org.json:json`（仅测试） | 4.13.2 / 20240303 | JVM 单测 | EPL-1.0（测试依赖不进 APK）/ Public Domain | 同 FocusSpace SPEC §6 核验记录（`gh api repos/junit-team/junit4/license`；`stleary/JSON-java` LICENSE） |
| Android 平台 API：`android.security.keystore`、`BiometricPrompt`、`ClipboardManager`、`NsdManager`、`ConnectivityManager`、`InputMethodManager`、`KeyEvent`、`Canvas` | API 35（min 32；Keystore AES-GCM 自 API 23 可用） | 密钥保管、生物识别、剪贴板、mDNS、网络状态、输入、终端绘制 | Android SDK 许可；AOSP 平台代码 Apache-2.0 | 系统提供不随仓分发；Keystore 官方文档 `https://developer.android.com/privacy-and-security/keystore` 2026-12-04 curl 返回 200 |
| 等宽字体（终端） | 优先系统 `monospace`；如需随仓字体用 JetBrains Mono 或 Noto Sans Mono | 终端字形 | JetBrains Mono为 **OFL-1.1**；Noto Sans Mono 为 **OFL-1.1** | Day1 从官方仓库核验 LICENSE 并在 `THIRD_PARTY_NOTICES.md` 登记；不引入未核许可字体 |
| `tools/spatial-lint`（Node 零依赖）、`tools/vibelab_check.py` | 复制自 kit/cloudbreath | 静态门禁、Vibe Lab 校验 | 随来源仓 MIT（kit LICENSE 首行 MIT Copyright (c) 2026 Boulea7，本次读取 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/LICENSE`） | 本机路径 `tools/spatial-lint/cli.mjs`、`/Users/ln/Developer/Personal/cloudbreath-xr/tools/` |
| `scripts/zero-leak-audit.sh`、`license-audit.sh` | 复制/适配自 kit `scripts/` | 泄漏与许可门禁 | 团队自有工具（随仓 MIT） | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/scripts/zero-leak-audit.sh`（扫描工作树+索引的序列号/私网 IP/私钥/令牌/个人 SSH 公钥，只报位置不回显密钥）、`scripts/license-audit.sh` |

**明确不引入（MVP）**：Termux 应用本体及其 `termux-shared`（**GPL-3.0**，LICENSE.md 明示）；`JetBrains/jediterm`（GitHub License API 2026-12-04 核验 `spdx_id=LGPL-3.0`、文件 `LICENSE-LGPLv3.txt`——更正旧文档「JediTerm 是 Apache-2.0」的误记，RANKING §3.11/§5.1 同口径；若未来改用须履行 LGPL 源码提供/可替换义务，本项目不选）；`neyham/moshvr`（GPL-3.0）、`nokryong/mobile-codex`（GPL-3.0）等 GPL 终端/Agent 项目代码；任何 GPL/LGPL/AGPL/CC-NC 依赖；OkHttp/Retrofit（SSH 用 jsch 自带 Socket，不引入 HTTP 栈；诊断用平台 `Socket`/`InetAddress`）；Room/DataStore（JSON + SharedPreferences 足够且可审计）；Coil/Glide（无图片）；Firebase/Bugly/Sentry/Umeng 等分析崩溃 SDK。

**许可核验动作（Day1 与 Day10 各一次，结果入 README/soak 报告）**：① `./gradlew :app:dependencies --configuration debugRuntimeClasspath > build/deps.txt`，`scripts/verify-licenses.sh` 扫描坐标与 POM 许可，确认运行时无 copyleft；② vendored jackpal 模块保留 Apache LICENSE/NOTICE 并在每个复制文件头加 `// SPATIALTERM-VENDOR: from jackpal/Android-Terminal-Emulator @ <commit-sha> (Apache-2.0); package unchanged/minimal patches listed in THIRD_PARTY_NOTICES`；若回移 Termux 模块修复，同样标注其 Apache-2.0 例外来源 commit 且不复制 GPL 应用代码；③ jsch BSD 三条款全文入 `THIRD_PARTY_NOTICES.md`；④ `.gitignore` 含 `*.aar`、`build/`、`.gradle/`、`local.properties`、`*.keystore`、`*.jks`、测试用私钥；⑤ `check-ip-gate.sh` 对 `app/` 与仓根物料扫描「空间术语/tech.wangyu/Termux 应用名/JediTerm/moshvr/Multiplex/JarVS/glas.sh」等词（规格文档与 THIRD_PARTY_NOTICES 的许可/对比引用走白名单）。

---

## 7. 安全设计与数据隐私

### 7.1 安全模型与威胁边界

SpatialTerm 是「用户自带凭据、连接用户自有主机」的通用客户端，安全设计遵循 AGENT-XR §6 归纳的 XR 客户端基线（瘦客户端、凭据不出设备、指纹固定、链路加密由 SSH 协议本身提供、零泄漏）：

- **信任边界**：应用进程与 Android Keystore 是凭据保管边界；SSH 链路（SSH 协议加密 + 服务器主机密钥）是网络边界；用户填写的主机与凭据由用户负责；应用不内置任何主机、账号、密钥、令牌或演示凭据，仓库与测试夹具只使用运行时生成的临时密钥与 `example.com`/占位地址。
- **不做的事**：无账号体系、无云同步、无崩溃/分析 SDK、无广告、无远程配置、不发起任何到厂商云端的连接；除用户指定的 SSH 目标外没有任何网络端点（CI grep 门禁扫描 `HttpURLConnection|OkHttpClient|Retrofit|Firebase|Bugly|Sentry|Umeng`，注释/文档除外）。
- **明确的残余风险（写入 README/PRIVACY）**：Keystore 静态加密防的是存储提取与备份泄露（`allowBackup=false`），不防御同 UID 恶意应用或已解锁设备上的主动攻击；生物识别门禁是可选的进程级解锁；SSH 安全性最终取决于用户服务器配置与指纹核对。

### 7.2 密钥与凭据存储（Android Keystore，不明文落盘）

`KeystoreCipher` 设计（与 SpatialFiles §7.2 同模式并扩展）：

1. 主密钥：Android Keystore 内生成 `AES-256-GCM` 密钥，别名 `spatialterm_vault_master_v1`；`KeyGenParameterSpec.Builder(alias, PURPOSE_ENCRYPT|DECRYPT).setBlockModes(BLOCK_MODE_GCM).setEncryptionPaddings(ENCRYPTION_PADDING_NONE).setRandomizedEncryptionRequired(true)`；密钥材料永不离开 Keystore（官方文档 `https://developer.android.com/privacy-and-security/keystore`，2026-12-04 可达）。
2. 记录加密：每条凭据（SSH 私钥 PEM/OpenSSH 文本、私钥 passphrase、主机密码）独立随机 12 字节 IV；密文与 IV、算法版本、条目元数据写入 `vault.json`；GCM 认证标签防篡改；解密失败（密钥被清/数据损坏）返回「凭据不可用」，该条目标记并允许重新导入，**绝不回退明文存储**。
3. 存储文件：`filesDir/spatialterm/vault.json`（应用私有目录，`MODE_PRIVATE`）；写入走 `AtomicJsonStore`：`vault.json.tmp`（flush + `fd.sync()`）→ 旧主文件复制为 `vault.json.bak` → 同目录 rename；主备皆坏则改名 `vault.corrupt-<epochMs>` 隔离并以空库启动、UI 提示。
4. 内存纪律：明文私钥/密码只在建立 SSH 连接时于 IO 线程解密，传入 jsch 后不缓存到 `TermState`/DataClass 持久字段；连接结束清除引用；不写 logcat、不进异常消息、不进诊断报告、不进截图（终端窗可能显示用户命令输出——截图/录屏由用户主动操作，应用不自动采集）。
5. 可选生物识别门禁：`BiometricUnlock` 用 `androidx.biometric` `BiometricPrompt`（`BIOMETRIC_STRONG` 优先，回退设备凭据）；开启后进程内首次访问密钥库需认证；认证通过只在内存持有一个短时解锁令牌（或直接在认证回调内完成解密），不把 Keystore 主密钥设为 `setUserAuthenticationRequired(true)`（避免无锁屏凭据的头显环境直接不可用；静态加密仍由 Keystore 保证）——此取舍在 Day1 真机确认 PICO OS 6 是否录入锁屏凭据/生物识别后回写。
6. 私钥导入安全：SAF 读取的文件 URI 不持久化授权（只读取内容）；粘贴文本在导入完成后清空输入状态；导入解析在 IO 线程；支持的格式与算法以 jsch 实际支持为准，解析失败给中文错误且不写库。
7. 发布卫生：`.gitignore` 排除 `*.keystore/*.jks/*.pem/id_rsa*` 与测试密钥；`scripts/zero-leak-audit.sh` 扫描仓库与索引中的私钥块、真实 IP、序列号、Token、个人 SSH 公钥；公开仓历史同样扫描（脚本同时检查 staged 索引）。

### 7.3 主机指纹与传输安全

- `KnownHostsStore`（`known_hosts.json`，同样原子写）：键为 `host:port`（非 22 端口含端口），值含密钥类型、公钥 Base64 或其 SHA-256 指纹、`fingerprintSha256`（`SHA256:` + Base64 编码，OpenSSH 风格）、首次/最近时间。
- 首次连接 TOFU：展示完整指纹供用户经可信渠道（服务器控制台、`ssh-keygen -lf`）核对后显式信任；指纹变更硬阻断（§3.5.4），不提供「仍连接」旁路；删除/重钉需在设置或阻断卡中显式操作并记录。
- SSH 传输由 jsch 实现：加密通道、服务器认证、MAC、压缩按协商；禁用已知弱算法的策略在 Day1 按 jsch 2.28.9 默认算法集与真机服务器矩阵确认，必要时显式配置现代 KEX/ cipher/MAC（`curve25519-sha256`、`rsa-sha2-256/512`、`ssh-ed25519`、`aes-gcm` 等，以库支持为准，标「待核」）；不实现任何明文 Telnet。
- 不做证书固定/TLS（SSH 无 TLS 层）；与 AGENT-XR 中 Buffin 的 SPKI 证书固定隧道（那是 Web 桥场景）不同，本产品直连 SSH，主机身份靠指纹库。

### 7.4 数据模型与持久化

`hosts.json`（`schemaVersion=1`）：

```json
{
  "schemaVersion": 1,
  "updatedAtEpochMs": 1796349600000,
  "hosts": [
    {
      "id": "ht-20261204-001",
      "remark": "Mac 开发机",
      "host": "<host>",
      "port": 22,
      "username": "<user>",
      "authMode": "key",
      "keyEntryId": "vk-001",
      "passwordEntryId": null,
      "initialCommand": "",
      "createdAtEpochMs": 1796340000000,
      "lastConnectedAtEpochMs": null
    }
  ]
}
```

`vault.json`：`{ "schemaVersion":1, "entries":[ { "id":"vk-001", "kind":"ssh_private_key|key_passphrase|host_password", "label":"ed25519 主密钥", "keyType":"ed25519", "fingerprintSha256":"SHA256:<redacted>", "ivBase64":"<12B IV>", "ciphertextBase64":"<AES-GCM>", "createdAtEpochMs":... } ] }`。`known_hosts.json`：`{ "schemaVersion":1, "hosts":[ {"hostPort":"<host>:22","keyType":"ssh-ed25519","fingerprintSha256":"SHA256:...","firstSeenAtEpochMs":...,"lastUsedAtEpochMs":...} ] }`。设置走 `SharedPreferences("spatialterm_settings")`：`locale`（zh-CN 默认/en-US）、`terminalFontSizeSp`（默认 18，范围 14–28）、`terminalTheme`（`dark_blue` 默认/`carbon`/`light`/`amoled`）、`cursorStyle`（block/underline/bar）、`scrollbackLines`（5000）、`keyrailVisible`（auto/always/hidden）、`stickyModifiers`（true）、`hapticsEnabled`（true）、`biometricUnlock`（false）、`escBehaviorInSession`（`send_esc` 默认/`back`）、`maxSessions`（8）。

### 7.5 权限与设备能力清单

| Manifest 声明 / 能力 | 类别 | 用途 | 明确不申请 / 不使用 |
| --- | --- | --- | --- |
| `android.permission.INTERNET` | 普通权限，安装即有 | jsch SSH 连接用户指定主机（TCP 22/自定义端口）；诊断 TCP/DNS | 不访问任何厂商云端点；无 HTTP 业务请求 |
| `android.permission.ACCESS_NETWORK_STATE` | 普通权限 | 诊断窗判断网络状态与 Wi-Fi/隧道，支撑错误建议 | 不读取 Wi-Fi SSID/位置（不申请 `ACCESS_FINE_LOCATION`） |
| `android.permission.USE_BIOMETRIC`（经 androidx.biometric 合并） | 普通权限 | 可选生物识别解锁密钥库 | 不申请 `USE_FINGERPRINT` 旧权限；不采集生物特征（由系统 Keystore/Biometric 框架处理） |
| `<uses-feature android:name="android.hardware.vr.headtracking" required="false"/>` | 硬件特性 | 声明可在 VR 头显运行 | 业务不读头部姿态 |
| meta `pico.spatial.use_experimental_api=1`、R1001 图标 meta | SDK 开关/资源 | Spatial 多窗 DSL 与三层图标 | 非权限、不涉及采集 |
| SAF `ACTION_OPEN_DOCUMENT` | 系统选择器（无存储权限） | 用户显式选择私钥文件 | 不申请 `READ/WRITE_EXTERNAL_STORAGE`、`MANAGE_EXTERNAL_STORAGE` |
| 蓝牙键盘/USB 键盘 | 系统 HID 输入 | 物理键盘事件由系统派发 | 不申请蓝牙相关运行时权限（HID 键盘由系统输入栈处理；应用不做蓝牙扫描/连接） |
| 剪贴板 | 系统 API | KeyRail「粘贴」/复制终端文本 | 不在后台读剪贴板；仅用户点按粘贴时读取 |
| 注视 hover + 裸手捏合 | 系统输入链 | 控件操作 | 不申请 `EYE_TRACKING`/`HAND_TRACKING`/`SPATIAL_DATA`，不读追踪数据 |

`android:allowBackup="false"`；不声明 `RECORD_AUDIO`/`CAMERA`/`POST_NOTIFICATIONS`（MVP 无通知/语音）。`PRIVACY.md`（简体中文，结构对齐矩阵既有隐私政策）逐项写明：收集项（用户主动保存的主机别名/地址/用户名、Keystore 加密的凭据、本地设置）、存储位置（应用私有目录 + Android Keystore）、网络去向（仅用户指定的 SSH 主机）、不收集项（无账号/无分析/无广告/无崩溃上报）、权限说明、第三方组件（PICO Spatial SDK 与 AndroidX 为平台/基础库，不通过它们发送用户数据；jsch/jackpal 为本地库）、查询与删除（应用内删除主机/密钥/指纹 + 卸载）、联系方式 `{{联系邮箱}}`、隐私政策网址 `{{隐私政策网址}}`、发行主体 `{{发行主体}}` 与生效日期；商店隐私问卷与 `PRIVACY.md` 口径一致。

---

## 8. 性能预算（90 Hz / 内存 / 线程 / 包体 / 启动 / 终端吞吐）

设备依据：PICO Space Pro（B3110，SM8850P 8 核 Oryon，16 GB LPDDR5X；双 4K Micro-OLED 90 Hz；Shared Space 活跃多窗实测 `MemAvailable ~4.25 GB`），数字取自 `docs/SM8850P_OFFLINE_BENCHMARKS.md`（FocusSpace SPEC §8 引用：`MemTotal 15,770,192 kB`）与 `docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md` §1 显示模式。本应用无模型/无 3D/无视频，终端渲染是 2D 文本网格，预算余量充足；主要风险是多会话线程/句柄与老终端 View 的重绘效率。

| 维度 | 预算 / 目标 | 测量方法与门禁 |
| --- | --- | --- |
| 显示帧率 | 90 Hz 下 W1 与会话窗交互稳态 App 帧 ≥ 80 fps；KeyRail 连点、窗口拖拽、终端快速输出段 `gfxinfo` 90 百分位帧 ≤ 11.1 ms、Janky < 5%；soak 无 ANR | `adb shell dumpsys gfxinfo io.github.boulea7.spatialterm reset` 后分段操作取 Total/Janky/90/95/99；`spacepro xr soak-test --package io.github.boulea7.spatialterm --duration 1800 --interval 30 --json` |
| 终端吞吐 | 单会话 `yes`/大文件输出（≥ 5 MB 文本）不丢字节、不 ANR；屏幕滚动跟随；读线程不积压超过 ByteQueue 上限；`cat` 100 MB 日志在 30 s 内完成且 PSS 不单调增长 | 真机对测试主机跑 `yes | head -200000`、`cat /var/log/...`（用户自有主机）；logcat 无 `ByteQueue`/OOM；`dumpsys meminfo` 采样 |
| 主线程 | 主线程零网络/文件/Keystore 操作；终端按键注入为入队；窗口尺寸变化节流 150 ms；Compose 外壳重组只在状态变化时 | 代码审查 + StrictMode（debug）+ Perfetto 抽查（`spacepro xr perfetto`） |
| 内存 | APK ≤ 25 MB（目标；jackpal 纯 Java 很小、jsch 约 1–2 MB、无 .so、无素材大包；R1001 图标除外）；单会话终端 PSS 增量 ≤ 40 MB；4 会话稳态总 PSS ≤ 450 MB（红线 600 MB，低于 Shared Space `MemAvailable` 红线）；soak 末 10 分钟均值较第 5–10 分钟增长 < 20% | 每 5 分钟 `dumpsys meminfo io.github.boulea7.spatialterm` 提取 TOTAL PSS；看 Java heap 与 Graphics；soak-test `--json` 趋势 |
| 线程/句柄 | 每会话 1 个 SSH 读线程 + jsch 心跳；会话关闭后线程数回落（`/proc/<pid>/task` 计数前后一致）；fd 数开关 30 次后不增长（socket/文件/pipe） | `adb shell run-as io.github.boulea7.spatialterm ls /proc/<pid>/task | wc -l`（debug）；`ls -l /proc/<pid>/fd | wc -l`；`dumpsys activity processes` |
| 网络 | SSH keepalive 30 s；局域网命令往返按键回显延迟主观可接受（厂商级个位数毫秒说法仅 JarVS 对其方案声称，不引用为本产品指标）；Wi-Fi 切换后 10 s 内状态更新并可重连 | 真机在同 LAN、USB 环回、tailcat 三种路径各测 `ping`/交互；`spacepro wireless status --json` 记录频段（WIRELESS §四） |
| 热 | 30 分钟多会话 + 持续输出不触发热限流：`dumpsys thermalservice` 无 THROTTLING/SEVERE/CRITICAL；thermal zone 温度末段趋平 | 每 5 分钟采样 thermalservice 与 `/sys/class/thermal/thermal_zone*/temp`（命令见 FocusSpace SPEC §9） |
| 启动 | 冷启动到 W1 可交互 ≤ 3 s；首帧渲染控制台骨架与空态，存储/Keystore 加载在 IO 线程 | `adb shell am start -W -n io.github.boulea7.spatialterm/.platform.TermActivity` 取 TotalTime |
| 存储 | 私有数据 ≤ 5 MB（JSON 配置 + 加密凭据；终端回滚在内存）；`du -sh /data/data/io.github.boulea7.spatialterm` | 真机 shell/run-as |
| 窗口/包体对齐 | 会话窗开关 30 次 WindowContainer/Activity 数恒定；仅 arm64-v8a；`zipalign -c -P 16`；无自研 `.so`（若依赖传递含 `.so` 则 ELF `p_align ≥ 0x4000`）；R1001 meta 齐备 | `python3 -I tools/vibelab_check.py`；`unzip -l app-release.apk` |

工程约束：终端 View 背景实底、不做透明模糊；KeyRail 动画用 Compose 轻量状态；`reduceMotion` 下窗口/按键动效降级；不使用 zRAM 强塞大对象；SSH 读线程异常必须关闭会话并上报状态，不得静默死亡导致终端假活。

---

## 9. 30 分钟稳定性方案（Soak 验收脚本）

对应赛事准入「连续运行 30 分钟无崩溃、卡死或数据丢失」与矩阵 soak 规范。提交/发布前在 Space Pro 真机（PICO OS 6.3.0、Spatial SDK 6.3.4）执行至少一轮脚本化 + 真人佩戴循环，报告存产品仓 `docs/soak-spatialterm-<date>.md`（设备序列号/真实主机地址脱敏，不进公开仓）。按任务约束 Agent 不运行 adb；以下命令由用户本人在真机执行，Agent 负责脚本、判据与报告模板。

**前置**：设备电量 > 80% 或接电；准备至少 2 台测试目标（用户自有 Mac/Linux 主机 + 头显 `spacepro-sshd` 环回；云主机可选）与一把蓝牙键盘；候选 APK；记录 MemAvailable/thermal 基线；测试密钥为专用临时密钥（不使用个人生产密钥）。

**底层自动监护**：

```sh
spacepro xr soak-test --package io.github.boulea7.spatialterm \
  --duration 1800 --interval 30 --json | tee docs/soak-spatialterm-<date>-auto.json
```

**30 分钟业务循环（每轮约 5 分钟，共 6 轮）**：

1. 冷启动：`am start -W` 记录 TotalTime；首屏核对空态引导/已有主机列表、语言、字号设置恢复。
2. 配置轮：添加 3 个主机配置（LAN Mac、`127.0.0.1` 环回端口、一个故意错误端口/关机地址）；导入 1 把测试私钥（SAF 与粘贴各一次）；切换语言中→EN→中；切字号 14/20/28 与 3 套配色；开/关生物识别（若设备支持）。
3. 连接与指纹轮：首次连接 LAN 主机走指纹确认卡；制造一次指纹冲突（测试服务器换主机密钥或改 known_hosts）验证硬阻断与重钉；错误端口/错误凭据/关机地址三种失败各走一次诊断建议。
4. 终端压力轮：在 2 个会话窗分别跑 `yes | head -200000`、`ls -laR /usr`（或等价大输出）；蓝牙键盘输入 `echo 你好 SpatialTerm` 验证中文 UTF-8；KeyRail 纯眼手完成 `vim` 打开→`Esc`→`:q!`、`Ctrl+C` 中断 `sleep 300`、方向键翻历史；快速连点 KeyRail 50 次无丢键/ANR。
5. 多窗轮：同时开 4 个会话窗（2 台主机各 2 会话）同屏操作；会话窗开关累计 ≥ 30 次；拖动/缩放窗口各 5 次并核对 PTY 行列变化（远端 `stty size`）；Wd 诊断窗开关 3 次；设置 Subwindow 开关 3 次与 Esc 返回优先级。
6. 网络与生命周期轮：Wi-Fi 关→开/切换频段一次，观察断线状态与重连；蓝牙键盘断连重连；摘头显 2 分钟再戴回核对会话状态；`adb shell am force-stop io.github.boulea7.spatialterm` 后重启，核对主机/密钥/指纹/设置保留且 Keystore 密文可解密；debug 包经 `run-as` 制造 `vault.json` 主文件损坏验证 `.bak`/隔离恢复。
7. 每 5 分钟采样：

```sh
adb shell dumpsys meminfo io.github.boulea7.spatialterm | grep -E "TOTAL PSS|TOTAL RSS"
adb shell dumpsys gfxinfo io.github.boulea7.spatialterm | grep -E "Total frames|Janky frames|90th|95th|99th"
adb shell dumpsys thermalservice | grep -E "mStatus|ThermalStatus" | head
adb shell 'for z in /sys/class/thermal/thermal_zone*; do echo "$z $(cat $z/type) $(cat $z/temp)"; done'
adb shell logcat -d | grep -E "FATAL EXCEPTION|ANR in|E AndroidRuntime|jsch|TermSession|EmulatorView" | tail -80
```

**通过标准（全部满足才可发布）**：30 分钟 0 崩溃、0 ANR、无卡死；4 会话窗同屏稳定；窗口开关 30 次窗口/Activity/线程/fd 数恒定；PSS 稳态增长 < 20% 且无单调泄漏；帧率/热达 §8 预算；中文输入与控制键在蓝牙键盘/系统 IME/KeyRail 三通道结果一致；指纹三路径（首次/匹配/冲突）正确；force-stop 后加密凭据可恢复、私有目录无明文；`spatial-lint --strict` 0 error、JVM 单测全绿、`check-ip-gate/zero-leak/verify-licenses` 三门禁通过。另录 < 3 分钟真实实录，前 15 秒固定为「W1 添加主机 → 指纹确认 → 多窗终端并排 → 蓝牙键盘输入中文 → KeyRail 眼手 Ctrl+C」。

---

## 10. 测试计划

### 10.1 JVM 单元测试（`app/src/test` 与 `terminal-view` 无 Android 依赖部分，`./gradlew testDebugUnitTest`，JDK 21）

| 测试类 | 覆盖点 |
| --- | --- |
| `HostCodecTest` | `HostProfile`/`TermSettings` JSON 往返；缺字段默认（port=22、authMode）；坏 JSON 抛可捕获异常；未知 schemaVersion；全角句点校验与半角替换；端口 clamp 1–65535 |
| `VaultCodecTest`（注入假 `Cipher`） | 条目加密/解密往返；IV 随机（两次密文不同）；GCM 篡改检测；解密失败返回「不可用」而非明文；`AtomicJsonStore` 临时目录原子写、`.bak` 为上一版、主坏从 bak 恢复、主备皆坏隔离 `*.corrupt-*` 并返回空库 |
| `KnownHostsStoreTest` | 首次写入；同指纹放行；指纹变更判定冲突；`host:port` 键含非 22 端口；删除/重钉；指纹格式化 `SHA256:` Base64 与 OpenSSH `ssh-keygen -lf` 风格一致性（用固定测试 RSA/ed25519 公钥夹具） |
| `FingerprintTest` | 从 SSH 公钥字节计算 SHA-256 指纹的向量（用公开测试密钥固定向量，不使用任何真实凭据）；密钥类型识别 `ssh-ed25519/ssh-rsa/ecdsa-sha2-*`；OpenSSH 私钥解析器对三种格式的类型提取（夹具为测试生成密钥） |
| `SshErrorAdvisorTest` | ≥10 种错误/异常码到中文建议与动作的映射表；未知错误回退通用文案且不泄漏异常中的凭据；建议键齐全性（zh/en） |
| `SessionStateReducerTest` | `TermController` reducer：IDLE→CONNECTING→CONNECTED/ERROR/DISCONNECTED 迁移；同主机重复连接去重；会话上限 8；关闭会话移除并释放；状态不持有明文密码/私钥（断言 state 数据类无密钥字段） |
| `TerminalBridgeTest`（`SshTransport` 假实现 + jackpal `TermSession` 若可在 JVM 运行） | 键盘字节→`termOut` 方向：普通字符、`\r`、`\t`、`\u0003`（Ctrl+C）、方向键 ANSI 序列；远端字节→`TermSession.write` 后屏幕缓冲含中文 UTF-8 与 ANSI 清屏/颜色；窗口尺寸变更调用 |
| `I18nCompletenessTest` | `TermStrings` zh/en 字段与参数化键集合一致；扫描 main 源码确认除 `TermStrings` 与 `res/` 外无用户可见中文字面量（注释允许） |
| `TaskBreakdownTraceTest`（可选） | 第 2 章 17 项编号与任务表 T 编号、测试类的追踪矩阵存在性检查 |

SSH 真实协议层另在 JVM 测试中用 Apache MINA SSHD（`sshd-core` 测试依赖，Apache-2.0）在 loopback 起临时服务器 + 运行时生成密钥，验证 `JschSshSession` 的公钥/密码认证、shell 通道字节往返与主机密钥校验三路径；该测试不进 APK。

### 10.2 仪器测试（`app/src/androidTest`，Space Pro；`./gradlew assembleDebugAndroidTest`）

- `TermManifestTest`：断言仅声明 `INTERNET`、`ACCESS_NETWORK_STATE`、`USE_BIOMETRIC`（按最终实现）；无 `RECORD_AUDIO/CAMERA/READ_EXTERNAL_STORAGE/MANAGE_EXTERNAL_STORAGE/POST_NOTIFICATIONS`；`allowBackup=false`；MainPlanarWindow 与 `term_session`/`term_diag` meta、R1001 图标 meta、`pico.spatial.use_experimental_api` 存在；`TermActivity` 有 LAUNCHER intent-filter、全量 `configChanges`、`singleTask`。
- `KeystoreCipherInstrumentedTest`：真机 Android Keystore AES-256-GCM 往返；密钥别名存在；密文不等于明文；`vault.json` 文件内容无 `PRIVATE KEY` 子串；删除条目后文件重写。
- `TerminalViewSmokeTest`（QuietTestRunner 模式，不启动空间窗口）：在测试 Activity 中 `AndroidView`/直接构造 `EmulatorView`，喂入含中文、256 色、光标移动的字节流，断言 `TranscriptScreen`/文本包含预期；模拟 `commitText("你好")` 后捕获 `TermSession` 输出流字节为 UTF-8 `E4 BD A0 E5 A5 BD`；`onKeyDown(KEYCODE_CTRL_LEFT + C)` 输出 `0x03`。
- `BiometricGateInstrumentedTest`（设备支持时）：`BiometricUnlock` 不可用/取消/成功三分支（用 `BiometricManager` 能力判断与测试钩子）。
- 窗口 DSL、眼手/捏合、90 Hz、蓝牙键盘配对不做仪器自动化，列入 §10.4 真机手工矩阵。

### 10.3 静态门禁与 CI

- GitHub Actions（`ubuntu-latest` + JDK 21 + Android SDK 35）：`./gradlew testDebugUnitTest assembleDebug assembleRelease assembleDebugAndroidTest`；`node tools/spatial-lint/cli.mjs --strict .`；`python3 -I tools/vibelab_check.py`；`scripts/check-ip-gate.sh`、`scripts/zero-leak-audit.sh`、`scripts/verify-licenses.sh`。
- 本机构建口径与矩阵一致：`JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 ANDROID_HOME=$HOME/Library/Android/sdk ./gradlew assembleDebug testDebugUnitTest`；云构建 JDK 17 跑 `./gradlew assembleRelease`（unsigned APK）。
- 设备测试不在 CI；W4–W6 在 Space Pro 执行并把输出附入 soak 报告。

### 10.4 真机手工验收矩阵（用户本人执行 adb 与佩戴）

- 三通道：纯眼手/手柄走完 W1 建主机→指纹→开窗→KeyRail 命令；蓝牙键盘全键映射核对（`cat -v`）；系统 IME 中文拼音上屏；USB 键盘兜底。
- 终端兼容性：`bash/zsh`、`vim`、`top`/`htop`、`ls --color`、`man`、`tmux`（远端）、256 色与真彩色探测；大输出吞吐。
- 安全：`run-as` 私有目录检查无明文；force-stop 恢复；指纹冲突演练；生物识别开关；zero-leak 扫描产物。
- 多窗与生命周期：4 窗同屏、开关 30 次窗口/线程/fd 恒定；窗口缩放 PTY 行列；Esc 语义两档。
- 网络：同 LAN / USB 环回 / `127.0.0.1:2222` 头显环回 / tailcat 跨网四路径；Wi-Fi 切换；AP 隔离建议；飞行模式下 W1/密钥库/设置可用、连接给出网络错误。
- 无障碍与显示：zh/en × 字号三档 × 配色截图回归；对比 ≥4.5:1 审查；KeyRail 60 dp 级热区走查；`spatial-lint --strict`。
- 性能与稳定：按 §8 采集；按 §9 完成 30 分钟 soak。

---

## 11. 里程碑与任务分解表

> 排程依据 RANKING §3.11（M 级 4–6 周；单窗 SSH 切片 2–3 周）与 §4 第三波定位（2027 Q1 起；全球 Devpost 赛区截止 **2027-02-01 12:00 PT**，见 `docs/clones/RANKING.md` §4 与 `docs/CONTESTS_AND_AWARDS.md`，具体规则提交前以官方页为准）。本项目不插入 2026-12-19 中国区冲刺主线；建议 12-05 起由子代理并行完成「建仓 + 许可 vendoring + Spike」等不占真机时段的工作，12-21 第一波提交后进入全职冲刺，2027-01-31 前完成 MVP 与 soak，对齐 2-01 全球窗口与 Vibe Lab/Early Access 长期发布。日期为规划估算（待核：用户人力与真机周末场次）。

### 11.1 阶段里程碑

| 阶段 | 日历（建议） | 结束可验证产物 |
| --- | --- | --- |
| P0 规格与基线 | 2026-12-05 – 12-19（并行碎片） | 本 SPEC 冻结；`spatialterm-xr` 建仓（MIT、CI、vibelab 校验器、spatial-lint、三门禁脚本）；jackpal `:terminal-view` vendoring 快照 + 许可文件；jsch 版本锁定与依赖许可扫描；**Day2 Spike 结论**（AndroidView+EmulatorView 在 Space Pro 能否获焦/IME/渲染；不通过则启动 WebView+xterm 兜底评估） |
| P1 Slice-0 单窗 SSH | 12-21 – 01-02（约 2.5 周） | 主机表单 + HostStore；KeystoreCipher + VaultStore；KnownHosts；jsch 连接 + 终端桥打通；单会话窗 + 物理键盘 + 系统 IME 中文；JVM/仪器测试全绿；真机连 1 台 Mac + 环回 spacepro-sshd 成功；可出 Slice-0 APK 给少数开发者试用 |
| P2 多窗与输入 | 01-03 – 01-16（约 2 周） | TermController 单例；≥4 会话窗稳定 id 拓扑与生命周期；KeyRail 全键 + 粘滞修饰；窗口缩放 PTY 变更；文本选择/复制；字号/配色/设置 Subwindow；中英双语 + i18n 测试；spatial-lint 0 error |
| P3 诊断、安全与打磨 | 01-17 – 01-24（约 1 周） | NetDiagnostics + SshErrorAdvisor（≥10 映射）+ 诊断窗 + NetSight 深链；生物识别门禁；指纹管理；权限/隐私文案；三门禁与 zero-leak；README/THIRD_PARTY_NOTICES/PRIVACY 定稿 |
| P4 真机验收与发布 | 01-25 – 01-31（约 1 周） | §9 30 分钟 soak 报告；§10.4 手工矩阵全过；release APK + SHA-256 + 16 KB 对齐；R1001/海报/详情图/<3 分钟实录；vibelab.yaml 真实字段与占位符替换；锁定 Commit；用户本人提交 Devpost/Vibe Lab |
| 赛后迭代 | 2027-02 起 | v1.1：mDNS 主机发现 + 配对码、SFTP/端口转发/ProxyJump、mosh 评估、语音输入（HoloVoice）、会话瓦片墙/Agent 状态（AGENT-XR 点子 5）、tmux 会话枚举 |

### 11.2 任务分解表（T 编号即追踪号，与第 2 章功能项、第 10 章测试对应）

| ID | 任务 | 主要产物 | 估算（人日） | 依赖 | 验收对应 |
| --- | --- | --- | --- | --- | --- |
| T01 | 建仓与工程基线（MIT/CI/AGP/Kotlin/PICO BOM/R1001/vibelab/spatial-lint/门禁脚本） | `spatialterm-xr` 可 assembleDebug | 1.5 | — | F1 |
| T02 | jackpal 终端模块 vendoring 与许可台账；Spike：AndroidView 嵌入/焦点/IME/渲染 | `:terminal-view` 编译；Spike 报告回写 §5.1/§3.6 | 2 | T01 | F8/F11/R1 |
| T03 | 领域模型与 codec：HostProfile/TermSettings/JSON 原子写 | `domain/`、`data/AtomicJsonStore` + 单测 | 1.5 | T01 | F3 |
| T04 | KeystoreCipher + VaultStore（AES-GCM/IV/原子写/损坏隔离） | `data/security/` + JVM/仪器测试 | 2 | T01 | F4 |
| T05 | 私钥解析与指纹（OpenSSH/PEM、类型、SHA-256）；SAF 导入与粘贴 | `domain/Fingerprint.kt`、导入 UI | 2 | T04 | F4 |
| T06 | BiometricUnlock 可选门禁 | `platform/BiometricUnlock.kt` + 仪器分支测试 | 1 | T04 | F5 |
| T07 | KnownHostsStore + 指纹确认/冲突 UI | `data/KnownHostsStore.kt`、`FingerprintConfirm.kt` + 单测 | 1.5 | T03 | F6 |
| T08 | jsch 连接引擎与 SshTransport 接缝；认证/keepalive/状态机 | `ssh/` + loopback SSHD JVM 测试 | 3 | T03,T05,T07 | F7 |
| T09 | 终端桥接：TermSession↔channel 流、PTY 尺寸、UTF-8、读线程生命周期 | `ssh/TermSessionBridge.kt`、`terminal/TerminalViewFactory.kt` | 2.5 | T02,T08 | F8 |
| T10 | TermController 单例 + TermState StateFlow + 会话表/上限/落盘 | `app/TermController.kt` + reducer 测试 | 2 | T03–T08 | F2 |
| T11 | W1 主控制台：主机卡片列表、空态引导、活跃会话区、顶栏 | `ui/TermHome.kt`、`HostListCard.kt` | 2.5 | T10 | F14 |
| T12 | 主机表单（校验/全角句点/认证分段/凭据保存开关） | `ui/HostForm.kt` | 1.5 | T03,T04 | F3 |
| T13 | 密钥库 UI（列表/指纹/导入/删除/生物识别入口） | `ui/KeyVaultScreen.kt` | 1.5 | T05,T06 | F4/F5 |
| T14 | 会话窗 SessionWindow + 多 WindowContainer 拓扑与生命周期 | `ui/SessionWindow.kt`、Manifest meta | 2 | T09,T10 | F13 |
| T15 | 物理键盘映射接线与全局快捷键；蓝牙/USB 真机矩阵 | `terminal/KeyInjector.kt`、`TermActivity` key 处理 | 1.5 | T09 | F10 |
| T16 | 系统 IME 验证与中文闭环；剪贴板粘贴兜底 | TerminalPane IME 接线 + 真机记录 | 1 | T02,T09 | F11 |
| T17 | KeyRail 扩展键栏（修饰粘滞/锁定、方向/F 键/符号、眼手手柄） | `ui/KeyRail.kt` | 2 | T15 | F12 |
| T18 | 文本选择/复制（回移 Termux Apache 选择能力或最小实现） | `terminal/TextSelection.kt` | 1.5 | T02 | F9 |
| T19 | NetDiagnostics + SshErrorAdvisor + 诊断窗 + NetSight 深链 | `diag/`、`ui/DiagWindow.kt` + 单测 | 2.5 | T08 | F15 |
| T20 | 设置 Subwindow（字号/配色/光标/回滚/键栏/Esc 语义/触觉/语言/指纹管理/关于许可） | `ui/SettingsSubwindow.kt`、`tokens/TermTokens.kt` | 2 | T10 | F16 |
| T21 | 中英双语键表与齐全性测试；spatial-lint/无障碍走查 | `i18n/`、CI | 1.5 | T11–T20 | F16 |
| T22 | 三门禁/CI/许可台账/PRIVACY/README/THIRD_PARTY_NOTICES | `scripts/`、文档 | 1.5 | 全部 | F17 |
| T23 | 真机第一轮 + 30 分钟 soak + 修 bug 回归 | `docs/soak-spatialterm-*.md` | 3（用户真机时段 + Agent 修复） | T01–T22 | §9/§15 |
| T24 | 参赛/发布物料（R1001 品牌重绘、海报、详情图、实录、vibelab.yaml、Commit 锁定） | `store/`、yaml | 2 | T23 | F17 |

合计约 **42 人日**（含真机与物料；RANKING 的 4–6 周是单人日历口径，子代理扇出可压缩编码日历但真机时段与评审不可压缩；Slice-0 = T01–T12 中连接主链相关项约 18–20 人日，与「2–3 周切片」一致）。分工边界：Agent 写代码/文档/脚本、跑 JVM 单测与静态门禁、产出物料源文件；**adb 安装与真机操作、蓝牙键盘配对、soak 佩戴、git commit/push、Devpost/Vibe Lab 提交均由用户本人执行**（本任务不 commit、不 push、不运行 adb）。

---

## 12. 风险与对策

| # | 风险 | 概率 | 影响 | 对策 / 验证 |
| --- | --- | --- | --- | --- |
| R1 | jackpal 上游 2020 年停更，老 `EmulatorView` 与 Android 16 / Spatial Compose `AndroidView` 互操作存在焦点、IME、16 KB、边缘行为兼容风险 | 中 | 高（终端是产品本体） | P0 设 Day2 硬性 Spike（最小终端 demo 在 Space Pro 跑通管道字节 + 焦点 + IME）；vendoring 后可回移 Termux `terminal-view` 的 Apache-2.0 修复（许可例外已核验）；2 个工作日不通则切 WebView+xterm.js（MIT）兜底路线并回写 §5.1；`TerminalViewSmokeTest` 锁定管道行为 |
| R2 | PICO 系统 IME 在 Spatial 窗口内不可用或中文组词/上屏异常，重蹈「键盘不能输入中文」差评 | 中 | 高（核心痛点） | 源码链路已核验 `commitText→UTF-8 write`；P1 Day3 真机验证系统 IME + 第三方中文 IME；兜底：KeyRail + 剪贴板粘贴中文（`ClipboardManager`→UTF-8 写入）+ README 引导蓝牙键盘中文 IME；验收以远端 `echo 你好` 无乱码为准 |
| R3 | 蓝牙键盘 HID 配对/键位/中文输入法切换在 PICO OS 6 上行为不确定；Ctrl/Alt/Fn 组合或功能键缺失 | 中 | 中 | 真机矩阵覆盖至少一款蓝牙 + 一款 USB 键盘（USB host/HID 有本机文档佐证）；用 `cat -v`/`showkey -a` 逐键核对；KeyRail 提供全部控制键等价路径；README 列已验证键盘与配对步骤；不申请蓝牙权限（系统 HID 栈） |
| R4 | mwiede/jsch 在 Android 上的现代算法（ed25519/rsa-sha2/现代 KEX）或 2.x 版本兼容性、DEX 方法数问题 | 低 | 高 | 选零依赖库（0.2.24 POM 无依赖已核验）；Day1 锁版本 + dependencies + license 扫描；真机连 macOS/Linux/`spacepro-sshd` 三类服务器验证算法矩阵；不达标切 Apache MINA SSHD 2.20.x（Apache-2.0；2026-12-04 Maven 元数据最新稳定 2.20.1，loopback 测试已备）；错误映射含 `KEX_ALGORITHM_UNSUPPORTED` 中文建议 |
| R5 | 多会话线程/FD/终端 View 泄漏，30 分钟 soak 出崩溃或内存单调增长 | 中 | 高（准入③） | 严格会话释放顺序与 join 超时；每会话读线程模型；soak 含开关 30 次与 4 窗并发；采样 `/proc/<pid>/task`、`fd`、PSS；`SshSessionManager` 单测覆盖关闭路径 |
| R6 | 凭据泄漏：私钥/密码明文落盘、日志/异常/截图/仓库泄漏真实主机或密钥 | 中 | 高（安全承诺） | Keystore AES-GCM + 无明文降级 + `allowBackup=false`；内存纪律与日志脱敏；`zero-leak-audit.sh` 扫工作树与索引；测试只用临时密钥与占位地址；公开仓前人工复核；PRIVACY 如实；安全验收含 `run-as` 检查 |
| R7 | 主机指纹 TOFU 被 MITM 或用户误点信任；指纹冲突处理不当 | 低 | 高 | 首次显式指纹卡 + 可信核对指引；冲突硬阻断无旁路；`KnownHostsStoreTest` 三路径；README 安全章节解释 TOFU 模型与服务器换钥流程 |
| R8 | 网络环境复杂（AP 隔离、Wi-Fi 切换、企业网络、单 VpnService 冲突、后台冻结）导致连接/保活问题 | 中 | 中 | 诊断窗分阶段探针 + 中文建议；文档对接 WIRELESS 四层通道（LAN/adb 环回/spacepro-sshd/tailcat）；MVP 不做后台服务，回前台状态校验 + 手动重连；keepalive 30 s；soak 含切网/摘戴 |
| R9 | 许可污染：误拷 Termux 应用本体（GPL-3.0）、JediTerm（LGPL-3.0）、moshvr（GPL-3.0）代码，或字体/图标许可不清 | 中 | 高（L 维度与发布） | 第 6 章白名单 + `verify-licenses.sh` 运行时依赖扫描；vendoring 文件头与 THIRD_PARTY_NOTICES；`check-ip-gate.sh` 扫 copyleft 项目名；字体只用 OFL/系统；Day1/Day10 两次核验 |
| R10 | 排期风险：M 级 4–6 周且排在第三波，人力与真机周末场次受 12-19 主线与并行泳道竞争 | 高 | 中 | P0 规格与建仓/Spike 可并行碎片完成；Slice-0（T01–T09/T11/T12/T15/T16 主链）2–3 周先出可用版；17 项 MVP 与 2.2 不做清单冻结，v1.1 项不插入；haiku 扇出 + 关键评审；真机集中在周末场次 |
| R11 | 开发者工具类在 Vibe Lab/Space Program/Devpost 的赛道、审核与隐私要求不确定（AGENT-XR 待验证 #5） | 中 | 中 | 提交前以 `https://spaceprogram-cn.picoxr.com/` 与 Devpost 官方 Rules 复核；`vibelab_check.py` 与既有规则台账先行；隐私政策用占位符待用户填写；全球 Devpost（2027-02-01，模拟器 + pico-cli 可评审）作为主窗口，不依赖中国区 12-19 |
| R12 | 终端小字在 40 PPD Micro-OLED 上的可读性与长时间佩戴疲劳；眼手操作 KeyRail 精度 | 中 | 低-中 | 终端字号三档 + 连续调节、高对比配色、实底；KeyRail ≥56 dp 大键；明确物理键盘为主力输入；真机对比度/字号走查与佩戴记录；spatial-lint 门禁 |
| R13 | 子代理扇出实现质量参差（SSH 桥线程模型、Keystore 用法、终端生命周期被写成 UI 状态） | 中 | 中 | 安全/连接/存储全部在 domain/data/ssh 层并带单测与 loopback SSHD 测试；任务卡按 T 表与验收标准拆分；合并前全量单测 + lint + 三门禁；关键路径（T04/T08/T09）主代理评审 + 真机验收 |
| R14 | 公开仓库被当作「含真实运维信息」的渠道：README/issue/截图出现个人主机、IP、设备序列号 | 低 | 高（矩阵零泄漏政策） | 全部示例占位符；soak 报告脱敏后才入仓；`zero-leak-audit.sh` 纳入 CI 与提交前检查；截图用测试主机/占位；issue 模板提示脱敏 |

---

## 13. 开源许可证选择与理由

**决策：`spatialterm-xr` 产品代码、原创 UI/图标/脚本与文档整体采用 MIT License（Copyright (c) 2026 Boulea7，与矩阵仓一致）；vendored 的 jackpal 终端仿真模块保留其 Apache-2.0 许可与版权声明（作为仓内 `:terminal-view` library module 独立成模块、文件头标注 vendoring 来源与 commit）；SSH 库 mwiede/jsch 以未修改 Maven 依赖引入（Revised BSD，保留版权与许可声明于 THIRD_PARTY_NOTICES）；AndroidX/Kotlin/Biometric 为 Apache-2.0；PICO Spatial SDK 为专有 EULA 平台依赖，不随仓再分发二进制；字体用 OFL；不引入任何 GPL/LGPL/AGPL 代码。**

选 MIT 的理由：

1. **与矩阵许可口径一致、协作零摩擦**：pico-space-pro-kit、cloudbreath-xr、neon-coaster-xr 为 MIT，wordspace-xr/spatialfiles 路线为 Apache-2.0；SpatialTerm 产品层无专利算法、无复杂分发，MIT 最通用；复制矩阵自有 `SpatialHapticFeedback` helper（MIT）与 vibelab/spatial-lint/门禁脚本只需保留版权声明。
2. **与 Apache-2.0/BSD 依赖共存无张力**：MIT 产品仓可以包含 Apache-2.0 的 vendored 模块与 BSD 依赖；Apache-2.0 的专利授权与 NOTICE 义务通过独立模块 + `THIRD_PARTY_NOTICES.md` + 保留上游 LICENSE/NOTICE 履行；jsch BSD 三条款要求保留版权声明，同样在 NOTICE 与 About 页呈现。
3. **规避 copyleft 是本项目的核心许可决策**：终端品类最容易踩的坑是直接拷 Termux 应用本体（GPL-3.0）或 JetBrains JediTerm（LGPL-3.0，今日 API 核验）；RANKING §5.1 已把「SpatialTerm 只用 jackpal Apache 终端视图、不碰 Termux/JediTerm」列为红线。本规格第 6 章把每个组件的许可与核验来源固化，`verify-licenses.sh` 在 CI 拦截 copyleft 运行时依赖。
4. **服务生态与赛事目标**：RANKING 给 L=5（全链路宽松）与 P=3（开发者声誉/kit 生态）；MIT + 干净许可台账使 SpatialTerm 可被 Persona/Buffin/Agent Deck 等未来项目作为终端内核复用，也符合大赛「开源、可二次开发加分」与 Vibe Lab 云构建只拉公开 Maven/一个 GitHub 仓的约束。

许可核验记录（2026-12-04）：jackpal Apache-2.0（GitHub License API + LICENSE/MODULE_LICENSE_APACHE2/NOTICE 目录）；mwiede/jsch Revised BSD（LICENSE.txt 原文 + Maven POM `<name>Revised BSD</name>` + 元数据版本）；apache/mina-sshd Apache-2.0（GitHub License API + Maven 元数据最新稳定 2.20.1，2026-10-15 发布；3.0.0-M7 为里程碑版）；JetBrains/jediterm LGPL-3.0（License API `LICENSE-LGPLv3.txt`）；termux-app GPLv3-only 与 terminal-view/terminal-emulator 的 Apache-2.0 例外（LICENSE.md 原文）；androidx.biometric 1.1.0 Apache-2.0（Google Maven POM）；Kotlin/AndroidX 口径同 FocusSpace SPEC §13 台账；PICO SDK EULA 同 FocusSpace §6。Day1 与 Day10 各跑一次依赖许可扫描并把输出存档。

---

## 14. 上架物料与发布

规格基准复用 `/Users/ln/Developer/Personal/cloudbreath-xr/docs/VIBELAB_RULES.md` §5 物料硬规格与 §4 `vibelab.yaml` Schema（与 FocusSpace SPEC §14 同口径）；物料管线复用 cloudbreath `tools/make_icon.py`/`make_poster.py`（Pillow + 仓内 OFL 字体），品牌源为原创终端窗 + 光标/钥匙标记与 §1.3 色板（`#0B0E14`、`#4CC2FF`、`#39D353`、`#F85149`）。

| 物料 | 硬规格 | SpatialTerm 交付物 | 时点 |
| --- | --- | --- | --- |
| 图标 `app.icon` | PNG/JPG 精确 1024×1024、≤4 MB、sRGB、去 EXIF | `store/icon-1024.jpg`：深色终端窗 + 青色光标 + 钥匙孔原创标记 | T24 |
| 宽海报 `app.landscape`（必填） | 精确 2560×1440、≤5 MB | `store/poster-2560x1440.jpg`：多空间终端窗并排 + 中文命令行 + 大标题「把终端放进空间」；标题高 ≥ 画面 6%；右下留平台安全区 | T24 |
| 方海报 | 1024×1024、≤5 MB | `store/square-poster-1024.jpg` | T24 |
| 详情图 1–7 张 | 2560×1440、单张 ≤5 MB | 至少 1 张真机截图；叙事：①多窗 SSH 并排 ②蓝牙键盘/中文 IME ③指纹确认与诊断建议 ④KeyRail 眼手操作；提交前必须换真机截图 | T23–T24 |
| 实录视频 | MP4 H.264 1080p+、≤500 MB、<3 分钟、前 3 秒无片头、真实实录 | `store/spatialterm-demo.mp4`：前 15 秒固定钩子（建主机→指纹→多窗→中文输入→KeyRail Ctrl+C）；无第三方 IP/音乐 | T24，用户本人录屏 |
| 包内 R1001 图标 | PXRC-R1001 三层 1024 PNG + SDF 掩码 + `icon.3d.list/icon.sdf.list` | `res/drawable/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`、`mipmap-xxxhdpi/ic_spatial_launcher.png` | T01 随壳，T24 换品牌 |
| 隐私政策 | 简体中文、可打开、与问卷一致 | `PRIVACY.md`，联系方式 `{{联系邮箱}}`、网址 `{{隐私政策网址}}`、主体 `{{发行主体}}`；发布后可挂 GitHub Pages | T22 初稿，T24 填占位 |
| `vibelab.yaml` | 真实字段 | `app.name: SpatialTerm 空间终端`（≤50 字符）；slogan ≤80 字符拟「头显里的多窗口 SSH 终端：Keystore 密钥、中文键盘、Apache 许可，会话在空间里并排。」；description ≤1000 字符；`build.repo_url: https://github.com/Boulea7/spatialterm-xr`、`tech_stack: android_spatial`、`ai_tool: "Claude Code"` 与实际模型如实；`build.features` 勾 `controller_support`，**不勾** `hand_tracking/eye_tracking`；`containers: [{id:"MainPlanarWindow",form:"planar"},{id:"term_session",form:"planar"},{id:"term_diag",form:"planar"}]`；标签从 `vibelab_rules.json` 当期枚举选开发者工具/效率最贴近键（T24 对照确认） | T24 |

发布通道与时间：主目标为 **2027-02-01 全球 Devpost 赛区**（官方模拟器 + `pico-cli` 可评审，RANKING §4）与 Vibe Lab/Early Access 长期迭代；Slice-0 可在 P1 完成后先以 Vibe Lab 内测/仓库 Release 形式给 kit 受众 dogfood。中国区 2026-12-19 窗口不纳入本项目承诺；若 P0/P1 进度超预期且用户决定追加，须先过 VIBELAB_RULES 当期规则复核（开发者工具类是否接受、赛道与前缀口径，AGENT-XR 待验证 #5）。提交、上传、adb 安装均由用户本人执行；Agent 不 commit/push/不运行 adb。

---

## 15. 验收标准（Definition of Done）

**功能验收（对照第 2 章 17 项，逐项有证据）**

1. 干净克隆 `./gradlew testDebugUnitTest assembleDebug assembleRelease assembleDebugAndroidTest` 全绿；JVM 测试覆盖 §10.1 全部类且通过；`python3 -I tools/vibelab_check.py` 无 FAIL；`spatial-lint --strict` 0 error；`check-ip-gate.sh`、`zero-leak-audit.sh`、`verify-licenses.sh` 通过。
2. Space Pro 真机安装/启动/退出/恢复正常，冷启动到 W1 可交互 ≤ 3 s；Manifest 权限列表与 §7.5 完全一致（仅 INTERNET/ACCESS_NETWORK_STATE/USE_BIOMETRIC 等声明项）。
3. 纯键盘（Tab/Enter + 蓝牙键盘字符与控制键）与纯眼手/手柄（KeyRail + 控件）各走完一遍「添加主机 → 导入/选择密钥或密码 → 指纹确认 → 会话窗 shell → 输入命令 → KeyRail Ctrl+C → 开窗/关窗」；系统 IME 中文「你好」在远端 UTF-8 正确显示。
4. 三类真实连接目标成功：用户 Mac/Linux 主机（LAN）、`127.0.0.1` USB 环回或 tailcat 路径、头显 `spacepro-sshd` 环回（`127.0.0.1:2222`，用户已加公钥）；密码与公钥两种认证各至少一次；错误端口/错误凭据/关机/指纹冲突四情形中文建议正确且无崩溃。
5. ≥4 个会话窗同屏独立工作；会话窗开关 30 次后 `dumpsys window`/`dumpsys activity activities` 窗口与 Activity 数恒定，`/proc/<pid>/task` 线程数与 `/proc/<pid>/fd` 数回落无增长；窗口缩放后远端 `stty size` 变化。
6. 安全验收：`run-as` 检查 `filesDir/spatialterm/` 中 `vault.json` 无明文私钥/密码（只有 IV+密文）；Keystore 仪器测试通过；`am force-stop` 后配置与加密凭据保留并可连接；指纹冲突硬阻断；仓库与 APK 解包扫描无真实主机/IP/序列号/密钥/令牌（zero-leak 报告存档）；APK 运行时依赖许可扫描无 GPL/LGPL/AGPL。
7. 终端兼容性：`vim`/`top`/`ls --color`/大输出（≥5 MB）无花屏/ANR/丢字节；字号三档与三套配色生效；文本复制内容正确。
8. §9 的 30 分钟 soak 满足全部通过标准并产出脱敏报告；性能达 §8 预算（帧率/PSS/热/启动）。
9. 中英双语切换即时且杀进程保留；`I18nCompletenessTest` 通过；大字号/高对比下无截断；所有可点元素有 semantics。
10. 发布物料齐备且规格合格（§14）；`THIRD_PARTY_NOTICES.md` 含 jackpal Apache-2.0 全文与 vendoring 来源 commit、jsch BSD 全文、PICO SDK EULA 说明；README 含构建（JDK21/Android SDK 35）、安装、蓝牙键盘/中文 IME、四类连接场景、tmux 持久会话建议、第三方许可与 PICO SDK 前置说明；`PRIVACY.md` 占位符已由用户替换为真实 `{{发行主体}}`/`{{联系邮箱}}`/`{{隐私政策网址}}`。
11. 全程未复制 Termux 应用本体/JediTerm/moshvr 等 copyleft 代码；`check-ip-gate` 与人工复核确认无第三方游戏/影视 IP 名称、角色、美术，无对标应用资产。

**未验证项必须显式标注「待核」并在真机阶段闭环**：PICO 系统 IME 中文行为（R2）、蓝牙键盘具体型号矩阵（R3）、jsch 2.28.9 在 Android 16 的算法矩阵（R4）、BiometricPrompt 在 PICO OS 6 的可用性（§7.2-5）、真彩色终端支持（§5.4）、Devpost/Vibe Lab 对开发者工具类的当期规则（R11）。

---

## 16. 参考来源（核验记录）

**本仓文档（绝对路径，2026-12-04 读取）**

- 排名与选题：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/RANKING.md`（第 48 行总表第 11 名 `spatialterm` 3.50；§3.11 逐行评分与 MVP 一句话；§4 第三波第 9 项排程；§5.1 许可红线表含 Termux/jediterm 更正；§5.2 品牌禁用清单含「空间术语、空间笔记/小宇杂货铺 `tech.wangyu`」）。
- 格式模板：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/focusspace-SPEC.md`（15 章结构、窗口/输入/soak/测试/里程碑/许可/物料写法与 6.3.4 构建基线）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/spatialfiles-SPEC.md`（§3 中文表单/错误建议、§7.2 KeystoreCipher 凭据加密模式、§7.5 权限表）。
- XR 终端与 Agent 谱系：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/agent-xr.md`（结论速览 1–8；§1.1 JarVS、§1.2 Multiplex、§1.3 glas.sh、§1.4 Desklings、§2.3 moshvr、§2.4 Android Agent 运行时表、§6 安全基线、来源表 [1]–[43]、待验证 1–10；点子 5 舰队终端墙）。
- 网络与无线：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/WIRELESS_AND_NETWORKING.md`（§一锁机边界；§二四层持久化与 `spacepro-sshd` :2222/tailcat/`ssh -R`；§三 Phantom Process Killer；§四 Wi-Fi 6E/7 与 AP 隔离/mDNS 5353；§六硬件规格与 USB HID）。
- 设备架构：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`（B3110/swan/SM8850P/Android 16/PICO OS 6.3.0；OpenXR 与权限矩阵；§4 AVF/Microdroid 重启边界与 `/data/local/tmp` f2fs exec；§5 SpatialRuntime 6.3.0 与系统服务）。
- 硬件性能基线：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/SM8850P_OFFLINE_BENCHMARKS.md`（经 FocusSpace SPEC §8 引用：MemTotal 15,770,192 kB、Shared Space MemAvailable ~4.25 GB）。
- 工具链与矩阵仓：`/Users/ln/.local/bin/spacepro --help`（2026-12-04 读取：`wireless`/`netdeck`/`xr soak-test` 命令组）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/scripts/zero-leak-audit.sh`、`scripts/license-audit.sh`、`tools/spatial-lint/cli.mjs`、`LICENSE`（MIT）；`/Users/ln/Developer/Personal/netsight-mr/README.md`（netdeck-bridge `127.0.0.1:9477`、mDNS、配对码、MIT）、`docs/PROTOCOL.md`、`android/app/build.gradle.kts`（`applicationId = "dev.netsight.mr"`）、`LICENSE`；`/Users/ln/Developer/Personal/cloudbreath-xr/docs/VIBELAB_RULES.md`（R4/R6 一仓一应用、§3.2 云构建依赖白名单、§5 物料规格、§7.4 内容合规）；`/Users/ln/Developer/Personal/wordspace-xr/docs/SPEC.md`（物理键盘 `onPreviewKeyEvent` 与三通道等价写法）。

**在线许可与源码核验（2026-12-04，经已登录 `gh` API、curl  raw/Maven）**

- `https://github.com/jackpal/Android-Terminal-Emulator`：License API `Apache-2.0`；仓根文件列表含 `LICENSE/MODULE_LICENSE_APACHE2/NOTICE/emulatorview/`；最新提交 2020-10-20；`emulatorview/.../EmulatorView.java`（`onCreateInputConnection` 第 630 行、`commitText` 第 791 行、`sendText/mapAndSend` 第 646–680 行）、`TermSession.java`（UTF-8 encoder 第 142 行、`write(String)` 第 293 行、`write(int)` 第 313 行）、`TermKeyListener.java`（`KEYCODE_OFFSET` 第 313 行、映射第 424–482 行）。
- `https://github.com/termux/termux-app/blob/master/LICENSE.md`：GPLv3-only 与 terminal-view/terminal-emulator Apache-2.0 例外原文；`terminal-view/src/main/java/com/termux/view/` 文件列表（`TerminalView.java` 等）。
- `https://github.com/mwiede/jsch`：License API `NOASSERTION`；`LICENSE.txt` BSD-style 原文（JCraft 2002–2015）；Maven `com.github.mwiede:jsch` maven-metadata（latest/release `2.28.9`、0.2 线至 `0.2.26`）；`0.2.24` POM licenses=Revised BSD 且无依赖；GitHub release `jsch-2.28.9` 发布 2026-12-02。
- `https://github.com/apache/mina-sshd`：License API `Apache-2.0`；Maven `org.apache.sshd:sshd-core` metadata 最新稳定 `2.20.1`（2026-10-15；`<latest>` 标签另为里程碑 `3.0.0-M7`）。
- `https://github.com/JetBrains/jediterm`：License API `LGPL-3.0`（`LICENSE-LGPLv3.txt`）。
- `https://dl.google.com/dl/android/maven2/androidx/biometric/biometric/1.1.0/biometric-1.1.0.pom`：Apache-2.0；`https://developer.android.com/privacy-and-security/keystore` HTTP 200。
- AGENT-XR 来源表中的在线事实（JarVS iTunes Lookup id 6759111444、Multiplex 仓库与 App Store id 6790074057、glas.sh、desklings、moshvr、cccodroid 等 URL 与核验日期）见该报告 §来源表 [1]–[43]，本规格不重复抓取。

> 本文件第 1–16 章共同构成 SpatialTerm 的产品、安全、交互、架构、测试、排期与验收依据。实现阶段如发现 Spatial SDK 6.3.4 / PICO OS 6.3.0 真机行为与本文有出入（重点：jackpal View 嵌入与 IME、蓝牙键盘映射、jsch 算法矩阵、多窗 PTY 变更、后台网络保活、Keystore/生物识别行为），以 Space Pro 真机验证过的能力为准，先回写本文再改代码。
