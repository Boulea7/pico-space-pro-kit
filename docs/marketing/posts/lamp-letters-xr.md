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
| F6 | 导出 UTF-8 纯文本或衬线排版 PNG，经系统 Storage Access Framework 由用户选择位置，不申请存储权限 | `lamp-letters-xr/README.md` 首段、「数据存储与隐私」；`docs/store-kit/listing/lamp-letters-xr.md` §9（引 `ReaderScreen.kt` 第 99、114 行，与源码 `CreateDocument` 行号一致） |
| F7 | 全离线、无账号、不申请 `INTERNET` 权限（应用 Manifest 无任何 `<uses-permission>`）、无统计/崩溃上报；信件与设置仅存本机应用私有目录；`allowBackup="false"` | `lamp-letters-xr/README.md`「数据存储与隐私」；`docs/store-kit/listing/lamp-letters-xr.md` §9 |
| F8 | 默认简体中文，可即时切换 English（UI 铬件双份文案）；无障碍开关含减少透明度（玻璃面转不透明暖纸）、降低动态、音效与触觉；启封铃声为 CC0 许可，触觉为分级短脉冲、仅刻意操作触发 | `lamp-letters-xr/README.md` 首段与无障碍行、许可署名；`docs/store-kit/listing/lamp-letters-xr.md` §9 |
| F9 | 内置 3 封中国已进入公有领域的名人书信短片段（家书、情书、诀别信各一），应用内附出处与保护期依据；逐字文本与版本依据在 `docs/LETTER_SOURCES.md` | `lamp-letters-xr/README.md` 第 7 行；`lamp-letters-xr/docs/LETTER_SOURCES.md` |
| F10 | 现成原创物料（均在作品仓库 `store/`）：`poster-2560x1440.jpg` 宽海报（2560×1440）、`detail-1.jpg` 书桌主窗、`detail-2.jpg` 信纸阅读窗、`detail-3.jpg` 写信台（均 2560×1440）、`square-poster-1024.jpg` 方海报（品牌图标+中英名锁版）、`icon-1024.jpg`；品牌标志为青铜台灯与奶油信封、陶土色「灯」字火漆；单一品牌陶土色 `#C05F3C`（深陶土 `#A84E2E`）；物料由 `tools/make_poster.py` 把 Roborazzi/Robolectric 在 JVM 渲染的真实 Compose 界面（`store/screens/real-*.png` 共 10 张：7 张海报/detail 管线帧 + 3 张预览到期证据帧）合成，无第三方图片 | `lamp-letters-xr/store/README.md`；生成器 `lamp-letters-xr/tools/make_poster.py` 第 26–30、609–614 行；2026-12-04 用 Pillow 接触表逐张核对画面与文件名一致 |
| F11 | 工程质量记录：README「构建与测试」记载当前 141 个 JVM 单元测试（本次 grep `app/src/test` 的 `@Test` 注解亦为 141 个：129 个纯 JVM，含固定种子 45 模拟分钟浸泡测试；12 个 Robolectric 截图/导出测试）与 61 个 Python 工具测试；2026-12-04 用作品仓库 `/tmp/lamp-assets-venv` 实跑 `python -I -m unittest discover -s tools` 结果为 Ran 61 tests OK（JVM 套件本次未重跑）；若对外引用数字，发布前应重跑并以最新结果为准（待核） | `lamp-letters-xr/README.md`「构建与测试」；本次核对 grep `@Test` 与 Python 实跑 |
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

### 2.2 笔记正文（可直接粘贴，实测 700 字符）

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

- 正文长度 700 字符（Python `len()` 按可粘贴文本实测，含换行与标签），低于小红书常见 1000 字正文口径；当期上限与话题数量规则以发布页为准（**待核**）。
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

**发布形态建议**：主帖 + 两条串帖（thread），配 `store/poster-2560x1440.jpg`（16:9 宽海报，含英文标题与功能 chips）作为主图；第二条串帖可配 `store/detail-2.jpg` 阅读窗或 `store/detail-3.jpg` 写信台。账号主页占位 `{{X主页}}`。下列帖文长度均用 Python `len()` 按可粘贴文本实测：主帖 269 字符（含仓库链接，X 按短链权重折算约 250）、串帖 1 为 265 字符（无链接）、串帖 2 为 267 字符（含链接，折算约 248），均在 X 常规 280 字符上限内；发布前以 X 当期编辑器计数为准（待核）。

### 3.1 主帖（可直接粘贴，269 字符）

```text
Letters Under the Lamp: a quiet spatial letter app for PICO. Gaze an envelope ~1s to open it in a serif window. Seal a letter to your future self with a date; only a countdown shows. Offline, no account, no network permission.
https://github.com/Boulea7/lamp-letters-xr
```

- 事实对应：产品名与平台 F1；注视约 1 秒启封与衬线窗 F3/F4；未来信日期封存与倒计时 F5；离线/无账号/无网络权限 F7；仓库 URL 为 F12 已核验公开地址。

### 3.2 串帖 1 · 细节（265 字符，接主帖回复）

```text
Four seasonal themes; 2200–4000K adjustable lamp warmth. Noto Serif SC reader (18–34sp, 1.5–2.2 leading), scroll memory, TXT/PNG export. Three public-domain Chinese classic letters with source cards. zh/English UI; reduce-motion/transparency, sound, haptic toggles.
```

- 事实对应：四季与色温 F2；排版参数与导出 F4/F6；三封公有领域书信（不点名作者）F9；双语与无障碍开关 F8。

### 3.3 串帖 2 · 技术与隐私（267 字符，接串帖 1 回复）

```text
Built with Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose for PICO Space Pro / Vibe Lab. Fully offline: no INTERNET permission, no analytics, letters stay in app-private storage. MIT licensed; art from real Compose renders.
https://github.com/Boulea7/lamp-letters-xr
```

- 事实对应：技术栈与目标设备 F1；隐私口径 F7；MIT 许可与物料生成方式 F10/F12。
- 可选话题标签（占用字符，建议只在主帖或串帖末尾加 1–2 个并重新计数）：`#PICO` `#spatialcomputing` `#indiedev` `#Kotlin`。是否使用标签及 X 当期标签规则以发布页为准（待核）。
- 若需要面向英文读者的更长介绍，可直接复用看板仓库已有的英文长描述：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/store-kit/listing/lamp-letters-xr.md` 英文部分第二节（70 字符副标题，字符数已实测）与第四节（完整长描述），不要在帖文中塞入超过上限的文本。
- 发布与互动由创作者本人操作；如 X 简介需要发行主体/联系邮箱/隐私政策链接，使用 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位替换。

---

## 4. 30 秒短视频分镜表

**成片规格建议**：主版 9:16 竖屏 1080×1920（小红书 / B 站竖屏动态 / 抖音式分发），同步剪 16:9 横版 1920×1080（B 站视频 / X 配图视频）；总时长 30.0 秒，8 个镜头。画面素材优先用作品仓库已提交的真实界面渲染图与商店物料（F10），动态部分用 Ken Burns 推拉与后期进度环/文字动画；标注「待录」的镜头需真机或模拟器录屏后替换。全片不使用第三方 IP 画面与音乐；启封铃声可直接用应用内置的 CC0 铃声（`app/src/main/assets/`，来源 F8），背景音乐须选自 CC0/可商用曲库并保留许可记录（曲目待选）。

| 镜号 | 时间 | 画面与素材（`~/Developer/Personal/lamp-letters-xr/` 下） | 真实功能动作 | 屏幕字幕（中文） | 声音 / 节奏 |
| --- | --- | --- | --- | --- | --- |
| S1 | 0.0–3.0s | 黑场中一点暖光渐亮，推近品牌标志 `store/source/icon-source-1024.png` 或 `store/square-poster-1024.jpg` 中央台灯信封图标 | 无操作，氛围建立 | 你有多久，没写过一封信了？ | 极轻环境底噪；一声柔和灯亮音（自制/CC0，待选） |
| S2 | 3.0–7.0s | `store/detail-1.jpg`（书桌主窗）缓慢推近：程序化台灯、信匣信封卡、右侧灯控玻璃卡 | 展示书桌全景与「暖灯已亮，信封在等你」标题区 | 一盏台灯，一匣信 | 旁白第 1 句进入；节奏慢 |
| S3 | 7.0–12.0s | `store/screens/real-desk-default-zh.png` 信封卡特写；后期叠加进度环 0→满与封盖翻开动效（或「待录」真机注视启封录屏） | 注视约 1 秒进度环走完启封；角标列出等价路径 | 看一眼，约一秒，信就开了 | 应用内置 CC0 启封轻铃；可配一声轻触觉暗示音 |
| S4 | 12.0–17.0s | `store/detail-2.jpg` / `store/screens/real-reader-zh.png` 竖幅信纸窗：衬线正文淡入、A+/行距按钮与导出工具条特写 | 字号 18–34sp、行距 1.5–2.2 调节；滚动记忆；TXT/PNG 导出按钮可见 | 衬线字，慢慢读 | 纸张轻响（CC0/自制）；旁白第 2 句 |
| S5 | 17.0–22.0s | `store/detail-3.jpg` / `store/screens/real-writing-future-zh.png` 写信台：切「写给未来的自己」分段，日期选择器与「一年后」快捷按钮 | 填写标题/正文、选启封日期、点「封入信封」与二次确认 | 写一封给未来的信，约定启封的日子 | 轻微键盘声；旁白第 3 句 |
| S6 | 22.0–25.5s | 回到书桌未来信卡片：锁标与倒计时卡（优先「待录」真实新写信的倒计时画面；`detail-1.jpg` 左卡的「还有 2 天 10 小时 / 2026-12-07」是截图测试固定数据，用静帧时字幕不重复具体数字） | 未到期信封保持封存，注视不启动进度；点「详情」可看锁定面板 | 到期之前，它只替你守着一个日期 | 音乐铺底，留白 |
| S7 | 25.5–28.0s | 四季快切：`store/screens/real-desk-default-zh.png`（冬季）→ `store/screens/real-desk-autumn-zh.png`（秋季）；春/夏主题无现成渲染图，需用 `:app:recordStoreScreens` 补渲染或真机录屏（**素材待补**） | 底部胶囊循环 自动/春/夏/秋/冬，窗外光影与点缀色变化 | 春夏秋冬，灯都在 | 两次轻切音效，节奏略提 |
| S8 | 28.0–30.0s | 品牌收尾卡：`store/square-poster-1024.jpg` 或新制 9:16 尾卡，落「灯下回信 / Letters Under the Lamp」与仓库地址 | 无操作；信息收束 | 灯下回信 · 写给此刻，也写给未来 | CC0 轻铃收尾；音乐淡出 |

### 4.1 旁白完整稿（实测 112 字符，约 26–28 秒，留呼吸停顿）

```text
你有多久，没有写过一封信了。
在 PICO 里，有一张被暖灯照亮的书桌。看一眼信封，约一秒，信就开了；衬线的字，值得慢慢读。
写一封给未来的自己，定下日子，轻轻封存。在那之前，桌上只有倒计时。
灯下回信，全离线，信只属于你。
```

### 4.2 字幕与制作规范

- 字体：字幕与封面用字优先随仓 OFL 字体（Noto Serif SC 用于情感句、Noto Sans SC 用于功能说明），字体许可见 `~/Developer/Personal/lamp-letters-xr/ASSET_CREDITS.md`；不要使用未授权商业字体。
- 色彩：品牌陶土 `#C05F3C`、深陶土 `#A84E2E`、暖纸 `#FFFDF8`、墨色 `#23201A`/`#2E2920`；浅底小字用 `#5C5446` 等已达 WCAG AA 的组合（对比度口径来源 `lamp-letters-xr/store/README.md`「Contrast and glass rules」）。
- 安全区：竖版字幕置于下三分之一、避开各平台右侧点赞/评论栏与底部账号栏；关键信息距边缘 ≥ 80px（1080 宽口径）。
- 真实性：片中出现的每个交互都必须是应用真实路径（F3/F5）；不得用后期伪造不存在的按钮或效果；若使用 JVM 渲染静帧做动画，不得让画面表现出渲染图中没有的功能。
- 待补素材清单：① 真机/录屏的注视启封进度环动画；② 真实未来信倒计时（非测试固定数据）；③ 春、夏两季主题画面；④ 导出 PNG/TXT 的系统 SAF 选择器画面。补录流程可参考 `lamp-letters-xr/store/README.md`「Regenerate the store images」与「Real-headset captures」。

---

## 5. 封面文案

### 5.1 短视频 / B 站视频封面（横版 16:9，建议 1920×1080；可直接用 `store/poster-2560x1440.jpg` 裁切或重排）

主标题候选（大字，均 ≤9 字，按传播力排序）：

1. **看一眼，信就开了**（7 字，对应 F3 最具辨识度的空间交互）
2. **写给未来的自己**（7 字，与应用内分段同名，对应 F5）
3. **一盏灯，一匣信**（6 字，氛围最强，对应 F2/F10 图内标题口径）
4. **在 PICO 里慢慢写信**（6 个汉字加品牌名 PICO，点明设备与节奏）
5. **这封信，约定以后再拆**（9 个汉字，时间胶囊悬念）

副标题 / 角标（任选其一）：

- `灯下回信 Letters Under the Lamp · PICO 空间写信`
- `注视 1 秒启封 · 未来信倒计时 · 全离线`
- `暖色台灯下的三扇窗：书桌 · 信纸 · 写信台`

排版建议：以 `store/detail-1.jpg` 书桌暖光画面为底，主标题压左侧或上方留白区；深底用奶油 `#FFFDF8`，浅暖底用近黑墨 `#23201A`，强调词用深陶土 `#A84E2E`；文字对比度按 `store/README.md` 记录的 WCAG AA 口径执行。封面不叠加「爆款 / 必玩 / 第一」等无依据词。

### 5.2 小红书封面（竖版 3:4，建议 1080×1440，待制作；过渡期可用 `store/square-poster-1024.jpg`）

- 主标题候选（≤12 字符）：`给未来的自己写封信`（9 字）／`PICO 里的暖灯书桌`（11 字符，含 PICO 与空格；其中 6 个汉字）／`看一眼就拆开的信`（8 字）
- 副标题候选：`全离线 · 无账号 · 信只留在本机`（对应 F7）／`春夏秋冬，一盏灯的四季`（对应 F2）
- 画面建议：上半幅放品牌图标锁版（`store/square-poster-1024.jpg` 中央图标或 `store/icon-1024.jpg`），下半幅放 `store/detail-1.jpg` 书桌局部；标题用 Noto Serif SC 粗体，营造书信感；角标可加「PICO Space Pro / Vibe Lab」字样（设备与渠道名来自 F1，属事实陈述）。

### 5.3 X 帖配图封面

- 主帖首图直接用 `store/poster-2560x1440.jpg`（16:9，图内已有英文标题 `Letters Under the Lamp` 与功能 chips，无需另做封面）；串帖配图用 `store/detail-2.jpg`（阅读窗）与 `store/detail-3.jpg`（写信台）。
- 若另做 X 专属封面，英文主标题候选：`A lamp, a shelf of letters` / `Open a letter with a gaze` / `A letter to your future self`；副标题：`Letters Under the Lamp — offline spatial letter writing for PICO`。

### 5.4 B 站动态配图封面

- 动态九宫格首图用 `store/poster-2560x1440.jpg`；若动态只配一张图，用 `store/detail-1.jpg`（画面信息最完整：台灯、信封、倒计时、灯控、底部胶囊）。视频封面文字按 5.1，避免与视频内字幕重复堆砌。

---

## 6. 发布前核对清单与来源清单

### 6.1 发布前必须由创作者核对/替换（待核项）

- [ ] 替换占位符：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`（隐私政策可基于 `~/Developer/Personal/lamp-letters-xr/PRIVACY.md` 发布）、`{{B站主页}}`、`{{小红书主页}}`、`{{X主页}}`。
- [ ] 平台当期规则复核：B 站动态字数上限与话题格式（本包主动态 219 字符，按常见 233 口径可用，**上限待核**）；小红书标题/正文字数与外链规则（标题候选 ≤20 字、正文 700 字符，**上限待核**）；X 280 字符计数（主帖 269、两条串帖 265/267，**以编辑器计数为准**）；各平台视频时长/分辨率/码率与封面尺寸要求。
- [ ] 上架状态：确认 PICO Vibe Lab 作品是否已创建/发布（`vibelab.yaml` `app.id` 当前为 `null`）；在确认前，所有文案保持「开源仓库已公开 / 即将登陆 Vibe Lab」口径，不得写「已上架可下载」；若已上架，补充 Vibe Lab 作品页 URL 并替换 CTA。
- [ ] 视频素材补录（见 4.2 待补清单）；BGM/音效许可留痕；成片中若引用测试固定倒计时画面需按 S6 处理。
- [ ] 若文案引用测试数字（F11：README 与源码 `@Test` 均为 141 JVM（129 纯 JVM + 12 Robolectric）+ 61 Python；Python 已于 2026-12-04 实跑 61 项全过，JVM 未在本次核对重跑），发布前重跑测试并更新数字；本包成稿正文未使用该数字。
- [ ] 所有登录、发布、投稿、置顶、评论回复均由创作者本人在对应平台操作；本文件不执行任何发布动作，也未运行 adb、未推送任何内容。

### 6.2 来源清单（本机文件与公开网页，核查日期 2026-12-04）

1. `/Users/ln/Developer/Personal/lamp-letters-xr/README.md` — 产品定位、三窗口、操作表、灯色温/四季、启封路径、阅读排版参数、未来信机制、导出、隐私存储、双语与无障碍、测试数字、许可。
2. `/Users/ln/Developer/Personal/lamp-letters-xr/store/README.md` — 商店物料规格、detail 与 real-*.png 画面清单、品牌色与对比度口径、物料生成管线。
3. `/Users/ln/Developer/Personal/lamp-letters-xr/tools/make_poster.py`（第 26–30、609–614 行）— 输出文件名与 detail-1/2/3 画面映射。
4. `/Users/ln/Developer/Personal/lamp-letters-xr/vibelab.yaml` — 应用名/slogan/description、版本 0.1.0、`app.id: null`、`repo_url`、tech_stack、features（仅 controller_support）。
5. `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/store-kit/listing/lamp-letters-xr.md` — 已整理的中英商店文案包、权限逐项核对（含 Manifest 与 ReaderScreen 行号）、详情图标题口径。
6. `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/lamp-letters-xr.md` — 比赛申报稿与操作路径的事实交叉核对。
7. 公开仓库页面 `https://github.com/Boulea7/lamp-letters-xr` — 2026-12-04 `curl -L` 返回 HTTP 200，页面标题与 README 描述一致（GitHub API 因共享 IP 限流返回 403，未采用 API 数据）。
8. 物料画面核对：2026-12-04 用 Pillow 生成带文件名标签的接触表（`/tmp/lamp-contact-sheet.jpg`，临时文件）逐张确认 `detail-1=书桌`、`detail-2=阅读窗`、`detail-3=写信台`、`poster-2560x1440.jpg` 宽海报、`square-poster-1024.jpg` 方海报。

> 本内容包仅写入指定输出文件，未修改看板仓库其他文件；未使用任何第三方游戏/影视 IP 的名称、角色或美术；对外成稿不含个人姓名、手机号、住址、邮箱、IP 地址、设备序列号、令牌或公司内部信息。
