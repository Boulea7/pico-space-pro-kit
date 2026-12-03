# 资产许可政策与审计规程（ASSET_LICENSE_POLICY）

- 文档位置：`docs/ASSET_LICENSE_POLICY.md`（`pico-space-pro-kit-claude` 仓 `claude/takeover-board` 分支）
- 编制日期：2026-12-04
- 配套工具：`scripts/license-audit.sh`（只读审计，已 `chmod +x`，`bash -n` 与 `shellcheck` 均通过）
- 文档性质：工程许可与 IP 治理政策，**不是法律意见**。商标侵权、著作权风险、赛事与商店规则的最终判断以平台审核、权利方主张和法务意见为准（与 `docs/IP_RENAME_MAP.md:7` 的性质声明一致）。
- 起源：本政策落实 `docs/handoff/GAPS_games-clones.md:239,241,508` 的 M09 缺口（双轨制度主文档 + `scripts/license-audit.sh`）。`GAPS_games-clones.md:241` 给 Claude 泳道规划的产出路径是 `docs/compliance/ASSET_LICENSE_TRACK_POLICY.md`——该路径在本仓与 Codex 检出中均不存在，只是 GAPS 里的计划名，并非已存在过的工作稿；本任务指定 canonical 路径为 `docs/ASSET_LICENSE_POLICY.md`。

---

## 1. 为什么需要这份政策

本项目群有六个独立应用仓（同级检出：`gazedrop-xr`、`holovoice-xr`、`netsight-mr`、`neon-coaster-xr`、`wordspace-xr`、`meme-museum-xr`），其中五个公开仓根 `LICENSE` 均为 MIT，面向 PICO Space Pro 赛事（中国区提交截止 2026-12-19 09:00 UTC+8，见 `docs/research/claude-sweep/free-3d-assets.md:21`）与 PICO 商店。当前素材与 IP 治理有三个已核实的事实：

1. **IP 商标词仍在公开商用面**。2026-12-04 的逐仓扫描与改名映射记录在 `docs/IP_RENAME_MAP.md`：GazeDrop 全量嵌入 Kiroshi/《三体》族品牌（核心词 217 行/29 文件，`docs/IP_RENAME_MAP.md:38`），NetSight 双主题 Kiroshi/ctOS（补异体字 `岐路司` 后 163 行/31 文件，`docs/IP_RENAME_MAP.md:39,59`），Neon 的 `nightCity2077` 内部 ID 与旧素材未扫净（56 行/17 文件，`docs/IP_RENAME_MAP.md:40`），HoloVoice 仅 README 一行交叉链接（`docs/IP_RENAME_MAP.md:41`）。GAPS M4 已将其判为 P0：赛事 IP 驳回/商店拒审/商标投诉风险（`docs/handoff/GAPS_ideas-ecosystem.md:134,137`）。
2. **素材台账只有两个样板**。Neon 的 Tidepost 路线有逐文件 CC0 台账 `neon-coaster-xr/game/public/assets/coaster-world/CREDITS.md:1-11`（Poly Haven 四个文件，列作者/来源/改编/字节数）；Meme Museum 有完整的人读+机读台账 `meme-museum-xr/ASSET_CREDITS.md:4` 与 `meme-museum-xr/web/art/CREDITS.json`（44 条记录、必填字段与构建脚本 `meme-museum-xr/tools/build_credits.py:1-6`）。其余四仓根级无 `ASSET_CREDITS`（`docs/handoff/GAPS_own-apps.md:240`）。
3. **素材库许可分级曾有盲区，现已部分补齐但未闭环**。仓库外本机素材库 `~/Developer/Personal/pico-asset-library/` 有 Kenney 17,544 条 CC0 manifest、ambientCG/Poly Haven/Quaternius/Khronos 清单与 OFL 字体（`docs/handoff/GAPS_own-apps.md:240`）；`cyber-fan/` 在 2026-12-04 03:39–03:40 已生成 1478 条 `manifest.json` 与 `LICENSE_NOTES.md`（`~/Developer/Personal/pico-asset-library/cyber-fan/LICENSE_NOTES.md:5`），但 GAPS 核查仍记录 Freesound 32 个 cyberpunk-ui 音效无逐文件许可 manifest、可能含 CC-BY-NC，Khronos `DamagedHelmet` 有旧 CC-BY-NC 声明风险（`docs/handoff/GAPS_games-clones.md:237`）。这些素材**尚无项目引用**（`docs/IP_RENAME_MAP.md:345`）。

本政策把「什么素材能进公开/商用发布」与「IP 启发实验如何隔离」固化为两条轨道、一套元数据、一个只读审计脚本和一张发布前清单。

---

## 2. 两条轨道总览

| 维度 | 轨道 A：公开 / 商用安全轨（默认） | 轨道 B：非商业学习轨（IP 启发实验） |
|---|---|---|
| 目的 | 进入公开仓库 `main`/PR、GitHub Release、PICO 商店、赛事提交（含奖金赛道）、未来付费/IAP | 保留对第三方 IP 主题的技术实验与学习归档（赛博义眼扫描、夜之城过山车、ctOS 中控、霍格沃茨式魔法、奶龙/奶蛙式梗角色等） |
| 素材准入 | 仅 CC0-1.0/公有领域、MIT/ISC/Apache-2.0、SIL OFL 1.1、**带署名的 CC-BY 3.0/4.0 与 OGA-BY 3.0**、条款明确允许商用与再分发的平台许可（Pexels/Unsplash/NASA SVS）、**项目原创工作** | 任意来源的实验素材，包括 IP 衍生、CC-BY-NC、游戏风格参考、未核验来源；但**不得**包含可直接再分发的第三方受保护二进制（见第 7 节） |
| 商标/名称 | 产品名、包名、主题名、标识符、文案、Logo、海报、视频一律使用原创名；通用题材词（`cyberpunk`/赛博朋克、synthwave、霓虹雨夜、魔法城堡母题）可保留（分类 B，`docs/IP_RENAME_MAP.md:51`） | 可在隔离分支内使用 IP 词做原型与分析；分支根放 `IP_LEARNING_NOTICE.md` 声明非商业、不参赛、不上架（模板要点见 `docs/IP_RENAME_MAP.md:326-331`） |
| 代码许可 | 各应用仓根 MIT（五仓现状）；引入 Apache-2.0/MIT/BSD 依赖须在 `THIRD_PARTY_NOTICES` 汇总；**禁止混入 GPL/AGPL 代码**（见 7.3） | 实验代码可保留，但不与 A 轨主线合并；MIT 仅覆盖自有代码，不授权任何第三方商标/素材（`docs/IP_RENAME_MAP.md:328`） |
| 可进入的发布面 | 公开 `main`、PR 分支、GitHub 仓库描述、Release 资产、商店包、赛事 KIT、营销物料、付费版本 | 仅 `noncommercial/ip-learning` 分支与归档标签（或私有归档仓）；**不进** `main`、不合并 PR、不发 Release、不上架、不参赛、不公开营销分发 |
| 元数据 | 每个随包资产在 `ASSET_CREDITS.md` + `CREDITS.json` 有记录；第三方许可进 `THIRD_PARTY_NOTICES`；CC-BY/OFL 履行署名与文本随附（第 5、6 节） | 分支内保留来源清单与 `IP_LEARNING_NOTICE`；素材库登记许可分级；NC/IP 衍生素材标记 `track=B` |
| 审计闸门 | `scripts/license-audit.sh` 对仓与 APK 必须无未解释命中；发布前过第 11 节清单 | 同样跑审计并归档结果；命中按「隔离分支预期」登记，不要求清零但禁止流入 A 轨 |
| 退出/升级 | — | 实验若要商业化：必须全部替换为原创素材/名称或取得权利人书面授权，按 A 轨重新登记与审计；**不得**把 B 轨素材「改一改」直接带入 A 轨 |
| 制度依据 | `docs/handoff/GAPS_ideas-ecosystem.md:140-141`（去 IP 化 + 素材许可闭环）、`docs/research/claude-brainstorm/vr-games-memes.md:30,567`（原创同构三层策略） | `docs/IP_RENAME_MAP.md:314-341`（`noncommercial/ip-learning` 分支 + 归档标签 + 备选方案 A–D）、`docs/handoff/GAPS_games-clones.md:241` |

轨道判定的一句话规则：**凡是要离开本机、进入公开仓库或任何提审/参赛/收费链路的资产，一律走 A 轨；带他人 IP 专有名称、角色、标志性美术或许可不明确的实验，一律留在 B 轨。**

---

## 3. 轨道 A 许可白名单与分级

许可分级沿用 `docs/research/claude-sweep/free-3d-assets.md:29-43` 的六类口径，并按本项目群（公开 MIT 仓 + APK 分发 + 赛事奖金）收紧：

| 许可/条款 | 商用 | 修改 | 可再分发素材本身 | 署名/义务 | 本项目用法与入库方式 | 来源锚点 |
|---|---|---|---|---|---|---|
| **CC0 1.0 / Public Domain**（Poly Haven、Kenney、ambientCG、KayKit、Quaternius 经典 CC0 包、Openclipart、Wikimedia PD 画作） | 是 | 是 | 允许，可直接提交公开仓并打进 APK | 不要求；本项目仍自愿致谢并登记 | A 轨首选；逐文件入 `CREDITS.json` | `docs/research/claude-sweep/free-3d-assets.md:12,33,47-57`；`meme-museum-xr/ASSET_CREDITS.md:13-19`（许可总览表，CC0 行在 :17） |
| **MIT / ISC / Apache-2.0**（代码、Lucide ISC、Tabler/Phosphor MIT、Material Symbols Apache-2.0、Iconify 各集） | 是 | 是 | 允许 | 保留版权声明与许可全文；Apache-2.0 保留 NOTICE | 许可原文随仓（如 `netsight-mr/web/public/lucide/LICENSE.txt`、`neon-coaster-xr/game/public/licenses/three.txt`），并汇总进 `THIRD_PARTY_NOTICES` | `~/Developer/Personal/pico-asset-library/fonts-icons/LICENSE_NOTES.md` 图标表；`docs/research/claude-sweep/free-3d-assets.md:19` |
| **SIL OFL 1.1**（Inter、JetBrains Mono、Noto Sans/Serif SC、Orbitron、Rajdhani 等） | 是 | 是 | 允许嵌入与再分发字体文件 | **必须随附 OFL.txt 全文**；不得单独出售字体；修改后不得使用 Reserved Font Name（Orbitron、Noto Sans SC 含 Reserved Font Name `Source`） | 字体子集化自托管；每族目录保留 `OFL.txt`；台账记录版权行 | `~/Developer/Personal/pico-asset-library/fonts-icons/LICENSE_NOTES.md`「OFL-1.1 署名与使用要求」；`docs/research/claude-sweep/free-3d-assets.md:19` |
| **CC-BY 3.0/4.0、OGA-BY 3.0**（部分 OGA 素材、game-icons.net、Freesound 部分声音、Sketchfab 部分模型、cyber-fan 中 9 个署名包） | 是 | 是（须标注修改） | 允许（随许可） | **必须署名**：作者/作品名/许可名+链接/来源链接，修改要标注；OGA-BY 专为 DRM/商店分发设计 | 可用，但必须有台账条目 + 应用内致谢页 + 包内许可文本；署名文案见第 6 节 | `docs/research/claude-sweep/free-3d-assets.md:34-35,176`；`~/Developer/Personal/pico-asset-library/cyber-fan/LICENSE_NOTES.md:28-38` |
| **平台许可**：Pexels License、Unsplash License、NASA SVS 影像指南 | 是 | 是 | 允许随项目使用；不得原样转售/搬运到竞品素材站 | 不强制署名，但记录作者与来源页 | 照片入台账；NASA 月图按 `examples/orbit-courier/ASSET_CREDITS.md:1-19` 记录来源与两张地图的 SHA-256（哈希在 :19，2026-12-04 核查存在） | `~/Developer/Personal/pico-asset-library/cyber-fan/LICENSE_NOTES.md:95-141`；本仓示例 `examples/orbit-courier/ASSET_CREDITS.md`（Codex 只读检出 `pico-space-pro-kit` 同名文件，内容一致） |
| **公有领域艺术作品扫描**（作者去世超 100 年，如蒙娜丽莎、星月夜、呐喊、神奈川冲浪里） | 是 | 是 | 是 | 逐文件核验 Commons 许可模板与 PD 分类；记录文件页 URL | 仅用 PD 扫描件；现代博物馆摄影/改编版本可能有权利，需逐件核 | `meme-museum-xr/ASSET_CREDITS.md:22-37`；`meme-museum-xr/web/art/CREDITS.json` |
| **自定义「产品内免费」许可**（Quaternius QAL v1.0、Unity Asset Store EULA、Mixamo、Sonniss GDC v2.0） | 是（嵌入成品） | 通常允许 | **禁止把素材/素材库本身再分发**（修改后也不行）；Sonniss 另禁 AI/ML 训练；Unity EULA 禁未经同意用 Asset 训练 AI | 通常不要求署名 | **原始素材不提交公开仓**；用拉取脚本 + gitignore + 校验和管理，构建期获取；可进 APK | `docs/research/claude-sweep/free-3d-assets.md:14,37,42-43,96,18` |
| **CC-BY-SA / GPL 素材**（OGA 部分包双许可含 GPL/CC-BY-SA） | 视条款 | 是 | SA 衍生需同许可；GPL 有 copyleft | 强署名+同许可 | **不进 A 轨公开 MIT 仓**；cyber-fan 采集时已排除 4 个 CC-BY-SA/GPL OGA 包 | `~/Developer/Personal/pico-asset-library/cyber-fan/LICENSE_NOTES.md:20`；`docs/research/claude-sweep/free-3d-assets.md:35` |
| **CC-BY-NC / CC BY-NC-SA / Freesound Sampling+ / Sketchfab NC / Editorial** | **否** | — | — | — | **A 轨一律排除**：赛事有奖金、商店可能付费即触发非商业限制；移入 B 轨或弃用 | `docs/research/claude-sweep/free-3d-assets.md:36,155`；`docs/handoff/GAPS_games-clones.md:237` |
| **未核验许可 / 游戏解包 / 官方美术 / IP 衍生** | 不明或禁止 | — | — | — | 禁止进入 A 轨（第 7 节） | `~/Developer/Personal/pico-asset-library/cyber-fan/LICENSE_NOTES.md:22`；`docs/IP_RENAME_MAP.md:50` |

---

## 4. 分资产类型规则

### 4.1 3D 模型（`.glb` / `.gltf`；`.obj/.fbx/.blend` 只进转换管线）

- A 轨来源优先级：Poly Haven 模型（CC0，含 glTF 1k/2k/4k）、Kenney 新包（CC0，原生 GLB + colormap，如 Coaster Kit 183 个 GLB）、ambientCG、KayKit、Quaternius **经典 CC0 徽章包**（Cyberpunk Game Kit、Ultimate Space Kit）；Quaternius 新包按 QAL 处理（不入库原始文件）。依据 `docs/research/claude-sweep/free-3d-assets.md:13-14,47-101`。
- 格式策略：交付物用自包含 GLB（贴图嵌入或同目录）；FBX/OBJ/Blend 经 glTF-Transform/Blender 转换并记录减面与贴图改编。Neon 的 `tidal-ledge.glb`（20,174→680 三角）、`tidal-boulder.glb`（66,122→400）是标准做法，台账记录原始三角面、改编与重建命令（`neon-coaster-xr/game/public/assets/coaster-world/CREDITS.md:4-27`）；Meme Museum 四个 GLB 经 three.js GLTFLoader 解析并记录三角面（`meme-museum-xr/ASSET_CREDITS.md:59-70`）。
- 禁止：从游戏安装包/ROM/游戏资源站解包的模型；游戏官方原画/模型（cyber-fan 曾下载 Tiny Speck《Glitch》官方美术，预览核实后整包删除，`~/Developer/Personal/pico-asset-library/cyber-fan/LICENSE_NOTES.md:22`）；任何可识别为 Kiroshi 义眼、夜之城建筑、Hogwarts 城堡、奶龙/奶蛙形象的模型或其改模。
- 每个模型台账条目必须含：来源页 URL、作者、许可、原始文件与哈希（建议）、改编内容（减面/重贴图/缩放）、最终路径与字节数。

### 4.2 纹理与贴图（`.png` / `.jpg` / `.jpeg` / `.webp`）

- PBR 套装区分 color（sRGB）与 normal/rough/AO（线性数据，不做色彩转换）；Meme Museum 的 12 张环境贴图按此处理（`meme-museum-xr/ASSET_CREDITS.md:39-48`），Neon 的 `sandstone-normal.webp` 明确按 OpenGL 切线空间线性法线数据采样（`neon-coaster-xr/game/public/assets/coaster-world/CREDITS.md:10`；同表 `tidal-boulder.glb` 在 :8）。
- 来源同第 3 节白名单；照片类（Pexels/Unsplash）记录作者与照片页；程序化生成纹理可按原创工作登记（cyber-fan 的 12 张 `generated-effects/` PNG 由固定种子脚本生成并附 CC0  dedication，`~/Developer/Personal/pico-asset-library/cyber-fan/LICENSE_NOTES.md:154-162`）。
- 文件名与画面都不得含 IP 词或第三方标识。已知问题：`neon-coaster-xr/game/public/routes/night-city.webp`（磁盘 137,672 B ≈ 137 KB）与 `arcane-castle.webp`（120,006 B）被 GAPS 核查记为「无脚本/源/许可的写实 AI 风格图且 README 称原创插画」——该原文在 `docs/handoff/GAPS_own-apps.md:361`（不是 `GAPS_games-clones.md`，后者 :361 为空行、:365 是另一节判定）；`docs/compliance/neon-coaster.md:769` 另记两张图为 README 记载的 ImageGen 插画，要求保留生成记录并确认工具条款可商用。处置要求是删除或用有出处素材重建、替换前不得用于提交（`docs/IP_RENAME_MAP.md:117`）；现有 webp 画面是否仍为旧 IP 主题图需人工看图/哈希比对（**待实测**）。
- 商店图标/海报/截图是发布物料而非运行时素材，但同样适用商标与来源规则：PICO 要求图标不得用通用认知图形/他人品牌（`docs/compliance/README.md:82`）；六仓的 `icon_3d_layer_*`/`icon_3d_sdf_*` 多为 PICO 模板美术，WordSpace 已明确「模板图标美术无许可，不得用于商店品牌资产或公开仓库」（`docs/compliance/wordspace.md:708`）。

### 4.3 HDRI / 环境贴图（`.hdr`；`.exr` 同理）

- 仅用 CC0 来源（Poly Haven HDRI 全部 CC0，`docs/research/claude-sweep/free-3d-assets.md:49`）；移动 XR 建议 1K–2K PMREM。
- 台账记录作者、来源页、分辨率、字节数与校验值。Meme Museum 两条 HDR 中仅 `hdri-sculpture-exhibition-1k.hdr` 在 `meme-museum-xr/ASSET_CREDITS.md:56` 记录 MD5（`83f85676…b8e2f`）并注明与 Poly Haven API 字节/MD5 一致；另一条 `hdri-white-studio-06-1k.hdr`（:57）只记 1.33 MB、未记 MD5，`web/art/CREDITS.json` 两条 HDR 条目也无哈希字段——补齐第二条哈希属台账待办。
- cyber-fan 库另有 4 张 2K 夜景 HDR（`neon_photostudio` 等，`~/Developer/Personal/pico-asset-library/cyber-fan/LICENSE_NOTES.md:87-93`），引用前同样逐文件登记。

### 4.4 音频（`.ogg` / `.wav` / `.mp3`）

- A 轨优先 CC0：Kenney Interface/Impact Sounds、OpenGameArt 明确 CC0 条目、Freesound 按 `license:"Creative Commons 0"` 过滤的声音（`docs/research/claude-sweep/free-3d-assets.md:155`）。Meme Museum 14 个 OGG 全部逐条登记作者/事件/来源/许可（`meme-museum-xr/ASSET_CREDITS.md:72-88`）。
- CC-BY 音乐/音效必须署名：cyber-fan 已核出 9 个署名包，包括 Eric Matyas《Cyberpunk City (Looping)》CC BY 4.0、Luis Zuno《Cyberpunk Street Environment》CC BY 3.0、CommanderKei《Cyberpunk Tiles》CC BY 4.0、Packsmithy SFX sampler CC BY 4.0（`~/Developer/Personal/pico-asset-library/cyber-fan/LICENSE_NOTES.md:28-38`）。注意：**文件名/主题含 cyberpunk 不等于 IP 素材**，这些是独立作者的 CC 授权作品，但署名义务必须履行，且不得与 Kiroshi/2077 等商标品牌绑定宣传。
- 双许可页面按实际选用的许可登记（如 OpenGameArt Completion Sound 同时提供 CC0/OGA-BY，Meme Museum 按 CC0 使用并注明，`meme-museum-xr/ASSET_CREDITS.md:83`）。
- 高风险来源：Sonniss GDC 大包可进成品但**不得把音效本身入库再分发、禁止 AI 训练**（`docs/research/claude-sweep/free-3d-assets.md:18`）；BBC 音效库 30,000+ 条仅个人/教育免费，商用需授权（同前）；Freesound 部分声音为 CC-BY-NC/Sampling+，A 轨禁用（`docs/research/claude-sweep/free-3d-assets.md:155`）；GAPS 记录的 Freesound 32 个 cyberpunk-ui 音效无逐文件 manifest，引用前必须逐件判定（`docs/handoff/GAPS_games-clones.md:237`，**待实测**）。
- 鼓励程序化合成替代无许可音频：Meme Museum 黄团笑声由 Web Audio 运行时合成、零音频资产（`meme-museum-xr/ASSET_CREDITS.md:90`）；WordSpace 的 `spatial_commit_cue.wav`（23,084 B 模板提示音）无来源，需替换为自有/CC0 并登记（`docs/compliance/wordspace.md:143,708`）。

### 4.5 字体（`.ttf` / `.otf` / `.woff`）

- 只用 SIL OFL 1.1 或明确可商用免费许可；Google Fonts 的 Inter/JetBrains Mono/Noto Sans SC/Noto Serif SC/Orbitron/Rajdhani 已在本机素材库逐文件 SHA-256 核对并保留 `OFL.txt`（`~/Developer/Personal/pico-asset-library/fonts-icons/LICENSE_NOTES.md` 字体表）。
- 义务：随包/随仓保留 OFL 全文；不得单独售卖字体；修改后改名且不得继续使用 Reserved Font Name（Orbitron、Noto Sans SC 的 `Source`）；中文大字库建议子集化（`docs/research/claude-sweep/free-3d-assets.md:19`）。
- **禁止打包 SF Symbols**（Apple 平台专属许可，`docs/research/claude-sweep/free-3d-assets.md:19,178`）；不得使用未经授权的商业中文字体（如系统提取字体、方正/汉仪等商业字库）。
- 字体许可与应用代码许可分离：OFL 字体可与 MIT/Apache 应用同包，但台账与 `THIRD_PARTY_NOTICES` 要分别列许可。

### 4.6 图标与 SVG

- 优先开源图标集并保留各集 LICENSE：Lucide（ISC）已核实落地三处——NetSight 的 `netsight-mr/web/public/lucide/LICENSE.txt` 与 Android `netsight-mr/android/app/src/main/assets/licenses/lucide.txt`（均为 3,208 B ISC 文本）、Neon 的 `neon-coaster-xr/game/public/lucide/`（5 个 SVG + 880 B `LICENSE.txt`）、GazeDrop web 的 `gazedrop-xr/web/public/lucide-LICENSE.txt`（ISC，`web/src/App.tsx`、`FileDrop.tsx` 等引用；GazeDrop Android 侧未找到 Lucide 许可文件，不夸大为三端）；摘要见 `/tmp/claude-takeover/understand/DIGEST_repos.md:163,185`（该 DIGEST 不在仓内 `docs/handoff/`）。Tabler（MIT）、Phosphor（MIT）、Material Symbols（Apache-2.0）同属白名单；Iconify 聚合集**逐集许可不同**，不能整体视为免费（`docs/research/claude-sweep/free-3d-assets.md:19`）。
- game-icons.net 为 CC BY 3.0，必须按官方格式署名 `Icons made by {author}. Available on https://game-icons.net`（`docs/research/claude-sweep/free-3d-assets.md:176`）。
- 禁止使用他人品牌 Logo、商标图标、游戏内 UI 图标（如 Kiroshi 义眼图标、ctOS 标志、奶龙形象图标）；品牌图标必须原创（GazeDrop 已有原创 SVG 源稿与导出/测试链，可作范式，`docs/handoff/GAPS_own-apps.md:240`）。

### 4.7 AI 生成图片（及 AI 辅助生成的贴图/图标/音频）

A 轨允许「原创工作」，但 AI 生成资产必须满足以下全部条件并登记：

1. **提示词与来源清洁**：不得在提示词中使用他人商标/角色/作品名（`Kiroshi`、`Cyberpunk 2077`、`Hogwarts`、`奶龙/奶蛙` 等）去生成可识别的衍生形象；不得用 AI 重绘/放大/「修复」第三方受保护图片或游戏截图后当作原创（`docs/research/claude-brainstorm/vr-games-memes.md:106` 的红线：记录工具与许可、人工二次绘制、不直接搬运网络梗图）。
2. **工具条款可商用**：记录生成工具/模型、生成日期、提示词、种子（如可得）与该工具当时的商用/训练条款；若工具条款禁止用生成内容商用或要求额外授权，不得进 A 轨。
3. **人工创作成分可说明**：保留二次绘制/合成/修改的源文件与过程记录；纯一键生成且与现有 IP 近似的图按 B 轨处理。
4. **如实申报**：PICO Vibe Lab 表单要求如实填写 AI IDE 与主要 AI 模型（`docs/compliance/README.md:39`）；商店素材与赛事材料中的 AI 图按平台当时规则标注（**待实测**控制台最新字段）。
5. AI 生成内容的版权可保护性各地口径不同，本政策不据此主张排他权利；台账 `license` 字段写 `AI-generated original (tool: <name>, terms: <url>)` 而非冒充 CC0。
6. 已知反面案例：Neon 两张无出处写实 AI 风格路线 webp（见 4.2）在补齐来源与人工核验前不得用于提交（`docs/handoff/GAPS_own-apps.md:361`、`docs/compliance/neon-coaster.md:769`）。

### 4.8 模型/词库/数据文件与第三方 SDK（扩展名不在审计脚本内，但同属许可治理）

- 词库数据：WordSpace 的 2,100 张 ECDICT 词卡来自 ECDICT（MIT，作者 skywind3000/Linwei），许可全文在 `wordspace-xr/third_party/ECDICT/LICENSE`，provenance 文档完整；待办是在应用内许可页与商店描述保留署名（`docs/compliance/wordspace.md:242,305,706`）。
- 语音模型/运行库：HoloVoice 的 sherpa-onnx（Apache-2.0）、ONNX Runtime（MIT）、SenseVoice/CAM++ 等 Apache-2.0 系列模型须随包附许可；五个 ONNX 模型当前不入库不随包（分发缺口另见 `docs/compliance/holovoice.md:43,537`）；**腾讯 HY-MT1.5 翻译模型为 HY Community License，排除欧盟/英国/韩国**，不随商店包且 Global 渠道不得引导这些地区使用（`docs/compliance/holovoice.md:146,549`）。
- 专有 SDK：PICO Spatial SDK 6.3.4 为专有许可、经公开 Maven 依赖、不提交 AAR 的做法正确；公开仓库不得提交 AAR/构建产物，应用内许可页保留 SDK 名称与许可链接（`docs/compliance/wordspace.md:705`、`docs/compliance/holovoice.md:548`、`docs/compliance/README.md:211`）。
- 私有组件：已购私有库 `Boulea7/affectui-components` 仅作行为参考、公开版自有实现以符合授权，且该库不得随公开仓分发（`/tmp/claude-takeover/understand/DIGEST_repos.md` 第 372 行 R29 摘要；`docs/handoff/GAPS_own-apps.md:240`）。

---

## 5. 必备元数据

### 5.1 文件布局（每个 A 轨应用仓）

| 文件 | 位置 | 读者 | 内容 | 样板 |
|---|---|---|---|---|
| `ASSET_CREDITS.md` | 仓根（或资产目录根） | 人/审核员 | 许可总览表 + 分类明细表 + 处理与校验记录 | `meme-museum-xr/ASSET_CREDITS.md`（109 行，中英双语；2026-12-04 核查 `wc -l`/`awk NR` 均为 109）；本仓示例 `examples/orbit-courier/ASSET_CREDITS.md`（NASA 月图 + SHA-256 + 重建命令） |
| `CREDITS.json` | 与资产同树的机器可读清单（如 `web/art/CREDITS.json`） | 脚本/CI/应用内页生成 | 顶层元数据 + `entries[]`，每个随包文件一条 | `meme-museum-xr/web/art/CREDITS.json`（44 条）；生成器 `meme-museum-xr/tools/build_credits.py` |
| `THIRD_PARTY_NOTICES.md`（或 `docs/THIRD_PARTY_NOTICES.md` + `assets/licenses/`） | 仓根/`docs/`/APK `assets/licenses/` | 法务/审核 | 代码库、SDK、字体、图标、音频的许可全文与版权声明汇总；Apache-2.0 的 NOTICE | HoloVoice/NetSight/WordSpace 分册均指出当前缺失（`docs/compliance/holovoice.md:547`、`docs/handoff/GAPS_own-apps.md:280`、`docs/compliance/wordspace.md:707`） |
| 各来源许可原文 | 资产目录旁 `LICENSE`/`OFL.txt`/`License.txt` | 义务履行 | 上游许可全文逐文件/逐包保留 | `neon-coaster-xr/game/public/licenses/three.txt`、`netsight-mr/web/public/lucide/LICENSE.txt`、素材库各 `LICENSE_NOTES.md` |
| 应用内「素材致谢 / 开源许可」页 | 应用设置/关于页 | 终端用户/审核 | 运行时可查看的署名与许可清单 | 五个应用均待建（`docs/handoff/GAPS_games-clones.md:242`） |
| 素材库侧 `LICENSE_NOTES.md` + `manifest.json` | `~/Developer/Personal/pico-asset-library/<source>/` | 采集治理 | 来源页、许可、作者、URL、字节、校验 | `cyber-fan/LICENSE_NOTES.md`（1478 条）、`fonts-icons/LICENSE_NOTES.md` |

打包注意：Android Gradle 不得在 `packaging` 中排除 `META-INF/LICENSE*`/`NOTICE*`——HoloVoice 当前排除导致 APK 内无第三方许可文本，是提审前必须修复的署名缺口（`docs/compliance/holovoice.md:547`）；隐私政策中的第三方 SDK/开源许可清单须与 APK 实际打包一致（`docs/compliance/README.md:282`）。

### 5.2 `CREDITS.json` 字段规范

顶层字段（参照 `meme-museum-xr/web/art/CREDITS.json`）：

| 字段 | 必填 | 说明 |
|---|---|---|
| `project` | 是 | 项目名（中英） |
| `generated_date` | 是 | 清单生成日期（YYYY-MM-DD） |
| `credits_note` | 是 | 许可总述（代码许可与素材许可分离、PD/CC0/CC-BY 口径） |
| `entry_count` | 是 | `entries` 条数 |
| `total_asset_bytes` | 是 | 全部条目 `size_bytes` 之和 |
| `entries[]` | 是 | 每个随包资产一条；派生文件（缩略图、转码版）单独一条 |

每条 entry 的必填字段（`meme-museum-xr/tools/build_credits.py:1-6` 声明的 `path, title, author, source_url, license, modifications` 加校验字段）：

| 字段 | 必填 | 规范 |
|---|---|---|
| `path` | 是 | 相对仓根的实际路径，必须与磁盘文件一一对应、文件存在 |
| `title` | 是 | 作品/素材名（可中英双语，另加 `title_zh`） |
| `author` | 是 | 作者/贡献者署名（CC-BY 义务核心；原创填项目/作者名） |
| `source_url` | 是 | 来源文件页/资产页 URL（不是仅站点首页） |
| `license` | 是 | 许可标识 + 关键核验证据，如 `CC0-1.0`、`CC-BY-4.0`、`Public Domain (Wikimedia ... PD-Art)`、`SIL OFL-1.1`、`MIT`、`AI-generated original (...)` |
| `license_url` | 建议 | 许可法律文本 URL（如 `https://creativecommons.org/licenses/by/4.0/`、`https://creativecommons.org/publicdomain/zero/1.0/legalcode`、`https://openfontlicense.org/`） |
| `category` | 建议 | `model`/`texture`/`hdri`/`audio`/`font`/`icon`/`painting`/`ai-image`/`data` |
| `modifications` | 是 | 相对源文件的全部改动（缩放/重编码/减面/嵌入贴图/转码/色彩管理）；**未改动也要写「No content edits」**；CC-BY 要求标注修改 |
| `size_bytes` | 是 | 交付文件字节数 |
| 可选溯源 | 否 | `sha256`/`md5`、`upstream_commit`、`commons_file`、`museum` 等 |

校验要求（CI 或生成脚本断言，参照 `meme-museum-xr/ASSET_CREDITS.md:108`）：每条 `path` 存在；必填字段非空；`entry_count` 与数组长度一致；`total_asset_bytes` 与求和一致；仓内每个受管扩展名资产都能在台账中按 basename 命中（即本脚本第 1 项检查）。

### 5.3 `ASSET_CREDITS.md` 最低表格列

人读台账每张分类表至少包含：`文件（仓内相对路径） | 作品/素材名 | 作者 | 来源链接 | 许可 | 改编说明`；CC-BY 条目额外给出完整署名行（第 6 节）。文档头部给许可总览表（类别 × 许可 × 说明）与许可法律文本链接，样板见 `meme-museum-xr/ASSET_CREDITS.md:8-20`。

### 5.4 审计脚本如何判定「已登记」

`scripts/license-audit.sh` 收集仓内所有文件名属于 `ASSET_CREDITS*.md`、`CREDITS.json`、`CREDITS.md`、`CREDITS.txt`、`LICENSE_NOTES*`、`THIRD_PARTY_NOTICES*`（下划线或连字符）的文件，拼接为台账语料；资产文件（12 个扩展名）的 **basename 以大小写不敏感固定字符串出现在语料中**即视为已登记。因此：

- `CREDITS.json` 里的 `path` 含文件名，天然命中；Markdown 表格中写文件名也命中。
- 只在 `README.md`、代码注释或 `THIRD_PARTY_LICENSES.txt`（不在四类文件名族）中出现的资产**不算**登记——这是刻意口径，强制台账集中化。
- 依赖库许可文件（如 `web/public/lucide/LICENSE.txt`）应被 `THIRD_PARTY_NOTICES.md` 引用或汇总，否则脚本只把它当普通文件、不计入资产语料。

---

## 6. CC-BY 与其他署名义务的操作规范

### 6.1 CC-BY 署名四要素

每条 CC-BY/OGA-BY 资产的署名必须包含：**作者名（或署名方）、作品标题、许可名称与版本（含链接）、来源页链接**；有修改时注明「本作品经 <改动描述> 修改」。推荐格式：

```text
"<作品名>" by <作者>，来源 <source_url>，许可 <CC BY 4.0 链接>；
本项目对其做了 <缩放/转码/裁剪/...> 修改。
```

真实可直接复用的署名行（来自本机素材库已核验的 `~/Developer/Personal/pico-asset-library/cyber-fan/LICENSE_NOTES.md:30-38`，使用前须把对应文件实际拷入哪个应用仓、是否仍为 CC-BY 选择再核对一次）：

| 素材 | 许可 | 要求的署名文本（原文） |
|---|---|---|
| `oga/cyberpunk-city-looping/`（`cyberpunk_city.ogg`） | CC-BY 4.0 | Eric Matyas（https://opengameart.org/users/eric-matyas），"Cyberpunk City (Looping)"，CC BY 4.0 |
| `oga/cyberpunk-street-environment/` | CC-BY 3.0 | Luis Zuno / @ansimuz（https://opengameart.org/users/ansimuz），"Cyberpunk Street Environment"，CC BY 3.0；许可原文见包内 `public-license.txt` |
| `oga/cyberpunk-tiles/` | CC-BY 4.0 | CommanderKei（https://opengameart.org/users/commanderkei），"Cyberpunk Tiles"，CC BY 4.0 |
| `oga/packsmithy-sfx-sampler/`（30 WAV） | CC-BY 4.0 | Packsmithy（packsmithy.com），"Packsmithy SFX sampler"，CC BY 4.0；包内 README 明确要求署名 "Packsmithy (packsmithy.com)" |
| game-icons.net 图标 | CC-BY 3.0 | `Icons made by {author}. Available on https://game-icons.net`（`docs/research/claude-sweep/free-3d-assets.md:176`） |

注意：这些 cyber-fan 素材目前**没有被任何应用仓引用**（`docs/IP_RENAME_MAP.md:345`）；一旦选用，署名行必须同时进入该应用的 `ASSET_CREDITS.md`、`THIRD_PARTY_NOTICES.md` 与应用内致谢页。

### 6.2 署名出现的位置（至少三处中的前两处 + 应用内）

1. 仓内 `ASSET_CREDITS.md` / `CREDITS.json`（机器可读）；
2. `THIRD_PARTY_NOTICES.md` 或 APK 内 `assets/licenses/` 许可汇总（履行分发义务）；
3. 应用内「素材致谢/开源许可」页（PICO 审核与用户可见）；
4. 若素材出现在商店视频/宣传图中，在视频简介或商店描述中保留署名（CC-BY 要求随分发提供）。

### 6.3 OFL / MIT / Apache / ISC

- OFL：随字体分发 `OFL.txt` 全文；台账记录 Copyright 行与 Reserved Font Name 限制（`~/Developer/Personal/pico-asset-library/fonts-icons/LICENSE_NOTES.md`）。
- MIT/ISC：保留版权声明与许可全文（各仓根 `LICENSE` 已覆盖自有代码；第三方库的 LICENSE 要随包，如 `web/public/lucide/LICENSE.txt`）。
- Apache-2.0：保留 LICENSE 与 NOTICE（如有）；AndroidX、PICO 分叉 Compose、Kotlin 协程等均为 Apache-2.0 系列（`docs/compliance/wordspace.md:707`）。
- 应用内许可页可由 `CREDITS.json` + 各 LICENSE 自动生成，但生成结果必须包含许可全文或稳定链接。

---

## 7. 禁止来源与红线

### 7.1 禁止进入轨道 A 的素材来源

| 红线 | 说明与证据 | 处置 |
|---|---|---|
| 游戏解包 / ripped assets | 从 APK、游戏安装目录、ROM、资源站提取的模型/贴图/音频/字体；游戏官方美术即使被第三方标 CC0 也不使用（《Glitch》官方美术案例，`~/Developer/Personal/pico-asset-library/cyber-fan/LICENSE_NOTES.md:22`） | 已下载的移入 B 轨/删除；A 轨只用白名单来源或原创 |
| 他人商标名称与专有名称 | Kiroshi/歧路司/岐路司（CD PROJEKT RED《赛博朋克 2077》Kiroshi Optics）、Cyberpunk 2077/2077/Night City/夜之城/霓虹夜城、Arasaka/荒坂、Militech、Netrunner、Quickhack、Edgerunners、Silverhand；ctOS/Watch Dogs/看门狗（Ubisoft）；Hogwarts/霍格沃茨/Harry Potter/哈利波特/Lumos 与院名咒语（Warner Bros. Discovery 等体系）；奶龙/奶蛙及「奶」系商品名与形象（第七印象等，`docs/research/claude-brainstorm/vr-games-memes.md:30,569`）；Trisolaran/Sophon/智子/三体/面壁者（《三体》体系，`docs/IP_RENAME_MAP.md:50`） | 产品代码标识符、用户可见文案、仓库描述、Release、参赛 KIT、营销物料全部改原创名（映射表见 `docs/IP_RENAME_MAP.md` 第 2–4 节）；实验留 B 轨 |
| 商标视觉与 Logo | 第三方角色形象、招牌/Logo、HUD 复刻、电影城堡设计、官方海报/视频帧；图片内文字与画面本脚本不做 OCR | 人工看图 + 抽帧 + OCR（**待实测**）；Neon 路线卡/海报、旧 Release banner/mp4 必须重建并抽帧核对（`docs/IP_RENAME_MAP.md:117-120,284`） |
| 未授权图库/UGC/馆藏扫描 | 付费图库未授权卡片（Unsplash+/Getty 已在采集时排除，`~/Developer/Personal/pico-asset-library/cyber-fan/LICENSE_NOTES.md:24`）；Neta 奶蛙博物馆内容、现代博物馆摄影版本（`docs/research/claude-brainstorm/vr-games-memes.md` 4.2 表） | 只用许可明确的来源；名画用 PD 扫描并逐文件核验 |
| NC/ND 许可 | CC-BY-NC、CC-BY-NC-SA、Sampling+、Sketchfab NC/Editorial、BBC 音效库个人教育许可 | A 轨禁用；奖金/付费场景尤其明确（`docs/research/claude-sweep/free-3d-assets.md:36,18`） |
| 自定义 EULA 原始素材入库 | QAL/Unity EULA/Mixamo/Sonniss 禁止再分发素材本身 | 原始文件走构建期拉取 + gitignore + 校验和；公开仓只放脚本与清单（`docs/research/claude-sweep/free-3d-assets.md:37,43`） |
| AI 生成的 IP 衍生 | 用 IP 词提示生成/重绘第三方角色场景 | 按 4.7 拒绝；留 B 轨或重新原创 |

### 7.2 商标词扫描的命中分类（triage 口径）

`scripts/license-audit.sh` 只负责发现，不自动判定；命中按 `docs/IP_RENAME_MAP.md:46-53` 的四类处置：

| 类别 | 例子 | 处置 |
|---|---|---|
| A. 他人商标/专有名称用作自家品牌 | `Kiroshi`、`ctOS`、`nightCity2077`、`霍格沃茨`、`奶龙` | A 轨阻断，必须改名/替换；B 轨隔离 |
| B. 通用题材词/类型语言 | 裸 `Cyberpunk`（`theme:'cyberpunk'` 键、注释）、`synthwave`、形容词 `arcane`、霓虹/雨夜/魔法母题 | 可保留；Neon 实测 110 命中行中 60 条为裸 Cyberpunk 题材键（如 `neon-coaster-xr/game/src/worlds/shared/fxPool.ts:176`） |
| C. 指示性/技术标识符（nominative use） | `Nintendo`/`PlayStation`/`Sony`、`CONFIG_HID_NINTENDO`、USB VID `057e`、硬件 watchdog「看门狗」 | 保留，改名会破坏兼容性（`docs/IP_RENAME_MAP.md:52,243`）；脚本命中后在验收报告逐条说明 |
| D. 研究/评审/合规文档中的带出处引用 | 本政策、`docs/IP_RENAME_MAP.md`、`docs/research/**`、`docs/handoff/reviews/*`、Meme Museum `docs/GDD.md` 的红线条文 | 保留；公开 PR 描述可说明这些是带出处的分析引用（`docs/IP_RENAME_MAP.md:247-249`） |
| 兼容白名单 | Neon `LEGACY_TRACK_ALIASES`、v1 存档迁移谓词与迁移测试（`neon-coaster-xr/game/src/modes/leaderboard.ts:123`、`game/src/__tests__/physicsAndModes.test.ts:521`） | 作为不面向用户的旧键保留，验收时逐条登记；赛事要求零串时在 v2 存档升级后删除（`docs/IP_RENAME_MAP.md:122-126,371`） |

### 7.3 GPL/AGPL 代码与 Apache/MIT 应用的冲突

- 五个应用仓（GazeDrop/HoloVoice/NetSight/Neon/Meme Museum）与 kit 的自有代码许可为 MIT（各仓根 `LICENSE`，2026-12-04 逐一核查首行均为 MIT License）；WordSpace 合规分册原计划以 Apache-2.0 开源（`docs/compliance/wordspace.md:705`，该分册写作时本地零提交、无根 LICENSE），2026-12-04 04:32 本地提交 `bf4b580` 已加入根 `LICENSE`（Apache-2.0 全文 201 行），该仓目前仍无 remote。把 GPL/AGPL 代码复制进这些仓库会产生 copyleft 义务，与仓库声明的宽松许可冲突；AGPL 对网络服务还有更强的源码提供要求。
- 规则：A 轨依赖只选 MIT/ISC/BSD/Apache-2.0/LGPL（动态链接且不修改）/OFL（字体）等兼容许可；引入前在 `THIRD_PARTY_NOTICES` 登记；发现 GPL 代码时优先用宽松许可替代实现，或作为独立进程/独立模块隔离并在台账说明，**不得**把 GPL 源码直接提交进 MIT/Apache 仓。
- 素材侧同理：CC-BY-SA/GPL 素材不进 A 轨（第 3 节）；cyber-fan 采集已排除 `250-hud-and-interface-icons-unknown-horizons` 等 4 个 copyleft OGA 包（`~/Developer/Personal/pico-asset-library/cyber-fan/LICENSE_NOTES.md:20`）。
- 扫描注意：lockfile 的 integrity 哈希可能含 `GTA`/`ctos`/`2077` 等子串误报，脚本对商标扫描跳过 `package-lock.json`/`yarn.lock`/`pnpm-lock.yaml`（与 `docs/IP_RENAME_MAP.md:15,44` 的口径一致）；`go.sum` 等仍扫描，命中需人工看上下文。

---

## 8. 轨道 B（非商业学习轨）管理规程

1. **分支结构**：对有实质 IP 品牌的 `neon-coaster-xr`、`gazedrop-xr`、`netsight-mr` 各建 `noncommercial/ip-learning` 分支，在改名前最后一个公开提交上建归档标签（参考点与 SHA 见 `docs/IP_RENAME_MAP.md:322-325`）；`holovoice-xr` 仅一行引用、`pico-space-pro-kit` 的 IP 词在研究文档，可不建分支。
2. **声明文件**：分支根放 `IP_LEARNING_NOTICE.md`，要点：仅个人学习/技术归档/互操作研究；非商业、不参赛、不上架、不公开营销；第三方名称/角色/美术/音频/商标归各自权利人；MIT 仅覆盖自有代码；不重新上传第三方受保护图片/海报/视频/APK；权利人异议时删除分支/标签并配合；不接受以商业发布为目的的合并（模板要点见 `docs/IP_RENAME_MAP.md:326-331`）。
3. **发布物处置**：旧 Release 的 IP 主题 APK/banner/mp4 是实际发布物，首选「保留历史 + 旧 Release 顶部加取代说明 + 发清洁新版」，不删旧资产（删除会使旧链接 404）；是否删除旧 APK、是否改写 Git 历史属外部写/高风险动作，必须用户明确授权（`docs/IP_RENAME_MAP.md:278-282,340`、`docs/handoff/MASTER_BACKLOG.md:122`）。
4. **分支可见性认知**：分支推送后同样公开可见，作用是显式隔离与用途声明，不是隐藏历史；Git 历史中的商标串仍在，且可能已被 fork/缓存（`docs/IP_RENAME_MAP.md:332`）。
5. **素材隔离**：NC/IP 衍生素材与 `cyber-fan` 中未完成许可分级的包只在学习区/素材库 `learning/` 标记目录使用；`pico-asset-library` 是仓库外非 git 库，应补顶层 `ASSET_INDEX.md`/总 manifest 与逐文件许可判定（`docs/handoff/GAPS_own-apps.md:245`、`docs/handoff/GAPS_games-clones.md:241`）。
6. **当前状态**：截至 2026-12-04，六个应用仓均**未**建立 `noncommercial/ip-learning` 分支或隔离策略文档（`docs/handoff/GAPS_ideas-ecosystem.md:129`；本次审计在六仓工作树也未发现该分支文件）；建分支/标签/改 Release 均为外部写动作，不在本任务执行范围。

---

## 9. 审计脚本 `scripts/license-audit.sh`

### 9.1 功能与用法

脚本为纯 bash（依赖 `find`/`grep`/`awk`/`sort`/`cut`/`stat`，APK 模式用 `unzip` 或 `tar`，二进制 strings 扫描用 `strings`，缺失时自动跳过该遍并提示），**对目标仓只读**，所有写入只在 `mktemp -d` 私有临时目录（词表、文件清单、APK 解包），退出时清理。

```bash
# 1) 审计一个仓（在 pico-space-pro-kit-claude 仓根；六个应用仓是同级检出）
bash scripts/license-audit.sh ../meme-museum-xr
bash scripts/license-audit.sh ../gazedrop-xr

# 2) 自定义商标词表（每行一个固定串，# 开头注释与空行忽略；也可用环境变量）
cat > /tmp/terms.txt <<'EOF'
Kiroshi
ctOS
歧路司
岐路司
nightCity2077
2077
Hogwarts
霍格沃茨
奶龙
奶蛙
Trisolaran
三体
Sophon
EOF
bash scripts/license-audit.sh --words-file /tmp/terms.txt ../netsight-mr
LICENSE_AUDIT_WORDS_FILE=/tmp/terms.txt bash scripts/license-audit.sh ../neon-coaster-xr

# 3) 同时审计 APK（解包到临时目录，跑同样的台账与词表检查，
#    并对 classes*.dex/resources.arsc/*.so/字体/媒体等做 strings 扫描）
bash scripts/license-audit.sh --apk ../gazedrop-xr/android/app/build/outputs/verified/<apk>.apk ../gazedrop-xr

bash scripts/license-audit.sh --help
```

退出码：`0` 无发现；`1` 有未登记资产或商标命中（CI 阻断用）；`2` 用法/环境错误。

### 9.2 检查口径

- **资产清单**：扩展名 `png jpg jpeg webp glb gltf hdr ogg wav mp3 ttf otf`（任务指定 12 类）。Git 仓默认用 `git ls-files --cached --others --exclude-standard`（跟踪文件 + 未跟踪但未被 ignore 的文件），因此自动排除 `node_modules`、`build/`、`dist/`、`.gradle`、`android/app/src/main/assets/web/` 构建同步副本、`.capture-out/`、`captures/` 等；非 Git 目录回退 `find` 并剪枝常见依赖/构建目录。
- **台账核对**：见 5.4；输出未登记资产表（类型/字节/路径）与汇总 `asset_total/credited/uncredited`。
- **商标扫描**：大小写不敏感、固定字符串（`grep -F -i`），默认 13 词 = 任务指定 12 词（`Cyberpunk`、`2077`、`Night City`、`Kiroshi`、`Arasaka`、`ctOS`、`Hogwarts`、`霍格沃茨`、`奶龙`、`奶蛙`、`夜之城`、`歧路司`）加 `docs/IP_RENAME_MAP.md:59` 记录的异体字 `岐路司`（U+5C90）。文本遍用 `grep -I` 跳过二进制；APK 额外对二进制扩展名做 `strings -a` 遍。脚本扫描 kit 仓自身时排除 `scripts/license-audit.sh` 自身（词表文本自命中，与 `scripts/zero-leak-audit.sh:20` 的自排除同理）。
- **输出**：两段 Markdown 风格表格 + 每目标一行 `SUMMARY[...]` 机器可读汇总 + 最终 `RESULT: PASS/FAIL`。

### 9.3 与既有零泄漏脚本的分工

`scripts/zero-leak-audit.sh` 查序列号/私网 IP/令牌/私钥等泄漏，kit 仓 CI（`.github/workflows/ci.yml:70-71`）直接调用该 shell 脚本；kit 仓内**没有** `.github/scripts/zero_leak_audit.py`（2026-12-04 核查 `.github/` 下只有 `workflows/ci.yml`）。同名 Python 审计脚本存在于 NetSight 应用仓 `netsight-mr/.github/scripts/zero_leak_audit.py`（同样扫序列号/私网 IP/令牌/私钥，但不扫二进制，图片内人名等 PII 需人工看图，见 `docs/handoff/reviews/netsight-1.md:225`）。本脚本查**素材台账覆盖与商标 IP 词**，两者互补，发布前都应跑。GAPS M10 已建议把 license-audit 纳入 CI（`docs/handoff/GAPS_games-clones.md:424`）；本任务只交付脚本与政策，**尚未修改 Makefile/CI**，接入由后续任务执行（建议加 `bash -n`、`shellcheck` 与对六个应用仓的非阻断报告/阻断门禁两阶段）。

### 9.4 已知局限（不得把脚本输出当作完整 IP 清洁结论）

- 不做 OCR/图像识别：PNG/JPG/WebP/海报/视频帧内的文字与画面、APK 内图片资源不被视觉核验（**待实测**，需人工看图或 OCR/抽帧）。
- APK 中编译后的 `resources.arsc` 与二进制 AXML 未做完整解码（`strings` 可捞到部分 UTF-8/UTF-16 串，但资源 ID、混淆名与短数字词有噪声，例如本次 APK strings 命中的 `2077` 含 dex 调试/资源数据片段）；完整核验可用 `aapt2 dump`/apktool 后复跑。
- 不做音频指纹/音乐识别、不校验 `CREDITS.json` 字段完整性与 CC-BY 署名文本质量（字段校验建议后续加 `--check-credits-json`）。
- 词表是开放清单；新 IP 风险词（新梗、新权利方）需维护 `--words-file`。完整核心词表见 `docs/IP_RENAME_MAP.md:16`，可直接存为词表文件。

---

## 10. 六个应用仓实测结果（2026-12-04）

**运行方式**：用本文件配套的最终版 `scripts/license-audit.sh`（通过 `bash -n`、`shellcheck` 无告警）对六个同级检出只读运行；运行窗口 2026-12-04 04:30–04:33 CST；默认 13 词表、Git 感知文件范围。各仓扫描时 HEAD 与 `docs/compliance/README.md:322-326` 记录的审计基线一致（`wordspace-xr` 本地仓零提交、全部文件 untracked）。原始完整输出保存在任务临时目录 `/tmp/license-audit-runs/<repo>.log`（不在仓库内）。

### 10.1 汇总表（本脚本实测）

| 应用仓 | 扫描时 HEAD / 状态 | 资产文件数 | 命中台账文件 | 已登记 / 未登记 | 商标命中 行/文件 | 退出码 | 结论 |
|---|---|---:|---|---:|---:|---:|---|
| `meme-museum-xr` | `ecc4a46`，工作树干净 | 45 | 2：`ASSET_CREDITS.md`、`web/art/CREDITS.json` | 44 / **1** | 2 / 1 | 1 | A 轨台账样板；唯一未登记是 `docs/media/core-desktop.png`（547,127 B，文档截图）；2 条商标命中在 `docs/GDD.md:401,1053`，是「不得使用奶龙/奶蛙」的红线规则文本（D 类） |
| `wordspace-xr` | 无提交，全部路径 untracked（12 个顶层条目） | 8 | 0 | 0 / **8** | 0 / 0 | 1 | 商标词干净；8 个资产全是 PICO 模板分层/启动图标（7 PNG）与模板提示音 `app/src/main/assets/audio/spatial_commit_cue.wav`（23,084 B），无许可来源，正是 `docs/compliance/wordspace.md:708` 的待办 |
| `holovoice-xr` | `4b3400c`，干净 | 14 | 0 | 0 / **14** | 1 / 1 | 1 | 唯一商标命中为 `README.md:269` 生态交叉链接（同一行含 `Kiroshi` 与 `ctOS`），对应 `docs/IP_RENAME_MAP.md:212-224` 的 P2 一行改名；图标/海报/预览无台账；APK 缺许可汇总（`docs/compliance/holovoice.md:547`） |
| `neon-coaster-xr` | `a82d811`，干净；Rainline 改名在 `feat/station-boarding` PR 分支未合 main | 29 | 1：`game/public/assets/coaster-world/CREDITS.md` | 4 / **25** | 110 / 24 | 1 | 仅 Tidepost 4 个 Poly Haven CC0 文件已登记；25 个未登记含三层图标/SDF、launcher、2 banner、11 张 docs 媒体、`game/public/models/castle-cowling.glb`、3 张路线 webp；商标命中以裸 `Cyberpunk` 题材键（60 条记录）与 `2077`（49）为主，`Night City` 2 条是旧称号迁移夹具/谓词（白名单候选） |
| `netsight-mr` | `c0b3339`，干净 | 22 | 0 | 0 / **22** | 159 / 30 | 1 | P0 双主题品牌未清理：词项行记录 Kiroshi 107、ctOS 44、异体字 `岐路司` 17（与 `docs/IP_RENAME_MAP.md:59` 的 17 行一致）、`2077` 5、`Cyberpunk` 1；`web/public/lucide/LICENSE.txt` 等依赖许可不在四类台账文件名内，未计入语料 |
| `gazedrop-xr` | `2693df6`，干净 | 22 | 0 | 0 / **22** | 161 / 22 | 1 | P0 两层 IP 品牌：词项行记录 Kiroshi 160、`歧路司` 1（`GazeDropStrings.kt:137`）、`2077` 1（`:144`）、`Arasaka` 1（`consent_test.go:763` 测试夹具）；`daemon/internal/notices/LICENSES.txt` 是 Go 依赖许可汇总，不是素材台账 |
| **合计** | — | **140** | 2 个仓有台账（共 3 个台账文件） | **48 / 92** | **433 行 / 78 仓-文件次** | 六仓均 1 | 六仓当前都不满足 A 轨发布闸门 |

口径说明：本表资产数是脚本 Git 感知范围（跟踪 + 未忽略），比手工 `find` 全量计数（166 个，含 `gazedrop-xr/web/.capture-out/` 18 张 QA 截图、`neon-coaster-xr/android/app/src/main/assets/web/` 8 个构建同步副本等 ignored 产物）小；这些产物不应作为源资产台账对象，APK 内实际打包内容用 `--apk` 另查。

**2026-12-04 04:35–04:42 事实核查独立复跑**：核查者用本文件配套的同一最终版 `scripts/license-audit.sh` 对六仓与 APK 只读复跑（输出存核查临时目录 `/tmp/factcheck-runs/`，不在仓内），10.1 表全部 SUMMARY 数字逐数复现：资产 140（45+8+14+29+22+22）、已登记 48（44+0+0+4+0+0）、未登记 92、商标 433 行/78 仓-文件次（行 2+0+1+110+159+161；文件 1+0+1+24+30+22）；逐词行记录（GazeDrop Kiroshi 160、`歧路司` 1、`2077` 1、Arasaka 1；NetSight Kiroshi 107、ctOS 44、`岐路司` 17、`2077` 5、Cyberpunk 1；Neon 裸 Cyberpunk 60、`2077` 49、Night City 2）与所列行号锚点（`GazeDropStrings.kt:137,144`、`consent_test.go:763`、`README.md:269`、`GDD.md:401,1053`、`fxPool.ts:176`、`leaderboard.ts:123`、`physicsAndModes.test.ts:521`）全部命中；`--apk` 复跑同样为 170 资产、85 命中/2 文件，`classes2.dex:strings:112893` 即 `analyzeKiroshiScan`。166 的手工 find 口径可对账：Git 感知 140 + `gazedrop-xr/web/.capture-out/` 18 张（`git check-ignore` 确认被忽略）+ `neon-coaster-xr/android/app/src/main/assets/web/` 8 个同步副本（同样被 ignore）= 166；Neon `captures/` 下 70 个 QA 基线图按 `docs/IP_RENAME_MAP.md:15` 的方法排除。两处时点变化已核对：(1) WordSpace 在快照窗口边缘 04:32:30 落首个提交 `bf4b580`（含 Apache-2.0 根 `LICENSE` 与全部词卡/源码，工作树干净、无 remote），10.1 表「零提交、12 个顶层条目」是该提交前基线（与 `docs/compliance/wordspace.md:705,709` 一致），复跑资产/商标计数不变；(2) 04:36 起 Meme Museum 工作树有并行车道新增 4 张 `docs/media/` 截图与源码改动，故 10.1 是 04:30–04:35 快照，改名/台账回填后须按第 12 节复扫。

### 10.2 与 `docs/IP_RENAME_MAP.md` 早先扫描的对照

`docs/IP_RENAME_MAP.md:36-42,57` 的扫描（2026-12-04 凌晨窗口，ripgrep + 约 28 个核心词，含 Sophon/Trisolaran/三体/智子/面壁者/Quickhack/Watch Dogs/Hogwarts/奶龙等，排除 lockfile 与二进制）是改名映射的权威台账；本脚本默认 13 词表是任务指定的最小可配置集，两者口径不同，数字不要求相等：

| 仓 | 本脚本（13 词）行/文件 | IP_RENAME_MAP 核心词表 行/文件 | 差异原因 |
|---|---|---|---|
| `gazedrop-xr` | 161 / 22 | 217 / 29 | map 多收《三体》族（Sophon/Trisolaran/三体/智子/面壁者）等词；本脚本多收裸 `Cyberpunk`（该仓命中很少） |
| `netsight-mr` | 159 / 30 | 163 / 31（补 `岐路司` 后） | 词表集合与跳过规则微差；`岐路司` 17 行两边一致 |
| `neon-coaster-xr` | 110 / 24 | 56 / 17 | 主因本脚本按任务要求含裸 `Cyberpunk`（60 条行记录，B 类题材键）；map 的 56 行核心表不含裸词，裸词 60 行在 map 中属扩展观察（`docs/IP_RENAME_MAP.md:40`） |
| `holovoice-xr` | 1 / 1 | 1 / 1 | 完全一致（`README.md:269`） |
| `wordspace-xr` | 0 / 0 | 未覆盖 | map 五仓不含该仓；本次首次审计，商标干净但素材台账全缺 |
| `meme-museum-xr` | 2 / 1 | 未覆盖 | map 五仓不含该仓；2 命中为 GDD 红线文本（D 类），台账本身是 A 轨样板 |

结论：本脚本的独立复扫与 `IP_RENAME_MAP` 的锚点分布互相印证（高频文件与行号锚点一致，如 HoloVoice `README.md:269`、NetSight `i18n/index.ts` 与 `NetSightI18n.kt`、Neon `nightCity2077.ts`/测试/迁移谓词、GazeDrop `GazeDropStrings.kt`/`analyzer.go`）。改名完成后应以 `docs/IP_RENAME_MAP.md:362-371` 的完整词表验收命令 + 本脚本双跑，兼容白名单与 D 类文档逐条说明。

### 10.3 `--apk` 模式自测（功能验证）

对既有构建产物 `gazedrop-xr/android/app/build/outputs/verified/gazedrop-release-9945bfee06af.apk`（27 MB，仓内构建输出，非本任务构建）运行 `--apk`：

- 解包到私有临时目录后枚举到 **170 个**资产扩展名文件（含混淆名 `res/*.png` 与 `assets/` 网页资源），包内**无**四类台账文件 → 170 个资产全部未在包内台账登记；
- 文本 + strings 扫描在 APK 内命中 **85 处 / 2 个文件**：`classes2.dex` 含 `analyzeKiroshiScan` 等编译后标识符（如 `classes2.dex:strings:112893`），`classes.dex` 含 `2077` 数字串（部分为 dex 元数据/资源数据噪声）；
- 同次运行的仓扫描结果与 10.1 一致（161 行/22 文件），合计 `RESULT: FAIL`、退出 1；脚本临时目录自动清理。
- **待实测**：该 APK 与当前 HEAD `2693df6`、签名证书、GitHub Release 资产的对应关系（合规分册记录四个应用 Release/本地包多为 debug 签名，`docs/compliance/README.md:221`）；APK 内图片与资源视觉内容未 OCR。

该自测证明 `--apk` 路径能发现「源码已改但旧包仍含商标串」这类发布物错位——这正是 `docs/IP_RENAME_MAP.md:284` 要求重建并核对 Release 资产的工具化补充。

---

## 11. 发布前许可与 IP 检查清单（Release Checklist）

每个应用在发 Release / 提审 PICO / 提交赛事前，由执行者逐项勾选并留证据（命令输出、台账 commit、截图/抽帧记录）。任一项 ❌ 即不得发布。

### A. 台账与元数据

- [ ] 仓根有 `ASSET_CREDITS.md`，资产树旁有机器可读 `CREDITS.json`，每条随包资产（含缩略图/转码派生文件）一条记录，必填字段齐全且 `path` 全部存在。
- [ ] `CREDITS.json` 的 `entry_count`/`total_asset_bytes` 与实际一致；有生成脚本或校验断言（参照 `meme-museum-xr/tools/build_credits.py`）。
- [ ] 运行 `bash scripts/license-audit.sh <repo>`：未登记资产为 0，或每条未登记项有书面理由（如纯代码生成、构建产物不随包）并补登记。
- [ ] 第三方代码/SDK/字体/图标许可汇总进 `THIRD_PARTY_NOTICES.md` 或 `docs/` 等价文件；应用内有「素材致谢/开源许可」页且内容与包一致。
- [ ] 每个 CC-BY/OGA-BY 条目有完整署名行（作者/作品/许可链接/来源/修改说明），署名同时出现在台账与应用内页；OFL 字体目录含 `OFL.txt`；Apache-2.0 组件保留 NOTICE。
- [ ] Gradle/打包配置未排除 `META-INF/LICENSE*`/`NOTICE*`；APK 内 `assets/licenses/` 或等价位置含许可文本（`docs/compliance/holovoice.md:547`）。

### B. 许可兼容性

- [ ] 全部素材属于第 3 节白名单或许可已书面授权；无 CC-BY-NC/Sampling+/Editorial 素材进入奖金/付费/商店版本。
- [ ] 无 GPL/AGPL 代码混入 MIT/Apache 仓；依赖许可证清单与 `THIRD_PARTY_NOTICES` 一致。
- [ ] QAL/Unity EULA/Mixamo/Sonniss 等自定义许可素材未把原始文件提交公开仓（走构建期拉取 + gitignore + 校验和）；Sonniss 素材未用于 AI 训练。
- [ ] 字体均为 OFL/可商用授权，无 SF Symbols 或未授权商业字体；OFL Reserved Font Name 限制已遵守。
- [ ] 模型/词库/语音模型许可逐件登记；地区限制（如腾讯 HY 许可排除 EU/UK/KR）在分发策略与商店地区设置中落实（`docs/compliance/holovoice.md:549`）。
- [ ] AI 生成图片满足 4.7 全部条件（提示词无 IP 词、工具商用条款、过程记录、如实申报）。

### C. 商标与 IP 清洁

- [ ] 用完整词表（`docs/IP_RENAME_MAP.md:16`，含 `岐路司` 异体字）跑 `scripts/license-audit.sh --words-file <full-terms>` 与 `rg` 复扫；A 类命中 0。
- [ ] B 类题材词（裸 cyberpunk 等）保留项在验收报告中列出；C 类技术标识符（Nintendo/PlayStation/Sony/VID/watchdog）不动并说明；D 类分析文档引用保留来源链接。
- [ ] 兼容白名单（legacy alias/存档迁移/迁移测试）逐条登记；深链新旧兼容已测（`docs/IP_RENAME_MAP.md:122-128`）。
- [ ] 产品名/包名/应用名/商店标题/仓库描述/PR 正文/Release 标题正文无 A 类词；GitHub 写操作已获用户授权并执行（`docs/IP_RENAME_MAP.md:255`）。
- [ ] **视觉核验（待实测项必须闭环）**：所有图标、三层分层图、海报、路线卡、截图、banner、showcase 视频抽帧人工看图或 OCR，确认无第三方角色/Logo/招牌文字；旧 IP 素材（如 `night-city.webp`）已替换或删除并重建引用。
- [ ] 赛事 KIT/分镜/评分表与最终包品牌一致（NetSight `docs/CONTEST_SUBMISSION_KIT.md` 的 Kiroshi/ctOS 卖点须同步改名，`docs/IP_RENAME_MAP.md:202,207`）。

### D. APK / Release 物

- [ ] 对最终签名 APK 跑 `scripts/license-audit.sh --apk <final.apk>`：dex/arsc/so strings 无 A 类词（或命中均为白名单）；包内资产台账与源仓一致。
- [ ] APK 由自有 release keystore 签名（非 debug 证书）、v2/v3  scheme、arm64-v8a、16KB 对齐等平台门另按 `docs/compliance/README.md:219-272` 执行。
- [ ] Release 资产（APK/banner/mp4）由清理后源码重建，哈希与构建对应；旧 Release 加取代说明；不把旧 IP APK 提交进任何 Git 分支。
- [ ] 真机（PICO Space Pro）安装最终包，核对中英文案无旧词、主题切换/深链/核心流程正常（只读 adb 与安装由设备窗口统一安排；本任务未做设备核验）。

### E. 轨道与流程

- [ ] IP 启发实验已在 `noncommercial/ip-learning` 分支 + 归档标签 + `IP_LEARNING_NOTICE.md` 隔离；A 轨 `main`/PR 不含 B 轨素材。
- [ ] 历史改写/旧 Release 删除/分支推送等外部写动作有用户明确授权记录；COI/参赛资格按 `docs/CONTESTS_AND_AWARDS.md` 与 `docs/handoff/GAPS_games-clones.md:244` 由用户本人闭环（COI 未过前不报名、不提交、不领奖、不开付费）。
- [ ] 审计日志、台账 commit、视觉核验记录归档到 `docs/handoff/` 或各仓 `docs/`，形成「提审包 IP 清洁」结论的证据链（`docs/handoff/GAPS_games-clones.md:245`）。

---

## 12. 待实测与未决项

| 项 | 状态 | 说明/下一步 |
|---|---|---|
| 图片/海报/视频/APK 内视觉 IP 内容与内嵌文字 | 待实测 | 脚本不做 OCR/视觉；需人工看图、ffmpeg 抽帧、OCR；`night-city.webp`/`arcane-castle.webp` 来源与画面、旧 banner/showcase/APK 优先（`docs/IP_RENAME_MAP.md:32,117,284`） |
| 六个仓改名后复扫 | 部分已实测 | 本文件 10.1 是 2026-12-04 04:30 快照；Codex 正在各 PR 分支执行改名（`docs/IP_RENAME_MAP.md:295-301`），合并后须用完整词表 + 本脚本复跑 |
| `--apk` 自测 APK 与 HEAD/签名/Release 对应 | 待实测 | 仅验证脚本功能；最终发布包须对清理后重建的签名 APK 重跑 |
| Freesound 32 个 cyberpunk-ui 音效与 Khronos DamagedHelmet 许可 | 待实测 | 逐文件查许可元数据，NC/旧 CC-BY-NC 移入 B 轨（`docs/handoff/GAPS_games-clones.md:237`） |
| cyber-fan 9 个 CC-BY 署名包是否被任何应用选用 | 已核实当前无引用 | 一旦选用按第 6 节落署名；素材库 2026-12-04 04:17 已有顶层汇总 `~/Developer/Personal/pico-asset-library/CATALOG.md`（汇总 8 份 `manifest.json` 共 23,791 条，核查者逐份求和复现：30+218+1478+22+17544+116+264+4119），但 GAPS 建议的逐包 `ASSET_INDEX.md`（来源/作者/SPDX/NC 边界/校验）与 Freesound 逐件许可判定仍待完成（`docs/handoff/GAPS_own-apps.md:245`） |
| 新命名最终选择（OptiScan/光鉴、Relay/接力、Metro Frost、Arcane 是否保留） | 待用户/产品决策 | `docs/IP_RENAME_MAP.md:81,381` |
| 商标/著作权法律结论、赛事与商店规则口径 | 非法律意见 | 以平台审核、权利方与法务意见为准；COI 由用户本人闭环 |
| 脚本增强（CREDITS.json 字段校验、OCR 集成、allowlist、CI job） | 未实现 | 本任务交付只读脚本与政策；CI 接入见 9.3 |
| 各应用 `ASSET_CREDITS.md`/`THIRD_PARTY_NOTICES.md` 回填 | 未执行 | 本任务只在 kit 仓写政策与脚本，不写六个应用仓（协作边界：应用仓代码/文档由 Codex 车道或后续授权任务处理，`docs/IP_RENAME_MAP.md:307`） |

---

## 13. 来源索引

**本仓文档（`pico-space-pro-kit-claude`，路径相对仓根）**

- `docs/IP_RENAME_MAP.md`：扫描词表与口径（:15-17）、命中总量（:36-42）、词项四分类（:46-53）、异体字补记（:59）、逐仓改名映射与素材锚点（:87-249）、非商业分支方案（:314-347）、验收命令与白名单（:362-371）、待核实项（:377-389）
- `docs/handoff/GAPS_games-clones.md`：M09 双轨制度与脚本需求（:239-245、:508）、CI license-audit 建议（:424）。注意：Neon 两张路线 webp「无脚本/源/许可写实 AI 图」的判定原文不在本文件 :361-365（:361 为空行、:365 为另一节），而在 `docs/handoff/GAPS_own-apps.md:361`（2026-12-04 核查更正）
- `docs/handoff/GAPS_ideas-ecosystem.md`：M4 IP 现状与双轨/素材闭环方案（:126-146）
- `docs/handoff/GAPS_own-apps.md`：素材库与各仓台账缺口（:240-248，含 Kenney 17,544 manifest、四主应用根级无 ASSET_CREDITS、GazeDrop 原创图标链、affectui 私有库边界、资产库零引用）、HoloVoice THIRD_PARTY_NOTICES 缺口（:280-285）、Neon 两张路线 webp 无出处 AI 图红线判定（:361）
- `docs/handoff/MASTER_BACKLOG.md`：T19 素材台账（:25、:94）、T47 Neon 扫净验收（:53、:122）
- `docs/compliance/README.md`：六应用合规总表（:15-27）、平台素材规格（:78-91）、签名/许可/打包通用步骤（:219-282）、审计仓路径与 HEAD（:320-326）
- `docs/compliance/wordspace.md`：ECDICT MIT 署名（:242、:305、:706）、模板图标/音频无许可（:708）、PICO SDK 专有许可张力（:705）
- `docs/compliance/holovoice.md`：组件许可清单（:144-147）、META-INF 许可排除修复（:547）、腾讯 HY 地区限制（:549）
- `docs/research/claude-sweep/free-3d-assets.md`：六级许可表（:29-43）、CC0 主力库（:45-111）、QAL/Sonniss/字体图标规则（:14-21、:96、:155、:176-178、:194）
- `docs/research/claude-brainstorm/vr-games-memes.md`：IP 红线与原创同构策略（:30、:106、:292、:567-584、:628）
- `scripts/zero-leak-audit.sh`：既有只读审计脚本与自排除/输出风格参照（:49-58）
- `examples/orbit-courier/ASSET_CREDITS.md`：kit 自带示例的素材台账范本（NASA CGI Moon Kit 来源、SHA-256 与重建命令）

**应用仓文件（仓名 + 仓内相对路径，均为本机同级只读检出）**

- `meme-museum-xr/ASSET_CREDITS.md`、`meme-museum-xr/web/art/CREDITS.json`、`meme-museum-xr/tools/build_credits.py`（A 轨台账样板与字段 schema）
- `neon-coaster-xr/game/public/assets/coaster-world/CREDITS.md`（Poly Haven CC0 逐文件台账）、`neon-coaster-xr/game/public/licenses/three.txt`、`neon-coaster-xr/game/src/worlds/shared/fxPool.ts:176`（B 类题材键实例）、`neon-coaster-xr/game/src/modes/leaderboard.ts:123`（兼容迁移谓词）
- `netsight-mr/web/public/lucide/LICENSE.txt`、`gazedrop-xr/daemon/internal/notices/LICENSES.txt`（依赖许可汇总实例）
- `wordspace-xr/third_party/ECDICT/LICENSE`（MIT 词库许可）

**仓库外本机依据（home 相对路径，非本仓内容）**

- `~/Developer/Personal/pico-asset-library/cyber-fan/LICENSE_NOTES.md` 与 `manifest.json`（1478 条；准入/排除/CC-BY 署名表/原创生成纹理）
- `~/Developer/Personal/pico-asset-library/fonts-icons/LICENSE_NOTES.md`（OFL 字体与图标集许可）
- `/tmp/claude-takeover/understand/DIGEST_repos.md`（2026-12-04 审计窗口只读摘要；第 163、185、372 行等）

**外部许可与来源 URL（2026-12-04 调研已访问，汇总自 `docs/research/claude-sweep/free-3d-assets.md` 与各台账）**

- CC0 1.0：https://creativecommons.org/publicdomain/zero/1.0/legalcode
- CC BY 4.0：https://creativecommons.org/licenses/by/4.0/ ；CC BY 3.0：https://creativecommons.org/licenses/by/3.0/
- SIL OFL 1.1：https://openfontlicense.org/
- Poly Haven 许可：https://polyhaven.com/license （2026-12-04 核查 HTTP 200）；Kenney 许可：官网入口 https://kenney.nl/ （HTTP 200），旧许可页 `https://kenney.nl/pages/license` 同日 curl 返回 404/站点 Error 页、Wayback 无快照，新许可页地址**待实测**；Kenney 资产 CC0 口径以 `~/Developer/Personal/pico-asset-library/kenney/manifest.json`（17,544 条）标注与 https://creativecommons.org/publicdomain/zero/1.0/legalcode 为准；ambientCG：https://ambientcg.com/ （HTTP 200）
- Quaternius QAL：https://quaternius.com/license.html ；Sonniss GDC 许可：https://sonniss.com/gdc-bundle-license/
- game-icons.net 许可：https://game-icons.net/about.html ；Lucide：https://lucide.dev/ ；Phosphor：https://phosphoricons.com/ ；Tabler：https://tabler.io/icons
- Pexels 许可：https://www.pexels.com/license/ ；Unsplash 许可：https://unsplash.com/license
- NASA CGI Moon Kit：https://svs.gsfc.nasa.gov/4720/
- PICO SDK License Terms：https://developer.picoxr.com/document/distribute/sdk-license-terms/
- 各应用与 PR/Release 的 GitHub 链接见 `docs/IP_RENAME_MAP.md:397-402`

**本次审计复现命令**

```bash
# 在 pico-space-pro-kit-claude 仓根（脚本为本仓 scripts/license-audit.sh）
for r in meme-museum-xr wordspace-xr holovoice-xr neon-coaster-xr netsight-mr gazedrop-xr; do
  bash scripts/license-audit.sh "../$r"
done
# APK 自测示例见 10.3
```
