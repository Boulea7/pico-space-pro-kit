# GazeDrop XR — Vibe Lab 新建作品提交包（网页表单逐字段）

> 用途：PICO Vibe Lab 创作者控制台「发布新作品」表单
> （`https://developer-cn.picoxr.com/vibelab/myapp/create`）的逐字段填写包，
> 同时满足 PICO Space Program 2026 与 Vibe Lab 的关联要求（同一 GitHub 仓库 + 同一作品名 + 简介首行前缀）。
> 表单字段、选项与限制以 2026-12-05 只读实测地图为准：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`
> （本轮未点击任何提交/保存/上传按钮）。
> 本包核对日期：**2026-12-05（约 03:20 CST）**。事实来自应用仓库 `/Users/ln/Developer/Personal/gazedrop-xr`
> （GitHub `https://github.com/Boulea7/gazedrop-xr`，公开）、其集成分支工作树
> `/Users/ln/Developer/Personal/_wt/gazedrop/integrate`、本仓既有申报稿
> `../jty-2026/gazedrop-xr.md`（金陀螺全稿）与 `docs/SUBMISSION_READINESS.md`、
> `docs/iterate/gazedrop-*.md`（T10 伴侣包 / T12 真机验收 / T48 集成记录）。
> 本文件只写在 pico-space-pro-kit-claude 文档目录；**未改动 gazedrop-xr 仓库任何文件、未提交、未推送**。
> 合规素材副本已生成在仓库外：`/Users/ln/Developer/Personal/_assets/vibelab/gazedrop-xr/`（9 个文件）。
> 提交动作（登录、勾选协议、点「提交审核」、填联系邮箱）由用户本人完成。

---

## 0. 提交前仓库快照（2026-12-05 实测，状态在本包制作期间仍被并行分区推进）

| 项 | 值 | 核对方式 |
| --- | --- | --- |
| 应用仓库本机路径 | `/Users/ln/Developer/Personal/gazedrop-xr`（主工作树，分支 `ux/consent-first-sharing`） | `git branch --show-current` |
| 其他相关工作树 | `/Users/ln/Developer/Personal/_wt/gazedrop/` 下 `A`–`F` 与 `integrate`（Claude 分区 T14–T48 加固/改名） | `git worktree list` |
| GitHub 地址 | `https://github.com/Boulea7/gazedrop-xr`（remote 带 `.git` 后缀：`https://github.com/Boulea7/gazedrop-xr.git`；表单填不带 `.git` 形式） | `git remote get-url origin` |
| 仓库可见性 | **公开**（表单选「公开」，无需 Deploy Key） | `android/vibelab.yaml` `build.repo_visibility: public`；Release 资产与分支 API 可读 |
| 主工作树当前 Commit（任务指定命令） | `b716a64bbb476f16b064c5ac86365b2d292b0685`（`git rev-parse HEAD`，2026-12-04 13:32「Retain verified file delivery after receipt access ends」；工作树仅 `scripts/tests/__pycache__/` 未跟踪） | `git rev-parse HEAD` / `git status --short` |
| 该 SHA 是否已在 GitHub | **是（经集成分支可达）**：`b716a64` 是远端分支 `claude/gd-xr-iterate` tip 的祖先；但 `ux/consent-first-sharing` 远端 tip 仍为 `2693df6…`（主工作树该分支 ahead 1，未直接推送） | `gh api repos/Boulea7/gazedrop-xr/branches`、`git merge-base --is-ancestor` |
| 已推送且全树 IP 扫净的推荐锁定候选 | `dbc5299fc223e7147693b2efd3da6ef6ea8711b3`（分支 `claude/gd-xr-iterate`，PR #2 OPEN；含 `b716a64` 全部 consent-first 功能 + `ce082e1` OptiScan 改名 + `dbc5299` Relay 改名 + A–F 契约加固；在该提交树 `git grep -iE "Kiroshi|Sophon|Trisolaran|智子|三体|面壁者|歧路司…"` **0 文件命中**） | `gh pr list`、`git grep` at `dbc5299` |
| 远端分支现状（03:10 API） | `main`=`6885e6cdd100f8ce3b2de6ddbb99dc0eaaad4123`（旧，IP 品牌时代）；`ux/consent-first-sharing`=`2693df6aede9a45b4b03d2099287658793aaec52`（PR #1）；`claude/gd-xr-iterate`=`dbc5299fc223e7147693b2efd3da6ef6ea8711b3`（PR #2） | `gh api …/branches` |
| applicationId（包名） | `dev.gazedrop.xr`（namespace 同值；非模板默认值；与团队其他应用不重复；**首次提交后不可改**） | `android/app/build.gradle.kts:9,13`；`docs/SUBMISSION_READINESS.md` aapt2 实测 |
| versionName / versionCode | Gradle `0.1.0` / `1`；平台清单 `android/vibelab.yaml` `version.name: V0.1.0`（版本名称是展示字符串，versionCode 由 Vibe Lab 平台覆写） | `android/app/build.gradle.kts:16-17`、`android/vibelab.yaml:20` |
| 技术栈 | Android Spatial：Kotlin 2.1.20 + Spatial Compose，PICO Spatial BOM `com.pico.spatial:bom:6.3.4`，AGP `8.13.2`，Gradle wrapper `8.13`，compile/targetSdk 35，minSdk 32，Java/Kotlin 目标 11（≤ 云端 JDK 17 口径），仅 `arm64-v8a` | `android/gradle/libs.versions.toml`、`android/gradle/wrapper/gradle-wrapper.properties`、`android/app/build.gradle.kts` |
| 签名现状 | release 块 `signingConfig = signingConfigs.getByName("debug")`（引用 AGP 自动 debug 签名，仓库无 keystore/密钥文件；符合规范「保留签名配置但签名文件不存在时也能构建」；云端统一签名） | `android/app/build.gradle.kts:37`；CI zero-leak 拦截 `.jks/.keystore/.pem/.key` |
| 质量证据 | CI 四作业（Go race 测试/交叉编译、Web typecheck+vitest+build、Android `testDebugUnitTest lintDebug assembleDebug` + zipalign `-P 16` + 仅 arm64 + 16KB ELF 对齐、零泄漏审计）；基线文档记录 Android 双变体各 51 单测、Go 22 文件 77 个 Test 带 `-race`、Web 2 个 vitest 套件 | `.github/workflows/ci.yml`、`docs/SUBMISSION_READINESS.md:470` |
| 已知结构阻断（见 R1） | **Gradle 工程根在 `android/` 子目录**（`android/gradlew`、`android/settings.gradle.kts`），仓库根没有 `gradlew`/`settings.gradle`；Vibe Lab 规范明确「一个仓库只放一个应用，**工程根目录就是仓库根目录**」「工程根目录执行 `./gradlew assembleRelease`」。既有 `vibelab_check.py` 对此判 FAIL。当前所有分支（含 `dbc5299`）均为此布局 | `/tmp/claude-takeover/vibelab/_requirements_doc.txt:47,55-56`；`docs/SUBMISSION_READINESS.md:471,483` |

> **Commit ID 口径（重要）**：下表字段给出两个已核实 SHA。任务指定的 `git rev-parse HEAD`（主工作树）是
> `b716a64…b0685`；但本包制作期间并行分区刚把 IP 扫净的集成分支推到 `dbc5299…711b3`（PR #2），
> 后者包含前者且更适合作为锁定提交。**正式填表当天必须重新执行**
> `git -C /Users/ln/Developer/Personal/gazedrop-xr rev-parse HEAD`、
> `gh api repos/Boulea7/gazedrop-xr/branches` 确认所选 SHA 已推送、IP 词扫描为 0、
> 且布局修复后的新提交已过 `./gradlew assembleRelease`，再替换本文件 §0/§1.2 中的 SHA。
> Vibe Lab 锁定的是表单填写的那个 Commit，云端按它构建。

---

## 1. 表单字段逐字段填写表

字数均用 `/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0 所在解释器）按 Unicode 码点 `len()` 实测（2026-12-05）。
「粘贴文本」块内为可直接复制的最终文案；富文本「作品简介」建议整段粘贴后用编辑器工具栏把 `- `/数字行 转为列表（若粘贴未自动转换）。

### 1.1 目标发布地区

| 字段 | 填写内容 | 规格 | 来源 |
| --- | --- | --- | --- |
| 目标发布地区 | **中国大陆地区**（页面固定、不可选） | — | CONSOLE_MAP §1.3 |

### 1.2 作品基本信息

| 表单字段 | 填写内容 | 字数/规格实测 | 来源文件 / 依据 |
| --- | --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/gazedrop-xr` | URL 合法；作品发布后仓库地址不能改 | `android/vibelab.yaml` `build.repo_url`；`git remote get-url origin` |
| 仓库可见性 | **公开** | 选「公开」后不出现 Deploy Key 流程 | `android/vibelab.yaml` `build.repo_visibility: public`；公开 Release/API 可读 |
| GitHub Commit ID | 当前推荐粘贴 **`dbc5299fc223e7147693b2efd3da6ef6ea8711b3`**（已推送、IP 扫净的 PR #2 tip）；任务快照主仓 HEAD 为 `b716a64bbb476f16b064c5ac86365b2d292b0685`；**提交当天按 §0 口径复核替换** | 均 40 位十六进制，实测 40/40 | `gh api …/branches`（2026-12-05 03:10）；`git rev-parse HEAD` |
| 技术栈 | 下拉选 **Android Spatial** | 单选（页面选项：Android Spatial / Unity / UE / Godot / 其他） | `android/vibelab.yaml` `build.tech_stack: android_spatial`；Gradle + Spatial SDK 6.3.4 |
| 内容类型 | 下拉选 **应用** | 单选（非游戏；文件互传工具） | `android/vibelab.yaml` `category: application` |
| 特性标签 | 建议勾选 **视线追踪、手势追踪、混合现实、手柄** 四项（至少 1 项）；保守口径见 R3（来不及真机复验则只勾 **手柄**） | 多选；页面原文选项：体感追踪 / 手势追踪 / 视线追踪 / 表情模拟 / Avatar / 混合现实 / 混合现实捕捉 / 手柄 / 不支持上述任何特性 | `android/vibelab.yaml` `build.features: [hand_tracking, eye_tracking, mixed_reality, controller_support]`；权限含 `com.picovr.permission.EYE_TRACKING`；README「空间视图→空间选设备」眼动校准后注视光点按 A 标记/选中；Spatial Compose 注视高亮+捏合标准链；手柄 A/扳机等价 |
| 版本名称 | `V0.1.0` | 6/50 字符 | `android/vibelab.yaml` `version.name: V0.1.0`；Gradle `versionName="0.1.0"`；Release tag `v0.1.0` |
| 版本说明 | 见下方「版本说明（粘贴文本）」 | **582/1000 字符**（不含换行 575） | 基于 `android/vibelab.yaml` `version.notes` 与当前 consent-first 功能线改写为面向审核/用户的最终中文稿 |
| AI IDE | 下拉选预设 **Antigravity CLI**（页面预设项原值，勿选「其他」） | 预设项，无自定义长度问题 | `android/vibelab.yaml` `build.ai_tool: "Antigravity"`，自初始提交 `0040b19` 起未变；CONSOLE_MAP §1.3 预设列表含 `Antigravity CLI`。**多工具链口径与用户确认见 R5** |
| 主要 AI 模型 | 自定义输入 **`gemini-4-neon-xhigh`** | **19/20 字符** | `android/vibelab.yaml` `build.ai_model: "gemini-4-neon-xhigh"`（19 字符，符合网页自定义 ≤20）；若下拉搜索 `Gemini` 出现更贴切预设可选最接近项；真实性由用户本人确认（R5） |
| 队友 | **留空**（选填；最多 3 位、每个名字 ≤20 字符、不可重名、纯文本） | — | `android/vibelab.yaml` `teammates: []`；个人开源作品，团队署名 Boulea7 |

**版本说明（粘贴文本，582 字符）：**

```text
V0.1.0 首个公开版本，把 PICO Space Pro 与附近电脑、另一台头显之间的文件交接做成零账号、零云、接收方同意的本地直传：
1. 头显端通过系统文件选择器选择照片、文档并预览，也可在系统分享菜单选「GazeDrop」直接发送。
2. 在附近设备列表选择接收方（Mac/Windows/Linux 网页伴侣或另一台 PICO 头显）；首次配对核对两端四个符号的形状与顺序，点「配对码一致」后建立临时会话。
3. 发送页按实际字节显示进度；接收方在收件箱查看发送设备、文件名、大小与配对码，独立选择「接受并保存」或「拒绝」；接受的文件存入 Downloads/GazeDrop，Mac 伴侣存入 ~/.gazedrop/inbox。
4. 传输记录区分已送达、已保存、已拒绝；接收方校验 SHA-256，决定回传发送页；断线时配对有效期内自动续查，伴侣重启后待收文件可恢复处理。
5. 支持最多 4 KiB 会话文字摘录分享，预览全文并自动遮盖疑似密钥，接受后存为 UTF-8 文本并可在收件箱重读。
6. 支持受信局域网 mDNS 发现，或经已授权 USB/无线调试隧道连接；提供 Go 守护进程与 React 网页伴侣。
7. 默认中文、一键 English 并记忆；原创「收件槽」图标贯穿启动器、网页与 Android；MIT 开源，不收集数据。
```

### 1.3 素材物料

| 表单字段 | 填写 / 上传内容 | 字数/规格实测 | 来源 / 暂存路径 |
| --- | --- | --- | --- |
| 作品名称 | `GazeDrop XR 文件互传` | **16/50 字符** | `android/vibelab.yaml` `app.name: GazeDrop XR` + 中文品类后缀；与 Space Program 提交名保持一致（§3） |
| 一句话简介 | 见下方（粘贴文本） | **77/80 字符** | 在 `vibelab.yaml` 英文 slogan 基础上写入眼动+捏合用法与同意闭环 |
| 作品简介 | 见下方「作品简介（粘贴文本）」；**第一行必须原样是 `【PICO Space Program 参赛作品】`** | **828/1000 字符**（不含换行 821）；首行前缀已脚本校验；全文第三方 IP 词扫描 0 命中 | 基于当前 README（consent-first 主线）、`docs/PROTOCOL.md`、`docs/CONTEST_SUBMISSION_KIT.md` 撰写 |
| 内容标签 | 共 **5 个**（页面上限 5、单个 ≤10 字符）：下拉中文字典选 `办公效率`、`实用工具`（勿选混入的 `vibelab_server_vibe_app_tag_*` 未翻译 key）；自定义输入 `文件互传`、`局域网快传`、`眼动捏合` | 4/4/4/5/4 字符，全部 ≤10 | 两个字典项对应 `vibelab.yaml` 已声明的 productivity/utilities 语义（注意仓库 yaml 里的 `..._utilities` 键名与 CLI 契约有出入，见 R9，但网页表单直接选中文项即可） |
| 作品图标 | 上传暂存 `01-icon-1024x1024.png` | 1024×1024 RGBA PNG，53,595 B（0.051 MiB），≤4 MB | 仓库 `android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`（原创「收件槽」新图标，提交 `6da0ee3` 引入；与 `web/public/gazedrop-512.png`、`brand/gazedrop.svg` 同一图形），逐字节副本 |
| 宣传海报（横版，必填） | 上传暂存 `02-poster-2560x1440.png`（本包新合成品牌海报：新图标 + 赛事徽章 + 标题 + 4 特性胶囊 + 头显发送页主帧 + 仓库地址） | 2560×1440 RGB PNG，496,630 B（0.474 MiB），≤5 MB | 由 `docs/media/paired-file-headset.png` 与新图标用 `/tmp/gazedrop-asset-check/build_assets.py` 合成（浅色品牌渐变补底、圆角卡片+阴影，无黑边）；**未使用**仓库旧 `android/assets/banner-wide-2560x1440.png`（含「智子快传/面壁者/歧路司/KIROSHI/SOPHON」烤字，已看图确认废弃） |
| 详情页截图（必填 1–7 张） | 按顺序上传暂存 `03`→`09` 共 **7 张**（叙事顺序见 §2 清单） | 均 2560×1440 PNG，264,297–619,552 B（0.25–0.59 MiB），单张 ≤5 MB | 4 张真实运行截图（头显发送页、字节进度、Mac 传输记录、四步流程）+ 3 张改名集成分支的最新界面帧（附近设备、配对码、收件箱三类同意卡），统一加浅色品牌边框/标题合成 |
| 详情页视频 | **不上传**（选填；本轮无与最终干净提交对应的合规 MP4）。若后续录制：mp4 ≤500 MB、1080p/1440p，每个配 2560×1440 封面 ≤5 MB | — | 旧 Release `gazedrop-xr-showcase.mp4`（v0.1.0，2.3 MB）抽帧确认含旧 IP 品牌画面，废弃；README 内嵌 7.6 秒实录 user-attachment 为 64842fc 时期素材，如要用需重新抽帧核验并自制封面（R4） |

**一句话简介（粘贴文本，77 字符）：**

```text
PICO Space Pro 上注视控件、捏合确认，即可把照片和文件在头显、Mac 与另一台头显间互传；四符号配对、接收方同意后保存，局域网直连、无账号。
```

**作品简介（粘贴文本，828 字符；首行前缀不可删改）：**

```text
【PICO Space Program 参赛作品】
GazeDrop XR 是为 PICO Space Pro（PICO OS 6 / PICO Spatial SDK 6.3.4）原生打造的空间文件互传工具：在头显、电脑伴侣（Mac/Windows/Linux）与另一台 PICO 头显之间，不经云端、不加好友、不注册账号，直接发送照片、文档和文字摘录。项目以 MIT 开源，仓库 https://github.com/Boulea7/gazedrop-xr。

在头显里怎么用：戴上 PICO Space Pro 并完成系统眼动校准后，用眼睛注视界面控件，控件高亮即表示聚焦，此时捏合手指（或按手柄扳机）即可点击；全程也可用手柄射线与扳机完成。在发送页点「选择文件」，用系统文件选择器挑一张照片或文档并预览；在「附近设备」中选中接收设备，点「与此设备配对」。两端屏幕显示同一组四个原创符号（形状与顺序一致、颜色仅作辅助），核对无误后在发送端点「配对码一致」，再点带接收设备名的发送按钮，传输才开始。

接收方在「收件箱」查看发送设备、文件名、大小与配对码，选择「接受并保存」或「拒绝」；接受的普通文件存入 Downloads/GazeDrop，可用系统文件管理器打开，Mac 伴侣存入 ~/.gazedrop/inbox 并保留待决文件 24 小时。发送页按字节显示进度；送达后接收方校验 SHA-256，保存或拒绝的决定回执到发送页，「传输记录」可随时查看。

还支持：从系统相册或文件管理器「分享 → GazeDrop」直接发送；最多 4 KiB 会话摘录，预览时自动遮盖疑似密钥；同一受信局域网 mDNS 自动发现，或经已授权 USB/无线调试隧道连接电脑伴侣；默认中文、一键切换 English 并记忆。传输采用临时 X25519 配对与 SHA-256 校验，连接前校验私有目标地址；权限仅用于局域网发现传输与主动眼动选设备，不收集任何数据。
```

### 1.4 其他信息

| 表单字段 | 填写内容 | 规格 | 来源 / 说明 |
| --- | --- | --- | --- |
| 联系邮箱 | **〈待用户本人填写：接收审核反馈与平台通知的有效邮箱，≤50 字符〉** | 邮箱格式；页面无红星但提示「请务必填写有效邮箱，作品反馈与平台重要通知均通过该邮箱送达」 | 属用户本人信息，本包不代填（CONSOLE_MAP §3） |
| 审核备注 | 见下方「审核备注（粘贴文本）」 | **976/1000 字符**（不含换行 969） | 按任务要求写清体验路径、对端/网络依赖、无测试账号；并诚实说明单头显可验证范围 |
| 提交须知复选框 | 由用户本人勾选同意《创作者平台用户协议》《创作者平台隐私政策》 | 必勾 | 注意页面两个协议链接文字与 URL 互换是站点笔误（CONSOLE_MAP §1.3），不影响勾选；当前表单**没有**隐私政策 URL 输入项 |

**审核备注（粘贴文本，976 字符）：**

```text
审核员您好，GazeDrop XR 是 PICO Space Pro 原生 Android Spatial 应用（Spatial Compose，单 Application module，由平台按锁定 Commit 云端构建并统一签名），实现头显与电脑伴侣或另一台头显之间同意优先的文件互传。

体验路径（约 5 分钟）：安装后在应用列表打开 GazeDrop，默认中文，顶栏可切 English。
1. 单头显可浏览全部界面：「发送」页点「选择文件」可调出系统文件选择器并预览图片；「收件箱」「传输记录」页签、空状态与语言切换均可操作。
2. 完整传输需要一个接收对端（二选一）：(a) 另一台 PICO Space Pro 安装同一应用并连同一受信 Wi-Fi，两台设备在「附近设备」互相发现；(b) 一台 Mac/Windows/Linux 电脑运行开源网页伴侣：仓库根目录执行 make build-daemon，再 cd web && npm ci && npm run build，然后运行 ./daemon/bin/gazedropd --listen 127.0.0.1:9499 --peer-id my-mac --no-mdns --web-dir "$PWD/web/dist"，浏览器打开 http://127.0.0.1:9499/；头显可经同一局域网发现，或按 README 用 adb reverse 与 renew-usb-peer 脚本走已授权调试隧道。
3. 发送端选文件、选设备、配对，核对两端四符号顺序后点「配对码一致」，再点发送；发送页显示字节进度。接收端在收件箱核对后点「接受并保存」或「拒绝」，发送端随后显示已保存/已拒绝与 SHA-256 核对结果。

环境说明：无需注册账号、无测试账号、无云端服务，传输仅在受信局域网或已授权隧道内点对点进行。若审核环境只有一台头显且无法运行电脑伴侣，可验证全部界面、文件选择与预览流程；完整配对传输建议按上述方式准备一个对端。眼动捏合受佩戴、瞳距或环境光影响时，手柄射线加扳机可完成全部操作。仓库 README.md 与 docs/PROTOCOL.md 含完整构建和协议说明，Android 51 个单测双变体、Go 77 个测试与 Web 测试在 CI 全绿。
```

---

## 2. 素材清单（路径 / 尺寸 / 体积 / 看图核验）

所有规格用 `/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0）实测；9 个合规文件已按上传顺序暂存到仓库外目录
**`/Users/ln/Developer/Personal/_assets/vibelab/gazedrop-xr/`**。
合成脚本留底：`/tmp/gazedrop-asset-check/build_assets.py`（只读源仓库、只写暂存目录；等比缩放 + 浅色品牌渐变补底 + 圆角卡片，绝无黑边；输出全部远小于限额）。
本包制作时已用 Read 逐张看过 1 张海报 + 7 张详情成图与全部关键源图。

| 表单位 | 暂存文件（`_assets/vibelab/gazedrop-xr/` 下） | 尺寸 / 体积（实测） | 仓库源路径 | Read 看图核验结论（2026-12-05 逐张看过成图） |
| --- | --- | --- | --- | --- |
| 作品图标 | `01-icon-1024x1024.png` | 1024×1024 RGBA PNG，53,595 B（0.051 MiB）；限额 1024²、≤4 MB | `/Users/ln/Developer/Personal/gazedrop-xr/android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`（逐字节副本） | 原创「收件槽」：蓝色折角文件正滑入浅蓝槽口，浅蓝白渐变满底；无文字、无第三方 IP、无近黑大面积底、无真人/房间；与 `brand/gazedrop.svg` 同一图形 |
| 宣传海报 | `02-poster-2560x1440.png` | 2560×1440 RGB PNG，496,630 B（0.474 MiB）；限额 16:9、≤5 MB | 合成：新图标 + `docs/media/paired-file-headset.png` 主帧 + 脚本排版 | 「GazeDrop XR」大标题、中文副题、赛事徽章、4 个特性胶囊、github/MIT 页脚均完整无截断；右侧头显发送页卡片清晰；浅蓝品牌底无黑边；无旧 IP 文字/房间隐私 |
| 详情 1 | `03-detail-1-headset-send.png` | 2560×1440 PNG，619,552 B（0.591 MiB） | `gazedrop-xr/docs/media/paired-file-headset.png`（源 2480×1520，620,991 B） | 头显端新版「文件投送」页：梅斯基特沙丘.webp（NPS 公开照片）预览、文件名/大小、更换、附近设备、「与此设备配对」「忘记本机连接」、右上「空间视图/English」完整；白色干净界面，无旧 IP 文字 |
| 详情 2 | `04-detail-2-nearby-devices.png` | 2560×1440 PNG，293,796 B（0.280 MiB） | `_wt/gazedrop/integrate/docs/iterate/shots/01-send-home-zh-1280.png`（源 1280×900） | 「附近的设备」列表：Test Mac Companion 已连接、Demo Mac Peer（Mac）与 Demo PICO Headset（PICO 头显）各带「配对」按钮；页眉为新收件槽图标；无 IP/隐私画面 |
| 详情 3 | `05-detail-3-pairing-symbols.png` | 2560×1440 PNG，294,646 B（0.281 MiB） | `_wt/gazedrop/integrate/docs/iterate/shots/05-pairing-symbols-zh-1280.png`（源 1280×900） | 「核对配对码」页：Demo Mac Peer、说明句、四个彩色原创符号（实心菱形/指令键/空心三角/空心六边形）、「配对码一致」「取消」完整；新图标页眉；无 IP 文字 |
| 详情 4 | `06-detail-4-byte-progress.png` | 2560×1440 PNG，282,301 B（0.269 MiB） | `gazedrop-xr/docs/media/transfer-progress.png`（源 1280×780，62,919 B） | 真实传输进度：Mac 工作台/本机已连接、接收端「头显测试端」、死亡谷沙丘.png 21.3 MB、正在发送 34%、进度条与 7.4 MB/21.3 MB 字节数；与 README 配图说明一致。源页眉小图标为换标前的深色几何印记（非第三方 IP 形象、无 IP 文字），见 R4 |
| 详情 5 | `07-detail-5-consent-inbox.png` | 2560×1440 PNG，529,304 B（0.505 MiB） | `_wt/gazedrop/integrate/docs/iterate/shots/02-inbox-zh-1280.png`（源 1280×1718 长帧） | 左栏 4 条说明（三类请求同箱/配对码随卡/脱敏二次过滤/同意拒绝回执）完整；右卡为收件箱全帧：Agent 上下文包（含分支、文件清单、配对码、保存 Bundle/拒绝）、dune-test-photo.jpg 21.3 MB（SHA-256 已核对、确认保存/拒绝）、文本摘录卡（保存摘录/拒绝）；新图标；无真实账号/会话隐私（夹具数据） |
| 详情 6 | `08-detail-6-delivery-receipt.png` | 2560×1440 PNG，287,862 B（0.275 MiB） | `gazedrop-xr/docs/media/paired-file-companion.png`（源 2464×1054，107,314 B；与 `web/.capture-out/gazedrop-web-activity-9499-1204.png` 同画面） | Mac 网页伴侣「传输记录」：沙丘共享-1204.webp、来自 PICO Space Pro、41.6 KB、已接收、SHA-256 已核对；证明送达+完整性回执闭环；源页眉同为换标前深色小印记，无 IP 文字 |
| 详情 7 | `09-detail-7-flow-steps.png` | 2560×1440 PNG，264,297 B（0.252 MiB） | `gazedrop-xr/docs/media/file-preview-companion.jpg`（源 1908×962 JPG，41,058 B；注意同名近似的 `file-preview-headset.png` 是裁切残帧，**未采用**） | 发送四步步骤条（配对✓→选文件✓→送达 3→接收确认 4）、「对方确认接收后，文件才会保存」、配对码四符号、文件卡 GazeDrop-Landscape-QA.png 2 KB、「更换文件」「发送文件」按钮完整无截断 |

**上传操作映射**：图标 input 选 `01-icon-1024x1024.png`；海报 input 选 `02-poster-2560x1440.png`；详情截图 multiple input 按文件名顺序多选 `03`～`09`（若控件按选择顺序排列，逐张按 03→09 选）。表单接受 jpg/jpeg/png；本批全部为 PNG 且体积远低于上限，无需转 JPG。

**已核验并明确弃用的素材**（避免误传）：

- `android/assets/banner-wide-2560x1440.png`（2560×1440，3.23 MiB，尺寸合规但像素烤字含「GAZEDROP XR · 智子快传」「不戴 Space Pro 的是面壁者…三体人」「面壁者 vs 三体人 · X25519」「歧路司万物扫描 & AI Agent 意念互通」「KIROSHI 局域网光学雷达」「SOPHON 捏合投射舱」「投射三体上下文胶囊」与旧赛博图标）——已 Read 看图确认，**禁止上传**；`android/assets/banner-square-1024x1024.png` 与 Release v0.1.0 同名资产为同一旧品牌批次，一并弃用。
- `docs/media/gazedrop-xr-poster.png`、`gazedrop-xr-locked-poster.png`（1920×1080 旧海报）、`gazedrop-xr-preview.webp`（960×540 旧预览）、Release `gazedrop-xr-showcase.mp4`（2.3 MB，旧 IP 画面）——既有 `../jty-2026/gazedrop-xr.md` 已抽帧/看图确认弃用。
- `docs/media/file-preview-headset.png`（1233×521）是「待发送文件」卡片的裁切帧，底部文件名副行与按钮被裁，不满足「无半截文字」，未进入本包。
- `_wt/gazedrop/integrate/docs/iterate/shots/06-symbol-pool-16-1280.png` 是 16 符号契约规格图（含「Go / Android T16 / Web T17 同一契约」、色值、英文符号名），属开发文档而非商店帧，未采用；`04-inbox-zh-390.png`（780×3782 超长移动帧）未采用；`03-inbox-en-1280.png` 为英文收件箱，本批 7 张已覆盖叙事，留作替换备选。
- 全仓无 `store/` 目录、无 `store/screens/real-*` 真机规范帧；本包详情图为「真实运行截图 + 最新界面夹具帧」的合规合成，非 Space Pro 头显实拍（R4）。

---

## 3. 与 PICO Space Program 2026 的关联（同一提交包的一部分）

- Vibe Lab 作品简介首行 `【PICO Space Program 参赛作品】` 已在本包文案中并脚本校验；Space Program 作品提交表（`https://spaceprogram-cn.picoxr.com/`，`POST /api/submit`）靠**同一 GitHub 仓库链接 + 同一作品名**关联，并要求填写报名时的 11 位手机号（匹配报名记录）。
- 建议 Space Program 侧作品名称与本包完全一致：**`GazeDrop XR 文件互传`**（该表作品名上限 80 字符，本名 16）；GitHub 链接 `https://github.com/Boulea7/gazedrop-xr`；「是否均已提交 Vibe Lab」选「是」（以 Vibe Lab 实际提交成功为准）。
- 时间窗：Space Program 报名与作品提交均 **2026-12-19 09:00（北京时间）截止**；2026-12-05 实测 `GET /api/submit` 返回 `open:true`。Android Spatial 走云端打包校验 + 人工审核，建议尽早提交 Vibe Lab，给「打包失败→看日志→修复→新 Commit 重提」留周期（版本名称更新时需与前序不同，如 `V0.1.1`）。
- Space Program 报名弹窗所需组长真实姓名、手机号、微信、联系邮箱、团队名/人数等均为用户本人信息，不在本包范围；既有全稿 `../jty-2026/gazedrop-xr.md` 已备 2000 字企业/产品简介与金陀螺字段。是否已报名需用户用报名手机号在站点自查（站点无登录态可查）。
- 赛事条款要求第三方素材/代码/模型有合法授权并列明来源：本作品图标/海报/界面为原创脚本与 SVG 生成；测试照片为美国国家公园管理局公开照片（README 已附来源链接）；音频/第三方许可见 `web/public/third-party-LICENSE.txt`、`web/public/lucide-LICENSE.txt` 与 `LICENSE`（MIT）。

---

## 4. 待用户本人补的项与风险项

### 4.1 必须由用户填写 / 确认

1. **联系邮箱**（表单「其他信息」）：填入本人有效邮箱（≤50 字符），接收审核反馈与平台通知。
2. **提交当天 Commit ID 复核与最终选定**：按 §0 口径重新取 SHA、确认已推送且 IP 扫净、云构建口径通过；在 `b716a64…`（主工作树 HEAD）与 `dbc5299…`（推荐的干净集成分支 tip）或布局修复后的新提交之间定稿，替换本文件与表单中的 SHA。
3. **仓库根布局修复决策（R1，最高优先级阻断）**：当前 Gradle 根在 `android/` 子目录，不满足 Vibe Lab「工程根目录就是仓库根目录、根目录 `./gradlew assembleRelease`」的硬要求；需由用户授权 Codex/分区执行其一：(a) 把 `android/` 内容提升到仓库根（`gradlew`、`settings.gradle.kts`、`app/`、`gradle/` 到根，`vibelab.yaml` 移到根并把 `working_dir` 改为 `.`），保留 `web/ daemon/ docs/ brand/` 等子目录（Android 构建不调用 Node，`web/dist` 仅伴侣用）；或 (b) 另建一个只含 Android 工程的根级仓库作为 Vibe Lab 提交仓（此时表单 GitHub 地址与 Space Program 关联链接都要换成新仓，需同步）。修复后本地跑通 `./gradlew assembleRelease` 并推送新 Commit。本包按任务约束未改仓库。
4. **AI 字段真实性确认（R5）**：本包按仓库 `android/vibelab.yaml` 自初始提交的声明推荐 AI IDE=`Antigravity CLI`、模型=`gemini-4-neon-xhigh`；但台账记载「Codex 主会话（代码/构建）」、今日 T14–T48 加固与改名在 `claude/gd-xr-*` 工作树由 Claude Code 执行、本提交包工作流也在 Claude Code 中产出。若用户按「主要生产工具链」口径认为主 IDE 是 Codex 或 Claude Code，应改选预设 **Codex CLI**（模型可自定义 `GPT` 系列 ≤20 字符）或 **Claude Code**（模型自定义 `Claude Haiku/Opus`，17 字符）；单选口径由用户本人负责。
5. **特性标签勾选决策（R3）**：推荐四项（视线/手势/混合现实/手柄）与 `vibelab.yaml` 声明、权限和 README 交互一致；但最终干净提交的 Space Pro 真机端到端验收（T12，AC-01～AC-16 + 30 分钟稳定性）尚待约机执行（`docs/iterate/gazedrop-device-acceptance.md` 结果列空白）。若提交前来不及真机复验眼动捏合，保守只勾 **手柄**（手柄射线+扳机可完成全部流程，审核备注已写明），待真机矩阵通过后在版本更新/信息修改中补标签。
6. **队友**：如需署名填 1–3 个名字（≤20 字符/个）；否则留空。
7. **两处协议勾选与最终「提交审核」点击**：Vibe Lab 协议必勾；Space Program 报名/提交的条款勾选与手机号由用户本人完成；登录、验证码、实名/开发者认证（若提交时强制）由用户操作。
8. **Space Program 侧确认**：用报名手机号在 `spaceprogram-cn.picoxr.com` 提交作品（仓库链接与作品名按 §3）；确认报名状态。

### 4.2 风险与注意事项

- **R1 仓库布局是云端打包的首要阻断（P0）**：规范原文要求工程根即仓库根、根目录执行 `./gradlew assembleRelease` 产出唯一 release APK；本仓 Gradle 根在 `android/`，既有 `vibelab_check.py` 已判 FAIL（根缺 `settings.gradle`）。若直接用现状 SHA 提交，云端打包器很可能在根目录找不到 Gradle wrapper 而失败（Android Spatial 类型先走自动打包校验，失败可在作品详情看日志后修复重提，但会消耗审核周期）。好消息：工具链版本全部合规（wrapper 8.13、AGP 8.13.2、SDK 35、JVM 目标 11、仅 arm64-v8a、PICO SDK 来自公开 Volcengine Maven、无 mavenLocal/私有源、构建不调 Node、无 `local.properties`/密钥入库），布局调整是机械操作。
- **R2 IP 合规与锁定提交（P0，正在收口）**：主工作树 HEAD `b716a64` 的 Android 用户可见字符串仍含旧第三方 IP 品牌（`appTitle="GAZEDROP XR · 智子快传"`、面壁者/三体人标语、`KIROSHI 局域网光学雷达`、`歧路司扫描`、`GazeDropSophonStage` 等，全树 29 文件命中）；若锁这个 SHA，云构建出的 APK 会带旧 IP 文案，直接撞赛事「无侵权内容」准入与平台审核。已推送的 `dbc5299`（PR #2）完成 OptiScan/Relay 改名且全树扫描 0 命中，**应优先锁定该线或其布局修复后的新提交**；同时公开 Release v0.1.0 标题/正文与 GitHub 仓库描述仍含旧词（`gh release view` 实测资产为旧品牌批次），虽不影响 Vibe Lab 构建，但是 Space Program 评审与公开形象风险，建议由用户授权后在提交前更新 Release/仓库描述（属 GitHub 写操作，本任务未执行）。
- **R3 眼动/捏合标签与真机验证缺口**：见 4.1-5。仓库有 12-03 真实头显截图/实拍与 7.6 秒实录（旧品牌版本），但最终 consent-first + 改名提交尚无同版真机验收记录；T12 验收模板与 T10 macOS 伴侣包（`gazedrop-macos-0.1.0-universal.tar.gz`，含 install.sh / GazeDrop Companion.app，隔离回环验证 `PACKAGING VERIFY OK`）已就绪，真机战役待 U8 约机（12-04～12-18 周末）。审核备注已保证手柄等价路径，不影响审核员体验。
- **R4 素材真实性与品牌一致性**：本包 7 张详情图中，03/06/08/09 来自真实运行截图（其中 06/08/09 源页眉是换标前的深色几何印记，是 GazeDrop 自家旧图标而非第三方 IP 图像/文字，且成图标题与正文均为新品牌口径）；04/05/07 是改名集成分支的夹具渲染帧（Web 伴侣 UI、Demo 数据），与云端 APK 的 Android Compose 界面同设计语言、同协议，但不是 Space Pro 头显实拍。若截止前完成 T12 真机截图（建议 2560×1440 或可合成的高分辨率捕获），可用同一脚本替换 `build_assets.py` 源路径重生成 `03`–`09` 后再上传；不替换不影响本次提交合规性。海报与详情成图均为脚本合成，非截图原样，已逐张 Read 核验无截断/黑边/隐私。
- **R5 AI 字段口径**：见 4.1-4。表单 AI 模型为可搜索长列表 + 自定义 ≤20 字符；`gemini-4-neon-xhigh` 为 19 字符可直接自定义；若下拉有同名预设优先选预设（不受长度限制）。
- **R6 审核体验依赖对端/网络（已在审核备注诚实披露）**：GazeDrop 不是纯单机应用——完整收发需要第二个 GazeDrop 对端（另一台头显或电脑伴侣）与同一受信局域网/授权隧道；单头显可浏览全部界面与文件选择/预览。审核备注给了两条对端路径与完整命令，并说明无账号/无测试账号/无云服务。并行分区 T10 已产出 macOS 伴侣打包与五步复现文档（`docs/iterate/gazedrop-review-notes.md`），若在提交前把伴侣包发布到 GitHub Release 或在审核备注中补充下载地址，可进一步降低审核员复现门槛（当前备注给的是源码构建命令；v0.1.0 Release 里的 `gazedropd-v0.1.0-darwin-arm64.tar.gz` 是旧协议/旧品牌版本，不建议指向它）。
- **R7 隐私政策**：仓库基线无 `PRIVACY.md`（`docs/SUBMISSION_READINESS.md:477`），但当前 Vibe Lab 表单**没有**隐私政策 URL 字段（CONSOLE_MAP 实测，只需勾选平台协议），故不阻塞本次表单；应用权限含 INTERNET / ACCESS_NETWORK_STATE / CHANGE_WIFI_MULTICAST_STATE / SPATIAL_DATA / EYE_TRACKING（旧 release APK aapt2 实测），建议分区 E 按 readiness 行动项补中英 PRIVACY.md（局域网 P2P、X25519、SHA-256、落盘位置与 24h 清理、眼动权限用途），供 Space Program 评审与后续商店版本使用。
- **R8 签名与 versionCode**：release 引用 debug 签名配置可构建、仓库无密钥，符合云统一签名路线；平台覆写 versionCode，`V0.1.0` 仅展示。若并行分区 T08 产出正式签名链与 `-Pvibelab.localDebugSigning` 条件开关，以最终提交分支的构建脚本为准；云端统一签名后本地签名形态不影响提交。
- **R9 表单/文档小不一致（以 2026-12-05 页面实测为准）**：内容标签页面上限 5 个（旧指南写 10），本包按 5 个；队友/AI IDE 自定义上限页面为 20 字符（旧技能文档记 10），本包 AI 模型短写 19；图标页面必填且支持 png（旧文档写选填仅 jpg），本包 PNG 合规；`android/vibelab.yaml` 的 tags 键 `vibelab_server_vibe_app_tag_utilities` 与 CLI「恰好 1 个合法预设键」契约有出入且缺 `app.landscape/detail_images` 字段（readiness 检查器 FAIL 项），但**网页表单不读取该 yaml**，这些只影响本地 CLI 校验，不影响网页提交；若改用 PICO CLI 一键上传则需先修 yaml。
- **R10 不要在本流程中做的事**：不要把联系邮箱/手机号/姓名写进仓库或本文件；不要在 gazedrop-xr 仓库内改文件/提交（本包只在 pico-space-pro-kit-claude 文档目录与 `_assets` 暂存目录落盘；素材合成脚本在 `/tmp`）；不要代点提交、不要配置 Deploy Key（公开仓不需要）；不要上传旧 IP 横幅/海报/视频。

---

## 5. 建议的填写顺序（给执行上传的人/Agent）

1. 浏览器打开 `https://developer-cn.picoxr.com/vibelab/myapp/create`（用户已登录 PICO SSO 的默认 Ego 实例 TaskSpace 2 可复用；若用新实例需用户登录）。
2. 填 GitHub 地址 `https://github.com/Boulea7/gazedrop-xr` → 等「仓库可见性」出现 → 选「公开」→ 填 40 位 Commit ID（按 §0/§4.1-2 定稿的 SHA；先按 `dbc5299…711b3` 预填，提交当天复核）。
3. 技术栈 Android Spatial；内容类型 应用；特性标签按 R3 决策勾选（推荐四项，保守只勾手柄）；版本名称 `V0.1.0`；粘贴版本说明（§1.2）。
4. AI IDE 选 `Antigravity CLI`（或按 R5 用户确认改选）；AI 模型搜索/自定义 `gemini-4-neon-xhigh`；队友留空。
5. 作品名称 `GazeDrop XR 文件互传`；一句话简介（77 字）；作品简介（828 字，首行前缀）；内容标签选 `办公效率`、`实用工具` + 自定义 `文件互传`、`局域网快传`、`眼动捏合`。
6. 上传图标 `01`、海报 `02`、详情图 `03`–`09`（路径见 §2 暂存目录）；视频跳过。
7. 填联系邮箱（用户）；粘贴审核备注（976 字）；勾选协议。
8. 全页对照本文件 §1 逐项复核字数与选项；**由用户本人点「提交审核」**（或先「保存草稿」由用户检查后再提交）。
9. 提交后到 `spaceprogram-cn.picoxr.com` 用报名手机号完成作品确认（仓库链接与作品名按 §3）。
10. 若云端打包校验失败：在作品详情看拒绝原因/构建日志，回到仓库修复（优先 R1 布局）、产生新 Commit、推送后用新 SHA「重新提交」，版本名称改为不同值（如 `V0.1.1`），并同步更新本文件 SHA 记录。

---

## 附：本包引用的关键文件

- 表单实测地图：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05，含截图索引）；规范抓取文本 `/tmp/claude-takeover/vibelab/_requirements_doc.txt`、`_publish_guide.txt`
- 应用清单与文案源：`/Users/ln/Developer/Personal/gazedrop-xr/android/vibelab.yaml`（干净集成分支同名文件内容一致，仅 stage id 改名）
- 应用说明与交互/构建事实：`/Users/ln/Developer/Personal/gazedrop-xr/README.md`、`docs/CONTEST_SUBMISSION_KIT.md`、`docs/PROTOCOL.md`、`brand/README.md`
- 工程配置：`/Users/ln/Developer/Personal/gazedrop-xr/android/app/build.gradle.kts`、`android/gradle/libs.versions.toml`、`android/gradle/wrapper/gradle-wrapper.properties`、`.github/workflows/ci.yml`、`scripts/zero-leak-audit.py`
- IP 改名映射与现状：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/IP_RENAME_MAP.md`（§3.2 GazeDrop）、`docs/SUBMISSION_READINESS.md`（GazeDrop 节，约 465–490 行）
- 并行收尾工作：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/iterate/gazedrop-device-acceptance.md`（T12 真机验收模板）、`gazedrop-review-notes.md`（T10 macOS 伴侣复现五步）、`gazedrop-t48-integration.md`；集成分支 `/Users/ln/Developer/Personal/_wt/gazedrop/integrate/docs/iterate/shots/`（01–06 界面帧）
- 既有申报全稿：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/jty-2026/gazedrop-xr.md`（金陀螺奖字段与旧素材核验）
- 合规暂存素材：`/Users/ln/Developer/Personal/_assets/vibelab/gazedrop-xr/`（`01`–`09` 共 9 个文件）；合成脚本 `/tmp/gazedrop-asset-check/build_assets.py`
- 同批 Vibe Lab 包格式参照：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/vibelab/focusspace-xr.md`、`cloudbreath-xr.md`
