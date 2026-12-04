# Vibe Lab 提交包 · NetSight MR（netsight-mr）

> 用途：PICO Vibe Lab「发布新作品」表单（`https://developer-cn.picoxr.com/vibelab/myapp/create`）逐字段填写底稿，同时对应 PICO Space Program 2026 的作品关联要求（作品简介首行前缀 `【PICO Space Program 参赛作品】`）。
> 准备时间：2026-12-05 03:17（CST）。字段规格以 2026-12-05 凌晨对登录态表单的实测地图为准：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（若 `/tmp` 被清理，本文件第 2 节已固化全部字段限制）。
> 数据来源仓库：`/Users/ln/Developer/Personal/netsight-mr`（公开仓 `https://github.com/Boulea7/netsight-mr`，MIT）；干净素材与清单契约来自同一仓库的集成分支工作树 `/Users/ln/Developer/Personal/_wt/netsight/integrate`（分支 `claude/ns-xr-iterate`）。
> 本包撰写过程**未修改 netsight-mr 仓库任何文件**（仅只读检查、运行只读校验与图片合成）；上传用素材副本全部放在仓库外 `/Users/ln/Developer/Personal/_assets/vibelab/netsight-mr/`（生成脚本与报告在其 `_build/` 子目录）。
> 命名口径：全部文案与所选素材**不使用任何第三方作品专有名称**（Kiroshi、ctOS、Cyberpunk 2077、Watch Dogs、三体/智子/面壁者等一律不出现）；产品名统一为原创品牌 **NetSight MR**，视觉为原创青/琥珀准星图标与浅鼠尾草绿面板。仓库历史代码与旧 Release 中的旧主题词属于历史遗留，风险见 §6-R3。

---

## 1. 仓库与版本事实（2026-12-05 实测）

| 事实 | 值 | 核验方式 / 来源 |
| --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/netsight-mr` | `git remote get-url origin`；Python 计 38 字符 |
| 仓库可见性 | **公开** | `gh repo view Boulea7/netsight-mr --json defaultBranchRef,visibility,pushedAt` → `visibility: PUBLIC`，默认分支 `main`，`pushedAt 2026-12-04T18:12:12Z` |
| 任务指定主检出 | `/Users/ln/Developer/Personal/netsight-mr`，分支 `feat/paired-computer-panel` | `git branch --show-current` |
| 主检出当前 HEAD（`git rev-parse HEAD`） | `adb0135e92165a7d0460199c0c6b21eb47ff6bea` | 提交「Show Wi-Fi association when the app has no default route」（v0.3.2 面板/网络诊断线最新 3 个提交之一） |
| 远端分支拓扑（重要） | `origin/main` = `67267ef12a5e2be0d7f77d8125a53719ba798502`（v0.2.0 旧品牌主线）；`origin/feat/paired-computer-panel` = `c0b3339cde3754e792aab252f9dd496b7291354d`（本地 feat 头 `adb0135` 领先其 3 个提交，该分支 ref 未推）；**`origin/claude/ns-xr-iterate` = `66213309209f1e58742a0b166273217a9ee7138d`，与本地集成分支头一致且已推送** | `git ls-remote origin`、`git rev-parse origin/*`、`git merge-base --is-ancestor adb0135 6621330` → 是。`adb0135` 是已推送 `6621330` 的祖先，故该 SHA 在 GitHub 上可被云端构建拉取 |
| **建议表单填写的 Commit ID** | **`66213309209f1e58742a0b166273217a9ee7138d`**（集成分支头） | 它包含 `adb0135` 全部 v0.3.2 面板提交，且额外包含：T08 旧 IP 词清理（`android/app/src` 与 `android/vibelab.yaml` 核心词命中 **0**，对比 `adb0135` 的 14 文件/69 命中）、T12 Vibe Lab 清单契约修复（参赛前缀、Claude Code、0.3.2 notes、素材路径）、T10 双语 `PRIVACY.md`、T11 条件签名开关（默认不挂签名，产出 unsigned APK 供平台统一签名）、T28 干净商店素材。**最终提交日必须按 §6-R1 重新定版并更新 SHA** |
| 包名 applicationId（首次提交后不可改） | `dev.netsight.mr` | `android/app/build.gradle.kts:13`；非模板默认值；启动组件 `dev.netsight.mr/.platform.LaunchActivity`（README  Quick Start） |
| 版本名称 / versionCode | `0.3.2` / `5`（versionCode 由 Vibe Lab 平台覆写，创作者填的版本名仅展示） | `android/app/build.gradle.kts:16-17`；集成分支 `android/vibelab.yaml` `version.name: "0.3.2"` |
| 技术栈 | **Android Spatial**（Kotlin 2.1.20 + Jetpack Compose + PICO Spatial SDK `com.pico.spatial:bom:6.3.4` Spatial Compose） | `android/gradle/libs.versions.toml`；`android/vibelab.yaml` `build.tech_stack: android_spatial` |
| 云构建合规口径 | Gradle wrapper **8.13**、AGP **8.13.2**、compileSdk/targetSdk **35**、minSdk **32**、JDK 17 云端；仅 `arm64-v8a`；`useLegacyPackaging=false`、16 KB ELF 对齐（CI 校验）；依赖仅公开 Maven（google/mavenCentral/gradlePluginPortal + `artifact.bytedance.com/repository/Volcengine`）；无 mavenLocal、无 Node 构建步骤、无 `local.properties`/密钥入仓 | `android/gradle/wrapper/gradle-wrapper.properties`、`android/app/build.gradle.kts`、`.github/workflows/ci.yml`；集成分支 T12 检查器 PASS 18/WARN 1/FAIL 4（4 FAIL 当时仅为 T33 真机详情图缺口） |
| 签名 | 集成分支 release 默认**不挂签名**（`-Pvibelab.localDebugSigning=true` 才用 debug 签名侧载）；主检出 `adb0135` 的 release 无条件引用 `signingConfigs.debug`（无 keystore 时 Gradle 自动用 debug keystore，构建可成功）。两种口径都满足官方「不要配置 release 签名；若保留，签名文件不存在时也必须能构建」；APK 最终由平台统一签名 | `android/app/build.gradle.kts:40-50`（两分支对比）；CONSOLE_MAP §1.4 |
| 权限 / 隐私 | `AndroidManifest.xml` 仅 `INTERNET`、`ACCESS_NETWORK_STATE`、`ACCESS_WIFI_STATE`；**无位置、相机、麦克风权限**；无统计/广告/崩溃 SDK；不使用头显相机/麦克风 | `android/app/src/main/AndroidManifest.xml:3-5`；`PRIVACY.md`（集成分支，含 `<operator-entity>`/`<contact-email>` 占位待用户填） |
| AI IDE（表单单选） | **Claude Code**（页面预设项原值，不要选「其他」） | 集成分支 `android/vibelab.yaml:73` `ai_tool: "Claude Code"`（注释声明为该 iterate 分支真实多代理生产工具链，与同队其余 Boulea7 仓 manifest 一致）；本提交包即由 Claude Code 工作流产出。主检出旧 `android/vibelab.yaml` 仍写 `Antigravity`/`gemini-4-neon-xhigh`，已被集成分支 T12 更正 |
| 主要 AI 模型（单选/自定义 ≤20 字符） | 自定义输入 **`Claude Haiku/Opus`**（17 字符）；或登录后在下拉搜索框搜 `Claude` 选最接近的预设 | 集成分支 yaml 原值 `Claude（haiku/sonnet/opus 多代理混合）` 超网页自定义 20 字符上限，不能原样粘贴；团队口径：Haiku 主力扇出、Sonnet 限流、Opus 用于关键步骤与终审 |
| 队友（选填，最多 3 人、每名 ≤20 字符） | **留空**（个人开源作品 Boulea7；两分支 yaml 均 `teammates: []`） | `android/vibelab.yaml`；若用户有队友由本人在表单添加纯文本姓名 |
| 内容类型 | **应用**（非游戏） | yaml `category: application`；产品为工具/效率面板 |
| 特性标签（多选 ≥1） | 建议勾 **`视线追踪` `手势追踪` `手柄` `混合现实`** 4 项；保守口径见 §6-R4 | 页面选项原文与 checker `enums.features` 一致：体感追踪/手势追踪/视线追踪/表情模拟/Avatar/混合现实/混合现实捕捉/手柄/不支持上述任何特性；yaml `features: [hand_tracking, mixed_reality, controller_support]`，眼动为 PICO Spatial 标准输入链 |
| 联系邮箱 | **【待用户本人填写】**（无红星但提示务必有效，≤50 字符邮箱格式，接收审核与平台通知） | CONSOLE_MAP §1.3；`PRIVACY.md` 两处 `<contact-email>` 占位同待填 |
| 详情视频 | **不上传**（选填）。仓内 `netsight-mr-v0.2.0-showcase.mp4` 与 `pico-private-notes/netsight-fix/` 副本是改名前旧主题品牌画面，按 IP 清理要求不使用；v0.3 干净展示片尚未产出 | 全仓视频盘点；`docs/CONTEST_SUBMISSION_KIT.md` 素材清单 |

---

## 2. Vibe Lab 新建作品表单 · 字段总表

表单为单页长表单，右侧锚点：目标发布地区 / 作品基本信息 / 素材物料 / 其他信息 / 提交须知。下列「填写内容」列即填写值；长文案可粘贴全文在 §3。字数均用 `/tmp/lamp-assets-venv/bin/python -I` 以 `len()` 实测（文案均为 BMP 字符，Python 长度与浏览器 JS 字符串长度一致）。

| # | 表单字段（必填） | 填写内容 | 字数 / 规格自检 | 来源文件 |
| --- | --- | --- | --- | --- |
| 1 | 目标发布地区 | 中国大陆地区（页面固定，不可选） | — | CONSOLE_MAP §1.3 |
| 2 | GitHub 仓库地址（必填，发布后不可改） | `https://github.com/Boulea7/netsight-mr` | 38 字符；格式 `https://github.com/{用户}/{仓库}` | `git remote get-url origin`；yaml `build.repo_url` |
| 3 | 仓库可见性（输入合法地址后出现） | **公开** | `gh repo view` → PUBLIC；选私有须本人完成 Deploy Key，本包不需要 | CONSOLE_MAP §1.3/§1.4 |
| 4 | GitHub Commit ID（必填，40 位十六进制） | 推荐填 `66213309209f1e58742a0b166273217a9ee7138d`；备料时主检出 HEAD 为 `adb0135e92165a7d0460199c0c6b21eb47ff6bea`。**提交当天按 §6-R1 用最终定版分支重新 `git rev-parse HEAD` 覆盖** | 两个 SHA 均 40 位 hex；`6621330` 已推送且含 `adb0135` | `git rev-parse HEAD`（2026-12-05 03:0x）；`git ls-remote` |
| 5 | 技术栈（必填单选） | **Android Spatial** | 页面预设原值；不需要「其他」 | CONSOLE_MAP §1.3；yaml |
| 6 | 内容类型（必填单选） | **应用** | 选项：应用 / 游戏 | yaml `category: application` |
| 7 | 特性标签（必填多选，≥1） | 勾选 **`视线追踪`、`手势追踪`、`手柄`、`混合现实`**；若提交前来不及真机验证眼动/捏合，按 §6-R4 保守只勾 **`手柄`** | 4 项 ≥1 ✓；不可与「不支持上述任何特性」同选 | yaml `features`；`ComputerPanel.kt` 标准 Compose 点击 + PICO Spatial 输入链 |
| 8 | 版本名称（必填 ≤50 字符） | `0.3.2` | 5 字符 ✓；平台只作展示，versionCode 被覆写 | `app/build.gradle.kts:17` |
| 9 | 版本说明（必填 ≤1000 字符） | 见 **§3-F1** | **671 字符** ✓ | 据集成分支 yaml `version.notes`（549 字符英文）与 README v0.3 事实重写为中文 |
| 10 | AI IDE（必填单选） | **Claude Code** | 页面预设项原值（下拉含 Claude Code / Codex CLI / Cursor / Trae CLI 等） | 集成分支 `android/vibelab.yaml:73` |
| 11 | 主要 AI 模型（必填，可搜索/自定义 ≤20） | 自定义输入 **`Claude Haiku/Opus`**；或下拉搜 `Claude` 选实际预设 | **17 字符** ✓（≤20） | yaml `ai_model` 原 25 字符值超限，缩短；真实性由用户确认（§5-4） |
| 12 | 队友（选填） | 不填 | 最多 3 人、每名 ≤20 字符、不可重名；纯文本不绑定账号 | yaml `teammates: []` |
| 13 | 作品名称（必填 ≤50 字符） | `NetSight MR` | 11 字符 ✓；须与 Space Program 官网作品提交的作品名一致 | yaml `app.name`；应用 `app_name` 资源 |
| 14 | 一句话简介（必填 ≤80 字符） | 见 **§3-F2** | **71 字符** ✓ | 新拟，含眼动+捏合操作路径与核心功能 |
| 15 | 作品简介（必填富文本 ≤1000，首行必须是参赛前缀） | 见 **§3-F3**（首行 `【PICO Space Program 参赛作品】`） | **785 字符** ✓（含换行） | 据 T30 `docs/STORE_SUBMISSION_PACK.md` §2.3 中文完整描述改写，补眼动捏合用法 |
| 16 | 内容标签（必填，页面最多 5 个、单个 ≤10 字符） | 字典选 **`办公效率`**、**`实用工具`**；自定义加 **`电脑监控`**、**`系统指标`**、**`局域网`**（共 5 个） | 每个 3–4 字符 ✓；总数 5 = 页面上限 | CONSOLE_MAP §1.3 字典；T30 §2.5 关键词 |
| 17 | 作品图标（必填，jpg/jpeg/png，1:1，1024×1024，≤4MB） | 上传 `…/_assets/vibelab/netsight-mr/01-icon-1024x1024.png`（首选）；若控件只收 JPG 用同目录 `01-icon-1024x1024.jpg` | PNG 1024×1024、641,633 B（626.6 KiB）✓；JPG 143,750 B ✓ | 源 `android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`（R1001 1024 主图，sha256 前缀 `5670c65f…`，与 `docs/STORE_ASSETS_MANIFEST.md` 记录一致） |
| 18 | 宣传海报（必填，仅横版 16:9，2560×1440，≤5MB） | 上传 `…/02-poster-2560x1440.jpg` | 2560×1440 JPEG、211,772 B（206.8 KiB）✓（表单目标线 ≤2MB 也满足） | 集成分支 `android/assets/store/landscape-2560x1440.jpg`（T28 合成，sha256 `42d2d119…eefc`） |
| 19 | 详情页视频（选填，最多 3 组；mp4 ≤500MB + 2560×1440 封面） | 不上传 | — | 无合规 v0.3 干净视频；旧 v0.2 展示片含旧品牌烤字，弃用 |
| 20 | 详情页截图（必填 1–7 张，2560×1440，单张 ≤5MB） | 按文件名序号选 `03-detail-1` → `09-detail-7` 共 **7 张** | 均 2560×1440 JPEG、149,469–187,099 B（≤183 KiB）✓ | 本包用 `/tmp/netsight-vibelab-build/make_details.py` 合成到暂存目录，来源与核验见 §4 |
| 21 | 联系邮箱（无星号但务必有效，≤50，邮箱格式） | **【待用户本人填写】** | — | CONSOLE_MAP §1.3；属用户本人信息，本包不含任何邮箱 |
| 22 | 审核备注（选填 ≤1000，写给审核员） | 见 **§3-F4**（体验路径、电脑伴侣依赖、无测试账号、网络诊断免伴侣、构建与素材口径） | **865 字符** ✓ | 据 T30 §4 审核备注中文化精简 |
| 23 | 提交须知复选框 | 由用户本人阅读后勾选「同意发布至 Vibe Lab，并遵守《创作者平台用户协议》和《创作者平台隐私政策》」 | 必勾 | CONSOLE_MAP §1.5；注意页面两个协议链接互换是站点笔误，以协议名称为准 |

---

## 3. 可直接粘贴的长文案（字数已用 Python 实测）

### F1 · 版本说明（表单字段 9，上限 1000；实测 671 字符）

```text
NetSight MR 0.3.2 参赛版本，为 PICO Space Pro（PICO OS 6）原生打造的配对电脑空间监控小窗（Kotlin + PICO Spatial Compose 6.3.4，MIT 开源）。
- 打开应用即恢复已有配对，在浅色森林绿空间窗口显示已配对电脑的处理器、内存、可用 GPU 读数，每 5 秒读取一次；百分比保留伴侣上报的一位小数，内存以 GiB 显示。
- 「最近采样」保留本次连接最近 12 次记录，最新在上，含 HH:mm:ss 时间与细进度条；断线时保留上次读数与更新时间，缺测传感器明确显示「暂无读数」，不伪造数据。
- 连接方式：电脑运行开源 NetSight 伴侣 netdeck-bridge，经 USB adb 反向、SSH 反向隧道或同一局域网连接；首屏可选「连接此电脑」走本机通道，或「使用配对码」输入伴侣地址与六位码，字段即时校验。
- 「头显网络诊断」沿 Android 默认网络检测 PICO 国区商店 HTTPS 应答与 PICO 互联下载服务 1 MiB 样本，报告系统 VPN/网络、Wi-Fi 关联协商速率与 Wi-Fi 7 多链路逐链信息；无需电脑、位置权限或登录。
- 支持简体中文/English 即时切换；视线注视按钮高亮后捏合即可操作，也支持手柄射线扳机与系统返回；配对令牌 AES256-GCM 加密存储，新伴侣仅授予只读 host:read 权限。
- 无云服务、无账号、无广告与分析 SDK，不使用头显相机/麦克风；数据只在头显、你的电脑与局域网之间。
```

### F2 · 一句话简介（表单字段 14，上限 80；实测 71 字符）

```text
注视按钮、捏合操作：在 PICO Space Pro 空间小窗查看配对电脑 CPU、内存、GPU 实时读数，支持最近 12 次采样与中英双语。
```

### F3 · 作品简介（表单字段 15，上限 1000；实测 785 字符；**首行前缀一字不能改**）

```text
【PICO Space Program 参赛作品】
NetSight MR 把你的电脑指标放进 PICO Space Pro 的共享空间：一个安静的浅色森林绿小窗，实时显示已配对电脑的处理器、内存和可用 GPU 读数。戴上头显，视线注视窗口中的按钮，出现高亮后捏合手指即可点击；也可以用手柄射线瞄准、扣扳机操作。
怎么用：
1. 在 Windows/macOS/Linux 电脑上运行开源的 NetSight 伴侣 netdeck-bridge（默认 127.0.0.1:9477）；
2. 用 USB（adb reverse）、SSH 反向隧道或同一局域网把电脑与头显连起来；
3. 在应用首屏选「连接此电脑」走本机通道，或选「使用配对码」输入伴侣地址和电脑显示的六位码。
配对成功后，首页每 5 秒刷新三项指标，百分比保留伴侣提供的一位小数，内存以 GiB 显示；「最近采样」保存本次连接最近 12 次记录，可按时间比较 CPU、内存、GPU。断线时窗口保留上次读数和更新时间，恢复后继续记录；传感器没有数据时显示「暂无读数」，绝不伪造 0 或 100。
应用还内置「头显网络诊断」：不需要电脑或账号，沿系统默认网络检测 PICO 国区商店的 HTTPS 应答和 PICO 互联下载服务的 1 MiB 下载样本，并列出系统报告的 VPN/网络、Wi-Fi 协商速率与 Wi-Fi 7 各链路信道和速率。
隐私与安全：没有云服务、没有账号、没有广告或数据分析 SDK，不使用头显相机和麦克风；配对令牌用 Android AES256-GCM 加密保存，新伴侣只获得只读 host:read 权限，数据只在你的头显、电脑和局域网之间流动。界面支持简体中文与 English。代码 MIT 开源：https://github.com/Boulea7/netsight-mr
```

粘贴提示：富文本编辑器支持 H1–H3/加粗/列表/链接/代码块；上面的编号行与 `-` 语义可直接保留纯文本（785 < 1000），URL 选中后点「链接」或直接粘贴自动识别。首行前缀是 Space Program 把 Vibe Lab 作品与参赛提交按仓库链接+作品名+前缀关联的依据（CONSOLE_MAP §2.3）。

### F4 · 审核备注（表单字段 22，上限 1000；实测 865 字符）

```text
审核员您好，NetSight MR 是 PICO Space Pro / PICO OS 6 上的配对电脑只读监控应用（Android Spatial，Kotlin + PICO Spatial Compose 6.3.4，MIT 开源；APK 由平台按所填 Commit 云端构建并统一签名）。
体验方式（核心功能需要一台电脑伴侣，无测试账号）：
1. 在 Windows/macOS/Linux 电脑运行仓库 bridge/ 下的 netdeck-bridge（Go，或用 Release 二进制）：go run ./cmd/netdeck-bridge -listen 127.0.0.1:9477 -discovery=false -mdns=false，启动日志会显示六位配对码；
2. 用 USB 执行 adb reverse tcp:9477 tcp:9477（推荐），或 ssh -N -R 9477:127.0.0.1:9477 <电脑别名>，或让桥接监听局域网后在应用内填电脑地址；
3. 头显打开 NetSight MR，首屏选「连接此电脑」（环回通道一键配对）或「使用配对码」输入地址与六位码；首页即显示 CPU/内存/GPU，「最近采样」查看最近 12 条。
操作：视线注视按钮高亮后捏合点击，或手柄射线加扳机；顶部可切 English；设置内可更换或解除配对。
无需电脑也可体验：从配对页或首页进入「头显网络诊断」点「开始检测」，会检测 PICO 商店 HTTPS 应答与 1 MiB 下载速度并显示 Wi-Fi 链路信息，不记录网络名称与流量。
隐私：仅申请 INTERNET、网络状态与 Wi-Fi 状态权限；无账号、无云、无广告/统计 SDK，不调用相机麦克风。仓库本地 ./gradlew assembleRelease 可构建，Go -race 测试、Web 测试与 Android 单测/lint 在 CI 通过。详情图由仓库真实面板画面与生产界面渲染合成，其中主机名与时间为测试夹具数据。
```

---

## 4. 素材清单与视觉核验

### 4.1 上传用文件（暂存目录 `/Users/ln/Developer/Personal/_assets/vibelab/netsight-mr/`，2026-12-05 03:06 用 `/tmp/lamp-assets-venv/bin/python -I` + Pillow 实测，全部 PASS）

| 表单项 | 上传暂存路径（绝对路径前缀 `/Users/ln/Developer/Personal/_assets/vibelab/netsight-mr/`） | 仓库源路径 | 尺寸 / 格式 | 体积（字节 / KiB） | 平台规格 | 结论 |
| --- | --- | --- | --- | --- | --- | --- |
| 作品图标（首选） | `01-icon-1024x1024.png` | `/Users/ln/Developer/Personal/netsight-mr/android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`（逐字节副本，sha256 前缀 `5670c65fe971`） | 1024×1024 PNG | 641,633 / 626.6 | 1:1 1024²，png/jpg ≤4MB | PASS |
| 作品图标（JPG 备选） | `01-icon-1024x1024.jpg` | `/Users/ln/Developer/Personal/_wt/netsight/integrate/android/assets/store/icon-1024.jpg`（T28 由同一 R1001  artwork 转码，sha256 `eb8b984a9800c736…41adc31c`，与 `docs/STORE_ASSETS_MANIFEST.md` 一致） | 1024×1024 JPEG | 143,750 / 140.4 | 同上 | PASS |
| 横版宣传海报 | `02-poster-2560x1440.jpg` | `/Users/ln/Developer/Personal/_wt/netsight/integrate/android/assets/store/landscape-2560x1440.jpg`（T28 合成，sha256 `42d2d1193ceb68fc…99eefc`） | 2560×1440 JPEG | 211,772 / 206.8 | 16:9 2560×1440，≤5MB（表单线 ≤2MB） | PASS |
| 详情图 1 连接首屏（真机） | `03-detail-1-connect-real-2560x1440.jpg` | `/Users/ln/Developer/Personal/netsight-mr/docs/media/paired-computer-headset.webp`（真机脱敏捕获，透明角 flatten 到卡片底色） | 2560×1440 JPEG | 149,469 / 146.0 | 2560×1440，≤5MB | PASS |
| 详情图 2 六位配对码 | `04-detail-2-pair-code-2560x1440.jpg` | `/Users/ln/Developer/Personal/_wt/netsight/integrate/docs/iterate/shots/panel-hints-valid-zh-940.png`（Web 生产面板夹具渲染） | 2560×1440 JPEG | 187,099 / 182.7 | 同上 | PASS |
| 详情图 3 已连接首页 | `05-detail-3-home-2560x1440.jpg` | `…/docs/iterate/shots/panel-home-zh-940.png` | 2560×1440 JPEG | 170,867 / 166.9 | 同上 | PASS |
| 详情图 4 系统状态（真机条带） | `06-detail-4-metrics-real-2560x1440.jpg` | `/Users/ln/Developer/Personal/netsight-mr/docs/media/host-metrics-headset.webp`（真机三指标条带；裁掉底部一行残片） | 2560×1440 JPEG | 176,672 / 172.5 | 同上 | PASS |
| 详情图 5 最近采样表 | `07-detail-5-history-2560x1440.jpg` | `…/docs/iterate/shots/panel-history-zh-940.png` | 2560×1440 JPEG | 164,870 / 161.0 | 同上 | PASS |
| 详情图 6 真实采样/缺测 | `08-detail-6-real-samples-2560x1440.jpg` | `/Users/ln/Developer/Personal/netsight-mr/docs/media/windows-recent-samples.webp`（真实 Windows 伴侣采样回放条带） | 2560×1440 JPEG | 186,708 / 182.3 | 同上 | PASS |
| 详情图 7 断线重试 | `09-detail-7-offline-2560x1440.jpg` | `…/docs/iterate/shots/panel-offline-zh-940.png` | 2560×1440 JPEG | 169,301 / 165.3 | 同上 | PASS |

完整 SHA-256 与生成参数见 `/Users/ln/Developer/Personal/_assets/vibelab/netsight-mr/_build/asset-report.json`；联系表（8 张主图缩略 + 文件名）在同目录 `contact-sheet.jpg`；可复跑脚本 `_build/make_details.py`（Pillow + 随仓 OFL Noto Sans SC 可变字体，色板取自 `web/src/styles/computer.css` 深森林绿 `#355a45`/鼠尾草渐变，与 T28 `scripts/make_store_assets.py` 同一设计系统）。上传详情截图时在多文件选择框按 `03-detail-1` → `09-detail-7` 顺序选择，叙事顺序为：连接首屏（真机）→ 配对码表单 → 已连接首页 → 真机三指标 → 最近 12 次表 → 真实采样缺测 → 断线重试。

### 4.2 逐张人工看图核验（源图全部 Read 查看；合成后查看联系表 + 03/04 全尺寸复验）

核验口径：无旧第三方 IP 文字、无近黑大面积底、无半截文字、无真实房间与他人隐私画面。结论：

- **图标**：NetSight 原创准星菱形（白色菱形框 + 青色圆环 + 琥珀圆心与扫描弧 + 青色四角取景框 + 深蓝网格底），无任何文字、无第三方标识；深蓝是品牌色满版图标底，不是黑边/letterbox；与 APK 启动器图标、`docs/APP_ICON.md` 记录的 v0.1 原始 artwork 一致。
- **海报 `02`**：浅鼠尾草渐变底（无黑边），左上图标 + 「NetSight MR」+ 深绿徽章「PICO Space Pro · PICO OS 6」，主标题「在 PICO 空间小窗中查看配对电脑实时指标」、英文副题、三枚特性胶囊（CPU·内存·GPU 实时读数 / 最近 12 次采样·伴侣精度 / 中英双语·数据不出局域网）、底部「开源 MIT · 无账号 · 无广告 · 无云服务」；右侧为真实连接页与系统状态卡合成，所有文字完整无裁切；无旧 IP 名。
- **D1 连接首屏**：真机捕获的当前 v0.3 连接页——NetSight 顶栏、连接设置、English、「连接电脑」标题与说明、深绿「连接此电脑」CTA、「使用配对码」「取消」；源 WebP 的透明圆角角已 flatten 到浅色卡片底，合成卡带圆角与柔和阴影，无黑边、无旧品牌字、无房间/人物。
- **D2 配对码**：配对表单完整——伴侣地址 `pc.example:9477`（IANA 文档保留域名，非真实主机）、示例说明含 `127.0.0.1:9477`、六位码 6 圆点与聚焦绿框、`6/6`、「配对并连接」「使用已连接的电脑」、三步引导与「如何连接」；无半截文字。
- **D3 已连接首页**：夹具主机名 `Fixture Office PC` / `Fixture Laptop 14 · Windows · x64`（脚本注入的虚构数据，非真实设备）、「已连接」「上次更新 20:26:08」、处理器 7.4% / 内存 59.4%（已用 18.9 GiB 共 31.8 GiB）/ 图形处理器 12% 与进度条；文字完整。
- **D4 真机系统状态**：「系统状态 / 处理器 43% / 内存 62% / 图形处理器 0%」与分段进度条清晰；源条带底部被裁切的下一行残片已在合成前裁掉，无半截文字。
- **D5 最近采样表**：标题「最近采样」、说明「保留本次连接最近 12 次记录，最新的在上方。」、表头读取时间/处理器/内存/图形处理器与 3 行夹具样本（20:26:23/18/13）完整，右上「返回系统状态」完整。
- **D6 真实采样条带**：真实 Windows 伴侣回放的三行采样（01:02:04 等；CPU 5%/5%/7%、内存 59%、GPU 列「暂无读数」），如实展示缺测态；无个人信息。
- **D7 断线态**：「我的电脑 / 连接中断」状态点、浅红诊断卡（标题 + 具体下一步文案 + 深绿「重试」按钮）、下方「最近采样」标题；卡片文字完整，背景为浅暖红而非近黑。
- 全部 7 张详情图均为 2560×1440 精确画布、浅色品牌底 + 品牌色补边/留白，**没有任何黑边或拉伸变形**；合成标题/提示文字由 Noto Sans SC 渲染，无乱码。

### 4.3 素材证据边界（如实记录）

- D1、D4、D6 的源是仓库 `docs/media/` 中已脱敏的**真机/真实伴侣捕获**（README 与 T28 台账均标注来源；T28 曾对海报合成源做 macOS Vision OCR，人名/设备名/序列号/IP/第三方品牌词 0 命中），但原始尺寸不是 2560×1440，本包按任务要求等比放大并加品牌画布与说明文字制成合规详情帧。
- D2、D3、D5、D7 的源是集成分支 `docs/iterate/shots/` 中**无头 Chromium 对 Web 生产面板构建的夹具渲染**（`scripts/iterate_panel_shots.mjs`，sessionStorage 注入 `fixture-session`，`/api/v1/host` 由脚本路由返回虚构主机；该目录 README 明确「不是 PICO 真机截图，不得冒充真机素材」）。它们与 Android 原生 ComputerPanel 共用同一套文案、色板与状态机（真机 D1/D4 可对照），但证据级别低于真机截图；F4 审核备注末句已向审核员说明合成与夹具性质。
- 团队 F 区 T33 原计划在 PICO Space Pro + Windows 验收窗口拍摄 3–7 张原生 2560×1440 真机详情图（`android/assets/store/detail-home/history/settings-2560x1440.jpg`，台账状态 `pending-t33`）；截至本包准备时全盘未找到这些文件（今晚 02:16–02:34 的真机冒烟覆盖了同队其余 15 个应用，不含 netsight）。若提交前能补拍，建议优先替换 D3/D5（首页与采样表），见 §6-R4。

### 4.4 弃用素材（本包一律不选、不上传）

- `android/assets/banner-wide-2560x1440.png`（2560×1440，3,392,877 B）与 `banner-square-1024x1024.png`：T28 台账确认是改名前资产，画面烤入旧主题品牌像素（Kiroshi/ctOS 风格标题），T09 已在集成分支移除引用；主检出仍在仓但不使用。
- `docs/media/optics-hud.png`（1920×1080）、`docs/media/onboarding-stage0.png`（1920×1080）、`docs/media/preview.webp`（960×540）、`/tmp/claude-takeover/pr-media/Boulea7_netsight-mr_1/legacy-preview.png`、GitHub Release `v0.2.0` 的 banner 与 `netsight-mr-v0.2.0-showcase.mp4`（`/Users/ln/Developer/Personal/pico-private-notes/netsight-fix/` 有副本）：均为旧 IP 主题画面/视频，不选。
- `docs/media/windows-samples-decimal.webp`（348×440）、`docs/media/host-metrics-headset.webp` 原条带高度 347px、`windows-recent-samples.webp` 原高 388px：尺寸不达 2560×1440，已通过 §4.1 的合成帧合规使用，不直接上传。
- `/tmp/claude-takeover/mm-review/shot-*.png`（1280×720）经内容核对属于 meme-museum 验收，不是 NetSight 素材。

---

## 5. 待用户本人补 / 确认的项

1. **联系邮箱（字段 21）**：由用户本人填写可稳定收信的邮箱（≤50 字符）；该邮箱接收审核结果与平台通知。`PRIVACY.md`（集成分支）的 `<operator-entity>`、`<contact-email>` 占位也需在上架主体确定后替换；Vibe Lab 表单本身**没有**隐私政策 URL 字段，不需要在本表单填。
2. **两处协议勾选**：Vibe Lab 提交须知的《创作者平台用户协议》《创作者平台隐私政策》复选框必须用户本人阅读后勾选；Space Program 报名表/作品表的《参赛条款》《隐私政策》与手机号匹配是另一个站点（`spaceprogram-cn.picoxr.com`）的独立写操作，需用户提供报名手机号并本人提交（截止 2026-12-19 09:00 CST）。
3. **Commit / 仓库定版（§6-R1/R2）**：确认最终提交用哪个分支与 SHA；若按官方「工程根目录就是仓库根目录」要求需要把 `android/` 提升为独立提交仓库或做根 Gradle 结构，需先完成结构决策与一次云端/CLI 构建验证，再回填字段 2/4。
4. **AI 字段真实性**：确认本作品实际主要由 Claude Code + Claude 系列模型完成（本包按仓库集成分支 manifest 与团队同口径填写 `Claude Code` / `Claude Haiku/Opus`）；若 Codex CLI 或 GPT 系列模型实质性参与且应作为「主要 AI 模型」，按页面单选口径改选最主要一项（AI IDE 预设中也有 `Codex CLI`）。
5. **特性标签口径**：确认是否已在 PICO Space Pro 真机验证眼动注视+捏合操作面板；未验证则按 §6-R4 保守勾选。
6. **队友（字段 12，选填）**：如有队友，由本人添加最多 3 个纯文本姓名（每名 ≤20 字符、不重名）；团队人数与组长信息属于 Space Program 报名表，不在本表单。
7. **素材授权确认**：本包素材均为本仓库自绘/自有界面截图与 OFL 字体合成，MIT 许可；上传前由用户按参赛条款「第三方素材、代码库、模型须有合法授权并在提交材料中列明来源」做最终确认。
8. **提交动作本身**：本任务只备料，未打开/填写/提交任何 Vibe Lab 表单，未上传文件；所有「提交审核 / 保存草稿 / 勾选协议」动作由用户本人或其明确授权的执行会话完成。

---

## 6. 风险项与提交前检查

- **R1 · Commit 定版与远端拓扑（高）**：任务指定的主检出 HEAD `adb0135` 在本地 `feat/paired-computer-panel` 分支上领先其远端 ref 3 个提交（该分支 ref 停在 `c0b3339`），但 `adb0135` 已随已推送的 `origin/claude/ns-xr-iterate`（`6621330`）存在于 GitHub，云端按 SHA 可拉取。本包文案/素材/清单与 `6621330` 同代且该提交 Android 树已无旧 IP 词，**建议表单填 `66213309209f1e58742a0b166273217a9ee7138d`**；若用户决定先把集成分支合入 `main` 或另建提交仓库，提交当天必须在最终仓库执行 `git rev-parse HEAD` 取新 40 位 SHA 并核对 `git ls-remote`/GitHub 页面可见。平台审核与构建锁定该 commit，每次更新要新 commit 并重新审核。
- **R2 · 仓库结构与云端构建根目录（最高，可能直接导致云打包失败）**：官方《Vibe Lab 作品创作与发布规范》明确「一个仓库只放一个应用，**工程根目录就是仓库根目录**」「工程根目录执行 `./gradlew assembleRelease` 能产出唯一一个 release APK」（`/tmp/claude-takeover/cloudcheck/pico-requirements-full.txt` 第 6、14–15 行）。NetSight 是 monorepo：Gradle 工程（`settings.gradle.kts`、`gradlew`、`app/`、`vibelab.yaml`）在 **`android/` 子目录**，仓库根只有 README、`bridge/`（Go）、`web/`、`docs/`、`android/`，**根目录没有 `gradlew`/`settings.gradle.kts`**；表单又只有仓库地址+Commit、没有工作目录字段。若云端打包器在仓库根执行 Gradle，会找不到工程。提交前必须二选一验证：(a) 用官方 PICO CLI（`@picoxr/pico-cli`，对应用户给出的 `developer-cn.picoxr.com/document/pico-cli/quickstart-common/` 文档线）做一次本地/云端契约校验，确认平台是否支持 `android/` 子目录或读取 `android/vibelab.yaml`；(b) 按官方口径新建一个根即 Android 工程的公开仓库（把 `android/` 内容置于根、`vibelab.yaml` 置根、保留 wrapper 与 R1001 图标），用该仓库地址提交 Vibe Lab，并让 Space Program 作品表使用**同一个**新仓库链接以保持关联（或继续用 monorepo 链接但先确认平台支持子目录）。Android Spatial 走自动云打包校验，失败会在作品详情「拒绝原因」给出构建日志，可修改后重新提交；但距 12-19 截止时间有限，建议优先处理。
- **R3 · 仓库内旧 IP 遗留（中）**：`adb0135` 的 `android/app/src` 仍有 14 个文件、69 处 `Kiroshi/ctOS/岐路司/2077` 命中（旧 HUD 栈 `NetSightHudScreen.kt`、`OpticsShaders.kt`、旧 `strings.xml` 等仍参与编译进 APK 的资源/代码）；`6621330` 集成分支 Android 树命中为 0（T08 改名缝 + A–E 区合并）。公开默认分支 `main`（`67267ef`）仍是 v0.2.0 旧品牌 README 与旧 banner 提交，评审若浏览仓库默认页会看到 Kiroshi/ctOS 字样（README 顶部已是 v0.3 面板新主线的是 `feat/paired-computer-panel` 与集成分支）。本包对外文案与 10 张素材已全部干净；建议提交 `6621330` 或更新后的 main，并在审核备注中无需主动提及历史命名；旧 GitHub Release `v0.2.0` 资产（旧 APK/banner/视频）仍公开存在，不在本包任何材料中引用。是否需要改写历史/下架旧 Release 由用户按合规策略决定（IP_RENAME_MAP 已注明工程清理不是法律意见）。
- **R4 · 详情图证据级别与特性标签真机验证（中）**：7 张详情图中 4 张为 Web 生产面板夹具渲染（非真机），3 张源自真机/真实伴侣捕获但经合成放大。格式与内容审核口径全部满足，F4 已如实说明；若有 Space Pro 真机窗口，建议按 T33 shotlist 补拍 `detail-home/history/settings` 的原生 2560×1440 替换 D3/D5/D7。特性标签方面，眼动+捏合是 PICO Spatial Compose 空间面板的标准输入链（注视高亮→捏合点击，D1 真机首屏与 focusspace 等同队应用的同类实现可佐证），且手柄可完成全部操作；但若用户尚未在本机 Space Pro 上实测 NetSight 面板的眼动/捏合，按同队 focusspace 包的保守口径，首次提交可只勾 `手柄`（与 yaml `build.features` 的 controller 基线一致），真机确认后通过「信息修改/版本更新」补 `视线追踪`、`手势追踪`、`混合现实` 标签。
- **R5 · 表单与文档限制的小不一致（低，以实测页面为准）**：内容标签页面文案上限 5 个（官方发布指南写 10），本包按 5 个准备；AI IDE/队友自定义上限页面为 20 字符（旧文档写 10）；作品图标页面必填且支持 PNG（旧文档写选填仅 jpg），本包 PNG/JPG 双备；AI 模型自定义 20 字符，故用 `Claude Haiku/Opus` 短写；表单两个协议链接文字与 URL 互换是站点笔误，勾选时以协议名称为准。
- **R6 · 审核体验依赖电脑伴侣（中，需在备注中管理预期）**：NetSight MR 的核心价值（电脑指标）需要审核员在一台电脑上运行 `netdeck-bridge` 并建立 USB/SSH/LAN 通道，Vibe Lab 云打包只产出头显 APK、不含电脑伴侣；审核环境若只有头显，审核员能体验到：干净的连接首屏（无假数据）、配对码表单、以及免伴侣的「头显网络诊断」（商店/下载端点检测 + Wi-Fi 信息）。F4 已给出完整复现步骤与无测试账号说明；建议用户在提交前确认 PICO 审核流程是否接受「需自备电脑伴侣」的工具类应用，必要时在审核备注中附上桥接二进制 Release 地址或录屏（详情视频位当前留空，可补 ≤500MB mp4 + 2560×1440 封面，封面可用 `_wt/netsight/integrate/android/assets/store/video-cover-2560x1440.jpg` 候选，但视频本身需用干净 v0.3 画面重拍）。
- **R7 · 时间窗口**：Space Program 报名与作品提交 **2026-12-19 09:00（北京时间）截止**；Vibe Lab 提交后走自动打包校验（Android Spatial）+ 人工审核，被拒可按日志修改重提。建议至少提前 2–3 天完成首次提交以预留云构建失败与返工时间。
- **R8 · 本包未做的验证**：未在本机执行 `android/./gradlew assembleRelease`（集成分支 T12 记录过 unsigned APK 35.08 MiB 构建与 16KB/ABI 校验 PASS，但那是 E 工作树时点；`6621330` 最终头仅多了路径占位符审计提交）；未实际打开 Vibe Lab 表单上传；未验证云端构建对 `android/` 子目录的处理（见 R2）。这些是提交前应由执行会话/用户完成的最后验收。

---

## 7. 建议的填表顺序（给执行会话/用户）

1. 打开 `https://developer-cn.picoxr.com/vibelab/myapp/create`（已登录 PICO SSO 的 Ego 实例；本任务未操作表单）。
2. 基本信息：填字段 2/3/4（先按 R1/R2 定版仓库与 SHA）→ 选 Android Spatial / 应用 / 特性标签（R4 口径）→ 版本名 `0.3.2` → 粘贴 F1 → AI IDE 选 Claude Code → AI 模型自定义 `Claude Haiku/Opus` → 队友留空。
3. 素材：作品名称 `NetSight MR` → F2 → F3（确认首行前缀）→ 5 个内容标签 → 上传图标（PNG 首选）、海报、7 张详情图（按序号）→ 视频留空。
4. 其他信息：联系邮箱本人填写 → 粘贴 F4。
5. 本人阅读并勾选协议复选框；先「保存草稿」复查或直接「提交审核」由用户决定；提交后在「我的作品」查看云打包结果与拒绝原因。
6. 另在 `spaceprogram-cn.picoxr.com` 用报名手机号提交作品：作品名 `NetSight MR`、GitHub 链接与 Vibe Lab 所用仓库链接一致、「是否均已提交 Vibe Lab」选是（以 Vibe Lab 提交成功为准）。

> 本文件是备料底稿，不构成已提交记录；所有对外写操作与协议同意由用户本人完成。
