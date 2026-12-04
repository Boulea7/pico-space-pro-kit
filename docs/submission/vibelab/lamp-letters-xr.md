# 灯下回信 Letters Under the Lamp — Vibe Lab 新建作品提交包（网页表单逐字段稿）

> 生成日期：2026-12-05。用途：在 <https://developer-cn.picoxr.com/vibelab/myapp/create> 「发布新作品」单页长表单逐字段粘贴/上传，并与 PICO Space Program 2026 官网作品确认联动。
> 表单事实（字段、限制、选项、校验文案、上传控件）来自当日只读实测地图 `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05，未点击任何提交/保存/上传，未输入内容），并与前端 i18n 包 `/tmp/claude-takeover/vibelab/_vl_js/starling_zh.json` 的校验文案逐条核对。
> 产品事实全部来自应用仓库 `/Users/ln/Developer/Personal/lamp-letters-xr`（GitHub <https://github.com/Boulea7/lamp-letters-xr>，`gh repo view` 实测 `visibility: PUBLIC`、默认分支 `main`）。
> 上层完整申报稿 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/lamp-letters-xr.md`（2026-12-04，覆盖 Space Program 报名 + 金陀螺奖）仍然有效；本文件只做 Vibe Lab 网页表单的可执行提交包，口径与其一致并按 2026-12-05 最新仓库状态刷新 SHA、测试数与素材。
> 本包不含任何个人信息；**联系邮箱、两处协议勾选、最终「提交审核」动作必须由用户本人完成**。本包只在 pico-space-pro-kit-claude 文档仓新建本文件，未改动 lamp-letters-xr 应用仓库任何跟踪文件（`git status` 干净；运行测试产生的 `tools/__pycache__` 已被 `.gitignore` 忽略）。

---

## 0. 提交锁定信息（先核对再填表）

| 项 | 值 | 核对证据（2026-12-05 本机实测） |
| --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/lamp-letters-xr` | `git remote get-url origin` = `https://github.com/Boulea7/lamp-letters-xr.git`；`vibelab.yaml` `build.repo_url`；`gh repo view Boulea7/lamp-letters-xr` → `PUBLIC` / `main` |
| 仓库可见性 | **公开**（表单选「公开」，无需 Deploy Key） | `vibelab.yaml` `build.repo_visibility: public`；`git ls-remote` 可匿名读取 |
| Commit ID（当前值） | `79bd0426f2c7e677de61cb4eec14e32b468d9fa4` | `git rev-parse HEAD`（40 位十六进制）；`git ls-remote origin refs/heads/main` 同为 `79bd0426…d9fa4`；`git branch -r --contains HEAD` 含 `origin/main`；`git status -sb` 为 `## main...origin/main`（无 ahead/behind）；HEAD 提交时间 2026-12-04 15:14:35 +0800（「chore: remove machine-specific paths from the soak checklist and a test fixture」） |
| **提交当天必须刷新** | 提交前在 `/Users/ln/Developer/Personal/lamp-letters-xr` 执行 `git rev-parse HEAD`；若期间有新提交，先由本人授权 `git push origin main`，再用最新 40 位 SHA 替换本表与表单值 | CONSOLE_MAP §1.4：审核与云端构建都锁定该 commit；仓库地址发布后不可改；每次更新需新 commit 且版本名称变化 |
| 包名 applicationId | `io.github.boulea7.lampletters` | `app/build.gradle.kts` 第 8/12 行 `namespace`/`applicationId`；检查器输出「非模板默认值」；**首次提交后不可改**（改了即另一个应用） |
| 版本名称（展示用） | `0.1.0` | `app/build.gradle.kts` `versionName = "0.1.0"`、`versionCode = 1`；`vibelab.yaml` `version.name: "0.1.0"`；versionCode 由平台覆写，表单不填 |
| 技术栈 | Android Spatial（单选预设项） | `vibelab.yaml` `build.tech_stack: android_spatial`；Kotlin + PICO Spatial SDK BOM 6.3.4 Spatial Compose；Gradle 8.13 / AGP 8.13.x；compileSdk/targetSdk 35、minSdk 32；仅 `arm64-v8a`；单 Application module |
| 内容类型 | 应用（单选） | `vibelab.yaml` `app.category: application`（无游戏循环/计分） |
| 本地自检（本包撰写时复跑） | `python -I tools/vibelab_check.py .` → **PASS 23 · WARN 0 · FAIL 0**；`python -I -m unittest discover -s tools` → **Ran 61 tests … OK** | 2026-12-05 用 `/tmp/lamp-assets-venv/bin/python`（Pillow 13.0.0）运行；检查器另实测已有 release APK 39.29 MiB（<100 MiB）、`zipalign -c -P 16` 通过、1 个 `.so` ELF `PT_LOAD p_align ≥ 0x4000`；README 记载 JVM/Robolectric 测试 166 个全绿（本次未重跑 Gradle，以仓库 README/vibelab.yaml 为准） |

---

## 1. 逐字段填写表（按表单右侧锚点顺序）

字数均用 `/tmp/lamp-assets-venv/bin/python -I` 按 Unicode code point 实测（全部字符在 BMP，与浏览器 `String.length` 一致），日期 2026-12-05。

### 1.1 目标发布地区

| 字段 | 填写 | 规格 | 来源 |
| --- | --- | --- | --- |
| 目标发布地区 | 中国大陆地区（页面固定，不可选） | — | CONSOLE_MAP §1.3 |

### 1.2 作品基本信息

| 字段 | 填写内容 | 字数/规格校验 | 来源文件 |
| --- | --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/lamp-letters-xr` | URL 合法；作品发布后仓库地址不能改 | `vibelab.yaml` `build.repo_url`；`git remote` |
| 仓库可见性 | **公开**（输入合法 GitHub 地址后该控件出现） | 公开仓无需 Deploy Key | `gh repo view` PUBLIC；CONSOLE_MAP §1.3/§1.4 |
| GitHub Commit ID | `79bd0426f2c7e677de61cb4eec14e32b468d9fa4`（**提交日按 §0 刷新**） | 40 位十六进制 ✓（页面校验「请输入 40 位十六进制 Commit ID」） | `git rev-parse HEAD`；`git ls-remote` |
| 技术栈 | **Android Spatial**（单选预设第一项，不要选「其他」） | 页面预设；「其他」自定义 ≤20 字符 | `vibelab.yaml` `build.tech_stack`；CONSOLE_MAP 截图 `03-dropdown-techstack.png` |
| 内容类型 | **应用**（单选） | 页面预设：应用 / 游戏 | `vibelab.yaml` `app.category`；截图 `04-dropdown-contenttype.png` |
| 特性标签 | **只勾「手柄」**（至少 1 项，满足必填） | 9 选多：体感追踪/手势追踪/视线追踪/表情模拟/Avatar/混合现实/混合现实捕捉/手柄/不支持上述任何特性 | `vibelab.yaml` `build.features: [controller_support]` 及注释；口径见 §5-R3 |
| 版本名称 | `0.1.0` | 5/50 字符 ✓（页面示例 V1.0.0，本仓 versionName 即 `0.1.0`） | `app/build.gradle.kts`；`vibelab.yaml` |
| 版本说明 | 见 §2.2 可粘贴稿 | **616/1000** ✓（i18n `releaseNotesHint`：不超过 1000 字符） | 改写自 `vibelab.yaml` `version.notes`（原清单稿 799 字符） |
| AI IDE | **Claude Code**（单选预设项，精确匹配，不要选「其他」） | 预设项；页面顺序含 Claude Code / Codex CLI / Cursor / Trae CLI / GitHub Copilot / OpenCode V2 / CodeBuddy Code / Qoder CLI / Antigravity CLI / Grok CLI / 其他 | `vibelab.yaml` `build.ai_tool: "Claude Code"`；本仓全部生产记录（README、vibelab.yaml、既有申报稿）均为 Claude Code 多代理工作流；仓库内出现的 Codex/Antigravity 字样仅为下拉选项文档 |
| 主要 AI 模型 | 自定义输入 **`Claude Haiku/Opus`**（**17/20** 字符 ✓）；若控件强制走搜索列表，则搜 `Claude` 选提交时列表中与实际分工相符的条目 | 可搜索下拉（接口 `/api/v1/vibe-app/ai-models`，数百项）+ 自定义 ≤20 字符（i18n `primaryAiModelHint`） | `vibelab.yaml` `build.ai_model` 注释如实记录：Claude Haiku 承担大规模扇出与常规修改，Claude Opus 用于关键步骤与审查；清单长值 `Claude（Haiku 与 Opus 混合）` 为 23 字符，超网页自定义 20，故网页用压缩写法；备选 `Claude（Haiku/Opus）`（18 字符） |
| 队友 | **留空**（选填）。若用户本人有真实队友且希望展示，可由本人填最多 3 个纯文本姓名、不重名、每个 ≤20 字符 | 选填；页面实测每个 ≤20（旧文档写 ≤10，以页面为准） | `vibelab.yaml` `teammates: []`；仓库版权人为个人 Boulea7，AI 代理不是人类队友 |

### 1.3 素材物料

| 字段 | 填写/上传 | 规格校验 | 来源 |
| --- | --- | --- | --- |
| 作品名称 | `灯下回信` | 4/50 字符 ✓；必须与 Space Program 官网作品确认、既有申报稿完全同名（英文名 Letters Under the Lamp 仅出现在简介/海报） | `vibelab.yaml` `app.name`；README 标题 |
| 一句话简介 | 见 §2.1 | **28/80** ✓ | `vibelab.yaml` `app.slogan` |
| 作品简介 | 见 §2.3 | **682/1000** ✓；首行必须逐字为 `【PICO Space Program 参赛作品】`（Space Program 靠此前缀 + 同仓库链接关联 Vibe Lab 作品，勿删） | 改写自 `vibelab.yaml` `app.description`；CONSOLE_MAP §2.3/§4 |
| 内容标签 | 按顺序添加 5 个：**实用工具**、**教育学习**（从下拉字典点选中文项）；**阅读写作**、**情感陪伴**、**无障碍**（自定义输入） | 5 个 × 4/4/4/3/4 字符，均 ≤10 ✓；页面上限 5 个（i18n `contentTagsLimit`） | 字典 11 项见 CONSOLE_MAP §1.3；标签策略见 §5-R7 |
| 作品图标 | 上传 `/Users/ln/Developer/Personal/_assets/vibelab/lamp-letters-xr/01-icon-1024x1024.jpg` | 1024×1024 JPEG，53,238 B（52.0 KiB）≤4 MB ✓；页面 accept jpg/jpeg/png，i18n 要求 1:1 1024×1024、≤4MB | 仓库 `store/icon-1024.jpg` 字节一致副本（md5 `a832a33d…9e49`）；由 `tools/make_icon.py` 从原创品牌源图生成 |
| 宣传海报（横版，必填） | 上传 `/Users/ln/Developer/Personal/_assets/vibelab/lamp-letters-xr/02-poster-2560x1440.jpg` | 2560×1440 JPEG（16:9），385,878 B（376.8 KiB）≤5 MB ✓ | 仓库 `store/poster-2560x1440.jpg` 字节一致副本（md5 `5d2ea714…ee578`）；`tools/make_poster.py` 合成 |
| 详情页截图（必填，1–7 张） | 按文件名编号顺序上传 **6 张**：`03-detail-1-desk.jpg`、`04-detail-2-reader.jpg`、`05-detail-3-writing.jpg`、`06-detail-4-future-unlock.jpg`、`07-detail-5-seasons.jpg`、`08-detail-6-settings.jpg` | 均 2560×1440 JPEG，229–383 KB（0.22–0.37 MiB），单张 ≤5 MB ✓；数量 6 在 1–7 区间 | 03–06 为仓库官方 `store/detail-1..4.jpg` 字节副本；07/08 为本包从仓库 `store/screens/real-*.png` 真实 Compose 渲染帧新合成的合规补充图（脚本 `/tmp/lamp_vibelab_stage/build_assets.py`，可复跑） |
| 详情页视频 | **不上传**（选填；仓库无 mp4，`vibelab.yaml` `videos: []`） | 如补：mp4 ≤500 MB、1080p/1440p，每组配 2560×1440 封面 JPG/PNG ≤5 MB | 建议见 §5-R6 |

### 1.4 其他信息与提交须知

| 字段 | 填写 | 规格 | 来源 |
| --- | --- | --- | --- |
| 联系邮箱 | **留空，由用户本人填写**（页面无红星但提示「请务必填写有效邮箱，作品反馈与平台重要通知均通过该邮箱送达」；≤50 字符邮箱格式） | 用户本人信息，代理不得代填 | CONSOLE_MAP §1.3/§3；`vibelab.yaml` 中 `contact_email` 为注释占位 |
| 审核备注 | 见 §2.4 可粘贴稿 | **602/1000** ✓ | 本包据 README 操作表、SPEC、SOAK_CHECKLIST 撰写，含体验路径、无伴侣/网络/账号说明与「预览到期」诚实入口提示 |
| 提交须知复选框 | 提交前由**用户本人**勾选同意《创作者平台用户协议》《创作者平台隐私政策》 | 必勾 | CONSOLE_MAP §1.3；注意页面两个协议链接 href 与文字互换是站点笔误（§5-R12），按文字勾选即可 |

---

## 2. 可直接粘贴的文案（字数已通过 Python 脚本实测）

### 2.1 一句话简介（28/80 字符，原样粘贴）

```text
暖色台灯下的空间写信：注视信封一秒启封，写给未来的自己。
```

### 2.2 版本说明（616/1000 字符，粘贴到「版本说明」）

```text
v0.1.0 首个参赛版本，完整实现空间写信闭环：
1. 暖色台灯书桌主窗：程序化绘制台灯、光晕、木桌与窗外光影，亮度与 2200–4000K 色温可调，春/夏/秋/冬四季主题循环；信匣卡片可滑动、点页点或箭头逐页导航。
2. 启封交互：注视信封约 1 秒（进度环）或捏合/手柄扳机/「启封」按钮/键盘 Enter 等价打开；600ms 合并重复触发，已读信可再次打开。
3. 信纸阅读窗：Noto Serif SC 衬线排版，字号 18–34sp、行距 1.5–2.2 可调，滚动位置记忆，附三封公有领域书信出处卡，支持导出 TXT 与衬线 PNG。
4. 写信台：普通信/写给未来的自己分段切换，日期步进与一周/一月/三月/一年快捷档，草稿自动保存，封存二次确认；未来信到期前只显示倒计时，锁定面板提供诚实标注的「预览到期（仅本次模拟）」，到期阅读窗显示中英仪式横幅。
5. 首启中英引导卡（卡内可切语言），设置内可重放；设置含语言、减少透明度、降低动态、音效触觉、字号行距、灯与季节、清除数据（二次确认）。
6. 工程质量：全离线无 INTERNET 权限、原子 JSON 存储；166 个 JVM/Robolectric 测试与 61 个 Python 工具测试全绿，vibelab_check 无 FAIL，spatial-lint 0 error；图标海报详情图均由仓库脚本从真实 Compose 渲染合成，原创可复现。
```

### 2.3 作品简介（682/1000 字符；首行前缀是 Space Program 关联硬要求，勿删）

> 粘贴到富文本编辑器后，6 条 `- ` 要点若未自动转成列表，可用编辑器列表按钮逐条转换；文字内容不要增删。编辑器支持 H1–H3、加粗、无序/有序列表、代码块、链接。

```text
【PICO Space Program 参赛作品】
灯下回信（Letters Under the Lamp）是一款为 PICO Space Pro 打造的安静空间写信应用（Android Spatial 原生，Kotlin + PICO Spatial SDK 6.3.4）。你坐在暖色台灯照亮的书桌前：用视线注视信封约一秒，进度环走满即启封；也可以捏合手指、扣手柄扳机或点卡片上的「启封」按钮，四条路径等价。信纸在独立的竖幅第二窗口以 Noto Serif SC 衬线排版展开阅读；第三个窗口是写信台，可写普通信存档，也可写给未来的自己并约定启封日期——到期前保持封存，书桌上只显示倒计时。
- 三窗口协同：书桌主窗、竖幅信纸窗、写信台窗共享同一状态控制器，保存与已读实时同步，窗口可独立移动缩放
- 注视约 1 秒进度启封（移开视线进度消退），捏合/手柄扳机/显式按钮/键盘 Enter 等价触发，可点区域 ≥60dp
- 春夏秋冬四季窗外光影与点缀色，台灯亮度与 2200–4000K 色温渐变可调，暖纸与白色液态玻璃材质
- 内置三封中国已进入公有领域的名人书信短片段（傅雷《傅雷家书》、朱生豪《朱生豪情书》、林觉民《与妻书》），应用内附出处与著作权保护期依据
- 信纸字号 18–34sp、行距 1.5–2.2 可调并记忆滚动位置；导出 UTF-8 纯文本或衬线排版 PNG（系统 SAF，无需存储权限）
- 全离线、无账号、不申请 INTERNET 权限，数据仅存本机；默认简体中文、可即时切换 English；提供减少透明度、降低动态、音效与触觉开关
```

### 2.4 审核备注（602/1000 字符，写给审核员；粘贴到「审核备注」）

```text
审核员您好，这是一款全离线的 PICO Space Pro 空间写信应用，无需电脑伴侣、无需网络、无账号、无测试账号，云端构建安装后在头显应用库打开「灯下回信」即可完整体验。
推荐体验路径（约 5 分钟）：
1. 首启引导卡点「开始读信」，直接进入暖色台灯书桌主窗；
2. 用手柄射线指向中间信封卡片并扣扳机（或用视线注视约 1 秒等进度环走满，或捏合），信纸窗自动打开，可试 A−/A+ 字号、行距调节与「导出文本/导出图片」（经系统文件选择器保存）；
3. 回书桌点底部「写信」，切到「写给未来的自己」，选一个明天的日期，写正文后「封入信封」并确认；书桌上新信封只显示倒计时；
4. 点该信封「详情」，在锁定面板点「预览到期后的样子（仅本次模拟）」，可在本机内存中模拟到期并看到「时间锁已开启」仪式横幅；该模拟重启后恢复锁定，不修改数据；
5. 底部胶囊可切换 English、春夏秋冬季节、设置（减少透明度/降低动态/音效触觉等无障碍开关）。
说明：所有主路径均有手柄与键盘等价操作；注视与捏合走 PICO Spatial 标准输入管线。内置三封书信为中国公有领域作品片段，应用内有出处与版权依据。素材图由仓库脚本基于真实 Compose 界面渲染合成。若云端构建报错，可对照仓库 README 构建说明（JDK 17、Gradle 8.13、./gradlew assembleRelease）。
```

---

## 3. 素材清单（Pillow 实测尺寸/体积 + 逐张 Read 看图确认）

上传目录（本包生成的最终上传集，文件名编号即详情图展示顺序）：

`/Users/ln/Developer/Personal/_assets/vibelab/lamp-letters-xr/`

检查工具：`/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0），检查日期 2026-12-05。8 个文件全部满足表单规格；每张最终成图均已用 Read 目视核查：无第三方 IP 名称/文字（出现的傅雷、朱生豪、林觉民及《傅雷家书》等为内置公有领域书信的真实作者/篇名，应用内附版权依据，非第三方商业 IP）、无近黑大面积底色（深色仅为标题文字与小面积灯罩/按钮）、无半截文字、无真实房间或他人隐私画面（全部为 Compose 渲染/脚本合成的原创界面与插画）。

| 上传顺序 | 表单字段 | 上传文件（绝对路径前缀 `/Users/ln/Developer/Personal/_assets/vibelab/lamp-letters-xr/`） | 尺寸/格式 | 体积（字节 / MiB） | 规格上限 | 仓库源文件与看图结论 |
| --- | --- | --- | --- | --- | --- | --- |
| 图标 | 作品图标（单文件） | `01-icon-1024x1024.jpg` | 1024×1024 JPEG | 53,238 / 0.05 | 1:1 1024×1024，≤4 MB | `lamp-letters-xr/store/icon-1024.jpg` 字节副本；暖米底 + 陶土圆角卡内台灯与信封（火漆印「灯」字）原创标，边距充足，无黑底 |
| 海报 | 宣传海报（横版，必填） | `02-poster-2560x1440.jpg` | 2560×1440 JPEG | 385,878 / 0.37 | 16:9 2560×1440，≤5 MB | `store/poster-2560x1440.jpg` 字节副本；主标题「灯下回信 / Letters Under the Lamp」+ 简介 + 9 个特性胶囊 + 书桌真实界面合成 + 仓库 URL/MIT/PICO Space Pro 落款；文字完整 |
| 详情 1 | 详情页截图（multiple，第 1 张） | `03-detail-1-desk.jpg` | 2560×1440 JPEG | 321,871 / 0.31 | 1–7 张，每张 ≤5 MB，16:9 | `store/detail-1.jpg`；书桌主窗：台灯灯控（亮度 80%/2700K）、未来信倒计时卡、傅雷「赤子孤独」卡与「启封」、信匣页点/箭头、底部胶囊；标题「书桌主窗 · 暖色台灯与信匣」 |
| 详情 2 | 详情页截图（第 2 张） | `04-detail-2-reader.jpg` | 2560×1440 JPEG | 341,960 / 0.33 | 同上 | `store/detail-2.jpg`；信纸阅读窗（26sp/行距 2.0 商店档）：Noto Serif SC 正文、作者/收件人/年份、傅雷《傅雷家书》出处卡与「查看为什么属于公有领域」、A−/A+/行距、导出文本/图片工具条完整 |
| 详情 3 | 详情页截图（第 3 张） | `05-detail-3-writing.jpg` | 2560×1440 JPEG | 254,206 / 0.24 | 同上 | `store/detail-3.jpg`；写信台「写给未来的自己」分段、标题/收件人/正文、草稿提示、启封日期 2027-03-14 与前一天/后一天/一年后/一周后/一月后/三月后快捷档、「封入信封」；右侧 4 条要点 |
| 详情 4 | 详情页截图（第 4 张） | `06-detail-4-future-unlock.jpg` | 2560×1440 JPEG | 229,452 / 0.22 | 同上 | `store/detail-4.jpg`；未来信到期高潮：陶土色「时间锁已开启 · 来自过去的信」横幅（写于 2026-12-04 / 约定 2026-12-07 / 来自 3 天前的你）+ 仪式正文 + 排版/导出工具条 |
| 详情 5 | 详情页截图（第 5 张，建议加传） | `07-detail-5-seasons.jpg` | 2560×1440 JPEG | 382,697 / 0.36 | 同上 | **本包新合成**：2×2 四季网格，源 `store/screens/real-desk-default-zh.png`（冬）、`real-desk-spring-zh.png`（春）、`real-desk-summer-zh.png`（夏）、`real-desk-autumn-zh.png`（秋，均 2240×1360 真实 Compose 渲染），等比缩放 + 暖米渐变画布补边（无黑边）+ 圆角白边卡片/柔影 + 中英季节标签与同风格标题；已 Read 核验四格完整、季节色调差异明确 |
| 详情 6 | 详情页截图（第 6 张，建议加传） | `08-detail-6-settings.jpg` | 2560×1440 JPEG | 271,861 / 0.26 | 同上 | **本包新合成**：源 `store/screens/real-settings-zh.png`（960×1800 设置面板渲染，裁去下方空白捕获区至 800×1452），圆角卡片置于左侧；右侧 6 条无障碍/设置要点（中英切换、字号行距、减少透明度、降动态/音效触觉、≥60dp/焦点环/键盘、重放引导/清数据二次确认）；已 Read 核验无空白拖尾、文字无截断 |

素材生成与复核命令（可复现）：

```sh
# 暂存集（复制 6 张仓库合规成图 + 合成 07/08；幂等覆盖）
/tmp/lamp-assets-venv/bin/python -I /tmp/lamp_vibelab_stage/build_assets.py
# 尺寸/体积复核
/tmp/lamp-assets-venv/bin/python -I - <<'PY'
from PIL import Image
import glob, os
for p in sorted(glob.glob("/Users/ln/Developer/Personal/_assets/vibelab/lamp-letters-xr/*")):
    im = Image.open(p)
    print(os.path.basename(p), im.format, im.size, os.path.getsize(p))
PY
```

备选/未采用素材：

- `store/square-poster-1024.jpg`（1024×1024 JPEG，81,408 B）与 `store/source/icon-source-1024.png`（1024×1024 PNG，100,305 B，品牌源图）：Space Program 规则 PDF 提及 1:1 方海报，但 Vibe Lab 现行表单只有横版海报入口，**本表单不上传**；留作赛事/金陀螺/社媒材料。
- `store/screens/real-onboarding-zh.png` / `real-onboarding-en.png`：引导卡本身完整，但整帧背景是大面积深橄榄色模态遮罩（近黑大面积底），按本包看图口径**不直接上传**；引导内容已由版本说明/审核备注与海报覆盖。
- `store/screens/real-desk-en.png`：英文界面完整，但右上角灯罩与「Lamp & season」标题有轻微层叠遮挡，未选作独立详情；中英双语能力已由海报胶囊「中文 / English」与 08 要点覆盖。
- `store/screens/real-*.png` 其余帧（确认框、空书桌、锁定预览、阅读缺信、写信空正文、阅读未来信中英、最小窗两档等）原始尺寸为 2240×1360 / 1760×2360 / 960×1520 等，均非 2560×1440，不能直接上传；如需更多详情图可按 `build_assets.py` 同管线继续合成。
- 视频：仓库内无 mp4；如提交前补录真机 1–3 分钟实录（协议见 `docs/SOAK_CHECKLIST.md` B 节），按表单视频规格上传并配封面。

---

## 4. 待用户本人补的项（代理不得代填）

1. **联系邮箱（唯一硬性留白字段）**：在「其他信息」填用户本人常用有效邮箱（≤50 字符），用于接收审核结果与平台通知。
2. **两处协议勾选 + 最终提交**：《创作者平台用户协议》《创作者平台隐私政策》复选框必须本人勾选；「保存草稿 / 提交审核」按钮由本人或其明确授权的执行代理在核对本包后操作。本任务全程未点击任何提交类按钮。
3. **Space Program 报名状态与手机号**：`spaceprogram-cn.picoxr.com` 无登录态，是否已报名只能由用户用报名手机号查询；官网作品确认表需要该 11 位手机号（见 §6）。若尚未报名，需本人完成报名表（组长姓名、团队人数、团队/开发者名称、电话、微信、邮箱、意向赛道选「Spatial 空间应用创作 - Android Kotlin Compose」、同意条款）。截止 **2026-12-19 09:00（北京时间）**。
4. **队友（选填）**：如确有人类队友且愿意展示，由本人提供最多 3 个真实姓名（每个 ≤20 字符、不重名）；本包默认留空。
5. **特性标签增补决定**：本次建议只勾「手柄」。若用户已在 PICO Space Pro 完成眼动注视/裸手捏合真机验收并希望获得「视线追踪」「手势追踪」筛选曝光，可再加勾对应项；未完成专项验收前不建议虚报（见 §5-R3）。
6. **提交日 SHA 复核**：若提交前 lamp-letters-xr 有新 commit（或本包撰写后其他会话改动仓库），重新 `git rev-parse HEAD` 并更新表单 Commit ID；当前值 `79bd0426f2c7e677de61cb4eec14e32b468d9fa4` 已于 2026-12-05 核对与 `origin/main` 一致且已推送。
7. **真机素材/视频（可选增强）**：若时间允许，按 `docs/SOAK_CHECKLIST.md` B 节完成 30 分钟真机浸泡并录制 1–3 分钟视频、或用真机 2560×1440 截图经 `tools/make_poster.py --desk/--reader/--writing` 替换详情图；不影响本次必填项完整性。

---

## 5. 风险项与注意事项（按优先级）

1. **Commit ID 时效（阻断性）**：平台云端拉取该 commit 构建并统一签名，SHA 必须是 GitHub 上真实存在的完整 40 位值；当前 SHA 已在 `origin/main`。提交日若有新提交，必须推送后填新 SHA，否则云端构建的不是最新代码。
2. **联系邮箱缺失影响通知**：字段无红星但平台明确该邮箱接收作品反馈与重要通知；请用户务必填写。
3. **特性标签口径（真实性）**：仓库 Manifest 不声明 `EYE_TRACKING/HAND_TRACKING/SPATIAL_DATA` 权限，注视 dwell 与捏合走 PICO Spatial 标准输入管线（`spatialHoverEffect` + 标准 `clickable`），不直接读取眼动/关节数据；四条启封路径中手柄射线+扳机与键盘有完整实现和测试覆盖，眼动/捏合的真机手感与命中率尚待 Space Pro 专项验收（既有申报稿第 11 节已诚实声明）。`vibelab.yaml` 只申报 `controller_support`，本包表单建议与之一致只勾「手柄」，避免审核员按眼动/手势标签做专项体验时产生预期差。
4. **包名首次提交后不可改**：`io.github.boulea7.lampletters` 已是正式非模板包名，与 `app/build.gradle.kts`、R1001 三层图标资源、文档一致；首次提交前请用户最终确认。平台统一签名，仓库不得放入 keystore/签名密码；本仓 release 不挂签名配置，符合云打包要求。
5. **协议与赛事报名只能本人完成**：Vibe Lab 协议勾选、Space Program 报名/作品确认、可能的实名/开发者认证前置均需用户本人；代理已按只读边界执行。
6. **素材 provenance 与真机差距**：8 张上传图全部是仓库同一套生产 Compose 代码经 Roborazzi/Robolectric 在 JVM 渲染的真实界面再合成（不是概念图、不是贴图假 UI），但不含 Spatial 宿主（窗口容器、Augment/Subwindow、backdrop 模糊、触觉音频 locals），玻璃材质/胶囊位置/字重以真机为准；07/08 两张补充图为本包用 Pillow 按仓库品牌管线同口径新合成，源帧均为仓库内 `real-*.png`。审核备注已主动说明素材来源。仓库 `store/README.md` 给出真机截图替换流程。
7. **「预览到期」是评审演示入口，已在审核备注说明**：锁定面板的「预览到期后的样子（仅本次模拟）」只在进程内存模拟、不改正文与锁数据、重启恢复锁定；审核员若点击会在 30 秒内走完到期→启封，是刻意设计的诚实评审路径，不是数据 bug。审核备注 §2.4 第 4 步已写明。
8. **内容标签数量与字典陷阱**：页面实测最多 5 个、单个 ≤10 字符（官方发布指南写最多 10，以页面为准）；本包 5 个标签两边都合规。下拉中混入 4 个未翻译 i18n key（`vibelab_server_vibe_app_tag_*`），不要选；若自定义标签入口异常，退路为只选字典项「实用工具」（至少 1 项即可提交）。
9. **AI 模型自定义长度**：`Claude Haiku/Opus` 17 字符 ≤20；若控件要求从虚拟列表搜索选择，用搜索框输入 `Claude` 并选与实际生产分工相符的条目（列表数百项、需搜索加载）；AI IDE 固定选预设 `Claude Code`。真实性由创作者负责，仓库 `vibelab.yaml` 注释与提交历史可备查。
10. **云构建前置条件已满足且本包复跑检查全绿**：单 Application module、仓库根即 Gradle 根、Gradle wrapper 8.13、AGP 8.13.x、compileSdk/targetSdk 35、minSdk 32、JDK 17 兼容（本机 JDK 21 验证）、依赖仅公开 Maven（PICO Spatial SDK 来自 `artifact.bytedance.com/repository/Volcengine`）、无 `mavenLocal`/私有源、构建不调用 Node、无 `local.properties`/密钥、`./gradlew assembleRelease` 产出唯一 unsigned release APK（检查器实测 39.29 MiB、16KB 页对齐 PASS）。Android Spatial 类型先过云端打包校验再人工审核；若失败可在作品列表「拒绝原因」看日志，修复后产生新 commit、更新 SHA 重新提交。
11. **时间窗**：Vibe Lab 提交本身无公开截止日，但 PICO Space Program 报名与作品提交均于 **2026-12-19 09:00（北京时间）** 截止；Vibe Lab 还有云端打包 + 人工审核周期，建议 2026-12-15 前完成首次提交，预留拒绝重提时间。
12. **站点自身笔误**：新建表单底部两个协议链接的 href 与文字互换（用户协议链到隐私政策文档、反之），属平台问题，按文字勾选即可。
13. **内置书信与第三方内容边界**：三封种子书信为中国已进入公有领域的名人书信短片段（每封 150–500 字、不整书搬运），逐字文本、锁定版本与著作权保护期法条依据见 `docs/LETTER_SOURCES.md` 与应用内出处卡；物料与文案不使用任何第三方商业 IP 名称/形象（无赛博朋克、魔法学院、科幻小说等 IP 元素）；字体 Noto Serif SC / Noto Sans SC 为 OFL、启封铃声为 CC0、图标插画为脚本原创，授权清单见 `ASSET_CREDITS.md`。
14. **并发工作区提示（内部）**：本 workflow 同批多个应用代理并行，`/Users/ln/Developer/Personal/_assets/vibelab/<app>/` 与 `docs/submission/vibelab/<app>.md` 按应用分目录/分文件，互不覆盖；lamp 暂存目录内 8 个文件均为本包生成并已校验。

---

## 6. 与 PICO Space Program 官网作品确认的联动（Vibe Lab 提交后）

官网 <https://spaceprogram-cn.picoxr.com/> 的「提交参赛作品」表（`POST /api/submit`；2026-12-05 实测 `GET /api/submit` 返回 `open:true`，截止 `2026-12-19T01:00:00Z` = 北京 09:00）只有 4 个业务字段：

| 官网字段 | 填写 | 说明 |
| --- | --- | --- |
| 手机号 | 用户报名时填的 11 位手机号（本人提供） | 输入后实时 `/api/submit/check` 匹配报名记录；匹配不到会跳报名表，补报名后自动提交作品 |
| 关联报名团队 | 同一手机号对应多个报名记录时才出现 | 用户本人选择 |
| 作品名称 | `灯下回信` | 必须与 Vibe Lab 作品名逐字一致 |
| 对应 GitHub 链接 | `https://github.com/Boulea7/lamp-letters-xr` | 必须与 Vibe Lab 仓库地址一致；≤500 字符；截止前可反复覆盖更新，最后一次有效提交进入评审 |
| 是否均已提交 Vibe Lab | Vibe Lab 提交并进入审核后选「是」 | 选「否」不阻止提交但会提示先上传 Vibe Lab |

关联识别靠「同一 GitHub 仓库链接 + 作品名」以及 Vibe Lab 作品简介首行 `【PICO Space Program 参赛作品】`（本包 §2.3 已包含且检查器有前缀 PASS）。官网报名表的组长姓名/团队人数/团队名称/电话/微信/邮箱/创意简介/赛道（选 `android` = Spatial 空间应用创作 - Android Kotlin Compose）等仍按上层 `../lamp-letters-xr.md` 第一节由用户本人填写。

---

## 7. 建议的填表操作顺序（供执行代理/用户照做）

1. 用用户已登录 PICO SSO 的浏览器（2026-12-05 实测默认 Ego Lite 实例已登录 `developer-cn.picoxr.com`，TaskSpace id=2；按全局规则匿名 QA 用 `ego-qa --worker` 输出的服务名连接）打开 `https://developer-cn.picoxr.com/vibelab/myapp/create`。
2. 「GitHub 仓库地址」填 `https://github.com/Boulea7/lamp-letters-xr` → 等「仓库可见性」出现 → 选「公开」；「GitHub Commit ID」填 §0 当前 SHA（提交日先刷新）。
3. 技术栈选 **Android Spatial**；内容类型选 **应用**；特性标签勾 **手柄**。
4. 版本名称填 `0.1.0`；版本说明粘 §2.2。
5. AI IDE 选 **Claude Code**；主要 AI 模型选自定义并输入 `Claude Haiku/Opus`（或搜索 Claude 选相符条目）；队友留空。
6. 素材区：作品名称填 `灯下回信`；一句话简介粘 §2.1；作品简介粘 §2.3（富文本列表按需转换）；内容标签加 5 个（实用工具、教育学习、阅读写作、情感陪伴、无障碍）。
7. 上传素材（文件选择器直接进 `/Users/ln/Developer/Personal/_assets/vibelab/lamp-letters-xr/`）：图标选 `01-icon-1024x1024.jpg`；横版海报选 `02-poster-2560x1440.jpg`；详情截图按 `03`→`08` 编号顺序多选 6 张；视频不传。
8. 其他信息：联系邮箱交用户填写；审核备注粘 §2.4。
9. 逐项核对字数与图片预览（图标/海报/截图尺寸与数量）后，**由用户本人**勾选两个协议复选框并点「提交审核」（或先「保存草稿」复核；注意本轮只读调查未产生任何草稿）。提交后记录作品列表状态；若云端打包失败，按拒绝日志回仓库修复 → 新 commit → 推送 → 更新 Commit ID → 「重新提交」。
10. Vibe Lab 提交后，到 Space Program 官网完成 §6 的作品确认（需用户报名手机号）。

---

## 8. 证据与复现命令

- 表单地图与截图：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`、同目录 `01-myapp-list.png` … `17-spaceprogram-faq.png`、表单源码留底 `_sp_submit_form_src.txt`、`_vl_js/`（含 `starling_zh.json` 校验文案）。
- 仓库清单（字段权威源）：`/Users/ln/Developer/Personal/lamp-letters-xr/vibelab.yaml`；规则全集 `docs/VIBELAB_RULES.md`、机器规则 `tools/vibelab_rules.json`、发布技能 `skills/vibelab-publish/SKILL.md`。
- 产品事实：`README.md`（首段/操作表/构建测试/许可）、`docs/SPEC.md`、`docs/LETTER_SOURCES.md`、`docs/SOAK_CHECKLIST.md`、`PRIVACY.md`、`ASSET_CREDITS.md`、`store/README.md`、`app/build.gradle.kts`。
- 既有完整申报稿：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/lamp-letters-xr.md`（2026-12-04；其中测试数 122 等为当时旧值，本包以 README 当前 166/61 与本次复跑为准；其第 9 节记录的旧 SHA `bc99746…` 已被当前 `79bd0426…` 取代且已推送）。
- 本包素材暂存与补充图生成脚本：`/tmp/lamp_vibelab_stage/build_assets.py`（Pillow 13.0.0，字体用仓库 `tools/fonts/NotoSansSC-VF.ttf`，色板对齐 `tools/make_poster.py`）；字数统计为本包撰写时用 `/tmp/lamp-assets-venv/bin/python -I` heredoc 实测，结果记录在 §1/§2 标题。
- 仓库自检（2026-12-05 复跑，只读）：
  - `cd /Users/ln/Developer/Personal/lamp-letters-xr && /tmp/lamp-assets-venv/bin/python -I tools/vibelab_check.py .` → `汇总: PASS 23 · WARN 0 · FAIL 0`，`结论: PASS`。
  - `cd /Users/ln/Developer/Personal/lamp-letters-xr && /tmp/lamp-assets-venv/bin/python -I -m unittest discover -s tools` → `Ran 61 tests in 1.637s — OK`（输出中「仓库路径不存在…does-not-exist」是负向规则测试的预期日志）。
  - `git rev-parse HEAD` = `79bd0426f2c7e677de61cb4eec14e32b468d9fa4`；`git ls-remote origin refs/heads/main` 同值；`gh repo view Boulea7/lamp-letters-xr` → PUBLIC。
