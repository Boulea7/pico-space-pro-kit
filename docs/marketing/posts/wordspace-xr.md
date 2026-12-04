# WordSpace 社媒与短视频内容包

> 产品：空间单词卡 WordSpace（包名 `io.github.boulea7.wordspace`，版本 1.0）
> 目标平台：PICO Space Pro（PICO OS 6 / Android 16 / PICO Spatial SDK 6.3.4）
> 内容包生成日期：2026-12-04。所有功能表述以本机 `~/Developer/Personal/wordspace-xr` 仓库文件为准，关键结论的来源编号见第 0 节。
> 语气原则：真诚、克制、只写仓库里真实存在的功能；不用「最强」「颠覆」「必装」「全网第一」类夸大词；不点名任何第三方应用，不使用第三方游戏/影视 IP 的名称、角色或美术。
>
> **发布前必须替换的占位符**
> - `{{发行主体}}`：PICO 商店/提交表单中的发行主体名称（用户才知道）。
> - `{{联系邮箱}}`：商店留档联系邮箱；当前仓库公开联系渠道是 GitHub Issues（https://github.com/Boulea7/wordspace-xr/issues ）。
> - `{{隐私政策网址}}`：商店上架页托管的隐私政策 URL；仓库内已有中文隐私政策 `PRIVACY.md`，公开地址 https://github.com/Boulea7/wordspace-xr/blob/main/PRIVACY.md （2026-12-04 核验可访问）。
> - `{{PICO 商店链接}}`：发布时若已上架则填入；若尚未上架，删除所有商店链接句，只保留 GitHub 源码地址。截至 2026-12-04，GitHub 仓无 Release 产物，README 记载项目处于 PICO Space Program / Vibe Lab 提交流程中、真机验收待完成（F18/F19）。

## 0. 事实依据与来源（文案中每个关键结论对应这里的编号）

| 编号 | 事实（文案可用口径） | 来源 |
| --- | --- | --- |
| F1 | 产品名「空间单词卡 WordSpace」、版本 1.0、包名、面向 PICO Space Pro 与 PICO Spatial SDK 6.3.4 | 本机 `wordspace-xr/README.md` 开头 |
| F2 | 内置 3 个由 ECDICT（MIT）派生的词库共 2100 张卡：CET-4 核心 1000 / CET-6 核心 800 / 日常高频 300，首启选词后即进入第一张卡 | 本机 `wordspace-xr/README.md`「为什么做 WordSpace」「功能一览」；`wordspace-xr/store/README.md` |
| F3 | 精确实现 SM-2：四评级 重来/困难/良好/简单（q=2/3/4/5 → EF 2.18/2.36/2.50/2.60，下限 1.3）；Anki 式 1 分钟/10 分钟学习步、毕业 1 天/4 天；评级按钮实时显示下次间隔；可撤销上一次评级 | 本机 `wordspace-xr/README.md` 功能一览；`wordspace-xr/docs/ROADSHOW.md` 第 1 节 1:12–1:42 |
| F4 | 760×470dp 白色液态玻璃双面卡，绕 Y 轴真实 3D 翻面（cameraDistance=1200dp、320ms、翻面中段 0.982 呼吸脉冲）；卡后叠放两张队列预览背景卡（缩放 0.96/0.92 等）；开启「减少动效」改为淡入 | 本机 `wordspace-xr/README.md` 功能一览；`docs/ROADSHOW.md` 2.2 第 6 步 |
| F5 | 发音走 Android 系统离线 TTS（`TextToSpeech`），零音频资源、零联网；语速 0.8/1.0/1.2× 可调、可自动朗读；无英文引擎时界面提示而非崩溃 | 本机 `wordspace-xr/README.md`；`docs/ROADSHOW.md` Q3 |
| F6 | 三个内置词库的例句列全部为空（ECDICT 源 CSV 不含例句，按署名与不编造原则未补写），故 2100 张内置卡不展示例句；例句区仅对含 `example` 列的用户导入词表生效 | 本机 `wordspace-xr/README.md` 功能一览「数据事实」 |
| F7 | 错词本状态机：一张卡累计两次「重来」自动入本；连续 3 次通过（困难/良好/简单）自动移出；可练习到期错词/全部错词 | 本机 `wordspace-xr/README.md`；`docs/ROADSHOW.md` 2.1 第 8 条 |
| F8 | 五个主窗口页面：今日 / 词库 / 错词本 / 统计 / 设置（前导 TabBar 单一导航）；首启可选每日新词量 10/20/30/50（默认 20） | 本机 `wordspace-xr/README.md` 功能一览 |
| F9 | 统计页含连续天数、累计学习卡片/评级、近 30 天保持率（样本 <20 显示不足）、评级分布堆叠条、近 7 天柱状、近 18 周×7 天共 126 格学习日历热力图（周一开头、04:00 学习日切分）、未来 7 天到期预测、词库进度 | 本机 `wordspace-xr/README.md` 功能一览 |
| F10 | 第二窗口为固定 id `wordspace_stats_board` 的 520×720dp 竖版实时看板，与主窗口共享同一 StateFlow/状态仓库，评级后今日数字、本轮分布、近 7 天柱即时刷新；可移动/缩放/窗内关闭 | 本机 `wordspace-xr/README.md`；`wordspace-xr/store/README.md` 渲染帧表 |
| F11 | 导入经 SAF 选文件：支持 CSV/TSV/分号/竖线与 Anki Notes 纯文本；UTF-8/GBK 自动检测、分隔符检测、前 10 行预览与计数、可手动改编码/分隔符重解析；单文件 ≤5MB、≤20000 行；v1.0 未提供六列手动映射、导入到已有词库、重复三策略（已列入路线图） | 本机 `wordspace-xr/README.md` 导入向导节与「v1.0 导入裁剪」 |
| F12 | 导出经 SAF「创建文档」：9 列 CSV（word,phonetic,pos,meaning,deck,interval,ease,due,reviews，RFC4180 转义、CRLF、UTF-8）与含完整 SRS 字段/日志/设置的进度 JSON；不新增权限 | 本机 `wordspace-xr/README.md` 功能一览 |
| F13 | `AndroidManifest.xml` 不声明任何 `<uses-permission>`，合并 APK 无 INTERNET；源码无网络请求/统计/登录；学习数据仅存 `filesDir/wordspace/wordspace.json`（tmp+fsync+原子 rename+`.bak`，`allowBackup=false`）；设置内「清空全部数据」可删除 | 本机 `wordspace-xr/README.md`「隐私」；`wordspace-xr/PRIVACY.md` |
| F14 | 应用代码以 Apache-2.0 开源；GitHub 公开仓 `Boulea7/wordspace-xr`，2026-12-04 经 `gh repo view` 核验：visibility=PUBLIC、license=Apache-2.0、描述「在空间里，把单词真正记住。」 | https://github.com/Boulea7/wordspace-xr ；本机 `README.md` |
| F15 | 内置词库数据源自开源词典数据库 ECDICT（MIT License），许可全文保留在 `wordspace-xr/third_party/ECDICT/LICENSE`，`assets/decks/index.json` 每条标注 `ECDICT (MIT)`；商店字体 Noto Sans SC 为 SIL OFL 1.1；应用内「设置 → 关于 → 开源许可 · 隐私 · 署名」可查四份法律文本 | 本机 `wordspace-xr/README.md`「数据来源与许可」；`wordspace-xr/app/src/main/assets/legal/` |
| F16 | 全部用户可见文案走中英键表，简中/英文切换即时重组；三档字号 1.0/1.15/1.3；减少透明度、减少动效、TTS 语速与自动发音开关；可点元素 ≥60dp 热区并带 contentDescription | 本机 `wordspace-xr/README.md`「双语与无障碍」 |
| F17 | 质量口径（README 2026-12-04 实测）：139 个 JVM 测试全部通过（按 `app/build/test-results` 18 个 XML 汇总，0 failures/errors/skipped，含 12 个 Roborazzi 截图测试与 46 分钟确定性 soak 模拟）；vendored spatial-lint strict 扫描 66 文件 0 error/0 warning；CI 跑单测、release 构建、lint 与词库行数检查 | 本机 `wordspace-xr/README.md`「构建与测试」 |
| F18 | 商店海报与 6 张详情图由 `tools/make_store_assets.py` 把 `store/screens/real-*.png`（Roborazzi+Robolectric 在 JVM 上渲染的真实 Compose 界面树、喂随包真实词库与生产控制器状态）合成；它们不是 PICO Space Pro 真机截图或录屏，仓库不发布伪造设备截图；真机凝视/捏合验收、30 分钟 soak、真机截图替换仍为待完成项 | 本机 `wordspace-xr/README.md`「关于详情图的真实性」「真机验收状态」；`wordspace-xr/store/README.md` |
| F19 | 截至 2026-12-04 `gh release list -R Boulea7/wordspace-xr` 为空（无 GitHub Release APK）；release APK 不配置签名、由 Vibe Lab 云端统一签名；提交链路要求公开 GitHub 仓与完整 Commit SHA | `gh release list` 实测；本机 `wordspace-xr/README.md`「构建与测试」「Vibe Lab / Space Program 提交底稿」 |
| F20 | 短视频音乐/音效只建议 CC0 来源：OpenGameArt「CC0 Music」页（https://opengameart.org/content/cc0-music ，2026-12-04 访问 HTTP 200，页面标题「CC0 Music | OpenGameArt.org」）；Wikimedia Commons CC0 分类（https://commons.wikimedia.org/wiki/Category:CC0 ，HTTP 200，需进入音频子分类逐曲确认许可标记） | 公开网页 2026-12-04 核验 |

> **口径冲突提示**：`docs/ROADSHOW.md` 评分映射与 Q8 中仍写「137 个 JVM 测试 / 17 个 XML」，而 `README.md`（2026-12-04 最新汇总）为「139 个 / 18 个 XML」。对外文案统一采用 README 的 139 口径；若发布前重新跑过测试，以 `wordspace-xr/app/build/test-results/testDebugUnitTest` 最新 XML 汇总为准。

---

## 1. B 站动态文案

### 1.1 主版本（推荐发布，配 3–4 张图）

做了一个 PICO Space Pro 上的背单词应用：**空间单词卡 WordSpace**。

背单词的 VR 应用很多在做砍击小游戏，卡片闪得快、节奏被玩法催着走，词库还要自己找。我们想反过来，先把真正的学习闭环做扎实：

- 内置 2100 张可以直接学的离线词卡：CET-4 核心 1000、CET-6 核心 800、日常高频 300，词库来自 MIT 许可的开源词典 ECDICT，首启选完词库立刻进入第一张卡（F2、F15）；
- 完整 SM-2 间隔重复：重来 / 困难 / 良好 / 简单四档评级，按钮上直接显示这张卡下次的间隔，还能撤销上一次评级（F3）；
- 一张 3D 翻面的白色玻璃卡：正面是单词、IPA 音标和系统离线发音，背面是词性和中文释义；卡片不会自动消失，翻面之后才出现评级按钮，节奏由学习者掌握（F4、F5）；
- 错词本会自动收卡：一张卡累计两次「重来」入本，连续三次通过自动移出（F7）；
- 第二个空间窗口是 520×720 的实时学习看板，评级后今日数字、评级分布和近 7 天柱即时同步；统计页还有 126 格学习日历、连续天数和到期预测（F9、F10）；
- 支持 CSV/TSV/Anki 纯文本导入，带编码和分隔符检测、前 10 行预览；学习数据可以导出 9 列 CSV 和完整 JSON（F11、F12）。

它全程离线：Manifest 没有申请任何权限，没有网络请求、没有登录、没有广告、没有数据收集；学习数据只存在头显应用私有目录，原子写入并带备份（F13）。应用代码以 Apache-2.0 开源，词库、字体和四份许可文本都能在应用内「关于」面板查到（F14、F15、F16）。

GitHub 源码：https://github.com/Boulea7/wordspace-xr

项目正在走 PICO Space Program 提交流程，商店链接确认上架后补在评论区：{{PICO 商店链接}}。

说明一句实话：目前商店物料里的界面图是用真实 Compose 界面在 JVM 上渲染的帧，不是头显真机截图；凝视/捏合和 30 分钟稳定性的真机验收还在计划中，完成后会补真机录屏（F18）。如果你有 PICO Space Pro，欢迎从源码构建试用，也欢迎在 Issues 里提词库和功能建议。

话题标签：#PICO #PICOSpacePro #VR学习 #背单词 #英语学习 #CET4 #CET6 #间隔重复 #开源软件 #独立开发

**配图建议**（均在 `wordspace-xr/store/`）：首图 `poster-2560x1440.jpg`（宽海报）；图 2 `detail-1.jpg`（双面学习卡与四评级）；图 3 `detail-3.jpg`（主窗口 + 实时看板双窗口）；图 4 `detail-5.jpg`（统计页与实时看板）；126 格日历画面改用 `screens/real-stats-calendar-zh.png`。动态配图说明可写：「界面为开发期真实界面渲染帧，真机录屏稍后补充」（F18）。

### 1.2 短版本（适合转发/补发，150 字内）

在 PICO Space Pro 上做了个克制的背单词应用「空间单词卡 WordSpace」：2100 张 ECDICT 离线词卡（CET-4/6 + 日常高频）、精确 SM-2 四档评级带间隔预览、真实 3D 翻面空间卡、系统离线发音、第二个实时统计窗口、CSV/Anki 导入与 CSV/JSON 导出。零权限、全离线、无账号无广告，代码 Apache-2.0 开源：https://github.com/Boulea7/wordspace-xr 。真机验收进行中，欢迎提 issue。

### 1.3 本版用到的事实编号

F2、F3、F4、F5、F7、F9、F10、F11、F12、F13、F14、F15、F16、F18。

---

## 2. 小红书笔记

### 2.1 标题备选（5 个，发布时任选其一）

1. 在 PICO 里背单词，我把卡片做成了会记住你节奏的样子
2. 2100 张离线词卡 + SM-2：一个不催你的 VR 背词开源项目
3. 不砍击、不闪卡：PICO Space Pro 上的空间单词卡
4. 零权限、全离线、代码开源的背词 App｜WordSpace 空间单词卡
5. 一边翻面评级，一边看实时看板：PICO 多窗口背单词实测向介绍

> 标题均不含「最」「第一」等绝对化用语；第 4 条的「开源」与第 2 条的数字均有仓库依据（F2、F14）。

### 2.2 正文

最近在 PICO Space Pro 上做了一个背单词的小应用，叫「空间单词卡 WordSpace」，想认真解决一件事：在空间里，把单词真正记住。

先说它和常见 VR 背词玩法的不同。很多同类产品把背单词做成砍击小游戏，卡片闪过很快，节奏被玩法催着走，词库还要自己找。WordSpace 选择把学习闭环做完整：

**词卡是真的能直接学的**
内置 2100 张离线卡片：CET-4 核心 1000 张、CET-6 核心 800 张、日常高频 300 张，来自开源词典数据库 ECDICT（MIT 许可）。第一次打开选好词库和每天新词量（10/20/30/50，默认 20），就直接进入第一张卡，不用先找词表（F2、F8、F15）。

**复习节奏交给 SM-2，不交给手速**
每张卡翻面后有四个评级：重来、困难、良好、简单。评级背后是精确实现的 SM-2 算法，按钮上会直接显示这张卡下次什么时候出现（比如学习步里的「10 分钟」、毕业后的「4 天」）。评错了可以撤销。一张卡累计两次「重来」会自动进错词本，连续三次通过就自动移出（F3、F7）。

**空间里的卡台**
卡片是 760×470dp 的白色液态玻璃卡，翻面是绕 Y 轴的真实 3D 透视动画，不是淡入淡出；主卡后面还叠着两张队列背景卡，有纵深。正面有单词、IPA 音标和发音按钮，发音用 Android 系统离线 TTS，不打包音频、不联网，语速可以调 0.8/1.0/1.2 倍（F4、F5）。
一个诚实的细节：内置的 2100 张卡没有例句，因为 ECDICT 源数据里就没有例句，我们没有自己编造；如果你导入带例句列的 CSV 词表，背面就会显示中英例句和例句发音（F6）。

**两个窗口一起用**
主窗口有今日、词库、错词本、统计、设置五个页面。统计里有连续天数、评级分布、近 7 天柱、未来 7 天到期预测，还有一张 18 周 × 7 天共 126 格的学习日历热力图。
另外可以打开第二个 520×720 的「实时学习看板」窗口，它和主窗口共享同一份状态，每评一次级，今日数字和分布图立刻同步——这是空间设备才有的学习台用法（F9、F10）。

**导入导出都不碰权限**
自己的词表可以用 CSV/TSV/分号/竖线文件或 Anki 纯文本导入，自动识别 UTF-8/GBK 编码和分隔符，先预览前 10 行和解析计数再建库；学习数据可以导出成 9 列 CSV 或完整进度 JSON。导入导出都走系统文件选择器，只授权你选中的那一个文件，应用不申请任何存储权限（F11、F12）。

**离线、零权限、开源**
整个应用没有声明任何权限，安装包里没有网络权限，没有网络请求、没有登录、没有广告、没有数据收集；学习记录只存在头显私有目录，原子写入加备份。代码是 Apache-2.0 开源的，词库 MIT、字体 SIL OFL，应用内「关于」面板能直接看四份许可和隐私政策（F13、F14、F15）。界面有简中/英文双语、三档字号、减少动效和减少透明度选项，按钮热区都不小于 60dp（F16）。

目前项目在走 PICO Space Program 提交流程。也如实说明：笔记里的界面图是开发期用真实界面代码在电脑上渲染的帧，还不是头显真机截图；真机手势验收和 30 分钟稳定性测试是接下来要完成的事，之后会补真机视频（F18）。

源码在这里，欢迎来看代码、提 issue，也欢迎有 PICO Space Pro 的朋友构建试用：
https://github.com/Boulea7/wordspace-xr
商店上架后会把链接补在评论区：{{PICO 商店链接}}
发行主体：{{发行主体}}｜联系邮箱：{{联系邮箱}}｜隐私政策：{{隐私政策网址}}（仓库内隐私政策：https://github.com/Boulea7/wordspace-xr/blob/main/PRIVACY.md ）

### 2.3 话题标签

#PICO #PICOSpacePro #VR #VR学习 #空间计算 #背单词 #单词记忆 #英语学习 #四六级 #CET4 #CET6 #学习打卡 #间隔重复 #SM2 #Anki #开源项目 #独立开发 #学习App #离线应用 #WordSpace

### 2.4 配图/封面建议

- 封面用 `store/detail-1.jpg`（双面学习卡 + 四评级）或 `store/poster-2560x1440.jpg`，封面压字见第 5 节；
- 第 2–6 张依次用 `detail-2.jpg`（选词库→翻面→评级三步）、`detail-3.jpg`（双窗口）、`detail-4.jpg`（导入预览）、`detail-5.jpg`（统计数据与实时看板；126 格日历见 `screens/real-stats-calendar-zh.png`）、`detail-6.jpg`（双语与隐私）；
- 若已采集真机录屏/截图，优先替换为 `store/screens/` 同名角色真机帧后重跑物料脚本（F18）。

### 2.5 本版用到的事实编号

F2、F3、F4、F5、F6、F7、F8、F9、F10、F11、F12、F13、F14、F15、F16、F18。

---

## 3. X（Twitter）英文帖与线程

> 字数已按 X 单帖 280 字符上限逐条核验（2026-12-04；计数对象为实际发帖正文，含正文内换行，不含「1/」等线程编号标签；发布前如改动文案需重新计数）。主帖为发布首条，线程回复按编号 1/–11/ 顺序跟发。`{{PICO_STORE_LINK}}` 替换为实际上架链接；未上架则删除第 11 条中的该行。

### 3.1 主帖（Launch post，268 字符）

WordSpace is an open-source, fully offline vocabulary app for PICO Space Pro.
2100 ECDICT cards, exact SM-2 spacing with interval previews, 3D flip card, offline TTS and a live stats window.
Zero permissions, no account, no ads.
https://github.com/Boulea7/wordspace-xr

### 3.2 线程回复（按顺序发布）

**1/（227 字符）**

Most VR vocab apps are rhythm mini-games: cards flash, a hit mechanic sets the pace, and you bring your own word list.
WordSpace starts with the learning loop: 2100 real cards, a real scheduler, and a pace the learner controls.

**2/（259 字符）**

The card is a 760x470dp white liquid-glass panel that flips on the Y axis in 3D (320ms). Two upcoming queue cards sit behind it as depth layers.
Front: word, IPA, deck chip, offline TTS. Back: POS and Chinese meaning. Grade buttons appear only after the flip.

**3/（251 字符）**

Four grades drive exact SM-2 (EF 2.18/2.36/2.50/2.60, floor 1.3), Anki-style 1m/10m steps and 1d/4d graduation. Buttons preview the next interval; undo is supported. Mistake book collects two-time Again cards and releases them after 3 straight passes.

**4/（237 字符）**

The 2100 cards derive from ECDICT (MIT): CET-4 core 1000, CET-6 core 800, daily high-frequency 300.
The source has no example sentences, so none were invented. The example area renders only for user-imported decks with an example column.

**5/（268 字符）**

Import CSV/TSV/semicolon/pipe and Anki plain text, with UTF-8/GBK detection, delimiter detection and a 10-row preview (max 5MB / 20,000 rows).
Export writes a 9-column CSV or full progress JSON via the system document picker. Both SAF paths need no storage permission.

**6/（253 字符）**

A second 520x720dp stats window (id wordspace_stats_board) shares one state store with the main window: counts, grade distribution and 7-day bars update on every grade. Plus a 18-week x 7-day (126-cell) heatmap, streak, retention and 7-day due forecast.

**7/（224 字符）**

Full UI bilingual (ZH/EN) with instant switch, three font scales, reduce-transparency/motion, 60dp+ hit targets and content descriptions. Keyboard: Space/Enter flip, 1-4 grade, R replay, Esc back - a fallback for gaze+pinch.

**8/（270 字符）**

Privacy by construction: zero manifest permissions, merged APK has no INTERNET permission. No network code, analytics or login. Progress is one JSON file in app-private storage with atomic writes and a .bak backup; Settings can erase all data. PRIVACY.md is in the repo.

**9/（215 字符）**

Engineering: 139 JVM tests green (12 Roborazzi Compose screenshot tests, a deterministic 46-minute soak simulation), strict spatial-lint clean on 66 files, and CI runs tests, release build, lint and deck row checks.

**10/（213 字符）**

Honest status: store images are JVM-rendered real Compose frames, not headset captures; real-device gaze/pinch checks and a 30-minute soak are still pending. WordSpace is in the PICO Space Program submission flow.

**11/（188 字符）**

The repo is public now - build it, read the code, file issues:
https://github.com/Boulea7/wordspace-xr
Store link goes here once live: {{PICO_STORE_LINK}}
Headset feedback is very welcome.

### 3.3 英文话题标签（可附在主帖或首条回复）

#PICO #PICOSpacePro #XR #SpatialComputing #VR #LanguageLearning #Vocabulary #Anki #SpacedRepetition #SM2 #OpenSource #Android #Kotlin #IndieDev

### 3.4 本版用到的事实编号

F1、F2、F3、F4、F5、F6、F7、F9、F10、F11、F12、F13、F14、F15、F16、F17、F18、F19。

---

## 4. 30 秒短视频分镜表

> 用途：B 站/小红书竖版 9:16 主剪（1080×1920），同素材可裁 16:9 供 B 站/ X。总时长 30 秒，8 个镜头。
> 画面素材优先级：已采集的 PICO Space Pro 真机录屏 > 仓库 `store/screens/real-*.png` 真实 Compose 渲染帧与 `store/detail-1..6.jpg` 合成图（F18）。使用渲染帧时，片尾或简介注明「界面为开发期真实界面渲染帧」。
> 字幕为简体中文；如发 X/海外版，按第 3 节英文口径翻译，功能词保持一致。所有画面内容均为仓库真实界面（F1–F17），不得补拍不存在的功能。

| # | 时间 | 镜头（景别/运动） | 画面内容（仓库素材/操作） | 字幕（屏幕文字） | 音效与音乐 |
| --- | --- | --- | --- | --- | --- |
| 1 | 0:00–0:03 | 品牌定帧，轻微推近 | 暖白背景 + 陶土「词」印章与 WordSpace 标识，用 `store/icon-1024.jpg` 或 `store/square-poster-1024.jpg`；可叠 `store/poster-2560x1440.jpg` 局部 | 在空间里，把单词真正记住 | 0:00 一声轻柔木质/玻璃质感提示音（自制或 CC0 音效）；CC0 轻音乐淡入（建议极简钢琴/轻 ambient，BPM 70–90） |
| 2 | 0:03–0:07 | 今日页录屏/渲染帧，缓慢推近「继续学习」CTA | `store/screens/real-today-zh.png`（2240×1360）或真机今日页；全宽「继续学习」CTA 为暖墨近黑主按钮（陶土色仅作状态强调，口径见 `tokens/WordSpaceTokens.kt`） | 2100 张离线词卡，开箱即学｜CET-4 1000 · CET-6 800 · 日常 300 | 音乐延续；一次轻微 UI 点击音 |
| 3 | 0:07–0:12 | 学习卡正面特写，喇叭按钮处给光标/射线 | `real-study-card-front-zh.png`：第一张卡 `state`、音标 `/steit/`、CET-4 核心词 chip、喇叭钮；若有真机录屏则点喇叭，系统 TTS 朗读 "state"（F5） | 单词 · IPA 音标 · 系统离线发音 | 系统 TTS 英文朗读 "state"（设备原声，无需音乐授权）；点击轻音 |
| 4 | 0:12–0:17 | 翻面动画（可做 0.5× 慢放强调 3D 透视） | `real-study-card-flip-zh.png` / `real-study-card-back-zh.png` 或真机翻面录屏：卡片绕 Y 轴翻转，露出释义与四评级按钮，按钮间隔预览 `<1分钟 / <1分钟 / 10分钟 / 4天`（F3、F4） | 翻面才出评级｜节奏，由你掌握 | 翻面配一声轻「嗖/玻璃翻转」音效（CC0 或自制）；评级按钮出现时一声轻 tick |
| 5 | 0:17–0:21 | 评级按钮特写 + 切卡快剪 2 次 | `real-study-card-back-zh.png` 四按钮（重来红/困难琥珀/良好近黑/简单绿）；快剪到第 4 张 `against`，音标 `/ə'geinst/`（F3 演示路径见 ROADSHOW 节拍 3） | SM-2 间隔重复｜下次间隔，按钮上直接看得见 | 两次评级轻 tick（对应应用 14ms 触觉的听觉化，可后期加轻触音）；音乐节奏轻微推进 |
| 6 | 0:21–0:25 | 双窗口同框：主窗口 + 竖版看板 | `store/detail-3.jpg` 或 `real-stats-board-zh.png`（1040×1440）：看板今日三数、本轮分布条、连续天数、近 7 天柱；可做数字跳动动效（基于真实帧做轻微缩放/高亮，不改数据）（F10） | 第二个空间窗口｜评级后，看板即时同步 | 轻快数据音/短 pluck（CC0）；音乐进入小高潮前的过渡 |
| 7 | 0:25–0:28 | 统计日历 + 导出/法律面板快切（每格约 0.7s） | `real-stats-calendar-zh.png`（126 格热力图）→ `real-settings-export-zh.png`（导出 CSV/JSON）→ `real-legal-index-zh.png`（许可面板）（F9、F12、F15） | 126 格学习日历 · CSV/JSON 导出 · 许可与隐私内置 | 两次轻切换音；音乐保持克制 |
| 8 | 0:28–0:30 | 结尾品牌卡 + 地址卡 | 同镜头 1 品牌底，居中文字：GitHub 地址与（上架后）商店链接；底部小字「Apache-2.0 开源 · 零权限 · 全离线」（F13、F14） | 空间单词卡 WordSpace｜GitHub: Boulea7/wordspace-xr｜{{PICO 商店链接}} | 音乐收尾音 + 一声轻提示，0:30 前淡出 |

### 4.1 音乐与音效来源（只建议 CC0 / 公有领域）

- OpenGameArt「CC0 Music」合集：https://opengameart.org/content/cc0-music （2026-12-04 核验可访问，页面标题「CC0 Music | OpenGameArt.org」）；站内音效可在 Advanced Search（https://opengameart.org/art-search-advanced ）的 License 筛选器中选择 CC0。
- Wikimedia Commons 的 CC0 / 公有领域音频分类：https://commons.wikimedia.org/wiki/Category:CC0 （HTTP 200）；进入音频文件页逐曲确认许可标记为 CC0 或 Public Domain。
- 使用纪律：每首曲子记录曲名、作者、来源 URL 与许可截图，存入剪辑工程的 `CREDITS` 文本；即使是 CC0 也建议在视频简介或仓库物料说明中署名（CC0 不强制，但符合项目 ECDICT/Noto 的署名习惯，F15）。
- 不要使用流行歌曲、影视配乐或授权条款不明的「免费音乐」；选用任何曲目前都要逐曲确认许可为 CC0 或公有领域并留存凭证。TTS 朗读声来自设备系统引擎，不属于音乐授权范围（F5）。

### 4.2 制作备注

- 竖版裁切：横版渲染帧（2240×1360）放入 1080×1920 画布时，建议上下用品牌暖白 `#FFFDF8` 或陶土 `#C05F3C` 色块补边并压字幕，不要拉伸变形；竖版看板帧（1040×1440）可直接居中。品牌色与令牌见 `wordspace-xr` 仓库 `tokens/WordSpaceTokens.kt` 与 `store/README.md`。
- 字幕字号建议占屏宽 6–8%，避开平台右侧点赞/评论栏（竖版右侧约 120px 安全区）。
- 若发布时真机验收已完成，镜头 2–6 应替换为真机录屏，并在简介注明「PICO Space Pro 真机录制」；在此之前发布，保留「渲染帧」说明，不使用「真机实拍」字样（F18）。
- 本版用到的事实编号：F1、F2、F3、F4、F5、F9、F10、F12、F13、F14、F15、F17、F18、F20。

---

## 5. 封面文案（5 条）

> 用于视频封面/小红书首图/B 站封面压字；每条控制在 12 字以内主标题 + 可选副标题，避免绝对化用语。封面底图建议 `store/detail-1.jpg`（学习卡英雄帧）或 `store/poster-2560x1440.jpg`。

1. **主标题：在空间里，把单词记住**
   副标题：PICO Space Pro · 开源背词卡
2. **主标题：2100 张卡，按你的节奏复习**
   副标题：SM-2 间隔重复 · 四档评级
3. **主标题：一张会翻面的空间单词卡**
   副标题：3D 翻面 · 离线发音 · 系统 TTS
4. **主标题：背词数据，第二个窗口实时看**
   副标题：双窗口同步 · 126 格学习日历
5. **主标题：零权限的离线背词应用**
   副标题：Apache-2.0 开源 · 无账号无广告

> 封面文案事实对应：第 1 条为仓库 slogan（README 开头，F1）；第 2 条数字与算法见 F2/F3；第 3 条见 F4/F5；第 4 条见 F9/F10；第 5 条见 F13/F14。

---

## 6. 置顶评论（各平台通用，按平台微调）

**通用版（B 站动态评论区 / 小红书评论 / 视频置顶）：**

> 置顶说明一下这个项目：
> 「空间单词卡 WordSpace」是面向 PICO Space Pro 的开源空间背词应用，代码 Apache-2.0 开源在 https://github.com/Boulea7/wordspace-xr ；内置 2100 张词卡来自 MIT 许可的 ECDICT，界面字体用 SIL OFL 的 Noto Sans SC，应用内「设置 → 关于 → 开源许可 · 隐私 · 署名」可以看到全部许可文本（F14、F15）。
> 应用全程离线：不申请任何权限、没有网络请求、没有账号、没有广告，学习数据只存在头显本地，设置里可以一键清空（F13）。
> 也如实同步进度：目前海报和视频里的界面图是用真实 Compose 界面在电脑上渲染的帧，不是真机截图；凝视/捏合验收和 30 分钟稳定性 soak 还在待办里，完成后会补发真机录屏（F18）。项目正在走 PICO Space Program 提交流程，上架链接确认后置顶更新：{{PICO 商店链接}}。
> 欢迎在 GitHub Issues 提词库（考研/托福/雅思等已在路线图）、导入格式或交互建议；有 PICO Space Pro 的朋友也可以按 README 构建调试包试用。发行主体：{{发行主体}}；联系邮箱：{{联系邮箱}}；隐私政策网址：{{隐私政策网址}}（仓库版：https://github.com/Boulea7/wordspace-xr/blob/main/PRIVACY.md ）。

**X 置顶推文（可直接作为主帖后的自我回复并 pin）：**

> Pinned: WordSpace is open source (Apache-2.0) at https://github.com/Boulea7/wordspace-xr — 2100 ECDICT (MIT) cards, exact SM-2, offline TTS, zero permissions. Store link for PICO Space Pro will be added here when live: {{PICO_STORE_LINK}}. Real-device soak is still pending; feedback and issues welcome.

---

## 7. 发布前核对清单（执行项，不随文案发布）

- [ ] 替换全部占位符：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`、`{{PICO 商店链接}}`（中英文两处）；若商店尚未上架，删除商店链接句，不得写「已上架/可下载」（F19）。
- [ ] 正式发布成稿时，删除各平台文案正文中的「（Fxx）」来源编号与本内容包的说明性文字；来源对照保留在本文件第 0 节，不随帖发出。
- [ ] 确认发布时测试口径：若 `wordspace-xr` 重新跑过测试，用 `app/build/test-results/testDebugUnitTest` 最新 XML 汇总替换「139 个 / 18 个 XML」表述；ROADSHOW.md 中 137 为旧口径，勿引用（见第 0 节冲突提示，F17）。
- [ ] 若真机验收/soak/真机截图已完成，优先用真机素材替换渲染帧，并把「渲染帧、非真机」说明改为真机口径；未完成则保留诚实说明（F18）。
- [ ] 视频音乐/音效全部来自第 4.1 节 CC0/公有领域来源，留存曲目与许可记录；不使用任何第三方游戏/影视 IP 的名称、角色、美术或配乐。
- [ ] 配图只使用 `wordspace-xr/store/` 内仓库自有物料或自行录制的真机画面；不引入第三方应用截图、商店竞品页面或含个人信息的截图。
- [ ] 各平台发布时核对：B 站动态字数与图片数量限制；小红书标题不超过平台显示长度、话题标签数量；X 主帖与线程逐条复核 280 字符（本包已按 2026-12-04 文案核验）。
- [ ] 评论区准备好常见追问的应答口径，直接引用 `wordspace-xr/docs/ROADSHOW.md` 第 4 节八个问答（数据来源与版权、离线与 TTS、SM-2 边界、双窗口一致性、凝视捏合状态、导入导出权限、测试与已知不足）。
- [ ] 本文件只写入指定输出路径，未改动看板仓库其他文件；所有事实可按第 0 节来源编号回到 `wordspace-xr` 仓库或公开 URL 核对。

---

## 8. 一页速查：各平台交付物位置

| 平台 | 交付物 | 本节位置 |
| --- | --- | --- |
| B 站动态 | 主版本长文 + 150 字短版 + 话题标签 + 配图建议 | 第 1 节 |
| 小红书 | 5 个标题备选 + 正文 + 20 个话题标签 + 配图顺序 | 第 2 节 |
| X | 268 字符主帖 + 11 条线程（均 ≤280）+ 标签 + 英文置顶 | 第 3 节 / 第 6 节 |
| 短视频 | 30 秒 8 镜头分镜表（镜头/画面/字幕/音效）+ CC0 音乐来源 + 制作备注 | 第 4 节 |
| 封面 | 封面文案 5 条 | 第 5 节 |
| 评论区 | 中文通用置顶评论 + X 英文置顶推文 | 第 6 节 |
| 内部 | 事实来源表 F1–F20、口径冲突提示、发布前核对清单 | 第 0、7 节 |
