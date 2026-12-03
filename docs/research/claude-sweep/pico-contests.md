# PICO 开发者比赛与激励深度调研：Space Program 一手规则核验、往届获奖谱系与参赛组合策略

> 调研日期：**2026-12-04**（北京时间）。本报告是 `docs/CONTESTS_AND_AWARDS.md`（核验截止 2026-12-03，已覆盖双赛区评分体系与满分准则）的**补充 sweep**：只补充本次实际抓取核验的官方页面/规则 PDF 新条款、2021–2026 往届赛事与获奖作品谱系、扶持/变现通道、相邻赛事，以及基于本机项目真实成熟度的参赛组合建议。评分权重、10 条满分准则、48 小时冲刺清单等内容不再重复，见 [`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md)。
>
> 证据分级：**【官方】** 赛事官网/规则 PDF/官方博客/官方 GitHub；**【媒体】** 媒体报道或行业访谈；**【社区/平台数据】** GitHub API、HN API 等可核验平台数据。所有关键事实附来源 URL；未能证实的条目统一放入「待验证」。

---

## 结论速览

1. **中国区 PICO Space Program 2026 正处在提交冲刺期，截止 2026-12-19 09:00（UTC+8），距今仅 15 天**；官方规则 PDF 明确**允许同一团队提交多份不同作品**，每份独立满足要求、按主技术栈分赛道评审，提交数量不直接决定获奖资格——这意味着我们可以用「2 个主攻 + 1–2 个梯队」的组合打法，而不是押注单一作品。【官方】[赛事官网](https://spaceprogram-cn.picoxr.com/) · [规则 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)
2. **今天（12 月 4 日，周五）正是北京/上海/广州字节工区线下真机调试预约的第一天**，开放日仅 12/4–12/18 的周五/六/日共 7 天、每天 3 个时段（每段 2 小时）、官网口径为每时段最多 3 组（三城同步开放，是否按城分别限额以预约系统为准）、先约先得。我们已有首批 PICO Space Pro，自有真机是相对绝大多数参赛者的结构性优势；预约通道主要服务无设备的协作方或学生团队。【官方】[赛事官网](https://spaceprogram-cn.picoxr.com/)
3. **中国区奖金池 ¥462,400+ 与奖项结构已被官网与规则 PDF 双重核验**：最佳 PICO Spatial（Kotlin Spatial SDK）2 组各 ¥60,000 + Space Pro；最佳 Unity Spatial 2 组各 ¥20,000 + 设备；最佳沉浸内容（Unity/Unreal OpenXR）2 组各 ¥20,000 + 设备；优秀 PICO Spatial 5 组各 ¥10,000；跨赛道最佳创意创作者 5 组各 ¥10,000（学生团队优先）。【官方】[赛事官网](https://spaceprogram-cn.picoxr.com/)
4. **规则 PDF 有若干此前文档未细化的硬条款**：所有作品必须关联 GitHub 仓库并填写**参赛版本 Commit ID**；私有库可配只读 Deploy Key，**不构成著作权转让、不强制开源**；提交素材精确规格为图标 JPG 1024×1024 ≤4MB、16:9 海报 2560×1440 与 1:1 海报 1024×1024 均 JPG ≤5MB、详情图至少 1 张 2560×1440 ≤5MB；6 条准入门槛含「连续运行 30 分钟无崩溃/卡死/数据丢失（短时体验可重复完整流程验证）」；获奖者**必须以真实信息注册 Vibe Lab 并发布作品**，否则 PICO 有权要求 15 个工作日内全额退还奖金；奖金由 PICO 依法代扣个税，**团队每位获奖者都需提供姓名与身份证号**；决赛交通住宿餐食自理。【官方】[规则 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)
5. **海外 "Build with AI" 赛区（Devpost，$50,000 / 32 个奖）法律主体与中国区完全不同**：由德国 **XR Bootcamp GmbH（波茨坦）作为唯一赞助商与主办方/奖金发放方**，Pico Immersive Pte. Ltd. 仅为品牌与软硬件合作伙伴、不参与评审与发奖；评委含 2 名 ByteDance 员工及 Unity、NVIDIA、AMD 代表与 Khronos 主席 Neil Trevett。资格地区为美/加（魁北克除外）/EU-EEA/英/瑞士/土耳其，**中国大陆不在合格地区**；中国境内团队可协作，但团队代表须符合资格且现金只发给合格成员。提交窗口 2026-11-18 至 **2027-02-01 12:00 PT**，评审 2/1–2/15，约 2/25 公布，Q1 硅谷 San Jose 决赛（最多 20 组，北美/欧洲入围者差旅有支持）。【媒体转述官方规则】[VR.org 2026-11-21](https://vr.org/articles/pico-space-program-build-with-ai-50000-kotlin-double-unity-2026) · [Auganix 2026-11-19](https://www.auganix.org/xr-news-pico-build-with-ai-competition/) · [Devpost](https://pico-space-program.devpost.com/)
6. **历史规律对选题极其有利**：PICO 历届大赛（2023 首届全球 Dev Jam 600+ 注册、100+ 提交；2023 中国区挑战赛）的获奖类型集中在五类——多人/社交游戏、MR 便签与手势魔法等「真空间交互」、无障碍（手语/听障）、AI 模拟与教育训练、开发者工具/组件库；**小团队（3–12 人、4–6 个月周期）完全可以拿冠军**（2023 中国冠军 PixelHack 出自 12 人左目互娱）。我们的 NetSight/GazeDrop/HoloVoice 正好落在「真 MR + 多窗口 + AI + 工具链」的获奖甜区。【官方/媒体】[PICO 全球获奖公告（Wayback 存档）](https://web.archive.org/web/20240419062955/https://www.picoxr.com/global/about/newsroom/dev-jam-award-announcement) · [93913 获奖名单 2023-12-06](https://www.93913.com/95349.html) · [VR 陀螺访谈 2024-01-09](https://mp.m.ofweek.com/ce/a656714294457)
7. **一个 48 小时内的紧急窗口**：第十一届金陀螺奖（VR 陀螺/游戏陀螺主办的 XR 行业年度评选，2026-11-03 启动，设 14 个 XR 细分奖项）**报名截止 2026-12-06**；PICO Space Pro 本身已参评硬件类，我们的作品可冲「年度最佳 VR/AR 新游」（Neon Coaster）、「年度最佳 XR 技术创新」「年度最佳 AI 3D 应用」等类目。时间极紧，需立即核查是否仍可补报或延期。【媒体】[VR 陀螺 2026-11-27 倒计时文](https://www.vrtuoluo.net/546549.html) · [启动文 2026-11-03](https://www.vrtuoluo.cn/546329.html)
8. **赛事节奏与行业背景决定了 2026–2027 是 PICO 开发者红利窗口**：PICO 2023 年底启动收缩、2024–2025 无大型开发者赛事与新品（上一代消费产品 PICO 4 Ultra 为 2024 年 8 月），2026 年 7 月李晓凯接棒业务负责人，12 月 2 日发布 Space Pro（¥15,999 起，双芯分体、264g、40 PPD），同期以 Space Program + Vibe Lab + PICO CLI/Vibe Coding 重建开发者生态。在官方急需标杆作品的窗口期参赛，曝光与扶持议价能力最强。【媒体】[每日经济新闻 2026-12-04 现场报道](http://www.nbd.com.cn/articles/2026-12-03/4667529.html)
9. **我们的参赛交付物成熟度高于多数参赛者**：四个 Boulea7 公开仓库（gazedrop-xr、holovoice-xr、neon-coaster-xr、netsight-mr）均有 GitHub remote、2026-12-03 仍在提交、且已有构建出的 APK；persona（nwverse/persona，公开、504 stars）与 buffin（buffin-ai/buffin，私有）也有 PICO 空间模块与 release/debug APK。距离 12/19 的主要差距不是「有没有作品」，而是**参赛材料包（Commit ID 锁定、R1001/素材规格、30 分钟 soak、<3 分钟真实实录视频、零后端 Demo 模式、开源许可证识别、COI 合规确认）**。【平台数据】GitHub API 核验于 2026-12-04
10. **赚钱不能只盯奖金**：赛事是「背书 + 流量 + 官方关系」的入口，真正的持续收入路径是 Vibe Lab 极速上架 → PICO Store Early Access 付费/IAP → 商店推荐与年度评选（规则明确 PICO 商店年度评选获奖作品不得用未迭代同版重复参赛，说明该评选真实存在且有含金量）；叠加金陀螺等行业奖、PICO 创投基金/投资圆桌通道（2023 届曾提供）、企业版/具身智能场景（PICO 官方称已服务 1.3 万家企业客户、2026 具身智能业务量同比约 10 倍）。【官方/媒体】[规则 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf) · [VRAR 2023 启动报道](https://www.vrarworld.cn/guoneizixun/3129.html) · [每经](http://www.nbd.com.cn/articles/2026-12-03/4667529.html)

---

## 详细发现

### 一、中国区 PICO Space Program 2026：官网与规则 PDF 一手核验

#### 1. 赛程（官网日程与规则 PDF 一致，官网信息更新）

| 节点 | 时间 | 形式与备注 | 来源 |
| :--- | :--- | :--- | :--- |
| 报名启动 | 2026-10-29 | 全线上；官方博客同日/次日上线 | [官网](https://spaceprogram-cn.picoxr.com/) · [官方博客](https://developer-cn.picoxr.com/blog/pico-space-program-CN-is-now-live/) |
| 开放作品提交 | 2026-11-25 09:00 | 提交通道开放 | 官网/[规则 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf) |
| 报名与提交截止 | **2026-12-19 09:00（UTC+8）** | 报名与提交同时关闭，最后一次有效提交锁定评审版本；截止后补正不得新增参评功能 | 规则 PDF 第 1、4–5 页 |
| 材料检查/预审 | 2026-12-19 起 | 不影响截止前更新 | 规则 PDF 第 1 页 |
| 评审/初筛 | 2026-12-19 – 12-23 | 线上 | 官网 |
| 决赛入围公布 | 2026-12-24 09:00 | 官网日程 | 官网 |
| 线下真机调试 | **2026-12-04 – 12-18，仅周五/六/日** | 北京/上海/广州字节办公室；每天 3 个时段、每段 2 小时、每时段最多 3 组（官网原文未写「每城」限额，放号与城市名额以预约系统为准）；线上预约、先约先得 | 官网 FAQ |
| 决赛路演暨颁奖 | **2026-12-26** | 线下一场，**北京大钟寺 F3 Lecture Room**；入围者交通/住宿/餐食自理 | 官网/规则 PDF 第 1 页 |

媒体报道（[VRAR 星球 2026-10-30](https://www.vrarworld.cn/xinwenrili/14150.html)）与官方口径一致，并补充「1–4 人自由组队、仅组长完成报名」「官方提供样例工程、Demo、文档、源码、教程与社群」。

#### 2. 赛道定义（规则 PDF 的精确口径，比官网卡片更细）

规则 PDF 把作品类型严格定义为四类，并要求**同一作品按主要技术栈与应用形态只选一条赛道，不得以相同内容跨赛道重复申领奖励；交叉时由主办方在正式评审前确认归属**：

- **Android 空间应用**：使用 **Android Spatial SDK（Kotlin）** 开发的 PICO 空间应用 → 对应「PICO Spatial 空间应用创作」赛道；
- **Unity 空间应用**：使用 PICO Unity SDK 的 **PICO Spatial 开发模式** → 「Unity 空间应用创作」；
- **Unity XR 应用**：使用 PICO Unity SDK 的 **OpenXR 或 PICO XR 开发模式** 的全沉浸式应用；
- **Unreal XR 应用**：PICO Unreal SDK / PICO Unreal Integration SDK / PICO Unreal OpenXR Plugin → 「沉浸内容创作」赛道。

规则特别澄清：空间应用（Shared Space App，运行于 PICO OS 6，2D/3D/现实融合、多应用排布）与沉浸式应用（Full Space App，独占空间）的区别**不能仅凭「是否含 3D」或「能否进 Full Space」判断**；沉浸内容赛道**不强制** Shared Space/多应用协同；而空间应用赛道的交互评分明确把「多窗口是基本要求」写入评分表。高级能力数量不直接决定分数，**AI 工具使用规模或模型品牌不单独得分**。【官方】[规则 PDF 第 2–3 页](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)

> 对我们的直接含义：四个 Kotlin Spatial Compose + WebSpatial 项目（NetSight/GazeDrop/HoloVoice/Persona/Buffin 的 PICO 模块）名正言顺进 **PICO Spatial 赛道**；Neon Coaster 是 Three.js/WebXR + 薄 Android 壳（`android/app` 仅依赖 androidx core/appcompat，未见 Spatial SDK 或 Unity/Unreal 依赖，见本机仓库 `neon-coaster-xr/android/app/build.gradle.kts` 与 [README](https://github.com/Boulea7/neon-coaster-xr)），**按规则字面不属于三条赛道的任一 SDK 形态**，能否以 WebXR 运行时作品参评需向官方社群确认（见「待验证」）。

#### 3. 提交材料与准入门槛（规则 PDF 原文要点）

**提交材料清单**（规则 PDF 第 4 页表格）：参赛信息（作品名、团队/联系人、赛道、技术栈、内容分类）；可体验版本（可安装运行包、依赖项、所需账号/测试条件、操作说明）；代码及版本（**GitHub 仓库地址 + Commit ID + 版本名/版本说明 + 构建维护说明**）；作品介绍（一句话简介、应用简介、内容标签、特性标签）；平台素材（图标、海报、至少一张详情页图，按 VibeLab 规范）；创作过程（如用 AI 工具，填写 AI IDE、主要模型与说明，可补充 PICO CLI 使用记录）；迭代证明（曾获奖/已发布作品须提供历史版本、获奖情况与差异说明）。

**VibeLab 素材规格（精确值）**：作品图标 JPG/JPEG、**1024×1024 px、单文件 ≤4MB**；宣传海报含 **16:9 的 2560×1440** 宽幅图与 **1:1 的 1024×1024** 方形图，均 JPG/JPEG、单文件 ≤5MB；详情页图至少 1 张，JPG/JPEG/PNG、16:9、2560×1440、≤5MB；详情页宣传视频选填。【官方】[规则 PDF 第 4 页](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)

> 注意区分两套图标规范：赛事/VibeLab 上传素材要求的是 **JPG 位图海报式图标**；而商店包体 `PXRC-Package-R1001` 要求的是 **1024×1024 分层立体 PNG、内切圆背景 alpha==255**（见 [`../DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md)）。两者都要备，不能互相替代。

**六条统一准入门槛**（任一不满足不进入正式评分，截止前可修改重提）：① 可正常安装、启动、退出，适用时可恢复运行；② 核心功能真实可用、能完成主要流程，不是静态画面或不可操作界面；③ **连续运行 30 分钟无崩溃、卡死或数据丢失**（短时体验可通过重复完整体验验证）；④ 无阻断主流程的严重问题；⑤ 无侵权内容、恶意代码或明显隐私风险；⑥ 材料齐全且私有库满足指定服务访问要求。【官方】[规则 PDF 第 5 页](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)

**仓库与版权口径**：所有项目须关联 GitHub 并提交 Commit ID；私有库按官方指引配置 **Deploy Key**（建议仅限该仓库只读），供指定服务读取参赛版本并完成 VibeLab 云打包；**提供仓库访问不构成向 PICO 转让软件著作权，也不自动要求公开源码**。规则同时写明「创作者可提交不同作品……提交数量不直接决定获奖资格或奖励金额」。【官方】[规则 PDF 第 1、4 页](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)

**获奖后的义务与风险（容易被忽略）**：

- 税费：PICO 依法代扣代缴个人所得税，需收集**每位**获奖开发者的姓名与身份证号码（多人团队人人都要）；
- 发布义务：得奖者须在 VibeLab（规则中注明「暂定名称，以正式上线名称为准」）以真实信息注册账号并发布获奖作品、保持可下载、配合标注展示；未按期注册/发布，或发布后擅自删除、下架、隐藏的，PICO 有权要求**收到退款通知起 15 个工作日内全额退还**，未发奖金可直接不发；
- 同一作品仅参与一次评审，不可重复获奖；
- 授权：入选后 PICO 及其关联公司有权在其软件平台与推广场景中免费、非独占、可转授权、全球范围使用/发布/展示/传播/复制/改编作品，期限至著作权保护期届满，PICO 尊重署名权；
- 保密：参赛者对知悉的 PICO 未公开技术/商业信息、未公开规则与评审过程负保密义务；
- 已在其他赛事获奖（**含 PICO 商店年度评选获奖作品**）的同一版本不得重复参评；在原作品上迭代/重大优化后可凭差异证明参评；已在 PICO 商店/VibeLab 发布或被 PICO 收录的作品同理。【官方】[规则 PDF 第 6–8 页](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)

#### 4. 评审体系与合作伙伴生态（官网实时核验）

六维 100 分与既有文档一致：创新 25（评审首要出发点）、功能设计 25、界面视觉 15、交互体验 15（明确「多窗口是基本要求」）、完成度 10（含「开源、可被其他开发者二次开发会有额外加分」）、路演表现 10。官网交互评分原文还要求考察「是否运用 3D 内容、空间交互、空间音频、MR 等空间特性，手柄/手势操作是否自然」。【官方】[赛事官网](https://spaceprogram-cn.picoxr.com/)

官网「合作伙伴」区（2026-12-04 抓取的页面结构与 logo alt 文本）：

- **超级合作伙伴**：[Tripo](https://www.tripo3d.ai/)（AI 3D 生成，与每经报道中 Space Pro 接入 Hyper 3D/Tripo AI 互证）、[AdventureX](https://adventurex.com/)、[JetBrains](https://www.jetbrains.com/)；
- **社区合作伙伴**：GDG（Google Developer Groups）、Solo、ADG、去探索、S创、PROPELLER、Way to aagi；
- **媒体伙伴**：VRPlay、ITknowledgezone。

这些伙伴是赛期技术支持、社群传播与潜在资源（如 JetBrains 工具授权、Tripo 3D 素材额度、GDG 城市社区路演）的可利用渠道；官网还直接链接了 8 个官方 Spatial SDK 样例仓库（WelcomeSpace、Animation、Physics、SpatialVideo、SpatialAudio、SpatialMesh、SpatialML、SpatialUI，均在 [Pico-Developer GitHub 组织](https://github.com/Pico-Developer)）与 [@picoxr/pico-cli npm 包](https://www.npmjs.com/package/@picoxr/pico-cli)，并标注已支持 Claude Code、OpenAI Codex、Cursor、Trae、GitHub Copilot 五类 AI 助手。【官方】[赛事官网](https://spaceprogram-cn.picoxr.com/)

> 备注：官网「立即报名/报名参赛/真机预约」按钮在静态 HTML 中是 JS 驱动（锚点与事件处理在 Next.js chunk 内），报名表单的具体跳转 URL 未能从静态页确认，需用浏览器实际点击核验（见待验证）。

### 二、海外 Global 赛区 "Build with AI"：主体、资格与时间线的补充核验

既有文档已整理奖项表与四维评分；本次通过两篇 2026 年 11 月下旬的媒体深度报道（均引用 Devpost 官方规则原文）补全以下关键事实：

- **主办/法律主体**：Devpost 规则写明 **XR Bootcamp GmbH（德国波茨坦）是赛事唯一赞助商（sole sponsor）与管理员**，奖金由 XR Bootcamp 发放；**Pico Immersive Pte. Ltd. 仅为品牌与硬件/软件合作伙伴，不是 Hackathon 的赞助商或管理员，不参与评审与奖金履行**。XR Bootcamp 自述为德国 XR 开发在线学院。【媒体】[VR.org 2026-11-21](https://vr.org/articles/pico-space-program-build-with-ai-50000-kotlin-double-unity-2026)
- **评委**：Devpost 评委页 2026-12-04 直接核验列出 **8 名评委**：2 名 ByteDance 员工（David Gene Oh，Global Developer Advocacy；Matt Belland，Senior Android Engineer），以及 Unity（Joe Gabriel，Sr. Technical Product Manager）、NVIDIA 兼 Khronos 主席 Neil Trevett（VP Developer Ecosystems at NVIDIA / Khronos President，OpenXR 标准核心人物）、AMD（John Canning，Director of Strategic Partnerships–M&E）代表，另有 World Labs（Ian Curtis，Product Design）、Keywords Studios（Melissa Brown，Global Client Partner）、The Trade Desk（Chris Banes，Senior Staff Software Engineer）各 1 人。2026-11-21 VR.org 报道时称 Devpost 列出 6 名评委（其点名的 2 名 ByteDance + Unity/NVIDIA/AMD + Neil Trevett 均在现名单内）。【官方】[Devpost 赛事页](https://pico-space-program.devpost.com/) · 【媒体】[VR.org 2026-11-21](https://vr.org/articles/pico-space-program-build-with-ai-50000-kotlin-double-unity-2026)
- **资格地区**：年满 18 岁且为美国、加拿大（魁北克省除外）、EU/EEA 成员国、英国、瑞士、土耳其的合法居民；**中国大陆被排除**；设置文档要求 Agent 在选择下载渠道时「Default to Global outside mainland China」。【媒体】[VR.org](https://vr.org/articles/pico-space-program-build-with-ai-50000-kotlin-double-unity-2026)
- **精确时间线**：2026-11-18 06:00 PT 开放注册；11-24 起 Live sessions；**2027-02-01 12:00 PT 注册/提交截止**；2/1–2/15 评审；约 2027-02-25 公布；San Jose 决赛在 2027 年 2 月（Devpost）/Q1（落地页），最多 20 组入围，北美与欧洲入围者提供差旅。【媒体】[VR.org](https://vr.org/articles/pico-space-program-build-with-ai-50000-kotlin-double-unity-2026)
- **提交数量与福利**：每名参赛者最多提交 **5 份实质不同的作品**；每份需 GitHub 仓库（About 区展示许可证，私有库加 `@picospaceprogram-judge` 只读协作者）、可安装 APK（Release 或下载链接，保持可用至获奖公布）、测试说明、<3 分钟且**公开可见的 YouTube** 演示视频；可全新作品、移植或重大更新（移植/更新须建于 2026-11-18 之后）。官方落地页（picospaceprogram.com，2026-12-04 核验）标明 **Frontier Model Credits「>$100」**，但额度面向**前 200 份提交**、细则 12 月在 Discord 公布；落地页另列 **1:1 Mentors**，Devpost/Auganix 口径为 Discord 社区、mentor office hours 与每周教程，12 月第一周公布注册者 AI credits 与 perk 细则。【官方】[Devpost](https://pico-space-program.devpost.com/) · 【媒体】[Auganix 2026-11-19](https://www.auganix.org/xr-news-pico-build-with-ai-competition/)
- **奖项结构复核（合计 $50,000 / 32 个奖）**：Android/Kotlin 赛道 10 奖（$10,000 / $5,000 / 8×$1,000 = $23,000）；Unity 赛道 10 奖（$5,000 / $2,000 / 8×$1,000 = $15,000）；四个专项（Frontier Models、Agentic Workflow、Mobile App Port、XR App Port）各 $1,500+$1,000 = $10,000；Most Viral on Social 4×$500 = $2,000。【媒体】[Auganix](https://www.auganix.org/xr-news-pico-build-with-ai-competition/) · [VR.org](https://vr.org/articles/pico-space-program-build-with-ai-50000-kotlin-double-unity-2026)
- **平台战略信号（媒体观点，非官方说法）**：Kotlin 头奖是 Unity 头奖的 2 倍、Kotlin 是落地页默认 Tab、原生 Spatial Agent 工具为 Apache-2.0 且围绕 PICO OS 6/Spatial SDK，而 Unity 集成包仍为 0.1.1 且依赖 Unity 仅预览版的 AI Assistant；VR.org 称这是「PICO 对原生 Kotlin/Spatial 方向最直白的定价信号」。其 setup 文档中 pico-cli 版本为 0.7.0（2026-11-11 前后），且原生工作流仅在 macOS 验证、Windows 端标注未完成冒烟测试。【媒体测评/分析】[VR.org](https://vr.org/articles/pico-space-program-build-with-ai-50000-kotlin-double-unity-2026)（本仓库文档记录 2026-12-03 已核验 `@picoxr/pico-cli@1.0.0`，版本演进很快，参赛时以 npm latest 与官网文档为准）
- **COI 硬边界**：Devpost《Official Rules》第 3 节（2026-12-04 直接核验全文）明确排除参与赛事设计、制作、付费推广、执行或分发的机构（含唯一赞助商兼管理员 **XR Bootcamp GmbH（德国波茨坦）**、PICO 及其关联公司等「Promotion Entities」）的员工、代表、代理，以及参与赛事相关工作的其他个人及其**直系亲属**（配偶、子女/继子女、父母/继父母、兄弟姐妹/继兄弟姐妹）与**同住家庭成员**（同一住所满 3 个月）；任何会造成真实或表面利益冲突的个人/机构亦可被 Sponsor 酌情取消资格；规则另禁止使用 Sponsor/Administrator/PICO 资金或优先支持开发的项目参赛。[Devpost Official Rules](https://pico-space-program.devpost.com/rules)；VR.org 报道亦证实评委中有 2 名 ByteDance 员工。中国区规则则以实名身份证+个税代扣+合规审查兜底。**任何与 PICO/字节或关联方存在雇佣/关联关系的成员，报名带奖金赛道前必须先走个人合规审批**（详见既有文档第三节）。

### 三、往届 PICO/字节系 XR 赛事与获奖作品类型谱系

这是本次调研相对既有文档增量最大的部分。按时间倒序：

#### 1. 第十一届金陀螺奖（2026，进行中，行业评选而非 PICO 主办）

由 VR 陀螺、游戏陀螺联合主办、陀螺科技牵头，已办十届、累计近万家企业/项目参与；2026-11-03 启动，围绕 XR 设 **14 个细分奖项**，覆盖 AR/VR/AI 硬件、空间计算、应用生态、文娱产业与空间交互解决方案；截至 2026-11-26 已有数十家企业报名，**PICO Space Pro 已参评「年度最佳 VR/MR 硬件」「年度最佳 XR 机器人遥操作数采奖」**；内容类已有《故宫乾隆园》《荔境长安》《星海奇航：梦境救援》《鬼吹灯之精绝古城 VR》《三体：红岸回响》《Ghost Town》等参评「年度最佳虚拟现实电影」「年度最佳 XR LBE 大空间内容」「年度最佳 VR/AR 新游」；技术/应用类含「年度最佳 XR 技术创新」「年度最佳 AI 3D 应用」「VR/AR 创新之星」等。**报名通道截止 2026-12-06**（倒计时文 2026-11-27）。【媒体】[启动文](https://www.vrtuoluo.cn/546329.html) · [倒计时文](https://www.vrtuoluo.net/546549.html)

> 金陀螺奖是行业荣誉与媒体曝光通道（2023 年 PixelHack 即获第八届「年度创新 VR 游戏奖」，形成「PICO 大赛冠军 + 金陀螺」的背书组合），通常无高额现金但对商店推荐、投资对接、招聘与品牌有实际价值。

#### 2. PICO 2023 首届 XR 开发者挑战赛（中国区）+ 2023 PICO Dev Jam（全球）

这是 Space Program 之前 PICO 最近一届大型开发者赛事，也是最直接的「往届获奖类型」参照。

**中国区挑战赛**（2023-09-25 北京媒体启动会开启报名；作品提报 10/2–11/10；11/30 前评审；12/5 颁奖，12/6 名单公布）：PICO 首次面向全球开发者的大型挑战赛事，欧洲/北美/东南亚/日韩/中国同期；英特尔为技术合作伙伴（为获奖作品提供搭载 Intel ARC dGPU 的运行环境）；中国区设前五名 + 游戏类、创新类、MR 赛道、手势识别四个专项；**冠军最高奖金 6 万元**，额外支持技术大咖指导、投资圆桌、**PICO 创投基金**与面试直通。获奖名单（[93913 2023-12-06 原文，Wayback 2024-02-21 存档](https://web.archive.org/web/20240221223024/https://www.93913.com/95349.html)；核查注：该 URL 实时页面 2026-12-04 已被站点替换为另一篇 VRChat 报道，下列名单以存档原文为准）：

| 奖项 | 作品 | 团队 | 类型 |
| :--- | :--- | :--- | :--- |
| 冠军 | **PixelHack**（像素入侵世界大战，多人肉鸽射击） | ZOOMGAMES / 左目互娱 | 多人 VR 射击游戏（线上+线下双版本） |
| 亚军 | 木作 XR | 慕荣轩、李国梁 | 木工工艺/垂直文化体验 |
| 季军 | AR 一笔画 | 厦门寒芒网络 | AR 休闲创作 |
| 第四名 | 异度行者 | 拂曦工作室 | 游戏 |
| 第五名 | 天天密室逃脱 | 大千迷境 | 密室逃脱/LBE 向 |
| 最佳游戏奖 | Grimlord | 合金猫互动 | 全沉浸动作游戏 |
| 最佳创新奖 | VR 文物修复训练系统 | 之上团队 | 文化遗产/职业训练 B 端 |
| 最佳 MR | Post it | 咩咩咩咩咩咩队 | MR 便签/生产力创意 |
| 最佳手势 | MR 结印空间 | 幻视软件 | 手势结印魔法游戏 |

冠军团队画像（[VR 陀螺专访，OFweek 转载 2024-01-09](https://mp.m.ofweek.com/ce/a656714294457)）：左目互娱 2020 年成立、获奖时 12 人、3–4 人常驻一个项目、密室/剧本杀周期 4–6 个月、成立三年出 7 款 VR 作品，线上与线下 LBE 并重；PixelHack 还先获 2023 Qualcomm XR 挑战赛「PICO 优质游戏专项奖银奖」与第八届金陀螺「年度创新 VR 游戏奖」。**这证明小团队、短周期、强品类聚焦 + 一作多赛的策略可行。**

启动时披露的生态数据（[VRAR 2023-09-25](https://www.vrarworld.cn/guoneizixun/3129.html) · [北京商报 2023-09-28](http://www.bbtnews.com.cn/2023/0928/490747.shtml)）：PICO 应用商店应用超 530 款、「大作」占比近四成，100+ 款来自国内开发者；**180 款游戏收入超 10 万元、近 50 款下载量超 10 万，头部开发者在 PICO 年收入超 800 万元**；PICO 当时已先后启动「PICO 开发者计划」「PICO 创作者激励计划」，从硬件、技术、营销全链路支持；2022 年 PICO 全年销量同比翻 8 倍，IDC 口径 2022 全球份额第二、国内第一，2023 上半年国内 VR 份额 58.7%。

**全球 2023 PICO Dev Jam**（三个月赛期，600+ 注册、100+ 提交，覆盖 MR/手势追踪/游戏/非游戏；巡讲 UCLA、UC Berkeley、Stanford、MIT、Oxford、Cambridge、Goldsmiths、Barcelona、PolyTech Angers 等；评委来自 PICO 与 ShapeXR、Amaze VR、Odders Lab、Andromeda Entertainment、Felix & Paul；奖金经 Devpost 发放；每区 Top 1–5 + 4 个专项）完整获奖名单（[PICO Newsroom 公告，Wayback 2024-04 快照](https://web.archive.org/web/20240419062955/https://www.picoxr.com/global/about/newsroom/dev-jam-award-announcement)）：

- **EMEA**：1st/最佳游戏 `Holodeck.Space`；2nd `Inside a Looking Glass`；3rd `STACKAAR - Active AR`；4th/最佳 MR `Full Body Fitness VR`；5th/最佳非游戏 `RolePlaiAR`；最佳手势 `Plato's Cave`。
- **美洲（南北美+太平洋）**：1st/最佳非游戏 `MISA - Mock Interview Simulator Assistant`（AI 模拟面试）；2nd/最佳 MR `Your virtual buddy: UU`；3rd `MoJira: Museum of Jira`；4th/最佳手势 `Simon Signs`（手语）；5th/最佳游戏 `Sugar Mess - Let's Play Jolly Battle: Chapter II`。
- **亚洲（日韩/东南亚/南亚）**：1st/最佳手势 `SignEcho - Their signs spoken; your words shown`（手语/听障）；2nd/最佳游戏 `Unearthed Odyssey`；3rd `Elysium Colony`；4th/最佳非游戏 `TradingXR with PICO`；5th `PICOJam- Calm Horizons`；最佳 MR `Witgetron XR: A Pioneering Widget Library`（空间组件库）。

**类型规律总结**：① 游戏仍是数量最大的获奖池，但**区域冠军多次被非游戏拿走**（MISA  AI 面试、SignEcho 无障碍）；② **无障碍 + 手势/眼动**是跨区反复出现的获奖母题（Simon Signs、SignEcho、Plato's Cave、MR 结印）；③ **MR 生产力/创意小工具**（Post it、Witgetron 组件库、MoJira）以「空间原生」取胜；④ **AI + 真实场景训练/模拟**（MISA、VR 文物修复）在 2023 年已被验证，2026 年直接升级为 Frontier Models/Agentic Workflow 专项；⑤ 工具链/组件库类作品能拿设计奖，与我们 `pico-space-pro-kit` + 各应用插件化架构的开源加分策略同构。

#### 3. Qualcomm XR 创新应用挑战赛中的 PICO 专项（2019–2023）

- **2022 届**（高通主办，2022-03-17 启动，10 赛道 41 奖、奖励总价值 54 万余元、8 款骁龙商用 XR 终端作开发设备；450+ 报名、230+ 合格提交、70+ 入围、39 个获奖）：PICO 单独设专项，6 个作品获奖（[凤凰网/商业新闻网 2022-10-19](https://biz.ifeng.com/c/8KDJADSvLqu)）：白金《VFC 格斗家》（珞麟科技）；金奖《大象世界》（煦象，儿童教育）、《ToyBattleGrounds》（BeeManStudio）；银奖《猫咪密室大逃脱》（大猫科技）、《地理研学 VR 教学系统》（中教启星，教育 B 端）、《舞 Hime:节奏连消》（广州游爱兄弟，音游）。报道特别指出 **PICO 是 2019 年起唯一连续参加四届 XR 大赛的合作伙伴，2020 & 2021 届 7 成以上 VR 入围/获奖作品选用 PICO 产品作开发样机**。
- **2023 届（第五届）**：2023-04-20 启动，500+ 报名、200+ 合格、80+ 入围；9 组赛道、49 奖、奖励价值 121 万余元；协办方包括玩出梦想（YVR，设「玩出梦想创新奖」6 名）（[玩出梦想官网](https://www.yvrdream.com/news/qualcomm-xr-challenge-2023-semifinals)）；同时据冠军团队访谈，PixelHack 在该届获 **「PICO 优质游戏专项奖银奖」**（[VR 陀螺访谈](https://mp.m.ofweek.com/ce/a656714294457)），说明 PICO 当届仍保留专项但合作格局已多元化。
- **2024/2025 届**：本次检索未找到该赛事 2024 或 2025 届的公开启动/获奖信息（见待验证）。

#### 4. Pico X 砂之盒 VR 新锐作品奖（2022，VR 影视/叙事赛道）

2022 砂之盒沉浸艺术季（SIF 2022）由 Pico 与 SIF 共同打造，Pico 专设「Pico X 砂之盒 VR 新锐作品奖」，14 部入围覆盖 360 全景、大空间、6DoF 一体机、6DoF PC VR；获奖作为 6DoF PC VR 叙事作品《夜的尽头》（二战丹麦/瑞典题材）；主竞赛另设最佳作品/叙事/体验/艺术/技术创新/华人作品/优秀创投七奖；PICO 副总裁任利锋出席并表述「让好内容被看见」。【媒体】[中华网/财讯网 2022-07-29](https://m.tech.china.com/hea/article/20220729/072022_1114201.html)

> 对我们的启示：纯影视/叙事不是当前团队方向，但 Space Pro 发布同期 PICO 正重金补内容（Seedance Space、PICO Story、《三体·二向箔危机》等，见下节），**空间叙事 + 我们的实时字幕/语音能力（HoloVoice）存在与官方内容计划合作的潜在接口**。

#### 5. 「PICO 商店年度评选」与其他扶持计划的存在性证据

- Space Program 规则 PDF 两处提及「PICO 商店年度评选获奖作品」（第 4 页「已有作品与曾获奖作品」条款），证明该年度评选是 PICO 商店侧的固定荣誉机制；B 站视频 `BV193CAY5ErV` 经 B 站 API 于 2026-12-04 核验，为 PICO 官方账号「PICO-VR官方」2024-12-25 发布的《2024 PICO应用商店年度佳作精荐》，与该评选对应；视频内具体获奖名单未逐条转录，引用具体应用前仍需核对视频或官方公告。【官方规则】[规则 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf) · [B 站视频](https://www.bilibili.com/video/BV193CAY5ErV)
- 官方开发者平台（[developer-cn.picoxr.com](https://developer-cn.picoxr.com/) / [developer.picoxr.com](https://developer.picoxr.com/)）设有「账号与计划 / PICO Developer」入口与分发文档（[应用分发概览](https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/)）；本仓库 [`DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md) 已核验 Vibe Lab CLI 全流程、Early Access 承接旧 PICO Lab、付费/IAP 能力与 PXRC 审核门槛。**公开页面未检索到统一的商店分成比例数字**，分成以开发者协议签署条款为准（既有文档「70% 量级」为行业通行推测，不应作为官方事实引用）。
- 2023 届大赛配套的 **PICO 创投基金、投资圆桌、技术大咖指导、面试直通**是 PICO 官方扶持资源的历史形态；2026 届官网与规则未提现金外的基金配套，但合作伙伴区与社群（Discord/官方开发者社群）承担导师与对接功能。

### 四、行业背景：为什么 2026 这届赛事值得全力打

- **产品与市场**：PICO 于 2026-12-02 正式发布 PICO Space Pro（历时四年），16GB+256GB 标准版 **¥15,999**；「3nm 骁龙至尊空间计算处理器 + 自研 PICO Luna 感知芯片」双芯分体，计算单元外置，头显本体 264g（Vision Pro 为 719g）；ETAF 眼动对焦透视 + T-Lens 可变焦（单次对焦 1ms），双 1.35 英寸 Micro-OLED、单眼 4K、平均 40 PPD/中心 45 PPD。【媒体现场报道】[每日经济新闻 2026-12-04](http://www.nbd.com.cn/articles/2026-12-03/4667529.html)
- **市场谷底中的逆周期**：CINNO Research 数据（每经引用）称 2025 年中国消费级 XR 总销量 64.5 万台（+13%），其中 AR 48.4 万台（+71%）首超 VR，VR 仅 16.1 万台创历史新低。PICO 业务负责人李晓凯提出空间设备「5C 问题」（三个 Content、Comfort、Cost），并把 Space Pro 定位为通用设备而非游戏机；企业版与消费版同步发售，PICO 官方称已服务 **1.3 万家企业客户**，2026 年具身智能相关业务量较 2025 年增长约 10 倍、合作企业超 160 家（遥操作、第一视角数据采集）。【媒体】[每经](http://www.nbd.com.cn/articles/2026-12-03/4667529.html)
- **组织节奏**：2023 年是转折点——创始人周宏伟启动架构调整、缩减团队、聚焦硬件与核心技术；2024-08 发布 PICO 4 Ultra 重振业务；**2026 年 7 月周宏伟卸任业务负责人，李晓凯接棒**；2026-12 新品 + Space Program + PICO CLI/Vibe Coding + Seedance Space/豆包系统级集成构成「硬件 + AI + 开发者」的 comeback 组合。【媒体】[每经](http://www.nbd.com.cn/articles/2026-12-03/4667529.html) · [腾讯新闻 2024-08-20 PICO 4 Ultra](https://new.qq.com/rain/a/20240820A09POD00) · [腾讯新闻 2026-07-22 管理层更迭](https://news.qq.com/rain/a/20260722A0ALEX00)
- **开发者工具生态刚起步、空位多**：[Pico-Developer GitHub 组织](https://github.com/Pico-Developer) 的 Spatial SDK 样例仓库集中在 2026-09–11 才更新（8 个赛道样例 11 月中旬密集发布），社区第三方项目刚出现（如 `pencilman1987/pico-spatial-aquarium`、`pencilman1987/pico-spatial-tennis`、`Seagrass27/Pico_Spatial_History`、`sushidoescode/pico-spatial-mcp`，GitHub 搜索于 2026-12-04 核验）。**首批高质量参赛作品的稀缺性 = 评委记忆点 + 官方推荐位 + 媒体报道的双重红利。**

### 五、相邻赛事与变现通道（PICO 之外但可复用作品）

- **Meta VR Start Developer Competition 2026**（最直接的对标与备选）：$1,000,000 / 20 奖、头奖 $100,000；**2026-11-18 截止——恰为 PICO 全球赛区开放注册之日**（VR.org 原文称 Meta 赛「closed on the day this one opened」，注意 PICO 全球赛区截止是 2027-02-01，二者并非同日截止）；Devpost 画廊 **2,105 个项目、7,247 名注册者**（2025 届为 655 项目/2,860 人、$1.5M/32 奖）；要求 hands-only（无控制器）、构建须可在 Quest 3/3S 运行、<3 分钟视频；技术栈分布 Unity 51.5%、Web 栈 34.6%（Meta Immersive Web SDK 被 416 个项目使用）、Unreal 3.8%、Godot 51 个、Android 原生仅 2.7%（57 个，以上比例与计数经 VR.org 图表原图核验）；355 个项目列出 AI 编程助手（Claude 282 个）。2026 获奖约 2026-12-11 公布。【媒体分析】[VR.org 2026-11-23](https://vr.org/articles/meta-vr-start-competition-2105-entries-20-prizes-one-in-three-web-2026) · [UploadVR 启动报道（2026-09-26）](https://www.uploadvr.com/meta-launches-1-million-competition-for-hands-first-apps-ahead-of-vr-glasses/)。**对我们的意义**：Neon Coaster（Three.js/WebXR）与 WebSpatial 架构的项目在 2027 届 Meta VR Start 是一等公民；且 PICO 全球赛区的 Web 技术栈不被赛道接受，Meta 侧正好互补。
- **火山引擎「火山杯」大赛矩阵**：[火山引擎开发者社区大赛页](https://developer.volcengine.com/competition)显示共 77 条赛事、当前 6 个「比赛中」，多数为企业联名 AI Agent 大赛（如华正新材×火山杯 AI Agent 应用创新大赛、Nexchip/悦普 Agent 创新大赛等），另有[火山引擎 Agent 竞赛 2026 专题](https://www.volcengine.com/activity/agent/competition/2026)；[飞书 AI 校园挑战赛](https://bytedance.aiforce.cloud/app/app_4jv6kvy942afr)面向校园。Persona/Buffin 的多 Agent 编排叙事可筛选主题匹配的赛事投递，但涉及飞书/字节品牌与接口的项目须先做合规与脱敏评估。【平台页面核验】
- **行业奖与创投**：金陀螺奖（见上，12/6 截止）、93913 等机构的 XR 产业评选/FA 服务（[93913](https://www.93913.com/)）、PICO 创投基金历史通道；Space Pro 企业版 + 具身智能遥操作/数采的 10 倍增长赛道，与 NetSight（设备雷达/协议适配）、Persona/Buffin（Agent 编排）的 B 端化方向有商业协同。【媒体】[每经](http://www.nbd.com.cn/articles/2026-12-03/4667529.html)

---

## 可落地的点子（按价值排序）

### 点子 1：15 天内完成「中国区双主攻 + 一梯队」参赛包，锁定 12/19 提交（价值最高、时效最强）

- **做法**：
  1. 今天–12/06：建参赛作战表，按规则 PDF 材料清单为每个作品建 `contest/` 目录：锁定 Commit ID 的 release 分支、SHA-256 校验的 APK、一句话简介/长简介/标签、AI 工具使用说明（IDE+模型+PICO CLI 记录）、迭代差异说明（如适用）。
  2. **主攻 A：NetSight MR → PICO Spatial 赛道**（冲 ¥60,000 最佳档）。补齐零后端 Demo/Sim 模式（无真实设备时 10 秒跑通雷达→发现→视频副窗→高危长按确认闭环）、30 分钟 soak 报告、R1001 三层图标与两套海报、<3 分钟真实实录视频（前 15 秒放「注视设备拉出真实设备贝塞尔连线 + 独立视频窗」奇观）。
  3. **主攻 B：GazeDrop XR → PICO Spatial 赛道**（冲 ¥60,000/¥10,000 档 + 最佳创意创作者跨赛道）。把「对视锁定→X25519 四符号印记→全息同意门禁→胶囊副窗 Diff」拍成核心钩子；准备双设备或模拟器+真机的配对实录；社媒切片同步发布（为全球赛区 Most Viral 预埋 `#PICOSpaceProgram` 内容，但中国区提交不依赖社媒）。
  4. **梯队 C：HoloVoice XR → PICO Spatial 赛道**（差异化打 Innovation 25 + 完成度 10）：提前把离线模型推入设备、完成声纹注册，录「端侧离线实时双语字幕 + 独立转写窗」长镜头；其无障碍/听障叙事是历届获奖母题。
  5. **梯队 D：Persona SpacePro → PICO Spatial 赛道**（以「既有开源项目的重大空间化升级」资格参评，写清 nwverse/persona 原版与 spacepro 集成版差异；必须内置无真实 Agent 后端的演示模式与脱敏测试仓库截图）。Buffin 视开源决策与合规结论决定是否同批提交（私有库可配 Deploy Key，但开源加分需公开仓库）。
  6. 12/17 前内部冻结所有材料，12/18 完成一次「按准入六条」的模拟提审，12/19 上午 9 点前留足网络与审核缓冲提交；提交后保留最后一次更新窗口至截止。
  7. 若进入 12/24 入围名单：立即准备 12/26 北京大钟寺线下路演（10 分），自备设备/投屏备份与 2 分 45 秒视频；差旅自理，尽早订票。
- **所需能力**：Kotlin Spatial Compose/WebSpatial 开发与真机调试（已具备）；APK 构建与 16KB/R1001 合规（`spacepro doctor/preflight`、`spatial-lint` 已在 kit 中）；视频录制剪辑（`spacepro xr capture-video` + 剪辑）；材料/文案/双语；一名组长完成报名与实名信息收集（获奖时全员身份证信息）。
- **预期收益**：中国区单作品奖金 ¥10,000–60,000 + 可能的 Space Pro 硬件（我们已有设备，可转赠协作方/团队）+ 官方生态推荐 + Vibe Lab 首发流量；多作品组合下期望获奖面显著大于单押。

### 点子 2：48 小时内抢报第十一届金陀螺奖（截止 12/6）

- **做法**：今天在 [VR 陀螺金陀螺专题](https://www.vrtuoluo.cn/546329.html) 找到报名入口（文章二维码/阅读原文），先电话/邮件（tougao@youxituoluo.com）确认 12/6 截止是否仍接受补报或可延；用现有材料快速提交：Neon Coaster →「年度最佳 VR/AR 新游」（附 90fps 过山车实录与三路线/MR 座舱亮点）；NetSight →「年度最佳 XR 技术创新」；HoloVoice →「年度最佳 AI 3D 应用」或技术创新类（以当年 14 类目实际名称为准）。申报材料复用参赛视频与海报，边际成本低。
- **所需能力**：一份公司/团队主体信息与作品介绍（行业奖通常需申报主体）；半天材料整理。
- **预期收益**：行业背书 + 年终榜单传播 + 与 PICO 官方评选/媒体的关系叠加；即使未获奖，参评项目列表本身是 PR 素材。

### 点子 3：把中国区作品一键改写为全球 Devpost 包，2027-02-01 前投海外赛区

- **做法**：中国区提交后，用同一批 APK/Commit 产出 Devpost 要求的英文包：公开 GitHub（或私有库加 `@picospaceprogram-judge` 只读协作者）、GitHub Release 附 APK + SHA-256、YouTube 公开 <3 分钟真实实录（英文旁白/字幕）、填写 AI 编程代理与前沿模型使用说明。按作品分配专项：HoloVoice → Best Use of Frontier Models；GazeDrop/Persona + kit 工作流 → Best Use of Agentic Workflow；NetSight/Persona（Android 原生）→ Best Mobile App Port；若有 Unity/OpenXR 移植版再投 Best XR App Port；4 条社媒帖冲 Most Viral。
- **资格前置**：先确认团队中是否有美/加（除魁北克）/EU-EEA/英/瑞士/土耳其合法居民可担任团队代表并收款；若全部成员在中国大陆，现金奖资格受限，可考虑与符合资格的独立开发者/留学生团队组队（规则允许非合格地区成员协同，但奖金只发合格成员），或仅做非评奖展示。**若任何成员与 PICO/ByteDance/XR Bootcamp 存在雇佣或关联，先完成 COI 核查。**
- **所需能力**：英文材料与视频；Devpost/Discord/PICO Developer 账号；资格与合规判断。
- **预期收益**：$1,000–10,000/奖 + 硅谷决赛曝光（入围差旅支持）；与中国区奖金不冲突的前提是**同一作品在两个不同赛事分别参评**（中国区规则只禁止「已在其他赛事获奖的同一未迭代版本」重复参评中国区——即先拿了海外奖再投中国区会受限；**顺序上先投中国区（12/19）、后投全球（2/1）更安全**，且全球赛区允许已发布/已参赛作品，只要满足其自身规则）。

### 点子 4：以「开源工具链 + 参赛作品」双仓联动，把开源加分与 Agentic 叙事做成护城河

- **做法**：在每个参赛仓库 README 顶部加入「PICO Space Program 2026 参赛作品」区块与一条命令复现指南；把 `pico-space-pro-kit` 的 `spacepro doctor`、`spatial-lint`（含 R1001/16KB 规则）、`xr soak-test`、`zero-leak-audit.sh` 作为各项目 CI 的一部分并在提交说明中贴实测结果；为 NetSight/GazeDrop 暴露插件/适配器接口（设备协议适配器、胶囊类型插件），提供 `CONTRIBUTING.md` 与扩展示例；核验四个 Boulea7 仓库的 LICENSE 文件与 GitHub 识别一致（2026-12-04 经 GitHub API 复核四个仓库均已识别为 MIT；提交前再本地核对 LICENSE 文本）。
- **所需能力**：开源治理（许可证、贡献指南、Issue 模板）；CI 集成；文档。
- **预期收益**：直接对应中国区完成度 10 分中的「开源二次开发额外加分」与全球 Technical Implementation/Agentic Workflow 评分；工具仓本身虽不能作为应用参赛，但可成为所有作品的差异化证据，并吸引社区二次开发与官方生态关注。

### 点子 5：Neon Coaster 走「游戏发行 + 行业奖 + Meta 2027」支线，不硬塞 PICO 三赛道

- **做法**：立即用已有的 `vibelab.yaml` 走 Vibe Lab 提审上架（素材按 VibeLab 规格补齐），同步报金陀螺新游奖；制作 30 秒「MR 书房变霓虹轨道」短视频在抖音/B站/X/YouTube 分发；评估用 Meta Immersive Web SDK / WebXR 适配 Quest 3/3S 的 hands-only 模式，备战 2027 年 Meta VR Start（2026 届 Web 栈占 34.6%、2,105 项目，是 WebXR 作品最大的奖金池之一）；若要冲 PICO 2027 届，再评估 Unity OpenXR 移植（L 工作量）。
- **所需能力**：Vibe Lab 提审流程（kit 文档已覆盖）；短视频运营；可选 Quest 适配。
- **预期收益**：游戏是商店付费/IAP 与社媒传播最直接的品类；避开当前赛事赛道形态不匹配的硬伤。

### 点子 6：把赛事流量转化为长期收入与 B 端线索

- **做法**：所有参赛作品在 README/视频简介放 Vibe Lab/商店链接与开源仓库；获奖或入围后主动联系 PICO 开发者社区/商务，申请 Developer Program 的样机借测、专项资金与推荐位；将 NetSight 的协议适配能力与 HoloVoice 的端侧语音/翻译打包成面向企业（文博、培训、具身智能遥操作数据采集）的方案，借 PICO 企业版/具身智能 10 倍增长窗口对接其企业客户生态；关注火山杯 Agent 大赛中与 Persona/Buffin 主题匹配的赛事。
- **所需能力**：商务材料、企业版方案、合规脱敏。
- **预期收益**：奖金是一次性的，商店分成、企业订单、官方扶持与投资对接才是持续收入。

---

## 对现有项目的启示

> 评分工程细节（六维/四维 rubric、CE-001–CE-016、Demo 模板）已在 [`CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 第五节逐项目给出，此处只补充**本次调研后新增的赛事策略判断与核验到的仓库现状**。

- **`pico-space-pro-kit`（CLI/工具仓）**：不能作为应用直接参赛（它是 Go CLI + MCP + lint/手册，不是 PICO 应用形态），但它是本次组合打法的「基础设施层」：① 用 `spacepro preflight/doctor` 把每个参赛 APK 的 16KB 对齐、R1001 图标、Manifest 元数据做成提交前门禁；② 用 `spacepro xr soak-test` 产出规则要求的 30 分钟稳定性证据；③ 把 `spatial-lint` 结果写进各作品提交说明，直接支撑「开源可二次开发加分」与全球 Agentic Workflow 叙事；④ 可考虑把 kit 本身发布为 GitHub 公开工具并在官方社群/合作伙伴渠道（GDG、JetBrains 生态）传播，成为评委与其他参赛者复用的「官方外事实标准」。注意 `@picoxr/pico-cli` 自身版本在 11 月还是 0.7.0、12 月初已到 1.0.0，kit 文档与脚本应锁定/提示版本兼容矩阵。
- **`NetSight MR`（`github.com/Boulea7/netsight-mr`，公开，2026-12-03 有提交，已有 release/debug APK）**：**中国区 PICO Spatial 赛道头号主攻**。历史获奖谱系中「真实协议 + MR 空间可视化 + 垂直工具」尚无完全同构作品（2023 最佳创新是文物修复训练、最佳 MR 是 Post it），创新 25 + 功能 25 的故事最硬。赛前必须把依赖真实局域网设备/RTSP 的路径全部配上 Sim/Demo 数据源，确保评委在模拟器或无设备环境 10 秒跑通；30 分钟 soak 重点压 `netdeck-bridge` 长连接与视频副窗内存。
- **`GazeDrop XR`（`github.com/Boulea7/gazedrop-xr`，公开，12-03 提交，已有 verified APK）**：**创新分与社媒传播的王牌**，对视配对 + 赛博印记 + 全息同意门禁是「第一次体验」型钩子，正中创新维度「能为用户带来第一次的体验」；独立 Capsule 副窗满足多窗口红线。需验证 Space Pro 眼动在 VST 透视下的锁定精度与纯眼手路径（无手柄）完整闭环，并准备双机配对实录；全球赛区可同时冲 Most Viral（4×$500，门槛最低）与 Agentic Workflow。
- **`HoloVoice XR`（`github.com/Boulea7/holovoice-xr`，公开，12-03 提交，有 release/debug APK 与 companion 产物）**：**AI 专项与无障碍叙事的最佳载体**，对应全球 Best Use of Frontier Models 与历届 SignEcho/Simon Signs 获奖母题；中国区则用「100% 端侧离线 + 多模型 + 声纹」打完成度与创新。风险点是模型体积/推送时长、麦克风权限闭环与长时运行发热；提交包需写明测试条件（模型已预置或提供一键推送脚本），避免评委因缺模型无法体验。
- **`Neon Coaster XR`（`github.com/Boulea7/neon-coaster-xr`，公开，12-03 提交，已有 debug APK 与 `vibelab.yaml`）**：完成度与卖相最好的「游戏/视频资产」，但**赛道形态与 Space Program 三条 SDK 赛道不完全匹配**（Three.js/WebXR + 薄 Android 壳），不宜在未获官方确认前作为 Space Program 主投；优先走金陀螺新游奖（12/6 紧急）、Vibe Lab/商店发行、社媒切片与 Meta VR Start 2027。它的 2 分 45 秒实录也可作为整个团队「空间交互能力」的展示素材穿插进其他作品路演。
- **`Persona`（`github.com/nwverse/persona`，公开、504 stars、12-03 活跃；spacepro 集成模块有 release/debug APK）**：**梯队 D / 全球 Agentic Workflow 强候选**。优势是已有社区验证与成熟工程；参赛资格须按「既有项目重大空间化升级」处理——提交说明必须写清原版（多 Agent 驾驶舱）与 PICO SpacePro 集成版（Spatial Compose 窗口、自动配对、审批胶囊、远程桌面拆窗）的可核验差异与 Commit。演示必须用脱敏测试仓库与内置模拟 Agent，杜绝真实对话/密钥/内部信息入镜；并确认该项目既往是否参加过其他赛事并获奖（规则禁止同版重复参评）。
- **`Buffin`（`github.com/buffin-ai/buffin`，当前私有、13 stars、12-03 提交；`apps/pico-apk` 有 release/debug APK）**：3D 拓扑雕塑 + E2EE + Diff 副窗的视觉与交互上限高，适合冲界面视觉 15 + 交互 15。中国区可凭私有库 + Deploy Key 参赛，但「开源二次开发加分」拿不到；**建议在报名前决策是否将 PICO 空间层（或至少 SDK 适配/插件接口部分）以 MIT/Apache 公开**，并完成仓库内零泄露审计。全球赛区若保持私有，需邀请 `@picospaceprogram-judge` 为只读协作者。同样需要先做 IP/合规与 COI 核查。
- **`OpenLark` 客户端**：**不建议作为独立评奖作品投递任何带奖金的 PICO/字节系赛事**——飞书/Lark 品牌与 API 条款、真实登录态与办公数据脱敏风险、以及潜在的关联方 COI 问题叠加；其能力（会议字幕联动 HoloVoice、olk 驱动的空间特效总线）更适合作为 HoloVoice/Persona 演示中的一个**脱敏集成场景**出现，或在完成独立合规评估后走 Vibe Lab 非评奖发布。
- **空间小游戏矩阵（除 Neon Coaster 外的后续）**：历届获奖游戏多为「短周期、强社交/强 MR  gimmick、4–6 个月」的小体量（PixelHack、Post it、MR 结印）。建议把 kit 的 `spacepro xr` 探针与 spatial-lint 沉淀为小游戏模板，下一个选题优先「眼手交互 + 多窗口 + 可重复短局」（如 GazeDrop 衍生的眼神对战小游戏），既服务 2027 届 PICO/Meta 赛事，也丰富 Vibe Lab 内容矩阵。

---

## 待验证

1. **报名入口跳转**：`spaceprogram-cn.picoxr.com` 的「立即报名/报名参赛/真机预约」按钮为 JS 事件，静态 HTML 未暴露表单 URL；需用浏览器实际点击确认报名系统（PICO 开发者平台活动页或第三方表单）、是否要求先登录/绑定开发者账号、组队信息如何填写。
2. **金陀螺奖 12/6 截止后的状态**：第十一届金陀螺报名是否已关闭、是否有延期或补报通道、14 个奖项的完整类目名称与申报主体要求，需查 [VR 陀螺专题](https://www.vrtuoluo.cn/546329.html) 或联系主办方确认（本报告不收录任何个人联系方式）。
3. **Neon Coaster（WebXR/Three.js + 薄 Android 壳）能否参评中国区 Space Program**：规则赛道按 Android Spatial SDK / Unity Spatial / Unity·Unreal OpenXR 定义，WebXR 形态未明文列入；需在官方开发者社群提问并保留主办方书面/群聊答复，必要时按其指引调整包体形态或改投其他赛事。
4. **海外赛区资格的团队结构**：Devpost 官方 Rules 全文（<https://pico-space-program.devpost.com/rules>，2026-12-04 已可直接抓取核验）明确：非合格地区者可加入团队，但团队代表必须是合格居民、奖金只发给合格成员；规则另含 COI 排除、获奖身份核验（可能要求政府签发身份证件）与德国法/波茨坦管辖条款。中国大陆居民作为协作方时奖金的税务与发放执行细节，仍以报名表单与 Sponsor 通知为准。
5. **COI/合规自查**：任何团队成员若受雇于 PICO/字节跳动/XR Bootcamp 或其关联方、或为评审团亲属，中国区实名领奖与全球 Devpost 现金奖均可能被取消资格/追回；需在报名前完成个人/机构合规确认。本报告不掌握团队成员雇佣关系，不作判断。
6. **PICO Store/Vibe Lab 分成与 Developer Program 资助条款**：公开文档未给出统一分成比例与资助金额；需登录 [PICO Developer 平台](https://developer.picoxr.com/) 查看开发者协议与 Early Access/Developer Program 申请页。
7. **参赛仓库开源许可证识别**：2026-12-04 经 GitHub API（已认证）复核：四个 Boulea7 公开仓库（gazedrop-xr、holovoice-xr、neon-coaster-xr、netsight-mr）与 `nwverse/persona` 均被 GitHub 识别为 **MIT**，私有仓库 `buffin-ai/buffin` 识别为 **Apache-2.0**（此前一次未认证抓取曾返回 `licenseInfo=null`，应为限流或检测延迟所致）；提交前仍应本地核对 LICENSE 文本与所选协议一致，并满足 Devpost「许可证展示在仓库 About 区顶部」的要求。
8. **2024/2025 届 Qualcomm XR 创新应用挑战赛是否举办**：本次检索仅证实 2022 届（PICO 专项）与 2023 第五届（YVR 协办、PICO 仍有游戏专项），未找到 2024/2025 届公开信息；需关注 [Qualcomm 开发者专区](https://qualcomm.csdn.net/m/zone/qualcomm2016/news) 与玩出梦想/PICO 官方公告。
9. **2024 PICO 商店年度佳作名单**：B 站 `BV193CAY5ErV` 已通过 B 站 API 核验为 PICO 官方账号「PICO-VR官方」2024-12-25 发布的《2024 PICO应用商店年度佳作精荐》（2026-12-04）；视频内完整获奖名单尚未逐条转录，如需引用具体获奖应用，应核对视频内容或 PICO Store 官方公告。
10. **规则 PDF 第 6 页奖项金额表**：该表为特殊排版，纯文本层提取漏表；2026-12-04 已将 PDF 第 6 页渲染为图像逐格核验，金额/数量/非现金奖励与官网奖项卡片完全一致——最佳 Spatial（Spatial SDK）60,000×2=120,000、最佳 Unity 空间应用 20,000×2=40,000、最佳沉浸体验内容（OpenXR）20,000×2=40,000、优秀 Spatial 10,000×5=50,000、最佳创意创作者 10,000×5=50,000；三个头部档非现金奖励均为「每组一台 Swan」（即 PICO Space Pro）。现金合计 300,000 元，官网「¥462,400+」为现金加 Space Pro 设备与周边估值的总池口径。对外逐字引用表格时建议附 PDF 原页。
11. **pico-cli 版本与工作流兼容性**：npm registry 于 2026-12-04 核验：包首次发布于 2026-06-19，`0.7.0` 发布于 2026-11-11（与 VR.org 报道一致），最新版 **`1.0.0`** 发布于 2026-12-02；官方 setup 文档（revision 2026-10-08）要求每次运行查询 npm latest 而非锁定版本。参赛环境仍应以 `npm view @picoxr/pico-cli version` 与官方文档为准，并在干净环境复现 README 一条命令流程。
12. **线下真机预约的实际可约时段**：官网称 12/4 起仅周五六日、每天 3 时段（每段 2 小时）、每时段最多 3 组（未明确是否按城分别限额）；预约系统的放号节奏、城市名额与是否需登录开发者账号需实际操作确认（我们自有 Space Pro，此项主要服务协作方）。

---

## 来源表

| # | 标题 | URL | 日期 | 要点 |
| :-: | :--- | :--- | :--- | :--- |
| 1 | PICO Space Program 2026 中国区官网 | https://spaceprogram-cn.picoxr.com/ | 2026 赛事页，2026-12-04 抓取核验 | 赛程、六维评分、奖项金额、FAQ、真机预约排期、合作伙伴 logo、官方样例与 pico-cli 链接 |
| 2 | 《PICO Space Program 规则说明，奖励发放以及评选标准》官方 PDF | https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf | 2026 赛事规则（8 页），2026-12-04 下载提取 | 赛道定义、多作品提交、Commit ID/Deploy Key、素材规格、六条准入门槛、30 分钟红线、个税代扣、VibeLab 发布义务与奖金追回、授权/保密条款 |
| 3 | PICO Space Program 2026 中国区开发者大赛正式上线（官方博客） | https://developer-cn.picoxr.com/blog/pico-space-program-CN-is-now-live/ | 2026-10-29 前后 | 报名开启、三赛道、PICO CLI + 五类 AI 助手、奖金 46 万+、Vibe Coding 叙事 |
| 4 | PICO Space Program 2026 报名通道正式开启（VRAR 星球） | https://www.vrarworld.cn/xinwenrili/14150.html | 2026-10-30 | 赛程复述、1–4 人组队、北京大钟寺 F3、三地真机调试、配套资源 |
| 5 | PICO Space Program — Build with AI（Devpost 赛事页 + Official Rules） | https://pico-space-program.devpost.com/ ；https://pico-space-program.devpost.com/rules | 2026-11-18 开放，2027-02-01 12:00 PT 截止；2026-12-04 直接抓取核验 | 全球赛区官方入口：$50k/32 奖结构、8 名评委、资格地区与团队规则、COI 排除条款、提交要求（GitHub/APK/YouTube<3 分钟/`@picospaceprogram-judge`）、四维评分均已直接核验 |
| 6 | PICO Launches 'Build with AI' Competition With $50,000 in Prizes（Auganix） | https://www.auganix.org/xr-news-pico-build-with-ai-competition/ | 2026-11-19 | 32 奖/$50k 结构复核、最多 5 份提交、交付物、时间线、18+ 资格、AI credits、San Jose 决赛 |
| 7 | PICO's $50,000 Build With AI Competition Pays Its Kotlin Winner Double Its Unity Winner（VR.org） | https://vr.org/articles/pico-space-program-build-with-ai-50000-kotlin-double-unity-2026 | 2026-11-21（2026-12-04 复核全文） | XR Bootcamp 唯一赞助商/管理员与发奖主体、Pico Immersive 角色、当时 6 名评委口径（含 2 名 ByteDance、Neil Trevett）、资格国、精确日程、Kotlin 头奖双倍信号、setup 文档 revision 2026-10-08、pico-cli 0.7.0（2026-11-11）、Windows 未完成冒烟测试 |
| 8 | 2023 PICO Dev Jam Award Announcement（PICO Newsroom，Wayback 存档） | https://web.archive.org/web/20240419062955/https://www.picoxr.com/global/about/newsroom/dev-jam-award-announcement | 原文 2023-12；存档 2024-04-19 | 600+ 注册/100+ 提交、大学巡讲、评委、EMEA/美洲/亚洲三区完整获奖名单与专项 |
| 9 | PICO 2023 首届 XR 开发者挑战赛获奖名单公布（93913，Wayback 存档核验） | https://web.archive.org/web/20240221223024/https://www.93913.com/95349.html （原链 https://www.93913.com/95349.html 实时页 2026-12-04 已换为他文） | 2023-12-06（存档 2024-02-21，2026-12-04 复核） | 中国区前五 + 四专项完整名单、冠军 PixelHack、最高 6 万、创投基金/面试直通、英特尔合作 |
| 10 | PICO 首届 XR 开发者挑战赛正式启动（VRAR 星球） | https://www.vrarworld.cn/guoneizixun/3129.html | 2023-09-25 | 报名/提报/评审/颁奖时间、全球赛区、中国区奖项、生态收入数据（180 款游戏收入超 10 万等）、开发者计划/创作者激励计划 |
| 11 | PICO 首届 XR 开发者挑战赛正式启动（北京商报） | http://www.bbtnews.com.cn/2023/0928/490747.shtml | 2023-09-28 | 启动会、英特尔技术合作、PICO OS 负责人马杰思「VR+MR」表述 |
| 12 | 对话左目互娱 CEO 王健：三年 7 款 VR 作品（VR 陀螺，OFweek 转载） | https://mp.m.ofweek.com/ce/a656714294457 | 2024-01-09 | PixelHack 连获 Qualcomm PICO 专项银奖、PICO 中国冠军、金陀螺奖；12 人团队/3–4 人项目/4–6 月周期；线上线下双版本 |
| 13 | 2022 Qualcomm XR 创新应用挑战赛 PICO VR 专项奖公布（凤凰网/商业新闻网） | https://biz.ifeng.com/c/8KDJADSvLqu | 2022-10-19 | 2022 届规模（450+ 报名/54 万奖励/10 赛道）、PICO 专项 6 部获奖名单、PICO 连续四届合作、2020–21 七成获奖作品用 PICO 样机 |
| 14 | 玩出梦想携手高通举办 2023 Qualcomm XR 创新应用挑战赛（YVR 官网） | https://www.yvrdream.com/news/qualcomm-xr-challenge-2023-semifinals | 页面 2024-06-21（述 2023 届） | 第五届规模（500+ 报名/121 万奖励/9 赛道/49 奖）、YVR 专项；与来源 12 互证 PICO 当届仍有游戏专项 |
| 15 | Pico X 砂之盒 VR 新锐作品奖获奖名单公布（中华网/财讯网） | https://m.tech.china.com/hea/article/20220729/072022_1114201.html | 2022-07-29 | SIF 2022 与 Pico 合办、14 部入围、《夜的尽头》获奖、七项主竞赛奖、PICO 视频内容战略 |
| 16 | 第十一届金陀螺奖报名参评正式开启（VR 陀螺） | https://www.vrtuoluo.cn/546329.html | 2026-11-03 | 11 届/十年、14 个 XR 细分奖项、评审维度、报名入口 |
| 17 | 倒计时 10 天！XR 行业大奖，等你来拿（VR 陀螺） | https://www.vrtuoluo.net/546549.html | 2026-11-27 | **报名截止 2026-12-06**；PICO Space Pro 参评硬件类；内容/技术类参评作品与类目 |
| 18 | Meta VR Start Developer Competition 2026: 2,105 Entries, 20 Prizes（VR.org） | https://vr.org/articles/meta-vr-start-competition-2105-entries-20-prizes-one-in-three-web-2026 | 2026-11-23 | $1M/20 奖、2105 项目/7247 人、截止 11/18、hands-only、Quest 3/3S、技术栈分布、AI 助手使用、2025 届对比 |
| 19 | Meta Launches $1 Million Competition For Hands-First Apps（UploadVR） | https://www.uploadvr.com/meta-launches-1-million-competition-for-hands-first-apps-ahead-of-vr-glasses/ | 2026-09 | Meta VR Start 启动与 hands-first 主题、Meta VR Glasses 2027 春背景 |
| 20 | 对标 Vision Pro、压上自研芯片，PICO Space Pro 逆周期登场（每日经济新闻） | http://www.nbd.com.cn/articles/2026-12-03/4667529.html | 2026-12-04（发布会 12-02 现场） | ¥15,999、双芯/264g/40 PPD/ETAF、Seedance Space/PICO Story、内容合作、CINNO 2025 市场数据、2023 收缩与 2026-07 李晓凯接棒、1.3 万企业客户/具身智能 10 倍 |
| 21 | 火山引擎开发者社区 · 大赛列表 | https://developer.volcengine.com/competition | 2026-12-04 核验 | 77 条赛事、在办火山杯 AI Agent 系列；相邻字节系赛事通道 |
| 22 | 火山引擎 Agent 竞赛 2026 专题 | https://www.volcengine.com/activity/agent/competition/2026 | 2026 | 火山引擎 AI Agent 竞赛入口 |
| 23 | PICO 开发者平台（中国） | https://developer-cn.picoxr.com/ | 2026-12-04 核验 | 开发者账号、文档、分发、活动与 Space Program 入口；站点主体备案信息 |
| 24 | Pico-Developer GitHub 组织 | https://github.com/Pico-Developer | 2026-12-04 API 核验 | Spatial SDK 八样例、Unity/Unreal 样例、PICO-Intelligent-Plugins 等 2026-09–11 密集更新 |
| 25 | @picoxr/pico-cli（npm） | https://www.npmjs.com/package/@picoxr/pico-cli | 2026-12-04 核验 | 官方 PICO CLI 包（官网「Vibe Coding」安装入口 `npm install -g @picoxr/pico-cli`） |
| 26 | 候选项目仓库（GitHub 平台数据） | https://github.com/Boulea7/gazedrop-xr ；https://github.com/Boulea7/holovoice-xr ；https://github.com/Boulea7/neon-coaster-xr ；https://github.com/Boulea7/netsight-mr ；https://github.com/nwverse/persona ；https://github.com/buffin-ai/buffin | 2026-12-04 API 核验 | 可见性/活跃度/许可证元数据；本机工作副本均有近期提交与 APK 产物（仅作内部成熟度判断，不在公开报告中披露任何本地路径） |

> 检索与阅读量说明：本次调研执行 14 次以上 Web 检索、抓取并解析 20+ 个不同来源（含官方 PDF 全文 8 页、官网完整文本、Wayback 存档的 2023 获奖公告与名单、多篇媒体深度报道、GitHub/HN API），满足深度调研要求。Reddit 与 Devpost 页面对自动化抓取返回登录/Cloudflare 挑战，相关事实已用可访问的媒体转述与官方 PDF/官网交叉验证，并在「待验证」中标注。
>
> **2026-12-04 事实核查 sweep 补记**：本轮对文中 30 余个 URL 重新做了可达性与内容比对（含官方规则 PDF 下载并渲染第 6 页奖项表逐格核验、Devpost 赛事页与 Rules 全文、两篇 VR.org/Auganix 报道、金陀螺两篇、每经、93913 实时页与 Wayback 存档、OFweek 访谈、VRAR 两篇、凤凰网/中华网/YVR/腾讯/北京商报、Meta 报道图表原图、npm registry、B 站 API 与 GitHub API）。结果：价格、日期、规格、名单、引用原话等关键事实与来源一致；已修正 1 处日期表述（Meta 赛 11/18 是截止日兼 PICO 海外赛区开放日，非同日截止）、更新 Devpost 评委数（11/21 报道口径 6 人，当前页面 8 人）、把 93913 获奖名单链接改指经核验的 Wayback 存档（原 URL 实时页已换文）、将 COI 条款改引 Devpost Rules 原文、补核许可证/B 站视频/pico-cli 版本等待验证项。未发现编造的 URL 或无法核实的关键结论；全文无手机号、住址、密码、内部凭据或雇主信息（唯一邮箱为金陀螺公开投稿箱 `tougao@youxituoluo.com`，已在两篇主办方文章中核对）。
