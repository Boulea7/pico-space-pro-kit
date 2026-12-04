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
3. **应用骨架与单一控制器**：`OpenApplication` 持有进程级 `OpenStereoController`（`mutableStateOf`/`StateFlow` 暴露帧、标题、加载/模型准备/错误、播放态、时长/位置、fps、强度、眼序、深度模式、静音、最近记录）；`OpenActivity : SpatialLaunchActivity` + `DefaultWindowContainer { PicoTheme { OpenStereoScreen(controller) } }`（与 `ViewerApplication.kt:13-26` 同构）；验收：UI 不直接碰 `MediaPlayer`/`MediaCodec`/模型，所有媒体操作经控制器；旋转/配置变化走 `configChanges` 不重建。
4. **本地媒体打开（SAF + 跨应用打开）**：`ActivityResultContracts.OpenDocument()` 分别以 `image/*,video/*` 与 `image/*`（深度图）拉起系统选择器；Manifest 注册 `VIEW`/`SEND` + `content` + `image/*`/`video/*` intent-filter（照 `AndroidManifest.xml:40-56`）；`onNewIntent` 接收「打开方式」；对 `application/octet-stream` 的视频 MIME 有图片失败后回退视频探测（`MediaInput.kt:49-55`）；验收：从系统文件选择器打开 JPG/PNG/WebP 与 MP4/WebM 各 ≥1 个；从其他应用「打开方式」调起；选择器取消不崩；不声明存储权限。
5. **图片 2D→立体**：`ImageDecoder` 解码（应用 EXIF 方向、sRGB、软件 ARGB_8888），照片处理长边上限 1024 px/眼（`ViewerController.kt:743` `PHOTO_EDGE=1024`）；透明 PNG/WebP 保留 Alpha 并走 premultiplied-alpha 混合；验收：`StereoConverterTest` 6 项（视差方向、swap、强度 0 同图、透明边缘、前景遮挡、空洞补齐）在新仓全绿；真机打开带透明通道图片无黑边异常。
6. **视频 2D→立体播放链路**：优先 `StreamingVideo`（MediaExtractor + MediaCodec 字节缓冲 YUV420Flexible 输出、旋转一次处理、120 万像素上限、seek 间隙 900 ms 常量，`StreamingVideo.kt:17-56`）；元数据/首帧与 `MediaMetadataRetriever` 兜底路径保留（`MediaInput.openVideo`）；播放帧按源时间取、合成后发布；验收：内置 480×270/24fps 原创样片连续播放 ≥ 2 分钟无崩溃；`SequentialPlaybackTest`/`AdaptivePlaybackTest` 移植通过。
7. **三档深度估计**：`DepthMode.QUICK`（`StereoConverter.estimateRow` 色彩/纹理/位置先验，零模型、零资产）、`DepthMode.MODEL`（MiDaS v2.1 Small 256×256 FP16，ImageNet 均值方差归一化，输出相对逆深度并 min-max 归一化回输入尺寸，`MonocularDepth.kt:39-41,96-125,158-198`）、`DepthMode.MAP`（仅图片：用户选同宽高比灰度图，白近黑远，宽高比偏差 >2% 报错，`ViewerController.kt:380-382`）；视频 MODEL 档经 `FrameDepth` 异步推理 + 120 ms 请求节流 + 邻近深度复用 + seek/换尺寸重置（`FrameDepth.kt:31-52`）；验收：三档切换即时生效；MODEL 首帧前显示「正在准备立体画面…」且音频时钟等待首帧（沿用 `waitingForFirstFrame` 语义）；`MonocularDepthTest` 3 项与 `NeuralPlaybackTest` 设备测试通过。
8. **MiDaS 模型资产固定与离线构建**：`scripts/prepare_model.py` 固定 URL（HuggingFace `litert-community/MiDaS-small` revision `60029dd4…`）、文件名 `midas_small_256_fp16.tflite`、大小 **33,507,904 B**、SHA-256 `bec9bce704789e504ec306196fcb0aabe90fd25c2b9d7db382339741950890ca`，下载到 `app/build/generated/depth-assets`（`sourceSets.assets.srcDir`），临时文件 + 校验 + 原子替换；`preBuild` 依赖该任务；模型与四份许可文本随 APK；验收：删模型后 `./gradlew assembleDebug` 自动拉取并校验通过；手动放入错误文件被拒；离线（`--offline` 且模型已 staged）可构建；APK 内 `assets/midas_small_256_fp16.tflite` 哈希与台账一致。
