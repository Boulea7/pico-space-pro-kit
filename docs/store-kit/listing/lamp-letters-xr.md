# 灯下回信 / Letters Under the Lamp — 商店上架文案包（中英）

- 对应应用：**灯下回信（Letters Under the Lamp）** v0.1.0，PICO Spatial 空间写信应用（Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose，arm64-v8a）。
- 事实来源（本机）：`~/Developer/Personal/lamp-letters-xr/README.md`、`~/Developer/Personal/lamp-letters-xr/vibelab.yaml`、`~/Developer/Personal/lamp-letters-xr/store/README.md`，并核对了 `app/src/main/AndroidManifest.xml`、release 合并清单与 `ReaderScreen.kt`、`SpatialHapticFeedback.kt`。公开仓库：https://github.com/Boulea7/lamp-letters-xr
- 占位符（需创作者填写，勿自行编造）：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`。
- 长度口径：`vibelab.yaml` 注释记录 CLI 清单限制为名称 1–50 字符、一句话简介 1–80 字符、描述 1–1000 字符、审核备注 ≤1000 字符；网页表单各字段当期上限以 PICO 开发者后台为准（标「待核」）。
- 合规口径：全离线、无账号、应用清单未声明任何 `uses-permission`；内置三封书信为中国公有领域文学片段并附出处卡；不使用任何第三方游戏/影视 IP 名称、角色或美术。

## 字段与提交位置对照

| 文案项 | 中文节 | 英文节 | 对应提交位置 |
| --- | --- | --- | --- |
| 应用名 | 一.1 | 二.1 | `app.name` / 后台本地化名称 |
| 副标题 | 一.2 | 二.2 | `app.slogan`（≤80 字符）/ 后台副标题 |
| 短描述 | 一.3 | 二.3 | 后台短描述（简介） |
| 长描述 | 一.4 | 二.4 | 后台长描述；CLI 清单用 `vibelab.yaml` 的 `app.description`（≤1000 字符，仓库已填一版） |
| 关键词 | 一.5 | 二.5 | 后台关键词/标签（yaml 仅 1 个预设标签 `utility`，网页表单可多选） |
| 首发版本说明 | 一.6 | 二.6 | `version.notes` / What's New |
| 审核员备注 | 一.7 | 二.7 | `review_notes`（≤1000 字符） |
| 年龄分级要点 | 一.8 | 二.8 | 分级问卷填报参考 |
| 权限说明 | 一.9 | 二.9 | 权限声明 / 隐私问卷 |
| 详情图标题 | 一.10 | 二.10 | `poster-2560x1440.jpg`、`detail-1..3.jpg` 图内标题与图注 |

---

# 一、中文文案（简体中文）

## 1. 应用名

- 主名称：**灯下回信**（4 字符，符合 1–50 字符限制；来源：`lamp-letters-xr/vibelab.yaml` `app.name`）
- 英文本地化名称：**Letters Under the Lamp**（来源：`lamp-letters-xr/README.md` 标题与 English summary）
- 备选长名：**灯下回信：写给未来的自己**（12 字符）

## 2. 副标题（一句话简介）

- 主用（与 `vibelab.yaml` `app.slogan` 一致，28 字符）：

> 暖色台灯下的空间写信：注视信封一秒启封，写给未来的自己。

- 备选（19 字符）：

> 一盏台灯下的空间书信，写给此刻与未来。

- 依据：场景、注视启封、未来信均出自 `vibelab.yaml` `app.slogan` 与 `README.md` 首段。

## 3. 短描述

> 在暖色台灯照亮的空间书桌前，注视信封约一秒即可启封，在独立竖幅信纸窗中以衬线排版细读；也可以在写信台写下普通信件，或封存一封写给未来的自己、约定启封日期。全离线、无账号、不申请网络权限，信件只保存在本机。

- 依据：三窗口与启封方式见 `README.md` 首段及「核心体验与操作」表；离线/无 INTERNET 见 `README.md`「数据存储与隐私」与 `vibelab.yaml` `app.description`。

## 4. 长描述

> **灯下回信**是一款安静的空间写信应用。戴上头显，你坐在一张被暖色台灯照亮的书桌前：灯光亮度与色温（2200–4000K）可调并平滑渐变，春夏秋冬四季有不同的窗外光影与点缀色，白色液态玻璃面板在暖光中轻轻反光。
>
> **启封一封信**
> - 注视信封约一秒，进度环走完即启封；视线移开，进度自然消退。
> - 也可以捏合、按手柄扳机、点卡片上的「启封 / Open」按钮，或在键盘焦点位于按钮时按 Enter；这些路径完全等价，可点区域不小于 60dp。
> - 信纸在独立的竖幅窗口展开，以随应用打包的 OFL 许可 Noto Serif SC 衬线字体排版；字号 18–34sp、行距 1.5–2.2 可调，到达边界的按钮自动禁用，滚动位置自动记忆。
>
> **写给未来的自己**
> - 第三个窗口是写信台：写一封普通信存档，或写一封「未来信」并约定启封日期（提供明天、后天、一年后等快捷选择，也可自选日期）。
> - 到期之前信封保持封存，书桌上只显示倒计时；到期后自动变为可启封，并播放轻柔的到期提示。
> - 「封入信封」有二次确认与重复提交防护；草稿自动防抖落盘，意外退出后可恢复。
>
> **三扇窗，一个安静的世界**
> 书桌主窗、竖幅信纸窗、写信台窗共享同一状态控制器，保存与已读实时同步。设置面板可切换简体中文 / English，调整灯亮度、色温、季节主题、字号与行距，并提供减少透明度、降低动态、音效与触觉开关；启封铃声为 CC0 许可，触觉为分级短脉冲且仅在刻意操作时触发。
>
> **三封经典书信**
> 应用内置三封已进入中国公有领域的名人书信短片段——傅雷《傅雷家书》、朱生豪《朱生豪情书》、林觉民《与妻书》，每封都附出处与著作权保护期依据卡（仓库 `docs/LETTER_SOURCES.md` 有逐字文本与版本依据）。
>
> **隐私优先**
> 全离线运行，无账号、无统计、无崩溃上报，应用清单不申请任何权限、不含 INTERNET；信件与设置只保存在本机应用私有目录。导出 UTF-8 纯文本或衬线排版 PNG 时，通过系统 Storage Access Framework 由你选择保存位置，不申请存储权限。
>
> 发行主体：{{发行主体}}　联系邮箱：{{联系邮箱}}　隐私政策：{{隐私政策网址}}

- 依据：功能与参数逐项来自 `lamp-letters-xr/README.md`（首段、「核心体验与操作」表、「数据存储与隐私」、目录结构）、`lamp-letters-xr/vibelab.yaml` `app.description` 与 `version.notes`；字体/铃声许可见 `README.md`「许可与署名」及 `store/README.md`。
- 提交提示：PICO CLI 清单的 `app.description` 上限 1000 字符，仓库 `vibelab.yaml` 已内置一版合规描述可直接用于 CLI；本长描述适用于网页后台长描述字段，若后台也有字符上限请按当期表单裁剪（上限待核）。

## 5. 关键词

- 中文关键词（建议按后台字段逐个填入，约 16 个）：

`空间写信` `书信` `日记` `未来信` `时间胶囊` `慢生活` `治愈` `阅读` `衬线字体` `写作` `手账` `台灯` `情绪记录` `离线隐私` `中英双语` `PICO 空间`

- English keywords (comma-separated, ~16):

`spatial letter writing`, `letters`, `diary`, `journal`, `future letter`, `time capsule`, `slow living`, `cozy`, `reading`, `serif typography`, `writing`, `mindfulness`, `offline`, `privacy`, `no account`, `bilingual Chinese English`

- 依据：关键词均对应 README/vibelab 中已实现的功能与定位；`vibelab.yaml` 标签为单一官方预设 `vibelab_server_vibe_app_tag_utility`（utility 类），网页表单可多选字典大类与 ≤10 字符自定义标签（来源：`vibelab.yaml` 第 38–42 行注释）。关键词数量与单条长度上限以当期后台为准（待核）。

## 6. 首发版本说明（v0.1.0，用户可见更新说明）

- 一句话版（适合「更新说明」短字段）：

> 首发版本：暖色台灯下的三窗空间写信体验——四季主题与灯光色温调节、多种方式启封、衬线信纸阅读与 TXT/PNG 导出、写给未来的信与到期倒计时、三封公有领域经典书信、中英双语与无障碍开关；全离线、无账号、不申请网络权限。

- 完整条目版（对应 `vibelab.yaml` `version.name: 0.1.0` 的用户向改写）：

> **灯下回信 v0.1.0 首发**
> - 完整空间写信界面：程序化暖色台灯书桌，春/夏/秋/冬四季窗外光影与点缀色，台灯亮度与 2200–4000K 色温可调。
> - 信封卡片支持注视约 1 秒进度启封，以及捏合、手柄扳机、「启封」按钮、键盘 Enter 等价路径；卡片级去重防重复触发。
> - 独立竖幅信纸阅读窗：Noto Serif SC 衬线排版，字号 18–34sp、行距 1.5–2.2 可调，边界按钮禁用，滚动位置记忆；内置出处与公有领域依据卡；支持导出 UTF-8 文本与衬线 PNG（系统 SAF）。
> - 写信台：普通信 / 未来信分段、日期选择与快捷日期、草稿防抖落盘与恢复、封存二次确认与提交去重；返回键先关闭确认框。
> - 设置面板：语言（简体中文 / English）、减少透明度、降低动态、音效与触觉开关、关于与出处、清除全部数据（二次确认）。
> - 隐私：全离线、无账号、无 INTERNET 权限，数据仅存本机应用私有目录。
> - 质量：仓库 141 个 JVM 测试（129 个纯 JVM + 12 个 Robolectric）与 61 个 Python 工具测试（39 项 VibeLab 规则 + 22 项图标管线）全部通过，含固定种子 45 模拟分钟浸泡测试；商店图标、海报与详情图均为仓库脚本生成的原创品牌物料，详情图合成自 JVM 渲染的真实 Compose 界面。

- 依据：`lamp-letters-xr/vibelab.yaml` `version.notes`（v0.1.0 完整工程说明）、`README.md`「构建与测试」。测试数字已于 2026-12-04 与两处来源核对，并与 `app/src/test` 下 141 个 `@Test` 注解、`tools` 下 61 个 `def test_` 计数一致；提交前如重新跑过测试请以最新结果为准。

## 7. 审核员备注（review notes，建议 ≤1000 字符）

> 审核员您好。本应用为纯离线空间写信应用（Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose，仅 arm64-v8a，minSdk 32 / targetSdk 35）。应用自身 AndroidManifest 未声明任何 uses-permission，release 合并清单仅含 AndroidX 自动生成的 DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION；不申请 INTERNET、存储、相机、麦克风、位置或眼动/手部追踪权限。vibelab.yaml 的 features 仅勾选 controller_support（手柄）；注视启封是应用内停留进度交互，并提供按钮、捏合、扳机、键盘 Enter 等价路径，不依赖眼动硬件。
>
> 建议测试路径：1) 启动进入书桌主窗，可见程序化台灯、信封信匣与右侧灯控；2) 注视任一信封约 1 秒（或手柄指向卡片按扳机 / 点「启封·Open」），进度环走完后打开竖幅信纸窗；3) 阅读窗用 A−/A+ 与行距按钮调排版，点「导出文本 / 导出图片」弹出系统 SAF 选择保存位置；4) 打开写信台，切到「写给未来的自己」，选日期后「封入信封」并在二次确认中确认，主窗卡片显示倒计时；5) 底部胶囊循环四季主题，设置面板切 English、开关减少透明度/降低动态/音效/触觉；6) 设置 →「清除我的全部信件」需二次确认，清除后内置三封经典书信保留。
>
> 内容说明：内置三封书信为中国公有领域作品短片段（傅雷、朱生豪、林觉民），应用内附出处与著作权保护期依据卡，完整依据见公开仓库 docs/LETTER_SOURCES.md（https://github.com/Boulea7/lamp-letters-xr ）。商店图为仓库脚本基于真实 Compose 界面渲染合成的原创物料。联系邮箱：{{联系邮箱}}；隐私政策：{{隐私政策网址}}。

- 字符数：模板实测 829 字符（含标点、英文与两个占位符；占位符替换为真实邮箱/隐私网址后约 860 字符），在 `vibelab.yaml` 注释给出的 `review_notes` ≤1000 字符限制内；粘贴前请按后台实际计数复核。

## 8. 年龄分级要点（分级问卷填报参考）

| 问卷维度 | 应用实际情况（可核实） | 建议填报口径 |
| --- | --- | --- |
| 暴力 / 血腥 | 无任何暴力、战斗、伤害画面或描写 | 无 |
| 色情 / 裸露 | 无；界面为书桌、信封、文字排版 | 无 |
| 恐怖 / 惊悚 | 无惊吓画面；整体暖色调、慢节奏，启封反馈为 CC0 轻柔铃声与短触觉 | 无 |
| 语言 / 脏话 | 无用户输入审核外的预设粗口；内置文本为经典书信 | 无 |
| 毒品 / 烟酒 | 无 | 无 |
| 赌博 / 抽奖 / 概率 | 无 | 无 |
| 广告 / 内购 / 付费 | v0.1.0 无广告、无内购、无订阅、无任何商业化代码路径（来源：README/vibelab 无 monetization 声明） | 无广告、无内购 |
| 用户生成内容 / 社交 | 用户信件仅写入本机应用私有目录；无账号、无聊天、无分享、无多人、无 UGC 公开展示；导出由用户经 SAF 主动选择目标 | 无交互型 UGC / 无社交 |
| 网络与数据收集 | 无 INTERNET 权限、全离线；无统计/崩溃上报；`allowBackup="false"` | 不收集个人数据 |
| 特殊题材 | 内置三封公有领域书信含亲情、爱情与清末诀别题材（林觉民《与妻书》），为经典文学抒情片段，无暴力或色情描写，应用内附出处卡 | 按问卷「文学/情感题材」选项如实说明；不影响低龄口径的可能性高 |

- 建议结论：**全年龄**（对应 IARC 常见的 3+ / Everyone 口径）。PICO 后台年龄分级问卷的具体选项与最终评级以提交时后台/IARC 结果为准（待核）；若问卷对「死亡/诀别主题文本」有专门条目，按上表特殊题材行如实勾选并可在审核备注中引用本节说明。

## 9. 权限说明（权限声明 / 隐私问卷口径）

| 权限或能力 | 是否申请 | 事实依据与说明 |
| --- | --- | --- |
| `android.permission.INTERNET`（网络访问） | 否 | `app/src/main/AndroidManifest.xml` 中无任何 `<uses-permission>`；README 与 vibelab 均声明全离线、不申请 INTERNET |
| 存储权限（`READ/WRITE_EXTERNAL_STORAGE`、`MANAGE_EXTERNAL_STORAGE`） | 否 | 导出使用 `ActivityResultContracts.CreateDocument("text/plain")` 与 `CreateDocument("image/png")`（`app/src/main/kotlin/io/github/boulea7/lampletters/ui/reader/ReaderScreen.kt` 第 99、114 行），经系统 SAF 由用户选择位置 |
| 相机 / 麦克风 / 位置 / 通讯录 / 电话 / 短信 | 否 | 清单未声明，代码无相关调用路径 |
| `android.permission.VIBRATE` | 否（应用清单未声明） | 触觉经 PICO Spatial SDK 手柄触觉接口 `LocalHandControllerHaptic` / `SpatialHandControllerHaptic` 实现（`spatial/SpatialHapticFeedback.kt`），且遵循「Zero Hover Buzz」：悬停不震动，仅捏合/确认/破坏性确认等刻意提交触发分级脉冲 |
| `com.picovr.permission.SPATIAL_DATA` / `HAND_TRACKING` / `EYE_TRACKING` / `ETFR` | 否 | Manifest 第 9–10 行注释明确仅在 Full Space Stage 启用 SensePack/TrackingPack 时才需运行时声明；本应用未声明；`vibelab.yaml` `build.features` 仅 `controller_support` |
| `io.github.boulea7.lampletters.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | 构建自动生成 | release 合并清单中唯一的 `uses-permission`，由 AndroidX 生成、signature 保护级别，非向用户申请的运行时权限（来源：`app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml`） |
| 数据存储 | 仅应用私有目录 | `app-private/files/lampletters/user_letters.json`（信件，原子写 + 损坏隔离）、`draft.json`（草稿）、`reading_state.json`（已读/滚动）；`SharedPreferences/lamp_letters_settings`（设置）；`android:allowBackup="false"` |
| 数据收集 / 第三方 SDK | 无 | 无账号、无统计、无崩溃上报、无网络请求；测试依赖（Roborazzi/Robolectric）仅 `testImplementation`，不进入 APK（来源：`store/README.md`） |
| 隐私政策 | 待填 | `{{隐私政策网址}}`（创作者提供；仓库另有 `lamp-letters-xr/PRIVACY.md` 可作为政策文本基础） |

- 给审核/隐私问卷的一句话口径：**本应用不申请任何运行时或安装权限，不联网、不收集任何个人数据；用户内容仅存本机，导出由系统文件选择器完成。**

## 10. 详情图标题（海报与详情图图内标题 / 图注）

现有物料（规格与画面来源：`lamp-letters-xr/store/README.md`；文件均在 `lamp-letters-xr/store/`）：

| 物料文件（2560×1440 JPG） | 实际画面 | 建议主标题（图内大字） | 建议图注 / 副标题 |
| --- | --- | --- | --- |
| `poster-2560x1440.jpg`（宽海报，必填） | 暖品牌版式：左侧标题文案，右侧书桌真实渲染界面；顶部徽章 `PICO SPATIAL COMPOSE · 空间写信` | **灯下回信** | 暖色台灯下的空间写信 · Letters Under the Lamp |
| `detail-1.jpg` | 书桌主窗（默认冬季）：台灯、信封信匣、三封种子信、封存未来信倒计时卡、右侧灯控 | **一盏台灯，一匣信** | 注视信封约一秒，进度环走完即启封；也支持捏合 / 扳机 / 按钮 / Enter |
| `detail-2.jpg` | 竖幅信纸阅读窗：傅雷书信、Noto Serif SC 衬线排版、出处与公有领域依据卡、TXT/PNG 导出工具条 | **衬线排版，慢慢读** | 字号 18–34sp、行距 1.5–2.2 可调，滚动位置自动记忆 |
| `detail-3.jpg` | 写信台「写给未来的自己」分段：标题/收件人/正文编辑区与固定日期选择器 | **写给未来的自己** | 约定启封日期，到期前封存，书桌上只显示倒计时 |

可选追加详情图（素材已存在于 `store/screens/`，可用 `tools/make_poster.py` 合成；详情图允许 1–7 张，当期上限待核）：

| 源截图 | 画面 | 建议标题 |
| --- | --- | --- |
| `real-desk-autumn-zh.png` | 秋季主题书桌（叶形 glyph、裁剪 foliage） | **春夏秋冬，一盏灯的四季** |
| `real-desk-en.png` | 英文 locale 书桌（英文/拼音字段与文案） | **中英一键切换 · Two languages, one quiet desk** |
| `real-desk-w1040-h640-zh.png` / `real-desk-w1120-h640-zh.png` | 生产最小窗 1040×640 / 1120×640 两档回归渲染 | **小窗也从容：最小 1040×640dp 完整可用** |
| `square-poster-1024.jpg`（1024×1024） | Space Program 参赛方海报 | 灯下回信 · 写给未来的自己 |

- 品牌色与字体口径：单一品牌陶土色 `#C05F3C`（按压深陶土 `#A84E2E`），物料使用随仓 OFL Noto Sans SC / Noto Serif SC；所有商店图为仓库脚本原创合成，无第三方图片（来源：`store/README.md`、`README.md`「许可与署名」）。

---

# 二、English Copy

## 1. App Name

- Primary: **Letters Under the Lamp** (matches the README title and English summary; source: `lamp-letters-xr/README.md`).
- Chinese localized name (for the zh-CN storefront): **灯下回信** (4 characters; `vibelab.yaml` `app.name`, 1–50 char rule).
- Alternative longer name: **Letters Under the Lamp — Letters to Your Future Self**.

## 2. Subtitle / Tagline

- Primary (70 characters, within the 80-character slogan limit recorded in `vibelab.yaml`):

> Warm lamp, quiet letters — gaze to open and write to your future self.

- Shorter alternative (69 characters):

> A quiet spatial letter desk: gaze to open, write to your future self.

- Chinese master slogan (28 characters, already in `vibelab.yaml`): `暖色台灯下的空间写信：注视信封一秒启封，写给未来的自己。`
- Basis: gaze-to-open and future-letter mechanics from `README.md` opening paragraph and `vibelab.yaml` `app.slogan`.

## 3. Short Description

> A quiet spatial letter-writing app for PICO headsets. Sit at a desk lit by a warm lamp: gaze at an envelope for about a second to open it in a tall serif reader window, or write an ordinary letter and archive it — or seal a letter to your future self with an unlock date and a countdown. Fully offline, account-free, no network permission; your letters stay on this device.

- Basis: three-window flow and open paths from `README.md` opening and the operations table; offline / no INTERNET from `README.md` "Data storage and privacy" and `vibelab.yaml` `app.description`.

## 4. Long Description

> **Letters Under the Lamp** is a quiet spatial letter-writing app. Put on your headset and sit at a desk lit by a warm procedural lamp. Its brightness and color temperature (2200–4000K) adjust with smooth gradients; four seasonal themes change the light outside the window and the accent colors, while white liquid-glass panels catch the warm glow.
>
> **Open a letter**
> - Gaze at an envelope for about one second: a progress ring fills and the letter opens. Look away and the progress fades.
> - Equivalent routes: pinch, controller trigger, the on-card **Open** button, or Enter when the button holds keyboard focus. All touch targets are at least 60dp.
> - The letter unfolds in a separate tall window, typeset in the bundled OFL-licensed Noto Serif SC. Font size (18–34sp) and line spacing (1.5–2.2) are adjustable, boundary buttons disable at the limits, and scroll position is remembered.
>
> **Write to your future self**
> - The third window is a writing desk: write an ordinary letter to keep, or a future letter with an unlock date (quick picks for tomorrow, the day after, or one year later, plus a custom date).
> - Until the due date the envelope stays sealed and the desk shows only a countdown. On the due day it becomes openable and plays a gentle due notice.
> - Sealing asks for a second confirmation with duplicate-submit protection; drafts are debounced and autosaved and recover after an unexpected exit.
>
> **Three windows, one quiet world**
> The desk, the reader and the writing desk share one in-process state controller, so saves and read status sync live. Settings offer Simplified Chinese / English, lamp brightness and temperature, season theme, type size and spacing, plus toggles for reduce transparency, reduce motion, sound and haptics. The unseal chime is CC0-licensed; haptics are graded short pulses fired only on deliberate commits.
>
> **Three classic letters**
> The app ships short excerpts from three Chinese classic letters that have entered the public domain — Fu Lei's *Fu Lei's Family Letters*, Zhu Shenghao's *Love Letters of Zhu Shenghao*, and Lin Juemin's *Letter to My Wife* — each with an in-app source card and the copyright-term basis (verbatim texts and version notes live in the repo's `docs/LETTER_SOURCES.md`).
>
> **Privacy first**
> Fully offline, no account, no analytics or crash reporting. The app manifest declares no permissions and no INTERNET access; letters and settings live only in the app's private storage. Exporting a UTF-8 text file or a serif-typeset PNG goes through the system Storage Access Framework, so you choose the destination — no storage permission is requested.
>
> Publisher: {{发行主体}}　Contact email: {{联系邮箱}}　Privacy policy: {{隐私政策网址}}

- Basis: every feature and parameter maps to `lamp-letters-xr/README.md` (opening, operations table, storage/privacy, layout) and `lamp-letters-xr/vibelab.yaml` (`app.description`, `version.notes`); font/chime licenses in `README.md` "Licensing and credits" and `store/README.md`.
- Submission note: the CLI manifest `app.description` is capped at 1000 characters and the repo already contains a compliant Chinese version; this English long copy targets the web form's long-description field. Trim to the current form limit if needed (limit to be confirmed at submission).

## 5. Keywords

- English keywords (paste into the keyword field, ~16 terms):

`spatial letter writing` `letters` `diary` `journal` `future letter` `time capsule` `slow living` `cozy` `reading` `serif typography` `writing` `mindfulness` `offline` `privacy` `no account` `bilingual Chinese English`

- Chinese keyword set (for the zh-CN storefront field) is listed in §一.5: `空间写信` `书信` `日记` `未来信` `时间胶囊` `慢生活` `治愈` `阅读` `衬线字体` `写作` `手账` `台灯` `情绪记录` `离线隐私` `中英双语` `PICO 空间`.
- Basis: every term maps to a shipped feature or the app's positioning in README/vibelab. The manifest carries one official preset tag `vibelab_server_vibe_app_tag_utility`; the web form allows up to 10 category tags plus custom tags ≤10 characters (source: `vibelab.yaml` lines 38–42 comments). Current keyword count/length limits are subject to the live backend (to be confirmed).

## 6. First Release Notes (v0.1.0, user-facing)

- One-line version (for a short What's New field):

> First release: a three-window spatial letter desk under a warm lamp — four seasonal themes and adjustable color temperature, multiple ways to open envelopes, a serif reader with TXT/PNG export, letters to your future self with countdown, three public-domain Chinese classic letter excerpts, and Simplified Chinese / English with accessibility toggles. Fully offline with no network permission.

- Full bullet version (user-facing rewrite of `vibelab.yaml` `version.notes`):

> **Letters Under the Lamp v0.1.0 — first release**
> - Complete spatial writing interface: a procedural warm desk lamp with spring/summer/autumn/winter window light and accent colors; lamp brightness and 2200–4000K color temperature adjustable.
> - Open envelope cards by dwelling ~1 second on the progress ring, or via pinch, controller trigger, the Open button, or keyboard Enter; card-level dedupe prevents double triggers.
> - Dedicated tall reader window with Noto Serif SC typesetting, 18–34sp size and 1.5–2.2 line spacing (boundary buttons disabled), scroll-position memory, source/public-domain basis cards, and export to UTF-8 text or serif PNG via the system SAF.
> - Writing desk with ordinary / future letter segments, date picker and quick dates, debounced draft autosave and recovery, sealed-letter confirmation with submit dedupe; Back closes the confirmation dialog first.
> - Settings subwindow: language (Simplified Chinese / English), reduce transparency, reduce motion, sound and haptic toggles, About & sources, and erase-all-data with confirmation.
> - Privacy: fully offline, no account, no INTERNET permission; data stays in app-private storage.
> - Quality: all 141 JVM tests (129 pure-JVM plus 12 Robolectric) and 61 Python tool tests (39 VibeLab rule tests plus 22 icon-pipeline tests) pass in the repository, including a fixed-seed 45 simulated-minute soak test; store icon, poster and detail images are original script-generated brand assets, with detail images composited from real Compose screens rendered on the JVM.

- Basis: `lamp-letters-xr/vibelab.yaml` `version.notes` and `README.md` "Build and test". The counts were cross-checked on 2026-12-04 against both sources and against the 141 `@Test` annotations under `app/src/test` and the 61 `def test_` methods under `tools`; re-run before submission if the suite changes.

## 7. Reviewer Notes (suggested ≤1000 characters)

> Reviewer notes: Fully offline spatial letter app. It declares no Android permissions and no INTERNET; the features list declares controller_support only. Gaze dwell has button / pinch / trigger / Enter equivalents; no eye-tracking hardware is required.
>
> Test path: launch to the lamp desk; dwell on an envelope about 1 second (or use the trigger / tap Open) to open the reader; adjust type and spacing; Export TXT/PNG uses the system SAF picker; writing desk: choose "Letter to the future", pick a date, seal and confirm → countdown appears; cycle seasons; Settings offers English and accessibility toggles; Delete-all-letters asks confirmation and keeps the three bundled classic letters.
>
> Content: three public-domain Chinese classic letter excerpts (Fu Lei, Zhu Shenghao, Lin Juemin) with in-app source and copyright cards (repo docs/LETTER_SOURCES.md). Images are original Compose renders. Contact: {{联系邮箱}}; privacy: {{隐私政策网址}}.

- Length: the three paragraphs above total 929 characters as a template (including punctuation and the two placeholders); with sample real contact values (a 21-char email and a 27-char privacy URL) the total is 959, within the `review_notes` ≤1000-character limit recorded in `vibelab.yaml`. If the final email/privacy URL are longer, delete the repo-evidence clause or the image clause. Verify the live backend counter before pasting.

## 8. Age Rating Points (questionnaire reference)

| Rating dimension | Actual state (verifiable) | Suggested answer |
| --- | --- | --- |
| Violence / gore | None; no combat, injury or violent imagery or text | None |
| Sexual content / nudity | None; UI is a desk, envelopes and typography | None |
| Horror / scares | None; warm palette, slow pace, gentle CC0 chime and graded haptics on unseal | None |
| Profanity / language | No preset profanity; bundled texts are classic letters | None |
| Drugs / alcohol / tobacco | None | None |
| Gambling / lottery / chance | None | None |
| Ads / in-app purchases / paid content | v0.1.0 has no ads, IAP, subscription or monetization code path (no monetization claim in README/vibelab) | No ads, no IAP |
| User-generated content / social | User letters are written only to app-private storage; no account, chat, sharing, multiplayer or public UGC; export is user-initiated via SAF | No interactive UGC / no social |
| Network / data collection | No INTERNET permission, fully offline; no analytics or crash reporting; `allowBackup="false"` | No personal data collected |
| Special themes | The three public-domain letters include family affection, romantic love and a late-Qing farewell letter (Lin Juemin's *Letter to My Wife*); they are classic literary excerpts with no violence or sexual description and carry in-app source cards | Answer truthfully to any "literary/emotional/farewell themes" item; likely compatible with an all-ages rating |

- Suggested conclusion: **Everyone / all-ages** (roughly the IARC 3+ band). The final PICO age rating depends on the live questionnaire and IARC result (to be confirmed). If the questionnaire has a dedicated item on death/farewell themes in text, use the last row and cross-reference §一.8 / this section in reviewer notes.

## 9. Permissions Statement (privacy questionnaire wording)

| Permission / capability | Requested? | Evidence and explanation |
| --- | --- | --- |
| `android.permission.INTERNET` | No | `app/src/main/AndroidManifest.xml` declares no `<uses-permission>`; README and vibelab both state fully offline with no INTERNET |
| Storage (`READ/WRITE_EXTERNAL_STORAGE`, `MANAGE_EXTERNAL_STORAGE`) | No | Export uses `ActivityResultContracts.CreateDocument("text/plain")` and `CreateDocument("image/png")` (`app/src/main/kotlin/io/github/boulea7/lampletters/ui/reader/ReaderScreen.kt`, lines 99 and 114) through the system SAF; the user picks the destination |
| Camera / microphone / location / contacts / phone / SMS | No | Not declared in the manifest; no such code paths |
| `android.permission.VIBRATE` | Not declared in the app manifest | Haptics use the PICO Spatial SDK controller haptic API (`LocalHandControllerHaptic` / `SpatialHandControllerHaptic` in `spatial/SpatialHapticFeedback.kt`) with a "Zero Hover Buzz" policy: no vibration on hover, only graded pulses on deliberate pinch/confirm/destructive commits |
| `com.picovr.permission.SPATIAL_DATA` / `HAND_TRACKING` / `EYE_TRACKING` / `ETFR` | No | Manifest lines 9–10 note these are only needed at runtime when enabling SensePack/TrackingPack in a Full Space Stage; the app does not declare them; `vibelab.yaml` `build.features` lists only `controller_support` |
| `io.github.boulea7.lampletters.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | Build-generated | The only `uses-permission` in the release merged manifest; AndroidX-generated, signature protection level, not a runtime permission shown to users (source: `app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml`) |
| On-device storage | App-private only | `app-private/files/lampletters/user_letters.json` (atomic writes + corruption quarantine), `draft.json`, `reading_state.json`; `SharedPreferences/lamp_letters_settings`; `android:allowBackup="false"` |
| Data collection / third-party SDKs | None | No account, analytics or crash reporting, no network requests; test dependencies (Roborazzi/Robolectric) are `testImplementation` only and never reach the APK (source: `store/README.md`) |
| Privacy policy | Placeholder | `{{隐私政策网址}}` to be supplied by the creator; the repo's `lamp-letters-xr/PRIVACY.md` can serve as the policy text basis |

- One-line privacy statement for the review/privacy form: **The app requests no runtime or install permissions, works fully offline, collects no personal data, stores user content only on the device, and exports files through the system file picker.**

## 10. Detail Image Titles (in-image headlines / captions)

Committed assets (2560×1440 JPG; specs and screen content from `lamp-letters-xr/store/README.md`, files under `lamp-letters-xr/store/`):

| Asset | Actual screen | Suggested headline | Suggested caption / subhead |
| --- | --- | --- | --- |
| `poster-2560x1440.jpg` (wide poster, required) | Warm brand layout: title copy left, real rendered desk screen right; top badge `PICO SPATIAL COMPOSE · 空间写信` | **Letters Under the Lamp** | A quiet spatial letter desk under a warm lamp · 灯下回信 |
| `detail-1.jpg` | Desk main window (default winter): procedural lamp, envelope shelf, three seed letters, sealed future-letter countdown card, right-side lamp controls | **A Lamp, A Shelf of Letters** | Gaze about a second until the ring fills — or pinch, trigger, button or Enter |
| `detail-2.jpg` | Tall reader window: Fu Lei letter, Noto Serif SC typesetting, source / public-domain basis card, TXT/PNG export toolbar | **Set in Serif, Read Slowly** | 18–34sp type and 1.5–2.2 leading; scroll position remembered |
| `detail-3.jpg` | Writing desk on the "Letter to the future" segment: title/recipient/body editor plus fixed date picker | **Write to Your Future Self** | Pick an unlock date; it stays sealed with a countdown until the day arrives |

Optional extra detail images (source renders already in `store/screens/`, composable with `tools/make_poster.py`; 1–7 detail images allowed, live limit to be confirmed):

| Source render | Screen | Suggested title |
| --- | --- | --- |
| `real-desk-autumn-zh.png` | Autumn theme desk (leaf glyph, clipped foliage) | **Four Seasons Under One Lamp** |
| `real-desk-en.png` | English-locale desk (English/pinyin fields and copy) | **Two Languages, One Quiet Desk** |
| `real-desk-w1040-h640-zh.png` / `real-desk-w1120-h640-zh.png` | Production minimum-window regression renders (1040×640 / 1120×640) | **Comfortable Even in the Smallest Window (1040×640dp)** |
| `square-poster-1024.jpg` (1024×1024) | Space Program contest square poster | Letters Under the Lamp — Write to Your Future Self |

- Brand/type notes: single brand clay `#C05F3C` (deep pressed clay `#A84E2E`); assets use the bundled OFL Noto Sans SC / Noto Serif SC; all store images are original script-composited material with no third-party images (sources: `store/README.md`, `README.md` "Licensing and credits").

---

# 三、来源与待核清单

## 已核实事实来源

1. `/Users/ln/Developer/Personal/lamp-letters-xr/README.md` — 产品定位、三窗口与操作表、环境要求、构建测试数字、数据存储与隐私、许可署名、English summary。
2. `/Users/ln/Developer/Personal/lamp-letters-xr/vibelab.yaml` — 应用名、slogan、description、tags/category、版本 0.1.0 与 notes、字段长度注释、repo_url、tech_stack、features（仅 controller_support）、三个 WindowContainer 的 id/form 与 Spatial SDK 6.3.4 版本（窗口尺寸见 AndroidManifest meta-data 与 store/README.md）。
3. `/Users/ln/Developer/Personal/lamp-letters-xr/store/README.md` — 海报/详情图规格、每张图对应的真实渲染画面、十张 `store/screens/real-*.png` 清单（其中七张用于海报/详情合成、三张为预览到期动线证据帧）、品牌色与字体、对比度口径。
4. `/Users/ln/Developer/Personal/lamp-letters-xr/app/src/main/AndroidManifest.xml` — 无 `uses-permission`、`allowBackup="false"`、`enableOnBackInvokedCallback`、windowcontainer meta-data、眼动/手部权限注释。
5. `/Users/ln/Developer/Personal/lamp-letters-xr/app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml` — release 合并清单仅含 `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`。
6. `/Users/ln/Developer/Personal/lamp-letters-xr/app/src/main/kotlin/io/github/boulea7/lampletters/ui/reader/ReaderScreen.kt`（第 99、114 行）— SAF `CreateDocument("text/plain")` / `("image/png")`。
7. `/Users/ln/Developer/Personal/lamp-letters-xr/app/src/main/kotlin/io/github/boulea7/lampletters/spatial/SpatialHapticFeedback.kt` — 手柄触觉与 Zero Hover Buzz 策略。
8. 公开仓库：https://github.com/Boulea7/lamp-letters-xr （`vibelab.yaml` 记录的公开提交仓库）。

## 提交前待办 / 待核

- 由创作者替换占位符：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`（隐私政策可基于仓库 `lamp-letters-xr/PRIVACY.md` 发布）。
- PICO 开发者后台网页表单各字段（副标题、短描述、关键词条数/长度、审核备注、详情图数量）的当期上限与年龄分级问卷选项/最终评级，以提交时后台为准；本文引用的 1–50 / 1–80 / 1–1000 / ≤1000 字符限制来自 `vibelab.yaml` 注释（证据基线 2026-12-04）。
- 测试数量（141 JVM = 129 纯 JVM + 12 Robolectric；61 Python = 39 VibeLab 规则 + 22 图标管线）已与仓库 README.md「构建与测试」、vibelab.yaml `version.notes` 及实际测试计数核对一致（证据基线 2026-12-04）；若提交前重跑测试或版本号变化，同步更新 §一.6 / §二.6。
- 可选：按 `store/README.md`「Real-headset captures」用 PICO Space Pro 真机 2560×1440 截图替换 `detail-1..3.jpg` 后，图内标题可沿用本文 §一.10 / §二.10。
- 本文案包未使用任何第三方游戏或影视 IP 的名称、角色或美术；内置书信为已进入中国公有领域的文学作品片段，应用内附出处与保护期依据。
