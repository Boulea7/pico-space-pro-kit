# 云息 Cloudbreath · 比赛申报稿（可直接粘贴）

> 对应赛事：PICO Space Program 2026 中国区（第一部分）与第十一届金陀螺奖（第二部分）；路演三句话见第三部分。
> 事实口径：本稿全部功能、数字、路径均来自作品仓库 `/Users/ln/Developer/Personal/cloudbreath-xr`（公开地址 https://github.com/Boulea7/cloudbreath-xr ），核对日期 2026-12-04；仓库工作树干净，本地 `git rev-parse HEAD` = `ece59be049d438b85cf638478e88f02bf7c7ff83`，与 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md` 登记的首次发布 main 头一致。
> 合规口径：粘贴段落不含任何第三方 IP/品牌名称（PICO 等赛事与平台官方名称除外），不含组长/联系人姓名、手机号、微信、邮箱等个人信息或内部信息；许可与素材见第 8 节。标【粘贴】的段落可直接复制进表单；「依据」行为仓库内出处，不粘贴。

---

## 一、PICO Space Program 2026（Spatial 空间应用赛道）

### 1. 作品名

【粘贴】云息 Cloudbreath

- 表单约束：Vibe Lab「作品名称」≤50 字符；官网「提交作品」弹窗作品名须与 Vibe Lab 完全一致（依据：`docs/handoff/CONTEST_SUBMISSION_FLOW.md` §2.1–2.4）。
- 应用内名称：默认中文「云息」，切换 English 后显示 `Cloudbreath`（依据：`README.md` 标题与屏幕清单；`docs/ROADSHOW.md` §2.1 第 2 步；`app/src/main/kotlin/io/github/boulea7/cloudbreath/i18n/CloudbreathStrings.kt`）。
- 包名（首次提交后不可改）：`io.github.boulea7.cloudbreath`；版本名 `0.1.0`、versionCode 1（依据：`app/build.gradle.kts` defaultConfig；`vibelab.yaml` version 节）。

### 2. 一句话简介（报名弹窗「创意简介」，≤100 字）

【粘贴】云息 Cloudbreath：完全离线的 PICO 空间呼吸应用。原创云团随 4-7-8、方块、共振三种节律缩放，注视云团捏合即练；CC0 音景混音、自动打卡、日历同步；无账号、无权限、无数据收集。

- 字数自检：含标点与英文共 99 个字符（Python `len()` 实测，2026-12-04），满足报名弹窗 maxlength=100（依据：`docs/handoff/CONTEST_SUBMISSION_FLOW.md` §2.1 字段表）。
- Vibe Lab「一句话简介」约束 ≤80 字符，直接使用仓库清单既有 slogan（`vibelab.yaml` `app.slogan`，实测 44 字符）：

【粘贴】注视云团捏合开始：三种精确呼吸节律、CC0 音景混音与打卡日历，完全离线的空间呼吸练习。

### 3. 作品介绍（300–500 字）

【粘贴】云息 Cloudbreath 是面向 PICO Space Pro 的完全离线空间呼吸练习应用，Kotlin + PICO Spatial SDK 6.3.4 原生开发，MIT 开源。
创新：节律即空间「活云」——原创 Canvas 柔白云团悬浮主窗口，缩放明暗是纯 Kotlin 时间线逐毫秒计算的相位函数，呈现 4-7-8（吸4屏7呼8秒）、方块（4-4-4-4）、共振（约5.5次/分）三种精确节律，配相位文字与倒计时；「睡前放松」8 分钟、「快速重置」6 分钟两个无语音序列按半开边界自动换节律。
空间特性：多窗口协同——独立打卡日历窗 cloudbreath_journal 含近 7 天趋势、五档月历与连续统计，顶部实时伴侣条与主窗口共享同一控制器，跨窗镜像相位、秒数与进度；右侧设置子窗口支持中英双语、三档字号、减少透明度与动效。
操作支持视线注视云团捏合、手柄射线扳机、键盘（Space/1/2/3/C/S/Esc）三通道等价；三套 CC0 音景可混音，完成自动打卡。应用零权限、无账号、无网络、无统计 SDK，数据仅存本机；125 项测试全绿，物料为真实界面渲染。

- 字数自检：正文 499 个原始字符（不含换行）；按「中文字 + 英文/数字词」计约 305 字，落在 300–500 区间。
- 事实依据：节律参数与序列边界 `docs/SPEC.md` §4.1、§4.1.1；多窗口 `docs/SPEC.md` §5 与 `README.md` 核心亮点；输入映射 `docs/SPEC.md` §8；隐私 `README.md` 隐私与数据、`PRIVACY.md`；测试与物料 `README.md` 工程结构、`store/README.md`。
- Vibe Lab「应用简介」（≤1000 字符、受限 Markdown）可直接使用仓库已填好的 `vibelab.yaml` `app.description`（首行含「【PICO Space Program 参赛作品】」前缀；该前缀位置官方表单未逐字证实，提交前以当期表单/FAQ 为准，见 `vibelab.yaml` 第 26–27 行注释与 `docs/handoff/CONTEST_SUBMISSION_FLOW.md` §2.2）。

### 4. 操作说明（编号步骤；眼动视线 / 手势捏合 / 手柄 / 键盘四路径）

以下步骤与 `docs/ROADSHOW.md` §2.2 的 15 步头显手册、`docs/SPEC.md` §4.3 状态机一致；各输入路径在代码中等价汇聚到同一批控制器动作（依据：`app/src/main/kotlin/io/github/boulea7/cloudbreath/ui/BreathStageScreen.kt`、`ui/JournalWindow.kt`、`platform/LaunchActivity.kt`）。

1. 从 PICO 启动器打开「云息 / Cloudbreath」：进入默认主窗口 `MainPlanarWindow`（1120×680dp），左侧配置面板、中央待机柔白云团、右下蓝色「开始」、底部状态胶囊显示「准备就绪」。
2. 选择节律：视线（眼动注视）移到「4-7-8 / 方块 / 共振」任一模式卡，待系统悬停高亮后做捏合手势；或用 PICO 6DoF 手柄射线指向卡片扣扳机；或键盘按 `1`/`2`/`3`（分别对应 4-7-8 / 方块 / 共振，仅 READY 且无遮罩时生效）。默认共振呼吸。
3. 选择时长与序列：捏合/扳机/`Tab`+`Enter` 选择「3 / 5 / 10 分钟」分段（默认 5 分钟）；也可点选顶部「练习序列」卡「睡前放松」（共振 3 分 → 4-7-8 5 分，共 8 分钟）或「快速重置」（方块 3 分 → 4-7-8 3 分，共 6 分钟）。
4. 检查声音：视线移到左侧配置面板底部固定紧凑行「提示音」，捏合开关、拖动音量（默认开、35%）；在音景分段选「无 / 雨 / 森林鸟鸣 / 风」（默认雨、音量 40%）；三通道独立音量与任意混音在右侧设置子窗口调整。
5. 开始练习：视线注视中央云团，出现悬停高亮后捏合云团；或点「开始」按钮；或按 `Space`/`Enter`（焦点不在其他控件时）。云团随相位缩放明暗，相位大字「吸气 / 屏息 / 呼气」与倒计时秒数同步；序列模式下舞台底部出现「序列 i/n · 当前节律」胶囊。
6. 跟随呼吸：无需操作。三种节律时间为 4-7-8（吸 4s → 屏 7s → 呼 8s，周期 19s）、方块（吸/屏/呼/屏各 4s，周期 16s）、共振（吸 5.5s → 呼 5.4s，周期 10.9s）；相位切换时提示音开启则有轻柔钟声；云形变是引擎相位进度的纯函数，暂停冻结不跳变。
7. 暂停 / 继续：再次捏合云团、点「暂停/继续」或按 `Space`；云上出现「已暂停」胶囊，相位与倒计时冻结，暂停时间不计入活跃时长。
8. 打开打卡日历第二窗口：点顶部「打卡日历」按钮、手柄扳机，或按 `C`。独立窗口 `cloudbreath_journal`（默认 760×980dp）打开：顶部 slim「实时呼吸伴侣条」显示脉冲云点、当前相位、剩余秒数与相位进度（与主窗口同一状态源）；下方为连续天数、累计分钟、练习次数、本月打卡四指标、近 7 天趋势柱、六周月历（五档强度 + 粗对勾 + 今天标记，可翻历史月、不可翻未来月）与最近 20 条记录。日历窗内按 `C`/`Esc` 或点「关闭」关闭。
9. 打开设置：点顶部「设置」齿轮、扣扳机或按 `S`，右侧 360dp 子窗口提供语言（中文 / English 即时切换）、减少透明度（纯白实底）、字号三档、减少动效、触觉、提示音、三通道音景音量、数据与隐私说明、清空全部打卡（二次确认）与关于。
10. 结束练习：点主窗口「结束」→ 确认卡显示已练习时长，选「继续练习」或「结束并记录」；活跃满 60 秒才点亮日历日。自然计时到点则自动完成：淡出音景、播完成轻音与成功触觉、写打卡并弹完成面板（模式时长、连续天数 / 累计分钟 / 本月打卡；「再来一次」重放同一序列、「查看打卡日历」、「返回」）。
11. 验证多窗口同步：在完成面板点「查看打卡日历」（或按 `C`），新记录行即时出现在日历窗；会话结束后顶部伴侣条自动隐藏。
12. 返回与退出：手柄 `B`/`Y`、Android 13+ 返回手势或键盘 `Esc` 走统一返回优先级链：清空确认 → 结束确认 → 设置子窗口 → 进行中会话结束确认 → 完成面板 → 日历窗 → READY → 退出应用。

输入兜底说明（诚实口径）：

- 眼动 / 视线与手势：本应用不调用专属眼动追踪 API、不申请眼动或手势权限；「注视悬停 + 捏合」由 PICO 系统眼手输入链提供，应用通过 `spatialHoverEffect()` 与标准 Compose `clickable` 接收（依据：`docs/SPEC.md` §8 权限行、§9.2 明确不做眼动专属交互；`vibelab.yaml` features 节注释）。
- 手柄（首选兜底）：PICO 6DoF 手柄射线 + 扳机操作全部控件，`B/Y` 触发系统返回链；`vibelab.yaml` 特性标签如实仅声明 `controller_support`（支持手柄）。
- 键盘（代码已实现并可彩排验证）：蓝牙键盘 `Tab` 移动焦点、`Enter` 激活当前控件；`Space` 在焦点不在按钮/开关/芯片上时全局等价切换开始/暂停；`1/2/3` 选节律；`C` 打开/关闭日历；`S` 打开设置；`Esc` 走完整返回链（依据：`docs/ROADSHOW.md` §2.3；`BreathStageScreen.kt` 与 `JournalWindow.kt` 键事件）。
- 若注视漂移或佩戴不佳，直接改用手柄射线，不要反复尝试捏合（`docs/ROADSHOW.md` §2.3 第 3 条）。

### 5. 赛道与作品类型（按官方规则映射）

- 报名意向赛道（官网报名弹窗三选一，提交值 `android`）：**Spatial 空间应用创作（Android Kotlin Compose 方向）**。官方映射：`android` = Spatial 空间应用创作，技术方向 Android Kotlin Compose，Vibe Lab 技术栈选「Android Spatial」（依据：`docs/handoff/CONTEST_SUBMISSION_FLOW.md` §2.1 赛道选项表）。
- Vibe Lab 技术栈单选：**Android Spatial**（`vibelab.yaml` `build.tech_stack: android_spatial`；SDK 为 `com.pico.spatial:bom:6.3.4` Spatial Compose）。
- 内容分类（作品类型）：**应用**（`vibelab.yaml` `category: application`，非游戏）。内容标签建议选预设字典中的「实用工具」，并可按表单自定义标签补充「健康放松 / 呼吸练习」（每个 ≤10 字符）；仓库清单当前使用预设键 `vibelab_server_vibe_app_tag_social_lifestyle`，提交时以登录后实时表单字典与校验为准（依据：`vibelab.yaml` tags 注释；`docs/handoff/CONTEST_SUBMISSION_FLOW.md` §2.2 标签字段）。
- 特性标签：按仓库诚实口径勾选「支持手柄」（`features: [controller_support]`）；注视 + 捏合属系统输入链能力，是否同时勾选「手势追踪 / 视线追踪」以表单定义与真机核验结果为准，不夸大（依据：`vibelab.yaml` 第 73–77 行；`docs/handoff/CONTEST_SUBMISSION_FLOW.md` §2.2 特性标签枚举）。
- AI 创作工具 / 模型字段（Vibe Lab 单选，赛事鼓励披露 AI 创作过程）：AI IDE 选 `Claude Code`；主要 AI 模型按 `vibelab.yaml` 如实填「Claude（haiku 与 opus 混合）」（依据：`vibelab.yaml` `build.ai_tool` / `build.ai_model` 及「必须描述真实生产工具链」的文件头注释）。

### 6. 技术栈与版本

| 项 | 版本 / 口径 | 依据 |
| --- | --- | --- |
| 语言 / UI | Kotlin 2.1.20；Jetpack Compose + PICO Spatial Compose（`com.pico.spatial:bom:6.3.4`，含 core / foundation / ui-platform / ui-foundation / ui-design / ui-sense / ui-tracking） | `gradle/libs.versions.toml`；`app/build.gradle.kts` |
| 构建工具 | AGP 8.13.2、Gradle 8.13（wrapper）；本地验证 JDK 21（Temurin），Vibe Lab 云构建与 CI 为 JDK 17；Java/Kotlin 字节码目标 11 | `gradle/libs.versions.toml`；`.github/workflows/ci.yml`；`README.md` 构建节 |
| SDK / ABI | compileSdk 35、targetSdk 35、minSdk 32；仅 `arm64-v8a`；原生库 16KB ELF 页对齐（`p_align ≥ 0x4000`）、APK `zipalign -P 16` | `app/build.gradle.kts`；`vibelab.yaml` build 扩展键 |
| 平台 | PICO Space Pro / PICO OS 6；Spatial SDK 6.3.4 需 Manifest meta-data `pico.spatial.use_experimental_api=1` | `docs/SPEC.md` 抬头；`vibelab.yaml` spatial 节 |
| 应用版本 | versionName `0.1.0`、versionCode 1（首个参赛实现） | `app/build.gradle.kts` defaultConfig；`vibelab.yaml` version |
| 数据与依赖 | 不引入 Room / 网络库；设置存 `SharedPreferences("cloudbreath_settings")`；打卡以 `org.json` 原子写 `filesDir/cloudbreath/journal.json`；运行时依赖仅 AndroidX 与 PICO Spatial SDK，无统计 / 广告 / 崩溃上报 SDK | `README.md` 隐私与数据；`docs/SPEC.md` §6；`app/build.gradle.kts` dependencies |
| 测试 | 125 个测试：114 个纯 JVM（core 10 类 98 个 + state 2 类 9 个 + 伴侣条相位映射 7 个等）+ 11 个 Roborazzi 1.49.0 / Robolectric 4.18.1（graphicsMode=NATIVE）真实 Compose 截图测试；README 记录 test-results XML 实测 0 失败 / 错误 / 跳过 | `README.md` 工程结构；`store/README.md`；`gradle/libs.versions.toml` |
| 质量门禁 | `python3 -I tools/vibelab_check.py`（清单 / 物料 / APK 规则，要求 0 FAIL）；`python3 -I -m unittest discover -s tools`；spatial-lint strict 模式 0 error 0 warning（lint 位于同级 pico-space-pro-kit 检出） | `README.md` 构建与验证；`store/README.md` 提交前清单；`vibelab.yaml` version.notes |

### 7. 多窗口说明

应用为单进程多表面结构，全部窗口共享同一个 `CloudbreathController.shared` 单例与 Compose 可观察状态（`settings` / `sessionStatus` / `frame` / `journalView`）：

1. 主窗口 `MainPlanarWindow`（AndroidManifest 中 `windowcontainer.id`，`Form.Planar`，默认 1120×680dp）：呼吸舞台 + 左侧可滚动配置面板 + 顶部品牌 / 打卡日历 / 语言 / 设置 + 底部 `Augment` 状态胶囊。
2. 独立第二窗口 `cloudbreath_journal`（`WindowContainer`，默认 760×980dp，`ContainerResizeType.Automatic`，稳定 id 单例）：四指标、近 7 天趋势柱、六周月历、最近 20 条记录；顶部固定 slim「实时呼吸伴侣条」读取共享 `controller.frame`，镜像吸 / 停 / 呼相位、本阶段剩余秒数、相位进度与脉冲云点（暂停时冻结，无会话时隐藏）。
3. 设置 `Subwindow`（右侧 360dp，`SubwindowPlacement.Right`）：语言、字号、透明度、动效、触觉、提示音、三通道音景音量、数据隐私、清空数据与关于。
4. `Augment` 底部胶囊：状态文案（准备就绪 / 练习中 mm:ss / 已暂停 / 已打卡）+ 语言快捷切换。

可直接验证的多窗口价值：主窗口完成一次练习 → `JournalRepository` 原子追加 → `journalView` 快照刷新 → 日历格点亮、连续天数 / 累计分钟即时变化；练习进行中打开日历窗，伴侣条与主舞台相位逐帧一致。同步范围为同设备同进程，无跨进程或跨设备同步（已知边界，见第 11 节）。依据：`README.md` 核心亮点 / 屏幕清单 / 关键交互；`docs/SPEC.md` §5；`docs/ROADSHOW.md` Q3；`vibelab.yaml` spatial.containers。

### 8. 开源许可

- 应用代码：**MIT License**，Copyright (c) 2026 Boulea7（依据：仓库根 `LICENSE`；`README.md` 许可与素材署名）。
- 音频：5 个随 APK 分发的 OGG（`app/src/main/assets/audio/ambient_rain.ogg`、`ambient_birds.ogg`、`ambient_wind.ogg`、`cue_bell.ogg`、`complete_jingle.ogg`）均为 **CC0-1.0** 公有领域素材，逐条原始来源、作者与校验见 `ASSET_CREDITS.md`；仓库未复制任何 CC-BY / OGA-BY 等带署名义务音频。
- 图形与字体：云标、云团、日历 / 雨滴 / 鸟鸣 / 风等图形为仓库内原创矢量或 Pillow 绘制（`app/src/main/kotlin/io/github/boulea7/cloudbreath/ui/CloudIcons.kt`、`ui/CloudCanvas.kt`、`tools/make_cloud_source.py`、`tools/make_icon.py`）；海报文字使用随仓 Noto Sans SC（SIL Open Font License 1.1，许可文本 `tools/fonts/NotoSansSC-OFL.txt`，字体 `tools/fonts/NotoSansSC-VF.ttf`）。
- 仓库为公开仓库，无 keystore、签名密码或密钥入仓；Vibe Lab 对 Android Spatial 作品按 GitHub 仓库 + Commit 云端打包并统一签名，产物仅 APK、目标 arm64-v8a（依据：`README.md`；`store/README.md`；`docs/handoff/CONTEST_SUBMISSION_FLOW.md` §2.3）。

### 9. 仓库地址与 Commit ID

- GitHub 仓库（公开）：**https://github.com/Boulea7/cloudbreath-xr**（本机 `git remote -v` 实测 origin 指向该地址；`vibelab.yaml` `build.repo_url` 同值；Vibe Lab 规定作品发布后仓库地址不能改动）。
- Commit ID 登记位置：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md` 表格中「Boulea7/cloudbreath-xr」一行，首次发布 main 头为 `ece59be049d438b85cf638478e88f02bf7c7ff83`。
- 2026-12-04 只读核对：仓库当前在 `main` 分支，`git rev-parse HEAD` = `ece59be049d438b85cf638478e88f02bf7c7ff83`（提交 `chore: remove machine-specific paths before publishing`，2026-12-04 13:00:22 +0800），`git status` 无未提交改动，与 PUBLISHED_REPOS 登记一致。
- **提交当天必填动作**：按 `docs/PUBLISHED_REPOS.md` 说明「比赛提交时要以提交当天的最新提交 ID 为准」，在作品仓库根执行 `git rev-parse main`（或 `git rev-parse HEAD`）复制完整 40 位十六进制 SHA，填入 Vibe Lab「GitHub Commit ID」与官网「提交作品」确认；确认该 Commit 已推送、Vibe Lab 云打包对应同一版本；2026-12-19 09:00（北京时间）截止前最后一次有效提交进入评审。本稿撰写时不代填未来 SHA。

### 10. 素材清单与规格自检（路径均为仓库内真实文件；尺寸 / 体积为 2026-12-04 本机实测）

官方规格依据：`docs/handoff/CONTEST_SUBMISSION_FLOW.md` §2.3（图标 1024×1024、JPG/PNG ≤4MB；宽幅海报 16:9 2560×1440 JPG ≤5MB；方形海报 1:1 1024×1024 JPG ≤5MB；详情图 1–7 张、2560×1440、单张 ≤5MB）；仓库自检口径见 `store/README.md` 规格表与 `docs/VIBELAB_RULES.md`。

| 素材 | 仓库路径（相对 cloudbreath-xr/） | 规格要求 | 实测尺寸 | 实测体积 | 自检 |
| --- | --- | --- | --- | --- | --- |
| 作品图标 | `store/icon-1024.jpg` | 1024×1024；JPG/PNG；≤4 MB | 1024×1024 | 49,301 B（≈48 KiB） | 通过 |
| 宽幅宣传海报 | `store/poster-2560x1440.jpg` | 2560×1440（16:9）；JPG；≤5 MB | 2560×1440 | 302,547 B（≈295 KiB） | 通过 |
| 方形海报（赛事要求） | `store/square-poster-1024.jpg` | 1024×1024（1:1）；JPG；≤5 MB | 1024×1024 | 51,430 B（≈50 KiB） | 通过 |
| 详情图 1 呼吸舞台 | `store/detail-1.jpg` | 2560×1440；≤5 MB；共 1–7 张 | 2560×1440 | 244,738 B | 通过 |
| 详情图 2 音景混音 | `store/detail-2.jpg` | 同上 | 2560×1440 | 210,098 B | 通过 |
| 详情图 3 打卡日历 | `store/detail-3.jpg` | 同上 | 2560×1440 | 241,084 B | 通过 |
| 详情图 4 完成闭环 | `store/detail-4.jpg` | 同上 | 2560×1440 | 249,587 B | 通过 |
| 详情图 5 无障碍设置 | `store/detail-5.jpg` | 同上 | 2560×1440 | 243,155 B | 通过 |
| 详情图 6 日历伴侣条 | `store/detail-6.jpg` | 同上 | 2560×1440 | 289,957 B | 通过 |

补充素材（非表单直接上传项，供金陀螺 / 路演 / 复核）：

- 11 张真实 Compose 渲染源图 `store/screens/real-*.png`（Roborazzi/Robolectric 在 JVM 上渲染，与真机同一套 Compose 树、颜色、圆角与文案令牌）：主舞台 READY 中文 / 英文、吸气、序列、暂停 5 张为 2240×1360；设置音景 / 无障碍顶部 2 张为 720×1360；打卡日历 / 空日历 2 张为 1520×1960、伴侣条帧 1520×2080；完成面板 2240×1360。面板尺寸与来源对照见 `store/README.md` 渲染表。
- 包内 PICO PXRC-Package-R1001 三层启动器图标与 SDF 深度掩码：`app/src/main/res/drawable/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`、`app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`、`app/src/main/res/values/drawables_3d.xml`（依据：`store/README.md`；`README.md` 截图与商店物料）。
- 物料可复现：`.venv/bin/python tools/make_poster.py` 重生成海报与 detail-1..6；`.venv/bin/python tools/make_icon.py --check` 校验 PXRC 内切圆红线与 JPG 体积；`python3 -I tools/vibelab_check.py` 汇总清单 / 物料 / APK 自检（仓库记录 0 FAIL）。
- 视频：仓库内当前没有 MP4 / MOV / WebM 文件（全仓 find 实测），`vibelab.yaml` `videos: []`；若提交演示视频，按 `docs/ROADSHOW.md` §1 三分钟分镜录制真实运行（Vibe Lab 视频选填：最多 3 个、MP4、1080p 或 1440p、≤500MB、每组须有 2560×1440 封面）。

### 11. 已知限制（诚实披露，供审核与问答）

1. **空间形态**：当前版本是 PICO Spatial Compose 的**平面窗口**空间 UI（Planar 玻璃窗口 + 视点跟随 Augment 胶囊 + 6DoF 控制器），云团为窗内 Compose Canvas 2D 原创绘制；尚未实现 Full Space 全体积 3D 云、粒子或透视空间锚定（`docs/SPEC.md` §5.3、§9.2；`docs/ROADSHOW.md` Q1）。
2. **设备与 ABI 范围**：仅构建 `arm64-v8a`，针对 PICO Space Pro / PICO OS 6 与 PICO Spatial SDK 6.3.4（compile/target SDK 35、minSdk 32）验证；未在其他头显型号或系统版本上验证（`app/build.gradle.kts`；`docs/SPEC.md` 抬头）。
3. **真机验证边界**：开发流程不对头显执行任何 adb 写操作；真机安装、启动、30 分钟 soak 与真机补拍截图由使用者本人在 PICO Space Pro 上完成。现有商店图是 JVM（Robolectric NATIVE + Skia）渲染的同一套真实 Compose 树，可证明界面与令牌一致，但不等同真机渲染性能与佩戴可读性（`README.md` 构建与验证；`store/README.md`；`docs/ROADSHOW.md` Q7）。
4. **功能范围**：无账号、登录、云同步、多设备、社交 / 分享卡片、排行榜、课程、语音引导、在线音频、健康平台接入与数据导出；练习序列仅 2 个、音景仅 3 通道；无定时提醒 / 后台练习 / 凝视驻留确认 / 语音控制（`docs/SPEC.md` §9.2；`docs/ROADSHOW.md` Q8）。
5. **无障碍验证**：已实现中英双语、三档字号、减少透明度（纯白实底）、减少动效、触觉与提示音开关、≥60dp 热区与语义 contentDescription，但未在系统读屏（TalkBack）上做真机专项验证；注视捏合命中率依赖头显追踪与佩戴状态，已提供手柄 / 键盘完整兜底（`docs/ROADSHOW.md` Q6；`docs/SPEC.md` §8）。
6. **健康声明**：4-7-8、方块、共振均为常见放松呼吸练习参数；云息是练习工具而非医疗设备，不提供诊断或治疗建议（`docs/ROADSHOW.md` Q2）。
7. **材料与字段状态**：仓库暂无演示视频文件；版本为 0.1.0 首个参赛实现；`vibelab.yaml` 中 `contact_email` 仍为注释占位（第 58 行），提交前由申报人填入真实联系邮箱；报名弹窗的组长姓名、手机号、微信、邮箱与团队人数等个人信息不在本稿中，由申报人本人填写。

---

## 二、第十一届金陀螺奖申报

> 赛事信息与 14 个类目依据 `docs/handoff/CONTEST_SUBMISSION_FLOW.md` §3（官方启动长图逐个数出的 14 类目，2026-12-04 核对；报名截止 2026-12-06；报名二维码 /「阅读原文」表单的实际类目名、字段与字数以提交时实时页面为准）。

### 1. 建议参评类目：第 12 类「VR/AR 创新之星」

理由：

- 第 1–7 类为硬件 / 光学 / 微显示 / 技术底座 / 机器人遥操作方向（年度最佳 AI 眼镜、AI+AR 眼镜、VR/MR 硬件、AR 光学、XR 机器人遥操作数采奖、XR 技术创新、XR 微显示技术）；云息是纯软件空间应用，无自研硬件或底层光学 / 显示技术，不适合硬件与技术底座类。
- 第 8 类「年度最佳 AI 3D 应用」以 AI / 3D 为核心；云息的节律引擎是确定性纯 Kotlin 状态机，产品功能本身不含 AI 模型（AI 仅用于开发工具链并已在 `vibelab.yaml` 如实披露），不贴切。
- 第 9「年度人气 VR/MR 游戏」、第 10「年度最佳虚拟现实电影奖」、第 11「年度最佳 XR LBE 大空间内容」分别要求游戏、影视、大空间业态；云息是单人健康 / 效率工具，非游戏、非影片、非 LBE。
- 第 13「VR/AR 卓越贡献企业」、第 14「年度 VR/AR 影响力企业」面向企业主体；云息以个人 / 小团队开源作品申报，主体形态不符。
- 第 12「VR/AR 创新之星」面向具有新颖交互与产品创意的 XR 项目 / 团队，与云息核心竞争力直接对应：呼吸节律成为逐毫秒相位驱动的空间云团、主窗 + 独立日历窗 + 实时伴侣条的跨窗口状态协同、眼手 / 手柄 / 键盘三通道等价输入、零权限完全离线的隐私闭环。对照评审三维度（技术创新、产品体验、应用价值），云息在产品体验与交互创新上证据最充分（125 个测试、真实界面物料、MIT 开源可复现）。
- 若表单允许一件作品兼报多个类目且类目措辞有差异，可把第 6「年度最佳 XR 技术创新」作为备选（技术亮点 1、2 的引擎与多窗口状态架构可作技术说明）；本稿建议单选第 12 类，最终以表单实际类目名为准。

### 2. 200 字作品介绍

【粘贴】云息 Cloudbreath 是完全离线的 PICO 空间呼吸练习应用。原创柔白云团随 4-7-8、方块、共振三种经逐毫秒单测核验的节律缩放明暗，注视云团捏合即可开始或暂停；两个无语音序列（睡前放松 8 分钟、快速重置 6 分钟）自动切换节律。独立打卡日历窗含近 7 天趋势、五档月历与连续统计，顶部实时呼吸伴侣条与主窗口共享状态、跨窗同步相位；三套 CC0 音景可混音，支持手柄与键盘兜底、中英双语与无障碍设置。应用零权限、无账号、无数据收集，Kotlin Spatial Compose 原生开发，MIT 开源，125 项测试全绿。

- 字数自检：约 200 字（中文字 170 + 英文 / 数字词约 20；原始字符 258）。事实依据同第一部分第 3 节。

### 3. 技术亮点 5 条

1. **逐毫秒核验的呼吸相位引擎**：`core/BreathPatterns.kt`、`BreathTimeline.kt`、`BreathSession.kt`、`SessionProgram` 为无 Android 依赖的纯 Kotlin 领域逻辑；相位常量、倒计时取整、序列半开分段边界、暂停不计活跃时间均有 JVM 单测；云缩放是 `BreathFrame` 的纯函数（正弦缓动，缩放 0.88↔1.10、光晕 alpha 0.45↔1.0），暂停冻结不跳变、切后台按墙钟增量正确结算（`docs/SPEC.md` §4.1；`README.md` 工程结构）。
2. **跨窗口单一状态源的空间多窗协同**：`state/CloudbreathController.kt` 单例以 Compose 可观察状态同时驱动 1120×680dp 主窗口、760×980dp 独立 `cloudbreath_journal` WindowContainer、360dp 设置 Subwindow 与 Augment 胶囊；`ui/BreathCompanionBar.kt` 的相位映射是纯函数并配 7 个专测，两窗同帧镜像相位 / 秒数 / 进度，打卡写入后快照实时刷新（`docs/ROADSHOW.md` Q3；`vibelab.yaml` spatial.containers）。
3. **三通道等价输入与完整返回链**：视线注视 + 捏合（PICO 系统眼手输入链 + `spatialHoverEffect()` / 标准 `clickable`）、6DoF 手柄射线扳机与 B/Y（`platform/LaunchActivity.kt` 注册 `OnBackInvokedCallback` 并接入控制器返回优先级）、物理键盘 Space/Enter/1/2/3/C/S/Esc 与 Tab 焦点；所有可点区域 ≥60dp，spatial-lint strict 0 问题（`docs/SPEC.md` §8；`docs/ROADSHOW.md` §2.3）。
4. **零权限离线与可恢复数据工程**：`app/src/main/AndroidManifest.xml` 不声明任何 `uses-permission`（无 INTERNET），不集成统计 / 广告 / 崩溃 SDK；设置持久化于 SharedPreferences；`JournalStore` 以临时文件 + fsync + 原子改名写 `journal.json`，保留 `.bak` 备份、损坏隔离与恢复、写请求合并队列；5 个 CC0 OGG 随 APK 分发并在 `ASSET_CREDITS.md` 逐条登记来源与许可（`PRIVACY.md`；`README.md` 隐私与数据）。
5. **测试与物料的可复现流水线**：125 个测试全绿（114 纯 JVM + 11 Roborazzi/Robolectric 真实 Compose 渲染截图测试）；CI 在 JDK 17 运行 `assembleRelease` 与 `tools/vibelab_check.py`（含 zipalign -P16、16KB ELF 对齐、物料尺寸体积校验）；海报与 6 张详情图由真实 Compose 截图经 `tools/make_poster.py` 与随仓 OFL Noto Sans SC 合成，图标经 `tools/make_icon.py` 通过 PXRC 红线校验（`store/README.md`；`.github/workflows/ci.yml`）。

### 4. 海报与演示素材路径

- 主视觉海报（16:9，2560×1440，302,547 B）：`/Users/ln/Developer/Personal/cloudbreath-xr/store/poster-2560x1440.jpg`（仓库相对路径 `store/poster-2560x1440.jpg`）。
- 方形主视觉（1024×1024，51,430 B）：`/Users/ln/Developer/Personal/cloudbreath-xr/store/square-poster-1024.jpg`。
- 应用图标（1024×1024，49,301 B）：`/Users/ln/Developer/Personal/cloudbreath-xr/store/icon-1024.jpg`。
- 详情 / 展示图 6 张（均 2560×1440）：`/Users/ln/Developer/Personal/cloudbreath-xr/store/detail-1.jpg` 至 `detail-6.jpg`；建议叙事顺序：呼吸舞台 → 音景混音 → 打卡日历 → 完成闭环 → 无障碍设置 → 日历伴侣条（与 `docs/ROADSHOW.md` §3 物料对照一致）。
- 真实界面渲染源图 11 张：`/Users/ln/Developer/Personal/cloudbreath-xr/store/screens/real-*.png`（可作表单补充图片或视频帧素材）。
- 演示脚本与问答：`/Users/ln/Developer/Personal/cloudbreath-xr/docs/ROADSHOW.md`（三分钟分镜 + 15 步头显手册 + 兜底方案 + 8 个评委问答）；产品规格：`/Users/ln/Developer/Personal/cloudbreath-xr/docs/SPEC.md`；隐私政策：`/Users/ln/Developer/Personal/cloudbreath-xr/PRIVACY.md`。
- 演示视频：仓库暂无视频文件（`vibelab.yaml` `videos: []`，全仓无 mp4/mov/webm）；金陀螺表单若要求视频，建议按 `docs/ROADSHOW.md` §1 分镜录制 1–3 分钟真实运行实录（含主舞台相位与倒计时、捏合暂停、日历窗伴侣条同步、完成打卡面板），导出 MP4；视频产出前不得在申报表中声称已有演示视频。

---

## 三、路演三句话

1. 「云息 Cloudbreath 是一朵会呼吸的云——它把 4-7-8、方块、共振三种精确呼吸节律，变成 PICO 空间主窗口里随相位逐毫秒缩放的原创云团；用户注视云团捏合就能开始，全程可以不看按钮。」
2. 「它不是手机呼吸应用的 2D 移植：练习主窗、独立打卡日历窗和顶部实时呼吸伴侣条共享同一个状态源，跨窗口同步相位与打卡；注视捏合、手柄、键盘三条路径等价，而且零权限、无账号、完全离线。」
3. 「代码以 MIT 开源在 github.com/Boulea7/cloudbreath-xr，125 个测试全绿，海报与详情图全部由真实 Compose 界面渲染合成——欢迎评委按仓库文档复现，也欢迎在 PICO Space Pro 上亲自跟这朵云呼吸三分钟。」

---

## 附：提交动作与字段对照提醒（依据 `docs/handoff/CONTEST_SUBMISSION_FLOW.md`）

- 时间窗：第十一届金陀螺奖报名 **2026-12-06** 截止（表单实际类目名 / 字段 / 附件规格以二维码落地页为准）；PICO Space Program 报名与作品提交均于 **2026-12-19 09:00（北京时间）** 关闭，截止后锁定评审版本与 Commit。
- Space Program 三步：① 官网免登录报名弹窗（组长真实姓名、团队人数 ≤4、团队名称、手机号、微信、邮箱、≤100 字创意简介、意向赛道选 `android`；个人信息由申报人本人填写，本稿不含）；② 本人 PICO 账号登录 Vibe Lab，按 `vibelab.yaml` 填写字段并关联公开仓库与提交当天最新 40 位 Commit ID；③ 官网「提交作品」弹窗用与报名一致的手机号、作品名「云息 Cloudbreath」、仓库 URL 完成确认。
- 本稿为只读材料稿：撰写过程未修改 `/Users/ln/Developer/Personal/cloudbreath-xr` 仓库任何文件、未提交任何表单；所有个人 / 联系字段与最终 SHA 留待申报人本人在提交当天核对填写。
