# FocusSpace 专注舱 · 商店上架文案包（中英）

> 用途：PICO Vibe Lab / PICO Space Program 提交与 PICO 商店页面文案，含应用名、副标题、短描述、长描述、关键词、首发版本说明、审核员备注、年龄分级要点、权限说明与 7 张详情图标题；中文、English 各一份，可直接粘贴。
> 事实口径：全部功能与数字来自本机仓库 `~/Developer/Personal/focusspace-xr`（`README.md`、`vibelab.yaml`、`store/README.md`、`PRIVACY.md`、`app/src/main/AndroidManifest.xml` 及合并清单）与看板仓 `docs/submission/focusspace-xr.md`；公开仓库 `https://github.com/Boulea7/focusspace-xr` 于 2026-12-04 经 `gh repo view`（visibility=PUBLIC）与 curl HTTP 200 核实。核对日期 2026-12-04。
> 占位符（需发行方填写，本包不编造）：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`。
> 约束口径（来源 `~/Developer/Personal/focusspace-xr/docs/VIBELAB_RULES.md` §5.2，证据 2026-12-04）：Vibe Lab 名称 ≤50 字符、一句话简介 ≤80、应用简介 ≤1000（Markdown 仅 H1–H3/加粗/列表/超链接/代码块）、版本说明 ≤1000、审核备注 ≤1000 Unicode 码点；内容标签最多 10 个、自定义每个 ≤10 字符；CLI yaml 路线标签去重后恰好 1 个官方预设键。PICO 正式 Store 口径不同（一句话 ≤60、更新日志 ≤8000、详情截图 4–7 张），勿混用。

## 待填写主体信息（提交前由维护者补全）

| 字段 | 填写值 | 依据 / 位置 |
| --- | --- | --- |
| 发行主体 / 开发者名称 | {{发行主体}} | Vibe Lab 开发者账号；正式 Store 付费或组织认证需主体（`docs/VIBELAB_RULES.md` 第 34–37 行） |
| 联系邮箱（商店客服 / 审核联系） | {{联系邮箱}} | 商店表单联系信息；本包不含任何真实邮箱 |
| 隐私政策网址 | {{隐私政策网址}} | 内容可基于仓库 `PRIVACY.md`（生效日期 2026-12-04）发布到公开网址 |
| 公开仓库 | https://github.com/Boulea7/focusspace-xr | `vibelab.yaml` `build.repo_url`；2026-12-04 核实 PUBLIC |
| 包名 | `io.github.boulea7.focusspace` | `PRIVACY.md` 第 4 行；合并清单核验 |
| 版本名 | `0.1.0` | `vibelab.yaml` `version.name` |

## 目录

- 第一部分 中文文案包（可直接粘贴）：1 应用名 / 2 副标题 / 3 短描述 / 4 长描述 / 5 关键词标签 / 6 首发版本说明 / 7 审核员备注 / 8 年龄分级要点 / 9 权限说明 / 10 七张详情图标题
- 第二部分 English Copy Pack：same ten fields
- 第三部分 来源清单、字符数核验与待核事项

---

# 第一部分 · 中文文案包

## ZH-1 应用名（≤50 字符）

```text
FocusSpace 专注舱
```

- 字符数：14（`FocusSpace` 10 + 空格 1 + `专注舱` 3）；与 `vibelab.yaml` `app.name`、应用内 `brandWordmark`（`app/src/main/kotlin/io/github/boulea7/focusspace/i18n/FocusStrings.kt` 第 209 行）一致。
- 来源：`~/Developer/Personal/focusspace-xr/vibelab.yaml` 第 21 行；`FocusStrings.kt` 第 209 行。
- 备注：赛事前缀 `【PICO Space Program 参赛作品】` 不放名称，按团队约定放长描述首行（见 ZH-4 与第三部分待核 #4）。

## ZH-2 副标题 / 一句话简介（≤80 字符；同时满足正式 Store 一句话 ≤60）

```text
PICO Space Pro 空间专注舱：番茄钟、五轨白噪音与可交互电子木鱼，完全离线。
```

- 字符数：44（Unicode 码点与 UTF-16 长度一致）；即 `vibelab.yaml` `app.slogan` 原文。
- 来源：`vibelab.yaml` 第 22 行；长度规则 `docs/VIBELAB_RULES.md` 第 181、352 行。

## ZH-3 短描述（商店列表页摘要）

```text
把番茄钟、五轨可混音白噪音与原创暖木电子木鱼放进同一扇白色液态玻璃窗口：注视捏合即敲，呼吸引导与专注统计全程陪伴。完全离线、无账号、零权限。
```

- 字符数：70。功能事实来源：`~/Developer/Personal/focusspace-xr/README.md` 第 15–35 行、`store/README.md` 第 5–7 行。
- 口径说明：Vibe Lab 表单无独立「短描述」字段，该文案用于商店详情页 / 路演简介等位置；正式 PICO Store 表单短描述长度上限未在本机规则文档检出明文 → 待核（见第三部分 C-3）。

## ZH-4 长描述 / 应用简介（Vibe Lab `app.description`，≤1000 字符，Markdown 白名单内）

```text
【PICO Space Program 参赛作品】
FocusSpace 专注舱是为 PICO Space Pro 打造的空间专注工具：番茄钟、五轨可混音声景与原创暖木电子木鱼，收进同一扇白色液态玻璃窗口。完全离线、无账号、无数据收集、不申请网络权限。

**专注闭环**
- 番茄钟：25/5、50/10 预设，1–120 分钟自定义专注；每 4 个专注块自动进入长休，轮次可配 2/4/6；暂停、后台与回前台不丢计时状态。
- 五轨声景：雨、林鸟、风（CC0 音频）与白噪、棕噪（固定种子程序合成），五轨独立开关、音量调节与 800ms 淡入淡出，可任意叠加。
- 原创电子木鱼：注视木鱼捏合或按手柄扳机/K 键即敲击；三种合成音色、180ms 回弹、暖金光效与粒子、短触觉、计数与 2 秒连击；音效可独立开关并持久化，静音不影响计数。
- 休息呼吸引导：方块 4-4-4-4、4-7-8、共振约 5.5 次/分三种模式，相位切换轻铃提示。
- 第二窗口统计：今日专注分钟、番茄数、连续天数、木鱼数四大数字，近 7 天柱状图、月历打卡与最近 20 条记录。

**为长时间佩戴设计**：默认简体中文、一键切换 English；60dp 注视热区、≥16dp 控件间距、大字号、降低透明度高对比与减少动效档位；眼动捏合、手柄与键盘三通道操作等价，Esc/手柄 B 逐层返回。

产品代码以 MIT 许可发布；音频为 CC0 或离线程序合成，美术与图标均为原创。隐私说明见 {{隐私政策网址}}，素材来源见仓库 ASSET_CREDITS.md。
```

- 字符数：673（≤1000）。Markdown 仅使用加粗与无序列表，符合白名单（`docs/VIBELAB_RULES.md` 第 182、353 行）。
- 事实来源：功能条目逐条对应 `~/Developer/Personal/focusspace-xr/README.md` 第 17–35 行与 `vibelab.yaml` 第 25–34 行；许可与素材见 `README.md` 第 14、25–26 行及 `ASSET_CREDITS.md`。
- 普通商店页若不需要赛事标记，删除首行 `【PICO Space Program 参赛作品】` 即可。

## ZH-5 关键词 / 内容标签

**Vibe Lab CLI 契约标签（必须恰好 1 个官方预设键，已在清单中）**

```text
vibelab_server_vibe_app_tag_productivity
```

- 来源：`vibelab.yaml` 第 36–38 行（`category: application`，productivity 预设键）；契约见 `docs/VIBELAB_RULES.md` 第 20、183 行。

**网页表单内容标签（最多 10 个；自定义标签每个 ≤10 字符）——建议 10 个**

```text
番茄钟 / 专注 / 白噪音 / 电子木鱼 / 呼吸 / 时间管理 / 习惯打卡 / 声景 / 离线 / 无障碍
```

**通用关键词串（商店关键词字段，逗号分隔；按后台字符上限裁剪）**

```text
番茄钟,专注计时,番茄工作法,白噪音,雨声,林鸟,风声,声景混音,电子木鱼,木鱼,冥想,呼吸引导,方块呼吸,4-7-8,时间管理,习惯打卡,连续打卡,专注统计,大字号无障碍,离线工具,无广告,PICO Space Pro,空间专注
```

- 说明：未使用任何第三方游戏/影视 IP 名称、角色或美术；`PICO Space Pro` 为目标平台名（来源 `store/README.md` 第 3 行）。标签长度口径见 `docs/VIBELAB_RULES.md` 第 20、356 行。

## ZH-6 首发版本说明（`version.notes`，版本 v0.1.0，≤1000 字符）

```text
v0.1.0 首个公开版本
- 番茄钟：25/5、50/10 预设与 1–120 分钟自定义专注，1–30 分钟短休、5–60 分钟长休；每 4 个专注块一次长休，轮次支持 2/4/6 配置；独立节拍计时，暂停、切后台、回前台不丢状态。
- 五轨声景混音：雨、林鸟、风（CC0）与白噪、棕噪（固定种子合成），逐轨开关与音量，800ms 淡入淡出，快速连点开关不丢声道。
- 原创暖木电子木鱼：三种合成音色、180ms 回弹、暖金光环与粒子、短触觉、今日计数与 2 秒连击；支持 0.8–1.4 缩放；木鱼音效可独立开关并持久化。
- 休息与统计：方块 4-4-4-4、4-7-8、共振呼吸引导与相位轻铃；独立统计窗口提供四大数字、近 7 天柱状图、月历打卡与最近 20 条记录。
- 双语与无障碍：默认简体中文，可即时切换 English；大字号、降低透明度、减少动效；60dp 热区与 ≥16dp 间距；眼动捏合、手柄、键盘操作等价，逐层返回。
- 隐私：完全离线，不申请网络或任何运行时权限，无账号、无数据收集；统计仅存应用私有目录，可随时清空。
```

- 字符数：475。以 `vibelab.yaml` 第 53–61 行版本说明为事实底稿，删去面向工程的构建参数（PICO Spatial BOM 版本、仅 arm64-v8a、16KB 对齐、PXRC-R1001 图标规格），保留用户可感知更新点。
- 来源：`vibelab.yaml` 第 51–61 行；功能细节 `~/Developer/Personal/focusspace-xr/README.md` 第 17–35 行。

## ZH-7 审核员备注（`version.review_notes`，≤1000 Unicode 码点）

```text
测试路径（约 5 分钟）：
1. 启动后 W1 为白色液态玻璃专注台，默认中文；顶栏可切换 English、打开统计 W2 与设置。
2. 注视底部「开始专注」捏合，或按 Space/Enter 启动 25/5 计时；Space 暂停/继续。
3. 注视木鱼捏合、按手柄扳机或连按 K：可见回弹、暖金光效、短触觉与连击计数；木鱼卡片「木鱼音效」开关可一键静音，设置→电子木鱼内有同一开关，重启后保持。
4. 声景面板逐轨开关并拖动音量；快速连点开关，各声道正常、无丢失。
5. 设置内可改字号、提示音音量与呼吸模式；木鱼可切换三种音色与缩放。
6. 可把自定义专注改为 1 分钟验证完成面板，随后自动进入休息；呼吸环相位切换播放轻铃；W2 显示四大数字、近 7 天柱状图与月历打卡。
7. Esc 或手柄 B 按层返回。键盘：Space/Enter 主操作、K 木鱼、S 统计、G 设置、[ ] 缩放、Esc 返回。
本应用不申请任何权限、无网络连接；完整构建与隐私说明见仓库 README.md 与 PRIVACY.md（https://github.com/Boulea7/focusspace-xr）。
```

- 字符数：504。在 `vibelab.yaml` 第 62–69 行审核备注基础上压缩，保留完整可执行路径、音效开关持久化证据与键盘映射。
- 长度规则：`docs/VIBELAB_RULES.md` 第 200、360 行（按 Unicode code point 计）。

## ZH-8 年龄分级要点（分级问卷 / 审核沟通用）

- **产品形态**：效率工具，`vibelab.yaml` 中 `category: application`（非游戏）；无关卡、无对抗、无排名、无付费。
- **内容要素**：番茄计时、环境声景、程序合成木鱼敲击与呼吸引导；无暴力、血腥、恐怖、色情、毒品、赌博内容；木鱼为原创抽象暖木造型，敲击反馈为回弹、光效、粒子与短触觉，无伤害或冲突表现。
- **社交与 UGC**：无账号、无社交关系、无用户生成内容、无聊天、无排行榜；应用 Kotlin 源码中无任何 `http(s)://` 链接（2026-12-04 grep 核验 `app/src/main/kotlin/` 零命中），无外部跳转。
- **商业与广告**：无内购、无订阅、无广告 SDK、无第三方统计或崩溃上报（`PRIVACY.md` 第 13 行）。
- **儿童数据**：不面向儿童定向收集数据，不收集姓名、手机号、邮箱、位置或设备标识符（`PRIVACY.md` 第 53–56 行）。
- **平台分级机制**：PICO 中国区内容合规含实名 / 防沉迷 / 内容检测，头显客户端有年龄与地区拦截并集成 PICO 账号实名、防沉迷与家长控制（`docs/VIBELAB_RULES.md` 第 45 行，标注 [本地调研]）；本应用自身不设年龄门槛。
- **建议口径**：按「全年龄 / Everyone」类通用效率工具填写分级问卷；PICO 最终分级以平台审核与分级问卷结果为准，**最终分级结果待核**（后台问卷完成后回填）。

## ZH-9 权限说明（可直接粘贴到审核备注 / 隐私字段）

```text
FocusSpace 专注舱不申请 android.permission.INTERNET 或任何网络权限，运行期间不建立网络连接；不含遥测、崩溃上报、广告或云同步 SDK。合并清单中唯一的 uses-permission 是 AndroidX 构建时自动生成的 io.github.boulea7.focusspace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION，为 signature 保护级别的应用内部权限，仅用于安全动态广播接收器，不授予网络或用户数据访问能力。应用不申请相机、麦克风、位置、通讯录、存储及身体/手部/眼部追踪运行时权限；PICO Spatial SDK 的头显追踪以 uses-feature android:name="android.hardware.vr.headtracking" android:required="false" 声明，缺失时仍可用手柄与键盘完整操作。所有数据仅存本机应用私有目录：偏好存 SharedPreferences("focusspace_settings")，专注记录存 filesDir/focusspace/focus-log.json（原子 tmp→rename、.bak 备份与损坏隔离，单线程串行落盘）；android:allowBackup="false"，卸载即清除，应用内可「清空全部统计」。隐私政策网址：{{隐私政策网址}}；完整说明见仓库 PRIVACY.md。
```

- 核验来源：`~/Developer/Personal/focusspace-xr/PRIVACY.md` 第 10–35 行；`app/src/main/AndroidManifest.xml` 第 4–14 行；合并清单 `app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml` 第 11、20 行（2026-12-04 读取）。

## ZH-10 七张详情图标题（与 `store/detail-1.jpg`…`detail-7.jpg` 一一对应）

> 图内已烧录文案来自 `store/README.md` 第 114–122 行 DETAIL_SET 表；「推荐标题」供商店图注 / 详情页标题位使用，画面事实来自对应真实 Compose 渲染帧（`store/screens/real-*.png`）。

| # | 文件 / 源帧 | 推荐标题 | 图内已烧录标题（原文） |
| --- | --- | --- | --- |
| 1 | `store/detail-1.jpg` ← `real-desk-fish-strike-zh.png`（木鱼 340dp 英雄特写、连击 x5） | 注视捏合，木鱼应声而响 | 电子木鱼 · 注视捏合即敲击 |
| 2 | `store/detail-2.jpg` ← `real-desk-overview-zh.png`（1120×720 生产默认双栏） | 一扇窗口，计时环与木鱼同框 | 首屏双栏 · 计时环与木鱼同框 |
| 3 | `store/detail-3.jpg` ← `real-desk-running-zh.png`（25/5 专注进行中） | 25/5 专注中，连击 x5 | 25/5 专注进行中 · 连击 x5 |
| 4 | `store/detail-4.jpg` ← `real-stats-top-zh.png`（W2 顶部 KPI + 7 日图） | 今日专注，四大数字一眼看清 | W2 统计 · 四大数字与近 7 日图 |
| 5 | `store/detail-5.jpg` ← `real-stats-week-zh.png`（2026-12 月历锚点帧） | 月历打卡，留住连续每一天 | 月历打卡 · 最近记录 |
| 6 | `store/detail-6.jpg` ← `real-break-breath-zh.png`（方块 4-4-4-4 呼吸环） | 休息五分钟，跟着方块呼吸 | 休息呼吸引导 · 方块 4-4-4-4 |
| 7 | `store/detail-7.jpg` ← `real-soundscape-mix-zh.png`（五轨混音，雨 40% / 林鸟 50%） | 五轨声景，调出你的专注背景 | 五轨声景混音 · 独立开关与音量 |

- 规格：每张 2560×1440 JPG、≤5 MiB（`store/README.md` 第 23–25 行；`vibelab.yaml` 第 41–48 行）。
- 物料边界：七图由 JVM 上应用自身 Compose UI 真实渲染帧（Roborazzi 1.49.0 + Robolectric 4.18.1 NATIVE Skia）经 `tools/make_poster.py --detail-set` 合成，**不是 PICO Space Pro 头显真机截图**；提交前可由维护者用真机 2560×1440 捕获替换（`store/README.md` 第 12–17、102–108 行；`README.md` 第 40–45、92–97 行）。本包文案不声称「真机实拍」。

---

# Part 2 · English Copy Pack (ready to paste)

## EN-1 App name (≤50 chars)

```text
FocusSpace
```

- The in-app English brand wordmark is `FocusSpace` (`FocusStrings.kt` line 375); the bilingual manifest name is `FocusSpace 专注舱` (14 chars, `vibelab.yaml` line 21). Use `FocusSpace` for the overseas-region form and `FocusSpace 专注舱` for the China-region form.
- Sources: `~/Developer/Personal/focusspace-xr/vibelab.yaml` line 21; `FocusStrings.kt` lines 209 and 375.

## EN-2 Subtitle / one-line slogan (Vibe Lab ≤80 chars; the 75-char EN string exceeds the PICO Store 60-char one-liner and needs a trimmed Store variant)

```text
Your offline PICO Space Pro focus room: Pomodoro, soundscapes, wooden fish.
```

- Length: 75 code points (within the Vibe Lab 80 limit; above the PICO Store one-liner ≤60 rule cited in `docs/VIBELAB_RULES.md` line 364, so a ≤60-char Store variant is required). English terminology follows the app's own locale table (`FocusStrings.kt` lines 375–464: `Start focus`, `Wooden fish`, `Clear` / `Deep` / `Bell chime`, `Rain`, `Forest`, `Wind`, `White noise`, `Brown noise`, `Box 4-4-4-4`, `4-7-8`, `Resonant ~5.5/min`).

## EN-3 Short description (store list summary)

```text
A calm spatial focus desk for PICO Space Pro: run Pomodoro sessions, mix five ambient tracks, tap an original wooden fish, follow breathing breaks and review your streak. Fully offline, no account, zero permissions.
```

- Length: 215 characters. Feature facts: `README.md` lines 15–35; `store/README.md` lines 5–7.

## EN-4 Long description / app description (Vibe Lab `app.description`, ≤1000 chars, Markdown whitelist)

```text
FocusSpace is an offline spatial focus desk for PICO Space Pro: Pomodoro timer, five mixable soundscapes and original warm-wood wooden fish in a white glass window. No account, no tracking, no network permission.

- Pomodoro: 25/5, 50/10 and custom 1-120 min; long break every 4 blocks (rounds 2/4/6); state survives pause/background.
- Soundscape: Rain, Forest, Wind (CC0) plus White/Brown noise (synth); per-track volume, 800 ms fades.
- Wooden fish: gaze-pinch, trigger or K; three timbres, 180 ms rebound, gold glow, haptics, count and 2 s combo; persisted sound switch.
- Breathing guide: Box 4-4-4-4, 4-7-8, Resonant ~5.5/min with phase chimes.
- Stats: minutes, tomatoes, streak and fish taps; 7-day chart, month calendar, last 20 records.

Accessibility: instant ZH/EN, 60 dp targets, >=16 dp spacing, large text, high contrast, reduced motion; gaze/controller/keyboard parity; Esc/B back.

MIT code; CC0/synthesized audio; original artwork. Privacy: {{隐私政策网址}}; credits: ASSET_CREDITS.md.
```

- Length: 997 code points (≤1000). The block uses plain text and bullets only, within the supported Markdown whitelist (`docs/VIBELAB_RULES.md` lines 182, 353).
- Note: the China-region manifest keeps the contest first line `【PICO Space Program 参赛作品】` (see ZH-4). This English pack is written for the overseas / English storefront and omits that marker; whether the overseas Vibe Lab form requires a contest marker is 待核 (see Part 3 C-4).

## EN-5 Keywords / content tags

**Vibe Lab CLI preset tag (exactly one official preset key required)**

```text
vibelab_server_vibe_app_tag_productivity
```

**Web-form content tags (max 10; each custom tag ≤10 characters) — suggested 10**

```text
pomodoro / focus / whitenoise / woodfish / breathing / meditation / timer / streak / offline / calm
```

**Keyword string (comma-separated; trim to the field's character limit)**

```text
pomodoro timer, focus timer, pomodoro, white noise, brown noise, rain sounds, forest birds, wind sounds, soundscape mixer, wooden fish, woodfish, breathing exercise, box breathing, 4-7-8 breathing, meditation, mindfulness, productivity, habit tracker, streak calendar, focus stats, large text accessibility, offline app, no ads, PICO Space Pro, spatial focus, VR focus
```

- Tag-length check: `pomodoro` 8, `whitenoise` 10, `woodfish` 8, `breathing` 9, `meditation` 10 — all within 10 characters. Multi-word tags such as `wooden fish` (11) exceed the custom-tag limit and belong in the keyword string.
- No third-party game/film IP names, characters or artwork are used. Sources: `docs/VIBELAB_RULES.md` lines 20, 183, 356; canonical track and timbre names from `FocusStrings.kt` lines 441–464 (English locale block).

## EN-6 First-release notes (`version.notes`, version v0.1.0, ≤1000 chars)

```text
v0.1.0 first public release
- Pomodoro: 25/5, 50/10 and custom 1-120 min focus; 1-30 min short / 5-60 min long breaks; long break every 4 blocks with 2/4/6 round config; tick keeps state through pause and background.
- Five-track mixer: Rain, Forest, Wind (CC0) and White/Brown noise (seeded synthesis); per-track toggle and volume, 800 ms fades, race-safe toggling.
- Original wooden fish: three timbres, 180 ms rebound, gold halo and particles, short haptics, count and 2 s combo, 0.8-1.4 scale, persisted sound switch.
- Breathing: Box 4-4-4-4, 4-7-8, Resonant guides with phase chimes; Stats window with four KPIs, 7-day chart, month calendar and last 20 records.
- Bilingual ZH/EN; large text, reduced transparency and motion; 60 dp targets, >=16 dp spacing; gaze/controller/keyboard parity; layer back.
- Fully offline, zero permissions, no account or tracking; data stays in app-private storage with in-app clear.
```

- Length: 920 code points. Fact base: `vibelab.yaml` lines 53–61; user-facing scope per `README.md` lines 17–35.

## EN-7 Reviewer notes (`version.review_notes`, ≤1000 Unicode code points)

```text
Test path (~5 min):
1. Launch: white liquid-glass desk, Chinese default; top bar switches English and opens Stats (W2) and Settings.
2. Gaze "Start focus" + pinch, or Space/Enter, starts 25/5; Space pauses/resumes.
3. Gaze fish + pinch, controller trigger, or K: rebound, gold glow, haptics, combo count. "Woodfish sound" switch on the card mutes; the same switch in Settings > Wooden fish persists.
4. Toggle each sound track and drag volumes; rapid toggles keep all channels correct.
5. Settings: font size, cue volume, breathing mode; fish timbre and scale.
6. Use a custom 1-min focus to see the completion panel and auto break; phase chimes; W2 shows KPIs, 7-day chart and calendar.
7. Esc or controller B goes back layer by layer. Keys: Space/Enter primary, K fish, S stats, G settings, [ ] scale, Esc back.
No permissions, no network; see README.md and PRIVACY.md at https://github.com/Boulea7/focusspace-xr.
```

- Length: 915 code points. Length rule: `docs/VIBELAB_RULES.md` lines 200, 360.

## EN-8 Age-rating notes (rating questionnaire / review communication)

- **Product type**: productivity utility (`category: application` in `vibelab.yaml`), not a game; no levels, combat, leaderboards or purchases.
- **Content**: Pomodoro timer, ambient soundscapes, procedurally synthesized wooden-fish taps and breathing guides. No violence, blood, horror, sexual content, drugs or gambling; no politically or religiously sensitive material. The wooden fish is an original abstract warm-wood artwork; feedback is rebound, light, particles and short haptics with no depiction of harm.
- **Social / UGC**: no accounts, no social features, no user-generated content, no chat, no rankings; a grep of `app/src/main/kotlin` for `http(s)://` returned zero hits on 2026-12-04, so the app contains no external links.
- **Monetization / ads**: no in-app purchases, subscriptions, ad SDKs or third-party analytics / crash reporters (`PRIVACY.md` line 13).
- **Children's data**: not directed at children; no collection of name, phone number, email, location or device identifiers (`PRIVACY.md` lines 53–56).
- **Platform layer**: PICO China distribution enforces real-name account, anti-addiction and content checks, with age/region interception and parental controls on the headset (`docs/VIBELAB_RULES.md` line 45, tagged [local research]); the app itself sets no age gate.
- **Recommended filing**: answer the rating questionnaire as an all-ages / Everyone-style utility; the final PICO rating is assigned by platform review and the questionnaire result → **final rating to be confirmed (待核)** after the backend questionnaire is completed.

## EN-9 Permission statement (paste into reviewer notes / privacy field)

```text
FocusSpace requests no android.permission.INTERNET and no network permissions; it opens no network connections at runtime and includes no telemetry, crash reporting, advertising or cloud-sync SDK. The only uses-permission in the merged manifest is io.github.boulea7.focusspace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION, auto-generated by AndroidX at build time: a signature-protected, app-internal permission for safe dynamic broadcast receivers that grants no network or user-data access. The app does not request camera, microphone, location, contacts, storage or body/hand/eye-tracking runtime permissions; the PICO Spatial SDK head-tracking feature is declared with android:required="false", and the app is fully operable with controller and keyboard when tracking is unavailable. All data stays in app-private storage: preferences in SharedPreferences("focusspace_settings"); focus logs in filesDir/focusspace/focus-log.json with atomic tmp-to-rename writes, a .bak backup and corruption quarantine, serialized on a single IO thread. android:allowBackup="false"; uninstall removes all data; an in-app "Clear all statistics" action deletes the log files. Privacy policy URL: {{隐私政策网址}}; full statement: PRIVACY.md in the repository.
```

- Verified against `PRIVACY.md` lines 10–35, `app/src/main/AndroidManifest.xml` lines 4–14 and the merged release manifest lines 11/20 (read 2026-12-04).

## EN-10 Seven detail-image titles (one per `store/detail-1.jpg`…`detail-7.jpg`)

| # | File / source frame | Recommended title | Baked-in caption (as rendered) |
| --- | --- | --- | --- |
| 1 | `store/detail-1.jpg` ← `real-desk-fish-strike-zh.png` (340 dp woodfish hero, combo x5) | Gaze, pinch, and the wooden fish answers | Original warm-wood woodfish |
| 2 | `store/detail-2.jpg` ← `real-desk-overview-zh.png` (production 1120×720 dual column) | Two consoles in one white glass window | Dual-console first screen: ring and woodfish |
| 3 | `store/detail-3.jpg` ← `real-desk-running-zh.png` (25/5 focus running) | 25/5 focus running, combo x5 | 25/5 focus running, combo x5 |
| 4 | `store/detail-4.jpg` ← `real-stats-top-zh.png` (W2 KPIs + 7-day chart) | Today's focus, four KPIs at a glance | Stats window: KPIs and 7-day chart |
| 5 | `store/detail-5.jpg` ← `real-stats-week-zh.png` (2026-12 calendar anchor) | Monthly check-in, streak after streak | Month calendar and recent sessions |
| 6 | `store/detail-6.jpg` ← `real-break-breath-zh.png` (Box 4-4-4-4 ring) | Five-minute break with Box 4-4-4-4 | Break breathing guide |
| 7 | `store/detail-7.jpg` ← `real-soundscape-mix-zh.png` (mix: Rain 40% / Forest 50%) | Five sound tracks, your own mix | Five-channel soundscape mixer |

- Asset specs and narrative order: `store/README.md` lines 102–122; every image is exactly 2560×1440 JPEG and ≤5 MiB.
- Honesty note: the committed detail images are composited from real JVM Compose renders (Roborazzi 1.49.0 + Robolectric 4.18.1 NATIVE Skia), not PICO Space Pro headset captures; replace them with real 2560×1440 headset captures before final submission if the store requires device screenshots (`store/README.md` lines 12–17, 102–108; `README.md` lines 40–45, 92–97). The copy does not claim real-device photography.

---

# 第三部分 · 来源、核验与待核事项

## A. 关键结论来源清单（本机文件 + 公开网页，核对日期 2026-12-04）

| 结论 | 来源 |
| --- | --- |
| 应用名、slogan、长描述底稿、标签、版本名 / 说明 / 审核备注、7 图清单、构建口径 | `/Users/ln/Developer/Personal/focusspace-xr/vibelab.yaml`（第 17–108 行） |
| 功能清单、三通道操作与键盘映射、离线权限与数据存储、物料生成方式 | `/Users/ln/Developer/Personal/focusspace-xr/README.md`（第 15–35、37–92、159–185 行） |
| 7 张详情图叙事顺序与中英烧录标题、规格、JVM 渲染帧性质 | `/Users/ln/Developer/Personal/focusspace-xr/store/README.md`（第 12–17、19–26、102–129 行） |
| 零权限、合并清单唯一权限、本地存储、allowBackup、儿童数据、隐私口径 | `/Users/ln/Developer/Personal/focusspace-xr/PRIVACY.md`（第 10–66 行） |
| 合并清单实际权限与 headtracking uses-feature | `/Users/ln/Developer/Personal/focusspace-xr/app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml` 第 11、20 行；`/Users/ln/Developer/Personal/focusspace-xr/app/src/main/AndroidManifest.xml` 第 4–14 行 |
| 中英官方界面措辞 | `/Users/ln/Developer/Personal/focusspace-xr/app/src/main/kotlin/io/github/boulea7/focusspace/i18n/FocusStrings.kt` 第 209、375–464、523 行 |
| 字段长度、Markdown 白名单、标签契约、Store / Vibe Lab 口径差异、年龄合规 | `/Users/ln/Developer/Personal/focusspace-xr/docs/VIBELAB_RULES.md` 第 20–23、180–200、347–364 行 |
| 公开仓库存在且 PUBLIC | `https://github.com/Boulea7/focusspace-xr`（2026-12-04 `gh repo view Boulea7/focusspace-xr` 返回 visibility=PUBLIC；curl HTTP 200） |
| 申报口径交叉核对 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/focusspace-xr.md` |

## B. 字符数核验（本包粘贴字段，按 Unicode 码点；写入后由脚本从代码块复核）

| 字段 | 中文 | English | 上限 |
| --- | --- | --- | --- |
| 副标题 slogan | 44 | 75 | 80（Vibe Lab）/ 60（PICO Store 一句话） |
| 短描述 | 70 | 215 | 无已核实硬上限，建议按后台裁剪 |
| 长描述 | 673 | 997 | 1000 |
| 首发版本说明 | 475 | 920 | 1000 |
| 审核员备注 | 504 | 915 | 1000 |

## C. 待核 / 需用户补全

1. `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 由维护者在开发者后台与商店表单填写；隐私政策可将仓库 `PRIVACY.md` 发布到公开网址后填入。
2. PICO 最终年龄分级以后台分级问卷 / IARC 与平台审核结果为准；本包按全年龄效率工具口径撰写。
3. 正式 PICO Store 表单「短描述」字段长度上限未在本机文档检出明文（已核实 Store 一句话 ≤60 字符、更新日志 ≤8000 字符，见 `docs/VIBELAB_RULES.md` 第 364 行转引）；提交前以官方审核标准页 `https://developer-cn.picoxr.com/document/distribute/app-information-review/` 后台实际字段为准。
4. 长描述首行赛事前缀为团队 `vibelab.yaml` 约定标记；官方静态文本未直接检出该前缀（`docs/VIBELAB_RULES.md` §10 待复核 #1），赛事报名与最终表单提交由维护者本人完成；海外区是否需要对应标记待核。
5. 7 张详情图当前为 JVM Compose 真实渲染帧合成物料，非头显真机截图；是否替换为 PICO Space Pro 2560×1440 真机捕获由维护者按提交计划决定。
6. 英文包面向海外区（`developer.picoxr.com`，运营主体 Pico Immersive Pte. Ltd.）时，字段语言与长度以海外后台为准；本包英文受限字段均按 ≤1000 字符撰写。

> 本文件仅为文案包，不替代 `vibelab.yaml` 清单与官方表单；建草稿、上传物料、提交审核、赛事报名等动作由维护者本人执行。本包不含姓名、手机号、住址、邮箱、IP、设备序列号、令牌或公司内部信息；未使用第三方游戏或影视 IP 的名称、角色与美术。
