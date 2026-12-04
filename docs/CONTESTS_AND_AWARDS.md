# PICO OS 6 / PICO Space Pro 开发者竞赛、激励生态与满分获奖指南

> 核验截止时间：**2026-12-03**。  
> 本文档汇总围绕 **PICO Space Pro** 与 **PICO OS 6** 的公开开发者竞赛、**Vibe Lab** 创作者分发通道、**PICO Store Early Access / Developer Program** 激励体系，以及将本项目矩阵（`NetSight MR`、`HoloVoice XR`、`GazeDrop XR`、`Persona`、`Buffin`、`OpenLark`、`pico-space-pro-kit`）打磨至 100/100 获奖水准的工程与路演清单。  
> 所有赛程、奖金与资格条款均基于公开官方页面与规则说明整理；涉及具体报名、奖金发放与利益冲突认定，请以各赛事官网最新正式规则（Official Rules）为准。

---

## 一、2026–2027 PICO 空间计算竞赛与创作者激励总览

随着 PICO OS 6 与 PICO Space Pro 在 2026 年底正式发布，PICO 同步面向中国大陆与海外开发者推出双赛区 **PICO Space Program** 空间应用大赛，并以 **Vibe Lab** + **PICO Store Early Access** + **PICO Developer Program** 构成从原型孵化到商业化变现的完整阶梯：

| 通道 / 赛事 | 覆盖区域与主办/合作方 | 时间节点 | 奖金 / 资源池 | 核心技术栈与门槛 | 官方入口 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **PICO Space Program 2026 中国区开发者大赛** | 中国大陆（PICO 开发者社区主办） | 作品提交：`2026-11-25` – **`2026-12-19 09:00 UTC+8`**<br>Space Pro (Swan) 线下真机测期：**`12-04` – `12-18`**<br>初筛：`12-19` – `12-23` · 入围：`12-24`<br>线下决赛路演：**`2026-12-26`**（北京） | 总奖金池超 **¥462,400** + **6 台 PICO Space Pro 头显** + 官方生态推荐 | 三大技术赛道（PICO Spatial Kotlin / Unity Spatial / OpenXR）+ 跨赛道「最佳创意创作者」；1–4 人组队；**多窗口为基本要求**、须过 **30 分钟无崩溃运行**；**开源及可二次开发有额外加分**；Vibe Lab 提审须带前缀 `【PICO Space Program 参赛作品】` | [spaceprogram-cn.picoxr.com](https://spaceprogram-cn.picoxr.com/) · [开发者平台](https://developer-cn.picoxr.com/) |
| **Global: "Build with AI" — PICO Space Program** | 海外全球（**XR Bootcamp GmbH** 主办与执行；Pico Immersive Pte. Ltd. 及关联方为品牌与平台合作伙伴） | 报名与提交：`2026-11-18` – **`2027-02-01 12:00 PM PT`**<br>评审：`2027-02-01` – `02-15`<br>获奖公布：`~2027-02-25`<br>硅谷总决赛：2027 Q1（加州 San Jose，最多 20 组入围） | **$50,000 现金奖池**（覆盖 30+ 奖项，单项最高 $10,000 + 多项 AI/移植/社媒专项奖） | **无需实体头显**（官方 PICO Emulator + `pico-cli` 评审）；Android Track（Kotlin Spatial SDK）与 Unity Track（Unity/C# 等引擎） | [pico-space-program.devpost.com](https://pico-space-program.devpost.com/) |
| **PICO Vibe Lab 创作者通道** | 优先支持中国区等已开放区域（通过 `pico-release-cli-cn`；注意美国区暂未开放） | 长期开放，审核周期显著短于传统商店 | 极速上架曝光、社区发现、创作者成长激励及晋级 PICO Store 推荐通道 | 面向 AI / Vibe-coded 与轻量化创意空间应用；要求 `arm64-v8a` + 16 KB ELF 页对齐 + `PXRC-Package-R1001` 立体图标（`1024×1024` 内切圆背景 `alpha == 255` 零透明）+ `2560×1440` 宽幅/`1024×1024` 方形宣传海报 + `vibelab.yaml` | 详见 [`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md) |
| **PICO Store Early Access & Developer Program** | 全球 / 中国大陆双区（`developer.picoxr.com`） | 长期开放（旧版 PICO Lab 已下线，由 Early Access 承接） | Early Access 支持**付费买断、IAP 内购、商店搜索与编辑推荐**；Developer Program 为成熟 B2C/空间团队提供专项资金资助、样机借测、SDK 支持与宣发资源 | 须过 PXRC 三大支柱（资料/内容合规/功能稳定性）；付费或受版权保护应用强制接入 PICO Entitlement Check；商店分成按官方开发者分发协议执行（行业通行标准通常为开发者侧 70% 量级，以正式签约条款为准） | [developer.picoxr.com](https://developer.picoxr.com/) |

---

## 二、双赛区奖项细则与官方评分权重拆解

### 1. 中国区：PICO Space Program 2026 开发者大赛

#### 奖项设置（总价值 ¥462,400+）

| 奖项名称 | 赛道归属 | 名额 | 单组奖励 |
| :--- | :--- | :---: | :--- |
| **最佳 PICO Spatial 空间应用** | PICO Spatial（Kotlin Spatial SDK） | 2 组 | **¥60,000** + **PICO Space Pro × 1** |
| **最佳 Unity 空间应用** | Unity Spatial（PICO Unity SDK Spatial） | 2 组 | **¥20,000** + **PICO Space Pro × 1** |
| **最佳沉浸体验内容** | OpenXR（Unity / Unreal 全沉浸） | 2 组 | **¥20,000** + **PICO Space Pro × 1** |
| **优秀 PICO Spatial 空间应用** | PICO Spatial（官方生态重点推荐入围） | 5 组 | **¥10,000** |
| **最佳创意创作者** | 跨赛道（面向设计/产品/学生等非技术背景，路演评选） | 5 组 | **¥10,000** |

#### 官方六维 100 分评审体系

| 维度 | 权重 | 官方评审核心关注点 |
| :--- | :---: | :--- |
| **01. 创新** | **25 分** | 首要评估维度：以创新为核心的用户价值，是否有别于同类、巧妙利用空间计算特性打破平面常规。 |
| **02. 功能设计** | **25 分** | 核心功能实用性、可玩性与逻辑闭环完整度，是否切实解决真实场景痛点。 |
| **03. 界面视觉** | **15 分** | 空间 UI、Cloud Crystal 材质与美学精致度，是否符合 PICO Spatial 规范且长时间佩戴舒适无眩晕。 |
| **04. 交互体验** | **15 分** | 是否为真正的空间应用（多窗口、无边界空间、眼手/空间自然交互），反馈清晰且不打扰。 |
| **05. 完成度** | **10 分** | 工程实现稳定度、帧率流畅度、无崩无卡死，以及 AI 辅助开发的落地质量。 |
| **06. 路演表现** | **10 分** | 演示叙事清晰度、现场/视频实录感染力与问题解答表现。 |

> **中国区大赛关键硬门槛与加分项（公开规则要点）**：
> - **多窗口基本要求**：「多窗口是基本要求」——评委重点检验应用是否原生利用 Shared Space / `Subwindow` / 独立副窗布局，而非单块平板弹窗；
> - **30 分钟无崩溃稳定性红线**：参赛包体须通过连续 **30 分钟** 稳定运行考验，无闪退、无内存泄漏、无死锁；
> - **开源与可二次开发额外加分**：官方明确规定「开源、可被其他开发者二次开发会有额外加分」（模块化插件接口、清晰文档与 MIT/Apache 协议可直接拉开差距）；
> - **Vibe Lab 参赛前缀**：经 Vibe Lab 提交参赛的作品须在规定位置带前缀 **`【PICO Space Program 参赛作品】`**，并备齐 `1024×1024` 立体图标、`2560×1440` 宽幅海报与 `1024×1024` 方形海报；
> - **原创性与迭代规则**：鼓励全新创作；已有项目在赛期内完成**重大空间化升级**（或 PICO Store / Vibe Lab 既有应用完成显著优化迭代）并在提交说明中写明迭代内容后，仍可参评；已在其他赛事（含 PICO 商店年度评选）获奖的重复项目不予重复评选。

---

### 2. 海外全球："Build with AI" — PICO Space Program（Devpost）

#### 奖项设置（$50,000 总奖池）

| 赛道 / 类别 | 奖项结构 |
| :--- | :--- |
| **Android Track**（Kotlin + Android Studio + PICO Spatial SDK） | 1st：**$10,000** · Runner-Up：**$5,000** · 8× Honorable Mentions：**$1,000** |
| **Unity Track**（Unity / C# 或其他兼容引擎） | 1st：**$5,000** · Runner-Up：**$2,000** · 8× Honorable Mentions：**$1,000** |
| **Best Use of Frontier Models**（专项加分奖） | 1st：**$1,500** · Runner-Up：**$1,000** |
| **Best Use of Agentic Workflow**（专项加分奖） | 1st：**$1,500** · Runner-Up：**$1,000** |
| **Best Mobile App Port**（专项加分奖） | 1st：**$1,500** · Runner-Up：**$1,000** |
| **Best XR App Port**（专项加分奖） | 1st：**$1,500** · Runner-Up：**$1,000** |
| **Most Viral on Social**（社媒传播奖） | 4× **$500**（在 X / LinkedIn / Instagram / TikTok / YouTube 发布带 `#PICOSpaceProgram` 并标注 PICO 的公开展示帖） |

#### 两阶段评审与四维等权评分（4 × 25%）

1. **Stage 1（Viability Check 可运行性准入）**：
   - **GitHub 仓库**：公开或私有（私有库须添加 `@picospaceprogram-judge` 只读协作者），包含源码、资源、开源许可证与清晰的构建/运行指南；
   - **可安装构建（APK）**：作为 GitHub Release 附件或在整个评审期持续可访问的直链；
   - **演示视频（< 3 分钟）**：公开发布于 YouTube，必须展示应用在 PICO 平台或官方 PICO Emulator 上运行的**真实实录画面（明确禁止用纯 AI 生成概念视频冒充演示）**；
   - **文字说明**：阐述创意来源、目标赛道、所用 AI 编程代理与前沿模型（如 Claude Code / Codex / Cursor / Copilot）以及后续演进规划。
2. **Stage 2（专家评审，各占 25%）**：
   - **Innovation & Creativity（25%）**：概念独创性与空间特性（多窗口、透视、眼手输入、场景理解）的发挥深度；
   - **Spatial Experience Design（25%）**：空间用户旅程、直观导航、上手引导与非平面化交互契合度；
   - **Technical Implementation（25%）**：PICO 平台/Emulator 稳定性与性能、SDK 规范用法，以及 AI 工作流与 `pico-cli` 的工程运用；
   - **Polish & Presentation（25%）**：视觉一致性、声效克制、UI/UX 完成度与实录视频呈现力。

---

## 三、参赛资格、地域限制与公开利益冲突边界

在决定某个仓库或团队是否报名冲奖前，必须先核对以下公开规则边界（避免投入时间后因资格问题被取消评奖）：

| 核查维度 | 海外 Devpost 赛区公开规则 | 中国区大赛公开口径与通行规则 |
| :--- | :--- | :--- |
| **年龄与账号** | 须年满 **18 周岁**（且达到当地法定成年年龄）；须具备 Devpost、Discord 与 PICO Developer 账号。 | 面向开发者、学生、创业者及空间计算爱好者；1–4 人自由组队，由组长完成线上报名与 Vibe Lab/开发者账号绑定。 |
| **地域资格** | 合法居住于 **美国、加拿大（魁北克省除外）、欧盟/欧洲经济区（EU/EEA）、英国、瑞士、土耳其** 及规则列明的合格地区。非合格地区成员可加入团队协同开发，但**团队代表须符合地域资格，且现金奖励仅向合格成员发放**。 | 面向中国大陆及符合中国区开发者平台认证与收款/领奖要求的参赛团队（以官网正式规则为准）。 |
| **主办方 / 平台关联方员工限制（COI 必查）** | Devpost 官方规则**明确排除**与赛事主办、执行或平台合作直接相关的机构（包括主办方 **XR Bootcamp GmbH**、品牌/平台合作方 **Pico Immersive Pte. Ltd. / ByteDance 及其关联实体**）的**在职员工、代表、代理、评审团成员及其直系亲属/同住家庭成员**参与现金奖项角逐。 | 中国区大赛领奖流程涉及**实名身份证件核验与个人所得税代扣代缴**，且主办方保留完整的合规审查与最终解释权。凡与主办方或关联实体存在雇佣/关联关系的开发者，在报名任何带奖金/硬件奖品的赛道前，**必须先完成雇主利益冲突（COI）与外部参赛合规审批核查**，切勿未经核准直接以个人名义申领奖金。 |

> **员工利益冲突（COI）与合规提示**：若你或团队成员受雇于赛事主办方、平台方或其关联公司，请在报名**前**向所在机构的法务/合规渠道核实参赛与领奖资格；在不满足奖金资格或尚未获批前，请将参与范围严格限定在**非评奖开源贡献与公开技术展示**，并确保不涉及任何未公开业务资料或内部系统链接。

### 若存在关联方/雇主合规边界，推荐的合规参与方式

1. **开源工具与生态贡献（MIT 公共项目）**：以独立个人公开项目形态发布通用开发套件、Linter、OpenXR 探测脚本与空间 UX 样板，零内部信息、零专有代码。
2. **非评奖技术展示与 Vibe Lab 发布**：在符合个人及机构开源与外部发布政策的前提下，通过 Vibe Lab / GitHub Release 向社区公开体验版，不申领存在冲突的官方现金/硬件奖项。
3. **外部独立开发者复用**：将本文档中的 10 条满分准则与开源脚手架提供给符合资格的外部独立开发者或学生团队参考使用。

---

## 四、PICO Award Rubric：10 条 100/100 满分评审准则

将中国区六维 100 分体系、海外 Devpost 4×25% 体系、[`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md) 中的 `CE-001`–`CE-016` 设计反例及 `PXRC` 商店审核门槛统一抽象为以下 **10 条可执行验收标准**：

| # | 准则名称 | 对应双赛区权重 | 100/100 达标工程要求 | 自动化 / 人工验收方式 |
| :-: | :--- | :--- | :--- | :--- |
| **1** | **空间原生价值 + 多窗口底线** | CN 创新 25 分<br>Global 创新 25% | 必须提供在 2D 屏幕无法实现或明显逊色的价值，且满足中国区**「多窗口是基本要求」**红线：三维深度分层、真正的多窗口协同（`Subwindow` / 独立视频窗 / WebSpatial `initScene`）、`WorldAnchor` 实景锚定或低时延 VST 混合现实；绝不做「把平面手机页塞进单块悬浮框」。 | 对比测试：是否具备独立多窗协同？遮掉 3D/多窗/锚定后卖点是否坍塌？ |
| **2** | **完整闭环 + 零后端 Demo 模式** | CN 功能 25 分<br>Global 技术 25% | 主流程零死按钮，所有弹窗/面板满足 `CE-011` 闭环（打开 → 操作 → 反馈 → 取消/恢复）；**内置零后端离线 Demo/Sim 模式**，让无头显、无本地守护进程的评审在 PICO Emulator 上 **10 秒内**跑通完整高光体验。 | 冷启动离线演示：断网/无后端下 10 秒完成核心交互闭环。 |
| **3** | **Cloud Crystal 空间视觉与舒适度** | CN 视觉 15 分<br>Global 打磨 25% | 单层 Cloud Crystal 半透材质（WebSpatial 配 `baseplate_visibility: "hidden"` 与 `--xr-background-material: thin/translucent`）；杜绝多层不透明背板叠加（`CE-001`）与双标题栏争抢焦点（`CE-004`/`CE-012`）；正文 `>=17dp/px` Medium+、同心圆角、清晰视觉留白。 | 运行 `tools/spatial-lint` 零告警 + 实屏/Playwright 视觉复核。 |
| **4** | **空间人体工学与输入降级** | CN 交互 15 分<br>Global 空间 UX 25% | 交互热区 `>=60dp/px`，常规间距 `>=16dp/px`，高危/破坏性操作隔离 `>=24dp/px` 且加长按确认环；主导航收起至左侧窄竖栏（`<=3` 主视图）+ 底部单胶囊；**零悬停音效/弹窗骚扰**；平滑降级支持 **眼动捏合 → 裸手 → 6DoF 空间手柄 → 键鼠**。 | 核对布局尺寸 Token，测试纯眼手、手柄、鼠标三种操作路径。 |
| **5** | **PICO OS 6 包体、`R1001` 红线与视觉素材合规** | Global Stage-1 准入<br>Vibe Lab / PXRC | 仅打 `arm64-v8a`；全部原生 `.so` 满足 **16 KB ELF 页对齐（`p_align 0x4000`）**；**`PXRC-Package-R1001` 硬红线**：`1024×1024` 立体图标背景图层内切圆内必须 **100% 不透明（`alpha == 255`，零透明/半透明边缘）** 且无烘焙阴影/高光；备齐 Vibe Lab `2560×1440` 宽幅 + `1024×1024` 方形海报、`vibelab.yaml` 及 `pico.spatial.use_experimental_api=1`。 | `spacepro doctor/preflight` + `tools/spatial-lint` + `readelf -l` + `pico-cli app bundle verify`。 |
| **6** | **旗舰硬件亮点 + Emulator 友好** | CN 创新/视觉<br>Global 技术 25% | 善用 Space Pro 杀手级能力（`<10ms` VST、40 PPD 微字清晰度、Shared ↔ Full Space 切换、SpatialML/LiteRT NPU、6DoF 手柄/体感追踪器接口），同时对无传感器的 PICO Emulator 提供优雅降级模拟，不报错不黑屏。 | 真机验证 + Emulator/离线单测双绿。 |
| **7** | **30 分钟无崩稳定性与零泄露卫生** | CN 完成度 10 分<br>Global 技术 25% | 72–90 Hz 流畅渲染，通过 **30 分钟连续运行无崩溃/无泄漏（Soak Test）**，控制台零报错；离线单测、Lint、类型检查全绿；**严禁硬编码设备序列号、局域网/Tailscale IP、Token、API Key、内部链接或真实个人数据**。 | 30 分钟长测（`spacepro xr soak-test`）+ 硬件探针（`spacepro xr input-probe`）+ `./gradlew test lint assembleRelease` + `scripts/zero-leak-audit.sh`。 |
| **8** | **克制的空间音频与触觉反馈** | CN 交互 15 分<br>Global 打磨 25% | 声音与手柄震动仅在**明确锁定、提交或执行动作瞬时**触发（绝不在随意注视/扫视悬停时响或震）；提供全局静音开关；绝不劫持头显 `STREAM_MUSIC`；表单绝不 `autoFocus` 强弹虚拟键盘。 | 扫视 10 秒静音检查 + `dumpsys audio` 核查 `Muted: false`。 |
| **9** | **开源可二次开发 + 可复现 AI / `pico-cli` 叙事** | CN 开源额外加分<br>Global 专项奖 | 公开 MIT/Apache 源码并提供**可扩展插件/适配器架构**（直击中国区「开源、可被其他开发者二次开发有额外加分」）；README 提供一条命令构建/运行、Mermaid 架构图，并如实记录 AI Agent + `pico-cli` 工作流，同步冲击 *Best Agentic Workflow* / *Best Frontier Models*。 | 全新目录按 README 单步复现 + 核验插件扩展示例文档。 |
| **10** | **3 分钟内真实实录 Demo 与交付物** | CN 路演 10 分<br>Global 打磨 25% | 录制 **< 3 分钟真实运行画面**（实机投屏或 Emulator 录屏，严禁 AI 概念片充数）：前 **15 秒直击痛点与空间奇观**，中段展示实时交互闭环与零后端复现，尾段亮出架构与真实性能指标；GitHub Release 附完整 APK 与校验和。 | 检查视频时长 `< 180s`、画质清晰、APK 链接免登录可下载。 |

---

## 五、七大核心项目的 100/100 冲奖定位与 v2 实战架构

| 项目 | 技术栈形态 | 最佳主攻赛道 / 专项奖 | 核心差异化亮点（冲击 95→100 分关键） | 赛前必查补强项 |
| :--- | :--- | :--- | :--- | :--- |
| **`NetSight MR`** | Native Kotlin Spatial Compose (`Stage` + AGSL Shader) + WebSpatial 2.0 + Go `netdeck-bridge` (`:9477`) | **CN**：最佳 PICO Spatial 应用<br>**Global**：Android Track + *Best Agentic Workflow* + *Most Viral on Social* | • **零假数据真实黑客视野（超越极客湾 `BV1KJkvzvEfP`）**：真实双向 mDNS + SSDP + ONVIF WS-Discovery + BSD ARP/OUI 局域网设备雷达，真实协议适配器覆盖 Home Assistant、Matter (`:5580`)、米家 `miIO` (`54321`)、LG/Samsung/Chromecast/AirPlay、macOS/DDC-CI、SSH/ADB/WoL；<br>• **多窗口 + Cyber Optics/Metro Frost 双主题**：AGSL 光学准星 + 动态贝塞尔连线拉出独立 `NetSightVideoStream` 实时视频副窗，高危控制配 `1.5s` 长按确认环，并内置 **1-Tap 回环自动配对**与 4 阶段真设备引导。 | • 验证实时 RTSP/ONVIF/桌面视频流与 6DoF 手柄射线锁定 + HyperSense 触觉反馈；<br>• 执行 30 分钟长测（`spacepro xr soak-test`）与 `R1001` 图标不透明核验。 |
| **`HoloVoice XR`** | 端侧 ARM64 `sherpa-onnx v2.0.3` + Go `holovoice-daemon` (`:9488`) + Kotlin Spatial Compose + WebSpatial 2.0 | **CN**：最佳 PICO Spatial 应用<br>**Global**：Android Track + *Best Use of Frontier Models* | • **100% 端侧纯离线 + 四级弹性算力**：采用修复 Snapdragon 8 Elite (`SM8850P`) Android 16 `SIGILL`（`#3490`）的 `sherpa-onnx-static-link-onnxruntime-2.0.3.aar`，端侧完整跑通 `ten-vad` + `x-asr-480ms` + `SenseVoiceSmall` + `3dspeaker CAM++` (192 维声纹) + GMS-Free `HY-MT1.5-1.8B` 实时双语翻译，无缝联动 Mac 算力、免安装手机伴侣麦 (`/companion` QR) 与云端实时；<br>• **胸上颅骨锚定防抖 + 独立转写副窗**：结合 `SpatialML` 人脸/嘴部 `jawOpen` ↔ VAD 锁定与 One-Euro 滤波（附 Gaze-Pin `WorldAnchor` / 环形座位图兜底），配独立 `HoloVoiceTranscriptWindow` 满足多窗口底线。 | • 提前通过 `push-offline-models.sh` 将离线模型推至头显内部 UFS 并完成 `>=2.5s` 佩戴者 `"ME"` 声纹注册；<br>• 确认 `FOREGROUND_SERVICE_MICROPHONE` 与 `RECORD_AUDIO`/`CAMERA` 运行时授权完整闭环。 |
| **`GazeDrop XR`** | Native Kotlin Spatial Compose (`dev.gazedrop.xr`) + WebSpatial 2.0 + Go `gazedropd` (`:9499`) + `gazedrop mcp` | **CN**：最佳 PICO Spatial 应用<br>**Global**：Android Track + *Best Agentic Workflow* + *Most Viral on Social* | • **Agent 上下文接力「眼神互传」+ OptiScan 万物扫描**：1.0s 对视锁定触发 **X25519 ECDH** 握手并同屏显示 **4 符号赛博印记**（`◈ ⬡ △ ⌘`），捏合投送局域网高速文件/截图或脱敏 `.agctx.json` AI Agent 上下文胶囊，接收端浮出 **`+40dp Z` 全息同意门禁**，经明确批准后直派对方 Claude Code / Codex / Antigravity；<br>• **光鉴现实物体扫描 + 独立胶囊副窗**：一键扫描视野物体/屏幕/QR 生成赛博风格档案卡，配独立 `GazeDropCapsuleWindow` 多窗对比 Diff 与文件。 | • 验收 `PXRC-Package-R1001` 三层立体图标、`vibelab.yaml`、双设备真实 X25519 印记一致与批准派发回执；<br>• 验证 6DoF 手柄触发锁定/扫描与 Y/B 返回拦截。 |
| **`Persona`** | Kotlin Spatial Compose 6.3.4 + WebSpatial React 2.0 + `persona-hub` (`:18660/:18662`) | **CN**：最佳 / 优秀 PICO Spatial 应用<br>**Global**：*Best Mobile App Port* + *Best Agentic Workflow* | • **零手动配对墙的真实多 Agent 驾驶舱**：通过 `scripts/spacepro-auto-pair.sh` 与回环探针自动发现并接入 Mac 真实运行中的 Claude Code / Codex / Antigravity / Herdr / Orca 会话，搭载 3D 实时语音球（`AudioRecord` + 实时波形）、独立拆窗远程桌面与底部 "Needs You" 审批胶囊；<br>• **防误操作标杆设计**：Approve 与 Reject 强制 `>=24dp` 安全间距，完整简体中文默认 i18n，零 `autoFocus` 键盘突袭。 | • 验收戴机 5 秒内自动出现真实运行 Agent 与 `+ 新建会话` 快捷入口；<br>• 公开截图/视频务必仅展示脱敏测试仓库，严禁暴露真实个人对话与密钥。 |
| **`Buffin`** | Kotlin Spatial Compose 6.3.4 (`BuffinTopologyVolume` 3D 拓扑体) + E2EE Inner-TLS-1.3 + `buffin` (`:19514`) | **CN**：最佳 / 优秀 PICO Spatial 应用<br>**Global**：Android Track + *Best Mobile App Port* | • **端到端加密（E2EE）空间 Agent 编排工作台**：原生 Android `Conscrypt/BoringSSL` 内层 TLS-1.3 载体 + `AndroidKeyStore` 密钥库，`scripts/spacepro-auto-pair.sh` 静默配对同步真实本机 Agent 会话，配合可捏合交互的 3D `BuffinTopologyVolume` 拓扑雕塑与独立 `BuffinDiffWindow` 代码审阅副窗；<br>• **多语言与工程规范严密**：严格遵守中英本地化分离（`locales/zh-Hans/` + `values-zh-rCN/`）与 `CE-001`–`CE-016` 规范。 | • 验收 3D 拓扑节点捏合聚焦主窗与打开独立 Diff 副窗；<br>• 通过 `check-cjk` / `check-comments` / `spatial-lint` 全绿门禁。 |
| **`OpenLark`** | Native Kotlin Spatial Compose (`:3333/:8081`) + Cookie 真实鉴权 + `:3399` Spatial Effects Bus (`olk` CLI/MCP/SDK) | **Global**：*Best Mobile App Port* / Vibe Lab 展示<br>*（注：提交任何外部赛事前须独立完成雇主 COI 与品牌/接口合规核查）* | • **1:1 真实主线功能 + Agent 空间特效总线**：基于 `AndroidKeyStore` 加密 CookieJar 与 WebView 共享真实登录态，支持多账户槽位、独立可复用 Thread/Doc 拆窗、会议视图可选联动 `HoloVoice XR` 字幕，以及经 `olk` CLI/MCP 驱动的 3D 简报、聚光灯与悬浮审批特效。 | • **强制脱敏边界**：所有面向外部的公开 PR 截图与演示视频必须严密脱敏或使用独立测试账号，绝不泄露真实办公消息、Cookie、Token 或内部域名。 |
| **`pico-space-pro-kit`** | 静态 Go Super-CLI (`spacepro`) + 完整 stdio MCP + `spacepro-sshd` (`tcpip-forward`) + `tools/spatial-lint` + 全量实战手册与 Agent Skills | **官方工具链增值层（Value-Add Layer）**（叠加在 `@picoxr/pico-cli@1.0.0` 与 `Pico-Developer/PICO-Intelligent-Plugins` 之上，赋能全生态） | • **从开箱到满分提审的一站式底座**：补齐防 `UsbFfs` 覆盖的无线 `tailcat` 回环桥接、`spacepro mac audio-guard` 零轮询护麦守护、`spacepro offline` 纯离线探针/多包侧载、`spacepro xr {scene-inspect,a11y-audit,capture-shot,capture-video,input-probe,soak-test}` 与 30 条 `spatial-lint` 自动规则（含 `R1001`、`16KB ELF`、`SP-ANDROID-003/004`、`SP-WEBSPATIAL-001`）；<br>• **零门槛 Agent 赋能**：内置 `skills/spacepro/` 与 `skills/spacepro-zero-to-hero/`，非技术用户的 AI Agent 读完即可全自动配置。 | • 在各应用 README 与 PR 中引用 `spacepro doctor`、`spacepro xr soak-test`、`spatial-lint` 与 `zero-leak-audit.sh` 实测结果，拉升工程完成度与开源可复用加分。 |

---

## 六、提审前 48 小时冲刺与 Demo 录屏模板

### 1. 交付物自检清单

- [ ] **二进制与 `R1001` 硬红线**：`arm64-v8a` 单架构、全 `.so` 满足 16 KB ELF 页对齐（`p_align 0x4000`）；`PXRC-Package-R1001` 立体图标背景层内切圆内 **100% 不透明（`alpha == 255`，零半透明边缘，无烘焙阴影/高光）**。
- [ ] **Vibe Lab 视觉素材与命名**：备齐 `1024×1024` 立体图标、`2560×1440` 宽幅宣传海报、`1024×1024` 方形海报；中国区参赛提审带前缀 **`【PICO Space Program 参赛作品】`**，`vibelab.yaml` 字段无占位符残留。
- [ ] **多窗口与 30 分钟长测**：验证真正的多窗口侧向协同（`Subwindow` / `initScene`），并完成至少 **30 分钟无崩溃** 连续稳定性巡检（Soak Test）。
- [ ] **离线可复现与开源加分**：干净克隆仓库后按 README 一条命令可跑通单元测试与本地预览，Demo 模式零密钥立即可用，开源许可证与二次开发扩展接口文档齐备。
- [ ] **零泄露与 COI 合规终检**：在每个仓库运行零泄露扫描（如 `scripts/zero-leak-audit.sh`），确认无设备序列号、无 RFC1918 / Tailscale IP、无 API Key / Token、无内部域链接、无未脱敏截图；若涉及平台/主办方关联方雇员身份，已完成书面 COI 合规确认。
- [ ] **权限与仓库可见性**：Devpost 私有仓库已邀请 `@picospaceprogram-judge`（公开 MIT 仓库可直接验证）；GitHub Release 已上传对应 Debug/Release APK 与 SHA-256 校验值。

### 2. 高分 2 分 45 秒真实实录 Demo 节奏模板

| 时间段 | 内容目标 | 拍摄与表达要点 |
| :---: | :--- | :--- |
| **`0:00 – 0:15`** | **15 秒空间奇观钩子** | 不念自我介绍，直接切入真实头显/Emulator 画面，一眼展示「为什么这只能做在空间计算里」（例如：注视设备拉出贝塞尔实时屏、发言人头下浮现实时双语字幕、3D 雕塑随工作流呼吸变化）。 |
| **`0:15 – 0:40`** | **痛点对比与价值主张** | 1 句话交代传统 2D 屏幕痛点 + 本应用如何利用 PICO Space Pro（`<10ms` VST / 40 PPD / 多窗体 / 自然眼手）根治。 |
| **`0:40 – 1:45`** | **完整端到端交互闭环** | 连续展示核心主流程（含零后端 Demo 启动、主操作、高危确认或模式切换、取消/恢复闭环），体现 `>=60dp` 舒展布局、Cloud Crystal 透视质感与零卡顿帧率。 |
| **`1:45 – 2:20`** | **架构与 AI / `pico-cli` 工作流** | 用 1 张清晰架构图展示 SDK（Spatial Compose / WebSpatial / OpenXR / SpatialML）与 AI Agent + `pico-cli` + `spatial-lint` 自动化协作，直击技术与专项奖得分点。 |
| **`2:20 – 2:45`** | **真机/模拟器复现与展望** | 展示 1 条命令复现体验、开源地址与下一阶段硬件特性（Space Controller 6DoF / Motion Tracker / NPU）路线图，干脆收尾。 |

---

## 参考延伸阅读

- 上架流程、Vibe Lab CLI、16 KB 对齐与 `CE-001`–`CE-016` 设计规范：[`docs/DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md)
- 全栈开发路线（Unity / Kotlin Spatial Compose / WebSpatial 2.0 / Native OpenXR）：[`docs/SPATIAL_DEV_ROUTES.md`](SPATIAL_DEV_ROUTES.md)
- 空间手柄与体感追踪器开发指南（硬件到货适配）：[`docs/CONTROLLERS_AND_TRACKERS.md`](CONTROLLERS_AND_TRACKERS.md)
- PICO Space Pro 发布参数、媒体与官方仓库导航：[`docs/ECOSYSTEM_AND_REVIEWS.md`](ECOSYSTEM_AND_REVIEWS.md)
