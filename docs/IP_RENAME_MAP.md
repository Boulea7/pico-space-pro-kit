# IP 商标清理与改名映射表（IP_RENAME_MAP）

- 编制日期：2026-12-04
- 文档位置：`pico-space-pro-kit` 仓库 `claude/takeover-board` 文档分支（本文件由 Claude 写入，随 docs 自动同步提交）
- 用途：给 Codex 在五个公开仓的 PR 分支上执行第三方 IP 词清理提供逐文件、逐标识符、逐文案的改名映射；Claude 只产出本映射与验收，不直接改五个应用仓代码
- 上游依据：[`handoff/GAPS_ideas-ecosystem.md`](handoff/GAPS_ideas-ecosystem.md) 第 M4 节「合规与 IP 现状」与补做方案第 2 条；[`handoff/MASTER_BACKLOG.md`](handoff/MASTER_BACKLOG.md) T47（Neon Rainline 改名扫净验收）、T44（GazeDrop 入口/营销收敛）
- 性质：工程清理映射，不是法律意见。商标是否构成侵权、旧 Release/历史是否必须改写，需用户结合赛事与商店规则、必要时咨询法务后决策；文中所有新名均为候选，最终命名由产品负责人确认

---

## 1. 扫描方法与口径

- 扫描时间：2026-12-04（本机时间），扫描时各仓工作树 HEAD 见第 5 节表
- 扫描对象（五个公开仓，远端均为 `https://github.com/Boulea7/<仓名>`）：`gazedrop-xr`、`netsight-mr`、`neon-coaster-xr`、`holovoice-xr`、`pico-space-pro-kit`
- 方法：`ripgrep 16.0.0` 只读递归扫描工作树，默认遵守 `.gitignore`（因此 `neon-coaster-xr/captures/` 下的 QA 基线副本不计入），排除 `node_modules`、`build`、`dist`、`.gradle`、`Pods`、`DerivedData`、`target`、`out`、`.next`、lockfile（`package-lock.json` 等，其 integrity 哈希会误命中 `GTA`/`ctos` 类子串）与二进制素材（图片/音视频/zip/jar/aar/apk/字体）
- 核心词表（大小写不敏感，拉丁词按词形匹配）：`Kiroshi`、`歧路司`（2026-12-04 核查补收异体/误写字形 `岐路司`，U+5C90；NetSight 中文资源实际使用此字形，见 1.3）、`Arasaka`、`荒坂`、`Militech`、`Cyberpunk 2077`、`2077`、`Night City`/`Night-City`、`夜之城`、`霓虹夜城`、`ctOS`、`Watch Dogs`、`Hogwarts`、`霍格沃茨`、`Harry Potter`、`哈利波特`、`Lumos`、`奶龙`、`奶蛙`、`Trisolaran`、`Sophon`、`三体`、`智子`、`面壁者`、`Netrunner`、`Quickhack`、`Edgerunners`、`边缘行者`、`Silverhand`
- 扩展观察词表：裸 `Cyberpunk`（题材词）、`Arcane`（Neon 已采用的替换名，与 Riot 剧集同名风险观察）、中文 `看门狗`（需按上下文区分游戏 IP 与硬件 watchdog 技术词）、硬件/平台名 `Nintendo`/`PlayStation`/`Sony`（兼容性技术引用）
- 复现命令（在各仓根目录执行；词表可存为文件用 `paste -sd'|'` 拼接）：

```bash
rg -n -i --hidden \
  -g '!.git' -g '!node_modules' -g '!build' -g '!dist' -g '!.gradle' \
  -g '!Pods' -g '!DerivedData' -g '!target' -g '!out' -g '!.next' \
  -g '!package-lock.json' -g '!yarn.lock' -g '!pnpm-lock.yaml' \
  -g '!*.png' -g '!*.jpg' -g '!*.jpeg' -g '!*.webp' -g '!*.gif' -g '!*.ico' \
  -g '!*.ttf' -g '!*.otf' -g '!*.woff*' -g '!*.mp3' -g '!*.mp4' \
  -g '!*.zip' -g '!*.jar' -g '!*.aar' -g '!*.apk' \
  "<核心词表>" .
```

- 补充检查：`find` 按文件名扫描（发现 `nightCity2077.ts`、`night-city.webp`、`GazeDropSophonStageScreen.kt`、`SophonOpticsShaders.kt` 等）；`git log --all -S<词>` 检查全部历史；`gh repo view`/`gh pr list`/`gh release list`/`gh release view` 只读查询 GitHub 描述、PR 正文与 Release 文案/资产（查询时间 2026-12-04）
- 未覆盖项（标记 待实测）：图片、海报、视频、APK 内的视觉内容与内嵌文案未做 OCR/解包核验；旧 Release 资产（APK/banner/mp4）是改名前构建，需重建后人工核对

### 1.1 命中总量（核心词表，行/文件）

| 仓库 | 核心词命中行 | 命中文件数 | 词项出现次数（主要） | 清理优先级 |
|---|---:|---:|---|---|
| `gazedrop-xr` | 217 | 29 | Kiroshi 172、Sophon 34、Trisolaran 18、三体 6、智子 5、面壁者 3、2077 1、Arasaka 1 | P0（两层 IP 品牌全量嵌入代码与文案） |
| `netsight-mr` | 146（补入异体字 `岐路司` 后 163） | 30（补后 31） | Kiroshi 110、ctOS 55（含 `themeCtos`/`CTOS_MINIMAL` 等标识符）、Quickhack 5、2077 5、Watch Dogs 3、Cyberpunk 2077 1、三体 1；另有异体字 `岐路司` 17 行/17 次（初版词表只收 `歧路司`，2026-12-04 核查补入，锚点见 3.3、汇总见 1.3） | P0（双主题品牌 + 参赛 KIT 卖点） |
| `neon-coaster-xr` | 56 | 17 | 2077 52（绝大多数是 `nightCity2077` 标识符）、Netrunner 6、Night City/Night-City 各 2；另有扩展观察：Arcane 139、裸 Cyberpunk 60（题材键/注释） | P0（改名已完成显示层，ID/深链/素材未扫净） |
| `holovoice-xr` | 1 | 1 | Kiroshi 1、ctOS 1（同一行 README 交叉链接） | P2（一行文档） |
| `pico-space-pro-kit` | 39 | 8 | 三体 10、Kiroshi 19、2077 11、Trisolaran 5、面壁者 4、Night-City 2、歧路司 1、智子 1、ctOS 1、Cyberpunk 1 | P1（文档/CLI 帮助中的生态交叉引用） |

注：首轮宽词表扫描曾得到 458 行，其中 `GTA`/`Johnny`/`Mario` 等宽词产生子串误报（lockfile integrity 哈希、`SharingTab`、`tmpNegTangent`、`TracingTable`、`switcher` 含 `witcher`、`StartTagToken` 等），已在核心词表中用词形边界与上下文排除；lockfile 命中均为 base64 哈希，不是 IP 内容。

### 1.2 词项分类原则

| 类别 | 词例 | 处置原则 |
|---|---|---|
| A. 他人商标/专有名称，用作自家功能名、主题名、产品卖点 | Kiroshi/歧路司（CD PROJEKT RED《赛博朋克 2077》的 Kiroshi Optics 义眼）、Cyberpunk 2077/2077/Night City/夜之城/霓虹夜城、Arasaka/荒坂、Militech、Netrunner、Quickhack、ctOS/Watch Dogs/看门狗（Ubisoft《看门狗》）、Hogwarts/霍格沃茨/Harry Potter/哈利波特/Lumos（Harry Potter 魔法世界权利方体系）、奶龙/奶蛙（第七印象奶龙及相关迷因，见 [`research/claude-brainstorm/vr-games-memes.md`](research/claude-brainstorm/vr-games-memes.md) 第 13、569、575 行来源）、Trisolaran/Sophon/智子/三体/面壁者（《三体》科幻 IP 体系） | 产品代码标识符、用户可见文案、仓库描述、Release、参赛 KIT、营销 README 全部改为原创名；历史提交与旧 Release 走第 6 节归档/告知方案 |
| B. 通用题材词/类型语言 | `cyberpunk`（赛博朋克，作为风格/主题键）、`synthwave`、`arcane`（形容词「神秘的」）、霓虹/雨夜/青色 HUD/魔法城堡等通用母题 | 可保留。题材、玩法机制、通用视觉语言不受商标保护；[`handoff/GAPS_ideas-ecosystem.md`](handoff/GAPS_ideas-ecosystem.md) 第 140 行已明确「保留『赛博朋克』通用风格词，商标词与专有名称必须清除」 |
| C. 指示性/技术标识符（nominative use） | `Nintendo`/`PlayStation`/`Sony`、内核配置 `CONFIG_HID_NINTENDO`、USB VID `057e`、设备名 `Nintendo Switch Pro Controller`、`看门狗` 指硬件 watchdog 复位 | 保留，不得改名：这些是兼容性检测与内核/USB 标识符，改名会破坏功能。依据 [`docs/PLAYSTATION_AND_BEYOND_VISION.md`](PLAYSTATION_AND_BEYOND_VISION.md) 与 `internal/gaming/gaming.go`（`HIDNintendo`、`CONFIG_HID_NINTENDO`、EDID 提示） |
| D. 研究/评审/新闻分析文档中的引用 | 本映射、GAPS、MASTER_BACKLOG、`research/claude-brainstorm/*`、`research/claude-sweep/*`、`handoff/reviews/*` 中带出处的 IP 词讨论 | 保留。这些是合规分析与事实记录，不是产品 branding；公开仓库中对公开视频/作品的评论性引用应保留来源链接，不暗示官方关联 |

### 1.3 事实核查补记（2026-12-04，对本映射的独立复验）

- 用 `ripgrep 16.0.0` 按第 1 节同一词表与排除规则在五个仓工作树复扫：1.1 表五行行数/文件数（`gazedrop-xr` 217/29、`netsight-mr` 146/30、`neon-coaster-xr` 56/17、`holovoice-xr` 1/1、`pico-space-pro-kit` 39/8）与词项出现次数（如 GazeDrop Kiroshi 172、Sophon 34、Trisolaran 18；NetSight Kiroshi 110、ctOS 55；Neon 2077 52、Arcane 139、裸 Cyberpunk 60；kit Kiroshi 19、三体 10）全部复现一致。
- `git`/`gh` 只读复核：第 5 节五个 HEAD SHA、分支、PR #1 OPEN 状态与 head OID 全部一致；Neon 改名提交 `b38d093`（父提交 `406e6be`）、标签 `v0.1.0`=`ab339df`、GazeDrop `v0.1.0`=`031f75b`、NetSight `v0.2.0`=`324d48d`、HoloVoice `v0.2.0`=`d0f5fec`、Neon 初始提交 `f379fe0` 信息含 `Night-City 2077 x Arcane Express`，以及 GazeDrop/NetSight 关键历史提交均存在且信息相符；4.1 五个仓库描述、4.2 三个 Release 的标题/正文词频/资产清单与 `gh` 实时查询一致；Neon PR #1 正文 Rainline 大小写合计 8、雨线 3、Arcane 2、旧 IP 词 0，与 3.1 一致；其余四个 PR #1 正文核心词 0 命中。
- 发现并已在本版修正一处扫漏：NetSight 中文文案普遍使用异体字 **`岐路司`（U+5C90）** 而非词表中的 `歧路司`（U+6B67），共 17 行/17 次、4 个文件（`web/src/i18n/index.ts` :17/:20/:44/:103/:168；`android/app/src/main/res/values-zh-rCN/strings.xml` :8/:17/:41/:45；`android/.../ui/i18n/NetSightI18n.kt` :213/:226/:241/:259/:263/:269/:277；`android/.../ui/NetSightViewModel.kt:630`）。补入该词后 NetSight 合计 163 行 / 31 文件；3.3 已补对应锚点与处置。该漏项亦被本仓评审 [`handoff/reviews/netsight-1.md`](handoff/reviews/netsight-1.md) 第 192 行独立记录（点名 `res/values-zh-rCN/strings.xml` 的「岐路司」off-brand 文案）。
- 第 2、3 节给出的 60 余处代码/文案行号锚点抽查全部命中（含 NetSight `types.ts:1`、`NetSightModels.kt:15/:80`、`SpatialRail.tsx:113-119`、`App.test.tsx:458-459`；Neon `nightCity2077.ts:135-169`、`index.html:14-47`、`musicComposer.ts:825`；GazeDrop `GazeDropStrings.kt:105-290`、`analyzer.go:234`、`proto/gazedrop.proto:152-170`、`consent_test.go:763`；HoloVoice `README.md:269`）；本文件 13 个相对链接全部解析（含本次核查新增引用的 [`handoff/reviews/netsight-1.md`](handoff/reviews/netsight-1.md)）。
- Neon 测试在 HEAD `a82d811` 实跑 `cd game && npx vitest run`：4 个测试文件、44 用例全部通过（T47 所记 38 为 2026-12-04 02:35–02:44 审计窗口基线，其后 Codex 有新增）。
- 本文件自身不含序列号、私网 IP、令牌或密钥材料（已逐条比对 `scripts/zero-leak-audit.sh` 的五个模式）。审计脚本当前另报 `docs/handoff/GAZEDROP_AGENT_CONTEXT_DIRECTION.md:437`（他车道未跟踪文档，内容为脱敏正则说明，含 `sk-` 形态示例串），不是本文件引入，应由该文件作者掩码或处理。

---

## 2. 统一替换命名方案

命名目标：保留「赛博光学扫描 / 霓虹雨夜城市 / 魔法城堡 / 跨机 Agent 接力」的情绪与功能联想，但不使用任何他人专有名称。以下主名与既有原创命名体系（Rainline City、Arcane Castle、Tidepost Run、Cyber-Sigil、黄团、Fogkeep）一致。

| 旧 IP 词（出处体系） | 建议主替换（中文 / 英文） | 代码标识符建议 | 备选 | 已在仓内使用的原创名 |
|---|---|---|---|---|
| Kiroshi / 歧路司（赛博朋克义眼扫描） | **光鉴 / OptiScan** | `KiroshiScanRequest`→`OptiScanRequest`；`KiroshiScanResult`→`OptiScanResult`；`KiroshiScanSpec`→`OptiScanSpec`；i18n 键 `kiroshiScan*`→`optiScan*`；CSS/Shader `kiroshi-*`→`opti-scan-*` | 瞳鉴 / LumenLens；虹膜镜 / Iriscope（避免 Argus、Aperture 等已有产品/作品名） | 视觉词 `Cyber Optics / 赛博光学` 可作为主题风格名保留 |
| Trisolaran / Sophon / 智子 / 三体 / 面壁者（《三体》体系，GazeDrop 互传与胶囊叙事） | **接力 / Relay**；功能仍称 **Agent Context Capsule / 上下文胶囊** | `GazeDropSophonStageScreen`→`GazeDropRelayStageScreen`；`SophonOpticsShaders.kt`→`GazeOpticsShaders.kt`；`theme`/资源名 `sophon_*`→`relay_*`；`TRISOLARAN TELEPATHY`→`AGENT CAPSULE RELAY` | 心桥 / MindMesh；邮路 / Courier（注意 Neon 已有 Tidepost 邮路，避免混淆） | `.agctx.json` 协议名不变；`Cyber-Sigil / 4 符号赛博印记` 是原创机制名，保留 |
| NetSight 主题 `Kiroshi`（`themeCyber:'Kiroshi'`、`KIROSHI OPTICS`） | **赛博光学 / Cyber Optics** | 主题 id `cyber-optics`；`KiroshiRadarBackdrop`→`CyberOpticsRadarBackdrop`；`KiroshiOpticalDiagnosticCard`→`CyberOpticalDiagnosticCard`；`kiroshi-*` CSS→`cyber-optics-*` | Neon HUD / Neon Optics | 枚举 `CYBER_OPTICS` 已存在于 `NetSightModels.kt`，只需改显示名与注释；中文资源中的异体字 `岐路司`（U+5C90）与 `歧路司` 同指，web 中文块、`values-zh-rCN/strings.xml`、`NetSightI18n.kt` 中文块、ViewModel 中文 Toast 须一并改 `赛博光学`（锚点见 3.3 与 1.3） |
| NetSight 主题 `ctOS` / Watch Dogs（看门狗城市中控） | **都市霜白 / Metro Frost** | Web 主题联合类型 `'ctos-minimal'`→`'metro-frost'`（`web/src/protocol/types.ts:1`、切换逻辑 `web/src/App.tsx:410`、`SpatialRail.tsx:113-119`、`BottomStatusPill.tsx:114`）；Android 枚举 `CTOS_MINIMAL`→`METRO_FROST`（`NetSightModels.kt:15`、`NetSightTheme.kt:68`、`NetSightViewModel.kt:544`、`NetSightHudScreen.kt:1624`）；i18n 键 `themeCtos`/`themeCtosFull`→`themeMetro`/`themeMetroFull`（web `i18n/index.ts:18,45,302,329` 与 Android `NetSightI18n.kt:92,278,374`）；测试断言 `data-theme='ctos-minimal'`（`App.test.tsx:458-459`）同步；`ctOS Signal Blue` 注释→`Metro Frost Signal Blue` | CityPulse / 城脉；CivicOS / civic 中控 | 白/青 Cloud Crystal 配色与 `Hold-to-Breach` 安全环均为原创实现，保留；主题为内存态（Android ViewModel 默认 `CYBER_OPTICS`，web 无主题持久化），改 id 无存档迁移 |
| Neon 世界 `Night City 2077` / `nightCity2077` / 霓虹夜城 2077 / 夜城骇客王牌 | **雨线城 / Rainline City**（已在改名提交中采用） | TrackId `nightCity2077`→`rainlineCity`；文件 `nightCity2077.ts`→`rainlineCity.ts`；符号 `nightCity2077World`→`rainlineCityWorld`；称号 id `cyber_netrunner`→`rainline_ace` | 新霓城 / NEO-NEON（已在 [`research/claude-brainstorm/vr-games-memes.md`](research/claude-brainstorm/vr-games-memes.md) 第 30 行作为未来梗游戏城市名提出，可作备用） | `雨线城 / Rainline City`、`雨线王牌 / Rainline Ace` 已在 `game/src/core/i18n.ts:22-23,90-91` 与测试中落地 |
| Neon 城堡世界 `Arcane Castle / 魔导城堡`（原 Hogwarts Express 式主题的替换名） | 建议**保留** Arcane Castle / 魔导城堡（理由见 3.3 节观察项）；若要求零碰撞则改 **秘堡星夜快线 / Aetherkeep Express** | `arcaneCastle` 标识符可保留；若改则全量 `arcaneCastle`→`aetherkeep` | Mystic Keep / 魔导星堡；雾堡 / Fogkeep Academy（未来魔法学院产品名，见 vr-games-memes.md 第 30、577 行） | `Arcane Castle Express / 魔导城堡星夜快线` 已在 README、测试、海报与三路线文案中使用 |
| 奶龙 / 奶蛙式热梗实验（当前无产品代码） | 原创角色 **黄团 / Huangtuan**、产品候选 `meme-museum-xr` / `huangtuan-xr` | 不使用 `奶龙`/`奶蛙`/`奶` 系商品名与官方形象 | 抽象萌物 / 名画修复师方向 | 已在 vr-games-memes.md 第 104、430、575、584 行确立「原创同构」策略 |
| Hogwarts / 霍格沃茨式魔法实验（当前无产品代码） | **雾堡魔法学院 / Fogkeep Academy**，四院与咒文全部原创 | 不使用校名、院名（格兰芬多等）、咒语（除你武器等） | — | vr-games-memes.md 第 292、577 行已列红线与原创设定 |

命名决策点（需用户确认后 Codex 落补丁）：GazeDrop 扫描品牌最终用 `OptiScan/光鉴` 还是备选；GazeDrop 接力层最终用 `Relay/接力` 还是备选；Neon 的 `Arcane` 是否保留。本映射默认按主名执行。

---

## 3. 逐仓清单与补丁映射

### 3.1 `neon-coaster-xr`（P0；改名完成显示层，ID 与发布物未扫净）

现状证据：

- 当前分支 `feat/station-boarding`，PR [#1](https://github.com/Boulea7/neon-coaster-xr/pull/1) OPEN，HEAD `a82d811`（2026-12-04 03:17 提交）；改名提交 `b38d093`「feat(game): rename the city and rider title while preserving saved runs」（2026-12-04 02:53）在该分支、**未合入 `main`**；`main` 与 Release `v0.1.0`（tag `ab339df`，2026-12-03）仍是改名前版本（来源：`git log`/`git tag` 只读查询、[`handoff/GAPS_ideas-ecosystem.md`](handoff/GAPS_ideas-ecosystem.md) 第 134 行、[`handoff/MASTER_BACKLOG.md`](handoff/MASTER_BACKLOG.md) T47）
- PR #1 正文已使用 Rainline/雨线（大小写合计 Rainline/rainline/RAINLINE 共 8、雨线 3、Arcane 2，无 2077/Kiroshi；2026-12-04 复核计数一致）；正文已有用户层兼容说明（原文："Existing route links still open the city. Version 1 saves keep their scores, lap times and unlocked title under the new display name."，PR 正文更新于 2026-12-04 03:50 CST），但未说明内部 ID 迁移机制（`nightCity2077`→`rainlineCity` 别名、称号 id `cyber_netrunner`→`rainline_ace` 迁移与对应测试）（`gh pr view 1` 只读扫描，2026-12-04）
- 核心词命中 56 行 / 17 文件（下表行数为核心词表扫描计数）：

| 文件（仓内相对路径） | 命中行 | 内容与处置 |
|---|---:|---|
| `game/src/__tests__/physicsAndModes.test.ts` | 14 | `nightCity2077World` 导入与使用（:35,:136-139）、TrackId 字面量（:306,:440,:450,:472,:475,:559）、深链测试（:516）、旧称号夹具 `cyber_netrunner`/`夜城骇客王牌`/`Night City Netrunner Ace`（:521）、`cyberpunk` 主题键测试（:573-595,:699，B 类保留）。随标识符改名同步更新；:516-530 的 v1 存档迁移测试保留为兼容测试 |
| `game/src/worlds/worlds.test.ts` | 6 | `getWorldById('nightCity2077')`（:119）、`nightCity2077World.theme==='cyberpunk'`（:122）、物理模拟（:127,:140,:199,:216,:232）。改 ID 与符号 |
| `game/src/worlds/nightCity2077.ts` | 5 | 文件本身需重命名为 `rainlineCity.ts`；`export const nightCity2077World`（:135）、`id:'nightCity2077'`（:136）、`theme:'cyberpunk'`（:137，保留）、种子 `createSeededRandom(20770901)`（:162）、Three.js 对象名 `NightCity2077_World`（:165）/`NightCity2077_MrHidden`（:169）、`buildCyberpunkCockpit` 与 `Cyberpunk_Cockpit`（:994,:1003，B 类可保留函数名或改 `buildRainlineCockpit`） |
| `game/src/worlds/index.ts` | 4 | 导入/导出/WORLDS/默认回退（:3,:6,:9,:15）全部改 `rainlineCity` |
| `game/src/core/i18n.ts` | 4 | 中英 `trackNames`/`trackShort` 的键 `nightCity2077`（:22-23,:90-91）改 `rainlineCity`；显示值已是雨线城/Rainline City，不动 |
| `game/src/core/__tests__/splinePhysics.test.ts` | 4 | 断言 `zh.trackNames.nightCity2077` 等（:122-126）随键改名 |
| `game/index.html` | 4 | 背景图与路线卡 `src="/routes/night-city.webp"`（:14,:44）改 `/routes/rainline-city.webp`；单选 `value="nightCity2077"`（:41）与 `data-track-name="nightCity2077"`（:47）改新 ID；可见文案已是「雨线城」 |
| `skills/neon-coaster/SKILL.md` | 2 | 示例命令 `--es track nightCity2077`（:46）与深链 `neoncoaster://ride?track=nightCity2077`（:50）改新 ID；建议同时补一条旧链兼容说明 |
| `game/src/modes/leaderboard.ts` | 2 | 双领域称号判定 `seenTracks.has('nightCity2077')`（:239）改新 ID（或经 legacy 映射后判定）；:123 `legacyRainlineTitle` 迁移谓词匹配旧中文/英文称号字符串，**作为 v1 存档迁移代码保留** |
| `game/src/modes/challengeModes.ts` | 2 | 挑战定义 `id:'cyber_netrunner'`（:79）与 `run.trackId==='nightCity2077'`（:124）；称号 id 改 `rainline_ace` 并加旧 id 迁移 |
| `game/src/core/main.ts` | 2 | 海报映射键 `nightCity2077: element('art-city')`（:50）与快捷键 `switchTrack('nightCity2077')`（:312） |
| `android/app/src/main/kotlin/dev/neoncoaster/xr/MainActivity.kt` | 2 | 深链/参数回退 `else -> "nightCity2077"`（:68）与 `?: "nightCity2077"`（:182）改新 ID；建议经同一 legacy 解析函数接受旧链 |
| `README.md` | 1（核心词） | :171 深链示例改新 ID。另有 10 行 Arcane 自有名（:4,:23,:65,:103,:167,:217,:224,:286,:288,:308）属观察项 |
| `game/src/core/worldTypes.ts` | 1 | `TRACK_IDS = ['nightCity2077','arcaneCastle','tidepost']`（:3）改新 ID；`WorldTheme='cyberpunk'\|'arcane'\|'maritime'`（:11）保留（B 类；单元格内竖线已转义） |
| `game/src/core/gameEngine.ts` | 1 | 默认 `trackId: TrackId = 'nightCity2077'`（:85）；其余 `theme==='cyberpunk'` 分支（:532,:722,:770）保留 |
| `game/src/core/audioEngine.ts` | 1 | 默认 trackId（:28）；主题分支保留 |
| `game/src/audio/musicComposer.ts` | 1 | 种子 `let seed = 0x20771997`（:825）改不含 2077 的新常量（如 `0x5241494e`）；其余 `cyberpunk` 主题逻辑与注释（18 行命中，B 类）保留 |

文件名/素材补充（`find` 实测，不计入上表行扫描）：

- `game/public/routes/night-city.webp`（137 KB，2026-12-03 17:10）被 `game/index.html:14,44` 引用为背景与路线卡；改名提交新增了 `docs/media/rainline-city-desktop.webp` 但**未替换/重命名该路线卡素材**。处置：重命名为 `game/public/routes/rainline-city.webp` 并替换为原创雨线城插画；现有 webp 画面是否仍为旧 IP 主题图需人工看图/哈希比对（待实测）
- `game/public/routes/arcane-castle.webp`、`docs/media/neon-coaster-xr-arcane-poster.png` 文件名含 Arcane（自有替换名，观察项）；海报画面需人工核验无第三方角色/标识（待实测）
- `android/app/src/main/assets/web/routes/night-city.webp` 等是构建同步产物（`git ls-files` 未跟踪），重建 APK 时从 `game/public` 重新生成；`captures/qa/review-baseline/` 是 `.gitignore` 忽略的本地 QA 基线副本（含旧 `nightCity2077.ts`），不进公开仓，无需清理但不要打包/提交
- 旧 Release `v0.1.0` 资产含改名前 APK（`neon-coaster-xr-v0.1.0.apk` 12.4 MB）、banner 与 showcase 视频；Release 正文扫描含 `2077` 2 次、`Night-City` 1 次、`Arcane` 1 次、`魔导` 1 次（`gh release view`，2026-12-04）

兼容迁移建议（与 `b38d093` 已有思路一致，避免老用户存档/深链失效）：

1. `worldTypes.ts` 中 `TRACK_IDS` 改为 `['rainlineCity','arcaneCastle','tidepost']`，另设 `LEGACY_TRACK_ALIASES: Record<string, TrackId> = { nightCity2077: 'rainlineCity' }`；深链解析与 `isTrackId` 先查新 ID 再查别名
2. 排行榜键 `neon_coaster_xr_leaderboard_v1`/称号键 `neon_coaster_xr_unlocked_titles_v1` 的迁移逻辑保留（`leaderboard.ts:123` 的 `legacyRainlineTitle`、测试 :516-530）；称号 id `cyber_netrunner` 迁移到 `rainline_ace`
3. 别名与迁移谓词在 T47 扫净验收中列入「兼容白名单」（仅作为不面向用户的旧键）；若赛事要求全仓零商标串，可在 v0.2 完成一次存档升级到 `_v2` 后删除别名（需评估老存档，待实测）

验收（Codex 执行，Claude 复验）：`cd game && npx tsc --noEmit && npm test`（T47 基线为 38 个 vitest 用例；2026-12-04 核查在 HEAD `a82d811` 实跑 `npx vitest run` 为 4 个测试文件、44 用例全部通过，执行时仍以当前 `package.json`/CI 实际为准）；根目录 `rg` 核心词表在排除兼容白名单后 0 命中；`npm run build` 后重建 Android 离线 APK 与 bundle；新/旧深链各验一次；真机或浏览器核对雨线城路线卡与海报（T50 真机帧率另计）。

### 3.2 `gazedrop-xr`（P0；Kiroshi 与《三体》两层品牌全量嵌入）

现状证据：分支 `ux/consent-first-sharing`，PR [#1](https://github.com/Boulea7/gazedrop-xr/pull/1) OPEN，HEAD `2693df6`（2026-12-04 03:12）；Release `v0.1.0`（tag `031f75b`）标题为「GazeDrop XR v0.1.0 — Kiroshi Gaze-Lock AirDrop, Optical Scanner & Trisolaran Agent Telepathy」，正文含 Kiroshi 3、三体 1、Sophon 1；GitHub 仓库描述含 Kiroshi 与 Trisolaran（`gh` 只读查询，2026-12-04）。仓库 README（90 行）本身无 IP 词，品牌词集中在代码、`docs/PROTOCOL.md`、`skills/gazedrop/SKILL.md`、Release 与仓库描述。

核心词命中 217 行 / 29 文件。按层给出映射：

**A. Kiroshi/歧路司 → OptiScan/光鉴（扫描功能品牌）**

| 位置 | 现状锚点 | 改为 |
|---|---|---|
| `android/.../i18n/GazeDropStrings.kt` | 数据类字段 `tabKiroshiScan`、`kiroshiScanTitle/CameraCta/ShotCta/HintLabel/Scanning/BeamDossierCta/NoResultHint`（:44-51）；中文值 `tabKiroshiScan="歧路司扫描"`（:137）、`kiroshiScanTitle="KIROSHI 万物背景光学扫描"`（:138）、`kiroshiScanning="Kiroshi 义体视觉正在解析背景档案…"`（:142）、`kiroshiNoResultHint` 含「弹出 2077 风格背景参数档案」（:144）；英文值 :243-250（`Kiroshi Scan`、`KIROSHI OPTICAL OBJECT SCANNER`、`Kiroshi optics analyzing...`、`generate a Kiroshi dossier`）；另有 `radarTitle="KIROSHI 局域网光学雷达"`（:116）/`"KIROSHI LAN OPTICS RADAR"`（:222）、`lockStatusDwelling` 含 Kiroshi（:126,:232） | 字段统一 `optiScan*`；中文：`光鉴扫描`、`光鉴 · 万物背景光学扫描`、`光鉴视觉正在解析背景档案…`、提示句改「即可弹出赛博风格背景参数档案」（删 2077）；英文 `OptiScan`、`OPTISCAN OPTICAL OBJECT SCANNER`、`OptiScan optics analyzing...`、`generate an OptiScan dossier`；雷达标题 `光鉴局域网光学雷达`/`OPTISCAN LAN OPTICS RADAR`；锁定文案 `OptiScan 光学对视锁定中…`/`Acquiring OptiScan Gaze-Lock…` |
| `daemon/internal/scan/analyzer.go` | 注释与类型引用 46 行：`Kiroshi optical world/object analysis`（:52,:60）、`model.KiroshiScanRequest/Result/Spec`（:124 起数十处）、VLM 系统提示词 ``You are a Kiroshi optical hardware & real-world object scanner...``（:234） | 类型改 `OptiScan*`；提示词改 `You are an OptiScan optical hardware & real-world object scanner...`；注释同步。后端环境变量（`GAZEDROP_OLLAMA_VISION_MODEL` 等，:63-105）不含 IP 词，不动 |
| `daemon/internal/model/types.go` | `KiroshiScanRequest`（:185）、`KiroshiScanSpec`（:193）、`KiroshiScanResult`（:199）及 json tag（`specs` 等通用字段名，:205） | 类型改名；**JSON 字段名不变**，HTTP 路径 `/api/v1/scan/analyze` 不变（`daemon/cmd/gazedrop/main.go:575,587` 调用处改类型名即可），无协议兼容问题 |
| `proto/gazedrop.proto` | `message KiroshiScanRequest`（:152）、`KiroshiScanSpec`（:159）、`KiroshiScanResult`（:164）、`repeated KiroshiScanSpec specs`（:170）、注释 :151 | message 改 `OptiScan*`，字段编号不变，重新生成 Kotlin/TS 绑定 |
| `android/.../model/GazeDropModels.kt` | `data class KiroshiScanSpec`（:52）、`KiroshiScanResult`（:58）、`latestScanResult: KiroshiScanResult?`（:315） | 改 `OptiScan*` |
| `android/.../network/GazeDropJsonCodec.kt` | import（:9-10）、`parseKiroshiScanResult`（:392）、构造 `KiroshiScanResult/Spec`（:395-397） | 改 `parseOptiScanResult` 等；解析的 JSON 键不变 |
| `android/.../network/GazeDropApiClient.kt` | import（:8）、`analyzeKiroshiScan`（:532）、返回类型与解析（:537,:551） | 改 `analyzeOptiScan` |
| `web/src/protocol/types.ts` | `interface KiroshiScanSpec`（:110）、`KiroshiScanResult`（:115,:121） | 改 `OptiScan*` |
| `web/src/api/client.ts` | import（:5）、`Promise<KiroshiScanResult>`（:183-184） | 改类型名 |
| `android/.../graphics/SophonOpticsShaders.kt` | 16 行命中中含 Kiroshi 资源/标识 `kiroshi_lock_ring_agsl`、`kiroshi_radar_canvas_fallback`、`kiroshi_radar_agsl_api33`、`kiroshi_radar_optics_layer` 与注释（Kiroshi-inspired reticle 等） | Kiroshi 段改 `opti_scan_*`/`OptiScan`；文件名随 B 层一起改 `GazeOpticsShaders.kt` |
| `docs/PROTOCOL.md` | 第 7 节「Kiroshi Optical World / Object Scan API」（:409）、`KiroshiScanRequest`（:417）、`KiroshiScanResult`（:428）、端点表（:512,:525,:542）、:138 凝视环描述、:552 跨仓跳转说明「NetSight MR's Kiroshi Optics Scanner」 | 整节改 OptiScan；跨仓引用改为 NetSight Cyber Optics（与 3.3 同步） |
| `skills/gazedrop/SKILL.md` | MCP 工具说明 `Runs Kiroshi Optical Object/World Scanner analysis`（:67）、示例标题 `Run Kiroshi optical...`（:99） | 改 OptiScan；MCP 工具名 `gazedrop_scan_analyze` 不变，但 `daemon/internal/mcp/server.go`（2 行命中）的工具描述文案同步改（Agent 会读到） |
| 测试 | `analyzer_test.go` 5、`server_test.go` 5、`capsule_test.go` 9、`consent_test.go` 15（含 :763 假物体列表中的 `"arasaka"`）、`GazeDropProtocolAndRadarTest.kt` 3、`mcp_test.go` 1、`transfer_test.go` 1 | 类型/字符串断言随改名更新；`consent_test.go:763` 的测试夹具 `"arasaka"` 改为原创虚构公司名（如 `"helios-corp"`） |
| 其他 | `GazeDropSpatialApp.kt` 4、`GazeDropHudScreen.kt` 2、`AndroidManifest.xml` 注释（:49 深链交接注释、:62 `Kiroshi Radar HUD`）、`LocalPeerReceiverServer.kt` 1、`server.go` 1、`capsule/inbox.go` 1、`android/vibelab.yaml`（:56 stage id `GazeDropSophonStage`） | 注释与标识同步；Manifest 注释不影响运行但扫净需要 |

**B. 三体族（Trisolaran/Sophon/智子/三体/面壁者 → Relay/接力 + Agent Capsule）**

| 位置 | 现状锚点 | 改为 |
|---|---|---|
| `GazeDropStrings.kt` 中文 | `appTitle="GAZEDROP XR · 智子快传"`（:105）、`appSubtitle="对视即锁 · 隔空闪传 · 三体 Agent 意念互通"`（:106）、`taglineBanner="不戴 PICO Space Pro 的是面壁者，戴上 Space Pro 的是三体人"`（:107）、`statusConnected="Mac 智子链路已就绪"`（:108）、握手文案「交换 X25519 密钥与智子符文」（:127）、`beamDeckTitle="SOPHON 捏合投射舱"`（:133）、`beamCapsuleCta="投射三体上下文胶囊"`（:156）、`beamingStatus="智子光束传输中"`（:168）、`consentGateBadge="TRISOLARAN TELEPATHY · +40dp 悬浮确认门"`（:172）、`consentGateTitleCapsule="收到三体 Agent 上下文交接"`（:173）、`stageHeader="GAZEDROP · 全景 MR 智子对视舞台"`（:184） | `GAZEDROP XR · 对视快传`；`对视即锁 · 隔空闪传 · Agent 上下文接力`；slogan 改原创直白句（候选：`对视锁定，设备之间直接接力`）；`Mac 接力链路已就绪`；`正在交换 X25519 密钥与 4 符号验证印记…`；`CAPSULE 捏合投射舱`；`投射 Agent 上下文胶囊`；`胶囊光束传输中`；`AGENT CAPSULE RELAY · +40dp 悬浮确认门`；`收到 Agent 上下文交接`；`GAZEDROP · 全景 MR 对视舞台` |
| `GazeDropStrings.kt` 英文 | `appTitle="GAZEDROP XR · SOPHON LINK"`（:211）、`appSubtitle="Look-to-Lock · LAN AirDrop · Trisolaran Agent Telepathy"`（:212）、`taglineBanner="Without Space Pro you're a Wallfacer; with Space Pro you're Trisolaran"`（:213）、`statusConnected="Mac Sophon Link Ready"`（:214）、`beamDeckTitle="SOPHON BEAM DECK"`（:239）、`beamingStatus="Sophon Data-Stream Active"`（:274）、`consentGateBadge="TRISOLARAN TELEPATHY · +40dp Z CONSENT GATE"`（:278）、`stageHeader="GAZEDROP · FULL SPACE SOPHON STAGE"`（:290） | `GAZEDROP XR · RELAY LINK`；`Look-to-Lock · LAN AirDrop · Agent Context Relay`；tagline 改原创（候选 `Look to lock. Relay between devices.`）；`Mac Relay Link Ready`；`CAPSULE BEAM DECK`；`Capsule Data-Stream Active`；`AGENT CAPSULE RELAY · +40dp Z CONSENT GATE`；`GAZEDROP · FULL SPACE RELAY STAGE` |
| `android/.../ui/GazeDropSophonStageScreen.kt` | 文件名与类名（1 行命中） | 重命名 `GazeDropRelayStageScreen.kt`/类名同步；`GazeDropSpatialApp.kt` 4 行中的引用同步 |
| `android/.../graphics/SophonOpticsShaders.kt` | 文件名、`SophonOpticsShaders`（标识符计数 4）、`sophon_beam_arc_agsl`（3）等 AGSL 资源名 | 文件改 `GazeOpticsShaders.kt`；资源名 `relay_beam_arc_agsl` |
| `android/vibelab.yaml:56` | `- id: "GazeDropSophonStage"` | `- id: "GazeDropRelayStage"`（若 vibelab 平台对 stage id 有白名单/已提交记录，改 id 后需重新核对提交清单，待实测） |
| `docs/PROTOCOL.md` | 第 5 节标题「Trisolaran Agent Context Capsule (`.agctx.json`) Schema」（:276） | 改「Agent Context Capsule (`.agctx.json`) Schema」；协议字段不变 |
| `skills/gazedrop/SKILL.md` | description 含 `Trisolaran LAN peer-to-peer...`（:3）、标题 `# GazeDrop XR — Trisolaran Peer-to-Peer...`（:6）、引用梗句（:8） | 全部改 Relay/Agent Context；删除面壁者/三体人梗句或改为原创说明 |
| 测试 | `consent_test.go`、`capsule_test.go`、`server_test.go`、`mcp_test.go` 中 Trisolaran/三体/Sophon 断言与夹具 | 随文案/标识符更新；注意 `capsule` 打包的是仓库名/分支等脱敏元数据，与品牌词无关 |

发布面：仓库描述建议改为（英文，≤ GitHub 描述长度）：

```
GazeDrop XR — consent-first look-to-lock LAN AirDrop, optical object scanner & AI Agent Context Capsule relay for PICO Space Pro (PICO OS 6 Spatial Compose + WebSpatial + Go daemon & MCP, MIT)
```

Release `v0.1.0` 标题建议编辑为 `GazeDrop XR v0.1.0 — Consent-First LAN AirDrop, OptiScan Object Scanner & Agent Context Capsule`，正文 Kiroshi/Trisolaran/Sophon/三体 全部替换；但该 Release 资产（两个 APK、banner、showcase mp4、daemon tar）是旧品牌构建，最稳做法是清理后发 `v0.2.0` 并在旧 Release 顶部加取代说明（文案见第 4 节）。

### 3.3 `netsight-mr`（P0；双主题品牌与参赛材料）

现状证据：分支 `feat/paired-computer-panel`，PR [#1](https://github.com/Boulea7/netsight-mr/pull/1) OPEN，HEAD `c0b3339`（2026-12-04 02:51）；Release `v0.2.0`（tag `324d48d`）标题含 `Kiroshi Optics`，正文 Kiroshi 3、ctOS 1；GitHub 仓库描述当前**已无 IP 词**（`NetSight MR — Mixed Reality Multi-Protocol LAN Device Radar, Hardware-Decoded Floating Video Windows & Smart-Home Deck for PICO Space Pro (PICO OS 6)`，`gh` 只读查询 2026-12-04），无需改描述。

核心词命中 146 行 / 30 文件（初版词表口径；补入异体字 `岐路司` 后为 163 行 / 31 文件，补注见 1.3）：

| 文件（仓内相对路径） | 命中行 | 处置映射 |
|---|---:|---|
| `web/src/i18n/index.ts` | 16 | `stageUnpairedEyebrow:'KIROSHI OPTICS · 零伪造实机联机'`（:59）→`'CYBER OPTICS · 零伪造实机联机'`；`themeCyber:'Kiroshi'`（:301）→`'Cyber Optics'`（主题 id 已是 `cyber-optics`，仅改显示值）；`themeSwitchToCyber`（:304）、`themeCyberFull:'KIROSHI OPTICS'`（:328）→`'CYBER OPTICS'`；ctOS 键 `themeCtos:'ctOS'`（:18,:302）、`themeCtosFull:'ctOS 极简'`/`'ctOS MINIMAL'`（:45,:329）→ `themeMetro*` 与 `Metro Frost`/`METRO FROST`；英文块 :343 `KIROSHI OPTICS · LIVE HARDWARE ONLY`、:387 `KIROSHI OPTICAL DIAGNOSTIC`→`CYBER OPTICAL DIAGNOSTIC`、:452 `wizardTitle:'Kiroshi Bridge & Protocol Hubs'`→`'Cyber Optics Bridge & Protocol Hubs'`、:544 `Kiroshi tags`→`cyber-optics tags`；:98,:382 注释同步；**中文块异体字 `岐路司`（初版词表漏收）**：:17 `themeCyber: '岐路司'`、:20 `themeSwitchToCyber` 中文值「切换至岐路司光学暗色主题」、:44 `themeCyberFull: '岐路司光学'`、:103 `feedSourceDiagnostic: '岐路司光学诊断'`、:168 `wizardTitle: '岐路司联机与协议中枢'` 全部改 `赛博光学` 对应中文文案 |
| `README.md` | 16 | 双语标题/副标题（:21-22 `Kiroshi Optics × ctOS ...`/`赛博 Kiroshi 光学视野 × ctOS`）、图片 alt（:43,:48）、特性表（:46,:49,:58,:65,:87,:98,:241）、英文视频缘起段（:74 `Cyberpunk 2077 / Watch Dogs CyberDeck`）、中文对应段（:291,:298,:307,:320）。统一改 Cyber Optics × Metro Frost；:74/:307 保留极客湾视频来源链接（`BV1KJkvzvEfP`，该链接本身在仓内 README 已公开）但把「Cyberpunk 2077 / Watch Dogs」作为自家主题的表述改为「赛博朋克风格的 MR 中控原型」这类类型描述 |
| `web/src/styles/app.css` | 15 | 动画名 `kiroshiFadeSpring`（:55,:368,:1079,:1682,:1800）、`kiroshiFeedSpring`（:66,:742）、类 `.kiroshi-video-overlay`（:852）、`.kiroshi-live-badge`（:866）、`.kiroshi-source-switch`（:881）、注释（:219,:730,:851,:897）→ `cyberOptics*`/`.cyber-optics-*`，并同步 `LiveDeviceFeed.tsx:293-298` 的 className |
| `android/.../ui/i18n/NetSightI18n.kt` | 14 | 数据类字段 `themeCtos`（:92）；中文值 `themeCtos="ctOS 极简白"`（:278）、`wizardTitle="Kiroshi 4-Stage Real Onboarding"`（:309）、`stage3Desc` 含 `3D Kiroshi tag`（:322）、`radarBannerScanning="Kiroshi LAN Radar active..."`（:337）、`radarBannerPaired`/`deckStandbyBody` 含 `quickhacks`（:338,:340）、`deckStandbyTitle="KIROSHI DECK STANDBY"`（:339）、`videoWindowTitle="KIROSHI HARDWARE VIDEO WINDOW"`（:355）、`videoDiagnosticTitle="KIROSHI DIAGNOSTIC · NO LIVE STREAM"`（:359）、`stageHeaderTitle="NETSIGHT MR · FULL SPACE KIROSHI STAGE"`（:365）；英文块 `themeCyber="KIROSHI DARK"`（:373）、`themeCtos="ctOS FROST"`（:374）、`stepEnterOptics="ENTER KIROSHI OPTICS"`（:386）。统一改 Cyber Optics/Metro Frost 文案与 `breach actions`；与 `res/values/strings.xml` 及 `res/values-zh-rCN/strings.xml` 的同名资源需同步；**中文块（:213,:226,:241,:259,:263,:269,:277）使用异体字 `岐路司`**（如 :277 `themeCyber = "岐路司暗黑"`、:213 `wizardTitle = "岐路司四步真实联机向导"`），随中文文案统一改 `赛博光学` |
| `web/scripts/capture-demo.mjs` | 10 | 注释与截图输出名 `netsight-01-kiroshi-stage-zh.png`（:210）、caption `Kiroshi Optics truthful onboarding stage`（:212）、:7,:209 注释 → `netsight-01-cyber-optics-stage-zh.png`/Cyber Optics；若该脚本生成的截图已入库 `docs/media`，需重新生成并核对（待实测） |
| `android/.../ui/NetSightHudScreen.kt` | 9 | import `KiroshiRadarBackdrop`（:79）与调用（:441）→`CyberOpticsRadarBackdrop`；注释 :432,:507,:580,:653,:718,:733 的 Kiroshi→Cyber Optics；:1624 主题按钮 label 走 `copy.themeCyber/themeCtos`（随 i18n 键改名） |
| `android/.../graphics/OpticsShaders.kt` | 8 | 顶层函数 `fun KiroshiRadarBackdrop(`（:371）改名；注释 :29,:65,:159,:329,:367,:393,:448（含 `Kiroshi-inspired`、`Kiroshi scanline`、`Kiroshi Hold-to-Breach ... quickhacks`）改原创表述；AGSL 着色器代码本身无 IP 词（着色器是原创实现） |
| `android/app/src/main/res/values/strings.xml` | 5 | `wizard_title`（:8）、`stage3_subtitle`（:17）、`hud_deck_standby="KIROSHI DECK STANDBY"`（:34）、`video_window_title="KIROSHI HARDWARE VIDEO WINDOW"`（:41）、`diagnostic_no_stream="KIROSHI DIAGNOSTIC · NO LIVE STREAM"`（:45）→ Cyber Optics 对应文案（与 NetSightI18n.kt 内联文案二处都要改，避免中英资源不一致） |
| `android/app/src/main/res/values-zh-rCN/strings.xml` | 4（补异体字） | **初版词表漏收的简体中文资源文件**（核心拉丁词扫描 0 命中，全为 `岐路司`）：`wizard_title`（:8「岐路司四步真实联机向导」）、`stage3_subtitle`（:17 含「3D 岐路司空间标签」）、`video_window_title`（:41「岐路司硬件解码悬浮视窗」）、`diagnostic_no_stream`（:45「岐路司光学诊断 · 无实时视频流」）→ 全部改 `赛博光学` 中文对应文案，键名与默认 `values/strings.xml` 一一对应；本文件 off-brand 文案另被本仓评审 [`handoff/reviews/netsight-1.md`](handoff/reviews/netsight-1.md) 第 192 行点名 |
| `android/.../ui/HardwareVideoPlayer.kt` | 5 | 注释 :68,:95；`KiroshiOpticalDiagnosticCard` 两处调用（:177,:193）与私有函数定义（:337）→`CyberOpticalDiagnosticCard` |
| `android/.../model/NetSightModels.kt` | 5 | 枚举注释 `CYBER_OPTICS: ... Kiroshi Optics glass`（:10）、`CTOS_MINIMAL: ... ctOS Cloud Crystal`（:11）与枚举值 `CTOS_MINIMAL`（:15）→ 自有主题描述与 `METRO_FROST`；`GAZEDROP_PEER("gazedrop_peer","GazeDrop Peer","三体投送节点","GZD")`（:80）中文第三参数改 `Agent 胶囊节点`；:299 Kiroshi handoff 注释改 Cyber Optics |
| `web/src/styles/tokens.css` | 4 | :23 注释 `Default: Kiroshi Cyber-Optics...`→`Default: Cyber Optics...`；:50 注释 `Dual Aesthetic #2: Watch Dogs ctOS Minimal...`→`Metro Frost...`；:51-52 CSS 选择器 `:root[data-theme="ctos-minimal"]`/`[data-theme="ctos-minimal"]` 的主题 id 随 `'metro-frost'` 改（`app.css` 中若有同选择器一并全局搜 `ctos-minimal`）；CSS 变量名若含 kiroshi/ctos 需一并改（以实际变量为准） |
| `web/src/components/SpatialStage.tsx` | 4 | 注释 :219,:326,:482,:553 的 Kiroshi→Cyber Optics（无用户可见串） |
| `web/src/components/LiveDeviceFeed.tsx` | 4 | :292-298 CSS 类名与注释随 app.css 改 |
| `web/src/components/__tests__/App.test.tsx` | 4 | 测试名/注释 :325,:360 的 Kiroshi 改 Cyber Optics；:458-459 断言 `data-theme='ctos-minimal'`（两处）随主题 id 改 `metro-frost` |
| `android/.../ui/OnboardingWizardView.kt` | 4 | import `KiroshiRadarBackdrop`（:43）与调用、注释 |
| `android/.../ui/NetSightViewModel.kt` | 4 | :77 默认主题 `NetSightThemeMode.CYBER_OPTICS`（保留）；:543-548 切换分支引用 `CTOS_MINIMAL`→`METRO_FROST`；Toast `"Locked ${device.name} · Kiroshi telemetry tethered"`（:632）→`· Cyber Optics telemetry tethered`；:630 中文 Toast `"已锁定 ${device.name} · 岐路司数据链已就绪"`（异体字）→`已锁定 … · 赛博光学数据链已就绪`，中英两条同步；坐标注释中的 Kiroshi 同步 |
| `web/src/components/SpatialRail.tsx` | 3 | :113 切换按钮 `theme === 'cyber-optics' ? t('themeSwitchToCtos') : t('themeSwitchToCyber')`、:115 `t('themeCtosFull')`、:119 `t('themeCtos')`：键名随 i18n 改 `themeSwitchToMetro`/`themeMetroFull`/`themeMetro`，主题判断值 `cyber-optics` 已正确 |
| `docs/CONTEST_SUBMISSION_KIT.md` | 2 | :27 评分表「Dual **Kiroshi 2077 (Amber/Cyan)** & **ctOS Minimal (White/Cyan)** Cloud Crystal themes」→「Dual **Cyber Optics (Amber/Cyan)** & **Metro Frost (White/Cyan)** themes」；:39 分镜「Toggle **Kiroshi 2077 ↔ ctOS** theme」→「Toggle **Cyber Optics ↔ Metro Frost**」。这是参赛材料 P0 |
| `bridge/internal/adapters/adapters_test.go` | 2 | :376-377 夹具 Toast `"Kiroshi Link"` 与断言 → `"Cyber Optics Link"`（实现侧 `adapters` 的 toast 消息若为测试专用可直接改；若产品代码也产出该串需全局搜） |
| `android/.../ui/theme/NetSightTheme.kt` | 2 | :68 `NetSightThemeMode.CTOS_MINIMAL -> NetSightPalette(...)` 分支随枚举改名；:74 `primaryAccent = Color(0xFF1A6BFF)` 行尾注释 `// ctOS Signal Blue`（与色值同行，非上方注释）→ `// Metro Frost Signal Blue`（色值保留） |
| 其余各 1 行 | 10 文件 | `web/src/protocol/types.ts:1`（`AestheticTheme` 联合类型含 `'ctos-minimal'`）、`web/src/App.tsx:410`（主题切换字面量）、`web/src/components/BottomStatusPill.tsx:114`（`t('themeCtosFull')`）、`web/src/components/SignalActionDeck.tsx:190`（注释 `Kiroshi tactical dashed breach ring`）、`web/src/components/BridgeConnectView.tsx:426`（注释 `Kiroshi SVG Radar Sweep`）、`VideoStreamWindowScreen.kt`、`NetSightStageScreen.kt`、`SpatialTrackingController.kt:101`（quickhack 注释）、`plugin/SignalAdapter.kt:9`（`routing Kiroshi quickhack actions`）、`network/LanRadarDiscovery.kt`（`truthful Kiroshi DeviceNodes`）：按第 2 节映射机械替换标识符/注释/键名 |

发布面：Release `v0.2.0` 标题建议改 `NetSight MR v0.2.0 — Real Multi-Protocol LAN Scanner, Media3 HW Video & Cyber Optics`；正文 Kiroshi/ctOS 替换；资产含旧 APK/banner/视频，清理后发新版并给旧 Release 加取代说明。参赛 KIT 与 `docs/CONTESTS_AND_AWARDS.md`（kit 仓，见 3.5）的卖点表述必须同步，否则材料与包不一致。

### 3.4 `holovoice-xr`（P2；仅一处交叉链接）

- 分支 `feat/headset-caption-controls`，PR [#1](https://github.com/Boulea7/holovoice-xr/pull/1) OPEN，HEAD `4b3400c`（2026-12-04 03:47）；Release `v0.2.0`（tag `d0f5fec`）标题与仓库描述均无 IP 词（`gh` 只读查询）
- 唯一命中：`README.md:269` 生态交叉链接：

```
- **[`Boulea7/netsight-mr`](https://github.com/Boulea7/netsight-mr)** — Kiroshi / ctOS Spatial MR Network & Smart-Home CyberDeck for PICO Space Pro.
```

改为（与 NetSight 新主题名一致）：

```
- **[`Boulea7/netsight-mr`](https://github.com/Boulea7/netsight-mr)** — Cyber Optics / Metro Frost Spatial MR Network & Smart-Home Deck for PICO Space Pro.
```

无代码、无 Release 文案改动；`web/package-lock.json` 的 2 行命中是 integrity 哈希子串误报，不动。

### 3.5 `pico-space-pro-kit`（P1；文档宝典与 CLI 帮助）

说明：本机存在同一 Git 仓的多个 worktree——只读主检出在 `feat/white-spatial-starters`（Codex 正在编辑，PR [#1](https://github.com/Boulea7/pico-space-pro-kit/pull/1) HEAD `564f960`），本文件所在的 `claude/takeover-board` worktree HEAD `232b806` 是 Claude 文档车道。下表行计数来自任务指定的主检出路径扫描；`claude/takeover-board` 文档分支的补充命中见 3.6。

核心词命中 39 行 / 8 文件：

| 文件（仓内相对路径） | 命中行 | 处置 |
|---|---:|---|
| `docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md` | 15 | 蓝图 #1 标题与正文把「Kiroshi 黑客视野」当自有方案名（:49 mermaid、:72 评分表、:94 小节标题、:102,:186  Quest 对比、:193 锁定环）→ 改「Cyber Optics 赛博光学视野」；:97,:118 引用极客湾视频与《看门狗》《赛博朋克 2077》的现实化描述、:242,:300 以《赛博朋克 2077》《艾尔登法环》为例的显示论述、:315《塞尔达》《黑神话》——这些是分析/对比性引用（D 类），可保留但建议把「我们的产品就是 Kiroshi」式 branding 句改为原创名；:254 Neon 路线介绍 `《霓虹夜城 2077 × 魔导城堡星夜快线》` 改 `《雨线城 × 魔导城堡星夜快线》` |
| `docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md` | 8 | :53 极客湾片段描述「赛博朋克 2077 / 看门狗 / 贾维斯视角」（事实引用，保留来源）；:73-74 `Kiroshi / 智子局域网雷达`、`Kiroshi 锁定环` → 新名；:109 NetSight 表 `Kiroshi 黑客视野...` → Cyber Optics；:133 GazeDrop 表 `Kiroshi 对视锁定...` → OptiScan/Relay |
| `README.md` | 6 | :46 mermaid 节点 `NetSight[... Kiroshi LAN Scanner ...]`；:197 NetSight 生态表 `Multi-Protocol Kiroshi ...`；:199 GazeDrop 表含 `Kiroshi Gaze-Lock`、`Kiroshi World Scanner`（`Cyber-Sigil` 为原创保留）；:200 Neon 表 `*Night-City 2077* & *Arcane Castle Express*` → `*Rainline City* & *Arcane Castle Express*`；:214 极客湾条目 `Cyberpunk/CCTV breakdown` 为视频内容描述（D 类，可保留） |
| `docs/handoff/reviews/neon-1.md` | 4 | 评审报告中 :63,:160,:185 引用 `nightCity2077` 作为评审证据（含贴图繁体字形待核实项）。属历史评审记录（D 类），保留原文作为时间点证据；可在文件顶部加一行指向本映射与 T47 的状态注记（由文档车道处理，不在本次唯一交付文件范围内） |
| `internal/gazedrop/gazedrop.go` | 2 | :128 CLI 帮助 `LAN Kiroshi peer radar, file & Agent Context Capsule beaming` → `LAN Cyber-Optics peer radar, file & Agent Context Capsule relay`；:587 `Beam a local file or Trisolaran Agent Context Capsule...` → `...or Agent Context Capsule (`.agctx.json`)...`。改后跑 `go build ./... && go test ./...`（kit CI 含 `-race`） |
| `docs/CONTESTS_AND_AWARDS.md` | 2 | :128 NetSight 冲奖表卖点 `多窗口 + Kiroshi/ctOS 双美学` → `Cyber Optics/Metro Frost 双主题`；:130 GazeDrop 行 `歧路司现实物体扫描...生成 2077 档案卡` → `光鉴现实物体扫描...生成赛博风格档案卡`。该文件是赛事策略主文档，P1 |
| `skills/spacepro-zero-to-hero/SKILL.md` | 1 | :193 `Start gazedropd for Kiroshi Gaze-Lock LAN AirDrop & Trisolaran Agent Context Capsules` → 新名 |
| `docs/PITFALLS_AND_HARDWARE_BUGS.md` | 1 | :290 GazeDrop 交叉引用 `（Kiroshi 对视锁定局域网快传...）` → 新名；同文件 :270 的 `Nintendo Switch` HDCP 提示属 C 类保留 |

C 类保留项（已核对，**不要改**）：`scripts/install-gaming-apks.sh:160,163`、`internal/gaming/gaming.go:184,197,208,226,267,283,762,852`、`internal/gaming/gaming_test.go:47,77,200` 中的 `NINTENDO`/`nintendo`/`Nintendo Switch Pro Controller`/VID `057e`（内核配置、HID 驱动、EDID 提示与测试夹具）；[`PLAYSTATION_AND_BEYOND_VISION.md`](PLAYSTATION_AND_BEYOND_VISION.md) 的 `playstation`/`sony`/`nintendo` 设备表；`docs/WIRELESS_AND_NETWORKING.md:16`、`docs/TOOLCHAIN_AND_WORKFLOWS.md:58`、`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md:120` 的「看门狗复位」是 hardware watchdog（C 类），与《看门狗》游戏无关。

### 3.6 `claude/takeover-board` 文档分支的补充扫描（本文件所在分支）

对 `pico-space-pro-kit-claude` worktree 的 `docs/` 补充扫描发现：霍格沃茨/Hogwarts/哈利波特/Lumos/奶龙/奶蛙 等词**只出现在文档车道的研究/脑暴与交接文档中**，集中在 [`research/claude-brainstorm/vr-games-memes.md`](research/claude-brainstorm/vr-games-memes.md)（约 30 处，全部是 IP 风险分析与原创替代设定）、[`research/claude-sweep/creator-platforms.md`](research/claude-sweep/creator-platforms.md)（:283,:293,:323,:376,:415 等选题与红线）、[`research/claude-sweep/launch-buzz.md`](research/claude-sweep/launch-buzz.md)（:22,:182,:224 引用公开报道）、[`handoff/GAPS_ideas-ecosystem.md`](handoff/GAPS_ideas-ecosystem.md)（:134,:140）、[`handoff/MASTER_BACKLOG.md`](handoff/MASTER_BACKLOG.md)（T47）以及本文件。Git pickaxe 证实这些词在 `pico-space-pro-kit` 仓历史中仅随 `claude/takeover-board` 的 docs 提交（如 `ebf1d2f`）出现，五个应用仓的代码分支与历史中**没有** Hogwarts/奶龙/奶蛙 产品实现（`git log --all -S` 只读核查）。

处置：这些 D 类分析文档保留（它们是合规论证与选题记录，且已自带「原创同构、不使用受保护名称」红线）；不需要为扫净而删除研究记录。若 `claude/takeover-board` 将来开 PR 合入 `main`，PR 描述可说明文档中的 IP 词均为带出处的分析引用。

---

## 4. 仓库描述、Release 与 PR 文案变更

以下 GitHub 写操作（`gh repo edit`、`gh release edit`、发新 Release、改 PR）均属外部写动作，**本任务未执行**；按 [`handoff/GAPS_ideas-ecosystem.md`](handoff/GAPS_ideas-ecosystem.md) 第 140 行与协作规则，需用户明确授权后由用户本人或 Codex 执行。当前线上文案为 2026-12-04 `gh` 只读查询结果。

### 4.1 仓库描述（`gh repo view Boulea7/<repo> --json description`）

| 仓库 | 当前描述（实测） | 建议处理 |
|---|---|---|
| `gazedrop-xr` | `Kiroshi Gaze-Lock LAN AirDrop, Optical Object Scanner & Trisolaran AI Agent Context Telepathy for PICO Space Pro (PICO OS 6 Spatial Compose + WebSpatial 2.0 + Go Daemon & MCP)` | 改为第 3.2 节候选描述（OptiScan + Agent Context Capsule Relay） |
| `neon-coaster-xr` | `NEON COASTER 2077 x ARCANE EXPRESS — Dual-world 90fps WebXR VR/MR interactive roller coaster for PICO Space Pro (offline APK + WebXR)` | 改为：`Neon Coaster XR — Rainline City, Arcane Castle & Tidepost Run: three-route 90fps WebXR VR/MR roller coaster for PICO Space Pro (offline APK + WebXR, MIT)`；若决定 Arcane 也换名，把 `Arcane Castle` 换成 `Aetherkeep` |
| `netsight-mr` | `NetSight MR — Mixed Reality Multi-Protocol LAN Device Radar, Hardware-Decoded Floating Video Windows & Smart-Home Deck for PICO Space Pro (PICO OS 6)` | 已干净，保留 |
| `holovoice-xr` | `HoloVoice XR — 100% Offline On-Device ARM64 Spatial Per-Speaker Live Subtitles, CAM++ Diarization & Bilingual Translation for PICO Space Pro (PICO OS 6)` | 已干净，保留 |
| `pico-space-pro-kit` | `Geek toolkit for PICO Space Pro: rootless Go SSHD, WireGuard P2P tailcat, Tailscale bootstrap, and spatial capture utilities`（线上描述含设备代号，此处略去） | 无 IP 词，保留 |

授权后命令模板（示例，执行前再核对）：

```bash
gh repo edit Boulea7/gazedrop-xr --description "GazeDrop XR — consent-first look-to-lock LAN AirDrop, optical object scanner & AI Agent Context Capsule relay for PICO Space Pro (Spatial Compose + WebSpatial + Go daemon & MCP, MIT)"
gh repo edit Boulea7/neon-coaster-xr --description "Neon Coaster XR — Rainline City, Arcane Castle & Tidepost Run: three-route 90fps WebXR VR/MR roller coaster for PICO Space Pro (offline APK + WebXR, MIT)"
```

### 4.2 Release 文案与资产

| 仓库 / Release | 实测 IP 内容 | 建议 |
|---|---|---|
| `gazedrop-xr` `v0.1.0`（[链接](https://github.com/Boulea7/gazedrop-xr/releases/tag/v0.1.0)） | 标题含 Kiroshi/Trisolaran；正文 Kiroshi×3、三体×1、Sophon×1；资产含旧 APK×2、banner×2、showcase mp4、daemon tar | 首选：清理分支合并后发 `v0.2.0`（新 APK/banner/视频按新品牌重建）；同时 `gh release edit v0.1.0` 改标题/正文去 IP 词，并在正文顶部加：`> 说明：本版本为早期实验主题（含第三方作品风格化命名），功能已由 v0.2.0 的原创品牌版本取代；早期 IP 主题实验归档见仓库 noncommercial/ip-learning 分支。` 旧 APK 资产是否删除需用户决策（删除会使旧链接 404；保留+告知更稳） |
| `netsight-mr` `v0.2.0`（[链接](https://github.com/Boulea7/netsight-mr/releases/tag/v0.2.0)） | 标题含 Kiroshi Optics；正文 Kiroshi×3、ctOS×1；资产含旧 APK×2、banner×2、showcase、bridge tar | 同上：发清理后的 `v0.2.1`/`v0.3.0`；编辑旧 Release 标题为 `NetSight MR v0.2.0 — Real Multi-Protocol LAN Scanner, Media3 HW Video & Cyber Optics` 并替换正文词；加取代说明 |
| `neon-coaster-xr` `v0.1.0`（[链接](https://github.com/Boulea7/neon-coaster-xr/releases/tag/v0.1.0)） | 标题本身干净（`Dual-World 90 FPS VR/MR Coaster...`）；正文 2077×2、Night-City×1、Arcane×1、魔导×1；资产 `neon-coaster-xr-v0.1.0.apk` 是改名前包（与 [`handoff/GAPS_ideas-ecosystem.md`](handoff/GAPS_ideas-ecosystem.md) 第 134 行一致；机上旧包版本另见质量门文档，待实测） | 完成 T47 扫净与重建后发 `v0.2.0`（Rainline 全 ID 改名 + 新路线卡素材 + 新 APK/banner/视频）；编辑 v0.1.0 正文把 `Night-City 2077` 改为 `Rainline City` 并加取代说明；比赛提交必须用 v0.2.0 包 |
| `holovoice-xr` `v0.2.0` | 标题/正文无 IP 词 | 仅随 README 一行改动发不发版均可；下次发版带上 README 修正 |
| `pico-space-pro-kit` `v0.3.0` | 标题/资产为工具链与七应用展示片，Release 正文未扫到核心词（本次仅扫标题与资产名；正文如需可再核） | 下次发版时同步 3.5 的文档/帮助文案 |

Release 资产中的 banner 与 showcase 视频是图像/视频，可能含旧品牌字样或旧主题画面（如 Kiroshi HUD、Night City 招牌），**必须重建并人工抽帧核对**（待实测）；不能只改文案。

### 4.3 PR 正文

- 五个仓 PR #1 正文经词表扫描：仅 `neon-coaster-xr#1` 含新名 Rainline/雨线/Arcane（无旧 IP 词）；其余四个 PR 正文 0 命中
- 建议 Codex 在各 PR 描述中补一段「IP 改名」说明：列出本映射对应提交、兼容别名策略、测试结果；Neon PR #1 正文已有「旧链接仍可打开、v1 存档保留分数/时长/称号」的用户层兼容说明（原文与计数见 3.1），只需补内部 `nightCity2077` 别名与 `cyber_netrunner` 称号迁移机制、测试结果，避免重复表述。PR 评论/正文更新属外部写动作，按授权流程执行

---

## 5. Codex 编辑状态与协作边界（交接标记）

| 仓库 | 分支 | PR | 扫描时 HEAD | 分支最近提交（只读 `git log`，2026-12-04） | Codex 编辑状态判断 |
|---|---|---|---|---|---|
| `gazedrop-xr` | `ux/consent-first-sharing` | [#1 OPEN](https://github.com/Boulea7/gazedrop-xr/pull/1) → main | `2693df6` | 2026-12-04 03:12 `feat(sharing): preview and consent to paired text excerpts`；当日 01:41–03:12 连续 10+ 提交 | Codex 活跃编辑中（consent/recovery 线，对应 T44/T45）；本映射 3.2 的文件与其当前改动高度重叠，改名应折入当前分支提交序列 |
| `netsight-mr` | `feat/paired-computer-panel` | [#1 OPEN](https://github.com/Boulea7/netsight-mr/pull/1) → main | `c0b3339` | 2026-12-04 02:51 `docs: show Windows host samples...`；00:44–02:51 连续提交 | Codex 活跃编辑中（Windows 伴侣面板线，T40/T41 方向未定）；3.3 的 i18n/主题文件与其工作树重叠 |
| `neon-coaster-xr` | `feat/station-boarding` | [#1 OPEN](https://github.com/Boulea7/neon-coaster-xr/pull/1) → main | `a82d811` | 2026-12-04 03:17 `Keep station feedback audible...`；02:53 `b38d093` Rainline 改名即 Codex 提交 | Codex 正在执行 T47 改名（显示层已完成）；本映射 3.1 是其扫净验收清单的细化 |
| `holovoice-xr` | `feat/headset-caption-controls` | [#1 OPEN](https://github.com/Boulea7/holovoice-xr/pull/1) → main | `4b3400c` | 2026-12-04 03:47 `Finish the last headset utterance...`；00:35–03:47 连续提交 | Codex 活跃编辑中（字幕控件线）；IP 改动仅 README 一行，可顺手提交 |
| `pico-space-pro-kit` | `feat/white-spatial-starters`（主检出） | [#1 OPEN](https://github.com/Boulea7/pico-space-pro-kit/pull/1) → main | `564f960` | 2026-12-04 03:53 `docs(wireless): distinguish background policy...`；深夜约每 1–2 分钟提交 | Codex 活跃编辑中（工具链/无线/示例线）；3.5 的 `internal/gazedrop/gazedrop.go` 与 docs 可由 Codex 在该分支改；Claude 文档车道在独立 worktree `claude/takeover-board`（HEAD `232b806`，docs 自动同步），两边只通过文档/PR 协调，不互相写工作树 |

状态依据：任务交接说明指定「Codex 正在编辑全部 PR 分支」；只读证据为上述当日凌晨连续提交（提交身份为仓库配置的个人提交身份）、工作流只读摘要 `DIGEST_repos.md`（位于临时目录 `claude-takeover/understand/`，不在仓库内）第 6、52 行（审计窗口 2026-12-04 02:35–02:44 记录 Codex 高频提交且 Neon 13 个未提交改名文件）与 [`handoff/MASTER_BACKLOG.md`](handoff/MASTER_BACKLOG.md) T47 冲突注记「改名是 Codex 刚提交；Claude 验证+重建物料，不抢分支；历史改写需授权」。

协作规则（建议）：

1. 本文件是映射规格，代码补丁由 Codex 在五个 PR 分支按第 3 节执行；Claude 不直接改五个应用仓代码
2. 行号是 2026-12-04 扫描快照，Codex 工作树在持续变化；补丁以**符号名/字符串**为锚（如 `KiroshiScanResult`、`themeCyber`、`nightCity2077`），不要依赖行号
3. 每个仓一个改名提交序列（标识符重命名 + 文案 + 测试 + 素材名），提交信息注明 `IP rename: ...`；与在途功能提交分开或按 Codex 既有节奏合并，避免冲突
4. 改完由 Claude 按第 7 节命令复验扫净与测试，再决定合并/发版；GitHub 写操作与历史改写必须先获用户授权

---

## 6. 非商业学习分支方案（IP 主题实验归档）

目标：保留早期 IP 主题实验的代码、素材与历史可追溯性，同时让 `main` 与参赛/发布分支彻底去 IP 化；与 [`handoff/GAPS_ideas-ecosystem.md`](handoff/GAPS_ideas-ecosystem.md) 第 140 行提出的 `noncommercial/ip-learning` 分支方案一致并细化。

### 6.1 推荐结构：每仓一个 `noncommercial/ip-learning` 分支 + 归档标签

对 `neon-coaster-xr`、`gazedrop-xr`、`netsight-mr` 三个有实质 IP 品牌的仓（`holovoice-xr` 仅一行引用、`pico-space-pro-kit` 的 IP 词在研究文档，可不建或仅在 kit 建文档归档分支）：

1. 在**改名前最后一个公开提交**上建分支并打归档标签（只读核查的参考点）：
   - `neon-coaster-xr`：归档点 `406e6be`（`b38d093` 改名提交的父提交，含完整 Night-City 2077 世界与旧素材）；Release 标签 `v0.1.0`=`ab339df` 同为改名前发布点；初始提交 `f379fe0` 提交信息即含 `Night-City 2077 x Arcane Express`
   - `gazedrop-xr`：归档点 `031f75b`（`v0.1.0` 标签指向，提交信息含 Kiroshi；pickaxe 显示 Kiroshi/歧路司 经 `0040b19` 初始发布、`031f75b` 展示包、`f6f2bf7`、`32332b8` 演进）
   - `netsight-mr`：归档点 `324d48d`（`v0.2.0` 标签，标题含 Kiroshi Optics）；关键提交 `1e5ab73`（v0.2.0 初始 Kiroshi 光学）、`67267ef`（参赛 KIT）、`b091ee5`（Kiroshi 网格修复）
2. 分支根目录放 `IP_LEARNING_NOTICE.md`（或 `docs/IP_LEARNING_NOTICE.md`），要点：
   - 本分支仅用于个人学习、技术归档与互操作研究，**非商业、不参赛、不上架商店、不公开营销分发**
   - 分支内出现的第三方名称、角色、美术、音频、商标归各自权利人所有（CD PROJEKT RED、Ubisoft、Warner Bros. Discovery 等 Harry Potter 体系权利方、第七印象文化传媒等；权利方清单与来源见 [`research/claude-brainstorm/vr-games-memes.md`](research/claude-brainstorm/vr-games-memes.md) 第 569 行）；MIT 许可仅覆盖本项目自有代码，**不授权任何第三方商标或素材**
   - 不重新上传/分发第三方受保护图片、海报、视频、APK；旧 Release 资产保留在 GitHub Release 历史中并加取代告知，不在本分支新增二进制大文件
   - 若权利人或平台提出异议，维护者将删除该分支/标签并配合处理
   - 本分支不接受以商业发布为目的的合并/PR；去 IP 化的主线在各 PR 分支与 `main`
3. 分支从公开仓推送后同样公开可见——它的作用是**显式隔离与声明用途**，不是隐藏历史（Git 历史中商标词仍在，且已被 fork/缓存的可能性存在）

### 6.2 备选结构

| 方案 | 做法 | 优点 | 风险/成本 | 建议 |
|---|---|---|---|---|
| A. 每仓 `noncommercial/ip-learning` 分支 + 声明（推荐） | 见 6.1 | 零历史改写、与 GAPS 方案一致、Codex 可直接建 | 分支公开仍含旧词；需维护声明 | **现在执行**，配合旧 Release 告知 |
| B. 独立私有归档仓 | 新建私有仓 `ip-experiments-archive`，导出三仓改名前快照 tarball + 清单（仓名/提交 SHA/Release 资产链接/词表） | 主线仓与 IP 分支分离；可控制访问 | 需新建仓（写操作+授权）；快照不含 Git 历史或需 `git bundle` | 作为 A 的补充，适合长期留存素材与旧 APK 清单 |
| C. 历史改写清除（`git filter-repo` 重写含词提交 + 强推） | 从所有分支历史移除 Kiroshi/2077 等串与旧文件名 | 公开历史最干净 | 改写已推送历史、五个 PR #1 与 worktree 全部需 rebase、Release tag/资产与提交关联失效、GitHub 缓存/fork 仍可能留存；MASTER_BACKLOG T47 已注「历史改写需授权」 | 仅在用户/法务明确要求时，赛后单独评估；赛前不动 |
| D. 什么都不做 | 仅改主线 | 最省事 | 赛事 IP 驳回/商店拒审/商标投诉风险仍在（GAPS M4 已判 P0） | 不建议 |

### 6.3 素材与实验盲区

- [`handoff/GAPS_ideas-ecosystem.md`](handoff/GAPS_ideas-ecosystem.md) 第 135、141 行记录：本机素材库中 `pico-asset-library/cyber-fan/`（OGA cyberpunk 包与 GitHub HUD kits）只有零散 License.txt、无 manifest 分级，可能含 CC-BY/NC 或 IP 衍生素材，且**尚无项目引用**。处置：在学习分支/归档区登记并补 LICENSE 识别（CC0/CC-BY/OGA-BY/NC/QAL 分级）；NC 与 IP 衍生素材禁入参赛/付费包；四个应用随包资产按 Neon `game/public/assets/coaster-world/CREDITS.md` 模式补 `THIRD_PARTY_NOTICES`
- 奶龙/奶蛙/霍格沃茨主题**没有产品代码或素材**进入五个仓（3.6 节证据）；相关原创设定（黄团、雾堡、新霓城）在文档车道，属于未来新项目的合规起点，不需要归档分支
- 旧 Release 的 APK/banner/mp4 是 IP 主题的实际发布物，归档以「Release 历史 + 告知」为主；不要把旧 APK 提交进学习分支 Git

---

## 7. 给 Codex 的执行与验收清单

建议顺序（与赛事 2026-12-19 窗口和 T47 对齐；具体日期以 [`docs/CONTESTS_AND_AWARDS.md`](CONTESTS_AND_AWARDS.md) 与 [`docs/DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md) 最新口径为准）：

1. **Neon（T47，P0）**：按 3.1 完成 `nightCity2077→rainlineCity` 全标识符/文件/深链/测试/Android 回退改名；加 legacy alias 与称号 id 迁移；改两处种子；重命名并替换 `night-city.webp`；重建 `rainline-city.webp` 引用；跑 `tsc` + 全部 vitest + CI；重建 bundle 与离线 APK；人工核对路线卡/海报/视频画面；发 v0.2.0 并更新 v0.1.0 说明
2. **GazeDrop（P0）**：按 3.2 做 Kiroshi→OptiScan/光鉴 与三体族→Relay/胶囊 两套重命名（Go 类型 + proto 重生成 + Kotlin data class/Codec/ApiClient + TS 类型 + i18n 中英键值 + CSS/AGSL 资源名 + PROTOCOL/SKILL/MCP 描述 + 测试夹具）；`go build ./... && go test ./...`、Android `testDebugUnitTest`/`assembleDebug`、web `tsc`/vitest/build；核对 MCP 工具描述与 `gazedrop mcp` 输出
3. **NetSight（P0）**：按 3.3 做 Kiroshi→Cyber Optics、ctOS→Metro Frost 主题改名（web i18n/CSS 类名/组件、Android strings/i18n/Shader 函数/诊断卡/主题枚举、capture 脚本输出名、KIT 与 README 双语）；同步改 `adapters_test.go` 夹具；跑 web 测试、Android 单测、bridge Go 测试；重新生成演示截图（`capture-demo.mjs`）并核对 `docs/media`
4. **HoloVoice（P2）**：改 `README.md:269` 一行
5. **Kit（P1）**：按 3.5 改 `internal/gazedrop/gazedrop.go` 帮助、`skills/spacepro-zero-to-hero/SKILL.md`、`README.md` 生态表、两份 docs（CONTESTS/PLAYBOOK/TOP_IDEAS/PITFALLS）的 branding 句；保留 C 类技术标识符；跑 kit CI（Go `-race`、spatial-lint、Markdown 本地链接与 zero-leak 检查，仓内有 `scripts/zero-leak-audit.sh`）
6. **GitHub 面（需用户授权）**：改两个仓库描述（4.1）；编辑三个旧 Release 文案并加取代说明；清理版发新 Release 并重建资产；更新五个 PR 正文改名段
7. **归档（需用户授权建分支/标签）**：按第 6 节建 `noncommercial/ip-learning` 分支与归档标签、放声明
8. **扫净验收命令**（每个仓改名后执行；期望：除兼容白名单与 D 类文档外 0 命中）：

```bash
rg -n -i --hidden \
  -g '!.git' -g '!node_modules' -g '!build' -g '!dist' -g '!.gradle' \
  -g '!package-lock.json' -g '!*.png' -g '!*.jpg' -g '!*.webp' -g '!*.mp4' -g '!*.apk' \
  "Kiroshi|歧路司|岐路司|Arasaka|荒坂|Militech|Cyberpunk 2077|2077|Night[- ]City|夜之城|霓虹夜城|ctOS|Watch Dogs|Hogwarts|霍格沃茨|Harry Potter|哈利波特|Lumos|奶龙|奶蛙|Trisolaran|Sophon|三体|智子|面壁者|Netrunner|Quickhack" .
```

允许残留清单（白名单，需在验收报告中逐条说明）：Neon 的 `LEGACY_TRACK_ALIASES`/v1 存档迁移谓词与对应迁移测试（`leaderboard.ts:123`、`physicsAndModes.test.ts:516-530`）；历史评审文档 `docs/handoff/reviews/neon-1.md`；研究/交接文档中的分析引用（kit 文档车道）；本映射文件自身；C 类硬件/看门狗技术词。

9. **真机与发布物核对（待实测）**：清理后四个新 APK 装到 PICO Space Pro（只读 adb 与安装由设备窗口统一安排），核对应用内中英文案无旧词、主题切换正常、旧深链兼容；重建 banner/截图/showcase 并抽帧 OCR/目视；Release 资产哈希与构建对应；赛事提交包与 KIT 描述一致

---

## 8. 待核实与未决项

| 项 | 状态 | 说明 |
|---|---|---|
| 新命名最终选择（OptiScan/光鉴、Relay/接力、Metro Frost、Arcane 是否保留） | 待用户/产品决策 | 本映射给默认主名与备选；确认后 Codex 一次性替换 |
| 图片/海报/视频/APK 内 IP 视觉与内嵌文字 | 待实测 | 本次只做文本与文件名扫描；`night-city.webp` 画面、旧 banner/showcase/APK 需人工看图、抽帧、解包核对 |
| GitHub 描述/Release/PR 写操作 | 未执行，待用户授权 | 本任务仅用 `gh` 只读查询；命令模板见第 4 节 |
| 历史改写（方案 C） | 未决策 | 需用户与法务判断；T47 已注需授权 |
| `vibelab.yaml` stage id 改名对平台已提交清单的影响 | 待实测 | GazeDrop `GazeDropSophonStage`、Neon 标签字段改后需对照 Vibe Lab 提交后台 |
| Neon 种子常量改动对程序化城市场景/音乐的影响 | 待实测 | 测试不钉死具体布局；改后跑测试并目视对比 |
| 头显上当前安装的旧包版本 | 待实测 | GAPS/质量门记录机上为改名前包；需设备窗口用只读 adb 核对版本与文案 |
| 商标/著作权法律风险结论 | 非法律意见 | 本文件只做工程清理映射；赛事规则与商标风险以平台审核和法务意见为准 |
| 各仓测试当前实际用例数与 CI 状态 | 部分已实测 | 本文引用的 38 个 Neon 测试等数字来自 [`handoff/MASTER_BACKLOG.md`](handoff/MASTER_BACKLOG.md) T47 与审计摘要（2026-12-04 02:35–02:44 窗口）；2026-12-04 核查在 Neon HEAD `a82d811` 实跑 `npx vitest run` 为 4 文件 44 用例全部通过；其余仓执行前以 `package.json`/CI 实时结果为准 |

---

## 9. 来源索引

- 本仓文档：[`handoff/GAPS_ideas-ecosystem.md`](handoff/GAPS_ideas-ecosystem.md)（M4 IP 现状证据与隔离方案，第 126-146 行）、[`handoff/MASTER_BACKLOG.md`](handoff/MASTER_BACKLOG.md)（T44/T47，第 53、122 行）、[`CONTESTS_AND_AWARDS.md`](CONTESTS_AND_AWARDS.md)、[`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md)、[`COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md)、[`TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md)、[`ECOSYSTEM_AND_REVIEWS.md`](ECOSYSTEM_AND_REVIEWS.md)、[`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)、[`PLAYSTATION_AND_BEYOND_VISION.md`](PLAYSTATION_AND_BEYOND_VISION.md)、[`research/claude-brainstorm/vr-games-memes.md`](research/claude-brainstorm/vr-games-memes.md)（IP 红线与原创命名）、[`research/claude-sweep/creator-platforms.md`](research/claude-sweep/creator-platforms.md)、[`research/claude-sweep/launch-buzz.md`](research/claude-sweep/launch-buzz.md)；评审产物 `docs/handoff/reviews/neon-1.md`（在主检出工作树中，为并行评审写入的未跟踪文件，本分支暂不存在，故不作相对链接）
- 只读审计摘要：`/tmp/claude-takeover/understand/DIGEST_repos.md`（审计窗口 2026-12-04 02:35–02:44，Codex 活动与 Neon 改名 WIP 记录；该文件在临时目录，不在仓库内）
- 五个公开仓与 PR/Release：
  - https://github.com/Boulea7/neon-coaster-xr （[PR #1](https://github.com/Boulea7/neon-coaster-xr/pull/1)、[v0.1.0](https://github.com/Boulea7/neon-coaster-xr/releases/tag/v0.1.0)）
  - https://github.com/Boulea7/gazedrop-xr （[PR #1](https://github.com/Boulea7/gazedrop-xr/pull/1)、[v0.1.0](https://github.com/Boulea7/gazedrop-xr/releases/tag/v0.1.0)）
  - https://github.com/Boulea7/netsight-mr （[PR #1](https://github.com/Boulea7/netsight-mr/pull/1)、[v0.2.0](https://github.com/Boulea7/netsight-mr/releases/tag/v0.2.0)）
  - https://github.com/Boulea7/holovoice-xr （[PR #1](https://github.com/Boulea7/holovoice-xr/pull/1)、[v0.2.0](https://github.com/Boulea7/holovoice-xr/releases/tag/v0.2.0)）
  - https://github.com/Boulea7/pico-space-pro-kit （[PR #1](https://github.com/Boulea7/pico-space-pro-kit/pull/1)、[v0.3.0](https://github.com/Boulea7/pico-space-pro-kit/releases/tag/v0.3.0)）
- 扫描证据：2026-12-04 对五个仓工作树的 `rg`/`find`/`git log --all -S`/`git tag` 只读扫描（命令见第 1、7 节）；GitHub 元数据经已登录 `gh` 只读查询
- 公开视频来源（仓内 README 已引用）：极客湾 2026-12-02 PICO Space Pro 首发评测 `https://www.bilibili.com/video/BV1KJkvzvEfP`（`07:20–07:59` 段展示赛博朋克/看门狗风格 MR 原型；本映射仅将其作为背景事实引用）
