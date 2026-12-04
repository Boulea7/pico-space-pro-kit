# OpenStereo v0.1 开源 2D 转立体播放器 — 建造规格（SPEC）

> 版本：v0.1-draft（2026-12-04）。本文件是 OpenStereo v0.1 的完整建造规格，共 15 章：摘要、1 产品目标/对标/范围裁决、2 MVP 功能清单（16 项）、3 深度估计方案、4 渲染管线与 DIBR、5 播放控制与原声、6 空间交互与屏幕流程、7 架构与复用边界、8 数据与隐私、9 测试计划、10 验收标准、11 两周任务分解表、12 风险与对策、13 许可证与合规、14 商店素材与分发、15 参考来源。
> 状态：实现基线候选。代码实现与本文冲突时，先改本文再改代码。
> 选题依据：`docs/clones/RANKING.md` 总表第 6 名 `openstereo-v01`（加权 **4.05**，D=5/G=4/F=4/E=2/X=5/L=4/P=5，`docs/clones/RANKING.md:43`）与第 10 名 `openstereo-ai`（3.60，`docs/clones/RANKING.md:47`）；功能对照底稿为 `docs/clones/DEPTHRAY_COMPARISON.md`（下称 DC）与 `docs/research/claude-sweep/depth-2d3d.md`（下称 D2D）。
> **范围裁决（本规格与榜单分期的关系，先读）**：榜单中 `openstereo-v01` 的原定义是「全源立体片播放器」（本地/USB/SMB/WebDAV/DLNA/Plex + 字幕 + 影院环境，调研估算 6–10 周/1–2 人，`docs/clones/RANKING.md:113,117`），而 `openstereo-ai` 才是「端侧实时 2D→3D」（3–6 月，`docs/clones/RANKING.md:143-149`）。本次任务书把 **OpenStereo v0.1 明确冻结为「开源免费、两周内可做完的本地视频与图片 2D 转立体」**：设备端 MiDaS 单目深度 + 自研 DIBR 双目合成 + PICO Spatial SDK 分眼输出 + 原声播放/暂停/跳转/深度调整。这正是 kit 示例 `examples/stereo-viewer`（视差放映室 Parallax Studio）已验证的技术骨架的产品化切片。本规格据此重排分期：**v0.1＝本文件（本地 2D→3D，两周）；v0.2＝榜单原 openstereo-v01 全源播放器（NAS/字幕/多布局/多窗片库，6–10 周）；v0.3＝openstereo-ai 模型换代与实时化（ZipDepth/DA V2 Small、NPU、时序，3–6 月）**。DC §1 第 5 条的「两期两条腿」结论不变，只是把「2D→3D 产品化」提前为 v0.1 的主体。
> 目标平台：PICO Space Pro（型号 B3110 / SoC SM8850P / Adreno 840 / PICO OS 6 / Android 16），PICO Spatial SDK **6.3.4**（Kotlin 2.1.20 + AGP 8.13.2 + Gradle 8.13 + Spatial Compose）；仅 `arm64-v8a`、16 KB 页对齐、PXRC-R1001 三层图标。构建基线逐字对齐参考示例 `/Users/ln/Developer/Personal/pico-space-pro-kit/examples/stereo-viewer/app/build.gradle.kts`（本次读取：compileSdk=35、minSdk=35、targetSdk=35、versionName 0.4.0/versionCode 5、LiteRT 1.4.2 + litert-gpu 1.4.2、Spatial BOM 6.3.4）。
> 建议新仓：`/Users/ln/Developer/Personal/openstereo-xr`（**建仓与推送需用户明确授权**；本任务只写本 SPEC，不建仓、不 commit、不 push）；GitHub 坐标提案 `https://github.com/<发行主体>/openstereo-xr`（矩阵调研曾建议 `Boulea7/openstereo-xr`，见 `docs/clones/DEPTHRAY_COMPARISON.md:25` 与 `docs/research/claude-brainstorm/clones-money.md` m01；**仓名与「OpenStereo」商标可用性待核**，DC §7.3 第 6 项）；包名提案 `io.github.boulea7.openstereo`。发行主体、联系邮箱、隐私政策网址在本文件中一律用占位符 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`，由用户在发布前填写。
> 开源许可：产品代码与原创素材采用 **MIT**（与 vendoring 来源 kit 根 LICENSE 同许可；`/Users/ln/Developer/Personal/pico-space-pro-kit/LICENSE` 本次读取首行为「MIT License / Copyright (c) 2026 Boulea7」）；模型与第三方依赖许可见第 13 章台账。PICO Spatial SDK 为开发者协议专有依赖，只经 Maven 拉取、不在仓内再分发二进制。
> 赛程与节奏：本切片不承诺 2026-12-19 中国区截止（RANKING §4 第一波为 WordSpace/TraceSpace/FocusSpace/Neon Coaster，`docs/clones/RANKING.md:192-202`）；按第 11 章用 10 个工作日 + 2 天缓冲建成，目标对齐 **2027-02-01 12:00 PT 全球 Devpost 赛区**（官方模拟器 + `pico-cli` 可评审、$50k 奖池，`docs/clones/RANKING.md:190,207`）与 Vibe Lab/Early Access 长期迭代。
> 干净室纪律：只使用公开商店数据、公开评论归纳、官方文档、GitHub LICENSE 原文与本 kit 自有 MIT 示例源码做独立建造；不反编译 Depthray 商业 APK 业务代码，不复制其代码/素材/图标/文案/名称；`Gilleece/moonlight-android-xr`（GPL-3.0）等红线来源只读思路、一行代码不拷（第 7.5 节）。对标产品名仅出现在本规格的功能对比与门禁词表中。

---

## 摘要

OpenStereo v0.1 是一款**离线、免费、开源（MIT）的 PICO 头显本地 2D 转立体播放器**：用户经系统文件选择器或「打开方式」选入本机照片（JPEG/PNG/WebP 等）或视频（H.264/HEVC/VP9 等系统硬解格式），应用在设备端用 **MiDaS v2.1 Small（256×256 FP16，MIT 权重，33,507,904 字节，SHA-256 固定）** 估计相对深度，或用零模型的自研色彩/纹理快速估深、或读取用户自备的对齐灰度深度图，再由**自研 CPU DIBR 逐像素重投影**生成左右半幅 SBS 合成图，经 PICO Spatial SDK 6.3.4 的 `StereoImage(..., TextureLayout.SideBySide)` 把左右半幅分送双眼（来源：参考示例 `app/src/main/kotlin/dev/spacepro/stereoviewer/StereoSurface.kt:21-32`、`README.md:21`）。视频保留**原声音轨**（Android `MediaPlayer` 以音频时钟驱动画面、音频焦点抢占处理、音轨失败仍可看画面），支持播放/暂停、进度条跳转、静音、立体强度滑块（最大视差硬限单眼画宽 2%、默认 0.45 即约 0.45%）、交换双眼、左右对照与「强度归零逐像素等于原图」（来源：`StereoConverter.kt:20-30`、`ViewerController.kt:461-517`、`MovieAudio.kt`）。

技术风险已被自有示例大部分消除：`examples/stereo-viewer` 在 PICO Space Pro 后台测试中以 480×270/24fps 原创样片发布 62 帧/2.681 秒、相邻发布间隔中位 43.11 ms、约 22.75 发布帧/秒（`/Users/ln/Developer/Personal/pico-space-pro-kit/examples/stereo-viewer/README.md:45`）；当前源码树 JVM 单测 24 个全部通过（`app/build/test-results/testDebugUnitTest/` 五份 XML，tests 合计 24、failures=0），另有 22 个 androidTest 用例覆盖解码、推理、音频同步、恢复与连播（本次 `grep @Test` 计数）。v0.1 的工作不是研究新算法，而是**把已验证内核产品化**：独立仓库与发布工程、品牌与商店物料、中英双语产品文案、三通道输入等价、按文件记忆设置、30 分钟 soak 与真机验收、许可台账与公开基准记录。对标 Depthray（中国区免费本体 + ¥59.9 内购、114 评、推荐率 91%，DC §1 第 1 条）证明品类付费意愿，但 v0.1 以「开源免费 + 干净许可 + 本地隐私 + 可验证的转换骨架」建立信任，不与商业旗舰比功能广度。

---

## 1. 产品目标、对标与范围裁决

### 1.1 要解决的问题

1. **2D→3D 是 VR 播放器品类被付费验证的核心卖点，但 PICO 端的开源干净供给为空。** Depthray 中国区 114 条评分、推荐率 91%、内购 ¥59.9；Meta 端 4.5/5（106 评）（来源：`docs/clones/DEPTHRAY_COMPARISON.md:31`）。其真实壁垒是端侧深度转换 + DIBR + 全格式工程，且商用栈（LiteRT GPU + MiDaS/ZipDepth + 自研 warp）与本 kit 示例同代同源（来源：`docs/research/claude-sweep/depth-2d3d.md:8`）。最直接的开源竞品 `Gilleece/moonlight-android-xr` 与 `NorthBoundWisdom/immivio` 均为 **GPL-3.0**，不能把代码拷入宽松许可产品（来源：`docs/clones/RANKING.md:232-233`）。
2. **商业播放器的差评清单就是 v0.1 的验收用例来源。** 与本切片直接相关的投诉主题：3D 效果预期差/画面变形衔接不顺（DC C6，110 条评论中 3D 质量主题约 31 条，`docs/clones/DEPTHRAY_COMPARISON.md:146`）；进度条光标圆头变大盖过栏、难精准落点（DC C7，`:147`）；眼序错误导致串片重影、设置重启重置（DC C11，`:151`）；高码率/连播崩溃与黑屏有声（DC C8/C11）。v0.1 只承接其中「本地 2D→3D 观看」链路上的项，其余（NAS、字幕、网页源）归 v0.2。
3. **自有内核已过技术验证，但停在教学示例形态。** stereo-viewer 全仓无网络权限、无发布 buildType/CI、无品牌物料、无应用内语言切换、佩戴融合未验收（DC §2.1 表「Parallax Studio」行、`docs/handoff/GAPS_own-apps.md` OA-19 转引于 DC `:33`）。它还存在一个已知正确性隐患：固定按 SBS 单一路径输出，会把**已是左右并排的立体片当普通单目再次重投影**（DC `:81`、OA19:310）。v0.1 明确只处理普通 2D 输入并在 UI/README 声明边界，SBS 直通识别归 v0.2。
4. **矩阵与赛事需要一个旗舰开源播放器的可交付切片。** RANKING 给 openstereo-v01 的 P（变现/声誉潜力）=5，评价为「首个干净许可的 Apache/MIT 全功能 PICO 开源播放器有成为品类开源基线的潜力」（`docs/clones/RANKING.md:116`）。两周切片先把「本地 2D→3D」这条最能演示、零网络依赖、可在模拟器与真机双路径评审的闭环做扎实，为 Devpost 与 v0.2 全源化打底。

### 1.2 对标与基线事实表（2026-12-04 口径）

| 对象 | 与 v0.1 的关系 | 已核实事实（来源） |
| --- | --- | --- |
| Depthray 1.1.6（商业闭源，仅功能对标） | 质量与口碑标杆；不复制任何资产 | 中国区免费 +「Depthray 解锁」CNY 59.9；114 评分、推荐率 91%（5 星 80/4 星 14/3 星 10/2 星 5/1 星 5）；v1.1.6/versionCode 29（2026-11-20）；APK 约 540 MB；端侧栈为 LiteRT GPU + ZipDepth/MiDaS + 自研 DIBR（`docs/clones/DEPTHRAY_COMPARISON.md:31,53,89-92`；`docs/research/claude-sweep/depth-2d3d.md:8,36-43`） |
| Parallax Studio / 视差放映室 `examples/stereo-viewer`（本 kit 自有 MIT 示例，v0.1 内核基线） | **直接复用内核思路与冻结代码快照** | 包名 `dev.spacepro.stereoviewer`；本次读取的原始 kit 检出为 0.4.0/versionCode 5（`examples/stereo-viewer/app/build.gradle.kts:15-16`）；三深度来源（快速估深/MiDaS Small 256 FP16/外部灰度图）、CPU DIBR、`StereoImage(SideBySide)`、原声时钟、暂停跳转静音、SAF 与 VIEW/SEND、ResumeStore 记忆、24 JVM + 22 androidTest 用例（`examples/stereo-viewer/README.md:11-21`；源码目录 `app/src/main/kotlin/dev/spacepro/stereoviewer/`） |
| OpenStereo v0.1（本规格，未建仓） | 产品化切片 | 开源免费 MIT；仅本地图片/视频 2D→立体；MiDaS 默认模型档 + 快速档 + 深度图档；两周 10 工作日；目标 Devpost 2027-02-01（本文件） |
| `Gilleece/moonlight-android-xr`（GPL-3.0） | 只读思路/参数，**禁止拷代码** | 与 Depthray 模型资产字节级同源；Quest 3 上 ZipDepth 512×288 LiteRT GPU 约 15 ms/张、MiDaS 约 24 ms；默认分离帧宽 0.6%/0.5% 为盲测值；深度 20 张/秒（`docs/research/claude-sweep/depth-2d3d.md:14,20,71`；许可 `docs/clones/RANKING.md:232`） |
| 手机/PC 离线转换工具 iw3（`nagadomi/nunif`，MIT） | 仅作模型菜单/参数语义与未来 CLI 腿参照 | 支持多深度后端与 Full/Half SBS、TB、VR180 等输出；仓库 MIT，但 Windows PyAV wheel 可能捆绑 GPL FFmpeg（`docs/research/claude-sweep/depth-2d3d.md:134-142`） |

### 1.3 v0.1 范围边界（两周内必须做完 / 明确不做）

**v0.1 只做一条主闭环**：选入本地 2D 图片或视频 → 设备端估深（三档）→ DIBR 合成 SBS → `StereoImage` 分眼观看 → 播放控制与深度调节 → 设置/位置按文件记忆 → 中英双语 → 真机验收与发布物料。所有能力必须在 10 个工作日内由 1 名主力（可由 haiku 子代理按任务卡扇出机械任务、sonnet/主代理做关键评审与真机）完成并通过第 10 章门禁。

分期路线（与 RANKING 排程对齐，不改变榜单评分）：

| 版本 | 范围 | 估算/窗口 | 依据 |
| --- | --- | --- | --- |
| **v0.1（本 SPEC）** | 本地图片/视频 2D→3D；MiDaS + 快速 + 深度图三档；原声与基础控制；眼序/强度记忆；单主窗 + 调整面板；中英；soak 与物料 | 10 工作日 + 2 缓冲（约 2 周，8–12 人日） | 内核已在 stereo-viewer 验证；本文件第 11 章 |
| v0.2 | 榜单原 openstereo-v01：Media3 全格式、SBS/TB/180/360/MV-HEVC 布局识别与拆半直显、SMB/WebDAV/DLNA/Jellyfin、字幕、NAS 向导、片库+播放+控制多窗、2–3 个原创轻量影院、GazeDrop/NetSight/HoloVoice 钩子 | 6–10 周/1–2 人；2027-02-01 Devpost 前交 Slice 全源版 | `docs/clones/RANKING.md:113,117,207`；DC §6 映射表 |
| v0.3 | openstereo-ai：ZipDepth（MIT）首选 / DA V2 Small（Apache-2.0）高质量档、LiteRT GPU→ORT-QNN 双后端、异步深度线程与时域滤波、GPU gather warp、SM8850P 公开基准 | 3–6 月/2 人，先 4–8 周技术验证 | `docs/clones/RANKING.md:143-149`；D2D 点子 1 |

### 1.4 设计基调与内容边界

- 与 FocusSpace 的「夜间书桌暖灯」、TraceSpace 的「宣纸墨绿」、Parallax Studio 示例的浅色「冲印工作台」（色值 `Ink #223541`、`Selected #31586A`、冷白渐变底，`examples/stereo-viewer/app/src/main/kotlin/dev/spacepro/stereoviewer/ViewerScreen.kt:50-55`）区分：OpenStereo v0.1 采用**暗色放映室**语言——深午夜蓝黑面板 `#0E1520`/`#16222F` 半透明玻璃承载画面，正文 `#E8EEF4`；立体主色用**冷青 `#4CC9F0`**（双眼/深度/主 CTA），深度近景强调用**暖琥珀 `#FFB454`**（深度档位与「近」指示），完成/安全态松绿 `#4FA98A`；危险/错误用柔红 `#E07A6F`。色值在 Day8 真机对比度走查后冻结进 `OpenTokens`，并提供「实底高对比面板」开关。
- 画面是绝对主角：控制区默认收在画面下方与右侧调整面板，不做装饰性 3D 影院环境（v0.2 再做原创轻量影院）；所有用户可见文案走中英键表，不用 emoji 当图标，图标用 PICO 6.3.4 内置 `PicoIcons` 与自绘 Vector/Canvas。
- 反馈克制：视线扫过控件零震动零音效；按钮点击沿用 PICO design 控件自带触觉配置；不申请眼动/手部运行时权限，hover 与捏合走系统输入链。
- **内容合规与版权边界**：应用不内置任何影视片源、不抓取流媒体、不提供第三方 IP 内容；内置样片只复用 kit 自有原创片段（`sample_motion.webm` 80,641 B、`sample_sync.mp4` 94,559 B，均为仓内脚本生成的原创素材，MIT）与美国国家公园管理局公共领域照片 `sample_photo.webp`（41,556 B，NPGallery 公共领域，来源 `examples/stereo-viewer/art/README.md:1-19`）。商店文案与演示不得出现任何第三方游戏/影视 IP 名称、角色或美术；对标产品名只在本规格与门禁词表中出现。

---

## 2. MVP 功能清单（v0.1，16 项）

> 每项编号即实现任务与测试追踪号，每项给一句验收标准；范围冻结到候选 Commit。2.2 节为明确不做，参赛/发布包不得留半成品入口。

### 2.1 必须交付

1. **新仓与工程基线**：新建 `openstereo-xr`（MIT LICENSE、README、`THIRD_PARTY_NOTICES.md`、`PRIVACY.md`、GitHub Actions、`.gitignore` 排除 `*.aar`/`build/`/`.gradle/`/`local.properties`/keystore），包名 `io.github.boulea7.openstereo`（提案），Kotlin 2.1.20 + AGP 8.13.2 + Gradle 8.13，compileSdk/targetSdk 35、minSdk 35（对齐已验证内核；降 minSdk 覆盖 PICO 4 系列列 v0.2）、仅 `arm64-v8a`、`zipalign -P 16`、`noCompress += listOf("tflite","webm","mp4")`、R1001 三层图标 meta；验收：干净克隆 `./gradlew testDebugUnitTest assembleDebug assembleRelease` 全绿，`node tools/spatial-lint/cli.mjs --strict .` 0 error，Space Pro 可安装/启动/退出/恢复，冷启动到主界面可交互 ≤ 3 s。
2. **内核快照 vendoring（复用边界见 7.4）**：从 `/Users/ln/Developer/Personal/pico-space-pro-kit/examples/stereo-viewer` 复制冻结快照 `StereoConverter.kt`、`MonocularDepth.kt`（含 `resampleInverseDepth`）、`FrameDepth.kt`、`PlaybackSize.kt`、`MediaInput.kt`、`StreamingVideo.kt`、`MovieAudio.kt`（及 `MovieAudio` 接口）、`ResumeStore.kt`、`StereoSurface.kt`、`scripts/prepare_model.py`、`scripts/check_model.py`、`app/src/main/assets/model-licenses/` 四份许可文本与 R1001/图标管线；每个复制文件头加 `// OPENSTEREO-VENDOR: from pico-space-pro-kit examples/stereo-viewer @ <commit-sha> (MIT, Copyright (c) 2026 Boulea7); package relocated; 逻辑改动仅限 <列出>`；记录源 commit SHA 与文件 SHA-256 台账；验收：vendored 的 24 个 JVM 测试在新仓包名 `io.github.boulea7.openstereo` 下全绿，`THIRD_PARTY_NOTICES.md` 逐文件登记。
3. **应用骨架与单一控制器**：`OpenApplication` 持有进程级 `OpenStereoController`（`mutableStateOf`/`StateFlow` 暴露帧、标题、加载/模型准备/错误、播放态、时长/位置、fps、强度、眼序、深度模式、静音、最近记录）；`OpenActivity : SpatialLaunchActivity` + `DefaultWindowContainer { PicoTheme { OpenStereoScreen(controller) } }`（与 `ViewerActivity.kt:12-26` 内的 `ViewerApplication` 同构）；验收：UI 不直接碰 `MediaPlayer`/`MediaCodec`/模型，所有媒体操作经控制器；旋转/配置变化走 `configChanges` 不重建。
4. **本地媒体打开（SAF + 跨应用打开）**：`ActivityResultContracts.OpenDocument()` 分别以 `image/*,video/*` 与 `image/*`（深度图）拉起系统选择器；Manifest 注册 `VIEW`/`SEND` + `content` + `image/*`/`video/*` intent-filter（照 `AndroidManifest.xml:40-56`）；`onNewIntent` 接收「打开方式」；对 `application/octet-stream` 的视频 MIME 有图片失败后回退视频探测（`MediaInput.kt:49-55`）；验收：从系统文件选择器打开 JPG/PNG/WebP 与 MP4/WebM 各 ≥1 个；从其他应用「打开方式」调起；选择器取消不崩；不声明存储权限。
5. **图片 2D→立体**：`ImageDecoder` 解码（应用 EXIF 方向、sRGB、软件 ARGB_8888），照片处理长边上限 1024 px/眼（`ViewerController.kt:743` `PHOTO_EDGE=1024`）；透明 PNG/WebP 保留 Alpha 并走 premultiplied-alpha 混合；验收：`StereoConverterTest` 6 项（视差方向、swap、强度 0 同图、透明边缘、前景遮挡、空洞补齐）在新仓全绿；真机打开带透明通道图片无黑边异常。
6. **视频 2D→立体播放链路**：优先 `StreamingVideo`（MediaExtractor + MediaCodec 字节缓冲 YUV420Flexible 输出、旋转一次处理、120 万像素上限、seek 间隙 900 ms 常量，`StreamingVideo.kt:17-56`）；元数据/首帧与 `MediaMetadataRetriever` 兜底路径保留（`MediaInput.openVideo`）；播放帧按源时间取、合成后发布；验收：内置 480×270/24fps 原创样片连续播放 ≥ 2 分钟无崩溃；`SequentialPlaybackTest`/`AdaptivePlaybackTest` 移植通过。
7. **三档深度估计**：`DepthMode.QUICK`（`StereoConverter.estimateRow` 色彩/纹理/位置先验，零模型、零资产）、`DepthMode.MODEL`（MiDaS v2.1 Small 256×256 FP16，ImageNet 均值方差归一化，输出相对逆深度并 min-max 归一化回输入尺寸，`MonocularDepth.kt:39-41,96-125,158-198`）、`DepthMode.MAP`（仅图片：用户选同宽高比灰度图，白近黑远，宽高比偏差 >2% 报错，`ViewerController.kt:380-382`）；视频 MODEL 档经 `FrameDepth` 异步推理 + 120 ms 请求节流 + 邻近深度复用 + seek/换尺寸重置（`FrameDepth.kt:31-52`）；验收：三档切换即时生效；MODEL 首帧前显示「正在准备立体画面…」且音频时钟等待首帧（沿用 `waitingForFirstFrame` 语义）；`MonocularDepthTest` 3 项与 `NeuralPlaybackTest` 设备测试通过。
8. **MiDaS 模型资产固定与离线构建**：`scripts/prepare_model.py` 固定 URL（HuggingFace `litert-community/MiDaS-small` revision `60029dd4…`）、文件名 `midas_small_256_fp16.tflite`、大小 **33,507,904 B**、SHA-256 `bec9bce704789e504ec306196fcb0aabe90fd25c2b9d7db382339741950890ca`，下载到 `app/build/generated/depth-assets`（`sourceSets.assets.srcDir`），临时文件 + 校验 + 原子替换；`preBuild` 依赖该任务；模型与四份许可文本随 APK；验收：删模型后 `./gradlew assembleDebug` 自动拉取并校验通过；手动放入错误文件被拒；离线（`--offline` 且模型已 staged）可构建；APK 内 `assets/midas_small_256_fp16.tflite` 哈希与台账一致。
9. **推理后端三级回退与性能回执**：`MonocularDepth` 在同一媒体工作线程创建/调用/释放 LiteRT 解释器；顺序尝试 GPU delegate（`com.google.ai.edge.litert:litert-gpu:1.4.2`）→ XNNPACK CPU（`setUseXNNPACK(true)`，2 线程）→ 内置 CPU 算子；创建成功但首次 dispatch 失败时运行时降级并重试（`MonocularDepth.kt:80-121`）；控制器暴露 `backend` 标签与单次推理用时供 UI 字幕行/设备测试记录；验收：`DeviceMediaTest` 在 Space Pro 输出实际后端名与 P50/P95 推理 ms 到测试报告；强制 CPU 路径（调试开关或断 delegate）下功能仍可用。
10. **DIBR 双目合成**：复用 `StereoConverter.convert(pixels,w,h,strength,swap,depth)`：逐行 z-buffer 近处覆盖、亚像素逆采样、遮挡空洞向相邻背景延伸（不拖前景剪影）、premultiplied-alpha 透明混合；输出 `IntArray(w*2 × h)` 的 SBS；视差幅度 `amplitude = strength.coerceIn(0,1) * width * 0.01`（最大单眼画宽 2% 硬限）；`strength=0` 时左右两半逐像素复制原图（有单测锁定）；验收：第 9 章测试矩阵全绿；自制左右异字样片佩戴/截图核对眼序方向正确。
11. **分眼送显与对照预览**：`StereoSurface` 用 `com.pico.spatial.ui.design.stereoImage.StereoImage(image, TextureLayout.SideBySide, Modifier.aspectRatio(pairAspect/2f))`；帧宽必须偶数；「左右对照」开关改用普通 `Image` 显示完整 SBS 供平面检查（`StereoSurface.kt:21-33`）；验收：Space Pro 佩戴看到融合立体（真人验收项，未融合则按第 10 章记录）；对照模式下左右半幅与 `StereoConverter` 输出一致。
12. **播放控制（原声/暂停/跳转/静音）**：视频底部常驻控制条——播放/暂停主按钮、进度 Slider（`minHeight=62.dp` 命中区、拖拽本地态、松手 `seek`）、`当前 / 总时长`（`mm:ss`，超 1 小时 `h:mm:ss`）、静音/取消静音（仅有音轨时显示）；`MovieAudio` 以 `MediaPlayer` + `AudioAttributes(USAGE_MEDIA, CONTENT_TYPE_MOVIE)` 播放原声音轨并作为媒体时钟，画面时间优先取 `audio.positionMs()`（`ViewerController.kt:495-501`）；seek 同步音频 `seekTo` 并重置深度缓存/流式解码器、出精确帧；验收：`AudioSyncTest` 5 项与 `ResumePlaybackTest` 通过；真机拖动进度条落点准确（C7 回归：光标圆头不放大盖栏）；暂停后画面与声音同时冻结、继续无缝。
13. **音频焦点与异常降级**：`MovieAudio` 注册 `AudioFocusRequest`；`AUDIOFOCUS_LOSS_TRANSIENT`/被其他应用抢占时暂停并置 `interrupted`，UI 提示「声音已被中断。可重新播放，或静音继续。」；音频准备失败/解码失败置 `failedAudio`，画面继续按系统时钟播放并提示「无法播放此音轨，画面将继续。」；无音轨视频直接走 `anchorMs + elapsedRealtime` 时钟且不显示静音按钮；验收：用系统音乐抢占焦点一次验证暂停与恢复路径；`AudioSyncTest` 覆盖音轨失败。
14. **深度调整与眼序控制**：调整面板提供——深度模式分段（快速/模型；模型不可用时禁用并说明）、外部深度图按钮（仅图片）、立体强度滑块 0–100%（默认 45%，实时节流更新、松手持久化）、「对比原图/恢复立体」切换（强度临时归零并记住原值，`ViewerScreen.kt:308-363`）、「交换双眼」开关、「左右对照」开关；所有设置经 `ResumeStore` 按 URI 记忆（强度/眼序/对照/静音/模式/深度图 URI/播放位置，`ResumeStore.kt:10-24`）；验收：调整即时反映到画面；杀进程重开同一文件恢复全部设置与位置；`ResumeStoreTest` 5 项通过。
15. **中英双语与无障碍基线**：沿用示例「按系统语言选 zh/en」的代码内双语模式（`ViewerController.text(zh,en)`、`ViewerScreen` 各文案），`res/values/strings.xml` 与 `values-zh-rCN/strings.xml` 仅放 `app_name`（OpenStereo / 开放立体？应用名定稿见第 14 章，占位 `OpenStereo`）；所有可点控件 ≥ 60 dp（示例 `Action` 用 `sizeIn(minWidth=62.dp,minHeight=62.dp)`）、Slider 高 ≥ 62 dp、有 `contentDescription`/`semantics`；提供「实底高对比面板」与「减少动效」两个设置开关（v0.1 动效极少，减少动效主要关闭面板过渡与粒子——本版无粒子）；验收：系统中文/英文下全 UI 无截断；`spatial-lint --strict` 0 error；色值对比审查正文 ≥ 4.5:1。应用内手动语言切换列 v0.2。
16. **真机验收、soak 与发布包**：按第 10 章在 Space Pro 完成三通道走查、格式/性能矩阵与 30 分钟 soak（0 崩溃/ANR、内存稳态、句柄不泄漏）；产出 release APK + SHA-256、R1001 图标、1024 图标、2560×1440 海报与详情图、<3 分钟真实实录（前 15 秒钩子：选入视频→MiDaS 准备→强度滑块实时立体变化→交换眼序→暂停跳转→图片深度图）；README 含构建/安装/测试/操作/第三方许可/PICO SDK 前置；`PRIVACY.md` 与商店隐私问卷口径一致（联系方式用 `{{联系邮箱}}`、隐私政策网址 `{{隐私政策网址}}`）；验收：第 10.3 节提交物清单逐项齐备，由用户本人执行 adb/安装/提交（Agent 不运行 adb、不 push、不 commit）。

### 2.2 明确不做（v0.2/v0.3，v0.1 不得留入口）

- 任何网络源：SMB/NAS、WebDAV、DLNA/UPnP、Plex/Emby/Jellyfin、网页/YouTube、网盘；不声明 `INTERNET`。
- 立体布局识别与直通：SBS/Half-SBS/Full-SBS、上下 TB/OU、180°/360° 全景、MV-HEVC/空间照片多视图；v0.1 输入一律按普通 2D 处理，UI 与 README 明示「已是左右/上下并排的 3D 片请使用系统播放器，布局直通在 v0.2」。
- 字幕（SRT/ASS/WebVTT/PGS）、多音轨选择、AC-3/DTS/TrueHD 等长尾解码、HDR/杜比视界管线、倍速与播放列表、连播。
- 模型换代（ZipDepth/DA V2 Small/DA3）、ONNX Runtime/QNN/NPU 后端、时域滤波、GPU/Vulkan warp、异步深度 governor、双滑块（强度+出屏量）、质量档位热切换。
- 影院环境/曲面银幕/光照、Full Space/OpenXR 原生 layer、6DoF 运动视差。
- 账号、云同步、分析/崩溃上报/广告、内购/付费解锁、评论社区。
- 应用内语言切换、中文 IME 表单（无网络表单）、USB/NTFS 专项矩阵（SAF 可访问的 USB 经系统提供器自然支持，真机抽测但不做 libaums/ntfs-3g）。
- 眼动/手部追踪运行时权限与自研关节手势；自定义双手手势（v0.1 全部用 PICO design/Compose 标准控件）。

---

## 3. 深度估计方案（设备端模型）

### 3.1 选型决策：MiDaS v2.1 Small 为 v0.1 默认模型档

v0.1 的深度方案直接沿用并产品化 stereo-viewer 已在 Space Pro 后台验证的组合：**MiDaS v2.1 Small（256×256 FP16 LiteRT 转换）作为「模型估深」档**，配合零模型的快速色彩估深档与外部灰度深度图档。理由：

1. **链路已通且许可干净**：参考示例已实现模型固定版本 + 完整 SHA-256 校验 + 许可随 APK + GPU/XNNPACK/CPU 三级回退 + 设备推理测试（`examples/stereo-viewer/MODEL.md:3-9`；`app/src/main/assets/model-licenses/ATTRIBUTION.txt:1-22`）。MiDaS 原始权重为 MIT（Copyright (c) 2019 Intel ISL），本次读取随包 `MiDaS-MIT.txt` 首行确认；GitHub API 本次复核 `isl-org/MiDaS` 的 `license.spdx_id=MIT`、`archived=true`（上游仓库已归档只读，D2D 记录归档日 2025-08-25，`docs/research/claude-sweep/depth-2d3d.md:12,170`）——归档不改变 MIT 授权，可继续使用与再分发。
2. **体积与工期匹配两周窗口**：FP16 TFLite 33,507,904 字节（约 32.0 MiB），APK 增量可控；模型输入 256×256、单线程/双线程 CPU 与 GPU delegate 路径均有现成代码与测试，不需要模型导出/量化/NPU 工具链。
3. **性能预期有代理与本机钩子**：QAI Hub 基准 MiDaS-small 256² 在 Snapdragon XR2 Gen 2 上 TFLite FLOAT 约 5.0 ms、W8A8 约 1.4 ms（NPU，代理数据，`docs/research/claude-sweep/depth-2d3d.md:100`）；Moonlight 在 Quest 3 LiteRT GPU 上 MiDaS 约 24 ms/张（`docs/research/claude-sweep/depth-2d3d.md:14`）；stereo-viewer 设备测试钩子记录过 MiDaS GPU 单次推理 108–166 ms，但口径（是否含前后处理/首帧/缓存）待统一复核（DC `:92`、D2D 待验证第 2 项）。因此 v0.1 视频 MODEL 档采用「异步推理 + 120 ms 节流 + 邻近深度复用」的保守策略，发布帧率目标只承诺 ≥12 fps 可用、不承诺实时满帧；图片档为单次推理，无实时压力。**B3110 真机 P50/P95 推理时延是 Day9 必须采集的验收数据，代理数字不得写进商店宣传。**
4. **质量边界如实告知**：MiDaS v2.1 Small 仅 21M 参数、上游 2022 年技术（D2D `:12`）；快速估深在背景与主体同色时易误判；视频切镜/快速运动可能短暂错位（`examples/stereo-viewer/README.md:15-17`）。v0.1 UI 文案与商店描述不宣称「AI 完美 3D」，定位为「本地、离线、可调的 2D 转立体实验/工具」；质量换代在 v0.3。

### 3.2 候选模型许可与体积台账（2026-12-04 核验）

| 候选 | 角色 | 参数量 | 权重/资产体积（已核实） | 许可证 | v0.1 处置 | 来源 |
| --- | --- | --- | --- | --- | --- | --- |
| **MiDaS v2.1 Small**（litert-community FP16 转换） | **默认模型档** | 21M（QAI 配方标 16.6M） | TFLite FP16 **33,507,904 B**，SHA-256 `bec9bce7…890ca`（本仓示例固定值）；Depthray/Moonlight 版同名文件 33,204,096 B（哈希前缀 `79859ed7…`，不同转换） | **MIT**（Intel ISL，Copyright (c) 2019）；主干 EfficientNet-Lite3 为 **Apache-2.0**；litert-community 转换分发为 **MIT**；LiteRT 运行时 **Apache-2.0** | **随 APK 打包，默认/可选模型档**；复制 `model-licenses/` 四份文本并在 THIRD_PARTY_NOTICES 署名 | `examples/stereo-viewer/MODEL.md:7-9`；`ATTRIBUTION.txt:1-22`；本次 `gh api repos/isl-org/MiDaS` 复核 MIT+archived；D2D `:53` |
| 快速色彩/纹理估深（无模型） | 默认视频档/零依赖兜底 | 0 | 0（`StereoConverter.estimateRow` 约 22 行纯 Kotlin） | 本项目 MIT（vendored 自有代码） | **默认视频模式**，任何设备可用、零推理风险 | `StereoConverter.kt:50-71`；`README.md:15` |
| 外部对齐灰度深度图 | 图片高级档 | 0 | 用户自备（SAF 读取，不打包） | 用户自有内容 | 保留 MAP 档与宽高比 ±2% 校验 | `ViewerController.kt:380-382`；`README.md:17` |
| ZipDepth Base（512×288 FP16 TFLite / 256 INT8） | v0.3 首选换代 | 6.1M | FP16 TFLite 12,330,168 B；INT8 6,302,104 B；官方 `.pth` 约 27.3 MB | **MIT**（本次 `gh api repos/fabiotosi92/ZipDepth/license` 复核 `spdx_id=MIT`；D2D `:57` 记 LICENSE「Copyright (c) 2026 Fabio Tosi」） | v0.1 **不集成**；在第 13 章台账预留，v0.3 用自写导出脚本（参考 moonlight 转换图改写思路但不拷 GPL 代码） | D2D `:14,57,71`；DC `:168` |
| Depth Anything V2 Small | v0.3 高质量档备选 | 24.8M | `.pth` 99,218,434 B；ONNX FP16 49.6 MB / INT8 27.3 MB | **Small 代码与权重 Apache-2.0**；Base/Large/Giant 为 **CC-BY-NC-4.0** | v0.1 不集成；**NC 权重永不进入分发物** | D2D `:16,58`；`docs/clones/RANKING.md:250` |
| Depth Anything 3 `DA3-SMALL` | v0.3+ 备选 | 官方约 0.08B（QAI 配方标 24.7M，身份待核） | safetensors 137,248,940 B；QAI float 94.3 MB | **Apache-2.0**（SMALL/BASE/MONO/METRIC）；Giant/Nested 为 CC BY-NC | v0.1 不集成；立项时核对导出 checkpoint | D2D `:16,62,105` |
| Apple Depth Pro | 仅 PC 研究对照 | 约 4.8 亿级 | `depth_pro.pt` 1,904,446,787 B（约 1.90 GB） | Apple 自定义许可，未明确授予商业使用权 | **不用于分发产品**；商用前需法务确认 | D2D `:65,259` |
| `moonlight-android-xr` / `nightfall` / `immivio` 代码 | 思路参考 | — | — | **GPL-3.0** | **严禁复制代码/着色器/派生权重**；只读文档化参数 | `docs/clones/RANKING.md:232-234`；DC §5.2 |

> 「找不到依据标待核」项：MiDaS 在 SM8850P（Adreno 840）LiteRT GPU delegate 上的真实 P50/P95 时延与热降频无公开数据（QAI 最接近代际为 Galaxy S26/XR2 Gen 2 代理，D2D `:109`），标 **待真机实测**；litert-community 转换版与 Depthray 内 Moonlight 版为何相差 303,808 字节（33,507,904 − 33,204,096，核对代理 2026-12-04 复算）未做图结构比对，不影响 v0.1（我们固定使用本仓示例已校验的 litert-community 文件）。

### 3.3 深度数据流、线程与视频时序策略

- **线程模型（沿用已验证结构）**：主线程只做 Compose 状态与控制；单一 `HandlerThread("stereo-frames")` 串行拥有解码器/取帧与合成调度；`FrameDepth` 内部单线程 `stereo-depth` executor 拥有 `MonocularDepth` 推理器（LiteRT GPU delegate 要求创建/调用/释放同线程，`MonocularDepth.kt:16-17,127-136`）；`MovieAudio` 命令与回调在主线程，音频文件准备用 2 线程 daemon 池（`MovieAudio.kt:31-33`）。控制器用 `sourceVersion/frameVersion/mapVersion` 代际号丢弃过期打开/帧请求（`ViewerController.kt:88-92,239-262`）。
- **图片路径**：选图后在媒体线程解码到 ≤1024 长边 ARGB Bitmap → 按模式取深度（MODEL 单次 `estimate`；QUICK 在 converter 内逐行算；MAP 读灰度图并校验宽高比）→ `StereoConverter.convert` → 生成 SBS Bitmap → 主线程 `frame` 状态 → `StereoSurface`。调强度/换眼序时图片帧缓存可复用（`MediaInput` 图片源缓存 + copy，`MediaInput.kt:127-144`），只重跑合成，不重新解码/推理。
- **视频路径**：播放时钟驱动 `render()` 按 `mediaTime()` 取帧；连续播放用 `PlaybackSize` 按实际处理耗时在每眼长边 256–640 间自适应（起步 384，暂停/精确跳转恢复 640，`PlaybackSize.kt`、`README.md:19`）；深度经 `FrameDepth.forFrame`：尺寸/时间倒退/媒体类型变化时 reset；已有缓存且非首帧时，距上次推理请求 ≥120 ms 才提交新推理，期间复用最近深度（`FrameDepth.kt:38-52`）；seek 时先 collect 丢弃旧请求再取新首帧。
- **v0.1 不做的时序增强**（明确留给 v0.3，避免两周内引入未验证复杂度）：时域 EMA 低通、切镜检测重置、颜色引导上采样、gather warp、深度率 governor。当前「120 ms 节流 + 邻近复用」在 24fps 样片上已有 22.75 发布帧/秒的后台基线（`README.md:45`，口径为 0.2.1 控制器 + 默认强度；深度模式未在该基准中注明，**待 Day9 用统一脚本分模式复测**）。
- **深度输出语义**：模型输出为相对逆深度，经 `resampleInverseDepth` 双线性放大到帧尺寸并按本帧 min/max 归一化到 [0,1]（白近黑远）；输出近似常数（range < 1e-6）时填 0.5，使零视差（`MonocularDepth.kt:157-198`）。模型不提供米制距离，UI 不显示任何「距离/米」数值。

---

## 4. 渲染管线与 DIBR

### 4.1 端到端管线（v0.1 冻结形态）

```
SAF / Intent content URI
  └─ OpenStereoController（单例 State；代际号 + 主线程 Handler）
       ├─ 图片：ImageDecoder（EXIF 方向/sRGB/ARGB_8888，长边 ≤1024）
       └─ 视频：StreamingVideo(MediaExtractor+MediaCodec YUV) 主路径
                或 MediaInput(MediaMetadataRetriever.getScaledFrameAtTime) 兜底
            → 帧 Bitmap（视频每眼长边 256–640 自适应；图片 ≤1024）
            → 深度来源 DepthProvider：
                QUICK = StereoConverter.estimateRow（色彩/纹理/位置先验）
                MODEL = MonocularDepth（256² MiDaS FP16；GPU→XNNPACK→CPU）
                        + FrameDepth（异步/120ms 节流/邻近复用）
                MAP   = 用户灰度图（宽高比 ±2%，白近黑远）
            → StereoConverter.convert(pixels,w,h,strength,swap,depth)
                逐行：amplitude = strength * w * 0.01（硬上限 2% 帧宽）
                z-buffer 近处覆盖 → 亚像素逆采样 → 空洞背景延伸 → alpha 混合
                输出 SBS IntArray(2w×h)
            → Bitmap.createBitmap(2w,h,ARGB_8888)
            → StereoSurface：StereoImage(ImageBitmap, SideBySide)
                → PICO Spatial SDK 6.3.4 把左右半幅分送双眼
       └─ MovieAudio（MediaPlayer 原声；音频时钟；焦点；降级）
```

管线代码全部为 Kotlin/Android 框架 API + LiteRT，**v0.1 不引入 NDK/GLSL/Vulkan**；CPU 逐像素合成在示例分辨率（每眼 384×216 ~ 1024 长边图片）下已有可接受表现，性能预算见 4.5。

### 4.2 DIBR 几何与舒适参数（复用已测试实现，参数产品化）

- **视差幅度**：`amplitude = strength × width × 0.01`，`strength` 由滑块 0–1 控制并 `coerceIn`；硬上限即单眼画宽 2%（`StereoConverter.kt:20`）。默认 `strength=0.45`（与示例真机基准同值，对应约 0.45% 帧宽；1080p 眼宽约 9.7 px，落在 Moonlight 盲测舒适区 0.5–0.6% 附近，参数依据 D2D `:20,119`）。
- **投影方向与眼序**：`amplitude>0` 时左眼取 `row+width`、右眼取 `row`（`swap=false`）；`swap=true` 交换两半输出（`StereoConverter.kt:39-42`）。眼序正确性必须用自制左右异字样片在佩戴/截图下验收（DC C11 串片重影教训）；v0.1 提供「交换双眼」并按文件记忆。
- **遮挡与空洞**：正向目标投影像素写 z-buffer（近处 z 大覆盖），再对每个输出像素按 `sample = x - amplitude*z` 逆采样源帧（亚像素双线性，权重 256 定点）；无观测的空洞段按左右可见表面深度差选择延伸色或渐变填充，避免把前景剪影拖过空洞（`StereoConverter.kt:77-121`）。
- **透明**：混合在 premultiplied-alpha 空间进行，保留 PNG/WebP Alpha（`StereoConverter.kt:124-139`）；验收含透明边缘单测。
- **归零等价**：`strength=0` 走快速复制分支，左右两半与源像素完全相同（`StereoConverter.kt:26-30`），有 `StereoConverterTest` 锁定；「对比原图」按钮即临时置 0 并保存原强度，再点恢复。
- **v0.1 不做 convergence/出屏量独立调节**：单一强度滑块同时控制景深与视差；三档预设（舒适 0.30 / 标准 0.45 默认 / 强 0.80）作为滑块旁的分段快捷档（实现为设置 `strength` 的三个按钮，不新增几何参数），所有档位仍受 2% 硬限约束。

### 4.3 送显与窗口

- 送显组件直接复用 `StereoSurface`：非对照模式用 PICO design 的 `StereoImage` + `TextureLayout.SideBySide`，宽高比按整幅 SBS 的 `pairAspect/2` 传给 `aspectRatio`（`StereoSurface.kt:21-32`）；API 文档：`https://developer.picoxr.com/spatial-api/6.3.4/spatialui/design/com.pico.spatial.ui.design.stereoImage/-stereo-image.html`（README `:21` 已引）。
- 窗口为 Manifest 声明的 `MainPlanarWindow`（`pico.spatial.windowcontainer.style=1` Form.Planar、`defaultsize=1040x740 dp`、`worldscaletype=1`、`materialbackground=1`，照 `AndroidManifest.xml:58-76`）；v0.1 沿用 1040×740 已验证默认尺寸，允许系统标题栏移动与角部缩放；布局用 `BoxWithConstraints` 在宽 ≥900 dp 且调整面板打开时分栏（画面 weight 1 + 316 dp 面板），窄窗时调整区为下方滚动面板（`ViewerScreen.kt:64-148` 已实现响应式断点）。
- 不使用 Full Space/Stage、不做 OpenXR layer；Shared Space 平面窗可与真实房间并存，符合「轻量、秒开、模拟器可评审」。

### 4.4 解码与格式边界（v0.1 如实标注）

- 视频解码走 Android 系统 `MediaCodec`/`MediaMetadataRetriever` 硬解，容器与编码能力以设备 `MediaCodecList` 为准；参考示例设 12,000,000 像素帧上限（`MediaInput.kt:21-23`、`StreamingVideo.kt:18`），超过则报「视频超过预览解码器帧上限」的可理解错误。v0.1 验收矩阵覆盖 H.264 MP4、H.265/HEVC MP4、VP9 WebM 各 ≥1 个自有/CC0 样片；AV1、4K、10-bit/HDR、AC-3/DTS 不在两周承诺内（系统能解则播，音频解码失败走降级）。
- 图片支持 `ImageDecoder` 可解码的 JPEG/PNG/WebP（含 EXIF 旋转）；HEIC/AVIF 依设备能力，失败给明确错误。
- 所有媒体仅经 SAF/content URI 或 `android.resource` 内置样片访问；控制器校验 scheme 仅允许 `content` 与本包 `android.resource`（`MediaInput.kt:36-38`、`MovieAudio.kt` prepare 同口径），不接受任意 file 路径。

### 4.5 性能预算（目标与测量门禁）

设备基线：PICO Space Pro B3110/SM8850P，Shared Space 活跃多窗 `MemAvailable ~4.25 GB`（`docs/SM8850P_OFFLINE_BENCHMARKS.md`，转引自 focusspace-SPEC §8）。参考示例已测：480×270@24fps 样片、强度 0.45，2.681 s 发布 62 帧、中位间隔 43.11 ms/P95 58.73 ms、22.75 发布帧/s，每眼 384×216（`examples/stereo-viewer/README.md:45`）；模拟器音频时钟 57 对记录音频领先中位 19 ms、绝对偏差 P95 33 ms（`README.md:47`，模拟器口径，头戴延迟待实测）。

| 维度 | v0.1 预算/目标 | 测量与门禁 |
| --- | --- | --- |
| 视频发布帧率 | QUICK 档 480×270/24fps 样片 ≥ 20 发布帧/s（复现 README 基线）；MODEL 档同片 ≥ 12 发布帧/s 且播放不卡死；UI 字幕行显示实测转换 fps | 设备测试钩子 + 真机录屏/`dumpsys gfxinfo`；控制器 `fps` 状态（按实际发布新帧计数，`ViewerController.kt:602-608`） |
| 图片出图 | 1024 长边图片：QUICK 合成 ≤ 300 ms；MODEL（MiDaS GPU/CPU）首图 ≤ 3 s（含模型初始化），后续调强度重合成 ≤ 200 ms | 真机计时日志 + `androidTest` 报告；Day9 记录 P50/P95 |
| 推理 | MiDaS 256² 单次推理后端名/P50/P95 ms 由 `DeviceMediaTest`/`NeuralPlaybackTest` 输出；GPU 不可用时 XNNPACK/CPU 路径功能正确 | 测试报告存档进 `docs/soak-openstereo-<date>.md`（设备序列号脱敏） |
| 显示/交互 | 控件拖拽与面板滚动 App 帧 P90 ≤ 11.1 ms（90 Hz 周期）、Janky < 5%；滑块拖拽无明显卡顿 | `adb shell dumpsys gfxinfo io.github.boulea7.openstereo reset` 分段采样（命令由用户执行） |
| 内存 | 运行 PSS 稳态 ≤ 500 MB（模型 mmap + 帧 Bitmap 工作集）；soak 末 10 分钟均值较第 5–10 分钟增长 < 20%，无单调泄漏 | 每 5 分钟 `dumpsys meminfo`；`spacepro xr soak-test --package io.github.boulea7.openstereo --duration 1800 --interval 30 --json` |
| 包体 | Release APK ≤ 80 MB（MiDaS FP16 32.0 MiB + LiteRT 运行时原生库约 7 MB 量级〔Depthray APK 内 `libtensorflowlite_jni.so` 4.48 MB、`libtensorflowlite_gpu_jni.so` 2.59 MB，D2D `:43`〕+ 三个原创/PD 样片合计约 217 KB + 图标） | `unzip -l` 核对；`python3 -I tools/vibelab_check.py` 对齐检查 |
| 热/稳定 | 30 分钟循环（视频 QUICK+MODEL 各半、图片反复调强度/换眼序、面板开关）0 崩溃/ANR；`dumpsys thermalservice` 无 THROTTLING/SEVERE/CRITICAL | 第 10.2 节 soak 脚本 |
| 启动 | 冷启动到主界面（含内置样片首帧）≤ 3 s；模型不预加载（切到 MODEL 才初始化，避免首启开销） | `am start -W` TotalTime + 录屏核对 |

---

## 5. 播放控制与原声

### 5.1 媒体时钟与播放状态机

- 时钟口径（沿用 `ViewerController.mediaTime()`，`ViewerController.kt:495-501`）：有可用音轨且音频活跃时，画面时间以 `MovieAudio.positionMs()`（Android `MediaPlayer` 媒体时钟）为准；无音轨/音频失败/音频中断时，用 `anchorMs + (SystemClock.elapsedRealtime() - anchorTime)` 推算；暂停/跳转/打开新文件时重建 `anchorMs/anchorTime`。模型准备或等待首帧期间时钟冻结在 `anchorMs`，避免画面与音频不同步起跑（示例 0.3.0 模拟器实测模型冷启动时画面与音轨均从零开始，`README.md:47`）。
- 状态：`READY`（已选媒体、首帧就绪、图片或视频暂停态）→ `PLAYING`（视频；图片无播放态）→ `PAUSED`（用户暂停或音频焦点丢失）→ `ENDED`（音频/时钟到结尾；再按播放回到 0）；打开新 URI 走 `OPENING`（`loading=true`）→ 成功 `READY/PLAYING` 或失败 `ERROR`（保留旧可用源直到新源首帧成功，`requestOpen/decodeCandidate` 的代际与「旧解码器保持到真实首帧」语义，`ViewerController.kt:239-285`）。
- 生命周期：`ViewerActivity.onResume → controller.resume()`（进入播放：重建音频、按状态启动）、`onPause → controller.pause()`（记录位置、关音频、停帧循环、深度缓存 reset）、`onDestroy → detach/release`（释放解码器/推理器/音频/Bitmap）；`Application` 持有单例控制器与 `DefaultWindowContainer`（`ViewerActivity.kt:13-70`）。

### 5.2 播放/暂停/跳转/进度条（C7 差评回归重点）

- **播放/暂停**：主按钮在播放/暂停间切换；`togglePlay()` 处理结尾重播（`from >= durationMs` 时锚点归零、清 `endedAudio`）、暂停音频、重置等待首帧与模型准备（`ViewerController.kt:461-475`）。等价键盘：主界面聚焦播放按钮时 `Space/Enter`；v0.1 新增全局快捷键 `Space`（视频且焦点不在滑块/按钮时切换播放）、`←/→` 快退/快进 5 s（Shift ±15 s）、`M` 静音、`S` 不占用（无第二窗）——在 `OpenActivity` 的 `onKeyDown`/Compose `KeyEvent` 中实现并写测试/手工矩阵；手柄扳机与裸手捏合走 PICO design/Compose 点击链。
- **进度条**：Compose `Slider`，`modifier.sizeIn(minHeight = 62.dp).semantics { contentDescription = "播放位置" }`；拖拽中用本地 `drag` 状态显示时间与位置、**不**逐帧 seek（避免 seek 风暴），`onValueChangeFinished` 才调 `controller.seek(ratio*duration)`（`ViewerScreen.kt:262-299`）。产品化修正 C7：滑块拇指尺寸固定上限（不随面板靠近放大）、轨道命中高度 ≥ 48 dp 视觉 + 62 dp 触摸热区、拖拽时拇指不超出轨道；新增 `ProgressBarLayoutTest`（布局/语义）与真机拖条验收（DC C7，`docs/clones/DEPTHRAY_COMPARISON.md:147`）。
- **跳转**：`seek(positionMs)` clamp 到 `[0,durationMs]`；暂停音频、写检查点、`audio.seekTo`、重置 `FrameDepth` 与关闭流式解码器（`closeStreaming()`）、`updateFrame(exact=true)` 立即出精确帧（`ViewerController.kt:477-493`）；`StreamingVideo` seek 用 `SEEK_GAP_US=900_000` 与 `OPTION_CLOSEST` 类策略保证落点（`StreamingVideo.kt:21`）。
- **时间显示**：`clock(ms)` 格式 `m:ss`，≥1 小时 `h:mm:ss`（`ViewerScreen.kt:255-259`）；进度文案与 `contentDescription` 走中英键表。

### 5.3 原声、音频焦点与降级（任务明确要求「原声」）

- v0.1 **保留视频原声音轨，不做音轨替换/配音/合成**。`MovieAudio`（342 行，MIT vendored）封装：`MediaPlayer` + `AudioAttributes`（`USAGE_MEDIA`/`CONTENT_TYPE_MOVIE`）、`AudioFocusRequest`、异步 `prepare(uri, onReady)`、`play(atMs)`/`pause()`/`seekTo()`/`setMuted()`/`positionMs()`/`close()`；URI 校验仅 content/本包 resource（`MovieAudio.kt:36-56`）。
- 音轨探测：`MediaMetadataRetriever.METADATA_KEY_HAS_AUDIO` 优先，不确定时用 `MediaExtractor` 枚举轨道并以 `MediaCodecList.findDecoderForFormat` 判断系统是否有解码器（`MediaInput.kt:153-170`）；无音轨视频不显示静音按钮、画面走纯时钟。
- 焦点与异常三路径（均有现成设备测试 `AudioSyncTest` 5 例）：① 焦点 transient 丢失 → 暂停 + 中文提示，用户点播放或「静音继续」恢复；② 音频准备/播放失败（含 AC-3 等无解码器）→ `failedAudio=true`，提示「无法播放此音轨，画面将继续。」，画面时钟独立运行；③ 播放自然结束 → `audioEnded` 对齐到 duration，停在末帧。
- 静音：`muted` 状态持久化到 `ResumeEntry`；`MediaPlayer.setVolume(0f/1f)` 或 `setMuted`（按 vendored 实现）；静音不影响画面时钟。
- 验收：内置 `sample_sync.mp4`（H.264 480×270@24 +  mono 48 kHz AAC，三灯三音符标记，`art/README.md:21-37`）用于音画同步回归；真机佩戴测量扬声器延迟与音画偏差并记录（模拟器 P95 33 ms 不可替代头戴数据，`README.md:47,53`）。

---

## 6. 空间交互与屏幕流程

### 6.1 表面清单与窗口拓扑

v0.1 采用**单主窗 + 窗内调整面板**的稳妥拓扑（与已验证的 stereo-viewer 0.4.0 同构，两周内不引入未验证的 Subwindow/多容器 DSL）；多窗片库/控制副窗归 v0.2。

| 表面 | 形态 / id | 默认尺寸 | 角色 |
| --- | --- | --- | --- |
| **W1 OpenStereo 放映窗** | 主 Planar `WindowContainer`，Manifest meta id `MainPlanarWindow`、style=1、materialbackground=1 | 1040×740 dp（沿用已验证值；可系统拖拽移动/缩放） | 品牌顶栏（名称 + 打开文件 + 调整开关）、立体画面区（`StereoSurface`）、标题/模式/转换 fps 字幕行、视频控制条（播放/暂停/静音/进度/时间）、调整面板（宽屏 ≥900 dp 右侧 316 dp 分栏；窄屏下方滚动） |
| 系统文件选择器 / 「打开方式」 | 系统 Activity / Intent | — | SAF 选片、选深度图；跨应用 content 调起 |
| （v0.2）片库窗 + 控制 Subwindow | 固定 id `openstereo_library` / `Subwindow` | — | 全源期交付，本版不建入口 |

窗口生命周期与返回：Activity `configChanges` 覆盖 `screenSize|smallestScreenSize|screenLayout|orientation|density|uiMode|keyboardHidden|navigation|keyboard`、`launchMode=singleTask`、`enableOnBackInvokedCallback=true`（照 `AndroidManifest.xml:35-39`）；`OnBackInvoked`/Esc 优先级：调整面板打开时先关面板 → 有错误/恢复卡时清除 → 视频播放中按返回弹「退出播放？」确认（v0.1 可简化为直接 `onPause` 并保留最近记录，不做确认卡，避免新增 UI 工作量；**决策：v0.1 返回键 = 关闭调整面板；面板关闭时返回 = 系统默认退到后台，控制器 `onPause` 落检查点**）。

### 6.2 三分钟评审主流程（评委路径）

```
启动 OpenStereo（W1 暗色放映室；首屏即内置 NPS 公共领域照片「Dead Mesquite」（荒漠枯树）的立体预览或空态引导）
  → 点「打开文件」→ 系统选择器选一个本地视频（或用内置「光影习作」4 秒样片）
  → 首帧解码 → 默认 QUICK 档立即出 SBS 立体画面（佩戴即见分眼；平面截图见左右并排）
  → 打开「调整」→ 切「模型」→ 显示「正在准备模型…」→ MiDaS 首帧后画面按深度重投影
  → 拖「立体强度」0→100%：画面视差连续变化；拖到 0 点「对比原图」逐像素还原
  → 点「交换双眼」：左右半幅互换（用自制眼序标记片可验）
  → 视频控制：暂停（画面/声音冻结）→ 拖进度条跳转 → 播放；点静音
  → 切回照片：打开一张照片 → 切「模型」→ 可选「打开深度图」选自备灰度图
  → 杀进程重开 → 「继续上次」恢复 URI/位置/强度/眼序/模式
```

### 6.3 首启、空态与样片

- 首启不弹任何权限（Manifest 零 `uses-permission`，仅 `uses-feature vr.headtracking required=false`）；默认加载内置 `sample_photo`（NPS 公共领域「Dead Mesquite」1024×768 WebP）并以 QUICK 档渲染，保证首帧有内容、评审无需自备文件（与示例 `useSample(false)` 同，`ViewerController.kt:194-198`）。
- 顶栏「打开文件」为主 CTA；调整面板底部提供三个内置样片入口：照片（Dead Mesquite 荒漠枯树）、光影习作（原创 4 s 运动片 `sample_motion.webm`）、声画同步（`sample_sync.mp4`，用于音画验收）——样片资产随仓 MIT/PD 且体积合计约 217 KB。
- 首次启动在画面下方显示一行可关闭引导：「选择本地照片或视频，所有深度计算都在头显上离线完成；戴上头显即可看到左右眼立体画面。」不遮罩、不阻断。
- 最近文件恢复卡：`ResumeStore.read()` 有记录且 URI 授权仍有效时，画面上方显示「继续上次：<文件名>」与「重新打开」；授权失效（如 U 盘移除）显示「上次文件的访问权限已失效，请重新选择」（`ViewerController.kt:209-220`、`openFailed` 文案）。

### 6.4 深度调整与眼序交互细节

1. 深度模式分段按钮（快速/模型）：模型档在模型资产缺失（构建异常）时禁用并标注；切换到 MODEL 且强度 >0 时才初始化推理器（`prepareCurrentModel`，`ViewerController.kt:502-505`），切走/强度 0 时暂停音频等待语义但不销毁模型（控制器内 `FrameDepth` 随媒体生命周期）。
2. 强度滑块：拖动中每 ≥0.05 变化调 `setDepthStrength` 实时重合成（图片即时；视频下一帧生效），右侧百分比实时更新；松手持久化检查点；滑块聚焦后键盘 `←/→` ±1%、Shift ±5%（Compose Slider 原生支持方向键，补语义标签）。
3. 三档快捷分段（舒适 30%/标准 45%/强 80%）与滑块双向同步；任何档位 amplitude 不超过 2% 硬限（几何层 clamp，UI 不可绕过）。
4. 「对比原图」：按下/点击临时 `strength=0`（保存 `comparisonStrength`），按钮变「恢复立体」；再次点击恢复（`ViewerScreen.kt:308-315`）。
5. 「交换双眼」为开关态按钮（chosen 高亮），切换后立即重合成并持久化；「左右对照」开关把 `StereoImage` 换成普通 Image 显示完整 SBS，用于平面截图/无佩戴时检查。
6. 图片专属「打开深度图/更换深度图/使用深度图/移除」：深度图选择器只收 `image/*`；宽高比偏差 >2% 或解码失败给中文错误「请选与照片宽高比相同的灰度图，近处为白色。」（`ViewerController.kt:411-414`）。

### 6.5 输入等价映射表

| 操作 | 裸手眼手 | 手柄 | 物理键盘（v0.1 新增全局键） |
| --- | --- | --- | --- |
| 打开文件/深度图 | 注视按钮 hover + 捏合 | 射线 + 扳机 | Tab 焦点 + Enter/Space |
| 调整面板开关 | 顶栏「调整」捏合 | 扳机 | `G`（gear/调整）或 Tab |
| 深度模式/档位/开关 | 分段控件捏合 | 射线 | Tab + Enter/方向键 |
| 立体强度 | 滑块拇指捏合拖拽 | 射线拖拽/摇杆 | 聚焦后 `←/→`（±1%，Shift ±5%） |
| 播放/暂停 | 主按钮捏合 | 扳机 | 按钮聚焦 `Space/Enter`；全局 `Space`（焦点不在滑块时） |
| 跳转 | 进度条拖拽 | 射线拖拽 | `←/→` ±5 s；`Shift+←/→` ±15 s |
| 静音 | 静音按钮 | 扳机 | `M` |
| 交换双眼/对照 | 开关按钮 | 扳机 | Tab + Enter |
| 关闭调整面板/返回 | 系统返回手势 | 手柄 B | `Esc` |

三通道必须各走通一遍「选片 → 切模型 → 拖强度 → 交换眼序 → 暂停 → 跳转 → 静音」全流程（第 9.4 真机矩阵）；PICO design/Compose 控件自带 gaze-hover 与捏合输入链，模板不需要自定义指针/手势代码（与 focusspace-SPEC §3.1 同一已验证结论）。

### 6.6 文案与错误状态原则

全部提示为完整中文句子 + 可执行下一步，中英键表覆盖；典型键：`app_name`（OpenStereo）、`open_file`（打开文件）、`adjust`（调整）、`depth_quick/model/map`、`strength`（立体强度）、`compare_original`（对比原图）、`swap_eyes`（交换双眼）、`pair_preview`（左右对照）、`play/pause/mute/unmute`、`position`（播放位置）、`preparing_model`（正在准备立体画面…）、`opening_media`（正在读取画面…）、`pick_media_hint`（选择照片或视频）、`audio_failed`（无法播放此音轨，画面将继续。）、`audio_interrupted`（声音已被中断。可重新播放，或静音继续。）、`map_aspect`（请选与照片宽高比相同的灰度图，近处为白色。）、`media_unreadable`（无法打开此文件。请选择可读取的照片或系统支持的视频。）、`uri_expired`（上次文件的访问权限已失效。请用「打开文件」重新选择。）、`frame_limit`（视频超过预览解码器帧上限，请选择更小分辨率的文件。）。错误用 `semantics { liveRegion = LiveRegionMode.Polite }` 播报，不使用弹窗打断；错误条在画面区与调整面板顶部各有挂载点（示例 `MediaFailure` 已处理）。

---

## 7. 架构与复用边界

### 7.1 技术栈选型：Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose + LiteRT（选定）

| 维度 | 选定方案（与 stereo-viewer 基线对齐） | 不选/延后 |
| --- | --- | --- |
| 空间 UI 与分眼输出 | PICO Spatial BOM 6.3.4（core/foundation/ui.platform/ui.foundation/ui.design）；`DefaultWindowContainer` + `PicoTheme` + `StereoImage(SideBySide)`；PICO design 按钮/滑块自动接 gaze-hover+捏合 | WebSpatial/React：团队无播放器产品仓基线，WebGL 分眼与 LiteRT 桥接需额外验证；v0.2 再评估 |
| 深度推理 | Google LiteRT 1.4.2（`com.google.ai.edge.litert:litert` + `litert-gpu`），TFLite FP16 MiDaS；GPU delegate→XNNPACK→CPU 三级回退 | ONNX Runtime + QNN/NPU（ORT≥1.24.4 避 SM8850P SIGILL 坑）列 v0.3（D2D `:24`）；不引入 NDK |
| 解码/取帧 | `MediaExtractor`+`MediaCodec` 字节缓冲（StreamingVideo）为主，`MediaMetadataRetriever.getScaledFrameAtTime` 与 `ImageDecoder` 兜底 | Media3/ExoPlayer 列 v0.2（全格式/字幕/TrackSelector 时引入，Apache-2.0）；v0.1 自研取帧已带 22+ 设备/ JVM 测试 |
| 音频 | 框架 `MediaPlayer` + `AudioFocusRequest`（vendored `MovieAudio`） | Media3 音频、FFmpeg/LGPL 兜底列 v0.2 |
| 持久化 | `SharedPreferences("last_external_media")` + 持久化 URI 授权（vendored `ResumeStore`） | DataStore/Room 列 v0.2 片库期 |
| 构建/质量 | AGP 8.13.2 / Kotlin 2.1.20 / Gradle 8.13 / JDK 17+（本机 JDK 21 跑单测）；JUnit 4.13.2；AndroidX test runner 1.7.0 + ext-junit 1.3.0 | 不引入 Compose BOM 之外的 UI 库、Coil/Glide（无网络图片）、OkHttp（无网络） |

依赖坐标与仓库白名单逐字照抄参考示例 `gradle/libs.versions.toml` 与 `settings.gradle.kts`：仓库仅 `google()`、`mavenCentral()`、`gradlePluginPortal()` 与 `https://artifact.bytedance.com/repository/Volcengine`，`repositoriesMode=FAIL_ON_PROJECT_REPOS`；保留 Spatial 所需的 Compose 聚合排除块（`app/build.gradle.kts:67-74`）。

### 7.2 仓库与包结构（新建 `openstereo-xr`，以 stereo-viewer 为内核基线）

```
openstereo-xr/
├── LICENSE                         # MIT（Copyright (c) 2026 {{发行主体}}）
├── THIRD_PARTY_NOTICES.md          # kit/stereo-viewer MIT 快照、MiDaS MIT、EfficientNet Apache-2.0、
│                                   # litert-community MIT、LiteRT Apache-2.0、PICO SDK EULA、NPS PD 照片
├── ASSET_CREDITS.md                # 样片/照片/图标逐条登记（路径/URL/作者/许可/复制日期/哈希）
├── README.md / PRIVACY.md / vibelab.yaml（如走 Vibe Lab）
├── build.gradle.kts / settings.gradle.kts / gradle/wrapper（8.13）/ gradle/libs.versions.toml
├── tools/
│   ├── prepare_model.py            # vendored + 改默认目标路径/包名（固定 SHA 校验）
│   ├── check_model.py              # vendored（桌面 CPU 推理层次/一致性检查）
│   ├── make_icon.py / make_poster.py（从 cloudbreath/focusspace 工具链复制改造，Pillow + Noto Sans SC OFL）
│   └── spatial-lint/               # 从 pico-space-pro-kit-claude/tools/spatial-lint 复制（MIT，零依赖 Node）
├── scripts/ check-ip-gate.sh / zero-leak-audit.sh / verify-licenses.sh
├── store/                          # icon-1024、poster-2560x1440、square-1024、detail-*.jpg、demo.mp4
└── app/
    ├── build.gradle.kts            # applicationId io.github.boulea7.openstereo；minSdk 35；
    │                               # versionName 0.1.0/versionCode 1；LiteRT 1.4.2；preBuild 模型任务
    └── src/main/
        ├── AndroidManifest.xml     # 零 uses-permission；MainPlanarWindow 1040x740；VIEW/SEND filters；
        │                           # R1001 meta；experimental=1；allowBackup=false；uses-native-library libOpenCL required=false
        ├── assets/
        │   ├── midas_small_256_fp16.tflite（构建时由脚本 staged 到 generated/depth-assets）
        │   ├── model-licenses/（MiDaS-MIT.txt、EfficientNet-Apache-2.0.txt、LiteRT-NOTICES.txt、ATTRIBUTION.txt）
        │   └── （样片在 res/raw：sample_photo.webp、sample_motion.webm、sample_sync.mp4）
        ├── res/ (values/strings.xml 英文默认? 与 values-zh-rCN/strings.xml 中文 app_name；
        │          drawable/ 自绘矢量与 R1001 三层 mipmap；values/drawables_3d.xml 数组)
        └── kotlin/io/github/boulea7/openstereo/
            ├── OpenApplication.kt        # 持有 OpenStereoController；launch(DefaultWindowContainer){PicoTheme{...}}
            ├── platform/OpenActivity.kt # SpatialLaunchActivity；OpenDocument 两个 picker；Intent 接收；生命周期；键盘快捷键
            ├── app/OpenStereoController.kt / OpenState.kt   # 由 ViewerController 产品化改名+键盘/预设/双语
            ├── media/ MediaInput.kt / StreamingVideo.kt / PlaybackSize.kt   # vendored 快照
            ├── depth/ MonocularDepth.kt / FrameDepth.kt / DepthModels.kt   # vendored + 模型清单
            ├── stereo/ StereoConverter.kt / StereoSurface.kt               # vendored（核心几何，逻辑零改动）
            ├── audio/ MovieAudio.kt                                         # vendored
            ├── data/ ResumeStore.kt                                        # vendored（键名可保留 last_external_media 或迁移）
            ├── i18n/ OpenStrings.kt（中英键表，替代散落 text(zh,en)）
            ├── tokens/ OpenTokens.kt（暗色放映室色板/尺寸/动效）
            └── ui/ OpenStereoScreen.kt / Projection.kt / PlaybackBar.kt / AdjustPanel.kt /
                     ResumeCard.kt / ErrorBanner.kt / OpenGuide.kt
        ├── test/kotlin/...          # vendored 24 测试改包名 + 新增 OpenStrings/快捷键/预设测试
        └── androidTest/kotlin/... # vendored 22 测试改包名（MediaTestRunner 专用 Application 不开窗）
```

### 7.3 分层、线程与状态

- 依赖方向 `platform(Activity) → ui(Compose) → app(Controller/State) → media/depth/stereo/audio/data（vendored 内核，不 import Android Compose）`；`StereoConverter` 与 `PlaybackSize` 是纯 Kotlin（仅 `kotlin.math`），JVM 可测；`MonocularDepth/MediaInput/MovieAudio` 依赖 Android 框架但逻辑集中、可仪器测试。
- 状态暴露沿用控制器的 `mutableStateOf` 字段（Compose 直接观察），不引入协程/Flow 重写；后台工作全部经 `HandlerThread` 与单线程 executor；主线程零文件 IO、零解码、零推理。
- 资源生命周期：模型 `Interpreter`/`GpuDelegate` 在深度线程创建与关闭（`AutoCloseable`，`FrameDepth.close` → `MonocularDepth.close`）；`MediaCodec`/`MediaExtractor`/`MediaMetadataRetriever`/`MediaPlayer` 在换源/暂停后台/销毁时 release；Bitmap 所有权清晰（控制器 `frame` 为发布给 Compose 的不可变快照，合成后源帧可回收；`FrameDepth` 提交推理前 `bitmap.copy` 快照并在任务结束 recycle）。
- 不引入任何网络库与权限；CI  grep 门禁确认 main 源码无 `HttpURLConnection|OkHttp|Retrofit|Firebase|Bugly|Sentry`。

### 7.4 对 `examples/stereo-viewer` 的复用清单与许可边界

参考示例位于**另一个本机仓库** `/Users/ln/Developer/Personal/pico-space-pro-kit/examples/stereo-viewer`（任务指定只读参考；本工作树 `pico-space-pro-kit-claude` 内也有同名示例的较早快照，DC 以 0.3.0 为证据基线；本 SPEC 的代码事实以任务指定的原始 kit 检出 0.4.0 为准）。kit 根 LICENSE 为 **MIT, Copyright (c) 2026 Boulea7**（本次读取 `/Users/ln/Developer/Personal/pico-space-pro-kit/LICENSE` 首行）；示例 `art/README.md` 明确其 SVG/渲染器/运动样片使用仓库 MIT 许可，NPS 照片为公共领域。

| 复用文件/资产 | 复用方式 | 许可与义务 |
| --- | --- | --- |
| `StereoConverter.kt`（DIBR 几何全部） | **复制冻结快照**，改包名；逻辑零改动（产品化只在调用层加预设） | MIT；文件头加 `OPENSTEREO-VENDOR` 声明 + 保留版权；`THIRD_PARTY_NOTICES.md` 附 MIT 全文与源 commit |
| `MonocularDepth.kt`、`FrameDepth.kt` | 复制快照改包名；模型文件名常量保持 `midas_small_256_fp16.tflite` | 同上；内含 LiteRT API 调用，LiteRT 为 Apache-2.0 |
| `MediaInput.kt`、`StreamingVideo.kt`、`PlaybackSize.kt` | 复制快照改包名 | MIT |
| `MovieAudio.kt` | 复制快照改包名（音频焦点/时钟/降级完整保留） | MIT |
| `ResumeStore.kt`、`ResumeEntry` | 复制并扩展设置键（语言外的强度预设等已在 Entry 内） | MIT |
| `StereoSurface.kt` | 复制后接入 `OpenTokens`/语义文案 | MIT；`StereoImage` API 属 PICO SDK EULA |
| `ViewerController.kt`/`ViewerScreen.kt` | **不整体复制**：作为交互与状态机蓝本，在新包内重写为 `OpenStereoController`/`OpenStereoScreen`（顺带完成 i18n 键表、键盘快捷键、暗色主题、进度条命中修正）；其中可逐段沿用的状态机/时钟/代际逻辑按 MIT 快照处理并在 NOTICE 说明 | MIT（重写中复制的代码段同样受 MIT 覆盖，保留声明） |
| `scripts/prepare_model.py`、`check_model.py` | 复制并改输出目录/包名；固定 SHA 与 URL 不变 | MIT（脚本仅用 Python 标准库/可选 ai-edge-litert） |
| `app/src/main/assets/model-licenses/*` | 原样复制四份许可文本 | MiDaS MIT / EfficientNet Apache-2.0 / litert-community MIT / LiteRT Apache-2.0 |
| `res/raw/sample_motion.webm`、`sample_sync.mp4`、`sample_photo.webp` | 复制到新仓 `res/raw`；在 `ASSET_CREDITS.md` 登记（原创 MIT 生成脚本 `art/render_motion.py`/`render_sync_sample.py` 一并复制到 `tools/` 可复现；NPS 照片附 NPGallery 链接与 PD 声明） | 前两者 MIT（原创）；照片 Public Domain（美国 NPS） |
| R1001 图标三层/SDF 管线与 `art/render_icons.py` | 复制管线后用 OpenStereo 原创品牌源重渲染（不沿用 Parallax 品牌标记） | 脚本 MIT；新图标原创 MIT；PICO 图标规范见 `https://developer-cn.picoxr.com/document/spatial-design/app-icon/` |
| `tools/spatial-lint`、`vibelab_check.py`（后者在 cloudbreath-xr） | 从 kit-claude/tools 与 cloudbreath-xr/tools 复制工具脚本 | 随来源 MIT；不进 APK |

**复用方式决策：vendoring 冻结快照（与 FocusSpace 复用云息内核、TraceSpace 复用 tracing-table 同一矩阵既定模式，见 `docs/clones/focusspace-SPEC.md` §5.4）**：v0.1 工期两周，建共享库/子模块不可行（Vibe Lab 云构建只拉单仓 + 公开 Maven，`docs/clones/focusspace-SPEC.md:343-345`）；复制后随仓带全部 JVM/设备测试锁定正确性，Day1 记录源仓库 commit SHA 与文件哈希台账；赛后若 stereo-viewer 内核修复，按文件 diff 人工合并并跑两边测试。**不修改 vendored 几何/推理逻辑**（包名与文件头除外），产品差异全部在新 UI/控制器/i18n/品牌层，保证「复用边界」可审计。

### 7.5 红线来源（一行代码/一个权重都不进本仓）

- `Gilleece/moonlight-android-xr`（GPL-3.0）、`NorthBoundWisdom/immivio`（GPL-3.0）、`tB0nE/nightfall`（GPL-3.0）：只读文档化参数（视差 0.5–0.6%、深度率、governor 思路），不复制 Kotlin/C/GLSL、不复制其模型转换脚本代码（v0.3 若做 ZipDepth 导出，按 D2D `:71` 记录的图改写方向用我们自己的脚本实现）。
- `AlistGo/alist`（AGPL-3.0）、`jellyfin/jellyfin` 服务端（GPL-2.0）、`mpv` 默认构建（GPLv2+）、`ntfs-3g`（GPL-2.0）：v0.1 完全不涉及；v0.2 按 DC §5.2 分轨。
- Depth Anything V2 Base/Large/Giant、DA3 Giant/Nested 等 CC-BY-NC 权重：不进分发物。
- Depthray/4XVR/MOON/Skybox/DeoVR/NEX/Thru3D 等商业应用的代码、资源、图标、截图、文案、名称、包名：不反编译业务代码、不复制资产；`scripts/check-ip-gate.sh` 扫描 `app/` 与仓根物料无对标产品名与第三方影视/游戏 IP 词（`docs/` 规格文档白名单）。

---

## 8. 数据与隐私（离线优先）

### 8.1 本地持久化模型

沿用 `ResumeStore`（SharedPreferences 文件名 `last_external_media`，MODE_PRIVATE）的 `ResumeEntry` 字段：`uri`、`title`、`video`、`durationMs`、`positionMs`、`strength`（默认 0.45，clamp 0–1）、`swapped`、`previewPair`、`muted`、`depthMode`（`QUICK/MODEL/MAP`）、`mapUri`（仅图片）；v0.1 新增 `strengthPreset`（可选，与滑块值互导）与 `highContrast`/`reduceMotion` 两个无障碍开关（可放同一 SharedPreferences 或新 `openstereo_settings`，实现时二选一并在 README 记录）。URI 授权经 `ContentResolver.takePersistableUriPermission`（OpenDocument 返回的可持久授权）保存；读取前检查 `persistedUriPermissions`，失效则引导重选（`ResumeStore.kt:60-100`）。检查点写入节流：播放中每 5 s 与暂停/跳转/换源/`onPause` 时写（`checkpoint(at, force)`，`ViewerController.kt:355-372`）。`android:allowBackup="false"`，卸载即清除；不收集任何使用数据。

### 8.2 权限与网络边界

Manifest 不声明任何 `uses-permission`（与 stereo-viewer 一致，`AndroidManifest.xml:1-79` 全文无权限声明）；仅 `<uses-feature android:name="android.hardware.vr.headtracking" android:required="false"/>` 与 `<uses-native-library android:name="libOpenCL.so" android:required="false"/>`（LiteRT GPU delegate 可选依赖）。不声明 `INTERNET`，应用技术上无法联网；模型与样片全部随 APK 或构建时从固定 URL 拉取（**仅构建机网络，运行期离线**）。CI 门禁确认无网络/分析 SDK。SAF 是唯一文件访问通道，不申请存储权限。

### 8.3 隐私政策与商店问卷

`PRIVACY.md` 用简体中文写、可正常打开，结构对齐矩阵规范：核心承诺（无账号/无网络权限/无数据收集/无广告/无崩溃分析；媒体与深度处理全部在设备本地；设置与播放位置仅存应用私有 SharedPreferences；模型为开源许可资产）、权限逐项说明（无运行时权限；SAF 由系统文件选择器授权）、第三方组件（PICO Spatial SDK 与 LiteRT/AndroidX 为平台/基础库，不通过它们发送用户数据；PICO SDK EULA 说明）、用户权利（卸载即删除全部数据；清除应用数据）、联系方式 `{{联系邮箱}}`、隐私政策网址 `{{隐私政策网址}}`、发行主体 `{{发行主体}}`、生效日期与版本。商店隐私问卷与 PRIVACY 口径一致；Devpost/Vibe Lab 表单中的作者/主体信息由用户填写。

---

## 9. 测试计划

### 9.1 JVM 单元测试（`app/src/test`，`./gradlew testDebugUnitTest`，JDK 21）

vendored 测试随包名迁移后必须全绿（参考示例当前五份结果 XML：24 测试 0 失败，`examples/stereo-viewer/app/build/test-results/testDebugUnitTest/`）：

| 测试类（来源） | 用例数 | 覆盖点 |
| --- | ---: | --- |
| `StereoConverterTest`（vendored） | 6 | 视差方向（左/右位移符号）、`swap` 交换、强度 0 左右与原图逐像素一致、强度 clamp、透明 Alpha 混合、前景 z-buffer 覆盖、遮挡空洞补色 |
| `PlaybackSizeTest`（vendored） | 7 | 长边拟合、上限 1920、旋转 90/270 交换宽高、自适应档位边界 |
| `MonocularDepthTest`（vendored） | 3 | `resampleInverseDepth` 尺寸/归一化、常数输出填 0.5、非法输入抛异常 |
| `MediaInputTest`（vendored） | 3 | `frameTimeUs` clamp、`FrameSize.fitted`、音轨探测辅助逻辑 |
| `ViewerLaunchTest`（vendored） | 5 | 控制器/启动相关纯逻辑（按新包名与新控制器适配） |
| `OpenStringsTest`（新增） | ≥4 | zh/en 键集合一致、无遗漏参数化键；扫描 main 源码用户可见中文仅经 `OpenStrings`/`res`（注释除外） |
| `OpenPlaybackPolicyTest`（新增） | ≥5 | 快捷键映射纯函数（±5s/±15s clamp、Space 播放切换条件）、强度预设与滑块互导、三档均不超 2% 硬限 |
| `ResumeStoreCodecTest`（新增/迁移） | ≥4 | `ResumeEntry` 归一化（强度 clamp、MAP 模式无图回退 QUICK、视频才有位置）、坏字段默认值 |

### 9.2 仪器测试（`app/src/androidTest`，Space Pro；专用 `MediaTestRunner` 不打开空间窗口）

移植并跑通参考示例 7 个 androidTest 类共 22 个 `@Test`（本规格基线快照 grep 计数；核对代理 2026-12-04 复核：参考 kit 当日 13:38 提交 `a32102a` 后增至 25 个、`ResumeStoreTest` 为 8 个，见第 15 章复核注记）：`DeviceMediaTest`（4：系统解码多时刻、双眼图差异、本机 MiDaS 推理并记录后端/用时）、`NeuralPlaybackTest`（1：模型播放链路）、`AudioSyncTest`（5：时钟/跳转/后台/静音恢复/音轨失败）、`ResumePlaybackTest`（3）、`ResumeStoreTest`（5：真实 SharedPreferences 与授权）、`SequentialPlaybackTest`（2）、`AdaptivePlaybackTest`（2）。新增：

- `OpenManifestTest`：断言无 `uses-permission`、`INTERNET` 缺失；`pico.spatial.use_experimental_api=1`、R1001 meta、MainPlanarWindow 1040×740、VIEW/SEND filters 存在；Activity `configChanges`/`singleTask`。
- `OpenModelAssetTest`：APK 内 `midas_small_256_fp16.tflite` 长度 = 33,507,904 且 SHA-256 = `bec9bce7…890ca`；`model-licenses/` 四份文本存在。
- `OpenStereoInstrumented`（真机手工辅助）：自制眼序标记片（左右半幅分别画「L」「R」与不同颜色，用 `tools/make_eye_mark.py` 生成，原创）经合成后断言左右半幅标记位置与 `swap` 语义一致。

设备测试不在 CI（无真机）；Day9 在 Space Pro 由用户执行 `adb shell am instrument -w io.github.boulea7.openstereo.test/...MediaTestRunner`，输出附入 soak/验收报告。Agent 不运行 adb。

### 9.3 静态门禁与 CI

- GitHub Actions（`ubuntu-latest` + JDK 21 + Android SDK 35）：`./gradlew testDebugUnitTest assembleDebug assembleRelease assembleDebugAndroidTest`；`node tools/spatial-lint/cli.mjs --strict .`（60 dp 热区、语义标签、滚动兜底等）；`python3 -I tools/prepare_model.py`（CI 可拉模型或用缓存；模型不入库）；`scripts/check-ip-gate.sh`、`scripts/zero-leak-audit.sh`、`scripts/verify-licenses.sh`（依赖许可扫描无 GPL/AGPL；LiteRT/AndroidX/Kotlin/Spatial 坐标台账）。
- 本机构建口径（与矩阵一致）：`JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 ANDROID_HOME=$HOME/Library/Android/sdk ./gradlew --offline assembleDebug testDebugUnitTest`（模型已 staged 后可离线）；云构建 JDK 17 跑 `./gradlew assembleRelease`。
- 桌面模型检查（可选，复刻 `MODEL.md:11-20`）：`uv run --isolated --with ai-edge-litert==2.2.0 --with pillow python scripts/check_model.py --report report.json --depth-image dunes-depth.png`，验证内置 Dead Mesquite 荒漠照片近远层次、水平翻转一致性、重复推理差为 0。

### 9.4 真机手工验收矩阵（Day9–10，用户本人执行 adb 与佩戴）

1. 三通道全流程各一遍（裸手眼手不持手柄 / 手柄射线 / 纯键盘）：选片→QUICK 出画→切 MODEL→拖强度→三档预设→对比原图→交换眼序→左右对照→暂停→拖进度→键盘 ±5s→静音→切照片→深度图。
2. 眼序与融合：佩戴看自制 L/R 标记片与内置样片，确认左右眼内容正确、无串片重影；记录双眼融合主观结论（stereo-viewer 自列「佩戴融合待验收」，`README.md:53`，本版必须闭环或如实标注限制）。
3. 格式矩阵：H.264 MP4、HEVC MP4、VP9 WebM、JPEG、PNG（含透明）、WebP 各 ≥1；≥1080p 视频抽测；超 1200 万像素帧上限错误提示。
4. 性能采集：QUICK/MODEL 两档分别跑内置样片 60 s，记录控制器 fps、`dumpsys gfxinfo`、`dumpsys meminfo`、推理后端与 P50/P95 ms、thermal；MODEL 档图片首图时延。
5. 音频：`sample_sync.mp4` 音画同步主观 + 日志；系统音乐抢占焦点；静音；无音轨视频；坏音轨（如有）降级。
6. 持久化：`am force-stop` 后重开恢复；SAF 授权失效场景（移除 U 盘/换提供器）；设置项保留。
7. 无障碍/双语：系统中文/英文；大字体（fontScale 1.3）下控制条不截断；实底高对比开关；spatial-lint 0 error。
8. 30 分钟 soak（第 10.2）与窗口/句柄检查。

---

## 10. 验收标准（Definition of Done）

### 10.1 功能验收（逐条可演示）

- F1 全新安装首启 ≤3 s 进入主界面并显示内置照片立体预览；无任何权限弹窗。
- F2 能经 SAF 打开图片与视频、经「打开方式」从其他应用调起；取消与坏文件有可理解中文错误且不崩。
- F3 图片三档深度均可出 SBS；强度 0 输出与原图逐像素一致（单测 + 截图哈希）；强度滑块 0–100% 连续有效，任何档位视差 ≤ 帧宽 2%。
- F4 视频 QUICK 档在 480×270/24fps 样片上 ≥20 发布帧/s（真机后台口径）；MODEL 档可播放、有后端/时延记录、≥12 发布帧/s 或明确的性能提示与降级。
- F5 播放/暂停/跳转/静音/原声全部工作；进度条拖拽落点准确、命中区 ≥62 dp；键盘快捷键等价。
- F6 音频焦点抢占与音轨失败两条降级路径不崩且有提示；`sample_sync` 音画偏差有真机记录。
- F7 交换双眼、左右对照、对比原图、外部深度图（图片）功能正确；眼序标记片验收通过。
- F8 强度/眼序/对照/静音/深度模式/播放位置按 URI 记忆，force-stop 后恢复；授权失效有引导。
- F9 中英双语齐全无截断；60 dp 热区/语义/对比门禁通过；`spatial-lint --strict` 0 error。
- F10 24 个 vendored JVM 测试 + 新增测试全绿；22 个 vendored androidTest 在 Space Pro 全绿（或失败项有明确归因与 issue）；CI 全绿。
- F11 许可台账完整：APK 内含 MiDaS/EfficientNet/litert-community/LiteRT 许可文本；`THIRD_PARTY_NOTICES.md`、`ASSET_CREDITS.md` 与实际文件一一对应；`verify-licenses.sh` 无 copyleft 命中；IP/zero-leak 门禁通过。
- F12 Release APK 可安装启动；`zipalign -c -P 16` 通过；ABI 仅 arm64-v8a；APK ≤ 80 MB（目标）；R1001 三层图标与 meta 齐备。

### 10.2 30 分钟 Soak 门禁

在 Space Pro（PICO OS 6、SDK 6.3.4）执行至少一轮脚本化 + 佩戴循环并产出 `docs/soak-openstereo-<date>.md`（报告脱敏，不含序列号/IP）。业务循环 6 轮、每轮 4–6 分钟：①冷启动与样片；②图片三档 + 强度来回拖 50 次 + 交换/对照 20 次；③视频 QUICK 连续播放 5 分钟含 10 次 seek、暂停/继续 10 次；④视频 MODEL 播放 5 分钟（观察推理节流与温度）；⑤音频焦点抢占 2 次、静音切换；⑥面板开关 30 次、中英切换（系统语言）、force-stop 恢复 2 次。每 5 分钟采样：

```sh
spacepro xr soak-test --package io.github.boulea7.openstereo --duration 1800 --interval 30 --json | tee docs/soak-openstereo-<date>.json
adb shell dumpsys meminfo io.github.boulea7.openstereo | grep -E "TOTAL PSS|TOTAL RSS"
adb shell dumpsys gfxinfo io.github.boulea7.openstereo | grep -E "Total frames|Janky frames|90th|95th|99th"
adb shell dumpsys thermalservice | grep -E "mStatus|ThermalStatus" | head
adb logcat -d | grep -E "FATAL EXCEPTION|ANR in|E AndroidRuntime|LiteRT|TensorFlowLite|MediaPlayer|MediaCodec" | tail -80
```

通过标准：30 分钟 0 崩溃、0 ANR、无卡死；PSS 稳态且末 10 分钟增长 <20%；无文件句柄/解码器/推理器泄漏（`/proc/<pid>/fd` 与 `dumpsys media_player`/`MediaCodec` 实例前后对比）；热无 throttling；MODEL 档无 OOM/ delegate 反复失败；soak 报告含性能回执与佩戴融合主观记录。命令由用户本人执行（Agent 不运行 adb）。

### 10.3 提交物清单

MIT LICENSE、README（构建/离线模型准备/安装/测试/三通道操作/格式边界/第三方许可/PICO SDK 前置/已知限制）、THIRD_PARTY_NOTICES、ASSET_CREDITS、PRIVACY（占位邮箱/网址替换后）、CI 绿色、Release APK + SHA-256、R1001 图标、`store/icon-1024.jpg`、`store/poster-2560x1440.jpg`、`store/square-poster-1024.jpg`、≥1 张 2560×1440 真机详情图、<3 分钟实录、中英简介、模型/性能基准记录、锁定 40 位 Commit。建仓、push、adb 安装、商店/Devpost 提交均由用户本人执行。

---

## 11. 两周任务分解表（Day1–Day10 工作日 + B1–B2 缓冲）

> 总投入估算 **8–12 人日**（1 名主力两周内并行其他矩阵任务时按日历两周排；机械任务可由 haiku 子代理按本规格任务卡扇出，关键路径与真机由主代理/用户完成）。启动日由排期决定；建议对齐 RANKING §4 第二波「12 月下旬启动 Slice-0」与 2027-02-01 Devpost 截止，预留物料与评审缓冲。每个 Day 的「可验证产物」即当天验收。

| 日 | 任务卡（对应功能项） | 主要工作 | 人日 | 当日可验证产物 |
| --- | --- | ---: | --- | --- |
| **Day1** | T01 建仓与基线（F1/项1） | 用户授权后建 `openstereo-xr`（MIT、README、CI、`.gitignore`）；复制 stereo-viewer 的 Gradle  catalog/wrapper/Manifest 壳并改包名 `io.github.boulea7.openstereo`、versionName 0.1.0；复制 `prepare_model.py` 与 model-licenses；复制 spatial-lint；记录源 commit SHA 与文件哈希台账 | 1.0 | `assembleDebug` 通过；`prepare_model.py` 拉取并校验 33,507,904 B 模型；CI 骨架绿；vendored 测试改包名后 24 测试全绿 |
| **Day2** | T02 内核快照 vendoring（项2/7/10） | 复制 `StereoConverter/MonocularDepth/FrameDepth/PlaybackSize/MediaInput/StreamingVideo/MovieAudio/ResumeStore/StereoSurface`；统一 `OPENSTEREO-VENDOR` 文件头；包名迁移；`THIRD_PARTY_NOTICES.md` 初稿；样片与 NPS 照片复制并建 `ASSET_CREDITS.md` | 1.0 | 全部 vendored JVM 测试在新仓绿；`assembleDebug` 含模型与样片；许可文本在 assets |
| **Day3** | T03 控制器与状态骨架（项3/14） | `OpenApplication`/`OpenActivity`/`OpenStereoController`（由 ViewerController 产品化重写：状态字段、代际号、时钟、打开/代际丢弃、检查点）；`OpenTokens` 暗色放映室色板；`OpenStrings` 中英键表与 `OpenI18n`（跟随系统）；`OpenStringsTest` | 1.2 | 控制器纯逻辑可单测；应用启动显示暗色壳与内置照片；键齐全测试通过 |
| **Day4** | T04 选片与图片链路（项4/5/7图片） | SAF OpenDocument 两个 picker；VIEW/SEND/onNewIntent；图片解码接入；图片三档深度（QUICK/MODEL/MAP）打通；深度图选择与宽高比校验；错误文案 | 1.2 | 真机/模拟器打开 JPG/PNG/WebP；图片 MODEL 出 SBS；深度图档可用；`MediaInputTest` 等绿 |
| **Day5** | T05 视频链路与播放控制（项6/12/13） | StreamingVideo 主路径 + Retriever 兜底接入控制器 render 循环；PlaybackSize 自适应；播放/暂停/进度条（命中区修正）/时间；MovieAudio 原声时钟、焦点、降级；静音；键盘快捷键（Space/方向/M/Esc）与 `OpenPlaybackPolicyTest` | 1.5 | 内置两段视频连续播放；暂停/seek/静音工作；`AudioSyncTest` 等 androidTest 可编译；键盘全操作走通 |
| **Day6** | T06 深度档与性能回执（项7/8/9） | FrameDepth 异步/节流接入视频；LiteRT 三级回退与 backend 标签/计时暴露；模型准备状态与首帧等待；三档快捷预设与强度滑块/对比原图/交换眼序/左右对照 UI 接线；`OpenModelAssetTest` | 1.0 | 视频 MODEL 档可播并输出后端/用时；GPU 失败降级路径代码审查 + 调试开关验证；强度 0 同图测试绿 |
| **Day7** | T07 空间 UI 与无障碍（项15/6章） | `OpenStereoScreen` 响应式布局（顶栏/画面/字幕行/控制条/调整面板分栏与窄屏滚动）；语义 contentDescription；62 dp 热区；高对比/减动效开关；`spatial-lint --strict` 0 error；中英全量文案走查 | 1.0 | spatial-lint 0 error；中英截图（模拟器离屏渲染可先出）；fontScale 1.3 无截断 |
| **Day8** | T08 持久化与恢复（项14/8.1） | ResumeStore 迁移与新设置键；URI 持久授权；最近恢复卡；检查点节流；force-stop 恢复；`ResumeStoreTest`/`ResumeStoreCodecTest` | 0.8 | 杀进程重开恢复位置/设置；授权失效引导；存储测试绿 |
| **Day9** | T09 Space Pro 真机第一轮（项16/9.4） | 用户执行 adb 安装；三通道全流程；格式矩阵；眼序标记片（`tools/make_eye_mark.py` 生成）佩戴验收；性能/内存/热采样；音频同步；修阻断 bug；R1001 图标用品牌源重渲染 | 1.2（含用户设备窗口） | 真机矩阵记录；后端/P50-P95/fps/内存数据；阻断 bug 修复；R1001 三层图标就位 |
| **Day10** | T10 soak 与发布工程（项16/10.2） | 30 分钟 soak 脚本执行与报告；release 构建、签名（用户提供 keystore 或先用 unsigned）、SHA-256、16KB 对齐校验；README/PRIVACY/NOTICES/CREDITS 定稿；三门禁 + CI 全绿；物料脚本产出图标/海报首版 | 1.0 | soak 报告满足门禁；Release APK + 校验记录；文档齐备；锁定候选 Commit |
| **B1–B2** | T11 缓冲与物料 | 第二轮真机回归；2560×1440 海报/方海报/详情图换真机截图；<3 分钟实录剪辑（前 15 秒钩子）；中英商店简介；Devpost/Vibe Lab 表单草稿（占位主体信息）；按评审反馈修 bug | 1.5–2.0 | `store/` 物料齐；demo 视频；提交草稿（用户本人提交） |

任务依赖关键路径：T01→T02→T03→T04/T05（可部分并行）→T06→T07→T08→T09→T10→B。可并行扇出的独立任务：物料脚本与品牌源（T11 前置，可 Day1 前启动）、`check-ip-gate/zero-leak/verify-licenses` 脚本（复制矩阵既有脚本改包名）、眼序标记片生成脚本、商店中英文案。**不插入 v0.2 范围**（网络源/字幕/多布局/多窗一律不做）。

---

## 12. 风险与对策

| # | 风险 | 概率 | 影响 | 对策 / 验证 |
| --- | --- | --- | --- | --- |
| R1 | MiDaS 在 SM8850P 上 GPU delegate 慢或首 dispatch 失败，视频 MODEL 档帧率不达预期（示例钩子曾记录 108–166 ms，口径待复核） | 中 | 高（核心卖点体验） | 三级回退已内置；视频默认 QUICK（零模型、复现 22.75 fps 基线），MODEL 为可选档 + 120 ms 节流/复用；Day9 统一脚本测 P50/P95 与帧率；UI 如实显示转换 fps；若 GPU 不可用自动 XNNPACK/CPU；v0.3 再上 ZipDepth/ORT-QNN |
| R2 | 佩戴双眼融合/眼序错误导致重影、眩晕——stereo-viewer 自列佩戴验收未做（README:53） | 中 | 高 | Day9 用自制 L/R 标记片 + 内置样片真人佩戴验收；交换眼序 + 按文件记忆；默认强度保守 0.45（≈0.45% 帧宽，低于 2% 硬限、贴近盲测舒适区）；提供强度归零对比；soak 含佩戴主观记录；不达标则在商店文案降级为「立体效果实验工具」并修参数 |
| R3 | 把已是 SBS/TB 的立体片当 2D 再次重投影（已知正确性隐患，DC:81） | 高（用户素材常见） | 中 | v0.1 范围明示只处理普通 2D；首屏引导与 README/商店描述写明「不识别已有立体布局，SBS 直通在 v0.2」；错误/提示不误导；v0.2 优先做 LayoutMode 拆半直显 |
| R4 | 进度条拖拽命中/光标 bug 重演 Depthray C7 差评 | 低 | 中 | 复用示例 62 dp 最小高度 Slider 并加拇指尺寸上限；拖拽本地态、松手 seek；新增布局/语义测试；Day9 真机拖条验收（含大字体） |
| R5 | 音频时钟/焦点/坏音轨导致黑屏有声或音画漂移（DC C8 类） | 中 | 高 | 完整 vendored MovieAudio 与 5 个 AudioSync 设备测试；音频为主时钟 + 纯时钟兜底；焦点抢占/失败三路径提示；`sample_sync` 标记片真机测音画；soak 含焦点抢占 |
| R6 | 模型/许可合规瑕疵：模型 SHA 漂移、许可文本缺失、误拷 GPL 代码、NC 权重混入 | 低 | 高（开源信任与上架） | 固定 URL/revision/大小/SHA + 构建校验 + APK 内哈希测试；四份许可随 assets 与 THIRD_PARTY_NOTICES；vendoring 文件头台账 + 源 commit；`verify-licenses.sh`/`check-ip-gate.sh`；不引入 moonlight/nightfall 任何代码；Day1/Day10 两次核验 |
| R7 | 两周窗口与 12-19 中国区冲刺（TraceSpace/FocusSpace 等）人力/真机时段竞争 | 高 | 中 | 本规格冻结 16 项与不做清单；内核 9 个文件 + 24 测试直接复用，新增主要是产品化 UI/i18n/键盘/物料；haiku 扇出机械任务；真机集中 Day9–10 周末场次；目标窗口本就是 Devpost 2027-02-01 而非 12-19；B1–B2 缓冲 |
| R8 | 仓名/「OpenStereo」商标或同名项目冲突；与 Depthray 等名称混淆 | 中 | 中 | 建仓前做 GitHub/商店商标同名核查（待核，DC §7.3-6）；发布名取独立品牌或加后缀；文案用描述性「开源 2D 转立体播放器 for PICO Space Pro」，不蹭 Depthray；`check-ip-gate` 词表含全部对标名；内部代号 depthray-open 不进任何发布物 |
| R9 | 30 分钟 soak 出现解码器/推理器/音频句柄泄漏或热降频 | 中 | 高（赛事/商店稳定性门槛） | 资源所有权与 release 路径随 vendored 测试覆盖；soak 采样 fd/实例/PSS/温度；代际号丢弃过期请求；模型不预加载、换源/onPause 释放深度会话；不达标先修再提交 |
| R10 | 评审环境无 Space Pro（Devpost 模拟器/pico-cli 评审），MiDaS GPU delegate 在模拟器行为不同 | 中 | 中 | 全部功能有 JVM/模拟器测试路径（示例 0.3.0 模拟器 14 测试通过，README:47）；QUICK 档零模型在模拟器完整可演示；README 写清模拟器构建与操作；实录视频前 15 秒展示核心闭环 |
| R11 | 子代理扇出实现把媒体/深度逻辑写进 Composable 或改动 vendored 几何导致测试漂移 | 中 | 中 | 内核文件冻结快照、逻辑零改动（仅包名/头）；所有新逻辑进 controller/domain 并带测试；任务卡按第 2 章验收号与第 9 章测试类拆分；合并前全量单测 + lint + 门禁，关键路径主代理评审 |
| R12 | 商店物料/R1001/隐私占位信息未由用户提供导致无法提交 | 低 | 中 | 本 SPEC 与模板中 `{{发行主体}}`/`{{联系邮箱}}`/`{{隐私政策网址}}` 显式占位；Day10 文档留占位检查项；提交与主体信息由用户本人填写执行 |

---

## 13. 许可证与合规

### 13.1 主仓许可决策

**决策：`openstereo-xr` 产品代码、原创 UI/图标/品牌源、生成脚本与原创样片整体采用 MIT License（Copyright (c) 2026 {{发行主体}}）；vendored 的 stereo-viewer 内核保留其原始 MIT 版权声明（Copyright (c) 2026 Boulea7，kit 根 LICENSE 本次读取核验）；MiDaS 权重 MIT、EfficientNet-Lite3 主干 Apache-2.0、litert-community 转换 MIT、LiteRT 运行时 Apache-2.0；NPS 照片为美国联邦政府公共领域；PICO Spatial SDK 为专有开发者协议依赖，不随仓再分发二进制。**

选 MIT 的理由：① 与唯一大量复用来源（kit 示例 MIT）同许可，快照复制零摩擦，与 FocusSpace/TraceSpace 的 vendoring 范式一致（`docs/clones/focusspace-SPEC.md:620-627`）；② v0.1 无自研专利算法、无 copyleft 依赖，MIT 是开源播放器最通用选择，利于 Devpost 评审与 GitHub 采用；③ 与 PICO 专有 SDK EULA、Vibe Lab 云构建共存无冲突；④ 模型许可与代码许可分开审计（MiDaS MIT/Apache 可商用，无 NC 权重）。若 v0.2 引入更多 Apache 积木或希望专利防御，可在 v0.2 迁 Apache-2.0（DC §5.1 记 T51 登记 MIT、RK/CM 建议 Apache-2.0，两者均宽松，迁移只需改 LICENSE 与声明）。

### 13.2 依赖、模型与素材许可台账

| 项 | 版本/锁定 | 用途 | 许可证 | 核实来源（2026-12-04） |
| --- | --- | --- | --- | --- |
| PICO Spatial BOM 及 core/foundation/ui.platform/ui.foundation/ui.design | **6.3.4** | Spatial Compose、`DefaultWindowContainer`、`StereoImage`、PicoTheme/控件 | PICO 开发者平台协议专有（非 OSI）；Gradle 从 Volcengine 仓拉 AAR，仓内不提交二进制 | `examples/stereo-viewer/gradle/libs.versions.toml`（本次读取 spatialBom=6.3.4）；`docs/clones/focusspace-SPEC.md:374` 引协议页 `https://developer-cn.picoxr.com/agreement/` |
| Kotlin / AGP / Gradle | 2.1.20 / 8.13.2 / 8.13 | 语言与构建 | Apache-2.0 | 参考示例 catalog 与 wrapper（本次读取）；focusspace-SPEC §6 Maven POM 核验记录 |
| AndroidX core-ktx 1.13.0 / annotation 1.7.0 / appcompat 1.6.1；androidTest runner 1.7.0 / ext-junit 1.3.0 | 同左 | 基础库与测试 | Apache-2.0 | `examples/stereo-viewer/app/build.gradle.kts:44-57` |
| Google LiteRT `litert` / `litert-gpu` | **1.4.2** | TFLite 推理与 GPU delegate | Apache-2.0 | `app/build.gradle.kts:53-54`；`model-licenses/LiteRT-NOTICES.txt`；D2D `:167` |
| MiDaS v2.1 Small FP16 TFLite（litert-community 转换） | revision `60029dd4…`；33,507,904 B；SHA `bec9bce7…` | 默认深度模型 | 权重/代码 **MIT**（Intel ISL, Copyright (c) 2019）；转换分发 MIT | `app/src/main/assets/model-licenses/MiDaS-MIT.txt`（本次读取首行）、`ATTRIBUTION.txt:1-18`、`MODEL.md:7`；本次 `gh api repos/isl-org/MiDaS` → `license.spdx_id=MIT, archived=true`；模型卡 `https://huggingface.co/litert-community/MiDaS-small` |
| EfficientNet-Lite3 主干 | MiDaS  backbone | 模型主干 | Apache-2.0 | `model-licenses/EfficientNet-Apache-2.0.txt`；`ATTRIBUTION.txt:10-12` |
| JUnit | 4.13.2（仅测试） | JVM 单测 | EPL-1.0（不进 APK） | `app/build.gradle.kts:55`；focusspace-SPEC §6 经 gh api 核验 |
| 样片 `sample_motion.webm`（80,641 B，4 s 480×270@24 无音频）、`sample_sync.mp4`（94,559 B，H.264+AAC 三灯三音符） | 仓内原创 | 内置演示/音画验收 | **MIT**（生成脚本 `art/render_motion.py`、`art/render_sync_sample.py` 与素材同仓 MIT） | `examples/stereo-viewer/art/README.md:1-37`；`res/raw/` 文件大小本次 `ls -la` |
| 照片 `sample_photo.webp`（41,556 B，1024×768「Dead Mesquite」） | NPS NPGallery Asset `F44FF828-155D-4519-3E8CDA6F43338416` | 首屏默认样片 | **Public Domain（美国国家公园管理局）** | `art/README.md:11-19`；`https://npgallery.nps.gov/AssetDetail/F44FF828-155D-4519-3E8CDA6F43338416` |
| R1001 图标管线与品牌图标 | 原创重渲染 | 启动图标/三层空间图标 | 脚本与新图标 MIT；PICO 图标规范为平台文档 | `art/README.md:3-9`；`https://developer-cn.picoxr.com/document/spatial-design/app-icon/` |
| `tools/spatial-lint`（零依赖 Node） | kit-claude 现行版 | 静态门禁 | 随 pico-space-pro-kit-claude 仓 MIT（`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/LICENSE` 本次读取首行） | 本机路径 `tools/spatial-lint/cli.mjs` 存在 |
| 海报字体 Noto Sans SC（如复用 make_poster 管线） | 仓内 `tools/fonts/` | 商店物料渲染 | SIL OFL 1.1（可随物料使用，不进 APK） | `docs/clones/focusspace-SPEC.md:653` |

**明确不引入（v0.1）**：Media3、OkHttp、Coil、Room/DataStore、ONNX Runtime、任何 GPL/LGPL/AGPL/CDDL 依赖、任何 CC-BY-NC 模型权重、GeckoView/FFmpeg/libVLC（v0.2 评估时按 DC §5.1 独立模块 + 声明隔离）。

### 13.3 许可核验动作（Day1 与 Day10 各一次）

1. `./gradlew :app:dependencies --configuration debugRuntimeClasspath > build/deps.txt`，`scripts/verify-licenses.sh` 扫描坐标/POM 许可，确认运行时依赖无 copyleft；
2. 每个 vendored 文件保留 `OPENSTEREO-VENDOR` 头与来源 commit；`THIRD_PARTY_NOTICES.md` 附 MIT/Apache 全文或路径、PICO SDK EULA 说明、模型 SHA 与出处；
3. APK 内模型哈希测试（`OpenModelAssetTest`）+ `model-licenses/` 四文本存在性测试；
4. `scripts/check-ip-gate.sh` 扫描 `app/`、`store/`、README、yaml 无对标产品名/第三方影视游戏 IP 词（本 SPEC 位于 `docs/clones/` 调研目录，门禁对 `docs/` 白名单）；
5. `scripts/zero-leak-audit.sh` 确认无设备序列号、局域网/Tailscale IP、Token、密钥、个人联系方式（`{{联系邮箱}}` 占位除外）；`.gitignore` 排除 `*.aar`、`*.tflite`（模型由脚本构建期拉取，不入库）、`build/`、`.gradle/`、`local.properties`、keystore。

---

## 14. 商店素材与分发

### 14.1 物料规格与交付物（`store/`，规格基准同矩阵 Vibe Lab 范式，`docs/clones/focusspace-SPEC.md` §14.1）

| 物料 | 硬规格 | OpenStereo v0.1 交付物 | 时点 |
| --- | --- | --- | --- |
| 应用图标 `app.icon` | JPG/PNG 精确 1024×1024、≤4 MB、sRGB、去 EXIF | `store/icon-1024.jpg`：暗色底 + 原创「双眼半幅 + 深度层」标记（冷青/暖琥珀），不使用 Parallax/Depthray 任何视觉 | Day9 脚本产出，Day10 校验 |
| 宽海报 `app.landscape`（必填） | JPG 精确 2560×1440、≤5 MB | `store/poster-2560x1440.jpg`：暗色放映室 + SBS 双眼画面 + 大标题「本地 2D 一键变立体」；标题高 ≥ 画面 6%；右下留平台安全区 | Day10 首版，B1 换真机截图重渲染 |
| 方海报 | JPG 1024×1024、≤5 MB | `store/square-poster-1024.jpg` | B1 |
| 详情图（1–7 张） | JPG/PNG 2560×1440、单张 ≤5 MB | ≥1 张真机佩戴/截图；建议 3 张叙事：①选片→MiDaS 深度→SBS 分眼 ②强度滑块/交换眼序/对比原图 ③播放控制与原声/进度条；脚本 mock 仅占位，提交前换真机图 | Day9 采集，B1 冻结 |
| 实录视频 | MP4 H.264 1080p/1440p、≤500 MB、<3 分钟、前 3 秒无片头、真实实录 | `store/openstereo-demo.mp4`：前 15 秒钩子＝打开视频→模型准备→拖强度立体变化→交换眼序→暂停跳转→图片深度图；配乐只用 CC0/自合成或无声 | B1–B2 用户录屏剪辑 |
| 包内 R1001 图标 | PXRC-R1001 三层 1024 PNG + SDF 掩码 + `icon.3d.list`/`icon.sdf.list` 数组（顺序 `[layer_2, layer_1, layer_0]`，`layer_0` 内切圆 alpha=255） | `app/src/main/res/drawable/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`、`mipmap-xxxhdpi/ic_spatial_launcher.png`、`values/drawables_3d.xml` | Day1 随壳存在，Day9 换品牌 |
| 隐私政策 | 简体中文可打开、与问卷一致 | `PRIVACY.md`（§8.3），发布前替换 `{{发行主体}}`/`{{联系邮箱}}`/`{{隐私政策网址}}` | Day10 定稿 |

### 14.2 商店文案要点（中英，事实口径克制）

- 名称：`OpenStereo`（中文名/副标题与商标核查后由用户定稿；不得使用 Depthray 等任何对标名）。Slogan 候选（≤80 字符）：「开源免费的 PICO 本地 2D 转立体播放器：端侧 MiDaS 深度 + 双眼 DIBR，视频原声、暂停跳转、强度可调，全程离线。」
- 简介必须如实写明：v0.1 处理**普通 2D 图片与视频**的实时/近实时立体转换；深度为相对深度、效果因片源而异；MiDaS Small 为轻量模型，视频 MODEL 档帧率依设备；**尚不支持**已有 SBS/TB/全景/MV-HEVC 直通、NAS/字幕（v0.2）；开源 MIT、模型许可随附、无账号无网络权限。不使用「最强」「媲美 Depthray」等比较性/夸大表述，不出现第三方 IP。
- 标签/分类：播放器/视频工具类；Vibe Lab `vibelab.yaml` 的 tag 键在填写时对照当期 `vibelab_rules.json` 枚举选最贴近「视频/媒体」的官方预设键（复制 cloudbreath `tools/vibelab_check.py` 校验）；`build.features` 只勾真机已验证能力：`controller_support`（手柄/键盘等价）；**不勾** `hand_tracking`/`eye_tracking`（不申请追踪权限）。
- AI 工具与模型如实声明：构建辅助使用 Claude Code（模型按实际生产链填写）；端侧模型为开源 MiDaS v2.1 Small（MIT），非云端 AI 服务。

### 14.3 分发路径与提交前检查

- 主目标：**2027-02-01 12:00 PT 全球 Devpost 赛区**（官方模拟器 + `pico-cli` 可评审，`docs/clones/RANKING.md:190`）；v0.1 建成后可先上 GitHub 公开仓与 Vibe Lab/Early Access（若当期规则与账号就绪），不赶 2026-12-19 中国区截止。
- `vibelab.yaml` 关键字段模板（从 cloudbreath/focusspace 复制改）：`app.name: OpenStereo`、`version.name: "0.1.0"`、`version.code: 1`、`build.repo_url: https://github.com/<发行主体>/openstereo-xr`（占位）、`tech_stack: android_spatial`、`command: "./gradlew assembleRelease"`、`apk_path: app/build/outputs/apk/release/app-release-unsigned.apk`、`abi: ["arm64-v8a"]`、`min_sdk: 35`、`compile_sdk: 35`、`target_sdk: 35`、`page_size_kb: 16`、`spatial.sdk: "com.pico.spatial:bom:6.3.4"`、`icon_spec: PXRC-Package-R1001`、`containers: [{id: MainPlanarWindow, form: planar}]`。
- 提交前总检查：三门禁 + 全测试 + spatial-lint + vibelab_check 全绿；物料规格逐项过；GitHub 仓含 LICENSE/NOTICES/CREDITS/PRIVACY/README 与绿色 CI；zero-leak 扫描；锁定 40 位 Commit 与 APK SHA-256；准入六条自查（可安装/启动/退出/恢复；三分钟主流程可走；soak 达标；无阻断；无侵权/隐私风险；物料与仓库齐备）。**建仓、push、adb、签名、商店/Devpost 提交均由用户本人执行；本任务与本 SPEC 编写过程不运行 adb、不 commit、不 push。**

---

## 15. 参考来源（核验记录）

**本仓文档（仓库相对路径，2026-12-04 读取）**

- `docs/clones/RANKING.md`：第 6 名 `openstereo-v01` 评分行（`:43`，4.05、D5/E2/X5/P5）、§3.6 切片与 6–10 周估算（`:108-117`）、§3.10 `openstereo-ai`（`:143-149`）、§4 排程与 Devpost 2027-02-01（`:190,207`）、§5.1 许可红线表（`:228-256`）、§5.2 商标禁用清单（`:258-264`）、§5.4 可复用自有资产含 stereo-viewer（`:276`）。
- `docs/clones/DEPTHRAY_COMPARISON.md`：三方对象与证据基线（`:19-25`）、结论速览（`:29-36`）、功能逐项对照（§2，`:40-109`）、差评→验收用例 C1–C11（§4，`:139-151`）、许可干净积木与红线（§5，`:159-203`）、功能→实现映射与里程碑（§6，`:211-248`）、待实测清单（§7.3，`:275-282`）、来源表（§8）。
- `docs/research/claude-sweep/depth-2d3d.md`：Depthray APK 只读核对与同源证据（`:8,34-47`）、模型谱系/体积/许可表（§2，`:49-67`）、LiteRT/ORT/QNN 后端与 QAI 基准（§3，`:69-109`）、DIBR 八条升级（§4，`:111-122`）、格式与 iw3（§5–6，`:124-144`）、可落地点子（§「可落地的点子」）、待验证 11 项（`:251-263`）、第二轮事实核查记录（`:265-293`）。
- `docs/clones/focusspace-SPEC.md`：章节粒度与 SPEC 模板（15 章结构、功能项验收写法、性能预算表、soak 脚本、测试表、Day 表、风险表、许可台账、物料规格、vendoring 决策范式）。
- `docs/SM8850P_OFFLINE_BENCHMARKS.md`：B3110 硬件与内存/热基线（经 focusspace-SPEC §8 转引）。
- `LICENSE`（pico-space-pro-kit-claude 根）：MIT, Copyright (c) 2026 Boulea7（本次读取首行）；`tools/spatial-lint/cli.mjs` 存在（本次核验）。

**任务指定的只读参考仓库（绝对路径，2026-12-04 读取，MIT）**

- `/Users/ln/Developer/Personal/pico-space-pro-kit/LICENSE`：MIT 全文首行（本次读取）。
- `/Users/ln/Developer/Personal/pico-space-pro-kit/examples/stereo-viewer/README.md`：产品形态、三深度来源、管线参数（2% 上限/1024/640/自适应）、构建与验证、Space Pro 真机基准 62 帧/43.11 ms/22.75 fps（`:45`）、模拟器音频时钟 P95 33 ms（`:47`）、佩戴验收待补（`:53`）。
- `.../stereo-viewer/MODEL.md`：MiDaS 预处理/归一化、LiteRT 1.4.2 三级回退、权重 33,507,904 B 与 SHA-256、许可（全文 21 行）。
- `.../stereo-viewer/app/src/main/assets/model-licenses/ATTRIBUTION.txt` 与 `MiDaS-MIT.txt`（MIT, Copyright (c) 2019 Intel ISL，本次读取首行）、`EfficientNet-Apache-2.0.txt`、`LiteRT-NOTICES.txt`。
- 源码（`.../app/src/main/kotlin/dev/spacepro/stereoviewer/`）：`StereoConverter.kt`（140 行，DIBR 全部几何与单测对应）、`MonocularDepth.kt`（198 行，推理与 `resampleInverseDepth`）、`FrameDepth.kt`（113 行，异步/节流/缓存）、`MediaInput.kt`（243 行，图片/Retriever 视频）、`StreamingVideo.kt`（296 行，MediaCodec 路径）、`MovieAudio.kt`（342 行，音频时钟/焦点/降级）、`ResumeStore.kt`（169 行，持久化）、`ViewerController.kt`（746 行，状态机/时钟/控制）、`ViewerScreen.kt`（396 行，UI/控件/色板）、`StereoSurface.kt`（33 行，`StereoImage` 分眼）、`ViewerActivity.kt`（71 行，Application/Activity/picker/生命周期）、`PlaybackSize.kt`（76 行）。
- `.../stereo-viewer/app/build.gradle.kts`（版本与依赖、模型任务、16KB/noCompress）、`gradle/libs.versions.toml`（AGP 8.13.2/Kotlin 2.1.20/Spatial BOM 6.3.4）、`gradle/wrapper/gradle-wrapper.properties`（Gradle 8.13）、`settings.gradle.kts`（仓库白名单）、`AndroidManifest.xml`（零权限/R1001/MainPlanarWindow 1040×740/VIEW+SEND）。
- `.../stereo-viewer/scripts/prepare_model.py`（固定 SHA 模型 staging）、`scripts/check_model.py`；`art/README.md`（样片原创 MIT 与 NPS PD 照片来源、音画标记表、再生成命令）；`app/src/main/res/raw/` 三素材大小（本次 `ls -la`）；`app/build/test-results/testDebugUnitTest/*.xml`（24 测试 0 失败，本次解析）；`app/src/test` 与 `app/src/androidTest` 测试类与 `@Test` 计数（24/22，本次 grep）。
- **核对代理复核注记（2026-12-04）**：上述行号与 24/22 计数对应参考 kit 当日 13:38 提交 `a32102a`（Resume the last stereo film and accept shared media）之前的快照；该提交后原始 kit 为 androidTest 25 个 `@Test`（`ResumeStoreTest` 8 个）、`ResumeStore.kt` 189 行、`ViewerController.kt` 771 行、`ViewerScreen.kt` 413 行；README 基准段移至 `:57`（62 帧/2.681 s/43.11 ms/58.73 ms/22.75 fps）、`:59`（57 对音频记录、领先中位 19 ms、P95 33 ms）、`:69`（佩戴融合待验），`StereoImage` API 链接移至 `:33`。所列数字、公式、名称、链接与 24 个 JVM 测试经本次 grep/cat/API 复核仍一致；Day1 vendoring 锁定源 commit SHA 与文件 SHA-256 后，以锁定快照的行号与计数为准。

**在线来源（URL，访问/复核 2026-12-04；完整来源表见 D2D §来源表与 DC §8）**

- MiDaS 仓库与许可：`https://github.com/isl-org/MiDaS`（本次 `gh api repos/isl-org/MiDaS` 复核 `license.spdx_id=MIT`、`archived=true`；LICENSE 固定提交 `https://github.com/isl-org/MiDaS/blob/454597711a62eabcbf7d1e89f3fb9f569051ac9b/LICENSE`）；转换权重模型卡 `https://huggingface.co/litert-community/MiDaS-small/blob/60029dd423757afaed8f7a38fb4042b105ca1f6e/README.md`。
- ZipDepth（MIT，v0.3 候选）：`https://github.com/fabiotosi92/ZipDepth`（本次 `gh api .../license` 复核 `spdx_id=MIT`）；论文 `https://arxiv.org/abs/2607.08771`。
- Depth Anything V2（Small Apache-2.0 / Base-Large CC-BY-NC）：`https://github.com/DepthAnything/Depth-Anything-V2`；DA3：`https://github.com/ByteDance-Seed/Depth-Anything-3`。
- LiteRT：`https://github.com/google-ai-edge/LiteRT`；PICO `StereoImage` API 6.3.4：`https://developer.picoxr.com/spatial-api/6.3.4/spatialui/design/com.pico.spatial.ui.design.stereoImage/-stereo-image.html`；PICO 图标规范：`https://developer-cn.picoxr.com/document/spatial-design/app-icon/`；PICO 开发者协议：`https://developer-cn.picoxr.com/agreement/`。
- Depthray 商店页（仅功能对标）：`https://store.picoxr.com/cn/detail/1/7687668893993123845`；同源 GPL 项目（红线）：`https://github.com/Gilleece/moonlight-android-xr`；iw3（MIT 参照）：`https://github.com/nagadomi/nunif/blob/master/iw3/README.md`；NPS 照片权利页：`https://npgallery.nps.gov/AssetDetail/F44FF828-155D-4519-3E8CDA6F43338416`。

**待核清单（不做推测性填充）**：① OpenStereo 仓名/「OpenStereo」商标可用性与发行主体信息（用户决策门）；② MiDaS/ZipDepth 在 B3110/SM8850P 的真机推理时延、后端名、热与功耗（Day9 实测）；③ Space Pro 佩戴双眼融合与扬声器音画延迟（Day9 真人验收）；④ minSdk 35 对 PICO 4 Ultra/4 Pro/4/Neo3 的覆盖与降 minSdk 可行性（v0.2 兼容矩阵）；⑤ Devpost 2027-02-01 当期赛道规则与模拟器/pico-cli 评审细节（提交前对照官方页复核）；⑥ Vibe Lab 当期 `vibelab_rules.json` 标签枚举与物料规则版本。

> 本文件第 1–15 章共同构成 OpenStereo v0.1 的产品、深度/渲染/播放、交互、架构、测试、验收、排期、风险、许可与分发依据。实现阶段如发现 Spatial SDK 6.3.4 真机行为或 stereo-viewer 0.4.0 内核与本文描述有出入（重点：MiDaS GPU delegate 在 SM8850P 的表现、`StereoImage` 佩戴融合、StreamingVideo  seek 与音频时钟、R1001/16KB 校验），以 Space Pro 真机验证过的能力为准，先回写本文再改代码。本 SPEC 仅写入指定输出文件，未修改仓库其他文件，未运行 adb，未执行 commit/push。
