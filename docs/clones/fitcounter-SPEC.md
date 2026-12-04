# FitCounter 健身计数 — 产品与建造规格（SPEC）

> 版本：v0.1（2026-12-04）。本文件为完整建造规格，章节：摘要、1 产品目标与对标、2 动作计数方案、3 MVP 功能清单、4 屏幕与空间交互、5 多窗口与状态架构、6 仓库结构与技术栈、7 依赖与许可证、8 数据与隐私、9 音频反馈、10 性能预算、11 30 分钟 Soak、12 测试计划（合成运动轨迹 JVM 单测）、13 验收标准、14 里程碑与任务分解、15 风险与健康免责、16 上架物料与商店文案、17 参考来源。
> 状态：实现基线候选。代码实现与本文冲突时，先改本文再改代码。
> 选题依据：`docs/clones/RANKING.md` 第 7 名 `fitcounter`（加权 3.85；D3/G4/F4/E4/X4/L5/P3），评分依据与 MVP 冻结见该文件 §3.7（第 119–126 行）；排期见 §4「第三波：2027 Q1 起，矩阵补全」第 8 项（第 212 行）。
> 目标平台：PICO Space Pro（B3110 / PICO OS 6.3.x / Android 16，SM8850P），PICO Spatial SDK BOM 6.3.4（Kotlin Spatial Compose；Kotlin 2.1.20 / AGP 8.13.2 / Gradle 8.13；minSdk 32、compileSdk/targetSdk 35、仅 arm64-v8a、16 KB 页对齐）。设备与输入基线见 `docs/CONTROLLER_COMPAT_MATRIX.md` 文首与 `docs/CONTROLLERS_AND_TRACKERS.md`。
> **计数信号边界（本规格硬约束）**：动作计数只消费**头部 HMD 与双 6DoF 空间手柄的位姿流**（Spatial SDK `HMDTrackingProvider` / `ControllerTrackingProvider`，位置单位米 + 四元数），**不依赖相机、不读取裸手 26 关节、不把身体/体感追踪器作为 MVP 计数输入**；UI 操作仍走系统眼动 hover + 捏合 / 手柄射线 / 物理键盘的标准输入链，App 不申请眼动/手部追踪运行时权限。PICO Motion Tracker（脚踝/腰部）适配器与动作质量评估列 v1.1 二期，且以真机硬件验收为闸门（`docs/clones/RANKING.md` §3.7）。
> 新建产品仓：`/Users/ln/Developer/Personal/fitcounter-xr`；GitHub `https://github.com/Boulea7/fitcounter-xr`；包名 `io.github.boulea7.fitcounter`；桌面标签：**FitCounter 健身计数**。
> 开源许可：产品代码与原创素材整体 **MIT**（与 pico-space-pro-kit 仓及矩阵健康线产品同口径；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/LICENSE` 首行为「MIT License / Copyright (c) 2026 Boulea7」）；第三方依赖与素材许可见第 7 章。
> 赛程与分发：本项目不占 2026-12-19 中国区第一波冲刺（第一波为 WordSpace / TraceSpace / FocusSpace / Neon Coaster，见 `docs/clones/RANKING.md` §4 第 192–202 行）；建议 2026-12-20 启动、按 RANKING §3.7 的 S–M 估算 2–4 周交付 MVP，目标 **2027-02-01 12:00 PT 全球 Devpost「Build with AI」PICO Space Program 赛区**（官方模拟器 + `pico-cli` 可评审、无需实体头显，见 `docs/CONTESTS_AND_AWARDS.md` 第 16 行），随后上 Vibe Lab / Early Access 长期迭代。
> 干净室纪律：只使用公开商店数据、公开评论归纳、仓内真机文档与 GitHub LICENSE 原文做功能层面分析；不反编译商业 APK，不复制任何对标应用的代码、素材、图标、文案、课程编排或名称；对标产品名仅出现在本规格对比表、来源与门禁词表中，不进入产品源码资源与商店物料。
> 占位符约定：发行主体、联系邮箱、隐私政策网址等只有用户掌握的信息一律写 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`，提交前由用户本人替换；本文件不含真实姓名、手机号、住址、邮箱、IP 地址、设备序列号或令牌。

---

## 摘要

FitCounter 是一款**离线可用、无账号、无数据收集、开源（MIT）的 PICO 空间运动计数与训练记录模块**：用户选择通用动作模板（深蹲、俯卧撑、开合跳、高抬腿/踏步、卷腹、弯举、肩推、侧平举、直拳/摆拳、跳绳、平板计时等 12–16 个），应用以头部与双手柄 6DoF 位姿的周期信号自动计数，管理目标次数/组数/组间休息，给出带置信度的逐次计数与手动修正，按 MET 口径估算卡路里（明确标注为估算），可选接入 BLE 心率带（Bluetooth Heart Rate Service `0x180D` / Heart Rate Measurement `0x2A37`），会话与历史曲线全部保存在本地；W1 主控制台、W2 统计窗、设置 Subwindow 与训练 Stage HUD 构成原生多窗/多表面体验，计数音与 HyperSense 短触觉逐次反馈。它对标 PICO 国区评分量最大的健身品类（多合一运动 6111 评、超燃一刻 2588 评、莱美 BODYCOMBAT 1514 评），但这些都是**课程内容游戏而非计数器**；公开差评高度收敛于判定不准/版本回退、闪退卡死与加载死循环、语音不可关、无腿追导致下肢动作无反馈、训练记录与卡路里口径粗糙、自动续费与「方向锁定付费」信任危机（证据见 §1.2）。国际上最接近「计数模块」形态的 YUR World 在 VRDB 仅 3.0/21 条评论（2026-12-04 抓取），证明独立计数器的直接需求尚未被验证。FitCounter 的定位因此是**矩阵的底层计数内核 + 独立可打卡的开源工具**：计数引擎是零 Android 依赖的纯 Kotlin 状态机，以固定种子合成运动轨迹做黄金回归测试，并内置「合成轨迹演示模式」，使 Devpost 模拟器评审与无手柄场景也能完整走通计数闭环。

---

## 1. 产品目标与对标

### 1.1 要解决的问题

1. **健身品类有品类级需求，但「计数/记录」层普遍粗糙**：RANKING §3.7 记录 PICO 中国区健身是评分量最大的品类之一——多合一运动 ¥79.9 共 6111 评（推荐率 86%）、莱美 BODYCOMBAT ¥99.9 共 1514 评（86%）、超燃一刻免费+订阅共 2588 评（91%）；但三者本质是课程/体育内容游戏，计数与数据记录是附属能力。公开评论中大量具体诉求直接指向计数与记录：运动后「0 卡路里、0 训练记录」、要求历史记录与次数/力度/速度分析、卡路里单位口径被质疑、判定 miss 与连击中断（来源：`/tmp/claude-takeover/pico-sweep2/digest-comments.txt` 莱美段第 456、492、500–502 行；该留档为 2026-12-04 调研抓取，`/tmp` 可能被清理，持久结论以 `docs/clones/RANKING.md` §3.7 为准）。
2. **头部课程 App 的信任与稳定性缺口**：2026 年下半年超燃一刻出现大面积「打不开/加载死循环」、自动续费难以取消、把「方向锁定」作为付费点引发安全争议；莱美差评主体是更新后闪退/卡加载、判定回退、震动错位与打击异响、教练语音不可关、长期不支持腿追（RANKING §3.7；评论证据同 `digest-comments.txt` 第 332–356、614–656 行）。FitCounter 不做课程内容，因此不承担内容加载/账号/订阅链路，全部功能离线、秒开、无服务依赖。
3. **「只用 6DoF 位姿做计数」的工程路径在仓内已有真机验证的 API 与测试范式**：`examples/controller-tracker-harness`（包 `dev.spacepro.trackerharness`，已装机，见 `docs/CONTROLLER_COMPAT_MATRIX.md` 第 40 行）已在 Spatial SDK 6.3.4 上接入 `ControllerTrackingProvider.dataFlow`（左右 `ControllerPose.position/rotation`）与 `HMDTrackingProvider.dataFlow`（`hmdPose`），并以同一 Application 单例同时驱动 `DefaultWindowContainer` 面板与 `Stage` 全空间舞台（`examples/controller-tracker-harness/app/src/main/kotlin/dev/spacepro/trackerharness/Main.kt` 第 29–50 行；dataFlow 收集块在 `.../spatial/HarnessController.kt` 第 195–264 行（第 195、250 行两个 `dataFlow.collect`，取 `data.left/right` 与 `data.hmdPose.rotation`），import/`mapControllerPose`/Provider 启动在 `.../spatial/HardwareTelemetryBridge.kt` 第 13–26、261–262、311–312 行）；`examples/tracing-table` 的 `TraceTracking.kt` 已有 HMD 位姿新鲜度超时（300 ms）与纯 Kotlin 几何 JVM 测试范式（`app/src/test/kotlin/dev/spacepro/tracing/TraceGeometryTest.kt`）。
4. **大赛与矩阵要求**：大赛明确「多窗口是基本要求」、须过 30 分钟无崩溃、开源/可二次开发加分（`docs/CONTESTS_AND_AWARDS.md` 第 15、48–50 行）；RANKING 给 FitCounter 的 X=4 依据是运动中常驻多窗计数面板、手柄/头部运动即输入、可与 HoloVoice 语音报数、GazeDrop 导出记录联动，L=5 为全宽松栈（`docs/clones/RANKING.md` §3.7）。它同时是未来自有健身场景与矩阵课程的计数内核，符合「模块化插件接口」的开源加分取向（`docs/CONTESTS_AND_AWARDS.md` 第 119 行）。

### 1.2 对标产品功能与口碑事实（2026-12-04 调研口径）

下表只归纳公开商店数据、功能形态与评论主题，不复制任何对方资产；价格/评分/版本取自 2026-12-04 商店接口抓取留档 `/tmp/claude-takeover/pico-sweep2/summary.json` 与 `digest-features.txt`/`digest-comments.txt`，定量结论与 `docs/clones/RANKING.md` §3.7 一致。

| 对标（仅功能对比） | 价格 / 体量 / 版本（2026-12-04） | 公开差评与诉求主题（归纳，不披露昵称） | FitCounter 的硬性功能对策 |
| --- | --- | --- | --- |
| 多合一运动 VR（13 项体育集锦） | 买断 ¥79.9；6111 评；v1.9.5；包体约 1.13 GB（`summary.json` key `sport_allinone`；RANKING §3.7） | 更新后打不开/闪退（2026-12-01 仍有）；羽毛球出界误判、「明明碰到球显示没碰到」；力度—位移映射差；台球 bug；拳击对战后系统边界/方向被改需重启（`digest-comments.txt` 第 803–846 行） | 不做体育物理与命中判定；只对通用动作的周期轨迹计数；计数引擎纯 Kotlin 且有合成轨迹黄金测试；每次计数可人工 ±1 修正；不修改系统边界/方向 |
| 莱美搏击 BODYCOMBAT（课程+击打判定） | 买断 ¥99.9；1514 评、推荐率 86%（RANKING §3.7）；v1.10.57；包体约 5.4 GB（`summary.json` key `fit_bodycombat`） | 长期「负载转圈/打不开/提示更新但商店无更新」；更新后判定回退、打中显示 miss、断连击；震动错位/乱震、打击异响；教练语音无法关闭；无腿追，膝击识别差且「不抬膝也得分」；完成课程却 0 记录/0 卡路里、20 分钟 230 卡口径被质疑；打拳打到头盔、最小空间撞墙受伤（`digest-comments.txt` 第 332–524 行） | 全离线无加载链路；计数带幅度/时长/信噪比置信度与低置信标记；音/触觉/语音全部可关且默认克制；§2.4 明确下肢动作不可识别边界；卡路里公式与 MET 口径在界面与本规格公开；训练前安全空间提示 |
| 超燃一刻（课程订阅） | 免费 + 订阅；2588 评、推荐率 91%（RANKING §3.7）；v2.1.0.0；包体约 1.67 GB（`summary.json` key `fit_chaoran`） | 2026 年 7–11 月大面积打不开/网络失败/课程加载 0%；自动续费取消入口难找；「方向锁定」需会员，多条评论指其迫使用户原地旋转、接近障碍物（安全争议）；闪退/数据提取失败；排行榜被质疑「摇晃手柄就能高分」；卡路里算法夸张（`digest-comments.txt` 第 614–779 行） | 无账号、无订阅、无网络权限；朝向零点校准与安全提示免费且默认开启；计数只认完整周期（幅度+时长+滞回），单帧摇晃不计数；无排行榜、无社交造假面 |
| 莱美舞蹈（舞蹈跟练） | 买断 ¥99.9；87 评；v1.5.0；包体约 12.4 GB；商店描述称支持 PICO 动作传感器（`digest-features.txt` 第 46–60 行） | 卡加载/进不去；评分死板——「必须和老师同步同时间、跨度距离一样才能识别」；体感追踪器在应用内无显示、只有手部；无慢动作分步教学（`digest-comments.txt` 第 548–607 行） | 不做与教练同步的评分；只计用户自身次数/时长，阈值按个人校准自适应；不承诺动作标准度；动作模板配原创分步示意图与相位提示 |
| 头号健身王 XR（私教跟练） | 买断 ¥89.9；137 评；v0.6.41；包体约 1.46 GB（`summary.json` key `fit_touhao`） | 闪退、更新后记录丢失；英文语音/部分界面无汉化；教练身高不可调、打不到；组间无休息、动作切换无过渡；拳击无震动；「怎么才知道自己动作做对了」；求 MR、裸手、腿部追踪与中式动作（`digest-comments.txt` 第 264–326 行） | 中英双语即时切换；默认组间休息与 3-2-1 倒计时；每动作有幅度/节奏参数与实时相位；逐次触觉+音反馈；§2.4 如实标注能力边界，不做动作纠错 |
| YUR World（Quest 计数/手表形态） | 免费；VRDB 聚合 3.0 分 / 43 评分 / 21 评论（`https://vrdb.app/game/yur-world/4934438749954674`，2026-12-04 抓取留档 `web/vrdb-yurworld.html`） | 评分体量小、口碑弱；其虚拟手表实时显示深蹲次数与卡路里、手机 App 汇总训练（同页官方描述） | 验证「实时计数手表 + 历史汇总」形态成立；FitCounter 把该形态原生空间化（常驻 HUD + 统计窗），并以 MIT 开源、数据可导出、不绑生态 |
| OpenTracks（Android 开源运动记录，形态/积木参照） | Apache-2.0；GitHub `https://github.com/OpenTracksApp/OpenTracks`；2026-12-04 经 `gh api repos/OpenTracksApp/OpenTracks/license` 核验 `spdx_id=Apache-2.0` | 成熟的运动记录、统计与 BLE 心率传感器接入参考 | 只参考数据模型与 BLE GATT 接入思路，**不复制代码**；我们的计数内核与存储为独立纯 Kotlin 实现 |

**功能等价清单（评委可逐项验证）**：12–16 个通用动作模板与可识别分级、目标次数/组数/组间休息配置、3 秒站姿零点校准与前 2 次自适应阈值、自动计数（周期状态机 + 滞回 + 不应期 + 置信度）、逐次合成音与 HyperSense 触觉、训练 Stage 大计数 HUD + W1 面板 + Augment 胶囊、暂停/继续/结束/组间休息、会话结算与手动 ±1 修正、MET 卡路里估算（体重可设、口径可见）、可选 BLE 心率带实时心率与会话均值/峰值、W2 统计窗（今日/本周/累计、7 日柱状、动作分布、连续天数、会话详情）、本地 JSON 原子存储与 CSV/JSON 导出、中英双语、三通道输入等价、合成轨迹演示模式、全离线与最小权限、30 分钟 soak 证据与 MIT 开源仓。

### 1.3 设计基调与内容边界

- 与 FocusSpace 的「夜间书桌暖灯」、TraceSpace 的「宣纸墨绿」区分：FitCounter 是**训练仪表盘 + 运动能量**语言——深石墨玻璃底（默认深色 `#121417` 系半透明）承载大号计数与环，正文 `#F2F5F7`；计数主色能量橙 `#FF7A1A`（计数环、主 CTA、当前次数）；完成/心率用活力青 `#2DD4BF`；警示/信号丢失用柔红 `#FF5A5F`；组进度用 `#8B93A1` 灰阶。色值在真机对比度走查后冻结进 `FitTokens`，提供「实底高对比面板」开关；文字对比 ≥ 4.5:1。
- 少按钮、强反馈：训练 HUD 一屏只有「动作名 + 大号次数 + 组 x/y + 相位提示」；配置收进模板卡与分段/滑块。所有用户可见文案走双语键表；图标用自绘 VectorDrawable/Canvas（计数环、波形、手柄轨迹、心率）或 PICO 6.3.4 内置 `PicoIcons`，不用 emoji 当图标，不使用任何第三方游戏/影视 IP 的名称、角色或美术。
- **内容合规与品牌边界**：内置动作全部是通用健身动作的中性名称与参数（深蹲、俯卧撑、开合跳等），不内置、不暗示任何商业课程体系（如莱美、帕梅拉等品牌课程名与编排）；对标产品名只存在于本规格与开发期门禁词表。产品定位是「计数/记录工具」，不是健身课程、不是医疗设备；健康免责声明见 §15.1，并在首次启动与商店简介中呈现。
- 反馈克制遵循仓内触觉红线（`docs/CONTROLLERS_AND_TRACKERS.md` 第四节）：视线扫过控件零震动、零音效；仅在计数提交、组完成、阶段切换、错误时给单次短脉冲；设置提供触觉/音效总开关。

---

## 2. 动作计数方案（只用头部与手柄 6DoF 数据）

### 2.1 信号源、坐标系与硬边界

**唯一计数输入是 6DoF 位姿流**，由 PICO Spatial SDK 6.3.4 TrackingPack 提供（API 形态已在仓内示例核验）：

| 信号 | SDK 入口（仓内核验位置） | 数据字段 | 在计数中的角色 |
| --- | --- | --- | --- |
| 头部 6DoF | `com.pico.spatial.tracking.hmd.HMDTrackingProvider`，`start()` 后 `dataFlow.collect { data -> data.hmdPose ... }` | `hmdPose.position`（`com.pico.spatial.core.math.Vector3`，米）、`hmdPose.rotation`（`Quat`） | 高度通道（深蹲/俯卧撑/卷腹/开合跳的躯干升降）、朝向俯仰/偏航（卷腹、硬拉类、朝向零点） |
| 左手柄 6DoF | `com.pico.spatial.tracking.controller.ControllerTrackingProvider`，`dataFlow` 发射含 `left: ControllerPose?` / `right: ControllerPose?` 的数据 | `ControllerPose.position`（米）、`ControllerPose.rotation` | 上肢动作主通道（弯举/推举/侧平举/拳）、双侧开合、摆动节律 |
| 右手柄 6DoF | 同上 `data.right` | 同上；`null` 表示休眠/未连接 | 同上；单侧动作可选主手 |
| 按键/扳机（仅 UI 与手动修正） | `ControllerTrackingProvider.ControllerActionListener` → `ControllerActionData.left/right`（`triggerValue`、`aButtonPressed`、`yButtonPressed` 等） | 按键快照 | 训练中暂停/修正/返回的等价输入；**不参与动作计数** |

核验来源：`examples/controller-tracker-harness/app/src/main/kotlin/dev/spacepro/trackerharness/spatial/HardwareTelemetryBridge.kt` 第 13–26 行（import）、第 261–262 行（`mapControllerPose` 取 `pose.position/rotation`）、第 311–312 行（两个 Provider 的 `runCatching { ...().also { it.start() } }`）；`ctrl.dataFlow.collect` 取 `data.left/right` 与 `hmd.dataFlow` 取 `data.hmdPose.rotation` 的收集块实际在同例 `spatial/HarnessController.kt` 第 195–264 行（两个 `dataFlow.collect` 分别在第 195、250 行）；依赖坐标 `com.pico.spatial.tracking:tracking`（BOM 6.3.4）见同例 `app/build.gradle.kts` 第 47–54 行与 `gradle/libs.versions.toml` 第 18–25 行。

坐标系与采样约定（实现时以真机 `input-probe`/harness 实测回写）：

1. 位姿为 SDK 世界坐标，长度单位米；仓内几何示例以 Y 为高度轴（`examples/tracing-table` 的 `TraceGeometryTest.tenCentimeterSquareOnATableFacesUpward` 中桌面点 `y=0.7`、法向 `+Y`），本规格按 **Y 向上**使用高度通道；轴向/ handedness 在 Day1 spike 用 harness ControllersPanel 数值核对并回写本文（**待核**）。
2. Provider 回调实际频率未在仓内文档给出数值；harness 用相邻回调时间差计算 `sampleRateHz` 显示（`HarnessController.kt` 第 197–208 行），其合成预览轨迹标注 90 Hz（同文件第 873、891 行）。FitCounter 内部统一重采样到 **60 Hz 固定时钟**（算法对 30–120 Hz 输入自适应），原始样本带单调时间戳保留用于置信度与调试导出。
3. 朝向相对化：涉及「向前出拳」等方向通道时，用校准得到的头部 yaw 零点把控制器世界坐标变换到**头相对坐标系**（前/侧/上），避免用户站位朝向与世界轴不一致；校准在训练开始 3 秒静止期完成。
4. **明确不进入计数管线的信号**：相机/VST 帧、`HandTrackingProvider` 26 关节（依赖相机且需 `com.picovr.permission.HAND_TRACKING` 危险权限，见 harness Manifest 第 6 行）、`BodyTrackingProvider`/`MotionTrackingProvider`（二期适配器）、Android `SensorManager`（MVP 不接入；6DoF 位姿已融合手柄/头显 IMU；若真机位姿率或平滑度不足，再评估把机身/手柄 IMU 作为补充源，接口已预留 `MotionSource`）。
5. 权限与运行形态的待核项：harness 在 Manifest 声明了 `SPATIAL_DATA/HAND_TRACKING/EYE_TRACKING/ETFR` 四个可选感知权限（`examples/controller-tracker-harness/app/src/main/AndroidManifest.xml` 第 5–9 行），但其 Provider 创建全部包 `runCatching`；`docs/CONTROLLERS_AND_TRACKERS.md` §3.1 把 `ControllerTrackingProvider` 的原始位姿读取写在 **Full Space `Stage`** 小节，而 harness 注释称 providers 可「inside Full Space or Shared Space」启动（`HardwareTelemetryBridge.kt` 第 299–300 行）。FitCounter Day1 必须实测：**不声明任何感知权限时，W1 Planar 窗存活 + `Stage` 打开两种拓扑下 `dataFlow` 是否持续出数、频率与丢样率**，结论回写 §4.1 与本节；若 SDK 要求 `SPATIAL_DATA`，按最小必要原则声明并在 `PRIVACY.md` 说明（该权限语义以 PICO 官方文档为准，**待核**）。

### 2.2 采样与预处理管线（纯 Kotlin，JVM 可测）

```
MotionSource（接口）
  ├─ SpatialPoseMotionSource  收集 HMD/Controller dataFlow → MotionSample(tNs, hmd, left, right)
  ├─ SyntheticMotionSource     按 TrajectorySpec 生成确定性合成轨迹（演示模式 + 测试夹具）
  └─ (v1.1) MotionTrackerMotionSource / SensorMotionSource
        │  原始样本（可变频率、可能 null/丢样）
        ▼
MotionResampler        重采样到 60 Hz；位置线性插值、四元数 slerp（MVP 仅位置+欧拉俯仰）；
                       丢样 ≤100 ms 插值，>100 ms 标记 gap，>2 s 发 SignalLost
        ▼
SignalFilter           中值去尖峰（窗口 3）+ One-Euro/指数平滑（alpha 由模板灵敏度档决定）；
                       中心差分求速度、二阶差分求加速度（仅用于强度代理与相位）
        ▼
ChannelSelector        按 ExerciseTemplate.channels 选 hmdY / hmdPitch / handY(L/R) /
                       handForward（头相对）/ handLateral / bilateralSpread，并做基线去趋势
        ▼
RepDetector（每模板一个配置实例）  自适应阈值 + 滞回状态机 + 不应期 + 幅度/时长/信噪比置信度
        ▼
RepEvent(repIndex, side, startedAtNs, completedAtNs, amplitudeM, peakSpeed, confidence, flags)
        ▼
SessionEngine（组数/次数/休息状态机）→ FitController StateFlow → HUD/音/触觉/存储
```

关键算法约定（常量为 v0.1 设计起点，全部进 `RepThresholds` 数据类并由合成测试锁定、真机标定后冻结）：

- **基线与阈值自适应**：校准期采集静止位姿估计各通道 resting baseline 与噪声 σ；训练前 2 次完整动作用于学习个体幅度 `A`；触发阈值 `on = baseline + 0.45·A`（进入极端位）、释放阈值 `off = baseline + 0.18·A`（回到起始位），滞回带防止阈值附近抖动重复计数；灵敏度三档（宽松 0.35/标准 0.45/严格 0.55 的触发比例）。
- **完整周期才计一次**：状态机 `REST → MOVING_TO_EXTREME（过 on）→ AT_EXTREME → RETURNING（过 off）→ REP_COMPLETE`；一次 rep 必须同时满足：幅度 ≥ 模板最小幅度地板（头通道默认 0.05 m、手通道默认 0.08 m，**待真机标定**）、周期时长在模板 `cadenceMs` 区间（如深蹲 700–4000 ms、快拳 220–1200 ms、跳绳 250–700 ms）、有效样本占比 ≥ 80%。计数在周期完成时发出（HUD 可在过极端位时先显示相位「下」），从根上避免峰值双计。
- **不应期与去尖峰**：两次完成计数最小间隔取模板 cadence 下限的 0.8；单样本跳变（中值滤波后偏离 > 3σ）丢弃；通道 `null`（手柄丢追踪）期间冻结检测并提示「信号丢失」，连续 > 2 s 自动暂停会话并保留已计次数。
- **双侧动作**：`both`（双手同步，如推举）取两通道融合（均值幅度、要求两侧都过阈值）；`alternating`（如交替弯举、左右直拳）分别跑左右检测器，按完成顺序记 `side=L/R`，并要求两侧周期交错；`single` 只取主手。
- **置信度**：`confidence = f(幅度比, 周期合理度, 信号 SNR, 丢样率)`，0–1；< 0.6 的 rep 照常计数但打 `uncertain` 标记，结算页列出并允许一键修正；手动修正产生 `correction` 事件并写入会话，统计以修正后为准、原始检测数保留。
- **强度代理不等于物理量**：峰值线速度（m/s）可作为「挥得快/慢」的中性参考显示（如拳速档），但不换算成打击力/卡路里精确值；卡路里只走 MET 时间公式（§8.3）。

### 2.3 动作可识别性矩阵（本规格的核心结论）

分级定义：**A 可自动计数**＝信号通道与动作周期强相关、算法可用合成轨迹做黄金测试、真机预期达标（准确率目标见 §12.4）；**B 有条件计数**＝可计次数但受姿态/场景/佩戴影响，需真机标定或用户配合，质量不评估；**C 不可识别（MVP 不做）**＝仅凭头部+手柄 6DoF 没有足够信号，或需要相机/全身追踪/力传感。下表的物理判断是工程分析；所有幅度/周期常量与真机准确率均为**待核**项，标定结果回写本表。

| 动作模板（通用名） | 主信号通道 | 计数方式 | 分级 | 能给出 / 不能给出 | 依据与待核 |
| --- | --- | --- | :-: | --- | --- |
| 深蹲 / 坐站（squat） | HMD `y` 高度周期 | 头部随躯干下降-回升的完整周期 | **A** | 次数、节奏、头部起伏幅度；不能给膝角/深蹲深度角度/左右腿差异 | 头部高度随躯干升降是 6DoF 直接量；对标差评中「下蹲动作」需求高频（`digest-comments.txt` 第 400–402、523 行）；实际头部位移幅度（约 20–50 cm）与佩戴松紧影响**待真机标定** |
| 开合跳（jumping jack） | HMD `y` 弹跳 + 双手柄 `y/侧向外展` 融合 | 全身周期 + 双侧外展同步 | **A** | 次数、节律；不能给开合幅度标准度 | 双通道冗余提高可靠性；跳离地面的垂直幅度较小且受头显佩戴影响，阈值**待标定** |
| 高抬腿 / 原地踏步（march） | HMD `y` 节律 + 手柄自然摆动 | 头部/手部周期计数 | **A（次数）/ B（抬腿质量）** | 次数、时长、节律；**不能**测抬腿高度或左右腿交替正确性 | 无腿追时下肢不可见（莱美评论「VR 无法追踪下肢，踢腿只能靠虚拟道具模拟」`digest-comments.txt` 第 452 行）；官方 Motion Tracker 迈步识别 >98–99% 是二期对照（`docs/CONTROLLERS_AND_TRACKERS.md` §1.2） |
| 俯卧撑（push-up） | HMD `y` 周期（俯撑姿态头部随身体上下） | 高度周期 | **B** | 次数；不能给肘角/身体直线 | 需用户在地面/瑜伽垫、头显相机在俯姿下仍稳定追踪环境；躺/俯姿态 6DoF 视觉追踪稳定性**待真机验证**；评论中有「排除俯卧撑选项/现实空间没条件」诉求（`digest-comments.txt` 第 315 行） |
| 卷腹 / 仰卧起坐（crunch/sit-up） | HMD 位置 + 俯仰角周期 | 头部抬起/回落（位置+四元数） | **B** | 次数、节奏；不能给腹肌发力/动作标准 | 仰卧时头显相机朝向天花板，追踪是否稳定**待真机验证**；头号健身王评论提到「做卷腹看不到自己的脚」（第 326 行） |
| 二头弯举（bicep curl） | 主手/双手柄 `y`（腰→肩）周期 | 手通道完整周期，支持同步/交替 | **A** | 次数、左右侧、节奏、峰值速度档；不能给负重/肘角 | 手柄即手持物，位移幅度大（约 0.25–0.45 m）信号强；持真实哑铃时手柄可能无法握持——MVP 假设手持手柄（或手柄绑带固定），**待真机确认握持方式** |
| 肩推 / 推举（overhead press） | 双手柄 `y`（肩→头顶上方） | 双侧同步周期 | **A** | 次数、节奏；不能给负重 | 幅度大、信号强；注意头顶上方动作不要碰到头显（对标有「出拳打到 VR 眼镜界面上飘」事故，`digest-comments.txt` 第 518 行），HUD 与安全提示需提醒 |
| 侧平举（lateral raise） | 手柄 `侧向外展 + y` | 双侧周期 | **A** | 次数；不能给肩角 | 横向通道需头相对坐标变换（§2.2）；幅度阈值待标定 |
| 直拳 / 摆拳 / 勾拳（punch） | 手柄头相对 `forward z` 位移与峰值速度 | 单次挥击周期（快周期、短不应期），分左右 | **A（拳数）/ B（力度评分）** | 拳数、左右分布、挥速代理档、连击节奏；**不能**判定命中靶心/真实打击力 | 仓内 harness 已验证手柄位姿流与 0.45/0.75 扳机滞回范式（`docs/CONTROLLERS_COMPAT_MATRIX.md` 第 40 行；`examples/controller-tracker-harness`）；对标判定差评（miss/误判/力度评分离谱，`digest-comments.txt` 第 408–409、454、475 行）正是我们只做「自己的挥击计数」不做命中评分的原因 |
| 无绳跳绳 / 模拟跳绳 | HMD `y` + 手柄小幅度高频周期 | 高频周期（cadence 250–700 ms） | **B** | 次数、节奏；不能给摇绳轨迹 | 幅度小、频率高，对重采样/滤波要求高；合成轨迹需覆盖 2–4 Hz；真机信号**待标定** |
| 弓步蹲（lunge） | HMD `y` 周期 | 同深蹲检测器 | **B** | 总次数；不能区分左右腿/膝位置 | 与深蹲同信号通道，左右交替不可分辨 |
| 硬拉 / 俯身划船（deadlift/row） | HMD 高度 + 俯仰角 | 起立/俯身周期 | **B** | 次数、俯仰幅度参考；不能给脊柱角度/发力 | HMD 俯仰近似躯干姿态但不等于髋/脊柱角；需真机标定 |
| 波比跳（burpee）等复合动作 | HMD + 手柄大周期 | 整体周期计数 | **B（仅总数）** | 总次数；不能切分下蹲/撑地/跳跃阶段 | 多阶段复合轨迹，阶段切分在 6DoF 端点信号下不可靠；MVP 用单一周期模板，不做阶段评分 |
| 臀桥（glute bridge） | HMD/手柄信号弱（仰卧头部基本不动） | 不自动计数，提供手动计数/计时 | **C→手动** | 仅手动次数/计时 | 头部与手柄均无强周期；若用户把双手柄放髋部可尝试手柄高度通道，列为实验模板（**待核**） |
| 平板支撑（plank） | 无周期；HMD 位姿方差可作稳定性参考 | **计时模式**（保持时长），不计 rep | **A（计时）** | 保持时长、可选抖动方差参考 | 静态动作本就不该按次计数；会话引擎支持 `hold` 类型模板 |
| 拉伸 / 热身 / 休息 | — | 计时器 + 可选呼吸环（v1.1 复用 FocusSpace/云息呼吸内核） | **A（计时）** | 时长 | 不涉及计数 |
| 膝击 / 踢腿 / 任何下肢动作质量 | 无下肢信号 | MVP 不识别 | **C** | — | 需 PICO Motion Tracker 脚踝/腰部（200 Hz、24 关节、官方迈步识别 >98–99%，`docs/CONTROLLERS_AND_TRACKERS.md` §1.2）或 OpenXR body tracking；RANKING §3.7 明确列二期且需真机硬件闸门 |
| 关节角度/动作纠错（肘角、膝角、腰背平直、发力顺序） | 仅端点 6DoF | 不做 | **C** | — | 需全身关节或相机姿态；评论中「怎么才知道动作做对了」（`digest-comments.txt` 第 279 行）是真实需求，但超出本信号边界，列入 v1.1+ 硬件/视觉评估 |
| 真实击打力度 / 命中 / 接触 | 位姿速度为代理 | 不做评分 | **C（精确量）** | 仅峰值速度档参考 | 无力传感/碰撞；避免重蹈莱美「AI 评分过于离谱」差评（第 391 行） |
| 裸手手势计数（捏合、手指动作） | 需 HandTracking（相机） | 不做 | **C（本规格边界外）** | — | 任务硬约束不依赖相机；系统捏合仅用于 UI |
| 有氧器械（跑步机/单车/椭圆机）数据 | 需 BLE FTMS（`0x1826`）或器械接口 | 不做（v1.1 评估） | **C** | — | RANKING §3.7 只锁定 BLE HR `0x180D`；FTMS 兼容性**待核** |

**模板库 v1 范围（16 个）**：A 级 8 个（深蹲、开合跳、高抬腿、二头弯举、肩推、侧平举、直拳、平板计时）、B 级 6 个（俯卧撑、卷腹、交替踏步、跳绳、弓步蹲、波比跳总数）、手动/计时 2 个（臀桥手动、拉伸计时）。每个模板在 `ExerciseTemplate` 中带 `tier` 字段，UI 模板卡显示「自动计数 / 需配合标定 / 手动」标识，不把 B/C 级包装成同等可靠。

### 2.4 校准、个人化与无手柄降级

1. **首次引导校准（约 10 秒）**：W1 选模板后进入校准卡——① 朝向校准：用户面向训练方向自然站立，捏合「设定前方」，记录 HMD yaw 零点；② 基线校准：保持起始姿势 3 秒，采集 HMD/手柄静止基线与噪声；③ 试做 2 次：系统学习幅度并给出「信号良好/幅度偏小/请确认手柄已唤醒」反馈。校准结果按模板 + 左右手持久化到 `FitSettings`。
2. **灵敏度三档 + 自适应**：设置提供宽松/标准/严格（阈值比例 0.35/0.45/0.55）；自适应学习只在标准档默认开启，用户可锁定阈值。所有阈值常量集中在 `RepThresholds`，禁止散落在 UI。
3. **手柄不是前提（遵循 `docs/CONTROLLERS_AND_TRACKERS.md` §1「绝对不可假设所有 Space Pro 用户开机都握着手柄」）**：
   - 应用任何时候可启动、可配置、可看统计；UI 全流程经眼手/键盘等价完成（第 4 章）。
   - 计数模式分三档自动选择：`DUAL_CONTROLLER`（双手柄流可用，全部 A 级上肢+全身模板）、`HMD_ONLY`（无手柄或手柄休眠 >3 s，仅头部通道模板：深蹲、开合跳、踏步、俯卧撑/卷腹（B）、平板计时；上肢模板在模板卡置灰并说明「需要手柄」）、`MANUAL`（所有模板可用手动 +/− 与语音? 不，手动按钮/快捷键计数）。
   - 手柄休眠/断连检测：`dataFlow` 中某侧 `null` 或回调超时；单侧丢失时 `alternating` 模板暂停该侧并提示，双侧丢失切 `HMD_ONLY` 或暂停训练；重连后自动恢复，不中断会话。
4. **安全空间与朝向**：开始训练前显示安全提示卡（「请确保周围至少 2 m × 2 m 无障碍物，远离桌椅与窗户；如有头晕、胸痛、关节疼痛请立即停止」），并读取/提示系统 Guardian 边界状态（系统边界 API 的具体接入方式**待核**；MVP 不直接读 Guardian，只做文案与 Stage 安全色边框）。不做任何「旋转方向锁定付费」——朝向零点与固定前方默认免费（直接回应超燃「方向锁定付费」差评，`digest-comments.txt` 第 632 行）。

### 2.5 二期信号扩展（不在 MVP，预留接口）

- **Motion Tracker 适配器**：`MotionSource` 的 `MotionTrackerMotionSource` 消费 `MotionTrackingProvider`/`BodyTrackingProvider`（仓内 harness `HardwareTelemetryBridge` 第 20–26、329–350 行已有启动与监听范式，示例为 MIT 可 vendoring），解锁膝击/踢腿/深蹲深度/迈步质量；前置闸门：用户持有追踪器、完成 5 秒校准、在 B3110 上按 `docs/CONTROLLER_COMPAT_MATRIX.md` §5.7 清单完成漂移/准确率实测，结论回填矩阵后才开放对应模板。
- **BLE 心率**：MVP 已含（§3 第 13 项），但只做心率显示与统计，不做训练强度闭环。
- **动作质量评估**：在全身追踪或相机姿态（需另行合规评估权限与隐私）就绪后，做幅度/节奏/对称性的中性反馈，仍不做医疗级评判。
- **SensorManager 补充源**：若真机 6DoF 流率不足，评估 `SensorManager` 加速度/陀螺作为周期检测补充（RANKING §3.7 提及该路线；OpenTracks Apache-2.0 仅作参考）。

---

## 3. MVP 功能清单（v1.0，18 项）

> 每项编号即实现任务与测试追踪号，每项给一句验收标准；范围冻结到 v1.0 提交（建议 2027-01 中旬候选 Build）。3.2 节为明确不做，参赛/发布版本不得留半成品入口。

### 3.1 必须交付

1. **新仓与工程基线**：新建 `fitcounter-xr`（MIT LICENSE、README、`vibelab.yaml`、`tools/vibelab_check.py` 从 cloudbreath-xr 复制），包名 `io.github.boulea7.fitcounter`，Kotlin 2.1.20 + AGP 8.13.2 + Gradle 8.13，本地 JDK 21 / 云构建 JDK 17，compileSdk/targetSdk 35、minSdk 32、仅 `arm64-v8a`、16 KB 页对齐、R1001 三层图标；依赖含 `com.pico.spatial:bom:6.3.4` 的 core/foundation/ui.platform/ui.foundation/ui.design/ui.sense/**ui.tracking**（坐标核验见 §2.1）；验收：`./gradlew testDebugUnitTest assembleDebug assembleRelease` 全绿，`python3 -I tools/vibelab_check.py` 无 FAIL，Space Pro 可安装/启动/退出/恢复，冷启动到 W1 可交互 ≤ 3 s。
2. **应用级单一控制器**：`FitApplication` 持有进程级 `FitController`（`StateFlow<FitState>`），统一管理运动采样、计数引擎、会话状态机、心率源、音频触觉、统计仓库与设置；W1、W2、设置 Subwindow、Augment 胶囊、训练 Stage HUD 全部收集同一实例、只发 intent；验收：任一表面操作后其余表面同次重组更新，代码中不存在第二个持有计数/会话状态的 Composable 或单例。
3. **运动采样适配层**：定义零 Android 依赖的 `MotionSample`/`PoseSample`/`MotionSource` 接口与 `SpatialPoseMotionSource`（收集两个 Provider flow，映射 SDK `Vector3/Quat` 到自有值类型，照 harness `PicoSdkMappers` 写法独立实现）、`SyntheticMotionSource`（按 `TrajectorySpec` 发射确定性样本，供演示与测试）；采样→重采样→滤波管线为纯 Kotlin；验收：`MotionPipelineTest` 用合成流验证 60 Hz 重采样、丢样插值/gap 标记、null 通道处理；`SpatialPoseMotionSource` 在真机 spike 中出数（§2.1 待核项闭环）。
4. **动作模板库**：§2.3 的 16 个模板以 Kotlin 注册表 `ExerciseTemplates` 内置（id 稳定如 `squat`/`pushup`/`jumping_jack`/`march`/`crunch`/`bicep_curl`/`overhead_press`/`lateral_raise`/`punch`/`jump_rope`/`lunge`/`deadlift_row`/`burpee`/`glute_bridge_manual`/`plank_hold`/`stretch_timer`），每模板含中英名、分类、分级 A/B/C-manual、通道选择、`RepThresholds` 默认值、cadence 区间、最小幅度、双侧模式、MET 区间、安全提示键；验收：`ExerciseTemplateRegistryTest` 锁定 id 唯一、阈值合法（0<触发比<释放比<1 等）、每个模板有完整 zh/en 键与非空安全提示；模板卡分级标识与矩阵一致。
5. **通用周期计数引擎**：`RepDetector` 状态机 + 自适应阈值 + 滞回 + 不应期 + 置信度（§2.2），与 Android 完全解耦、时钟注入；验收：`RepDetectorTest` 对每类 A 级模板的合成黄金轨迹（10/20 次、标准幅度）计数精确等于预期；半幅、超快/超慢、单尖峰、丢样、双峰值、噪声轨迹不误计（详见 §12.1）。
6. **训练会话状态机**：`SessionEngine` 管理 `READY → CALIBRATING → RUNNING ⇄ PAUSED → SET_REST → COMPLETED`；配置目标次数（分段 8/12/15/20 + 自定义 1–100）、组数（1–10）、组间休息（15/30/45/60 s + 自定义 5–300）；每组完成自动进入休息倒计时，休息结束自动开始下一组；支持开始/暂停/继续/结束/跳过休息；训练中改配置不影响当前会话；验收：`SessionEngineTest` 假时钟覆盖全组次流转、暂停冻结、休息跳过、提前结束按实际组数落账、自定义值 clamp。
7. **实时计数呈现（Stage HUD + W1 + Augment）**：训练 Stage 内原创 Canvas/Compose HUD——超大当前组次数（`第 n/目标`）、组进度环、动作名、相位提示（「下 / 起」）、当前侧（L/R）、信号状态与心率；W1 训练态同步大计数与波形迷你图；Augment 胶囊显示 `动作 · 组 x/y · 次 n · ♥HR`（心率无设备时不显示）；计数数字是引擎 `RepEvent` 的纯函数；验收：合成演示模式下从开始到完成一组，HUD/W1/胶囊三处计数同次一致；真机走查 Stage 内文字在 1.5–2 m 可读、不遮挡安全视野。
8. **校准与灵敏度**：朝向零点 + 3 秒基线 + 2 次试做学习（§2.4）；三档灵敏度与自适应开关持久化；校准失败（信号弱/手柄未连）给出可执行提示并允许改用手动模式；验收：`CalibrationTest` 用合成基线+学习轨迹验证阈值收敛到预期幅度；真机每模板首次校准流程 ≤ 15 s。
9. **手动修正与异常兜底**：训练中与结算页提供 `+1/−1`（按钮、手柄键映射、键盘 `+/-`），每次修正写 `CorrectionEvent`（原因默认「手动修正」）；信号丢失 > 2 s 自动暂停并提示；音频/触觉失败静默降级不崩；验收：`CorrectionTest` 验证修正后会话计数与统计口径；仪器/手工验证 SoundPool 初始化失败、Provider 抛异常时应用不崩溃。
10. **卡路里与训练统计纯函数**：`CalorieMath` 用 ACSM 常用换算 `kcal = MET × 3.5 × 体重kg × 分钟 / 200`（MET 取值按模板给区间中值，如深蹲 5.0、俯卧撑 3.8–8.0 取档、拳击 7.8、平板 3.3；MET 真值来源《Compendium of Physical Activities》`https://pacompendium.com/`，2026-12-04 站点可达）；体重在设置中输入（30–200 kg，默认 65，仅本地）；界面与结算页标注「估算值，因个人差异较大」；验收：`CalorieMathTest` 锁定已知值（体重 70 kg、MET 6、30 min → 220.5 kcal）与 clamp/缺省；不展示「精准消耗」类医疗化表述（直接回应莱美 230 卡单位质疑，`digest-comments.txt` 第 492 行）。
11. **BLE 心率可选接入**：`HrClient` 用 Android 平台 `android.bluetooth`（无第三方库）实现扫描/连接/订阅 Heart Rate Service `0x180D`、解析 Heart Rate Measurement `0x2A37`（UUID 经 Nordic Semiconductor `bluetooth-numbers-database` 核验：service `180D` name「Heart Rate」、characteristic `2A37` name「Heart Rate Measurement」，来源 `gss`；官方规范页 `https://www.bluetooth.com/specifications/specs/heart-rate-service-1-0/` 2026-12-04 返回 200）；解析器覆盖 8/16 位心率标志位、接触检测、RR 间隔；运行时申请 `BLUETOOTH_SCAN`（`neverForLocation`）与 `BLUETOOTH_CONNECT`（minSdk 32 无需旧版位置权限）；无设备/拒绝/不支持时功能隐藏且不影响计数；会话存 `hrAvg/hrMax/hrSamples`（降采样）；验收：`HrMeasurementParserTest` 用合成 GATT 字节覆盖两种标志位与异常长度；真机用至少 1 条标准心率带验证连接、订阅、数值跳动与断开重连（**设备兼容性待真机/用户硬件**）。
12. **历史统计第二窗口 W2 `fit_stats`**：独立 `WindowContainer(id="fit_stats")`（默认 760×860 dp）：四个大数字（今日次数、今日训练分钟、连续打卡天数、本周估算 kcal）、近 7 天次数柱状图（自绘 Canvas，柱顶数值、不仅靠颜色）、动作分布（按模板的次数占比条 + 图例）、当月打卡月历、最近 20 条会话列表（动作、组数、次数、时长、kcal、HR）；验收：完成一个合成/真实会话后 W2 数字、柱图、分布、月历、列表同次刷新；`FitStatsTest` 覆盖聚合/streak/跨月/空库。
13. **本地存储与导出**：设置走 `SharedPreferences("fitcounter_settings")`；业务数据走 `filesDir/fitcounter/fit-log.json`（schemaVersion=1，原子写 tmp+fsync+rename+`.bak`，主备皆坏隔离 `.corrupt-*` 空库启动）；提供「导出 CSV」（SAF `ACTION_CREATE_DOCUMENT`，用户选位置，字段含日期/动作/组/次/时长/kcal/HR）与「导出 JSON」；不申请存储权限；验收：`FitLogStoreTest`/`CsvExportTest` 覆盖往返、损坏恢复、CSV 表头与转义；`am force-stop` 后记录不丢。
14. **音频反馈**：见第 9 章；仓内 `tools/gen_cues.py`（Python 标准库、固定种子）离线合成计数音/组完成/休息倒计时/完成/信号提示 WAV（每个 < 60 KB），`SoundPool` 低延迟播放；计数音音调随组内次数上行；设置含音效开关与音量；音频失败降级为触觉+视觉。
15. **触觉反馈**：复制矩阵自有 `SpatialHapticFeedback`/`ZeroHoverBuzzHapticConfiguration`（MIT，源自 cloudbreath-xr / harness 同款），计数脉冲 150–180 Hz / 12–20 ms / 振幅 0.35–0.5（频段依据 `docs/CONTROLLERS_AND_TRACKERS.md` §4.2 推荐表），组完成双脉冲、阶段切换一次确认脉冲；零悬停震动；设置可关；Y/B 键经 `OnBackInvokedCallback` 拦截不误退（`docs/CONTROLLER_COMPAT_MATRIX.md` 第 313 行坑 6）。
16. **多窗口与生命周期**：W1 `FitDesk`（Manifest `MainPlanarWindow`，`Form.Planar`，默认 1180×760 dp）+ W2 `fit_stats` 固定 id 单例 + 右侧设置 `Subwindow`（360 dp）+ 底部 Augment 胶囊 + 训练 `Stage(id="fit_session_stage", immersion=Immersion(0,0,100))`（拓扑照 harness `Main.kt` 已验证模式）；W2 经 `LocalSpatialNavigator.openWindowContainer/closeWindowContainer` 幂等开关；Activity `configChanges` 全配置不重建、`launchMode=singleTask`、`enableOnBackInvokedCallback=true`；`Application.onStop` 强制落盘；验收：W1/W2 同屏可见可操作；W2 开关 30 次后 `dumpsys window`/`dumpsys activity activities` 窗口与 Activity 数恒定；Stage 反复进出 10 次 Provider 不泄漏（`LiveTrackingHandles.release()` 模式）。
17. **中英双语与无障碍**：`FitStrings` 双语数据类 + `FitI18n` StateFlow 即时切换不重建；`I18nCompletenessTest` 锁定 zh/en 键集合一致并扫描 main 源码无遗漏中文字面量；所有可点元素 ≥ 60 dp、间距 ≥ 16 dp、破坏性操作间距 ≥ 24 dp；设置含实底高对比、大字号两档、减少动效、触觉开关、音效开关音量、心率开关；全部控件有 `contentDescription`/`semantics`；验收：`node tools/spatial-lint/cli.mjs --strict` 0 error；zh/en × 字号/实底截图无截断；对比审查 ≥ 4.5:1。
18. **测试、门禁与发布包**：`testDebugUnitTest` 覆盖第 3–6、8、10–13 项全部纯逻辑（§12）；`assembleDebug/assembleRelease/assembleDebugAndroidTest` 全绿；产品仓自带 `scripts/check-ip-gate.sh`（多合一运动/莱美/BODYCOMBAT/超燃一刻/头号健身王/YUR/帕梅拉等对标与第三方 IP 词在 `app/` 与仓根物料 0 命中，`docs/` 白名单）、`scripts/zero-leak-audit.sh`（复制 kit 版）、`scripts/verify-licenses.sh`（依赖扫描无 GPL/LGPL/AGPL）；GitHub Actions JDK 21 跑单测+lint+门禁；按第 11 章完成 Space Pro 30 分钟 soak 与第 16 章物料；MIT LICENSE、README、`PRIVACY.md`（含 `{{发行主体}}`/`{{联系邮箱}}`/`{{隐私政策网址}}` 占位）、`THIRD_PARTY_NOTICES.md`、`ASSET_CREDITS.md` 齐备；提交/安装/adb/push 由用户本人执行，Agent 不运行 adb、不 commit、不 push。

### 3.2 明确不做（v1.1+，MVP 不得留入口）

- 账号、登录、云同步、排行榜、好友/社交、UGC、课程内容与教练视频、音乐曲库（不碰版权曲目）。
- 相机/裸手关节/身体追踪驱动的动作识别与动作质量 AI 纠错；Motion Tracker 模板（二期硬件闸门）。
- 医疗/康复宣称、伤病训练方案、精确卡路里/体脂承诺；Health Connect 写入（PICO OS 6 上可用性**待核**，二期评估）；BLE FTMS 器械、手机伴侣 App。
- 语音报数/鼓励（二期接系统 TTS 或 HoloVoice 端侧 ASR/TTS 联动）、GazeDrop 投递/导出联动（v1.1 约定 `Downloads/GazeDrop` 与分享 Intent 边界）、与其他矩阵 App 的运行时 Intent 跳转。
- Full Space 3D 虚拟教练/场景、MR 透视训练环境（Stage MVP 为深色 HUD；MR 沉浸档待 SDK 能力与真机验证）。
- 中文/英文以外语种、手机/平板 2D 版、桌面小组件、内购/订阅/付费 Pro。

---

## 4. 屏幕与空间交互流程

### 4.1 表面清单

| 表面 | 形态 / id | 默认尺寸 / 位置 | 角色 |
| --- | --- | --- | --- |
| **W1 训练控制台** | 主 Planar `WindowContainer`，Manifest meta `MainPlanarWindow`，`style=1 Form.Planar`，`materialbackground=1` | 1180×760 dp，首开距人约 1.5–2 m、中心略低于平视线 5°–8°（人体工学依据 `docs/CONTROLLERS_AND_TRACKERS.md` §6） | 模板选择、参数、校准、开始/暂停、训练态计数与波形、统计/设置入口、合成演示开关 |
| **W2 统计窗** | 独立 `WindowContainer(id="fit_stats")`，`resizeType=Automatic`，`WindowContainerSize(760.dp, 860.dp)` | Shared Space 可拖至 W1 侧；稳定 id 单例 | 四大数字、7 日柱、动作分布、月历、会话列表 |
| **设置 Subwindow** | 原生 `Subwindow(SubwindowPlacement.Right, 360.dp)` | 贴 W1 右侧 | 语言、灵敏度、体重、心率开关、触觉/音效、无障碍、数据导出/清空、关于/许可/免责 |
| **Augment 状态胶囊** | `window.Augment`（Bottom 锚点） | 视野下方玻璃胶囊 | `动作 · 组 x/y · 次 n · ♥HR` + 信号状态点 |
| **训练 Stage HUD** | `Stage(id="fit_session_stage", immersion=Immersion(0,0,100))`，与 W1 同 Activity 同 `FitController`（拓扑照 `examples/controller-tracker-harness/Main.kt`） | Full Space 全沉浸深色；HUD 元素分布在前方舒适视锥 | 大号计数环/数字、组进度、相位提示、左右侧、心率、信号丢失/安全提示；计数主场景 |

输入总原则（与 FocusSpace SPEC §3.1 同口径，仓内已验证）：PICO design 控件内置空间输入链，注视 hover + 捏合/扳机即 `onClick`，模板代码不需要手写指针手势；视线扫过控件零震动零音效；三条通道（裸手眼手 / 手柄 / 物理键盘）对每个主流程等价；**运动计数本身不经过 UI 输入链，而来自 §2 的位姿流**，因此「用户不握手柄」时 UI 仍完整、计数降级为 HMD-only/手动。

### 4.2 评审 3 分钟主流程（含无硬件路径）

```
启动 W1（深石墨仪表盘；默认选中「深蹲」、12 次 × 3 组、休息 30 s、标准灵敏度）
  → （可选）换模板：注视模板卡捏合（A/B/手动分级标识可见）；改次数/组数/休息滑块
  → （无真机/模拟器评审）打开设置或 W1 底部「合成轨迹演示」开关 → SyntheticMotionSource
       按深蹲黄金轨迹驱动同一 RepDetector，HUD 自动计数，无需手柄/头显追踪
  → 真机路径：捏合「开始训练」→ 校准卡（朝向 → 3 s 基线 → 试做 2 次）→ 进入 Stage HUD
  → 运动：每次完整周期计数 +1，计数音升调 + 短触觉 + 环推进；相位提示「下/起」
  → 12 次完成：组完成双脉冲 + 组完成音 → 30 s 休息倒计时（可跳过）→ 自动下一组
  → 第 3 组完成：完成 jingle + 结算卡（总次数/组数/时长/估算 kcal/HR 均值峰值/低置信次数）
  → 低置信或漏计：结算页 +/− 修正；保存会话 → W2 数字/柱图/分布/月历同次刷新
  → 随时打开 W2 看历史；设置里导出 CSV；Esc/Y/B 按返回优先级逐层关闭
```

### 4.3 关键屏幕流程

- **S0 启动首屏**：`FitApplication.onCreate` 初始化 `FitController`（IO 线程加载设置与 `fit-log.json`，首帧即渲染默认模板与空统计，不阻塞）；`launch { DefaultWindowContainer { FitDesk() } }` 建 W1。首屏自上而下：顶栏（品牌「FitCounter 健身计数」+「统计」按钮带 W2 状态点 + 中/EN + 设置齿轮）；模板区（16 张卡的 bounded 网格/横滑，卡面自绘动作图标 + 名称 + 分级徽标「自动/标定/手动」）；参数区（次数分段 + 自定义滑块、组数分段、休息分段/滑块、灵敏度三档、体重、心率开关）；校准与开始区（「校准并开始」主 CTA、「直接开始（用上次校准）」次按钮、「合成演示」开关）；底部今日摘要条（今日次数/分钟/kcal）。首次启动显示可关闭引导条：「做动作即可自动计数；首次使用建议花 10 秒校准；请留出 2 米空间」。
- **S1 模板与参数配置**：模板卡用 PICO `Card` + `spatialHoverEffect()`，选中态能量橙描边 + 语义选中；B 级模板选中时参数区下方显示琥珀色提示「该动作受佩戴/姿态影响，建议先校准并在结算时核对」；C-manual 模板（臀桥）选中后计数区变为大按钮「手动 +1」与快捷键提示。参数控件全部 ≥ 60 dp 热区；RUNNING 中模板/次数/组数禁用并提示「下次训练生效」。
- **S2 校准**：全屏校准卡（W1 内覆盖层或 Stage 内引导）三步进度：①「面向训练前方，捏合设定朝向」→ 记录 HMD yaw；②「保持起始姿势 3 秒」→ 进度环 + 基线采集；③「请缓慢做 2 次该动作」→ 实时幅度条与学习结果（「信号良好，幅度 0.32 m」/「幅度偏小，可在设置调宽松灵敏度」/「未检测到手柄，请确认手柄唤醒或改用头部模式」）。校准数据按模板保存；失败可重试或进入手动模式。
- **S3 训练中（Stage HUD 为主体，W1 为面板镜像）**：HUD 中央大号计数（当前组已完成次数，字号占 HUD 高度约 22%）+ 目标次数小字与环形进度；上方动作名 + 分级点；下方组指示 `第 2/3 组` 与相位胶囊（`下`/`起`，由检测器状态驱动，减少动效时仅文字切换）；左下角信号状态（双柄/头部/手动 + 采样率），右下角心率（连接时）；计数瞬间数字做 180 ms 缩放回弹 + 环推进一格 + 计数音 + 触觉；低置信计数数字旁出现小问号，训练中可按修正键标记。信号丢失时 HUD 顶部琥珀条「信号丢失，已暂停计数」并自动 PAUSED；安全相关提示（如推举模板检测到手柄高度接近头显）给一次温和文字提醒，不打断。
- **S4 组间休息**：Stage HUD 切休息态：大号倒计时 `0:30`（最后 3 秒每秒短提示音 + 轻触觉）、「下一组：深蹲 ×12」、「跳过休息」主按钮与「暂停」；休息期间计数引擎不采集 rep（采样仍运行用于信号健康）；休息结束自动 RUNNING 并播开始音。
- **S5 结算与落账**：COMPLETED 结算卡（Stage 与 W1 同步）：本次总次数（含修正）、完成组数/计划、训练时长、估算 kcal（附「估算」小字与所用 MET）、HR 平均/峰值（如有）、低置信次数与「核对修正」列表（每行 −/＋）；主按钮「保存并查看统计」（默认自动保存，此按钮打开 W2）、次按钮「再练一组」；修正即时更新内存会话与待写盘；`onStop`/保存时原子写。
- **S6 统计窗 W2**：空库显示空态文案「完成第一次训练后，这里会出现次数与曲线」；柱图/分布/月历见 §3 第 12 项；会话详情用 W2 内展开或 W1 详情卡（bounded LazyColumn）。
- **S7 导出与设置**：设置 Subwindow 分组：语言；训练（灵敏度、自适应、默认次数/组数/休息、体重）；反馈（触觉开关、音效开关与音量、计数音音色 2 种? MVP 1 套上行音 + 开关）；心率（开关、扫描/连接/断开、当前设备名脱敏显示）；无障碍（实底高对比、大字号、减少动效）；数据（导出 CSV、导出 JSON、清空全部数据——确认卡 + 24 dp 破坏性间距）；关于（版本、MIT、第三方许可、健康免责摘要、仓库地址；无网络故无在线请求）。导出走 SAF，系统选择器由用户操作。
- **S8 返回优先级**（`BackHandler` + `OnBackInvokedCallback`）：W2 获焦时 Esc/手柄 B/Y 先关 W2；设置 Subwindow 打开时先关设置；校准/结算/确认卡打开时先关卡；训练 RUNNING 中按返回弹「结束本次训练？已计 n 次」确认（继续训练为主按钮、结束并保存为柔红次按钮）；READY 根页再返回 = 系统关闭应用。手柄 Y（左）/B（右）默认系统 Back 行为必须被拦截（`docs/CONTROLLER_COMPAT_MATRIX.md` §6 坑 6）。

### 4.4 输入等价映射表

| 操作 | 裸手眼手 | 手柄 | 物理键盘 |
| --- | --- | --- | --- |
| 模板/参数/按钮/窗口 | 注视 hover + 捏合 | 射线指向 + 扳机 | Tab 焦点 + Enter/Space |
| 开始/暂停/继续 | 主 CTA 捏合 | 扳机 | `Space`/`Enter`（主 CTA 聚焦或全局） |
| 训练中计数修正 +1/−1 | HUD 修正按钮捏合 | 手柄 A / 摇杆? 映射为 `+`/`−`（具体键位真机 harness 式核对，**待核**） | `+`/`=` 与 `-`；`N` 标记低置信 |
| 手动模式计数 | 大「+1」按钮捏合 | 扳机（指向大按钮或全局） | `K`（与 FocusSpace 木鱼键位习惯一致） |
| 组间休息跳过 | 「跳过休息」按钮 | 扳机 | `Enter` |
| 打开/关闭统计窗 | 顶栏「统计」 | 按钮 | `S` 开；`Esc` 关 |
| 设置 Subwindow | 齿轮 | 扳机 | `G`；`Esc` 关 |
| 合成演示开关 | 设置/W1 开关 | 开关 | `D`（demo）切换 |
| 结束/确认/退出 | 「结束」+ 确认卡 / 系统返回 | Y/B（拦截后走同一返回处理器） | `Esc` |
| 语言切换 | 顶栏「中/EN」 | 按钮 | Tab + Enter |

### 4.5 文案与错误状态原则

所有提示为完整中文句子 + 可执行下一步，双语键表覆盖，典型键：`app_name`、`template_squat` 等 16×2 名称、`calibrate_title`、`signal_lost`（信号丢失，已暂停计数，请检查手柄）、`ble_unavailable`（未找到心率设备，计数与卡路里不受影响）、`ble_permission_denied`（未授予蓝牙权限，可在系统设置开启；不使用心率也可训练）、`store_corrupt`（记录文件损坏，已从备份恢复/已重置）、`safety_prompt`（请留出 2 米空间，不适即停）、`calorie_estimate`（卡路里为 MET 估算值，仅供参考）、`demo_mode_on`（合成轨迹演示中，计数来自模拟运动）。不使用弹窗式错误打断训练；异常用 HUD 顶部状态条或 W1 小字。

---

## 5. 多窗口方案与状态架构

### 5.1 窗口拓扑

本产品是「**Planar 多窗控制台 + Full Space 训练 Stage**」的混合拓扑，与仓内已装机验收台 `controller-tracker-harness` 同构（`Main.kt` 中 `DefaultWindowContainer { ... }` 与 `Stage(id = TRACKER_HARNESS_STAGE_ID, immersion = Immersion(0, 0, 100))` 并列、共享一个 `HarnessController`）：配置与长期反馈在 Shared Space 面板完成（满足大赛多窗口底线与模拟器评审路径），运动计数的高频位姿采集与沉浸 HUD 在 Stage 中进行；计数内核不依赖任何表面，因此 W1 面板训练模式（不进 Stage）与合成演示模式共用同一引擎。

```
FitApplication (Application)
  └─ FitController (app 单例, StateFlow<FitState>; 主线程 Handler tick + 单线程 IO Executor)
       ├─ MotionSampler        收集 MotionSource 流 → 60Hz 重采样/滤波 → 通道信号
       │    ├─ SpatialPoseMotionSource (HMDTrackingProvider + ControllerTrackingProvider)
       │    └─ SyntheticMotionSource (TrajectorySpec 确定性轨迹；演示/测试)
       ├─ RepEngineRegistry    每模板一个 RepDetector(RepThresholds, Clock 注入)
       ├─ SessionEngine       READY/CALIBRATING/RUNNING/PAUSED/REST/COMPLETED 状态机
       ├─ CalibrationStore     基线/幅度/朝向零点/灵敏度（内存 + FitSettings）
       ├─ CalorieMath / FitStats  纯函数（MET、streak、7 日、分布、月历）
       ├─ HrClient             BLE GATT 0x180D/0x2A37（扫描/连接/解析，可关）
       ├─ FitLogStore          filesDir/fitcounter/fit-log.json 原子写+bak+corrupt 隔离
       ├─ FitSettingsStore     SharedPreferences("fitcounter_settings")
       ├─ CuePlayer            SoundPool 合成提示音
       └─ SpatialHapticBridge  复制矩阵 MIT helper（ZeroHoverBuzz 配置 + 计数脉冲）
W1 FitDesk (DefaultWindowContainer id=MainPlanarWindow)   ── collect FitState / 发 intent
W2 StatsWindow (WindowContainer id=fit_stats)             ── 只读 collect
设置 SettingsSubwindow                                    ── 读写 FitSettings
Augment 胶囊                                              ── collect 精简状态
Stage FitSessionStage (id=fit_session_stage)               ── collect 训练态 + HUD
```

- W2 容器声明但不自动打开，由 W1 按钮经 `LocalSpatialNavigator.openWindowContainer("fit_stats", "fit_stats", Bundle())` 打开固定 id；禁止在点击回调里 `new` 容器；soak 开关 30 次核对窗口数恒定。
- 语言切换只改 `FitI18n.language` StateFlow，所有 `FitStrings` 读取处重组；不调用 `setApplicationLocales`、不重建 Activity（与 FocusSpace/WordSpace 同一关键决策）。
- 生命周期：Provider 在 `FitController.startMotion()` 时创建并 `start()`、会话结束/应用退出时按 harness `LiveTrackingHandles.release()` 模式 `stop()` 并移除监听；Stage 反复进出不重复创建 Provider（进程级单例）；`Application.onStop` 强制落盘设置与会话；Activity `configChanges` 全覆盖。
- 与系统窗口管理边界：W1/W2 移动缩放走系统标题栏与缩放柄，应用只声明尺寸约束（W1 ≥ 960×640 dp、W2 ≥ 640×720 dp）与 `resizeType=Automatic`；应用内无自定义双手手势（计数不依赖手势），降低真机指针链风险。

### 5.2 关键状态模型（示意）

```kotlin
data class FitState(
  val phase: SessionPhase = SessionPhase.READY,
  val templateId: String = "squat",
  val config: SessionConfig = SessionConfig(targetReps = 12, sets = 3, restSec = 30,
                                           sensitivity = Sensitivity.STANDARD, weightKg = 65),
  val mode: CountMode = CountMode.AUTO_DUAL,          // AUTO_DUAL / HMD_ONLY / MANUAL / DEMO
  val setIndex: Int = 1, val repsInSet: Int = 0, val totalReps: Int = 0,
  val phaseHint: RepPhase = RepPhase.IDLE,            // IDLE / DOWN / UP
  val signal: SignalStatus = SignalStatus(),          // 双柄/头部/手动、采样率、gap
  val currentRep: RepEvent? = null,
  val session: SessionDraft? = null,
  val hr: HrReading? = null,                          // bpm + 时间戳；null = 无设备
  val stats: FitStatsSnapshot = FitStatsSnapshot.Empty,
  val settings: FitSettings = FitSettings.Default,
  val locale: AppLanguage = AppLanguage.ZH,
)
```

UI 只收集 `StateFlow` 与发 intent（`StartSession`、`Pause`、`Resume`、`Finish`、`SkipRest`、`CorrectRep(delta)`、`SelectTemplate`、`UpdateConfig`、`ToggleDemo`、`ConnectHr`…）；所有计数/统计/卡路里逻辑在 domain 纯 Kotlin 层，时钟与文件路径注入，JVM 可测。

---

## 6. 仓库结构与技术栈

### 6.1 选型：Kotlin + PICO Spatial Compose 6.3.4（选定）

| 维度 | Kotlin Spatial Compose（选定） | Unity / WebSpatial |
| --- | --- | --- |
| 计数内核测试 | 引擎是零 Android 依赖纯 Kotlin，合成轨迹 JVM 单测随仓跑绿，与 tracing-table/harness 的 JVM 测试范式一致 | Unity 需 EditMode/PlayMode 测试或把算法迁 C#；WebSpatial 需迁 TS，双份实现漂移 |
| 6DoF 数据通路 | `com.pico.spatial.tracking` 的 HMD/Controller Provider 已在仓内 harness 真机装机验证（§2.1） | Unity 走 PXR/OpenXR，动作算法与 UI 分栈；WebXR 控制器位姿在 PICO OS 6.3 仍有补齐项（`docs/CONTROLLERS_AND_TRACKERS.md` §3.3） |
| 多窗与赛事/云构建 | DefaultWindowContainer + 固定 id WindowContainer + Subwindow + Augment + Stage 与矩阵壳完全对齐；Vibe Lab `android_spatial` 云打包有多仓实证 | Unity 包体大、云构建链路不同；WebSpatial 能否参评中国区作品类型仍有规则待核（FocusSpace SPEC §5.1 同结论） |
| 权限与 BLE | 平台 `android.bluetooth` + 运行时权限闭环直接；无第三方重依赖 | 均需额外桥接 |

结论：主仓原生 Kotlin Spatial Compose；不引入游戏引擎、不引入 Room/KSP（JSON 事件存储足够且可审计，理由同 FocusSpace §5.1）、不引入 Media3（无音视频播放）、不引入网络库（无网络）。

### 6.2 仓库结构（新建 `fitcounter-xr`，以 cloudbreath/focusspace 的 vibelab-starter 壳与 harness 的 tracking 接入为基线）

```
fitcounter-xr/
├── LICENSE                         # MIT
├── THIRD_PARTY_NOTICES.md          # PICO SDK EULA、AndroidX/Kotlin/JUnit、vendored MIT helper
├── ASSET_CREDITS.md                # 自合成 cue WAV 与生成脚本声明（无第三方音频）
├── README.md / PRIVACY.md / vibelab.yaml
├── build.gradle.kts / settings.gradle.kts / gradle/wrapper (8.13) / gradle/libs.versions.toml
├── tools/
│   ├── vibelab_check.py + vibelab_rules.json + test_vibelab_check.py   # 复制自 cloudbreath-xr
│   ├── gen_cues.py                 # 固定种子合成计数/组完成/休息/完成/提示 WAV（标准库）
│   ├── gen_trajectories.py         # 固定种子生成合成运动轨迹 CSV/JSON（测试夹具 + 演示）
│   └── spatial-lint/               # 复制自 pico-space-pro-kit-claude/tools/spatial-lint
├── scripts/ check-ip-gate.sh / zero-leak-audit.sh / verify-licenses.sh
├── store/                          # R1001 图标、1024 图标、2560×1440 海报/详情图、视频
└── app/
    ├── build.gradle.kts
    └── src/main/
        ├── AndroidManifest.xml    # MainPlanarWindow 1180x760；fit_stats 容器 meta；Stage；
        │                           # BLUETOOTH_SCAN(neverForLocation)/BLUETOOTH_CONNECT；
        │                           # use_experimental_api=1；R1001；allowBackup=false；无 INTERNET
        ├── assets/audio/           # cue_tick_*.wav / set_complete.wav / rest_beep.wav /
        │                           # session_complete.wav / signal_lost.wav（全部 <60KB 合成）
        ├── res/ (values/strings.xml 中文默认, values-en/strings.xml 仅 app_name,
        │          drawable/ 自绘矢量动作图标与令牌, mipmap R1001, values/drawables_3d.xml)
        └── kotlin/io/github/boulea7/fitcounter/
            ├── FitApplication.kt
            ├── platform/ (FitActivity.kt, FitSettingsPrefs.kt, BLE 权限桥)
            ├── app/ (FitController.kt, FitState.kt, FitIntents.kt)
            ├── motion/ (MotionModels.kt, MotionSource.kt, SpatialPoseMotionSource.kt,
            │          SyntheticMotionSource.kt, MotionResampler.kt, SignalFilter.kt,
            │          ChannelSelector.kt, TrajectorySpec.kt)
            ├── count/ (ExerciseTemplate.kt, ExerciseTemplates.kt, RepThresholds.kt,
            │          RepDetector.kt, RepEvent.kt, Calibration.kt, CountModeResolver.kt)
            ├── session/ (SessionEngine.kt, SessionModels.kt, SessionClock.kt)
            ├── hr/ (HrClient.kt, HrMeasurementParser.kt, HrModels.kt)
            ├── stats/ (CalorieMath.kt, FitStats.kt, FitStatsModels.kt)
            ├── data/ (FitLogStore.kt, FitCodec.kt, FitLogData.kt, CsvExport.kt)
            ├── audio/ (CuePlayer.kt, CueSchedule.kt)
            ├── spatial/ (SpatialHapticFeedback.kt, ZeroHoverBuzzHapticConfiguration.kt)  # vendored MIT
            ├── i18n/ (FitStrings.kt, FitI18n.kt)
            ├── tokens/ (FitTokens.kt)
            └── ui/ (FitDesk.kt, TemplateGrid.kt, TemplateCard.kt, ConfigPanel.kt,
                     CalibrationCard.kt, TrainingHudStage.kt, CountRing.kt, PhaseHint.kt,
                     StatsWindow.kt, StatsCharts.kt, SessionSummary.kt, SettingsSubwindow.kt,
                     AugmentCapsule.kt, ConfirmDialogs.kt)
        ├── test/kotlin/...         # §12 全部 JVM 测试 + 合成轨迹夹具
        └── androidTest/kotlin/...  # Manifest/存储/音频资产/BLE 解析仪器测试
```

构建基线与矩阵仓对齐（2026-12-04 读取核验）：AGP 8.13.2、Kotlin 2.1.20（Compose Compiler 插件）、core-ktx 1.13.0、annotation 1.7.0、appcompat 1.6.1、`com.pico.spatial:bom:6.3.4`（含 `com.pico.spatial.tracking:tracking`）、junit 4.13.2（以上版本读自 `examples/controller-tracker-harness/gradle/libs.versions.toml`，该例 `app/build.gradle.kts` 含 `arm64-v8a` 与 16 KB 页对齐注释）；测试用 org.json:json 20240303（`orgJson = "20240303"`）与 `noCompress += ".wav"` 读自 `/Users/ln/Developer/Personal/cloudbreath-xr` 的 `gradle/libs.versions.toml` 与 `app/build.gradle.kts`（音频产物基线，FocusSpace SPEC §6 同口径）；仓库含 PICO Volcengine Maven 与 google/mavenCentral/gradlePluginPortal，无 `mavenLocal()`（harness `settings.gradle.kts` 核验）；仅 `arm64-v8a`；16 KB 对齐。

---

## 7. 依赖与许可证表

原则：MVP 运行时依赖面与矩阵已验证基线对齐，**计数/统计/会话全部纯 Kotlin 自研**；BLE 用平台 API；音频全部仓内脚本合成；所有第三方代码许可为宽松类或平台专有 SDK（不随仓再分发二进制）。下表核实来源为本规格写作时（2026-12-04）实际读取的本机文件或公开 API。

| 依赖 / 资产 | 锁定版本 | 用途 | 许可证 | 核实来源（2026-12-04） |
| --- | --- | --- | --- | --- |
| `com.pico.spatial:bom` 及 core/foundation/ui.platform/ui.foundation/ui.design/ui.sense/**tracking** | BOM **6.3.4** | Spatial Compose 多窗/Stage/控件；`HMDTrackingProvider`/`ControllerTrackingProvider` 6DoF 位姿；触觉 | **PICO 开发者平台协议专有许可（Spatial SDK EULA），非 OSI 开源**；从 `https://artifact.bytedance.com/repository/Volcengine` 拉 AAR，本仓不提交/不再分发 SDK 二进制，README 写明需 PICO 开发者账号并接受协议 | 坐标与版本读自 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/examples/controller-tracker-harness/gradle/libs.versions.toml` 第 5、18–25 行与 `app/build.gradle.kts` 第 47–54 行；协议页 `https://developer-cn.picoxr.com/agreement/`（FocusSpace SPEC §6 已 curl 核验可访问）；官方样例 `Pico-Developer/PICO-Spatial-SDK-Sample-*` 为 Apache-2.0（仅样例，不覆盖 SDK 本体，RANKING §5.1） |
| Kotlin stdlib / Gradle 与 Compose 插件 | **2.1.20** | 语言与 Compose | Apache-2.0 | Maven Central POM 与 GitHub `JetBrains/kotlin` LICENSE（FocusSpace SPEC §6 已核验） |
| AndroidX core-ktx / appcompat / annotation | 1.13.0 / 1.6.1 / 1.7.0 | 兼容与扩展 | Apache-2.0 | Google Maven POM licenses 段；版本读自 harness/cloudbreath catalog |
| kotlinx-coroutines（Spatial/Compose 传递；MotionSource flow 收集直接使用） | 解析锁定（Day1 `./gradlew dependencies` 记录） | Flow/协程收集位姿流 | Apache-2.0 | GitHub `Kotlin/kotlinx.coroutines` LICENSE |
| JUnit | 4.13.2（仅测试，不进 APK） | JVM 单测 | EPL-1.0（测试依赖不影响分发） | `gh api repos/junit-team/junit4/license`（FocusSpace SPEC §6 已核验 `spdx_id=EPL-1.0`） |
| org.json:json | 20240303（仅 testImplementation） | 测试 JSON；运行时用 Android 平台 org.json | Public Domain | `https://github.com/stleary/JSON-java/blob/master/LICENSE`；Maven POM（FocusSpace SPEC §6 已双重核验） |
| Android 平台 API：`android.bluetooth`（BLE GATT）、`SoundPool`、`Vibrator`?（触觉走 Spatial helper 不用 Vibrator）、`SharedPreferences`、SAF、`org.json`、Canvas | API 35（min 32） | 心率、音频、存储、导出、绘制 | Android SDK 许可；AOSP 平台 Apache-2.0 | 系统提供不随仓分发；`compileSdk=35` |
| BLE GATT 标准 UUID `0x180D` / `0x2A37` | Bluetooth SIG 标准 | 心率服务/测量特征 | 标准规范（非代码依赖） | Nordic Semiconductor `bluetooth-numbers-database` 原始 JSON（2026-12-04 curl 核验：service uuid `180D` name「Heart Rate」source `gss`；characteristic `2A37`「Heart Rate Measurement」）：`https://raw.githubusercontent.com/NordicSemiconductor/bluetooth-numbers-database/master/v1/service_uuids.json`、`.../v1/characteristic_uuids.json`；规范页 `https://www.bluetooth.com/specifications/specs/heart-rate-service-1-0/`（HTTP 200） |
| MET 代谢当量表 | Compendium of Physical Activities（公开参考） | 卡路里估算公式与模板 MET 取值 | 学术参考（事实/数值，非代码） | `https://pacompendium.com/`（2026-12-04 HTTP 200）；公式采用 ACSM 常用 `kcal = MET×3.5×kg×min/200`，在代码注释与 README 标注口径 |
| 自合成 cue WAV（约 8–10 个，每个 < 60 KB）与 `tools/gen_cues.py`、`tools/gen_trajectories.py` | 本项目原创，固定随机种子 | 计数/组/休息/完成/提示音；合成轨迹夹具 | **MIT（随产品仓）**；脚本仅用 Python 标准库（PSF License），不进 APK | 本仓 `tools/` 与 `app/src/main/assets/audio/` 产物，git 可复现；不使用任何第三方录音/音乐 |
| `SpatialHapticFeedback.kt` / `ZeroHoverBuzzHapticConfiguration` | vendored 自 cloudbreath-xr / harness 矩阵自有代码 | 短触觉脉冲与零悬停配置 | MIT, Copyright (c) 2026 Boulea7 | 源文件 `/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/spatial/SpatialHapticFeedback.kt`；harness 内同名配置见 `examples/controller-tracker-harness/.../spatial/SpatialHapticBridge.kt` 与 `Main.kt` 第 9–11、32 行；复制时加 `FITCOUNTER-VENDOR` 头与来源 commit |
| `tools/spatial-lint`（零依赖 Node）、`tools/vibelab_check.py`+规则+测试 | 复制自 kit 仓 / cloudbreath-xr | 空间 UI 门禁、Vibe Lab 校验 | 随来源 MIT | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-lint/`（含 cli.mjs/src/test）；`/Users/ln/Developer/Personal/cloudbreath-xr/tools/vibelab_check.py` |
| UI 图标 | PICO 6.3.4 内置 `PicoIcons` + 自绘 VectorDrawable/Canvas（动作图标、计数环、波形、心率） | 全部图标 | PicoIcons 随 SDK EULA；自绘 MIT | `wordspace-xr/docs/dev/SPATIAL_API_NOTES.md` 列 6.3.4 图标集（FocusSpace SPEC §6 引用）；MVP 不引入 Lucide/Phosphor/Material 图标包 |

**明确不引入（MVP）**：Room/KSP/DataStore（JSON + SharedPreferences 足够）、OkHttp/Retrofit（无网络）、Coil/Glide（无图片）、Media3（无媒体播放）、任何 BLE 第三方库（平台 API 足够）、OpenTracks 代码（**Apache-2.0 但只作思路参考，不复制**，许可证经 `gh api repos/OpenTracksApp/OpenTracks/license` 核验）、任何 GPL/LGPL/AGPL/CC-NC 依赖与素材；不使用 YUR 或任何对标应用的代码/资源。

**许可核验动作（Day1 与发布前各一次）**：`./gradlew :app:dependencies --configuration debugRuntimeClasspath > build/deps.txt` 后 `scripts/verify-licenses.sh` 扫描；vendored 文件保留 MIT 头与来源 commit；`THIRD_PARTY_NOTICES.md` 附 MIT 全文与 PICO SDK EULA 说明；`.gitignore` 含 `*.aar`、`build/`、`.gradle/`、`local.properties`、keystore；`scripts/check-ip-gate.sh` 对 `app/` 与仓根物料扫描对标/IP 词（`docs/` 规格目录白名单）；`scripts/zero-leak-audit.sh` 过全仓。

---

## 8. 数据与隐私（离线优先）

### 8.1 本地数据模型

不引入 Room/序列化插件：设置走 `SharedPreferences("fitcounter_settings")`，业务数据走 `filesDir/fitcounter/fit-log.json`（org.json + 原子写，模式与 FocusSpace/云息一致）。

`fit-log.json`（`schemaVersion=1`）结构：

```json
{
  "schemaVersion": 1,
  "updatedAtEpochMs": 1799147800000,
  "sessions": [
    {
      "id": "fc-20270105-1799147800000",
      "date": "2027-01-05",
      "templateId": "squat",
      "templateNameZh": "深蹲",
      "tier": "A",
      "mode": "AUTO_DUAL",
      "startedAtEpochMs": 1799146800000,
      "endedAtEpochMs": 1799147800000,
      "activeSeconds": 420,
      "config": {"targetReps": 12, "sets": 3, "restSec": 30, "sensitivity": "STANDARD", "weightKg": 65},
      "sets": [
        {"index": 1, "targetReps": 12, "detectedReps": 12, "finalReps": 12,
         "reps": [{"n": 1, "side": "BOTH", "amplitudeM": 0.31, "peakSpeedMps": 1.4,
                   "confidence": 0.92, "uncertain": false, "corrected": false}]}
      ],
      "totalDetectedReps": 36,
      "totalFinalReps": 36,
      "corrections": [{"set": 2, "delta": 1, "reason": "manual", "atEpochMs": 1799147400000}],
      "caloriesEstimated": 39.8,
      "metUsed": 5.0,
      "hr": {"avgBpm": 128, "maxBpm": 152, "samples": 210, "deviceLabel": "HR-BAND-****"},
      "demo": false,
      "appVersion": "0.1.0"
    }
  ],
  "settings": {"locale": "zh-CN", "weightKg": 65, "sensitivity": "STANDARD",
                "adaptiveThreshold": true, "hapticsEnabled": true, "cueSoundEnabled": true,
                "cueVolume": 0.4, "hrEnabled": false, "highContrast": false,
                "textScale": 1.0, "reduceMotion": false, "calibration": {}}
}
```

- `date` 为设备本地时区 `yyyy-MM-dd`；`demo=true` 的合成演示会话默认不计入统计（或单独标记，W2 提供「包含演示数据」开关，默认排除），防止评审/测试轨迹污染用户真实打卡。
- 写入：`fit-log.json.tmp`（flush + `fd.sync()`）→ 旧主文件复制为 `fit-log.json.bak` → 同目录 rename；读取主文件 → `.bak` → 主备皆坏把坏文件改名 `fit-log.corrupt-<epochMs>` 隔离、空库启动并在 W1 状态条提示 `store_corrupt`，不崩溃。计数事件在训练中按组落内存草稿，组完成与 `onStop`/结算时合并写盘（合并写 500 ms 防抖）。
- 心率样本只存降采样统计（avg/max/计数）与可选最近 60 个点用于会话详情小曲线；不存设备 MAC（`deviceLabel` 用用户在系统蓝牙可见的设备名并在导出/公开报告前过脱敏；本仓文档与日志不记录任何蓝牙地址，`docs/CONTROLLER_COMPAT_MATRIX.md` 隐私口径同此）。

### 8.2 统计口径（`FitStats` 纯函数，JVM 锁定）

- 今日次数 = 当日 `demo=false` 会话 `totalFinalReps` 之和（修正后口径）；今日训练分钟 = `floor(sum(activeSeconds)/60)`。
- 连续打卡 streak：从今天向前连续存在「至少 1 个非演示会话且 activeSeconds ≥ 60」的日期数；今天无记录但昨天有则从昨天起算；断签即止。
- 近 7 日柱图：含今天 7 个本地日期键，每柱为当日 `totalFinalReps`（0 也画柱标值）。
- 动作分布：按 `templateId` 聚合次数占比；月历 42 格按当日训练分钟五档（0 / 1–9 / 10–19 / 20–39 / ≥40）填充 + 对勾（不仅靠颜色），今天渐变 rim，可翻历史月不可翻未来。
- 最近会话取倒序前 20；W2 只读同一 `FitController.state`。
- 清空全部数据：确认卡后删除 `fit-log.json`/`.bak`/corrupt 文件并重置仓库；设置项保留。

### 8.3 卡路里口径与健康表述

- 公式 `kcal = MET × 3.5 × weightKg × activeMinutes / 200`（§7 来源）；每模板给 MET 区间与默认取值（代码内 `ExerciseTemplate.metDefault` 与 `metRange`，数值取 Compendium 常见档并在 `ASSET_CREDITS`/README 注明「MET 为群体均值，个体差异大」）；休息时间计入 `activeSeconds`? 训练时长按会话活跃段（含组间休息，符合一般运动消耗口径），但 UI 同时显示「运动中时长」与「总时长」。
- 所有卡路里数字旁带「估算」标识；商店简介、PRIVACY、首次启动免责卡统一表述：「本应用提供动作计数与运动记录，卡路里为基于 MET 公式的估算，不构成医疗或健身处方；如有疾病、损伤或孕产等情况请咨询专业人士」（完整免责见 §15.1）。

### 8.4 权限与网络边界

Manifest 权限逐项：

| 声明 / 能力 | 用途 | 不申请 / 不使用 |
| --- | --- | --- |
| `android.permission.BLUETOOTH_SCAN`（`android:usesPermissionFlags="neverForLocation"`） | 扫描 BLE 心率带（API 31+ 运行时授权） | 不申请 `ACCESS_FINE_LOCATION`（minSdk 32 且 neverForLocation；部分固件行为**待真机核**） |
| `android.permission.BLUETOOTH_CONNECT` | 连接 GATT、读取心率特征 | 不做蓝牙音频/手柄连接（手柄由系统运行时管理） |
| `<uses-feature android:name="android.hardware.vr.headtracking" required="false"/>` | 声明 VR 运行环境 | 业务不依赖头显追踪权限 |
| meta `pico.spatial.use_experimental_api=1` | Spatial 6.3.4 Stage/TrackingPack/多窗必需 | 非权限、不采集数据 |
| R1001 图标 meta | 上架图标规范 | — |
| **不声明 `INTERNET`** | 应用技术上无法联网；BLE 是本地蓝牙不经网络 | CI grep 门禁确认 main 源码无 `HttpURLConnection/OkHttp/Retrofit/Firebase/Bugly/Sentry` |
| 不声明 `CAMERA`/`RECORD_AUDIO`/`HAND_TRACKING`/`EYE_TRACKING`/`SPATIAL_DATA`/`ACTIVITY_RECOGNITION`/存储全量/`POST_NOTIFICATIONS` | 计数只用 6DoF 位姿；导出走 SAF 逐次授权 | §2.1 待核：若 SDK 强制 `SPATIAL_DATA` 再按最小必要声明并更新隐私文档 |
| `android:allowBackup="false"` | 数据不进系统云备份，卸载即清除 | — |

`PRIVACY.md` 用简体中文、可正常打开，结构对齐矩阵既有 PRIVACY：核心承诺（无网络/无账号/无收集/数据仅本地/开源可审计）、数据表与用途、权限逐项（含蓝牙仅用于连接用户自有的心率带、不扫描其他设备数据）、第三方共享（无；PICO Spatial SDK/AndroidX 为平台基础库）、查询与删除（应用内导出/清空 + 卸载）、联系方式 `{{联系邮箱}}`、隐私政策网址 `{{隐私政策网址}}`、发行主体 `{{发行主体}}`、生效日期与版本。商店隐私问卷与 `PRIVACY.md` 口径一致。

---

## 9. 音频反馈设计

音频目标：**每次计数有明确、不刺耳、可快速连响的听觉确认**，组/阶段有分层提示，全部资产本地合成、无版权风险，且所有声音可一键关闭（直接回应莱美评论「人声太烦能不能关」「打击异响」主题，`digest-comments.txt` 第 344、373、377 行）。

| 事件 | 声音设计（`tools/gen_cues.py` 固定种子合成 16-bit 单声道 WAV） | 运行时 | 触觉配合 |
| --- | --- | --- | --- |
| 单次计数 `rep` | 短促木质/电子「tick」：正弦基频 720 Hz + 快速音高下滑到 520 Hz、指数衰减 45 ms + 极短噪声头；音调随**组内次数**微升（每 rep +18 Hz，封顶 1180 Hz），形成进度听感；左右侧可用声像? MVP 单声道不做声像 | `SoundPool`，maxStreams ≥ 8，WAV < 60 KB，连响不丢拍不爆音 | 150–180 Hz / 12–18 ms / 振幅 0.35–0.5 单脉冲（计数脉冲） |
| 低置信计数 | 同一 tick 音量降低 30% + 尾音略哑（或不另播音，仅 HUD 问号）——MVP 选后者，避免混淆 | — | 不触发触觉（避免错误强化） |
| 组完成 | 三音上行琶音（如 523/659/784 Hz，各 90 ms）合成「组完成」 | `SoundPool`/短 `MediaPlayer` | 双脉冲（间隔 120 ms） |
| 休息倒计时 | 最后 3 秒每秒 880 Hz 短 beep（60 ms）；结束「开始」1046 Hz 双音 | `SoundPool` | 最后一秒一次确认脉冲 |
| 会话完成 | 四音完成句（523/659/784/1046，约 0.9 s） | `SoundPool` | 成功双脉冲 + 长一点 30 ms |
| 信号丢失/错误 | 柔和双低音（320→240 Hz，120 ms），不使用警报感 | `SoundPool` | 一次 260–350 Hz / 10 ms 轻脉冲 |
| UI 确认（按钮/校准成功） | 复用矩阵 `cue_bell`? FitCounter 全部自合成 660 Hz 轻确认（30 ms），不复制 FocusSpace 音频 | PICO design 控件自带音若有则遵循系统，不额外叠加 | 仅刻意提交时一次短脉冲；**hover 零音零震** |

工程约束：

1. `CuePlayer` 在 Application/Controller 生命周期创建一个 `SoundPool`（`AudioAttributes.USAGE_ASSISTANCE_SONIFICATION` 或 `USAGE_MEDIA`? 计数音属游戏/反馈，用 `USAGE_GAME` 并尊重系统音量；具体 usage 真机验证音频焦点行为）；加载失败时所有播放调用 `runCatching`，计数/触觉/视觉不受影响。
2. 快速连响（如快拳 3–4 Hz、跳绳 2–4 Hz）时新音重启播放而非排队；`SoundPool` 流不足时丢弃最旧触发；soak 中连响 200 次无流耗尽、无爆音。
3. 音频焦点：本应用不播放持续音乐，仅短提示音，一般不申请焦点；若未来加节拍音乐（不做），按 FocusSpace §3.7 的焦点处理模式。系统静音/勿扰与音量设置生效；设置提供音效总开关与 0–100 音量（默认 0.4）。
4. **语音报数/教练语音列 v1.1**：MVP 不接 TTS、不接 HoloVoice、不申请麦克风；RANKING X=4 的「HoloVoice 语音报数/鼓励」作为赛后联动（HoloVoice 端侧 ASR/TTS 或系统离线 `TextToSpeech`，需真机验证 PICO OS 6 中文 TTS 引擎可用性，**待核**）。
5. 生成脚本 `tools/gen_cues.py` 仅用 Python 标准库、固定随机种子与确定性波形；产物入库，脚本可一键再生成并与入库 WAV 比对（`AudioGeneratorReproTest` 或脚本自检 SHA-256）；`app/build.gradle.kts` 的 `androidResources.noCompress += ".wav"`。

---

## 10. 性能预算（90 Hz / 采样 / 热 / 内存 / 包体 / 启动）

设备依据：PICO Space Pro（B3110，SM8850P，16 GB；双 4K Micro-OLED 90 Hz；Shared Space 活跃多窗 `MemAvailable ~4.25 GB`），数字取自 `docs/SM8850P_OFFLINE_BENCHMARKS.md`（FocusSpace SPEC §8 已引用）。本应用无模型、无视频、无 3D 渲染（Stage HUD 为 Compose/Canvas 2D），主要负载是位姿流收集与轻量信号处理。

| 维度 | 预算 / 目标 | 测量与门禁 |
| --- | --- | --- |
| 位姿采样与处理 | Provider 回调按真机实测频率（目标 ≥ 60 Hz）；重采样到 60 Hz；每样本管线（插值+滤波+通道+检测器）App 侧 ≤ 0.2 ms/样本（纯 Kotlin，JVM 基准/代码审查）；无 GC 风暴（样本对象复用或轻量 data class，Flow 背压用 `conflate`/`buffer` 策略实测） | harness `computeHz` 同款统计写入调试页；`MotionPipelineTest` 用 120 Hz 输入验证输出 60 Hz；真机 logcat/应用内调试读数记录频率与 gap |
| 显示帧率 | 90 Hz 下 W1/W2/Stage HUD 稳态 App 帧 ≥ 80 fps；计数连响/波形刷新段 `gfxinfo` 90 百分位帧 ≤ 11.1 ms、Janky < 5%；soak 无 ANR | `adb shell dumpsys gfxinfo io.github.boulea7.fitcounter reset` 分段采样；`spacepro xr soak-test --package io.github.boulea7.fitcounter --duration 1800 --interval 30 --json`（CLI 参数 2026-12-04 `--help` 核验：`--duration` 默认 1800、`--interval` 默认 30、`--json`） |
| 主线程 | 位姿 collect 在 `Dispatchers.Default`/专用单线程；StateFlow 更新只做轻量状态；Canvas 每帧绘制（环/数字/波形/柱图）≤ 6 ms；主线程零文件 IO、零 BLE 回调阻塞 | 代码审查 + Perfetto 抽查；BLE 回调切到 IO 执行器 |
| 内存 | APK ≤ 30 MB（WAV 合计 < 1 MB、无模型无视频、矢量图标）；运行 PSS 稳态 ≤ 400 MB（目标）、红线 600 MB；soak 末 10 分钟均值相对第 5–10 分钟增长 < 20%，无单调泄漏；Provider/Flow/ SoundPool/BLE GATT 句柄不增长 | 每 5 分钟 `dumpsys meminfo` 提取 TOTAL PSS；`ls -l /proc/<pid>/fd` 计数；`dumpsys bluetooth_manager`/GATT 实例核对 |
| 热 | 30 分钟训练循环不触发热限流：`dumpsys thermalservice` 无 THROTTLING/SEVERE/CRITICAL；thermal_zone 温度末段趋平；真人佩戴无烫感 | 每 5 分钟采样 thermal（命令见 §11）；运动场景设备本身因用户活动发热，区分设备热与 SoC 限流 |
| 启动 | 冷启动到 W1 可交互 ≤ 3 s；首帧渲染默认模板；存储/Provider 初始化不阻塞首帧（Provider 在进入训练时才 start） | `am start -W -n io.github.boulea7.fitcounter/.platform.FitActivity` TotalTime + 录屏帧核对 |
| 存储 | 私有数据 ≤ 20 MB（单会话 JSON 约 1–3 KB（含 reps 数组）；按每天 10 组×15 次、一年约 5.5 万 rep、每 rep 约 60 字节计约 3–4 MB；心率样本降采样） | `du -sh /data/data/io.github.boulea7.fitcounter` |
| 窗口/句柄 | W2 开关 30 次、Stage 进出 10 次后 WindowContainer/Activity/Provider/SoundPool/GATT 数恒定 | `dumpsys window`、`dumpsys activity activities`、logcat 标签过滤 |
| 包体与对齐 | 仅 arm64-v8a；`zipalign -c -P 16`；无自研 `.so`（Spatial 传递 `.so` 则 ELF `p_align ≥ 0x4000`）；R1001 三层图标与 SDF meta | `python3 -I tools/vibelab_check.py`；`unzip -l` 核对 ABI |

工程约束：HUD 动画用 `remember` 时间戳驱动、计数事件重启回弹；`reduceMotion` 下缩放/粒子降级为透明度/线性；波形迷你图只画最近 60 个通道点；JSON 写盘防抖 500 ms；不使用 zRAM 强塞大对象。

---

## 11. 30 分钟稳定性方案（Soak 脚本）

对应赛事准入「连续运行 30 分钟无崩溃、卡死或数据丢失」（`docs/CONTESTS_AND_AWARDS.md` 第 49 行）。提交前在 Space Pro 真机（PICO OS 6.3.x、Spatial SDK 6.3.4）执行至少一轮脚本化 + 真人佩戴循环，报告存产品仓 `docs/soak-fitcounter-<date>.md`（设备序列号脱敏为 `PB3110****`，不进公开仓）。按任务约束 Agent 不运行 adb；以下命令由用户本人执行，Agent 负责脚本、判据与报告模板。

**底层自动监护**：

```sh
spacepro xr soak-test --package io.github.boulea7.fitcounter \
  --duration 1800 --interval 30 --json | tee docs/soak-fitcounter-<date>-auto.json
```

**30 分钟业务循环（每轮约 4–6 分钟，共 6 轮）**：

1. 冷启动 `am start -W` 记录 TotalTime；首屏核对默认深蹲 12×3、标准灵敏度、体重 65、W2 状态点。
2. 配置轮：依次选全部 16 个模板（核对分级徽标与参数默认）；拖次数/组数/休息/体重滑块；灵敏度切三档；语言中→EN→中；切实底/大字号/减动效/触觉关/音效关各一次；导出 CSV 到 SAF 目录并核对文件。
3. **合成演示轮（无运动负担、可重复）**：开「合成轨迹演示」，依次跑深蹲 20 次×2 组、弯举交替 16 次、直拳 30 次、开合跳 20 次、平板计时 60 s；核对 HUD 计数与轨迹规格一致、W2 不把 demo 计入默认统计。
4. **真人计数轮（核心）**：用户持双柄按 §2.3 A 级模板各做 1 组（深蹲 12、弯举 12、肩推 10、侧平举 12、直拳 20、开合跳 16），另做 B 级俯卧撑 8、卷腹 10；逐次口头/录像核对计数与漏计/重计；每模板记录校准幅度与置信度；中途制造一次手柄休眠（放下 5 s）验证降级提示与恢复。
5. 会话与统计轮：完成 3 个真实会话（含一次提前结束、一次结算页 ±2 修正）；打开 W2 核对四大数字、7 日柱、分布、月历、列表与结算一致；W2 开关累计 ≥ 30 次；设置 Subwindow 开关各 2 次；验证 Esc/Y/B 返回优先级（W2→设置→确认卡→训练确认→退出）。
6. BLE 轮（如有心率带）：连接心率带保持 ≥ 10 分钟训练，核对 HR 数值、avg/max 落账；中途关带/超出距离验证断开提示与不崩；无设备则验证开关与权限拒绝路径。
7. Stage 轮：训练 Stage 进出 ≥ 10 次（每次跑 1 组演示或真人），核对 HUD 与 W1 状态同步、Provider 不重复创建、窗口数恒定。
8. 持久化演练（≥2 次）：`adb shell am force-stop io.github.boulea7.fitcounter` 后重启，核对设置与会话保留、`fit-log.json` 合法且 `.bak` 存在；debug 包经 `run-as` 制造主文件损坏验证 bak 恢复/隔离提示。
9. 每 5 分钟采样：

```sh
adb shell dumpsys meminfo io.github.boulea7.fitcounter | grep -E "TOTAL PSS|TOTAL RSS"
adb shell dumpsys gfxinfo io.github.boulea7.fitcounter | grep -E "Total frames|Janky frames|90th|95th|99th"
adb shell dumpsys thermalservice | grep -E "mStatus|ThermalStatus" | head
adb shell 'for z in /sys/class/thermal/thermal_zone*; do echo "$z $(cat $z/type) $(cat $z/temp)"; done'
adb logcat -d | grep -E "FATAL EXCEPTION|ANR in|E AndroidRuntime|ControllerTracking|HMDTracking|SoundPool|BluetoothGatt" | tail -80
```

**通过标准**：30 分钟 0 崩溃、0 ANR、无卡死；W2 开关 30 次/Stage 进出 10 次窗口与 Provider 数恒定；PSS 稳态增长 < 20% 无泄漏；帧率/热达 §10 预算；JSON 多次原子写合法、kill 不丢；合成黄金轨迹计数 100% 正确；真人 A 级模板每轮漏计/重计合计 ≤ 1 次/组（标定后冻结为正式验收阈值，当前为目标值）；BLE 路径无异常；`spatial-lint --strict` 0 error、JVM 全绿、三门禁通过。另录 < 3 分钟真实实录，前 15 秒固定为「选深蹲 → 校准 → 进入 Stage → 一次深蹲计数音+触觉+环推进 → 组完成 → W2 曲线联动」。

---

## 12. 测试计划（合成运动轨迹为核心）

### 12.1 合成运动轨迹与 JVM 单元测试（`app/src/test`，`./gradlew testDebugUnitTest`，JDK 21）

计数内核是本产品的承重逻辑，**所有计数正确性先由确定性合成轨迹在 JVM 锁定，真机只做标定与抽样验收**。合成轨迹分两层：

1. **代码内轨迹 DSL**（`motion/TrajectorySpec.kt` + `test/.../SyntheticTrajectories.kt`）：以固定种子 `java.util.Random(seed)` 生成 `List<MotionSample>`，构建器包括：
   - `squat(reps, periodMs=1200, amplitudeM=0.32, noiseSigmaM=0.008, seed)`：HMD Y 为余弦周期（基线 1.55 m 站立眼高附近，下行 0.32 m），叠加高斯噪声与可选漂移；
   - `curlAlternating(reps, ...)`：左右手柄 Y 反相余弦（幅度 0.30 m、周期 900 ms、相位差 π）；
   - `punch(reps, ...)`：头相对 forward Z 为窄脉冲（上升 90 ms、回落 220 ms、峰值 0.45 m、峰值速度约 3 m/s），左右交替；
   - `jumpingJack(reps)`：HMD Y 小弹跳（0.06 m/600 ms）+ 双手柄侧向展开（0.5 m）同步；
   - `pushup/crunch/plank/march/jumpRope/lunge/burpee` 各自通道波形；
   - 对抗样本：`flatLine`（静止）、`singleSpike`（单样本尖峰）、`doublePeak`（一个周期两个峰）、`tooFast`（周期 120 ms）、`tooSlow`（周期 6 s）、`halfAmplitude`（幅度低于地板）、`dropout(ms)`（null 段/丢样）、`jitter`（高频噪声）、`drift`（基线缓慢漂移）、`irregular`（周期 ±25% 随机）。
2. **提交的夹具文件**：`tools/gen_trajectories.py`（Python 标准库、固定种子）生成 `app/src/test/resources/trajectories/*.json`（每模板黄金轨迹 + 对抗轨迹，含期望计数与期望 side 序列）；`TrajectoryFixtureTest` 读取 JSON 喂同一管线，保证「脚本生成 → Kotlin 消费」跨语言一致；生成脚本可复现并在 CI 校验产物 SHA-256（或重新生成比对）。

| 测试类 | 覆盖点与断言 |
| --- | --- |
| `MotionResamplerTest` | 120 Hz 输入重采样为 60 Hz 点数与时间戳；线性插值端点正确；≤100 ms 丢样插值；>100 ms 标 gap；null 位姿传播；时钟注入 |
| `SignalFilterTest` | 中值去尖峰消除单样本跳变；One-Euro/指数平滑对阶跃的延迟与稳态；reduceMotion?（滤波与动效无关） |
| `RepDetectorGoldenTest` | 每个 A 级模板黄金轨迹：`reps=10/20` 时 `RepEvent` 数精确相等、side 序列正确、完成时间单调；B 级模板在标准参数下达到期望计数（允许夹具标注的已知偏差） |
| `RepDetectorAdversarialTest` | flatLine=0；singleSpike=0；doublePeak 不双计；tooFast/tooSlow 按 cadence 区间拒绝；halfAmplitude 拒绝；噪声 σ=0.02 下黄金计数不变；dropout 后状态恢复不补计；irregular ±25% 仍全计 |
| `CalibrationTest` | 3 s 基线估计收敛；2 次试做学习幅度后阈值落在 `0.45A` 附近；三档灵敏度阈值单调；校准数据持久化往返 |
| `CountModeResolverTest` | 双柄新鲜 → AUTO_DUAL；双柄 null/超时 → HMD_ONLY 且上肢模板不可用；手动模式任何模板可计 |
| `SessionEngineTest` | 假时钟：12×3 自然流转、组完成进休息、休息 30 s 自动下一组、暂停冻结、恢复续算、跳过休息、提前结束写草稿、自定义 clamp（次数 1–100、组数 1–10、休息 5–300）、demo 会话标记 |
| `CorrectionTest` | +1/−1 修正更新 finalReps 与 corrections；负计数 clamp 0；修正后统计口径用 final |
| `CalorieMathTest` | 公式已知值（70 kg/MET6/30 min = 220.5 kcal）；体重 clamp 30–200；MET 取模板默认；0 时长 = 0 |
| `FitStatsTest` | 今日次数/分钟口径（demo 排除、≥60 s 点亮）；streak 今天有/今天无从昨天起/跨月/断签；7 日键；分布占比和=1；月历五档；列表截断 20 |
| `HrMeasurementParserTest` | 合成 `0x2A37` 字节：uint8 心率标志位、uint16 标志位（0x01）、接触检测位、RR 间隔解析；短包/坏长度抛可捕获异常；`HrSessionStats` avg/max |
| `FitCodecTest` / `FitLogStoreTest` | JSON 往返；缺字段默认；坏 JSON 可捕获；schemaVersion 处理；临时目录原子写、`.bak` 上一版、主损从 bak、主备皆坏隔离 `*.corrupt-*` 空库；500 ms 合并写不丢最后状态 |
| `CsvExportTest` | CSV 表头、每行字段、逗号/引号转义、UTF-8 BOM（Excel 中文）；JSON 导出含 schemaVersion |
| `CueScheduleTest` | 计数音频率随次数上行且封顶；组完成/休息倒计时事件序列；开关与音量映射 |
| `ExerciseTemplateRegistryTest` | 16 个 id 唯一且与 §2.3 矩阵一致；阈值合法；每模板 zh/en 键齐全；MET 区间合法；tier 与通道非空 |
| `I18nCompletenessTest` | zh/en 字段与参数化键集合一致；扫描 main 源码除 `FitStrings`/`res/` 外无用户可见中文字面量（注释允许） |
| `CueAssetReproTest` | 固定种子重跑 `gen_cues.py` 后 WAV 采样率/时长/峰值/SHA 与入库一致；每个 WAV < 60 KB |
### 12.2 仪器测试（`app/src/androidTest`，Space Pro；`./gradlew assembleDebugAndroidTest`）

- `FitManifestTest`：断言 Manifest 含 `BLUETOOTH_SCAN`（带 `neverForLocation`）与 `BLUETOOTH_CONNECT`、**无 `INTERNET`/`CAMERA`/`RECORD_AUDIO`/`HAND_TRACKING`/`EYE_TRACKING`**（除非 §2.1 待核结论要求新增 `SPATIAL_DATA` 并在此更新）；`pico.spatial.use_experimental_api=1`、R1001 meta、`MainPlanarWindow` 容器 meta（id/style/defaultsize）、FitActivity LAUNCHER + 全量 `configChanges` + `singleTask` + `enableOnBackInvokedCallback`。
- `FitLogInstrumentedTest`：真实 `filesDir/fitcounter/` 原子写/备份/损坏恢复；`SharedPreferences("fitcounter_settings")` 默认值与恢复。
- `CueAssetsInstrumentedTest`（QuietTestRunner 模式，不启动空间窗口）：全部 cue WAV 经 `AssetFileDescriptor`/`SoundPool` 加载成功且 play 不抛；`SoundPool` 连放 20 次无异常。
- `TrackingProviderSmokeTest`（设备测试，可在无手柄时跳过断言）：`runCatching { HMDTrackingProvider().start(); ControllerTrackingProvider().start() }` 后在限时内收集至少 1 个 `dataFlow` 样本并记录频率到测试输出；不把「无手柄出数」判失败，只把「Provider 创建/start 抛异常」判失败（与 harness `HardwareTrackingStarter` 的 runCatching 策略一致）。
- BLE 真机闭环不做自动化（需心率带硬件），列入 §12.4 手工矩阵；`HrMeasurementParser` 已在 JVM 覆盖。

### 12.3 静态门禁与 CI

- GitHub Actions（`ubuntu-latest` + JDK 21 + Android SDK 35）：`./gradlew testDebugUnitTest assembleDebug assembleRelease assembleDebugAndroidTest`；`node tools/spatial-lint/cli.mjs --strict .`；`python3 -I tools/vibelab_check.py`；`scripts/check-ip-gate.sh`、`scripts/zero-leak-audit.sh`、`scripts/verify-licenses.sh`；`tools/gen_trajectories.py` 重新生成夹具并 `git diff --exit-code`（或校验哈希）。
- 本机构建口径与矩阵一致：`JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 ANDROID_HOME=$HOME/Library/Android/sdk ./gradlew --offline assembleDebug testDebugUnitTest`；云构建 JDK 17 跑 `./gradlew assembleRelease`（unsigned APK）。
- 设备测试不在 CI；真机结果附入 soak 报告。

### 12.4 真机手工验收矩阵（用户本人执行 adb 与佩戴；Agent 不运行 adb）

- **Day1 信号 spike（最高优先，结论回写 §2.1/§4.1）**：在 Space Pro 上分别在「W1 Planar 前台」与「Stage 打开」两种拓扑收集 HMD/双柄 dataFlow 各 60 s，记录回调频率、`data.left/right` 非空率、静止噪声、快速挥动时的速度量级；确认不声明感知权限时 Provider 行为；用 `examples/controller-tracker-harness`（已装机 `dev.spacepro.trackerharness`）的 ControllersPanel 与 `getevent`/`pvrtracking_inject get-controller` 交叉核对（只读命令见 `docs/CONTROLLER_COMPAT_MATRIX.md` §4）。
- **计数准确率标定**：3 名佩戴者（或同一人不同时段）对 §2.3 A 级 8 模板各做 3 组 × 10–20 次标准动作，录像逐次核对；记录每模板漏计/重计/误计、校准幅度分布、推荐阈值；目标（冻结为验收阈值前的工作目标）：A 级模板标准动作下每组错误 ≤ 1 次且无系统性双计；B 级模板只要求「次数趋势可用 + 结算可修正」，不承诺准确率；阈值与幅度地板据实测更新 `RepThresholds` 并新增对应合成回归用例（把实测轨迹脱敏后转成夹具）。
- **三通道与降级**：纯眼手（不持手柄）走配置→演示/头部模板→W2；手柄射线全流程；纯键盘（Tab/Enter/Space/K/S/G/D/+/−/Esc）走完「配置→开始→手动计数→修正→结算→W2→导出」；手柄放下 5 s 的 HMD_ONLY 降级与重连恢复；手柄休眠/断连提示。
- **音频触觉**：连响 50 次无丢音/爆音/流耗尽；计数触觉与音同步主观一致；总开关/音量生效；hover 零震零音（主观 + 日志）。
- **BLE**：至少 1 条标准 BLE 心率带完成扫描→连接→订阅→数值→落账→断开；权限拒绝路径；无设备环境全流程。
- **显示/无障碍/多窗**：zh/en × 标准/大字号 × 透明/实底截图回归；W1+W2 同屏；W2 30 次/Stage 10 次窗口数恒定；90 Hz 帧率/内存/热采样；飞行模式全流程（BLE 除外）；`dumpsys package` 权限列表与 §8.4 一致。
- **稳定性**：按 §11 完成 30 分钟 soak 与报告。
- **模拟器/评审路径**：用官方 PICO Emulator + `pico-cli` 安装 debug APK，验证「合成轨迹演示模式」在无 6DoF 设备时完整可走、W1/W2 可操作、物料视频与 README 评审路径成立（服务 Devpost 2027-02-01 评审）。

---

## 13. 验收标准（Definition of Done）

**工程门禁（全部满足）**

1. 干净克隆（含 CI）：`./gradlew testDebugUnitTest` 全绿（§12.1 全部测试类，合成黄金轨迹计数 100% 符合期望）；`assembleDebug`、`assembleRelease`、`assembleDebugAndroidTest` 成功；`spatial-lint --strict` 0 error；`vibelab_check.py` 无 FAIL；`check-ip-gate/zero-leak-audit/verify-licenses` 三门禁通过；`gen_cues.py`/`gen_trajectories.py` 产物可复现。
2. 仓库公开含 MIT LICENSE、`THIRD_PARTY_NOTICES.md`、`ASSET_CREDITS.md`、`PRIVACY.md`（占位符已由用户替换为真实 `{{发行主体}}`/`{{联系邮箱}}`/`{{隐私政策网址}}`）、README（JDK21 构建/离线命令、三通道操作、合成演示模式、测试说明、PICO SDK 前置与 EULA 说明、许可台账）、绿色 CI；zero-leak 无序列号/内网 IP/密钥/个人信息。
3. APK 仅 arm64-v8a、16 KB 对齐、R1001 三层图标齐备、APK SHA-256 与 40 位 Commit SHA 存档。

**产品验收（真机 + 合成双证据）**

4. §4.2 三分钟主流程在真机可走；合成演示模式在模拟器/无手柄环境可走同一引擎。
5. §2.3 A 级 8 模板通过 §12.4 准确率标定（工作目标每组错误 ≤1 次、无双计），阈值冻结并有合成回归；B 级模板有明确分级标识与「建议核对」；C 级动作在 UI 与文档中明确不支持，无虚假入口。
6. 计数、组数/休息、结算修正、统计窗、导出、BLE 心率（有设备时）、音频触觉、双语、无障碍逐项有测试或真机记录；30 分钟 soak 满足 §11 通过标准（0 崩溃/ANR、窗口数恒定、内存/帧率/热达标、数据不丢）。
7. 多窗口底线：W1 + W2 + 设置 Subwindow（+ Stage HUD）真实协同，非单块平板弹窗；Y/B/Esc 返回优先级正确。
8. 隐私与权限：Manifest 与 §8.4 一致（无 INTERNET、无相机/麦克风/手眼追踪权限；BLE 权限用途清晰）；飞行模式除 BLE 外全流程可用；商店隐私问卷与 PRIVACY 口径一致。
9. 合规：产品资源/文案/物料无对标产品名与第三方 IP 词（门禁 0 命中）、无未授权素材、无医疗功效宣称；首次启动与商店简介含健康免责声明；商店物料按 §16 规格齐备且视频为真实实录。
10. 提交边界：adb 安装、真机操作、soak 佩戴、git commit/push、Vibe Lab/Devpost 提交均由用户本人执行；Agent 只产出代码/文档/脚本/测试与物料源文件。

---

## 14. 里程碑与任务分解表

### 14.1 排期定位

FitCounter 在 RANKING 排程中属**第三波（2027 Q1 矩阵补全）第 8 项**（`docs/clones/RANKING.md` 第 212 行），不与 12-19 第一波（WordSpace/TraceSpace/FocusSpace/Neon）争夺真机与人力。建议 **2026-12-20 启动**（第一波提交后），按 RANKING §3.7 的 S–M 估算 **2–4 周（约 15–20 人日）** 完成 MVP 与真机标定，2027-01 中旬锁定候选 Commit，留 2 周缓冲冲 **2027-02-01 Devpost 全球赛区**（模拟器 + 合成演示模式保证评审可走）与 Vibe Lab 首发。可由 haiku 子代理按任务卡扇出纯逻辑/测试/资产脚本，sonnet/主代理做计数算法评审与真机验收。

### 14.2 周里程碑

| 周 | 日期（建议） | 周末可验证产物 |
| --- | --- | --- |
| W1 | 12-20 – 12-26 | 建 `fitcounter-xr` 仓（MIT/CI/vibelab 校验/spatial-lint/R1001 壳）；tracking 依赖与 Manifest；`MotionModels/MotionSource/MotionResampler/SignalFilter` 纯 Kotlin + 单测；`gen_trajectories.py` 与首批夹具；**Day1 真机信号 spike 结论回写 §2.1**（需用户配合一次真机窗口） |
| W2 | 12-27 – 01-02 | `ExerciseTemplates` 16 模板 + `RepDetector` 状态机 + 对抗轨迹测试全绿；`Calibration/CountModeResolver`；`SessionEngine` 状态机 + 测试；`CalorieMath/FitStats`；`FitLogStore/Codec/CsvExport` + 测试 |
| W3 | 01-03 – 01-09 | `FitController` + StateFlow；W1 全部 UI（模板网格/配置/校准卡/训练态）；Stage HUD + CountRing/PhaseHint；Augment 胶囊；W2 统计窗与图表；设置 Subwindow；i18n 与无障碍；`CuePlayer` + `gen_cues.py` 资产；触觉桥接；BLE HR 解析与客户端（有硬件则联调） |
| W4 | 01-10 – 01-16 | 真机计数标定（§12.4，3 人×A 级模板）并冻结阈值、补回归夹具；修 bug；全量门禁与单测；30 分钟 soak + 报告；release APK + SHA-256 + 对齐校验；README/PRIVACY/THIRD_PARTY/ASSET_CREDITS 定稿；物料首版与 <3 分钟实录；锁定 Commit |
| 缓冲 | 01-17 – 01-28 | 第二轮真机/soak 回归；物料换真机截图；`vibelab.yaml` 真实字段与占位符替换（用户）；Devpost 材料（英文简介、演示视频、模拟器路径说明）；1-29/1-30 模拟提审；02-01 前由用户本人提交 |

### 14.3 任务分解表（WBS，编号即测试/验收追踪号）

| ID | 任务 | 主要产物 | 估时（人日） | 依赖 | 验收/测试 |
| --- | --- | --- | --- | --- | --- |
| T01 | 建仓与工程基线 | `fitcounter-xr`、MIT、CI、vibelab_check、spatial-lint、R1001、libs catalog | 1.0 | cloudbreath/focusspace 壳 | `assembleDebug` 绿；checker 0 FAIL |
| T02 | 真机信号 spike | §2.1 待核结论、采样率/丢样记录、拓扑结论 | 0.5（用户真机窗口） | T01、Space Pro | 报告回写 SPEC；Provider smoke 测试 |
| T03 | 运动模型与采样管线 | `MotionModels/MotionSource/MotionResampler/SignalFilter/ChannelSelector` | 2.0 | T01 | `MotionResampler/SignalFilter` 单测 |
| T04 | 合成轨迹工厂 | `TrajectorySpec`、`SyntheticTrajectories`、`gen_trajectories.py`、JSON 夹具 | 1.5 | T03 | 脚本可复现；夹具测试 |
| T05 | 模板注册表 | 16 模板、阈值、MET、双语键、分级 | 1.0 | T03 | `ExerciseTemplateRegistryTest`、i18n 键齐全 |
| T06 | 计数引擎 | `RepDetector` 状态机/滞回/置信度、`Calibration`、`CountModeResolver` | 3.0 | T04/T05 | Golden + Adversarial + Calibration 测试全绿 |
| T07 | 会话状态机 | `SessionEngine`、模型、假时钟 | 1.5 | T06 | `SessionEngineTest`/`CorrectionTest` |
| T08 | 统计与卡路里 | `CalorieMath`、`FitStats` | 1.0 | T07 | `CalorieMath/FitStats` 测试（含已知值） |
| T09 | 存储与导出 | `FitLogStore/Codec/CsvExport`、设置键 | 1.5 | T07 | Store/Codec/Csv 测试 + 仪器测试 |
| T10 | BLE 心率 | `HrClient`、`HrMeasurementParser`、权限桥 | 2.0 | T01 | Parser 单测；真机心率带联调（用户硬件） |
| T11 | 音频与触觉 | `gen_cues.py`、WAV、`CuePlayer/CueSchedule`、触觉桥 | 1.5 | T01 | 资产复现测试；仪器加载测试；连响手工 |
| T12 | Controller 与状态接线 | `FitApplication/FitController/FitState/Intents`、线程模型 | 1.5 | T03–T10 | 单例约束审查；状态一致性 |
| T13 | W1 控制台 UI | 模板网格、配置、校准卡、训练态、确认卡、Augment | 3.0 | T12 | spatial-lint 0 error；三通道手工矩阵 |
| T14 | Stage HUD | `TrainingHudStage/CountRing/PhaseHint`、Stage 拓扑 | 1.5 | T12/T13 | 演示模式全流程；真机可读性走查 |
| T15 | W2 统计窗 | `StatsWindow/StatsCharts`、月历/分布/列表 | 1.5 | T08/T09/T12 | 数据同次刷新；开关 30 次窗口恒定 |
| T16 | 设置/无障碍/双语 | Subwindow、i18n、令牌、高对比/大字号/减动效 | 1.5 | T13 | `I18nCompletenessTest`；截图回归 |
| T17 | 门禁与许可卫生 | ip-gate/zero-leak/verify-licenses、THIRD_PARTY/NOTICE、PRIVACY | 1.0 | 全部 | 三门禁通过；占位符清单交用户 |
| T18 | 真机标定与回归 | 准确率矩阵、阈值冻结、脱敏轨迹夹具 | 2.0（含用户佩戴） | T13–T16、T02 | §12.4 矩阵记录；新增回归用例 |
| T19 | Soak 与性能 | 30 分钟脚本执行、采样、报告、修 bug | 2.0 | T18 | §11 通过标准全部满足 |
| T20 | 物料与提交包 | 图标/海报/详情图/视频、vibelab.yaml、Devpost 材料、README 定稿 | 2.0 | T19 | §16 规格逐项；用户本人提交 |

合计约 31 人日（含真机标定/soak/物料与缓冲），纯开发核心约 15–20 人日，与 RANKING「2–4 周」口径一致；haiku 扇出可压缩日历时间，关键算法（T06）与真机标定（T18/T19）由主代理/用户把关。

---

## 15. 风险与对策

| # | 风险 | 概率 | 影响 | 对策 / 验证 |
| --- | --- | --- | --- | --- |
| R1 | **计数不准**：6DoF 端点信号受佩戴松紧、动作幅度个体差异、手柄遮挡/IMU 预测影响，真机漏计/重计——这是产品成败点，也是对标品最大差评簇（判定 miss/回退） | 高 | 高 | 合成轨迹黄金测试先锁算法；自适应阈值 + 滞回 + 不应期 + 置信度；首次校准；手动修正；§2.3 如实分级，A 级才承诺自动、B 级标「建议核对」；T18 三人标定冻结阈值并把脱敏轨迹转回归；验收阈值写进 §13 |
| R2 | **Shared Space 下 Provider 位姿流不可用或频率不足**（文档把 ControllerTrackingProvider 列在 Full Space 节，harness 注释称两种拓扑均可） | 中 | 高 | T02 Day1 spike 优先闭环；架构上计数源与表面解耦，训练主路径进 Stage（harness 已验证同构拓扑）；W1 面板模式与演示模式作为降级；若 SDK 要求额外权限则最小声明并更新隐私文档 |
| R3 | **用户没有手柄**（官方手柄 ¥699 单独配售，`docs/CONTROLLERS_AND_TRACKERS.md` §1） | 高 | 中 | 不假设手柄：UI 全通道等价；HMD_ONLY 模板集（深蹲/开合跳/踏步/俯卧撑/卷腹/平板）；MANUAL 大按钮与 `K` 键；模板卡明确通道要求；无手柄也能完成核心打卡 |
| R4 | **运动安全事故**：大幅度动作撞到墙/家具、手柄打到头显或人（对标评论有手背打青、戳手指、打飞界面） | 中 | 高 | 首次安全提示卡 + 2 m 空间要求；训练前朝向校准与固定前方（免费，不做方向锁定付费）；推举/出拳模板给「勿过头/注意周围」提示；Stage 深色 HUD 不遮挡环境感知（MVP 全沉浸 HUD 克制布局；MR 透视档列二期）；健康免责声明；soak 真人佩戴记录 |
| R5 | **健康/医疗合规与审核风险**：健身计数涉及卡路里、运动效果表述，易被理解为医疗/减肥承诺；Vibe Lab/商店内容准则对健康类有要求 | 中 | 高 | 全程「计数/记录工具」定位；不宣称减肥/治疗/康复；卡路里标估算与公式；首次启动免责卡 + PRIVACY + 商店简介免责；不提供伤病方案；`check-ip-gate` 与文案审查；`{{发行主体}}` 等主体信息由用户补齐后再提交 |
| R6 | **BLE 心率碎片化**：心率带协议兼容、Android 16 蓝牙权限/后台限制、GATT 解析差异 | 中 | 中 | 心率是可选增强而非核心；解析器 JVM 字节测试覆盖标志位；真机至少一条标准带联调；权限拒绝/无设备/断连全部静默降级；不引入第三方 BLE 库以控制许可与体积 |
| R7 | **排期与并行竞争**：本项目排在 12-19 第一波之后，但工作流可能提前扇出；真机测期 12-04–12-18 已被第一波占用 | 中 | 中 | W1 的 T02 spike 可借 12 月真机窗口或等 12-20 后；纯逻辑/测试/资产（T03–T09、T11）不依赖真机可先行；Devpost 2-01 截止留 2 周缓冲；不插入 v1.1 项 |
| R8 | **评审环境无真机/无手柄**（Devpost 模拟器 + pico-cli） | 中 | 中 | 合成轨迹演示模式是一等功能（不是测试桩）：W1 一键开关驱动真实引擎与 HUD；README 写模拟器评审路径；演示视频前 15 秒展示；模拟器若不支持 Spatial tracking 也不影响演示源 |
| R9 | **素材/许可/品牌瑕疵**：误带对标名称/IP 词、音频许可不清、PICO SDK 二进制误入库、vendored helper 未保留声明 | 低 | 中 | 全部音频脚本合成并可复现；图标原创/自绘/PicoIcons；`check-ip-gate` 含健身对标与第三方 IP 词表；`verify-licenses` + `.gitignore` 排除 `*.aar`；vendored 文件头 + THIRD_PARTY_NOTICES；zero-leak 全仓 |
| R10 | **数据损坏/丢失**（高频写会话、运动中杀进程） | 低 | 高 | 原子写 + bak + corrupt 隔离 + 组级草稿 + onStop 落盘；Store 测试与损坏演练；`allowBackup=false` 但应用内可导出 CSV/JSON 作为用户自有备份 |
| R11 | **30 分钟运动 soak 的设备热/帧率与真人疲劳** | 中 | 中 | 纯 2D HUD + 轻量管线预算余量充足（§10）；每 5 分钟采样；提供减动效/大字号；soak 循环含合成轮降低真人负担；热限流即降粒子/刷新频率 |
| R12 | **子代理扇出质量**：计数逻辑被写成 UI 状态、阈值硬编码、测试用真实时间导致 flaky | 中 | 中 | 所有计数/会话/统计必须在纯 Kotlin domain 且 Clock 注入；任务卡按 §12 测试类拆分；合并前全量单测 + 门禁；T06 关键算法由主代理评审；合成轨迹固定种子 |
| R13 | **与矩阵边界漂移**：顺手合并 FocusSpace 呼吸/云息状态机、复制过多代码、品牌/包名混淆 | 低 | 中 | §6.2 冻结复用清单（仅触觉 helper 与工具脚本 vendoring；呼吸引导 v1.1 再按 FocusSpace §5.4 模式处理）；包名 `io.github.boulea7.fitcounter`、品牌 FitCounter；产品资源不得出现其他产品业务文案 |

### 15.1 健康与安全免责声明（必须出现在首次启动卡、设置「关于」、`PRIVACY.md` 与商店简介）

> FitCounter 是运动计数与记录工具，不是医疗设备，不提供医疗诊断、治疗或康复建议。应用中的卡路里数值基于 MET 公式与你填写的体重估算，存在个体差异，不应作为饮食或医疗依据。开始新的运动计划或显著增加运动量前，尤其如果你有心血管疾病、关节损伤、孕期或其他健康状况，请咨询合格的医生或专业教练。运动时请确保周围环境安全、留有足够空间（建议至少 2 米 × 2 米无障碍物），佩戴好头显并留意系统边界；如出现头晕、胸痛、呼吸困难、关节疼痛或其他不适，请立即停止运动并在必要时寻求医疗帮助。计数结果可能因设备追踪、动作幅度与佩戴方式产生误差，请以自身感受和实际情况为准，并可在结算时手动修正。

该声明为原创中性文案，不引用任何第三方机构名称或认证；商店分类建议「健康健身 / 工具」，不勾选医疗相关类目（以当期商店类目为准，**待核**）。

---

## 16. 上架物料与商店文案

规格基准复用矩阵已核验的 Vibe Lab 物料硬规格（`/Users/ln/Developer/Personal/cloudbreath-xr/docs/VIBELAB_RULES.md` §5.1；`/Users/ln/Developer/Personal/cloudbreath-xr/tools/vibelab_rules.json`，2026-12-04 读取：CLI 路线 `app.tags` 去重后恰好 1 个官方预设键、Web 表单可多选 ≤10 个自定义标签每个 ≤10 字符）与 PXRC-R1001 图标规范；物料管线复用 cloudbreath `tools/make_icon.py`/`make_poster.py`（Pillow + 仓内 `tools/fonts/NotoSansSC-VF.ttf`，Noto Sans SC 为 SIL OFL 1.1），替换为 FitCounter 原创品牌源（§1.3 色板：石墨 `#121417`、能量橙 `#FF7A1A`、活力青 `#2DD4BF`）。

### 16.1 物料交付物（`store/`）

| 物料 | 硬规格 | FitCounter 交付物 | 时点 |
| --- | --- | --- | --- |
| Vibe Lab 图标 `app.icon` | JPG/PNG 精确 1024×1024、≤4 MB、sRGB、去 EXIF | `store/icon-1024.jpg`：原创计数环 + 波形/双柄轨迹抽象标记（能量橙环 + 石墨底），不含任何对标 App 元素 | W4 脚本产出并校验 |
| 宽海报 `app.landscape`（必填） | JPG 精确 2560×1440、≤5 MB | `store/poster-2560x1440.jpg`：深色训练仪表盘 + 大号计数环名场面 + 3–6 字大标题（如「动一下，就数到」）；标题高 ≥ 画面 6%；右下留平台 UI 安全区 | W4 首版，缓冲期换真机 Stage 截图重渲染 |
| 方海报 | JPG 1024×1024、≤5 MB | `store/square-poster-1024.jpg` | 缓冲期 |
| 详情图 `app.detail_images`（1–7 张） | JPG/PNG 精确 2560×1440、单张 ≤5 MB | ≥1 张真机截图；建议 3 张叙事：①Stage 深蹲计数 + 音/触觉钩子 ②W1 模板库与校准 ③W2 统计双窗 + 心率；脚本 mock 仅占位，提交前换真机截图 | W4 采集，提交前冻结 |
| 实录视频 | MP4 H.264 1080p/1440p、单个 ≤500 MB、≤3 个；<3 分钟真实实录、前 3 秒无片头、严禁 AI 概念片 | `store/fitcounter-demo.mp4`：前 15 秒固定「选深蹲→10 秒校准→Stage 一次计数（音+触觉+环）→连做 12 次→组完成→W2 曲线」；另录合成演示模式片段供评审；配乐只用自合成 cue | 缓冲期用户录屏剪辑 |
| 包内 R1001 图标 | PXRC-Package-R1001 三层 1024 PNG + SDF 掩码 + `icon.3d.list`/`icon.sdf.list` | `res/drawable/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`、`mipmap-xxxhdpi/ic_spatial_launcher.png`、`values/drawables_3d.xml`（数组顺序 `[layer_2, layer_1, layer_0]`）；`make_icon.py --check` 过红线 | T01 随壳，W4 换品牌重生成 |
| 隐私政策 | 简体中文可正常打开、与问卷一致 | `PRIVACY.md`（§8.4），占位符 `{{发行主体}}`/`{{联系邮箱}}`/`{{隐私政策网址}}` 由用户替换 | W4 定稿 |

### 16.2 `vibelab.yaml` 与商店文案要点（提交前填真实值）

- `app.name`：`FitCounter 健身计数`（≤50 字符；赛事前缀不放名称）。`app.slogan` ≤80 字符，拟「只用头部与手柄 6DoF 自动数次数：深蹲、弯举、出拳、开合跳，组数休息、卡路里与历史曲线全离线。」
- `app.description` ≤1000 字符，首行按团队既定口径放 `【PICO Space Program 参赛作品】`（Devpost 全球赛区材料另用英文，不含该前缀要求，以当期规则为准）；正文覆盖 16 模板与分级、自动计数原理（6DoF 周期检测、合成轨迹测试）、组数/休息/修正、MET 估算与免责、可选 BLE 心率、W1+W2+Stage 多表面、三通道、MIT 开源与离线隐私；**不出现**对标产品名、第三方课程/IP 名、医疗承诺、联系方式（联系方式走 `{{联系邮箱}}` 字段）。
- 标签：CLI 路线 `app.tags` 恰好 1 个官方预设键，从 `vibelab_rules.json` 枚举选最贴近健康生活的 `vibelab_server_vibe_app_tag_social_lifestyle`（社交生活；字典无「健康/健身」专键，12-17/提交前对照当期枚举复核）；Web 表单路线可加自定义标签 `健身`、`计数`、`运动`（每个 ≤10 字符）。
- `build.repo_url: https://github.com/Boulea7/fitcounter-xr`、`repo_visibility: public`、`tech_stack: android_spatial`；`ai_tool: "Claude Code"`，`ai_model` 按实际生产链如实填写（工作流以 Haiku 扇出为主、关键步骤 Sonnet/主代理评审）。
- `build.features` 只勾真机已验证且有降级的能力：`controller_support`（手柄/键盘等价；计数本身消费手柄 6DoF 位姿）；**不勾** `hand_tracking`/`eye_tracking`（App 不申请手眼追踪权限、不读关节/眼动数据；UI hover 由系统输入链提供）；BLE 心率不作为平台 feature 枚举项，在描述中说明。
- 团队扩展段：`working_dir: "."`（仓库根即 Gradle 根、单 Application module）、`command: "./gradlew assembleRelease"`、`apk_path: "app/build/outputs/apk/release/app-release-unsigned.apk"`、`abi: ["arm64-v8a"]`、`min_sdk: 32`、`compile_sdk: 35`、`target_sdk: 35`、`page_size_kb: 16`、`spatial.sdk: "com.pico.spatial:bom:6.3.4"`、`icon_spec: "PXRC-Package-R1001"`、`experimental_api: true`、`containers: [{id:"MainPlanarWindow",form:"planar"},{id:"fit_stats",form:"planar"},{id:"fit_session_stage",form:"stage"}]`。
- 商店主体与法务字段：发行主体 `{{发行主体}}`、联系邮箱 `{{联系邮箱}}`、隐私政策网址 `{{隐私政策网址}}`；若未来收费，按 RANKING §4 商业化原则优先买断 + 退款标注或「开源核心 + 原创内容包/赞助」，不做不可退 IAP；付费上架才接 PICO Entitlement Check 并用适配器隔离专有 SDK。

### 16.3 提交前总检查

- [ ] 第 13 章 10 条 DoD 全部满足；`vibelab_check.py` + 三门禁 + 全量单测/soak 报告归档。
- [ ] 物料逐项过 §16.1 规格；图片 sRGB/去 EXIF/体积；视频真实实录、前 3 秒无片头、配乐为自合成。
- [ ] GitHub 公开仓 LICENSE/NOTICE/PRIVACY/README/CI 齐备；zero-leak 扫描无序列号/IP/密钥/个人信息；占位符全部替换。
- [ ] 锁定 40 位 Commit SHA 与 APK SHA-256；Devpost 材料含模拟器 + 合成演示评审路径与英文说明。
- [ ] 提交由用户本人在 2027-02-01 12:00 PT 截止前完成（中国区 Vibe Lab 可在 W4 后先行发布 Early Access，时间由用户决定）；Agent 不运行 adb、不 commit、不 push、不代提交。

---

## 17. 参考来源（核验记录）

**仓内文档与示例（绝对/相对路径，2026-12-04 读取）**

- `docs/clones/RANKING.md`：第 44 行总表 fitcounter 行（#7，3.85）；§3.7（第 119–126 行）评分依据、差评主题、技术积木与 MVP 一句话；§4 第 212 行第三波排期；§5.1/§5.2 许可与品牌红线；§5.4 可复用自有资产。
- `docs/clones/focusspace-SPEC.md`：本规格的章节粒度、Spatial Compose 壳/多窗/双语/无障碍/soak/门禁/物料写法模板（v0.1，2026-12-04）。
- `docs/research/claude-sweep/pico-store-clones.md`：商店数据方法、退款机制（IAP/DLC 不退）、PICO 商店接口配方、赛事时间线与开源范式（第 21、214、216、242 行等）。
- `docs/CONTROLLERS_AND_TRACKERS.md`：Space Controller 规格与「不可假设手柄」（§1）、OpenXR Action 与 Kotlin `ControllerTrackingProvider` 用法（§3.1）、HyperSense 50–500 Hz 频段表与触觉四红线（§4）、Motion Tracker 200 Hz/24 关节/迈步 >98–99%/校准与漂移（§1.2、§5）、五层输入降级与视锥人体工学（§6）。
- `docs/CONTROLLER_COMPAT_MATRIX.md`：B3110/PICO OS 6.3.0/Android 16 基线（文首）、PICO 手柄虚拟节点实测（§2.1）、Y/B 默认 Back 拦截（§6 坑 6）、证据分级与脱敏口径。
- `docs/CONTESTS_AND_AWARDS.md`：中国区 2026-12-19 09:00 截止、真机测期 12-04–12-18、奖金池 ¥462,400 + 6 台 Space Pro、多窗口基本要求、30 分钟红线、开源加分（第 15、48–50 行）；全球 Devpost 2027-02-01 12:00 PT、$50k、模拟器 + pico-cli（第 16 行）；满分准则第 1/7/9 条（第 111、117、119 行）。
- `docs/SM8850P_OFFLINE_BENCHMARKS.md`：MemTotal 15,770,192 kB、Shared Space `MemAvailable ~4.25 GB`、thermal 采样约束（经 FocusSpace SPEC §8 引用）。
- `examples/controller-tracker-harness/`（本 worktree）：`Main.kt`（DefaultWindowContainer + Stage 同构拓扑）、`app/src/main/AndroidManifest.xml`（权限/R1001/容器 meta）、`gradle/libs.versions.toml` 与 `app/build.gradle.kts`（BOM 6.3.4 与 `ui.tracking` 坐标）、`spatial/HardwareTelemetryBridge.kt`（Provider 创建与监听/pose 映射/release）、`spatial/HarnessController.kt`（dataFlow 收集、Hz 统计、合成预览轨迹）、`model/HarnessModels.kt`（`ControllerSideSnapshot.position/rotation`）、`README.md`（能力与真机验收）。
- `/Users/ln/Developer/Personal/pico-space-pro-kit/examples/tracing-table/`（主检出，只读参考）：`app/src/main/kotlin/dev/spacepro/tracing/TraceTracking.kt`（`HMDTrackingProvider`/`HMDTrackingData`、300 ms 新鲜度、AtomicReference）、`app/src/test/kotlin/dev/spacepro/tracing/TraceGeometryTest.kt`（纯 Kotlin 几何 JVM 测试范式）。
- `/Users/ln/Developer/Personal/cloudbreath-xr/`：`LICENSE`（MIT, Copyright (c) 2026 Boulea7）、`docs/VIBELAB_RULES.md`（物料/仓库/内容合规）、`tools/vibelab_rules.json`（标签枚举与 yaml Schema）、`app/src/main/kotlin/io/github/boulea7/cloudbreath/spatial/SpatialHapticFeedback.kt`（待 vendoring helper）。
- 工具链：`/Users/ln/.local/bin/spacepro xr soak-test --help`（2026-12-04 核验参数与默认值）；`tools/spatial-lint/`；`scripts/zero-leak-audit.sh`；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/LICENSE`（MIT）。

**调研留档（2026-12-04 商店抓取，`/tmp` 可能被清理；持久结论已沉淀于 RANKING）**

- `/tmp/claude-takeover/pico-sweep2/summary.json`：健身应用价格/版本/包体/评论总数（`sport_allinone` ¥79.9/6111/v1.9.5；`fit_bodycombat` ¥99.9/1514/v1.10.57；`fit_chaoran` 免费/2588/v2.1.0.0；`fit_laimeidance` ¥99.9/87/v1.5.0；`fit_touhao` ¥89.9/137/v0.6.41；`fit_spaceplan` ¥32.3/4）。
- `/tmp/claude-takeover/pico-sweep2/digest-features.txt`：各应用商店官方描述（多合一 13 项运动清单第 344–351 行；莱美 BODYCOMBAT 第 29–36 行；超燃一刻第 38–43 行；莱美舞蹈「支持 PICO 动作传感器」第 46–60 行；头号健身王第 69–75 行）。
- `/tmp/claude-takeover/pico-sweep2/digest-comments.txt`：公开评论主题归纳（头号健身王第 263–326 行；莱美搏击第 331–545 行；莱美舞蹈第 547–611 行；超燃一刻第 613–780 行；多合一运动第 802–861 行）；只归纳主题，不披露昵称。
- `/tmp/claude-takeover/pico-sweep2/web/vrdb-yurworld.html`：YUR World VRDB 页（canonical `https://vrdb.app/game/yur-world/4934438749954674`；`AggregateRating ratingValue=3.0 ratingCount=43 reviewCount=21`、免费、虚拟手表深蹲计数/卡路里描述）。

**公开网页 / API（2026-12-04 核验）**

- OpenTracks 许可证：`gh api repos/OpenTracksApp/OpenTracks/license` → `spdx_id=Apache-2.0`；仓库 `https://github.com/OpenTracksApp/OpenTracks`。
- Bluetooth Heart Rate Service：规范页 `https://www.bluetooth.com/specifications/specs/heart-rate-service-1-0/`（HTTP 200）；UUID 机器可读核验 `https://raw.githubusercontent.com/NordicSemiconductor/bluetooth-numbers-database/master/v1/service_uuids.json`（`180D` Heart Rate, source `gss`）与 `.../v1/characteristic_uuids.json`（`2A37` Heart Rate Measurement）。
- MET 参考：Compendium of Physical Activities `https://pacompendium.com/`（HTTP 200）；卡路里换算公式为运动生理学常用 ACSM 口径，代码注释标注。
- PICO 开发者协议与 Spatial SDK 文档入口：`https://developer-cn.picoxr.com/agreement/`、`https://developer-cn.picoxr.com/document/spatial-sdk/`（SDK 6.3.4 API 以本机依赖 AAR 与仓内示例实际调用为准）。
- 赛事官网：中国区 `https://spaceprogram-cn.picoxr.com/`；全球 `https://pico-space-program.devpost.com/`（赛程数字以 `docs/CONTESTS_AND_AWARDS.md` 2026-12-04 摘录为准，提交前对照当期页面复核）。

> 本文件第 1–17 章共同构成 FitCounter 的产品、计数方案、交互、数据、测试、验收与提交依据。实现阶段如发现 Spatial SDK 6.3.4 真机行为与本文描述有出入（重点：§2.1 不声明感知权限时 HMD/Controller `dataFlow` 在 Planar/Stage 两拓扑的频率与可用性、俯/躺姿下 HMD 追踪稳定性、各动作阈值与真机准确率、BLE 心率带兼容、PICO OS 6 中文 TTS 可用性），以 Space Pro 真机验证过的能力为准，先回写本文再改代码。文中所有标注「待核」的常量与结论，在 T02/T18 真机闸门关闭前不得作为对外宣传的准确率承诺。
