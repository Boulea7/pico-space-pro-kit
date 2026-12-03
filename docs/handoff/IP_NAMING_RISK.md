# IP 命名风险交接：第三方 IP 名称清理与用户决策

- 日期：2026-12-04
- 文档性质：handoff（交接给用户决策、Codex 执行）。本次只写这一个文件，不改动任何应用仓代码，不提交、不推送。
- 适用范围：公开仓 `gazedrop-xr`、`netsight-mr`、`pico-space-pro-kit`、`holovoice-xr`（均为 GitHub `Boulea7/*`），以及两个提交目标：PICO Space Program 赛事（截止 2026-12-19）与 Vibe Lab 商店。
- 数据来源：2026-12-04 只读 inventory（`git grep` 跟踪文件口径；分组计数按类别分别统计、组间有重叠；四仓总量分别为 161 / 142 / 23 / 2 命中行）；研究笔记 `../research/claude-sweep/cyberpunk-memes.md`（下称"调研笔记"，60 余个来源已核验）；逐文件改名映射见 `../IP_RENAME_MAP.md`（下称"改名映射"）。
- 边界：这些应用仓由 Codex 在各自 PR 分支上活跃编辑，本文是交接说明，不是补丁；行号是 2026-12-04 快照，执行时以符号名和字符串为锚。本文不构成法律意见。

## 1. 结论（5 行）

1. 风险等级高（P0）：四仓共 328 个盘点命中行，GazeDrop（161）与 NetSight（142）把 CDPR 的 Kiroshi/歧路司、Ubisoft 的 ctOS/Watch Dogs、《三体》的 Sophon/智子/面壁者直接用作产品副标题、功能名、界面文案、商店横幅像素和公开 Release 标题；kit（23）与 HoloVoice（2）主要是文档和一行 README 引用。
2. 规则依据明确且不利：CDPR 粉丝准则基线禁止商业使用、明文禁止制作基于其游戏的 App（独立产品须事先邮件获批）；中国法下公开开源/商店应用难主张合理使用，金庸诉江南案二审认定著作权侵权加不正当竞争、赔 188 万元，2025 年和解；奶龙第 9 类商标已注册且权利方在积极维权。
3. 最先改的三处：GazeDrop 公开 Release v0.1.0 标题正文加 5 张含 IP 字样的横幅/海报/截图；NetSight 参赛 KIT、README 英雄文案、两张商店横幅与中文资源里的 Kiroshi/岐路司/ctOS；两仓应用内中英文字符串与 `android/vibelab.yaml` 的 `GazeDropSophonStage` stage id。
4. 阻塞判定：阻塞 2026-12-19 参赛提交和 Vibe Lab 上架——提交包、商店素材、公开 Release 必须先去品牌词；代码标识符重命名不阻塞"提交动作"本身，但 APK 内 strings、MCP 工具描述和截图属于用户可见面，应在同一批完成。
5. 建议：全部改为第 4 节原创名（细则与逐行锚点已在改名映射），旧名版本走 `noncommercial/ip-learning` 归档分支加声明、旧 Release 加取代说明；请用户 2026-12-12 前确认命名并授权 GitHub 写操作，给 Codex 留约一周执行、重建素材和验收。

## 2. 依据：调研笔记的关键结论与保留/必改边界

### 2.1 为什么名称不能用、风格可以用

- 不受保护的是类型语言：切角面板、L 形角括号、收缩锁定环、扫描线、glitch 切片、黄/青/绯红配色、窄体大写字体，是科幻 UI 的通用语法，谱系可追溯到《Metropolis》(1927)、《银翼杀手》(1982)、《阿基拉》、《攻壳机动队》和 Microgramma/Eurostile 字体。来源：调研笔记结论 1 与第 3.3 节；Curio 设计分析、BFI 条目。
- 受保护的是具体名称与标识：`Cyberpunk 2077`、`Kiroshi/歧路司/岐路司`、`Night City/夜之城/霓虹夜城`、`Arasaka/荒坂` 是 CD PROJEKT RED 的商标与设定；`Watch Dogs/看门狗`、`ctOS`、`DedSec` 是 Ubisoft 的权利；`Sophon/智子/Trisolaran/三体/面壁者` 属《三体》IP 体系；`奶龙/Nailoong` 是第七印象文化传媒的原创 IP，商标 84596170（第 9 类）已注册、专用权至 2035-10-13，人民日报 2026-01-15 报道其组建法务维权；`奶蛙` 是奶龙母体上的野生二创梗，名称还有抢注线索（千龙网/中新网 2026-11 报道，商标详情未一手核验）。来源：调研笔记结论 1、7、8 与第 6 节来源表。
- 官方规则：CDPR《Fan Content Guideline》（官网页标注 2020-12-10 更新，2026-12-04 仍可访问）要点——"No commercial usage" 为基线；粉丝作品须标注非官方、未获背书；明文 "Please do not make a video game or any mobile app that uses, is related to, or is based on our games"，独立产品需事先邮件 `legal@cdprojektred.com` 获批，沉默不构成批准；社区域名不得含游戏/公司商标；任何情况下禁止 remix 音乐；粉丝内容自动授予 CDPR 永久、不可撤销、可再许可的免费使用许可。Ubisoft 现行粉丝政策原文本次未取得（旧 DedSec kit 页已重定向失效），但社区两份标准免责声明（TSM-061/ctOS、songth1ef/watchdogs-motion）说明行业通行口径：声明不能替代授权，也不能洗白商标性使用。
- 中国法与判例：《著作权法》第二十四条合理使用是封闭列举，"为个人学习、研究或者欣赏"仅限个人范围，公开发布的开源项目和商店应用难以援引；金庸诉江南《此间的少年》案（央视网 2023-05-16/05-26、广东法院网 2025-09-19 和解通报）：广州知识产权法院二审认定使用 60 余个人物群像构成著作权侵权和不正当竞争，维持赔偿 188 万元，2025 年调解和解、不再原样再版。判决前权威分析（人民网转中国知识产权报 2016-11-01）区分"仅用姓名静态要素"与"借用人物关系情节"，并指出营销中混淆、搭便车可单独构成不正当竞争。
- 字体与素材的合规路线已核验：Rajdhani、Orbitron、Share Tech Mono、Chakra Petch 在 Google Fonts 官方仓库均含 SIL OFL.txt，可商用、可嵌入 APK、可随开源分发；"Cyberpunk Is Not Dead" 字体页面只标 "100% Free"、无商用许可条款，不进参赛/上架包；Watch Dogs 风格 "Hacked" 字体虽为 CC-BY（可商用须署名），但它复刻的是 Watch Dogs Logo 字形，商标风险不因字体许可消除。音效应合成优先或用 Kenney CC0 / Sonniss（v2.0 禁 AI 训练、禁再分发音效包），严禁提取游戏音频。

### 2.2 可以保留（绿区）

- 类型化视觉语法与自有设计令牌：切角、L 括号、锁定环、扫描线、glitch 短瞬、黄青绯红语义配色（绯红只留给危险/错误）；色值可作"风格参考"并在 CREDITS 标注社区取色来源，产品名与令牌名原创。
- OFL 字体栈（随包附 OFL.txt）、CC0 音效/素材、MIT/Apache 代码（保留版权声明）；本仓自有原创 AGSL 着色器（`OpticsShaders.kt`、`SophonOpticsShaders.kt` 中的着色器实现本身无 IP 代码）。
- 文档、研究、评审中带出处的评论性引用（改名映射定义的 D 类）：本调研笔记、改名映射、`docs/handoff/reviews/*`、README 中引用极客湾视频（BV1KJkvzvEfP）的事实句、`tokens.css:50` 与 `SophonOpticsShaders.kt:25` 的"受……启发"署名注释（最低风险；若追求 grep 全零可把品牌名从注释中去掉、只留类型描述）。
- 通用题材词与技术标识符：`cyberpunk/赛博朋克` 作为风格/主题键；硬件 watchdog 的"看门狗复位"；`Nintendo/Sony` 等兼容性检测与 USB VID；原创机制名 `Cyber-Sigil/四符号印记`、协议名 `.agctx.json`、已落地的 `Rainline City/雨线城`。

### 2.3 必须改（红区）

- 产品副标题/品牌：GazeDrop `appTitle = "GAZEDROP XR · 智子快传"`（英 `SOPHON LINK`）、Vibe Lab stage id `GazeDropSophonStage` 及同名屏幕文件/类名。
- 功能名：Kiroshi 扫描/雷达全系（30 处用户可见串 + 117 行代码标识符 + 12 行协议/技能文档操作命名）；NetSight 主题显示名 `Kiroshi/KIROSHI OPTICS/岐路司`（41 处用户可见 + 66 行标识符）与 `ctOS FROST/ctOS MINIMAL/ctOS 极简白`（19 处可见 + 25 行标识符）；`CYBERDECK RAM BUDGET` 标签与 `quickhack` 机制词。
- 商店与营销文字：NetSight README 英雄文案与 `docs/CONTEST_SUBMISSION_KIT.md`、GazeDrop Release v0.1.0 标题/正文（公开页面，4 个术语行）、GazeDrop GitHub 仓库描述。
- 应用内界面文字：两仓 i18n 中英双语、Android `strings.xml` 与 `values-zh-rCN/strings.xml`（含异体字 `岐路司` U+5C90，17 行）、面壁者/三体人 slogan、同意门禁徽章与标题、Toast、CLI banner、MCP 工具描述（Agent 会读到）。
- 素材像素内文字（文件名审计干净，但像素有字）：GazeDrop 5 张（两张 banner、两张 poster、一张 preview webp，横幅叠加卡含"歧路司万物扫描…面壁者 vs 三体人"）；NetSight 两张商店横幅与 `docs/media/onboarding-stage0.png`、`optics-hud.png`（像素含"岐路司"正字）；kit `docs/media/pico-space-pro-ecosystem-showcase-preview.webp` hero 徽章含 "2077 Night-City × Arcane Castle" 与"霓虹夜城 2077"。这些必须重新出图/重新截图并目视或 OCR 核对，改文本不会改变图片。
- 测试夹具中的商标串：`consent_test.go:763` 假物体列表含 `"arasaka"`（测试专用、不随包展示，但 tracked 源文件命中）。

## 3. 按仓库盘点（按暴露程度排序）

计数说明：下表"命中数"沿用本次 inventory 分组计数（同一行可能同时含多个术语，故分组之和大于仓库总量）；仓库总量为规定 `git grep` 命令的匹配行：gazedrop-xr 161、netsight-mr 142、pico-space-pro-kit 23、holovoice-xr 2。排序原则：商店/界面可见与产品品牌 > 公开发布面/文档操作命名 > 代码标识符 > 带出处的启发引用 > 仅测试夹具。

### 3.1 gazedrop-xr（P0，总量 161）

- 路径 `/Users/ln/Developer/Personal/gazedrop-xr`；公开仓 https://github.com/Boulea7/gazedrop-xr ；分支 `ux/consent-first-sharing` @ `2693df6`；只读盘点。

| 术语 | 暴露类别 | 命中数 | 代表文件 / 锚点 |
| --- | --- | ---: | --- |
| 智子/Sophon 作为应用副标题与品牌：`智子快传 / SOPHON LINK`、stage id `GazeDropSophonStage` | 产品名/品牌 | 10 | `android/app/src/main/kotlin/dev/gazedrop/xr/i18n/GazeDropStrings.kt:105,211`；`android/vibelab.yaml`；`GazeDropSpatialApp.kt`；`ui/GazeDropSophonStageScreen.kt`；`ui/GazeDropHudScreen.kt` |
| Kiroshi/歧路司：应用功能串、CLI banner、MCP 工具描述 | 用户可见界面/商店文字 | 30 | `i18n/GazeDropStrings.kt:138`（`KIROSHI 万物背景光学扫描`）；`daemon/cmd/gazedrop/main.go`；`daemon/internal/mcp/server.go` |
| Kiroshi + 歧路司/面壁者/三体人：5 张营销图像素内叠加文字 | 用户可见素材（图片） | 5 | `android/assets/banner-wide-2560x1440.png`、`banner-square-1024x1024.png`；`docs/media/gazedrop-xr-poster.png`、`gazedrop-xr-locked-poster.png`、`gazedrop-xr-preview.webp`（横幅卡："歧路司万物扫描 & AI Agent 意念互通 · 面壁者 vs 三体人"） |
| Kiroshi + Trisolaran：公开 Release 标题与正文（4 个术语行、8 次出现） | 公开发布面 | 4 | https://github.com/Boulea7/gazedrop-xr/releases/tag/v0.1.0 （标题：`...Kiroshi Gaze-Lock AirDrop, Optical Scanner & Trisolaran Agent Telepathy`） |
| 智子/Sophon/Trisolaran/三体/面壁者：slogan、副标题、同意门禁、beam deck、状态串（中英）、SKILL 英雄句、MCP 胶囊描述 | 用户可见界面/商店文字 | 21 | `GazeDropStrings.kt:107`（"不戴 PICO Space Pro 的是面壁者，戴上 Space Pro 的是三体人"）；`skills/gazedrop/SKILL.md`；`daemon/internal/mcp/server.go` |
| Kiroshi 作为协议/技能文档中的 API 与功能操作名（非"受启发"提及） | 开发者文档/Agent 指令 | 12 | `docs/PROTOCOL.md:409`（`## 7. Kiroshi Optical World / Object Scan API`）；`skills/gazedrop/SKILL.md:67,99` |
| Kiroshi 代码标识符：`KiroshiScanRequest/Result/Spec`、`analyzeKiroshiScan`、`KIROSHI_SCAN` 枚举、`KIROSHI_LOCK_RING_AGSL`、`KiroshiRadar*`、proto、TS 接口、测试、Manifest 注释 | 代码标识符 | 117 | `daemon/internal/scan/analyzer.go`；`graphics/SophonOpticsShaders.kt`；`daemon/internal/model/types.go:199`；`proto/gazedrop.proto`；`scan/analyzer_test.go`；`network/GazeDropJsonCodec.kt`；`model/GazeDropModels.kt`；`server/server_test.go` |
| Sophon/Trisolaran/三体 代码标识符、注释、测试夹具、`.agctx.json` schema 文档 | 代码标识符 | 28 | `graphics/SophonOpticsShaders.kt`（`SophonAgslShaders`、`SOPHON_BEAM_ARC_AGSL`）；`capsule/capsule_test.go`、`capsule/consent_test.go`；`docs/PROTOCOL.md`；`model/types.go:114`；`proto/gazedrop.proto`；`transfer/transfer_test.go` |
| Kiroshi + Trisolaran：着色器文件头 "inspired by" 署名 | 文档式启发说明（最低风险） | 1 | `graphics/SophonOpticsShaders.kt:25`（`...inspired by Kiroshi cyber-optics & Trisolaran Sophons`） |
| Arasaka/荒坂：诚实回退测试夹具里的假扫描物体标签 | 仅测试字符串 | 1 | `daemon/internal/capsule/consent_test.go:763`（假物体列表含 `"arasaka"`） |

素材审计补充：25 个跟踪媒体文件的文件名无任何 IP 模式命中；应用图标为原创蓝色折叠文件入槽 3D 标识（见 `brand/` 记录）；问题全部在图片像素文字，不在文件名或图标。

### 3.2 netsight-mr（P0，总量 142）

- 路径 `/Users/ln/Developer/Personal/netsight-mr`；分支 `feat/paired-computer-panel` @ `c0b3339`，工作树干净，188 个跟踪文件；规定 grep 复现 Kiroshi 107 行/24 文件、ctOS 44 行/17 文件、Watch Dogs 3、Cyberpunk 2077 中英各 1；Night City/Arasaka/Militech/DedSec/奶龙/奶蛙/夜之城/荒坂零命中；文件名扫描零命中。

| 术语 | 暴露类别 | 命中数 | 代表文件 / 锚点 |
| --- | --- | ---: | --- |
| Kiroshi：README 英雄文案、截图说明、参赛 KIT、英文字符串与 Toast | 用户可见界面/商店文字 | 41 | `README.md:21`（`**Kiroshi Optics × ctOS Mixed Reality LAN Scanner …**`）；`docs/CONTEST_SUBMISSION_KIT.md`；`android/app/src/main/res/values/strings.xml`；`ui/i18n/NetSightI18n.kt`；`ui/NetSightViewModel.kt`；`web/src/i18n/index.ts`；`web/scripts/capture-demo.mjs` |
| ctOS：用户可见主题名 `ctOS FROST / ctOS MINIMAL / ctOS 极简白` | 用户可见界面/商店文字 | 19 | `web/src/i18n/index.ts:329`（`themeCtosFull: 'ctOS MINIMAL'`）；`NetSightI18n.kt`；`README.md`；`CONTEST_SUBMISSION_KIT.md`；`capture-demo.mjs` |
| 岐路司（Kiroshi 中文异体 U+5C90）：17 行中文文案；两张商店横幅像素中另作正字"歧路司" | 用户可见界面 + 图片像素 | 17 | `res/values-zh-rCN/strings.xml:8`（`岐路司四步真实联机向导`）；`NetSightI18n.kt:213-277`；`NetSightViewModel.kt:630`；`web/src/i18n/index.ts`；`android/assets/banner-wide-2560x1440.png`、`banner-square-1024x1024.png`；`docs/media/onboarding-stage0.png`、`optics-hud.png` |
| CyberDeck/CYBERDECK：RAM 预算 UI 标签、`logCyberdeckRam` 键、README/技能文档原型名 | 用户可见界面 + 代码键 | 13 | `res/values/strings.xml:35`（`CYBERDECK RAM BUDGET`）；`web/src/i18n/index.ts`；`web/src/components/SignalLogView.tsx`；`web/src/engine/__tests__/ram.test.ts`；`README.md`；`skills/netsight/SKILL.md` |
| Kiroshi 2077 主题联名：README:58 标题 + 参赛 KIT 2 处（`Kiroshi 2077 (Amber/Cyan)`） | 用户可见商店/参赛材料 | 3 | `README.md`；`docs/CONTEST_SUBMISSION_KIT.md:27` |
| Watch Dogs/看门狗：README 中英主题章节标题，把自有双主题挂靠 IP | 用户可见文档/营销 | 2 | `README.md:291`（`赛博 Kiroshi 光学 HUD × 看门狗 ctOS`） |
| 三体：GazeDrop 设备类型的中文显示名"三体投送节点" | 用户可见界面 | 1 | `android/.../model/NetSightModels.kt:80`（`GAZEDROP_PEER(...,"三体投送节点","GZD")`） |
| Kiroshi 代码标识符/注释/CSS 类与关键帧/测试夹具 | 代码标识符 | 66 | `graphics/OpticsShaders.kt:371`（`fun KiroshiRadarBackdrop(`）；`model/NetSightModels.kt`；`network/LanRadarDiscovery.kt`；`plugin/SignalAdapter.kt`；`ui/HardwareVideoPlayer.kt`；`ui/NetSightHudScreen.kt`、`NetSightStageScreen.kt`；`web/src/components/LiveDeviceFeed.tsx`（`.kiroshi-video-overlay`） |
| ctOS 代码标识符：`CTOS_MINIMAL` 枚举、`themeCtos` 键、`data-theme=ctos-minimal`、CSS 选择器 | 代码标识符 | 25 | `NetSightModels.kt:15`；`ui/theme/NetSightTheme.kt`；`NetSightHudScreen.kt`；`NetSightViewModel.kt`；`NetSightI18n.kt`；`web/src/App.tsx`；`web/src/components/BottomStatusPill.tsx`；`web/src/protocol/types.ts:1` |
| quickhack（CDPR 机制词）+ 中文"快速破译面板待命" | 代码标识符 + 少量可见串 | 5 | `graphics/OpticsShaders.kt`；`plugin/SignalAdapter.kt:9`（`routing Kiroshi quickhack actions...`）；`spatial/SpatialTrackingController.kt`；`ui/i18n/NetSightI18n.kt` |
| Cyberpunk 2077/赛博朋克 2077：README 引用极客湾评测原型（事实引用） | 带出处启发/事实提及 | 2 | `README.md:74`（`showing a Cyberpunk 2077 / Watch Dogs CyberDeck prototype`，附 BV1KJkvzvEfP） |
| Watch Dogs：CSS 令牌注释中的灵感署名 | 文档式启发说明 | 1 | `web/src/styles/tokens.css:50`（`Dual Aesthetic #2: Watch Dogs ctOS Minimal ...`） |

### 3.3 pico-space-pro-kit（P1，总量 23；本仓）

规定 `git grep` 精确词表 = 23 行 / 7 文件；Kiroshi 18 行（19 次，README.md:199 含 2 次）、赛博朋克 2077 5 行、ctOS 1 行（与 Kiroshi 行重叠）；无代码标识符命中——所有命中是 Markdown 文案或 Go cobra 帮助串。

| 术语 | 暴露类别 | 命中数 | 代表文件 / 锚点 |
| --- | --- | ---: | --- |
| Kiroshi：README 生态表卖点 + Go CLI `Short` 帮助 | 用户可见文案/CLI | 4 | `README.md:197`（`Real Multi-Protocol Kiroshi Mixed-Reality LAN Scanner…`）；`internal/gazedrop/gazedrop.go:128`（cobra help） |
| Night-City 2077 / 霓虹夜城 2077：README 路线表与蓝图 | 用户可见文案 | 2 | `README.md:200`（`Roller Coaster (*Night-City 2077* & *Arcane Castle Express*)`）；`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md` |
| "2077 Night-City × Arcane Castle" 烤进 README hero 截图徽章与 HUD 字样 | 图片像素 | 1 | `docs/media/pico-space-pro-ecosystem-showcase-preview.webp` |
| 裸 `Cyberpunk`：README 极客湾条目视频内容描述 | 题材/事实引用（可保留） | 1 | `README.md:214`（Geekerwan BV1KJkvzvEfP 07:20–07:59 Cyberpunk/CCTV breakdown） |
| Kiroshi：蓝图 #1 把"Kiroshi 黑客视野"当自有方案名、playbook/contests/pitfalls/技能文档交叉引用 | 文档操作命名（部分为 branding 句需改；纯引用可留） | 14 | `docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md:49`（`I1["#1 Kiroshi 黑客视野与全屋 MR 中控"]`）；`docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`；`docs/CONTESTS_AND_AWARDS.md:128`；`docs/PITFALLS_AND_HARDWARE_BUGS.md`；`skills/spacepro-zero-to-hero/SKILL.md` |
| 赛博朋克 2077 / Cyberpunk 2077：社区蓝图与 playbook 的风格溯源 | 带出处启发引用 | 5 | `docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md:118`（《看门狗》+《赛博朋克 2077》现实化）；`docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md:51` |
| 看门狗（Watch Dogs 中文名）：极客湾视频标题与风格章节 | 带出处启发引用 | 6 | `docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md:51`；`docs/ECOSYSTEM_AND_REVIEWS.md`；`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md` |
| ctOS：冲奖卖点"Kiroshi/ctOS 双美学" | 文档操作命名 | 1 | `docs/CONTESTS_AND_AWARDS.md:128` |
| 歧路司：参赛策略文档"歧路司现实物体扫描…生成 2077 档案卡" | 文档操作命名 | 1 | `docs/CONTESTS_AND_AWARDS.md:130` |

### 3.4 holovoice-xr（P2，总量 2）

- 路径 `/Users/ln/Developer/Personal/holovoice-xr`；文件名全树扫描零 IP 模式；15 张跟踪图片目视无 IP 内容。

| 术语 | 暴露类别 | 命中数 | 代表文件 / 锚点 |
| --- | --- | ---: | --- |
| Kiroshi：README 生态交叉链接的兄弟仓标语 | 用户可见文档 | 1 | `README.md:269`（`- [Boulea7/netsight-mr](https://github.com/Boulea7/netsight-mr) — Kiroshi / ctOS Spatial MR Network…`） |
| ctOS：同一行 | 用户可见文档 | 1 | 同上 `README.md:269` |

## 4. 原创替换命名建议（每个必改术语两个候选，含含义与推荐）

原则：候选只承载功能与情绪联想，不使用任何权利方专有名称；定名前需在 GitHub 仓库/组织名、PICO Vibe Lab 与各商店名称、中国商标网（第 9 类软件、第 42 类技术服务）及目标应用商店做重名检索；下表推荐项与改名映射第 2 节默认主名一致，Codex 按用户确认结果一次性替换。

| 旧术语（权利方） | 候选 A（推荐） | 候选 B | 替换落点与说明 |
| --- | --- | --- | --- |
| Kiroshi/歧路司/岐路司（CDPR）：GazeDrop 扫描功能品牌 | **光鉴 / OptiScan**："光"指光学扫描，"鉴"指鉴别与档案鉴定；英文直述功能，与包名 `dev.gazedrop.xr` 无冲突。注意 OptiScan 在医疗/工业领域有同名主体，第 9 类商标需检索后再定 | **瞳鉴 / PupilScope**：瞳孔+凝视+镜鉴，强调眼动凝视锁定动作；`PupilScope` 为组合造词，撞名概率低 | UI 键 `kiroshiScan*→optiScan*`、类型 `KiroshiScan*→OptiScan*`、proto message 同步、AGSL 资源 `kiroshi_*→opti_scan_*`、PROTOCOL 第 7 节改 OptiScan API；中文显示统一"光鉴"（NetSight 主题语境用"赛博光学"，见下） |
| Kiroshi（NetSight 主题名） | **赛博光学 / Cyber Optics**：保留"赛博"类型词与光学语义；主题 id 仓内已是 `cyber-optics`、枚举 `CYBER_OPTICS` 已存在，只需改显示名 | **霓光学 / Neon Optics**：与原创 cyber-neon 令牌体系（`neonYellow/opticCyan`）同源，品牌感更强 | `themeCyber:'Kiroshi'→'Cyber Optics'`；中文异体 `岐路司` 与 `歧路司` 全部改"赛博光学"；CSS 类 `.kiroshi-*→.cyber-optics-*`；函数 `KiroshiRadarBackdrop→CyberOpticsRadarBackdrop` |
| Sophon/智子/Trisolaran/三体/面壁者（《三体》）：GazeDrop 产品副标题与 Agent 接力叙事 | **对视快传 / RelayLink**（产品副标题）+ 功能代号 **接力 / Relay**：动作即品牌（对视锁定后在设备间接力）；协议名 `.agctx.json` 与"Agent Context Capsule/上下文胶囊"保留 | **心递 / MindRelay**：取"意念互通"的情绪但用原创词；`MindRelay` 组合词独特性较好（需检索） | `appTitle` 改 `GAZEDROP XR · 对视快传` / `· RELAY LINK`；`GazeDropSophonStage→GazeDropRelayStage`（文件/类/vibelab id）；`SophonOpticsShaders.kt→GazeOpticsShaders.kt`、`sophon_beam_arc_agsl→relay_beam_arc_agsl`；`TRISOLARAN TELEPATHY→AGENT CAPSULE RELAY`；面壁者/三体人 slogan 删除，替换为"对视锁定，设备之间直接接力"/"Look to lock. Relay between devices." |
| ctOS/Watch Dogs/看门狗（Ubisoft）：NetSight 白色主题 | **都市霜白 / Metro Frost**（推荐）：描述都市中控+霜白青配色（Cloud Crystal），主题 id `metro-frost`、枚举 `METRO_FROST`，与现有白/青实现直接对应 | **城脉 / CityPulse**：城市设备网络的脉搏，主题 id `city-pulse`；更偏品牌化、配色描述弱 | `themeCtos*→themeMetro*`；`CTOS_MINIMAL→METRO_FROST`；`'ctos-minimal'→'metro-frost'`（types.ts、App.tsx、测试断言、CSS 选择器同步）；README 主题章节改"Cyber Optics × Metro Frost"；中文"看门狗"若指硬件 watchdog 技术词则保留 |
| Cyberpunk 2077/Night City/夜之城/霓虹夜城/"2077" 联名（CDPR）：kit README 与 hero 图、NetSight "Kiroshi 2077" 联名 | **雨线城 / Rainline City**（推荐）：neon-coaster 改名提交 `b38d093` 已落地的原创世界名，全矩阵统一；kit README:200 与 showcase 图徽章同步改 | **新霓城 / NEO-NEON**：调研笔记提出的原创赛博城市名，可作风格世界代号与令牌前缀 `neo-neon` | README:200 改 `*Rainline City* & *Arcane Castle Express*`；hero webp 重新出图；NetSight KIT 的 `Kiroshi 2077 (Amber/Cyan)` 改 `Cyber Optics (Amber/Cyan)`；种子常量里的 `2077` 数字（如 `0x20771997`）改不含 2077 的常量 |
| CyberDeck/CYBERDECK（极客湾原型名 + 通用赛博词）：RAM 预算标签 | **终端内存预算 / DECK RAM BUDGET**（推荐）：保留通用词 Deck，去掉与演示原型同名的 CyberDeck 前缀；键 `logCyberdeckRam→logDeckRam` | **霓枢内存 / NEON DECK RAM**：并入 cyber-neon 令牌命名，适合作为主题化标签 | `strings.xml:35`、i18n 键、SignalLogView、ram.test.ts、README/SKILL 原型名表述同步；README 引用极客湾视频时可写"视频中的 CyberDeck 原型"作为事实引用（D 类），但自家 UI 标签不用该名 |
| quickhack（CDPR 机制词） | **Breach / 破译**（推荐）：仓内已有原创 `Hold-to-Breach` 安全环与 `breach actions` 文案，语义连续；breach 是通用安全词 | **瞬破 / QuickBreach**：标识符 `quickBreach*`，保留"快速破解"的动作感但不使用 CDPR 造词 | `SignalAdapter.kt:9` 等注释/标识符 `quickhack→breach`；中文"快速破译面板待命"是通用描述，可保留或统一为"破译面板待命" |
| Arasaka/荒坂（CDPR）：测试夹具假公司名 | **赫利俄斯 / Helios**（推荐）：通用神话词，用作虚构科技公司标签 | **北浪 / Nordwave**：原创硬件品牌感，适合扫描物体列表 | `consent_test.go:763` 列表 `"arasaka"→"helios-corp"`；同列表 `"sony"` 是真实品牌但仅测试假标签，可顺手换 `"nordwave"`（非硬要求） |
| 奶龙/奶蛙（第七印象 + 野生梗）：用户最初点名的素材方向；四仓当前零产品命中 | **黄团 / Huangtuan**（推荐）：既有调研已确立的原创暖黄梨形萌物，需独立三视图/色板/设定，与奶龙、奶蛙保持可识别差异；只借鉴"丑萌狂笑"的通用情绪结构 | **糯团 / Nuotuan**：圆润暖黄糯米团方向，全年龄、亲子定位，造型完全原创 | 不把奶龙/奶蛙名称、形象、狂笑音频放入仓库/APK/商店素材；梗玩法（名画修复卡、伪考试卡、家族模板）走原创 `meme-card` 管线；玩家自有梗内容只走本地导入层 |

观察项（不在本次必改 grep 词表内，供用户一并决策）：`Arcane Castle/魔导城堡` 是 neon-coaster 已采用的原创替换名，但与 Riot 动画《Arcane》同名、存在商标观察风险；若要求零碰撞，改用 **Aetherkeep Express / 秘堡星夜快线**（改名映射第 2 节备选），标识符 `arcaneCastle→aetherkeep`。`Cyberpunk/赛博朋克` 裸题材词建议保留为风格键与文档类型描述。

## 5. 改名工作量、顺序与 Codex 执行清单

### 5.1 工作量估算（按本次 inventory 文件并集 + 改名映射逐文件清单）

| 仓库 | 需改文本/代码文件 | 需重建素材 | 线上文案动作（需授权） | 估算 |
| --- | --- | --- | --- | --- |
| gazedrop-xr | 约 24 个（Kotlin 8、Go 6、proto 1、TS 2、文档/技能 2、配置 1、测试 4 等；含文件重命名 2 个：`GazeDropSophonStageScreen.kt`、`SophonOpticsShaders.kt`） | 5 张图（2 banner、2 poster、1 preview）重新出图 | 编辑 Release v0.1.0、发 v0.2.0、改仓库描述 | 1.5–3 人日 |
| netsight-mr | 约 32 个（Kotlin 12、Web/TS/CSS 12、资源 2、文档/参赛 KIT/脚本 4、Go 测试 1 等） | 2 张商店 banner + onboarding/optics 截图重新生成（`capture-demo.mjs`） | 编辑 Release v0.2.0、发新版；仓库描述已干净 | 1.5–2.5 人日 |
| pico-space-pro-kit | 7–8 个（README、`internal/gazedrop/gazedrop.go`、4 份 docs、1 个 SKILL；`ECOSYSTEM_AND_REVIEWS.md` 含看门狗引用） | 1 张 hero showcase webp 重出 | 下次发版带 CLI 帮助与文档；无 Release 文案硬伤 | 0.5 人日 |
| holovoice-xr | 1 个（README.md:269 一行） | 无 | 无 | <0.1 人日 |
| 合计 | 约 64–66 个文件次（跨仓无重叠） | 约 9 张图/截图，加各仓新 APK/banner/视频随发版重建 | 2 个仓库描述、3 个旧 Release 告知、3 个清理版 Release | 约 4–6 人日（1 名熟悉栈的执行者） |

注：neon-coaster-xr 不在本次四仓 inventory 内，但同属 P0 且 Codex 已有 T47 Rainline 改名分支（PR #1 OPEN @ `a82d811`），按改名映射 3.1 与第 7 节继续扫净（`nightCity2077→rainlineCity`、`night-city.webp` 替换、v0.2.0 重建），赛事包必须用清理后版本。

### 5.2 顺序（对齐 2026-12-19 截止，今天 2026-12-04）

1. 12-04–12-12 用户决策：确认命名候选或自定；授权 GitHub 写操作与归档分支；定名后做商标/商店重名检索。
2. 12-12–12-14 第一波（暴露面）：商店/README/参赛 KIT/Release 文案 + 两仓全部用户可见字符串（中英 i18n、两套 strings.xml、Toast、CLI banner、MCP 描述）+ `vibelab.yaml` stage id；同步启动素材重出。
3. 12-14–12-16 第二波（标识符）：按改名映射做符号/枚举/proto/CSS/测试夹具重命名与文件重命名，跑构建与测试。
4. 12-16–12-17 第三波（发布物）：重建 APK、banner、showcase；发清理版 Release；编辑旧 Release 加取代说明；改 GazeDrop 仓库描述；更新 PR 描述；建 `noncommercial/ip-learning` 归档分支。
5. 12-17–12-18 验收：同一条 `git grep` 复查、测试、真机/模拟器核对文案、素材抽帧 OCR/目视；12-19 前完成 PICO 参赛提交与 Vibe Lab 提交。

### 5.3 给 Codex 的执行清单

GazeDrop（`/Users/ln/Developer/Personal/gazedrop-xr`，折入 `ux/consent-first-sharing` 提交序列，改名提交单独成组、信息注明 `IP rename: ...`）：

- [ ] `GazeDropStrings.kt`：`appTitle/appSubtitle/taglineBanner` 与全部 `kiroshiScan*`、`radarTitle`、锁定/beam/consent/stage 中英值按第 4 节替换；删除面壁者/三体人 slogan 与"2077 风格"句
- [ ] `daemon/internal/model/types.go`、`daemon/internal/scan/analyzer.go`、`proto/gazedrop.proto`：`KiroshiScan*→OptiScan*`，proto 字段编号不变并重新生成 Kotlin/TS 绑定；VLM 系统提示词中的 Kiroshi 改 OptiScan
- [ ] `android/.../model/GazeDropModels.kt`、`network/GazeDropJsonCodec.kt`、`network/GazeDropApiClient.kt`、`web/src/protocol/types.ts`、`web/src/api/client.ts`：类型/函数名同步；JSON 键与 HTTP 路径不变
- [ ] `GazeDropSophonStageScreen.kt` 重命名为 `GazeDropRelayStageScreen.kt`（类名同步）；`SophonOpticsShaders.kt` 重命名为 `GazeOpticsShaders.kt`，AGSL 资源名 `kiroshi_*→opti_scan_*`、`sophon_beam_arc_agsl→relay_beam_arc_agsl`
- [ ] `android/vibelab.yaml` stage id `GazeDropSophonStage→GazeDropRelayStage`，并对照 Vibe Lab 提交后台确认 id 变更影响
- [ ] `daemon/cmd/gazedrop/main.go` banner、`daemon/internal/mcp/server.go` 工具描述、`docs/PROTOCOL.md` 第 5/7 节与端点表、`skills/gazedrop/SKILL.md` 全部改新名；MCP 工具名 `gazedrop_scan_analyze` 不变
- [ ] 测试与夹具：`analyzer_test.go`、`server_test.go`、`capsule_test.go`、`consent_test.go`（含 :763 `"arasaka"→"helios-corp"`）、`transfer_test.go`、`mcp_test.go`、`GazeDropProtocolAndRadarTest.kt` 同步；`go build ./... && go test ./...`、Android 单测与 `assembleDebug`、web `tsc`/vitest/build 通过
- [ ] 重建 5 张营销图（banner 宽/方、两张 poster、preview webp），新图不得含任何旧品牌词；逐张目视 + OCR 核对；替换 `android/assets/` 与 `docs/media/` 跟踪文件

NetSight（`/Users/ln/Developer/Personal/netsight-mr`，折入 `feat/paired-computer-panel`）：

- [ ] `web/src/i18n/index.ts`、`android/.../ui/i18n/NetSightI18n.kt`、`res/values/strings.xml`、`res/values-zh-rCN/strings.xml`：Kiroshi/岐路司/歧路司→Cyber Optics/赛博光学；ctOS 键与显示值→Metro Frost/都市霜白；`CYBERDECK RAM BUDGET→DECK RAM BUDGET`；中文异体字 17 行一处不漏
- [ ] `README.md` 双语英雄文案/特性表/主题章节、`docs/CONTEST_SUBMISSION_KIT.md:27,39` 按新双主题改写；极客湾事实引用保留来源链接但不再把 IP 名当自家主题名
- [ ] 标识符：`CTOS_MINIMAL→METRO_FROST`、`themeCtos*→themeMetro*`、`'ctos-minimal'→'metro-frost'`（types.ts、App.tsx、SpatialRail、BottomStatusPill、NetSightTheme、NetSightHudScreen、NetSightViewModel、tokens.css/app.css 选择器、App.test.tsx 断言）
- [ ] `KiroshiRadarBackdrop→CyberOpticsRadarBackdrop` 及 `KiroshiOpticalDiagnosticCard`、CSS 类 `.kiroshi-*→.cyber-optics-*`、动画名 `kiroshi*Spring→cyberOptics*`，同步 LiveDeviceFeed/OnboardingWizardView/HardwareVideoPlayer 调用点
- [ ] `quickhack→breach/quickBreach`（SignalAdapter、OpticsShaders 注释、SpatialTrackingController、i18n）；`NetSightModels.kt:80` "三体投送节点"→"Agent 胶囊节点"；`bridge/internal/adapters/adapters_test.go:376` 夹具 Toast 同步
- [ ] `web/scripts/capture-demo.mjs` 输出名与 caption 改新名并重新跑截图，替换 `docs/media/` 中 onboarding/optics 等含旧字截图；重建两张商店 banner；目视/OCR 核对全部图片
- [ ] 跑 web 测试与 build、Android 单测/assembleDebug、bridge Go 测试；主题切换与中文资源在真机或模拟器各验一次

Kit 与 HoloVoice：

- [ ] `pico-space-pro-kit`（注意：本交接文档在 `pico-space-pro-kit-claude` 文档 worktree；代码文件 `internal/gazedrop/gazedrop.go` 在主检出 `feat/white-spatial-starters` 由 Codex 改，文档车道只提交本 handoff）：改 `README.md:197,200` 生态表、`internal/gazedrop/gazedrop.go:128,587` 帮助串、`docs/CONTESTS_AND_AWARDS.md:128-130`、`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md:49,118,254`、`docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`、`docs/PITFALLS_AND_HARDWARE_BUGS.md:290`、`docs/ECOSYSTEM_AND_REVIEWS.md`、`skills/spacepro-zero-to-hero/SKILL.md:193` 中把 IP 名当自有方案名的句子；带出处的风格溯源引用保留
- [ ] 重建 `docs/media/pico-space-pro-ecosystem-showcase-preview.webp`（hero 徽章去 2077 Night-City）
- [ ] `holovoice-xr/README.md:269` 一行改为 `Cyber Optics / Metro Frost Spatial MR Network & Smart-Home Deck…`
- [ ] kit 跑 `go build ./... && go test ./...`（CI 含 `-race`）与仓内链接/零泄漏检查

GitHub 与归档（外部写操作，须用户逐项授权后执行）：

- [ ] 编辑 `gazedrop-xr` Release v0.1.0 标题/正文去词并加取代说明；清理版合并后发 v0.2.0（新 APK/banner/视频）；`gh repo edit Boulea7/gazedrop-xr --description …`（文案见改名映射 4.1）
- [ ] 编辑 `netsight-mr` Release v0.2.0 标题/正文；发清理版（v0.2.1 或 v0.3.0）
- [ ] 三个仓 PR #1 描述补"IP 改名"段（映射提交、兼容策略、测试结果）
- [ ] 经授权建 `noncommercial/ip-learning` 分支（GazeDrop 归档点 `031f75b`、NetSight `324d48d`）并放 `IP_LEARNING_NOTICE.md`；是否删除旧 Release 资产由用户决定
- [ ] 参赛提交与 Vibe Lab 提交使用清理后构建；提交前对照赛事/商店 IP 规则自查

复查命令（每个仓根目录、在改名后的分支上执行；品牌词期望 0 命中）：

```bash
git grep -n -i -E 'Kiroshi|歧路司|岐路司|Sophon|Trisolaran|三体|智子|面壁者|ctOS|CTOS_MINIMAL|Watch Dogs|看门狗|Cyberpunk 2077|赛博朋克 2077|Night[- ]City|夜之城|霓虹夜城|Arasaka|荒坂|Quickhack|quickhack|CyberDeck|CYBERDECK|奶龙|奶蛙|2077' -- .
```

允许残留（须在验收报告逐条列明）：研究/交接/评审文档中带出处的引用（本文件、`IP_RENAME_MAP.md`、`research/*`、`handoff/reviews/*`）；`SophonOpticsShaders.kt:25` 一类"受……启发"署名注释（若选择保留品牌名）；neon-coaster 的旧 ID 兼容别名与存档迁移测试；硬件 watchdog/Nintendo/Sony 技术标识符。题材词另跑观察命令确认语境：`git grep -n -i -E 'Cyberpunk|赛博朋克' -- .`（`theme:'cyberpunk'` 等风格键允许保留）。图片不在 git grep 文本范围，必须单独做素材目视/OCR 与 APK 解包 strings 扫描。

## 6. 待用户决定（决策项与建议）

1. **是否全部改名**：建议四个仓在参赛/上架范围内全部改为原创名；研究与交接文档中的带出处引用保留（它们是合规记录，不是产品 branding）。若选择只改提交包、暂不改代码标识符，最低可接受门槛是：APK 内 strings、MCP/CLI 输出、商店文案、素材像素、Release 页面为 0；代码标识符作为赛后首个清理 PR。但 GazeDrop/NetSight 的标识符与文案深度交织（proto、枚举、i18n 键），分两次改的回归成本不低，建议一次做完。
2. **命名选择**：第 4 节推荐项（光鉴/OptiScan、对视快传/RelayLink 加接力/Relay、都市霜白/Metro Frost、赛博光学/Cyber Optics、雨线城/Rainline City、DECK RAM、Breach、Helios）是否确认，或用户自定名称；定名前需做商标与商店重名检索（本文不做检索结论）。`Arcane Castle` 是否一并换 `Aetherkeep` 也请一并定。
3. **旧名个人非商用演示版本如何保留**：建议采用改名映射第 6 节方案 A——主线/参赛/上架全清；在改名前最后提交点建公开 `noncommercial/ip-learning` 分支并放 `IP_LEARNING_NOTICE.md`（仅个人学习归档、不参赛不上架不营销、商标归权利人、不重新分发第三方资产）；旧 Release 保留历史、编辑文案加"已被原创品牌版本取代"说明。注意公开分支仍可见旧词，声明不能替代授权；若介意公开，可改用私有归档仓加 `git bundle` 快照。不建议 `git filter-repo` 重写历史（五个 PR、worktree、Release tag 都会失效，且 fork/缓存仍在），赛前不动。旧 Release 的旧 APK/banner 资产是否删除需用户拍板：删除则旧链接 404，保留加告知更稳。
4. **时间点**：建议 2026-12-12（周五）前确认命名与授权，12-18 前完成改名、素材重建、测试与复查，12-19 用清理后包提交 PICO Space Program；Vibe Lab 提交与商店素材同批替换。若命名决策推迟到 12-15 之后，素材重出与真机核对时间会被压缩，可能影响 12-19 窗口。
5. **奶龙/奶蛙素材诉求**：用户最初提出用 Cyberpunk 2077 与奶蛙作为成熟 IP 素材。调研结论是这两条路在参赛/上架（含奖金、商店分发，属商业使用）下都不可行：CDPR 准则明文禁止基于其游戏的独立 App 且基线禁商业；奶龙商标已注册、权利方有明确维权记录，奶蛙还叠加奶龙母体权利与抢注风险。可行替代是原创"黄团"角色与赛博类型语法（第 2、4 节），视觉辨识度和情绪点可以保留。若用户仍希望使用官方 IP，唯一路径是赛后以已上线作品为筹码取得书面授权（CDPR `legal@cdprojektred.com`、第七印象官网创意服务、Ubisoft 授权入口待查），不能把授权谈判作为赛前 MVP 前提。
6. **授权边界**：本文与 inventory 均为只读产出；`gh repo edit`、`gh release edit/create`、建分支/标签、改 PR、提交与推送等写动作，需用户明确授权后由用户本人或 Codex 执行；本交接文档不代为执行。

---

相关文件（绝对路径）：

- 本文件：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/IP_NAMING_RISK.md`
- 研究依据：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/cyberpunk-memes.md`
- 逐文件改名映射与验收命令：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/IP_RENAME_MAP.md`
- 许可与素材政策：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/ASSET_LICENSE_POLICY.md`
- 被盘点仓库：`/Users/ln/Developer/Personal/gazedrop-xr`、`/Users/ln/Developer/Personal/netsight-mr`、`/Users/ln/Developer/Personal/holovoice-xr`、`/Users/ln/Developer/Personal/pico-space-pro-kit`（主检出，Codex 车道）

> 本文是工程交接与风险说明，不构成法律意见；赛事与商店规则、商标风险以平台审核和专业法务意见为准。
