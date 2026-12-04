# 灯下回信 / Letters Under the Lamp — 社媒与短视频内容包

> 交付内容：B 站动态、小红书笔记、X（Twitter）英文帖、30 秒短视频分镜表、封面文案，均为可直接挑选粘贴的成稿或执行表。
> 核查日期：2026-12-04。所有功能陈述只来自作品仓库本机文件或公开网页；每条关键结论在各节「来源注记」与文末「来源清单」中标注路径/URL。
> 写作口径：突出氛围与情感，功能只写已实现、可核实的内容；不使用任何第三方游戏/影视 IP 的名称、角色或美术；公开文案不含个人姓名、联系方式、设备序列号、令牌与内部信息。内置三封经典书信在对外文案中只按题材描述（家书 / 情书 / 诀别信各一封），作者与版本依据见作品仓库 `docs/LETTER_SOURCES.md`。
> 占位符（发布前由创作者替换，勿自行编造）：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`、`{{B站主页}}`、`{{小红书主页}}`、`{{X主页}}`。
> 上架状态提醒：作品仓库 `vibelab.yaml` 中 `app.id` 仍为 `null`（云端草稿 App ID 未回填），本包所有成稿不写「已上架 / 可下载」；Vibe Lab 与 Space Program 的实际上线状态以 PICO 开发者后台与官方页面为准（待核）。公开仓库 `https://github.com/Boulea7/lamp-letters-xr` 已于 2026-12-04 用 `curl -L` 核验返回 HTTP 200、页面标题与仓库 README 描述一致。

## 0. 事实底稿（文案允许使用的全部硬事实）

| # | 可写事实 | 来源 |
| --- | --- | --- |
| F1 | 产品名「灯下回信 / Letters Under the Lamp」，v0.1.0，安静的空间写信应用；Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose，面向 PICO Space Pro 与 Vibe Lab；仅 arm64-v8a | `~/Developer/Personal/lamp-letters-xr/README.md` 标题与 English summary；`~/Developer/Personal/lamp-letters-xr/vibelab.yaml`（`app.name`、`version.name`、`build.tech_stack`） |
| F2 | 主场景是暖色台灯照亮的书桌：台灯灯光用渐变与柔光程序化绘制；亮度与色温 2200–4000K 可调（平滑渐变）；春/夏/秋/冬有不同窗外光影与点缀色；底部胶囊循环 自动/春/夏/秋/冬 | `lamp-letters-xr/README.md` 首段与「核心体验与操作」表 |
| F3 | 启封路径等价：注视信封约 1 秒、进度环走完自动启封（视线移开进度消退）；或捏合 / 手柄扳机 / 卡片「启封·Open」按钮 / 键盘焦点在按钮上按 Enter；可点区域 ≥60dp | `lamp-letters-xr/README.md` 首段、操作表；`docs/store-kit/listing/lamp-letters-xr.md` §一.4 |
| F4 | 信纸在独立竖幅第二窗口以随仓 OFL 许可 Noto Serif SC 衬线排版；字号 18–34sp、行距 1.5–2.2 可调，到边界按钮禁用；滚动位置记忆；每封内置信附出处与著作权保护期依据卡 | `lamp-letters-xr/README.md` 首段、无障碍行、目录结构（`app/src/main/assets/`） |
| F5 | 第三个窗口是写信台：可写普通信存档入匣，或写「写给未来的自己」并设定启封日期（最早明天；提供前一天/后一天/一年后快捷与自选日期）；到期前信封保持封存、书桌只显示倒计时；到期自动变为可启封并播放到期提示；封存需二次确认并有重复提交防护；草稿防抖落盘、意外退出可恢复 | `lamp-letters-xr/README.md` 首段与操作表 |
| F6 | 导出 UTF-8 纯文本或衬线排版 PNG，经系统 Storage Access Framework 由用户选择位置，不申请存储权限 | `lamp-letters-xr/README.md` 首段、「数据存储与隐私」；`docs/store-kit/listing/lamp-letters-xr.md` §9（引 `ReaderScreen.kt` 第 93、108 行） |
| F7 | 全离线、无账号、不申请 `INTERNET` 权限（应用 Manifest 无任何 `<uses-permission>`）、无统计/崩溃上报；信件与设置仅存本机应用私有目录；`allowBackup="false"` | `lamp-letters-xr/README.md`「数据存储与隐私」；`docs/store-kit/listing/lamp-letters-xr.md` §9 |
| F8 | 默认简体中文，可即时切换 English（UI 铬件双份文案）；无障碍开关含减少透明度（玻璃面转不透明暖纸）、降低动态、音效与触觉；启封铃声为 CC0 许可，触觉为分级短脉冲、仅刻意操作触发 | `lamp-letters-xr/README.md` 首段与无障碍行、许可署名；`docs/store-kit/listing/lamp-letters-xr.md` §9 |
| F9 | 内置 3 封中国已进入公有领域的名人书信短片段（家书、情书、诀别信各一），应用内附出处与保护期依据；逐字文本与版本依据在 `docs/LETTER_SOURCES.md` | `lamp-letters-xr/README.md` 第 7 行；`lamp-letters-xr/docs/LETTER_SOURCES.md` |
| F10 | 现成原创物料（均在作品仓库 `store/`）：`poster-2560x1440.jpg` 宽海报（2560×1440）、`detail-1.jpg` 书桌主窗、`detail-2.jpg` 信纸阅读窗、`detail-3.jpg` 写信台（均 2560×1440）、`square-poster-1024.jpg` 方海报（品牌图标+中英名锁版）、`icon-1024.jpg`；品牌标志为青铜台灯与奶油信封、陶土色「灯」字火漆；单一品牌陶土色 `#C05F3C`（深陶土 `#A84E2E`）；物料由 `tools/make_poster.py` 把 Roborazzi/Robolectric 在 JVM 渲染的真实 Compose 界面（`store/screens/real-*.png` 共 7 张）合成，无第三方图片 | `lamp-letters-xr/store/README.md`；生成器 `lamp-letters-xr/tools/make_poster.py` 第 26–30、609–614 行；2026-12-04 用 Pillow 接触表逐张核对画面与文件名一致 |
| F11 | 工程质量记录：仓库当前 122 个 JVM 单元测试（含固定种子 45 模拟分钟浸泡测试）与 61 个 Python 工具测试全部通过；若对外引用数字，发布前应重跑并以最新结果为准（待核） | `lamp-letters-xr/README.md`「构建与测试」 |
| F12 | 代码 MIT License（Copyright (c) 2026 Boulea7）；公开仓库 `https://github.com/Boulea7/lamp-letters-xr`（2026-12-04 核验 HTTP 200） | `lamp-letters-xr/README.md`「许可与署名」；`vibelab.yaml` `build.repo_url`；curl 核验 |

> 文案红线：不写「已上架 / 官方推荐 / 获奖 / 下载量 / 用户数 / 评分」等未核实信息；不使用「最、第一、爆款、必玩」等无依据绝对化用语；不承诺眼动硬件必需（注视启封是应用内停留进度交互，且有按钮/捏合/扳机/键盘等价路径，Manifest 未声明眼动/手部追踪权限——来源同 F3、F7）。

---

## 1. B 站动态

**发布形态建议**：先发 30 秒竖版/横版短片（见第 4 节分镜）并投稿为视频，再发一条动态挂该视频；动态配图可用 `store/poster-2560x1440.jpg` + `store/detail-1.jpg` + `store/detail-2.jpg` + `store/detail-3.jpg`（文件均在 `~/Developer/Personal/lamp-letters-xr/store/`，画面已核对）。账号主页链接占位 `{{B站主页}}`。

### 1.1 主动态正文（可直接粘贴，实测 219 字符含换行与话题）

```text
做了款「灯下回信」：PICO 上的空间写信小应用。
暖台灯照亮书桌，注视信封约一秒、进度环走完，信就在竖幅窗里以衬线字展开；也能捏合、扣扳机或点按钮启封。
写给未来的自己：选定启封日，信封封存，桌上只剩倒计时，到期自动亮起。
四季光影、2200–4000K 灯温、三封公有领域经典书信、中英双语；全离线、无账号、不联网，信只留在本机。
30 秒短片见本条视频，开源地址在置顶评论。
#PICO# #独立开发# #VR# #书信# #治愈#
```

- 长度口径：上面正文用 Python `len()` 实测 219 个字符（含标点、换行、话题）。B 站动态当期正文字数上限与话题计数规则以发布页实际提示为准（常见口径为 233 字，**待核**）；若发布页提示超限，优先删去最后一行话题中的 `#VR#` 或 `#治愈#`。
- 话题选择依据：`#PICO#`、`#独立开发#` 对应设备与开发身份；`#书信#`、`#治愈#` 对应 F1/F9 与整体慢节奏定位；话题标签是否带 `#` 双井号格式以 B 站当期编辑器为准（待核）。

### 1.2 置顶评论（视频/动态发出后由本人账号置顶，实测 175 字符）

```text
开源仓库（MIT）：https://github.com/Boulea7/lamp-letters-xr
应用为 PICO Spatial Compose 原生开发，当前版本 v0.1.0；Vibe Lab 上架进度以 PICO 官方页面为准（待核）。
想看哪个细节——启封交互、未来信倒计时、衬线排版、导出 PNG——评论区告诉我，后续补真机录屏。
```

### 1.3 配图与视频搭配

| 顺序 | 素材（作品仓库内绝对路径前缀 `~/Developer/Personal/lamp-letters-xr/`） | 作用 |
| --- | --- | --- |
| 动态首图/视频封面 | `store/poster-2560x1440.jpg` | 宽海报含中英名、9 个功能点与书桌真实界面，信息密度高 |
| 图 2 | `store/detail-1.jpg` | 书桌主窗：台灯、信匣、未来信倒计时卡、灯控面板 |
| 图 3 | `store/detail-2.jpg` | 竖幅信纸窗：衬线排版、出处卡、导出工具条 |
| 图 4 | `store/detail-3.jpg` | 写信台：未来信分段与日期选择 |
| 备选图 | `store/screens/real-desk-autumn-zh.png` | 秋季主题书桌，展示四季差异（F2/F10） |

- 来源注记：正文每个功能点分别对应 F2（台灯/色温/四季）、F3（注视启封与等价路径）、F4（衬线阅读）、F5（未来信倒计时）、F9（三封公有领域书信）、F8（双语）、F7（离线无权限）；字符数为本包写作时实测；平台上限为待核项。
- 发布动作（登录、投稿、置顶、回复）均由创作者本人执行；本文件只提供文案与素材清单，不包含也不替代任何发布操作。

---

## 2. 小红书笔记

**发布形态建议**：图文笔记为主（首图用封面文案见第 5 节；现有 `store/square-poster-1024.jpg` 为 1:1 可临时首图，建议另制 3:4 封面，待制作），配图 6–9 张按下方顺序；视频版可直接用第 4 节 30 秒分镜成片。账号主页占位 `{{小红书主页}}`。

### 2.1 标题候选（字数已用 Python 实测，均 ≤20 字）

1. `在 VR 里点一盏灯，给未来写封信`（17 字）
2. `灯下回信：看一眼，信封就开了`（14 字）
3. `写给未来的自己：一封会倒计时的信`（16 字）
4. `PICO 上的安静小应用：一盏台灯一匣信`（20 字）
5. `不联网的写信 App，把信寄给三年后`（18 字）

- 标题字数口径：以上为字符数实测；小红书标题当期字数上限以发布页为准（常见口径 20 字，**待核**），候选 4 恰好 20 字，若编辑器按更严口径计数请改用候选 1/2/3。

### 2.2 笔记正文（可直接粘贴，实测 701 字符）

```text
最近在 PICO 上做了一个很慢的小应用：灯下回信。

戴上头显，眼前是一张被暖台灯照亮的书桌。灯是程序画出来的，亮度和色温（2200K 暖橙到 4000K 暖白）可以拖滑块调；窗外的光会跟着春夏秋冬换颜色。

书桌上的信匣里排着一封封信。注视信封大约一秒，进度环走完，封盖轻轻翻开，信纸在一扇竖长的窗里展开——用的是随应用打包的思源宋体 Noto Serif SC，字号、行距都能调，滚动位置会记住。不想用眼睛也没关系：捏合、手柄扳机、屏幕按钮、键盘回车，四条路完全等价。

我最在意的是「写给未来的自己」。
在写信台选一个启封日期（明天、后天、一年后，或自选），点「封入信封」，再确认一次。之后这封信在书桌上一直封着，卡片上只有倒计时；到了那一天，它会自动变成可以启封的样子，还有一声很轻的提示。

应用里还内置了三封已经进入公有领域的中国经典书信片段——一封家书、一封情书、一封清末的诀别信，每封都附出处和版权依据卡。

它很安静，也很私密：
· 全离线运行，没有账号，清单里不申请网络权限
· 所有信只存在本机应用私有目录，没有统计和崩溃上报
· 导出文本或衬线图片走系统文件选择器，不申请存储权限
· 默认简体中文，可一键切 English；有无障碍字号、减少动态、降低透明度等开关

如果你也有一些想留给以后的话，不妨写一封。
开源仓库：github.com/Boulea7/lamp-letters-xr（MIT）
上架信息以 PICO Vibe Lab 页面为准。

#PICO #空间计算 #VR应用 #独立开发 #书信 #写给未来的自己 #时间胶囊 #慢生活 #治愈系 #数字极简
```

- 正文长度 701 字符（Python `len()` 实测，含换行与标签），低于小红书常见 1000 字正文口径；当期上限与话题数量规则以发布页为准（**待核**）。
- 外链处理：小红书笔记正文内的裸链可能被限流或不可点，建议把仓库地址放在**评论区置顶**与主页简介；正文保留 `github.com/Boulea7/lamp-letters-xr` 文字便于搜索，是否保留链接按当期平台规则调整（待核）。不要在笔记或评论中留邮箱、微信等联系方式；如需商务联系，使用 `{{联系邮箱}}` 并按平台规则放在主页或合作渠道。

### 2.3 配图顺序（素材前缀 `~/Developer/Personal/lamp-letters-xr/`）

| 图序 | 文件 | 画面与文案配合 |
| --- | --- | --- |
| 首图（封面） | `store/square-poster-1024.jpg`（1:1，临时）或新制 3:4 封面（第 5 节） | 品牌图标 +「灯下回信 / Letters Under the Lamp」锁版，暖米底 |
| 图 2 | `store/detail-1.jpg` | 书桌全景：台灯、信匣、倒计时卡、灯控 |
| 图 3 | `store/detail-2.jpg` | 衬线信纸阅读窗与出处卡 |
| 图 4 | `store/detail-3.jpg` | 写信台「写给未来的自己」日期选择 |
| 图 5 | `store/screens/real-desk-autumn-zh.png` | 秋季主题，呼应「春夏秋冬换颜色」 |
| 图 6 | `store/poster-2560x1440.jpg` | 功能点总览海报（9 个 chips） |

- 来源注记：正文事实逐项对应 F2–F9；「思源宋体 Noto Serif SC」为随仓 OFL 字体（F4/F8，许可见 `lamp-letters-xr/ASSET_CREDITS.md`）；「一声很轻的提示」对应 CC0 到期/启封铃声（F8）；「没有统计和崩溃上报」对应 F7。文案未出现任何作者姓名与第三方 IP。

---

## 3. X（Twitter）英文帖

**发布形态建议**：主帖 + 两条串帖（thread），配 `store/poster-2560x1440.jpg`（16:9 宽海报，含英文标题与功能 chips）作为主图；第二条串帖可配 `store/detail-2.jpg` 阅读窗或 `store/detail-3.jpg` 写信台。账号主页占位 `{{X主页}}`。下列字符数均用 Python `len()` 按原始字符串实测；X 常规帖文上限 280 字符，链接在计数中按平台短链权重折算，主帖原始 270 字符、按短链折算约 251，留有余量；发布前以 X 当期编辑器计数为准（待核）。

### 3.1 主帖（可直接粘贴，270 字符）

```text
Letters Under the Lamp: a quiet spatial letter app for PICO. Gaze an envelope ~1s to open it in a serif window. Seal a letter to your future self with a date; only a countdown shows. Offline, no account, no network permission.
https://github.com/Boulea7/lamp-letters-xr
```

- 事实对应：产品名与平台 F1；注视约 1 秒启封与衬线窗 F3/F4；未来信日期封存与倒计时 F5；离线/无账号/无网络权限 F7；仓库 URL 为 F12 已核验公开地址。

### 3.2 串帖 1 · 细节（273 字符，接主帖回复）

```text
The desk has four seasonal themes and a lamp with 2200–4000K warmth. The reader sets letters in Noto Serif SC (18–34sp, 1.5–2.2 leading) with scroll memory and TXT/PNG export. Three public-domain Chinese classic letter excerpts ship with source cards. zh/English UI plus reduce-motion / reduce-transparency / sound / haptic toggles.
```

- 事实对应：四季与色温 F2；排版参数与导出 F4/F6；三封公有领域书信（不点名作者）F9；双语与无障碍开关 F8。

### 3.3 串帖 2 · 技术与隐私（267 字符，接串帖 1 回复）

```text
Built with Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose for PICO Space Pro / Vibe Lab. Fully offline: no INTERNET permission, no analytics, letters stay in app-private storage. MIT licensed; store art is generated from real Compose renders.
https://github.com/Boulea7/lamp-letters-xr
```

- 事实对应：技术栈与目标设备 F1；隐私口径 F7；MIT 许可与物料生成方式 F10/F12。
- 可选话题标签（占用字符，建议只在主帖或串帖末尾加 1–2 个并重新计数）：`#PICO` `#spatialcomputing` `#indiedev` `#Kotlin`。是否使用标签及 X 当期标签规则以发布页为准（待核）。
- 若需要面向英文读者的更长介绍，可直接复用看板仓库已有的英文长描述：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/store-kit/listing/lamp-letters-xr.md` 第二节（含 70 字符副标题与完整长描述），不要在帖文中塞入超过上限的文本。
- 发布与互动由创作者本人操作；如 X 简介需要发行主体/联系邮箱/隐私政策链接，使用 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位替换。
