# IP 与商标口径清理映射 / IP & Trademark Cleanup Map

> **Status / 状态**：工程清理映射，不是法律意见。本文件记录公开仓库门面（README、`docs/`、`skills/`、`docs/media/`、`store/`）与 README 所列伴侣开源仓中第三方题材词的分类、原创替换命名与清理清单。商标是否构成侵权、已发布 Release 与历史提交是否必须改写，由项目负责人结合赛事与商店规则、必要时咨询法务后拍板（迭代待办 U9）。
>
> Updated / 更新：2026-12-04（分区 E 第二轮，任务 T30）。扫描口径与结论来自当日只读复扫；外部伴侣仓的行号锚点属于各仓自身，本文只保留跨仓结论与命名契约。

## 1. 背景与本轮处置

迭代待办 T30（对应 UX 评审 X7/R8、门面密度约束）指出：README 首屏主图曾是 `docs/media/pico-space-pro-ecosystem-showcase-preview.webp`——一张信息密集的霓虹城市合成帧，像素内烤入了第三方虚构题材的专有名称（旧版 Neon Coaster 的 "Night City 2077" / "霓虹夜城 2077" 标题与徽章）。该图同时是 v0.3.0 生态集锦视频的预览帧。

本轮在本仓（`pico-space-pro-kit`）已完成的门面处置：

1. **新 hero**：README 顶部主图换为仓内原创示例 Echo Garden（`docs/media/echo-garden-play.webp`，1280×800，无第三方 IP 元素），链接到 [`examples/echo-garden/README.md`](../examples/echo-garden/README.md)。
2. **作品画廊**：README 新增「Works & Interfaces — Example Gallery（作品与界面画廊）」，以 13 张仓内成品渲染帧覆盖 Echo Garden、Perspective Postcards、Tracing Table、Parallax Studio、Point Ruler 与 WebSpatial Material Lab；全部图片为仓内自有示例的真实渲染。
3. **霓虹帧移位并标注**：旧霓虹合成帧从首屏 hero 移到「Community games, companion apps and the v0.3.0 showcase reel」小节，保留为 Release 视频的 tracked 预览资产，但图注与引用表明确标注其为 **pre-rename（改名前）皮肤**，并链接本映射。
4. **README 文案去品牌化**：架构图与生态表中把 `Trisolaran`、`Kiroshi`、`"面壁者 vs 三体人"`、`Night-City 2077` 等用作自家产品修饰的词改为功能描述与原创名（Gaze-Lock AirDrop / optical-scan、Rainline City / 雨线城等），并在生态表后加品牌清理说明。
5. **`store/` 素材库**：T28 入库的 25 件商店素材（`store/gazedrop/`、`store/tracing-table/`）经逐张脱敏审查，画面为统一纯白玻璃原创皮肤（例如 GazeDrop 宽海报仅含自有 Logo、「空间收件箱」文案与公共领域沙丘照片），台账见 [`store/LEDGER.json`](../store/LEDGER.json) 与 [`store/README.md`](../store/README.md) 第 4 节。

尚未完成、需后续轮次或负责人决策的部分见第 6、7 节（像素内旧品牌素材重建、外部伴侣仓代码与 Release 资产收口、历史改写授权）。

## 2. 词项分类原则

| 类别 | 词例 | 处置原则 |
| --- | --- | --- |
| **A. 他人商标 / 专有名称，被用作自家功能名、主题名或卖点** | Kiroshi / 歧路司 / 岐路司（《赛博朋克 2077》义眼体系）、Cyberpunk 2077 / 2077 / Night City / 夜之城 / 霓虹夜城、Arasaka / 荒坂、Militech、Netrunner / Quickhack / Edgerunners / Silverhand、ctOS / Watch Dogs / 看门狗（《看门狗》城市中控体系）、Hogwarts / 霍格沃茨 / Harry Potter / 哈利波特 / Lumos、奶龙 / 奶蛙等热梗角色、Trisolaran / Sophon / 智子 / 三体 / 面壁者（《三体》体系） | 产品代码标识符、用户可见文案、仓库描述、Release 说明、参赛材料、商店文案全部改为原创名；历史提交与旧 Release 资产按第 7 节归档/告知方案处理，不静默改写已发布物 |
| **B. 通用题材词 / 类型语言** | `cyberpunk`（赛博朋克，作为风格/主题键）、`synthwave`、`arcane`（形容词「神秘的」）、霓虹 / 雨夜 / 青色 HUD / 魔法城堡等通用母题 | 可保留。题材、玩法机制与通用视觉语言不受商标保护；保留风格词，清除专有名称 |
| **C. 指示性 / 技术标识符（nominative use）** | `Nintendo` / `PlayStation` / `Sony`、内核配置 `CONFIG_HID_NINTENDO`、USB VID `057e`、设备名 `Nintendo Switch Pro Controller`、「看门狗」指硬件 watchdog 复位 | 保留，不得改名：这些是兼容性检测与内核/USB 标识符，改名会破坏功能。依据 [`PLAYSTATION_AND_BEYOND_VISION.md`](PLAYSTATION_AND_BEYOND_VISION.md) 与 `internal/gaming` 的手柄识别代码 |
| **D. 研究 / 评审 / 合规分析中的引用** | 本映射、`docs/research/`、`docs/reviews/`、`docs/compliance/`、`docs/handoff/` 中带出处的 IP 词讨论 | 保留。这些是合规分析与事实记录，不是产品 branding；公开文档中对公开作品的评论性引用保留来源链接，不暗示官方关联 |

## 3. 统一原创命名表

命名目标：保留「赛博光学扫描 / 霓虹雨夜城市 / 魔法城堡 / 跨机 Agent 接力」的情绪与功能联想，但不使用任何他人专有名称。主名与各仓已落地的原创命名体系（Rainline City、Arcane Castle、Tidepost Run、Cyber-Sigil、黄团、Fogkeep）一致。

| 旧 IP 词（出处体系） | 建议主替换（中文 / 英文） | 代码标识符方向 | 备选 | 已在仓内使用的原创名 |
| --- | --- | --- | --- | --- |
| Kiroshi / 歧路司 / 岐路司（赛博朋克义眼扫描） | **光鉴 / OptiScan** | `KiroshiScan*` → `OptiScan*`；i18n 键 `kiroshiScan*` → `optiScan*`；CSS/Shader `kiroshi-*` → `opti-scan-*` | 瞳鉴 / LumenLens；虹膜镜 / Iriscope | 视觉词 `Cyber Optics / 赛博光学` 可作主题风格名保留 |
| Trisolaran / Sophon / 智子 / 三体 / 面壁者（《三体》体系，GazeDrop 互传与胶囊叙事） | **接力 / Relay**；功能仍称 **Agent Context Capsule / 上下文胶囊** | `GazeDropSophonStageScreen` → `GazeDropRelayStageScreen`；`SophonOpticsShaders` → `GazeOpticsShaders`；资源名 `sophon_*` → `relay_*`；`TRISOLARAN TELEPATHY` → `AGENT CAPSULE RELAY` | 心桥 / MindMesh；邮路 / Courier（注意与 Neon 的 Tidepost 邮路区分） | 协议名 `.agctx.json` 不变；`Cyber-Sigil / 4 符号赛博印记` 是原创机制名，保留 |
| NetSight 主题 `Kiroshi`（`themeCyber:'Kiroshi'`、`KIROSHI OPTICS`） | **赛博光学 / Cyber Optics** | 主题 id `cyber-optics`；`KiroshiRadarBackdrop` → `CyberOpticsRadarBackdrop`；`kiroshi-*` CSS → `cyber-optics-*` | Neon HUD / Neon Optics | 枚举 `CYBER_OPTICS` 已存在于 NetSight 模型层，只需改显示名与注释；中文资源中的异体字 `岐路司` 与 `歧路司` 同指，须一并改 `赛博光学` |
| NetSight 主题 `ctOS` / Watch Dogs（看门狗城市中控） | **都市霜白 / Metro Frost** | 主题联合类型 `'ctos-minimal'` → `'metro-frost'`；Android 枚举 `CTOS_MINIMAL` → `METRO_FROST`；i18n 键 `themeCtos*` → `themeMetro*`；测试断言同步 | CityPulse / 城脉；CivicOS | 白/青 Cloud Crystal 配色与 Hold-to-Breach 安全环均为原创实现，保留；主题为内存态，改 id 无存档迁移 |
| Neon 世界 `Night City 2077` / `nightCity2077` / 霓虹夜城 2077 | **雨线城 / Rainline City**（改名显示层已在伴侣仓特性分支落地） | TrackId `nightCity2077` → `rainlineCity`；世界文件 `nightCity2077.ts` → `rainlineCity.ts`；称号 id `cyber_netrunner` → `rainline_ace`；深链与 scheme 白名单经 legacy 映射接受旧链 | 新霓城 / NEO-NEON | `雨线城 / Rainline City`、`雨线王牌 / Rainline Ace` 已在伴侣仓 i18n 与测试中落地；v1 存档迁移测试保留 |
| Neon 城堡世界 `Arcane Castle / 魔导城堡`（原 Hogwarts Express 式主题的替换名） | 建议**保留** Arcane Castle / 魔导城堡（`arcane` 为通用形容词，且已在 README、测试、海报与三路线文案使用）；若要求零碰撞则改 **秘堡星夜快线 / Aetherkeep Express** | `arcaneCastle` 标识符可保留；若改则全量 `arcaneCastle` → `aetherkeep` | Mystic Keep / 魔导星堡；雾堡 / Fogkeep Academy | `Arcane Castle Express / 魔导城堡星夜快线` 已广泛使用 |
| 奶龙 / 奶蛙式热梗实验（当前无产品代码） | 原创角色 **黄团 / Huangtuan**、候选产品 `meme-museum-xr` | 不使用 `奶龙`/`奶蛙`/`奶` 系商品名与官方形象 | 抽象萌物 / 名画修复师方向 | 已确立「原创同构」策略；Meme Museum 以公有领域名画 + 原创角色实现 |
| Hogwarts / 霍格沃茨式魔法实验（当前无产品代码） | **雾堡魔法学院 / Fogkeep Academy**，四院与咒文全部原创 | 不使用校名、院名、专有咒语 | — | 红线与原创设定已在调研文档列出 |

**命名决策点（需项目负责人确认后由各仓执行者落补丁）**：GazeDrop 扫描品牌最终用 `OptiScan/光鉴` 还是备选；GazeDrop 接力层最终用 `Relay/接力` 还是备选；Neon 的 `Arcane` 是否保留。本映射默认按主名执行。

## 4. 本仓公开面的扫描与复验方法

文本扫描（在仓库根目录执行；词表可按第 2 节分类增删）：

```bash
rg -n -i --hidden \
  -g '!.git' -g '!node_modules' -g '!build' -g '!dist' -g '!.gradle' \
  -g '!Pods' -g '!DerivedData' -g '!target' -g '!out' -g '!.next' \
  -g '!package-lock.json' -g '!yarn.lock' -g '!pnpm-lock.yaml' \
  -g '!*.png' -g '!*.jpg' -g '!*.jpeg' -g '!*.webp' -g '!*.gif' -g '!*.ico' \
  -g '!*.ttf' -g '!*.otf' -g '!*.woff*' -g '!*.mp3' -g '!*.mp4' \
  -g '!*.zip' -g '!*.jar' -g '!*.aar' -g '!*.apk' \
  "Kiroshi|歧路司|岐路司|Arasaka|荒坂|Militech|Cyberpunk 2077|Night City|夜之城|ctOS|Watch Dogs|Hogwarts|Harry Potter|Lumos|奶龙|Trisolaran|Sophon|三体|智子|面壁者|Netrunner|Quickhack|Edgerunners|Silverhand" .
```

补充检查：

- 按文件名扫描（如 `nightCity2077.ts`、`night-city.webp`、`GazeDropSophonStageScreen.kt`、`SophonOpticsShaders.kt` 一类）；
- `git log --all -S<词>` 检查全部历史；
- 用 `gh repo view` / `gh pr list` / `gh release list` / `gh release view` 只读核对 GitHub 仓库描述、PR 正文与 Release 文案/资产；
- **像素内文字**：文本扫描与 `scripts/zero-leak-audit.sh`（按行文本模式、对二进制 `grep -I` 跳过）都无法发现烤进图片/视频的字样。媒体替换后须逐张目视并对关键帧做 OCR 复核；商店素材以 [`store/validate-store-assets.mjs`](../store/validate-store-assets.mjs) 的命名/尺寸/哈希台账 + 人工脱敏审查为准。

> 说明：本仓 `docs/` 下的调研、评审与合规文档（含本轮归并的 `docs/research/`、`docs/reviews/`、`docs/compliance/`、`docs/handoff/`）按第 2 节 D 类保留 IP 词的分析性引用；这些文件不构成产品 branding，且所有外部引用均指向公开来源。

## 5. 伴侣仓清理状态摘要（2026-12-04 只读扫描）

五个公开仓（`gazedrop-xr`、`netsight-mr`、`neon-coaster-xr`、`holovoice-xr` 与本仓）的核心词扫描结论（行/文件为当日 ripgrep 口径，含异体字补收）：

| 仓库 | 核心词命中（行 / 文件） | 主要词项 | 清理优先级与状态 |
| --- | --- | --- | --- |
| `gazedrop-xr` | 217 / 29 | Kiroshi、Sophon、Trisolaran、三体、智子、面壁者、Arasaka | P0：两层 IP 品牌嵌入代码标识符与文案；命名契约见第 3 节，补丁在各仓自己的 worktree/PR 执行 |
| `netsight-mr` | 163 / 31（补入异体字 `岐路司` 后） | Kiroshi、ctOS（含 `themeCtos`/`CTOS_MINIMAL` 标识符）、Quickhack、Watch Dogs、Cyberpunk 2077、异体字 `岐路司` | P0：双主题品牌 + 参赛卖点；显示名与标识符需同步迁移并保留测试 |
| `neon-coaster-xr` | 56 / 17 | `2077`（多为 `nightCity2077` 标识符）、Netrunner、Night City；另有观察词 Arcane 与裸 Cyberpunk（B 类题材词） | P0：用户可见显示层已在特性分支改名 Rainline City/雨线城；内部 ID、深链、文件名、种子、素材与旧 Release 资产未扫净 |
| `holovoice-xr` | 1 / 1 | README 交叉链接中 Kiroshi、ctOS 各一次 | P2：一行文档链接措辞 |
| `pico-space-pro-kit`（本仓） | 39 / 8（基点口径，本轮 README 门面已先收口） | 三体、Kiroshi、2077、Trisolaran、面壁者、Night-City、歧路司、智子、ctOS、Cyberpunk | P1：README 门面本轮已处理；`docs/` 分析性引用按 D 类保留；`docs/media/pico-space-pro-ecosystem-showcase-preview.webp` 像素帧待重建（见第 6 节） |

事实核查要点（当日独立复扫）：行数与词频可复现；Neon 改名提交已在其特性分支落地但未合入 `main`，其 `v0.1.0` Release 与标签仍是改名前版本；GazeDrop / NetSight 的 `v0.1.0` / `v0.2.0` Release 资产同样早于改名。GitHub 仓库描述、Release 正文与附件的实际编辑属于外部写操作，需项目负责人授权（迭代事项 U2/U9），本仓代理不操作。

## 6. 媒体像素与发布资产待办（需出图 / 真机或授权）

1. **重建本仓 hero 级预览帧**：`docs/media/pico-space-pro-ecosystem-showcase-preview.webp` 含烤入的旧品牌字样。处置选项：(a) 用 Neon 改名后的 Rainline City 画面重新导出集锦预览帧并替换（需伴侣仓新画面或重新剪辑 v0.3.0 之后的集锦）；(b) 从本仓自有示例重新剪辑一张不含伴侣旧皮肤的门面帧。替换后更新引用与（如适用）`store/` 台账。当前按 T30 口径先移位 + 显式 IP 标注，不再作为首屏 hero。
2. **外部仓旧媒体**：GazeDrop / NetSight / Neon 各仓 `android/assets/`、`docs/media/` 中烤入旧品牌像素的横幅、海报、预览图需重新出图或重新截图，逐张目视 + OCR 核对；旧 Release 附件（APK / banner / mp4）是改名前构建，需重建后人工核对。
3. **真机/商店画面**：最终签名包的佩戴端到端截图与 30 分钟 soak 画面仍属真机待验（见 [`DEVICE_ACCEPTANCE_SPEC.md`](DEVICE_ACCEPTANCE_SPEC.md)）；商店截图/视频中是否含第三方素材或人脸，按 [`store/README.md`](../store/README.md) 第 6 节与素材许可政策复核。
4. **历史与已推送 PR**：已推送 PR 提交历史中的旧词与尾注清洗需要重写历史并强推，属外部写操作，须项目负责人单独授权；在此之前保证此后新提交零尾注、新公开面按本映射收口。

## 7. 关联文档

- README 作品画廊与社区展示小节（本映射的门面入口）：[`../README.md`](../README.md)
- 商店素材约定、台账与脱敏审查记录：[`../store/README.md`](../store/README.md)
- 分发与商店合规（包名、签名、R1001 图标、Vibe Lab）：[`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md)
- 赛事与提交口径：[`CONTESTS_AND_AWARDS.md`](CONTESTS_AND_AWARDS.md)
- 设备验收与媒体脱敏标准：[`DEVICE_ACCEPTANCE_SPEC.md`](DEVICE_ACCEPTANCE_SPEC.md)
- 归并后的合规包、评审与 GAPS 知识库（任务 T34 迁入 `docs/compliance/`、`docs/reviews/`、`docs/handoff/`，迁入后本文件再补可解析链接）
