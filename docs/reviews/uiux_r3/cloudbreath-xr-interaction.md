# 云息 Cloudbreath · 空间交互评审（uiux_r3）

- 评审对象：`~/Developer/Personal/cloudbreath-xr`（Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose；目标设备 PICO Space Pro / PICO OS 6；完全离线呼吸练习应用）。
- 评审基线：仓库 HEAD `ece59be`（`chore: remove machine-specific paths before publishing`，2026-12-04）。评审进行期间该工作树有未提交的版式微调（`app/src/main/kotlin/io/github/boulea7/cloudbreath/ui/BreathStageScreen.kt`、`ui/JournalWindow.kt` 的底部淡入/间距调整，以及新增未跟踪测试 `app/src/test/kotlin/io/github/boulea7/cloudbreath/state/SoakSimulationTest.kt`）；本报告以我实际读到的代码与 `store/screens/` 渲染图为准，WIP 改动的最终效果标注「待核」。
- 评审日期：2026-12-04。评审方式：通读 `README.md`、`docs/ROADSHOW.md`、`docs/SPEC.md`、`vibelab.yaml`、`AndroidManifest.xml`、`Main.kt`、`platform/`、`state/`、`core/`、`audio/`、`spatial/`、`tokens/`、`i18n/` 与全部 `ui/` 交互代码；逐张查看 11 张 Roborazzi/Robolectric 真实 Compose 渲染图（`store/screens/real-*.png`）并对关键区域做像素裁剪核对；复跑 `app/build/test-results/testDebugUnitTest/TEST-*.xml` 统计与 README 指定路径的 spatial-lint。未运行 adb、未安装/启动头显应用、未修改 cloudbreath 仓库任何文件（裁剪图写在 `/tmp/cb-crops/`）。
- 引用约定：代码路径均相对 cloudbreath-xr 仓库根；截图为 JVM 渲染的真实 Compose 树（测试源码 `app/src/test/kotlin/io/github/boulea7/cloudbreath/screenshot/StoreScreenScreenshotTest.kt:29-73` 说明其不含 Spatial 宿主），不等同真机截图。

## 总体评分：12.5 / 15

一句话结论：**这是一个完成度与工程纪律明显高于一般参赛作品的空间呼吸应用**——节律数学、暂停冻结、双窗口同一状态源、三通道输入等价、无障碍令牌与测试/物料闭环都有代码和测试支撑，路演文档的诚实度尤其难得；但以「PICO 空间交互」的评审尺度看，它当前仍是**高质量平面窗口（Planar）应用**而非体积化空间体验，核心「注视云团」目标的视觉边界与真机注视/捏合/悬停链路尚无任何真机证据，首屏配置折叠与节律触觉缺口是两个会直接影响现场演示和跟练体验的可修问题。

| 评审维度（满分 3） | 得分 | 主要依据 |
| --- | --- | --- |
| 注视云团开始：核心目标与凝视/捏合链路 | 2.5 | 云为引擎帧纯函数、命中盒覆盖整个舞台、`spatialHoverEffect()+clickable` 与 CTA/Space 等价（`ui/BreathStageScreen.kt:1173-1187`）；但云体与奶白面板明度对比约 1.04:1（按 `tokens/CloudbreathTokens.kt:196-201` 色值计算），悬停反馈真机表现待核，READY 云静止无呼吸预览 |
| 双窗口共享同一次呼吸（伴侣条） | 2.6 | 主窗与日历窗共用 `CloudbreathController.shared` 单例与同一 `frame`（`Main.kt:46-84`；`ui/BreathCompanionBar.kt:57-83`），相位映射为纯函数且有 7 个专测；截图中进度 0.70 与夹具 2.8s/4s 一致（`screenshot/StoreScreenFixtures.kt:175,338`）；但伴侣条只读、日历窗聚焦时 Space 不能暂停 |
| 呼吸节奏反馈：视觉 / 音频 / 触觉 | 2.4 | 视觉包络有正弦缓动与减少动效档位（`core/BreathMotion.kt:38-67`）；相位钟声 + 三通道 CC0 混音淡入淡出 + 完成音（`state/CloudbreathController.kt:491-498`；`audio/AmbientMixer.kt`）；触觉仅用于提交/完成且配置了 Zero Hover Buzz（`spatial/SpatialHapticFeedback.kt:16-22,32-42`），**相位切换本身无触觉锚点**，脉冲硬编码右手柄 |
| 键盘与手柄兜底 | 2.7 | 三条输入路径汇聚同一控制器动作；按键自动重复过滤、Enter 放行聚焦控件、Space 冒泡兜底、Android 13+ 返回优先级链完整（`BreathStageScreen.kt:176-237`；`platform/LaunchActivity.kt:20-36`；`state/CloudbreathController.kt:444-471`）；ROADSHOW §2.3 兜底手册可操作；缺口在第二窗口键位与射线拖拽滚动的真机验证 |
| 长时间舒适度 / 无障碍 / 验证完成度 | 2.3 | 会话最长 10 分钟、三档字号、减少透明度/动效、触觉与提示音可关、可点目标 ≥60dp 令牌、文字对比多在 4.5:1 以上、125 个测试 XML 实测 0 失败；但无夜间柔光模式、大字号主舞台无截图测试、TalkBack 与 30 分钟 soak 未真机执行、spatial-lint strict 当前复跑有 2 warning |

评分口径：15 分制下 12.5 对应「可直接参赛/路演，修补 P1 项后具备冲击交互奖项的完成度」；扣分集中在**空间化深度（-1.0）**与**真机验证缺口（-0.8）**，其余为具体交互细节（-0.7）。

## 已核实的强项（评审中确认，供看板与后续 lane 引用）

1. **节律不是静态动画**：`BreathTimeline` 以半开区间逐毫秒计算相位/进度/倒计时/周期，`BreathCloud` 缩放与光晕是 `BreathFrame` 的纯函数，暂停冻结、切后台按 RUNNING 墙钟增量结算（`core/BreathTimeline.kt:57-182`；`core/BreathSession.kt:142-170,221-229`）。
2. **双窗口状态同步架构干净**：同一进程单例 Compose State，伴侣条合并为单个语义节点并带无障碍描述（`BreathCompanionBar.kt:103-114`）；无会话时返回 null 隐藏（`BreathCompanionBar.kt:59-76`）。
3. **输入兜底经过深思**：键盘处理显式忽略 `repeatCount`、刻意不拦截 Enter、Space 走冒泡阶段让聚焦控件先消费（`BreathStageScreen.kt:171-237`）；返回链覆盖清空确认→结束确认→设置→会话结束确认→完成面板→日历窗→退出（`CloudbreathController.kt:444-471`）。
4. **人因红线有代码约束**：`ZeroHoverBuzzHapticConfiguration` 把 hover/press/step 振动全部置 None，触觉只在刻意提交时触发且全部 try/catch 防御（`SpatialHapticFeedback.kt:16-61`；`Main.kt:50-52,77-79`）。
5. **验证与物料纪律可信**：`app/build/test-results/testDebugUnitTest/` 14 个 XML 合计 125 tests / 0 failures / 0 errors / 0 skipped（本次用 Python 解析 XML 实测）；商店 11 张 `real-*.png` 由真实 Compose 树渲染（`StoreScreenScreenshotTest.kt:33-73`）；Manifest 无任何 `uses-permission`（`app/src/main/AndroidManifest.xml`）。

## 问题清单（共 18 条：P1 主要 6 条，P2 次要 12 条）

> 严重度按「对评审演示/核心体验的影响」排序；每条给出可核对证据与修复方向。标注「待核」者必须在 PICO Space Pro 真机或公开文档上复核。

### P1-1　默认首屏看不到「音景」分段，路演脚本第 5 步缺滚动动作

- 现象：主窗口默认 1120×680dp、默认字号 1.0 时，左侧配置列在「时长」分段之后，「音景 无/雨/鸟鸣/风」四段与通道音量位于滚动折叠线以下；首屏只能看到被底部淡入层洗白的「音景」标签残影，四个分段不可见、不可点。
- 证据：`store/screens/real-stage-ready-zh.png`（2240×1360，即 1120×680dp@2x）底部裁剪中，时长 chips 下方仅有淡色「音景」二字，分段行被裁；`store/screens/real-stage-ready-en.png` 同样可见 "Soundscape" 标签与四个半隐 chip 顶边。布局代码：配置滚动列包含序列/三节律/时长/音景四组（`ui/BreathStageScreen.kt:706-899`），滚动视口由 `Box(Modifier.weight(1f))` 限定（`BreathStageScreen.kt:701-705`），音景组在最后（`BreathStageScreen.kt:816-898`）；底部 34dp 淡入覆盖在滚动内容之上（HEAD 版本 `ConfigScrollBottomFade`，`BreathStageScreen.kt:947-961` 附近）。
- 文档与演示不一致：`docs/ROADSHOW.md:14`（0:55–1:05 分镜）与 `docs/ROADSHOW.md:41-42`（Runbook 第 4–5 步）让演示者「再点『雨』音景段」，但步骤中没有「先滚动配置面板」；`README.md:84` 的屏幕清单把音景分段列为配置面板内容，未说明首屏需滚动。
- 影响：现场评委或用户按脚本直接找「雨」段会找不到；VR 平面面板的纵向滚动依赖射线按住拖拽或手柄拖拽，注视+捏合（单击）不能滚动，滚动可达性本身待真机核。
- 评审期间动态：工作树已把淡入从 34dp/0.35 拐点改为 22dp/0.6 拐点并在音景组前加 16dp `Spacer`、组间距 6→4（`BreathStageScreen.kt:707-711,823,947-970` 的未提交 diff；13:28 重渲染的 `real-stage-inhale-zh.png` 已含新代码）。方向正确但未提交、未由我重跑截图测试与 lint 验证；默认首屏音景分段仍在折叠线以下（新渲染裁剪中只见锁定提示与固定提示音行）。
- 建议（低成本）：把「音景」四段压缩为与「提示音」同风格的第二固定页脚行（或把音景组上移到时长之前、序列组改为可折叠），保证 1120×680/字号 1.0 下四段完整可见；若保留滚动，在 Runbook 第 5 步显式加「射线在配置列内上滑」并给滚动列加可见滚动条/边缘箭头。

### P1-2　会话锁定提示落在淡入渐变区内被叠加洗白，关键解释可读性不足

- 现象：练习进行中（RUNNING/PAUSED）时长组下方的锁定说明「练习进行中，模式与时长将在下次练习生效」颜色过淡，近似水印；它是解释「为什么三张节律卡变淡且不可点」的唯一文案。
- 证据：`store/screens/real-stage-inhale-zh.png` 与 `store/screens/real-stage-paused-zh.png` 底部裁剪（`/tmp/cb-crops/real-stage-inhale-zh_bottom.png` 等）中该句位于固定「提示音」行上方、与底部淡入渐变重叠；文案节点在 `ui/BreathStageScreen.kt:797-804`（`copy.configLockedHint`，色值 `TextMuted`）。淡入层是滚动 `Box` 内后声明的兄弟节点，绘制在滚动列之上（`BreathStageScreen.kt:901-905` 与 `947-970`），渐变末端不透明色为 `CloudbreathTokens.GlassWindowOpaque #FDFBF7`（`tokens/CloudbreathTokens.kt:79`）。按令牌色值计算 `TextMuted #6B6354` 对 `#FDFBF7` 对比约 5.74:1（纯 Python WCAG 亮度计算），但被半透明奶白渐变叠加后有效对比下降；13:28 新渲染（22dp 淡入）裁剪中该句仍偏淡。
- 影响：锁定状态是空间练习中最需要被理解的约束（避免用户反复捏合已禁用卡片产生「失灵」感）；低对比 + 被渐变覆盖会削弱该反馈，且大字号下该句位置更靠下（见 P2-12）。
- 建议：把锁定提示移出滚动列、改为时长组下方的固定单行（或给它一个 `AccentSoft`/`GlassControl` 小底衬）；淡入渐变只覆盖真正被裁切的卡片边缘且不压文字；补一张「练习中配置面板」的 Roborazzi 断言/截图（现有 11 张截图无锁定态配置特写）。

### P1-3　首要注视目标「云团」与面板底色对比过低，悬停/注视反馈的真机表现未验证

- 现象：云团主体为白→极浅蓝渐变（`CloudWhiteTop #FFFFFF`、`CloudWhiteBottom #E9F0FC`），落在约 86% 暖奶白玻璃面板（`GlassWindow #DBFCFAF5`，`CloudbreathTokens.kt:77,196-201`）上；按色值近似计算云白对奶白底对比仅约 1.04:1、云底浅蓝约 1.10:1，云的轮廓主要靠 1.4dp 渐变反光边（`CloudCanvas.kt:157-174`）、浅蓝地面阴影（`CloudCanvas.kt:141-155`）与光晕（`CloudCanvas.kt:77-93`）维持。截图中云可辨（浅蓝下体与阴影），但边界柔和。
- 证据：`store/screens/real-stage-ready-zh.png`、`real-stage-inhale-zh.png` 云区；绘制实现 `ui/CloudCanvas.kt:95-174`；命中盒与 `spatialHoverEffect()` 在 `ui/BreathStageScreen.kt:1173-1187`。`spatialHoverEffect` 是 PICO Spatial SDK 的悬停修饰符，其在真机注视/射线悬停时的视觉（高亮/缩放/光标）不被 Roborazzi JVM 渲染覆盖；`docs/ROADSHOW.md:100`（Q6）自认未做系统读屏真机专项，注视体验依赖头显系统与佩戴状态。
- 影响：本应用的第一交互承诺是「注视云团，捏合开始」（`i18n` `hintReady`，截图 `real-stage-ready-zh.png` 右下）。目标边界越柔、悬停反馈越不明确，注视点漂移或佩戴偏差时越容易误判「没对准」；亮环境透视/低视力用户风险更高。应用已有「减少透明度」（纯白实底）但不改变云色，无高对比云变体。
- 建议：给云团增加常驻的极淡目标轮廓/呼吸光圈（或 READY 时一圈慢速虚线环），并让悬停态在 Canvas 上有可感知反馈（rim 增亮 + 不超过 1.06 的轻微放大，参照 kit spatial-lint `SP-ERG-003` 对 hover 跳变的约束，来源：`../pico-space-pro-kit/tools/spatial-lint/README.md`）；新增「高对比云」开关（加深云底蓝/描边或改深色云）；真机用 ego/录屏核对注视悬停与捏合成功率（本评审未执行，待核）。

### P1-4　呼吸节律缺少相位级触觉反馈，且触觉脉冲硬编码右手柄

- 现象：任务评审轴要求核对「呼吸引导的节奏反馈（视觉、音频、触觉）」。当前触觉只在三类刻意提交时触发：选择控件 `confirmSelection`（14ms/220Hz/level32）、捏合切换 `confirmSelection`、自然完成 `commitPinch`（18ms/180Hz/level45）、清空数据 `destructiveConfirm`（28ms/120Hz/level68）（`spatial/SpatialHapticFeedback.kt:32-42`；调用点 `ui/BreathStageScreen.kt:133-136,151-155,293,309`）。相位切换时控制器只调用 `mixer?.playCue()` 钟声（`state/CloudbreathController.kt:491-498`），没有任何相位触觉；`docs/ROADSHOW.md:15` 的核心演示也只描述视觉 + 钟声。
- 影响：呼吸练习的典型跟练场景是闭眼或视线离开窗口（睡前放松序列尤其如此），视觉通道不可用时只剩音频；相位边界（尤其 4-7-8 的 7s 屏、方块的 4s 屏）缺少触觉锚点，多通道节奏引导不完整。另外所有脉冲都写死 `HandController.Right`（`SpatialHapticFeedback.kt:33,37,41,47-48`），左手柄操作或手部追踪捏合（应用首推的「注视云团+捏合」路径）时触觉是否到达对应手，待真机核；异常虽被 try/catch 吞掉不会崩溃，但反馈可能静默缺失。
- 建议（低成本，详见升级 U3）：在 `detectPhaseCue` 的相位变化分支增加一个可由现有「触觉反馈」开关控制的极短相位脉冲（如吸气起点 12ms/180Hz、呼气起点 10ms/140Hz、屏相不震或更轻），并把 `hand` 改为跟随最近一次输入来源或对双手各发一次；设置中可把「触觉反馈」细分为「操作触觉 / 节律触觉」。

### P1-5　实时伴侣条只读，日历窗聚焦时键盘 Space 不能暂停/继续

- 现象：第二窗口顶部伴侣条镜像相位与进度，但没有任何控制按钮（`ui/BreathCompanionBar.kt:93-153` 仅云点、相位文案、秒数、进度条、暂停标签）。日历窗根节点的预览键处理只响应 `Esc`/`C` 关闭（`ui/JournalWindow.kt:142-154`）；全局 Space 切换挂在主窗口根节点的冒泡键事件上（`ui/BreathStageScreen.kt:229-237`）。PICO 多窗口下键事件分发到聚焦窗口，因此日历窗聚焦时按 Space 不会切换会话；若焦点恰在「关闭」或月份按钮上，Space/Enter 会激活该控件（例如关闭日历窗），与主窗口「Space 全局切换呼吸」的心智不一致。
- 证据：`ui/JournalWindow.kt:139-166`（根 Column 的 `onPreviewKeyEvent` 仅 Esc/C）；`ui/BreathStageScreen.kt:225-237`（Space 处理注释明确「only when no focused control handles it」）；ROADSHOW Runbook 第 9–10 步（`docs/ROADSHOW.md:46-47`）在打开日历窗后只演示查看与 C/Esc 关闭，未提供在日历窗内暂停的路径。手柄射线可指向主窗口 CTA，但双窗并排时需要跨窗瞄准。
- 影响：「双窗口共享同一次呼吸」目前是**单向镜像**（主窗控制、日历窗观看）；评委在 1:35–1:50 多窗口环节若想在伴侣条所在窗口直接暂停，没有入口；键盘兜底在第二窗口不完整。
- 建议（低成本，详见 U1）：在伴侣条右侧加一个 60dp 命中的暂停/继续 IconButton（复用 `controller.toggleSession()` 与现有触觉/选择音），暂停态显示播放图标；`JournalWindow` 的 `onPreviewKeyEvent` 增加 Space：当焦点不在按钮/滑块上时转发 `controller.toggleSession()`（与主窗同样的焦点优先规则）。

### P1-6　空间交互的真机验收证据整体缺失，关键链路停留在 JVM/静态层

- 事实：README 明确「真机安装、启动、截图与 30 分钟 soak 由用户本人在 PICO Space Pro 上执行（Agent 不对头显执行任何 adb 写操作）；Agent 的验证边界为编译、JVM 单测、lint 与代码审查」（`README.md:153-154`）；`docs/ROADSHOW.md:103`（Q7）同样说明 JVM 截图「不等同于真机渲染」。README 列出的 5 张真机补拍清单 `docs/screenshots/01-stage.png` 等（`README.md:72-76`）所在目录 `docs/screenshots/` 当前不存在（本次 `ls` 核实）。
- 未被真机证据覆盖的交互点（均为代码/截图无法证明的 PICO 运行时行为，标待核）：① 注视悬停高亮与捏合命中率、注视漂移时的表现；② `spatialHoverEffect()` 在云盒/卡片上的实际视觉；③ 射线按住拖拽滚动配置列与日历长列表；④ `Augment` 底部状态胶囊（`BreathStageScreen.kt:260-281`，锚点 Bottom、`offset y=-24/z=24`）与底部 CTA 行的几何关系是否重叠/抢焦点；⑤ `SubwindowPlacement.Right` 设置窗与主窗、日历 `WindowContainer` 的实际摆放与焦点切换；⑥ 手柄 B/Y 的 `OnBackInvokedCallback` 在多窗口聚焦时的分发（`platform/LaunchActivity.kt:23-35`）；⑦ 手部追踪捏合时触觉路由；⑧ TalkBack/空间读屏焦点链（ROADSHOW Q6 自认未专项验证，`docs/ROADSHOW.md:100`）；⑨ 30 分钟 soak 的内存/音频播放器复用/帧循环稳定性（`audio/AmbientMixer.kt:33-34` 注释自称按 30 分钟 soak 设计，但 soak 尚未由本人执行）。
- 缓解因素（已核实）：核心领域逻辑有 125 个测试 XML 全绿（本次解析 `app/build/test-results/testDebugUnitTest/TEST-*.xml`：14 文件、tests=125、failures=0、errors=0、skipped=0），截图测试覆盖真实 Compose 树，控制器对完成竞态/写队列/恢复有专测；评审期间工作树还新增了纯 JVM 的 `app/src/test/kotlin/io/github/boulea7/cloudbreath/state/SoakSimulationTest.kt`（注释称驱动 46 模拟分钟/2760 步，未提交，我未运行）。
- 建议：把真机验收做成一页带勾选的 Runbook（安装→15 步操作→注视失败兜底→30 分钟 soak→5 张真机截图），优先录屏 P1-1/P1-3/P1-5 三个链路；在比赛锁定 commit（SPEC §9.1 写 2026-12-19 前）前至少完成一次完整彩排（ROADSHOW §2.1 已要求，需补执行证据）。

### P2-7　路演开场分镜描述的「待机云自行呼吸 + 44sp 倒计时」与 READY 实际画面不符

- 证据：`docs/ROADSHOW.md:11`（0:00–0:20）写「不操作，让云团自己呼吸……按节律缓慢缩放，相位文字与 44sp 倒计时」；但 READY 时 `controller.frame == null`，`BreathCloud` 走静态姿态 `READY_SCALE = 0.92`、光晕 alpha 固定 0.72（`ui/CloudCanvas.kt:42-52`；`core/BreathMotion.kt:17`），舞台底部渲染的是「注视云团，捏合开始」+ 三节律速览（`BreathStageScreen.kt:1248-1271`；`store/screens/real-stage-ready-zh.png`、`real-stage-ready-en.png`），没有相位大字与倒计时。44sp 倒计时只在 RUNNING/PAUSED 出现（`BreathStageScreen.kt:1292-1297`）。
- 影响：若演示者严格按分镜在开场 20 秒不操作，评委看到的是静止云与提示语，与台词「让云团自己呼吸」矛盾；彩排时需先开始会话或修改分镜。
- 建议：二选一——① 低成本：READY 云用 `BreathMotion` 信封跑一个慢速共振预览（见 U5）；② 改 ROADSHOW 开场词，明确「开场是待机云，0:45 选节律后 1:05 捏合开始才看到呼吸」。

### P2-8　spatial-lint `--strict`「0 问题」声明当前不可复现（2 warning，退出码 1）

- 证据：`vibelab.yaml:57` 称「spatial-lint strict 0 问题」；`README.md:147-150` 给出命令 `node ../pico-space-pro-kit/tools/spatial-lint/cli.mjs --strict app/src/main/kotlin app/src/main/AndroidManifest.xml app/build.gradle.kts`（lint 位于同级 kit 检出）。本次按该路径复跑（2026-12-04）：`scanned 34 file(s)`，`FAIL 0 error(s), 2 warning(s)`，两条均为 `SP-ERG-002`：`ui/JournalWindow.kt:193` 滚动列 `Arrangement.spacedBy(12.dp)` 与 `ui/JournalWindow.kt:308` 日历卡列 `Arrangement.spacedBy(10.dp)`（<16dp 空间最小间距）；直接运行（不经管道）退出码为 1。评审早期同一命令在 WIP 编辑前报行号 183/298，编辑后移到 193/308，告警内容不变。
- 研判：两条告警是启发式误报成分较大——被标记的是承载多组卡片的纵向 Section 栈，真正相邻的交互控件（月份前后箭头）在 `SpaceBetween` 两端、关闭按钮独占标题行，可点目标均经 `spatialHitTarget()` 保证 ≥60dp；但仓库 CI（`.github/workflows/ci.yml`）只跑 `assembleRelease`、`tools/vibelab_check.py` 与 Python 单测，**不跑 spatial-lint**，所以声明与工具现状的漂移不会被 CI 拦截。也可能是同级 kit 的 lint 规则版本新于写声明时（版本差异待核）。
- 建议：把两处 Section 间距改为 `CloudbreathTokens.GapMin`(16dp) 或对非按钮栈加行内抑制注释并在 `vibelab.yaml` 注明 lint 版本；或把 spatial-lint 纳入 CI 并锁定工具版本，使「strict 0 问题」可复现。

### P2-9　`docs/SPEC.md` 窗口尺寸与布局描述滞后于实现

- 证据：`docs/SPEC.md:141`（§5.2 声明行）仍写日历窗 `defaultSize = WindowContainerSize(720.dp, 820.dp, 0.dp)`，而 `Main.kt:71` 实际为 `WindowContainerSize(width = 760.dp, height = 980.dp, depth = 0.dp)`，`Main.kt:64-70` 注释记录了 720×820→940→960→980 的调整过程；`README.md:25,87` 与 `docs/ROADSHOW.md:17,46` 均为 760×980。SPEC §5.1 线框图（`docs/SPEC.md:117-137`）把「音景 无/雨/… 分段 + 雨音量」与「提示音 [开]」画在同一滚动配置区，实际实现把提示音开关+音量抽成固定页脚 `CueSoundCompactRow`（`ui/BreathStageScreen.kt:909-924`；`ui/CloudControls.kt:249-317`）。
- 影响：评审/复现者按 SPEC 核对会得到不一致参数；不影响运行，但削弱「文档与代码一致」这一该项目的核心卖点（ROADSHOW 开头自称所有文案与代码一致，核对日期 2026-12-04）。
- 建议：同步 SPEC §5.1/§5.2 的尺寸与布局描述，或在 SPEC 顶部标注「以 README 屏幕清单与代码为准」。

### P2-10　日历日格不可点，与 SPEC 中「格子点击热区 ≥60dp」的意图不符

- 证据：`docs/SPEC.md:146` 要求月历「视觉格 ≥56dp、点击热区 ≥60dp」；实现中 `CalendarCell`（`ui/JournalWindow.kt:607-671`）只有 `semantics { contentDescription = ... }`，没有 `clickable`/`spatialHoverEffect`；格高固定 `50.dp`（`JournalWindow.kt:616`）。数据侧 `JournalView.checkIns` 含每条 `CheckIn`（含日期、模式、分钟、`programId`），具备按日下钻的全部数据。
- 影响：日历是第二窗口的主视觉，但只能看不能点；评委无法从月历格进入「某天练了什么」，最近记录列表又只有最近 20 条（`README.md:87`）。这是一个低成本、高空间交互感的增强点（见 U5 之外的备选：日格明细弹层）。
- 建议：给日格加 `clickable + spatialHoverEffect`（命中盒用 `spatialHitTarget` 或把格高提到 ≥56dp 并加 padding），点击在日历窗内弹出当日记录小卡；无记录日点击给空态提示或不响应（语义上标注不可用）。

### P2-11　序列练习的打卡记录在「最近记录」不回显序列名

- 证据：序列完成时记录的 `mode` 取最后一段节律（`core/BreathSession.kt:235-248`：`program?.segmentAt(activeElapsedMs)?.mode ?: config.mode`），`plannedMinutes` 为序列总分钟（`core/BreathSession.kt:18-28` 中 `SessionConfig.normalized()` 把 program 映射为 `durationMinutes = program.totalMinutes`；`SessionConfig` 数据类定义在同文件 `:9-15`，仓库无独立 `core/SessionConfig.kt`）；`RecentRecordRow` 只渲染 `modeName · minutesOption(plannedMinutes)` 与完成/提前标签（`ui/JournalWindow.kt:674-705`），未使用 `CheckIn.programId` 与 `CloudbreathStrings.programName`（序列名映射存在于 `i18n/CloudbreathStrings.kt`，主配置卡已用）。
- 影响：「睡前放松」（共振 3+4-7-8 5=8 分钟）自然完成后，最近记录显示为「4-7-8 呼吸 · 8 分钟」；手动时长只有 3/5/10，8 分钟虽能反推是序列，但列表层面看不到「睡前放松」身份，跨天回看与路演「打卡记录携带 programId」（`README.md:18`）的价值没有在 UI 闭环。
- 建议：`RecentRecordRow` 对 `record.programId != null` 显示序列名（如「睡前放松 · 8 分钟」），模式可作为副标题或标签；月历格语义描述也可带序列名。

### P2-12　三档字号在主舞台/日历的布局没有截图测试覆盖，固定格高与首屏预算按标准字号 tuned

- 证据：字号三档 1.0/1.15/1.3（`core/CloudbreathSettings.kt:91-94`），`CloudbreathTokens.scaled` 统一乘算（`tokens/CloudbreathTokens.kt:219-221`）；11 张截图中只有 `real-settings-top-zh.png` 用 Large(1.15)+不透明+减动效夹具（`screenshot/StoreScreenFixtures.kt:310-321`），主舞台与日历没有 Large/XLarge 渲染。日历格高固定 `50.dp`（`ui/JournalWindow.kt:616`），格内日期（CalendarDaySize 16sp）+ 18dp 对勾在 1.3 倍下堆叠接近 46dp 内容上限；主配置首屏预算的注释明确是按 1120×680 / textScale=1 收紧（`BreathStageScreen.kt:399-407,697-700`）。
- 影响：字号是核心无障碍承诺（README:37），但特大字号下锁定提示可能被推出折叠线、日历格内容偏挤、固定紧凑行（提示音一行塞图标+标签+开关+滑块+百分比）在 1.3 倍下余量变小；这些都没有自动化渲染或真机核对。
- 建议：增加 `textScale=1.3` 的 READY/练习中/日历三张 Roborazzi 截图并人工核对；日历格改为 `heightIn(min=50.dp)` 或按字号自适应；紧凑行在特大字号下允许百分比换行/隐藏图标。

### P2-13　每帧 `frame` 状态被整个日历窗顶层订阅，长会话性能只靠 JVM soak 旁证

- 证据：控制器 `frame` 是 Compose `mutableStateOf`（`state/CloudbreathController.kt:89`），主窗帧泵每帧 `controller.pump()` 写入（`ui/BreathStageScreen.kt:120-124,417-430`）；日历窗内容顶层直接读 `controller.sessionStatus, controller.frame` 计算伴侣条（`ui/JournalWindow.kt:137`），使 `JournalWindowContent` 作用域每帧重组（子树多有 `remember(view.revision, ...)` 与稳定参数可跳过，但顶层函数体与状态读取每帧执行）。`AmbientMixer` 复用 5 个 MediaPlayer 并在注释中声称按 30 分钟 soak 设计（`audio/AmbientMixer.kt:33-34`）；评审期间新增的 `SoakSimulationTest.kt`（未跟踪、未提交）用 2760 个一秒步模拟 46 分钟驱动核心状态机，但不含 Compose 重组与真机渲染。
- 影响：双窗同帧同步是卖点，当前架构正确但每帧重组范围偏大；在 PICO Space Pro 上双窗 + 三音景 + 帧动画持续 8–10 分钟（序列最长 8 分钟、手动最长 10 分钟）的帧率/内存/播放器稳定性无真机数据。
- 建议：把伴侣条订阅收敛到一个只暴露 `CompanionSnapshot` 的派生状态（或让 `BreathCompanionBar` 自己读 `frame` 并以 `remember` 映射），避免日历整树每帧失效；真机执行 ROADSHOW 的 30 分钟 soak 并记录帧率/内存（待核）。

### P2-14　呼吸音频未做空间化，且 AmbientMixer 不申请/处理音频焦点

- 证据：相位钟声与完成音由 `AmbientMixer` 用 `MediaPlayer` 从 assets 播放（`audio/AmbientMixer.kt:86-93,122-151`，资产 `app/src/main/assets/audio/cue_bell.ogg`、`complete_jingle.ogg`），三通道音景同为本地循环 MediaPlayer（`AmbientMixer.kt:306-310`）；UI 提交音走 PICO 系统 `LocalAudioEffectPlayer.playSystem(SpatialSoundEffect.*)`（`spatial/SpatialAudioCuePlayer.kt:44-50`）。全文件无 `AudioManager`/`AudioFocusRequest`/`AudioAttributes`。
- 影响：作为「空间」应用，引导钟声是平面立体声而非相对云团/窗口的空间声源（对呼吸引导而言居中音频未必是缺点，甚至更利于专注）；但与系统其他音频（如头显媒体、其他应用）的焦点/混音/ ducking 行为未处理也未验证，真机上可能与系统音冲突或被静默。
- 建议：至少为 MediaPlayer 设置 `AudioAttributes`（USAGE_MEDIA / CONTENT_TYPE_SONIFICATION）并在会话开始时请求音频焦点、失焦时暂停/降音；若 SDK 6.3.4 支持自定义资产的空间音频源，可把相位钟声挂到云团位置做轻微空间化（低成本验证项，待核 API）。

### P2-15　缺少夜间/暗光舒适模式，与「睡前放松」旗舰场景的高-key 白主题冲突

- 证据：默认视觉为暖奶白高-key 玻璃：窗口面 `GlassWindow #DBFCFAF5`、卡片 `GlassCard #B8FFFDF8`、云顶纯白 `#FFFFFF`、光晕内色 `CloudHaloInner #E6FFFFFF` 且满相位 alpha 可达 1.0（`tokens/CloudbreathTokens.kt:77-86,196-201`；`ui/CloudCanvas.kt:81-93`；`core/BreathMotion.kt:27-29,58-59`）。设置项只有语言/减少透明度（切换为纯白实底 `GlassWindowOpaque #FDFBF7`，反而更亮）/字号/减少动效/触觉/提示音/音景混音/清空/关于（`ui/SettingsSubwindow.kt:105-324`；`README.md:88`）；全仓 grep 无 night/dark/夜间/深色主题。两个序列之一正是「睡前放松」（共振 3 分→4-7-8 5 分，`core/SessionProgram.kt:67-73`）。
- 影响：睡前在暗环境戴头显做 8 分钟放松时，大面积亮白面板 + 发光云可能偏刺眼，与助眠目标相悖；「减少透明度」不能降低亮度。长时间使用舒适度轴上这是最明确的产品级缺口。
- 建议（低成本，详见 U4）：增加「夜间柔光」开关（或选中睡前序列时提示开启），提供深暖墨玻璃色板 + 反白文字 + 降低云光晕上限；纯令牌 + `cloudGlassSurface` 选色即可，无需新窗口。

### P2-16　窗口几何与多窗布局不记忆，首次双窗摆放与 Augment/CTA 关系待真机确认

- 证据：日历窗声明 `resizeType = ContainerResizeType.Automatic`、默认 760×980（`Main.kt:61-75`）；设置为右侧 `Subwindow`（`ui/BreathStageScreen.kt:332-347`）；底部状态用 `Augment(anchor = NormalizedPoint3D.Bottom, offset = DpOffset3D(0, -24, 24), followViewpoints = {Front, Left/Right})`（`BreathStageScreen.kt:260-267`）。设置持久化键（`core/CloudbreathSettings.kt:73-89`）不含窗口位置/大小；ROADSHOW Q8 把「跨窗口拖拽/窗口位置记忆」列为后续（`docs/ROADSHOW.md:106`）。截图测试只渲染 `BreathStagePanel`/`JournalWindowContent` 内层，不含 Augment/Subwindow/WindowContainer 宿主（`StoreScreenScreenshotTest.kt:239-296`）。
- 影响：用户每次打开日历窗都用系统默认摆放；双窗并排时主窗底部 Augment 胶囊与 CTA 行、日历窗顶部伴侣条的实际空间关系只能真机确认；若 Augment 锚点偏移在 1120×680 面板上与 CTA 重叠，会影响点击（代码层面 CTA 在面板内底部、Augment 是独立 ornament 层，几何待核）。
- 建议：真机核对并录屏双窗布局；低成本改进是把用户调整过的窗口尺寸/位置写入 SharedPreferences 并在打开容器时应用（若 SDK 6.3.4 支持位置参数，待核），或至少在首次打开日历窗时给出「可拖动标题栏摆到主窗侧旁」的一次性提示。

### P2-17　TalkBack/空间读屏未做真机专项，语义覆盖虽全但未验证

- 证据：代码语义较完整：云盒随状态切换 `contentDescription`（`BreathStageScreen.kt:384-388,1179`；文案 `CloudbreathStrings.cloudA11y*`）、伴侣条合并语义节点（`BreathCompanionBar.kt:112-114`）、日历格与趋势柱每格描述（`JournalWindow.kt:511-513,576-582`）、开关/滑块带语义名（`ui/CloudControls.kt:115,171-173,227-228,296,307`）。但 `docs/ROADSHOW.md:100`（Q6）明确「没有在系统读屏（TalkBack）上做真机专项验证」；键盘 Tab 焦点链与 PICO 空间焦点/读屏的协同也无测试。
- 影响：无障碍是该项目的公开卖点之一（README:37-38），语义节点写得规范不等于在 PICO OS 6 读屏下顺序/焦点/播报正确；对评审中的「交互体验」维度，这是未闭合项。
- 建议：在真机开启 TalkBack 走一遍 15 步 Runbook（重点：云节点播报相位、伴侣条合并播报、滑块百分比、日历格描述）；把发现的焦点顺序问题记入 `docs/` 并补语义测试。

### P2-18　评审期间仓库存在并发未提交改动，评审基线与最终交付物需在锁定前对齐

- 事实：本次评审期间（2026-12-04 13:16–13:38）`docs/reviews/uiux_r3/` 内出现同一作品的其他 lane 报告（`cloudbreath-xr-glass.md`、`cloudbreath-xr-onboarding.md`，由并行工作流写入，非本任务输出）；cloudbreath-xr 工作树中 `BreathStageScreen.kt`、`JournalWindow.kt` 有未提交的淡入/间距修改（diff 见 P1-1/P1-2/P2-13 引用），新增未跟踪 `app/src/test/kotlin/io/github/boulea7/cloudbreath/state/SoakSimulationTest.kt` 与 `.kotlin/` 目录；13:28 有一次 `recordStoreScreens` 重渲染（7 张 PNG mtime 更新）。本报告的问题判断基于 HEAD `ece59be` 代码 + 我实际读取的工作树内容 + 我亲自查看/裁剪的截图；并发 WIP 恰好针对 P1-1/P1-2 的折叠淡入问题，但尚未提交、未由我重跑全量测试与 lint 确认。
- 建议：看板汇总时以「本报告 + glass/onboarding 两份同批报告」交叉核对；cloudbreath 作者应把淡入修复与 Soak 测试提交、重跑 `testDebugUnitTest`、`recordStoreScreens`、spatial-lint --strict 与 `tools/vibelab_check.py`，并在 ROADSHOW/ vibelab.yaml 更新验证结论后再锁定参赛 commit。

## 5 个低成本空间升级点（按「交互收益 / 实现成本」排序）

> 均为不改架构、不新增资产、可在一个工作批次内落地的改动；每条给出落点文件、做法与验收方式。对应上文问题编号。

### U1　把「实时呼吸伴侣条」升级为第二控制面：内联暂停/继续 + 日历窗 Space 兜底（对应 P1-5）

- 做法：在 `ui/BreathCompanionBar.kt` 的 `BreathCompanionBar` 行尾（暂停徽标旁）加一个 PICO `IconButton`，图标按 `snapshot.paused` 取 `PicoIcons.Outlined.PlayerPlay/PlayerPause`，`modifier = Modifier.spatialHitTarget()`（≥60dp），`onClick` 调用与主窗同一个 `CloudbreathController.toggleSession()`，并复用 `BreathStageScreen` 里的 `commitFeedback()`（触觉 `confirmSelection` + `audioCue.playSelectionCue()`）——需要把反馈回调从主屏下沉为控制器或在 `JournalWindow` 内用 `rememberSpatialHapticFeedback()/rememberSpatialAudioCuePlayer()`（两个 helper 已是 Composable 且防御式，`spatial/SpatialHapticFeedback.kt:67-71`、`spatial/SpatialAudioCuePlayer.kt:53-61`）。同时在 `ui/JournalWindow.kt:142-154` 的 `onPreviewKeyEvent` 增加 `KEYCODE_SPACE`：若当前焦点不在按钮/开关/滑块（可用 `LocalFocusManager` 或沿用主窗「Space 走冒泡」的模式——把 Space 处理从 preview 改为根 `onKeyEvent` 冒泡，让聚焦控件先消费），则 `controller.toggleSession()` 并返回 true；保留 repeatCount 过滤。
- 成本：约 40–60 行 Kotlin + 2–3 条 i18n（`companionPause`/`companionResume`）+ 1 个伴侣条截图测试更新。
- 空间价值：第二窗口从「监视器」变成「伴侣控制器」，双窗口共享同一次呼吸的叙事闭环到操作层；评委在日历窗即可暂停，路演 1:35–1:50 环节更稳。
- 验收：JVM 加映射/动作测试；Roborazzi 伴侣条暂停态截图；真机用手柄射线与蓝牙键盘在日历窗各暂停/恢复一次（待核）。

### U2　强化云团注视目标的空间反馈：常驻目标环 + 悬停增亮 + 高对比云（对应 P1-3）

- 做法：在 `ui/CloudCanvas.kt` 的 `drawCloudShape` 外层加一个极淡的目标环（沿云路径描一圈 `CloudRim` 低 alpha 或在云盒边缘画圆角呼吸光圈，alpha 随 `BreathMotion` fullness 微动）；在 `ui/BreathStageScreen.kt:1173-1181` 的云盒用 `remember { MutableInteractionSource() }` + `collectIsHoveredAsState()`（或直接依赖 PICO `spatialHoverEffect` 的 hover 态）驱动一个 `hovered` 状态，hover 时给 `BreathCloud` 传 `hoverBoost`：rim 宽度 1.4→2dp、rim alpha 提升、`graphicsLayer` 额外 scale 到 1.03（远小于 `SP-ERG-003` 的 1.06 跳变红线，来源 `../pico-space-pro-kit/tools/spatial-lint/README.md`）。在 `tokens/CloudbreathTokens.kt` 增加 `CloudHighContrast` 色板（云底改 `#C9D8FF`→`#AFC2FF`、rim 改 `AccentInk` 低 alpha），设置里加「高对比云」开关（`core/CloudbreathSettings.kt` 加字段 + `SettingsSubwindow.kt` 一行 `CloudToggleRow` + 中英字符串 + `SettingsPrefs` 持久化）。
- 成本：约 80–120 行（含设置项与字符串）；无新资产（全部 Canvas/矢量）。
- 空间价值：第一交互目标在透视背景与亮环境下边界明确，注视悬停有即时反馈，直接提升「注视云团捏合开始」的成功率与评委第一印象；高对比选项同时补无障碍。
- 验收：补 hover 态 Roborazzi（可在测试中注入 hover）；真机录屏核对注视悬停高亮与捏合（待核）；对比复算云体/底色 ≥3:1（图形对象 WCAG 1.4.11）。

### U3　补齐节律触觉锚点：相位切换微脉冲 + 双手路由 + 可开关（对应 P1-4）

- 做法：在 `state/CloudbreathController.kt:491-498` `detectPhaseCue` 的相位变化分支中，除 `mixer?.playCue()` 外，通过一个可注入的反馈接口触发相位触觉（控制器目前不持有 Composable 触觉 helper；最小改法是在 `BreathStageScreen` 的帧循环旁 `LaunchedEffect(controller.phaseTick)` 观察一个新增的 `phaseSignal: Int` 状态，或把 `SpatialHapticFeedback` 实例经 `attach` 类似方式提供给控制器——推荐前者，保持控制器纯状态）。脉冲参数用现有 `SpatialHapticFeedback.pulse(level, frequencyHz, durationMs, hand)`：吸气起点 level 22 / 190Hz / 12ms，呼气起点 level 18 / 150Hz / 10ms，屏相不震（避免 7s 屏中多余刺激）；受 `settings.hapticsEnabled` 控制，或新增 `rhythmHapticsEnabled`（默认开）并在设置「触觉反馈」下加子开关。把 `pulse` 的 `hand` 默认值从 `HandController.Right` 改为可传入最近输入手（捏合事件来源）或对 `Left`/`Right` 各发一次（SDK 支持度待核，异常已被 catch）。
- 成本：约 30–50 行 + 1 个设置字段/字符串 + 控制器相位信号测试（现有 `CloudbreathControllerCompletionTest` 可扩展）。
- 空间价值：让「吸/停/呼」有第三通道，闭眼跟练与路演「不看屏也能跟」成为可演示点；与 Zero Hover Buzz 红线不冲突（只在相位边界刻意触发，绝不在 hover 触发）。
- 验收：JVM 断言相位切换发出信号（用假反馈计数）；真机手柄/手部追踪各验证一次振感与开关（待核）；确认不产生 hover 马达疲劳。

### U4　新增「夜间柔光」色板与睡前序列联动调暗（对应 P2-15，兼顾长时间舒适度）

- 做法：在 `tokens/CloudbreathTokens.kt` 增加一套夜间令牌（如窗口面 `Color(0xF21B1A17)` 暖深墨 95%、卡片 `Color(0xCC26241F)`、文字主色 `#F3EDE2`、次色 `#C9C0AE`、强调色保持 `#7C93F5` 略提亮、云顶 `#E8EEFF`→云底 `#8FA6FF` 并把 `CloudHaloInner` alpha 上限从 1.0 降到约 0.55）；`cloudGlassSurface` 增加 `night: Boolean` 参数选色（或在 `BreathStagePanel`/`JournalWindowContent`/`SettingsSubwindowContent` 顶层按 `settings.nightMode` 切换令牌引用——最小侵入是让 `CloudbreathTokens` 的颜色改为按当前设置解析的函数/CompositionLocal）。设置加「夜间柔光」`CloudToggleRow`（`SettingsSubwindow.kt` 无障碍组附近），并在选中「睡前放松」序列时于配置列显示一行「睡前场景建议开启夜间柔光」带快捷开启；`BreathMotion.glowAlphaFor` 在 night 下乘 0.6。
- 成本：约 100–150 行（色板 + 令牌解析 + 一个开关 + 中英字符串 + 1 张夜间截图测试）；无资产。
- 空间价值：直接服务旗舰「睡前放松」场景与长时间佩戴舒适度，形成「白天清亮 / 睡前柔光」的空间氛围差异，是评审中少见的场景化舒适度设计；也为后续透视环境下的材质适配打底。
- 验收：新增 `real-stage-night-zh.png` Roborazzi；对比复算夜间文字 ≥4.5:1；真机暗光环境核对云不刺眼、玻璃 rim 仍可辨（待核）。

### U5　READY 待机云跑慢速呼吸预览，让路演开场钩子成立并降低开始门槛（对应 P2-7、P1-1 的可发现性）

- 做法：让 `ui/CloudCanvas.kt` 的 `BreathCloud` 在 `status == READY` 且未开启减少动效时，不再使用固定 `READY_SCALE=0.92`，而是用一个**独立于会话时钟**的无限过渡（`rememberInfiniteTransition`，周期取共振节律约 10.9s：吸 5.5s/呼 5.4s，复用 `BreathMotion.fullness(Phase.INHALE/EXHALE, p, reduceMotion=false)` 的正弦包络）驱动 scale 0.92↔1.02 与光晕（幅度比练习态小，避免与正式练习混淆）；`reduceMotion` 或 `settings.reduceMotion` 时回到静态 0.92。READY 底部提示行可在预览云下方加一行极小的「预览节律 · 共振约 5.5 次/分」（复用已有 `hintReadyModes` 文案即可，不必新增）。注意这是装饰性动画，不写入会话时间、不触发钟声/打卡，与「云形变是引擎帧纯函数」的架构不冲突——正式会话仍走 `frame` 纯函数路径，预览仅 READY 视觉层。
- 成本：约 25–40 行（`BreathCloud` 内加一个 infinite transition 并在 READY 分支取值）；可加一个 Roborazzi READY 中间帧截图或保持现有 READY 截图（静态夹具不受影响，因为测试不驱动无限动画帧）。
- 空间价值：头显启动后第一眼就是「会呼吸的云」，ROADSHOW 0:00–0:20 的开场台词与画面一致；用户在捏合前就能预期节律速度，降低「开始后跟不上」的焦虑；与 U2 的目标环叠加后，READY 画面的注视引导完整。
- 验收：截图测试 READY 仍渲染成功；真机观察待机预览平滑、无性能问题；ROADSHOW 分镜无需改词即可成立。

## 评审方法、证据边界与来源

### 已核实（本机文件/命令直接证据）

- 功能与交互事实：`README.md`（全文，含屏幕清单、关键交互、构建验证、隐私）、`docs/ROADSHOW.md`（三分钟分镜、15 步 Runbook、兜底方案、评分对照、8 问答）、`docs/SPEC.md`（§4–§8 规格与验收清单）、`vibelab.yaml`（清单描述与「spatial-lint strict 0 问题」声明）、`PRIVACY.md`、`ASSET_CREDITS.md`。
- 源码：`app/src/main/kotlin/io/github/boulea7/cloudbreath/` 下 `Main.kt`、`platform/LaunchActivity.kt`、`platform/SpatialApplication.kt`、`state/CloudbreathController.kt`、`core/`（BreathPatterns/BreathTimeline/BreathSession/BreathMotion/SessionProgram/SessionConfig/CloudbreathSettings 等）、`ui/`（BreathStageScreen 1423 行、JournalWindow 706 行、BreathCompanionBar、CloudCanvas、CloudControls、SettingsSubwindow、Overlays、CloudIcons）、`audio/AmbientMixer.kt`、`spatial/`（SpatialHapticFeedback、SpatialAudioCuePlayer）、`tokens/CloudbreathTokens.kt`、`i18n/CloudbreathStrings.kt`；`app/src/main/AndroidManifest.xml`（无 uses-permission、默认窗口 1120×680、OnBackInvoked、singleTask）。
- 测试与物料：`app/build/test-results/testDebugUnitTest/TEST-*.xml` 14 个文件解析合计 125 tests / 0 failures / 0 errors / 0 skipped；`app/src/test/kotlin/.../screenshot/StoreScreenScreenshotTest.kt` 与 `StoreScreenFixtures.kt`（11 张截图的状态夹具与尺寸 qualifier）；逐张查看 `store/screens/real-stage-ready-zh.png`、`real-stage-inhale-zh.png`、`real-stage-paused-zh.png`、`real-stage-program-zh.png`、`real-stage-ready-en.png`、`real-completion-zh.png`、`real-settings-top-zh.png`、`real-settings-soundscape-zh.png`、`real-journal-calendar-zh.png`、`real-journal-companion-zh.png`、`real-journal-empty-zh.png`，并对主窗配置底部与伴侣条做像素裁剪/比例核对（伴侣条填充 0.70 与夹具 `INHALE_ELAPSED_MS=2800/4000` 一致）。
- 工具复跑：`node ../pico-space-pro-kit/tools/spatial-lint/cli.mjs --strict app/src/main/kotlin app/src/main/AndroidManifest.xml app/build.gradle.kts`（2026-12-04，0 error / 2 warning SP-ERG-002，strict 退出码 1）；spatial-lint 规则目录 `../pico-space-pro-kit/tools/spatial-lint/README.md`（CE-001–CE-016、SP-ERG-001/002/003 等）。
- 对比数值：用纯 Python 按 WCAG 相对亮度公式对 `CloudbreathTokens.kt` 色值计算（如白 on `#FCFAF5`≈1.04:1、`TextMuted #6B6354` on `#FDFBF7`≈5.74:1、白 on `#4A63E8`≈4.95:1、日历最深档 `#23201A` on `#92A1EE`≈6.62:1）；玻璃半透明色在真实材质上的有效对比待真机/取色复核。

### 待核（必须真机或外部环境才能定论，本评审未执行）

- PICO Space Pro / PICO OS 6 真机上的注视悬停与捏合成功率、`spatialHoverEffect` 视觉、射线拖拽滚动、手柄 B/Y 返回分发、手部追踪触觉路由、Augment/Subwindow/双 WindowContainer 的实际几何与焦点、TalkBack 读屏、30 分钟 soak 与真机截图（`docs/screenshots/` 尚不存在）。
- 评审期间 cloudbreath-xr 工作树的未提交淡入/间距修复与新增 `SoakSimulationTest.kt` 的最终效果（13:28 重渲染帧中锁定提示仍偏淡；未由我重跑 Gradle 测试与 lint）；spatial-lint 告警是否源于同级 kit 工具版本更新。
- 公开网页侧（PICO 官方 Spatial SDK 6.3.4 文档、Vibe Lab 规则页）本次未额外联网取证；本报告所有功能/按键/尺寸结论均来自本机仓库文件与本地命令输出。

### 评分复核建议

- 若 P1-1/P1-2 的首屏折叠在作者提交的 WIP 修复 + 重渲染中确认解决、P1-5 的伴侣条控制落地，交互维度可上调约 0.5–1.0 分；若真机彩排证实注视/捏合与双窗链路稳定且补齐真机截图/soak 证据，总分可进入 13.5–14.5 区间。
- 反之，若现场演示仍按 ROADSHOW 旧脚本在首屏找「雨」段失败、或真机注视云团命中率低且无手柄兜底彩排，P1-1/P1-3/P1-6 会直接影响路演得分，建议在比赛锁定 commit（`docs/SPEC.md:256` 记载 2026-12-19 前）前优先关闭。

*本报告仅为交互评审，不构成对应用发行主体、隐私政策或商店合规的结论；涉及发行主体/联系邮箱/隐私政策网址等用户才掌握的信息，应以 `PRIVACY.md` 与商店后台为准，需要时使用占位符 {{发行主体}}、{{联系邮箱}}、{{隐私政策网址}}。*
