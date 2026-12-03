# PICO Space Program 提交就绪总评估与倒排计划（12 作品版）

- 评估日期：2026-12-04（周五）
- 截止时间：2026-12-19（周六）09:00（北京时间 UTC+8）。报名与作品提交同一截止点；截止前可反复修改重提，最后一次有效提交的安装包与对应 Commit ID 进入正式评审；截止后的材料补正或设备兼容修复按主办方统一通知处理，不得借补正增加新参评功能（官方规则 `/tmp/claude-takeover/rulespdf/rules.txt` 第 10、22-24、102-104 行）。
- 本版替代旧版三作品评估（旧版备份在 `/tmp/claude-takeover/readiness/v1_three_apps.md`，其中倒排清单、用户必做事项、分工边界沿用并扩展到全部 12 个作品）。

## 一、范围与依据

本文件覆盖本次有完整只读事实包的 12 个作品，按维护泳道分两组：

- Claude 泳道维护或核查的 8 个：空间单词卡 WordSpace（`wordspace-xr`）、云息 Cloudbreath（`cloudbreath-xr`）、眼神退退退 Gaze Repel（`gaze-repel-xr`）、灯下回信 Letters Under the Lamp（`lamp-letters-xr`）、FocusSpace 专注舱（`focusspace-xr`）、临摹台 TraceSpace（`tracespace-xr`）、抽象名画馆·黄团修复师 Meme Museum（`meme-museum-xr`）、激光派对 Laser Party（`laser-party-xr`）。
- Codex 泳道维护的 4 个：GazeDrop XR（`gazedrop-xr`）、NetSight MR（`netsight-mr`）、HoloVoice XR（`holovoice-xr`）、Persona — PICO Space Pro 空间客户端（`persona-spacepro-integration`）。

不在本文件 12 个之内的相关对象：

- Codex 泳道的 pico-space-pro-kit 示例（kit examples）、Neon Coaster、Buffin 的就绪评估见 `docs/SUBMISSION_READINESS_CODEX_EXAMPLES.md`。
- 临摹台 TraceSpace 与 Codex 描图台属同类 MR 描图作品。同一作品只报一条赛道、同类作品内部只报一款，两款的取舍结论见 `docs/reviews/TRACING_APPS_COMPARE.md`。

依据材料：官方规则原文 198 行；12 份作品事实小节（`/tmp/claude-takeover/readiness/sec-<slug>.md`，事实基准均为 2026-12-04 的只读核查）与总表数据；旧版三作品评估；本仓 `docs/BOARD.md`、`docs/IP_RENAME_MAP.md`、`docs/handoff/IP_NAMING_RISK.md` 及各作品仓的测试 XML、检查器输出、README/SPEC/vibelab.yaml/PRIVACY.md。

边界：本文件只做评估和计划，只覆盖写入 `docs/SUBMISSION_READINESS.md` 这一个文件；不改其他文件，不提交、不推送，不对头显做任何写操作。全文不写 IP 地址、设备序列号、adb 传输地址、个人姓名、手机号或凭据；只写事实材料里有的内容，不编造核查结果。各作品小节为事实小节原样拼入，其中的行号、SHA、数字均以 2026-12-04 核查为准。

规则要点先统一口径：赛事设三条赛道（Spatial 空间应用创作、Unity 空间应用创作、沉浸内容创作）和四种作品类型（Android 空间应用、Unity 空间应用、Unity XR 应用、Unreal XR 应用，规则第 27-31 行）；同一作品按主要技术栈和形态只选一条赛道，技术栈或形态交叉由主办方在正式评审前确认（第 36-37 行）；所有项目须关联 GitHub 仓库并提交参赛版本 Commit ID，私有仓按官方指引配只读 Deploy Key（第 83-85 行）；六项统一准入门槛任一不满足即不进入正式评分，其中包括可正常安装启动退出、核心功能真实可用、连续 30 分钟无崩溃卡死或数据丢失、无侵权与明显隐私风险（第 105-113 行）；评分五维为创新 25、界面视觉 15、交互体验 15（多窗口是基本要求）、功能设计 25、完成度 10、路演表现 10（第 117-138 行）。

## 二、一句话结论与总表

**一句话结论：12 个作品里有 5 个 Claude 泳道应用（WordSpace、FocusSpace、Cloudbreath、Gaze Repel、灯下回信）代码、测试和检查器已无 FAIL，只差「GitHub 关联推送 + PICO Space Pro 真机 30 分钟验收」两道赛规硬证据和分钟级机械收尾，按 12-06 上线、12-12 证据落盘、12-18 冻结的节奏可以全部赶上截止；其余 7 个分别卡在 IP 清理（GazeDrop、NetSight）、核心运行时未实现（TraceSpace）、赛道资格待裁定（Laser Party）、混合栈与空间化不足（Meme Museum）、隐私/素材/模型可达性（HoloVoice）、云构建契约与全套素材（Persona），属以人日计的阻断，按梯队推进、达线再报。建议本次主推 4 个：WordSpace、FocusSpace、Gaze Repel、Cloudbreath，灯下回信为第一加报替补；12-06 先把物料齐备的仓和 Vibe Lab 草稿上线收 Star，正式提交统一等 12-18 冻结版。**

总表（事实基准 2026-12-04；详细证据见第五节各作品小节）：

| 作品 | 维护方 | 类型 / 赛道 | 测试 | 检查器 | 真实截图 | 已推送 | 真机验收 | IP 风险 | 状态 |
|---|---|---|---|---|---|---|---|---|---|
| 空间单词卡 WordSpace（`wordspace-xr`） | Claude 泳道维护；GitHub 账号 Boulea7；用户为提交人 | Android 空间应用 / Spatial 空间应用创作（规则 27、56-60 行），无交叉 | 112 全绿（含 7 截图测试，0 失败） | PASS 25 · WARN 2 · FAIL 0，无阻断（WARN：APK 时效、local.properties 环境项） | 7 张 real-*.png 已跟踪，系 JVM 渲染真实 Compose，非真机 | 未推送、无 remote；目标仓不存在；12 个提交全本地 | 无记录；SPEC §17 清单未勾；缺 30 分钟 soak 报告 | 低：敏感词 0 命中；ECDICT 为 MIT、字体 OFL、代码 Apache-2.0，许可链路完整 | 差 1~2 步 |
| 云息 Cloudbreath（`cloudbreath-xr`） | 用户本人 GitHub 账号 Boulea7；Claude 泳道维护 | Android 空间应用 / Spatial（规则 27、56-60 行） | 98 全绿（93 JVM+5 截图）；Python 工具 39 全过 | PASS 22 / WARN 1 / FAIL 0；唯一 WARN 为 APK 早于 HEAD | 5 张商店图为 Roborazzi 渲染的真实 Compose 界面；无真机图 | 未推送、无 remote；yaml 所指 GitHub 仓不存在 | 零证据：SPEC §11 全未勾，无截图目录与报告 | 低：敏感词 0 命中；音景 CC0、字体 OFL、代码 MIT | 差 1~2 步 |
| 眼神退退退 Gaze Repel（`gaze-repel-xr`） | 用户（GitHub Boulea7）所有；Claude 泳道核查 | Android 空间应用 / Spatial（规则 27、56-60 行） | 83 个 JUnit 全绿（0 失败/错误/跳过，11 个 XML） | PASS 24 / WARN 1 / FAIL 0，退出码 0；WARN 为 APK 旧于源码 | 7 张生产 Compose 的 JVM 真实渲染图，非真机截图 | 未推送、无 remote；GitHub 目标仓尚不存在 | 无：SPEC §15.3/15.4 走查与 30 分钟稳定性全未勾 | 低：词表零命中，品牌称号与形象原创，无 IP 硬伤 | 差 1~2 步（眼动链真机验证是决定性项） |
| 灯下回信 Letters Under the Lamp（`lamp-letters-xr`） | Claude 泳道维护；GitHub 账号 Boulea7 | 赛道一 Spatial；Android 空间应用类型，无交叉 | JVM 113 全绿（含 7 截图）；Python 61 项工具测试通过 | PASS 22 / WARN 1 / FAIL 0；唯一 WARN 为 APK 时效 | 7 张商店截图齐全，为 JVM Compose 真实渲染，非头显照片 | 未推送：无 remote，11 个提交全本地，目标仓不存在 | 无记录：SPEC §12.2-12.4 清单全未勾，无截图与报告 | 低：敏感词 0 命中；仅规则研究笔记 1 处近义引用 | 差 1~2 步 |
| FocusSpace 专注舱（`focusspace-xr`） | Boulea7（用户 GitHub 个人账号） | Spatial 空间应用赛道（规则 27、56-60 行） | 118 条测试全绿（0 失败/错误/跳过） | 全过：PASS 21 / WARN 0 / FAIL 0 | 7 张真实 Compose UI 渲染帧（2240×1440）；无真机截图 | 未推送：无 remote，声明的 GitHub 仓 404 | 无：soak 报告缺失，SPEC §11 十四项全未勾 | 低：敏感词表与 APK strings 扫描 0 命中 | 差 1~2 步（Vibe Lab 草稿与实名提交未完成，app.id 空） |
| 临摹台 TraceSpace（`tracespace-xr`） | Boulea7；Claude 泳道只读核查 | Spatial 赛道（规则 56-60；类型①第 27 行）；MR 描图交叉见小节 | JVM 单测 102 全绿；Python 工具测试 66 个 | 检查器 v1.2.0：26 通过、1 警告（APK 旧于 HEAD）、0 失败 | 6 张 real-*.png 为 JVM Roborazzi 渲染帧，非真机 | 未推送：本地无 remote，目标仓 gh 核查 404 | 无真机记录、无 30 分钟 soak 报告 | 低：指定与扩展词表命中均为 0；线稿原创、标定内核 MIT | 差较多：Stage 平面跟踪与米制投影运行时未实现，仅 HUD 外壳 |
| 抽象名画馆·黄团修复师 Meme Museum（`meme-museum-xr`） | 创作者本人（GitHub：Boulea7） | 赛道一 Spatial；Android 空间应用（Spatial 宿主+离线 Web 核心混合栈，交叉口径待主办方确认） | Web 109/109 全过；Kotlin 24 例；Python 44 例 | 首跑 PASS 27 / WARN 0 / FAIL 0；APK 过期复跑有 1 WARN | 7 张无头渲染商店图（真实 Web 核心驱动）；无真机图 | 未推送：无 remote、main 无 upstream，树干净 | 未真机验收：README/GDD 自认待验，§18 清单未勾 | 低：禁用词仅 GDD 2 行原创禁令，文案零命中；名画为公有领域 | 差较多（仅单窗口、空间能力基本未用） |
| 激光派对 Laser Party（`laser-party-xr`） | Boulea7 | 拟投沉浸内容创作；WebXR 属规则外交叉，赛道归属待官方裁定 | Node 107/107、Go 45 测试全通过（12-04 复跑） | 检查器 FAIL：P1 / W5 / F5，5 项均为 Gradle 工程/清单缺失 | 无 store/ 真实截图；docs/media 21 张为 QA 无头渲染图 | 未推送、无 remote；9 个本地提交，HEAD 77cc4bb | 未验证：无 PICO 真机记录，E0 闸门待做 | 低：侵权词表 0 命中，第三方许可证齐全 | 差较多（资格待裁定；不接受需 10–16 人日改造；缺隐私政策与素材） |
| GazeDrop XR（`gazedrop-xr`） | Boulea7；Codex 泳道维护仓库与修改 | Spatial 空间应用创作（Android 空间应用） | Android 每变体 51 单测全过；Go 77 测试带 -race；CI 全绿 | 检查器 FAIL：PASS 2 / WARN 4 / FAIL 5 | docs/media 有真实截图与实拍；store/ 规范目录缺失 | 已推送：HEAD 2693df6 与远端一致、工作树干净 | 有真机截图/视频证据；最新 HEAD 缺正式回归报告 | 高风险 P0：IP 去品牌化未执行，217 命中行涉 29 文件 | 差较多（另缺隐私政策、yaml 契约失败、release 用 debug 签名） |
| NetSight MR（`netsight-mr`） | Codex 维护仓库与修改；用户决策主线并授权 | Spatial 空间应用创作（规则 27、56-60 行） | 25 个单元测试全过（2026-12-03） | vibelab_check：PASS 2 / WARN 4 / FAIL 5，结论 FAIL（含工程根路径口径问题） | 无 store/ 规范体系；两张合成横幅含真机截图且烤入 IP 像素 | 已推送且与 origin 同步 0/0，树干净，HEAD c0b3339 | PICO 真机实拍 + preflight 5/5，缺独立验收报告 | 高风险 P0：29 文件 142 命中，清理未执行 | 差较多（缺中英 PRIVACY、清单契约、签名开关、重建锁 Commit） |
| HoloVoice XR（`holovoice-xr`） | Codex 维护泳道；用户持有账号并做最终提交 | Spatial 空间应用创作赛道（规则 L470/L474 口径） | 44 个 Android 单测全绿，8 份 XML，0 失败/跳过 | 检查器 FAIL：2 PASS / 4 WARN / 5 FAIL（v1.2.0）；对 android/ 根另有 6 项清单 FAIL | 有真机截图，缺 store/ 口径 2560×1440 详情图 | 公开仓已推送，特性分支与远端同步；PR#1 待合并 main | 有零售 PICO Space Pro 真机基线与截图，无 HEAD 验收报告 | 低：仅 README 一行友仓链接命中，无 IP 硬伤 | 差较多（缺双语隐私政策、规格详情图；315MB 模型不入包，离线核心可达性未证） |
| Persona — PICO Space Pro 空间客户端（`persona-spacepro-integration`） | 用户为提交人；Codex 为仓库维护方（公开仓 nwverse/persona） | Spatial 空间应用创作（规则 27、56-60 行） | SpacePro 单测 168 全绿；android 全量 180 全绿、1 跳过 | v1.2.0 结论 FAIL：根 0P5W7F、android 1P5W5F（云构建版本契约与 Gradle 调 npm） | 规范素材全缺；仅旧 PR 8 张界面图与 1 张早期真机加载态截图 | 候选 HEAD e8c195298 已推送公开 origin，与远端 SHA 一致 | 早期旧 APK 曾装物理 PICO Space Pro；候选版真机验收未完成 | 95 行命中均为自有奶蛙形象/Watchdog 组件等误报，无 IP 硬伤 | 差较多（候选版真机验收、检查器契约、商店素材、正式签名、PICO 双语隐私均缺） |

状态口径：「差 1~2 步」= 代码、测试、检查器无阻断，只剩授权推送、真机证据和机械收尾，每项都有现成路径；「差较多」= 存在 P0 合规阻断或工作量以人日计的开发/改造。今天 12 个作品没有一个达到「可提交」（两项赛规硬证据尚未齐备），但前 5 个不属于「差较多」。

## 三、提交前必须做：按日期倒排的清单

时间锚点：今天是 2026-12-04 周五，距截止还有 15 天。据本仓 `docs/BOARD.md` 记载（主线程 2026-12-04 已核对赛事官网与规则 PDF），官方线下真机调试为 2026-12-04 至 12-18 的每周五至周日，在北京、上海、广州的 PICO/字节办公点开放，官网「真机预约」入口预约，每天 3 个时段、每时段最多 3 组、先约先得；规则原文只写「实机调试即将开启，北京、上海、广州，按官方指引预约」，具体日期时段以官网预约页为准。截止前最后一个可用场次是 12-18（周五），12-19 上午 09:00 就截止，当天场次来不及。本地有 PICO Space Pro 同代设备可供验收时，真机 soak 不必等官方场次；官方场次只作设备或环境备选。本文不记录设备序列号与连接地址，执行 adb 时按设备记录固定单一传输，避免装错采错。

另据 `docs/BOARD.md` 待决定项，金陀螺奖报名 12-06 截止，属另一赛事，不在本文件安排内，由用户另行决定。

### 12-04～12-05（今明两天）：拍板、授权、预约

| 事项 | 负责人 | 做什么 | 阻塞哪些作品 |
|---|---|---|---|
| 拍板参赛组合 | 用户 | 确认按第四节建议：主推 4 个（WordSpace、FocusSpace、Gaze Repel、Cloudbreath），灯下回信为加报替补；确认 Codex 4 个与 Laser Party/TraceSpace/Meme Museum 的梯队处理 | 全部 12 个的资源排期 |
| GitHub 建仓与推送授权 | 用户 | 明确授权 Agent 在 Boulea7 账号创建 Claude 泳道 8 仓中的待报仓并推送 main（建仓推送是外部写操作，未授权不执行；用户也可自己执行）。Codex 4 仓已推送，其写操作走 Codex 线既有授权 | Claude 8 仓的 GitHub 关联、Commit ID、Vibe Lab 云打包取码（规则 83-85 行） |
| 员工身份与利益冲突确认 | 用户 | 确认本人是否与 PICO/字节存在雇佣、实习、合作或评审关系、是否有参赛回避要求；规则正文只规定联系人授权与安全责任（第 189-198 行），员工声明以官网报名表实际条款为准，提交前逐字核对。12 个作品均在个人目录、个人账号、个人设备上生产，未使用公司代码或材料 | 全部作品的报名表资格 |
| 真机时间与官方预约 | 用户 | 确认 PICO Space Pro 头显在手、电量与活动空间，定下本地第一轮验收（建议 12-06）；若用官方场次，今明起预约 12-11～13 或 12-18 场次，先约先得 | 全部作品准入门槛第 1-3 条 |
| IP 改名决定 | 用户 | 为 GazeDrop、NetSight 拍板新品牌名与主线定位（中性「配对电脑系统监控」或原创「赛博光学」风格二选一），建议 12-12 前定名，给 Codex 留约一周清理时间；改名映射见 `docs/IP_RENAME_MAP.md`、`docs/handoff/IP_NAMING_RISK.md` | GazeDrop、NetSight 的准入第 5 条与本次是否可报 |
| 备料开工 | Claude | 写 soak 采集脚本与 SOAK 报告模板；汇总各仓测试数字旧口径清单；列隐私政策缺口与素材规格缺口；准备建仓推送标准命令与 SHA 核对步骤 | 12-06 全部机械收尾的效率 |

授权后的建仓推送标准动作（以 WordSpace 为例，其余仓替换仓名与路径；Claude 8 仓当前均无 remote）：

```bash
gh repo create Boulea7/wordspace-xr --public \
  --source=/Users/ln/Developer/Personal/wordspace-xr --remote=origin
git -C /Users/ln/Developer/Personal/wordspace-xr push -u origin main
git -C /Users/ln/Developer/Personal/wordspace-xr rev-parse HEAD
gh repo view Boulea7/wordspace-xr
```

可见性建议公开仓：规则允许私有仓加只读 Deploy Key（第 83-85 行），但各仓 PRIVACY、README、海报已写 `github.com/Boulea7/<仓名>` 公开地址，开源对应完成度评分的二次开发加分（第 136-137 行），公开仓也便于收 Star。若选私有，必须按官方指引配置仅限该仓的只读 Deploy Key 并确认 Vibe Lab 服务可读参赛版本；密钥走官方渠道，不得写入公开材料。

### 12-06（周日）：仓库上线、代码侧收尾、真机第一轮

| 事项 | 负责人 | 完成标准 | 阻塞 |
|---|---|---|---|
| GitHub 仓创建并首次推送 | Claude（须用户已授权） | 至少先建主推 4 仓加灯下回信共 5 仓（wordspace、focusspace、gaze-repel、cloudbreath、lamp-letters）；tracespace、meme-museum、laser-party 按第四节决策同步建仓或暂缓。每仓 `git remote -v` 有 origin、`gh repo view` 可解析、远端 main SHA 与本地一致、工作区干净 | 提交要求、Commit ID、云打包取码 |
| 测试数字口径修正 | Claude | WordSpace README 五处「99」改为实测 112（105 纯 JVM+7 截图）；Cloudbreath README 与 yaml notes 的「81」改为 98（93+5）；FocusSpace README「104」改为 118；Laser Party README「99」改为 107（Go 45 不变）；改后各跑测试核对 XML | 材料数字与 test-results 产物矛盾（WordSpace、Cloudbreath、FocusSpace、Laser Party） |
| 隐私政策补缺 | Claude 起草、用户确认；Codex 负责其 4 仓 | Cloudbreath 的 PRIVACY.md 补完整英文对照；Laser Party 基于 README 现有中英安全说明新建可正常打开的中英 PRIVACY.md；GazeDrop、NetSight、HoloVoice、Persona 的 PICO 专项中英双语隐私政策由 Codex 起草（权限用途、数据去向、联系渠道），Claude 可只读复核 | Cloudbreath 提交；Laser Party、GazeDrop、NetSight、HoloVoice、Persona 准入第 5 条 |
| 重建 release APK 并复跑检查器 | Claude 对 8 个 Claude 仓；Codex 对 4 个 Codex 仓 | 顺序必须是「全部修改提交 → 再构建」：用 JDK 17 或 21（本机默认 java 指向 JDK 25，Gradle 8.13/AGP 8.13 不要用）执行 `./gradlew clean assembleRelease`；真机安装包用 debug 签名开关构建；随后对各仓运行 `python3 -I /Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_check.py <仓路径>` 并存档输出。目标：主推 5 仓时效 WARN 清零（WordSpace 仅剩 local.properties 环境 WARN，属预期），Codex 仓按各自契约修复后重跑 | 检查器 WARN/FAIL、提交 APK 与 Commit 一致 |
| 真机验收第一轮（风险优先） | 用户操作头显 + Claude 采集 | 顺序 Gaze Repel（眼动链决定性）→ WordSpace → FocusSpace → Cloudbreath → Lamp-letters。安装对应 debug 包，按各仓 SPEC 清单走核心流程，随后开始 30 分钟 soak；每 5 分钟采内存 PSS、logcat 中 FATAL/ANR、gfxinfo 帧统计。Claude 提前交付采集脚本与报告模板 | 主推 5 个准入门槛第 1-3 条 |
| 真机截图与视频采集 | 用户操作 + Claude 整理 | 每作品按 shotlist 采 1-7 张真机图（优先 2560×1440 或设备原生分辨率），有条件录 30-60 秒演示视频；截图先留采集目录，验收结论确认后再入仓 | 商店素材替换、界面视觉分、路演证据 |
| Vibe Lab 账号与云草稿 | 用户 + Claude/Codex | 用户用真实信息注册登录 Vibe Lab（平台仍为暂定名，流程以正式上线为准）；用官方 pico-release-cli 或网页表单为各待报仓创建草稿、回填 `app.id`（Claude 5 仓当前均为 null）；先建草稿和条目收 Star，正式提交等 12-18 | app.id、云打包、表单提交 |
| Laser Party 赛道资格问询 | 用户 | 借 12-04～06 线下真机调试场或 PICO 工单，确认 WebXR 网页形态能否按「沉浸内容创作」受理或走网页表单，保留书面/截图留痕 | Laser Party 整条路线（不接受则需 10–16 人日改造） |
