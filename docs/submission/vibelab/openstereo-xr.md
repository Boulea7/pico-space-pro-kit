# OpenStereo 开源2D转立体 — Vibe Lab 提交包（PICO Space Program 2026）

> 生成日期：2026-12-05。用途：把本文件各字段直接粘贴进 PICO Vibe Lab「发布新作品」表单
> （`https://developer-cn.picoxr.com/vibelab/myapp/create`，表单实测地图见
> `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`，2026-12-05 只读实测），并按第 2 节清单上传素材。
> 产品事实全部来自应用仓库 `/Users/ln/Developer/Personal/openstereo-xr`
> （GitHub <https://github.com/Boulea7/openstereo-xr>，`gh` 核实 `visibility=PUBLIC`、默认分支 `main`）：
> `README.md`、`vibelab.yaml`、`app/build.gradle.kts`、`store/README.md`、`PRIVACY.md`、
> `tools/make_store_assets.py`（物料顺序与文案源头）、`tools/vibelab_check.py`（2026-12-05 复跑
> **PASS 26 · WARN 2 · FAIL 0**）。
> 字数全部用 `/tmp/lamp-assets-venv/bin/python -I` 以 Python `len()` 计算（含标点与换行），
> 自检脚本留底 `/tmp/openstereo-vibelab/count_fields.py`。
> **2026-12-05 交叉评审（PICO 审核员 + 比赛评委视角）已独立复算**：从本 md 围栏块直接抽取
> 字段重数（脚本 `/tmp/openstereo-review/verify.py`）、用 Pillow 复测全部素材尺寸/体积/SHA，
> 并修订 §1.13 一句话简介、§1.14 简介输入通道句、§1.21 审核备注 3 分钟路径；详情图 6 的
> 「三通道输入」卡重绘为眼动捏合/手柄射线/物理键盘三图示（暂存文件已更新，原版备份
> `/tmp/openstereo-review/backup/openstereo-detail-6-original.jpg`）。修订清单见第 8 节。
> 本任务只新建本文件与 `/Users/ln/Developer/Personal/_assets/vibelab/openstereo-xr/` 暂存副本，
> **未改动 openstereo-xr 仓库任何文件，未在 Vibe Lab 点击任何提交/保存按钮**。
> 诚实口径与仓库一致：真机 adb/头显验收（双眼融合、眼动捏合命中率、MiDaS 时延、30 分钟浸泡）
> 尚未由 Agent 执行，见第 5 节风险 R2。

---

## 0. 提交总览（提交前先核对这张表）

| 项 | 值 | 核实方式 / 来源 |
| --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/openstereo-xr` | `git remote get-url origin`（原始带 `.git`，表单用不带 `.git` 的干净 URL；与 `vibelab.yaml` `build.repo_url` 一致）；`gh repo view` 核实 PUBLIC |
| 仓库可见性 | **公开** | `gh repo view Boulea7/openstereo-xr --json visibility` → `PUBLIC`；表单选「公开」，**不需要** Deploy Key |
| GitHub Commit ID | `de8566960ac5a6eb7a2af46a4a110dd088ce2fa2` | `git rev-parse HEAD` = 40 位；`git ls-remote origin refs/heads/main` 返回同一 SHA，已推送 |
| 包名 applicationId | `io.github.boulea7.openstereo` | `app/build.gradle.kts:12`；非模板默认值；**首次提交后不可改**（改了即另一个应用） |
| 版本名称 | `0.1.0` | `app/build.gradle.kts` `versionName="0.1.0"`、`versionCode=1`（versionCode 由平台覆写，无需关心） |
| 技术栈 | **Android Spatial** | `vibelab.yaml` `build.tech_stack: android_spatial`；工程为 Kotlin + PICO Spatial SDK 6.3.4 原生 Gradle 工程 |
| 内容类型 | **应用** | `vibelab.yaml` `app.category: application`（页面选项「应用 / 游戏」） |
| 特性标签 | **手柄**（仅勾 1 项） | `vibelab.yaml` `build.features: [controller_support]`；页面枚举「手柄」=`featureController`（规则表 platform_code 8） |
| 目标发布地区 | 中国大陆地区（页面固定，不可选） | CONSOLE_MAP §1.3 |
| 赛事联动截止 | **2026-12-19 09:00（北京时间）** Space Program 报名与作品提交同时截止 | CONSOLE_MAP §2.1；Vibe Lab 云打包+人工审核需要时间，建议 12-12 前完成首次提交 |
| 本地合规自检 | `vibelab_check` PASS 26 / WARN 2 / FAIL 0；199 个 JVM 测试 0 失败；spatial-lint strict 0 error | 2026-12-05 复跑；README「构建与测试」 |

> **提交当天必做**：若在提交前为处理第 5 节 R1 等风险而向仓库推了新 commit，
> 必须重新 `git rev-parse HEAD` 取新的 40 位 SHA、确认 `git ls-remote` 已同步，再填表单；
> 版本名称若与已提交版本不同（首次提交无此约束），更新版本时版本名称必须变化。

---

## 1. 表单逐字段内容（按页面顺序）

### 1.1 GitHub 仓库地址（必填）

```text
https://github.com/Boulea7/openstereo-xr
```

- 字数：40 字符；格式符合 `https://github.com/{用户名}/{仓库名}`。
- 来源：`git remote get-url origin`、`vibelab.yaml:77`。
- 注意：作品发布后仓库地址不能改；一个仓库只放一个应用，本仓库根目录即工程根目录（含 `gradlew`、`app/`），符合要求。

### 1.2 仓库可见性（输入合法 URL 后出现，必填）

选 **公开 / Public**。仓库已核实为 PUBLIC，无需配置 Deploy Key。

### 1.3 GitHub Commit ID（必填）

```text
de8566960ac5a6eb7a2af46a4a110dd088ce2fa2
```

- 40 位十六进制，正则校验通过；与 `origin/main` 远端一致（2026-12-05 核实）。
- 来源：`cd /Users/ln/Developer/Personal/openstereo-xr && git rev-parse HEAD`。
- **最终提交日会更新**：以提交当天 `git rev-parse HEAD` 为准（见第 0 节提示）。

### 1.4 技术栈（必填，单选）

选 **Android Spatial**（页面精确选项 `vibelab_web_creator_techStackAndroidSpatial`）。
不要选「其他」。工程满足 Android Spatial 云打包要求：Gradle wrapper 8.13、AGP 8.13.2、
compileSdk/targetSdk 35、minSdk 35、Java/Kotlin 字节码目标 11（云端 JDK 17 可构建）、
仅 `arm64-v8a`、无 release 签名配置（`app/build.gradle.kts` 无 `signingConfigs`，
本地产物为 `app-release-unsigned.apk`，由平台统一签名）、依赖均来自公开 Maven
（PICO Spatial BOM 来自 `artifact.bytedance.com/repository/Volcengine`，LiteRT 来自 Maven Central）。

### 1.5 内容类型（必填，单选）

选 **应用**（不是游戏）。

### 1.6 特性标签（必填，多选，至少 1 项）

**只勾选「手柄」**（页面第 8 个选项，对应 `controller_support`）。

口径说明（与仓库 `vibelab.yaml:82-85` 注释及同批 6 个申报稿一致）：

- 应用的全部控件基于 PICO design Compose 标准控件，在 Space Pro 上**裸手眼动注视悬停 + 捏合**
  与手柄射线+扳机、物理键盘三条输入链等价可用（每个动作都有键盘焦点路径，
  `InteractionFocusGuardTest` 覆盖九操作）。
- 但应用 **Manifest 不声明 `EYE_TRACKING` / `HAND_TRACKING` 等权限、不接入眼动/手部追踪 SDK、
  不读取眼动或关节数据**；眼动+捏合走的是 PICO Spatial 系统标准 hover/click 输入链。
  因此按诚实口径不勾「视线追踪」「手势追踪」，也不勾体感/MR/Avatar/表情等无关项。
- 若作者本人在真机完成眼动捏合矩阵验证并认为应申报，可在提交时或后续版本更新时加勾
  「手势追踪」「视线追踪」；本稿不提前虚报。审核备注（§1.21）已如实描述眼动+捏合操作方式。

### 1.7 版本名称（必填，≤50 字符）

```text
0.1.0
```

- 5/50 字符；与 `versionName`、`vibelab.yaml` 一致。页面示例为 `V1.0.0` 风格，`0.1.0` 同样合法。

### 1.8 版本说明（必填，≤1000 字符）

粘贴下面围栏内全部文本（本稿实测 **980/1000** 字符，含 3 个换行；已按 Vibe Lab 口径把
仓库 `vibelab.yaml` 的 817 字 notes 中「签名由作者完成」的本地状态改为平台统一签名口径）：

```text
v0.1.0 首个提交版本。面向 PICO Space Pro 的离线开源 2D 转立体播放器：Kotlin + PICO Spatial SDK 6.3.4，Gradle 8.13 / AGP 8.13.2，Java/Kotlin 目标 11，compileSdk/targetSdk 35、仅 arm64-v8a、16KB 页对齐；工程无 release 签名配置，APK 由平台统一签名。
功能：普通照片（JPEG/PNG）与普通视频（MP4/WebM）经系统 SAF 选择器或其他应用「打开方式」导入，不申请存储权限；三档相对深度——零模型确定性快速估深 QUICK、固定 SHA-256 的 MiDaS v2.1 Small FP16（LiteRT，构建期校验、权重不入库、缺失自动回退）、用户自备对齐灰度图（±2% 宽高比门禁）；纯 Kotlin CPU DIBR 逐像素重投影（z-buffer 覆盖、亚像素采样、空洞补齐与透明混合），视差硬限单眼画宽 2%，强度 0 档与源图逐像素一致（单测锁定）；合成左右半幅 SBS 经 StereoImage(SideBySide) 分眼输出，支持「左右对照」平面检查与原创 L/R 眼序标记片。
播放与界面：播放/暂停、拖拽落点 seek（松手才跳转）、静音、原声 MediaPlayer 时钟与音频焦点降级；强度 0–100%（默认 45%）与舒适 30%/标准 45%/强 80% 三预设、对比原图、交换双眼并按文件记忆；W1 媒体库主窗 + W2 放映窗 + 调整/设置 Subwindow 双窗拓扑；高对比实底面板、减少动效、≥60dp 热区与语义标签；中英双语；裸手眼动+捏合、手柄射线+扳机、物理键盘（Space/Enter、方向键、M、Esc）三通道等价。
质量与隐私：199 个 JVM 测试 0 失败（含 45 分钟种子 soak 仿真与真实存储往返）、20 帧以上 Roborazzi 真实 Compose 截图、spatial-lint strict 0 error、三道合规门禁与 vibelab_check FAIL 0；Manifest 零 uses-permission、无 INTERNET，无账号/分析/广告，深度与重投影全端侧完成，数据存应用私有目录，MIT 开源。
```

- 来源：改写自 `vibelab.yaml` `version.notes`（817 字符）；事实点对应 `README.md`、`app/build.gradle.kts`。

### 1.9 AI IDE（必填，单选）

选下拉精确选项 **Claude Code**（11 字符；页面选项列表含 `Claude Code`，自定义上限 20 字符）。

- 依据：`vibelab.yaml:80` `ai_tool: "Claude Code"`；本仓库 WP1–WP10 由 Claude Code 多代理工作流
  建造（kit `docs/BOARD.md` W77/W79 记录该批应用以 haiku 工作流生产）。
- 备注：本机另有 `codex/openstereo-ai` 探索 worktree（`/Users/ln/Developer/Personal/_wt/apps/openstereo-xr-codex-ai`），
  但它与主线同在 `de85669` 且未形成提交到 `main` 的 Codex 版本；本次提交的主线工程工具链按仓库 manifest 填 Claude Code。

### 1.10 主要 AI 模型（必填，单选可搜索，可自定义 ≤20 字符）

两个等价填法，二选一：

1. **推荐（下拉）**：在搜索框输入 `Claude Haiku`，从数百项模型列表中选提交当天实际存在的
   Claude Haiku 系列条目（列表由 `/api/v1/vibe-app/ai-models` 分页返回，需登录；以页面实际选项为准）。
2. **自定义粘贴值**：

```text
Claude Haiku/Opus
```

   - 17/20 字符，符合自定义名称 ≤20 字符限制（页面 i18n 键 `primaryAiModelHint` 明确）。
   - 口径依据：`vibelab.yaml:81` 原文「Claude Code 工作流（haiku 扇出 / sonnet / opus 关键步骤分级）」；
     按实际分工，大扇出实现/测试/物料以 Haiku 为主力，关键架构、集成与终审用 Sonnet/Opus
     （与同批 cloudbreath/focusspace/wordspace/lamp-letters/spatialfiles/gaze-repel 申报稿同一口径）。
   - 若想显式包含 Sonnet，自定义值 `Claude Haiku/Sonnet` 为 19 字符（但省略 Opus）；不建议超过 20 字符。
   - 该字段会在 Vibe Lab 面向用户展示，真实性由创作者本人最终核对。

### 1.11 队友（选填）

**留空**（`vibelab.yaml` `build.teammates: []`，仓库作者为 Boulea7 个人）。
如用户要署名：最多 3 位、每个名字 ≤20 字符、不可重名、纯文本不绑定账号。

### 1.12 作品名称（必填，≤50 字符）

```text
OpenStereo 开源2D转立体
```

- 18/50 字符。与启动器中文标签（`app/src/main/res/values-zh/strings.xml` `app_name`）、
  `vibelab.yaml` `app.name`、README 标题一致；英文环境标签为 `OpenStereo`。
- **Space Program 官网作品提交弹窗的「作品名称」必须与此完全一致**（≤80 字符，本值 18）。

### 1.13 一句话简介（必填，≤80 字符）

```text
本地 2D 照片/视频一键变 PICO 双眼立体：端侧相对深度 + 逐像素 DIBR，开源免费、全程离线。
```

- **53/80 字符（2026-12-05 交叉评审修订版）**：把结果钩子「一键变双眼立体」前置，与海报主标题
  「本地 2D 一键变立体」（§1.17）同口径，评委在作品列表里 1 秒能 get 到价值；技术差异化
  （端侧相对深度、逐像素 DIBR）与信任点（开源免费、全程离线）全部保留，无夸大（默认 QUICK
  即自动估深，DIBR 为逐像素重投影，MIT + 零权限属实）。
- 仓库 `vibelab.yaml` `app.slogan` 母本原文为 46 字符：
  `开源免费的 PICO 本地 2D 转立体播放器：端侧相对深度 + 双眼 DIBR，全程离线。`
  若要求表单与仓库 manifest 逐字一致，可回退母本（同样 46/80 合规、准确，只是钩子较弱）；
  本包推荐用上面的修订版。该字段不参与 Space Program 关联校验（关联靠作品名 + 简介首行前缀）。

### 1.14 作品简介（必填，富文本，≤1000 字符；首行必须是参赛前缀）

粘贴下面围栏内全部文本（交叉评审修订版实测 **938/1000** 字符；首行已是
`【PICO Space Program 参赛作品】`，与 Space Program 关联要求一致
（CONSOLE_MAP §2.3 / 官方说明：首行前缀缺失会导致 Space Program 无法关联 Vibe Lab 作品）；
本块以 `vibelab.yaml` `app.description` 为母本，7 个自然段中仅第 4 段补入三通道输入一句
（评委评分「交互体验」明确看手柄/手势操作），其余原样；直接粘贴为纯文本段落即可，
不需要使用富文本工具栏加格式）：

```text
【PICO Space Program 参赛作品】
OpenStereo 开源2D转立体是面向 PICO Space Pro 的离线本地 2D 转立体播放器（Kotlin + PICO Spatial SDK 6.3.4，包名 io.github.boulea7.openstereo，MIT 开源）。
经系统文件选择器或「打开方式」选入本机照片与视频，不申请任何权限；设备端三档估计相对深度：零模型确定性快速估深、固定 SHA-256 的 MiDaS Small FP16（构建期校验、权重不入库、缺失自动回退）、用户自备对齐灰度图（±2% 门禁）；CPU DIBR 逐像素重投影生成左右半幅 SBS，视差硬限单眼画宽 2%，经 StereoImage(SideBySide) 分眼输出。
功能覆盖 W1 媒体库（内置照片样片、最近继续、引导、空错态）与 W2 放映窗（StereoSurface、播放/暂停/跳转/静音、原声时钟、焦点降级）、强度 0-100%（默认 45%）与三预设、对比原图、交换双眼、左右对照、调整/设置 Subwindow、高对比/减动效、中英双语；裸手眼动注视+捏合、手柄射线+扳机、物理键盘三通道等价（每个动作均有键盘焦点路径）、双窗拓扑契约。
质量事实：199 个 JVM 测试 0 失败（含种子 20261204 的 45 分钟有界 soak：2700 个虚拟 tick 与真实文件存储往返、5 次重建恢复）；20 帧以上 Roborazzi 真实 Compose 截图；spatial-lint strict 0 error；IP/泄漏/许可证三道门禁及 12 项夹具测试全绿；vibelab_check FAIL 0。
边界诚实：v0.1 只处理普通 2D 与相对深度，不支持 SBS/TB 片源、全景、NAS、字幕（计划 v0.2）；MODEL 帧率依设备，头显实测前不提供性能数字；真机 soak、眼融合与签名发布由作者按 docs/SOAK_CHECKLIST.md 执行。
隐私：Manifest 零 uses-permission、无 INTERNET，无账号/分析/广告，模型仅构建期获取，运行期全离线，数据存应用私有目录。
```

### 1.15 内容标签（必填，最多 5 个，每个 ≤10 字符）

推荐组合（第 1 个从下拉字典选中文项，后 4 个用「添加内容标签」自定义输入）：

| 顺序 | 标签 | 字数 | 类型 | 依据 |
| --- | --- | --- | --- | --- |
| 1 | `影音娱乐` | 4 | 下拉预设 | 前端文案键 `vibelab_server_vibe_app_tag_media_entertainment` = 「影音娱乐」（抓取的 `starling_zh.json` 核实），即 `vibelab.yaml` `app.tags` 所用键 |
| 2 | `2D转立体` | 5 | 自定义 | 核心功能 |
| 3 | `本地播放器` | 5 | 自定义 | 产品形态 |
| 4 | `开源免费` | 4 | 自定义 | MIT + 免费 |
| 5 | `离线隐私` | 4 | 自定义 | 零权限/无网络 |

- 5 个标签全部 ≤10 字符，满足页面「最多选择 5 个标签，单个标签不超过 10 个字符」。
- 保守备选：只选下拉预设 `影音娱乐`，或再加一个预设 `实用工具`（`vibelab_server_vibe_app_tag_utility`）。
  若担心自定义标签审核口径，用保守组合即可，不影响提交。
- 不要选下拉里疑似未翻译的 i18n key 项（CONSOLE_MAP §1.3 记录下拉混入 4 个 key 文案）；
  选中文「影音娱乐」即可。

### 1.16 作品图标（必填，1024×1024，jpg/jpeg/png，≤4MB）

上传暂存文件（推荐直接用这个目录）：

```text
/Users/ln/Developer/Personal/_assets/vibelab/openstereo-xr/openstereo-icon-1024x1024.jpg
```

- 规格实测：JPEG 1024×1024，122,769 字节（0.12 MiB），远低于 4MB；与仓库
  `/Users/ln/Developer/Personal/openstereo-xr/store/icon-1024.jpg` 字节一致（SHA-256 前 12 位 `656de2f835dd`）。
- 内容：原创青/琥珀双眼 SBS 品牌符号（L 青、R 琥珀 + 三层深度折线 + 双色圆环），浅色底，
  无第三方 IP、无文字截断；已 Read 看图核验。
- 注意：包内 PXRC-R1001 三层启动器图标在 `app/src/main/res/drawable-nodpi/icon_3d_layer_*.png`
  （由 `tools/make_app_icons.py` 生成），那是打进 APK 的图标；表单上传的是商店展示图标，用上面这张。

### 1.17 宣传海报（必填，横版 2560×1440，16:9，≤5MB）

```text
/Users/ln/Developer/Personal/_assets/vibelab/openstereo-xr/openstereo-poster-2560x1440.jpg
```

- 规格实测：JPEG 2560×1440，321,861 字节（0.31 MiB）；与 `store/poster-2560x1440.jpg` 一致
  （SHA `a955994f7b1b`）。
- 内容：浅色品牌渐变底；左上「PICO SPACE PROGRAM · 参赛作品」徽章 + 主标题「本地 2D 一键变立体」
  + 英文名与一句功能说明 + 5 个特性胶囊；右侧为真实 W2 播放器简体中文 Compose 渲染帧
  （原创「山间旅行」几何标记片）；底部「OpenStereo v0.1 · MIT License · 简体中文 / English · 全程离线」。
  所有文字完整无半切、无黑边、无近黑大面积底、无第三方 IP；已 Read 核验。
- 海报自带参赛徽章，与作品简介首行前缀、Space Program 关联要求呼应，不冲突。

### 1.18 详情页截图（必填，1–7 张，2560×1440，jpg/jpeg/png，单张 ≤5MB）

按下列顺序多选上传 7 张（多文件 input 一次选入，顺序即 detail-1→7；
暂存目录文件名已带序号）：

| 上传顺序 | 暂存路径（`/Users/ln/Developer/Personal/_assets/vibelab/openstereo-xr/` 下） | 仓库源文件 | 画面徽章/主题 | 尺寸 | 体积 |
| --- | --- | --- | --- | --- | --- |
| 1 | `openstereo-detail-1-2560x1440.jpg` | `store/detail-1.jpg` | 01 选片·估深·SBS 分眼（W1 媒体库 zh + W2 左右对照真实 SBS 帧） | 2560×1440 | 377,763 B / 0.36 MiB |
| 2 | `openstereo-detail-2-2560x1440.jpg` | `store/detail-2.jpg` | 02 强度·预设·对比·换眼（调整面板 MODEL 就绪 zh） | 2560×1440 | 297,074 B / 0.28 MiB |
| 3 | `openstereo-detail-3-2560x1440.jpg` | `store/detail-3.jpg` | 03 播放条·进度·原声·键盘（拖拽态 + 音频中断横幅） | 2560×1440 | 370,189 B / 0.35 MiB |
| 4 | `openstereo-detail-4-2560x1440.jpg` | `store/detail-4.jpg` | 04 主库窗 + 放映窗双窗（W1 zh + W2 播放器 zh） | 2560×1440 | 342,121 B / 0.33 MiB |
| 5 | `openstereo-detail-5-2560x1440.jpg` | `store/detail-5.jpg` | 05 调整·设置·无障碍（设置 zh + 高对比调整 zh） | 2560×1440 | 310,921 B / 0.30 MiB |
| 6 | `openstereo-detail-6-2560x1440.jpg` | `store/detail-6.jpg` | 06 中英双语·全量键表（W1 Library en + Settings en；左下「三通道输入」卡为评审增强图示：眼动捏合 / 手柄射线 / 物理键盘） | 2560×1440 | 351,334 B / 0.34 MiB（增强版） |
| 7 | `openstereo-detail-7-2560x1440.jpg` | `store/detail-7.jpg` | 07 MIT 开源·本地隐私（许可与合规页 + 设置 zh） | 2560×1440 | 339,162 B / 0.32 MiB |

- 7 张全部为 JPEG 2560×1440、单张 ≤0.37 MiB（限 5MB）。其中 detail-1..5、detail-7 共 6 张与仓库
  `store/detail-{1..5,7}.jpg` **字节一致**（SHA-256 前 12 位分别
  `5ec9a504cd29` / `df7b40ab9747` / `b5335f0a60a5` / `091207cd0ea6` /
  `41ce4252eb55` / `3519560a5c49`）；**detail-6 为 2026-12-05 交叉评审增强版**
  （新 SHA 前 12 位 `bec440223f93`，351,334 字节）：在原合成图上仅重绘左下
  「三通道输入等价」卡，把原「单键盘图标 + 文字」升级为「眼动捏合 / 手柄射线 / 物理键盘」
  三枚原创矢量图示卡（配色/圆角/字体与全稿一致）；两张真实英文 Compose 帧、其余三张卡、
  标题徽章、页脚与「真实 Compose 界面 JVM 渲染 · 非 mock」胶囊均未改动。原版 detail-6
  备份在 `/tmp/openstereo-review/backup/openstereo-detail-6-original.jpg`（SHA `2b71dafd6a69…`），
  如需与仓库逐字节一致可把备份覆盖回暂存目录。
- 增强原因（评委视角）：Space Program 评分标准「交互体验」15 分明确看「是否支持多窗口、
  手柄/手势操作是否自然」，且「多窗口是基本要求」。原 7 图中多窗口已有 detail-4 专图
  （W1 主库窗 + W2 放映窗）充分体现；但眼手/手柄输入此前只有文字卡（detail-3 键盘卡、
  detail-6 三通道卡）和播放器帧底部键位提示，缩略图尺度下没有视觉信号。增强卡是与全稿
  一致的**原创矢量说明卡**，不是伪造的头显截图，也不暗示应用接入了眼动/手部追踪 SDK
  （特性标签仍只勾「手柄」，诚实口径见 §1.6；眼动+捏合走 PICO Spatial 系统标准 hover/click 链）。
- 评审读图结论（2026-12-05 用 Read 逐张复测 9 张成品 + 增强后 detail-6）：多窗口由
  detail-4（W1+W2 双窗）、detail-1（W1 媒体库 + W2 左右对照 SBS）、detail-5（设置 +
  高对比调整两个 Subwindow）体现；眼手/手柄交互由增强后的 detail-6 三图示卡、detail-3
  「键盘全等价」卡与各播放器帧底部键位提示、§1.21 第 4 步操作路径共同体现；SBS 分眼效果
  由 detail-1 青/琥珀棋盘真实 SBS 帧与 detail-2 眼序卡体现。
- 编号映射以生成器 `tools/make_store_assets.py` 的 `DETAIL_SPECS` 顺序为准
  （`detail-{i}.jpg` ↔ 徽章 `{i:02d}`），7 张均已逐张 Read 看图确认：
  界面部分全部来自 `store/screens/real-*.png` 的 Roborazzi/JVM 真实 Compose 帧
  （合成脚本只画版式/标题/原创矢量图标，不画 mock UI）；浅底品牌版式、无近黑大面积底、
  无旧 IP 文字（仅 MiDaS/EfficientNet/LiteRT/PICO/GitHub/MIT 等组件归属名）、
  无半截文字/重叠/黑边、无真实房间或他人隐私画面；内置样片为公共领域「Dead mesquite/荒漠枯树」
  照片与原创几何标记视频。
- 每张右下角均有「真实 Compose 界面 JVM 渲染 · 非 mock」胶囊，主动标明渲染来源。

### 1.19 详情页视频（选填，最多 3 组）

**本次不填**。仓库没有成品演示视频（只有 4 秒测试标记片 `app/src/main/res/raw/sample_*.{mp4,webm}`，
不适合作为宣传视频）。如后续录制：mp4 ≤500MB、1080p/1440p，每个视频配 2560×1440、≤5MB 封面。

### 1.20 联系邮箱（无红星但提示务必填写，≤50 字符邮箱格式）

**留空，由用户本人填写** `{{联系邮箱}}`（接收审核反馈与平台重要通知）。

可选便利项：仓库 `PRIVACY.md:5` 已公开 GitHub 转发 noreply 地址
`145515129+Boulea7@users.noreply.github.com`（非真实个人邮箱，已随公开仓库发布，
也是隐私政策中的联系渠道）；用户可直接用它填本字段，或填写常用邮箱。最终由用户决定。

### 1.21 审核备注（选填，≤1000 字符，写给审核员）

粘贴下面围栏内全部文本（交叉评审修订版实测 **940/1000** 字符；修订点：体验路径改为首步
直接点内置样片、零导入即可在 3 分钟内走完核心功能；删除原稿「可用仓库内原创 L/R 眼序标记片
核对眼序」这一审核员在头显内无法在 3 分钟完成的死路——`store/eye-mark-*.png` 不打进 APK、
不在应用内，仅存于 GitHub 仓库供作者真机验收，现移到诚实边界段说明；保留「无需电脑伴侣/
网络/测试账号」三要素与图内夹具读数声明）：

```text
审核员您好。OpenStereo 是面向 PICO Space Pro 的原生 Android Spatial 应用（Kotlin + PICO Spatial SDK 6.3.4，包名 io.github.boulea7.openstereo），平台按所填 commit 云端构建并统一签名；应用在头显内独立运行，无需电脑伴侣、无需网络、无测试账号，无需准备文件。
约 3 分钟体验路径（直接用内置样片，零导入）：1）首启进入 W1 媒体库，点内置样片「荒漠枯树」（公共领域照片）：QUICK 快速估深即时生成 SBS 并进入 W2 放映窗，戴头显即见分眼立体；「左右对照」可平面查看完整 SBS，「交换双眼」可观察眼序互换。也可用「打开文件」或其他应用「打开方式」导入本机照片/视频。2）点顶栏「调整」打开面板：拖动立体强度滑块（默认 45%；0 档与原图逐像素一致）、切换舒适 30%/标准 45%/强 80% 预设、点「对比原图」临时归零。3）打开内置「光影习作」（原创无音轨）或「声画同步」（含声音标记）4 秒短片：播放/暂停、拖进度条落点跳转（松手才跳转）、静音，原声随 MediaPlayer 时钟播放，音频焦点被抢占时有提示并降级。4）全部控件支持三种等价操作：眼动注视悬停高亮后捏合（走系统标准注视/点击链）、手柄射线+扳机、物理键盘（Space/Enter 播放、←/→ ±5 秒、M 静音、Esc 关面板）。5）设置子窗可切换高对比面板、减少动效、中英双语，并查看隐私政策与许可台账；W1/W2 双窗与调整/设置子窗可同时排布。
诚实边界：深度计算与 DIBR 全在端侧，默认 QUICK 零模型即可完整体验；MiDaS 仅可选，构建期固定 SHA-256 校验，运行期缺失/失败自动回退 QUICK。199 个 JVM 测试、Roborazzi 真实 Compose 帧与静态门禁可在仓库复核；仓库 store/ 附原创 L/R 眼序标记 PNG 供作者真机验收（docs/SOAK_CHECKLIST.md）；真机双眼融合、MiDaS 时延与 30 分钟浸泡尚未验收，详情图中 108ms、24fps 等读数是截图测试夹具的确定性数值，不是头显实测性能。
```

- 本块在 `vibelab.yaml` `review_notes`（785 字符，7 步 JVM 复核引导）基础上改写，
  增加了「无需电脑伴侣/网络/测试账号」三要素与夹具读数声明；2026-12-05 交叉评审再把主路径
  改为「首步直接点内置样片、零导入」，并修正 L/R 眼序标记片的指引（该 PNG 不在 APK 内，
  审核员 3 分钟路径不应依赖仓库文件）。

### 1.22 提交须知复选框

提交审核前必须勾选「我确认该作品符合 Vibe Lab 内容规范，并拥有所提交内容的合法使用权」
及《创作者平台用户协议》《创作者平台隐私政策》同意项——**必须由用户本人阅读后勾选**，
Agent 不代勾、不点「提交审核」。
（站点自身笔误：表单里两个协议链接互换，以文档标题为准即可，见 CONSOLE_MAP §1.3。）

---

## 2. 素材清单（规格 + 实测 + 核验结论）

上传暂存目录（本任务生成，10 个文件；除 detail-6 为 2026-12-05 评审增强版外，
其余 9 个均与仓库 `store/` 成品字节一致）：

```text
/Users/ln/Developer/Personal/_assets/vibelab/openstereo-xr/
```

| 角色 | 暂存文件 | 仓库源文件（已在提交 SHA 内） | 尺寸 | 格式/体积 | 平台限制 | 结论 |
| --- | --- | --- | --- | --- | --- | --- |
| 作品图标 | `openstereo-icon-1024x1024.jpg` | `store/icon-1024.jpg` | 1024×1024 | JPEG 122,769 B / 0.12 MiB | 1:1 1024×1024，≤4MB | 合规，直接传 |
| 横版海报 | `openstereo-poster-2560x1440.jpg` | `store/poster-2560x1440.jpg` | 2560×1440 | JPEG 321,861 B / 0.31 MiB | 16:9 2560×1440，≤5MB | 合规，直接传 |
| 详情图 1 | `openstereo-detail-1-2560x1440.jpg` | `store/detail-1.jpg` | 2560×1440 | JPEG 377,763 B / 0.36 MiB | 16:9 2560×1440，≤5MB | 合规 |
| 详情图 2 | `openstereo-detail-2-2560x1440.jpg` | `store/detail-2.jpg` | 2560×1440 | JPEG 297,074 B / 0.28 MiB | 同上 | 合规 |
| 详情图 3 | `openstereo-detail-3-2560x1440.jpg` | `store/detail-3.jpg` | 2560×1440 | JPEG 370,189 B / 0.35 MiB | 同上 | 合规 |
| 详情图 4 | `openstereo-detail-4-2560x1440.jpg` | `store/detail-4.jpg` | 2560×1440 | JPEG 342,121 B / 0.33 MiB | 同上 | 合规 |
| 详情图 5 | `openstereo-detail-5-2560x1440.jpg` | `store/detail-5.jpg` | 2560×1440 | JPEG 310,921 B / 0.30 MiB | 同上 | 合规 |
| 详情图 6 | `openstereo-detail-6-2560x1440.jpg`（评审增强卡） | `store/detail-6.jpg`（原版备份于 `/tmp/openstereo-review/backup/`） | 2560×1440 | JPEG 351,334 B / 0.34 MiB | 同上 | 合规；增强说明见 §1.18 |
| 详情图 7 | `openstereo-detail-7-2560x1440.jpg` | `store/detail-7.jpg` | 2560×1440 | JPEG 339,162 B / 0.32 MiB | 同上 | 合规 |
| 方海报（备用，Vibe Lab 表单无入口） | `openstereo-square-poster-1024.jpg` | `store/square-poster-1024.jpg` | 1024×1024 | JPEG 101,296 B / 0.10 MiB | Space Program 规则 PDF 提到 1:1 方海报 | 留作赛事/路演备用 |

- 尺寸/体积用 `/tmp/lamp-assets-venv/bin/python -I`（Pillow 13）复测，独立脚本留底
  `/tmp/openstereo-review/verify.py`：10 个文件尺寸全部符合（图标/方海报 1024×1024，
  海报/详情图 2560×1440），字节数与本表逐一相符；9 个暂存副本与仓库源文件 SHA-256
  完全一致，detail-6 为评审重绘说明卡后的增强版（SHA 前 12 位 `bec440223f93`）。
- 除 detail-6 的说明卡重绘外，所有成品本就合规，**未触发缩放/补边/转码**；
  `_assets/vibelab/openstereo-xr/` 为上传暂存（字节副本 + 带角色前缀的文件名）。
- 读图核验（本任务用 Read 逐张查看图标、海报、detail-1..7 共 9 张）：
  无 Kiroshi/ctOS/三体/夜之城/霍格沃茨等第三方 IP 名或形象；无近黑大面积底色
  （统一冷白/浅米品牌渐变 + 深青标题）；无半截文字、无重叠、无黑边；
  无真实房间、真实人物或他人隐私画面；图中 PICO/MiDaS/LiteRT 等仅为兼容性与组件归属署名。
- 素材授权台账：原创图标/版式/矢量符号/眼序标记 MIT（`ASSET_CREDITS.md`）；
  界面帧为本项目 MIT 代码的渲染截图；内置照片为公共领域（Dead mesquite）；
  模型与依赖许可见 `THIRD_PARTY_NOTICES.md`。参赛条款要求第三方素材列明来源，仓库台账已满足。

---

## 3. 建议的填表/上传顺序（执行 Agent 或用户）

1. 用已登录 PICO SSO 的 Ego 实例打开 `https://developer-cn.picoxr.com/vibelab/myapp/create`
   （CONSOLE_MAP 记录用户默认 Ego 实例 TaskSpace id=2 已登录；多 Agent 并行时按全局规则用
   `--ego-server-name=qa-openstereo` 隔离）。
2. 先填 §1.1–1.3（URL → 可见性选公开 → 40 位 Commit），等表单校验通过。
3. 填基本信息：技术栈 Android Spatial、内容类型 应用、特性标签仅勾手柄、版本名称 `0.1.0`、
   粘贴 §1.8 版本说明、AI IDE 选 Claude Code、AI 模型按 §1.10、队友留空。
4. 填作品信息：作品名称 §1.12、一句话 §1.13、作品简介 §1.14（首行前缀勿删）、内容标签 §1.15。
5. 上传素材：图标单文件 input 选 `openstereo-icon-1024x1024.jpg`；海报选
   `openstereo-poster-2560x1440.jpg`；详情截图 multiple 一次选 7 张
   `openstereo-detail-1..7-2560x1440.jpg`（`input[type=file]` 可用 `setInputFiles`）。
   上传后逐张确认预览无裁切、顺序正确。
6. 其他信息：联系邮箱填用户提供的邮箱（§1.20）；审核备注粘贴 §1.21；视频留空。
7. 勾选协议复选框；**先点「保存草稿」或停在提交前，把整表回读/截图交用户确认**；
   「提交审核」由用户本人或经用户明确授权后执行（本任务不代提交）。
8. 提交后在「我的作品」记录作品 ID 与状态；若自动化打包失败，在「拒绝原因」看构建日志，
   优先核对第 5 节 R1。

---

## 4. 待用户本人补充 / 确认的项

1. **Vibe Lab 联系邮箱**（§1.20）：用户本人填写（或确认使用 PRIVACY.md 的 GitHub noreply 地址）。
2. **协议勾选与最终提交**：两处平台协议/内容规范复选框须本人确认；「提交审核」按钮需用户授权。
3. **Space Program 报名状态与官网联动**（CONSOLE_MAP §2）：Space Program 站无登录态，
   无法查是否已用报名手机号报名；需用户提供报名手机号并在
   `https://spaceprogram-cn.picoxr.com/` 完成/确认报名（组长真实姓名、手机号、微信、邮箱、
   团队人数 1–4、团队名、意向赛道选「Spatial 空间应用创作（Android Kotlin Compose + Spatial SDK）」）。
   作品提交表（`POST /api/submit`）只需手机号 + 作品名 + GitHub 链接 + 「是否均已提交 Vibe Lab=是」，
   截止 **2026-12-19 09:00**；作品名与 GitHub 链接必须与本包一致。
4. **包名最终确认**：`io.github.boulea7.openstereo` 首次提交后不可改，请用户确认这是正式包名
   （当前非模板默认、与 GitHub 账号一致、无冲突迹象）。
5. **提交当天 SHA 复核**：若期间仓库有新提交（尤其 R1 修复），用当天 HEAD SHA 替换 §1.3。
6. **队友署名**（可选）：是否有队友要填（最多 3 人）。
7. **是否先做真机验收 / 是否先修 R1 再提交**：见第 5 节；不阻塞填表，但影响首次云打包成功率与审核信心。
8. **AI 模型字段**：提交时在下拉列表核对 Claude Haiku 系列实际条目，或确认用自定义 `Claude Haiku/Opus`。

---

## 5. 风险项（按严重度排序）

### R1（高，可能导致云端自动化打包失败）：构建期 Python 脚本 + HuggingFace 下载模型

- 事实链：
  - `app/build.gradle.kts:103-109` 注册 `prepareDepthModel`（`Exec`），`commandLine("python3", "tools/prepare_model.py")`，
    并让 `preBuild` `dependsOn` 它——即 `./gradlew assembleRelease`（云打包入口）必然先跑该任务。
  - `tools/prepare_model.py` 在模型缺失时从
    `https://huggingface.co/litert-community/MiDaS-small/resolve/60029dd423757afaed8f7a38fb4042b105ca1f6e/midas_small_256_fp16.tflite`
    下载 33,507,904 字节并校验 SHA-256 `bec9bce7…890ca`；失败会抛异常使 Gradle 任务失败。
  - 权重 `*.tflite` 被 `.gitignore` 忽略，`git ls-files` 确认仓库内**没有** tflite；
    云端是全新克隆，`app/build/generated/depth-assets/` 不存在 → 云端必须现场下载。
  - 官方 Android Spatial 要求（`/tmp/claude-takeover/vibelab/_requirements_doc.txt:59-60,76`）：
    依赖只能来自公开 Maven、「构建过程不能调用 Node 等其他工具」、云端用 JDK 17；
    **未说明云镜像含 python3，也未保证能访问 huggingface.co**（PICO 构建基础设施在国内，HF 可达性不确定）。
  - 反证与现状：GitHub Actions CI（`.github/workflows/ci.yml:40-44`）跑同一钩子且通过
    （GH runner 有 python3 且能访问 HF）；本机模型已 staged 且哈希匹配
    （`app/build/generated/depth-assets/midas_small_256_fp16.tflite`，SHA 一致），本地构建为 no-op。
- 影响：若云端缺 python3 或 HF 不可达，`assembleRelease` 失败 → Android Spatial 自动化打包校验拒绝
  （作品列表可见构建日志），需改仓库后用新 commit 重新提交；不会产生错误 APK。
  注意运行期「模型缺失自动回退 QUICK」只在 APK 已建成后生效，救不了构建期失败。
- 建议修复（属仓库改动，本提交包任务按约束未改仓库；建议由仓库单一写入者在提交前处理）：
  1. **最稳**：把已校验的模型提交进仓库（如 `app/src/main/assets/midas_small_256_fp16.tflite`，
     33.5 MB < GitHub 单文件 100MB 限制；MiDaS 权重为 MIT 可再分发），并让 Gradle 直接用该资产、
     移除/跳过下载型 Exec 任务（或脚本检测到内置资产即 no-op）。当前 APK 63.2 MiB 已含该模型
     （`noCompress += "tflite"`），远低于文档未明示但 GitHub/平台的 100MB 量级上限。
     这会改变 README「权重不入库」的既定策略，需作者确认（许可允许）。
  2. 或给 `prepare_model.py` 增加国内镜像回退（如 `https://hf-mirror.com/...`，可用环境变量切换），
     并在提交说明中确认云镜像有 python3；仍保留对「构建调用其他工具」条款的解释风险。
  3. 提交前做一次「干净克隆 + JDK 17」模拟：克隆到临时目录、删除任何 staged 模型、
     `JAVA_HOME=<JDK17> ./gradlew assembleRelease`，观察 `prepareDepthModel` 与下载是否成功
     （本机网络不能完全代表 PICO 云环境，但可排除脚本/校验本身问题）。
- 即使不修复，也可先提交：若云端打包失败，平台会给日志，按日志修 R1 后「重新提交」即可
  （Vibe Lab 支持拒绝后重新提交；Space Program 截止前可反复更新）。

### R2（中）：真机验收尚未执行

- README 与 `vibelab.yaml` 诚实声明：Agent 未执行 adb/头显验收（任务约束不运行 adb）；
  眼动+捏合实际命中率、双眼融合与眼序、MiDaS 在 SM8850P 上的 P50/P95 时延与帧率、
  30 分钟 soak 的 PSS/句柄/温控均未回填，协议在 `docs/SOAK_CHECKLIST.md`。
- 缓解：主路径有手柄射线+扳机与物理键盘完整等价通道；QUICK 档零模型即可完整体验立体；
  199 个 JVM 测试 + Roborazzi 真实帧 + 静态门禁覆盖逻辑与 UI 树；审核备注已主动披露。
- 建议：用户在提交前后按 SOAK_CHECKLIST 在 Space Pro 上走一遍；若发现问题，修复后推新 commit、
  版本名升到 `0.1.1` 再走「更新版本」。

### R3（低-中）：详情图内的性能读数是夹具值

- `detail-2.jpg` 调整面板内有「单次推理 108 ms / GPU delegate」，海报与 detail-3/4 播放器
  字幕行有「转换 24 fps」；这些是 Roborazzi 截图测试的确定性 fixture 字符串，不是头显实测
  （README 英文摘要明确声明）。图片自带「JVM 渲染·非 mock」胶囊，§1.21 审核备注也已声明。
- 若希望彻底避免审核员把读数当性能承诺，可让仓库维护者改 `tools/make_store_assets.py`
  与截图 fixture，把读数改为中性（如隐藏 ms/fps 或标注「示例」）后重新合成 7 张详情图、
  推新 commit 并更新本包素材；非必须。

### R4（低）：本地 Release APK 体积 63.2 MiB 触发检查器 WARN

- `tools/vibelab_check.py` 报告 APK 63.2 MiB > 50 MiB 警告线（硬上限 100 MiB）；
  构成主要是 33.5 MB 未压缩 tflite（`noCompress`）+ 3 个 arm64 `.so` + Compose。
- 该 APK 不入库、不上传（平台只拉源码云构建）；GitHub 仓库最大跟踪文件 < 0.7 MB，
  不受 GitHub 100MB 单文件限制；官方文档未给 APK 总大小上限。WARN 不阻断。

### R5（流程，不可逆）：包名首次提交后锁定

- `io.github.boulea7.openstereo` 一旦首次提交即不能改（CONSOLE_MAP §1.4：改包名就是另一个应用）。
  提交前请用户确认；本包所有文案、素材、PRIVACY 均已使用该包名。

### R6（流程）：Commit 与版本更新规则、时间窗

- 表单锁定所填 commit；当前 SHA 已在 `origin/main`。若提交当天 main 有新提交，必须用新 SHA。
- 版本更新要求仓库地址或 commit 至少一项变化且版本名称与前序不同；首次提交版本名 `0.1.0`。
- Space Program 与 Vibe Lab 的关联靠同一 GitHub 链接 + 作品名 + 简介首行前缀（均已就绪）；
  Space Program 提交截止 2026-12-19 09:00，建议预留云打包失败重试时间。

### R7（口径）：特性标签与 AI 模型字段的真实性

- 特性标签保守只勾「手柄」是仓库既定诚实口径；若用户真机验证眼动/手势后想加勾，属用户决定。
- AI 模型下拉列表为登录后动态数据，本包给的自定义值 `Claude Haiku/Opus`（17 字符）与
  下拉选择建议需用户在页面核对；AI IDE 选 `Claude Code` 与仓库 manifest 一致。

### R8（站点）：表单与文档的已知小不一致

- 内容标签数量页面文案为最多 5 个（本包按 5 个准备），官方发布指南写 10 个，以页面为准。
- 作品图标文档旧文写「选填/jpg」，页面为必填且支持 png（本包用合规 jpg，无影响）。
- 协议链接互换为站点笔误；不影响勾选。

---

## 6. 字数/规格自检汇总（Python `len()`，2026-12-05）

| 字段 | 实测长度 | 上限 | 结果 |
| --- | --- | --- | --- |
| GitHub URL | 40 | 格式校验 | OK |
| Commit ID | 40（纯十六进制） | 40 | OK |
| 版本名称 `0.1.0` | 5 | 50 | OK |
| 作品名称 | 18 | 50 | OK |
| 一句话简介（评审修订版） | 53 | 80 | OK |
| 作品简介（含首行前缀、含换行） | 938 | 1000 | OK |
| 版本说明（含换行） | 980 | 1000 | OK（余量 20） |
| 审核备注（含换行，评审修订版） | 940 | 1000 | OK（余量 60） |
| AI IDE `Claude Code` | 11 | 下拉选项 | OK |
| AI 模型自定义 `Claude Haiku/Opus` | 17 | 20 | OK |
| 内容标签 ×5 | 4 / 5 / 5 / 4 / 4 | 每个 10、最多 5 | OK |
| 图标 | 1024×1024 JPG 0.12 MiB | 1024²、≤4MB | OK |
| 海报 | 2560×1440 JPG 0.31 MiB | 2560×1440、≤5MB | OK |
| 详情图 ×7 | 2560×1440 JPG 0.28–0.36 MiB | 2560×1440、≤5MB、1–7 张 | OK |

复算命令（修订前母本）：`/tmp/lamp-assets-venv/bin/python -I /tmp/openstereo-vibelab/count_fields.py`
（输出 `ALL WITHIN LIMITS: True`）；素材规格用同一解释器 + Pillow 实测。
**交叉评审修订后**用独立脚本直接从本 md 的围栏块抽取复算：
`/tmp/lamp-assets-venv/bin/python -I /tmp/openstereo-review/verify.py`
（字段长度以本表修订值为准；该脚本同时复测全部素材尺寸、字节数与 SHA 一致性）。
修订后所有字段仍全部在限内，最长字段为版本说明 980/1000。

---

## 7. Space Program 2026 官网联动（Vibe Lab 之外的另一个表单）

- 站点：`https://spaceprogram-cn.picoxr.com/`；作品提交 `GET/POST /api/submit`，
  2026-12-05 实测 `open:true`，截止 `2026-12-19T01:00:00Z`（北京 09:00）。
- 作品提交表字段：报名手机号（须与报名表匹配）、关联报名团队（多记录时）、
  作品名称（≤80，填 `OpenStereo 开源2D转立体`，与 Vibe Lab 完全一致）、
  对应 GitHub 链接（`https://github.com/Boulea7/openstereo-xr`）、
  「是否均已提交 Vibe Lab」选 **是**。
- 关联标识：Vibe Lab 作品简介首行 `【PICO Space Program 参赛作品】` 已在 §1.14 就位。
- 报名（如尚未完成）需用户本人信息：组长真实姓名、团队人数（1–4）、开发者/团队名称、
  联系电话（11 位）、微信、联系邮箱、创意简介（≤100 字，可用 §1.13 slogan 扩展）、
  意向赛道选 **Spatial 空间应用创作（Android Kotlin Compose + Spatial SDK）**；
  并本人勾选参赛条款与隐私政策。本包不代填、不代提交。

---

## 8. 交叉评审修订记录（2026-12-05，PICO 审核员 / 比赛评委视角）

评审方法：用 Python `len()` 从本 md 围栏块独立抽取复算全部字段；Pillow 13 复测
`_assets/vibelab/openstereo-xr/` 10 个素材的尺寸/体积，并与 openstereo-xr 仓库 `store/`
逐文件 SHA-256 比对；Read 逐张查看图标、海报、detail-1..7（含增强后 detail-6）；
对照 `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md` 表单实测地图、官方发布指南与
Space Program 规则（评分五维：创新 25 / 界面视觉 15 / 交互体验 15 / 功能设计 25 /
完成度 10 / 路演表现 10；其中明确「多窗口是基本要求」、看「手柄/手势操作是否自然」）；
回仓库核对内置样片名称与规格、默认深度模式（`DepthMode.QUICK`）、Manifest
SAF/VIEW/SEND intent、眼序标记 PNG 是否进 APK（结论：`store/eye-mark-*.png` 不打包）。

| 检查项 | 评审结论 | 本次处理 |
| --- | --- | --- |
| 字数上限 | 修订前 slogan 46/80、简介 902/1000、版本说明 980/1000、审核备注 907/1000；标签 4/5/5/4/4 均 ≤10 且共 5 个 | 原本全部合规；修订后 slogan 53、简介 938、版本说明 980、审核备注 940，仍全部在限 |
| 简介首行前缀 | §1.14 首行即 `【PICO Space Program 参赛作品】`，符合 CONSOLE_MAP §2.3 记录的官方关联要求 | 保留；修订只动第 4 段，前缀行未碰 |
| 一句话简介 | 原句准确但偏功能清单、结果钩子弱 | 改为结果前置的 53 字修订版（§1.13），并保留 yaml 母本 46 字回退说明 |
| 标签合规 | 5 标签均 ≤10 字、数量 ≤5；`影音娱乐` 是下拉字典中文项，其余 4 个为页面允许的自定义标签（CONSOLE_MAP §1.3） | 维持；特性标签仅勾「手柄」的诚实口径不变 |
| 素材尺寸/体积真实性 | 10 文件 Python 复测值与 md 表格字节数逐一相符；1024×1024 / 2560×1440；单张 ≤0.37 MiB（限制 4/5MB）；9 个与仓库 SHA 一致 | 全部真实合规，未做缩放/补边/转码 |
| 截图体现多窗口 | detail-4 专图（W1 主库窗 + W2 放映窗）、detail-1（W1 + W2 左右对照 SBS）、detail-5（设置 + 高对比调整两个 Subwindow） | 通过，无需改图 |
| 截图体现眼手/手柄交互 | 原 7 图只有文字卡与帧底键位提示，缩略图尺度无视觉信号，弱于评分「交互体验」关注点 | 重绘 detail-6「三通道输入等价」卡为眼动捏合/手柄射线/物理键盘三图示；暂存文件已更新（新 SHA `bec440223f93`、351,334 B），§1.18/§2/§6 同步 |
| 审核备注 3 分钟可达性 | 原路径先讲文件导入，且把「仓库内原创 L/R 眼序标记片」列为体验步骤；该 PNG 不打进 APK，审核员在头显内无法 3 分钟取得 | 重写为内置样片优先的 5 步路径（940 字）；L/R 标记改入诚实边界，注明供作者按 SOAK_CHECKLIST 真机验收 |
| 文案事实核对 | 样片名/规格、默认 QUICK、三档深度与回退、键盘键位、零权限/无 INTERNET、夹具读数声明均与仓库代码/文档一致 | 无需改事实 |

本次评审**未消除**的既有风险（属仓库/作者侧动作，不在「改本 md + 暂存素材」范围内）：
R1 云构建期 `prepareDepthModel` 调 python3 并从 HuggingFace 下载 33.5 MB 模型，PICO
云镜像 python3/HF 可达性未证实，可能导致首次云打包失败（建议按 §5 R1 最稳方案把模型
提交进仓库或加镜像回退；也可先提交、按拒绝日志修后重提）；R2 真机眼融合/命中率/时延/
30 分钟浸泡未验收；R3 详情图 108ms、24fps 为 JVM 夹具值（已在简介、审核备注、图片胶囊
三处声明）。另：本次 detail-6 增强只改上传暂存副本，未回写 openstereo-xr 仓库
`store/detail-6.jpg` 与 `tools/make_store_assets.py`；若作者认可增强卡，建议把图示卡
并入生成器后重新生成并推新 commit，使仓库物料与上传件一致。

---

## 附：本稿引用的来源文件

- 应用仓库（只读，未修改）：
  - `/Users/ln/Developer/Personal/openstereo-xr/README.md`（能力边界、三通道操作表、验证状态）
  - `/Users/ln/Developer/Personal/openstereo-xr/vibelab.yaml`（字段母本：name/slogan/description/notes/review_notes/tags/features/ai_*）
  - `/Users/ln/Developer/Personal/openstereo-xr/app/build.gradle.kts`（applicationId、version、SDK、JVM 目标、模型构建钩子）
  - `/Users/ln/Developer/Personal/openstereo-xr/tools/prepare_model.py`（模型 URL/SHA/下载逻辑）
  - `/Users/ln/Developer/Personal/openstereo-xr/tools/make_store_assets.py`（detail 编号↔徽章↔真实帧映射、文案）
  - `/Users/ln/Developer/Personal/openstereo-xr/tools/vibelab_check.py` 与 `tools/vibelab_rules.json`（规格/枚举/检查结果）
  - `/Users/ln/Developer/Personal/openstereo-xr/store/README.md`、`store/icon-1024.jpg`、`store/poster-2560x1440.jpg`、`store/detail-1..7.jpg`、`store/screens/real-*.png`
  - `/Users/ln/Developer/Personal/openstereo-xr/PRIVACY.md`（发行主体与联系渠道）
  - `/Users/ln/Developer/Personal/openstereo-xr/.github/workflows/ci.yml`（CI 构建钩子佐证）
- 平台实测留底：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`、
  `/tmp/claude-takeover/vibelab/_requirements_doc.txt`（Android Spatial 云打包要求）、
  `/tmp/claude-takeover/vibelab/_vl_js/starling_zh.json`（表单中文案键与标签/字数限制）。
- 同组合集既有申报稿口径参考：
  `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/{cloudbreath,focusspace,lamp-letters,wordspace,spatialfiles,gaze-repel,meme-museum,tracespace,tracing-table}-xr.md`。
- 本包产物：
  - 本文件：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/vibelab/openstereo-xr.md`
  - 上传素材暂存：`/Users/ln/Developer/Personal/_assets/vibelab/openstereo-xr/`（10 个文件；detail-6 为评审增强版）
  - 字数脚本与输出：`/tmp/openstereo-vibelab/count_fields.py`、`/tmp/openstereo-vibelab/counts.txt`
  - 交叉评审留底：`/tmp/openstereo-review/verify.py`（独立抽块复算 + 素材复测）、
    `draft_counts.py` / `draft_review2.py`（修订文案计数）、`enhance_detail6.py`（detail-6 增强卡生成）、
    `backup/openstereo-detail-6-original.jpg`（增强前原版，SHA `2b71dafd6a69…`）、
    `detail6-card-crop.png`（增强卡局部核验图）。
