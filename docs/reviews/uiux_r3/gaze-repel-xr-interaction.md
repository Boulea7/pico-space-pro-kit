# 眼神退退退（Gaze Repel）空间交互评审（uiux_r3）

- 评审日期：2026-12-04
- 评审对象：`/Users/ln/Developer/Personal/gaze-repel-xr`（Kotlin + PICO Spatial SDK BOM 6.3.4 Spatial Compose，v0.1.0；包名 `io.github.boulea7.gazerepel`）
- 评审视角：任务指定的空间交互八项——凝视蓄力约 0.6 秒手感、捏合释放、手柄射线+扳机兜底、键盘兜底、命中区尺寸、反馈（视觉/音频/立体声像）、疲劳与安全（眩晕）、多窗口用法（排行榜与成就是否另开窗口）。评分口径对齐看板仓库 `docs/CONTESTS_AND_AWARDS.md:43` 的官方「交互体验 15 分」：是否为真正的空间应用（多窗口、眼手/空间自然交互），反馈清晰且不打扰。
- 评审方式：只读被评审仓库的 README、`docs/SPEC.md`、`docs/ROADSHOW.md`、`docs/SOAK_CHECKLIST.md`、全部关键交互源码与 `store/screens/real-*.png` 截图（含像素级裁剪核验）；未修改被评审仓库任何文件，未运行 adb，未推送，未调用外部服务。
- 证据时效：行号对应当前工作区。评审时该仓库有另一并行任务的未提交加固（`state/GameApp.kt` 分享 Bitmap recycle、`ui/game/StageFx.kt` 冲击波上限、新增 `docs/SOAK_CHECKLIST.md` 与 `SoakSimulationTest.kt`、README 测试数 132→138），均不改变本报告引用的交互路由；`git remote -v` 显示 `origin https://github.com/Boulea7/gaze-repel-xr.git`（评审期间由仓库所有者/并行流程配置）。
- 截图性质：`store/screens/real-*.png` 是 Roborazzi/Robolectric 在 JVM 上渲染的**真实生产 Composable** 帧（`app/src/test/kotlin/.../screenshot/StoreScreenScreenshotTest.kt:38-62`），不是 PICO Space Pro 真机截图；仓库自身在 `README.md:35,139`、`docs/SPEC.md:249-265`、`docs/ROADSHOW.md:103-104` 如实声明真机链路未验收。凡运行时手感结论均标【待核】。

## 一、总体评分：11.5 / 15

| 评分维度（对应任务重点） | 满分 | 得分 | 主要依据 |
| --- | --- | --- | --- |
| 凝视蓄力手感与核心释放循环 | 4.0 | 3.1 | 120ms 防抖 + 600ms 线性满蓄 + 180ms 衰减为纯 Kotlin 常量且有单测（`core/GameRules.kt:13-19,122-129`；`core/GameEngine.kt:302-341`）；环/文字/胶囊百分比/铃/轻触觉五通道同步（`ui/game/BlobArt.kt:241-269`；`spatial/GameFeedback.kt:55-58`）。扣分：端到端眼动链路无真机证据（I01）、教练气泡遮挡目标环（I02）、环外缘略超命中盒（I06）、填充无缓动与文档不符（I16） |
| 三输入等价与命中区/兜底 | 3.5 | 2.5 | 眼动/射线共用 `BlobHitLayer` hover→click 管线，键盘经 Activity 边界同路由引擎（`ui/game/BlobHitLayer.kt:80-95`；`platform/LaunchActivity.kt:49-61`；`state/GameApp.kt:392-446`）；所有控件 ≥60dp 令牌（`tokens/GazeTokens.kt:39`）。扣分：命中盒堆叠顺序与绘制顺序不一致（I05）、键盘准星无独立标记（I09）、Enter 语义与 SPEC 措辞冲突（I10）、触觉硬编码右手（I08） |
| 反馈质量（视觉/音频/声像/触觉） | 3.0 | 2.5 | 9 个 CC0 SoundPool  cue 与事件一一对应（`audio/GameAudioPlayer.kt:109-119`；`app/src/main/assets/audio/game/` 9 文件实测存在）；等功率声像定律正确且有锚点/夹紧单测（`audio/StereoPan.kt:39-49`；`ui/game/GameScreen.kt:520-526,549-577`）；悬停零震动红线落地（`spatial/SpatialHapticFeedback.kt:16-22`；`Main.kt:34-36,52-54`）；粒子/冲击波有上限（`ui/game/StageFx.kt:202-217`）。扣分：减弱动态未覆盖粒子等主反馈（I07）、Toast 与 HUD 潜在重叠（I13）、Hall 重复音频实例（I14） |
| 疲劳安全与舒适/无障碍 | 2.5 | 1.7 | 全部玩法在固定 Planar 窗口内的 2D 伪纵深 Canvas，无相机移动/位移/快速全屏闪烁（冲击波 680ms 扩散且 alpha 衰减，`ui/game/StageFx.kt:90-97`；`ui/game/GameCanvas.kt:193-210`）；单局 60/75/90s、随时暂停、三档字号/降透明/减弱动态/音效触觉开关并读系统动画缩放初值（`data/SettingsStore.kt:74-90`）。扣分：减弱动态实现不完整（I07）、无连局休息提示（I15）、大字号无截图回归（I12）、教练遮挡教学目标（I02） |
| 多窗口空间用法 | 2.0 | 1.7 | 排行榜+成就墙是**独立 OS 级第二 Planar 窗口** `GazeRepelHall`（`Main.kt:42-58`，960×720dp、Automatic resize、Dynamic worldScale、材质背景），运行时经 `LocalSpatialNavigator.openWindowContainer` 打开并传 tab/difficulty Bundle（`ui/hall/HallNavigation.kt:22-41`）；同进程 `GameApp` Compose 状态实时同步（`state/GameApp.kt:60-113,252-275`）；3×4 成就网格 12 卡一屏全见有截图实证（`store/screens/real-hall-achievements-zh.png`）；局内开 Hall 先暂停（`ui/game/GameScreen.kt:80-89`）。扣分：Hall 焦点下返回投递待真机（I11）、HOME Augment 重叠风险（I04）、Hall 纯查看无开局联动（见升级 U5） |
| **合计** | **15** | **11.5** | 代码与 JVM 渲染证据显示交互架构完整、反馈密度高、输入兜底真实可路由；主要差距是招牌眼动链路与双窗口返回**均未经过 PICO Space Pro 真机闭环**，以及 4 处可在提交前低成本修掉的首屏/可达性缺陷（I02/I03/I04/I07）。完成问题清单 P1 项 + 真机矩阵后，预计可达 13–14/15 |

**一句话结论**：这是一个把「注视 0.6 秒蓄力→捏合弹飞」核心循环在代码、数值测试、截图和文档四个层面都做实了的空间小游戏，三输入路径汇入同一引擎、立体声像与零 hover 震动是超出同类参赛作的细节；但评审只能确认「代码正确」与「JVM 渲染正确」，不能确认头显上的凝视手感与窗口行为，且首局教练遮目标、结算成就不可达、主菜单底部胶囊重叠风险三处是玩家第一眼就会遇到的交互瑕疵。

## 二、任务指定检查项逐项核查（现状与证据）

1. **凝视蓄力约 0.6 秒手感**：时序常量为锁定去抖 120ms、满蓄 600ms、离开衰减 180ms（`app/src/main/kotlin/io/github/boulea7/gazerepel/core/GameRules.kt:13-19`）；蓄力按帧 dt 线性积分、dt 钳制 ≤50ms（同文件 `:122-129`；`ui/game/GameScreen.kt:148-156`）。注意玩家从视线落入命中盒到环满的**总时长约 720ms**（120ms 防抖后才开始充环，`core/GameEngine.kt:308-338`），README 首句「注视团子约 0.6 秒填满」（`README.md:3`）指环本身时长，`docs/ROADSHOW.md:14,43` 的「锁定 120ms 后约 600ms 填满」表述精确。满蓄瞬间有环变赤陶强调色+辉光（`ui/game/BlobArt.kt:253-258`）、8 粒同色迸发（`ui/game/GameScreen.kt:535-547`）、轻铃（gain 0.45，`audio/GameAudioPlayer.kt:111`）与 12ms/level25 轻触觉（`spatial/SpatialHapticFeedback.kt:37-39`）。手感参数有 `GameEngineTest`/`GameRulesTest` 钉测，但**真机上眼动采样率、防抖体感与环跟随延迟无证据【待核】**。
2. **捏合释放**：命中盒 `clickable(role=Role.Button)` 的 onClick 直接以该 blob id 调 `engine.repel(blob.id)`（`ui/game/BlobHitLayer.kt:86-90`；`ui/game/GameScreen.kt:240`），绕过无目标歧义；未满蓄也可释放，得分随 charge 线性（`core/GameRules.kt:84-91`）。释放后 450ms EaseOut 弹射+旋转 320°+三残影+14/22 粒子+`+分数`浮字（`ui/game/GameCanvas.kt:231-277`；`ui/game/StageFx.kt:145-180`），boing 带按 id 的 ±6% 音高变化与位置声像（`spatial/GameFeedback.kt:40-52`），18ms/level45 触觉（`spatial/SpatialHapticFeedback.kt:32-34`）。
3. **手柄射线+扳机兜底**：射线与眼动共用 `spatialHoverEffect()`+`hoverable`+同一 `MutableInteractionSource` 管线（`ui/game/BlobHitLayer.kt:84-88`；API 依据 `/Users/ln/Developer/Personal/wordspace-xr/docs/dev/SPATIAL_API_NOTES.md:797-841`，该笔记为 `docs/SPEC.md:6` 指定的已编译验证参考）；PICO 设计 Button 自身接空间 hover/click（`ui/game/Hud.kt:178-209` 等）。`vibelab.yaml` 的 `build.features` 只声明 `controller_support`，`eye_tracking`/`hand_tracking` 明确留待真机验证后勾选（`vibelab.yaml:69-75`），口径诚实。
4. **键盘兜底**：`LaunchActivity.dispatchKeyEvent` 与 GameScreen `onKeyEvent` 双路径汇入 `GameApp.handleGameKeyCode`（`platform/LaunchActivity.kt:49-61`；`state/GameApp.kt:392-446`）：Tab/方向键循环虚拟目标、Space/Enter 击退、E/F 大招（空场且满能给 toast）、Esc 走返回层级。该路由被 `SoakSimulationTest` 等 JVM 脚本驱动（`docs/SOAK_CHECKLIST.md:14-30`），但 ROADSHOW 所称 `adb shell input keyevent` 真机验证属于所有者协议（`docs/SOAK_CHECKLIST.md:62-80`），仓库内无 adb 脚本。
5. **命中区尺寸**：统一令牌 `HitMin=60.dp`（`tokens/GazeTokens.kt:39`），所有 PICO Button 经 `Modifier.gazeHitTarget()`（`tokens/GazeTokens.kt:237` 即 `sizeIn(minWidth=60.dp,minHeight=60.dp)`）；团子命中盒 = 视觉直径 +16dp 且不小于 60dp（`ui/game/BlobHitLayer.kt:60-63`）。按 1120×680dp 主窗口（`AndroidManifest.xml:54-58`）与 `StageGeometry` 公式估算，远景团子视觉直径约 34dp、命中盒钳到 60dp（外扩充分）；近景普通团子视觉直径约 98dp、命中盒约 114dp。
6. **反馈与立体声像**：视觉反馈层级完整（目标环、HUD 目标行+百分比在底部 Augment 胶囊 `ui/GazeMainRoot.kt:233-252`、连击弹跳 `ui/game/Hud.kt:254-284`、里程碑横幅 `ui/game/Hud.kt:337-375`、精神条数值+图标+色 `ui/game/Hud.kt:135-153`）；声像用等功率定律 left=cosθ/right=sinθ、θ=xNorm·π/2，中心 0.707/0.707（`audio/StereoPan.kt:39-49`），x 分数取自与 Canvas/命中盒同源的 `StageGeometry.center`（`ui/game/GameScreen.kt:520-526`），SoundPool 左右音量分别乘 pan 系数且主音量/开关在调用前门控（`audio/GameAudioPlayer.kt:69-73`；`spatial/GameFeedback.kt:42-51`）。
7. **疲劳与安全**：无移动/传送/相机运动；团子运动是窗口内 2D 缓动（行程基准 15s，`core/GameRules.kt:72`）与低幅摇摆（`ui/game/StageFx.kt:35-42`）；无 ≥3Hz 全屏闪烁（倒计时 1Hz 缩放、呼吸约 0.9Hz 周期 1100ms）；可随时暂停/退出；设置含减弱动态并读取系统动画缩放（`data/SettingsStore.kt:74-90`）。主要残留风险是持续凝视小目标的眼疲劳与减弱动态覆盖不全（I07/I15）。
8. **多窗口用法**：排行榜与成就墙确为独立第二窗口而非主窗内 Tab 弹窗（见评分表与 U5）；设置是主窗内右侧 `Subwindow`（`ui/GazeMainRoot.kt:109-121`；宽 360dp，`tokens/GazeTokens.kt:46`）；底部状态是空间 `Augment`（`ui/GazeMainRoot.kt:136-163`）。

## 三、问题清单（18 条，按严重度排序）

> 严重度：高=影响招牌体验成立或提交可信度；中=提交前应修；低=打磨/文档一致性。【已核实】=代码或截图可直接核对；【待核】=需 PICO Space Pro 真机/运行时确认。

### 高（P1）

**I01【待核·最大不确定性】眼动+裸手捏合端到端链路与全部运行时手感尚无真机证据。**
证据：`README.md:137`、`docs/SPEC.md:249-253,265`（§15.3/§15.4 真机复选框未勾选，明确「GameEngineStabilityTest 仅是 JVM 侧对应物，不能替代头显验收」）、`docs/ROADSHOW.md:103-104`（Q1 诚实回答眼动链路验收排在所有者待办）。本评审确认了引擎时序、hover 接线与截图渲染，但眼动校准、反光、PICO 空间 hover 到 Compose `MutableInteractionSource` 的事件映射、捏合 click 命中率、90Hz 下环跟随、触觉/音频在真机的表现均无证据。影响：任务核心「凝视蓄力手感」目前只有代码正确性，没有手感结论；路演主路径已正确改为手柄（`docs/ROADSHOW.md:34,74`）。建议：提交前按 `docs/SOAK_CHECKLIST.md` 第二节协议完成眼动矩阵并回填；若时间不足，路演坚持手柄主路径、眼动仅作亮点。

**I02【已核实】首局凝视教练气泡遮挡正在蓄力的目标团子与蓄力环。**
证据：教练气泡槽位为 `Alignment.BottomCenter` + `padding(bottom=196.dp, start=24, end=24)`（`ui/game/GameScreen.kt:272-289`），截图宿主镜像同一槽位（`app/src/test/kotlin/.../screenshot/CoachOverlayScreenshotTest.kt:88-113`）。对 `store/screens/real-coach-LOCK_HINT-zh.png`（2240×1360）做像素核验：深紫环弧仅在 y≈968–1038px 露出，卡片实体覆盖了目标团子身体与环中段（裁剪图 `/tmp/coach_overlap.png` 核验，环与日历配饰被卡片切断）。LOCK_HINT 恰在首个 `TargetLocked`（120ms 防抖后）出现，持续到 `ChargeFull` 事件才切 CHARGE_HINT（`core/CoachGuide.kt`；事件接线 `ui/game/GameScreen.kt:529-531,612`），即玩家注视充环的约 0.6s 内主环被遮；CHARGE_HINT 同槽位。底部胶囊百分比（`ui/GazeMainRoot.kt:247-252`）与环底弧可部分补偿。建议：教练气泡改为顶部横幅（里程碑横幅槽位 top=108dp 附近已有先例 `ui/game/GameScreen.kt:442-446`），或按目标位置动态避让/把气泡做成不透明小条并缩短到单行；至少在 LOCK/CHARGE 态把气泡上移到 y<600px 区域。

**I03【已核实】结算卡「新解锁成就」卡片首屏被裁剪，凝视/捏合用户无可靠滚动手段。**
证据：结算卡中段是 `verticalScroll`（`ui/game/SettlementCard.kt:105-115`），代码注释自承「gaze + pinch users have no reliable drag gesture」（同文件 `:61-63`）；成就区仅在 `recorded.newAchievements.isNotEmpty()` 时渲染标题+卡片（`:324-375`），底部渐隐只在 `canScrollForward` 时出现（`:380-393`）。截图夹具经真实 `GameRepository.recordSettlement` 产生约 5 个新成就（`app/src/test/kotlin/.../screenshot/StoreScreenFixtures.kt:182-213`：14 击退/10 连击/10 满蓄/精神 88 时间到，触发初次击退、连击 5/10、满蓄 10、精神状态良好称号等），但 `store/screens/real-settlement-zh.png` 与合成后的 `store/detail-1.jpg` 中「新解锁成就」标题下方无一张卡片可见（裁剪核验：标题位于原图 y≈900–950，固定按钮区分隔线在 y≈1030，卡片最小高度约 140px）。生产调用还无条件传入挑战码条（`ui/game/GameScreen.kt:338`；`SettlementCard.kt:210-272`），而截图宿主未传（`StoreScreenScreenshotTest.kt:254-265`），真机/实机界面内容更高、成就可见区更小。结算时新成就只有 jingle（`ui/game/GameScreen.kt:178-181`），含成就名的 toast 仅在保存分享成功后出现（`:348-354`）。建议：见升级 U2（凝视可翻页的成就区）；临时低成本修法是把成就区改为固定最多 2 条+「在排行榜窗口查看全部」按钮（Hall 成就墙已有全部 12 卡）。

**I04【已核实布局风险·待核真机】主菜单底部 Augment 胶囊与「三步上手」提示区重叠，HOME 内容未预留底部空间。**
证据：HOME 内容 Column 为 `fillMaxSize().padding(24dp).glass().padding(horizontal=24,vertical=16).verticalScroll`，无底部避让（`ui/home/HomeScreen.kt:132-148`），末元素绿色兜底提示 `maxLines=1` 贴在内容区底边（`:300-306`；`store/screens/real-home-zh.png` 实测绿字位于原图 y≈1271/1360）。底部 `Augment(anchor=Bottom, alignment=TopCenter, offset=DpOffset3D(0,-24,24))` 内的语言/设置按钮经 `gazeHitTarget()` 至少 60dp 高（`ui/GazeMainRoot.kt:136-163,205-218,299-310`；`tokens/GazeTokens.kt:39,237`），胶囊整体高约 76dp+。对局内为同一胶囊+大招按钮预留了 bottom=96dp（`ui/game/GameScreen.kt:449-454`），HOME 没有任何对应预留；截图测试作者明确记录把胶囊合成进 HOME 帧会「stacked it on the How-to cards and let the ~80% GlassPill fill ghost their icons」，因此 home 截图刻意不渲染 Augment（`StoreScreenScreenshotTest.kt:183-201`）。Augment 在真机的锚点/偏移实际占位需走查（API 笔记 `SPATIAL_API_NOTES.md:505-532` 给了同参数模板但无遮挡结论）。若重叠，被压的是纯提示文案与三枚非交互 chip，不挡主按钮，但首屏「三步上手」是新用户关键引导。建议：见升级 U3。

### 中（P2）

**I05【已核实】重叠团子的命中盒堆叠顺序与 Canvas 绘制顺序相反，拥挤波次可能选错目标。**
Canvas 把团子按 `depth` 升序绘制（远的先画、近的在上，`ui/game/GameCanvas.kt:113`）；命中层却按 `engine.activeBlobs()`（实体 id/出生顺序）遍历逐个 `Box` 叠放（`ui/game/BlobHitLayer.kt:56-57`），Compose Box 后加入的子节点优先参与命中。波次重叠是刻意调优的「满屏」时刻（三档满屏阈值 8/10/12，`core/WaveDirector.kt` 与 `WaveOverlapTest` 钉测），截图 `real-game-playing-zh.png` 中央两只、右侧两只明显重叠（放大裁剪复核）。重叠区内凝视/射线可能命中视觉在后方但 id 更大（更晚出生、通常更远更小）的团子。PICO 空间命中管线是否复用 Compose 子节点顺序【待核】。建议：命中层按 `depth` 降序遍历（近的后添加=优先命中），与 Canvas 排序对齐；或对重叠命中盒做面积加权。

**I06【已核实】近景大团子的蓄力环外缘超出命中盒，凝视环弧外缘可能丢锁。**
按 `StageGeometry`（`ui/game/StageFx.kt:19-52`）与命中盒公式（`ui/game/BlobHitLayer.kt:60-63`）在 680dp 短边下估算：近景普通团子视觉半径 ≈49dp，命中盒半宽 = 视觉直径/2+8dp ≈ 57dp；蓄力环半径 `ringR=radius*1.32`、描边 `stroke=radius*0.13`（`ui/game/BlobArt.kt:248-249`），环外沿 ≈ 68dp（满蓄辉光盘到 ≈73dp）。快速小只近景同样环外沿 ≈56dp > 命中半宽 ≈48dp。玩家自然会盯住正在闭合的环弧，视线落到环外侧约 10dp 带时 hover 离开 → 引擎 180ms 衰减（`core/GameRules.kt:19,126-128`）。远景团子命中盒钳到 60dp（半宽 30dp）可覆盖环外沿 ≈24dp，无此问题。建议：命中盒扩张改为覆盖环外沿（如 `hitSize = max(HitMin, visualDiameter + 2*(ringOuter - visualRadius))`），或把环半径系数收到 1.18。

**I07【已核实】「减弱动态效果」开关只关了部分动效，与设置文案承诺不一致。**
设置描述写明「关闭呼吸光、流光与拖尾粒子」（`i18n/GazeCopy.kt:310-311` 中文、`:469-470` 英文；开关接线 `ui/settings/SettingsPanel.kt:157-166`）。`reducedMotion` 实际只门控：大招按钮呼吸（`ui/game/Hud.kt:407,444`）、满蓄辉光（`ui/game/BlobArt.kt:256`）、击退残影（`ui/game/GameCanvas.kt:252`）、漏接弹跳（`ui/game/GameCanvas.kt:287`）。而每次击退 14（完美 22）个爆裂粒子与 `+分数` 浮字仍无条件生成并绘制（`ui/game/GameScreen.kt:557-559` 调 `fx.burst/scoreFloat` 未传动效档；`ui/game/StageFx.kt:145-180`；`ui/game/GameCanvas.kt:151-190`），里程碑横幅滑入滑出（`ui/game/Hud.kt:339-345`）、连击 pill 1.4→1 弹跳（`:255-259`）、倒计时 1.5→1 缩放（`:289-292`）、蓄力挤压 `1+charge*0.05`（`ui/game/GameCanvas.kt:119`）均不受开关影响。对晕动/光敏敏感用户，这是安全承诺与实现的差距；SPEC §9（`docs/SPEC.md:155`）也要求关闭非必要动画/粒子。建议：把 `reducedMotion` 传入事件处理，粒子数量降为 0 或仅保留单次缩放反馈，横幅/连击/倒计时改用纯淡入。

**I08【已核实·真机待核】全部触觉脉冲硬编码右手控制器，裸手与左手路径反馈通道不完整。**
`SpatialHapticFeedback` 的 8 个事件方法默认/固定 `HandController.Right`（`spatial/SpatialHapticFeedback.kt:32-67,73`），`GameFeedback` 所有调用均不传手（`spatial/GameFeedback.kt:41,56,62,75,87` 等）。路演主路径用右手手柄时正确；但作品头号卖点是眼动+裸手捏合（`README.md:3`、`docs/ROADSHOW.md:14`），裸手模式下 `LocalHandControllerHaptic` 是否仍向（可能未握持的）右手控制器发脉冲、左手持柄用户的脉冲去向，仓库无真机验证（`docs/SPEC.md:227` 手柄项未勾选）。设置只有触觉总开关，无惯用手选项。建议：见升级 U-触觉路由（本报告第四节 U5 之外可优先做的 S 级修复：给 `pulse` 增加从当前交互来源解析手别的入口，键盘路径传 `HandController.Unknown`）。

**I09【已核实】键盘虚拟准星没有专属视觉标记，Tab/方向键循环后 120ms 内目标无任何高亮。**
`cycleHoverTarget` 只写引擎 `hoveredTargetId`（`core/GameEngine.kt:127-141`）；`BlobHitLayer` 的 hover 态来自 Compose `interactionSource.collectIsHoveredAsState`（`ui/game/BlobHitLayer.kt:67-76`），与键盘目标不同槽驱动视觉。键盘选中后须等 120ms 防抖进入 `TARGETED` 才画蓄力环（`core/GameEngine.kt:312-320`；`ui/game/GameCanvas.kt:133-141`），此前命中盒无 `spatialHoverEffect` 之外的任何标记（而 `spatialHoverEffect` 由空间指针管线驱动，键盘不触发）；底部胶囊目标行也只在 `lockedType != null` 后显示（`ui/GazeMainRoot.kt:233-252`；`ui/game/GameScreen.kt:471-485`）。快速连按 Tab 时防抖反复重置，可能出现「按了键但画面无反应」的窗口。SPEC §6（`docs/SPEC.md:91`）承诺的「虚拟准星 `keyboardTargetId`」在渲染层没有对应准星。建议：见升级 U1。

**I10【已核实】SPEC 所称大招「按钮聚焦后 Enter」与实际键位路由冲突。**
`docs/SPEC.md:57` 步骤 10 写大招激活三等价含「键盘 `E`/`F`（或按钮聚焦后 Enter）」；实际 `LaunchActivity.dispatchKeyEvent` 在 ACTION_DOWN 阶段对 PLAYING 态的 ENTER/SPACE 一律调 `engine.repel()` 并返回 true 消费（`platform/LaunchActivity.kt:56`；`state/GameApp.kt:418-426`），TAB 也被消费用于循环目标（`state/GameApp.kt:399-406`），事件不到 Compose 焦点系统，局内按钮无法靠 Tab 聚焦后用 Enter 激活。README:15 与 `docs/ROADSHOW.md:77-80` 的键位表（Space/Enter 击退、E/F 大招）与实现一致。影响小（E 键等价路径完整），但文档承诺了不存在的焦点路径。建议：修正 SPEC 措辞，或在 `handleGameKeyCode` 中让 ENTER 在有 Compose 焦点按钮时放行给焦点（需配合焦点状态查询，成本略高）。

**I11【待核】Hall 独立窗口聚焦时，手柄 Y/B 与系统返回是否派发到主 Activity 注册的 OnBackInvokedCallback 未验证。**
Hall 的返回处理是 Hall 组合注册 `app.hallBackHandler`（`ui/hall/HallScreen.kt:86-98`），由 `LaunchActivity` 的 `OnBackInvokedCallback` 经 `GameApp.handleBackNavigation` 优先调用（`platform/LaunchActivity.kt:24-36`；`state/GameApp.kt:373-383`）；Esc 走同一层级（`platform/LaunchActivity.kt:51-55`）。但 `GazeRepelHall` 是 SDK `WindowContainer` 声明的独立空间窗口（`Main.kt:42-58`），当 Hall 为焦点窗口时返回事件的派发目标在真机上是否仍经过该 Activity callback，仓库无证据（`docs/SPEC.md:225` 第二窗口走查项未勾选）。若不派发，Hall 内仍有自绘「关闭窗口」按钮（`ui/hall/HallScreen.kt:170-174`；`ui/hall/HallNavigation.kt:44-49`）与系统窗口 chrome 关闭。建议：真机走查 Hall 聚焦下 Y/B、系统返回、Esc 三条；必要时在 Hall 内容内补 `onKeyEvent`/独立返回注册。

**I12【已核实】三档字号只有 1.0× 截图证据，HUD 单行 Row 与底部胶囊文本在特大字号/英文下的溢出未做渲染回归。**
所有商店/教练截图宿主都硬编码 `fontMultiplier = 1f`（`StoreScreenScreenshotTest.kt:212,230,258`；`CoachOverlayScreenshotTest.kt:106`），而字号档为 1.0/1.16/1.32（`core/FontScale`；设置 UI `ui/settings/SettingsPanel.kt:129-144`）。HUD 顶栏是不换行 `Row`：时间/分数/连击/精神（含 72dp 条）/能量（含 72dp 条）/两个 60dp 图标按钮，仅靠一个 `weight(1f)` 弹簧吸收余量（`ui/game/Hud.kt:85-210`）；底部胶囊的目标行与大招文案 `Text` 未设 `maxLines`（`ui/GazeMainRoot.kt:241-286`），英文帧实测文案为 "Target: Monday Meeting Blob 68% | Ultimate ready · tap or press E"（`store/screens/real-game-playing-en.png`），在 1.32× 下胶囊可能超出 Augment 宽度或被裁剪。HOME 多处 `maxLines=1 + Ellipsis`（`ui/home/HomeScreen.kt:300-306,383-386,489-494`）在大字号会截断（同系列 onboarding 评审已记录同类问题）。建议：补 1.32× 与 en 的 Roborazzi 帧（测试基建现成，只需传 FontScale/ locale），HUD 在窄余量时隐藏分数 pill 的标签行或允许胶囊换行。

**I13【已核实】全局 Toast 固定在主窗口顶部 18dp，与 HUD 顶栏区域重叠。**
`GazeToastHost` 以 `Modifier.padding(top=18.dp)` 挂在根 Box 顶部居中（`ui/GazeMainRoot.kt:92`；宿主实现 `ui/components/GazeComponents.kt:256-296`），Toast 自动消失 2600ms（`tokens/GazeTokens.kt:193`）。对局中会触发的 toast 包括「大招能量不足 N%」（`ui/game/GameScreen.kt:248`）、「没有可清场目标」（`:251`；`state/GameApp.kt:436`）、分享结果（`:350-361`）；Toast 卡宽随文案（如「已保存到相册 Pictures/GazeRepel」）约 300dp+，垂直占据顶部约 18–64dp，与 HUD 顶栏（上下 padding 14dp、pill 高约 44dp，`ui/game/Hud.kt:86-88`）同带，居中时会压住 HUD 中间弹簧区并可能贴近连击/精神 pill。Toast 有玻璃底且短暂，不致命，但属于反馈层叠。建议：Toast 锚到顶部 108dp 以下（里程碑横幅槽位之下）或底部胶囊上方。

**I14【已核实】主窗口与 Hall 各自创建 SoundPool 并重复加载全部 9 个音效。**
`GazeMainRoot` 与 `HallScreen` 分别调用 `rememberGameAudioPlayer()`（`ui/GazeMainRoot.kt:60`；`ui/hall/HallScreen.kt:75`），每个 `GameAudioPlayer` init 都遍历 9 个 Cue `openFd + SoundPool.load` 并持有 9 个 `AssetFileDescriptor`（`audio/GameAudioPlayer.kt:25-49`），两个 SoundPool 各 `maxStreams=12`。Hall 打开期间主窗口组合不销毁，故同一份 CC0 音频被加载两份（whoosh wav 单文件 925KB，`app/src/main/assets/audio/game/`）。行为正确（设置门控读同一 `GameApp.settings`），但与进程级单例的架构口径（`state/GameApp.kt:36-48`）不一致，也多占原生音频资源。建议：把 `GameAudioPlayer` 提升为 `GameApp` 持有的进程级单例（applicationContext），两个窗口共用，`DisposableEffect` 释放改为进程退出。

**I15【已核实】缺少连续游玩的疲劳/休息引导。**
SPEC 场景假设「一次玩 1–3 局」（`docs/SPEC.md:15`），单局 ≤90s 本身友好，但代码中没有会话内连局计数、休息提示或时长提醒（全仓 grep `休息/rest/break` 仅命中 restart 相关命名）。眼动蓄力要求持续注视与频繁目标切换，长时间连玩的眼疲劳风险只能靠用户自觉；设置与结算均无舒适提示。建议：低成本在 `GameApp` 记进程内连局数，第 3 局结算卡加一条「已连玩 3 局，建议摘设备休息 20 秒」温和提示（复用 `showToast` 或结算卡可选条），不做强制拦截。

**I16【已核实·文档一致性】蓄力填充为纯线性，与 SPEC「线性 + 轻微缓动」描述不符。**
`GameRules.advanceCharge` 填充分支为 `charge + dt/CHARGE_FULL_MS` 线性积分（`core/GameRules.kt:122-125`），蓄力环 sweep 角直接用 charge（`ui/game/BlobArt.kt:262`），无 easing；SPEC §4.3 步骤 6（`docs/SPEC.md:53`）写「线性 + 轻微缓动」。线性进度环对可读性其实更好，建议改文档为「线性填充」；若要手感更「吸满」，可对环弧用 `EaseOut` 映射但保持引擎 charge 线性（计分依赖 charge 数值，不应改引擎）。

**I17【已核实·文案】英文大招按钮 "REPEL!" 与核心击退动作同名，存在语义碰撞。**
英文实帧 `store/screens/real-game-playing-en.png` 中满能大招按钮文案为 "REPEL!"（中文为三叠字「退！退！退！」，`ui/game/Hud.kt:420-425` 取 `copy.ultimateButton`）；而核心击退在英文文案中同样是 repel 语义（目标状态描述、`GameFeedback.repel`、ROADSHOW 英文化口播）。新英文用户可能把底部大招按钮误认为普通击退。底部胶囊有 "Ultimate ready · tap or press E" 补充（`ui/GazeMainRoot.kt:273-278`），但按钮本身建议改为 "CLEAR!" / "REPEL ALL!" / "ULTIMATE!"。此条与同目录 `gaze-repel-xr-onboarding.md` 的文案评审互补，不重复其图标/码文案结论。

**I18【已核实·物料保真】结算商店帧漏传生产必有的挑战码条，且 detail-1 呈现空成就区。**
生产 `GameScreen` 渲染 `SettlementCard` 时始终传 `challengeCode = ChallengeCode.codeFor(recorded.result)`（`ui/game/GameScreen.kt:338`；`core/ChallengeCode.kt`），但截图宿主 `SettlementCaptureHost` 未传该参数（`StoreScreenScreenshotTest.kt:254-265`），导致 `store/screens/real-settlement-zh.png` 与 `store/detail-1.jpg` 缺少结算卡上的挑战码条这一核心离线闭环元素；同时如 I03 所述成就卡不可见，detail-1（商店五张详情图之首，`tools/make_poster.py:647-649`）展示的结算卡「新解锁成就」下为空白带。物料是真实 Composable 渲染但参数与生产树不一致，建议修测试宿主传入 challengeCode 并让夹具成就区在帧内可见（或滚动到成就位置截图），再重跑 `:app:recordStoreScreens` 与 `make_poster.py`。

### 已做得好、应保持的交互基线（核验通过）

- 悬停零震动红线有代码与 CompositionLocal 双保险（`spatial/SpatialHapticFeedback.kt:16-22`；`Main.kt:34-36,52-54`），所有触觉只在刻意提交事件触发，且设置开关门控（`spatial/GameFeedback.kt:22-25`）。
- 不依赖单一颜色：锁定有环+类型名+百分比+颜色点，精神/能量有数值+图标+条（`ui/game/Hud.kt:93-174`；`ui/GazeMainRoot.kt:233-252`）；团子五官不用黑/深灰实色（`ui/game/BlobArt.kt` 色板与 `docs/SPEC.md:152` 一致）。
- 平台调用全部 try/catch 防御、非头显环境降级为静音/无触觉不崩溃（`audio/GameAudioPlayer.kt:45-47,74-76`；`spatial/SpatialHapticFeedback.kt:81-85`）。
- 帧循环 dt 钳制、PAUSED/SETTLED 停步或仅排空 FX、粒子 120 与冲击波 8 硬上限（`ui/game/GameScreen.kt:153,198-205`；`ui/game/StageFx.kt:202-217`，后者为评审期间未提交加固）。
- 持久化原子写+坏档隔离+IO 线程记录（`state/GameApp.kt:252-275`；`core/JsonFileStore.kt`），Hall 有数据错误态与重试（`ui/hall/HallScreen.kt:200-208`）。
- 多窗口状态共享用进程单例 Compose state 而非 Activity 引用（`state/GameApp.kt:36-48`；API 模式与 `SPATIAL_API_NOTES.md:456-472` 一致）。

## 四、5 个低成本空间升级点（API 均有本仓库依据）

> 选型原则：复用 gaze-repel-xr 已有的依赖、Composable、状态与资产，不新增权限、不引入 Full Space/3D 引擎；每条给出仓库内可核对的 API/文件依据与工作量。SDK 行为签名以本机已验证笔记 `/Users/ln/Developer/Personal/wordspace-xr/docs/dev/SPATIAL_API_NOTES.md`（被 `docs/SPEC.md:6` 列为 API 结论参考）为辅，真机效果标【待核】。

### U1. 给键盘/射线统一的「虚拟准星」可视标记（补 I09，成本 S）

- 仓库依据：键盘循环已写 `GameEngine.cycleHoverTarget`（`app/src/main/kotlin/io/github/boulea7/gazerepel/core/GameEngine.kt:127-141`）与 `setHoverTarget`（`:119-121`）；渲染层已有同源几何 `StageGeometry.center/radiusPx`（`ui/game/StageFx.kt:30-52`）与 `DrawScope` 环绘制 `drawChargeRing`（`ui/game/BlobArt.kt:241-269`）；帧驱动 `frameTick` 每帧重绘 Canvas（`ui/game/GameCanvas.kt:48-57`；`ui/game/GameScreen.kt:201-204`）。
- 做法：在 `GameCanvas.drawStage` 的团子循环前/后，为「键盘来源目标」画一个不依赖 120ms 锁定的专属准星（例如四角括号或细圆环，颜色用 `GazeTokens.Accent`，与蓄力环区分：准星用虚线/缺口环，锁定后仍由蓄力环接管）。引擎侧给 `GameApp.handleGameKeyCode` 的循环路径打一个 `targetSource=KEYBOARD` 标记（可放在 `RoundSession` 或 `GameEngine` 新字段），hover 管线事件写入时置 `POINTER`；Canvas 仅在 `KEYBOARD` 且目标存在时画准星。这样 Tab 循环后立即有反馈，且不影响眼动/射线的既有环。
- 工作量：S（一个绘制函数 + 一个来源字段 + 少量接线；可加 JVM 断言目标 id）。评分收益：键盘兜底从「能玩但靠环延迟反馈」变为「可见准星」，直接强化三输入等价评分。

### U2. 结算新成就改为凝视可操作的分页卡片区（补 I03，成本 S–M）

- 仓库依据：结算卡已有固定底部操作区与中段滚动/渐隐（`ui/game/SettlementCard.kt:104-115,380-450`）；`GazeGlassButton`/`GazePrimaryButton` 已保证 ≥60dp 热区与空间 hover/click（`ui/components/GazeComponents.kt:176-244`；`tokens/GazeTokens.kt:237`）；新成就数据 `recorded.newAchievements` 已是 `List<AchievementDef>`（`state/GameApp.kt:261`；`core/Achievements.kt` 12 定义）。
- 做法：把成就列表从 `verticalScroll` 长列表改为「每页 2 张卡 + 上一页/下一页」的固定高度分页区（或用 `LazyRow`/`AnimatedContent`），翻页按钮走现有 `GazeGlassButton`，凝视+捏合/射线+扳机/键盘均可点；页指示用圆点（不仅靠文字）。同时在截图宿主传入 `challengeCode`（修 I18）并补一帧含 2–3 张成就卡的结算截图。若想更省，先做「最多展示 2 条 + 『在排行榜与成就墙查看全部』按钮」，该按钮直接复用 `onViewHall`（`ui/game/GameScreen.kt:375-382`）。
- 工作量：S–M（纯 Compose 布局 + 本地分页状态，无新 API）。评分收益：结算反馈闭环对凝视用户真正可达，商店 detail-1 也不再是空成就区。

### U3. 主菜单底部为 Augment 胶囊预留安全区（补 I04，成本 S）

- 仓库依据：底部胶囊是空间 `Augment(anchor=NormalizedPoint3D.Bottom, alignment=TopCenter, offset=DpOffset3D(x=0,y=-24,z=24), followViewpoints=setOf(Front,Left/Right))`（`ui/GazeMainRoot.kt:136-143`；RTL 视点集合 `:67-70`）；对局内已有 `padding(bottom=96.dp)` 避让同一胶囊与大招按钮的先例（`ui/game/GameScreen.kt:449-454`）；HOME 内容列当前无底部预留（`ui/home/HomeScreen.kt:132-148`）；截图测试注释已记录胶囊与 How-to 卡重叠（`app/src/test/kotlin/.../screenshot/StoreScreenScreenshotTest.kt:186-191`）。
- 做法（二选一或组合）：① 给 `HomeScreenContent` 的滚动 Column 加 `contentPadding`/末尾 `Spacer(96.dp)`，保证三步上手与绿字落在胶囊占位之上，滚动仍可兜底大字号；② HOME 态 Augment 胶囊精简为「就绪状态点 + 语言切换」，把「设置」按钮从胶囊移除（主面板已有「设置」大按钮 `ui/home/HomeScreen.kt:226-233`，设置内也有语言分段 `ui/settings/SettingsPanel.kt:97-111`），降低胶囊高度。改后在 Roborazzi 宿主把 `GazeBottomCapsuleContent` 按生产位置叠回 HOME 帧做重叠回归，并在真机核对 Augment 实际占位【待核】。
- 工作量：S（布局 padding/条件分支 + 截图断言）。评分收益：消除首屏引导被悬浮层压住的风险，多窗口/空间锚定用法更可信。

### U4. 把定位音效接到仓内已写好但未接线的 PICO 原生空间音频路径（强化「空间音频」维度，成本 M）

- 仓库依据：`spatial/SpatialAudioCuePlayer.kt` 已实现 `AudioResource.load(name, "audio/spatial_commit_cue.wav", LoadType.FROM_ASSETS, AudioResourceConfig(mixerGroupID="ui_cues", ambisonicsType=AmbisonicsType.NONE, …))`（`:32-51`）与 `LocalAudioEffectPlayer` 系统 cue 兜底（`:82-88`），但全 main 源码除自身外无调用方（本评审 grep 核实）；依赖 `com.pico.spatial.core:core` 已在版本目录与 BOM 内（`gradle/libs.versions.toml:5,30-37`；`app/build.gradle.kts` dependencies `platform(libs.spatial.bom)` + `spatial.core`）。现有 `StereoPan` 等功率声像（`audio/StereoPan.kt`）与 SoundPool 双声道播放（`audio/GameAudioPlayer.kt:61-77`）是已测试的可靠兜底。
- 做法：先做低成本的「窗口坐标方位化」增强——保持 SoundPool，但把 pan 输入从一维 x 分数扩展为结合团子深度的左右+远近音量/低通（深度已有 `blob.depth`，`core/Models.kt`/`ui/game/StageFx.kt:46-52`）；若要拿官方空间音频分，再按 `SpatialAudioCuePlayer` 已验证的 `AudioResource` 路径，为击退/漏接 cue 建 ECS 音源（`ObjectAudioComponent`，`AudioResource.load` 签名与接法见 `SPATIAL_API_NOTES.md:1027-1051` 空间音频小节的已编译验证记录；官方样例 `https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialAudio` 已核对存在且可访问，Kotlin/ECS 接线仍【待核真机】），与 Planar 窗口内团子位置绑定，SoundPool+StereoPan 保留为非空间运行时降级。
- 工作量：M（纯 pan 增强为 S；ECS 接线为 M 且需真机听感验收）。评分收益：当前音频反馈已属上乘但本质是立体声像；原生空间音频是「真正空间应用」评分点的直接增量，且代码抓手已在仓内。

### U5. 把 Hall 第二窗口从「只看榜单」升级为「榜单→开局」工作台，并启用窗口最小化/恢复（强化多窗口用法，成本 S–M）

- 仓库依据：Hall 已持有共享选择状态 `GameApp.hallTab/hallDifficulty`（`state/GameApp.kt:106-109,142-149`），排行榜按 `hallDifficulty` 过滤并取 Top10（`ui/hall/HallScreen.kt:209-244`）；开窗/关窗已用 `LocalSpatialNavigator.openWindowContainer/closeWindowContainer`（`ui/hall/HallNavigation.kt:22-49`）；开局入口 `GameApp.startRound(difficulty, seed)` 与每日/挑战开局齐备（`state/GameApp.kt:180-213`），主窗口观察 `app.session` 自动切换 GameScreen（`ui/GazeMainRoot.kt:73-90`）。`SpatialNavigator` 还提供 `minimizeWindowContainer(id,tag): Boolean` 与 `restoreWindowContainer(id,tag): Boolean`（签名依据 `SPATIAL_API_NOTES.md:425`），仓库目前只用 open/close。
- 做法：① 在排行榜 Tab 的难度分段旁或每个名次行加「用{难度}开一局」主按钮（≥60dp，复用 `GazePrimaryButton`），点击调 `app.startRound(app.hallDifficulty)` 后 `closeGazeHall(navigator)`——主窗口结算/暂停态会随新 session 直接进入倒计时，形成「看榜→不服→立刻同难度开局」的空间闭环；空态 CTA 目前是 `onClose`（`HallScreen.kt:260-262`），可改为「开一局轻松/标准」。② 局内 HUD 打开 Hall 时（`ui/game/GameScreen.kt:80-89` 已先 pause）把「返回对局」按钮接到 `closeGazeHall`（现有 Y/B 同路径）；进一步可试 `minimizeWindowContainer` 让 Hall 保留状态、主窗口恢复暂停层，用 `restoreWindowContainer` 唤回【待核真机行为】。
- 工作量：S–M（① 约一个按钮+两行接线，全部现有状态；② 需真机验证 minimize 语义）。评分收益：多窗口从「满足基本要求的展示窗」变成参与游戏循环的操作窗，直接对应交互维度「多窗口是否有意义」。

## 五、提交前建议的验证顺序（本评审无法代做）

1. 真机矩阵（对应 `docs/SPEC.md` §15.3 与 `docs/SOAK_CHECKLIST.md` 第二节）：眼动校准后凝视单只团子测 120ms 锁定+600ms 满蓄的主观手感与环跟随；裸手捏合、右手/左手手柄扳机、物理键盘三条路径各完成一局；重点复验 I01/I08/I11（眼动链路、触觉手别、Hall 焦点返回）。
2. 布局真机/截图复验：HOME 底部 Augment 实际占位与三步提示是否重叠（I04）；教练三态气泡对目标环的遮挡（I02，建议先按 U-顶部横幅改）；结算卡成就区可达性（I03/U2）；1.32× 字号 + English 的 HUD/胶囊/Hall 溢出（I12）。
3. 静态与回归：修 I07 后跑 `./gradlew --offline testDebugUnitTest` 与 `python3 -I tools/vibelab_check.py`；补大字号截图帧与含挑战码的结算帧后重跑 `:app:recordStoreScreens` + `tools/make_poster.py`（I18）。
4. 路演策略维持 `docs/ROADSHOW.md:34` 的判断：手柄射线+扳机为主路径（与眼动同命中逻辑、最稳），眼动捏合为亮点，键盘兜底；现场前按 `docs/ROADSHOW.md` §2.1 检查音量/触觉/键盘。

## 六、结论

代码与 JVM 证据支持「交互设计成熟、反馈克制而完整、三输入等价真实可路由、多窗口是真窗口」的判断，11.5/15 是对**已核实部分**的评分；与同系列评审口径一致，最大扣分不是功能缺失而是招牌眼动链路与双窗口返回尚缺 PICO Space Pro 真机闭环，外加 I02/I03/I04 三个首屏可见的布局/可达性瑕疵。这四项均为局部、低成本修改（U1–U3 与 I07 动效门控），不涉及架构返工；完成 P1 修复并回填真机验收后，本作品在「交互体验 15 分」维度具备 13–14 分的实力。

> 本报告仅基于本机仓库文件与仓库内截图/文档；未使用任何第三方游戏或影视 IP 名称；未包含个人信息、凭据或设备标识。同目录 `gaze-repel-xr-onboarding.md` 覆盖首次使用文案与图标语义，`gaze-repel-xr-glass.md` 覆盖视觉材质，本报告不重复其结论。
