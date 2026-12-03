# FocusSpace 专注舱 — 产品与交互规格（SPEC）

> 版本：v0.1（2026-12-04）。本文件为完整规格，共 15 章：摘要、1 产品目标与对标、2 MVP 功能清单（18 项）、3 屏幕与眼手交互流程、4 多窗口方案、5 架构、6 依赖与许可证表、7 数据与隐私、8 性能预算、9 30 分钟 Soak 方案、10 测试计划、11 里程碑、12 风险与对策、13 开源许可证选择、14 上架物料清单、15 参考来源。
> 状态：实现基线候选。代码实现与本文冲突时，先改本文再改代码。
> 选题依据：`docs/clones/RANKING.md` 第 2 名 `focusspace`（加权 4.65）；调研底稿为 `docs/research/claude-sweep/pico-store-clones.md` 与 W30 薄功能工具集群（42 个 PICO 应用：远程桌面/录屏/番茄钟/冥想/钢琴/健身计数/3D 相框/拼图）专项结论，要点固化于 RANKING §3.2。与 TraceSpace（第 1 名）、SpatialFiles（第 3 名）并行立规格，互相无代码依赖。
> 目标平台：PICO Space Pro（B3110 / PICO OS 6 / Android 16，SM8850P），PICO Spatial SDK 6.3.4（Kotlin Spatial Compose，Kotlin 2.1.20 / AGP 8.13.2 / Gradle 8.13）；输入以「系统眼动 hover + 裸手捏合」为主，手柄射线与物理键盘为等价通道；本产品不申请眼动/手部追踪运行时权限（面板激活走系统输入链）。
> 新建产品仓：`/Users/ln/Developer/Personal/focusspace-xr`；GitHub `https://github.com/Boulea7/focusspace-xr`；包名 `io.github.boulea7.focusspace`；桌面标签：**专注舱**（品牌名 FocusSpace）。
> 开源许可：产品代码与原创素材 **MIT**（与已完成的云息 Cloudbreath 一致，可直接复制其 MIT 呼吸内核与触觉/音频 helper 并保留版权声明）；第三方依赖与素材许可见第 6 章。
> 赛事与分发：PICO Space Program 中国区提交截止 **2026-12-19 09:00（UTC+8）**；Vibe Lab 规则「一个仓库只放一个应用、仓库根即 Gradle 根、工程内只有一个 Application module」（`/Users/ln/Developer/Personal/cloudbreath-xr/docs/VIBELAB_RULES.md` R4/R6），云端 JDK 17、依赖只走公开 Maven 与 PICO Volcengine 仓库。
> 干净室纪律：只使用公开商店数据、公开评论归纳、官方文档与 GitHub LICENSE 原文做功能层面分析；不反编译商业 APK，不复制任何对标应用的代码、素材、图标、文案或名称；对标产品名仅出现在本规格的功能对比表中。

---

## 摘要

FocusSpace 是一款**离线可用、无账号、无数据收集的 PICO 空间专注工具**：以番茄钟（25/5、50/10 预设与 1–120 分钟自定义）和每 4 个专注块一次的长休为骨架，叠加可任意叠加混音的多轨白噪音景（雨、林鸟、风、白噪、棕噪），并把中文手机端已被亿级验证的「电子木鱼」做成主面板里最大的可交互件——注视木鱼捏合即敲击，每次给出合成木鱼声、回弹与暖金光效、短触觉和计数，带 2 秒连击与当日/累计统计；独立第二窗口展示今日专注分钟、番茄数、连续天数、木鱼敲击、近 7 天柱状图与月历打卡。番茄间隔的休息环节提供可选呼吸引导，**复用已完成产品云息 Cloudbreath 的呼吸领域核心**（三种节律的纯 Kotlin 时序数学与包络函数），但 FocusSpace 是独立仓库、独立应用，不与云息合并（第 5.4 节给出复制模块还是抽共享库、是否合并的完整论证与明确建议）。产品对标 PICO 商店里 ¥3.9–39.9 的同质化冥想/白噪音/计时小应用（差评集中在「全景视频冒充内容」「一张贴图」「进不去/手柄消失」「木鱼拿不起来」）与 TRIPP 一类订阅冥想产品，只做功能对比；对策是原生 Spatial Compose 多窗、眼手/手柄/键盘三通道、真实闭环的计时/混音/敲击、CC0 与自合成音频、MIT 开源和 30 分钟稳定证据。

---

## 1. 产品目标与对标的付费应用

### 1.1 要解决的问题

1. **PICO 中国区没有可用的番茄钟/专注计时**：RANKING §3.2 记录 14 个计时类关键词在 PICO 国区商店零相关命中；VRDB 上 Quest 平台「Pomodoro」0 款，Vision Pro 仅有 16 款 $0.99 的僵尸计时器矩阵（停更、单面板、无统计）。专注计时是手机端常青品类，在空间平台是明确空位。
2. **现有冥想/放松付费品完成度与定价错配**：国区 10+ 款冥想放松应用口碑极差（推荐率 14%–65%），核心交付退化为全景视频或静态贴图，并有首启崩溃、手柄消失、无法操作的事故；价格 ¥3.9–39.9，且小工具付费的退款信任差（见 `pico-store-clones.md` 第四节退款机制）。
3. **电子木鱼的空间化需求外溢但供给粗糙**：电子木鱼在中文手机端是亿级 meme 品类；PICO 国区唯一直接对标「非同梵响」（¥3.9，4 评）有 1 星「木鱼为什么拿不起来」和长 5 星求加音色、优化敲击、增加计数。木鱼的捏合敲击 + 光效 + 触觉是天然的空间手部交互，也是参赛演示里最容易被评委一眼看懂的名场面。
4. **矩阵与赛事要求**：大赛评分明确「多窗口是基本要求」，开源/可二次开发额外加分；FocusSpace 是 RANKING 排第 2 的 S 级（1–2 周）纯面板项目，与云息共用已验证的 Spatial Compose 壳、与 WordSpace 共用双语/持久化/无障碍模式，12-19 可交付。

### 1.2 对标产品功能与口碑事实（2026-12-04 调研口径）

下表只归纳功能形态、价格与公开差评主题，不复制对方任何资产；事实来源为 `docs/clones/RANKING.md` §3.2、`docs/research/claude-sweep/pico-store-clones.md`（当日解析商店 `_ROUTER_DATA`、评论接口与 VRDB）。

| 对标（仅功能对标） | 价格 / 评分与状态 | 用户差评要点（公开评论归纳，不披露昵称） | FocusSpace 的硬性功能对策 |
| --- | --- | --- | --- |
| 冥想VR（五悟，PICO 国区） | 7 评，推荐率 14% | 三条使用时长约 0.1 小时的一星均为「动不了 / 手柄消失 / 进不去」 | 原生 Spatial Compose + PICO design 控件；眼手/手柄/键盘三通道等价；冷启动 ≤3 s；30 分钟 soak 崩溃门禁（第 9 章） |
| 好心情冥想 | ¥39.9；7 评，推荐率 57% | 「全是全景视频，和介绍天差地别」 | 不做全景视频包装；计时、多轨混音、木鱼敲击都是真实可操作功能；无视频大包，APK 目标 ≤ 60 MB |
| 宁静心屿 | ¥11.9；包体约 2.13 GB | 被评「就是一张图」 | 音频总量 < 3 MB（CC0 循环 + 脚本合成噪声/木鱼音），界面为实时 Compose；包体目标 ≤ 40 MB |
| 华夏 VR 放松 | 17 评，推荐率 65%；停更于 2023 | 长期不更新、内容与交互陈旧 | MIT 开源仓；商店评论 → GitHub issue → 版本说明闭环；设置与统计本地持久化、无服务依赖 |
| 非同梵响（电子木鱼，PICO 国区） | ¥3.9；仅 4 评 | 1 星「木鱼为什么拿不起来」；长 5 星求加音色、优化敲击手感、增加计数 | 木鱼是主面板最大交互件：注视 hover + 捏合即敲，回弹/光环/触觉/合成音/计数/连击每次一致；3 种音色；当日与累计计数进统计窗 |
| PICO 计时/番茄钟品类 | 14 个计时关键词零相关命中；Quest Pomodoro 0 款；Vision Pro 16 款 $0.99 计时器 | 手机/平板 UI 拉伸、单面板、停更、无统计 | 番茄轮次状态机 + 轮次长休 + 统计双窗 + 声景/木鱼组合；原生双窗满足大赛多窗口要求 |
| TRIPP（国际 VR 冥想代表） | 4.1/2330 评；订阅制 | 全沉浸 3D 世界 + 引导课程，重内容、重订阅、加载重 | 不做课程/订阅/全沉浸世界；Shared Space 面板与真实房间并存、秒开、免费开源；呼吸仅为番茄间隔可选环节并复用云息内核 |
| Guided Meditation VR / ZenVR / Flowborne | $9.99（3.9/266 评）/ $39.99（4.8）/ 4.6 | 付费内容包、呼吸与生物反馈有门槛 | 覆盖节律呼吸 + 可混音声景 + 打卡统计基础盘；不做硬件生物反馈；节律数学与云息同款且带 JVM 测试 |
| 手机端番茄/白噪/木鱼 App（Forest、潮汐、Noice 等，形态参照） | 免费 + 订阅，亿级用户 | 需手持或放置手机；计时、混音、木鱼体验分散在不同 App | 一个空间面板内完成计时 + 多轨声景 + 木鱼 + 统计；Noice（`trynoice/android-app`，GPL-3.0）只参考混音交互思路，**严禁拷代码**（RANKING §5.1 红线） |

**功能等价清单（评委可对照付费品逐项验证）**：番茄预设与自定义时长、开始/暂停/继续/放弃/跳过、专注轮次与长休、阶段提示音与触觉、多轨白噪音独立开关与音量任意混音、木鱼捏合敲击（声/光/触觉/计数/连击/三音色/大小缩放）、当日与历史统计（专注分钟、番茄数、连续天数、木鱼数、7 日图、月历、最近记录）、休息间隔可选呼吸引导（三种节律）、主窗 + 统计窗 + 设置 Subwindow + 状态胶囊、中英双语即时切换、全离线无权限膨胀、30 分钟连续运行。

### 1.3 设计基调与内容边界

- 与 TraceSpace 的「宣纸 + 墨绿」、云息的「柔白云团 + 云蓝」区分：FocusSpace 是**夜间书桌 + 暖灯**的「专注舱」语言——深靛舱体玻璃（默认深色，`#141D33` 系半透明）承载倒计时环与图表，正文 `#F2F5FF`；专注主色青蓝 `#5B8CFF`；木鱼与敲击光效用暖木琥珀 `#C98A4B`、暖金 `#FFC46B`；完成态松绿 `#4FA98A`。色值在 Day8 真机对比度走查后冻结进 `FocusTokens`，并提供「实底高对比」面板开关。
- 少按钮、强状态：计时主流程屏幕上只有一个主操作（开始/暂停）加阶段信息；木鱼常驻面板下半部、任何阶段都可敲；配置收进分段控件与滑块组。所有用户可见文案走双语键表，不用 emoji 当图标（木鱼、音符、图表用自绘 VectorDrawable/Canvas 或 PicoIcons）。
- 反馈克制：视线扫过控件零震动；仅木鱼敲击、计时阶段切换、会话完成给 ≤20 ms 短触觉（复用云息 `SpatialHapticFeedback`，无运行时环境 try/catch 静默，设置可关）；音效全部为本地 CC0 资产或脚本/代码合成。
- **内容合规边界**：木鱼定位为减压玩具与计数工具，不出现经文、法事、宗教符号或宗教化文案；浮动反馈只用「+1」「连击 xN」等中性游戏化语言。这与 Vibe Lab《中国大陆应用内容准则》对邪教封建迷信内容的边界一致（`cloudbreath-xr/docs/VIBELAB_RULES.md` §7.4），也与国区已上架的电子木鱼品类口径一致。

---

## 2. MVP 功能清单（v1.0 参赛版，18 项）

> 每项编号即实现任务与测试追踪号，每项给一句验收标准；范围冻结到 2026-12-19 提交锁定。2.2 节为明确不做，参赛版不得留半成品入口。

### 2.1 必须交付

1. **新仓与工程基线**：新建 `focusspace-xr`（MIT LICENSE、README、`vibelab.yaml`、`tools/vibelab_check.py`），包名 `io.github.boulea7.focusspace`，Kotlin 2.1.20 + AGP 8.13.2 + Gradle 8.13，本地 JDK 21 / 云构建 JDK 17，compileSdk/targetSdk 35、minSdk 32、仅 `arm64-v8a`、16 KB 页对齐、R1001 三层图标；验收：`./gradlew testDebugUnitTest assembleDebug assembleRelease` 全绿，`python3 -I tools/vibelab_check.py` 无 FAIL，Space Pro 可安装/启动/退出/恢复，冷启动到主面板可交互 ≤ 3 s。
2. **应用级单一控制器**：`FocusApplication` 持有进程级 `FocusController`（`StateFlow<FocusState>`），统一管理计时会话、轮次、声景混音、木鱼计数、统计仓库与设置；W1 主窗、W2 统计窗、设置 Subwindow、Augment 胶囊全部收集同一实例、只发 intent；验收：在任一表面操作后其余表面状态同次重组更新，代码中不存在第二个持有计时/计数状态的 Composable 或单例。
3. **番茄钟引擎（纯 Kotlin 状态机）**：预设 `25/5`、`50/10`，自定义专注 1–120 分钟、短休 1–30 分钟；每 4 个专注块进入长休（默认 15 分钟，轮数 2/4/6 可选）；支持开始/暂停/继续/放弃/跳过；倒计时以「运行截止时间戳 + 暂停剩余」计算，暂停与进程 tick 间隙都不丢时间；验收：`PomodoroEngineTest` 用假时钟覆盖 25:00 自然完成、暂停冻结、恢复续算、模拟后台 10 分钟大 tick、轮次 1→4→长休切换、自定义值 clamp，全部通过。
4. **计时呈现与阶段反馈**：主面板大号 `mm:ss` + Canvas 环形进度（环进度是引擎时间的纯函数，无独立动画时钟）、阶段文案（专注/短休/长休）、当前轮次 `第 n/4 轮`；阶段切换播一次轻铃（复用云息 CC0 `cue_bell.ogg`）并给一次短触觉；验收：单测锁定剩余时间格式与环进度端点；真机走查阶段切换时文字、声音、触觉、环状态四者一致，暂停后环与数字冻结不跳变。
5. **会话落账与统计模型**：每个自然完成的专注块写一条 `FocusSession`（本地日期键、起止 epoch、计划分钟、实际专注秒、是否自然完成、轮次序号、当时声景通道组合、该段木鱼敲击数）；提前结束且实际 ≥ 60 s 计一个专注段（沿用云息 60 s 点亮规则），不足 60 s 只留记录不计分钟；休息段单独记录不计专注；验收：`FocusLogStore` 原子写（tmp+fsync+rename+`.bak`）、主备皆坏隔离为 `.corrupt-*` 并以空库启动；`am force-stop` 后记录不丢；codec 往返单测通过。
6. **多轨声景混音器**：5 个通道——雨、林鸟、风（复制云息已登记的 3 条 CC0 ogg）、白噪、棕噪（仓内 `tools/gen_audio.py` 固定种子离线生成无缝循环 WAV，本项目原创 MIT）；每通道独立开关与 0–100 音量，任意叠加；各通道 `MediaPlayer` 循环、启动 800 ms 淡入、暂停保留位置、恢复淡入、退出释放；通道组合与音量持久化；验收：手动 + 设备日志验证 5 通道同时播放、独立音量、叠加无爆音、循环无明显接缝；30 分钟 soak 后 `MediaPlayer` 实例与文件句柄无泄漏；`ASSET_CREDITS.md` 与实际文件一一对应且许可全部为 CC0-1.0 或自有。
7. **木鱼合成音色**：3 种敲击音色（清亮木鱼、低沉木鱼、引磬轻叮），由 `tools/gen_woodfish.py` 用正弦音高下滑 + 指数衰减 + 短噪声敲击头离线合成 16-bit 单声道 WAV（每个 < 60 KB），运行时用 `SoundPool` 低延迟播放；验收：快速连捏 20 次声音不丢拍、不叠加爆音、SoundPool 流不耗尽；三种音色可在设置/木鱼旁切换并持久化；无任何第三方音频文件许可风险。
8. **电子木鱼交互件（核心名场面）**：主面板下半部原创 Canvas 木鱼（木色渐变 + 木纹弧线 + 敲击形变），整体是 ≥ 240 dp 的大包含形状，带 `spatialHoverEffect()` 与 `semantics`；注视木鱼出现 hover 高亮，捏合/扳机/`K` 键或木鱼聚焦时 `Space` 触发敲击：木鱼 180 ms 回弹缩放、敲击点扩散光环 + 暖金光粒（减少动效时降级为一次透明度闪烁）、一次 ≤ 20 ms 触觉、播放当前音色、计数 +1、2 s 内连续敲击累计 combo（超时归零）；验收：眼手路径连续敲击 50 次，计数、combo、音效、触觉、光效每次一致且无漏计/重计；杀进程后当日敲击数保留；手柄与键盘路径结果相同。
9. **木鱼计数聚合**：敲击按本地日期聚合为 `fishTapsByDate` 与历史最佳 combo，写入同一 `focus-log.json`；验收：`FishStatsTest` 覆盖跨日聚合、combo 超时重置、最佳 combo 取 max；W2 统计窗与主窗敲击计数实时一致。
10. **统计第二窗口 W2 `focus_stats`**：独立 `WindowContainer`（id 固定 `focus_stats`，默认 720×820 dp），内容为四个大数字（今日专注分钟、今日完成番茄数、连续打卡天数 streak、今日木鱼敲击）、近 7 天专注分钟柱状图（自绘 Canvas，柱顶数值 + 不仅靠颜色）、当月打卡月历（6×7 格，按分钟分档 + 对勾）、最近 20 条会话列表；验收：完成一个专注块后 W2 四个数字、柱图、月历格、列表同次刷新；翻月按钮可查历史月；streak 跨月/今天无记录从昨天起算/断签用例在 `FocusStatsTest` 全过。
11. **番茄间隔可选呼吸环节（复用云息内核）**：短休/长休开始时显示「呼吸引导」开关与三模式选择（方块 4-4-4-4 默认、4-7-8、共振约 5.5 次/分）；开启后在计时环内显示紧凑呼吸相位环与相位文字/秒数，相位切换可播轻铃；呼吸是休息内的可选层，不驱动也不改变番茄倒计时，休息结束自动停止；验收：vendored 的 `BreathPatterns/BreathTimeline/BreathMotion/Clock` 及其 JVM 测试在新仓全绿，方块相位毫秒常量与云息 SPEC §4.1 表逐值一致；关闭呼吸时休息流程与普通倒计时完全相同。
12. **多窗口与窗口生命周期**：W1 主控制台（Manifest `MainPlanarWindow`，`Form.Planar`，默认 1120×720 dp，可缩放移动）+ W2 统计窗 + 右侧设置 `Subwindow`（360 dp）+ 底部 Augment 状态胶囊（阶段 + `mm:ss` + 今日番茄/木鱼）；W2 经 `LocalSpatialNavigator.openWindowContainer("focus_stats", …)` 打开、稳定 id 单例；验收：W1/W2 可同时在 Shared Space 可见并操作；W2 反复开关 30 次后 `dumpsys window`/`dumpsys activity activities` 窗口与 Activity 数恒定、无重复容器；设置 Subwindow 有关闭按钮并接入返回优先级。
13. **三通道输入等价**：所有控件用 `com.pico.spatial.ui.design` 的 Button/Slider/Switch/分段控件（自动接 gaze-hover + 捏合/扳机）；滑块支持拖拽与聚焦后方向键 ±1（Shift ±5）；全局 `K` 敲木鱼、`Space` 为计时主操作（木鱼聚焦时为敲击）、`S` 开关统计窗、`Esc` 走返回优先级；验收：纯键盘从启动完成「配置 1 分钟自定义 → 开始 → K 连敲 10 次 → 暂停 → 结束并记录 → 打开统计窗」全流程；纯眼手路径同样可走完；手柄射线路径同理。
14. **中英双语即时切换**：自研 `FocusStrings` 双语数据类 + `FocusI18n`（`StateFlow<AppLanguage>`），所有 Kotlin UI 文案经键表读取；`res/values/strings.xml` 与 `values-en/strings.xml` 只保留 `app_name`；语言选择持久化，切换不重建 Activity、不重启窗口；验收：切换后全 UI（含 W2、设置、错误文案）即时变语言且杀进程保留；键齐全性由 `I18nCompletenessTest`（zh/en 字段与参数化键集合一致、扫描 main 源码无遗漏中文字面量）锁定。
15. **无障碍与视觉门禁**：`FocusTokens` 集中色值/字号/圆角/热区；所有可点元素 ≥ 60 dp、相邻间距 ≥ 16 dp、破坏性操作间距 ≥ 24 dp；设置提供「实底高对比面板」「大字号（标准/大两档）」「减少动效」「触觉开关」「提示音开关与音量」；所有可点元素有 `contentDescription`/`semantics`；验收：`node tools/spatial-lint/cli.mjs --strict` 0 error；grep 门禁无 `#000` 实色描边、无 emoji 图标；大字号档下所有按钮与计数不截断；文字对比 ≥ 4.5:1 由色值审查 + 真机走查记录。
16. **离线与权限最小化**：Manifest 不声明 `INTERNET`，不申请相机/麦克风/存储/通知/眼动/手部权限，仅保留 `android.hardware.vr.headtracking`（`required="false"`）与 `pico.spatial.use_experimental_api=1`；数据全部在 `filesDir/focusspace/`；验收：飞行模式下完成配置→计时→声景→木鱼→统计→设置全流程；CI grep 门禁确认 main 源码无 `HttpURLConnection/OkHttp/Retrofit/Firebase/Bugly/Sentry`；商店隐私问卷与 `PRIVACY.md` 如实填写。
17. **测试与静态门禁**：`testDebugUnitTest` 覆盖第 3/5/9/10/11 项全部纯逻辑与 JSON 恢复；`assembleDebug`/`assembleRelease`/`assembleDebugAndroidTest` 通过；产品仓自带 `scripts/check-ip-gate.sh`（对标产品名、TRIPP、Noice 等敏感词与第三方 IP 词在源码/资源/文案 0 命中，规格文档除外）、`scripts/zero-leak-audit.sh`（无序列号/内网 IP/密钥）、`scripts/verify-licenses.sh`（依赖许可扫描无 GPL/LGPL/AGPL）；GitHub Actions 跑 JDK 21 单测 + spatial-lint；验收：上述命令在干净克隆全绿，输出存档进 README/soak 报告。
18. **30 分钟 soak 与参赛包**：按第 9 章脚本在 Space Pro 真机完成 30 分钟连续运行（循环短计时会话、木鱼快速连敲、5 通道混音切换、W2 开关 30 次、语言/无障碍切换），留 0 崩溃/ANR、内存稳态、句柄不泄漏、热状态、窗口数恒定的报告；参赛包齐备 MIT LICENSE、README（构建/安装/测试/操作/第三方许可/PICO SDK 前置说明）、`vibelab.yaml` 真实字段、R1001 图标 1024²、2560×1440 宽海报与 1024² 方海报、≥1 张 2560×1440 详情图、< 3 分钟真实实录（前 15 秒为「注视木鱼捏合 → 光效触觉计数 → 番茄开始 → 多轨声景 → 统计窗联动」）、中英简介与 AI 工具使用说明、锁定 40 位 Commit；验收：物料对照 VIBELAB_RULES §5 规格逐项合格，`vibelab_check.py` 无 FAIL，提交前由用户本人执行 adb/安装/提交（Agent 不运行 adb、不 push、不 commit）。

### 2.2 明确不做（v1.1+，参赛版不得留入口）

- 账号、登录、云同步、多设备、排行榜、社交分享卡片、UGC 内容流。
- 在线音频/流媒体、自定义音轨导入（v1.1 可经 SAF/GazeDrop 接收用户自有音轨，边界见 5.5）、呼吸课程、引导语音/TTS、冥想内容库。
- Full Space `Stage` 与 3D 木鱼模型/空间锚定（MVP 全部为 Planar 窗内 Compose Canvas 2D；Core ECS 3D 路径赛后验证）。
- 眼动追踪专属交互与 `EYE_TRACKING`/`HAND_TRACKING` 运行时权限（hover 由系统眼动输入链提供，App 不读眼动/手部关节数据）；dwell 驻留确认模式。
- 系统通知与后台前台服务保活（MVP 计时基于时间戳，进程存活期间准确；摘头显/切后台后的通知与 AlarmManager 提醒列二期）。
- 多人自习室/房间码、健康平台（心率/睡眠）接入、付费内容包与内购。
- 中文/英文以外语种、手机/平板 2D 版、数据导出文件、桌面小组件。

---

## 3. 屏幕与眼手交互流程

### 3.1 屏幕/表面清单与输入总原则

| 表面 | 形态 / id | 尺寸 / 位置 | 角色 |
| --- | --- | --- | --- |
| **W1 专注控制台** | 主 Planar `WindowContainer`，Manifest meta id `MainPlanarWindow`，`style=1 Form.Planar`，`materialbackground=1` | 默认 1120×720 dp，用户可拖标题栏移动、拖角缩放；首开距人约 1.5–2 m | 计时配置与主控制、计时环、木鱼、声景混音、设置入口、统计入口；应用入口 |
| **W2 专注统计窗** | 独立 `WindowContainer(id="focus_stats")`，`resizeType=Automatic`，`WindowContainerSize(720.dp, 820.dp, 0.dp)`，`WorldScale.Dynamic`，`enableMaterialBackground=true` | Shared Space 中可拖到 W1 右侧；稳定 id 单例 | 四大数字、7 日柱图、月历、最近记录 |
| **设置 Subwindow** | 原生 `Subwindow(SubwindowPlacement.Right, 360.dp)`，`followViewpoints={Front,Left/Right}` | 贴 W1 右侧 | 语言、无障碍、触觉/音效、木鱼音色、关于/许可 |
| **Augment 状态胶囊** | `window.Augment`（Bottom 锚点，`enableMaterialBackground = !opaqueSurfaces`） | 视野下方玻璃胶囊 | 阶段 + `mm:ss` + 今日番茄/木鱼数 + 语言快捷切换 |

输入总原则（依据 `wordspace-xr/docs/dev/SPATIAL_API_NOTES.md` §6 与云息 SPEC §8 的已验证事实）：

- PICO design 控件（`Button/IconButton/Slider/Switch/分段选择`）内置空间输入链：注视/射线聚焦驱动 hover 与 PICO 指示，裸手捏合或手柄扳机触发 `onClick`，并自带触觉配置；**模板代码不需要任何 `pointerInput`/手势代码即可走通注视+捏合**。本产品主路径全部用这些控件；只有木鱼敲击区与木鱼双手缩放需要自定义指针/手势。
- 视线扫过任何控件**零震动、零音效**；触觉只在刻意提交与敲击时触发。
- 不申请 `HAND_TRACKING`/`EYE_TRACKING`/`SPATIAL_DATA` 运行时权限：面板 hover 与捏合由系统输入链提供；双手缩放若用 Compose 多点手势，走面板指针事件，不读手部关节数据。
- 三条通道（裸手眼手 / 手柄 / 物理键盘）对每个主流程等价；无键盘/手柄时眼手完整，反之亦然。

### 3.2 主流程总览（评审 3 分钟可走完）

```
启动 W1（深色专注舱，默认 25/5、声景默认雨 40%、木鱼默认清亮音色）
  →（可选）改时长/轮次：注视分段或拖滑块，捏合确认
  →（可选）开声景：捏合通道开关，拖音量滑块，多轨叠加
  → 注视计时主 CTA「开始专注」捏合（或 Space）→ 计时环走动、雨音淡入
  → 专注中随时注视木鱼捏合敲击：声/光/触觉/计数/combo（或按 K）
  → 25 分钟到：轻铃 + 触觉 + 完成面板，写 FocusSession，统计窗数字刷新
  → 进入短休 5 分钟：可选开「呼吸引导·方块」，相位环跟随
  → 第 4 个专注块后自动长休 15 分钟
  → 随时打开 W2 统计窗看今日分钟/番茄/streak/木鱼/7 日图/月历
  → 中途暂停/结束走确认卡；Esc 返回优先级逐层关闭
```

### 3.3 S0 启动与首屏

1. 冷启动：`FocusApplication.onCreate` 初始化 `FocusController`（IO 线程加载 `settings` 与 `focus-log.json`，主文件→`.bak`→默认）；`launch { DefaultWindowContainer { FocusDesk() } }` 建 W1；首帧即渲染默认配置与木鱼矢量（不依赖存储加载）。
2. W1 首屏布局自上而下：顶部栏（品牌「FocusSpace 专注舱」+「统计」按钮（带 W2 状态点）+ 语言「中/EN」+ 设置齿轮）；配置区（时长分段 `25/5` `50/10` `自定义`、轮次 `2/4/6`、长休开关与分钟）；中央计时环（环内 `mm:ss` + 阶段文案 + `第 n/4 轮`）；木鱼区（大木鱼 + 今日敲击数 + 音色切换）；声景区（5 通道行：图标 + 名称 + 开关 + 音量滑块）；底部主 CTA「开始专注」与次按钮「结束」；Augment 胶囊同步状态。
3. 首次启动在配置区下方显示一行可关闭引导：「注视按钮会高亮，捏合即可操作；敲一敲下面的木鱼试试」；引导不遮罩、不阻断。
4. 无任何运行时权限弹窗（Manifest 无敏感权限）；若系统空间输入服务异常，控件仍可经手柄/键盘操作，不出现「进不去」。

### 3.4 S1 配置番茄钟（注视 + 捏合 + 拖拽滑块）

1. **分段选择**：注视「25/5」分段卡 → 系统 hover 高亮（`spatialHoverEffect`）→ 捏合选中，一次 `confirmSelection` 短触觉；选中态青蓝填充 + 渐变 rim + `semantics` 选中状态；RUNNING 中时长/轮次控件禁用并提示「下次专注生效」（当前会话沿用旧配置）。
2. **自定义时长**：捏合「自定义」展开两个滑块（专注 1–120 分钟、休息 1–30 分钟，步进 1）；注视滑块拇指后**捏合并拖拽**（裸手）或手柄射线按住拖拽，滑块值实时变化、数字即时更新；松手即提交并持久化；不拖拽时聚焦滑块按键盘 `←/→` 微调（±1，Shift ±5）。
3. 所有滑块高 ≥ 60 dp、轨道有足够视觉宽度；拖拽期间不触发 hover 音效；`SpatialSoundEffect.OpDragBegin/OpDragEnd` 若 SDK 控件自带则沿用，自定义滑块不额外播音。
4. 配置改动经 Controller reducer 更新 `FocusSettings` 并即时原子持久化；杀进程后恢复上次配置。

### 3.5 S2 开始 / 暂停 / 完成专注（计时主流程）

1. 注视底部主 CTA「开始专注」→ hover → 捏合（或按钮聚焦后 `Space/Enter`、手柄扳机）：`PomodoroEngine.start()` 进入 RUNNING；触觉 `confirmSelection`；已启用声景通道 800 ms 淡入；主 CTA 变「暂停」，次按钮「结束」可用；Augment 胶囊显示「专注中 · 24:59」。
2. 计时环每 200 ms 由主线程 tick 刷新（环进度与数字均为引擎时间纯函数；200 ms  tick 只驱动重绘，时间准确性由时间戳保证）；阶段文案与 `mm:ss` 持续更新；每完成一个完整分钟数字跳变一次，不做逐秒动画噪音。
3. 暂停：捏合「暂停」/ `Space` → 引擎记录剩余、状态 PAUSED，环与数字冻结；声景 `pause()` 保留位置；木鱼仍可敲击（计数照常）；主 CTA 变「继续」。继续时按冻结剩余重建截止时间，环无缝接续不跳变；声景淡入恢复。
4. 自然完成：引擎到点 → COMPLETED：环收敛到满环后切完成面板（「本次专注完成 · 25 分钟 · 本轮第 1 个番茄」），播完成轻音 + 成功触觉；`FocusLogStore` 原子写 `FocusSession(completed=true)`；若第 n 块满足轮次规则，自动进入对应休息阶段并显示「短休 5 分钟 / 长休 15 分钟」，休息倒计时开始、声景保持或按设置淡出。
5. 提前结束：点「结束」→ 主窗内确认卡（「结束本次专注？已专注 X 分 Y 秒，将记入统计。」），「继续专注」为主按钮、「结束并记录」为柔红语义次按钮且间距 ≥ 24 dp；确认后写记录（`actualSeconds<60` 留记录不点亮），进完成面板。
6. 跳过休息/跳过当前阶段：休息中提供「跳过休息」；专注中不提供「跳过专注并计完成」（防止统计注水），只能走「结束并记录」。

### 3.6 S3 电子木鱼敲击（捏合核心交互）

1. 木鱼区是 W1 内一个大包含形状（视觉直径约 300–420 dp，随窗口宽度约束缩放，最小 260 dp）；注视木鱼任意位置时整体出现空间 hover 高亮与轻微上浮（`SpatialHoverEffect` 富重载或自绘 hover 态），`semantics` 描述「敲击木鱼，当前今日 N 次」。
2. 捏合（裸手）/ 手柄扳机指向木鱼 / 全局 `K` / 木鱼聚焦时 `Space`：触发 `WoodfishKnock`——① `SoundPool` 播放当前音色（低延迟，与 UI 点击音分通道）；② 木鱼缩放动画 `scale 1 → 0.94 → 1`（约 180 ms，弹簧参数在 `FocusTokens`，减少动效时改为 80 ms 线性）；③ 敲击点（木鱼中心偏槌击位置）扩散一圈暖金光环 + 6–8 个小光粒（Canvas，约 500 ms 消亡；减少动效时只做一次 alpha 闪烁）；④ `SpatialHapticFeedback.commitPinch()`（level 45/180 Hz/18 ms，受触觉开关控制）；⑤ 计数 +1、今日数与累计数更新、2 s 连击窗口内 combo +1 并在木鱼上方显示「连击 xN」（combo ≥ 5 时光效增强一档，但不引入任何宗教/IP 元素）。
3. 连敲节奏：每次敲击独立触发动画与音效，动画用「重启」而非排队（新敲击取消旧回弹），保证快速连捏 20 次不卡顿、不丢计数；计数更新走 Controller 单例，W2 若打开则同帧刷新。
4. 音色切换：木鱼旁三个小色板/分段（清亮/低沉/引磬），注视捏合切换并即时试敲一声；选择持久化。
5. 木鱼大小：见 3.7 双手缩放；缩放只改木鱼组件视觉尺寸与热区，不影响计数。
6. 异常兜底：`SoundPool` 加载失败（资源缺失/音频服务异常）时敲击仍有光效、触觉与计数，logcat 记录但不崩溃；触觉不可用静默。

### 3.7 S4 声景混音（开关 + 拖拽音量）

1. 声景区 5 行通道（雨/林鸟/风/白噪/棕噪），每行：自绘线性图标 + 中文名 + 开关（PICO `Switch`，≥60 dp 热区）+ 音量滑块（仅该通道开启时可用）。
2. 捏合开关：通道启动/停止，对应 `MediaPlayer` 淡入 800 ms / 淡出后暂停；开关状态与音量写入 `FocusSettings`；多个通道可同时开启形成混音（如云息 `AmbientMixer` 已验证的多 `MediaPlayer` 模式）。
3. 音量调节：注视滑块拇指捏合拖拽（或手柄射线拖拽）连续改变该通道 `volume`（0–1，UI 显示百分比）；键盘聚焦滑块 `←/→` ±5%；拖拽中实时调 `MediaPlayer.setVolume`，松手持久化。
4. 白噪/棕噪为合成无缝循环 WAV；若循环接缝可闻，用 `tools/gen_audio.py` 的周期化噪声 + 首尾交叉淡化重新生成（产物入库，脚本可复现）。
5. 音频焦点：本应用内多通道混音由自有播放器矩阵完成；若系统音频焦点被其他应用抢占（如来电/系统语音），按 Android `AudioManager.OnAudioFocusChangeListener` 处理：`AUDIOFOCUS_LOSS_TRANSIENT` 时暂停全部通道并保留位置，`AUDIOFOCUS_GAIN` 后按各通道原开关状态 800 ms 淡入恢复，`AUDIOFOCUS_LOSS`（永久丢失）时停止通道；不申请任何音频权限。

### 3.8 S5 双手缩放木鱼（空间手势）与窗口缩放

- **应用内双手缩放木鱼（本产品自定义手势）**：在木鱼区域用双手捏合（或双指/双指针）张合——`Modifier.pointerInput(Unit) { detectTransformGestures { _, _, zoom, _ -> fishScale = (fishScale * zoom).coerceIn(0.8f, 1.4f) } }`，缩放以手势中心为锚、实时作用于木鱼 Canvas 尺寸与光环半径；松手后 `fishScale` 持久化；缩放过程中木鱼不触发敲击（敲击与缩放手势用手势仲裁：单指/单击 = 敲击，双指变换 = 缩放）。等价单通道：木鱼旁「A− / 百分比 / A＋」按钮与滑块（步进 0.05），键盘 `[` / `]` 微调；因此即使真机面板指针链不把裸手双手捏合映射为 Compose 双指针，功能仍可经按钮/滑块完整完成，双手缩放是增强而非验收硬门禁。**真机验证点（Day6）**：在 Space Pro SDK 6.3.4 上确认裸手双手捏合是否经 `com.pico.spatial.ui.input.pointer` 映射为多指针；若不映射，MVP 保留 `detectTransformGestures` 的手柄/触控板双指路径 + 按钮路径，并在 SPEC 回写实测结论，不申请手部追踪权限去自研关节手势。
- **窗口级缩放/移动（系统能力，不自己实现）**：W1/W2 的移动用系统标题栏拖拽（裸手捏标题栏或手柄射线拖）；窗口大小用系统窗口缩放柄/角部捏合拖拽，应用在 `WindowContainer` 声明 `resizeType=Automatic` 与 `defaultResizeRestriction`（最小尺寸保证布局不塌：W1 ≥ 880×600 dp、W2 ≥ 640×720 dp）；双手在窗口两角张合缩放属 PICO OS 窗口管理行为，应用不拦截。W1 布局用 `weight` + 滚动兜底，任意允许尺寸下木鱼区与主 CTA 始终可达。

### 3.9 S6 休息呼吸引导（复用云息内核的可选环节）

1. 进入短休/长休时，休息面板（W1 计时环区域切换为休息态）显示「呼吸引导」开关（默认关；可在设置改默认开）与三模式分段（方块 4-4-4-4 默认 / 4-7-8 / 共振）。
2. 开启后：Controller 用 vendored `BreathTimeline.frame(mode, activeElapsedMs, plannedMs)` 以休息剩余时长为 `plannedMs` 驱动相位环；环的缩放/明暗用 `BreathMotion.fullness(phase, phaseProgress, reduceMotion)` 映射到 FocusSpace 自己的圆环（不是云团）；相位文字「吸气/屏息/呼气」+ 相位秒数走 FocusStrings；相位切换且提示音开时播 `cue_bell`。
3. 呼吸层与休息倒计时并行但互不驱动：呼吸帧只消费休息引擎的活跃时间；暂停休息（若允许）时两者一起冻结；休息结束呼吸自动停止并回到下一专注配置。
4. 验收口径见第 2 章第 11 项与第 5.4 节复用清单；不复制云息的 `BreathSession/CheckIn/Journal` 状态机（FocusSpace 有自己的轮次引擎与统计模型）。

### 3.10 S7 统计窗与 S8 返回/退出

- **S7 统计窗**：W1 顶部「统计」捏合 → `LocalSpatialNavigator.openWindowContainer("focus_stats", "focus_stats", Bundle())`；W2 首帧读同一 `FocusController.state`；四大数字与 7 日柱图立即有值（空库时柱图全 0、月历显示空态文案「完成第一次专注后，这里会出现统计」）；月历翻月用 `‹ 2026 年 12 月 ›` 两个 60 dp 按钮；最近记录 `LazyColumn` bounded 高度、最多 20 条；W2 内「关闭」文字按钮调 `closeWindowContainer`；W1 状态变化经 StateFlow 自动反映到 W2，无需刷新按钮。
- **S8 返回优先级**（`BackHandler` + `OnBackInvokedCallback`，Activity `configChanges` 全配置不重建）：W2 统计窗获焦时 Esc/手柄 B 先关闭 W2（与 3.11 映射表一致）；W1 内优先级为：设置 Subwindow 打开时 Esc/系统返回先关设置；确认卡打开时先关确认卡；完成面板时返回回 READY 配置态；计时 RUNNING 中按返回弹「结束本次专注？」确认；根页面再按返回 = 系统关闭应用（与云息/TraceSpace 同一模板模式）。手柄 B/Y 与 Esc 走同一处理器。`Application.onStop` 强制落盘设置与日志。

### 3.11 输入等价映射表

| 操作 | 裸手眼手 | 手柄 | 物理键盘 |
| --- | --- | --- | --- |
| 按钮/开关/分段/窗口 | 注视 hover + 捏合 | 射线指向 + 扳机 | Tab 焦点 + Enter/Space |
| 计时开始/暂停/继续 | 主 CTA 捏合 | 扳机 | `Space`/`Enter`（主 CTA 聚焦或全局主操作） |
| 木鱼敲击 | 注视木鱼 + 捏合 | 射线指木鱼 + 扳机 | `K` 全局；木鱼聚焦时 `Space`/`Enter` |
| 木鱼缩放 | 木鱼区双手张合（增强，Day6 真机验证映射） | 手柄/触控板双指变换（增强，以 Day6 真机结论为准）；否则用缩放按钮/滑块 | `[` / `]` 或缩放滑块方向键 |
| 滑块（时长/音量） | 捏合拇指拖拽 | 射线拖拽 / 摇杆 | 聚焦后 `←/→`（±1/±5%，Shift 加倍） |
| 打开/关闭统计窗 | 顶部「统计」按钮 | 按钮 | `S` 开；`Esc` 关 |
| 设置 Subwindow | 齿轮按钮 | 扳机 | `G`（gear）开；`Esc` 关 |
| 结束/确认/退出 | 「结束」+ 确认卡 / 系统返回手势 | B/Y | `Esc` 触发同一返回处理器 |
| 语言切换 | 顶部「中/EN」 | 按钮 | Tab 到按钮 Enter |

### 3.12 文案与错误状态原则

所有提示为完整中文句子 + 可执行下一步，双语键表覆盖，典型键：`timer_start`（开始专注）、`phase_focus`（专注中）、`phase_short_break`（短休息）、`phase_long_break`（长休息）、`fish_hint`（注视木鱼，捏合敲一下）、`fish_combo`（连击 x{n}）、`audio_unavailable`（音频暂时不可用，木鱼仍可计数）、`store_corrupt`（统计文件损坏，已从备份恢复/已重置）、`custom_range`（自定义时长须在 1–120 分钟之间）、`stats_empty`（完成第一次专注后，这里会出现统计）。不使用弹窗式错误打断主流程；存储/音频异常用 W1 顶部状态条或木鱼区小字提示。

---

## 4. 多窗口方案

### 4.1 窗口拓扑与信息架构

本产品是**纯 Planar 面板应用，不使用 Stage/Full Space**：专注计时、声景、木鱼都在 W1 主窗内完成，W2 统计窗承担「长期反馈」，设置走 Subwindow，状态走 Augment 胶囊。这与云息的已验证拓扑同构（云息 SPEC §5.3），也是 RANKING 对 FocusSpace「常驻空间面板」的定位——面板可与真实房间和其他应用并存，不抢占沉浸，符合大赛「多窗口是基本要求」且不依赖未验证的 Stage 多表面同屏。

**W1 专注控制台（根窗口，默认 1120×720 dp）** 信息架构（单屏滚动兜底，不设双 TabBar，避免 CE-012 重复导航）：

```
┌ FocusSpace 专注舱 ............ [统计●] [中/EN] [设置] ┐
│ 时长  (25/5) (50/10) (自定义)   轮次 (2) (4) (6)  长休15│
│        ┌──────────────────────────────┐                │
│        │        计时环（Canvas）        │                │
│        │          24:59               │                │
│        │      专注中 · 第 1/4 轮        │                │
│        └──────────────────────────────┘                │
│   ┌──────────── 木鱼区（可捏合敲击/双手缩放）──────────┐ │
│   │            （原创 Canvas 木鱼 + 光环）               │ │
│   │        今日 128 击 · 连击 x6   音色(清/沉/磬)      │ │
│   └──────────────────────────────────────────────────┘ │
│ 声景 雨[开─40%] 林鸟[关] 风[关] 白噪[关] 棕噪[关]       │
│        每行：图标 + 开关(≥60dp) + 音量滑块              │
│            [ 开始专注 / 暂停 ]      [ 结束 ]            │
│ Augment 胶囊：专注中 24:59 · 今日 1 番茄 · 128 击       │
└────────────────────────────────────────────────────────┘
```

- READY 时配置区可在 bounded `verticalScroll` 内；RUNNING 时时长/轮次禁用，计时环、木鱼、声景、主控制常驻可见（CE-008）。
- 深色舱体玻璃用 `spatialGlassSurface` 令牌（默认深色半透明；「实底高对比」开启时改不透明深靛 `#10182E` + 实色边）；玻璃边只用渐变反光刷，无黑色描边。

**W2 统计窗 `focus_stats`（720×820 dp）**：标题 + 关闭按钮；四大数字卡（今日专注分钟 / 今日番茄 / 连续天数 / 今日木鱼）；近 7 天柱状图（Canvas，柱顶数值、今日柱用主色、其余青蓝低透明，不仅靠颜色）；当月月历 42 格（打卡日按分钟 5 档填充 + 对勾，今天渐变 rim）；最近记录 LazyColumn 20 条（日期、`25 分钟·专注`、完成/提前、声景组合小图标）。

**设置 Subwindow（360 dp，Right）**：语言、实底高对比、字号两档、减少动效、触觉开关、提示音开关与音量、木鱼默认音色、呼吸默认开关与模式、关于（版本、MIT、第三方许可、CC0 素材致谢、仓库地址；无网络故不做在线链接以外的请求）。

### 4.2 状态共享与窗口生命周期

```
FocusApplication (Application)
  └─ FocusController (app 单例, StateFlow<FocusState>; 主线程 Handler tick + 单线程 IO 执行器)
       ├─ FocusSettingsStore   (SharedPreferences "focusspace_settings"，与云息同模式)
       ├─ FocusLogStore        (filesDir/focusspace/focus-log.json：FocusSession + fishTapsByDate + bestCombo，原子写+bak)
       ├─ FocusStats           (纯函数：streak / 7 日聚合 / 月历格 / 木鱼累计，JVM 测试)
       ├─ PomodoroEngine       (纯 Kotlin 时间状态机，Clock 注入)
       ├─ BreathKernel         (vendored 云息 core：BreathPatterns/BreathTimeline/BreathMotion/Clock)
       ├─ SoundscapeMixer       (5 通道 MediaPlayer + 合成噪声资产)
       └─ WoodfishPlayer       (SoundPool + 3 个合成 WAV)
W1 FocusDesk (DefaultWindowContainer)        ── collect FocusState / 发 intent
W2 StatsWindow (WindowContainer id=focus_stats) ── 只读 collect，不持数据
设置 SettingsSubwindow                         ── 读写 FocusSettings
Augment 胶囊                                   ── collect 精简状态
```

- W2 容器声明 `WindowContainer(id = "focus_stats", …)` 但**声明不自动打开**；由 W1 按钮经 `LocalSpatialNavigator.openWindowContainer/closeWindowContainer` 按需打开固定 id；禁止在 Composable 点击回调里 `new` 容器；soak 中开关 30 次用 `dumpsys window`/`dumpsys activity activities` 核对窗口数恒定（云息 SPEC §5.2 与 SPATIAL_API_NOTES 的同一模式）。
- 语言切换只改 `FocusI18n.language` StateFlow，所有 `FocusStrings` 读取处重组；不调用 `AppCompatDelegate.setApplicationLocales`、不重建 Activity（与 TraceSpace/云息同一关键决策，避免窗口与 tick 循环重建）。
- 生命周期：Activity `configChanges` 覆盖全部配置变化；`OnBackInvokedCallback` 销毁反注册；`Application.onStop` 强制落盘；W1/W2 与 Subwindow 同进程同单例，不存在跨进程同步。
- 与系统窗口管理的边界：移动/缩放窗口走系统标题栏与缩放柄；应用只声明尺寸约束与 `resizeType`；应用内唯一自定义多点手势是木鱼缩放（3.8）。

---

## 5. 架构

### 5.1 技术栈选型：Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose（选定），不选 WebSpatial

| 维度 | Kotlin Spatial Compose 6.3.4（选定） | WebSpatial / React 路线 |
| --- | --- | --- |
| 云息呼吸内核复用 | `BreathPatterns/BreathTimeline/BreathMotion` 是零 Android 依赖的纯 Kotlin（仅 `java.time`，minSdk 32 原生可用），复制即编译，JVM 单测随仓跑绿 | 需把节律状态机与包络数学重写为 TS，且失去云息已有的毫秒常量测试与真机验证；双份实现必然漂移 |
| 音频与触觉 | 框架 `MediaPlayer` 多通道混音（云息 `AmbientMixer` 已在同 SDK 验证）、`SoundPool` 低延迟木鱼、`Vibrator`/矩阵 `SpatialHapticFeedback` 全部直接可用 | Web Audio 可做混音与合成，但 PICO WebSpatial 的音频焦点、SoundPool 级低延迟连击、触觉桥接与生命周期释放需额外验证；30 分钟 soak 的泄漏风险更高 |
| 多窗与眼手 | `DefaultWindowContainer` + 固定 id `WindowContainer` + `Subwindow` + Augment + PICO design 控件是云息/WordSpace 已跑通的 6.3.4 原生 DSL；注视 hover+捏合零手势代码 | WebSpatial 多窗模型与输入抽象不同；双手缩放等指针事件链需自行验证；团队无 WebSpatial 产品仓基线 |
| 工期与赛事 | RANKING 估 S 级 1–2 周；可直接以 cloudbreath-xr 的 vibelab-starter 壳（Application/Activity/Manifest/R1001/CI/校验器）为基线改名换业务，Day1 即可 assembleDebug | 等于新建 Web 工程 + 验证 WebSpatial 能力 + Node 构建产物入库（Vibe Lab 云构建不调用 Node，须先构建入库）；且纯 WebXR 形态能否参评中国区三条赛道（四种作品类型）尚属 VIBELAB_RULES §10 待复核 #8 |
| 许可与分发 | 依赖面与云息基线完全对齐（AndroidX/Kotlin 宽松 + PICO 专有 SDK 不入库二进制）；Vibe Lab `android_spatial` 云打包路径有云息/矩阵多仓实证 | npm 依赖链更长，许可台账与供应链审计面更大 |
| 何时 reconsider | — | 赛后若做「手机浏览器查看专注统计/声景分享页」或 GazeDrop 式 Web 伴侣，可用普通网页/WebSpatial 做外围，不进入参赛 MVP |

结论：**FocusSpace 主仓为原生 Kotlin Spatial Compose**；不引入游戏引擎、不引入 Media3（框架 MediaPlayer/SoundPool 已满足且与云息同构）、不引入 Room/DataStore（JSON + SharedPreferences 足够且可审计）。

### 5.2 仓库与包结构（新建 `focusspace-xr`，以 cloudbreath-xr 壳为基线）

```
focusspace-xr/
├── LICENSE                         # MIT（产品代码与原创素材）
├── THIRD_PARTY_NOTICES.md          # 云息 MIT 内核版权、AndroidX/Kotlin/JUnit、PICO SDK EULA、CC0 素材
├── ASSET_CREDITS.md                # 5 条 CC0 音频逐条登记 + 自合成音频/脚本声明
├── README.md / PRIVACY.md / vibelab.yaml
├── build.gradle.kts / settings.gradle.kts / gradle/ (wrapper 8.13) / gradle/libs.versions.toml
├── tools/
│   ├── vibelab_check.py + vibelab_rules.json + test_vibelab_check.py  # 从 cloudbreath-xr 复制（校验器 39 个 unittest）
│   ├── gen_audio.py                # 生成白噪/棕噪无缝循环 WAV（标准库，固定种子）
│   ├── gen_woodfish.py             # 合成 3 种木鱼 WAV
│   └── spatial-lint/               # 从 pico-space-pro-kit-claude 复制（零依赖 Node）
├── scripts/ check-ip-gate.sh / zero-leak-audit.sh / verify-licenses.sh
├── store/                          # 图标 1024²、宽/方海报、详情图、视频
└── app/
    ├── build.gradle.kts
    └── src/main/
        ├── AndroidManifest.xml     # MainPlanarWindow 1120×720；focus_stats 容器 meta；R1001；experimental=1；无 INTERNET
        ├── assets/audio/           # ambient_rain/birds/wind.ogg（CC0 复制）+ white/brown_noise.wav + wood_*.wav + cue_bell/complete
        ├── res/ (values/strings.xml 中文默认, values-en/strings.xml 仅 app_name, drawable/ 自绘矢量, mipmap R1001)
        └── kotlin/io/github/boulea7/focusspace/
            ├── FocusApplication.kt
            ├── platform/ (FocusActivity.kt, SettingsPrefs.kt, FileProvider 如需)
            ├── app/ (FocusController.kt, FocusState.kt)
            ├── domain/ (PomodoroEngine.kt, PomodoroModels.kt, FocusStats.kt, FishStats.kt, FocusClock.kt)
            ├── data/ (FocusLogStore.kt, FocusCodec.kt, FocusLogData.kt)
            ├── breath/             # vendored 云息内核快照（见 5.4）：BreathPatterns.kt, BreathTimeline.kt, BreathMotion.kt, Clock.kt(改名 FocusClock 或保留)
            ├── audio/ (SoundscapeMixer.kt, WoodfishPlayer.kt)
            ├── spatial/ (SpatialHapticFeedback.kt, SpatialAudioCuePlayer.kt)   # 复制自 cloudbreath（MIT）
            ├── i18n/ (FocusStrings.kt, FocusI18n.kt)
            ├── tokens/ (FocusTokens.kt)
            └── ui/ (FocusDesk.kt, TimerRing.kt, WoodfishWidget.kt, SoundscapeRow.kt,
                     FocusControls.kt, StatsWindow.kt, StatsCharts.kt, SettingsSubwindow.kt,
                     CompletePanel.kt, EndConfirm.kt)
        ├── test/kotlin/...         # JVM 单测（含 vendored BreathTimelineTest 快照）
        └── androidTest/kotlin/...   # 设备测试（QuietTestRunner 模式）
```

构建基线与云息 `gradle/libs.versions.toml` 对齐（2026-12-04 读取核验）：AGP 8.13.2、Kotlin 2.1.20（含 Compose Compiler 插件）、core-ktx 1.13.0、annotation 1.7.0、appcompat 1.6.1、**PICO Spatial BOM 6.3.4**（core/foundation/ui.platform/ui.foundation/ui.design/ui.sense/ui.tracking）、junit 4.13.2、测试用 org.json:json 20240303；`compileSdk=targetSdk=35、minSdk=32`；`arm64-v8a`；`noCompress += .ogg/.wav`；`jniLibs.useLegacyPackaging=false`；仓库含 `https://artifact.bytedance.com/repository/Volcengine` 与 google/mavenCentral/gradlePluginPortal，无 `mavenLocal()`；保留 Spatial 所需的 Compose 聚合排除块。

### 5.3 分层、线程与渲染

- 依赖方向 `platform → ui → app(controller) → domain/data → breath(kernel)`；`breath` 与 `domain` 为纯 Kotlin（不 import Android），时钟注入，JVM 可测；`data` 用 `org.json` + `java.io`，路径由接口注入，测试用临时目录；UI 只收集 `StateFlow`/`mutableStateOf` 与发 intent，不直接碰 `MediaPlayer`/文件。
- 线程：应用级单主线程 `Handler(Looper.getMainLooper())` 以 200 ms 驱动 `PomodoroEngine.tick(nowMs)` 与计时环重绘（与云息 Controller 的 Handler 模式一致；主代码不直接声明或使用协程，Compose/Spatial 传递带入的 kotlinx-coroutines 仅作运行时依赖，见第 6 章）；文件读写、JSON 编解码、音频资产准备走单线程 `Executor`；禁止主线程做文件 IO；`SoundPool` 播放本身异步低延迟。
- 渲染：全部为 Compose Canvas 2D（计时环、木鱼、光环粒子、柱状图、月历），不引入 OpenGL/游戏引擎/3D 模型；每帧成本是少量 Canvas 绘制与状态读取；木鱼粒子动画用 `remember` 的动画状态 + 时间戳，敲击事件重启；`reduceMotion` 下关闭粒子与弹簧。
- 资源生命周期：`MediaPlayer` 在通道开关/会话结束时 release 或复用并在 `DisposableEffect`/`onStop` 释放；`SoundPool` 在 Application/Controller 生命周期创建、`onTerminate`/测试外不泄漏；音频资产在 `assets/`，不做运行时下载。

### 5.4 与云息（Cloudbreath）的边界

**两个产品的定位边界。** 云息是已完成的独立产品（`/Users/ln/Developer/Personal/cloudbreath-xr`，MIT，包名 `io.github.boulea7.cloudbreath`，SPEC v0.1 已冻结并按 Vibe Lab 规则准备提交）：核心隐喻是「一朵云的呼吸」，交付 3/5/10 分钟纯呼吸练习、三种节律、三套音景与打卡日历，场景是睡前/间隙减压。FocusSpace 的核心是**专注计时 + 多轨声景 + 电子木鱼 + 专注统计**，呼吸只是番茄工作法中「休息间隔」里的一个可选引导层（默认关、方块节律默认），不承担独立练习入口、不复制云的舞台与打卡日历。两者用户场景、主界面信息密度、演示名场面（云息=注视云捏合跟随呼吸；FocusSpace=捏合木鱼+番茄闭环+统计联动）和商店分类（健康生活 vs 办公效率）都不同。

**复用什么（只复用呼吸领域内核，约 4 个纯 Kotlin 文件）。** 从 `cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/core/` 复制冻结快照：

| 复制文件 | 复用内容 | 在 FocusSpace 中的用法 |
| --- | --- | --- |
| `BreathPatterns.kt` | `Phase`、`BreathMode`（`478/box/resonant` 稳定 id）、`BreathPattern`、三种节律毫秒常量与相位表、`countdownSeconds` | 休息呼吸的唯一节律真值；常量不得在 UI 重复 |
| `BreathTimeline.kt` | `BreathFrame` 与 `BreathTimeline.frame(mode, activeElapsedMs, plannedMs)` 纯相位数学（半开区间、周期循环、会话进度） | 以休息段活跃时间与休息时长驱动相位环；`plannedMs` 直接传休息时长（支持 1–30 分钟任意值，不受云息 3/5/10 选项限制） |
| `BreathMotion.kt` | `fullness(phase, phaseProgress, reduceMotion)` 正弦/线性包络与端点常量 | 映射为 FocusSpace 呼吸圆环的缩放/明暗（不是云团形变） |
| `Clock.kt`（含 `CloudbreathTime`） | `Clock` 注入接口、`SystemClock`、`ceilSeconds`、`formatMmSs` | 计时引擎与相位倒计时共用；包名改为 `io.github.boulea7.focusspace.breath`，类名保留 |

**不复制**：`BreathSession.kt`（云息的练习会话状态机与 CheckIn 产出——FocusSpace 有自己的 `PomodoroEngine`/`FocusSession` 模型，呼吸不写云息式打卡）、`CheckIn.kt`/`JournalStore.kt`/`JournalRepository.kt`/`JournalStats.kt`/`JournalCodec.kt`/`CloudbreathCalendar.kt`（FocusSpace 统计是番茄/木鱼维度，自己写 `FocusStats`/`FishStats`，月历格子数学可参考但独立实现）、`CloudbreathSettings.kt` 与全部 UI（`CloudCanvas/CloudControls/BreathStageScreen/JournalWindow/...`）、`AmbientMixer`（FocusSpace 声景通道更多且含合成噪声，自研 `SoundscapeMixer`，但多 `MediaPlayer` 淡入淡出模式照其已验证写法）。`spatial/SpatialHapticFeedback.kt` 与 `spatial/SpatialAudioCuePlayer.kt` 是矩阵自有 helper（MIT），按 TraceSpace 同款方式复制到 `focusspace/spatial/`。

**复用方式决策：复制冻结快照（vendoring），不抽共享库。** 理由：

1. **复用面小且干净**：呼吸内核仅约 300 行纯 Kotlin、零 Android 框架依赖（`java.time` 在 minSdk 32 可用），复制成本低于建库成本；其价值在毫秒常量与相位数学，随仓带 JVM 测试即可锁定正确性。
2. **赛程窗口与云构建约束**：12-19 截止前没有人力维护一个独立 `space-breath-core` 库仓及其版本发布；Vibe Lab 云打包只拉「一个 GitHub 仓库 + 公开 Maven」（VIBELAB_RULES R1/R4、§3.2），私有复合构建、git submodule 或 `mavenLocal()` 都不可靠/被禁；把共享库做成 focusspace-xr 内的 `:breath-core` library module 虽满足「单 Application module」（R6 允许 `com.android.library`），但云息仓并不依赖它，仍等于两份代码，没有获得共享收益。
3. **矩阵既定协作模式**：TraceSpace 对 MIT `examples/tracing-table` 内核就是「复制冻结快照 + 保留 LICENSE/版权头 + 记录来源 commit + 最小补丁面 + 赛后人工同步上游」（tracespace-SPEC §8.1）；FocusSpace 对云息内核采用同一模式，团队已有操作规范与 `THIRD_PARTY_NOTICES` 模板。
4. **许可与节奏**：云息为 MIT（Copyright (c) 2026 Boulea7，本次读取 `/Users/ln/Developer/Personal/cloudbreath-xr/LICENSE` 确认），复制并保留版权声明与 LICENSE 副本即合规；两个产品参赛 Commit 各自锁定、迭代节奏不同，快照隔离避免云息赛后改动意外影响 FocusSpace 提交。

复制时在每个文件头加 `// FOCUSSPACE-VENDOR: from cloudbreath-xr @ <commit-sha> (MIT, Copyright (c) 2026 Boulea7); package relocated; no logic changes`，并把云息 `BreathTimelineTest`/`BreathPatternsTest` 复制到 `app/src/test` 随新仓跑绿；`THIRD_PARTY_NOTICES.md` 单列「Breath kernel from Cloudbreath (MIT)」。漂移控制：Day1 记录云息快照 commit；赛后若呼吸数学有修复，按文件 diff 人工合并并跑两边测试。

**是否应合并成一个应用：评估后建议不合并。** 合并方案技术上可行——把云息做成 FocusSpace 内的一个「呼吸」模式/Tab，共用壳、触觉、音频 helper、JSON 存储与统计窗，一个仓库一个 Application，满足 Vibe Lab R4/R6，理论上减少重复。但：

- **产品语义冲突**：云息是「一次 3–10 分钟呼吸练习」的单一隐喻产品（云团是主角，全屏安静）；FocusSpace 是信息密度更高的效率工具（计时环 + 木鱼 + 5 通道混音 + 统计），主流程是 25 分钟专注循环。合并后要么 FocusSpace 面板被呼吸/日历挤占，要么云息的极简舞台被工具面板稀释，两个 3 分钟演示路径都变差。
- **赛事与矩阵策略**：RANKING 排程把云息（已完成、独立参赛条目）、FocusSpace（第 2 名新仓）、WordSpace/TraceSpace 列为覆盖不同赛道与六维评分的独立作品；赛规允许同一团队多作品提交，各自锁定 Commit、各自冲奖与 Vibe Lab 在架义务（VIBELAB_RULES §8.4 要求获奖作品保持可下载，合并会让云息的独立提交与在架状态失去载体）。
- **工期风险**：云息 SPEC/实现/验收已完成，合并等于重开其信息架构、窗口与 soak 验证，在距截止 15 天的窗口内会同时危及两个条目；FocusSpace 的 S 级估算建立在「复制壳与内核、只写业务」上，合并会把它变成 M 级。
- **维护与分发**：Vibe Lab 一仓一应用、包名首次提交后不可改（R11）；合并后商店分类、标签、简介与用户预期只能二选一，无法同时承接「冥想放松」与「办公效率」两个搜索入口。

**最终明确建议**：**FocusSpace 与云息保持两个独立仓库、两个应用；FocusSpace 以 vendoring 快照方式复用云息呼吸领域核心（取「复制模块」而非「抽共享库」），呼吸只做番茄休息的可选环节；不合并。** 赛后（2027 Q1）若出现第三个呼吸使用者或两产品都需要持续演进节律内核，再把 `breath/` 抽成独立的 `space-breath-core`（MIT 库，公开 Maven/JitPack 或矩阵内 library 模块），云息与 FocusSpace 同时改为依赖该库；在此之前用「快照 + 测试 + 来源 commit 台账」控制漂移。两个应用之间 MVP 不做 Intent 跳转或构建依赖；未来可在 FocusSpace 呼吸环节提供「在云息中做完整练习」的可选深链（目标包 `io.github.boulea7.cloudbreath`，用户未安装则隐藏），属 v1.1 矩阵联动。

### 5.5 与矩阵其他产品的边界

- 与 **TraceSpace**（`tracespace-xr`，并行规格）：无代码/构建依赖；两者共用 pico-kit 的 spatial-lint、vibelab 校验、R1001 图标与 zero-leak 工具链（复制工具脚本，不共享 Gradle 模块）。
- 与 **WordSpace**（`wordspace-xr` 在建，Apache-2.0）：复用同一套 Spatial Compose 面板规范与双语字符串表模式（思路与 helper 可复制，许可兼容）；无运行时依赖。
- 与 **GazeDrop**（`gazedrop-xr`，独立 App）：MVP 不接自定义音轨导入；v1.1 若做「GazeDrop 投递音轨到 FocusSpace」，只约定 `Downloads/GazeDrop` 目录的 SAF 访问与 `audio/*` 分享 Intent 两个稳定边界，与 TraceSpace 的 GazeDrop 边界同构。
- 与 **HoloVoice**：呼吸引导语音/TTS 列二期，不引入 sherpa-onnx 或麦克风权限。

---

## 6. 依赖与许可证表

原则：MVP 运行时依赖面与已验证的 cloudbreath-xr 基线**对齐**，不新增重型库；所有第三方代码许可为宽松类或平台专有 SDK（不随仓分发二进制）；音频/素材全部 CC0 或本项目原创。下表「核实来源」为本规格写作时（2026-12-04）实际读取的 GitHub LICENSE / Maven POM / 本机已登记台账。

| 依赖 / 资产 | 锁定版本 | 用途 | 许可证 | 核实来源（2026-12-04 核验） |
| --- | --- | --- | --- | --- |
| `com.pico.spatial:bom` 及 `core/foundation/ui:platform/ui:foundation/ui:design/ui:sense/ui:tracking` | BOM **6.3.4** | Spatial Compose、`DefaultWindowContainer`/`WindowContainer`/`Subwindow`/Augment、PICO design 控件、hover/捏合输入链 | **PICO 开发者平台协议专有许可（Spatial SDK EULA），非 OSI 开源**；Gradle 从 `https://artifact.bytedance.com/repository/Volcengine` 拉 AAR，**本仓不提交/不再分发 SDK 二进制**，README 写明需 PICO 开发者账号并接受协议；产出 APK 属协议允许的发布行为 | PICO 开发者协议页 `https://developer-cn.picoxr.com/agreement/`（本次 curl 可访问，标题「PICO 开发者平台」）；仓库白名单与 6.3.4 坐标见 `cloudbreath-xr/docs/VIBELAB_RULES.md` §3.2（引官方《提交要求》）；官方样例 `Pico-Developer/PICO-Spatial-SDK-Sample-SpatialUI` 的 `LICENSE.txt` 本次取到 **Apache-2.0 全文（Copyright 2026 PICO）**——样例许可不覆盖 SDK 本体 |
| `org.jetbrains.kotlin:kotlin-stdlib` 与 Kotlin Gradle/Compose 插件 | **2.1.20** | 语言运行时、Compose Compiler | Apache-2.0 | Maven Central POM `https://repo1.maven.org/maven2/org/jetbrains/kotlin/kotlin-stdlib/2.1.20/kotlin-stdlib-2.1.20.pom` 本次 curl 核验 `<name>The Apache License, Version 2.0</name>`；GitHub `JetBrains/kotlin` 仓 `license/LICENSE.txt`（gh api 列目录确认该文件 11358 字节为 Apache 文本） |
| `androidx.core:core-ktx` | **1.13.0** | Kotlin 扩展、`FileProvider`（如需要） | Apache-2.0 | Google Maven POM `https://dl.google.com/dl/android/maven2/androidx/core/core-ktx/1.13.0/core-ktx-1.13.0.pom` 本次 curl 核验 `<license><name>The Apache Software License, Version 2.0</name>` |
| `androidx.appcompat:appcompat` / `androidx.annotation:annotation` | **1.6.1 / 1.7.0** | 兼容工具与注解（与云息 catalog 同） | Apache-2.0 | AndroidX 统一 Apache-2.0（Google Maven 各构件 POM licenses 段同口径）；版本锁定见 `/Users/ln/Developer/Personal/cloudbreath-xr/gradle/libs.versions.toml`（本次读取） |
| `org.jetbrains.kotlinx:kotlinx-coroutines-android`（Compose/Spatial 传递带入；主代码用 Handler 不直接声明） | 解析锁定（Day1 `./gradlew dependencies` 记录） | Compose 运行时传递依赖 | Apache-2.0 | GitHub `Kotlin/kotlinx.coroutines` 的 `LICENSE.txt` 本次 curl 取到 Apache 2.0 全文；Maven POM `kotlinx-coroutines-android/1.9.0` licenses 段为 Apache-2.0 |
| `junit:junit` | **4.13.2** | JVM 单测（不进 APK） | **EPL-1.0**（测试依赖，不影响分发许可） | GitHub License API `repos/junit-team/junit4/license` 本次经已登录 `gh` 核验 `spdx_id=EPL-1.0` |
| `org.json:json` | **20240303**（仅 `testImplementation`） | JVM 单测中的 JSON 编解码；运行时用 Android 平台内置 `org.json` | **Public Domain**（上游 `stleary/JSON-java` 根 `LICENSE` 当前内容为 `Public Domain.`；Maven POM `<name>Public Domain</name>` 并指向该 LICENSE；本次经 `gh api contents` 与 Maven POM 双重核验） | `https://github.com/stleary/JSON-java/blob/master/LICENSE`；`https://repo1.maven.org/maven2/org/json/json/20240303/json-20240303.pom` |
| Android 平台 API：`MediaPlayer`、`SoundPool`、`AudioTrack`、`Canvas`/`Bitmap`、`SharedPreferences`、`Handler`、`Vibrator`、`org.json` | API 35（min 32） | 音频播放/合成、绘制、存储、触觉 | Android SDK 许可；AOSP 平台代码为 Apache-2.0 | 系统提供，不随仓分发；`compileSdk=35` |
| CC0 音频 5 条：`ambient_rain.ogg`、`ambient_birds.ogg`、`ambient_wind.ogg`、`cue_bell.ogg`、`complete_jingle.ogg` | 复制自 `~/Developer/Personal/pico-asset-library`，与云息同文件 | 三条声景循环 + 呼吸/完成提示音 | **CC0-1.0（Public Domain Dedication）** | `/Users/ln/Developer/Personal/cloudbreath-xr/ASSET_CREDITS.md` 逐条登记并附来源：雨=OpenGameArt「30 CC0 SFX Loops」rubberduck（`opengameart.org/content/30-cc0-sfx-loops`）；林鸟=Freesound #427085 Black_River_Phonogram；风=Freesound #638434 The_Isot_is_Back（标注 loopable）；轻铃=Freesound #846674 NikoletB；完成音=Freesound #619840 CogFireStudios。复制后在 FocusSpace `ASSET_CREDITS.md` 重新逐条登记路径/原始 URL/作者/许可/复制日期；5 条 ogg 合计 1,330,559 字节（约 1.27 MiB），另有 5 个仓内合成 WAV |
| 自合成音频：`white_noise.wav`、`brown_noise.wav`（无缝循环）、`woodfish_clear.wav`、`woodfish_deep.wav`、`woodfish_bell.wav` | 本项目原创，由 `tools/gen_audio.py`、`tools/gen_woodfish.py`（Python 3 标准库，固定随机种子）离线生成并入库 | 白/棕噪声声景、三种木鱼音色 | **MIT（随产品仓）**；生成脚本仅用 Python 标准库（Python Software Foundation License），脚本不进 APK | 本仓 `tools/` 脚本与 `app/src/main/assets/audio/` 产物，git 提交可复现；不使用任何第三方录音 |
| 呼吸内核快照 4 文件 + 其 JVM 测试 | 复制自 `cloudbreath-xr`（Day1 记录 commit SHA） | 休息呼吸节律 | **MIT, Copyright (c) 2026 Boulea7** | `/Users/ln/Developer/Personal/cloudbreath-xr/LICENSE` 本次读取首行「MIT License / Copyright (c) 2026 Boulea7」；复制时在 `THIRD_PARTY_NOTICES.md` 附 MIT 全文与文件头 vendoring 声明（见 5.4） |
| 触觉/系统音效 helper：`SpatialHapticFeedback.kt`、`SpatialAudioCuePlayer.kt` | 复制自 cloudbreath-xr `spatial/`（矩阵自有代码） | 短触觉脉冲、系统选择音 | MIT（同上版权） | 本机源文件 `/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/spatial/` |
| UI 图标 | PICO 6.3.4 内置 `PicoIcons` + 自绘 VectorDrawable/Canvas（木鱼、雨滴、音符、柱状图等） | 全部图标 | PicoIcons 随 PICO SDK EULA 使用；自绘图标 MIT | `wordspace-xr/docs/dev/SPATIAL_API_NOTES.md` 列 6.3.4 可用图标集（Cloud/PlayerPlay/Check/Clock/Volume*/ArrowLeft/ArrowRight/Gear/Info 等）；MVP **不引入** Lucide/Phosphor/Material 图标包；若赛后引入，按 RANKING §5.3 台账保留 Lucide ISC、Phosphor/Tabler MIT、Material Symbols Apache-2.0 署名 |
| `tools/spatial-lint`（Node，零 npm 依赖，Node ≥18） | 从 `pico-space-pro-kit-claude/tools/spatial-lint` 复制 | 空间 UI ergonomics/CE 静态门禁 | 随来源 kit 仓许可（复制时保留其 LICENSE/文件头）；不进 APK、云构建不调用 | 本机路径 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-lint`（TraceSpace SPEC §9 同口径） |
| `tools/vibelab_check.py` + `vibelab_rules.json` + `test_vibelab_check.py` | 从 cloudbreath-xr 复制 | Vibe Lab 仓库/物料/APK 校验 | 团队自有工具（随仓 MIT）；不进 APK | `/Users/ln/Developer/Personal/cloudbreath-xr/tools/`（`vibelab_check.py`、`vibelab_rules.json`、`test_vibelab_check.py` 共 39 个 unittest，规则基准 2026-12-04） |

**明确不引入（MVP）**：Media3/ExoPlayer（Apache-2.0，框架 MediaPlayer/SoundPool 已够用）、Room/KSP/DataStore（JSON + SharedPreferences 足够）、Coil/Glide（无图片）、OkHttp/Retrofit（无网络）、Oboe（无低延迟流式音频需求，SoundPool 足够）、Noice（`trynoice/android-app`，**GPL-3.0**，只参考多轨混音交互、严禁拷代码）、任何 GPL/LGPL/AGPL/CC-NC 依赖与素材。

**许可核验动作（Day1 与 Day10 各一次，结果入 README/soak 报告）**：

1. `./gradlew :app:dependencies --configuration debugRuntimeClasspath > build/deps.txt`，`scripts/verify-licenses.sh` 扫描坐标与 POM 许可，确认无 copyleft；
2. 所有复制文件保留 MIT 头与 `THIRD_PARTY_NOTICES.md`（云息内核、helper、CC0 台账、PICO SDK EULA 说明）；
3. `scripts/check-ip-gate.sh` 扫描产品仓（含资源、测试、README、`vibelab.yaml`）无对标产品名（冥想VR/好心情冥想/宁静心屿/华夏VR/非同梵响/TRIPP/Noice 等）与第三方 IP 词；本 SPEC 位于 `docs/clones/` 调研文档目录，属规格对比用途，门禁脚本对 `docs/` 白名单或仅扫 `app/` 与仓根物料；
4. `.gitignore` 含 `*.aar`、`build/`、`.gradle/`、`local.properties`；不提交 PICO SDK 二进制、keystore、凭据；
5. 音频资产逐文件与 `ASSET_CREDITS.md` 核对（许可、来源 URL、文件大小、循环可用性），自合成脚本可一键再生成并与入库产物比对。

---

## 7. 数据与隐私（离线优先）

### 7.1 本地数据模型与持久化

不引入 Room/DataStore/序列化插件：设置走 `SharedPreferences("focusspace_settings")`，业务数据走 `filesDir/focusspace/focus-log.json`（org.json + 原子写，模式与云息 `journal.json` 相同）。

`focus-log.json`（`schemaVersion=1`）结构：

```json
{
  "schemaVersion": 1,
  "updatedAtEpochMs": 1796349600000,
  "sessions": [
    {
      "id": "fs-20261204-1796349600000",
      "date": "2026-12-04",
      "kind": "focus",
      "roundIndex": 1,
      "cycleIndex": 1,
      "plannedMinutes": 25,
      "actualSeconds": 1500,
      "completed": true,
      "startedAtEpochMs": 1796348100000,
      "endedAtEpochMs": 1796349600000,
      "soundChannels": {"rain": 0.4, "birds": 0.0, "wind": 0.0, "white": 0.0, "brown": 0.0},
      "fishTaps": 12
    }
  ],
  "fishTapsByDate": {"2026-12-04": 128},
  "bestComboByDate": {"2026-12-04": 17}
}
```

- `kind` 取值 `focus` / `short_break` / `long_break`；休息段只记录、不计专注分钟。`date` 为设备本地时区 `yyyy-MM-dd`。
- `completed=true` 仅当专注块活跃时长达到计划值（自然完成）；提前结束为 `false`。提前结束且 `actualSeconds >= 60` 仍计专注分钟与打卡日；不足 60 s 留记录但不计分钟、不点亮（沿用云息 60 s 规则）。
- 木鱼计数每次敲击更新内存聚合，写盘合并 300 ms 并在 `Application.onStop` 强制落盘；`fishTapsByDate` 为当日总击数，`bestComboByDate` 为当日最长连击（连击窗口 2000 ms，纯函数可测）。
- 写入：`focus-log.json.tmp`（flush + `fd.sync()`）→ 旧主文件复制为 `focus-log.json.bak` → 同目录 rename；读取顺序主文件 → `.bak` → 主备皆坏则把坏文件改名 `focus-log.corrupt-<epochMs>` 隔离，以空库启动并在 W1 顶部状态条提示 `store_corrupt`，不崩溃。

设置键（SharedPreferences，均有默认值）：`locale`（`zh-CN` 默认 / `en-US`）、`reduceTransparency`(false)、`textScale`(1.0/1.15/1.3)、`reduceMotion`(false)、`hapticsEnabled`(true)、`cueSoundEnabled`(true)、`cueVolume`(0.35)、`woodfishTimbre`(`clear` 默认/`deep`/`bell`)、`fishScale`(0.8–1.4，默认 1.0)、`breathEnabledDefault`(false)、`breathMode`(`box` 默认/`478`/`resonant`)、`focusPreset`(`25` 默认/`50`/`custom`)、`customFocusMin`(25，1–120)、`customShortMin`(5，1–30)、`longBreakEnabled`(true)、`longBreakMin`(15，最短 5)、`roundsBeforeLong`(4，可选 2/4/6)，以及 5 个通道各自 `sound_<ch>_enabled` 与 `sound_<ch>_volume`（rain 默认开、0.4；其余默认关、0.5）。

### 7.2 统计纯函数口径（`FocusStats` / `FishStats`，JVM 测试锁定）

- 今日专注分钟 = 当日 `kind=focus` 且 `actualSeconds>=60` 记录的 `floor(sum(actualSeconds)/60)`；今日番茄数 = 当日 `completed=true` 的专注块数（提前结束不计番茄，防止统计注水，与 3.5 第 6 条一致）。
- `streak`：从今天向前连续存在「≥60 s 专注段」的日期数；今天无记录但昨天有则从昨天起算；断签即止。
- 近 7 日柱图：含今天的 7 个本地日期键，每柱为当日专注分钟，0 也画柱并标数值。
- 月历 42 格按当日专注分钟分五档填充：0 / 1–24 / 25–49 / 50–99 / ≥100；打卡日另加对勾（不仅靠颜色），今天渐变 rim；可翻历史月、不可翻到当前月之后。
- 最近记录取 sessions 倒序前 20 条；W2 只读收集同一 `FocusController.state`，不持数据副本。
- 设置内提供「清空全部统计」（确认卡 + 24 dp 破坏性间距）：删除 `focus-log.json` 与 `.bak` 并重置内存仓库；不影响设置项。

### 7.3 离线与网络边界

Manifest 不声明 `INTERNET`，应用在技术上无法发起网络连接；CI grep 门禁确认 main 源码无 `HttpURLConnection|OkHttpClient|Retrofit|Firebase|Bugly|Sentry|Analytics`（注释/文档除外）。无账号、无登录、无云同步、无排行榜、无崩溃/分析 SDK、无广告、无远程字体/音频/图片；全部音频随 APK 分发（CC0 复制件 + 仓内脚本合成件）。飞行模式下完成配置→计时→声景→木鱼→统计→设置全流程为验收项。`android:allowBackup="false"`，数据不进系统云备份，卸载即清除。

### 7.4 权限与设备能力清单（逐项说明用途）

| Manifest 声明 / 能力 | 类别 | 用途 | 明确不申请 / 不使用 |
| --- | --- | --- | --- |
| 无任何 `uses-permission` | — | 本产品不需要敏感权限；与云息 Manifest 同基线（2026-12-04 读取 `/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/AndroidManifest.xml`，确认其零 uses-permission） | 不声明 `INTERNET`、`VIBRATE`、`RECORD_AUDIO`、`CAMERA`、存储全量、`POST_NOTIFICATIONS`、`EYE_TRACKING`、`HAND_TRACKING`、`com.picovr.permission.SPATIAL_DATA` |
| `<uses-feature android:name="android.hardware.vr.headtracking" android:required="false"/>` | 硬件特性 | 声明可在 VR 头显运行；非强制，普通 Android 设备也可安装用于构建与部分测试 | 业务不读取头部姿态；计时不依赖头姿 |
| meta `pico.spatial.use_experimental_api=1` | SDK 开关 | Spatial SDK 6.3.4 空间多窗/UI DSL 必需 | 不是权限，不涉及数据采集 |
| meta `icon.3d.list` / `icon.sdf.list` | 图标资源 | PXRC-R1001 三层 1024 图标与 SDF 深度掩码 | — |
| 注视 hover + 裸手捏合 | 系统输入链 | PICO OS 把眼动命中、手部捏合与手柄事件派发给面板；PICO design 控件自动接好 hover/捏合/扳机 | App 不申请眼动/手部运行时权限、不读眼动或关节数据；木鱼自定义手势只消费 Compose 面板指针事件 |
| 触觉 | SDK 能力 | 复用云息 `SpatialHapticFeedback`，经 `LocalHandControllerHaptic` 发短脉冲（敲击 45/180 Hz/18 ms、确认 32/220 Hz/14 ms），无运行时环境 try/catch 静默 | 不走 Android `Vibrator`，故无需 `VIBRATE` 权限；设置可关 |
| 音频播放 | 系统 API | `MediaPlayer` 五通道循环混音、`SoundPool` 木鱼低延迟 | 不录音、不申请麦克风；音频焦点丢失按 3.7 处理 |
| 文件存储 | 应用私有目录 | `filesDir/focusspace/` 存 JSON；MVP 无外部文件访问 | 不申请存储权限；v1.1 若加 GazeDrop 音轨导入再走 SAF 逐次授权 |

`PRIVACY.md` 按 Vibe Lab《中国大陆应用内容准则》（`cloudbreath-xr/docs/VIBELAB_RULES.md` §7.4 引官方页，2026-12-04 取证）要求写简体中文、可正常打开，结构对齐云息 `PRIVACY.md`：核心承诺（无网络/无账号/无收集/数据仅本地/开源可审计）、数据表与用途、权限逐项说明、第三方共享（无；PICO Spatial SDK 与 AndroidX 是平台/基础库，不通过它们发送用户数据）、查询与删除途径（应用内「清空全部统计」+ 卸载）、反馈邮箱或 GitHub issues、生效日期与版本。商店隐私问卷与 `PRIVACY.md` 口径必须一致。

---

## 8. 性能预算（90 Hz / 热 / 内存 / 包体 / 启动）

设备依据：PICO Space Pro（B3110，SM8850P 8 核 Oryon，16 GB LPDDR5X；双 4K Micro-OLED 90 Hz；Shared Space 活跃多窗实测 `MemAvailable ~4.25 GB`，90 Hz 合成器是不可挤占红线），数字取自 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/SM8850P_OFFLINE_BENCHMARKS.md`（2026-12-04 读取：`MemTotal 15,770,192 kB`、Shared Space `MemAvailable ~4.25 GB`、zRAM 20 GB）。本应用无模型、无 3D、无视频解码，预算远低于该红线。

| 维度 | 预算 / 目标 | 测量方法与门禁 |
| --- | --- | --- |
| 显示帧率 | 90 Hz 模式下 W1/W2 交互稳态 App 帧 ≥ 80 fps；木鱼连敲与滑块拖拽段 `gfxinfo` 90 百分位帧 ≤ 11.1 ms（90 Hz 周期）、Janky frames 比例 < 5%；soak 无 ANR | `adb shell dumpsys gfxinfo io.github.boulea7.focusspace reset` 后分段操作，取 `Total frames/Janky frames/90th/95th/99th`；或 `spacepro xr soak-test --package io.github.boulea7.focusspace --duration 1800 --interval 30`（轮询 PID 存活、PSS 趋势、logcat FATAL/ANR） |
| 主线程帧成本 | 200 ms tick 只做时间计算与 StateFlow 更新；Canvas 每帧绘制（计时环/木鱼/光环粒子/柱图）App 侧 ≤ 6 ms，留 ≥5 ms 给系统合成；敲击动画重启不排队；主线程零文件 IO、零音频解码 | 代码审查（文件/JSON 全走单线程 Executor）+ `gfxinfo`；连敲段可用 `spacepro xr perfetto` 抓 Perfetto 抽查 |
| 音频资源 | 5 个循环 `MediaPlayer` + 1 个 `SoundPool`（3 个木鱼 WAV 各 < 60 KB，SoundPool maxStreams ≥ 8）；连敲 20 次不丢拍、不耗尽流、不叠加爆音；soak 后播放器实例与文件句柄不增长 | logcat 按 `MediaPlayer`、`SoundPool`、`AudioTrack` 标签过滤错误；`ls -l /proc/<pid>/fd` 计数音频句柄前后对比；`dumpsys media_player` 实例数（完整采样命令见 §9） |
| 内存 | APK ≤ 40 MB（目标；5 条 CC0 ogg 约 1.27 MiB + 自合成 WAV 控制在约 1 MiB 内 + 矢量/图标，对照宁静心屿 2.13 GB 的反面）；运行 PSS 稳态 ≤ 350 MB（目标）、红线 500 MB；soak 第 5 分钟后稳态，末 10 分钟均值相对第 5–10 分钟增长 < 20%，无单调线性泄漏 | 每 5 分钟运行 `adb shell dumpsys meminfo io.github.boulea7.focusspace` 并提取 `TOTAL PSS`/`TOTAL RSS`（管道命令见 §9 采样块）；看 Java heap/Graphics 分项；soak-test `--json` 留趋势 |
| 热 | 30 分钟循环不触发热限流：`dumpsys thermalservice` 无 `THROTTLING/SEVERE/CRITICAL`；各 thermal_zone 温度末 10 分钟趋平；真人佩戴无烫感/眩晕主诉 | 每 5 分钟采集 `dumpsys thermalservice` 的 `mStatus`/`ThermalStatus` 与 `cat /sys/class/thermal/thermal_zone*/temp`（完整命令见 §9）；390 g 外置计算盒保持通风、不放入密闭口袋 |
| 启动 | 冷启动到 W1 主面板可交互 ≤ 3 s；首帧即渲染默认配置与木鱼矢量，日志/存储加载在 IO 线程不阻塞首帧 | `adb shell am start -W -n io.github.boulea7.focusspace/.platform.FocusActivity` 取 TotalTime，录屏帧核对可交互时刻 |
| 存储 | 应用私有数据 ≤ 10 MB（JSON 单条会话约 0.3–0.4 KB；按每天 20 段、一年 365 天计约 2–3 MB；无图片/缓存目录） | `du -sh /data/data/io.github.boulea7.focusspace`（真机 shell/run-as） |
| 窗口/句柄 | W2 开关 30 次后 WindowContainer 与 Activity 数恒定、无重复容器；无 Compose 树/位图/音频句柄泄漏 | 在 `dumpsys window`、`dumpsys activity activities` 输出中检索 `focusspace`（命令见 §9）；logcat 无反复容器创建异常 |
| 包体与对齐 | 仅 `arm64-v8a`；APK 通过 `zipalign -c -P 16`；无自研 `.so`（若 Spatial 传递含 `.so` 则 ELF `p_align ≥ 0x4000`）；R1001 三层图标与 SDF meta 齐备 | `python3 -I tools/vibelab_check.py`（检测到 APK 自动跑对齐/ELF 检查）；`unzip -l app-release.apk` 核对 ABI 与资源 |

工程约束：粒子/光环用 `remember` 动画状态加时间戳驱动，敲击事件取消旧动画重启；`reduceMotion` 下粒子与弹簧降级为一次 alpha 闪烁/80 ms 线性；hover 路径不播音、不震动、不加载资源；JSON 写盘合并 300 ms；`.ogg/.wav` 加入 `androidResources.noCompress` 防止 asset 压缩导致 `MediaPlayer` 失败；不使用 zRAM 强塞任何大对象（本应用工作集远低于 `MemAvailable` 红线）。

---

## 9. 30 分钟稳定性方案（Soak 验收脚本）

对应赛事准入第 3 条「连续运行 30 分钟无崩溃、卡死或数据丢失」。提交前在 Space Pro 真机（PICO OS 6、Spatial SDK 6.3.4）执行至少一轮完整脚本化加真人佩戴循环，记录输出与判据到产品仓 `docs/soak-focusspace-<date>.md`（报告中设备序列号脱敏，不进公开仓）。按任务约束 Agent 不运行 adb；以下命令由用户本人在真机执行，Agent 负责脚本、判据与报告模板。

**前置**：设备电量 > 80% 或接电；安装候选 APK；记录压测前 `MemAvailable` 与 thermal 基线；准备中英双语与字号切换清单。

**底层自动监护（可选但推荐）**：

```sh
spacepro xr soak-test --package io.github.boulea7.focusspace \
  --duration 1800 --interval 30 --json | tee docs/soak-focusspace-<date>-auto.json
```

该命令轮询 PID 存活、`dumpsys meminfo` PSS 趋势与 logcat FATAL/ANR（`spacepro xr soak-test --help` 2026-12-04 核验）；它不替代业务循环。

**30 分钟业务循环（每轮约 4–6 分钟，共 6 轮）**：

1. 冷启动：`am start -W` 记录 TotalTime；首屏核对默认 25/5、雨通道开 40%、木鱼清亮音色、W2 状态点。
2. 配置轮：切 `50/10` 与自定义（专注 1 分钟、短休 1 分钟加速）；拖全部 5 个音量滑块；轮次切 2/4/6；语言中→EN→中；切实底/大字号/减动效各一次。
3. 计时轮：开始 → 运行 60–90 s → 暂停核对环与数字冻结、声景 pause → 继续无缝接续 → 1 分钟自然完成，核对完成面板、轻铃、触觉、`focus-log.json` 新 session 与 W2 数字同次刷新；再走一次「结束并记录」（分别制造 ≥60 s 与 <60 s 两段，核对 60 s 规则）。
4. 轮次与呼吸轮：自定义专注 1 分钟 + 短休 1 分钟、轮次选 2，连跑两个专注块验证长休触发（长休 15 分钟用「跳过休息」推进，或把 `longBreakMin` 调到最短档）；每个短休开启呼吸引导并依次切 box/478/resonant，核对相位环、相位秒数与云息常量逐值一致，且呼吸层不改变番茄倒计时。
5. 木鱼压力轮：注视木鱼捏合或按 `K` 快速连敲 50 次（5 组 ×10，组间停 3 s 使 combo 超时归零）；三种音色各连敲 10 次并即时试音；用双手缩放（若真机映射）/`[` `]`/缩放滑块改 `fishScale` 各 2 次；核对计数、combo、光环粒子、触觉、声音每次一致。
6. 声景压力轮：5 通道全开、音量置不同值保持混音 ≥ 5 分钟；逐通道开关 2 轮；用系统音乐或系统语音抢占音频焦点一次，验证焦点丢失暂停与 GAIN 后恢复路径不崩。
7. 多窗轮：打开 W2 核对四大数字、7 日柱图、月历格、最近记录与 W1 一致；W2 开关每轮 5 次、全程累计 ≥ 30 次；月历翻月 3 次；设置 Subwindow 开关各 2 次并验证 Esc 返回优先级（设置→确认卡→完成面板→READY→退出）。
8. 持久化演练（≥2 次）：`adb shell am force-stop io.github.boulea7.focusspace` 后重启，核对设置、当日敲击数与统计保留；确认 `focus-log.json` 可被 org.json 解析且 `.bak` 存在；在 debug 包上由用户经 `run-as` 制造主文件损坏，验证从 `.bak` 恢复或主备皆坏隔离 + `store_corrupt` 提示。
9. 每 5 分钟采样：

```sh
adb shell dumpsys meminfo io.github.boulea7.focusspace | grep -E "TOTAL PSS|TOTAL RSS"
adb shell dumpsys gfxinfo io.github.boulea7.focusspace | grep -E "Total frames|Janky frames|90th|95th|99th"
adb shell dumpsys thermalservice | grep -E "mStatus|ThermalStatus" | head
adb shell 'for z in /sys/class/thermal/thermal_zone*; do echo "$z $(cat $z/type) $(cat $z/temp)"; done'
adb logcat -d | grep -E "FATAL EXCEPTION|ANR in|E AndroidRuntime|MediaPlayer|SoundPool" | tail -80
```

**通过标准（全部满足才可提交）**：30 分钟 0 崩溃、0 ANR、无卡死，每轮主流程 ≤ 6 分钟；进程除 force-stop 演练外始终存活；W2 开关 30 次窗口/Activity 数恒定；PSS 第 5 分钟后稳态、末 10 分钟均值增长 < 20% 且无单调泄漏；帧率达 §8 预算；热无 throttling 且温度趋平；JSON 多次原子写后合法、kill 不丢数据；连敲 50 次无漏计/重计/丢音；5 通道混音无爆音、循环无明显接缝、句柄不泄漏；`spatial-lint --strict` 0 error、JVM 单测全绿、`check-ip-gate/zero-leak/verify-licenses` 三门禁通过。另录 < 3 分钟真实实录素材，前 15 秒固定为「注视木鱼捏合 → 光效触觉计数 → 番茄开始 → 多轨声景 → W2 联动」。

---

## 10. 测试计划

### 10.1 JVM 单元测试（`app/src/test`，`./gradlew testDebugUnitTest`，JDK 21）

纯逻辑层全覆盖，测试类与第 2 章编号一一对应：

| 测试类 | 覆盖点 |
| --- | --- |
| `PomodoroEngineTest` | 假时钟注入：25:00 自然完成、暂停冻结剩余、恢复续算、模拟后台 10 分钟大 tick 不丢时间、轮次 1→n→长休切换、自定义值 clamp（专注 1–120、短休 1–30、长休 5–60）、放弃/跳过语义、RUNNING 中改配置不影响当前会话 |
| `BreathPatternsTest` / `BreathTimelineTest`（vendored 快照） | 三模式相位毫秒常量与云息 SPEC §4.1 表逐值一致（box 4000×4；478 吸 4000/屏 7000/呼 8000；resonant 吸 5500/呼 5400）；半开区间相位切换、周期循环、`plannedMs` 传任意休息时长（1–30 分钟）下进度正确；`BreathMotion.fullness` 端点值与 reduceMotion 线性降级 |
| `FocusCodecTest` | `FocusLogData` JSON 往返；缺字段给默认；坏 JSON 抛可捕获异常；未知 `schemaVersion` 处理；`soundChannels` 缺键默认 0 |
| `FocusLogStoreTest`（临时目录） | 原子写后 JSON 合法；`.bak` 为上一版；主文件损坏从 bak 恢复；主备皆坏隔离为 `*.corrupt-*` 并返回空库；300 ms 合并写不丢最后状态 |
| `FocusStatsTest` | 今日分钟/番茄口径（completed 计番茄、≥60 s 计分钟、<60 s 不计）；streak 今天有记录/今天无从昨天起算/跨月/断签；7 日聚合键；月历五档与翻月边界；最近记录截断 20 条 |
| `FishStatsTest` | 跨日聚合；combo 2000 ms 超时归零；bestCombo 取 max；假时钟驱动连敲 50 次的计数与 combo 序列 |
| `I18nCompletenessTest` | `FocusStrings` 为数据类且 zh/en 两份构造字段齐全；参数化键（`fish_combo`、错误码）键集合一致；扫描 main 源码确认除 `FocusStrings` 与 `res/` 外无用户可见中文字面量（注释允许） |
| `AudioGeneratorReproTest` | 固定种子重跑 `gen_audio.py`/`gen_woodfish.py` 后 WAV 与入库产物采样率/时长/峰值一致（或 SHA-256 比对）；木鱼 WAV < 60 KB；噪声循环首尾样本差在阈值内 |

### 10.2 仪器测试（`app/src/androidTest`，Space Pro；`./gradlew assembleDebugAndroidTest`）

- `FocusManifestTest`：断言 Manifest 无 `INTERNET`、无任何 `uses-permission`（headtracking 是 `uses-feature`）；`pico.spatial.use_experimental_api` 与 `icon.3d.list/icon.sdf.list` meta 存在；FocusActivity 有 LAUNCHER intent-filter 与全量 `configChanges`、`launchMode=singleTask`。
- `FocusLogInstrumentedTest`：真实 `filesDir/focusspace/` 原子写/备份/损坏恢复；`SharedPreferences("focusspace_settings")` 写入与默认值恢复。
- `AudioAssetsInstrumentedTest`（QuietTestRunner 模式，不启动空间窗口）：5 条 ogg 与 5 个 wav 均能经 `AssetFileDescriptor`/`MediaPlayer` 创建数据源；5 通道 `MediaPlayer` 实例化与 release 无异常；`SoundPool` 加载 3 个木鱼 WAV 成功且 play 不抛。
- 窗口 DSL、眼手/捏合、90 Hz 表现不做仪器自动化，列入 §10.4 真机手工矩阵。

### 10.3 静态门禁与 CI

- GitHub Actions（`ubuntu-latest` + JDK 21 + Android SDK 35）：`./gradlew testDebugUnitTest assembleDebug assembleRelease assembleDebugAndroidTest`；`node tools/spatial-lint/cli.mjs --strict .`（CE-008 滚动兜底、CE-011 Subwindow 有关闭、SP-ERG-001 60 dp 热区、SP-PXRC-R1001 图标）；`python3 -I tools/vibelab_check.py`；`scripts/check-ip-gate.sh`、`scripts/zero-leak-audit.sh`、`scripts/verify-licenses.sh`。
- 本机构建口径与云息 SPEC §10 一致：`JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 ANDROID_HOME=$HOME/Library/Android/sdk ./gradlew --offline assembleDebug testDebugUnitTest`；云构建用 JDK 17 跑 `./gradlew assembleRelease`（unsigned APK）。
- 设备测试不在 CI（无真机），Day9/Day10 在 Space Pro 执行并把输出附入 soak 报告。

### 10.4 真机手工验收矩阵（Day9–10，用户本人执行 adb 与佩戴）

- 三通道全流程各一遍：纯裸手眼手（不持手柄）、手柄射线、纯键盘（Tab/Enter/Space/K/S/G/Esc/方向键），均走完「1 分钟自定义 → 开始 → K 连敲 10 → 暂停 → 结束并记录 → 打开 W2」。
- 眼手专项：注视木鱼 hover 高亮与捏合 50 次的命中率/漏计；滑块捏合拖拽；PICO design 控件扫过零震动（主观 + 触觉日志）。
- 音频专项：5 通道叠加 10 分钟无爆音/接缝；连敲 20 次 SoundPool 不丢；音频焦点抢占与恢复。
- 显示与无障碍：zh/en × 标准/大字号 × 透明/实底截图回归，无截断/重叠；色值对比审查 + 真机目检 ≥ 4.5:1；减少动效下粒子/弹簧降级。
- 多窗与返回：W1+W2 同屏可见可操作；W2 开关 30 次窗口数恒定；Esc/手柄 B 按 3.10 优先级逐层关闭（含 W2、设置、确认卡）。
- 离线与权限：飞行模式全流程；`adb shell dumpsys package io.github.boulea7.focusspace` 的权限/特性列表与 §7.4 一致。
- 性能与稳定性：按 §8 表采集帧率/内存/热/启动；按 §9 完成 30 分钟 soak。

---

## 11. 里程碑 Day1–Day10（对齐 2026-12-19 提交）

> 日历映射与 TraceSpace 冲刺表一致：Day1=2026-12-05（六）… Day10=12-14（一）；12-15–16 回归缓冲，12-17 物料冻结，12-18 模拟提审，12-19 09:00（UTC+8）前提交。2026-12-04（今天，周五）完成本 SPEC 与建仓准备；音频生成脚本、木鱼/海报品牌源可在 Day1 前并行。总投入估算 8–12 人日（RANKING §3.2 的 S 级 1–2 周口径，含真机与物料）；可由 haiku 子代理按本章任务扇出实现，sonnet/主代理做关键评审与真机验收。

| 日 | 日期 | 当日结束的可验证产物 |
| --- | --- | --- |
| **Day1** | 12-05 六 | 建 `focusspace-xr` 仓（git init、GitHub `Boulea7/focusspace-xr`、MIT LICENSE、README 骨架、`.gitignore`、GitHub Actions）；以 cloudbreath-xr 的 vibelab-starter 壳为基线改名换包（Application/Activity/Manifest/R1001 meta/`vibelab_check.py`+`test_vibelab_check.py`/spatial-lint）；vendoring 呼吸内核 4 文件 + 2 个测试类（文件头 `FOCUSSPACE-VENDOR` 声明、记录云息快照 commit SHA、`THIRD_PARTY_NOTICES.md`）；`assembleDebug` 通过且 vendored 测试全绿；`python3 -I tools/vibelab_check.py` 无 FAIL |
| **Day2** | 12-06 日 | 领域层：`PomodoroEngine` + 模型 + 假时钟单测（第 2 章第 3 项验收）；`FocusLogStore/Codec` 原子写/bak/损坏隔离 + 单测；`FocusStats/FishStats` 纯函数 + 单测；SharedPreferences 设置键表与默认值 |
| **Day3** | 12-07 一 | `FocusController` 单例 + `FocusState` StateFlow + 200 ms 主线程 tick + 单线程 IO 执行器；`FocusTokens`（深靛舱体/青蓝/暖木琥珀/暖金/松绿）；`FocusI18n/FocusStrings` 中英表与即时切换持久化；W1 骨架（顶栏、时长/轮次分段、滑块组、主 CTA、Augment 胶囊）；i18n 键齐全测试 |
| **Day4** | 12-08 二 | `TimerRing` Canvas 环 + `mm:ss`（环与数字均为引擎时间纯函数）；阶段文案与 `第 n/4 轮`；复制 `cue_bell.ogg` 并接阶段轻铃与 `SpatialHapticFeedback`；开始/暂停/继续/结束确认卡全状态机；会话落账打通；W1 与 Controller 联调 |
| **Day5** | 12-09 三 | 音频资产：复制云息已登记 3 条 CC0 声景 + `cue_bell`/`complete_jingle` 共 5 条，建 `ASSET_CREDITS.md` 逐条台账；`tools/gen_audio.py` 固定种子生成白/棕噪无缝循环 WAV；`SoundscapeMixer` 五通道 MediaPlayer（800 ms 淡入淡出、暂停保留位置、焦点处理、release）+ 通道行 UI 与音量持久化；资产可加载仪器测试通过 |
| **Day6** | 12-10 四 | `tools/gen_woodfish.py` 合成 3 音色 WAV；`WoodfishPlayer`（SoundPool）；`WoodfishWidget` 原创 Canvas 木鱼（木色渐变/木纹弧线/180 ms 形变）+ hover 高亮 + 捏合/扳机/`K`/聚焦 `Space` 触发；光环扩散 + 光粒 + combo 2 s 窗口 + 计数；敲击/缩放手势仲裁与 `detectTransformGestures`，按钮与 `[`/`]` 等价缩放；**真机 spike：裸手双手捏合是否映射 Compose 多指针，结论回写 3.8** |
| **Day7** | 12-11 五 | W2 `StatsWindow`（固定 id `focus_stats`，720×820 dp）：四大数字、7 日 Canvas 柱图（柱顶数值、不仅靠颜色）、月历 42 格、最近 20 条；`LocalSpatialNavigator` 固定 id 幂等开关；W1/W2 同单例实时同步；W2 开关 30 次窗口数核对（真机可延至 Day9） |
| **Day8** | 12-12 六 | 休息呼吸集成：vendored `BreathTimeline/BreathMotion` 驱动 FocusSpace 自己的相位环（圆环缩放/明暗映射，非云团）+ 三模式选择 + 默认开关；设置 Subwindow 全项（语言、实底高对比、大字号两档、减少动效、触觉、提示音开关音量、木鱼音色、呼吸默认、关于/许可）；语义与 60 dp 热区走查；`spatial-lint --strict` 0 error；全量中英截图 |
| **Day9** | 12-13 日 | **Space Pro 真机第一轮**（用户执行）：三通道全流程；木鱼 50 连敲与音频压力；5 通道混音；W2 多窗；采集 gfxinfo/meminfo/thermal/启动；飞行模式与权限列表核对；修阻断 bug；R1001 三层图标与 store 图标/海报脚本产出首版 |
| **Day10** | 12-14 一 | **30 分钟 soak 执行 + 报告**（第 9 章全部循环与采样）；force-stop/损坏恢复演练；按结果修 bug 并回归；出 release/debug APK + SHA-256 + 16 KB 对齐校验；README/PRIVACY/THIRD_PARTY_NOTICES/ASSET_CREDITS 定稿；锁定候选 Commit |
| 缓冲 | 12-15–12-16 | 第二轮真机/soak 回归；zh/en × 字号/实底截图；海报 2560×1440、方海报 1024²、详情图 1–3 张；<3 分钟实录剪辑（木鱼钩子前 15 秒） |
| 材料 | 12-17 | `vibelab.yaml` 填真实字段（AI 工具/模型如实、repo_url、标签/features、容器 id）；中英简介与参赛前缀首行；记录 40 位 Commit SHA；GitHub 仓公开检查（LICENSE/NOTICE/README/CI） |
| 提审 | 12-18 | 按准入六条模拟提审；`vibelab_check.py` + 三门禁 + zero-leak 全仓扫描；物料尺寸/体积逐项校验；用户本人在 Vibe Lab/赛事表单建草稿并上传 APK 与物料 |
| 提交 | 12-19 上午 | 09:00 截止前留网络缓冲，由用户本人提交；提交后保留截止前修改重提窗口（最后一次有效提交替代旧版） |

分工边界：Agent 只写代码/文档/脚本、跑 JVM 单测与静态门禁、产出物料源文件；**adb 安装与真机操作、soak 佩戴、git commit/push、Vibe Lab/赛事提交均由用户本人执行**（与云息 SPEC §9.2 末条及本任务约束一致；本任务不 commit、不 push，另有自动同步流程）。

---

## 12. 风险与对策

| # | 风险 | 概率 | 影响 | 对策 / 验证 |
| --- | --- | --- | --- | --- |
| R1 | 木鱼快速连敲漏计/重计、SoundPool 流耗尽或叠加爆音——直接命中对标「木鱼为什么拿不起来」「优化敲击」差评，是名场面成败点 | 中 | 高 | 敲击统一经 Controller 单例计数；动画重启不排队；SoundPool maxStreams ≥ 8、音色 WAV < 60 KB；`FishStatsTest` 假时钟 50 连敲 + Day9 真机 50 次逐次核对；音频失败降级为光效+触觉+计数且不崩（3.6.6） |
| R2 | 裸手捏合对自定义木鱼区的指针映射/命中率不如系统控件；双手缩放可能不映射为 Compose 多指针 | 中 | 中 | 主敲击路径用 PICO design 可点包含形状 + `spatialHoverEffect`，不依赖自定义手势；双手缩放仅增强，按钮/滑块/`[` `]` 完整等价；Day6 真机 spike 并回写 3.8；三通道等价验收 |
| R3 | 5 通道 MediaPlayer 长时混音泄漏、音频焦点异常或循环接缝，soak 出音频事故 | 中 | 高（准入③） | 复用云息已验证多 MediaPlayer 模式与 `DisposableEffect` 释放；800 ms 淡入淡出；soak 含 5 通道 5 分钟混音、开关 2 轮、焦点抢占；fd/实例计数前后对比；噪声用周期化 + 首尾交叉淡化生成且脚本可复现 |
| R4 | 计时在后台/摘头显/ tick 间隙不准或丢会话 | 低 | 高 | 截止时间戳 + 暂停剩余模型，tick 只驱动重绘；`PomodoroEngineTest` 覆盖 10 分钟大 tick；MVP 不做后台服务（2.2 已声明），进程存活期间准确；force-stop 演练验证已落账记录不丢 |
| R5 | `focus-log.json` 并发写/损坏导致统计清零或启动崩溃 | 低 | 中 | tmp+fsync+rename+`.bak`+corrupt 隔离；单线程 IO 执行器 + 300 ms 合并；Codec 全字段默认；`FocusLogStoreTest` 覆盖；soak 损坏演练 |
| R6 | 30 分钟佩戴热降频/掉帧，或深色玻璃 + 粒子造成视疲劳 | 中 | 中 | §8 预算留足余量（纯 2D Canvas、无模型）；每 5 分钟帧/热采样；提供减动效/实底/大字号降级；团队佩戴记录；必要时下调粒子数与重绘频率 |
| R7 | 10 天冲刺与 TraceSpace/WordSpace/Neon 并行扇出，人力与真机时段竞争（12-04–12-18 线下真机测期仅周五/六/日办公室场次） | 高 | 中 | 本 SPEC 冻结 18 项 MVP 与不做清单；Day1 复制成熟壳与呼吸内核，风险集中在业务层；haiku 扇出 + 关键评审；真机优先用自有 Space Pro 的 12-12/13 周末；12-15–19 留 5 天缓冲；非 MVP 项一律不插入 |
| R8 | 电子木鱼内容触碰封建迷信审核边界（Vibe Lab 规则 §7.4 禁算命/作法/画符等邪教封建迷信内容） | 低 | 高（准入⑤） | 定位减压玩具与计数工具；无经文、无法事、无宗教符号/文案；反馈只用「+1」「连击 xN」中性游戏化语言；原创木鱼造型不仿特定宗教法器；`check-ip-gate.sh` 含宗教/IP 词表；简介与隐私口径中性 |
| R9 | 素材/许可瑕疵：CC0 登记不全、误带 CC-BY、合成脚本不可复现、PICO SDK 二进制误入库 | 低 | 中 | `ASSET_CREDITS.md` 逐文件登记路径/URL/作者/许可/日期；只复制云息已登记 5 条；自合成音频固定种子可再生成比对；`verify-licenses.sh` + `.gitignore` 排除 `*.aar`；`THIRD_PARTY_NOTICES.md` 完整；Day1/Day10 两次核验 |
| R10 | 参赛物料/R1001/文案长度/赛事前缀位置返工 | 中 | 中 | 复用云息 `make_icon.py`/`make_poster.py`/`vibelab_check.py` 与已过校验的规格；12-17 冻结；slogan ≤80 字符、description ≤1000 字符、name ≤50 字符；前缀按团队口径放简介首行，12-18 对照当期表单/FAQ 复核（VIBELAB_RULES §10 待复核 #1） |
| R11 | 评审环境无 Space Pro 或只能看视频/模拟器 | 中 | 中 | 全功能离线、无权限弹窗、秒开；实录视频前 15 秒名场面；README 写清构建与三通道操作；全球 Devpost 赛区（2027-02-01，官方模拟器 + pico-cli 可评审）作为赛后第二窗口，不影响中国区提交 |
| R12 | 与云息边界执行漂移：顺手合并呼吸状态机、复制过多云息代码、两仓品牌/包名混淆 | 低 | 中 | §5.4 冻结复用清单（仅 4 个内核文件 + 2 个 helper）与不复制清单；包名 `io.github.boulea7.focusspace`、品牌 FocusSpace/专注舱；产品资源与文案不得出现 Cloudbreath/云息业务文案（文档对比除外）；实现冲突先改本 SPEC |
| R13 | 子代理扇出实现质量参差（计数/时间/JSON 等纯逻辑被写成 UI 状态） | 中 | 中 | 所有计时/统计/木鱼聚合必须在纯 Kotlin domain 层并带单测，UI 只 collect；任务卡按第 2 章 18 项验收标准与第 10 章测试类拆分；合并前跑全量单测 + lint + 门禁，关键路径由主代理评审 |

---

## 13. 开源许可证选择与理由

**决策：`focusspace-xr` 产品代码、原创 UI/木鱼矢量/图标与自合成音频脚本及产物整体采用 MIT License（Copyright (c) 2026 Boulea7）；vendored 的云息呼吸内核与触觉/音频 helper 保留其原始 MIT 版权声明；5 条 CC0 音频为公共领域贡献；PICO Spatial SDK 为专有 EULA 平台依赖，不随仓再分发二进制。**

选 MIT 的理由：

1. **与复用来源同许可，复制零摩擦**：呼吸内核 4 文件与 `SpatialHapticFeedback`/`SpatialAudioCuePlayer` 来自 `cloudbreath-xr`，其 `/Users/ln/Developer/Personal/cloudbreath-xr/LICENSE` 本次读取首行为「MIT License / Copyright (c) 2026 Boulea7」；MIT 快照复制到 MIT 仓只需保留版权与许可声明。
2. **产品是轻量工具**：无自研专利算法、无复杂授权分发；MIT 是 Android/开源小工具最通用的宽松许可，与云息（健康线）口径一致。矩阵中 WordSpace/TraceSpace 选 Apache-2.0 是因其上游含 Apache 内核且偏平台工具；FocusSpace 不涉及，无需为专利条款额外采用 Apache。
3. **与专有 SDK 共存无张力**：MIT 不要求衍生作品开源，依赖 PICO Spatial SDK（专有 EULA）与产出 APK 分发均无 copyleft 冲突；明确不选 GPL/AGPL/LGPL，避免与 SDK EULA、Vibe Lab 云构建和未来商店分发产生解释问题。
4. **服务赛事与生态目标**：赛规完成度维度明确「开源、可被其他开发者二次开发有额外加分」；仓库公开后在 GitHub 描述、README、`vibelab.yaml` 与参赛说明中标注 MIT 及第三方许可清单；赛后若出原创声景/木鱼音色包，内容包许可与 App 许可分离，核心功能永久免费开源。

**依赖与资产许可台账（许可证 + 核实来源；版本坐标与完整核验记录见第 6 章表）**：

| 项 | 许可证 | 核实来源（2026-12-04） |
| --- | --- | --- |
| Kotlin stdlib / Gradle 与 Compose 插件 2.1.20 | Apache-2.0 | Maven Central POM `https://repo1.maven.org/maven2/org/jetbrains/kotlin/kotlin-stdlib/2.1.20/kotlin-stdlib-2.1.20.pom`（第 6 章已核验 `<name>The Apache License, Version 2.0</name>`）；GitHub `JetBrains/kotlin` 的 `license/LICENSE.txt` |
| AndroidX core-ktx 1.13.0 / appcompat 1.6.1 / annotation 1.7.0 | Apache-2.0 | Google Maven POM `https://dl.google.com/dl/android/maven2/androidx/core/core-ktx/1.13.0/core-ktx-1.13.0.pom`；版本锁定读自 `/Users/ln/Developer/Personal/cloudbreath-xr/gradle/libs.versions.toml` |
| kotlinx-coroutines（Spatial/Compose 传递） | Apache-2.0 | GitHub `Kotlin/kotlinx.coroutines` 的 `LICENSE.txt`；Maven POM licenses 段 |
| JUnit 4.13.2（仅测试，不进 APK） | EPL-1.0 | 本次经已登录 `gh api repos/junit-team/junit4/license` 复核 `spdx_id=EPL-1.0` |
| org.json:json 20240303（仅 testImplementation） | Public Domain | GitHub `stleary/JSON-java` 根 `LICENSE` 内容为 `Public Domain.`；Maven POM `<name>Public Domain</name>`；运行时用 Android 平台内置 org.json |
| PICO Spatial SDK BOM 6.3.4 及 core/foundation/ui 各模块 | **PICO 开发者平台协议专有许可（非 OSI）** | PICO 开发者协议页 `https://developer-cn.picoxr.com/agreement/`（第 6 章 curl 可访问）；制品仅从 `https://artifact.bytedance.com/repository/Volcengine` 拉取；官方样例 `Pico-Developer/PICO-Spatial-SDK-Sample-SpatialUI` 的 `LICENSE.txt` 为 Apache-2.0（仅样例代码，不覆盖 SDK 本体） |
| CC0 音频 5 条（雨/林鸟/风/轻铃/完成音） | CC0-1.0 | `/Users/ln/Developer/Personal/cloudbreath-xr/ASSET_CREDITS.md`（本次读取，逐条登记）：雨=OpenGameArt「30 CC0 SFX Loops」rubberduck（`opengameart.org/content/30-cc0-sfx-loops`）；林鸟=Freesound #427085 Black_River_Phonogram；风=Freesound #638434 The_Isot_is_Back；轻铃=Freesound #846674 NikoletB；完成音=Freesound #619840 CogFireStudios；复制后在 FocusSpace `ASSET_CREDITS.md` 重新登记路径/URL/作者/许可/日期 |
| 自合成 5 个 WAV（白噪/棕噪/三木鱼）与生成脚本 | 产物随产品 MIT；脚本仅用 Python 标准库（PSF License） | 本仓 `tools/gen_audio.py`、`tools/gen_woodfish.py` 与 `app/src/main/assets/audio/` 产物，固定随机种子、git 可复现 |
| 呼吸内核 4 文件 + 其 JVM 测试、`SpatialHapticFeedback`/`SpatialAudioCuePlayer` | MIT, Copyright (c) 2026 Boulea7 | 本机 `/Users/ln/Developer/Personal/cloudbreath-xr/LICENSE`（本次读取首行）与 `app/src/main/kotlin/io/github/boulea7/cloudbreath/core/`、`spatial/` 源文件 |
| `tools/spatial-lint`（零依赖 Node） | 随 pico-space-pro-kit-claude 仓 MIT | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/LICENSE` 首行「MIT License / Copyright (c) 2026 Boulea7」；复制时保留其文件头 |
| `tools/vibelab_check.py` + `vibelab_rules.json` | 团队自有工具，随仓 MIT | 复制自 `/Users/ln/Developer/Personal/cloudbreath-xr/tools/`（含 39 个 unittest） |
| UI 图标 | PicoIcons 随 PICO SDK EULA；自绘 VectorDrawable/Canvas 图标 MIT | `wordspace-xr/docs/dev/SPATIAL_API_NOTES.md` 列 6.3.4 可用图标集；MVP 不引入 Lucide/Phosphor/Material 图标包 |
| 仅参考交互、严禁拷代码：Noice `trynoice/android-app` | **GPL-3.0** | 本次 `gh api repos/trynoice/android-app/license` 复核 `spdx_id=GPL-3.0`（RANKING §5.1 红线） |

核验动作（Day1 与 Day10 各一次，结果入 README/soak 报告）：`./gradlew :app:dependencies --configuration debugRuntimeClasspath > build/deps.txt` 后跑 `scripts/verify-licenses.sh` 确认无 GPL/LGPL/AGPL；每个 vendored 文件保留 MIT 头与来源 commit；`THIRD_PARTY_NOTICES.md` 附 MIT 全文与 PICO SDK EULA 说明；`.gitignore` 含 `*.aar`、`build/`、`.gradle/`、`local.properties`、keystore；音频逐文件与 `ASSET_CREDITS.md` 核对；赛后若引入 Lucide（ISC）、Phosphor/Tabler（MIT）、Material Symbols（Apache-2.0）或 Noto Sans SC（OFL 1.1，海报脚本字体已在 cloudbreath `tools/fonts/`），按台账署名并更新本表。

---

## 14. 上架物料清单（对照 Vibe Lab 与 Space Program）

规格基准：`/Users/ln/Developer/Personal/cloudbreath-xr/docs/VIBELAB_RULES.md` §5.1 物料硬规格、§4 `vibelab.yaml` Schema、§8 Space Program 绑定（2026-12-04 取证）。物料管线直接复用 cloudbreath `tools/make_icon.py`、`make_poster.py`（Pillow + 仓内 `tools/fonts/NotoSansSC-VF.ttf`，Noto Sans SC 为 SIL OFL 1.1），替换为 FocusSpace 原创木鱼/计时环品牌源与 §1.3 色板（深靛 `#141D33`、青蓝 `#5B8CFF`、暖木 `#C98A4B`、暖金 `#FFC46B`、松绿 `#4FA98A`）。

### 14.1 物料规格与交付物（`store/`）

| 物料 | 硬规格 | FocusSpace 交付物 | 时点 |
| --- | --- | --- | --- |
| Vibe Lab 图标 `app.icon` | JPG/PNG 精确 1024×1024、≤4 MB、sRGB、去 EXIF | `store/icon-1024.jpg`（木鱼 + 计时环原创标记） | Day9 脚本产出，Day10 校验 |
| 宽海报 `app.landscape`（必填） | JPG 精确 2560×1440（16:9）、≤5 MB | `store/poster-2560x1440.jpg`：深色专注舱背景 + 木鱼名场面 + 3–6 字大标题；标题高 ≥ 画面 6% 保证 feed 缩略图可读；右下留平台 UI 安全区 | Day10 首版，缓冲期换真机截图重渲染 |
| 方海报（赛事要求） | JPG 1024×1024、≤5 MB | `store/square-poster-1024.jpg` | 缓冲期 |
| 详情图 `app.detail_images`（必填 1–7 张） | JPG/PNG 精确 2560×1440、单张 ≤5 MB | 至少 1 张真实头显截图 `detail-1.jpg`；建议 3 张叙事：①木鱼捏合光效计数钩子 ②番茄环 + 五轨声景 ③W2 统计双窗；脚本 mock 仅占位，提交前必须换真机截图 | Day9 采集，12-17 冻结 |
| 实录视频（强烈建议） | MP4 H.264 1080p/1440p、单个 ≤500 MB、最多 3 个；<3 分钟真实实录、前 3 秒无片头、严禁 AI 概念片 | `store/focusspace-demo.mp4`：前 15 秒固定钩子（注视木鱼捏合→光环触觉计数→番茄开始→多轨声景→W2 联动）；配乐只用 CC0/自合成 | 缓冲期剪辑，用户本人录屏 |
| 包内 R1001 图标 | PXRC-Package-R1001 三层 1024 PNG + SDF 深度掩码 + `icon.3d.list`/`icon.sdf.list` 数组；`layer_0` 内切圆内 alpha=255 | `app/src/main/res/drawable/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`、`mipmap-xxxhdpi/ic_spatial_launcher.png`、`values/drawables_3d.xml`（数组顺序 `[layer_2, layer_1, layer_0]`）；`make_icon.py --check` 过红线 | Day1 随壳存在，Day9 换品牌重生成 |
| 16 KB 页对齐 | `zipalign -c -P 16`；ELF `p_align ≥ 0x4000`；ABI 仅 arm64-v8a | 本产品无自研 `.so`；checker 检测 APK 自动校验 | Day10 release |
| 简体中文隐私政策 | 可正常打开、与详情页信息一致；含处理目的/方式/范围、权限、第三方共享、查询删除撤回途径、联系方式 | `PRIVACY.md`（内容见 §7.4）；Vibe Lab/赛事隐私问卷同口径 | Day10 定稿 |

### 14.2 `vibelab.yaml` 关键字段（12-17 填真实值，模板从 cloudbreath 复制改）

- `app.name`：`FocusSpace 专注舱`（≤50 字符；赛事前缀不放名称）。`app.slogan` ≤80 字符，拟「番茄钟 + 多轨白噪音 + 电子木鱼，注视捏合即敲，统计打卡全离线的空间专注舱。」
- `app.description` ≤1000 字符，Markdown 仅允许 H1–H3、加粗、有序/无序列表、超链接、代码块；首行 `【PICO Space Program 参赛作品】`（前缀位置在赛规 PDF 未逐字检出，按团队既定口径放简介首行，12-18 对照当期表单/FAQ 复核，VIBELAB_RULES §10 待复核 #1）；正文覆盖 18 项 MVP、双窗、三通道、MIT 开源与离线隐私。
- `app.tags`：CLI 路线数组去重后必须恰好 1 个官方预设键，从 `vibelab_rules.json` 的 `vibelab_server_vibe_app_tag_*` 字典选最贴近健康生活/效率的键（12-17 对照当期 `vibelab_rules.json` 枚举确认，cloudbreath 用 `..._social_lifestyle`）；网页表单路线可多选 ≤10 个标签、自定义每个 ≤10 字符。
- `app.category: application`；`version.name: "0.1.0"`；`version.notes` ≤1000 字符列首个参赛版本能力、单测数与 soak 结论；`version.review_notes` 写评审路径（启动→1 分钟自定义→开始→K 敲木鱼→W2）。
- `build.repo_url: https://github.com/Boulea7/focusspace-xr`、`repo_visibility: public`、`tech_stack: android_spatial`；`ai_tool: "Claude Code"`；`ai_model` 按实际生产链如实填写（工作流以 Haiku 为主力扇出、关键步骤 Sonnet/Opus）。
- `build.features` 只勾真机已验证且有降级路径的能力：`controller_support`（手柄/键盘等价）；**不勾** `hand_tracking`/`eye_tracking`——本应用不申请追踪运行时权限、不读关节/眼动数据，hover 与捏合由系统输入链提供（枚举语义是使用追踪数据的能力）。
- 团队扩展段（官方 CLI 忽略、校验器使用）：`working_dir: "."`（仓库根即 Gradle 根、单 Application module，满足 Vibe Lab 一仓一应用 R4/R6）、`command: "./gradlew assembleRelease"`、`apk_path: "app/build/outputs/apk/release/app-release-unsigned.apk"`、`abi: ["arm64-v8a"]`、`min_sdk: 32`、`compile_sdk: 35`、`target_sdk: 35`、`page_size_kb: 16`；`spatial.sdk: "com.pico.spatial:bom:6.3.4"`、`icon_spec: "PXRC-Package-R1001"`、`experimental_api: true`、`containers: [{id: "MainPlanarWindow", form: "planar"}, {id: "focus_stats", form: "planar"}]`。

### 14.3 提交前总检查（12-18 模拟提审）

- [ ] `python3 -I tools/vibelab_check.py` 无 FAIL（含 APK 对齐）；`./gradlew testDebugUnitTest assembleDebug assembleRelease assembleDebugAndroidTest` 全绿；`spatial-lint --strict` 0 error；`check-ip-gate.sh`、`zero-leak-audit.sh`、`verify-licenses.sh` 通过。
- [ ] 物料逐项过 §14.1 规格；图片 sRGB、去 EXIF、体积达标；视频为真实实录、前 3 秒无片头。
- [ ] GitHub 公开仓含 MIT LICENSE、`THIRD_PARTY_NOTICES.md`、`ASSET_CREDITS.md`、`PRIVACY.md`、README（JDK21 构建/离线命令、安装、三通道操作、测试、第三方许可、PICO SDK 前置说明）、绿色 CI；zero-leak 无序列号/内网 IP/密钥/个人信息。
- [ ] 锁定 40 位 Commit SHA（`git rev-parse HEAD`）填入赛事表单与 yaml；APK SHA-256 存档。
- [ ] 准入六条自查：可安装/启动/退出/恢复；§3.2 三分钟主流程真实可走；§9 soak 报告满足全部通过标准；无阻断主流程问题；无侵权/恶意代码/隐私风险（IP 门禁 + 内容合规 + 许可台账）；安装包、介绍、操作说明、仓库与 Commit 齐备。
- [ ] 提交由用户本人在 12-19 09:00 前完成；Agent 不运行 adb、不 commit、不 push、不代提交；截止前可修改重提，最后一次有效提交进入评审。

---

## 15. 参考来源（核验记录）

**本机基线与文档（绝对路径，2026-12-04 读取）**

- 云息产品规格与实现：`/Users/ln/Developer/Personal/cloudbreath-xr/docs/SPEC.md`（§4.1 节律毫秒常量、§6 数据模型与设置键、§7 音频触觉、§10 构建口径、§11 验收）；`/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/AndroidManifest.xml`（零 uses-permission、R1001 meta、MainPlanarWindow `1120x680`）；`/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/core/{BreathPatterns,BreathTimeline,BreathMotion,Clock}.kt`；`.../cloudbreath/spatial/SpatialHapticFeedback.kt`（`ZeroHoverBuzzHapticConfiguration` 与脉冲参数）；`/Users/ln/Developer/Personal/cloudbreath-xr/LICENSE`（MIT, Copyright (c) 2026 Boulea7）；`vibelab.yaml`、`PRIVACY.md`、`ASSET_CREDITS.md`、`store/README.md`、`tools/{make_icon.py,make_poster.py,vibelab_check.py,vibelab_rules.json}`。
- Vibe Lab 规则：`/Users/ln/Developer/Personal/cloudbreath-xr/docs/VIBELAB_RULES.md`（§0 硬红线、§2 仓库形态与一仓一应用、§3 云构建依赖白名单、§4 yaml Schema 与标签字典、§5 物料硬规格、§7.4 中国大陆内容合规、§8 Space Program 时间线/准入/六维评分/发布义务）。
- 排名与调研底稿：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/RANKING.md`（§3.2 focusspace 4.65 评分与 MVP 冻结、§5 合规红线与复用资产）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-store-clones.md`（冥想/白噪/木鱼/番茄品类价格评分与差评、退款机制、素材与许可口径）。
- 章节体系参照：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/tracespace-SPEC.md`（§10 数据隐私、§11 性能预算、§12 soak、§13 测试、§14 里程碑、§15 风险、§16 许可、§17 验收、§18 来源的同粒度写法）。
- 性能硬件基线：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/SM8850P_OFFLINE_BENCHMARKS.md`（MemTotal 15.0 GB、Shared Space `MemAvailable ~4.25 GB`、thermal 采样命令与散热约束）。
- 工具链：`/Users/ln/.local/bin/spacepro xr soak-test --help`（`--package` 必填、`--duration` 默认 1800 s、`--interval` 默认 30 s、`--json`；PID 存活 + PSS 趋势 + FATAL/ANR）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/scripts/zero-leak-audit.sh`；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-lint/`；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/LICENSE`（MIT）。
- 在线许可核验（2026-12-04）：`gh api repos/trynoice/android-app/license` 返回 `GPL-3.0`；第 6 章台账所列 Maven POM（Kotlin/AndroidX/org.json）、GitHub LICENSE（Kotlin/coroutines/JSON-java/JUnit）与 PICO 开发者协议页的核验记录。

> 本文件第 1–15 章共同构成 FocusSpace 的产品、交互、数据、验收与提交依据。实现阶段如发现 Spatial SDK 6.3.4 真机行为与本文描述有出入（重点：3.8 裸手双手捏合到 Compose 多指针的映射、W1/W2 同屏与窗口生命周期、音频焦点与多 MediaPlayer 行为、90 Hz 下 Canvas 粒子成本），以 Space Pro 真机验证过的能力为准，先回写本文再改代码。
