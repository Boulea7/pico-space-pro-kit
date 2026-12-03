# DOD_QUALITY_GATE.md — PICO Space Pro 系列应用 PR/Release 完成定义质量门

> 文档性质：本仓（`pico-space-pro-kit`，Claude 接管分支 `claude/takeover-board`）维护的**统一完成定义（Definition of Done, DoD）质量门**，适用于本仓 examples/CLI 的每个 PR，以及 `gazedrop-xr`、`holovoice-xr`、`netsight-mr`、`neon-coaster-xr`、`wordspace-xr`、`meme-museum-xr` 六个应用仓的每个应用 PR 与 Release；同批评审覆盖的 `open-lark`、`persona`、`buffin` 三个外部命名空间仓库执行同一套门。
>
> 定稿核对日期：**2026-12-04**。所有阈值与模式均绑定下方引用的仓内文档、源码行号或可复现命令；无来源的数字不写入。团队自拟、尚无真机基线的阈值一律标 **待实测**，设备窗口后用原始数据回写。
>
> 引用约定：kit 仓内路径相对仓库根（如 `docs/handoff/reviews/README.md:28`）；六个应用仓以仓库名开头（如 `holovoice-xr/engine/internal/api/server.go:604`）；外部 PR 用 GitHub 坐标。命令默认在对应仓库根或 kit 仓根执行。
>
> 脱敏约定：本文件不写设备序列号、非回环私网 IP、真实姓名/邮箱/电话、令牌或密钥前缀、个人绝对路径。`127.0.0.1`/`::1`/`localhost` 作为协议常量保留；需要占位处用 `<private-ip>`、`<headset-ip>`、`<operator-entity>`。脱敏标准与 `docs/handoff/reviews/README.md:135`、`docs/handoff/AGENT_LESSONS.md:145-151` 一致。

---

## 1. 这道门怎么用

### 1.1 两档闸门

| 档位 | 触发时点 | 目的 | 裁决者 |
| --- | --- | --- | --- |
| **PR 合并门（Merge Gate）** | 每个应用/kit PR 的 exact head 上 | 拦住已知跨仓反复出现的阻断：假数据 Demo、环回通道裸奔、证据与 head 不符、中文默认缺失、CI 红 | 实现者自评 + 独立镜头评审（第 3 节）+ 验收者对 exact head 签核（`docs/handoff/AGENT_LESSONS.md:90`） |
| **Release/提审门（Release Gate）** | 打 tag、发 GitHub Release、提 PICO Store/Vibe Lab、比赛交件前 | 量化指标全部有 head 同树实测数据，P0/P1 清零或书面豁免，证据包完整，用户走查签认 | 验收者 + owner（用户）书面接受；比赛/对外演示版需用户佩戴走查签认（`docs/handoff/GAPS_games-clones.md:267`） |

纯文档、纯脚本、纯 CI 改动可豁免设备类指标（第 2 节中标「设备」的行），但必须在 PR 模板勾选声明改动面；任何触及 Android/Web 运行时、网络通道、核心循环的 PR 不享受豁免。

### 1.2 裁决规则

1. **P0 一票否决**：任一镜头出现未闭环 P0（核心循环在真机不成立、Release 含假数据/Demo 路由、环回控制面无鉴权且可跨站调用、证据伪造或旧 head 图冒充、密钥泄漏），无论评分多高，PR 不得合并、Release 不得发出。
2. **P1 闭环或豁免**：P1 必须进入第 4 节台账，状态为 `verified`（修复 commit + 回归测试 + 复审）或 `waived`（owner 书面接受 + 跟进 issue + 必要时实验门/功能开关）。豁免不得写进 PR 叙述冒充「已验收」：head 无实机证据时必须显式声明「代码与测试交付，真机验收待补」、开跟进 issue 并加实验门，由 owner 书面接受（`docs/handoff/reviews/README.md:111`）；公开能力声明须对应可复现命令与实测记录（`docs/handoff/AGENT_LESSONS.md:95`）。
3. **评分门槛**：PR 合并要求九镜头评审全部完成、每镜头 ≥ 6/10 且无 P0；Release 要求九镜头均分 ≥ 8.0 且每镜头 ≥ 7/10（评分锚点见 3.5）。
4. **exact head 原则**：签核只对精确 head SHA 有效；签核后新提交必须重新复审受影响镜头（`docs/handoff/AGENT_LESSONS.md:90`）。APK 验收构建必须来自被评审 head，SHA-256 不一致不得签收（`docs/handoff/AGENT_LESSONS.md:95`）。
5. **设备不可用的降级路径**：head 无实机证据的空间/视觉头条功能，不得在 PR 描述声称「已验收」；必须显式声明「代码与测试交付，真机验收待补」、开跟进 issue、给功能加实验门，并由 owner 书面接受（`docs/handoff/reviews/README.md:111`）。这是豁免，不是通过。
6. **红 CI 不合并**：pending 不算通过；红灯须在同段完成归因或书面豁免，main 基线漂移需先合 main 修复并附归因 JSON 与 job 链接（`docs/handoff/AGENT_LESSONS.md:92-93`；`docs/handoff/reviews/README.md:100`）。

### 1.3 与既有评审体系的关系

本门是 `docs/handoff/reviews/README.md` 所沉淀 8 份 PR 合并评审（阻断 26、主要 69、次要 278，口径见 `docs/handoff/reviews/README.md:7`）的**前置标准与执行模板**：

- 既有 4 视角评审（correctness / UI-UX / security / intent）的方法与标记约定（【已核实】/【待核实】、文件:行、exact head 复核）沿用，见 `docs/handoff/reviews/kit-1.md:5-8`。
- 本门把评审扩成 **9 镜头 Haiku 扇出 + Sonnet 怀疑论核验**（第 3 节），对应 `docs/handoff/GAPS_games-clones.md:249-267` 的 M10「统一 DoD 质量门 + Haiku 九视角评测」与 `docs/handoff/GAPS_ideas-ecosystem.md:148-169` 的 M5。
- 跨仓 8 类反复模式 P1–P8（`docs/handoff/reviews/README.md:24-78`）逐条映射到第 2 节阈值与第 3 节镜头，映射表见第 6.2 节。

---

## 2. 量化阈值总表（DoD 指标卡）

阈值来源分三类：**[平台]** PICO 官方审核/赛规口径（`docs/compliance/README.md` 当日抓取）；**[团队]** 本系列缺口册拟定的门限（`docs/handoff/GAPS_games-clones.md:259`），多数尚无真机基线，标 **待实测校准**；**[工具]** kit CLI/脚本已实现的采集与判定能力（给源码行）。

### 2.1 L1 功能与核心循环

| 编号 | 指标/要求 | PR 合并门 | Release 门 | 采集/验证方式 | 来源 |
| --- | --- | --- | --- | --- | --- |
| F1 | 每个 PR 声明的核心循环在 exact head 同树构建上、于真机走通至少 1 个完整闭环（按各仓 `docs/qa/DoD-<app>.md` 定义的主路径，如 Neon 登车→骑行→结算、HoloVoice 开始字幕→出字幕/翻译、GazeDrop 选锚→发送→接收回执、NetSight 配对→实时面板） | 代码 PR 必须有 head 同树真机闭环记录；设备不可用走 1.2-5 豁免 | 必须，且覆盖该 app 全部头条功能 | 头显视角录屏 + 关键帧 + 命令输出；流程清单见 `docs/handoff/reviews/README.md:109` | `docs/handoff/GAPS_games-clones.md:150`；`docs/handoff/reviews/README.md:103-111` |
| F2 | 核心任务成功率 ≥ 95% | 有 ≥ 20 次独立尝试（脚本化或人工）的计数记录 | 同左，且含失败分支统计 | 交互脚本/`spacepro xr interact` 驱动 + 人工计数；原始 JSON 留档 | 阈值为团队拟议 `docs/handoff/GAPS_games-clones.md:259`；**当前无基线，待实测** |
| F3 | Release 包不得含 Demo 轨道/假数据/绕过登录路由（如内置假面板、`/spatial-demo`、debug-login 可达） | 代码审查 + 产物断言（构建后扫描 APK/JS 产物中的 Demo 路由与假数据标记） | 必须有 CI 产物断言并绿 | CI 加「产物不含 Demo」断言；参照 `docs/handoff/reviews/README.md:98` | 实证反例：openlark-B4、persona-M4（`docs/handoff/reviews/README.md:18,76`） |
| F4 | 真机验收使用真实数据：真实配对、真实模型文件、真实词库、真实局域网设备；桌面 mock/合成状态只能作补充并标注 | 证据分区标注数据来源 | 同左；依赖模型/bridge 的 app 必须给出审核可复现拓扑 | 证据 manifest 填数据源；HoloVoice 模型须随包或首启下载（否则审核环境无法复现核心功能，`docs/compliance/README.md:18`） | `docs/handoff/AGENT_LESSONS.md:77`；`docs/compliance/README.md:112` |
| F5 | 失败分支有测试与真机记录：权限拒绝后恢复、断网/切 AP、传输取消、解码错误恢复、401/403 分流、幂等键与代际校验 | 对应回归测试必须存在且绿 | 失败路径逐条录屏/日志 | 单测 + 真机断网/拒绝操作；高发缺陷模式清单 `docs/handoff/reviews/README.md:64-68` | `docs/handoff/reviews/README.md:64-68`；`docs/handoff/AGENT_LESSONS.md:94` |

### 2.2 L2 稳定性、Soak 与冷启动

| 编号 | 指标 | PR 合并门 | Release 门 | 采集命令/口径 | 来源 |
| --- | --- | --- | --- | --- | --- |
| S1 | 连续 **30 分钟 soak：0 次 `FATAL EXCEPTION`、0 次 `ANR in <pkg>`、进程 PID 不重启** | app 运行时 PR 须附 head 同树 30min soak 报告；设备窗口受限时至少 10min 冒烟 + 豁免登记，Release 前补 30min | **必须 30min 全过**（比赛规则同样要求 30 分钟无崩溃） | `spacepro xr soak-test --package <pkg> --duration 1800 --interval 30`（默认 1800s/30s，`internal/xr/inspect_capture.go:752-753`；内置 PID 存活/稳定、PSS 趋势、FATAL/ANR 判定 `internal/xr/inspect_capture.go:698-716`；结果 JSON 字段 `internal/xr/inspect_capture.go:588-602`） | 阈值 `docs/handoff/GAPS_games-clones.md:259,264`；T57 `docs/handoff/MASTER_BACKLOG.md:63`；赛规 `docs/handoff/GAPS_games-clones.md:348` |
| S2 | 冷启动：团队目标 **≤ 3s 到首帧/可交互**；平台审核线 **5s 内出 VR/Loading、10s 内进主菜单** | 测 5 次冷启（每次先 force-stop），报中位数与 p95；≤3s 为团队门 | 同时满足团队目标与平台线 | `adb shell am start -W -n <pkg>/<launch-activity>` 取 `TotalTime`/`WaitTime`，或 kit 设备快照原语；固定唯一命令与统计口径，原始输出绑定 head SHA | ≤3s 为团队拟议 `docs/handoff/GAPS_games-clones.md:259`，**无实测基线，待实测**；5s/10s 为 PXRC 口径 `docs/compliance/README.md:298`；冷启留数缺口 `docs/handoff/GAPS_games-clones.md:257` |
| S3 | 长稳热/电：PICO Space Pro 满电连续 **60min** 不触发低电/过热警告；PICO 4/Neo3 系列 **45min** | soak 期间记录电量/温度曲线（脚本化采集待建，**待实测**） | 必须有记录 | soak 并行 `dumpsys battery`/温度节点采样；与 S1 同窗口 | `docs/compliance/README.md:298` |
| S4 | 历史 ANR/崩溃复验：已知设备 ANR（如某外部仓旧包记录 3 个 ANR）在新 head 必须复验清零 | 涉及对应包的 PR 必查 | 必须 | soak 的 ANR 计数 + `adb shell dumpsys activity exit-info`/dropbox | `docs/handoff/GAPS_own-apps.md:483` |
| S5 | 崩溃率/会话稳定性在测试渠道留数 | 不适用 PR 门 | Release 后测试渠道收集并回写台账 | 各仓现有崩溃日志/`logcat` 归档；统一指标包待建 | 五项客观指标无统一留数 `docs/handoff/GAPS_games-clones.md:257`（**待实测**） |

### 2.3 L3 性能：帧率、帧时间、内存

| 编号 | 指标 | PR 合并门 | Release 门 | 采集方式 | 来源 |
| --- | --- | --- | --- | --- | --- |
| P1 | 双目沉浸核心场景持续帧率：游戏/交互 **≥ 72 fps**（PICO 正式游戏线）；媒体类/ Early Access ≥ 60；冲刺目标 **90 fps**（设备默认 90Hz 模式） | 性能敏感 PR 须有 head 同树分段采样；桌面帧率只能作开发期参考 | 核心场景每路线/每场景 ≥ 3min 连续数据，p50/p95 与均值达标 | `spacepro xr perfetto`（`internal/xr/dev_perf_workspace.go:206-213`）或渲染循环时间戳；记录页面可见性/焦点，避免 hidden 样本污染 | 平台线 `docs/compliance/README.md:38,298`；90Hz 面板 `docs/DOCK_AND_DISPLAY_GUIDE.md:3`；72–90 为 Neon 设计目标且自承无头显测量 `neon-coaster-xr/README.md:73,210`；每场景 3min 采样 `docs/handoff/GAPS_games-clones.md:115` |
| P2 | 帧时间分位：**p95 ≤ 13.9ms**（72Hz 帧预算 1000/72≈13.89ms，由刷新率预算推导）；冲 90Hz 场景 **p95 ≤ 11.1ms**；p99 与最大值一并记录 | 报 p50/p95/p99/max 原始序列 | p95 达标且无 >50ms 尖峰成串（桌面 QA 曾以「0 个 >50ms」为口径，`docs/handoff/GAPS_games-clones.md:107`） | 连续采帧计数/渲染时间戳；「两帧 hash 不同」不能证明流畅，须用时间戳或播放器统计（`docs/handoff/AGENT_LESSONS.md:61`）；原始 JSON 绑定构建哈希/日期/设备/命令（`docs/handoff/AGENT_LESSONS.md:63`） | 阈值换算为本门工程口径，**设备实测校准待实测**；桌面 p95 16.7–16.8ms@60fps 不可替代头显 `docs/handoff/GAPS_games-clones.md:107-108` |
| P3 | 内存：30min soak 的 PSS 首末增长 **≤ 10%** 且曲线无持续单调上升；峰值 PSS 入证据（≤10% 门限为本门工程口径，尚无真机基线，**待实测校准**） | soak JSON 自动输出 `pss_growth_pct`（计算 `internal/xr/inspect_capture.go:733`、JSON 字段 `:599`）；但 CLI 的 `Passed` 只判 PID 存活/重启与 FATAL/ANR（`:698-716`），**未内置 ≤10% 阈值断言**，该门由评审按样本序列判定 | 同左 + 每应用声明峰值 PSS 预算 | `spacepro xr soak-test` 自带 `dumpsys meminfo` TOTAL PSS 采样（`internal/xr/inspect_capture.go:682,604-617`），机器可读 JSON 走全局 `--json` | 增长百分比是工具已实现的自动采集口径；≤10% 判定与 CLI 阈值断言待补；「峰值内存预算」为团队缺口项 `docs/handoff/GAPS_games-clones.md:259` |
| P4 | 含端侧模型/多窗应用的内存红线：Shared Space 活跃多窗下应用 RSS **≤ 2.5–3.0 GB**（系统可用 MemAvailable 仅约 4.25GB）；轻载单应用 ≤ 3.2–3.5GB；独占 Full Space ≤ 4.5–5.0GB；严禁依赖 zRAM 换页 | 模型相关 PR 必测 | 必须 | `/proc/meminfo`、`dumpsys meminfo`、模型加载前后 PSS 差分 | `docs/SM8850P_OFFLINE_BENCHMARKS.md:19,31,38,51-53` |
| P5 | 包体与二进制基线：仅 `arm64-v8a`；APK 内 `.so` 16KB 页对齐（`zipalign -c -P 16`）；APK ≤ 3GB；release 非 debuggable | CI 含 16KB/ABI 检查（`scripts/verify-all-repos.sh` 的 `16kb` 检查） | `apksigner verify` + `zipalign` + `aapt2 dump badging` 全过 | 命令见 5.3；spatial-lint `SP-ELF-16K`（`tools/spatial-lint/src/rules.mjs:308`）；kit preflight 已实现对齐/图标预检（`docs/compliance/README.md:193`） | `docs/compliance/README.md:58,66,67,271` |

### 2.4 L4 UX：首跑、中文、触控、gaze、Back、透明降级

| 编号 | 指标 | 阈值/要求 | 来源与反例 |
| --- | --- | --- | --- |
| U1 | 首次运行可成功 | 陌生用户**无文档、无外部指令**完成核心任务（3 分钟测试）；首跑不得要求跑开发者脚本/ADB 推模型/手输裸环回后被强制升级 HTTPS | 方法 `docs/handoff/GAPS_own-apps.md:382`；反例 HoloVoice 模型需 `scripts/push-offline-models.sh`（`docs/handoff/reviews/README.md:77`）、NetSight 首跑隧道无引导（同 :77）、HoloVoice 模型不入库致审核不可复现（`docs/compliance/README.md:18`） |
| U2 | 简体中文默认 | locale 解析顺序固定为「应用持久化偏好 → 原生/系统语言 → **默认 zh-CN**」；默认 `res/values/strings.xml` 必须是简中（不是英文兜底）；应用内语言切换并持久化，Web `lang` 与原生联动 | 规范 `docs/handoff/reviews/README.md:87`；反例 kit 三旗舰三种默认策略（`docs/handoff/reviews/kit-1.md:53-61`）、HoloVoice 默认英文（2026-12-04 在评审 head `4b3400c` 只读复核：`holovoice-xr/android/app/src/main/res/values/strings.xml:6-12` 默认值为英文，简中仅在 `holovoice-xr/android/app/src/main/res/values-zh-rCN/strings.xml:6-8`；缺口证据 `docs/handoff/GAPS_ideas-ecosystem.md:158`、整改项 `:164`）、persona 非确定性默认（`docs/handoff/reviews/README.md:47`）；正面 HoloVoice zh/en key parity 163/163（2026-12-04 复核两套 `strings.xml` 各 163 个 `<string name>`，口径见 `docs/handoff/reviews/README.md:48`）、NetSight 中文默认（`docs/handoff/reviews/README.md:48`） |
| U3 | 触控/凝视目标尺寸 | PICO 主控件 `min-width/min-height ≥ 60dp/60px`；Web 可点目标地板 ≥ 48px（主控件 56–60px）；相邻控件间距 ≥ 16dp，破坏性动作间距 ≥ 24dp | lint 规则 `tools/spatial-lint/src/rules.mjs:231-248`（SP-ERG-001/002，含 1.75m gaze+pinch 误触依据）；token 锚点 `examples/spatial-compose-kotlin/app/src/main/kotlin/com/example/spacepro/tokens/SpatialTokens.kt:33-35`（`HitMin=60.dp`、`GapMin=16.dp`、`DestructiveGap=24.dp`）；`holovoice-xr/android/app/src/main/kotlin/dev/holovoice/xr/ui/HoloVoiceTheme.kt:45-46`（`HitMin = 60.dp`）；反例 44px/44dp 多处（`docs/handoff/reviews/README.md:59`） |
| U4 | gaze/hover 可见反馈 | 每个可交互控件在 gaze/hover 时有明确可见态（填充/描边/缩放/光标）；凝视选择有落点预览与命中容差；禁止无预览的长时间静止硬门（如 4 秒静止确认） | 反例 netsight 文字按钮 gaze hover 不可见（`docs/handoff/reviews/README.md:61`）、neon 宣称凝视+捏合实为射线选择且 HUD 无容差（同 :61）、GazeDrop 4 秒静止硬门无落点预览（同 :61）；真机命中率为【待实测】项 |
| U5 | Back 导航成栈 | 每个子页面有 `BackHandler`/返回映射；PICO 手柄 Y/B 在子页面返回上一级，**不得直接退出应用** | 规范与反例 `docs/handoff/reviews/README.md:60,86`（netsight-B4 等 6 仓同类） |
| U6 | 减弱透明/减弱动效 | 系统开启「减弱透明」时，玻璃面切换为不透明/高对比实底并保持层级与文字对比度；`prefers-reduced-motion`/系统减弱动效下非必要动画降级；每应用提交**动效清单**（触发、时长、曲线、降级行为） | 玻璃系统内容要求含 reduced-motion/reduced-transparency（`docs/handoff/GAPS_ideas-ecosystem.md:212`；`docs/handoff/GAPS_own-apps.md:379`）；动效清单要求 `docs/handoff/GAPS_ideas-ecosystem.md:164`、`docs/handoff/GAPS_games-clones.md:265` |
| U7 | 危险操作二次确认 | 重置/清零/Unpair/删除/导出覆盖等破坏性操作必须两步确认（对话框或 armed 数秒态），确认后才执行并给触觉/听觉反馈 | 规范 `docs/handoff/reviews/README.md:86`；反例 Compose starter 重置一键清零无确认（`docs/handoff/reviews/kit-1.md:63-71`）；React 已有 dialog 可作对照（同 :69） |

### 2.5 L5 视觉与玻璃系统 v1 合规

**基准文档状态（2026-12-04 核对）**：任务指定的 `docs/design/GLASS_DESIGN_SYSTEM.md` **尚不存在**，`docs/design/` 目录未建；它是看板 W11（`docs/BOARD.md:23`，状态 ⏳）与 backlog T14（`docs/handoff/MASTER_BACKLOG.md:20`，P0）的计划产物，缺口记录见 `docs/handoff/GAPS_ideas-ecosystem.md:206` 与 `docs/handoff/GAPS_own-apps.md:375`。因此 L5 在 v1 落地前以 `tools/spatial-lint` 的 CE-001..CE-016 规则与各仓现有 token 为**临时基线**；`GLASS_DESIGN_SYSTEM.md` 定稿后，L5 以该文件为唯一基准，本门第 2.5 节同步切换并在台账记录版本。

| 编号 | 要求 | 可检查判据 | 来源/现状 |
| --- | --- | --- | --- |
| V1 | 玻璃必须是**带真实 alpha 与模糊语义**的材质（SDK blur / `backgroundMaterial` / CSS `backdrop-filter`），单一清晰表面层级；禁止 `0xFF…` 全不透明色使用 Glass 命名 | token alpha 单测：所有 `Glass*` 颜色 alpha < 0xFF 或显式标注为实底阅读面；CI 跑 spatial-lint `--strict` | CE-001 `tools/spatial-lint/src/rules.mjs:22-30`；token alpha 单测建议 `docs/handoff/reviews/README.md:84`。**现存矛盾（2026-12-04 只读仍在）**：`examples/spatial-compose-kotlin/app/src/main/kotlin/com/example/spacepro/tokens/SpatialTokens.kt:49` `GlassSurface = Color(0xFFF1F2EF)` 全不透明，而同文件 `:27` 注释承诺「zero opaque #fff/#000 slabs」、`:99-101` `spatialGlassSurface` 默认填充该值；M10 将其列为存活 P1（`docs/handoff/GAPS_games-clones.md:256`；kit 评审 M7 见 `docs/handoff/reviews/kit-1.md`）。CSS 侧 `examples/webspatial-react/src/tokens/spatial-tokens.css:15-22`：窗口面 `rgba(254,254,253,.98)` 近不透明、pill `rgba(223,231,227,.60)` + `--sp-glass-blur: 16px`，方向正确但需与 v1 对齐 |
| V2 | **无实黑边/黑描边**；玻璃边缘用反光透明边框或 mask 渐变反光边；深色场景上的主按钮不得是无边框透明样式 | 逐屏看图 + lint CE-014；边框/描边像素抽查 | 视觉检查项 `docs/handoff/AGENT_LESSONS.md:79`；玻璃规范内容「无黑描边、反光透明边框」`docs/handoff/GAPS_own-apps.md:379`；CE-014 `tools/spatial-lint/src/rules.mjs:171-173` |
| V3 | 同心圆角几何与字号阶梯：窗口 32dp → 面板 22dp → 控件 16dp；正文 ≥ 17sp Medium(500+)，元数据 ≥ 14/15sp | token 常量 + lint CE-002 | `examples/spatial-compose-kotlin/app/src/main/kotlin/com/example/spacepro/tokens/SpatialTokens.kt:42-44`（`RadiusWindow/Panel/Control=32/22/16.dp`）、`:82-84`（`BodySize=17.sp`、`MetaSize=15.sp`、`BodyWeight=Medium`）与头注释 `:28-29`；`tools/spatial-lint/src/rules.mjs:41`（CE-002 remediation：正文 ≥17、元数据 ≥14、Medium 500+） |
| V4 | 文字对比度正文 ≥ 4.5:1（含玻璃/字幕上文字）；明暗双主题 | 对比度计算/真机截图目检；字幕类必须实测 | `docs/handoff/reviews/README.md:85`；正面修复案例 HoloVoice 字幕对比度 1.1→14.3（`docs/handoff/GAPS_ideas-ecosystem.md:164,276`） |
| V5 | 视觉验收必须**实际看图**：无黑边、反光透明边、柔和打光、对比度、文字溢出、遮挡、缺图标、空字段、占位数据、调试控件、错误 locale；先做一屏高保真标杆同框比较再批量 | 评审记录含查看过的图片路径与结论；静态 lint 通过不等于 UI 合格 | `docs/handoff/AGENT_LESSONS.md:79-80` |
| V6 | 商店素材规格：图标 1024×1024（Space Pro 须 R1001 三层 `icon_bg/icon_fg2/icon_fg3`，切圆内无半透明像素、分层图禁手画阴影）；宽幅海报/详情截图 2560×1440（截图 4–7 张、单张 ≤2MB）；视频 ≤3 个、1080p/1440p、单个 ≤100MB | 资产尺寸/体积机检 + spatial-lint `SP-VIBELAB-001` | `docs/compliance/README.md:82-89`（R1001 三层与像素/阴影口径）；lint `SP-PXRC-R1001`（`tools/spatial-lint/src/rules.mjs:285-295`，切圆 alpha===255、禁烘焙阴影）与 `SP-VIBELAB-001`（`tools/spatial-lint/src/rules.mjs:297-305`，1024 图标/2560×1440 海报尺寸）；R1001 图标像素与 16KB 预检另在 `internal/system/preflight.go`（`docs/compliance/README.md:193`） |

### 2.6 L6 无障碍与舒适

| 编号 | 要求 | 判据 | 来源 |
| --- | --- | --- | --- |
| A1 | 文本/控件对比度达 WCAG AA 4.5:1（大字 3:1），焦点环在明暗主题均可见 | 对比度脚本 + 真机焦点遍历截图 | `docs/handoff/reviews/README.md:85`；多仓对比度/focus ring 次要项归纳 `docs/handoff/reviews/README.md:62` |
| A2 | 语义树完整：可交互控件有 contentDescription/语义标签；可用 `spacepro xr a11y-audit` 与 `spacepro xr interact --mode query/act` 检查 | 命令输出留档；`a11y-audit` 定义 `internal/xr/inspect_capture.go:154`；`interact` 语义驱动 `internal/xr/inspect_capture.go:796-846`（子命令经 `--mode` 选择，默认 query） | kit CLI 能力清单 `docs/handoff/GAPS_games-clones.md:274` |
| A3 | LiveRegion 单一播报源，避免同一控件双重播报；状态变化有播报 | 真机开无障碍播报走查（代码层测试不能闭环） | kit-D4 双重播报待真机树确认 `docs/handoff/reviews/README.md:62,86` |
| A4 | 触控尺寸/间距/Back 同 U3/U5；权限拒绝有替代操作路径（如眼动拒绝回退手柄+名称列表） | 拒绝权限后完整走一遍主流程 | GazeDrop 权限回退做法 `docs/compliance/README.md:17`；PXRC 权限最小化与按需申请 `docs/compliance/README.md:72` |
| A5 | 舒适与晕动：提供暗角/舒适模式/坐姿/瞬移等选项并实测；记录佩戴主观反馈（SSQ 或等价问卷）与双眼融合/透视质量 | 设备窗口 20–45min 佩戴记录；校准数据（字号/观看距离/面板高度/凝视防抖）入 `CALIBRATION_RECORD.md`（待建模板） | 舒适选项未实测 `docs/handoff/GAPS_games-clones.md:110,467`；三份标准交付物缺口 `docs/handoff/GAPS_own-apps.md:375,380` |
| A6 | 无障碍不仅靠代码/桌面测试：关键播报、焦点、gaze 命中必须真机树确认，未确认项标【待实测】 | 评审报告区分已核实/待核实 | `docs/handoff/GAPS_own-apps.md:375`；标记约定 `docs/handoff/reviews/kit-1.md:7` |

### 2.7 L7 隐私与安全（环回伴侣通道基线）

本系列 7/8 份评审涉及自建环回通道，安全边界是跨仓合并主因（模式 P2，`docs/handoff/reviews/README.md:36-43`）。以下为统一基线，参考实现与测试夹具建议落在 kit（`docs/handoff/reviews/README.md:113-121`）。

| 编号 | 要求 | 可验证判据 | 反例/来源 |
| --- | --- | --- | --- |
| Sec1 | **默认绑定 `127.0.0.1`/`::1`**；LAN/全网卡监听必须显式 opt-in，UI 与文档给出风险和 TLS/可信隧道路径 | 启动后 `lsof -a -nP -p <pid> -i`（命令约定 `docs/handoff/AGENT_LESSONS.md:114`）或 `adb shell ss -ltnp` 留证；默认配置断言 | HoloVoice `:9490` 无认证默认全网卡（`docs/handoff/reviews/README.md:42`）；NetSight bridge 默认 `:9477` 全网卡明文且非空 flag 静默覆盖配置文件（同 :42）；GazeDrop 默认全网卡无限流（同 :42）；基线规范 `docs/handoff/reviews/README.md:117` |
| Sec2 | CORS 用**精确 Origin 白名单**：禁止 `*`、禁止反射任意环回 Origin；带 `Origin`/`Sec-Fetch-*` 的浏览器请求必须携带有效 token；WS 校验 Origin/Host 并加 Host 白名单，设读限与写超时 | 跨域测试：白名单外 Origin 被拒、无 token 浏览器请求被拒、WS 伪造 Origin 被拒；测试进 CI | HoloVoice CORS `*` 现状已复核 `holovoice-xr/engine/internal/api/server.go:602-613`（`Access-Control-Allow-Origin: *` 在 `:604`），评审锚点 `docs/handoff/reviews/holovoice-1.md` B1、归纳 `docs/handoff/reviews/README.md:16,40`；GazeDrop CORS 反射+token flag 被丢弃+任意文件外发（`docs/handoff/reviews/README.md:15,40`）；openlark 总线无鉴权（同 :18,40）；规格 `docs/handoff/reviews/README.md:118` |
| Sec3 | 控制面有每安装随机 token（Android Keystore/EncryptedSharedPreferences 或 0600 私有文件）；token 携带 scopes、服务端可撤销；Unpair 先调 revoke 再清本地；配对码按 IP 限流、失败锁定/退避、定期轮换、禁止明文日志 | 配对/撤销/限流测试；token 不落日志断言 | NetSight 不校验 scopes、全权限 token 静默持久化、无 revoke 路由（`docs/handoff/reviews/README.md:17,41`）；HoloVoice 配对码无爆破限制+单一永久 token（同 :41）；规格 `docs/handoff/reviews/README.md:119` |
| Sec4 | pair/provision 深链与导出 Intent 走两阶段：解析 → 展示 daemon 名/脱敏主机/SPKI SHA-256 指纹 → 用户确认 → 提交；禁止 extra 直传 Cookie/token；禁止网页导航或第三方 Intent 静默配对 | `ACTION_VIEW` 深链红测试（无确认不配对）+ 配对卡截图 | buffin `buffin://pair` 无确认静默配对（`docs/handoff/reviews/README.md:20,41`）；openlark 经 extra 直传 Cookie/token（同 :41）；规格 `docs/handoff/reviews/README.md:120` |
| Sec5 | 明文流量收敛：`network_security_config` 的 cleartext 仅限环回或显式 LAN 目标/debug-overrides，禁止全局 `usesCleartextTraffic="true"`；NSC 配置、路由默认值与协议文档三者一致并在真机一起验收 | lint SP-ANDROID-004；真机四路径（环回/LAN/Tailscale/公网）连接验收 | lint `tools/spatial-lint/src/rules.mjs:341-349`；buffin NSC 全局禁明文致 LAN/Tailscale `ws://` 真机必被 OkHttp 拒绝（`docs/handoff/reviews/README.md:20,42`） |
| Sec6 | 日志、截图、视频、PR 正文零秘密：无 token/密钥/配对码/Cookie/私钥/序列号/私网 IP/个人路径；错误信息内嵌地址也要处理 | 提交前跑 `./scripts/zero-leak-audit.sh`（扫描工作树+暂存区，只报 `file:line` 不回显内容；规则 `scripts/zero-leak-audit.sh:49-53`）；CI 已接 `.github/workflows/ci.yml:70-71`；媒体独立 OCR/目检 | 脱敏标准 `docs/handoff/AGENT_LESSONS.md:145-151`；netsight 证据图残留真实人名/设备名（`docs/handoff/reviews/README.md:32`）；GazeDrop 字面测试 token 触发 GitHub Push Protection 的教训（workflow 摘要原料 `understand/DIGEST_antigravity.md:315`，原料易失；审计规则已固化于 `docs/handoff/AGENT_LESSONS.md:150`） |
| Sec7 | 供应链与许可：CI 保留 Zero-Leak/GitGuardian/cubic；第三方素材/模型核查许可与再分发权，提交 `THIRD_PARTY_NOTICES`；APK 打包排除的 LICENSE/NOTICE 要补齐 | `scripts/verify-all-repos.sh --checks audit`；许可台账 | CI 模板建议 `docs/handoff/reviews/README.md:99`；HoloVoice 缺许可署名、模型许可排除地区（`docs/compliance/README.md:18,282`）；素材许可分轨 `docs/handoff/GAPS_games-clones.md:115` |
| Sec8 | 隐私合规发布项：权限最小化、用时申请；中英隐私政策/用户协议 URL 可访问且主体一致（CN 必须简中）；数据流向按各 app 真实架构分别披露，不得互套 | 提审前 URL 双网络实测 200；权限-功能映射表 | PXRC R5001 `docs/compliance/README.md:72`；隐私政策要求 `docs/compliance/README.md:74-76`；五应用数据流向总表 `docs/compliance/README.md:15-26` |

### 2.8 L8 证据：head 绑定的截图、视频、APK 哈希

| 编号 | 要求 | 规格/命令 | 来源 |
| --- | --- | --- | --- |
| E1 | 证据元数据齐全：PR 号、完整 head SHA、base SHA、APK 文件名与 SHA-256、构建类型（debug/release）、设备型号（序列号脱敏）、PICO OS/Android 版本、WebView 版本、日期、执行者 | 证据包 `manifest.json` 声明式生成；APK 哈希 `shasum -a 256 <apk>` 或 `spacepro system verify-apk --package <pkg> --apk <apk> --json`（命令注册 `internal/system/system.go:22`、定义 `internal/system/verify_apk.go:60`；本地哈希 `verify_apk.go:132-149`，与机上 base.apk 比对 `:152-179`） | 模板字段 `docs/handoff/reviews/README.md:107`；版本不一致不得签收 `docs/handoff/AGENT_LESSONS.md:95` |
| E2 | 真机截图与视频：每 PR 至少 4 张 head 同树真机截图（商店口径 4–7 张 2560×1440）；每个头条功能一段 10–30s 头显视角交互录屏；视频用 `ffprobe` 核编码/分辨率/帧率/帧数并抽帧目检 | 截图 `spacepro xr capture-shot --spatial --out <path>`（`internal/xr/inspect_capture.go:249,259-262`，底层 `pico-cli capture screenshot --spatial`，带 ADB 回退）；视频 `spacepro xr capture-video`（`internal/xr/inspect_capture.go:397`，经 Space Pro HTTP-FLV 与 ffmpeg）；系统级备选 `adb exec-out screencap -p` / `screenrecord` | 素材规格 `docs/compliance/README.md:86-87`；必录时长 `docs/handoff/reviews/README.md:109`；视频验收纪律 `docs/handoff/AGENT_LESSONS.md:60` |
| E3 | 【实机】与【渲染/桌面】严格分区；桌面浏览器/Compose 离屏渲染/Blender/合成状态只能称「桌面逻辑验证通过」；禁止复用旧 head 图片（以 git blob 哈希溯源） | 每张图/视频标注来源 commit 与构建 SHA；评审抽查 blob 哈希 | `docs/handoff/AGENT_LESSONS.md:76-77`；分区规则 `docs/handoff/reviews/README.md:108`；旧图冒充实证 netsight-B6（`docs/handoff/reviews/README.md:31`）、kit-B1（`docs/handoff/reviews/kit-1.md:20-25`） |
| E4 | 必录流程按 app 裁剪：安装与首跑（含零电脑路径真实步骤）、权限授予与拒绝恢复、配对全链路（深链/扫码/手输 + 确认门 + 指纹）、每个头条功能、PICO 输入（手柄 Y/B Back、眼动+捏合、gaze hover）、中文默认与切换、明暗主题、断网/失败/取消、安全验证（跨站 CORS 拒绝、LAN/Tailscale/环回）、fps/p95/内存 | 分镜清单即 `docs/handoff/reviews/README.md:109`；采集前先抓一帧查方向/分辨率/黑帧/隐私（空间录屏原始帧可能倒置，`docs/handoff/AGENT_LESSONS.md:78`） | 同左 |
| E5 | 证据入库而非只留临时目录：落点 `docs/device-evidence/<pr号>-<head短sha>/`（各应用仓）或 kit `docs/qa/`；大型媒体走 PR 附件/Release assets，原始 QA 媒体默认不入公开 git；manifest 与链接/哈希由幂等脚本重建校验 | 证据不得只留在 `/tmp` 或 Downloads（易失，WK6） | 落点规范 `docs/handoff/reviews/README.md:105,110`；媒体卫生 `docs/handoff/AGENT_LESSONS.md:83-84`；易失资产教训 `docs/handoff/GAPS_games-clones.md:421,493` |
| E6 | exact-head CI 回执：workflow 在 PR 与 head SHA 触发并回写 check；Android 栈含 testDebugUnitTest、lintDebug（0 error）、assembleDebug/Release、apksigner、zipalign、16KB；Web 含 typecheck/lint/test/build/Playwright；Go 含 vet + `test -race` + 交叉编译 | 模板见 `docs/handoff/reviews/README.md:92-101`；kit 自身 CI 见 `.github/workflows/ci.yml:14-74`（Go race、spatial-lint --strict、文档链接、零泄漏）；跨仓一键 `scripts/verify-all-repos.sh --repos <csv> --checks build,test,lint,16kb,audit`（用法 `scripts/verify-all-repos.sh:1-26`） | CI 缺口反例 kit-M8/buffin-M7/persona-M7（`docs/handoff/reviews/README.md:52`）；红门 openlark-M1（同 :53） |
| E7 | 发布签名卫生：release keystore 仅从 CI secrets/仓库外注入；断言 release 非 debuggable、签名非 debug key、R8/minify 开启、versionCode/versionName 已 bump；同一包名证书跨版本一致 | `apksigner verify --verbose --print-certs app-release.apk`；`zipalign -c -P 16 -v 4`；签名步骤 `docs/compliance/README.md:242-249,270-271` | debug 签名分发反例 neon-Z8/netsight-M7（`docs/handoff/reviews/README.md:53,76`）；四应用现状 `docs/compliance/README.md:221` |

### 2.9 L9 文档与 i18n

| 编号 | 要求 | 判据 | 来源 |
| --- | --- | --- | --- |
| D1 | 所有用户可见字符串走资源 key，默认简中；CI 跑 zh/en key parity 与 CJK 覆盖；禁止硬编码用户字符串与英文状态枚举直出 | key 集合比对脚本（可复用 HoloVoice parity 做法）；spatial-lint 可扩展硬编码扫描（建议 `docs/handoff/reviews/README.md:88`） | `docs/handoff/reviews/README.md:87`；反例 buffin-M3、openlark-M2（`docs/handoff/reviews/README.md:47`） |
| D2 | PR 描述含**等权**中文段与英文段：验收方式、真机状态、媒体索引、未测项；不得只有英文或只有中文 | PR 模板双语勾选（建议落地 `.github/pull_request_template.md`，当前 `.github/` 仅有 `workflows/ci.yml`） | M5 文案门 `docs/handoff/GAPS_ideas-ecosystem.md:164`；OA-25 `docs/handoff/GAPS_own-apps.md:386-395`；现状 5/7 PR 正文纯英文 `docs/handoff/GAPS_games-clones.md:257` |
| D3 | README/文档与 head 一致；公开能力声明对应可复现命令与实测记录；过期结论同步修订，不得新旧并存 | 文档链接 CI（`.github/workflows/ci.yml:73-74`）；评审对照 head 核对 | `docs/handoff/AGENT_LESSONS.md:70,95`；文档失真反例 netsight-M8/openlark-M1（`docs/handoff/reviews/README.md:78`） |
| D4 | 每应用入仓：动效清单、首次使用走查脚本、QA 台账（finding→修复 commit→测试→真机状态） | `docs/qa/` 或 `docs/REVIEWS/` 落盘 | `docs/handoff/GAPS_games-clones.md:265`；台账命名 QA_LEDGER `docs/handoff/GAPS_games-clones.md:421`；评审模板化 `docs/handoff/GAPS_ideas-ecosystem.md:169` |
| D5 | 许可与署名完整：第三方素材/模型/代码的许可与再分发权核查，`THIRD_PARTY_NOTICES` 随包；公开产品用原创命名，第三方 IP 不进产品名/模式名/海报 | 许可台账 + 打包内容核对 | `docs/compliance/README.md:282`；`docs/handoff/AGENT_LESSONS.md:153`；IP 扫尾教训 `docs/IP_RENAME_MAP.md:280,387` |
| D6 | 本门评审产物落盘：九镜头报告与机器可读 JSON 入 `docs/qa/haiku-eval/<日期>/<app>/<镜头>.md`（kit 仓）或各仓 `docs/qa/haiku-eval/`；不得只留在会话或 `/tmp` | 产物路径进台账 | Haiku 工厂约定 `docs/handoff/GAPS_games-clones.md:400-402` |

---

## 3. 九镜头 Haiku 评审模板

### 3.1 镜头清单（L1–L9 与第 2 节一一对应）

| 镜头 | 名称 | 核心问题（一句话） | 必查锚点（本系列已踩过的坑） |
| --- | --- | --- | --- |
| **L1** | 功能闭环与真实数据 | 核心循环在 head 同树真机上真的跑通了吗？有没有 Demo/假数据/假成功？ | P6 状态机与假成功（`docs/handoff/reviews/README.md:64-68`）；F3/F4 |
| **L2** | 稳定性与启动 | 30min soak 有无崩溃/ANR/PID 重启？冷启多快？热/电如何？ | S1–S5；Persona 三 ANR（`docs/handoff/GAPS_own-apps.md:483`） |
| **L3** | 性能与内存 | 双目帧率、帧时间 p95、PSS 趋势、模型内存红线达标吗？数据是头显的还是桌面的？ | P1–P5；Neon 桌面数据冒充风险（`docs/handoff/GAPS_games-clones.md:107-108`） |
| **L4** | 首次上手与交互基线 | 无文档能成功吗？默认中文？60dp？gaze 有反馈？Back 成栈？透明/动效可降级？ | P5（`docs/handoff/reviews/README.md:57-62`）；U1–U7 |
| **L5** | 视觉与玻璃系统 | 符合玻璃 v1（当前为 CE-001..016 临时基线）吗？有无黑边、不透明假玻璃、token 漂移？ | P7（`docs/handoff/reviews/README.md:70-72`）；V1–V6 |
| **L6** | 无障碍与舒适 | 对比度、焦点、播报、语义树、reduced-motion、晕动舒适项过吗？ | A1–A6；kit-D4 双重播报 |
| **L7** | 隐私与安全 | 监听绑定、CORS/WS、令牌/配对/深链、明文流量、日志秘密、零泄漏过吗？ | P2（`docs/handoff/reviews/README.md:36-43`）；Sec1–Sec8 |
| **L8** | 证据与可复现 | 截图/视频是 head 同树真机吗？APK 哈希、CI 回执、签名/对齐齐全吗？ | P1 证据模式（`docs/handoff/reviews/README.md:28-34`）；E1–E7 |
| **L9** | 文档与 i18n | 中文默认与 key parity、双语 PR、文档与 head 一致、许可署名、评审落盘了吗？ | P3/P8（`docs/handoff/reviews/README.md:45-48,76-78`）；D1–D6 |

镜头可按 app 形态裁剪权重但**不得删镜头**：纯 Web 应用的 L2 用浏览器/设备 WebView soak，L7 仍查其回环服务；纯本地无网络应用（如 WordSpace 目标形态）的 Sec1–Sec5 改为「确认无网络权限/无监听」的反向断言（`docs/compliance/README.md:21`）。

### 3.2 编排流程（Haiku 扇出 → 怀疑论核验 → 汇总）

1. **固定评审对象**：记录 `<app>`、仓库坐标、完整 head SHA、merge-base、PR URL、证据目录；大 diff 时 `gh pr diff` 可能 HTTP 406，改用本地 `git diff <merge-base>..<head>` 并核对文件数/增删统计（`docs/handoff/reviews/README.md:55,101`）。
2. **九镜头并行**：每个镜头一个独立 Haiku 子代理，使用 3.3 的 prompt skeleton 与 3.4 的输出 schema；每批并发按本机 CPU/内存采样动态调整，遇卡顿先降并发（资源治理约定 `docs/handoff/GAPS_games-clones.md:401-402`）。
3. **产物落盘**：每镜头写 `docs/qa/haiku-eval/<YYYY-MM-DD>/<app>/L<编号>-<镜头名>.md` 与同名 `.json`（schema 见 3.4）；失败从工作流 journal 续跑，不重跑已验收镜头。
4. **怀疑论核验**：Sonnet（或更高模型）对所有 P0/P1 与关键量化主张逐条对照 exact head 代码/原始证据复核，去幻觉、更正误报——8 份合并评审均做过这一步并记录了对原评审的更正（`docs/handoff/reviews/README.md:134`）；Haiku 结论不得直接作为合并依据（`docs/handoff/AGENT_LESSONS.md:89`）。
5. **汇总裁决**：主线程按 1.2 规则出总评（merge-gate / release-gate / fail），把 findings 灌入第 4 节台账；P0/P1 回流修复后只重跑受影响镜头 + 核验。
6. **用户签认**：比赛/对外演示版组织用户佩戴 30 分钟走查，记录确认/驳回（`docs/handoff/GAPS_games-clones.md:265,267`）。

### 3.3 单镜头 Prompt Skeleton（复制给 Haiku 子代理，替换尖括号变量）

```text
你是 PICO Space Pro 系列 XR 应用的质量评审员，只负责【L<N> <镜头名>】这一个镜头。
你是只读评审：不得修改任何文件、不得提交、不得发 PR 评论、不得操作设备写动作。

评审对象：
- 应用/仓库：<APP_NAME>（仓库坐标 <OWNER/REPO>，本地检出路径以编排器给定为准）
- PR：<PR_URL>
- 被评审 head SHA：<HEAD_SHA>（完整 40 位）
- merge-base：<MERGE_BASE>
- diff 范围：git diff <MERGE_BASE>..<HEAD_SHA>
- 证据包目录：<EVIDENCE_DIR>（截图/视频/manifest/指标 JSON；没有就如实写证据缺失）
- 本镜头阈值与检查项：<粘贴第 2 节对应编号行，如 L3 = P1-P5>
- 已知跨仓模式（用于对照，不得当作本仓事实）：<粘贴 reviews/README.md 对应 P 模式段落>

工作规则：
1. 所有代码结论必须在 <HEAD_SHA> 上核对：用 `git show <HEAD_SHA>:<path>` 或在该 head 的工作树中读文件；
   每条 finding 给 `仓库相对路径:行号`，行号以 head 版本为准。
2. 证据分级：【已核实】= 你在 head 代码/CI/证据文件/可复现命令输出中直接确认；
   【待实测】= 代码路径成立但依赖真机运行时、帧率、观感或佩戴；不得把待实测写成通过。
3. 量化阈值只引用第 2 节给定口径；你自己跑的命令必须给出完整命令与原始输出摘要；
   没有设备/没有数据时，metrics 字段填 null 并在 evidence_gaps 说明，禁止编造数字。
4. 视频/图片结论必须基于实际查看的帧（可用 ffprobe/抽帧/读图）；
   桌面渲染、浏览器截图、合成数据不得计为真机证据。
5. 输出遵守脱敏：不写序列号、非回环私网 IP、真实人名/邮箱/电话、token/密钥、个人绝对路径；
   回环地址 127.0.0.1 可作为协议常量。
6. 挑刺优先：主动找反例、失败分支、幂等/代际问题、证据与 head 不匹配；
   但每条 finding 必须能复现或给出完整调用链，禁止风格类臆测。

评分（0-10 整数，锚点见下）：
- 9-10：本镜头全部检查项有 head 同树证据且通过，最多 P2。
- 7-8：主路径通过；有 P2 或 P1 已修复待复审/有书面豁免。
- 5-6：存在 1 个未闭环 P1，或关键证据以桌面/渲染替代真机。
- 3-4：多个 P1，或关键阈值无数据。
- 0-2：存在 P0（核心闭环不成立/假数据/安全开口/证据造假）。

严重级定义：
- P0 阻断：不修复不得合并/发布（核心循环不可用、假数据进 release、未鉴权控制面可跨站利用、证据伪造、密钥泄漏）。
- P1 主要：发布前必须修复并复审，或 owner 书面豁免+issue。
- P2 次要：体验/打磨/一致性问题，进 backlog。

交付：
1. 把 Markdown 报告写到 <OUT_MD>（结构：镜头结论 / 评分与理由 / findings 列表 / 指标 / 证据缺口 / 给修复者的最小补丁方向）。
2. 把机器可读结果写到 <OUT_JSON>，schema 见下。
3. 你的最终回复只返回 JSON（与 <OUT_JSON> 同内容），不要寒暄。

JSON schema：
{
  "lens": "L<N>",
  "lens_name": "<镜头名>",
  "app": "<APP_NAME>",
  "repo": "<OWNER/REPO>",
  "head_sha": "<HEAD_SHA>",
  "reviewer_model": "haiku",
  "review_date": "<YYYY-MM-DD>",
  "score": 0,
  "verdict": "pass | conditional | fail",
  "metrics": {"<指标编号>": "<数值或null>"},
  "findings": [
    {"id": "L<N>-<序号>", "severity": "P0|P1|P2", "title": "",
     "file": "path:line", "evidence": "命令/输出/媒体路径/评审锚点",
     "verified": "已核实|待实测", "fix_suggestion": "", "regression_test": ""}
  ],
  "evidence_gaps": [],
  "cross_model_check_notes": ""
}
```

### 3.4 评分汇总与镜头间仲裁

- 九镜头分数等权平均；任一镜头 `verdict=fail` 或存在未闭环 P0，总评直接 `fail`。
- 同一根因被多镜头命中时合并为一个台账 finding（如 GlassSurface 不透明同时命中 L5 与 L9 token 契约），但保留各镜头评分影响。
- Haiku 与 Sonnet 核验结论冲突时，以 Sonnet 对照 exact head 的复核为准，并在台账记录更正（先例：`docs/handoff/reviews/README.md:134` 记录了多处对原评审说法的更正/剔除）。
- 评分趋势按 head 记录：同一 app 每轮复审保留九镜头分数，用于判断「连续两轮仍出现新 P1」时停止打补丁循环、做根因复盘并换验收者（`docs/handoff/AGENT_LESSONS.md:91`）。

---

## 4. Findings → 修复 → 复审 台账模板

每个 app/PR 维护一份台账（建议路径：各仓 `docs/qa/QA_LEDGER.md` 或 kit `docs/qa/ledger/<app>-<pr>.md`），一个 finding 一行，状态机：`open → fixed-pending-review → verified`；旁路 `waived`（owner 书面豁免）/ `wontfix`（需理由）。**缺矩阵不得写「全部处理」**（`docs/handoff/AGENT_LESSONS.md:96`）。

### 4.1 台账主表模板

| Finding ID | 镜头 | 严重级 | 问题描述（含 `file:line` 与证据） | 修复 commit | 回归测试 | 复审 head / 结论 / 复审者(模型) / 日期 | 状态 | 豁免（owner/issue） |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `<APP>-<PR>-001` | L? | P0/P1/P2 | 现象 + 触发输入 + 影响；锚点 `path:line`；证据（命令输出/媒体/manifest） | `<短SHA>`（链接 commit） | 测试名/路径 + 命令 | 复审 head `<headSHA>`；结论 verified/open/waived；复审者 `<reviewer>`；日期 `<日期>` | open / fixed-pending-review / verified / waived / wontfix | — 或 owner 书面记录链接 + issue 号 |
| … | | | | | | | | |

填写规则：

1. 修复必须附能复现原问题的回归测试（`docs/handoff/AGENT_LESSONS.md:91`）；安全类补跨域/鉴权/限流测试，性能类补采样脚本与阈值断言。
2. 修复 commit 必须在被复审 head 之后；复审针对**新的完整 head SHA**，并重新跑受影响镜头与 CI。
3. 复审者与实现者分离；关键 PR 至少一次跨模型深审（`docs/handoff/AGENT_LESSONS.md:89`）。
4. 每条 P0/P1 在 PR 描述或评审报告中有对应闭环表；GitHub 评论属外部动作，需用户授权或由编排流程统一发出（`docs/handoff/GAPS_ideas-ecosystem.md:169`）。
5. 台账与证据包 manifest、`docs/handoff/reviews/` 总报告互相链接；状态变更同日回写，避免文档与 head 漂移。

### 4.2 示例行（取自 2026-12-04 已落盘评审，仅作填法示范；当前状态以最新 head 为准）

| Finding ID | 镜头 | 严重级 | 问题描述与证据 | 修复 commit | 回归测试 | 复审 | 状态 | 豁免 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `KIT-1-M7`（示例） | L5 | P1 | `GlassSurface = Color(0xFFF1F2EF)` 为全不透明色却作为 `spatialGlassSurface` 默认填充并命名 Glass，与同文件「zero opaque slabs」注释及 CE-001 契约矛盾；`examples/spatial-compose-kotlin/app/src/main/kotlin/com/example/spacepro/tokens/SpatialTokens.kt:49,99-101`；评审 `docs/handoff/reviews/kit-1.md` M7；M10 存活 P1 记录 `docs/handoff/GAPS_games-clones.md:256`（2026-12-04 本文件编写时只读复核该行仍在） | 待填 | 待补：token alpha 单测断言 Glass* 带真实 alpha + spatial-lint 语义规则 | 待复审 | open | 无 |
| `HV-1-B1`（示例） | L7 | P0（原报告阻断 B1） | 环回控制面 CORS 恒为 `*`、回环免 token、WS 不校验 Origin；`holovoice-xr/engine/internal/api/server.go:602-613`（`:604` 设 `Access-Control-Allow-Origin: *`，2026-12-04 只读复核）；报告 `docs/handoff/reviews/holovoice-1.md` B1；跨仓归纳 `docs/handoff/reviews/README.md:16,40` | 待填（修复规格见 `docs/handoff/reviews/README.md:118`） | 待补：白名单外 Origin 拒绝、无 token 浏览器请求拒绝、WS Origin/Host 校验测试 | 待复审 | open | 无 |
| `NEON-1-B4`（示例） | L8 | P0（原报告提交闸门） | 新路线与新 3D HUD 无 head 真机证据，PR 媒体为桌面/旧构建；`docs/handoff/reviews/neon-1.md`（head `a82d811`）；模式归纳 `docs/handoff/reviews/README.md:30` | 待填：按 E2/E4 出证据包 | 不适用（证据项）：ffprobe + blob 溯源 + manifest | 待复审 | open | 设备窗口不可用时按 1.2-5 走 owner 书面豁免 + issue |

---

## 5. 证据包与命令速查

### 5.1 证据包目录结构（每个 PR 一份）

```text
docs/device-evidence/<pr号>-<head短sha>/
  manifest.json            # PR/head/base SHA、APK 文件名+SHA-256、构建类型、设备型号(脱敏)、OS 版本、日期、执行者、命令清单
  screenshots/             # 真机截图（文件名含场景+locale+head短sha），如 01-first-run-zh-<sha>.png
  video/                   # 10-30s 交互录屏 mp4 + ffprobe 输出 .txt
  metrics/                 # soak JSON、冷启 am start -W 输出、perfetto/帧时间 CSV/JSON、meminfo 采样
  logs/                    # 脱敏 logcat（FATAL/ANR/权限/网络）
  security/                # CORS/Origin 拒绝、监听绑定 lsof/ss、zero-leak 输出
  review/                  # 九镜头 md+json、Sonnet 核验记录、QA_LEDGER 快照
  RERUN.md                 # 复现步骤：构建命令、安装命令、采集命令、预期结果
```

规则与字段沿用 `docs/handoff/reviews/README.md:103-111`；manifest 与链接/哈希由幂等脚本生成并在同一工作单元重建校验（`docs/handoff/AGENT_LESSONS.md:84`）。

### 5.2 采集命令速查

| 目的 | 命令（在对应仓库根或 kit 仓根） | 来源 |
| --- | --- | --- |
| 30min soak（崩溃/ANR/PID/PSS） | `spacepro xr soak-test --package <pkg> --duration 1800 --interval 30 --json`（机器可读输出用全局 `--json`；该子命令无 `--format` flag，2026-12-04 以本仓构建 `--help` 复核） | `internal/xr/inspect_capture.go:619-757` |
| 真机空间截图 | `spacepro xr capture-shot --spatial --package <pkg> --launch --out screenshots/<name>.png` | `internal/xr/inspect_capture.go:236-262` |
| 头显视角录屏 | `spacepro xr capture-video --out video/<name>.mp4`（参数以 `spacepro xr capture-video --help` 为准） | `internal/xr/inspect_capture.go:384-397` |
| Perfetto 性能采集 | `spacepro xr perfetto ...`（子命令参数以 `--help` 为准） | `internal/xr/dev_perf_workspace.go:206-213` |
| 无障碍审计/语义查询 | `spacepro xr a11y-audit --package <pkg>`；`spacepro xr interact --mode query --package <pkg> --format json`（act/perform 用 `--mode act/perform`；位置参数不被解析，2026-12-04 `--help` 复核） | `internal/xr/inspect_capture.go:154,796-846` |
| APK 哈希与机上比对 | `spacepro system verify-apk --package <pkg> --apk app-release.apk --json`（`spacepro system verify-apk --help`）；或 `shasum -a 256 app-release.apk` | `internal/system/system.go:22`、`internal/system/verify_apk.go:60,132-179` |
| 冷启动 | `adb shell am force-stop <pkg>; adb shell am start -W -n <pkg>/<Activity>`（连测 5 次） | 口径见 `docs/handoff/GAPS_games-clones.md:257` |
| 监听绑定核查 | `lsof -a -nP -p <pid> -i`（Mac）；`adb shell ss -ltnp`（设备） | `docs/handoff/AGENT_LESSONS.md:114` |
| 视频核验 | `ffprobe -v error -show_entries format=duration,size:stream=codec_name,width,height,r_frame_rate,nb_frames <video>` | `docs/handoff/AGENT_LESSONS.md:60` |
| 签名/对齐/ABI | `apksigner verify --verbose --print-certs app-release.apk`；`zipalign -c -P 16 -v 4 app-release.apk`；`aapt2 dump badging app-release.apk \| grep native-code` | `docs/compliance/README.md:247,266,257` |
| 零泄漏审计 | `./scripts/zero-leak-audit.sh`（kit 仓）；应用仓可复制同一规则集 | `scripts/zero-leak-audit.sh`；CI `.github/workflows/ci.yml:70-71` |
| 跨仓构建/测试/lint/16KB/审计 | `./scripts/verify-all-repos.sh --repos neon-coaster-xr,holovoice-xr --checks build,test,lint,16kb,audit`（先 `--dry-run`） | `scripts/verify-all-repos.sh:1-26` |
| 空间 UI lint | `node tools/spatial-lint/cli.mjs --strict examples/`（kit CI 同款） | `.github/workflows/ci.yml:51-52`；规则 `tools/spatial-lint/src/rules.mjs` |

设备操作纪律：只读核查可并行；安装/启动/录屏等写操作排队、单一设备写入者，先查热状态与前台焦点；需要用户佩戴/授权的动作合并成一次明确请求（`docs/handoff/GAPS_games-clones.md:493`；`docs/handoff/AGENT_LESSONS.md:134-141`）。本文件编写为纯文档任务，未执行 adb；所有设备阈值的实测状态按上表标注。

### 5.3 发布包技术自检顺序

1. 构建 exact head 的 release APK（CI secrets 注入永久 keystore；不得复用 debug signingConfig，现状四应用为 debug 签名，见 `docs/compliance/README.md:221`）。
2. `apksigner verify --verbose --print-certs` 确认 v2/v3 与新证书；`zipalign -c -P 16`；`aapt2 dump badging` 确认 `arm64-v8a` 与包名。
3. 断言 `debuggable=false`、R8/minify 开启、versionCode 严格递增；扫描产物无 Demo 路由/假数据（F3）。
4. 计算 SHA-256 写入 manifest；装机后用 verify-apk 比对本地与机上 base.apk 哈希一致（E1）。
5. 跑 S1/S2/P1/P3 设备指标与 E2/E4 媒体采集；过 Sec6 零泄漏与 Sec7 许可检查。
6. 隐私政策/用户协议 URL 双网络可达、中英分区正确（Sec8）；商店素材按 V6 规格机检。

---

## 6. 与既有评审报告的衔接

### 6.1 逐 PR 报告与本门适用状态

| 交付物 | 仓库坐标 | head（前 12 位） | 合并评审计数（阻/主/次） | 报告（仓内相对链接） | 本门首要卡口 |
| --- | --- | --- | --- | --- | --- |
| kit（examples + CLI） | `Boulea7/pico-space-pro-kit` PR #1 | `564f960658df` | 1 / 8 / 38 | [handoff/reviews/kit-1.md](handoff/reviews/kit-1.md) | L8 零实机证据（B1）；L5 假玻璃 token（M7）；L1 Echo Garden 存档清零（M2） |
| GazeDrop XR | `Boulea7/gazedrop-xr` PR #1 | `2693df6aede9` | 4 / 8 / 36 | [handoff/reviews/gazedrop-1.md](handoff/reviews/gazedrop-1.md) | L7 环回 CORS 反射/token 丢弃/任意文件外发（G3）；L1 label 幂等（G2） |
| HoloVoice XR | `Boulea7/holovoice-xr` PR #1 | `4b3400c1f9f0` | 2 / 10 / 53 | [handoff/reviews/holovoice-1.md](handoff/reviews/holovoice-1.md) | L7 CORS `*`+免 token+WS（B1，锚点已复核）；L1 模型分发与零电脑首跑（B2） |
| NetSight MR | `Boulea7/netsight-mr` PR #1 | `c0b3339cde37` | 6 / 10 / 34 | [handoff/reviews/netsight-1.md](handoff/reviews/netsight-1.md) | L1 403 误判过期清配对（B1）；L7 token scopes/revoke（B2/B3）；L4 Back（B4） |
| Neon Coaster XR | `Boulea7/neon-coaster-xr` PR #1 | `a82d811bd22b` | 4 / 8 / 26 | [handoff/reviews/neon-1.md](handoff/reviews/neon-1.md) | L8 新路线/HUD 无 head 证据（B4）；L1 三条断裂（B1–B3）；L3 帧率未测 |
| OpenLark SpacePro | `nwverse/open-lark` PR #4304 | `483a1ea5a732` | 5 / 8 / 33 | [handoff/reviews/openlark-4304.md](handoff/reviews/openlark-4304.md) | L7 总线无鉴权+导航绕过同源（B1/B2）；L1 生产包假 Demo（B4）；head CI 红 |
| Persona SpacePro | `nwverse/persona` PR #21972（Draft） | `e8c195298173` | 2 / 7 / 30 | [handoff/reviews/persona-21972.md](handoff/reviews/persona-21972.md) | L8 0 checks/真机验收未发生（B1）；L7 环回方案与 owner 决策 |
| Buffin PICO client | `buffin-ai/buffin` PR #569 | `4dad1a83e157` | 2 / 10 / 28 | [handoff/reviews/buffin-569.md](handoff/reviews/buffin-569.md) | L7 深链静默配对（Z1）；L7 NSC 禁明文致真机 ws 失败（Z2） |
| WordSpace | `Boulea7/wordspace-xr` | 无 PR 评审 | — | 合规底稿 [compliance/wordspace.md](compliance/wordspace.md) | L1 核心循环尚未实现（仍是计数器 starter，目标包名 `io.github.boulea7.wordspace` 未迁移，`docs/compliance/README.md:21`）；实现前不进入 PR 门 |
| Meme Museum | `Boulea7/meme-museum-xr` | 无 PR 评审 | — | 缺口记录 `docs/handoff/GAPS_own-apps.md:347,355` | 仅有 GDD 与脚本、无代码；先做单幅名画可玩切片再套本门 |

索引与跨仓归纳以 [handoff/reviews/README.md](handoff/reviews/README.md) 为准；各报告的代码锚点、修复顺序与合并判据以对应 `*.md` 正文为准。

### 6.2 跨仓 P1–P8 模式 → 九镜头映射

| 既有模式（`docs/handoff/reviews/README.md`） | 主命中镜头 | 本门对应阈值 |
| --- | --- | --- |
| P1 真机证据缺失/不诚实（8/8） | L8（兼 L5） | E1–E5、1.2-5 |
| P2 环回伴侣通道安全边界薄弱（7/8） | L7 | Sec1–Sec5 |
| P3 中文默认与 i18n 契约不统一（7/8） | L9（兼 L4） | D1、U2 |
| P4 CI 门禁不齐、exact-head 回执缺失 | L8 | E6、1.2-6 |
| P5 PICO 交互基线各仓各写（尺寸/Back/gaze/inset） | L4（兼 L6） | U3–U5、A2–A4 |
| P6 跨端状态机/幂等/失败假成功 | L1（兼 L2） | F1、F5、S1 |
| P7 设计 token 与视觉契约漂移 | L5（兼 L9） | V1–V3 |
| P8 发布卫生、零电脑首跑、文档失真 | L9/L1/L8 | U1、E7、D3、F3 |

### 6.3 相关文档（本门的上游依据与配套）

- 评审索引与共享件建议：[handoff/reviews/README.md](handoff/reviews/README.md)（证据模板、CI 模板、环回安全基线、设计系统建议）。
- 代理工作教训（截图/视频门禁、评审签核、隐私脱敏、完成定义清单）：[handoff/AGENT_LESSONS.md](handoff/AGENT_LESSONS.md) 第 5、6、11、13 节。
- M10 九视角 DoD 与指标阈值原始计划：[handoff/GAPS_games-clones.md](handoff/GAPS_games-clones.md) 第 249–267、397–403 行。
- M5 大厂质量门与双语文案/媒体门：[handoff/GAPS_ideas-ecosystem.md](handoff/GAPS_ideas-ecosystem.md) 第 148–169 行。
- OA-24 玻璃设计系统/六视角评审/陌生用户测试、OA-25 i18n：[handoff/GAPS_own-apps.md](handoff/GAPS_own-apps.md) 第 372–395 行。
- 任务台账：[handoff/MASTER_BACKLOG.md](handoff/MASTER_BACKLOG.md) T14（玻璃系统）、T57（30min soak 矩阵）、T60（多视角评审总报告）；[BOARD.md](BOARD.md) W6/W11。
- 上架合规与 PXRC 阈值/素材规格：[compliance/README.md](compliance/README.md) 及 `compliance/<app>.md` 分册。
- 设备内存预算与离线基准：[SM8850P_OFFLINE_BENCHMARKS.md](SM8850P_OFFLINE_BENCHMARKS.md)。
- 设计调研（HIG/WhiteGlass 量化基线）：[research/claude-sweep/avp-design-porting.md](research/claude-sweep/avp-design-porting.md)。
- 官方 PXRC 功能清单（2026-12-04 抓取）：https://developer-cn.picoxr.com/document/distribute/functional-requirement-checklist-for-official-apps/

---

## 7. 落地与维护

1. **新 PR 立即套用**：PR 模板（建议新增 `.github/pull_request_template.md`）嵌入附录 A 勾选清单与九镜头评审入口；Haiku 九镜头报告随 PR 或 `docs/qa/` 归档。
2. **存量 PR 按各报告文末修复顺序收口**：kit（M2→M1、B1 证据并行）、GazeDrop（第 0 批 G2/G3/G1）、HoloVoice（阶段 1 B1）、NetSight（B1–B5）、OpenLark（阶段 0 基线 + B1/B2）、Persona（第 0 步真机闸门与 owner 决策）、Buffin（Z1 红测试 + Z2 四路径真机）、Neon（B1–B3 + 证据包）；顺序总表见 `docs/handoff/reviews/README.md:125-129`。
3. **集中设备窗口**：按 T57/T60 排一次 PICO Space Pro 真机窗口，为各 head 出证据包并采 S1/S2/P1/P3 指标；指标原始 JSON 回写第 2 节，把所有 **待实测** 阈值替换为实测分布（建议门限取实测 p95 与平台线的较严者，修订本文件并记录日期）。
4. **玻璃基准切换**：`docs/design/GLASS_DESIGN_SYSTEM.md`（T14/W11）评委收敛落地后，L5 改为引用该文件版本号，token 落入 `tools/spatial-lint` 与各仓 token 包，并先在 GazeDrop 进度卡、NetSight 配对面板试点前后对比（`docs/handoff/GAPS_own-apps.md:379`）。
5. **阈值维护**：本文件每轮设备窗口/每批 Release 后复审；阈值修改必须同时改采集命令与口径说明（`docs/handoff/AGENT_LESSONS.md:63`），旧数字不得与新结论并存。
6. **单一写入者**：跨仓共享的 CI 模板、环回安全参考实现、token/lint 规则落在 kit 仓；各应用仓的 `docs/qa/DoD-<app>.md` 实例表由各仓 owner 维护，避免并行改写共享文件。

---

## 附录 A：PR 提交前勾选清单（可直接复制进 PR 描述）

```markdown
## DoD 质量门自检（依据 docs/DOD_QUALITY_GATE.md）

- [ ] 评审 head SHA：<完整40位>；base：<SHA>；CI 在该 head 全绿（附 run 链接）
- [ ] L1 功能：核心循环已在 head 同树真机走通（证据目录：docs/device-evidence/<pr>-<sha>/）；无 Demo/假数据；失败分支有测试
- [ ] L2 稳定：30min soak 0 FATAL/0 ANR/PID 稳定（报告 JSON 路径）；冷启 5 次中位数 <3s 团队目标 / 满足 5s+10s 平台线（原始输出）
- [ ] L3 性能：核心场景双目 ≥72fps（冲 90），帧时间 p95 ≤13.9ms（90Hz 档 ≤11.1ms）；soak PSS 增长 ≤10%；模型应用 RSS 在预算内
- [ ] L4 UX：无文档首跑成功记录；默认简体中文且 zh/en key parity；主控件 ≥60dp、间距 16/24dp；gaze hover 可见；子页面 Back 成栈；reduce-transparency/reduced-motion 降级已验证；危险操作有确认
- [ ] L5 视觉：通过 spatial-lint --strict（CE-001..016/SP-ERG）；玻璃 token 有真实 alpha；无黑边；逐屏看图结论；截图为 head 真机
- [ ] L6 无障碍：对比度 ≥4.5:1；focus ring；a11y-audit；LiveRegion 单一播报；真机播报/焦点确认（未确认项列【待实测】）
- [ ] L7 安全：默认仅环回监听（附 lsof/ss 输出）；CORS 精确白名单、WS 校验 Origin/Host；token+scopes+revoke、配对码限流；深链两阶段确认；cleartext 仅环回；./scripts/zero-leak-audit.sh 通过；日志/媒体无秘密与 PII
- [ ] L8 证据：4+ 张 head 真机截图 + 头条功能 10-30s 视频（ffprobe 输出）；APK SHA-256 与 verify-apk 比对一致；签名 v2/v3、zipalign 16KB、arm64、release 非 debuggable
- [ ] L9 文档/i18n：用户字符串全 key 化；PR 含等权中文段与英文段；README 与 head 一致；动效清单/走查脚本/QA_LEDGER 已更新；THIRD_PARTY_NOTICES 齐全
- [ ] 九镜头 Haiku 评审报告 + Sonnet 核验：docs/qa/haiku-eval/<date>/<app>/（九镜头均分 __，P0 __ / P1 __ 台账链接）
- [ ] 未达标项：逐条列 waived（owner 书面接受 + issue）或 待实测（设备窗口日期 + 实验门）
```

## 附录 B：每应用 DoD 实例化表模板（`docs/qa/DoD-<app>.md`）

```markdown
# DoD-<app> 实例化指标卡（基于 docs/DOD_QUALITY_GATE.md）

- 应用/包名：<name> / <applicationId>；形态：Spatial Compose / WebXR+回环服务 / WebSpatial / 其他
- 核心循环定义（F1）：<步骤 1→2→3→结果，含成功判据>
- 必录流程分镜（E4）：<按本 app 裁剪的 8-12 段>
- 指标预算：冷启目标 __ms（实测基线 __，待实测/已校准）；帧率场景清单 <场景:目标 fps>；
  帧时间 p95 门 __ms；峰值 PSS 预算 __MB（模型应用引用 SM8850P 预算行）；soak 时长 1800s
- 网络面清单：<监听端口/绑定地址/协议/鉴权方式/数据流向；无网络权限则写反向断言>
- 权限清单与拒绝替代路径：<权限 → 功能 → 拒绝后回退>
- i18n：默认 locale 策略；key 总数 zh/en；parity 命令
- 证据落点：docs/device-evidence/<pr>-<sha>/；QA_LEDGER 路径
- 设备与版本基线：<设备型号脱敏、PICO OS/Android、WebView、核对日期>
- 豁免登记：<finding ID / 阈值 / owner / issue / 复审日期>
```
