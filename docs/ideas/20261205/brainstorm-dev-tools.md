# 开发者空间工具发散：10 个点子（brainstorm-dev-tools）

> 产出日期：2026-12-05。赛道：**dev-tools（开发者在空间里的工具）**，idea-tournament 工作流 12 泳道之一。
> 任务格式（同 `brainstorm-avp-paid`）：每个点子给出**名称、对标、核心功能 5 条、为什么 PICO 上缺、眼手输入怎么做、可复用的开源/CC0 素材、工期 S/M/L、2026-12-19 前能否 MVP**。
> 阅读对象：judge 泳道。请用 `docs/clones/RANKING.md` 的七维加权模型（D 需求 0.20 / G 空位 0.20 / F 平台可行性 0.20 / E 12-19 交付把握 0.15 / X 差异化 0.10 / L 许可清洁 0.10 / P 声誉变现 0.05）打分、去重、合并。
> 事实口径：对标产品的价格、许可、活跃度引用仓内 2026-12-04 调研 `docs/research/claude-sweep/agent-xr.md`（16 个深读来源 + GitHub/iTunes/HN API 复核，来源表在该文末尾）与 2026-12-05 对 GitHub License API 的抽查（本文第 12 节附结果）。本文是内部选题文档，对标名称仅作分析性引用；10 个自家名称都是原创工作代号，进入商店文案前须过 `docs/IP_RENAME_MAP.md` 的商标口径清理。

---

## 0. 出发点：这批点子服务的真实工作流

本批点子不是泛泛的「把开发者工具搬进 VR」，而是对着一个具体的高强度用户画像设计：

- 用户是 Claude Code / Codex 等 CLI Agent 的重度使用者，日常以 **git worktree 扇出**并行推进大量任务（本次 idea-tournament 本身就是 12 个并行泳道 + 独立 worktree 的扇出结构），同时维护多个开源仓库与一个 Go CLI 套件 `spacepro`。
- 用户有**三屏需求且已在 Space Pro 上实测**：Mac Studio 经 PICO 互联扩展坞，USB-C 档下 macOS 枚举到三块 3840×2160@90 的 `PICO Streaming Display`（10 Gb/s 链路）；HDMI 档只有一块 4K30 物理屏加两块虚拟屏；三屏逐屏呈现帧率、1–2 秒停顿定位仍在复测（完整现场记录见 `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`）。
- 矩阵里已有相邻能力，本批点子必须与其分工而不是重复：
  - **SpatialTerm（空间终端）**：已有 16 章 SPEC（`docs/clones/spatialterm-SPEC.md`），覆盖 PTY/SSH、Android-Terminal-Emulator（Apache-2.0）vendoring、jsch（BSD）、键盘主力 + 眼手管窗；商店侧还有 Termux 封装的「空间术语」。**本批不提案第二个终端。**
  - **NetSight MR**：局域网多协议设备/网络拓扑雷达与服务器面板（Codex 来源在途），管「网络与设备」，不管「应用日志与开发流程」。
  - **Persona / Buffin / OpenLark 的 PICO 客户端**：已有跨机 Agent 会话编排、任务审批、diff 阅读、独立终端窗与加密隧道，但形态是平面工作台；缺同屏空间状态墙与对「手动启动会话」的自动发现（详见 `docs/research/claude-sweep/agent-xr.md` 差距分析）。
  - **GazeDrop XR**：眼手互传文件与上下文胶囊；**HoloVoice XR**：离线语音字幕/STT 栈；**mac-extend 泳道**：通用虚拟显示器传输、延迟、色彩、键鼠共享。
- 调研得到的第一性判断（agent-xr 结论 1、4 与开发者五 Agent 监看实践）：**XR 编程的核心需求不是在头显里敲代码，而是多会话/多流水线的态势感知、快速审批/叫停与 diff 把关**；代码与 Agent 进程留在 Mac/主机，头显做「空间墙面 + 眼手审批 + 语音通道」，物理键盘/外接键盘仍是文本主力。
- 平台基线：PICO Space Pro（B3110 / SM8850P / Android 16 / PICO OS 6.3，Spatial SDK 6.3.4，Kotlin Spatial Compose），Shared Space 多窗共存，`Subwindow`/`AttachmentPanel`/Cloud Crystal 设计系统，TrackingPack 提供眼动与 26 关节手部，热区目标 ≥60dp，HyperSense 触觉与空间音频可用。

因此 10 个点子排成三组：**四面开发信息墙**（评审、Git 图谱、日志、API）、**两张编排台**（Agent 舰队、CI 轨道、三屏座舱、Worktree 舰队——实为 4 个）、**两个工具件**（数据库台、工具箱）。每个都给出 12-19 可演示的切片，其中 6 个切片为 S/S-M 级、链路在本机已验证。

## 1. 总览自评表

| # | 工作代号 | 品类 | 一句话 | 总工期 | 12-19 MVP 切片 | 主要复用/联动 |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | `reviewwall` 评审墙 | 代码评审 | 多仓 PR 队列的空间评审墙，注视批注、捏合批准 | M | 只读 PR 列表 + diff + 评论 | `gh`（MIT）、ReviewWall diff 组件被 2/6 复用 |
| 2 | `gitgalaxy` Git 星图 | Git 可视化 | 分支 DAG 的 2.5D 星图与跨仓提交星座 | M | 单仓 graph + 提交卡 + diff | 原生 git 桥、tree-sitter（MIT） |
| 3 | `logriver` 日志河 | 日志/监控 | 多源日志流成河，异常高亮、空间方位告警 | M | 3 源实时 tail + 过滤高亮 | `spacepro` SSH/脱敏管线、CC0 提示音 |
| 4 | `apilab` 接口台 | API 调试 | 空间请求台 + JSON 响应树 + SSE/WS 流视图 | S–M | 单请求 + JSON 树 + cURL 导入 + SSE | OkHttp/Ktor（Apache）、Bruno（MIT）格式参考 |
| 5 | `agentdeck` Agent 舰队看板 | AI Agent 看板 | 本机全部 Agent 会话的空间状态墙 + 眼手审批 + 语音 | M | 真实只读发现 + 三假会话 DEMO + 一个审批 | `spacepro agent bridge`（新）、HoloVoice、Persona/Buffin |
| 6 | `ciorbit` 流水线轨道 | CI 仪表盘 | 跨仓 Actions/GitLab 流水线轨道墙，失败优先 | S–M | 只读 run 墙 + 失败日志 | `gh run`（MIT）、LogRiver 日志组件 |
| 7 | `devcockpit` 开发座舱 | 多屏编排 | 三屏开发阵型档案 + 原生面板调度 + 三屏质检入口 | M | 3 套布局档案 + 手动摆窗保存 | PICO 互联三屏实测方法、`spacepro mac display-check` |
| 8 | `worktreefleet` 工作树舰队 | Worktree 编排 | 多 worktree/多仓/多 Agent 的空间舰队台 | S–M | 只读舰队列表 + 收工清单 | 原生 `git worktree`、Orca CLI、Agent Deck |
| 9 | `datadeck` 数据台 | 数据库工具 | 连接舰队 + 空间 ER 图 + 查询网格与安全写确认 | M | SQLite/一个 Postgres 查询 + 基础 ER | PostgreSQL JDBC（BSD）、主机桥接 |
| 10 | `devtoolbox` 开发者工具箱 | 效率工具集 | JSON/JWT/正则/cron 等十件离线工具的多瓦片台 | S | 10 工具 + 多瓦片壳 + 中英 | DevToys（MIT）清单参考、库内 OFL/ISC/MIT 资产 |

---

## 2. 点子详述

### 点子 1｜评审墙 ReviewWall（`reviewwall`）

**一句话**：把分散在 GitHub/GitLab 里的待审 PR 变成一面可走进去的空间评审墙，评审动作以眼手为主、键盘输入批注。

- **对标**：GitHub Pull Request 评审界面与 `gh pr review`（`cli/cli`，MIT，2026-12-05 API 核验 47,495 stars）、GitLab Merge Request、Graphite、GitButler、CodeRabbit 类 AI 评审；XR 侧没有原生 PR 评审产品——JarVS（visionOS，App Store ID 6759111444，美国 $8.99/中国区 ¥58，2026-03-09 上架，v1.5，仓内 agent-xr 已复核）只在 VSCode 窗口里看 diff，Buffin PICO 客户端的 diff 阅读服务于 Agent 会话而非人类 PR 队列。
- **核心功能（5 条）**：
  1. **评审队列瓦片墙**：经 Mac 上已登录的 `gh` 与 GitLab API 拉取「等我评审 / 我发起 / 我关注」的 PR，每个 PR 一张玻璃瓦片：仓库与标题、CI 状态灯、改动文件数与增删统计、未解决评论数、等待时长；按「待我审 / CI 失败 / 有新评论」三分区。
  2. **三栏评审窗**：点开 PR 开三个空间窗——文件树（可按目录折叠、显示增删标记）、diff 视图（按 hunk 分页、大文件虚拟滚动、增删用冷绿/冷红低饱和语义色，遵守纯白液态玻璃视觉，不用近黑底）、评论线程（含行内评论与回复）。
  3. **空间批注**：注视某行或某个 hunk 停留约 300ms 高亮锚点，捏合把批注便签钉在对应代码行旁；批注输入用物理蓝牙键盘 + 系统中文 IME（长文本主力），也可按住说话经 HoloVoice 转写为可编辑草稿；便签可捏合拖动、可解决/重开。
  4. **眼手评审动作闭环**：窗底固定 ≥60dp 的「批准 / 请求修改 / 评论」大按钮，凝视聚焦 + 捏合触发；「批准合并」类高风险动作要求凝视确认环 + 二次捏合；写回经 `gh pr review`/API 完成，默认只读模式，写操作需在配对时显式授权并留本地审计日志。
  5. **事件驱动提醒**：新评论、CI 转红、PR 被更新时，对应瓦片边缘呼吸光 + HyperSense 轻触觉 + 可选空间提示音（声音方位来自瓦片位置）；与点子 6 CI Orbit 共享同一套流水线事件。
- **为什么 PICO 上缺**：桌面评审是浏览器/IDE 里的高频碎片动作，三屏工作流中 PR 页面长期占一块屏且窗口小；Quest/Vision Pro/PICO 商店没有把「评审队列 + 行内批注 + 审批」做成空间一等体验的应用；现有 XR 编程产品的范式是「写代码」，不是「审别人的代码」，而用户的五 Agent 监看实践恰恰证明危险 diff 的人工把关是空间监控的第一价值（agent-xr §2.1 的「AI deleted my tests」事故）。
- **眼手输入怎么做**：无手柄也能完成全流程——眼动（`EyeTrackingProvider`，运行时权限可选；不授权时退化为头部射线 + 捏合，交互等价）定位代码行与按钮；注视停留做悬停/锚定，捏合做选择与拖拽；所有可点热区 ≥60dp，代码行提供放大代理；手柄射线与物理键盘全程等价通道；审批双确认防误触；每个动作有触觉与视觉双反馈。
- **可复用的开源/CC0 素材**：`cli/cli`（MIT）作为 Mac 桥接调用的官方 CLI；OkHttp 4（Apache-2.0）/Ktor（Apache-2.0）+ kotlinx.serialization（Apache-2.0）做 API；diff 解析优先自研轻量 hunk 模型，或引入 `java-diff-utils`（Apache-2.0，引入前核验版本）；图标用本机素材库 `fonts-icons/icons/` 的 Lucide（ISC，2,494 枚）/Phosphor（MIT，9,072 枚）/Material Symbols（Apache-2.0，23,670 枚）；代码字体 JetBrains Mono（SIL OFL）、中文 Noto Sans SC（OFL）；提示音取素材库 `audio/freesound/` 的 CC0「温和提示/赛博 UI」主题；无 3D 模型需求。
- **工期**：**M**。只读切片（列表 + diff + 评论 + DEMO 仓）约 10–15 人日（2–3 周）；完整批注写回、多 provider、行内锚定与审计约 4–6 周。
- **12-19 前能否 MVP**：**能，交只读评审切片**（真实 `gh` 数据 + 公开仓库演示 + 演示模式），写回审批列赛后；切片本身已能支撑参赛演示与「眼手批注」核心卖点。
- **联动与边界**：diff 组件同时供点子 2/5/6 复用；批注可一键打包为「Agent 上下文胶囊」经 GazeDrop 通道发给本机 Agent 会话（「按这条评论修」）；不做代码托管、不做 AI 自动评审（可作为二期把 CodeRabbit 类输出作为一个评论源）。
- **主要风险**：GitHub API 限流与企业版/GitLab 认证差异；万行 diff 的滚动性能；写操作安全边界（头显发评审 = 以用户身份写公开仓库）。

### 点子 2｜Git 星图 GitGalaxy（`gitgalaxy`）

**一句话**：把一个仓库甚至一组 worktree 的分支拓扑画成可漫游的空间星图，提交是节点、分支是轨道、合并是弧线。

- **对标**：GitKraken、Sourcetree、Tower、VSCode Git Graph 扩展；TUI 参照 `jesseduffield/lazygit`（MIT，84,311 stars，2026-12-05 核验）的图谱与按键模型；只读解析可参照 `go-git/go-git`（Apache-2.0，7,871 stars）；XR 空间 Git 图谱在公开渠道未见成品。
- **核心功能（5 条）**：
  1. **分支河流图**：对 `git log --graph --all --date-order` 的 DAG 做分层布局，主干是中央冷白光带，分支是分出/汇入的轨道，提交是节点，merge commit 是跨轨弧线；默认 2.5D 面板（可倾斜、有深度但不眩晕），可切 Full Space 漫游。
  2. **跨仓星座墙**：把配置的多个仓库/worktree 的近期提交聚成一面星图，每仓一个星区、颜色按仓库分组（学 JarVS 的仓库颜色编码），节点颜色区分分支与作者；一眼看出哪些仓昨晚有提交、哪些分支落后主干。
  3. **提交详情卡**：注视节点 300ms 弹出卡片：完整 message、作者、时间、改动文件与 stat；再开一层是该提交 diff（直接复用 ReviewWall 的 diff 视图组件）。
  4. **空间分支操作**：凝视分支节点弹出径向菜单（checkout / merge / rebase / 新建 worktree / 推送），普通操作捏合确认后由 Mac 桥接执行；reset、force-push、删除分支等危险操作使用冷红警示样式 + 确认环 + 二次捏合；应用默认只读，写操作分级授权。
  5. **时间回放轴**：空间底部时间轴，捏合拖动按时间回放分支演进（节点随时间出现、合并弧生长）；与点子 8 Worktree Fleet 联动，点「在此分支开 worktree」直接跳舰队台开树。
- **为什么 PICO 上缺**：桌面 Git 图形工具都是单仓二维树，多仓对比要开多个窗口；没有产品把「分支拓扑 + 多 worktree + 时间演进」做成空间图。用户的 `_wt/kit` 式多 worktree 扇出（同一仓库十几个分支工作树并存）让跨仓拓扑成为真实日常，而这正是二维工具的盲区。
- **眼手输入怎么做**：注视节点停留展开详情（带进度环，避免误触）；捏合抓取平移星图、双手捏合缩放（手部追踪）；径向菜单用凝视方向选择 + 捏合确认；小节点提供 ≥60dp 的凝视放大代理；搜索/分支名输入走物理键盘与大键栏；头部射线 + 手柄等价。
- **可复用的开源/CC0 素材**：Git 数据走本机原生 `git` CLI（桥接层解析，避免 JGit 的 EPL 许可——GitHub API 对 `eclipse-jgit/jgit` 返回 NOASSERTION）；`go-git`（Apache-2.0）仅作只读解析备选；`tree-sitter/tree-sitter`（MIT，27,715 stars）用于二期代码结构标注；图标与 JetBrains Mono/Noto Sans SC 同前；Full Space 星图的环境反射可用 Poly Haven CC0 HDRI（如 `polyhaven/hdri/` 的夜景/摄影棚套装），节点/轨道以程序几何为主，趣味皮肤可用 Kenney `city-kit-*`（CC0）把仓库映射为街区；音效取 CC0 UI 音。
- **工期**：**M**。单仓 2.5D 图谱 + 提交卡 + diff 切片 S–M（2–3 周）；跨仓星座、Full Space 漫游、写操作 M–L（5–8 周）。
- **12-19 前能否 MVP**：**能（切片）**：单仓 graph、提交详情、diff 查看、搜索定位；跨仓与写操作列二期。用 `pico-space-pro-kit` 自身仓库做演示数据最有说服力。
- **联动与边界**：与 Worktree Fleet（点子 8）是「拓扑视图 / 工作台视图」一对；diff 复用 ReviewWall；不替代 lazygit 式键盘操作，复杂 rebase 仍引导到 SpatialTerm/物理终端。
- **主要风险**：万级提交仓库的布局与渲染性能（需分层聚合 + 虚拟化）；3D 漫游眩晕（默认 2.5D）；DAG 布局算法在复杂 merge 下的可读性。

### 点子 3｜日志河 LogRiver（`logriver`）

**一句话**：把本机、局域网主机、构建与 Agent 的实时日志汇成多条空间河流，异常行自动发光，出错的声音从对应面板方向传来。

- **对标**：Grafana + Loki（AGPL-3.0，只作对标不引代码）、Elastic/Kibana（Elastic License）、Datadog、`lnav`、`stern`、`docker logs -f`、`journalctl -f`；仓内 NetSight 管网络设备拓扑（已存在），本点子管**应用/构建/测试/Agent 日志流**；开发者五 Agent 工作流中「旁屏放日志」靠 Immersed 虚拟屏拼凑（agent-xr §2.1）。
- **核心功能（5 条）**：
  1. **多源日志河**：桥接 Mac/局域网主机的 `tail -F`、`docker logs -f`、`journalctl -f`、CI 构建日志、Claude Code/Codex 会话事件（JSONL 与 hook 事件）；每个源一条独立空间面板，新行按时间从上游流入，ANSI 真彩与级别语义化（ERROR 低饱和冷红、WARN 琥珀、INFO 冷白、DEBUG 灰）。
  2. **弧形监控墙模式**：大窗/Full Space 把 4–9 条河铺成弧形墙，适合长跑构建、 soak 测试、多 Agent 并行时用余光扫；当前注视的行高亮并暂停滚动。
  3. **过滤与保存视图**：级别芯片、正则、服务/会话标签组合过滤；过滤条件可存为空间标签瓦片；内置「只看工具失败 / 只看 ERROR / 只看某个 worktree」等预设。
  4. **异常下钻与投递**：点错误行展开前后 N 行与堆栈；一键把片段（经脱敏）发给 ReviewWall 批注或 Agent Deck 选中会话请求诊断——只投递上下文，不自动执行修复。
  5. **轻量指标带与告警**：每条河顶部一条自绘 sparkline（日志计数派生的错误率/吞吐/构建进度）；越阈值触发面板边缘光 + 触觉 + 空间音频方位提示；告警事件与 CI Orbit 共享。
- **为什么 PICO 上缺**：PICO/Quest 上没有开发者日志/可观测性应用；已有「监控大屏」选题多面向家庭服务器（NetSight 偏网络、homelab 泳道偏 Home Assistant/摄像头墙），没有面向开发过程与 AI Agent 事件流的空间 tail；日志是典型的「长时间常驻、低频交互、异常时强注意」场景，正是空间常驻面板相对桌面窗口的优势。
- **眼手输入怎么做**：注视日志行即锚定/暂停；捏合拖动回看历史（时间轴）；凝视过滤芯片切换；大屏模式用眼动扫读、当前行随注视高亮；正则输入用物理键盘；新异常的空间音频按面板方位播放（哪条河出错，声音在哪个方向），配合触觉；手柄射线等价。
- **可复用的开源/CC0 素材**：桥接层复用 `spacepro` 现有 Go CLI 的 SSH/隧道与 redact 脱敏管线（日志中的 IP/令牌按 `scripts/zero-leak-audit.sh` 同规则脱敏后才允许上屏/截图）；图表用 Compose Canvas 自绘 sparkline（如需图表库可选 Vico，Apache-2.0，引入前核验）；终端 ANSI 解析可参考 xterm.js（MIT）的解析思路；图标/字体同前；提示音用素材库 CC0 赛博 UI/温和提示音；河流粒子为自研 shader，不需要外部 3D 资产。
- **工期**：**M**。单/三源 tail + 级别过滤 + 错误高亮切片 S（1–2 周）；多源弧形墙、正则、指标带、下钻投递 M（4–6 周）。
- **12-19 前能否 MVP**：**能**：3 个源（本地文件 + 一个 SSH 源 + 一个演示日志生成器）、实时流、级别过滤、错误高亮、暂停回看；真机后台保活沿用 SpatialTerm SPEC 已验证的 phantom-fix/Doze 白名单路径。
- **联动与边界**：与 CI Orbit 共用构建日志组件；与 Agent Deck 共用事件总线；不做重型时序数据库/告警平台（那是 Grafana 域），定位是「空间日志前台」。
- **主要风险**：Android 后台长连被冻结；高吞吐日志的列表性能与中文/宽字符对齐；开放空间音频告警的误扰（需免打扰时段与音量策略）。

### 点子 4｜接口台 ApiLab（`apilab`）

**一句话**：PICO 上的 Bruno/Postman——请求构建、JSON 响应树、SSE/WebSocket 流都在空间窗里完成，眼手填表、键盘输入。

- **对标**：Postman（商业）、Bruno（MIT，48,732 stars，离线集合、纯文本格式，2026-12-05 核验）、Insomnia（Apache-2.0）、HTTPie、curl；XR 平台无同类；SSE/WS 调试与本仓规划的 `spacepro agent bridge` 事件协议直接同构。
- **核心功能（5 条）**：
  1. **请求构建分区大面板**：方法、URL、Query、Header、Body 分窗或分区；环境变量（本地/测试/生产）一键切换；集合树管理请求，支持粘贴 cURL 导入与 Bruno 集合格式只读导入（不依赖其代码）。
  2. **响应空间视图**：状态码/耗时/响应大小徽章 + 响应头 + 时序瀑布（连接/TTFB/下载）；Body 为 JSON 折叠树，凝视节点展开/折叠，字段路径可复制；大响应分页与搜索。
  3. **流式协议一等公民**：SSE 与 WebSocket 响应渲染为实时事件时间线（类型着色、暂停、过滤、按事件计数），可直接用来调试 Agent bridge 的 SSE 端点与 MCP 事件流；这是桌面工具里体验一般、空间时间线更适合的差异化点。
  4. **眼手填表与密钥安全**：输入框凝视聚焦后弹出大键栏并唤起系统 IME（中文可输入）；常用 Header/鉴权方案存为凝视可选芯片；Token 类值默认掩码，优先存主机侧环境变量或 Android Keystore 加密，不写入普通日志与截图。
  5. **对比与断言**：两个响应并排 diff（复用 ReviewWall diff 组件的文本对比）；内置状态码/JSON 路径断言与简易测试结果面板；请求可一键发给 LogRiver 做联调日志关联。
- **为什么 PICO 上缺**：API 调试是开发者每日工具，但 XR 上零供给；三屏工作流里 Postman 通常占一整块桌面屏，而头显内可以把「请求台 + 响应树 + 流事件」拆成三个常驻空间窗，边调边看；对本项目自身的 bridge/MCP 开发，它还是 dogfooding 工具。
- **眼手输入怎么做**：表单控件全部 ≥60dp；凝视输入框聚焦、捏合定位光标；JSON 树凝视展开；发送按钮凝视 + 捏合防误发；物理键盘 + 中文 IME 承担文本；发送成功/失败有触觉与音效；手柄射线等价。
- **可复用的开源/CC0 素材**：OkHttp 4（Apache-2.0）/Ktor Client（Apache-2.0）+ kotlinx.serialization（Apache-2.0）；Bruno（MIT）仅参考集合模型与交互，若复用其格式解析代码须保留 LICENSE/NOTICE；Room/DataStore（Apache-2.0）存历史；图标/字体/CC0 音效同前。
- **工期**：**S–M**。单请求 + 历史 + JSON 树 + cURL 导入切片 S（1–2 周）；集合导入、SSE/WS、断言与对比 M（3–5 周）。
- **12-19 前能否 MVP**：**能**：手动构造请求、环境变量、JSON 树、历史、cURL 导入、一个 SSE 流视图；用公开测试 API 与本机 `spacepro mcp serve` 做演示。
- **联动与边界**：可作为 `spacepro` 生态的官方空间调试器（含 MCP 端点调试预设）；不做团队云协作与云端密钥库（坚持本地优先）。
- **主要风险**：自签证书/cleartext 流量的 Android 网络策略与用户告知；大 JSON 渲染；头显内中文 IME 与物理键盘切换体验需真机调。

### 点子 5｜Agent 舰队看板 Agent Deck（`agentdeck`）——旗舰候选

**一句话**：自动发现 Mac 上所有 Claude Code/Codex/OpenCode 会话，在空间里组成一面状态舰队墙，「需要你」的会话主动发光发声，眼手即可审批。

- **对标**：JarVS（空间 VSCode + 每 worktree 一 Agent 窗，¥58 买断，商业验证付费意愿）；Multiplex（Apache-2.0，SSH/tmux/herdr 舰队瓦片墙，原生识别 Claude Code/Codex 等并解析待审批/完成状态）；Desklings（MIT，每会话一个空间机器人，hook→loopback daemon→TLS-PSK WS→Bonjour→Vision Pro 全链路开源，状态→动画映射完整，CC0 机器人/家具资产）；Vibeview（MIT，读 `~/.claude/**/*.jsonl` 出 SSE 看板，证明无侵入发现可行）；AgentWire（Apache-2.0，浏览器舰队舱 + 语音）；DashVox（免费 iOS，语音遥控 Mac 上 Agent）；用户实践 Typia 作者五 Agent 一视场监看 3–4 小时。仓内 `docs/research/claude-sweep/agent-xr.md` 已完成 49 个来源复核并给出 `spacepro agent bridge` 架构，本点子是其产品化候选，不重复调研。
- **核心功能（5 条）**：
  1. **零配置舰队发现**：Mac 侧 `spacepro agent discover --json` 统一发现全部编程 Agent 会话——增量读 `~/.claude/projects/**/*.jsonl`（参照 Vibeview 数据模型）、扫描 Claude 进程环境变量映射会话（参照 Persona 已验证机制）、读 `~/.codex/sessions` 与 Codex app-server、枚举 tmux/herdr 会话并 `capture-pane` 取首屏、聚合 hook 事件缓存；输出运行时、cwd/项目、启动方式（客户端/手动终端）、状态（idle/thinking/tool/running/waiting/done/failed）、最近事件与成本摘要。
  2. **空间状态墙 + Needs-You 强提示**：头显一会话一瓦片/一空间窗，状态色与动画语言采用 Desklings 映射（思考蓝、执行蓝灯打字、委派时子节点环绕、等待橙灯站起挥手、完成绿灯、失败红灯）；`waiting`（权限请求/提问）会话在 Shared Space 边缘生成凝视可达的橙色审批 ornament + 提示音 + 触觉，汇总角标显示等待最久的会话；Full Space 可选节点剧场（二期）。
  3. **眼手审批与叫停**：凝视审批项展开「允许 / 拒绝 / 总是允许」大按钮，优先用 Claude Code `PermissionRequest` hook 的 decision 代答，其次 tmux send-keys；危险命令（删除/推送/密钥相关）要求眼动凝视确认环 + 捏合二次确认；全局「中断」按钮对应 Esc/Stop；**头显发键等于在 Mac 上执行代码**，链路用一次性配对码/PSK + TLS（参照 Desklings TLS-PSK、Buffin 证书固定隧道），默认只读、写操作审计。
  4. **浮动终端与 diff 侧栏**：点开瓦片是可缩放终端窗（bridge 推 `capture-pane` 帧或 xterm.js SSE 帧，xterm.js MIT），旁挂改动文件与 diff（复用 ReviewWall 组件）；需要完整接管时深链拉起 SpatialTerm（同一 shell 单接管者语义，Buffin 已有 Take over 实现可参考）。
  5. **语音通道**：按住说话 → HoloVoice 离线 STT（sherpa-onnx/Parakeet 路线，中英）→ 转写气泡可编辑可撤回 → 选择目标会话经 bridge 投递（Dictare OpenVIP 式免焦点 SSE 语义）；语音命令路由到具体瓦片（「三号会话跑测试」「批准第一个权限」）；Agent 回复默认语音摘要 + 关键 diff 文本，TTS 逐词高亮；说话可打断 TTS/回合；本地识别优先，云端 STT 显式开关。
- **为什么 PICO 上缺**：截至 2026-12-04 公开渠道无 PICO 上的 JarVS/Multiplex/Desklings 类产品；Immersed v2.42 虽已列 Space Pro 兼容，但只是通用虚拟屏、无 Agent 语义且手势不能直接操作虚拟窗；Persona/Buffin 的 PICO 客户端已有会话/审批/diff/终端，但仍是平面工作台，缺同屏空间态势墙、对终端手动会话的自动发现与眼手+语音审批；PICO 官方 `pico-cli`/`PICO-Intelligent-Plugins` 面向「用 Agent 开发 PICO 应用」，本产品面向「在 PICO 里监看任意本机 Agent」，互补不冲突。
- **眼手输入怎么做**：这是 10 个点子中眼手权重最高的旗舰：凝视瓦片聚焦/展开、凝视橙色审批 + 捏合批准、眼动在多瓦片间切换焦点以减少头部转动（Typia 靠转头扫视五屏，眼动可显著降疲劳）；捏合排布窗口与缩放；语音、眼手、物理键盘三通道等价，全程可不碰手柄。
- **可复用的开源/CC0 素材**：架构与交互参考 Desklings（MIT）、Vibeview（MIT）、Multiplex（Apache-2.0，Swift 代码不能用于 Kotlin 但状态模型可复刻）、AgentWire（Apache-2.0）；xterm.js（MIT，21,403 stars）；图标/字体同前；Full Space 剧场用素材库 Quaternius CC0 机器人/角色包与 Kenney CC0 家具包（具体包名以 `pico-asset-library` manifest 为准，Desklings 用的是 Quaternius RobotExpressive 同类资源）；状态音效用 CC0 提示音；STT/TTS 复用 HoloVoice 离线栈；bridge 落在本仓 Go CLI（新增 `internal/agentbridge` 与 `spacepro agent` 命令组 + MCP 工具，只读/写开关沿用 `spacepro mcp serve` 体系）。
- **工期**：**M**（bridge S–M 约 1–2 周；头显状态墙 M 约 2–4 周；语音/剧场/原生版 L）。先出 WebSpatial/打包 WebView 版（Buffin 已验证 APK + WebMessage 桥模式）。
- **12-19 前能否 MVP**：**能交参赛演示切片**：状态墙 + 三假会话 DEMO 模式（参照 Desklings `DESKLINGS_DEMO=1`，比赛视频与截图用）+ 对真实 `~/.claude` 会话的只读发现 + 一个审批闭环；完整多终端、语音、剧场列赛后，冲 2027-02-01 Devpost 与 Vibe Lab。
- **联动与边界**：是整个 dev-tools 矩阵的事件与配对底座（点子 1/3/6 都可挂它的 bridge）；不重写 Agent 运行时，与 Persona/Buffin 是「空间视图层 + 发现源」关系，可作为独立应用也可并入其 Spatial 客户端；OpenLark 通道做三端 Needs-You 通知（写入遵循授权与 dry-run 规则）。
- **主要风险**：WebSpatial 长连/xterm 性能与后台保活需真机验证；macOS 本地网络权限影响 Bonjour（Desklings 引用 Apple TN3179）；幂等安装 hook 对用户 `settings.json` 的改动必须备份可回滚；语音模型在 SM8850P 上的中英词错率与延迟待测。

### 点子 6｜CI Orbit 流水线轨道台（`ciorbit`）

**一句话**：把跨仓库的 CI 流水线画成一条条轨道，run 是列车、stage 是站点，失败的列车自动开到最前面。

- **对标**：GitHub Actions 网页、GitLab CI、Buildkite、CircleCI、Vercel 部署面板；CLI 参照 `cli/cli` 的 `gh run`（MIT）与 `nektos/act`（MIT，本地跑 Actions）；大屏形态参照 `sembsa/claude-code-race`（MIT，hook 事件驱动的办公室大屏）；XR 无同类。
- **核心功能（5 条）**：
  1. **跨仓轨道墙**：桥接 `gh run list` 与 GitLab API，把每个仓库最近的 workflow/pipeline 渲染为一条轨道；run 为沿轨道移动的节点，stage/job 为站点；状态语义色：成功低饱和冷绿、失败冷红、运行中流动光、取消灰、等待中琥珀。
  2. **失败优先队列**：失败 run 自动上浮到空间最前并显示计数徽章；凝视失败 job 展开日志尾部与测试摘要（解析 JUnit XML/测试输出中的失败用例），日志组件复用 LogRiver。
  3. **空间操作**：凝视「重跑 / 仅重跑失败任务 / 取消」大按钮 + 捏合确认，经 `gh run rerun`/API 写回；`workflow_dispatch` 的参数用大面板表单（物理键盘输入）。
  4. **部署终点站**：把 deployment/发布（GitHub Deployments、Vercel 类 API、自建发布脚本）作为轨道终点站点，显示环境与状态；可一键带环境信息跳 ApiLab 发冒烟请求。
  5. **值班大屏与分享**：同一 bridge 输出 Web 大屏视图，可在头显 Full Space 弧形墙或任意浏览器/展台屏幕打开；失败事件触发触觉 + 空间音；可生成「今日红流水线」摘要卡片（经 GazeDrop/OpenLark 分享，写入通道需授权）。
- **为什么 PICO 上缺**：CI 仪表盘全是网页，多仓切换与「哪个红了」的余光监控没有空间化产品；用户自身工作流有大量并行 CI（本仓 scripts 下多平台、多 shard 的 CI 测试日志在接管目录里可见），CI 状态是开发者每天最高频的注意力事件之一；PICO 商店与 SideQuest 均无此类工具。
- **眼手输入怎么做**：凝视轨道节点看详情卡；捏合缩放/平移轨道墙；失败 ornament 凝视直达日志；重跑/取消双确认；表单键盘输入；手柄与头部射线等价；大屏模式支持眼动扫读各轨道状态色。
- **可复用的开源/CC0 素材**：`gh`（MIT）作为已登录桥接；GitHub/GitLab REST 客户端用 OkHttp/Ktor（Apache）；JUnit 解析用自研或 `stax`/XML 标准库；图标/字体/CC0 音效同前；轨道趣味皮肤可用素材库 Kenney `train-kit`（CC0，103 GLB）或 `coaster-kit`（CC0）做比赛演示彩蛋，默认保持专业玻璃轨道视觉，避免玩具感。
- **工期**：**S–M**。只读轨道墙 + 失败日志切片 S（1–2 周，`gh` 链路本机已验证）；写操作、GitLab、部署视图、Web 大屏 M（3–5 周）。
- **12-19 前能否 MVP**：**能，确定性最高的条目之一**：只读多仓 run 墙 + 失败日志 + 演示数据；重跑写操作可作为切片内可选（默认关）。
- **联动与边界**：日志复用 LogRiver；事件进 Agent Deck 墙（CI 失败可作为一个 Agent 会话的诊断任务来源）；不做 CI 引擎本身。
- **主要风险**：API 限流与轮询耗电（先 60s 轮询 + 可见时加速）；私有仓 token 管理（留在 Mac 侧）；多 provider 适配工作量。

### 点子 7｜DevCockpit 三屏开发座舱（`devcockpit`）

**一句话**：在 PICO 互联三块 4K90 虚拟屏之上，加一层「为开发工作流预排」的空间布局档案与原生面板调度。

**边界声明**：通用虚拟显示器的传输、编码、延迟、色彩、键鼠共享与多屏枚举归 **mac-extend 泳道**（读 `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`、`docs/DOCK_AND_DISPLAY_GUIDE.md`）；本点子只做开发者阵型的**布局语义、面板编排与质检入口**，不重做串流。

- **对标**：Immersed（VR 多屏办公，仓内 MATURE_APPS_CATALOG 记录 v2.42.0 已列 PICO Space Pro 兼容，免费档 3 屏、Pro 最多 5 屏高分辨率，但无开发语义、虚拟窗不能用 Vision Pro 手势直接操作）；Overay Desk（最多 6 屏、宽高/曲率/距离细调，靠手工排布）；JarVS 的「No tabs, no splitting, just arrange them in space」与每 worktree 一窗；PICO 互联官方最多三块模拟屏（实测 USB-C 档三块 4K90 枚举成功，申请第四块返回 -1，头显内无选择已分配桌面的入口）；macOS 窗口管理工具 Rectangle/yabai 类。
- **核心功能（5 条）**：
  1. **三套开发阵型档案**：「三屏编码阵」（左：Mac 串流主屏跑编辑器/终端；中：Agent Deck 状态墙；右：ReviewWall/CI Orbit/LogRiver 轮换）、「评审阵」（ReviewWall 主窗 + diff + 评论）、「值班监控阵」（LogRiver + CI Orbit 弧形墙 + Agent Deck 等待角标）；每套定义原生面板的锚点、尺寸、曲率、透明度与数据源深链。
  2. **一键布场**：头显内选档案后，原生空间面板按档案开窗定位；Mac 侧 `spacepro dev layout` 子命令经 macOS 辅助功能/AppleScript 把指定窗口分配到三块 `PICO Streaming Display`（配合 `spacepro mac display-check --json` 的显示器清单），让串流桌面与头显原生面板互补、不重叠。
  3. **凝视摆窗与档案保存**：捏合拖拽面板、凝视落点显示对齐预览（吸附到网格/其他窗边缘）；布局可命名保存为 JSON 档案，支持导出/导入与 Git 同步（布局即代码）。
  4. **注意力自动编排**：订阅 Agent/CI/评审事件，把「需要你」的面板（待审批、失败流水线、新 PR 评论）自动移到中央近距位并提高不透明度，其余面板退后降透明度；事件处理完恢复阵型。
  5. **三屏质检集成**：阵型内提供逐屏动态计数卡入口（复用 `examples/display-cadence/index.html` 的编号帧方法）与 `spacepro mac display-check` 指标；遇到 1–2 秒停顿时一键标记时间点、收集三屏计数画面与诊断命令输出，打包成给 PICO 客服的复现证据（直接回应用户已提交的四条反馈中的第 3、4 条）。
- **为什么 PICO 上缺**：PICO 互联解决了「有三块屏」，但没有「开发者该怎么摆、哪些工具用原生面板、哪些走串流」的编排层；Immersed/Overay 解决摆虚拟屏，却不懂 PR/CI/Agent 事件语义；用户实测的三屏分配上限、无桌面选择入口、秒级停顿定位难都是未被任何产品覆盖的具体痛点。
- **眼手输入怎么做**：选档案用凝视大按钮 + 捏合；摆窗全程捏合拖拽 + 凝视吸附预览；档案命名用物理键盘；自动编排的强提示面板可凝视直达；所有操作有触觉确认；手柄等价。
- **可复用的开源/CC0 素材**：`spacepro mac display-check` 与 `examples/display-cadence` 为本仓自有 MIT 资产；布局档案为自研 JSON；图标/字体同前；布局示意用原创程序图形，无重资产；Mac 窗口管理优先用系统 Accessibility API（用户授权），不依赖需关 SIP 的第三方 tiling WM。
- **工期**：**M**。原生面板布局档案 + 手动摆窗/保存切片 S–M（2–3 周）；Mac 自动排窗、事件编排、质检打包 M–L（5–8 周）。
- **12-19 前能否 MVP**：**能（切片）**：3 套静态档案 + 原生面板开窗 + 手动拖拽保存 + 三屏测试卡入口与标记；Mac 自动分配窗口列二期（需辅助功能授权与真机三屏联调）。
- **联动与边界**：是点子 1/3/5/6/8 的「空间舞台」；与 mac-extend 泳道共享三屏实测结论但不碰传输层；不做远程桌面协议。
- **主要风险**：macOS 辅助功能权限与系统版本差异；PICO 互联逐屏呈现指标不公开导致自动质检只能侧证；虚拟屏坐标与窗口跨屏行为需真机反复校准。

### 点子 8｜工作树舰队 Worktree Fleet（`worktreefleet`）

**一句话**：把机器上所有 git worktree 与并行任务变成一支空间舰队，每个工作树一张状态瓦片，扇出、开树、收工检查都在空间里完成。

- **对标**：JarVS（核心隐喻「Each worktree appears as its own project」，每 worktree 一个独立 VSCode 窗与 Agent，颜色编码、空间排布）；GitButler（现代 worktree/虚拟分支工作流）；`git worktree` 原生工具；本机已在用的 Orca（worktree + 终端 + Agent 会话管理，有 CLI）；tmux 会话管理器；XR 侧无。
- **核心功能（5 条）**：
  1. **舰队发现**：扫描配置的开发根目录（如个人 Developer 目录与 `_wt` 式 worktree 集合），列出全部 worktree/仓库：分支、dirty 文件数、领先/落后、最近提交时间、关联的终端/Orca/Agent 会话；本地 UI 可显示路径，截图/商店素材自动脱敏。
  2. **一工作树一空间节点**：每棵树一张可持久化瓦片/窗，按仓库分组配色；瓦片聚合分支状态、未提交改动、该树内运行的 Agent 状态（接 Agent Deck 发现）与 CI 状态（接 CI Orbit）。
  3. **空间开树与收树**：凝视「新建 worktree」→ 键盘输入分支名与基线 → 桥接执行 `git worktree add`（或调 Orca CLI）→ 自动开空间窗并可选启动终端/Agent；移除走 `git worktree remove`（禁止 `rm -rf` 式删除，未提交改动时强提示）。
  4. **扇出任务拓扑**：把一个大任务拆成 N 个并行 worktree 时，空间显示父任务到子树的连线与各自状态（进行中/待审/完成/失败），与本次 idea-tournament 的扇出结构同构，可直接用于比赛演示「一个人指挥 12 个并行泳道」。
  5. **收工清单**：一键汇总各 worktree 的 diff 统计、未提交、未推送、CI 红/绿，生成 Markdown 交接清单（沿用仓内 handoff 文档文化），可复制或经 GazeDrop/OpenLark 发出。
- **为什么 PICO 上缺**：worktree 是高级开发者并行工作的核心机制，但工具链（git 命令、IDE、Orca）都是平面的；没有产品把「多 worktree × 多 Agent × 多屏」做成空间舰队。这是用户本人工作方式中最独特、最可演示的场景，也是「真实开发者工作流」比赛叙事里差异化最强的一条。
- **眼手输入怎么做**：凝视瓦片展开聚合卡；捏合排布舰队与拓扑连线；开树表单的分支名用物理键盘；删除/收树双确认；眼动在密集瓦片间切换；手柄等价。
- **可复用的开源/CC0 素材**：原生 git（桥接）；Orca CLI（本机已有，按其接口只读/调用）；图标/字体同前；演示皮肤可用 Kenney `city-kit-commercial`/`building-kit`（CC0）把 worktree 映射为街区建筑（每仓一栋楼），默认抽象节点风；CC0 音效。
- **工期**：**S–M**。只读发现 + 状态聚合 + 收工清单切片 S（1–2 周）；开树写操作、扇出拓扑、Orca 深度集成 M（3–5 周）。
- **12-19 前能否 MVP**：**能**：只读舰队列表（直接扫本机 `_wt` 与各仓库）+ 状态 + 收工清单 + DEMO 扇出数据；开树写操作可做切片但依赖 Mac 真机联调。
- **联动与边界**：与 GitGalaxy 互为拓扑/列表视图；为 Agent Deck 提供「按 worktree 分组」的会话维度；为 DevCockpit 提供开窗目标；不替代 Orca 的终端/会话管理，做其空间视图层。
- **主要风险**：公开素材中的路径/仓库名隐私（脱敏管线）；扫描大量目录的性能与权限；Orca CLI 接口随版本变化。

### 点子 9｜数据台 DataDeck（`datadeck`）

**一句话**：空间里的数据库工作台——连接舰队、可漫游的 ER 图、带安全确认的查询网格。

- **对标**：TablePlus（商业）、DBeaver（Apache-2.0，功能广度参照）、DataGrip（商业）、pgAdmin（PostgreSQL 开源）、RedisInsight（许可为 SSPL/商业源，仅对标）；XR 无数据库工具；用户有家庭实验室与多台 Mac mini，可合理假设局域网内有 PostgreSQL/Redis/SQLite 等服务（homelab 泳道可复用其服务清单）。
- **核心功能（5 条）**：
  1. **连接舰队**：管理 SQLite 本地文件、PostgreSQL/MySQL/Redis 等连接（局域网或 SSH 隧道），连接卡片显示类型、版本、延迟与只读/读写模式；凭据留在 Mac 桥接侧或 Android Keystore，头显不存明文。
  2. **空间 ER 图**：schema 的表/集合渲染为空间节点，外键/引用为连线；捏合旋转缩放、双手缩放；凝视表节点显示列、类型、主键与行数；可按 schema 分区、保存布局。
  3. **查询台**：SQL/Redis 命令编辑器（JetBrains Mono 语法高亮）+ 结果网格（虚拟滚动、凝视列头排序/调宽）+ 简单结果图表（柱状/折线，自绘或 Vico Apache-2.0）。
  4. **历史与收藏**：查询历史按连接分组、可全文搜；常用查询存为空间卡片；慢查询标注耗时。
  5. **写操作安全闸**：UPDATE/DELETE/DDL 一律先出「影响预览」（预估行数、事务说明），生产连接默认只读并以冷色标识；写执行需凝视确认环 + 捏合二次确认；所有写操作本地审计。
- **为什么 PICO 上缺**：数据库工具全是桌面二维，ER 图在小窗口里要反复拖拽缩放；空间大图 + 表节点漫游是明确的空间价值；PICO 上零供给；与 homelab 泳道的 Home Assistant/NAS/摄像头面板互补——那些是服务状态面板，DataDeck 是开发者查询与建模工具。
- **眼手输入怎么做**：ER 图眼手漫游（凝视表高亮关联线、捏合抓图）；结果网格凝视列头排序；查询编辑以物理键盘为主 + 大键栏；执行/写确认大按钮双确认；触觉反馈；手柄等价。
- **可复用的开源/CC0 素材**：DBeaver（Apache-2.0）仅作功能参照；PostgreSQL JDBC 驱动为 BSD-2-Clause（若头显直连）；更稳妥是 Mac 桥接用各原生 CLI/驱动；kotlinx.serialization、Compose（Apache）；图标/字体/CC0 音效同前；ER 视觉程序生成。
- **工期**：**M**。SQLite + 一个 Postgres 连接的只读查询 + 网格 + 基础 ER 切片 S–M（2–3 周）；Redis、SSH 隧道、图表、写确认 M–L（5–8 周）。
- **12-19 前能否 MVP**：**能（切片）**：SQLite（头显本地或桥接）+ 一个演示 Postgres（本机 Docker/ Mac mini）查询、结果网格、基础 ER 图；写操作默认不开放。
- **联动与边界**：连接发现可复用 NetSight 的局域网服务探测能力（只读）；查询结果可送 ApiLab 做 API 联调；不做 BI 报表平台。
- **主要风险**：JDBC 驱动体积/许可与 Android 网络策略；大结果集内存；写操作误触安全；数据库种类适配面。

### 点子 10｜开发者工具箱 DevToolbox（`devtoolbox`）

**一句话**：JSON、JWT、正则、cron、哈希、时间戳等十件高频小工具组成的离线空间多瓦片台，S 级工期、零后端、零权限风险。

- **对标**：DevToys（MIT，32,359 stars，Windows 开发者工具集，工具清单与完成度参照）、it-tools（GPL-3.0，41,430 stars——**许可传染性，只看功能不拷代码**，2026-12-05 核验）、CyberChef（Apache-2.0）、Raycast 扩展；XR 平台无原生工具箱。
- **核心功能（5 条）**：
  1. **十件起步工具**：JSON 格式化/校验（错误定位到行列）、JWT 解码（头部/载荷/过期时间）、正则测试（匹配高亮、分组表、替换预览）、Base64/URL/Hex 编解码、哈希（MD5/SHA-1/256/512）、cron 解析（未来 5 次执行时间）、时间戳↔日期、颜色格式转换、UUID 生成、文本 diff；每件工具一张独立瓦片，输入即输出。
  2. **多瓦片并排**：一次铺开 4–6 张工具瓦片（典型调试组合：JWT 解码 + Base64 + 时间戳 + JSON），瓦片可固定、收起、保存布局；这是相对单页网页工具的空间增量。
  3. **全离线与隐私**：所有计算在头显端完成，不申请网络权限；JWT/Token 等敏感输入不出设备；空状态（请输入）、错误态（非法 JSON/正则）有明确文案与定位，首次进入有 30 秒引导。
  4. **眼手大控件**：开关、下拉、复制、清空均 ≥60dp；正则匹配结果可凝视逐组高亮；复制到系统剪贴板有触觉 + 视觉确认，并可经 GazeDrop/LocalSend 送到 Mac。
  5. **可扩展与 Agent 化**：工具以统一模块接口注册，预留 `spacepro` MCP 工具入口（让 Claude Code/Codex 也能调用同一套转换逻辑）；二期支持用户自定义脚本工具与工具包分享。
- **为什么 PICO 上缺**：开发者小工具是成熟品类但没有 XR 原生版；在头显里调 API/看日志时频繁需要这些换算，切回 Mac 会打断沉浸；它还是 12-19 窗口内最稳的参赛快作品与整个 dev-tools 矩阵的引流入口。
- **眼手输入怎么做**：每个输入框凝视聚焦 + 物理键盘/大键栏；所有操作大按钮捏合；结果区凝视选择/高亮；全程不需要手柄；中文界面优先、术语保留英文原词。
- **可复用的开源/CC0 素材**：工具函数全部自研（`java.security` 哈希、kotlinx.serialization JSON、Kotlin Regex），不引入 GPL 的 it-tools 代码；DevToys（MIT）若参考其代码须保留 LICENSE/NOTICE，优先只参照工具清单；图标用 Lucide/Phosphor/Tabler（MIT）；字体 JetBrains Mono + Noto Sans SC（OFL）；音效 CC0。
- **工期**：**S**。10 工具 + 多瓦片壳 + 中英双语 + 空/错/引导态 + 触觉动效，约 1–2 周。
- **12-19 前能否 MVP**：**能，且余量充足**；建议作为 dev-tools 赛道第一个落地、第一个上 Vibe Lab/商店的作品，用完成度（动效、反馈、空错态、引导、CREDITS）拉开与「玩具感」同类的差距。
- **联动与边界**：与 ApiLab/LogRiver 共享「把选中片段送到工具」的深链；不做在线服务、不做账号。
- **主要风险**：功能被认为太轻——靠空间多瓦片编排、商店级打磨与 MCP/Agent 联动建立差异；正则引擎与桌面端的语义差异需测试用例覆盖。

---

## 3. 给 judge 的排序与去重提示

1. **12-19 确定性梯队（建议优先给 SPEC）**：`devtoolbox`（S，零依赖）、`ciorbit`（S–M，`gh` 链路本机已登录验证）、`reviewwall` 只读切片（M 壳 + S 切片）、`logriver` 切片（S）、`apilab` 切片（S–M）、`worktreefleet` 只读（S–M）。这六个的共同特点是核心链路在 Mac 侧已有现成 CLI/API 与仓内桥接经验，头显端是标准 Spatial Compose 面板，F/E/L 三维高分。
2. **旗舰叙事候选**：`agentdeck` 与仓内 `docs/research/claude-sweep/agent-xr.md` 点子 1 同源，调研深度与外部对标最扎实（JarVS/Multiplex/Desklings/Vibeview/AgentWire 五源互证），且直接吃 PICO Space Program 的 Agentic Workflow 叙事与 Vibe Lab 通道；12-19 以 DEMO + 只读发现切片参赛是现实路径，完整产品排 2027-02-01 Devpost。
3. **空间差异化最强但工期偏 M**：`gitgalaxy`、`devcockpit`、`datadeck`——三者的「空间不可替代性」分别在拓扑漫游、布局编排、ER 大图，适合做第二波 SPEC。
4. **建议的底座先行项**：`spacepro agent discover` + 通用配对/加密隧道（agent-xr 点子 2，S 级）是 agentdeck/reviewwall/ciorbit/logriver/worktreefleet 的共享依赖；若 tournament 只选 8 份 SPEC，建议至少把「桥接协议 + 一个头显墙」合并成一份 `agentdeck-SPEC`，其余应用以「桥接子命令 + 面板」的薄客户端形态各自立规格。
5. **跨泳道去重边界**：
   - `agentdeck` ↔ ai-native 泳道的 Agent 工作台选题、Persona/Buffin 已有 PICO 客户端：本文件主张「独立空间舰队墙 + 共享 bridge」，judge 合并时应保留空间状态墙/眼手审批这一差异化内核，避免与 Persona/Buffin 平面客户端重复立项。
   - `devcockpit` ↔ mac-extend 泳道：前者是开发布局编排，后者是显示传输/虚拟屏技术；若 mac-extend 产出「Space Desk」类通用虚拟屏产品，devcockpit 应作为其开发者阵型包或上层预设。
   - `logriver` ↔ homelab 泳道与 NetSight：日志/应用流 vs 网络/设备状态；可共享面板壳与告警层。
   - `worktreefleet` ↔ productivity 泳道的多设备联动、creator 泳道的拍摄工具：不重叠。
   - 全部 10 个点子均不重复已发布/在建的 19 个应用（wordspace、cloudbreath、gaze-repel、lamp-letters、meme-museum、focusspace、tracespace、spatialfiles、tracing-table、photospace、fitcounter、spatialpuzzle、musicspace、openstereo、slidespace、laser-party、spatialterm 等）与 HoloVoice/NetSight/GazeDrop/Persona/OpenLark/Buffin 的既有能力。
6. **统一合规口径**：所有产品名为本文件原创代号，上架前过 `docs/IP_RENAME_MAP.md`；公开文档与商店素材不含本机绝对路径、真实姓名、IP、序列号、令牌；素材只用素材库已登记许可（CC0/MIT/ISC/Apache/OFL）并在 CREDITS 留痕；眼手为默认一等输入，手柄/键盘为等价或增强通道；视觉统一纯白液态玻璃 + 中文优先 + ≥60dp 热区 + 触觉/空间音频反馈 + 完整空错态与首次引导。

## 4. 关键依据与许可抽查

- 仓内文档（相对仓库根）：`docs/clones/RANKING.md`（七维模型与既有评分）、`docs/clones/spatialterm-SPEC.md`（终端边界与安全/保活经验）、`docs/research/claude-sweep/agent-xr.md`（XR Agent/终端/语音/状态可视化谱系与 49 个来源）、`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`（三屏实测）、`docs/DOCK_AND_DISPLAY_GUIDE.md`、`docs/handoff/MATURE_APPS_CATALOG.md`（Immersed/Termux/空间术语等成熟应用台账）、`docs/IP_RENAME_MAP.md`（商标口径）、`docs/CONTESTS_AND_AWARDS.md`（赛程）。
- 外部对标事实以 agent-xr 来源表为准（JarVS App Store `6759111444`、Multiplex App Store `6790074057` 与 `multiplex-term/Multiplex`、`mthomas100/desklings`、`driangle/vibeview`、`AgentWire`、`sembsa/claude-code-race`、DashVox App Store `6762529006` 等）。
- 2026-12-05 通过 GitHub API 抽查的可复用件许可（spdx_id / stars 为当日快照）：

| 仓库 | 许可 | stars | 本批用途 |
| --- | --- | --- | --- |
| `cli/cli` | MIT | 47,495 | ReviewWall/CI Orbit/Worktree Fleet 的桥接 CLI |
| `usebruno/bruno` | MIT | 48,732 | ApiLab 集合格式与交互参考 |
| `DevToys-app/DevToys` | MIT | 32,359 | DevToolbox 工具清单/交互参考 |
| `CorentinTh/it-tools` | GPL-3.0 | 41,430 | 仅功能对标，禁止拷码 |
| `jesseduffield/lazygit` | MIT | 84,311 | GitGalaxy 图谱/按键模型参考 |
| `jesseduffield/lazydocker` | MIT | 53,557 | 二期容器视图参考 |
| `derailed/k9s` | Apache-2.0 | 35,187 | 二期资源浏览交互参考 |
| `tree-sitter/tree-sitter` | MIT | 27,715 | GitGalaxy 二期代码结构 |
| `go-git/go-git` | Apache-2.0 | 7,871 | Git 只读解析备选 |
| `eclipse-jgit/jgit` | NOASSERTION（EPL 系） | 442 | 不引入，改用原生 git CLI |
| `xtermjs/xterm.js` | MIT | 21,403 | Agent Deck 终端帧渲染 |
| `driangle/vibeview` | MIT | 4 | Agent 会话看板数据模型参考 |

- 本机素材库 `pico-asset-library`（CATALOG.md 已逐包登记许可）：图标四套（Lucide ISC / Phosphor MIT / Tabler MIT / Material Symbols Apache-2.0，共 47,659 SVG）；字体六族（Inter、JetBrains Mono、Noto Sans SC、Noto Serif SC、Orbitron、Rajdhani，均 SIL OFL）；Kenney 31 包与 Quaternius 24 包全部 CC0（含 train-kit、coaster-kit、city-kit-*、building-kit、cyberpunk-game-kit 等）；Poly Haven HDRI/PBR/模型与 ambientCG 材质全部 CC0；audio 目录 218 条记录中 175 个 CC0 文件（含赛博 UI、温和提示主题）。使用时按 CATALOG 与各包 LICENSE_NOTES 在应用 CREDITS 中留署名（CC0 无法律义务，仍建议致谢）。
- 未验证项（交 judge/后续 SPEC 阶段核实）：各对标产品在 2026-12-05 的最新价格与版本；Vibe Lab 是否接受开发者工具类与审核规则（以 `developer.picoxr.com` 与官方赛程页为准）；WebSpatial 运行时的 SSE/WS/xterm 真机性能；PICO 互联三屏逐屏呈现指标；HoloVoice 离线 STT 在 SM8850P 上的实测词错率与延迟。本文为选题发散文档，未做真机验证。
