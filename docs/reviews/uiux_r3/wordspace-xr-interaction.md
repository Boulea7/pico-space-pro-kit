# WordSpace 空间交互评审（uiux_r3）：眼手输入 · 多窗口 · 空间音频

- 评审对象：`~/Developer/Personal/wordspace-xr`（空间单词卡 WordSpace，包名 `io.github.boulea7.wordspace`，版本 1.0，PICO Spatial SDK BOM 6.3.4）
- 评审日期：2026-12-04；评审视角：官方评分「交互体验 15 分」——多窗口是基本要求，考察 3D、空间交互、空间音频、MR、手柄手势自然度（评分口径见 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/CONTESTS_AND_AWARDS.md:43`：「是否为真正的空间应用（多窗口、无边界空间、眼手/空间自然交互），反馈清晰且不打扰」）
- 证据方法：只读审阅 README、`docs/SPEC.md`、`docs/ROADSHOW.md`、`docs/dev/SPATIAL_API_NOTES.md`、`app/src/main/kotlin/.../ui/` 全部核心源码、`spatial/`、`tokens/`、`platform/`、Manifest、`vibelab.yaml` 与 `store/screens/real-*.png` 12 帧真实 Compose JVM 渲染图；并解包本机 Gradle 缓存中的 `com.pico.spatial.core:core:6.3.4` AAR 核验音频类。未运行 adb、未装机、未做真机交互；凡运行时行为均标「待核」。
- 事实口径：代码与文档结论标注文件路径；截图是 Roborazzi/Robolectric 在 JVM 渲染的真实界面树（`app/src/test/kotlin/io/github/boulea7/wordspace/screenshot/StoreScreenScreenshotTest.kt:36-58` 自述），不是头显实拍（`README.md:117-126`）。

## 一、总体评分：12 / 15

**结论**：这是一份在「平面 Spatial Compose 应用」层面完成度很高、交互基线扎实且文档极度诚实的作品：多窗口不是摆设而是可验证的状态同步学习台；眼手/手柄/键盘三通道同入口、键位与返回链完整；60dp 热区、语义、字号/透明度/动效降级、分级触觉与零 hover 震动都有代码与 lint 门禁支撑。距离「交互体验」满分的主要差距在**空间特性的深度**：3D 表达集中在卡面 Y 轴翻面与卡栈纵深，全部界面仍是 Planar 窗口内的 Compose，没有 Stage/Full Space、Volumetric、MR 锚定或真正的方位空间音频；且凝视+捏合/手柄/键盘的真机验收尚未发生，所有运行时手感结论待设备闭环。按代码与渲染证据给 **12/15**；若 Q1 真机验收通过且落地第四节 C1/C5 两项，可到 13–14。

| 子项（满分） | 得分 | 主要依据 |
| --- | --- | --- |
| 多窗口与窗口协作（3） | 3.0 | 主 `DefaultWindowContainer` 1120×680 + 固定 id `wordspace_stats_board` 520×720 `WindowContainer`（`WordSpaceApp.kt:52-83`）+ 单词详情 `Subwindow`（`WordSpaceRoot.kt:321-333`）+ 底部 `Augment` 胶囊（`WordSpaceRoot.kt:306-318`）；两窗共享进程级 `StudyController.shared`，评级后看板即时重组（`StatsBoardWindow.kt:82-89`、`ROADSHOW.md:160-166`） |
| 三输入通道与失败兜底（4） | 3.5 | 所有动作挂标准 `clickable`/`WsButton`，凝视捏合与手柄扳机同回调（`ROADSHOW.md:86-92`）；学习页键盘全键位（`StudyScreen.kt:1016-1061`）；统一返回链（`StudyController.kt:810-860`、`LaunchActivity.kt:69-81`）。扣分：Q2 对话框 Esc 链疑点、Q9 `S` 键缺失、Q5 触觉右手硬编码、Q1 真机未验 |
| 目标尺寸/焦点/悬停/无障碍（3） | 2.5 | `wsHitTarget()` 强制 60dp（`WordSpaceTokens.kt:64,314-315`），统一按钮/图标钮/开关/CTA/评级钮全覆盖；spatial-lint strict 66 文件 0 错 0 警（`README.md:152-159`，规则 `tools/spatial-lint/src/rules.mjs:230-256`）；三档字号、减少透明度/动效、`contentDescription` 齐全。扣分：Q10/Q11/Q13/Q14 |
| 反馈体系：触觉/音效/视觉（2.5） | 2.0 | 三档刻意触觉（18/14/28ms，`SpatialHapticFeedback.kt:48-54`）+ `ZeroHoverBuzzHapticConfiguration` 已在两个容器接线（`WordSpaceApp.kt:55-57,74-76`）；四类系统提示音（`SpatialAudioCuePlayer.kt:63-78`）；翻面 320ms 透视+脉冲、评级 160ms 锁、NoBouncy 弹簧（`WordSpaceTokens.kt:289-310`）。扣分：Q3 评级音效无分级、Q4 空间音未接线 |
| 空间特性深度：3D/空间音频/MR/无边界（2.5） | 1.0 | 真实 Y 轴 180° 透视翻面（`StudyScreen.kt:305-321,381-384`）+ 两张队列背景卡纵深（`StudyCardStack.kt:94-107`）+ 原生 `TabBar`/PICO 设计组件/`spatialHoverEffect`/`ViewPoint` 跟随；但无 Stage、无 Volumetric、无 MR/锚点/平面、无方位音频、未用 sense/tracking（`vibelab.yaml:105-106` 只声明 `controller_support`，与诚实口径一致） |

## 二、任务指定检查项逐项核查

### 2.1 用到了多少空间特性（代码可核实清单）

| 空间特性 | 是否使用 | 证据与评价 |
| --- | --- | --- |
| 真实 3D 变换 | 是（窗口内） | 学习卡 `rotationY = flipAnim*180`、`cameraDistance=1200dp`、半程 0.982 脉冲、背面预旋转 180° 半程换面（`StudyScreen.kt:295-351,381-384`；`CardFlip.kt:25-26`）；中段帧 `real-study-card-flip-zh.png` 可见透视收窄与卡栈两翼，非淡入冒充 |
| 空间纵深/层次 | 是 | 主卡后两张队列预览空白玻璃卡，scale 0.96/0.92、下移 10/20dp、alpha 0.90/0.70，不消费指针、对无障碍隐藏（`StudyCardStack.kt:44-107`）；背景卡刻意空白以防半透主卡透出下一词重影，设计判断正确 |
| 原生空间窗口模型 | 是 | 1 个 `DefaultWindowContainer` + 1 个固定 id 第二 `WindowContainer`（Planar、520×720、`ContainerResizeType.Automatic`、`enableMaterialBackground=true`）+ 条件 `Subwindow`（Right、focusable）+ `Augment`（Bottom 锚点、z=24dp、`followViewpoints` 含 Front/Left/Right 与 RTL 镜像）（`WordSpaceApp.kt:52-83`；`WordSpaceRoot.kt:170-173,306-333`） |
| 眼手凝视+捏合 | 设计接通、真机待核 | 自定义卡/行/引导卡均链 `com.pico.spatial.ui.foundation.hover.spatialHoverEffect()` 后接 `clickable(Role.Button)`（`StudyScreen.kt:327-344`、`DecksScreen.kt:163-164`、`MistakesScreen.kt:141-142`、`OnboardingScreen.kt:163-164`）；凝视高亮与捏合识别由 PICO 运行时提供，应用不申请 EYE/HAND 权限（`AndroidManifest.xml:7-11` 注释；`SPATIAL_API_NOTES.md:841`） |
| 手柄射线/扳机 | 是（标准路径） | 无自定义手势拦截，全部动作走 PICO `Button/IconButton/Switch/TabBar` 与标准 `clickable`，射线 hover/扳机与凝视捏合同回调（`ROADSHOW.md:56-62,86-92`）；提交触觉走 `LocalHandControllerHaptic` |
| 触觉反馈 | 是 | 翻面 `commitPinch` 45/180Hz/18ms、评级 `confirmSelection` 32/220Hz/14ms、重来/清空 `destructiveConfirm` 68/120Hz/28ms，custom type 经 `coerceToValidRange()`，try/catch 兜底（`SpatialHapticFeedback.kt:44-73`）；hover/press/step/none 全 None 的配置在两个窗口根均 Provider（`WordSpaceApp.kt:55-57,74-76`），符合「反馈不打扰」 |
| 音频反馈 | 部分 | UI 四事件用系统 `LocalAudioEffectPlayer.playSystem(SpatialSoundEffect.*)`（`SpatialAudioCuePlayer.kt:92-98`）；单词发音用系统离线 TTS 且生命周期/兜底完整（`SpeechPlayer.kt:24-120`）。但**没有方位化空间音频**：预加载的 WAV 从未播放（Q4），四档评级同音效（Q3） |
| MR / 透视 / 场景理解 | 否 | 无 `Stage`、无 `Form.Volumetric`、无 Sense/Tracking（`WorldTrackingManager`/`PlaneTrackingManager`/`MeshTrackingManager`/Spatial Anchor）、无 passthrough 专属处理；窗口依赖系统 Cloud Crystal 材质 + 自绘高不透明暖玻璃 |
| 裸手手势/眼动数据 | 否（刻意） | 未声明 `HAND_TRACKING`/`EYE_TRACKING`/`SPATIAL_DATA` 权限，`vibelab.yaml` features 仅 `controller_support` 并注释「验证后再勾选，不虚标」（`vibelab.yaml:100-106`）；这是诚实取舍，但在「空间自然交互」评分点上少一类演示能力 |

**计数结论**：已落地约 7 类空间特性（3D 翻面、卡栈纵深、双窗口+Subwindow+Augment、原生 TabBar/设计组件、系统凝视 hover、分级触觉、系统音效/TTS），数量在同类参赛作品中属上游；但空间表达的**维度**集中在「一块会翻面的玻璃卡 + 一个数据副窗」，缺少把应用放进真实房间的 MR/无边界层与声音方位层。

### 2.2 多窗口是否有意义

有意义且是本作品交互最强项。第二窗口不是凑数弹窗：① 固定 id `wordspace_stats_board` 独立 `WindowContainer`，可移动/缩放/窗内关闭、反复开关（`WordSpaceApp.kt:65-82`；`ROADSHOW.md:74`）；② 内容为「瞥视型」实时看板（今日三数、本轮进度与四评级分布、连续天数、近 7 天柱、保持率、126 格日历），与主卡阅读焦点不竞争，决策论证见 `SPEC.md:150-171`；③ 两窗共享同一 `StudyController.shared` 与唯一 `AppContainer`，评级事务一次提交、Compose 状态驱动所有已组合窗口，路演可现场「主窗评级→副窗数字/分布即时变化」（`StudyController.kt:1096-1110`；`ROADSHOW.md:22,160-166`）；④ 打开入口覆盖今日顶栏/底部按钮、学习页顶栏电脑钮、统计页、总结页「查看统计」（`TodayScreen.kt:291-297`、`StudyScreen.kt:233-237`、`SummaryContent` `StudyScreen.kt:952-961`）。瑕疵见 Q6/Q15/Q16。

### 2.3 目标尺寸（命中区 ≥60px/60dp）

代码契约为 60dp 最小热区（`WordSpaceTokens.HitMin=60.dp`，`wsHitTarget()` 用 `sizeIn(minWidth=minHeight=60.dp)`，`WordSpaceTokens.kt:64,313-315`），与 PICO  ergonomic 规则 SP-ERG-001「at least 60px / 60dp」一致（`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-lint/src/rules.mjs:230-240`；`docs/dev/SPATIAL_API_NOTES.md:843-850`）。核查结果：`WsButton`/`WsIconButton` 统一套 `wsHitTarget()`（`UiKit.kt:130,196`）；`SettingSwitchRow` 与词库行 Switch 均套（`UiKit.kt:389`、`DecksScreen.kt:189-191`）；今日主 CTA 高 88dp（`TodayScreen.kt:216-217`）；评级钮高 76dp + 60 热区（`StudyScreen.kt:757-758`、令牌 `GradeButtonHeight=76`）；「显示答案」CTA `heightIn(min=76)`（`StudyScreen.kt:607-608`）；喇叭钮视觉 64dp（`StudyScreen.kt:454`、`WordSpaceTokens.kt:67`）；整卡（760×约392dp）、词库行/错词行/引导词库卡（行高约 88dp）为整面 clickable，天然超过 60。键位角标 26dp、选中对勾 30dp、热力图格约 22–24dp 均为**非交互装饰/数据格**（`StudyScreen.kt:789-805`、`OnboardingScreen.kt:181-194`、`StudyCalendarHeatmap.kt` 无任何 clickable），不构成命中区问题。README 称 spatial-lint strict 实跑 66 文件 0 error/0 warning（`README.md:158`）。说明：PICO 空间单位为 dp，任务口径「≥60px」在 SDK 参考密度下与 60dp 契约等价；JVM 帧按 xhdpi（density 2）渲染（`StoreScreenFixtures.kt:56-58`、`StoreScreenScreenshotTest.kt:406`），顶栏图标砖实测约 60dp 量级。

### 2.4 焦点与悬停反馈

- 悬停：自定义非按钮表面（学习卡、词库行、错词行、引导卡）统一串 `spatialHoverEffect()` 获得 PICO 原生 gaze/ray hover 指示；PICO 设计按钮自带系统 hover/press 态（`SPATIAL_API_NOTES.md:797-825`）。项目显式关闭 hover/press 马达震动避免扫射线疲劳（`SpatialHapticFeedback.kt:16-22` 已接线），符合 SP-ERG-003「hover 不触发音效/状态变化」。
- 焦点管理：学习卡持有 `FocusRequester` 锚点，切卡/关框后 `requestCardKeyFocus()`（`StudyScreen.kt:104-129,376-378`）；确认框打开把焦点请求到确认按钮（`UiKit.kt:520-523,587`）；导入搜索清除后归还焦点（`DecksScreen.kt:220-223`）。评级钮语义合并等级名+间隔+快捷键（`StudyScreen.kt:759`），键位角标对无障碍隐藏（`:803`）。
- 不足：SPEC 7.2 承诺的自定义 hover「rim 提亮 1→1.5dp、卡片抬升位移 ≤2dp」未实现（Q10）；禁用图标钮仍可聚焦（Q13）；卡片语义未合并子按钮（Q14）；系统默认 hover 高亮叠在自绘玻璃上的实际可见度需真机核（待核）。

### 2.5 手势失败兜底与键盘/手柄路径

兜底设计是本作品的突出优点，且与代码一致：`ROADSHOW.md:83-110` 给出「凝视+捏合不稳定 → 手柄射线/扳机（与点击同回调）→ 蓝牙键盘全键位 → JVM 渲染帧讲解」四级降级；键盘仅响应 ACTION_DOWN 且忽略 repeatCount（`StudyScreen.kt:1019-1021`）；翻面有 160ms 控制器权威锁 + UI 解锁双保险（`StudyController.kt:1011-1040`、`StudyScreen.kt:567-585`）；数字键在未翻面/锁定期/确认框时被控制器 `grade()` 权威拒绝（`StudyController.kt:1043-1052`），路演手册如实提示「第一次评级被锁忽略再按一次」（`ROADSHOW.md:106-107`）。手柄 B/Y 与系统返回经 Android 13+ `OnBackInvokedCallback` 进入同一 `handleBack()` 优先级链（`LaunchActivity.kt:69-81`；`StudyController.kt:810-860`）。遗留缺口：Q2（确认框 Esc 事件链结构疑点）、Q9（SPEC 承诺的 `S` 键未实现）、Q12（Space 与聚焦按钮冲突）、Q1（三通道真机零验收）。

### 2.6 音频反馈

- UI 音：提交（评级/今日 CTA）`StateSuccess`、选择（Tab/语言/错词练习）`StateSelected`、点击（翻面/撤销/详情/结束）`OpClick`、关闭 `OpClose`，全部 try/catch 服务不可用不阻断（`SpatialAudioCuePlayer.kt:63-98`；SDK 6.3.4 `SpatialSoundEffect` 另有 `StateFailure/StateOn/OpDragBegin` 等，见 `SPATIAL_API_NOTES.md:1049`）。
- 语音：系统离线 TTS，`en-US`/中文回退、0.8/1.0/1.2 语速、自动朗读默认开、切卡 `stop()+QUEUE_FLUSH` 不堆积、初始化失败进不可用态且喇叭可重试（`SpeechPlayer.kt:24-120`；`SPEC.md:262`）。
- 触觉冗余：重来用更强脉冲区分（`StudyScreen.kt:751`）。
- 缺口：四档评级听觉无差异（Q3）；无空间方位音频（Q4 与第四节 C1）；TTS 与系统提示音在真机的音量/路由未验收（Q1）。

## 三、问题清单（16 条，按严重度排序）

严重度：高=影响评分/兜底可信度或准入；中=应在提交前修；低=打磨/文档一致性。标记【已核实】=代码/文件可直接核对；【待核】=需真机或运行时确认。

| ID | 严重度 | 位置 | 问题描述（证据） | 建议 | 工作量 |
| --- | --- | --- | --- | --- | --- |
| Q1 | 高 | `README.md:205-215`；`docs/SPEC.md:1116-1128`；`docs/ROADSHOW.md:131-137,168-174` | 凝视+捏合、手柄射线/扳机、蓝牙键盘、系统 TTS、双窗口真机同步与 30 分钟 soak 均未在 Space Pro 上执行；`store/screens/real-*.png` 是 Roborazzi JVM 渲染帧而非真机图（`StoreScreenScreenshotTest.kt:36-58`）。交互评分的所有运行时手感（hover 可见性、捏合命中率、触觉路由、音频、窗口 chrome）目前只有代码正确性证据，这是本评审最大不确定性，也是官方准入红线（30 分钟无崩溃） | 按 SPEC 16.3 跑 soak（每轮 ≥40 卡含两次 AGAIN、开关看板 2 次、切 5 Tab、切语言/字号/动效、导入 CSV+Anki），留 `docs/QA/SOAK-*.md` 与 1–7 张 2560×1440 真机图；路演以手柄/键盘为主路径的策略正确，应把验收结果回填 README | L（设备与人工时间，代码侧无需改动） |
| Q2 | 中 | `ui/WordSpaceRoot.kt:336-342`（ConfirmOverlay 与主 Column 平级）；`ui/StudyScreen.kt:1016-1053`（Esc/confirm 分支挂在学习页根 Column）；`ui/components/UiKit.kt:520-523,587`（焦点请求到对话框确认钮）；`docs/ROADSHOW.md:103` | 【代码结构已核实，运行行为待核】会话结束确认框由 `WordSpaceRoot` 外层 Box 直接托管，是 `StudyScreen` 根 Column 的**兄弟节点**；确认框打开后焦点被移到框内确认按钮，键盘事件沿 ConfirmOverlay 子树派发，`StudyScreen` 的 `onPreviewKeyEvent` 不在其祖先链上，其「confirm!=null 时 Esc→handleBack 关框」分支可能收不到 Esc。手柄 B/Y/系统返回走 Activity `OnBackInvokedCallback`（`LaunchActivity.kt:69-81`）不受影响；蓝牙键盘 Esc 是否被 PICO 系统映射为返回键待真机核 | 把 Esc/全局返回与会话键处理上移到 `WordSpaceRoot` 最外层 Box 的 `onPreviewKeyEvent`（或统一用 Compose `BackHandler`），使 overlay 打开时 Esc 仍走 `StudyController.handleBack()`；学习页只保留 Space/1-4/R；用蓝牙键盘在确认框/设置清空框两种场景实测 | S（约 0.5 天含真机） |
| Q3 | 中 | `ui/StudyScreen.kt:749-754` 与 `:1055-1061`；`spatial/SpatialAudioCuePlayer.kt:63-66`；`docs/SPEC.md:1092` | 四个评级按钮（重来/困难/良好/简单）点击与键盘 `1-4` 都调用同一个 `playCommitCue()`，实际恒播 `SpatialSoundEffect.StateSuccess`；只有触觉按 AGAIN 分强脉冲。SPEC 15.9 明确要求「评级结果有触觉与音效区分（重来更强脉冲）」，听觉分级未兑现；SDK 6.3.4 提供 `StateFailure/StateSelected/StateOn` 等（`docs/dev/SPATIAL_API_NOTES.md:1049`） | 给 `WsCuePort` 增加按等级的 cue：AGAIN→`StateFailure`、HARD→`StateSelected`、GOOD→`StateSuccess`、EASY→`StateOn`（或 OpClick 变体）；键盘路径同步；补一个端口映射单测/截图不必 | S |
| Q4 | 中 | `spatial/SpatialAudioCuePlayer.kt:37,42-61,80-90,100-103`；`app/src/main/assets/audio/spatial_commit_cue.wav`（实测 23084B、RIFF WAVE、PCM16、mono、48kHz）；`docs/CAPABILITY_MAP.md:52` | 【已核实】`preloadIfNeeded()` 用 `AudioResource.load(... FROM_ASSETS, AudioResourceConfig(ambisonicsType=NONE...))` 加载了空间提示 WAV，但 `loadedResource` 全仓只被赋值与 `close()`，**没有任何播放/挂载调用**（grep 全 `main/kotlin` 仅本文件引用 AudioResource）；`playCommitCue()` 只走系统提示音。类注释（27-33 行「另预加载…作为可选空间提交音」）与能力台账容易让评审误以为已有空间音频 | 二选一：① 按第四节 C1 把该资源挂到 ECS `ObjectAudioComponent` 方位播放（资产已就绪，边际成本低）；② 若 v1 不做空间音，删除加载逻辑与 WAV/注释，避免「声称能力未通电」（kit 跨仓评审把这类文档与代码不一致的点列为共性模式（P1 证据诚实 / P8 文档叙述失真），见 `docs/handoff/reviews/README.md`） | S（删除）/ M（接线） |
| Q5 | 中 | `spatial/SpatialHapticFeedback.kt:48-54,67-71`；`docs/dev/SPATIAL_API_NOTES.md:841` | 【已核实】三档触觉全部硬编码 `hand = HandController.Right`。凝视+捏合是系统裸手输入、手柄可能只用左手或双手，提交脉冲固定发右手可能路由不到实际输入手，「手柄手势自然」维度扣分；`SpatialHandControllerHaptic.feedback(type, hand)` 本身支持左右手 | 从点击指针事件取 `InteractionKindExtra` 并经 `com.pico.spatial.ui.input.pointer.HandController.toHandController(...)` 解析触发手（API 依据见 `SPATIAL_API_NOTES.md:841`），给 `WsHapticPort` 方法加 hand 参数透传；裸手捏合时传 `HandController.Unknown`/系统默认；真机验证左手柄与裸手 | S |
| Q6 | 中 | `WordSpaceApp.kt:65-82`；`ui/StatsBoardWindow.kt:56-67,231-236`；`state/StudyController.kt:158,804-806`；`ui/WordSpaceRoot.kt:71-73,147-167`；`ui/TodayScreen.kt:291-297`；`ui/ScreenScaffold.kt:60-65` | 【代码已核实，系统 chrome 行为待核】看板开关标志 `statsBoardOpen` 只由应用自己的 open/close action 维护；`WindowContainer(resizeType=Automatic)` 若经系统窗口控件/手势关闭，代码中未见容器关闭生命周期回调把标志复位，顶栏电脑钮的 `contentDescription` 会停在「关闭统计窗」（`StudyScreen.kt:235`、`ScreenScaffold.kt:62`）。此外今日页底部「打开统计」直接调 `actions.openStatsBoard()`（恒 open，重复 `openWindowContainer` 靠 runCatching 吞异常），而顶栏与学习页用 `toggleStats`，两个入口语义不一致 | 统一所有入口走 `toggleStats`；为看板容器接关闭/生命周期回调（或在每次点击时用 navigator 状态 reconcile），系统关闭后同步 `updateStatsBoardOpen(false)`；真机核对系统是否提供窗口关闭入口及其回调 | S |
| Q7 | 中 | `ui/MistakesScreen.kt:33-124`（`mistakes.forEach { MistakeRow }` 在 `TabScreenScaffold` 的 `verticalScroll` Column 内，`:115-123`）；对照 `ui/DecksScreen.kt:211-212`（词库卡片列表已用 `LazyColumn`+`rememberLazyListState`）；`docs/SPEC.md:1108` | 【已核实】错词本列表全量组合所有 `MistakeRow`，未按 SPEC 16.1「词库卡片/错词/日志相关列表一律 LazyColumn + key」实现；错词本随长期使用可累积数百卡（两次 AGAIN 入本、三次通过才移出），长会话/低端机有组合与滚动性能风险，也与项目自己的 soak 口径不匹配 | 把错词列表改为 `LazyColumn`（`key = { it.id }`），规则面板与两个练习按钮作为 header；空态保留；补一条列表行数的截图/测试 | S |
| Q8 | 中 | `WordSpaceApp.kt:52-83`（仅两个 Planar 容器）；`vibelab.yaml:105-106`；`README.md:231`（路线图自列「空间音频…与 Volumetric word wall」） | 【已核实】对照交互评分「是否运用 3D、空间交互、空间音频、MR、手柄手势」，当前空间化集中在窗口内 2D 变换与系统输入；无 Full Space/Stage、无 Volumetric 容器、无 MR 锚点/平面、无方位音频、无手部/眼动追踪 API。多窗口基本要求已满足且质量高，但「真正的空间应用」的上限维度缺少演示证据，是 12 分与 14+ 的主要差距 | 按本报告第四节 C1–C5 做低成本增量（至少 C1/C2/C4 三项 S 级），并在真机录一段「翻面透视+双窗同步+方位音/材质」的 <3 分钟实录；若不做 MR，提交说明中保持现有诚实口径即可 | S–M（见第四节） |

| ID | 严重度 | 位置 | 问题描述（证据） | 建议 | 工作量 |
| --- | --- | --- | --- | --- | --- |
| Q9 | 低 | `docs/SPEC.md:289`（7.5 映射表列 `S`=会话外页面开关统计窗）；全 `ui/` 包 grep 无 `KEYCODE_S`；`docs/ROADSHOW.md:97-104` 实际键位表也无 S | 【已核实】SPEC 承诺的键盘 `S` 快捷键未实现；ROADSHOW 的键位表与代码一致（Space/Enter/1-4/R/Esc/Tab），形成 SPEC 与实现/路演三处口径漂移。键盘用户在五个 Tab 页只能用 Tab 遍历到顶栏电脑钮或鼠标式焦点激活 | 在 `TabScreenScaffold` 根节点加 `onPreviewKeyEvent` 处理 `KEYCODE_S`→`actions.toggleStats(controller)`（忽略 repeat、确认框打开时不处理）；或修订 SPEC 7.5 删除该行 | S |
| Q10 | 低 | `ui/StudyScreen.kt:327`（仅无参 `spatialHoverEffect()`）；`tokens/WordSpaceTokens.kt:332-353`（玻璃边/阴影静态）；`docs/SPEC.md:241` | 【已核实】SPEC 7.2 设计的卡片 hover「EdgeLight 亮度提升 + 1dp→1.5dp、卡片轻微抬升（位移 ≤2dp，不做缩放弹跳）」没有自定义实现，只有 PICO 系统默认 hover 指示；系统高亮在 94% 不透明暖玻璃面上的对比度需真机确认（待核） | 用富 overload `spatialHoverEffect { … }`（`SpatialHoverEffectRootScope`/`SpatialHoverStyle`/`HoverAnimationDefaults`，API 见 `docs/dev/SPATIAL_API_NOTES.md:827-841`）或给卡片加 `MutableInteractionSource`+`animateFloatAsState` 做 1–2dp 抬升与 rim 亮度；遵守 13.6 不做缩放 | S |
| Q11 | 低 | `ui/WordSpaceRoot.kt:183-192`（外层 24dp padding + 玻璃面 + 内层 24dp padding 双层）；`ui/StudyScreen.kt:131-137,301-302`；`tokens/WordSpaceTokens.kt:70-71`；`docs/SPEC.md:948` | 【已核实】截图宿主 `MainWindowHost` 精确复刻该双层 padding（`StoreScreenScreenshotTest.kt:443-464`），在 1120×680dp 帧中学习卡可用高度预算约 392dp：`heightIn(min=420).fillMaxHeight()` 的 420 下限被 weight Box 的 maxHeight 约束钳制（`real-study-card-front-zh.png` 几何测量一致），低于令牌 `StudyCardMinHeight=420` 与 SPEC 13.1 的 760×470/最小 420。内容靠卡内 `verticalScroll` 不裁切，但 1.3× 大字号下卡内滚动更频繁，卡面留白与设计稿有差 | 去掉玻璃面内侧重复的一层 24dp padding（面板自身已含边距语义）或把卡片最小高改为按可用高度的 fraction；在截图测试加卡片高度断言（如 ≥400dp）防回归 | S |
| Q12 | 低 | `ui/StudyScreen.kt:1030-1037`（根 preview 无条件消费 Space 并 `flipCard()`）；对照 `:1010-1012` 注释 | 【已核实】键盘用户 Tab 把焦点移到某评级按钮后按 Space，根 preview 先拦截并执行翻面（此时翻面锁 160ms 已过，`flipCard()` 会把已翻卡片切回正面），焦点按钮自身的 Space 激活被消费；Enter 路径不受影响（未全局拦截）。与 ROADSHOW「Space=翻面」的主约定不冲突，但焦点在评级钮时行为反直觉 | Space 全局翻面仅在卡片锚点持有焦点时生效；或在处理器中检查当前焦点目标是否为按钮，若是则放行给聚焦按钮（评级主路径仍有 1-4） | S |
| Q13 | 低 | `ui/components/UiKit.kt:187-216`；使用点如 `ui/StudyScreen.kt:214-223`（Undo 初始 `enabled=canUndo=false`） | 【已核实】为规避 PICO `IconButton` 禁用态压到约 30% alpha 的视觉问题，`WsIconButton` 保持 PICO 按钮 `enabled=true`、点击内守卫、另加 `semantics { disabled() }`；代价是禁用图标钮仍进入焦点遍历，键盘/手柄焦点环停在禁用的 Undo 上，Enter/扳机无动作（视觉有 Ink3 降色） | 禁用时加 `Modifier.focusProperties { canFocus = false }`（或在焦点遍历中排除），保留自管视觉；为屏幕阅读器保留 disabled 语义 | S |
| Q14 | 低 | `ui/StudyScreen.kt:331-337`（卡片 `.semantics { contentDescription=… }` 未 `mergeDescendants`）；卡内喇叭钮 `:447-457` 自带 `contentDescription=speakWord`；对照评级钮 `:759` 用了 `mergeDescendants=true` | 【已核实】卡片是 Role.Button 且整体有完整语义，但未合并后代；无障碍树中卡片节点与喇叭子按钮并存，系统朗读/无障碍焦点可能先读整卡描述再读喇叭，凝视辅助语义也可能重复。PICO 凝视高亮主要走视觉管线，影响限于无障碍服务 | 卡片语义改 `mergeDescendants = true`（或把喇叭按钮语义从卡片合并树中排除并保留独立可聚焦）；补 Robolectric 语义树断言 | S |
| Q15 | 低 | `ui/StatsBoardWindow.kt:185-229`（滚动 Column 内依次为 7 天柱、保持率、126 格日历）；`store/screens/real-stats-board-zh.png`（首帧止于 7 天柱与关闭钮）；`README.md:55`、`docs/ROADSHOW.md:22` | 【已核实】看板 520×720 首屏可见今日三数/本轮分布/连续天数/7 天柱，日历在板内滚动区第三段且无滚动条或渐隐提示，评委在路演节拍 10 看不到日历（路演脚本也只展示前三段，属预期）；但 README 称看板同步挂载同一日历，实际发现性弱 | 给滚动区底部加 8–12dp 渐隐或「下滚看日历」小提示；或把日历改为可折叠区块默认收起；截图测试已有 `initialChartScrollDp` seam，可加一张滚到底的看板帧 | S |
| Q16 | 低 | `WordSpaceApp.kt:70`（`worldScale = WorldScale.Dynamic`）；`docs/SPEC.md:154`（决策写 `WorldScale.Fixed`）；`docs/dev/SPATIAL_API_NOTES.md:384`（「Planar pop-outs in the reference apps use WorldScale.Dynamic; the template's fixed volume uses Fixed」） | 【已核实】代码与 SPEC 决策字面不一致；按 SDK 笔记，可移动 Planar 副窗用 Dynamic 是参考应用惯例，实现选择可能更合理，但文档未同步说明偏差理由 | 确认真机下 Dynamic 对 520×720 竖板的视距缩放/可读性影响（待核）；若保留 Dynamic，修订 SPEC 5.2 并在 SPATIAL_API_NOTES 记录决策；若要严格固定物理尺寸则改 `WorldScale.Fixed` 并真机比对 | 极小 |

**问题汇总**：高 1（真机证据闸门，属交付/验收而非代码缺陷）、中 7（Q2–Q8）、低 8（Q9–Q16）。其中 Q3/Q4/Q5/Q9/Q10/Q12/Q13/Q14/Q16 均为 S 级小改，可在一个迭代内批量收口；Q2 需要真机键盘验证；Q7 是局部列表改造；Q1/Q8 依赖设备时间与空间化增量。

## 四、5 个可低成本加上的空间能力（PICO Spatial SDK 6.3.4，附仓库文档依据）

> 选型原则：复用 WordSpace 已有依赖、资产与状态，不改学习闭环；每条给出具体 API/组件名与本机可核对的文档/字节码依据；签名不确定处标【待核】。

### C1. 把已打包的提示音接成方位化空间音频（ObjectAudioComponent）——补「空间音频」维度

- 现状抓手：`app/src/main/assets/audio/spatial_commit_cue.wav` 已随包（PCM16/mono/48kHz，23KB），`SpatialAudioCuePlayer.preloadIfNeeded()` 已用 `AudioResource.load(name, "audio/spatial_commit_cue.wav", LoadType.FROM_ASSETS, AudioResourceConfig(mixerGroupID="ui_cues", ambisonicsType=AmbisonicsType.NONE, …))` 加载（`spatial/SpatialAudioCuePlayer.kt:42-61,100-103`），但资源从未播放（Q4）。
- 目标 API（6.3.4 已在本机 Gradle 缓存 AAR 中实测存在）：`com.pico.spatial.core.ecs.ObjectAudioComponent`（`com.pico.spatial.core:core:6.3.4` 的 `core-6.3.4.aar` 内 `com/pico/spatial/core/ecs/ObjectAudioComponent.class`；javap 实测构造 `ObjectAudioComponent(float, com.pico.spatial.core.ecs.audio.Directivity, com.pico.spatial.core.ecs.audio.DistanceAttenuationMode, float, float)`，含 `getVolume/setVolume`、`Directivity`、`DistanceAttenuationMode`、reverb 等属性）；配套 `com.pico.spatial.core.ecs.audio.AudioPlayerController`、`com.pico.spatial.core.ecs.resource.AudioResource`、`Entity` 音频播放入口（同 AAR 内 `Entity$playAudioStream…`）。官方能力清单另列 `SpatialAudioTrackExtension`、Audio Group/MixGroups、`AmbientAudioComponent`、`ChannelAudioComponent`（依据 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-official-dev.md:64`；`docs/CAPABILITY_MAP.md:52` 明确「空间音频经 Spatial SDK `AudioResource`/`AmbisonicsType`」且 WordSpace 仅用 `AmbisonicsType.NONE`；WordSpace 自己的落地笔记 `docs/dev/SPATIAL_API_NOTES.md:1023-1051` 给出 `AudioResource.load` 完整调用与 `SpatialSoundEffect` 值表）。
- 接法（低成本路径）：在空间场景中为「学习卡台」建一个 ECS 实体并挂 `ObjectAudioComponent`（音量/距离衰减用构造默认或近场参数），翻面/评级时用已加载 `AudioResource` 在该实体播放 cue；AGAIN 可换 `StateFailure` 系统音或更低沉 WAV（同时解决 Q3）。TTS 单词发音仍走系统 `TextToSpeech`（无法方位化，保持现状）。
- 工作量：S–M（资源与加载已就绪，主要是 ECS 实体生命周期与播放调用接线）。【待核】Compose Planar 窗口应用内创建/驱动 ECS 实体并播放 `AudioResource` 的确切 Kotlin 写法与生命周期，以官方样例 `https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialAudio`（仓库清单见 `docs/ECOSYSTEM_AND_REVIEWS.md:73`）与 6.3.4 AAR javap 为准；本机 `/tmp/pico-core-RIr3` 有解包类可继续核对。

### C2. 接入系统 Cloud Crystal 材质 modifier（backgroundMaterial / Material.Thin）——强化「真空间材质」

- 目标 API：`Modifier.backgroundMaterial(enabled: Boolean, material: Material, highlight: MaterialHighlight = …)`，包 `com.pico.spatial.ui.foundation.material.backgroundMaterial`；枚举 `com.pico.spatial.ui.platform.Material { None, Regular, Thin, Thick, Thickest }`；另有 `LocalIsMaterialBackgroundEnabled` 与 `MaterialKt.updateMaterialBackground(window, Material)`（依据 `docs/dev/SPATIAL_API_NOTES.md:858-876`，含 netsight-mr 真实调用 `Toolbarsurface.kt`/`NetSightHudScreen.kt` 行号）。
- 现状抓手：主窗 Manifest 已设 `pico.spatial.windowcontainer.materialbackground=1`（`AndroidManifest.xml:62-64`），看板 `WindowContainer(enableMaterialBackground = true)`（`WordSpaceApp.kt:71`），但内容根 `wsGlassSurface` 用 86–94% 不透明暖填充（`WordSpaceTokens.kt:136-152,332-353`），系统材质的真实透视模糊几乎被盖住。
- 接法：在 `wsGlassSurface` 非 opaque 分支最底层叠加 `.backgroundMaterial(true, Material.Thin)`（或仅先在统计看板根与学习卡试），让玻璃面获得系统 Cloud Crystal 模糊/透视，自绘 FaceLight/EdgeLight 保留为光学层；「减少透明度」开启时仍走 `opaque=true` 实底降级（现有逻辑不变）。
- 工作量：S（一个 modifier + 真机 A/B 看功耗与观感；若与自绘填充叠加发灰，可把 GlassWindow alpha 再降一档）。评分收益直接对应界面视觉维度的「Cloud Crystal 材质」与交互维度的空间质感。

### C3. 触觉按实际触发手路由（InteractionKindExtra → HandController）——手柄/裸手手势更自然

- 目标 API：`com.pico.spatial.ui.input.pointer.HandController.toHandController(InteractionKindExtra)`（pointer interaction extras 包 `com.pico.spatial.ui.input.pointer`）；触觉端口 `com.pico.spatial.ui.platform.SpatialHandControllerHaptic.feedback(HandControllerHapticType, HandController)` 与 `HandController.{Left,Right,Unknown}`（依据 `docs/dev/SPATIAL_API_NOTES.md:841` 与 `:986-1021` 的已验证导入/调用；现有 `SpatialHapticFeedback.kt:62-68` 已在用 custom type 与 feedback）。
- 接法：给 `WsHapticPort` 三个方法加 `hand: HandController = HandController.Right`（或新增 `onCommit(hand)`），在卡片/按钮的 `clickable` 交互中从 `InteractionSource`/pointer 事件取 `InteractionKindExtra` 解析手别并传入；键盘路径传 `Unknown`（系统默认）。同步修 Q5。
- 工作量：S（接口加参 + 几个调用点；无新权限）。【待核】`InteractionKindExtra` 在 PICO 分叉 Compose 1.10.4/foundation 2.2.3 中的确切取法（笔记称编译验证过模式，落地前以 `:app:compileDebugKotlin` 为准）。

### C4. 用富 hover 作用域做卡片抬升/光边与评级组反馈（SpatialHoverEffect 系列）——兑现 SPEC 7.2

- 目标 API/组件：`com.pico.spatial.ui.foundation.hover.spatialHoverEffect` 的富 overload（`SpatialHoverEffectStyleKt.spatialHoverEffect(Modifier, SpatialHoverStyle, Boolean)` 与带 trailing lambda 的 `SpatialHoverEffectKt`：`SpatialHoverEffectRootScope.(SpatialHoverEffectContext) -> Unit`），同包相关 `SpatialHoverEffectGroup`、`SpatialHoverEffectStyle`、`DisableSpatialHoverEffect`、`HoverAnimationDefaults`、`isSupportSpatialHoverEffect()`（依据 `docs/dev/SPATIAL_API_NOTES.md:827-841`，含「已编译验证」的串联顺序：先 `spatialHoverEffect()` 再 `clickable`；现有调用点 `StudyScreen.kt:327` 等已是无参版）。
- 接法：学习卡改用富 lambda 驱动 120–160ms 的 rim 亮度/1.5dp 高光与 ≤2dp 抬升（SPEC 13.6 允许的位移上限，不做缩放弹跳防眩晕）；四个评级钮可用 `SpatialHoverEffectGroup` 做同组一致的悬停态；低端/不支持时 `isSupportSpatialHoverEffect()` 回退系统默认。同步修 Q10。
- 工作量：S（纯 UI 修饰，无新依赖；截图测试可加 hover 态帧或保持现有确定性 seam）。

### C5. 增加 Stage + StageStyle.Mixed 的「全空间 MR 学习模式」（复用现有 StudyScreen）——补「无边界空间/MR」最大短板

- 目标 API/组件：`com.pico.spatial.ui.foundation.dsl.Stage(id, immersion = Immersion(…))`、`com.pico.spatial.ui.foundation.dsl.Immersion`；打开用 `com.pico.spatial.ui.platform.containers.LocalSpatialNavigator.current.openStage(id, StageStyle.Mixed, Bundle(), UpperLimbRenderMode.Default)`（`StageStyle` 在 `com.pico.spatial.ui.platform.containers`，`UpperLimbRenderMode` 在 `com.pico.spatial.ui.platform.ability`），关闭 `navigator.closeStage()`；`SpatialNavigator` 另有 suspend `openStage(...) : OpenStageResult`（依据 `docs/dev/SPATIAL_API_NOTES.md:425,534-547`，含可直接照抄的代码与 gazedrop/holovoice 真实调用点；kit 能力矩阵确认 6.3.4 支持 WindowContainer Planar/Volumetric/Stage，见 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/GAPS_games-clones.md:314` 与 `docs/research/claude-sweep/pico-official-dev.md`）。
- 接法（低成本关键）：在 `wordSpaceApp(scope)` 的 `SpatialAppScope` 内新增一个 `Stage(id="wordspace_study_stage", immersion = Immersion(0,0,100)) { PicoTheme { WordSpaceTextDensity(StudyController.shared) { StudyScreen(StudyController.shared, actions) } } }`——学习屏、键位、触觉/音效端口、SM-2 状态全部复用进程单例；设置页或今日页加一个「全空间专注」入口调 `openStage(..., StageStyle.Mixed, …)`，Mixed 保留透视让卡台落在真实房间。现有 1120×680 窗口内的固定 dp 布局在 Stage 中需把根容器改为 `fillMaxSize` + 居中限宽（StudyScreen 本身已是 fillMaxSize + 权重布局，主要调卡片宽度约束）。
- 工作量：M（声明+入口+返回/关闭链+真机舒适度与尺寸验收，约 0.5–1 天）；是五项中成本最高但对「交互体验 15」的空间维度补齐最直接的一项，且不触碰学习逻辑。

**更远期备选（不计入 5 项，成本较高且涉及权限，API 名在仓库 docs 有依据、具体签名待核）**：用 Sense Pack `WorldTrackingManager` + Spatial Anchor（create/load/remove，文档称锚点上限 ≤1024、建议距离 ≤3m、召回 ≤5m）把统计看板或卡台锚定到真实桌面/墙面，配合 `com.pico.spatial.sense`/`com.pico.spatial.tracking` 6.3.4 依赖与 `com.picovr.permission.SPATIAL_DATA`（依据 `docs/research/claude-sweep/pico-official-dev.md:58`、`docs/handoff/GAPS_games-clones.md:314,198`；Manifest 注释 `AndroidManifest.xml:7-11` 已预留说明）。

## 五、建议的收口顺序

1. 提交前必做（代码侧半天内）：Q3 评级音效分级、Q4 决定空间音接线或删加载、Q5 触觉手别、Q9 补 S 键或改 SPEC、Q2 根级 Esc 处理并真机键盘验证、Q6 看板开关状态 reconcile。
2. 低成本空间增量（1–2 天，直接抬交互分）：C4（hover 抬升，同时销 Q10）→ C2（backgroundMaterial）→ C1（ObjectAudio 方位音，同时销 Q4）→ C3（手别触觉，销 Q5）。
3. 质量与文档一致性：Q7 错词列表 LazyColumn、Q11 卡片高度预算、Q12/Q13/Q14 键盘焦点与语义、Q15 看板滚动提示、Q16 WorldScale 口径。
4. 评分证据闸门（不可由读码替代）：Q1 按 SPEC 16.3 完成真机 soak 与三输入路径验收、采集真机图/视频；若时间允许做 C5 Stage Mixed 并录「双窗同步+透视翻面+MR 卡台」片段。

## 六、主要证据来源

- 作品仓库（本机）：`/Users/ln/Developer/Personal/wordspace-xr/README.md`、`docs/SPEC.md`、`docs/ROADSHOW.md`、`docs/dev/SPATIAL_API_NOTES.md`、`vibelab.yaml`、`app/src/main/AndroidManifest.xml`、`app/src/main/kotlin/io/github/boulea7/wordspace/` 下 `WordSpaceApp.kt`、`platform/LaunchActivity.kt`、`state/StudyController.kt`、`ui/`（`WordSpaceRoot.kt`、`StudyScreen.kt`、`StudyCardStack.kt`、`CardFlip.kt`、`StatsBoardWindow.kt`、`TodayScreen.kt`、`ScreenScaffold.kt`、`MistakesScreen.kt`、`DecksScreen.kt`、`OnboardingScreen.kt`、`WordDetailWindow.kt`、`components/UiKit.kt`）、`spatial/SpatialAudioCuePlayer.kt`、`spatial/SpatialHapticFeedback.kt`、`tokens/WordSpaceTokens.kt`、`speech/SpeechPlayer.kt`；截图 `store/screens/real-*.png` 与测试 `app/src/test/kotlin/.../screenshot/StoreScreenScreenshotTest.kt`、`StoreScreenFixtures.kt`。
- 看板仓库（本机）：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/CONTESTS_AND_AWARDS.md:43`（官方交互体验 15 分口径）、`docs/CAPABILITY_MAP.md:52,186`、`docs/research/claude-sweep/pico-official-dev.md:64,570`、`docs/ECOSYSTEM_AND_REVIEWS.md:73`、`docs/handoff/GAPS_games-clones.md:198,314`、`tools/spatial-lint/src/rules.mjs:219-256`（SP-A11Y-001/SP-ERG-001/002）、`docs/handoff/reviews/README.md`（跨仓评审共性模式）。
- SDK 字节码核验：`~/.gradle/caches/modules-2/files-2.1/com.pico.spatial.core/core/6.3.4/1b4fe035a1b66d4f34e913395e7eafc148516a7f/core-6.3.4.aar`（含 `com/pico/spatial/core/ecs/ObjectAudioComponent.class` 等音频类）。
- 公开网页（文档中引用，未在本次评审中重新联网抓取）：PICO Spatial Audio 概览 `https://developer.picoxr.com/document/spatial-sdk/spatial-audio-overview/`；官方样例 `https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialAudio`。
- 本报告所有「待核」项均为需 PICO Space Pro 真机、蓝牙键盘/手柄或官方样例签名才能闭环的运行时事实；代码与文件层面的结论均已在上述路径核对。
