# TraceSpace 空间描图台 — 产品与交互规格（SPEC）

> 版本：v1.0（2026-12-04）
> 状态：实现基线。本文是 TraceSpace 唯一的产品、交互、数据与验收依据；代码实现与本文冲突时，先改本文再改代码。
> 规格分工：本文件由并行规格写作 k=0 产出，对应排名第 1 的候选 `tracespace`（RANKING 评分 4.75）。跳过清单 WordSpace / tracing-table / stereo-viewer / spatial-measure 均为在途内核或已建产品，不是本仓；`focusspace`、`spatialfiles` 由另外两位 writer 并行立规格，与本文件无代码依赖。
> 目标平台：PICO Space Pro（B3110 / PICO OS 6 / Android 16，SM8850P），PICO Spatial SDK 6.3.4（Kotlin Spatial Compose），眼手输入（头部准星瞄准 + 裸手捏合）为主，手柄与物理键盘为等价通道。
> 新建产品仓：`/Users/ln/Developer/Personal/tracespace-xr`；GitHub：`https://github.com/Boulea7/tracespace-xr`；包名 `io.github.boulea7.tracespace`；桌面标签：**空间描图台**（品牌名 TraceSpace）。
> 开源许可：产品代码与原创素材 **Apache-2.0**；vendored 的 tracing-table / spatial-measure 标定内核保持 **MIT** 快照与版权声明（见第 16 节）。
> 参赛节点：PICO Space Program 中国区提交截止 **2026-12-19 09:00（UTC+8）**。MVP 按 10 个冲刺日（Day1–Day10，2026-12-05 → 12-14）加 3 天缓冲倒排。
> 基线：MIT 示例 `pico-space-pro-kit/examples/tracing-table`（包 `dev.spacepro.tracing`，versionName 0.1.1 / versionCode 2，已通过 JVM 几何测试与 Space Pro 后台设备测试）与 `examples/spatial-measure/.../Geometry.kt`（有界射线求交）。本仓**复制冻结快照**，不直接修改 Codex 主工作树（BOARD 分工）。

---

## 1. 产品定义

### 1.1 一句话

TraceSpace 是一个**离线可用的 MR 空间临摹 / 墙绘起型投影台**：用户用 GazeDrop 或系统文件选择把参考图（或直接选用内置 16 张原创线稿）送进头显，打印一张 100 mm 校准格，用「三点取角 + 打印格比对」把参考图精确叠加到真实纸面、画板或墙面上；随后调节透明度、大小、旋转、线稿颜色与线稿增强，锁定后沿投影线条在纸上落笔；标定结果可保存、可在锚点有效时恢复，锚点移动或丢失时明确提示重新标定——**永远不显示错位的叠加**。

它解决品类第一差评簇「标定漂移、重启锚点重置、纸被碰动后无法重新对齐」与第二痛点「自定义图片导入摩擦 / 订阅墙」。

### 1.2 它替换什么（仅功能对标，不使用对方任何资产）

对标 PICO 中国区商店三个直接付费品与国际四个验证过品类的产品。下表只归纳**功能与口碑事实**，不复制其名称、图标、截图、文案、素材或代码；TraceSpace 不使用任何对标应用的中文名、包名、商店截图与宣传语（IP 红线见 15-R5）。

| 对标产品（调研事实，2026-12-04 核验） | 其功能形态与用户痛点 | TraceSpace 的硬性功能对策 |
| --- | --- | --- |
| 金冉画板（PICO 国区，买断 ¥69.9，2026-09-10 上架 v0.2.0，0 评分 0 评论） | 画板临摹投影；仅约 20 张内置图；云图库出现蜡笔小新、史迪奇（Stitch）、狐尼克（Nick Wilde）等疑似未授权角色线稿 | 内置 16 张**全部原创**线稿（植物/动物/风景/器物/纹样/趣味），许可台账逐张登记；用户图片完全本地、不上云；开源免费 |
| 墙绘投影（PICO 国区，¥29.9，2026-11-12 v1.0.2，0 评） | 墙面投影起型；商店文案仅一句话、无教程、无口碑 | 三点标定同时适用于纸面与墙面（同一平面链路，边距 2 cm–3 m）；内置中英分步引导、可打印校准格与精度自检方法；墙绘曲面 warp 列二期，MVP 不夸大 |
| 铅笔 Pencil（PICO 国区 ¥34.9，2026-12-01 上架仅 3 天；Quest 成熟产品 Pencil! 4.5/96 评、80+ 课程；包体 1.71 GB、仅 Space Pro） | 成熟临摹 + 课程 DLC（$4.99）；英文移植；UploadVR 实测纸或手柄被碰动后「轮廓几乎无法重新对齐」；浏览器/USB 导图头疼 | 标定失效语义 + 锚点 profile 保存/恢复 + 移动即提示重标；GazeDrop 局域网投图与 SAF/U 盘/分享 Intent 三条选图通道；APK 目标 < 80 MB、arm64-only、无课程大包 |
| Sketchar VR（3.0/250 评，37% 一星） | 功能全但把自定义上传锁进 $79.99/年订阅；承认重启锚点重置 | 自定义图片**永久免费**、无账号无内购；标定 profile 持久化与恢复；Apache-2.0 开源 |
| Stencil VR（3.7/244 评） | 模板/ stencil 投影；2026-10 才加 Tag-Based Anchoring；此前漂移差评 | MVP 用三点 + 打印校准格的显式标定（不依赖未普及的标记）；二期引入 AprilTag/ZXing 打印标记做自动重定位（许可已预核） |
| Contour（2.8/138 评，迭代 20 版仍低分） | 轮廓投影；标定与对齐体验反复返工 | 复用仓内已带 JVM 几何测试与设备测试的标定内核；把「失效清除、覆盖校验、1 mm 基准漂移」做成不可关闭的正确性门禁 |
| 需求侧硬证据 | PICO 论坛帖 `7601342289693540362`（2026-02-05《轮廓画图》求墙绘起型软件，官方只推荐 MultiBrush，4 月追问「不能透视和图片同时满足」）、`7602957957400428580`（《PiCo4有支持VR画墙绘的软件不？》多条期待延续至 2026-04）；B 站墙绘投影教程 `BV143AMzZEWW` 评论区多人求软件；Jazza 横评 45.8 万播放 | 本产品即对该未被满足需求的原生回答；参赛视频前 15 秒展示「A4 纸三角标定 → 原创银杏线稿精确叠加 → 落笔」闭环 |

**功能等价清单（评委可对照付费品逐项验证）**：参考图选择（内置库 + 本地文件 + U 盘 + 分享接收 + GazeDrop 收件）、真实平面标定（三点）、打印校准格、透明度/大小/旋转（1° 微调、保持比例）、线稿着色与线稿增强、隐藏参考图查看笔迹、锁定、重新标定、锚点保存与恢复、标定失效提示、中英双语、多窗口（图库窗 + 调整控制台窗 + MR 舞台 HUD）、30 分钟稳定运行。

### 1.3 设计基调

- 延续 tracing-table 已验证的「画室 / 宣纸 + 墨绿」语言：宣纸暖白 `#F7F4EC`、墨色 `#203632`、墨绿主色 Jade `#1B6458`、雾绿玻璃 `#CCDFEAE5`（内核 HUD 已用色值，真机对比度与可读性在 Day9 走查）。
- 与矩阵 WordSpace 的 WhiteGlass / Cloud Crystal 同属一个空间设计体系（大留白、60 dp 热区、渐变反光边、无黑色描边），但 TraceSpace 的材质更像「描图纸 + 木桌」：面板用暖白半透明玻璃，舞台内 HUD 用雾绿玻璃；叠加线稿本身的颜色是用户可选的墨色/靛蓝/朱红/青绿/纸白。
- 少按钮、强状态：标定阶段屏幕上只有「下一步该看哪里」的引导与一个主操作；调整阶段才出现滑块组。所有状态文案是完整句子并进入双语键表，不用 emoji 当图标。
- 反馈克制：hover 零震动；捏合/取点成功给一次短触觉（复用矩阵 `SpatialHapticFeedback`，try/catch 兜底）与轻音效（复用 `SpatialAudioCuePlayer`，资源为自录/CC0 短音或纯代码生成，不引入音频包）。
- 正确性优先于顺滑：任何无法验证几何的时刻，叠加必须隐藏或禁用，而不是显示一个「大概对齐」的图像。

---

## 2. 目标用户与场景

**主要用户**

1. **墙绘 / 文化墙 / 乡村壁画职业与半职业画师**：有真实墙面起型需求，当前靠投影仪 + 手工打格或手机图片比对；需要在 PICO Space Pro 的彩色透视中把线稿按真实尺寸投到墙面，移动后能快速恢复或明确重标。
2. **绘画学习者与临摹爱好者**：在书桌前用纸张/画板临摹，需要可调透明度的描图台（金冉/铅笔类核心人群），每次 20–40 分钟。
3. **PICO Space Pro 早期用户与 Space Program 评委**：在 Shared Space 中并排使用图库窗与调整窗，看重原生 Spatial Compose、眼手交互、多窗口与开源完成度。
4. **矩阵生态用户**：用 GazeDrop 从手机/Mac 投参考图到头显的 GazeDrop 用户；TraceSpace 是 GazeDrop 图片收件的「打开即临摹」下游。
5. **无障碍与长时间佩戴敏感用户**：需要大字号、实底高对比面板、纯手柄/纯键盘路径、可调线稿色与透明度。

**核心场景**

- 桌面临摹（主场景，参赛演示路径）：打印 100 mm 银杏校准格（或直接用任意 A4 纸三个角）→ 头显中选内置银杏线稿 → 三点标定 → 透明度 62%、墨色 → 沿投影用铅笔在纸上描 → 点「隐藏参考图」检查笔迹 → 继续。
- 手机找图 → GazeDrop 投送：手机/Mac 上找到参考线稿，经 GazeDrop 发到头显，接收保存到 `Downloads/GazeDrop` → TraceSpace 图库「GazeDrop 收件」入口（SAF 定位该目录）或系统分享「用空间描图台打开」→ 复制进应用私有图库 → 标定。
- 墙面起型（同链路）：在墙面贴/投影校准标记或直接取墙面矩形的三个角（两点为水平边 2 cm–3 m），标定后把大图按真实米制尺寸叠加；MVP 支持平面墙面与缩放，不做曲面校正。
- 多窗精调：W1 图库窗停在左侧选图/看校准说明，W2 调整控制台停在右侧拖滑块、换线稿色、锁定；MR 舞台内相机锚定 HUD 保留标定步骤与高频操作。
- 中断恢复：临摹中摘下头显/离开 → 回来后若平面锚点仍在且基准未动，自动恢复标定与全部调整；若纸被移动或平面丢失，明确提示「原平面已移动，请重新取点」，不残留错位图。
- 无网络环境（宿舍、赛场、离线评审）：内置 16 张线稿、校准页生成、全部标定与调整可用；Manifest 无 `INTERNET`。

**非目标（MVP 不服务，不得留半成品入口）**：曲面墙 / 不规则表面 warp 透视矫正；AprilTag/二维码标记自动重定位（二期增强）；OpenCV 边缘检测与图片矢量化导出；课程 / 视频教学 / 语音讲解（二期可联动 HoloVoice）；云图库、账号、订阅、付费内容包；多人协作临摹；笔迹绘制与作品导出（MVP 中用户在真实纸上落笔，App 不采集笔迹）；Full Space 独占沉浸（本产品是 Shared Space 空间应用 + Mixed 透视 Stage）。

---

## 3. 调研依据与关键技术决策

### 3.1 赛事硬约束（来自 `docs/research/claude-sweep/pico-contests.md` 与规则 PDF）

- 中国区截止 **2026-12-19 09:00（UTC+8）**；提交须关联 GitHub 仓库并填写**参赛版本 Commit ID**；私有库可配只读 Deploy Key，不强制开源。
- 六条准入门槛：可安装/启动/退出/恢复；核心功能真实可用、能完成主要流程；**连续运行 30 分钟无崩溃、卡死、数据丢失**（短时体验可重复完整流程验证）；无阻断主流程问题；无侵权/隐私风险；材料齐全。
- 评分六维：创新 25、功能设计 25、界面视觉 15、交互体验 15（原文明确「**多窗口是基本要求**」，考察 3D/空间交互、MR、手柄/手势自然度）、完成度 10（**开源、可二次开发额外加分**）、路演 10。
- 素材规格：图标 JPG 1024×1024 ≤4 MB；16:9 海报 2560×1440 与 1:1 海报 1024×1024，JPG ≤5 MB；详情图至少 1 张 2560×1440 ≤5 MB；商店包另需 PXRC-R1001 三层 1024 图标 + SDF 深度掩码与 16 KB 对齐（tracing-table Manifest 已具备 `icon.3d.list` / `icon.sdf.list` meta-data 与 `useLegacyPackaging=false`）。
- 规则允许同一团队多作品提交；TraceSpace 与 WordSpace / FocusSpace / SpatialFiles 组成矩阵，各自独立仓库、独立 Commit、互相导流但无构建依赖。

### 3.2 品类差评收敛 → 本产品的标定正确性原则

国际四个付费品的差评高度收敛在两点，本规格把对策写成可测试的状态机与验收项：

1. **标定漂移 / 锚点重置**（Pencil 实测、Sketchar 重启重置、Stencil 2026-10 才加锚定、Contour 20 版仍 2.8 分）。对策不是「更炫的跟踪」，而是基线内核已实现的严格失效语义：
   - 头部姿态超过 **300 ms** 无新样本 → 取点不可用（`isFreshPose`）；
   - 平面锚点被移除 → 清除标定并提示「原平面已丢失，请重新取点」；
   - 锚点基准点相对固定基线变动超过 **1 mm**（`surfaceMoved`，逐分量 `distanceMeters !in 0..0.001`）→ 判定平面位置更新，清除标定；
   - 已选标定点不再被当前索引三角形覆盖（`coversPoint`，法向 5 mm 偏移射线 + 1 mm 容差）→ 失效；
   - 两条边长度限制 **2 cm–3 m**；第二点相对第一点的顶边偏斜 `|skew| > span × 0.42` 判为选错角（「请对准左下角，让两条纸边接近直角」）。
   - 产品化新增：**已完成标定后，短暂头姿中断不清除世界坐标 frame**（叠加实体锚在 Stage 世界坐标，不随头姿变化），进入 `RECOVERING` 状态并隐藏准星；只有平面锚点健康事件或超过宽限的跟踪丢失才失效。跨会话用锚点局部坐标 profile 做 best-effort 恢复（§6.7）。
   - 不可妥协原则：**叠加只在 frame 有效且几何校验通过时 enabled**；任何异常路径 `paper.enabled = false`（内核 `TraceStage.fail` 已如此）。
2. **图片导入摩擦与订阅墙**（Pencil 浏览器/USB 导图、Sketchar 自定义上传 $79.99/年）。对策：SAF `ACTION_OPEN_DOCUMENT`（含 U 盘/文档提供方）、`ACTION_VIEW`/`ACTION_SEND` 分享接收（Manifest intent-filter 已就绪）、GazeDrop `Downloads/GazeDrop` 收件目录入口（`EXTRA_INITIAL_URI` 定位）、导入即复制到应用私有目录自持；全部免费、离线、无权限膨胀。

### 3.3 基线内核已验证能力（复制清单，Day1 冻结）

来源：`/Users/ln/Developer/Personal/pico-space-pro-kit/examples/tracing-table/`（MIT，Copyright (c) 2026 Boulea7）与 `.../examples/spatial-measure/app/src/main/kotlin/dev/spacepro/measure/Geometry.kt`。

| 内核文件 | 已实现且有测试/设备证据的能力 | TraceSpace 产品化动作 |
| --- | --- | --- |
| `TraceGeometry.kt`（`PaperFrame` / `PaperRegistration` / 常量 / `V3` 算子） | 三点标定状态机、2 cm–3 m 边限、42% 直角容差、frame 中心/基向量/法线 | 原样保留为 kernel；新增 profile 编解码与恢复工厂（最小扩展） |
| `TraceTracking.kt` | `PlaneTrackingManager` 订阅/启动/快照（3.5 s `loadAllAnchors` + 变更竞争处理）、`HMDTrackingProvider` 50 ms 轮询、进程级 provider Mutex、索引三角形构建、`nearestSurfaceHit(..., 8f)`、1 mm 漂移/覆盖失效、权限与 LinkageError 错误映射 | 保留；标定完成后的头姿 stale 处理改为 RECOVERING 宽限（§6.7）；增加恢复入口 |
| `TraceScene.kt` | `SpatialView` + 三个 `AttachmentPanel`（paper 0.5 m 基准、controls、reticle 0.12 m）；ECS Entity/AnchorEntity 相机锚定 HUD（offset `(0,-0.31,-1.35)`，失败回退固定）；`paperTransform`（法线抬升 1 mm、按 frame 缩放）；`fittedPixelMeters` 旋转包围盒拟合；`TraceStage.close()` 完整拆树 | 保留渲染内核；PaperImage 绘制接入线稿着色/增强 ColorMatrix；HUD 内容换成产品版 |
| `TraceReticle.kt` | 开口准星：8 mm 目标刻线、120 mm 面板放大、深色外缘+白色内芯、中心留 ≥3.6 mm 直径；亮/暗底像素设备测试 | 原样保留；准星颜色随线稿色? 不——准星保持高对比双色，不随主题变 |
| `ReferenceImage.kt` | `ImageDecoder` 解码（长边 ≤2048、软件分配、sRGB）、DISPLAY_NAME 清洗（去控制字符、≤160）、仅 content scheme、持久 URI 授权与旧授权释放、generation 取消、错误态 | 产品化：导入时复制字节到 `files/tracespace/references/`；图库索引；缩略图 |
| `TraceControls.kt` | 欢迎页 + HUD：角点引导图、倒计时取点、透明度/大小/旋转三段滑块（60 dp 最小高、±1 步进）、隐藏/重标/退出、Jade/Frost 令牌、60 dp 按钮、liveRegion | 拆为可复用控件；全部硬编码中文移入双语 `TraceCopy` 表；新增线稿色/增强/锁定；W2 控制台复用同一组控件 |
| `TracingApp.kt` | Application `launch { DefaultWindowContainer { ReferenceDesk } ; Stage(id="TracePaperStage", immersion=Immersion(0,0,100)) }`；权限请求与设置跳转；`openStage(StageStyle.Mixed, UpperLimbRenderMode.Default)`；生命周期 RESUMED 驱动 tracker；3 秒倒计时自动取点；BackHandler 关 Stage | 包名/类名重构；接入应用级 `TraceSessionController`；新增 W2 `WindowContainer`；按键等价通道 |
| `AndroidManifest.xml` | 仅 `com.picovr.permission.SPATIAL_DATA`；VIEW/SEND image/*；`pico.spatial.use_experimental_api=1`；R1001 图标 meta；MainPlanarWindow 680×480 dp Planar；`enableOnBackInvokedCallback`；`allowBackup=false`；configChanges 全 | 改包名与标签；主窗默认尺寸调为 1080×720 dp；新增 W2 容器声明（代码 DSL） |
| `calibration/ginkgo.svg` + `res/drawable/calibration_leaf.xml` | 100 mm×100 mm 原创银杏校准图（四角 L 形标记 + 中心十字 + 银杏线稿） | 作为内置线稿 `leaf-ginkgo` 与校准页核心；新增 A4 校准格生成器 |
| 测试 | `TraceGeometryTest`、`TraceReticleTest`、`TraceSceneGeometryTest`（JVM）；`TracingDeviceTest` + `QuietTestRunner`（设备，不启动空间窗口/传感器） | 全部随 vendoring 保留并在新仓跑绿；新增 §13 测试 |

构建基线（`gradle/libs.versions.toml`）：AGP 8.13.2、Kotlin 2.1.20（含 Compose Compiler 插件）、core-ktx 1.13.0、activity-compose 1.10.1、appcompat 1.6.1、annotation 1.7.0、**PICO Spatial BOM 6.3.4**（core/foundation/ui.platform/ui.foundation/ui.design/ui.sense/ui.tracking）；`compileSdk=minSdk=targetSdk=35`；`arm64-v8a`；`noCompress += .bundle/.glb/.ktx/.usdz`；`jniLibs.useLegacyPackaging=false`；仓库含 `https://artifact.bytedance.com/repository/Volcengine`（PICO 制品镜像）；配置排除上游 `androidx.compose.ui:ui/ui-graphics/ui-text` 与 `androidx.compose.foundation:foundation` 以免与 Spatial UI 冲突。

### 3.4 技术栈选型：Kotlin + PICO Spatial SDK 6.3.4 Compose（选定），不选 WebSpatial

| 维度 | Kotlin Spatial Compose 6.3.4（选定） | WebSpatial React（`examples/webspatial-react` 路线） |
| --- | --- | --- |
| 标定内核复用 | 三点标定、平面三角形、HMD 射线、ECS AttachmentPanel、准星绘制全部是 Kotlin + `com.pico.spatial.sense/tracking/core` API，可直接 vendoring 并保留 JVM 测试 | Web 栈无法直接调用 `PlaneTrackingManager` / `HMDTrackingProvider` / `AnchorEntity` / `AttachmentPanel`；WebXR 设备 API 在 PICO OS 6 上的平面/锚点能力与毫米级标定链路不对等，需重写且失去现有测试 |
| 渲染精度 | `android.graphics.Canvas` + `ColorMatrix` 在世界锚定透明面板上逐像素控制；1 mm 抬升、米制缩放、旋转包围盒拟合已真机/离屏验证 | WebGL/Canvas 2D 可做叠加，但与系统平面锚点的坐标桥接、面板世界变换需自建，精度风险高 |
| 多窗与输入 | `DefaultWindowContainer` + 独立 `WindowContainer` + `Stage` + `Subwindow` 均为 SDK 6.3.4 原生 DSL，矩阵 WordSpace/FocusSpace/SpatialFiles 共用壳与令牌 | WebSpatial 多窗模型不同；眼手/手柄事件经 Web 抽象层，60 dp 热区与 CE 规则虽有 lint 覆盖，但标定主流程不占优 |
| 团队与工期 | 10–15 人日估算建立在「复制内核 + 产品化」上；Day1 即可 assembleDebug | 等于重写标定内核 + 新技术栈验证，10 天冲刺不可行 |
| 许可与分发 | 依赖面全宽松（AndroidX/Kotlin/Apache）+ PICO 专有 SDK（平台必需，不入库二进制） | 需 Node/npm 依赖链，许可台账更长；PICO 全球赛区 Web 栈可投但中国区 Spatial 赛道原生 Kotlin 更契合 |
| 何时 reconsider | — | 若二期做「浏览器里选图直接投到头显标定」的 Web 伴侣页，可用 WebSpatial/普通网页做**选图与校准页分享**外围，不碰标定内核 |

结论：**TraceSpace 主仓为原生 Kotlin Spatial Compose**；Web 仅可能用于赛后的校准页打印说明落地页，不进入参赛 MVP。

---

## 4. 范围：MVP（v1.0 参赛版）与后续

### 4.1 MVP 必须交付（2026-12-19 提交锁定）

1. 新建公开仓 `tracespace-xr`，`namespace/applicationId = io.github.boulea7.tracespace`，Kotlin 2.1.20 + AGP 8.13.2 + JDK 21 + Android SDK 35 + Gradle wrapper；Space Pro（PICO OS 6）可安装、启动、退出、恢复；`arm64-v8a`、16 KB 对齐、R1001 三层图标。
2. Vendoring 标定内核冻结快照（`dev.spacepro.tracing.kernel` 与 `dev.spacepro.measure` 包保留），附 `THIRD_PARTY_NOTICES.md` 与 `third_party/tracing-kernel/LICENSE-MIT`（Copyright (c) 2026 Boulea7）；既有 3 个 JVM 测试类 + 设备测试在新仓全绿。
3. 应用级 `TraceSessionController`（单例，`StateFlow<TraceSessionState>`）统一持有图库、设置、当前参考、调整参数、标定状态与 profile；W1/W2/Stage 收集同一实例，禁止各 Composable 自建控制器。
4. **图库台 W1**（主 Planar 窗口，默认 1080×720 dp，可缩放）：内置线稿库网格（16 张原创，缩略图 + 中英文名 + 分类 + 原创许可标记）、「从文件选择」（SAF `image/*`，含 U 盘）、「GazeDrop 收件箱」（SAF 初始定位 `Download/GazeDrop`）、「校准页」入口、最近使用、当前参考卡与「开始标定」主按钮、语言切换、设置入口。
5. **选图闭环**：SAF 选图 / `ACTION_VIEW` / `ACTION_SEND` / GazeDrop 目录 / 内置库；`ImageDecoder` 解码（长边 ≤2048、sRGB、软件分配）；导入图片复制到 `files/tracespace/references/<id>.<ext>` 自持；缩略图 ≤320 px 内存缓存；不可读文件有明确错误态且不影响当前参考。
6. **校准页 S2**：应用内生成 A4 300 dpi 校准格 PNG（100 mm×100 mm 参考方框、四角 L 标记即三个取点角、10 mm 网格、0–100 mm 刻度、中心十字），通过 FileProvider + `ACTION_SEND` 分享（可经 GazeDrop 发到电脑打印）；仓内附矢量源 `artwork/calibration/calibration-sheet-a4.svg`；中英打印说明（100% 缩放、关闭「适应页面」、用尺核对 100 mm、取框的左上/右上/左下三角）。
7. **三点标定 S3**：进入 Mixed Stage → 空间数据权限（运行时申请，拒绝引导系统设置）→ 平面跟踪启动与状态文案 → 开口准星（头部前向射线 + 索引三角形求交，8 m 有界）→ 三步取角（左上/右上/左下），支持「倒计时 3 秒自动取点」（基线主路径）与「头瞄对准后手柄扳机/键盘 Space 立即取点」；每步错误文案精确（无表面/跨平面/间距 2 cm–3 m/直角偏斜/高度）；成功触觉 + 轻音 + 角点标记。
8. **叠加调整 S4**：透明度 0–100%（默认 62%）、大小 25–200%（默认 100%，保持比例）、旋转 −180°…180°（默认 0，滑块 + ±1° 按钮 + 键盘方向键）；线稿色 5 色（墨黑 `#1F2A28`、靛蓝 `#1F3A8A`、朱红 `#B3342A`、青绿 `#1B6458`、纸白 `#F5F2E9`）；线稿增强开关（亮度阈值化 + 对比度曲线，纯函数可测）；显示/隐藏参考图；锁定（锁定后变换控件与重标禁用，仅保留隐藏/退出/解锁）；重新标定（二次确认）。
9. **锚点保存与恢复 S5**：标定完成写 `profiles.json`（referenceId、anchorUUID、三点在锚点局部坐标系坐标、frame 宽高/朝向、调整参数、时间戳、内核基线）；同会话头姿短暂中断进入 RECOVERING 不丢 frame；重进 Stage 或重启 App 后，若同 UUID 锚点存在、基准位移 ≤1 mm、三点仍被三角形覆盖，则自动恢复并显示「已恢复上次标定」；否则显示失效原因并引导重新三点标定；kill 进程后数据不丢。
10. **独立第二窗口 W2「调整控制台」**（固定 id `tracespace_console` 的 `WindowContainer`，默认 620×720 dp）：完整调整控件 + 标定状态卡（状态/锚点/精度自检提示）+ 锁定/隐藏/重标/进入舞台；与 W1、Stage 实时同步；反复开关 ≥30 次无重复容器、无泄漏。
11. **Stage 内 HUD**（相机锚定 AttachmentPanel，556 dp 宽）：标定步骤引导 + 角点图 + 状态 live region + 倒计时/取点/重标/退出；标定后为精简调整（透明度快捷滑块、线稿色、隐藏、锁定、退出）；所有控件 ≥60 dp。
12. **全 UI 简中（默认）/ English 双语**：采用矩阵 `controller-tracker-harness` 已验证的 Kotlin `TraceCopy` 字符串表 + `AppLanguage.ZH_CN/EN` + `TraceI18n.copyFor(language)` 即时切换（**不**用资源 locale 重建 Activity，避免 Stage/tracker 被重建）；启动器 `app_name` 走 `values/strings.xml`（中文默认）与 `values-en/strings.xml`；语言选择持久化；键齐全性由编译期数据类 + 测试保证。
13. **16 张原创线稿库**：矢量源 SVG 入 `artwork/lineart/`，Android VectorDrawable 入 `res/drawable/line_*.xml`，运行时渲染为位图供叠加；`assets/lineart/catalog.json` 登记 id/中英文名/分类/建议尺寸/许可；CI 校验 16 条与资源存在；`assets/lineart/LICENSES.md` 逐张声明「本项目原创，Apache-2.0」。清单见 §7.6。
14. **视觉与无障碍**：Jade/Frost/宣纸令牌扩展为 `TraceTokens`；无 `#000` 实色边框（grep 门禁）；文字对比 ≥4.5:1；热区 ≥60 dp、间距 ≥16 dp、破坏性操作间隔 ≥24 dp；设置提供「实底面板」（减少透明度）、「大字号」（标准/大两档）、「减少动效」；所有可点元素有 contentDescription；纯键盘可完成选图→标定→调整全流程。
15. **持久化**：`files/tracespace/` 下 `settings.json`、`library.json`、`profiles.json`（org.json，tmp+rename 原子写 + `.bak`，`schemaVersion=1`，损坏隔离与回退）；导入图片文件；缩略图缓存目录。
16. **30 分钟 soak 证据**：按 §12 脚本在 Space Pro 真机执行并留报告（0 崩溃/ANR、内存稳态、帧率、热、数据一致、窗口泄漏、标定精度实测）。
17. **测试与门禁**：`./gradlew testDebugUnitTest` 全绿（内核既有 + 新增 codec/线稿/存储/状态/目录/i18n 测试）；`assembleDebug` 与 `assembleDebugAndroidTest` 通过；`node tools/spatial-lint/cli.mjs --strict`（从 kit 仓路径调用或复制到产品仓 `tools/`）0 error；产品仓自带 `scripts/zero-leak-audit.sh` 与 IP 敏感词 grep 门禁；GitHub Actions 跑 JDK21 单测 + lint。
18. **参赛包**：Apache-2.0 LICENSE、README（构建/安装/测试/标定/参赛说明、第三方许可、PICO SDK 构建前置）、锁定 Commit ID、R1001 图标 1024²、两套海报、≥1 张 2560×1440 详情图、<3 分钟真实实录视频（含标定精度实测片段）、中英简介与 AI 工具使用说明、soak 报告。

### 4.2 明确不做（v1.1+，参赛版不得留半成品入口）

- 曲面墙 / 柱面 warp、透视畸变校正、任意非平面投影。
- AprilTag / ZXing 打印标记自动检测与重定位（二期；依赖许可已预核：AprilTag BSD-2-Clause、ZXing Apache-2.0、OpenCV Apache-2.0，引入时走许可台账与 SHA 固定）。
- 线稿矢量化 / 边缘提取导出 / 笔迹绘制与作品文件导出（MVP 的「作品」是真实纸上的笔迹；可在赛后做「拍照回传 + 描线叠加对比」）。
- 课程库、视频教程、语音引导（二期联动 HoloVoice / 系统 TTS）。
- 云图库、账号、云同步、付费 DLC、内购、排行榜、社交。
- 多人 / 协作 / 共享标定。
- 眼动追踪取点（MVP 瞄准用头部前向射线；眼动仅用于面板 hover，不夸大）。
- 任何网络请求、分析 SDK、崩溃上报 SDK。

---

## 5. 信息架构与多窗计划

### 5.1 空间表面总览

| 表面 | 形态 / id | 尺寸 / 位置 | 角色 | 生命周期 |
| --- | --- | --- | --- | --- |
| **W1 图库台** | 主 Planar `WindowContainer`，Manifest meta id `MainPlanarWindow`，style=1 Form.Planar | 默认 1080×720 dp（Manifest defaultsize 改值），用户可缩放/移动；首开距人约 1.5–2 m | 选图、线稿库、校准页、设置、语言；应用入口 | 进程级，Launcher 启动即建；Back 在根页 = 退出应用（系统主键行为） |
| **W2 调整控制台** | 独立第二 `WindowContainer`，id `tracespace_console`，`WindowContainerSize(620.dp, 720.dp, 480.dp)` | Shared Space 中可拖到 W1 右侧；固定 id 路由打开 | 标定状态 + 全部调整控件 + 锁定/隐藏/重标/进入舞台 | 由 W1「打开调整窗」或 Stage HUD「精调」打开；可独立关闭；反复开关幂等 |
| **S1 MR 临摹舞台** | `Stage(id="TracePaperStage", immersion=Immersion(0,0,100))`，`StageStyle.Mixed` | 彩色透视；世界坐标中纸面面板按标定 frame 放置（0.5 m 基准 AttachmentPanel 缩放）；HUD 为相机锚定 AttachmentPanel（offset `(0,-0.31,-1.35)` m）；准星 0.12 m 面板 | 三点标定、准星、叠加渲染、Stage 内精简 HUD | 从 W1「开始标定」经权限检查后 `navigator.openStage`；Back/退出 `closeStage`；失败回 W1 并报状态 |
| 校准页（W1 内路由） | W1 内全屏 Composable 路由（非新窗口） | 1080×720 | 校准格预览、打印/分享、步骤说明 | W1 内导航，Back 回图库 |
| 设置（W1 内路由） | W1 内路由 | 同上 | 语言、默认值、无障碍、关于/许可 | 同上 |

> 多窗口红线由 **W1 + W2 两个独立 Planar 窗口**满足（评委可在 Shared Space 同时看到图库与调整台并操作）；S1 是 MR 核心舞台而非普通窗口。W2 与 S1 在 Mixed Stage 打开时的同屏可见性以 Space Pro 真机 SDK 6.3.4 行为为准（Day6 联调验证并回写本文）；即使 Stage 切换后 W2 被系统暂存，W2 在进入 Stage 前与退出后均完整可用，且 Stage 内 HUD 提供等价高频操作，主流程不依赖三表面同屏。

### 5.2 W1 图库台信息架构

顶部栏：品牌「TraceSpace 空间描图台」+ 语言切换（中/EN）+ 「调整窗」开关按钮（显示 W2 状态点）。
主体（`LazyVerticalGrid`，列数按宽度 2–4 自适应，`key={it.id}`）：

- 第一区「原创线稿库 · 16」：卡片为线稿缩略图（VectorDrawable 渲染位图或直接 `Image` + vector）、中文名/English、分类标签；选中态 Jade 描边 + 勾选；点击即设为当前参考并在底部参考卡显示。
- 第二区「我的参考」：导入的图片卡片（缩略图 + 文件名 + 来源标记 `SAF` / `GazeDrop` / `分享` / `U盘` + 导入时间）；长按或卡片菜单提供「移除」（删私有副本与索引，不删用户原文件）。
- 来源动作行（大按钮，≥60 dp）：「选择图片文件」（SAF）、「GazeDrop 收件箱」（SAF + `EXTRA_INITIAL_URI`）、「打印校准格」（进 S2）。
- 底部当前参考条：缩略图 + 名称 + 尺寸（像素）+ 「开始标定」主按钮（Jade）；若当前参考已有保存 profile，按钮文案变为「继续标定 / 恢复上次标定」并显示锚点状态。
- 空态：内置库永远存在，故无全空；导入区为空时显示引导插画（原创矢量）与「用 GazeDrop 从手机投图，或点选择文件」。

导航不使用双 TabBar（避免 CE-012 重复导航）：图库为根，校准页/设置为顶部图标进入的二级路由，Back 按路由栈返回。

### 5.3 W2 调整控制台

- 顶部状态卡：标定状态徽标（`未标定` / `标定中 1/3…` / `已标定·有效` / `恢复中` / `已失效`）+ 锚点来源（本次三点 / 已恢复）+ 精度自检提示（「用尺核对 100 mm 方框边中点」）。
- 参考信息：当前图名 + 「更换图片」（回 W1 选图；换图不丢标定 frame，叠加按新图适配同一矩形）。
- 调整组（与 Stage HUD 同一 `AdjustmentPanel` Composable，参数来自 Controller）：透明度滑块 0–100%（显示「不透明度」）、大小 25–200%、旋转 −180…180°；每组 `−` / 数值 / 滑块 / `＋`，滑块高 ≥60 dp。
- 线稿组：5 个色板按钮（选中态 ring + contentDescription 含颜色名）+「线稿增强」开关 + 增强强度滑块（开启时可用，0–100）。
- 动作组：「隐藏/显示参考图」（主按钮）、「锁定/解锁」、「重新标定」（点击后进入 3 秒确认态「再点一次清除当前标定」）、「进入/返回临摹舞台」。
- 无障碍：实底面板开关跟随设置；大字号下控件纵向堆叠不截断；所有滑块有 semantics 与键盘方向键支持。

### 5.4 S1 舞台内布局（沿用内核三 Panel）

- **PaperId 面板**（世界锚定）：透明 `AttachmentPanel`，内容为 `PaperImage`（位图 + 透明度 + ColorMatrix 着色/增强 + 米制变换）；未标定/不可绘时 `enabled=false`。
- **ReticleId 面板**（世界、跟随头部命中点）：`TraceReticle` 开口准星；仅在 `frame==null && aim!=null && 跟踪新鲜` 时 enabled；`enableSpatialHittestProvider(false)` 确保准星不抢射线。
- **ControlsId 面板**（相机锚定 `(0,-0.31,-1.35)`，556 dp 宽、最高 400 dp 可滚动；相机锚定失败回退 Stage 固定坐标）：标定阶段显示 `TraceCalibrationHud`（步骤、角点图、状态、倒计时、取点/重取/退出）；标定后显示 `TraceAdjustHud`（精简调整 + 隐藏/锁定/退出）。
- 系统返回 / 手柄 B / 键盘 Esc：关闭 Stage 回 W1（`BackHandler(onBack = onClose)` + `OnBackInvokedCallback` 模板模式）；Stage 关闭时 `TraceStage.close()` 拆实体、停跟踪协程、释放面板引用。

### 5.5 状态共享与窗口生命周期

```
TraceApplication (Application)
  └─ TraceSessionController (app 单例, SupervisorJob + Main.immediate)
       ├─ LibraryRepository   (library.json + references/ 图片副本 + 缩略图)
       ├─ TraceStore         (settings.json / profiles.json, 原子写+bak)
       ├─ TraceI18n         (language StateFlow, TraceCopy)
       └─ SessionState       (reference, adjustments, calibrationStatus, profile)
W1 ReferenceDesk (DefaultWindowContainer)  ── collect SessionState / 发 intent
W2 AdjustConsole (WindowContainer id=tracespace_console) ── collect / 发 intent
S1 PaperStage (Stage)
  └─ TraceStageRuntime (remember(reference.id)) 持有 TraceTracking + 恢复逻辑
       └─ 每 50ms 跟踪循环 → 更新 aim/marks/message → 渲染与 HUD
       └─ 标定完成 → controller.saveProfile(...)
       └─ 失效事件 → controller.onCalibrationInvalid(reason)
```

- W2 开关：Application `launch { DefaultWindowContainer { W1() }; WindowContainer(id="tracespace_console", ...) { W2() }; Stage(...) { S1() } }` 中 W2 容器是否默认创建由 SDK DSL 语义决定；实现以 `LocalSpatialNavigator`/场景路由按需打开固定 id 容器（与 `spatial-compose-kotlin` 示例 secondary WindowContainer 模式一致），**禁止在 Composable 中每次点击 new 容器**；soak 中开关 30 次后用 `dumpsys activity activities` / `dumpsys window` 核对窗口数恒定。
- 语言切换只改 `TraceI18n.language` StateFlow，所有 `TraceCopy` 读取处重组；不调用 `AppCompatDelegate.setApplicationLocales`、不重建 Activity、不重启 Stage（这是选 Kotlin 字符串表而非资源 locale 的关键原因）。
- Stage 因生命周期 STOPPED（摘下/切走）时：内核现有逻辑 `tracker.reset()` 会清 marks；产品改为：STOP 时暂停跟踪循环（`LaunchedEffect(active)` 取消 `tracker.run()`）并保留 controller 中的 profile/状态；RESUME 时重新 `run()` 并先走恢复校验（§6.7），不直接清空已完成 frame。

---

## 6. 屏幕清单与眼手交互流程

### 6.1 主流程总览（评审 3 分钟可走完）

```
启动 W1（中文图库，默认选中银杏）
  →（可选）换图：SAF / GazeDrop / 分享
  →（可选）校准页：生成并分享/打印 100mm 校准格
  → 点「开始标定」→ 权限（首次）→ 进入 Mixed Stage
  → 缓慢环顾识别平面 → 准星对准纸左上 → 捏合 HUD「倒计时取点」后 3 秒转头保持（或手柄扳机/空格立即取点）
  → 右上 → 左下（每步即时校验与文案）
  → 叠加出现（默认 62% 透明度墨绿? 不——默认线稿色墨黑）→ 调整透明度/大小/旋转/颜色/增强
  → 锁定 → 隐藏参考图 → 在真实纸上落笔 → 显示参考图继续
  → 退出 Stage 回 W1；profile 已保存
  →（重进）锚点有效自动恢复；移动/丢失则提示重标
```

### 6.2 S0 启动与权限

1. 冷启动：`TraceApplication.onCreate` 初始化 Controller（加载 settings/library/profiles，IO 线程）；`launch` 建 W1；W1 首帧显示内置银杏缩略图（内置 VectorDrawable 同步可渲染，不依赖存储加载）。
2. 首次点「开始标定」：检查 `com.picovr.permission.SPATIAL_DATA`；未授予则弹系统权限请求（`ActivityResultContracts.RequestPermission`），说明文案「用于识别纸面/墙面的平面与头部位置，图片不出头显」；授予 → `openStage`；拒绝 → W1 内反馈条 + 「打开系统设置」按钮（`ACTION_APPLICATION_DETAILS_SETTINGS`），不进入 Stage。
3. 权限已授予但 SDK 抛 `SecurityException` → Stage 内状态「需要空间数据权限」；`LinkageError` → 「当前系统未提供空间跟踪」（设备不支持）；`RuntimeException` → 「空间跟踪暂不可用，请重试」。
4. 无任何其他运行时权限：不申请相机（透视由系统 VST 合成，App 不取相机帧）、麦克风、存储（SAF 授权 + 私有目录）、位置。

### 6.3 S1 图库台交互（眼手）

- 注视线稿卡片：系统施加 hover 高亮；卡片整体是可高亮包含形状（`spatialHitTarget()` / 标准 Spatial `Button`/可点 Modifier 带 ≥60 dp 热区）；捏合确认选中，一次短触觉。
- 网格滚动：注视滚动条/在面板上用手柄射线拖拽或裸手捏合拖拽滚动；`LazyVerticalGrid` 复用；滚轮/键盘 PageUp/Down 等价。
- 「选择图片文件」：捏合 → 系统 SAF（`OpenDocument(arrayOf("image/*"))`）；返回后 IO 解码 + 复制 + 入库，W1 显示进度（busy 态按钮禁用）；失败显示 `image_unreadable` 文案并保留当前图。
- 「GazeDrop 收件箱」：启动 SAF 时带 `EXTRA_INITIAL_URI` = `DocumentsContract.buildTreeDocumentUri("com.android.externalstorage.documents", "primary:Download/GazeDrop")`（若提供方不接受初始 URI 则正常打开，用户手动进入「下载/GazeDrop」）；选中后走同一导入管线；来源标记 `GazeDrop`。
- 外部分享：GazeDrop/系统文件/相册「分享 → 空间描图台」或「打开方式」→ `TracingActivity.onNewIntent/onCreate` 解析 `ACTION_SEND`/`ACTION_VIEW` 的 content URI → Controller.importUri(uri, source=SHARE) → 复制入库并设为当前参考；若 App 未运行，`singleTask` + `onCreate` 处理首次 intent（基线已实现）。
- 语言切换：顶部「EN / 中」按钮，即时全 UI 切换并持久化；不重启。

### 6.4 S2 校准页与打印

- 页面展示校准格预览（按比例 fit）与三段说明：① 打印时选择「实际大小 / 100%」，关闭「适应边框」；② 打印后用尺量方框边长应为 100 mm（误差 >2 mm 请重新打印或在标定后用大小微调补偿）；③ 标定取方框的**左上角、右上角、左下角**三个 L 形角标。
- 「分享校准页 PNG」：IO 线程用 `CalibrationSheetRenderer` 在 2480×3508（A4 300 dpi）ARGB 位图上绘制（100 mm 方框按 300 dpi = 1181 px 换算、线宽、L 标记、10 mm 网格、刻度、双语小字），压缩 PNG 写入 `cache/calibration/sheet.png`，经 FileProvider（authority `io.github.boulea7.tracespace.fileprovider`）`ACTION_SEND` `image/png`；可在分享面板选 GazeDrop 发到电脑/Mac 打印。位图绘制完立即 `recycle()`。
- 仓内 `artwork/calibration/calibration-sheet-a4.svg` 为矢量母版（与 PNG 同一几何常量，JVM 测试校验 100 mm 对应 viewBox 尺寸）。
- 不强制打印：任意 A4 纸/笔记本的三个角也可标定；校准格是精度自检与可复现手段。

### 6.5 S3 三点标定（核心眼手流程）

**瞄准机制（如实定义）**：准星位置 = 头部前向射线（`hmdPose.rotation × (0,0,-1)`）与已识别平面索引三角形的最近交点（`nearestSurfaceHit(origin, forward, faces, 8f)`），不是眼动视线；准星面板正对当前头部朝向，四条双色刻线围成 8 mm 目标、中心留空 ≥3.6 mm 让纸角透出。面板按钮的 hover 才用系统眼动。这与基线一致，也避免在 VST 下夸大眼动取点精度。

**步骤状态机**（`CalibrationStep`：`AIM_TL → AIM_TR → AIM_BL → DONE`，对应内核 marks 0/1/2/frame）：

1. 进入 Stage：状态「正在启动平面跟踪」→「缓慢环顾，让头显识别纸面或墙面」；房间平面快照与实时更新合并（沿用 `TraceTracking.collectRoom` 的竞争处理）。
2. 命中平面且无取点：准星显示在命中点；状态「看向已识别的纸面或墙面」；HUD 角点图高亮「左上角」；主按钮「倒计时取点」。
3. 取点方式 A（裸手主路径，基线）：注视 HUD「倒计时取点」捏合 → 按钮变为「取消倒计时」，HUD 显示「3 秒后取点」；用户在 3 秒内转头使准星中心对准纸左上 L 角并保持；倒计时到 0 调用 `tracker.mark()`（要求姿态新鲜 ≤300 ms 且有命中）；成功：触觉脉冲 + 轻音 + 角点图第一点变 Jade 实心 + 状态「对准同一平面的右上角」。
4. 取点方式 B（手柄/键盘精确路径）：头瞄对准角点后，按手柄扳机 / `A` 键（`KEYCODE_BUTTON_A`/`KEYCODE_ENTER`）或键盘 `Space` → 直接 `mark()`；该按键在 Stage 窗口获得焦点时由 `TracingActivity.dispatchKeyEvent`/Compose `onKeyEvent` 转发给 runtime；HUD 上该操作有文案提示「对准后按扳机/空格取点」。
5. 第 2 点（右上）：内核校验与第一点同 anchor、间距 2 cm–3 m；失败文案：跨平面「请在同一平面上选角」、间距「两角间距须为 2 厘米至 3 米」；成功进入第 3 点。
6. 第 3 点（左下）：校验顶边偏斜 ≤42% span 与高度 2 cm–3 m；失败「请对准左下角，让两条纸边接近直角」；成功构建 `PaperFrame`（中心、right、up、normal、width、height），叠加面板 enabled 并按 `paperTransform` 放置（法线抬升 1 mm），状态「纸面已定位」，HUD 切调整态；Controller 保存 profile。
7. 任何一步可「重新取点」（`tracker.reset()` 清空 marks 回到第 1 点；倒计时取消）；「退出」关 Stage。
8. 标定中平面失效（锚点移除/移动 >1 mm/覆盖失败）：按 §6.7 状态机处理；若发生在取点中途，清空 marks 并提示原因，引导重新环顾与取点。

**精度自检引导**（标定完成后 HUD/W2 常驻一行）：「用尺核对：叠加方框应与打印 100 mm 框重合；检查四边中点与叶柄。若整体偏大/偏小，用『大小』微调；若边不平行，重新取角。」Day9 真机实测目标见 §11/§12。

### 6.6 S4 临摹调整（眼手 + 多通道）

- 所有调整经 Controller 更新 `Adjustments`（不可变 data class），Stage 的 `PaperImage` 与 W2 控件同源于此；滑块拖动每帧更新 StateFlow，Compose 重组只影响 HUD 与 PaperImage 的绘制参数（位图不重新解码）。
- 透明度：`opacity ∈ [0,1]`，UI 显示不透明度百分比 = `(1-opacity)*100`（沿用基线反向映射，默认 opacity 0.62 → 不透明度 62%）；步进 1%，滑块连续。
- 大小：`scale ∈ [0.25, 2.0]`，作用于 `fittedPixelMeters(...) * scale`；默认 1.0 = 图片按旋转后包围盒适配标定矩形（`fittedPixelMeters` 保证任意旋转下完整落入纸面）。
- 旋转：`rotationDegrees ∈ [-180,180]` 整数；滑块 + `−/＋` 各 1°；键盘左右方向键 ±1°（Shift+方向 ±5° 可选）；旋转中心为图片中心、在纸面坐标系内完成（基线 Canvas 变换顺序已保证）。
- 线稿色：`inkColor: InkColor` 五选一；渲染时对参考位图应用着色：
  - 普通模式：`ColorMatrix` 将位图亮度作为 alpha/明度，把线条染成所选色（保留原图抗锯齿与透明通道）；对已是线稿的内置 SVG 渲染位图效果最佳。
  - 线稿增强：先在 IO 线程对解码位图（长边限制 1600）做一次纯函数像素处理 `LineArtProcessor.enhance(bitmap, strength)`：Rec.601 亮度 `L`，按强度曲线 `a = clamp((255 - L) * (0.6 + strength*0.9) + 阈值项)` 生成「墨色线条 + 透明底」ARGB 位图并缓存（按 referenceId + strength 档位缓存，切换颜色不重新处理）；`strength` 0–100 映射对比度/阈值；处理在 `Dispatchers.IO`，完成后主线程替换；处理中显示轻量进度，不阻塞 HUD。
  - 纸白 `#F5F2E9` 用于深色墙面/暗纸；此时自动建议开启线稿增强与高不透明度。
- 隐藏/显示：`visible` 切换；隐藏时 `PaperImage` 不绘制（面板仍在但透明），用于查看纸上真实笔迹；按钮文案随状态变「隐藏参考图 / 显示参考图」，快捷键 `H`。
- 锁定：`locked=true` 时 W2 与 Stage HUD 的所有变换/颜色/增强/重标控件 `enabled=false`（视觉降透明度但仍可聚焦? 直接禁用并给锁形语义），仅「隐藏/显示」「解锁」「退出」可用；防止临摹中误碰；快捷键 `L` 切换。锁定不影响跟踪与失效检测。
- 重新标定：W2/HUD 点「重新标定」→ 按钮进入 3 秒确认（文案「再点一次确认清除当前标定」，倒计时结束恢复）；确认后 `runtime.recalibrate()`：清 PaperRegistration、删当前 profile、回到 S3 步骤 1；调整参数保留。

### 6.7 S5 锚点保存、恢复与失效状态机

**状态枚举**（`CalibrationStatus`）：`NO_REFERENCE` / `CALIBRATING(step)` / `CALIBRATED` / `RECOVERING` / `INVALID(reason)` / `RESTORED`。

**Profile 数据**（`profiles.json`，按 referenceId 键，MVP 每参考一条最近 profile）：

```json
{
  "schemaVersion": 1,
  "profiles": [
    {
      "referenceId": "leaf-ginkgo",
      "anchorUuid": "…",
      "savedAtEpochMs": 1765000000000,
      "marksLocal": [ {"x":0.0,"y":0.0,"z":0.0}, "…3 点，锚点局部坐标…" ],
      "frame": { "widthM": 0.100, "heightM": 0.100, "yawDeg": 0.0 },
      "basisBaseline": [ {"x":…,"y":…,"z":…}, "…anchor transform 的原点+三轴…" ],
      "adjustments": { "opacity": 0.62, "scale": 1.0, "rotationDeg": 0, "ink": "ink-black", "lineArt": false, "lineArtStrength": 50, "locked": false, "visible": true }
    }
  ]
}
```

- 局部坐标编解码：保存时用 `anchor.transform` 的逆把三个世界 mark 变到锚点局部（`Matrix4` 求逆或用锚点 basis 点积）；恢复时用当前同 UUID anchor 的 transform 把局部点变回世界，重建 `PaperFrame`（复用 `PaperRegistration` 的 frame 构造数学，抽为 `PaperFrame.fromMarks(...)` 纯函数）。`AnchorCodec` 全部为纯 Kotlin 数学 + JSON，配 JVM 往返测试。
- **同会话中断**：头姿样本 >300 ms 不新鲜时，若已有 frame：不清除 frame，状态 → `RECOVERING`，准星隐藏，HUD 状态「头部跟踪中断，正在恢复…」（live region）；姿态恢复且平面健康 → 回 `CALIBRATED`。连续中断 >10 s 或平面 provider 停止 → `INVALID(POSE_LOST)` 并清 frame。
- **平面事件**（沿用内核严格规则，产品不改阈值）：`REMOVED` → `INVALID(ANCHOR_REMOVED)`；anchor basis 相对保存基线任一轴位移 >1 mm → `INVALID(ANCHOR_MOVED)`；恢复的三点不被当前三角形覆盖 → `INVALID(POINTS_NOT_COVERED)`。失效时叠加立即 `enabled=false`，HUD/W2 显示原因与「重新标定」主按钮；profile 保留但标记 `invalidatedAt`，下次进入不自动恢复。
- **跨会话恢复**：Stage 启动且平面 `RUNNING` + 快照加载后，若当前 reference 有 profile：按 `anchorUuid` 在 anchors 中查找；找到且 `surfaceMoved(basisBaseline, currentBasis)==false` 且三点覆盖校验通过 → 直接重建 frame、应用保存的 adjustments、状态 `RESTORED`（提示「已恢复上次标定，如不对请重新标定」）；找不到锚点（系统未持久化该平面或环境变化）或校验失败 → `NO_CALIBRATION` + 引导三点标定，不报错弹窗。
- 数据安全：profile 写入走 `TraceStore` 原子写；`am force-stop`  kill 测试后至少主文件或 `.bak` 完整。

### 6.8 S6 设置页

- 语言：简体中文 / English（即时）。
- 默认调整：默认不透明度（滑块，默认 62%）、默认线稿色（5 色）、默认线稿增强开关与强度——新标定完成时套用。
- 无障碍：实底面板（Reduce Transparency，默认关；开启后所有玻璃面板改不透明暖白 `#FBF8F1` + 实色边）、字号（标准 17 sp 正文 / 大 19 sp 两档，作用于 TraceCopy 文本样式令牌）、减少动效（关闭倒计时以外的过渡/弹簧与 hover 位移）。
- 标定辅助：「显示准星刻线」（默认开）、「取点触觉」（默认开）、「取点音效」（默认开）。
- 关于：版本号、开源许可（Apache-2.0）、第三方组件与许可（PICO Spatial SDK 专有 EULA 说明、AndroidX/Kotlin/MIT 内核、图标许可）、素材原创声明、标定精度说明与反馈入口（无网络，仅显示仓库地址）。

### 6.9 错误与空状态文案原则

所有错误为完整中文句子 + 可执行下一步（沿用内核已有文案风格），双语键表覆盖；典型：`perm_spatial_needed`（需要空间数据权限…）、`stage_open_failed`（无法进入透视空间，请返回 PICO 主界面后重试）、`image_unreadable`（这张图片无法读取，请重新选择本机图片或 U 盘文件）、`picker_unavailable`（系统文件选择器未能打开，可以从文件应用分享一张图片）、`plane_waiting`（缓慢环顾，让头显识别纸面或墙面）、`aim_none`（看向已识别的纸面或墙面）、`mark_not_fresh`（头部跟踪中断，请重新定位）、`edge_range`（两角间距须为 2 厘米至 3 米）、`right_angle`（请对准左下角，让两条纸边接近直角）、`same_plane`（请在同一平面上选角）、`anchor_moved`（原平面位置已移动，请重新取点）、`anchor_removed`（原平面已丢失，请重新取点）、`restore_failed`（上次标定的纸面已变化，请重新标定）。

### 6.10 输入等价映射（三条通道都必须可用）

| 操作 | 裸手眼手 | 手柄 | 物理键盘 |
| --- | --- | --- | --- |
| 面板按钮（选图/滑块/色板/开关/窗口） | 注视 hover + 捏合 | 射线指向 + 扳机 | Tab 焦点 + Enter/Space 激活 |
| 标定取点 | HUD「倒计时取点」捏合后转头保持 3 s | 头瞄角点 + 扳机 / `A` | 头瞄角点 + `Space`/`Enter` |
| 滑块微调 | 注视滑块拖拽/捏合拖动 | 射线拖拽 / 摇杆 | 聚焦后 `←/→`（±1，Shift ±5） |
| 隐藏/显示参考图 | HUD/W2 按钮 | 按钮 | `H` |
| 锁定/解锁 | 按钮 | 按钮 | `L` |
| 重新标定 | 按钮 + 二次确认 | 同 | `R`（同样二次确认） |
| 退出 Stage / 关闭窗口 | 退出按钮 / 系统返回手势 | B 键 / 系统返回 | `Esc` |
| 语言切换 | W1 顶部按钮 | 按钮 | （Tab 到按钮 Enter） |

- hover 零震动；仅取点成功、标定完成、锁定切换给一次 ≤20 ms 短触觉（`Vibrator`/HyperSense 经矩阵封装，不可用则静默）。
- 不做文本输入，故无中文 IME 依赖（与 SpatialFiles 的中文表单问题无关）。

---

## 7. 领域模型与标定数学

### 7.1 标定状态机与常量（内核冻结值，测试锁定）

```
MinEdgeM = 0.02f      // 两边最小 2 cm
MaxEdgeM = 3f         // 最大 3 m（覆盖整面文化墙的局部矩形）
MaxPoseAgeMs = 300L   // 头姿样本最大年龄
DriftToleranceM = 0.001f  // 锚点基准位移 1 mm
SkewRatioLimit = 0.42f    // 顶边偏斜 / 边长
RayLimitM = 8f            // 头部射线求交上限
CoverProbeOffsetM = 0.005f / CoverToleranceM = 0.001f / CoverRayLimitM = 0.010f
OverlayLiftM = 0.001f     // 叠加面板离纸面 1 mm 防 z-fight
PanelSideMeters = 0.5f    // AttachmentPanel 基准边长
ReticleSideMeters = 0.008f // 准星目标 8 mm
ReticlePanelMeters = 0.12f
DecodeMaxLongEdge = 2048  // 参考图解码上限
LineArtMaxLongEdge = 1600 // 线稿处理上限
```

`PaperRegistration.add` 的判定顺序与误差文案已在 §6.5 与内核测试中固定；产品重构不得改变数学，只允许把 frame 构造抽为纯函数并增加 restore 工厂。

### 7.2 坐标变换与渲染适配（已验证公式）

- 三点定 frame：`width = |m1 − m0|`；`right = (m1−m0)/width`；`skew = (m2−m0)·right`；`down = (m2−m0) − right·skew`；`height = |down|`；`up = −down/height`；`normal = right × up`；`center = m0 + right·width/2 − up·height/2`。
- 世界放置：`paperTransform` 用矩阵 `[right, up, normal]` 构造旋转四元数，位置 `center + normal*0.001`，缩放 `(width/0.5, height/0.5, 1)`；面板 Canvas 内 `scale(size.width/frame.width, size.height/frame.height)` 把像素坐标映射到米。
- 旋转拟合：`fittedPixelMeters(w,h,pw,ph,deg) = min(pw/(|cos|·w + |sin|·h), ph/(|sin|·w + |cos|·h))`，再乘用户 `scale`；保证任意旋转角下图片包围盒不超出标定矩形且保持宽高比。
- 准星：在 0.12 m 面板内按 `ReticleSide/ReticlePanel = 1/15` 缩放绘制 8 mm 刻线。

### 7.3 线稿着色与增强（新增纯函数）

- `InkColor` 枚举：`INK_BLACK(0xFF1F2A28)`、`INDIGO(0xFF1F3A8A)`、`VERMILION(0xFFB3342A)`、`JADE(0xFF1B6458)`、`PAPER_WHITE(0xFFF5F2E9)`；每个含 `contrastOnLight` 与 `contrastOnDark` 建议。
- 着色矩阵（普通模式）：对源位图逐像素/`ColorMatrix`：`R' = inkR * L`、`G' = inkG * L`、`B' = inkB * L`、`A' = srcA * (0.35 + 0.65*L?)`——具体曲线以真机目视为准，单测锁定「白色背景→透明/极淡、黑色线条→ink 实色」的端点行为。
- 增强纯函数 `LineArtProcessor.enhancePixel(lum: Int, strength: Int): Int`（返回 ARGB）：`lum = (r*299 + g*587 + b*114)/1000`；阈值 `t = 255 - (90 + strength*1.2)`（strength 0→90，100→210）；`a = if (lum >= t) 0 else ((t - lum) / t * 255 * (0.55 + strength/220f)).toInt().coerceIn(0,255)`；颜色取当前 ink；输出位图 `ARGB_8888`。JVM 单测覆盖端点、单调性、strength=0 退化为轻度阈值。
- 性能：处理仅在选图/开启增强/调强度（防抖 120 ms）时 IO 执行；结果按 `referenceId + strengthBucket` 缓存；切换 ink 色只改 ColorMatrix 不重算像素。

### 7.4 会话状态（`TraceSessionState`）

```kotlin
data class TraceSessionState(
    val language: AppLanguage = AppLanguage.ZH_CN,
    val references: List<ReferenceItem> = emptyList(),
    val current: ReferenceItem? = null,
    val adjustments: Adjustments = Adjustments(),
    val calibration: CalibrationState = CalibrationState.Idle,
    val statusMessageKey: String? = null,   // TraceCopy 键，参数化角点序号
    val settings: TraceSettings = TraceSettings(),
    val consoleOpen: Boolean = false,
)
data class Adjustments(
    val opacity: Float = 0.62f,        // 0..1
    val scale: Float = 1f,             // 0.25..2
    val rotationDeg: Int = 0,          // -180..180
    val ink: InkColor = InkColor.INK_BLACK,
    val lineArtEnabled: Boolean = false,
    val lineArtStrength: Int = 50,     // 0..100
    val locked: Boolean = false,
    val visible: Boolean = true,
)
```

所有变更经 Controller 的 reducer 风格方法（`updateAdjustments { ... }`），clamp 在领域层完成并配单测；UI 不直接持有可变参数（Stage runtime 的跟踪状态除外，它通过回调把 `CalibrationState` 上报 Controller）。

### 7.5 持久化模型与存储位置

- 根目录 `context.filesDir/tracespace/`（`/data/data/io.github.boulea7.tracespace/files/tracespace/`）：
  - `settings.json`：`schemaVersion`、`language`、默认调整、无障碍开关、触觉/音效开关。
  - `library.json`：`{ schemaVersion:1, items:[{id, displayName, sourceKind: BUNDLED|SAF|GAZEDROP|SHARE|USB, sourceUri?, storedFile:"references/<id>.<ext>", width, height, addedAtEpochMs, license?}] }`；内置库条目 `storedFile` 为空（从 `res/drawable`/assets 渲染）。
  - `profiles.json`：§6.7 结构。
  - `references/<id>.<ext>`：导入图片字节副本（复制而非仅持 URI，保证 GazeDrop 目录文件被清理/URI 失效后仍可用）；单图解码仍限长边 2048。
  - `cache/thumb/<id>.png`（≤320 px）、`cache/calibration/sheet.png`。
- 写入：`TraceStore.writeJsonAtomic(file, obj)`：写 `*.tmp` → `fsync` → `rename`；每次成功写保留 `.bak`（上一版主文件）；读取顺序主文件 → `.bak` → 空默认；主备皆坏：把坏文件改名 `*.corrupt-<ts>` 隔离并以默认状态启动，记录状态条（不崩溃）。
- `schemaVersion=1`；预留迁移链 `migrate(from, to)` 与测试。
- `allowBackup=false`（Manifest 已设）：标定与图库为设备本地状态，不进云备份，符合隐私最小化。

### 7.6 内置线稿库（16 张原创，全部 Apache-2.0）

| id | 中文名 / English | 分类 | 构图要点（矢量线稿， stroke 2–4 px @500 viewBox） |
| --- | --- | --- | --- |
| `leaf-ginkgo` | 银杏叶 / Ginkgo Leaf | 植物·校准同款 | 复用已验证 `ginkgo.svg`（100 mm 方框 + 四角 L 标记） |
| `branch-sprout` | 新芽枝叶 / Sprouting Branch | 植物 | 主枝 + 对生叶 + 芽点 |
| `lotus` | 莲花 / Lotus | 传统纹样 | 对称花瓣 + 荷叶 + 茎 |
| `koi` | 锦鲤 / Koi | 动物·传统 | 侧身鱼 + 鳞纹 + 水波 |
| `swallow` | 燕子 / Swallow | 动物 | 展翅剪刀尾剪影线 |
| `cat-profile` | 猫侧脸 / Cat Profile | 动物 | 原创几何猫侧脸 + 胡须 |
| `rabbit` | 兔子 / Rabbit | 动物 | 长耳蹲姿简笔 |
| `mountain-sun` | 山峦日出 / Mountain Sunrise | 风景 | 三层山 + 圆日 + 云线 |
| `cottage` | 林间小屋 / Cottage | 建筑 | 屋身 + 坡顶 + 门窗 + 树 |
| `bicycle` | 自行车 / Bicycle | 器物 | 双轮 + 车架 + 车把 |
| `coffee-still` | 咖啡静物 / Coffee Still Life | 器物 | 杯 + 碟 + 蒸汽 + 豆 |
| `mandala` | 对称曼陀罗 / Mandala | 纹样 | 12 重旋转对称几何 |
| `geometric-face` | 几何人像 / Geometric Portrait | 几何 | 圆形/三角构成的原创抽象脸 |
| `robot-buddy` | 小机器人 / Robot Buddy | 趣味 | 圆角机器人 + 天线 + 表情 |
| `dino` | 简笔恐龙 / Little Dino | 趣味 | 原创圆身恐龙（非任何 IP 形象） |
| `flower-bouquet` | 花束 / Flower Bouquet | 植物 | 三花 + 包装 + 丝带 |

生产方式：作者用 SVG 手工/脚本原创（可复用 tracing-table 的 SVG→VectorDrawable 流程与 `artwork/render_icon.py` 图标流程）；每张同时产出 `artwork/lineart/<id>.svg`（母版）与 `app/src/main/res/drawable/line_<id>.xml`（VectorDrawable，`viewportWidth/Height=500`）；`catalog.json` 与 `LICENSES.md` 台账；CI 脚本校验 16 个 id 在 catalog、drawable、SVG 三处齐备且 XML 良构。**禁止**从金冉云库、Pencil/Sketchar 素材或任何含第三方角色的来源取图；IP 敏感词（含 `小新/蜡笔/Stitch/史迪奇/Nick/Wilde/狐尼克/2077/Night City/Hogwarts/Lumos` 等）进入产品仓即门禁失败。

---

## 8. 架构

### 8.1 仓库与包结构、vendoring 策略

```
tracespace-xr/
├── LICENSE                         # Apache-2.0（产品代码与原创素材）
├── THIRD_PARTY_NOTICES.md          # MIT 内核版权、AndroidX/Kotlin/PICO SDK 说明、图标许可
├── README.md
├── build.gradle.kts / settings.gradle.kts / gradle/ (wrapper 8.13)
├── scripts/
│   ├── zero-leak-audit.sh          # 从 kit 复制并适配本仓
│   ├── check-ip-gate.sh            # IP 敏感词 + 黑边 + 字符串键齐全
│   └── verify-licenses.sh          # ./gradlew dependencies 许可扫描（无 GPL/LGPL/AGPL）
├── tools/spatial-lint/             # 从 pico-space-pro-kit-claude 复制（零依赖 Node）
├── artwork/
│   ├── calibration/calibration-sheet-a4.svg
│   └── lineart/<16>.svg
└── app/
    ├── build.gradle.kts
    └── src/
        ├── main/
        │   ├── AndroidManifest.xml
        │   ├── assets/lineart/catalog.json, LICENSES.md
        │   ├── res/ (values/strings.xml 中文默认, values-en/strings.xml, drawable/line_*.xml, mipmap R1001)
        │   └── kotlin/
        │       ├── io/github/boulea7/tracespace/
        │       │   ├── TraceApplication.kt
        │       │   ├── platform/TraceActivity.kt, FileProvider 配置
        │       │   ├── app/TraceSessionController.kt, SessionState.kt
        │       │   ├── data/TraceStore.kt, LibraryRepository.kt, ImageImporter.kt, CalibrationProfile.kt, AnchorCodec.kt
        │       │   ├── domain/Adjustments.kt, InkColor.kt, LineArtProcessor.kt, CalibrationStatus.kt
        │       │   ├── i18n/TraceCopy.kt, TraceI18n.kt
        │       │   ├── tokens/TraceTokens.kt
        │       │   ├── ui/desk/ (DeskRoot, LibraryGrid, ReferenceCard, CalibrationSheetScreen, SettingsScreen)
        │       │   ├── ui/console/AdjustConsoleWindow.kt, AdjustmentPanel.kt
        │       │   ├── ui/stage/ (PaperStage.kt, TraceStageRuntime.kt, TraceCalibrationHud.kt, TraceAdjustHud.kt)
        │       │   └── platform/haptics/SpatialHapticFeedback.kt, SpatialAudioCuePlayer.kt
        │       └── dev/spacepro/
        │           ├── tracing/kernel/   # vendored: TraceGeometry/TraceTracking/TraceScene/TraceReticle/TraceControls(拆)/TracingApp 中舞台部分
        │           └── measure/Geometry.kt  # vendored 冻结（或保留 Sync 任务从 third_party 复制）
        ├── test/kotlin/...             # JVM 单测
        └── androidTest/kotlin/...      # 设备测试（QuietTestRunner）
```

- **包名决策**：`applicationId/namespace = io.github.boulea7.tracespace`（开源仓名实相符，与 wordspace-xr 一致）；vendored 内核**保留原包 `dev.spacepro.tracing` / `dev.spacepro.measure`**，文件头加 vendoring 声明注释（来源仓、commit 快照日期、MIT 许可、修改点）。理由：内核后续要与 Codex 主树 `examples/tracing-table` 做上游 diff 同步（RANKING 分工：复制 + 同步修复，不改主工作树），改包会制造无谓冲突；`namespace` 与 Kotlin 包名独立，R/BuildConfig 仍归 `io.github.boulea7.tracespace`。
- 内核最小修改面（全部记录在 `third_party/patches/0001-product-hooks.patch` 或文件头 `// TRACESPACE-PATCH:` 注释）：① `PaperRegistration` 抽出 `PaperFrame.fromMarks` 与 restore 工厂；② `TraceTracking` 增加 `restore(frame, anchorId)` 与标定后头姿 stale 的 RECOVERING 宽限（不立即 lose frame）；③ `TraceScene.PaperImage` 绘制参数从单一 alpha 扩展为 `TracePaintParams(alpha, inkColor, enhancedBitmap)`；④ HUD 与 Application/Activity 产品化替换。其余数学/跟踪/准星/渲染不动。
- 同步策略：Day1 记录上游快照 commit；赛后或上游修复重要标定 bug 时，按文件 diff 人工合并并跑全部内核测试；BOARD 分工下对 Codex 主树的改进建议以文档/Issue 形式交付，不直接改其工作树。

### 8.2 分层与依赖方向

`platform → ui → app(controller) → domain/data → kernel`；kernel 不依赖产品层；`data` 的 JSON/文件 IO 不依赖 Android UI（`TraceStore` 用 `org.json` + `java.io`，路径由接口注入，JVM 测试用临时目录）；`LineArtProcessor`、`AnchorCodec`、`PaperFrame` 数学为纯 Kotlin。UI 只收集 `StateFlow` 与发 intent，不直接碰 `PlaneTrackingManager`（除 kernel 内 Stage runtime）。

### 8.3 线程与协程

- 应用级 `CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)`；文件/解码/像素处理用 `Dispatchers.IO` 或单线程 `Executor`；禁止 `GlobalScope`、禁止主线程 SAF 复制/解码/JSON 大文件。
- `TraceTracking` 沿用 `withContext(Dispatchers.Main.immediate)` + 50 ms `delay` 循环；平面 provider 进程级 `Mutex` 保证上一阶段 stop 完成再 start；所有 SDK 异常（`SecurityException/RuntimeException/LinkageError/CancellationException`）分类捕获并转状态文案，`CancellationException` 必须重抛。
- 导入 generation 计数取消旧解码（基线 `ReferenceLibrary` 模式）；线稿增强防抖 + 缓存。
- Compose 状态：`TraceSessionController` 暴露 `StateFlow`，Compose 用 `collectAsState()`；kernel 的 `mutableStateOf`（tracker.message/aim/marks）仅在 Stage 组合内，通过 `LaunchedEffect`/回调同步关键状态到 controller（标定完成/失效）。

### 8.4 渲染与生命周期

- 渲染路径不引入 OpenGL/自定义 shader/游戏引擎：单张参考位图 + Android Canvas 绘制到 Spatial `AttachmentPanel`；系统合成器负责 90 Hz 立体输出。每帧成本 = 一次 `drawBitmap`（带矩阵/ColorMatrix）+ 准星小 Canvas（仅 20 Hz 状态更新触发重绘）。
- `SpatialView` 的 `update` 回调内保持零 IO、零大对象分配；`TraceStage.update` 中实体绑定幂等（`bindWorldPanel` 按 entity id 复用）、Transform 每帧设置轻量；`Paint`/`RectF`/`Matrix` 在 Composable/Stage 内 `remember`/复用（基线已如此）。
- 生命周期：Activity `configChanges` 覆盖全部配置变化（Manifest 已列），不重建；`OnBackInvokedCallback` 在 Activity 销毁反注册；Stage 组合 `DisposableEffect { onDispose { scene.close() } }`；Application 不反复初始化 SDK。
- 位图生命周期：参考 bitmap 切换时旧 bitmap `recycle()`（确认无绘制引用后）；增强位图缓存有上限（≤6 张、LRU）；校准 PNG 一次性绘制后 recycle。

### 8.5 矩阵复用与外部边界

- 从 `wordspace-xr` / `spatial-compose-kotlin` 复制（Apache-2.0）：`SpatialTokens` 思路扩展为 `TraceTokens`、`SpatialAudioCuePlayer`、`SpatialHapticFeedback`、`LaunchActivity` 的返回处理模式、R1001 图标生成脚本流程。
- 与 GazeDrop（`dev.gazedrop.xr`，独立仓）**无代码/构建依赖**：仅约定 `Downloads/GazeDrop` 目录与 `image/*` 分享 Intent 两个稳定边界；GazeDrop 传输的 SHA-256 校验在其侧，TraceSpace 只负责读取已保存文件。
- 与 SpatialFiles（并行规格）无依赖：TraceSpace 自带 SAF 选图；赛后若 SpatialFiles 成为文件枢纽，可由其 `content://` 预览/打开图片时经 VIEW Intent 跳到 TraceSpace（Manifest 已支持）。
- 与 spatial-measure 的关系：复用 `Geometry.kt` 有界射线（MIT）；墙绘真实尺寸标定模块（SpaceMeasure 并入项）列二期，MVP 的三点 frame 已提供米制尺寸。

---

## 9. 依赖与许可核验

原则：MVP 运行时依赖面与已验证的 tracing-table 基线**完全对齐**，不新增重型库；所有依赖许可为宽松类（Apache-2.0 / MIT / ISC / BSD）或平台专有 SDK（不随仓分发二进制）。下表版本来自基线 `gradle/libs.versions.toml` 与 `app/build.gradle.kts`（2026-12-04 读取核验）。

| 依赖 | 锁定版本 | 用途 | 许可 | 是否进 APK / 备注 |
| --- | --- | --- | --- | --- |
| `com.pico.spatial:bom` | 6.3.4（BOM 平台） | PICO Spatial SDK 版本对齐 | **PICO 专有开发者许可（Spatial SDK EULA）** | 构建时从 `artifact.bytedance.com/repository/Volcengine` 拉取 AAR；**本仓不提交/不再分发 SDK 二进制**；README 写明前置（PICO 开发者账号、SDK 6.3.4、接受许可）；产出 APK 给评委/商店属 SDK 许可允许的发布行为 |
| `com.pico.spatial.core` / `.foundation` / `.ui:platform` / `.ui:foundation` / `.ui:design` / `.ui:sense` / `.ui:tracking` | 由 BOM 6.3.4 管理 | SpatialView、AttachmentPanel、WindowContainer/Stage、PicoTheme/Button/Slider/Text、PlaneTrackingManager、HMDTrackingProvider、AnchorEntity | PICO 专有 EULA | 随 APK 打包（平台 SDK）；`pico.spatial.use_experimental_api=1` 必需 |
| `org.jetbrains.kotlin:kotlin-stdlib` | 2.1.20（随 Kotlin 插件） | 语言运行时 | Apache-2.0 | 是 |
| `org.jetbrains.kotlinx:kotlinx-coroutines-android` | 与 Kotlin 2.1.20 兼容（Day1 用 `./gradlew dependencies` 锁定解析版本，基线经 Spatial 传递依赖已在编译类路径） | 跟踪循环/IO | Apache-2.0 | 是；显式声明以便版本可审计 |
| `androidx.core:core-ktx` | 1.13.0 | Kotlin 扩展、FileProvider（`androidx.core.content.FileProvider`） | Apache-2.0 | 是 |
| `androidx.activity:activity-compose` | 1.10.1 | Compose Activity、`rememberLauncherForActivityResult`、BackHandler | Apache-2.0 | 是 |
| `androidx.appcompat:appcompat` | 1.6.1（catalog 已声明；仅在需要时显式 implementation） | 兼容工具；MVP 语言切换用自研字符串表，**不依赖** AppCompat locale | Apache-2.0 | 可选；不引入也可 |
| `androidx.annotation:annotation` | 1.7.0 | 注解 | Apache-2.0 | 是（编译期为主） |
| `junit:junit` | 4.13.2 | JVM 单测 | EPL-1.0（仅测试，不进 APK） | test |
| `androidx.test:runner` | 1.7.0 | 设备测试 Runner（`QuietTestRunner`） | Apache-2.0 | androidTest |
| `androidx.test.ext:junit` | 1.3.0 | 设备测试断言 | Apache-2.0 | androidTest |
| Android 平台 API（`android.graphics.ImageDecoder`、`Canvas`、`Bitmap`、`org.json`、`FileProvider` 经 androidx） | API 35 | 解码/绘制/JSON/分享 | Android SDK 许可 | 系统提供 |
| Node `tools/spatial-lint` | 仓内复制版（零 npm 依赖，Node ≥18） | 静态门禁 | 见其仓 LICENSE（kit 内工具） | 不进 APK |
| Python 图标/校准脚本（可选） | 系统 Python 3 + 标准库；图标渲染用 PICO CLI | R1001 图标生成 | 自有脚本 | 不进 APK |

**明确不引入（MVP）**：Coil/Glide（用 `ImageDecoder` + 自写缩略图 LruCache 即可）、Room/DataStore（JSON 文件足够且可审计）、OkHttp/Retrofit（无网络）、OpenCV、ZXing、AprilTag、任何 GPL/LGPL/AGPL 库（Noice 等仅在 FocusSpace 参考，与本仓无关）。

**素材与字体许可**：16 张线稿与校准格全部本项目原创，随仓 Apache-2.0（`assets/lineart/LICENSES.md` 逐张登记）；应用图标为原创铅笔/描图主题（沿用 tracing-table Blender 铅笔模型流程或新绘），R1001 三层资源由 PICO CLI 生成；UI 图标优先自绘 VectorDrawable（线性、与 TraceTokens 一致），若采用 `pico-asset-library/fonts-icons` 的图标集，按台账保留许可：Lucide ISC、Phosphor/Tabler MIT、Material Symbols Apache-2.0，并在 `THIRD_PARTY_NOTICES.md` 署名；**不打包第三方字体**（用 PICO 系统字体，避免 OFL 碎片）；音效若加，取自 `pico-asset-library/audio` 中 CC0 文件或自录合成并登记。

**许可核验动作（Day1/Day10 各一次）**：

1. `./gradlew :app:dependencies --configuration debugRuntimeClasspath > build/deps.txt`，`scripts/verify-licenses.sh` 扫描坐标与许可，确认无 copyleft；
2. 每个 vendored 文件保留 MIT 头与 `third_party/tracing-kernel/LICENSE-MIT`；`THIRD_PARTY_NOTICES.md` 列出全部第三方；
3. `scripts/check-ip-gate.sh` 扫描产品仓（含资源、测试、README、PR 模板）无对标产品名/角色 IP/敏感词；
4. `scripts/zero-leak-audit.sh` 扫描无设备序列号、私网 IP、密钥、个人 SSH 公钥；
5. 不把 `~/.gradle` 中 PICO AAR 或任何 SDK 二进制提交 git（`.gitignore` 含 `*.aar`、`build/`、`.gradle/`、`local.properties`）。

---

## 10. 数据与隐私（离线优先）

- **网络**：Manifest 不声明 `android.permission.INTERNET`；代码中不出现任何 HTTP 客户端/遥测/崩溃上报；CI 加 grep 门禁（`HttpURLConnection|OkHttpClient|Retrofit|Firebase|Bugly|Sentry` 在 main 源码 0 命中，注释/文档除外）。飞行模式下完成选图（本地/SAF）、标定、调整、校准页生成与分享（分享走系统 IPC，无网络也可拉起分享面板；GazeDrop 传输是独立 App 的网络行为，不是 TraceSpace 的权限）。
- **权限最小化**：仅 `com.picovr.permission.SPATIAL_DATA`（PICO 空间数据，用于平面/头部跟踪），运行时申请、可在系统设置撤回；撤回后 App 不崩溃，W1 可浏览图库/设置，Stage 给出授权引导。无相机、麦克风、位置、通讯录、存储全量权限；图片访问经 SAF 逐次授权与应用私有目录。
- **数据去向**：所有参考图、缩略图、profile、设置只存设备 `filesDir`；不做任何上传/云同步/账号；`allowBackup=false`；卸载即清除。用户通过 SAF 选择的外部文件（U 盘/GazeDrop 目录）不被修改、不被删除；导入是复制。
- **GazeDrop 边界**：TraceSpace 不与 GazeDrop 服务通信、不读取其 daemon；仅通过 SAF 让用户访问 `Downloads/GazeDrop`（GazeDrop 接受保存的目录）与接收系统分享 Intent。
- **隐私合规材料**：README 与商店隐私问卷如实填写「仅本地处理图片与空间标定数据，无网络、无收集」；参赛提交的 AI 工具说明按规则填写；录屏/截图中不得出现个人文件路径、设备序列号、聊天内容（zero-leak + 人工复核）。
- **儿童与内容安全**：内置库无第三方角色；用户自选图片内容由用户负责，App 不提供公开内容流。

---

## 11. 性能预算（90 Hz / 热 / 内存 / 启动）

设备依据：PICO Space Pro（B3110，SM8850P 8 核 Oryon，16 GB LPDDR5X；双 4K Micro-OLED 90 Hz；Shared Space 多窗实测 `MemAvailable ~4.25 GB`，90 Hz 合成器为不可挤占红线——见 `docs/SM8850P_OFFLINE_BENCHMARKS.md`）。

| 维度 | 预算 / 目标 | 测量与门禁 |
| --- | --- | --- |
| 显示帧率 | 90 Hz 模式下，W1/W2 面板交互稳态 ≥ 80 fps；Stage 临摹稳态（静态叠加 + 20 Hz 跟踪）系统合成满帧，App 帧无持续 jank；滑块拖动期间 `gfxinfo` 90 百分位帧 ≤ 11.1 ms、jank 帧比例 < 5%；soak 中无 ANR | `adb shell dumpsys gfxinfo io.github.boulea7.tracespace`（reset 后分段统计）；`dumpsys SurfaceFlinger` 可选；kit `spacepro xr soak-test`（若 CLI 可用） |
| 主线程帧时间 | Stage 每帧 App 侧 ≤ 6 ms（90 Hz 周期 11.1 ms，留 ≥5 ms 给系统合成/感知）；`SpatialView.update` 内零 IO/零位图分配 | 代码审查 + 真机 `gfxinfo`；跟踪循环 50 ms 一次、单次射线求交（房间三角形通常 < 500）预算 < 1 ms |
| 跟踪频率 | 平面/头姿轮询 20 Hz（50 ms）；头姿新鲜阈值 300 ms；不取相机帧、不跑视觉模型 | 内核测试 + logcat 时间戳抽样 |
| 内存 | APK ≤ 80 MB（arm64-only、无模型/音视频/大资源；16 张矢量 + 图标）；运行 PSS 稳态 ≤ 500 MB（目标），红线 700 MB；soak 第 5 分钟后稳态，末 10 分钟均值相对第 5–10 分钟增长 < 20%，无单调线性泄漏；位图峰值：参考 ≤2048² ARGB ≈ 16.8 MB（线稿处理 ≤1600² ≈ 10 MB）+ 缩略图 Lru ≤32 张 320² ≈ 13 MB + 增强缓存 ≤6 张 | `adb shell dumpsys meminfo io.github.boulea7.tracespace | grep TOTAL PSS` 每 5 分钟；`dumpsys meminfo` 看 Graphics/Java heap |
| 热 | 30 分钟连续 Stage 会话不触发 thermal throttling：`dumpsys thermalservice` 无 `THROTTLING/SEVERE/CRITICAL` 状态；`/sys/class/thermal/thermal_zone*/temp` 记录 CPU/GPU/皮肤区曲线，末 10 分钟温升趋平；团队佩戴无烫感/眩晕主诉 | soak 每 5 分钟采 thermal；记录计算盒（390 g 外置）通风，不密闭 |
| 启动 | 冷启动到 W1 可交互 ≤ 3 s；点「开始标定」到 Stage 准星/状态出现 ≤ 5 s（含平面 provider 启动与 3.5 s 锚点快照上限内的并行） | `adb shell am start -W`（TotalTime）+ 录屏帧核对 |
| 存储 | 应用私有数据 ≤ 200 MB（导入图片副本；提示单图过大? 不限制但解码限边）；缓存可清 | `du -sh /data/data/...`（run-as 或 root 设备） |
| 窗口/句柄 | W2 开关 30 次后 WindowContainer/Compose 树与 Activity 数不增长；无 Bitmap 未回收告警（`StrictMode`/logcat `Bitmap` 警告） | `dumpsys window`、`dumpsys activity activities`、logcat |

热与帧率的工程约束：重活（解码、复制、线稿像素、校准 PNG 渲染）全部在 IO 线程且只在选图/调参时一次性发生；渲染循环不做像素处理；不在 hover 路径加载资源/播放音效；协程数受控；不使用 zRAM 强塞任何大对象（本应用无模型，远低于红线）。

---

## 12. 30 分钟稳定性计划（Soak 验收方案）

对应准入第 3 条。提交前在 Space Pro 真机（PICO OS 6、SDK 6.3.4）执行至少一轮完整 30 分钟脚本化 + 真人佩戴循环，并留存命令输出与记录到 `docs/soak-tracespace-<date>.md`（产品仓 `docs/`，参赛材料引用）。

**前置**：打印 §6.4 校准格（或准备一张 A4 纸）；预先 `adb push` 2 张测试线稿到 `/sdcard/Download/GazeDrop/`（原创/CC0 测试图，含一张亮底一张暗底）；设备电量 > 80% 或接电；记录设备序列号不入仓（报告中脱敏）。

**30 分钟循环（每轮约 4–6 分钟，共 6 轮）**：

1. W1 图库 `LazyGrid` 快速滚动到底再回顶；依次选中 4 张不同线稿（含 `leaf-ginkgo`、`mandala`、`koi`）。
2. 打开 W2 调整窗，拖动/点按透明度、大小、旋转各 5 次；切 5 个线稿色；开关线稿增强并拖强度；锁定/解锁；隐藏/显示各 2 次。
3. 进入 Stage（首次含权限）：真人完成三点标定（倒计时路径 1 次 + 扳机/空格立即取点路径 1 次，可分轮）；标定后做 §6.5 精度自检并记录尺测偏差。
4. Stage 内 HUD 调整透明度/颜色/隐藏/锁定；退出 Stage 回 W1。
5. W1 走 SAF 选 `/Download/GazeDrop` 测试图 1 张；用 `adb shell am start -a android.intent.action.SEND -t image/png -n io.github.boulea7.tracespace/.platform.TraceActivity --eu android.intent.extra.STREAM <content-uri>`（或系统分享面板）注入分享图 1 张；打开校准页并点分享（拉起分享面板后取消或分享到 GazeDrop 测试对端）。
6. W2 开关 5 次/轮（全程累计 ≥30 次）；语言中/英切换 4 次；设置里切实底面板/大字号/减少动效各 2 次。
7. 失效演练（至少 2 轮）：标定完成后把校准纸抽走/移动（触发锚点移除或 >1 mm 变动）→ 核对叠加立即消失、状态文案正确、无错位图残留；重新三点标定恢复。
8. 恢复演练（至少 2 次）：标定后 `adb shell am force-stop io.github.boulea7.tracespace` → 重启 → 选同一参考 → 进 Stage → 核对 profile 恢复（锚点仍在时 `RESTORED`；移动纸后正确提示重标）；校验 `profiles.json`/`library.json` 可被 org.json 重新解析且 `.bak` 存在。
9. 每 5 分钟采样（后台循环或人工记录）：
   ```sh
   adb shell dumpsys meminfo io.github.boulea7.tracespace | grep -E "TOTAL PSS|TOTAL RSS"
   adb shell dumpsys gfxinfo io.github.boulea7.tracespace | grep -E "Total frames|Janky frames|90th|95th|99th"
   adb shell dumpsys thermalservice | grep -E "mStatus|ThermalStatus" | head
   adb shell 'for z in /sys/class/thermal/thermal_zone*; do echo "$z $(cat $z/type) $(cat $z/temp)"; done'
   adb logcat -d | grep -E "FATAL EXCEPTION|ANR in|E AndroidRuntime" | tail -50
   ```

**通过标准（全部满足）**：

1. 30 分钟 0 崩溃、0 ANR、无卡死；每轮主流程可在 ≤6 分钟完成；
2. 进程始终存活（force-stop 演练除外且重启恢复正确）；W1/W2/Stage 反复开关后窗口数与 Compose 树无增长；
3. PSS 第 5 分钟后进入稳态，末 10 分钟均值相对第 5–10 分钟均值增长 < 20%，无单调线性泄漏；
4. 帧率达 §11 预算；滑块拖动无持续 jank；
5. 热状态无 throttling/severe；温度曲线趋平；
6. 数据一致性：`settings/library/profiles` JSON 合法、`schemaVersion=1`；kill 后主或 `.bak` 完整；导入图片副本与 library 条目一一对应；
7. 标定正确性：100 mm 校准格三点标定后，尺测叠加方框边长误差目标 ≤ 3 mm、四角/边中点目视偏差目标 ≤ 5 mm（真机实测值写入报告；若超目标，按风险 R2 处理并在 Day10 前调引导/拟合，不得带已知错位提交）；
8. 失效演练中叠加在事件后 ≤ 1 s 内隐藏并给出正确文案；恢复演练行为符合 §6.7；
9. `spatial-lint --strict` 0 error、JVM 单测全绿、`zero-leak-audit` 与 IP 门禁通过。

另做**评审演示备份短测**：连续 3 个完整标定会话（不同线稿）+ 3 次导入 + 20 次 W2 开关 + 2 次 kill 恢复，录制成 <3 分钟视频素材（前 15 秒必须是真实标定对齐画面）。

---

## 13. 测试计划

### 13.1 JVM 单元测试（`app/src/test`，`./gradlew testDebugUnitTest`）

随 vendoring 保留并跑绿：

- `TraceGeometryTest`：10 cm 水平/垂直/倾斜纸面；非法取点（无效表面、跨平面、边距越界、直角偏斜）；失效清除；水平/垂直/反向表面图像朝向；不同旋转角物理宽高（内核既有）。
- `TraceReticleTest`：刻线矩形几何（亮/暗底色绘制函数的坐标计算）。
- `TraceSceneGeometryTest`：`fittedPixelMeters` 各角度数值、`paperTransform` 缩放/抬升/旋转。

新增：

- `PaperFrameCodecTest`：三点 → frame 数学与 `PaperFrame.fromMarks` 等价于 `PaperRegistration`；局部/世界坐标往返（构造已知 Transform/Matrix4 或纯基向量）；profile JSON 序列化/反序列化；缺字段/坏 JSON 回退。
- `AnchorCodecTest`：anchor basis 基线比较 `surfaceMoved` 边界（0.9 mm 不动、1.1 mm 动）；覆盖校验 `coversPoint` 正反例。
- `LineArtProcessorTest`：`enhancePixel` 端点（纯白→透明、纯黑→ink alpha 满）、strength 单调性、颜色不影响 alpha 曲线；`ColorMatrix` 着色端点。
- `TraceStoreTest`（临时目录）：原子写后文件合法；`.bak` 生成；主文件损坏从 bak 恢复；主备皆坏隔离 `*.corrupt` 并返回默认；schema 迁移链 v1。
- `LibraryRepositoryTest`：导入复制（用临时文件模拟 URI 流）、条目增删、移除不删源、catalog 16 条与 id 唯一。
- `SessionReducerTest`：Adjustments clamp（opacity/scale/rotation/strength）、锁定后变更被拒、语言切换、状态机迁移（CALIBRATING→CALIBRATED→RECOVERING→INVALID/RESTORED）。
- `I18nCompletenessTest`：`TraceCopy` 为数据类且 `zh/en` 两份构造覆盖全部字段（编译期已保证），另对参数化键（角点序号、错误码）做键集合一致检查；扫描 main 源码确认除 `TraceCopy` 与资源外无用户可见中文字面量（允许注释）。
- `CatalogAssetsTest`：读 `assets/lineart/catalog.json`，断言 16 条、id 与 `res/drawable/line_<id>.xml` 及 `artwork/lineart/<id>.svg` 对应（资源存在性在 JVM 用文件路径检查 `../` 相对路径或由 CI 脚本检查）。

### 13.2 设备测试（`app/src/androidTest`，Space Pro）

- 保留 `TracingDeviceTest` + `QuietTestRunner`（普通 Application，不注册窗口/不启动传感器）：准星在亮 `#F8F6F0` 与暗 `#181A1B` 底上中心像素与刻线对比度；图片解码与分享入口；10 cm 几何。
- 新增 `TraceStoreInstrumentedTest`：真实 `filesDir` 原子写/备份/损坏恢复；FileProvider 配置可获取 `content://` URI 且 grant 可读。
- 新增 `LocaleCopyInstrumentedTest`? 语言为自研表，不需要；改为 `PermissionFlowTest` 仅验证 Manifest 权限声明与 intent-filter（VIEW/SEND image/*、LAUNCHER）。
- 真机手工矩阵（§17 验收清单）：裸手全流程、手柄全流程、键盘全流程；三通道分别记录。

### 13.3 静态门禁与 CI

- `./gradlew assembleDebug testDebugUnitTest assembleDebugAndroidTest`（JDK 21）；
- `node tools/spatial-lint/cli.mjs --strict .`（CE-001/002/008/010/011/014、SP-ERG-001 60 dp、SP-ANDROID-001/002、SP-PXRC-R1001 图标）；
- `scripts/check-ip-gate.sh`、`scripts/zero-leak-audit.sh`、`scripts/verify-licenses.sh`；
- GitHub Actions（`ubuntu-latest` + JDK 21 + Android SDK 35）跑单测与 lint；设备测试不在 CI（无真机），在 Day9/Day10 真机执行并附输出。

### 13.4 真机验证特别项（内核 README 已声明「实体纸面精度仍需佩戴对照标尺检验」，本规格把它变成 Day9 必做）

- 100 mm 打印格在三种表面（亮白纸、深色卡纸、浅色墙面）与两种光照（室内顶灯、侧光）下的标定误差；
- 标定后等待 10 分钟（不碰纸）的漂移；
- 碰动纸角 5 mm / 移动整张纸 5 cm 后的失效提示时延与正确性；
- W1+W2+S1 三表面与 90 Hz/热的同机表现；
- GazeDrop 端到端：Mac/手机 GazeDrop 发原创测试图 → 头显收件保存 → TraceSpace 入口打开；
- 中文/英文 × 标准/大字号 × 透明/实底截图回归（无截断/重叠）。

---

## 14. 实施里程碑 Day1–Day10（对齐 2026-12-19 提交）

> 日历映射：Day1=12-05（六）… Day10=12-14（一）；12-15–12-16 回归缓冲，12-17 材料冻结，12-18 模拟提审，12-19 上午提交。线稿创作（16 张）在 Day1 前/与 Day3–4 并行生产，不计入关键路径阻塞。总投入估算 10–15 人日（RANKING 口径），Day 序列为单人关键路径，内容与真机测试可并行。

| 日 | 日期 | 交付（当日结束的可验证产物） |
| --- | --- | --- |
| **Day1** | 12-05 六 | 建 `tracespace-xr` 仓（git init、GitHub `Boulea7/tracespace-xr`、Apache-2.0 LICENSE、README 骨架、`.gitignore`）；vendoring 内核冻结快照（kernel 包 + Geometry.kt + MIT LICENSE/NOTICE）；改 `applicationId/namespace=io.github.boulea7.tracespace`、Manifest 包名/标签/主窗尺寸；Gradle 同步 PICO 6.3.4；**`assembleDebug` 通过且内核 3 个 JVM 测试类全绿**；CI 骨架；记录上游快照 commit |
| **Day2** | 12-06 日 | 领域层：`Adjustments/InkColor/CalibrationStatus`、`TraceSessionController` + StateFlow、`TraceStore`（原子写/bak/迁移）+ 单测；`CalibrationProfile/AnchorCodec/PaperFrame.fromMarks` + 往返单测；`ImageImporter`（SAF/Intent URI → 复制私有目录）+ `LibraryRepository` + 单测 |
| **Day3** | 12-07 一 | W1 图库台骨架：`TraceTokens`（Jade/宣纸/玻璃）、DeskRoot 导航（图库/校准页/设置）、`LazyVerticalGrid` 图库卡片与选中态；i18n `TraceCopy/TraceI18n` 中英表骨架 + 语言切换持久化；内置线稿加载器（VectorDrawable→bitmap）接入首批 8 张线稿与 catalog |
| **Day4** | 12-08 二 | 16 张线稿齐备（SVG + VectorDrawable + catalog + LICENSES 台账 + 资产校验脚本）；SAF 选图、GazeDrop `EXTRA_INITIAL_URI` 入口、VIEW/SEND 路由全接通；导入/复制/缩略图/最近使用/移除；错误态文案；中英键表覆盖 W1 全部 |
| **Day5** | 12-09 三 | S2 校准页：`CalibrationSheetRenderer`（A4 300 dpi 几何常量 + PNG）、FileProvider 分享、SVG 母版与几何测试；打印说明双语；内核产品化补丁（restore 工厂、RECOVERING 宽限、PaintParams 着色钩子）落地并保持内核测试绿 |
| **Day6** | 12-10 四 | S3/S4 Stage 集成：`PaperStage/TraceStageRuntime` 接 Controller；产品版标定 HUD（步骤/角点图/倒计时/状态 live region）；捏合倒计时主路径 + 扳机/空格立即取点（按键转发 spike 验证）；Stage HUD 调整控件；触觉/音效封装接入；W2 `WindowContainer` 控制台首版（状态卡 + 全部滑块/色板/增强/锁定）与 Controller 双向同步 |
| **Day7** | 12-11 五 | 调整能力全量：透明度/大小/旋转（±1°/键盘）、5 色着色 ColorMatrix、`LineArtProcessor` 增强（含单测与防抖缓存）、锁定语义、隐藏/显示、重新标定二次确认；W1↔W2↔Stage 联调；换图不丢标定；W2 开关幂等 |
| **Day8** | 12-12 六 | S5 锚点恢复端到端：profile 保存、局部坐标恢复、同会话 RECOVERING、跨会话 restore 校验与失效文案；设置页（语言/默认值/实底/大字号/减少动效/触觉音效）；无障碍语义/对比度/热区走查；i18n 键齐全测试与全量中英截图 |
| **Day9** | 12-13 日 | **Space Pro 真机第一轮**：裸手/手柄/键盘三通道全流程；打印校准格实测三种表面精度并记录；GazeDrop 端到端；性能采集（gfxinfo/meminfo/thermal）；修阻断 bug；`spatial-lint --strict`、全部单测、构建、IP/secret/许可门禁全绿；R1001 三层图标与 1024 图标产出 |
| **Day10** | 12-14 一 | **30 分钟 soak 执行 + 报告**（§12 全部循环与采样）；失效/恢复/kill 演练；按结果修 bug 并回归；出 release/debug APK + SHA-256；README/THIRD_PARTY_NOTICES/soak 报告定稿；锁定候选 Commit |
| 缓冲 | 12-15–12-16 | 第二轮真机/soak 回归；截图（zh/en × 字号/实底）；海报 2560×1440、1024²、详情图；<3 分钟实录视频剪辑（标定对齐前 15 秒钩子） |
| 材料 | 12-17 | 参赛目录冻结：Commit ID、APK SHA-256、简介中英、标签、AI 工具说明、迭代说明；GitHub 仓库公开检查（LICENSE/NOTICE/README/CI） |
| 提审 | 12-18 | 按准入六条模拟提审（安装/启动/30 分钟证据/侵权隐私/材料齐全）；zero-leak 全仓扫描；视频与素材规格校验 |
| 提交 | 12-19 上午 | 09:00 截止前留网络缓冲提交；提交后保留更新窗口至截止 |

---

## 15. 风险与对策

| # | 风险 | 概率 | 影响 | 对策 / 验证 |
| --- | --- | --- | --- | --- |
| R1 | 真机标定精度不达预期（头瞄取点误差、VST/平面 SLAM 抖动、纸张不平整），重蹈竞品漂移差评 | 中 | 高（核心体验与评分） | 严格失效语义 + 打印校准格 + 精度自检引导；Day9 三表面实测尺测误差；目标边长 ≤3 mm；不达标则 Day10/缓冲调取点稳定性（倒计时保持、多点平均? MVP 不改三点数学，优先引导与大小补偿）；二期 AprilTag 自动重定位 |
| R2 | 内核 README 明确「实体纸面精度仍需佩戴检验」，tracing-table 只做了离屏/设备后台测试 | 高（已知缺口） | 高 | Day9 是硬门禁而非可选；soak 报告含实测；若 SDK 6.3.4 平面行为与源码假设不符，以真机为准回写本文并修 kernel（通过产品仓补丁 + 上游文档反馈） |
| R3 | W1+W2+Stage 多表面并存的内存/合成压力或窗口路由问题 | 中 | 中 | 内存/帧率预算 §11；W2 用固定 id 容器幂等开关；Day6 验证三表面；soak 30 次开关；必要时 W2 在 Stage 期间允许关闭，Stage HUD 兜底高频操作 |
| R4 | 10 天冲刺 + 三个并行 SPEC 后的实现扇出资源竞争 | 中 | 中 | 本 SPEC 冻结 MVP 范围与验收；Day1–Day10 关键路径明确；16 张线稿提前并行生产；12-15–19 留 5 天缓冲；非 MVP 项一律不插入 |
| R5 | 素材/IP 侵权（线稿近似知名角色；对标名/截图/文案误入产品仓；AI 生成素材风险） | 低 | 高（准入⑤） | 16 张全部原创矢量 + 台账；IP 敏感词 grep 门禁；产品仓 README/商店材料不出现对标产品名与包名；不使用金冉云库任何图；参赛视频不出现第三方角色 |
| R6 | GazeDrop 收件目录在不同 GazeDrop/Android 版本下 SAF 初始 URI 不兼容或 `Downloads/GazeDrop` 可见性差异 | 中 | 中 | 主路径是 SAF 手动导航 + VIEW/SEND 分享兜底（不依赖初始 URI 成功）；Day9 与已装 GazeDrop 真机联调；不依赖 GazeDrop 内部协议 |
| R7 | 30 分钟佩戴热降频/掉帧或长时间白色玻璃面板视疲劳 | 中 | 中 | 渲染预算与热采样 §11/§12；重活离线线程；实底/大字号/减少动效降级；团队佩戴 A/B 记录；必要时降低准星重绘频率（20 Hz 已与跟踪同频） |
| R8 | 参赛材料/Commit 锁定/R1001 图标规格返工 | 低 | 中 | Day1 工程即保留 R1001 meta 与 16KB 配置；Day9 产出图标；12-17 材料冻结；用 kit `spacepro preflight`/spatial-lint SP-PXRC-R1001 校验 |
| R9 | 许可合规（MIT 内核与 Apache 产品混合、PICO SDK EULA、图标许可） | 低 | 中 | §9/§16 许可方案与 NOTICE；不二进制再分发 SDK；依赖许可扫描；第三方图标署名；提交前 `verify-licenses.sh` |
| R10 | 评审环境无打印条件/无真实墙面，评委无法复现标定 | 中 | 中 | 任意 A4 纸三角即可标定（校准格非硬依赖）；内置银杏默认图零准备；参赛视频展示完整物理标定；提交说明含「一张 A4 纸即可」；演示备份短测 |
| R11 | 裸手捏合在 Stage 内对 HUD 小按钮误触/连击，或手柄按键事件在 SpatialLaunchActivity 不转发 | 中 | 中 | 按钮 ≥60 dp、hover 零震动、取点主路径用倒计时（避免精确捏合角点）；Day6 spike 验证按键转发，失败则手柄路径以射线点 HUD 按钮为准并在验收清单记录 |
| R12 | 并行矩阵仓库间命名/包名/品牌混淆或误改 Codex 主工作树 | 低 | 中 | 独立仓 `tracespace-xr`、包名 `io.github.boulea7.tracespace`、品牌 TraceSpace/空间描图台；只复制不改 `pico-space-pro-kit/examples/tracing-table`；跨仓无构建依赖 |

---

## 16. 开源许可选择

**决策：产品仓库 `tracespace-xr` 整体采用 Apache License 2.0；vendored 标定内核文件保留其原始 MIT 许可与版权声明；原创线稿/校准页/图标随仓以 Apache-2.0 发布。**

理由：

1. 与矩阵主力产品 `wordspace-xr`（Apache-2.0）及 `gazedrop-xr` 等公开仓保持一致，评委与二次开发者面对统一许可矩阵，直接支撑赛事「开源、可二次开发额外加分」与矩阵导流叙事。
2. Apache-2.0 含明确专利授权与商标/署名条款，比 MIT 更适合将在 PICO 商店/Vibe Lab 分发、可能被墙绘职业用户商用的工具；同时与 MIT 内核完全兼容（MIT 是 Apache-2.0 兼容的宽松许可，复制 MIT 代码到 Apache 仓只需保留版权与许可声明，不要求整仓改 MIT）。
3. **不选 GPL/AGPL/LGPL**：本应用链接/依赖 PICO Spatial SDK（专有 EULA），copyleft 许可与专有 SDK 的分发组合存在解释张力；宽松许可也最大化大赛与生态复用。
4. 内核来源 `pico-space-pro-kit` 的 LICENSE 为 MIT（Copyright (c) 2026 Boulea7）；TraceSpace 在 `THIRD_PARTY_NOTICES.md` 与 `third_party/tracing-kernel/LICENSE-MIT` 中声明：`dev/spacepro/tracing/kernel/*` 与 `dev/spacepro/measure/Geometry.kt` 复制自该 MIT 示例（快照日期 + commit），其版权归原作者；产品新增代码与 16 张线稿为 Apache-2.0。若后续把内核改进回灌上游，按上游 MIT 许可协作。
5. PICO Spatial SDK 二进制不进入本仓、不随源码再分发；开发者按 PICO 开发者协议从官方/镜像获取；APK 分发遵循 SDK EULA。第三方图标/字体按各自许可（ISC/MIT/Apache/OFL）在 NOTICE 署名；本 MVP 不打包 OFL 字体。
6. 仓库公开后在 GitHub 描述与 README 标注「Apache-2.0；包含 MIT 标定内核；PICO Spatial SDK 为平台专有依赖」；参赛提交填写开源许可识别信息；赛后若推出「原创线稿包/墙绘课程」付费内容，内容包许可与 App 开源许可分离，不影响核心功能免费开源（对照 Pencil DLC 模式与 Sketchar 订阅墙教训）。

---

## 17. 验收清单（评审可逐项验证）

### A. 赛事准入与交付

- [ ] APK 在 Space Pro（PICO OS 6）安装、启动、退出、再启动恢复；包名 `io.github.boulea7.tracespace`，桌面标签「空间描图台」；APK ≤ 80 MB、arm64-v8a、16 KB 对齐、R1001 三层 1024 图标 meta 齐备。
- [ ] GitHub 公开仓含 Apache-2.0 LICENSE、`THIRD_PARTY_NOTICES.md`（MIT 内核 + 依赖 + 素材）、README（构建/标定/测试/参赛）；提交材料填写锁定 Commit ID；图标 1024² JPG ≤4 MB、16:9 2560×1440 与 1:1 1024² 海报 ≤5 MB、≥1 张 2560×1440 详情图达标。
- [ ] 30 分钟 soak 报告满足 §12 全部标准（0 崩溃/ANR、内存稳态、帧率、热、数据一致、窗口不泄漏、标定精度实测）。
- [ ] `assembleDebug`、`testDebugUnitTest`（含内核 3 测试类与新增测试）、`assembleDebugAndroidTest`、`spatial-lint --strict`、IP/secret/许可门禁均通过并附输出。

### B. 首启、权限与离线

- [ ] 清数据首启即见 W1 图库与默认选中的银杏线稿，30 秒内可点「开始标定」；无登录、无网络（Manifest 无 INTERNET，飞行模式全流程可用）。
- [ ] 首次进 Stage 触发 SPATIAL_DATA 权限说明与请求；拒绝后有引导设置且不崩溃；授权后正常进入。
- [ ] 全程不申请相机/麦克风/存储全量权限；`dumpsys package` 权限列表与 §10 一致。

### C. 选图与 GazeDrop

- [ ] 16 张原创线稿全部可在网格显示、选中、进入标定；catalog/资源/SVG 三处齐备且无 IP 敏感内容。
- [ ] SAF 选择本地图片（含 U 盘若有）解码成功（方向/透明/长边缩放正确）、复制到私有目录、缩略图与来源标记正确；坏文件有错误态且不丢当前图。
- [ ] `ACTION_SEND`/`ACTION_VIEW` 图片分享到 TraceSpace（冷启动与热启动各一次）正确接收并设为当前参考。
- [ ] 「GazeDrop 收件箱」可定位 `Download/GazeDrop`（或手动导航）并打开其中测试图；与 GazeDrop 真机端到端一次成功。
- [ ] 校准页生成 A4 PNG 并经分享面板发出（FileProvider 无 FileUriExposed 异常）；SVG 母版几何与 100 mm 常量一致。

### D. 三点标定与精度

- [ ] 准星为开口双色刻线，亮/暗背景下纸角中心可见；命中平面时准星跟随头部；无命中/姿态过期时取点被拒并有文案。
- [ ] 倒计时取点完整走通三步；扳机/A/空格立即取点等价可用；裸手捏合 HUD 按钮路径可用。
- [ ] 五类几何错误（无表面/跨平面/边距/直角/姿态）文案与内核测试一致；错误后可重试。
- [ ] 标定后叠加位于真实纸面：100 mm 打印格尺测边长误差 ≤3 mm、边中点/四角偏差 ≤5 mm（报告记录三种表面）；旋转 90°/45° 后图片保持比例且包围盒适配。
- [ ] 隐藏参考图可看清纸上笔迹；显示恢复；锁定后变换控件禁用、隐藏/退出仍可用。

### E. 调整与线稿

- [ ] 透明度 0–100%（默认 62%）、大小 25–200%、旋转 ±180° 1° 步进与滑块/键盘全部生效且 clamp；参数在 W2 与 Stage HUD 实时同步。
- [ ] 5 种线稿色着色正确（黑线稿→所选色、白底变透明/淡）；线稿增强开关与强度生效、处理在后台且有缓存；纸白色在暗底可读。
- [ ] 重新标定二次确认生效；确认后回第一步且调整参数保留。

### F. 锚点恢复与失效

- [ ] 标定完成后 `profiles.json` 写入且可解析；kill 重启后同参考进 Stage，锚点有效时自动恢复 frame 与全部调整并提示。
- [ ] 标定中/后移除平面锚点、移动纸面 >1 mm、三点脱离三角形覆盖时，叠加 ≤1 s 隐藏并显示对应原因；不出现错位残留。
- [ ] 头姿短暂中断（<10 s）进入 RECOVERING 且 frame 不丢；超时失效。
- [ ] 主 JSON 损坏时从 `.bak` 恢复；主备皆坏隔离并默认启动不崩溃。

### G. 多窗口

- [ ] W1 图库与 W2 调整控制台为两个独立窗口，可移动/缩放/关闭；W2 所有调整即时影响 Stage 叠加（Stage 打开时）或下次进入。
- [ ] W2 反复开关 30 次无崩溃、无重复容器、窗口数与内存不增长。
- [ ] Stage 退出/返回/B 键/Esc 层级正确；Stage 关闭后跟踪与协程停止（logcat 无持续 50 ms 循环）。

### H. 双语与无障碍

- [ ] 中/英切换即时生效（含 Stage HUD、W2、设置、错误文案），不重启 Stage、不丢标定；键齐全测试通过；无遗漏硬编码中文（除注释）。
- [ ] zh/en × 标准/大字号 × 透明/实底截图无截断/重叠；对比度 ≥4.5:1；所有可点元素 ≥60 dp 且有 contentDescription；纯键盘完成全流程。
- [ ] 减少动效下无弹簧/hover 位移；实底面板在复杂透视背景上可读。

### I. 性能与稳定性

- [ ] §11 帧率/内存/热/启动预算有真机数据；30 分钟 soak 报告满足 §12 九条标准。
- [ ] 真机裸手（无手柄）完成「选图→标定→调整→隐藏→退出→恢复」全流程；手柄与键盘路径分别验收。
- [ ] 佩戴 30 分钟无明显眩晕/眼干/烫感主诉（团队记录）。

---

## 18. 参考来源（本次规格核验）

**本地基线与调研（绝对路径）**

- 标定内核：`/Users/ln/Developer/Personal/pico-space-pro-kit/examples/tracing-table/`（`README.md`、`app/build.gradle.kts`、`gradle/libs.versions.toml`、`app/src/main/kotlin/dev/spacepro/tracing/{TracingApp,TraceTracking,TraceGeometry,TraceScene,TraceReticle,TraceControls,ReferenceImage}.kt`、`AndroidManifest.xml`、`calibration/ginkgo.svg`、`app/src/test/...`、`app/src/androidTest/...`）；MIT LICENSE：`/Users/ln/Developer/Personal/pico-space-pro-kit/LICENSE`。
- 几何内核：`/Users/ln/Developer/Personal/pico-space-pro-kit/examples/spatial-measure/app/src/main/kotlin/dev/spacepro/measure/Geometry.kt`。
- 排名与选题依据：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/RANKING.md`（§3.1 tracespace 评分与 MVP 冻结、§组合策略、IP 红线、素材来源）。
- 赛事规则：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-contests.md`（截止、六维、30 分钟门槛、素材规格、Commit ID）。
- 同粒度 SPEC 模板：`/Users/ln/Developer/Personal/wordspace-xr/docs/SPEC.md`（结构、soak/验收/排期粒度）。
- 多窗与 i18n 模式：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/examples/spatial-compose-kotlin/app/src/main/kotlin/com/example/spacepro/Main.kt`（`WindowContainer`/`Subwindow`）、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/examples/controller-tracker-harness/app/src/main/kotlin/dev/spacepro/trackerharness/i18n/HarnessStrings.kt`（`TraceCopy` 模式）。
- 工具链：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-lint/README.md`（CE-001–016 / SP-* 规则）、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/scripts/zero-leak-audit.sh`、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/Makefile`。
- 性能/热环境：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/SM8850P_OFFLINE_BENCHMARKS.md`（90 Hz 合成红线、MemAvailable、thermal 采样）、`docs/PITFALLS_AND_HARDWARE_BUGS.md`。
- GazeDrop 边界：`/Users/ln/Developer/Personal/gazedrop-xr/README.md`（收件保存 `Downloads/GazeDrop`、SHA-256、分享入口）。
- 资产许可台账：`/Users/ln/Developer/Personal/pico-asset-library/CATALOG.md` 与各 `LICENSE_NOTES.md`（Lucide ISC、Phosphor/Tabler MIT、Material Symbols Apache-2.0、CC0 素材）。
- 分工约束：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/BOARD.md`（不直接改 Codex 主工作树 `examples/tracing-table`，复制 MIT 代码 + 文档协作）。

**官方文档（实现时以真机验证为准并回写本文）**

- PICO Spatial SDK 平面检测：https://developer.picoxr.com/document/spatial-sdk/plane-detection/
- PICO 空间图标设计（R1001 三层图标）：https://developer-cn.picoxr.com/document/spatial-design/app-icon/
- PICO Space Program 规则 PDF：https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf

> 本文件只定义产品与交互规格；实现阶段如发现 Spatial SDK 6.3.4 API 与本文窗口/输入/恢复描述有出入，以 Space Pro 真机验证过的能力为准，并先回写本文再改代码。
