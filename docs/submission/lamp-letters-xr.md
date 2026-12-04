# 灯下回信 Lamp Letters — 比赛申报稿（可直接粘贴）

> 适用赛事：PICO Space Program 2026（官网报名弹窗 + Vibe Lab 作品发布 + 官网作品确认）与第十一届金陀螺奖。
> 事实来源：作品仓库 `/Users/ln/Developer/Personal/lamp-letters-xr`（2026-12-04 只读核对，未修改仓库）；赛事字段、素材规格与金陀螺 14 类目来自 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/CONTEST_SUBMISSION_FLOW.md`。
> 写作口径：所有功能陈述均来自仓库文件并括注路径；不使用任何第三方 IP 名称；不含个人信息与内部信息；可公开粘贴。带【提交当天】标记的是提交日需本人核对/填写的动作，不属于粘贴正文。

## 一、PICO Space Program 2026 / Vibe Lab 申报字段

### 1. 作品名

- 中文作品名：**灯下回信**
- 英文作品名：**Letters Under the Lamp**
- 包名：`io.github.boulea7.lampletters`（`app/build.gradle.kts`、`docs/SPEC.md` 抬头）
- Vibe Lab 字段值（`vibelab.yaml` `app.name`，1–50 字符）：`灯下回信`
- 一致性要求：官网报名弹窗、Vibe Lab 作品名、官网「提交作品」确认弹窗、飞书真机预约表必须使用同一名称「灯下回信」（CONTEST_SUBMISSION_FLOW.md §2.1–2.5）。

### 2. 一句话简介

报名弹窗「创意简介」字段（maxlength 100，本稿正文 99 字，可直接粘贴）：

> 「灯下回信」是安静的空间写信应用：暖色台灯书桌前，注视信封一秒启封，信纸在独立竖窗以衬线排版阅读；第三个窗口是写信台，可写给未来的自己并约定启封日，到期前只显示倒计时。全离线、无账号，数据仅存本机。

Vibe Lab「一句话简介」字段（≤80 字符，直接采用仓库 `vibelab.yaml` `app.slogan`，29 字）：

> 暖色台灯下的空间写信：注视信封一秒启封，写给未来的自己。

### 3. 作品介绍（要求 300–500 字；本稿按非空白字符计 491 字）

「灯下回信」是为 PICO Space Pro 打造的空间写信应用（Android Spatial 原生，Kotlin + Spatial SDK 6.3.4）。

暖色台灯照亮的书桌上，桌面与窗外四季光影由 Compose 渐变程序化绘制；灯亮度与 2200–4000K 色温可调，四季各有天光与点缀色。信匣上的信封卡片内置三封已进入公有领域的中国名人书信短片段（傅雷《傅雷家书》、朱生豪《朱生豪情书》、林觉民《与妻书》），附出处与公有领域依据。

启封多通道等价：注视信封约一秒、进度走满即开（移开视线进度消退），捏合、手柄扳机、卡片按钮、键盘 Enter 均可触发。信纸在独立竖窗以 OFL 衬线字体 Noto Serif SC 排版，字号 18–34sp、行距 1.5–2.2 可调并记忆滚动，可导出 TXT/衬线 PNG（系统 SAF，免存储权限）。第三窗是写信台：可写普通信存档，或写给未来的自己并约定启封日；到期前封存只显示倒计时，到期自动可启封。

三窗共享同一进程状态控制器，保存与已读实时同步、可独立移动缩放。应用全离线、无账号、无网络权限，数据仅存本机；中英双语即时切换，并有减少透明度、降低动态、音效触觉开关与 ≥60dp 热区。

（事实依据：`README.md` 首段与「核心体验与操作」表、`vibelab.yaml` `app.description`、`docs/SPEC.md` §1–§6、`docs/LETTER_SOURCES.md`。）

### 4. 操作说明（编号步骤；覆盖眼动注视、手势、手柄、键盘兜底）

> 输入口径诚实说明：注视 hover 与捏合走 PICO Spatial 标准输入管线（设计控件 + `spatialHoverEffect` + `clickable`）；应用 Manifest 不声明 `EYE_TRACKING/HAND_TRACKING/SPATIAL_DATA` 权限（`app/src/main/AndroidManifest.xml` 第 9–10 行注释与全文），`vibelab.yaml` `features` 仅申报 `controller_support`。眼动/手势的真机专项验证待执行（见第 11 节限制），但每条主路径都有手柄与键盘等价通道。

1. **启动**：在 PICO 头显应用库选择「灯下回信」，进入书桌主窗（默认 1120×680dp）。首次启动显示一次三步引导卡（注视停留启封、捏合立即打开、写信台写给未来），点「开始」（按钮 ≥60dp）后不再出现（`docs/SPEC.md` §6.1）。
2. **认识书桌**：暖色台灯照亮信匣，信封卡片排列；底部 `Augment` 胶囊常驻「写信 / 设置 / 语言（中文⇄English）/ 季节 / 音效」；右侧灯控玻璃卡可拖滑块调亮度与色温；底部胶囊季节键循环 自动/春/夏/秋/冬（`README.md` 操作表、`docs/SPEC.md` §5/§6.8）。
3. **眼动/注视启封（主路径）**：用视线（或手柄射线）指向信封卡片，卡片进入高亮 hover 并轻微放大，卡片下方出现约 1 秒进度环；保持注视至进度走满，封盖翻开动画、沉稳触觉与一声 CC0 轻铃后，独立竖幅信纸窗自动打开；视线移开，进度约 200ms 内回零、不启封（`docs/SPEC.md` §6.2；`core/state/DwellTracker.kt`）。
4. **手势与手柄等价启封**：进度未满时，用手部捏合（pinch）或手柄射线指向卡片后扣动扳机（trigger），立即启封，不必等满 1 秒；也可指向卡片上常驻的「启封 / Open」文字按钮后捏合或扣扳机。注视满程、捏合、手柄扳机、显式按钮四条路径调用同一个 `openLetter(id)`，卡片级一次性去重（`README.md` 操作表；`docs/SPEC.md` §6.3；`vibelab.yaml` 版本说明）。
5. **键盘兜底**：Tab/方向键按视觉顺序移动焦点，焦点环为 3dp 陶土色；焦点在「启封」按钮上按 Enter 或 Space 即触发同一动作；阅读窗 A−/A+、行距增减、导出、关闭与设置中的 Slider/Switch/DatePicker 均可键盘操作；正文输入支持物理键盘与系统 IME；Esc/Back 按层级关闭确认框、引导、设置、锁定面板，窗内返回先关本窗（`docs/SPEC.md` §9.4；`platform/LaunchActivity.kt` 的 OnBackInvoked 路由）。
6. **阅读与排版**：信纸窗顶部为标题、作者/收件人、日期篇名与「出处与公有领域说明」卡（可展开三封信的版本与保护期依据）；底部工具条用 A−/A+ 调字号（18–34sp，步进 2）、行距−/＋（1.5–2.2，到达边界按钮禁用）；滚动位置按信件记忆，重开保持（`docs/SPEC.md` §6.4）。
7. **导出**：点「导出文本」经系统 SAF 生成 UTF-8 `.txt`（含标题、作者/收件人、出处头、正文、导出时间）；点「导出图片」由 Canvas 绘制约 1600×2200 衬线排版 PNG 并经 SAF 写出；全程无存储权限申请，成功/失败均有 Snackbar（`docs/SPEC.md` §6.7；`ui/reader/LetterImageExporter.kt`）。
8. **写信**：点胶囊「写信」打开写信台窗（1120×780dp）；顶部分段切换「普通信件 / 写给未来的自己」；标题、收件人可留空（默认「无题」），正文为空时主按钮置灰并显示原因；未来信的日期选择器最小为明天、默认一年后，含相对快捷选项；输入约 1 秒防抖落盘 `draft.json`，关窗或杀进程后重开自动恢复（`README.md` 操作表；`docs/SPEC.md` §6.5/§7.2）。
9. **封存与未来信时间锁**：普通信点「存入信匣」即写库并关闭写信窗，主窗立即出现新信封可启封；未来信点「封入信封」弹出二次确认（显示标题、启封日期与「到期前不可阅读」），确认有 UI 标志 + 控制器时间窗去重 + 串行写队列三重防重复提交；未到期卡片带锁与「还有 X 天 X 小时」倒计时，注视不启动启封进度，点「详情」打开锁定信息卡，仅可二次确认删除；到期后卡片自动转为可启封并在前台给一次柔和提示（`docs/SPEC.md` §6.5–6.6；`core/state/DueNotifier.kt`）。
10. **设置与无障碍**：设置 Subwindow 内可切换语言、减少透明度（全部玻璃面转为不透明暖纸）、信纸字号与行距、灯亮度/色温、季节、音效、触觉、降低动态；「关于与出处」查看版本与素材许可；「清除我的全部信件」需二次确认，清除后内置三封经典书信保留（`docs/SPEC.md` §6.8；`PRIVACY.md`）。
11. **返回与多窗口**：手柄 B-Y 或系统返回逐层关闭主窗弹层；信纸窗、写信台窗内的返回（Compose BackHandler + Activity OnBackInvoked）先关本窗，根层才退出 Activity；三个 OS 容器在系统窗口管理中各自独立、可移动/缩放，最小尺寸（书桌 1040×640、信纸 760×1000、写信台 1000×700 dp）下内容不溢出（`docs/SPEC.md` §5；`store/README.md` 截图档说明）。
12. **离线自检**：开启飞行模式后冷启动并走查第 3–10 步全部闭环与 SAF 导出；应用无 `INTERNET` 权限、无网络调用（`docs/SPEC.md` §10；`PRIVACY.md`）。

### 5. 赛道与作品类型（按官方规则）

- **Space Program 意向赛道**：报名弹窗单选值 `android`，即 **Spatial 空间应用创作**（官方字段表映射：Android Kotlin Compose；Vibe Lab 技术栈选 Android Spatial）。依据 `CONTEST_SUBMISSION_FLOW.md` §2.1 赛道映射表与 `docs/SPEC.md` 抬头（明确对应赛道一「Android 空间应用」）。
- **Vibe Lab 技术栈**：`Android Spatial`（清单值 `android_spatial`，`vibelab.yaml` `build.tech_stack`）。
- **Vibe Lab 内容分类（作品类型）**：**应用**（`category: application`，非游戏）。
- **内容标签**：清单当前使用官方预设键 `vibelab_server_vibe_app_tag_utility`（实用工具）；网页表单可在官方 10 个字典标签中选「实用工具」为主，按需加自定义标签「阅读写作」「情感陪伴」「无障碍」（每个 ≤10 字符；实时校验以登录后表单为准，`CONTEST_SUBMISSION_FLOW.md` §2.2）。
- **特性标签**：申报「支持手柄 / controller_support」（`vibelab.yaml` `build.features` 唯一枚举项）。注视/捏合能力待真机验证后再增补视线追踪/手势追踪标签，不提前虚报。
- **AI IDE/创作工具**：`Claude Code`；**主要 AI 模型**：`Claude（Haiku 与 Opus 混合）`——按仓库 `vibelab.yaml` 注释如实记录多模型分工（大规模扇出与常规修改用 Haiku，关键步骤与审查用 Opus），与赛事鼓励披露 AI 创作过程的字段要求一致。

### 6. 技术栈与版本

| 项 | 实测值（仓库依据） |
| --- | --- |
| 语言 / UI 框架 | Kotlin 2.1.20（`gradle/libs.versions.toml`）；Jetpack Compose + Kotlin Compose 编译器插件；PICO Spatial Compose（`com.pico.spatial.ui:platform/foundation/design`，另依赖 `spatial.core/foundation/sense/tracking`） |
| Spatial SDK | PICO Spatial SDK BOM **6.3.4**（`vibelab.yaml` `spatial.sdk: com.pico.spatial:bom:6.3.4`；`libs.versions.toml` `spatialBom = "6.3.4"`）；Manifest 声明 `pico.spatial.use_experimental_api=1`（6.3.4+ 要求） |
| 构建工具 | Gradle 8.13（`gradle/wrapper/gradle-wrapper.properties`）、Android Gradle Plugin 8.13.2（`libs.versions.toml`） |
| SDK 级别 | compileSdk 35、targetSdk 35、minSdk 32（`app/build.gradle.kts` 第 9–16 行；注释说明 32 为 Spatial SDK 6.3.x 团队验证下限） |
| 版本 | versionName `0.1.0`、versionCode `1`（`app/build.gradle.kts`；`vibelab.yaml` `version.name: "0.1.0"`） |
| ABI / 模块 | 仅 `arm64-v8a`；仓库根即 Gradle 根、仅一个 Application module（`vibelab.yaml` `build.abi/working_dir`），符合 Vibe Lab 云打包约束 |
| JDK | 本机验证 JDK 21（`README.md` 构建节）；Vibe Lab 云端与 GitHub Actions 用 JDK 17（Gradle 8.13 兼容） |
| 打包产物 | `app/build/outputs/apk/release/app-release-unsigned.apk`（release 不挂签名，由 Vibe Lab 云端统一签名；不产出 AAB/Split APK）；ELF 页对齐 16KB（`vibelab.yaml` `build.page_size_kb: 16`，`tools/vibelab_check.py` 校验） |
| 测试 | 122 个 JVM 测试全部通过：113 个纯 JVM 单测（领域规则、状态机、原子存储、i18n、提交去重、固定种子 45 模拟分钟 `SoakSimulationTest`）+ 9 个 Robolectric 测试（7 个 Roborazzi Compose 截图含 1040/1120×640 最小窗两档、2 个 PNG 导出）；另有 61 个 Python 工具测试（39 项 VibeLab 规则 + 22 项图标管线）（`README.md` 构建与测试节；`vibelab.yaml` `version.notes`） |
| 物料工具链 | Python 3 + Pillow：`tools/make_icon.py`（R1001 三层图标/校验）、`tools/make_poster.py`（海报/详情合成）、`tools/make_lamp_assets.py`（程序化品牌源图）；截图复现任务 `:app:recordStoreScreens`（Roborazzi 1.49.0 / Robolectric 4.18.1，仅 testImplementation，不进 APK） |

### 7. 多窗口说明

应用按 Space Program「多窗口」要求实现三个独立平面窗口 + 两个空间面板/胶囊，全部同进程、同 Application，共享进程级 `LampLettersController.shared`（Compose state）与 `LetterRepository` 单例，不持有 Activity 引用（`docs/SPEC.md` §5；`Main.kt`；`vibelab.yaml` `spatial.containers`）。

| 表面 | 容器 ID / 类型 | 默认尺寸 / 最小尺寸 | 职责与同步 |
| --- | --- | --- | --- |
| 书桌主窗 | `MainPlanarWindow`（LaunchActivity 默认容器，Manifest meta-data，Planar，`materialbackground=1`） | 1120×680dp；生产最小 1040×640dp | 程序化台灯书桌场景、信封卡片匣、灯控卡、底部胶囊、设置入口；启动即存在 |
| 信纸阅读窗 | `LetterReaderWindow`（`LocalSpatialNavigator.openWindowContainer` DSL，Planar 竖幅，`ContainerResizeType.Automatic`、`WorldScale.Dynamic`、材料背景） | 880×1180dp；最小 760×1000dp | 衬线全文、出处/PD 卡、字号行距、TXT/PNG 导出；单例复用，按 `controller.readingLetterId` 读信 |
| 写信台窗 | `WritingDeskWindow`（DSL Planar） | 1120×780dp；最小 1000×700dp | 普通信/未来信分段、日期选择、草稿、保存与封存确认；胶囊单例打开 |
| 设置面板 | PICO design `Subwindow(placement=Right, followViewpoints=setOf(Front, Left/Right 按 RTL))` | 宽约 400dp | 语言、透明度、字号行距、灯参数、季节、开关、关于、清除数据 |
| 底部操作胶囊 | `Augment(anchor=NormalizedPoint3D.Bottom)` | 胶囊 | 写信、设置、语言切换、季节快捷、音效开关，常驻锚定底部前方 |

多窗口验收契约（`docs/SPEC.md` §5）：信纸窗与写信台窗打开后主窗不关闭、仍可见可交互；写信保存后主窗信封列表立即出现新卡片；阅读窗调字号后重开/切换信件保持；三个 OS 容器在系统窗口管理中各自独立可移动/缩放；每个容器内容根加 `windowConstraints(minWidth, minHeight)` 保证最小可读尺寸，并有 1040×640 等最小窗 Roborazzi 回归截图。返回层级：设置 Subwindow 开 → 先关设置；二级窗由自身关闭钮/系统标题栏关闭；主窗返回经 `OnBackInvokedCallback` → `controller.handleBack()`，根层兜底 `finish()`。v1 不使用 Full Space `Stage` 与 MR 房间扫描。

### 8. 开源许可与素材授权

- **代码**：MIT License，Copyright (c) 2026 Boulea7（`LICENSE` 全文；`README.md`「许可与署名」）。仓库公开：<https://github.com/Boulea7/lamp-letters-xr>。
- **字体**：信纸正文打包随仓 Noto Serif SC（SIL Open Font License 1.1，`app/src/main/assets/fonts/NotoSerifSC.ttf` + `NotoSerifSC-OFL.txt`，来源 Google Fonts `ofl/notoserifsc`，SHA-256 登记于 `ASSET_CREDITS.md` §1）；商店物料脚本使用 Noto Sans SC VF（同为 OFL 1.1，`tools/fonts/`，**不打包进 APK**）。未修改字形，遵守 OFL 保留字体名条款。
- **音频**：启封铃声 `app/src/main/assets/audio/seal_open.wav`（16-bit/48kHz/mono/约 1.8s）截取自 Freesound 声音 ID 418164《Gentle Chime Tree》作者 johnnyguitar01，许可 **CC0 1.0**（`ASSET_CREDITS.md` §2）；UI 反馈以 PICO 系统音效为主；无背景音乐/环境循环。
- **图标与视觉**：信封、台灯、光晕、四季光影、进度环均为应用内 Compose `Canvas`/`ImageVector` 原创程序化矢量；功能图标使用 PICO Spatial SDK 6.3.4 自带 `PicoIcons`（许可随 SDK）；未复制任何第三方图标集 SVG，未用 emoji 充当图标（`ASSET_CREDITS.md` §3）。
- **商店物料**：图标/海报/详情图/方海报全部由仓库脚本生成——品牌源图 `store/source/icon-source-1024.png` 由 `tools/make_lamp_assets.py` 用 Pillow 原创绘制；`store/poster-2560x1440.jpg`、`detail-1..3.jpg`、`square-poster-1024.jpg` 由 `tools/make_poster.py` 把 Roborazzi/Robolectric 在 JVM 渲染的真实 Compose 界面（`store/screens/real-*.png` 共 7 张）合成并排版；无第三方图片（`store/README.md`；`ASSET_CREDITS.md` §3）。
- **内置书信内容**：三封均为中国已进入公有领域的名人书信短片段（每封 150–500 字、不整书搬运），逐字文本、锁定版本与著作权保护期法条依据见 `docs/LETTER_SOURCES.md` 与应用内出处卡；历史人物姓名为作品内容本身。
- **隐私**：`PRIVACY.md` 声明并实现——不申请 `INTERNET` 权限、无账号、无统计/崩溃上报、无网络 SDK；数据仅存应用私有目录；导出经系统 SAF 由用户选位置；`android:allowBackup="false"`。

### 9. 仓库地址与 Commit ID 位置

- **GitHub 仓库（公开）**：<https://github.com/Boulea7/lamp-letters-xr>（`vibelab.yaml` `build.repo_url`；`README.md` 许可节）。Vibe Lab 表单要求仓库地址为 `https://github.com/{用户名}/{仓库名}` 且作品发布后不可改动；本仓为公开仓库，无需 Deploy Key。
- **本地只读核对副本**：`/Users/ln/Developer/Personal/lamp-letters-xr`。
- **Commit ID 填写位置**：Vibe Lab 表单「GitHub Commit ID」需完整 40 位十六进制；取法 `git rev-parse HEAD`（或 GitHub Commits 页复制）；`vibelab.yaml` 支持 `build.commit_sha`（省略时官方 CLI 用本地 HEAD）。台账 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md` 登记本仓**首次发布时**的 main 头为 `06682da9395a0c944b9e87d8f596544988ffdde8`。
- 【提交当天必办，不粘贴】本稿撰写时（2026-12-04）本地 `HEAD` 为 `bc997465df1cf95fb30801c4cbfe97c65cec8294`（提交「test: add 45-minute seeded soak simulation and stability audit」），`git status -sb` 显示 `main...origin/main [ahead 1]`，即该最新提交**尚未推送**到 GitHub（`origin/main` 仍为 `06682da`）。提交当天须由本人授权后：① `git push origin main`；② 在推送后的 main 上执行 `git rev-parse HEAD` 取最新 40 位 SHA；③ 填入 Vibe Lab 表单或 `vibelab.yaml.commit_sha` 后走 CLI/网页提交；④ 确认云端打包对应的 Commit 与该 SHA 一致。赛事以截止（2026-12-19 09:00 北京时间）前最后一次有效提交为准（CONTEST_SUBMISSION_FLOW.md §2.2/§2.6；PUBLISHED_REPOS.md 说明）。

### 10. 素材清单（真实文件路径与规格自检；规格为 2026-12-04 用 `sips`/`ls` 实测）

仓库根：`/Users/ln/Developer/Personal/lamp-letters-xr/`。赛事规格依据 CONTEST_SUBMISSION_FLOW.md §2.3 与 `store/README.md` 规格表。

| 素材 | 仓库相对路径（绝对路径前缀同上） | 实测规格 | 赛事要求 | 自检 |
| --- | --- | --- | --- | --- |
| 作品图标 | `store/icon-1024.jpg` | 1024×1024 JPEG，53,238 B（≈52 KiB） | 1024×1024，JPG/PNG，≤4MB（赛事按必备） | PASS |
| 宽幅宣传海报 | `store/poster-2560x1440.jpg` | 2560×1440（16:9）JPEG，346,362 B（≈338 KiB） | 2560×1440，16:9，JPG ≤5MB | PASS |
| 详情图 1（书桌主窗+倒计时） | `store/detail-1.jpg` | 2560×1440 JPEG，283,685 B（≈277 KiB） | 1–7 张，16:9 2560×1440，单张 ≤5MB | PASS |
| 详情图 2（信纸阅读窗+出处卡） | `store/detail-2.jpg` | 2560×1440 JPEG，298,913 B（≈292 KiB） | 同上 | PASS |
| 详情图 3（写信台+未来信日期） | `store/detail-3.jpg` | 2560×1440 JPEG，239,530 B（≈234 KiB） | 同上 | PASS |
| 方形海报 | `store/square-poster-1024.jpg` | 1024×1024 JPEG，60,494 B（≈59 KiB） | Space Program 规则要求 1:1 1024×1024 JPG ≤5MB | PASS |
| 品牌图标源图（管线源，不直接上传） | `store/source/icon-source-1024.png` | 1024×1024 PNG，100,305 B | — | 原创程序化绘制 |
| 界面渲染底图 7 张 | `store/screens/real-{desk-default,desk-autumn,desk-en,desk-w1040-h640,desk-w1120-h640,reader,writing-future}-zh/en.png` | 2240×1360 / 2080×1280 / 1760×2360 / 2240×1560 PNG（见 `store/README.md` 表） | 海报/详情合成底图 | 可由 `:app:recordStoreScreens` 复现 |
| 包内 R1001 三层图标 | `app/src/main/res/drawable/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`、`mipmap-xxxhdpi/ic_spatial_launcher.png`、`values/drawables_3d.xml` | PXRC-Package-R1001 三层 + SDF | PICO 空间包图标规范 | `tools/make_icon.py --check`：内切圆 alpha=255、四周边距 PASS ≥12% |
| 演示视频 | 无（`vibelab.yaml` `videos: []`） | — | Vibe Lab 选填：最多 3 个 MP4，1080p/1440p，≤500MB，每组配 2560×1440 封面 | 待制作（见第 11 节） |

整体自检：`python3 tools/vibelab_check.py`（清单/物料/APK 对齐与体积）与 `tools/make_icon.py --check` 在仓库当前状态无 FAIL；`python3 -I -m unittest discover -s tools` 61 项通过（`README.md` 构建与测试节、`vibelab.yaml` `version.notes`）。所有上传成图均为仓库脚本生成的品牌原创物料，不含未授权第三方图片。

### 11. 已知限制（诚实申报，供评审与提交人核对）

1. **真机端到端验收尚未由创作者执行**：自动化证据为 122 个 JVM/Robolectric 测试与 45 模拟分钟固定种子浸泡（`docs/SOAK_CHECKLIST.md` A 节）；`docs/SPEC.md` §12.2/§12.4 的 PICO Space Pro 真机清单与 `docs/SOAK_CHECKLIST.md` B 节「头显 30 分钟真机浸泡协议」（每 5 分钟操作项、`dumpsys meminfo/gfxinfo/thermalservice` 命令、通过标准与风险→代码映射）尚待本人在真机执行；本稿不声称已通过真机 30 分钟浸泡。
2. **眼动/手势能力未做真机专项验证、未申报对应特性标签**：应用不申请眼动/手部/空间数据权限，注视 dwell 与捏合依赖 PICO Spatial 标准输入管线；`vibelab.yaml` 特性仅声明 `controller_support`。眼动注视与手势捏合在真机上的实际手感与命中率以真机协议结果为准；手柄 ray+trigger 与键盘焦点路径有完整实现、等价状态机与测试覆盖。
3. **商店图为 JVM 渲染合成而非头显实拍**：`store/detail-1..3.jpg` 与海报底图是 Roborazzi/Robolectric 在 JVM 渲染的真实 Compose 界面（非模拟器截图、非概念图），但 Spatial 面板宿主（`Augment`/`Subwindow`/窗口容器/触觉音频 locals）不在渲染树内；`store/README.md`「Real-headset captures」给出用真机 2560×1440 截图经 `make_poster.py --desk/--reader/--writing` 替换的流程，建议上架前替换或补充真机图。
4. **演示视频尚未制作**：两赛事均建议 1–3 分钟真实运行实录（含三窗口同屏、注视启封、未来信封存、导出）；可按 `docs/SOAK_CHECKLIST.md` B 节录制后补传 Vibe Lab 视频字段与金陀螺材料。
5. **v0.1.0 参赛版功能边界**（`docs/SPEC.md` §11 明确不做、不留半成品入口）：无账号、云同步、多设备、网络分享、社区/UGC、在线内容商店；无后台通知/到期推送（未来信到期仅在前台 tick 与冷启动检查时呈现）；无语音输入、TTS 朗读、背景音乐/环境循环；无 Full Space Stage、MR 房间扫描、glTF 3D 台灯模型交互；无 AI 生成信件、无信纸模板商城/付费；不做手机/平板 2D 适配与其他头显适配；仅 arm64-v8a。
6. **语言内容边界**：UI 铬件为简体中文（默认）/English 双份文案即时切换；三封内置种子书信原文仅中文，v1 不提供英文译文（译文可能另有权利，`docs/SPEC.md` §11）。
7. **提交时代码同步状态**：撰写日本地最新提交 `bc99746` 领先公开仓库 `origin/main` 一个提交且未推送（见第 9 节）；提交当天必须推送并锁定最新 40 位 Commit，且安装包由该 Commit 云端构建。
8. **平台表单待核项**：Vibe Lab 登录后实时表单的标签字典/自定义字数、方形海报上传与裁剪细节、「操作说明」实际落点，以及金陀螺报名表单的真实字段与 14 类目实时名称，以提交当期官方表单为准（`CONTEST_SUBMISSION_FLOW.md` §5.2/§5.3）。

---

## 二、第十一届金陀螺奖申报材料

> 赛事依据：`CONTEST_SUBMISSION_FLOW.md` 第三节（2026-12-04 核对）：VR 陀螺/游戏陀螺联合主办、陀螺科技牵头，14 个细分奖项，评审三维度为技术创新、产品体验、应用价值；报名截止 2026-12-06，报名入口为官方文章二维码/「阅读原文」表单，表单实际类目名与字段待本人打开核验。

### 1. 建议参评类目：VR/AR 创新之星（官方 14 类目第 12 类，启动长图口径）

**选择理由**：灯下回信是一件面向终端用户的原创 XR 空间内容/应用，其创新不在硬件、光学、AI 模型或游戏玩法，而在空间交互范式与情感叙事——「注视约 1 秒进度启封」的可取消停留仪式、书桌/竖幅信纸/写信台三窗口叙事分工、「写给未来的信」到期时间锁，以及衬线排版与无障碍工程。14 个类目中：

- 第 1–4、7 类（AI 眼镜、AI+AR 眼镜、VR/MR 硬件、AR 光学、XR 微显示）是硬件/光学类目，本作为软件应用，不匹配；
- 第 5 类（XR 机器人遥操作数采）与作品无关；
- 第 8 类（年度最佳 AI 3D 应用）要求 AI/3D 应用属性，本作无 AI 生成功能（`docs/SPEC.md` §11 明确不做 AI 生成信件），场景为 Compose 程序化 2D 绘制而非 3D；
- 第 9 类（年度人气 VR/MR 游戏 / 倒计时文作「年度最佳 VR/AR 新游」）：Vibe Lab 内容分类为「应用」，无游戏循环与计分，不投游戏类；
- 第 10 类（虚拟现实电影）、第 11 类（XR LBE 大空间内容）：本作是单人安静阅读写作应用，非影视、非大空间线下娱乐；
- 第 13、14 类（卓越贡献企业、影响力企业）面向企业主体，本作为个人/小团队作品；
- 第 6 类「年度最佳 XR 技术创新」更偏底层技术/协议/硬件创新（同台账中协议雷达类项目的映射）；本作基于已验证的 PICO Spatial SDK 6.3.4 成熟能力，技术亮点在状态机、多窗口一致性、可靠性工程与可复现物料管线，属「创新 XR 作品」而非底层技术突破。

因此首选 **VR/AR 创新之星**（该类目面向具有创新性的 VR/AR 作品/项目，与本作「交互+叙事+体验」的创新构成最贴切）。若报名表单允许兼报或表单类目措辞不同，可在说明中同时主张「年度最佳 XR 技术创新」（五条技术亮点可直接支撑）；最终类目名称以表单实时显示为准。

### 2. 作品介绍（约 200 字；本稿 197 字，可直接粘贴）

「灯下回信」是面向 XR 头显的空间书信应用：以程序化绘制的暖色台灯书桌为舞台，用「注视一秒启封」的停留交互、书桌/信纸/写信台三窗口叙事与「写给未来的信」时间锁，把书信仪式感搬进空间计算，三窗口可同屏协同、状态实时同步。内置三封公有领域中文书信与 OFL 衬线排版，支持字号行距调节、TXT/PNG 导出、中英双语与无障碍开关；全离线、无账号、零网络权限，122 个自动化测试与 45 分钟模拟浸泡保障稳定。

### 3. 技术亮点 5 条

1. **多通道等价的注视启封状态机**：信封卡片实现 `Idle → Hovered → DwellProgress(0..1) → Opening → Opened` 状态机，约 1000ms 停留进度以 16ms 帧驱动进度环，视线离开约 200ms 回零；注视满程、手部捏合、手柄 trigger、常驻「启封」按钮与键盘 Enter/Space 全部汇入同一 `openLetter(id)`，并做卡片级一次性去重（`app/src/main/kotlin/io/github/boulea7/lampletters/core/state/DwellTracker.kt`、`ui/desk/EnvelopeCard.kt`；`docs/SPEC.md` §6.2–6.3）。
2. **三窗口叙事与单控制器一致性**：三个 Planar WindowContainer（书桌 1120×680dp、竖幅信纸 880×1180dp、写信台 1120×780dp）加右侧设置 Subwindow 与底部 Augment 胶囊，共享进程级 `LampLettersController` 与 Repository；跨窗口保存/已读/字号/滚动实时同步，返回经 `OnBackInvoked` 与 Compose BackHandler 分层路由；三窗最小尺寸约束（1040×640 / 760×1000 / 1000×700 dp）有 Roborazzi 截图回归（`Main.kt`、`platform/LaunchActivity.kt`、`docs/SPEC.md` §5）。
3. **零 3D 资产的程序化空间美术与灯光联动**：台灯剪影、光晕、光锥、木桌、墙面与春夏秋冬窗外光影全部由 Compose `Canvas` + `radialGradient/linearGradient` 绘制；灯亮度（0–100%）与色温（2200–4000K）在 `LampTokens` 同一插值体系联动灯色、光锥与桌面反光；四季主题只换天光/环境 tint/点缀色，品牌陶土 `#C05F3C` 保持不变；白色液态玻璃四层 alpha 令牌与「禁止黑/深灰实色描边」红线由代码与截图测试守护（`ui/desk/DeskScene.kt`、`tokens/LampTokens.kt`、`docs/SPEC.md` §4）。
4. **高级排版与无障碍工程**：随仓 SIL OFL Noto Serif SC 衬线正文（默认 22sp，18–34sp 可调、行距 1.5–2.2，边界按钮禁用），滚动位置按信件记忆；所有可点区域 ≥60dp、焦点环 3dp 陶土色；减少透明度（玻璃面转不透明暖纸并响应系统高对比/省电）、降低动态、音效/触觉分级开关；zh/en 双份 UI 文案即时切换并持久化；状态指示同时使用文字、图标与颜色（`ui/reader/ReaderScreen.kt`、`i18n/LampCopy.kt`、`docs/SPEC.md` §4.3/§9）。
5. **离线隐私与可验证可靠性**：Manifest 无 `INTERNET` 等任何权限、无账号与上报 SDK；`LampFileStore` 以单线程串行写队列 + 唯一 `.tmp` + 原子 rename 落盘，坏 JSON 隔离为 `*.corrupt-<ts>.json` 并以空库启动不崩溃；122 个 JVM 测试含固定种子 `20261204`、16ms 假时钟、45 模拟分钟/2317 个种子动作的 `SoakSimulationTest`（12 次持久化往返、4 次冷启动重建、损坏恢复、提交去重 357 次抑制断言），加 9 个 Robolectric/Roborazzi 测试与 61 个 Python 规则/管线测试；商店物料由真实 Compose 界面 JVM 渲染经脚本合成、全链路可复现（`core/store/`、`docs/SOAK_CHECKLIST.md`、`store/README.md`）。

### 4. 海报与演示素材路径

- 宽幅主海报（16:9，2560×1440 JPG，346 KB）：`/Users/ln/Developer/Personal/lamp-letters-xr/store/poster-2560x1440.jpg`
- 方形海报（1:1，1024×1024 JPG，60 KB）：`/Users/ln/Developer/Personal/lamp-letters-xr/store/square-poster-1024.jpg`
- 作品图标（1024×1024 JPG，52 KB）：`/Users/ln/Developer/Personal/lamp-letters-xr/store/icon-1024.jpg`
- 详情图三张（均 2560×1440 JPG）：`/Users/ln/Developer/Personal/lamp-letters-xr/store/detail-1.jpg`（书桌主窗与未来信倒计时）、`detail-2.jpg`（衬线信纸阅读窗与出处卡）、`detail-3.jpg`（写信台与未来信日期选择）
- 高清界面渲染底图（7 张 PNG）：`/Users/ln/Developer/Personal/lamp-letters-xr/store/screens/real-*.png`
- 演示视频：暂无成片；录制协议见 `/Users/ln/Developer/Personal/lamp-letters-xr/docs/SOAK_CHECKLIST.md` B 节（头显 30 分钟浸泡）与 `/Users/ln/Developer/Personal/lamp-letters-xr/store/README.md`「Optional: real-headset captures」；建议剪 1–3 分钟真实运行实录，镜头含三窗口同屏、注视进度启封、字号行距调节、未来信封存倒计时、TXT/PNG 导出与中英切换，MP4。
- 链接材料：仓库 <https://github.com/Boulea7/lamp-letters-xr>；README、`docs/SPEC.md`、`docs/LETTER_SOURCES.md`、`PRIVACY.md`、`ASSET_CREDITS.md`。
- 提交提醒：金陀螺报名截止 2026-12-06（仅剩窗口最短，先于 Space Program 处理）；报名入口与表单字段以官方文章二维码/「阅读原文」落地页实时状态为准；申报主体名称、联系人、手机、邮箱、微信等个人/主体信息由本人填写，本稿不含任何个人信息。

---

## 三、路演三句话（决赛路演 / 30 秒电梯陈述）

1. 「灯下回信」把写信这件慢事搬进 PICO 空间：一盏色温可调的暖台灯、一排信封，注视一秒即可启封，信纸在独立竖窗里以衬线排版展开。
2. 它用书桌、信纸、写信台三个协同窗口讲完「读信—写信—封存给未来」的完整仪式，未来信到期前只显示倒计时，把时间变成空间里的情感装置。
3. 全离线、无账号、零网络权限，内置三封公有领域中文书信，122 个自动化测试与可复现素材管线支撑稳定交付——这是一件可以放心戴上头显的安静作品。

---

> 本稿为可粘贴申报底稿：所有功能与数字均来自 `/Users/ln/Developer/Personal/lamp-letters-xr` 仓库文件（2026-12-04 只读核对）；提交前请按第 9 节锁定最新 Commit、按第 11 节补真机验证与视频，并以两个赛事报名表单的实时字段与规格为准。
