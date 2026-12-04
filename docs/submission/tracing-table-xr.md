# 描图台 Tracing Table — 比赛申报稿（PICO Space Program 2026 + 第十一届金陀螺奖）

> 用途：可直接粘贴到报名表 / Vibe Lab 表单的申报文案包。产品事实全部来自公开仓库 `~/Developer/Personal/tracing-table-xr`（GitHub <https://github.com/Boulea7/tracing-table-xr>，2026-12-04 经 `gh repo view` 核实 `visibility=PUBLIC`、默认分支 `main`、`pushedAt` 2026-12-04），依据文件在各节标注。赛事字段与素材规格依据 `~/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/CONTEST_SUBMISSION_FLOW.md`（2026-12-04 核对）与同目录 `tracespace-xr.md`、`wordspace-xr.md` 的既有口径。
> 本稿生成于 2026-12-04。标【提交当天】的项须在提交日核对最新状态。稿内不含发行主体、联系邮箱等只有用户知道的字段，统一以 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位（仓库 `PRIVACY.md` 另用 `{{隐私联系邮箱}}`、`{{生效日期}}`、`{{适龄分级}}` 占位），由报名人本人在官网弹窗、Vibe Lab 表单与国区商店字段中填写；本稿不代提交、不运行 adb、不推送。
> 诚实口径：真机 30 分钟浸泡验收与 100 mm 纸面精度尺测截至本稿日**尚未执行**，须由作品所有者本人戴 PICO Space Pro 头显按仓库 `docs/SOAK_CHECKLIST.md` 协议完成；稿中运行效果类陈述一律区分「代码与 JVM 测试已验证」与「待真机核对」，不提前报毫米精度。

## 一、PICO Space Program 2026（官网报名 + Vibe Lab 字段）

### 1. 作品名

- 正式名称：**描图台 Tracing Table**（应用名随系统语言显示：中文环境为「描图台」，其他语言为「Tracing Table」；包名 `dev.spacepro.tracing`）。
- 粘贴值：`描图台 Tracing Table`（Vibe Lab 作品名称 ≤50 字符；官网「提交作品」弹窗的作品名须与 Vibe Lab 完全一致）。
- 版本：`versionName = "0.1.2"`、`versionCode = 3`（`app/build.gradle.kts` defaultConfig）。
- 依据：`README.md` 标题与第 9 行；`vibelab.yaml` `app.name`、`version.name`；`app/src/main/res/values/strings.xml`（默认 `app_name` 为 `Tracing Table`）与 `app/src/main/res/values-zh/strings.xml`（`描图台`）。

### 2. 一句话简介（官网报名「创意简介」，≤100 字；实测 99 字符）

> MR 描图投影台：选内置银杏线稿或本机/U 盘图片，三点标定把参考图按真实毫米尺寸投到纸面描红；透明度、大小、旋转可调，一键隐藏看笔迹。仅申请空间数据权限，全离线、无账号，MIT 开源，双窗口协同。

- 字数自检：Python `len()` = 99（含标点与英文，未超弹窗 maxlength=100；与 `tracespace-xr.md` 第 2 节同一计数口径）。
- Vibe Lab「一句话简介」字段限制 ≤80 字符，直接采用 `vibelab.yaml` 现有 slogan（Python `len()` = 30）：

> 把参考图叠到真实纸面：三点标定、调透明度大小旋转，照着描线。

- 依据：`vibelab.yaml` `app.slogan`；字段约束见 `CONTEST_SUBMISSION_FLOW.md` §2.1（官网创意简介 maxlength 100）、§2.2（Vibe Lab 一句话简介 ≤80）。

### 3. 作品介绍（要求 300–500 字；本粘贴块 498 字符，其中汉字 247 个）

> 描图台 Tracing Table 是面向 PICO Space Pro 的离线 MR 空间描图工具（Kotlin + Spatial Compose，MIT），源自团队 pico-space-pro-kit 的 tracing-table 示例并独立打包。选内置原创银杏线稿或本机/U 盘图片（系统选择器、分享入口，图片仅本机解码），授予空间数据权限后进入彩色透视 Stage：开口双色准星对准纸角，3 秒倒计时依次取左上、右上、左下，校验同平面、边长2cm–3m、直角偏斜 ≤42%，按米制建立纸面坐标，把参考图按真实尺寸叠到纸面或墙面。透明度、大小 25–200%、旋转 ±180°（1° 步进、保比例）可调，一键隐藏查看笔迹；头姿超 300 ms、锚点移除、边界不覆盖或基准变动超 1 mm 即撤销叠加。W1 选图窗与 W2 校准状态窗两个 Planar 窗口加 Mixed Stage 三面板共享同一状态实时同步。应用无 INTERNET 权限、无账号、无统计 SDK，27 个 JVM 测试 0 失败。真机 30 分钟验收与 100 mm 纸面精度尺测尚未做，由本人戴头显按清单完成。

- 字数自检：Python `len()` = 498（含标点、英文术语与数字），与 `tracespace-xr.md` 第 3 节同一计数口径，落在 300–500 字区间；其中纯汉字 247 个。若官网表单按纯汉字计数且要求 ≥300，可在粘贴块中补入第 4 节的校准母版与失效语义细节（本块已含核心事实，扩写空间见 `vibelab.yaml` `app.description`）。
- Vibe Lab「应用简介」（≤1000 字符、受限 Markdown）建议直接粘贴 `vibelab.yaml` 中已写好的 `app.description`：首行保留【PICO Space Program 参赛作品】前缀，含选图、三点标定、描图调节、已验证项与真机待验、隐私口径与仓库链接，无需另写。
- 依据：`README.md` 首段与「这是什么」「使用」；`docs/SPEC.md` §1 产品定义；`vibelab.yaml` `app.description`。

### 4. 操作说明（编号步骤；手柄 / 手势 / 眼动 / 键盘的真实口径）

> 输入事实依据：`docs/SPEC.md` §2 核心流程表、§3 组件表末「输入模态说明」；`docs/ROADSHOW.md` §2 彩排与输入兜底、§3 Q7；源码 `app/src/main/kotlin/dev/spacepro/tracing/TracingApp.kt`、`TraceControls.kt`、`TraceScene.kt`。
> 与同目录 `tracespace-xr.md` 的临摹台稿不同，本应用**没有自定义键盘快捷键，也没有触觉与音效 API**：所有可点元素都是 PICO Spatial Compose `Button`/`Slider` 或标准 Compose 布局，不自定义手势拦截；在 PICO 宿主中由系统提供手柄射线+扳机、凝视高亮+捏合两条等价路径，走同一 `onClick`/`onValueChange` 回调。蓝牙键盘仅能用系统焦点遍历（Tab/方向键）操作，`docs/ROADSHOW.md` §2 第 6 条明确其「不作为演示路径」。

1. **启动与授权**：在 PICO Space Pro（PICO OS 6 / Android 16）应用库启动「描图台」。Launcher 启动 `TracingActivity`（继承 `SpatialLaunchActivity`，`launchMode="singleTask"`，Manifest 含 MAIN/LAUNCHER intent-filter）；`TracingApplication.onCreate` 在同一 `launch` 作用域声明 W1 主窗口、W2 窗口与 Stage（`app/src/main/kotlin/dev/spacepro/tracing/TracingApp.kt:55-74`）。W1 即选图台 `ReferenceDesk`，默认预览内置原创银杏线稿（由矢量 `app/src/main/res/drawable/calibration_leaf.xml` 离屏绘制为 900×900 ARGB_8888 位图，`ReferenceImage.kt:28-29`）；无需登录，飞行模式可完成选图与标定（`AndroidManifest.xml` 不声明 `INTERNET`）。首次点「标定纸面」请求 `com.picovr.permission.SPATIAL_DATA`（`TracingApp.kt:130-136、153-172`）：该权限仅用于设备端平面识别与头姿标定；App 不申请相机权限、不取相机帧（彩色透视由系统 VST 合成）。拒绝后 W1 仍可看图选图，反馈条提示再次点击可跳转系统应用设置页（`Settings.ACTION_APPLICATION_DETAILS_SETTINGS`，`TracingApp.kt:159-164`）。
2. **选图（三条入口）**：① 直接使用内置银杏线稿（W1 预览区显示参考图名与 900×900 px）；② 点「选择图片」经 `ActivityResultContracts.OpenDocument()`（MIME `image/*`）调系统 SAF 选择器，可浏览系统文件与已挂载 U 盘（`TracingApp.kt:108-116`）；③ 其他应用经 Android「打开方式」（`ACTION_VIEW`，`content` + `image/*`）或「分享」（`ACTION_SEND`，`image/*`）送入，`TracingActivity` 在 `onCreate` 与 `onNewIntent` 中调 `library.open(uri, save = false)`，外部分享的临时 URI 只供本次使用、不持久化（`TracingApp.kt:80-97`；intent-filter 见 `AndroidManifest.xml:45-54`）。解码用 `android.graphics.ImageDecoder`，处理 EXIF 方向、透明通道与超大图，长边最多解码 2048 px、转 sRGB、软件分配器（`ReferenceImage.kt:35-57、103-146`；设备测试断言 3072×128 缩到 2048×85）；文件名去控制字符并截断 160 字符。对支持持久读授权的提供方调用 `takePersistableUriPermission`，URI 字符串存应用私有 `SharedPreferences("reference")`；换图、选内置银杏或恢复失败后选样例时 `releasePersistableUriPermission` 并清除该键。上次所选 U 盘图暂时读不到时进入 `MissingReference` 恢复页，提供「重新读取 / 选择图片 / 使用银杏线稿」三按钮（`TracingApp.kt:144-149`）。`app/src/androidTest/.../TracingDeviceTest.kt` 有 3 个设备用例（文档恢复、亮暗纸准星像素、解码与 10 cm 几何、VIEW/SEND 解析），需连接 PICO 设备与 adb，本轮按任务约束未运行。
3. **校准母版（推荐但不强制）**：随仓 `calibration/ginkgo.svg` 是 100×100 mm 画布的原创银杏线稿（SVG 根节点 `width="100mm" height="100mm"`，含四角 L 形标记与四边中点十字标记）。打印时选「实际大小 / 100%」、关闭「适应页面」；打印后尺量方框边长应为 100 mm，取框的左上、右上、左下三个角标定，再用尺分别检查边中点与银杏叶柄位置，并从侧面、正面检查是否对齐（`README.md`「使用」第 4 段；`docs/ROADSHOW.md` §2 第 2 条）。不打印也可用任意平整纸张 / 画板的三个角直接标定。
4. **三点标定（核心空间交互）**：点「标定纸面」且权限已授予时，`LocalSpatialNavigator.openStage(StageId, StageStyle.Mixed, Bundle(), UpperLimbRenderMode.Default)` 打开 `TracePaperStage` 彩色 Mixed 透视舞台（`TracingApp.kt:117-129`；Stage 声明 `Stage(id = StageId, immersion = Immersion(0, 0, 100))` 见 `TracingApp.kt:70-72`）。把纸放在头显能识别的平坦表面并缓慢环顾；`TraceTracking` 在 `Dispatchers.Main.immediate` 上经进程级 `planeProviderLock` 串行启停 PICO provider，`collectRoom()` 内以 `while (isActive) { …; delay(50) }` 跑 50 ms（20 Hz）循环，用 `PlaneTrackingManager` 的带索引平面三角形（`subscribeAnchorUpdate` 回调 ADDED/LOADED/UPDATED/REMOVED、`loadAllAnchors()` 3500 ms 超时快照）与 `HMDTrackingProvider` 头姿，调用 vendored `nearestSurfaceHit` 做头部前向射线与平面多边形的有界求交（`TraceTracking.kt:42、103-124、144、162-175、227`；组件 grep 表见 `docs/SPEC.md` §3）。画面中央的开口双色准星是**头部前向射线**与已识别平面的命中位置，不是眼动视线——本应用不声明眼动 / 手势权限、不做眼动取点；准星由 `TraceReticlePainter` 用 Android Canvas 绘制四条深色外缘（`DarkInk = 0xff202320`）与白色内芯刻线：刻线整体位于 8 mm 方框（`ReticleSideMeters = 0.008f`），深色刻线内/外缘 1.80/3.95 mm、线宽 0.80 mm，白色内芯 2.04/3.71 mm、线宽 0.34 mm，中心留空直径 ≥3.6 mm（`TraceReticle.kt:7-11、44-45`）；JVM `TraceReticleTest` 3 例在纯白（`0xFFFFFFFF`）与近黑（`0xFF101110`）底色上断言中心像素保持底色、刻线颜色（深 `#202320` / 白芯）、8 个矩形与 3.60/7.90 mm 几何（32/64/160/512 px 四种 backing）及含头滚转的准星变换；商店合成对比所用亮纸 RGB(248,246,240)、暗纸 RGB(24,26,27) 的对比度阈值断言（对比比 ≥4.5、clearPixels>12000）位于设备测试 `TracingDeviceTest.keepsThePaperCornerVisibleOnLightAndDarkBackgrounds`（`TracingDeviceTest.kt:70-102`），需连接设备与 adb，本轮未运行。
5. **倒计时取角与几何校验**：点 HUD「倒计时取点」（倒计时进行中按钮变为「取消倒计时」，`TraceControls.kt:187`），`seconds` 置 3；`PaperStage` 中以 `seconds/active/permitted/failed/tracker` 为键的 `LaunchedEffect` 每秒一拍，纯函数 `countdownTick` 决定递减，最后一拍调用 `tracker.mark()` 自动取点（`TracingApp.kt:212-219`；`TraceCountdown.kt`；`TraceCountdownTest` 5 例覆盖 3-2-1 转移、末拍取点、500 次取消与 1000 次完整周期）。3 秒内转头使准星中心对准目标角并保持，依次取**左上角 → 右上角 → 左下角**。不可变状态机 `PaperRegistration.add` 逐点校验（`TraceGeometry.kt:48-79`）：命中 id 非空且点有限、距离合法；三个点须属同一平面 id（否则「请在同一平面上选角」）；首两点跨度与第三点顶边投影跨度须在 `[0.02, 3]` m（2 cm–3 m，常量 `MinEdgeM/MaxEdgeM` 见 `TraceGeometry.kt:20-21、58`）；第三点相对顶边的 skew 超过边长 42% 判为非直角并提示「请对准左下角，让两条纸边接近直角」（`TraceGeometry.kt:65`）；垂直边高度同样限 2 cm–3 m（`TraceGeometry.kt:68`）；头姿样本须满足 `now - observedAt ≤ 300 ms` 且时间戳非未来（`MaxPoseAgeMs = 300L`，`TraceGeometry.kt:22-25`）。任一拒绝都返回精确中文原因且不丢已取角，可重试或「重新标定」。三点成功后构造 `PaperFrame(center, right, up, normal, width, height)`（`TraceGeometry.kt:70-77`），HUD 角点引导与 W2 三个 chips 随 `cornerCount` 点亮。
6. **调整投影与查看笔迹**：标定成功且图层可见时，参考图经透明 `AttachmentPanel(id = "tracing-paper-image")`、`panelSize(0.5m, 0.5m)` 的 `SpatialView` 绘制（`TraceScene.kt:39、63-72、111-140`）：`fittedPixelMeters` 在旋转角 θ 下取 `min(paperW/(c·wPx+s·hPx), paperH/(s·wPx+c·hPx))`，保证任意旋转与纸张比例下图片完整落在纸面内且保持原比例，再乘用户缩放（`TraceScene.kt:276-281`）；透明面板零厚度，位姿沿纸面法线偏移 1 mm 避免 z-fighting（`TraceScene.kt:286-287`）。调节控件在 Stage 底部控制台面板 `AttachmentPanel(id = "tracing-controls")`（宽 556 dp、高上限 400 dp、可滚动；相机锚定偏移 `Vector3(0f, -0.31f, -1.35f)` m，相机锚不可用时退化为固定世界实体，`TraceScene.kt:40、73-76、207-233`）与 W2 控制台中是同一个 `TraceAdjustmentPanel`，读写同一进程 `TraceSession`：透明度滑块标签为「透明度」、数值表示透明程度 0–100%（0% = 位图 alpha 255 全不透明，100% = alpha 0 全透明；状态默认 `opacity = 0.62f`，故滑块初始显示 38%，映射与钳制见 `TraceSession.kt:27-58`）；大小 25–200%（默认 100%）；旋转 −180°…180°（默认 0），滑块与「−」「＋」按钮均为 1° 步进（`TraceControls.kt:226、262、267-273`）。点「隐藏参考图」（`TraceControls.kt:196`）使叠加透明，沿投影在真实纸上落笔后可检查笔迹，再点「显示参考图」恢复；点「重新标定」清零倒计时、`session.visible=true` 并 `tracker.reset()`（`TracingApp.kt:253`）。可点区域 `sizeIn(minWidth = 60.dp, minHeight = 60.dp)`、滑块最小高度 60 dp，关键文案带 `contentDescription`（如「减少透明度」）与 `LiveRegionMode.Polite` 播报（`TraceControls.kt:270-271、288、302-304`）。
7. **失效语义与退出清理**：跟踪循环每拍检查平面 `TrackingState.RUNNING` 与头姿新鲜度；出现以下任一情况即清除旧叠加与标定：跟踪暂停、头姿超过 300 ms 无新样本（`TraceTracking.kt:217-219`）、已选平面锚点 REMOVED（`PaperRegistration.withoutAnchor`，`TraceGeometry.kt:81`；房间表按 anchorUUID 增删，`TraceTracking.kt:252-256`）、已取角或当前命中点不再被新索引三角形覆盖（`coversPoint` 以 10 mm 容差做射线回投 + 1 mm 距离裁决，`TraceGeometry.kt:30-40`）、平面四个基准变换点与上次固定基准任一点位移超出 `0f..0.001f` m（1 mm，`surfaceMoved`，`TraceGeometry.kt:27-28`；调用点 `TraceTracking.kt:273-285`）。Stage 失败时 `TraceStage.fail` 置失败态并自动 `closeStage`，回到 W1 显示 `library.showStageError()`（`TracingApp.kt:204-211`；`docs/SPEC.md` §2 异常恢复）。退出路径：HUD「退出」按钮或系统返回经 `BackHandler` 与 `navigator.closeStage()`（`TraceScene.kt:93-96`；`TracingApp.kt:242-248`；Manifest `android:enableOnBackInvokedCallback="true"`）；`TraceTracking.run()` 的 `finally` 取消快照 Job、`Cancellable.cancel()` 退订平面更新、`removeListener` 移除头姿监听、`head.stop()` 与 `PlaneTrackingManager.stop()`（均 `runCatching`），Compose `DisposableEffect` 移除生命周期观察者并 `tracker.reset()`，ECS 实体在 `TraceStage.close()` 中按禁用 → 移除子实体 → 移除并销毁 root/camera 路径释放（`docs/SPEC.md` §6；`TraceScene.kt:252-273`）。本应用标定与调节状态**不跨会话持久化**（进程内 `TraceSession` 与 tracker 随 Stage 重置），重进 Stage 需重新三点标定；唯一持久化的用户状态是上次所选文档 URI。
8. **多窗口与返回层级**：W1 欢迎页「校准状态窗」按钮（`TracingApp.kt:150-152` 传入 `onOpenConsole`）或 Stage HUD「状态窗」按钮（`TraceControls.kt:190、198`；`TracingApp.kt:259-261`）经 `navigator.openWindowContainer(ConsoleWindowId, ConsoleWindowId, Bundle())` 打开 W2；W2 内可点「进入透视标定」直接打开 Stage（`TraceConsoleWindow.kt:135-158`）、「隐藏/显示参考图」（`:159-162`）、「关闭状态窗」调 `closeWindowContainer`（`:163-165`）。W1 根页由 Launcher Activity 的系统 Back 退出应用；Activity 为 `singleTask`，从分享入口重复进入走 `onNewIntent`（`TracingApp.kt:83-87`）。W2 真机开关 ≥10 次、无重复窗口、双表面滑块始终一致是 `docs/SOAK_CHECKLIST.md` §2/§3.5 的通过判据，当前运行效果**待真机核对**；若真机上 W2 导航不可用，Stage HUD 的 P2 面板包含全部取角与调节功能，主描图闭环不依赖 W2（`docs/SPEC.md` §4.2 明确的回退方案）。

- 操作依据：`docs/SPEC.md` §2 流程表、§4 窗口清单、§5 关键规则、§6 状态线程生命周期；`docs/ROADSHOW.md` §1 三分钟分镜、§2 演示准备与输入兜底；`docs/SOAK_CHECKLIST.md` §2 30 分钟操作脚本。
- 诚实边界：手柄射线/扳机与凝视+捏合的真机手感、滑块拖拽跟手性、W2 真机同屏与同步时序、准星在真实光照浅/深纸上的可辨识距离、三点标定实际毫米精度与 30 分钟 soak，截至 2026-12-04 均未在 PICO Space Pro 真机执行（见第 11 节）；本轮按任务约束不运行 adb。

### 5. 赛道与作品类型（按官方规则）

- **官网报名意向赛道（三选一，弹窗值 `android`）**：**Spatial 空间应用创作**（Android Kotlin Compose 方向）。映射依据：`CONTEST_SUBMISSION_FLOW.md` §2.1 赛道选项表；本作品正是原生 Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose 应用，不属于 Unity / Unreal / WebXR 形态。
- **官方作品类型（赛规四种类型之第 1 类）**：**Android 空间应用**——使用 Android Spatial SDK 开发的 PICO 空间应用（Kotlin Compose）。
- **Vibe Lab 平台字段**：技术栈单选 `Android Spatial`（`vibelab.yaml` `build.tech_stack: android_spatial`）；内容分类选「应用」（`app.category: application`，非游戏）；内容标签使用官方预设工具类键 `vibelab_server_vibe_app_tag_utility`（`vibelab.yaml` `app.tags` 注释：描图台是绘画/手工创作工具，最贴近 utility，与 `spatialfiles-xr`、`lamp-letters-xr` 同口径）；网页表单可另加每个 ≤10 字符的自定义标签，仓库建议：描图、线稿、绘画、手工、参考图（自定义标签总数与实时校验以登录后表单为准）。
- **特性标签当前如实只勾选「支持手柄」**（`vibelab.yaml` `build.features: [controller_support]`）：混合现实平面跟踪虽已实现且有 JVM 几何/浸泡测试，但真机精度与 W2 同屏尚未复验，按仓库注释口径暂不勾选 `mixed_reality`；凝视+捏合 / 手势 / 视线追踪同样待 Space Pro 真机验收后再按平台字典增勾，不提前申报。
- **AI IDE / 创作工具**：`Claude Code`（`vibelab.yaml` `build.ai_tool`）；**主要 AI 模型**如实填 `Claude Code 多代理链路：Haiku 大规模扇出，Sonnet/Opus 关键构建与审查`（`build.ai_model` 原文口径；如表单为单选模糊搜索，按实际选项选最接近项并可自定义）。
- **目标发布地区**：中国大陆（Vibe Lab 固定项）。**队友**：单人开发（`build.teammates: []`）；官网报名「团队人数」由报名人按本人实际填写（个人参赛填 1，含组长 ≤4 人）；组长真实姓名、团队名称、手机号、微信、邮箱等字段不在本稿中，由本人在官网弹窗填写。
- 依据：`CONTEST_SUBMISSION_FLOW.md` §2.1、§2.2；`vibelab.yaml` `app.tags/category`、`build` 段；同目录 `tracespace-xr.md` 第 5 节同口径。

### 6. 技术栈与版本

- 语言与构建：Kotlin 2.1.20；Android Gradle Plugin 8.13.2；Gradle Wrapper 固定 8.13（`gradle/wrapper/gradle-wrapper.properties` `distributionUrl=gradle-8.13-bin.zip`）；本机 JDK 21（Temurin）离线构建，Java/Kotlin 字节码目标 11（`app/build.gradle.kts` `compileOptions`/`kotlinOptions`）。
- 平台 SDK：PICO Spatial BOM `com.pico.spatial:bom:6.3.4`，模块含 core / foundation / ui.platform / ui.foundation / ui.design / ui.sense / ui.tracking（`gradle/libs.versions.toml` `spatialBom = "6.3.4"` 与 `[libraries]`）；依赖来自 google()、mavenCentral()、gradlePluginPortal() 与 PICO Volcengine Maven（`README.md`「构建」）；Manifest 声明 `pico.spatial.use_experimental_api=1`（`AndroidManifest.xml:22-25`）与 R1001 三层图标 meta（`:27-33`，数组 `app/src/main/res/values/drawables_3d.xml`）。
- Android 配置：`compileSdk = 35`、`minSdk = 35`、`targetSdk = 35`；ABI 仅 `arm64-v8a`；`packaging.jniLibs.useLegacyPackaging = false`（16 KB ELF 页对齐）；`versionName = "0.1.2"`、`versionCode = 3`（`app/build.gradle.kts:9-24`）。
- 架构与依赖：工程仅一个 Application module；`app/src/main/kotlin` 下共 11 个 Kotlin 源文件（`dev/spacepro/tracing/` 10 个 + `dev/spacepro/measure/Geometry.kt` 1 个）；标定几何为纯 Kotlin（`TraceGeometry.kt` 仅依赖 vendored `V3/PlanePatch/SurfaceHit`），可直接 JVM 测试；运行时依赖仅 AndroidX core-ktx 1.13.0、annotation 1.7.0、activity-compose 1.10.1 与 PICO Spatial 模块；不引入 Coil/Glide、Room/DataStore、OkHttp/Retrofit、OpenCV/ZXing/AprilTag 及任何分析/崩溃 SDK；渲染为单张参考位图 + Android Canvas 绘制到 Spatial `AttachmentPanel`，无 OpenGL / 自定义 shader / 游戏引擎；`configurations.all` 排除上游 `androidx.compose.ui`/`foundation` 制品以避免与 Spatial UI 冲突（`app/build.gradle.kts` 末尾）。
- 最近验证（2026-12-04，JDK 21 离线）：`./gradlew --offline testDebugUnitTest assembleDebug` 与 `assembleRelease` 均成功；`app/build/test-results/testDebugUnitTest/` 下 6 个 XML 实测汇总 **27 用例 / 0 failures / 0 errors / 0 skipped**（`TraceGeometryTest` 9、`TraceReticleTest` 3、`TraceSceneGeometryTest` 2、`TraceCountdownTest` 5、`TraceSoakTest` 3、`TraceConsoleLogicTest` 5）；本稿撰写时复核 XML 计数与 README/SPEC 一致。构建产物实测：`app/build/outputs/apk/debug/app-debug.apk` 31,457,589 B（约 30.0 MiB，AGP 自动 debug 签名）、`app/build/outputs/apk/release/app-release-unsigned.apk` 24,846,035 B（约 23.7 MiB，工程无签名配置，release 签名由仓库外脚本 / Vibe Lab 云端完成）。
- 权限清单：对构建产物执行 `aapt2 dump permissions`，合并权限只有 `com.picovr.permission.SPATIAL_DATA` 与 AGP/AndroidX 自动生成的 `dev.spacepro.tracing.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`；APK 未声明 INTERNET、相机、麦克风或共享存储权限（`README.md`「实现与验证」末段；`PRIVACY.md` §1）。
- Vibe Lab 自检：仓库文档记录 `python3 -I <vibelab-starter>/tools/vibelab_check.py .` 复跑结果为 `汇总: PASS 25 · WARN 1 · FAIL 0`、退出码 0；APK 体积、`zipalign -c -P 16` 与原生库 16 KB ELF 对齐均 PASS；唯一 WARN 是被 `.gitignore` 忽略的本机 `local.properties` SDK 路径提示（`README.md`「测试与自检」；`docs/SPEC.md` §8）。
- CI 现状（2026-12-04 经 `gh run list` 核实，如实记录）：`.github/workflows/ci.yml` 含两个 job——Python 物料脚本字节码检查（`py_compile artwork/pencil.py artwork/render_icon.py calibration/prepare_reference.py`）在发布提交 `6ea99bb` 的运行 [47282548710](https://github.com/Boulea7/tracing-table-xr/actions/runs/47282548710) 中**通过**；Android job 在「Set up Android SDK」步骤失败（`android-actions/setup-android@v3` 默认安装已从 SDK 仓库移除的旧 `tools` 包，日志 `Warning: Failed to find package 'tools'`，sdkmanager 退出码 1），其后的 Gradle 测试 / release 步骤在云端**未执行**。这是 CI 工作流与 runner 镜像的环境问题，不是产品代码失败：本机离线 27 测试与双 APK 构建均通过；提交前建议由本人修正该 workflow（显式指定所需包或更换 SDK 安装方式）并重跑绿，再以云端结果作为评审佐证。

### 7. 多窗口说明（W1 / W2 各是什么，运行效果待真机核对）

按 `docs/SPEC.md` §4.1「按代码，不按宣传口径」的精确清点，当前 APK 中应用声明并可能出现的空间表面为 **2 个平面 WindowContainer + 1 个 Mixed Stage（内含 3 个 AttachmentPanel）**：

- **W1 选图台主窗口 `MainPlanarWindow`**：`TracingApplication.launch` 中的 `DefaultWindowContainer { PicoTheme { ReferenceDesk(library) } }`（`TracingApp.kt:59`），对应 Manifest 元数据 `pico.spatial.windowcontainer.id=MainPlanarWindow`、`style=1`（Form.Planar）、`defaultsize=680x480`、单位 dp、`worldscaletype=1`、`materialbackground=1`（`AndroidManifest.xml:56-74`）。Launcher 启动即现，承载选图 / 预览 / 权限引导 / U 盘恢复页与「选择图片」「标定纸面」「校准状态窗」三个入口；系统材质背景，可移动 / 缩放。`docs/media/tracing-table-entry.webp`（680×480 WebP，13,234 B）是该窗口在 Android API 35 离屏渲染下的正式画面，不是头显截屏。
- **W2 校准状态窗 `trace_calibration_console`**：`WindowContainer(id = ConsoleWindowId, resizeType = ContainerResizeType.Automatic, defaultSize = WindowContainerSize(440.dp, 640.dp, 0.dp), form = Form.Planar, worldScale = WorldScale.Dynamic, enableMaterialBackground = true)`（`TracingApp.kt:60-69`；id 常量 `TraceSession.kt:11`）。它**不自动弹出**，由 W1「校准状态窗」按钮或 Stage HUD「状态窗」按钮经 `navigator.openWindowContainer(ConsoleWindowId, ConsoleWindowId, Bundle())` 打开（`TracingApp.kt:137-143、259-261`）。内容树 `TraceConsoleWindow`（`TraceConsoleWindow.kt:55-176`）自上而下为：标题「描图台 · 校准状态窗」与定位说明；参考图缩略图 + 文件名 + 「宽×高 px · 头显本机解码（长边 ≤ 2048）」；「三点标定」卡（左上 / 右上 / 左下角三个 chips，状态为「· 已取」Jade 实心 /「· 对准中」/ 未取；实时状态文案；`TraceCalibrationText.frameSizeLabel` 输出「标定纸面 W × H cm（边限 2–300 cm）」；倒计时「N 秒后自动取点」）；与 Stage HUD 共用的 `TraceAdjustmentPanel`（透明度 / 大小 / 旋转）；「进入透视标定」「隐藏参考图 / 显示参考图」「关闭状态窗」三个动作按钮；底部 100 mm 校准建议与真机待验提示。窗口内容可纵向滚动（`verticalScroll`、22 dp 内边距）。
- **S1 MR 标定舞台 `TracePaperStage`**：`Stage(id = "TracePaperStage", immersion = Immersion(0, 0, 100))`（`TracingApp.kt:70-72`），运行时以 `StageStyle.Mixed` 打开（`TracingApp.kt:120`），全彩色透视；内含一个 `SpatialView` 与三个 AttachmentPanel：**P1 参考图面板** `tracing-paper-image`（0.5 m backing 透明面板，按标定矩形米制缩放，`TraceScene.kt:39、63-72`）、**P2 舞台控制台面板** `tracing-controls`（556 dp 宽、最高 400 dp 可滚动，相机锚定 `(0,-0.31,-1.35)` m，`TraceScene.kt:40、73-76、207-233`）、**P3 开口准星面板** `tracing-open-reticle`（0.12 m backing 缩放到 8 mm 刻线方框，标定完成后隐藏，`TraceScene.kt:41、77-83、292-298`）；准星面板显式 `enableSpatialHittestProvider(false)`，不参与空间命中以免遮挡视线射线（`docs/SPEC.md` §3）。
- **状态共享**：`TracingApplication` 持有进程级 `library = ReferenceLibrary(this)` 与 `session = TraceSession()`（`TracingApp.kt:48-57`）。`TraceSession` 是 Compose 快照状态持有者：调节字段 `opacity/scale/rotation/visible` 带范围钳制（`TraceSession.kt:95-137`），标定镜像字段 `cornerCount/status/countdown/frameWidthMeters/frameHeightMeters/stageReady` 由 `PaperStage` 的 `SideEffect { session.publishCalibration(…) }` 每帧发布（`TracingApp.kt:229-238`）；W1 不直接消费标定进度，W2 与 Stage HUD 均 collect 同一 session，任一处拖滑块都写同一字段并驱动 P1 叠加与另一表面重组。标定角点本身仍归 `TraceTracking` 所有（与 PICO provider 绑定、随 Stage 重置），session 只镜像显示值（`TraceSession.kt:82-94` 注释）。
- **验证边界（不夸大）**：W2 的纯逻辑映射 / 钳制 / 文案 / session 发布有 `TraceConsoleLogicTest` 5 例 JVM 测试与离线编译背书；但 W2 的**真机打开、窗口摆放 / 缩放、与 Mixed Stage 同屏关系、跨窗口重组时序、`openWindowContainer` 在 SDK 6.3.4 运行时的实际行为、快速连点是否产生重复窗口**尚未在设备上验证，本稿所有 W2 运行效果均标注「待真机核对」；`docs/SOAK_CHECKLIST.md` §2 要求 30 分钟内 W2 开关 ≥10 次且双表面状态始终一致，§3.5 把「W2 打不开 / 关不掉 / 重复窗口 / 状态不同步」列为不通过项。多窗口是赛事交互评分的基本要求（`CONTEST_SUBMISSION_FLOW.md` 与 `docs/ROADSHOW.md` §4 评分映射中交互体验 15 分含多窗口）。

### 8. 开源许可与第三方署名

- **应用代码：MIT License**，根 `LICENSE` 为完整 MIT 全文，`Copyright (c) 2026 Boulea7`（`LICENSE` 第 3 行）；仓库公开可访问：<https://github.com/Boulea7/tracing-table-xr>（2026-12-04 `gh repo view` 核实 PUBLIC）。
- **Vendored 跟踪几何**：`app/src/main/kotlin/dev/spacepro/measure/Geometry.kt` 是团队 `pico-space-pro-kit` 仓 `examples/spatial-measure/app/src/main/kotlin/dev/spacepro/measure/Geometry.kt` 在源提交 `114d087` 的逐字副本，仅加许可 / 来源头，包名 `dev.spacepro.measure` 与逻辑不变，MIT（Copyright (c) 2026 Boulea7）；`TraceGeometry.kt` 导入其 `V3`、`PlanePatch`、`SurfaceHit`、`distanceMeters`、`nearestSurfaceHit`（射线-凸多边形相交与自交校验）。原先从相邻示例目录拉取该文件的 Gradle Sync 已移除，文件作为普通 in-tree 源码编译，构建不引用仓库外路径；完整说明见 `THIRD_PARTY_NOTICES.md`。本作品整体是 kit `examples/tracing-table` 示例（源提交 `114d087`）的独立开源打包（`README.md`「这是什么」；`THIRD_PARTY_NOTICES.md` 开头）。
- **原创素材**：内置银杏线稿 `calibration/ginkgo.svg` 与应用内 `res/drawable/calibration_leaf.xml`（900² 位图来源）、`artwork/paper.svg` 纸层、翡翠铅笔模型（`artwork/pencil.py` Blender 建模 + `artwork/render_icon.py` CPU 单线程渲染）、三层 1024 R1001 图标源（`store/icon-layers/layer-0..2.png` 与 `app/src/main/res/drawable-nodpi/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`、`mipmap-xxxhdpi/ic_spatial_launcher.png`）均为本例原创，随仓库 MIT 发布（`artwork/README.md`；`README.md`「公开素材」行）。
- **法律文本**：根 `PRIVACY.md` 为中文全文 + English，与 Manifest 权限和代码行为一致；商店发行方待填字段以 `{{发行主体}}`、`{{隐私联系邮箱}}`、`{{生效日期}}`、`{{适龄分级}}` 占位（本申报稿统一写作 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`）。问题反馈走公开 GitHub Issues：<https://github.com/Boulea7/tracing-table-xr/issues>；仓库材料不含任何个人姓名、手机号、邮箱或令牌。
- **二进制依赖**：PICO Spatial SDK 6.3.4 Maven 制品与 AndroidX / Compose 公开库仅在构建期从 Google Maven、Maven Central、Gradle Plugin Portal、PICO Volcengine Maven 解析，源码未 vendored，许可归各自所有者（`THIRD_PARTY_NOTICES.md`「Binary dependencies」）。

### 9. 仓库地址与 Commit ID

- GitHub 仓库地址（Vibe Lab 必填，发布后不可改动）：`https://github.com/Boulea7/tracing-table-xr`；仓库可见性：公开（`vibelab.yaml` `build.repo_url` / `repo_visibility: public`；2026-12-04 `gh` 核实）。
- Commit ID 台账位置：团队看板 `~/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md` 表格第 17 行登记本作品**首次发布时**的 main 头：`6ea99bb28a51880a77f5bd21aff8faca2c2f8892`（完整 40 位；备注「描图台 Tracing Table（独立成仓，取自套件示例目录；12-04 14:35 发布）」）。
- 2026-12-04 本机只读核对：在 `~/Developer/Personal/tracing-table-xr` 执行 `git rev-parse HEAD` 输出 `6ea99bb28a51880a77f5bd21aff8faca2c2f8892`，提交主题为 `chore: sync vibelab manifest with 27 tests and calibration console window`；`git status --short` 无输出（工作树干净）；`git ls-remote origin main` 返回同一 SHA，即本地 main 与 `origin/main` 一致。该 SHA 与台账首次发布 ID 相同。
- **【提交当天以最新为准】**：后续迭代会产生新提交，比赛提交以提交当天最新 main 为准——在仓库根执行 `git -C ~/Developer/Personal/tracing-table-xr rev-parse HEAD`（或 `git rev-parse main`）取完整 40 位十六进制 SHA，填入 Vibe Lab「GitHub Commit ID」与官网确认材料；`vibelab.yaml` 中 `build.commit_sha` 当前省略（注释说明 pico-release-cli 省略时使用本地 HEAD），网页表单须在冻结提交后手填；并保证 Vibe Lab 云端打包的 Commit、截止前最后一次有效提交与评审锁定版本三者一致（依据 `CONTEST_SUBMISSION_FLOW.md` §2.2、§2.6）。若提交前有新提交，须同步更新本稿本节。
- 文档滞后提示（不影响代码与评审版本）：`README.md`「构建」末段与 `vibelab.yaml` 头部 / `build` 注释仍保留打包期「未配置 remote、未推送 / 本任务约束不 push」的说明文字，与当前仓库已公开、`origin/main` 与本地同为 `6ea99bb` 的实际状态不一致；提交前可由本人更新这些注释文字，无需改动产品代码。

### 10. 素材清单与规格自检（真实文件路径与实测规格）

以下文件均在 `~/Developer/Personal/tracing-table-xr/` 内；像素与字节数为 2026-12-04 用 macOS `sips -g pixelWidth -g pixelHeight` 与 `stat -f%z` 对当前工作区文件逐张实测，与 `store/README.md` 登记一致：

| 用途 | 仓库相对路径 | 实测规格（2026-12-04） | 官方规格 | 自检结论 |
| --- | --- | --- | --- | --- |
| 作品图标 | `store/icon-1024.png` | 1024×1024 PNG，577,812 B（≈0.55 MiB） | 1024×1024，JPG/JPEG（前端亦接受 PNG），≤4 MB | PASS（`vibelab.yaml` `app.icon` 直接用 PNG；网页表单若只收 JPG 可 `sips -s format jpeg` 转换） |
| 宽幅宣传海报 | `store/poster-2560x1440.jpg` | 2560×1440（16:9）JPG，166,366 B（≈163 KiB） | 2560×1440 16:9 JPG ≤5 MB，必填 | PASS |
| 方形海报 | `store/square-poster-1024.jpg` | 1024×1024 JPG，68,222 B（≈67 KiB） | 1:1 1024×1024 JPG ≤5 MB | PASS |
| 详情图 1（选择参考图） | `store/detail-1.jpg` | 2560×1440 JPG，202,618 B（≈197 KiB） | 16:9 2560×1440，JPG/PNG，单张 ≤5 MB，1–7 张 | PASS；所有者准备的商店详情图（选图窗口 / 内置银杏） |
| 详情图 2（三角标定） | `store/detail-2.jpg` | 2560×1440 JPG，214,986 B（≈210 KiB） | 同上 | PASS |
| 详情图 3（调节叠图） | `store/detail-3.jpg` | 2560×1440 JPG，202,833 B（≈198 KiB） | 同上 | PASS |
| 详情图 4（空间权限说明） | `store/detail-4.jpg` | 2560×1440 JPG，229,531 B（≈224 KiB） | 同上 | PASS |
| 详情图 5（亮暗纸角准星对比） | `store/detail-5.jpg` | 2560×1440 JPG，212,449 B（≈208 KiB） | 同上 | 规格 PASS；内容为正式准星绘制代码在合成亮 / 暗纸底上的离屏渲染对比，**图内已标注合成纸样，不是真机截图** |
| R1001 三层图标源 | `store/icon-layers/layer-0.png`（670,290 B）、`layer-1.png`（52,193 B）、`layer-2.png`（247,224 B），均 1024×1024 PNG | 与 `app/src/main/res/drawable-nodpi/icon_3d_layer_{0,1,2}.png` 字节一致（`store/README.md`） | PXRC-Package-R1001 三层 + SDF 掩码 | 已入仓，Manifest `icon.3d.list`/`icon.sdf.list` 引用 |
| W1 离屏渲染帧 | `docs/media/tracing-table-entry.webp` | 680×480 WebP，13,234 B（`file` 识别 VP8 680×480） | 内部佐证 / 路演兜底，非上传项 | Android API 35 离屏渲染的正式选图窗口 |
| 准星对比母版 | `docs/media/tracing-table-reticle.webp` | WebP，21,118 B | 内部佐证 | 合成纸角放大对比（旧球体示意 vs 0.1.1 起正式双色准星） |
| 校准母版 | `calibration/ginkgo.svg`、`calibration/prepare_reference.py` | SVG 根尺寸 100 mm×100 mm，viewBox 500×500 | 真机精度验收工具 | 打印按 100% 实际大小 |
| 演示视频 | **仓库当前无 `.mp4/.mov/.webm` 视频文件**（已 `find` 核实，`docs/media/` 仅两张 webp 图）；`vibelab.yaml` `videos: []` | — | Vibe Lab 视频选填：最多 3 个、MP4、≤500 MB、1080p/1440p、每组须有 2560×1440 封面 | 待真机按 `docs/ROADSHOW.md` §1 分镜补拍 |

- 详情组叙事顺序（`vibelab.yaml` `detail_images` 注释与 `store/README.md` 一致）：1 选择参考图 → 2 三角标定 → 3 调节叠图 → 4 空间权限说明 → 5 亮暗纸角准星对比。
- 物料来源与再生：图标 / 海报主视觉为项目原创（`artwork/paper.svg`、`artwork/pencil.py`、`artwork/render_icon.py`，MIT）；`store/README.md` 记录全部位图「来自所有者 2026-12-04 准备的国区上架材料包，按 wordspace-xr 的 store/ 命名约定复制，像素尺寸逐张核验、未缩放重绘」；本稿未运行任何物料生成脚本。
- 素材真实性声明（可写入申报表备注）：`detail-5.jpg` 与 `docs/media/tracing-table-reticle.webp` 是用生产准星绘制代码在**合成纸底**上的离屏渲染对比，图内 / 文档已标注合成性质，不是 PICO Space Pro 真机截图；`docs/media/tracing-table-entry.webp` 与 `detail-1..4` 中的窗口画面为 Android 离屏渲染 / 所有者准备的商店图，亦非头显实拍。真机 2560×1440 透视截图（三点标定、W2 同屏、亮暗纸准星、描线闭环）待本人按 `docs/ROADSHOW.md` §5 清单补拍；替换时不得把合成图改标为实拍。

### 11. 已知限制（诚实声明）

1. **真机 30 分钟验收与纸面精度尚未做（提交前最重要事项，由用户本人戴头显完成）**：截至 2026-12-04，`SPATIAL_DATA` 授权流程在真机系统上的表现、`PlaneTrackingManager` 对真实纸张 / 桌面 / 墙面的检测质量与三点标定精度 / 漂移、用 `calibration/ginkgo.svg` 100 mm 方框和卷尺实测边中点 / 叶柄 / 侧正面对齐的毫米偏差、准星在真实光照浅纸 / 深纸上的佩戴可辨识距离、手柄射线与凝视+捏合操作 HUD 滑块、W2 真机开关 / 摆放 / 同屏 / 同步（累计 ≥10 次）、跟踪丢失与移纸恢复、U 盘断开重连、30 分钟 soak（0 崩溃 / 0 ANR / PID 不变、PSS 稳态、gfxinfo jank <5% 建议、无热降频、窗口无泄漏）均未在 PICO Space Pro 真机执行；本轮按任务约束不运行 adb。已完成的是代码接线、6 类 27 个 JVM 用例（含确定性浸泡回归）、JDK21 离线 debug + unsigned release 构建、APK 权限 / 对齐核验与 Vibe Lab 静态检查。执行手册与通过判据在 `docs/SOAK_CHECKLIST.md`（建议记录保存为 `docs/QA/SOAK-<日期>.md`，该目录当前不存在）；精度数值**不预设未经实测的毫米承诺**（`SOAK_CHECKLIST.md` §3.4 明确「精度是否达标由机主按比赛演示需要判定」）。
2. **物料性质如实标注**：`store/detail-5.jpg`、`docs/media/tracing-table-reticle.webp` 为合成纸底上的生产代码准星渲染对比（已标注合成）；`docs/media/tracing-table-entry.webp` 是 API 35 离屏渲染的正式 W1 窗口；`store/detail-1..4.jpg` 为所有者准备的商店详情图；仓库当前无真机截图、无演示视频（见第 10、15 节）。路演与答辩不得把离屏 / 合成画面称为真机实录（`docs/ROADSHOW.md` Q1、§1 兜底说明）。
3. **输入与反馈口径**：应用使用标准 Spatial Compose 控件，凝视高亮+捏合与手柄射线+扳机是 PICO 系统承载的等价路径，代码侧同入口；但真机手感、滑块拖拽、射线焦点稳定性未验收。本应用**无自定义键盘快捷键、无触觉、无音效**（`docs/SPEC.md` §3 末；`docs/ROADSHOW.md` Q7），蓝牙键盘仅系统焦点遍历。`vibelab.yaml` 特性标签因此只申报 `controller_support`。
4. **功能边界（v1.0 明确不做，无半成品入口）**：不做笔迹采集 / 回放 / 画布保存 / 导出（作品是真实纸上的笔迹）；不做自动识别纸张边界（三个纸角由用户手动倒计时取点，PICO 平面检测只提供可命中三角形）；不做图片编辑（裁剪 / 滤镜 / 多图图层），只做单张参考图解码、适配与三参数变换；不做曲面墙 warp / 透视畸变校正（仅平面）；不做 AprilTag / 二维码 / OpenCV 矢量化；不做云图库、账号、云同步、订阅、内购、排行榜、社交、多人协作；无任何网络请求 / 遥测 / 崩溃上报（不申请 INTERNET）；界面文案仅简体中文（应用名随系统语言显示英文），无应用内语言切换；仅 arm64-v8a、minSdk 35（仅 PICO Space Pro 类新设备），不支持手机 / 其他 XR 设备；不提供 Full Space 独占沉浸（本作为 Shared Space 平面窗口 + Mixed 透视 Stage）。
5. **版本与分发状态**：版本名 `0.1.2`（versionCode 3）为参赛开发里程碑版本；仓库只产出 debug 签名包与未签名 release APK，正式 release 签名由仓库外脚本 / Vibe Lab 云端完成；国区商店发行字段（运营主体、联系邮箱、公开 HTTPS 隐私政策 URL、生效日期、适龄分级）与 SHA-256 / 上架资质由发行方在仓库外填写，本稿统一保留 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位。报名所需组长真实姓名、团队人数、团队名称、手机号、微信、邮箱不在本稿中，由报名人本人填写。
6. **云端 CI 当前红灯（环境问题）**：发布提交 `6ea99bb` 的 GitHub Actions 运行中 Python 检查 job 通过，Android job 因 `setup-android@v3` 安装已下线旧 `tools` 包失败在 SDK 准备步骤，Gradle 测试未在云端执行（见第 6 节）；提交前建议修复 workflow 并重跑，或在申报材料中以本机离线 27 测试与构建结果为准并如实说明。
7. **文档小滞后**：README / vibelab.yaml 中「未推送、无 remote」的打包期注释与仓库已公开事实不符（见第 9 节）；不影响产品代码与评审版本。

### 11-bis. 与同品类作品「临摹台 TraceSpace」的差别（同属临摹类，两款分别报名）

本作品与同目录申报稿覆盖的 **临摹台 TraceSpace**（仓库 `~/Developer/Personal/tracespace-xr`，GitHub <https://github.com/Boulea7/tracespace-xr>，包名 `io.github.boulea7.tracespace`，其申报稿为同目录 `tracespace-xr.md`）同属「MR 临摹 / 描图投影」品类，但为**两个独立仓库、两个包名、两个版本线，按工作安排两款分别报名** PICO Space Program 与第十一届金陀螺奖；申报表、Vibe Lab 条目与 Commit 各自独立，不得合并字段。二者差别如下（事实分别出自本仓文件与 `tracespace-xr.md` 已核对口径）：

| 维度 | 描图台 Tracing Table（本稿，`dev.spacepro.tracing` 0.1.2，MIT） | 临摹台 TraceSpace（`io.github.boulea7.tracespace` 0.1.0，Apache-2.0） |
| --- | --- | --- |
| 技术路线与内核 | **走团队 kit 已成型并持续维护的跟踪内核**：本仓是 `pico-space-pro-kit` `examples/tracing-table`（源提交 `114d087`）的独立开源打包；`TraceTracking.kt` 真实接线 PICO `PlaneTrackingManager` + `HMDTrackingProvider`（50 ms 循环、3.5 s 快照竞争、进程级 Mutex），三点标定 `TraceGeometry.PaperFrame` 与米制投影，射线求交 `measure/Geometry.kt` 逐字 vendored 自 `examples/spatial-measure`@`114d087`（MIT）。内核几何 / 状态机由 27 个 JVM 用例（含 2000 周期随机标定、36 000 tick 时间线、5000 次重置）与 3 个 androidTest 守护；真机精度仍待本人验收 | 独立仓全新产品化实现：自有 `core/Geometry.kt` + `CalibrationMachine` 五类拒绝状态机与 `spatial/stage/` 运行时（`PicoStageTrackingSources` 等），JVM 测试 25 类 185 用例（含 Roborazzi 截图回归），并把本描图台同源内核以 MIT 快照存于 `third_party/tracing-kernel/upstream/`（上游 commit `564f960`，不参与 Gradle 编译）；其申报稿同样声明真机 30 分钟验收与纸面精度待做 |
| 内置内容 | 1 张原创银杏线稿（900² 位图 + 100×100 mm SVG 校准母版），以用户自带图 / U 盘 / 分享为主 | **强在 16 张原创矢量线稿**（植物、动物、传统纹样、器物、趣味等分类网格）与 A4 300 dpi（2480×3508、100 mm=1181 px）应用内校准格分享页 |
| 语言 | 界面文案仅简体中文（应用名随系统显示中 / 英） | **中英双语即时切换**（自研 `TraceCopy` 键表 + 完整性测试），不重建 Activity |
| 第二窗口控制台 | 有 W2 `trace_calibration_console`（440×640 dp）：三点 chips、实时状态 / 厘米边长、倒计时、与 HUD 同源的透明度 / 大小 / 旋转滑块、进入 Stage / 隐藏 / 关窗；定位为校准仪表副控，**无锁定、无五色、无增强**；真机同屏待核 | **W2 `tracespace_console`（620×720 dp、最小宽 480 滚动）功能更全**：三参数 + **五色线稿**（墨黑 / 靛蓝 / 朱红 / 青绿 / 纸白 ColorMatrix 着色）+ 边缘增强（Rec.601 阈值曲线、缓存防抖）+ **锁定防误触**（锁定后变换 / 颜色 / 增强 / 重标禁用）+ 重标二次确认；另有 H/L/R 与方向键（±1°、Shift±5°）快捷键、触觉与合成音效、大字号 / 实底面板 / 减少动效设置 |
| 输入通道 | 标准 Compose 控件：手柄射线+扳机为主、凝视+捏合为系统等价路径；**无自定义键盘快捷键 / 触觉 / 音效** | 裸手捏合、手柄射线、眼动 hover、物理键盘四通道等价，纯键盘可走完全流程；分级触觉与代码合成提示音可关 |
| 数据持久化 | 仅持久化上次所选文档 URI（SharedPreferences）；标定 / 调节不跨会话，Stage 退出即重置 | 标定档案原子写入（tmp→fsync→rename + .bak 轮转 + 损坏隔离）、锚点局部坐标 ↔ 世界往返与跨会话恢复校验 |
| 工程与物料 | 6 类 27 JVM 测试 + 3 androidTest（待设备）；CI 已配置但云端 Android job 因 SDK action 环境问题红灯；商店素材 5 张详情图 + 图标 / 海报齐备且精确尺寸；MIT | 25 类 185 JVM 用例 + Roborazzi 真实帧；官方 checker PASS 27 · WARN 1 · FAIL 0；7 张详情图 + 6 张 JVM 渲染母版 + Python 工具套件；Apache-2.0 |

- 申报口径建议：若评审或表单追问两款关系，统一回答「同一临摹品类的两条独立产品路线」——**描图台的差异化是直接复用团队 kit 中已打通的 PlaneTracking 三点标定 + 米制投影跟踪内核，做小而可靠、诚实标注验证边界的最小完整工具**；**临摹台的差异化是内容与产品层广度**（16 张线稿、双语、功能完整的第二窗口控制台、锁定与五色、原子持久化与四通道输入）。两款的真机验收义务相同（均须本人戴头显完成 30 分钟 soak 与尺测），任何一款的申报材料都不得把未真机验证的精度 / 多窗口效果说成已验证。
- 依据：本稿第 4、6、7、10、11 节及 `README.md`、`docs/SPEC.md`、`vibelab.yaml`；`~/Developer/Personal/pico-space-pro-kit-claude/docs/submission/tracespace-xr.md` 第 2–11 节；`~/Developer/Personal/pico-space-pro-kit-claude/docs/reviews/TRACING_APPS_COMPARE.md`（2026-12-04 三评审综合对比，仅用于差别核对，其中本机下载目录等路径不进入本稿）。

## 二、第十一届金陀螺奖申报包

### 12. 建议参评类目（官方 14 类中选 1）

**首选类目：第 6 类「年度最佳 XR 技术创新」**（类目最终名称以报名表单实时显示为准；14 个类目依据 `CONTEST_SUBMISSION_FLOW.md` §3.3 对官方启动长图的逐个数出与核对）。

选择理由：

1. 本作品的核心壁垒是**可核验的 XR 空间对齐内核与诚实的工程边界**：直接继承团队 kit 中持续维护的 `tracing-table` / `spatial-measure` 跟踪血统，把 PICO `PlaneTrackingManager` 索引平面三角形、`HMDTrackingProvider` 50 ms 头姿循环、vendored MIT 有界射线求交、三点米制 `PaperFrame` 与冻结校验常量（边限 2 cm–3 m、头姿新鲜 300 ms、漂移裁决 1 mm、直角偏斜 0.42、快照超时 3.5 s）落成运行时真实连通的标定-投影闭环，并有 27 个 JVM 用例（含 2000 轮随机周期与 36 000 tick 时间线）、准星像素 JVM 测试，以及 3 个待设备运行的 androidTest。
2. 技术形态完整覆盖评审三维度中的「技术创新」：原生 Android Spatial SDK 6.3.4（Spatial Compose）两个 Planar WindowContainer + Mixed Stage 三 AttachmentPanel、开口双色准星的像素级设计、「几何未验证即撤销叠加」的失效语义；真实桌面临摹 / 墙面起型场景支撑「产品体验」与「应用价值」。
3. 项目以 MIT 开源、vendored 几何来源与第三方声明齐备、商店物料与三份参赛文档（SPEC / ROADSHOW / SOAK_CHECKLIST）工程化，具备行业复用价值；且稿中如实区分已验证与待真机项，契合技术创新类评选对自研深度与可验证性的偏好。
4. 排除其他类目：本作为软件应用，不选硬件 / 光学 / 微显示 / AI 眼镜 / 机器人遥操作数采（第 1–5、7 类）；运行时不含 AI 生成模型（AI 仅为创作工具链并在 Vibe Lab 如实披露），不选第 8 类「年度最佳 AI 3D 应用」；非游戏 / 影视 / LBE 内容，不选第 9–11 类（本稿不引用任何第三方游戏影视 IP 名称）；非企业主体奖项，不选第 13–14 类。
5. **备选第 12 类「VR/AR 创新之星」**（偏创新产品 / 团队口径）：若报名表单允许一件作品报多个类目、或第 6 类措辞 / 归属与表单不一致，可兼报或改投该类；是否可多选以表单为准（`CONTEST_SUBMISSION_FLOW.md` §3.3、§5.3 已记录长图与倒计时文在第 9 类措辞上存在差异）。注意同品类的 TraceSpace 稿也建议第 6 类为主、第 12 类备选；两款分别报名时由申报人决定类目组合，避免表单要求同主体同类目限报时冲突（以表单规则为准，待核）。

时间提醒：金陀螺报名截止 **2026-12-06**（硬窗口，早于 Space Program 的 12-19 09:00），须由申报人本人用微信打开官方启动文 <https://www.vrtuoluo.cn/546329.html> 或倒计时文 <https://www.vrtuoluo.cn/546549.html> 中的报名二维码 /「阅读原文」表单完成；本稿不代提交。

### 13. 作品介绍（约 200 字；粘贴块实测 373 字符，其中汉字 198 个）

> 描图台 Tracing Table 是 PICO Space Pro 上的开源 MR 描图工具：选内置原创银杏线稿或自己的图片（含 U 盘与系统分享），用三个纸角与 3 秒倒计时完成三点标定，把参考图按真实毫米尺寸投到纸面、画板或墙面，边调透明度/大小/旋转边照描，一键隐藏查看笔迹。核心是继承自团队 kit 示例的米制跟踪内核：PICO PlaneTracking 平面三角形加头姿、vendored MIT 有界射线求交、严格失效语义（300ms 头姿、1mm 基准漂移、边界覆盖），27 个 JVM 测试含 2000 轮随机标定与 36000 tick 浸泡模拟。双 Planar 窗口加 Mixed Stage 三面板共享状态；全离线、无网络权限、MIT 开源。真机精度与 30 分钟 soak 由本人戴头显按清单实测，不提前承诺毫米数。

- 事实依据同第一节第 3、6、11 节；表单若有严格字数限制以实时表单为准，可压缩为第 2 节 99 字官网版本或 30 字 slogan。

### 14. 技术亮点 5 条

1. **血统清晰、运行时真实连通的米制三点标定内核**：本仓是团队 `pico-space-pro-kit` `examples/tracing-table`（源提交 `114d087`）的独立 MIT 打包，共享射线几何 `app/src/main/kotlin/dev/spacepro/measure/Geometry.kt` 逐字 vendored 自 `examples/spatial-measure`@`114d087` 并附 `THIRD_PARTY_NOTICES.md`；`TraceGeometry.PaperRegistration.add`（`TraceGeometry.kt:48-79`）把三点顺序（左上 / 右上 / 左下）、同平面 id、边限 2 cm–3 m、直角 skew ≤0.42、高度范围与 `PaperFrame`（center/right/up/normal/宽高，米）做成不可变状态机，拒绝原因全部中文且不丢已取角；`isFreshPose`（300 ms）、`surfaceMoved`（1 mm）、`coversPoint`（索引三角形覆盖 + 1 mm 裁决）构成失效闸门。纯 Kotlin 核心配 9 个几何测试、5 个倒计时测试、3 个确定性浸泡测试（2000 随机周期 + 36 000 tick + 5000 重置）与 3 个设备测试。依据：`docs/SPEC.md` §5、§8；`README.md`「测试与自检」。
2. **PICO 跟踪运行时的完整接线与生命周期清理**：生产代码中唯一引用 `com.pico.spatial.*` 跟踪 API 的边界在 `TraceTracking.kt`：`PlaneTrackingManager.subscribeAnchorUpdate/start/stop/loadAllAnchors`（`:144、162-175、181-182、210、258`）与 `HMDTrackingProvider` + `DataListener<HMDTrackingData>`（`:125-129、177-179、194-198、208-209`）；`run()` 在 `Main.immediate` 上经进程级 `planeProviderLock` 串行化 provider 启停（`:103-104`），`collectRoom()` 50 ms 循环与 3500 ms 快照超时、「快照期间变更优先」合并规则（`:124-159`）；`finally` 中取消快照、退订、移除监听、停止两个 provider 全部 `runCatching`。渲染侧 `TraceScene.kt` 用 `SpatialView` + 三个 `AttachmentPanel` 按 `PaperFrame` 米制放置参考图（0.5 m backing、法线 +1 mm、`fittedPixelMeters` 任意旋转保比例适配），ECS `Entity/AnchorEntity(AnchorTarget.createCameraTarget())/TransformComponent` 与 `Matrix4/Quat/Vector3` 驱动面板位姿，`TraceStage.close()` 按序销毁原生实体。依据：`docs/SPEC.md` §3 组件 grep 表、§6；`docs/SOAK_CHECKLIST.md` §4 风险审计表。
3. **开口双色准星的像素级设计与测试**：针对「取角时必须看见纸角」的需求，准星不是屏幕 2D 图标而是 0.12 m 面板缩放到 8 mm 刻线方框的空间面板，四条深色外缘（`#202320`，内/外缘 1.80/3.95 mm、线宽 0.80 mm）加白色内芯（2.04/3.71 mm、0.34 mm）共 8 个矩形，中心留空直径 ≥3.6 mm；绘制矩形由 `forEachTraceReticleRect` 纯函数产出，设备绘制与测试共用（`TraceReticle.kt:26-46`）。JVM `TraceReticleTest` 3 例在纯白 / 近黑底色上核验中心留空像素保持底色、刻线颜色与对比度、8 矩形与 3.6/7.9 mm 几何及头滚转变换；亮纸 (248,246,240) / 暗纸 (24,26,27) 的像素对比度阈值（对比比 ≥4.5、clearPixels>12000）在 3 个 androidTest 之一中、待真机运行；准星面板关闭空间命中测试避免遮挡射线。佩戴可辨识距离仍须真机实测（第 11 节）。
4. **双 WindowContainer + Stage 三面板的多窗口工作台与共享状态**：W1 `MainPlanarWindow`（Manifest 680×480 dp Planar，启动即现）+ W2 `trace_calibration_console`（440×640 dp Planar、`ContainerResizeType.Automatic`、固定 id 幂等打开）+ `TracePaperStage`（Mixed、`Immersion(0,0,100)`）内 P1/P2/P3 三个 AttachmentPanel；进程级 `TraceSession`（Compose 快照状态 + 纯函数 `TraceAdjustments` 映射钳制 + `TraceCalibrationText` 角名 / 厘米文案）让 W2 与 Stage HUD 的透明度 / 大小 / 旋转 / 可见性双向同步，并镜像角点进度、状态、倒计时与标定厘米尺寸；W2 还可直接打开 Stage 或关闭自身，且不拥有跟踪资源、异常不影响 HUD 全功能（回退路径）。新增 5 个窗口逻辑测试使 JVM 用例从 14 增至 27；W2 真机行为列入 soak 必测并标注待核。依据：`docs/SPEC.md` §4.1–4.2；`TraceConsoleWindow.kt`；`TraceConsoleLogicTest.kt`；`docs/ROADSHOW.md` §4 交互体验行。
5. **离线隐私、最小依赖与开源工程化**：Manifest 仅一项业务权限 `com.picovr.permission.SPATIAL_DATA`（aapt2 核验合并权限另含 AGP 自动生成的内部接收器权限），无 INTERNET / 相机 / 麦克风 / 存储权限，主源码无网络客户端 / 统计 / 崩溃 SDK；参考图经 SAF 单 Uri 授权 + `ImageDecoder` 本机解码（sRGB、长边 ≤2048、软件分配），分享 URI 仅本次，持久化仅上次文档 URI 且换图即释放，`allowBackup=false`；MIT 许可 + vendored MIT 几何署名 + 原创银杏 / 纸笔 / Blender 铅笔素材台账 + 中英隐私政策。工程上 JDK21 离线双 APK 构建通过（debug ≈30.0 MiB、unsigned release ≈23.7 MiB、arm64-v8a、zipalign -P 16 与 16 KB ELF 对齐），6 类 27 JVM 测试 XML 全绿，CI 双 job 配置（Python 检查已通过；Android job 待修 SDK action），`vibelab_check.py` 记录 PASS 25 · WARN 1 · FAIL 0；`docs/` 三件套（SPEC / ROADSHOW 10 问 10 答 + 评分映射 / SOAK_CHECKLIST 风险审计 + 采集命令）把「已验证」与「待真机」边界写成可执行协议。依据：`PRIVACY.md`；`THIRD_PARTY_NOTICES.md`；`README.md` 构建 / 测试 / 隐私许可段；`.github/workflows/ci.yml`；GitHub Actions 运行 <https://github.com/Boulea7/tracing-table-xr/actions/runs/47282548710>。

### 15. 海报与演示素材路径（金陀螺材料复用）

- 宽幅主视觉海报（16:9，2560×1440 JPG，166,366 B）：`~/Developer/Personal/tracing-table-xr/store/poster-2560x1440.jpg`
- 方形主视觉（1:1，1024×1024 JPG，68,222 B）：`~/Developer/Personal/tracing-table-xr/store/square-poster-1024.jpg`
- 应用图标（1024×1024 PNG，577,812 B；R1001 三层源 `store/icon-layers/layer-0..2.png`）：`~/Developer/Personal/tracing-table-xr/store/icon-1024.png`
- 详情图 5 张（均精确 2560×1440 JPG、单张 ≤0.23 MiB）：`~/Developer/Personal/tracing-table-xr/store/detail-1.jpg` 至 `detail-5.jpg`（第 5 张为已标注的合成准星对比，非真机截图）
- W1 正式窗口离屏渲染帧（680×480 WebP）与准星合成对比母版：`~/Developer/Personal/tracing-table-xr/docs/media/tracing-table-entry.webp`、`~/Developer/Personal/tracing-table-xr/docs/media/tracing-table-reticle.webp`
- 100×100 mm 校准母版与准备脚本：`~/Developer/Personal/tracing-table-xr/calibration/ginkgo.svg`、`~/Developer/Personal/tracing-table-xr/calibration/prepare_reference.py`
- 路演脚本（3 分钟分镜表、彩排与输入兜底、10 个评委问答、评分六维代码证据映射、真机必演 9 项清单）：`~/Developer/Personal/tracing-table-xr/docs/ROADSHOW.md`
- 产品与空间规格（SDK 组件 grep 行号表、窗口清点、标定规则、已知限制）：`~/Developer/Personal/tracing-table-xr/docs/SPEC.md`
- 30 分钟头显浸泡协议（每 5 分钟脚本、adb 采集命令、检查点表、通过 / 不通过判据、风险到代码审计表）：`~/Developer/Personal/tracing-table-xr/docs/SOAK_CHECKLIST.md`
- 提交字段底稿（含 6 步审核员测试路径 `review_notes`）：`~/Developer/Personal/tracing-table-xr/vibelab.yaml`
- 演示视频：**仓库当前无视频文件**（`vibelab.yaml` `videos: []`，已 find 核实）。建议金陀螺 / Space Program 提交前由本人戴头显按 `docs/ROADSHOW.md` §1 补拍 1–3 分钟真实实录（前 15 秒闭环：打印的 100 mm 银杏框 → W1 选图 → 三点倒计时取角 → 银杏线稿真实尺寸落纸 → 沿投影落笔 → W2 滑块同步），导出 MP4 1080p/1440p 并备 2560×1440 封面；若 12-06 金陀螺截止前无法完成，先提交上述图片与 GitHub 链接，并在表单备注视频可后补 / 提供公开视频链接（表单字段与附件规格以实际表单为准）。
- 公开资料链接：仓库 <https://github.com/Boulea7/tracing-table-xr>（含 `README.md` 中英说明、`docs/SPEC.md`、`docs/ROADSHOW.md`、`docs/SOAK_CHECKLIST.md`、中英 `PRIVACY.md`、`THIRD_PARTY_NOTICES.md`）；PICO 平面检测官方文档（README 引用）：<https://developer.picoxr.com/document/spatial-sdk/plane-detection/>。

## 三、路演三句话（2026-12-26 北京决赛路演备用）

1. 描图的人都知道，把手机或平板放在纸旁边描，尺寸和视角永远对不上；描图台做一件事——用 PICO 平面跟踪和三个纸角，把参考图按真实毫米尺寸固定到你面前的真纸上，透过彩色透视边看线稿边描。
2. 我们沿用团队 kit 里已经打通的米制跟踪内核，并用 27 个自动化测试守护标定状态机：边限 2 厘米到 3 米、头姿 300 毫秒新鲜、纸动 1 毫米或锚点丢失就撤销叠加；精度是多少毫米，我们会戴上头显用随仓 100 毫米校准图和卷尺实测后如实报告，不提前编数字。
3. 它完全离线、没有网络权限、MIT 开源，主选图窗与 440×640 校准状态窗两个窗口加 Mixed 舞台三面板实时同步，手柄和凝视捏合走同一套标准控件——描图台 Tracing Table，让每一张参考图都能落到真实的纸上。

> 路演演示建议（依据 `docs/ROADSHOW.md` §1–§2、§5 与 `docs/SOAK_CHECKLIST.md`）：现场前 15 秒闭环为「展示打印的 100 mm 银杏校准框 → W1 选内置银杏 → 授权后进 Stage → 倒计时三点取角 → 线稿按约 100 mm 落框 → 沿投影落笔」，再演示透明度 / 大小 / 旋转、隐藏看笔迹与 W2 双窗同步；赛前必须由本人跑完 30 分钟 soak 与精度尺测并保留记录。若真机验收未完成，路演不得用 `detail-5.jpg` 或 `docs/media/*.webp` 合成 / 离屏画面冒充真机画面；投屏不支持透视时按 ROADSHOW 兜底用详情图讲解并明确标注性质。若 W2 真机异常，立即切 Stage HUD 完成全部调节（主流程不依赖 W2）。

## 附：提交前核对清单（团队内部使用，不粘贴进申报表）

- [ ] **金陀螺（最先，12-06 截止）**：申报人本人用微信打开官方启动文 <https://www.vrtuoluo.cn/546329.html> 或倒计时文 <https://www.vrtuoluo.cn/546549.html> 二维码 /「阅读原文」进入表单，先核对 14 类目实际名称与是否可多选、以及同品类 TraceSpace 已报类目的冲突规则；类目填「年度最佳 XR 技术创新」（备选「VR/AR 创新之星」）；粘贴第二节第 13 条 200 字介绍与第 14 条技术亮点，上传第 15 条素材；`{{发行主体}}`、`{{联系邮箱}}` 等由本人按申报主体填写；保存回执 / 截图。
- [ ] **Space Program 官网报名弹窗（免登录）**：本人填写组长真实姓名、团队人数（≤4）、开发者 / 团队名称、手机号、微信、邮箱；「创意简介」粘贴第 2 节 99 字版本；意向赛道选 `android`（Spatial 空间应用创作）；勾选《参赛条款》《隐私政策》；隐私政策网址填 `{{隐私政策网址}}`（须为与正式签名包一致的公开 HTTPS 页面，可先用仓库 `PRIVACY.md` 内容发布）。
- [ ] **真机验收（用户本人戴头显完成，不可由代理代做）**：按 `docs/SOAK_CHECKLIST.md` 跑 30 分钟协议（≥4 次完整标定、Stage 进出 ≥4 次、W2 开关 ≥10 次、换图 ≥2 次、Home 往返 ≥1 次，采集 PID / meminfo / logcat / gfxinfo）；用 `calibration/ginkgo.svg` 100 mm 框做纸面精度尺测并记录边中点 / 叶柄偏差；补拍真机 2560×1440 截图与 1–3 分钟视频；验收通过后再决定是否增勾 `mixed_reality` / 手势 / 视线特性标签、是否替换详情图与录制演示视频。
- [ ] **材料冻结（建议 12-17 前）**：若仓库有新提交，在 `~/Developer/Personal/tracing-table-xr` 执行 `git rev-parse HEAD` 取最新 40 位 SHA（本稿当前记录 `6ea99bb28a51880a77f5bd21aff8faca2c2f8892`，提交当天以最新为准），更新本稿第 9 节与 Vibe Lab 表单 / `vibelab.yaml`；用最新 main 跑 `./gradlew --offline testDebugUnitTest assembleRelease` 与 `python3 -I <vibelab-starter>/tools/vibelab_check.py .`；修复 `.github/workflows/ci.yml` 的 Android SDK 安装步骤并重跑 CI 至绿（当前运行 <https://github.com/Boulea7/tracing-table-xr/actions/runs/47282548710> Android job 红灯）。
- [ ] **Vibe Lab 发布（PICO SSO 本人登录）**：作品名「描图台 Tracing Table」；一句话用 30 字 slogan；应用简介用 `vibelab.yaml` `app.description`；版本名 `0.1.2`（重新提审须换版本名）；技术栈 Android Spatial；分类应用；标签 utility（工具）+ 自定义「描图、线稿、绘画、手工、参考图」（以表单字典为准）；特性标签仅 `controller_support`，真机验证后再增勾；素材按第 10 节路径上传（icon 用 PNG，海报 / 5 张详情图为精确 2560×1440 JPG）；GitHub 填公开仓库 `https://github.com/Boulea7/tracing-table-xr` 与 40 位 Commit。
- [ ] **官网「提交作品」确认弹窗**：手机号与报名记录匹配；作品名与 Vibe Lab 完全一致；GitHub 链接与 Commit 对应；「是否均已提交 Vibe Lab」选是；保存提交码 / 回执。
- [ ] **发布前合规自检**：所有粘贴文本不含个人信息、联系方式、密钥、本机绝对路径（本稿正文路径均以 `~` 表示）与内部流程信息；`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 已由本人替换为真实值；图片不含未授权第三方素材，`detail-5` 保留合成标注；不提及任何第三方游戏 / 影视 IP 名称、角色或美术；与 TraceSpace 的两款报名信息互不串字段。

## 来源与口径说明

- 产品事实来源（均在 `~/Developer/Personal/tracing-table-xr` 仓库内，2026-12-04 只读核对，未修改该仓库任何文件、未运行 adb、未推送）：`README.md`（中英双语说明、使用四步、实现与验证表、构建 / 测试 / 权限 / 许可 / 仓库）、`vibelab.yaml`（Vibe Lab / CLI 字段底稿、标签、物料映射、版本说明、`review_notes` 六步审核路径、空间容器清点、AI 工具与模型、特性声明）、`docs/SPEC.md`（产品定义、核心流程、SDK 6.3.4 组件 grep 行号表、§4 窗口清单与 W2 验证边界、§5 标定渲染规则、§6 线程生命周期、§7 隐私、§8 测试门禁、§9 已知限制）、`docs/ROADSHOW.md`（3 分钟分镜、彩排兜底、10 问 10 答、评分六维映射、真机必演清单）、`docs/SOAK_CHECKLIST.md`（30 分钟协议、采集命令、判据、风险代码审计表、JVM 浸泡结果与边界）、`store/README.md`（物料清单 / 实测规格 / 事实边界 / 发行方待填字段）、`PRIVACY.md`（中英隐私政策与占位）、`THIRD_PARTY_NOTICES.md`（Geometry.kt 来源与 MIT）、`LICENSE`、`artwork/README.md`、`calibration/ginkgo.svg`、`app/src/main/AndroidManifest.xml`、`app/build.gradle.kts`、`gradle/libs.versions.toml`、`gradle/wrapper/gradle-wrapper.properties`、`.github/workflows/ci.yml`，以及源码 `app/src/main/kotlin/dev/spacepro/tracing/` 下 `TracingApp.kt`、`TraceSession.kt`、`TraceGeometry.kt`、`TraceReticle.kt`、`TraceTracking.kt`、`TraceScene.kt`、`TraceControls.kt`、`TraceConsoleWindow.kt`、`TraceCountdown.kt`、`ReferenceImage.kt`、`dev/spacepro/measure/Geometry.kt` 与测试 `app/src/test/.../Trace*Test.kt`、`app/src/androidTest/.../TracingDeviceTest.kt`；测试计数以 `app/build/test-results/testDebugUnitTest/` 六个 XML 实测汇总为准（27 例全绿），素材尺寸 / 字节数以 `sips`/`stat` 实测为准，Commit 与可见性以 `git rev-parse HEAD`、`git ls-remote` 与 `gh repo view` 为准，CI 状态以 `gh run view 47282548710` 日志为准。
- 赛事字段、素材规格、14 类目与时间线来源：`~/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/CONTEST_SUBMISSION_FLOW.md`（2026-12-04 匿名只读核对稿）；Commit 台账：`~/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md` 第 17 行；同品类差别口径参照同目录 `tracespace-xr.md` 与 `~/Developer/Personal/pico-space-pro-kit-claude/docs/reviews/TRACING_APPS_COMPARE.md`。
- 任务指定的事实来源文件在本仓均存在（README.md、vibelab.yaml、docs/SPEC.md、docs/ROADSHOW.md、docs/SOAK_CHECKLIST.md、store/README.md、AndroidManifest 与源码）；本稿未引用任何无法从本机文件或上述公开 URL 核实的数字、功能或政策；拿不准的表单字段（金陀螺实际类目名称 / 字数 / 是否可多选、Vibe Lab 网页标签字典）均标注「以实时表单为准 / 待核」。
- 本文件是团队内部申报工作稿，写入位置在 `~/Developer/Personal/pico-space-pro-kit-claude/docs/submission/`；其中各引用块（`>` 开头）为可直接粘贴的公开文案，其余为依据、自检与内部核对项，粘贴时不要把内部路径、行号与清单带入申报表；正文已按合规要求使用 `~` 表示本机路径，不含邮箱、手机号、令牌与第三方游戏影视 IP 名称。
