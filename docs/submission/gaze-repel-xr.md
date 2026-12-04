# 眼神退退退 Gaze Repel · 比赛申报稿

> 用途：PICO Space Program 2026 报名弹窗 / Vibe Lab 作品发布字段 / 官网作品确认，以及第十一届金陀螺奖申报表，可直接复制粘贴。
> 事实基准：仓库 `/Users/ln/Developer/Personal/gaze-repel-xr`（公开仓库 `https://github.com/Boulea7/gaze-repel-xr`），逐项核对日期 2026-12-04；所有功能、数字、素材规格均来自仓库文件并标注出处，未编造功能。
> 粘贴约定：标【粘贴】的段落可直接进表单；标【本人填写】的报名人姓名、手机号、微信、邮箱与提交当天 Commit 须由申报本人补全。本稿不含任何个人信息、内部信息，可公开。

---

## 一、PICO Space Program 2026（Space Program）

### 1. 作品名与版本

- 作品名（Vibe Lab「作品名称」，≤50 字符）：**眼神退退退 Gaze Repel**（出处：`vibelab.yaml` 的 `app.name`；`README.md` 标题）
- 报名/展示中文名：**眼神退退退**（`app/src/main/res/values/strings.xml` 等三处 `app_name`）
- 包名：`io.github.boulea7.gazerepel`（出处：`docs/SPEC.md` 头部）
- 版本名称：**0.1.0**（出处：`vibelab.yaml` 的 `version.name`；首个可玩实现）
- 内容分类：**游戏**（`vibelab.yaml` 的 `category: game`）

### 2. 一句话简介（官网报名弹窗「创意简介」，限 100 字；本稿正文实测 89 字符）【粘贴】

注视飘来的「烦恼团子」约0.6秒蓄力，捏合或扣扳机把它「退退退」弹飞；60–90秒一局眼手解压，连击、大招、双窗口榜单成就、挑战码同种子约战与每日挑战，全程离线、无账号、不联网。

- Vibe Lab「一句话简介」（限 80 字符）直接用仓库 `vibelab.yaml` 现有 slogan（实测 44 字符）：**注视烦恼团子蓄力，捏合「退退退」弹飞；60–90 秒眼手解压，双窗口榜单成就，全程离线。**
- Vibe Lab「应用简介」（≤1000 字符受限 Markdown）可直接采用 `vibelab.yaml` 的 `app.description`（首行已含【PICO Space Program 参赛作品】前缀，含全部玩法与特性条目）。

### 3. 作品介绍（要求 300–500 字；下方正文实测 461 字符，含标点、英文与数字）【粘贴】

《眼神退退退 Gaze Repel》是为 PICO Space Pro 打造的原生 Android 空间眼手解压游戏，单局 60–90 秒。加班、未读消息、催更、闹钟、周一例会化作五只原创马卡龙「烦恼团子」成波飘来：注视约 0.6 秒填满蓄力环，捏合或扣扳机把它「退退退」弹飞；视线连串叠连击，能量满可放大招清屏。三档难度、称号、12 成就、三难度 Top10 榜与可存相册的分享卡构成完整循环。

空间特性贯穿全程：1120×680dp 主窗口承载对局，排行榜与成就墙是独立第二窗口（960×720dp），同进程状态实时同步；设置为右侧 Subwindow，底部状态为空间 Augment，图标为 PICO R1001 三层 3D 图标。眼动+捏合、手柄射线+扳机、键盘三条等价路径汇入同一引擎，无眼动也能完整游玩；音效按团子水平位置做立体声像。

GR 挑战码与每日挑战用确定性种子实现纯离线同波约战：输码即复现同一波，同日所有设备同波。应用无网络权限、无账号统计，MIT 开源，132 个测试全绿，美术原创、音效全 CC0。

事实出处：`README.md`（玩法/输入/测试/许可）、`vibelab.yaml`、`docs/SPEC.md` §4–6 与 §9、`docs/ROADSHOW.md` §3、`app/src/main/kotlin/io/github/boulea7/gazerepel/core/ChallengeCode.kt`、`core/DailyChallenge.kt`、`audio/StereoPan.kt`、`PRIVACY.md`、`ASSET_CREDITS.md`。

### 4. 操作说明（编号步骤；覆盖眼动、裸手手势、手柄、键盘兜底）【粘贴或改写进 Vibe Lab 应用简介】

1. **启动与主菜单**：在 PICO Space Pro 应用库打开「眼神退退退」，进入白色液态玻璃主面板；默认简体中文，可在设置切 English。用视线或手柄射线指向「轻松 60s / 标准 75s / 挑战 90s」选择难度（默认标准，每波 4–5 只），捏合或扣扳机确认；键盘可用 Tab/方向键移动焦点、Enter 选择。
2. **开局**：指向赤陶色「开始一局」按钮并确认（裸手捏合 / 手柄扳机 / 键盘 Enter 等价），进入 3-2-1 倒计时。
3. **眼动 + 裸手捏合（核心路径）**：倒计时后注视一只飘来的烦恼团子，约 120ms 锁定防抖后出现目标环；持续注视约 600ms 蓄力环填满（满蓄有轻铃与触觉）；随后裸手捏合，团子沿飞散动画弹走，爆出粒子与分数，播放定位 boing 音与短促触觉。视线移开或切换目标时蓄力在 180ms 内衰减，不跨团子保留。
4. **手柄射线 + 扳机（最稳主路径与完整兜底）**：用手柄射线指向团子，射线悬停与眼动走同一条命中层管线（同样 120ms 防抖 + 600ms 蓄力），扣扳机即击退；射线点按所有界面按钮；手柄 Y/B 键承担系统返回层级。眼动未校准、反光或追踪异常时直接改用本路径，玩法完整不缺失。
5. **键盘兜底**：连接物理键盘后，`Tab` 或方向键（`→/↓` 下一只、`←/↑` 上一只）循环虚拟准星目标；`Space`/`Enter` 击退当前目标；`E`/`F` 释放大招（能量不足给提示）；`Esc` 按「设置 → Hall 窗口 → 暂停/结算 → 主菜单 → 退出」层级返回。
6. **连击与大招**：3 秒连击窗口内连续击退延续连击，5/10/15… 连击触发里程碑横幅与奖励；击退积累大招能量，满 100 后点底部「退！退！退！」按钮（注视+捏合或射线+扳机）或按 `E`/`F`，全屏冲击波清场。
7. **漏接与暂停**：团子抵达近线会扣精神值（轻松 10 / 标准 15 / 挑战 20）并中断连击；点右上暂停按钮或按 `Esc`、手柄 Y/B 进入暂停层（继续 / 重新开始 / 设置 / 返回主菜单），计时与帧循环冻结。
8. **结算与分享**：时间到或精神耗尽进入结算卡，查看分数、击退数、最高连击、满蓄完美、漏接、用时、大招六项数据、称号与新成就；点「保存分享图」渲染 1080×1350 卡片并经 MediaStore 存入系统相册 `Pictures/GazeRepel`（飞行模式可用）；点「查看排行榜」打开独立第二窗口。
9. **多窗口与设置**：在「排行榜与成就墙」窗口切换三档难度 Top10 与 12 成就墙（3×4 网格一屏全见、含解锁日期），用手柄 Y/B 或系统返回关闭；设置侧栏提供中英语言、标准/大/特大字号、降低透明度、减弱动态、音效开关与音量、触觉开关。
10. **离线约战闭环**：结算卡挑战码条点「复制」得到 `GR-XXXX-XXXX` 码；回主菜单点「挑战码约战」，粘贴或输入码（容错大小写、空格、连字符与 `GR` 前缀，校验失败提示重试），即按相同难度与确定性波次种子开出逐只相同的一波。点主菜单「每日挑战」瓦片则按当天日期派生种子开标准局，同日任何设备同波，每日最高分存本机。
11. **首局凝视教练**：首次游玩由真实事件驱动三态气泡——「盯住团子」→「蓄力已满，现在捏合」→ 首次击退成功总结；点「知道了」或成功态 2.2 秒自动结束后写入本机存档，之后永久不再出现。

### 5. 赛道与作品类型（按官方规则映射）

- **Space Program 报名意向赛道：`android` —— Spatial 空间应用创作**（官方弹窗三选一：`android`=Spatial 空间应用创作，对应 Android Kotlin Compose；依据 `docs/handoff/CONTEST_SUBMISSION_FLOW.md` §2.1 字段表）。
- **Vibe Lab 技术栈：`Android Spatial`**（`vibelab.yaml` 的 `build.tech_stack: android_spatial`）；内容分类：**游戏 / 休闲益智**（`category: game`；标签键 `vibelab_server_vibe_app_tag_casual_puzzle`，即休闲益智）。
- **金陀螺类目建议见第二部分**（与 Space Program 赛道相互独立，不要求一致）。
- 作品形态：原生 Android 空间应用（非 Unity/UE、非 WebXR），全部玩法在 PICO Spatial Compose 的 Planar 空间窗口内以 Compose Canvas 2D 伪纵深实现（`docs/SPEC.md` §13 明确不做 3D 引擎/Full Space）。

### 6. 技术栈与版本（事实出处：`README.md`「环境要求/构建」、`docs/SPEC.md` 头部与 §15.7、`gradle/libs.versions.toml`、`vibelab.yaml`）

- 语言/UI：Kotlin 2.1.20 + Jetpack Compose + **PICO Spatial SDK BOM `com.pico.spatial:bom:6.3.4`（Spatial Compose）**；`vibelab.yaml` 标记 `experimental_api: true`、图标规范 `PXRC-Package-R1001`。
- Android：compileSdk/targetSdk **35**，minSdk **32**；ABI 仅 **arm64-v8a**；云端 Vibe Lab 构建 JDK 17（字节码目标 ≤17），本机验证 JDK 21；Gradle Wrapper **8.13**、AGP **8.13.2**；构建可全程 `--offline` 复现。
- 架构：领域核心为无 Android 依赖的纯 Kotlin（`core/GameEngine.kt`、`WaveDirector.kt`、`GameRules.kt`、`ChallengeCode.kt`、`DailyChallenge.kt`、`CoachGuide.kt`、`Achievements.kt`、`TitleEvaluator.kt` 等）；数据层 `data/`（SharedPreferences 设置、`GameRepository` 原子 JSON、`ShareCardRenderer`、`MediaStoreSaver`）；空间层 `spatial/`（SoundPool 音频、触觉门面）；中英双语 `i18n/GazeCopy.kt`。
- 质量证据：**132 个 JUnit `@Test` 用例 0 失败**（`app/src/test/kotlin/`，含引擎状态机、蓄力时序、连击、挑战码校验和、日期种子固定向量、声像定律、JSON 坏档隔离）；Robolectric 4.18.1 + Roborazzi 1.49.0 在 JVM/NATIVE Skia 渲染真实生产 Compose 界面为 `store/screens/real-*.png`；仓库自检器 `tools/vibelab_check.py` v1.1.0 对物料尺寸体积、清单契约、APK `zipalign -P 16` 与 arm64 16KB ELF 对齐实测 **PASS 24 · FAIL 0**（`docs/SPEC.md` §15.7）；`tools/test_vibelab_check.py` 39 项自测全过。
- AI 创作工具如实填写（`vibelab.yaml`）：AI IDE/创作工具 **Claude Code**；主要 AI 模型 **Claude（Haiku 与 Opus 混合）**——批量物料与扇出用 Haiku，关键集成与评审用 Opus。

### 7. 多窗口说明（官方「交互体验」基本要求；出处：`vibelab.yaml` 的 `spatial.containers`、`docs/SPEC.md` §5、`docs/ROADSHOW.md` §3）

| 窗口/容器 | 机制与 id | 尺寸 | 内容与同步 |
| --- | --- | --- | --- |
| 主窗口 | `DefaultWindowContainer`，Manifest meta `pico.spatial.windowcontainer.id=MainPlanarWindow` | 1120×680dp Planar | 主菜单、游戏 Canvas 舞台与 HUD、倒计时/暂停/结算覆盖层、设置入口 |
| 排行榜与成就墙（独立第二窗口） | DSL `WindowContainer(id="GazeRepelHall")`，`enableMaterialBackground=true`，运行时经 `LocalSpatialNavigator.openWindowContainer("GazeRepelHall", …)` 打开 | 960×720dp Planar | 三档难度各 Top10 排行榜 + 12 成就 3×4 网格 + 累计统计；与主窗口同进程、共享 `GameApp` Compose 状态，结算后新纪录实时可见；可经窗口内按钮或手柄 Y/B/系统返回关闭 |
| 设置侧栏 | Compose `Subwindow(placement=Right, focusable=true)`，宽 360dp | 主窗口右侧轻面板 | 语言、默认难度、降低透明度、大字号、减弱动态、音效/音量、触觉、隐私与许可入口 |
| 底部状态胶囊 | Spatial `Augment(anchor=Bottom)` | 悬浮 pill | 菜单态语言/设置；对局态当前目标与大招就绪提示 |
| 启动图标 | PICO `PXRC-Package-R1001` 三层 PNG（`icon_3d_layer_{0,1,2}.png`）+ SDF 深度掩码 + 扁平 `mipmap-xxxhdpi/ic_spatial_launcher.png` | 1024×1024 源 | 赤陶玻璃卡 + 原创加班团子；`make_icon.py --check` 校验内切圆 alpha=255 红线 |

### 8. 开源许可与素材许可

- 代码：**MIT License**，Copyright (c) 2026 Boulea7（仓库根 `LICENSE`；`README.md`「素材与许可」）。
- 字体：捆绑 Noto Sans SC（`tools/fonts/NotoSansSC-VF.ttf`），**SIL OFL 1.1**（许可证文本 `tools/fonts/NotoSansSC-OFL.txt`）。
- 音效：游戏内 9 个音效全部为 **CC0 1.0**，文件位于 `app/src/main/assets/audio/game/`，逐条登记于 `ASSET_CREDITS.md`（含来源与作者）；无背景音乐。
- 美术：团子形象、图标、分享卡、海报均为本项目原创（`ui/game/BlobArt.kt`、`data/ShareCardRenderer.kt`、`tools/make_brand_art.py`、`tools/make_icon.py`、`tools/make_poster.py`），不使用任何现有 IP 形象，不以 emoji 充当图标或角色。
- 隐私：`PRIVACY.md`（简体中文 + 英文摘要）声明不收集个人数据；AndroidManifest 无任何 `uses-permission`（无 INTERNET），无统计/广告/账号/崩溃上报 SDK。

### 9. 仓库地址与 Commit ID 位置

- GitHub 仓库（公开，remote 已配置并与任务给定地址一致）：**https://github.com/Boulea7/gaze-repel-xr**（`vibelab.yaml` 的 `build.repo_url`；本机 `git remote -v` 实测 origin 指向该 URL）。
- Commit ID 登记位置：套件仓库 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md` 第 10 行，记录首次发布的 main 头：`b4d90ed1aa93b13e1ff565d4a3051bf382922daa`（2026-12-04 12:59 提交「chore: remove machine-specific paths before publishing」）；本稿核对时 gaze-repel-xr 本地 `HEAD` 同为该 40 位 SHA。
- **提交当天操作（本人执行）**：在 gaze-repel-xr 仓库运行 `git rev-parse main`（或 `git rev-parse HEAD`）取截止前最新 40 位 Commit，填入 Vibe Lab「GitHub Commit ID」与官网作品确认；若提交前有新提交，以最新 main 为准并先用该 HEAD 构建 release APK（`./gradlew --offline assembleRelease`）后跑 `python3 -I tools/vibelab_check.py --apk app/build/outputs/apk/release/app-release-unsigned.apk`，目标 0 FAIL。Vibe Lab CLI 路径则在提交时自动使用本地 Git HEAD（`vibelab.yaml` 注释说明 `commit_sha` 省略）。包名首次提交后不可改。

### 10. 素材清单与规格自检（2026-12-04 用 `sips`/`stat` 实测；规格依据 `docs/handoff/CONTEST_SUBMISSION_FLOW.md` §2.3 与 `store/README.md`）

| 用途 | 仓库内真实路径（根：`/Users/ln/Developer/Personal/gaze-repel-xr/`） | 实测规格 | 官方要求 | 自检 |
| --- | --- | --- | --- | --- |
| 作品图标 | `store/icon-1024.jpg` | 1024×1024 JPEG，55,496 字节（约 54 KiB） | 1024×1024，JPG/PNG，≤4MB | 通过 |
| 宽幅宣传海报（必填） | `store/poster-2560x1440.jpg` | 2560×1440（16:9）JPEG，284,297 字节（约 278 KiB） | 2560×1440，16:9，JPG ≤5MB | 通过 |
| 方形海报（赛事规则） | `store/square-poster-1024.jpg` | 1024×1024 JPEG，111,962 字节（约 109 KiB） | 1:1 1024×1024 JPG ≤5MB | 通过 |
| 详情图 1（结算卡） | `store/detail-1.jpg` | 2560×1440 JPEG，209,693 字节 | 1–7 张，2560×1440，≤5MB | 通过 |
| 详情图 2（核心玩法） | `store/detail-2.jpg` | 2560×1440 JPEG，204,702 字节 | 同上 | 通过 |
| 详情图 3（开始界面） | `store/detail-3.jpg` | 2560×1440 JPEG，260,203 字节 | 同上 | 通过 |
| 详情图 4（Hall 排行榜） | `store/detail-4.jpg` | 2560×1440 JPEG，258,549 字节 | 同上 | 通过 |
| 详情图 5（Hall 成就墙） | `store/detail-5.jpg` | 2560×1440 JPEG，307,711 字节 | 同上 | 通过 |
| 图标源图（再生成用，非上传项） | `store/source/icon-source-1024.png` | 1024×1024 透明 PNG，42,678 字节 | — | 源文件 |
| 真实界面渲染源（15 帧） | `store/screens/real-*.png`（如 `real-game-playing-zh.png` 2240×1360、`real-hall-achievements-zh.png` 1920×1440、`real-share-card-challenge-zh.png` 1080×1350 等） | Robolectric+Roborazzi JVM 真实 Compose 渲染 | 可直接作详情图/视频帧 | 与 `store/README.md` 维度表一致 |

- 五张详情图内容顺序与 `README.md`「截图与视觉物料」、`store/README.md` 规格表一致：结算卡 → 核心玩法 → 开始界面 → 排行榜 → 成就墙；全部由 `tools/make_poster.py` 用内置 OFL 字体把真实界面帧合成进白色玻璃相框，脚本运行时断言精确像素与 5MB 上限。
- 演示视频：仓库内**无 MP4/MOV/WebM 文件**，`vibelab.yaml` 的 `videos: []`；Vibe Lab 视频为选填（最多 3 个、MP4、≤500MB、1080/1440p、需封面）。建议按 `docs/ROADSHOW.md` §1 的 3 分钟分镜录制真实运行实录后再上传（见第二部分素材路径）。

### 11. 已知限制（诚实申报，出处：`README.md`「提交状态」、`docs/SPEC.md` §15.3–15.7、`docs/ROADSHOW.md` §4 Q1/Q8、`vibelab.yaml` 注释）

1. **真机验收尚未回填**：眼动注视/裸手捏合链路、独立 Hall 窗口真机表现、MediaStore 相册写入、设置持久化与 30 分钟稳定性/≥60fps 仍待仓库所有者在 PICO Space Pro 上按 `docs/SPEC.md` §15.3/§15.4 走查并勾选；`docs/SPEC.md` §15.6/§15.7 明确这些复选框保持未勾选，JVM 测试不能替代头显验收。因此 `vibelab.yaml` 的 `build.features` 目前只声明已具备完整兜底的 `controller_support`；`eye_tracking`/`hand_tracking` 待真机验证后再加（代码链路已实现并经 JVM/截图测试）。
2. **商店图非头显实拍**：`store/*.jpg` 是 Robolectric + Roborazzi 在 JVM 上渲染的**真实生产 Compose 界面**合成图，不是 PICO Space Pro 原生截图；提交前建议按 `store/README.md`「Real-device screenshots」清单采集 2560×1440 真机画面替换或增补到 detail-7。
3. **无在线社交**：没有服务器、账号、云排行榜或联机；排行榜与每日最佳为单机本机口径，「约战」靠 `GR-XXXX-XXXX` 挑战码经任意聊天工具线下传递同种子波次。
4. **音频体量小**：无背景音乐，仅有 9 个 CC0 短音效（击退、漏接、蓄力铃、里程碑风铃、结算/成就 jingle、大招 whoosh、两个 UI 音）。
5. **内容体量为休闲解压量级**：5 种原创团子、3 档难度、12 个成就、8 种称号；首版范围不含 3D 模型/Full Space/MR、内购广告、多语言（仅中英）与手机平板适配（`docs/SPEC.md` §13）。
6. **版本为 0.1.0 首个可玩实现**；Vibe Lab 云端打包以提交当天 GitHub 最新 Commit 为准，提交前需用该 HEAD 重建 release APK 并复跑自检器。

### 12. 提交前本人待办（自动化稿件不代提交）

- 官网报名弹窗：本人填写组长真实姓名、团队人数（≤4）、团队名称、手机号、微信、邮箱；赛道选 **Spatial 空间应用创作（android）**；创意简介用第 2 节 89 字正文；勾选条款。
- Vibe Lab 登录后：作品名/一句话/应用简介（用 `vibelab.yaml` 文案，首行参赛前缀）、版本 0.1.0 与版本说明、联系邮箱（本人邮箱；仓库刻意不含邮箱）、分类游戏、标签休闲益智、特性标签按真机验证结果勾选（当前至少「支持手柄」）、技术栈 Android Spatial、AI 工具 Claude Code / 模型 Claude Haiku 与 Opus 混合、公开仓库 URL 与当天 40 位 Commit、上传第 10 节全部素材。
- 官网「提交作品」确认弹窗：填报名手机号、作品名「眼神退退退 Gaze Repel」、仓库 URL、确认已提交 Vibe Lab；建议同步预约 12 月周五/六/日北京/上海/广州真机调试时段完成第 11 节真机验收。
- 金陀螺 12-06 截止窗口最短，先用第二部分材料提交；表单实际类目名称与字段以落地页实时显示为准（见 `docs/handoff/CONTEST_SUBMISSION_FLOW.md` §3.3/§5.3）。

---

## 二、第十一届金陀螺奖

### 1. 建议参评类目

**首选：第 9 类「年度人气 VR/MR 游戏」**（2026-11-03 启动长图类目名；倒计时文近义措辞为「年度最佳 VR/AR 新游」，提交时以表单实时类目名为准）。

理由（全部有仓库依据）：

- 作品在 Vibe Lab 清单中 `category: game`，是一款有完整游戏循环的 VR/MR 头显游戏：三档时长对局、波次、计分、连击、大招、精神值、结算、成就与排行榜（`vibelab.yaml`；`docs/SPEC.md` §4）。
- 它是 2026 年赛期内完成的全新作品（版本 0.1.0，2026-12-04 基线），运行于 PICO Space Pro（VR/MR 一体机），符合「新游/人气游戏」的内容形态；核心卖点是眼动+捏合的空间交互与可爱休闲定位，对应评审三维度中的产品体验。
- 备选：若表单允许且团队希望突出技术与创意独特性，可兼报/改报 **第 12 类「VR/AR 创新之星」**——本作的注视蓄力双输入、挑战码/每日确定性种子离线社交、位置立体声像与双窗口架构具备明确创新点（见技术亮点）；但按「一件作品选最贴切类目」原则，游戏类是第一选择。不建议报硬件/光学/AI 眼镜/电影/LBE/企业类：本作是纯软件内容，不涉及硬件、影视或大空间 LBE。

### 2. 作品介绍（约 200 字；下方正文实测 218 字符）【粘贴】

《眼神退退退 Gaze Repel》是 PICO Space Pro 原生空间眼手解压游戏（Kotlin + PICO Spatial Compose，MIT）。五只原创职场「烦恼团子」成波飘来：注视约 0.6 秒蓄力，捏合或扣扳机将其弹飞，连击叠分、大招清屏；三档难度、12 成就、双窗口榜单与分享卡构成完整循环。挑战码与每日挑战以确定性种子实现离线同波约战，音效随团子位置立体声像；无网络权限，132 测试全绿，素材原创或 CC0。

### 3. 技术亮点 5 条（每条附可核验代码/物料出处）

1. **眼动空间交互的完整游戏化链路与三路径等价输入**：基于 PICO Spatial Compose 的 hover/click 命中层（`ui/game/BlobHitLayer.kt`），每只团子叠 ≥60dp 且与 Canvas 几何同源的命中盒；纯 Kotlin 状态机实现 120ms 锁定防抖、600ms 满蓄、180ms 衰减（`core/GameEngine.kt`、`core/GameRules.kt`）；眼动+裸手捏合、手柄射线+扳机、键盘（Tab/方向键/Space/Enter/E/Esc）汇入同一 `repel()` 提交，无眼动也能完整游玩；首局真实事件驱动三态凝视教练（`core/CoachGuide.kt`，11 个 JUnit 用例）。
2. **纯 Kotlin 领域核心 + 132 个 JVM 测试与真实 UI 截图流水线**：引擎、波次导演、计分、成就、称号、挑战码、日期种子、声像数学均无 Android 依赖，132 个 `@Test` 0 失败；Robolectric + Roborazzi（NATIVE Skia）从生产 Composable 渲染真实界面帧并断言尺寸，商店海报/详情图即由这些真实帧合成（`app/src/test/kotlin/`、`store/README.md`、`tools/make_poster.py`）。
3. **零服务器的确定性同种子社交闭环**：`core/ChallengeCode.kt` 把难度 + 32 位波次种子 + 6bit 校验和编为 `GR-XXXX-XXXX` 8 字符码（字母表去除易混 I/O/0/1，解析容错大小写/空格/连字符/前缀），结算卡与 1080×1350 分享图（`data/ShareCardRenderer.kt`）印码，输码经 `WaveDirector.plan()` 复现逐只相同波次；`core/DailyChallenge.kt` 用 FNV-1a + SplitMix 把本地日期映射为确定性种子，同日跨设备同波，每日最佳原子写入 `profile.json`。Manifest 无 INTERNET 权限、无任何 SDK 上报。
4. **空间化音频与克制触觉**：`audio/StereoPan.kt` 是无 Android 依赖的等功率声像纯函数（左=cosθ、右=sinθ、θ=xNorm·π/2，中心 0.707/0.707，越界夹紧），击退 boing 与漏接 drop 用与命中盒同源的 `StageGeometry` x 分数驱动 `SoundPool` 左右音量；9 个音效全部 CC0 并在 `ASSET_CREDITS.md` 台账登记；触觉仅在满蓄/击退/里程碑/漏接/大招等刻意事件触发，悬停零震动（`spatial/SpatialHapticFeedback.kt`）。
5. **原生多窗口空间架构与可复现交付合规**：PICO Spatial SDK BOM 6.3.4 + Spatial Compose（Kotlin 2.1.20，compile/target SDK 35、minSdk 32、arm64-v8a）；主窗口 `MainPlanarWindow` 1120×680dp 与独立 `GazeRepelHall` 960×720dp 两个 Planar 窗口经 SpatialNavigator 运行时打开、同进程 `GameApp` 状态共享，另有右侧 Subwindow 设置与 Bottom Augment 状态胶囊；R1001 三层 3D 图标 + SDF 掩码；仓库自检器校验物料精确尺寸/体积、清单契约、APK zipalign -P16 与 16KB ELF 对齐，实测 0 FAIL；MIT 开源、原创矢量美术、OFL 字体与 CC0 音效台账齐全，`PRIVACY.md` 明示零数据收集。

### 4. 海报与演示素材路径（金陀螺表单图片/视频材料；根目录 `/Users/ln/Developer/Personal/gaze-repel-xr/`）

- 主视觉宽海报（16:9，2560×1440 JPG，278 KiB，已自检）：`store/poster-2560x1440.jpg`
- 方形主视觉（1:1，1024×1024 JPG，109 KiB）：`store/square-poster-1024.jpg`
- 应用图标（1024×1024 JPG，54 KiB）：`store/icon-1024.jpg`
- 详情截图 5 张（均 2560×1440 JPG，200–308 KiB）：`store/detail-1.jpg`（结算卡）、`store/detail-2.jpg`（核心玩法）、`store/detail-3.jpg`（开始界面）、`store/detail-4.jpg`（排行榜）、`store/detail-5.jpg`（成就墙）
- 可直接使用的真实界面 PNG 源帧（15 帧，含中英、每日挑战、挑战码弹窗、教练三态、分享卡）：`store/screens/real-*.png`（维度与内容见 `store/README.md` 维度表）
- 演示视频：仓库当前无视频文件；建议按 `docs/ROADSHOW.md` §1 的 3 分钟逐秒分镜（钩子 → 注视蓄力捏合实玩 → 连击/大招 → 结算/分享 → Hall 双窗口 → 挑战码/每日闭环 → 开源收尾）录制 PICO Space Pro 真实运行实录（1080p/1440p MP4，1–3 分钟，含头显视角与核心交互），并以 `store/poster-2560x1440.jpg` 或真机帧作封面；录制前可先用 `docs/ROADSHOW.md` §2 操作手册与 §2.5 兜底预案。金陀螺表单若接受公开视频链接，可同时准备 B 站/YouTube 链接（由本人发布）。

---

## 三、路演三句话（决赛路演/金陀螺陈述开场收尾可用）【粘贴】

1. 加班、未读消息、催更、闹钟、周一例会——这些职场烦恼今天变成了五只原创团子飘到 PICO Space Pro 面前：盯住它蓄力 0.6 秒，捏合一下，就把烦恼「退退退」弹飞，连串注视还能叠连击、能量满放大招清屏。
2. 它是一款真正的原生空间应用：眼动加捏合、手柄射线加扳机、键盘三条等价路径汇入同一引擎，主窗口之外还有独立第二窗口承载三难度 Top10 与 12 个成就，击退音效随团子在画面中的位置做立体声像，多窗口状态实时同步。
3. 挑战码和每日挑战让朋友在没有服务器、没有账号、应用不申请网络权限的情况下开出完全相同的一波团子；代码 MIT 开源、132 个测试全绿、界面截图是真实 Compose 渲染、美术原创且音效全 CC0——眼神退退退，把焦虑看清楚，再把它退掉，欢迎评委今天就和我们打同一波。

---

## 附：表单字段 → 本稿落点速查

| 表单/字段 | 直接取用内容 |
| --- | --- |
| Space Program 报名「创意简介」≤100 字 | 一、2 的 89 字正文 |
| 报名「意向赛道」 | `android` / Spatial 空间应用创作（Android Kotlin Compose） |
| Vibe Lab 作品名称 ≤50 | 眼神退退退 Gaze Repel |
| Vibe Lab 一句话简介 ≤80 | `vibelab.yaml` `app.slogan`（44 字符） |
| Vibe Lab 应用简介 ≤1000 | `vibelab.yaml` `app.description`（含参赛前缀与全部特性）；操作步骤用一、4 |
| Vibe Lab 版本名称/说明 | `0.1.0` / `vibelab.yaml` `version.notes` |
| Vibe Lab 内容分类/标签 | 游戏 / 休闲益智（`casual_puzzle`） |
| Vibe Lab 特性标签 | 当前仅勾选「支持手柄」（已验证兜底）；眼动/手势待真机验收后加（一、11） |
| Vibe Lab 技术栈/AI 工具/模型 | Android Spatial / Claude Code / Claude（Haiku 与 Opus 混合） |
| GitHub 仓库 + Commit | `https://github.com/Boulea7/gaze-repel-xr`；SHA 见 `docs/PUBLISHED_REPOS.md` 第 10 行，提交当天 `git rev-parse main` 刷新（一、9） |
| 图标/海报/详情图 | 一、10 表格 8 个已自检文件 + `store/screens/real-*.png` |
| 官网作品确认弹窗 | 报名手机号【本人填写】+ 作品名 + 仓库 URL + 已提交 Vibe Lab |
| 金陀螺类目 | 首选「年度人气 VR/MR 游戏」（表单实时名为准），备选「VR/AR 创新之星」 |
| 金陀螺 200 字介绍/技术亮点/素材 | 二、2 / 二、3 / 二、4 |
| 路演 | 三、三句话；完整 3 分钟分镜与 8 个评委问答见仓库 `docs/ROADSHOW.md` |

## 事实来源（仓库内文件，均为只读核对）

- `README.md`、`vibelab.yaml`、`store/README.md`、`docs/SPEC.md`（v0.1，含 §15 验收与验证记录）、`docs/ROADSHOW.md`
- `LICENSE`（MIT）、`PRIVACY.md`、`ASSET_CREDITS.md`、`gradle/libs.versions.toml`、`tools/vibelab_check.py` 与 `tools/vibelab_rules.json`
- 套件侧流程与字段依据：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/CONTEST_SUBMISSION_FLOW.md`、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`
- 素材规格与 SHA 已于 2026-12-04 用 `sips`/`stat`/`git rev-parse HEAD` 实测；本稿为申报草稿，所有提交动作与个人信息由申报本人完成。
