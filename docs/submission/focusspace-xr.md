# 专注舱 FocusSpace — 比赛申报稿（可直接粘贴）

> 用途：PICO Space Program 2026（官网报名弹窗 + Vibe Lab 作品字段 + 官网作品确认）与第十一届金陀螺奖申报。
> 事实口径：全部功能、规格、数字均来自公开仓库 `https://github.com/Boulea7/focusspace-xr`（本机路径 `~/Developer/Personal/focusspace-xr`），引用为仓库内相对路径；核对日期 2026-12-04。
> 本稿不含姓名、手机号、微信、邮箱等个人信息；报名所需组长实名与联系方式由申报人本人在表单中填写，所有提交动作由本人完成。

---

## 一、PICO Space Program 申报内容

### 1. 作品名

**FocusSpace 专注舱**。与 `vibelab.yaml` 的 `app.name` 一致（≤50 字符）；官网报名、Vibe Lab 作品名、官网「提交作品」确认与真机预约表必须使用同一名称。

### 2. 一句话简介（报名弹窗「创意简介」，≤100 字）

专注舱 FocusSpace 是 PICO Space Pro 上的空间专注工具：番茄钟、五轨白噪音与原创电子木鱼同处一扇液态玻璃窗口，注视捏合即敲，手柄键盘等价，完全离线、零权限、MIT 开源。

> Vibe Lab「一句话简介」字段（≤80 字符）直接使用 `vibelab.yaml` 现有 slogan：
> 「PICO Space Pro 空间专注舱：番茄钟、五轨白噪音与可交互电子木鱼，完全离线。」

### 3. 作品介绍（300–500 字）

专注舱 FocusSpace 是为 PICO Space Pro（PICO OS 6、Spatial SDK 6.3.4）原生打造的空间专注工具，把番茄计时、五轨白噪音混音与原创暖木电子木鱼收进同一扇白色液态玻璃窗口。

电子木鱼是主面板最大可交互件：注视捏合即敲，三种合成音色、180 毫秒回弹、暖金光效粒子、短触觉、计数与 2 秒连击同步反馈；音效可独立静音，不影响计数。

四个真实空间表面：W1 主台（1120×720 dp，宽屏双栏、窄窗单栏回退）、W2 统计窗（四大数字、近 7 日图、月历打卡、最近 20 条）、设置子窗与底部胶囊，共享同一状态流、实时联动。

功能闭环完整：番茄钟支持 25/5、50/10 与 1–120 分钟自定义、2/4/6 轮长休，时间戳计时在暂停、后台与恢复下不丢状态；五轨声景（雨/林鸟/风为 CC0 音频，白噪/棕噪合成）独立混音、800 毫秒淡入淡出；休息含方块 4-4-4-4、4-7-8、共振呼吸引导。

眼动捏合、手柄扳机、键盘三通道等价；60 dp 热区、大字号、高对比、减动效与中英双语照顾长时间佩戴。应用完全离线、零权限、无账号、无数据收集，MIT 开源，15 个测试类、117 用例全绿，美术与物料均原创生成。

---

### 4. 操作说明（编号步骤；眼动/手势、手柄、键盘三通道等价）

> 源码事实依据：`docs/ROADSHOW.md` §2.2–§2.4（逐步骤 Runbook 与已核对键位表）、`docs/SPEC.md` §5、`README.md`「三通道操作与键盘映射」。路径均为仓库 `focusspace-xr` 内相对路径。

1. **启动**：在 PICO 头显应用列表选择「专注舱」，进入 W1 主台（`MainPlanarWindow`，默认 1120×720 dp）：顶栏为品牌名、「统计」、「中/EN」与设置齿轮；左栏计时环与番茄配置，右栏木鱼与五轨声景，底部常驻「开始专注」主 CTA。
2. **配置番茄钟（可选）**：注视「25/5」「50/10」或「自定义」分段，待控件高亮后捏合选中；自定义滑块可设专注 1–120 分钟、短休 1–30 分钟、长休 5–60 分钟，轮次可选每 2/4/6 个专注块一次长休。等价操作：手柄射线指向控件扣扳机；滑块聚焦后用键盘方向键微调（Shift 大步进）。
3. **开始 / 暂停 / 继续**：注视底部「开始专注」，高亮后捏合（或手柄扳机；键盘 `Space` / `Enter`）。计时环变蓝倒数，显示「专注中」与「第 n/4 轮」，配置锁定；捏合「暂停」冻结环与数字，再捏合「继续」无缝接续（键盘 `Space` 切换）。
4. **敲击电子木鱼（核心交互）**：注视右侧原创木鱼本体，捏合敲击（或手柄射线对准木鱼扣扳机；键盘 `K` 可连按，长按重复被忽略）。每次敲击同时产生：合成木鱼声（三音色之一）、鱼身 180 ms 回弹、暖金光环与粒子、约 18 ms 短触觉、「今日 N 击」递增；2 秒窗口内连敲显示「连击 x2…x5」，x5 为金色增强徽章。
5. **木鱼调音与缩放**：在木鱼卡或设置中切换「清亮 / 低沉 / 引磬」三种音色（切换即试敲）；用「A− / A+」、缩放滑块或双指张合在 0.8–1.4 倍间缩放（键盘 `[` / `]`，步进 0.05）。「木鱼音效」开关可独立持久化静音；静音后敲击的回弹、光效、触觉、计数与连击全部照常。
6. **五轨声景混音**：在声景卡逐轨打开「雨 / 林鸟 / 风 / 白噪 / 棕噪」，拖动音量滑块（键盘聚焦后 `←/→` ±5%，`Shift+←/→` ±10%）；多轨可任意叠加，开关与音量有 800 ms 淡入淡出，快速连点开关不丢声道。
7. **完成与休息闭环**：专注块自然到点后出现完成面板、完成轻铃与成功触觉，自动进入短休；若在设置中开启呼吸引导，呼吸环按方块 4-4-4-4（或 4-7-8、共振 5.5 次/分）显示吸气/呼气相位，相位切换有轻铃；可捏合「跳过休息」。需提前结束时捏合「结束」，在确认卡选「结束并记录」（键盘 `Esc` 打开确认、`Enter` 确认；实际专注 ≥60 秒计入分钟与打卡）。
8. **查看统计 W2**：捏合顶栏「统计」按钮（或键盘 `S`）打开独立 W2 窗口：四大数字、近 7 日柱状图、可翻月历（不可翻到当前月之后）与最近 20 条记录；捏合月历箭头翻月，捏合「关闭窗口」或按手柄 `B` / 键盘 `Esc` 返回 W1。
9. **双语与设置**：点顶栏或底部胶囊的「EN / 中」即时切换中英，全 UI 文案跟随且不重建窗口；点齿轮（键盘 `G`）打开设置 Subwindow，可改语言、大字号（1.15×）、降低透明度实底高对比、减少动效、触觉与提示音、木鱼音色与缩放、呼吸模式，并可经确认后清空全部统计；`Esc` / 手柄 `B` 逐层关闭。
10. **返回与输入兜底**：W2、设置、确认卡、完成面板等各层均可用手柄 `B` 或键盘 `Esc` 按统一优先级链逐层返回（`FocusController.handleBack()`；`platform/LaunchActivity.kt` 同时注册 Android 13+ OnBackInvoked 与 API 32 `onBackPressed`）。若注视/捏合不稳定（佩戴、瞳距、环境光影响），全程可用手柄射线+扳机或已配对物理键盘完成全部主流程；键盘映射总表：`Space/Enter` 主操作、`K` 木鱼、`S` 统计、`G` 设置、`[`/`]` 木鱼缩放、方向键调滑块、`Esc` 返回。

### 5. 赛道与作品类型（按官方规则映射）

- **参赛赛道**：PICO Space Program 2026 报名弹窗三选一中的 `android` ——「Spatial 空间应用创作」（官方字段映射见 `pico-space-pro-kit-claude/docs/handoff/CONTEST_SUBMISSION_FLOW.md` §2.1：`android` 对应 Android Kotlin Compose，Vibe Lab 技术栈选 Android Spatial）。
- **Vibe Lab 内容分类**：应用（`vibelab.yaml` `category: application`，非游戏）。
- **内容标签**：`vibelab.yaml` 已声明 `vibelab_server_vibe_app_tag_productivity`（对应预设字典「办公效率」）；提交时可按登录后实时表单补充「实用工具」「教育学习」等自定义标签（最多 10 个，每个 ≤10 字符，以实时校验为准）。
- **技术栈字段**：Android Spatial（`vibelab.yaml` `build.tech_stack: android_spatial`）。
- **特性标签（建议口径）**：按 `vibelab.yaml` `features` 保守声明「支持手柄」（`controller_support`）。眼动注视高亮与裸手捏合经由 PICO Spatial 标准控件的 hover/click 输入链实现（`ui/FocusDesk.kt` 中 `spatialHoverEffect()` + `clickable`；源码核对见 `docs/ROADSHOW.md` §2.4），应用不申请眼动/手部运行时权限、不读取眼动或关节数据（`docs/SPEC.md` §4.2、§10）；是否加勾「手势追踪/视线追踪」，以提交当天 Space Pro 真机输入矩阵验证结果为准（见第 12 节）。
- **AI 创作披露**（Vibe Lab 表单字段，`vibelab.yaml` 已如实填写）：AI IDE/创作工具 = Claude Code；主要 AI 模型 = Claude（haiku 与 opus 混合：大扇出实现以 haiku 为主力，关键步骤与终审由 opus 完成）。

### 6. 技术栈与版本

- **目标平台**：PICO Space Pro，PICO OS 6；PICO Spatial SDK BOM **6.3.4**（`com.pico.spatial:bom:6.3.4`，`vibelab.yaml` `spatial.sdk`；Manifest 声明 `pico.spatial.use_experimental_api=1`）；Spatial Compose 与 `com.pico.spatial.ui.design` 官方控件。
- **语言与构建**：Kotlin 2.1.20、Android Gradle Plugin 8.13.2、Gradle Wrapper；compileSdk / targetSdk **35**、minSdk **32**；仅打包 `arm64-v8a`；`packaging.jniLibs.useLegacyPackaging=false`，原生库 16 KB 页对齐（`README.md`「环境前置」、`app/build.gradle.kts`、`gradle/libs.versions.toml`）。
- **版本**：`versionName = "0.1.0"`、`versionCode = 1`（`app/build.gradle.kts` 第 17–18 行）；`vibelab.yaml` `version.name: "0.1.0"`，版本说明见其 `version.notes`。
- **云端构建口径**：Vibe Lab 云打包固定 JDK 17 执行 `./gradlew assembleRelease`，产物为未签名 APK 并由平台统一签名；本地验证使用 Temurin JDK 21（字节码目标 11，两者兼容）；依赖仅走 `google()`、`mavenCentral()`、`gradlePluginPortal()` 与火山引擎公开仓，无 `mavenLocal()`（`README.md`「构建与测试」、`docs/SPEC.md` §11.1）。
- **架构**：单 Application module；`core/`（番茄引擎、领域模型、统计纯函数、JSON 存储与串行仓库、设置）、`breath/`（从团队自有 Cloudbreath 项目快照复制的纯 Kotlin 呼吸内核，无构建依赖，来源 commit 记录于 `breath/BreathTimeline.kt` 头注释与 `THIRD_PARTY_NOTICES.md`）、`audio/`（五轨 MediaPlayer 混音器、SoundPool 木鱼合成播放、阶段提示音）、`state/`（`FocusController` 单一 StateFlow、200 ms 节拍、路由与生命周期落盘）、`ui/`（W1 `FocusDesk`、W2 `StatsWindow`、`SettingsSubwindow`、各面板与 `tokens/FocusTokens` 唯一视觉令牌）、`spatial/`（PICO 触觉/空间音频适配）、`i18n/`（中英双语 `FocusStrings`）。
- **质量门**：`app/src/test/` 共 **15 个测试类、117 个用例**；当前 `app/build/test-results/testDebugUnitTest/` 的 JUnit XML 汇总为 tests=117、failures=0、errors=0、skipped=0，覆盖番茄状态机、落盘并发/恢复/损坏隔离、呼吸时序、中英字段 parity、Manifest 零权限门禁、音频再生成字节比对、Roborazzi + Robolectric NATIVE Skia 真实 Compose 渲染；CI（`.github/workflows/ci.yml`）用 JDK 17 构建 release、运行 `tools/vibelab_check.py` 与 tools 单测。

### 7. 多窗口说明

纯 Planar 面板应用，不使用 Stage / Full Space；四个空间表面同进程、同单例（依据 `docs/SPEC.md` §6 窗口结构、`vibelab.yaml` `spatial.containers`）：

| 表面 | 形态 / id | 尺寸 | 职责 |
| --- | --- | --- | --- |
| W1 专注控制台 | Manifest `MainPlanarWindow`，`Form.Planar`，`materialbackground=1` | 默认 1120×720 dp，可移动/缩放，最小 880×600 dp | 配置、计时环、木鱼、声景、主控制、应用入口；玻璃内宽 ≥900 dp 双栏，否则单栏滚动回退 |
| W2 专注统计窗 | 独立 `WindowContainer(id="focus_stats")`，`resizeType=Automatic`，`enableMaterialBackground=true` | 720×820 dp（最小 640×720） | 四大数字、近 7 日自绘柱状图、42 格月历、最近 20 条记录；固定 id 单例，由 W1 经 `LocalSpatialNavigator` 按需打开 |
| 设置 Subwindow | `Subwindow(Placement.Right, 360.dp)`，跟随前后/左右视点 | 360 dp | 语言、无障碍、触觉/提示音、木鱼音色与缩放、呼吸模式、清空统计、许可信息 |
| Augment 状态胶囊 | `window.Augment` 底部锚点 | 视野下方玻璃胶囊 | 阶段 + `mm:ss` + 今日番茄/木鱼数 + 语言快捷切换 |

状态共享：`FocusApplication` 创建进程级 `FocusController`（单一 `StateFlow<FocusState>`、主线程 200 ms 节拍、单线程 IO），W1 / W2 / 设置 / 胶囊全部只读 collect 同一状态、只发 intent，不持数据副本；W1 敲击或完成专注后 W2 同帧重组刷新。W2 反复开关 30 次窗口与 Activity 数恒定为 `docs/SPEC.md` §11.2 的验收项。

### 8. 开源许可

- 产品代码与原创矢量/Canvas 图形、物料脚本以 **MIT License** 发布，版权署名 `Copyright (c) 2026 Boulea7`（仓库根 `LICENSE`）。
- 音频资产：雨/林鸟/风与两条提示音为 **CC0-1.0** 公共领域素材，作者、原始 URL、许可与 SHA-256 逐条登记于 `ASSET_CREDITS.md`；白噪/棕噪与三种木鱼音色由 `tools/gen_audio.py`、`tools/gen_woodfish.py` 固定种子离线合成（MIT 原创，可字节级复现测试）。第三方许可汇总见 `THIRD_PARTY_NOTICES.md`（含 vendored 呼吸内核来源 commit 与 MIT 全文、OFL 字体、PICO 平台图标集台账）。
- PICO Spatial SDK 6.3.4 为平台专有 EULA 依赖，经公开 Maven/火山引擎仓拉取 AAR，仓内不提交、不再分发 SDK 二进制；提交 Vibe Lab 云打包由平台环境提供。依赖许可扫描无 GPL/LGPL/AGPL（`docs/SPEC.md` §12）。

### 9. 仓库地址

- 公开仓库：<https://github.com/Boulea7/focusspace-xr>（`vibelab.yaml` `build.repo_url`、`build.repo_visibility: public`；本机 `git remote -v` 的 origin 即该地址）。
- 仓库为单一 Application module 的 Android Gradle 工程，根目录含 `README.md`、`vibelab.yaml`、`LICENSE`、`PRIVACY.md`、`ASSET_CREDITS.md`、`THIRD_PARTY_NOTICES.md`、`docs/`（SPEC / ROADSHOW / VIBELAB_RULES）、`store/`（提交物料）、`tools/`（校验与物料管线）、`app/`（源码与测试）。

### 10. GitHub Commit ID（提交当天填最新）

- 2026-12-04 核对基线：本机仓库 `git rev-parse HEAD` = `270bed7cef373ff2501144130e510b38bf44cfb3`（HEAD 提交 `270bed7`，2026-12-04 12:59 +0800，「chore: remove machine-specific paths before publishing」），与 `~/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md` 表中 `Boulea7/focusspace-xr` 首次发布 main 提交 ID 一致。
- 该台账明确：表中 ID 是首次发布时的 main 头，后续迭代会产生新提交，**比赛提交时以提交当天的最新提交 ID 为准**（`git rev-parse main`，并确认已 push 到 GitHub）。
- 提交操作：把提交当天的完整 40 位十六进制 SHA 填入 Vibe Lab「GitHub Commit ID」（网页表单手填；CLI 路线省略 `commit_sha` 时使用本地 HEAD）与官网作品确认；Vibe Lab 云端按该 Commit 打包，须保证候选 APK 由同一提交构建，并先跑 `python3 -I tools/vibelab_check.py . --apk app/build/outputs/apk/release/app-release-unsigned.apk` 无 FAIL。
- 本申报稿粘贴时此处替换为：**Commit ID：〈提交当天 `git rev-parse main` 的 40 位 SHA〉**。

### 11. 素材清单（真实路径 + 规格自检，2026-12-04 逐项实测）

所有表格中的路径均为 `focusspace-xr` 仓库内相对路径（仓库本机根目录 `~/Developer/Personal/focusspace-xr/`）；尺寸用 `sips -g pixelWidth -g pixelHeight`、体积用 `ls -l`、EXIF 用字节扫描复核；规格依据 `~/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/CONTEST_SUBMISSION_FLOW.md` §2.3 与 `store/README.md`「Specs」。

| 素材 | 真实路径 | 实测规格 | 官方要求 | 自检 |
| --- | --- | --- | --- | --- |
| 作品图标 | `store/icon-1024.jpg` | 1024×1024 JPEG baseline，55,356 B（≈54 KiB），无 EXIF | 1024×1024；JPG/PNG；≤4 MB | PASS |
| 宽幅宣传海报 | `store/poster-2560x1440.jpg` | 2560×1440（16:9）JPEG，314,313 B（≈307 KiB），无 EXIF | 2560×1440、16:9、JPG ≤5 MB | PASS |
| 方形海报 | `store/square-poster-1024.jpg` | 1024×1024 JPEG，57,341 B（≈56 KiB），无 EXIF | 1:1 1024×1024、JPG ≤5 MB（赛事规则） | PASS |
| 详情图 1 | `store/detail-1.jpg`（木鱼特写） | 2560×1440 JPEG，164,909 B | 1–7 张；2560×1440；单张 ≤5 MB | PASS |
| 详情图 2 | `store/detail-2.jpg`（首屏双栏） | 2560×1440 JPEG，211,756 B | 同上 | PASS |
| 详情图 3 | `store/detail-3.jpg`（运行连击） | 2560×1440 JPEG，201,848 B | 同上 | PASS |
| 详情图 4 | `store/detail-4.jpg`（W2 KPI/7 日图） | 2560×1440 JPEG，207,591 B | 同上 | PASS |
| 详情图 5 | `store/detail-5.jpg`（月历打卡） | 2560×1440 JPEG，200,491 B | 同上 | PASS |
| 详情图 6 | `store/detail-6.jpg`（呼吸引导） | 2560×1440 JPEG，203,541 B | 同上 | PASS |
| 详情图 7 | `store/detail-7.jpg`（五轨声景） | 2560×1440 JPEG，182,266 B | 同上 | PASS |

- 七张详情图已按叙事顺序列入 `vibelab.yaml` 的 `app.detail_images`（满 7 项），由 `tools/make_poster.py --detail-set` 从 `store/screens/real-*.png` 真实 Compose 渲染帧合成，脚本输出后重开校验精确像素与 5 MB 上限，清单由 `tools/test_detail_manifest.py` 锁定（`store/README.md`）。
- 物料合成源帧：`store/screens/real-*.png` 共 12 张（如 `real-desk-overview-zh.png` 2240×1440、`real-stats-top-zh.png` 1440×1640 等，尺寸台账见 `store/README.md` 帧表），是应用自身 Compose UI 在 JVM 上经 Roborazzi 1.49.0 + Robolectric 4.18.1 NATIVE Skia 的真实渲染帧，**不是头显真机截图**。
- 包内启动器图标（不占商店素材位）：`app/src/main/res/` 下 PXRC-R1001 三层 PNG（`drawable/icon_3d_layer_{0,1,2}.png`）、SDF 掩码（`drawable/icon_3d_sdf_{0,1,2}.png`）、`mipmap-xxxhdpi/ic_spatial_launcher.png` 与 `values/drawables_3d.xml`；由 `tools/make_icon.py` 生成并通过内接圆不透明红线与边距校验。
- 一键自检：在仓库根运行 `python3 -I tools/vibelab_check.py .`（校验 vibelab.yaml schema/长度/枚举、占位符、物料尺寸体积；传入 `--apk` 时另做 zipalign -P 16 与原生库 16 KB ELF 对齐）。
- 演示视频：仓库当前**无任何 MP4/MOV/WebM 文件**（已全仓查找，排除 `.venv`），`vibelab.yaml` `videos: []`；视频素材路径与录制要求见第二部分第 4 节。

### 12. 已知限制（诚实口径，提交前需处理或在问答中主动说明）

1. **真机验证缺口（最优先）**：`store/screens/real-*.png` 与 `store/detail-*.jpg`、海报中的界面帧是应用自身 Compose UI 在 JVM 上的真实渲染（Roborazzi 1.49.0 + Robolectric 4.18.1 NATIVE Skia），不是 PICO Space Pro 头显截图；仓库当前没有真机验收记录、没有 `docs/soak-*.md` 报告、没有演示视频（`README.md`「截图」节、`docs/ROADSHOW.md` 抬头与 Q1、`docs/SPEC.md` §11.4）。提交前须由申报人本人在 Space Pro 上按 `docs/SPEC.md` §11.4 完成 30 分钟 soak（通过标准：0 崩溃、0 ANR、数据不丢、帧率/内存/热达预算）与 <3 分钟真实实录，并用 2560×1440 真机帧替换或补充详情图。
2. **眼动/裸手路径待真机矩阵确认**：注视高亮 + 捏合经由 PICO Spatial 标准控件链实现并已逐处源码核对（`docs/ROADSHOW.md` §2.4），但眼动捏合成功率受佩戴、瞳距与环境光影响；因此 `vibelab.yaml` 特性标签保守只声明 `controller_support`，路演 Runbook 与本稿操作说明均准备手柄射线 + 物理键盘全等价降级路径。
3. **进程被杀时进行中的计时块不恢复**：当前专注块状态只在进程内存；进程被系统杀死后该块回到 READY、不补算，但已完成/提前结束的会话、木鱼计数与设置均已原子落盘，重启后 W2 与当日计数保留（`docs/ROADSHOW.md` Q6、`docs/SPEC.md` §7）；用户手动修改系统时间会影响基于 epoch 的截止判断，属时间戳计时的共同前提。
4. **无障碍认证缺口**：已实现 ≥60 dp 热区、标准焦点与 `contentDescription` 语义、1.15× 大字号、实底高对比、减少动效与全键盘映射，并由测试与 spatial-lint 门禁支撑；但未做 TalkBack/屏幕阅读器真机认证（`docs/ROADSHOW.md` Q7）。
5. **设备与范围边界**：目标设备仅 PICO Space Pro（PICO OS 6 / Spatial SDK 6.3.4），minSdk 32、仅 `arm64-v8a`，未在其他品牌头显或普通手机适配/验证；v0.1.0 明确不做 Full Space/Stage、3D 木鱼模型与空间锚定、眼动追踪专属交互、手部关节自研手势、账号云同步、通知保活、内购与广告（`docs/SPEC.md` §10）。
6. **提交状态**：当前版本 0.1.0（versionCode 1）为首个公开版本；`vibelab.yaml` 的 `app.id` 为 null（首次用 PICO CLI 创建云草稿后回填）；Vibe Lab 上传、官网作品确认、金陀螺表单、真机预约与提交当天 Commit 锁定均由申报人本人完成；本稿刻意不含任何个人信息与联系方式。
7. **测试计数文档口径**：`README.md` 构建段记载 116 个用例，当前 JUnit XML 汇总与 `docs/ROADSHOW.md` 为 117（后续新增用例）；提交前以一次干净的 `./gradlew testDebugUnitTest` XML 汇总为准，并同步 README 数字。

---

## 二、第十一届金陀螺奖申报内容

### 1. 建议类目（官方 14 类中选 1）

**首选：第 6 类「年度最佳 XR 技术创新」**（名称取自 2026-11-03 官方启动长图逐类核对，见 `pico-space-pro-kit-claude/docs/handoff/CONTEST_SUBMISSION_FLOW.md` §3.3；报名表单内当年实际类目名称以实时表单为准）。

理由：

- 作品是原生 Android Spatial 生产力应用，不属于第 1–5、7 类（AI 眼镜、AI+AR 眼镜、VR/MR 硬件、AR 光学、机器人遥操作数采、微显示），也不是第 9 类游戏、第 10 类虚拟现实电影或第 11 类 LBE 大空间内容；
- 应用本身不含端侧 AI 模型或 AI 生成 3D 内容（AI 仅用于开发过程，且已在 Vibe Lab 字段如实披露工具与模型），与第 8 类「年度最佳 AI 3D 应用」不匹配；
- 其核心竞争力正对评审三维度中的「技术创新」：为空间计算重设的四表面多窗架构与单一 StateFlow、眼动/手柄/键盘三通道等价输入、程序合成音频与原创 Canvas/脚本美术管线、零权限离线与原子持久化、15 个测试类共 117 用例的自动化质量门；「产品体验」（3 分钟可走完的专注—敲击—混音—统计闭环）与「应用价值」（完全离线、隐私友好、MIT 开源、无障碍）作为支撑。
- 备选：若报名表单允许一件作品兼报，或申报人选择综合创新项目口径，第 12 类「VR/AR 创新之星」是最接近的兜底类目；是否可多选、表单实际类目措辞，以报名二维码/「阅读原文」落地表单实时显示为准（该表单截至 2026-12-04 匿名调研未打开，见流程稿 §5.3）。

### 2. 200 字作品介绍

专注舱 FocusSpace 是面向 PICO Space Pro 的原生空间专注应用：以番茄钟为骨架，集成五轨可混音白噪音与原创暖木电子木鱼。木鱼是主窗口最大可交互件，注视捏合即敲，三种程序合成音色、回弹动画、暖金光效粒子、短触觉、计数与 2 秒连击同步反馈。W1 主台、W2 统计窗、设置子窗与状态胶囊四个空间表面共享单一状态流、实时联动；呼吸引导、中英双语与无障碍档位覆盖长时间佩戴。应用完全离线、零权限、无账号、无数据收集，代码以 MIT 开源，15 个测试类、117 用例全绿，图标海报与音频均可由脚本复现，是空间交互创新与工程完成度兼具的轻量生产力作品。

### 3. 技术亮点（5 条）

1. **原生空间多表面架构 + 单一状态源**：W1 `MainPlanarWindow`（1120×720 dp，≥900 dp 双栏、880×600 单栏回退）、W2 `focus_stats` 独立 `WindowContainer`（720×820 dp）、设置 `Subwindow`（360 dp）与底部 `Augment` 胶囊四个真实空间表面同进程，全部 collect 同一个 `FocusController` 的 `StateFlow<FocusState>` 与 200 ms 节拍，只发 intent、不持数据副本，W1 操作即时驱动 W2（`state/FocusController.kt`、`Main.kt`、`docs/SPEC.md` §6）。
2. **三通道等价输入与佩戴场景人体工学**：眼动注视高亮+捏合、手柄射线+扳机、物理键盘（`Space/Enter`、`K`、`S`、`G`、`[`/`]`、方向键、`Esc`）调用同一批控制器意图；所有主操作命中区 ≥60 dp、相邻控件 ≥16 dp、破坏性操作 ≥24 dp，具备标准语义、1.15× 大字号、实底高对比、减少动效、零悬停震动与 `Esc`/手柄 B 七级返回链（`ui/FocusDesk.kt`、`tokens/FocusTokens.kt`、`platform/LaunchActivity.kt`、`docs/ROADSHOW.md` §2.4）。
3. **程序化音频与原创美术管线**：三种木鱼音色与白噪/棕噪由固定种子 Python 脚本离线合成 WAV，并由 `AudioGeneratorReproTest` 重新生成做字节级比对（`tools/gen_woodfish.py`、`tools/gen_audio.py`）；木鱼造型为 Compose Canvas 原创暖木绘制，图标/海报/详情图由 `tools/make_woodfish_source.py`、`make_icon.py`、`make_poster.py` 从原创源与真实 Compose 渲染帧生成；雨/林鸟/风为 CC0-1.0 音频并在 `ASSET_CREDITS.md` 逐条登记，无任何第三方 IP 形象或品牌素材。
4. **可靠计时与防丢持久化**：番茄引擎为注入时钟的纯 Kotlin 时间状态机（时间戳+截止时间、暂停冻结剩余、恢复重建截止、后台大 tick 级联补算、2/4/6 轮长休、≥60 秒统计口径防注水），由 `PomodoroEngineTest`、`FocusStatsTest`、`FishStatsTest` 等锁定；统计 JSON 经 tmp→`fd.sync`→rename 原子写 + `.bak` + 损坏文件隔离 + 300 ms 合并写 + `onStop` 强制刷盘，高版本 schema 触发只读降级横幅而不崩溃（`core/PomodoroEngine.kt`、`core/FocusLogStore.kt`、`core/FocusLogRepository.kt`、`docs/SPEC.md` §7）。
5. **零权限离线与可验证质量门**：`AndroidManifest.xml` 不声明任何 `<uses-permission>`，并有 `ManifestGateTest` 锁定；源码无网络库与分析 SDK，应用在技术上无法联网（`PRIVACY.md`、`docs/SPEC.md` §7）。15 个测试类、117 个用例 XML 全绿，含中英文案 parity、Manifest 权限门禁、音频字节复现与 Roborazzi/Robolectric 真实 Compose 渲染帧；`tools/vibelab_check.py` 校验清单/物料/APK 16 KB 对齐，`.github/workflows/ci.yml` 以 JDK 17 跑云端同口径 release 构建与检查。

### 4. 海报与演示素材路径

以下为本机文件路径（`~` 表示当前用户主目录），供定位与上传；粘贴进报名表时请使用第一部分第 11 节的仓库相对路径与规格表。素材规格已在第 11 节逐项自检；金陀螺表单若要求图片，可直接复用 Vibe Lab 最严规格物料（2560×1440 向下兼容）。

- 宽幅主海报（16:9，建议主视觉）：`~/Developer/Personal/focusspace-xr/store/poster-2560x1440.jpg`（2560×1440 JPG，314,313 B）
- 方形海报（1:1）：`~/Developer/Personal/focusspace-xr/store/square-poster-1024.jpg`（1024×1024 JPG，57,341 B）
- 作品图标：`~/Developer/Personal/focusspace-xr/store/icon-1024.jpg`（1024×1024 JPG，55,356 B）
- 详情图 7 张（均 2560×1440 JPG）：`~/Developer/Personal/focusspace-xr/store/detail-1.jpg` … `detail-7.jpg`（叙事顺序：木鱼特写 → 首屏双栏 → 运行连击 → W2 KPI/7 日图 → 月历 → 呼吸引导 → 五轨声景）
- 原始真实 Compose 渲染帧 12 张（截图备选/替换源）：`~/Developer/Personal/focusspace-xr/store/screens/real-*.png`（帧尺寸与状态台账见 `store/README.md`）
- 路演文字包：`~/Developer/Personal/focusspace-xr/docs/ROADSHOW.md`（3 分钟故事板、头显 Runbook、官方评分映射、8 个评委问答）；规格基线 `~/Developer/Personal/focusspace-xr/docs/SPEC.md`
- 演示视频：**仓库当前无成品视频**（`vibelab.yaml` `videos: []`）。录制按 `docs/ROADSHOW.md` §1 分镜与 §2 Runbook 执行，标准按 `docs/SPEC.md` §11.4：<3 分钟 Space Pro 真实运行实录（非概念片），前 15 秒固定为「注视木鱼捏合 → 光效触觉计数 → 番茄开始 → 多轨声景 → W2 联动」；MP4 1080p 或 1440p、≤500 MB，每组视频配 2560×1440 封面；金陀螺表单若支持链接，录制后可附公开视频链接。

---

## 三、路演三句话

1. 专注舱 FocusSpace 是 PICO Space Pro 上的一扇空间专注舱：番茄钟、五轨可混音白噪音和一只原创暖木电子木鱼同屏共处，注视木鱼捏合就能敲出合成音色、回弹光效与短触觉，计数和连击实时进入独立统计窗。
2. 它不是手机应用的拉伸：W1 主台、W2 统计窗、设置子窗和状态胶囊四个真实空间表面共享同一状态流，眼动捏合、手柄扳机、物理键盘三通道等价，60dp 热区与无障碍档位为长时间佩戴而设计。
3. 它完全离线、不申请任何权限、无账号无数据收集，代码以 MIT 公开，15 个测试类、117 个用例和可复现的素材管线都在 GitHub 仓库里——这是一个做得完、验得清、敲得爽的空间专注作品。

---

## 附：提交前动作核对（本附录不粘贴进表单）

- 时间窗：金陀螺报名 **2026-12-06** 截止（表单入口与类目名以微信二维码/「阅读原文」落地页实时显示为准）；PICO Space Program 报名与作品确认 **2026-12-19 09:00（北京时间）** 截止。
- 由申报人本人填写并提交：报名弹窗组长真实姓名/团队人数（≤4）/团队名/手机号/微信/邮箱；Vibe Lab 登录后填字段、传素材或用 PICO CLI；官网「提交作品」用与报名一致的手机号；金陀螺表单主体与联系人信息。
- 提交当天：`git rev-parse main` 取最新 40 位 Commit 填入本稿第 10 节与各表单；用该 Commit 构建并跑 `python3 -I tools/vibelab_check.py . --apk <release apk>`；确认 `vibelab.yaml` 首行【PICO Space Program 参赛作品】前缀保留、App ID 回填。
- 材料补强（建议在截止前完成）：Space Pro 真机 30 分钟 soak 报告与 <3 分钟实录；用真机 2560×1440 帧替换/补充 `store/detail-*.jpg` 与海报；跑一次干净测试并把 README 用例数 116 同步为 XML 实际值。
- 合规自检：本稿与仓库公开材料无第三方 IP 名称、无个人/联系信息、无内部地址或凭据；音频许可台账（`ASSET_CREDITS.md`）与代码许可（`LICENSE` MIT）齐备。
