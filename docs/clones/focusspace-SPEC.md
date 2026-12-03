# FocusSpace 专注舱 — 产品与交互规格（SPEC）

> 版本：v0.1（2026-12-04）。本文件分两步写作：本步交付**标题与摘要、第 1–6 章**（产品目标与对标、MVP 清单、屏幕与眼手交互流程、多窗口方案、架构与「与云息的边界」、依赖与许可证表）；第 7 章起（领域模型与持久化细节、隐私权限、性能预算、30 分钟 soak、测试门禁、里程碑与参赛包、合规红线）由后续步骤按 tracespace-SPEC 同一章节体系追加。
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
| 冥想VR（五悟，PICO 国区） | 7 评，推荐率 14% | 三条使用时长约 0.1 小时的一星均为「动不了 / 手柄消失 / 进不去」 | 原生 Spatial Compose + PICO design 控件；眼手/手柄/键盘三通道等价；冷启动 ≤3 s；30 分钟 soak 崩溃门禁（第 10 章） |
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
14. **中英双语即时切换**：自研 `FocusStrings` 双语数据类 + `FocusI18n`（`StateFlow<AppLanguage>`），所有 Kotlin UI 文案经键表读取；`res/values/strings.xml` 与 `values-en/strings.xml` 只保留 `app_name`；语言选择持久化，切换不重建 Activity、不重启窗口；验收：切换后全 UI（含 W2、设置、错误文案）即时变语言且杀进程保留；键齐全性由数据类 + 测试保证；`check-i18n-keys` 脚本无缺失键。
15. **无障碍与视觉门禁**：`FocusTokens` 集中色值/字号/圆角/热区；所有可点元素 ≥ 60 dp、相邻间距 ≥ 16 dp、破坏性操作间距 ≥ 24 dp；设置提供「实底高对比面板」「大字号（标准/大两档）」「减少动效」「触觉开关」「提示音开关与音量」；所有可点元素有 `contentDescription`/`semantics`；验收：`node tools/spatial-lint/cli.mjs --strict` 0 error；grep 门禁无 `#000` 实色描边、无 emoji 图标；大字号档下所有按钮与计数不截断；文字对比 ≥ 4.5:1 由色值审查 + 真机走查记录。
16. **离线与权限最小化**：Manifest 不声明 `INTERNET`，不申请相机/麦克风/存储/通知/眼动/手部权限，仅保留 `android.hardware.vr.headtracking`（`required="false"`）与 `pico.spatial.use_experimental_api=1`；数据全部在 `filesDir/focusspace/`；验收：飞行模式下完成配置→计时→声景→木鱼→统计→设置全流程；CI grep 门禁确认 main 源码无 `HttpURLConnection/OkHttp/Retrofit/Firebase/Bugly/Sentry`；商店隐私问卷与 `PRIVACY.md` 如实填写。
17. **测试与静态门禁**：`testDebugUnitTest` 覆盖第 3/5/9/10/11 项全部纯逻辑与 JSON 恢复；`assembleDebug`/`assembleRelease`/`assembleDebugAndroidTest` 通过；产品仓自带 `scripts/check-ip-gate.sh`（对标产品名、TRIPP、Noice 等敏感词与第三方 IP 词在源码/资源/文案 0 命中，规格文档除外）、`scripts/zero-leak-audit.sh`（无序列号/内网 IP/密钥）、`scripts/verify-licenses.sh`（依赖许可扫描无 GPL/LGPL/AGPL）；GitHub Actions 跑 JDK 21 单测 + spatial-lint；验收：上述命令在干净克隆全绿，输出存档进 README/soak 报告。
18. **30 分钟 soak 与参赛包**：按第 10 章脚本在 Space Pro 真机完成 30 分钟连续运行（循环短计时会话、木鱼快速连敲、5 通道混音切换、W2 开关 30 次、语言/无障碍切换），留 0 崩溃/ANR、内存稳态、句柄不泄漏、热状态、窗口数恒定的报告；参赛包齐备 MIT LICENSE、README（构建/安装/测试/操作/第三方许可/PICO SDK 前置说明）、`vibelab.yaml` 真实字段、R1001 图标 1024²、2560×1440 宽海报与 1024² 方海报、≥1 张 2560×1440 详情图、< 3 分钟真实实录（前 15 秒为「注视木鱼捏合 → 光效触觉计数 → 番茄开始 → 多轨声景 → 统计窗联动」）、中英简介与 AI 工具使用说明、锁定 40 位 Commit；验收：物料对照 VIBELAB_RULES §5 规格逐项合格，`vibelab_check.py` 无 FAIL，提交前由用户本人执行 adb/安装/提交（Agent 不运行 adb、不 push、不 commit）。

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
5. 音频焦点：本应用内多通道混音由自有播放器矩阵完成；若系统音频焦点被其他应用抢占（如来电/系统语音），按 Android `AudioManager.OnAudioFocusChangeListener`  duck/暂停并在恢复后淡入（MVP 至少实现焦点丢失暂停、恢复不自动播放需用户确认? 简化：焦点 transient loss 暂停，GAIN 后恢复）；不申请任何音频权限。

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
- **S8 返回优先级**（`BackHandler` + `OnBackInvokedCallback`，Activity `configChanges` 全配置不重建）：设置 Subwindow 打开时 Esc/系统返回先关设置；确认卡打开时先关确认卡；完成面板时返回回 READY 配置态；计时 RUNNING 中按返回弹「结束本次专注？」确认；根页面再按返回 = 系统关闭应用（与云息/TraceSpace 同一模板模式）。手柄 B/Y 与 Esc 走同一处理器。`Application.onStop` 强制落盘设置与日志。

### 3.11 输入等价映射表

| 操作 | 裸手眼手 | 手柄 | 物理键盘 |
| --- | --- | --- | --- |
| 按钮/开关/分段/窗口 | 注视 hover + 捏合 | 射线指向 + 扳机 | Tab 焦点 + Enter/Space |
| 计时开始/暂停/继续 | 主 CTA 捏合 | 扳机 | `Space`/`Enter`（主 CTA 聚焦或全局主操作） |
| 木鱼敲击 | 注视木鱼 + 捏合 | 射线指木鱼 + 扳机 | `K` 全局；木鱼聚焦时 `Space`/`Enter` |
| 木鱼缩放 | 木鱼区双手张合（增强） | 双指/摇杆? 以真机为准 | `[` / `]` 或缩放滑块方向键 |
| 滑块（时长/音量） | 捏合拇指拖拽 | 射线拖拽 / 摇杆 | 聚焦后 `←/→`（±1/±5%，Shift 加倍） |
| 打开/关闭统计窗 | 顶部「统计」按钮 | 按钮 | `S` 开；`Esc` 关 |
| 设置 Subwindow | 齿轮按钮 | 扳机 | `,` 或 `S`? 统一用 `G`（gear）开；`Esc` 关 |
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
┌ FocusSpace 专注舱 ............ [统计●] [中/EN] [⚙设置] ┐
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
| 工期与赛事 | RANKING 估 S 级 1–2 周；可直接以 cloudbreath-xr 的 vibelab-starter 壳（Application/Activity/Manifest/R1001/CI/校验器）为基线改名换业务，Day1 即可 assembleDebug | 等于新建 Web 工程 + 验证 WebSpatial 能力 + Node 构建产物入库（Vibe Lab 云构建不调用 Node，须先构建入库）；且纯 WebXR 形态能否参评中国区四赛道尚属 VIBELAB_RULES §10 待复核 #8 |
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
│   ├── vibelab_check.py + vibelab_rules.json      # 从 cloudbreath-xr 复制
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
- 线程：应用级单主线程 `Handler(Looper.getMainLooper())` 以 200 ms 驱动 `PomodoroEngine.tick(nowMs)` 与计时环重绘（与云息 Controller 的 Handler 模式一致，不引入协程依赖）；文件读写、JSON 编解码、音频资产准备走单线程 `Executor`；禁止主线程做文件 IO；`SoundPool` 播放本身异步低延迟。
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
| CC0 音频 5 条：`ambient_rain.ogg`、`ambient_birds.ogg`、`ambient_wind.ogg`、`cue_bell.ogg`、`complete_jingle.ogg` | 复制自 `~/Developer/Personal/pico-asset-library`，与云息同文件 | 三条声景循环 + 呼吸/完成提示音 | **CC0-1.0（Public Domain Dedication）** | `/Users/ln/Developer/Personal/cloudbreath-xr/ASSET_CREDITS.md` 逐条登记并附来源：雨=OpenGameArt「30 CC0 SFX Loops」rubberduck（`opengameart.org/content/30-cc0-sfx-loops`）；林鸟=Freesound #427085 Black_River_Phonogram；风=Freesound #638434 The_Isot_is_Back（标注 loopable）；轻铃=Freesound #846674 NikoletB；完成音=Freesound #619840 CogFireStudios。复制后在 FocusSpace `ASSET_CREDITS.md` 重新逐条登记路径/原始 URL/作者/许可/复制日期；音频总量约 1.33 MiB |
| 自合成音频：`white_noise.wav`、`brown_noise.wav`（无缝循环）、`woodfish_clear.wav`、`woodfish_deep.wav`、`woodfish_bell.wav` | 本项目原创，由 `tools/gen_audio.py`、`tools/gen_woodfish.py`（Python 3 标准库，固定随机种子）离线生成并入库 | 白/棕噪声声景、三种木鱼音色 | **MIT（随产品仓）**；生成脚本仅用 Python 标准库（Python Software Foundation License），脚本不进 APK | 本仓 `tools/` 脚本与 `app/src/main/assets/audio/` 产物，git 提交可复现；不使用任何第三方录音 |
| 呼吸内核快照 4 文件 + 其 JVM 测试 | 复制自 `cloudbreath-xr`（Day1 记录 commit SHA） | 休息呼吸节律 | **MIT, Copyright (c) 2026 Boulea7** | `/Users/ln/Developer/Personal/cloudbreath-xr/LICENSE` 本次读取首行「MIT License / Copyright (c) 2026 Boulea7」；复制时在 `THIRD_PARTY_NOTICES.md` 附 MIT 全文与文件头 vendoring 声明（见 5.4） |
| 触觉/系统音效 helper：`SpatialHapticFeedback.kt`、`SpatialAudioCuePlayer.kt` | 复制自 cloudbreath-xr `spatial/`（矩阵自有代码） | 短触觉脉冲、系统选择音 | MIT（同上版权） | 本机源文件 `/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/spatial/` |
| UI 图标 | PICO 6.3.4 内置 `PicoIcons` + 自绘 VectorDrawable/Canvas（木鱼、雨滴、音符、柱状图等） | 全部图标 | PicoIcons 随 PICO SDK EULA 使用；自绘图标 MIT | `wordspace-xr/docs/dev/SPATIAL_API_NOTES.md` 列 6.3.4 可用图标集（Cloud/PlayerPlay/Check/Clock/Volume*/ArrowLeft/ArrowRight/Gear/Info 等）；MVP **不引入** Lucide/Phosphor/Material 图标包；若赛后引入，按 RANKING §5.3 台账保留 Lucide ISC、Phosphor/Tabler MIT、Material Symbols Apache-2.0 署名 |
| `tools/spatial-lint`（Node，零 npm 依赖，Node ≥18） | 从 `pico-space-pro-kit-claude/tools/spatial-lint` 复制 | 空间 UI ergonomics/CE 静态门禁 | 随来源 kit 仓许可（复制时保留其 LICENSE/文件头）；不进 APK、云构建不调用 | 本机路径 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-lint`（TraceSpace SPEC §9 同口径） |
| `tools/vibelab_check.py` + `vibelab_rules.json` | 从 cloudbreath-xr 复制 | Vibe Lab 仓库/物料/APK 校验 | 团队自有工具（随仓 MIT）；不进 APK | `/Users/ln/Developer/Personal/cloudbreath-xr/tools/vibelab_check.py`（39 个 unittest，规则基准 2026-12-04） |

**明确不引入（MVP）**：Media3/ExoPlayer（Apache-2.0，框架 MediaPlayer/SoundPool 已够用）、Room/KSP/DataStore（JSON + SharedPreferences 足够）、Coil/Glide（无图片）、OkHttp/Retrofit（无网络）、Oboe（无低延迟流式音频需求，SoundPool 足够）、Noice（`trynoice/android-app`，**GPL-3.0**，只参考多轨混音交互、严禁拷代码）、任何 GPL/LGPL/AGPL/CC-NC 依赖与素材。

**许可核验动作（Day1 与 Day10 各一次，结果入 README/soak 报告）**：

1. `./gradlew :app:dependencies --configuration debugRuntimeClasspath > build/deps.txt`，`scripts/verify-licenses.sh` 扫描坐标与 POM 许可，确认无 copyleft；
2. 所有复制文件保留 MIT 头与 `THIRD_PARTY_NOTICES.md`（云息内核、helper、CC0 台账、PICO SDK EULA 说明）；
3. `scripts/check-ip-gate.sh` 扫描产品仓（含资源、测试、README、`vibelab.yaml`）无对标产品名（冥想VR/好心情冥想/宁静心屿/华夏VR/非同梵响/TRIPP/Noice 等）与第三方 IP 词；本 SPEC 位于 `docs/clones/` 调研文档目录，属规格对比用途，门禁脚本对 `docs/` 白名单或仅扫 `app/` 与仓根物料；
4. `.gitignore` 含 `*.aar`、`build/`、`.gradle/`、`local.properties`；不提交 PICO SDK 二进制、keystore、凭据；
5. 音频资产逐文件与 `ASSET_CREDITS.md` 核对（许可、来源 URL、文件大小、循环可用性），自合成脚本可一键再生成并与入库产物比对。

---

> **前半部分结束（第 0–6 章）。** 后续步骤按 tracespace-SPEC 同体系追加：7 领域模型与持久化（`FocusState`/`PomodoroModels`/`FocusLog` JSON schema/统计纯函数）、8 数据与隐私、9 性能预算（90 Hz/内存/音频句柄/包体）、10 30 分钟 soak 脚本、11 测试与门禁清单、12 里程碑（Day1–Day10）与参赛包、13 合规红线与「不要复制」清单。追加时请保持全篇 ≤ 450 行的总量预算，后半部分宜用紧凑表格与清单。
