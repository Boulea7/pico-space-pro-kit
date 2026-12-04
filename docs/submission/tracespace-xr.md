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
