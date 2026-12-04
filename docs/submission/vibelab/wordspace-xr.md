# 空间单词卡 WordSpace — Vibe Lab 新建作品提交包（网页表单逐字段稿）

> 生成日期：2026-12-05。用途：在 <https://developer-cn.picoxr.com/vibelab/myapp/create> 「发布新作品」单页长表单逐字段粘贴/上传，并与 PICO Space Program 2026 官网作品确认联动。
> 表单事实（字段、限制、选项、校验文案、上传控件）来自当日只读实测地图 `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05，未点击任何提交/保存/上传，未输入内容）。
> 产品事实全部来自应用仓库 `/Users/ln/Developer/Personal/wordspace-xr`（GitHub <https://github.com/Boulea7/wordspace-xr>，`gh repo view` 实测 `visibility: PUBLIC`、默认分支 `main`）。
> 上层完整申报稿 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/wordspace-xr.md`（2026-12-04，覆盖 Space Program 报名 + 金陀螺奖 + 完整操作/限制披露）仍然有效；本文件只做 Vibe Lab 网页表单的可执行提交包，口径与其一致，并按 2026-12-05 最新仓库状态刷新 SHA、测试数、自检结果与素材。
> 同批格式参照：`./lamp-letters-xr.md`（同一 workflow 的兄弟应用提交包）。
> 本包不含任何个人信息；**联系邮箱、两处协议勾选、最终「提交审核」动作必须由用户本人完成**。本包只在 pico-space-pro-kit-claude 文档仓新建本文件，并在 `/Users/ln/Developer/Personal/_assets/vibelab/wordspace-xr/` 生成编号上传集；未改动 wordspace-xr 应用仓库任何跟踪文件（撰写后 `git status --short` 仍干净；自检器为只读运行）。

---

## 0. 提交锁定信息（先核对再填表）

| 项 | 值 | 核对证据（2026-12-05 本机实测） |
| --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/wordspace-xr` | `git -C /Users/ln/Developer/Personal/wordspace-xr remote get-url origin` = `https://github.com/Boulea7/wordspace-xr.git`；`vibelab.yaml` `build.repo_url`；`gh repo view Boulea7/wordspace-xr` → `PUBLIC` / `main` / `pushedAt 2026-12-04T06:47:13Z` |
| 仓库可见性 | **公开**（表单选「公开」，无需 Deploy Key） | `vibelab.yaml` `build.repo_visibility: public`；`git ls-remote origin refs/heads/main` 可匿名读取 |
| Commit ID（当前值） | `fefa6892365ef7429782c5310be4a47334253afe` | `git rev-parse HEAD`（40 位十六进制）；`git ls-remote origin refs/heads/main` 同为 `fefa6892…253afe`；`git status -sb` = `## main...origin/main`（无 ahead/behind）；HEAD 提交时间 2026-12-04 14:46:37 +0800，主题「ci: use the runner's preinstalled Android SDK instead of setup-android」 |
| **提交当天必须刷新** | 提交前在 `/Users/ln/Developer/Personal/wordspace-xr` 执行 `git rev-parse HEAD`；若期间有新提交，先由本人授权 `git push origin main`，再用最新 40 位 SHA 替换本表与表单值 | CONSOLE_MAP §1.4：审核与云端构建都锁定该 commit；仓库地址发布后不可改；每次更新需新 commit 且版本名称变化 |
| 包名 applicationId | `io.github.boulea7.wordspace` | `app/build.gradle.kts` `namespace`/`applicationId` 均为此值；自检器输出「applicationId = io.github.boulea7.wordspace（非模板默认值）」；**首次提交后不可改**（改了即另一个应用） |
| 版本名称（展示用） | `1.0` | `app/build.gradle.kts` `versionName = "1.0"`、`versionCode = 1`；`vibelab.yaml` `version.name: "1.0"`；versionCode 由平台覆写，表单不填 |
| 技术栈 | Android Spatial（单选预设项） | `vibelab.yaml` `build.tech_stack: android_spatial`；Kotlin 2.1.20 + PICO Spatial SDK BOM 6.3.4（core/foundation/ui-platform/ui-foundation/ui-design/ui-sense/ui-tracking + Spatial Compose）；Gradle wrapper 8.13、AGP 8.13.2；compileSdk/targetSdk 35、minSdk 35；仅 `arm64-v8a`；单 Application module |
| 内容类型 | 应用（单选） | `vibelab.yaml` `app.category: application`（教育学习工具，无游戏循环/计分） |
| 本地自检（本包撰写时复跑） | `python -I /Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_check.py /Users/ln/Developer/Personal/wordspace-xr` → **汇总 PASS 27 · WARN 1 · FAIL 0，结论 PASS** | 2026-12-05 用 `/tmp/lamp-assets-venv/bin/python -I` 运行；唯一 WARN 为根目录 `local.properties` 仅本机存在且已被 `.gitignore` 忽略（云构建自备 ANDROID_HOME，属预期）；另实测 release APK 24.65 MiB（<100 MiB）、`zipalign -c -P 16` 通过、1 个 `.so`（arm64-v8a）ELF `PT_LOAD p_align ≥ 0x4000` |
| 质量口径（README 当前值） | **175 个 JVM 测试全绿**（22 个 test-results XML，failures/errors/skipped 均 0，含 19 个 Roborazzi 截图测试与 46 分钟确定性 soak 模拟）；`tools/spatial-lint` strict 实跑 74 文件 0 error / 0 warning；GitHub Actions CI 跑单测 + assembleRelease + spatial-lint + 词库行数校验 | `README.md` 第 34/58/148/217/309/343 行；`vibelab.yaml` 头部自检记录（2026-12-04 复跑退出码 0）。本次未重跑 Gradle，以仓库 README/测试结果 XML 与自检器为准 |

---

## 1. 逐字段填写表（按表单右侧锚点顺序）

字数均用 `/tmp/lamp-assets-venv/bin/python -I` 按 Unicode code point 实测（全部字符在 BMP，与浏览器 `String.length` 一致），统计脚本留存于 `/tmp/vibelab-wordspace/build_final_set.py`，日期 2026-12-05。

### 1.1 目标发布地区

| 字段 | 填写 | 规格 | 来源 |
| --- | --- | --- | --- |
| 目标发布地区 | 中国大陆地区（页面固定，不可选） | — | CONSOLE_MAP §1.3 |

### 1.2 作品基本信息

| 字段 | 填写内容 | 字数/规格校验 | 来源文件 |
| --- | --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/wordspace-xr` | URL 合法（39 字符）；作品发布后仓库地址不能改 | `vibelab.yaml` `build.repo_url`；`git remote` |
| 仓库可见性 | **公开**（输入合法 GitHub 地址后该控件出现） | 公开仓无需 Deploy Key | `gh repo view` PUBLIC；CONSOLE_MAP §1.3/§1.4 |
| GitHub Commit ID | `fefa6892365ef7429782c5310be4a47334253afe`（**提交日按 §0 刷新**） | 40 位十六进制 ✓（页面校验「请输入 40 位十六进制 Commit ID」） | `git rev-parse HEAD`；`git ls-remote` |
| 技术栈 | **Android Spatial**（单选预设第一项，不要选「其他」） | 页面预设；「其他」自定义 ≤20 字符 | `vibelab.yaml` `build.tech_stack`；CONSOLE_MAP 截图 `03-dropdown-techstack.png` |
| 内容类型 | **应用**（单选） | 页面预设：应用 / 游戏 | `vibelab.yaml` `app.category`；截图 `04-dropdown-contenttype.png` |
| 特性标签 | **只勾「手柄」**（至少 1 项，满足必填） | 9 选多：体感追踪 / 手势追踪 / 视线追踪 / 表情模拟 / Avatar / 混合现实 / 混合现实捕捉 / 手柄 / 不支持上述任何特性 | `vibelab.yaml` `build.features: [controller_support]` 及注释；上层申报稿第 4/5 节；口径见 §5-R3 与 §4-5 |
| 版本名称 | `1.0` | 3/50 字符 ✓（与 `app/build.gradle.kts` `versionName` 一致；页面示例 V1.0.0，本仓版本名即 `1.0`） | `app/build.gradle.kts`；`vibelab.yaml` |
| 版本说明 | 见 §2.2 可粘贴稿 | **773/1000** ✓ | 改写自 `vibelab.yaml` `version.notes`（原清单稿更长，本包压缩并补入眼动捏合路径与 175 测试口径） |
| AI IDE | **Claude Code**（单选预设项，精确匹配，不要选「其他」） | 预设项顺序含 Claude Code / Codex CLI / Cursor / Trae CLI / GitHub Copilot / OpenCode V2 / CodeBuddy Code / Qoder CLI / Antigravity CLI / Grok CLI / 其他 | `vibelab.yaml` `build.ai_tool: "Claude Code"`；本仓全部生产记录（README、vibelab.yaml、提交历史、`/tmp/vibelab-wordspace/` 本轮资产脚本）均为 Claude Code 多代理工作流 |
| 主要 AI 模型 | 自定义输入 **`Claude Haiku/Opus`**（**17/20** 字符 ✓）；若控件强制走搜索列表，则搜 `Claude` 选提交时列表中与实际分工相符的条目 | 可搜索下拉（接口 `/api/v1/vibe-app/ai-models`，数百项、虚拟列表需搜索加载）+ 自定义 ≤20 字符 | `vibelab.yaml` `build.ai_model` 注释如实记录：Claude Haiku 承担大规模扇出与常规任务，Claude Opus 5.5 用于关键设计/审查/构建，经 Claude Code 多代理工作流完成；清单长值「Claude Haiku 与 Claude Opus 5.5 混合（Claude Code 多代理生产链路）」超网页自定义 20 字符，故网页用压缩写法；备选 `Claude Haiku 与 Opus`（19 字符） |
| 队友 | **留空**（选填）。若用户本人有真实队友且希望展示，可由本人填最多 3 个纯文本姓名、不重名、每个 ≤20 字符 | 选填；页面实测每个 ≤20（旧文档写 ≤10，以页面为准） | `vibelab.yaml` `teammates: []`；仓库版权人为个人 Boulea7，AI 代理不是人类队友 |

### 1.3 素材物料

| 字段 | 填写/上传 | 规格校验 | 来源 |
| --- | --- | --- | --- |
| 作品名称 | `空间单词卡` | 5/50 字符 ✓；必须与 Space Program 官网作品确认、上层申报稿、海报/图标落款完全同名（英文品牌名 WordSpace 仅出现在简介/素材） | `vibelab.yaml` `app.name`；`strings.xml` `app_name`；上层稿第 1 节 |
| 一句话简介 | 见 §2.1 | **68/80** ✓（眼动+捏合路径打头的版本；备选 67 字功能版见 §2.1 末） | 本包据 `vibelab.yaml` `app.slogan` 与上层稿 §2 改写 |
| 作品简介 | 见 §2.3 | **954/1000** ✓；首行必须逐字为 `【PICO Space Program 参赛作品】`（25 字符；Space Program 靠此前缀 + 同仓库链接关联 Vibe Lab 作品，勿删） | 改写自 `vibelab.yaml` `app.description`；CONSOLE_MAP §2.3/§4 |
| 内容标签 | 按顺序添加 5 个：**教育学习**（从下拉字典点选中文项）；**背单词**、**四六级**、**间隔重复**、**离线开源**（自定义输入） | 5 个 × 4/3/3/4/4 字符，均 ≤10 ✓；页面上限 5 个、单个 ≤10 字符（官方发布指南写最多 10，以页面为准） | 字典 11 项见 CONSOLE_MAP §1.3；标签策略见 §5-R8 |
| 作品图标 | 上传 `/Users/ln/Developer/Personal/_assets/vibelab/wordspace-xr/01-icon-1024x1024.png` | 1024×1024 PNG，305,870 B（0.29 MiB）≤4 MB ✓；页面 accept jpg/jpeg/png；同内容 JPG  canonical 版 `icon-1024.jpg`（86,354 B，与仓库 `store/icon-1024.jpg` 字节一致）亦可上传 | 仓库 `store/icon-1024.jpg` 品牌锁图（`tools/make_store_assets.py` 的 `render_icon` 矢量生成）；本包无损转 PNG 以贴合任务 PNG 规格 |
| 宣传海报（横版，必填） | 上传 `/Users/ln/Developer/Personal/_assets/vibelab/wordspace-xr/02-poster-2560x1440.jpg` | 2560×1440 JPEG（16:9），283,529 B（0.27 MiB）≤5 MB ✓ | 干净底重合成版（见 §3 provenance）；构图同仓库 `store/poster-2560x1440.jpg`，源帧 `real-study-card-front-zh.png` |
| 详情页截图（必填，1–7 张） | 按文件名编号顺序上传 **7 张**：`03-detail-1-card-front.jpg`、`04-detail-2-three-steps.jpg`、`05-detail-3-two-windows.jpg`、`06-detail-4-import.jpg`、`07-detail-5-stats-board.jpg`、`08-detail-6-offline-privacy.jpg`、`09-detail-7-flip-hero.jpg` | 均 2560×1440 JPEG，248,724–335,788 B（0.24–0.32 MiB），单张 ≤5 MB ✓；数量 7 在上限内 | 与 `vibelab.yaml` `detail_images: detail-1..7` 角色一一对应；均为干净底重合成版，源帧映射见 `store/README.md` |
| 详情页视频 | **不上传**（选填；仓库无 mp4/mov/webm，`vibelab.yaml` `videos: []`，`_assets/videos/` 无 wordspace 目录） | 如补：mp4 ≤500 MB、1080p/1440p，每组配 2560×1440 封面 JPG/PNG ≤5 MB | 建议见 §4-7 / §5-R6 |

### 1.4 其他信息与提交须知

| 字段 | 填写 | 规格 | 来源 |
| --- | --- | --- | --- |
| 联系邮箱 | **留空，由用户本人填写**（页面无红星但提示「请务必填写有效邮箱，作品反馈与平台重要通知均通过该邮箱送达」；≤50 字符邮箱格式） | 用户本人信息，代理不得代填；仓库口径联系方式走 GitHub Issues | CONSOLE_MAP §1.3/§3；`vibelab.yaml` 中 `contact_email` 为注释占位 |
| 审核备注 | 见 §2.4 可粘贴稿 | **824/1000** ✓ | 本包据 `vibelab.yaml` `review_notes` 七步路径与上层稿第 4 节撰写，含体验路径、无电脑伴侣/网络/账号/测试账号说明与素材来源诚实声明 |
| 提交须知复选框 | 提交前由**用户本人**勾选同意《创作者平台用户协议》《创作者平台隐私政策》 | 必勾 | CONSOLE_MAP §1.3；注意页面两个协议链接 href 与文字互换是站点笔误（§5-R12），按文字勾选即可 |

---

## 2. 可直接粘贴的文案（字数已通过 Python 脚本实测）

### 2.1 一句话简介（68/80 字符，原样粘贴）

```text
在 PICO Space Pro 上注视单词卡、捏合翻面背单词：2100 张离线词卡、SM-2 间隔复习、双窗口统计，零权限全离线开源。
```

备选（67/80，功能罗列版，与上层申报稿一致；若更想突出词库规模可用此条）：

```text
2100 张离线词卡 × SM-2 间隔复习：会 3D 翻面的空间单词卡，双窗口实时统计，零权限、全离线、Apache-2.0 开源。
```

### 2.2 版本说明（773/1000 字符，粘贴到「版本说明」）

```text
空间单词卡 1.0 首个公开版本（PICO Space Program 参赛版）：
- 内置 3 个 ECDICT（MIT）词库共 2100 张卡：CET-4 核心 1000、CET-6 核心 800、日常高频 300，首启选词并设定每日新词量后即可学习；
- 完整 SM-2 间隔重复与 Anki 式 1 分钟/10 分钟学习步、毕业间隔与每日新词/复习限额，四评级带实时间隔预览与撤销；
- 760×470dp 白瓷液态玻璃双面卡：单词、IPA、词性、中文释义与系统离线 TTS；真实 Y 轴透视翻面加中段脉冲，卡后两张队列预览卡；支持视线注视高亮后捏合翻面、手柄射线扳机、键盘 Space/Enter 翻面与 1-4 评级、R 重播、Esc 返回；
- 错词本自动收录/移出与到期练习；统计页含连续天数、近 30 天保持率、评级分布、近 7 天柱与近 18 周 126 格学习日历热力图，独立 520×720 看板窗口与主窗口即时同步；
- CSV/TSV/分号/竖线与 Anki 纯文本导入向导：编码与分隔符检测、前 10 行预览、重复计数与原子建库；SAF 导出 9 列 CSV（word,phonetic,pos,meaning,deck,interval,ease,due,reviews）与完整进度 JSON；
- 内建「开源许可 · 隐私 · 署名」法律面板（Apache-2.0、ECDICT MIT、Noto Sans SC OFL、隐私政策四份随包文本）与 GitHub 源码入口；
- 简体中文/English 全量切换、三档字号、减少透明度、减少动效与 60dp 热区；零权限、无网络、无账号、无收集，数据原子落盘加 .bak 可一键清空；应用代码 Apache-2.0 开源，175 个 JVM 测试与 CI 守护。
```

### 2.3 作品简介（954/1000 字符；首行前缀是 Space Program 关联硬要求，勿删）

> 粘贴到富文本编辑器后，6 条 `- ` 要点若未自动转成列表，可用编辑器列表按钮逐条转换；文字内容不要增删。编辑器支持 H1–H3、加粗、无序/有序列表、代码块、链接。

```text
【PICO Space Program 参赛作品】
空间单词卡 WordSpace 是面向 PICO Space Pro 的开源空间背词应用（Android Spatial 原生，Kotlin + PICO Spatial SDK）：内置 2100 张由开源词典 ECDICT（MIT）派生的真实词卡（CET-4 1000 / CET-6 800 / 日常 300），含单词、IPA 音标、词性、中文释义与系统离线 TTS；SM-2 间隔复习、空间双面卡台、统计双窗口与 CSV/JSON 导入导出。

- 眼动+捏合怎么用：学习页视线停在单词卡上，等系统凝视高亮后裸手捏合即翻面；也可用手柄扳机、键盘空格/回车或点「显示答案」。翻面后出现重来/困难/良好/简单四评级，按钮实时显示下次间隔，捏合、扳机或键盘 1-4 等价评级。
- 真实词卡：喇叭按钮或按 R 调用 Android 系统离线 TTS 朗读，进卡自动朗读、语速 0.8/1.0/1.2 可调；内置库无例句，导入带 example 列的 CSV/TSV/Anki 词表后才显示例句。
- 科学复习：精确 SM-2 加 Anki 式 1 分钟/10 分钟学习步、毕业间隔与每日新词/复习限额，可撤销；一张卡累计两次「重来」入错词本，连续三次通过移出。
- 空间卡台：760×470dp 白瓷液态玻璃双面卡绕 Y 轴真实透视翻面（1200dp 相机距离、中段脉冲），卡后叠放两张队列预览卡形成纵深；开启减少动效后退化为淡入。
- 双窗口看板：520×720 独立统计窗与主窗口共享同一状态，评级后今日三数、评级分布、近 7 天柱与近 18 周 126 格学习日历即时同步，窗口可移动缩放。
- 导入导出与隐私：CSV/TSV/分号/竖线/Anki 纯文本自动识别编码与分隔符、前 10 行预览；经系统 SAF 导出 9 列 CSV 与进度 JSON。Manifest 零权限、合并 APK 无 INTERNET，无账号无统计无收集，数据原子写入带 .bak、可一键清空；中英双语、三档字号、减少透明度/动效、≥60dp 热区。

代码 Apache-2.0 开源，词库遵循 ECDICT MIT；四份许可与隐私文本随包内置，可在应用「关于」中查看。
```

### 2.4 审核备注（824/1000 字符，写给审核员；粘贴到「审核备注」）

```text
审核员您好：本作品是 PICO Space Pro 原生 Android Spatial 应用「空间单词卡 WordSpace」，全程单机运行，不需要电脑伴侣、不需要联网、不需要账号，也没有测试账号；云端构建安装后在头显应用库打开即可完整体验。
推荐体验路径（约 5 分钟）：
1. 首启引导选择「CET-4 核心词」、每日新词量 20，点「开始今日学习」进入第一张卡；
2. 学习页查看单词、音标、词性与中文释义，点喇叭或按 R 听系统离线 TTS（默认进卡自动朗读）；
3. 视线停在卡片上待高亮后裸手捏合翻面；也可用手柄射线加扳机，或蓝牙键盘按空格/回车，或点全宽「显示答案」；
4. 翻面后试「重来/困难/良好/简单」四按钮，第二行实时显示下次间隔；用捏合、扳机或键盘 1-4 评级；把一张卡评两次「重来」后到「错词本」确认收录；
5. 点顶栏电脑图标打开 520×720「实时学习看板」，确认与主窗口今日数字、评级分布和日历即时同步，再用窗内按钮关闭重开；
6. 到「词库」页导入一个 CSV/TSV 或 Anki txt，查看前 10 行预览与检测计数后新建词库；设置中切换 English、三档字号与减少动效；「关于」里查看四份开源/隐私文本并跳转 GitHub；设置-数据与隐私可导出 CSV/JSON 或一键清空数据（清空后重启回到引导）。
说明：所有可点元素均为标准 Compose 控件，带 Role.Button 与 contentDescription、热区≥60dp；凝视高亮与捏合走 PICO Spatial 标准输入管线，与手柄、键盘同一回调。素材图由仓库脚本基于真实 Compose 界面的 JVM 渲染合成（上传集已将测试用房间背景替换为品牌暖色渐变底），非概念图、非假 UI。若云端构建报错，可对照仓库 README（JDK 17、Gradle 8.13、./gradlew assembleRelease）。
```

---

## 3. 素材清单（Pillow 实测尺寸/体积 + 逐张 Read 看图确认）

上传目录（本包生成的最终上传集，文件名编号即表单上传/展示顺序）：

`/Users/ln/Developer/Personal/_assets/vibelab/wordspace-xr/`

检查工具：`/tmp/lamp-assets-venv/bin/python -I`（Pillow），检查与编号集生成日期 2026-12-05。9 个上传文件全部满足表单规格；**图标 PNG、海报 JPG、detail-1..8 共 11 张候选成图均已用 Read 逐张目视核查**：无第三方商业 IP 名称/文字（词卡为 ECDICT 常见词汇，署名仅 ECDICT MIT 作者 skywind3000/Linwei 与 Apache/Noto 许可）、无近黑大面积底色（深色仅为「显示答案」CTA、评级按钮与正文文字）、无半截文字或截断、**上传集不含真实房间/人物/隐私画面**（见下方 provenance）。

| 上传顺序 | 表单字段 | 上传文件（绝对路径前缀 `/Users/ln/Developer/Personal/_assets/vibelab/wordspace-xr/`） | 尺寸/格式 | 体积（字节 / MiB） | md5 前 12 | 内容与看图结论 |
| --- | --- | --- | --- | --- | --- | --- |
| 图标 | 作品图标（单文件） | `01-icon-1024x1024.png` | 1024×1024 PNG | 305,870 / 0.29 | `3cd10b085dc4` | 由仓库 `store/icon-1024.jpg`（1024² JPEG，86,354 B，md5 `7ef216a4…`，与暂存 `icon-1024.jpg` 字节一致）无损转 PNG；暖米渐变底 + 陶土同心环 + 白瓷圆角卡 + 陶土「词」字印 + WordSpace/空间单词卡；边距充足、无黑边、文字完整 |
| 海报 | 宣传海报（横版，必填） | `02-poster-2560x1440.jpg` | 2560×1440 JPEG | 283,529 / 0.27 | `568a9822a89e` | 陶土胶囊「PICO SPACE PROGRAM · 参赛作品」+ 大标题「空间单词卡 / WordSpace」+ 一句简介 + 6 个特性胶囊（2100 张离线词卡 / SM-2 / 系统离线 TTS / CSV·Anki 导入 / 双窗口看板 / 零权限零收集）；右侧学习卡正面真实界面（`state` `/steit/`、喇叭、「注视卡片高亮后捏合翻面」提示、黑色「显示答案」CTA、顶栏五按钮）；底部「开源免费 · 无广告 · 无账号 · 数据不出设备」与 `github.com/Boulea7/wordspace-xr · Apache-2.0 开源 · 简体中文 / English`；文字无截断 |
| 详情 1 | 详情截图第 1 张 | `03-detail-1-card-front.jpg` | 2560×1440 JPEG | 268,692 / 0.26 | `49551743a836` | 编号 01「一张卡，记住一个单词 / Two-sided spatial word card」：学习卡正面 + 右侧「系统离线 TTS / 双面玻璃卡 / 四档评级」三卖点 + 陶土胶囊「首启选词，30 秒内见到第一张卡」 |
| 详情 2 | 详情截图第 2 张 | `04-detail-2-three-steps.jpg` | 2560×1440 JPEG | 308,197 / 0.29 | `27ebe940db7e` | 编号 02「三步开始今天的学习」：选词库（CET-4 1000/CET-6 800/日常 300 引导帧）→ 学习翻面（state 卡正面）→ 四档评级（州/状态/情形 + 重来<1分钟/困难<1分钟/良好10分钟/简单4天）三屏箭头串联；底部「引导三步：选词库 → 定每日量 → 开始学习」 |
| 详情 3 | 详情截图第 3 张 | `05-detail-3-two-windows.jpg` | 2560×1440 JPEG | 284,188 / 0.27 | `2c90c69cb0d6` | 编号 03「主窗口 + 实时统计看板」：今日页（连续 7 天、49 到期复习/8 今日新词/3 错词、继续学习剩余 57 张、English 胶囊）与 520×720 看板（15/20/7、本轮评级 5/16 四色条、连续 7 天六日–五柱图）之间「状态实时同步」虚线标注 |
| 详情 4 | 详情截图第 4 张 | `06-detail-4-import.jpg` | 2560×1440 JPEG | 248,724 / 0.24 | `40e5148ec825` | 编号 04「导入你自己的词表」：导入预览（共 14 行/可导入 12/跳过 2/无效 1、重复计数、词库名 wordspace-import-demo）+ 右侧 4 条要点（CSV/TSV/分号竖线/Anki、UTF-8/GBK 自动识别、前 10 行预览、原子建库） |
| 详情 5 | 详情截图第 5 张 | `07-detail-5-stats-board.jpg` | 2560×1440 JPEG | 292,897 / 0.28 | `2f3b98ec17ba` | 编号 05「统计页：复习数据一眼看清」：看板特写（今日已评 15/今日新词 20/剩余可学 7、本轮评级分布、近 7 天柱）+ 左侧 4 条统计要点（四个磁贴、评级分布同源色、7 天预测与词库进度、双窗同步） |
| 详情 6 | 详情截图第 6 张 | `08-detail-6-offline-privacy.jpg` | 2560×1440 JPEG | 335,788 / 0.32 | `533964fd1348` | 编号 06「离线、零权限、为空间而生」：英文 Today 完整界面（7-day streak、Due reviews 49/New words 8/Mistakes 3 due、Resume 57 cards left、Ready/中文胶囊）+ 零权限声明/完全离线/数据只在本机/双语与无障碍四卡 + 底条「代码 Apache-2.0 · 内置词库 ECDICT (MIT) © skywind3000 / Linwei」署名完整 |
| 详情 7 | 详情截图第 7 张 | `09-detail-7-flip-hero.jpg` | 2560×1440 JPEG | 290,202 / 0.28 | `bcec038aea12` | 编号 07「在空间里翻面记住单词」：`real-study-card-flip-hero-zh.png` 的 0.26 进度 / 46.8° 缓角 Y 轴英雄帧（state/steit 清晰可读 + 两张队列背景卡纵深）+ 绕 Y 轴透视/前后卡栈/中段脉冲三卖点 + 陶土胶囊「真实 Compose 界面 JVM 渲染 · 非 mock」 |

**未采用/备选素材：**

- `detail-8.jpg`（`/Users/ln/Developer/Personal/_assets/vibelab/wordspace-xr/detail-8.jpg`，2560×1440 JPEG，273,145 B，md5 `cc1ff00883cb`，已 Read 核验干净）：编号 08「126 格日历，坚持看得见」，源 `real-stats-calendar-zh.png`（18 周 × 7 天热力图）。仓库 `vibelab.yaml` 按表单上限只注册 detail-1..7，detail-8 原定位 README/路演；若用户更想突出 126 格日历，可替换 7 张中的任一张（建议替换 `03-detail-3-two-windows.jpg` 或与 `07` 二选一），替换后仍为 7 张。
- `square-poster-1024.jpg`（1024×1024 JPEG，83,164 B，与仓库 `store/square-poster-1024.jpg` 字节一致）：矢量品牌锁图。Space Program 规则 PDF 提及 1:1 方海报，但 Vibe Lab 现行表单只有横版海报入口，**本表单不上传**；留作赛事材料/金陀螺/社媒。
- 仓库 `store/screens/real-*.png` 共 19 帧真实 Compose JVM 渲染（主窗 2240×1360、看板 1040×1440），是所有成图的真实 UI 源；原始 PNG 非 2560×1440，不能直接上传。
- 视频：仓库无 mp4；如提交前按 `docs/ROADSHOW.md` 分镜补录真机 1–3 分钟实录（钩子帧→翻面→四评级→双窗口→导入/统计→开源收尾），导出 mp4 1080p/1440p（≤500 MB）并备 2560×1440 封面后可在表单加传（最多 3 组）。

**素材 provenance 与「无真实房间」处理（重要）：**

仓库官方管线 `tools/make_store_assets.py` 把 `store/screens/real-*.png`（Roborazzi + Robolectric 在 JVM 渲染的真实 Compose 界面，喂随包真实 2100 词库与生产控制器状态）合成进白瓷玻璃版式。按 `store/README.md` 第 85–101 行记载，这些截图帧的测试宿主使用一张真实房间照片 `app/src/test/resources/store-backdrop/room.jpg`（1920×1200，仅测试源集、不打进 APK）作为 86% 透明玻璃窗的背景；因此仓库内跟踪的 `store/poster-2560x1440.jpg` 与 `store/detail-1..8.jpg` 窗缘可见暖色房间影像。为满足本提交包「无真实房间/他人隐私画面」的看图口径，本轮资产准备在**临时副本** `/tmp/vibelab-wordspace/ws-clean/`（仓库完整拷贝，未触碰原仓）中：① 用 `/tmp/vibelab-wordspace/make_clean_room.py` 程序化生成暖色奶油渐变 + 陶土同心环 + 柔光斑 + 轻颗粒的品牌底图 `clean-room.jpg`（1920×1200，md5 `efd78d18…`），仅替换临时副本内的 `store-backdrop/room.jpg`（替换后两文件 md5 相同）；② 重跑 `:app:recordStoreScreens` 重录真实界面帧（日志 `/tmp/vibelab-wordspace/gradle-record-tz2.log`）；③ 重跑 `tools/make_store_assets.py` 重合成海报/detail（日志 `/tmp/vibelab-wordspace/compose2.log`，逐文件 `[ok]` 像素/格式/字节校验）；④ 把干净成图复制到 `_assets/vibelab/wordspace-xr/`（即上表 `02`–`09` 的字节源 `poster-2560x1440.jpg`、`detail-1..7.jpg`）。UI 像素仍是同一套生产 Compose 代码的真实渲染，仅测试宿主背景由真实房间照片换为程序生成品牌底；本包已对全部最终图逐张 Read 确认干净、完整、合规。编号集与字数由 `/tmp/vibelab-wordspace/build_final_set.py` 幂等生成（`/tmp` 为临时目录；持久上传物是 `_assets` 下 9 个编号文件，复现配方见 §8）。

尺寸/体积复核命令（可复跑）：

```sh
/tmp/lamp-assets-venv/bin/python -I - <<'PY'
from PIL import Image
import glob, os
for p in sorted(glob.glob("/Users/ln/Developer/Personal/_assets/vibelab/wordspace-xr/0[1-9]-*")):
    im = Image.open(p)
    print(os.path.basename(p), im.format, im.size, os.path.getsize(p))
PY
```

---

## 4. 待用户本人补的项（代理不得代填）

1. **联系邮箱（唯一硬性留白字段）**：在「其他信息」填用户本人常用有效邮箱（≤50 字符），用于接收审核结果与平台重要通知。仓库目前联系方式口径是 GitHub Issues，`vibelab.yaml` 未写真实邮箱。
2. **两处协议勾选 + 最终提交**：《创作者平台用户协议》《创作者平台隐私政策》复选框必须本人勾选；「保存草稿 / 提交审核」按钮由本人或其明确授权的执行代理在核对本包后操作。本任务全程未点击任何提交类按钮。
3. **Space Program 报名状态与手机号**：`spaceprogram-cn.picoxr.com` 无登录态，是否已报名只能由用户用报名手机号查询；官网作品确认表需要该 11 位手机号（见 §6）。若尚未报名，需本人完成报名表（组长姓名、团队人数（个人参赛填 1）、团队/开发者名称、电话、微信、邮箱、意向赛道选「Spatial 空间应用创作 - Android Kotlin Compose」、同意条款）。截止 **2026-12-19 09:00（北京时间）**。另：上层稿记录第十一届金陀螺奖报名 **2026-12-06** 截止（即本包生成次日），如仍计划参评需本人尽快处理（类目建议第 12 类「VR/AR 创新之星」，详见上层稿第二节）。
4. **队友（选填）**：如确有人类队友且愿意展示，由本人提供最多 3 个真实姓名（每个 ≤20 字符、不重名）；本包默认留空。
5. **特性标签增补决定（真实性口径）**：本包建议表单只勾「手柄」，与 `vibelab.yaml` 申报一致。凝视高亮 + 捏合走 PICO Spatial 标准输入管线（`spatialHoverEffect` + 标准 `clickable`/`Role.Button`/`contentDescription`，源码中 110 处语义/角色标注），应用不声明 `EYE_TRACKING`/`HAND_TRACKING` 权限、不读取眼动/关节数据；但凝视+捏合与裸手手势在 PICO Space Pro 上的专项真机验收（含命中率、30 分钟 soak）尚未完成（仓库仅有 JVM 确定性 soak 模拟 `SoakSimulationTest` 与 `docs/SOAK_CHECKLIST.md` 待真机执行）。若用户已在 Space Pro 完成眼动/捏合验收并希望获得「视线追踪」「手势追踪」筛选曝光，可在表单加勾对应项；未验收前不建议虚报，避免审核员按专项标签做体验时产生预期差。文案 §2.3/§2.4 已如实写明三条等价路径。
6. **提交日 SHA 复核**：若提交前 wordspace-xr 有新 commit（或本包撰写后其他会话改动仓库），重新 `git rev-parse HEAD` 并更新表单 Commit ID；当前值 `fefa6892365ef7429782c5310be4a47334253afe` 已于 2026-12-05 核对与 `origin/main` 一致且已推送（公开仓）。
7. **真机素材/视频（可选增强）**：若时间允许，按 `docs/SOAK_CHECKLIST.md` 完成真机浸泡与 1–7 张 2560×1440 真机截图（或 1–3 分钟视频 + 封面），以同名角色放入 `store/screens/` 后重跑 `tools/make_store_assets.py` 替换详情图；不影响本次必填项完整性。

---

## 5. 风险项与注意事项（按优先级）

1. **Commit ID 时效（阻断性）**：平台云端拉取该 commit 构建并统一签名，SHA 必须是 GitHub 上真实存在的完整 40 位值；当前 SHA 已在 `origin/main`。提交日若有新提交，必须推送后填新 SHA，否则云端构建的不是最新代码。
2. **联系邮箱缺失影响通知**：字段无红星但平台明确该邮箱接收作品反馈与重要通知；请用户务必填写。
3. **特性标签口径（真实性）**：见 §4-5。本包文案把「视线注视高亮 + 裸手捏合」写成与手柄、键盘等价的可用路径——这在技术上成立（PICO Spatial 标准输入管线把凝视目标与捏合映射为标准点击，应用所有控件均为标准 Compose 控件且有 `spatialHoverEffect`/`Role.Button`/`contentDescription`/≥60dp 热区），但真机手感与命中率未做专项验收；标签只勾「手柄」是与仓库清单一致的保守选择。
4. **包名首次提交后不可改**：`io.github.boulea7.wordspace` 已是正式非模板包名，与 `app/build.gradle.kts`、R1001 三层 1024² 立体图标资源（`icon_3d_list`/`icon_sdf_list`）、文档一致；首次提交前请用户最终确认。平台统一签名，仓库不得放入 keystore/签名密码；本仓 release 不挂签名配置（产物为 `app-release-unsigned.apk`），符合云打包要求；自检器禁用项扫描未发现 mavenLocal/密钥/keystore/Node 构建步骤。
5. **协议与赛事报名只能本人完成**：Vibe Lab 协议勾选、Space Program 报名/作品确认、可能的实名/开发者认证前置均需用户本人；代理已按只读边界执行。
6. **素材 provenance 与真机差距**：9 张上传图全部来自仓库同一套生产 Compose 代码经 Roborazzi/Robolectric 在 JVM 渲染的真实界面再合成（不是概念图、不是贴图假 UI；detail-7 自带「非 mock」胶囊），但不含 Spatial 宿主（窗口容器、原生 TabBar、Augment、backdrop 模糊、触觉音频 locals），玻璃材质/胶囊位置/字重以真机为准。上传集相对仓库跟踪 JPG 的唯一差异是测试宿主背景由真实房间照片换为程序生成品牌底（§3 provenance），已在审核备注 §2.4 主动说明；仓库 `store/README.md` 给出真机截图替换流程。
7. **字数余量**：作品简介 954/1000、审核备注 824/1000、版本说明 773/1000、一句话 68/80，均为 Python code point 实测；粘贴富文本后若 Markdown 列表被转换，编辑器计数通常只算文本（会更少）；若手工增删文案，提交前需重新计数。
8. **内容标签数量与字典陷阱**：页面实测最多 5 个、单个 ≤10 字符（官方发布指南写最多 10，以页面为准）；本包 5 个标签两边都合规。下拉中混入 4 个未翻译 i18n key（`vibelab_server_vibe_app_tag_*`），不要选；若自定义标签入口异常，退路为只选字典项「教育学习」（至少 1 项即可提交）。
9. **AI 模型自定义长度**：`Claude Haiku/Opus` 17 字符 ≤20；若控件要求从虚拟列表搜索选择，用搜索框输入 `Claude` 并选与实际生产分工相符的条目；AI IDE 固定选预设 `Claude Code`。真实性由创作者负责，仓库 `vibelab.yaml` 注释与提交历史可备查。
10. **云构建前置条件已满足且本包复跑检查全绿**：单 Application module、仓库根即 Gradle 根、Gradle wrapper 8.13、AGP 8.13.2、compileSdk/targetSdk 35、minSdk 35、JDK 17 兼容（本机 JDK 21 验证）、依赖仅公开 Maven（PICO Spatial SDK 来自 `artifact.bytedance.com/repository/Volcengine`）、无 `mavenLocal`/私有源、构建不调用 Node、未提交 `local.properties`/密钥、`./gradlew assembleRelease` 产出唯一 unsigned release APK（自检器实测 24.65 MiB、16KB 页对齐 PASS）。Android Spatial 类型先过云端打包校验再人工审核；若失败可在作品列表「拒绝原因」看日志，修复后产生新 commit、更新 SHA 重新提交。
11. **时间窗**：Vibe Lab 提交本身无公开截止日，但 PICO Space Program 报名与作品提交均于 **2026-12-19 09:00（北京时间）** 截止；Vibe Lab 还有云端打包 + 人工审核周期，建议 2026-12-15 前完成首次提交，预留拒绝重提时间。
12. **站点自身笔误**：新建表单底部两个协议链接的 href 与文字互换（用户协议链到隐私政策文档、反之），属平台问题，按文字勾选即可。
13. **第三方内容与 IP 边界**：词库为 ECDICT（MIT，Copyright (c) 2025 Linwei）派生的常见英语词汇，MIT 许可证全文在 `third_party/ECDICT/LICENSE` 并随应用法律面板分发；字体 Noto Sans SC 为 SIL OFL 1.1；应用代码 Apache-2.0。全部文案与素材不使用任何第三方商业 IP 名称/形象（无赛博朋克、三体/智子/面壁者、魔法学院、Night City/2077、Kiroshi、ctOS、Hogwarts 等元素）；海报/详情中的 `state`、`against` 等均为词卡普通词条。
14. **并发工作区提示（内部）**：本 workflow 同批多个应用代理并行，`/Users/ln/Developer/Personal/_assets/vibelab/<app>/` 与 `docs/submission/vibelab/<app>.md` 按应用分目录/分文件；wordspace 编号上传集（`01-`…`09-`）均为本包生成并已校验，未覆盖其他应用文件。`/tmp/vibelab-wordspace/` 是本应用专属临时工作目录（含上一轮资产准备脚本与日志）。

---

## 6. 与 PICO Space Program 官网作品确认的联动（Vibe Lab 提交后）

官网 <https://spaceprogram-cn.picoxr.com/> 的「提交参赛作品」表（`POST /api/submit`；2026-12-05 实测 `GET /api/submit` 返回 `open:true`，截止 `2026-12-19T01:00:00Z` = 北京 09:00）只有 4 个业务字段：

| 官网字段 | 填写 | 说明 |
| --- | --- | --- |
| 手机号 | 用户报名时填的 11 位手机号（本人提供） | 输入后实时 `/api/submit/check` 匹配报名记录；匹配不到会跳报名表，补报名后自动提交作品 |
| 关联报名团队 | 同一手机号对应多个报名记录时才出现 | 用户本人选择 |
| 作品名称 | `空间单词卡` | 必须与 Vibe Lab 作品名逐字一致（不要加 WordSpace 后缀） |
| 对应 GitHub 链接 | `https://github.com/Boulea7/wordspace-xr` | 必须与 Vibe Lab 仓库地址一致；≤500 字符；截止前可反复覆盖更新，最后一次有效提交进入评审 |
| 是否均已提交 Vibe Lab | Vibe Lab 提交并进入审核后选「是」 | 选「否」不阻止提交但会提示先上传 Vibe Lab |

关联识别靠「同一 GitHub 仓库链接 + 作品名」以及 Vibe Lab 作品简介首行 `【PICO Space Program 参赛作品】`（本包 §2.3 已包含，自检器「参赛简介首行前缀」PASS）。官网报名表的组长姓名/团队人数/团队名称/电话/微信/邮箱/创意简介（上层稿 §1 有 97 字版本）/赛道（选 `android` = Spatial 空间应用创作 - Android Kotlin Compose）等仍按上层 `../wordspace-xr.md` 第一节由用户本人填写。

---

## 7. 建议的填表操作顺序（供执行代理/用户照做）

1. 用用户已登录 PICO SSO 的浏览器（2026-12-05 只读调查使用默认 Ego Lite 实例，TaskSpace id=2，已登录 `developer-cn.picoxr.com`；按全局规则匿名 QA 用 `ego-qa --worker <任务名>` 输出的服务名连接）打开 `https://developer-cn.picoxr.com/vibelab/myapp/create`。
2. 「GitHub 仓库地址」填 `https://github.com/Boulea7/wordspace-xr` → 等「仓库可见性」出现 → 选「公开」；「GitHub Commit ID」填 §0 当前 SHA（提交日先刷新）。
3. 技术栈选 **Android Spatial**；内容类型选 **应用**；特性标签勾 **手柄**（是否加勾视线/手势见 §4-5，由用户决定）。
4. 版本名称填 `1.0`；版本说明粘 §2.2。
5. AI IDE 选 **Claude Code**；主要 AI 模型选自定义并输入 `Claude Haiku/Opus`（或搜索 Claude 选相符条目）；队友留空。
6. 素材区：作品名称填 `空间单词卡`；一句话简介粘 §2.1；作品简介粘 §2.3（富文本列表按需转换）；内容标签加 5 个（教育学习从字典点选；背单词、四六级、间隔重复、离线开源自定义）。
7. 上传素材（文件选择器直接进 `/Users/ln/Developer/Personal/_assets/vibelab/wordspace-xr/`）：图标选 `01-icon-1024x1024.png`（若控件只接受 jpg 则改选 `icon-1024.jpg`，两者同图）；横版海报选 `02-poster-2560x1440.jpg`；详情截图按 `03`→`09` 编号顺序多选 7 张；视频不传。
8. 其他信息：联系邮箱交用户填写；审核备注粘 §2.4。
9. 逐项核对字数与图片预览（图标/海报/截图尺寸与数量）后，**由用户本人**勾选两个协议复选框并点「提交审核」（或先「保存草稿」复核；本轮只读调查未产生任何草稿）。提交后记录作品列表状态；若云端打包失败，按拒绝日志回仓库修复 → 新 commit → 推送 → 更新 Commit ID → 「重新提交」。
10. Vibe Lab 提交后，到 Space Program 官网完成 §6 的作品确认（需用户报名手机号）；2026-12-19 09:00 截止前可反复更新。

---

## 8. 证据与复现命令

- 表单地图与截图：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`、同目录 `01-myapp-list.png` … `17-spaceprogram-faq.png`、表单源码留底 `_sp_submit_form_src.txt`、`_vl_js/`（含 i18n 校验文案）。
- 仓库清单（字段权威源）：`/Users/ln/Developer/Personal/wordspace-xr/vibelab.yaml`；产品事实：`README.md`（功能/构建测试/隐私/许可/真机验收状态/中英说明）、`docs/SPEC.md`（§7 输入等价映射、§15 无障碍、§16.3 soak、§17 验收）、`docs/ROADSHOW.md`（3 分钟分镜与演示手册）、`docs/SOAK_CHECKLIST.md`、`PRIVACY.md`、`store/README.md`（素材管线与帧映射）、`app/build.gradle.kts`、`gradle/libs.versions.toml`、`app/src/main/AndroidManifest.xml`、`.github/workflows/ci.yml`。
- 既有完整申报稿：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/wordspace-xr.md`（2026-12-04；其中测试数 137、旧 SHA `d1796a22…` 与工作区未提交状态为当时口径，本包以当前 HEAD `fefa6892…`、README 当前 175 测试与本次自检为准）。
- 本包素材/字数脚本与日志（`/tmp` 临时目录）：`/tmp/vibelab-wordspace/build_final_set.py`（生成 `01`–`09` 编号上传集并输出全部字数）、`make_clean_room.py`（程序品牌底图）、`count_copy.py`（上一轮文案计数）、`final_audit.py`（规格审计）、`compose2.log`（干净底重合成逐文件校验）、`gradle-record-tz2.log`（真实帧重录）、`ws-clean/`（替换背景后的仓库临时副本）。
- 2026-12-05 复跑的只读核验：
  - `git -C /Users/ln/Developer/Personal/wordspace-xr rev-parse HEAD` → `fefa6892365ef7429782c5310be4a47334253afe`；`git ls-remote origin refs/heads/main` 同值；`git status -sb` → `## main...origin/main`；`git status --short` 无输出（跟踪文件干净）。
  - `gh repo view Boulea7/wordspace-xr --json visibility,defaultBranchRef` → `PUBLIC` / `main`。
  - `/tmp/lamp-assets-venv/bin/python -I /Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_check.py /Users/ln/Developer/Personal/wordspace-xr` → `汇总: PASS 27 · WARN 1 · FAIL 0`，`结论: PASS`（唯一 WARN：本机 `local.properties` 未跟踪且 gitignore）。
  - 编号上传集 9 文件经 Pillow 实测：图标 PNG 1024×1024 / 305,870 B；海报与 7 张详情 JPEG 均 2560×1440 / 248,724–335,788 B；全部远低于 4 MB / 5 MB 上限；11 张候选图均经 Read 目视确认。
