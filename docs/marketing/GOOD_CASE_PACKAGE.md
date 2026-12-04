# PICO 官方「优秀案例（Good Case）」投递包

- 成稿日期：2026-12-04（北京时间）
- 输出文件：`docs/marketing/GOOD_CASE_PACKAGE.md`（看板仓本地路径 `~/Developer/Personal/pico-space-pro-kit-claude`）
- 文件性质：**本地投递包草稿，供 {{发行主体}} 审阅；本文件不自动发送、不代报名、不推送任何外部内容**。对外发送属外部写操作，须经用户本人授权（依据 `docs/handoff/INTENT_GAPS_20261204.md` 第三节第 13 项与 Q09）。
- 证据基准：本机仓库/文件与 2026-12-04 公开网页、GitHub 平台数据；关键结论后标注来源（仓内路径或 URL）。未取得一手证实的条目统一标「待核」。
- 脱敏口径：全文不含姓名、手机号、住址、个人邮箱、IP 地址、设备序列号、令牌、公司内部信息、内部群名与人名；发行主体、联系邮箱等仅用户可知的信息用 `{{发行主体}}`、`{{联系人}}`、`{{联系邮箱}}`、`{{案例片链接}}`、`{{隐私政策网址}}` 占位。案例均为原创命名、原创素材或公有领域素材，不使用第三方游戏或影视 IP 的名称、角色与美术。
- 证据分级：【已核】本机文件或今日公开页面/平台 API 可复核；【待真机】代码、测试、CI 与渲染证据在，但 PICO Space Pro 佩戴真机主旅程与 30 分钟 soak 尚未执行（计划 2026-12-05/06 真机窗口，见 `docs/handoff/INTENT_GAPS_20261204.md` Q39）；【待核】公开页面未取得一手确认。

## 目录

1. 投递渠道与要求
2. 案例叙事：约两周、Agent 与 Spatial SDK
3. 案例一页卡片（C01–C14）
4. 案例片分镜（178 秒，≤180 秒）
5. 投递邮件正文草稿（中文 / English）
6. 投递前闸门、占位符替换与来源表

---

## 1. 投递渠道与要求

### 1.1 公开可查的触达渠道（2026-12-04 核验）

| # | 渠道 | 公开入口 | 适合投递的内容 | 核验状态与来源 |
|---|---|---|---|---|
| 1 | PICO 开发者分发页「合作伙伴」表单 | https://developer-cn.picoxr.com/distribute/ | 优秀案例自荐、行业方案与合作资源 | 【已核】2026-12-04 直接抓取该页 HTTP 200，页面原文「合作伙伴／行业方案与合作资源，提交后我们联系你」；页面脚本含文件上传文案（zip/rar 不超过 500MB）。旁证：`docs/research/claude-sweep/pico-dev-account.md` 第 167 行 |
| 2 | PICO 开发者支持工单（请转开发者关系） | https://developer-cn.picoxr.com/support/ ；工单新建 https://picodevsupport.freshdesk.com/zh-CN/support/tickets/new | 附案例包与案例片链接，请求转交案例运营/开发者关系并留回执 | 【已核】支持页今日 HTTP 200；工单处理口径 1–3 个工作日。来源：`docs/research/claude-sweep/pico-dev-account.md` 第 40 行 |
| 3 | PICO 官方 BBS「硬件区 → PICO Space Pro」版块 | https://bbs.picoxr.com/ ；官方活动帖示例 https://bbs.picoxr.com/post/7713832797911334922 | 公开发布案例帖（图文+视频），争取官方加精与版块推荐，形成可检索公开链接 | 【已核】BBS 首页今日 HTTP 200；官方「花样开箱创作活动」帖证实该版块是官方内容运营主阵地，发帖有指定版块、话题与同步要求。来源：`docs/research/claude-sweep/DELTA_20261204_PM.md` §2.3 |
| 4 | PICO 开发者社区（海外） | https://community.picoxr.com/ | 英文案例帖与开发者交流 | 【已核】站点今日 HTTP 200；上线时间、板块结构与是否有案例征集入口【待核】。来源：`docs/research/claude-sweep/DELTA_20261204_PM.md` 第 170 行 |
| 5 | PICO Space Program 2026 中国区大赛交件 | https://spaceprogram-cn.picoxr.com/ ；规则 PDF https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf | 案例包改写为参赛材料（作品、GitHub 仓库+Commit ID、可安装包、≤3 分钟实录） | 【已核】官网今日 HTTP 200；报名与提交均于 2026-12-19 09:00（UTC+8）关闭并锁定评审版本；获奖作品有官方生态推荐。来源：`docs/CONTESTS_AND_AWARDS.md`、`docs/research/claude-sweep/pico-contests.md` 第一节 |
| 6 | PICO 视频创作者激励计划（案例片合作） | https://developer-cn.picoxr.com/distribute/ | 案例片/沉浸视频的内容合作、资金、设备与流量支持 | 【待核】本地调研记录该计划公开合作邮箱 `creator@PICOXR.com`（长期收互动叙事、6DoF/3DoF/VR180 内容，报名邮件命名「合作类型+公司名称」）；该邮箱是否接收「开发者优秀案例」、页面当期是否仍展示，发送前须回源页面确认。来源：`docs/research/claude-sweep/creator-platforms.md` 第 119、175、193 行 |
| 7 | PICO 消费者支持（仅转介） | https://developer-cn.picoxr.com/support/ ；公开客服邮箱 `service@picoxr.com`、热线 400-1006-822（周一至周日 09:00–21:00，商店页脚） | 不适合案例投递；可请客服转开发者关系 | 【已核】来源：`docs/research/claude-sweep/pico-dev-account.md` 第 40 行 |

**渠道结论**：在任务指定的四份文档与 2026-12-04 对开发者分发页的直接抓取中，**未发现名为「Good Case／优秀案例征集」的专用公开投稿入口或专用邮箱**【待核】。建议组合：① 渠道 1 合作伙伴表单提交本包（主渠道）；② 渠道 2 工单附包并请求转开发者关系（留存工单回执）；③ 渠道 3 在 BBS 发公开案例帖并同步案例片；④ 若完成合规决策并报名，渠道 5 按赛事规则交件，案例包与参赛材料同源复用；渠道 6 仅用于案例片内容合作。

### 1.2 公开页面可查的材料与内容要求

以下要求来自 PICO Space Program 官方规则 PDF 与开发者文档（案例投递虽无专用规则页，但官方对「优秀作品」的素材与真实性要求可直接复用）：

- **真实实录**：海外 Devpost 规则要求演示视频 < 3 分钟、公开发布，必须展示应用在 PICO 平台或官方 PICO Emulator 上的真实运行画面，**明确禁止用纯 AI 生成概念视频冒充演示**（来源：`docs/CONTESTS_AND_AWARDS.md` 第二节；https://pico-space-program.devpost.com/rules ）。本包案例片按 ≤180 秒、真实录屏/真机画面为主制作（见第 4 节分镜）。
- **素材规格**（中国区规则 PDF 第 4 页，来源：`docs/research/claude-sweep/pico-contests.md` 结论 4）：作品图标 JPG 1024×1024、单文件 ≤4MB；16:9 海报 2560×1440 与 1:1 海报 1024×1024，均 JPG、单文件 ≤5MB；详情页图至少 1 张 2560×1440、≤5MB。本批 8 款原生应用仓库 `store/` 目录已备齐图标、宽幅/方形海报与 3–8 张详情图（如 `~/Developer/Personal/wordspace-xr/store/`，仓内路径 `store/`）。
- **仓库与版本可核验**：所有作品关联公开 GitHub 仓库并可填写 Commit ID；仓库含源码、开源许可证与构建/运行说明（规则 PDF；`docs/PUBLISHED_REPOS.md` 登记了 10 个新仓首次发布 main 头 40 位 SHA，并注明提交当天须以最新 `git rev-parse main` 为准）。
- **质量门槛**：连续运行 30 分钟无崩溃/卡死/数据丢失；核心功能真实可用；无侵权、恶意代码或明显隐私风险（规则 PDF 六条准入，来源同上）。本批应用已有 100+ 自动化测试与 CI，但 30 分钟真机 soak 尚待 12-05/06 窗口（【待真机】）。
- **开源加分与多窗口红线**：中国区六维评分中「多窗口是基本要求」，「开源、可被其他开发者二次开发有额外加分」（来源：`docs/CONTESTS_AND_AWARDS.md` 第二节）。本批 8 款原生应用均为「主窗口 + 独立第二 WindowContainer」双窗以上结构，代码以 MIT/Apache-2.0 公开。
- **对外合规口径**：对外材料不以任何雇主/平台关联身份作背书，不使用「PICO 官方」「字节出品」等暗示性表述；可事实性陈述「兼容 PICO Space Pro / PICO OS 6」；应用名、图标、商店描述不使用 PICO/字节商标造成官方关联误解（来源：`docs/MONETIZATION_PLAN.md` 第 330 行身份与宣传边界）。

### 1.3 本投递包自检状态（成稿日）

| 项 | 状态 | 证据/位置 |
|---|---|---|
| 14 个公开仓库链接可打开 | 【已核】2026-12-04 `gh repo list Boulea7` 实测全部 PUBLIC | `docs/PUBLISHED_REPOS.md`；本文件第 3 节卡片链接 |
| 案例叙事数字（应用数、测试数、文档数） | 【已核】出自 `docs/handoff/INTENT_GAPS_20261204.md` 总览与各仓 README/申报稿 | 第 2.3 节 |
| 案例片分镜与素材映射 | 已成稿（本文件第 4 节）；成片未剪辑 | 素材路径见分镜表；剪辑为后续动作 |
| 脱敏/零泄漏扫描 | 各仓发布前已跑扫描（`docs/handoff/INTENT_GAPS_20261204.md` Q02）；案例片成片后须再过一次 | `scripts/zero-leak-audit.sh`（kit 仓） |
| 真机佩戴主旅程、30 分钟 soak、眼动精度 | 【待真机】计划 2026-12-05/06 窗口 | `docs/handoff/INTENT_GAPS_20261204.md` Q39 |
| 发送授权与 COI 书面口径 | 【待用户】总闸门，未完成前不发送 | `docs/CONTEST_LEDGER.md` §2；本文件第 6 节 |

---

## 2. 案例叙事：约两周，Agent 与 Spatial SDK 如何做出 10+ 应用

### 2.1 时代窗口：PICO 把「用 AI 做空间应用」变成官方主线

2026 年 11 月下旬至 12 月初，PICO 开发者生态在两周内密集就位：官方 CLI `@picoxr/pico-cli` 从 0.7.0（2026-11-11）演进到 1.0.0（2026-12-02），npm 包描述为「AI toolchain and multi-agent orchestration framework for spatial computing」（来源：`docs/research/claude-sweep/DELTA_20261204_PM.md` §2.1；https://www.npmjs.com/package/@picoxr/pico-cli ）；PICO Space Program 中国区 2026-11-25 09:00 开放作品提交、2026-12-19 截止（来源：`docs/research/claude-sweep/pico-contests.md` 第一节）；2026-12-02 PICO Space Pro 发布，官方发布会现场演示用中文自然语言生成可交互空间应用，开发者资源页列出 Claude Code、Codex、Cursor、Trae、GitHub Copilot 等主流 AI 助手，并给出 `npm install -g @picoxr/pico-cli` 入口（来源：`docs/official/LAUNCH_PUBLIC_FACTS.md` 第 91–101 行；https://developer-cn.picoxr.com/resources/ ）。

我们的工作正好落在这条官方主线上：**用 AI Agent 作为主要生产力，以 PICO Spatial SDK（Kotlin Spatial Compose，BOM 6.3.4）与官方 pico-cli 为目标栈，在约两周的冲刺中把一批真实可用、可测试、可开源的空间应用交付到公开仓库**。

> 时间口径说明（投递前请 {{发行主体}} 核定）：对外叙事采用「约两周」口径，对应 2026-11-25 提交通道开放/11 月下旬 Agent 工具链成熟至 2026-12-04 案例包成稿的备赛周期。可机器复核的代码密集窗口为 2026-12-02 至 12-04：看板工具仓 `pico-space-pro-kit` GitHub 仓库创建于 2026-12-02 14:43 UTC（`gh repo list` 实测），四个旗舰仓创建于 12-02/03，本批 10 个新仓的本地提交集中在 2026-12-04 04:23–06:54（各仓 `git log` 首提交），GitHub 仓库于 12-04 13:02–13:04（CST）全部公开（来源：`docs/PUBLISHED_REPOS.md`；`docs/handoff/INTENT_GAPS_20261204.md` Q02）。即「两周周期、三天密集交付、多 Agent 并行扇出」是可核事实；若官方要求精确开工日，以 {{发行主体}} 的实际记录为准【待核】。

### 2.2 我们的做法：Agent 并行生产线 + 官方 Spatial 技术栈 + 自研质量底座

**第一条线：多 Agent 并行开发，人做产品决策与验收。** 开发以 Claude Code 为主要 AI IDE，模型策略为「大扇出实现用轻量模型并行、关键步骤与终审用强模型」（各申报稿 AI 创作披露字段一致，如 `docs/submission/focusspace-xr.md` 第 5 节「赛道与作品类型」末条：AI IDE = Claude Code，主要模型 = Claude haiku 与 opus 混合）。一个缺口/一个应用分派独立 Agent 工作流，共享同一套规范与检查器；人负责选题、交互拍板、真机窗口与发布授权。外部同构信号：海外参赛仓 `sh0ckwav/SpaceProgramXR` 的 README 也自述用 Claude Code 完成脚手架（来源：`docs/research/claude-sweep/DELTA_20261204_PM.md` §2.5），说明 Agent-First 是本届赛事的普遍范式，而我们的差异在「一次交付一个产品矩阵 + 开源工具链」。

**第二条线：原生 PICO Spatial 技术栈，不做平面网页套壳。** 8 款主推应用均为 Kotlin 2.1.20 + Jetpack Compose + **PICO Spatial SDK BOM 6.3.4（Spatial Compose）** 原生应用，`compileSdk/targetSdk 35`、`minSdk 32`、仅 `arm64-v8a`、Gradle 8.13/AGP 8.13.2、云端 JDK 17 构建（来源：各仓 `gradle/libs.versions.toml`、`vibelab.yaml`，转引于 `docs/submission/*.md` 第 6 节）。每款应用都按官方评分的「多窗口是基本要求」设计：主窗口之外有固定容器 id 的独立第二窗口（如 WordSpace `wordspace_stats_board` 统计看板、GazeRepel 960×720 排行榜成就窗、Cloudbreath `cloudbreath_journal` 日历窗、SpatialFiles W2 预览窗），共享同一状态控制器实时同步。输入一律做**三通道等价**：系统注视 hover 链 + 裸手捏合、6DoF 手柄射线扳机、物理键盘全键位；应用自身不虚标眼动/手势权限，真机验证前特性标签只如实勾选 `controller_support`（来源：`docs/submission/wordspace-xr.md` 操作说明与诚实边界节）。

**第三条线：自研开源质量底座 `pico-space-pro-kit`。** 看板仓同时是一套面向 PICO 的超级 CLI 与 Agent 技能库：静态 Go 二进制 `spacepro`（设备/无线/投屏/音频/XR 验收子命令）、完整 stdio MCP、`tools/spatial-lint`（约 30 条自动规则，含 `PXRC-Package-R1001` 图标不透明、16KB ELF 页对齐、空间窗与权限规则）、`scripts/zero-leak-audit.sh` 脱敏扫描，以及 145+ 份实战文档与 Agent Skills（来源：`docs/handoff/INTENT_GAPS_20261204.md` 总览第 37 行；`docs/CONTESTS_AND_AWARDS.md` 第五节 kit 行；https://github.com/Boulea7/pico-space-pro-kit ）。本批每个应用都复用同一套 `vibelab.yaml` 模板、图标/海报生成脚本与规则校验器（模板仓 `vibelab-starter` 把这条 5 分钟路径产品化，见卡片 C10）。

**第四条线：真实证据与诚实口径。** 每个应用仓库含 `docs/SPEC.md`（规格）、`docs/ROADSHOW.md`（头显操作 Runbook）、单元/截图测试与 CI；本机三个 QA 目录累计 852 个截图/视频素材并按来源标签归档（来源：`docs/handoff/INTENT_GAPS_20261204.md` Q33）。尚未完成的真机佩戴验收、30 分钟 soak、眼动精度一律在卡片与申报稿中标注【待真机】，不把 JVM 测试或桌面渲染冒充真机结论。

### 2.3 规模与可核验结果（2026-12-04 快照）

| 指标 | 数字 | 来源 |
|---|---|---|
| 自研应用/作品 | 13+ 个自研应用；本包收录 14 张卡片（10 个 12-04 公开新仓作品 + 4 个旗舰仓作品） | `docs/handoff/INTENT_GAPS_20261204.md` 第 37 行；`docs/PUBLISHED_REPOS.md`；`gh repo list Boulea7`（2026-12-04） |
| 新开源仓库 | 10 个，2026-12-04 13:02–13:04（CST）实测 10/10 PUBLIC | `docs/handoff/INTENT_GAPS_20261204.md` Q02；`docs/PUBLISHED_REPOS.md` |
| 看板文档 | 145+ 份文档、四视角评审体系 | `docs/handoff/INTENT_GAPS_20261204.md` 第 37 行 |
| 自动化测试 | 仅 8 款主推应用申报稿登记的测试用例合计 ≥1,177 个（WordSpace 137、FocusSpace 117、GazeRepel 132、Cloudbreath 125、LampLetters 122 JVM+9 Robolectric+61 Python、TraceSpace 185 JVM、MemeMuseum 199、SpatialFiles 160；各仓口径含单元/截图/JS，未统一去重） | `docs/submission/{wordspace,focusspace,gaze-repel,cloudbreath,lamp-letters,tracespace,meme-museum,spatialfiles}-xr.md` 与各仓 README |
| 开源许可 | 本批仓库均带 LICENSE：WordSpace/SpatialFiles/TraceSpace 为 Apache-2.0，其余为 MIT（GitHub API 对部分仓 license 识别为 Other，提交前以仓内 LICENSE 文本为准） | 各仓 `LICENSE`；`docs/research/claude-sweep/pico-contests.md` 待验证 7 |
| 素材资产 | 8 款应用 `store/` 目录齐备 1024 图标、2560×1440 与 1024 海报、3–8 张详情图；QA 目录 852 个截图/视频 | 各仓 `store/`；`docs/handoff/INTENT_GAPS_20261204.md` Q33 |
| 真机证据 | 已有真机/投屏/QA 录屏与只读探针记录；佩戴主旅程与 30 分钟 soak 待 12-05/06 窗口 | `~/Downloads/PICO-XR-QA-2026-12-0{3,4}/`；Q39 |

**一句话叙事（可用于表单/邮件）**：一个独立开发者团队用多 Agent 并行工作流，以 PICO Spatial SDK 6.3.4 与官方 pico-cli 为栈，在约两周内交付 14 个公开仓库、13+ 款空间应用，覆盖学习、专注、呼吸、书信、临摹、文件、解谜、派对、眼动游戏、设备雷达、端侧语音与过山车游戏；全部开源、带千余自动化测试与真实实录素材，并按 PICO Space Program 六维评分体系完成申报级材料。

### 2.4 与官方评审维度的对应

- **创新（25）**：眼动蓄力玩法（GazeRepel）、注视启封+时间锁书信（LampLetters）、MR 三点标定防错位投影（TraceSpace）、对视配对+同意门禁的空间投递（GazeDrop）、端侧离线多模型字幕（HoloVoice）。
- **功能设计（25）**：每款都有完整闭环与真实数据链路（SM-2 调度、SAF/U 盘文件、确定性种子约战、真实局域网协议雷达、端侧 ASR/翻译），无死按钮、无 Demo 占位。
- **界面视觉（15）**：统一白色液态玻璃/Cloud Crystal 语言、原创程序化美术、R1001 三层图标与成套海报；设计令牌与 `docs/design/GLASS_DESIGN_SYSTEM.md` 对齐中。
- **交互体验（15）**：真多窗口协同、眼手/手柄/键盘三通道等价、≥60dp 热区、分级触觉与克制音效、中英双语与无障碍设置。
- **完成度（10）**：千余测试、CI、16KB/R1001 预检、零泄漏扫描；真机 soak 与佩戴验收在 12-05/06 窗口补齐证据。
- **路演表现（10）**：本包第 4 节 178 秒真实实录分镜与第 5 节中英 pitch。
（评分权重来源：`docs/CONTESTS_AND_AWARDS.md` 第二节官方六维表。）

---

## 3. 案例一页卡片（C01–C14）

> 卡片格式统一为：问题 / 做法 / 结果与证据 / 可验证链接 / 证据状态。所有功能数字出自各公开仓库文件与 `docs/submission/` 申报底稿（2026-12-04 只读核对）。GitHub 链接为公开仓库，可直接打开复核；本地证据路径供内部剪辑与验收使用，不随邮件外发。

### C01 空间单词卡 WordSpace（教育学习 · 原生 Spatial）

- **问题**：背单词工具停留在平面列表；间隔重复（SM-2）在空间计算里缺少「在真实书桌上翻卡」的质感，且学习者需要离线、无账号、长时佩戴舒适的方案。
- **做法**：Kotlin Spatial Compose + Spatial SDK 6.3.4 原生应用；随包 2100 张由开源词典 ECDICT（MIT）派生的真实词卡（CET-4 核心 1000、CET-6 核心 800、日常高频 300），含音标/词性/释义，系统离线 TTS 发音；精确实现 SM-2 与 Anki 式四评级、错词本与自动移出；760×470dp 白瓷液态玻璃双面卡绕 Y 轴 320ms 透视翻面，卡后队列预览形成纵深；固定容器 id 的 520×720 统计第二窗与主窗共享状态，评级分布与 126 格学习日历实时同步；手柄/凝视捏合/蓝牙键盘三条等价路径；零权限、无网络、无账号。
- **结果与证据**：137 个单元与截图测试、strict 静态门禁与 CI 全绿；`store/` 含 6 张详情图、1024 图标与 2560×1440 海报；首次发布 main SHA `d1796a22e2ded31cb16ec40abe70f835f8accc2a`（`docs/PUBLISHED_REPOS.md`）；Apache-2.0。
- **可验证链接**：https://github.com/Boulea7/wordspace-xr ；申报底稿 `docs/submission/wordspace-xr.md`；仓库 `README.md`、`docs/SPEC.md`。
- **证据状态**：构建/单测/截图/素材【已核】；凝视+捏合真机验收【待真机】（申报稿如实仅声明 `controller_support`）。

### C02 专注舱 FocusSpace（效率工具 · 原生 Spatial）

- **问题**：番茄钟/白噪音/木鱼等专注工具都是手机平面应用；在 MR 办公与放松场景中，需要一个不打断佩戴、多窗看数据、眼手与手柄键盘等价的空间专注台。
- **做法**：番茄钟（25/5、50/10、1–120 分钟自定义、2/4/6 轮长休，时间戳计时在暂停/后台/恢复下不丢状态）+ 五轨声景混音（雨/林鸟/风为 CC0，白噪/棕噪合成，800ms 淡入淡出）+ 原创暖木电子木鱼（三种合成音色、180ms 回弹、暖金光效粒子、短触觉、2 秒连击）；W1 主台 1120×720、W2 统计窗（四大数字/近 7 日图/月历打卡/最近 20 条）、设置子窗与底部胶囊共享状态流；休息含方块 4-4-4-4、4-7-8、共振呼吸引导；60dp 热区、三档字号、中英双语、减少动效；完全离线、零权限、无收集。
- **结果与证据**：15 个测试类、117 用例全绿；`store/` 7 张详情图与图标/海报；MIT；AI 创作披露 Claude Code + Haiku/Opus 混合（`docs/submission/focusspace-xr.md` 第 5 节）。
- **可验证链接**：https://github.com/Boulea7/focusspace-xr ；底稿 `docs/submission/focusspace-xr.md`；仓库 `docs/ROADSHOW.md`、`docs/SPEC.md`。
- **证据状态**：测试与物料【已核】；真机眼手路径【待真机】。

### C03 眼神退退退 Gaze Repel（休闲游戏 · 原生 Spatial）

- **问题**：眼动交互演示大多只是「注视按钮」，缺少把眼动变成完整玩法、且在眼动不可用（反光/未校准）时仍能完整游玩的解压游戏。
- **做法**：60–90 秒一局的眼手解压游戏：五只原创马卡龙「烦恼团子」（抽象化的加班、未读消息、催更、闹钟、周一例会）成波飘来；注视约 0.6 秒填满蓄力环（120ms 锁定防抖，移开 180ms 衰减不跨目标），捏合或扳机把团子弹飞；3 秒连击、能量大招清屏、三档难度、称号、12 成就、三难度 Top10 榜；排行榜与成就墙是独立 960×720 第二窗；`GR-XXXX-XXXX` 挑战码用确定性种子实现纯离线同波约战，每日挑战按日期派生种子同日同波；1080×1350 分享卡存系统相册；音效按水平位置立体声像；无网络权限、无账号；美术原创、音效全 CC0。
- **结果与证据**：132 个测试全绿；`store/` 5 张详情图、图标与宽幅海报；首次发布 SHA `b4d90ed1aa93b13e1ff565d4a3051bf382922daa`；MIT。
- **可验证链接**：https://github.com/Boulea7/gaze-repel-xr ；底稿 `docs/submission/gaze-repel-xr.md`；核心 `core/ChallengeCode.kt`、`core/DailyChallenge.kt`。
- **证据状态**：玩法逻辑/测试【已核】；Space Pro 眼动锁定精度与纯眼手通关【待真机】，手柄路径为已实现的最稳主路径。

### C04 云息 Cloudbreath（健康放松 · 原生 Spatial）

- **问题**：呼吸练习 App 多为平面动画加倒计时；在空间设备上需要一个「节律本身就是空间物体」的陪伴体验，以及不依赖账号/云的打卡闭环。
- **做法**：原创柔白云团悬浮主窗，缩放与明暗是纯 Kotlin 时间线逐毫秒计算的相位函数，精确呈现 4-7-8（吸 4/屏 7/呼 8，周期 19s）、方块 4-4-4-4（周期 16s）、共振（吸 5.5/呼 5.4，周期 10.9s）三种节律；「睡前放松」8 分钟与「快速重置」6 分钟无语音序列按半开边界自动换节律；独立打卡日历窗 `cloudbreath_journal`（760×980）含四指标、近 7 天趋势、五档月历与最近 20 条，顶部实时伴侣条与主窗跨窗镜像相位；三套 CC0 音景可混音；注视云团捏合/手柄/键盘（Space/1/2/3/C/S/Esc）等价；零权限、无网络、无统计 SDK，数据仅存本机。
- **结果与证据**：125 项测试全绿；`store/` 6 张详情图、图标、海报；本地 HEAD `ece59be049d438b85cf638478e88f02bf7c7ff83` 与 `docs/PUBLISHED_REPOS.md` 登记一致（申报稿记录工作树干净）；MIT。
- **可验证链接**：https://github.com/Boulea7/cloudbreath-xr ；底稿 `docs/submission/cloudbreath-xr.md`；节律参数 `docs/SPEC.md` §4.1。
- **证据状态**：测试与物料【已核】；真机佩戴跟随体验【待真机】。配套原创 180° 故事系列《云鲸》规划在 PICO Story 发布，但以云息在 Vibe Lab 真实在架为导流前提，截至 2026-12-04 无在架回执，对外材料不宣称已上架（来源：`docs/creator/story/README.md` §4）。

### C05 灯下回信 Lamp Letters（文化情感 · 原生 Spatial）

- **问题**：空间计算缺少安静、慢节奏的情感类应用；书信/写作场景在头显里需要暖色书桌氛围、可长时间阅读的排版与「写给未来」的时间锁机制，同时尊重隐私。
- **做法**：暖色台灯书桌主窗，桌面与窗外四季光影由 Compose 渐变程序化绘制，灯亮度与 2200–4000K 色温可调；信匣内置三封已进入公有领域的中文经典书信短片段（附出处与公有领域依据，见仓内 `docs/LETTER_SOURCES.md`）；注视信封约 1 秒进度走满启封（移开约 200ms 回零），捏合/扳机/按钮/Enter 四条路径调用同一 `openLetter(id)` 并一次性去重；信纸在独立竖窗以 OFL 衬线字体 Noto Serif SC 排版（18–34sp、行距 1.5–2.2 可调、滚动记忆），可经系统 SAF 导出 TXT 与 1600×2200 衬线 PNG（免存储权限）；第三窗写信台支持普通信与「写给未来的自己」，到期前封存只显示倒计时，三重防重复提交；三窗共享状态；中英双语、≥60dp 热区、减少透明度/动效；全离线、无账号、无网络权限。
- **结果与证据**：122 个纯 JVM 测试（含固定种子驱动 45 模拟分钟、约 2300 个种子动作的 `SoakSimulationTest`）+ 9 个 Robolectric/Roborazzi 截图测试 + 61 项 Python 工具测试全绿；图标管线 `make_icon.py --check` 与 `vibelab_check.py` 无 FAIL；`store/` 3 张详情图、图标、海报与 `screens/`；代码 MIT，字体 OFL、铃声 CC0（`ASSET_CREDITS.md`）。
- **可验证链接**：https://github.com/Boulea7/lamp-letters-xr ；底稿 `docs/submission/lamp-letters-xr.md`；`README.md` 许可与测试节。
- **证据状态**：状态机/浸泡模拟/截图回归【已核】；真机 30 分钟协议已写好（`docs/SOAK_CHECKLIST.md`），现场执行【待真机】。

### C06 临摹台 TraceSpace（教育/创作 · MR 原生 Spatial）

- **问题**：MR 临摹/墙绘投影品类的通病是对齐不准、标定漂移、重启丢锚、纸面移动后仍显示错位图像——几何错误比没有投影更糟。
- **做法**：离线 MR 投影台：16 张原创矢量线稿或本地图片（SAF/U 盘、系统分享、GazeDrop 收件目录）；用 A4 100mm 校准格（可打印 300dpi PNG）或任意纸张三角做三点标定，构建米制坐标框，半透明线稿按真实尺寸叠到纸面/墙面（法线抬升 1mm 防 z-fight）；透明度 0–100%、大小 25–200%、旋转 ±180°（1° 步进）、五色线稿与边缘增强；标定档案原子写入（tmp→fsync→rename + `.bak` 轮转）跨会话恢复；**纸移超 1mm、锚点移除或三点脱离平面时，叠加 1 秒内隐藏并给出双语原因——几何未验证绝不显示错位图**；W1 图库台 + W2 独立控制台（620×720）+ Mixed MR 舞台共享状态；裸手捏合/手柄/眼动悬停/键盘四通道，纯键盘可走完全流程；仅申请 `SPATIAL_DATA` 平面识别权限，不申请相机权限、不取相机帧；全离线。
- **结果与证据**：185 个 JVM 测试守护核心几何；`store/` 8 张详情图含 `detail-mr-tracing.jpg`；QA 产品评审留存 `描图-真尺寸游标-白纸深纸.png` 与 `描图-游标定量.json`（`~/Downloads/PICO-XR-QA-2026-12-04/产品评审/`）；首次发布 SHA `c9bacca2611ae67a0655a6b2fc714edba097968d`；代码与 16 张线稿 Apache-2.0。
- **可验证链接**：https://github.com/Boulea7/tracespace-xr ；底稿 `docs/submission/tracespace-xr.md`；几何与失效裁决见 `docs/SPEC.md` §5–6。
- **证据状态**：几何/状态机测试与桌面定量 QA【已核】；真机标定精度与纸动裁决【待真机】。

### C07 抽象名画馆·黄团修复师 Meme Museum（文化解谜 · Web 内核 + Spatial 宿主）

- **问题**：艺术/文化内容在 VR 里多是被动参观；需要一个坐姿舒适、低晕动、可完整通关、把公有领域名画变成可玩谜题的作品，且不依赖联网与账号。
- **做法**：原创角色「黄团」把六幅**公有领域经典名画**（应用内为原创重绘/风格化呈现）涂鸦成现场；玩家在环形 3D 画廊选站（固定坐姿视点：眼高 1.50 米、画前 2.4 米、传送淡入、无强制镜头运动），用三类谜题修复画作：找躲藏黄团（悬停 600ms 进度环或点击）、按编号点亮光序、碎片拖入槽位自动吸附（含完整键盘-only 协议）；每幅颁发含作者/年份/星级/用时的证书，六幅集齐解锁 18/18 星终章分享卡；技术上以零依赖 ES Modules + three.js r174 为核心，装入 PICO Spatial Compose 平面面板 WebView，经 WebViewAssetLoader 离线加载、不申请联网权限；四方法安全桥对接私有存档、系统语言与手柄震动；中英双语、全键盘通关、支持文字缩放。
- **结果与证据**：199 个自动化测试全绿；`store/` 7 张详情图、图标与海报均为原创素材与真实截图；桌面浏览器打开仓库 `web/` 即可完整试玩（`README.md` 本地运行节）；首次发布 SHA `37cbcabb4f8d4e5637861478a6624b16828b5449`；MIT。
- **可验证链接**：https://github.com/Boulea7/meme-museum-xr ；底稿 `docs/submission/meme-museum-xr.md`；设计真相源 `docs/GDD.md`。
- **证据状态**：Web 玩法与测试【已核】；头显 WebView 宿主与手柄震动真机复核【待真机】。IP 口径：仅用公有领域画作与原创角色，不含任何第三方游戏/影视 IP。

### C08 空间文件柜 SpatialFiles（生产力工具 · 原生 Spatial）

- **问题**：头显里的文件管理常是手机管理器拉伸的单块 2D 面板；本地文件夹、U 盘与跨应用投递缺少空间化的双窗工作流，且权限与传输状态不透明。
- **做法**：W1 文件柜主窗（来源导航、目录树、搜索排序、增删改查）与 W2 独立预览/传输窗在共享空间同屏；经系统 SAF 授权用户文件夹并 `takePersistableUriPermission` 持久化、写入 `sources.json`，重启自动恢复；U 盘经系统卷提供方访问；约定 GazeDrop 收件目录并通过系统分享 Intent 把图片/PDF/ZIP/文本直达预览；复制移动走排队/进行/完成/失败/取消五态队列；图片支持双手捏合缩放 0.5–4×；PDF 用 `PdfRenderer` 逐页渲染，ZIP 显示真实目录树、中文 GBK 回退、拒绝 `..` 路径穿越、加密 ZIP 明确提示；60dp 热区、三档字号、中英双语；v1.0 不声明网络权限、无账号无统计无广告。
- **结果与证据**：160 个自动化测试；`store/` 4 张详情图、图标、海报与 `screens/`；首次发布 SHA `13764918f2a07ffb6e70b6f10f5988e24a01cbbb`；Apache-2.0。
- **可验证链接**：https://github.com/Boulea7/spatialfiles-xr ；底稿 `docs/submission/spatialfiles-xr.md`；`core/zip/ZipTreeBuilder.kt`、`core/zip/ZipNameCodec.kt`。
- **证据状态**：文件链路单测与渲染【已核】；SAF/U 盘真机读写与 GazeDrop 联调【待真机】。

### C09 激光派对 Laser Party（本地多人 MR 派对 · WebXR + Go 中继 + 手机 PWA）

- **问题**：VR 派对游戏通常要求每位参与者都有头显/手柄；家庭聚会需要「一人戴头显、其他人用手机零安装加入」的低门槛多人体验。
- **做法**：头显端是权威游戏主机：原生 ESM + vendored three.js r174（无打包器、无网络资源），WebXR immersive-ar 在前方约 2m 固定激光平面生成程序化激光网格，不支持时回退 immersive-vr 影棚与桌面鼠标键盘；16 种激光图案 P01–P16（横扫、闸门、风扇、合拢墙、随机雨、交错网格、移动安全窗、脉冲栅栏、螺旋、双摆、对角斜切、收缩圆环、波浪队列、十字追光、棋盘闪烁、移动安全格网阵），每种都经时间展开可达性（fairness）校验保证存在可躲避路径；三难度 60/75/90 秒；朋友用手机扫码打开零安装 PWA，成为「激光操作员」（触发图案/横扫/翻转/慢动作）或计分板/弹幕观众；Go 单二进制中继提供静态服务 + WebSocket 房间转发 + QR；4 位房间码（去除易混字符）+ 一次性房间令牌 + 成员 token；热座轮换、连击计分与回合总结卡；CC0 音效、中英双语、坐姿手臂范围变体。
- **结果与证据**：仓库 10 个提交、MIT；零依赖 Node 测试与 Go 测试；`docs/GDD.md` 为设计真相源，`web/audio/CREDITS.json` 逐曲登记 CC0 来源；GitHub 仓库 2026-12-04 公开（`gh repo list` 实测 PUBLIC）。
- **可验证链接**：https://github.com/Boulea7/laser-party-xr ；快速开始见仓库 `README.md`（`cd relay && go build` 后本机试玩）。
- **证据状态**：逻辑/可达性校验与桌面试玩【已核】；MR 激光平面真机躲避与手机同场联机【待真机】。

### C10 VibeLab Starter 你好，空间（开发者模板/质量基线 · 开源工具）

- **问题**：新开发者从 Spatial SDK 样板走到符合 Vibe Lab 云打包、`PXRC-Package-R1001` 图标、素材规格与 CI 的可提交应用，红线多、重复劳动多。
- **做法**：从团队已验证的 `pico-space-pro-kit/examples/spatial-compose-kotlin` 抽取并模板化的最小高质量工程：白色液态玻璃主窗 + 独立第二窗 `HelloSpaceCompanion`（共享 `HelloStarterController` 实时计数）、中英默认切换、减少透明度持久化、60dp 热区/16dp 间距/24dp 破坏性间距 token；内置 `vibelab.yaml`、`tools/make_icon.py`（一张 1024 PNG 产出上传 JPG + R1001 三层 PNG + SDF 深度掩码并校验内切圆 alpha=255）、`tools/make_poster.py`、`tools/rename_package.py`、`tools/vibelab_check.py` 规则校验器与 `.github/workflows/ci.yml`（JDK17 + assembleRelease + 校验 + APK 产物）；机器可读规则 `tools/vibelab_rules.json`（证据基准 2026-12-04）；README 给出 Fork 后 5 分钟到提交的路径。
- **结果与证据**：12 个提交、MIT；本批 C01–C08 均以该模板/检查器为工程基线，各申报稿多次引用 `vibelab_check.py` 无 FAIL；仓库公开。
- **可验证链接**：https://github.com/Boulea7/vibelab-starter ；规则依据为 `vibelab-starter` 仓内 `docs/VIBELAB_RULES.md`（https://github.com/Boulea7/vibelab-starter/blob/main/docs/VIBELAB_RULES.md ）；看板侧说明见本仓 `docs/DISTRIBUTION_AND_STORE.md` 第五节。
- **证据状态**：模板构建与校验器【已核】；平台规则当期口径提交前需按官方表单复核（模板文档第 10 节自述）。

### C11 GazeDrop XR（空间投递 + Agent 上下文 · 原生 Spatial + Go 桥）

- **问题**：头显与电脑/其他头显之间传文件、把 AI Agent 的上下文胶囊递交给对方会话，缺少利用眼动/空间确认的安全通道；普通分享没有「接收方同意门禁」，Agent 操作更缺授权边界。
- **做法**：1.0 秒对视锁定触发 X25519 ECDH 握手，同屏显示 4 符号赛博印记供双端核对；捏合投送局域网高速文件/截图或脱敏 `.agctx.json` Agent 上下文胶囊；接收端浮出 `+40dp Z` 全息同意门禁，经明确批准后直派对方 Claude Code / Codex / Antigravity 会话；独立 `GazeDropCapsuleWindow` 副窗做 Diff 与文件对比；Go `gazedropd` 桥（:9499）与 `gazedrop mcp`；R1001 三层图标与六件投稿物料齐备（1024 JPG 图标约 100KB、2560×1440 海报约 357KB 等，均远低于体积上限并移除 EXIF）。
- **结果与证据**：公开仓 MIT（GitHub 创建 2026-12-03，`gh repo list` 实测）；14 个提交、已有 verified/评审 APK；QA `SpaceProgram/` 目录留存 GazeDrop 评审移交包、云端签名前 APK、`投稿素材/详情视频-发送与确认保存-1080p.mp4` 与海报/图标全套；`/tmp/claude-takeover/pr-media/Boulea7_gazedrop-xr_1` 有 PR 媒体包。
- **可验证链接**：https://github.com/Boulea7/gazedrop-xr ；赛事移交草稿 `~/Downloads/PICO-XR-QA-2026-12-04/SpaceProgram/参赛报名与交件草稿.md`（本机内部路径）。
- **证据状态**：构建与物料【已核】；双机真实印记一致、眼动锁定精度与批准派发回执【待真机】。对外片只使用原创「现实物体扫描档案卡」表述；仓库历史中第三方 IP 词残留正在按 `docs/handoff/INTENT_GAPS_20261204.md` 冲突 5 与 Q27 清理，发布前过零泄漏/IP 扫描。

### C12 NetSight MR（真实局域网设备雷达 · 原生 Spatial + WebSpatial + Go）

- **问题**：智能家居与网络设备在空间里没有统一的可视化与控制层；同类「黑客视野」演示普遍使用假数据，无法连接真实设备。
- **做法**：真实双向 mDNS + SSDP + ONVIF WS-Discovery + BSD ARP/OUI 局域网设备雷达；协议适配器覆盖 Home Assistant、Matter、米家 miIO、LG/Samsung/Chromecast/AirPlay、macOS/DDC-CI、SSH/ADB/WoL；AGSL 光学准星与动态贝塞尔连线把设备拉出独立 `NetSightVideoStream` 实时视频副窗；高危控制配 1.5 秒长按确认环；内置 1-Tap 回环自动配对与四阶段真设备引导；Kotlin Spatial Compose + WebSpatial 2.0 + Go `netdeck-bridge`。
- **结果与证据**：公开仓 MIT（GitHub 创建 2026-12-02 20:15 UTC）；15 个提交、已有 release/debug APK；QA 产品评审留存 `NetSight头显网络/`、`NetSight小窗/`、`NetSight日用.md` 与 `GazeDrop-原生配对语义.json` 等证据；PR 媒体包 2.5MB。
- **可验证链接**：https://github.com/Boulea7/netsight-mr ；协议调研 `docs/research/claude-sweep/netsight-protocols.md`；定位文档 `docs/handoff/NETSIGHT_DIRECTION.md`。
- **证据状态**：协议栈与本机只读探针【已核】；真实 RTSP/ONVIF 视频副窗、手柄射线锁定与 30 分钟长连接 soak【待真机】；参赛版需配 Sim/Demo 数据源以保证无设备评审 10 秒跑通（`docs/research/claude-sweep/pico-contests.md` 点子 1）。

### C13 HoloVoice XR（端侧离线实时字幕/翻译 · 原生 Spatial + 端侧模型）

- **问题**：头显会议与跨语言场景依赖云端语音，存在隐私与网络门槛；字幕缺少空间锚定，长时间佩戴时字幕漂移影响阅读。
- **做法**：100% 端侧纯离线语音栈：采用修复 Snapdragon 8 Elite（SM8850P）Android 16 `SIGILL` 的 `sherpa-onnx-static-link-onnxruntime-2.0.3.aar`，端侧跑通 ten-vad + `x-asr-480ms` + SenseVoiceSmall + 3dspeaker CAM++（192 维声纹）+ GMS-Free HY-MT1.5-1.8B 实时双语翻译；胸上颅骨锚定防抖 + One-Euro 滤波，结合 SpatialML 人脸/嘴部 `jawOpen` 与 VAD 锁定，Gaze-Pin WorldAnchor/环形座位图兜底；独立 `HoloVoiceTranscriptWindow` 转写副窗满足多窗口；可联动 Mac 算力与免安装手机伴侣麦（QR）。
- **结果与证据**：公开仓 MIT（GitHub 创建 2026-12-02 20:09 UTC）；14 个提交、有 release/debug APK 与 companion 产物；PR 媒体包 37MB；QA `产品评审/` 目录留存 `HoloVoice-日用/`、`HoloVoice-原生导出/`、`HoloVoice正式部署.md`；离线基准见 `docs/SM8850P_OFFLINE_BENCHMARKS.md`。
- **可验证链接**：https://github.com/Boulea7/holovoice-xr ；定位与验收见 `docs/CONTESTS_AND_AWARDS.md` 第五节。
- **证据状态**：模型集成与基准文档【已核】；离线模型推送到头显 UFS、≥2.5s「ME」声纹注册、麦克风权限闭环与真实双端会议音频签收【待真机】（Q39 受控飞书会议）。无障碍/听障叙事对应历届 PICO 获奖母题（SignEcho、Simon Signs，来源 `docs/research/claude-sweep/pico-contests.md` 第三节）。

### C14 潮汐邮路 Neon Coaster XR（空间过山车游戏 · Three.js/WebXR + 薄 Android 壳）

- **问题**：需要一个视觉卖相最强、能在案例片前 15 秒抓住注意力的作品，验证 Agent 工作流在游戏/视频资产上的产出上限；同时探索 WebXR 经 PICO CLI/Vibe Lab hybrid 分发的路径。
- **做法**：原创 Three.js r174 过山车「潮汐邮路」：三条路线、MR 座舱、对象池与计分、舒适化设计；`vibelab.yaml` 标记 `tech_stack: webxr_android_hybrid`；已有 1920×1080 showcase MP4；QA 留存完整乘坐与实游精剪（`~/Downloads/PICO-XR-QA-2026-12-04/三屏与空间研究/过山车实测/潮汐邮路-完整乘坐.mp4`、`潮汐邮路-实游精剪.mp4`）、投递交互录屏（`Neon-Coaster-Tidepost/tidepost-gameplay.mp4`、`Neon-Coaster-Dispatch/Tidepost-dock-exchange.mp4`）；`四作试玩片段.json` 以 SHA-256 登记了含本片在内的 26.6 秒合辑参数（1280×720、24fps、AAC）。
- **结果与证据**：公开仓 MIT（GitHub 创建 2026-12-03 05:08 UTC）；15 个提交、已有 debug APK 与 `vibelab.yaml`；PR 媒体包 45MB；桌面浏览器真实试玩片段经 QA JSON 登记。
- **可验证链接**：https://github.com/Boulea7/neon-coaster-xr ；PR 渲染帧 `/tmp/claude-takeover/pr-media/Boulea7_neon-coaster-xr_1`（本机）。
- **证据状态**：Web 实机浏览器录屏与构建【已核】；头显内三路线双目帧率与佩戴舒适验收【待真机】。赛道口径：按 Space Program 规则 PDF，纯 WebXR 形态未明文列入三条 SDK 赛道，能否参评需官方社群书面确认（`docs/research/claude-sweep/pico-contests.md` 待验证 3）；本包将其作为「Agent 生产力与视频叙事」案例，不主张其赛事赛道归属。对外物料使用原创「潮汐邮路/Neon Coaster」命名，发布前完成历史内部标识残留清理（INTENT_GAPS 冲突 5）。

---

## 4. 案例片分镜（总时长 178 秒 ≤ 180 秒）

> 用途：PICO 官方 good case 案例片 + 可改写为 Space Program <3 分钟实录与开箱活动 ≥3 分钟主片的素材母版。制作纪律：真实运行画面为主（实机投屏/PDC 录屏、模拟器、仓库测试渲染与桌面浏览器实录），**不用纯 AI 概念片冒充演示**（官方 Devpost 规则明文要求）；配音 + 中英字幕；所有画面过脱敏 contact sheet（无序列号、IP、Wi-Fi 名、真实通知/对话、密钥、内部路径与同事信息）。成片用 `ffprobe` 核验时长 ≤180s、分辨率与音轨后再投递。

### 4.1 分镜表

| # | 时间码 | 时长 | 画面与镜头 | 旁白/字幕要点（中文） | 素材来源（本机路径/仓库） |
|:-:|---|---:|---|---|---|
| 1 | 00:00–00:07 | 7s | 黑场起，白色液态玻璃空间窗口逐一点亮，10 个应用图标/海报快闪成矩阵；定格主标题「两周 · 14 个空间应用 · 一个 Agent 生产线」 | 「PICO Space Pro 发布后的两周，我们用 AI Agent 和 Spatial SDK，把想法变成了 14 个开源空间应用。」 | 各仓 `store/icon-1024.jpg`、`poster-2560x1440.jpg`；标题卡原创生成 |
| 2 | 00:07–00:18 | 11s | 六连高光快切：WordSpace 卡片翻面、FocusSpace 木鱼敲击粒子、GazeRepel 团子被弹飞、Cloudbreath 云团缩放、LampLetters 信封启封、TraceSpace 线稿投影到纸面 | 每切一屏左下角出应用名与一句能力（翻卡背词／敲木鱼专注／注视退退退／呼吸云团／未来信／MR 临摹） | 各仓 `store/detail-*.jpg` 与 Roborazzi 截图；QA `产品评审/描图-真尺寸游标-白纸深纸.png`；动态段用仓库截图测试录屏或补录 |
| 3 | 00:18–00:30 | 12s | 痛点对比：平面手机列表/单块悬浮窗画面 → 切到 PICO 开发者生态时间线（pico-cli 版本轴、Space Program 日历、发布会自然语言演示回放卡片） | 「空间计算不该是把手机页塞进一块悬浮框。2026 年 11 月底，PICO 的 CLI、Spatial SDK 6.3.4 与 Space Program 同时就位。」 | `docs/research/claude-sweep/DELTA_20261204_PM.md` §2.1 事实卡；开发者博客回放索引 https://developer-cn.picoxr.com/blog/ （不引用会过期的签名 CDN 链接） |
| 4 | 00:30–00:48 | 18s | 工作流实拍/屏录：多 Agent 并行任务面板（脱敏）→ 终端 `pico-cli`/Gradle 构建滚动 → Spatial Compose 代码与 `vibelab.yaml` → CI 绿勾与测试计数跳动到 1,177+ | 「Claude Code 多 Agent 并行：轻量模型大扇出、强模型终审；目标栈是 Kotlin Spatial Compose 6.3.4 与官方 pico-cli；每款应用都有百级自动化测试。」 | 各仓 `.github/workflows/ci.yml`；本地可复跑 `./gradlew testDebugUnitTest` 录屏；测试数字出处 `docs/submission/*.md` |
| 5 | 00:48–01:00 | 12s | 底座展示：`spacepro doctor`、`spatial-lint` 规则输出（R1001/16KB）、MCP 工具列表、kit 文档墙与 GitHub 仓页 | 「我们把踩坑沉淀成开源套件 pico-space-pro-kit：CLI、MCP、30 条空间 lint 规则和 145 份文档，十个新仓共用同一套模板与门禁。」 | https://github.com/Boulea7/pico-space-pro-kit ；`docs/DISTRIBUTION_AND_STORE.md`；终端命令实拍 |
| 6 | 01:00–01:13 | 13s | WordSpace 完整闭环：选词库 → 卡片 3D 翻面 → 四评级（按钮显示下次间隔）→ 第二统计窗数字与日历同步 | 「2100 张离线词卡加 SM-2 间隔复习；双面玻璃卡真实翻面，统计看板是第二个空间窗口；零权限、全离线、Apache-2.0。」 | `wordspace-xr` 仓库 Roborazzi/截图测试素材；真机补拍（12-05/06 窗口） |
| 7 | 01:13–01:26 | 13s | GazeRepel 核心钩子：视线蓄力环填满 → 捏合弹飞团子 → 连击横幅/大招 → 排行榜第二窗 | 「盯住烦恼团子 0.6 秒，捏合把它退退退；眼动、手柄、键盘三条路等价，没有眼动也能完整通关；挑战码还能离线同波约战。」 | `gaze-repel-xr` 渲染/测试素材；QA 产品评审 `游戏录图/`；真机眼动补拍 |
| 8 | 01:26–01:38 | 12s | 双案例紧凑段：LampLetters 注视信封进度环→独立竖窗衬线信纸；TraceSpace 三点标定→线稿按真实尺寸落纸→纸动后叠加隐藏提示 | 「灯下回信：注视一秒启封，写给未来的自己。临摹台：三点标定把线稿按毫米投到纸面，几何不验证就绝不显示错位图。」 | `lamp-letters-xr/store/`、`screens/`；`tracespace-xr/store/detail-mr-tracing.jpg`；QA `描图-游标定量.json` 对应录屏 |
| 9 | 01:38–01:51 | 13s | GazeDrop 实录：双端对视 → 四符号印记同屏 → 全息同意门禁 → 发送进度与确认保存（用现成 1080p 详情视频） | 「GazeDrop：对视锁定、密钥握手、四符号核对，接收方明确同意后，文件和 Agent 上下文胶囊才会送达。」 | `~/Downloads/PICO-XR-QA-2026-12-04/SpaceProgram/投稿素材/详情视频-发送与确认保存-1080p.mp4`；`GazeDrop-Progress/传送进度实录.mp4` |
| 10 | 01:51–02:02 | 11s | NetSight 雷达：真实设备图标与贝塞尔连线拉出视频副窗；HoloVoice：发言人下方浮现实时双语字幕与独立转写窗 | 「NetSight 用真实局域网协议画出设备雷达；HoloVoice 在端侧离线跑 ASR、声纹与双语翻译，字幕锚定在说话人胸前。」 | QA `NetSight小窗/`、`NetSight头显网络/`；`HoloVoice-日用/`、`HoloVoice-原生导出/`；pr-media 两仓目录 |
| 11 | 02:02–02:13 | 11s | Neon Coaster 过山车实游精剪（轨道俯冲/MR 座舱）→ Laser Party：头显激光墙 + 手机扫码 PWA 操作员画面分屏 | 「潮汐邮路用 Three.js 跑出 90fps 空间过山车；激光派对让一个人戴头显、全家手机扫码当操作员。」 | `三屏与空间研究/过山车实测/潮汐邮路-实游精剪.mp4`；`Neon-Coaster-Tidepost/`；`laser-party-xr/web` 桌面录屏 |
| 12 | 02:13–02:25 | 12s | 证据墙动效：10 个 GitHub 仓 PUBLIC 列表与 MIT/Apache 标识、测试计数、海报 contact sheet、零泄漏扫描 0 命中、QA 素材计数 852 | 「每个仓库公开源码与许可证，千余自动化测试、CI 与脱敏扫描可复现；852 个真机与 QA 素材构成证据链。」 | `docs/PUBLISHED_REPOS.md`；`gh repo list` 录屏；各仓 `store/` contact sheet；`docs/handoff/INTENT_GAPS_20261204.md` |
| 13 | 02:25–02:35 | 10s | 一条命令复现：终端 `git clone` → `./gradlew :app:assembleDebug`（或 Fork vibelab-starter 五分钟路径）→ APK 安装到模拟器/头显 | 「一条命令克隆、构建、跑测试；模板仓五分钟生成可提交 Vibe Lab 的空间应用。」 | 各仓 README 快速开始；`vibelab-starter` README「5 分钟路径」；命令实拍 |
| 14 | 02:35–02:45 | 10s | 真机多窗同屏（待 12-05/06 窗口补拍）：Shared Space 中 WordSpace 主窗+统计窗、GazeRepel 榜单窗同屏，佩戴者捏合操作；收尾切团队/工作台空镜（不含可识别人脸与内部信息） | 「真机佩戴、30 分钟长测与多窗同屏验收正在进行；我们愿意把完整证据与复现环境提供给 PICO 团队。」 | Q39 真机专场产出（`docs/handoff/INTENT_GAPS_20261204.md` Q39）；补拍清单见 4.2 |
| 15 | 02:45–02:58 | 13s | 尾卡：14 个仓库 URL 矩阵 + 二维码（指向 GitHub 组织页）+ `{{发行主体}}` + `{{联系邮箱}}` + 「PICO Space Program 2026 · 优秀案例自荐」；最后 2 秒定格 | 「两周很短，但空间计算的开发范式已经变了。期待与 PICO 一起，让更多人用 Agent 做出自己的空间应用。」 | 尾卡模板；占位符发送前替换；二维码指向 https://github.com/Boulea7 |

### 4.2 待补拍/待制作清单（剪辑前）

1. 12-05/06 真机窗口补拍：多窗同屏、WordSpace 翻面与统计同步、GazeRepel 眼动蓄力、TraceSpace 三点标定与纸动隐藏、30 分钟 soak 延时（Q39 脚本）。
2. 终端实拍：`spacepro doctor`、`spatial-lint`、`./gradlew testDebugUnitTest` 全绿、`gh repo list Boulea7` 公开仓列表、zero-leak 扫描。
3. 配音：中文男声/女声其一，语速平稳；英文字幕版另配英文旁白或纯英字幕（邮件英文稿配套）。音乐只用 CC0/原创，音量低于旁白。
4. 输出两版：主片 178s（1920×1080，H.264 + AAC，≤180s）；竖切 4 条 15–30s 钩子（WordSpace 翻卡、GazeRepel 眼动、GazeDrop 印记门禁、Neon 过山车）供 B 站/抖音/小红书/视频号与 BBS 活动使用；竖切发布须遵守开箱活动排他条款与首发顺序（来源：`docs/research/claude-sweep/DELTA_20261204_PM.md` §2.3 行动 4）。
5. 成片与工程文件登记 SHA-256/时长/采集方式/隐私状态（对接 Q31 视频台账门禁），过零泄漏扫描；Q31 规划的 `tools/media-registry.py` 与 `scripts/release-media-check.sh` 截至 2026-12-04 尚未在仓内建立，剪辑成片前须先补齐并实跑该门禁【待核】。

---

## 5. 投递邮件正文草稿（中英）

> 使用说明：以下两版为可直接粘贴的草稿，**发送前必须**：① 替换全部 `{{...}}` 占位符；② 按第 1.1 节确定实际渠道与收件地址（专用 good case 邮箱未公开证实，主投渠道 1 表单 + 渠道 2 工单；若走渠道 6 视频激励邮箱，先回源确认其当期收件口径）；③ 完成第 6 节合规闸门并取得用户明确授权；④ 附件/链接准备：本包导出 PDF、178 秒案例片（上传至可公开访问的视频页或表单允许的附件）、GitHub 组织页、各案例仓库链接。邮件中不写任何雇主关系、内部信息与个人敏感字段。

### 5.1 中文版（主投开发者关系/合作伙伴渠道）

**收件人**：`{{PICO 官方案例/开发者关系收件地址（投递前经 https://developer-cn.picoxr.com/distribute/ 合作伙伴表单或支持工单确认）}}`
**抄送**：`{{联系邮箱}}`
**主题**：【优秀案例自荐】约两周用 Agent + PICO Spatial SDK 交付 14 个开源空间应用——{{发行主体}} Good Case 包与 178 秒实录片

正文：

> PICO 开发者关系团队，您好：
>
> 我们是独立 XR 开发团队 {{发行主体}}。PICO Space Pro 与 PICO OS 6 发布前后，我们以 AI Agent（Claude Code 多 Agent 并行工作流）为主要生产力、以 PICO Spatial SDK 6.3.4（Kotlin Spatial Compose）与官方 `@picoxr/pico-cli` 为目标工具链，在约两周的冲刺中交付了 14 个公开仓库、13 款以上可运行的 PICO 空间应用，其中 8 款为原生 Kotlin Spatial Compose 应用，全部以 MIT/Apache-2.0 开源，配套 1,170 个以上自动化测试、CI 与脱敏扫描。
>
> 这批作品覆盖真实场景：空间背词（WordSpace，2100 张离线词卡 + SM-2 + 双窗统计）、空间专注（FocusSpace，番茄钟/五轨音景/电子木鱼）、眼动解压游戏（Gaze Repel，注视蓄力 + 确定性种子离线约战）、离线呼吸练习（Cloudbreath）、空间写信与未来时间锁（Lamp Letters）、MR 三点标定临摹投影（TraceSpace，几何失效即隐藏错位图）、公有领域名画解谜（Meme Museum）、双窗文件柜（SpatialFiles）、手机扫码同场的 MR 派对（Laser Party）、对视配对与同意门禁的空间投递（GazeDrop）、真实局域网协议设备雷达（NetSight MR）、端侧离线双语字幕（HoloVoice XR）与 Three.js 空间过山车（Neon Coaster）。
>
> 我们认为这组案例与 PICO 官方「Use AI to develop spatial apps」的方向高度同构：Agent 负责大规模并行实现，人负责产品决策与真机验收；自研开源套件 pico-space-pro-kit（`spacepro` CLI + MCP + 30 条 spatial-lint 规则 + 145 份文档）把多窗口、R1001 图标、16KB 对齐、零泄漏等工程红线变成可复用门禁；每款应用都满足多窗口协同、眼手/手柄/键盘三通道等价、中英双语与离线隐私设计。
>
> 随信附上：① 优秀案例投递包（含渠道说明、14 张一页案例卡片、178 秒真实实录片分镜与证据索引）；② 案例片链接：`{{案例片链接}}`（真实运行画面，非概念片）；③ GitHub 组织页 https://github.com/Boulea7 （各仓库含源码、LICENSE、测试与构建说明，可按 README 一条命令复现）；④ 我们已按 PICO Space Program 2026 规则准备参赛材料，可在 2026-12-19 截止前提交。
>
> 想请教：PICO 官方「优秀案例/开发者故事」的收录与联合传播流程、提交要求与联系人是什么？我们可以配合提供真机演示、补充采访、高清素材与复现环境；也欢迎团队在 12 月线下真机调试或 12-26 北京决赛路演期间当面交流。
>
> 所有材料均为原创、许可清晰，不含第三方游戏/影视 IP 素材与任何用户隐私数据。期待回复。
>
> 此致
> 敬礼
>
> {{发行主体}}
> 联系人：{{联系人}}
> 邮箱：{{联系邮箱}}
> 电话（可选）：{{联系电话}}
> 隐私政策：{{隐私政策网址}}

**渠道适配备注**：走合作伙伴表单时，正文可压缩为 300 字版（保留：团队定位、两周/14 仓/13+ 应用/开源/测试数、案例片与 GitHub 链接、诉求）；走工单时标题用「【案例自荐】Agent+Spatial SDK 两周 14 个开源空间应用，请转开发者关系」，正文同上并在工单中登记回执号。

### 5.2 English version (for developer relations / global community channel)

**To**: `{{PICO official case / developer-relations address — confirm via https://developer.picoxr.com/ or the partner form at https://developer-cn.picoxr.com/distribute/ before sending}}`
**Cc**: `{{contact-email}}`
**Subject**: [Good Case Pitch] 14 Open-Source PICO Spatial Apps in ~Two Weeks with Agentic Workflow + Spatial SDK 6.3.4 — {{Entity}} Case Pack & 178s Real-Capture Film

Body:

> Dear PICO Developer Relations Team,
>
> We are {{Entity}}, an independent XR development team. Around the launch of PICO Space Pro and PICO OS 6, we built with AI coding agents (a parallel Claude Code multi-agent workflow) as the primary production force, targeting the native PICO Spatial SDK 6.3.4 (Kotlin Spatial Compose) and the official `@picoxr/pico-cli` toolchain. In a roughly two-week sprint we shipped 14 public repositories and 13+ runnable PICO spatial apps — eight of them native Kotlin Spatial Compose applications — all open-sourced under MIT/Apache-2.0, backed by 1,170+ automated tests, CI and leak scans.
>
> The portfolio covers real use cases: an offline spaced-repetition vocabulary app with 2,100 cards and dual synchronized windows (WordSpace); a spatial focus desk with pomodoro, five-track soundscapes and a procedural wooden fish (FocusSpace); a gaze-driven stress-relief game with ~0.6s dwell charging and deterministic-seed offline challenge codes (Gaze Repel); a fully offline breathing companion with phase-accurate rhythms (Cloudbreath); a spatial letter-writing app with gaze-to-open envelopes and future-letter time locks (Lamp Letters); an MR tracing projector with three-point metric calibration that hides the overlay the moment geometry is unverified (TraceSpace); a seated puzzle game restoring six public-domain masterpieces with original characters (Meme Museum); a dual-window file cabinet with SAF/USB/GazeDrop links and a five-state transfer queue (SpatialFiles); a local-party MR game where one player wears the headset and friends join via a zero-install phone PWA as laser operators (Laser Party); a gaze-paired, consent-gated LAN file and agent-context drop (GazeDrop); a real-protocol LAN device radar with live video sub-windows (NetSight MR); a 100% on-device offline bilingual caption/translation stack with speaker voiceprints (HoloVoice XR); and a Three.js spatial coaster (Neon Coaster).
>
> We believe this body of work is a concrete answer to PICO's "Use AI to develop spatial apps" direction: agents handle parallel implementation at scale while humans own product decisions and device acceptance. Our open-source kit `pico-space-pro-kit` (`spacepro` CLI, stdio MCP, ~30 `spatial-lint` rules including R1001 icon opacity and 16 KB ELF alignment, plus 145+ docs) turns multi-window, packaging and privacy red lines into reusable gates; every app ships with true multi-window coordination, equivalent gaze-pinch / 6DoF-controller / keyboard paths, bilingual UI and offline-first privacy.
>
> Attached/linked: (1) the full Good Case pack with channel notes, 14 one-page case cards and an evidence index; (2) the 178-second film of real runtime captures (not a concept video): `{{case-film-url}}`; (3) our GitHub organization https://github.com/Boulea7 — every repository contains source, LICENSE, tests and build instructions and can be reproduced from the README with one command; (4) we have also prepared PICO Space Program 2026 submission materials ahead of the 2026-12-19 deadline.
>
> We would like to learn the official process and requirements for PICO "Good Cases / developer stories" and any co-promotion program. We are happy to provide a live device demo, an interview, high-resolution assets and a reproducible environment, and we can meet the team during the December on-device testing sessions or the 2026-12-26 Beijing finals.
>
> All materials are original with clear licensing and contain no third-party game/film IP assets or user private data. We look forward to your reply.
>
> Best regards,
> {{Contact Name}}
> {{Entity}}
> Email: {{contact-email}}
> Privacy policy: {{privacy-policy-url}}

**Notes for the English send**: the global Devpost "Build with AI" track has mainland-China eligibility and COI restrictions for cash prizes (source: `docs/research/claude-sweep/pico-contests.md` §2); this good-case pitch is a non-award showcase and must not imply any employment or affiliation with PICO/ByteDance. If the recipient channel is the overseas community (https://community.picoxr.com/), post the English case thread first and link it from the email.

---

## 6. 投递前闸门与核对清单（内部，不随邮件外发）

### 6.1 硬闸门（未完成不得发送）

1. **合规口径**：投递主体若与 PICO/字节或其关联方存在雇佣/关联关系，须先取得雇主合规/HR 对「以个人/团队名义对外投递优秀案例、公开传播」的书面口径；本包全文不含雇佣关系表述，对外身份为独立开发者团队 `{{发行主体}}`（依据：`docs/CONTEST_LEDGER.md` §2；`docs/handoff/INTENT_GAPS_20261204.md` 第三节 A.1；`docs/MONETIZATION_PLAN.md` 第 330 行）。
2. **发送授权**：渠道表单提交、工单、BBS 发帖、邮件发送均为外部写操作，由用户本人执行或逐项明确授权后执行；本任务只成稿，不发送（Q09 验收口径）。
3. **占位符替换**：`{{发行主体}}`、`{{联系人}}`、`{{联系邮箱}}`、`{{联系电话}}`（可选）、`{{案例片链接}}`、`{{隐私政策网址}}`、`{{PICO 官方案例/开发者关系收件地址…}}` 全部替换或删除；公开文档不得残留 `{{...}}`（参照 `docs/creator/story/README.md` 第 49 行发布清单）。
4. **事实复核（发送当天）**：各仓最新 Commit/SHA 与提交包对应（`docs/PUBLISHED_REPOS.md` 注）；GitHub LICENSE 识别与仓内 LICENSE 文本一致；测试数复跑；案例片 `ffprobe` 时长 ≤180s；链接全部 HTTP 可达；BBS/表单当期规则复核。
5. **脱敏与 IP 终检**：成片与 contact sheet 过 `scripts/zero-leak-audit.sh` 与人工审查（序列号脱敏如 `PB3110****` 式、无 RFC1918/Tailscale IP、无 Token/Cookie、无内部域名、无真实对话/通知、无 Wi-Fi 名）；全仓 grep 第三方游戏/影视 IP 专名与旧品牌残留（INTENT_GAPS 冲突 5、Q27；`docs/IP_RENAME_MAP.md`、`docs/ASSET_LICENSE_POLICY.md`）。
6. **证据补拍**：第 4.2 节真机镜头在 12-05/06 窗口补齐后，把分镜表中【待真机】项替换为真实素材；若投递时间早于真机窗口，邮件与卡片只陈述已核证据，不宣称未完成的真机验收。

### 6.2 建议投递顺序

1. 先备齐案例片母版与本包 PDF（含卡片与证据索引），过终检；
2. 渠道 1 合作伙伴表单提交（主），截图留存提交回执；
3. 渠道 2 工单附包请转开发者关系，登记工单号；
4. 渠道 3 BBS【PICO Space Pro】版块发案例帖（中文，带案例片），同步至少一个社媒平台；若与花样开箱活动共用素材，先按排他条款确定首发顺序（`DELTA_20261204_PM.md` §2.3）；
5. 若 COI 与报名决策通过，12-19 09:00 前把 C01–C08 按 `docs/submission/` 字段包提交 Space Program；
6. 所有外部回执只登记状态与时间到私有台账，不把姓名/证件/手机号写入本公开仓。

### 6.3 主要来源表

| 来源 | 路径/URL | 用于 |
|---|---|---|
| 缺口对账（Q09、H5、Q39/Q40 闸门、13+ 应用/145+ 文档/10 仓计数） | `docs/handoff/INTENT_GAPS_20261204.md` | 任务依据、规模数字、授权边界 |
| 六主题增量调研（渠道活动、pico-cli 版本、官方口径、社区信号） | `docs/research/claude-sweep/DELTA_20261204_PM.md` | 渠道、时间线、活动规则 |
| 赛事与创作者生态调研（双赛区规则、六维评分、往届谱系、仓库现状） | `docs/research/claude-sweep/pico-contests.md` | 评分对应、规则要求、资格边界 |
| 比赛与奖项总览（10 条满分准则、Demo 节奏、七项目定位） | `docs/CONTESTS_AND_AWARDS.md` | 质量标准、分镜节奏 |
| 八款应用申报底稿（功能/数字/测试/输入诚实口径） | `docs/submission/{wordspace,focusspace,gaze-repel,cloudbreath,lamp-letters,tracespace,meme-museum,spatialfiles}-xr.md` | C01–C08 卡片 |
| 已发布仓库与首次 SHA | `docs/PUBLISHED_REPOS.md`；https://github.com/Boulea7 | 可验证链接 |
| 分发/上架/Good Cases 与 CE 反例 | `docs/DISTRIBUTION_AND_STORE.md`；`docs/research/claude-sweep/pico-dev-account.md`；`docs/research/claude-sweep/creator-platforms.md` | 渠道、素材规格、官方邮箱线索 |
| 发布会公开事实（CLI/Agent/自然语言演示/入口） | `docs/official/LAUNCH_PUBLIC_FACTS.md`；https://developer-cn.picoxr.com/distribute/ （2026-12-04 抓取 HTTP 200） | 叙事窗口、渠道 1 |
| QA 与媒体素材 | `~/Downloads/PICO-XR-QA-2026-12-0{3,4}/`；`/tmp/claude-takeover/pr-media/` | 分镜素材映射（本机内部路径） |
| 官方赛事官网与规则 PDF | https://spaceprogram-cn.picoxr.com/ ；https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf | 截止时间、素材规格、准入门槛 |

> 本包为草稿，所有「待核」项与占位符在发送前按第 6.1 节闭环。文件中引用的第三方公开页面事实以 2026-12-04 取证为准；平台规则、邮箱与活动条款可能变化，投递时以官方页面当期文本为准。

（GOOD_CASE_PACKAGE 完）
