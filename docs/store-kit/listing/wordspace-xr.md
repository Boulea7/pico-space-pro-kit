# WordSpace 空间单词卡 — PICO 商店上架文案包（中文 / English）

- 产出日期：2026-12-04
- 适用产品：空间单词卡 WordSpace（包名 `io.github.boulea7.wordspace`，版本 `1.0`；来源：`/Users/ln/Developer/Personal/wordspace-xr/README.md:8`、`/Users/ln/Developer/Personal/wordspace-xr/vibelab.yaml:69`）
- 目标渠道：PICO 中国区商店（简体中文）+ PICO 全球商店（English）；同稿可作 Vibe Lab 清单填写底稿（S2）。
- 事实纪律：所有功能、数字、许可与权限结论均来自下方来源文件或已核实公开 URL；不编造功能、价格、政策与分级结果；无法从本机/公开页核实的项标「待核」。
- 长度约束（任务规定）：短描述 ≤80 字；长描述 ≤1500 字且分点；审核员备注 ≤1000 字符。实测长度见文末「字数自检」。
- 待用户填写占位符（本包不编造主体与联系方式）：`{{发行主体}}`（PICO 开发者组织认证主体全称，须与隐私政策主体一致，S6 A3/F1）、`{{联系邮箱}}`、`{{隐私政策网址}}`。

## 来源清单

| 编号 | 本机文件 / URL | 本包引用内容 |
| --- | --- | --- |
| S1 | `/Users/ln/Developer/Personal/wordspace-xr/README.md` | 定位、功能一览、隐私、许可、测试与真机验收状态 |
| S2 | `/Users/ln/Developer/Personal/wordspace-xr/vibelab.yaml` | 官方提交清单：名称、标签、版本说明、7 步审核路径、容器与特性声明 |
| S3 | `/Users/ln/Developer/Personal/wordspace-xr/store/README.md` | 6 张详情图与真实渲染帧映射、素材规格、真实性边界 |
| S4 | `/Users/ln/Developer/Personal/wordspace-xr/docs/ROADSHOW.md` | 分镜、逐步演示手册、输入兜底、评分映射 |
| S5 | `/Users/ln/Developer/Personal/wordspace-xr/PRIVACY.md` | 隐私政策要点：零权限、本地存储、SAF、系统 TTS、未成年人 |
| S6 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/wordspace.md` | 平台字段长度、截图 4–7 张规格、年龄分级口径、权限核对 |
| U1 | https://github.com/Boulea7/wordspace-xr | 公开源码仓（2026-12-04 经 `gh repo view` 核实 visibility=PUBLIC） |
| U2 | https://github.com/Boulea7/wordspace-xr/blob/main/PRIVACY.md | 仓库内隐私政策（2026-12-04 `curl` 实测 HTTP 200） |
| U3 | https://github.com/skywind3000/ECDICT | 内置词库数据来源 ECDICT（MIT License） |

> 素材真实性边界（S1「真机验收状态」、S3）：现有 `store/detail-1.jpg` … `detail-6.jpg` 由 `tools/make_store_assets.py` 把 Roborazzi/Robolectric 在 JVM 上渲染的**真实 Compose 界面树**合成，不是 PICO Space Pro 真机截图；正式提交前仍需真机 30 分钟 soak 与 1–7 张 2560×1440 真机图。本包第 7 张截图文案对应尚未合成/采集的第 7 张图，已标注「待制作」。

---

# 一、中文版（中国大陆渠道）

## 1. 应用名

- 推荐商店名称：**空间单词卡 WordSpace**（品牌名 + 品类，中英并列）
- Vibe Lab 清单登记名：**空间单词卡**（S2 `app.name`；S1:8）
- 平台规则：名称 ≤50 字符、需控制台查重、不得含「免费/¥」等价格诱导词（S6 E7/B5）。若查重发现「WordSpace」被占用，备选「WordSpace 空间单词卡」「WordSpace 单词卡」；最终名称以控制台查重结果为准（待核）。

## 2. 副标题（Slogan）

**在空间里，把单词真正记住。**

（来源：S1:3、S4 开头一句话定位；12 个汉字。）

## 3. 短描述（≤80 字；实测 79 字符）

```text
PICO Space Pro 离线背词：2100 张 ECDICT 词卡、SM-2 复习、离线发音、双面卡与统计双窗口；零权限、无账号、无广告、无收集，开源。
```

（实测 `len()`=79 字符、去空白 72；事实依据 S1:4-7、S2 `description`。）

## 4. 长描述（≤1500 字，分点；实测正文约 1120 字符）

> 可直接粘贴到商店「详细描述」字段；若走 Vibe Lab（字段上限 1000 字符、仅允许受限 Markdown，S2:32），可删去末两条要点或改用 S2 中已固化的 7 条短版。首行「参赛作品」前缀仅赛事通道保留，普通商店页可删（S2:33 注明提交前按当期赛事表单复核）。

```text
【PICO Space Program 参赛作品】
空间单词卡 WordSpace 是面向 PICO Space Pro（PICO OS 6 / Android 16 / PICO Spatial SDK 6.3.4）的开源空间背词应用。它用完整的间隔重复学习闭环替代节奏砍击玩法：全程离线、无登录、无网络权限、无广告、无数据收集，应用代码以 Apache-2.0 开源。

· 2100 张真实词卡：随包内置 3 个由开源词典 ECDICT（MIT）派生的词库——CET-4 核心 1000、CET-6 核心 800、日常高频 300；每张卡含单词、IPA 音标、词性、中文释义与系统离线 TTS 发音（语速 0.8/1.0/1.2×、可自动朗读）。音标经码点规范化，西里尔形似字母统一为标准 IPA。内置库不含例句（源数据无例句，未编造）；导入含 example 列的词表才显示例句。
· 科学复习：精确实现 SM-2 难度公式与 Anki 式 1 分钟/10 分钟学习步，毕业后 1 天/4 天起步，每日新词与复习限额可调；翻面后才出现重来/困难/良好/简单四评级，按钮实时显示下次间隔，可撤销上一次评级。一张卡累计两次「重来」自动入错词本，连续三次通过自动移出。
· 空间卡台：760×470dp 白瓷液态玻璃双面卡绕 Y 轴真实 3D 透视翻面，卡后叠放两张队列预览背景卡形成纵深；卡片不自动消失，节奏由你掌握。支持凝视+捏合、手柄射线/扳机与蓝牙键盘（Space/Enter 翻面、1–4 评级、R 重播、Esc 返回），可点区域 ≥60dp 热区并带语义标签与触觉反馈。
· 双窗口与统计：固定 id 的 520×720 实时学习看板第二窗口与主窗口共享状态，评级后今日数字、评级分布、近 7 天柱即时同步；统计页含连续天数、保持率、评级分布、近 7 天柱、近 18 周 126 格学习日历热力图、未来 7 天到期预测与词库进度。
· 导入与导出：支持 CSV/TSV/分号/竖线与 Anki 纯文本，自动检测 UTF-8/GBK 编码与分隔符，前 10 行预览、重复计数、单文件 ≤5MB/2 万行；经系统文件选择器导出 9 列 CSV 与完整进度 JSON，均不新增权限。
· 双语与无障碍：简体中文/English 全量切换；三档字号、减少透明度、减少动效；设置内可查 Apache-2.0、ECDICT MIT、Noto Sans SC OFL 1.1 与隐私政策四份法律文本。
· 隐私与开源：Manifest 无任何权限、合并 APK 无 INTERNET；学习数据仅存应用私有目录 JSON，原子写入加 .bak 备份，可一键清空。代码 Apache-2.0 开源，可自行构建核验。
```

事实依据：词库数量与来源 S1:28、S1:188-197；SM-2 参数 S1:29、S4 Q4；卡台尺寸与动画 S1:40-44；双窗口 S1:54；导入导出 S1:49-53；双语无障碍 S1:57；零权限 S1:179-186、S5:8-17。

## 5. 关键词（10 个）

`背单词` `单词卡` `英语学习` `四级` `六级` `间隔重复` `SM-2` `离线学习` `PICO` `开源`

- 选词依据：均对应已实现内容——CET-4/CET-6 内置库（S1:28）、SM-2（S1:29）、全离线零权限（S1:7、S5）、Apache-2.0（S1:7）。
- 未选「考研/托福/雅思」：这些词库仅在路线图中（S1:222-223），当前版本不提供，避免关键词与包内内容不符。
- 平台关键词字段长度/数量上限以控制台实际表单为准（S6 §4.4 标注「待定」）；Vibe Lab 自定义标签总数 ≤10 个、每个 ≤10 字符，官方分类键为 `vibelab_server_vibe_app_tag_education`（S2:23-24、49-50）。

## 6. 首发版本说明（Version Notes 1.0）

```text
空间单词卡 1.0 首个公开版本（PICO Space Program 参赛版）：
· 内置 3 个 ECDICT（MIT）派生词库共 2100 张卡：CET-4 核心 1000、CET-6 核心 800、日常高频 300，首启选词后立即进入第一张卡；
· 完整 SM-2 间隔重复与 Anki 式 1 分钟/10 分钟学习步、毕业间隔与每日限额，四评级带实时间隔预览与撤销；错词本两次「重来」自动收录、连续三次通过移出；
· 760×470dp 白瓷液态玻璃双面卡真实 Y 轴 3D 翻面，卡后两张队列预览背景卡；系统离线 TTS 发音（语速可调、可自动朗读）；支持凝视+捏合、手柄与蓝牙键盘；
· 520×720 实时统计看板第二窗口与主窗口共享状态；统计页含连续天数、保持率、评级分布、近 7 天柱、近 18 周 126 格日历热力图、未来 7 天预测与词库进度；
· CSV/TSV/分号/竖线/Anki 纯文本导入向导：编码与分隔符检测、前 10 行预览、重复计数与原子建库；SAF 导出 9 列 CSV 与完整进度 JSON；
· 简体中文/English 全量切换，三档字号、减少透明度、减少动效、≥60dp 热区；应用内法律面板含 Apache-2.0、ECDICT MIT、Noto Sans SC OFL 1.1 与隐私政策；
· 零权限、无网络、无账号、无广告、无数据收集；学习数据原子落盘加 .bak，可一键清空；应用代码 Apache-2.0 开源。
```

（内容与 S2 `version.notes` 同源并压缩；平台版本说明口径见 S6 E7：PICO ≤8000 字符、Vibe ≤1000 字符且须与实际更新一致。）

## 7. 给审核员的备注（≤1000 字符；实测 722 字符）

```text
本应用为纯离线教育工具，无需账号、无需联网、无需任何权限，审核不需要测试账号。设备：PICO Space Pro（PICO OS 6）；输入可用手柄射线+扳机、凝视+捏合，或蓝牙键盘（Space 翻面、1-4 评级、R 发音、Esc 返回）。
复现步骤：
1. 启动「空间单词卡」，首启引导选「CET-4 核心词」、每日新词 20，进入第一张卡 state；
2. 点喇叭或按 R 听系统离线 TTS；按 Space 或点卡片翻面，依次试重来/困难/良好/简单，查看按钮上的间隔预览；对同一卡评两次「重来」，到「错词本」确认收录；
3. 打开「统计」页，点「在独立窗口打开看板」，确认 wordspace_stats_board 第二窗口数字与主窗口同步；分别用窗内关闭按钮和系统标题栏关闭后重开；
4. 「词库」页点「导入词表」，选择含表头 word,phonetic,pos,meaning,example 的 CSV 或 Anki txt，查看前 10 行预览与计数，命名建库后学习；
5. 设置中切换 English/中文、三档字号、减少透明度/动效；在「关于 → 开源许可 · 隐私 · 署名」查看四份法律文本；
6. 设置 → 数据与隐私 →「导出学习数据（CSV）」，经系统选择器保存，确认表头为 word,phonetic,pos,meaning,deck,interval,ease,due,reviews；再导出进度 JSON；
7. 「清空全部数据」后重启，确认回到首启引导。
应用 Manifest 无任何权限、合并 APK 无 INTERNET；若系统 TTS 无声请检查头显 TTS 引擎与媒体音量，不影响其他流程。
```

（与 S2 `review_notes` 七步路径同源并压缩；S6 G3 要求无账号应用明确写明「无登录、无服务器、无测试账号」。）

## 8. 年龄分级自评要点

- **内容性质**：通用英语学习工具，内置 CET-4/CET-6/日常高频考试与生活词表；无暴力、血腥、恐怖、色情、毒品、赌博、惊悚或犯罪教学内容（S1:28、S5 第 6 节）。
- **无社交与 UGC**：无账号、无聊天、无评论、无公开发布、无用户间通信；用户经 SAF 导入的词表仅在本机解析与存储，不公开、不上传（S5 第 3 节、S6 F8）。
- **无商业与诱导**：首版免费，无广告 SDK、无内购、无抽奖、无付费解锁（S1:7、S6 G7/F9）。
- **数据与权限**：零 `<uses-permission>`、无 INTERNET、不收集个人信息；不涉及设备标识符、位置、相机、麦克风、眼动、手部关节或空间网格数据（S5 第 1–2 节、S6 §2）。
- **未成年人**：不专门面向不满 14 周岁儿童设计，名称/介绍/图标不含「适合幼儿/儿童」等暗示措辞；政策含未成年人保护条款（S5 第 6 节、S6 F7）。
- **自评结论**：中国大陆渠道由 PICO 按内容评定 8+/12+/16+、无需开发者问卷；按上述内容预期为 **8+**（满足 8+「不得与陌生人自由交流」口径），最终等级以控制台「应用分级」结果为准（待核，S6 F10）。全球渠道必须如实完成 **IARC 问卷**（免费），按无暴力/无色情/无恐怖/无赌博/无用户通信/无公开 UGC/无广告/无内购作答，预期落入最低评级档；不得自行使用分级图标，证书 ID 需回填控制台（S6 F10）。

## 9. 权限说明（商店隐私/权限字段用）

- `AndroidManifest.xml` 不声明任何 `<uses-permission>`；debug 与 release 合并 APK 均无 `INTERNET`（S1:181-182、S5:10-12 记载经 aapt2 核验；提审前建议对最终 release 包重跑 `aapt2 dump permissions` 复核，S6 §2.3）。
- 合并清单中仅见 AndroidX 自动生成的签名级权限 `io.github.boulea7.wordspace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`，用于保护应用内部广播接收器；安装时由系统自动授予，无运行时弹窗、用户不可见、不涉及用户数据（S5:12、S6 §2.1）。
- **导入**：经 SAF `ACTION_OPEN_DOCUMENT` 系统文件选择器，仅读取用户当场选定的单个文件；不申请存储权限、不扫描或列举文件、不保留持久授权（S1:203、S5 第 3 节）。
- **导出**：经 SAF `ACTION_CREATE_DOCUMENT`，仅向用户通过「创建文档」选定的单个 Uri 写入 CSV/JSON（S1:53、S5 第 4 节对应导出段）。
- **发音**：调用 Android 系统 `TextToSpeech` 离线引擎在本机合成，应用不内置音频、不录音、无麦克风权限；若设备系统 TTS 配置为在线语音，相关网络行为由系统引擎及其隐私政策约束（S5 第 4 节）。
- `android.hardware.vr.headtracking`（`required="false"`）是硬件特性声明，用于商店兼容性判断，不是权限申请、无授权弹窗（S6 §2.1）。
- 明确不申请：网络、相机、麦克风、位置、电话、通讯录、眼动追踪、手部追踪、空间数据等权限；应用不接入底层眼动/手追 API，凝视悬停与捏合均为 PICO 系统分发的高层输入事件（S6 §2.2、S4 Q6）。

## 10. 截图文案（7 张详情图，各一句标题）

> 平台要求详情截图 4–7 张、2560×1440、16:9、JPG/PNG、表单单张 ≤2MB、最小宽 1680px，画面不得有浮于画面的 LOGO/水印（S6 E5）。第 1–6 张对应仓库已生成的 `store/detail-1.jpg` … `detail-6.jpg`（映射见 S3 表格）；第 7 张为建议增补，现有真实渲染帧 `store/screens/real-settings-export-zh.png` 可作合成源，或按 S6 §5.2 的 S6 镜头真机采集，位图待制作（待核）。标题为压在图上的短句文案；若控制台规则禁止图上文字，则标题仅用于表单「图片说明」字段。

| # | 素材文件（仓库相对路径） | 一句标题（中文） |
| --- | --- | --- |
| 1 | `store/detail-1.jpg`（源帧 `store/screens/real-study-card-front-zh.png`） | 一张会记住你记忆节奏的空间双面卡：单词、音标与离线发音 |
| 2 | `store/detail-2.jpg`（`real-decks-zh.png` + 卡片正反帧，核心三步） | 三步开始：选内置词库 → 空间翻面看释义 → 四档评级驱动 SM-2 |
| 3 | `store/detail-3.jpg`（`real-today-zh.png` + `real-stats-board-zh.png`） | 主窗口与 520×720 实时看板双窗口同步，评级后数字即时更新 |
| 4 | `store/detail-4.jpg`（`real-decks-top-zh.png` + 导入要点） | CSV/TSV/Anki 导入向导：自动识别编码与分隔符，前 10 行预览再建库 |
| 5 | `store/detail-5.jpg`（`real-stats-board-zh.png` + 统计要点） | 连续天数、保持率、评级分布、近 7 天柱与 126 格学习日历热力图 |
| 6 | `store/detail-6.jpg`（`real-today-en.png` + 四个信任点） | 零权限、全离线、中英双语与无障碍：三档字号、减少动效、60dp 热区 |
| 7 | 建议新增 `store/detail-7.jpg`（源帧 `store/screens/real-settings-export-zh.png`；待制作） | 你的数据只在本机：一键导出 9 列 CSV 与进度 JSON，可随时清空 |

---

# 二、English Version (Global / Non-Mainland-China Channel)

## 1. App Name

- Recommended store name: **WordSpace**
- Descriptive alternative (37 characters, within the 50-character name limit): **WordSpace: Offline Spatial Flashcards**（来源：S6 §4.7；提审时以控制台名称查重为准，待核）
- The Chinese-channel name is 空间单词卡 WordSpace; the in-app UI is fully bilingual and the APK label is localized (S1:57, S2).

## 2. Subtitle (Slogan)

**Remember words for real, in space.**

（Faithful English rendering of the established Chinese tagline「在空间里，把单词真正记住」, S1:3 / S4.）

## 3. Short Description (≤80 characters; 55 chars)

```text
Spatial word cards, SM-2 review, offline pronunciation.
```

（Platform one-line pitch limit is 60 characters for PICO and 80 for Vibe Lab per S6 E7; this line is the verified 55-character draft from S6 §4.2/§4.7. The privacy/offline pitch is carried in the long description.）

## 4. Long Description (bulleted; ~1,460 non-space characters)

```text
WordSpace is an open-source (Apache-2.0) spatial vocabulary trainer for PICO Space Pro (PICO OS 6, Android 16, PICO Spatial SDK 6.3.4). It replaces rhythm mini-games with a real spaced-repetition loop: fully offline, no account, no network permission, no ads, no data collection.

- 2,100 real cards from ECDICT (MIT): CET-4 core 1,000, CET-6 core 800, daily high-frequency 300, with word, IPA, part of speech, Chinese meaning and offline system TTS (0.8/1.0/1.2x speed, auto-read). Cyrillic look-alike phonetics are normalized to canonical IPA. Bundled decks contain no example sentences (none in the source data; none were invented); the example area appears only for imported decks with an example column.
- Exact SM-2 scheduling with Anki-style 1m/10m learning steps, 1d/4d graduation and daily new/review caps. Four grades (Again/Hard/Good/Easy) appear only after flipping, with live interval previews and undo. Two Again grades send a card to the Mistake Book; three consecutive passes remove it.
- A 760x470dp white liquid-glass card flips in real 3D on the Y axis with two queued backdrop cards for depth; cards never auto-advance. Works with gaze+pinch, controller ray/trigger and Bluetooth keyboard (Space/Enter flip, 1-4 grade, R replay, Esc back); all targets are >=60dp with content labels and haptics.
- A 520x720 live stats board shares one state store with the main window and updates on every grade: streak, 30-day retention, grade distribution, 7-day bars, an 18-week/126-cell calendar heatmap, next-7-day due forecast and per-deck progress.
- Import CSV/TSV/semicolon/pipe and Anki plain text with UTF-8/GBK and delimiter detection, a 10-row preview, duplicate counts and a 5MB/20,000-row limit; export a nine-column CSV or full progress JSON through the system picker, with no new permissions.
- Full Simplified Chinese/English UI, three font sizes, reduce-transparency and reduce-motion toggles; an in-app legal panel bundles Apache-2.0, ECDICT MIT, Noto Sans SC OFL 1.1 and the privacy policy.
- Privacy by design: the manifest declares no permissions and the merged APK has no INTERNET; study data lives in one app-private JSON file with atomic writes and a .bak backup, and can be erased in one tap. The source code is Apache-2.0 and auditable.
```

Sources: deck counts and licenses S1:28, S1:188-202; SM-2 S1:29; card geometry S1:40-44; dual windows S1:54; import/export S1:49-53; privacy S1:179-186 and S5.

## 5. Keywords (10)

`vocabulary` `flashcards` `english learning` `spaced repetition` `SM-2` `CET-4` `CET-6` `offline` `PICO` `open source`

- All ten map to shipped content: the CET-4/CET-6 decks (S1:28), the SM-2 scheduler (S1:29), offline zero-permission architecture (S1:7, S5) and the Apache-2.0 repository (U1).
- Do not add TOEFL/IELTS/graduate-exam keywords: those decks are roadmap items only (S1:222-223). Keyword field limits follow the live console form (待核, S6 §4.4).

## 6. First Release Notes (Version 1.0)

```text
WordSpace 1.0 - first public release (PICO Space Program entry):
- 3 ECDICT (MIT) decks with 2,100 cards: CET-4 core 1,000, CET-6 core 800, daily 300; start the first card right after onboarding.
- Full SM-2 spaced repetition with Anki-style 1m/10m steps, graduation intervals and daily caps; four grades with live interval previews and undo; automatic Mistake Book.
- 760x470dp white liquid-glass double-sided card with real Y-axis 3D flip and two queued backdrop cards; offline system TTS with adjustable speed; gaze+pinch, controller and Bluetooth keyboard support.
- 520x720 live stats board synced with the main window; stats page with streak, retention, grade distribution, 7-day bars and a 18-week/126-cell calendar heatmap.
- CSV/TSV/semicolon/pipe/Anki plain-text import wizard with encoding/delimiter detection and 10-row preview; SAF export of a nine-column CSV and full progress JSON.
- Full Simplified Chinese/English UI, three font sizes, reduce-transparency/motion and >=60dp accessible hit targets; in-app legal panel with four bundled license/privacy texts.
- Zero permissions, no network, no account, no ads, no data collection; atomic local storage with .bak backup and one-tap erase; Apache-2.0 open source.
```

(Condensed from S2 `version.notes`; release notes must match the shipped build and contain no links or misleading claims per S6 E7.)

## 7. Reviewer Notes (≤1000 characters; 991 chars)

```text
Offline education app: no account, network or permissions; no test account needed. PICO Space Pro (PICO OS 6); input via controller, gaze+pinch or keyboard (Space flip, 1-4 grade, R speak, Esc back).
1) Launch; onboarding pick CET-4 Core, 20 new words/day; first card "state". 2) R/tap speaker for offline TTS; Space/tap flips; try four grades with interval previews; grade one card Again twice, check Mistake Book. 3) Stats > open separate board; verify wordspace_stats_board syncs; close/reopen via both close buttons. 4) Decks > Import CSV/TSV (header word,phonetic,pos,meaning,example) or Anki txt; check 10-row preview/counts, name, study. 5) Settings: switch English/中文, font sizes, reduce motion/transparency; About > Licenses: four legal texts. 6) Data & privacy > Export CSV: header word,phonetic,pos,meaning,deck,interval,ease,due,reviews; export JSON. 7) Erase all data, restart: onboarding returns. No manifest permissions; no INTERNET in APK. If TTS silent, check engine/volume.
```

(English mirror of the seven-step path in S2 `review_notes`; the Global review form may accept English notes.)

## 8. Age-Rating Self-Assessment

- Content: a general English-learning tool with CET-4/CET-6 and daily vocabulary; no violence, gore, horror, sexual content, drugs, gambling or crime instruction (S1:28; S5 §6).
- No social or UGC: no accounts, chat, comments or public posting; user-imported lists are parsed and stored locally only (S5 §3; S6 F8).
- No monetization: free first release, no ads, no in-app purchases, no lotteries (S1:7; S6 G7/F9).
- Data/permissions: zero manifest permissions, no INTERNET, no personal-data collection; no device identifiers, location, camera, microphone, eye/hand tracking or spatial mesh data (S5 §1–2; S6 §2).
- Children: not designed specifically for children under 14; name/description/icon avoid "for kids/children" wording; the privacy policy includes a minors clause (S5 §6; S6 F7).
- Conclusion: for mainland China, PICO assigns 8+/12+/16+ from content review with no questionnaire; the expected rating is **8+** (no stranger communication, which the 8+ tier requires), subject to the platform result (待核, S6 F10). For Global, complete the free **IARC questionnaire** truthfully (no violence/sexual/horror/gambling/communication/UGC/ads/IAP) and expect the lowest rating band; do not place rating icons yourself; enter the IARC certificate ID in the console (S6 F10).

## 9. Permissions Statement (for the privacy/permissions fields)

- The manifest declares no `<uses-permission>`; the merged debug and release APKs contain no `INTERNET` (verified with aapt2 per S1:181-182 and S5:10-12; re-run `aapt2 dump permissions` on the final release APK before submission, S6 §2.3).
- The only packaged permission is the signature-level `io.github.boulea7.wordspace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` auto-generated by AndroidX for internal broadcast receivers; it is granted at install, shows no prompt and touches no user data (S5:12; S6 §2.1).
- Import uses SAF `ACTION_OPEN_DOCUMENT`: the app reads only the single file the reviewer picks in the system picker; no storage permission, no folder scanning, no persistent grant (S1:203; S5 §3).
- Export uses SAF `ACTION_CREATE_DOCUMENT`: writes CSV/JSON only to the single Uri the user creates (S1:53).
- Pronunciation uses the Android system `TextToSpeech` offline engine; the app bundles no audio and never records (no microphone permission); if the system TTS engine uses online voices, that behavior is governed by the engine provider's policy (S5 §4).
- `android.hardware.vr.headtracking` with `required="false"` is a hardware-feature declaration for compatibility, not a permission (S6 §2.1).
- The app does not request network, camera, microphone, location, phone, contacts, eye-tracking, hand-tracking or spatial-data permissions and does not call low-level eye/hand APIs; gaze hover and pinch arrive as high-level system input events (S6 §2.2; S4 Q6).

## 10. Screenshot Captions (one title per image, 7 frames)

| # | Asset (repo-relative path) | One-sentence caption (English) |
| --- | --- | --- |
| 1 | `store/detail-1.jpg` (`real-study-card-front-zh.png`) | A spatial double-sided card that learns your memory rhythm: word, IPA and offline pronunciation |
| 2 | `store/detail-2.jpg` (decks + card front/back, three steps) | Start in three steps: pick a bundled deck, flip the spatial card for meaning, grade with four SM-2 buttons |
| 3 | `store/detail-3.jpg` (`real-today-zh.png` + `real-stats-board-zh.png`) | The main window and a 520x720 live stats board stay in sync; numbers update with every grade |
| 4 | `store/detail-4.jpg` (`real-decks-top-zh.png` + import notes) | Import CSV/TSV/Anki lists with encoding/delimiter detection and a 10-row preview before creating the deck |
| 5 | `store/detail-5.jpg` (`real-stats-board-zh.png` + stats notes) | Streak, retention, grade distribution, 7-day bars and a 126-cell study calendar heatmap |
| 6 | `store/detail-6.jpg` (`real-today-en.png` + trust tiles) | Zero permissions, fully offline, bilingual and accessible: three font sizes, reduced motion, 60dp targets |
| 7 | Proposed `store/detail-7.jpg` (source `store/screens/real-settings-export-zh.png`; to be produced) | Your data stays on device: export a nine-column CSV or progress JSON in one tap, or erase everything |

---

# 三、提审字段映射与提交前待办

## 11. 控制台 / 表单字段映射

| 商店字段 | 中文取值 | English 取值 | 备注 |
| --- | --- | --- | --- |
| 应用名称 | 空间单词卡 WordSpace | WordSpace（备选 WordSpace: Offline Spatial Flashcards） | 先做平台名称查重（待核，S6 B5/E7） |
| 副标题/一句话简介 | 在空间里，把单词真正记住。 | Remember words for real, in space. | 平台一句话 ≤60 字符、Vibe ≤80（S6 E7）；本包短描述字段另见 §3 |
| 短描述 | §3 代码块（79 字符） | §二.3（55 字符） | 满足任务 ≤80 字 |
| 详细描述 | §4 代码块 | §二.4 代码块 | 任务上限 1500 字；Vibe 字段 1000 字符时用 S2 短版 |
| 关键词/标签 | §5 十个 | §二.5 十个 | Vibe 官方分类键唯一：`vibelab_server_vibe_app_tag_education`（S2:49-50） |
| 版本说明 | §6 代码块 | §二.6 代码块 | 与最终提交 APK 的 versionName 1.0 一致（S2:69） |
| 审核备注 | §7 代码块（722 字符） | §二.7 代码块（991 字符） | 均 ≤1000 字符，含复现步骤与「无需账号」 |
| 年龄分级 | 自评预期 8+，以平台结果为准 | IARC 问卷如实作答，预期最低档 | 不得自行使用分级图标（S6 F10） |
| 隐私政策 URL | `{{隐私政策网址}}`（候选：U2 仓库 PRIVACY.md，已公开可访问） | 同左或独立英文托管页 | 控制台 CN/Global 分两个 URL；须写明存储地点、主体与 `{{发行主体}}` 一致（S6 F1） |
| 联系邮箱 | `{{联系邮箱}}` | `{{联系邮箱}}` | 项目当前公开联系渠道为 GitHub Issues：https://github.com/Boulea7/wordspace-xr/issues （S1:186、S5 第 7 节）；是否在商店字段填邮箱由开发者决定 |
| 运营主体 | `{{发行主体}}` | `{{发行主体}}` | 必须与 PICO 开发者组织认证主体全称一致（S6 A3/F1） |
| 分类 | 应用 → 教育（学习） | App → Education | 不选游戏，避免版号/实名防沉迷口径（S6 §4.5/F7；最终类目树以控制台为准，待核） |
| 特性支持勾选 | 仅「支持手柄」（`controller_support`） | Controller support only | 不勾选眼动/手追/面部/MR/Avatar/体感：真机验收未完成前不虚标（S2:103-106、S4 Q6） |

## 12. 字数自检（对本文件代码块正文实测）

| 字段 | 限制 | 实测 | 结论 |
| --- | --- | --- | --- |
| 中文短描述 | ≤80 字 | 79 字符（去空白 72） | 通过 |
| 中文长描述 | ≤1500 字 | 约 1120 字符（含标点/项目符号，不含换行；脚本 `len` 含换行 1128） | 通过 |
| 中文审核备注 | ≤1000 字符 | 722 字符（含换行；去空白 659） | 通过 |
| 英文短描述 | ≤80 字符 | 55 字符 | 通过 |
| 英文审核备注 | ≤1000 字符 | 991 字符（含换行；去空白 853） | 通过 |
| 英文长描述 | ≤1500 字（按非空白字符计） | 1463 非空白字符（含换行总长 1720） | 通过 |

## 13. 提交前必须完成的核对（本包不替代真机验收）

1. 用最终提交的 release（或 Vibe Lab 云端签名）包逐项核对 §4/§二.4 每个功能句仍真实存在；当前源码 HEAD 为 `6e0c4c775ef74f3ba586878df2ea09708ad76c0c`（本机 `git rev-parse HEAD`，2026-12-04），远端 `main` 当时在 `d1796a2`，最新「设置导出区按钮发丝边」提交尚未 push；走 Vibe Lab 前需 push 并把完整 40 位 SHA 填入 S2 `build.commit_sha`（S2:93-97、S1:173-175）。
2. 在 PICO Space Pro 完成凝视+捏合、手柄、蓝牙键盘、系统离线 TTS 真机验收与 S1:205-215 要求的 30 分钟 soak；采集 1–7 张 2560×1440 真机图替换/增补 `store/detail-1..7.jpg`，重跑 `python3 tools/make_store_assets.py`（S3 再生方法）。
3. 第 7 张详情图（设置/数据导出/法律面板）需合成或拍摄后再上传；当前只有 `store/screens/real-settings-export-zh.png` 真实渲染帧。
4. 填写 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`；确认隐私政策与最终 APK 的 Manifest/行为一致（S6 开头事实边界与 §2.3）。
5. 控制台名称查重、类目、年龄分级（CN 平台评定 / Global IARC）、隐私 URL 可访问性与用户协议 URL（S6 F1）。
6. 本包未使用任何第三方游戏/影视 IP 名称、角色或美术；词库署名与许可（Apache-2.0 / ECDICT MIT / Noto Sans SC OFL 1.1）已在应用内法律面板与仓库中保留（S1:188-202、S5）。

---

*本文件是商店上架文案工作底稿，所有可直接复制的文案均在 `text` 代码块中；事实来源以「S1–S6 / U1–U3」标注对应上方来源清单。生成日期 2026-12-04。*
