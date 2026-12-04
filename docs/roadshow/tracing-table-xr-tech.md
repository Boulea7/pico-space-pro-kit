# 描图台 Tracing Table · PICO Space Program 决赛路演套件（技术与生态驱动版）

> 叙事角度：**技术与生态驱动 —— PICO Space Pro 独有能力 × 开源生态**。
> 作品：描图台 Tracing Table（包名 `dev.spacepro.tracing`，versionName `0.1.2` / versionCode 3）。
> 事实基准：`/Users/ln/Developer/Personal/tracing-table-xr` 的 README、`docs/ROADSHOW.md`、`docs/SPEC.md`、`docs/SOAK_CHECKLIST.md`、`store/` 物料（2026-12-04 核验）；设备与赛事事实基准：本套件仓 `docs/official/LAUNCH_PUBLIC_FACTS.md`（2026-12-04 逐条核对公开网页）。
> 成稿日期：2026-12-05。评分口径：创新 25 / 界面视觉 15 / 交互体验 15（含多窗口基本要求）/ 功能设计 25 / 完成度 10 / 路演 10。
>
> 本套件包含：① 0:00–3:00 逐秒脚本（36 个 5 秒节拍，逐字讲稿 + 同步画面/操作 + 技术生态锚点）；② 8 页幻灯片大纲（每页标题、要点、配图绝对路径）；③ 真机演示步骤与分级失败兜底（设备没反应怎么办）；④ 评委 10 个刁钻问题与回答；⑤ 物料路径索引与彩排清单。
> 与源仓 `docs/ROADSHOW.md` 的分工：那份是通用分镜 + 问答 + 证据映射的完整手册；本文件是**面向"技术与生态"评审偏好的决赛主讲版本**，讲稿更密、技术锚点更靠前、生态线独立成段，可直接配合 8 页幻灯片使用。两份文件的事实口径完全一致；凡标注"待真机验收"的事项，本套件一律不夸大为已验证。

---

## 0. 叙事策略：一条技术主线，一个生态支点

**一句话主张**：描图台不是一个"把图片显示在 VR 里"的演示，而是把 PICO Space Pro 这一代设备独有的**高清彩色透视 + 空间平面感知 + PICO OS 6 空间多窗口引擎**，压进一个有米制几何、有失效语义、有测试门禁的真实工具；并且它从官方示例长出来，以 MIT 开源、带着可复用的几何内核、检查器和一整个空间应用舰队进入生态。

**技术主线（对应创新 25 + 功能 25 + 交互 15）**：

1. **设备独有能力是前提**：双彩色透视摄像头 + 自研 PICO Luna 协处理器（透视端到端 <10 ms、13 路传感器）、单眼 3840×3552 / 中心 >45 PPD 的 Micro-OLED、`PlaneTrackingManager` 平面检测与 `HMDTrackingProvider` 头姿——没有彩色透视就无法"边看真纸边描"，没有高 PPD 就看不清 8 mm 准星刻线与纸角。
2. **我们做的是可靠性工程**：三点米制标定状态机（同平面 / 边长 2 cm–3 m / 直角 skew ≤42%）、开口双色准星（中心留空 ≥3.6 mm，像素对比度有测试）、过期叠加自动撤销（头姿 >300 ms、基准移动 >1 mm、边界不覆盖、锚点移除）。
3. **多窗口工作台**：2 个 PICO `WindowContainer`（W1 680×480 dp 选图主窗、W2 440×640 dp 校准状态窗）+ 1 个 Mixed Stage（内含参考图 / HUD / 准星 3 个 `AttachmentPanel`），W2 与 Stage HUD 共享进程级 `TraceSession`，滑块双向同步。

**生态支点（对应完成度 10 + 路演 10，并在问答中支撑创新分）**：

- 应用代码 **MIT**（Copyright (c) 2026 Boulea7），仓库 `https://github.com/Boulea7/tracing-table-xr`；内置银杏线稿、纸笔图标、翡翠铅笔模型均为原创且同许可发布。
- 它是本套件仓 `pico-space-pro-kit` 中 `examples/tracing-table` 示例（源提交 `114d087`）的独立产品化打包；共享射线求交几何 `Geometry.kt` 逐字 vendored 进本仓并在文件头与 `THIRD_PARTY_NOTICES.md` 署名——**站在官方/团队示例肩膀上，把它做成可构建、可测试、可上架、文档诚实的完整应用**。
- 质量门禁复用生态工具链：JDK 21 离线构建、**6 个测试类 27 个 JVM 用例 0 失败**、GitHub Actions CI、`vibelab-starter` 检查器 **PASS 25 · WARN 1 · FAIL 0**、APK `zipalign -P 16` 与 16 KB ELF 对齐 PASS、`spatial-lint` 30 条空间 UI 规则体系。
- 它是 Boulea7 公开空间应用舰队（WordSpace、FocusSpace、CloudBreath、Lamp Letters、SpatialFiles、Meme Museum、TraceSpace、Laser Party、PhotoSpace 等十余个 MIT/Apache-2.0 仓库，2026-12-04 经 `gh` 公开发布）中的垂直创作工具节点；与本套件仓的 `spacepro` CLI（64 项 MCP 工具）、无线桥接、录屏截图能力共同构成"AI Agent + 开源空间工程"生态。
- 对评委的诚实是生态可信度的一部分：合成/离屏渲染物料全部标注性质，W2 真机行为与物理精度列为头显必验项，并给出赛前 30 分钟浸泡协议。

**3 分钟时间预算**：钩子与问题 0:00–0:25（25 s）→ 设备能力 0:25–0:45（20 s）→ 启动选图与权限 0:45–1:05（20 s）→ 三点取角核心 1:05–1:55（50 s）→ 调图/隐藏笔迹 1:55–2:10（15 s）→ 多窗口协同 2:10–2:30（20 s）→ 工程与生态 2:30–2:55（25 s）→ 收尾 2:55–3:00（5 s）。核心真机演示占 1:05–2:30 共 85 秒，是全场主体。

---

## 1. 逐秒脚本（0:00–3:00，讲稿 + 同步画面/操作）

> 用法：下表 36 行对应 36 个 5 秒节拍，时间码连续覆盖 0:00–3:00。"口播"为可直接念的逐字稿，按中文路演约 4–5 字/秒设计，括号内为动作/停顿提示，不要念出。"画面/操作"列同时给出**演示者动作**与**大屏应出现的画面**；`【Sx】` 表示切换到第 2 节幻灯片第 x 页（若现场以头显投屏为主，幻灯片仅在技术段与兜底时切出）。"技术锚点"列是给演示者/后台的证据提示，**不口播**。
>
> 现场链路默认：演示者佩戴 PICO Space Pro，头显画面经赛前验证的投屏链路（PICO 互联或采集/录屏）输出到讲台大屏；笔记本同时打开幻灯片 PDF 与素材兜底目录。主讲人手持打印好的 100×100 mm 银杏校准纸与一支铅笔。

| 时间 | 画面 / 同步操作 | 逐字讲稿（口播） | 技术 / 生态锚点（不口播） |
| --- | --- | --- | --- |
| 0:00–0:05 | 大屏为头显投屏的 W1 主选图窗（或赛前停在 W1 的投屏）；演示者面向评委，右手举起打印的银杏校准纸，纸面朝向评委。【S1 封面待命】 | 各位评委好，我们的作品叫描图台，Tracing Table。 | W1 = `MainPlanarWindow`，Manifest 元数据 680×480 dp Planar，启动即现；画面帧 `docs/media/tracing-table-entry.webp` 为 API 35 离屏渲染 |
| 0:05–0:10 | 把纸举到胸前，手指点向纸上 100 mm 方框；大屏保持 W1，预览区是内置银杏线稿。 | 我手里这张纸，印着一个真实的一百毫米银杏方框。 | 校准图 `/Users/ln/Developer/Personal/tracing-table-xr/calibration/ginkgo.svg`，画布 100×100 mm；打印须选"实际大小/100%" |
| 0:10–0:15 | 演示者做一个"把手机贴在纸边"的手势；大屏可切到 `store/detail-1.jpg`（选参考图）停留 2 秒再回 W1。 | 每个学画画、做手工的人都知道：把手机放在纸旁边描， | `store/detail-1.jpg`（2560×1440）：选择参考图 / 内置银杏，商店详情图 1 |
| 0:15–0:20 | 手指在纸上比划"尺寸错位"；表情/语气强调问题。 | 参考图和纸面的尺寸、视角永远对不上，描出来就是歪的、缩的。 | 问题定义见 SPEC §1.2；手机/平板方案无米制物理锚定 |
| 0:20–0:25 | 把纸平放到桌上已胶带固定的位置；手离开纸面，指向头显。 | 描图台只做一件事：把你的参考图，按真实毫米尺寸，叠到面前这张真纸上，透过 PICO 彩色透视边看边描。 | 一句话定位与 `vibelab.yaml` slogan 一致；叙事主张见本套件 §0 |
| 0:25–0:30 | 【S3 设备能力页】切幻灯片；大屏显示 Space Pro 能力栈与 `store/detail-4.jpg`（空间权限说明）。 | 这件事，只有 PICO Space Pro 这一代设备能做好。它有双彩色透视摄像头， | 公开规格：2× 彩色透视摄像头；PICO Luna 自研协处理器，13 路传感器，VST 端到端 <10 ms（`docs/official/LAUNCH_PUBLIC_FACTS.md` §2） |
| 0:30–0:35 | 幻灯片上高亮"彩色透视 <10 ms / 平面感知"；演示者轻点自己头显侧下方。 | 由自研 Luna 芯片处理，透视延迟低于十毫秒，真实桌面和纸几乎没有拖影。 | 来源：PICO 产品页公开规格，已在本仓 `docs/official/LAUNCH_PUBLIC_FACTS.md` 逐条核对 |
| 0:35–0:40 | 切到准星对比图 `docs/media/tracing-table-reticle.webp`（或 S5 缩略）。 | 单眼 3840 乘 3552、中心超过 45 PPD 的 Micro-OLED， | 单眼 3840×3552、3875 PPI、中心 >45 PPD、90 Hz；保证 8 mm 刻线可辨 |
| 0:40–0:45 | 手指向桌上纸角；幻灯片切回 S4 或保持准星图。 | 让八毫米的准星刻线、和纸上的铅笔角点，能同时看得清、对得准。 | 准星几何：刻线方框外缘 7.90 mm、中心留空直径 ≥3.6 mm（`TraceReticle.kt`，`TraceReticleTest` 3 例像素核验） |
| 0:45–0:50 | 大屏切回头显实时投屏 W1；演示者用手柄射线（或凝视+捏合）把射线移到 W1 的「选择图片」区域但**先不点**，让评委看到射线/高亮。 | 现在大屏上是应用的主选图窗，一个六百八十乘四百八十 dp 的玻璃工作台。 | 输入主路径手柄射线+扳机最稳、投屏可见射线；凝视+捏合走同一 Compose 回调 |
| 0:50–0:55 | 射线移到银杏预览区；W1 显示银杏线稿与文件名「银杏校准图」。 | 它内置这张原创银杏线稿；也可以用系统文件选择器，打开本机图片或者 U 盘里的图， | 三入口：内置 900² 原创位图（矢量 `calibration_leaf.xml` 离屏绘制）、`ACTION_OPEN_DOCUMENT`（含 U 盘）、`ACTION_VIEW/SEND` |
| 0:55–1:00 | 射线移到「标定纸面」按钮上方停住；不点击，先讲。 | 还能接收其他应用的"打开方式"和"分享"。所有图片只在头显本机解码，长边最多两千零四十八像素，应用没有联网权限。 | `ReferenceImage.kt`：`ImageDecoder`、EXIF/透明通道、≤2048、sRGB；Manifest 无 INTERNET（`aapt2 dump permissions` 核验） |
| 1:00–1:05 | 扳机点「标定纸面」。若彩排已授权则直接进入 Stage；若现场弹 `SPATIAL_DATA` 系统授权框，射线点"允许"（此弹窗本身也是真实演示）。 | 我们只申请一个空间数据权限——没有网络、相机、麦克风权限。现在，进入彩色透视舞台。 | 合并权限仅 `com.picovr.permission.SPATIAL_DATA` + AGP 自动生成的内部 receiver 权限；拒绝时 W1 引导去设置 |
| 1:05–1:10 | 大屏变为 Mixed Stage：真实桌面、纸、环境；中央开口准星随头部移动；HUD 显示"正在启动平面跟踪 / 缓慢环顾…"与「倒计时取点」。演示者戴上/扶稳头显，缓慢左右环顾桌面。 | 进入透视。PICO Spatial SDK 的平面检测管理器，正在识别这张纸所在的桌面表面。 | `PlaneTrackingManager.subscribeAnchorUpdate/start/loadAllAnchors`，事件 ADDED/LOADED/UPDATED/REMOVED；`TraceTracking.kt` |
| 1:10–1:15 | 继续缓慢环顾，让准星扫过纸面与桌面；HUD 状态转为可取点。 | 我缓慢环顾，让系统把这块平面建出来。注意画面中央这个准星——它是开口的，中心是空的。 | 准星面板 `P3` 不参与空间命中（`enableSpatialHittestProvider(false)`），避免遮挡视线射线 |
| 1:15–1:20 | 射线/凝视移到 HUD「倒计时取点」按钮并确认；HUD 出现 3；演示者立刻转头，把准星中心对准纸框**左上角**并保持。 | 点倒计时取点。三秒内，我把准星中心对准纸的左上角—— | 倒计时纯函数 `countdownTick`：3-2-1，最后一拍取点；`TraceCountdownTest` 5 例（含 1000 次周期） |
| 1:20–1:25 | 保持对准；HUD 倒计时 2→1；末拍自动取点；角点引导图第一个角点亮起，文案变"第 2 个角：右上角"。 | 准星的四条双色刻线围着角点，中心留空，纸角一直看得见。最后一拍，自动取点。 | 取点 = 头前射线与平面索引三角形的有界交点（vendored `Geometry.kt`）；亮/暗底像素对比度有测试 |
| 1:25–1:30 | 再次点「倒计时取点」；3 秒内把准星对准纸框**右上角**并保持；末拍取点，第二个 chip 点亮。 | 第二个角，右上角。三个角必须落在同一块被识别的平面上， | 三点顺序：m0 左上、m1 右上（定顶边 right）、m2 左下；坐标单位米 |
| 1:30–1:35 | HUD 显示边长/校验状态；演示者可微微点头示意。 | 两条边允许两厘米到三米；第三点还要通过直角校验，偏差超过边长的百分之四十二就要求重取。 | `TraceGeometry.kt`：边长 `[0.02,3]` m；`|skew| ≤ span*0.42`；非法/共线/交叉多边形均有中文错误且保留已取角 |
| 1:35–1:40 | 第三次点「倒计时取点」；对准**左下角**保持；末拍取点，三个 chip 全亮。 | 第三个角，左下角。 | 标定列表硬性最多 3 个角；坏取点注入由 `TraceSoakTest` 覆盖 |
| 1:40–1:45 | 参考图面板启用：银杏线稿以约 100 mm 真实尺寸出现在纸框内（沿法线抬升 1 mm）；HUD 切到调节面板。 | 三点齐了。应用在米制坐标里建立纸面坐标系，银杏图按一百毫米的真实尺寸，稳稳落在框里。 | P1 `AttachmentPanel` 0.5 m backing 按标定矩形缩放；零厚度面板沿法线 +1 mm 防 z-fighting |
| 1:45–1:50 | 演示者头部缓慢左右转、轻微俯仰；大屏上叠加图与纸框保持对齐不漂移。 | 我转头、低头验证：图始终钉在纸上，不飘。 | 50 ms 跟踪循环；头姿新鲜度 ≤300 ms；ECS `AnchorEntity(createCameraTarget())` + 平面锚 |
| 1:50–1:55 | 演示者用手在纸边轻触/轻推纸张（若胶带固定则做"示意移动"），口播失效语义；画面叠加仍在（纸未真动）。 | 更重要的是它知道什么时候该放弃：头姿超过三百毫秒没更新、锚点丢失、或者纸面基准移动超过一毫米，叠加会立刻撤销—— | 失效规则见 SPEC §5；`TraceGeometryTest` 覆盖过期/未来头姿、锚点移除、固定基准重定位 |
| 1:55–2:00 | 射线点 HUD「透明度」滑块并拖到约 60% 再拖回默认 38%（或点 −/＋ 1% 步进）；纸上叠加透明度连续变化，大屏可见。 | 绝不让一张过期的图，误导你笔下的线条。现在调透明度——默认百分之三十八，从零到一百连续可调。 | 滑块映射与钳制在 `TraceAdjustments` 纯函数；`TraceConsoleLogicTest` 5 例；按钮/滑块最小热区 60 dp |
| 2:00–2:05 | 切「大小」拖到 120% 再回 100%；切「旋转」调到 +5° 再回 0°；图片始终保持原比例、不溢出纸框。 | 大小从百分之二十五到两百，旋转正负一百八十度、支持一度微调；任意角度都按纸面米制坐标重新适配，永远保持原比例。 | `fittedPixelMeters` 旋转适配公式（`TraceScene.kt:276-281`）；`TraceSceneGeometryTest` 2 例 |
| 2:05–2:10 | 点「隐藏参考图」：大屏只剩真实纸面与已有铅笔笔迹；演示者拿起铅笔在纸上描 2–3 笔或指向赛前笔迹；再点「显示参考图」恢复。 | 一键隐藏，就能检查自己刚描的线；再显示，继续描。整个闭环在同一视场里完成。 | 隐藏只切图层可见性，标定与 session 状态保留；这是"描图"动作的核心节拍 |
| 2:10–2:15 | 点 HUD 上的「状态窗」按钮（或赛前已从 W1 打开 W2）；大屏/现场空间中出现独立竖版 W2「描图台 · 校准状态窗」（440×640 dp）。若 W2 未出现，按 §4 兜底：不重复点击，直接用 HUD 继续并口播"状态窗是增强仪表，HUD 功能完整"。 | 接下来是赛事要求的多窗口。这是第二个平面窗口：校准状态窗， | W2 id `trace_calibration_console`，`WindowContainer` Planar / Dynamic / Automatic resize；固定 id 幂等打开；**真机行为待验收，有编译+5 逻辑测试** |
| 2:15–2:20 | 射线指向 W2：参考图名与像素尺寸、三个角"已取"chips、实时状态、"标定纸面 10 × 10 cm"。 | 它像工作台的仪表台：三个角的进度、实时状态、实测的纸面厘米尺寸，都镜像在这里。 | W2 内容 `TraceConsoleWindow.kt`；角名/米→厘米文案为纯函数并被测试断言 |
| 2:20–2:25 | 在 W2 上拖「大小」滑块（或点步进）到约 130%；**镜头/大屏重点给 Stage 里纸上叠加同步放大、HUD 数值同步**；再拖回 100%。 | 我在状态窗里拖大小——看纸上的图和舞台 HUD 的数值，立刻同步。两个窗口共享同一个进程状态， | `TraceSession` 进程级快照状态；W2 与 HUD 复用同一 `TraceAdjustmentPanel`；双向同步由 `TraceConsoleLogicTest` 守护 |
| 2:25–2:30 | 点 W2「隐藏参考图」再显示；然后点 W2「关闭状态窗」（或保留 W2 不关，视投屏构图）。 | 任意一个表面调节，其他表面和纸上的叠加都一致。主选图窗、状态窗、透视舞台，构成一个三表面的描图工作台。 | 精确清点：2 个 WindowContainer + 1 Stage（3 AttachmentPanel），见 SPEC §4.1；W2 关闭不影响 Stage/session |
| 2:30–2:35 | 点 HUD「退出」返回 W1；大屏切到笔记本上的仓库 README / 测试结果终端（赛前打开）或 `store/poster-2560x1440.jpg`。 | 退出舞台回到主窗口。工程上，它是 Kotlin 加 Spatial Compose、锁定 Spatial SDK 六点三点四， | 版本锁定 `spatialBom = "6.3.4"`；Gradle 8.13 / AGP 8.13.2 / JDK 21；离线构建通过 |
| 2:35–2:40 | 笔记本屏幕展示 `./gradlew --offline testDebugUnitTest` 结果（6 类 27 例 0 失败）或测试报告页；演示者可指数字。 | JDK 二十一两步离线构建，二十七个 JVM 测试、六个测试类，零失败；其中有两千轮随机标定周期的浸泡回归。 | 测试清单见 README「测试与自检」/ SPEC §8；`TraceSoakTest`：2000 周期 + 36000 tick + 5000 次重置有界性 |
| 2:40–2:45 | 切幻灯片 S7（质量门禁）或展示 Vibe Lab 检查输出 `PASS 25 · WARN 1 · FAIL 0`。 | Vibe Lab 静态与 APK 检查二十五项通过、零失败；APK 十六 KB 页对齐通过；GitHub Actions CI 配置齐全。 | `vibelab_check.py` 结果 PASS 25/WARN 1/FAIL 0（唯一 WARN 为本机 gitignored `local.properties`）；`zipalign -P 16`、16 KB ELF PASS；`.github/workflows/ci.yml` |
| 2:45–2:50 | 切幻灯片 S8（开源生态）：生态预览图 `pico-space-pro-ecosystem-showcase-preview.webp` 与仓库列表。 | 它以 MIT 协议开源，代码、原创素材、中英隐私政策、第三方署名全部在 GitHub；它从本团队开源套件的官方示例长出，共享几何逐字 vendored 并署名。 | 仓库 `Boulea7/tracing-table-xr`（首次发布 main `6ea99bb2…`，提交当天以 `git rev-parse main` 为准）；谱系 `pico-space-pro-kit` examples/tracing-table@114d087；`THIRD_PARTY_NOTICES.md` |
| 2:50–2:55 | 大屏回到宽海报 `store/poster-2560x1440.jpg`；演示者拿起银杏纸面向评委。 | 它也是我们十几个开源空间应用和 `spacepro` 工程 CLI 生态的一员。我们不声称发明了平面跟踪——我们把 PICO 的独有能力，做成了可发布、可测试、文档诚实的工具。赛后我们会公开真机精度报告，并开放笔迹导出。 | 舰队清单见本仓 `docs/PUBLISHED_REPOS.md`；赛后计划见源 ROADSHOW Q10；真机精度/ W2 验收是公开承诺的下一步 |
| 2:55–3:00 | 画面停在海报或 W1；演示者手持校准纸，微微鞠躬/致意。 | 描图台 Tracing Table：让每一张参考图，都能落到真实的纸上。谢谢评委，欢迎现场体验。 | 收尾与源 ROADSHOW 一致；预留问答环节引导评委到展台/赛后体验 |

**节奏备注**：

- 全片口播约 880 字，按现场语速（含操作停顿）正好落在 3 分钟；若紧张语速偏快，在 1:55–2:10 调图段放慢、把动作做满。
- 三个取角节拍（1:15–1:45）是全场价值最高点：**倒计时开始后立刻把准星移到角点并保持，不要等最后一秒**（彩排验证过的节奏）。
- 任何标定重试都不删已取角；若第二次三点仍失败，按 §4 的 L2 降级，把时间让给调图与 W2。
- 技术段（2:30–2:55）依赖笔记本切屏；若讲台只有一路投屏且被头显占用，技术数字改由幻灯片 S7/S8 承载（幻灯片提前导出 PDF 并在大屏待命），不要在台上操作电脑构建。

---

## 2. 幻灯片大纲（8 页以内，建议 8 页，16:9）

> 设计规范建议：沿用应用自身的翡翠-墨色-霜白令牌（墨色 `#203632`、翡翠 `#1B6458`、霜白 `#F4F1E8` 一类玻璃质感；圆角 24–32 px；中文标题用粗黑体、正文用常规无衬线），与商店海报和应用 UI 同一品牌。每页信息密度控制在"1 个主张 + 3–4 个要点 + 1 张图"。所有配图均为仓库内已存在文件，路径为**本机绝对路径**（该文件所在源仓的相对路径一并给出，便于在源仓内取用）。合成/离屏渲染图在页面角标注明"离屏渲染 / 合成对比"，不得标注为真机截图。

### S1 · 封面：描图台 Tracing Table —— 让参考图按真实尺寸落在纸上

- 副标题（叙事角度）：**技术与生态驱动：PICO Space Pro 独有空间能力 × MIT 开源生态**
- 一行事实条：`dev.spacepro.tracing` 0.1.2 · Kotlin + PICO Spatial SDK 6.3.4 · MIT · PICO Space Program 2026 决赛
- 视觉：宽幅商店海报（左侧品牌名与一句话，右侧三层 3D 图标主视觉），铺满右半屏。
- 配图来源：
  - 绝对路径：`/Users/ln/Developer/Personal/tracing-table-xr/store/poster-2560x1440.jpg`（2560×1440 JPG，约 163 KiB，Vibe Lab 精确尺寸未缩放）
  - 源仓相对路径：`store/poster-2560x1440.jpg`
  - 备选（方形构图/头像位）：`/Users/ln/Developer/Personal/tracing-table-xr/store/icon-1024.png`（1024×1024 PNG）；方海报 `/Users/ln/Developer/Personal/tracing-table-xr/store/square-poster-1024.jpg`（1024×1024）

### S2 · 问题：手机描图的尺寸与视角永远对不上

- 要点 1：传统描图靠"手机/平板放纸边"，参考图与纸面不在同一视场、无物理尺寸锚定，缩放与透视误差直接进笔迹。
- 要点 2：专业方案（投影仪/拷贝台）固定、笨重，无法用自己的任意图片，也不能随时隐藏图层检查线条。
- 要点 3：描图台的答案——MR 彩色透视中，把任意参考图以**米制真实尺寸**标定到真实纸/画板/墙面，边看边描、一键隐藏验线。
- 视觉：W1 选图台正式离屏渲染帧（680×480 dp 主窗口，含银杏预览与三个入口按钮），旁边放打印的 100 mm 校准纸实物照片（赛前补拍或直接用 `calibration/ginkgo.svg` 渲染图）。
- 配图来源：
  - 绝对路径：`/Users/ln/Developer/Personal/tracing-table-xr/docs/media/tracing-table-entry.webp`（实测 680×480；Android API 35 离屏渲染的正式选图窗口，非真机截图，页面须标注"离屏渲染帧"）
  - 源仓相对路径：`docs/media/tracing-table-entry.webp`
  - 校准图矢量：`/Users/ln/Developer/Personal/tracing-table-xr/calibration/ginkgo.svg`（100×100 mm）

### S3 · 为什么是 PICO Space Pro：这一代设备的独有能力栈

- 要点 1（透视）：双彩色透视摄像头 + 自研 PICO Luna 协处理器，13 路传感器低延时接入，透视端到端 <10 ms——真纸与叠加图同视场、低拖影。
- 要点 2（清晰度）：双眼 8K 级 Micro-OLED，单眼 3840×3552、3875 PPI、中心 >45 PPD、90 Hz、105°×85° FOV——8 mm 准星刻线与纸角可辨。
- 要点 3（感知与系统）：`PlaneTrackingManager` 平面检测 + `HMDTrackingProvider` 头姿 + dToF/6DoF；PICO OS 6 空间引擎支持 Window/Stage 多容器与多表面并行合成；眼手交互默认、手柄射线等价。
- 要点 4（工程基线）：骁龙至尊空间计算处理器（3 nm）+ 16 GB LPDDR5X + 分体式算力盒；应用仅 arm64-v8a / API 35，原生 16 KB 页对齐。
- 视觉：左侧能力清单（图标化：透视/清晰度/平面/多窗口），右侧商店权限说明详情图（展示"仅空间数据权限"的产品化表达）。
- 配图来源：
  - 绝对路径：`/Users/ln/Developer/Personal/tracing-table-xr/store/detail-4.jpg`（2560×1440，详情图 4：空间权限说明）
  - 源仓相对路径：`store/detail-4.jpg`
  - 事实出处（幻灯片备注/答辩备查，不上图）：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/official/LAUNCH_PUBLIC_FACTS.md` §2 硬件规格表、§3 PICO OS 6 开放能力

### S4 · 核心技术链路：平面 → 射线 → 三点米制坐标系 → 失效语义

- 要点 1：PICO Spatial SDK 6.3.4 `PlaneTrackingManager`（锚点 ADDED/LOADED/UPDATED/REMOVED、`loadAllAnchors`、RUNNING）提供带索引平面三角形；`HMDTrackingProvider` 提供头位姿；50 ms 循环驱动。
- 要点 2：本仓 vendored MIT `Geometry.kt`（源自 pico-space-pro-kit `examples/spatial-measure`@114d087）做头前射线与凸多边形有界求交；三点确定 `right / up / normal` 纸面坐标系，坐标单位米。
- 要点 3：严格校验——同平面、边长 2 cm–3 m、第三点直角偏差 ≤42%、畸形/共线/交叉多边形拒绝并保留已取角。
- 要点 4：可靠性语义——头姿 >300 ms 不新鲜、锚点移除、边界不再覆盖、固定基准移动 >1 mm，立即清除叠加；叠加沿法线抬升 1 mm 防 z-fighting；旋转适配公式保证任意角度保比例不溢出。
- 视觉：三点标定详情图（角点引导 + 三角示意）+ 一条横向流水线图（SDK 感知 → Geometry 求交 → TraceGeometry 坐标系 → TraceScene 渲染 → 失效守卫）。
- 配图来源：
  - 绝对路径：`/Users/ln/Developer/Personal/tracing-table-xr/store/detail-2.jpg`（2560×1440，详情图 2：三点三角标定）
  - 源仓相对路径：`store/detail-2.jpg`
  - 代码证据（答辩可现场打开）：`/Users/ln/Developer/Personal/tracing-table-xr/app/src/main/kotlin/dev/spacepro/tracing/TraceTracking.kt`、`TraceGeometry.kt`、`TraceScene.kt`、`/Users/ln/Developer/Personal/tracing-table-xr/app/src/main/kotlin/dev/spacepro/measure/Geometry.kt`

### S5 · 看得清、对得准：为取角专门设计的开口双色准星

- 要点 1：准星正对当前视线，四条深色外缘 + 白色内芯刻线组成 8 mm 方框；中心至少留空 3.6 mm 直径，取角时纸角直接可见（准星面板不参与空间命中）。
- 要点 2：准星由正式 Android Canvas 绘制代码 `TraceReticle.kt` 离屏渲染，8 个矩形几何（内缘 1.80 mm / 外缘 3.95 mm 等）被 `TraceReticleTest` 断言。
- 要点 3：亮纸与暗纸两种底色上分别核验中心像素与刻线对比度（3 个测试用例）；右图为同一生产代码在合成亮/暗纸样上的渲染对比，图内已标注"合成纸样，非真机截图"。
- 要点 4：诚实边界——佩戴时的可辨识距离需在真实房间光照下用头显实测，已列入 SOAK 协议。
- 视觉：亮/暗纸角准星对比大图（本页主视觉，建议占 60% 版面）。
- 配图来源：
  - 绝对路径：`/Users/ln/Developer/Personal/tracing-table-xr/docs/media/tracing-table-reticle.webp`（实测 960×672）
  - 同源商店版：`/Users/ln/Developer/Personal/tracing-table-xr/store/detail-5.jpg`（2560×1440，画面已标注合成纸样）
  - 源仓相对路径：`docs/media/tracing-table-reticle.webp`、`store/detail-5.jpg`

### S6 · 多窗口工作台：W1 + W2 + Mixed Stage 三表面协同

- 要点 1（精确清点，按代码不按宣传）：W1 主选图窗 `MainPlanarWindow` 680×480 dp Planar（启动即现）；W2 校准状态窗 `trace_calibration_console` 440×640 dp Planar（运行时按固定 id 打开，可移动/缩放/窗内关闭）；`TracePaperStage` Mixed 舞台内含 P1 参考图面板（0.5 m）、P2 HUD 控制台（556 dp，相机锚定头前下 1.35 m/下 0.31 m）、P3 准星面板（0.12 m）。
- 要点 2（协同）：W2 与 Stage HUD 共享进程级 `TraceSession`（opacity/scale/rotation/visible + 角点进度/状态/厘米尺寸），复用同一调节面板，任一处拖动即时双向同步；5 个纯逻辑测试守护映射、钳制、步进与文案。
- 要点 3（输入与无障碍）：全部为 Spatial Compose `Button`/`Slider` 标准控件，手柄射线+扳机与凝视+捏合走同一回调；最小热区 60 dp、滑块高 60 dp、`contentDescription` 与 `LiveRegion.Polite` 状态播报、FlowRow 自适应、错误中文反馈带恢复按钮。
- 要点 4（诚实边界）：W2 真机开关/同屏/同步时序尚待头显验收（编译 + 单测已过）；即使 W2 异常，Stage HUD 包含全部功能，主闭环不依赖 W2。
- 视觉：三表面布局示意（W1 左、W2 右、Stage 中央透视）+ 调节叠图详情图；W2 无真机截图，**本页不要放合成 W2 截图冒充真机**，现场以头显实时投屏为准。
- 配图来源：
  - 绝对路径：`/Users/ln/Developer/Personal/tracing-table-xr/store/detail-3.jpg`（2560×1440，详情图 3：透明度/大小/旋转调节）
  - 源仓相对路径：`store/detail-3.jpg`
  - 装配证据：`/Users/ln/Developer/Personal/tracing-table-xr/app/src/main/kotlin/dev/spacepro/tracing/TracingApp.kt`（窗口 DSL 58–73 行）、`TraceConsoleWindow.kt`、`TraceSession.kt`、`app/src/test/kotlin/dev/spacepro/tracing/TraceConsoleLogicTest.kt`

### S7 · 完成度与质量门禁：27 个测试、0 FAIL、可离线复现

- 要点 1：离线验收命令 `./gradlew --offline testDebugUnitTest assembleDebug`（JDK 21 Temurin + Android SDK 35 + Gradle 8.13）；6 个测试类 27 例 0 失败/0 错误/0 跳过：几何 9、准星像素 3、场景朝向 2、倒计时 5、确定性浸泡 3、窗口逻辑 5；另有 3 个 androidTest 设备用例待头显运行。
- 要点 2：产物 debug APK ≈ 30.0 MiB、unsigned release ≈ 23.7 MiB；`aapt2 dump permissions` 合并权限仅 `SPATIAL_DATA` + 自动内部权限；`vibelab_check.py` **PASS 25 · WARN 1 · FAIL 0**；`zipalign -c -P 16` 与原生库 16 KB ELF 对齐 PASS。
- 要点 3：工程化：GitHub Actions CI（Ubuntu + JDK 21 + SDK 35，跑单测 + assembleRelease + Python 物料脚本语法检查并上传 APK/结果）；30 分钟真机浸泡协议 `docs/SOAK_CHECKLIST.md`（每 5 分钟动作、`dumpsys meminfo/logcat/gfxinfo` 采集与通过判据、风险到代码位置审计表）。
- 要点 4：交付物齐全：MIT LICENSE、中英 `PRIVACY.md`、`THIRD_PARTY_NOTICES.md`、`vibelab.yaml` 提交底稿、`store/` 全套精确尺寸物料、README/SPEC/ROADSHOW/SOAK 四份文档，且明确列出"仍需头显验证"的 8 项。
- 视觉：左侧测试/检查数字大字号卡片（27 / 0 / 25 / 0），右侧选图窗口商店图或 CI/终端截图（赛前可截一张本机测试通过终端图，存为 `docs/roadshow/assets/tracing-table-test-result.png` 后引用；**该截图需现场真实运行后生成，不得伪造**）。
- 配图来源：
  - 绝对路径：`/Users/ln/Developer/Personal/tracing-table-xr/store/detail-1.jpg`（选图窗口商店图）
  - 证据文档：`/Users/ln/Developer/Personal/tracing-table-xr/README.md`（测试与自检节）、`/Users/ln/Developer/Personal/tracing-table-xr/docs/SPEC.md` §8、`/Users/ln/Developer/Personal/tracing-table-xr/docs/SOAK_CHECKLIST.md`、`/Users/ln/Developer/Personal/tracing-table-xr/.github/workflows/ci.yml`

### S8 · 开源生态：从官方示例到可复用的空间工具链与应用舰队

- 要点 1（谱系与署名）：描图台是 `pico-space-pro-kit` 的 `examples/tracing-table`（提交 `114d087`）的独立开源打包；共享几何 `Geometry.kt` 逐字 vendored（MIT，文件头 + `THIRD_PARTY_NOTICES.md` 署名），构建不引用仓库外路径；应用代码与全部原创素材（银杏线稿、SVG 纸层、Blender 翡翠铅笔模型、三层 1024 图标源）均 MIT。
- 要点 2（工具链生态）：同一生态提供 `vibelab-starter` 规则与检查器（25 项门禁）、`pico-space-pro-kit` 的 `spacepro` 超级 CLI（Go 静态二进制 + 64 项 MCP 工具、`spatial-lint` 30 条空间 UI 规则、无根无线桥接、`spacepro xr capture-shot/capture-video` 一键真机截图录屏），以及官方 `@picoxr/pico-cli` 与 PICO-Intelligent-Plugins Agent 插件。
- 要点 3（应用舰队）：Boulea7 名下十余个公开空间作品同口径开源——WordSpace 空间单词卡、FocusSpace 专注舱、CloudBreath 云息、Lamp Letters 灯下回信、SpatialFiles 空间文件、Meme Museum 抽象名画馆、TraceSpace 临摹台、Laser Party、PhotoSpace 空间相册等；描图台是其中唯一聚焦"纸面毫米描图"的垂直创作工具。
- 要点 4（邀请与路线）：仓库 `https://github.com/Boulea7/tracing-table-xr` 开放 Issues/PR；赛后公开真机 100 mm 精度标定报告、完成 W2 真机验收与 30 分钟 soak 记录，规划笔迹导出、多图层与相机辅助；欢迎评委与开发者基于 vendored 几何和窗口模式二次创作。
- 视觉：生态视频封面（七款真机空间应用合集预览）+ 底部一行仓库徽章式链接。
- 配图来源：
  - 绝对路径：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/media/pico-space-pro-ecosystem-showcase-preview.webp`（实测 840×472；pico-space-pro-kit v0.3.0 生态集锦封面，1080p30 集锦见该仓 Release v0.3.0）
  - 备选：`/Users/ln/Developer/Personal/tracing-table-xr/store/square-poster-1024.jpg`
  - 舰队清单出处：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`

**幻灯片制作与导出**：8 页全部导出 PDF（16:9）与 PNG 各一份，放讲台笔记本桌面专用文件夹；PDF 用于无 PPT 环境兜底，PNG 用于直接全屏看图。所有图片在笔记本上本地副本一份（建议目录 `~/Desktop/tracing-roadshow-backup/`，把上述 11 个图片文件与 `calibration/ginkgo.svg` 拷入），现场不依赖任何网络。

---

## 3. 真机演示步骤（赛前准备 + 台上操作）

### 3.1 赛前 T-1 天 / T-30 分钟准备清单

**设备与安装**

1. PICO Space Pro（B3110 / PICO OS 6）电量 ≥80%，外置算力盒接 100 W PD 充电器或满电；检查分体式聚合光纤线两端插紧（头显端与算力盒端），线径细、接头处不要受力。
2. 安装当前构建 APK：优先 `app/build/outputs/apk/debug/app-debug.apk`（约 30.0 MiB，AGP debug 签名）或最终签名 release；用官方 `pico-cli` 或 `adb install -r` 安装；应用库确认出现「描图台」（系统语言中文时）。安装包与 APK 原件在笔记本留一份，供现场重装。
3. 手柄 2 支电量充足、已配对（主路径用右手柄）；同时确认眼手交互默认可用（无手柄时的兜底路径）。
4. 确认投屏链路并**在赛场实际网络下复测**：首选赛前验证过的 PICO 互联（Space Pro 专用桌面端 20.6.7，要求 PICO OS V6.3.0+）投屏/4K 虚拟屏；或用本套件 `spacepro xr capture-video` / 采集卡链路。准备 USB-C / USB-A 数据线作为有线兜底（本套件仓有无根 USB 反向与 NCM 链路文档）。投屏分辨率设为 1920×1080 以上，确认大屏能看清准星与滑块数值。
5. 笔记本打开：幻灯片 PDF（8 页）、素材备份目录、仓库 README 页面（离线可提前 `git` 打开本地 `/Users/ln/Developer/Personal/tracing-table-xr/README.md`）、测试结果终端（赛前跑一次并保留输出窗口或截图）。

**物理道具（决定演示成败）**

6. 用 `/Users/ln/Developer/Personal/tracing-table-xr/calibration/ginkgo.svg` 按 **100×100 mm 实际尺寸**打印：打印对话框选"实际大小 / 100%"、关闭"适应页面"；打印后用尺量方框边长必须 = 100 mm（误差 >2 mm 重打）。在方框上明确标出三个取角点：左上、右上、左下（建议用细马克笔点小十字，角点本身要落在准星中心留空区内）。
7. 纸张用美纹纸胶带**四角固定**在桌面中央（防止取角/描线时移动；1 mm 基准移动阈值会触发失效撤销）；桌面光照均匀、无强反光、无彩色杂物；优先浅色木桌或中性桌面，纸面与桌面有适度对比。
8. 另备一张深色纸（或深色垫板）+ 同尺寸框，用于准星亮/暗对比的口头加分项；备一把直尺/卷尺（问答 Q2 证明精度核验方法）、一支削好的铅笔、一张已有几笔笔迹的练习纸（用于"隐藏参考图看笔迹"节拍，赛前先在银杏图上描几笔）。
9. 备第二张同款 100 mm 打印纸（防污/防丢）、备用胶带、充电宝/充电器。

**彩排与状态确认**

10. 按本脚本完整彩排至少 3 遍，重点练 1:15–1:45 的倒计时取角节奏；记录三次取角平均耗时与成功率，确定现场用手柄还是凝视+捏合（建议手柄射线，投屏可见射线、最稳）。
11. 首次 `SPATIAL_DATA` 授权在彩排时完成并选"允许"；确认拒绝路径的引导文案不必现场触发。
12. 按 `/Users/ln/Developer/Personal/tracing-table-xr/docs/SOAK_CHECKLIST.md` 跑完 30 分钟浸泡并留存记录（PID、`dumpsys meminfo/logcat/gfxinfo` 检查点、W2 反复开关 ≥10 次与双窗口同步）；路演当天启动后先做一次完整"选图→标定→调图→隐藏→W2→退出"循环确认状态。
13. 赛前 5 分钟：头显唤醒并停在应用库；笔记本投屏与幻灯片就位；手机/手表计时（或让后台同事按本脚本时间码举牌：1:05、1:45、2:10、2:30 四个关键切换点）。

### 3.2 台上正式演示步骤（与 §1 脚本一一对应）

1. **0:00–0:25 开场**：W1 已在大屏投屏；举校准纸讲问题与主张（S1→S2 待命）。
2. **0:25–0:45 技术铺垫**：切 S3/S5 讲设备能力与准星设计；此时头显可戴在头上或手持，不影响。
3. **0:45–1:05 启动选图**：戴稳头显（或由演示者佩戴），手柄射线操作 W1：展示银杏预览 → 点「标定纸面」→（如需）允许空间数据权限 → 进入 Stage。
4. **1:05–1:15 平面识别**：缓慢环顾桌面 5–10 秒，直到 HUD 状态提示可取点；准星随视线移动、中心可见纸角。
5. **1:15–1:45 三次取角**：每次点「倒计时取点」后**立即**把准星中心移到目标角并保持到末拍；顺序左上 → 右上 → 左下；观察 HUD 角点 chips 与文案推进；第三点后银杏图落纸。
6. **1:45–1:55 稳定性与失效语义**：转头验证叠加稳定；口头讲 300 ms / 1 mm 失效规则（不要真的移动胶带固定的纸）。
7. **1:55–2:10 调图与验线**：透明度（拖到约 60% 再回 38%）→ 大小 120% 回 100% → 旋转 +5° 回 0° → 隐藏参考图 → 铅笔描/指笔迹 → 显示恢复。
8. **2:10–2:30 多窗口**：打开 W2 → 指认 chips/状态/10×10 cm → 在 W2 拖大小到约 130% 展示 Stage 同步 → W2 隐藏/显示 → 关闭 W2（或保持）。
9. **2:30–2:55 工程生态**：退出 Stage 回 W1；切笔记本/幻灯片 S7/S8 讲测试、门禁、MIT 与生态；可让大屏停在海报。
10. **2:55–3:00 收尾**：举纸 + 口号 + 致谢；引导评委到体验区/问答环节。

**后台配合建议**：一名同事负责投屏链路与切屏（按时间码切 S3/S5/S7/S8 与素材），一名同事负责道具与计时；演示者全程只看头显与口播，不操作电脑。

---

## 4. 失败兜底手册（设备没反应 / 演示异常怎么办）

> 总原则：**台上不调试、不构建、不翻设置超过 30 秒**。所有异常按 L0 预防 → L1 30 秒自助 → L2 演示降级 → L3 全素材模式四级处理；每一级都有对应的话术，保证 3 分钟叙事不断。核心闭环（W1 选图 + Stage 取角调图）与增强项（W2、现场选图）解耦：W2 失败不影响主流程，标定失败有素材与讲解兜底，设备全死有 8 页幻灯片完整承载叙事。

### 4.1 分级响应

**L0 — 预防（赛前完成，见 §3.1）**：满电、插电、光纤线插紧、授权预授、投屏复测、道具固定、三遍彩排、30 分钟 soak、素材本地副本、APK 留底。

**L1 — 30 秒自助（演示者/后台可独立完成，不打断口播节奏）**：

| 症状 | 30 秒处置 | 台上话术（可直接说） |
| --- | --- | --- |
| 头显黑屏/没反应 | 按电源键唤醒；确认外置算力盒有电、光纤线两端插紧；看头显指示灯 | "设备刚进入休眠，我唤醒一下——我们继续。" |
| 手柄射线不出现/扳机无效 | 放下手柄，改用**凝视+捏合**（眼手交互是系统默认路径，所有控件同一回调）；或按手柄 Home 键唤醒/重连 | "我用裸手凝视捏合来操作，这也是系统的标准输入路径。" |
| 投屏大屏卡住/黑屏，但头显里画面正常 | 后台切投屏源或重启 PICO 互联投屏（≤20 s）；演示继续，评委可看头显透视或等投屏恢复；同时把笔记本素材图全屏备用 | "投屏链路切一下，头显里的实时画面不受影响。" |
| W1 窗口无响应/应用卡住 | 按系统主页键回应用库，重新点「描图台」（W1 是普通平面窗口，重启成本低；若已在 Stage 中标定，重进需重新取角，直接走 L2） | "我们重新进入应用，主窗口状态很轻量。" |
| 权限弹窗误拒/找不到授权 | W1 界面有"去设置"引导；或后台在头显设置 → 应用 → 描图台 → 权限 → 空间数据允许；超过 30 秒则跳过现场授权，用已授权的备用路径/素材 | "权限是系统级弹窗，我们彩排时已经授权过；这里不影响我讲解权限设计。" |
| 滑块拖不动 | 改用滑块 −/＋ 步进按钮（1% 步进）或手柄射线点按；换输入路径 | "我用步进按钮精确调节，一度、百分之一都可以。" |

**L2 — 演示降级（核心环节失败时，保叙事、保真实）**：

| 症状 | 处置 | 话术与画面替代 |
| --- | --- | --- |
| 平面跟踪迟迟不识别纸面 | 把纸移到桌面中央、确认胶带固定、光照均匀；退出 Stage 再进（重启平面 provider，代码有进程级 provider 锁串行化）；缓慢环顾范围扩大到桌面与墙面；换浅色桌面/深色垫板对比 | "平面检测需要几秒建图，我换个角度让它多看一会儿——这正是我们在 SOAK 协议里记录的真实环节。" 若 40 秒仍无命中：进入素材讲解 |
| 三次取角两次以上失败/几何不合法 | 检查是否对准了方框角点而非纸边；倒计时开始后立刻移到角点保持；确认两条边在 2 cm–3 m、三点近似直角（用 100 mm 标准框天然满足）；利用"保留已取角"只补失败的角 | "几何校验在拦一个不合法的取点——这是故意的防错设计，错误会给中文提示并允许重试。" 若 1:45 前仍未完成三点：**停止现场标定**，切 `store/detail-2.jpg` 讲三点流程，把省下的时间用于 W1 真实选图操作与 S4 技术页 |
| 标定成功但叠加位置明显偏 | 不反复微调；口头说明手动取角误差是已知边界，赛后用 100 mm 校准图 + 卷尺出精度报告；继续演示调节/隐藏（这些不依赖绝对精度也能展示交互） | "手动瞄准的精度受房间光照和取角影响，所以我们不夸大毫米承诺，而是用标准校准图和卷尺做可复现验收。" |
| W2 打不开 / 不同步 / 找不到窗口 | **只尝试一次**「状态窗」按钮；失败即放弃 W2 现场演示，全程用 Stage HUD（P2 包含全部取角与调节功能）；切 S6 时如实说明 W2 是新增窗口、真机验收在赛后 | "第二状态窗是我们这次新增的仪表台，真机行为还在验收清单上；不过舞台内的控制台包含全部功能，主流程不依赖它。"（这与 Q2/Q3 口径一致，诚实反而是加分项） |
| 应用闪退/Stage 崩溃 | 后台用 `adb logcat -b crash` 或 `spacepro` 采集（若链路在）；演示者重启应用从 W1 进入；若时间已过 2:10，直接切工程生态段 | "我们的浸泡协议就是为了捕捉这类问题；今天先继续，崩溃日志会后公开在 Issues。" |
| 笔记本切屏失败/幻灯片打不开 | 用备份 PNG 图片逐张全屏（`~/Desktop/tracing-roadshow-backup/`）；或直接用源仓图片在预览器打开；技术数字口头报 | "素材都在本地，我们直接看原图。" |

**L3 — 设备完全不可用（死机/无法启动/现场无设备）**：

1. 长按头显电源键约 10 秒强制重启（分体机若头显无响应，可对算力盒长按电源）；重启到应用库约需 60–90 秒。**这段时间不停讲**：切 S3→S4→S7，把设备能力、技术链路、测试门禁讲完（正好填满 90 秒）。
2. 重启后若应用可启动：从 W1 选图窗开始做"轻量真机演示"（启动、银杏预览、文件选择器、权限页），标定环节用 `detail-2/3/5.jpg` 与 `reticle.webp` 配合讲解，并明确标注这些是离屏渲染/合成物料。
3. 若设备在 3 分钟内无法恢复：**切换为全幻灯片 + 素材模式**，8 页 deck 本身就是完整叙事（问题→设备能力→技术链路→准星→多窗口→质量→生态→邀请），演示者用打印纸与铅笔做实物配合；结尾明确邀请评委到展台/赛后体验真机，并留下仓库地址与联系方式（GitHub Issues）。
4. 若赛场有备用 PICO Space Pro 或同伴机：赛前可预装同一 APK 并完成授权与一次标定彩排，作为热备机；切换时直接在备机继续（道具纸可复用）。

### 4.2 现场绝对不要做的事

- 不要在台上执行 `./gradlew`、`adb` 调试、改设置、重装 APK（这些是赛前/后台动作）。
- 不要把 `docs/media/*.webp` 或 `store/detail-5.jpg` 称为"真机截图"——它们是 API 35 离屏渲染帧与合成纸底对比，图内/文档已标注；被问及时按 Q1/Q3 诚实说明。
- 不要报未经实测的精度数字（如"误差 1 mm"）；代码里的 1 mm 是**基准变动失效阈值**，不是测量精度。
- 不要反复点击失效的 W2 按钮或反复重标定超过两次——失败本身按"真实交互/防错演示"叙事处理。
- 不要使用任何第三方 IP 名称或受版权保护的角色/品牌梗作为演示文案、幻灯片或口播（本套件已全部规避；现场即兴也请注意）。

---

## 5. 评委 10 个刁钻问题与回答（技术与生态角度）

> 回答口径：先给直接结论，再给代码/物料/数字证据，最后给现场动作或诚实边界。所有数字与源仓文档一致；不知道的真机数据不编造。

**Q1（选型拷问）：为什么用 Kotlin + Spatial Compose 原生开发，而不是 Unity 或 WebXR？PICO Space Pro 的哪些独有能力是其他路线拿不到的？**

答：因为这个应用的核心是"系统级空间感知 + 多窗口工作台"，原生路线能最直接、最完整地调用 PICO Spatial SDK 6.3.4：`PlaneTrackingManager` 的锚点事件与平面三角形、`HMDTrackingProvider` 头姿数据流、`WindowContainer/Stage/AttachmentPanel` 容器 DSL、Spatial Compose 的 `Button/Slider` 与 Cloud Crystal 材质体系，版本由 `spatialBom = "6.3.4"` 锁定，每个调用都能在源码里 grep 到行号（SPEC §3 表格）。Unity 路线也能做平面检测，但双 `WindowContainer` + Mixed Stage 三面板 + 进程级共享状态这套多表面协同，用 Compose 状态模型实现成本最低、测试最好写（`TraceConsoleLogicTest` 直接测共享状态纯逻辑）。WebXR/WebSpatial 适合跨平台内容，但拿不到 PICO 原生窗口容器与 Spatial SDK 的全部 SensePack 能力。我们没有否定其他路线——套件仓里同时有 `unity-spatial`、`webspatial-react`、`webxr-webspatial` 示例；描图台选择原生，是因为它要把"标定可靠性 + 多窗口"做到可测试的深度。

**Q2（精度拷问）：你一直说"真实尺寸、毫米级"，但三点是手动瞄准的，手一抖误差可能就有几毫米甚至一厘米。到底精度多少？敢现场用尺量吗？**

答：我不会在没有真机测量时报一个精度数字——那是不诚实的。代码保证的是几何与校验的正确性：坐标全程米制，三点确定纸面坐标系，边长限定 2 cm–3 m，第三点直角偏差超过边长 42% 拒绝取点，头姿 300 ms 不新鲜或基准移动超过 1 mm 就撤销叠加。注意这个 1 mm 是"平面基准变动的失效阈值"，不是标定精度承诺。验证方法是随仓的 100×100 mm 银杏校准图：按实际尺寸打印、标方框、取三个角，然后用直尺/卷尺量边中点和叶柄的偏差，再从侧面和正面检查对齐；协议写在 README 和 `docs/SOAK_CHECKLIST.md` 里，JVM 层有 9 个几何测试加 2000 个随机朝向周期保证状态机正确，但 JVM 测试替代不了物理测量。今天现场可以用这张打印框做取角演示；赛后我们会公开一份带测量数据的真机精度报告。如果评委现在愿意，问答后我们可以在展台用卷尺一起量。

**Q3（诚实边界/演示风险）：你们自己的文档写着第二窗口 W2"尚未真机验收"、物理精度"仍需头显验证"。那今天路演凭什么让我们相信作品是完成的？现场演示崩了怎么办？**

答：因为我们把"已验证"和"待验证"分得很清楚，并且为现场准备了分级兜底。已验证的是：当前源码在本机 JDK 21 + Android SDK 35 下离线构建通过（debug 与 unsigned release），27 个 JVM 测试 0 失败，Vibe Lab 检查 25 项 PASS、0 FAIL，权限清单经 `aapt2` 核验，APK 对齐通过，商店物料全部精确尺寸。待真机的三项——W2 同屏行为、物理标定精度、佩戴准星辨识——我们没有用合成图冒充真机截图，`detail-5.jpg` 和 `reticle.webp` 都明确标注是离屏渲染/合成对比。今天 3 分钟的主流程（启动、授权、透视、三次取角、调图、隐藏笔迹）就是在这台 Space Pro 上现场真实操作；W2 即使现场异常，Stage HUD 包含全部功能，主闭环不依赖它；设备若完全不可用，我们有 8 页幻灯片和本地素材完整承载叙事，并且赛后/展台可以继续真机体验。完成度 10 分评的是可构建、可测试、物料齐、边界诚实——这些我们都有证据。

**Q4（原创性/套壳拷问）：这个应用是不是把 PICO 官方 kit 的示例换了个皮？你的核心贡献到底是什么？**

答：它确实源自本团队开源套件 `pico-space-pro-kit` 的 `examples/tracing-table`（提交 `114d087`），我们在 README、`vibelab.yaml` 头注释和 `THIRD_PARTY_NOTICES.md` 里都明确署名，共享的射线求交 `Geometry.kt` 是逐字 vendored 的 MIT 文件。我们不声称发明平面跟踪或射线算法——那是 PICO SDK 和既有几何的能力。独立成仓后的产品化增量有四块：第一，把三点标定做成带完整校验、中文引导、倒计时状态机和失效语义（300 ms / 1 mm / 边界覆盖）的可靠流程，并有 27 个测试守护；第二，专门设计了亮暗纸上都可辨识的开口双色准星，用生产绘制代码 + 像素对比度测试锁定几何；第三，新增第二个 `WindowContainer` 校准状态窗与进程级 `TraceSession`，形成主窗-仪表窗-Stage 的多窗口工作台；第四，补齐了选图三入口与 U 盘恢复、隐私政策、CI、Vibe Lab 门禁、全套精确尺寸商店物料和四份工程文档。官方示例是"能跑的样例"，描图台是"可发布、可审计、可复现验收的产品"——这正是 Vibe Lab 生态里开源打包的价值。

**Q5（生态内重复拷问）：你们舰队里已经有一个"临摹台 TraceSpace"，功能看起来更全——16 张线稿、中英双语、185 个测试、笔迹档案。为什么又做一个描图台？是不是重复造轮子、刷仓库数量？**

答：两个作品定位和来源不同，不是重复。TraceSpace（`Boulea7/tracespace-xr`，包名 `io.github.boulea7.tracespace`，Apache-2.0）是更早的、功能面更广的 MR 临摹产品：16 张原创线稿、五色、双语、键盘四通道、标定档案跨会话恢复、GazeDrop 目录集成、185 个 JVM 测试，走的是"大而全的创作台"路线。描图台 Tracing Table（`dev.spacepro.tracing`，MIT）是把套件里的 `examples/tracing-table` 按国区商店标准独立打包的**聚焦版**：单一银杏校准叙事、100 mm 可测量校准图、开口准星像素测试、双窗口共享状态、27 个高针对性测试、全套 Vibe Lab 精确物料与诚实的验证边界。它的价值是作为"技术与生态"的干净样本：代码量小、证据链短、每个能力都能 grep 到行、每个未验证项都列明。舰队里还有 WordSpace、FocusSpace、SpatialFiles 等不同场景，仓库清单和首次发布提交 ID 都公开在 `docs/PUBLISHED_REPOS.md`，任何人可以核对；我们不靠数量充数，每个仓库都是独立可构建的作品，且共享同一套工具链与质量门禁。

**Q6（隐私安全拷问）：XR 应用要空间数据权限，意味着它能拿到我房间的平面结构和头位姿。凭什么相信它不扫描我的家、不上传我的画稿？"没有联网权限"怎么验证，会不会有 SDK 偷偷联网？**

答：可以自行审计，而且证据是硬的。第一，对构建产物跑 `aapt2 dump permissions`，合并 Manifest 只有 `com.picovr.permission.SPATIAL_DATA` 一个功能权限，加上 AGP/AndroidX 自动生成的内部 receiver 权限；没有 `INTERNET`、相机、麦克风、共享存储权限。第二，主源码没有任何网络客户端、URL 连接或统计 SDK；Gradle 依赖只在构建期从 google()/mavenCentral()/PICO Maven 拉取，运行时不联网——你可以用 `grep -r "http" app/src/main` 和网络监控复核。第三，参考图经系统 SAF 获得单个 content URI 的读授权，用 Android `ImageDecoder` 在本机解码（长边 ≤2048、转 sRGB）；平面三角形和头姿只在 Stage 运行期间存于内存用于求交渲染，不写盘、不外发。第四，唯一持久化是"上次所选文档"的 URI 字符串（且仅当提供方支持持久授权），换图或选内置线稿会释放授权并清除，`allowBackup=false`，清应用数据即删除。中英全文隐私政策在 `PRIVACY.md`，与 Manifest 和代码行为一致；代码 MIT，欢迎安全审计。

**Q7（性能稳定性拷问）：50 毫秒轮询、平面三角形遍历、Android Canvas 离屏准星、双窗口加三个面板同屏，在 Space Pro 上帧率、发热和 30 分钟稳定性如何？有真机数据吗？**

答：状态机层面我们做了确定性浸泡：`TraceSoakTest` 用固定种子跑 2000 个随机朝向标定周期并注入坏取点、模拟 36000 个 50 ms tick（正好 30 分钟）头姿时间线、5000 次重置，断言标定列表有界（最多 3 角）、平面 Map 按 UUID 增删、帧合法、无异常。资源生命周期上：跟踪协程在 Stage 离开组合时取消，`finally` 里退订平面监听、移除头姿监听、停止两个 provider（全部 `runCatching`），PICO 平面 provider 用进程级锁串行启停；ECS 实体在 `TraceStage.close()` 分离销毁；倒计时是键控 `LaunchedEffect`，暂停即重置；图片解码有 2048 上限且过期结果按 generation 丢弃。渲染负载很轻：参考图是单个透明 `AttachmentPanel` 上的 Canvas 位图，准星是 8 个矩形的小面板，HUD 是标准 Compose。但我必须诚实：JVM 测试证明不了原生句柄、帧时间和温控降频，所以 `docs/SOAK_CHECKLIST.md` 准备了完整真机协议——每 5 分钟动作与观察、`dumpsys meminfo/gfxinfo` 采集、PSS 稳态与通过判据、W2 反复开关 10 次；这是赛前必须完成的真机交付物，今天路演的连续演示也是一次真实的短时浸泡。真机数据我们会在赛后公开。

**Q8（AI 开发与版权拷问）：Vibe Lab 鼓励用 AI Agent 开发，这个项目多少代码是 AI 写的？AI 生成的代码和素材，版权与质量怎么保证？**

答：这个项目确实是"人定产品与验收、AI Agent 辅助实现与文档"的协作产物——PICO Space Program 和官方 `pico-cli` 本身就把 Claude Code、Codex 等 Agent 列为支持工具，这正是 Vibe Lab 的方式。但质量不依赖"谁写的"，而依赖可复现的门禁：所有代码在公开 Git 仓库，离线构建 + 27 个测试 + CI + Vibe Lab 25 项检查 + 权限/对齐核验，任何贡献者（包括 AI）的改动都要过这些命令；关键几何与失效规则是纯 Kotlin 且有针对性测试。版权方面：应用代码以 MIT 发布（Copyright (c) 2026 Boulea7）；vendored 的 `Geometry.kt` 同为 MIT 并逐字保留来源署名；内置银杏线稿是原创矢量、图标与翡翠铅笔模型由本仓 `artwork/` 的 SVG + Blender 脚本（`pencil.py`、`render_icon.py`）生成，三层 1024 图标源文件可复用；没有使用任何第三方 IP 角色、商标素材或受版权保护的图片。`THIRD_PARTY_NOTICES.md` 列出全部第三方声明。我们对 AI 辅助的态度是：AI 是工具，测试、构建、隐私清单和诚实文档才是交付物。

**Q9（平台锁定/可移植拷问）：只支持 arm64-v8a、minSdk 35、界面只有简体中文，是不是只能在刚发布的 Space Pro 上跑？SDK 一升级或换平台怎么办？**

答：聚焦首发设备是刻意的赛事与工程选择：PICO Spatial SDK 6.3.4 的空间容器与 SensePack 能力、16 KB 原生库对齐、API 35 都是这一代 PICO Space Pro / PICO OS 6 的基线；只出 arm64-v8a 也让 APK 更小（release 约 23.7 MiB）、对齐与测试更确定。代码结构为可移植留了边界：空间感知集中在 `TraceTracking.kt`（PICO provider 适配），标定数学在纯 Kotlin 的 `TraceGeometry.kt` 与 vendored `Geometry.kt`（无 Android/SDK 依赖，9+9 个测试在 JVM 跑），状态与调节映射在 `TraceSession`/`TraceAdjustments` 纯逻辑里——换运行时只需重写 provider 适配层和渲染面板层，几何与状态机可直接复用。国际化方面：应用名随系统语言显示「描图台」/「Tracing Table」，界面文案目前集中为简体中文（文案常量与 `TraceConsoleLogicTest` 的中文断言在一起，抽取 strings 是低成本后续）；我们在 SPEC 限制节明确写了"无英文界面、不支持手机/其他 XR 设备"，不做过度承诺。SDK 升级走版本锁定 + CI 复跑 + 浸泡协议，和生态里其他仓库同一套流程。

**Q10（可持续性/生态拷问）：MIT 全开源、无账号、无内购、无云服务，你们图什么？赛后这个项目还维护吗？这么多仓库会不会都是参赛一次性作品？**

答：对我们来说，比赛是验证"空间原生工具"工作流的机会，开源是这个生态的正确分发方式——PICO 官方工具链、Vibe Lab 检查器、WebSpatial SDK、我们的套件与应用舰队都是公开仓库，社区可以审计、复用、提 Issue。描图台的赛后路线是具体的、已写进文档的：第一，执行并公开真机精度标定报告（100 mm 校准图 + 卷尺数据）；第二，完成 W2 真机验收与 30 分钟 soak 记录；第三，按 Issues 反馈做笔迹导出、多图层、相机/透视辅助；第四，随 PICO SDK 版本与商店字段（运营主体、隐私 URL、分级）完成国区上架。维护不是口头承诺：同一作者的 `pico-space-pro-kit` 持续迭代（已有 v0.3.0 Release 与生态集锦），舰队仓库在 2026-12-04 经 `gh` 核实全部 PUBLIC 并记录了首次发布提交 ID，本工作流还在为每个作品维护申报稿、验收规格与故障库。这个应用没有商业模式负担——它不收集数据、不依赖服务器，因此可以长期免费维护；如果未来做增值（如高级素材包），核心描图闭环与几何内核仍会保持 MIT。

---

## 6. 物料与路径索引（演讲者/后台速查）

**本套件**

- 本文件：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/tracing-table-xr-tech.md`
- 源仓通用路演手册：`/Users/ln/Developer/Personal/tracing-table-xr/docs/ROADSHOW.md`
- 产品规格：`/Users/ln/Developer/Personal/tracing-table-xr/docs/SPEC.md`
- 30 分钟浸泡协议：`/Users/ln/Developer/Personal/tracing-table-xr/docs/SOAK_CHECKLIST.md`
- 项目说明（中英）：`/Users/ln/Developer/Personal/tracing-table-xr/README.md`
- 提交底稿：`/Users/ln/Developer/Personal/tracing-table-xr/vibelab.yaml`

**配图（幻灯片与兜底，均已核验存在与尺寸）**

| 用途 | 绝对路径 | 尺寸/性质 |
| --- | --- | --- |
| S1 封面宽海报 | `/Users/ln/Developer/Personal/tracing-table-xr/store/poster-2560x1440.jpg` | 2560×1440 JPG，商店宽海报 |
| S1/S8 图标 | `/Users/ln/Developer/Personal/tracing-table-xr/store/icon-1024.png` | 1024×1024 PNG |
| S8 方海报备选 | `/Users/ln/Developer/Personal/tracing-table-xr/store/square-poster-1024.jpg` | 1024×1024 JPG |
| S2 W1 离屏帧 | `/Users/ln/Developer/Personal/tracing-table-xr/docs/media/tracing-table-entry.webp` | 680×480 WebP，API 35 离屏渲染（标注） |
| S3 权限详情图 | `/Users/ln/Developer/Personal/tracing-table-xr/store/detail-4.jpg` | 2560×1440 JPG |
| S4 三点标定详情图 | `/Users/ln/Developer/Personal/tracing-table-xr/store/detail-2.jpg` | 2560×1440 JPG |
| S5 准星对比 | `/Users/ln/Developer/Personal/tracing-table-xr/docs/media/tracing-table-reticle.webp` | 960×672 WebP，生产代码合成对比（标注） |
| S5 准星商店版 | `/Users/ln/Developer/Personal/tracing-table-xr/store/detail-5.jpg` | 2560×1440 JPG，图内已标注合成纸样 |
| S6 调节详情图 | `/Users/ln/Developer/Personal/tracing-table-xr/store/detail-3.jpg` | 2560×1440 JPG |
| S7 选图详情图 | `/Users/ln/Developer/Personal/tracing-table-xr/store/detail-1.jpg` | 2560×1440 JPG |
| S8 生态封面 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/media/pico-space-pro-ecosystem-showcase-preview.webp` | 840×472 WebP，套件 v0.3.0 集锦封面 |
| 实物校准图 | `/Users/ln/Developer/Personal/tracing-table-xr/calibration/ginkgo.svg` | 100×100 mm 矢量，打印用 |
| 图标素材说明 | `/Users/ln/Developer/Personal/tracing-table-xr/artwork/README.md`、`artwork/pencil.py`、`artwork/paper.svg` | 原创素材生成脚本 |

**设备/赛事事实出处**

- `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/official/LAUNCH_PUBLIC_FACTS.md`（Space Pro 规格、PICO OS 6 能力、PICO Space Program 2026 规则与奖金、官方链接）
- `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`（开源舰队仓库与首次发布提交 ID）
- `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/README.md`（`spacepro` CLI、`spatial-lint`、真机截图录屏命令）

**赛前一键备份素材到讲台笔记本（在 Mac 终端执行，目标目录可按实际调整）**

```sh
mkdir -p ~/Desktop/tracing-roadshow-backup
SRC=/Users/ln/Developer/Personal/tracing-table-xr
KIT=/Users/ln/Developer/Personal/pico-space-pro-kit-claude
cp "$SRC/store/poster-2560x1440.jpg" "$SRC/store/square-poster-1024.jpg" "$SRC/store/icon-1024.png" \
   "$SRC/store/detail-1.jpg" "$SRC/store/detail-2.jpg" "$SRC/store/detail-3.jpg" \
   "$SRC/store/detail-4.jpg" "$SRC/store/detail-5.jpg" \
   "$SRC/docs/media/tracing-table-entry.webp" "$SRC/docs/media/tracing-table-reticle.webp" \
   "$SRC/calibration/ginkgo.svg" \
   "$KIT/docs/media/pico-space-pro-ecosystem-showcase-preview.webp" \
   ~/Desktop/tracing-roadshow-backup/
```

**赛后/答辩常用命令（后台或展台机器，不在台上执行）**

```sh
cd /Users/ln/Developer/Personal/tracing-table-xr
export JAVA_HOME="$HOME/.local/share/mise/installs/java/temurin-21"
export ANDROID_HOME="$HOME/Library/Android/sdk"
./gradlew --offline testDebugUnitTest assembleDebug   # 27 测试 + debug APK
python3 -I <vibelab-starter>/tools/vibelab_check.py .  # PASS 25 · WARN 1 · FAIL 0
# 真机链路（已连设备时）：
adb devices
./gradlew connectedDebugAndroidTest                    # 3 个设备用例
# 本套件 CLI 真机截图/录屏（本机已安装 spacepro，或用主仓 /Users/ln/Developer/Personal/pico-space-pro-kit/bin/spacepro）：
spacepro xr capture-shot --spatial --size 1920x1080 --out ./spacepro-shot.png
spacepro xr capture-video --duration 12 --out ./spacepro-demo.mp4 --preview-gif
```

---

## 7. 终审自检清单（上场前逐项打勾）

- [ ] 8 页幻灯片 PDF + PNG 已导出并在讲台笔记本打开；12 个配图文件已备份到本地目录。
- [ ] 100×100 mm 银杏校准纸已按实际尺寸打印、尺量确认 100 mm、三个角点已标记；备用纸一张。
- [ ] 纸已胶带固定在桌面中央；光照均匀；深色垫板/深纸备选；直尺、铅笔、已描笔迹练习纸就位。
- [ ] Space Pro 电量 ≥80% 或接电；光纤线插紧；手柄电量充足；凝视+捏合路径可用。
- [ ] `SPATIAL_DATA` 已授权；应用从应用库可启动；当天已跑过一次完整闭环。
- [ ] 投屏链路在赛场网络复测，大屏能看清准星与滑块；有线兜底线材就位。
- [ ] APK 与安装命令在笔记本留底；热备机（如有）已预装并授权。
- [ ] 完整彩排 ≥3 遍，取角节奏稳定；后台计时/切屏同事就位，四个关键时间点（1:05 / 1:45 / 2:10 / 2:30）有提示。
- [ ] 主讲人能背出三个诚实边界：合成图非真机截图、精度未实测不报数字、W2 待真机验收。
- [ ] 全部文案与幻灯片无第三方 IP 名称；仓库链接、Issues 渠道可现场展示。
