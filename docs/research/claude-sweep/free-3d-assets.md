# PICO Space Pro 免费可商用素材来源与 glTF/GLB 推荐清单（3D / 音效 / 字体 / 图标）

> 调研日期：**2026-12-04**。主题：为 PICO Space Pro（B3110，PICO OS 6 / Android 16，眼手交互 + MR 透视）上的各项目（Neon Coaster、NetSight、HoloVoice、GazeDrop、Persona/Buffin/OpenLark 客户端与空间小游戏）建立一套**许可证干净、glTF/GLB 优先、可直接进比赛与商店**的免费素材供给体系。
> 本报告只补充 `docs/` 现有文档：`SPATIAL_GAME_STUDIES.md` 已在具体游戏点子中引用 Kenney / Poly Haven 的个别包，`research/claude-sweep/pico-dev-account.md` 已覆盖账号、上架、赛事与合规流程；本文做**全量来源核对、许可证分级、按场景的直链清单与工程管线**，不重复账号/审核内容。
>
> 证据分级：**【官方】**=素材站/许可协议/官方帮助页/官方 API 返回；**【第三方】**=GitHub 镜像、工具仓库、存档页；**【待验证】**=调研时无法从官方页面直接确认（反爬、JS 壳或网络不可达）。所有链接均在 2026-12-04 当天实际访问或通过官方 API/原始文件核对过。

---

## 结论速览

1. **CC0 是参赛 + 上架 + 公开开源仓库的唯一"零负担"许可证**：Poly Haven（HDRI/纹理/3D 模型全部 CC0）、Kenney（全站素材包标 CC0，署名非必需）、ambientCG（全部材质 CC0）、KayKit（CC0）、以及 Quaternius 仍带 **CC0 徽章的经典包**（如 Cyberpunk Game Kit、Ultimate Space Kit）都允许商用、修改、再分发且无需署名【官方：[Poly Haven License](https://polyhaven.com/license) · [Kenney Support](https://kenney.nl/support) · [ambientCG](https://ambientcg.com/) · [KayKit Space Base Bits](https://kaylousberg.com/game-assets/space-base-bits)】。
2. **Kenney 有一个直接命中 Neon Coaster 的 `Coaster Kit`：第三方镜像逐文件核对有 183 个 `.glb` 模块化轨道段（Kenney 官方页面当前标 180 assets，2024-11-13 发布）**，含 flume（水滑道）与 hanging（悬挂式）两大系列的直线、曲线、弯道、回环、山坡、起伏、倾斜、端盖与站台长椅，页面标 **CC0 License**【官方：[Kenney Coaster Kit](https://kenney.nl/assets/coaster-kit)；文件清单经第三方 CC0 镜像 [shorepine/kenney](https://github.com/shorepine/kenney) 的 `3d/coaster/` 目录逐文件核对（2026-12-04 复核：该目录恰有 183 个 `.glb`，`Textures/colormap.png` 一张图集）】。同站还有 Castle Kit（75 资产）、Nature Kit（330）、Space Kit（150）、Modular Space Kit、Space Station Kit、City Kit Commercial/Roads/Industrial/Suburban、Fantasy Town Kit、Racing/Car/Toy Car/Train Kit 等，**新包普遍直接交付 GLB + 一张 colormap 图集**，对移动端极其友好。
3. **Quaternius 的许可正在切换，必须逐包看徽章**：其官网许可页现在是自定义的 **Quaternius Asset License (QAL) v1.0（2026-08-28 更新）**——免费、可商用、无需署名、可嵌入产品销售，但**禁止把素材本身作为资产包再分发**；而 Cyberpunk Game Kit、Ultimate Space Kit 等经典包页面仍明确挂 **CC0 1.0 徽章**并提供 FBX/OBJ/Blend/glTF【官方：[QAL](https://quaternius.com/license.html) · [Cyberpunk Game Kit](https://quaternius.com/packs/cyberpunkgamekit.html) · [Ultimate Space Kit](https://quaternius.com/packs/ultimatespacekit.html)】。对公开 MIT 仓库，优先提交 CC0 包；QAL 包建议用脚本拉取到 gitignore 的 vendor 目录。
4. **Sketchfab 仍是最大的 glTF 现成库，但许可证逐模型不同，且 Sketchfab Store 已关闭**：官方帮助明确下载菜单提供**作者原始文件 + 自动转码 glTF + 多种贴图分辨率的 GLB + USDZ**；搜索用 "Downloadable" 过滤；CC0 无需署名，CC BY 必须署名，NC/Editorial 不可商用【官方：[Downloading 3D models](https://help.sketchfab.com/en/articles/16152217-downloading-3d-models) · [Store closed](https://help.sketchfab.com/en/articles/16152221-selling-licenses-store-closed)（页面日期 2026-10-07）· [License Agreement](https://sketchfab.com/licenses)】。
5. **Poly Pizza 是 Google Poly 遗产 + 社区低模的 GLB/glTF 聚合站，10,700+ 模型、有 API（需 key）**；注意 Poly by Google 遗产模型多为 **CC BY 3.0**（例：Ferris wheel 模型页标注 CC BY 3.0、格式 OBJ/glTF），用了就要署名 "Poly by Google"【官方：[Poly Pizza](https://poly.pizza/) · [模型示例](https://poly.pizza/m/1VmmK6Gus8f) · [Terms](https://poly.pizza/docs/tos) · [API 文档](https://poly.pizza/docs/api/v1.1)】。
6. **动画首选 Mixamo，但有两个硬约束**：官方 FAQ（Adobe 存档）明确 Mixamo 对任何 Adobe ID 免费、角色与动画可** royalty-free 用于个人/商业/非营利项目（含电子游戏）**，但**"Mixamo 不对国家码为中国的用户开放"**；且现网应用导出格式只有 FBX 系列（FBX Binary/ASCII、FBX for Unity、FBX 7.4/6.1）与 Collada，**没有 glTF/GLB，需要转换**；自动绑骨/动画库只支持双足人形【官方存档：[Mixamo FAQ (Wayback 2019)](https://web.archive.org/web/20191211194851/https://helpx.adobe.com/creative-cloud/faq/mixamo-faq.html)；导出格式经现网 [mixamo.min.js](https://www.mixamo.com/js/mixamo.min.1295a6f5.js) 核对；现行 FAQ 页 `https://helpx.adobe.com/creative-cloud/faq/mixamo-faq.html` 调研时对自动化访问返回 403，2026 年中国区可用性【待验证】】。
7. **音效有"一次下载、终身商用"的 Sonniss GDC 大包**：最新 **GDC 2026  bundle 为 7.47GB+、347+ 文件、5 个分卷**，官方曲目表 CSV 证实文件为 `.wav`；许可 v2.0（2026-08-27 生效）允许个人/商业项目免署名、无限项目、终身使用，可剪辑并随游戏销售，但**不得把音效本身作为音效库/素材包再分发，明确禁止 AI/ML 训练**；2015–2024 历届存档合计约 207GB，且**没有 GDC 2025 包**【官方：[GDC 2026](https://gdc.sonniss.com/) · [历届存档](https://sonniss.com/gameaudiogdc) · [License v2.0](https://sonniss.com/gdc-bundle-license/) · [2026 曲目表](https://docs.google.com/spreadsheets/d/1MkoGwA6FfgNXhye9wLnY0gNLvjEp4H2iYXM1YxMI6Qs/edit?usp=sharing)】。补充：Freesound 按 CC0/CC BY/CC BY-NC/Sampling+ 逐声音授权（需登录下载、有 API）；Kenney 的 Impact/Interface Sounds 是 CC0 短音；BBC 音效库 30,000+ 条仅个人/教育免费，**商用需另行授权**。
8. **字体与图标可以全部做到许可证干净且跨平台**：Google Fonts 绝大多数字体为 SIL OFL 1.1（已核对中文 [Noto Sans SC](https://github.com/google/fonts/blob/main/ofl/notosanssc/OFL.txt) 与赛博风 [Orbitron](https://github.com/google/fonts/blob/main/ofl/orbitron/OFL.txt) 的 OFL 文本，可子集化自托管）；图标用 [Material Symbols](https://fonts.google.com/icons)（[Apache-2.0](https://github.com/google/material-design-icons/blob/master/LICENSE)）、[Lucide](https://lucide.dev/)（[ISC](https://github.com/lucide-icons/lucide/blob/main/LICENSE)）、[Phosphor](https://phosphoricons.com/)（[MIT](https://github.com/phosphor-icons/web/blob/master/LICENSE)）、[Tabler](https://tabler.io/icons)（[MIT](https://github.com/tabler/tabler-icons/blob/main/LICENSE)）；游戏道具图标可用 [game-icons.net](https://game-icons.net/about.html)（**CC BY 3.0，必须按其格式署名**）；[Iconify](https://iconify.design/) 聚合 30 万+ 图标但**每个图标集许可不同**。**SF Symbols 是 Apple 平台专属**（官方页只列 iOS/iPadOS/macOS/watchOS/tvOS/visionOS，7,000+ 符号，许可随 SF Symbols app 分发），**不得打包进 PICO/Android 应用**。
9. **格式策略：GLB 优先，glTF 次之，FBX/OBJ/Blend 一律进转换管线**。Poly Haven 模型 API 证实每个模型提供 `gltf`（1k/2k/4k，`.gltf`+`.bin`+JPG 贴图）、`blend`、`fbx`、`usd`；Kenney 新包与 Quaternius/Poly Pizza 直接给 GLB/glTF；Khronos [glTF-Sample-Assets](https://github.com/KhronosGroup/glTF-Sample-Assets) 是渲染兼容性测试基准（**逐模型许可不同**，REUSE.toml 中大量经典测试模型为 CC0-1.0，部分为 CC-BY-4.0）。转换/压缩用 [glTF-Transform](https://github.com/donmccurdy/glTF-Transform)（MIT）、[meshoptimizer/gltfpack](https://github.com/zeux/meshoptimizer)（MIT）、[FBX2glTF](https://github.com/facebookincubator/FBX2glTF)、[obj2gltf](https://github.com/CesiumGS/obj2gltf)（Apache-2.0）、[glTF-Validator](https://github.com/KhronosGroup/glTF-Validator)（Apache-2.0）。
10. **时间窗口与合规动作**：PICO Space Program 2026 中国区作品提交 **2026-12-19 09:00（UTC+8）截止**（见同目录 [`pico-dev-account.md`](./pico-dev-account.md) 与 [Space Program 官网](https://spaceprogram-cn.picoxr.com/)）。建议在截止前用"全 CC0 + 少量已署名 CC-BY"组合完成参赛包，并在应用内做"素材致谢/开源许可"页与 `THIRD_PARTY_NOTICES.md`——这既是许可证义务，也是审核与赛事材料的加分项。

---

## 详细发现

### 一、许可证分级：先决定"能不能进公开仓库和商店"

调研中遇到的许可可归为六类，对本项目群的含义不同：

| 许可/条款 | 商用 | 修改 | 再分发素材本身 | 署名 | 本项目用法 |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **CC0 1.0**（Poly Haven、Kenney、ambientCG、KayKit、Quaternius 经典包、部分 Khronos 样例） | 是 | 是 | **允许**（可直接提交公开 MIT 仓库） | 不要求（建议致谢） | 首选，可 vendored 进 `assets/` |
| **CC BY 3.0/4.0**（Poly Pizza/Google Poly 遗产、Sketchfab 部分模型、game-icons.net、Freesound 部分声音、OGA 部分内容） | 是 | 是（须标注修改） | 允许（随许可） | **必须**：标题/作者/许可/链接 | 可用，但必须生成 credits 台账与应用内致谢页 |
| **CC BY-SA / OGA-BY**（OGA 常见） | 是 | 是 | 允许；SA 衍生需同许可；OGA-BY 专为可在 DRM 平台分发设计 | 必须 | 可用于游戏；PICO 包签名/商店 DRM 场景 OGA-BY 更稳妥【官方：[OGA FAQ](https://opengameart.org/content/faq)】 |
| **CC BY-NC / Sampling+**（Freesound 部分、Sketchfab 部分） | **否** | — | — | 是 | **比赛有奖金、商店付费/内购即不可用**，直接排除 |
| **平台自定义"产品内免费"许可**（Quaternius QAL v1.0、Unity Asset Store EULA、Mixamo、Sonniss v2.0） | 是（嵌入成品） | 通常允许 | **禁止把素材/素材库本身再分发**（即使修改后、即使免费） | QAL/Unity/Mixamo/Sonniss 均不要求 | 可进游戏/APK；**不要把原始素材提交到公开仓库**，用拉取脚本 + gitignore + 校验和管理 |
| **Sketchfab Standard 付费 / Editorial** | Standard 可（按发票授权范围）；**Editorial 禁商业/推广** | 受限 | 禁止单独转售/提取 | 按协议保留版权信息 | 本阶段以免费 CC 资源为主；付费包需逐单核对席位与用途【官方：[Sketchfab License Agreement](https://sketchfab.com/licenses)】 |

两个容易踩的点：

- **Unity Asset Store 免费资源不是"CC0"**。现行 [Unity Asset Store Terms of Service and EULA](https://unity.com/legal/as-terms) 第 2.2.1 条授予在自有 "Licensed Product" 中安装、嵌入、修改、 monetize（含 IAP）的权利；第 2.2.1.1 条明确禁止把 Asset 单独出售/分发/出租、禁止论坛拼单共享购买、**未经 Provider/Unity 明确同意禁止用 Asset 训练 AI/ML 模型**（2.2.1.1(g)，覆盖抓取、聚合、数据集与模型输入）。免费资源多为 `.unitypackage`（含 Unity 专用 shader/材质），用于 WebXR/three.js 或 Spatial Compose 原生管线时需要抽出 FBX/贴图并转换，转换后的几何/贴图仍受 EULA 约束。
- **Sonniss 与 Quaternius QAL、Mixamo 都有"禁止再分发素材本身"条款**。Neon Coaster 等仓库是公开 MIT 仓库：把这些来源的原始文件直接 commit 进仓库会构成再分发风险。正确模式是"**CC0 直接入库；自定义许可走清单 + 构建期拉取**"。

### 二、四大 CC0 主力库（直链、格式、规模）

#### 1. Poly Haven —— 写实 HDRI / 纹理 / 3D 模型，全部 CC0

- 许可原文："Our assets are all licensed as CC0"，明确覆盖 "All assets (HDRIs, textures and 3D models)"；"You can use our assets for any purpose, including commercial work"；无需署名；可再分发甚至放进售卖产品【官方：[Poly Haven License](https://polyhaven.com/license)】。
- 规模（2026-12-04 经官方 API 实时统计）：**3D 模型 522 个、HDRI 1,000 个、纹理 874 个**。模型分类中 nature 110、plants 57、rocks 37、industrial 98、furniture 85；HDRI 中 urban 500、nature 534、outdoor 707；纹理中 brick 108、concrete 80、wood 138、plaster-concrete 138、terrain 131【官方 API：[`https://api.polyhaven.com/assets?type=models`](https://api.polyhaven.com/assets?type=models)（hdris/textures 同理）】。
- 格式（以 `ArmChair_01` 的 files API 实测）：每个模型提供 **`gltf`（1k/2k/4k，含 `.gltf`+`.bin`+Diffuse/NorGL/Metal/Rough/Arm 等 JPG 贴图）**、`blend`、`fbx`、`usd`，贴图分辨率三档【官方 API：[`https://api.polyhaven.com/files/ArmChair_01`](https://api.polyhaven.com/files/ArmChair_01)】。注意其 glTF 是**分离文件包而非单 GLB**，入库前用 glTF-Transform 打包并压缩。
- 适用：MR 透视场景的写实环境光（HDRI 用于烘焙/IBL 参考；WebXR 中可用作环境贴图）、赛博城市的混凝土/砖/金属 PBR 材质、花园的写实植物与岩石、室内家具。`Poly Haven Studio` 等低对比摄影棚 HDRI 已被 `SPATIAL_GAME_STUDIES.md` 推荐。
- 自动化：官方 JSON API 无需 key 即可读资产列表与下载地址（`api.polyhaven.com`），适合写进 `spacepro assets fetch`。

#### 2. Kenney —— 低多边形模块化游戏包，CC0 且新包原生 GLB

- 许可：Kenney 支持页明确资产页内容为 "public domain licensed (CC0)"，可商用，"Attribution is not required"；仅要求不要单独使用 Kenney logo【官方：[Kenney Support](https://kenney.nl/support)】。第三方完整镜像 [shorepine/kenney](https://github.com/shorepine/kenney) 中每个包附带的 license 文件原文为 "License: (Creative Commons Zero, CC0) … You can use this content for personal, educational, and commercial purposes. Support by crediting 'Kenney' … (this is not a requirement)"【第三方：[LICENSE 示例（Castle Kit 2.0）](https://github.com/shorepine/kenney/blob/main/LICENSE.txt)】。
- 格式实测：镜像中**现代 Kenney 3D 包以 `.glb` 为主 + 一张 `Textures/colormap.png` 图集**（Coaster 183 个 GLB、Castle 76、Nature 329、City Commercial 41、Fantasy Town 167、Racing 112、Modular Space 40），这是最适合 PICO 移动端的形态（单文件、共享图集、draw call 友好）。
- 与本项目群直接相关的已核对直链（页面均显示 CC0 License 标记）：

| 包 | 直链 | 页面资产数/镜像 GLB 数 | 场景映射 |
| :--- | :--- | :--- | :--- |
| **Coaster Kit** | https://kenney.nl/assets/coaster-kit | 页面 180 assets（2024-11-13 发布）/ 镜像 183 GLB（flume + hanging 轨道段、回环、山坡、弯道、bench） | **Neon Coaster 过山车/水滑道核心** |
| Castle Kit | https://kenney.nl/assets/castle-kit | 页面 75 / 镜像 76 GLB | Neon Coaster · Arcane Castle 路线、城堡小游戏 |
| Fantasy Town Kit | https://kenney.nl/assets/fantasy-town-kit | 167 GLB | 魔法城镇/花园边缘 |
| Nature Kit | https://kenney.nl/assets/nature-kit | 页面 330 / 镜像 329 GLB | 花园回奏、MR 自然布景 |
| Mini Forest | [Kenney 3D 分类索引](https://kenney.nl/assets/category:3D)（包 slug 见镜像 `3d/mini-forest`） | 镜像 22 GLB | 微缩花园 |
| Space Kit（3D） | https://kenney.nl/assets/space-kit | 页面 150（2020-08-27 发布） | 太空邮差三关（现有文档已引 itch 镜像） |
| Modular Space Kit | https://kenney.nl/assets/modular-space-kit | 40 GLB（走廊/房间/门/激光栅） | 空间站关卡拼装 |
| Space Station Kit | https://kenney.nl/assets/space-station-kit | 97 模型 | 大型空间站 |
| City Kit (Commercial) | https://kenney.nl/assets/city-kit-commercial | 41 GLB | Rainline City 赛博城基底 |
| City Kit (Roads) | https://kenney.nl/assets/city-kit-roads | 72 | 道路/高架 |
| City Kit (Industrial) | https://kenney.nl/assets/city-kit-industrial | 25 | 工业区/港口 |
| City Kit (Suburban) | https://kenney.nl/assets/city-kit-suburban | 40 | 海岸邮路小镇 |
| Retro Urban Kit | https://kenney.nl/assets/retro-urban-kit | 124 | 复古城市/侦探剧场 |
| Racing Kit | https://kenney.nl/assets/racing-kit | 页面 110 / 112 GLB | 过山车车辆/赛车 |
| Car Kit | https://kenney.nl/assets/car-kit | 页面 45 / 50 | 城市车流 |
| Toy Car Kit | https://kenney.nl/assets/toy-car-kit | 157 | 微缩/可爱风 |
| Train Kit | https://kenney.nl/assets/train-kit | 103 | 侦探列车、海岸线路 |
| Pirate Kit | https://kenney.nl/assets/pirate-kit | 72 | 潮汐灯塔/海盗船（现有文档已引） |
| Marble Kit | https://kenney.nl/assets/marble-kit | 162 | 弹珠补桥（现有文档已引） |
| Furniture Kit | https://kenney.nl/assets/furniture-kit | 140 | 微缩侦探家具（现有文档已引） |
| Modular Dungeon Kit | https://kenney.nl/assets/modular-dungeon-kit | 39 | 城堡内部 |
| Minigolf Kit | https://kenney.nl/assets/minigolf-kit | 126 | 空间小游戏备选 |
| Factory Kit | https://kenney.nl/assets/factory-kit | 143 | 工业/赛博场景 |
| Impact Sounds | https://kenney.nl/assets/impact-sounds | CC0 短音 | 交互打击音（现有文档已引） |
| Interface Sounds | https://kenney.nl/assets/interface-sounds | CC0 UI 音 | GazeDrop/NetSight/HoloVoice 提示音 |

- 一站式打包：[Kenney Game Assets All-in-1](https://kenney.itch.io/kenney-game-assets)（itch 上的全量包，付费/自愿打赏模式获取，但单个资产包在 kenney.nl 均免费且 CC0）。2026 年 Kenney 仍在更新（日媒 2026-05 报道 Factory Kit 更新至 140+ 模型、2026-12-01 报道 Animated Characters Protagonists 更新）【媒体：[ゲームメーカーズ 2026-05-12](https://gamemakers.jp/article/2026_05_12_137064/) · [2026-12-01](https://gamemakers.jp/article/2026_12_01_152430/)】，说明该来源活跃、链接稳定。

#### 3. Quaternius —— 风格化低模大礼包，注意 CC0 与 QAL 双轨

- 官网首页列出 **84 个包**的精确路径，覆盖本项目全部主题【官方：[quaternius.com](https://quaternius.com/)】。
- 许可双轨（重要）：
  - 经典包页面挂 **CC0 1.0 徽章**：Cyberpunk Game Kit 页面原文 "CC0"、"free to use in personal and commercial projects"，格式行列出 **FBX / OBJ / Blend / glTF**【官方：[Cyberpunk Game Kit](https://quaternius.com/packs/cyberpunkgamekit.html)】；Ultimate Space Kit 同样挂 CC0，**92 个 Models**，"In FBX, OBJ, glTF and Blend formats, free to use in personal and commercial projects"【官方：[Ultimate Space Kit](https://quaternius.com/packs/ultimatespacekit.html)】。
  - 官网许可页现为 **QAL v1.0（Last updated: 8/28/2026）**：授予全球、免版税、非独占、永久的个人/教育/商业使用许可，可复制修改、嵌入 Product 并发布销售，**无需署名**；但不得 "Resell or redistribute the Assets themselves"（不得把素材本身作为独立资产/包/库存/模板再分发，修改后也不行），不得冒认作者【官方：[QAL](https://quaternius.com/license.html)】。
  - 实操：下载每个包后先看页面徽章与包内 LICENSE；**CC0 包可直接进公开仓库；QAL 包只进构建期 vendor**。两者对"上架 PICO 商店的成品"都完全够用。
- 场景直链精选：
  - 赛博朋克城市：[Cyberpunk Game Kit](https://quaternius.com/packs/cyberpunkgamekit.html)（CC0 已核对）、[Downtown City MegaKit](https://quaternius.com/packs/downtowncitymegakit.html)、[Modular Streets Pack](https://quaternius.com/packs/modularstreets.html)、[Sci-Fi Essentials Kit](https://quaternius.com/packs/scifiessentialskit.html)、[Modular Sci-Fi Megakit](https://quaternius.com/packs/modularscifimegakit.html)。
  - 太空：[Ultimate Space Kit](https://quaternius.com/packs/ultimatespacekit.html)（CC0，92 模型）、[Ultimate Spaceships Pack](https://quaternius.com/packs/ultimatespaceships.html)、[Ultimate Modular Sci-Fi Pack](https://quaternius.com/packs/ultimatemodularscifi.html)、[Animated Robot Pack](https://quaternius.com/packs/animatedrobot.html)、[Animated Mech Pack](https://quaternius.com/packs/animatedmech.html)。
  - 花园/自然：[Stylized Nature MegaKit](https://quaternius.com/packs/stylizednaturemegakit.html)、[Ultimate Stylized Nature Pack](https://quaternius.com/packs/ultimatestylizednature.html)、[Stylized Tree Pack](https://quaternius.com/packs/stylizedtree.html)、[Ultimate Nature Pack](https://quaternius.com/packs/ultimatenature.html)、[Ultimate Crops Pack](https://quaternius.com/packs/ultimatecrops.html)。
  - 城堡/奇幻：[Medieval Village MegaKit](https://quaternius.com/packs/medievalvillagemegakit.html)、[Modular Medieval Building Pack](https://quaternius.com/packs/modularmedievalbuildings.html)、[Fantasy Props MegaKit](https://quaternius.com/packs/fantasypropsmegakit.html)、[Ultimate Fantasy RTS](https://quaternius.com/packs/ultimatefantasyrts.html)、[Modular Dungeons Pack](https://quaternius.com/packs/modulardungeon.html)、[Bestiary - Dungeon Monsters Kit](https://quaternius.com/packs/bestiarydungeonmonsterskit.html)。
  - 载具/角色动画：[Cars Pack](https://quaternius.com/packs/cars.html)、[Modular Train Pack](https://quaternius.com/packs/modulartrain.html)、[Ships Pack](https://quaternius.com/packs/ships.html)、[Universal Animation Library 2](https://quaternius.com/packs/universalanimationlibrary2.html)、[Universal Base Characters](https://quaternius.com/packs/universalbasecharacters.html)、[Ultimate Animated Character Pack](https://quaternius.com/packs/ultimatedanimatedcharacter.html)。

#### 4. ambientCG —— CC0 PBR 材质（1K–8K），新增 HDRI 与 3D 模型

- 官网首页声明 "All assets are released under the Creative Commons CC0 license"，"free to use without attribution"，含商业用途；站点现有 PBR 材质、Substance、HDRI、HDRI elements、3D models、terrain 等分类【官方：[ambientCG](https://ambientcg.com/)】。
- 分辨率/格式经 API 实测（以 `Wood096` 为例）：每个材质提供 **1K/2K/4K/8K 的 JPG 与 PNG ZIP**（如 `Wood096_2K-JPG.zip` 约 19.6MB、`Wood096_4K-JPG.zip` 约 80.8MB），ZIP 内为整套 PBR 贴图【官方 API：[`https://ambientcg.com/api/v1/full_json?id=Wood096`](https://ambientcg.com/api/v1/full_json?id=Wood096)；下载示例 `https://ambientcg.com/get?file=Wood096_2K-JPG.zip`】。
- 用法：PICO 移动端统一取 **1K/2K JPG**，经 glTF-Transform/KTX2 转 Basis；赛博城用金属/混凝土/沥青/格栅类（API 可按 tag 检索，如 `q=carpet`、`q=flooring`），花园用 Ground/Grass/Wood/Stone，城堡用 Brick/Stone/Wood。

### 三、聚合与 UGC 平台：Sketchfab、Poly Pizza、OpenGameArt

#### 1. Sketchfab —— 最大的可下载 3D 库，善用转码 GLB 与许可过滤

- 下载机制（官方帮助原文要点）：模型页 "Download 3D Model" 菜单提供**作者上传的原始文件**（含贴图/材质，可能是 FBX/OBJ）、**"a transcoded glTF version of the model"**、**"various GLB versions of the model with different texture resolutions"**、以及可在 Apple Quick Look 加载的转码 USDZ；只有作者启用下载的模型才有按钮；搜索可用 "Downloadable" 过滤【官方：[Downloading 3D models](https://help.sketchfab.com/en/articles/16152217-downloading-3d-models)】。
- 许可：每个模型页标注 CC0 / CC BY / CC BY-SA / CC BY-NC 等或 All Rights Reserved；官方帮助明确 "CC models generally require credit except CC0"。平台付费协议页区分 Standard License（可商业使用、一次性/订阅、单席位、禁止单独转售素材）与 Editorial License（**禁止任何商业/推广用途**），且 "You are licensing the Licensed Material from Licensor, not from Sketchfab"【官方：[Sketchfab License Agreement](https://sketchfab.com/licenses)】。
- **重要时效变化**：官方帮助文章 "Selling licenses (Store closed)" 明确 "The Sketchfab Store has closed and models can no longer be bought or sold on Sketchfab"，但免费模型仍可通过 Downloadable 过滤找到（文章页面日期 2026-10-07）【官方：[Store closed](https://help.sketchfab.com/en/articles/16152221-selling-licenses-store-closed)；合集索引 [Downloading, Printing, & Licensing](https://help.sketchfab.com/en/collections/19704692-downloading-printing-licensing)】。这意味着 2026 年做素材调研应以**免费 CC 下载**为主，不要依赖 Sketchfab Store 采购流程；既有购买许可的延续见专门文章【待验证全文】。
- 实操建议：在 Sketchfab 搜索时同时勾选 Downloadable + CC0；优先选带 glTF/GLB 转码的模型直接下载 GLB 多分辨率版本；CC-BY 模型把作者/链接/许可写入台账。

#### 2. Poly Pizza —— 10,700+ 低模，Google Poly 遗产 + 社区上传

- 首页自称 "Free 3D models for everyone"、"10,700+ free models"，提供分类、搜索、免费资产包与 API 文档【官方：[poly.pizza](https://poly.pizza/)】。
- 许可机制：Terms 规定下载时须遵守**该模型当时适用的 Creative Commons 许可**，平台不统一授权；用户保留所有权；禁止未经书面许可的抓取/数据挖掘/AI 训练【官方：[Poly Pizza Terms](https://poly.pizza/docs/tos)】。API（`https://api.poly.pizza/v1/...`）实测返回 `{"error":"You need an API key to do that dingus"}`，即**程序化访问需申请 API key**【官方：[API v1.1 文档](https://poly.pizza/docs/api/v1.1)】。
- 关键坑：**"Poly by Google" 官方遗产模型多为 CC BY 3.0**。实测搜索 "roller coaster" 的结果页中，"Ferris wheel"（Poly by Google，`/m/1VmmK6Gus8f`）模型页标注 "Creative Commons Attribution"（链接 CC BY 3.0），格式为 **OBJ/GLTF**【官方：[模型页](https://poly.pizza/m/1VmmK6Gus8f) · [搜索结果](https://poly.pizza/search/roller%20coaster)】。该搜索还给出 Steam Train、Bullet train、Minecart、Rails、Race Track、Merry-go-round、Funicular 等游乐园/轨道相关模型（25 条），可作为 Neon Coaster 的补充道具，但**每条都要单独看许可**；搜索结果中唯一的 "Stylized Amusement Park / Roller Coaster" 是 Halberstram Art 的 Unity Asset Store 付费包（[Asset Store 链接](https://assetstore.unity.com/packages/slug/197863)）：Poly Pizza 搜索卡片内嵌标价 **$25**，Unity 官网该页 2026-12-04 实测标价 **$27.50**（价格随地区/时间变动，以商店页为准），不属于免费来源。
- 定位：低模/风格化道具的快速补充库，适合找摩天轮、车厢、火箭、街机等"单点道具"；不建议作为场景主体来源（许可混杂、质量参差）。

#### 3. OpenGameArt —— 老牌游戏素材社区，许可证最杂但音频/2D 丰富

- 官方 FAQ 明确："Yes, you can use any of the art submitted to this site. Even in commercial projects. Just be sure to adhere to the license terms."；每个提交页在 "Copyright/Attribution Notice" 给出作者要求；无特别说明时官方推荐署名格式：`"[asset name]" by [author name] licensed [license(s)]: [asset url]`，并放进游戏 credits 文件与 credits 屏【官方：[OGA FAQ](https://opengameart.org/content/faq)】。
- 接受的许可包括 CC0、CC-BY、CC-BY-SA、**OGA-BY 3.0/4.0**（CC-BY 衍生，移除了"禁止技术保护措施"限制，**允许在含 DRM 的平台分发**——对 PICO 商店包签名场景友好）、GPL 2/3（FAQ 提醒 GPL 艺术素材对闭源/商业项目有传染性风险，需谨慎）、WTFPL 等【官方：[OGA FAQ](https://opengameart.org/content/faq)】。
- 站点分类含 2D Art、3D Art、Textures、Music、Sound Effects；适合找背景音乐、2D 图标/UI、像素风素材与 3D 道具。使用时**逐资源记录双许可（很多资源同时标 CC-BY/GPL，可择一）**。

### 四、角色与动画：Mixamo 与 CC0 动画包

- **Mixamo（Adobe）**：见结论 6。补充工程事实：现网下载器的格式选项在其前端 bundle 中为 `FBX Binary(.fbx) value=fbx7_2019`、`FBX ASCII`、`FBX for Unity(.fbx) value=fbx7_unity`、`FBX 7.4`、`FBX 6.1`，另有 Collada 选项；**无 glTF 导出**【第三方/现网文件：[mixamo.min.js](https://www.mixamo.com/js/mixamo.min.1295a6f5.js)】。流程：Mixamo 下载 FBX → [FBX2glTF](https://github.com/facebookincubator/FBX2glTF) 或 Blender 无头转换为 GLB（注意骨骼/动画命名与 skinning）→ glTF-Transform 压缩。官方存档 FAQ 的许可原文："Mixamo is available free for anyone with an Adobe ID and does not require a subscription to Creative Cloud"；"You can use both characters and animations royalty free for personal, commercial, and non-profit projects including: … Creating films; Creating video games"；限制包括 "Mixamo is not available for users who have a country code from China"、企业/联邦 ID 不可用、自动 rig 仅双足人形【官方存档：[Mixamo FAQ 2019 快照](https://web.archive.org/web/20191211194851/https://helpx.adobe.com/creative-cloud/faq/mixamo-faq.html)】。**对中国大陆开发者的现实路径**：优先用 Quaternius/KayKit 的 CC0 带动画角色（如 [Universal Animation Library 2](https://quaternius.com/packs/universalanimationlibrary2.html)、[KayKit Character Animations](https://kaylousberg.com/game-assets/character-animations)、[Animated Characters Protagonists（Kenney，2026-12 更新）](https://gamemakers.jp/article/2026_12_01_152430/)）；若一定要 Mixamo，需自行解决 Adobe 账号区域与网络，并在接入前以现行 FAQ/协议复核【待验证】。
- **KayKit（Kay Lousberg）**：18 个包索引含 [Space Base Bits](https://kaylousberg.com/game-assets/space-base-bits)、[City Builder Bits](https://kaylousberg.com/game-assets/city-builder-bits)、[Forest Nature Pack](https://kaylousberg.com/game-assets/forest-nature-pack)、[Dungeon Remastered](https://kaylousberg.com/game-assets/dungeon-remastered)、[Characters: Adventurers](https://kaylousberg.com/game-assets/characters-adventurers)、[Character Animations](https://kaylousberg.com/game-assets/character-animations)、[Furniture Bits](https://kaylousberg.com/game-assets/furniture-bits) 等；Space Base Bits 页面明确 "Free for personal and commercial use, no attribution required. (CC0 Licensed)"，格式 **`.OBJ` / `.FBX` / `.GLTF`**，下载在 [kaylousberg.itch.io/space-base-bits](https://kaylousberg.itch.io/space-base-bits)【官方：[KayKit Space Base Bits](https://kaylousberg.com/game-assets/space-base-bits) · [游戏资产索引](https://kaylousberg.com/game-assets)】。
- **Ready Player Me（可选，Persona 方向）**：以 GLB 导出的可定制全身头像闻名，适合 Persona/Buffin 类虚拟形象；但本次调研环境对 `readyplayer.me` 与 `docs.readyplayer.me` 的连接/DNS 均失败（curl code 000、WebFetch ENOTFOUND），**其现行开发者条款、商用边界与头像再分发规则未取得可引用官方来源，列入待验证**，不在参赛包中优先使用。

### 五、Unity Asset Store 免费资源：能用，但要按 EULA 转换与管理

- 入口：[Unity Asset Store](https://assetstore.unity.com/)（可按 Price=Free、3D/Audio/Fonts 筛选；"Top Free Assets" 是官方长期榜单）。
- 条款要点（[Asset Store Terms of Service and EULA](https://unity.com/legal/as-terms)，2026 年仍在线，页脚 Copyright © 2026 Unity Technologies）：
  - 授权范围：END-USER 可在属于自己的无限台电脑上安装使用 Asset；可将 Asset "incorporated and embedded in that Licensed Product"，可修改、可在 Licensed Product 中 monetize（含 IAP）、可用于营销物料。
  - 限制（2.2.1.1）：不得论坛拼单；不得让 Licensed Product 用户转售/分发/出租 Asset；**不得把 Asset 单独复制、分发、再许可、出售或商业化**；UGC 为主的产品未经授权不得 monetize Asset；**未经 Provider/Unity 明确同意不得用 Asset 训练 AI/ML 模型**（2.2.1.1(g)）。
  - 含义：把免费 Unity 资源用于 PICO 游戏（无论 Unity 还是导出到 WebXR）属于"嵌入成品"，合规；但 (a) 不要把 `.unitypackage` 解压出的原始资源放进公开仓库；(b) 个别发布者可在标准 EULA 之外附加条款，每个资源页的 License 字段要单独看；(c) Unity 专用 shader/材质迁移到 three.js/Spatial Compose 会有视觉损失，优先选含通用 FBX/glTF + 标准 PBR 贴图的包。
- 对本项目群的定位：**兜底与灵感库**，不是 glTF 优先清单的主力；Neon Coaster 这类 WebXR 项目应优先 Kenney/Quaternius/Poly Haven 的原生 glTF/GLB。

### 六、音频来源：Sonniss 大包 + Freesound + Kenney + BBC 红线

- **Sonniss GDC Game Audio Bundle（首选音效库）**：
  - 最新 [GDC 2026 页](https://gdc.sonniss.com/)："7.47GB+ of Sound Effects"、"347+ Files"、5 个 ZIP 分卷 + Google Drive 镜像 + 官方 torrent；"royalty-free and commercially usable"、"No attribution is required"、"use them on an unlimited number of projects for the rest of your lifetime"；限定 media production（games, film, TV, interactive projects）；"Use for AI/ML training is strictly prohibited"。官方曲目表（Google Sheets CSV）表头为 `FILENAME,LIBRARY NAME,SUPPLIER,URL`，文件名全部 `.wav`（如 `AEROJet_Blast Off Clean_344 Audio_Air Designed.wav`），供应商含 344 Audio 等【官方：[GDC 2026](https://gdc.sonniss.com/) · [曲目表 CSV](https://docs.google.com/spreadsheets/d/1MkoGwA6FfgNXhye9wLnY0gNLvjEp4H2iYXM1YxMI6Qs/export?format=csv)】。
  - 历届 [GameAudioGDC 存档](https://sonniss.com/gameaudiogdc)：2015（5 卷 9.0GB）、2016（6/12.9GB）、2017（9/19.2GB）、2018（8/29.3GB）、2019（8/26.2GB）、2020（14/48.2GB）、2021–2023（14/38.7GB）、2024（9/23.5GB），合计约 207GB；页面明确 "There was no GDC 2025 bundle"。下载直链模式稳定（`https://downloads.sonniss.com/Sonniss.com-GDC2024-GameAudioBundle1of9.zip` 等，页面给出全部链接与 torrent）。
  - 许可 [GDC Bundle License v2.0](https://sonniss.com/gdc-bundle-license/)（**2026-08-27 生效**，适用于该日后下载）：全球非独占免版税；无限项目、终身；可修改、可随游戏/影片同步使用并销售；**不得声称录制原创、不得原样转售音效、未经书面许可不得把音效作为音效/库/样本包/资产包/模板/SDK 分发（修改/重设计后仍受约束）**；团队成员可为同一项目共享；官方 torrent 做种允许；**专节禁止 AI 训练/用途**；英国法管辖。
  - 选型建议：不必全量下载；按场景从曲目表筛选关键词（wind、whoosh、rollercoaster、crowd、city、rain、forest、birds、space、sci-fi、UI、impact、castle、medieval），只入库精选 WAV 并转码为 Ogg/Opus 或 AAC 进 APK。
- **Freesound（按需补特定声音）**：三种 CC 许可 + 遗留 Sampling+；CC0 可任意用（不能冒称作者），CC BY 必须按"标题/上传者/声音链接/许可"署名，**CC BY-NC 与 Sampling+ 不可用于商业/获奖作品**；下载必须登录账号；提供 API（[文档](https://freesound.org/docs/api/)）；原始文件格式含 MP3/FLAC/Ogg/AIFF/WAV，预览为低码率【官方：[Freesound FAQ](https://freesound.org/help/faq/)】。建议用 API 按 `license:"Creative Commons 0"` 过滤检索。
- **Kenney 音频（CC0 短音，最适合 UI/交互）**：[Impact Sounds](https://kenney.nl/assets/impact-sounds)、[Interface Sounds](https://kenney.nl/assets/interface-sounds) 等包页面均标 CC0；`SPATIAL_GAME_STUDIES.md` 已用 Impact Sounds 做花园回奏的区分音。
- **OpenGameArt 音频/音乐**：按其许可体系（见上），适合找循环背景音乐；注意 CC-BY 署名与 GPL 风险。
- **BBC Sound Effects（红线示例）**：[BBC Sound Effects Archive](https://sound-effects.bbcrewind.co.uk/licensing) 首页自述可搜索 **over 30,000** 条音效，"use them in your own personal/educational projects, or licence them for use"——即个人/教育免费，**商业游戏/上架需向 BBC 取得授权（RemArc 许可体系）**。本项目群商业上架与参赛不应直接使用【官方页面（JS 应用，本次仅取得首屏文案）；具体授权价格/流程【待验证】】。
- 音乐补充方向（本次未逐一核对官方许可页，列入待验证）：Kevin MacLeod Incompetech（CC BY 4.0 为主，需署名）、Free Music Archive、OpenGameArt Music；若要零署名背景音乐，优先 Kenney 音乐包或 CC0 来源并逐曲核对。

### 七、字体与图标：跨平台、可商用、可子集化

- **字体**：
  - [Google Fonts](https://fonts.google.com/) 仓库说明：每个字体家族目录含许可证文件，"Most of the fonts in the collection use the SIL Open Font License, v1.1"，所有字体允许再分发，可自托管（如 [Fontsource](https://fontsource.org/) 提供 NPM 包）【官方：[google/fonts README](https://github.com/google/fonts/blob/main/README.md)】。
  - 中文 UI 首选 **Noto Sans SC**（[OFL.txt 已核对](https://github.com/google/fonts/blob/main/ofl/notosanssc/OFL.txt)，Copyright 2014–2021 Adobe，SIL OFL 1.1）；需要衬线/文化感可用 Noto Serif SC（同 OFL）。**务必子集化**（`fonttools subset` 或 `pyftsubset` 按常用 3500 汉字 + 界面文案），完整 Noto Sans SC 字重可达数 MB–十几 MB，不适合直接进 APK。
  - 赛博/科技风英文展示字体：**Orbitron**（[OFL 已核对](https://github.com/google/fonts/blob/main/ofl/orbitron/OFL.txt)）、Rajdhani、Share Tech Mono；过山车欢乐风可用 Fredoka / Baloo 2（均 OFL，使用前在仓库确认对应 OFL 文件）。
  - OFL 允许商用与嵌入应用，但**不能单独出售字体本身**，且 Reserved Font Name 限制改名再发布——子集化嵌入 App 完全合规。
- **图标库（均为可商用宽松许可，已核对 LICENSE 原文）**：

| 库 | 直链 | 许可证（已核对） | 风格/适用 |
| :--- | :--- | :--- | :--- |
| Material Symbols / Material Icons | https://fonts.google.com/icons · [仓库 LICENSE](https://github.com/google/material-design-icons/blob/master/LICENSE) | **Apache-2.0** | 可变字重/填充/圆角，Android/Spatial Compose 与 Web 通吃；与 PICO 系统 Material 审美最接近 |
| Lucide | https://lucide.dev/ · [LICENSE](https://github.com/lucide-icons/lucide/blob/main/LICENSE) | **ISC**（2026 版权行） | 简洁线性图标，React/Vue/SVG/字体；NetSight 赛博 HUD、GazeDrop 传输状态首选 |
| Phosphor | https://phosphoricons.com/ · [LICENSE](https://github.com/phosphor-icons/web/blob/master/LICENSE) | **MIT**（master 分支） | 6 种字重（thin/light/regular/bold/fill/duotone），适合层级化空间 UI |
| Tabler Icons | https://tabler.io/icons · [LICENSE](https://github.com/tabler/tabler-icons/blob/main/LICENSE) | **MIT** | 5,000+ 线性图标，覆盖设备/网络/音频 |
| game-icons.net | https://game-icons.net/ · [About/License](https://game-icons.net/about.html) | **CC BY 3.0** | 数千个游戏主题图标（武器/道具/成就）；**必须署名**，官方建议格式 `Icons made by {author}. Available on https://game-icons.net` |
| Iconify | https://iconify.design/ | 框架代码 MIT/Apache；**图标集各自许可** | 30 万+ 图标统一 API/组件；用前按集核对许可（推荐只取 Lucide/Phosphor/Tabler/Material 等宽松集） |
| SF Symbols | https://developer.apple.com/sf-symbols/ | Apple 专有许可（随 SF Symbols app 分发） | **仅限 Apple 平台应用**；PICO/Android 禁用，用上述替代 |

- 工程建议：把选定图标导出为 **SVG 源 + 多密度 PNG/WebP**（启动器 1024 分层图标另按 PICO R1001 要求做，见 `pico-dev-account.md` 与 kit 的 `SP-PXRC-R1001` lint 规则）；WebSpatial 侧用 SVG/React 组件，Spatial Compose 侧用 VectorDrawable 或 PNG；统一进 `tools/spatial-lint` 的设计令牌体系（`spatial-tokens.css` / `SpatialTokens.kt`）。

### 八、glTF/GLB 优先的推荐清单（按四大场景）

> 选择原则：**同一需求优先 CC0 + 原生 GLB/glTF**；CC-BY 仅在不可替代时使用并登记署名；写实素材用于 MR 透视与环境光，低模素材用于风格化游戏。所有模型入库前过一遍"转换 → 压缩 → 校验 → 台账"。

#### 场景 A：过山车 / 游乐园（Neon Coaster 主路线与新玩法）

| 需求 | 首选资产（直链） | 许可/格式 | 备注 |
| :--- | :--- | :--- | :--- |
| 轨道模块化段（直/弯/回环/坡/起伏/水滑道/悬挂） | [Kenney Coaster Kit](https://kenney.nl/assets/coaster-kit)（183 GLB） | CC0 / GLB | 与现有程序化样条轨道互补：可做"轨道积木编辑器"或新路线 |
| 过山车车辆/车厢 | [Kenney Racing Kit](https://kenney.nl/assets/racing-kit) · [Car Kit](https://kenney.nl/assets/car-kit) · [Toy Car Kit](https://kenney.nl/assets/toy-car-kit) · [Quaternius Cars Pack](https://quaternius.com/packs/cars.html) | CC0（Kenney 页面已核）/ GLB；Quaternius 包页 FBX/OBJ/Blend/glTF | 车辆可按轨道方向做吸附 |
| 游乐园设施（摩天轮/旋转木马/铁轨/矿车） | [Poly Pizza 搜索 roller coaster](https://poly.pizza/search/roller%20coaster) 中的 Ferris wheel（[CC BY 3.0 示例](https://poly.pizza/m/1VmmK6Gus8f)）、Steam Train、Minecart、Rails | 逐模型 CC BY/CC0 / OBJ+glTF | CC-BY 必须署名 Poly by Google 等 |
| 站台/长椅/围栏/售票 | Coaster Kit 自带 bench；[Kenney Furniture Kit](https://kenney.nl/assets/furniture-kit)；[Quaternius Fantasy Props](https://quaternius.com/packs/fantasypropsmegakit.html) | CC0 / GLB | — |
| 音效 | [Sonniss GDC 2026](https://gdc.sonniss.com/) 筛选 rollercoaster/wind/whoosh/crowd；[Kenney Impact Sounds](https://kenney.nl/assets/impact-sounds) | Sonniss v2.0（产品内免署名、禁再分发/AI 训练）；Kenney CC0 | 空间音频按声源定位（参考 HoloVoice 的空间方位经验与 PICO Spatial Audio 样例） |
| 字体/图标 | Orbitron/Fredoka（OFL）；Lucide/Phosphor（ISC/MIT）；game-icons 成就图标（CC BY 署名） | 宽松 | 速度 HUD、路线选择图标 |

#### 场景 B：赛博朋克城市（Rainline City 路线 + NetSight Kiroshi 美学）

| 需求 | 首选资产（直链） | 许可/格式 | 备注 |
| :--- | :--- | :--- | :--- |
| 赛博城建筑/道具/招牌骨架 | [Quaternius Cyberpunk Game Kit](https://quaternius.com/packs/cyberpunkgamekit.html)（CC0 徽章，glTF） | CC0 / FBX·OBJ·Blend·glTF | 本场景最对口的成套包 |
| 城市楼宇/街道模块 | [Quaternius Downtown City MegaKit](https://quaternius.com/packs/downtowncitymegakit.html) · [Modular Streets](https://quaternius.com/packs/modularstreets.html) · [Kenney City Kit Commercial](https://kenney.nl/assets/city-kit-commercial)（41 GLB）· [City Kit Roads](https://kenney.nl/assets/city-kit-roads)（72）· [Retro Urban Kit](https://kenney.nl/assets/retro-urban-kit)（124） | Kenney CC0/GLB；Quaternius 逐包徽章 | Kenney GLB 可直接进 three.js |
| 工业/高架/港口 | [Kenney City Industrial](https://kenney.nl/assets/city-kit-industrial) · [Factory Kit](https://kenney.nl/assets/factory-kit)（143）· [Poly Haven industrial 类 98 模型](https://polyhaven.com/) | CC0 / GLB | 写实工业件可与低模城混搭 |
| 路面/混凝土/金属/砖 PBR | [ambientCG](https://ambientcg.com/)（CC0，1K/2K）；[Poly Haven textures](https://polyhaven.com/license)（concrete 80、brick 108、metal 类） | CC0 / JPG+PBR 地图 | 转 KTX2；霓虹靠自发光材质 + 字体招牌，避免使用真实品牌 |
| 城市环境光/反射 | Poly Haven urban HDRI（500 个，如夜间/小巷类） | CC0 / HDR·EXR | MR 模式下谨慎使用全屏 HDRI；VR 路线可做 IBL |
| 载具/无人机/机器人 | [Kenney Car Kit](https://kenney.nl/assets/car-kit)；[Quaternius Animated Robot](https://quaternius.com/packs/animatedrobot.html) · [Animated Mech](https://quaternius.com/packs/animatedmech.html) | CC0 系 | 交通流动画 |
| HUD/UI/字体 | Lucide + Phosphor + Material Symbols；Orbitron/Rajdhani/Share Tech Mono（OFL） | ISC/MIT/Apache/OFL | NetSight 悬浮窗与 Neon Coaster HUD 共用令牌 |
| 音效 | Sonniss 筛选 city rain / traffic / synth / UI / alarm；[Kenney Interface Sounds](https://kenney.nl/assets/interface-sounds) | 同上 | NetSight 告警音、GazeDrop 配对成功音 |

#### 场景 C：花园 / 自然（花园回奏小游戏、MR 居家场景、HoloVoice 空间演示）

| 需求 | 首选资产（直链） | 许可/格式 | 备注 |
| :--- | :--- | :--- | :--- |
| 低模植物/树/花/岩石成套 | [Kenney Nature Kit](https://kenney.nl/assets/nature-kit)（330 GLB）· [Mini Forest](https://github.com/shorepine/kenney/tree/main/3d/mini-forest)（22 GLB） | CC0 / GLB | 桌面微缩花园首选，`SPATIAL_GAME_STUDIES.md` 已推荐 |
| 风格化自然 MegaKit | [Quaternius Stylized Nature MegaKit](https://quaternius.com/packs/stylizednaturemegakit.html) · [Stylized Tree Pack](https://quaternius.com/packs/stylizedtree.html) · [Ultimate Crops](https://quaternius.com/packs/ultimatecrops.html) | 逐包 CC0/QAL | 先看徽章 |
| 写实植物/岩石 | [Poly Haven Models](https://polyhaven.com/)（plants 57、nature 110、rocks 37，glTF 1k/2k） | CC0 / glTF+bin+JPG | MR 透视中与真实房间融合更自然 |
| 地面/草地/木材/泥土材质 | [ambientCG](https://ambientcg.com/api/v1/full_json?q=ground)（Ground/Wood 等，CC0 2K）；Poly Haven terrain/wood 纹理 | CC0 / PBR | — |
| 动物 | [Quaternius Ultimate Animated Animals](https://quaternius.com/packs/ultimateanimatedanimals.html) · [Farm Animal Pack](https://quaternius.com/packs/farmanimal.html) · [Cute Animated Fish](https://quaternius.com/packs/cutefish.html) | 逐包许可 | 花园/海岸路线点缀 |
| 自然声景 | Sonniss 筛选 forest/birds/wind/water；Freesound CC0 鸟鸣/流水（API 过滤 CC0）；Kenney 短音 | Sonniss/Freesound CC0 | 按声源做 Web Audio/PICO 空间声像 |

#### 场景 D：太空（太空邮差三关、HoloVoice 科幻演示、Persona 太空主题）

| 需求 | 首选资产（直链） | 许可/格式 | 备注 |
| :--- | :--- | :--- | :--- |
| 飞船/空间站/行星成套 | [Kenney Space Kit](https://kenney.nl/assets/space-kit)（150，CC0）· [Modular Space Kit](https://kenney.nl/assets/modular-space-kit)（40 GLB 走廊/房间）· [Space Station Kit](https://kenney.nl/assets/space-station-kit)（97） | CC0 / GLB | 现有 `SPATIAL_GAME_STUDIES.md` 已引 Space Kit |
| 低模太空大礼包 | [Quaternius Ultimate Space Kit](https://quaternius.com/packs/ultimatespacekit.html)（CC0，92 模型，glTF）· [Ultimate Spaceships](https://quaternius.com/packs/ultimatespaceships.html) · [Modular Sci-Fi Megakit](https://quaternius.com/packs/modularscifimegakit.html) | CC0 徽章/FBX·OBJ·Blend·glTF | — |
| 太空基地积木 | [KayKit Space Base Bits](https://kaylousberg.com/game-assets/space-base-bits) | CC0 / OBJ·FBX·glTF | 与 Kenney 模块混用注意风格统一 |
| 渲染/扩展测试模型 | [Khronos glTF-Sample-Assets](https://github.com/KhronosGroup/glTF-Sample-Assets)（DamagedHelmet、FlightHelmet、Box、Duck、各扩展测试） | 逐模型许可（[REUSE.toml](https://github.com/KhronosGroup/glTF-Sample-Assets/blob/main/REUSE.toml)；经典测试模型多 CC0） | 验证 PICO WebXR/Unity glTF 加载、PBR、动画、压缩 |
| 真实航天模型/照片 | [NASA 3D Resources](https://www.nasa.gov/3D-resources/) + [NASA 媒体使用指南](https://www.nasa.gov/nasa-brand-center/images-and-media/) | 多为公共领域/按单个资源条款 | 现有文档已引用；用于"真实空间站"关卡需逐条核对 |
| 太空音效 | Sonniss 筛选 space/sci-fi/engine/ambient；Freesound CC0 | 同上 | 引擎嗡鸣做循环 + 空间化 |

#### 场景 E：城堡/奇幻（Arcane Castle 路线、灯塔/侦探等微缩游戏）

- 建筑/道具：[Kenney Castle Kit](https://kenney.nl/assets/castle-kit)（75 CC0 GLB）、[Fantasy Town Kit](https://kenney.nl/assets/fantasy-town-kit)（167）、[Retro Fantasy Kit](https://github.com/shorepine/kenney/tree/main/3d/retro-fantasy)（105）、[Modular Dungeon Kit](https://kenney.nl/assets/modular-dungeon-kit)（39）、[Pirate Kit](https://kenney.nl/assets/pirate-kit)（72）；[Quaternius Medieval Village MegaKit](https://quaternius.com/packs/medievalvillagemegakit.html)、[Modular Medieval Building Pack](https://quaternius.com/packs/modularmedievalbuildings.html)、[Fantasy Props MegaKit](https://quaternius.com/packs/fantasypropsmegakit.html)、[Modular Weapons](https://quaternius.com/packs/medievalweapons.html)。
- 桌面微缩道具：[Kenney Furniture Kit](https://kenney.nl/assets/furniture-kit)、[Marble Kit](https://kenney.nl/assets/marble-kit)；[KayKit Medieval Hexagon](https://kaylousberg.com/game-assets/medieval-hexagon)、[Dungeon Remastered](https://kaylousberg.com/game-assets/dungeon-remastered)。
- 材质：ambientCG/Poly Haven 的 Brick/Stone/Wood（CC0）。
- 音频：Sonniss 筛选 medieval/castle/fire/torch/footstep/horse；OGA 找奇幻循环音乐（核对许可）。

### 九、glTF/GLB 工程管线与 PICO 性能要点

推荐流水线（可直接固化为 kit 的 `spacepro assets` 子命令，见"可落地的点子"）：

1. **取源**：CC0 包直接下载 ZIP；Poly Haven 走 API；Sketchfab/Poly Pizza 走网页/API（Poly Pizza 需 key）；Mixamo 走 FBX。
2. **转换**：FBX/OBJ/Blend → GLB：[FBX2glTF](https://github.com/facebookincubator/FBX2glTF)、[obj2gltf](https://github.com/CesiumGS/obj2gltf)（Apache-2.0）、Blender 无头 `--export-scene`；Poly Haven 的分离 glTF 用 [glTF-Transform](https://github.com/donmccurdy/glTF-Transform) `copy`/`pack` 成单 GLB。
3. **压缩**：几何用 Meshopt 或 Draco（[meshoptimizer](https://github.com/zeux/meshoptimizer) 的 `gltfpack`，MIT）；纹理转 KTX2/Basis（`gltf-transform etc1s/uastc`）；移动端纹理上限建议 1K–2K（复杂主角可 2K），与 `SM8850P_OFFLINE_BENCHMARKS.md` 的实测预算对齐。
4. **校验**：[glTF-Validator](https://github.com/KhronosGroup/glTF-Validator)（Apache-2.0）过一遍；在 PICO 上用 `spacepro xr scene-inspect` / `openxr-probe` 与 Neon Coaster 的实机 capture 验证 draw call、内存与帧率。
5. **入库与台账**：每个资产写 manifest 条目（来源、作者、许可证、下载日期、URL、SHA-256、是否修改、署名文本）；CC-BY 自动生成 `THIRD_PARTY_NOTICES.md` 与应用内 credits JSON；自定义许可（QAL/Unity/Mixamo/Sonniss）的原始文件放 `assets/vendor/` 并 gitignore，由 `assets fetch` 按 manifest 拉取。
6. **运行时**：WebXR/WebSpatial（three.js）用 `GLTFLoader` + `DRACOLoader`/`MeshoptDecoder` + `KTX2Loader`；Unity 路线用 glTFast 导入 GLB 或继续用 FBX；Spatial Compose 原生路线可经 OpenGL/Vulkan 加载 glTF 或转引擎格式。PICO 商店包 ≤4GB、图标/海报规格见 `pico-dev-account.md` 引用的官方审核标准，资产压缩同时服务于包体与 16KB ELF 对齐等既有检查。

---

## 来源表

| 标题 | URL | 日期/版本 | 要点 |
| :--- | :--- | :--- | :--- |
| Poly Haven License | https://polyhaven.com/license | 2026-12-04 访问 | 全部 HDRI/纹理/模型 CC0；商用、修改、再分发、无需署名 |
| Poly Haven Assets API（models） | https://api.polyhaven.com/assets?type=models | 2026-12-04 实时返回 | 522 模型；另有 1000 HDRI、874 纹理及分类计数 |
| Poly Haven Files API 示例 | https://api.polyhaven.com/files/ArmChair_01 | 2026-12-04 | 模型提供 glTF/blend/fbx/usd × 1k/2k/4k |
| Kenney Support（许可） | https://kenney.nl/support | 2026-12-04 访问 | 资产 CC0/public domain；可商用；署名非必需；勿单用 logo |
| Kenney Coaster Kit | https://kenney.nl/assets/coaster-kit | 2026-12-04 核对 | CC0；Coaster Kit 页面存在；镜像含 183 GLB 轨道段 |
| Kenney Space Kit | https://kenney.nl/assets/space-kit | 页面标注 2020-08-27 | 3D Space Kit，CC0，150 assets |
| Kenney Nature Kit | https://kenney.nl/assets/nature-kit | 2026-12-04 核对 | CC0，330 assets；镜像 329 GLB |
| Kenney Castle Kit | https://kenney.nl/assets/castle-kit | 2026-12-04 核对 | CC0，75 assets；镜像 76 GLB |
| Kenney City Kit (Commercial) | https://kenney.nl/assets/city-kit-commercial | 2026-12-04 核对 | CC0；镜像 41 GLB |
| Kenney 其余包直链（Roads/Industrial/Suburban/Fantasy Town/Modular Space/Space Station/Racing/Car/Toy Car/Train/Pirate/Marble/Furniture/Retro Urban/Modular Dungeon/Minigolf/Factory/Impact Sounds/Interface Sounds） | https://kenney.nl/assets/interface-sounds （索引入口 https://kenney.nl/assets ） | 2026-12-04 逐个 HTTP 核对标题与 CC0 标记 | 全部页面显示 CC0 License；格式以 GLB 为主（镜像核对） |
| shorepine/kenney（第三方 CC0 镜像） | https://github.com/shorepine/kenney | 2026-12-04 经 GitHub API 核对 | 按包组织的 Kenney CC0 资产；`3d/kits.tsv` 列 49 个包与模型数（2026-12-04 复核行数）；每包含 CC0 license 文本；现代包含 .glb |
| Kenney All-in-1（itch） | https://kenney.itch.io/kenney-game-assets | 2026-12-04 引用 | 全量包入口；单包在 kenney.nl 免费 |
| ゲームメーカーズ：Kenney Factory Kit 更新 | https://gamemakers.jp/article/2026_05_12_137064/ | 2026-05-12 | 媒体报道 Kenney 2026 年仍在更新（Factory Kit 140+ 模型） |
| ゲームメーカーズ：Kenney Animated Characters 更新 | https://gamemakers.jp/article/2026_12_01_152430/ | 2026-12-01 | 媒体报道 Animated Characters Protagonists 更新 |
| Quaternius 官网包索引 | https://quaternius.com/ | 2026-12-04 抓取 | 84 个包精确路径，覆盖赛博/太空/自然/城堡/载具/角色 |
| Quaternius Asset License (QAL) | https://quaternius.com/license.html | v1.0，2026-08-28 更新 | 免费商用、无需署名、可嵌入产品销售；禁止素材本身再分发 |
| Quaternius Cyberpunk Game Kit | https://quaternius.com/packs/cyberpunkgamekit.html | 2026-12-04 抓取 | 页面挂 CC0 徽章；FBX/OBJ/Blend/glTF；个人与商业免费 |
| Quaternius Ultimate Space Kit | https://quaternius.com/packs/ultimatespacekit.html | 2026-12-04 抓取 | CC0；92 Models；FBX/OBJ/glTF/Blend |
| ambientCG 官网 | https://ambientcg.com/ | 2026-12-04 抓取 | 全部资产 CC0、免署名、可商用；含材质/HDRI/3D 模型/地形 |
| ambientCG API（Wood096） | https://ambientcg.com/api/v1/full_json?id=Wood096 | 2026-12-04 实时返回 | 1K/2K/4K/8K JPG/PNG ZIP 下载链接与大小 |
| Sketchfab License Agreement | https://sketchfab.com/licenses | 2026-12-04 抓取 | Standard/Editorial 付费许可条款；Editorial 禁商用；许可来自上传者 |
| Sketchfab Help：Downloading 3D models | https://help.sketchfab.com/en/articles/16152217-downloading-3d-models | 2026-12-04 抓取 | 原始文件 + 转码 glTF + 多分辨率 GLB + USDZ；Downloadable 过滤；CC 署名规则 |
| Sketchfab Help：Store closed | https://help.sketchfab.com/en/articles/16152221-selling-licenses-store-closed | 页面日期 2026-10-07 | Sketchfab Store 已关闭，不能买卖；免费下载仍可用 |
| Sketchfab Help 合集 | https://help.sketchfab.com/en/collections/19704692-downloading-printing-licensing | 2026-12-04 抓取 | 下载/许可/署名 8 篇文章索引 |
| Poly Pizza 首页 | https://poly.pizza/ | 2026-12-04 抓取 | 10,700+ 免费低模；API/条款入口 |
| Poly Pizza Terms | https://poly.pizza/docs/tos | 2026-12-04 抓取 | 逐模型适用其 CC 许可；用户保留所有权；禁未授权抓取/AI 训练 |
| Poly Pizza API 文档 | https://poly.pizza/docs/api/v1.1 | 2026-12-04；API 实测 | 调用 `api.poly.pizza/v1/models` 返回需 API key |
| Poly Pizza 模型示例（Ferris wheel） | https://poly.pizza/m/1VmmK6Gus8f | 2026-12-04 抓取 | Poly by Google；CC BY 3.0；OBJ/GLTF |
| Poly Pizza 搜索 roller coaster | https://poly.pizza/search/roller%20coaster | 2026-12-04 抓取 | 页面内嵌 25 个模型 ID（已复核）；含一个 Halberstram Art Unity 付费包（Poly Pizza 卡片标 $25，Unity 官网同日实测 $27.50） |
| OpenGameArt FAQ | https://opengameart.org/content/faq | 2026-12-04 抓取 | 所有提交可商用但须守许可；CC0/CC-BY/OGA-BY/GPL；官方署名格式 |
| Freesound FAQ | https://freesound.org/help/faq/ | 2026-12-04 抓取 | CC0/CC BY/CC BY-NC/Sampling+ 区别；登录下载；API；多种音频格式 |
| Freesound API 文档 | https://freesound.org/docs/api/ | 2026-12-04 引用（FAQ 页有 Developers 入口） | 程序化检索/下载声音 |
| Sonniss GameAudioGDC 存档 | https://sonniss.com/gameaudiogdc | 2026-12-04 抓取 | 2015–2024 八届包与大小（合计约 207GB）；无 GDC 2025；许可摘要 |
| Sonniss GDC 2026 | https://gdc.sonniss.com/ | 2026 年页（©2026） | 7.47GB+、347+ 文件、5 分卷；免版税商用、免署名、终身；禁 AI 训练 |
| Sonniss GDC Bundle License v2.0 | https://sonniss.com/gdc-bundle-license/ | v2.0 生效 2026-08-27 | 完整授权/再分发限制/AI 禁令/英国法 |
| Sonniss GDC 2026 曲目表 | https://docs.google.com/spreadsheets/d/1MkoGwA6FfgNXhye9wLnY0gNLvjEp4H2iYXM1YxMI6Qs/edit?usp=sharing | 2026-12-04 CSV 导出核对 | 表头 FILENAME/LIBRARY NAME/SUPPLIER/URL；文件为 .wav |
| BBC Sound Effects 许可页 | https://sound-effects.bbcrewind.co.uk/licensing | 2026-12-04 访问（JS 应用） | 30,000+ 音效；个人/教育项目免费；其他用途需授权 |
| Google Fonts 仓库说明 | https://github.com/google/fonts/blob/main/README.md | 2026-12-04 抓取 | 多数字体 SIL OFL 1.1；每家族附许可；可自托管 |
| Noto Sans SC OFL | https://github.com/google/fonts/blob/main/ofl/notosanssc/OFL.txt | 2026-12-04 核对原文 | SIL OFL 1.1；中文首选字体 |
| Orbitron OFL | https://github.com/google/fonts/blob/main/ofl/orbitron/OFL.txt | 2026-12-04 核对原文 | SIL OFL 1.1；赛博展示字体 |
| Material Design Icons LICENSE | https://github.com/google/material-design-icons/blob/master/LICENSE | 2026-12-04 核对原文 | Apache License 2.0（含 Material Symbols/Icons 仓库） |
| Google Fonts Icons（Material Symbols） | https://fonts.google.com/icons | 2026-12-04 访问 | 可变图标/多风格下载入口 |
| Lucide LICENSE | https://github.com/lucide-icons/lucide/blob/main/LICENSE | 版权行 2026 | ISC License |
| Phosphor LICENSE | https://github.com/phosphor-icons/web/blob/master/LICENSE | 2026-12-04 核对（master） | MIT License |
| Tabler Icons LICENSE | https://github.com/tabler/tabler-icons/blob/main/LICENSE | 版权 2020–2026 | MIT License |
| game-icons.net About | https://game-icons.net/about.html | 2026-12-04 抓取 | CC BY 3.0；规定署名句式 |
| Iconify | https://iconify.design/ | 2026-12-04 抓取 | 300,000+ 开源矢量图标；框架 MIT/Apache；图标集许可独立 |
| Apple SF Symbols | https://developer.apple.com/sf-symbols/ | 页面列 iOS 27 等 | 7,000+ 符号；仅 Apple 平台版本；许可随 DMG |
| KayKit 游戏资产索引 | https://kaylousberg.com/game-assets | 2026-12-04 抓取 | 18 个包（Space Base/City Builder/Forest/Dungeon/角色动画等） |
| KayKit Space Base Bits | https://kaylousberg.com/game-assets/space-base-bits | 2026-12-04 抓取 | CC0；免费商用免署名；OBJ/FBX/GLTF；itch 下载 |
| Khronos glTF-Sample-Assets | https://github.com/KhronosGroup/glTF-Sample-Assets | ©2026 Khronos | glTF 2.0/GLB 样例；每模型许可见目录 README/REUSE |
| glTF-Sample-Assets REUSE.toml | https://github.com/KhronosGroup/glTF-Sample-Assets/blob/main/REUSE.toml | 2026-12-04 抓取 | 仓库默认 CC-BY-4.0 标注；大量模型路径单独 CC0-1.0 |
| Mixamo 官网 | https://www.mixamo.com/ | 2026-12-04 可访问（应用壳） | Adobe 免费动画/角色服务；现网导出 FBX/Collada |
| Mixamo 前端 bundle（导出格式） | https://www.mixamo.com/js/mixamo.min.1295a6f5.js | 2026-12-04 下载核对 | FBX Binary/ASCII/Unity/7.4/6.1、Collada；无 glTF |
| Mixamo FAQ（Wayback 官方存档） | https://web.archive.org/web/20191211194851/https://helpx.adobe.com/creative-cloud/faq/mixamo-faq.html | 快照 2019-12-11 | 免费 Adobe ID；royalty-free 商用含游戏；中国国家码不可用；仅双足人形 |
| Unity Asset Store Terms and EULA | https://unity.com/legal/as-terms | 页脚 ©2026 | 可嵌入 Licensed Product 商用/IAP；禁单独再分发/拼单/AI 训练 |
| Unity Asset Store | https://assetstore.unity.com/ | 2026-12-04 引用 | 免费资源入口；多为 .unitypackage |
| glTF-Transform | https://github.com/donmccurdy/glTF-Transform | 2026-12-04 API 核对 | MIT；glTF 转换/压缩/打包 SDK |
| meshoptimizer（gltfpack） | https://github.com/zeux/meshoptimizer | 2026-12-04 API 核对 | MIT；网格优化与 gltfpack |
| FBX2glTF | https://github.com/facebookincubator/FBX2glTF | 2026-12-04 GitHub 搜索核对 | FBX→glTF/GLB 命令行 |
| obj2gltf | https://github.com/CesiumGS/obj2gltf | 2026-12-04 API 核对 | Apache-2.0；OBJ→glTF |
| glTF-Validator | https://github.com/KhronosGroup/glTF-Validator | 2026-12-04 API 核对 | Apache-2.0；glTF 校验 |
| NASA 3D Resources | https://www.nasa.gov/3D-resources/ | 现有文档已引 | 航天 3D 资源；按单个资源条款 |
| PICO Space Program 官网 | https://spaceprogram-cn.picoxr.com/ | 同目录账号报告核对 | 中国区大赛 2026-12-19 截止、奖池与设备 |

---

## 可落地的点子（按价值排序）

### 1. 给 pico-space-pro-kit 增加 `spacepro assets` 资产台账与 GLB 管线（价值最高， effort M）

**做法**：在现有 Cobra + MCP 同一 handler 架构下新增 `assets` 命令族（与 `xr`、`system`、`netdeck` 等并列，自动获得 MCP 工具 `spacepro_assets_*`）：

- `spacepro assets init`：在项目根生成 `assets/manifest.yaml`（字段：`id, name, source_url, author, license(SPDX), license_url, downloaded_at, sha256, scenario, formats, modified, attribution_text, vendor(bool)`）与 `THIRD_PARTY_NOTICES.md` 模板。
- `spacepro assets fetch <manifest>`：按清单下载——CC0 包直链（Kenney/ambientCG/Sonniss 分卷）、Poly Haven 走免 key API（`api.polyhaven.com`）、Poly Pizza 走带 `POLY_PIZZA_API_KEY` 的 API、Sketchfab 引导人工下载后登记；对 QAL/Unity/Mixamo/Sonniss 类条目写入 `assets/vendor/` 并加入 `.gitignore`，只保留 manifest 与校验和。
- `spacepro assets glb [--compress meshopt|draco] [--texture ktx2|jpg] [--max-size 2k]`：调用 `gltf-transform`/`gltfpack`/`FBX2glTF`/Blender（可选）把所有源资产统一产出 `assets/glb/<id>.glb`，跑 `glTF-Validator`，输出面数/贴图/包体报告。
- `spacepro assets credits --out ...`：从 manifest 生成应用内"素材致谢"JSON/Compose 数据与 `THIRD_PARTY_NOTICES.md`（CC-BY/OGA-BY/game-icons 必须项）。
- `spacepro assets audit`：扫描仓库实际文件与 manifest 哈希，发现未登记资产、NC/Editorial 许可、vendor 原始文件被 git 跟踪、CC-BY 缺署名等问题，退出码可接 CI；并在 `tools/spatial-lint/` 增加 `LIC-*` 规则（例如公开仓库中出现 Sonniss/Unity/Mixamo 原始资产路径即报错）。

**所需能力**：Go（CLI 与现有代码一致）、Node.js（glTF-Transform 已是 kit 工具链依赖风格）、可选 Blender headless；许可证知识（本报告第一节可直接作为规则数据）。**目标项目**：`pico-space-pro-kit-claude`（CLI + spatial-lint + 文档）。

### 2. Neon Coaster "CC0 资产焕新 + Coaster Builder"（价值高， effort M）

**做法**：
- 用 [Kenney Coaster Kit](https://kenney.nl/assets/coaster-kit) 的 183 个 GLB 段做一条新路线或替换车站/站台/车辆周边：flume 系列适合"海岸邮路"水滑道主题，hanging 系列适合 Rainline City 高架悬挂轨；车辆用 Racing/Car/Train GLB。
- Rainline City 路线引入 [Quaternius Cyberpunk Game Kit](https://quaternius.com/packs/cyberpunkgamekit.html)（CC0）+ Kenney City Commercial/Roads GLB + ambientCG 2K 材质 + Orbitron 字体，把当前程序化色块城市升级为有招牌/街道模块的赛博城；Arcane Castle 路线换 Kenney Castle/Fantasy Town + Quaternius Medieval。
- 全部选用 CC0 包，可直接提交公开 MIT 仓库与 Space Program（12-19 截止），零署名负担；若个别点位用 Poly Pizza 的 CC BY 模型（如摩天轮），走 credits 流程。
- 进阶：基于 Coaster Kit 的模块化段做一个"轨道拼接"沙盒模式（眼手拖拽吸附 + 试跑），把现有 `SPATIAL_GAME_STUDIES.md` 的"弹珠补桥"吸附接口经验复用到过山车；注意若开放 UGC 需满足中国区 UGC 内容检测要求（见 `pico-dev-account.md`），首版可只做"官方预设路线 + 有限积木"。

**所需能力**：three.js/WebXR GLB 加载与实例化、轨道样条与模块对齐（现有 game/ 已有轨道系统）、性能预算（合批/LOD/KTX2）、PICO 实机 capture 验证。**目标项目**：`neon-coaster-xr`。

### 3. 四个"场景模板"示例进 kit examples（价值高， effort S–M）

**做法**：在 `examples/` 下新增 `asset-scenes/coaster-city`、`cyberpunk-street`、`garden-table`、`space-station`（外加 `castle-diorama`），每个场景用本报告清单的 CC0 GLB 搭一个 30–60 秒可漫游/可交互的最小空间，同时提供 WebSpatial React 与 Spatial Compose Kotlin 两版（与现有 examples 双栈一致），并附 `assets/manifest.yaml` 与 credits。作为：(a) 新开发者的"素材 + 管线"活文档；(b) Space Program 参赛的脚手架；(c) `spacepro xr scene-inspect` 的测试场景。

**所需能力**：现有 examples 模板、GLB 管线、spatial tokens。**目标项目**：`pico-space-pro-kit-claude` examples。

### 4. 统一音频精选库与空间音频接入（价值中高， effort S）

**做法**：从 Sonniss GDC 2026 曲目表按关键词筛 100–200 条（过山车风/呼啸/人群、赛博城市雨/交通/UI/告警、花园鸟鸣/流水/风、太空引擎/嗡鸣、城堡火把/脚步），下载 WAV 后用 ffmpeg 转 Opus/AAC 并按项目分目录；CC0 UI 音用 Kenney Interface/Impact。建立 `audio-manifest`（同资产台账）。Neon Coaster 做按声源的空间声像（风噪随速度、城市底噪分区、城堡火把）；GazeDrop 加配对成功/传输完成/拒绝音；NetSight 加告警音；HoloVoice 加字幕状态提示音。**合规红线**：Sonniss 许可禁止 AI 训练——HoloVoice 的 ASR 模型训练/微调不得使用这些音效，并在项目文档中声明音频来源与用途。

**所需能力**：ffmpeg、Web Audio PannerNode / PICO Spatial Audio SDK（`SPATIAL_GAME_STUDIES.md` 已引官方样例）、音频台账。**目标项目**：`neon-coaster-xr`、`gazedrop-xr`、`netsight-mr`、`holovoice-xr`。

### 5. 跨项目设计令牌与图标/字体统一（价值中， effort S）

**做法**：把 Lucide（ISC）作为主线性图标集（React 组件 + SVG），Material Symbols 作为 Android/Spatial Compose 对应集（Apache-2.0），Phosphor 用于需要多字重的营销/海报；game-icons.net（CC BY）仅用于游戏内道具/成就并在 credits 署名。字体统一为 Noto Sans SC（中文，子集化）+ Orbitron/Rajdhani（赛博英文）+ 一个欢乐展示字体（Neon Coaster）。把图标/字体许可检查加入 `spatial-lint` 与各项目 CI；生成 PICO R1001 1024 分层图标时从 SVG 矢量导出。

**所需能力**：设计令牌、fonttools 子集化、SVG→PNG/VectorDrawable 导出、CI。**目标项目**：全部客户端（GazeDrop/HoloVoice/NetSight/Persona/Buffin/OpenLark 客户端）与 kit `tools/spatial-lint`。

### 6. "License Clean" 参赛/上架材料包与开源合规 Action（价值中， effort S）

**做法**：用点子 1 的 audit/credits 产出每个项目的 `THIRD_PARTY_NOTICES.md`、应用内"关于 → 素材致谢"页（PICO 商店审核与 Space Program 材料均可附）、一份 `LICENSE-CLEAN.md`（列出全部素材许可与来源 URL、无 NC/Editorial、无未授权 Mixamo/BBC）。再做一个可复用 GitHub Action：PR 中检测新增二进制资产是否在 manifest、许可证是否在白名单。这直接降低 12-19 截止前的返工风险，也可作为社区信任点。

**所需能力**：CI/Action、台账规范、商店材料流程（见 `pico-dev-account.md`）。**目标项目**：全部参赛仓库 + kit。

### 7. 把"CC0 空间场景/环境"做成可上架的付费内容形态（变现探索， effort L）

**做法**：PICO 商店已有以普通付费 App 形态售卖虚拟环境的先例（如同目录报告提到的 $4.99 "Penthouse at Stellacropolis City" 并标注支持 Space Pro）。用 CC0 资产 + 自研空间交互（眼手、空间音频、可切换光照）组装"赛博雨夜街区""云端花园""轨道空间站""中世纪城堡夜"等环境 App/场景包，走中国区个人组织 + 海外区双账号上架（账号流程见 `pico-dev-account.md`）；CC0 资产允许再分发与售卖成品，但**不得把资产包本身当素材卖**。也可参加 Space Program 与后续 Vibe Lab 通道快速验证。

**所需能力**：场景美术整合、性能优化、PICO 打包提审、双区账号与收款；建议先以 Neon Coaster 路线复用资产验证质量。**目标项目**：新场景产品 / Neon Coaster 衍生。

### 8. PICO GLB 兼容性测试场（社区/影响力， effort M）

**做法**：用 Khronos glTF-Sample-Assets（注意挑选 CC0 模型）+ 本清单各源代表模型（Kenney GLB、Quaternius glTF、Poly Haven glTF、Sketchfab 转码 GLB、压缩变体）建一个 WebXR 测试页/APK，逐项记录 PICO OS 6 WebSpatial 与 Unity glTFast 对扩展、压缩、KTX2、动画、皮肤的支持情况，输出公开兼容表与 `spacepro xr` 探针报告。这与 kit 的 `openxr-probe`/`scene-inspect` 互补，也符合"成为最强 PICO 开发者"的社区定位。

**所需能力**：WebXR/three.js 或 Unity、实机测试、文档。**目标项目**：`pico-space-pro-kit-claude`。

---

## 对现有项目的启示

- **pico-space-pro-kit CLI / spatial-lint**：当前命令矩阵覆盖设备、无线、XR 探针、系统预检、各伴侣服务管理，但**没有资产域**。建议新增 `spacepro assets {init,fetch,glb,credits,audit}` 与 MCP 工具（点子 1）；`tools/spatial-lint/` 增加许可证白名单/台账规则与"GLB 纹理尺寸/压缩"建议规则；`docs/` 可把本报告登记为资产专题索引，并在 `README.md` 文档索引中链接。CLI 的 `spacepro system preflight` 已检查 PICO Store/Vibe Lab 门禁（16KB ELF + R1001 + 海报），可再挂一个 `assets audit` 作为提审前第 4 道门禁。
- **Neon Coaster XR**：本报告最大受益项目。三条路线可直接映射到三套 CC0 包组合（过山车 Kenney Coaster/Racing + Poly Pizza 游乐园道具；雨线城 Quaternius Cyberpunk + Kenney City Commercial/Roads + ambientCG；魔导城堡 Kenney Castle/Fantasy Town + Quaternius Medieval）。由于仓库是公开 MIT，**只 vendoring CC0 资产**；若引入 QAL 包（Quaternius 新许可页覆盖的部分）或 CC-BY 模型，走 manifest + credits。12-19 赛事截止前建议优先"全 CC0 替换 + credits 页"，并把 Kenney Coaster Kit 的模块化轨道作为赛后 Coaster Builder 的技术储备。
- **NetSight MR**：产品形态是赛博 Kiroshi/ctOS 悬浮监控台，UI 层应统一 Lucide/Phosphor 线性图标 + Orbitron/Rajdhani（OFL），替换零散图标；MR 空间中可放少量 Quaternius Cyberpunk 道具 GLB 作为"桌面赛博摆件"（QAL/CC0 按徽章处理）；告警/刷新音用 Sonniss 科技音效或 Kenney Interface（注意 Sonniss 不进公开仓库）。NetSight 的 `netdeck-bridge` 与 kit `spacepro netdeck` 已集成，资产台账可作为 bridge 之外的新 CLI 域。
- **HoloVoice XR**：字幕 UI 的中文排版用子集化 Noto Sans SC（OFL），说话人定位/波形图标用 Lucide；状态提示音用 Kenney CC0；若做虚拟发言人头像是 Persona 方向，优先 Quaternius/KayKit CC0 角色与动画，Mixamo 因中国区账号限制不作为首选。**特别合规点**：Sonniss 许可与 Unity EULA 均禁止 AI/ML 训练——HoloVoice 虽使用 sherpa-onnx 通用模型、不训练音效，但应在文档/提交说明中明确"未使用任何受限音效训练或微调模型"。
- **GazeDrop XR**：传输/配对/收件箱界面统一 Lucide/Material 图标与 Noto 字体；配对码符号（现有 X25519 四符号 Cyber-Sigil）可从 Phosphor/Lucide 取矢量灵感但应保持自研符号；传输完成/拒绝音用 Kenney Interface/Impact CC0；文件类型图标可用 game-icons.net（CC BY，需在致谢页署名）或自制 SVG。GazeDrop 演示中已使用 NPS 公开照片，图片素材同样要保留来源与许可记录。
- **Persona / Buffin / OpenLark 客户端**：这些客户端的共性是跨端 UI 与头像/形象需求。建议统一图标/字体令牌（点子 5）；虚拟形象优先 CC0 带动画角色包（Quaternius Universal Animation、KayKit Characters/Animations、Kenney Blocky Characters/Animated Characters）；Ready Player Me 类 GLB 头像服务在条款核实前不接入公开参赛包。所有客户端若打包 Sonniss/Unity/Mixamo 资产，遵循"成品内可用、原始文件不进公开仓库"。
- **空间小游戏（`SPATIAL_GAME_STUDIES.md` 系列）**：三关太空邮差直接用 Space Kit/Modular Space/Space Station（CC0 GLB）；花园回奏用 Nature Kit + Quaternius 植物 + Poly Haven 写实植物 + Freesound CC0 鸟鸣；潮汐灯塔用 Pirate Kit（镜像 72 GLB）与 Kenney [Watercraft Kit](https://kenney.nl/assets/watercraft-kit)（官方页 CC0、45 assets、2016-06-07 发布；镜像 `3d/watercraft` 46 GLB，2026-12-04 已核对直链与计数）；弹珠补桥用 Marble Kit；微缩侦探用 Furniture Kit + Retro Urban。现有文档已建立"每个点子附具体 Kenney 包与许可说明"的好范式，本报告提供了完整的替代/补充清单与署名工程化方案。

---

## 待验证

1. **Mixamo 2026 年现行许可全文与中国区可用性**：现行 FAQ `https://helpx.adobe.com/creative-cloud/faq/mixamo-faq.html` 与 Adobe 法律页在本次自动化调研中对 WebFetch/curl 均返回 403/404；中国国家码限制的原文来自 2019 年官方 FAQ 存档。建议用 ego-browser/真实浏览器登录 Adobe 账号实测注册与下载，并以当前页面条款为准；海外区开发者账号体系下可评估海外 Adobe ID。
2. **Quaternius CC0 与 QAL 的覆盖边界**：QAL v1.0（2026-08-28）称适用于 "released by Quaternius under this License" 的资产，而经典包页仍挂 CC0 徽章。需逐包确认下载 ZIP 内的 LICENSE 文件；本报告对 Cyberpunk Game Kit 与 Ultimate Space Kit 的 CC0 状态有页面徽章实证，其余包（尤其 2026 年新包）应在下载时核对。
3. **Ready Player Me 条款**：调研环境无法连接 `readyplayer.me` / `docs.readyplayer.me`（DNS/连接失败），其 GLB 头像的商用授权、用户头像权利与再分发限制未取得官方来源；Persona 方向接入前需人工核实。
4. **Sketchfab Store 关闭后的既有购买/许可处理**：专文 "Sketchfab Store licenses (Store closed)"（`https://help.sketchfab.com/en/articles/16152225-sketchfab-store-licenses-store-closed`，页面日期 2026-10-07）已于 2026-12-04 读全文：正文仅两段，重申 Store 已关闭、不能买卖、可用 Downloadable 过滤找免费模型，**未说明历史购买许可的延续、下载或退款**；若历史上购买过模型，需以 [Sketchfab License Agreement](https://sketchfab.com/licenses) 或官方支持答复为准。
5. **Sonniss GDC 2026 包内文件数量/编码**：官方页称 347+ Files、7.47GB+、5 个分卷；2026-12-04 复核官方曲目表 CSV，表头为 `FILENAME,LIBRARY NAME,SUPPLIER,URL`，恰含 347 条 `.wav` 记录（供应商含 344 Audio 等），与 "347+ Files" 口径一致；分卷内实际文件清单仍建议下载后以解压结果为准；License v2.0 适用于 2026-08-27 后下载，若使用旧届包以下载日版本为准。
6. **Poly Pizza API key 申请与配额**：已确认无 key 返回错误；申请流程、速率限制与商用条款需在 `spacepro assets fetch` 集成时读 [API 文档](https://poly.pizza/docs/api/v1.1) 与控制台。
7. **BBC Sound Effects RemArc 商用授权流程与费用**：仅取得官网首屏"personal/educational projects, or licence them for use"文案；商业上架前需联系 BBC 或其授权渠道。
8. **Unity Asset Store 免费资源的逐包附加条款与引擎迁移损失**：EULA 为平台通用条款，个别发布者可能附加限制；Unity 专用 shader/材质导出到 glTF/WebXR 后的视觉与性能需实机对比。
9. **PICO OS 6 / WebSpatial / Spatial Compose 对各压缩格式的实际支持与性能**：Draco/Meshopt/KTX2 在 PICO Space Pro（SM8850P）上的解码开销、GLB 加载内存、draw call 与帧率需用 `spacepro xr` 探针与 30 分钟 soak-test 实测；本报告的 1K/2K 建议为通用移动端经验值。
10. **CC-BY 署名在 PICO 中国区审核与 Space Program 评审中的具体形式**：应用内 credits 页 + 仓库 NOTICE 是否满足要求，建议提审工单或赛事群确认；中国区游戏的实名认证/防沉迷/UGC 检测等红线见同目录 `pico-dev-account.md`，与素材许可相互独立但都要在 12-19 截止前闭环。
11. **背景音乐来源**：Incompetech（Kevin MacLeod）、Free Music Archive 等的现行许可与署名要求本次未逐一抓取官方页；需要循环音乐时应单独核对并登记。

---

*本报告为公开仓库研究文档，所有事实均附来源 URL；标注【待验证】的条目请勿在合规材料中当作已确认结论引用。素材许可证可能随时间更新，正式参赛/上架前请以各来源下载当日的许可文本为准并留存快照。*
