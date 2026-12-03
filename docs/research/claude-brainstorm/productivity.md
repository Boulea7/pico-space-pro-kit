# 生产力与办公领域头脑风暴：Mac/Windows 虚拟多屏、空间里的 AI 编程 Agent 协作、会议与文档、专注工作的 PICO Space Pro 机会清单

> 领域：**生产力与办公 —— Mac/Windows 虚拟多屏与逐窗空间矩阵、在空间里与 AI 编程 Agent 协作（Workflow 原子编排 / PR 评审 / 写操作授权 / 会话随行）、会议与文档（白板 / 论文答辩 / 纪要 / 无障碍）、专注与隐私**
> 目标设备：**PICO Space Pro（B3110 / Qualcomm SM8850P / PICO OS 6 / Android 16；计算单元 + 眼镜分体；眼手交互为主，手柄与腰带配件）**
> 成文日期：2026-12-04
> 资料边界：仅基于公开仓库（`Boulea7/pico-space-pro-kit`、`Boulea7/gazedrop-xr`、`Boulea7/holovoice-xr`、`Boulea7/netsight-mr`、`Boulea7/neon-coaster-xr`）、本仓库 `docs/` 公开文档、PICO 官方公开开发者文档、Apple / Microsoft / Google 公开机制与开源项目公开资料；不含任何个人信息、内网地址、设备别名、序列号或凭据。文中多机一律以「多台 Mac / Windows 主机」泛指，个人 Workflow 运行面以「本机编排器与 NDJSON 日志」泛指。
> 评分来源：生产力与办公领域原始候选经合并去重为 25 个成案（Top 10 融合簇 + 其余 15 候选）；Top 10 融合簇自身合计吸收 53 个原始点子（最大簇合并 12 个），由 14 类角色（独立游戏开发者、PICO 系统工程师、B 站科技区头部 UP 主、主播/虚拟主播、安全研究员、开源项目维护者、音乐人、智能家居发烧友、VR 健身爱好者、应用商店编辑、大赛评委、产品经理、程序员、硬核极客）加权评审后的融合排序。本卷与同目录 `cross-device.md`（跨设备生态卷）、`iot-hack.md`（IoT  hack 卷）共用同一套设备事实与协议契约，簇编号为本卷内部编号。

---

## 0. 领域洞察：生产力的下一站不是更大的屏幕，而是「人监督 Agent 舰队」的空间工位

生产力是本次 brainstorm 中与用户日常实践咬合最紧的领域：Top 10 里有 6 个直接围绕 AI 编程 Agent 的编排、评审、授权与会话随行，最大的两个融合簇分别吸收了 12 个和 9 个原始点子。密度高的原因很直接——**2026 年的办公与编程桌面，工作主体已经从「人操作窗口」变成「人监督一队 Agent 和几十个窗口」**。一条真实的工作方法正在成型：Workflow 要合理拆分、原子化，及时多开、拉高并行度，让小迭代利滚利；而人的新职责是定拆分、看状态、读异常、做授权、审结果、做交接。这套新工作流目前仍然挤在 2D 终端、日志文件和聊天窗口里，PICO Space Pro 的空间化价值不是把窗口放大，而是把「编排、监督、审批、评审、交接」变成可走入、可扫视、可捏合的空间操作。

这个领域有四个结构性摩擦，也是本卷机会的四条主线：

1. **屏幕是碎的、有硬上限的。** 官方 PICO 互联把每台 Mac/Windows 投为最多 3 块 4K90 虚拟屏，本仓库 `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` 有现场记录：三块已分配后再申请第四块，SDK 创建约两秒后返回 **−1**，且已分配屏存在选不中、逐屏呈现指标不可见的问题。但重度生产力的真实需求是 10–20 个窗口——终端、PR、飞书、PDF、表格、DAW——每个窗口都是独立工作上下文。官方三屏是「高刷主屏」的好底座，却不是空间多屏的终局；逐窗口捕获（macOS ScreenCaptureKit 的 `SCWindow` 过滤、Windows Graphics Capture）可以正面绕开屏数封顶。
2. **Agent 舰队是不可见、不可控的。** Workflow 脚本、NDJSON 运行日志（如 `journal.jsonl`）、git worktree、进程与 token 成本散在多台主机上；多个 Claude Code / Codex / Persona / Buffin 会话并行，每个都有写权限。人需要一个「舰队指挥台」：DAG 状态、日志、diff、成本、依赖边实时可见，失败节点一眼定位，断点续跑 / fork / 重跑一个捏合完成；而所有写、推、删动作必须有统一的人在回路授权。
3. **国民办公软件没有 VR 版，但 PICO 是一台有 ADB 全权的 Android 16。** 钉钉、企业微信、WPS、报销/OA、微信和大量只有安卓版的内网系统，是中文职场人每天的高频面。免签名侧载 + 四层无线桥 + split APK/16KB 预检 + 294 项 App Functions + Accessibility / uiautomator 能力，可以把这些 App 托管为可凝视、捏合、锚定的空间窗，并让 Agent 读 UI 树与截图替人点按填表——提交前停在人工审批环。这是覆盖面最大、最容易剪成爆款的一条线。
4. **会议、文档、白板、答辩是物理世界的协作。** 真实白板、打印论文、会议桌、答辩委员都在房间里；OpenXR 深度（Sony IMX611 dToF / Plane Tracking）、彩色相机、端侧 NPU（SpatialML SecureMR / readback 张量回读）、离线 ASR/TTS（HoloVoice 的 sherpa-onnx 引擎）与 WorldAnchor，可以把物理板面矫正、矢量化、钉回原墙，并把远程同事、AI 委员和会议纪要接进同一空间层，最终落库到飞书文档/任务。

PICO Space Pro 恰好持有这四条线所需的全部已核验牌：

- **开放的原始眼动 + 量产验证的眼手交互**：`XR_EXT_eye_gaze_interaction` + `XR_PICO_eye_tracking` + Spatial SDK `EyeTrackingProvider` 提供高帧率注视射线，配合 26 关节手追踪与捏合；GazeDrop 已在量产代码中跑通「眼射线与世界标记求交 + 稳定驻留 + 捏合确认」，这是本卷所有「看一眼、捏一下」交互的现成地基。
- **全权 Android 16 与四层无线桥**：USB / 无线 ADB（`127.0.0.1:15555`）、`spacepro-sshd :2222`（支持 `ssh -R`）、无中心 WireGuard 回环 `tailcat`、Android 16 无线调试 mDNS；`spacepro offline sideload` 支持单包与 split APK 并做 16 KB ELF 预检；`system phantom-fix` 解除 Android 16 常驻进程上限。
- **屏幕与媒体管线**：`spacepro cast flv-start` 的 4K HTTP-FLV（`:3342`）、`xr capture-shot/capture-video`、`xr scene-inspect`、`xr a11y-audit`、`xr interact`、`xr soak-test`、`tools/spatial-lint`（CE/SP 系列约 30 条规则 + 16KB + 包规范）；官坞 DP/HDMI/全功能 USB-C 视频硬入；端侧 MediaCodec 硬解。
- **现成的 Agent 优先控制面与伴侣服务**：`spacepro` 静态 Go CLI + 64 项 MCP 工具（36 项只读）、读写分级、`--dry-run`/`--confirm`、统一信封与退出码契约、默认脱敏；GazeDrop `:9499`（凝视投递、`.agctx.json` Context Capsule、X25519 四符文同意门）、HoloVoice `:9488`（离线 ASR/双语字幕）、NetSight `:9477`；`offline tunnel --profile persona|buffin|openlark|...` 已把 Persona/Buffin/OpenLark 生态接入反向隧道；端侧 Qwen2.5-3B Q4 安全 RSS 约 2.3–2.8 GB，满血模型经 USB-C 反向隧道调 Mac 侧 Ollama/MLX。

**因此本卷的机会排序遵循三条判据**：

- **协议复用度决定赛期生死**：Top 10 全部能挂靠 `spacepro` MCP/CLI 契约或三个伴侣服务的既有协议；c1/c9/c23 共用 Workflow 事件与 `.agctx` 交接，c6/c7 共用标定与布局 manifest，c2 是所有写动作的统一门禁。3 天内做出「30 分钟无崩溃完整闭环」的把握最大。
- **第一帧奇观 + 30 秒可懂闭环决定传播**：三维装配线上红节点看一眼日志就断点续跑、视线落到哪块屏光标就跃迁到哪、幽灵手替你填钉钉报销单停在金色审批环、真实白板被矫正矢量化且远程浏览器里的红问号实时出现——都是一眼看懂、捏合即改、改完回验的演示。
- **信任与合规决定能否长期存在**：Agent 写操作一律「白名单 + 分级确认 + 短 TTL 令牌 + 只增审计 + 执行后回验」；发送/支付/删除/验证码/人脸/滑块转人工；企业材料与私有代码不出核准边界；演示环境用测试账号与模拟数据。

一个贯穿性判断：**SwarmOrchestra（c1）是本卷旗舰**——它把「Workflow 拆小、及时多开、拉高并行、断点续跑、利滚利」的方法论直接做成可走入的三维装配线，且数据面、交接面、授权面全部现成，本人日常价值与大赛记忆点双高；**WindowNebula（c6）是受众最广的屏幕底座**，AirPointer（c7）是它的眼控输入模块，二者与跨设备卷的「窗舰队 · 眼神 KVM」簇同源互补、协议共用；**GazeSign（c2）是全卷的信任底座**，被 c1/c3/c4/c6/c8 复用；**GhostHand（c3）是中文办公覆盖面最大的爆款**；**ForgeLoop（c4）是 AI+XR 自举叙事的乘数工具链**——它本身就可以用本仓库每天在用的「Agent 自研 → 无线装机 → 截图/场景树/无障碍树自检 → gh PR 附验收视频」链路生产本卷的其他点子；**GazeReview（c9）、BeltAgent（c23）、Defense Arena（c22）、Living Whiteboard（c15）** 分别覆盖 PR 评审、分体随行、教育答辩与白板会议四条纵深线。

---

## 1. 评分方法

每个点子按三个维度各打 0–10 分，**总分 = 三项之和（满分 30）**：

| 维度 | 含义 |
| :--- | :--- |
| **wow（奇观/传播）** | 第一帧视觉冲击、短视频可信度、跨圈传播力、评委记忆点 |
| **feasible（3 天可行性）** | 对现有公开仓库栈的复用度、API/SDK 成熟度、硬件依赖、真机验证状态 |
| **value（用户/生态价值）** | 真实人群频次与痛点强度、比赛创新分、开源生态杠杆、付费/上架前景 |

下文 Top 10 按总分降序；同分按融合评审的「现有栈复用度 + 3 天闭环确定性」排序（c2 与 c23 同为 23.5，c2 的审批契约可被全卷复用、接入点更硬，列前）。每个点子给出评分明细、卖点、用户、眼手体验流程、技术方案、1–3 天 MVP、惊艳点、风险对策与挂靠/新仓建议。

---

## 2. Top 10 点子详案

### Top 1 · SwarmOrchestra 蜂群编排台：空间原子化拆分、多开与断点续跑 Workflow 舰队

**编号 c1 ｜ 总分 26.5/30（wow 8.8 · feasible 9.0 · value 8.7）**

- **一句话卖点**：把「Workflow 拆小、及时多开、拉高并行、利滚利」变成可走入的三维装配线——每个原子任务是一个工位，每个并行 run 是一条发光泳道；失败节点看一眼日志，捏一下就从断点续跑或 fork 出全新分支。
- **目标用户**：AI编程 Workflow 重度使用者与独立游戏开发者、开源项目维护者（多仓库多 Agent 并行）、PICO 系统工程师与硬核极客/黑客、大厂产品经理与技术负责人（监督 Agent 舰队成本与进度）、需要把复杂任务拆成原子工作流的大学生；SwarmOrchestra 的事件协议与 MCP 适配器也是任意空间 Agent 客户端的生态底座。

**核心体验流程（眼手交互）**

1. **开工建线**：戴上头显进入 SwarmOrchestra 空间工位（Spatial Compose Full Space stage 或 WebSpatial 场景）。主机侧只读适配器经 `spacepro` MCP/CLI 与无线桥（`127.0.0.1:15555` ADB / `spacepro-sshd :2222` / tailcat 回环）读取本机 Workflow 运行面：工作流脚本清单、NDJSON 运行日志（节点状态、时间戳、耗时、token 成本）、`git worktree list` 与相关进程。首次用四点/桌面标定把装配线地面锚到真实书桌（WorldAnchor 持久化），DAG 自动布局为「工位塔 / 并行泳道 / 环形装配线」三种可切换视图。
2. **扫视巡检**：眼动射线（`XR_PICO_eye_tracking` / `EyeTrackingProvider`，高帧率）与工位面板求交；状态色语义统一——绿=成功、蓝=运行、黄=等待/限流、红=失败；并行 run 以泳道内流动粒子表示。凝视节点 dwell 约 0.8–1 秒展开节点卡：最新 NDJSON 日志尾部、diff 摘要、成本与依赖边；停留时长与回视次数被记为「关注信号」，用于后续排序。
3. **撕分原子任务**：凝视一个粗任务节点，pinch 抓取后向空工位区「撕」出原子分支，手势拖拽配合吸附网格落位；在径向菜单上设置并行度（1/2/4/8）与模型档位（强模型 / 轻量模型 / 头显端侧 3B）。拆分结果以 workflow 定义 diff 预览，pinch 确认后写回编排器（先 `--dry-run`）。
4. **多开与并行**：对一个原子任务 pinch「多开」，复制出 N 条发光泳道，每条对应独立 git worktree 与隔离 QA 实例；WebSocket/NDJSON 实时推送状态、日志、成本；用户可拉远看整条舰队的吞吐与成本，也可走近单个工位看实时输出。
5. **失败续跑 / fork**：凝视红色失败节点 dwell 展开失败堆栈与日志中的最后检查点；pinch「续跑」让编排器从最后成功断点 resume；pinch「fork」把该节点连同上下文复制到新分支/新 worktree 试不同策略。所有写、推、删动作自动转交 c2 GazeSign 审批卡，人只做最终授权。
6. **交接与收工**：把当前节点上下文打包成 GazeDrop `.agctx.json` Context Capsule（`repoName/branch/gitDiffStat/keyFiles/fileExcerpts/promptIntent/targetAgent` 等字段），凝视 GazeDrop 四符文胶囊 pinch 投递给 Persona/Buffin 单会话做深钻，或经桥发给另一台主机；收工视图导出本轮 DAG、成本汇总与产物清单，git 状态与 worktree 列表自动回同步。

**技术方案**

- **头显客户端**：Kotlin Spatial Compose `com.pico.spatial:bom:6.3.4`（Full Space `stage`）为主，DAG 工位用 Compose 自绘 3D 面板 + 发光连线；或 WebSpatial `@webspatial/react-sdk@2.0.0` + React/Three.js 渲染泳道（复用 `examples/webspatial-react` 工程经验）。眼动走 `EyeTrackingProvider` + `XR_EXT_eye_gaze_interaction`，手部走 `HandTrackingProvider`（26 关节）与 InteractionKit 射线/捏合；稳定瞄准 + dwell + pinch 确认直接移植 GazeDrop 已量产验证的求交与驻留逻辑。
- **主机适配层**：新仓 `swarm-orchestra` 的 Go 服务（或并入 `pico-space-pro-kit` 新增 `internal/swarm` 与 `spacepro swarm ...` 命令、`spacepro_swarm_*` MCP 工具）。只读采集器解析统一的 Workflow 事件模型 `{runId, nodeId, status, ts, durationMs, costTokens, costUsd, logTail, checkpoint}`：先适配本机一种 NDJSON journal 格式，再用通用命令采集（`git worktree list --porcelain`、进程表、用量日志聚合）；动作面不新造语义，全部映射到 `spacepro` 既有 MCP/CLI 契约，经 SSH/ADB 桥执行。
- **实时推送**：头显与网关间 WebSocket 推送 `node.status / node.log / run.cost / dag.dependency`，日志流复用 `spacepro --ndjson` 同构信封；断线重连后做状态快照重放 + 日志续传。
- **交接与授权**：交接复用 `gazedrop send --capsule`（`.agctx.json` v1.0）与 X25519 同意门；写动作经 c2 Consent Broker（见 Top 7）；单会话深钻挂靠 `persona`/`buffin` relay。
- **算力分层**：节点摘要/日志分类可走头显端侧 `Qwen2.5-3B-Instruct Q4_K_M`（RSS 控制在 2.3–2.8 GB、`-c 4096`，严守 Shared Space 约 4.25 GB MemAvailable 红线）；复杂分析与代码生成经 `spacepro offline tunnel` 反向隧道调 Mac 侧 Ollama/MLX。
- **稳定性**：长驻先 `spacepro system phantom-fix`；WS 心跳 + 指数退避；MVP 限制 8 节点 / 4 泳道保证 30 分钟无崩溃。

**MVP 范围（1–3 天）**

- **Day 1**：Go 只读适配器解析一份真实 Workflow NDJSON 日志（节点/状态/耗时/成本）+ worktree/进程快照 + WS 推送；Spatial Compose 渲染 5–8 节点的静态/半实时 DAG 工位塔；眼动射线求交 + dwell 展开日志卡（移植 GazeDrop 稳定瞄准代码）。
- **Day 2**：实时 tail 日志 + 状态色泳道 + pinch 选中/拖拽重排；「续跑」按钮接一个测试 Workflow 的真实 resume 命令（在隔离测试脚本上验证断点恢复）。
- **Day 3**：「撕分」一个粗任务为 2 个原子分支 + 并行度/模型档位径向菜单（写 workflow 定义并出 dry-run diff）+ GazeDrop 胶囊投递一个节点上下文；录制 60–90 秒主演示（拆小 → 多开 → 红节点看日志 → 续跑 → 胶囊交接），跑通 30 分钟稳定闭环。

**惊艳点**：三维装配线把「Workflow 拆分、多开、并行、断点续跑」从滚动日志变成可走入的发光产线——红节点在视野里冒烟，看一眼堆栈就知道死在哪，捏一下从断点复活；这套画面既是开发者向切片的强记忆点，也是大赛评委最容易理解的「AI 时代工作台」叙事（wow 8.8、feasible 9.0，全卷可行性最高之一）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 不同 Workflow 引擎的日志/schema 碎片化 | 定义统一 NDJSON 事件适配层（run/node/event/cost/checkpoint），先适配本机一种格式 + 通用命令采集；适配器插件化，社区可加 |
| 眼动指小节点精度不足、长时间扫视疲劳 | 节点设最小视角尺寸与 dwell 阈值可调；dwell 放大 + 视觉高亮；手柄射线与触控板兜底；关键动作必须 pinch 确认 |
| 多 run 并发写导致 git/工作区冲突 | 每条泳道独立 git worktree + 隔离 QA 实例；编排器持有权威状态；写/推/删一律走 c2 门禁 |
| 3D DAG 信息过载 | 三视图（塔/泳道/环）+ 层级展开 + 只高亮异常节点；MVP 限 8 节点 4 泳道；提供「只看失败」过滤 |
| 跨机读取与日志含敏感信息 | 只走既有 SSH/桥与只读 MCP；`spacepro` 默认脱敏（IP/序列号/token）；头显与录屏不显示凭据；审计只存哈希 |
| 受众偏硬核、商店直接收入小 | 定位开发者工具 + 大赛旗舰叙事 + 开源协议/适配器生态；用自带 Workflow 数据做可复现 demo，不依赖用户现场环境 |

**挂靠项目 / 新仓库名建议**：数据面、桥接、MCP 契约并入 **`pico-space-pro-kit`**（新增 `internal/swarm`、`spacepro swarm status/tail/resume/fork/split` 与 `spacepro_swarm_*` 工具，复用信封/退出码/分级/脱敏）；头显客户端新仓建议 **`swarm-orchestra-xr`**（Spatial Compose）；交接直接复用 **`gazedrop-xr`** 的 `.agctx` 胶囊；单会话深钻挂靠 **`persona` / `buffin`**；写授权复用本卷 Top 7 **GazeSign**；移动形态见 Top 8 **BeltAgent**。

---

### Top 2 · ForgeLoop XR 造梦车间：Agent 自研、侧载、截图自检空间应用

**编号 c4 ｜ 总分 25.8/30（wow 8.8 · feasible 8.0 · value 9.0）**

- **一句话卖点**：说一句话描述想要的空间工具，编程 Agent 自动写 Spatial Compose / WebSpatial、无线装机，再通过头显截图、场景树、无障碍树和眼手注入闭环自修，最后交回一个内嵌前后截图与验收录屏的 PR。
- **目标用户**：PICO 空间应用开发者与从 visionOS 迁移的设计师、B 站科技区头部 UP 主（「AI 给自己造 App」系列）、PICO 开发者大赛评委、独立开发者与开源项目维护者；ForgeLoop 的 lint/巡检/回喂工具链同时是整个 PICO 开发者社区的产能放大器。

**核心体验流程（眼手交互）**

1. **一句话立项**：在 ForgeLoop 空间面板用语音（HoloVoice 离线 ASR）或凝视 + 语音输入一句话需求，也可直接接收 GazeDrop `.agctx` 胶囊里的需求；编排器把需求拆成原子 Workflow，生成 Spatial Compose（Kotlin，BOM 6.3.4）或 WebSpatial（React SDK 2.0.0）工程骨架，每个想法一个独立 git worktree 与隔离 QA 实例。
2. **Agent 自研与无线装机**：编码 Agent（Claude Code / Codex，经 `spacepro` MCP/SSH）写代码；`spacepro offline sideload` 无线安装 split APK（自动 16 KB ELF 预检），WebSpatial 工程用 `spacepro xr webspatial-dev` 直跑；提交前 `node tools/spatial-lint/cli.mjs --strict` 卡 CE-001–CE-016、SP  ergonomics、16KB 对齐与包规范。
3. **头显自检回喂**：`spacepro xr capture-shot --spatial` 回传空间截图、`xr capture-video --duration 12 --preview-gif` 录交互；`xr scene-inspect` 读场景树（节点/锚点/布局）、`xr a11y-audit` 读无障碍层级与热区；截图（多模态）+ 两棵树（结构化）组成修复上下文回喂 Agent，限轮次（≤3 轮）修复布局、渲染与热区问题。
4. **眼手注入回归**：`spacepro xr interact` / `pico-cli` inject 按验收脚本注入注视、捏合与手柄事件，跑核心路径；`spacepro xr soak-test` 做 30 分钟内存与稳定性检查；真实眼手轨迹可作为补充验收。
5. **人做最终验收**：头显里打开成品，用户用真实 gaze + pinch 走一遍核心路径（或先看自动验收录屏/GIF）；通过后 `gh` 开 PR，PR 描述内嵌前后截图、验收录屏、lint/soak 报告与轮次记录；不通过则凝视问题区域 + 语音批注，回喂下一轮。
6. **并行造梦与乘数沉淀**：多个想法拆成原子 Workflow，各自 worktree + 隔离 QA 实例并行（头显设备侧装机/验收排队）；成熟的 lint 规则、截图回喂适配器、验收脚本沉淀为开源 ForgeLoop 工具包，供社区与本卷其他点子复用。

**技术方案**

- **编排器**：Go/Node 服务驱动 headless 编码 Agent CLI 与 `gh`；任务队列 + 每任务独立 worktree/分支/端口；设备操作全部走 `spacepro` 子命令与 MCP，不另造 ADB 封装。
- **设备闭环**：`offline sideload`（split + 16KB 预检）、`xr capture-shot/capture-video`、`xr scene-inspect`、`xr a11y-audit`、`xr interact`、`xr soak-test`、`xr webspatial-dev`、`tools/spatial-lint`；传播录屏可选 `cast flv-start`（`:3342` 4K FLV）。
- **多模态自修**：截图送视觉模型（Mac 侧模型或核准的多模态服务），与 scene/a11y JSON、lint 结果合并为修复 prompt；验收以可复现断言为主（规则断言 + 树结构断言 + 视觉差异），VLM 判断为辅；轮次上限与每轮 diff 留痕。
- **PR 交付**：`gh pr create`，模板内嵌截图/GIF（capture-video 的 preview-gif 或 cast 录制切片）与报告；CI 接 spatial-lint；只开 PR 不合并，合并走人工与 c2 授权。
- **隔离纪律**：QA 使用独立应用数据目录与测试账号；演示需求选 curated 模板化场景保证端到端质量；公开演示不触碰真实凭据。

**MVP 范围（1–3 天）**

- **Day 1**：跑通一条 curated 需求（如「带 gaze 高亮与捏合计数的空间面板」）：Agent 生成 WebSpatial React 工程 → `xr webspatial-dev` 或打包 APK → `capture-shot` 回传第一张截图。
- **Day 2**：接入 `scene-inspect`/`a11y-audit` + 截图回喂，预置 1–2 个可检测缺陷（热区过小、锚点缺失、文本溢出），跑 2 轮自动修复；spatial-lint 接入流水线。
- **Day 3**：`xr interact` 注入 3 步验收 + `capture-video` 出 15 秒验收视频 + `gh` 开 PR（含截图/GIF/报告）；录制「一句话 → 自研 → 装机 → 自检修复 → 带视频 PR」端到端演示。

**惊艳点**：Agent 在 XR 中自研应用、无线装机、用头显截图/场景树/无障碍树闭环自修、交付带空间验收视频的 PR——这是 AI+XR 评委最认可的「自举」叙事，对开发者与大赛观众冲击极强（wow 8.8、value 9.0）；更关键的是 lint/soak/回喂工具链能放大整个 PICO 开发者社区与用户自身的产能，具乘数效应。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 任意一句话 App 的自修质量不稳定 | MVP 只做 curated 端到端 demo + 模板化脚手架；修复限轮次、结构化验收；人工最终门禁；对外明确「造车间」而非「全自动商店」 |
| 截图视觉判断误差导致错误修复 | 以 lint/场景树/无障碍树/断言为主、VLM 为辅；每轮修复有可复现验收清单与回滚 |
| 多 QA 实例争抢一台头显 | 编码/worktree 层完全并行；设备装机与验收走单设备队列；文档给出多设备扩展 |
| 注入事件与真实眼手体验有差距 | `xr interact` 只做回归覆盖；最终必须真人 gaze+pinch 验收；保留真实轨迹录制 |
| PR/写操作与外部服务授权 | 走 c2 GazeSign 与现有 `gh` 权限；只创建 PR 不合并；演示用测试仓库 |
| 生成代码的许可证/安全问题 | 脚手架与依赖固定版本；spatial-lint 加密钥/明文流量检查（SP-ANDROID-004）；PR 附依赖清单 |

**挂靠项目 / 新仓库名建议**：设备链路全部挂靠 **`pico-space-pro-kit`**（`xr`/`offline`/`cast`/`spatial-lint` 正是本仓库每天在用、今日仍产出 verified APK 的链路）与现有 workflow/QA 技能；编排器与 PR 模板新仓建议 **`forgeloop-xr`**（可先作为 kit 的 `internal/forgeloop` + `spacepro forgeloop run`，成熟后独立）；它是本卷其他点子（c1/c3/c15 等）的生产工具，也可直接用本任务系列的原子 Workflow 并行迭代自身。

---

### Top 3 · GhostHand × DroidHand：ADB 无障碍驱动的安卓办公替身与空间应用坞

**编号 c3 ｜ 总分 25.5/30（wow 9.4 · feasible 7.0 · value 9.1）**

- **一句话卖点**：PICO 是一台有 ADB 全权的 Android 16——侧载钉钉、企业微信、WPS、报销/OA、微信和只有安卓版的内网系统，它们成为可凝视、捏合、锚定的空间窗；Agent 读 UI 树和截图替你点按填表，提交前停在金色审批环。
- **目标用户**：天天开会、报销、走 OA 的互联网打工人与大厂产品经理；需要钉钉/企微/WPS/微信移动办公面的中文职场用户；PICO 系统工程师与硬核极客/黑客（ADB 自动化受众）；B 站科技区头部 UP 主（爆款切片）；智能家居发烧友；PICO 开发者大赛评委。

**核心体验流程（眼手交互）**

1. **坞站建场**：GhostHand Dock（Spatial Compose 自研应用坞/Shell）列出已侧载办公 APK；经四层桥执行 `spacepro offline sideload` 安装 split APK（16KB 预检）；PICO OS 6 多窗把 2D APK 托管为独立空间窗，Dock 提供锚点布局、gaze 光标与语音输入入口；先跑 `system phantom-fix` 保证守护不被回收。
2. **召唤幽灵手**：凝视某个 App 窗 pinch「召唤 GhostHand」；常驻 AccessibilityService 配合 `uiautomator dump` / `screencap`，把界面暴露为 `android_ui_dump`、`android_screenshot`、`android_input`、`android_app_launch` 等 MCP 工具（并入 `spacepro` MCP 契约）；主机侧视觉/UI Agent 返回动作（节点点击、坐标、文本、滚动），头显在目标位置绘制半透明「幽灵手」高亮，并把每个动作写 JSONL 审计。
3. **读与草稿**：Agent 读取钉钉/企微消息、WPS 文档、OA 表单与报销单，生成回复、报销条目或审批草稿，通过 Accessibility `ACTION_SET_TEXT`/`ACTION_PASTE` 或自研中文 IME `commitText` 填入 App；所有草稿以金色半透明层叠加，绝不直接提交。
4. **金色审批环**：发送消息、提交报销、支付、删除等动作触发金色审批环——用户凝视危险段达到最短阅读时长 + pinch 确认（接入 c2 GazeSign：阅读计时 + pinch + `mProximityPositive` 佩戴态）；验证码、人脸、滑块一律转人工，系统把验证码/滑块窗推到眼前并暂停 Agent。
5. **跨 App 编排**：把钉钉、WPS、OA 窗钉在真实书桌坐标系（WorldAnchor），串起「OA 报销单 → WPS 贴发票/明细 → 钉钉通知审批人」的跨 App 流程；语音指令经 HoloVoice 离线 ASR 下达。
6. **审计回放**：每次动作记录时间、App 包名、UI 节点、动作类型、Agent 身份与审批证据；可在空间时间轴回放幽灵手操作；`android_*` MCP 工具开源，任意 Agent 都能接。

**技术方案**

- **桥与安装**：`spacepro wireless up --tunnel-mode adb`（无线 `127.0.0.1:15555`）或 `ssh-r`；`offline sideload`（split + 16KB ELF 预检）；`system phantom-fix`；`xr app-function list/run` 调用 14 个系统包 294 项 App Functions 处理系统级动作（剪贴板、设置、二维码等）。
- **UI 感知与注入**：Android `AccessibilityService`（`getRootInActiveWindow`、`onAccessibilityEvent`、`performAction(ACTION_CLICK/ACTION_SET_TEXT/ACTION_PASTE)`、`dispatchGesture`）为主；`uiautomator dump` 与 `screencap`（或 `spacepro xr capture-shot`）为兜底感知；`adb shell input tap/swipe/text/keyevent` 为粗粒度注入；中文走自研极简 `InputMethodService`（`adb shell ime enable/set`）或剪贴板粘贴，绕开 `adb input text` 不支持非 ASCII 的坑。
- **MCP 工具面**：在 kit 新增 `spacepro_android_ui_dump / android_screenshot / android_input / android_app_launch / android_ime_text`，复用统一信封、读写分级与默认脱敏；Android 端可跑一个轻量 `droidhandd`（Accessibility + 本地 HTTP/WS），主机 Go 侧经 ADB 端口转发调用。
- **Agent 与空间壳**：主机侧 UI-Agent 以「UI 树 + 截图 → 结构化动作 JSON」工作，复杂推理走 Mac Ollama/MLX，简单分类走端侧 3B；Spatial Compose 负责 Dock、多窗托管、gaze 光标（眼射线与窗平面求交）与幽灵手叠加动画；原生 2D APK 走系统多窗，避免裸 WebView 冻结陷阱（kit 文档已有 `SpatialVisibleWebView` 对策）。
- **安全**：只读与草稿自动执行；发送/支付/删除/提交硬门禁走 c2；验证码/人脸/滑块转人工；JSONL 审计 + 审批签名；演示用测试账号与模拟数据。

**MVP 范围（1–3 天）**

- **Day 1**：四层桥连通 + 侧载 2–3 个 App（选有公开测试入口的办公 App 或开源表单/IM demo，如钉钉/企微/WPS 中可登录测试账号者 + 一个开源 OA 样例）；实现 `android_ui_dump/screenshot/input` 三个 MCP 工具并在 CLI 跑通「dump → 截图 → 点击」。
- **Day 2**：AccessibilityService 常驻 + 幽灵手高亮 + 一个完整只读/草稿闭环（读一条消息 → 生成回复草稿 → 填入输入框，不发送）；JSONL 审计落盘。
- **Day 3**：金色审批环（凝视最短阅读 + pinch + 佩戴态）接通一个测试群发送动作；验证码转人工切片；录制「侧载办公 App → Agent 读 UI 树填表 → 金色环批准发送」60 秒爆款演示。

**惊艳点**：「头显里的全权 Android 16 + 幽灵手替你点钉钉、报销和填表」同时踩中打工痛点、ADB 极客梗和直观操作奇观，是全部候选中最容易剪成爆款、最适合现场让评委亲手试的形态（wow 9.4、value 9.1）；`android_*` MCP 工具还能开源扩散成「安卓办公替身」的公共协议。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 钉钉/企微/微信等三方 App UI 脆弱、改版或反自动化 | 以 Accessibility 语义树为主、坐标+截图兜底；每 App 维护选择器/动作 manifest；MVP 只承诺 2–3 个 App 的可信脚本，不做通用替身 |
| 自动化触发账号风控/封号/验证码 | 演示与日常用测试账号；动作节流、拟人节奏、只读优先；验证码/人脸/滑块一律转人工；不接触支付密码与资金动作 |
| Accessibility/常驻服务被 Android 16 回收 | `phantom-fix` + 前台服务 + 电池优化白名单 + 复用 kit 麦克风守护式保活与状态探针 |
| 企业合规与公司数据边界 | 仅在自有设备与授权账号上使用；企业材料只在核准企业域处理；公开演示用模拟数据；文档写明边界 |
| 自研 Dock 与幽灵手叠加工作量大 | MVP 用 PICO OS 6 系统多窗 + 简单叠加层；Dock 只做启动器、锚定与 gaze 光标 |
| 中文输入链路碎片化 | 自研 IME `commitText` 为主、剪贴板粘贴兜底、ASCII 走 `input text`；每条路径执行后回验 |

**挂靠项目 / 新仓库名建议**：桥、安装、MCP 并入 **`pico-space-pro-kit`**（新增 `internal/droidhand` 与 `spacepro droid dump/shot/input/launch`、`spacepro_android_*` 工具）；Android 端 Accessibility 服务、幽灵手与 Dock 新仓建议 **`ghosthand-droid`**（包名如 `dev.ghosthand.droid`）；审批复用 Top 7 **GazeSign**；语音指令挂 **`holovoice-xr`**；纪要/任务落库可挂 **`open-lark`**（写入前 dry-run + 明确授权）。

---

### Top 4 · AirPointer × SightDesk：眼睛当光标、捏合当点击的跨机 KVM

**编号 c7 ｜ 总分 25.0/30（wow 9.3 · feasible 8.0 · value 7.7）**

- **一句话卖点**：视线落到哪块屏的哪个点，Mac/Windows 光标就跃迁到哪里；凝视点击、捏合拖拽、翻掌右键、双手缩放移窗，物理键盘和剪贴板按注视焦点路由到对应主机，连 DP/HDMI 硬输入且不装串流客户端的 Windows 也能接管。
- **目标用户**：多台 Mac/Windows 主机的开发者与 PICO 系统工程师、苹果 visionOS 设计师（眼控输入对照）、有 PS5/Switch/Xbox 的玩家与影视发烧友、给父母买设备的子女（远程帮修电脑）、PICO 大赛评委与应用商店编辑、老师/教育工作者。

**核心体验流程（眼手交互）**

1. **四点标定**：首次使用依次凝视目标屏四角的标定环并 pinch 确认（或用 `spacepro mac display-check --stream-status --json` 的显示器几何 + 锚点位姿做粗对齐），系统拟合「眼射线 → 目标屏归一化坐标」的映射（仿射/单应 + 眼动偏移补偿）；标定结果写入与 c6 WindowNebula / AnchorDesk 共用的 `calibration.json`（屏幕 id、主机、四角、矩阵、WorldAnchor）。
2. **视线跃迁**：订阅 `XR_PICO_eye_tracking` 原始射线与 26 关节手追踪；射线与当前注视屏平面求交得到归一化坐标，经加密 WS 发主机 agent；Mac 用 `CGWarpMouseCursorPosition` 跃迁 + `CGEvent` 移动，Windows 用 `SendInput`；头显内在对应窗面绘制远端光标光环，对抗串流/渲染卡顿。
3. **眼手点击与拖拽**：dwell 或 pinch 触发左键；pinch 保持并移动 = 拖拽（mouse down/move/up）；翻掌/反手手势 = 右键；双手 pinch = 缩放/移动空间窗；PICO 手柄扳机与触控板作为兜底。
4. **焦点路由**：焦点状态机以 gaze target 为准——物理蓝牙键盘、头显 IME、手机 Pocket Deck 触控板的按键只注入当前注视的主机；跨机剪贴板经桥同步文本（图片可选，需确认）。
5. **分离通道接管硬入源**：PICO Connect / WindowNebula 的视频走捕获串流通道；官坞 DP/HDMI 硬入的主机（如不装客户端的受管 Windows）采用「视频硬入、控制走 LAN」——主机上跑极简 agent 接收坐标与按键，无需串流软件。
6. **精度与疲劳管理**：提供凝视小目标的精度测试靶、「跃迁 / 平滑跟随」两种模式与灵敏度调节；连续使用提醒；重戴头显后做两点快速校验，标定可保存为可提交的布局 manifest。

**技术方案**

- **头显端**：Spatial Compose/OpenXR 眼动射线 + 手部手势分类（捏合、保持拖拽、翻掌、双手）；射线-平面求交与标定 UI；映射计算；WSS 客户端（`:9620`，六位配对 + 令牌，mDNS `_sightdesk._tcp`）。
- **Mac agent**：Go + 签名 Swift helper 或 LaunchAgent，`CGWarpMouseCursorPosition`、`CGEventCreateMouseEvent/KeyboardEvent` + `CGEventPost`（需辅助功能权限，签名公证）；焦点读取用 Accessibility / `NSWorkspace`；剪贴板 `NSPasteboard`；无授权时降级 SSH + `cliclick`/`osascript`。
- **Windows agent**：C#/Go 用户级服务，`SendInput`（`MOUSEINPUT`/`KEYBDINPUT`）+ UI Automation 焦点；`Clipboard`；无管理员权限也可运行。
- **传输与复用**：复用 spacepro 无线桥（ADB/sshd/tailcat）或独立 WSS；与 c6 共用标定/布局 manifest 与窗焦点协议；中文输入走 c3/跨设备卷的 IME/Unicode/剪贴板通道。
- **隐私**：原始眼动射线默认只在头显内求交，仅发送归一化坐标；传输加密；不录制眼动。

**MVP 范围（1–3 天）**

- **Day 1**：四点标定 + 单块 Mac 屏的眼射线→归一化坐标→`CGEvent` 光标跃迁/平滑移动；头显画光标光环；辅助功能授权引导跑通。
- **Day 2**：pinch 左键 + 长按拖拽 + dwell 点击（复用 GazeDrop 稳定瞄准/驻留代码）；键盘按注视焦点路由（先通 ASCII 与剪贴板粘贴中文）。
- **Day 3**：第二台主机/第二块屏的焦点切换 + 跨机剪贴板；翻掌右键或双手缩放选做一个增量；录制「视线落到哪光标到哪 → 捏合拖窗 → 键盘打字」30 秒魔法时刻。

**惊艳点**：视线落点直接跃迁跨机光标、捏合拖拽、键盘按注视焦点路由、DP 硬入主机走 LAN 控——十秒内就能看懂的魔法时刻，是短视频传播与现场互动最稳的形态（wow 9.3）；它更适合作为 c6 WindowNebula 的输入模块与跨设备卷 Pocket Deck/窗舰队的公共眼控层。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 眼动指 4K 屏小目标精度不足、抖动与疲劳 | 标定 + 偏移补偿 + 跃迁/平滑混合 + dwell 放大；目标按按钮/窗口级设计而非像素级；手柄/触控板兜底；使用时长提醒 |
| 重戴头显/锚点变化导致标定漂移 | 每次重戴两点快速校验；WorldAnchor + `display-check` 几何粗对齐；标定 manifest 可一键重校 |
| macOS 辅助功能权限/签名、Windows 输入权限 | helper 签名公证 + 图文引导；无权限降级 SSH+cliclick/osascript；Windows 用户级 SendInput |
| 与 PICO Connect 反向控制并发冲突 | 明确通道分工，不抢占 `ps_server`、不并发 PDC 接管（kit 安全铁律）；文档说明 |
| 眼动数据隐私敏感 | 射线不出头显、只发坐标；加密传输；本地处理优先；提供关闭开关 |

**挂靠项目 / 新仓库名建议**：眼动求交/驻留/捏合复用 **`gazedrop-xr`** 量产代码；桥与 MCP 并入 **`pico-space-pro-kit`**（新增 `internal/sightdesk` + `spacepro sightdesk calibrate/serve` 与 `spacepro_sightdesk_*`）；主机 agent 新仓 **`airpointer-agent`**（macOS/Windows）；标定 manifest 与 Top 5 **WindowNebula**、REST `AnchorDesk × WireDesk` 及跨设备卷 Pocket Deck 共用。

---

### Top 5 · WindowNebula 摘窗星云：逐窗口捕获的无限空间窗矩阵

**编号 c6 ｜ 总分 24.5/30（wow 9.2 · feasible 6.0 · value 9.3）**

- **一句话卖点**：绕开官方互联「最多三屏、第四屏返回 -1、已分配屏选不中」的限制：Mac/Windows 的每个窗口都被单独捕获成可环绕、锚定、眼控聚焦的 40PPD 光窗，二十个终端、PR、飞书、PDF 和 DAW 面板铺满房间。
- **目标用户**：B 站科技区头部 UP 主与硬核极客/黑客、天天开会的互联网打工人与大厂产品经理、大学生（多文档/代码）、听障用户（字幕窗矩阵）、智能家居发烧友、赛博朋克 2077 粉丝与玩梗 Z 世代、开源项目维护者、音乐人（DAW 面板）、主播/虚拟主播。

**核心体验流程（眼手交互）**

1. **摘窗**：主机采集器枚举窗口——macOS 用 ScreenCaptureKit `SCShareableContent` + 每个 `SCWindow` 独立 `SCContentFilter`（可只捕单窗、排除其他），Windows 用 Windows Graphics Capture（按 HWND 的 `GraphicsCaptureItem`）/ DXGI；头显里呈现「窗口星图」（按主机/应用分组的实时缩略图），凝视窗口卡 pinch 摘下，该窗口成为独立空间光窗。
2. **布星**：光窗可裸手拖拽到房间任意位置、双手缩放、WorldAnchor 持久化；布局写入 `layout.json`（窗 id、主机、锚点、尺寸、层级、码率档）并可跨机同步；Agent 经 `window.move/focus/resize` MCP 自行摆放日志窗与 PR 窗。
3. **编码传输**：每窗一路 H.265/AV1 硬编（VideoToolbox / MediaFoundation）；静态窗口按实测 0.2–2 Mbps、约 2 fps 降帧，聚焦窗提高码率与帧率；经 USB 10G、Wi-Fi 7 MLO、tailcat/spacepro-sshd 隧道或 `:3342` HTTP-FLV/多路 WS 推送；头显 MediaCodec 硬解为独立纹理，接入 Spatial Compose Planar/Subwindow 或 WebSpatial 纹理。
4. **眼控聚焦与回写**：眼射线与窗面求交，dwell 聚焦（聚焦窗高亮并提码率）、凝视滚动；pinch 拖拽窗；`spacepro_window_*` MCP 把焦点/移动/缩放回写 Accessibility/CGEvent（Mac）或 Win32 `SetWindowPos`/UIA（Windows）。
5. **混排**：官方 PICO Connect 三屏保留为高刷主屏；官坞 DP/HDMI 硬线源作为一路「硬入光窗」；c3 侧载安卓窗、WebSpatial 窗、HoloVoice 字幕窗、GazeDrop 胶囊窗与摘窗星云同场混排。
6. **仪表与自愈**：每窗实时显示编码/接收/呈现帧率、码率、延迟；卡顿自动降帧或重启该窗采集；一键「开工就位」按 layout 把所有窗一秒摆好。

**技术方案**

- **采集端**：macOS ScreenCaptureKit 逐窗过滤（需屏幕录制授权，降级 `CGWindowListCreateImage`）；Windows WGC + DXGI；硬编 H.265/AV1 与动态码率/帧率策略（静态降帧、聚焦升档）。
- **传输**：复用 kit `internal/cast` 的 4K HTTP-FLV `:3342` 与 FLV 管线；多窗采用「每窗一路流」或单 WS 多路复用（stream id + 时间戳）；传输走 USB 10G / Wi-Fi / 既有隧道；QUIC/UDP 作为低延迟增强。
- **头显渲染**：Android MediaCodec 硬解 → Surface/`SurfaceTexture`；Spatial Compose 自定义平面/子窗纹理或 WebSpatial DOM/`<Model>` 合成；按 40 PPD（中心 >45 PPD）与窗物理尺寸保证代码可读性；每窗独立合成层。
- **回写与布局**：`spacepro_window_list/move/focus/resize/close` MCP → Mac Accessibility/CGEvent、Windows Win32/UIA；WorldAnchor + `layout.json`；Yjs CRDT 可选做多端布局同步。
- **共存纪律**：WindowNebula 是独立采集路径，不停止 `ps_server`、不并发 PDC 接管；与官方 Connect 可并存（官方屏做高刷主屏）。

**MVP 范围（1–3 天）**

- **Day 1**：Mac-only 逐窗采集 4 个窗口（SCWindow 过滤 + H.265 硬编 + FLV/WS），头显 MediaCodec 解为 4 个可拖拽空间窗（先固定环形布局 + pinch 移动）。
- **Day 2**：眼动 dwell 聚焦 + 聚焦窗提码率 + pinch 回写 focus/move/resize（Accessibility）；WorldAnchor 保存布局；静态窗降帧策略实测。
- **Day 3**：扩到 6 窗 + 每窗帧率/码率仪表 + 一键三窗布局（终端/PR/文档）；录制 6 窗可信 demo 与「官方第四屏 -1 vs 摘窗无限」的对比说明。

**惊艳点**：每个窗口被单独摘成环绕房间的光窗，正面突破官方三屏封顶的硬限制，「二十个窗口铺满房间」的画面尺度与欲望极强，天然适合封面与切片（wow 9.2、value 9.3，全卷用户价值最高之一）；这套「逐窗捕获 + 空间合成 + 眼控回写」栈有潜力成为 PICO 标志性开源项目或付费工具。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 每窗一路硬解 + 纹理互通、20 窗并发性能 | MVP 只保 4–6 窗；编码/解码路数分级、静态降帧、纹理复用；真机热态与内存压测；给出窗数-画质分级 |
| ScreenCaptureKit 授权与版本差异、Windows WGC 工作量 | Mac 先行（3 天确定性最高）；授权引导 + CGWindowList 降级；Windows 列为赛后第二阶段 |
| 多窗延迟与卡顿 | 聚焦优先带宽、丢帧/降帧策略、逐窗仪表与自动自愈；复用 `cast obs-doctor` 式诊断 |
| 与 PICO Connect 共存/安全铁律 | 独立采集路径，不碰 Connect 进程与 PDC 接管；文档明确并存拓扑 |
| 屏幕含敏感窗口（隐私） | 联动 REST `Cloakfield × TideDesk` 隐私折叠；默认仅 LAN、不录屏外传；提供窗口级「不可捕获」标记 |

**挂靠项目 / 新仓库名建议**：采集/传输/解码挂靠 **`pico-space-pro-kit`**（`internal/cast`、`xr workspace`、`wireless`、`mac display-check`）；新仓 **`window-nebula`**（`nebula-capture-mac` / `nebula-capture-win` + `nebula-xr` 头显客户端，服务端口 `:9621`，mDNS `_windownebula._tcp`）；输入路由与标定和 Top 4 **AirPointer** 共栈；与跨设备卷 Top 7「窗舰队 · 眼神 KVM」是同一融合簇的生产力展开，协议与布局 manifest 互通。

---

### Top 6 · GazeReview × Mergewalk：从眼动轨迹读出 PR 困惑与盲区

**编号 c9 ｜ 总分 23.7/30（wow 8.6 · feasible 8.0 · value 7.1）**

- **一句话卖点**：像逛画廊一样审完十几个 Agent 产出的 PR：你停留最久、回视最多的空指针 hunk 被放大解释并补测试，你本能滑过的鉴权行被标为未覆盖；确认后，带注意力证据的评审经 `gh` 发布。
- **目标用户**：大量使用 Agent 产出 PR 的开发者与开源项目维护者、大厂工程师与产品经理（评审负担）、苹果 visionOS 设计师（空间阅读对照）、PICO 大赛评委、应用商店编辑。

**核心体验流程（眼手交互）**

1. **拉取评审队列**：GazeReview 经 `spacepro` MCP 与已登录的 `gh` 拉取当前仓库/多个 worktree 的开放 PR：diff、CI 状态、已有评论；空间中每个 PR 渲染为一根「文件立柱」或一条画廊走廊，CI 红绿状态脉冲。
2. **步入行级建筑**：选中 PR 后，diff 渲染为可步入的行级建筑——文件是立柱、hunk 是楼层、增删行是发光砖；等宽字体利用 40 PPD 清晰度保证代码可读；眼动射线映射到具体 hunk/行（面板行高与滚动偏移已知，射线求交 + 滚动补偿）。
3. **注意力采集与分析**：逐帧记录驻留时长、回视次数、扫视路径与快速滑过；主机评审 Agent 用 tree-sitter/LSP 解析符号、调用链与复杂度，把「长驻 + 回视」判为困惑点、「极速跳过」判为盲区；自动生成 commit 意图、调用链说明、测试建议与评论草稿。
4. **困惑点放大**：凝视一个 hunk dwell，该段放大并贴出解释卡（调用链、相关测试、Agent 生成的补丁建议）；可语音追问「这里为什么可能空指针」。
5. **确认发布**：pinch 或语音确认评论；发布动作经 c2 GazeSign 门禁后执行 `gh pr review --comment/--approve/--request-changes`；人保留最终发布权，默认只生成草稿。
6. **复盘与回投**：结束导出眼动覆盖热力图与未审 hunk 清单；评论与修复上下文经 GazeDrop `.agctx` 胶囊回投给修复 Agent 或 c1 SwarmOrchestra 的对应节点。

**技术方案**

- **数据面**：`gh pr list/view/diff/checks/comments`、`gh pr review`；`spacepro` MCP 作为统一设备/桥契约；diff 解析用 tree-sitter 多语言语法 + LSP（符号、引用、复杂度）；CI 状态轮询或 webhook。
- **头显端**：Spatial Compose 渲染 diff 面板与画廊；眼动→行映射（布局几何 + 滚动状态同步）；注意力聚合器输出 hunk 级特征 `{dwellMs, revisitCount, saccadePath, skipSpeed}`；热力图用 Compose 叠加色带。
- **评审 Agent**：Mac 侧 LLM（Ollama/MLX 本地或核准服务）生成意图/调用链/测试/评论；注意力判定用可配阈值的启发式，不做黑盒结论。
- **发布与回投**：`gh pr review` 经 Consent Broker；审计；GazeDrop 胶囊（`keyFiles/fileExcerpts/promptIntent`）。

**MVP 范围（1–3 天）**

- **Day 1**：接一个真实测试仓库 PR（或预置多 hunk fixture），Spatial Compose 渲染 diff 画廊 + 眼动到 hunk 映射 + 驻留/回视/跳过的热力记录与可视化。
- **Day 2**：tree-sitter 解析 + 启发式困惑/盲区标注 + dwell 放大解释卡（LLM 或预置评论草稿）。
- **Day 3**：pinch 确认 → 对测试仓库 PR 发布一条评论（dry-run 先行）+ 导出热力/未审清单 + GazeDrop 回投一个修复胶囊；录制画廊式评审演示。

**惊艳点**：把 PR 渲染成可步入的行级建筑，并用驻留、回视与快速滑过轨迹找出困惑点和鉴权盲区，画廊式评审新颖且有数据故事，精准切中「Agent 一次产出十几个 PR」的评审负担（wow 8.6、feasible 8.0）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 注意力证据与评审结论可信度弱（驻留≠不懂，跳过≠没问题） | 定位为「注意力排序/辅助」而非自动结论；启发式 + Agent 解释 + 人确认；热力图是复盘素材 |
| 头显内长时间读 diff 的舒适度与代码密度 | hunk 卡片化、大字号、关键行高亮；可一键跳到 c6 WindowNebula 的 Mac 大屏；MVP 限单 PR 关键 hunk |
| `gh` 写操作误发/权限 | 默认只生成草稿；发布走 c2；演示用测试仓库；不自动 approve |
| 眼动-行映射随滚动误差 | hunk 级而非字符级映射；滚动状态实时同步；提供手动微调 |
| 私有代码进入头显/模型 | 代码尽量不出主机，头显只渲染当前 hunk；LLM 走本地/核准服务；默认脱敏 |

**挂靠项目 / 新仓库名建议**：`gh`/MCP/桥挂 **`pico-space-pro-kit`**；眼动映射与驻留交互复用 **`gazedrop-xr`**；写授权挂 Top 7 **GazeSign**；修复回投挂 GazeDrop 与 Top 1 **SwarmOrchestra**；新仓 **`gaze-review`**（头显客户端 + 注意力分析器 + PR 评审适配器）。

---

### Top 7 · GazeSign 视线签名授权闸：Agent 高危操作的空间人在回路

**编号 c2 ｜ 总分 23.5/30（wow 7.9 · feasible 8.0 · value 7.6）**

- **一句话卖点**：Agent 要 push、删文件、上生产、发飞书或操作 ADB 时，完整命令与 diff 变成飞到眼前的审批卡；读完危险段、注视批准区并捏合，才形成带生物在场证据的签名。
- **目标用户**：安全研究员；拥有多 Agent 高权限日常的开发者与开源维护者；需要审计链的大厂工程/合规团队；所有对「Agent 擅自写操作」有焦虑的用户。

**核心体验流程（眼手交互）**

1. **拦截**：Consent Broker 以 hooks / MCP 中间件接入 Claude Code、Codex、Persona/Buffin 与 Workflow 子代理的写路径；默认只读放行，写操作（shell 写、git push、删除、ADB 写、飞书发送、部署）被拦截并生成审批请求。
2. **审批卡飞来**：空间中弹出审批卡，展示完整命令、目标机器/仓库/文档、diff 摘要、风险分级（低/中/高/硬拒）、Agent 身份与来源 Workflow；可展开完整 diff 与日志。
3. **在场因子采集**：批准需组合因子——眼动最短阅读时长（危险段 gaze 停留计时，防秒捏）、pinch/扳机确认、佩戴态（PICO proximity `mProximityPositive` 类传感器，kit 已有探针经验）；可选 GazeDrop 四符号印记（凝视四符文序列）作为强意图因子。
4. **策略判定**：策略引擎按信任域自动批准低风险（如隔离 worktree 内编辑）、强制人工批准高风险（主分支推送、外发消息、删除、部署）、硬拒裸 `rm -rf`、主分支直推与凭据外发；支持白名单、命令模式与短 TTL 令牌。
5. **签名与审计**：批准后用设备密钥（X25519/Ed25519，密钥留 Android Keystore/主机密钥环）对「命令哈希 + diff 哈希 + 眼动手势证据 + 时间戳」签名，写入只增审计链（JSONL，可选哈希链）；Broker 放行并回验执行结果。
6. **联动与复盘**：旁观者逼近时（REST `Cloakfield × TideDesk`，即本卷 c19 簇）审批卡自动隐藏敏感内容；事后可在空间时间轴审计全部批准记录并导出合规报告。

**技术方案**

- **Broker**：Go 服务（可并入 kit `internal/consent`，新增 `spacepro consent serve/approve/audit` 与 `spacepro_consent_*` MCP）；统一审批 schema `{intentId, agentId, sessionId, command, cwd, target, diffHash, risk, factors, ttl}`；接入点包括 Claude Code `PreToolUse` hooks、Codex 配置、Persona/Buffin relay、Workflow 编排器；与 spacepro 现有 `--dry-run/--confirm`、非 TTY 退出码 `4`（auth/confirm）契约同构。
- **头显审批 UI**：Spatial Compose 卡片 + 眼动阅读计时 + pinch；佩戴态读 Android 传感器/PICO proximity（`spacepro system sensors` 可探测）；四符文复用 GazeDrop sigil 与 X25519 同意门。
- **签名审计**：审计记录 `{cmdHash, diffHash, decision, factors:{gazeDwellMs, pinch, proximity, sigil}, keyId, sig, ts}`；只增日志 + 哈希链；不存任何凭据明文。
- **策略**：声明式 YAML/JSON（信任域、命令正则、路径、分支、目标服务、自动批准条件）；默认拒绝未知写路径。

**MVP 范围（1–3 天）**

- **Day 1**：Broker + 一个拦截点（Claude Code PreToolUse hook 或 `spacepro` 写 MCP 工具）+ 策略引擎（只读自动、写需批、硬拒裸 `rm -rf` 与主分支 push）+ JSON 审批请求/响应。
- **Day 2**：Spatial Compose 审批卡（命令/diff/风险/Agent 来源）+ 眼动最短阅读 + pinch + 佩戴态三因子；批准生成命令哈希与审计记录。
- **Day 3**：接第二个写路径（一个 Workflow 子代理或 `spacepro` 写命令）+ 审计查看面板 + 四符文可选；录制「Agent 要 push → 审批卡飞来 → 读完危险段 → 凝视捏合 → 签名放行」演示。

**惊艳点**：完整命令与 diff 飞到眼前、读完危险段再凝视批准区捏合签名，仪式感与安全话题性兼具；它把多 Agent 高权限时代的权限焦虑变成可演示的「空间人在回路」，审计组件有开源与合规价值（wow 7.9、feasible 8.0）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 与 Claude Code/OS 现有权限体系重叠 | 定位为跨 Agent、跨设备的统一 Consent Broker 与审计层，不替代工具自身权限；先以 hooks/MCP 增值接入 |
| 眼动确认偏仪式感、拖慢节奏 | 低风险策略自动批；高风险才走空间卡；阅读阈值防秒捏；提供手柄/手机 Pocket Deck 批准兜底 |
| Agent 走未接入的写路径绕过 Broker | 纵深防御：MCP 默认 `--readonly`、主机侧命令审计、文件/网络策略；文档明确接入边界 |
| 签名密钥与审计链安全 | 密钥不出 Keystore/密钥环；审计只存哈希；日志防篡改（哈希链） |
| Agent 身份伪造 | Agent 身份由 hook/relay 签名断言，Broker 校验来源与会话绑定 |

**挂靠项目 / 新仓库名建议**：核心并入 **`pico-space-pro-kit`**（`internal/consent` + MCP，复用八条安全铁律、信封与脱敏）；眼动同意门与四符文复用 **`gazedrop-xr`**；佩戴探针参考 `system sensors`；新仓 **`gaze-sign-broker`**（策略引擎 + 审计链 + 各 Agent hooks 适配）；作为 c1/c3/c4/c6/c8 等所有写动作的公共信任底座。

---

### Top 8 · BeltAgent 腰带舱：别在腰上、跟着你走的分体 AI 编程工位

**编号 c23 ｜ 总分 23.5/30（wow 7.9 · feasible 8.0 · value 7.6）**

- **一句话卖点**：约 390g、内置 7000mAh（54.32Wh，可合规登机）的 B3110 计算单元本身就是一台可 ADB、可 SSH、能跑端侧小模型的 Android 工作站；Persona/Buffin 会话、spacepro 桥和日志面板跑在腰带上，你走到白板、沙发或厨房，Agent 不停，空间面板随行。
- **目标用户**：应用商店编辑（硬件分体故事）；硬核极客与 PICO 系统工程师；需要在房间内移动监督 Agent 的独立开发者；多机用户；大赛评委。

**核心体验流程（眼手交互）**

1. **腰带开机**：计算单元别在腰带/口袋（配合腰带配件），`spacepro system phantom-fix` 调高 phantom 进程上限；`spacepro offline tunnel --profile persona|buffin --mode adb` 经 USB-C NCM 千兆直连或局域网反向隧道连接 Mac 上的 Persona/Buffin relay 与编码 Agent/worktree。
2. **随行面板**：BeltAgent Spatial Compose 客户端订阅 relay 的日志、diff、工具调用与审批事件；布局两种模式——body-locked（面板随身体/视线保持在前方舒适区）或 WorldAnchor 固定（走到白板时面板钉在工位）。
3. **移动监督**：走到白板或沙发，面板持续滚动 Agent 进度；失败测试与报错行高亮；凝视报错行 dwell 展开堆栈。
4. **上下文投递**：凝视报错行 pinch → 调 GazeDrop `:9499` 把 `.agctx.json` 胶囊（file:line、符号、最近报错、相关 diff）投给当前会话 Agent，上下文即时更新。
5. **批准与轻推理**：pinch 批准工具调用（接 c2 GazeSign 简化审批卡）；Termux + llama.cpp 跑 `Qwen2.5-3B-Instruct Q4_K_M`（RSS 约 2.3–2.8 GB、`-c 4096`，CPU i8mm/dotprod 或 OpenCL/Vulkan）做离线摘要与轻追问；重活经隧道调 Mac Ollama/MLX（`:11434`）。
6. **回工位同步**：回到书桌，body-locked 面板「落锚」为工位大屏布局；git 状态、产物与会话自动同步；眼镜端与腰带计算单元是同一 Android 系统的分体显示，摘戴不中断 Agent。

**技术方案**

- **设备与保活**：B3110（SM8850P、16GB LPDDR5X；Shared Space 实测 MemAvailable≈4.25 GB 红线）；`phantom-fix`；前台服务 + 守护；`scripts/offline-llm-pack.sh` 部署 llama.cpp 与模型（FastRPC 命名空间隔离有文档对策，稳妥路径用 Vulkan/OpenCL 或 Armv9 CPU `-t 4` 绑大核）。
- **网络**：USB-C ADB reverse（`offline tunnel` 声明端口含 persona/buffin 等 profile）或 `CONFIG_USB_CONFIGFS_NCM=y` 点对点千兆；Wi-Fi LAN；tailcat/spacepro-sshd 回环；心跳重连与状态回放。
- **客户端**：Spatial Compose body-locked 容器（跟随头位的面板）与 WorldAnchor 固定布局；WS/SSE 订阅 Persona/Buffin relay 既有协议（日志/diff/工具调用/审批）；遵循 spatial-lint 的 SP  ergonomics 规则（距离、尺寸、避免顶部锚点）。
- **交接/审批**：GazeDrop 胶囊 + c2 Broker；端侧摘要可选 LiteRT-LM 内嵌。

**MVP 范围（1–3 天）**

- **Day 1**：BeltAgent 壳（Spatial Compose 一个 body-locked 面板）订阅一个 Persona/Buffin relay 会话的日志/工具调用流并实时渲染；`phantom-fix` + tunnel profile 跑通 30 分钟保活。
- **Day 2**：报错行凝视展开 + GazeDrop 胶囊投递一个 file:line 上下文；pinch 触发一个审批动作（接 relay 已有审批流或 c2 最小卡）。
- **Day 3**：body-locked/固定锚点切换 + 回工位 git 状态摘要；端侧 Qwen 摘要切片（offline-llm-pack 就绪则跑通，否则文档化）；录制「起身走到白板、面板随行、投上下文」演示。

**惊艳点**：最充分利用「计算单元 + 眼镜分体」这一 PICO 独有形态——腰带是一台可 ADB/SSH/跑端侧小模型的分体工作站，Agent 面板随人移动而 Agent 不停（wow 7.9、feasible 8.0）；与 c1/c2 能力重叠但提供了不可替代的移动形态与硬件故事。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 腰带端算力/内存有限，重活仍在 Mac | 明确定位「腰带=监督/投递/轻推理面，Mac=运行面」；端侧模型严守 RSS 红线防 lmkd 杀桥 |
| body-locked 面板长时间佩戴眩晕/疲劳 | 不锁死视线、可一键切锚定；遵循 ergonomics 尺寸/距离；休息提醒 |
| 移动中 USB 拔线/Wi-Fi 漫游断连 | 隧道心跳 + 指数重连 + 快照回放；优先 Wi-Fi/tailcat，USB 仅在工位 |
| 场景偏个人极客、受众窄 | 作为 c1/c2 的形态增强与大赛硬件叙事，不单独追求商店量 |
| 腰带散热/续航与长时间高负载 | 端侧模型限上下文与线程；重活走 Mac；7000mAh 容量合规且足够监督面全天 |

**挂靠项目 / 新仓库名建议**：客户端挂靠已装机的 **`persona` / `buffin`** 空间客户端与 relay 协议；桥/保活/隧道/端侧模型挂 **`pico-space-pro-kit`**（`offline tunnel --profile persona|buffin`、`system phantom-fix`、`scripts/offline-llm-pack.sh`、`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`）；交接挂 **`gazedrop-xr`**；审批挂 Top 7；新仓 **`belt-agent`**（Spatial Compose 随行面板）。

---

### Top 9 · Defense Arena × StageMirror：离线 AI 答辩委员会与演讲彩排教练

**编号 c22 ｜ 总分 23.4/30（wow 9.2 · feasible 7.0 · value 7.2）**

- **一句话卖点**：答辩前对着五个读过全部论文、专问统计假设和实验边界的 AI 委员练 30 场；系统把卡壳、填充词、眼神回避和论点—证据缺口画成防守热力图，并自动生成下一轮题库。
- **目标用户**：大学生与研究生（毕设/答辩季）、高校老师；需要汇报/面试演练的职场人；VR 健身/姿态估计技术爱好者（StageMirror 教练同源）；大赛评委（教育叙事）。

**核心体验流程（眼手交互）**

1. **建场导入**：导入论文 PDF/LaTeX、实验产物与文献，本地 RAG 索引；满血问答走 Mac Ollama/MLX（7B–70B）经 USB 反向隧道，头显 LiteRT/Qwen 跑轻量追问与评分；OpenXR 深度 + Scene Mesh 把 3–5 个委员席位锚到真实椅子，委员是带人设的空间面板化身（深度遮挡让桌沿正确挡住下半身）。
2. **开场答辩**：用户站/坐在真实房间，凝视委员席 pinch 或语音开始；sherpa-onnx 离线 ASR（HoloVoice 的 TEN-VAD + SenseVoiceSmall）转写陈述，Piper/Kokoro TTS 让委员出声，双语字幕锚在委员面板下方。
3. **委员追问**：委员按论文证据链主动打断、追问统计假设、样本量、实验边界与口径一致性，并要求调出对应图；凝视图表卡 pinch 可把图放大锚到墙边；系统同步记录眼动（是否回避论文面板/小抄）、头位走位与上半身姿态。
4. **边缘教练微光**：StageMirror 用幻灯片注视分布、NPU 姿态/手势估计（SpatialML SecureMR）与 ASR 语速/口头禅，在视野边缘给不打断的微光提示（「此处停顿过长」「请看委员」「语速偏快」）。
5. **赛后评分**：融合转写中的含糊矛盾、停顿与填充词、眼动回避、头位走位、姿态与 LLM 论点—证据链评分，在论文三维结构（章节/图表/论点节点）上标出最易攻击章节，生成防守热力图与下一轮题库。
6. **复盘循环**：可回放整场（委员席 + 字幕 + 热力叠加），针对薄弱章节再练；报告导出本地 Markdown/PDF。

**技术方案**

- **RAG/LLM**：PDF/LaTeX 解析 + 向量检索；Mac 侧 Ollama/MLX 经 `spacepro offline tunnel` 反向隧道；头显 `llama.cpp` Qwen2.5-3B Q4 或 LiteRT-LM（Streaming + Function Calling）做轻量评分/追问。
- **语音**：复用 HoloVoice sherpa-onnx 通道与说话人锚定；TTS 用 Piper/Kokoro 全离线；论文术语热词表提升中英混排识别。
- **空间与感知**：Spatial Compose 委员面板 + OpenXR 深度/场景锚点；眼动注视分布；相机 + SpatialML `.tflite`（LiteRT/NPU）姿态/手势估计，或 OpenXR 手部 + 头位数据兜底。
- **评分**：可解释启发式（填充词/停顿/语速/注视分布/走位）+ LLM 证据链一致性；热力图映射到论文章节节点。

**MVP 范围（1–3 天）**

- **Day 1**：一份论文 PDF → RAG（Mac LLM 隧道或预置问答）+ 3 个锚定委员面板 + 语音问答跑通一轮 5 分钟答辩（ASR + 文字/TTS 委员）。
- **Day 2**：gaze/pinch/语音翻页与调图 + 转写 + 填充词/停顿/语速启发式统计 + 章节级防守热力与 10 道题库生成。
- **Day 3**：StageMirror 两类边缘微光提示（注视/语速）+ 整场回放切片；录制「AI 委员追问 → 卡壳热力 → 题库」演示；提前在主机备好 LLM 运行时并写进文档。

**惊艳点**：五个会专问统计假设和实验边界的 AI 委员，加上卡壳、填充词、眼神回避与防守热力图，精准卡答辩季，互动性与梗密度高，学生自发传播潜力极强（wow 9.2）；对高校场景与本人毕设工作流直接有用（文档仅描述通用能力，不含任何个人选题信息）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 答辩陪练季节性小众、概念不新 | 泛化到面试/汇报/演讲/教学；作为教育线切片与大赛演示 |
| 多模态评分难产品化、姿态估计误差 | 先做可解释启发式 + LLM 评分建议，不做「分数判决」；热力图定位为复盘工具 |
| 依赖 Mac LLM 运行时 | 提供纯端侧 3B 降级档与 API 可选；`offline-llm-pack` 文档化环境准备 |
| ASR 专业术语/中英混排 | 术语热词表 + 可编辑字幕 + HoloVoice 已有双语通道 |
| 真实椅子锚定/深度误差 | 手动凝视标定席位兜底；委员以信息面板为主、化身为辅 |
| 论文内容隐私 | 本地 RAG 与离线模型优先；隧道仅连本机；不上传第三方 |

**挂靠项目 / 新仓库名建议**：ASR/字幕引擎挂 **`holovoice-xr`**；离线 LLM 隧道与端侧模型挂 **`pico-space-pro-kit`**（`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`、`scripts/offline-llm-pack.sh`）；历史纪要/文献可只读挂 **`open-lark`**；新仓 **`defense-arena`**（含 StageMirror 教练模块，端口 `:9631`）。

---

### Top 10 · Living Whiteboard × BoardCanvas：真实白板的毫米级 MR 共写画布

**编号 c15 ｜ 总分 23.3/30（wow 9.1 · feasible 6.0 · value 8.2）**

- **一句话卖点**：你照常拿马克笔写，头显把整面白板矫正、矢量化并钉回原墙；远程同事用浏览器 WebXR 在同一格子里画红问号，你的新笔画实时出现，散会一键变成带责任人的飞书文档和任务。
- **目标用户**：独立游戏开发者（白板架构/关卡）、天天开会的互联网打工人与大厂产品经理、老师/教育工作者、需要远程协作的设计团队、给父母买设备的子女（家庭留言板）、PICO 大赛评委。

**核心体验流程（眼手交互）**

1. **标定板面**：戴上头显看真实白板，OpenXR 彩色相机 + Sony IMX611 dToF / Plane Tracking 检测白板四角与平面；自动检测失败时用 gaze + pinch 手动点四角；系统做透视矫正、去反光与曲面展平，建立 WorldAnchor 把数字层钉回真实板面。
2. **照常书写**：用户用马克笔在真板上写画；头显相机连续拍摄，SpatialML SecureMR/NPU 跑手写 OCR、框图/箭头/表格检测；潦草内容经 `XR_PICO_readback_tensor` 回读或送 Mac VLM 兜底；笔画保留时间序并重建为 SVG / Excalidraw 矢量节点。
3. **钉回原墙**：矢量层与笔迹按单应矩阵贴合真实板面，WorldAnchor 长期绑定；下次进入同一房间叠加历史淡色层并可继续书写。
4. **远程共写**：远程同事用浏览器（WebSpatial/WebXR 或普通 React 页面）打开房间链接，Yjs CRDT + WebRTC/LAN/Tailscale 同步批注；远程笔迹按同一 homography 贴合真实板面，在头显里以发光笔迹实时出现；远程端也能看矫正后的板面流。
5. **会议结构化**：OCR 结果与 HoloVoice 声纹分轨/转写按笔画时间序对齐，识别行动项与责任人。
6. **一键落库**：散会生成飞书文档（白板矢量图 + 转写 + 行动项）与任务；经 OpenLark 写入前先 dry-run 预览并取得明确授权；版本快照可回溯。

**技术方案**

- **感知与矫正**：OpenXR 彩色相机 + `XR_META_environment_depth`/dToF 平面；四角标定；OpenCV 透视矫正/去反光/展平；SpatialML `securemr` NPU 手写 OCR/检测（`.tflite` LiteRT，参考 `examples/spatialml-litert`）+ `XR_PICO_readback_tensor`；Mac VLM（Ollama/MLX 或核准服务）兜底潦草字。
- **矢量化**：笔画时序 → 路径/折线 → SVG/Excalidraw 元素（文字、矩形、箭头、表格）；OCR 文本层；homography 映射回板面。
- **同步**：Yjs CRDT（Y.Doc + WebSocket/WebRTC）+ 六位房间码 + mDNS；WebSpatial React 客户端（`@webspatial/react-sdk@2.0.0`，复用 `examples/webspatial-react`）/浏览器 WebXR；远程笔迹 homography 贴合。
- **锚定与落库**：PICO Spatial Anchor/WorldAnchor 持久化；`open-lark` 本地服务写文档/任务（只读默认、写入 dry-run + 授权）；HoloVoice 声纹分轨。

**MVP 范围（1–3 天）**

- **Day 1**：手动四角标定 + 拍摄一块真实白板 + 透视矫正出图 + OCR（端侧 PP-OCR/LiteRT 或 Mac VLM）+ 内容重建为 SVG 并锚回墙面显示。
- **Day 2**：时间序笔画矢量化（先支持箭头/方框/文字三类）+ 一个浏览器 React 页面经 Yjs 实时画批注并按 homography 贴回头显板面。
- **Day 3**：导出结构化 Markdown/飞书文档草稿（白板图 + 行动项，OpenLark dry-run）+ 版本快照；录制「真白板 → 矫正矢量化 → 浏览器红问号 → 一键文档」演示。

**惊艳点**：真实白板被矫正、矢量化并钉回原墙，远程同事用浏览器在同一板面实时画红问号，散会一键变成带责任人的飞书文档和任务——前后对比直观、职场课堂通用，是最能证明 MR 实用价值、硬件特性展示最充分的候选之一（wow 9.1、value 8.2）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 潦草手写 OCR/框图质量差 | 手动标定 + 多引擎（NPU OCR + Mac VLM）+ 矢量层可人工修正；MVP 选工整白板/预置内容 |
| 远程笔迹贴合真实板面的精度（漂移） | 每会话重新标定 + 锚点校验；远程批注先贴矫正图平面，MR 贴合作为增强 |
| 白板反光/曲面/复杂光照 | dToF 平面 + 去反光 + 手动四角；极端场景降级为高质量拍照矫正 |
| 多人同步冲突/网络隔离 | Yjs CRDT + 离线缓存 + LAN/Tailscale；房间码配对；WebRTC 直连失败走 WS 中继 |
| 飞书写入授权与企业数据 | dry-run + 明确授权；演示用测试文档；白板内容默认本地 |
| 持续相机拍摄的隐私与功耗 | 仅在会议/标定时段采集；本地处理；明确指示灯与停止手势 |

**挂靠项目 / 新仓库名建议**：相机/深度/SpatialML/锚点能力与 **`pico-space-pro-kit`** 文档及 `examples/spatialml-litert` 对齐；语音分轨挂 **`holovoice-xr`**；飞书落库挂 **`open-lark`**；Web 共写复用 `examples/webspatial-react`；新仓 **`board-canvas`**（头显 APK + 浏览器共写端 + Yjs 同步服务，端口 `:9630`，mDNS `_boardcanvas._tcp`）。

---

## 3. 其余候选一览表（15 个）

| 标题 | 总分 | 一句话 |
| :--- | ---: | :--- |
| Cloakfield × TideDesk：旁观者逼近时的隐私折叠与社交退潮 | 23.0 | 同事从身后走近的 0.2–0.3 秒内，整面 MR 屏墙和 Mac/Windows 实体屏同时化成中性空白，敏感窗口变为不可捕获或切到安全 Space；人走后按快照原样涨回。若对方来问话，工位退成桌边光带并挂上字幕。 |
| GazePair × GazeContext：注视行号就是编程 Agent 的上下文总线 | 22.8 | 不用贴代码或喊唤醒词：盯着报错超过一秒，或在两个函数间反复扫视，Agent 已拿到 file:line、选区、符号、git diff 和最近报错，把解释、调用链与补丁贴在视线落点，捏合即采纳并跑测试。 |
| AnchorDesk × WireDesk：坞站硬线多源屏墙与 Git 化工位布局 | 22.8 | Mac 三块 4K90 互联屏、官坞 DP/HDMI 直入的受管 Windows 或锁死设备、MS2130 UVC 设备和侧载安卓面板被钉进同一真实书桌坐标系；布局是可提交的 desk.yaml，一句「开工」两边同时一秒就位，卡顿还能逐帧定位和自愈。 |
| WalkCut × Replay Room：脚步目光剪辑与直播复盘空间时间轴 | 22.4 | 把整部片子的镜头、代理缩略图、时间码和台词铺成沿房间延伸的镜头长河，走过去就是换场，凝视卡片即跳到 DaVinci/Premiere，捏合摘镜并排；下播后录像、弹幕、字幕和 OBS 码率在同一 3D 时间轴对齐，高光自动切片。 |
| CodeTopos × Codefield：可步行的多 Agent 代码地形工地 | 22.2 | 仓库长成 3D 地形：目录是街区、文件是建筑、函数是房间、失败测试是冒烟烟囱；多个 Claude Code/Codex/Orca worktree Agent 各占工位，你把红色失败节点捏给最近的 Agent，冲突走廊和调用链实时重排。 |
| DepthSeat × RoundTable：被真实桌沿遮挡的等身空间会议 | 21.9 | 远程同事不再是漂浮贴纸：深度网格把他们锚到真实椅子上，桌沿正确挡住下半身，声音从座位方向传来，你看谁，谁的字幕和音频就聚焦；不挑会议软件，还能把三维桌回灌进普通会议。 |
| PaperTwin × ClaimTrace：真实纸面、板书与教育工作流的数字孪生 | 21.9 | 打印论文、合同、作业和板书不再只是被拍照：ETAF 毫秒近焦加 dToF 展平纸面，NPU 把手写、公式、批注和表格变成可检索层；导师盯着「97.3%」，句边自动钉出训练日志、commit 和口径不符的混淆矩阵。 |
| Spatial Eyes × FindMyDesk：Agent 的房间视觉器官与物理空间索引 | 21.8 | 头显的相机、深度和 NPU 成为 Agent 长在房间里的眼睛：它读懂餐巾纸草图、打印规格、设备面板、便签和家里证件，把修正架构、代码和箭头锚回实物；你问合同在哪，它直接在抽屉方向画出发光箭头。 |
| NotiSpace × Orbit：全生态通知的空间星环与眼神分诊台 | 21.8 | 飞书、微信、邮件、日历、PICO 侧载 App、多台 Mac 和几十个 Agent 的事件不再弹窗打断，而是按来源上下文锚成视野边缘的呼吸星点；@我和失败审批发光漂移，凝视展开，捏合即可经授权回复或续跑。 |
| Spatial Autopsy 空间解剖台：把运行中的程序剖开成 3D 调用图 | 21.3 | 排查死锁、内存泄漏或分布式 trace 时，线程是缠绕光带、锁是节点、对象是可展开面板；伸手下钻栈帧、注视变量、捏合断点，语音让 Agent 加超时并重跑，光带解开、节点转绿。 |
| FlowField × GazeCT：读眼睛、读房间、读机群状态的注意力操作系统 | 21.2 | 不是又一个番茄钟：它用原始眼动、NPU 视觉和多台 Mac/Workflow 遥测判断你是否真的心流，自动收起分心窗、静默三层通知、把 Agent 完成事件压进 digest；被打断后把光标、文件和子任务进度做成 Resume Card。 |
| MeetingStrata × RoomForge：可走回去、可检索、可落库的会议记忆地层 | 20.9 | 散会后会议室不散场：沿会议桌走一圈，每个座位浮着说话人原话和双语字幕，白板笔迹逐笔生长，共享屏回到当时页码；问一句「谁反对这个选题」，视线把你带到对应时空，捏合确认后行动项写成飞书任务。 |
| MeetingGlass × SignStage × EchoCompass：听障用户的空间无障碍协作层 | 20.9 | 房间人声、Mac/Windows 会议音频和手机通话被熔成贴在每个人或视频瓦片上的双语字幕；听不到的敲门、警报、铃声在真实声源位置漾开光效；你打手语，同事网页实时出字并朗读，对方说话时身边还有手语 Avatar。 |
| SameStage × FaderRoom × PaperScore：音乐人空间谱台、琴房与混音台 | 19.3 | 手抄谱被 dToF 展平并光学识谱成可播放、可移调的 MusicXML；异地学生用浏览器进入同一空间琴房，共享批注谱、看见手型骨架和 MIDI 错音；混音师伸手推动真实 DAW 通道条，远程制作人在第 32 小节钉下时间码意见。 |
| Security Holodeck：可走查、可取证、可响应的空间安全作战台 | 17.6 | 把污点攻击路径、物理评估证据、社工会议信号和多机应急时间线放进同一房间：沿红色 kill-chain 走查代码并让 Agent 跑 PoC；机房证据带哈希链，凌晨告警可凝视跳入终端、捏合隔离失陷主机。 |

> 备注：本表按总分降序，同分按融合评审的「现有栈复用度 + 3 天闭环确定性」排序（`GazePair` 与 `AnchorDesk` 同为 22.8，前者是 c1/c9 的上下文总线切片、复用 GazeDrop 交互更直接列前；`DepthSeat` 与 `PaperTwin` 同为 21.9，前者与 c15/c22 共用深度锚点栈列前；`Spatial Eyes` 与 `NotiSpace` 同为 21.8，后者与 c1/c2 的事件面同源列前；`MeetingStrata` 与 `MeetingGlass` 同为 20.9，前者与 c15 落库链更近列前）。REST 中多个候选是 Top 10 的切片或延伸：`Cloakfield`（c19）是 c2 审批卡与 c6 屏墙的隐私联动层；`GazePair` 是 c1/c9 的 gaze 上下文总线；`AnchorDesk`（c5）是 c6/c7 的标定与布局 manifest 上游；`CodeTopos`/`Spatial Autopsy` 是 c1 的代码地形与调试深化；`DepthSeat`/`MeetingStrata`/`MeetingGlass`/`PaperTwin` 构成 c15/c22 之外的会议、无障碍与纸面文档线；`NotiSpace`/`FlowField` 是专注与通知层；`WalkCut`/`SameStage`/`Security Holodeck` 分别面向创作、音乐与安全垂直场景。

---

## 4. 组合与落地路线建议（赛期视角）

1. **先定公共契约（Day 0，半天）**：冻结四套协议——**Workflow 舰队事件契约**（`run/node/event/cost/checkpoint` NDJSON + 动作映射 `spacepro` MCP，c1/c9/c23 共用）、**空间窗与标定 manifest**（`window/anchor/calibration/layout` JSON，c6/c7 与 REST `AnchorDesk` 共用）、**Consent Broker 审批 schema**（`intent/diff/factors/audit`，c2 被全卷写动作复用）、**GazeDrop `.agctx.json` 交接胶囊**（已是现成 v1.0 标准，c1/c4/c9/c23 共用）。所有新点子只做协议的皮肤或适配器。
2. **冠军主攻（3 天）**：**c1 SwarmOrchestra** 做完整单舰队闭环并录制主演示视频。它对 journal/worktree/spacepro/GazeDrop 链路复用度最高、第一帧奇观与用户正在实践的方法论完全同构；一台头显 + 一份测试 Workflow 即可保证评委看懂。实现上本身就按本卷主张拆成原子 Workflow：采集适配器、DAG 渲染、眼动交互、续跑/交接各一个可并行小任务，及时多开、各自迭代。
3. **屏幕与输入底座并行（可由另一成员/Agent 同期推进）**：**c6 WindowNebula** 先交付 Mac-only 4–6 窗高质量 MVP，**c7 AirPointer** 交付四点标定 + 捏合点击 KVM；二者共用标定 manifest 与 WS 事件协议。这是受众最广的日常底座，也是跨设备卷窗舰队簇的生产力分支，适合作为赛后开源旗舰。
4. **中文办公爆款（3 天切片）**：**c3 GhostHand** 只保 2–3 个 App 的可信演示（读 UI 树 → 草稿 → 金色审批环），同步把 `android_ui_dump/screenshot/input` MCP 开源；演示用测试账号与模拟数据，验证码/人脸/滑块现场转人工。
5. **信任与专注打包叙事**：**c2 GazeSign** 作为所有写路径的统一门禁先接 Claude Code hooks 与一个 spacepro 写工具；REST `Cloakfield` 做旁观者隐私折叠联动；`NotiSpace`/`FlowField` 作为通知分诊与心流层后置，共用同一事件总线。
6. **会议文档教育线（各 1 天切片）**：**c15 Living Whiteboard** 出「标定 → 矫正矢量化 → 浏览器 Yjs 共写 → 飞书草稿」主线；**c22 Defense Arena** 出「3 委员 + 语音追问 + 热力题库」主线；二者共用深度/锚点/ASR/RAG 栈，REST `DepthSeat`/`MeetingStrata`/`MeetingGlass`/`PaperTwin` 是后续延伸。
7. **自举乘数与统一纪律**：**c4 ForgeLoop** 既是候选也是生产方式——用它的「Agent 写码 → 无线装机 → 截图/场景树/无障碍树回喂 → gh PR 附验收视频」链路生产本卷 App；**c9 GazeReview** 用来审这些 Agent PR；**c23 BeltAgent** 提供移动监督形态。统一安全合规叙事：只读默认、写操作分级确认、高风险空间签名、审计只增、凭据零明文进头显/录屏；演示环境一律测试账号、模拟数据与 dry-run，不触碰真实凭据、企业数据与个人信息。

---

## 5. 主要公开依据（仓库、平台与协议）

- `Boulea7/pico-space-pro-kit`：README、`skills/spacepro/SKILL.md`（命令组、64 项 MCP 工具 / 36 项只读、CLI 信封与退出码、八条安全铁律）、`skills/spacepro-zero-to-hero/SKILL.md`（八仓自动配置）、`internal/{adb,cast,captions,gazedrop,mcp,mac,netdeck,offline,system,wireless,xr}`、`tools/spatial-lint/cli.mjs`（CE-001–CE-016、SP-* ergonomics、16 KB ELF `0x4000`、`PXRC-Package-R1001`、SP-ANDROID-003/004、SP-WEBSPATIAL-001）、`scripts/{offline-llm-pack,verify-all-repos,bootstrap-tailcat,install-gaming-apks}.sh`、`examples/{webspatial-react,spatialml-litert,display-cadence}`；`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`（三块 4K90 互联屏现场记录、第四块创建返回 −1、`spacepro mac display-check`）、`docs/MAC_DISPLAY_CHECK.md`、`docs/WIRELESS_AND_NETWORKING.md`（四层桥、`spacepro-sshd :2222`、tailcat 无中心 WireGuard）、`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`（15 GB RAM、Shared Space MemAvailable≈4.25 GB、Qwen2.5-3B Q4 RSS 2.3–2.8 GB、llama.cpp/FastRPC 对策、USB-C NCM/AX88179、7000mAh/54.32Wh）、`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`（170+ OpenXR 扩展、`XR_EXT_eye_gaze_interaction`/`XR_PICO_eye_tracking`、`XR_META_environment_depth`、IMX611 dToF、`XR_PICO_secure_mixed_reality`/`XR_PICO_readback_tensor`、72–90 Hz）、`docs/CONTROLLERS_AND_TRACKERS.md`（26 关节手追踪、眼动权限、HyperSense）、`docs/APP_FUNCTIONS_CATALOG.md`（14 包 294 项 App Functions、`com.picoxr.qrcode`）、`docs/SPATIAL_DEV_ROUTES.md`（PICO Spatial SDK `com.pico.spatial:bom:6.3.4`、`@webspatial/react-sdk@2.0.0`、Unity `com.bytedance.pico.xr 6.3.2`）、`docs/PITFALLS_AND_HARDWARE_BUGS.md`（phantom 进程上限、Spatial Compose WebView 冻结与 `SpatialVisibleWebView` 对策、scrcpy 音频劫持、PICO Connect 麦缺陷）、`docs/AGENT_ONBOARDING_PLAYBOOK.md`（三伴侣服务端口与八仓清单）。
- `Boulea7/gazedrop-xr`（`:9499`）：凝视投递、`gazedrop://beam` 深链、`ContextCapsule`（`.agctx.json` v1.0：`repoName/branch/gitDiffStat/keyFiles/fileExcerpts/promptIntent/targetAgent/redactions`）、X25519 四符文同意门与 SHA-256 回执、StageTracking 眼射线求交与稳定驻留/捏合确认量产代码。
- `Boulea7/holovoice-xr`（`:9488`）：前台麦克风守护、sherpa-onnx（TEN-VAD / SenseVoiceSmall / CAM++）、说话人锚定离线双语字幕 WS。
- `Boulea7/netsight-mr`（`:9477`）：netdeck-bridge 协议（mDNS `_netsight._tcp`、六位配对、scope、anchors、actions、`confirm_token`）。
- `Boulea7/neon-coaster-xr`：空间游戏与眼手交互/计时/美术模板。
- 同机生态仓库 `persona`、`buffin`、`open-lark`：被 `scripts/verify-all-repos.sh` 列为八仓生态、被 `spacepro offline tunnel --profile persona|buffin|openlark` 集成；分别为本机 AI Agent 会话的空间客户端与 relay（日志/diff/工具调用/审批流）、飞书替代客户端（本地只读服务与写入授权流程）。
- PICO 官方公开资料：PICO Space Pro / B3110 / SM8850P / PICO OS 6 / Android 16、PICO Spatial SDK 6.3.4 / Spatial Compose（Tracking Pack `EyeTrackingProvider`/`HandTrackingProvider`/`WorldTrackingManager`、Cloud Crystal 设计系统）、OpenXR 扩展与权限（`EYE_TRACKING`、`ETFR`、`HAND_TRACKING`、`SPATIAL_DATA`）、SpatialML（SecureMR NPU、readback 张量、LiteRT/QNN `.tflite`）、WebSpatial 2.0 与 Chromium M138 Web App Runtime、PICO Connect 多虚拟屏与 `@picoxr/pico-cli@1.0.0` app-function、官方拓展坞 DP/HDMI/全功能 USB-C 输入。
- Apple / Microsoft / Google 公开机制：macOS ScreenCaptureKit（`SCShareableContent`/`SCWindow`/`SCContentFilter`）、CGEvent / `CGWarpMouseCursorPosition` / Accessibility（`AXIsProcessTrusted`）、`NSPasteboard`、LaunchAgent；Windows Graphics Capture / DXGI、`SendInput`、UI Automation、Win32 窗口管理；Android `AccessibilityService`、`InputMethodService`、`AutofillService`、`uiautomator`、`MediaCodec`、前台服务、phantom process 限制、Android 16 16 KB 对齐；Yjs/CRDT、WebRTC、mDNS/DNS-SD、WebSocket、tree-sitter/LSP；sherpa-onnx、Piper/Kokoro TTS、llama.cpp、LiteRT-LM、Ollama/MLX、GitHub CLI。
