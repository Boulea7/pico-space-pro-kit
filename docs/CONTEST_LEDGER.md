# CONTEST_LEDGER.md — PICO Space Program 参赛台账与倒计时

> 本文是 PICO Space Program 中国区大赛（截止 **2026-12-19 09:00 CST**）、第十一届金陀螺奖（报名截止 **2026-12-06**）、全球 Devpost「Build with AI」（截止 **2027-02-01**）与社区视频激励的**单一台账与倒排计划**。
>
> 建立与事实核验时间：**2026-12-04（周五）**。当日已实时复核：金陀螺两篇官方文章（启动文 2026-11-03、倒计时文 2026-11-27，原文均写明报名截止 12 月 6 日）、中国区赛事官网（HTTP 200）、官方规则 PDF（可达，`application/pdf`）、Devpost 赛事页（HTTP 200）；并对本机候选仓库做了只读 `git log` 与 Gradle 版本核验。
>
> 怀疑论事实复核（2026-12-04 04:20 CST，本台账核查步）：独立重新下载规则 PDF（8 页）并渲染第 6 页奖项表逐格核对、抓取中国区官网与 Devpost 页面静态文本、实时抓取两篇金陀螺文章及启动文内嵌官方流程长图（读图）、用 `gh` API 复核 Persona/Buffin 与四个 Boulea7 仓的 PR/星标/许可证、用 ffprobe 重测四个 GitHub Release 展示片、用只读 adb 复核 USB 头显（型号 B3110）已装包版本。第 1 节日期星期、第 3 节赛规与奖项、第 4 节金陀螺、第 5 节 Devpost、第 7 节仓库事实的 10 项核心主张均与来源一致；就地修正/更新了奖池口径说明、金陀螺流程时间线与 14 类目名、LICENSE 识别状态等（见 3.1、第 4 节、7.2、第 10 节）。
>
> 维护方：Claude 泳道（本 worktree `claude/takeover-board`）；`docs/` 由自动同步作业每 5 分钟提交，本文只写文件、不手动提交。
>
> **权限红线**：本文是台账，不是报名记录。所有报名、表单提交、条款同意、Vibe Lab 发布、Release 公开、社媒发布、对外邮件，均由**用户本人**执行或逐项明确授权；任何 Agent 不代提交（依据 [`handoff/GAPS_ideas-ecosystem.md`](handoff/GAPS_ideas-ecosystem.md) M2 已核实「报名未发生是 Agent 正确守闸」）。COI 闸门见[第 2 节](#2-coi-与报名权限硬闸门先于一切报名动作)。
>
> 状态码约定（就绪矩阵与台账通用）：`Y` 已核验具备（有产物或实测证据）｜`P` 部分具备（代码/素材/草稿在，但未达交付标准或未验收）｜`N` 缺失（无产物或动作未发生）｜`?` 待实测/待官方确认｜`—` 不适用或不建议。标注「待实测」的条目不得在对外材料中写成已完成。

---

## 1. 关键日期总表（倒计时基准：2026-12-04）

| 日期（CST，除注明） | 星期 | 事项 | 状态 / 来源 |
| :--- | :---: | :--- | :--- |
| 2026-10-29 | 周四 | 中国区大赛报名启动、官方博客上线 | 已发生；[`research/claude-sweep/pico-contests.md`](research/claude-sweep/pico-contests.md) 来源 3 |
| 2026-11-03 | 周二 | 第十一届金陀螺奖启动，设 14 个 XR 细分奖项 | 已发生；[LIVE-04] 实时抓取 `vrtuoluo.cn/546329.html` |
| 2026-11-18 | 周三 | 全球 Devpost「Build with AI」开放注册 | 已发生；[PC] 第二节 |
| 2026-11-25 09:00 | 周三 | 中国区作品提交通道开放 | 已发生；[`CONTESTS_AND_AWARDS.md`](CONTESTS_AND_AWARDS.md) 第一节 |
| **2026-12-04** | **周五** | **今天**：Space Pro 线下真机调试首个开放日（12/4–12/18 仅周五/六/日共 7 天，京/沪/穗字节办公室，每天 3 时段×2 小时、每城每时段≤3 组，先约先得） | 进行中；[PC] 结论 2、[LIVE-04] 官网 200 |
| **2026-12-06** | **周日** | **金陀螺报名截止（距今 2 天）**；同期真机开放日 | 截止日已由 [LIVE-04] 抓取倒计时文原文「报名通道截止至12月6日」核验 |
| 2026-12-11 / 12-12 / 12-13 | 周五/六/日 | 第二批真机调试开放日 | [PC] 第一节赛程表 |
| 2026-12-18 | 周五 | 最后一个真机调试开放日 | [PC] |
| **2026-12-19 09:00** | **周六** | **中国区报名与提交同时截止（距今 15 天）**；最后一次有效提交锁定评审版本，截止后补正不得新增参评功能 | 规则 PDF；[CA]、[PC] 第一节 |
| 2026-12-19 – 12-23 | — | 材料检查/预审、线上初筛 | [PC] |
| 2026-12-24 09:00 | 周四 | 决赛入围公布（官网日程） | [PC] |
| 2026-12-26 | 周六 | 线下决赛路演暨颁奖，北京大钟寺 F3 Lecture Room；入围者交通/住宿/餐食自理 | 规则 PDF；[PC] |
| 2027-01-04 12:00 | 周一 | PICO 社区「Space Pro 花样开箱创作活动」第 1 期投稿截止 | [`research/claude-sweep/creator-platforms.md`](research/claude-sweep/creator-platforms.md) §1.6-B |
| 2027-02-01 12:00 PT | 周一 | 全球 Devpost 注册/提交截止（北京时间 2/2 凌晨） | [CA] 第二节、[CP] §1.8 |
| 2027-02-03 12:00 | 周三 | 花样开箱活动播放数据截图提交截止 | [CP] §1.6-B |
| 2027-02-01 – 02-15 | — | Devpost 评审 | [PC] 第二节 |
| 约 2027-02-25 | 周四 | Devpost 获奖公布；2027 Q1 硅谷 San Jose 总决赛（最多 20 组入围） | [PC] |

---

## 2. COI 与报名权限硬闸门（先于一切报名动作）

**事实记录**：本台账按接管任务上下文记录——仓库所有者（用户本人）是 **PICO（PICO / 字节跳动关联体系）在职员工**；本机既有调研与待办也始终以「员工 COI 需本人」为前提（[`handoff/MASTER_BACKLOG.md`](handoff/MASTER_BACKLOG.md) T56：「员工 COI 需本人；硬窗口」；[`handoff/GAPS_ideas-ecosystem.md`](handoff/GAPS_ideas-ecosystem.md) M2/M4：全机无 COI 签认、用户需向雇主合规渠道提交外部参赛审批）。雇佣关系的具体口径与适用政策，以用户本人 HR/合规渠道的书面答复为准。

**公开规则中的关联方限制（已核验）**：

| 赛事 / 活动 | 公开 COI 口径 | 对本台账的含义 | 来源 |
| :--- | :--- | :--- | :--- |
| 中国区 Space Program | 官网条款：赛事主办方及承办方直接参与人员、评审专家及其直系亲属不得参赛；领奖需每位获奖人姓名+身份证号、PICO 代扣个税；主办方保留合规审查与最终解释权。飞书 PICO 用户群内「内部同学可以参加吗」的提问截至 2026-12-04 调研**无官方答复** | PICO 是中国区赛事品牌与平台方（官网在 `picoxr.com` 域），员工是否落入限制、能否以个人身份报名并领奖，**必须取得雇主合规与官方的书面口径** | [G-IDEAS] M2 证据；[CA] 第三节；[PC] 第一节 |
| 全球 Devpost | 规则明确**排除**赛事主办/执行/平台合作直接相关机构——XR Bootcamp GmbH、**Pico Immersive Pte. Ltd. / ByteDance 及其关联实体**——的在职员工、代表、代理、评委及其直系亲属/同住家庭成员参与现金奖角逐 | 对用户大概率直接适用；在法务确认有豁免或改用合格地区外部代表组队前，**不报名现金赛道**；全球线定位为英文曝光与作品集 | [CA] 第三节；[PC] 第二节；[CP] §1.8 |
| 第十一届金陀螺 | 第三方行业评选（VR 陀螺/游戏陀螺主办），已核验的公开文章未载 PICO 关联方排除条款；正式规则以报名表单/专题页为准 | 仍受雇主外部活动与申报政策约束；申报主体（个人或公司）与类目需用户本人决定 | [LIVE-04] 两篇文章；[PC] 第三节 |
| PICO 社区视频激励 / 开箱活动 | PICO 官方社区现金活动，规则未在调研中见到员工条款 | 员工参与现金激励是否受限并入同一 COI 确认 | [CP] §1.6 |

**闸门规则（所有 Agent 必须遵守）**：

1. **用户本人在 2026-12-04 当天完成**：雇主 COI/外部参赛政策自查 → 经 HR/合规或 PICO 开发者关系官方渠道取得书面口径（问询要点与草稿可由 Claude 泳道起草，**对外发送属外部发送，必须用户授权**）→ 书面选择路径：
   - **A**：正常参评并申领奖金/硬件（以合规批准为前提）；
   - **B**：仅做非评奖开源贡献与 Vibe Lab 免费展示，不申领任何奖金/硬件；
   - **C**：与符合资格的外部独立开发者/学生团队组队，由合格成员任团队代表与收款人（全球赛区尤其需要美/加（除魁北克）/EU-EEA/英/瑞士/土耳其合法居民）。
2. 书面结论落地前，第 8 节计划中所有「提交/报名/发布」节点保持冻结；台账只推进不依赖该结论的备料（代码稳定、soak、视频、素材、文案、隐私政策、零泄露）。
3. 任何对外材料零内部信息：不使用未公开业务资料、内部系统链接、内部群消息原文、同事姓名；演示只用脱敏测试仓库与合成/Demo 数据；发布前过 `scripts/zero-leak-audit.sh` 与人工隐私 contact sheet（[`handoff/GAPS_ideas-ecosystem.md`](handoff/GAPS_ideas-ecosystem.md) M2/M3）。
4. Agent 可做的上限：把材料做到「可提交」、把表单字段整理成可粘贴草稿、起草问询与文案；**「已提交」只能由用户本人完成**（[CP] 第 251 行同口径）。

---

## 3. 中国区 PICO Space Program 2026（主赛）

官方入口：<https://spaceprogram-cn.picoxr.com/>（[LIVE-04] HTTP 200）；规则 PDF：<https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf>（[LIVE-04] 可达，`application/pdf`；全文 8 页已于 2026-12-04 提取核对，见 [PC] 来源 2）。

### 3.1 奖项与评分（官网卡片 + 规则 PDF 双重核验）

| 奖项 | 赛道 | 名额 | 单组奖励 |
| :--- | :--- | :---: | :--- |
| 最佳 PICO Spatial 空间应用 | PICO Spatial（Android Spatial SDK / Kotlin） | 2 | ¥60,000 + PICO Space Pro ×1 |
| 最佳 Unity 空间应用 | Unity Spatial（PICO Unity SDK 的 Spatial 开发模式） | 2 | ¥20,000 + Space Pro ×1 |
| 最佳沉浸体验内容 | OpenXR（Unity / Unreal 全沉浸） | 2 | ¥20,000 + Space Pro ×1 |
| 优秀 PICO Spatial 空间应用 | PICO Spatial | 5 | ¥10,000 |
| 最佳创意创作者 | 跨赛道（设计/产品/学生等，路演评选，学生优先） | 5 | ¥10,000 |

上表五行与规则 PDF 第 6 页奖项表（图片表格，2026-12-04 重新下载 PDF 并渲染该页逐格核对）完全一致：现金单价×数量合计为 **¥300,000**，非现金奖励为 6 台 Swan（三个赛道头奖各每组一台）。官网首页头条口径是「总奖金池 & 硬件福利 **￥462,400 +**」，并注明包含「多项赛道现金奖、PICO Space Pro 设备赠予与 PICO 开发者专属周边」；即 ¥462,400 是含硬件与周边的合并口径，PDF 奖项表未逐项列出其余构成，引用时不得把上表五行直接相加当作 ¥462,400 的明细。头条数字与官方生态推荐来源为（[CA] 第一节；[PC] 结论 3；中国区官网 2026-12-04 抓取 HTTP 200）。评分六维 100 分：创新 25、功能设计 25、界面视觉 15、交互体验 15（评分表明确「多窗口是基本要求」）、完成度 10（含「开源、可被其他开发者二次开发会有额外加分」）、路演表现 10（[CA] 第二节；规则 PDF 第 5 页评分表）。

### 3.2 赛道口径（规则 PDF 精确定义）

- **Android 空间应用**：Android Spatial SDK（Kotlin）→ PICO Spatial 赛道。本矩阵中 GazeDrop / NetSight / HoloVoice / WordSpace / Persona 集成层 / Buffin 的 PICO 模块均属此形态。
- **Unity 空间应用**：PICO Unity SDK 的 PICO Spatial 模式 → Unity 空间赛道（本批候选无此形态成品）。
- **Unity XR / Unreal XR 应用**：OpenXR 或 PICO XR 全沉浸模式 → 沉浸内容赛道；该赛道**不强制** Shared Space/多窗口。
- 同一作品按主要技术栈只选一条赛道，不得以相同内容跨赛道重复领奖；交叉归属由主办方评审前确认。**允许同一团队提交多份不同作品**，每份独立满足要求，提交数量不直接决定获奖资格（[PC] 第一节）。
- **Neon Coaster 的形态风险**：Three.js/WebXR + 薄 Android 壳（`android/app` 仅依赖 androidx core/appcompat，未见 Spatial SDK 或 Unity/Unreal 依赖，见 [PC] 第一节与本机只读核验），按规则字面不属于三条 SDK 赛道任一形态；能否以 WebXR 运行时作品参评**必须取得官方社群/工单书面答复**（`?`），在此之前不计入主力作品。

### 3.3 提交材料与素材规格（规则 PDF 第 4 页）

| 材料 | 精确要求 | 本批现状摘要 |
| :--- | :--- | :--- |
| 参赛信息 | 作品名、团队/联系人、赛道、技术栈、内容分类；1–4 人组队，仅组长报名 | 报名字段含姓名/手机号/微信/邮箱/100 字创意等，**只能用户本人填写**（[G-IDEAS] M2） |
| 可体验版本 | 可安装运行包、依赖项、所需账号/测试条件、操作说明 | 四个主力仓均有 APK 产物，但签名多为 debug 证书、版本链未对齐（见 6.2） |
| 代码及版本 | **GitHub 仓库地址 + 参赛版本 Commit ID** + 版本名/版本说明 + 构建维护说明 | 五个公开仓 remote 真实；参赛 Commit 均未锁定、未打 `contest-cn-2026` tag |
| 作品介绍 | 一句话简介、应用简介、内容标签、特性标签 | 四份 `CONTEST_SUBMISSION_KIT.md` 有草稿，但其中视频时长勾选与实测不符，需修正（[G-IDEAS] M2） |
| 平台素材·图标 | JPG/JPEG，**1024×1024，单文件 ≤4MB** | GazeDrop 移交包 4 张投稿 JPG 已核验尺寸/大小合规、EXIF 移除；其余仓待按同标准终验 |
| 平台素材·海报 | 16:9 **2560×1440** 与 1:1 **1024×1024**，均 JPG/JPEG、单文件 ≤5MB | 四仓 assets 均有精确尺寸宽/方海报（[G-IDEAS] M3）；Neon 建议改用实机截图重制 |
| 详情页图 | 至少 1 张，JPG/JPEG/PNG，16:9，2560×1440，≤5MB | 每仓目前仅 1 张宽海报，**缺 4–7 张合规截图组**（[G-IDEAS] M3） |
| 详情页视频 | 选填 | 现有 Release 展示片仅 4.3–10.3 秒，无 <3 分钟完整实录成片 |
| 创作过程 | AI IDE、主要模型、说明；可附 PICO CLI 使用记录 | 待每作品整理（Claude 可起草） |
| 迭代证明 | 曾获奖/已发布作品须提供历史版本、获奖情况与差异说明 | Persona 须按「既有开源项目重大空间化升级」写差异；Neon/GazeDrop/NetSight 有公开 Release 与 IP 改名迭代 |

> 两套图标不要混淆：赛事/VibeLab 上传素材是 **JPG 位图海报式图标**（上表）；包体合规 `PXRC-Package-R1001` 是 **1024×1024 分层立体 PNG、内切圆背景 `alpha == 255` 零透明、无烘焙阴影**（[`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md) 第二节、[CA] 准则 5）。两者都要备。

### 3.4 六条统一准入门槛（任一不满足不进入正式评分）

1. 可正常安装、启动、退出，适用时可恢复运行；
2. 核心功能真实可用、能完成主要流程，不是静态画面或不可操作界面；
3. **连续运行 30 分钟无崩溃、卡死或数据丢失**（短时体验可通过重复完整体验验证）；
4. 无阻断主流程的严重问题；
5. 无侵权内容、恶意代码或明显隐私风险；
6. 材料齐全，私有库满足指定服务访问要求（Deploy Key / 协作者）。

来源：规则 PDF 第 5 页（[PC] 第一节）。**当前全机无任何 1800 秒 soak 报告**，`spacepro xr soak-test` 已就绪但未产出（[G-IDEAS] M2；[`handoff/MASTER_BACKLOG.md`](handoff/MASTER_BACKLOG.md) T57）。

### 3.5 获奖后义务与版权口径（容易被忽略）

- 获奖者**必须以真实信息注册 Vibe Lab 并发布获奖作品**、保持可下载、配合标注；未按期注册/发布或擅自下架的，PICO 有权要求收到退款通知起 **15 个工作日内全额退还奖金**，未发奖金可不发。
- 奖金由 PICO 依法代扣个税；**团队每位获奖者都需提供姓名与身份证号**。
- 入选后 PICO 及关联公司获全球、免费、非独占、可转授权的作品使用/发布/展示/传播/复制/改编许可（至著作权保护期届满），尊重署名权。
- 同一作品仅参与一次评审；已在其他赛事（**含 PICO 商店年度评选**）获奖的同一版本不得重复参评，重大迭代并附差异说明后可参评。
- 私有库配只读 Deploy Key 供云打包/评审读取，**不构成著作权转让、不强制开源**；开源与可二次开发是加分项而非准入项。

来源：规则 PDF 第 6–8 页（[PC] 结论 4）。

### 3.6 报名系统现状（截至 2026-12-04）

官网「立即报名/报名参赛/真机预约」按钮为 JS 驱动；调研从前端 chunk 实证报名接口为站内表单（`/api/register`、`/api/submit/check`、`/api/submit`），真机预约是另一个飞书 Base。本机浏览器历史与各 Agent Profile 中无大赛站访问/提交记录，`officialSubmissionMade=false`、`publicVibeLabUpload=false`（[G-IDEAS] M2；[CP] 第 251 行）。**报名表单实际跳转 URL、是否要求先绑定开发者账号，需用户本人用浏览器登录核验（待实测）**，Agent 不代点提交。

---

## 4. 第十一届金陀螺奖（紧急窗口：2026-12-06 截止）

- 主办：VR 陀螺、游戏陀螺联合主办，陀螺科技牵头；已办十届、累计近万家企业/项目参与；2026-11-03 启动，围绕 XR 设 **14 个细分奖项**，评审维度为技术创新、产品体验与应用价值（[LIVE-04] 启动文 `vrtuoluo.cn/546329.html`，2026-12-04 实时抓取；本次复核另读取启动文内嵌官方评选长图）。
- **官方流程时间线（启动文长图「评选流程」卡，2026-12-04 读图核验）**：参评报名「即日起——12 月 6 日」资料录入；入围初选 **12 月 7 日–12 月 13 日**（作品审核与初选）；专家评审 **12 月 14 日–12 月 21 日**；公布获奖名单 **2027 年 1 月初**（同图「奖项公示」段另有「最终获奖名单年底将于线上公布」表述，两处口径以流程卡的 2027 年 1 月初更具体）。
- **启动长图列出的 14 个 XR 类目（逐个数过，与「14 个细分奖项」一致）**：年度最佳 AI 眼镜、年度最佳 AI+AR 眼镜、年度最佳 VR/MR 硬件、年度最佳 AR 光学、年度最佳 XR 机器人遥操作数采奖、年度最佳 XR 技术创新、年度最佳 XR 微显示技术、年度最佳 AI 3D 应用、年度人气 VR/MR 游戏、年度最佳虚拟现实电影奖、年度最佳 XR LBE 大空间内容、VR/AR 创新之星、VR/AR 卓越贡献企业、年度 VR/AR 影响力企业。注意：11-27 倒计时文正文使用「年度最佳 VR/AR 新游」这一名称（与长图「年度人气 VR/MR 游戏」措辞不同），报名表单实际类目名仍需登录核验。
- **报名截止 2026-12-06**：倒计时文（2026-11-27，标题「倒计时 10 天」）原文「报名通道截止至12月6日，有意参评的企业与团队可以抓紧时间提交申报材料，点击下方图片『码上报名』」（[LIVE-04] `vrtuoluo.net/546549.html`）。
- 已公开参评动向：**PICO Space Pro 已参评「年度最佳 VR/MR 硬件」「年度最佳 XR 机器人遥操作数采奖」**；内容类已有多部 VR 影视/LBE/新游作品参评；技术/应用类含「年度最佳 XR 技术创新」「年度最佳 AI 3D 应用」「VR/AR 创新之星」等类目（[LIVE-04] 倒计时文；[PC] 第三节）。
- 本矩阵候选的申报映射（下表类目名优先采用倒计时文正文用词；启动长图 14 类目名已核验，差异见上条；**报名表单当年实际类目名称仍待登录核验（待实测）**）：

| 候选作品 | 建议类目 | 可复用材料 | 紧急度 / 前置 |
| :--- | :--- | :--- | :--- |
| Neon Coaster | 年度最佳 VR/AR 新游（倒计时文名称；启动长图对应「年度人气 VR/MR 游戏」） | 现有 10.3s 真实 Ride 片、`vibelab.yaml`（在 `android/vibelab.yaml`）、三路线/雨线城素材；半天可整理 | 最高：12-06 截止；需申报主体信息与用户授权；IP 改名口径需先统一 |
| NetSight | 年度最佳 XR 技术创新 | 真实协议雷达/多窗口/预检 5/5 证据、调研文档 | 高：材料复用参赛包；需 COI 口径 |
| HoloVoice | 年度最佳 AI 3D 应用（或 XR 技术创新） | 端侧离线多模型/声纹/双语字幕叙事、benchmark 文档 | 中：模型与实测指标待补 |
| GazeDrop | VR/AR 创新之星 / XR 技术创新 | 对视配对+X25519 印记+同意门禁、移交包核验 | 中：需去 IP 化后再对外 |

- 报名入口为文章内二维码与「阅读原文」（「码上报名」）；评审与颁奖时间已由启动长图核验（初选 12/7–12/13、专家评审 12/14–12/21、获奖名单 2027 年 1 月初）；具体表单地址、**12-06 后是否接受补报或延期、申报主体要求**仍待核验（[PC] 待验证 2；2026-12-04 复核两篇原文与启动长图，两篇页面均 HTTP 200）。主办方公开投稿/商务联系方式见两篇文章页脚与 [PC] 来源 16/17，本台账不转录个人联系方式。
- **顺序风险（已按官方时间线收窄）**：金陀螺与 PICO 中国区是不同赛事、材料可复用；但中国区规则禁止「已在其他赛事获奖的同一版本」重复参评。按启动长图流程，金陀螺 12/7–12/13 是入围初选（审核与初选，不等于获奖）、12/14–12/21 专家评审、获奖名单 2027 年 1 月初才公布——**晚于中国区 12-19 截止与 12-26 决赛**，本周期不存在「金陀螺先获奖、同一版本再投中国区」的时间冲突；该条款对 2027 届或重大迭代版本仍需注意（若某版本先在其他赛事获奖，投下一届中国区须附迭代差异说明或先向主办方确认）。
- 金陀螺是行业荣誉与媒体曝光通道（2023 年 PixelHack 曾获第八届金陀螺「年度创新 VR 游戏奖」并同年拿 PICO 中国冠军，形成背书组合，见 [PC] 第三节），通常无高额现金；申报动作同样受第 2 节 COI 闸门约束。

---

## 5. 全球 Devpost「Build with AI」PICO Space Program（截止 2027-02-01）

官方页：<https://pico-space-program.devpost.com/>（[LIVE-04] 浏览器 UA 实测 HTTP 200；脚本抓取曾遇 Cloudflare，规则细节经两篇 2026-11 媒体深度报道转述，[PC] 第二节、[CP] §1.8）。**2026-12-04 04:25 事实核查步直接抓取 `/rules` 官方规则全文（HTTP 200）并逐条核对**：时间线（注册与提交 2026-11-18 06:00 PT – 2027-02-01 12:00 PT；评审 2/1 12:00–2/15 17:00 PT；获奖「On or around February 25, 2027 (2:00 pm PT)」）；Sponsor 兼 Administrator 为 **XR Bootcamp GmbH（Gartenstr 1, Potsdam, Germany）**，PICO（Pico Immersive Pte. Ltd. 及其关联方）仅为品牌与软硬件伙伴、明确不是 sponsor/administrator、不参与评审与奖金发放；COI 排除范围含 Promotion Entities（Sponsor、Administrator、PICO 及其关联方）的员工/代表/代理及其直系亲属（配偶、子女/继子女、父母/继父母、兄弟姐妹/继兄弟姐妹）与同住成员（同年同住≥3 个月）、任何评委及其雇主、上述机构的母子/关联公司，以及 Sponsor 裁量认定的真实或表面利益冲突；资格为 18 岁以上且合法居住于美/加（除魁北克）/EU 成员国/EEA/英/瑞士/土耳其及阿尔巴尼亚、安道尔、亚美尼亚、波黑、格鲁吉亚、科索沃、摩尔多瓦、摩纳哥、黑山、北马其顿、圣马力诺、塞尔维亚、乌克兰（**清单无中国大陆**），团队代表须为合格个人、可含 Non-Eligible Team Members；每人最多 5 份实质不同作品；视频 <3 分钟、必须展示 PICO 平台或官方 Emulator 真实运行并公开上传 YouTube；私有仓须加 `@picospaceprogram-judge` 只读协作者；第 8 节奖金表合计 **$50,000**，San Jose 决赛邀请列为 2027 年 2 月的项目福利。

| 项 | 口径 |
| :--- | :--- |
| 法律主体 | **XR Bootcamp GmbH（德国波茨坦）是唯一赞助商与主办方/奖金发放方**；Pico Immersive Pte. Ltd. 仅为品牌与软硬件合作伙伴，不参与评审与发奖；评委含 2 名 ByteDance 员工及 Unity、NVIDIA、AMD 代表与 Khronos 主席 |
| 时间 | 2026-11-18 06:00 PT 开放；**2027-02-01 12:00 PT 截止**；2/1–2/15 评审；约 2/25 公布；2027 Q1 San Jose 决赛（≤20 组，北美/欧洲入围者差旅有支持） |
| 奖池 | **$50,000 / 32 奖**：Android Track 1st $10,000、Runner-up $5,000、8×HM $1,000；Unity Track 1st $5,000、Runner-up $2,000、8×HM $1,000；Frontier Models / Agentic Workflow / Mobile App Port / XR App Port 四专项各 $1,500+$1,000；Most Viral on Social 4×$500 |
| Stage 1 准入 | GitHub 仓库（公开；私有须加 `@picospaceprogram-judge` 只读协作者，含源码、资源、**开源许可证**、构建/运行指南）；可安装 APK（GitHub Release 附件或评审期持续可访问直链）；**<3 分钟 YouTube 公开视频，必须 PICO 平台或官方 Emulator 真实实录，禁止纯 AI 概念片**；文字说明创意来源、赛道、AI 编程代理与前沿模型、演进规划 |
| Stage 2 评分 | Innovation & Creativity 25%、Spatial Experience Design 25%、Technical Implementation 25%、Polish & Presentation 25% |
| 提交数量 | 每人最多 5 份实质不同作品；可全新/移植/重大更新（移植或更新须建于 2026-11-18 之后）；注册者有 $100+ 前沿模型额度、导师与 Discord |
| 地域资格 | 年满 18 岁；合法居住于美国、加拿大（魁北克除外）、EU/EEA、英国、瑞士、土耳其及规则列明地区；**中国大陆不在合格地区**；非合格地区成员可加入团队协同，但团队代表须合格、现金仅向合格成员发放 |
| COI | 明确排除 XR Bootcamp、Pico Immersive/ByteDance 及关联实体在职员工、代表、代理、评委及其直系亲属/同住成员角逐现金奖（见第 2 节） |

**本矩阵的全球线分配（备料可与中国区复用，顺序上先投中国区 12/19、后投全球 2/1 更安全**，避免「先拿海外奖再投中国区」触发同版重复获奖限制，[PC] 点子 3）：

| 作品 | Devpost 目标 | 资格/合规前置 |
| :--- | :--- | :--- |
| HoloVoice | Android Track + Best Use of Frontier Models | COI；大陆资格需合格代表或定位非评奖展示 |
| GazeDrop | Android Track + Best Use of Agentic Workflow + Most Viral | 同上；社媒帖带 `#PICOSpaceProgram` 并标注 PICO（X/LinkedIn/Instagram/TikTok/YouTube，2027-02-02 快照公开互动） |
| NetSight | Android Track + Best Mobile App Port | 同上 |
| Persona | Best Mobile App Port + Best Agentic Workflow | 上游权属/许可证；PR 合并与脱敏演示 |
| Neon Coaster | 技术栈不匹配 Android/Unity 赛道（WebXR）；可作 Most Viral 素材；主攻 Meta VR Start 2027（Web 栈占 2026 届 34.6%，[PC] 第五节） | — |
| 全部作品 | 4 条社媒帖冲 Most Viral（4×$500，门槛最低） | 现金奖仍要求 Section 3 合格身份 |

---

## 6. 社区视频激励（赛事之外的现金与流量通道）

规则来自 [`research/claude-sweep/creator-platforms.md`](research/claude-sweep/creator-platforms.md) §1.6（基于官方活动帖与 BBS 公开接口核验，2026-12-04）；**活动帖固定 URL、指定版块与话题标签在发布前需用浏览器登录 PICO 论坛按官方五步流程复核（待实测）**；员工参与限制并入第 2 节 COI。

| 通道 | 内容要求 | 奖励 | 节奏/截止 | 与本台账作品的关系 |
| :--- | :--- | :--- | :--- | :--- |
| **A. PICO 社区帖子激励（月度长期）** | 必须与 PICO Space Pro 相关的**原创视频**并在 PICO 论坛同步发帖；外站覆盖抖音、B 站、小红书、微信视频号，四平台数据独立计算 | 抖音钱包现金 **¥10 保底/稿（每月限 2 次）** + 按外站 **30 日播放量 ¥30–5000/平台**阶梯；论坛赞/藏/评与加精另有资源倾斜 | 每月 **1–7 日**提交上月数据截图；需自建数据归档表（平台/链接/发布日/30 日播放/截图） | 各作品 <3 分钟实录切片 + 15–60s 钩子切片可按月投递；台账 T66 传播素材包对应 |
| **B. Space Pro 花样开箱创作活动（第 1 期，限时）** | **≥3 分钟开箱/初体验视频，必须配音+字幕，必须用 PICO Space Pro 拍摄**；按官方五步：拍视频→带指定话题→论坛指定版块发帖→至少同步 1 个社媒平台→提交活动表单 | 投稿即 **¥100 保底**；论坛帖加精额外 **¥200**；四社媒按 30 日播放各给 **¥30–5000** 阶梯，官方单稿示例最高 **¥6800** | 投稿 **2027-01-04 12:00 CST**；播放截图 **2027-02-03 12:00** 前 | 12 月开发期的真机首用/三屏/field report 素材可剪；与 12-19 参赛片不同（需开箱/初体验叙事），可在 1 月初补投 |
| **C. PICO 视频创作者激励计划（长期 B 端）** | 面向 VR 内容机构/技术公司/创作者/MCN；收互动叙事、互动演出、6DoF/3DoF/VR180 内容 | 制作资金、设备、流量、发行、技术指导与稳定收益（一事一议）；官方口径 2 万+ 全景视频创作者、400+ 合作方 | 长期开放，入口在 PICO 开发者分发页 | HoloVoice 字幕/Story 叙事能力、未来 VR180 内容线；申报主体与 COI 由用户决定 |
| **D. Devpost Most Viral on Social** | X/LinkedIn/Instagram/TikTok/YouTube 公开展示帖，带 `#PICOSpaceProgram` 并标注 PICO | 4× **$500** | 2027-02-02 快照互动 | 中国区提交后即可同步发英文切片；现金资格受地域/COI 限制 |
| 历史样本（机制参考） | 「PICO 中国山海游漂流瓶计划」空间视频挑战赛（2024-09–2025-01，≤10 分钟含空间视频，一等 ¥10,000）；PICO×DeoVR「IF YOU WERE HERE」（2025-12–2026-01，已结束，$3,000/$1,500/$1,000） | — | 已结束 | 评分与投稿链路样本，不占用当前窗口 |

发布纪律：所有外发视频/帖子先过隐私 contact sheet 与零泄露扫描；不出现设备序列号（如需展示用 `PB3110****` 式脱敏）、内网地址、Wi-Fi 信息、真实对话、密钥、内部域名与同事信息；发布动作由用户本人授权执行（[`handoff/MASTER_BACKLOG.md`](handoff/MASTER_BACKLOG.md) T66）。

---

## 7. 候选作品台账

### 7.1 总表（版本与 HEAD 为 2026-12-04 本机只读核验；仓库事实另见 [PC] 来源 26 与 [G-IDEAS] M2）

| # | 作品 | 仓库 / 包名 / 当前版本（只读核验） | 拟投赛道 | Owner（主责分工） | 台账状态 |
| :-: | :--- | :--- | :--- | :--- | :--- |
| 1 | **GazeDrop XR**（注视配对互传 + 扫描档案 + 胶囊副窗） | 公开仓 `github.com/Boulea7/gazedrop-xr`；`dev.gazedrop.xr` 0.1.0 (vc1)；HEAD `2693df6`（12-04 03:12「preview and consent to paired text excerpts」），工作区干净 | CN **PICO Spatial 主攻候选**；Global Android + Agentic Workflow + Most Viral | 用户（COI/账号/提交）；Codex 主会话（代码/构建）；Claude 泳道（台账/soak/材料/评审）；仓库归属 Boulea7 公开账号 | 备料最扎实（移交包 A 已全新构建核验），**零报名、零 soak、无合格成片、签名为 debug、IP 词待清** |
| 2 | **NetSight MR**（真实局域网设备雷达 + 协议适配 + 视频副窗） | 公开仓 `github.com/Boulea7/netsight-mr`；`dev.netsight.mr` 0.2.0 (vc2)；HEAD `c0b3339`（12-04 02:51），干净 | CN **PICO Spatial 头号主攻候选**（[PC] 与 [G-IDEAS] M3 均建议高奖档首选）；Global Android + Mobile App Port | 同上 | 素材/预检最全（preflight 5/5）、创新故事最硬；**T40 主线决策未出、真实设备闭环未配对、soak/成片缺、Kiroshi 品牌词待清** |
| 3 | **HoloVoice XR**（端侧离线 ASR/声纹/双语翻译 + 转写副窗） | 公开仓 `github.com/Boulea7/holovoice-xr`；`dev.holovoice.xr` 0.1.0（debug 后缀），Release v0.2.0 资产为 `release-unsigned.apk`；HEAD `4b3400c`（12-04 03:47），干净 | CN PICO Spatial 梯队（AI+无障碍叙事）；Global Android + **Best Use of Frontier Models** | 同上 | 差异化最强、代码今日仍在提交；**机上包为 `dev.holovoice.xr.debug` 0.1.0-debug（2026-12-04 04:20 只读 adb 复核：lastUpdate 03:47:55，当天有重装；[G-IDEAS] W1 早前哈希比对曾落后约 6 个提交，当前机上包与 HEAD `4b3400c` 的提交映射待哈希比对/待实测）、Release v0.2.0 签名不合格（`holovoice-xr-v0.2.0-release-unsigned.apk` 已在 GitHub Release 资产中复核）、模型预置/权限/6 场景验收未做、soak/成片缺** |
| 4 | **Neon Coaster XR**（90fps WebXR 过山车 + MR 座舱） | 公开仓 `github.com/Boulea7/neon-coaster-xr`；`dev.neoncoaster.xr` 0.1.0 (vc1)；HEAD `a82d811`（12-04 03:17），干净；已有 `vibelab.yaml` | **金陀螺「年度最佳 VR/AR 新游」（12-06 紧急）**；Vibe Lab/商店发行；Meta VR Start 2027；CN Space Program 赛道资格 `?` | 同上 | 完成度与卖相最好、现有真实片最长（10.3s）；**2077 改名只在功能分支未合 main、90fps 未实测、签名 debug、CN 赛道形态待官方答复** |
| 5 | **WordSpace**（SM-2 空间单词卡 + 可选砍词小游戏） | 本机新仓 `wordspace-xr`：Gradle/Spatial Compose 工程已初始化，**main 尚无 commit**、12 个未提交文件；`applicationId` 仍为占位 `com.example.spacepro`；W27 进行中（[BOARD](BOARD.md) W27） | CN PICO Spatial / 最佳创意创作者（第二梯队）；Global Android（2027 届更稳） | Claude 泳道 W27（实现）；用户（发布决策/账号） | 规格与路线明确（ECDICT MIT 词库 + SM-2 + 单测，[CM] Top3）；**无 commit/APK/素材/视频/soak，15 天内成参赛包风险高，列为备选不占首批** |
| 6 | **Meme Museum / 抽象名画馆**（原创黄团 + 名画梗修复） | 本机 `meme-museum-xr/` 仅有 `docs/`、`tools/`、`web/` 骨架与根目录 `ASSET_CREDITS.md`（2026-12-04 只读列目录复核），**无 git 仓、无 Android 工程**；brainstorm v01 综合评分 27.2/30（[VRGM] Top1，9.7/8.4/9.1） | 2027 届 CN/Global；梗时间窗传播；不进 12-19 | Claude 泳道（规格已成）；未立项 | 概念与 IP 策略完成（原创「黄团」，不用奶蛙/奶龙名称形象）；**无代码，不具备参赛条件** |
| 7 | **Persona SpacePro 集成**（多 Agent 驾驶舱 + 空间窗口/审批胶囊） | 上游公开仓 `github.com/nwverse/persona`（约 504 stars）；本机集成工作副本；PR `#21972` 为 DRAFT/CONFLICTING（[G-IDEAS] M2） | CN 以「既有开源项目重大空间化升级」参评（梯队 D，须写差异+Commit）；Global Mobile App Port + Agentic Workflow | 上游 nwverse（权属/许可证）；Codex/Claude（集成与评审）；用户（报名主体/COI） | 社区验证成熟；**PR 冲突无 CI、Persona 有 3 个 ANR、机上旧包、演示须 mock Agent+脱敏、既往参赛获奖史待查** |
| 8 | **Buffin**（E2EE 空间 Agent 编排 + 3D 拓扑 + Diff 副窗） | 私有仓 `github.com/buffin-ai/buffin`（约 13 stars）；`apps/pico-apk` 有 release/debug APK；PR `#569` OPEN | CN PICO Spatial（私有库+Deploy Key 可参赛，**无开源加分**）；Global Android（私有须加 judge 协作者） | buffin-ai 组织（用户侧）；Codex；用户（开源决策/COI） | 视觉/交互上限高；**是否公开 PICO 层未定、零泄露审计与签名待核、soak/成片缺** |
| — | **OpenLark XR 客户端** | 各在途 PR（如 OpenLark `#4304`） | **不建议独立投任何带奖金的 PICO/字节系赛事**；仅作 HoloVoice/Persona 演示中的脱敏集成场景，或完成独立合规后走非评奖 Vibe Lab | Codex；用户（合规） | 飞书/Lark 品牌与 API 条款、真实登录态脱敏、COI 三重风险叠加（[PC] 对现有项目的启示；[CA] 第五节） |
| — | **pico-space-pro-kit（`spacepro` CLI + MCP + spatial-lint）** | 本仓库（Boulea7/pico-space-pro-kit），主 checkout 归 Codex 只读参照 | **工具链层，不能作为应用参赛**；作为全部作品的验收/证据底座与开源加分证据 | Claude+Codex 共建 | `doctor/preflight`、`xr soak-test`、`tools/spatial-lint`、`scripts/zero-leak-audit.sh` 已在；soak CLI 真实端到端执行证据与 pico-cli 版本兼容矩阵待补（[G-CONN] 媒体/采集节） |

**储备候选（规格或 examples 已存在，面向 2027 届与 Vibe Lab 矩阵，不占 12-19 首批）**：TraceSpace 空间临摹台（由 kit `examples/tracing-table` 产品化，[CM] m02，被评估为 12-19 最稳 S 级之一）、OpenStereo 立体放映（`examples/stereo-viewer`，MiDaS 端侧估深已真机切片验证）、SpatialFiles（m04）、ColorSpace（m05）、Coaster Comfort（m06）、meme-beat 梗节奏舞池（[VRGM] v03）、黄团嘴替（v08，串 Persona/Buffin+HoloVoice+GazeDrop）、雾堡魔法集群（v05/v10）。来源：[`research/claude-brainstorm/clones-money.md`](research/claude-brainstorm/clones-money.md) 第一批表、[`research/claude-brainstorm/vr-games-memes.md`](research/claude-brainstorm/vr-games-memes.md)。

### 7.2 七项就绪检查矩阵（任务指定清单；证据口径见 7.3 与第 8 节）

| 检查项 | GazeDrop | NetSight | HoloVoice | Neon Coaster | WordSpace | Meme Museum | Persona | Buffin |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| ① Vibe Lab 上架（获奖强制在架；参赛前缀 `【PICO Space Program 参赛作品】`；当前均未提交） | N | N | N | P（`vibelab.yaml` 在，未上传；赛道资格 `?`） | N | N | N（集成版未发布） | N（私有未发布） |
| ② 多窗口协同（空间赛道「基本要求」：独立 Subwindow/副窗真实协同） | P（Capsule 副窗代码在；同意流今日合入；真机闭环待验） | P（VideoStream 独立视频副窗；真实 RTSP/ONVIF 流与手柄锁定待验；T40 决策） | P（Transcript 独立转写窗；6 场景佩戴验收未做） | `?`（全屏沉浸无多窗；若归沉浸内容赛道则不强制） | N（规划多窗模板） | N（仅规格） | P（远程桌面拆窗/审批胶囊；3 ANR 待修） | P（Diff 副窗+拓扑；PR 在途） |
| ③ 30 分钟 soak 报告（规则准入第 3 条；`spacepro xr soak-test --duration 1800`） | N | N | N | N（90fps 持续帧率亦未实测） | N | N | N（ANR 史，T57） | N |
| ④ <3 分钟真实实录成片（ffprobe <180s；禁 AI 概念片；现有 Release 片 4.3–10.3s 均不构成完整 pitch） | N（现有 6.2s；KIT 的 2:40 勾选失实） | N（4.3s） | N（5.7s） | P（10.3s 真实片可作素材，需扩成完整叙事） | N | N | P（kit v0.3.0 49.8s 七应用实拍与 hub_tour 素材可剪） | P（PR/kit 实拍素材有，无参赛成片） |
| ⑤ 海报 2560×1440（+1024² 方图；赛事 JPG ≤5MB；另需 R1001 1024 PNG 包体图标） | Y（移交包 4 张 JPG 规格/EXIF 已验；R1001 源具备） | Y（宽/方海报齐；preflight 5/5） | Y（海报齐；4–7 张详情截图组缺） | P（尺寸合规；建议实机截图重制） | N | N | `?`（未在四仓审计范围） | `?` |
| ⑥ Commit/APK 锁定（参赛 Commit ID + `contest-cn-2026` tag + Release APK + SHA256 + 非 debug 签名） | P（包 A 全新构建成功、26.58MB、16KB/arm64/v2 通过；对应旧 commit，HEAD 已前进；签名为 debug 证书） | P（v0.2.0 APK 与机上 0.2.0 一致；debug 签名；Commit 映射待锁，建议 v0.2.1） | P（Release v0.2.0 为 unsigned 验签失败；机上 debug 包落后；需 v0.2.1） | P（v0.1.0 debug 签名；改名提交仅在功能分支；机上包与 PR 包不一致） | N（无 commit/APK；applicationId 占位） | N（无工程） | P（集成 APK 有；PR 冲突；版本随 PR 锁定） | P（pico-apk APK 有；签名/CI 待核） |
| ⑦ 开源（LICENSE 文本 + GitHub 识别；MIT/Apache + 插件接口文档拿加分；私有库可 Deploy Key 但无加分） | P（公开仓、根 LICENSE 为 MIT；2026-12-04 04:20 `gh api` 复核 GitHub 已识别 MIT） | P（LICENSE 为 MIT、GitHub 已识别；协议适配器插件文档待补） | P（LICENSE 为 MIT、GitHub 已识别；模型/ONNX/AAR 许可台账缺） | P（LICENSE 为 MIT、GitHub 已识别；README「100% 程序生成」与 CC0 台账矛盾待修） | P（规划 MIT + ECDICT MIT 词库；仓内尚无 LICENSE/commit） | N（规划新仓 MIT） | P（上游 nwverse 公开、GitHub 识别 MIT；fork/报名权属与集成版许可待确认） | N（当前私有；公开 PICO 层决策未定） |

矩阵证据基线：[G-IDEAS] M2/M3（视频时长实测、签名复验、素材规格、soak 为零、版本漂移）、[`handoff/MASTER_BACKLOG.md`](handoff/MASTER_BACKLOG.md) T39/T40/T44/T47/T56/T57/T66、[PC] 第四节项目启示、[LIVE-04] 本机 git/Gradle 只读核验。

### 7.3 逐作品判定备注（决策相关）

- **GazeDrop**：核心钩子（1.0s 对视锁定 → X25519 ECDH → 四符号印记 → `+40dp Z` 全息同意门禁 → 胶囊副窗 Diff/投递）是六维中创新 25 分与社媒传播的最强素材；今日 `2693df6` 已把「预览并同意配对文本摘录」合入，T44 指出的「同意流在 PR 中变死代码」风险正在收口，但**双设备真实印记一致与批准派发回执仍需真机/双机验收（待实测）**。对外材料必须先清除「歧路司/KIROSHI/2077」等他人商标词（代码字符串、`docs/PROTOCOL.md`、Release 标题均有残留，[G-IDEAS] M4）。
- **NetSight**：「零假数据真实协议雷达」在历届获奖谱系中无完全同构作品（[PC] 第三节类型规律），故事最硬；但 T40（P0）要求先出主线决策备忘录——恢复 MR 旗舰或诚实收敛电脑面板，**比赛材料不得宣传当前 PR 中不可演示的入口**；依赖真实局域网设备/RTSP 的路径必须配 Sim/Demo 数据源，保证评审在无设备环境 10 秒跑通闭环。soak 重点压 `netdeck-bridge` 长连接与视频副窗内存。
- **HoloVoice**：对应历届无障碍获奖母题（SignEcho、Simon Signs）与 Devpost Frontier Models 专项；参赛包必须写明测试条件（离线模型预置或一键推送脚本），避免评委因缺模型无法体验；需完成麦克风/相机运行时授权闭环、佩戴者声纹注册与 6 场景验收（[MB] T39 与 [G-IDEAS] W1 佩戴验收）；默认 `res/values/strings.xml` 为英文兜底，与「默认中文」要求有偏差。
- **Neon Coaster**：不硬塞 PICO 三赛道；12-06 金陀螺是边际成本最低的动作（复用现有片与海报）。IP 隔离是公开仓库生死线：改名「雨线城/Rainline City、魔导城堡/Arcane Castle」提交 `b38d093` 仅在 `feat/station-boarding`，需合入 main、重建 Release 与物料、清理仓库描述与旧 Release 标题（GitHub 写操作需用户授权；历史改写需授权，[MB] T47）。
- **WordSpace / Meme Museum**：两者都是「规格强、工程早」。WordSpace 有 W27 在途实现与 S 级工作量评估，若 12-10 前能出可装 APK + 多窗 + 短 soak，可作为第三/第四份提交（规则允许多作品）；Meme Museum 不赶 12-19，按 [VRGM] 的 Day 1–3 计划推进，瞄准 2027 届与梗时间窗。
- **Persona / Buffin**：不占首批报名名额，作为「工程成熟度/Agentic 叙事」梯队并行；Persona 须先解决 PR 冲突、ANR 与脱敏演示；Buffin 须先做开源决策与零泄露审计。两者若进入提交，同样受 COI 闸门约束。

### 7.4 锁定与回执登记区（执行时逐格回填；只记状态与哈希，不记凭据/身份证/手机号等敏感字段）

| 作品 | 参赛 Commit / tag | 交付 APK（版本 + SHA-256 前缀 + 签名证书） | 30min soak 报告 | 实录成片（路径/时长） | 素材包核验 | Vibe Lab 回执（app.id/状态/时间） | 官网报名回执（状态/时间） |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| GazeDrop | 候选 HEAD `2693df6`（未锁定；包 A 对应旧 bundle `47f25b7`/公开 `32332b8`）；tag 待打 | 包 A APK 26.58MB、v2 验证通过、16KB/arm64；当前为 debug 证书（指纹前缀 `98b0045e`），待规范化；SHA 待登记 | 待回填（`docs/soak/`） | 待回填（现有 Release 片 6.2s 不合格） | 4 张投稿 JPG 已验合规；终包待复验 | 未上传（`publicVibeLabUpload=false`） | 未报名（`officialSubmissionMade=false`） |
| NetSight | 候选 HEAD `c0b3339`（未锁定）；建议 v0.2.1 + tag | v0.2.0 APK 存在且机上已装；debug 证书；SHA 待登记 | 待回填 | 待回填（现有 4.3s） | 海报齐、preflight 5/5；截图组待补 | 未提交 | 未报名 |
| HoloVoice | 候选 HEAD `4b3400c`（未锁定）；建议 v0.2.1 | Release v0.2.0 资产 `holovoice-xr-v0.2.0-release-unsigned.apk`（35,273,827 字节，gh Release 复核）验签失败；机上 `dev.holovoice.xr.debug` 为 0.1.0-debug（04:20 只读 adb：lastUpdate 03:47:55；与 HEAD 映射待实测）；待规范签名重出 | 待回填 | 待回填（现有 Release 片 ffprobe 实测 5.667s） | 海报齐；模型/许可台账待补 | 未提交 | 未报名 |
| Neon Coaster | 候选 HEAD `a82d811`；改名提交 `b38d093` 在 `feat/station-boarding` 未合 main；锁定前须先合并/重建 | v0.1.0 debug APK；debug 证书；机上包与 PR 包不一致；SHA 待登记 | 待回填（含 90fps 帧率证据） | 现有 10.3s 真实片可作素材；完整片待剪 | `vibelab.yaml` 在；海报建议实机重制 | 未上传；CN 赛道资格待官方答复 | 未报名；金陀螺回执另记第 4 节 |
| WordSpace | 无 commit（main 空）；W27 推进中 | 无 APK（applicationId 占位 `com.example.spacepro`） | 不适用（未出包） | 无 | 无 | 无 | 无（12-19 备选） |
| Meme Museum | 无 git 工程 | 无 | 无 | 无 | 仅规格文档 | 无 | 无（瞄准 2027 届） |
| Persona | 随 PR `#21972` head（冲突中）；集成 Commit 待锁定 | 集成模块 release/debug APK 有；签名/哈希待核 | 待回填（先修 3 ANR） | 可剪 kit 49.8s 实拍素材 | 待核 | 未发布 | 未报名（梯队 D） |
| Buffin | 随 PR `#569` head；私有仓 | `apps/pico-apk` release/debug APK 有；签名待核 | 待回填 | 素材有、成片无 | 待核 | 未发布（开源决策未定） | 未报名 |

> 回填规则：每完成一项把对应格改为 `Y + 证据位置（仓库内相对路径或命令输出摘要）+ 日期`；外部回执只记录「已提交/已受理/驳回」状态与时间，表单中的姓名、身份证号、手机号、微信、邮箱、密码、Token 一律不写入本公开台账（获奖税务信息走官方表单与私有渠道）。

---

## 8. 12-04 → 12-19 逐日倒计时计划

> 执行前提：第 2 节 COI 结论未落地前，所有「提交/报名/发布」动作只备料不发出；头显操作仅限用户给出的时间窗口（头显正用于三屏日常，安装/启动/录屏需排窗，[BOARD](BOARD.md) 分工约定）。命令均来自本仓 kit 文档与脚本（[`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md)、[`handoff/GAPS_connectivity.md`](handoff/GAPS_connectivity.md)）。

| 日期 | 当日主线 | 具体动作 | Owner | 当日出口（完成判据） |
| :--- | :--- | :--- | :--- | :--- |
| **12-04 周五（D-15，今天）** | COI 启动 + 台账入库 + 金陀螺抢报决策 + 真机预约 | ① 用户完成 COI 自查并启动雇主合规/HR 或官方渠道问询（Claude 起草问询，发送需授权），书面选择 A/B/C；② 本台账入库，建每作品 `contest/` 材料目录与字段模板；③ 浏览器打开金陀螺文章二维码/专题，核验报名入口与 12-06 状态，决定申报作品与主体；④ 预约今天/明天/周日真机时段（自有设备，主要备协作方）；⑤ Claude 按 `scripts/zero-leak-audit.sh` 的模式（序列号/私网 IP/Token/密钥）对新文档做零泄露自检；⑥ Codex 确认四仓 HEAD/CI 与在途 PR 状态 | 用户（COI/决策/预约）；Claude（台账/草稿/扫描）；Codex（代码状态） | COI 路径有书面/口头推进记录；金陀螺报或不报有决定；台账文件落库 |
| **12-05 周六（D-14）** | 首批 soak + 金陀螺材料 | ① 用户给 60–90 分钟头显窗口，对 GazeDrop/NetSight 候选包跑 `spacepro xr soak-test --package <pkg> --duration 1800 --interval 20`，每 5 分钟操作一次核心闭环，JSON 存各仓 `docs/soak/` 并登记本台账；② 金陀螺申报材料定稿（Neon 优先），提交动作由用户本人执行；③ 真机开放日，补 GazeDrop 双机/眼手路径素材 | Claude 执行 soak/报告；用户给窗口与金陀螺提交；Codex 随修崩溃 | 至少 1 份 1800s soak JSON（Passed、PID 稳定、FATAL/ANR=0、PSS 无单调泄漏）或脚本化长测日志；金陀螺回执回填 |
| **12-06 周日（D-13）** | 金陀螺截止 + soak 续跑 + 首批录屏 | ① 金陀螺报名截止日：上午完成提交或确认延期/关闭状态并记录；② 对 HoloVoice/Neon 跑 soak 或「短时体验重复完整流程」脚本长测（如 GazeDrop 200 次收发循环）；③ 用 `spacepro xr capture-video`/系统录屏按分镜录 GazeDrop/NetSight 各 20–40s 头显视角素材（必须含多窗口同屏） | 用户（金陀螺提交）；Claude（soak/录屏） | 金陀螺状态闭环（已报/逾期/延期）；soak 矩阵覆盖主攻 2 件；首批 raw 素材归档 |
| **12-07 周一（D-12）** | 视频粗剪 + 文案与合规初稿 | ① 按 [CA] §6.2 的 2:45 节奏（0–15s 空间钩子→痛点→完整闭环→架构/AI 工作流→一条命令复现）粗剪每作品 ≤180s 真实片，`ffprobe` 核验时长/分辨率；② 修正四份 `CONTEST_SUBMISSION_KIT.md` 中与实测不符的视频勾选与时长声明；③ Claude 起草四作品中英双语隐私政策（权限用途与数据边界）；④ 出 IP 去标识逐文件补丁清单（GazeDrop/NetSight 文案、Neon 改名合并）交 Codex | Claude（剪辑/文案/隐私草案/补丁清单）；Codex（IP 补丁） | 每主攻作品 1 条粗剪片（<180s）；KIT 声明与实物一致；隐私政策草案 4 份 |
| **12-08 周二（D-11）** | 版本对齐与签名规范化 | ① 每作品选定参赛 Commit（优先已绿 CI 的最新提交重新出包，或明确 tag 映射），打 `contest-cn-2026` tag；② 生成专用 release keystore（密码入钥匙串/1Password，不入库），Gradle 改从 `keystore.properties`/环境变量读签名，缺省才回退 debug 并告警；③ clean `assembleRelease` 后 `apksigner verify --print-certs` 确认非 Android Debug 证书，复跑 zipalign/16KB（`readelf -l` 查 `p_align 0x4000`）与 `spacepro system preflight --json`；④ HoloVoice 出 v0.2.1 并装同版；⑤ 每作品材料目录成包（中英一句话/简介/标签/操作说明/测试条件/AI 工具与模型记录/许可署名/迭代说明） | Codex（Gradle/构建）；用户（keystore 密码保管、装机窗口）；Claude（材料包/核验） | 每主攻作品：tag + Release APK + SHA256 + 签名证书指纹登记入台账；头显装同版 |
| **12-09 周三（D-10）** | 素材终版与自动门禁 | ① 导出/核验赛事 JPG 四件套（图标 1024²≤4MB；宽海报 2560×1440、方海报 1024² 均 ≤5MB）与 4–7 张 2560×1440 详情截图；② R1001 三层 PNG 与密度图标桶导出；③ 视频终版导出并 ffprobe；④ 跑 `tools/spatial-lint`、`spacepro system preflight`、`scripts/zero-leak-audit.sh` 全绿，结果贴入提交说明 | Claude（素材/门禁）；Codex（lint 问题修复） | 每作品一份「提交包校验 JSON」（规格/时长/对齐/签名/泄露全 Y） |
| **12-10 周四（D-9）** | 开发者账号与 Vibe Lab 首提 | ① 用户本人注册/登录 developer-cn、完成个人组织与身份证实名（约 1 工作日）与财务信息；② 账号就绪后用 `pico-release-cli-cn init/add/commit/push`（先 `pico-cli tool list --format json` 确认区域可执行名）提交**首个主攻作品** Vibe Lab 云打包，描述首行带 `【PICO Space Program 参赛作品】`、`vibelab.yaml` 无占位符；私有仓配只读 Deploy Key；③ 跟踪云打包状态 | 用户（账号/实名/登录/提交点击）；Claude（命令与字段辅助、状态记录） | 开发者账号认证中/通过；首个 Vibe Lab 草稿 app.id 与状态回填台账 |
| **12-11 周五（D-8）** | 周末补测 + soak 报告归档 | ① 真机开放日：补录/补测未覆盖路径（NetSight 真实设备闭环或 Sim 模式、GazeDrop 双机印记、HoloVoice 权限与模型）；② 全部 soak JSON 整理为报告（含内存/热/电采样），登记台账 C3；③ Vibe Lab 云打包结果处理（驳回项当日修） | Claude（报告/复测）；用户（设备窗口）；Codex（修复） | 主攻 2–3 件 C3 转 Y；Vibe Lab 至少 1 件云打包通过 |
| **12-12 周六（D-7）** | 按六条准入模拟提审 + 社区切片 | ① 逐作品对照规则六条做模拟提审（安装/启动/主流程/30min 证据/严重问题/侵权隐私/材料齐全）；② 制作中英社区切片（15–60s 钩子 + 完整片），备 B 站/抖音/小红书/视频号/YouTube 文案与话题；③ 检查多窗口同屏证据与眼手/手柄/键鼠三路径降级 | Claude（模拟提审清单/切片）；Codex（问题修复） | 每作品一份模拟提审结论（通过/问题清单）；社区切片 ≥4 条待发 |
| **12-13 周日（D-6）** | 修复缓冲 + 金陀螺/预约回填 | ① 修复模拟提审问题并复验；② 金陀螺若有回执/补充材料要求当日处理；③ 周末真机最后补采；④ 核对社区激励活动规则页（登录 BBS 复核版块/话题/五步流程） | Claude+Codex；用户（外部回执） | 模拟问题清零或有书面豁免；社区发布计划排期（发布待授权） |
| **12-14 周一（D-5）** | 报名字段包 + 开源治理 | ① 生成官网报名可粘贴字段包（作品名/赛道/技术栈/100 字创意/团队信息/联系人——敏感值留空由用户填）；② 核验各仓 LICENSE 文本与 GitHub 识别（`gh repo view`/API），补 `CONTRIBUTING.md`、插件/适配器接口文档与扩展示例；③ COI 书面结论归档（无结论则启动最保守路径：不报名带奖赛道） | Claude（字段包/开源文档）；用户（COI 结论） | 报名字段包待用户审阅；主攻仓 C7 转 Y/P 有明确结论；COI 状态在台账更新 |
| **12-15 周二（D-4）** | 材料冻结 | ① 每作品选定参赛 Commit 并冻结代码/素材/视频/文案；打 tag、发布 Release（APK+SHA256+签名说明）；② 生成最终提交清单与回执模板；③ 确认 Vibe Lab 作品与参赛 Commit 一致 | Codex（Release/tag）；Claude（清单/一致性核对）；用户（Release 发布授权） | 冻结清单签字（用户确认）；台账 C6 全部转 Y 或标注风险 |
| **12-16 周三（D-3）** | 终检与零泄露 | ① 全仓跑零泄露扫描 + 人工审查截图/视频 contact sheet（序列号、IP、Token、内部链接、真实个人数据、Wi-Fi 名）；② 复核 APK SHA 与台账一致、视频 <180s、海报规格、前缀、隐私政策 URL 可达、权限说明完整；③ 备齐测试账号/测试条件说明 | Claude（终检）；用户（隐私政策托管/主体信息） | 每作品终检表全 Y；零泄露审计通过 |
| **12-17 周四（D-2）** | 用户终审 + 路演预备 | ① 用户逐项终审全部材料与授权范围；② 准备 12-26 路演包（2:45 视频、现场演示 APK、投屏/备份、架构图）；③ 关注 12-24 入围公布后的北京行程（差旅自理，可先查票） | 用户（终审）；Claude（路演包） | 材料获用户「可提交」确认；路演包目录就绪 |
| **12-18 周五（D-1）** | 全流程演练（真机期最后一天） | ① 按真实提交流程做一次端到端演练（登录→表单→关联 GitHub Commit→Vibe Lab 状态→材料上传，**停在最终提交按钮前**）；② 设备/投屏/网络备份检查；③ 确认次日提交时间窗（建议 08:00–09:00 前完成） | 用户（演练点击到提交前）；Claude（陪跑/记录） | 演练无阻断；提交所需账号/网络/材料全部就位 |
| **12-19 周六（D-Day）** | **09:00 CST 截止前最终提交** | ① 用户本人在 08:00 前完成各作品最终提交（规则允许截止前多次更新，最后一次有效提交锁定版本）；② 提交后立即把报名回执、提交时间、Commit、Vibe Lab 状态回填本台账；③ 当天不改代码、不新增功能；④ 若提交遇阻，保留截图与时间证据并走官方社群/工单 | **用户本人（唯一提交人）**；Claude（记录/应急） | 台账出现每作品报名回执状态 `已提交（用户操作，时间…）`；本计划关闭 |

---

## 9. 提交后节点（2026-12-20 之后）

| 日期 | 动作 | Owner |
| :--- | :--- | :--- |
| 12-19 – 12-23 | 配合预审：保持仓库/APK/视频可访问；准备材料补充（官方若联系） | 用户；Claude 辅助 |
| 12-24 09:00 | 查入围名单；若入围，立即启动 12-26 北京路演准备（叙事彩排、设备与投屏备份、2:45 视频、差旅） | 用户；Claude/Codex |
| 12-26 | 北京大钟寺 F3 决赛路演暨颁奖（10 分路演维度）；现场素材回收 | 用户（路演）；Claude（记录/素材） |
| 2027-01-04 前 | 剪辑 Space Pro 实拍开箱/初体验 ≥3 分钟片，投社区花样开箱活动（¥100 保底起） | Claude 剪辑；用户授权发布 |
| 2027-02-01 前 | 完成 Devpost 英文包（若 COI/资格路径 C 成立）：英文视频、README、AI 工作流说明、judge 协作者/Release | Claude 文案/材料；用户（资格与提交） |
| 2027-02-03 前 | 提交开箱活动 30 日播放数据截图 | 用户；Claude 归档 |
| 长期 | Vibe Lab 在架运营（Star/评论/更新）→ Early Access 付费/IAP 评估；商店评论→Issue→版本闭环；金陀螺/行业奖与 Meta VR Start 2027 支线 | 用户决策；Claude/Codex 执行 |

---

## 10. 待实测 / 待核实清单（不得当作已完成）

1. **COI 书面口径**：用户作为 PICO 在职员工参加中国区/全球/金陀螺/社区现金活动的资格与审批路径（最高优先，第 2 节）；飞书 PICO 用户群「内部同学可以参加吗」尚无官方答复。
2. **金陀螺**：报名表单 URL 与二维码落地页、12-06 后是否补报/延期、报名表单内 14 类目的实际名称（启动长图 14 类目名已于 2026-12-04 读图核验，见第 4 节；倒计时文类目措辞有差异）、申报主体与材料要求仍待登录或官方确认；评审/颁奖时间已核验（初选 12/7–12/13、专家评审 12/14–12/21、获奖名单 2027 年 1 月初）；与 PICO 中国区「已获奖同版不得重复」条款的交互按第 4 节时间线，本周期不构成「先海外/行业奖后投中国区」的冲突。
3. **中国区报名系统**：官网按钮实际跳转、是否要求先登录绑定 PICO 开发者账号、组队与联系人字段、报名与 Vibe Lab 的关联方式（需用户浏览器登录实测）。
4. **开发者账号**：developer-cn 注册/个人组织/身份证实名/财务与收款信息当前为零痕迹（[G-IDEAS] M3）；认证约 1 工作日。
5. **Neon Coaster 赛道资格**：WebXR/Three.js + 薄 Android 壳能否参评中国区三条赛道（规则按 Android Spatial / Unity Spatial / Unity·Unreal OpenXR 四类作品形态定义），需官方社群/工单书面答复并留存。
6. **Devpost**：Rules 全文已于 2026-12-04 04:25 直接抓取 `pico-space-program.devpost.com/rules` 复核，主体/时间线/奖项结构/资格地区/COI 排除/提交与视频要求均与第 5 节一致（见第 5 节官方页注）；仍待实测或向 Sponsor 确认的是：中国大陆非合格成员加入「合格代表」团队时奖金发放与税务的具体执行（规则允许 Non-Eligible Team Members，但奖金归属/发放操作以 XR Bootcamp 执行为准）、XR Bootcamp 对关联方员工是否存在个案豁免口径（规则只有 Sponsor 裁量的利益冲突兜底条款，未公开豁免流程）。
7. **签名与合规**：专用 release keystore 与 Gradle 签名改造；四作品中英隐私政策托管 URL 与国区备案口径；IARC/分级/软著/版号口径（[MB] T58）。
8. **证据缺口**：全部 30 分钟 soak 报告、<3 分钟真实实录成片、4–7 张合规截图组、模型许可台账、Persona 既往参赛获奖史与 fork 权属。（「各仓 LICENSE GitHub 识别」一项已于 2026-12-04 04:20 复核关闭：四个 Boulea7 仓与 `nwverse/persona` 默认分支的 LICENSE 均被 GitHub 识别为 MIT；Buffin 仍私有、公开决策未定。）
9. **真机与预约**：12/4–12/18 三个周末开放日的实际放号与可约时段；实体 Space Controller/Motion Tracker 到货与配对状态（预期 12-04 到货，见 [`CONTROLLERS_AND_TRACKERS.md`](CONTROLLERS_AND_TRACKERS.md)）；头显窗口需与用户三屏使用排期。
10. **社区活动**：BBS 月度激励与开箱活动的固定活动帖 URL、指定版块/话题标签、表单入口（发布前登录复核）；员工参与激励的合规口径。
11. **工具版本**：`@picoxr/pico-cli` 版本演进快（11 月媒体报道 0.7.0、本仓文档 12-03 核验 1.0.0；2026-12-04 04:22 本机 `npm view @picoxr/pico-cli version` 实测 latest 仍为 **1.0.0**），参赛环境以 `npm view @picoxr/pico-cli version` 与官方文档为准；`pico-release-cli-cn` 以 `pico-cli tool list --format json` 实际输出为准。
12. **设备只读查询**：如需头显侧包版本/权限/温度证据，仅用只读 adb（`getprop`、`dumpsys`、`settings get`、`pm list`），且在不打断用户使用的窗口进行。

---

## 11. 来源索引

**仓库内文档（相对链接，均可解析）**

- [CA] [`CONTESTS_AND_AWARDS.md`](CONTESTS_AND_AWARDS.md)：双赛区奖项、六维/四维评分、COI 边界、10 条满分准则、48 小时清单（核验截止 2026-12-03）。
- [PC] [`research/claude-sweep/pico-contests.md`](research/claude-sweep/pico-contests.md)：2026-12-04 深度核验；规则 PDF 条款、金陀螺、Devpost 主体/资格/时间线、往届获奖谱系、候选仓现状与组合策略。
- [CP] [`research/claude-sweep/creator-platforms.md`](research/claude-sweep/creator-platforms.md)：Vibe Lab/Story/BBS 机制、§1.6 社区现金激励、§1.8 赛事关系总表。
- [G-IDEAS] [`handoff/GAPS_ideas-ecosystem.md`](handoff/GAPS_ideas-ecosystem.md)：M2 报名交件核查（表单接口、移交包 A 核验、视频时长实测、soak 为零、版本漂移）、M3 账号/签名/隐私缺口、M4 IP 与 COI。
- [G-CONN] [`handoff/GAPS_connectivity.md`](handoff/GAPS_connectivity.md)：无线/投屏采集/音频与连接证据现状（该篇不含 soak 专节；soak 命令与零报告证据见 [G-IDEAS] M2 及 kit 主 checkout `internal/xr/inspect_capture.go` 的 `soak-test`，flag 为 `--package/--duration`（默认 1800）/`--interval`（默认 30））。
- [MB] [`handoff/MASTER_BACKLOG.md`](handoff/MASTER_BACKLOG.md)：T39/T40/T44/T47/T56/T57/T58/T66 等任务卡。
- [DIST] [`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md)：Vibe Lab CLI 流程、R1001/16KB 红线、PXRC 审核。
- [BOARD] [`BOARD.md`](BOARD.md)：泳道分工、W27 WordSpace、设备窗口约定。
- [VRGM] [`research/claude-brainstorm/vr-games-memes.md`](research/claude-brainstorm/vr-games-memes.md)：Meme Museum（抽象名画馆）等梗游戏 Top10 与 IP 安全策略。
- [CM] [`research/claude-brainstorm/clones-money.md`](research/claude-brainstorm/clones-money.md)：WordSpace/TraceSpace 等复刻候选评分与 12-19 可提交性评估。
- 关联阅读：[`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)、[`CONTROLLERS_AND_TRACKERS.md`](CONTROLLERS_AND_TRACKERS.md)、[`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)、[`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md)、[`COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`](COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md)。

**公开 URL（2026-12-04 当日可达性/内容核验）**

- 中国区官网：<https://spaceprogram-cn.picoxr.com/>（HTTP 200）
- 中国区规则 PDF：<https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf>（可达，`application/pdf`）
- 中国区官方博客：<https://developer-cn.picoxr.com/blog/pico-space-program-CN-is-now-live/>
- 全球 Devpost：<https://pico-space-program.devpost.com/>（HTTP 200）
- 金陀螺启动文（2026-11-03）：<https://www.vrtuoluo.cn/546329.html>（[LIVE-04] 全文抓取，14 奖项与报名入口）
- 金陀螺倒计时文（2026-11-27）：<https://www.vrtuoluo.net/546549.html>（[LIVE-04] 全文抓取，「报名通道截止至12月6日」原文）
- 媒体交叉来源：Auganix 2026-11-19 <https://www.auganix.org/xr-news-pico-build-with-ai-competition/>；VR.org 2026-11-21 <https://vr.org/articles/pico-space-program-build-with-ai-50000-kotlin-double-unity-2026>
- PICO 开发者平台：<https://developer-cn.picoxr.com/>；社区 BBS：<https://bbs.picoxr.com/>

**本机只读核验（2026-12-04）**：六个候选目录的 `git log -1`/`git status`/`remote get-url`、各仓 `android/app/build.gradle.kts`（或 `app/build.gradle.kts`）的 `applicationId/versionCode/versionName`、kit 主 checkout 的 `scripts/zero-leak-audit.sh` 与 `tools/spatial-lint` 存在性。未对设备做任何写操作。
