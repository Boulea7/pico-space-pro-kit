# HoloVoice XR — Vibe Lab 新建作品提交包（网页表单逐字段稿）

> 生成日期：2026-12-05。用途：在 <https://developer-cn.picoxr.com/vibelab/myapp/create> 「发布新作品」表单逐字段粘贴/上传，并与 PICO Space Program 2026 官网作品确认联动。
> 表单事实（字段、限制、选项、校验文案）来自当日匿名只读实测地图 `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05，未点击任何提交/保存/上传，未输入内容）。
> 产品事实全部来自应用仓库 `/Users/ln/Developer/Personal/holovoice-xr`（GitHub <https://github.com/Boulea7/holovoice-xr>，`gh repo view` 实测 `visibility: PUBLIC`、默认分支 `main`）。本包制作过程中**未修改应用仓库任何文件**，只在 `/Users/ln/Developer/Personal/_assets/vibelab/holovoice-xr/` 生成合规素材副本，并在本仓库写本稿。
> 本包不含任何个人信息；**联系邮箱、Space Program 报名手机号、两处协议勾选、最终提交动作必须由用户本人完成**。

---

## 0. 提交锁定信息（先核对再填表）

| 项 | 值 | 核对证据（2026-12-05 本机实测） |
| --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/holovoice-xr` | `git remote get-url origin` = `https://github.com/Boulea7/holovoice-xr.git`；`gh repo view Boulea7/holovoice-xr` 返回 `isPrivate:false`、`defaultBranchRef.name:main`、`pushedAt:2026-12-04T18:12:02Z` |
| 仓库可见性 | **公开**（表单选「公开」，无需 Deploy Key） | `android/vibelab.yaml` `build.repo_visibility: public`；`gh` 实测 PUBLIC |
| 包名 applicationId | `dev.holovoice.xr` | `android/app/build.gradle.kts:13` `applicationId = "dev.holovoice.xr"`（debug 后缀 `.debug`）；非模板默认值；**首次提交后不可改** |
| 版本名称（展示用） | `V0.2.0` | `android/vibelab.yaml` `version.name: V0.2.0`；GitHub Release `v0.2.0` 与 README 均为 v0.2.0；`app/build.gradle.kts` 内 `versionName="0.1.0"`/`versionCode=1` 是 Gradle 旧值，**versionCode 由平台覆写**，表单版本名称只填展示串 `V0.2.0`（6/50 字符） |
| 技术栈 | Android Spatial（单选预设项） | `android/vibelab.yaml` `build.tech_stack: android_spatial`；Kotlin + PICO Spatial Compose BOM 6.3.4；Gradle 8.13 wrapper（`android/gradle/wrapper/gradle-wrapper.properties`）、AGP 8.13.2（`android/gradle/libs.versions.toml`）；compileSdk/targetSdk 35、minSdk 32、仅 arm64-v8a |
| 内容类型 | 应用（单选） | `android/vibelab.yaml` `app.category: application`（非游戏） |
| 撰写时本机 HEAD | `583c0a21ba008f3a17c04c12fab0ae3e9cacdd84` | `git rev-parse HEAD`；分支 `feat/headset-caption-controls`；提交时间 2026-12-04 13:31:05 +0800；工作区干净 |
| **Commit ID 时效与推送状态（重要）** | 见下方「SHA 选择」 | 该 HEAD 比 `origin/feat/headset-caption-controls`（`4b3400c1f9f05d9ec51714b1c4216bfbba0c5abb`）**领先 1 个提交且尚未 push**；`origin/main` = `d0f5fece4ca41abafedc4682724575c990349aac` = tag `v0.2.0`。平台只能拉到 GitHub 上存在的 commit |

**SHA 选择（提交当天二选一，均须先过 §5 的 P0 仓库闸门）：**

| 候选 SHA（40 位） | 位置 | 内容 | 推送状态 |
| --- | --- | --- | --- |
| `d0f5fece4ca41abafedc4682724575c990349aac` | `origin/main` / tag `v0.2.0` | v0.2.0 正式发布点，与 Release 素材（横幅、showcase 视频、APK）对应 | 已在 GitHub，可直接锁定 |
| `4b3400c1f9f05d9ec51714b1c4216bfbba0c5abb` | `origin/feat/headset-caption-controls` / PR #1 head | 含字幕导出、伴侣重连、对比度修复等 8 个后续提交，缺最后 1 个 | 已在 GitHub |
| `583c0a21ba008f3a17c04c12fab0ae3e9cacdd84` | 本机 `feat/headset-caption-controls` HEAD | 最新「替换 socket 活动期间保持手机连接」修复 | **未推送**，提交当天须先 `git push`（或合并到 main 后推送）再取新 SHA |

> 提交当天动作：确定提交分支 → 推送/合并 → 在该 commit 上执行 `git rev-parse HEAD` 取最新 40 位 SHA → 填入表单。赛事以截止（2026-12-19 09:00 北京时间）前最后一次有效提交为准。

### 提交闸门（P0，未解决前不要点「提交审核」）

本包的**文案与素材已全部就绪**，但核对仓库现状发现 3 个会直接导致 Vibe Lab 云端打包失败或人工审核判「功能不可用」的阻断项，均属仓库改动，按本任务要求未在本包中修改：

1. **工程根目录与平台要求不一致**：官方要求「一个仓库只放一个应用，**工程根目录就是仓库根目录**」（`/tmp/claude-takeover/vibelab/_requirements_doc.txt` 第 47 行），云端在工程根执行 `./gradlew assembleRelease`。本仓是多组件 monorepo，Android Gradle 工程在 `android/` 子目录（`android/gradlew`、`android/settings.gradle.kts`），仓库根没有 `gradlew`/`settings.gradle`；`android/vibelab.yaml` 也在 `android/` 内。网页表单只收仓库地址 + commit，不会替你指定子目录。需把 Android 工程提升为仓库根（或为 Vibe Lab 新建一个根即 Gradle 工程的专用仓库，只放 `android/` 内容与必要资源），或先走 PICO CLI 路线确认其对子目录/`vibelab.yaml` 的支持。
2. **sherpa-onnx AAR 未入库，云端编译必缺依赖**：`android/app/build.gradle.kts:94` 为 `implementation(files("libs/sherpa-onnx-static-link-onnxruntime-2.0.3.aar"))`；该 AAR（39,999,115 B ≈ 38.15 MiB）被 `android/app/libs/.gitignore` 的 `*.aar` 规则排除，`git ls-files android/app/libs/` 只有 `.gitignore`，HEAD 树中无此 AAR。CI（`.github/workflows/ci.yml` 第 80–93 行）是临时从 sherpa-onnx v2.0.3 GitHub Release 下载的；Vibe Lab 云构建不跑该下载步骤，编译会因找不到 `com.k2fsa.sherpa.onnx.*` 而失败。需在提交 commit 中让该依赖可被云端获得（提交 AAR 本体——单文件 <100 MB 符合 GitHub 限制；或在 Gradle 中加构建期固定 URL 拉取并与平台「依赖仅来自公开 Maven」要求核对）。注意仓库 CI 的 Zero-Leak 检查（ci.yml 第 213–215 行）会拒绝被跟踪的 `*.aar`，若选择提交 AAR，该 CI 检查需同步调整（不影响 Vibe Lab 云构建本身）。
3. **语音模型不入库、不随包、无应用内下载**：5 个 ONNX 模型（约 315 MiB）被根 `.gitignore` 的 `*.onnx` 排除，APK 不打包（`android/app/src/main/assets` 不存在），`models/OfflineModelRegistry.kt` 只查应用外部目录，模型目前只能靠 `scripts/push-offline-models.sh` 经 ADB 推送到头显。`pico-space-pro-kit-claude/docs/compliance/holovoice.md` 审计 #18 将其列为阻断项，`docs/iterate/HOLOVOICE_BACKLOG.md` T23（应用内模型下载/校验/许可）尚未落地。Vibe Lab 审核员没有 ADB/电脑环境，云包装出的 APK 首启没有识别模型，核心「实时字幕」不可用，极可能以功能不可用拒审。需在提交前落地「模型随 APK 打包」或「应用内首启从大陆可访问托管下载（含校验和与许可确认）」，并在干净安装真机验证开箱可字幕。

---

## 1. 逐字段填写表（按表单锚点顺序）

字数均用 `/tmp/lamp-assets-venv/bin/python -I /tmp/holovoice_count_fields.py` 按 Unicode code point 实测（2026-12-05），全部通过并留有余量。表单选项文字以 `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md` §1.3 实测为准。

### 1.1 目标发布地区

| 字段 | 填写 | 规格 | 来源 |
| --- | --- | --- | --- |
| 目标发布地区 | 中国大陆地区（页面固定，不可选） | — | CONSOLE_MAP §1.3 |

### 1.2 作品基本信息

| 字段 | 填写内容 | 字数/规格校验 | 来源文件 |
| --- | --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/holovoice-xr` | 合法 `https://github.com/{用户}/{仓库}`；发布后仓库地址不能改 | `git remote get-url origin`；`android/vibelab.yaml` `build.repo_url`；README |
| 仓库可见性 | 公开 | 输入合法地址后出现；公开无需 Deploy Key | `gh repo view` PUBLIC；`vibelab.yaml` `repo_visibility: public` |
| GitHub Commit ID | 提交当天按 §0 SHA 选择填 40 位 SHA（本稿基准 HEAD `583c0a21…cdd84`，但该值未推送，**不可直接填**） | 完整 40 位十六进制，页面校验「请输入 40 位十六进制 Commit ID」 | `git rev-parse HEAD`；CONSOLE_MAP §1.3/§1.4 |
| 技术栈 | **Android Spatial**（单选预设项） | 选项：Android Spatial / Unity / UE / Godot / 其他 | `android/vibelab.yaml` `build.tech_stack: android_spatial` |
| 内容类型 | **应用**（单选） | 选项：应用 / 游戏 | `android/vibelab.yaml` `app.category: application` |
| 特性标签 | 勾选 **视线追踪、手势追踪、混合现实、手柄**（4 项，至少 1 项） | 多选；页面选项为 体感追踪/手势追踪/视线追踪/表情模拟/Avatar/混合现实/混合现实捕捉/手柄/不支持上述任何特性 | 代码证据见 §5 第 6 条；`vibelab.yaml` `build.features` 列 `hand_tracking/eye_tracking/mixed_reality/controller_support`（另有 `microphone` 不是页面选项） |
| 版本名称 | `V0.2.0` | 6/50 字符；示例 V1.0.0；仅展示串，versionCode 平台覆写 | `android/vibelab.yaml` `version.name`；GitHub Release v0.2.0 |
| 版本说明 | 见 §2.2 全文，原样粘贴 | **625/1000 字符 PASS** | 据 `android/vibelab.yaml` `version.notes` 与当前分支修复改写 |
| AI IDE | **Claude Code**（单选预设项） | 选项含 Claude Code / Codex CLI / Cursor / …；自定义 ≤20 字符 | 仓库推送分支 `claude/hv-xr-iterate`（PR #2）、本地 `claude/hv-xr-A…E` 多 Agent 分区分支；`docs/iterate/HOLOVOICE_BACKLOG.md` 的 A–E 分区协作记录。注意 `android/vibelab.yaml:53` 仍写 `ai_tool: Antigravity`（早期声明），口径需用户确认，见 §4 第 5 项 |
| 主要 AI 模型 | 自定义输入 **`Claude Haiku/Opus`**（17/20 字符）；若控件要求从数百项搜索列表选择，则搜 `Claude` 选与实际主力相符的条目 | 可搜索下拉 + 自定义 ≤20 字符 | 本机协作惯例：大规模扇出/常规修改用 Haiku，关键步骤与审查用 Sonnet/Opus（用户记忆与同批申报稿口径一致）；真实性由创作者负责 |
| 队友 | **留空**（选填，最多 3 位，每个 ≤20 字符，纯文本姓名不绑定账号） | — | 仓库无队友名单；若用户要列队友，本人提供姓名 |

### 1.3 素材物料

| 字段 | 填写内容 | 字数/规格校验 | 来源文件 / 暂存路径 |
| --- | --- | --- | --- |
| 作品名称 | `HoloVoice XR` | 12/50 字符 | `android/vibelab.yaml` `app.name`；README 标题；GitHub Release 名 |
| 一句话简介 | 见 §2.1，原样粘贴 | **70/80 字符 PASS** | 据 `vibelab.yaml` `app.slogan` 扩写为眼动+捏合操作口径 |
| 作品简介 | 见 §2.3 全文，原样粘贴；**首行必须是 `【PICO Space Program 参赛作品】`，勿删、勿在前面加空格或标题** | **681/1000 字符 PASS**（含前缀与换行）；富文本支持 Markdown 子集，本稿为纯段落+中文标点，直接粘贴安全 | 据 `vibelab.yaml` `app.description`、README、`docs/CONTEST_SUBMISSION_KIT.md` 与代码事实改写 |
| 内容标签 | 依次添加 5 个：**实用工具、办公效率、无障碍、实时字幕、双语翻译** | 数量 5/5（页面上限 5）；每个 3–4/10 字符 | 前两个是页面默认字典中文项（`content-tags` 接口字典含「办公效率/实用工具/…」）；后三个为自定义标签（每个 ≤10 字）。下拉里混入的 4 个 `vibelab_server_vibe_app_tag_*` 未翻译 key **不要选**（`vibelab.yaml` 旧值用的正是这两个 key） |
| 作品图标 | 上传 `holovoice-icon-1024.png` | 1024×1024 PNG，265,441 B（≤4 MB）PASS | 暂存 `/Users/ln/Developer/Personal/_assets/vibelab/holovoice-xr/holovoice-icon-1024.png`；源 `android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`（字节副本） |
| 宣传海报（横版，必填） | 上传 `holovoice-poster-2560x1440.png` | 2560×1440 PNG，3,244,921 B ≈ 3.09 MiB（≤5 MB）PASS | 同目录；源 `android/assets/banner-wide-2560x1440.png`（字节副本，v0.2.0 Release 同名横幅） |
| 详情页截图（必填，1–7 张） | 按文件名序号上传 5 张：`holovoice-detail-1-spatial-hud.png`、`holovoice-detail-2-start.png`、`holovoice-detail-3-speaker-card.png`、`holovoice-detail-4-phone-qr.png`、`holovoice-detail-5-phone-companion.png` | 均为 2560×1440 PNG；体积 396,672–1,767,031 B（均 ≤5 MB）PASS；数量 5 在 1–7 内 | 清单与源文件见 §3 |
| 详情页视频（选填） | 本包**不准备视频**，字段留空 | mp4 ≤500 MB、1080p/1440p，最多 3 组，每组配 2560×1440 封面 ≤5 MB | GitHub Release v0.2.0 有 `holovoice-xr-showcase.mp4`（1920×1080@30fps，API 实测在资产列表）；若要传需另制 2560×1440 封面，见 §3 末 |

### 1.4 其他信息与提交须知

| 字段 | 填写内容 | 规格 | 说明 |
| --- | --- | --- | --- |
| 联系邮箱 | **【待用户本人填写】** | ≤50 字符，邮箱格式；页面无红星但提示务必填写，用于作品反馈与平台通知 | 本包按任务要求留空；请用户填本人常用邮箱 |
| 审核备注 | 见 §2.4 全文，粘贴到「审核备注」 | **452/1000 字符 PASS** | 写给审核员：体验路径、无测试账号、网络/电脑伴侣条件、权限用途、模型获取说明 |
| 提交须知复选框 | 由用户本人勾选同意发布至 Vibe Lab 并遵守《创作者平台用户协议》《创作者平台隐私政策》 | 必勾 | 页面两个协议链接 href 与文字互换是站点笔误（CONSOLE_MAP §1.3），按文字勾选即可；本代理未代勾、未点提交 |

---

## 2. 可直接粘贴的文案（已通过字数脚本）

> 以下文本与 `/tmp/holovoice_count_fields.py` 中的字符串逐字一致；计数为 Python `len()`（Unicode code point，含标点与换行）。

### 2.1 一句话简介（70/80 字符，原样粘贴）

```text
PICO Space Pro 实时语音字幕：端侧离线转写与说话人区分，眼动注视加捏合把双语字幕钉在说话人胸前，支持翻译、手机伴侣与纪要导出。
```

### 2.2 版本说明（625/1000 字符，粘贴到「版本说明」文本框）

```text
HoloVoice XR 首个 Vibe Lab 版本，为 PICO Space Pro 原生打造（Android Spatial Compose 6.3.4，仅 arm64-v8a）。
1. 端侧离线字幕：采用 sherpa-onnx v2.0.3 静态引擎（适配 Android 16 与骁龙 8 Elite，16KB ELF 对齐），TEN-VAD 语音检测加 X-ASR 流式中英识别、SenseVoice 多语种二遍识别；识别模型经仓库随附脚本一键下载并推送到头显，模型就位后无需联网即可转写。
2. 分人说话与空间锚定：CAM++ 192 维声纹注册与说话人区分；全空间 MR 中依据相机人脸与头部姿态把双语字幕卡投影到当前说话人胸前；提供人脸追踪、眼动注视钉选（EyeTrackingProvider）、径向座次、底部跟随四种模式；注视目标后捏合或扣手柄扳机即可「钉在此处」，在字幕卡上捏合可快速「记住声音」命名，配套触觉反馈。
3. 多窗口与纪要：字幕、对话、会议纪要三种视图；独立纪要窗可搜索、重命名说话人，并经系统文件选择器导出 SRT、WebVTT、Markdown，无需存储权限。
4. 手机伴侣麦：扫码打开零安装网页伴侣，手机放桌面即可采集对面说话人声音，手机与头显同步显示双语字幕；另支持 Mac 局域网算力与云端实时识别可选扩展。
5. 中英双语界面，手柄射线操作，大触控热区与高对比字幕，麦克风与相机权限均按功能触发。
```

### 2.3 作品简介（681/1000 字符；首行前缀为 Space Program 关联硬要求，勿删）

```text
【PICO Space Program 参赛作品】
HoloVoice XR 是为 PICO Space Pro 打造的实时语音字幕应用（Android Spatial 原生，Kotlin + Spatial Compose 6.3.4），把身边的谈话实时转成文字，并在空间中把双语字幕放到说话人身边。
戴上头显打开应用，在首页点「开始字幕」并允许麦克风，听到人声后界面显示「正在聆听」。全空间 MR 视图里，字幕卡跟随当前说话人：应用用相机人脸与头部姿态估算方位，把字幕投影在其胸前上方；也可以用视线盯住想固定的位置，准星对准后捏合或扣手柄扳机，点「钉在此处」把字幕锚定在该空间点；在发言人卡片上点「记住声音」并捏合，可把当前声纹命名，之后同一人说话显示对应名字与颜色。顶部可切换人脸追踪、注视钉选、径向座次（按钟点方位分配座位）、底部跟随四种模式，视野外说话人有方向箭头提示。
应用内置端侧语音栈（sherpa-onnx、VAD、流式识别、SenseVoice、CAM++ 声纹），模型就位后全程离线转写，支持中英等多语种；翻译可接本机模型或用户自配服务。「对话」视图为原文加译文双语字幕，「会议纪要」视图是可搜索的说话人时间线，可导出 SRT、WebVTT、Markdown。
嘈杂环境可扫头显上的二维码，用手机浏览器打开零安装伴侣页，把手机放在桌面采集对面说话人声音，手机与头显同步看字幕；也可选配 Mac 开源守护进程做局域网识别或云端实时识别。界面中英双语，支持手柄射线、捏合与触觉反馈。应用无账号、无广告，声纹与字幕仅存本机，导出走系统文件选择器。
```

### 2.4 审核备注（452/1000 字符，写给审核员；粘贴到「审核备注」）

```text
审核员您好：HoloVoice XR 是 PICO Space Pro 上的实时语音字幕应用，无账号、无测试账号，安装后不需要登录。
体验路径：打开应用点「开始字幕」并授予麦克风权限，对设备说话即可看到实时字幕；在全空间 MR 视图可体验字幕跟随说话人、眼动注视后捏合「钉在此处」、卡片上「记住声音」命名，以及字幕/对话/会议纪要三视图和 SRT/VTT/Markdown 导出。
网络与伴侣：核心转写为头显端侧离线识别，模型就位后飞行模式可用，不需要电脑伴侣；手机伴侣麦是可选功能，用手机浏览器扫码即可，无需安装 App；Mac 局域网与云端识别均为可选，需用户自行配置。相机权限仅用于人脸方位锚定，拒绝后注视钉选与径向座次仍可用。
本提交对应 GitHub 仓库指定 Commit，由平台云端构建统一签名；仓库 README 与 scripts/push-offline-models.sh 提供离线模型与引擎的获取说明。如审核环境无法推送模型，请以仓库文档的模型部署方式为准或联系提交者获取模型包。
```

> 若 §0 闸门 3 的模型分发修复落地为「应用内首启下载/随包内置」，建议把审核备注最后一段替换为（约 60 字，替换后仍远低于 1000）：
> `识别模型已随包内置（或在应用内首启按引导下载并校验），全新安装授权麦克风后即可直接体验离线字幕，无需电脑或 ADB。`
> 审核备注必须与提交 commit 的真实模型供给方式一致，不要在模型缺口未修复时声称「开箱即用」。

---

## 3. 素材清单（已全部用 Pillow 实测尺寸/体积并逐张 Read 看图确认）

上传目录（本包生成，可直接在表单文件选择器中按名选取）：
`/Users/ln/Developer/Personal/_assets/vibelab/holovoice-xr/`

检查工具：`/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0），检查与生成日期 2026-12-05；生成脚本 `/tmp/holovoice_asset_build.py`（可重复运行，幂等覆盖 5 张 detail；图标/海报为字节副本）。每张成图均已用 Read 目视核查：**无第三方 IP 名称/文字**（无 Kiroshi、ctOS、三体/智子、Night City/2077、Hogwarts 等；海报上的「PICO SPACE PROGRAM 2026 · VIBE LAB」是本赛事官方标识）、**无近黑大面积底色**（深色仅为应用玻璃卡与海报品牌面板，属设计内容；真机捕获主体是透视环境与浅色窗口）、**无半截文字**（所选帧文字完整）、**无真实房间可识别隐私或他人画面**（真机帧的配对 QR、局域网 IP、6 位配对码与背景私人照片区域均已按仓库发布口径打码）。

| 上传顺序 | 表单字段 | 上传文件（绝对路径） | 尺寸 | 体积 | 规格上限 | 仓库源文件 / 处理说明 |
| --- | --- | --- | --- | --- | --- | --- |
| 图标 | 作品图标（单文件） | `/Users/ln/Developer/Personal/_assets/vibelab/holovoice-xr/holovoice-icon-1024.png` | 1024×1024 PNG（不透明） | 265,441 B（259.3 KiB） | 1024×1024，jpg/jpeg/png，≤4 MB | `holovoice-xr/android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png` 字节副本；蓝紫渐变底 + 青色双环 + 三条声波柱 + 白色字幕气泡，与 PXRC-R1001 三层图标同源的官方启动主标，无文字 |
| 海报 | 宣传海报（横版，必填） | `/Users/ln/Developer/Personal/_assets/vibelab/holovoice-xr/holovoice-poster-2560x1440.png` | 2560×1440 PNG（16:9） | 3,244,921 B（3.09 MiB） | 2560×1440，≤5 MB | `holovoice-xr/android/assets/banner-wide-2560x1440.png` 字节副本；左侧品牌面板（图标 + `PICO SPACE PROGRAM 2026 · VIBE LAB` 胶囊 + HOLOVOICE XR + 中文价值句 + `PICO Space Pro · PICO OS 6 / Real On-Headset Spatial Capture`），右侧为隐私打码的真机空间字幕主界面捕获；README 与 v0.2.0 Release 同款横幅 |
| 详情 1 | 详情截图（multiple） | `/Users/ln/Developer/Personal/_assets/vibelab/holovoice-xr/holovoice-detail-1-spatial-hud.png` | 2560×1440 PNG | 1,767,031 B（1.69 MiB） | 1–7 张，16:9 2560×1440，单张 ≤5 MB | 源 `holovoice-xr/docs/media/holovoice-xr-poster.png`（1920×1080，真机头戴捕获：空间说话人原位字幕窗、`端侧 ARM64 离线引擎就绪 TEN-VAD+X-ASR-480ms+SenseVoice+`、四种锚定模式胶囊、「正在聆听周围真实人声」卡、底部 Me 停靠条与控制钮）；16:9 等比 LANCZOS 放大到 2560×1440，无补边 |
| 详情 2 | 详情截图 | `/Users/ln/Developer/Personal/_assets/vibelab/holovoice-xr/holovoice-detail-2-start.png` | 2560×1440 PNG | 911,345 B（890.0 KiB） | 同上 | 源 `holovoice-xr/docs/media/caption-controls-headset.png`（2480×1520 RGBA 圆角窗口帧：浅色主界面 `HoloVoice XR` + 顶部「字幕/对话/会议纪要」分段 + 齿轮设置 + 中央麦克风图标、「实时字幕 / 把身边的谈话转成文字。」+ 深色「开始字幕」按钮）；等比适配高度后两侧用源边缘像素延伸为浅色补边（无黑边），圆角外透明区已 flatten 到浅底 |
| 详情 3 | 详情截图 | `/Users/ln/Developer/Personal/_assets/vibelab/holovoice-xr/holovoice-detail-3-speaker-card.png` | 2560×1440 PNG | 804,080 B（785.2 KiB） | 同上 | 源 `holovoice-xr/android/app/build/outputs/qa-audio/material/live-caption-contrast/after-spatial-partial-1280.png`（1280×800 QA 界面帧；**注意该文件名与内容相反**：实际是空间发言人卡片——顶部「人脸追踪/注视钉选/径向座次/底部跟随 + Mac 算力」模式条、左侧图标轨、中央「发言人 99% · 1.7m / 请把蓝色的杯子放在桌上 / 实时识别中… / 记住声音 / 钉在此处」卡与说话人方位标记、底部 `sherpa-onnx / 双语实时 / 开启收音 / EN` 状态条）；等比适配 + 边缘延伸浅补边。测试句为 QA 通用语料，无 IP/隐私 |
| 详情 4 | 详情截图 | `/Users/ln/Developer/Personal/_assets/vibelab/holovoice-xr/holovoice-detail-4-phone-qr.png` | 2560×1440 PNG | 1,707,389 B（1.63 MiB） | 同上 | 源 `holovoice-xr/docs/media/holovoice-xr-qr-poster.png`（1920×1080 真机捕获：「手机伴侣麦（零安装桌面拾音）」弹窗、二维码与 `http://127.0.0.1:9488/companion…`/WS 地址均已打码、「手机伴侣/QR」按钮，背景为同一空间字幕窗）；16:9 等比放大 |
| 详情 5 | 详情截图 | `/Users/ln/Developer/Personal/_assets/vibelab/holovoice-xr/holovoice-detail-5-phone-companion.png` | 2560×1440 PNG | 396,672 B（387.3 KiB） | 同上 | 源 `holovoice-xr/android/app/build/outputs/qa-audio/material/phone-paired-1000.png`（1000×720 QA 界面帧；**文件名同样误导**：实际是手机伴侣中文已配对页——「手机麦克风 / 更换配对 / 已连接至配对的语音引擎。」+「开始收音 / 点按开始后，手机才会收音。」+「实时字幕：开始收音后，说话内容会在这里显示。」，右上「已配对 / EN」）；等比适配 + 边缘延伸浅补边 |

未采用 / 备选素材：

- `holovoice-xr/android/assets/banner-square-1024x1024.png`（1024×1024 PNG，898,392 B）：方形营销横幅，左侧/顶部捕获的文字被裁切（如「说人原位字幕」「ARM64 离线引擎就绪」半截），**不宜作图标或详情图**；Vibe Lab 现行表单也没有方形海报入口。留作 Space Program 规则 PDF 提及的 1:1 材料；并行批次已有副本 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/jty-2026/assets/holovoice-3-banner-square.png`。
- `docs/media/phone-companion-pairing.png`（390×844 竖屏手机截图，120,860 B）：分辨率与画幅不合 2560×1440 横版要求，未采用。
- `android/app/build/outputs/qa-audio/material/web-after.png`（1280×800）与 `phone-captions-1000.png`（1000×720）：含英文测试句「Test speaker / Please put the blue cup…」与「Microphone access was denied」权限拒绝态，营销观感不佳，未选。
- `docs/media/holovoice-xr-preview.webp`（960×540 动图，889,198 B）：尺寸不足，仅用于 README 内嵌。
- 并行批次暂存的 `pico-space-pro-kit-claude/docs/submission/jty-2026/assets/holovoice-2-caption-start.jpg`（2480×1520 JPEG，84,485 B）是详情 2 源图的低规格 JPEG 转换，**不是 2560×1440 合规尺寸**，已被本包 `holovoice-detail-2-start.png` 取代。
- 视频：GitHub Release `v0.2.0` 资产 `holovoice-xr-showcase.mp4`（1920×1080 @30fps，API 实测存在）可作为详情视频候选；表单要求 mp4 ≤500 MB 且每个视频配 2560×1440 封面（jpg/png ≤5 MB）。若决定上传，可用本包 detail-1 或海报帧导出 2560×1440 封面后再传；本任务素材范围不含视频，故字段留空。

---

## 4. 待用户本人补 / 确认清单

1. **联系邮箱（必填性质的重要项）**：在表单「其他信息 → 联系邮箱」填本人常用邮箱（≤50 字符），接收审核结果与平台通知。本包与所有草稿均不含该信息。
2. **Space Program 报名状态与手机号**：官网提交表靠报名手机号匹配（`/api/submit/check`），站点无登录态、无法代查是否已报名。若尚未报名，需本人在 <https://spaceprogram-cn.picoxr.com/> 完成报名表（组长真实姓名、团队人数 1–4、团队/开发者名称、11 位手机号、微信、联系邮箱；Discord/Tripo 邮箱选填）并同意参赛条款；报名与作品提交均于 **2026-12-19 09:00（北京时间）** 截止。
3. **两处协议勾选与最终提交**：Vibe Lab《创作者平台用户协议》《创作者平台隐私政策》复选框、Space Program《参赛条款》《隐私政策》同意，必须本人确认勾选；「保存草稿 / 提交审核」按钮由本人或其明确授权的执行代理在核对后点击。本代理全程只读、未提交。
4. **提交 commit 决策与推送**：先解决 §0 三个 P0 仓库闸门（工程根布局、AAR 入库/可获取、模型供给），再决定锁定 `main` 的 v0.2.0 SHA 还是最新功能分支 SHA；推送后重新 `git rev-parse HEAD`，用新 40 位 SHA 填表。若由其他工作流/代理修改仓库，提交前请确认其改动已推送且云端可拉取。
5. **AI IDE / 模型口径确认**：本包按仓库 `claude/hv-xr-*` 分支与多 Agent 分区记录建议填 `Claude Code` + 自定义 `Claude Haiku/Opus`；但 `android/vibelab.yaml` 现存早期声明 `ai_tool: Antigravity` / `ai_model: gemini-pro`。用户实际在 Antigravity / Codex / Claude Code 中都参与过本项目（见用户总述），表单为单选，请本人按「该提交主要使用的 AI IDE」确认；若选其他预设项，主要 AI 模型相应改为实际模型（如 Gemini 系列或 GPT 系列），并同步修改 §2 之外的字段表口径。
6. **队友（选填）**：如需署名，提供最多 3 位队友纯文本姓名（每个 ≤20 字符、不重名）；否则留空。
7. **素材授权与内容确认**：本包 7 个成图均来自仓库自有品牌素材与隐私打码的自有捕获/QA 帧，不含第三方图片；但提交前请本人再确认真机捕获中无未打码的他人肖像/房间信息（现有 `docs/media` 帧按 README 声明已隐私脱敏）。
8. **Vibe Lab 账号实名/开发者认证前置**：点「提交审核」时是否强制实名或开发者认证、是否需要先完成账号资料，CONSOLE_MAP §5 未能实测；请本人在已登录的控制台按页面提示完成。

---

## 5. 风险项与提交前确认（按优先级）

1. **P0 工程根目录布局（阻断云构建）**：见 §0 闸门 1 与官方要求原文（`_requirements_doc.txt:47`「工程根目录就是仓库根目录」、`:55`「工程根目录执行 release 构建能产出唯一一个 release APK」、`:79` wrapper 必须提交）。现状 Gradle 工程在 `android/` 子目录。修复后须在**仓库根**验证 `./gradlew assembleRelease`（或确认平台构建命令可指向子目录），并保证只有一个 Application module、只产出一个 release APK（不支持 AAB/Split）。
2. **P0 sherpa-onnx AAR 缺失（阻断编译）**：见 §0 闸门 2。本地 `android/app/libs/` 有 38.15 MiB AAR 但被 gitignore；云端全新克隆没有该文件。修复后建议在干净克隆中执行 `cd android && ./gradlew :app:assembleRelease` 验证（README Quickstart 与 CI 均以先下载 AAR 为前提）。
3. **P0 模型分发缺口（阻断人工审核体验）**：见 §0 闸门 3 与 `pico-space-pro-kit-claude/docs/compliance/holovoice.md` 第 18/537 行、`docs/iterate/HOLOVOICE_BACKLOG.md` T23。这是本作品「100% 端侧离线字幕」核心卖点与审核可体验性之间的最大矛盾。若首发 commit 仍需 ADB 推模型，则作品简介/版本说明/审核备注中的「模型就位后离线」口径虽真实，但审核员无法复现，应在审核备注中明确模型获取方式并尽量提前与平台/主办方沟通，或推迟到模型供给落地后再提交（截止 12-19，仍有窗口）。
4. **Commit ID 时效与未推送**：本稿基准 HEAD `583c0a21…cdd84` 仅在本机、未推送，**不能填入表单**；已推送的稳定点是 `d0f5fece…9aac`（main/v0.2.0）与 `4b3400c1…abb`（功能分支/PR #1）。平台按锁定 commit 构建，SHA 不存在会直接失败；提交日若有新提交必须刷新 SHA。版本名称 `V0.2.0` 与任何前序 Vibe Lab 版本不同即可（当前账号作品列表为空，无历史版本）。
5. **包名首次提交后不可改**：`dev.holovoice.xr` 已是正式、非模板默认、与合规文档中模型目录 `Android/data/dev.holovoice.xr/files/models` 一致的包名；首次提交前请用户最终确认，之后改名即被视为另一个应用。
6. **特性标签口径（真实性与真机验证）**：本包推荐勾「视线追踪/手势追踪/混合现实/手柄」，证据强于同批多数作品：① 视线追踪——`spatial/PicoSpatialTrackingBridge.kt` 真实使用 `com.pico.spatial.tracking.eye.EyeTrackingProvider`（第 15、205–216 行）读取眼动 yaw/pitch，并以「Eye Gaze → 6DoF Controller Aim Ray → HMD Forward Ray」优先级驱动 Gaze-Pin 锚定；Manifest 声明 `com.picovr.permission.EYE_TRACKING`。② 混合现实——Full Space MR Stage + WorldAnchor + Camera2/SpatialML 人脸/ Cranium 跟踪，详情 1/4 为真机透视捕获。③ 手柄——6DoF 控制器瞄准射线、扳机触发、`rememberHoloVoiceHaptics()` 触觉、OnBack 路由。④ 手势追踪——Manifest 声明 `com.picovr.permission.HAND_TRACKING`，UI 全部走 Spatial Compose 标准 `clickable`/输入管线，代码注释明确「1-pinch / trigger」等价触发（`ui/SpatialMrCaptionsView.kt:73-79,472,527`），但**应用未直接调用 HandTracking 关节 API**，裸手捏合的真机命中率/手感尚待 Space Pro 专项验收（合规文档与 backlog 的 T06 真机回归未闭环）。若提交前来不及做裸手捏合真机验收，保守勾法为 **视线追踪 + 混合现实 + 手柄**（三项均有直接 API/捕获证据），文案中「捏合」作为标准输入等价通道仍成立（与手柄扳机、按钮同路径）。不建议勾「体感追踪/表情模拟/Avatar/混合现实捕捉」——应用无全身追踪、无表情驱动 Avatar、无 MR 录制功能。
7. **AI 字段与仓库清单不一致**：`android/vibelab.yaml` 的 `ai_tool: Antigravity`、`ai_model: gemini-pro` 与本包建议的 Claude Code / Claude 系列不同；表单字段以创作者实际情况为准，建议提交前把仓库 `vibelab.yaml` 口径一并更新（本任务不改仓库），避免平台或审核对照仓库时产生疑问。
8. **内容标签控件与字典陷阱**：页面文案为最多 5 个、单个 ≤10 字符（官方发布指南写最多 10 个，以页面为准）。本包 5 个标签两边都合规；自定义标签若需要回车/确认才生效，填表时注意每个自定义词添加成功。若自定义入口不可用，退路为只选字典项「实用工具」「办公效率」（至少 1 项即可提交）；不要选下拉中 4 个未翻译的 `vibelab_server_vibe_app_tag_*` key。
9. **审核备注必须与模型供给方案一致**：见 §2.4 末说明；联系邮箱缺失会影响通知送达。
10. **素材性质如实认知**：详情 1/4 是仓库发布的隐私脱敏真机头戴捕获（README 明确「All on-headset showcase captures are privacy-scrubbed」）；详情 2 是 docs/media 的应用主窗口界面帧（RGBA 圆角）；详情 3/5 是 `android/app/build/outputs/qa-audio/material/` 下的 QA 界面帧（真实 Compose/伴侣界面，非概念图，但不是头戴实拍）。海报是「品牌排版 + 真机捕获」合成。若时间允许，建议按 `docs/CONTEST_SUBMISSION_KIT.md` §3 的 `<3 min` 真机 shotlist 补录核心流程视频并替换/增补详情图（截止前均可更新版本）。
11. **可选翻译模型的地区许可**：可选的腾讯 HY-MT1.5-1.8B 采用 HY Community License，**排除欧盟、英国、韩国**；该模型不随包、脚本有许可确认，Vibe Lab 首发地区固定中国大陆，不受影响；若后续上 Global 渠道需注意（`docs/OFFLINE_MODELS_AND_LATENCY.md`、合规文档第 11 条）。
12. **时间窗与审核周期**：Space Program 报名与作品提交 **2026-12-19 09:00（北京时间）** 截止；Vibe Lab Android Spatial 类型先走云端打包校验（失败可在作品列表看拒绝日志后改 commit 重新提交）再人工审核。建议 12-15 前完成首次提交，预留至少一轮打包失败修复时间。
13. **站点自身笔误**：新建表单底部两个协议链接 href 与文字互换（用户协议链到隐私政策文档、反之），属平台问题，按文字勾选即可。

---

## 6. 与 PICO Space Program 官网作品确认的联动（Vibe Lab 提交成功后）

官网 <https://spaceprogram-cn.picoxr.com/> 的「提交参赛作品」表单（`POST /api/submit`，2026-12-05 实测 `GET /api/submit` 返回 `open:true`，截止 `2026-12-19T01:00:00Z` 即北京 09:00）只有 4 个业务字段：

| 官网字段 | 填写 | 说明 |
| --- | --- | --- |
| 手机号 | 用户报名时填的 11 位手机号（本人提供） | 输入后实时 `/api/submit/check` 匹配报名记录；匹配不到会跳报名表，补报名后自动提交作品 |
| 关联报名团队 | 同一手机号有多个报名记录时才出现 | 用户本人选择 |
| 作品名称 | `HoloVoice XR` | 必须与 Vibe Lab 作品名一致（官网字段上限 80 字符） |
| 对应 GitHub 链接 | `https://github.com/Boulea7/holovoice-xr` | 必须与 Vibe Lab 仓库地址一致（≤500 字符）；重复名称/链接会覆盖，截止前可反复更新 |
| 是否均已提交 Vibe Lab | Vibe Lab 提交并进入审核后选「是」 | 选「否」只提示建议先传 Vibe Lab，不阻止提交 |

关联识别靠「同一 GitHub 仓库链接 + 作品名」以及 Vibe Lab 作品简介首行的 `【PICO Space Program 参赛作品】`（本包 §2.3 已包含，且是简介最前面的第一个文本）。官网推荐的两种 Vibe Lab 上传方式为 PICO CLI 一键上传（`npm install -g @picoxr/pico-cli`，可由 AI 助手执行）与网页手动上传（本包对应网页路径）。私有仓库才需要 Deploy Key；本仓公开，不涉及。

---

## 7. 建议的填表操作顺序（供执行代理/用户照做）

1. 先由仓库修复工作流/用户解决 §0 三个 P0 闸门（工程根布局或专用仓库、AAR 可获取、模型供给），在干净克隆验证云端等价构建；推送并确定提交 SHA。
2. 用用户已登录 PICO SSO 的浏览器（2026-12-05 实测默认 Ego 实例 TaskSpace id=2 已登录 `/vibelab/myapp`）打开 `/vibelab/myapp/create`。
3. 填 GitHub 地址 `https://github.com/Boulea7/holovoice-xr` → 等「仓库可见性」出现 → 选「公开」；填提交当天的 40 位 Commit ID。
4. 选技术栈 **Android Spatial**、内容类型 **应用**、特性标签按 §5 第 6 条口径勾选（推荐 4 项，保守 3 项）；填版本名称 `V0.2.0` 与 §2.2 版本说明。
5. AI IDE 选 **Claude Code**（或按用户确认的实际工具）；主要 AI 模型自定义 `Claude Haiku/Opus` 或搜索选择；队友留空或按用户提供填写。
6. 素材区：作品名 `HoloVoice XR`、一句话粘 §2.1、作品简介粘 §2.3（确认首行前缀在最前）；内容标签加 5 个；依次上传 §3 的图标、海报、5 张详情图（文件选择器直接选 `/Users/ln/Developer/Personal/_assets/vibelab/holovoice-xr/` 内文件，详情截图用 multiple 按 1–5 顺序多选）；视频留空（或补封面后传 showcase）。
7. 其他信息：联系邮箱交用户填写；审核备注粘 §2.4（若模型方案已改，用 §2.4 末替换段）。
8. 全部字段核对字数与图片预览后，**由用户本人**勾选协议并点「提交审核」（或先「保存草稿」复核）。提交后记录作品列表状态；若云端打包失败，按拒绝日志回到仓库修复、产生新 commit、更新 Commit ID 后「重新提交」。
9. Vibe Lab 提交后，再到 Space Program 官网完成 §6 的作品确认（手机号由用户提供）。

---

## 8. 证据与复现命令

- 表单地图与截图：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（同目录 `01`–`17` 截图、`_requirements_doc.txt`（Android Spatial/Unity 提交要求与 Agent 提示词）、`_publish_guide.txt`（发布指南）、`_sp_submit_form_src.txt` 等前端源码留底）。
- 应用仓库：`/Users/ln/Developer/Personal/holovoice-xr`（本稿只读核对，未改动；`git status --short` 为空）。
  - 字段权威源：`android/vibelab.yaml`（app/version/build 全量声明）。
  - 构建与包名：`android/app/build.gradle.kts`（applicationId 第 13 行、SDK 第 10–17 行、sherpa AAR 依赖第 94 行、onnx noCompress 第 24 行）；`android/gradle/wrapper/gradle-wrapper.properties`（Gradle 8.13）；`android/gradle/libs.versions.toml`（AGP 8.13.2、Spatial BOM 6.3.4）；`android/app/src/main/AndroidManifest.xml`（权限）。
  - 交互事实：`android/app/src/main/kotlin/dev/holovoice/xr/spatial/PicoSpatialTrackingBridge.kt`（EyeTrackingProvider、射线优先级）；`android/app/src/main/kotlin/dev/holovoice/xr/ui/SpatialMrCaptionsView.kt`（四种锚定模式、钉在此处、记住声音、1-pinch）；`android/app/src/main/res/values-zh-rCN/strings.xml`（中文文案）；`android/app/src/main/kotlin/dev/holovoice/xr/export/TranscriptFormatter.kt`（SRT/VTT/MD）。
  - 模型与分发：`.gitignore`（`*.onnx`）、`android/app/libs/.gitignore`（`*.aar`）、`android/app/src/main/kotlin/dev/holovoice/xr/models/OfflineModelRegistry.kt`（仅外部目录）、`scripts/push-offline-models.sh`、`.github/workflows/ci.yml`（AAR 临时下载与零泄漏检查）、`docs/OFFLINE_MODELS_AND_LATENCY.md`、`docs/CONTEST_SUBMISSION_KIT.md`。
  - 合规与待办台账：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/holovoice.md`（审计 32 项，#18 模型分发阻断）、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/iterate/HOLOVOICE_BACKLOG.md`（T23 应用内模型供给等）、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/reviews/holovoice-1.md`。
  - 同批格式参照：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/vibelab/spatialfiles-xr.md` 等并行提交包；上层完整申报稿目录 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/`（lamp-letters-xr.md 等 2026-12-04 稿）；并行素材批次 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/jty-2026/assets/holovoice-*`。
- 素材规格复核与生成：`/tmp/lamp-assets-venv/bin/python -I /tmp/holovoice_asset_build.py`（生成 7 个暂存文件并打印尺寸/体积）；字数复核：`/tmp/lamp-assets-venv/bin/python -I /tmp/holovoice_count_fields.py`（全部 PASS）。
- GitHub 状态：`git -C /Users/ln/Developer/Personal/holovoice-xr rev-parse HEAD`、`git remote get-url origin`、`git ls-remote origin`、`gh repo view Boulea7/holovoice-xr --json visibility,defaultBranchRef`、`gh api repos/Boulea7/holovoice-xr/releases`（v0.2.0 资产清单含 showcase.mp4 与横幅）。
