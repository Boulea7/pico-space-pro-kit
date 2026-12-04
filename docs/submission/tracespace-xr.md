# 临摹台 TraceSpace — 比赛申报稿（PICO Space Program 2026 + 第十一届金陀螺奖）

> 用途：可直接粘贴到报名表 / Vibe Lab 表单的申报文案包。产品事实全部来自公开仓库 `/Users/ln/Developer/Personal/tracespace-xr`（GitHub <https://github.com/Boulea7/tracespace-xr>，2026-12-04 经 `gh` 核实 visibility=PUBLIC），依据文件在各节标注。赛事字段与素材规格依据 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/CONTEST_SUBMISSION_FLOW.md`（2026-12-04 核对）与仓库 `docs/VIBELAB_RULES.md` §8。
> 本稿生成于 2026-12-04。标【提交当天】的项须在提交日核对最新状态。稿内不含组长真实姓名、电话、微信、邮箱与团队人数——这些由报名人本人在官网弹窗与 Vibe Lab 表单填写，自动化代理不代提交。

## 一、PICO Space Program 2026（官网报名 + Vibe Lab 字段）

### 1. 作品名

- 正式名称：**临摹台 TraceSpace**（应用内桌面标签「空间描图台」；包名 `io.github.boulea7.tracespace`）。
- 粘贴值：`临摹台 TraceSpace`（Vibe Lab 作品名称 ≤50 字符；官网「提交作品」弹窗的作品名须与 Vibe Lab 完全一致）。
- 依据：`README.md` 标题与首段；`vibelab.yaml` `app.name`；`app/build.gradle.kts` `applicationId`。

### 2. 一句话简介（官网报名「创意简介」，≤100 字；实测 98 字符）

> MR 临摹投影台：选线稿或本地图，三点标定把线稿按真实尺寸投到纸面/墙面描红；透明度、大小、旋转、五色可调，锚点恢复、错位即隐藏；双窗协同，手柄手势眼动键盘均可，离线、Apache-2.0 开源。

- 字数自检：Python `len()` = 98（含标点与英文，未超弹窗 maxlength=100）。
- Vibe Lab「一句话简介」字段限制 ≤80 字符，直接采用 `vibelab.yaml` 现有 slogan（34 字符）：

> MR 空间临摹投影台：选图、三点标定，把线稿按真实尺寸投到纸面描红。

- 依据：`vibelab.yaml` `app.slogan`；字段约束见 `CONTEST_SUBMISSION_FLOW.md` §2.1、§2.2。

### 3. 作品介绍（要求 300–500 字；本稿 499 字符）

> 临摹台 TraceSpace 是面向 PICO Space Pro 的离线 MR 空间临摹/墙绘起型投影台，原生 Spatial Compose 开发。它针对品类通病：对齐不准、标定漂移、重启丢锚、纸动错位。用户可从 16 张原创矢量线稿或本地图片（SAF/U 盘、系统分享、GazeDrop 目录）选图；再用 A4 100 毫米校准格或任意纸张三角做三点标定，构建米制坐标框，半透明线稿即按真实尺寸叠到纸面或墙面。之后可调透明度、大小（25–200%）、旋转（±180°、1° 步进）、五色线稿与边缘增强，可隐藏、锁定防误触、重标二次确认。标定档案原子保存、跨会话恢复；纸移超 1 毫米、锚点移除或三点脱离平面时，叠加 1 秒内隐藏并说明原因：几何未验证，绝不显示错位图像。W1 图库台与 W2 独立控制台双窗口加 Mixed MR 舞台共享同一状态控制器实时同步；裸手捏合、手柄射线、眼动悬停、键盘四通道等价，纯键盘可走完全流程。应用全离线、无账号、不申请联网权限，中英双语切换，支持大字号与实底面板；代码与 16 张线稿 Apache-2.0 开源，核心几何由 185 个 JVM 测试守护。

- 依据：`README.md` 首段与「窗口与界面结构」「当前进度」；`docs/SPEC.md` §1、§5、§6、§8、§9；`vibelab.yaml` `app.description`。
- Vibe Lab「应用简介」（≤1000 字符、受限 Markdown）建议直接粘贴 `vibelab.yaml` 中已写好的 `app.description`：首行已保留【PICO Space Program 参赛作品】前缀，含功能要点、权限口径与仓库链接，无需另写。

### 4. 操作说明（编号步骤；覆盖手柄、手势、眼动、键盘兜底）

以下步骤与 `docs/SPEC.md` §5、§8 的等价输入表，以及 `app/src/main/kotlin/io/github/boulea7/tracespace/ui/stage/PaperStageScreen.kt` 的 `stageKeyBindings` 实现一致。

1. **启动与授权**：在 PICO Space Pro（PICO OS 6）应用库启动「临摹台 TraceSpace」。首启即进入 W1 图库台，默认选中内置「银杏叶」线稿；无需登录，飞行模式可完成全流程（Manifest 不声明 `INTERNET`）。首次点底部「开始标定」时请求 `com.picovr.permission.SPATIAL_DATA`：该权限仅用于设备端平面识别与头姿标定；App 不申请相机权限、不取相机帧（彩色透视由系统 VST 合成），导入图片不出头显。拒绝授权后 W1 显示反馈条并提供「打开系统设置」入口，不进入舞台。
2. **选图（眼动 / 手势 / 手柄 / 键盘）**：在 W1 浏览 16 张内置原创线稿（植物、动物、传统纹样、器物、趣味等，Adaptive 220 dp 自适应网格）。眼动：视线停留卡片出现系统 hover 高亮（PICO Spatial 设计组件的注视交互）；手势：裸手捏合选中并触发一次 ≤20 ms 短触觉；手柄：射线指向卡片、扳机确认；键盘兜底：Tab 移动焦点、Enter/Space 选中、PageUp/PageDown 滚动。也可点「选择图片」经系统 SAF 从本机存储或 U 盘选图（长边 ≤2048 采样解码、复制进应用私有目录并生成缩略图），或经系统「分享 / 打开方式 → 临摹台」接收图片，或在 GazeDrop 收件目录（`Download/GazeDrop`）中选取；损坏图片显示不可读错误态且不替换当前参考。顶部「中 / EN」一键即时切换语言，不重建 Activity、不重启舞台。
3. **校准页（推荐但不强制）**：进入 W1 内「校准页」，可预览并经 FileProvider 分享 A4 300 dpi（2480×3508）校准格 PNG：100 mm 方框 = 1181 px，含四角 L 标记、10 mm 网格与 0–100 mm 刻度。打印时选「实际大小 / 100%」、关闭「适应页面」；打印后尺量方框边长应为 100 mm（误差 >2 mm 重打，或用「大小」微调补偿）。不打印也可用任意 A4 纸 / 笔记本的三个角直接标定。
4. **三点标定（核心空间交互）**：点「开始标定」进入 `TracePaperStage` Mixed 舞台，按 HUD 提示缓慢环顾，让系统识别纸面或墙面平面。屏幕上的开口双色准星是**头部前向射线**与已识别平面索引三角形的最近有界交点（上限 8 m），不是眼动视线——这是保证取点精度与稳定性的刻意设计；眼动用于面板 hover。按「左上 → 右上 → 左下」顺序取三个 L 角：
   - 裸手主路径：注视 HUD「倒计时取点」按钮并捏合，按钮变为「取消倒计时」；3 秒倒计时内转头使准星对准目标角并保持，到 0 自动取点（要求头姿样本 ≤300 ms 新鲜且存在平面命中）；
   - 手柄精确路径：头瞄对准角点后按手柄扳机或 `A` 键立即取点；
   - 键盘兜底：头瞄对准后按 `Space` 或 `Enter` 立即取点（代码忽略长按重复）。
   每点均有校验：跨平面、两角间距不在 2 cm–3 m、顶边偏斜超过 0.42 直角容差、姿态过期，都会给出精确的中英双语拒绝原因，可「重新取点」回到第 1 点；成功时短触觉 + 轻音 + 角点进度图变 Jade 实心。
5. **调整投影**：三点完成后，半透明线稿按真实米制尺寸叠加在纸面（法线抬升 1 mm 防 z-fight，按 0.5 m 基准 AttachmentPanel 缩放、旋转保持比例且不超出标定矩形）。打开 W2「调整控制台」（W1 顶栏「调整窗」；620×720 dp 独立窗口，固定 id `tracespace_console`，最小宽 480 dp 可纵向滚动），或直接用 Stage 底部 556 dp 玻璃 HUD：
   - 不透明度 0–100%（默认 62%，步进 1%）；大小 25–200%（默认 100%）；旋转 −180°…180°（滑块与 −/＋ 按钮各 1°）；
   - 五色线稿：墨黑 `#1F2A28`、靛蓝 `#1F3A8A`、朱红 `#B3342A`、青绿 `#1B6458`、纸白 `#F5F2E9`（ColorMatrix 以亮度着色，保留抗锯齿与透明通道）；
   - 线稿增强开关 + 强度 0–100（Rec.601 亮度 + 阈值曲线，IO 线程处理、按 referenceId + 强度桶缓存，防抖 120 ms）；
   - 输入通道：裸手捏合拖拽滑块；手柄射线拖拽或摇杆；键盘聚焦滑块后 `←/→` 微调 1°、`Shift+←/→` 为 5°（`TraceKit.traceRotationKeyAdjust`）。
6. **描图与防误触**：沿投影线在真实纸上落笔；按 `H` 或点「隐藏参考图」使叠加透明，检查纸上真实笔迹后再显示；按 `L` 或点「锁定」后，变换 / 颜色 / 增强 / 重标控件全部禁用（仅保留隐藏、解锁、退出），防止临摹误触，锁定不影响跟踪与失效检测；按 `R` 或点「重新标定」进入 3 秒二次确认态（「再点一次确认清除当前标定」），确认后清除标定与当前 profile、回到第 1 点，调整参数保留。
7. **保存、恢复与失效**：标定完成即写 `profiles.json`（`*.tmp` → fsync → 原子 rename，保留 `.bak` 轮转，主备皆坏则隔离为 `*.corrupt-<ts>` 并以默认状态启动）。摘头显导致头姿样本 >300 ms 不新鲜时进入 RECOVERING 且不丢 frame；连续中断 >10 s 或平面 provider 停止则判 INVALID(POSE_LOST)。重进 Stage 时，若当前参考有 profile、锚点仍存在、表面位移裁决通过（0.9 mm 不动 / 1.1 mm 动）且三点被当前索引三角形覆盖，自动恢复标定与全部调整并提示「已恢复上次标定」；锚点 REMOVED、basis 位移 >1 mm 或覆盖校验失败时，叠加在 ≤1 s 内 `enabled=false` 并显示原因与「重新标定」，不残留错位图；`am force-stop` 后数据不丢。
8. **多窗口与退出层级**：W1 与 W2 可在 Shared Space 同屏摆放、拖动，W2 调整经共享 `TraceSessionController`（StateFlow + reducer）实时反映到 W1 参考卡摘要与 Stage 叠加。退出：Stage 内 `Esc` / 手柄 `B` / 系统返回手势关闭 Stage（`DisposableEffect` 中关闭 `TraceStage`、停止 50 ms 跟踪协程、释放面板）；W2 用 `Esc` 或关闭按钮；W1 根页系统 Back 退出应用（Android 13+ `OnBackInvokedCallback` 路由：W2 关闭 → Stage 退出 → 页面返回 → 退出）。设置页可切换语言、标准/大字号、实底面板（Reduce Transparency）、减少动效、开关取点触觉与音效；所有可点区域 ≥60 dp 且有 contentDescription。

- 操作依据：`docs/SPEC.md` §5.1–5.7、§8 等价输入表、§6 窗口表；`README.md`「窗口与界面结构」；`app/src/main/kotlin/io/github/boulea7/tracespace/ui/stage/PaperStageScreen.kt:497-545`（Stage 键位）、`ui/console/ConsoleWindow.kt:202-214`（W2 键位）、`ui/components/TraceKit.kt:568-574`（旋转方向键）、`ui/desk/TraceDeskRoot.kt:112-114`（W1 Esc）。
- 诚实边界：裸手端到端、真机标定精度与 30 分钟 soak 尚待 PICO Space Pro 设备验收（见第 11 节）；手势 / 眼动交互由 PICO Spatial SDK 设计组件与系统输入承载，界面树与状态机已有 JVM 测试与截图回归。

### 5. 赛道与作品类型（按官方规则）

- **官网报名意向赛道（三选一，弹窗值 `android`）**：**Spatial 空间应用创作**（Android Kotlin Compose 方向）。映射依据：`CONTEST_SUBMISSION_FLOW.md` §2.1 赛道选项表。
- **官方作品类型（赛规 PDF 四种类型之第 1 类）**：**Android 空间应用**——「使用 Android Spatial SDK 开发的 PICO 空间应用（Kotlin Compose）」。本作品正是 PICO Spatial SDK 6.3.4 + Kotlin Spatial Compose 原生应用，不属于 Unity / Unreal / WebXR 形态。
- **Vibe Lab 平台字段**：技术栈单选 `Android Spatial`（`vibelab.yaml` `build.tech_stack: android_spatial`）；内容分类（作品类型）选「应用」（`app.category: application`，非游戏）；内容标签使用官方预设教育类键 `vibelab_server_vibe_app_tag_education`（对应字典「教育学习」）；特性标签当前如实只勾选「支持手柄」（`build.features: [controller_support]`）——体感追踪 / 手势追踪 / 视线追踪等特性待真机验收通过后再按平台字典增勾，不提前申报；AI IDE 选 `Claude Code`，主要 AI 模型如实填「Claude（Haiku 与 Opus 混合）」。
- 依据：`docs/VIBELAB_RULES.md` §8.1（三赛道、四作品类型逐字口径）、§8.2（材料与准入）；`vibelab.yaml` `app.tags/category`、`build` 段；`CONTEST_SUBMISSION_FLOW.md` §2.2 Vibe Lab 字段表。

### 6. 技术栈与版本

- 语言与构建：Kotlin 2.1.20；Android Gradle Plugin 8.13.2；Gradle 8.13（`gradle/wrapper/gradle-wrapper.properties`）；本地 JDK 21 构建，兼容 Vibe Lab 云端 JDK 17。
- 平台 SDK：PICO Spatial BOM `com.pico.spatial:bom:6.3.4`，模块含 core / foundation / ui.platform / ui.foundation / ui.design / ui.sense / ui.tracking（`gradle/libs.versions.toml`）；Manifest 声明 `pico.spatial.use_experimental_api=1` 与 R1001 三层图标 meta。
- Android 配置：`compileSdk = 35`、`targetSdk = 35`、`minSdk = 32`；ABI 仅 `arm64-v8a`；ELF 16 KB 页对齐；`versionName = "0.1.0"`、`versionCode = 1`（`app/build.gradle.kts:9-18`）。
- 架构与依赖：工程仅一个 Application module；分层依赖方向 `platform → ui → app(controller) → domain/data → kernel`；领域核心为纯 Kotlin（不依赖 Android / Compose / PICO 类型，可直接 JVM 测试）；不引入 Coil/Glide、Room/DataStore、OkHttp/Retrofit、OpenCV/ZXing/AprilTag 及任何分析 / 崩溃 SDK；渲染为单张参考位图 + Android Canvas 绘制到 Spatial `AttachmentPanel`，无 OpenGL / 自定义 shader / 游戏引擎。
- 最近验证（2026-12-04，JDK 21 离线）：`./gradlew --offline testDebugUnitTest assembleRelease` 退出码 0、BUILD SUCCESSFUL；测试 XML 汇总 **25 个测试类 / 185 用例 / 0 failures / 0 errors / 0 skipped**（含 Roborazzi 1.49.0 + Robolectric 4.18.1 的真实 Compose 帧截图测试，测试依赖不打包进 APK）；release 产物 `app/build/outputs/apk/release/app-release-unsigned.apk` 约 **24.44 MiB**；官方自检器 `python3 -I tools/vibelab_check.py` 汇总 **PASS 27 · WARN 1 · FAIL 0**（唯一 WARN 是被 `.gitignore` 忽略的本机 `local.properties` SDK 路径提示）；`tools/make_icon.py --check` 输出 `check: OK`（FAIL=0 WARN=0，最小卡边距 15.1% PASS，R1001 内切圆 alpha=255 红线通过）；`tools` 下 Python 工具套件 66 个 unittest 全 OK。

### 7. 多窗口说明

- **W1 图库台（主窗口）**：Manifest `MainPlanarWindow` 的 Planar `WindowContainer`，默认 1120×820 dp（`pico.spatial.windowcontainer.defaultsize`），可移动 / 缩放；承载图库网格、校准页、设置、隐私政策与语言切换，Launcher 启动即建，根页 Back = 退出应用。
- **W2 调整控制台（第二独立窗口）**：`WindowContainer(id="tracespace_console")`，`WindowContainerSize(620.dp, 720.dp, 480.dp)`；标定状态卡 + 角点进度 + 进入 MR 舞台 CTA + 全部调整控件；由 W1 顶栏「调整窗」或 Stage HUD 按固定 id 路由打开，可独立关闭，反复开关幂等（禁止每次点击新建容器）。
- **TracePaperStage（MR 舞台）**：`Stage(id="TracePaperStage", immersion=Immersion(0,0,100))`，`StageStyle.Mixed` 彩色透视；世界坐标纸面面板按 `PaperFrame` 米制放置（0.5 m 基准缩放、法线 +1 mm），相机锚定 HUD（offset `(0,-0.31,-1.35)` m、556 dp 宽、最高 400 dp 可滚动，锚定失败回退固定坐标）。
- **状态共享**：`TraceApplication` 持有 app 单例 `TraceSessionController`（`SupervisorJob + Main.immediate`，暴露 `StateFlow<TraceSessionState>`），W1 / W2 / Stage 均 collect 同一实例并发 intent；Stage STOPPED 暂停 50 ms 跟踪循环并保留状态，RESUMED 先走恢复校验。多窗口是赛事交互评分的基本要求（`docs/VIBELAB_RULES.md` §8.3 交互体验 15 分关注点含「多窗口是基本要求」）；验收项含 W2 开关 ≥30 次后窗口数 / Compose 树 / Activity 数不增长（`docs/SPEC.md` §6、§12-G）。

### 8. 开源许可

- 产品代码与 16 张原创线稿：**Apache License 2.0**（根 `LICENSE` 为完整 Apache-2.0 全文，版权署名 Copyright (c) 2026 Boulea7；`app/src/main/assets/lineart/LICENSES.md` 逐张登记 16 张线稿原创、Apache-2.0）。
- 标定 / 跟踪内核：MIT 参考内核原样快照入库 `third_party/tracing-kernel/upstream/`（8 个上游源文件 + `LICENSE-MIT`，上游 commit `564f960658dfb8496219bfaf56e196412d5e2b40`），不参与 Gradle 编译；直接移植的文件头注明 `Adapted from pico-space-pro-kit examples/tracing-table (MIT)`；完整清单与移植说明见 `THIRD_PARTY_NOTICES.md`。
- 素材 / 音频 / 字体：商店图标与海报由 `tools/` 下 Pillow 脚本从项目自绘源生成（无第三方美术资产）；三类反馈提示音由 `tools/gen_commit_cue.py` 代码合成并以 CC0 贡献；海报中文字体 Noto Sans SC 为 SIL OFL 1.1（字体与许可随 `tools/fonts/`）；界面图标为自绘 Compose VectorDrawable；全部来源与许可台账见 `ASSET_CREDITS.md`。
- 仓库公开可访问：<https://github.com/Boulea7/tracespace-xr>（2026-12-04 `gh repo view` 核实 `visibility: PUBLIC`、默认分支 `main`）。

### 9. 仓库地址与 Commit ID

- GitHub 仓库地址（Vibe Lab 必填，发布后不可改动）：`https://github.com/Boulea7/tracespace-xr`；仓库可见性：公开（`vibelab.yaml` `build.repo_visibility: public`）。
- Commit ID 台账位置：团队文档 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md` 第 15 行登记本作品**首次发布时**的 main 头：`c9bacca2611ae67a0655a6b2fc714edba097968d`（完整 40 位）。
- 2026-12-04 本机只读核对：tracespace-xr 工作树无未提交改动；本地 `main` 与 `origin/main` 均为 `c9bacca2611ae67a0655a6b2fc714edba097968d`，该提交为 `chore: remove machine-specific paths before publishing`，与台账一致。
- 【提交当天必填】按 `PUBLISHED_REPOS.md` 说明，后续迭代会产生新提交，**比赛提交以提交当天最新 main 为准**：在仓库根执行 `git rev-parse main`（或 `git rev-parse HEAD`）取完整 40 位十六进制 SHA，填入 Vibe Lab「GitHub Commit ID」与官网确认材料；并保证 Vibe Lab 云端打包的 Commit、截止前最后一次有效提交与评审锁定版本三者一致（依据 `CONTEST_SUBMISSION_FLOW.md` §2.2、§2.6；`docs/VIBELAB_RULES.md` §8.2）。若提交前有新提交，须同步更新本稿本节与 `vibelab.yaml` 的 `build.commit_sha`（或交由 PICO CLI 使用本地 HEAD）。

### 10. 素材清单与规格自检（真实文件路径）

以下文件均在 `/Users/ln/Developer/Personal/tracespace-xr/` 内；尺寸与字节数为 2026-12-04 用 macOS `sips -g pixelWidth -g pixelHeight` 与 `stat -f%z` 逐张实测：

| 用途 | 仓库相对路径 | 实测规格 | 官方规格 | 自检结论 |
| --- | --- | --- | --- | --- |
| 作品图标 | `store/icon-1024.jpg` | 1024×1024 JPG，52,906 B（≈0.05 MiB） | 1024×1024，JPG/JPEG，≤4 MB（赛事必备，前端接受 PNG） | PASS |
| 宽幅宣传海报 | `store/poster-2560x1440.jpg` | 2560×1440（16:9）JPG，306,214 B（≈0.29 MiB） | 2560×1440 16:9 JPG ≤5 MB，必填 | PASS |
| 方形海报 | `store/square-poster-1024.jpg` | 1024×1024 JPG，55,414 B（≈0.05 MiB） | 赛规要求 1:1 1024×1024 JPG ≤5 MB | PASS |
| 详情图 1（MR 合成示意） | `store/detail-1.jpg` | 2560×1440 JPG，296,584 B（≈0.28 MiB） | 16:9 2560×1440，JPG/PNG，单张 ≤5 MB，1–7 张 | 规格 PASS；内容为带常驻「示意 / Illustration」徽标的程序合成图，非真机截图 |
| 详情图 2（W1 图库中文真实帧） | `store/detail-2.jpg` | 2560×1440 JPG，333,640 B（≈0.31 MiB） | 同上 | PASS |
| 详情图 3（W1 图库 English 真实帧） | `store/detail-3.jpg` | 2560×1440 JPG，321,436 B（≈0.30 MiB） | 同上 | PASS |
| 详情图 4（Stage 三点标定 HUD） | `store/detail-4.jpg` | 2560×1440 JPG，243,962 B（≈0.23 MiB） | 同上 | PASS |
| 详情图 5（W2 控制台调整态） | `store/detail-5.jpg` | 2560×1440 JPG，265,919 B（≈0.25 MiB） | 同上 | PASS |
| 详情图 6（W2 配色 / 增强） | `store/detail-6.jpg` | 2560×1440 JPG，275,406 B（≈0.26 MiB） | 同上 | PASS |
| 详情图 7（W2 锁定态） | `store/detail-7.jpg` | 2560×1440 JPG，263,471 B（≈0.25 MiB） | 同上 | PASS |
| MR 合成母版 | `store/detail-mr-tracing.jpg` | 2560×1440 JPG，294,855 B | 内部母版（detail-1 同源），不直接上传 | 台账见 `store/source/PAPER_SOURCES.md` |
| 图标源（透明 PNG 母版） | `store/source/icon-source-1024.png` | 1024×1024 PNG，96,471 B | `tools/draw_icon_source.py` 4× 超采样手绘原创 | 无文字 / emoji / 第三方素材 |
| 备选品牌源 | `store/source/tracespace-ginkgo-1024.png` | 1024×1024 PNG，108,393 B | 银杏母题备选源，与内置线稿「银杏纹样」同源 | 原创 Apache-2.0 |
| JVM 真实 Compose 帧（6 张母版） | `store/screens/real-library-zh.png`、`real-library-en.png`（均 2240×1640）；`real-calibration-step-zh.png`（2240×1640）；`real-console-adjusted-zh.png`、`real-console-ink-zh.png`、`real-console-locked-zh.png`（均 1240×1440） | PNG，245–825 KB | 详情图生成母版，本身不满足 CLI 精确 2560×1440 校验 | 由 Roborazzi + Robolectric 渲染真实界面树 |
| 包内 R1001 三层图标 | `app/src/main/res/drawable/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`、`app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`、`app/src/main/res/values/drawables_3d.xml` | PXRC-Package-R1001 三层 + SDF 掩码 | 云端打包与启动器图标要求 | `make_icon.py --check` OK |

- 详情组叙事顺序（`vibelab.yaml` `detail_images` 与 `store/README.md` 一致）：1 MR 核心合成示意 → 2 图库中文 → 3 图库 English → 4 三点标定 HUD（AIM_TR、角点进度右对齐）→ 5 W2 调整态（72% / 115% / -12°）→ 6 五色与边缘增强 → 7 锁定态。
- 演示视频：`vibelab.yaml` `videos: []`；已用 `find` 核实仓库内当前无 `.mp4/.mov` 视频、无 `docs/soak*` 报告。Vibe Lab 视频为选填（最多 3 个、MP4、≤500 MB、1080p/1440p、每组须有 2560×1440 封面）。建议按 `docs/SPEC.md` §12-I 在真机窗口补拍 <3 分钟真实实录（前 15 秒为「A4 三角标定 → 银杏线稿精确叠加 → 落笔」闭环），补拍后把路径填入本节与第二节第 15 条。
- 物料再生命令与规格说明见 `store/README.md`（`tools/draw_icon_source.py` → `make_icon.py` → `make_poster.py` → `make_mr_composite.py` → `make_detail_series.py`）；素材许可台账见 `ASSET_CREDITS.md` 与 `store/source/PAPER_SOURCES.md`。

### 11. 已知限制（诚实声明）

1. **真机验收尚未完成（提交前最重要事项）**：MR Stage 的 PlaneTracking 订阅与 3.5 s 快照竞争、50 ms HMD 头姿循环与时间戳一致性、平面识别时延、三点标定倒计时 / 扳机 / Space / 裸手取点端到端、打印 100 mm 校准格实测误差（目标边长 ≤3 mm、偏差 ≤5 mm，覆盖亮白纸 / 深色卡纸 / 浅色墙面 × 光照）、裸手无手柄全流程、W2 开关 30 次、30 分钟 soak（0 崩溃 / 0 ANR、PSS 末段增长 <20%、无热 throttling）与 force-stop 后 profile 恢复，截至 2026-12-04 均未在 PICO Space Pro 真机执行（本轮不运行 adb）。已完成的是代码接线、25 类 185 JVM 用例、JDK21 离线 release 构建与官方 checker。`README.md`「当前进度」对应两条复选框保持未勾选；`vibelab.yaml` 特性标签因此只申报 `controller_support`。按 `docs/SPEC.md` §13 里程碑，真机 Day9–10 为 12/9–12/14，可预约 12/11–13 或 12/18 飞书真机时段；若精度或 soak 不达标，按 SPEC §11「不达标不得带已知错位提交」处理。
2. **物料性质如实标注**：`store/detail-1.jpg` / `detail-mr-tracing.jpg` 是程序生成的 MR 示意图（程序纸面 + 同源银杏路径 + L 角标 + 准星），常驻「示意 / Illustration」徽标，不是真机截图；`detail-2..7` 是 JVM 渲染的真实 Compose 界面帧而非头显截屏。真机 2560×1440 截图（MR 描图 hook、选图、A4 校准页分享、三点标定、W1+W2 双窗真实透视）待补；替换槽位时必须保留合成图徽标与 `PAPER_SOURCES.md` 台账的真实性，不得把合成图改标为实拍（`store/README.md`「Before submission」）。
3. **眼动口径**：眼动追踪仅用于面板 / 按钮的系统 hover 聚焦；标定取点瞄准使用头部前向射线（`docs/SPEC.md` §5.4 准星定义、§10 明确「眼动追踪取点」在 v1.0 范围外）。
4. **功能边界（v1.0 明确不做，无半成品入口）**：曲面墙 / 柱面 warp 与透视畸变校正（仅支持平面）；AprilTag / 二维码自动检测重定位；OpenCV 边缘检测、线稿矢量化、图片 / 笔迹导出（App 不采集用户笔迹，作品是真实纸上的笔迹）；课程库、视频教程、TTS 语音引导；云图库、账号、云同步、订阅、付费 DLC、内购、排行榜、社交、多人协作 / 共享标定；任何网络请求、遥测、崩溃上报（不申请 INTERNET）；Full Space 独占沉浸（本作为 Shared Space 空间应用 + Mixed 透视 Stage）。
5. **版本与申报信息**：版本名 `0.1.0` 为开发里程碑版本；暂无演示视频。报名所需组长真实姓名、团队人数（含组长 ≤4）、开发者 / 团队名称、手机号、微信、邮箱不在本稿中，须由报名人本人填写；官网作品确认弹窗的手机号须与报名记录匹配。
6. **仓库文档小滞后（不影响代码与评审版本）**：`README.md` 进度清单中「仓库推送到 GitHub 并冻结 40 位 commit SHA」一项的说明文字仍写「全部仅在本地、无 remote，推送需用户授权」，与当前实际状态（仓库已由授权脚本公开、`origin/main` 与本地同为 `c9bacca`）不一致；提交前可更新该复选框文字，无需改动产品代码。

## 二、第十一届金陀螺奖申报包

### 12. 建议参评类目（官方 14 类中选 1）

**首选类目：第 6 类「年度最佳 XR 技术创新」**（类目最终名称以报名表单实时显示为准；14 个类目依据 `CONTEST_SUBMISSION_FLOW.md` §3.3 对官方启动长图的逐个数出与核对）。

选择理由：

1. 本作品的核心壁垒是**可验证的 XR 空间对齐技术**，而非硬件、内容量或 AI 生成：它把 MR 临摹 / 墙绘起型品类普遍存在的标定漂移、重启锚点重置、纸被碰动后错位问题，落成带冻结数学常量（边限 2 cm–3 m、头姿新鲜 300 ms、漂移裁决 1 mm、直角容差 0.42、射线上限 8 m）、五类精确拒绝原因状态机与索引三角形覆盖求交的纯 Kotlin 标定内核，并有 25 个测试类 185 个 JVM 用例锁定关键路径与边界。
2. 技术形态完整覆盖评审三维度中的「技术创新」：原生 Android Spatial SDK 6.3.4（Spatial Compose）双 Planar 窗口 + Mixed Stage、PICO PlaneTracking 与 50 ms 头姿循环、米制 AttachmentPanel 投影、锚点持久化与跨会话恢复；同时真实桌面临摹与墙面起型场景支撑「产品体验」与「应用价值」。
3. 项目以 Apache-2.0 开源、MIT 内核来源与全部素材许可台账齐备、物料与自检脚本工程化，具备行业复用与二次开发价值，契合技术创新类评选对自研深度与可验证性的偏好。
4. 排除其他类目：本作为软件应用，不选硬件 / 光学 / 微显示 / AI 眼镜 / AI+AR 眼镜 / 机器人遥操作数采；运行时不含 AI 生成模型（线稿增强为 Rec.601 经典图像处理），AI 仅为创作工具并在 Vibe Lab 如实披露，故不选第 8 类「年度最佳 AI 3D 应用」；非游戏 / 影视 / LBE 内容，不选第 9–11 类；非企业主体奖项，不选第 13–14 类。
5. **备选第 12 类「VR/AR 创新之星」**（偏创新产品 / 团队口径）：若报名表单允许一件作品报多个类目、或第 6 类措辞 / 归属与表单不一致，可兼报或改投该类；是否可多选以表单为准（`CONTEST_SUBMISSION_FLOW.md` §3.3、§5.3 已记录长图与倒计时文在第 9 类措辞上存在差异）。

时间提醒：金陀螺报名截止 **2026-12-06**（硬窗口，早于 Space Program 的 12-19 09:00），须由申报人本人用微信打开官方启动文 <https://www.vrtuoluo.cn/546329.html> 或倒计时文 <https://www.vrtuoluo.cn/546549.html> 中的报名二维码 /「阅读原文」表单完成；本稿不代提交。

### 13. 作品介绍（约 200 字；粘贴块实测 212 字符，含标点与英文，其中中文汉字 123 个）

> 临摹台 TraceSpace 是 PICO Space Pro 离线 MR 临摹投影台：选 16 张原创线稿或本地图，三点标定把线稿按真实尺寸投到纸/墙描红。核心是严格失效的标定内核：300ms 姿态新鲜、1mm 漂移裁决、三角形覆盖求交、锚点跨会话恢复；纸动/丢锚即隐藏叠加，绝不显示错位图像。原生双窗加 Mixed 舞台，手势/手柄/眼动/键盘四通道等价；全离线、无账号、Apache-2.0 开源，185 项测试护航。

- 事实依据同第一节第 3、6、11 节；字数口径为写作目标，表单若有严格字数限制以实时表单为准并可压缩为 Vibe Lab 98 字版本。

### 14. 技术亮点 5 条

1. **严格可测的三点标定内核**：`PaperFrame.fromMarks` 冻结几何公式（中心 / right / up / normal / 宽高）与 `CalibrationMachine` 不可变状态机（有效命中 → 姿态新鲜 → 同平面 → 边限 → 偏斜 → 高度，五类拒绝带精确原因）；覆盖判定遍历索引网格全部三角形（Möller–Trumbore 最近命中 + 1 mm 容差）。纯 Kotlin 核心零 Android 依赖，25 个测试类 185 用例 0 失败，含几何边界值、坏 JSON 恢复、双语键齐全与校准页 100 mm = 1181 px 常量测试。依据：`docs/SPEC.md` §7.3、`app/src/main/kotlin/io/github/boulea7/tracespace/core/Geometry.kt`、`CalibrationMachine.kt`、`README.md` 领域核心与测试段。
2. **「几何未验证即隐藏」的失效语义与锚点恢复**：300 ms 头姿新鲜度、1 mm 基准漂移裁决、10 s 中断宽限（RECOVERING 不丢 frame）；锚点 REMOVED / basis 位移 >1 mm / 三点不被覆盖三类失效 ≤1 s 关闭叠加并给双语引导；`CalibrationProfile` + `AnchorCodec` 完成锚点局部坐标 ↔ 世界往返与恢复前置校验；`JsonFileStore` 写 `*.tmp`→fsync→rename、`.bak` 轮转、主备皆坏隔离 `*.corrupt-<ts>`，force-stop 后数据不丢。依据：`docs/SPEC.md` §5.6、§7.2；`spatial/stage/StagePlaneRoom.kt`、`StageProfileBridge.kt`、`CalibrationBridge.kt`；`core/Profile.kt`、`Codec.kt`、`Store.kt`。
3. **原生 Spatial Compose 三表面空间架构与多窗口**：W1 图库台（1120×820 dp 主 Planar）+ W2 调整控制台（620×720 dp、固定 id `tracespace_console`、幂等开关）+ `TracePaperStage`（Mixed、`Immersion(0,0,100)`）；应用单例 `TraceSessionController`（StateFlow + `TraceSessionReducer`）统一三表面状态与 clamp 不变量；白色液态玻璃令牌（Glass v1 颜色 / 圆角 / 字阶 + Jade `#1B6458` 纸色板）、可点区域 ≥60 dp、中英双语经自研 `TraceCopy` 即时切换不重建 Activity、大字号 / 实底面板 / 减少动效无障碍。依据：`ui/TraceApp.kt`、`ui/desk/TraceDeskRoot.kt`、`ui/console/ConsoleWindow.kt`、`ui/stage/PaperStageScreen.kt`、`ui/theme/tokens/TraceTokens.kt`、`docs/SPEC.md` §4、§6、§8。
4. **米制 MR 渲染与跟踪运行时接线**：生产代码中唯一引用 `com.pico.spatial.*` 跟踪 API 的边界是 `PicoStageTrackingSources`（PlaneTracking 订阅 / HMD 头姿）；`StageTrackingRunner` 以 50 ms（20 Hz）循环驱动、进程级 Mutex 串行化平面访问、处理 3.5 s `loadAllAnchors` 快照竞争并在 finally 释放；`StageScene` 用 `SpatialView` 三 AttachmentPanel 按 `PaperFrame` 米制放置参考图（法线抬 1 mm、scale = frame/0.5 m、旋转保比例），`ColorMatrix` 五色着色与增强位图 LRU 缓存；头部 8 m 有界射线驱动四段双色开口准星（中心留空让纸角透出）。依据：`docs/RUNTIME_WIRING.md`、`spatial/stage/` 目录 14 个文件、`docs/SPEC.md` §5.4、§9。
5. **离线隐私、四通道输入等价与开源工程化**：Manifest 仅声明 `com.picovr.permission.SPATIAL_DATA`，无 INTERNET / 相机 / 麦克风 / 存储全量权限；选图三通道（SAF 含 U 盘、VIEW/SEND 系统分享、GazeDrop `Download/GazeDrop` 目录）且导入即复制私有副本；裸手捏合、手柄射线 / 扳机 / `A`、眼动 hover、物理键盘（Space/Enter 取点、H/L/R/Esc、方向键 ±1°、Shift ±5°、Tab + Enter/Space）等价，纯键盘可完成选图→标定→调整→退出全流程；Apache-2.0 开源 + MIT 内核快照 + CC0 合成音效 + OFL 字体台账；图标 / 海报 / 7 张详情图由 Pillow 脚本与 Roborazzi JVM 真实帧管线确定性生成，官方 `vibelab_check.py` PASS 27 · WARN 1 · FAIL 0，release APK 24.44 MiB、arm64-v8a、zipalign 与 16 KB PT_LOAD 对齐通过。依据：`README.md` 隐私 / 许可 / 构建段、`PRIVACY.md`、`ASSET_CREDITS.md`、`THIRD_PARTY_NOTICES.md`、`store/README.md`、`tools/vibelab_check.py`。

### 15. 海报与演示素材路径（金陀螺材料复用）

- 宽幅主视觉海报（16:9，2560×1440 JPG，306,214 B）：`/Users/ln/Developer/Personal/tracespace-xr/store/poster-2560x1440.jpg`
- 方形主视觉（1:1，1024×1024 JPG，55,414 B）：`/Users/ln/Developer/Personal/tracespace-xr/store/square-poster-1024.jpg`
- 应用图标（1024×1024 JPG，52,906 B；透明源 `store/source/icon-source-1024.png`）：`/Users/ln/Developer/Personal/tracespace-xr/store/icon-1024.jpg`
- 详情 / 截图组 7 张（均精确 2560×1440 JPG、≤0.32 MiB）：`/Users/ln/Developer/Personal/tracespace-xr/store/detail-1.jpg` 至 `/Users/ln/Developer/Personal/tracespace-xr/store/detail-7.jpg`
- 真实界面母版帧 6 张（Roborazzi JVM 渲染）：`/Users/ln/Developer/Personal/tracespace-xr/store/screens/real-library-zh.png`、`real-library-en.png`、`real-calibration-step-zh.png`、`real-console-adjusted-zh.png`、`real-console-ink-zh.png`、`real-console-locked-zh.png`
- 演示视频：**仓库当前无视频文件**（`vibelab.yaml` `videos: []`，已 find 核实）。建议提交金陀螺前补 1–3 分钟 PICO Space Pro 真机真实运行实录（含头显视角与核心交互：A4 三角标定 → 银杏线稿米制叠加 → 落笔 → W2 调整 → 失效隐藏），MP4 1080p/1440p；若 12-06 前无法完成，先提交上述图片与 GitHub 链接，并在表单备注视频可后补 / 提供公开视频链接（表单字段与附件规格以实际表单为准）。
- 公开资料链接：仓库 <https://github.com/Boulea7/tracespace-xr>（含 `README.md`、`docs/SPEC.md`、`docs/RUNTIME_WIRING.md`、中英双语 `PRIVACY.md`、`ASSET_CREDITS.md`）。

## 三、路演三句话（2026-12-26 北京决赛路演备用）

1. 临摹台 TraceSpace 把一张打印的 100 毫米校准格变成 MR 标尺：选图、三点标定，任何线稿都能按真实尺寸精确投到纸面和墙面。
2. 针对品类最痛的漂移与错位，我们用 185 个自动化测试守护标定状态机：纸动 1 毫米或锚点丢失，投影立刻隐藏——永远不显示错误的图像。
3. 它完全离线、无账号、Apache-2.0 开源，双窗口支持手势、手柄、眼动与键盘，让每个人在真实纸面上临摹、在真实墙面上起型。

> 路演演示建议（依据 `docs/SPEC.md` §12-I 与 `store/README.md` 设备里程碑）：现场前 15 秒闭环为「展示 A4 100 mm 校准格 → W1 选银杏线稿 → 三点标定 → 线稿精确叠加 → 沿投影落笔」，再切 W2 演示透明度 / 旋转 / 五色 / 锁定与移纸失效隐藏；若真机验收未完成，路演不得用 `detail-1` 合成示意图冒充真机画面。

## 附：提交前核对清单（团队内部使用，不粘贴进申报表）

- [ ] **金陀螺（最先，12-06 截止）**：申报人本人用微信打开官方文章二维码或「阅读原文」进入表单，先核对 14 类目实际名称与是否可多选；类目填「年度最佳 XR 技术创新」（备选「VR/AR 创新之星」）；粘贴第二节第 13 条 200 字介绍与第 14 条技术亮点，上传第 15 条素材；保存回执 / 截图。
- [ ] **Space Program 官网报名弹窗（免登录）**：本人填写组长真实姓名、团队人数（≤4）、开发者 / 团队名称、11 位手机号、微信、邮箱；「创意简介」粘贴第 2 节 98 字版本；意向赛道选 `android`（Spatial 空间应用创作）；勾选《参赛条款》《隐私政策》。
- [ ] **真机调试预约（如需）**：飞书多维表 12 字段由团队每人分别填写、团队名与报名一致；选 12/11–13 或 12/18 的 10:00–12:00 / 13:00–15:00 / 15:00–17:00 时段与北京 / 上海 / 广州工区；完成精度、soak、裸手验收并补真机截图与演示视频。
- [ ] **材料冻结（建议 12-17）**：若仓库有新提交，在 tracespace-xr 根目录执行 `git rev-parse main` 取最新 40 位 SHA，更新本稿第 9 节与 Vibe Lab 表单；用最新 main 跑 `./gradlew --offline assembleRelease testDebugUnitTest` 与 `python3 -I tools/vibelab_check.py`，确认 APK 与 Commit 对应。
- [ ] **Vibe Lab 发布（PICO SSO 本人登录）**：作品名「临摹台 TraceSpace」；一句话用 34 字 slogan；应用简介用 `vibelab.yaml` `app.description`；版本名 `0.1.0`（重新提审须换版本名）；技术栈 Android Spatial；分类应用；标签教育学习；特性标签仅在真机验证后增勾；素材按第 10 节路径上传；GitHub 填公开仓库与 40 位 Commit。
- [ ] **官网「提交作品」确认弹窗**：手机号与报名记录匹配；作品名与 Vibe Lab 一致；GitHub 链接 `https://github.com/Boulea7/tracespace-xr`；「是否均已提交 Vibe Lab」选是；保存提交码 / 回执。
- [ ] **发布前合规自检**：所有粘贴文本不含个人信息、联系方式、密钥、本机绝对路径与内部流程信息；图片不含未授权第三方素材；`detail-1` 保留「示意」徽标；不提及任何第三方竞品品牌或受版权保护的角色名称。

## 来源与口径说明

- 产品事实来源（均在 `tracespace-xr` 仓库内，只读核对，未修改仓库）：`README.md`、`vibelab.yaml`、`store/README.md`、`store/` 全部图片与 `store/screens/`、`docs/SPEC.md`、`docs/VIBELAB_RULES.md`、`docs/RUNTIME_WIRING.md`、`PRIVACY.md`、`LICENSE`、`THIRD_PARTY_NOTICES.md`、`ASSET_CREDITS.md`、`app/build.gradle.kts`、`gradle/libs.versions.toml`、`gradle/wrapper/gradle-wrapper.properties`、`app/src/main/kotlin/io/github/boulea7/tracespace/` 下 `core/`、`i18n/`、`ui/`、`spatial/stage/` 源码。
- 赛事字段、素材规格、14 类目与时间线来源：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/CONTEST_SUBMISSION_FLOW.md`（2026-12-04 匿名只读核对稿）；Commit 台账：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`。
- 任务提及的仓库内 `docs/ROADSHOW.md` 不存在（`tracespace-xr/docs/` 仅有 `PRIVACY.md`、`RUNTIME_WIRING.md`、`SPEC.md`、`VIBELAB_RULES.md`；全仓与 kit docs 检索无 tracespace 专属 ROADSHOW 文件）；第三节路演三句话为本稿依据仓库已核实事实新拟。
- 本文件是团队内部申报工作稿，写入位置在 `pico-space-pro-kit-claude/docs/submission/`；其中各引用块（`>` 开头）为可直接粘贴的公开文案，其余为依据、自检与内部核对项，粘贴时不要把内部路径与清单带入申报表。
