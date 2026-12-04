# TraceSpace 临摹台 · 首次使用与文案评审（uiux_r3）

> 评审日期：2026-12-04　类型：只读 UI/UX 与文案评审
> 评审对象：`~/Developer/Personal/tracespace-xr`（Kotlin 2.1.20 + PICO Spatial SDK 6.3.4 Spatial Compose；版本 `0.1.0 (1)`，`app/src/main/kotlin/io/github/boulea7/tracespace/i18n/TraceCopy.kt:671`；评审时被评仓库工作区干净，HEAD `c9bacca`）
> 输出文件：`~/Developer/Personal/pico-space-pro-kit-claude/docs/reviews/uiux_r3/tracespace-xr-onboarding.md`

## 0. 评审范围与证据来源

任务要求评审 TraceSpace 临摹台的首次使用：选线稿、标定纸面的引导是否清楚、失败时的提示、空状态、文案自然度，并输出总体评分（满分 10）、最多 20 条问题与重写后的中英引导文案。

本次只读评审阅读了：`README.md`、`store/README.md`、`vibelab.yaml`、`docs/SPEC.md`、`PRIVACY.md`；i18n 全表 `app/src/main/kotlin/io/github/boulea7/tracespace/i18n/TraceCopy.kt`（894 行，中英两张全量表 + 参数化状态句）与 `app/src/test/kotlin/io/github/boulea7/tracespace/i18n/TraceCopyCompletenessTest.kt`；首用链路源码 `ui/TraceApp.kt`、`ui/TraceActions.kt`、`ui/desk/TraceDeskRoot.kt`、`ui/desk/LibraryScreen.kt`、`ui/desk/CalibrationScreen.kt`、`ui/desk/SettingsScreen.kt`、`ui/console/ConsoleWindow.kt`、`ui/stage/PaperStageScreen.kt`、`platform/LaunchActivity.kt`、`core/CalibrationMachine.kt`、`core/CoreModel.kt`、`core/SessionReducer.kt`、`calibration/CalibrationSheet.kt`、`spatial/stage/TraceStageRuntime.kt`、`spatial/stage/CalibrationBridge.kt`、`app/src/main/AndroidManifest.xml`；截图测试 `app/src/test/kotlin/io/github/boulea7/tracespace/screenshot/StoreScreenScreenshotTest.kt` 与 `StoreScreenFixtures.kt`；物料脚本 `tools/make_detail_series.py`。

查看的截图：`store/screens/` 六张入库真实 Compose 帧（`real-library-zh.png`、`real-library-en.png`、`real-calibration-step-zh.png`、`real-console-adjusted-zh.png`、`real-console-ink-zh.png`、`real-console-locked-zh.png`）、`store/detail-4.jpg`、`store/poster-2560x1440.jpg`；并对比了 2026-12-04 12:58 最终测试运行新渲染、尚未回拷入库的 `app/build/store-screens/real-calibration-step-zh.png`、`real-calibration-step-en.png`、`real-calibrated-en.png` 等 8 张帧。

证据约定：被评仓库内路径均相对于 `~/Developer/Personal/tracespace-xr/`，行号对应当前磁盘文件。`store/screens/real-*.png` 是 Roborazzi + Robolectric 在 JVM 渲染的真实 Compose 界面加测试夹具状态，不是头显真机截图（`store/README.md:93-143`）。本次未运行应用、未运行 adb、未执行构建或测试、未修改被评仓库任何文件；真机交互（捏合/扳机取点、平面识别时延、100 mm 精度）按 README 自述仍待 PICO Space Pro 验收（`README.md:38`），相关结论标「待核」。

## 1. 总体评分：7.0 / 10

**一句话结论**：文案工程质量属于参赛作品上游水准——中英全量键表加齐全性测试、标定拒绝原因逐条可执行、隐私与删除边界写得诚实、首屏默认选中银杏叶并给出唯一主 CTA，新用户不会在第一屏迷路；但「首次使用」缺少一个把「选图 → 备纸 → 三点标定 → 微调描图」串起来的引导层，最关键的纸面准备与三点标定只靠分散在副标题、校准页和舞台 HUD 里的句子支撑，且角点计数从 0 开始显示成「角点 0/3」、权限说明文案写好却从未展示、入库的标定详情图还是旧版两按钮 HUD。这些问题集中在首用前 5 分钟的关键路径上；修掉第 3 节标「高」的 4 项（问题 1–4）并落地第 4 节文案后，首用体验可到 8.5 分以上。

| 维度 | 评分 | 主要依据 |
| --- | --- | --- |
| 首启引导与流程总览 | 5.5/10 | 无首启引导组件、无「重看引导」入口；只有图库副标题与底部就绪句（`TraceCopy.kt:575,619`；全仓 grep 无 onboarding/欢迎引导） |
| 选线稿 / 选图 | 8.5/10 | 16 张原创线稿首屏即网格、默认选中银杏叶、Dock + 单一「开始标定」CTA；筛选、多通道导入、选中勾选、移除确认完整（`CoreModel.kt:374-380`；`LibraryScreen.kt:193-228`；`store/screens/real-library-zh.png`） |
| 纸面与三点标定引导 | 6.5/10 | 校准页三步说明具体（100% 打印、尺量 100 mm、三个 L 角），舞台逐步点名角点；但计数 0 基、L 角/普通纸/墙面衔接不清、缺完成后精度自检、提示以键盘为主（问题 3-6） |
| 失败提示与恢复 | 8.0/10 | 七类标定拒绝 + 四类失效均有中英完整句与 1.8 s 反馈窗（`TraceCopy.kt:275-326`；`CalibrationBridge.kt:21`）；权限/跟踪错误有横幅与动作；W2 权限恢复动作与 W1 不一致（问题 10） |
| 空状态 | 7.5/10 | 「我的导入」空态标题/正文/行动按钮齐全，说明私有副本与离线可用（`TraceCopy.kt:581-583`；`LibraryScreen.kt:181-191`）；默认「全部」因内置 16 张线稿不存在全库空态 |
| 文案自然度与中英质量 | 8.0/10 | 双语 parity 有测试门禁（`TraceCopyCompletenessTest.kt:17-25`）；少数术语/实现腔、产品名三套口径、英文颜色摘要生硬（问题 8、12、13） |
| 商店物料与版本一致性 | 6.5/10 | 合成 MR 图常驻「示意」徽标、真实帧标注诚实；但 detail-4 嵌入过期 HUD 帧、vibelab 测试数与进度口径漂移（问题 7、17） |

## 2. 已经做得好的地方（建议保留）

1. **首帧即可行动，没有空白起步**：初始状态直接播种 16 张内置原创线稿并默认选中第一张「银杏叶」，底部当前参考卡显示名称与「不透明度 62% · 大小 100% · 旋转 0° · 线稿色 墨黑」摘要，右侧是唯一主 CTA「开始标定」（`core/CoreModel.kt:374-380`；`ui/desk/LibraryScreen.kt:220-228,465-476`；`store/screens/real-library-zh.png`）。测试夹具注释明确这是「true first-run frame」（`StoreScreenFixtures.kt:24-39`）。
2. **双语文案是系统化资产而非临时翻译**：`TraceI18n.ZH_CN/EN_US` 两张表覆盖约 150 个键，参数化句（角点名、倒计时、分类名、27 个状态键）按语言分支；`TraceCopyCompletenessTest` 锁定两表键集与 `ALL` 清单完全一致、非空且每个状态键可解析（`TraceCopy.kt:509-550,554-890`；`TraceCopyCompletenessTest.kt:17-60`）。英文帧 `real-library-en.png` 中卡片名、徽标（Original）、分类（Plants / Traditional pattern / Animals）与底部就绪句均自然完整。
3. **标定失败文案精确、可执行、双语对等**：无表面、头姿过期、跨平面、边限 2 cm–3 m、偏斜直角、高度越界、角点重合七类拒绝各有完整句子，且告诉用户下一步怎么做（如偏斜时「请对准左下角，让两条纸边接近直角」）；拒绝反馈显示 1.8 s 后回到当前角点引导，不回退步骤、保留已取点（`TraceCopy.kt:275-302`；`core/CalibrationMachine.kt:52-128`；`spatial/stage/CalibrationBridge.kt:21`；`PaperStageScreen.kt:280-296`）。锚点移除/移动 1 mm/脱离平面/头姿中断 10 s 四类失效也各有原因与重标指引（`TraceCopy.kt:311-326`）。
4. **校准页引导把打印坑都提前讲了**：三步卡分别要求「实际大小 / 100%、关闭适应页面」「尺量应为 100 mm，误差超 2 mm 重打或用大小补偿」「依次取左上、右上、左下三个 L 角且同平面」（`TraceCopy.kt:624-634`；`ui/desk/CalibrationScreen.kt:101-118`）；A4 300 dpi PNG 几何常量 2480×3508、100 mm=1181 px 有测试锁定（`calibration/CalibrationSheet.kt:20-31`；README:60）。
5. **空状态与删除确认的文案边界清楚**：「我的导入」空态说明可从相册、U 盘、GazeDrop 选图、导入后复制到私有目录、离线可用，并给「选择图片」行动按钮（`TraceCopy.kt:581-583`；`LibraryScreen.kt:181-191`）；移除参考的确认弹窗明确「将删除应用内的私有图片副本与缩略图；你设备上的原文件不会被删除」（`TraceCopy.kt:599-600`），卡片删除按钮与确认模态双重防护。
6. **隐私与权限文案诚实、克制**：应用不申请 INTERNET、无账号无遥测，隐私正文逐条说明图片目录、JSON 数据、`com.picovr.permission.SPATIAL_DATA` 仅本机处理且不读相机帧（`TraceCopy.kt:674-679`；根 `PRIVACY.md` 双语）；设置里「减少动效」甚至如实说明该偏好当前尚未在 Stage 动效生效（`TraceCopy.kt:652`）。商店合成 MR 图常驻「示意 / Illustration」徽标、README 明确不得冒充真机截图（`README.md:20-24,38`）。

## 3. 问题清单（18 条，按对首次使用的影响排序）

严重度：**高**＝首用路径上可感知的摩擦或误导；**中**＝特定场景/语言/物料下的缺陷；**低**＝打磨项。

### 1.【高】没有首启引导，也没有「重看引导」入口，四步流程只存在于商店文案里

- 证据：主代码中不存在任何 onboarding / 欢迎引导组件（对 `app/src/main/kotlin` 全量 grep `onboarding|Onboarding|首次使用|欢迎|Welcome` 无引导命中）；冷启动直接进入 `DeskRoute.LIBRARY` 的 `LibraryScreen`（`ui/desk/TraceDeskRoot.kt:201-207`）；设置页分组只有语言 / 显示与无障碍 / 触觉音效 / 默认调整 / 关于（`TraceCopy.kt:642-672`），无「使用引导」入口。而商店海报的叙事是「选图 → 校准格 → 三点标定 → 描图」（`store/README.md:174`），`vibelab.yaml` 描述也按此流程组织；SPEC §5 定义了完整逐步状态但未规定首启引导组件（`docs/SPEC.md:58-95`）。
- 影响：新用户（尤其不熟悉 MR 标定的评委）首屏只看到一句副标题「选一张原创线稿或本地图片……」和底部就绪句，不知道要先准备纸面、不知道「校准页」与「开始标定」的先后关系，很可能直接点「开始标定」进入舞台后才发现没有可对准的纸角。最核心的「备纸 + 三点」教学在应用内没有一个统一落点。
- 建议：新增一个可关闭的首启三步引导卡（文案见 §4.1），用持久化 `onboardingSeen` 标记只在首次启动显示；在「设置 → 关于」或设置顶部加「重新查看使用引导」。引导主按钮直接落到「选择图片 / 浏览线稿」，次按钮跳「校准页」。补 `real-onboarding-zh/en.png` Roborazzi 帧。

### 2.【高】权限说明文案已写好却是死文案：首次点「开始标定」直接弹系统权限框

- 证据：双语 `PERMISSION_EXPLAIN` 文案完整存在（中文「需要『空间数据』权限：用于识别纸面 / 墙面的平面与头部位置；图片不会离开头显。」`TraceCopy.kt:613`；英文 `:783`），访问器 `permissionExplain` 也已暴露（`TraceCopy.kt:87`），但全 `app/src/main/kotlin` grep `permissionExplain|PERMISSION_EXPLAIN` 除 `TraceCopy.kt` 自身外**零调用**。实际首点「开始标定」走 `rememberStageLauncher`：权限未授予时立即 `activity.requestSpatialDataPermission { … }` 拉起系统权限请求（`ui/TraceActions.kt:95-109`；`platform/LaunchActivity.kt:117-130`），中间没有应用内说明层。SPEC §5.1 第 2 步明确要求此时进入「界面状态：权限说明」（`docs/SPEC.md:63`）。
- 影响：用户面对的是一个名称晦涩的系统权限 `com.picovr.permission.SPATIAL_DATA`（`LaunchActivity.kt:258`），没有上下文说明为什么需要、是否读相机；拒绝后才出现 `permissionDenied` 横幅与「打开系统设置」（`TraceDeskRoot.kt:176-196`）。权限是 MR 主流程的第一道门，首次授权体验缺少解释。
- 建议：在系统请求前加一个应用内权限说明卡/模态，正文用 §4.2 改写后的 `permissionExplain`，按钮「继续」触发系统请求、「暂不」关闭；被拒后的横幅维持现状（已有「打开系统设置」）。

### 3.【高】角点进度按 0 基索引显示成「角点 0/3」，第二步却显示「角点 1/3」并要求对准右上角

- 证据：步骤枚举 `AIM_TL(0) / AIM_TR(1) / AIM_BL(2)`（`core/CoreModel.kt:76-79`）；HUD 与控制台把 `state.calibrationStep.cornerIndex` 直接传给 `copy.cornerProgress(...)`，该函数渲染「角点 $done/3」/「Corners $done/3」（`TraceCopy.kt:220-224`；调用点 `ui/stage/PaperStageScreen.kt:259-262,342`、`ui/console/ConsoleWindow.kt:154-161,277`）。于是第一点引导「请将准星对准纸面或墙面的左上角。」配的是「角点 0/3」（见 `store/screens/real-console-adjusted-zh.png` 与 `real-console-locked-zh.png` 右上角计数）；第二点引导右上角时配「角点 1/3」（见入库 `store/screens/real-calibration-step-zh.png`、`store/detail-4.jpg` 底部 caption「标定中：准星对准右上角，角点 1/3」，以及 12:58 新渲染 `app/build/store-screens/real-calibration-step-zh.png`）。
- 影响：用户天然把「N/3」读成「当前是第 N 步」，第一步看到 0/3 会以为计数出错；第二步对准的是第 2 个角却显示 1/3，与引导句里的「右上角」叠加后顺序感混乱。商店详情图与 caption 把同一计数口径放大给了评委。控制台的三点示意图（`ConsoleWindow.kt:482-494`）用「已完成小实心 / 当前大圆环 / 未到灰点」区分了状态，但文字计数仍与图的当前索引同值、语义含糊。
- 建议：文字计数改为 1 基当前步：标定中显示「角点 ${cornerIndex+1}/3」/「Corner ${cornerIndex+1}/3」（完成态 cornerIndex=3 仍为 3/3）；或改为完成数口径「已取 $marks/3」并在当前引导句里点名角位。同步更新 `store/detail-4` 的 caption（重渲后应为「第 2 点 · 右上角」）与 `StoreScreenFixtures.kt:45` 的注释口径。

### 4.【高】「对准三个 L 角」与「不打印也能用任意纸角 / 墙面」之间缺少衔接；校准页画了四个 L 却没说明只用三个

- 证据：舞台副标题要求「按引导把准星对准三个 L 角」（`TraceCopy.kt:681`，英文 `:849` 同）；校准页引言却说「不打印也可以——任意 A4 纸或笔记本的三个角同样能标定」（`TraceCopy.kt:623`）；第三步正文只说取方框「左上、右上、左下三个 L 形角标」（`:629`）。校准页渲染器实际画了**四个** Jade L 标记，代码注释写明「TL / TR / BL 为标定三角；BR 一并画出供核对」（`calibration/CalibrationSheet.kt:147-160`），但打印出的 PNG 与应用内预览（`ui/desk/CalibrationScreen.kt:236-246`）都没有任何「右下角不取」的标注；预览无障碍描述反而强调「四角 L 标记」（`TraceCopy.kt:640`）。产品口号把「墙绘起型投影台」列为核心场景（`README.md:3`、`vibelab.yaml` slogan），但全链路没有一句说明墙面场景如何确定三个角（例如用胶带贴出矩形）。
- 影响：没打印校准格的用户面对一张普通 A4 纸或一面墙，找不到「L 形角标」，只能靠舞台逐句点名的「左上角/右上角/左下角」硬对；打印了校准格的用户可能疑惑第四个 L（右下）要不要取；墙面用户缺少「先在墙上标出矩形三个角」的准备动作。这是标定成功率的关键歧义。
- 建议：按 §4.2 改写 `calSheetIntro` 与 `calStep3Body`、`stageHudSubtitle`，明确「三个角 = 打印页的三个 L 角，或纸张/墙面矩形的三个物理角；右下 L 仅核对」；在校准页预览上加一个「取这三个角」的视觉标注（如在 TL/TR/BL 圆点加序号 1/2/3、BR 加灰色「核对」）；首启引导第 2 步补墙面准备提示（胶带/便签标出三个角）。

### 5.【中】舞台常驻提示以键盘按键为主，没有告诉头显用户主操作方式，与 SPEC 规定的「扳机/空格」提示不一致

- 证据：标定中 HUD 底部唯一常驻提示是 `stageMarkHint`：中文「对准角点后按空格 / Enter 立即取点，或启动 3 秒倒计时；H/L/R/Esc 为隐藏 / 锁定 / 重标 / 退出。」（`TraceCopy.kt:690`；英文 `:858`），渲染于 `PaperStageScreen.kt:439`。HUD 本身有「倒计时取点 / 立即取点 / 重新取点 / 调整控制台 / 退出舞台」五个按钮（`PaperStageScreen.kt:390-438`，12:58 新帧可见），但提示句完全不提「用手柄射线/捏合点按钮」或扳机取点。SPEC §5.4 第 4 条规定常驻提示应为「对准后按扳机/空格取点」（`docs/SPEC.md:91`）；README 的真机验收清单仍把「三点标定倒计时 / 扳机 / Space / 裸手取点端到端」列为未完成里程碑（`README.md:38`），即直接扳机/裸手取点是否已通待核。
- 影响：在 PICO Space Pro 上没有物理键盘，新用户读到一长串 Space/Enter/H/L/R/Esc 会觉得这是给开发者/桌面测试用的界面；真正的交互（射线点 HUD 按钮、倒计时自动取点）虽然可用，但没有文案教。
- 建议：按 §4.2 把提示改为 VR 主路径优先：「对准角点后，用手柄射线点『立即取点』（或捏合/扳机）；也可启动 3 秒倒计时」，键盘快捷键降为句尾次级信息；待真机验收确认直接扳机/裸手取点后，再把对应手势写进提示（当前代码中取点派发只有 HUD 按钮、键盘、倒计时三条路径，见 `TraceStageRuntime.kt:185-232`）。

### 6.【中】标定完成后缺少「精度自检」引导，SPEC 要求的尺量核对提示没有落地为文案

- 证据：三点成功后的状态句 `CALIB_DONE` 只有「纸面已定位，可在控制台微调图层。」（`TraceCopy.kt:265-267`）；`TraceCopyKeys.ALL` 全量键清单（`:509-550`）中没有任何「核对 100 mm / 大小微调 / 边不平行重取」的完成后自检键；Stage 已标定态底部显示的是键盘快捷键提示 `keyboardHint`（`PaperStageScreen.kt:474`）。SPEC §5.4 第 7 条明确要求常驻精度自检提示：「用尺核对叠加方框应与打印 100 mm 框重合；整体偏大/偏小用『大小』微调；边不平行请重新取角。」（`docs/SPEC.md:94`）。README 把「打印 100 mm 校准格实测误差 ≤3 mm、偏差 ≤5 mm」列为真机验收项（`README.md:38`）。
- 影响：标定「成功」只代表三点几何成立，不代表打印缩放/纸面摆放带来的尺寸误差已被发现；用户不知道该用尺或肉眼核对投影与校准框，也不知道偏差后该调「大小」还是「重新标定」，产品主打的「真实米制尺寸」承诺缺少最后一步教学。
- 建议：新增 `calibDoneHint` 中英键（文案见 §4.3），在 Stage 已标定态作为状态句/卡片提示显示，并在 W2 标定状态卡完成态同步；可在首次标定完成时给一次轻量高亮「大小」滑块的引导。

### 7.【中】入库的标定详情图是旧版两按钮 HUD，与当前代码不一致；新帧只在 build 目录

- 证据：`store/screens/real-calibration-step-zh.png`（文件时间 2026-12-04 06:29）目检只有标题、徽标、「角点 1/3」、引导句和底部「调整控制台 / 退出舞台」两个按钮，没有「倒计时取点 / 立即取点 / 重新取点」与底部快捷键提示；当前 `StageCalibrationContent` 在 CALIBRATING 态渲染两行共五个按钮加 `stageMarkHint`（`PaperStageScreen.kt:390-439`），2026-12-04 12:58 测试运行新渲染的 `app/build/store-screens/real-calibration-step-zh.png` 与 `real-calibration-step-en.png` 已是完整五按钮版本。`store/detail-4.jpg`（08:17 生成）嵌入的正是旧帧（目检确认）。截图测试 KDoc 与夹具注释已按新三按钮行描述（`StoreScreenScreenshotTest.kt:45-59`；`StoreScreenFixtures.kt:49-52`），但 `store/screens/` 仍只有 6 张 06:29 的帧，测试引用的 `real-calibration-step-en.png`、`real-calibrated-en.png` 仅存在于 `app/build/store-screens/`；`store/README.md:152` 的帧表仍写该帧只有「调整控制台 / 退出舞台 actions」，而根 `README.md:60` 称帧已扩展到新 HUD。
- 影响：商店详情组第 4 张（标定是核心卖点）向评委展示的界面缺少最关键的取点按钮，与安装后实际界面不符；虽然图上有「真实应用界面 · Real Compose UI」标签且确为真实帧，但过期帧会让评审/审核在对照应用时产生「物料与版本不一致」的印象，也浪费了一张核心槽位。
- 建议：冻结前执行 `JAVA_HOME=…temurin-21 ANDROID_HOME=$HOME/Library/Android/sdk ./gradlew --no-daemon :app:recordStoreScreens`（命令见 `store/README.md:113-120`）把 8 张帧回拷 `store/screens/`，重跑 `tools/make_detail_series.py` 刷新 detail-2..7 与 detail-4 caption，更新 `store/README.md:148-155` 帧表；把「UI 改动后必须重录帧 + 重生成详情图」列入提交前清单（`store/README.md:234-245` 已有设备里程碑，补一条 JVM 帧刷新门禁）。

### 8.【中】产品中文名有三套口径：商店名「临摹台」、应用内 wordmark「空间描图台」、海报页脚「离线 MR 空间描图台」

- 证据：提交清单 `vibelab.yaml` 中 `app.name: "临摹台 TraceSpace"`、slogan 用「MR 空间临摹投影台」；宽海报主标题是大字「临摹台 / TraceSpace」，页脚却是「github.com/Boulea7/tracespace-xr · 离线 MR 空间描图台 · Offline MR tracing」（`store/poster-2560x1440.jpg` 目检）；应用顶栏品牌行渲染 `BRAND="TraceSpace"` + `WORDMARK="空间描图台"`（`TraceCopy.kt:555-557`；`store/screens/real-library-zh.png` 左上角）；英文 wordmark 为 `Tracing Desk`（`TraceCopy.kt:726`）；README 标题为「临摹台 TraceSpace」（`README.md:1-3`）。同一张海报内主标题与页脚中文名就不一致。
- 影响：用户从商店「临摹台」安装后，应用内抬头看到「TraceSpace / 空间描图台」，可能短暂疑惑是不是同一个应用；中文口碑传播与搜索时「临摹台 / 空间描图台 / 描图台」多个名字分散记忆。英文侧 TraceSpace + Tracing Desk 尚算一致。
- 建议：确定「临摹台」为唯一中文短名（与商店名、海报主标题、赛事物料一致），应用内 `WORDMARK` 改为「临摹台」或「TraceSpace 临摹台」；「空间描图台 / 空间临摹」保留在 tagline 等描述性短语中；海报页脚与校准页 PNG 标题（`CalibrationSheet.kt:119` 用 `${zh.brand} · ${zh.wordmark}`）随之统一。

### 9.【中】导航与关键物件术语不统一：Tab「校准页」/ 英文「Sheet」，页面标题与按钮却是「打印校准格」/「Print calibration sheet」

- 证据：三个根 Tab 文案为 `NAV_CALIBRATION` 中文「校准页」、英文 `Sheet`（`TraceCopy.kt:560,730`；渲染见 `real-library-zh.png` 第二 Tab 与 `real-library-en.png` 的「Sheet」）；该路由页标题 `CAL_SHEET_TITLE` 与入口按钮 `OPEN_CALIBRATION_SHEET` 都是「打印校准格」/「Print calibration sheet」（`:604,622,774,792`）；底部就绪句又说「先打印校准格」（`:619`）；无障碍描述称「A4 校准格预览」（`:640`）。中文「校准页（页面）」与「校准格（100 mm 方格纸）」尚可区分，但英文单独一个「Sheet」在 Tab 上语义过弱，新英文用户难以联想到校准/标定。
- 影响：首用用户在图库页看到底部提示「print the calibration sheet first」，要找的 Tab 却只叫「Sheet」；中文用户也需要在「校准页」里发现其实是「校准格」打印页，术语映射靠猜。
- 建议：英文 Tab 改为 `Calibration` 或 `Calib. sheet`（Tab 按钮宽约 340 dp，空间充足，见 `TraceDeskRoot.kt:360-391` 与 1120 dp 窗口）；中文保持「校准页」但在页内标题统一为「打印 A4 校准格」，并把就绪句的交叉引用写成「先到『校准页』打印校准格」（见 §4.2）。

### 10.【中】W2 控制台对「需要空间数据权限」错误的恢复动作只有「重试」，没有 W1 那样的「打开系统设置」出口

- 证据：W1 根窗口的 Stage 错误横幅对 `StageError.NEED_PERMISSION` 使用 `copy.permissionDenied` 文案，动作按钮为 `copy.openSystemSettings`（「打开系统设置」），点击调 `activity.openApplicationDetailsSettings()`（`TraceDeskRoot.kt:176-196`；`LaunchActivity.kt:187-197`）。W2 控制台的同一错误横幅却统一用 `actionText = copy.retry`（「重试」），`onAction` 直接 `dismissStageError()` + `launchStage()`（`ui/console/ConsoleWindow.kt:237-253`）；`launchStage` 虽是 `rememberStageLauncher`（会再走一次权限请求，`TraceActions.kt:88-111`），但用户若已勾选「不再询问」或系统请求直接拒绝，会再次落到 NEED_PERMISSION 横幅，W2 内没有跳应用设置页的按钮（W2 组合不持有 activity，`ConsoleWindowContent` 也未接 `LaunchActivity`）。
- 影响：用户从 Stage HUD「调整控制台」打开 W2（首用常见路径）后若权限被拒，在 W2 里只能反复「重试」，无法按文案指引去系统设置打开权限；必须关掉 W2 回 W1 才能看到「打开系统设置」。两个窗口对同一错误的恢复路径不一致。
- 建议：W2 错误横幅按 error 类型区分动作：NEED_PERMISSION 时显示「打开系统设置」（通过 `LocalContext` 解析 `LaunchActivity` 或复用与 W1 相同的设置 Intent），其余错误保留「重试」；或在 W2 权限横幅正文里提示「请回图库窗打开系统设置」。

### 11.【中】「GazeDrop 收件箱」是一级按钮上的未解释生态术语，可见标签没有任何说明

- 证据：图库标题行两个导入按钮之一的可见文本是 `PICK_GAZEDROP`＝「GazeDrop 收件箱」/「GazeDrop inbox」（`TraceCopy.kt:586,756`；`LibraryScreen.kt:116-126`）；解释性文字 `PICK_GAZEDROP_DESC`（「打开文件选择器并尝试定位 Download/GazeDrop」）只作为按钮 `contentDescription`，普通视觉用户看不到；空态正文与 vibelab 描述也直接使用 GazeDrop 一词（`TraceCopy.kt:582`；`vibelab.yaml` description）。本机看板台账显示 GazeDrop 是同一作者的独立 XR 文件投递应用 `Boulea7/gazedrop-xr`（`~/Developer/Personal/pico-space-pro-kit-claude/docs/DOD_QUALITY_GATE.md:343`），TraceSpace 只是把 SAF 初始目录定位到 `Download/GazeDrop`（`LaunchActivity.kt:157-184,260`）；GazeDrop 产品的公开定义本次未查公开网页，标「待核」。
- 影响：不使用 GazeDrop 的评委/用户看到第二个导入按钮会困惑它与「选择图片」的区别，可能以为是某种云端收件箱或账号服务（而应用恰恰宣称无账号、离线）；按钮的无障碍描述还带「尝试定位」这种实现不确定语气（见问题 12）。
- 建议：首启引导第 1 步用一句话解释「GazeDrop 是本机文件投递目录，没有也可以只用『选择图片』」；按钮标签可简化为「GazeDrop 文件夹」/「GazeDrop folder」或在按钮下加一行 12 sp 说明；把 `pickGazeDropDesc` 改为确定性表述（§4.2）。

### 12.【低】部分文案把实现细节/内部术语暴露给用户，或承诺了尚未生效的设置

- 证据与建议（均在 `TraceCopy.kt`）：
  1. `REDUCE_MOTION_DESC` 中文结尾「该偏好会在 Stage 动效接入后生效并持久保存」（`:652`）、英文「takes effect when Stage motion lands」（`:820`，`lands` 是团队内部「落地」行话）；全仓 grep `reduceMotion` 除序列化（`core/Codec.kt:76,91`）、控制器 getter（`TraceSessionController.kt:58`）与设置开关外，没有任何动画/过渡消费方。建议：要么在 Stage/卡片过渡接入该开关后删掉免责句，要么把开关标注为「实验性」并改写为「关闭非必要过渡动画（部分界面生效）」。
  2. `ABOUT_LICENSE_BODY`「标定数学对齐 MIT 参考内核」/「calibration math aligns with an MIT reference kernel」（`:666,834`）中「参考内核 / reference kernel」是开发术语；用户只需知道许可事实。建议改为「标定算法参考 MIT 许可的开源实现；完整许可见仓库 THIRD_PARTY_NOTICES.md」。
  3. `SHARE_SHEET_DESC` 把「A4 300 dpi PNG（2480×3508）」放进按钮 `contentDescription`（`:636,804`），屏幕阅读器会朗读像素尺寸；建议无障碍描述简化为「渲染并分享 A4 校准页 PNG」，技术规格留在 README。
  4. `PICK_GAZEDROP_DESC`「并尝试定位 Download/GazeDrop」/「try to locate Download/GazeDrop」（`:587,757`）把 SAF 提供方可能不接受初始 URI 的实现兜底写进了用户文案；建议改为「打开文件选择器，可进入 Download/GazeDrop 目录」。
  5. `HAPTICS_DESC` 中「≤20 ms」、`LARGE_FONT_DESC` 中「17 sp 放大到 19 sp」（`:655,650`）属可保留的精确说明，但 sp/ms 对普通用户偏技术；可保留在设置描述中（该应用受众偏开发者/评委，影响小）。

### 13.【低】英文调整摘要里颜色名「Ink black」读起来生硬

- 证据：五色枚举 `INK_BLACK(…, "墨黑", "Ink black")`（`core/CoreModel.kt:28`）；图库 Dock 摘要用 `adjInk + inkName(...)` 拼接，英文帧显示「Opacity 62% · Scale 100% · Rotation 0° · Line color Ink black」（`LibraryScreen.kt:473-479`；`store/screens/real-library-en.png` 底部 Dock）。控制台色板的无障碍/选中语义也用同一 `displayNameEn`。
- 影响：在「Line color」之后「Ink black」像两个词的颜色名且与其他单色名（Indigo / Vermilion / Jade / Paper white）风格不齐；中文「线稿色 墨黑」自然。
- 建议：摘要语境改用短名 `Ink`（或 `Black`），色板完整名保留 `Ink black`；可给 `InkColor` 增加 `summaryNameEn` 或在 `adjustmentSummary` 对 `INK_BLACK` 特判。

### 14.【低】导入图删除按钮的无障碍标签用了长说明句，而非动作名

- 证据：网格卡片右下角删除图标按钮的 `contentDescription = copy.removeReferenceDesc`，即「删除应用内私有副本与索引，不删除设备上的原文件」（`LibraryScreen.kt:327-339`；文案 `TraceCopy.kt:72`）；而同一操作的确认弹窗按钮与标题用的是短词 `remove`＝「移除」（`:75,599-601`）。卡片本身已是 `Role.Button` 且带选中语义（`LibraryScreen.kt:279-283`），删除按钮是嵌套可点元素。
- 影响：屏幕阅读器聚焦删除按钮时会朗读一整句后果说明而非「移除参考图」，且该说明与确认弹窗重复；在 XR 无障碍场景下标签过长。
- 建议：删除按钮 `contentDescription` 改用 `copy.removeReference`（「移除」）或新增 `removeReferenceButton`＝「移除这张参考图」；「不删原文件」的说明保留在确认弹窗正文（已有）。

### 15.【低】打印校准页 PNG 的英文说明按字符换行，可能把英文单词从中间截断

- 证据：校准页渲染器的 `wrapText` 逐字符累计、超宽时在当前字符处断行（`calibration/CalibrationSheet.kt:226-240`）；PNG 底部固定绘制中文三步 + 英文三步共六段（`CalibrationSheet.kt:180-198`），英文段如 `CAL_STEP1_BODY`「Choose Actual size / 100% and turn off Fit to page, or the 100 mm box will be scaled.」（`TraceCopy.kt:795`）在 36 px 字号、约 1880 px 行宽下按字符断行，存在单词被拆到两行的风险。仓库内没有渲染出的 sheet PNG（渲染发生在设备/IO 线程），本次未运行渲染，实际成图效果标「待核」。
- 影响：校准页是首用关键实体道具，打印后英文说明若断词难看，且双语同页信息密度高（六段 + 标题 + 刻度），小字号下可读性依赖打印质量。
- 建议：换行改为按词（空格）优先断行、中文按字符；或英文三步只在英文语言环境渲染单语页、中文环境渲染中文页（分享时让用户选语言），降低每页密度；冻结前用 Robolectric/本地 JVM 渲染一张 sheet.png 目检并加入截图资产。

### 16.【低】分享校准页时若 PNG 文件不存在会静默无反应

- 证据：`CalibrationScreen` 的分享回调在渲染成功后调用 `shareCalibrationSheet(context, …)`，该函数开头 `val file = File(context.filesDir, "tracespace/cache/calibration/sheet.png"); if (!file.exists()) return`（`ui/desk/CalibrationScreen.kt:250-253`）；渲染按钮回调是 `controller.renderCalibrationSheet { success -> if (success) shareCalibrationSheet(...) }`（`:132-147`）。
- 影响：正常路径渲染器写同一文件（`CalibrationSheet.kt:200-204`）不会触发；但若渲染成功回调与文件落盘/缓存清理存在竞态，用户点「分享校准页 PNG」后既不弹分享面板也无错误提示，只能再点一次。
- 建议：`shareCalibrationSheet` 返回 Boolean，文件缺失或 `startActivity` 抛异常时显示 `sheetRenderFailed` 横幅（复用现有 `controller.sheetFailed` 通道）；或让 `renderCalibrationSheet` 把目标 File 回传后再分享。

### 17.【低】提交元数据与文档口径漂移：vibelab.yaml 仍写旧测试数与「HUD 外壳」阶段，W1 默认尺寸三处不一致

- 证据：`vibelab.yaml` 的 `version.notes` 写「14 个测试类 102 个 JVM 用例，含 6 个 Roborazzi 截图测试」，`review_notes` 写「当前为开口准星 + 标定 HUD 外壳；三点跟踪运行时与真机……为冻结前必验项」「PASS 26 / WARN 1」；而 `README.md:37,60,76` 已更新为 25 个测试类 185 用例、MR 运行时已接线、`vibelab_check.py` 汇总 PASS 27 · WARN 1。窗口默认尺寸三处口径不一：Manifest meta-data 为 `1120x820`（`app/src/main/AndroidManifest.xml:72-73`，截图夹具同口径 `StoreScreenFixtures.kt:140`）；`ui/TraceApp.kt:32` KDoc 写「1120×680 dp」；`docs/SPEC.md:127` 写「默认 1080×720 dp」。
- 影响：`vibelab.yaml` 是官方 CLI 读取的提交清单，过期的 release notes / review notes 会让审核方看到与仓库现状不符的成熟度描述；尺寸注释漂移不影响运行但会误导后续布局与截图工作。
- 建议：冻结提交前把 `vibelab.yaml` 的 notes/review_notes 同步到 25 类 185 用例、MR 运行时已接线（真机验收仍按 README:38 如实保留）、PASS 27；统一三处尺寸为 Manifest 的 1120×820（或确认产品实际默认后改 Manifest 与截图口径）。

### 18.【低】默认语言硬编码简体中文，无系统语言探测

- 证据：`TraceSessionState.language` 默认 `AppLanguage.ZH_CN`（`core/CoreModel.kt:266,375`）；`state/` 与 `data/` 目录 grep `Locale.getDefault|systemLocale` 无命中；应用提供显眼的「EN / 中」一键切换且即时重组、持久化（`TraceCopy.kt:566-567,736-737`；`TraceDeskRoot.kt:333-339`），校准页 PNG 固定中英双语，商店也有英文库帧。
- 影响：英语用户首屏直接面对中文（但语言按钮在顶栏右侧、带地球图标与目标语言码，切换成本低）；考虑到赛事与 Vibe Lab 面向 PICO 全球生态且物料有英文版，首启默认语言若能跟随系统会更顺。
- 建议：首次启动且用户未手动选过语言时，按 `Locale.getDefault().language`（`en` → EN_US，其余 → ZH_CN）给默认值；用户手动切换后以持久化设置为准。此项与本评审的中文任务口径不冲突，属国际化打磨。

## 4. 重写后的引导文案（中英）

以下文案按「新增首启三步引导 + 关键现有字符串改写 + 新增状态句」组织，可直接落入 `TraceCopy.kt` 双语表（新增键需同时加入 `TraceCopyKeys.ALL` 与两张 map，否则 `TraceCopyCompletenessTest` 失败）。占位符 `{{隐私政策网址}}`、`{{联系邮箱}}`、`{{发行主体}}` 为用户才知道的信息，提交前替换；现有应用隐私反馈通道是公开仓库 Issue（`TraceCopy.kt:679,847`，`https://github.com/Boulea7/tracespace-xr/issues`），如不设邮箱可删除联系行。

### 4.1 新增：首启三步引导卡（建议首次启动显示，设置内可重看）

**中文（ZH_CN）**

- 卡片标题：`三步，把线稿描到真实纸上`
- 卡片副标题：`TraceSpace 临摹台 · 全程离线，图片只保存在这台头显里`
- 第 1 步标题：`① 选一张线稿`
  正文：`内置 16 张原创线稿，点卡片选中即可；也可以用「选择图片」导入相册或 U 盘里的图。GazeDrop 收件箱是本机文件投递目录，不用也没关系。`
- 第 2 步标题：`② 准备纸面`
  正文：`最准的做法是到「校准页」打印 A4 校准格，打印时选「实际大小 100%」。没有打印机也可以：一张 A4 纸、笔记本，或墙面上矩形区域的三个角都能标定。`
- 第 3 步标题：`③ 三点标定，开始描`
  正文：`点「开始标定」进入 MR 舞台，缓慢环顾让头显识别平面；按提示把准星依次对准左上、右上、左下三个角并取点。完成后调透明度、大小和颜色，照着投影描红。`
- 主按钮：`开始选图`（关闭引导并留在图库，聚焦网格）
- 次按钮：`先看校准页`（关闭引导并 `openRoute(DeskRoute.CALIBRATION)`）
- 底部小字：`无账号 · 不联网 · 不收集数据　隐私政策：{{隐私政策网址}}　反馈：{{联系邮箱}}`

**English (EN_US)**

- Card title: `Trace your line art onto real paper in 3 steps`
- Card subtitle: `TraceSpace Tracing Desk · fully offline; your images stay on this headset`
- Step 1 title: `1. Pick a reference`
  Body: `Choose from 16 built-in original line arts by tapping a card, or import your own image from Photos or a USB drive with Choose image. GazeDrop inbox is just a local file-drop folder — you can ignore it.`
- Step 2 title: `2. Prepare a surface`
  Body: `For best accuracy, open the Sheet tab and print the A4 calibration sheet at Actual size / 100%. No printer? Any A4 sheet, notebook, or three corners of a rectangular area on a wall works.`
- Step 3 title: `3. Calibrate and trace`
  Body: `Tap Start calibration to enter the MR stage and look around slowly so the headset finds the plane. Aim the reticle at the top-left, top-right and bottom-left corners in turn and mark each. Then adjust opacity, size and color and trace over the projection.`
- Primary button: `Start picking`
- Secondary button: `View calibration sheet`
- Footer: `No account · no network · no data collection　Privacy: {{隐私政策网址}}　Contact: {{联系邮箱}}`

### 4.2 关键现有文案改写对照表

| 键（`TraceCopy.kt` 行） | 建议中文 | Suggested English |
| --- | --- | --- |
| `READY_HINT`（:619 / :789，图库底部状态条） | 第 1 步：点选一张线稿，准备好纸面后点「开始标定」；要精确尺寸，先到「校准页」打印 A4 校准格。 | Step 1: pick a line art and prepare your paper, then tap Start calibration. For an exact size, print the A4 sheet from the Calibration tab first. |
| `PERMISSION_EXPLAIN`（:613 / :783，当前无调用，问题 2） | 标定需要「空间数据」权限：头显用它识别纸面 / 墙面的平面和头部位置，才能把线稿对齐到真实尺寸。应用不读取相机画面，图片不会离开头显。 | Calibration needs Spatial Data permission so the headset can detect paper/wall planes and your head pose and align the art to real size. The app never reads camera frames; images stay on the headset. |
| `PERMISSION_DENIED`（:614 / :784） | 未授予「空间数据」权限，无法标定。请在系统设置中允许该权限，返回后点「重试」。 | Spatial Data permission is required for calibration. Allow it in system settings, then return and tap Retry. |
| `NAV_CALIBRATION` 英文（:730） | 中文「校准页」保留 | `Sheet` 改为 `Calibration`（或 `Calib. sheet`） |
| `CAL_SHEET_INTRO`（:623 / :793） | 打印一张 A4 校准格，投影就能对齐到精确的 100 mm 方框；打印请选「实际大小 / 100%」。不打印也可以：任意 A4 纸、笔记本的三个角，或墙面上矩形区域的三个角都能标定。校准格四角都有 L 标记，标定只取左上、右上、左下，右下角仅用于核对。 | Print an A4 calibration sheet to align the projection to the exact 100 mm box; choose Actual size / 100% when printing. No printer? Any A4 sheet, notebook, or three corners of a rectangular wall area work. The sheet has four L marks; calibration uses top-left, top-right and bottom-left — the bottom-right mark is only for checking. |
| `CAL_STEP3_BODY`（:629 / :799） | 标定依次取方框的左上、右上、左下三个 L 形角标（右下角 L 不用取）；三个角必须在同一平面（同一张纸或同一面墙）。用普通纸或墙面时，对准矩形的三个物理角即可。 | Mark the top-left, top-right and bottom-left L marks in order (the bottom-right L is not used). All three must lie on one plane — one sheet or one wall. With plain paper or a wall, aim at the three physical corners of the rectangle. |
| `SHEET_PREVIEW_DESC`（:640 / :808） | A4 校准格预览：100 mm 方框、四角 L 标记（标定取左上、右上、左下）、10 mm 网格与 0–100 mm 刻度 | A4 sheet preview: 100 mm box, four L marks (calibration uses top-left, top-right, bottom-left), 10 mm grid and 0–100 mm ruler |
| `STAGE_HUD_SUBTITLE`（:681 / :849） | 缓慢环顾，让头显识别纸面或墙面；然后按提示把准星依次对准矩形的三个角——打印页上的 L 角，或纸张 / 墙面的物理角。 | Look around slowly so the headset recognizes the paper or wall. Then follow the prompts and aim the reticle at three corners of the rectangle — the L marks on the printed sheet or the physical corners of paper or wall. |
| `cornerProgress`（:220-224，问题 3） | 标定中按 1 基显示：`角点 1/3`（左上）、`角点 2/3`（右上）、`角点 3/3`（左下）；完成态 `角点 3/3` | `Corner 1/3` (top-left), `Corner 2/3` (top-right), `Corner 3/3` (bottom-left); `Corner 3/3` when done |
| `STAGE_MARK_HINT`（:690 / :858，问题 5） | 对准角点后，用手柄射线点「立即取点」（或捏合 / 扳机）；也可启动 3 秒倒计时，留出转头时间。键盘：Space / Enter 取点，H 隐藏，L 锁定，R 重标，Esc 退出。 | Aim at a corner, then point the controller ray at Mark now and press trigger / pinch; or start the 3-second countdown to give yourself time. Keyboard: Space / Enter mark, H hide, L lock, R recalibrate, Esc exit. |
| `TraceStatusKey.CALIB_DONE` 句（:265-267，问题 6） | 标定完成。请核对投影线稿与纸面 100 mm 方框是否重合：偏大 / 偏小用「大小」微调；两条边不平行请「重新标定」。 | Calibration complete. Check that the projected art lines up with the 100 mm box on the sheet: use Scale to fix size, or Recalibrate if the edges are not parallel. |
| `PICK_GAZEDROP_DESC`（:587 / :757，问题 11-12） | 打开系统文件选择器，可进入 Download/GazeDrop 收件目录选图 | Open the system file picker; you can choose images from the Download/GazeDrop inbox folder |
| `ABOUT_LICENSE_BODY`（:666 / :834，问题 12） | 产品代码与 16 张原创线稿为 Apache-2.0；标定算法参考 MIT 许可的开源实现；PICO Spatial SDK 适用其专有许可。完整声明见仓库 ASSET_CREDITS.md 与 THIRD_PARTY_NOTICES.md。 | Product code and the 16 original line arts are Apache-2.0; the calibration approach follows an MIT-licensed open-source reference; the PICO Spatial SDK is under its proprietary license. Full notices: ASSET_CREDITS.md and THIRD_PARTY_NOTICES.md in the repository. |
| 详情图 caption（`tools/make_detail_series.py:241`，问题 7） | 标定中：依次对准三个角（图示第 2 点 · 右上角） | Calibrating: corner 2 of 3 · top-right |

计数格式的代码配套调整：`TraceCopy.cornerProgress` 目前直接插值 0 基 `cornerIndex`；建议把显示参数改为「当前是第几个角（1 基）」，即在 `PaperStageScreen.kt:259-262,342` 与 `ConsoleWindow.kt:154-161,277` 计算进度时，标定中传 `calibrationStep.cornerIndex + 1`、完成态传 `3`，函数体保持「角点 $n/3」。控制台 `CornerGuide` 圆点图（`ConsoleWindow.kt:482-494`）的「已完成 / 当前 / 未到」语义不变，与新文字计数正好一致。

### 4.3 建议新增的文案键

- `onboardingReplay`：中文「重新查看使用引导」／English `Replay the quick guide`（放入设置页「关于」分组上方）。
- `permissionRationaleTitle`：中文「为什么需要空间数据权限？」／English `Why Spatial Data permission?`（权限说明卡标题，正文用 §4.2 的 `PERMISSION_EXPLAIN`）。
- `calibDoneHint`（标定完成后常驻自检句，即 §4.2 改写后的 `CALIB_DONE` 长句；若希望状态条保持短句，可把短句留给 live region、长句作为 Stage 已标定态卡片内的提示行）。
- 首启引导 12 个键（标题 / 副标题 / 三步标题与正文 / 两个按钮 / 页脚），文案见 §4.1；页脚中的 `{{隐私政策网址}}`、`{{联系邮箱}}`、`{{发行主体}}` 由发行方在冻结前替换，若沿用 GitHub Issues 反馈通道可删去联系邮箱占位。

### 4.4 落地与验证建议

1. 文案改动集中在 `TraceCopy.kt` 两张 map 与 `status()` 参数化分支；新增键必须加入 `TraceCopyKeys.ALL`，并运行 `./gradlew --offline testDebugUnitTest`（本机 JDK 21 路径见 `README.md:64-76`）确认 `TraceCopyCompletenessTest` 与 185 个既有用例不回归。
2. 首启引导需要一个持久化「已看过」标记：可在 `core/Store.kt` 的 settings JSON 增加 `onboardingSeen` 字段并在 `Codec.kt` 以默认 `false` 兼容旧档（与现有坏档/字段兼容策略一致）；引导卡用 Compose 覆盖层实现，语言切换即时重组，不要像早期模态那样锁死语言按钮。
3. 文案与计数改完后重录商店帧：`./gradlew --no-daemon :app:recordStoreScreens` 回拷 `store/screens/`（含新增的 EN Stage 两帧与引导帧），再用 `~/Developer/Personal/vibelab-starter/.venv/bin/python tools/make_detail_series.py` 重生成 detail-2..7；逐张目检计数与按钮完整性。
4. 手势类文案（捏合 / 扳机直接取点）在真机验收（`README.md:38` 清单）通过前，只描述「点 HUD 按钮」这一当前已接线路径；直接扳机 / 裸手取点确认后再更新 `STAGE_MARK_HINT`。

## 5. 修复优先级与待核项

- **提交前 P0（低成本、直接影响评审第一印象）**：问题 3 角点计数 1 基化；问题 2 接上已存在的权限说明文案；问题 7 重录 Stage 帧并重生成 detail-4；问题 17 同步 vibelab.yaml 测试数与进度口径。
- **首用体验 P1**：问题 1 首启三步引导卡 + 重看入口；问题 4 纸面 / L 角 / 墙面衔接文案与预览标注；问题 6 标定后精度自检句；问题 5 舞台提示改为 VR 主路径。
- **打磨 P2**：问题 8-16、18（命名统一、英文 Tab、W2 权限动作、GazeDrop 解释、术语润色、删除按钮语义、sheet 换行、分享静默、语言探测）。
- **待核（本次只读评审未验证）**：GazeDrop 的公开产品定义与官方说明（本地仅能确认其为同作者文件投递应用 `Boulea7/gazedrop-xr` 与 `Download/GazeDrop` 目录约定）；PICO Space Pro 真机上捏合 / 扳机 / 裸手取点与平面识别、100 mm 精度（`README.md:38` 自述未验收）；校准页 PNG 双语英文换行的实际打印效果（仓库无渲染产物）；英文 Tab 改为 `Calibration` 后在大字号设置下的宽度表现（截图测试可覆盖）。

> 本报告全部结论来自被评仓库当前磁盘文件与仓库内截图/物料，关键结论已标注文件路径与行号；未运行应用、未使用 adb、未修改被评仓库文件。
