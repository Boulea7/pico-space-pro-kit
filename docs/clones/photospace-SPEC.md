# PhotoSpace 空间相册 — 产品与交互规格（SPEC）

> 版本：v0.1（2026-12-04）。本文件为完整建造规格，共 15 章：摘要、1 产品目标与对标（含用户故事）、2 功能清单（MVP v1.0 共 20 项 + v1.1）、3 屏幕与眼手交互流程、4 多窗口方案、5 架构（模块图 / Spatial Compose 组件 / 状态机）、6 依赖与许可证表（含 CC0 素材清单）、7 数据与隐私（数据模型）、8 性能预算、9 30 分钟稳定性方案（含主机侧模拟测试）、10 测试计划、11 里程碑与任务分解（T01–T26，含工作量与依赖）、12 风险与对策、13 开源许可证选择、14 商店素材计划、15 参考来源。
> 状态：实现基线候选。代码实现与本文冲突时，先改本文再改代码。
> 选题依据：`docs/clones/RANKING.md` 第 4 名 `photospace`（加权 **4.20**：D3/G4/F5/E5/X4/L5/P3），要点固化于 RANKING §3.4；构建排程见 RANKING §4（第一波序 4「可选 PhotoSpace 切片」；第二波序 7「PhotoSpace 超越版」对齐 2027-02-01 全球 Devpost）。交接计划见 `docs/handoff/INTENT_GAPS_20261204.md` Q08（新建 `~/Developer/Personal/photospace-xr`，相册懒加载、SBS/JPS/MPO 识别、眼序记忆、MR 相框锚定，复用 stereo-viewer 深度输出）。
> 格式模板：与 `docs/clones/focusspace-SPEC.md` 同章节粒度；Stage/锚点/验收写法对齐 `docs/clones/tracespace-SPEC.md`；矩阵边界对齐 `docs/clones/spatialfiles-SPEC.md`。
> 目标平台：PICO Space Pro（B3110 / PICO OS 6 / Android 16，SM8850P），PICO Spatial SDK **6.3.4**（Kotlin Spatial Compose；Kotlin 2.1.20 / AGP 8.13.2 / Gradle 8.13；compileSdk/targetSdk 35、minSdk 32、仅 `arm64-v8a`、16 KB 页对齐、R1001 三层图标）。输入以「系统眼动 hover + 裸手捏合」为主，手柄射线与物理键盘为等价通道；面板交互不申请眼动/手部关节权限，MR 挂墙使用 Sense Pack 平面/锚点能力（仅声明 `com.picovr.permission.SPATIAL_DATA`，拒绝时面板功能完整）。
> 新建产品仓：`/Users/ln/Developer/Personal/photospace-xr`（2026-12-04 核实尚不存在）；约定 GitHub `https://github.com/Boulea7/photospace-xr`（矩阵统一命名，建仓与 push 由用户执行）；包名 `io.github.boulea7.photospace`；桌面标签：**空间相册**（品牌名 PhotoSpace）。
> 开源许可：产品代码与原创素材采用 **Apache-2.0**（与 `tracespace-xr`/`wordspace-xr`/`spatialfiles-xr` 一致，可直接复用 tracespace 的 Apache-2.0 Stage 桥接层并保留 NOTICE）；vendored 的 `examples/stereo-viewer` 立体内核为 **MIT**（kit 仓 LICENSE，Copyright (c) 2026 Boulea7）；MiDaS 权重 MIT、EfficientNet-Lite3 主干 Apache-2.0、LiteRT Apache-2.0；第三方素材只用 `/Users/ln/Developer/Personal/pico-asset-library/CATALOG.md` 登记的 **CC0-1.0** 资产与本仓原创产物（第 6 章）；PICO Spatial SDK 为专有 EULA 依赖，不随仓再分发二进制。
> 赛事与分发：PICO Space Program 中国区提交截止 **2026-12-19 09:00（UTC+8）**，Space Pro 真机测期 12-04–12-18，多窗口为基本要求、须过 30 分钟无崩溃、开源/可二次开发加分（来源：`docs/CONTESTS_AND_AWARDS.md` 第 15 行、`docs/clones/RANKING.md` §4）；全球「Build with AI」Devpost 赛区截止 **2027-02-01 12:00 PT**、官方模拟器 + `pico-cli` 可评审、$50,000 奖池（同前 `CONTESTS_AND_AWARDS.md` 第 16 行）。Vibe Lab 一仓一应用、仓库根即 Gradle 根、单 Application module（规则基准 `/Users/ln/Developer/Personal/cloudbreath-xr/docs/VIBELAB_RULES.md`，focusspace-SPEC 头部已核验）。
> 干净室纪律：只使用公开商店数据、公开评论归纳、官方文档、GitHub LICENSE/API 与本机自有示例做独立实现；不反编译商业 APK，不复制任何对标应用的代码、素材、图标、文案或名称；对标产品名仅出现在本规格第 1 章功能对比表与门禁白名单文档中。本文件为调研/规格文档，位于 `docs/clones/`，不受产品仓 IP 门禁扫描。
> 占位约定：发行主体、联系邮箱、隐私政策网址等仅用户可知的信息，全文用 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位，提交前由用户替换。

---

## 摘要

PhotoSpace 是一款**离线可用、无账号、无网络、无数据收集的 PICO 空间相册**：把手机/Mac 经 GazeDrop 投来的照片、系统文件选择器（SAF）选取的本地图片与随包 CC0 样片，组织成可懒加载的空间相册库（W1 主窗网格 + 窗内「相册墙」视图），在独立查看窗（W2）中完成四类观看——普通照片原图、端侧 MiDaS 深度一键转立体（DIBR 重投影 + 系统 `StereoImage(SideBySide)` 分眼输出）、原生 SBS/JPS/MPO 立体照片直接分眼（不重复转换）、equirect 360 全景球面浏览；每张照片的立体模式、眼序、视差强度与全景视角按文件记忆。招牌空间形态是 **MR 空间相册墙**：进入 Full Space Mixed 舞台后，用头部射线 + 捏合把照片以真实尺度相框锚定到真实墙面/桌面（复用 TraceSpace 已产品化的平面检测/锚点/失效桥接层与 tracing-table 几何），最多 6 个相框组成一面可恢复、失效即隐藏的相册墙。产品对标 PICO 国区免费但完成度粗糙的立体查看器（全量渲染卡顿、强制转 3D、格式识别差、无样图、求 MR 相框）与 Vision Pro/Steam 上的空间照片工具，只做功能对比；对策是成熟 MIT 内核产品化、格式识别与按文件记忆、相册懒加载缓存、MR 锚定相框、原生多窗、中英双语、Apache/MIT 干净许可与 30 分钟稳定证据。PhotoSpace 同时是 pico-kit 能力的**旗舰橱窗**（视觉演示最适合参赛截图/视频与官方传播，RANKING §3.4 P=3），并为 OpenStereoPlayer v0.2 端侧 2D→3D 共用深度管线、为 GazeDrop 提供照片投送主闭环。

---

## 1. 产品目标与对标

### 1.1 要解决的问题

1. **PICO 中国区照片/立体查看供给粗糙，差评高度具体**：RANKING §3.4 记录国区直接对标「空间西洋镜」（免费；上游仓库 `Eis4TY/XR-Stereoscopic-Viewer` 为 Unity/C#、MIT、228★，仓库自述「A viewer of Spatial Video and Spatial image in XR devices. PICO 商店：空间西洋镜」，2026-11-13 仍有更新——本规格写作时经 `gh api repos/Eis4TY/XR-Stereoscopic-Viewer` 于 2026-12-04 核验 `license.spdx_id=MIT`、`stargazers_count=228`、`language=C#`）在 PICO 国区有 25 评、推荐率 88%，但差评集中于：全量渲染导致多图黑影/卡顿、某旗舰安卓机型空间视频打不开、mov 不识别、**非 3D 图被强制转 3D**、背景尺度失调、无样图、闪退、重复缩略图，以及求 MR 彩透相框（来源：`docs/clones/RANKING.md` §3.4）。这些差评逐条转化为本规格的验收项（第 2、9、10 章）。
2. **空间照片品类在国际市场已被付费验证，PICO 侧近乎空白**：Vision Pro 的 Spatial Media Toolkit（免费 + 内购）美区聚合 4.58/166 评分，能力含端上深度估计、深度滑块、批量队列、转 Spatial HEIC、SBS/红蓝互转，并两次以 Show HN 发布、获 Apple 精选（来源：`docs/research/claude-sweep/avp-store-patterns.md` 表第 80 行与来源 [22][27]；其官网自称 Vision Pro 端 4.7/802 评分为开发者自述，未能在 Apple 官方页独立复核，标**待核**）；Steam 平台 VR Photo Viewer 定价 $14.99、好评率约 65%，Witoo 免费、约 66%，Quest 商店照片查看器近乎 0 款（来源：`docs/clones/RANKING.md` §3.4，2026-12-04 调研口径）。空间照片/空间视频随 iPhone 15 Pro 与安卓空间视频手机普及，需求处于上升期，但 PICO 现有评分体量小、品类付费意愿未被本地市场验证（RANKING §3.4 D=3、G=4）。
3. **自有内核已在 Space Pro 后台测试打通，产品化增量明确**：仓内 `examples/stereo-viewer`（MIT，产品名「视差放映室 Parallax Studio」）已实现并经 Space Pro 后台测试验证：本地图片/视频解码、MiDaS Small 256 FP16 端侧推理（权重固定版本 + 长度 + SHA-256 校验）、DIBR 重投影/遮挡补洞、`StereoImage(ImageBitmap, TextureLayout.SideBySide)` 系统分眼输出、眼序交换与强度调节，并有 JVM 几何测试与设备测试（来源：`examples/stereo-viewer/README.md`、`MODEL.md`、`app/src/main/kotlin/dev/spacepro/stereoviewer/` 源码，本规格写作时读取）。RANKING §3.4 估 PhotoSpace MVP 主要工作是相册懒加载/缓存、格式识别、轮播与 MR 相框锚定（复用 tracing-table 标定/锚点代码），**MVP 1–2 周**，F=5、E=5。
4. **矩阵与赛事要求**：大赛评分把「真正的空间应用（多窗口、无边界空间、眼手/自然交互）」列为交互体验 15 分，且多窗口是基本要求、30 分钟无崩溃是红线、开源可二次开发加分（来源：`docs/CONTESTS_AND_AWARDS.md` 第 43、48–49、111、117 行）。PhotoSpace 的 W1 图库 + W2 查看 + Stage 相册墙 + 设置 Subwindow + Augment 胶囊天然满足多窗与实景锚定底线；它也是 GazeDrop 照片互传的核心消费端（GazeDrop README 明确接受文件保存在 `Downloads/GazeDrop`、支持图片预览与系统分享入口，来源：`/Users/ln/Developer/Personal/gazedrop-xr/README.md` 第 18–21、76 行）。

### 1.2 对标产品功能与口碑事实（2026-12-04 调研口径）

下表只归纳公开功能形态、价格与差评主题，不复制对方任何资产；名称仅用于功能对比。事实来源为 RANKING §3.4、`docs/research/claude-sweep/avp-store-patterns.md` 与本次 GitHub API 核验。

| 对标（仅功能对标） | 公开事实 | 用户差评 / 局限（公开评论归纳，不披露昵称） | PhotoSpace 的硬性功能对策 |
| --- | --- | --- | --- |
| 空间西洋镜（PICO 国区免费；上游 `Eis4TY/XR-Stereoscopic-Viewer`） | 免费；PICO 国区 25 评、推荐率 88%；上游 Unity/C#、MIT、228★、2026-11-13 更新（`gh api` 2026-12-04 核验）；支持空间视频/空间图像查看 | 全量渲染多图黑影/卡顿；特定机型空间视频打不开；mov 不识别；普通图被强制转 3D；背景尺度失调；无样图；闪退；重复缩略图；求 MR 彩透相框（RANKING §3.4） | 相册分页懒加载 + 缩略图缓存 + 串行帧管线与版本取消（第 8 章）；格式识别器区分原生立体与普通图，**普通图默认原图、转换需用户主动**（P04/P09）；MVP 只承诺 JPEG/PNG/WebP 与 SBS/JPS/MPO，不支持格式给可执行引导；随包 6+ 张 CC0 样片；Apache/MIT 开源；MR 锚定相框（P13/P14） |
| Spatial Media Toolkit（Vision Pro 空间照片工具） | 免费 + IAP；美区 4.58/166；端上深度、深度滑块、wiggle、批量队列、转 Spatial HEIC/MV-HEVC、SBS/红蓝互转；导出 SBS 供 Quest；Show HN 两次、Apple 精选（`avp-store-patterns.md` 第 80 行及来源 [22][27]） | 重 Apple 生态；不做 Quest/PICO 原生应用；开发者自述评分待核；深度转换质量与批量体验依赖端侧算力 | PICO 原生 Spatial Compose 双窗 + Stage MR 墙；MiDaS Small 已在 SM8850P 链路验证；GazeDrop/SAF 零摩擦收图；每文件参数记忆；开源免费无 IAP 不可退陷阱 |
| Steam VR Photo Viewer | Steam 付费 $14.99；好评率约 65%（RANKING §3.4，Steam 官方 API 口径） | 付费且口碑一般；桌面 VR 照片查看形态，无 PICO 原生多窗/MR 锚定证据 | 免费开源；原生眼手多窗 + MR 相框；30 分钟 soak 证据公开 |
| Witoo（VR 照片查看） | 免费；约 66% 好评（RANKING §3.4） | 口碑平庸，功能与完成度粗糙（调研未取得更细评论语料，标**待核**） | 逐条差评验收级打磨 + 公开测试与基准 |
| Quest 商店照片查看器品类 | 近乎 0 款专门照片查看器（RANKING §3.4） | 品类供给空白；Quest 用户多用通用播放器 | 同一 Kotlin 内核与规格未来可移植 Quest（不在本仓 MVP 范围） |
| 手机系统空间照片/空间视频（形态参照） | iPhone 15 Pro 起支持空间照片/空间视频；安卓空间视频手机普及（RANKING §3.4 趋势陈述，未引用具体销量数字） | 空间照片留在手机/Apple 生态；头显内缺少「相册墙 + MR 相框」的空间陈列 | 把手机照片经 GazeDrop 投到 Space Pro，在真实房间里成墙观看；支持 SBS/JPS/MPO 与 equirect |
| 自有基线：视差放映室 `examples/stereo-viewer`（MIT） | 已验证解码/MiDaS/DIBR/StereoImage/眼序/强度与 JVM+设备测试；README 明确「佩戴时的双眼融合仍待体验」 | 单文件查看器：无相册、无格式识别、无持久化偏好、无 MR 墙、无全景 | PhotoSpace 产品化其内核（vendoring 快照），补齐相册/识别/记忆/全景/墙/多窗/soak |

**功能等价清单（评委可对照逐项验证）**：SAF 多选与 GazeDrop/分享收图；相册网格懒加载与收藏/筛选；SBS/JPS/MPO/普通图/equirect 五类识别；原生立体直出与 2D→深度合成两条管线；眼序交换、立体强度/视差缩放、深度模式（快速/MiDaS/自备灰度图）按文件记忆；equirect 球面拖拽浏览与 FOV；窗内相册墙与自动轮播；Stage MR 单相框放置与最多 6 框相册墙、锚点持久化与失效隐藏；W1 图库 + W2 查看 + 设置 Subwindow + Augment 胶囊多窗；眼手/手柄/键盘三通道等价；中英即时切换；无障碍降级；全离线无权限膨胀；30 分钟模拟 + 真机稳定性证据。

### 1.3 设计基调与内容边界

- 与 FocusSpace 的「夜间书桌暖灯/深靛」、TraceSpace 的「宣纸墨绿」区分：PhotoSpace 是**暗房画廊 + 暖木相框**语言——面板默认深炭灰蓝玻璃（`#17191F` 系半透明，让照片色彩成为唯一高饱和主角），正文 `#F3EFE7`（暖白）；品牌主色暖木棕 `#B07D4F`，强调色画廊金 `#D8B36A`；立体/视差状态用青碧 `#6FD3C8`（仅用于「立体/深度」语义与深度图可视化，不用于普通按钮）；收藏用柔朱 `#D9705F`。色值在 Day8 真机对比度走查后冻结进 `PhotoTokens`，并提供「实底高对比面板」开关。
- 少 UI、强内容：查看窗中照片默认占满可用面积，控制条自动半透明、无操作 4 秒后淡出（注视/移动指针即唤回）；相册网格卡片间距 ≥ 12 dp、卡片圆角 16 dp；所有可点元素 ≥ 60 dp 热区。所有用户可见文案走双语键表，不用 emoji 当图标（相框、全景球、立体双眼、收藏星用自绘 VectorDrawable/Canvas 或从 CATALOG 许可图标集选取，第 6 章）。
- 反馈克制：视线扫过控件零震动、零音效；仅挂框成功、翻页（可选轻音）、导入完成、错误给 ≤ 20 ms 短触觉（复用矩阵 `SpatialHapticFeedback` helper，无运行时环境 try/catch 静默，设置可关）；UI 音只用 CATALOG 中 Kenney CC0 短音或代码合成。
- **内容合规与隐私边界**：应用不内置任何商业应用截图、第三方游戏/影视 IP 形象或角色美术；随包样片仅为 CATALOG CC0 的 Poly Haven 场景 HDRI 转换图与本仓固定种子原创生成图（第 6.2 节）；用户照片全程留在本机与 SAF 授权位置，应用无网络权限、无账号、无上传、无崩溃/分析 SDK；MR 墙只在用户主动进入 Stage 并授权 `SPATIAL_DATA` 后运行平面/锚点感知。

### 1.4 用户故事（评审与任务拆分的共同验收口径）

| 编号 | 用户故事 | 可验证验收要点 |
| --- | --- | --- |
| US-01 | 作为家庭用户，我在手机上用 GazeDrop 把聚会照片投到头显，希望打开 PhotoSpace 就能在相册里看到它们 | GazeDrop 保存到 `Downloads/GazeDrop` 后，PhotoSpace「GazeDrop 收件」入口可列出并导入；导入后网格出现缩略图与来源角标；冷/热启动各一次 |
| US-02 | 作为立体摄影爱好者，我有一批 SBS/JPS/MPO 立体照片，希望正确分眼观看且不被二次转换 | 三类格式识别正确；原生管线直接 SBS 分眼；眼序交换生效；每张文件记忆眼序；单测 + 真机样本矩阵 |
| US-03 | 作为普通手机拍照用户，我希望普通照片保持原样，也能一键体验 2D→3D | 普通图默认 `flat`（强度 0，双眼相同）；手动选「MiDaS 立体」后出深度合成；切换不影响其他照片记忆 |
| US-04 | 作为全景相机用户，我有 equirect 360 照片，希望在头显里转头/拖拽看四周 | 宽高比≈2:1 的 equirect 图进入球面模式；拖拽改 yaw/pitch、FOV 滑块生效；`PanoramaMathTest` 锁定 UV 映射 |
| US-05 | 作为 MR 用户，我想把最喜欢的照片挂在真实客厅墙面上，像真相框一样 | Stage 内平面检测 + 头瞄选位 + 捏合放置；相框尺度真实（默认宽约 0.6 m，可 0.3–1.2 m）；退出重进锚点恢复 |
| US-06 | 作为评委，我希望 3 分钟内看懂产品 | 按 §3.2 主流程：启动见 CC0 样片墙 → 打开立体照片 → 切全景 → 进 Stage 挂框 → W1/W2 双窗联动 |
| US-07 | 作为手柄/键盘用户，我没有裸手追踪习惯，希望全部功能可用 | §3.11 映射表每条路径手柄射线与键盘等价；纯键盘可走完导入→查看→挂墙?（挂墙放置用射线/按键取点等价，见 P13） |
| US-08 | 作为无障碍用户，我需要大字号、高对比、减少动效 | 设置三档；大字号下控制条不截断；对比 ≥4.5:1；减动效关闭粒子/弹簧/自动淡出动画 |
| US-09 | 作为隐私敏感用户，我要求照片不出设备 | 飞行模式全流程可用；Manifest 无 INTERNET；CI grep 无网络库；`PRIVACY.md` 与问卷口径一致 |
| US-10 | 作为开发者，我希望代码许可干净、模块可测、能二次开发 | Apache-2.0 仓 + THIRD_PARTY_NOTICES；domain 纯 Kotlin 单测全绿；vendored 内核来源 commit 台账；README 构建说明 |
| US-11 | 作为内容创作者，我希望随包样片与素材许可清晰、可自由使用 | `ASSET_CREDITS.md` 逐文件登记 CATALOG 路径/作者/许可/来源；样片全部 CC0 或原创 MIT；生成脚本可复现 |
| US-12 | 作为评审环境无真机的评委（Devpost 模拟器），我希望模拟器/视频也能理解产品 | 模拟器可启动 W1/W2 并浏览样片（立体融合与 MR 需真机，由 <3 分钟实录与截图佐证）；README 写清评审路径 |

---

## 2. 功能清单

### 2.1 MVP v1.0 参赛版（20 项，范围冻结到 2026-12-19 提交锁定）

> 每项编号即实现任务与测试追踪号（T 表见第 11 章），每项给一句验收标准。2.2 为 v1.1 清单，2.3 为明确不做；参赛版不得留半成品入口。

1. **P01 新仓与工程基线**：新建 `photospace-xr`（Apache-2.0 LICENSE、README、`vibelab.yaml`、`tools/vibelab_check.py` 从 focusspace/tracespace 复制），包名 `io.github.boulea7.photospace`，Kotlin 2.1.20 + AGP 8.13.2 + Gradle 8.13，JDK 21 本地 / JDK 17 云构建，compileSdk/targetSdk 35、minSdk 32、仅 `arm64-v8a`、16 KB 对齐、R1001 三层图标与 SDF meta；验收：`./gradlew testDebugUnitTest assembleDebug assembleRelease assembleDebugAndroidTest` 全绿，`python3 -I tools/vibelab_check.py` 无 FAIL，Space Pro 可安装/启动/退出/恢复，冷启动到 W1 可交互 ≤ 3 s。
2. **P02 应用级单一控制器**：`PhotoApplication` 持有进程级 `PhotoSpaceController`（`StateFlow<PhotoSpaceState>`），统一管理库索引、导入队列、查看会话、轮播、墙会话与设置；W1、W2、设置 Subwindow、Augment 胶囊、Stage 网关全部收集同一实例、只发 intent；验收：任一表面操作后其余表面同次重组更新；代码中不存在第二个持有查看/墙状态的 Composable 或单例。
3. **P03 立体内核 vendoring（MIT 快照）**：从 `examples/stereo-viewer` 复制 `StereoConverter`（DIBR 重投影/遮挡补洞/视差上限）、`MonocularDepth`（LiteRT 1.4.2，GPU 委托 → XNNPACK CPU → 内置 CPU 回退）、`MediaInput`（ImageDecoder/MediaMetadataRetriever 抽象）、`StereoSurface`（`StereoImage` + `TextureLayout.SideBySide`）及其 JVM 测试；文件头加 `PHOTOSPACE-VENDOR` 声明与来源 commit；复制 `app/src/main/assets/model-licenses/` 全部许可文本；把已校验的 `midas_small_256_fp16.tflite`（33,507,904 字节，SHA-256 `bec9bce704789e504ec306196fcb0aabe90fd25c2b9d7db382339741950890ca`，来源 `examples/stereo-viewer/scripts/prepare_model.py` 固定的 HuggingFace 修订 `60029dd4…`；本机已校验副本在 `/Users/ln/Developer/Personal/pico-space-pro-kit/examples/stereo-viewer/app/build/generated/depth-assets/`）放入 `app/src/main/assets/models/` 随仓分发，保留 `prepare_model.py` 复现脚本；验收：vendored `StereoConverterTest`/`MonocularDepthTest`/`MediaInputTest` 在新仓全绿；设备测试在 Space Pro 报告实际推理后端与单次用时；构建不依赖运行时访问 HuggingFace。
4. **P04 立体格式识别器**：纯 Kotlin `StereoFormatDetector` + `MpoParser`：① 文件名标记（`SBS/LR/RL/JPS/3D/side-by-side` 等，大小写与分隔符宽容）；② 尺寸启发（宽/高 ≥ 1.8 且可等分左右）判 SBS 候选；③ JPS 按文件名 + SBS 结构；④ MPO 解析 JPEG APP2/MPF 目录，定位两个图像帧偏移并能解码左/右帧；⑤ equirect 判据（宽高比 ≈ 2:1 且文件名含 `360/pano/equirect` 或 EXIF 全景标记）；⑥ 其余为 `plain`。识别结果可被用户手动覆盖并记忆；验收：`FormatDetectorTest` 用入库最小夹具（含合成 MPO）覆盖六类与坏文件；识别不确定时按 plain 处理且不强制转 3D。
5. **P05 导入管线**：SAF `ACTION_OPEN_DOCUMENT`（`image/*`、`EXTRA_ALLOW_MULTIPLE`）+ `ACTION_GET_CONTENT`；对选中 URI 调 `takePersistableUriPermission`；Manifest 注册 `ACTION_VIEW`/`ACTION_SEND`（`image/*`）入口（冷/热启动）；「GazeDrop 收件」按钮经 SAF 定位 `Downloads/GazeDrop`（不依赖 GazeDrop 内部协议，兼容目录不可见时手动导航）；对一次性 `SEND` content URI 与 GazeDrop 文件按需要复制到 `filesDir/library/`；导入经单线程队列（`ImportQueue` 状态机 QUEUED→META→INDEXED/FAILED），逐张解码元数据（尺寸/方向/格式）、生成缩略图与 `PhotoRecord`；验收：一次选 50 张（含 1 张坏文件）全部入队，好图入库、坏图在导入报告中列出且不阻塞；`am force-stop` 后已索引记录不丢。
6. **P06 相册库索引与持久化模型**：`LibraryStore` 管理 `photos.json`（`schemaVersion=1`，结构见 §7.1），记录 `PhotoRecord`（稳定 id、URI/来源、文件名、尺寸、方向、格式分类、收藏、相册分组、导入时间、最近查看、缩略图路径）；设置走 `SharedPreferences("photospace_settings")`，每照片偏好走 `photo-prefs.json`，墙框走 `wall-frames.json`；三类 JSON 均 tmp+fsync+rename+`.bak` 原子写，主备皆坏隔离为 `*.corrupt-<epochMs>` 并以空库启动 + 顶部状态条提示；验收：`LibraryCodecTest`/`PhotoPrefsCodecTest`/`WallCodecTest` 往返与缺字段默认通过；`LibraryStoreTest` 覆盖原子写、bak、损坏恢复；force-stop 后数据不丢。
7. **P07 缩略图缓存与懒加载网格**：自研 `ThumbnailStore`（`ImageDecoder` 按长边 320 px 采样 + `android.util.LruCache` 内存 + `filesDir/thumbnails/` 磁盘 LRU，上限约 200 MB、按最久未用清理），不引入 Coil/Glide（依赖面与 stereo-viewer 基线对齐，位图回收纪律自控）；W1 用 `LazyVerticalGrid`（列数随窗宽 3–6 自适应）分页/分块加载，卡片显示缩略图、文件名（两行省略）与格式角标（立体/全景/收藏，不仅靠颜色）；验收：2000 条索引的合成库下滚动稳态 App 帧 ≥ 80 fps、缩略图解码不阻塞主线程、缓存命中后二次滚动无解码；`ThumbnailStoreTest` 用临时目录验证 LRU 驱逐与采样尺寸。
8. **P08 W1 相册库主窗**：Manifest `MainPlanarWindow`（`Form.Planar` style=1，默认 1280×820 dp，`materialbackground=1`，experimental meta + R1001 meta）；顶栏（品牌「PhotoSpace 空间相册」+ 导入按钮 + 视图切换「网格/相册墙」+ 轮播开关 + 语言中/EN + 设置齿轮）；左侧来源/相册栏（内置 CC0 样片集、原创习作、GazeDrop 收件、SAF 文件夹、收藏、全景、立体）；主区网格；空态有「导入第一张照片」引导与「样片已就绪」入口；首次启动显示一行可关闭操作引导；验收：W1 首帧即渲染内置样片网格（不依赖存储加载）；所有控件为 PICO design 组件或带 `spatialHoverEffect` 的可点包含形状，`semantics` 齐全。
9. **P09 W2 查看窗与双管线立体呈现（核心）**：独立 `WindowContainer(id="photo_viewer")`（默认 1180×860 dp，`resizeType=Automatic`，最小 900×640 dp）；中央 `StereoSurface`；查看管线严格分两条：**原生立体管线**（`native`：SBS/JPS/MPO 解码出左右半幅后直接组成 SBS 位图交 `StereoImage(SideBySide)`，不经过 DIBR；眼序交换 = 交换左右半幅）与**深度合成管线**（`depth_quick`/`depth_midas`/`depth_map`：普通图经深度估计 + `StereoConverter.convert` 产出 SBS）；`flat` 模式强度 0 输出相同双眼；底部控制条（上一张/轮播播放暂停/下一张、深度模式分段、强度滑块 0–1、视差缩放 0.5–1.5、交换眼序、并排预览、全景入口、挂到墙上、收藏、信息）；控制条 4 s 无操作淡出；验收：原生 SBS 照片不被二次 warp（单测断言管线选择与半幅交换）；强度 0 时两眼像素相同；强度/眼序/模式改动在 worker 串行执行且旧帧版本取消、不发布过期位图；`StereoSurface` 在 W2 真机经系统分眼输出（Day9 佩戴主观融合记录）。
10. **P10 每文件偏好记忆**：`PhotoPreferenceStore` 以 `photoId`（库内记录）为键持久化 `stereoMode/strength/parallaxScale/swapped/depthMode/panoramaYaw/panoramaPitch/panoramaFov/frameWidthM`；查看器打开照片时应用其偏好，用户调整后合并写盘（300 ms 合并 + `onStop` 强制落盘）；「恢复默认」按钮清该文件偏好；验收：改某照片强度与眼序 → 切走 → 切回保持；杀进程重启保持；`PhotoPrefsTest` 覆盖合并/默认/clamp。
11. **P11 全景查看器（equirect 球面）**：`PanoramaMath`（纯 Kotlin：视线方向 (yaw,pitch) → equirect UV 的正反算、FOV 缩放、边界 wrap，JVM 测试）+ `PanoramaRenderer`（OpenGL ES 2.0 球面网格 + equirect 纹理，`GLSurfaceView`/Compose `AndroidView` 承载；手柄射线/裸手拖拽/触摸改 yaw/pitch，FOV 滑块 60°–120°，可选 5°/s 自动慢转）；仅对 `equirect` 分类照片显示「全景模式」主入口，也可在查看器手动切换；纹理复用当前解码位图（长边 2048，超出采样）；验收：`PanoramaMathTest` 覆盖正反向一致、极点/接缝 wrap、FOV 端点；真机拖拽无明显延迟、90 Hz 下 GL 帧达标（§8）；Day1 spike 确认 Spatial SDK 6.3.4 是否提供静态全景图现成路径（`VideoMaterial` equirect 文档主要面向视频，来源 `examples/stereo-viewer/README.md` 引用的 PICO 文档），若有且更稳则优先采用并回写本文，否则用自研 GLES。
12. **P12 窗内相册墙视图与轮播**：W1 内「相册墙」模式把当前来源/相册的照片渲染为带原创相框边框的墙面布局（错落网格 + 轻微 Z 层差，Compose Canvas/Layout，非 3D），注视相框 hover 高亮、捏合打开 W2；轮播引擎 `CarouselEngine`（纯 Kotlin + 注入时钟）支持 3/5/10 s 间隔、暂停/继续、循环、手动翻页重置计时；W2 与墙视图共用同一轮播状态（W2 打开时以 W2 为准）；验收：`CarouselEngineTest` 假时钟覆盖间隔/暂停/跨页/循环；轮播切换走同一帧管线版本取消，快速手动翻页不积压任务。
13. **P13 MR 相框放置（Stage 核心名场面）**：复用 `tracespace-xr` 已产品化的 Stage 桥接层（`spatial/stage/TraceStageGateway.kt`、`TraceStageRuntime.kt`、`StagePlaneRoom.kt`、`StageRaycast.kt`、`StageAnchorMesh.kt`、`StageReticlePanel.kt` 等，Apache-2.0，复制时改包名 `io.github.boulea7.photospace.spatial.wall` 并保留其 LICENSE/NOTICE 与来源 commit；几何复用 kit `examples/spatial-measure/.../Geometry.kt` 与 tracing-table `TraceTracking.kt` 的 `PlaneTrackingManager`/`PlaneAnchor`/`HMDTrackingProvider` 用法）。流程：W2 点「挂到墙上」→ 经 `TraceStageGateway.open(navigator)` 进入 Full Space Mixed 舞台（style=1）→ 首次使用请求 `com.picovr.permission.SPATIAL_DATA`（拒绝则显示说明卡并返回 W2，面板功能不受影响）→ 平面检测中显示开口准星与「看向墙面/桌面」引导 → 头瞄射线命中平面后显示相框预览（真实尺度，默认宽 0.6 m、按照片比例定高）→ 捏合/扳机/空格确认放置 → 相框以 Compose `AttachmentPanel` 固定矩形承载照片与自绘边框（MVP 边框为原创 Canvas/矢量木色框，色值参考 CATALOG `polyhaven/textures/dark_wood/` 但代码原创绘制），放置成功给短触觉 + 轻音；验收：Day9 真机在白墙/木桌两种表面各放置 3 次，位置与尺度主观正确、无穿模；权限拒绝路径不崩溃。
14. **P14 多相框相册墙与锚点恢复/失效**：一个墙会话最多 6 个相框（`WallFrame`：id、photoId、anchor 标识、变换快照、宽高米、放置时间）；每框可换片（从 W1 选片发送到 Stage）、调宽（0.3–1.2 m 滑块/`[` `]`）、移除（确认）；锚点经 `PlaneTrackingManager.loadAllAnchors()` 与订阅更新恢复（沿用 TraceSpace 的 ADDED/LOADED/UPDATED/REMOVED 处理与 3.5 s 快照超时）；平面/锚点丢失、头姿中断超 300 ms 进入 RECOVERING 宽限、锚点失效时相框 ≤1 s 隐藏并显示原因（「墙面跟踪丢失，请重新挂框」），不出现错位残留；`wall-frames.json` 原子持久化，kill 重启后进入 Stage 自动恢复全部有效相框并提示「已恢复 N 个相框」；验收：`WallAnchorCodecTest` 往返；真机移动/遮挡平面后失效与恢复行为符合；开关 Stage 20 次后跟踪资源停止（logcat 无持续循环）、窗口/Activity 数恒定。
15. **P15 多窗口与生命周期**：W1（根 `MainPlanarWindow`）+ W2（固定 id `photo_viewer`，经 `LocalSpatialNavigator.openWindowContainer/closeWindowContainer` 幂等打开）+ 右侧调整 `Subwindow`（380 dp，`SubwindowPlacement.Right`，含深度/强度/眼序/全景 FOV/相框尺度/默认模式）+ 底部 Augment 胶囊（当前照片名 + 格式角标 + 模式 + 轮播状态）；W2 声明不自动打开；语言切换只改 `PhotoI18n.language` StateFlow，不重建 Activity；Activity `configChanges` 全配置 + `OnBackInvokedCallback` + `singleTask`；`Application.onStop` 强制落盘；验收：W1/W2 同屏可见可操作；W2 反复开关 30 次 `dumpsys window`/`dumpsys activity activities` 容器与 Activity 数恒定。
16. **P16 三通道输入等价**：所有控件用 `com.pico.spatial.ui.design` Button/Slider/Switch/分段控件（自动接 gaze-hover + 捏合/扳机）；自定义相框/墙卡片用 `spatialHoverEffect()` + 可点包含形状；键盘映射：`←/→` 上一张/下一张、`Space` 轮播播放暂停（查看器聚焦时）、`F` 收藏、`P` 全景模式、`W` 挂墙、`S` 开/关 W2、`G` 开设置、`Esc` 走返回优先级（设置 Subwindow → 确认卡 → W2 → W1 根 → 退出）；滑块聚焦后方向键 ±1（强度 ±0.05、FOV ±5°、相框宽 ±0.05 m，Shift 加倍）；验收：纯键盘从启动完成「选样片 → 切 MiDaS → 拖强度 → 交换眼序 → 开全景拖视角 → 开 W2 → 收藏」全流程；纯眼手与手柄射线路径分别走查等价。
17. **P17 中英双语即时切换**：`PhotoStrings` 双语数据类 + `PhotoI18n`（`StateFlow<AppLanguage>`），所有 UI 文案经键表；`res/values/strings.xml` 中文默认、`values-en/strings.xml` 仅 `app_name`；语言持久化、切换不重建；验收：`I18nCompletenessTest` 锁定 zh/en 字段与参数化键集合一致、扫描 main 源码无遗漏用户可见中文字面量（注释除外）；切换后 W1/W2/Stage HUD/错误文案即时变化且杀进程保留。
18. **P18 无障碍与视觉门禁**：`PhotoTokens` 集中色值/字号/圆角/热区；可点元素 ≥ 60 dp、相邻间距 ≥ 16 dp、破坏性操作（移除相框/清空库索引）间距 ≥ 24 dp 并二次确认；设置提供「实底高对比面板」「大字号（标准/大两档）」「减少动效」「触觉开关」「UI 音效开关」；所有可点元素有 `contentDescription`/`semantics`；减少动效下控制条不做淡出动画、相框放置无弹簧位移、深度切换无过渡；验收：`node tools/spatial-lint/cli.mjs --strict` 0 error；grep 门禁无 `#000` 实色描边、无 emoji 图标；大字号下控制条与卡片不截断；文字对比 ≥ 4.5:1 色值审查 + 真机走查。
19. **P19 测试与静态门禁**：`testDebugUnitTest` 覆盖 P03/P04/P06/P07/P10/P11/P12/P14/P17 全部纯逻辑与第 9.1 节 30 分钟模拟；`assembleDebug/Release`、`assembleDebugAndroidTest` 通过；产品仓自带 `scripts/check-ip-gate.sh`（对标产品名、Spatial Media Toolkit、Steam/Witoo 等敏感词与第三方 IP 词在 `app/` 与仓根物料 0 命中，`docs/` 白名单）、`scripts/zero-leak-audit.sh`、`scripts/verify-licenses.sh`（依赖许可扫描无 GPL/LGPL/AGPL/CC-NC）、`tools/check_assets.py`（`ASSET_CREDITS.md` 与 `assets/samples/` 实际文件、CATALOG 来源路径、SHA-256 一致）；GitHub Actions（JDK 21）跑单测 + lint + spatial-lint + 三门禁；验收：干净克隆全绿，输出存档进 README/soak 报告。
20. **P20 30 分钟稳定性与参赛包**：按第 9 章完成主机侧 30 分钟模拟测试（CI 可跑）与 Space Pro 真机 30 分钟 soak（用户执行 adb/佩戴，Agent 不运行 adb），留 0 崩溃/ANR、内存稳态、句柄/位图不泄漏、窗口数恒定、热无 throttling 的报告；参赛包齐备 Apache-2.0 LICENSE、`THIRD_PARTY_NOTICES.md`（Apache Stage 桥、MIT 内核、MiDaS/EfficientNet/LiteRT 许可、CC0 素材台账、PICO SDK EULA 说明）、`ASSET_CREDITS.md`、README（构建/安装/测试/操作/许可/PICO SDK 前置）、`PRIVACY.md`（含 `{{发行主体}}`/`{{联系邮箱}}`/`{{隐私政策网址}}` 占位替换）、`vibelab.yaml` 真实字段、R1001 图标、2560×1440 宽海报与 1024² 方海报、≥1 张 2560×1440 真机详情图、<3 分钟真实实录（前 15 秒钩子见第 14 章）、中英简介与 AI 工具使用说明、锁定 40 位 Commit；验收：`vibelab_check.py` 无 FAIL，物料对照 VIBELAB_RULES §5 规格逐项合格；提交由用户本人执行。

### 2.2 v1.1 功能清单（赛后 / 2027-02-01 Devpost 版，MVP 不入口）

- **V11-1 网络相册源**：SMB/WebDAV 相册浏览（smbj Apache-2.0 / OkHttp Apache），连接向导与中文错误建议复用 SpatialFiles/NetSight 诊断边界；只连接用户自有服务器，不内置任何商业云相册。
- **V11-2 批量 2D→3D 转换与导出**：批量队列（MiDaS/ZipDepth 评估）、导出 SBS/JPS 文件经 SAF 保存或 GazeDrop 回传；与 OpenStereoPlayer v0.2 共用深度管线与公开基准（RANKING §3.10）。
- **V11-3 视频与空间视频**：复用 vendored `MediaInput` 视频帧路径做照片库旁的视频查看（暂停/跳转/静音），评估 MOV/MP4 与空间视频（MV-HEVC）识别；竞品「mov 不识别、空间视频打不开」差评转回归用例；格式支持矩阵以真机为准（部分标**待核**）。
- **V11-4 CC0 3D 相框与自动相册墙**：用 CATALOG `polyhaven/models/fancy_picture_frame_01`、`hanging_picture_frame_01`、`standing_picture_frame_01`（CC0）+ `polyhaven/textures/dark_wood/` 经 Spatial Core ECS `ModelComponent`/glTF 加载做写实相框；沿检测平面自动排版多框（网格/错落），替代逐张手动放置。
- **V11-5 相册管理增强**：自建相册/分组、标签、重命名、删除索引与私有副本（绝不删除用户 SAF 原文件）、照片信息面板（EXIF 拍摄时间/机型，本地读取）、收藏导出。
- **V11-6 分享与联动**：生成 SBS/全景预览图或明信片式 PNG 经系统分享/GazeDrop 发出；与 SpatialFiles 互跳（`ACTION_VIEW` + `content://`）、为 OpenStereoPlayer 交接立体图/视频；可选「在 TraceSpace 中以该图为临摹参考」深链（目标包未安装则隐藏）。
- **V11-7 画廊环境**：Full Space 可选 CC0 HDRI 画廊环境（CATALOG §11.1 六套博物馆/摄影棚 HDRI 转环境）与博物馆环境音（`audio/freesound/museum-gallery/` CC0），做「私人画廊」沉浸模式；面板模式仍为默认。
- **V11-8 更多语言与模拟器评审优化**：日/韩等语种（按反馈）；Devpost 模拟器路径的无真机降级演示与自动化截图脚本。

### 2.3 明确不做（MVP 不得留入口）

- 账号、登录、云同步、多设备、社交 feed、评论、UGC 内容流、在线相册/网盘直连（不抓取百度/腾讯等商业服务）。
- 任何网络请求与远程图片/字体/音频（Manifest 不声明 `INTERNET`；不引入 OkHttp/Retrofit/Coil 网络构件）。
- 相机取流/VST 拍照、云端深度 API、AI 生成图片、人脸/场景自动识别标签（端侧仅运行 MiDaS 深度模型）。
- 视频播放与空间视频（v1.1；内核能力保留但产品入口不开放）。
- 申请 `HAND_TRACKING`/`EYE_TRACKING` 运行时权限或读取 26 关节/眼动数据；dwell 驻留确认模式。
- 付费/IAP/内容商店/订阅；不做 PICO Entitlement 接入（若未来收费，按 RANKING §4 商业化原则走买断/内容包并适配器隔离）。
- 任何第三方游戏/影视 IP 的相框、样片、名称或文案；不使用对标应用的图标、截图、宣传语。

---

## 3. 屏幕与眼手交互流程

### 3.1 屏幕/表面清单与输入总原则

| 表面 | 形态 / id | 尺寸 / 位置 | 角色 |
| --- | --- | --- | --- |
| **W1 相册库主窗** | 主 Planar `WindowContainer`，Manifest meta id `MainPlanarWindow`，`style=1 Form.Planar`，`materialbackground=1` | 默认 1280×820 dp，可拖标题栏移动、拖角缩放；首开距人约 1.75 m（SPATIAL_DEV_ROUTES §2） | 来源/相册导航、懒加载网格、窗内相册墙、导入、视图切换、设置/语言入口；应用入口 |
| **W2 照片查看窗** | 独立 `WindowContainer(id="photo_viewer")`，`resizeType=Automatic`，`WindowContainerSize(1180.dp, 860.dp, 0.dp)`，`WorldScale.Dynamic`，`enableMaterialBackground=true` | Shared Space 中可拖到 W1 旁；稳定 id 单例 | 立体/全景/原图查看、双管线渲染、控制条、每文件参数 |
| **调整 Subwindow** | 原生 `Subwindow(SubwindowPlacement.Right, 380.dp)`，`followViewpoints={Front,Left/Right}` | 贴 W2（或 W1）右侧 | 深度模式、强度、视差缩放、眼序、并排预览、全景 FOV/自动转、相框尺度、默认模式、关于/许可 |
| **Augment 状态胶囊** | `window.Augment`（Bottom 锚点，`enableMaterialBackground = !opaqueSurfaces`） | 视野下方玻璃胶囊 | 当前照片名 + 格式角标（普通/立体/全景）+ 模式 + 轮播状态 + 语言快捷 |
| **PhotoWallStage（MR 相册墙）** | Full Space Mixed 舞台（`DefaultStage`/Stage，style=1 Mixed），由 `TraceStageGateway.open(navigator)` 打开；Sense Pack 平面/锚点 API 仅在 Stage 内调用（SPATIAL_DEV_ROUTES §2） | 真实房间米制、原点脚底；相框锚定真实平面 | 平面检测、头瞄准星、相框放置/多框墙、锚点恢复与失效提示 |

输入总原则（依据 `examples/stereo-viewer` 已验证的 Compose/Spatial 用法与 tracespace-xr Stage 桥接实践）：

- PICO design 控件内置空间输入链：注视/射线聚焦驱动 hover 与 PICO 指示，裸手捏合或手柄扳机触发 `onClick` 并自带触觉配置；主路径全部用这些控件，模板代码不需要手写指针手势。
- 视线扫过任何控件**零震动、零音效**；触觉只在放置相框、导入完成、刻意提交时触发（复用 `SpatialHapticFeedback`）。
- 不申请 `HAND_TRACKING`/`EYE_TRACKING`：面板 hover 与捏合由系统输入链提供；Stage 头瞄射线用 `HMDTrackingProvider`（与 tracing-table/TraceSpace 同路径，不读手部关节）。
- 三条通道（裸手眼手 / 手柄 / 物理键盘）对每个主流程等价；无键盘/手柄时眼手完整，反之亦然。
- 所有重活（解码、深度推理、DIBR、JSON、缩略图）在串行 worker/单线程 IO；UI 线程只收集 StateFlow 与绘制。

### 3.2 主流程总览（评审 3 分钟可走完）

```
启动 W1（深炭画廊，默认打开「CC0 样片集」网格，首屏即见 6 张样片）
  → （可选）点「导入」：SAF 多选 / 分享图片 / GazeDrop 收件 → 队列解码 → 网格出现缩略图
  → 注视一张立体样片（SBS 角标）捏合 → W2 打开：原生分眼，StereoImage 左右半幅
  → 拖强度/交换眼序（仅深度合成项可用强度）；参数按文件记忆
  → 选一张普通样片 → 点「转立体·MiDaS」：worker 推理（首次约 1–3 s）→ DIBR 出双眼
  → 选全景样片（全景角标）→ 「全景模式」：GLES 球面，拖拽转头看四周，调 FOV
  → 回 W1 切「相册墙」视图：相框卡片墙面 + 自动轮播
  → W2 点「挂到墙上」→ 进入 PhotoWallStage（首次授权 SPATIAL_DATA）
  → 看向真实墙面，开口准星命中平面 → 捏合放置相框（真实尺度、触觉+轻音）
  → 重复挂第 2–6 框 / 换片 / 调大小 / 移除；移动遮挡后锚点失效隐藏并提示
  → 退出 Stage 回 W1/W2；kill 重启后墙框自动恢复
  → 全程 W1+W2+Subwindow+Augment 状态一致；中/EN 即时切换
```

### 3.3 S0 启动与首屏

1. `PhotoApplication.onCreate` 初始化 `PhotoSpaceController`：IO 线程加载 `settings`、`photos.json`、`photo-prefs.json`、`wall-frames.json`（主文件→`.bak`→默认；坏文件隔离）；`launch { DefaultWindowContainer { PhotoDesk() } }` 建 W1；首帧直接渲染内置样片目录（`assets/samples/catalog.json` 驱动，样片随 APK），不等待存储加载。
2. W1 首屏布局：顶栏（品牌 + 导入主按钮 + 网格/墙切换 + 轮播 + 中/EN + 设置）；左栏来源列表（每项带数量与格式小图标）；主区 `LazyVerticalGrid` 首批 24 张卡片；底部状态条（库总数、缓存占用、导入队列进度）。
3. 内置样片集（第 6.2 节）：4–6 张由 CATALOG CC0 Poly Haven HDRI 转换的 equirect 全景 JPG（同时出现在「全景」来源）、6–8 张本仓脚本原创生成的普通风格图（含适合深度演示的前后层次构图）、1 张由原创脚本生成的 SBS 立体对样片（用于原生管线零导入演示）；`catalog.json` 给每张样片预置 `format` 与默认偏好，保证评审首屏就能点到三类内容。
4. 首次启动在网格上方显示一行可关闭引导：「注视照片会高亮，捏合打开；点『导入』可从文件或 GazeDrop 收件箱加入照片」；不遮罩、不阻断；无任何运行时权限弹窗（`SPATIAL_DATA` 仅在首次进 Stage 时请求）。
5. 若系统空间输入服务异常，控件仍可经手柄/键盘操作，不出现「进不去」。

### 3.4 S1 导入照片（SAF / 分享 / GazeDrop）

1. **SAF 多选**：捏合「导入」→ PICO 系统文件选择器（`ACTION_OPEN_DOCUMENT`，`image/*`，`EXTRA_ALLOW_MULTIPLE`）；用户逐张/多选返回 URI；Controller 对每个 URI 尝试 `takePersistableUriPermission`（失败不阻断，当次会话可用）；入 `ImportQueue`。
2. **队列处理**：单线程 worker 对每张 URI 用 `MediaInput`/`ImageDecoder` 读边界尺寸与 EXIF 方向（ImageDecoder 自动应用编码方向，含镜像 EXIF，来源 `MediaInput.kt` 注释），跑 `StereoFormatDetector`，生成 320 px 缩略图入 `ThumbnailStore`，写 `PhotoRecord`；进度经 StateFlow 反映到 W1 底部队列条（`3/50`）；完成给一次轻触觉与状态条「已导入 N 张，M 张无法读取」；坏文件记录原因（不支持格式/解码失败）并在导入报告中可查看，不影响其他照片。
3. **分享入口**：其他应用（含系统相册、文件管理器、GazeDrop 发送页）选图片 → 分享 → PhotoSpace，或 `ACTION_VIEW` 打开 `content://` 图片；Manifest intent-filter 与 stereo-viewer 同款（已验证的 `VIEW` + `image/*`）；冷启动时 Activity 取 Intent 交 Controller 入队；`SEND` 的一次性 URI 立即复制到 `filesDir/library/`（避免授权失效），记录 `uriKind=send_copy`。
4. **GazeDrop 收件**：左栏「GazeDrop 收件」→ 先尝试经 SAF 打开 `Downloads/GazeDrop`（GazeDrop README 原文约定接受文件保存在此目录，来源 `/Users/ln/Developer/Personal/gazedrop-xr/README.md` 第 18 行）；列出其中图片（按修改时间倒序、已导入的标记「已在库」）；用户勾选导入；目录不可见时显示「请用『导入』手动导航到 Download/GazeDrop」引导，不依赖 GazeDrop daemon/端口/配对协议。
5. 导入不复制用户 SAF 原文件（仅持久 URI + 缩略图 + 元数据）；只有一次性分享 URI 与需要离线稳定访问的 GazeDrop 文件复制私有副本；「移除记录」只删索引与缩略图/私有副本，绝不删除用户原文件（UI 文案明确）。
### 3.5 S2 相册库浏览、筛选与收藏

1. 左栏来源切换：内置样片集 / 原创习作 / GazeDrop 收件 / 收藏 / 全景 / 立体 / 全部照片；选择经 Controller 更新 `LibraryFilter`（source、format、favorite、albumId），网格用 `LazyVerticalGrid` 按过滤结果重建分页；顶部搜索框（PICO design `TextField` + 物理键盘/系统 IME）按文件名子串过滤（中文 IME 真机验证列入 Day9，矩阵中 SpatialFiles 已把中文输入列为差评点）。
2. 卡片交互：注视卡片 → `spatialHoverEffect` 高亮 + 轻微上浮（零音效零震动）；捏合/扳机/Enter 打开 W2 并定位该照片；卡片右上角收藏星（≥60 dp 热区，捏合切换，柔朱填充 + `semantics` 选中态）；格式角标用文字+图形双编码（「3D」「360」「★」），不仅靠颜色。
3. 网格滚动：缩略图按需解码（可见区 + 预取一行），快速滚动时取消过期解码；滚动位置与每来源分页记忆；窗口缩放后列数自适应（3–6 列），卡片最小宽 220 dp。
4. 信息与管理：卡片长按/手柄长按或卡片上「⋯」打开小菜单（打开、收藏、查看信息、移除记录）；「移除记录」走确认卡（「仅从 PhotoSpace 移除索引，不会删除设备上的原文件」），破坏性按钮间距 ≥ 24 dp。

### 3.6 S3 查看照片与立体呈现（双管线）

1. W2 打开时 Controller 以当前 `PhotoRecord` + 其 `PhotoPreference` 构建查看会话：`ViewerSession` 状态 `LOADING → READY → CONVERTING → PRESENTING`（异常 `ERROR` 带可执行文案）；首帧先显示缩略图放大占位（模糊/低清），全分辨率帧到达后替换，避免黑屏。
2. **原生立体（native）**：`StereoFormatDetector` 判为 SBS/JPS/MPO 且用户未覆盖时，worker 解码全图（长边 ≤ 2048）；MPO 经 `MpoParser` 取左右帧并合成为 2w×h SBS；`StereoSurface` 直接 `StereoImage(pairBitmap, TextureLayout.SideBySide)`；「交换眼序」交换左右半幅后重发（或等价的 SDK 布局翻转，Day9 以真机分眼方向为准并回写）；强度滑块在 native 模式禁用并提示「原生立体无需深度强度」。
3. **深度合成（depth）**：普通图默认 `flat`（强度 0，`StereoConverter` 输出相同双眼）；用户选「快速估深」（色彩/纹理/位置线索，零模型）或「MiDaS」（256×256 FP16，LiteRT，GPU 委托失败回退 XNNPACK/CPU，沿用 `MonocularDepth` 已验证路径）或「深度图」（用户自备同宽高比灰度图，白近黑远）；`StereoConverter.convert(pixels,w,h,strength,swap,depth)` 做逐像素重投影 + 遮挡背景取样，最大视差限单眼画宽 2%（README 已验证常量）；强度默认 0.45、范围 0–1，另设「视差缩放」0.5–1.5（等价虚拟瞳距，乘到位移上；**不声称调节硬件 IPD**，Space Pro 是否有系统 IPD API 标**待核**且 MVP 不依赖）。
4. 调节体验：拖强度滑块时每次变化 `updateFrame()` 递增 `frameVersion`，worker 只处理最新版本（沿用 ViewerController 的版本取消与「已发布帧不 recycle」纪律）；DIBR 在 1024 长边约 200 万像素，目标 worker 单帧 ≤ 120 ms（快速模式）/ MiDaS 推理用时以设备测试报告为准（首次加载模型 ≤ 3 s）；拖动期间 W2 App 帧仍 ≥ 80 fps（重活在 worker）。
5. 「并排预览」开关：`previewPair=true` 时用普通 `Image` 显示完整 SBS 合成图供平板/截图检查（stereo-viewer 已实现）；关闭时走 `StereoImage` 分眼。
6. 翻页：控制条/`←/→`/手柄摇杆/轮播自动切换；切换时旧会话资源按版本失效，`MediaInput` 关闭、位图回收（已发布给 SDK 的帧除外）；W2 标题栏显示文件名与 `第 n / N 张`。
7. 错误兜底：模型推理失败 → 错误条「设备未完成模型推理，可切换快速模式或原图」并自动回退 `depth_quick` 一次；文件解码失败 → 「无法读取这张照片，请重新导入或用系统相册导出 JPEG」；任何错误不崩溃、不丢库。

### 3.7 S4 全景浏览（equirect 球面）

1. 进入：格式为 `equirect` 的照片在 W2 显示「全景模式」主按钮（或 Subwindow 开关）；进入后中央从 `StereoSurface` 切换为 `PanoramaRenderer`（GLES 球面）；退出回到平面/立体查看，状态与视角偏好保留。
2. 交互：裸手在 W2 面板区域拖拽（Compose 指针事件 → `PanoramaController.drag(dx,dy)`）或手柄射线拖拽/摇杆改 yaw（环绕 0–360 wrap）与 pitch（钳制 ±85° 防极点翻转）；FOV 滑块 60°–120°（默认 90°）；「自动慢转」开关以 5°/s 旋转，用户拖拽时暂停 3 s 后恢复；键盘 `←/→/↑/↓` 微调（Shift 加倍）。
3. 渲染：球面网格（如 48×24 段）UV 与 equirect 纹理；`PanoramaMath` 提供触摸位移→角度增量与方向→UV 的纯函数；纹理长边 2048、`GL_TEXTURE_MIN_FILTER=LINEAR_MIPMAP_LINEAR`（若生成 mipmap 失败回退 LINEAR）；`onDispose` 删除 GL 资源与纹理。
4. 验收与降级：`PanoramaMathTest` 锁定映射；Day1 spike 记录 GLES 在 Spatial Compose `AndroidView` 中的生命周期与 90 Hz 表现；若 GLES 路径在真机出现合成冲突，降级为「equirect 展开图 + 可拖拽视窗（Canvas 采样）」的 2D 全景浏览并在 SPEC 回写，全景仍可用但不承诺球面沉浸。

### 3.8 S5 相册墙视图与轮播

1. W1 切到「相册墙」：当前筛选结果以墙面布局呈现——每帧是自绘木色/极简边框包裹的卡片（按照片宽高比定框），沿虚拟墙面分 2–3 排错落排列，卡片有轻微 Z 层与投影（Compose `graphicsLayer`）；墙可在窗内上下/左右滚动（`verticalScroll`/自定义），注视卡片 hover 上浮。
2. 轮播：开启后轮播引擎按间隔（默认 5 s，可选 3/5/10）高亮当前框并缓慢推进（墙视图内自动滚动使当前框居中；W2 内则直接换片）；手动操作立即重置计时；轮播到立体照片时 W2 若打开则按其管线呈现，墙视图本身显示平面缩略。
3. 「挂到墙上」入口在 W2 控制条与墙视图卡片菜单两处；Stage 墙与窗内墙视图是两个表面：窗内墙是浏览/选片 UI，Stage 墙是真实空间锚定的相框（第 3.9 节）。
### 3.9 S6 MR 挂相框与空间相册墙（Stage 核心交互）

1. **进入与授权**：W2「挂到墙上」→ Controller 经 `PhotoWallGateway`（vendored `TraceStageGateway` 模式）调 `SpatialNavigator.open` 打开 Stage；若未授予 `com.picovr.permission.SPATIAL_DATA`，先显示系统授权请求与一句用途说明（「用于检测真实墙面并把相框锚定在墙上」）；拒绝后显示说明卡 +「返回相册」，W1/W2 一切功能照常（面板查看不依赖该权限）。
2. **平面扫描与瞄准**：Stage 运行 `StagePlaneRoom`（`PlaneTrackingManager.start()` + `subscribeAnchorUpdate` + `loadAllAnchors` 快照，3.5 s 超时）与 `StageRaycast`（`HMDTrackingProvider` 头部射线与索引三角形/平面求交，几何复用 `Geometry.kt` 有界射线）；开口准星（`StageReticlePanel` 同款双色刻线）命中平面时变实并显示相框预览轮廓与尺寸；无命中/头姿数据过期（300 ms）时准星开口、放置按钮禁用并给引导文案。
3. **放置**：捏合/扳机/空格（按键转发以 tracespace 已验证模式为准，Day6 spike 复核）确认 → 以命中点为相框中心、平面法线为朝向生成 `WallFrame`（默认宽 0.6 m，高度按照片宽高比；竖图默认高 0.6 m 量级并 clamp）；创建锚点记录与变换快照；相框表面用 `AttachmentPanel` 固定矩形承载 `WallFramePanel`（自绘边框 + 照片：MVP 用普通 `Image`/`asImageBitmap`；若 Day6 spike 确认 `StereoImage` 在 AttachmentPanel/Stage 内可用，则立体照片在墙框内也走分眼，否则墙框显示平面照片并在 W2 提供立体观看——此降级写入风险 R4）；成功触觉（level 45/180 Hz/18 ms）+ CC0 轻音；`wall-frames.json` 追加。
4. **多框墙**：重复放置最多 6 框；达到上限时放置入口提示「一面墙最多 6 个相框，可先移除或换墙」；每框支持注视选中（框边高亮）→ 出现环形操作（换片/放大缩小/移除）；调宽滑块或 `[`/`]` 在 0.3–1.2 m 间调整并实时更新；换片从 Controller 当前库选片（Stage 内提供精简选片条或经 W1 选中后「发送到墙」）；移除走 1.5 s 长按或确认（防误删），移除后锚点释放、记录删除。
5. **恢复与失效**：Stage 启动时读 `wall-frames.json`，对每条记录尝试用 `PlaneTrackingManager.loadAllAnchors()` 匹配持久锚点并恢复；锚点有效则重建相框并提示「已恢复 N/M 个相框」；匹配不到/平面被移除/跟踪状态非 RUNNING 的框进入隐藏并在 Stage HUD 列出原因；运行中 `AnchorUpdate.Event.REMOVED` 或漂移失效（沿用 TraceSpace 的失效清除语义）→ 对应框 ≤1 s 隐藏 + 文案；头姿短暂中断 <10 s 进入 RECOVERING（框保留最后位姿、HUD 提示），超时失效。
6. **退出**：系统返回/B 键/Esc 或 Stage 内「返回相册」→ 停止跟踪协程与 `PlaneTrackingManager`（`stop()`）、释放 Stage 资源、回到 W2；墙记录保留；soak 中反复进出 20 次核对无残留循环与句柄泄漏。

### 3.10 S7 多窗协同与返回优先级

- W1 与 W2 是两个独立 Planar 容器，可同时在 Shared Space 可见；W1 选片 → W2 打开/换片；W2「挂墙」打开 Stage 时 W1/W2 保留在原位（Stage 是 Full Space，退出后回到原窗口布局）。
- 返回优先级（`BackHandler` + `OnBackInvokedCallback`，手柄 B/Y 与 Esc 同一处理器）：Stage 内先关 Stage HUD 菜单 → 退出 Stage；W2 获焦时 Esc 先关 W2；W1 内：设置 Subwindow 开 → 先关设置；确认卡/导入报告开 → 先关卡片；相册墙轮播中按返回 → 停止轮播并回网格；根页面再按返回 = 系统关闭应用。
- `Application.onStop`/Activity `onStop` 触发设置与三类 JSON 强制落盘；`onStart` 重新收集 StateFlow 并刷新。

### 3.11 输入等价映射表

| 操作 | 裸手眼手 | 手柄 | 物理键盘 |
| --- | --- | --- | --- |
| 按钮/开关/分段/卡片 | 注视 hover + 捏合 | 射线指向 + 扳机 | Tab 焦点 + Enter/Space |
| 打开照片 / 下一张 / 上一张 | 卡片捏合 / 控制条按钮 | 扳机 / 摇杆左右 | Enter 打开；`→`/`←` 翻页 |
| 轮播播放暂停 | 控制条按钮 | 扳机 | `Space`（查看器聚焦或全局） |
| 强度/FOV/相框尺度滑块 | 捏合拇指拖拽 | 射线拖拽 / 摇杆 | 聚焦后 `←/→`（±0.05 / ±5° / ±0.05 m，Shift 加倍） |
| 交换眼序 / 并排预览 | Subwindow 开关 | 按钮 | `X` 交换；`V` 并排 |
| 全景拖拽视角 | 面板内拖拽 | 射线拖拽/摇杆 | `←/→/↑/↓` |
| 收藏 | 卡片星标捏合 | 扳机 | `F` |
| 打开 W2 / 设置 | W1 按钮 | 按钮 | `S` / `G` |
| 挂到墙上 / Stage 放置 | W2 按钮；Stage 准星命中后捏合 | 扳机；Stage 扳机 | `W`；Stage 内 `Space`/Enter 取点放置 |
| 移除相框 | 选中后确认 | 长按/确认 | `Delete` + 确认卡 |
| 语言切换 | 顶栏「中/EN」 | 按钮 | Tab + Enter |
| 返回/退出 | 系统返回手势 | B/Y | `Esc`（按 3.10 优先级） |

### 3.12 文案与错误状态原则

所有提示为完整中文句子 + 可执行下一步，双语键表覆盖，典型键：`app_name`（PhotoSpace 空间相册）、`import_title`（导入照片）、`library_empty`（还没有照片，点「导入」从文件或 GazeDrop 收件箱加入）、`format_native`（原生立体）、`format_panorama`（全景 360°）、`mode_flat`（原图）、`mode_quick`（快速估深）、`mode_midas`（端侧深度模型）、`mode_map`（灰度深度图）、`stereo_strength`（立体强度）、`eye_swap`（交换左右眼）、`panorama_hint`（拖拽转动视角）、`wall_permission_rationale`（需要场景感知权限以检测墙面并锚定相框）、`wall_placing_hint`（看向墙面，准星变实后捏合放置）、`wall_lost`（墙面跟踪丢失，相框已隐藏，请重新挂框）、`wall_restored`（已恢复 {n} 个相框）、`import_partial`（已导入 {ok} 张，{bad} 张无法读取）、`decode_failed`（无法读取这张照片，请用系统相册导出 JPEG 后重试）、`model_failed`（深度模型暂不可用，已切换快速估深）、`store_corrupt`（相册数据损坏，已从备份恢复/已重置）。不使用弹窗式错误打断主流程；异常用 W1 底部状态条、W2 控制条小字或 Stage HUD 呈现。

---

## 4. 多窗口方案

### 4.1 窗口拓扑与信息架构

本产品是**「Planar 多窗 + 一个 Full Space Stage」的混合形态**：日常浏览/查看全部在 Shared Space 的 W1/W2/Subwindow/Augment 完成（可与真实房间和其他应用并存，满足大赛多窗口底线）；MR 相册墙是用户主动进入的 Stage（实景锚定是 2D 面板无法实现的空间价值，对应 `CONTESTS_AND_AWARDS.md` 第 111 行「WorldAnchor 实景锚定或低时延 VST 混合现实」评分点）。不做 Full Space 纯沉浸相册（避免与面板效率场景冲突、降低 10 天风险）。

**W1 相册库（根窗口，默认 1280×820 dp）** 线框：

```
┌ PhotoSpace 空间相册 ──────── [导入] [网格|墙] [轮播] [中/EN] [设置] ┐
│ 来源                │  搜索照片…………………   共 128 张            │
│ ▸ CC0 样片 (6)      │  ┌────┐ ┌────┐ ┌────┐ ┌────┐             │
│ ▸ 原创习作 (8)      │  │缩略│ │缩略│ │缩略│ │缩略│  卡片角标    │
│ ▸ GazeDrop 收件 (3) │  │320 │ │3D  │ │360 │ │ ★ │             │
│ ▸ 收藏 (12)         │  └────┘ └────┘ └────┘ └────┘             │
│ ▸ 全景 (4)          │  ┌────┐ ┌────┐ ┌────┐ ┌────┐             │
│ ▸ 立体 (5)          │  │    │ │    │ │    │ │    │  LazyGrid    │
│ ▸ 全部 (128)        │  └────┘ └────┘ └────┘ └────┘             │
│                     │  底栏：库 128 张 · 缓存 46 MB · 队列空闲   │
│ Augment 胶囊：大厅样片 · 原生立体 · 轮播 5s                       │
└──────────────────────────────────────────────────────────────────┘
```

**W2 查看窗 `photo_viewer`（1180×860 dp）**：顶部标题栏（文件名 + `第 n/N` + 格式角标 + 关闭）；中央照片区（`StereoSurface` 或 `PanoramaRenderer`，黑/深炭底）；右侧/可呼出 Subwindow 调整；底部控制条（上一张 · 轮播 · 下一张 ｜ 模式分段 ｜ 强度滑块 ｜ 眼序 ｜ 并排 ｜ 全景 ｜ 挂到墙上 ｜ 收藏 ｜ 信息）。

**调整 Subwindow（380 dp，Right）**：观看模式（原图/快速/MiDaS/深度图）、立体强度、视差缩放、交换眼序、并排预览、全景 FOV 与自动慢转、相框默认宽度、语言、无障碍（实底/大字号/减动效/触觉/音效）、关于（版本、Apache-2.0、第三方许可、CC0 素材致谢、仓库地址；无网络故不发起请求）。

**PhotoWallStage**：透视 Mixed 背景 + 开口准星 + 相框（AttachmentPanel）+ 底部精简 HUD（已挂 n/6、当前选中框操作、退出）；HUD 用 Compose 面板或 `StageReticlePanel` 同款 AttachmentPanel，保证眼手可达。

### 4.2 状态共享与窗口生命周期

```
PhotoApplication (Application)
  └─ PhotoSpaceController (app 单例, StateFlow<PhotoSpaceState>; 主线程 Handler tick + 单线程 IO/帧 worker)
       ├─ LibraryStore        (filesDir/photospace/photos.json：PhotoRecord 列表 + 相册/筛选)
       ├─ PhotoPrefsStore     (photo-prefs.json：每文件观看参数)
       ├─ WallFrameStore      (wall-frames.json：WallFrame + 锚点快照)
       ├─ SettingsStore       (SharedPreferences "photospace_settings")
       ├─ ImportQueue         (串行队列：SAF/SEND/GazeDrop → 元数据/缩略图/索引)
       ├─ ThumbnailStore      (LruCache + filesDir/thumbnails LRU)
       ├─ ViewerSession       (查看状态机 + 帧版本取消；持有 MediaInput/Depth/Stereo 管线)
       ├─ CarouselEngine      (纯 Kotlin 时钟状态机)
       ├─ FormatDetector/MpoParser (纯 Kotlin)
       ├─ PanoramaMath        (纯 Kotlin) + PanoramaRenderer (GLES)
       └─ PhotoWallGateway    (vendored tracespace Stage 桥 → PlaneTracking/HMD/Anchor)
W1 PhotoDesk (DefaultWindowContainer)          ── collect / 发 intent
W2 ViewerWindow (WindowContainer id=photo_viewer) ── collect 同一 Controller
Settings Subwindow                              ── 读写 Settings/Prefs
Augment 胶囊                                    ── collect 精简状态
PhotoWallStage (Stage via Gateway)              ── 读写 WallFrameStore + 锚点
```

- W2 容器声明固定 id 但**声明不自动打开**；由 W1/W2 按钮经 `LocalSpatialNavigator` 幂等打开；禁止在 Composable 回调里 `new` 容器；soak 开关 30 次用 `dumpsys window`/`dumpsys activity activities` 核对容器数恒定（与 focusspace/tracespace 同一模式）。
- 语言切换只改 `PhotoI18n.language`，所有 `PhotoStrings` 读取处重组；不调用 `AppCompatDelegate.setApplicationLocales`、不重建 Activity（避免窗口与帧管线重建）。
- 同进程同单例，无跨进程同步；Stage 与 Planar 窗口共享 Controller 与 Store；Stage 运行时帧 worker 与查看器帧 worker 可共用一个串行 `HandlerThread("photo-frames")`（同一时刻只处理一个重活版本），避免 MiDaS 与 DIBR 并发抢内存/算力。
- 与系统窗口管理边界：移动/缩放窗口走系统标题栏与缩放柄；应用只声明尺寸约束与 `resizeType`；应用内自定义手势只有全景拖拽与墙框指针操作（均消费 Compose 面板指针事件）。

---

## 5. 架构

### 5.1 技术栈选型：Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose（选定）

| 维度 | Kotlin Spatial Compose 6.3.4（选定） | Unity 路线 | WebSpatial/React 路线 |
| --- | --- | --- | --- |
| 核心内核复用 | `stereo-viewer` 全部为 Kotlin + Spatial Compose（`StereoImage`/`TextureLayout`、LiteRT、ImageDecoder），复制即编译，JVM/设备测试随仓 | 需把 DIBR/MiDaS 管线重写为 C#/Unity 推理与纹理，`StereoImage` 等价物需用 OpenXR stereo layer 自建，1–2 周窗口不可行 | 深度/DIBR 需重写为 TS/WASM 或 WebGL 着色器；LiteRT 无直接等价；失去已真机验证链路 |
| MR 相框锚定 | tracespace-xr 的 Stage 桥（PlaneTrackingManager/PlaneAnchor/HMDTracking/AttachmentPanel）是同 SDK Kotlin 产品化代码，Apache-2.0 可复用 | Unity Spatial 模式下 MR API 路径不同（SpatialCamera + spatialadapter），TraceSpace 内核不可复用 | WebSpatial `<Reality>`/锚点能力与 Sense Pack 开放面需重新验证；无矩阵产品基线 |
| 多窗与眼手 | `DefaultWindowContainer` + 固定 id `WindowContainer` + `Subwindow` + Augment + PICO design 控件是 focusspace/tracespace/wordspace 已跑通的 6.3.4 DSL | 多窗需 Spatial Adapter 另一套模型 | WebSpatial `initScene` 可多窗，但文件/SAF/Intent/模型资产与云构建链不同 |
| 全景渲染 | 原生 GLES2 球面 + `PanoramaMath` 纯 Kotlin 可测；或 SDK 全景材质 spike | Unity 天空盒/球面成熟但引入引擎包体与构建复杂度 | Three.js 球面最省事，但与立体内核和 MR 墙割裂 |
| 工期与赛事 | RANKING 估 S 级 1–2 周；Day1 即可 assembleDebug（壳 + 内核快照 + 模型就位） | 引擎工程 + 资产管线 + 真机适配远超窗口 | Vibe Lab 云构建不调用 Node，需先构建入库；参赛作品类型口径同 focusspace 待复核项 |
| 许可与分发 | 依赖面与 stereo-viewer/tracespace 基线对齐（AndroidX/Kotlin/LiteRT 宽松 + PICO 专有 SDK 不入库二进制）；Vibe Lab `android_spatial` 云打包有矩阵多仓实证 | Unity 引擎条款与包体、16KB 对齐需额外验证 | npm 依赖链与许可台账面更大 |

结论：**PhotoSpace 主仓为原生 Kotlin Spatial Compose**；不引入游戏引擎、不引入 Media3（MVP 无视频）、不引入 Room/DataStore/Coil（JSON + SharedPreferences + 自研缩略图）、不引入网络库。全景用轻量 GLES2 自研（或 Day1 spike 确认的 SDK 静态全景路径）。

### 5.2 仓库与包结构（新建 `photospace-xr`，以 tracespace-xr/focusspace-xr 壳为基线）

```
photospace-xr/
├── LICENSE                         # Apache-2.0（产品代码与原创素材）
├── THIRD_PARTY_NOTICES.md          # Apache Stage 桥(tracespace)、MIT stereo 内核/kit、
│                                   #   MiDaS MIT、EfficientNet Apache-2.0、LiteRT Apache-2.0、
│                                   #   AndroidX/Kotlin/JUnit、PICO SDK EULA、CC0 素材台账
├── ASSET_CREDITS.md                # 每条 CC0 样片/音效/图标/字体：CATALOG 路径/作者/URL/许可/SHA
├── README.md / PRIVACY.md / vibelab.yaml
├── build.gradle.kts / settings.gradle.kts / gradle/wrapper(8.13) / gradle/libs.versions.toml
├── tools/
│   ├── vibelab_check.py + vibelab_rules.json + test_vibelab_check.py   # 复制自 focusspace/tracespace
│   ├── spatial-lint/                # 从 pico-space-pro-kit-claude 复制（零依赖 Node）
│   ├── prepare_model.py             # 复制自 stereo-viewer（固定 SHA 校验，可复现模型）
│   ├── prepare_samples.py           # CATALOG Poly Haven 1K HDR → 2048×1024 equirect JPG（Python3+NumPy）
│   ├── gen_samples.py               # 固定种子原创普通样片/SBS 样片生成（Python3+Pillow/NumPy）
│   └── check_assets.py              # ASSET_CREDITS ↔ assets/samples 文件/SHA 一致性
├── scripts/ check-ip-gate.sh / zero-leak-audit.sh / verify-licenses.sh
├── store/                           # icon-1024.jpg、poster-2560x1440.jpg、square-poster-1024.jpg、
│                                    # detail-1..5.jpg（真机截图）、demo 视频、make_icon.py/make_poster.py
└── app/
    ├── build.gradle.kts             # spatial BOM 6.3.4 + litert 1.4.2/litert-gpu 1.4.2；
    │                                #   Compose 冲突排除块；noCompress += tflite/jpg?（jpg 可压缩）；
    │                                #   jniLibs.useLegacyPackaging=false；arm64-v8a；minSdk 32
    └── src/main/
        ├── AndroidManifest.xml      # MainPlanarWindow 1280x820；photo_viewer 容器 meta；
        │                            #   VIEW/SEND image/* intent-filter；SPATIAL_DATA uses-permission；
        │                            #   experimental=1；R1001 meta；allowBackup=false；无 INTERNET
        ├── assets/
        │   ├── models/midas_small_256_fp16.tflite   # 33,507,904 B，SHA bec9bce7…（MIT 权重，随仓）
        │   ├── model-licenses/      # MiDaS-MIT.txt、EfficientNet-Apache-2.0.txt、LiteRT-NOTICES.txt、ATTRIBUTION.txt
        │   ├── samples/             # cc0_pano_*.jpg（HDR 转换）、orig_*.png（原创）、orig_sbs_*.jpg
        │   ├── samples/catalog.json  # 样片清单 + 预置格式/偏好 + 来源台账 id
        │   └── audio/               # 3–4 个 Kenney CC0 UI/挂框音 ogg（<300 KB）
        ├── res/ (values/strings.xml 中文默认, values-en/strings.xml 仅 app_name,
        │        drawable/ 自绘矢量相框/图标, mipmap R1001 三层 + drawable-nodpi icon_3d_*/sdf_*)
        └── kotlin/io/github/boulea7/photospace/
            ├── PhotoApplication.kt
            ├── platform/ (LaunchActivity.kt, PhotoAppContainer.kt, FileProvider 如需)
            ├── app/ (PhotoSpaceController.kt, PhotoSpaceState.kt, PhotoActions.kt)
            ├── core/
            │   ├── model/ (PhotoRecord.kt, Album.kt, PhotoPreference.kt, WallFrame.kt,
            │   │        LibraryData.kt, PrefsData.kt, WallData.kt, Settings.kt)
            │   ├── format/ (StereoFormatDetector.kt, MpoParser.kt, FormatModels.kt)
            │   ├── carousel/ (CarouselEngine.kt, Clock.kt)
            │   ├── panorama/ (PanoramaMath.kt)
            │   ├── policy/ (ViewPipelinePolicy.kt  # native vs depth 选择、clamp、默认值)
            │   └── codec/ (LibraryCodec.kt, PrefsCodec.kt, WallCodec.kt, JsonAtomicStore.kt)
            ├── data/ (LibraryStore.kt, PhotoPrefsStore.kt, WallFrameStore.kt, SettingsStore.kt,
            │        PhotoImporter.kt, ImportQueue.kt, ThumbnailStore.kt, SampleCatalogLoader.kt)
            ├── media/               # vendored stereo-viewer 快照（包名搬迁 + VENDOR 头）：
            │   ├── MediaInput.kt (openMedia/FrameSize), StereoConverter.kt, MonocularDepth.kt,
            │   └── StereoSurface.kt
            ├── panorama/ (PanoramaRenderer.kt, PanoramaView.kt, PanoramaController.kt)
            ├── wall/                 # vendored/adapted tracespace Stage 桥（Apache-2.0）：
            │   ├── PhotoWallGateway.kt, PhotoWallRuntime.kt, WallPlaneRoom.kt, WallRaycast.kt,
            │   ├── WallAnchorCodec.kt, WallReticlePanel.kt, WallFramePanel.kt, WallHud.kt,
            │   └── Geometry.kt（复制自 spatial-measure/tracing 几何）
            ├── spatial/ (SpatialHapticFeedback.kt, SpatialAudioCuePlayer.kt)  # 矩阵 MIT helper
            ├── i18n/ (PhotoStrings.kt, PhotoI18n.kt)
            ├── tokens/ (PhotoTokens.kt, PhotoTheme.kt, PhotoIcons.kt)
            └── ui/
                ├── desk/ (PhotoDesk.kt, LibrarySidebar.kt, PhotoGrid.kt, PhotoCard.kt,
                │        WallGalleryView.kt, ImportBar.kt, EmptyState.kt, InfoSheet.kt)
                ├── viewer/ (ViewerWindow.kt, ViewerScreen.kt, ViewerControls.kt, AdjustSubwindow.kt,
                │           ControlBar.kt, AugmentCapsule.kt)
                └── stage/ (PhotoWallStageScreen.kt, WallFrameComposable.kt)
        ├── test/kotlin/...          # JVM 单测（含 vendored StereoConverterTest 快照 + SoakSimulationTest）
        └── androidTest/kotlin/...   # 设备测试（QuietTestRunner：解码/模型/缩略图/Manifest）
```

构建基线与 stereo-viewer `app/build.gradle.kts` 对齐并按矩阵壳调整：AGP 8.13.2、Kotlin 2.1.20 + Compose Compiler 插件、`platform(libs.spatial.bom)` 6.3.4 + core/foundation/ui.platform/ui.foundation/ui.design（Stage 平面/锚点另需 `com.pico.spatial.sense:sense` 与 `com.pico.spatial.tracking:tracking`，坐标以 Day1 `gradle/libs.versions.toml` 与 tracespace-xr 实际 catalog 为准并记录）、`com.google.ai.edge.litert:litert:1.4.2` + `litert-gpu:1.4.2`、core-ktx 1.13.0、appcompat 1.6.1、annotation 1.7.0、junit 4.13.2、androidx.test runner 1.7.0；`configurations.all` 排除上游 `androidx.compose.ui:{ui,ui-graphics,ui-text}` 与 `androidx.compose.foundation:foundation`；`androidResources.noCompress += listOf("tflite")`（模型不压缩；样片 JPG 保持压缩）；仓库含 `https://artifact.bytedance.com/repository/Volcengine` 与 google/mavenCentral/gradlePluginPortal，无 `mavenLocal()`。
### 5.3 分层、线程与渲染

- 依赖方向 `platform → ui → app(controller) → core/domain → data/media/wall(adapter)`；`core`（format/carousel/panorama math/policy/codec model）为纯 Kotlin（不 import Android），时钟与文件路径注入，JVM 可测；`media` 与 `wall` 是可替换适配器（帧管线接口、锚点网关接口），测试用 fake 实现。
- 线程：应用级单主线程 `Handler(Looper.getMainLooper())` 驱动 UI 状态与轮播 tick；一个串行 `HandlerThread("photo-frames")` 承载解码、格式解析、MiDaS 推理、DIBR、全景纹理准备（沿用 ViewerController 的 worker 模式与 `sourceVersion/frameVersion` 双版本取消）；文件 IO/JSON/缩略图写盘走单线程 `Executor`；禁止主线程文件 IO 与位图解码。
- 渲染三条路径：① W1/W2 普通 Compose（网格、卡片、控制条、墙视图 Canvas）；② W2 立体用 `StereoSurface` → `StereoImage(ImageBitmap, TextureLayout.SideBySide)`（系统合成左右半幅）；③ 全景用 GLES2 球面（独立 GL 线程/`GLSurfaceView` 渲染器，纹理在 worker 解码后上传）；④ Stage 相框用 Spatial `AttachmentPanel` + Compose 内容（照片位图经 `asImageBitmap`），平面/锚点由 Sense Pack 驱动系统统一渲染。
- 位图纪律（直接针对竞品「全量渲染多图黑影/卡顿」）：网格只持 320 px 缩略图；查看帧照片长边 ≤1024（立体合成图 2048×1024）；全景纹理 ≤2048；已发布给 SDK/Compose 的位图在其仍被引用时不 recycle（ViewerController 注释已确立），过期未发布帧立即 recycle；`LruCache` 按字节容量（如 64 MB）而非条数；页面退出/窗口关闭释放查看帧与 GL 资源。
- 模型生命周期：`MonocularDepth` 在帧 worker 线程创建/调用/释放（沿用 stereo-viewer）；应用级单例懒加载、首次 MiDaS 选择时加载（不拖冷启动）；GPU 委托初始化失败回退 XNNPACK CPU 再回退内置算子；soak 中反复切换模式验证推理器不泄漏。

### 5.4 Spatial Compose / SDK 组件映射表

| 能力 | 组件 / API（6.3.4） | 用在 | 已验证来源 |
| --- | --- | --- | --- |
| 根平面窗 | Manifest meta `pico.spatial.windowcontainer.id/style=1/defaultsize` + `DefaultWindowContainer`/`Launch(::mainApp)` | W1 | stereo-viewer `AndroidManifest.xml`、SPATIAL_DEV_ROUTES §2 |
| 第二平面窗 | `WindowContainer(id="photo_viewer", size=WindowContainerSize(...), resizeType=Automatic)` + `LocalSpatialNavigator.openWindowContainer` | W2 | focusspace-SPEC §4.2、spatial-compose-kotlin `Main.kt` |
| 右侧设置 | `Subwindow(SubwindowPlacement.Right, 380.dp)` | 调整面板 | focusspace-SPEC §3.1 |
| 状态胶囊 | `window.Augment`（Bottom 锚点） | Augment | focusspace-SPEC §4.1 |
| 立体分眼 | `com.pico.spatial.ui.design.stereoImage.StereoImage(ImageBitmap, TextureLayout.SideBySide)` | W2/Stage 降级 | `examples/stereo-viewer/.../StereoSurface.kt`、PICO API 文档（README 引用） |
| 设计控件 | `com.pico.spatial.ui.design` Button/Slider/Switch/分段；`spatialHoverEffect()`；`PicoTheme` | 全部 UI | focusspace/tracespace 产品仓 |
| MR 平面/锚点 | `com.pico.spatial.sense.plane.PlaneTrackingManager`（start/stop/state/subscribeAnchorUpdate/loadAllAnchors）、`PlaneAnchor`、`AnchorUpdate` | Stage 墙 | tracing-table `TraceTracking.kt`、tracespace-xr `spatial/stage/StagePlaneRoom.kt` |
| 头部射线 | `com.pico.spatial.tracking.hmd.HMDTrackingProvider` + `DataProvider.DataListener<HMDTrackingData>` | Stage 准星 | 同上 |
| 固定矩形面板 | `AttachmentPanel`（透明固定矩形承载 Compose） | Stage 相框 | tracing-table `ReferenceImage.kt`/TraceSpace `StagePaperPanel.kt` |
| 端侧深度 | LiteRT 1.4.2 `Interpreter`（GPU delegate → XNNPACK → CPU），模型 assets + SHA 校验 | 2D→3D | `MonocularDepth.kt`、MODEL.md |
| 实验 API 开关 | Manifest `<meta-data android:name="pico.spatial.use_experimental_api" android:value="1"/>` | 全应用 | SPATIAL_DEV_ROUTES §2 注意事项；stereo-viewer Manifest |
| 图标 | PXRC-R1001 三层 1024 PNG + SDF 掩码 + `icon.3d.list`/`icon.sdf.list` | 启动器 | stereo-viewer `res/drawable-nodpi/icon_3d_*`、`values/drawables_3d.xml` |
| 触觉 | 矩阵自有 `SpatialHapticFeedback`（`LocalHandControllerHaptic` 短脉冲，try/catch 静默） | 挂框/导入/确认 | tracespace-xr/focusspace-xr `spatial/`（MIT/Apache 矩阵 helper） |

### 5.5 状态机

**查看会话 `ViewerSession`**（Controller 内，帧版本号驱动）：

```
        open(photoId)                decode meta
 IDLE ───────────────▶ LOADING ───────────────▶ READY(缩略/原图首帧)
                          │ 失败                    │ selectMode/强度/眼序/翻页
                          ▼                         ▼
                        ERROR ◀──── 解码/推理异常   CONVERTING(worker, version++)
                          │ 重试/换片                  │ 最新版本结果回主线程
                          └──────────▶ LOADING        ▼
                                                  PRESENTING(frame 发布)
                          翻页/关闭 ◀──────────────────┘
   不变量：同一时刻至多一个在途帧版本；过期结果不发布、不 recycle 已发布帧；
          native 模式不经过 DIBR；flat 模式 strength=0。
```

**导入队列 `ImportQueue`**：`QUEUED → META_DECODING → THUMBNAIL → INDEXED`；任一阶段失败 → `FAILED(reason)` 但队列继续；`sourceVersion` 保证「清空/重新导入」后旧任务结果丢弃；应用重启后未完成队列不自动重跑（索引以已落库记录为准，用户可重新导入）。

**墙放置 `WallPlacement`**：

```
 BROWSING(W1/W2) ──挂墙──▶ STAGE_OPENING ──授权结果──▶ SCANNING(平面检测中)
                              │ 拒绝/失败                  │ 命中平面+头姿新鲜
                              ▼                            ▼
                          PANEL_FALLBACK(回 W2)      AIMING(准星+预览框)
                                                         │ 捏合/扳机/空格
                                                         ▼
                                              PLACING(写 WallFrame+锚点)
                                                         │ 成功
                                                         ▼
                                              ANCHORED(相框可见)
                    锚点 REMOVED/漂移/头姿超时 ──▶ RECOVERING(<10s 宽限)
                                                         │ 恢复
                                                         ▼ ANCHORED
                                                         │ 失效确认
                                                         ▼
                                              HIDDEN_INVALID(隐藏+原因文案)
                    移除/退出 Stage ──▶ 释放跟踪/资源 ──▶ BROWSING
   不变量：WallFrame 数 ≤ 6；每条记录有 photoId 与变换快照；Stage 停止后无跟踪循环。
```

### 5.6 与矩阵其他产品的边界

- 与 **stereo-viewer 示例**（kit 仓 MIT）：vendoring 冻结快照（代码 + 模型许可 + prepare 脚本），文件头 `PHOTOSPACE-VENDOR: from pico-space-pro-kit/examples/stereo-viewer @ <commit-sha> (MIT, Copyright (c) 2026 Boulea7); package relocated; no logic changes`；复制其 JVM 测试随仓跑绿；Day1 记录来源 commit；赛后若内核修复按 diff 人工合并。**不直接改 Codex 主工作树的示例**（BOARD 分工，与 TraceSpace 同纪律）。
- 与 **TraceSpace `tracespace-xr`**（Apache-2.0 产品仓）：复用 Stage 桥接层与触觉/音效 helper（复制 + 保留 Apache LICENSE/NOTICE 与来源 commit）；两个产品独立仓、独立包名、独立提交；PhotoSpace 不依赖 TraceSpace 运行时；未来可做「把当前照片送到 TraceSpace 作临摹参考」的可选 Intent 深链（v1.1）。
- 与 **GazeDrop `gazedrop-xr`**（MIT 独立 App）：稳定边界只有 `Downloads/GazeDrop` 落盘约定与 `VIEW/SEND` Intent；不依赖其 daemon/端口/配对协议；GazeDrop 的 SHA-256 校验是其传输层职责，PhotoSpace 不重复。
- 与 **SpatialFiles `spatialfiles-xr`**：文件枢纽边界——SpatialFiles 可把图片经 `ACTION_VIEW` + `content://` 交给 PhotoSpace；PhotoSpace 不做文件管理/NAS（v1.1 的 SMB 相册在本仓自研轻量客户端或与 SpatialFiles 约定交接，不共享 Gradle 模块）。
- 与 **OpenStereoPlayer**：v1.0 不共享代码；v1.1/v0.2 阶段共用 MiDaS/ZipDepth 深度管线经验与模型台账（RANKING §3.10/§5.1），保持各自仓与许可边界。
- 与 **FocusSpace/WordSpace**：共用 Spatial Compose 壳模式、i18n/Tokens/无障碍规范与工具脚本（复制工具，不共享模块）；无运行时依赖。

---

## 6. 依赖与许可证表（含 CC0 素材清单）

原则：MVP 运行时依赖面与已真机验证的 stereo-viewer/tracespace 基线对齐，不新增重型库；所有第三方代码为宽松许可或平台专有 SDK（不随仓分发二进制）；**打包进 APK 与提交公开仓的第三方素材只取 `/Users/ln/Developer/Personal/pico-asset-library/CATALOG.md` 登记的 CC0-1.0 资产与本仓原创产物**；CC-BY/MIT/ISC/Apache/OFL 的图标字体仅在保留许可声明时使用（第 6.3 节）。下表核实来源为本规格写作时（2026-12-04）读取的本机文件与已核验台账；Maven 坐标许可口径与 focusspace-SPEC §6 同日核验一致。

### 6.1 代码依赖

| 依赖 / 资产 | 锁定版本 | 用途 | 许可证 | 核实来源（2026-12-04） |
| --- | --- | --- | --- | --- |
| `com.pico.spatial:bom` 及 core/foundation/ui.platform/ui.foundation/ui.design、sense、tracking | BOM **6.3.4** | Spatial Compose 容器/控件/`StereoImage`、平面锚点、HMD 射线 | **PICO 开发者平台协议专有（Spatial SDK EULA），非 OSI 开源**；Gradle 从 `https://artifact.bytedance.com/repository/Volcengine` 拉 AAR，本仓不提交/不再分发 SDK 二进制；README 写明需 PICO 开发者账号并接受协议 | `docs/SPATIAL_DEV_ROUTES.md` §2（6.3.4 模块与仓库）；`examples/stereo-viewer/app/build.gradle.kts`（本次读取的依赖坐标与排除块）；PICO 协议页 `https://developer-cn.picoxr.com/agreement/`（focusspace-SPEC §6 当日 curl 可访问记录） |
| `org.jetbrains.kotlin:kotlin-stdlib` + Kotlin/Compose 插件 | **2.1.20** | 语言与 Compose Compiler | Apache-2.0 | focusspace-SPEC §6 记录 Maven Central POM 与 GitHub LICENSE 当日核验；`docs/SPATIAL_DEV_ROUTES.md` §2 模板版本 |
| `androidx.core:core-ktx` / `appcompat` / `annotation` | **1.13.0 / 1.6.1 / 1.7.0** | Kotlin 扩展、兼容、注解 | Apache-2.0 | Google Maven POM（focusspace-SPEC §6 核验记录）；stereo-viewer `app/build.gradle.kts` 同坐标 |
| `com.google.ai.edge.litert:litert` / `litert-gpu` | **1.4.2** | 端侧 MiDaS 推理（GPU 委托 + CPU 回退） | Apache-2.0（LiteRT/TensorFlow 系） | `examples/stereo-viewer/MODEL.md`（「Android 使用 LiteRT 1.4.2」）与 `app/build.gradle.kts`（本次读取坐标）；`assets/model-licenses/LiteRT-NOTICES.txt` 随示例 |
| MiDaS Small 256 FP16 权重 `midas_small_256_fp16.tflite` | 修订 `60029dd423757afaed8f7a38fb4042b105ca1f6e`；33,507,904 字节；SHA-256 `bec9bce7…890ca` | 单目相对逆深度 | **MIT**（MiDaS 原始权重）；主干 EfficientNet-Lite3 为 **Apache-2.0** | `examples/stereo-viewer/MODEL.md` 与 `scripts/prepare_model.py`（本次读取 URL/SIZE/SHA）；许可文本 `examples/stereo-viewer/app/src/main/assets/model-licenses/{MiDaS-MIT.txt,EfficientNet-Apache-2.0.txt,ATTRIBUTION.txt}`；本机已校验权重副本在 `/Users/ln/Developer/Personal/pico-space-pro-kit/examples/stereo-viewer/app/build/generated/depth-assets/` |
| vendored 立体内核 4 文件 + 其 JVM 测试 | 复制自 `examples/stereo-viewer`（Day1 记录 commit SHA） | 解码/DIBR/深度/分眼 | **MIT, Copyright (c) 2026 Boulea7**（kit 仓 LICENSE） | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/LICENSE`（focusspace/tracespace SPEC 均记录首行 MIT）；源文件本次逐个读取 |
| vendored Stage 桥接层（`TraceStageGateway/Runtime/StagePlaneRoom/StageRaycast/StageAnchorMesh/StageReticlePanel/...`）+ `Geometry.kt` | 复制自 `/Users/ln/Developer/Personal/tracespace-xr`（Day1 记录 commit） | MR 平面检测/锚点/准星/舞台生命周期 | **Apache-2.0**（tracespace-xr `LICENSE` 本次读取为 Apache 2.0 全文，文件头含产品名与 Copyright (c) 2026 Boulea7）；复制保留 LICENSE/NOTICE 与来源声明 | `/Users/ln/Developer/Personal/tracespace-xr/LICENSE`（本次 grep 确认 Apache License 2.0）；源码树 `app/src/main/kotlin/io/github/boulea7/tracespace/spatial/stage/`（本次列目录） |
| `SpatialHapticFeedback.kt` / `SpatialAudioCuePlayer.kt` | 复制自 tracespace-xr/focusspace-xr `spatial/` | 短触觉脉冲、UI 提示音 | Apache-2.0 / MIT（矩阵自有 helper，随来源仓许可；复制时保留声明） | 两产品仓源码存在（本次列目录确认） |
| `junit:junit` | **4.13.2**（仅测试，不进 APK） | JVM 单测 | EPL-1.0（测试依赖不影响分发） | focusspace-SPEC §6 经 `gh api repos/junit-team/junit4/license` 核验 |
| Android 平台 API：`ImageDecoder`、`Bitmap`/`Canvas`/GLES20、`MediaMetadataRetriever`、`SharedPreferences`、`Handler`、SAF `DocumentsContract`、`org.json` | API 35（min 32） | 解码/绘制/全景 GL/存储/选择器 | Android SDK 许可；AOSP 平台代码 Apache-2.0 | 系统提供，不随仓分发 |
| `tools/spatial-lint`（Node 零依赖）、`tools/vibelab_check.py`（+39 unittest） | 复制自 kit / focusspace-xr | 静态门禁与 Vibe Lab 校验 | 随来源仓 MIT / 团队自有工具（不进 APK、云构建不调用） | 路径见 focusspace-SPEC §6 与本次目录核对 |

**明确不引入（MVP）**：Coil/Glide（自研缩略图）、Media3/ExoPlayer（无视频）、Room/KSP/DataStore（JSON+SP 足够）、OkHttp/Retrofit（无网络）、smbj/网络库（v1.1）、任何 GPL/LGPL/AGPL/CC-NC 代码或权重；不使用 `DepthAnything-V2` Base/Large/Giant 的 CC-BY-NC 权重（RANKING §5.1 红线；端侧深度默认仅 MiDaS MIT，v1.1 评估 ZipDepth MIT / DA-Small Apache-2.0）。

### 6.2 打包素材（全部来自 pico-asset-library CATALOG，CC0-1.0 或本仓原创）

> 选品原则：MVP 零署名负担，只选 CATALOG 中许可归一为 **CC0-1.0** 的文件；CC-BY 组（如 audio 的 4 个署名组、khronos 8 模型）MVP 不选用。每条在 `ASSET_CREDITS.md` 登记库内相对路径、原始来源 URL、作者、许可、复制日期、SHA-256 与是否修改。

| 用途 | 选定资产（CATALOG 路径） | 许可 | 处理与在 PhotoSpace 中的角色 |
| --- | --- | --- | --- |
| 内置全景样片（4–6 张 equirect JPG） | `polyhaven/hdri/photo_studio_loft_hall/`（明亮摄影棚大厅，作者台账见 CATALOG）、`polyhaven/hdri/sculpture_exhibition/`（雕塑展厅，作者台账见 CATALOG）、`polyhaven/hdri/lythwood_lounge/`（温暖客厅）、`polyhaven/hdri/shanghai_bund/`（外滩夜景）、`polyhaven/hdri/cedar_bridge_sunset_1/`（日落桥）、`polyhaven/hdri/moonless_golf/`（星空）；取 **1K** `.hdr`（CATALOG §11.1/§2.1/§5，每套含 2K+1K） | **CC0-1.0**（Poly Haven 全站 CC0，`https://polyhaven.com/license`，free-3d-assets.md 结论 1/来源表） | `tools/prepare_samples.py`（Python3 + NumPy）解码 RGBE + 固定曝光/伽马色调映射 → 2048×1024 equirect JPG（质量 88）入 `app/src/main/assets/samples/cc0_pano_*.jpg`；脚本与产物入库、可复现；源 HDR 不进 APK；`catalog.json` 预置 `format=equirect` |
| 内置普通样片与 SBS 样片（6–8 + 1 张） | 本仓 `tools/gen_samples.py` 固定随机种子原创生成（层次构图：前景/中景/背景色块与渐变，便于演示深度与 DIBR；另生成一张左右视差 SBS 对 `orig_sbs_*.jpg`） | **本项目原创，随产品 Apache-2.0**（生成脚本仅用 Python 标准库/Pillow/NumPy） | 入 `assets/samples/orig_*.png|jpg`；不使用任何第三方照片；生成脚本可一键再生成并比对 |
| UI/挂框音效（3–4 条） | `kenney/interface-sounds/`（Kenney Interface Sounds，100 OGG 全 CC0，CATALOG §8.1）选 `click`/`confirm`/`back` 类短音；或 `audio/opengameart/cyberpunk-ui/ui-notification-pack/ui_ogg/`（robin-lamb 钟声/点击 12 OGG，CC0，CATALOG §11.9）选 1–2 条 | **CC0-1.0** | 转码/截取为 < 100 KB ogg 入 `assets/audio/`，`noCompress` 不需要（ogg 已压缩，按 focusspace 经验加 `noCompress += ogg`）；用于按钮确认与挂框成功，默认音量低、可关 |
| 图标（少量线性图标，如需要） | 优先 PICO 6.3.4 内置 `PicoIcons` + 自绘 VectorDrawable（相框/全景球/双眼/星/导入）；若引入线性集，取 `cyber-fan/iconify/lucide/` 精选 46 SVG（Lucide，**ISC**，目录含 LICENSE，CATALOG §6.2）或 `fonts-icons/icons/lucide/` 全套（ISC 1.86.0） | ISC（再分发保留 LICENSE 与版权声明） | 导出 VectorDrawable/PNG 入 `res/drawable`；`THIRD_PARTY_NOTICES.md` 附 ISC 文本；MVP 也可完全不引入第三方图标（自绘 + PicoIcons） |
| 商店海报字体 | `fonts-icons/fonts/noto-sans-sc/NotoSansSC[wght].ttf`（中文，SIL OFL 1.1，SHA 与 google/fonts 一致，CATALOG §7）；海报标题可选 `fonts-icons/fonts/noto-serif-sc/NotoSerifSC[wght].ttf`（画廊质感，OFL） | **SIL OFL-1.1**（随附 OFL.txt；可嵌入/子集化；不得单独售字体；不改用保留名） | 仅 `tools/make_poster.py`/`make_icon.py` 海报与图标导出使用（不进 APK 运行时）；海报产物为原创设计 |
| R1001 启动图标 | 原创品牌标记（相框 + 双眼/视差符号，SVG 源 `store/brand/photospace-symbol.svg`，由 `tools/make_icon.py` 导出三层 1024 PNG + SDF 掩码，管线复用 tracespace/focusspace `make_icon.py` 与 stereo-viewer `art/render_icons.py` 的三层方法） | 原创 Apache-2.0 | `res/drawable-nodpi/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`、`mipmap-xxxhdpi/ic_spatial_launcher.png`、`values/drawables_3d.xml` |
| v1.1 预留 3D 相框/材质（MVP 不打包） | `polyhaven/models/fancy_picture_frame_01/`（741 KB 包）、`hanging_picture_frame_01/`、`standing_picture_frame_01/`、`polyhaven/textures/dark_wood/`（作者与许可台账见 CATALOG §11.5）；画廊环境 `polyhaven/hdri/{sculpture_exhibition,photo_studio_loft_hall}.hdr`；环境音 `audio/freesound/museum-gallery/563379_visionear_museum-gallery-ambience-*.ogg`（CC0） | 全部 **CC0-1.0**（CATALOG §11.5/§11.1/§11.8） | v1.1 经 glTF-Transform 打包 GLB/转 KTX2 后入仓或构建期拉取；MVP 相框边框用 Compose 自绘，不依赖这些模型 |

**明确不选用**：`cyber-fan/photos/pexels/`（19 张，Pexels License）与 `cyber-fan/photos/unsplash/`（11 张，Unsplash License）——平台许可虽可商用但禁止把未修改照片原样作为素材再分发/搬运，且本任务素材口径限定 CC0；`audio/` 中 43 个 CC-BY-4.0 文件（CATALOG 登记的 4 个署名组，逐组署名文本在 CATALOG/LICENSE_NOTES）MVP 不选；Khronos 8 个 CC-BY 模型不选；Sonniss/Quaternius QAL/Unity/Mixamo 等自定义许可素材不进公开仓（CATALOG §12、free-3d-assets.md 第一节）。

### 6.3 许可核验动作（Day1 与 Day10 各一次，结果入 README/soak 报告）

1. `./gradlew :app:dependencies --configuration debugRuntimeClasspath > build/deps.txt`，`scripts/verify-licenses.sh` 扫描坐标与 POM 许可，确认无 copyleft/NC；
2. 所有 vendored 文件保留 MIT/Apache 头与 `PHOTOSPACE-VENDOR` 来源 commit；`THIRD_PARTY_NOTICES.md` 附 Apache-2.0/MIT/ISC/OFL 全文或获取路径与 PICO SDK EULA 说明；
3. `tools/check_assets.py` 核对 `ASSET_CREDITS.md` 每条与 `assets/`、`store/` 实际文件一一对应（路径、字节、SHA-256、许可）；`prepare_samples.py`/`gen_samples.py` 重跑产物与入库样片一致（或记录色调映射参数版本）；
4. `scripts/check-ip-gate.sh` 扫描 `app/`、`store/`、仓根物料与 `vibelab.yaml` 无对标产品名/第三方 IP 词（本 SPEC 与 `docs/` 调研文档白名单）；
5. `.gitignore` 含 `*.aar`、`build/`、`.gradle/`、`local.properties`、keystore；PICO SDK 二进制、模型以外的大文件不误提交（模型 33.5 MB 为许可允许再分发的 MIT 权重，随仓）。

---

## 7. 数据与隐私（离线优先）

### 7.1 本地数据模型与持久化

不引入 Room/DataStore/序列化插件：设置走 `SharedPreferences("photospace_settings")`；业务数据走 `filesDir/photospace/` 下三个 JSON（org.json + 原子写，模式与 focusspace/tracespace 相同）；缩略图与私有副本在 `filesDir/photospace/thumbnails/`、`filesDir/photospace/library/`。

`photos.json`（`schemaVersion=1`）结构：

```json
{
  "schemaVersion": 1,
  "updatedAtEpochMs": 1796349600000,
  "photos": [
    {
      "id": "ps-7f3a9c21",
      "uri": "content://com.android.providers.media.documents/document/image%3A10234",
      "uriKind": "saf",
      "displayName": "IMG_20261204_153012.jpg",
      "sizeBytes": 4821330,
      "mimeType": "image/jpeg",
      "width": 4032, "height": 3024,
      "orientationDeg": 0,
      "format": "plain",
      "formatConfidence": "heuristic",
      "source": "saf",
      "albumId": "all",
      "favorite": false,
      "thumbPath": "thumbnails/ps-7f3a9c21_320.jpg",
      "importedAtEpochMs": 1796349000000,
      "lastViewedAtEpochMs": 1796349600000,
      "contentSha256": null
    },
    {
      "id": "ps-cc0-pano-studio",
      "uri": "asset://samples/cc0_pano_photo_studio_loft_hall.jpg",
      "uriKind": "asset",
      "displayName": "摄影棚大厅（CC0）.jpg",
      "width": 2048, "height": 1024,
      "format": "equirect",
      "source": "bundled_cc0",
      "albumId": "cc0_pano",
      "favorite": false,
      "thumbPath": "assets://samples/cc0_pano_photo_studio_loft_hall.jpg"
    }
  ],
  "albums": [
    {"id": "cc0_samples", "nameKey": "album_cc0", "builtin": true},
    {"id": "cc0_pano", "nameKey": "album_pano", "builtin": true},
    {"id": "orig_samples", "nameKey": "album_orig", "builtin": true},
    {"id": "gazedrop_inbox", "nameKey": "album_gazedrop", "builtin": true},
    {"id": "favorites", "nameKey": "album_favorites", "builtin": true}
  ]
}
```

`photo-prefs.json`（按 photoId）：

```json
{
  "schemaVersion": 1,
  "prefs": {
    "ps-abc123": {
      "stereoMode": "depth_midas",
      "strength": 0.45,
      "parallaxScale": 1.0,
      "swapped": false,
      "depthMode": "model",
      "panoramaYawDeg": 0.0, "panoramaPitchDeg": 0.0, "panoramaFovDeg": 90.0,
      "frameWidthM": 0.6
    }
  }
}
```

`wall-frames.json`：

```json
{
  "schemaVersion": 1,
  "walls": [
    {
      "wallId": "wall-default",
      "frames": [
        {
          "id": "wf-0001",
          "photoId": "ps-cc0-pano-studio",
          "anchorId": "pico-anchor-uuid-or-local-id",
          "anchorSnapshot": {"planeId": "plane-7", "center": [0.0, 1.42, -1.8],
                             "right": [1,0,0], "up": [0,1,0], "normal": [0,0,1]},
          "widthM": 0.6, "heightM": 0.3,
          "placedAtEpochMs": 1796349600000
        }
      ]
    }
  ]
}
```

- `format` 取值 `plain`/`sbs`/`jps`/`mpo`/`equirect`/`unknown`；`formatConfidence` 为 `detected`（文件结构/MPF）或 `heuristic`（尺寸/文件名）；用户手动覆盖写 `formatOverride`。
- `uriKind` 取值 `saf`（持久授权 URI）/`share_copy`（已复制 `library/`）/`gazedrop`（Downloads/GazeDrop 的 SAF/MediaStore URI）/`asset`（随包样片）。SAF 大文件不计算全量 SHA（避免导入卡顿），以 `sizeBytes + lastModified` 做稳定键；复制件与样片可记 SHA-256。
- 写入纪律：`*.tmp`（flush + `fd.sync()`）→ 旧主文件复制为 `.bak` → rename；读取主 → `.bak` → 主备皆坏改名 `*.corrupt-<epochMs>` 隔离并空库启动；偏好合并写盘 300 ms 节流，`onStop` 强制落盘。
- 缩略图磁盘缓存 LRU 上限 200 MB（可在设置查看占用、一键清理缓存，不影响库索引与原文件）；`library/` 私有副本只增不减，「移除记录」时删除对应私有副本与缩略图。

设置键（SharedPreferences，均有默认）：`locale`（`zh-CN` 默认/`en-US`）、`reduceTransparency`(false)、`textScale`(1.0/1.15/1.3)、`reduceMotion`(false)、`hapticsEnabled`(true)、`uiSoundEnabled`(true)、`uiSoundVolume`(0.3)、`carouselIntervalSec`(5，可选 3/5/10)、`carouselAuto`(true)、`defaultStereoMode`(`flat` 默认/`quick`/`midas`)、`panoramaAutoRotate`(false)、`panoramaFovDeg`(90)、`wallDefaultWidthM`(0.6，0.3–1.2)、`thumbCacheLimitMb`(200)。

### 7.2 离线与网络边界

Manifest 主源集**不声明 `INTERNET`**（Scene Inspector 的 `adb reverse` JVMTI 调试需要 INTERNET，仅在 `app/src/debug/AndroidManifest.xml` 声明且不进 release；SPATIAL_DEV_ROUTES §2 注明 Debug 包需 INTERNET）；应用在技术上无法发起网络连接。CI grep 门禁确认 main 源码无 `HttpURLConnection|OkHttpClient|Retrofit|Coil|Firebase|Bugly|Sentry|Analytics`（注释/文档除外；LiteRT 与 PICO SDK 不发起业务网络）。无账号、无登录、无云同步、无排行榜、无崩溃/分析 SDK、无广告、无远程字体/图片/音频；模型与样片全部随 APK。飞行模式下完成「浏览样片 → 立体转换 → 全景 → 导入本地图 → 挂墙（平面感知不依赖网络）→ 设置」全流程为验收项。`android:allowBackup="false"`，数据不进系统云备份，卸载即清除。

### 7.3 权限与设备能力清单

| Manifest 声明 / 能力 | 类别 | 用途 | 明确不申请 / 不使用 |
| --- | --- | --- | --- |
| `com.picovr.permission.SPATIAL_DATA`（uses-permission，运行时请求） | 场景感知 | Stage 内 `PlaneTrackingManager` 平面检测与锚点（Sense Pack，`@RequiredFullSpace`） | 拒绝后 MR 挂墙不可用但 W1/W2/全景/立体完整；不申请 `HAND_TRACKING`、`EYE_TRACKING`、`RECORD_AUDIO`、`CAMERA`、存储全量、`POST_NOTIFICATIONS` |
| `<uses-feature android:name="android.hardware.vr.headtracking" android:required="false"/>` | 硬件特性 | 声明 VR 运行；HMD 射线用于 Stage 瞄准 | 面板业务不读取头姿；普通 Android 设备可安装用于构建/部分测试 |
| meta `pico.spatial.use_experimental_api=1` | SDK 开关 | 6.3.4 空间 UI/多窗/Stage DSL 必需（缺失运行时异常退出，SPATIAL_DEV_ROUTES §2） | 不是权限、不涉及采集 |
| meta `icon.3d.list` / `icon.sdf.list` | 图标资源 | R1001 三层 1024 图标与 SDF 掩码 | — |
| SAF `ACTION_OPEN_DOCUMENT` / 持久 URI 授权 | 系统选择器 | 用户逐次授权图片访问，无需存储权限 | 不申请 `READ_EXTERNAL_STORAGE`/`MANAGE_EXTERNAL_STORAGE`；不做全盘扫描 |
| `ACTION_VIEW`/`ACTION_SEND` image/* | Intent 入口 | 从系统相册/文件/GazeDrop 分享打开 | 不监听全局文件变化 |
| 注视 hover + 裸手捏合 | 系统输入链 | PICO OS 派发眼动命中/捏合/手柄事件给面板 | App 不读眼动/关节数据；全景拖拽与墙框手势只消费 Compose 指针事件 |
| 触觉 / UI 音 | SDK 能力 / 本地资产 | `SpatialHapticFeedback` 短脉冲；Kenney CC0 ogg 经 `SoundPool`/`MediaPlayer` | 不走 Android `Vibrator`（无需 VIBRATE 权限）；不录音 |
| LiteRT + MiDaS | 端侧推理 | 照片深度估计；模型随 APK、运行时无网 | 不上传照片；不使用 CC-BY-NC 权重 |

`PRIVACY.md` 用简体中文、可正常打开，结构对齐矩阵既有 PRIVACY：核心承诺（无网络/无账号/无收集/照片仅本地与 SAF 授权/开源可审计）、数据与用途（库索引、偏好、墙框、缩略图缓存）、权限逐项说明（SPATIAL_DATA 仅用于 MR 墙且可拒绝）、第三方共享（无；PICO Spatial SDK/LiteRT/AndroidX 为平台与基础库，不通过它们发送用户数据）、查询与删除（应用内「清理缩略图缓存」「移除记录」+ 卸载）、联系方式 `{{联系邮箱}}`、隐私政策网址 `{{隐私政策网址}}`、发行主体 `{{发行主体}}`、生效日期与版本。商店隐私问卷与 `PRIVACY.md` 口径必须一致；占位符在 12-17 物料冻结前由用户替换。

---

## 8. 性能预算（90 Hz / 热 / 内存 / 包体 / 启动）

设备依据：PICO Space Pro（B3110，SM8850P 8 核 Oryon，16 GB LPDDR5X；双 4K Micro-OLED 90 Hz；Shared Space 活跃多窗实测 `MemTotal 15,770,192 kB`、`MemAvailable ~4.25 GB`、zRAM 20 GB），数字取自 `docs/SM8850P_OFFLINE_BENCHMARKS.md`（focusspace-SPEC §8 同口径引用）。PhotoSpace 含端侧模型与图像管线，预算比纯面板应用紧，但重活全部在 worker 且有版本取消。

| 维度 | 预算 / 目标 | 测量方法与门禁 |
| --- | --- | --- |
| 显示帧率 | 90 Hz 下 W1 网格滚动、W2 静态查看 App 帧 ≥ 80 fps；滑块拖动/翻页段 `gfxinfo` 90 百分位帧 ≤ 11.1 ms、Janky < 5%；全景 GLES 拖拽 ≥ 72 fps；soak 无 ANR | `adb shell dumpsys gfxinfo io.github.boulea7.photospace reset` 分段取 Total/Janky/90/95/99；`spacepro xr soak-test --package io.github.boulea7.photospace --duration 1800 --interval 30 --json` |
| 帧管线时延 | 照片解码+缩略 ≤ 300 ms（1024 长边）；快速 DIBR 单帧 ≤ 120 ms；MiDaS 256 推理单次用时以设备测试报告为准（目标 ≤ 800 ms/张，首次模型加载 ≤ 3 s）；强度拖动到新帧发布 ≤ 250 ms（worker 串行 + 版本取消） | `DeviceMediaTest` 报告后端（GPU/XNNPACK/CPU）与推理毫秒；Controller 日志 `fps` EMA（stereo-viewer 已有交付帧率统计）；Perfetto 抽查 |
| 内存 | APK ≤ 100 MB（MiDaS tflite 33.5 MB + LiteRT native + 样片 JPG < 8 MB + 图标）；运行 PSS 稳态 ≤ 700 MB（目标）、红线 1 GB；soak 第 5 分钟后稳态，末 10 分钟均值较第 5–10 分钟增长 < 20%，无单调泄漏；位图/GL 纹理/锚点句柄不增长 | 每 5 分钟 `dumpsys meminfo` 提取 TOTAL PSS；`/proc/<pid>/fd` 计数；GL 资源在 `PanoramaRenderer` dispose 后核对；`dumpsys media`/窗口计数 |
| 热 | 30 分钟循环不触发热限流：`dumpsys thermalservice` 无 THROTTLING/SEVERE/CRITICAL；thermal_zone 温度末 10 分钟趋平；MiDaS 仅在用户选模型模式/换图时推理，轮播默认 flat/quick 不跑模型 | 每 5 分钟采 thermalservice 与 `thermal_zone*/temp`（命令见 §9）；真人佩戴无烫感/眩晕主诉 |
| 启动 | 冷启动到 W1 网格可交互 ≤ 3 s；首帧渲染内置样片（assets catalog 同步读小 JSON）；模型懒加载不阻塞首帧 | `am start -W -n io.github.boulea7.photospace/.platform.LaunchActivity` TotalTime + 录屏帧核对 |
| 存储 | 私有数据：索引 JSON（2000 条记录约 1–2 MB）+ 缩略图缓存 ≤ 200 MB（LRU 自限）+ 私有导入副本（用户导入量，设置可见占用）；随包 assets ≤ 50 MB | `du -sh /data/data/io.github.boulea7.photospace`；缓存清理功能验证 |
| 窗口/句柄 | W2 开关 30 次、Stage 进出 20 次后 WindowContainer/Activity/跟踪会话数恒定；无重复 PlaneTracking 循环；无 Bitmap 泄漏（模拟测试账本 + 真机 fd） | `dumpsys window`、`dumpsys activity activities` 检索 photospace；logcat 过滤 PlaneTracking/GL/Bitmap |
| 包体与对齐 | 仅 arm64-v8a；`zipalign -c -P 16`；LiteRT `.so` ELF `p_align ≥ 0x4000`、`useLegacyPackaging=false`；R1001 meta 齐备；tflite `noCompress` | `python3 -I tools/vibelab_check.py`（APK 对齐/ELF 检查）；`unzip -l` 核对 ABI 与 assets |

工程约束：网格缩略图采样长边 320；查看帧照片长边 1024、视频预留 640（v1.1）；全景纹理 2048；任何新位图必须有明确 owner 与回收点；Compose 动画用时间戳 + `remember`，减动效降级；JSON 写盘合并 300 ms；不使用 zRAM 强塞大对象；Stage 与 W2 共用一个帧 worker，避免双推理并发。

---

## 9. 30 分钟稳定性方案（主机模拟 + 真机 Soak）

对应赛事六条统一准入门槛③「连续运行 30 分钟无崩溃、卡死或数据丢失」（原文录自赛规 PDF 第 5 页，见 `docs/research/claude-sweep/pico-contests.md` 第 64 行与 `docs/CONTEST_LEDGER.md` 第 111 行；`docs/CONTESTS_AND_AWARDS.md` 第 49、144 行同口径要求 30 分钟无崩溃）。本产品提供两层证据：**9.1 主机侧 30 分钟稳定性模拟测试**（JVM/CI 可跑，覆盖状态机、队列、帧版本、缓存与持久化的长时压力）与 **9.2 Space Pro 真机 30 分钟 soak**（用户本人执行 adb/佩戴；按任务约束 Agent 不运行 adb，负责脚本、判据与报告模板）。报告存产品仓 `docs/soak-photospace-<date>.md`，设备序列号脱敏、不进公开仓。

### 9.1 主机侧 30 分钟稳定性模拟测试（`PhotoSoakSimulationTest`，CI 必跑）

用注入的假时钟与 fake 适配器（`FakeImagePipeline` 产出可计数 Bitmap 账本、`FakeDepthEngine`、`FakeAnchorGateway`、临时目录 `JsonAtomicStore`、`FakeThumbnailCache`）在 JVM 上压缩模拟 **1800 秒**业务时间与全部关键操作，测试类位于 `app/src/test/.../soak/PhotoSoakSimulationTest.kt`，运行 `./gradlew testDebugUnitTest --tests "*PhotoSoakSimulationTest"`。

模拟脚本（按虚拟时间推进，每 1 s 一个 tick，共 1800 tick；操作按脚本表注入）：

1. 导入轮：每 10 s 导入 1 张合成照片（共约 180 张，其中 5% 注入坏文件），驱动 `ImportQueue` 完整状态机与 `LibraryStore` 落盘（每 300 ms 合并写）；
2. 浏览轮：网格分页滚动 60 次（每次切换过滤/分页），缩略图缓存按 LRU 驱逐；
3. 查看轮：每 8 s 打开/切换一张照片（约 220 次），模式在 `flat/quick/midas/native` 间循环；每次强度拖动注入 5 个增量（共约 1100 次 `setStrength`），眼序交换 100 次，并排预览开关 60 次；帧管线用 fake 同步/异步完成并严格走版本取消；
4. 全景轮：对 equirect 照片注入 300 步拖拽（yaw/pitch 增量）与 FOV 调整 40 次，跑 `PanoramaMath` 全量边界；
5. 多窗轮：W2 打开/关闭 30 次、设置 Subwindow 开关 20 次、语言切换 10 次（zh/en 来回）；
6. MR 墙轮：Stage 打开/退出 20 次；放置相框 12 框次（达到 6 上限后验证拒绝）、换片 20 次、调尺度 30 次、移除 6 个；锚点 REMOVED/恢复事件 10 次、头姿超时 RECOVERING 6 次；
7. 持久化演练：在虚拟 600 s/1200 s/1700 s 三个点「杀进程」（丢弃内存 Controller，用同一临时目录重建 Store/Controller），断言库、偏好、墙框完整恢复；另制造一次主 JSON 损坏验证 `.bak`/隔离路径；
8. 轮播：`CarouselEngine` 以 5 s 间隔跑满 1800 s（约 360 次切换），期间穿插手动翻页。

通过判据（全部断言）：

- 全程无未捕获异常、无状态机非法迁移；导入队列最终排空（坏文件进 FAILED 且计数正确）；
- 帧版本不变量：发布给 UI 的帧版本均为最新有效版本，过期结果 0 发布；Bitmap 账本中「已分配 - 已回收 - 仍被 SDK 引用」差值在每轮操作后回到基线 ±2（模拟引用计数），无单调泄漏；
- `WallFrame` 数始终 ≤ 6；Stage 退出后跟踪会话 fake 计数归零；
- 三个时间点重建后 `photos.json` 记录数、`photo-prefs.json` 键数、`wall-frames.json` 框数与杀进程前一致；JSON 始终可解析且 `.bak` 存在；
- 模拟结束时缩略图缓存字节 ≤ 上限；LRU 驱逐次数与缓存命中统计合理；
- 测试在 CI（JDK 21）实际墙钟 ≤ 120 s（纯逻辑 + fake，不跑真实模型/GL）。

另加 `tools/soak_sim/`（可选）：若后续要在无 Gradle 环境跑同一脚本，用 Python 标准库实现操作序列与不变量检查的镜像脚本；权威门禁是 JVM 测试。

### 9.2 Space Pro 真机 30 分钟 Soak（用户执行）

**前置**：设备电量 > 80% 或接电；安装候选 APK；记录压测前 `MemAvailable` 与 thermal 基线；准备含 SBS/JPS/MPO/equirect/普通图的真机样本集（用户自有照片，Agent 不接触）与 CC0 样片；中英切换清单。

**底层自动监护**：

```sh
spacepro xr soak-test --package io.github.boulea7.photospace \
  --duration 1800 --interval 30 --json | tee docs/soak-photospace-<date>-auto.json
```

**30 分钟业务循环（每轮约 4–6 分钟，共 6 轮）**：

1. 冷启动：`am start -W` 记录 TotalTime；首屏核对 CC0 样片网格、角标与 Augment；
2. 导入轮：SAF 多选 20 张（含 1 坏文件）；若已装 GazeDrop，从 `Downloads/GazeDrop` 导入 3 张；`ACTION_SEND` 分享 1 张（冷/热启动各一次）；核对队列进度与入库数；
3. 浏览与立体压力轮：2000 条合成库（可用 `tools/gen_library_fixture.py` 生成索引 + 小缩略图，仅测试包/调试）下滚动 3 分钟；逐张打开 30 张：原生 SBS/JPS/MPO 各 ≥3 张核对分眼方向与眼序；普通图切 MiDaS ≥10 张记录后端/用时与主观质量；强度连拖 50 次、眼序交换 20 次、并排预览 10 次；
4. 全景轮：4 张 equirect（CC0 转换 + 用户全景）各拖拽 2 分钟、FOV 全行程 3 次、自动慢转 5 分钟；记录 GL 错误日志与帧率；
5. MR 墙轮：进 Stage 授权 SPATIAL_DATA；白墙与木桌各挂 3 框（共 ≤6），换片/调尺度/移除各 2 次；走动/遮挡平面触发失效与恢复；Stage 进出 5 次；
6. 多窗与持久化轮：W2 开关累计 ≥30 次、Subwindow 开关 10 次、语言切换 6 次、字号/高对比/减动效各 1 次；`am force-stop` 两次后重启核对库/偏好/墙框恢复；debug 包经 `run-as` 制造 JSON 损坏演练恢复；
7. 每 5 分钟采样：

```sh
adb shell dumpsys meminfo io.github.boulea7.photospace | grep -E "TOTAL PSS|TOTAL RSS"
adb shell dumpsys gfxinfo io.github.boulea7.photospace | grep -E "Total frames|Janky frames|90th|95th|99th"
adb shell dumpsys thermalservice | grep -E "mStatus|ThermalStatus" | head
adb shell 'for z in /sys/class/thermal/thermal_zone*; do echo "$z $(cat $z/type) $(cat $z/temp)"; done'
adb logcat -d | grep -E "FATAL EXCEPTION|ANR in|E AndroidRuntime|Stereo|MiDaS|LiteRT|PlaneTracking|GLThread|AndroidRuntime" | tail -100
```

**通过标准（全部满足才可提交）**：30 分钟 0 崩溃、0 ANR、无卡死；进程除 force-stop 演练外始终存活；W2 开关 30 次/Stage 进出 20 次窗口与跟踪会话数恒定；PSS 第 5 分钟后稳态、末 10 分钟均值增长 < 20% 且无单调泄漏；帧率达 §8 预算；热无 throttling 且温度趋平；JSON 多次写后合法、kill 不丢数据；三类原生立体格式分眼正确、眼序记忆生效；全景拖拽无 GL 错误；MR 相框放置/恢复/失效行为符合 P13/P14；`PhotoSoakSimulationTest` 全绿、`spatial-lint --strict` 0 error、三门禁通过。另录 < 3 分钟真实实录，前 15 秒固定钩子见第 14 章。

---

## 10. 测试计划

### 10.1 JVM 单元测试（`app/src/test`，`./gradlew testDebugUnitTest`，JDK 21）

纯逻辑层全覆盖，测试类与第 2 章编号一一对应；vendored 内核测试随快照保留并改包名：

| 测试类 | 覆盖点 |
| --- | --- |
| `StereoConverterTest`（vendored 快照） | 视差方向、强度 0 两眼相同、交换眼序、透明 Alpha、前景遮挡与缺失背景补齐、最大视差 ≤ 单眼画宽 2% |
| `MediaInputTest`（vendored 快照） | 样片尺寸、`FrameSize.fitted` 长边缩放与旋转、时间戳钳制、URI scheme 校验 |
| `MonocularDepthTest`（vendored 快照，桌面 CPU 可选） | 固定夹具深度层次、水平翻转一致性、重复运行误差（模型缺失时跳过而非失败） |
| `StereoFormatDetectorTest` | 六类格式：文件名标记（SBS/LR/RL/JPS/360）、尺寸启发（2:1 等分）、JPS、MPO（合成最小 MPF 夹具）、equirect（2:1 + 标记）、plain；不确定回退 plain；用户覆盖优先 |
| `MpoParserTest` | 最小 MPO/MPF 字节夹具：APP2 段解析、两帧偏移与长度、越界/坏标记抛可捕获异常 |
| `ViewPipelinePolicyTest` | native 格式走直出不经过 DIBR；plain 默认 flat；模式/clamp（strength 0–1、parallax 0.5–1.5、FOV 60–120、frameWidth 0.3–1.2）；偏好合并默认值 |
| `PanoramaMathTest` | yaw/pitch→UV 与 UV→方向正反算一致；yaw wrap；pitch ±85° 钳制；FOV 端点；接缝采样 |
| `CarouselEngineTest` | 假时钟：3/5/10 s 间隔切换、暂停冻结、手动翻页重置计时、循环边界、轮播与手动操作竞争 |
| `LibraryCodecTest` / `PhotoPrefsCodecTest` / `WallCodecTest` | JSON 往返；缺字段默认；坏 JSON 抛可捕获；未知 schemaVersion；枚举非法值回退 |
| `JsonAtomicStoreTest` / `LibraryStoreTest`（临时目录） | tmp+fsync+rename；`.bak` 为上一版；主损坏从 bak 恢复；主备皆坏隔离 `*.corrupt-*` 并空库启动；300 ms 合并写不丢最后状态；force-stop 重建 |
| `ImportQueueTest` | 队列顺序、坏文件 FAILED 不阻塞、版本作废旧结果、持久 URI 与复制分支 |
| `ThumbnailStoreTest`（临时目录） | 采样长边 320、内存 Lru 字节上限、磁盘 LRU 驱逐 200 MB 上限、缓存命中 |
| `WallLayoutPolicyTest` | ≤6 框上限；尺度 clamp；变换快照序列化；恢复匹配策略（anchorId 命中/缺失） |
| `I18nCompletenessTest` | zh/en 键集合与参数化键一致；扫描 main 源码无遗漏用户可见中文字面量（`PhotoStrings` 与 `res/` 除外） |
| `SampleAssetLedgerTest` | `assets/samples/catalog.json` 每条文件存在、尺寸/格式与声明一致；`ASSET_CREDITS.md` 登记的 CC0 文件 SHA-256 与磁盘一致；生成脚本固定种子可复现（重跑产物哈希或参数记录） |
| `PhotoSoakSimulationTest` | §9.1 全部不变量与 1800 s 压缩脚本 |

### 10.2 仪器测试（`app/src/androidTest`，Space Pro；`./gradlew assembleDebugAndroidTest`）

沿用 stereo-viewer 的 `MediaTestRunner`/QuietTestRunner 模式（专用 Application，不打开空间窗口）：

- `PhotoManifestTest`：断言主 Manifest 无 `INTERNET`（debug 源集可有）；声明 `com.picovr.permission.SPATIAL_DATA` 与 headtracking `uses-feature`；`pico.spatial.use_experimental_api`、`icon.3d.list/icon.sdf.list` meta 存在；LaunchActivity 有 LAUNCHER 与 `VIEW`/`SEND` image/* intent-filter、全量 `configChanges`、`singleTask`；`MainPlanarWindow` meta 尺寸 1280×820。
- `MediaDecodeInstrumentedTest`：用 `assets/samples/` 与测试夹具经 `ImageDecoder` 解码全部样片；SBS 样片左右半幅尺寸正确；MPO 夹具（若设备支持）经 `MpoParser` + 解码两帧；`MediaInput` 打开 content/asset URI 不抛。
- `DepthInstrumentedTest`：真实 MiDaS 推理一张 CC0 样片，报告后端（GPU/XNNPACK/CPU）与耗时、输出深度长度；断言结果有限且近远层次与夹具预期一致（宽松阈值）。
- `ThumbnailCacheInstrumentedTest`：真实 `filesDir/photospace/` 原子写、LRU 清理与缓存目录计数。
- `WallAnchorInstrumentedTest`（可选，需 Stage/真机）：在 Space Pro 上验证 `PlaneTrackingManager` 启动/快照/订阅与 `loadAllAnchors` 不抛、权限授予前后行为；不做自动断言精度。
- 窗口 DSL、眼手捏合、90 Hz 融合、GLES 球面表现不做仪器自动化，列入 §10.4 真机矩阵。

### 10.3 静态门禁与 CI

- GitHub Actions（`ubuntu-latest` + JDK 21 + Android SDK 35）：`./gradlew testDebugUnitTest assembleDebug assembleRelease assembleDebugAndroidTest`；`node tools/spatial-lint/cli.mjs --strict .`（60 dp 热区、Subwindow 关闭、R1001 图标、滚动兜底等 CE/SP 规则）；`python3 -I tools/vibelab_check.py`；`python3 -I tools/check_assets.py`；`scripts/check-ip-gate.sh`、`scripts/zero-leak-audit.sh`、`scripts/verify-licenses.sh`。
- 本机构建口径与矩阵一致：`JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 ANDROID_HOME=$HOME/Library/Android/sdk ./gradlew --offline assembleDebug testDebugUnitTest`（模型已在 assets，无需联网）；云构建 JDK 17 跑 `./gradlew assembleRelease`（unsigned APK），依赖只走公开 Maven 与 PICO Volcengine 仓库（Vibe Lab 白名单，`cloudbreath-xr/docs/VIBELAB_RULES.md` §3.2）。
- 设备测试不在 CI；Day9/Day10 在 Space Pro 执行，输出附入 soak 报告。

### 10.4 真机手工验收矩阵（Day9–10，用户本人执行 adb 与佩戴）

- **三通道全流程**：纯裸手眼手（不持手柄）、手柄射线、纯键盘各一遍，走完「启动样片网格 → 打开 SBS → 切 MiDaS 调强度 → 全景拖拽 → 导入 1 张图 → 打开 W2 → 挂墙放置 1 框」。
- **立体融合专项（已知缺口硬门禁）**：stereo-viewer README 明确「佩戴时的双眼融合仍待体验」；PhotoSpace Day9 必须由佩戴者逐格式核对：原生 SBS/JPS/MPO 分眼方向正确（左右不反）、眼序交换生效、MiDaS 合成有可感知视差且无明显重影/眩晕；强度默认 0.45 保守；记录佩戴时长与主观不适；不达标则下调默认强度/限制模型模式并回写本文。
- **格式兼容矩阵**：用户提供的真机样本（JPEG/PNG/WebP、手机 SBS、JPS、MPO、equirect、HEIC 若系统解码器支持、MOV 预期不支持并核对引导文案）；结果入 `docs/format-matrix-photospace.md`。
- **MR 墙专项**：白墙/木桌/桌面三种表面各放置 3 框；尺测相框宽误差 ≤ 5%、位置无明显穿模；锚点恢复成功率与失效隐藏时延；SPATIAL_DATA 拒绝路径；Stage 进出资源释放。
- **显示与无障碍**：zh/en × 标准/大字号 × 透明/实底截图回归；对比度审查；减动效降级；控制条淡出不影响操作。
- **多窗与返回**：W1+W2+Subwindow+Augment 同屏；W2 开关 30 次窗口数恒定；Esc/B 按 §3.10 优先级。
- **离线与权限**：飞行模式全流程；`dumpsys package io.github.boulea7.photospace` 权限列表与 §7.3 一致；无 INTERNET 权限。
- **性能与稳定性**：按 §8 采集帧率/内存/热/启动；按 §9.2 完成 30 分钟 soak。

---

## 11. 里程碑与任务分解（T01–T26，含工作量与依赖）

> 日历映射与 TraceSpace/FocusSpace 冲刺表一致：Day1=2026-12-05（六）… Day10=12-14（一）；12-15–16 回归缓冲，12-17 物料冻结，12-18 模拟提审，12-19 09:00（UTC+8）前提交。2026-12-04（今天）完成本 SPEC 与建仓准备；样片转换/原创生成脚本与品牌源可在 Day1 前并行。
> **排程定位（RANKING §4）**：PhotoSpace 是第一波序 4「可选切片」——若 12-05 启动时 TraceSpace/FocusSpace 已占满真机时段与评审人力，T01–T12（仓/内核/库/查看器）作为不依赖真机的代码主线照常推进，参赛切片可在 12-19 有余力时提交，否则整体对齐**第二波 2027-02-01 Devpost**（官方模拟器 + pico-cli 可评审，MR/立体由实录与截图佐证）与 Vibe Lab Early Access；T 表工作量为 Agent 实现人日（可 haiku 扇出、sonnet 关键评审），真机操作与提交由用户执行。MVP（T01–T20）合计约 **19.5 人日**（含测试/物料/配合真机），关键路径 10 个工作日；RANKING §3.4 的「1–2 周」口径建立在内核与 Stage 桥均为现成快照之上。

### 11.1 Day1–Day10 日历（单人关键路径）

| 日 | 日期 | 当日结束的可验证产物 |
| --- | --- | --- |
| **Day1** | 12-05 六 | T01 建仓（GitHub `Boulea7/photospace-xr`、Apache-2.0、CI、壳、vibelab checker、spatial-lint、R1001 meta）；T03 vendoring 立体内核 + 模型入 assets + 许可文本，`assembleDebug` 与 vendored 单测全绿；T10 全景 SDK 路径 spike 结论回写 §3.7 |
| **Day2** | 12-06 日 | T02 资产管线：CATALOG 选品复制/转换脚本 + 原创样片生成 + `ASSET_CREDITS.md` + `check_assets.py`；T04 格式识别器 + MPO 解析与夹具单测 |
| **Day3** | 12-07 一 | T05 数据层三 Store/Codec/设置 + 单测；T08 Controller/StateFlow/三个状态机骨架；T06 导入管线（SAF/SEND/GazeDrop/队列）打通 |
| **Day4** | 12-08 二 | T07 缩略图缓存 + W1 网格/侧栏/卡片 + PhotoTokens + i18n 骨架；T11 W1 完整 UI（筛选/搜索/收藏/墙视图/空态/底栏） |
| **Day5** | 12-09 三 | T09 W2 查看器双管线 + 控制条 + 偏好联动 + 轮播引擎；T12 多窗口生命周期/Subwindow/Augment/键盘映射 |
| **Day6** | 12-10 四 | T10 全景 GLES 渲染器集成（或 spike 备选路径）；T13 Stage 桥接层复用 + 授权流程 + 单相框放置；**真机 spike：StereoImage 在 AttachmentPanel/Stage 是否可用、裸手拖拽全景指针映射** |
| **Day7** | 12-11 五 | T14 多相框墙 + 锚点恢复/失效；T15 模拟测试 `PhotoSoakSimulationTest` 与全部 JVM 测试补齐；androidTest 骨架 |
| **Day8** | 12-12 六 | T18 门禁/许可/泄漏审计与文档定稿（README/PRIVACY/THIRD_PARTY_NOTICES）；无障碍/语义/对比度走查；全量中英截图；T19 图标/海报首版 |
| **Day9** | 12-13 日 | **Space Pro 真机第一轮**（用户执行）：三通道、立体融合主观、格式矩阵、全景、MR 墙、性能采集；修阻断 bug；T16 |
| **Day10** | 12-14 一 | T17 30 分钟真机 soak + 报告；损坏/恢复演练；回归修复；release/debug APK + SHA-256 + 16KB 校验；锁定候选 Commit |
| 缓冲 | 12-15–16 | 第二轮真机/soak 回归；zh/en × 字号/实底截图；详情图 3–5 张；<3 分钟实录剪辑（前 15 秒钩子） |
| 材料 | 12-17 | `vibelab.yaml` 真实字段（占位主体/邮箱/隐私 URL 替换）；中英简介；标签枚举对照当期 `vibelab_rules.json`；记录 40 位 Commit |
| 提审 | 12-18 | 准入六条模拟提审；`vibelab_check` + 三门禁 + zero-leak；物料规格逐项校验；用户建草稿上传 |
| 提交 | 12-19 上午 | 09:00 截止前留网络缓冲由用户本人提交；截止前可修改重提 |

### 11.2 任务分解表（T01 起；工作量为 Agent 实现人日，依赖为前置任务）

| ID | 任务 | 关键产出 / 验收（对应 P 项） | 人日 | 依赖 |
| --- | --- | --- | --- | --- |
| T01 | 建仓与工程基线 | `photospace-xr`、Apache-2.0、CI、vibelab checker、spatial-lint、R1001、Manifest 骨架；`assembleDebug` 绿（P01） | 0.5 | — |
| T02 | CC0 素材管线与样片 | CATALOG 选品台账、`prepare_samples.py`/`gen_samples.py`、6+ 全景与 8+ 原创样片、CC0 音效、`check_assets.py`（P08/P19/§6.2） | 1.0 | T01 |
| T03 | 立体内核 vendoring | 4 内核文件 + 测试快照 + 模型入 assets（SHA 校验）+ 许可文本；单测全绿（P03） | 1.0 | T01 |
| T04 | 格式识别与 MPO | `StereoFormatDetector`/`MpoParser` + 夹具测试（P04） | 1.0 | T03 |
| T05 | 数据层 | 三类 JSON Store/Codec + Settings + 原子写/损坏隔离 + 单测（P06/P10） | 1.0 | T01 |
| T06 | 导入管线 | SAF 多选/持久授权、VIEW/SEND、GazeDrop 入口、复制、ImportQueue + 测试（P05） | 1.0 | T04,T05 |
| T07 | 缩略图与网格 | `ThumbnailStore`、LazyGrid 分页、卡片角标、Tokens/i18n 骨架（P07/P08/P17） | 1.0 | T02,T05 |
| T08 | 控制器与状态机 | `PhotoSpaceController`/StateFlow、Viewer/Import/Wall 三状态机、帧版本调度（P02） | 1.0 | T05 |
| T09 | W2 查看器与双管线 | 原生直出/DIBR 合成、控制条、偏好联动、CarouselEngine（P09/P10/P12） | 1.5 | T03,T04,T08 |
| T10 | 全景查看器 | `PanoramaMath` + GLES 渲染器 + 拖拽/FOV/自动转 + 测试；SDK 路径 spike（P11） | 1.5 | T08 |
| T11 | W1 完整 UI | 侧栏/搜索/筛选/收藏/墙视图/空态/信息/设置 Subwindow/Augment/中英全量/无障碍（P08/P17/P18） | 1.5 | T07,T09 |
| T12 | 多窗生命周期与输入映射 | W2 固定 id 幂等、返回优先级、键盘快捷键、三通道走查（P15/P16） | 0.5 | T09,T11 |
| T13 | Stage 相框桥接与放置 | 复用 tracespace Stage 桥 + Geometry；SPATIAL_DATA 流程；单相框放置/准星/触觉音（P13） | 1.5 | T08,T09 |
| T14 | 多框墙与锚点恢复 | WallFrame 模型/Codec、多锚点、恢复/失效/RECOVERING、≤6 策略（P14） | 1.0 | T13,T05 |
| T15 | 30 分钟模拟与测试补齐 | `PhotoSoakSimulationTest` + 全部 JVM/androidTest（P19/§9.1/§10） | 1.0 | T09,T10,T14 |
| T16 | 真机第一轮与性能采集 | 三通道/融合/格式矩阵/MR 墙/帧率内存热；修阻断（§10.4，用户真机时段） | 1.0 | T15 |
| T17 | 真机 soak 与回归 | 30 分钟 soak 报告、损坏演练、修复回归、APK/SHA/对齐（P20/§9.2） | 0.5 | T16 |
| T18 | 门禁与文档定稿 | 三门禁 + spatial-lint + CI 全绿；LICENSE/NOTICES/ASSET_CREDITS/README/PRIVACY | 0.5 | T17 |
| T19 | 商店物料 | R1001 品牌图标、1024 图标、宽/方海报、3–5 详情图、实录脚本与剪辑清单、vibelab.yaml、中英简介（第 14 章） | 1.0 | T16 |
| T20 | 提交包与参赛 | release APK、SHA-256、Commit 锁定、用户提交（P20） | 0.5 | T18,T19 |
| **MVP 合计** | | | **19.5** | 关键路径 T01→T03/T05→T08→T09→T13→T14→T15→T16→T17→T18→T20 |
| T21 | v1.1 SMB/WebDAV 相册源 | smbj/OkHttp + 中文向导 + NetSight 诊断边界（V11-1） | 3.0 | T20；SpatialFiles 进度 |
| T22 | 批量 2D→3D 与导出 | 批量队列、SBS/JPS 导出、ZipDepth/DA-Small 评估与基准（V11-2） | 2.5 | T09 |
| T23 | 视频/空间视频查看 | MediaInput 视频产品化、MOV/MV-HEVC 矩阵、控制（V11-3） | 3.0 | T03 |
| T24 | CC0 3D 相框与自动墙 | Poly Haven 画框 GLB + dark_wood、ECS ModelComponent、平面自动排版（V11-4） | 2.0 | T14,T02 |
| T25 | 相册管理与分享联动 | 自建相册/标签/EXIF 信息、导出分享、SpatialFiles/TraceSpace 深链（V11-5/6） | 1.5 | T06,T20 |
| T26 | Devpost 评审包 | 模拟器路径、自动化截图、公开基准与 README 英文评审路径（V11-8） | 1.0 | T20,T22 |

分工边界：Agent 只写代码/文档/脚本、跑 JVM 单测与静态门禁、产出物料源文件；**adb 安装与真机操作、soak 佩戴、git commit/push、建 GitHub 仓、Vibe Lab/赛事提交均由用户本人执行**（本任务约束：不运行 adb、不 push、只写本 SPEC 文件）。

---

## 12. 风险与对策

| # | 风险 | 概率 | 影响 | 对策 / 验证 |
| --- | --- | --- | --- | --- |
| R1 | 佩戴时双眼融合/立体质量未验证——stereo-viewer README 明确「佩戴时的双眼融合仍待体验」，这是品类核心体验与对标差评（重影/眩晕/效果差）的交汇点 | 高（已知缺口） | 高 | Day9 立体融合为硬门禁：逐格式核对分眼方向与主观舒适度；默认强度保守 0.45、可归零；MiDaS 仅 Small 256、视差上限 2% 单眼宽（内核已锁）；不达标则调默认强度/增加时域复用?（MVP 照片无时序）/限制模型模式并回写本文；实录视频展示真实佩戴画面 |
| R2 | 原生 SBS/JPS/MPO 被重复 DIBR 或眼序方向错误，导致立体反而错乱（直接命中「非 3D 强制转 3D」差评） | 中 | 高 | `ViewPipelinePolicy` 双管线 + 单测断言 native 不经过转换器；MPO 解析带合成夹具；Day9 用用户真机样本逐格式核对左右眼；眼序交换在真机确认 SDK 半幅方向 |
| R3 | 格式兼容矩阵翻车：MOV 不识别、空间视频打不开、HEIC/MPO 机型差异（对标差评原文） | 中 | 中 | MVP 范围明确只承诺静态 JPEG/PNG/WebP + SBS/JPS/MPO/equirect；不支持格式给可执行引导（系统相册导出 JPEG）；`docs/format-matrix-photospace.md` 真机记录；视频/空间视频列 T23(v1.1)，不在参赛版留入口 |
| R4 | `StereoImage`/Compose 立体表面在 Stage `AttachmentPanel` 内不可用或合成冲突；GLES 全景在 Spatial Compose `AndroidView` 生命周期异常 | 中 | 中 | Day1/Day6 两个 spike 先行并回写；降级路径明确：Stage 墙框用普通平面照片 + 自绘框（立体在 W2 完整体验）；全景降级为 Canvas 视窗拖拽；核心参赛价值（相册+W2 立体+MR 平面相框）不依赖这两个增强项 |
| R5 | 多图全量渲染导致黑影/卡顿/内存暴涨（对标头号性能差评「全量渲染导致多图黑影/卡顿」） | 中 | 高（准入③） | 网格仅 320 px 缩略 + 懒加载 + 缓存 LRU；查看帧版本取消与位图回收纪律；单帧 worker 串行；§8 预算与 §9.1 模拟账本；真机 2000 张库滚动 + 30 分钟 soak |
| R6 | MR 锚点漂移/相框错位/恢复失败（描图/播放器集群标定漂移教训） | 中 | 高（空间卖点） | 复用 TraceSpace 已产品化的失效语义（300 ms 头姿超时、锚点 REMOVED/漂移隐藏、RECOVERING 宽限）；真实尺度 + 平面命中几何；Day9 三表面实测；恢复失败给重挂引导；不承诺自动重定位（AprilTag/图像跟踪列远期） |
| R7 | 30 分钟佩戴热降频（MiDaS 推理 + GLES + 多窗合成） | 中 | 中 | 模型懒加载且仅按需推理；轮播默认 flat/quick；全景纹理 2048；每 5 分钟热采样；减动效/降 FOV 降级；soak 判据含 thermal 无 throttling |
| R8 | 10 天窗口与 TraceSpace/FocusSpace/WordSpace/Neon 并行扇出，真机时段（12-04–12-18 测期，周末场次）与评审人力竞争 | 高 | 中 | 本 SPEC 冻结 20 项 MVP 与不做清单；T 表标注依赖与可并行扇出；PhotoSpace 排程为可选第 4 序，代码主线 T01–T12 不依赖真机；冲突时转 2027-02-01 Devpost（模拟器评审）；haiku 扇出 + sonnet 关键评审 |
| R9 | 素材/许可瑕疵：CC0 台账不全、HDR 转换产物许可理解错误、OFL 字体/ISC 图标声明缺失、MiDaS 权重再分发义务、PICO SDK 二进制误入库 | 低 | 高（准入⑤） | 第 6 章只选 CATALOG CC0 与原创；`check_assets.py` 哈希台账；NOTICE 附 MIT/Apache/ISC/OFL；模型许可文本随 assets；`.gitignore` 排除 `*.aar`；Day1/Day10 两次 `verify-licenses` |
| R10 | IP/品牌/内容红线：误用对标名称/截图/文案；样片或海报出现第三方 IP/可识别人物；商店文案蹭 PICO/对标商标 | 低 | 高 | `check-ip-gate.sh` 扫 app/store/yaml（docs 白名单）；样片仅 CC0 场景与原创生成（Poly Haven HDRI 为场景，无特定 IP；选用前目检无品牌/人物特写）；品牌独立 PhotoSpace/空间相册；文案用「for PICO Space Pro / 适配 PICO OS 6」描述性表述，不用对方 Logo、不暗示官方关联（RANKING §5.2） |
| R11 | 隐私承诺与实现不一致（照片敏感；无网络必须技术可证；商店问卷/隐私政策占位未替换） | 低 | 高 | 主 Manifest 无 INTERNET + CI grep 门禁 + 飞行模式验收；无采集 SDK；`PRIVACY.md` 与问卷同口径；`{{发行主体}}/{{联系邮箱}}/{{隐私政策网址}}` 12-17 前由用户替换；zero-leak 审计无序列号/IP/密钥/个人信息 |
| R12 | 子代理扇出质量参差（格式识别/状态机/位图生命周期被写成 UI 状态或主线程 IO） | 中 | 中 | 所有格式/管线策略/状态机/缓存数学在纯 Kotlin core/data 层并带单测；任务卡按 P 项验收与 T 表拆分；合并前全量单测 + lint + 三门禁；关键路径 T03/T09/T13 由主代理评审 |
| R13 | 评审环境无 Space Pro（中国区评委可能看视频；Devpost 用模拟器） | 中 | 中 | 模拟器可跑 W1/W2 与样片（无模型? LiteRT x86? 模拟器为 ARM? 官方模拟器环境以 pico-cli 为准，Day1 验证）；<3 分钟实录前 15 秒钩子覆盖立体/全景/MR；README 写清评审路径与「立体融合/MR 需真机」的诚实说明 |
| R14 | Vibe Lab 云构建无法访问 HuggingFace 下载模型或 NumPy 生成脚本不在云构建链 | 低 | 中 | 模型 33.5 MB 校验后直接入 `app/src/main/assets/models/` 随仓（MIT 允许），`prepare_model.py` 仅本地复现；样片 JPG 产物入库，`prepare_samples.py` 不参与 Gradle 构建（与 stereo-viewer 的 preBuild 下载模式不同，避免云构建网络依赖） |

---

## 13. 开源许可证选择与理由

**决策：`photospace-xr` 产品代码、原创 UI/矢量/品牌源、原创样片与生成脚本整体采用 Apache License 2.0（Copyright (c) 2026 Boulea7）；vendored 的 stereo-viewer 立体内核保留其 MIT 版权声明；复用的 tracespace Stage 桥接层保留 Apache-2.0 与 NOTICE；MiDaS 权重 MIT、EfficientNet-Lite3  Apache-2.0、LiteRT Apache-2.0 并随附许可文本；打包素材全部为 CC0-1.0（Poly Haven/Kenney）或本仓原创；Lucide（ISC）/Noto 字体（OFL）若用于海报/图标则随附许可；PICO Spatial SDK 为专有 EULA 平台依赖，不随仓再分发二进制。**

选 Apache-2.0 的理由：

1. **与矩阵产品许可一致、复用零摩擦**：`tracespace-xr`（本次读取其 `LICENSE` 为 Apache 2.0 全文）、`wordspace-xr`（Apache-2.0，RANKING §3.5）、`spatialfiles-xr` 均为 Apache-2.0；PhotoSpace 要复制 tracespace 的 Stage 桥接层，同许可 + 保留 NOTICE 最干净；stereo-viewer 内核是 MIT，MIT 代码复制进 Apache-2.0 仓只需保留版权与许可声明，兼容无冲突。
2. **含专利授权与商标/署名条款**：PhotoSpace 涉及端侧深度/立体合成与 MR 锚定，未来可能上商店或被二次开发；Apache-2.0 的明确专利授权比 MIT 更适合矩阵平台工具定位，也直接服务大赛「开源、可二次开发额外加分」。
3. **与专有 SDK 共存无张力**：Apache-2.0 不要求衍生作品开源，依赖 PICO Spatial SDK（专有 EULA）与产出 APK 分发均无 copyleft 冲突；明确不选 GPL/AGPL/LGPL/CC-NC，避免与 SDK EULA、Vibe Lab 云构建和未来商店分发产生解释问题（RANKING §5.1 红线）。
4. **素材许可分层清晰**：CC0 样片/音效可直接随 Apache 仓再分发（CC0 与代码许可互不冲突）；模型权重许可（MIT/Apache）与代码许可分开审计、在 `THIRD_PARTY_NOTICES.md` 与 `assets/model-licenses/` 双台账；未来若推出「原创相册模板/相框包」，内容包许可与 App 许可分离，核心功能永久免费开源（RANKING §4 商业化原则）。

**许可台账（许可证 + 核实来源；版本坐标见第 6 章表）**：Kotlin/AndroidX/LiteRT 为 Apache-2.0（Maven POM 与上游 LICENSE，focusspace-SPEC §6 同日核验口径；LiteRT 许可文本随 stereo-viewer `model-licenses/LiteRT-NOTICES.txt`）；JUnit 4.13.2 为 EPL-1.0（仅测试）；MiDaS 权重 MIT（`model-licenses/MiDaS-MIT.txt`）、EfficientNet-Lite3 Apache-2.0（`EfficientNet-Apache-2.0.txt`）；stereo 内核与 kit 工具链 MIT（`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/LICENSE`）；tracespace Stage 桥 Apache-2.0（`/Users/ln/Developer/Personal/tracespace-xr/LICENSE`）；CC0 素材以 `~/Developer/Personal/pico-asset-library/CATALOG.md` 与各 `LICENSE_NOTES.md` 为台账（Poly Haven 全站 CC0 见 `https://polyhaven.com/license`；Kenney 全站 CC0 见 `https://kenney.nl/support`）；Lucide ISC、Noto Sans/Serif SC SIL OFL 1.1（CATALOG §6.3/§7）；PICO Spatial SDK 专有 EULA（`https://developer-cn.picoxr.com/agreement/`）。

核验动作：Day1/Day10 跑 `verify-licenses.sh` 与 `check_assets.py`；每个 vendored 文件保留来源头与 commit SHA；公开仓 README 与 `vibelab.yaml` 标注「Apache-2.0；包含 MIT 立体内核与 Apache Stage 桥；PICO Spatial SDK 为平台专有依赖；素材 CC0」；提交前确认 `.gitignore` 排除 `*.aar`/build/keystore。

---

## 14. 商店素材计划（对照 Vibe Lab 与 Space Program）

规格基准：`/Users/ln/Developer/Personal/cloudbreath-xr/docs/VIBELAB_RULES.md` §5.1 物料硬规格、§4 `vibelab.yaml` Schema（focusspace-SPEC §14 已逐项核对并复制校验器）；赛事评分与物料要求见 `docs/CONTESTS_AND_AWARDS.md`。物料管线复用 tracespace/focusspace 的 `tools/make_icon.py`、`make_poster.py`（Pillow + 仓内 Noto Sans SC 子集字体，SIL OFL 1.1），替换为 PhotoSpace 原创「相框 + 双眼视差」品牌源与 §1.3 色板（深炭 `#17191F`、暖白 `#F3EFE7`、暖木棕 `#B07D4F`、画廊金 `#D8B36A`、立体青碧 `#6FD3C8`、收藏朱 `#D9705F`）。

### 14.1 物料规格与交付物（`store/`）

| 物料 | 硬规格 | PhotoSpace 交付物 | 时点 |
| --- | --- | --- | --- |
| Vibe Lab 图标 `app.icon` | JPG/PNG 精确 1024×1024、≤4 MB、sRGB、去 EXIF | `store/icon-1024.jpg`：原创相框轮廓内一双错位半幅（视差）标记，暖木+青碧 | Day8 脚本产出，Day10 校验 |
| 宽海报 `app.landscape`（必填） | JPG 精确 2560×1440（16:9）、≤5 MB | `store/poster-2560x1440.jpg`：深炭画廊背景 + MR 墙面相框名场面（真机截图合成或原创渲染）+ 4–6 字大标题「把照片挂上墙」；标题高 ≥ 画面 6%；右下留平台 UI 安全区 | Day10 首版，缓冲期换真机截图重渲染 |
| 方海报（赛事要求） | JPG 1024×1024、≤5 MB | `store/square-poster-1024.jpg` | 缓冲期 |
| 详情图 `app.detail_images`（必填 1–7 张） | JPG/PNG 精确 2560×1440、单张 ≤5 MB | 至少 1 张真实头显截图；建议 5 张叙事：①GazeDrop/SAF 导入网格 ②W2 原生 SBS 分眼 + 强度条 ③MiDaS 深度图/2D→3D 前后 ④equirect 全景球面 ⑤Stage MR 相册墙多框；脚本 mock 仅占位，提交前必须换真机截图 | Day9 采集，12-17 冻结 |
| 实录视频（强烈建议） | MP4 H.264 1080p/1440p、单个 ≤500 MB、最多 3 个；<3 分钟真实实录、前 3 秒无片头、严禁 AI 概念片 | `store/photospace-demo.mp4`：**前 15 秒固定钩子**——手机照片经 GazeDrop 进入网格 → 捏合打开 SBS 立体（双眼画面）→ 切 MiDaS 深度转换（深度图一闪）→ 全景拖拽 → 进入 Stage 把照片捏合挂上真实墙面、多框成墙 → W1+W2 双窗联动；配乐只用 Kenney CC0/自合成 | 缓冲期剪辑，用户本人录屏 |
| 包内 R1001 图标 | PXRC-R1001 三层 1024 PNG + SDF 深度掩码 + `icon.3d.list`/`icon.sdf.list`；`layer_0` 内切圆内 alpha=255 | `app/src/main/res/drawable-nodpi/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`、`mipmap-xxxhdpi/ic_spatial_launcher.png`、`values/drawables_3d.xml`（数组顺序 `[layer_2, layer_1, layer_0]`）；`make_icon.py --check` 过红线 | Day1 随壳存在，Day8 换品牌重生成 |
| 16 KB 页对齐 | `zipalign -c -P 16`；ELF `p_align ≥ 0x4000`；ABI 仅 arm64-v8a | LiteRT `.so` 随依赖满足；checker 检测 APK 自动校验 | Day10 release |
| 简体中文隐私政策 | 可正常打开、与详情页一致；含处理目的/方式/范围、权限、第三方共享、查询删除撤回、联系方式 | `PRIVACY.md`（§7.3）；`{{发行主体}}`/`{{联系邮箱}}`/`{{隐私政策网址}}` 提交前替换；问卷同口径 | Day10 定稿，12-17 替换占位 |

### 14.2 `vibelab.yaml` 关键字段（12-17 填真实值，模板从 tracespace/focusspace 复制改）

- `app.name`：`PhotoSpace 空间相册`（≤50 字符；赛事前缀不放名称）。`app.slogan` ≤80 字符，拟「照片的空间相册：SBS/JPS/全景与端侧 2D 转立体，捏合挂上真实墙面，全离线开源。」
- `app.description` ≤1000 字符，Markdown 仅允许 H1–H3、加粗、列表、超链接、代码块；首行 `【PICO Space Program 参赛作品】`（前缀位置按团队既定口径放简介首行，12-18 对照当期表单/FAQ 复核，VIBELAB_RULES §10 待复核项）；正文覆盖 20 项 MVP、双窗 + Stage 墙、三通道、五类格式、CC0 样片、Apache/MIT 开源与离线隐私。
- `app.tags`：CLI 路线数组去重后恰好 1 个官方预设键，从 `vibelab_rules.json` 的 `vibelab_server_vibe_app_tag_*` 字典选最贴近摄影/图片/生活方式的键（12-17 对照当期枚举确认；tracespace/focusspace 已用生活方式类键，PhotoSpace 优先影像/相册相关键，**具体键名待核**）；网页表单路线可多选 ≤10 标签、自定义每个 ≤10 字符。
- `app.category: application`；`version.name: "0.1.0"`；`version.notes` ≤1000 字符列首个参赛版本能力、单测/模拟 soak 数与真机 soak 结论；`version.review_notes` 写评审路径（启动看 CC0 样片 → 打开 SBS → MiDaS → 全景 → 挂墙）。
- `build.repo_url: https://github.com/Boulea7/photospace-xr`、`repo_visibility: public`、`tech_stack: android_spatial`；`ai_tool: "Claude Code"`；`ai_model` 按实际生产链如实填写（工作流以 Haiku 为主力扇出、关键步骤 Sonnet/Opus）。
- `build.features` 只勾真机已验证且有降级路径的能力：`controller_support`（手柄/键盘等价）；**不勾** `hand_tracking`/`eye_tracking`（不申请追踪运行时权限、不读关节/眼动数据；hover/捏合走系统输入链）；MR 平面锚定走 `SPATIAL_DATA` 场景感知，按 yaml 枚举语义如实填写（若枚举只有 hand/eye 则不额外勾，12-17 对照校验器）。
- 团队扩展段：`working_dir: "."`（仓库根即 Gradle 根、单 Application module）、`command: "./gradlew assembleRelease"`、`apk_path: "app/build/outputs/apk/release/app-release-unsigned.apk"`、`abi: ["arm64-v8a"]`、`min_sdk: 32`、`compile_sdk: 35`、`target_sdk: 35`、`page_size_kb: 16`、`spatial.sdk: "com.pico.spatial:bom:6.3.4"`、`icon_spec: "PXRC-Package-R1001"`、`experimental_api: true`、`containers: [{id: "MainPlanarWindow", form: "planar"}, {id: "photo_viewer", form: "planar"}]`（Stage 由 Gateway 运行时打开，按 tracespace yaml 对 Stage 容器的注释模式处理，12-17 过校验器确认）。
- 商店法律字段：发行主体 `{{发行主体}}`、联系邮箱 `{{联系邮箱}}`、隐私政策网址 `{{隐私政策网址}}`（用户填写；若走 PICO 开发者账号主体，与既有 tracespace/focusspace 提交主体一致）。

### 14.3 提交前总检查（12-18 模拟提审）

- [ ] `python3 -I tools/vibelab_check.py` 无 FAIL（含 APK 对齐）；`./gradlew testDebugUnitTest assembleDebug assembleRelease assembleDebugAndroidTest` 全绿；`PhotoSoakSimulationTest` 通过；`spatial-lint --strict` 0 error；`check-ip-gate.sh`、`zero-leak-audit.sh`、`verify-licenses.sh`、`check_assets.py` 通过。
- [ ] 物料逐项过 §14.1 规格；图片 sRGB、去 EXIF、体积达标；视频真实实录、前 3 秒无片头、配乐许可干净。
- [ ] GitHub 公开仓含 Apache-2.0 LICENSE、`THIRD_PARTY_NOTICES.md`、`ASSET_CREDITS.md`、`PRIVACY.md`、README（JDK21 构建/离线命令、模型与样片说明、三通道操作、测试、第三方许可、PICO SDK 前置）、绿色 CI；zero-leak 无序列号/内网 IP/密钥/个人信息；占位符已替换。
- [ ] 锁定 40 位 Commit SHA 与 APK SHA-256 存档并填入表单/yaml。
- [ ] 准入六条自查：可安装/启动/退出/恢复；§3.2 三分钟主流程真实可走；§9 真机 soak 报告满足全部通过标准；无阻断主流程问题；无侵权/恶意代码/隐私风险（IP 门禁 + 素材台账 + 许可扫描）；安装包、介绍、操作说明、仓库与 Commit 齐备。
- [ ] 提交由用户本人在 12-19 09:00 前完成；Agent 不运行 adb、不 commit、不 push、不代提交；若 12-19 窗口资源不足，按 RANKING §4 转 2027-02-01 Devpost 窗口，物料与 T26 模拟器评审包继续打磨。

---

## 15. 参考来源（核验记录）

**本机仓库与文档（绝对路径，2026-12-04 读取）**

- 排名与排程：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/RANKING.md`（§3.4 photospace 4.20 评分与 MVP 一句话、§4 构建顺序序 4/序 7、§5 合规红线与可复用资产清单）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/INTENT_GAPS_20261204.md` Q08（photospace-xr 开工范围与验收）。
- 格式模板与同粒度 SPEC：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/focusspace-SPEC.md`（15 章结构、窗口/soak/测试/物料/许可写法与依赖核验台账）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/tracespace-SPEC.md`（Stage/锚点/验收清单/Day 排期/许可决策）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/spatialfiles-SPEC.md`（矩阵文件交接边界）。
- 调研底稿：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-store-clones.md`（PICO 商店全景、退款机制、GazeDrop/矩阵联动）；`.../claude-sweep/avp-store-patterns.md`（Spatial Media Toolkit 事实表第 80 行、来源 [22][27]、Space Memory 点子）；`.../claude-sweep/free-3d-assets.md`（CC0 来源分级、Poly Haven/Kenney/字体/图标许可与工程管线）。
- 平台路线与赛事：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/SPATIAL_DEV_ROUTES.md`（6.3.4 模块坐标、三种容器、Sense/Tracking 权限、experimental meta、Compose 排除块、模拟器要求）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/CONTESTS_AND_AWARDS.md`（第 15–16 行两赛区时间/奖池、第 43/48–49/111/117/144 行评分与准入）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/SM8850P_OFFLINE_BENCHMARKS.md`（硬件/内存/热基线）。
- 立体内核基线：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/examples/stereo-viewer/README.md`、`MODEL.md`、`art/README.md`（NPS 样片与原创运动片许可）、`app/build.gradle.kts`、`AndroidManifest.xml`、`scripts/prepare_model.py`（模型 URL/SIZE/SHA）、`app/src/main/kotlin/dev/spacepro/stereoviewer/{ViewerController,MediaInput,StereoSurface,StereoConverter,MonocularDepth}.kt`、`app/src/main/assets/model-licenses/`；已校验模型副本 `/Users/ln/Developer/Personal/pico-space-pro-kit/examples/stereo-viewer/app/build/generated/depth-assets/midas_small_256_fp16.tflite`。
- MR 锚点基线：`/Users/ln/Developer/Personal/pico-space-pro-kit/examples/tracing-table/app/src/main/kotlin/dev/spacepro/tracing/TraceTracking.kt`（PlaneTrackingManager/PlaneAnchor/HMDTrackingProvider 用法）；产品化桥接 `/Users/ln/Developer/Personal/tracespace-xr/app/src/main/kotlin/io/github/boulea7/tracespace/spatial/stage/`（Gateway/Runtime/PlaneRoom/Raycast/AnchorMesh/ReticlePanel）与 `ui/stage/`；`/Users/ln/Developer/Personal/tracespace-xr/LICENSE`（Apache-2.0）、`vibelab.yaml`（containers 段）、`store/`（物料实例）。
- 矩阵协作方：`/Users/ln/Developer/Personal/gazedrop-xr/README.md`（`Downloads/GazeDrop` 落盘、分享入口、配对流程）；`/Users/ln/Developer/Personal/focusspace-xr/`（已实现的壳/控制器/i18n/soak 模式与工具）；`/Users/ln/Developer/Personal/cloudbreath-xr/docs/VIBELAB_RULES.md`（Vibe Lab 仓库/物料/标签规则，经 focusspace-SPEC 引用）。
- 素材台账：`/Users/ln/Developer/Personal/pico-asset-library/CATALOG.md`（§0 总览、§6 图标、§7 字体、§8 音频、§11 博物馆/画廊专题含画框/HDRI/环境音、§12 许可风险与再分发提示、§13 统计）及各来源 `manifest.json`/`LICENSE_NOTES.md`。
- 工具链：`/Users/ln/.local/bin/spacepro xr soak-test --help`（`--package/--duration 1800/--interval 30/--json`）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-lint/`；`.../scripts/zero-leak-audit.sh`；`.../LICENSE`（MIT）。

**在线核验（2026-12-04）**

- `gh api repos/Eis4TY/XR-Stereoscopic-Viewer`：返回 `full_name=Eis4TY/XR-Stereoscopic-Viewer`、`language=C#`、`license.spdx_id=MIT`、`stargazers_count=228`、`updated_at=2026-11-13T02:34:36Z`、描述含「A viewer of Spatial Video and Spatial image in XR devices. PICO 商店：空间西洋镜」。
- Poly Haven 许可：`https://polyhaven.com/license`（全部 HDRI/纹理/模型 CC0；经 `free-3d-assets.md` 来源表 2026-12-04 访问记录与 CATALOG §11/§12 双重台账）。
- PICO Spatial SDK 6.3.4 `StereoImage` API：`https://developer.picoxr.com/spatial-api/6.3.4/spatialui/design/com.pico.spatial.ui.design.stereoImage/-stereo-image.html`（stereo-viewer README 引用）；空间视频维度模式：`https://developer-cn.picoxr.com/document/spatial-sdk/use-video-material/`。
- 赛事官网：`https://spaceprogram-cn.picoxr.com/`、`https://pico-space-program.devpost.com/`（时间/奖池以 `docs/CONTESTS_AND_AWARDS.md` 2026-12-04 取证为准）。
- Spatial Media Toolkit 官网与 Show HN 证据：`https://www.spatialmediatoolkit.com/`、HN Algolia 检索（`avp-store-patterns.md` 来源 [22][27]，2026-12-04）；其「4.7/802 Vision Pro 评分」为开发者自述，本规格标**待核**。

**待核事项（实现/提交前闭环，不阻塞本规格开工）**

1. Spatial SDK 6.3.4 中 `StereoImage` 在 Stage `AttachmentPanel` 内的分眼表现、静态全景图是否有比自研 GLES 更稳的官方路径（Day1/Day6 spike）。
2. Space Pro 真机 MPO/JPS/HEIC/MOV 解码矩阵与 `SPATIAL_DATA` 授权在 PICO OS 6 的实际弹窗/权限名（Day9）。
3. MiDaS Small 256 FP16 在 SM8850P 上经 LiteRT 1.4.2 GPU 委托的实际后端、单次用时与 30 分钟热稳（T16/T17 设备测试）。
4. Vibe Lab 当期标签字典中摄影/相册对应官方预设键、赛事前缀在表单中的准确位置、Stage 容器是否需在 yaml 声明（12-17 对照 `vibelab_rules.json` 与当期表单）。
5. 中国区商店对 `SPATIAL_DATA` 权限用途说明与隐私问卷的具体要求；`{{发行主体}}` 等法律字段由用户提供。
6. Spatial Media Toolkit 官网评分与 Apple 官方页面的独立复核；Steam VR Photo Viewer/Witoo 评分以提交前当日商店 API 复核为准。

> 本文件第 1–15 章共同构成 PhotoSpace 的产品、交互、数据、验收与提交依据。实现阶段如发现 Spatial SDK 6.3.4 真机行为与本文描述有出入（重点：Stage 内立体表面、全景 GL 生命周期、平面锚点恢复、MiDaS 性能/热、多窗窗口计数），以 Space Pro 真机验证过的能力为准，先回写本文再改代码。
