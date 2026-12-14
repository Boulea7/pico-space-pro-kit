# 临摹台（TraceSpace）与描图台（Tracing Table）对比与取舍

> 归并说明（任务 T34，2026-12-04）：本文由泳道三份只读评审的综合取舍稿脱敏迁入主干 `docs/reviews/`。原文中的本机绝对路径、私有备料目录与多代理协作分工已移除，本地审计副本与备料位置以 `<...>` 占位表示（内部位置见私有笔记）；技术结论、文件级锚点与移植清单保持原样。本文是评审与移植规格，不代表移植已执行；供体代码/文案迁入前必须核对许可证与署名（迭代待核 V5，关联 T12）。

- 成文日期：2026-12-04
- 依据：三份只读评审——产品与用户价值视角、技术与可靠性视角、参赛与上架视角。评审均未修改文件、未构建、未运行 adb。
- 对象 A：TraceSpace 临摹台（独立供体仓，本地只读审计副本；公开包名 `io.github.boulea7.tracespace`）。
- 对象 B：描图台 Tracing Table，即本仓 [`examples/tracing-table/`](../../examples/tracing-table/README.md)（包名 `dev.spacepro.tracing`）；B 的国区商店备料在本机私有备料目录（脱敏后以 `<private-store-prep>/tracing-table` 表示）。
- 口径：本文只综合三份评审已给出的事实，不补评审外的新事实；评审之间数字或判断不一致处，在第三节逐条写明。传入的技术评审文本在准星像素断言处截断、参赛评审文本在三维度论证处截断，截断部分不推测、不补写。

## 一、一句话结论（推荐方案）

**以 B「描图台 Tracing Table」为唯一参赛与国区上架底版；A「临摹台 TraceSpace」停止独立参赛，转为产品功能与素材供体。把 A 的 16 张原创线稿、中英双语、W2 独立控制台、锁定/五色/线稿增强、原子持久化、无障碍设置和赛事工程化，按第四节清单迁入 B。移植属于本仓 `examples/tracing-table` 的示例应用任务（KIT_BACKLOG T11/T12 等，分区 C），按仓库贡献流程与单一写入者规则执行；文档与评审侧只产出规格。**

一句话理由：今天（12-04）只有 B 的「PICO 跟踪 → 三点标定 → 米制投影 → 沿纸描图」核心闭环在代码里真实连通，并有设备测试、0.1.1 候选包和成套可审计的国区素材；A 的产品广度明显更强，但核心 MR 运行时零接线、零真机记录，而距 12-19 提交倒排只剩 15 天。把 A 的成熟产品层搬进已验证的 B，比把 B 的硬内核在 A 里重新接线再补真机，风险更小、工期更可控。

## 二、对比表

### 表 1：产品与功能

| 维度 | A 临摹台 TraceSpace | B 描图台 Tracing Table | 谁占优 |
| --- | --- | --- | --- |
| 当前总体状态 | 产品外壳与领域核心完整，但进 Stage 后取不到点、看不到投影，主路径在当前构建中断 | 小而端到端跑通真实 MR 临摹；首窗默认选中内置银杏，只有「选择图片/标定纸面」两个主按钮 | B（今天可演示） |
| 核心 MR 闭环 | `app/src/main/kotlin` 全量 grep 不到 PlaneTrackingManager/HMDTrackingProvider/SpatialView/AttachmentPanel 调用（仅注释）；`ui/stage/PaperStageScreen.kt` 只有屏幕空间 2D 准星和「打开控制台/退出」两按钮；`TraceSessionController.kt:305` 注释自承标定回调「下一阶段接线」 | `TraceTracking.kt`（295 行）真实接 PlaneTrackingManager（订阅+3.5s loadAllAnchors 快照+竞争处理+进程级 Mutex）与 HMDTrackingProvider（50ms 循环、300ms 头姿新鲜度）；`TraceGeometry.kt` 三点 PaperFrame；`TraceScene.kt`（305 行）SpatialView 加三个 AttachmentPanel 米制叠加 | B（决定性） |
| 三点标定 | `core/CalibrationMachine.kt` 五类拒绝/重试/失效状态机且有单测；但 `CalibrationStepAdvanced` 等 TraceIntent 事件生产代码无人派发，Stage 无倒计时取点控件 | 每次 3 秒倒计时取点三次（左上/右上/左下）；跨平面、边距 2cm–3m、直角偏斜 0.42、1mm 漂移、索引三角形覆盖校验全部在运行时生效，失败即拒绝或撤层 | B（可运行） |
| 准星与场景渲染 | 120dp Compose Canvas 自绘 2D 准星，不是头部射线命中的 3D 面板；注释自述真实运行时接入前不渲染图层叠加 | `TraceReticle.kt` 正式双色开口准星：整体 8mm、中心留空 3.6mm；纸面按 frame 米制 Transform 放置、法线抬 1mm 防 z-fight、旋转保比例拟合（fittedPixelMeters）、几何无效立即 enabled=false；HUD 相机锚定 `(0,-0.31,-1.35)`，失败回退固定坐标实体 | B |
| 内置线稿 | 16 张程序化原创线稿：`ui/art/BundledLineArt.kt`（502 行）加 `core/Library.kt` 权威目录、分类与选中态，有 BundledLibraryTest | 仅 1 张内置银杏：`res/drawable/calibration_leaf.xml` 与 `calibration/ginkgo.svg` 同构（100mm 方框+四角 L+刻度） | A |
| 选图与导入 | SAF 选图（含 U 盘）、VIEW/SEND 分享、GazeDrop 收件箱入口（`ui/desk/LibraryScreen.kt:117`）；长边 2048 真实解码校验、复制 filesDir 私有副本、缩略图、坏图回滚（`data/ReferenceImporter.kt`） | ACTION_OPEN_DOCUMENT 系统选图；`ReferenceImage.kt` 用 ImageDecoder（2048/sRGB/软件分配）；persistable URI 记忆上次选图，分享 URI 仅本次；不复制私有目录 | A |
| 校准页与母版 | `calibration/CalibrationSheet.kt` 实时渲染 A4 300dpi（2480×3508，100mm=1181px 有 CalibrationSheetSpecTest 锁定），经 FileProvider 分享 | `calibration/ginkgo.svg` 为 100×100mm 带刻度母版，配 `calibration/prepare_reference.py`；无应用内校准页生成 | A（B 母版可并入） |
| 调节控制台 | W1 图库台加 W2 独立第二窗 `ui/console/ConsoleWindow.kt`（497 行，固定 id `tracespace_console`，620×720，最小宽 480 滚动）：透明度/大小/旋转滑块加步进，键盘 ±1°、Shift±5°；状态跨窗共享 | 仅 W1 单 Planar 窗（680×480）加 Stage HUD；透明度/大小/旋转（1° 微调、保持比例）；调节态是 Stage 内 remember 本地态，不持久；滑块语义反向（默认 alpha .62 却显示 38%，`TraceControls.kt:206`） | A |
| 锁定/着色/增强 | 锁定全套：`core/SessionReducer.kt` 锁定守卫（锁定后仅隐藏/解锁可用）+控件禁用+琥珀横幅+H/L 键；五色板；`core/LineArt.kt` Rec.601 亮度阈值、增强曲线、Sobel、五色端点 | 无锁定、无五色着色、无线稿增强；双方都无镜像翻转，都只有 ±180° 旋转 | A |
| 快捷键与无障碍 | H 隐藏、L 锁定、R 重标 3 秒二次确认、←/→ 旋转、Shift±5°、Esc；设置含实底面板/大字号/减少动效/触觉与代码合成提示音（`ui/desk/SettingsScreen.kt`、`spatial/SpatialHapticFeedback.kt`、`spatial/SpatialAudioCuePlayer.kt`，可关）；热区 ≥60dp | 基础按钮与倒计时交互；未见专项无障碍设置或快捷键体系 | A |
| 语言 | 中英即时切换：`i18n/TraceCopy.kt` 857 行，TraceCopyCompletenessTest 锁键齐全 | 7 个源文件文案全部硬编码简体中文；`res/values/strings.xml` 与 `res/values-zh/strings.xml` 仅 app_name，无 values-en | A |
| 持久化与统计 | `core/Store.kt` 原子 tmp→fsync→rename、.bak 轮转、`*.corrupt-<ts>` 隔离、迁移链；`core/Codec.kt` schemaVersion=1；`data/TraceAppContainer.kt` 单线程 IO 串行加载/保存 settings·library·profiles·practice 四 JSON；`core/Profile.kt`+`AnchorCodec.kt` 锚点恢复、`Practice.kt` 练习统计均有单测，但 Controller/UI 未调用 | 仅 SharedPreferences 记上次选图 URI；Stage 停止即 `tracker.reset()`（`TracingApp.kt:161`）；无标定 profile、无跨会话恢复、无练习统计 | A 架构完整（部分未接线） |
| 权限与隐私 | Manifest 仅声明 `com.picovr.permission.SPATIAL_DATA` 加 FileProvider（注释说明不读相机帧），无 INTERNET/相机/麦克风/全量存储/位置；LaunchActivity 统一请求并在拒绝后引导系统设置；根 `PRIVACY.md` 与 `docs/PRIVACY.md` 中英双语，应用内有隐私页 | Manifest 仅 SPATIAL_DATA 加 VIEW/SEND image/* intent-filter 加 R1001 图标 meta，无 INTERNET/相机/麦克风/存储；已有隐私政策草案，运营主体/邮箱/公开 URL/适龄留待本人填 | 平（权限都干净；A 隐私成文更完整） |

### 表 2：技术、测试、素材、真机与赛道

| 维度 | A 临摹台 TraceSpace | B 描图台 Tracing Table | 谁占优 |
| --- | --- | --- | --- |
| 代码与测试规模 | main Kotlin 约 9.1k 行、38 个 Kotlin 文件；JVM 测试 13 类约 96 用例（README 口径），或 test-results XML 14 类 102 用例全绿（今日 06:32 时间戳）；Roborazzi+Robolectric 截图测试产出 6 张真实 Compose 帧；tools/ Python 66 个 unittest 通过；无 app/src/androidTest | main Kotlin 约 1.3–1.7k 行、7 个核心文件约 1341 行；JVM 3 类 14 用例全绿（TraceGeometry 9、TraceReticle 3、TraceSceneGeometry 2，XML 今日 02:31）；`app/src/androidTest/.../TracingDeviceTest.kt` 2 例设备测试（自定义 QuietTestRunner，不注册空间窗口、不启动传感器），androidTest APK 已构建 | A 测试面厚；B 独有设备像素测试 |
| 构建产物与 CI | `app/build/outputs/apk` 下有 app-debug.apk 与 app-release-unsigned.apk；`.github/workflows/ci.yml` 用 JDK17 跑 assembleRelease、vibelab_check.py、Python unittest 并上传 APK；git 无 remote，本地提交数评审口径为 8 或 9 个，CI 从未云端运行 | `app-debug.apk` 31,382,913 字节（12-04 02:31）与 app-debug-androidTest.apk 均已构建；候选 versionName 0.1.1、versionCode 2；位于本仓 `examples/tracing-table/`，由示例应用分区维护 | B 产物与送审候选直接对应 |
| 国区商店素材 | `store/` 有 detail-1..7 与 detail-mr-tracing.jpg（均 2560×1440）、宽幅海报、1024 方海报、icon-1024；R1001 三层图标加 SDF 掩码 meta 与工具链；`store/screens/real-*.png` 六张为 JVM 渲染的真实 Compose 内容树帧；`store/detail-1.jpg` 等是 Pillow 程序合成 MR 图，左上角常驻「示意·合成演示，非真机截图 / synthetic composite, not a device capture」徽标，来源登记 `store/source/PAPER_SOURCES.md` | 本机私有备料目录 `<private-store-prep>/tracing-table/` 含 `商店字段.md`（中英展示名/简介/介绍/关键词/Release notes/审核备注；包名 dev.spacepro.tracing；APK SHA-256 前缀 8016ee61b5bd；本地调试签名）、`隐私政策草案.md`、`审核复现与本人待填.md`（5 步审核复现）；详情图 5 张 2560×1440（01 选图/02 三角标定/03 调节/04 权限拒绝取自 0.1.1 正式 APK 离屏渲染；05 为正式游标在合成亮纸 248,246,240 与暗纸 24,26,27 上的真实绘制并标注「合成」）；宽幅+方海报各 1（原创 Blender 铅笔与 paper.svg，`artwork/pencil.py`、`artwork/render_icon.py`、`artwork/README.md` 可复现，MIT）；1024 平面图标加 R1001 三层 PNG；上级 `交付清单.md` 列 25 个媒体文件，`来源与核验/素材来源与SHA256.json` 逐文件登记路径、裁框、SHA-256、字节数、尺寸 | B 已到可提交形态且台账可审计；A 物料工业化程度高但核心 MR 图仍是合成 |
| 赛事工程化 | 根目录 `vibelab.yaml`（描述首行赛事前缀、官方标签枚举 education、ai_tool/ai_model 如实填写）；`docs/VIBELAB_RULES.md` 第 446–499 行逐条核对官方赛规 PDF 的三赛道/四作品类型/材料清单/奖项金额；`tools/vibelab_check.py` 汇总 PASS 21·WARN 0·FAIL 0（含 release APK zipalign 与 16KB ELF 对齐）；README 按对齐 2026-12-19 的 Day1–10 倒排 | `examples/tracing-table` 目录内无 vibelab.yaml、无赛事清单、无专属 CI；赛事配置为零 | A 明显占优；以 B 参赛必须补这套 |
| 真机验证 | 无 androidTest；QA 工作区 `<private-qa-workspace>` 全工作区检索无 `io.github.boulea7.tracespace` 的 APK/安装/验收记录（仅社区试玩 kit 源码快照含作者署名 boulea7）；README 未勾选项明确真实跟踪运行时、米制叠加、真机联调、100mm 尺测、30 分钟 soak 未做 | 有设备测试源码与已构建的 androidTest APK，但三份评审未给出 androidTest 在真机执行通过的结果记录；README 明确纸面精度须用最终包和实体纸尺测、合成图不承诺精度；详情图 01–04 也是离屏渲染，交付清单不承诺物理设备端到端验收 | 两者都缺真机 MR 端到端证据；B 距闭环最近 |
| 同源关系 | `third_party/tracing-kernel/` 是 B 仓 commit 564f960 的 MIT 原样快照（`THIRD_PARTY_NOTICES.md` 登记），且不参与 Gradle 编译（README:93）；冻结常量（边限 2cm–3m、头姿 300ms、漂移 1mm、直角 0.42）、Jade `#1B6458`、Frost `#CCDFEAE5`、556dp HUD 完全对齐；SPEC 本就规划把该内核最小补丁产品化，集成里程碑 Day6–10（12-05 起）未到 | 内核上游本体，TraceTracking/TraceGeometry/TraceScene/TraceReticle 持续在本仓维护；射线相交编译自相邻 `examples/spatial-measure/.../Geometry.kt`（nearestSurfaceHit/PlanePatch/SurfaceHit，索引三角形 Möller–Trumbore） | 合并是把同源代码归位，不是跨技术栈融合 |
| 赛道与分票风险 | 已按 PICO Space Program 定向打造：赛规核对、赛事配置、checker、CI、赛事方海报、12-19 倒排齐备；但评委安装可体验版本后走不到投影，最能体现空间特性的 hook 不可演示 | 国区上架包与审核复现文档先行，核心玩法可现场演示；缺赛事配置与英文 | 两款同类必须合并为一个作品、只报一条赛道；推荐 B 为体、A 为用 |

## 三、推荐方案与理由

### 3.1 推荐：以 B 为唯一底版，A 转为供体

1. **不可替代的核心闭环只在 B 里真实存在。** 临摹类应用的价值链是「选图 → 标定纸面 → 米制投影 → 沿纸描图 → 隐藏检查」。B 的代码路径贯通 PICO PlaneTracking/HMDTracking → 三点 PaperFrame 几何 → SpatialView/AttachmentPanel 渲染，并有严格失效语义（平面非 RUNNING、头姿超过 300ms、位姿非有限、锚点移除、覆盖脱离、基准变动超过 1mm 都清除旧叠加）。产品评审给出的首启路径是：默认银杏选中、无账号、授权后进 Stage，缓慢环顾识别平面，三次 3 秒倒计时取点；纸已备好时约 1 分钟内出现按真实米制对齐的半透明投影。A 当前 APK 能选图、看校准页、拖 W2，但进 Stage 后没有取点控件、没有跟踪与叠加，「第一次打开 30 秒内完成一次临摹」对 A 不成立。
2. **B 已到送审素材形态，缺口是用户侧事项而非代码重写。** 私有备料包 `<private-store-prep>/tracing-table/` 中的商店字段、隐私草案、五步审核复现、5 张详情图、海报、图标和 SHA256 台账成套；待办是发行主体、公开 HTTPS 隐私 URL、长期签名（现候选为本地调试签名）和真机复验。这些事项无论以谁为底都要做，而 B 的材料已经按 0.1.1 候选包的真实 SHA 和离屏帧建立台账，换底会让台账作废重来。
3. **工期账偏向 B 为底。** 今天 2026-12-04，赛事提交倒排 2026-12-19，剩 15 天。A 的 SPEC 把 Stage 运行时、尺测、soak 排在 Day6–10（12-05 起），即以 A 为底意味着先做全项目最硬、最依赖真机的一段：把 B 内核接进 A 的 Controller/Reducer、派发当前不存在的标定事件、新建 androidTest、真机联调、30 分钟 soak，再替换合成截图。以 B 为底，第四节清单里的 A 功能大多是成熟 Kotlin 代码的搬运与适配（图库是 VectorDrawable→Bitmap 适配、文案是抽串加 values-en、控制台是加第二个 Planar 窗），可以增量提交、逐项测试，不动已验证的跟踪内核。
4. **同源让合并成本低。** A  vendored 的内核快照就是 B 的 commit 564f960，常量、色板、HUD 尺寸一致；A 的 SPEC 本来就规划产品化这个内核。把 A 的产品层搬进 B，是把同一血统的外围补齐；反向则要在 A 里重新接一遍 B 已经接好的运行时。
5. **同源与维护边界。** B 是本仓 `examples/tracing-table/` 下的示例应用，按仓库分区由示例应用维护者迭代（KIT_BACKLOG T09–T12 等）。以 B 为底后，移植的代码改动走该示例的正常贡献流程与单一写入者规则；供体仓只用于整理可搬运代码与移植规格（本文件即规格之一），不在文档分区直接改示例代码。
6. **参赛与商店只能主推一款。** 保留 B 的包名 `dev.spacepro.tracing`、0.1.1/versionCode 2 和已登记的 APK SHA，国区材料与审核复现文档继续有效；A 的赛事配置（vibelab.yaml、赛规核对、CI、checker）作为资产移植到 B 目录或由用户决定在哪个仓提交赛事材料。

### 3.2 为什么不选「以 A 为底」

1. **A 的决定性缺口是全项目最硬的一段，没有捷径。** 运行时零接线意味着要把 B 的 TraceTracking/TraceGeometry/TraceScene/TraceReticle 接进 A 的 Stage：新建 StageRuntime 50ms 循环，向 `TraceSessionController` 补 MarkCorner/倒计时 intent，把事件桥到 `CalibrationMachine`，用世界 AttachmentPanel 准星替换 `PaperStageScreen` 的屏幕 Canvas 准星；A 还没有 `app/src/androidTest`，设备像素验收要从零建立。
2. **时间与证据不站在 A 一边。** A 的集成里程碑自己排在 Day6–10（12-05 起），其后还要真机尺测、30 分钟 soak、用真实 MR 截图替换带徽标的合成图。技术评审的测试 XML 全绿集中在 JVM 层；QA 工作区没有 A 的 APK 安装或验收记录。
3. **换底会作废 B 的送审台账。** `商店字段.md` 的包名 `dev.spacepro.tracing`、versionCode 2、APK SHA-256 前缀 `8016ee61b5bd`，五张详情图的裁框与 `素材来源与SHA256.json` 都对应 B 的 0.1.1 候选包和本地调试签名。若以 A 为底，商店字段、哈希台账、详情图、隐私语义都要重做。
4. **A 的优势不会因以 B 为底而丢失。** 16 张线稿、中英双语、W2 控制台、锁定、五色、增强、Store 持久化、无障碍设置、vibelab 赛事配置全部有文件和测试，按第四节搬运即可。反过来，B 的运行时闭环无法从 A 现有代码获得——A 里只有一份不参与 Gradle 编译的内核快照。
5. **参赛评审的双面判断要原样保留。** 该评审明确：「论今天能否安装、演示核心玩法、提交商店：B 更强，且是两者中唯一核心闭环在代码里真实存在的作品」；同时明确「论参赛综合竞争力与上架后产品力：A 更强」，因为 A 是唯一按 PICO Space Program 定向打造的作品，三维度（创意、完成度、空间特性）储备更厚。本推荐不是否定 A 的产品力，而是用 B 的闭环承载 A 的产品层，在 12-19 窗口内拿到两者的并集。

### 3.3 三份评审的口径差异与矛盾

1. **A 的测试类与用例数。** 产品评审引 README:61,77 称 13 个测试类约 96 用例；技术评审据 `A/app/build/test-results/TEST-*.xml`（XML 时间戳今日 06:32，全部 0 failure）称 14 个测试类 102 用例；参赛评审称 13 个 JVM 测试类（README 称 96 用例）外加 Roborazzi+Robolectric 的 `StoreScreenScreenshotTest`。可核对的口径是：13 个纯 JVM 测试类加 1 个截图测试类共 14 个类；用例数差异可能来自截图参数化或 README 数字未更新。移植或提交前应在 A 仓重跑测试，以 XML 实际数为准。B 的数字三份一致：JVM 14 用例（TraceGeometry 9、TraceReticle 3、TraceSceneGeometry 2）加 androidTest 2 例，合计 16 个 @Test。
2. **A 的本地提交数。** 技术评审称 9 个本地提交；参赛评审称仅本地 8 个提交、工作区干净未 push。两者都确认无 remote、未推送。本文未执行 git 核对；执行者可在供体仓用 `git -C <traceSpace-donor-repo> log --oneline | wc -l` 当场确认（`<traceSpace-donor-repo>` 为本地只读审计副本占位），并按其 README 未勾项决定是否推送 GitHub、冻结 40 位 SHA。
3. **代码行数。** A 有「main Kotlin 约 9060 行」与「约 9.1k 行、38 个 Kotlin 文件」两种说法，基本一致。B 有「main Kotlin 约 1424 行」与「约 1.7k 行、7 个文件约 1341 行」两种说法，差异应来自统计范围（7 个核心文件 vs 全部 main Kotlin、是否含测试），不影响取舍。
4. **结论侧重不同但不冲突。** 产品评审与参赛评审的「今天可演示、可提交」判断都指向 B；参赛评审同时认为补齐缺口后 A 的长期产品力更强。这是时间尺度差异：12-19 参赛窗口内 B 的确定性最高；上架后的长期竞争 A 的功能形态更完整。推荐方案就是把两个判断合并：B 的已验证闭环加 A 的完整产品层。
5. **传入文本的截断。** 技术评审在 `TracingDeviceTest` 像素断言处止于「对比比≥4.5」（前文完整给出的阈值有：中心 64px 半径即 40px/mm 下 1.6mm 等于底色、clearPixels>12000、对比比≥4.5）；参赛评审在空间特性论证处止于「头瞄/裸手/手柄/键盘等价通道、中」。本文不引用截断之后可能存在的内容。

### 3.4 无论选谁都要补的共同缺口

- **真机 MR 端到端验收**：实体纸张上的三点标定精度尺测（B README 自己要求）、30 分钟 soak、平面/头姿丢失与恢复、亮暗纸准星实际可见性；有真机帧后替换或继续如实标注合成素材（A 的 detail-1 徽标不能在无真机证据时摘掉）。
- **国区上架本人待办**：发行主体、公开 HTTPS 隐私政策 URL、长期签名证书（替换本地调试签名）、审核复现所需账号与环境。
- **赛事确认**：按 `docs/VIBELAB_RULES.md` 第 446–499 行核对的三赛道/四作品类型，最终确认本作品报哪条赛道、哪种作品类型；`vibelab.yaml` 的描述前缀与标签随底版包名调整。
- **仓库关系处置**：确定 A 仓是归档为只读供体，还是保留实验分支；两款同类作品不能再并行各做一款，否则重复开发和互相分票继续存在。

## 四、可移植清单

说明：以下条目全部来自三份评审已点名的文件与素材，不新增评审外的功能承诺。方向一（4.1）是推荐路线：把 A 的产品层搬进 B，由 `examples/tracing-table` 的维护者按分区任务执行。方向二（4.2）是备选路线：若最终决定以 A 为底，则把 B 的运行时搬进 A。每条都写清来源和落点。

### 4.1 从 A 移植到 B（推荐执行路线）

| # | 移植内容 | 来源（文件或素材） | 落到 B 的位置与注意 |
| --- | --- | --- | --- |
| 1 | 16 张原创程序化线稿、图库目录/分类/选中态 | A：`app/src/main/kotlin/io/github/boulea7/tracespace/ui/art/BundledLineArt.kt`（502 行）、`core/Library.kt`、`BundledLibraryTest` | 适配 B 现有内置图模式：B 的 `app/src/main/res/drawable/calibration_leaf.xml` 与 `calibration/ginkgo.svg` 是绘成 900px bitmap 使用的；把 A 矢量线稿经 VectorDrawable→Bitmap 接入 `ReferenceImage.kt`/`TracingApp.kt` 的参考图列表，替换单一银杏；同步登记 ASSET_CREDITS 与许可 |
| 2 | 选图导入增强：SAF/U盘/分享/GazeDrop、2048 真实解码校验、私有副本、缩略图、坏图回滚 | A：`data/ReferenceImporter.kt`、`platform/LaunchActivity.kt`（VIEW/SEND）、`ui/desk/LibraryScreen.kt:117`（GazeDrop 入口） | 并入 B 的 `ReferenceImage.kt` 与 `TracingApp.kt` 选图窗；保留 B 现有的 persistable URI 记忆上次选图语义；复制到 filesDir 私有副本可避免文档授权失效；注意区分持久授权 URI 与仅本次的分享 URI |
| 3 | 中英双语框架与全部文案 | A：`i18n/TraceCopy.kt`（857 行）、`TraceCopyCompletenessTest`；B 现状 `res/values/strings.xml` 与 `res/values-zh/strings.xml` 仅 app_name，7 个源文件硬编码中文，无 values-en | 先把 B 的 `TracingApp.kt`、`TraceControls.kt` 等硬编码串抽入 strings 并建 `values-en`；语言切换可先跟随系统，再补 A 式应用内即时切换；键齐全测试一并搬迁 |
| 4 | W2 独立控制台与进程级共享状态 | A：`ui/console/ConsoleWindow.kt`（497 行，固定 id `tracespace_console`，620×720，幂等开关）、`state/TraceSessionController.kt`（进程级 StateFlow 加纯 reducer）、`core/SessionReducer.kt` | 在 B 的 Planar 窗体系内新增固定 id 第二窗；把 `TraceControls.kt`/`TracingApp.kt` 中 Stage HUD 的 remember 透明度/大小/旋转提升为进程共享状态，W1/W2/Stage 共用；顺手修正反向透明度语义（`TraceControls.kt:206`：默认 alpha .62 却显示 38%），改为直观的「不透明度 %」 |
| 5 | 锁定、五色着色、线稿增强与快捷键 | A：`core/SessionReducer.kt`（锁定守卫）、`ui/console/ConsoleWindow.kt`（控件禁用加琥珀横幅）、`core/LineArt.kt`（Rec.601 阈值、强度桶缓存、ColorMatrix、Sobel、五色端点）；快捷键 H/L/R/←→±1°/Shift±5°/Esc | 作为控制台功能组迁入；锁定状态并入第 4 项的共享 reducer；着色/增强接 `TraceScene.kt` 的 PaperImage Bitmap 绘制管线（B 已有 ImageDecoder 软件分配 bitmap，可挂 ColorMatrix）；键盘事件在 Planar 窗与 Stage 分别注册 |
| 6 | 原子持久化与标定 profile | A：`core/Store.kt`（tmp→fsync→原子 rename、.bak 轮转、corrupt 隔离、迁移链）、`core/Codec.kt`、`data/TraceAppContainer.kt`（单线程 IO 串行四个 JSON）、`core/Profile.kt` 加 `core/AnchorCodec.kt`（局部↔世界往返、canRestore） | 用 Store 模式持久化 B 的 settings/library；B 现仅 SharedPreferences 记上次 URI、Stage 停止即 `tracker.reset()`（`TracingApp.kt:161`）。标定 profile 需把 B `TraceGeometry.PaperFrame` 三点与锚点信息经 AnchorCodec 落盘——这是新接线点；A 的 Profile 当时也无运行时生产者，不能直接照搬 |
| 7 | A4 校准页生成与分享、校准母版合并 | A：`calibration/CalibrationSheet.kt`（2480×3508、100mm=1181px）、`calibration/CalibrationSheetSpecTest.kt`、`res/xml/tracespace_file_paths.xml`、Manifest FileProvider；B：`calibration/ginkgo.svg`、`calibration/prepare_reference.py` | 在 B 应用内加校准页渲染与 FileProvider 分享（B Manifest 目前无 FileProvider）；把银杏 SVG 的 100mm 方框/四角 L/刻度与 A 的 300dpi 渲染合并为一套母版，补齐 A SPEC §7.4 要求的 SVG/VectorDrawable/catalog 三处齐备（A README 未勾项） |
| 8 | 无障碍设置与触觉/音效反馈 | A：`ui/desk/SettingsScreen.kt`（实底面板/大字号/减少动效）、`spatial/SpatialHapticFeedback.kt`、`spatial/SpatialAudioCuePlayer.kt`（提交时刻 ≤20ms、设置可关）、`tokens/TraceTokens.kt`（白色液态玻璃令牌）、≥60dp 热区与 contentDescription | 迁入 B 的设置态（可先做控制台内开关）；触觉/提示音对接 B 的标定成功与失效事件；新控件一次做到 ≥60dp 热区和 contentDescription，支撑审核备注里的无障碍说明 |
| 9 | 赛事配置与工程门禁 | A：`vibelab.yaml`、`docs/VIBELAB_RULES.md`（446–499 行赛规核对）、`.github/workflows/ci.yml`、`tools/vibelab_check.py`（PASS 21/WARN 0/FAIL 0）、`tools/` 图标海报脚本与 66 个 Python 测试、`make_icon.py --check` | 在 B 目录或 kit 仓赛事分支新增 vibelab.yaml，名称/包名改为描图台 `dev.spacepro.tracing`，标签沿用 education、ai_tool/ai_model 如实填写；CI 适配 B 的 Gradle 模块路径；checker 中绑定 A 包名与路径的断言需改写 |
| 10 | 商店合规包与素材台账方法 | B 自有：`<private-store-prep>/tracing-table/商店字段.md`、`隐私政策草案.md`、`审核复现与本人待填.md`、上级 `交付清单.md`、`来源与核验/素材来源与SHA256.json`；A：根 `PRIVACY.md` 与 `docs/PRIVACY.md` 双语 | 以 B 字段包为底，把 A 双语隐私页的成熟条款并入 B 隐私草案（补运营主体与 HTTPS URL 后可提交）；五步审核复现脚本保留；A `store/README.md` 的 Roborazzi 管线与 `store/screens/real-*.png` 可作为 B 补真实 Compose 帧截图的流水线参考 |
| 11 | 品牌资产与截图回归测试 | B 原创品牌：B 仓 `artwork/pencil.py`、`artwork/render_icon.py`、`artwork/README.md`（原创 Blender 铅笔+纸笔+标定角标，MIT）及私有备料包 `<private-store-prep>/tracing-table/` 中的海报与商店图标；A：`store/` 海报/图标工具链、`app/src/test/.../screenshot/StoreScreenScreenshotTest.kt`（Roborazzi+Robolectric） | 铅笔海报与 R1001 三层图标继续作为 B 品牌资产；把 A 的截图回归模式搬到 B 的选图窗/控制台/权限态，与 B 现有 JVM 几何测试、androidTest 像素测试构成三层验证 |

### 4.2 从 B 移植到 A（仅当决定以 A 为底时执行）

| # | 移植内容 | 来源（文件或素材） | 落到 A 的位置与注意 |
| --- | --- | --- | --- |
| 1 | MR 运行时四件套与有界射线相交 | B：`app/src/main/kotlin/dev/spacepro/tracing/TraceTracking.kt`（295 行）、`TraceGeometry.kt`（89 行）、`TraceScene.kt`（305 行）、`TraceReticle.kt`（46 行）；`examples/spatial-measure/app/src/main/kotlin/dev/spacepro/measure/Geometry.kt`（nearestSurfaceHit/PlanePatch/SurfaceHit） | A 已有同公式 `core/Geometry.kt` 与 `third_party/tracing-kernel/upstream/` 快照（即 B commit 564f960，不参与编译）；应以 B 当前源码为准新建 Stage 运行时与 50ms 循环，向 `state/TraceSessionController.kt` 补 MarkCorner/倒计时 intent 并桥接 `core/CalibrationMachine.kt`，用世界 AttachmentPanel 准星加 PaperImage 替换 `ui/stage/PaperStageScreen.kt` 的屏幕 Canvas；派发当前无生产者的 CalibrationStepAdvanced 等事件（Controller 第 305–306 行注释） |
| 2 | 运行时竞争裁决与清理顺序 | B：`TraceTracking.kt` 的 loadAllAnchors 3.5s 快照与 changedDuringSnapshot 获胜集合、planeProviderLock 进程级 Mutex、HMD DataListener 加 SystemClock 新鲜度、head.supportState 区分 WITHOUT_PERMISSION 与 DEVICE_NOT_SUPPORTED、collectRoom 的取消 Job/退订/removeListener/stop；`TraceScene.kt` 的 TraceStage.close 按 disable→removeChild→removeEntity→destroy(recursively=false)，update 整体捕获 Exception/LinkageError→fail→关闭 Stage | 这些是真机稳定性关键，逐段保留；扩展 A 仅 52 行的 `spatial/stage/TraceStageGateway.kt`（现只封装 openStage 与异常分类）为完整 Stage 宿主 |
| 3 | 标定失效语义对齐 | B：`TraceGeometry.kt` 不可变三点 PaperRegistration 与全部拒绝语义；`TraceTracking.put()` 对同一 anchor 用固定 LocalBasis 基线比较移动（>1mm invalidate）、REMOVED→forget、标定点或 pending hit 脱离索引三角形覆盖即清 trackedHit/paper；updateTarget 每 50ms 检查平面 RUNNING、头姿 300ms、位姿有限 | 与 A `core/CalibrationMachine.kt`、`core/Geometry.kt` 的五类拒绝语义对齐为同一套状态，避免双轨；A 已有 CalibrationMachine 10 用例、Geometry 11 用例，运行时状态应汇入 SessionReducer 而非另立状态机 |
| 4 | 设备像素测试与 androidTest 基建 | B：`app/src/androidTest/kotlin/dev/spacepro/tracing/TracingDeviceTest.kt` 加自定义 QuietTestRunner（newApplication 替换为普通 Application，测试不注册空间窗口、不启动传感器） | 为 A 新建 `app/src/androidTest`（现不存在），迁入准星亮底 (248,246,240)/暗底 (24,26,27) 像素断言（中心 64px 半径即 40px/mm 下 1.6mm 等于底色、clearPixels>12000、对比比≥4.5）、分享入口与 10cm 几何；JVM 的 TraceGeometry/TraceReticle/TraceSceneGeometry 14 用例与 A 现有 core 测试去重合并 |
| 5 | 国区素材包与校准母版 | B：`<private-store-prep>/tracing-table/` 全套字段、详情图、海报、图标、台账；`app/src/main/res/drawable/calibration_leaf.xml`、`calibration/ginkgo.svg` | 包名与 SHA 不能直接沿用：A 包名是 `io.github.boulea7.tracespace`，若以 A 参赛/上架需改写 `商店字段.md`、重新出候选包、重算 SHA-256、按 A 真实 UI 重渲染详情图；银杏母版并入 A 校准体系 |

## 五、需要用户决定的事项

1. **以谁为底（最关键）。** 本文件推荐以 B 描图台为唯一底版、A 转为供体。若选择以 A 临摹台为底，则执行 4.2 清单，并接受 12-19 前必须完成运行时接线、androidTest 与真机验证的高风险排期。无论哪条路，两款同类作品只能选一款报一条赛道、商店主推一款，另一款转为供体或归档。
2. **最终名字与品牌。** 推荐沿用「描图台 / Tracing Table」与包名 `dev.spacepro.tracing`：国区商店字段、0.1.1/versionCode 2 候选、APK SHA 前缀 `8016ee61b5bd`、25 个媒体文件与 SHA256 台账都挂在这个名字下。「临摹台 TraceSpace」品牌（含赛事前缀文案与 R1001 图标工具链）可留作后续版本或英文市场名。若决定改名，商店字段、素材文件名、vibelab.yaml、Manifest 与哈希台账要同步重做。
3. **谁来做移植、在哪里做。** 描图台 B 是本仓 `examples/tracing-table/` 下的示例，按分区由示例应用维护者迭代。推荐：4.1 的 A→B 代码移植走该示例的任务队列（T11/T12 等）与正常贡献流程；评审/文档侧在供体仓整理可直接搬运的代码与移植说明（本文件即规格）。若需要跨分区直接改动示例代码，由编排者按分区边界授权并确认同一仓共享文件保持单一写入者。
4. **赛道与作品类型。** 请用户按 `docs/VIBELAB_RULES.md` 第 446–499 行的核对结果，最终确认本作品报哪条赛道、哪类作品（评审提到三赛道、四作品类型与 education 标签，但传入文本未给出赛道全称，本文不代填）；确认后再定稿 vibelab.yaml 与提交材料。
5. **本人待办的时间点。** 发行主体信息、公开 HTTPS 隐私政策 URL、长期签名证书、真机尺测与 30 分钟 soak 的设备和时间——这四项决定能否在 12-19 前提交并过审，且不依赖代码移植完成，建议与移植开工同一天启动。
6. **A 仓处置。** 是否把 A 仓推到 GitHub 并冻结 40 位 SHA（README 未勾项）、是否将 A 归档为只读供体、本地 8 或 9 个未推送提交如何保留，需用户决定；决定前不在 A 仓继续叠加新功能，避免供体与底版再次分叉。

---

本文件是三份只读评审的综合取舍稿的公开脱敏归并版（T34）。原始评审写作过程只新增评审文档，未修改 A、B 任何代码或素材，未提交、未推送。文中路径与数字均来自评审文本；评审未覆盖或口径不一致处（赛道全称、androidTest 是否在真机执行通过、A 仓当前提交数、两份截断文本的后续内容）已在正文标注为待核对或不补写。归并时移除了本机绝对路径与协作分工信息，技术内容未作改动。
