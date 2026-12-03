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

### 12-12（周六）：真机证据落盘、IP 改名截止、修复窗口开始

| 事项 | 负责人 | 做什么 | 阻塞哪些作品 |
|---|---|---|---|
| SOAK 报告与清单勾选 | Claude 整理记录；用户确认结论并勾选 | 每个主推仓产出一份 `docs/QA/SOAK-2026-12-12.md`（或一份分节）：设备型号与系统版本、被测 APK 与 Commit SHA、30 分钟每 5 分钟内存采样、FATAL/ANR 原文或摘要、帧统计、操作轮次与勾选记录、结论。SPEC 真机方框由用户本人确认后勾选，Agent 不代勾（各仓 SPEC 均写明这条边界） | 主推 5 个准入第 1-3 条 |
| 真机截图入仓替换 | Claude | 真机图按 shotlist 同名角色放入各仓 `store/screens/`，重跑物料脚本（WordSpace `tools/make_store_assets.py`，Cloudbreath/Gaze Repel/Lamp/Focus 各自 make_poster 流程）与截图测试、checker 并提交；JVM 渲染帧保留为补充或按 store/README 说明替换 | 商店素材、界面视觉 15 分 |
| 第一轮问题修复 | Claude（Claude 仓）/ Codex（Codex 仓） | 对崩溃、卡死、数据丢失、眼动/捏合不灵、双窗口不同步、TTS 失败等当场记录复现步骤并修复，改后补测试、重建 APK、复跑 checker。典型降级：Gaze Repel 注视链真机不稳定时，按已实现的手柄射线/扳机、键盘等价路径收敛操作说明与 yaml features，真机通过前不加 eye_tracking/hand_tracking；Cloudbreath、Lamp-letters 的注视入口同理保留手柄/按钮降级 | Gaze Repel、Cloudbreath、Lamp-letters 的交互口径；全部作品稳定性 |
| IP 改名与素材重做启动 | 用户拍板；Codex 执行；Claude 可 OCR/目视复核 | GazeDrop 清理 HEAD 上 217 个命中行、29 个文件（含 `GazeDropStrings.kt` 47 行）并改 stage id、标识符、中英 i18n、文档与公开 Release 标题；NetSight 清理 142 命中、29 文件并重做 4 张烤入 IP 像素的素材；重出图后逐张目视加 OCR 复核 | GazeDrop、NetSight 能否赶本次提交 |
| Codex 四仓契约与合规收尾 | Codex 执行；Claude 只读复核 | GazeDrop/NetSight：修 `android/vibelab.yaml` tags 为恰好 1 个合法预设键、补 landscape/detail_images、改 release 无条件 debug 签名为开关、补双语 PRIVACY、重建锁 Commit；HoloVoice：slogan ≤80 字符、description ≤1000、tags 单键、补 PRIVACY 与 2560×1440 详情图、统一版本号、合并 PR#1 到 main、推送约 315MB 模型后做 HEAD 版 30 分钟验收；Persona：Gradle/AGP 对齐云基线、移除 Gradle 内 npm 调用、改唯一正式包名、补素材与 PICO 双语隐私、完成候选版真机验收 | Codex 4 个的 checker FAIL 清零与准入证据 |
| 官方场次补验 | 用户 | 本地设备时间不够或发现环境问题时，改约 12-11～13 或 12-18 官方场次补验 | 真机证据缺口 |

### 12-16（周三）：修复闭环、报名表草稿、加报决策

- 主推 5 仓达到冻结候选：真机问题全部闭环；测试复跑全绿；release APK 以最终 HEAD 重建；checker 无时效 WARN；SOAK 报告与真机截图齐备并已提交推送。
- 用户在官网填好各待报作品报名表草稿：作品名称、团队及联系人、所属赛道（均按事实选 Spatial；Laser Party 等裁定后再定）、技术栈、内容分类、内容/特性标签、图标海报详情图；核对简介首行参赛前缀的当期官方口径（旧版按团队口径放在简介首行，checker 已 PASS，但官方 PDF 未逐字检出该串，以当期表单/FAQ 为准）；完成员工身份与利益冲突确认。
- 用户与 Claude/Codex 验证 Vibe Lab 云打包链路：`app.id` 回填、云端统一签名可用（Claude 仓均无 signingConfigs、无 keystore，是有意设计）；若改走直接上传自签 APK，keystore 与口令由用户自行生成保管。
- 最终参赛名单决策会（用户拍板，各泳道给状态）：灯下回信是否作为第 5 个加报（12-12 真机顺利则建议加）；Meme Museum 能否在 12-16 前补第二个空间窗口并完成真机证据（不能则暂缓）；GazeDrop/NetSight 的 IP 清理复查是否通过；HoloVoice 的隐私政策与模型真机验收是否闭环；Persona 的云构建契约是否转 PASS；Laser Party 资格答复是否到位。规则明确提交数量不决定获奖，不为凑数量挤占主推组合的冻结时间。
- 各泳道整理创作过程材料（规则第 95-96 行要求填 AI IDE、主要模型，可补充 PICO CLI 使用记录）：如实写明 Claude Code 与 Haiku 大规模扇出加 Opus 关键步骤的混合链路，Codex 线按实际工具链填写；把 spatial-lint strict 报告、JDK17/21 构建日志、测试 XML 汇总整理成各仓 `docs/` 下可核验文件。
- 若打算用 12-18 官方真机场次，今天前完成预约。

### 12-18（周五）：最终冻结与提交（建议当天完成，不要留到 12-19 上午）

1. 每个待报仓依次执行最终序列：确认工作区干净 → 完成最后一次提交 → 跑全部测试确认全绿 → 用 JDK 17/21 执行 `./gradlew clean assembleRelease` → 重跑 vibelab_check 并存档输出 → `git push` → 记录远端 main（或参赛分支）的 40 位 SHA。
2. Commit ID 口径：报名表填写的 Commit ID 必须等于「产出被提交 APK 的那个 HEAD」。若要把回填 SHA 作为提交，回填本身是最后一个提交，并以推送后的新 HEAD 作为表单 Commit ID，同时核对远端 SHA 一致；不要把回填前的旧 SHA 填进表单。HoloVoice 需先把 PR#1 合并到 main 再取 main SHA；Persona 以已推送的候选分支 SHA 或合并后的新 SHA 为准。
3. 用户在 PICO Space Program 官方网站逐个完成报名与提交：可安装包（云打包产物或 release APK）、作品介绍、操作说明（可直接用各 yaml 的 review_notes 测试路径）、GitHub 仓库地址与 Commit ID、图标/海报/详情图；每提交一个作品截图留存成功页，确认 Vibe Lab 侧条目状态。
4. 用户确认 12-26（周六）北京决赛路演与颁奖的安排可能性；规则写明进入决赛者的交通、住宿、餐食自理（第 23-24 行）。提前准备路演演示视频或真机 demo（主推作品目前 `videos` 多为空，12-06/12-12 真机采集时一并录制）。
5. 12-19 09:00 截止后进入 12-19 至 23 日材料检查与初筛。截止前最后一次有效提交进入评审，所以 12-18 的冻结版本必须是完整版本；截止后不得借补正增加新参评功能。

### 必须用户亲自做、Agent 不能替代的事

1. **GitHub 建仓与推送授权**：Claude 泳道 8 仓的建仓、推送是外部写操作，须用户明确授权后 Agent 才可代执行；用户也可以自己运行 12-04 块中的命令。Codex 4 仓的写操作按 Codex 线既有授权与分工执行。授权范围建议逐仓确认，不做一次性全盘推送。
2. **签名密钥路线**：主推仓现状都是 release 不挂 signingConfig、产出 unsigned APK，设计上走 Vibe Lab 云打包统一签名，仓内不需要 keystore；若改走直接上传自签 APK 通道，用户需自行生成并保管 keystore 与口令（建议放入密码管理器），密钥不得入库、不得写入提交材料（规则第 85 行）。GazeDrop、NetSight 当前 release 块无条件复用 debug 签名，Persona 仍是占位包名 `com.example.persona.spacepro` 且无签名，这三处的签名路线必须由用户拍板。
3. **真机验收与线下预约**：头显佩戴、核心交互操作和 30 分钟 soak 的执行与结论确认由设备所有者负责；官方北京/上海/广州场次的预约与到场由用户完成。经授权后 Agent 可以用 adb 安装、启动、采集日志和截图，但验收清单的勾选与「通过/不通过」结论由用户确认，Agent 不得代勾。
4. **报名表**：联系人姓名与联系方式（规则第 190-195 行视为团队授权代表，通知送达即有效）、赛道与作品类型选择、参赛权利保证声明、材料上传、最终提交点击和成功页确认，只能由用户完成。
5. **员工身份与利益冲突确认**：确认本人与 PICO/字节的雇佣、实习、合作、评审关系及回避要求，按报名表实际条款逐字核对并如实声明。
6. **IP 改名决定**：GazeDrop 与 NetSight 的新品牌名、参赛主线定位由用户决定并授权 GitHub 写操作；「眼神退退退」属通用动作/网络流行语、不在给定 IP 词表内，公开前做一次重名检索即可，保留观察。
7. **账号实名与获奖后续**：用真实信息注册/登录 Vibe Lab；获奖后 PICO 依法代扣个税，需收集获奖创作者姓名和身份证号，多人团队每位开发者都要提供（规则第 154-157 行）；须在 PICO 通知期限内完成 Vibe Lab 注册并发布获奖作品，否则可能被要求退还奖励（第 158-167 行）；若入选，12-26 北京决赛路演到场，交通住宿餐食自理。

### 分工边界（12 个作品）

- **用户（本人）**：上面七类事项；对参赛组合、加报/暂缓名单、IP 新名、签名路线做最终拍板；确认所有真机验收结论与报名表提交。
- **Claude 泳道（本工作流及后续步骤）**：本总文件与 12 份事实核查；获授权后为 Claude 泳道待报仓执行建仓、推送、SHA 核对；测试数字口径修正；Cloudbreath 英文隐私政策与 Laser Party 隐私政策草稿；按冻结序列重建 8 个 Claude 仓 APK 并复跑 checker；编写 soak 采集脚本与报告模板、整理真机记录；真机截图入仓后重跑物料脚本与截图测试；整理 AI 创作过程与构建/lint 记录；生成报名表所需 manifest 字段与操作说明清单；对 Codex 4 仓的最终材料做只读交叉核对（规则行号、测试数字、yaml 字段、远端 SHA），不直接改 Codex 工作树。
- **Codex 泳道**：GazeDrop、NetSight 的 IP P0 清理、素材重做、yaml/隐私/签名/重建与真机回归；HoloVoice 的清单契约、双语隐私、PR#1 合并、版本统一、模型推送与 HEAD 版验收、store 素材；Persona 的云构建契约修复、包名与签名、素材、PICO 双语隐私、候选版真机验收；产出 `docs/SUBMISSION_READINESS_CODEX_EXAMPLES.md`（kit 示例、Neon Coaster、Buffin）与 `docs/reviews/TRACING_APPS_COMPARE.md`（临摹台/描图台取舍）。
- **交叉核对**：Codex 可对 Claude 主推 5 仓的提交材料做独立只读复核；两个泳道共用同一套规则口径、checker 与截止时间，但各自仓库保持单一写入者，避免并发改同一工作树。

## 四、推荐参赛组合

### 4.1 选组合的硬约束

- 规则允许同一创作者提交不同作品，每份作品独立满足参赛要求，提交数量不直接决定获奖资格或奖金（规则第 7-8 行）；但**同一作品只能报一条赛道**，不得以相同内容在不同赛道重复申领（第 36、168 行）；技术栈或形态交叉由主办方在正式评审前确认归属。
- **同类作品只报一款**：临摹台 TraceSpace 与 Codex 描图台是同类 MR 描图/投影工具，内部二选一，取舍以 `docs/reviews/TRACING_APPS_COMPARE.md` 的对比结论为准；在该结论落地前，本文件不把 TraceSpace 列入主推。
- 准入门槛是一票否决：GitHub+Commit ID（材料第 6 项）和真机三项（可安装启动、核心流程可用、30 分钟稳定）缺一不可；IP/隐私风险触第 5 条同样不进入评分。

### 4.2 主推 4 个（按获奖概率与工作量排序）

1. **WordSpace 空间单词卡 —— 头号保底、综合最强，建议第一个冻结提交。** 112 个测试全绿、checker 25 PASS 无阻断；2100 张 ECDICT 真实词库、SM-2 调度、错词本、CSV/Anki 导入、双窗口统计看板，内容体量对应功能设计 25 分；零权限、中英双语隐私、Apache-2.0 加 ECDICT MIT 署名和 OFL 字体，IP/隐私链路是 12 个里最干净的；核心逻辑全是纯 Kotlin 并有 JVM 测试兜底，不依赖眼动等未验证硬件链。它决定本次参赛的下限：GitHub 和 soak 两项证据补齐即满足全部准入。
2. **FocusSpace 专注舱 —— 第二保底、检查器成绩最干净。** 12 个作品中唯一 checker 全过（PASS 21 / WARN 0 / FAIL 0）；118 条测试全绿；中英双语隐私、零权限实测一致；番茄钟、五轨可混音白噪音、原创暖木电子木鱼、呼吸引导、独立统计窗构成完整闭环，且已实现空间触觉与空间音频提示；7 张 2240×1440 真实 Compose 渲染帧把双窗口和核心流程讲得完整。剩余只是建仓推送、真机 soak、app.id 草稿和 README 测试数旧口径，都是分钟级到一次真机执行的工作量。
3. **Gaze Repel 眼神退退退 —— 冲奖上限、路演主力，真机验收排第一。** 注视蓄力加捏合击退是「第一次体验」级的空间交互，一局 60-90 秒、反馈直接、八个原创称号和分享卡有传播点，双窗口排行榜/成就墙和 12 个本地成就闭环完整，正中创新 25、交互体验 15（多窗口与手柄/手势自然）和路演 10 分。83 个测试全绿、checker 无 FAIL、IP 零命中。最大风险是标题级眼动链尚无真机证据：12-06 第一轮就验它；若注视链稳定，它是最可能进决赛或拿档位奖的一个；若不达标，仓库已有完整手柄射线/扳机和键盘等价路径，按 `controller_support` 诚实口径仍可提交；若出现阻断主流程且 12-16 前修不好，宁可只交其余三个，不带准入风险提交。
4. **Cloudbreath 云息 —— 稳健第四，视听与完成度同档。** 三种呼吸节律有逐毫秒单测核验，原创云团 Canvas 动画、三套 CC0 音景混音、打卡日历第二窗口构成健康闭环；98 个 JVM/截图测试加 39 个 Python 测试全过，checker 仅 APK 时效一个 WARN；仓内已有 GitHub Actions CI，推送后留下全绿记录是完成度的额外证明。短板是呼吸品类相对常见、隐私政策缺英文对照、测试数字滞后，三项都是 12-06 前能清的小债。它与 WordSpace 同属日常工具但品类不同（呼吸调节 vs 语言学习），不构成内部重复。

### 4.3 第一加报替补：灯下回信 Lamp-letters

灯下回信的事实状态与主推 4 个同为「差 1~2 步」：113 个 JVM 测试加 61 项 Python 工具测试全绿，checker 22 PASS 仅 APK 时效 WARN，中英双语隐私齐备、零权限，7 张商店图齐全；三窗口（台灯主窗、竖幅衬线信纸窗、未来信写信窗）和「注视信封约 1 秒启封」的概念在 12 个作品里新颖度靠前，情绪价值和路演叙事强。它与主推仓共用同一套建仓、soak、检查、素材流程，边际成本低。建议：12-06 与主推同批建仓和第一轮真机验收；若 12-12 真机轮次顺利、12-16 前机械收尾有余力，作为第 5 个正式加报；若真机时间或修复缓冲紧张，它排在 Cloudbreath 之后让位。它的注视入口同样有捏合/手柄/按钮/Enter 降级路径。

### 4.4 先上 Vibe Lab 收 Star 的节奏

- 12-06 五个仓（主推 4 加灯下回信）公开仓上线后，立即在 Vibe Lab 建应用草稿/条目，先放已过规格检查的图标、海报和详情图（现有 JVM/无头渲染图是真实界面而非手绘 mock，像素体积合规，文档已如实标注非真机），用开源许可、零权限、测试全绿和真实界面收 Star 与早期反馈。
- 上线顺序建议：WordSpace、FocusSpace 先上（物料与合规最稳）；Cloudbreath、Lamp-letters 紧随；Gaze Repel 仓库可先建，但主打素材和 features 表述等 12-06 眼动验证结论后再放，避免宣传与真机不符。
- 规则第 78-81 行允许已在 Vibe Lab/PICO 商店发布的作品迭代后参评，但须说明历史版本与参赛版本差异。若平台流程把「发布」和「参赛提交」合一，就只建草稿或不完整发布，不要在真机验收前发布带已知缺口的版本；正式参赛提交统一在 12-18 冻结版完成。

### 4.5 暂缓或第二批的对象与理由

- **TraceSpace 临摹台：本次暂缓。** 类型赛道匹配、测试与物料底座扎实，但核心的 Stage 平面跟踪、HMD 位姿与米制投影叠加运行时未实现，目前只有 Stage 声明和准星/HUD 外壳（README 与 yaml 自认），不完成就撞准入第 2 条「核心功能真实可用」；补齐标定闭环是 Codex 级人日工作量。且与 Codex 描图台同类只报一款，取舍见 `docs/reviews/TRACING_APPS_COMPARE.md`。
- **Meme Museum 抽象名画馆：条件加报，否则暂缓。** Web 109 测试全过、checker 首跑 27/0/0、素材齐全、IP 干净，底座好；但当前只有单个 1280×720 窗口，已依赖的 spatial-ui-sense/tracking 未在主源码使用，直接面对交互体验 15 分「多窗口是基本要求」的短板；Spatial 宿主内嵌离线 Web 核心的混合栈需向主办方确认赛道口径；建仓、真机、app.id 三项硬证据全空。12-16 前若能补第二个空间面板（证书图鉴/地图/设置）并完成真机验收，可作为第 6 个候选；否则本次不报。
- **Laser Party 激光派对：先裁定资格，不投入改造。** 产品完成度高（Node 107、Go 45 测试全过，多端派对闭环完整），但 WebXR 网页形态不在规则四种作品类型内，规则和官网均未提 WebXR；赛道归属必须先拿到主办方受理口径（12-04～06 线下场或工单留痕）。若不接受，Kotlin 薄壳加内嵌中继的改造文档估 10–16 人日，距截止约 15 天，须立即开工才可能赶上，本次计划不默认投入。
- **GazeDrop XR、NetSight MR：IP P0 未清前不报；清理达线可进第二批。** 两者工程底座、推送、CI 和真机素材都在，是 Codex 4 仓里除 HoloVoice 外最有底子的；但 217 行/29 文件与 142 命中/29 文件的第三方 IP 词和烤入像素素材直接撞准入第 5 条，权利保证责任在创作者（规则第 170-176 行）。按 12-12 定名、12-16 前完成清理、素材重做、隐私政策、签名修正和 HEAD 真机回归的节奏，达线即可在 12-18 同批提交；任一项未闭环就顺延或放弃本次。
- **HoloVoice XR：Codex 线重点收尾，达线可加报。** 类型赛道完全对口，44 测试全绿、公开仓已推送、有零售 Space Pro 真机基线；但缺中英双语隐私政策（卡准入第 5 条）、缺 2560×1440 规范详情图、检查器清单 FAIL（slogan/description 超长、tags 错键）、PR#1 未合并 main、约 315MB 模型不入包导致全新安装的离线字幕核心流程不可直接运行且无 HEAD 版 30 分钟验收。估计 1–3 人日收尾加一次带模型的真机验收，12-16 达线则作为第二批提交。
- **Persona：本次暂缓，作为后续主线版本。** 差异化叙事（AI Agent 会话进入 Shared Space）和 168/180 个测试是亮点，候选提交已推送；但检查器 FAIL 对应的云构建契约冲突（Gradle 9.8.2/AGP 9.5.0 超云基线、Gradle 内调 npm）、全部赛事素材缺失、占位包名、无正式签名、无 PICO 专项双语隐私、候选版无真机验收，多项工作以人日计且依赖真机拍摄与用户决策，不具备 12-18 前稳妥冻结的条件。
- **Codex kit 示例、Neon Coaster、Buffin**：不在本文件 12 个范围内，状态与建议见 `docs/SUBMISSION_READINESS_CODEX_EXAMPLES.md`。

### 4.6 账号连带风险

Boulea7 账号下 GazeDrop、NetSight 等已公开仓存在 P0 级 IP 问题，评审浏览账号或仓库列表时可能形成连带印象。本次主推 5 仓的提交材料只引用各自干净仓，不在主推仓文案中链接问题仓；HoloVoice README 第 269 行那行含 IP 词的友仓链接建议在其收尾时删除。IP 清理由 Codex 泳道按 `docs/handoff/IP_NAMING_RISK.md` 计划尽快闭环。

## 五、各作品分项核查（12 个）

以下 12 个小节为 2026-12-04 只读核查事实小节，按约定顺序原样拼入：每节包含一句话介绍、作品类型与赛道判断、现状证据（测试/检查器/截图/隐私/权限/推送/签名/真机/IP）、提交前必须做（含责任人）、提升获奖概率的改进和总体判断。小节中的行号、SHA、测试数与检查器结论均为核查当日事实；后续修复后以最新复跑结果为准。

### 空间单词卡 WordSpace（`wordspace-xr`）

一句话介绍：面向 PICO Space Pro（PICO OS 6 / Android 16）的开源原生 Spatial Compose 空间背词应用，内置 2100 张 ECDICT（MIT）离线词卡、精确 SM-2 间隔重复与四评级、系统离线 TTS、CSV/TSV/Anki 导入预览，以及主窗口加 520×720 实时统计看板的双空间窗口；全程离线、零权限、无收集，代码 Apache-2.0。

**作品类型与赛道判断**：属于规则第 27 行定义的「Android 空间应用」（使用 Android Spatial SDK 开发的 PICO 空间应用），对应第 56-60 行「Spatial 空间应用创作」赛道。仓内 `vibelab.yaml` 第 89 行 `tech_stack: android_spatial`、第 112 行声明 `com.pico.spatial:bom:6.3.4`，Manifest 含 PICO Spatial windowcontainer 元数据；形态为 1120×680dp 主 Planar 窗口加固定 id `wordspace_stats_board` 的 520×720dp 第二 Planar 窗口，依赖 spatial core/ui.sense/ui.tracking 等组件，全仓无 Unity、Unreal 或 WebXR 代码与依赖。技术栈和应用形态均无交叉，按规则第 36-37 行由创作者按主要技术栈选一条赛道即可，不需主办方交叉确认；yaml 第 44 行使用唯一官方教育预设标签键，与学习类内容一致。

**现状（事实基准 2026-12-04，只读核查）**：
- 测试：`app/build/test-results` 下 14 个 XML 汇总为 112 个测试全部通过，failures/errors/skipped 均为 0，其中含 7 个 Roborazzi 截图测试；但 README 第 31、51、132、195、258 行仍写「99 个测试」旧口径，与实测产物不一致。
- 检查器：`vibelab_check.py` 对本仓实跑退出码 0，汇总 PASS 25 · WARN 2 · FAIL 0，结论 PASS、无阻断项。
- 两个 WARN：其一为禁用项扫描，根目录 `local.properties` 含本机 SDK 路径，未被 git 跟踪且已被 .gitignore 忽略，检查器确认属预期，同项的密钥/keystore 扫描本身 PASS（无 mavenLocal、无 jks/keystore、无签名密码、无 .env、无 Node 构建步骤）；其二为 APK 构建时效。
- APK 时效：现有 `app/build/outputs/apk/release/app-release-unsigned.apk` 时间为 2026-12-04 06:04，早于 HEAD `16089ff`（06:45）；该 HEAD 只改 store 物料、`tools/make_store_assets.py` 与 store/README，app 源码最后变更为 06:00 的 `7f921c3`，现 APK 实际已含全部 app 代码，但仍须在最终版本重建以消除时效 WARN。
- 真实截图：`store/screens/` 下 7 个 `real-*.png` 全部存在且被 git 跟踪，`file` 验证为有效 PNG（today/decks/study 图多为 2240×1360，统计看板为 1040×1440）；抽查学习卡正面图确为真实 Compose 界面树渲染，文案与 store/README 描述逐字一致；但这些图由 Roborazzi+Robolectric 在 JVM 渲染，不是真机截图，文档已如实标注。
- 隐私：`PRIVACY.md` 存在且中英双语（简体中文 8 节完整政策加文末 English summary，5126 字节，生效日期 2026-12-04），写明不收集信息、`wordspace.json` 原子存储且 allowBackup=false、SAF 单文件临时授权、系统离线 TTS、第三方共享与 ECDICT/Apache 许可、未成年人保护与用户权利；联系方式仅指向 GitHub Issues，无真实姓名、邮箱或手机号。
- 权限：`app/src/main/AndroidManifest.xml` 不声明任何 `<uses-permission>`；用 aapt2 检查 release 与 debug 两个 APK，均无 INTERNET 或存储/网络等权限，仅有 `android.hardware.vr.headtracking` 的 uses-feature（required=false）与 PICO Spatial 元数据。
- IP 风险：低。指定 IP 敏感词在全仓 `git grep` 命中数为 0；2100 张词卡派生自 ECDICT（MIT）并保留上游许可，代码 Apache-2.0，字体为 OFL，不存在 IP 或资格硬伤。
- 推送：未推送、远端尚未建立。目标公开仓 `Boulea7/wordspace-xr` 经 `gh repo view` 查询无法解析、`gh repo list Boulea7` 无此仓；本地 `git remote -v` 为空、无 remote 配置；仅本地分支 main，HEAD 为 `16089ff6b7cc514a103c0c34c89833eb6bf058c0`，12 个提交全部在本地，工作区干净；`gh auth status` 显示已登录账号 Boulea7。
- 签名：仓内 `app/build.gradle.kts` 没有 signingConfigs 或 buildTypes 块，仓库内无 *.jks/*.keystore，也无 .github/workflows 等任何 CI 配置；现有产物为 unsigned release APK（apksigner 验证不通过）与 debug APK；README 构建说明写明 release 不配置签名、由 Vibe Lab 云端统一签名。
- 真机：无任何真机验收记录或真机图片。`docs/` 下只有 SPEC.md 与 dev/SPATIAL_API_NOTES.md，不存在 README 承诺的 `docs/QA/SOAK-2026-12-xx.md`；SPEC §17 验收清单（第 1139-1206 行）中 soak 报告、逐页截图、裸手全流程、手柄/键盘路径等条目均未勾选；README 第 192-202 行以「真机验收状态（待完成项，如实记录）」列明待办，开发笔记注明尚未在头显安装或截图。

**提交前必须做（按优先级）**：
1. 【用户授权，Claude 执行】授权后创建公开仓 `Boulea7/wordspace-xr`、添加 origin 并推送 main，核对远端 HEAD 与本地一致；报名表 Commit ID 必须取产出提交 APK 的最终冻结 HEAD（规则第 83-85、112 行硬性要求关联 GitHub 并提交 Commit ID）。建仓与推送是外部写操作，未获授权不执行；用户也可自行完成。
2. 【用户操作头显，Claude 备料】在 PICO Space Pro 按 SPEC §16.3（第 1116-1127 行）执行 30 分钟连续 soak：每轮不少于 40 张卡、含两次 AGAIN 入错词本、统计窗开关 2 次核对双窗口同步、切换 5 个 Tab、切语言 4 次、切换大字号/减少透明度/减少动效、导入一个 CSV 与一个 Anki txt；每 5 分钟采集内存 PSS、logcat FATAL/ANR、帧统计，产出 `docs/QA/SOAK-2026-12-xx.md`。同时验收注视+捏合、手柄射线/扳机、蓝牙键盘、系统离线 TTS 全流程；验收结论由用户确认后勾选清单（准入门槛第 1-3 条，规则第 107-109 行）。Claude 提前写好采集脚本与报告模板。
3. 【用户采集，Claude 入仓】按 shotlist 采集 1-7 张 2560×1440 真机图（钩子帧→核心三步→双窗口→导入→统计/设置→美术），以同名角色放入 `store/screens/`；Claude 重跑 `tools/make_store_assets.py` 与截图测试、更新 README 截图节并提交，替换 JVM 渲染帧作为商店主图。
4. 【Claude 机械收尾】把 README 五处「99 个测试」改为 XML 实测 112 口径；所有修改提交后用 JDK 17 或 21 执行 `clean assembleRelease` 重建 APK，再复跑 checker 并存档输出，消除 APK 时效 WARN（`local.properties` 环境 WARN 属预期，可在材料中说明）；确保被提交 APK 与表单 Commit ID 对应同一 HEAD。
5. 【Codex 独立交叉核对】对本仓提交材料做只读交叉检查：测试数字与 test-results XML 一致、规则行号引用正确、vibelab.yaml 字段与素材像素/体积规格合规、远端 SHA 与表单 Commit ID 一致，避免预审交叉核对时出现口径矛盾。
6. 【用户完成提交】在 PICO Space Program 官方网站完成报名与作品提交（作品信息、可安装包、操作说明、GitHub 仓库地址与 Commit ID、图标/海报/详情图），并用真实信息完成 Vibe Lab 账号注册；签名默认走 Vibe Lab 云打包统一签名，若改走直接上传自签 APK 通道，keystore 与口令由用户自行生成保管、不得入库或写入提交材料（规则第 85、89-101、159-163 行）。

**提升获奖概率的改进（最多 3 条）**：
1. 真机验收时同步录制一条 30-60 秒 PICO Space Pro 演示视频（钩子帧→翻面四评级与间隔预览→统计看板双窗口同步→CSV/Anki 导入预览→中英切换/无障碍），放入 `store/` 并填入 `vibelab.yaml` 第 60 行空的 `videos: []`；规则第 101 行明确详情宣传视频选填但「如有更佳」，视频也是准入第 2 条「核心功能真实可用」最有力的评审证据和路演素材。
2. 真机验证注视+捏合稳定后，把已依赖并实现的 PICO Spatial sense/tracking 路径（`app/build.gradle.kts` 第 62-63 行，卡片注视高亮与捏合翻面提示）如实补入 `vibelab.yaml` 的 build.features（当前仅诚实声明 controller_support），并在提交文案突出视线交互与双窗口空间体验，对应规则第 59-60 行评分关注点；真机通过前不虚标能力。
3. 把 2026-12-04 spatial-lint strict 报告（README 第 145-152 行记载 47 文件 PASS、0 error/0 warning）、JDK17/21 构建日志与 Claude Code（Haiku 扇出加 Opus 关键步骤）AI 工作流、PICO CLI 使用记录整理成 `docs/` 下可核验材料，对应规则第 95-96 行创作过程填写要求；并落地 README 路线图已列的应用内「隐私政策/开源许可」入口。

总体判断：作品类型与赛道明确无交叉，IP、隐私、权限链路干净，112 个测试全绿且检查器无 FAIL，代码侧没有阻断项；剩余工作是 GitHub 建仓推送的授权与机械收尾，以及一次路径明确的真机 soak/交互/截图验收，均不需要以人日计的开发量，状态为「差 1~2 步」。按优先级补齐第 1-4 项并由用户完成官网提交后即可进入可提交状态。

### 云息 · Cloudbreath（`cloudbreath-xr`）

一句话介绍：一款面向 PICO Space Pro（PICO OS 6）的完全离线、无账号、不申请 INTERNET 权限的空间呼吸练习应用——原创 Canvas 柔白云团按 4-7-8、方块、共振三种经单测逐毫秒核验的节律缩放，注视云团捏合或手柄/键盘控制，配三套 CC0 音景混音与独立打卡日历第二窗口。

**作品类型与赛道判断**

- 作品类型是规则第 27 行定义的四种类型之一「Android 空间应用」：走 Android Spatial SDK 路线，本仓实际依赖 PICO Spatial SDK BOM 6.3.4 的 Spatial Compose（Kotlin 2.1.20），不是 Unity、Unreal XR 或 WebXR。
- 赛道对应规则第 56-60 行「Spatial 空间应用创作」：Manifest 含 PICO Spatial 窗口元数据，主呼吸舞台为 MainPlanarWindow（1120×680dp，Form.Planar），另有 720×820dp 打卡日历第二窗口和 360dp 设置子窗口，核心呼吸与打卡流程完整。
- 交叉情况写明：应用形态是 Shared Space 风格的 Planar 多窗口应用，不是 Full Space 全沉浸应用。按规则第 23-24 行，赛道按开发模式、主要形态和核心体验判断，不能只因含 3D 云团或可进入 Full Space 就改判；本仓无 Full Space/OpenXR 配置，归属 Spatial 赛道明确。它与同批 WordSpace 同属日常工具，但品类是呼吸调节而非语言学习，不构成同内容重复申领。

**现状（核查事实基准 2026-12-04）**

- 测试：`app/build/test-results` 的 12 个 JUnit XML 实测 98 个测试、0 失败/错误/跳过（93 个 core/state JVM + 5 个 Roborazzi 截图）；仓内 Python 工具测试 39 个也全过。
- 检查器：已实跑 vibelab_check v1.2.0，汇总 PASS 22 · WARN 1 · FAIL 0，退出码 0；唯一 WARN 是 APK 构建时效（现有 APK 时间 05:50，早于 HEAD 06:53）。
- 真实截图：`store/screens/` 下 5 张 `real-*.png` 均存在且尺寸核验通过，由 Roborazzi 1.49.0 + Robolectric 4.18.1 托管渲染真实 Compose 界面，来源标注明确，没有冒充真机图；`vibelab.yaml` 的 `videos: []`，无真机视频。
- 隐私：`PRIVACY.md` 存在，为 104 行完整简体中文政策（9 节：离线承诺、本地存储、权限、第三方共享、用户权利、未成年人保护等），但没有英文对照。
- 权限：`AndroidManifest.xml` 不声明任何 `uses-permission`，对现有 APK 做 aapt2 权限检查无输出；只有 `android.hardware.vr.headtracking` 的 `uses-feature required=false` 和 PICO Spatial 元数据。
- 推送：未推送。`git remote -v` 为空；vibelab.yaml 声明的 `Boulea7/cloudbreath-xr` 经 gh 与 git ls-remote 核查均不存在；本地 HEAD 为 `fe38fa4`，工作区干净。
- 签名：release 包默认不挂 signingConfig，产出 `app-release-unsigned.apk`，这是 Vibe Lab 云打包由云端签名的有意设计；传 `-Pvibelab.localDebugSigning=true` 才用 debug 签名产出可安装到本机头显的包。
- 真机：无真机验收证据。`docs/SPEC.md` 第 264-293 行 §11 验收清单全部 `[ ]`；`docs/screenshots/` 目录不存在；全仓无验收报告；README 第 133-134 行写明真机安装、启动、截图和 30 分钟 soak 由用户本人在 PICO Space Pro 执行，Agent 不对头显做 adb 写操作。
- IP 风险：低。指定敏感词集合在跟踪文件中 0 命中；音景为 CC0、字体 OFL、代码 MIT，素材来源在 ASSET_CREDITS.md 登记。

**提交前必须做（按优先级）**

1. 【用户授权，Claude 执行】创建 GitHub 仓库 `Boulea7/cloudbreath-xr` 并推送 main（公开或私有均可；私有仓需按规则第 83-85 行配置只读 Deploy Key）。这是规则第 83-85、112 行的强制项，也是 Vibe Lab 云打包取码和填写 Commit ID 的前提。
2. 【Claude】修正材料过时数字：README 第 106 行和 `vibelab.yaml` version.notes 里的「81 个核心 JVM 单测」改为实测 98（93 个非截图 + 5 个截图）；回填云草稿生成的 `app.id`，按最终冻结提交补 Commit ID；核对 description 首行 Space Program 前缀是否与当期官方表单口径一致。
3. 【Claude】按正确顺序消除 checker 唯一 WARN：先提交全部材料修改，再用 JDK 17 或 21 执行 `clean assembleRelease` 重建 APK，然后重跑 vibelab_check 并存档输出，保证 APK 与提交版本一致。
4. 【用户】在 PICO Space Pro 完成真机准入：安装本地 debug 签名包，按 SPEC §11 走注视捏合开始/暂停、飞行模式全流程、打卡日历双窗口，补拍真机截图入 `docs/screenshots/`，完成 30 分钟连续 soak（无崩溃/ANR、内存不增长、佩戴可读性与 60dp 热区命中），勾选清单并留下验收记录；Claude 负责提前准备采集脚本和报告模板。
5. 【用户】在 Vibe Lab 完成账号与云草稿、按表单提交（赛道选 Spatial 空间应用创作，技术栈 Android Spatial）；【Codex】对最终提交包做独立复核：规则行号、测试数字、checker 结论、yaml 字段与仓库/Commit 一致性，复核通过后再由用户点提交。

**提升获奖概率的改进（≤3 条）**

1. 补真机媒体：在 PICO Space Pro 拍 1-2 张 2560×1440 真机截屏和 1 段 3 分钟以内真实实录（呼吸云团加捏合、三通道音景混音、打卡日历双窗口），经 `tools/make_poster.py` 替换商店图来源；规则明确路演片严禁 AI 概念片，真机实录最能强化空间交互与多窗口评分。
2. 补 `PRIVACY.md` 英文对照：应用内字符串已是完整中英双语，隐私政策只有中文会增加表单和审核的语言疑问，可由 Claude 起草、用户确认。
3. 把质量门禁接入 CI：现有 `.github/workflows/ci.yml` 只跑 assembleRelease、checker 和 39 个 Python 测试，建议增加 JDK 21 的 `testDebugUnitTest`（98 个测试）与 spatial-lint --strict；仓库推送后留下全绿 Actions 记录。

### 眼神退退退（`gaze-repel-xr`）

一句话介绍：这是一款面向 PICO Space Pro（PICO OS 6）的 Kotlin + PICO Spatial Compose 原创眼手解压小游戏：注视原创「烦恼团子」约 0.6 秒填满蓄力环，再用捏合、手柄扳机或键盘把它「退退退」弹飞；一局 60–90 秒，有三档难度、连击叠层与满屏大招、结算称号卡、独立双窗口三难度 Top10 排行榜和 12 个本地成就，分享图存相册，全程纯离线且不申请 INTERNET 权限。

**类型与赛道判断**：作品是官方四种作品类型中的第 1 类「Android 空间应用」，依据 rules.txt 第 27 行「使用了 Android Spatial SDK 开发的 PICO 空间应用」；对应「Spatial 空间应用创作」赛道（rules.txt 第 56–60 行，要求用 PICO Spatial SDK 完成匹配场景的空间界面与核心操作、流程清晰稳定）。
技术栈可互证：Kotlin 2.1.20 + Jetpack Compose + PICO Spatial SDK BOM 6.3.4（Spatial Compose），vibelab.yaml 中 `build.tech_stack: android_spatial`，构建链 Gradle 8.13 + AGP 8.13.2。
交叉情况：应用形态是 Shared Space 里的 Planar 平面窗口（主游戏窗默认 1120×680dp，Hall 第二窗 960×720dp），不是 Full Space 全沉浸应用，因此不归 Unity XR / Unreal XR 沉浸赛道；注视与捏合属于第 59–60 行鼓励的视线、手部交互能力，但眼动链尚未真机验证，yaml 只诚实声明 `controller_support`，不跨赛道申报。

**现状（事实基准 2026-12-04，只读核查）**：
- 测试：`app/build/test-results` 的 11 个 JUnit XML 汇总 83 项，tests=83、failures/errors/skipped 均为 0，覆盖游戏引擎、规则、波次、成就、称号、持久化与 30 个确定性脚本对局稳定性；另有 7 张 Roborazzi 截图测试。
- 检查器：运行 vibelab_check.py v1.2.0（规则基线 vibelab_rules.json），结果 PASS 24 · WARN 1 · FAIL 0、退出码 0，结论 PASS；唯一 WARN 是「APK 构建时效」——现有 unsigned release APK 时间 05:55，早于 HEAD 25847c2 的 06:53。
- 真实截图：`store/screens/` 有 7 张 `real-*.png`（5 张 2240×1360 的首页/对局/结算中英图，2 张 1920×1440 的 Hall 排行榜与成就墙），均由生产 Composable 经 Roborazzi + Robolectric 在 JVM 渲染，文档已明确标注其非真机性质；真机原生 2560×1440 截图仍缺。
- 隐私：`PRIVACY.md`（2026-12-04 更新）为中英双语，中文 7 节完整隐私政策加 English summary，如实说明纯离线、不收集上传个人信息、无统计/广告/账号/崩溃 SDK，数据只存 filesDir 的 leaderboard.json/profile.json 与 SharedPreferences，分享图经 MediaStore 写入 Pictures/GazeRepel，应用内设置面板有隐私入口。
- 权限：对现有 APK 做 aapt2 权限核查，无 INTERNET、无任何敏感授权，只有 AndroidX 自动生成的应用内部签名级权限 DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION；AndroidManifest.xml 无敏感 uses-permission。
- 推送：当前分支 main、HEAD `25847c20e51d14f0c6ad733421a4cf035b277478`、工作树干净，但 `git remote -v` 为空；vibelab.yaml 的 `build.repo_url` 已写 `https://github.com/Boulea7/gaze-repel-xr`，而该 GitHub 仓经 gh 查询无法解析（尚不存在），所以未推送、没有可提交的 Commit ID。
- 签名：`app/build.gradle.kts` 的 release 块默认不挂 signingConfig，产物是 `app-release-unsigned.apk`，不需要 keystore 或任何密钥；只有显式传 `-Pvibelab.localDebugSigning=true` 才用自动生成的 debug key 签名；正式签名按 Vibe Lab 云打包流程处理。
- 真机：无真机验收报告、无真机截图目录；`docs/SPEC.md` §15.3 功能走查（218 行起）与 §15.4 稳定性（229 行起）复选框全部未勾选，§15.6（249–252 行）明确真机项由仓库所有者在头显/账户侧完成、保持未勾选、不得代勾。
- IP 风险：指定侵权词表（赛博朋克、三体、看门狗、奶龙等相关词）在仓内 git grep 与全量 grep 均零命中；8 个结算称号（TitleEvaluator.kt）与烦恼团子形象、海报均为原创，「退退退」是通用动作/网络流行语，无 IP 硬伤，公开前保留一次重名检索即可。

**提交前必须做（按优先级）**：
1. 【用户授权 + Claude 执行】创建 GitHub 公开仓 `Boulea7/gaze-repel-xr` 并推送 main，核对远端 HEAD 与本地一致，把 40 位 Commit SHA 填入 Vibe Lab 表单；这是规则第 83–85 行与准入第 6 条（rules.txt 第 112 行）的硬性要求。建仓推送是外部写操作，须用户明确授权，用户也可自行执行。
2. 【Codex 或 Claude】所有提交定稿后，用 JDK 17/21（不要用 JDK 25）按 README 执行 `./gradlew clean assembleRelease`，重建与最终 HEAD 对齐的 release APK，再复跑 vibelab_check.py，目标 WARN=0 并保存输出；若重建前还有文档或物料改动，先提交再构建。
3. 【用户】在 PICO Space Pro 上按 docs/SPEC.md §15.3/§15.4 亲自验收：眼动蓄力与捏合、手柄射线/扳机与键盘三条输入路径、Hall 独立双窗口、MediaStore 分享图、设置持久化，以及连续 30 分钟无崩溃/卡死/数据丢失；完成后由用户本人勾选并回填结果，Agent 不得代勾。Claude 可提前准备采集脚本与 SOAK 报告模板、事后整理记录。
4. 【用户 + Claude】用户完成 Vibe Lab 账号注册/登录、报名表与参赛身份（含与 PICO/字节是否存在雇佣或合作关系）核对；Claude 协助整理参赛信息、AI 工具使用说明（如实写 Claude Code，Haiku 扇出 + Opus 关键步骤的混合链路）、操作说明与物料清单，提交前核对 APK、Commit ID、截图与表单一致。

**提升获奖概率的改进（最多 3 条）**：
1. 真机验收通过后，采集 1–7 张 PICO Space Pro 原生 2560×1440 画面（钩子帧→注视蓄力/捏合击退→连击大招→结算卡/分享图→Hall 双窗口→设置）替换或增补 store/detail 图，可选录 15–30 秒玩法视频填入 vibelab.yaml 的 videos，直接补强交互体验评分与准入可信度。
2. 眼动链路真机稳定后，再在 vibelab.yaml 的 build.features 增报 `eye_tracking`（当前只声明 controller_support 是诚实口径），并用真机证据展示注视蓄力+捏合、手柄兜底、Hall 双窗口协同、空间音频与刻意触觉，对应创新 25 分与功能设计 25 分评分点。
3. 补齐 CONTRIBUTING/架构说明、PICO CLI 构建安装与排查记录、3 分钟路演演示脚本（规则提到开源、可被其他开发者二次开发有额外加分，路演表现占 10 分）；公开提交前对「眼神退退退/Gaze Repel」做一次中国商标网第 9/42 类与应用商店重名检索。

**总体判断**：代码、83 项测试、检查器与商店物料均无 FAIL，作品类型与赛道匹配，无 IP/隐私/权限硬伤；剩余三件事里建仓推送与 APK 重建属于机械收尾加用户授权，真机验收是用户侧决定性步骤但清单明确、有 JVM 等价测试兜底，按倒排计划在截止前可完成， readiness 评级为「差 1~2 步」。

### 灯下回信（`lamp-letters-xr`）

**一句话介绍**：一盏暖色台灯下的全离线空间写信应用：注视信封约 1 秒（或捏合、手柄扳机、按钮、Enter）启封，信纸在独立竖幅窗口以 Noto Serif SC 衬线排版阅读，第三个窗口写普通信或设定启封日的未来信；Kotlin 加 PICO Spatial SDK 6.3.4 Spatial Compose 三窗口实现，面向 PICO Space Pro（PICO OS 6）与 Vibe Lab。

**类型与赛道判断**：

- 作品类型：官方规则四种作品类型的第 1 类「Android 空间应用」——`/tmp/claude-takeover/rulespdf/rules.txt` 第 27 行定义为「使用了 Android Spatial SDK 开发的 PICO 空间应用」；本仓依赖 PICO Spatial SDK BOM 6.3.4 的 Spatial Compose（spatial-core/foundation/ui.* 等），`vibelab.yaml` 标 `build.tech_stack: android_spatial`，`docs/SPEC.md` 第 6 行明确目标为赛道一 Android 空间应用。
- 赛道归属：赛道一「Spatial 空间应用创作」（rules.txt 第 56–60 行：作品应使用 PICO Spatial SDK 完成与场景匹配的空间界面或内容呈现、支持用户完成核心操作，并具备清晰稳定的使用流程）；三窗口协同与注视/捏合/手柄/键盘多路径正是该赛道要求的核心操作。
- 交叉情况：无交叉。不含 Unity/PICO Unity SDK、Unreal、OpenXR 全沉浸或 WebXR；v1 只用三个 Planar WindowContainer 的 Shared Space 式多窗口，`docs/SPEC.md` 第 93 行写明 v1 不使用 Stage/Full Space。

**现状（只读核查，事实基准 2026-12-04）**：

- 测试：JVM 单元测试 113 个全部通过（106 纯 JVM + 7 Roborazzi 截图），20 个 TEST-*.xml 汇总为 0 failures / 0 errors / 0 skipped，与 README 第 67 行声明一致；仓内另有 61 项 Python 工具测试（39 项 VibeLab 规则 + 22 项图标管线）记录全部通过。
- 检查器：`vibelab_check.py` v1.2.0 只读运行、exit 0，汇总 PASS 22 · WARN 1 · FAIL 0，结论 PASS 无阻断；唯一 WARN 是「APK 构建时效」——现存 release APK 时间 05:57 早于商店物料提交 6a6284c（06:43）与 HEAD 4506f70（06:53）。
- 真实截图：`store/screens/real-*.png` 7 张全部存在且与 HEAD blob 哈希逐一一致，是 Roborazzi + Robolectric 在 JVM 上渲染的真实 Compose 界面（含中英、四季主题、两档最小窗宽、信纸窗、未来信写信台），不是头显截图。
- 隐私：`PRIVACY.md` 为中英双语同文件（2026-12-04 v0.1.0），明确不申请 INTERNET、无网络请求/统计分析/崩溃上报/广告/账号；信件、草稿、进度与设置仅存应用私有目录，导出经系统 Storage Access Framework 由用户选择位置，不申请存储权限。
- 权限：`app/src/main/AndroidManifest.xml` 没有任何 `<uses-permission>`，仅有 `android.hardware.vr.headtracking` 的 `uses-feature required=false` 与 PICO Spatial 元数据；对现存 APK 用 aapt2 dump permissions/badging 核验，也只见 androidx 自动生成的包名相关项。
- 推送：本地共 11 个提交、`git status --porcelain` 干净，HEAD 为 `4506f7083c6e140d7f290d9170b5a82fb718d5f2`；`git remote -v` 为空、无 refs/remotes；`vibelab.yaml` 登记的 `Boulea7/lamp-letters-xr` 在 GitHub 不存在（`gh repo view` 与 `git ls-remote` 均返回 not found，gh 已登录 Boulea7 账号）。
- 签名：`app/build.gradle.kts` 的 release 块默认不挂任何 signingConfig，`assembleRelease` 产出 `app-release-unsigned.apk`（约 41 MB，2026-12-04 05:57，aapt2 可解析）；仅当显式传 `-Pvibelab.localDebugSigning=true` 时才用自动生成的 debug keystore 出可 adb 安装的包，正式签名尚未配置。
- 真机：无任何 PICO Space Pro 验收记录；`docs/SPEC.md` §12.2–12.4 真机清单（冷启动持久化、注视/捏合/按钮/键盘四路径、三窗口同步与最小尺寸、未来信到期、草稿与清除、SAF 导出、种子信与中英切换、八项设置、30 分钟 soak、飞行模式、损坏 JSON 注入）全部为未勾选 `[ ]`，全仓无头显截图或验收报告。
- IP 风险：任务指定敏感词在 `git grep` 跟踪文件与工作树递归 grep 均 0 命中；放宽到 cyberpunk/arcane/赛博朋克等近义词，全仓仅 `docs/VIBELAB_RULES.md` 第 247 行研究笔记引用兄弟仓标签清单一处，不在本 App 字符串、vibelab.yaml、Manifest 或商店像素中，IP 硬伤风险低。

**提交前必须做（按优先级，写清负责人）**：

1. 【用户授权 → Claude 执行】授权后在已登录的 GitHub 账号下创建公开仓并推送：`gh repo create Boulea7/lamp-letters-xr --public --source=/Users/ln/Developer/Personal/lamp-letters-xr`，推送 main 后核对远端 HEAD 与本地 4506f70 一致；这是赛规仓库关联与参赛 Commit ID 的前提。
2. 【Claude】用 JDK 21（mise temurin-21）与本机 Android SDK 重建 Release APK；真机安装包加 `-Pvibelab.localDebugSigning=true` 构建，随后重跑 vibelab_check，使 APK 时效 WARN 清零，以新检查结果作为提交结论。
3. 【用户/QA 执行，Claude 可准备走查脚本与记录模板】按 `docs/SPEC.md` §12.2–12.4 在 PICO Space Pro 完成真机走查与 30 分钟 soak，留存真机截图和逐项勾选的验收记录；可预约 2026-12-04 至 12-18 每周五至周日北京/上海/广州的官方真机调试场次。
4. 【Claude】修正 `README.md` 第 19 行图注与 `ASSET_CREDITS.md` 第 48–51 行的图源表述：海报与 detail 图实际由 `tools/make_poster.py` 合成 `store/screens/real-*.png`（JVM 真实 Compose 渲染，提交 9bc5631/6a6284c），并非 `tools/make_lamp_assets.py` 纯 Pillow 绘制；并按 `store/README.md` 流程补真机 2560×1440 商店图。
5. 【用户 + Claude】在赛事官网/Vibe Lab 当期表单核对 `【PICO Space Program 参赛作品】` 前缀位置（官方 PDF/首页未逐字检出该串，现按团队口径放在简介首行，checker 已 PASS）；用 pico-release-cli 或网页表单创建云端草稿并回填 `vibelab.yaml` 的 `app.id`（当前 null）；提交时锁定与推送 HEAD 一致的完整 40 位 SHA。报名与提交截止为 2026-12-19 09:00 北京时间（rules.txt 第 10 行）。

**提升获奖概率的改进（≤3 条）**：

1. 录制 30–90 秒真机演示视频（注视 1 秒启封 → 三窗口状态同步 → 未来信倒计时 → TXT/PNG 导出 → 中英切换与无障碍开关），填入 `vibelab.yaml` 的 `videos`（当前为空，最多 3 个 MP4），用于商店详情页与 2026-12-26 北京决赛路演。
2. 推送后确认 `.github/workflows/ci.yml` 在 GitHub Actions 跑绿（JDK17 assembleRelease + vibelab_check + 61 项 Python 测试），补跑团队 spatial-lint `cli.mjs --strict` 并把 PASS 报告存入 `docs/`，在 README 给出可核验的构建与门禁证据。
3. 真机验证注视/捏合对应的 Spatial 能力后，据实把 `vibelab.yaml` features 从仅 controller_support 增补 eye_tracking/hand_tracking（必须保留手柄/按钮降级路径并 QA），并准备 3 分钟全离线路演 demo 脚本与录屏备份，防现场网络或设备问题。

**总体判断**：作品类型与赛道完全对口、IP 无硬伤、代码与测试/检查器已达无 FAIL 水平；建仓推送与 APK 重建是分钟级机械动作（推送需用户明确授权），文档表述修正是小改；唯一需要头显与时间的硬证据是真机验收，清单与执行路径已齐备，距截止还有约两周，按优先级完成即可提交，评级「差 1~2 步」。

### FocusSpace 专注舱（`focusspace-xr`）

**一句话介绍**：面向 PICO Space Pro（PICO OS 6、PICO Spatial SDK 6.3.4 Spatial Compose）的完全离线空间专注工具，把番茄钟、五轨可混音白噪音、原创暖木电子木鱼、休息呼吸引导和独立统计窗口放进同一扇白色液态玻璃空间窗口；零权限、无账号、无数据收集，默认中文、可切英文。

**作品类型与赛道判断**：本作为 rules.txt 第 27 行定义的「Android 空间应用」（使用 Android Spatial SDK 开发的 PICO 空间应用），所属赛道为第 56–60 行的「Spatial 空间应用创作」。
**交叉情况**：与第 28–31 行的 Unity 空间应用、Unity XR、Unreal XR 无交叉。仓库是单一 Android application 模块，Kotlin 主源 41 个 .kt 约 8184 行，路线为 Jetpack Compose + PICO Spatial SDK BOM 6.3.4（core/foundation/ui.platform/ui.foundation/ui.design/ui.sense/tracking）；Manifest 注册 LaunchActivity（MAIN/LAUNCHER、exported、singleTask）并挂 PICO Spatial 窗口容器元数据，W1 `MainPlanarWindow`（Form.Planar=1、1120×720dp）与 W2 `focus_stats` 统计窗是两个可在 Shared Space 同屏排布的平面空间窗；无 Unity/UE 工程，也不是 Full Space 独占形态。

**现状（事实基准 2026-12-04，本地 HEAD `8a863b5`，工作树干净）**：
- 测试：app/build/test-results 共 15 份 JUnit XML，汇总 118 tests、0 failures、0 errors、0 skipped；其中 14 个 JVM 单元测试类共 111 条全绿（README 仍写旧口径「104 个 JVM 单元测试」，实际数量已增长）。
- 检查器：已按指定命令运行 vibelab_check.py v1.2.0（规则基线 vibelab_rules.json schema 1.0.0、证据基准 2026-12-04），自动探测到 app/build/outputs/apk/release/app-release-unsigned.apk，结果「PASS 21 · WARN 0 · FAIL 0」，结论为全部检查通过，进程退出码 0，无任何 FAIL/WARN 项名。
- 真实截图：store/screens/ 有 7 张 `real-*.png`（均 2240×1440、463–658KB，被 git 跟踪，353c1b8 引入、fcac223 修订），核查方目视 real-desk-running-zh.png 确认是 app 真实 Compose UI 的 JVM 渲染帧，覆盖 W1 运行中中英、木鱼敲击/控件、休息呼吸、五轨混音、W2 统计周历；但这些是 Compose JVM 渲染帧而非头显真机截图，docs/screenshots/ 目录不存在。
- 隐私：根目录 PRIVACY.md（4930 字节，生效日期 2026-12-04）为中英双语，主体中文 7 节并附英文摘要；声明不申请 INTERNET 等任何网络权限，无遥测/崩溃上报/广告/云同步 SDK，设置存 SharedPreferences("focusspace_settings")，统计存 filesDir/focusspace/focus-log.json。
- 权限：用本机 Android SDK build-tools 的 aapt2 对 release 与 debug 两个 APK 分别 dump permissions，均只有 AndroidX 构建自动生成的应用自有 signature 级 `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`，无 INTERNET、相机、麦克风等权限，与隐私声明一致。
- IP 命名：按任务指定敏感词表对当前 HEAD 工作树（排除 .git/build/.gradle/.kotlin）与 release APK 的 `strings` 扫描均 0 命中，无赛博朋克/三体/看门狗等知名 IP 元素，IP 硬伤风险低；音频为 CC0 素材或固定种子程序合成，来源与许可见 ASSET_CREDITS.md。
- 推送：本地 `git remote -v` 为空、无任何 remote 配置、main 无 upstream、仅本地 main 单分支且无 tag；README.md 与 vibelab.yaml 第 65–66 行声称仓库为作者 GitHub 账号下的 `focusspace-xr`（public），但用已登录且含 repo scope 的 gh 核查，`gh repo view` 返回 Could not resolve、REST commits/main 返回 404，即声明的远端仓尚不存在，参赛版本 Commit ID 无从填写。
- 签名：app/build.gradle.kts 的 buildTypes.release 块不设置 signingConfig，注释明确 Vibe Lab 云端用平台密钥签名，默认 assembleRelease 产出 app-release-unsigned.apk、构建不需要 keystore 或密钥；仅保留 `vibelab.localDebugSigning` 可选本地调试签名分支。
- 构建链：AGP 8.13.2、Kotlin 2.1.20、Gradle wrapper 8.13，compileSdk/targetSdk 35、minSdk 32，Java/Kotlin 字节码目标 11（兼容云 JDK 17 与本机 JDK 21），abiFilters 仅 arm64-v8a；release 与 debug APK 产物均在。
- 真机：无任何真机验收记录。docs/ 仅 SPEC.md 与 VIBELAB_RULES.md；SPEC.md §11 验收清单 14 个复选框全部未勾选（`- [ ]`=14、`- [x]`=0）；无 docs/soak-focusspace-*.md 报告；README 第 39–44 行列出的 w1-desk.png、w2-stats.png、breathing.png、settings.png 均不存在；§11.4 的 30 分钟连续运行方案与 <3 分钟真实实录仍是待执行方案，团队里程碑 Day9 真机第一轮（12-13）、Day10 30 分钟 soak 与报告（12-14）晚于核查日。

**提交前必须做（按优先级，含责任人）**：
1. 【用户 · P0 赛规硬门槛】GitHub 关联仓库与参赛 Commit ID（rules.txt 第 83 行）：用户在本人已登录的 GitHub 账号创建公开仓 `focusspace-xr`，把本地 main 全历史推送上去；也可由用户明确授权后让 Claude 执行建仓/推送，推送后核对远端 HEAD 并把参赛版本 Commit ID 交回，填入提交材料与 vibelab.yaml。
2. 【用户 · P0 准入门槛】真机验收（rules.txt 第 107–113 行）：在 PICO Space Pro 上按 docs/SPEC.md §11.4 执行可安装/启动/退出、W1+W2 同屏、键盘/眼手捏合/手柄扳机三通道与核心流程，完成连续 30 分钟 soak，产出 docs/soak-focusspace-<date>.md、逐项勾选 §11 的 14 个复选框、补 2560×1440 真机截图与 <3 分钟真实实录；adb 与佩戴由用户本人完成，Agent 不运行 adb。
3. 【用户 · P1 提交实体】Vibe Lab 应用草稿与最终提交：在 Vibe Lab 开发者后台（developer-cn.picoxr.com/vibelab/myapp）创建应用草稿，或本机安装官方 pico-release-cli-cn 后走 `pico-release-cli-cn add`；完成实名账号与网页表单提交；当前 vibelab.yaml `app.id: null`，草稿创建后回填数字 App ID。
4. 【Codex/Claude · P2 机械收尾】物料与 CI：真机截图到位后重跑 tools/make_poster.py，用真机图替换 store/detail-1.jpg 并补齐 detail-2..7；同步收口顶层 README.md 第 35–44 行与 ASSET_CREDITS.md 第 84–88 行仍称「管线脚本 mock」的旧表述（ede04bf 后已改用真实 Compose 渲染帧）；仓库推送后确认 .github/workflows/ci.yml 在 JDK 17 下跑通 assembleRelease、tools/vibelab_check.py 与 `python3 -I -m unittest discover -s tools`，保留绿色 CI 证据（现有 118 条 XML 来自本机 JDK 21）。

**提升获奖概率的改进（≤3 条）**：
1. 先用已提交的 7 张真实 Compose 渲染帧经 `tools/make_poster.py --screenshot` 扩展 detail-2.jpg..detail-7.jpg 叙事组图（W1 运行中英、木鱼敲击/控件、休息呼吸、五轨混音、W2 统计周历），在真机截图到位前把核心流程与双窗口讲完整，真机图出来后逐张替换；当前 vibelab.yaml detail_images 仅 detail-1.jpg 一张。
2. 真机验证后录制 <3 分钟真实头显实录，并按 rules.txt 评分口径把已实现的 PICO 触觉适配（app/src/main/kotlin 下 SpatialHapticFeedback.kt，71 行）与空间音频提示（SpatialAudioCuePlayer.kt，106 行）在不夸大的前提下补入 vibelab.yaml features；交互体验 15 分明确「这是一款真正的空间应用，多窗口是基本要求」，创新 25 分看独特亮点，双窗 + 木鱼 + 离线零权限是现成差异化主线。
3. 推送后补齐 JDK 17 云口径绿色 CI 证据，并让提交介绍对齐评分五维度权重（创新 25、界面视觉 15、交互体验 15、核心功能与用户价值 25、完成度 10、路演表现 10），把 118 条全绿测试、双语隐私政策、零权限实测作为完成度与可信度的硬支撑。

**就绪判断**：代码、测试、自动检查器、隐私与权限、IP 命名、类型赛道匹配均已核查通过，没有已知未解决的技术阻断或资格硬伤；剩余差距集中在两项赛规硬性证据（GitHub 仓库与 Commit ID、真机 30 分钟准入）和 Vibe Lab 账号/草稿动作，每项都有明确责任人与现成操作脚本，属于授权 + 一次真机执行 + 机械收尾，故评为「差 1~2 步」。
在用户完成推送授权与真机 soak 证据之前，本作品不满足「可提交」的证据齐备条件；若真机三通道或 30 分钟 soak 发现阻断问题，则需按修复工作量重新定级。

本小节仅依据只读核查事实包并核对 rules.txt 行号写成，未修改仓库、未构建、未运行 adb；文中不含 IP 地址、设备序列号、adb 传输地址、个人姓名或凭据。

### 临摹台 TraceSpace（`tracespace-xr`）

> 更新（2026-12-04 07:40）：下文「核心 MR 运行时零接线」描述的是主分支。分支 `claude/wire-mr-runtime` 已接入描图台的 MIT 跟踪内核（平面跟踪、头姿、三点取点、米制纸面、档案恢复），185 个测试全绿、检查器 0 FAIL；真机精度与 30 分钟稳定性仍未验收。是否合并取决于临摹类应用选哪一款（见看板）。

**一句话介绍**：面向 PICO Space Pro 的离线 MR 空间临摹/墙绘起型投影台——从 16 张原创线稿或本地图片选图，经三点标定把半透明图层按真实米制尺寸对齐到纸面/墙面，调节后照着描红，全程离线、无账号。

**作品类型与赛道判断**

- 作品类型：规则第 27 行定义的第 1 种「Android 空间应用：使用了 Android Spatial SDK 开发的 PICO 空间应用」。仓内使用 PICO Spatial SDK 6.3.4 的 Spatial Compose 全套依赖，Kotlin 原生；Manifest 注册 1120×820dp 主平面窗 W1，代码内另有 620×720dp 独立控制台窗 W2（id `tracespace_console`），并声明 `Stage(id=TracePaperStage, immersion=Immersion(0,0,100), Mixed)`。
- 赛道：对应规则第 56-60 行第一条「Spatial 空间应用创作」，形态符合第 39-47 行 Spatial App 与 Shared Space 描述；`vibelab.yaml` 第 84 行 `tech_stack: android_spatial`，判定无歧义。
- 交叉情况：核心体验是 MR 透视描图，能力词与第 67-71 行「沉浸内容创作」赛道的 MR 条目相近；但规则第 36-37、42-43 行要求按主要技术栈、应用形态和核心体验定赛道，不能只因含 3D/MR 或可进入独占空间改判。本仓技术栈与双 Planar 窗口明确落在 Spatial 赛道，不存在同内容跨赛道申领；只有后续把 Stage 改成 Full Space/OpenXR 路线时才需主办方按第 36-37 行确认归属。

**现状（事实基准 2026-12-04，只读核查）**

- 测试：`app/build/test-results` 14 个 XML 汇总 102 tests / 0 failures / 0 errors / 0 skipped（13 个纯 JVM 类 96 例，含 CalibrationMachine、Geometry、Codec、SessionReducer 等；另 6 个 Roborazzi 截图测试）；仓内 Python 工具测试 66 个。
- 检查器：`vibelab_check.py` v1.2.0 末次运行 PASS 26 · WARN 1 · FAIL 0，退出码 0；唯一 WARN 为「APK 构建时效」——release APK 建于 06:33，早于检查期间并发会话的 docs-only 提交 `8700aca`（06:53）。
- 真实截图：`store/screens/real-*.png` 共 6 张且全部跟踪存在，但都是 Roborazzi+Robolectric 在 JVM 渲染的真实 Compose 界面树，不是头显截图；`store/detail-1.jpg` 是带「示意」徽标的程序合成 MR 图，已如实标注，合规但不能充当真机证明。
- 隐私：根目录与 `docs/` 各有一份中英双语 `PRIVACY.md`（根版 152 行，中文第 17 行起、英文第 79 行起），应用内入口为「设置 → 关于 → 隐私政策」；政策写明完全离线、无账号、无分析/崩溃上报/广告 SDK。
- 权限：aapt2 分别核查 debug 与 unsigned release 两个 APK，`uses-permission` 仅 `com.picovr.permission.SPATIAL_DATA`（平面/头姿标定）和 AndroidX 自动生成的 `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`；不申请 INTERNET。
- 推送：本地仓无任何 remote、`main` 无 upstream；用已登录 gh 账号核查，预期仓库 `Boulea7/tracespace-xr` 返回 404、仓库列表中不存在；`vibelab.yaml` 已声明该 `repo_url`，参赛 Commit ID 尚未冻结。
- 签名：release buildType 默认不挂 signingConfig，现存产物为 `app-release-unsigned.apk`（构建注释与 CI 工作流均设计为云/CI 出 unsigned、由平台密钥签名）；唯一本地开关 `-Pvibelab.localDebugSigning` 是复用 debug keystore，无正式签名 keystore。
- 真机：无任何真机验收记录——`docs/` 仅有 PRIVACY、SPEC、VIBELAB_RULES 三个文件，缺 SPEC 第 301 行要求的 `docs/soak-tracespace-<date>.md`；README 第 39-40 行两个设备里程碑复选框未勾选；README 第 38 行与 `vibelab.yaml` 第 90-92 行自认 TracePaperStage 只有 Stage 声明与准星/HUD 外壳，真实 PlaneTracking/HMD/CalibrationMachine 运行时与米制投影叠加未落地；SPEC 第 310 行排期真机在 12-13/14。
- IP：任务指定敏感词表与扩展复查词表对跟踪文件 `git grep` 命中均为 0；16 张线稿为原创，vendored 标定内核为 MIT 快照并已登记 `THIRD_PARTY_NOTICES.md`，提示音为 CC0 并在 `ASSET_CREDITS.md` 登记，代码 LICENSE 为 Apache-2.0。

**提交前必须做（按优先级）**

1. 【用户】授权与拍板：明确授权在既定 GitHub 账号创建公开仓并推送 main（建仓/推送是外部写操作，未授权前不执行）；确认 Vibe Lab 真实账号与报名身份；确认提交入口与签名口径——走 Vibe Lab CLI 云打包则 unsigned 由平台签名、现状可接受，若直接在 PICO Space Program 官网传 APK，则需先配正式签名 keystore 或向官方确认签名要求；安排 PICO Space Pro 真机时间（README 记载核查时头显由用户使用，设备操作需用户在场）。
2. 【Claude】补齐核心运行时（临摹台属 Claude 泳道；`third_party/tracing-kernel` 来自 Codex 描图台的 MIT 快照，可参考描图台已接通的实现，取舍见 `reviews/TRACING_APPS_COMPARE.md`）（最大阻断，工作量以人日计）：实现 TracePaperStage 真实 PlaneTracking/HMD 位姿、米制投影叠加与三点标定闭环，达成 SPEC 的 100mm 标定精度目标（叠加方框目标 ≤3mm），把 `third_party/tracing-kernel` 的 MIT 内核产品化接入 CalibrationMachine，并补测试与跟踪不可用的降级路径。这是准入门槛第 2 条「核心功能真实可用」（规则第 108 行）的前提；不完成则作品只是可操作的界面外壳。
3. 【用户操作 + Claude 采集】真机验收：在 PICO Space Pro 按 SPEC 第 301-306 行走完选图（内置线稿/SAF/U 盘/分享/GazeDrop）→ A4 校准页 → 三点标定 → MR 半透明描图 → W2 透明度/大小/旋转/五色/锁定 → 锚点恢复，完成 30 分钟 6 轮 soak；产出脱敏的 `docs/soak-tracespace-<date>.md`，记录 0 崩溃/0 ANR、标定误差、PSS/温度/帧率采样；验收结论由用户确认，复选框不由 Agent 代勾。
4. 【Claude】证据入仓与冻结：补拍真机 2560×1440 截图与短视频，替换或新增 `store/detail-*.jpg` 槽位并同步 `vibelab.yaml` 叙事（真机验证通过前 `features` 只保留 `controller_support`，不勾 mixed_reality）；所有修改提交后用 JDK21 离线重跑 `./gradlew assembleRelease`，复跑 102+66 测试与 vibelab_check，消除 APK 时效 WARN；获授权后建仓、`remote add origin`、推送并锁定 40 位 Commit ID，填入 `vibelab.yaml` 或提交表单（规则第 83-92、112 行）。
5. 【用户】正式提交：在 2026-12-19 09:00（北京时间，规则第 10、14 行）截止前完成官网/Vibe Lab 报名与材料提交，确认最后一次有效提交的安装包与 Commit ID 一致（规则第 102-104 行）。

**提升获奖概率的改进（≤3 条）**

1. 补一条 30-60 秒一镜到底真机演示视频（选图→A4 校准→三点标定→MR 描红→W2 调节→锚点恢复），按规范 MP4 1080p/1440p、≤500MB 放入 `vibelab.yaml` videos；视频为选填（规则第 101 行），但是初筛与决赛路演中证明核心功能真实可用的最高价值素材。
2. 把量化证据写进提交简介与评审材料：真机标定实测误差、30 分钟 soak 的 0 崩溃/0 ANR 与 PSS/温度数据、102 个 JVM 测试 + 66 个 Python 工具测试 + checker 全绿值，直接对应评分维度（创新 25、功能设计 25、完成度 10，规则第 119-137 行）。
3. 公开仓上线后补 README 徽章、Release v0.1.0 与可下载 APK、根目录构建与操作说明（JDK21/17、ANDROID_HOME、离线命令），并对中英双语文案和全部商店图做母语/OCR 校对；重点呈现 W1+W2 双窗真实透视——交互体验维度明确把多窗口列为基本要求（规则第 127-130 行）。

**总体判断**：类型与赛道匹配、代码/测试/物料/隐私/IP 底座扎实且检查器无 FAIL，但核心 MR 跟踪运行时尚未落地、真机与推送两项硬证据均为空白，按四档口径属「差较多」；距截止还有 15 天，按 SPEC 排期 12-13/14 真机、12-17 冻结可行，但 Codex 的运行时开发是关键路径，需立即开工并由用户尽快授权建仓与安排设备。

### 抽象名画馆 · 黄团修复师（`meme-museum-xr`）

**一句话介绍：** 原创黄色团子「黄团」把六幅公有领域世界名画涂鸦成 meme，玩家在 PICO Spatial 平面面板里通过找黄团、光序点亮、碎片拼图三类谜题修复名画、收集星级证书，并点亮美术馆；中英双语、全程离线的空间解谜游戏（英文名 Meme Museum: Blob Restorer）。

**作品类型与赛道判断：**
- 按 `/tmp/claude-takeover/rulespdf/rules.txt` 第 27-31 行，本作是四种提交类型中的「Android 空间应用」（第 27 行：使用 Android Spatial SDK 开发的 PICO 空间应用）；对应第 4-6 行三条赛道中的赛道一「Spatial 空间应用创作」，方向上符合第 56-60 行「使用 PICO Spatial SDK、空间界面与场景匹配、支持用户完成核心操作」。
- 类型证据：工程依赖 `com.pico.spatial:bom:6.3.4` 的 core/foundation/ui/sense/tracking 构件，入口 `LaunchActivity` 继承 PICO Spatial 的 `SpatialLaunchActivity`，Manifest 声明 `pico.spatial.use_experimental_api=1`、windowcontainer 元数据与 PXRC 三层 3D 图标。
- 交叉情况：核心玩法是无构建依赖的 Web/three.js 游戏核心，构建时同步进 assets，经 WebViewAssetLoader 离线装入 Kotlin Spatial Compose 宿主的单个 1280×720 Planar 窗口；不是 Unity/Unreal，也未做 Full Space 全沉浸。按规则第 36-37 行「按主要技术栈和应用形态选一条赛道，交叉由主办方确认」，归赛道一/Android 空间应用成立，但材料里要讲清「Android Spatial 宿主 + 离线 Web 核心」的混合栈。
- 评分短板：规则第 127-130 行「交互体验 15」明确写「这是一款真正的空间应用，多窗口是基本要求」；当前只有一个 DefaultWindowContainer，已依赖的 spatial-ui-sense/tracking 未在主源码 import，空间能力基本没用上。
- 知识产权：指定禁用词扫描在跟踪文件中仅 2 个命中行，都在 `docs/GDD.md` 第 401、1053 行，内容是「严禁使用奶龙/奶蛙或任何已有角色」的原创设计禁令；代码、Web 字符串、vibelab.yaml、商店文案对相关 IP 词零命中。六幅画均为公有领域名画，仓库附素材许可台账，IP 硬伤风险低。

**现状（只读核查事实）：**
- 测试：Web 核心实跑 `npm test`（Node v26.13.1，17 个测试文件）结果 109/109 通过、0 失败，与 README 第 112 行一致；Android 侧 4 个 JUnit 文件共 24 个 `@Test` 在仓（宿主桥 14、下载策略 5、震动策略 3、Manifest 权限 2），与 README 第 121-125 行一致，但尚未生成 test-results XML；CI 已配置 assembleRelease、testDebugUnitTest、npm test、checker 与 Python 测试。
- 检查器：`vibelab_check.py` 首跑（HEAD 1372461，APK 与 HEAD 时间同步）汇总 PASS 27 · WARN 0 · FAIL 0、结论 PASS，覆盖仓库结构、禁用项扫描、Gradle 8.13/AGP 8.13.2/SDK35-min32/arm64-v8a/16KB 对齐、vibelab.yaml 契约、9 张物料尺寸体积、APK 42.75MiB<100MiB、zipalign -P16；审计期间另一会话把 docs 改动提交为 bf24791（06:53），现有 APK 停在 05:59，早于 HEAD，复跑出现 1 个「APK 构建时效」WARN。
- 真实截图：`store/detail-1..7.jpg` 是无头 Chromium 以 1280×720 CSS 像素、deviceScaleFactor=2 驱动真实 Web 核心（终章图由真实通关逻辑驱动到 18/18）截取 2560×1440 PNG 后转 JPEG q90 的玩法图，`store/README.md` 第 103-114 行写明流程并声明可字节复现，核查者目视确认 detail-3.jpg 等是真实 UI；但约定路径 `store/screens/real-*.png` 不存在（`store/screens/` 目录缺失），`docs/media/` 7 张均为桌面/无头浏览器渲染图，没有 PICO 头显实拍或验收报告。
- 隐私：`PRIVACY.md`（更新日期 2026-12-04）为中英双语完整对照，各 6 条：完全离线、无账号、不收集个人信息、不申请 INTERNET 且仅 VIBRATE；进度存应用私有 SharedPreferences/localStorage 且 allowBackup=false；导出导入走系统文件选择器；无统计/广告/崩溃 SDK；联系邮箱由创作者提交时提供、不写入仓库。
- 权限与包体：aapt2 实测 uses-permission 仅 `android.permission.VIBRATE`，外加 AGP 自动生成的 `io.github.boulea7.mememuseum.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`；badging 为 package `io.github.boulea7.mememuseum`、versionCode 1、versionName 0.1.0、compile/targetSdk 35、应用名「抽象名画馆」/「Meme Museum」；APK 42.75 MiB，低于 100 MiB 上限。
- 推送：本地仓库无任何 remote（`git remote` 计数 0），`.git/config` 只有 core 段，main 无 upstream，`git status -sb` 为 `## main`，工作树干净，HEAD 为 `bf24791`；GitHub 上不存在该仓库（`gh repo view` 报 Could not resolve，仓库列表无此项）。规则第 83-85、112-113 行要求所有项目关联 GitHub 仓库并提交对应 Commit ID，当前这条材料缺失。
- 签名：`app/build.gradle.kts` 第 28-44 行 release 块默认不附 signingConfig，按 Vibe Lab 云打包设计一律产出 `app-release-unsigned.apk`，构建不需要 keystore 或任何秘密；仅显式传 `-Pvibelab.localDebugSigning=true` 时才用自动生成的 debug keystore 签名供本地 adb 装机，该标志默认 OFF，CI 也不设置。
- 真机：未做真机验证，无验收记录。README 第 156-157、205-206、302-304、372-376 行多处自认「真机手柄马达表现待头显验收」「未执行任何 adb」「真机/ADB 验收与建仓推送是单独授权的后续步骤」；`docs/GDD.md` 第 992 行 §17.3 是人工设备验收协议（30 分钟佩戴、手柄/手势/gaze、帧率发热），§18 验收清单复选框全部未勾。按规则第 107-113 行，可安装启动、核心流程可用、连续 30 分钟无崩溃/卡死/丢档是准入门槛，不满足不进入正式评分。

**提交前必须做（按优先级，注明责任人）：**
1. 【P0｜用户 + Codex】完成真实 PICO Space Pro 真机验收并留证：用当前 HEAD 构建可装机包（本地 adb 安装走 debug 签名开关），走通启动→环形画廊→六画三类谜题→修复演出/证书→终章主流程，验证手柄震动与返回/菜单键；按规则第 109 行做连续 30 分钟无崩溃/卡死/丢档（短时体验可重复完整通关），保存头显截图或验收记录到 `docs/` 并勾选 GDD §18；用户负责提供头显、佩戴体验与按键/震动确认，Codex 负责 adb 安装、走查、抓日志截图和写报告，若发现阻断缺陷由 Codex 修复。
2. 【P0｜Claude】用 JDK17 重跑 `./gradlew assembleRelease`，让 APK 对齐 HEAD `bf24791`，再重跑 `vibelab_check.py` 回到 PASS 27 / WARN 0 / FAIL 0，留存构建与检查输出；若第 1 步产生代码修复，以修复后的新提交为准再构建、再检查一次。
3. 【P1｜用户授权 + Claude 执行】创建创作者 GitHub 账号下的同名公开仓 `meme-museum-xr`（目标路径 `github.com/Boulea7/meme-museum-xr`），配置 origin 并推送 main（HEAD `bf24791` 或修复后的新提交），把仓库地址与 Commit ID 填入提交材料；推送后确认 `.github/workflows/ci.yml` 跑绿并留存报告。建仓与推送属于外部发布，必须先取得用户明确授权。
4. 【P1｜用户为主 + Claude 协助】完成 Vibe Lab 账号侧提交：用 pico-release-cli 或官方网页创建云草稿，把数字 App ID 回填 `vibelab.yaml` 的 `app.id`（当前为 `null`）；由创作者本人核对 `ai_tool="Claude Code"`、`ai_model="Claude Opus 5.5"` 与实际工具链一致（checker 明确提示真实性由创作者负责），提供联系邮箱与参赛资格声明，并按 `docs/VIBELAB_RULES.md` §10 及规则第 88-101 行复核当期表单/CLI 字段与物料规范；全部动作须在 2026-12-19 09:00（规则第 10、14 行）截止前完成。

**提升获奖概率的改进（最多 3 条）：**
1. 补空间化能力，直接对准「交互体验 15」评分点（规则第 127-130 行）：增加第二个空间面板（证书图鉴/地图/设置悬浮窗），或接入空间锚点、平面检测、手部射线，把已依赖的 spatial-ui-sense/tracking 用进主源码，并在真机上验证手柄/手势交互与震动反馈是否自然。
2. 建立可复现的真实界面证据链：补 `store/screens/real-*.png`，把无头 CDP 捕获脚本与 01-title…07-finale-full 原始 2560×1440 PNG 入库（目前只提交转换后的 detail-1..7.jpg，捕获脚本不在 tools/）；新增真机验收报告（头显截图/视频、30 分钟 soak、帧率与发热记录），并在商店图或 store/README 中更显式标注海报为「真实截图+排版合成」。
3. 让 CI 与测试证据落地：推送后跑一次绿色 CI，留存 24 个 Kotlin 单测 XML 报告，提交说明附上 Web 109 / Kotlin 24 / Python 44 的最新测试结果，使 README、vibelab.yaml 与 CI 产物的数字互相一致，支撑「功能设计」与「完成度」维度。

### 激光派对 Laser Party（`laser-party-xr`）

一句话介绍：面向 PICO Space Pro 的原创本地多人 MR 派对游戏——一人戴头显在前方约 2 米的固定激光平面上躲避程序化生成的 16 种激光网格，朋友们用手机扫码零安装加入，担任激光操作员（触发图案/扫掠/慢动作）或计分观众，热座轮换、连击计分，一局 60–90 秒。

**作品类型与赛道判断**

- 实际形态是「WebXR 全沉浸 MR 网页应用（PICO Browser 运行）+ 零安装手机 PWA + Go 局域网中继」的多端派对系统；仓内没有 Android Spatial SDK、Gradle、AndroidManifest、Kotlin、Unity 或 Unreal 工程，检查器也判定它不是 Gradle 工程根。
- 规则第 27–31 行定义的四种作品类型全部要求原生 SDK 形态（Android Spatial、PICO Unity Spatial、PICO Unity OpenXR/PICO XR、PICO Unreal），本作品四种都不属于。
- 最接近第三赛道「沉浸内容创作」（规则第 67–71 行：完成所采用引擎及 XR 工具链的必要配置，实现稳定追踪、渲染与输入反馈、完整核心体验并兼顾舒适度性能，可加入透视/MR 并鼓励 OpenXR 兼容）；本作品核心正是 WebXR `immersive-ar` 透视下在真实房间前方 2 米的激光墙躲避，含头部位姿与手部球体碰撞、空间音频和完整对局闭环。
- 交叉情况按规则第 36–37 行处理：同一作品按主要技术栈和形态选赛道，技术栈或形态存在交叉时由主办方在正式评审前确认归属。调研文档另引 PICO 官方 Web 文档（2026-12-04 抓取）称 PICO OS 6 的 PICO Browser、Web App Runtime 与 WebView 均支持 WebXR 沉浸会话。
- 判断：赛道方向成立，但必须先拿到主办方对网页/hybrid 形态的明确受理口径（可利用 12-04–06 北京/上海/广州线下真机调试场或 PICO 工单留痕）；若官方不接受，备选是 Kotlin 薄壳加内嵌中继，文档估计 10–16 人日，距 12-19 09:00 截止约 15 天。

**现状（2026-12-04 只读核查）**

- 测试：Node 单测实测 107/107 通过（test/ 下 12 个测试文件）；Go 中继 45 个测试全部 ok；另有公平性矩阵（960 结构加 960 深度可达性等用例）。README 测试小节仍写「99 个测试全部通过」，与当前实测不符，需要更新。
- 检查器：已只读运行 vibelab_check v1.2.0，汇总 PASS 1 · WARN 5 · FAIL 5，exit=1，结论 FAIL；5 个 FAIL 分别是根缺 settings.gradle、缺 Gradle Wrapper 文件、无法识别 AGP 版本、compile/min/target SDK 未识别、vibelab.yaml 清单 Schema 不匹配，全部是 Android 工程化与云打包清单项。
- 真实截图：任务指定的 `store/` 目录不存在，没有 `store/screens/real-*.png` 或 `store/README.md`；`docs/media/` 有 21 张已被 git 跟踪的 PNG，由 README 记载的 QA 自动化钩子驱动真实运行界面生成，属于无头浏览器渲染截图（1440×900 与 390×844），不是 PICO 真机实拍；旧的操作员全图含底部「Invalid Date」瑕疵，当前手机端代码已对非法日期兜底，但旧图需用当前代码重导。
- 隐私：`PRIVACY.md` 不存在；README 第 74–87 行有中英双语「安全说明」可作素材：中继默认只监听本机、`--lan` 显式暴露局域网并有警告、不提供内网穿透、房间令牌仅存 SHA-256 哈希且重连恒定时间校验、WebSocket Origin 校验与 CSP 安全头、多级限流、房间/成员/事件全在内存且进程退出即消失、无持久化、无遥测、不连接外部服务。Vibe Lab 内容准则 §7.4 要求上架/云打包提供可正常打开的隐私政策。
- 权限：仓内没有 AndroidManifest.xml、没有任何 APK/AAB、没有 Gradle 工程，因此没有可核查的 Android 权限声明，自身代码也不声明 INTERNET；仅架构文档记载未来 Kotlin 薄壳路线计划声明 INTERNET 及前台服务相关权限，尚不是现存事实。
- 推送：仓库目前纯本地，`git remote -v` 为空、main 无 upstream；9 个提交全部在本地，HEAD 是 2026-12-04 的规则对照文档提交；GitHub 上 `Boulea7/laser-party-xr` 查询返回 404，即仓库尚未创建。规则第 83–85 行要求所有项目关联 GitHub 仓库并提交参赛版本 Commit ID，私有仓需按官方指引配置只读 Deploy Key。
- 签名：仓内没有 signingConfigs、签名块、*.jks/*.keystore、签名密码或 .github/ CI workflow；.gitignore 明确排除 certs/、*.pem、*.key；不存在 APK/AAB，唯一构建产物是被忽略的本地 Go 中继二进制。
- 真机：没有任何 PICO 真机验收记录。架构文档 §8 列出的 E0–E4 真机实验全部待做，并明确记载调研阶段未运行 adb；README 路线图把真机 PICO Space Pro 上的帧率、透视色彩、手势与手柄实测列为自动化测试与无头验证之外的未决项。
- IP：风险低。任务指定侵权词表对 git 跟踪文件和工作区全部文本检索均为 0 命中（2026-12-04 复跑）；作品名与 16 种激光图案玩法为原创；vendored three.js r174（MIT）、gorilla/websocket v1.5.3（BSD-2）、skip2/go-qrcode（MIT）等第三方资产来源与许可证齐全。

**提交前必须做（按优先级，含责任人）**

1. 【用户】在 12-04–06 线下真机调试场或通过 PICO 工单确认 WebXR 网页形态能否按「沉浸内容创作」受理或走网页表单，并保留书面/截图留痕；这是决定后续路线的前提。
2. 【用户】授权在 GitHub 的 Boulea7 账号下创建仓库（公开，或私有加只读 Deploy Key）；【Claude】获授权后添加 remote、推送 main、取得参赛 Commit ID，并按规则第 83–85 行整理仓库关联与构建说明。
3. 【用户在场授权、Claude 配合记录】在空闲 PICO Space Pro 的 PICO Browser 完成 E0 真机闸门：验证 `navigator.xr` 与 `immersive-ar`/`immersive-vr` 会话真实进入（session.mode 非 none）、双眼立体、头部位姿驱动前方 2 米激光平面、手机扫码全流程；明文 HTTP 非安全上下文时改用自签 HTTPS 或 adb reverse 回环。
4. 【Claude】新建 `store/` 目录，按规则第 98–101 行产出 1024×1024 JPG 图标与方海报（单文件 ≤4MB）、2560×1440 的 16:9 海报和至少 1 张同规格详情图（均 ≤5MB），用当前代码重新导出截图，弃用带 Invalid Date 瑕疵的旧图。
5. 【Claude】基于 README 现有中英安全说明编写可正常打开的简体中文（建议中英双语）`PRIVACY.md`，满足内容准则 §7.4 与准入门槛第 5 条（无明显隐私风险）。
6. 【Claude】把 README 测试小节的「99 个测试」更新为实测 107/107（Go 45 个不变），并核对作品介绍、操作说明与提交版本说明齐备（规则第 89–97 行材料清单）。
7. 【用户决策，Codex 主导、Claude 协助】若主办方不接受网页形态或要求走 Vibe Lab Android 云打包：立即把仓库根改造为 Gradle 工程根（settings.gradle、gradlew 与 wrapper 8.13、AGP 8.13.x、compileSdk/targetSdk=35、minSdk≤32、JDK17、abiFilters arm64-v8a、唯一 com.android.application module、web/phone 预建静态产物入 assets、vibelab.yaml），消除检查器 5 个 FAIL；该路线文档估 10–16 人日，须马上启动才赶得上截止。

**提升获奖概率的改进（3 条）**

1. 借 E0 真机闸门顺带产出 PICO Space Pro 实拍或录屏：MR 透视下红色激光墙叠加真实房间、头显视角与手机扫码操作台同框，用作详情页首图和 12-26 北京路演素材，说服力明显高于现有无头截图。
2. 补一份轻量性能与稳定性记录：60Hz 帧时间、公平性校验最坏约 163ms 同步耗时、30 分钟 soak 的内存与 WebSocket 断连重连数据；同时写明 UGC 治理（昵称/弹幕/表情已有名称清洗、长度校验与限流，见 relay 协议与限流代码），直接支撑功能设计 25 分、完成度 10 分及准入门槛第 3、5 条。
3. 把 docs/media 的 21 张界面截图批量裁切导出为赛规规格并建立 `store/README.md`，逐张标注来源（QA 无头渲染或后续真机），可用 vibelab-starter 的 make_poster.py 一次生成方海报与 16:9 海报，避免临截止前返工。

### GazeDrop XR（`gazedrop-xr`）

**一句话介绍**：GazeDrop XR 是运行在 PICO Space Pro（PICO OS 6）上的 Android Spatial 空间应用，用 PICO Spatial Compose 构建多窗口界面，让头显与 Mac 网页伴侣或另一台头显在受信局域网/调试隧道中经四符号配对码核对后互传照片、文档与 4KiB 上下文摘录，接收方逐项决定保存或拒绝，并可校验 SHA-256。

**总体判断**：工程底座扎实（测试、CI、推送、真实素材都在），作品类型与赛道匹配；但当前 HEAD 仍带第三方 IP 品牌词且清理未执行，撞上准入门槛第 5 条，加上隐私政策缺失、检查器 FAIL、debug 签名和最新代码缺真机回归，属于「有未解决阻断、需数人日收尾」，按计划修复后可在 12 月 19 日截止前提交。

**类型与赛道判断**：应报「Spatial 空间应用创作」赛道，即规则文件 `/tmp/claude-takeover/rulespdf/rules.txt` 第 27 行定义的「Android 空间应用：使用了 Android Spatial SDK 开发的 PICO 空间应用」。判定证据：`android/vibelab.yaml` 第 30 行 `tech_stack: android_spatial`、第 50 行 `sdk: com.pico.spatial:bom:6.3.4`；客户端为 Kotlin + PICO Spatial Compose，含 GazeDropRadarDeck、GazeDropCapsuleWindow 两个 Planar 窗口，核心的选设备、配对、传输、收件流程都在 Shared Space 多窗口中完成，符合第 56-58 行赛道要求。交叉情况写明：仓内有一个 Mixed Form Stage 容器 `GazeDropSophonStage`（Full Space MR 舞台）并启用眼动/手部/MR 特性，但按第 36-37 行「按主要技术栈和应用形态选择一条赛道」、第 42-43 行「不能仅凭作品是否包含 3D 内容，或是否可以进入 Full Space 判断」，主形态是 Shared Space 工具类空间应用，不归 Unity/Unreal XR 全沉浸赛道；若主办方认定交叉，按第 37 行由主办方在正式评审前确认归属。

**现状（证据基准 2026-12-04，均来自只读核查）**：
- 测试：Android debug/release 两个变体各 51 个单测、0 失败（17 个测试类，覆盖品牌图标、空间瞄准、X25519 四符号、传输协议、配对码、收件暂存、摘录草稿）；Go 侧 22 个测试文件、77 个 Test 函数带 `-race`；Web 有 2 个 vitest 套件；当前 HEAD 2693df6 的 PR #1 CI 四个作业全绿（含 lint、assembleDebug、zipalign 与 16KB/ABI 校验）。
- 检查器：`vibelab_check.py` v1.2.0 汇总 PASS 2 · WARN 4 · FAIL 5，结论 FAIL；FAIL 包括仓库结构（检查口径的根缺 `settings.gradle`，实际 Gradle 根在 `android/`，wrapper 也在 `android/`）、Wrapper 版本文件、AGP 版本识别、compile/min/target 契约项；另 `android/vibelab.yaml` 的 tags 用了两个键且预设键名错误，文件也缺 landscape/detail_images 字段。
- 真实截图：`docs/media/` 有经逐张目视确认的真实 App 界面素材——头显发送/配对面板（2480x1520）、字节进度图（1280x780，显示 34%/7.4MB/21.3MB，来自隔离本地伴侣传输公开照片）、Mac 网页伴侣（2464x1054）、选图预览裁剪（1233x521），以及 PICO 头显实拍 MR 舞台海报；任务假设的 `store/` 目录不存在，没有规范的 `store/screens/real-*.png` 与 `store/README.md`。
- 隐私：全仓没有 PRIVACY.md 或任何隐私政策文件（`git ls-files` 无 privacy/隐私条目）；只有分散设计说明——文件仅经局域网/调试隧道 P2P 直传、X25519 临时配对、SHA-256 校验、接收文件存头显 Downloads/GazeDrop 与 Mac `~/.gazedrop/inbox`（保留 24 小时）、不上云不收集、摘录预览遮盖疑似密钥。
- 权限：对已有 release APK（package `dev.gazedrop.xr`，versionName 0.1.0，targetSdk 35）用 aapt2 实测，含 INTERNET、ACCESS_NETWORK_STATE、CHANGE_WIFI_MULTICAST_STATE、`com.picovr.permission.SPATIAL_DATA`、`com.picovr.permission.EYE_TRACKING` 等；权限用途需在隐私政策中逐条说明。
- 推送：remote 为公开 GitHub 仓 `gazedrop-xr`；分支 `ux/consent-first-sharing` 本地 HEAD 2693df6 与上游及 `ls-remote` 返回 SHA 完全一致，工作树干净，consent-first/recovery/excerpt 等最新改动均已推送。
- 签名：仓库无正式 keystore；`android/app/build.gradle.kts` 第 37 行 release 块无条件 `signingConfig = signingConfigs.getByName("debug")`，即 release 包复用 debug 签名；CI 只构建 assembleDebug，且有作业拦截提交 .jks/.keystore/.pem/.key 等密钥文件。
- 真机：有 12 月 3 日真实头显截图、实拍媒体和 7.6 秒实录视频（14.9MB 文件送达保存且落盘 SHA-256 一致），但最新 HEAD 的 10 个未合并提交晚于 outputs 中已验证哈希 APK（12-04 01:38/03:08 产物不含 2693df6），仓内也没有正式验收报告。
- 材料规格：规则第 98-101 行要求图标 1024x1024 JPG（≤4MB）、2560x1440 宽海报与 1024x1024 方图（JPG ≤5MB）、至少 1 张 2560x1440 详情图；现有素材散在 docs/media 且部分旧横幅像素含 IP 文字，尚未按规范成组。

**提交前必须做（按优先级，含责任人）**：
1. 【用户拍板命名与授权；Codex 执行】IP 去品牌化是第一阻塞，直接对应准入门槛第 5 条「无侵权内容」（规则第 111 行）：按 `pico-space-pro-kit-claude/docs/handoff/IP_NAMING_RISK.md` 与 `IP_RENAME_MAP.md` 的映射，清理 HEAD 上 217 个命中行、29 个跟踪文件中的 KIROSHI/歧路司/智子快传/SOPHON LINK/面壁者·三体人等词（仅 `GazeDropStrings.kt` 就有 47 行），同步改 stage id、代码标识符、中英 i18n、CLI/MCP 文案与文档操作名；重出 5 张像素含 IP 文字的横幅/海报/预览图并目视或 OCR 复核；处理公开 Release v0.1.0 的标题正文与仓库描述。改名候选与归档方案已在映射文档中，用户需先确认新品牌名并授权 GitHub 写操作（交接文档建议 12-12 前决策，给 Codex 留约一周）。
2. 【Codex】修正 `android/vibelab.yaml` 使 vibelab_check 契约通过：tags 改为恰好 1 个合法预设键 `vibelab_server_vibe_app_tag_utility`（当前 `..._utilities` 为错键，且 productivity+utilities 两个键违反 CLI 0.1.16 恰好 1 个的要求）；补 `app.landscape`（2560x1440 宽海报）与 `app.detail_images`（1-7 张）；对齐 Gradle 根/working_dir 口径后重跑检查器至 FAIL 清零。
3. 【Codex 起草；用户确认】新增中英双语 PRIVACY.md：写明传输仅经局域网/调试隧道 P2P、X25519 配对与 SHA-256 校验、文件落盘位置与 24h 清理、不上云不收集，以及 EYE_TRACKING/SPATIAL_DATA 仅在用户主动眼动选择设备时使用；随后在 Vibe Lab 表单填写隐私政策链接。
4. 【Codex 改构建；用户授权签名路线】按 Vibe Lab 云签名契约处理签名并重建参赛包：把 `build.gradle.kts` 第 37 行的无条件 debug 签名改为 `-Pvibelab.localDebugSigning` 条件开关，默认产出 app-release-unsigned.apk 交云端统一签名；或由用户确认赛事接受 debug 签名包并配置正式签名。IP 清理与任何改动后必须重新执行 assembleRelease 并跑全部测试，产出与最终 Commit ID 对应的 APK。
5. 【用户提供 PICO Space Pro 与配合；Codex 执行并留记录】对最终参赛 commit 补一次真机全流程回归并形成验收记录：选设备→四符号配对→照片/文档/4KiB 摘录发送→接收保存/拒绝→重启恢复→SHA-256 一致，并覆盖规则第 109 行要求的连续 30 分钟稳定（或重复完整体验）。
6. 【用户】在 PICO Space Program 官方网站完成报名与提交（截止 2026-12-19 09:00 北京时间，规则第 10、14 行），按第 83-94 行填写仓库地址、最终 Commit ID、版本说明、一句话简介、标签与素材；Claude 可做只读核对与文案清单，不修改仓库、不构建、不运行 adb。

**提升获奖概率的改进（最多 3 条）**：
1. 用 12-04 已换原创「收件槽」品牌的干净真实截图（paired-file-headset.png、transfer-progress.png、paired-file-companion.png、file-preview-headset.png）制作 1-7 张 2560x1440 JPG 详情图，建立 `store/screens/real-*.png` 与 `store/README.md`，逐张标注「真实界面截图/拍摄环境与数据来源」，替换含 IP 像素的旧横幅，直接提升素材规范与真实性评分。
2. 按 `docs/CONTEST_SUBMISSION_KIT.md` 已写好的 2 分 45 秒脚本，重拍一条与当前 consent-first 版本一致的真机演示视频，突出四符号配对、字节进度、4KiB 摘录预览与疑似密钥遮盖、保存/拒绝回执、重启恢复、SHA-256 校验，作为 Vibe Lab 选填详情视频与 12-26 路演素材。
3. 在 README 补测试与 CI 数字徽章（Android 51 单测双变体全过、Go 22 文件 77 个 Test 函数 -race、Web 2 个 vitest 套件、PR #1 四作业全绿），补 web 配对/同意流程测试与 PICO CLI 使用记录，并在创作过程中如实填写 AI IDE/模型说明，强化规则第 57-58 行「清晰、稳定的使用流程」与第 95-96 行创作过程项。

> 本小节为 Claude 只读核查建议；仓库修改、构建、adb/真机操作与 GitHub 写操作由维护方 Codex 和用户按授权执行。

### NetSight MR（`netsight-mr`）

NetSight MR 是运行在 PICO Space Pro（PICO OS 6）上的 Kotlin + Jetpack Compose 原生空间应用：在共享空间悬浮窗中显示已配对电脑的 CPU/内存/GPU 实时读数，配套 Go 桥实现真实局域网设备扫描与 MJPEG 视频、AGSL 赛博光学 HUD 和 Media3 硬件解码悬浮窗；v0.2.0 对外叙事曾主打 Kiroshi/ctOS 风格的混合现实雷达工作台。

**作品类型与赛道**：属于官方四种作品类型中的「Android 空间应用」（rules.txt 第 27 行：使用 Android Spatial SDK 开发的 PICO 空间应用），对应「Spatial 空间应用创作」赛道（rules.txt 第 56-60 行；第 59-60 行列明空间锚点、平面检测、手部/视线交互、空间音频、高级材质、SpatialML 等能力，并明确评分关注这些能力是否改善体验）。交叉情况要写明：仓库里的 Go 电脑伴侣桥和 Web 客户端只是配套件，主技术栈是 Android Spatial；仓库无 Unity/Unreal 工程，不涉及另外三类。`android/vibelab.yaml` 的 `tech_stack: android_spatial`、依赖 `com.pico.spatial:bom:6.3.4` 与 Manifest 的 spatial windowcontainer 元数据互相印证。

**现状（基于只读核查，HEAD c0b3339，工作树干净，分支与远端同步 0/0）**：

- 测试：留存 Android 单元测试 25 个、0 失败（6 个 TEST-*.xml，时间戳 2026-12-03），覆盖凝视状态机、长按突破、RAM 预算、主机监控、采样与协议/MJPEG。
- 检查器：vibelab_check v1.2.0 按仓库根路径运行，汇总 PASS 2 / WARN 4 / FAIL 5，结论 FAIL；五项为根缺 Gradle 结构与 wrapper、AGP/SDK 版本未识别、根目录未找到 vibelab.yaml。检查器自身说明要求传入含 settings.gradle.kts 的 Gradle 工程根，本仓正确路径应是 `android/`（清单也在该目录），即四项结构类 FAIL 很可能是路径传错，但清单内容契约问题真实存在。
- 真实截图：规范的 `store/` 目录与 `store/screens/real-*.png` 不存在；商店图是 `android/assets/` 两张 PNG 横幅（2560×1440、1024×1024），目视确认是「真机截图嵌入设计框」的合成横幅，像素内烤入了第三方 IP 文字；`docs/media/` 另有 optics-hud、onboarding-stage0、preview.webp 等素材。
- 隐私：仓库跟踪文件中没有 PRIVACY.md 或任何隐私/隐私命名文档，README 也无隐私章节；只有 `.github/scripts/zero_leak_audit.py` 审计脚本和 KIT 中「zero-leak 审计通过、截图已打码」的声明。
- 权限：`AndroidManifest.xml` 仅声明 `android.permission.INTERNET` 一条 uses-permission，另有 `android.hardware.vr.headtracking` 且 required=false，权限面很小。
- 推送：代码已推送到公开 GitHub 仓库，当前分支 `feat/paired-computer-panel` 与 origin 无 ahead/behind，`git status --porcelain` 为空。
- 签名：`android/app/build.gradle.kts` 第 38 行 release 块无条件使用 `signingConfigs.getByName("debug")`，全脚本无正式 signingConfigs、无 keystore 配置；现有 app-release.apk 时间早于 HEAD，且是 debug 签名包，不能当正式包提交。
- 真机：有 PICO Space Pro 零售机实拍证据（README 声明媒体为 live on-headset capture；KIT 勾选 `spacepro system preflight` 5/5、`spatial-lint --strict` 33 files 0/0、隐私审计通过），但没有独立的真机验收报告，也没有完整演示视频。
- 知识产权风险（P0 硬阻塞）：指定词表实测 29 个文件、142 命中行（kiroshi 107、ctOS 44、watch dogs 3、cyberpunk 2077 1、三体 1），与交接文档盘点一致；IP 清理在受检 HEAD 上尚未执行。

**提交前必须做（按优先级，括号内为责任方）**：

1. 【Codex 执行，用户拍板，Claude 只读复核】按 `IP_NAMING_RISK.md` 第 4 节映射全量改名：Kiroshi/歧路司/岐路司统一为「赛博光学/Cyber Optics」，ctOS/Watch Dogs/看门狗统一为「都市霜白/Metro Frost」，删除 `NetSightModels.kt:80` 的「三体投送节点」；同步 Kotlin 标识符、中英 strings.xml、README、Release 标题与文档。用户需先决定参赛主线是「配对电脑系统监控」中性定位还是「原创赛博光学」风格，两条线只能选一条并改齐。
2. 【Codex 出图替换，用户配合真机，Claude 可做 OCR/目视复核】重做 4 张烤入 IP 像素的素材（两张 banner、`docs/media/optics-hud.png`、`onboarding-stage0.png`），重新截图或出图后逐张目视加 OCR 核对无残留词；按 rules.txt 第 98-101 行导出 JPG、单图不超过 5MB，并在 `android/vibelab.yaml` 补齐宽海报路径。
3. 【Codex 修改并重跑，Claude 复核】修 `android/vibelab.yaml` 契约：tags 只保留恰好 1 个合法官方预设键（当前复数 `vibelab_server_vibe_app_tag_utilities` 是非法键，改为单数 utility 或只留 productivity）；description 首行加【PICO Space Program 参赛作品】前缀；`ai_tool: Antigravity` 为 11 字符，走网页表单需缩到 ≤10 字符。随后对 `android/` 工程根重跑 vibelab_check，按结果把 FAIL 清零。
4. 【Codex 起草并提交，用户确认内容并填写表单】新增中英双语 PRIVACY.md，写明仅经局域网/USB 通道与用户自有电脑的 NetSight 伴侣通信、不收集个人数据、截图中的设备名已打码；提交表单的隐私政策 URL 为必填项，需随文件推送后由用户填入。
5. 【Codex 构建，用户确认版本】统一 README 顶部、vibelab.yaml、最新截图与 v0.2.0 Release 标题/附件的主线叙事；IP 清理后在 `android/` 执行 `./gradlew assembleRelease` 重建 APK（现有包早于 HEAD），重跑单元测试与检查器；按 rules.txt 第 102-104 行「正式评分以该安装包与对应 Commit ID 为依据」，锁定最终提交 Commit。
6. 【Codex 改签名开关，用户在 Vibe Lab 操作】把 release 块无条件 debug 签名改为 `-Pvibelab.localDebugSigning` 开关条件启用，使默认 assembleRelease 产出 unsigned 包；正式签名交 Vibe Lab 云签名或官方渠道，不得把 debug 签名的 app-release.apk 当正式包提交。

**提升获奖概率的改进（最多 3 条）**：

- 补 `docs/DEVICE_ACCEPTANCE.md` 真机验收记录：留存 preflight 5/5 与 spatial-lint 输出原文、脱敏的型号/系统版本/日期，按 KIT 第 3 节 shotlist 补拍 3 分钟以内真机演示视频，挂到 Release 与提交表单。
- 增加一页「能力→体验收益」对照（空间锚点、VST 透视/平面、眼动凝视加手势加 6DoF、HyperSense 触觉、空间音频、AGSL/SpatialML，对应 rules.txt 第 59-60 行），并附头显实测帧率、内存、冷启动数据，把功能罗列变成评分维度证据。
- 建立规范 `store/` 目录：`store/screens/real-01..05.png`（2560×1440 真机详情图）加 `store/README.md` 逐张标注「真机截图/合成示意图/隐私打码」及来源 commit，统一 JPG、单图 ≤5MB，避免合成图被误认为纯真实界面。

**结论**：作品类型与赛道匹配，技术栈、25 个单元测试、推送同步和真机证据基础都在；但第三方 IP 清理与素材重做、检查器 FAIL 清零、隐私政策缺口、签名契约与重建锁 Commit 均未完成，且含需要用户决策和平台操作的环节，当前不具备提交条件，判定为「差较多」。本小节由 Claude 依据只读核查事实撰写，未修改仓库、未构建、未连接设备执行调试命令。

### HoloVoice XR（`holovoice-xr`）

一句话介绍：面向 PICO Space Pro（PICO OS 6）的 100% 端侧离线、按说话人空间锚定的实时双语字幕与翻译空间应用；原生 Kotlin + PICO Spatial Compose 6.3.4 APK，配套 Go/Python/Web 四级算力路由。
提交材料中的中文表述为「HoloVoice XR — 100% 端侧离线空间分人实时字幕与双语翻译」（`docs/CONTEST_SUBMISSION_KIT.md:4`），事实包未给其他官方中文名，不另造。

**作品类型与赛道判断**

- 类型：规则四种作品类型的第 1 类「Android 空间应用：使用 Android Spatial SDK 开发的 PICO 空间应用（Kotlin Compose）」（`vibelab-starter/docs/VIBELAB_RULES.md` 第 472、474 行）。
- 赛道：三条赛道中的「Spatial 空间应用创作」（同文件第 470 行）；按主要技术栈和应用形态单选一条。
- 证据：`android/` 模块依赖 PICO Spatial Compose BOM 6.3.4 及 spatial.core/foundation/ui.platform/ui.tracking 等；Manifest 含 `pico.spatial.windowcontainer` 元数据，主窗口为 Planar 1240×760dp 可调大小，另有可分离纪要窗与 Full Space MR 字幕舞台；`android/vibelab.yaml` 自报 `tech_stack: android_spatial`。
- 交叉情况：monorepo 内 `engine/`（Go daemon）、`engine/local_asr`（Python sherpa-onnx/CAM++）和手机伴侣网页只是算力路由与辅助麦克风，不是独立参赛形态；无 Unity/Unreal/纯 WebXR 形态，不存在跨赛道交叉，按第 470 行无需主办方另行确认归属。
- 注意：检查器在仓库根运行时报的「缺 settings.gradle、Gradle Wrapper、AGP/SDK 未识别、根未找到 vibelab.yaml」是工程根在 `android/` 子目录所致，属调用路径问题，不是作品类型或工程缺陷。

**现状（只读核查事实，2026-12-04）**

- 测试：Android 单元测试 44 项全部通过（`android/app/build/test-results/testDebugUnitTest/` 8 份 XML，0 failures/errors/skipped），各类 @Test 数与 HEAD `4b3400c` 源码完全对应。
- 检查器：`vibelab_check.py` v1.2.0 只读运行汇总 PASS 2 · WARN 4 · FAIL 5，结论 FAIL；对 `android/` 重跑有 6 项清单 FAIL，集中在 `android/vibelab.yaml`：slogan 102 字符（要求 ≤80）、description 1424 字符（要求 ≤1000）、tags 含两个键且 `..._tag_accessibility` 为非官方预设键（官方预设键须恰好 1 个）。
- 真实截图：有真机证据——`docs/media/caption-controls-headset.png`（2480×1520，可见 PICO OS 6 系统胶囊、空间窗口透视与 passthrough）、`holovoice-xr-qr-poster.png`（1920×1080，QR/地址/码已模糊）、`phone-companion-pairing.png`（390×844 真实手机页）；但无 `store/` 目录、无 `store/screens/real-*.png`、无 `store/README.md`；仅 `android/assets/banner-wide-2560x1440.png` 像素合规却属带营销文案横幅，不满足详情图口径（规则第 200、485 行：1–7 张精确 2560×1440、≤5MB）。
- 隐私：仓库本地与 GitHub 根目录均无 `PRIVACY.md` 或任何隐私政策文本（find/grep/gh api 三重确认）；应用申请 RECORD_AUDIO、CAMERA 及 PICO `SPATIAL_DATA`/`HAND_TRACKING`/`EYE_TRACKING` 权限，音频可发往局域网 daemon 或 OpenAI/豆包/Deepgram 等云端；隐私实践散见 README/docs（AudioRecord 采集、声纹存私有目录、密钥不硬编码、素材模糊、allowBackup=false、默认禁明文），但缺规则第 449 行要求的可正常打开的简体中文隐私政策，正对准入门槛第 5 条「无明显隐私风险」（第 491 行）。
- 推送：GitHub 公开仓已推送，当前分支 `feat/headset-caption-controls` 与 origin 完全同步（left-right 0/0）、工作区干净；但比 v0.2.0 tag（`d0f5fec`）多 8 个字幕修复提交的 HEAD `4b3400c` 只在特性分支，OPEN 的 PR #1（CI 全绿）尚未合并到默认分支 main。
- 签名与版本：`android/app/build.gradle.kts` 无 signingConfigs、release 未指定 signingConfig，CI 无 keystore/secrets 步骤；CI 与 GitHub Release v0.2.0 均只提供 `app-release-unsigned.apk`（debug 用默认 keystore），密钥扫描 PASS；gradle 仍为 versionName 0.1.0/versionCode 1（现有 APK badging 同为 0.1.0），yaml 却写 V0.2.0，本地 APK 时间早于 HEAD 提交，触发检查器 APK 时效 WARN。
- 真机与模型：`docs/OFFLINE_MODELS_AND_LATENCY.md:5` 记录零售 PICO Space Pro（PICO OS 6、中国零售 GMS-free）实机验证基线与模型字节数、RAM/热预算、延迟表；但 release APK 内 0 个 `.onnx`，约 315MB 的 VAD/X-ASR/SenseVoice/CAM++ 模型需经 `scripts/push-offline-models.sh` 单独推送到头显，全新安装的 APK 离线字幕不能直接运行；现有 showcase MP4 与素材对应 v0.2.0，早于 HEAD 的 8 个修复，且无 HEAD 版本连续 30 分钟运行验收记录（准入门槛第 3 条，第 489 行；核心流程可达性见第 488 行）。
- IP 风险：低。指定敏感词扫描在跟踪文件上仅 `README.md:269` 一行命中，内容是介绍他人仓库 `netsight-mr` 的生态链接描述（含 Kiroshi/ctOS 等词），本仓自身无 IP 品牌内容；提交前删掉该行友仓链接可进一步降低观感风险。

**提交前必须做（按优先级，括号为责任方）**

1. （Codex）修 `android/vibelab.yaml`：slogan 精简到 ≤80 字符、description 到 ≤1000、tags 只留 `vibelab_server_vibe_app_tag_productivity` 一个官方预设键，accessibility 改成 ≤10 字自定义标签；以 `android/` 为工程根重跑 vibelab_check，直到 FAIL 清零并留存输出。
2. （Codex 起草、用户确认）新增中英双语 `PRIVACY.md`：写明麦克风/相机/空间与手部眼动权限用途、音频三条去向（端侧/局域网/云端）、声纹与纪要存储、第三方服务、查询更正删除与投诉渠道；联系信息由用户提供；在应用内或商店材料给出入口。
3. （用户决策、Codex 执行）明确签名路径：参赛走 VibeLab 云端拉码打包（规则第 84、415 行）则在提交说明写明；若自行签名，由用户生成并保管正式 keystore、授权配置 CI secrets，Codex 改签名配置，keystore 与密码不得入库。
4. （Codex 执行、用户授权外部写）统一版本号（gradle/yaml/tag 一致，建议打 `v0.3.0-spaceprogram` 类参赛 tag），基于 HEAD 重新构建 release APK 并核对 badging 版本与时间戳；合并 PR #1 到 main，在 Release 附与 Commit ID 对应的 APK 及 SHA256SUMS，使填报 Commit 落在默认分支。
5. （Codex 制作、用户配合补拍）建 `store/` 与 `store/README.md`，产出 1–7 张 2560×1440、≤5MB 真实界面详情图（主 HUD、字幕控制、可分离纪要窗导出、说话人锚定、手机伴侣 QR 麦）并填入 yaml；现有真机图尺寸不符，需裁切重排或在头显按 HEAD 重拍。
6. （用户 + Codex）把约 315MB 模型推到演示头显，按第 489 行做连续 30 分钟运行与多人说话人锚定实测，留存截图/日志/温度电量；基于 `4b3400c` 重拍 <3 分钟演示视频；在提交材料写明模型依赖、测试条件与操作说明（第 484、492 行），避免预审按第 2 条判定核心流程不可用。
7. （用户）完成 PICO/VibeLab 账号与实名，在截止 2026-12-19 09:00（第 464 行）前用 main 上的参赛 Commit ID 提交表单；Codex 准备填报草稿，Claude 仅在修复后只读复核检查器结果与材料一致性，不改仓库、不构建、不跑 adb。

**提升获奖概率的改进（≤3 条）**

1. 按评分维度组织素材与填报：创新 25、功能设计 25、交互体验 15，且「多窗口是基本要求」（第 500–503 行）；用一组 2560×1440 详情图加短视频串起主 HUD、可分离纪要窗（SRT/WebVTT/Markdown 导出）、Full Space 说话人锚定、手机伴侣 QR 麦，并逐项映射空间锚点、人脸/唇动追踪、手部/眼动权限、空间音频、多窗口。
2. 把 HEAD 新字幕流程的 30 分钟稳定性与多人锚定精度做成带数据的验收记录（崩溃/ANR/卡死/温度/电量/延迟），并替换对应旧版本的演示视频，让评审直接看到核心流程在当前 Commit 上真实可用。
3. 补开源二次开发说明与 AI 创作过程记录（monorepo 四级路由、Go daemon、Python ASR、模型推送脚本；yaml 已记 AI 工具与模型），对应第 484 行材料类别，争取完成度与创新加分；顺手移除 README 第 269 行含 IP 词的友仓链接。

**结论**：作品类型与赛道完全对口、技术完成度和真机底子在本批中靠前、推送与测试证据扎实；但隐私政策缺失、合规详情图缺失、检查器 FAIL、签名与版本未统一、离线模型评测可达性和 HEAD 真机验收未闭环，属有明确未解决阻断、约 1–3 人日收尾的状态，当前判「差较多」；上述 1–6 项由 Codex 与用户并行推进后，可在 12 月 19 日截止前达到可提交。

### Persona — PICO Space Pro 空间客户端（`persona-spacepro-integration`）

Persona 是把自托管个人 SuperAgent 与多台电脑上的 Claude Code/Codex 等 Agent 会话搬进 PICO OS 6 共享空间的生产力空间应用：原生 Kotlin PICO Spatial Compose 多窗口座舱内嵌打包 React/WebSpatial 工作区，提供 Agent 终端子窗口、Needs You 审批胶囊、相机 QR 配对、浮动远程屏幕和零配置离线 Demo；Vibe Lab 清单 `app.name` 为 Persona，参赛提交模块为 `android/spacepro`。

**作品类型与赛道判断**：属于规则第 27 行定义的「Android 空间应用」（使用 Android Spatial SDK 开发的 PICO 空间应用），对应「Spatial 空间应用创作」赛道（规则第 56-60 行：须用 PICO Spatial SDK 完成空间界面/内容呈现并支持核心操作；第 127-129 行评分明确「多窗口是基本要求」）。证据：`android/spacepro/build.gradle.kts` 依赖 `com.pico.spatial:bom:6.3.4` 与 Spatial Compose，Manifest 声明 `pico.spatial.windowcontainer.*` 与 PXRC-Package-R1001 图标，主形态是 Shared Space 多窗口（主窗口 Planar、右侧 Subwindow、浮动 Toolbar、独立 WindowContainer）。交叉情况：APK 内嵌 React + @webspatial/react-sdk 的 Web 工作区，但它是界面载体而非另一引擎形态；清单 features 声明 hand_tracking/eye_tracking/mixed_reality/controller_support，而核查事实记载 spatial sense/tracking 依赖已移除、当前交互主要是 gaze+pinch 的 Compose 目标。按规则第 36 行「按主要技术栈和应用形态选择一条赛道」、第 42 行「结合开发模式、主要应用形态和核心体验判断」，应报 Spatial 赛道，不涉 Unity/Unreal 类型，也不存在同内容跨赛道重复申领；若主办方认定交叉，按第 36 行由主办方在评审前确认归属。

**现状（基于只读核查事实，证据基准 2026-12-04；Claude 另只读复跑 checker 与 IP 词表核对，未改仓库）**：

- 测试：最近一次 `:spacepro` 单元测试 168 个、0 失败、0 错误、1 跳过（结果时间 2026-12-03，含 SpaceProPhase2Test 56、SpaceProPhase1Test 39 等）；汇总 `android/` 下全部测试结果为 180 个、0 失败、0 错误、1 跳过。
- 检查器：vibelab_check v1.2.0 对仓库根运行汇总 PASS 0 / WARN 5 / FAIL 7，结论 FAIL；对真实 Gradle 根 `android/` 复跑为 PASS 1 / WARN 5 / FAIL 5，结论仍 FAIL。根路径的结构类 FAIL 主要是口径问题（仓库根无 settings，Gradle 根在 `android/`，清单实际在 `android/spacepro/vibelab.yaml`）；`android/` 口径的真实硬伤是 Gradle 9.8.2 / AGP 9.5.0 超出云基线 Gradle 8.13 / AGP 8.13.x 允许范围、`spacepro/build.gradle.kts:25` 在 Gradle 内调用 Node/npm、SDK 配置 checker 未识别、清单不在 checker 期望的 Gradle 根；根路径运行还报 `deploy/docker/.env.example` 被判定为 .env 密钥文件。
- 真实截图：目标仓无 `store/` 目录，不存在 `store/screens/real-*.png` 或商店图说明；`android/spacepro/assets/` 整体不存在（该目录在 `.gitignore` 中被忽略），vibelab.yaml 引用的 icon-1024.jpg、landscape-2560x1440.png、detail-1~4 全部缺失，checker 亦未发现 1024×1024 方海报（素材规格见规则第 98-100 行）。可复用的真实界面图只有 PR #21938 资产中的 8 张 1280×800 截图（已在 HEAD 删除，仅存于旧提交与 PR）和 PR #21972 所附 1 张早期真机截图（2560×1560，画面为近空白加载态的原生空间窗口）。
- 隐私：仓库根及 `android/spacepro` 下均无 PRIVACY.md；`site/public/privacy/index.html`（zh-CN）与 `site/public/en/privacy/index.html`（en）是通用 Persona 隐私页，未提及 PICO 应用及 CAMERA/RECORD_AUDIO，不覆盖规则第 111 行准入第 5 条的隐私风险口径，商店隐私 listing 也无 PICO 专项内容。
- 权限：对已有 debug APK 用 aapt2 实证 uses-permission 仅 INTERNET、CAMERA、RECORD_AUDIO，外加 AGP 自动生成的 `com.example.persona.spacepro.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`，与 Manifest 一致；相机用于 QR 配对与拍照附件、麦克风用于语音，均为可选能力。
- 推送：origin 为公开仓 `https://github.com/nwverse/persona.git`；当前分支 `feat/21938-pico-web-workspace` HEAD=e8c195298173a4c554bb263cfd83fa7448f3bdfe，`git ls-remote` 显示远端同名分支为同一 SHA，即候选提交已推送且与远端完全同步；本地未配置 upstream；PR #21972 的 CI 检查回传为空。
- 签名：`:spacepro` 的 release 块只有混淆与压缩配置、无 signingConfig，`android/build-logic` convention 插件中也 grep 不到任何签名配置；`spacepro-release-unsigned.apk` 经 apksigner 验证无签名者，现有 `spacepro-debug.apk` 仅由 Android Debug 证书签名，不能作为正式参赛包。
- 真机：有早期物理 PICO Space Pro 安装记录（旧 APK fe221a8a 已装机、on-device hash 匹配），但候选提交 e8c195298（PR #21972 head）的最新 APK 仅完成主机构建验证；PR 正文与 `docs/android/pico-space-pro.md` 均明确前台启动、文件选择器、对话及 Phase 2 能力未在设备或模拟器验收，规则第 107-109 行要求的核心流程可用与连续 30 分钟稳定运行尚无证据。
- 知识产权：按赛事指定词表对 HEAD 跟踪文件扫描为 47 个文件、95 个匹配行；核查事实分项中「奶蛙」62 行是本仓自有原创内置形象（persona id=nwverse，英文名 Milk Frog），「watch ?dogs」20 行全部是 Watchdog/watchdog 组件名；Claude 复核其余命中为 `XCTOSSignpostMetric` 等含 ctOS 子串的测试符号误报和歌曲示例「Midnight City」，未发现 kiroshi、Cyberpunk 2077、Arasaka、三体/智子等真实侵权指向，IP 不构成资格硬伤。

**提交前必须做（按优先级，括号内为责任方）**：

1. 【用户安排设备与授权，Codex 执行验收，Claude 可协助清单与报告】在 2026-12-19 09:00 截止（规则第 10 行）前，对最终候选 APK 完成物理 PICO Space Pro 验收：安装、启动、退出与恢复，QR 配对、零配置离线 Demo、对话、Needs You 审批、浮动远程屏、文件选择器等核心流程，并连续运行 30 分钟无崩溃/卡死/数据丢失；留存脱敏截图、录屏和验收报告（设备型号、PICO OS 版本、SDK 版本、日期），对应准入第 1-3 条（规则第 107-109 行）。
2. 【Codex 修改配置并重跑 checker，Claude 只读复核】消除云构建契约冲突：Gradle wrapper 对齐 8.13、AGP 对齐 8.13.2（或确认改走 vibelab.yaml 头注的 `@picoxr/pico-release-cli` 本地发布路线）；web 产物在本地预构建，Gradle 只打包已有 `web/dist`，移除 `build.gradle.kts:25` 的 Gradle 内 npm 调用；处理 `deploy/docker/.env.example` 被扫描判为密钥文件的问题；按选定发布入口把 vibelab.yaml 放到 checker 期望的 Gradle 根，或明确以 `android/spacepro` 为发布 CLI 工作目录，重跑 checker 使汇总转 PASS。
3. 【Codex 改包名，用户定签名路线并保管凭据】把 aapt2 实证的占位 applicationId `com.example.persona.spacepro` 改为唯一正式 applicationId；确定正式 keystore 本地签名或 Vibe Lab 云端统一签名（checker 修复建议为 release 不挂 keystore、签名由云端统一完成）；keystore、密码、Token 一律不得入库或写入提交材料。
4. 【Codex 回填元数据，用户确认】用发布客户端回填 `app.id`；如实核对 vibelab.yaml 的 `ai_tool/ai_model`（现填 Antigravity/gemini-pro，而分支提交与验证主要由 Claude Code/Codex 完成），按规则「创作过程」材料要求填写真实 AI IDE、主要模型与 PICO CLI 使用记录；推动 PR #21972 的 CI 检查回传，或直接锁定已推送的 e8c195298 作为参赛 Commit ID（规则第 83 行要求关联 GitHub 仓库并提交对应 Commit ID；仓库公开可读，访问条件已满足）。
5. 【Claude 可起草，Codex 落盘，用户确认并填写商店表单】新增 PICO 专项中英双语隐私政策：写明 CAMERA 用于 QR 配对与拍照附件、RECORD_AUDIO 用于语音，二者均可选；说明自托管网关与数据去向；放入仓库（如 PRIVACY.md）并推送，再由用户把隐私政策 URL/内容填入 Vibe Lab 与商店 listing，满足准入第 5 条（规则第 111 行）。
6. 【Codex 制作素材，用户配合真机拍摄并完成报名提交】按规则第 98-100 行规格制作 icon-1024.jpg（1024×1024 JPG≤4MB）、2560×1440 宽幅海报与 1024×1024 方形海报（JPG≤5MB）、detail-1~4（2560×1440 JPG/PNG≤5MB），必须使用真实界面/真机截图而非占位图，放入 `android/spacepro/assets/`（该目录不入库，需确保发布流程能从本地读取）；最后由用户在 PICO Space Program 官网报名、选择 Spatial 赛道、填写团队联系人并上传安装包与全部材料。

**提升获奖概率的改进（最多 3 条）**：

- 把清单已声明的 hand_tracking/eye_tracking/mixed_reality 标签做成可演示证据：截止前补一个手部/眼动交互或空间锚点/平面检测的真实 Demo 与截图/录屏（规则第 59-60 行鼓励的能力，直接对应交互体验 15 分、第 127-130 行）；若短期做不出，应如实下调 features 标签，避免材料声明与实现不符。
- 产出规范真机素材包与验收报告：2560×1440 明暗及 passthrough 透视的多窗口截图（座舱、Agent 子窗口、Needs You 胶囊、远程屏）加一段选填详情视频（vibelab.yaml 的 videos 当前为空，规则第 101 行视频选填），并在 `docs/android/pico-space-pro.md` 补带设备型号、系统/SDK 版本与 30 分钟稳定性记录的验收报告，同时拉升界面视觉 15 分与完成度 10 分。
- 放大「AI Agent 会话进入 Shared Space」的差异化叙事：Agent 终端子窗口、Needs You 审批胶囊、浮动远程屏的多窗口组合在赛道内有独特创新点（创新 25 分），一句话简介与详情页应突出真实生产力闭环；README 补充构建、复现与二次开发说明（评分标准中开源、可被二次开发有额外加分）。

**结论**：作品类型与赛道匹配明确，单元测试全绿、候选提交已推送且与远端同步、IP 词表无真实硬伤，基础盘好；但候选版本的真机验收（准入硬门槛）、checker FAIL 对应的云构建契约冲突、全部赛事平台素材、唯一正式包名与签名路线、PICO 专项双语隐私政策均未完成，且多项工作依赖真机拍摄与用户授权决策，工作量以人日计，判定为「差较多」，不建议按当前状态直接提交。本小节由 Claude 依据指定只读核查事实撰写，并只读复跑 vibelab_check 与 git grep 核对，未修改任何仓库文件、未构建、未连接设备执行调试命令。

## 六、风险与未验证项（跨 12 作品，按严重度排序）

1. **真机准入证据整体缺失（硬门槛，最高优先级）。** 准入门槛第 1-3 条任一不满足，作品不进入正式评分（规则第 107-109 行）。Claude 泳道 8 仓全部没有真机验收记录、没有 30 分钟 soak 报告，SPEC 清单均未勾选；Codex 4 仓中，GazeDrop 有 12-03 真机截图和 7.6 秒实录但最新 HEAD 晚于已验证 APK、无正式回归报告，NetSight 有零售机实拍和 preflight 5/5 但无独立验收报告，HoloVoice 的真机基线对应旧版本且 HEAD 的 8 个字幕修复未验，Persona 只有早期旧 APK 的装机记录、候选提交未做设备验收。JVM/Robolectric/无头测试证明业务逻辑和同一套 Compose/Web 树，但不能替代安装启动退出、核心流程真实可用、连续 30 分钟无崩溃卡死丢档。证据必须在 12-06 和 12-12 两轮产生，勾选由用户完成。
2. **IP P0 未清理，直接卡准入第 5 条。** GazeDrop（217 命中行、29 文件，含 KIROSHI/歧路司/智子快传/SOPHON LINK/面壁者等）和 NetSight（29 文件 142 命中，Kiroshi/ctOS/Watch Dogs/三体等，且两张商店合成横幅烤入 IP 像素）清理均未执行；规则第 170-176 行的权利保证和法律责任在创作者，CDPR 粉丝准则不允许商用及基于其游戏的 App。Persona 的 95 行命中经复核为自有奶蛙形象（Milk Frog）、Watchdog 组件名和测试符号误报，无真实侵权指向；其余 9 个作品 IP 风险低，许可链路（MIT/Apache-2.0/OFL/CC0/公有领域台账）基本完整。
3. **GitHub 关联与 Commit ID 材料不齐（硬门槛）。** Claude 泳道 8 仓全部无 remote、`gh repo view` 目标仓 404、提交全在本地；若授权拖到 12-16 之后，建仓推送、云打包取码、SHA 核对会和真机修复抢缓冲。Codex 4 仓已推送，但 HoloVoice 参赛 HEAD 在特性分支、PR#1 尚未合并 main，填报前需合并并取 main SHA；Persona 候选分支与远端 SHA 一致但本地未配 upstream；GazeDrop/NetSight 远端与本地同步。
4. **检查器 FAIL 与工程口径问题。** 主推 5 仓检查器均无 FAIL（FocusSpace 0 WARN；其余仅 APK 时效 WARN 加 WordSpace 一个预期环境 WARN）。Laser Party 的 5 个 FAIL 是因为它根本不是 Gradle/Android 工程（WebXR 多端系统）；GazeDrop、NetSight、HoloVoice、Persona 在仓库根运行检查器报的「缺 settings.gradle、缺 Wrapper、AGP/SDK 未识别、根未找到 vibelab.yaml」主要是 Gradle 根在 `android/`（Persona 是 `android/` 与 `android/spacepro/`）的调用路径问题，但各自清单契约问题真实存在：tags 错键或多键、slogan/description 超长、缺 landscape/detail_images、Persona 的 Gradle 9.8.2/AGP 9.5.0 超出云基线 Gradle 8.13/AGP 8.13.x 且在 Gradle 内调 npm。修复后必须以正确工程根重跑至 FAIL 清零并存档。
5. **APK 时效 WARN 与构建顺序、JDK 版本。** 多数仓现有 release APK 早于各自 HEAD（并发文档/物料提交所致）。检查器只检查固定路径下已有 APK、不会构建；正确顺序是「最后一次提交 → 用 JDK 17/21 重建 APK → 复跑检查器」，顺序反过来 WARN 复现。本机默认 `java` 指向 mise Temurin 25，Gradle 8.13/AGP 8.13.2 不要用 JDK 25，构建需显式切 JDK 17 或 21。
6. **隐私政策缺口卡准入第 5 条。** Laser Party、GazeDrop、NetSight、HoloVoice、Persona 没有覆盖 PICO 应用的可正常打开的中英双语隐私政策（HoloVoice/Persona 有通用隐私页或分散设计说明，但不覆盖麦克风/相机/眼动/空间权限与数据去向；GazeDrop/NetSight 权限面含 INTERNET、局域网、SPATIAL_DATA、EYE_TRACKING 等，需逐条说明）；Cloudbreath 隐私政策只有中文而应用 UI 已中英双语。隐私政策 URL 是 Vibe Lab 表单必填项，需文件推送后由用户填入。
7. **签名与包名未收口。** Claude 主推仓设计为 Vibe Lab 云签名、仓内无 keystore，可行但云打包链路和 `app.id` 尚未实跑（5 仓 yaml 均 `app.id: null`）；GazeDrop、NetSight 的 release 块无条件用 debug 签名，不能当正式包；Persona 的 applicationId 仍是占位 `com.example.persona.spacepro` 且无 signingConfig。若走自签通道，keystore 与口令由用户保管，不得入库或写入材料。
8. **商店素材规格与真机画面缺口。** 规则要求图标 1024×1024 JPG ≤4MB、2560×1440 宽海报与 1024×1024 方海报 JPG ≤5MB、至少 1 张 2560×1440 详情图 ≤5MB（第 98-101 行）。主推 5 仓的 JVM/无头渲染图已满足像素体积且检查器物料项 PASS，但都不是真机照片；Laser Party、GazeDrop、NetSight、HoloVoice、Persona 没有规范 `store/` 目录或规格详情图，Persona 引用的素材文件整体缺失。真机同名替换是性价比最高的加分项，也直接支撑路演素材。
9. **赛道资格与形态交叉待确认。** Laser Party 的 WebXR 不在四种作品类型内，能否按沉浸内容创作受理是路线前提；Meme Museum 是 Android Spatial 宿主内嵌离线 Web/three.js 核心的单窗口混合栈，需在材料讲清并按规则第 36-37 行由主办方确认；TraceSpace 声明了 Mixed Stage，若后续改成 Full Space/OpenXR 路线也需确认归属。主推 5 仓均为纯 Android Spatial Compose 双/三 Planar 窗口，赛道明确无交叉。
10. **若干作品的核心流程可达性有具体未证点。** TraceSpace 的 MR 标定与米制投影运行时未实现（仅外壳）；HoloVoice 约 315MB 模型不打入 APK，需脚本单独推送到头显，全新安装的离线字幕不能直接运行，提交材料必须写明依赖与测试条件并完成带模型验收；Meme Museum 空间能力未接入、单窗口；Gaze Repel、Cloudbreath、Lamp-letters 的注视入口依赖眼动/系统输入链，目前只有实现和 JVM 等价测试，需真机确认精度与延迟，并保留手柄/键盘降级口径。
11. **平台与规则待确认项。** Vibe Lab 仍是暂定名称，正式上线流程、「一个仓库一个应用」操作、官方 pico-release-cli 的版本与登录方式、云打包签名链路以官网/官方文档为准；简介首行参赛前缀口径需在当期表单核对；员工身份与利益冲突声明以报名表实际条款为准；官方真机调试的预约入口、城市、时段以官网预约页为准（BOARD 记载的周五至周日安排需二次确认）；12-26 路演的具体安排以官方通知为准。
12. **时间与本文件范围限制。** 今天距截止 15 天，真机问题修复缓冲只有 12-12 至 12-16 四个工作日，12-18 必须冻结；截止后补正不得增加新功能。本文件基于 2026-12-04 的 12 份只读事实小节与总表写成，数字引自各事实核查，本步骤没有重新构建、跑测试或连接设备；`docs/SUBMISSION_READINESS_CODEX_EXAMPLES.md` 与 `docs/reviews/TRACING_APPS_COMPARE.md` 由对应步骤产出，本文件按任务要求引用其路径，若文件尚未落盘，以对应文档为准。

## 附：本评估的核对依据与写入说明

- 官方规则：`/tmp/claude-takeover/rulespdf/rules.txt`（198 行）。关键行：第 10 行截止时间；第 27-31 行四种作品类型；第 36-37 行赛道选择与交叉确认；第 56-60 行 Spatial 赛道方向与评分关注；第 83-85 行 GitHub 仓库、Commit ID、私有仓 Deploy Key；第 89-101 行提交材料与素材规格、视频选填；第 102-104 行最后有效提交与补正限制；第 105-113 行统一准入门槛；第 117-138 行五维评分权重；第 150-168 行奖项、个税、Vibe Lab 发布要求与同一作品一次评审；第 189-198 行参与主体与联系人。
- 作品事实：`/tmp/claude-takeover/readiness/sec-<slug>.md` 共 12 份小节（顺序与第五节一致）和运行时总表数据；旧版三作品评估备份 `/tmp/claude-takeover/readiness/v1_three_apps.md`。各小节的测试计数来自各仓 `app/build/test-results` XML 与源码 `@Test` 核对，检查器结论来自 `python3 -I /Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_check.py <仓路径>` 实跑或只读复跑，仓库状态来自 git/gh 只读查询。
- 本仓参照：`docs/BOARD.md`（赛事口径、官方真机场次、待用户决定项）、`docs/IP_RENAME_MAP.md`、`docs/handoff/IP_NAMING_RISK.md`、`docs/handoff/reviews/`（kit、neon、buffin 等 Codex 线评审素材）。
- 配套文档（按工作流分工由其他步骤产出）：`docs/SUBMISSION_READINESS_CODEX_EXAMPLES.md`（Codex kit 示例、Neon Coaster、Buffin）、`docs/reviews/TRACING_APPS_COMPARE.md`（临摹台与 Codex 描图台取舍）。
- 写入方式：先用 Write 创建本文件（标题、日期、范围与总表前半），再用 Bash heredoc 分块追加第三、四、六节与附录，每块不超过 120 行；第五节 12 个作品小节按指定顺序用 `cat /tmp/claude-takeover/readiness/sec-<slug>.md >> 本文件` 原样拼入，12 份小节均存在、无「核查失败，待补」项。本次任务只写入本文件，未修改其他文件，未执行 git 提交或推送，未运行构建或 adb 写操作。
