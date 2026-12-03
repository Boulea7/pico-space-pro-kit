# GitHub 开源 XR 仓库移植 PICO Space Pro 深度调研：visionOS 参考、WebXR 精品、OpenXR/Android XR 与 WebSpatial 候选榜

> 调研日期：2026-12-04。仓库星标、许可证、最近推送时间均为当日通过 GitHub API 实时查询的快照；文章日期以原文标注为准。
> 设备基线（本仓库现场文档已核验）：PICO Space Pro（型号 B3110，Qualcomm SM8850P，PICO OS 6 / Android 16，计算单元+眼镜分体，眼手交互，官方拓展坞带 DP/HDMI/全功能 USB-C）。设备能力细节另见 [`docs/SPATIAL_DEV_ROUTES.md`](https://github.com/Boulea7/pico-space-pro-kit/blob/main/docs/SPATIAL_DEV_ROUTES.md) 与 [`docs/PITFALLS_AND_HARDWARE_BUGS.md`](https://github.com/Boulea7/pico-space-pro-kit/blob/main/docs/PITFALLS_AND_HARDWARE_BUGS.md)，本报告只补充"GitHub 上有哪些现成开源项目值得移植/借鉴"这一主题，不重复工具链基线。
> 证据分级：**【官方】** 厂商/标准组织页面或仓库；**【媒体】** 媒体报道与测评；**【社区】** 开源仓库 README/许可证/API 元数据与社区清单。

---

## 结论速览

1. **最省力、最快出成果的路线是 WebXR/WebSpatial，而不是原生移植。** PICO OS 6 的 Web App Runtime 与 PICO Browser 共享 Chromium M138，标准 WebXR 内容可直接在头显浏览器运行，也可用 `@webspatial/react-sdk@2.0.0` 打包成空间应用（本仓库 `docs/SPATIAL_DEV_ROUTES.md` 已核验基线）。three.js、A-Frame、Babylon.js、`@react-three/xr` 生态的大量 MIT/Apache 项目改改即可跑，是冲 **PICO Space Program 全球赛 "Best XR App Port" 专项奖（单项 $1,500，提交截止 2027-02-01）** 和 Vibe Lab 快速上架的最短路径（赛事细节见 [`docs/CONTESTS_AND_AWARDS.md`](https://github.com/Boulea7/pico-space-pro-kit/blob/main/docs/CONTESTS_AND_AWARDS.md) 与 [Devpost 赛事页](https://pico-space-program.devpost.com/)）。

2. **2026 年 9–12 月出现了两个与本项目矩阵高度同频的 Google 新库，必须优先评估**：[`google/xrblocks`](https://github.com/google/xrblocks)（Apache-2.0，533★，2026-12-03 仍在推送）是基于 three.js 的"AI+XR 快速原型库"，内置手势识别（TensorFlow Lite 模型）、空间 UI、统一输入管线，以及面向 Agent 的场景语义树与 Set-of-Mark 截图 `xb.context`——与 GazeDrop 的"Agent Context Capsules"和本仓库 MCP 叙事几乎是同一思路；[`google/three-live`](https://github.com/google/three-live)（Apache-2.0，552★，2026-10-02 新建）能把 Three.js 编译到 Android Filament+Jetpack XR、visionOS RealityKit 和 WebXR，并自带 `three-live-cli` 与 **MCP server / agent gym**，可直接接入 `spacepro` 的工具链做场景离线校验。

3. **已经有人为 PICO "Swan"（Project Swan，即 Space Pro 开发代号）做出了完整的 MIT 开源 Godot 样板**：[`AgileLens/swan-lake-xr`](https://github.com/AgileLens/swan-lake-xr)（MIT，2026-11-05 推送）用 Godot 4.7 + `godot_openxr_vendors` 5.1 构建，README 明确给出 `./build.sh pico` 产出 `SwanLake_pico.apk`，包含真实手部网格、捏合手势、性能总督（自动降级保帧）、5000 只 MultiMesh 天鹅、四种水面反射档位、全程序化资产。它既是可直接运行的成品，也是 Godot→PICO 路线的最佳工程模板。

4. **visionOS 的 Swift/RealityKit 开源 App 不能"移植"到 PICO（Android/OpenXR 体系），但它们是最好的交互与审美教材。** 高价值参考包括 [`IvanCampos/visionOS-examples`](https://github.com/IvanCampos/visionOS-examples)（MIT，410★）、[`satoshi0212/visionOS_30Days`](https://github.com/satoshi0212/visionOS_30Days)（MIT，2230★）、[`shu223/visionOS-Sampler`](https://github.com/shu223/visionOS-Sampler)（MIT，128★）、[`maxxfrazer/RealityUI`](https://github.com/maxxfrazer/RealityUI)（MIT，702★）。代码需用 WebSpatial/Compose/Godot 重写，但手势反馈、坐标空间转换、Cloud Crystal 式克制 UI 的模式可以直接转化为 `spatial-lint` 规则与评审清单。

5. **许可证是商业化上架的第一道闸门，必须先筛后移植。** 主流引擎与精品 demo 多为 MIT/Apache-2.0（three.js、A-Frame、Babylon.js、PlayCanvas、`pmndrs/xr`、`webxr-samples`、North Star、a-painter、Moonrider、Swan Lake、Open Brush/Open Blocks 均为宽松许可）；但 [`Hubs-Foundation/hubs`](https://github.com/Hubs-Foundation/hubs) 是 **MPL-2.0**（文件级 copyleft），[`ButzYung/SystemAnimatorOnline`](https://github.com/ButzYung/SystemAnimatorOnline) 源码为 **CC BY-NC-SA 4.0（禁商用）**，[`CadenzaVR/cadenza`](https://github.com/CadenzaVR/cadenza) 是 AGPL-3.0，[`Sigil-Wen/VisionCraft`](https://github.com/Sigil-Wen/VisionCraft)、[`FlipByBlink/HandsRuler`](https://github.com/FlipByBlink/HandsRuler)、[`sonictruth/vr-dos`](https://github.com/sonictruth/vr-dos) 与 [`android/xr-unity-samples`](https://github.com/android/xr-unity-samples) **根目录没有 LICENSE 文件（默认保留所有权利）**，只能学习不能拷代码。

6. **"惊艳度最高"的移植题材是 3D Gaussian Splatting（3DGS）MR 走入式场景与空间绘画/音乐节奏**。Web 端有 [`sparkjsdev/spark`](https://github.com/sparkjsdev/spark)（MIT，4019★，活跃）、[`mkkellogg/GaussianSplats3D`](https://github.com/mkkellogg/GaussianSplats3D)（MIT，2992★）、[`playcanvas/supersplat`](https://github.com/playcanvas/supersplat)（MIT，10771★ 编辑器）；绘画有 Apache-2.0 的 [`icosa-foundation/open-brush`](https://github.com/icosa-foundation/open-brush)（Tilt Brush 社区续作，1148★，2026-12-03 仍活跃）且 PICO 商店已有其移植版"写意画笔"（[`bigeyex/openqybrush`](https://github.com/bigeyex/openqybrush)，Apache-2.0）验证品类需求；音乐节奏有 MIT 的 [`supermedium/moonrider`](https://github.com/supermedium/moonrider)（667★），与本仓库 Neon Coaster 同构，是最直接的对标资产。

7. **原生引擎路线有官方与 Meta 双份高质量样本可拆。** PICO 官方 [`Pico-Developer`](https://github.com/Pico-Developer) 组织有全套 OS 6 Spatial SDK 样例（WelcomeSpace/SpatialUI/SpatialAudio/SpatialMesh/SpatialVideo/Physics/Animation/SpatialML，2026-12-02 全部推送）与专门的 [`Unity-Spatial-Samples-ForProjectSwan`](https://github.com/Pico-Developer/Unity-Spatial-Samples-ForProjectSwan)；Meta 官方 [`oculus-samples/Unity-NorthStar`](https://github.com/oculus-samples/Unity-NorthStar)（MIT，474★，2026-12-03 推送，Unity 6 旗舰图形 showcase，含参数化海洋、绳索物理、四档舒适度、昼夜系统）和 [`Unity-SpatialLingo`](https://github.com/oculus-samples/Unity-SpatialLingo)（MIT，80★，AI 空间语言学习 MR App）是产品与系统级参考，但依赖 Meta Interaction/Movement/Audio SDK，移植到 PICO 需替换后端或走 OpenXR。

8. **设备发布节奏决定了时间窗口**：媒体报道 PICO Space Pro 于 2026-12-02 在北京发布并在中国开售，256GB 版 ¥15,999（首发促销低至 ¥13,499/13,500），海外预计 2027 年、价格 likely 超 $2,000（【媒体】[Road to VR, 2026-12-02](https://roadtovr.com/pico-space-pro-launch-date-specs-price/)、[The Ghost Howls, 2026-12-02](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)、[AIBase, 2026-12-03](https://news.aibase.com/news/32681)）。中国区大赛提交截止 **2026-12-19**、Swan 真机测期 **12-04 至 12-18**（即调研当天开始），全球 Devpost 赛截止 **2027-02-01**。现在做"成熟 MIT 项目的高质量移植+眼手适配+中文本地化"正好赶上两个窗口。

9. **PICO 生态的 WebXR 能力边界要带着清单去验证，不能照搬桌面 Chrome 假设**：本仓库现场基线记录 Chromium M138、170 个 OpenXR 扩展；WebXR 已可用，但官方已实现模块清单中未列 `depth-sensing`，眼手自然输入（`transient-pointer`）与全身追踪规划靠后续 OTA，WebXR 会话内暂不支持 WebGPU（[`docs/SPATIAL_DEV_ROUTES.md`](https://github.com/Boulea7/pico-space-pro-kit/blob/main/docs/SPATIAL_DEV_ROUTES.md)）。这直接影响 3DGS 渲染器选型（优先 WebGL2 路径）与 xrblocks 深度/手势特性的可用性。

10. **社区已有一批"Quest+PICO 单 APK"的 OpenXR 移植者**（如 [`SgtBilko76/VPinball-VR`](https://github.com/SgtBilko76/VPinball-VR)、[`NorthBoundWisdom/immivio`](https://github.com/NorthBoundWisdom/immivio) 的 GDScript 播放器、[`ptrpaws/DreamGrid`](https://github.com/ptrpaws/DreamGrid) 启动器、[`barnabwhy/PicoZen`](https://github.com/barnabwhy/PicoZen)），证明"一套 OpenXR 代码出 Quest/PICO 双包"是可行的社区常态；但这些仓库许可证混杂（GPL-3.0/自定义/无许可），适合做生态信号与技术参考，不适合直接并入商业上架作品。

---

## 详细发现

### 1. 移植路径总览：四条路线与可移植性排序

按"代码能否在 Space Pro 上以最小改动运行"排序：

| 路线 | 运行时基础 | 代表仓库 | 直接可跑性 | 主要风险 |
| --- | --- | --- | --- | --- |
| A. 标准 WebXR（浏览器） | PICO Browser / Web App Runtime，Chromium M138 | three.js examples、`webxr-samples`、A-Frame 全家桶、Babylon、xrblocks、spark | ★★★★★ | 老 demo 的旧版 API；depth/WebGPU/手势模块缺口；性能 |
| B. WebSpatial + React/DOM | `@webspatial/react-sdk@2.0.0` + PICO Web App Runtime | [`webspatial/webspatial-sdk`](https://github.com/webspatial/webspatial-sdk)、本仓库 `examples/webspatial-react` | ★★★★★（本仓库已有可编译示例） | 上游仓库已要求 Node 24/pnpm 11 且含 visionOS 平台包，PICO 侧以 2.0.0 锁定版+PICO 运行时为准 |
| C. Godot 4 + OpenXR Vendors | PICO OpenXR loader（`libopenxr_forwardloader.so`） | swan-lake-xr、godot-xr-tools、godot_openxr_vendors | ★★★★☆（Swan Lake 已出 PICO APK 实证） | Godot 4.7 较新；手追踪扩展与性能需真机调；16KB ELF 对齐 |
| D. Unity / Unreal / 原生 Kotlin | PICO Unity SDK 6.3.2 / Spatial SDK 6.3.4 / PICO Unreal Integration / NDK OpenXR | PICO 官方样例、North Star、android/xr-samples、OpenXR-SDK-Source | ★★★☆☆（引擎工程移植 1–6 周） | Meta/Android XR 专有 SDK 依赖需替换；Jetpack XR SceneCore 运行时不等于 PICO runtime；许可证条款 |
| E. visionOS Swift/RealityKit | visionOS 系统框架 | visionOS-examples、RealityUI、visionOS_30Days | ★☆☆☆☆（代码不可运行） | 只能重写为设计/交互参考；无跨平台编译路径 |

一个反向参照值得记录：[`shinyquagsire23/Klepton`](https://github.com/shinyquagsire23/Klepton)（MIT，279★，2026-11-13）做的是"把 Android ARM64 VR APK 不经 JIT 翻译到 Apple Vision Pro/macOS"（`klepton-ld` 把 Android `.so` 重链接为 Mach-O，GLES→ANGLE/Metal、Vulkan→MoltenVK，已能跑 Beat Saber、BONELAB、SUPERHOT VR、RE4 VR、OpenBrush 等）。它对 PICO 没有直接用途（方向相反），但它的兼容清单从侧面证明：**Android/OpenXR  VR 游戏 corpus 极其庞大，且 OpenBrush 这类项目本身就是标准 Android OpenXR 应用**——PICO 作为 Android 16 + OpenXR 设备，理论上处在这个 corpus 的"原生侧"，移植重点应放在输入映射、渲染后端与商店合规，而非二进制翻译。

### 2. WebXR 精品与框架（路线 A/B，优先级最高）

#### 2.1 基础设施与官方样例

- **[`mrdoob/three.js`](https://github.com/mrdoob/three.js)**（MIT，120,183★，2026-12-03 推送）：WebXR 事实标准 3D 库，`examples/webxr_*` 覆盖 VR 控制器、手部、AR hit-test、DOM overlay 等。PICO 浏览器 M138 可直接运行；本仓库 `examples/webxr-webspatial` 已用其做探针。移植时优先选 `webxr_vr_*` 与 `webxr_ar_*` 中不依赖 WebGPU 的示例。
- **[`immersive-web/webxr-samples`](https://github.com/immersive-web/webxr-samples)**（MIT，1,170★，2026-11-19）：W3C Immersive Web 工作组官方样例集，是验证 PICO WebXR 各模块（session、input sources、hand input、hit test、anchors、layers）的最佳"能力探针"。建议把它部署到本机静态服务，用 `pico-cli` 拉起逐页实测，产出一份 Space Pro WebXR 能力矩阵，直接补全本仓库 `docs/SPATIAL_DEV_ROUTES.md` 的"待实测"项。
- **[`immersive-web/webxr`](https://github.com/immersive-web/webxr)**（3,170★）：WebXR Device API 规范仓库，查特性定义用。
- **[`pmndrs/react-three-fiber`](https://github.com/pmndrs/react-three-fiber)**（MIT，34,125★）+ **[`pmndrs/xr`](https://github.com/pmndrs/xr)**（npm 包 `@react-three/xr`，仓库 2,631★；LICENSE 为标准 MIT 文本，Copyright 2024 Bela Bohlender，GitHub 检测器显示 NOASSERTION 但条款明确）：R3F 的 XR 层，提供 `XR` 组件、控制器/手部绑定、交互事件。与本仓库 WebSpatial React 路线（`jsxImportSource: @webspatial/react-sdk`）同属 React 生态，可在 WebSpatial 的 `<Model enable-xr>`/`onSpatialContentReady` 绑定 Three Canvas 的模式下混用。
- **[`webspatial/webspatial-sdk`](https://github.com/webspatial/webspatial-sdk)**（MIT，155★，2026-12-03）：WebSpatial 规范+SDK 主仓，含 `@webspatial/react-sdk`、`core-sdk`、`builder` 与 `@webspatial/platform-visionos`。注意：上游主干要求 Node.js 24+ / pnpm 11+，且 Builder 的打包发布流程围绕 visionOS/App Store Connect；**PICO 侧的空间运行时由 PICO Web App Runtime 提供**，本仓库锁定 `@webspatial/react-sdk@2.0.0` 并通过 PICO 工具链打包，这一策略在 2.0 稳定前不应盲目追主干。社区小例程 [`webspatial/quick-example`](https://github.com/webspatial/quick-example)、[`webspatial/webspatial-starter`](https://github.com/webspatial/webspatial-starter)（建议用 `npx @webspatial/starter` 而非克隆）可作脚手架参考。

#### 2.2 2026 年新变量：AI+XR 库（战略级）

- **[`google/xrblocks`](https://github.com/google/xrblocks)**（Apache-2.0，533★，2025-09-25 建仓，2026-12-03 活跃；官网 xrblocks.github.io，npm 包 `xrblocks`，有 arXiv 论文与 GenXR-Bench 112 任务基准）：
  - 定位："AI-native library for rapid AI + XR prototyping"，基于 three.js，**要求 Chrome v136+ 的 WebXR，明确面向 Android XR 设备（Galaxy XR、XREAL Aura）与桌面模拟器**。PICO Chromium M138 满足版本门槛。
  - 能力：捏合/张开/握拳/点赞/指向等手势（`enableGestures()`，可用 TensorFlow Lite/PyTorch 自定义模型）、点头/摇头头部手势、深度/平面/场景网格/物体识别/人体姿态/人脸地标/语义分割的世界理解、统一的 gaze/hand-ray/controller/touch 输入管线、flex 布局的空间 UI 卡片、以及 **`xb.context` 暴露给 Agent 的场景语义树、可见物体状态与 Set-of-Mark 截图**；AI 侧默认接 Gemini。
  - 移植判断：**代码层可直接在 PICO Browser 跑基础样例（Ballpit、XR Emoji、Gemini Icebreakers）**；但深度感知模块在 PICO WebXR 清单中缺失、手势模型走 TFLite 的后端（WASM/WebGL）性能与 PICO 眼手原生输入的关系需实测；Gemini 云依赖与本仓库离线优先路线冲突，应把 AI 后端替换为本机 sherpa-onnx / LiteRT-LM / HY-MT 栈。`xb.context` 的设计可直接借鉴为 GazeDrop 胶囊与 `spacepro` MCP 的空间上下文协议。
- **[`google/three-live`](https://github.com/google/three-live)**（Apache-2.0，552★，2026-10-02 建仓，极活跃）：
  - 把标准 Three.js（`THREE.Mesh`、`THREE.CSG`、`userData.xr`、`KHR_interactivity`）在沙箱 Rust VM 中 JIT 编译，分别原生渲染到 **Android Google Filament + Jetpack XR SceneCore**、**iOS/visionOS RealityKit/Quick Look**、以及 WebGL2/WebXR；附带 `three-live-cli`（无头 4 联接触表渲染、空间 linter 的 frustum/重叠遥测、scene.js→GLB/USDZ、参考图生成场景）和 **MCP stdio server**（`three_live_validate/render/convert/from_image/sim` 与 agent gym 的 reset/step/close，让 Agent 逐步试玩关卡验证可通关性）。
  - 移植判断：**Host 侧 CLI/MCP 可立即并入 pico-space-pro-kit 的 Agent 工作流**（与 `spatial-lint` 互补：一个查包/UI 规则，一个查 3D 场景几何与可玩性）；Web 运行时 `<three-live>`/`<xr-live>` 可在 PICO 浏览器验证；**Android 原生路径依赖 Jetpack XR SceneCore 运行时，PICO OS 6 用的是 PICO 自有 OpenXR/Spatial 运行时，能否加载需真机验证（列入待验证）**，不宜假设可直接出 APK。

#### 2.3 A-Frame 生态与精品 WebXR 应用

- **[`aframevr/aframe`](https://github.com/aframevr/aframe)**（MIT，17,735★，2026-07-13）：声明式 HTML VR 框架，生态最大、demo 最多；缺点是主干版本对新 Chromium/WebXR 的适配节奏慢，老项目常需升级 A-Frame 版本与组件。
- **[`aframevr/a-painter`](https://github.com/aframevr/a-painter)**（MIT，698★）：浏览器内 VR 绘画，数十种画笔、可保存分享。**MR 透视下在真实房间里作画是 Space Pro 最出片的演示之一**；且 PICO 商店已有 Open Brush 系"写意画笔"验证付费/使用需求（见 2.5）。a-painter 代码量小，适合作为第一个"移植+眼手适配+中文"的参赛作品。
- **[`supermedium/moonrider`](https://github.com/supermedium/moonrider)**（MIT，667★，2024-05 后低活跃）：A-Frame 音乐节奏公路游戏（Beat Saber 式），由两位开发者数月做成，在线版 moonrider.xyz 仍可访问。**与本仓库 Neon Coaster（WebXR VR/MR Coaster）玩法同构**：其谱面、道路生成、节拍量化、灯光反应是现成参考；移植时需核对仓库内音乐/字体/模型资产的单独许可（代码 MIT 不等于资产可商用）。
- **[`networked-aframe/networked-aframe`](https://github.com/networked-aframe/networked-aframe)**（MIT，1,206★，2026-10-12）：A-Frame 多人同步框架，支持多种信令适配器（WebSocket、Firebase、WebRTC 等）。可给 Neon Coaster 加多人同场，或做轻量多人空间；信令服务器可复用用户自有 VPS/家庭 Mac。
- **[`Hubs-Foundation/hubs`](https://github.com/Hubs-Foundation/hubs)**（**MPL-2.0**，2,228★，2026-10-29）+ 场景编辑器 [`Hubs-Foundation/Spoke`](https://github.com/Hubs-Foundation/Spoke)（MPL-2.0，678★）：Mozilla 系最成熟的开源自托管 WebXR 多人社交空间（A-Frame 构建），官方提供 [Hubs Community Edition](https://github.com/Hubs-Foundation/hubs-cloud/tree/master/community-edition) 自托管路径。适合搭"PICO 开发者客厅/比赛评审厅"；MPL-2.0 是文件级弱 copyleft——自用/自托管/SaaS 没问题，若修改 MPL 文件并分发客户端需公开对应修改源码，与本仓库 MIT 矩阵混用时注意隔离。
- **[`PicchiKevin/WebXR-games`](https://github.com/PicchiKevin/WebXR-games)**（151★，2026-10-08 更新）：WebXR 游戏/体验精选清单，是选题矿。注意**清单本身采用 CC BY-NC-SA 4.0**（非商业），但其中每个游戏的代码许可证各自独立。清单中带开源仓库且许可宽松、适合快速移植的包括：
  - [`madebywild/konterball`](https://github.com/madebywild/konterball)（MIT，156★）：Google VR Chrome Experiment，单人/双人 WebVR 球戏；
  - [`moar-tech/spacerocks`](https://github.com/moar-tech/spacerocks)（MIT，22★）：小行星射击；
  - [`PillCrew/voyager-simulator`](https://github.com/PillCrew/voyager-simulator)（MIT，25★，2026-09-04 仍推送）：A-Frame WebXR 太空射击；
  - [`waytzhang/tidal-loom`](https://github.com/waytzhang/tidal-loom)：清单标注 MIT 源码与手部控制水路由谜题；2026-12-04 复核时该 GitHub 仓库仍返回 404（已登录 GitHub API 同样返回 Not Found，仓库搜索未发现改名后的对应项目），其在线 demo `https://waytzhang.github.io/tidal-loom/` 也返回 404——**原始来源已不可访问，MIT 许可与项目内容均未能核实，从可移植候选中剔除**；
  - 同清单的 [`CadenzaVR/cadenza`](https://github.com/CadenzaVR/cadenza)（AGPL-3.0，19★，2025-12）是 WebXR 节奏游戏，**copyleft 且与商业上架冲突，只做玩法参考**；[`timriker/bzo`](https://github.com/timriker/bzo)（Battlezone Online 多人坦克，43★，2026-12-01 活跃）许可证为 NOASSERTION，需查 LICENSE。
- **[`brianpeiris/RiftSketch`](https://github.com/brianpeiris/RiftSketch)**（MIT，899★）：WebXR 实时 VR 编码环境（在 VR 里写代码）。在 Space Pro 上"空间编程"题材极酷，但虚拟键盘是已知痛点（本仓库 visionOS 迁移文档坑 4），适合做"语音+眼动+外接键盘/拓展坞"的差异化版本——Space Pro 官方拓展坞带全功能 USB-C/DP，可接物理键盘，这是相对 Vision Pro 的独特优势。
- **[`sonictruth/vr-dos`](https://github.com/sonictruth/vr-dos)**（460★，**无 LICENSE**）："Virtual Reality DOS"，情怀向演示；无许可意味着默认保留权利，只能在线体验/找作者授权，不能直接拷代码。
- 其他引擎/框架备选：[`BabylonJS/Babylon.js`](https://github.com/BabylonJS/Babylon.js)（Apache-2.0，26,581★，完整 TS 引擎+WebXR+物理+Playground，企业友好）、[`playcanvas/engine`](https://github.com/playcanvas/engine)（MIT，17,422★，WebGPU/WebGL2）与可视化编辑器 [`playcanvas/editor`](https://github.com/playcanvas/editor)（1,383★）、[`google/model-viewer`](https://github.com/google/model-viewer)（Apache-2.0，8,372★，`<model-viewer>` 3D/AR 展示，可与 WebSpatial `<Model>` 互补做商品/模型预览）、[`tentone/nunuStudio`](https://github.com/tentone/nunuStudio)（MIT，2,243★，Web 3D/WebXR 游戏引擎+编辑器）、[`cloud9c/taro`](https://github.com/cloud9c/taro)（MIT，823★，轻量 3D 引擎）、[`protectwise/troika`](https://github.com/protectwise/troika)（MIT，2,008★，交互式 3D/2D 可视化框架，适合数据空间化）、[`molstar/molstar`](https://github.com/molstar/molstar)（MIT，1,049★，大分子 3D 可视化——教育/科研题材的惊艳候选）。

#### 2.4 3D Gaussian Splatting：最具"哇塞"传播力的题材

- Web 渲染器：[`sparkjsdev/spark`](https://github.com/sparkjsdev/spark)（MIT，4,019★，2026-12-03 活跃，面向 three.js 的高级 3DGS 渲染器）、[`mkkellogg/GaussianSplats3D`](https://github.com/mkkellogg/GaussianSplats3D)（MIT，2,992★，three.js 3DGS 实现，2025-10 后低活跃但稳定）、[`playcanvas/supersplat`](https://github.com/playcanvas/supersplat)（MIT，10,771★，3DGS 编辑器，2026-12-02 活跃）与其查看器 [`playcanvas/supersplat-viewer`](https://github.com/playcanvas/supersplat-viewer)（642★）。
- 原生/移动端参照：PICO 官方 [`Pico-Developer/splat`](https://github.com/Pico-Developer/splat)（MIT，17★，"Open-Source 3DGS Rendering Components"，2025-04）与 [`Pico-Developer/splat_unreal`](https://github.com/Pico-Developer/splat_unreal)（21★，NOASSERTION）；Vulkan 跨平台渲染器 [`shg8/3DGS.cpp`](https://github.com/shg8/3DGS.cpp)（LGPL-2.1，792★）；Apple 侧 [`scier/MetalSplatter`](https://github.com/scier/MetalSplatter)（MIT，728★）仅作算法参考。
- 与本仓库已有蓝图的衔接：`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md` 已提出"PICO SpatialMP4（双目+位姿+dToF 深度）→ 局域网 gsplat/Nerfstudio/Brush 重建 → 回传 `.splat`/`.spz` → 头显走入"的开放采集闭环，并点名 Meta Hyperscape 锁资产的社区痛点。本报告补充的是**查看/编辑端的现成开源实现**：用 spark/GaussianSplats3D（WebGL2 路径，避开 WebXR 会话无 WebGPU 的限制）做 MR 查看器，用 supersplat 做本地裁剪/压缩，即可把该蓝图做成可演示的参赛作品。媒体侧也证实 PICO TV 已集成 4D Gaussian Splatting（【媒体】[The Ghost Howls](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)），说明平台方向与用户认知都在。

#### 2.5 空间绘画/建模：已被 PICO 商店验证的品类

- 上游 [`icosa-foundation/open-brush`](https://github.com/icosa-foundation/open-brush)（**Apache-2.0**，1,148★，2026-12-03 推送；LICENSE 经 API 与文件头双重确认为 Apache License 2.0）是 Google Tilt Brush 的社区演进版，Unity 工程，支持 OpenXR/Android；[`icosa-foundation/open-blocks`](https://github.com/icosa-foundation/open-blocks)（Apache-2.0，124★）是 Google Blocks 的续作。
- PICO 商店已有中文移植版"写意画笔 2.1.0 / 写意建模 1.1.0"，其代码 fork 为 [`bigeyex/openqybrush`](https://github.com/bigeyex/openqybrush)（Apache-2.0，C#，2025-10-12 推送，0★），本仓库 `docs/OS6_APP_EXPLORATIONS.md` 已记录商店获取情况与许可核查。
- 机会判断：openqybrush 是个人 fork、更新停滞，而上游 open-brush 高度活跃；**做一次"最新上游 + PICO Unity SDK 6.3.2 + Space Pro 眼手/16KB/R1001 合规"的正式同步移植**是 L 级旗舰项目，且有商店品类数据背书；若赶 12-19 中国赛或先验证手感，用 MIT 的 a-painter 做 WebXR 轻量版是 S 级快路。

### 3. OpenXR / Android XR / Godot / Unity 原生路线

#### 3.1 标准 OpenXR 与 Godot

- **[`KhronosGroup/OpenXR-SDK-Source`](https://github.com/KhronosGroup/OpenXR-SDK-Source)**（Apache-2.0，853★，2026-11-18）：OpenXR loader、API layer 与示例源码，其中 `src/tests/hello_xr` 是跨平台 C++ 标准样例；[`KhronosGroup/OpenXR-SDK`](https://github.com/KhronosGroup/OpenXR-SDK)（Apache-2.0，1,176★）是生成头文件与 loader。本仓库 `examples/openxr-native` 已有探针，可把 hello_xr 的 Android 构建与扩展枚举（对照 Space Pro 的 170 扩展）做成 CI 验收。
- **Godot 路线已被 Swan Lake 实证**：[`GodotVR/godot-xr-tools`](https://github.com/GodotVR/godot-xr-tools)（MIT，752★，Godot 4.2+ 活跃分支）提供抓取/攀爬/传送/交互等支持场景；[`GodotVR/godot_openxr_vendors`](https://github.com/GodotVR/godot_openxr_vendors)（MIT，200★，2026-11-10）是 Godot 4 的厂商 loader/扩展包装，**包含 Pico vendor**；Swan Lake 锁定使用其 5.1.0 并把 addon 随项目捆绑。
- **[`AgileLens/swan-lake-xr`](https://github.com/AgileLens/swan-lake-xr)** 值得逐文件拆解的工程点（均来自其 README）：Godot 4.7.1 + Android build-tools 35 + JDK17；`./build.sh pico|quest` 双 loader 同场景；`XRHandModifier3D` 真实手部网格与控制器即时切换；捏合手势映射动词；性能总督按" corps 数量→萤火虫→反射→阴影→sparkles→MSAA"顺序降级；`MultiMeshInstance3D` 两个 draw call 承载最多 5000 只天鹅；四种水面反射（analytic/probe/planar/planar stereo）；全部模型/音效由 Python+Blender 脚本程序化生成；音乐用 Wikimedia 公共 domain 录音并附 CREDITS；**整仓 MIT**。对本仓库的价值：它是 `examples/` 之外最好的"Space Pro 原生 Godot 应用骨架"，其降级策略与本仓库 `SM8850P_OFFLINE_BENCHMARKS.md` 的性能数据可互相校准。

#### 3.2 Android XR 官方样例：API 地图而非直接运行

- **[`android/xr-samples`](https://github.com/android/xr-samples)**（Apache-2.0，460★，2026-10-22）：即 "Hello Android XR"，单 Android Studio 工程，演示 Spatial Panels、Orbiters、Environments、3D 物体渲染、材质/纹理覆盖、动画与位移；面向 Jetpack XR / Android XR 模拟器（需 Canary Android Studio 与 XR emulator 镜像）。
- **[`android/xr-unity-samples`](https://github.com/android/xr-unity-samples)**（67★，2026-10-27，**根目录无 LICENSE 文件**）：单个 Unity 工程覆盖 Android XR OpenXR 的几乎全部特性——Session、Passthrough/环境混合、手部追踪/手势/手网格、眼动、面部追踪、平面/物体/Marker/QR 追踪、场景网格、深度纹理、身体追踪、性能指标、控制器；另有 Gemini 样例（相机取帧、STT、Gemini API、TTS 原生模块）。配套包 [`android/android-xr-unity-package`](https://github.com/android/android-xr-unity-package)（Apache-2.0，95★）。
- 移植判断：Android XR（Jetpack XR SceneCore + Android XR runtime，首发设备如 Galaxy XR、XREAL Aura）与 PICO OS 6（PICO Spatial Engine + PICO OpenXR runtime + Spatial Compose 6.3.4）是**两套 runtime/SDK**。Kotlin 样例的 UI 范式（Spatial Panel/Orbiter/Environment）可 1:1 映射到 PICO Spatial Compose 的多窗口/空间面板概念（本仓库 `examples/spatial-compose-kotlin` 已是同路线）；Unity 样例基于 `com.unity.xr.androidxr-openxr` 与 OpenXR Plugin，理论上 OpenXR 特性层可在 PICO runtime 上尝试，但 Android XR 扩展与 PICO 扩展的交集需实测，且无 LICENSE 的仓库只能作为 API 用法参考。Google 2026 年仍在快速迭代 Android XR SDK（Developer Preview 4，见 [Android Developers Blog](https://developer.android.google.cn/blog/posts/updates-to-the-android-xr-sdk-introducing-developer-preview-4)），其特性清单是 PICO Spatial SDK 能力对标表。
- 相关第三方：[`sceneview/sceneview`](https://github.com/sceneview/sceneview)（Apache-2.0，1,393★，2026-12-03）：Jetpack Compose 声明式 3D/AR（Filament + ARCore），并有 Web/Compose Multiplatform；PICO 设备 GMS-Free、ARCore 可用性未验证，但 Filament 渲染与 Compose 声明式场景对 NetSight 的 3D 设备面板有参考价值。[`ReactVision/viro`](https://github.com/ReactVision/viro)（MIT，1,842★，2026-12-03 活跃）：社区维护的 ViroReact（React Native + Expo AR/VR），若团队想复用 RN 技术栈可评估，但它对 PICO/OpenXR 的支持未找到公开明确说明，列入待验证。

#### 3.3 PICO 官方样例（原生第一站，注意许可证）

[`Pico-Developer`](https://github.com/Pico-Developer) 组织 2026-12-02 前后集中更新了 OS 6 样例矩阵（本次 API 实测）：

- Kotlin Spatial SDK 样例（仓库许可证多为 GitHub 识别的 NOASSERTION，即 PICO 自定义条款，**复用代码前必须逐个读仓库 LICENSE/条款**）：[`PICO-Spatial-SDK-Sample-WelcomeSpace`](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-WelcomeSpace)、[`-SpatialUI`](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialUI)、[`-SpatialAudio`](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialAudio)、[`-SpatialMesh`](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialMesh)、[`-SpatialVideo`](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialVideo)、[`-Physics`](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-Physics)（多米诺）、[`-Animation`](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-Animation)、[`-SpatialML`](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialML)；汇总仓 [`PICO-Spatial-SDK-Samples`](https://github.com/Pico-Developer/PICO-Spatial-SDK-Samples)。
- 专门面向 Swan 的 Unity 工程 [`Unity-Spatial-Samples-ForProjectSwan`](https://github.com/Pico-Developer/Unity-Spatial-Samples-ForProjectSwan)（6★，C#，2026-11-02，**根目录无 README、无标准 LICENSE**，只有 Assets/Packages/ProjectSettings）——这是官方留给 Swan 真机测期（12-04~12-18）的工程基线，建议在真机上导入跑通并记录 Unity/PICO SDK 版本。
- 宽松许可、可直接复用的官方工具/样例：[`pySpatialML`](https://github.com/Pico-Developer/pySpatialML)（MIT）、[`SpatialML-Samples`](https://github.com/Pico-Developer/SpatialML-Samples)（Apache-2.0）、[`SpatialMP4`](https://github.com/Pico-Developer/SpatialMP4)（MIT）、[`splat`](https://github.com/Pico-Developer/splat)（MIT）、[`XR-Profiling-Toolkit`](https://github.com/Pico-Developer/XR-Profiling-Toolkit)（MIT）、[`AdaptiveResolutionSample-Unity`](https://github.com/Pico-Developer/AdaptiveResolutionSample-Unity)（MIT）、[`PICO-Unity-SDK-Samples-CameraPack`](https://github.com/Pico-Developer/PICO-Unity-SDK-Samples-CameraPack)（MIT）、[`SpatialAudioSample-Unity`](https://github.com/Pico-Developer/SpatialAudioSample-Unity)（MIT）、[`Getstarted-Unity`](https://github.com/Pico-Developer/Getstarted-Unity)（MIT）、[`PlatformSamples-Unity-SpaceArenaParty`](https://github.com/Pico-Developer/PlatformSamples-Unity-SpaceArenaParty)（MIT，多人社交游戏模板）、[`awesome-webxr-development`](https://github.com/Pico-Developer/awesome-webxr-development)（**CC0-1.0**，286★，"Building blocks for WebXR apps"，但最后推送 2024-02，需结合本报告更新）。
- AI/Agent 相关：[`PICO-Intelligent-Plugins`](https://github.com/Pico-Developer/PICO-Intelligent-Plugins)（Apache-2.0，2026-12-02）、[`Unity-MCP-Extensions`](https://github.com/Pico-Developer/Unity-MCP-Extensions)（NOASSERTION，"PICO XR feature construction APIs for Unity MCP agents"）、[`PICO-Unity-SDK-Skills`](https://github.com/Pico-Developer/PICO-Unity-SDK-Skills)、[`TRAE-Editor-Unity`](https://github.com/Pico-Developer/TRAE-Editor-Unity)。

#### 3.4 Meta 官方 Unity  showcase：拆系统，不搬 SDK

- **[`oculus-samples/Unity-NorthStar`](https://github.com/oculus-samples/Unity-NorthStar)**（MIT，474★，2026-12-03；要求 Unity 6000.3.13f1+、Git LFS；Horizon Store 免费）：帆船寻宝 showcase，**以手部追踪为首要体验、完整支持手柄**。可复用的是与平台无关的系统设计：参数化高性能海洋（色相/浪高/反射/剖面）、船体运动与四档舒适度（Calm/Choppy/Rough/Sailor，最低档几乎消除晃动——直接对应晕动防护）、昼夜 Environment Profile 过渡、可缠绕绳索物理、手部优先交互。依赖 Meta Interaction SDK / Movement SDK / Audio SDK，移植到 PICO 时这些交互需用 PICO InteractionKit/Spatial SDK 或 OpenXR + XR Hands 重写；MIT 许可允许借鉴代码，但建议以"读设计→用 three.js/Godot/Unity PICO 重写"的方式控制耦合。
- **[`oculus-samples/Unity-SpatialLingo`](https://github.com/oculus-samples/Unity-SpatialLingo)**（MIT，80★，2026-10-12）：Meta 官方开源的 Quest AI 空间语言学习 App——把语言学习放进 MR 空间。这是 HoloVoice（离线双语字幕）与 Persona 方向最直接的产品形态参照："看真实物体→学对应词汇/句子→AI 对话练习"，在 Space Pro 的透视+眼手+Doubao/本地模型条件下可做出差异化（离线、中英/多语种、与 HoloVoice 字幕联动）。
- 其他 MIT 样本：[`Unity-MRMotifs`](https://github.com/oculus-samples/Unity-MRMotifs)（243★，MR 交互模式集）、[`Unity-SpiritSling`](https://github.com/oculus-samples/Unity-SpiritSling)（51★，社交 MR 弹弓游戏）、[`Unity-MRUtilityKitSample`](https://github.com/oculus-samples/Unity-MRUtilityKitSample)（91★）、[`Unity-LocalMultiplayerMR`](https://github.com/oculus-samples/Unity-LocalMultiplayerMR)（55★）、[`Unity-TrackedKeyboard`](https://github.com/oculus-samples/Unity-TrackedKeyboard)（10★）、[`Unity-ShaderPrewarmer`](https://github.com/oculus-samples/Unity-ShaderPrewarmer)（15★）。注意部分样本（PassthroughCameraApiSamples 521★、InteractionSDK-Samples 等）为 NOASSERTION 的 Meta 自定义许可。
- Unity→WebXR 导出路线：[`De-Panther/unity-webxr-export`](https://github.com/De-Panther/unity-webxr-export)（Apache-2.0，1,269★，2026-08）与 [`Rufus31415/Simple-WebXR-Unity`](https://github.com/Rufus31415/Simple-WebXR-Unity)（MIT，612★）可把 Unity 内容导出为 WebXR 在 PICO 浏览器运行，适合"已有 Unity 资产想快速上 Web"的场景，但导出包的性能与输入映射需实测。
- 打包工具参照：[`Srile/webxr-to-native`](https://github.com/Srile/webxr-to-native)（MIT，28★，2026-12-02 极活跃）把**未修改的 WebXR 网页游戏**包装成 Quest/Steam Frame 原生 APK，内置 IAP、Anchors、Shared Spaces、头显相机访问，WebXR 运行时用 Meta 的 IWER（MIT）。它面向 Quest，但"WebXR 游戏→原生壳+商店能力"的架构对 PICO 有参考价值；PICO 侧已有 Web App Runtime + Vibe Lab 打包链路，多数情况下不需要自建壳。

### 4. visionOS 开源示例与 App：只做设计与交互参考

必须明确：visionOS 应用是 Swift + SwiftUI/RealityKit，编译产物为 Mach-O/visionOS 包，**无法在 Android 16 的 PICO OS 6 上运行**；所谓"移植"实际是"模式迁移 + 用 WebSpatial/Compose/Godot 重写"。按参考价值排序：

| 仓库 | 许可证/星标/活跃度 | 值得拿走的东西 |
| --- | --- | --- |
| [`IvanCampos/visionOS-examples`](https://github.com/IvanCampos/visionOS-examples) | MIT / 410★ / 2025-05 | "Spatial Computing Accelerators" 系列小而完整的空间功能示例，适合逐篇对照实现 |
| [`satoshi0212/visionOS_30Days`](https://github.com/satoshi0212/visionOS_30Days) | MIT / 2,230★ / 2026-06 | 30 天教程式项目，覆盖 SwiftUI 空间窗口、RealityKit、手势、ARKit，是体系化教材 |
| [`shu223/visionOS-Sampler`](https://github.com/shu223/visionOS-Sampler) | MIT / 128★ / 2024-07 | 知名 iOS 开发者 Shuichi Tsutsumi 的 ARKit in visionOS 示例集 |
| [`maxxfrazer/RealityUI`](https://github.com/maxxfrazer/RealityUI) | MIT / 702★ / 2024-01（低活跃） | RealityKit 原生 UI 元素/动画 Swift Package，空间控件的布局与动效参数参考 |
| [`maxxfrazer/RealityGeometries`](https://github.com/maxxfrazer/RealityGeometries) | MIT / 190★ | RealityKit 附加几何体 |
| [`harlanhaskins/PizzaBuilder-Sample`](https://github.com/harlanhaskins/PizzaBuilder-Sample) | MIT / 11★ / 2025-04 | 跨场景坐标空间转换的精简范例（空间锚定最易踩坑处） |
| [`metal-by-example/metal-spatial-dynamic-mesh`](https://github.com/metal-by-example/metal-spatial-dynamic-mesh) | Unlicense / 108★ | RealityKit LowLevelMesh 动态网格（对应 PICO SpatialMesh/自定义网格） |
| [`robomex/visionOS-2-Object-Tracking-Demo`](https://github.com/robomex/visionOS-2-Object-Tracking-Demo) | MIT / 91★ / 2025-03 | visionOS 2 物体追踪+高亮，对应 Space Pro 的物体识别/空间理解方向 |
| [`fabio914/RealityMixerVisionPro`](https://github.com/fabio914/RealityMixerVisionPro) | MIT / 53★ / 2024-10 | Vision Pro MR 拍摄/合成 App（透视画面+虚拟内容录制），对本仓库 `xr capture-shot/video` 的产品化有参考 |
| [`fabio914/BeatmapVisionPro`](https://github.com/fabio914/BeatmapVisionPro) | MIT / 48★ | Beat Saber 谱面可视化，与 Neon Coaster 谱面系统相关 |
| [`SimformSolutionsPvtLtd/SSBubblePop-VisionOS`](https://github.com/SimformSolutionsPvtLtd/SSBubblePop-VisionOS) | MIT / 22★ | 泡泡消除休闲游戏的完整空间交互样例 |
| [`studiolanes/vision-utils`](https://github.com/studiolanes/vision-utils) | MIT / 112★ / 2024-11 | 2D 图片/视频转空间版本的脚本工具（内容管线参考） |

清单类（选题与产品形态矿，注意各自许可）：[`furnacecreek/awesome-visionOS-apps`](https://github.com/furnacecreek/awesome-visionOS-apps)（CC0-1.0，137★，但收录的多为闭源商业 App，价值在产品品类与 UX 目录）、[`jtmuller5/Awesome-Vision-Pro`](https://github.com/jtmuller5/Awesome-Vision-Pro)（215★，无标准许可，2026-09 更新）、[`divalue/Awesome-RealityKit`](https://github.com/divalue/Awesome-RealityKit)（CC0-1.0，367★）、[`edgytoast/avp-ports-index`](https://github.com/edgytoast/avp-ports-index)（MIT，72★，2026-12-03，Vision Pro 原生游戏移植索引）。

**许可证/权利红线示例**：[`zlinoliver/Holofold`](https://github.com/zlinoliver/Holofold)（GPL-2.0，43★，2026-11-25 活跃，Vision Pro 上的立体 3D 掌机模拟器，fork 自 Bifold）玩法惊艳但 GPL 传染；[`Sigil-Wen/VisionCraft`](https://github.com/Sigil-Wen/VisionCraft)（153★，VisionOS  Minecraft 克隆）与 [`FlipByBlink/HandsRuler`](https://github.com/FlipByBlink/HandsRuler)（119★，手势卷尺）**无 LICENSE**，只能看思路；[`barisozgenn/NetflixVisionPro`](https://github.com/barisozgenn/NetflixVisionPro)（MIT，143★）是 Netflix 界面克隆练习，不能作为真实产品上架。

### 5. PICO/Quest 社区原生项目与相邻生态信号

- **媒体与平台动态**：PICO 官方开发者博客宣布"PICO Unveils OS 6 and Previews 2026 Flagship Project Swan: Launching Global Early Access Program"（【官方】[PICO Developer Blog](https://developer.picoxr.com/blog/en_pico-developer-special-event-2026/)，页面正文为 JS 渲染，本次仅取到标题/导航与 SDK 入口）；官方 FAQ 入口 [Project Swan & PICO OS 6 FAQ](https://developer.picoxr.com/document/discover/faqs-for-project-swan-and-pico-os-6/) 与 [PICO devices 文档](https://developer.picoxr.com/document/discover/xr-devices/) 建议用浏览器复核。媒体侧（【媒体】）：[Road to VR 2026-12-02](https://roadtovr.com/pico-space-pro-launch-date-specs-price/) 给出完整规格表（双 1.35" Micro-OLED、3840×3552/眼、3875 PPI、90Hz、105°×85° FOV、六鱼眼+一眼动 RGB+一 dToF+四红外眼动、16GB LPDDR5X、256/512GB UFS3.1、7000mAh/54.32Wh、264g 头显+390g 计算单元、中国 ¥15,999/¥17,499、企业版 ¥25,000/¥26,000、海外 2027 且 likely >$2,000）；[The Ghost Howls 2026-12-02](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/) 补充首发促销价、定制光纤 DP 线（声称 10µs 延迟）、自研 Luna 感知芯片（声称 10ms 透视延迟）、9000 nits、约 40 PPD（中心峰值 45）、52 表情参数、Cloud Crystal 视觉、Doubao 集成、**面向 Claude/Codex/Copilot 的 Agent 开发生态与 Vibe Lab（AI/vibe-coded 应用商店）**、Meshy/Hyper3D/Tripo3D/Hitem3D 3D 生成集成、Seedance Space 180° 立体视频、Pico Story Studio、Connect Dock（Ghost Howls 正文仅泛述该扩展坞可接主机/手机，未列端口；DP/HDMI/全功能 USB-C 三路视频输入为 PICO 官方功能口径，已由本仓库 `docs/DOCK_AND_DISPLAY_GUIDE.md` 记录核验）；[AIBase 2026-12-03](https://news.aibase.com/news/32681) 确认支持 SteamVR PC 串流与 SMB/DLNA NAS 视频（含左右 3D）。
- **社区 PICO 原生/双平台项目**（本次 GitHub API 实测，许可证混杂）：
  - [`NorthBoundWisdom/immivio`](https://github.com/NorthBoundWisdom/immivio)（GPL-3.0，8★，GDScript，2026-12-03）：Quest & PICO 开源 VR 播放器，硬件解码——媒体播放器方向的 Godot 参考。
  - [`SgtBilko76/VPinball-VR`](https://github.com/SgtBilko76/VPinball-VR)（16★，C，NOASSERTION，2026-12-01）：Visual Pinball X 独立版，**一个 APK 同时支持 Quest 3 与 PICO（OpenXR）**；同作者还有 Wipeout/FotG/FreeSpace2/GT4 等 VR 移植。
  - [`ptrpaws/DreamGrid`](https://github.com/ptrpaws/DreamGrid)（GPL-3.0，121★，Java）：Quest/Pico/HTC Vive 启动器。
  - [`barnabwhy/PicoZen`](https://github.com/barnabwhy/PicoZen)（GPL-3.0，73★）：非官方 PICO XR（兼 Quest）库与工具 App。
  - [`BotRunner64/pico-bridge`](https://github.com/BotRunner64/pico-bridge)（Apache-2.0，17★，C#，2026-08）：在 PICO 与 PC 间传输手部追踪、全身 mocap、相机视频流——与 NetSight、XRoboToolkit/lerobot 遥操链路互补。
  - [`sandraschi/teleoperator-mcp`](https://github.com/sandraschi/teleoperator-mcp)（MIT，4★，Python，2026-10）：WebXR 遥操 MCP 网关，把 Pico/Meta Quest 的 VR 位姿发布给机器人 fleet——与本仓库 MCP 路线及 [`XR-Robotics/XRoboToolkit-Teleop-ROS`](https://github.com/XR-Robotics/XRoboToolkit-Teleop-ROS)（已在本仓库文档）同方向。
  - [`nkanf-dev/pico-store-lab`](https://github.com/nkanf-dev/pico-store-lab)（MIT，14★，2026-11-30）：下载 PICO 版 VRChat/YouTube VR 等的指南与工具（生态情报）。
  - [`chaixshot/Pico2DockAndroid`](https://github.com/chaixshot/Pico2DockAndroid)（MIT，16★）/[`PicoDockShortcut`](https://github.com/chaixshot/PicoDockShortcut)（MIT，5★）：把 Pico 4/Neo3 普通悬浮 App 转为 Dashboard 式 dock 应用——窗口形态 hack 参考。
  - [`pocket-xr/pocket-xr`](https://github.com/pocket-xr/pocket-xr)（**GPL-3.0**，56★，2026-12-03；2026-12-04 复核根目录 LICENSE 与 README 徽章/正文均明确为 GNU GPL v3，原报告误记为 MPL-2.0，已更正）："把 Android 手机与 AR 眼镜变成空间桌面"，基于 XREAL Aura（README 另列 XREAL One 系列与 1.3.0 新增 PC VR）——与 Space Pro"眼镜+计算单元"分体形态最接近的开源产品形态参照，值得研究其多屏/空间桌面架构；但 GPL-3.0 为强传染许可，只能作形态与架构参考，不能把代码并入商业上架包。
  - [`DisplayXR/displayxr-runtime`](https://github.com/DisplayXR/displayxr-runtime)（BSL-1.0，11★，2026-12-03）：面向 3D 显示器的轻量 OpenXR runtime（Windows/macOS/Android）——观察"非头显 XR 显示"方向。
  - [`NeoNatural/xr-3d-viewer`](https://github.com/NeoNatural/xr-3d-viewer)（GPL-3.0，14★）：Android/OpenXR 查看本地与 SMB 照片/视频并转 3D——与 AIBase 报道的 NAS 播放需求直接对应。
  - [`prostir-app/prostir`](https://github.com/prostir-app/prostir)（GPL-3.0，16★）：VR 中环绕你的额外显示器，PC 经 Wi-Fi/USB 串流——与本仓库 NetSight/虚拟屏方向竞争/互补。
- **AI 动捕/avatar 参考**：[`ButzYung/SystemAnimatorOnline`](https://github.com/ButzYung/SystemAnimatorOnline)（2,037★，2026-11-22 活跃）即 "XR Animator"，单摄像头 + Google MediaPipe 做全身/面部/手部动捕，驱动 VRM/MMD avatar，支持 52  blendshape、VMD/BVH/glTF 导出、VMC 协议、Electron 原生版与 Android Chrome AR。**其 README 版权章节明确源码适配采用 CC BY-NC-SA 4.0（禁商用、相同方式共享）**，因此只能作为 HoloVoice/Persona 的 Avatar 驱动与 MediaPipe 管线参考，不能把代码并入商业上架包；可改用 Apache-2.0 的 MediaPipe 本体与 MIT 的 three.js VRM 加载器自行实现。
- **生态目录**：[Reality Atlas《Open Source XR: Complete Directory》(2026-07-18)](https://www.reality-atlas.com/blog/open-source-xr-ar-vr-projects-directory) 汇总了 A-Frame/Babylon/Three/R3F/PlayCanvas/Godot/OpenXR/LÖVR/AR.js/MindAR/MediaPipe/Monado/WiVRn/ALVR/Hubs 等 27 个项目（其星标为约数，本报告星标以 GitHub API 当日数据为准）；[`Pico-Developer/awesome-webxr-development`](https://github.com/Pico-Developer/awesome-webxr-development)（CC0）是 PICO 官方维护的 WebXR 积木清单。

### 6. 许可证与商用合规速查

| 许可证 | 代表仓库 | 商用/上架要点 |
| --- | --- | --- |
| MIT | three.js、R3F、`pmndrs/xr`、A-Frame、a-painter、Moonrider、webxr-samples、networked-aframe、spark、GaussianSplats3D、supersplat、godot-xr-tools、swan-lake-xr、NorthStar、SpatialLingo、webxr-to-native、Viro、IvanCampos 示例 | 可商用/修改/分发，保留版权与许可声明即可；注意**资产（音乐/模型/贴图）可能另有许可** |
| Apache-2.0 | Babylon.js、model-viewer、xrblocks、three-live、android/xr-samples、OpenXR-SDK、open-brush、open-blocks、sceneview、unity-webxr-export、pico-bridge、PICO 的 pySpatialML/SpatialMP4/splat | 可商用，需保留 NOTICE、声明修改、专利授权条款 |
| CC0 / Unlicense | awesome-webxr-development、awesome-visionOS-apps、metal-spatial-dynamic-mesh | 几乎无限制（仍建议署名） |
| MPL-2.0 | Hubs、Spoke（Spoke 的 LICENSE 正文为 MPL-2.0，另含少量源自 three.js editor 的 MIT 片段，GitHub 检测器显示 NOASSERTION） | 文件级 copyleft：修改的 MPL 文件需开源；可与专有代码同仓但需隔离 |
| GPL-2/3.0 / AGPL-3.0 | Holofold(GPL2)、DreamGrid/PicoZen/immivio/xr-3d-viewer/prostir/pocket-xr(GPL3)、cadenza(AGPL3) | 强传染；商业商店包应避免直接并入，可独立开源衍生或干净重写（Open Brush 实为 Apache-2.0，不在此列） |
| CC BY-NC-SA 4.0 | SystemAnimatorOnline 源码、PicchiKevin/WebXR-games 清单 | **禁止商业使用**；参赛若涉及奖金/商业上架需法务判断，仅作参考 |
| 无 LICENSE / NOASSERTION | VisionCraft、HandsRuler、vr-dos、android/xr-unity-samples、Unity-Spatial-Samples-ForProjectSwan、多数 PICO Spatial SDK 样例、VPinball-VR、bzo | 默认"保留所有权利"；学习/内部验证可以，复制代码/再分发/上架前必须取得授权或确认仓库条款 |

---

## 来源表

| 标题 | URL | 日期 | 要点 |
| --- | --- | --- | --- |
| PICO Unveils OS 6 and Previews 2026 Flagship "Project Swan"（官方博客） | https://developer.picoxr.com/blog/en_pico-developer-special-event-2026/ | 2026 年（页面版权 2026） | 官方确认 PICO OS 6、Project Swan 为 2026 旗舰、启动 Global Early Access；导航含 PICO CLI/Emulator/Spatial Editor/SpatialCore/Cloud Crystal/Vibe Lab |
| Project Swan & PICO OS 6 FAQ（官方） | https://developer.picoxr.com/document/discover/faqs-for-project-swan-and-pico-os-6/ | 2026 | 官方 FAQ 入口；正文 JS 渲染本次未取全，待浏览器复核 |
| PICO WebXR 文档总览（官方） | https://developer.picoxr.com/document/web/webxr/ | 持续更新 | PICO WebXR 官方文档入口；能力基线以本仓库现场核验文档为准 |
| Road to VR：Pico's Vision Pro Competitor Launches Outside of China Next Year, Likely Priced Over $2,000（标题按原页校正，原引述漏 "of"） | https://roadtovr.com/pico-space-pro-launch-date-specs-price/ | 2026-12-02（Scott Hayden） | 12-02 北京发布、中国售价四档（¥15,999/¥17,499、企业 ¥25,000/¥26,000）、完整规格表、海外 2027、Wi-Fi 6E/7、PCVR（正文未提 SteamVR） |
| The Ghost Howls：Pico unveils the Space Pro: a great headset for a $2000+ price | https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/ | 2026-12-02（Skarredghost） | 首发促销价、分体/光纤线/Luna/9000 nits/40-45 PPD、Cloud Crystal、Doubao、Agent 生态、Vibe Lab、3D 生成与 Seedance、Connect Dock |
| AIBase：Weighs only 264g! PICO Space Pro debuts with support for Doubao and SteamVR | https://news.aibase.com/news/32681 | 2026-12-03 | 264g、Snapdragon Elite+Luna、¥15,999/首发 ¥13,499、SteamVR 串流、SMB/DLNA NAS、Seedance Space |
| Reality Atlas：Open Source XR Projects 2026 Directory | https://www.reality-atlas.com/blog/open-source-xr-ar-vr-projects-directory | 2026-07-18 | 27 个 XR 开源项目目录与许可证/星标约数；生态交叉验证 |
| google/xrblocks 仓库 README | https://github.com/google/xrblocks | 2026-12-03 推送 | three.js 之上的 AI+XR 库；Chrome 136+；Android XR 设备；手势 TFLite；空间 UI；xb.context Agent 语义；Apache-2.0 |
| google/three-live 仓库 README | https://github.com/google/three-live | 2026-12-03 推送 | Three.js→Filament/Jetpack XR/RealityKit/WebXR；CLI+MCP+agent gym；Apache-2.0；2026-10 建仓 |
| webspatial/webspatial-sdk 仓库 README | https://github.com/webspatial/webspatial-sdk | 2026-12-03 推送 | WebSpatial 包结构、MIT、Node24/pnpm11、visionOS 平台包 |
| android/xr-samples README | https://github.com/android/xr-samples | 2026-10-22 推送 | Hello Android XR：Spatial Panels/Orbiters/Environments/3D；Apache-2.0 |
| android/xr-unity-samples README | https://github.com/android/xr-unity-samples | 2026-10-27 推送 | Android XR Unity 全 OpenXR 特性清单+Gemini 样例；根目录无 LICENSE |
| AgileLens/swan-lake-xr README | https://github.com/AgileLens/swan-lake-xr | 2026-11-05 推送 | 专为 PICO Swan 构建的 Godot 4.7 MIT 样板；build.sh pico；手追踪/性能总督/5000 天鹅/程序化资产 |
| GodotVR/godot-xr-tools README | https://github.com/GodotVR/godot-xr-tools | 2026-10-10 推送 | Godot 4.2+ XR 支持场景库；MIT |
| GodotVR/godot_openxr_vendors 元数据 | https://github.com/GodotVR/godot_openxr_vendors | 2026-11-10 推送 | Godot 4 厂商 OpenXR loader（含 Pico）；MIT；200★ |
| KhronosGroup/OpenXR-SDK-Source | https://github.com/KhronosGroup/OpenXR-SDK-Source | 2026-11-18 推送 | OpenXR loader/层/hello_xr 示例；Apache-2.0；853★ |
| mrdoob/three.js | https://github.com/mrdoob/three.js | 2026-12-03 推送 | MIT；120,183★；WebXR examples |
| pmndrs/xr（@react-three/xr）LICENSE | https://github.com/pmndrs/xr | 2026-10-15 推送 | MIT 标准许可文本（GitHub 检测 NOASSERTION）；2,631★ |
| aframevr/aframe | https://github.com/aframevr/aframe | 2026-07-13 推送 | MIT；17,735★ Web  VR 框架 |
| aframevr/a-painter | https://github.com/aframevr/a-painter | 2024-03-28 推送 | MIT；698★ 浏览器 VR 绘画 |
| supermedium/moonrider | https://github.com/supermedium/moonrider | 2024-05-02 推送 | MIT；667★ 音乐节奏公路；与 Neon Coaster 同构 |
| Hubs-Foundation/hubs README | https://github.com/Hubs-Foundation/hubs | 2026-10-29 推送 | MPL-2.0；2,228★；可自托管多人 WebXR；Community Edition 链接 |
| networked-aframe/networked-aframe | https://github.com/networked-aframe/networked-aframe | 2026-10-12 推送 | MIT；1,206★ A-Frame 多人框架 |
| PicchiKevin/WebXR-games 清单 | https://github.com/PicchiKevin/WebXR-games | 2026-10-08 推送 | 151★ WebXR 游戏清单；清单 CC BY-NC-SA 4.0；各游戏许可独立 |
| sparkjsdev/spark | https://github.com/sparkjsdev/spark | 2026-12-03 推送 | MIT；4,019★ three.js 3DGS 渲染器 |
| mkkellogg/GaussianSplats3D | https://github.com/mkkellogg/GaussianSplats3D | 2025-10-19 推送 | MIT；2,992★ |
| playcanvas/supersplat | https://github.com/playcanvas/supersplat | 2026-12-02 推送 | MIT；10,771★ 3DGS 编辑器 |
| icosa-foundation/open-brush LICENSE | https://github.com/icosa-foundation/open-brush | 2026-12-03 推送 | Apache-2.0（LICENSE 文件头确认）；1,148★；Tilt Brush 社区续作 |
| icosa-foundation/open-blocks LICENSE | https://github.com/icosa-foundation/open-blocks | 2026-11-05 推送 | Apache-2.0；124★ |
| bigeyex/openqybrush | https://github.com/bigeyex/openqybrush | 2025-10-12 推送 | Apache-2.0；open-brush 的 PICO 移植 fork（商店"写意画笔"来源） |
| oculus-samples/Unity-NorthStar README | https://github.com/oculus-samples/Unity-NorthStar | 2026-12-03 推送 | MIT；474★；Unity 6 帆船 showcase；海洋/绳索/舒适度/昼夜；依赖 Meta SDK |
| oculus-samples/Unity-SpatialLingo | https://github.com/oculus-samples/Unity-SpatialLingo | 2026-10-12 推送 | MIT；80★；Quest AI 空间语言学习 App |
| Srile/webxr-to-native README | https://github.com/Srile/webxr-to-native | 2026-12-02 推送 | MIT；28★；WebXR 游戏打包原生 Quest/Steam Frame；IWER |
| shinyquagsire23/Klepton README | https://github.com/shinyquagsire23/Klepton | 2026-11-13 推送 | MIT；279★；Android ARM64 VR APK→visionOS/macOS 翻译层及兼容清单 |
| ButzYung/SystemAnimatorOnline README | https://github.com/ButzYung/SystemAnimatorOnline | 2026-11-22 推送 | 2,037★；MediaPipe 单摄全身动捕/VRM/VMC；源码 CC BY-NC-SA 4.0 |
| ReactVision/viro | https://github.com/ReactVision/viro | 2026-12-03 推送 | MIT；1,842★；React Native/Expo AR/VR；PICO 支持待验证 |
| sceneview/sceneview | https://github.com/sceneview/sceneview | 2026-12-03 推送 | Apache-2.0；1,393★；Compose+Filament+ARCore 3D/AR |
| IvanCampos/visionOS-examples | https://github.com/IvanCampos/visionOS-examples | 2025-05-17 推送 | MIT；410★ visionOS 空间功能示例 |
| satoshi0212/visionOS_30Days | https://github.com/satoshi0212/visionOS_30Days | 2026-06-25 推送 | MIT；2,230★ visionOS 30 天教程 |
| shu223/visionOS-Sampler | https://github.com/shu223/visionOS-Sampler | 2024-07-03 推送 | MIT；128★ ARKit visionOS 示例 |
| maxxfrazer/RealityUI | https://github.com/maxxfrazer/RealityUI | 2024-01-02 推送 | MIT；702★ RealityKit UI 包 |
| furnacecreek/awesome-visionOS-apps | https://github.com/furnacecreek/awesome-visionOS-apps | 2024-09-15 推送 | CC0-1.0；137★ visionOS 原生 App 目录（多为闭源） |
| pocket-xr/pocket-xr | https://github.com/pocket-xr/pocket-xr | 2026-12-03 推送 | **GPL-3.0**（根 LICENSE 实测，原误记 MPL-2.0 已更正）；56★；Android 手机+AR 眼镜空间桌面（XREAL Aura/One） |
| BotRunner64/pico-bridge | https://github.com/BotRunner64/pico-bridge | 2026-08-06 推送 | Apache-2.0；17★；PICO 手/全身/相机流传输 |
| sandraschi/teleoperator-mcp | https://github.com/sandraschi/teleoperator-mcp | 2026-10-24 推送 | MIT；4★；Pico 位姿→机器人的 WebXR MCP 网关 |
| NorthBoundWisdom/immivio | https://github.com/NorthBoundWisdom/immivio | 2026-12-03 推送 | GPL-3.0；8★；Quest&PICO Godot 硬件解码播放器 |
| Pico-Developer 组织仓库列表（GitHub API） | https://github.com/Pico-Developer | 2026-12-02 多仓推送 | 全套 Spatial SDK 样例、ProjectSwan Unity 工程、MIT 工具链 |
| 本仓库赛事指南（内部文档） | https://github.com/Boulea7/pico-space-pro-kit/blob/main/docs/CONTESTS_AND_AWARDS.md | 2026-12 基线 | 中国赛 12-19 截止/¥462,400 池/真机测期；全球 Devpost 2027-02-01/$50,000/XR App Port 专项 |
| 本仓库空间开发路线（内部文档） | https://github.com/Boulea7/pico-space-pro-kit/blob/main/docs/SPATIAL_DEV_ROUTES.md | 核验基线 2026-12-02 | WebSpatial 2.0.0、Chromium M138、170 OpenXR 扩展、WebXR 能力边界 |

> 检索过程说明：本次共执行 6 轮 WebSearch、6 次 WebFetch 深度阅读、30 余次 GitHub Search/Repos API 查询（覆盖 visionOS topic、WebXR、Android XR、OpenXR Android、Godot XR、PICO 组织、WebSpatial、PICO topic、WebXR 游戏等查询式），完整下载并阅读了 15 个关键仓库 README/许可证与 4 篇媒体/目录长文；Reddit 与 HN 在本环境对 PICO Space Pro 尚无有效讨论（Reddit JSON 接口返回 403 反爬，HN Algolia 无相关条目），故未引用社区帖作为事实来源。
>
> 2026-12-04 事实核查复核（QA 轮）：对全文 142 个 URL 做可达性检查，并用已登录 GitHub API 全量复核 126 个仓库路径的星标/推送日期/许可证，深度核对了三篇发布报道（Road to VR、The Ghost Howls、AIBase）、Devpost 赛事页、PICO 官方博客、Reality Atlas 目录、Android XR DP4 博客及 xrblocks/three-live/swan-lake-xr/NorthStar/Klepton/SystemAnimator 等关键 README 的价格、日期、参数与原话。结果：绝大多数数字与引语与来源一致（星标为数小时内的快照漂移，已在"待验证 11"声明）；已更正——① `pocket-xr/pocket-xr` 许可证实为 GPL-3.0（原三处误记 MPL-2.0，含正文、许可证表、来源表）；② `waytzhang/tidal-loom` 仓库与其 demo 均 404 且无改名线索，相关结论标注"未能核实"并移出移植候选；③ Road to VR 标题引述按原页补回 "of"，并在要点中注明其正文未提 SteamVR；④ Connect Dock 端口归属改注为 PICO 官方口径（见 `docs/DOCK_AND_DISPLAY_GUIDE.md`）而非 Ghost Howls 原文；⑤ 删除无任何出处/链接的 "WorldBuilder" 枚举与许可证表中残留的 "open?" 草稿痕迹。未发现手机号、住址、密码、凭据或用户身份/雇主信息。

---

## 可落地的点子（按价值排序，含做法与所需能力）

### 点子 1（S–M，最高优先级）：XR Blocks 离线/中国版模板 + 一个 AI 空间参赛成品

- **做法**：fork [`google/xrblocks`](https://github.com/google/xrblocks)（Apache-2.0），先在 PICO Browser M138 部署其 Basic/Ballpit/XR Emoji 样例做能力实测；把默认 Gemini 云后端替换为本地模型适配层（复用本仓库已验证的 sherpa-onnx、LiteRT-LM、HY-MT1.5-1.8B 栈），手势识别优先用 PICO 原生眼手输入 + xrblocks 手势事件，TFLite 自定义手势作为补充；把 `xb.context` 的语义树/Set-of-Mark 协议桥接到 `spacepro` MCP（新增 `spacepro xr context` 一类工具），让 Claude Code 等 Agent 能"看见"头显场景。成品选题建议"空间 AI 翻译剧场"或"指着物体学词"（与 HoloVoice/SpatialLingo 结合）。
- **所需能力**：TypeScript/three.js/WebXR、WebGL 与 WASM/TFLite、adb/pico-cli 真机调试、MCP 服务开发、本地模型部署。
- **收益/赛事**：直接对标全球赛 *Best Use of Frontier Models* 与 *Best Use of Agentic Workflow*（各 $1,500）；Apache-2.0 可商用；可作为 Vibe Lab 模板类应用。

### 点子 2（S，每个 1–3 天）：三个 MIT WebXR 精品的"Space Pro 一键移植包"

- **做法**：第一批选 [`a-painter`](https://github.com/aframevr/a-painter)（空间绘画）、[`moonrider`](https://github.com/supermedium/moonrider)（音乐节奏，反哺 Neon Coaster）、[`konterball`](https://github.com/madebywild/konterball) 或 [`voyager-simulator`](https://github.com/PillCrew/voyager-simulator)（射击/双人）。流程：拉取→升级 A-Frame/three 到兼容 M138 的版本→静态构建纳入 `pico-space-pro-kit` 的 `scripts/serve-webxr-demo.sh` 体系→用 `pico-cli` 拉起→按 `tools/spatial-lint` 30 条与本报告第 6 节许可清单过一遍→补中文 UI、gaze+pinch 与手部手势映射、1080p 录屏素材→通过 Vibe Lab/浏览器直达发布。**逐仓核对 assets 许可证**（尤其 Moonrider 音乐）。
- **所需能力**：前端构建、A-Frame/three.js、WebXR 输入事件、基础 UI 本地化、录屏验收。
- **收益/赛事**：冲击全球赛 *Best XR App Port*（$1,500 专项）与 *Most Viral on Social*；中国赛 12-19 前可提交"成熟开源项目重大空间化适配"（规则允许既有项目赛期内重大升级参评，需写明迭代内容）；快速积累商店评价与演示素材。

### 点子 3（M）：把 Swan Lake XR 抽成 `godot-pico-template` 并做一个原创短体验

- **做法**：以 [`AgileLens/swan-lake-xr`](https://github.com/AgileLens/swan-lake-xr)（MIT）为参照，在本仓库 `examples/` 下新增 Godot 4.7 + `godot_openxr_vendors` 5.1 的最小可构建模板（含 `build.sh pico`、手 mesh/控制器切换、性能总督、FPS HUD、无头 macOS 打包说明），并写一份 Space Pro 真机复现文档（版本、SDK、16KB 对齐、常见坑）。然后用模板实现 `docs/SPATIAL_GAME_STUDIES.md` 的七个短局之一（推荐"回声花园"——听一句再回奏，与 HoloVoice 音频能力协同）。
- **所需能力**：Godot 4/GDScript、OpenXR、Android 导出与签名、性能 profiling、程序化资产（Blender/Python）。
- **收益/赛事**：中国赛三大赛道含 OpenXR 赛道且"开源可二次开发额外加分"；模板本身可作为开源贡献引流；Swan Lake 的性能总督是冲 30 分钟无崩溃门槛的现成答案。

### 点子 4（M）：开放 3DGS "走进照片" MR 展厅 + 采集闭环 Demo

- **做法**：用 [`sparkjsdev/spark`](https://github.com/sparkjsdev/spark) 或 [`GaussianSplats3D`](https://github.com/mkkellogg/GaussianSplats3D)（均 MIT，WebGL2）做 Space Pro MR 查看器，支持 `.splat`/`.spz` 加载、真实房间锚定、 gaze 选择与捏合缩放/旋转；用 [`supersplat`](https://github.com/playcanvas/supersplat) 做桌面端裁剪压缩；输入端接本仓库已有的 SpatialMP4+dToF 采集蓝图或公开授权场景；做 3 个 15 秒"走进场景"录屏。
- **所需能力**：three.js/WebGL2、3DGS 格式（.ply/.splat/.spz）、MR 锚定与透视合成、移动端 GPU 预算、内容采集与授权。
- **收益/赛事**：传播力最强（社媒专项）、契合 PICO TV 4DGS 方向与平台叙事；可作为 NetSight/空间媒体的演示内核。

### 点子 5（M）：自建 Hubs 多人"PICO 开发者客厅"

- **做法**：在自有 VPS 或家庭 Mac 用 [Hubs Community Edition](https://github.com/Hubs-Foundation/hubs-cloud/tree/master/community-edition) 部署实例，定制一个含 PICO Space Pro 元素（Cloud Crystal 风格、赛事海报、三个演示入口）的房间；Space Pro 浏览器直达，麦克风接 HoloVoice 实时字幕；赛事期间作为线上评审/社区聚会空间。若要轻量可控，改用 `networked-aframe` + 自建信令做最小房间。
- **所需能力**：Node/Docker 运维、WebRTC/信令、A-Frame 场景编辑、TLS/域名、音频链路。
- **合规**：Hubs 为 MPL-2.0，自托管与定制自用无分发问题；若把修改后的客户端打包分发需履行 MPL 源码公开义务。

### 点子 6（M）：拆 North Star / SpatialLingo 的系统，升级 Neon Coaster 与 HoloVoice

- **做法**：(a) 为 Neon Coaster 增加 North Star 式四档舒适度设置（Calm 档默认弱化相机运动）、昼夜/环境 Profile、节拍量化的道路与灯光（参考 Moonrider 谱面），并用 three.js 重写参数化水面/光效；引入 three-live-cli 的 agent gym 思路做"关卡可通关性"自动试玩。(b) 为 HoloVoice 增加 SpatialLingo 式"空间物体指认→双语词条/例句"模式：gaze+pinch 选中透视场景中的物体（先用手动标注/AR 锚点，后续接空间网格/识别），触发本地翻译与发音。
- **所需能力**：WebXR 游戏设计、着色器、晕动防护、音频/翻译管线、交互设计评审。
- **收益**：直接提升现有四个自有项目的获奖完成度（见 `docs/CONTESTS_AND_AWARDS.md` 的 100 分 rubric）。

### 点子 7（S）：把 three-live-cli/MCP 接入 `spacepro` CLI 与 MCP 服务

- **做法**：在 `pico-space-pro-kit` 增加 `spacepro scene validate|render|gym` 子命令封装 `npx three-live-cli`（或固定版本依赖），输出接触表 PNG、frustum/重叠 JSON 遥测，并把 `three_live_*` MCP 工具注册进 `spacepro mcp serve` 的工具集（或文档化并存）；在 CI 中对 `examples/` 与参赛作品的场景做无头校验。
- **所需能力**：Go CLI 封装、MCP 协议、Node 工具链、CI。
- **收益**：强化"Agent-First"差异化与 *Best Agentic Workflow* 叙事；几乎无许可证风险（Apache-2.0）。

### 点子 8（L）：Open Brush 最新上游的 PICO Space Pro 正式移植

- **做法**：基于 [`icosa-foundation/open-brush`](https://github.com/icosa-foundation/open-brush)（Apache-2.0，活跃）+ PICO Unity SDK 6.3.2 做正式移植：替换/适配 PICO 输入与眼手、验证 OpenXR 手部、满足 arm64-v8a/16KB ELF/R1001 图标与海报规范、接入 Vibe Lab 或 PICO Store；与现有 [`bigeyex/openqybrush`](https://github.com/bigeyex/openqybrush) 社区版形成"上游同步+Space Pro 优化"的差异化。
- **所需能力**：Unity 大型工程、Git LFS、PICO SDK、原生构建与性能、商店合规、社区运营。
- **收益**：品类已被商店验证（写意画笔），Apache-2.0 可商业；适合作为团队级旗舰与长期收入项目；可先以点子 2 的 a-painter 轻量版占位。

### 点子 9（S/M）：PICO 遥操/设备桥接生态集成进 NetSight 与 kit

- **做法**：评估 [`BotRunner64/pico-bridge`](https://github.com/BotRunner64/pico-bridge)（Apache-2.0）的手部/相机流协议与 [`sandraschi/teleoperator-mcp`](https://github.com/sandraschi/teleoperator-mcp)（MIT）的 MCP 网关，在 NetSight MR 中增加"XR 输入→ROS/DDS/MCP"适配器，与本仓库已收录的 XRoboToolkit、lerobot、sherpa-onnx 串成"头显眼手→机器人/Agent"链路；同时把 [`DisplayXR/displayxr-runtime`](https://github.com/DisplayXR/displayxr-runtime) 作为多 3D 显示器方向观察。
- **所需能力**：网络协议、ROS/DDS 基础、OpenXR 输入、MCP。
- **收益**：强化 NetSight"多协议 MR 控制"定位与具身智能故事，适合比赛的技术深度分。

### 点子 10（S，持续）：把 visionOS 开源示例转化为 spatial-lint 规则与 UI/UX 评审清单

- **做法**：组织多 Agent 对第 4 节表格中的 MIT 仓库做逐仓 Review（交互时序、手势反馈、锚定、坐标转换、材质/光照、舒适度），产出可执行规则（如"眼动悬停超过 800ms 才触发""捏合必须有 1 帧视觉+触觉反馈""跨场景坐标必须经统一锚点转换"），写入 `tools/spatial-lint` 规则与一份 `docs/research/claude-sweep/` 下的评审清单；对自有七个 App 跑一轮 UI/UX/交互逻辑评审并推翻重做不合格处。
- **所需能力**：空间交互设计、RealityKit 阅读能力（只需读模式不需编译）、静态规则编写。
- **收益**：直接回应用户"各种软件都要做好多角度 Review 和 UIUX、交互逻辑评审，有问题及时推翻重构"的要求；提升全部参赛作品的评审分数。

---

## 对现有项目的启示

- **pico-space-pro-kit CLI / MCP（`spacepro`）**：
  1. 新增 `spacepro xr webxr-probe`：部署 [`immersive-web/webxr-samples`](https://github.com/immersive-web/webxr-samples) 特性页并通过 `pico-cli` 拉起，自动/半自动记录 Space Pro 对 hand input、`transient-pointer`、depth-sensing、anchors、hit-test、WebGPU、DOM overlay 的支持矩阵，把 `SPATIAL_DEV_ROUTES.md` 的"待 OTA/未列出"变成带日期的实测表。
  2. 集成点子 7 的 three-live-cli/MCP 场景校验；`spatial-lint` 增加"移植合规"维度：扫描依赖许可证（MIT/Apache/MPL/GPL/NC/无 LICENSE）、资产许可、16KB 对齐与 R1001（已有规则可复用）。
  3. `scripts/verify-all-repos.sh` 可把本报告推荐的移植样板（xrblocks 模板、godot-template、三个 WebXR 小包）纳入验收矩阵；README 的生态图可新增"Upstream port candidates"一层。
- **GazeDrop XR**：[`google/xrblocks`](https://github.com/google/xrblocks) 的 `xb.context`（语义树+可见物体状态+Set-of-Mark）是"Agent Context Capsules"的成熟协议参照——建议把胶囊从"文件/上下文投递"扩展为"空间场景快照+语义描述"，让对端 Agent 收到的不只是文件，还有头显所见场景的结构化上下文；多人/房间式投递可评估 networked-aframe/Hubs 的同步模型作为点对点隧道之外的补充。
- **HoloVoice XR**：(a) 字幕面板可采用 xrblocks 的空间 UI flex 卡片范式并验证其在 PICO WebXR/WebSpatial 下的渲染；(b) Avatar/口型/全身表达参考 SystemAnimator 的 MediaPipe+VRM+52 blendshape 管线（**CC BY-NC-SA，只参考不拷码**），用 Apache-2.0 MediaPipe 自行实现；(c) 产品形态向 [`Unity-SpatialLingo`](https://github.com/oculus-samples/Unity-SpatialLingo) 的"空间物体语言学习"延伸，与离线双语字幕形成"翻译+学词"闭环。
- **NetSight MR**：3D 设备面板可借鉴 [`sceneview`](https://github.com/sceneview/sceneview) 的 Compose+Filament 声明式场景；设备/机器人控制可吸收 [`pico-bridge`](https://github.com/BotRunner64/pico-bridge)（Apache-2.0）的流协议与 [`teleoperator-mcp`](https://github.com/sandraschi/teleoperator-mcp) 的 MCP 网关模式；增加 OpenXR runtime/扩展与局域网 XR 设备（WiVRn/ALVR/PICO）探测，巩固"Kiroshi LAN Scanner & Multi-Protocol MR Control"定位。
- **Neon Coaster XR**：[`moonrider`](https://github.com/supermedium/moonrider) 是最直接的可移植/可拆解对标（音乐道路、谱面、节拍）；[`Unity-NorthStar`](https://github.com/oculus-samples/Unity-NorthStar) 的四档舒适度与昼夜系统、[`swan-lake-xr`](https://github.com/AgileLens/swan-lake-xr) 的性能总督与 MultiMesh/反射降级，应直接转化为 Neon Coaster 的设置项与帧率保障；用 three-live gym 做赛道可通关性自动测试；[`CadenzaVR/cadenza`](https://github.com/CadenzaVR/cadenza)（AGPL）仅作节奏玩法参考。
- **Persona / Buffin / OpenLark 客户端**：OpenLark 的 Kotlin Spatial Compose 路线与 [`android/xr-samples`](https://github.com/android/xr-samples) 的 Spatial Panels/Orbiters/Environments 范式一一对应，可据此补多窗/Orbiter/环境切换的交互细节；[`android/xr-unity-samples`](https://github.com/android/xr-unity-samples) 的 Gemini 模块（相机取帧→STT→LLM→TTS）是"AI 助手在 XR"的完整管线参考，但云端后端与本仓库离线/脱敏原则冲突，应替换为本地模型与 `olk` 本地 Open Lark 数据通道；Persona/Buffin 若考虑跨引擎，可评估 Godot 模板与 Viro（待验证 PICO 支持）；所有外部截图/演示继续执行赛事文档中的脱敏边界。
- **空间小游戏矩阵**：短期用点子 2 的 MIT 移植包快速铺量（绘画、节奏、双人球戏、太空射击），中期用点子 3 的 Godot 模板实现 `SPATIAL_GAME_STUDIES.md` 的原创七局；每个游戏统一接入：眼动+捏合默认交互、舒适度档位、性能总督、30 分钟稳定性、中文与公共 domain 音乐、开源仓库与一键构建 README（赛事开源加分项）。

---

## 待验证

1. **PICO Chromium M138 对 xrblocks 的实际兼容性**：其要求 Chrome 136+，版本满足，但 WebXR 手势、TFLite 手势模型后端、深度/场景理解模块在 PICO 运行时的可用性必须真机逐样例验证（本仓库基线称 depth-sensing 未列入官方模块、WebXR 会话无 WebGPU、`transient-pointer` 待 OTA）。
2. **three-live 的 Android 原生路径**（Filament + Jetpack XR SceneCore）能否在 PICO OS 6（PICO 自有 runtime）上运行；预计 Web/CLI 路径可用、原生路径需适配，未找到公开的 PICO 运行 Jetpack XR 的来源。
3. **android/xr-samples 与 android/xr-unity-samples 在 Space Pro 的安装运行**：Jetpack XR/Android XR OpenXR 包与 PICO OpenXR runtime 的扩展交集未知；`xr-unity-samples` 无 LICENSE，仅可学习。
4. **Godot 4.7.1 + godot_openxr_vendors 5.1 + Swan Lake APK 在 B3110/SM8850P 零售机的实测帧率、手追踪与发热**：该仓库仅 1★、作者为纽约设计工作室 Agile Lens，README 声称针对 Swan 构建并提供 pico 构建脚本，但本调研未在真机复验；其"公共 domain 录音"需按 CREDITS.md 逐条核对。
5. **老 A-Frame 项目（a-painter/moonrider/konterball 等）在 Chromium M138 的兼容性**：A-Frame 版本与 WebXR API 变迁可能需要升级组件；Moonrider 等仓库的音乐/资产许可证需逐文件确认。
6. **Hubs 在 PICO Browser 的 WebXR 会话、麦克风、性能与自托管 Community Edition 的资源需求**；MPL-2.0 分发义务的具体边界。
7. **ViroReact/viro 对 PICO 设备的支持状态**：未找到公开明确说明，需查其文档/issue 或做最小 APK 验证。
8. **PICO 官方 Spatial SDK 样例与 `Unity-Spatial-Samples-ForProjectSwan` 的许可证条款**（GitHub 识别为 NOASSERTION/无 LICENSE）：能否 fork、商用、再分发需读仓库内条款或咨询 PICO 开发者支持。
9. **Reddit（r/PicoXR、r/WebXR 等）与 HN 的社区一手经验**：本次环境下 Reddit JSON 返回 403 反爬、HN Algolia 无 Space Pro 相关讨论（设备 12-02 才发布）；建议后续用 ego-browser 或登录态浏览器补采 `r/PicoXR` 的 Space Pro 实测帖与 Vibe Lab 开发者反馈。
10. **赛事时间与资格**：中国区提交 2026-12-19 截止、真机测期 12-04~12-18、决赛 12-26 北京；全球 Devpost 截止 2027-02-01、地域与 COI 限制以官网规则为准（见 [`docs/CONTESTS_AND_AWARDS.md`](https://github.com/Boulea7/pico-space-pro-kit/blob/main/docs/CONTESTS_AND_AWARDS.md) 与 [spaceprogram-cn.picoxr.com](https://spaceprogram-cn.picoxr.com/)、[pico-space-program.devpost.com](https://pico-space-program.devpost.com/)）；本报告的移植排期需按团队资格与合规核查调整。
11. **星标/许可证快照时效**：本报告 GitHub 元数据为 2026-12-04 API 快照，其中 google/xrblocks、google/three-live、swan-lake-xr 等均为极新仓库，星标与活跃度变化快；正式立项前应重新拉取元数据并核对最新 release。
