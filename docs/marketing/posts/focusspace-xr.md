# FocusSpace 专注舱 · 社媒与短视频内容包

> 用途：B 站动态、小红书笔记（标题备选/正文/标签）、X 英文帖、30 秒短视频分镜表、封面文案、置顶评论。替换占位符并核对发布状态后即可使用。
> 事实基线日期：2026-12-04。事实来自本机项目 `/Users/ln/Developer/Personal/focusspace-xr`（README.md、store/README.md、PRIVACY.md、vibelab.yaml、docs/ROADSHOW.md）与公开仓库 <https://github.com/Boulea7/focusspace-xr>（当日 `gh repo view` 核验 visibility=PUBLIC、网页 HTTP 200；`gh release list` 与 tags 为空，即暂无 Release/tag）。
> 任务指定突出三点：**木鱼与番茄钟同屏、完全离线、无账号**。
> 占位符（只有发行方知道，发布前替换或删除）：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`、`{{PICO 商店链接}}`。
> 诚实口径：`store/screens/real-*.png` 是应用自身 Compose UI 在 JVM 上的真实渲染帧（Roborazzi + Robolectric NATIVE Skia），**不是 PICO Space Pro 头显真机截图**（来源：`/Users/ln/Developer/Personal/focusspace-xr/README.md`「截图」节、`store/README.md`）。社媒配图与视频使用这些帧时按「应用界面渲染帧」表述；头显实拍需维护者本人在 Space Pro 上补拍。
> 合规：不含姓名、手机号、住址、邮箱、IP、序列号、内部信息；不引用任何第三方游戏/影视 IP 名称、角色或美术；PICO 为目标平台名称，属事实性提及。

## 0. 事实边界清单（文案不得超出此表）

| 事实 | 内容 | 来源 |
| --- | --- | --- |
| 产品 | FocusSpace 专注舱，面向 PICO Space Pro（PICO OS 6 / PICO Spatial SDK 6.3.4 Spatial Compose）的空间专注工具；versionName 0.1.0 | `focusspace-xr/README.md` 开头；`vibelab.yaml` |
| 同屏主界面 | W1 默认 1120×720 dp；玻璃内宽 ≥900 dp 双栏：左 240 dp 计时环+番茄配置，右 216 dp 木鱼英雄卡；窗口下限 880×600 dp 回退单栏 | `store/README.md` 帧清单（`real-desk-overview-zh.png`）；README「截图」表 |
| 番茄钟 | 25/5、50/10 预设；专注 1–120 分钟、短休 1–30、长休 5–60 自定义；每 4 块一次长休，轮次可配 2/4/6；独立 200 ms 节拍，暂停/后台/回前台不丢状态 | README「功能」节 |
| 电子木鱼 | 注视捏合/手柄扳机/键盘 `K` 敲击；三种程序合成音色（清亮/低沉/引磬）；180 ms 回弹、暖金光环与粒子、短触觉；今日计数+2 秒连击 x2–x5（x5 金色徽章）；缩放 0.8–1.4（`[`/`]`、A−/A+、滑块、双指）；音效独立开关默认开且持久化，静音不影响计数/连击/触觉 | README「功能」节；`docs/ROADSHOW.md` §2.2 S5 |
| 五轨声景 | 雨、林鸟、风（CC0 OGG）+白噪、棕噪（固定种子脚本合成 WAV）；五轨独立开关与音量、800 ms 淡入淡出、音频焦点处理 | README「功能」节；`PRIVACY.md` §3 |
| 呼吸引导 | 方块 4-4-4-4、4-7-8、共振 5.5 次/分；相位切换轻铃与音量控制；呼吸核心复制自姊妹项目 Cloudbreath（纯 Kotlin） | README「功能」节 |
| 统计窗口 W2 | 独立窗口 id `focus_stats`，720×820 dp：今日分钟/番茄/连续天数/木鱼数四瓦片、近 7 日柱状图、可翻页月历打卡、最近 20 条；与 W1 共享同一进程 StateFlow | README「功能」节；`store/README.md` |
| 离线/权限/账号 | 源码 `AndroidManifest.xml` 不声明任何 `<uses-permission>`，无 `INTERNET`，系统层无法联网；无账号、无遥测/崩溃/广告/云同步 SDK；`allowBackup=false`；统计仅存应用私有目录 `filesDir/focusspace/focus-log.json`，可应用内清空 | README「离线、权限与数据」；`PRIVACY.md` §1–2 |
| 语言/无障碍 | 默认简体中文、一键 English 全 UI 切换；60 dp 注视/捏合热区、相邻控件 ≥16 dp 间距；大字号 1.15×、降低透明度实底高对比、减少动效；Esc/手柄 B 逐层返回 | README「功能」节 |
| 三通道输入 | 眼动注视捏合、手柄射线扳机、物理键盘等价；`Space/Enter` 主操作、`K` 木鱼、`S` 统计、`G` 设置、`[`/`]` 缩放、方向键调滑块、`Esc` 返回 | README「三通道操作与键盘映射」 |
| 开源与物料 | 代码 MIT（`LICENSE`）；公开仓库 URL 如上；`store/` 有图标、宽/方海报、7 张 2560×1440 详情图与 12 张真实渲染帧；品牌蓝 `#2E5BFF`；海报中文字体为仓库自带 Noto Sans SC（SIL OFL 1.1） | `LICENSE`；`store/README.md`；`tools/make_icon.py --accent` 说明 |
| 商店状态 | Vibe Lab 清单、详情图、海报、自检脚本已备齐；`vibelab.yaml` 中 `app.id: null`（云端 App ID 待首次提交写入）；是否已在 PICO 商店上架**待核**，发布前以 PICO Vibe Lab/商店后台与官方页面为准 | `vibelab.yaml`；`store/README.md`「Before submission」 |

---

## 1. B 站动态（图文，建议 9 图）

**正文（可直接发布）：**

做了一个给 PICO Space Pro 用的专注小工具「专注舱 FocusSpace」，把我最想放在一起的两件事收进了同一扇空间窗口：左边是番茄钟计时环，右边是一颗原创暖木电子木鱼——计时和敲木鱼同屏，不用在多个 App 之间来回切。

几个我自己很在意的点：

🪵 木鱼是主界面最大的可交互件：注视它捏合（或手柄扳机、键盘按 K）就敲一下。三种程序合成音色（清亮 / 低沉 / 引磬），每次敲击有 180ms 回弹、暖金光环粒子和短触觉；2 秒内连敲出连击，最高 x5 金色徽章。木鱼音效可以单独静音，静音后计数、连击、光效和震动都照常。

🍅 番茄钟有 25/5、50/10 预设，也支持 1–120 分钟自定义；短休 1–30 分钟、长休 5–60 分钟可调，每 4 个专注块自动一次长休，轮次 2/4/6 可配。计时跑在独立的 200ms 节拍上，暂停、切后台、回前台都不丢状态。

🌧 五轨声景可以任意叠加混音：雨、林鸟、风是 CC0 素材，白噪、棕噪是固定种子脚本合成；每轨独立开关和音量，800ms 淡入淡出。休息时还有方块 4-4-4-4、4-7-8、共振 5.5 次/分三种呼吸引导，相位切换有轻铃。

📊 顶栏「统计」打开第二扇窗口：今日专注分钟、番茄数、连续打卡天数、木鱼击数四大数字，近 7 天柱状图、可翻页月历打卡和最近 20 条记录，和主界面实时联动。

🔒 最想强调的：**完全离线、无账号、无数据收集**。源码 Manifest 不声明任何权限，连 INTERNET 都没有，系统层面就无法建立网络连接；没有遥测、崩溃上报、广告或云同步 SDK。设置存本机 SharedPreferences，统计只存应用私有目录的 JSON，allowBackup=false，卸载即清除，也可以在设置里一键清空。默认简体中文，可一键切 English；60dp 大热区、大字号、高对比、减少动效都做了；眼动捏合、手柄、键盘三种操作完全等价。

代码以 MIT 开源，README、隐私说明、测试与海报/详情图生成脚本都在仓库里：
https://github.com/Boulea7/focusspace-xr

说明一下：动态里的界面图是应用自身 Compose UI 在 JVM 上的真实渲染帧，不是头显真机截图；Space Pro 真机录屏我补拍后会发在后续动态和评论区。PICO Vibe Lab 提交物料已备齐，上架时间以 PICO 官方页面为准。

有 Space Pro 的朋友欢迎看代码、提 Issue；也想听听大家在 VR 里的专注方式。

**配图顺序（文件均在 `/Users/ln/Developer/Personal/focusspace-xr/store/`）：**
1. `poster-2560x1440.jpg`（宽海报，首屏双栏真实帧合成）
2. `screens/real-desk-overview-zh.png`（首屏双栏：计时环与木鱼同框，核心图）
3. `detail-1.jpg`（木鱼特写+连击 x5）
4. `detail-3.jpg`（25/5 运行中、连击 x5）
5. `detail-7.jpg`（五轨声景混音）
6. `detail-6.jpg`（休息呼吸引导）
7. `detail-4.jpg`（W2 四大数字+近 7 日图）
8. `detail-5.jpg`（月历打卡）
9. `square-poster-1024.jpg`（方海报）

**话题标签：** #PICO #PICOSpacePro #VR应用 #番茄钟 #电子木鱼 #专注 #效率工具 #独立开发 #开源 #离线应用

> 事实依据：功能与数字逐条对应 `focusspace-xr/README.md`「功能」「离线、权限与数据」「三通道操作与键盘映射」节；配图与详情图顺序对应 `store/README.md` 详情矩阵与 `vibelab.yaml` `detail_images`；渲染帧非真机截图口径见 README「截图」节。

---

## 2. 小红书笔记

### 2.1 标题备选（5 选 1）

1. 番茄钟和电子木鱼，终于同屏了🪵🍅
2. 戴 PICO 敲木鱼专注？这个离线应用太懂我
3. 无账号、零网络权限的 VR 专注舱，木鱼党狂喜
4. 在 PICO 里一边番茄钟一边敲木鱼是什么体验
5. 专注舱 FocusSpace：一扇窗口装下番茄钟+木鱼+白噪音

> 依据：「同屏」对应双栏真实帧 `store/screens/real-desk-overview-zh.png`（`store/README.md` 帧清单）；「零网络权限」对应源码 `AndroidManifest.xml` 不声明任何 `<uses-permission>`（`PRIVACY.md` §1）。

### 2.2 正文（可直接发布）

谁懂啊，专注的时候想倒计时，手又总想敲点什么……
现在在 PICO Space Pro 里，番茄钟和电子木鱼真的在同一扇窗口里同屏了👇

🪵 右边是一颗原创暖木木鱼
注视它捏合就能敲，手柄扳机、键盘按 K 也可以。
三种音色：清亮 / 低沉 / 引磬，全部程序合成；
敲下去有 180ms 回弹、暖金色光环和小粒子，手柄还有短震动。
2 秒内连敲触发连击，最高 x5 金色徽章；
「今日 N 击」实时计数，统计窗口里也有木鱼总数。
木鱼音效可以单独关掉——静音后计数、连击、光效、震动全都照常，安静场合也能玩。
木鱼还能在 0.8–1.4 倍之间缩放：A−/A+、滑块或双指张合都行。

🍅 左边是完整番茄钟
25/5、50/10 一键选，也能 1–120 分钟自定义专注；
短休 1–30 分钟、长休 5–60 分钟可调，每 4 个专注块自动长休，轮次 2/4/6 可配。
计时在独立节拍上跑，暂停、切后台、回前台都不丢状态。

🌧 五轨白噪音随便叠
雨、林鸟、风是 CC0 素材，白噪、棕噪是固定种子脚本合成；
五条轨道独立开关和音量，800ms 淡入淡出，
雨声+林鸟+木鱼声可以一起开，混搭意外地治愈。

🌬 休息时还有呼吸引导
方块 4-4-4-4、4-7-8、共振 5.5 次/分三种模式，
呼吸环带着吸气呼气，相位切换有轻铃提示。

📊 第二扇窗口记录坚持
今日专注分钟、番茄数、连续打卡天数、木鱼击数四大数字，
近 7 天柱状图、可翻页月历打卡、最近 20 条记录。

🔒 最让我安心的三点
✅ 完全离线：不声明任何权限，连 INTERNET 都没有，系统层面就无法联网
✅ 无账号：打开即用，不用注册登录
✅ 无数据收集：没有遥测、广告、崩溃上报、云同步；记录只在应用私有目录，allowBackup=false，卸载即清除，也能应用内清空

默认简体中文，一键切 English；
60dp 大点击热区、1.15× 大字号、高对比实底、减少动效，长时间佩戴也照顾到；
眼动捏合、手柄、键盘三种操作完全等价，注视不稳时键盘全程兜底。

代码 MIT 开源，仓库地址放置顶评论啦～
PICO Vibe Lab 版本的图标、海报和 7 张详情图都已备齐，上架进度会在评论区更新。
笔记里的界面图是应用 Compose UI 的真实渲染帧（不是头显实拍），真机录屏补拍后也会发。

你专注时有什么小怪癖？敲木鱼、转笔还是必须有白噪音？评论区聊聊～

### 2.3 标签（直接复制）

#PICO #PICOSpacePro #VR #VR应用 #番茄钟 #电子木鱼 #木鱼 #专注神器 #自律 #效率工具 #白噪音 #呼吸引导 #离线App #无账号 #开源软件 #独立开发 #数字极简 #学习打卡 #PICO应用

### 2.4 配图顺序（9 图）

- 封面：`store/poster-2560x1440.jpg`（横版海报）或 `store/square-poster-1024.jpg`（方图，小红书信息流更稳）
- 图 2：`store/screens/real-desk-overview-zh.png`（计时环与木鱼同屏，核心证据）
- 图 3：`store/screens/real-desk-fish-strike-zh.png`（木鱼特写、今日 36 击、连击 x5）
- 图 4：`store/screens/real-desk-running-zh.png`（25/5 专注运行中）
- 图 5：`store/screens/real-soundscape-mix-zh.png`（五轨混音）
- 图 6：`store/screens/real-break-breath-zh.png`（方块 4-4-4-4 呼吸）
- 图 7：`store/screens/real-stats-top-zh.png`（四大数字+7 日柱状图）
- 图 8：`store/screens/real-stats-week-zh.png`（2026 年 12 月历打卡）
- 图 9：`store/detail-1.jpg`（木鱼详情图）

> 事实依据：正文功能点全部来自 `focusspace-xr/README.md`「功能」节与 `PRIVACY.md`；配图文件均已在 2026-12-04 核对存在于 `/Users/ln/Developer/Personal/focusspace-xr/store/screens/` 与 `store/`。

---

## 3. X（Twitter）英文帖

### 3.1 主帖（X 字符口径约 272/280，URL 按 t.co 23 字符计；发布框以实时计数为准）

FocusSpace for PICO Space Pro: Pomodoro timer + original wooden fish on ONE spatial screen. Gaze-pinch to tap: synth tones, rebound, gold particles, haptics, 2s combos. Fully offline, no account, no INTERNET permission, no tracking. MIT open source

https://github.com/Boulea7/focusspace-xr

配图建议：`store/screens/real-desk-running-en.png`（英文双栏同屏运行帧，帧内英文为 `Focusing / Round 1 / 4 / 36 taps today / Combo x5`，已逐帧核对）或 `store/detail-2.jpg`；图片 alt 文本见 3.3。

### 3.2 可选 Thread（主帖后连发 3 条）

1/ What's inside: 25/5 & 50/10 presets plus 1–120 min custom focus; 1–30 min short breaks, 5–60 min long breaks, long break every 4 blocks (rounds 2/4/6). The 200 ms tick survives pause, background and resume.

2/ The wooden fish is the biggest interactive piece: three synthesized timbres (Clear / Deep / Chime), 180 ms rebound, gold halo + particles, short haptics, today's tap count and 2-second combos up to x5. Sound can be muted independently — counting and combos keep working. Scale 0.8–1.4 via pinch, slider or [ / ].

3/ Also: a 5-track mixer (rain / birds / wind CC0 + synthesized white & brown noise, 800 ms fades), breathing guides (box 4-4-4-4, 4-7-8, resonant 5.5/min), and a second stats window with KPIs, 7-day chart and calendar check-ins. ZH/EN, 60 dp targets, large-text mode. Eye-gaze, controller and keyboard all work. MIT licensed. PICO Vibe Lab listing status: check the repo for updates.

Hashtags（选 2–3 个）：#PICO #XR #Productivity #Pomodoro #OpenSource #Focus

### 3.3 图片 Alt 文本

- 首图（`real-desk-running-en.png`）："FocusSpace running on PICO Space Pro: a blue Pomodoro ring shows 20:48, Focusing, Round 1 of 4 on the left; an original warm-wood wooden fish on the right shows 36 taps today and a gold Combo x5 badge in a white liquid-glass spatial window."
- 木鱼图（`real-desk-fish-strike-zh.png` 可配英文说明）："Original warm-wood wooden fish close-up with three synthesized timbre options and a 0.8–1.4 scale control; 36 taps today, combo x5."

> 事实依据：英文文案与 `store/screens/real-desk-running-en.png` 帧内英文一致（`store/README.md` 帧清单）；功能点来源同第 0 节清单；「no INTERNET permission」对应 `PRIVACY.md` §1。

---

## 4. 30 秒短视频分镜表（竖版 9:16 为主，可裁 16:9）

> 制作口径：现有素材全部是仓库内 Compose 真实渲染帧/海报（静态帧可做推拉摇移与局部放大动效）；标注「真机占位」的镜头需维护者本人在 PICO Space Pro 上录屏/实拍后替换，不得用渲染帧冒充真机画面。背景音乐用免版税或自制，不使用第三方 IP 音乐；字幕字体可用仓库自带 Noto Sans SC（SIL OFL 1.1，路径 `/Users/ln/Developer/Personal/focusspace-xr/tools/fonts/NotoSansSC-VF.ttf`，来源 `store/README.md`）。

| 时间 | 镜头画面 | 字幕 / 旁白（中文） | 声音 | 素材与事实依据 |
| --- | --- | --- | --- | --- |
| 0:00–0:03 | 黑场起，暖木木鱼特写快速推近，一次敲击金光爆开、`+1` 浮起；大字砸屏 | 字幕：番茄钟 + 木鱼，同屏了 | 一声清亮木鱼「咚」+ 轻脆粒子音 | `store/detail-1.jpg`、`store/screens/real-desk-fish-strike-zh.png`；敲击反馈见 `docs/ROADSHOW.md` §2.2 S5 |
| 0:03–0:08 | W1 双栏首屏缓慢横移+推近，左右各画一个高亮框：左蓝色计时环 `20:48 / 专注中 / 第 1/4 轮`，右木鱼卡 `今日 36 击 / 连击 x5` | 旁白：PICO Space Pro 里，左边番茄钟，右边电子木鱼，一扇窗口同时在 | 轻快底乐起；木鱼连击声点缀 | `store/screens/real-desk-overview-zh.png`、`store/detail-2.jpg`；双栏几何见 `store/README.md` 首帧行 |
| 0:08–0:14 | 木鱼特写连敲 5 次：鱼身回弹、金光环粒子、连击徽章 x2→x5 依次弹出；切到「木鱼音效」开关关闭态，再敲一次，计数仍 +1 | 字幕：注视捏合就敲｜三种音色｜2 秒连击 x5｜静音不影响计数 | 连续木鱼声（清亮音色）+ 连击上行音；开关处一声轻嗒 | `real-desk-fish-strike-zh.png`、`real-desk-fish-sound-zh.png`；180ms 回弹/2 秒连击/静音语义见 README「功能」节 |
| 0:14–0:19 | 左栏计时环蓝色进度倒数；快速切配置行 `25/5`、`50/10`、`自定义 1–120 分钟`；暂停→继续环无缝接续（真机占位镜头优先） | 字幕：25/5、50/10、1–120 分钟自定义；暂停切后台不丢时间 | 底乐持续；暂停/继续轻提示音（应用完成/提示音为 CC0 或合成，勿加不存在的滴答声） | `real-desk-running-zh.png`、`real-config-locked-zh.png`；200ms 节拍与状态恢复见 README「功能」节 |
| 0:19–0:24 | 右栏声景卡：打开「雨」「林鸟」，音量条拖到 40%/50%；顺势切休息呼吸环方块 4-4-4-4，相位字「吸气 2」 | 字幕：五轨白噪音任意混音｜休息呼吸 4-4-4-4 / 4-7-8 | 雨声、林鸟淡入（800ms）；呼吸相位轻铃 | `real-soundscape-mix-zh.png`、`real-break-breath-zh.png`；五轨与呼吸模式见 README「功能」节 |
| 0:24–0:27 | W2 统计窗快切：四大数字 `128 分钟 / 6 番茄 / 28 天 / 36 木鱼` 与 7 日柱状图，再切 12 月历打卡格；随后三张徽章卡依次砸入：完全离线 / 无账号 / 零网络权限 | 字幕：统计窗记录每一天；完全离线 · 无账号 · 不申请网络权限 | 音乐上扬；徽章落定三声轻鼓点（自制音效） | `real-stats-top-zh.png`、`real-stats-week-zh.png`；零权限事实见 `PRIVACY.md` §1 |
| 0:27–0:30 | 回到 W1 双栏首屏定帧，叠品牌字「专注舱 FocusSpace」+ GitHub 地址卡 +「MIT 开源」角标；最后一声木鱼收尾 | 字幕：专注舱 FocusSpace｜开源地址见置顶评论｜PICO Space Pro | 一声木鱼「咚」收尾，底乐淡出 | `store/poster-2560x1440.jpg`；仓库 <https://github.com/Boulea7/focusspace-xr>（2026-12-04 核验 PUBLIC） |

**剪辑备注：**
- 竖版 1080×1920：横版 2240×1440 帧不要拉伸，置于同帧模糊放大背景或白色玻璃底板上，界面帧占画面宽度约 92%；字幕放在上下安全区（避开平台右侧点赞栏与底部文案区）。
- 全片不出现「真机实拍」字样，除非 0:14–0:19 等镜头已替换为 Space Pro 实录；使用渲染帧的版本建议在简介注明「界面为应用真实 Compose 渲染帧」。
- 若要做 B 站横版 16:9 版本，直接按分镜顺序用 2560×1440 详情图/海报，节奏不变。

---

## 5. 封面文案

### 5.1 竖版短视频封面（9:16，1080×1920；底图建议 `real-desk-overview-zh.png` 局部放大或 `square-poster-1024.jpg`）

- 主标题（大字，≤10 字，占封面宽度 70% 以上）：**番茄钟 × 木鱼 同屏**
- 副标题（中字，一行）：PICO 专注舱 · 完全离线 · 无账号
- 角标（小胶囊）：MIT 开源
- 备选主标题：
  1. 敲木鱼，也能专注
  2. 这扇窗口里有番茄钟和木鱼
  3. 零权限的 VR 专注舱
  4. 专注时敲一敲木鱼
- 配色：品牌蓝 `#2E5BFF`（来源：`store/README.md` 图标管线 `--accent '#2E5BFF'`）+ 暖木色 + 白底液态玻璃；文字用 Noto Sans SC 粗体。

### 5.2 横版封面 / B 站视频封面（16:9，可直接用 `store/poster-2560x1440.jpg`，其上已有标题「专注舱 / FocusSpace」）

- 封面主文案：**专注舱 FocusSpace**
- 封面副文案（二选一）：
  1. 番茄钟 + 原创电子木鱼，同一扇空间窗口
  2. 完全离线 · 无账号 · 零网络权限 · MIT 开源
- 若视频已补真机素材，封面可换 Space Pro 实拍帧并在标题写「PICO Space Pro 实机体验」；在此之前不要使用「实机/真机」字样。

### 5.3 小红书封面图上文字（与 2.1 标题配套）

- 主标：**木鱼+番茄钟同屏了**
- 贴纸条：`完全离线` `无账号` `MIT开源` 三枚小标签错落排布，不遮挡右侧木鱼与左侧计时环。

---

## 6. 置顶评论

### 6.1 B 站动态 / 视频评论区（通用版）

> 置顶补充几点：
> 1）开源仓库（代码 MIT，含 README、隐私说明、测试与海报生成脚本）：https://github.com/Boulea7/focusspace-xr
> 2）适配 PICO Space Pro（PICO OS 6）；操作三通道等价：注视捏合 / 手柄扳机 / 键盘（Space 开始暂停、K 敲木鱼、S 统计、G 设置、[ ] 缩放、Esc 返回）。
> 3）完全离线、无账号、不申请网络权限；专注记录只存本机，设置里可一键清空。
> 4）本动态/视频中的界面图是应用 Compose UI 的 JVM 真实渲染帧，不是头显真机截图；Space Pro 真机录屏补拍后会在本评论区更新。
> 5）PICO Vibe Lab 上架状态以 PICO 官方页面为准：{{PICO 商店链接}}（上线后替换）。
> 反馈欢迎到仓库 Issues；隐私与数据说明见 {{隐私政策网址}}（运营主体：{{发行主体}}；联系邮箱：{{联系邮箱}}）。

### 6.2 小红书评论区（短版）

> 置顶：仓库在这里👉 https://github.com/Boulea7/focusspace-xr （MIT 开源，代码和物料脚本都公开）。图里是应用真实渲染帧不是头显实拍哦，真机视频在路上～ PICO 商店上架后第一时间来更新链接。功能问题或建议直接评论，也可以去仓库提 Issue！

### 6.3 X 置顶回复（英文）

> Repo & docs (MIT): https://github.com/Boulea7/focusspace-xr
> The UI frames shown are real Compose renders on the JVM, not headset captures; real Space Pro footage is coming. Fully offline, no account, no INTERNET permission. PICO Vibe Lab listing link: {{PICO_STORE_LINK}}. Questions? Open an issue.

---

## 7. 发布前核对清单

- [ ] 替换或删除全部占位符：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`、`{{PICO 商店链接}}` / `{{PICO_STORE_LINK}}`。
- [ ] 在 PICO Vibe Lab 控制台与 PICO 商店页面核对上架状态（当前 `vibelab.yaml` `app.id: null`，状态待核）；若已上架，把各平台 CTA 从仓库链接改为商店链接并保留仓库链接。
- [ ] 视频若使用真机录屏，替换分镜表中「真机占位」镜头；若仅用渲染帧，简介保留「界面为 Compose 真实渲染帧」说明，不写「真机实拍」。
- [ ] 配图从 `/Users/ln/Developer/Personal/focusspace-xr/store/` 选取（本内容包只产出文案，不复制素材、不执行 adb、不推送）。
- [ ] X 主帖发布框复核字符数（本稿约 272/280 加权字符）；小红书标题按发布端实际字数限制微调。
- [ ] 评论区预备键位应答：`Space/Enter` 主操作、`K` 木鱼、`S` 统计、`G` 设置、`[`/`]` 缩放、`Esc` 返回（来源：README「三通道操作与键盘映射」）。
- [ ] 全稿复查：无第三方游戏/影视 IP 名称与美术；无个人信息；数字与第 0 节事实清单一致；不确定项标「待核」。

---

*来源汇总：`/Users/ln/Developer/Personal/focusspace-xr/README.md`、`/Users/ln/Developer/Personal/focusspace-xr/store/README.md`、`/Users/ln/Developer/Personal/focusspace-xr/PRIVACY.md`、`/Users/ln/Developer/Personal/focusspace-xr/vibelab.yaml`、`/Users/ln/Developer/Personal/focusspace-xr/docs/ROADSHOW.md`；公开仓库 <https://github.com/Boulea7/focusspace-xr>（2026-12-04 核验 PUBLIC、HTTP 200、无 Release/tag）。本文件为营销文案草稿，所有发布动作由维护者本人执行。*
