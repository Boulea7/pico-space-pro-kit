# AI 原生 XR 领域头脑风暴：端侧小模型、看见你所见的视觉 Agent、语音操控 Claude Code/Codex、Agent 上下文跨设备流转与空间多 Agent 指挥台的 PICO Space Pro 机会清单

> 领域：**AI 原生 XR —— 端侧小模型与 NPU 感知、「看见你所见」的第一人称视觉 Agent、语音操控 Claude Code/Codex、Agent 上下文在设备间流转、空间里的多 Agent 指挥台**
> 目标设备：**PICO Space Pro（B3110 / Qualcomm SM8850P / PICO OS 6 / Android 16；计算单元 + 眼镜分体；眼手交互为主，手柄与腰带配件）**
> 成文日期：2026-12-04
> 资料边界：仅基于公开仓库（`Boulea7/pico-space-pro-kit`、`Boulea7/gazedrop-xr`、`Boulea7/holovoice-xr`、`Boulea7/netsight-mr`、`Boulea7/neon-coaster-xr`）、本仓库 `docs/` 公开文档（含调研底稿 `docs/research/claude-sweep/agent-xr.md`）、PICO 官方公开开发者文档与公开开源项目资料；不含任何个人信息、内网地址、设备别名、序列号或凭据。文中多机一律以「多台 Mac / Windows 主机」泛指，个人 Workflow 运行面以「本机编排器与 NDJSON 日志」泛指。
> 评分来源：AI 原生 XR 领域围绕五条主线的原始候选经合并去重为 20 个成案（Top 10 融合簇 + 其余 10 候选）；Top 10 融合簇合计吸收 92 个原始点子（最大簇 c9 合并 21 个），由 PICO 系统工程师、硬核极客、重度程序员、独立游戏开发者、开源维护者、B 站科技 UP 主、visionOS 设计师、应用商店编辑、大赛评委、打工人、听障用户、大学生、主机玩家、安全研究员等角色加权评审后的融合排序。本卷与同目录 `productivity.md`（生产力办公卷）、`devtools-cli.md`（开发工具卷）、`cross-device.md`（跨设备卷）、`media.md`（媒体卷）共用同一套设备事实与协议契约；簇编号（c1–c13）沿用融合评审原始编号，Top 名次按总分重排，为本卷内部编号。

---

## 0. 领域洞察：AI 原生 XR 的主角不是「空间里的 App」，而是「长出眼睛、耳朵和手的 Agent」

过去两年的 XR 应用叙事是「把 2D App 搬进空间」——更大的屏、更自然的窗、更沉浸的游戏。但 2026 年的 Agent 浪潮把问题倒了过来：**Claude Code、Codex 这类 Agent 已经有了推理、工具调用和长程执行能力，缺的不是更强的对话框，而是感知物理世界的器官、表达意图的高带宽通道、以及多 Agent 并行时的监督界面。** PICO Space Pro 恰好是一台把这三件事一次性备齐的设备：量产验证的原始眼动与 26 关节手追踪、彩色透视相机 + dToF 深度 + 场景理解、Hexagon NPU 上的 LiteRT/SpatialML 与端侧 3B 模型、全权 Android 16 的 ADB/侧载能力、以及与 Mac/Windows 主机之间成熟的无线桥和 MCP 控制面。本卷的 10 个 Top 点子全部围绕一个判断展开：

> **XR 对 AI 的价值，不是给 Agent 一个新皮肤，而是给 Agent 第一人称的眼睛、嘴和手；AI 对 XR 的价值，是让头显里的每一个空间对象都成为可对话、可诊断、可执行的 Agent 输入与输出。**

这个领域有四个结构性反转，也是本卷机会的四条主线：

1. **感知反转：头显从「显示终端」变成 Agent 的第一人称感官。** 传统视觉 Agent 靠用户截图或摄像头拍照，视角是第三人称、无深度、无注视对齐。Space Pro 的 `XR_EXT_eye_gaze_interaction` + `XR_PICO_eye_tracking` 提供高帧率眼射线，彩色透视相机（HoloVoice 已在零售机跑通 Camera2 原始帧与面部/口型相关路径）、`XR_META_environment_depth`（Sony IMX611 dToF）与 Plane/Mesh Tracking 提供米制深度和平面。把「注视点对齐的裁剪帧 + 该射线的深度采样 + 眼射线原点方向」作为一个视觉工具注册给 Claude，Agent 看到的就是「你正在看的东西」——红灯、报错屏、松线、发烫的板子、白板草图——并且能把标注按深度钉回真实物体。这是手机、桌面和 visionOS（不给第三方 App 相机权限）都无法完整复制的独占优势，也是 Top 1 Argus 共眼的护城河。
2. **交互反转：眼手负责「指、选、批」，语音负责「说清意图」，MCP/SSH/ADB 负责「动手」。** 头显内物理打字成本高，而一篇实测与研究都支持的结论是：口述能传递比打字完整约 4 倍、含更多推理的上下文（语音编程对跨文件时序假设类任务尤其有效）；眼动 + 捏合则是最高效的选择与审批通道。HoloVoice 的离线 sherpa-onnx 栈（TEN-VAD / SenseVoiceSmall / CAM++ 声纹聚类）已经在零售机交付流式双语字幕与说话人空间锚定；`spacepro` 的 64 项 MCP 工具（36 项只读）、四层无线桥（USB/无线 ADB `127.0.0.1:15555`、`spacepro-sshd :2222` 支持 `ssh -R`、tailcat 回环）和 ADB 全权限，让「语音意图 → Mac 上 Claude Code 构建/诊断 → MCP/SSH/ADB 执行 → 截图读日志回验」成为现成闭环。Top 2 铸镜厂、Top 3 GazeCode、Top 7 在场纪要桥都是这条交互链的不同切面。
3. **上下文反转：Agent 的会话、diff、断点和「当时注视的现场」必须能凝成胶囊，在头显、多台主机与他人设备间流转。** 2026 年的真实工作流是多机、多运行时（Claude Code/Codex/…）、多会话并行；GazeDrop 已发布的加密上下文胶囊（`.agctx.json` v1.0、X25519 握手、mDNS/配对码、四符文同意门、SHA-256 回执）证明了「空间投递上下文」的协议可行。把胶囊从「文件摘录」升级为「活胶囊」（会话 id、git 状态、日志断点、注视关键帧、持久锚点），接收端一键续跑、跨厂商接力、钉在房间锚点或投给他人，是本卷落地路径最短、协议杠杆最大的一条（Top 4 Context Capsule，feasible 9.0 全卷最高）。
4. **编排反转：几十路 Agent 需要的不是又一个网页 dashboard，而是锚定物理现场的空间指挥台。** 调研底稿 `claude-sweep/agent-xr.md` 已用 JarVS（visionOS 空间 VSCode + 多 worktree 窗口，¥58 买断）、Multiplex（Apache-2.0 的 tmux/herdr 舰队瓦片墙，原生识别 6 种 Agent CLI 的权限/提问状态）、Desklings（Claude Code 14 事件 hooks → loopback daemon → TLS-PSK WebSocket → 每个会话一个桌面机器人的完整开源架构与状态语言）和一位开发者五 Agent VR 监看 3–4 小时的一手实践，证明「多 Agent 空间态势感知 + 快速审批/叫停 + diff 审阅」是已被验证的品类，而 PICO 平台截至 2026-12-04 没有同类供给。Claude Code 官方 Hooks（30+ 生命周期事件、HTTP hook、stdin JSON 含 `session_id/transcript_path/cwd`、`PermissionRequest` 可代答）、`~/.claude/projects/**/*.jsonl` 转录与 tmux `capture-pane/send-keys` 构成收敛的技术三件套；Persona/Buffin 的 PICO 客户端已有会话列表、diff、审批与终端接管。Top 6 Swarm Deck 要做的是把这些平面工作台升级为「长在真机上方的发光工位与 3D DAG」，Top 9 眼神评审庭则把多 Agent 对抗审 PR 做成可凝视裁决的戏剧法庭。

PICO Space Pro 持有这四条线所需的全部已核验牌：

- **开放感知栈**：原始眼动（`XR_EXT_eye_gaze_interaction`/`XR_PICO_eye_tracking`）、26 关节手追踪、彩色 Camera2、dToF 深度与平面/网格、`XR_PICO_secure_mixed_reality` + `XR_PICO_readback_tensor` 的 NPU 张量回读；`examples/spatialml-litert` 已验证 SpatialML 直接跑 LiteRT `.tflite`（QNN NPU JIT）与 `pico-cli spatialml pipeline` 模型管线。
- **端侧算力分层**：SM8850P 的 Hexagon HTP NPU + Oryon CPU；Shared Space 活跃多窗 MemAvailable 约 4.25 GB，`Qwen2.5-3B-Instruct Q4_K_M`（文件约 1.96 GiB、RSS 2.3–2.8 GB、`-c 4096` + q8_0 KV）是安全档端侧指令模型，`HY-MT1.5-1.8B Q4`（约 1.5 GB）可与语音全套（约 0.55 GB）并跑；难例与强推理经 `spacepro offline tunnel` 反向隧道调 Mac 侧 Ollama/MLX/Claude。
- **Agent 优先控制面**：`spacepro` 静态 Go CLI + 64 项 MCP 工具（读写分级、`--dry-run/--confirm`、统一信封与退出码、默认脱敏）；`xr capture-shot/capture-video/scene-inspect/a11y-audit/interact/soak-test/input-probe`、`offline sideload`（split APK + 16 KB ELF 预检）、`gaming uvc-check`、`cast flv-start`（4K HTTP-FLV `:3342`）；`tools/spatial-lint` 约 30 条空间 UI 规则。
- **三个已在零售机运行的伴侣服务**：GazeDrop `:9499`（凝视投递 + 加密胶囊 + 眼射线求交/驻留/捏合量产代码）、HoloVoice `:9488`（离线 ASR/声纹/说话人锚定字幕）、NetSight `:9477`（mDNS `_netsight._tcp` + 配对 + anchors/actions/confirm_token 的空间设备协议）；`offline tunnel --profile persona|buffin|openlark` 已把 Persona/Buffin/OpenLark 生态接入反向隧道。
- **稀缺视频输入与官方 Agent 生态**：官方拓展坞 DP/HDMI/全功能 USB-C 系统级视频输入（`DP_IN0/DP_IN1` 扩展已核验），全功能 USB-C Host 上 MS2130 类 UVC 采集棒内核支持已核验；`@picoxr/pico-cli@1.0.0` 自述为「AI toolchain and multi-agent orchestration framework for spatial computing」，`PICO-Intelligent-Plugins` 为 Claude Code 等 13 种 CLI Agent 宿主提供 MCP/Skill 插件，Vibe Lab 是「first XR store for vibecoded apps」——本卷的铸镜厂本身就可以用这条官方链路自举分发。

**因此本卷的机会排序遵循三条判据**：

- **独占传感器优势决定上限**：Argus（c4）把注视对齐裁剪帧、深度与眼射线做成 Claude Code 的第一人称透视视觉工具，最能独占 Space Pro 的眼动+深度+相机组合，硬件排障与创客场景高频且演示冲击力最高，列 Top 1。
- **协议复用度与 3 天闭环确定性决定赛期生死**：Top 10 全部能挂靠 `spacepro` MCP/CLI 契约或 GazeDrop/HoloVoice 既有协议；Context Capsule（c8）是在已发布胶囊上的小增量，feasible 9.0；铸镜厂（c1）的 scaffold/sideload/capture-shot/logcat 自检就是本仓日常流程。
- **30 秒可懂的名场面决定传播**：红灯/松线/报错屏被 Agent 诊断并把箭头深度钉回实物（Argus）、说一句话当场造出并侧载空间 App（Forge）、盯住代码行口述改码凝视批 Diff（GazeCode，wow 9.6 全卷最高）、白板草图长成可跑仓库并锚回白板（白板炼金，wow 9.5）、多 Agent 在 3D 代码墙对抗审 PR 凝视敲槌（眼神评审庭）——都是一眼看懂、捏合即改、改完回验的演示。

一个贯穿性判断：**Argus 共眼是本卷的感知旗舰与开源感知桥**，它向任意 Claude/Codex 注册「第一人称透视视觉工具」，可被其余所有点子复用（白板炼金的草图理解、外接义眼的屏显理解、QA 蜂群的视觉判崩、纪要桥的板书抓拍都是它的输入适配器）；**铸镜厂 Forge 是产能底座与比赛主叙事**，既是候选也是生产方式——本卷其他点子的 MVP 都可以用「Agent 写码 → 无线装机 → 截图/场景树/无障碍树/日志回喂 → gh PR 附验收视频」的链路生产；**GazeCode 是交互旗舰**，但必须正视「第三方 App 拿不到 PICO 互联原生虚拟屏几何」的硬约束，走自有代码面板 + Mac 桥接的强演示路径；**Context Capsule 是协议杠杆**，与跨设备卷的胶囊/接力簇同源；**Swarm Deck 是平台野心**，3 天只做 3–5 个真实会话的状态墙与审批切片，完整编制台后置。所有写、推、删、付款动作统一走「只读默认 + 分级确认 + 短 TTL 令牌 + 只增审计 + 执行后回验」的人在回路门禁，演示一律使用测试账号、模拟数据与 dry-run。

---

## 1. 评分方法

每个点子按三个维度各打 0–10 分，**总分 = 三项之和（满分 30）**：

| 维度 | 含义 |
| :--- | :--- |
| **wow（奇观/传播）** | 第一帧视觉冲击、短视频可信度、跨圈传播力、评委记忆点 |
| **feasible（3 天可行性）** | 对现有公开仓库栈的复用度、API/SDK 成熟度、硬件依赖、真机验证状态 |
| **value（用户/生态价值）** | 真实人群频次与痛点强度、比赛创新分、开源生态杠杆、付费/上架前景 |

下文 Top 10 按总分降序；同分按融合评审的「现有栈复用度 + 3 天闭环确定性 + 不可替代性」排序（c2 与 c8 同为 25.6：c2 的 wow 9.6 为全卷最高、是眼手+语音+凝视审批最完整的「未来编程」名场面，列 Top 3；c8 的 feasible 9.0 为全卷最高、3 天最有把握做出可上手版本，列 Top 4）。每个点子给出评分明细、卖点、用户、眼手体验流程、技术方案、1–3 天 MVP、惊艳点、风险对策与挂靠/新仓建议。

---

## 2. Top 10 点子详案

### Top 1 · Argus 共眼：Claude Code 的第一人称透视眼睛

**编号 c4 ｜ 总分 26.4/30（wow 9.4 · feasible 8.0 · value 9.0）**

- **一句话卖点**：戴上头显，红灯、报错屏、松线、发烫的板子都是 Agent 输入；它经 SSH/ADB 诊断动手，把箭头标签按深度钉回真实物体，逐步验收。
- **目标用户**：PICO 系统工程师与 XR 开发者（真机排障）、硬件/嵌入式创客与电子爱好者（接线、LED 码、串口/板子）、硬核极客与家庭实验室玩家（变砖设备、网络设备）、重度程序员（把物理现场纳入 Claude Code 上下文）、B 站硬件/AI 双圈 UP 主；Argus 的感知工具契约也是本卷其余视觉点子的公共器官。

**核心体验流程（眼手交互）**

1. **戴上即开眼**：进入 Argus 空间会话（Spatial Compose Full Space 或 WebSpatial 面板 + 常驻感知服务）。首次用桌面/板面四点标定把眼射线、Camera2 画面与 dToF 深度对齐（复用 `examples/tracing-table` 三点/四点标定与 `examples/spatial-measure` 的平面射线几何），标定结果存为会话 manifest 并可用 WorldAnchor 持久化。感知服务默认**按需取帧**：只有 Agent 调用视觉工具或用户凝视触发时才采集，取景框边缘有明确录制指示。
2. **凝视即取景**：用户看向工作台上的故障物（一颗红色 LED、一块报错的屏幕、一根松动的线、一块发烫的开发板）。高帧率眼射线（`EyeTrackingProvider`/`XR_EXT_eye_gaze_interaction`）与深度求交得到注视点 3D 坐标；服务把注视点投影到 Camera2 图像，裁出以注视点为中心的对齐裁剪帧（建议 640×640 或按视角自适应），连同眼射线原点/方向、命中深度、平面法向、时间戳组成一个 `gaze_frame` 视觉包。
3. **端侧分诊、难例卸 Mac**：裁剪帧先经端侧 SpatialML/LiteRT 模型（NPU）跑检测/OCR/小分类（LED 颜色与闪烁、丝印、屏显文字、连接器类型）；低置信或需要推理的难例，把裁剪帧 + 深度元数据经 `spacepro offline tunnel`/USB-C 反向隧道送 Mac 上的 Claude 多模态视觉工具。Claude 以注册的 MCP 工具（`argus_gaze_crop`、`argus_scene_snapshot`、`argus_depth_probe`）主动「看」，并可要求换视角或放大。
4. **诊断与动手**：Claude 结合视觉证据与既有工具链诊断——经 `spacepro` MCP/CLI 走 ADB 读头显/安卓设备 logcat 与状态、经 `spacepro-sshd :2222`/SSH 登录 bench 主机读串口日志/跑诊断命令、经 ADB 操作被测安卓设备；动作遵循 observe→act→verify：每一步动作后重新取帧/读日志回验。高危动作（刷写、断电、删除、支付）转 Argus 审批卡，凝视 + pinch 或语音确认，物理按键类操作提示由人按。
5. **标签钉回实物**：诊断结论以空间标注层呈现——箭头、方框、文字标签（「红灯=电源未就绪」「此连接器接触不良」「此处温度异常」）通过 `argus_annotate` 用第 2 步的深度/锚点坐标钉在真实物体表面，随头部运动稳定贴合、被前景正确遮挡；用户走近可看标签详情与证据帧，拉远看整桌诊断图。
6. **逐步验收与沉淀**：每修复一步，Argus 自动重拍同一注视区域对比（灯色变化、屏显恢复、温度/日志），在标签上打勾或红叉；会话结束导出带时间轴、裁剪帧、深度锚点与动作账本的 Argus 卷宗，可经 GazeDrop 胶囊投给他人或归档为开源感知桥的示例。

**技术方案**

- **头显感知服务**：新仓 `argus-eye-xr` 的 Kotlin/Android 常驻服务（或并入 `pico-space-pro-kit` 的设备端 companion APK）。相机走 Camera2（HoloVoice 已在零售机验证原始帧可取）；深度与平面走 OpenXR `XR_META_environment_depth`/Spatial SDK `WorldTrackingManager`、Plane/Mesh Tracking；眼动走 `XR_PICO_eye_tracking` + `XR_EXT_eye_gaze_interaction`。凝视对齐裁剪用「眼射线→深度命中点→相机外参投影」的几何链；相机与空间追踪并发、权限与帧率需真机实测（列入 Day 1 风险 spike）。
- **端侧模型**：`com.pico.spatial.ml:securemr` + `readback` 跑 LiteRT `.tflite`（QNN NPU），检测可用 Pipeline Zoo/自训小模型（LED/连接器/屏幕区域），OCR 用 LiteRT 版 OCR 模型或端侧文字检测+识别；短分类/读数可叠加 `Qwen2.5-3B-Instruct Q4_K_M`（RSS 2.3–2.8 GB，严守 Shared Space 约 4.25 GB 红线，`-c 2048/4096` + q8_0 KV）。模型管线验证直接复用 `examples/spatialml-litert` 与 `pico-cli spatialml doctor/pipeline`。
- **Mac 侧视觉工具与动作面**：在 `pico-space-pro-kit` 新增 `internal/argus` 与 `spacepro argus gaze-frame|snapshot|depth-ray|annotate|session` 命令组及 `spacepro_argus_*` MCP 工具（沿用 64 项工具的信封/退出码/读写分级/脱敏）。MCP server 以 `--allow-write` 暴露动作工具给 Mac 上的 Claude Code；视觉包经本地 WS/HTTP 或既有 FLV/截图通道传输，难例由 Claude 多模态直接读裁剪图。动作不新造语义，全部映射到既有 `spacepro xr *`、ADB shell、`spacepro-sshd`/SSH 与 `spacepro offline tunnel`。
- **空间标注**：标注数据结构 `{id, type: arrow|box|label, anchorId|worldPose, depth, text, evidenceFrameRef, status}`；渲染用 Spatial Compose 面板/自绘 3D 标注或 WebSpatial + Three.js，深度测试保证贴物；锚点用 WorldAnchor 持久化，失效时清除并提示重新标定（与描图桌同一套失效处理）。
- **安全与隐私**：采集默认按需、带指示灯与停止手势；帧在送 Mac 前经 `internal/redact` 脱敏（密钥/屏幕敏感串）；动作白名单 + 分级确认 + 只增审计；录屏/公开素材零凭据。

**MVP 范围（1–3 天）**

- **Day 1（感知切片）**：侧载最小 Argus APK，跑通「眼射线求交 + Camera2 取帧 + 深度采样 → 生成注视对齐裁剪包 → WS 推到 Mac」；移植 GazeDrop 的稳定瞄准/dwell 逻辑与 tracing-table 的标定几何；在工作台用 3 个预置故障物（红/绿 LED、一块显示报错的屏、一根松线）验证裁剪对齐误差可接受。
- **Day 2（视觉工具闭环）**：Mac 侧实现 `argus` MCP 工具并注册给 Claude Code；完成「抓拍 → Mac Claude 视觉诊断 → 经 MCP/SSH/ADB 执行一个真实动作」的单闭环（例如诊断一个侧载 App 的崩溃：看屏显/现场 → `logcat -d` 抓 FATAL → 给出修复或重启动作并执行）。
- **Day 3（钉回实物与验收）**：实现深度钉标签 + 修复前后同区域重拍对比 + 审批卡；录制 60–90 秒主演示（凝视红灯 → Agent 诊断供电/接线 → SSH/ADB 动手 → 箭头标签钉回板子 → 重拍变绿打勾），跑通 30 分钟无崩溃。

**惊艳点**：「给 Claude Code 装第一人称透视眼睛」一句话就有传播力；红灯、松线、发烫板子被诊断并把箭头按深度钉回真实物体的画面辨识度极高，硬件圈与 AI 圈双通吃，是全卷最能独占 Space Pro 传感器组合、比赛演示冲击力最高的切片（wow 9.4、value 9.0）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 凝视裁剪与相机/深度的标定误差、Camera2 与空间相机并发取流冲突 | Day 1 先做几何 spike 与并发实测；提供四点手动标定 + 凝视点放大预览；裁剪留余量（ROI 大于注视点）；失败降级为「头部朝向 + 手动捏合取景」 |
| 端侧检测/OCR 模型在真实光照/角度下不准 | 端侧只做高置信分诊，低置信一律送 Mac VLM；MVP 选预置、工整、高对比目标；模型可热替换（LiteRT pipeline JSON） |
| 持续相机采集的隐私与功耗 | 默认按需取帧、明确录制指示、停止手势；仅会话时段采集；本地处理优先；帧脱敏后才出设备 |
| Agent 经 SSH/ADB 动作误伤硬件或主机 | 只读诊断默认；写/刷/断电类分级确认 + Argus 审批卡；物理操作由人执行；动作账本 + 执行后回验；高危命令黑名单 |
| 标注漂移/锚点失效 | 每会话重新标定 + 锚点校验；标注先贴当前深度平面，漂移超阈值提示重标定；WorldAnchor 持久化 + 失效清除 |
| 与 devtools 卷 Spatial Vision/Bench Eye 边界重叠 | Argus 定位「Claude 的第一人称注视视觉工具」，复用 `internal/vision` 的场景树与 `internal/bench` 的输入源；Argus 是 gaze-aligned 感知与工具注册层，Spatial Vision 是米制场景 DOM，Bench Eye 是 HDMI/UVC 台架 |

**挂靠项目 / 新仓库名建议**：感知/工具契约并入 **`pico-space-pro-kit`**（新增 `internal/argus`、`spacepro argus ...` 与 `spacepro_argus_*` MCP，与 `internal/vision`、`internal/bench` 共用几何与脱敏）；头显感知与标注客户端新仓建议 **`argus-eye-xr`**（包名 `dev.argus.eye`，Spatial Compose）；相机路径参考 **`holovoice-xr`** 的 Camera2 实践，标定/深度复用本仓 `examples/tracing-table`、`examples/spatial-measure` 与 `examples/spatialml-litert`；动作面复用 `spacepro` MCP/SSH/ADB；卷宗交接复用 **`gazedrop-xr`** 胶囊。

---

### Top 2 · 铸镜厂 Forge：一句话造空间 App，演示炼 Skill

**编号 c1 ｜ 总分 26.0/30（wow 9.0 · feasible 8.0 · value 9.0）**

- **一句话卖点**：说一句想要的空间工具，Agent 当场写好并侧载进头显，边试边改；演示一遍流程，还能炼成可复用技能。
- **目标用户**：独立游戏开发者与从 visionOS 迁移的设计师、PICO 系统工程师与应用开发者、开源项目维护者、B 站「AI 给自己造 App」类 UP 主、PICO 开发者大赛参赛者与 Vibe Lab 首批创作者；Forge 流水线同时是本卷其余九个点子的产能底座。

**核心体验流程（眼手交互）**

1. **一句话立项**：在 Forge 空间面板用语音（HoloVoice 离线 ASR，PTT → 可编辑转写）或凝视 + 虚拟键盘/外接键盘输入一句话需求；也可直接接收 GazeDrop `.agctx` 胶囊里的需求。Forge 把意图匹配到模板（空间面板工具 / 凝视交互小应用 / WebSpatial React 场景），pinch 确认后为每个想法建独立 git worktree 与隔离 QA 实例。
2. **模板生成工程**：流水线调用 `spacepro xr scaffold` 生成 Spatial Compose（Kotlin，BOM 6.3.4）或 WebSpatial（`@webspatial/react-sdk@2.0.0`）工程骨架，预置眼动/手追权限、Full Space stage、空间 lint 基线与验收脚本；Mac 上的 Claude Code/Codex 经 `spacepro` MCP 与 SSH 桥在 worktree 内填充功能代码。
3. **自动质检与装机**：提交前跑 `node tools/spatial-lint/cli.mjs --strict`（CE/SP 规则、16 KB ELF 对齐、包规范）；`spacepro offline sideload` 无线安装 split APK（自动 16 KB 预检），WebSpatial 工程用 `spacepro xr webspatial-dev` 直跑；装机排队由设备锁串行化，多个想法可并行构建、串行验收。
4. **截图读日志自检迭代**：`spacepro xr capture-shot --spatial` 回传空间截图、`capture-video --duration 12 --preview-gif` 录交互；`xr scene-inspect` 读场景树、`xr a11y-audit` 读无障碍热区、`xr soak-test` 的 logcat 扫描抓 FATAL/ANR。截图（多模态）+ 两棵树 + 日志组成修复上下文回喂 Agent，限 ≤3 轮修复布局/热区/崩溃。
5. **人眼手终验**：头显里打开成品，用户用真实 gaze + pinch 走核心路径（或先看自动验收 GIF）；不通过则凝视问题区域 + 语音批注，回喂下一轮；通过后 `gh` 开 PR，描述内嵌前后截图、验收录屏、lint/soak 报告与轮次记录。
6. **演示炼 Skill**：用户把「我是怎么演示/调试这个 App 的」完整手眼轨迹、语音指令与命令序列录下来（`capture-video` + `examples/controller-tracker-harness` 的头/眼/手 NDJSON + shell/工具调用日志）；Forge 的炼技 Agent 把轨迹蒸馏成一个可复用 Skill（`SKILL.md` + 脚本 + lint/验收规则 + 提示词），经 `spacepro skill export` 或 PICO-Intelligent-Plugins 式插件包发布，下次一句话即可调用同一套造法。

**技术方案**

- **流水线编排**：在 `pico-space-pro-kit` 新增 `internal/forge` 与 `spacepro forge new|build|verify|record|skill` 命令组、`spacepro_forge_*` MCP 工具；编排状态机 `intent → template → scaffold → agent-build → lint → sideload → inspect → repair(≤3) → accept → pr → skill`，每步产物与日志入只增账本，复用 CLI 统一信封与 `--dry-run/--confirm`。
- **构建与自检复用**：`internal/xr` 的 capture/inspect/audit/interact/soak、`internal/offline` 的 sideload、`tools/spatial-lint`、`scripts/` 现有脚本；Agent 侧用 Mac 上 Claude Code + `spacepro mcp serve --allow-write`；多想法用 git worktree 隔离（与 agent-xr 调研中 JarVS「一个 worktree 一个项目窗」同构）。
- **语音意图**：HoloVoice Agent 模式输出转写与命令事件，经 `spacepro captions` 本地通道或 WS 进 Forge；转写可编辑、可撤回，提交需 pinch/语音确认。
- **Skill 蒸馏**：轨迹格式对齐 devtools 卷规划的 `.xrtape`（眼/手/头 26 关节 + 时钟对齐）与命令日志；蒸馏产物遵循本仓 `skills/spacepro/SKILL.md` 结构与 PICO 官方 `PICO-Intelligent-Plugins` 的 Skill/MCP 打包方式（官方已有 18/18/17 个 Spatial/Unity/通用 Skill，`pico-cli setup --agent-tool claude-code` 可注册）。
- **分发叙事**：成品可提交 Vibe Lab（vibe-coded XR 应用专属渠道，已有 B 站 UP 全程 Agent 做《平面事务局》上线的一手案例）与 PICO Space Program（中国区截止 2026-12-19，规则以官方页为准）；Forge 开源核放本仓，头显意图 UI 与模板市场可独立成仓。

**MVP 范围（1–3 天）**

- **Day 1**：打通 `forge new`（选模板 + worktree + scaffold）→ Claude Code 按一句话需求填码 → `spatial-lint` → `sideload` 的脚本化主线；先备 2 个高质量模板（凝视空间面板、GazeDrop 式凝视交互小工具）。
- **Day 2**：接上 capture-shot/scene-inspect/a11y-audit/logcat 的自动回喂与 ≤3 轮修复；交付 2–3 个「说一句 → 生成 → 装机 → 截图迭代」的真实小工具（如「凝视显示时间/电量/IP 的空间钟」「看一眼设备显示日志尾部的面板」）。
- **Day 3**：录制一条完整演示并把其中一条调试流程蒸馏成 Skill；产出 60–90 秒主演示视频与一个 `gh` PR 样例（含验收截图/GIF），跑通 30 分钟闭环。

**惊艳点**：说一句想要的空间工具，Agent 当场写好、侧载进头显、截图读日志自己修，还把人的演示炼成可复用技能——踩中「AI 造应用 + XR」双热点且与 spacepro 资产闭环，可现场直播；「AI 写 App」赛道虽拥挤，但靠头显手眼实拍与「装机即验」的硬件闭环做出差异（wow 9.0、value 9.0）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 开放域任意 App 一次生成成功率低 | 模板 + 受限 DSL + 结构化验收 + ≤3 轮自修 + 人终验；MVP 只承诺 2–3 个模板域的高质量切片 |
| 构建/装机排队与设备占用 | 设备锁串行化装机/验收，构建在 Mac 并行；worktree 隔离；`spacepro system phantom-fix` 保活 |
| 截图/场景树回喂的修复方向不准 | 截图 + 场景树 + a11y 树 + logcat 四模态上下文；限轮次；修复后必须重拍对比，不通过即升级人工 |
| Skill 蒸馏出的流程不可复用 | 蒸馏后用一个新任务重跑该 Skill 验证；Skill 含前置检查与失败回退；产物走 lint 与评审 |
| 与官方 pico-cli/PICO-Intelligent-Plugins 能力重叠 | Forge 不重复官方工具链，而是编排本仓 MCP + 官方 `pico-cli`；Skill 产物兼容官方插件格式 |
| 商店变现弱、面向消费者叙事不足 | 定位「开发者产能底座 + 比赛主叙事 + 开源资产」；成品走 Vibe Lab/比赛，Forge 本身开源攒生态 |

**挂靠项目 / 新仓库名建议**：流水线主体并入 **`pico-space-pro-kit`**（`internal/forge` + `spacepro forge` + MCP）；头显语音/意图面板与模板市场新仓建议 **`forge-xr`**（WebSpatial 或 Spatial Compose）；模板放本仓 `examples/`（新增 `forge-templates/`）；语音挂 **`holovoice-xr`**；装机/自检复用本仓 `xr`/`offline`/`spatial-lint`；产物分发对接 Vibe Lab 与 `PICO-Intelligent-Plugins` 生态；它同时是本卷 Top 5/Top 10 的修复闭环下游。

---

### Top 3 · GazeCode 眼令编程舱：眼选代码、嘴改、凝视批 Diff

**编号 c2 ｜ 总分 25.6/30（wow 9.6 · feasible 7.0 · value 9.0）**

- **一句话卖点**：盯住三屏里的报错或某行代码，视线即光标；口述修改，3D 差异悬浮屏旁，盯代码块半秒即批准，全程不碰键盘。
- **目标用户**：重度程序员与 AI 编程 Workflow 用户（双手解放、长会话监督）、PICO 开发者与大赛评委（一眼看懂眼手+MCP 独特价值）、应用商店编辑与科技 UP 主（「未来编程」名场面传播）、需要在多仓库间切换的开源维护者。

**核心体验流程（眼手交互）**

1. **进入编程舱**：戴上头显进入 GazeCode 空间。Mac 侧 `spacepro agent bridge` 发现当前仓库与 Claude Code/Codex 会话，把头显内的**自有代码面板**（Spatial Compose 或 WebSpatial 渲染、虚拟化行）锚到书桌前方；可选把 PICO 互联的 Mac/Windows 虚拟屏作为被动背景屏（最多 3 块）。首次做眼动-面板四点标定，确定行高与凝视命中阈值。
2. **视线即光标**：眼射线命中代码面板的行四边形，映射到 Mac 侧 `file:line`、LSP 符号与选区（经 bridge 调 tree-sitter/LSP 或 Claude Code 上下文）；凝视某行 dwell 约 0.6–1 秒高亮并展开符号信息（函数签名、引用、最近报错）；在两个函数间反复扫视被记为「关注信号」，自动把该区域加入上下文。控制器射线 + 捏合与外接键盘兜底。
3. **嘴说修改、消解「这个」**：按住说话（HoloVoice 离线 ASR）口述修改意图，如「把这个函数的重连逻辑改成 token 刷新后再触发」；端侧 3B 或 Mac 侧小模型结合当前凝视目标（file:line + 选区）与近期对话消解「这个/这里/这段」，把转写做成可编辑气泡并高亮被指代的代码块；确认后意图路由到目标会话，由 Mac 上 Claude Code 产出补丁或 LSP quick fix。
4. **3D 差异悬浮**：补丁按 hunk 渲染为代码面板旁的悬浮差异块（新增绿、删除红、上下文行可展开），每个块带文件/行号与修改说明；用户走近逐块审阅，凝视某块可让 Mac 侧高亮对应源码，语音可要求「再保守一点」「加测试」。
5. **凝视盖章批准**：凝视一个差异块的批准区约 0.5 秒 + pinch（或语音「批准」）完成该 hunk 的人在回路授权；bridge 经 MCP/`git apply` 落补丁，自动跑定向测试（`go test`/`npm test`/pytest 等）与 lint；结果以绿/红状态钉在差异块上，失败则把报错行送回对话循环。高风险动作（提交、推送、重置、依赖变更）升级为 GazeSign 式审批卡，需凝视 + pinch + 语音双确认并写审计。
6. **物理现场入上下文**：需要看物理屏/白板/打印报错时，凝视物理对象触发 Argus 式注视裁剪（Top 1 感知栈），把裁剪帧作为图像上下文贴入代码面板；收工时导出本轮改动、测试结果与审批记录，同步回 Claude Code 会话与 git。

**技术方案**

- **关键架构约束（必须诚实处理）**：视线直接命中 **PICO 互联原生虚拟屏**并映射编辑器行号，依赖系统 RemoteDisplay 的窗口几何与坐标变换，第三方 App 拿不到该几何（本仓 `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md` 记录三屏封顶与选不中问题）。因此 MVP 主路径是**自有代码面板 + Mac 桥接**：代码内容由 bridge 从 Mac 读取/渲染，行号与几何完全自有，凝视映射可靠；PICO 互联屏仅作被动显示与人工键盘操作区。未来可探索 `pico-cli` app-function 与系统窗口 API 的几何暴露（列入待验证）。
- **Mac 桥接**：`pico-space-pro-kit` 新增 `internal/agentbridge`（即调研底稿 agent-xr 点子 1 的 `spacepro agent discover/bridge/pair`）：loopback HTTP + SSE/WS，接收 Claude Code HTTP hooks 事件、增量读 `~/.claude/projects/**/*.jsonl`、聚合 LSP（gopls/typescript-language-server/pyright）与 git 状态；提供 `session.list / code.window / gaze.map(line) / prompt / patch.apply / test.run / approve` RPC；PSK/token 鉴权 + 可选 TLS，mDNS 广播 `_spacepro-agent._tcp`，复用 tailcat/SSH 隧道跨网。
- **头显端**：Spatial Compose 代码面板（等宽字体、最小行高按 40 PPD 可读性实测、虚拟化列表）或 WebSpatial + CodeMirror 6（行号/ diff 装饰现成）；眼动求交与 dwell 移植 GazeDrop；差异块用 Compose 3D 面板或 Three.js 悬浮卡。
- **语音与指代消解**：HoloVoice sherpa-onnx 流式 ASR（中英）+ 可编辑转写；「这个」消解用端侧 Qwen2.5-3B 做轻量指代分类（输入：转写 + 凝视行符号 + 最近选区），复杂消解送 Mac Claude；语音命令词表（批准/拒绝/跑测试/换会话）与误触发防护。
- **审批与执行**：批准语义对齐 Claude Code `PermissionRequest` hook 决策或 bridge 的 MCP 写工具；补丁落盘走 git apply/工作区编辑，测试经 `spacepro`/SSH 在 Mac 执行；全部写动作进只增审计与分级确认。

**MVP 范围（1–3 天）**

- **Day 1**：Mac bridge 读一个真实仓库的文件/符号/LSP + git 状态；头显渲染单文件代码面板（200 行虚拟化）；眼射线→行号映射 + 四点标定 + dwell 高亮（移植 GazeDrop 瞄准），实测文字级凝视精度与最小舒适行高。
- **Day 2**：HoloVoice PTT 转写接入；语音「把选中函数改成……」→ Mac Claude 出补丁 → 按 hunk 渲染悬浮差异块；凝视块 + pinch 批准 → `git apply` + 跑一个定向测试 → 状态回显。
- **Day 3**：多会话/多文件切换 + 高风险审批卡 + 物理屏注视裁剪入上下文（接 Argus 最小帧）；录制 90 秒「盯报错行 → 口述改 → 3D diff → 凝视盖章 → 测试转绿」主演示，跑通 30 分钟。

**惊艳点**：视线落报错即光标、口述改码、盯 Diff 半秒凝视盖章跑测，是全场最完整的「未来编程」名场面（wow 9.6 全卷最高），程序员圈层天然二创，评委一眼看懂 PICO 眼手 + MCP 的独特价值；它把 Typia 五 Agent VR 监看实践里「物理键盘仍是主力、头显负责墙面」的现状，向前推进到「眼嘴手协同、键盘可离场」的一步。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 原生 PICO 互联虚拟屏几何对第三方不可得 | 主路径用自有代码面板 + Mac 桥接（行号映射自有）；互联屏作被动背景；持续跟踪官方 RemoteDisplay/app-function 能力 |
| 文字级凝视精度不足、小行难命中 | 最小行高 + 凝视放大 + dwell 阈值可调 + 射线吸附到最近行；控制器/触控板兜底；关键批准必须 pinch |
| 语音指代「这个」误路由 | 转写可编辑；消解结果高亮目标代码块并要求确认；端侧小模型 + Mac 大模型分层；保留键盘输入 |
| 凝视批准=代码执行的安全边界 | 审批卡展示 intent/diff/影响面；写动作分级、审计、短 TTL；高风险双确认；默认只读会话 |
| 长时间眼动疲劳 | 眼动切换 + 头部转动结合；面板布局可拉远/调曲率；dwell 时长与字号可调；提供手柄模式 |
| 与 productivity 卷 AirPointer/GazePair、Swarm Deck 重叠 | GazeCode 专注「单代码上下文的眼选嘴改凝视批」；行号映射与审批契约作为公共模块被 c9/c3 复用 |

**挂靠项目 / 新仓库名建议**：代码面板客户端新仓建议 **`gazecode-xr`**（Spatial Compose 优先，WebSpatial/CodeMirror 备选）；会话桥与 LSP/git/MCP 面并入 **`pico-space-pro-kit`** 的 `internal/agentbridge`（与 Swarm Deck c9、评审庭 c3 共用）；语音挂 **`holovoice-xr`** Agent 模式；审批复用 productivity 卷 GazeSign 契约；会话深钻挂靠 **`persona`/`buffin`**；视觉上下文复用 Top 1 Argus。

---

### Top 4 · Context Capsule：捏起会话，跨设备跨厂商接力

**编号 c8 ｜ 总分 25.6/30（wow 8.6 · feasible 9.0 · value 8.0）**

- **一句话卖点**：把 Claude/Codex 的会话、diff、断点和当时注视的现场凝成加密胶囊，钉在锚点或拖给另一台设备，松手即续跑。
- **目标用户**：PICO 工程师与硬核极客（多机多 Agent 接力）、重度程序员（办公室/家里/同伴机之间续会话）、开源维护者（把调试上下文投给协作者）、需要跨厂商（Claude ↔ Codex）交接的 AI 工作流用户；胶囊协议本身面向所有空间 Agent 客户端。

**核心体验流程（眼手交互）**

1. **凝囊**：在任意 Agent 空间面板（GazeCode/Swarm Deck/Persona/Buffin）里，凝视当前会话的「凝囊」入口并 pinch；Go 中继把会话打包为 **活胶囊 v1.1**：继承 GazeDrop `.agctx.json` v1.0 的 `repoName/branch/gitDiffStat/keyFiles/fileExcerpts/promptIntent/targetAgent/redactions`，新增 `capsuleId/parentCapsuleId/runtime/sessionId/resumeCommand/git{head,status,worktree,patchStat}/checkpoint{lastEvent,logTail}/gazeKeyframes[{ts,frameRef,ray,anchorId,note}]/anchors/ttl`。疑似密钥在打包时即遮盖。
2. **验囊与加密**：胶囊经 X25519 握手派生密钥加密，沿用 GazeDrop 四符文/配对码同意门与 SHA-256 回执；用户在空间中看到一枚发光胶囊球体，表面浮着仓库名、运行时、未读事件数与一个注视关键帧缩略图。
3. **钉锚或捏走**：pinch 抓起胶囊，可拖到房间里的持久锚点（书桌/白板/设备旁，WorldAnchor 保存）成为「上下文地标」；也可拖向空间设备列表中已配对的另一台头显/Mac 伴侣/他人设备（mDNS 发现 + 配对码），拖拽时胶囊沿眼手射线拉出光轨。
4. **中继同步**：Go 中继（GazeDrop daemon `:9499` 扩展 + `spacepro capsule relay`）经既有 `spacepro-sshd :2222`/`ssh -R` 隧道与 tailcat 回环，在多台 Mac/Windows 主机与头显间同步胶囊存储；支持版本向量与简单冲突策略（同 capsuleId 取最新 + 父链），离线时本地排队、恢复后续传。
5. **松手续跑**：接收方打开胶囊，看到会话摘要、diff、断点日志与注视关键帧（可点击回到当时的空间视角）；pinch「在此续跑」，接收端 bridge 按 runtime 适配器执行恢复——Claude Code 用 `claude --resume <sessionId>`/`-c` 或在对应 worktree 续会话，Codex 用其 resume/app-server；若目标机没有同一会话，胶囊的 git 状态 + 摘录 + 意图足以让新 Agent 冷启动接手（跨厂商接力）。
6. **回传与链**：续跑产生的新事件可打包为子胶囊（`parentCapsuleId`）回投原设备，形成胶囊链；钉在锚点的胶囊在会话有新进展时呼吸发光，凝视可看最新状态。

**技术方案**

- **协议演进**：在 `gazedrop-xr` 的 `ContextCapsule`（`.agctx.json` v1.0）上做向后兼容的 v1.1 扩展；加密/配对/回执/脱敏直接复用其 X25519、四符文同意门、mDNS 与 Mac 收件目录（`~/.gazedrop/inbox/`）机制；文字摘录 4 KiB 限制与密钥遮盖逻辑复用。
- **中继与同步**：`pico-space-pro-kit` 新增 `internal/capsule`（或扩展 `internal/gazedrop`）与 `spacepro capsule pack|send|relay|open|resume` 命令、`spacepro_capsule_*` MCP；中继复用 `internal/wireless`/`internal/mac` 的 SSH 隧道与 `offline tunnel` profile；mDNS 服务类型沿用 GazeDrop 族或新增 `_contextcapsule._tcp`。
- **会话采集**：复用 agent bridge 的 hooks/JSONL 读取（`session_id/transcript_path/cwd`）与 `git` 命令；注视关键帧由 Argus 感知服务在凝囊时刻取一帧对齐裁剪 + 深度锚点（Top 1 接口），帧可存为胶囊附件或仅存本地引用 + 哈希。
- **续跑适配器**：定义 `RuntimeAdapter` 接口（`resume(capsule) -> sessionHandle`），MVP 实现 Claude Code（`--resume`/`-c` + worktree 校验）与「冷启动上下文注入」（把胶囊渲染为 prompt/`.agctx` 文件）；Codex/Persona/Buffin 适配器后置，经各自 daemon/隧道对接。
- **安全**：胶囊端到端加密、TTL 与可撤销；中继只存密文或短期明文（本机）；接收方保存前展示内容摘要与脱敏结果；跨人投递沿用配对同意；审计只存胶囊 id/哈希/收发双方，不存内容。

**MVP 范围（1–3 天）**

- **Day 1**：定义 capsule v1.1 schema 与打包器，从一个真实 Claude Code 会话 + git 状态生成活胶囊（含 1 个注视关键帧）；复用 GazeDrop 加密与配对，实现头显内胶囊球渲染 + 凝视展开。
- **Day 2**：Go 中继经 SSH 隧道在两台 Mac 主机间同步胶囊，头显投递给 Mac 伴侣并在收件箱打开；实现 Claude 会话一键续跑（同机 `--resume` 与跨机冷启动注入两条路径至少一条端到端）。
- **Day 3**：锚点钉胶囊 + pinch 拖拽投递给第二台设备/另一头显（可用两台已配对设备或同机两实例模拟）+ 子胶囊回传；录制「捏起会话 → 钉在锚点 → 拖给另一台机器 → 松手续跑」90 秒演示，30 分钟稳定。

**惊艳点**：把 Claude/Codex 的会话、diff、断点和当时注视的现场凝成加密胶囊，捏起拖给另一台设备、松手即续跑，手势隐喻独有且画面好拍；14 个原始点子合并说明共鸣广，是 3 天内最有把握做出可上手高质量版本的候选（feasible 9.0），胶囊协议具备开源传播潜力。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 胶囊含代码/密钥/敏感上下文 | X25519 加密 + 打包脱敏 + TTL/撤销 + 接收前摘要；密钥帧先经脱敏门卫（REST Pocket Brain 思路）；审计不含内容 |
| 跨机 git 状态不一致导致续跑错位 | 胶囊记录 head/branch/status/worktree 与 diffStat；接收端先校验，不一致则提示建 worktree 或仅冷启动注入 |
| 各 Agent runtime 恢复语义不同 | RuntimeAdapter 插件化；MVP 只保 Claude 同构续跑 + 通用冷启动；Codex/Persona/Buffin 后置 |
| 锚点漂移导致胶囊地标错位 | 复用 WorldAnchor + 标定校验；锚失效时胶囊回到面板列表并提示重钉 |
| 中继/隧道在多机网络下不稳定 | 复用四层桥与 tailcat；离线队列 + 指数退避 + 快照重放；不暴露公网端口，走 SSH/Tailscale |
| 受众限于开发者、破圈难 | 主打「Agent 时代的上下文 U 盘」协议叙事 + 跨厂商接力故事；开源协议与 SDK 吸引集成 |

**挂靠项目 / 新仓库名建议**：以 **`gazedrop-xr`** 为主仓演进胶囊格式与空间投递 UI（`.agctx.json` → v1.1）；中继/隧道/MCP 并入 **`pico-space-pro-kit`**（`internal/capsule`/扩展 `internal/gazedrop`）；续跑对接 **`persona`/`buffin`** 与 Claude Code/Codex；注视关键帧复用 Top 1 Argus；若协议独立运营可新仓 **`context-capsule`**（spec + 多语言 SDK），与跨设备卷的胶囊接力簇共用契约。

---

### Top 5 · 白板炼金：草图当场长成可跑项目并钉回白板

**编号 c6 ｜ 总分 24.5/30（wow 9.5 · feasible 8.0 · value 7.0）**

- **一句话卖点**：在白板画完架构，透视相机读懂方框箭头与手写字，Claude 生成仓库；3D 架构图精确锚回白板，改一笔，代码同步。
- **目标用户**：B 站科技/设计 UP 主（15 秒魔法时刻爆款）、重度程序员与架构师（白板设计 → 可跑骨架）、独立开发者与学生（课程项目/毕设草图落地）、PICO 大赛评委（MR + Agent 双热点）、产品经理（流程图变原型）。

**核心体验流程（眼手交互）**

1. **标定白板**：走到真实白板前，凝视板面出现霜白四边形与四角手柄，pinch 拖角对齐白板四角（或复用描图桌三点非共线标定 + dToF 平面拟合）；确认后板面平面与 WorldAnchor 持久化，后续矫正与贴合都用同一坐标系。
2. **画完即扫**：用户在白板上手绘方框（节点）、箭头（边）与手写标签；说完「好了」或凝视「炼金」按钮，透视相机取板面帧，按标定单应性矫正为正视图；端侧 NPU 跑 OCR 与草图矢量化（方框/箭头/文字分类），输出节点-边结构 `{nodes:[{id,label,kind,bbox,conf}], edges:[{from,to,label,conf}]}`。
3. **难例凝视补读**：低置信的潦草字/歧义箭头，系统按注视裁剪（Argus 栈）把局部高清帧送 Mac Claude VLM 复核；空间中把识别结果以半透明矢量层叠回白板，用户凝视某个识别框可语音改字或 pinch 拖动修正，确认后的图才进入生成。
4. **草图长成项目**：Claude 以节点-边 JSON + 手写标签为规格，经铸镜厂 Forge 流水线生成可运行工程（MVP 选模板域：如节点图对应的 Go/Python 服务骨架、React 页面流、或 Spatial Compose 空间小应用），自动 lint/构建/测试并经 spacepro 部署到 Mac 或侧载头显；生成过程在白板旁的进度面板实时可见。
5. **活图钉回白板**：生成完成后，一张 3D 架构图（节点为发光面板、边为流光连线）按同一板面坐标精确锚回真实白板——方框落在手绘框位置、箭头沿手绘走向；节点颜色/角标回显 CI 与运行状态（绿=测试通过、蓝=运行、红=失败），凝视节点可打开生成的文件/日志/PR。
6. **改笔同步（愿景切片）**：MVP 提供「改一笔 → 重新扫描 → 增量 diff 建议」的单向闭环；v2 做笔画增量识别与代码双向同步（改图触发对应模块重构建议，改代码后图上节点状态更新）。

**技术方案**

- **板面标定与矫正**：直接复用本仓 `examples/tracing-table`（三点标定、平面射线几何、锚定矩形叠加、失效清除与单测）与 `docs/OS6_APP_EXPLORATIONS.md` 的三点贴参考图 + 锚点流程；深度平面用 `XR_META_environment_depth`/Plane Tracking；矫正用 OpenCV 式单应性（Kotlin/OpenCV 或 Mac 侧 Python/OpenCV 处理）。
- **草图理解**：端侧 LiteRT 模型做框/箭头/笔画检测与 OCR（`examples/spatialml-litert` 管线）；矢量化用轮廓/连通域 + 几何规则（矩形拟合、箭头方向、连线端点吸附）；低置信区域走 Argus 注视裁剪 → Mac Claude VLM；节点-边 schema 作为生成契约，附带每元素置信度与原图裁剪引用。
- **代码生成与部署**：生成侧复用 Top 2 Forge 的模板 + Claude Code 构建 + `spatial-lint` + sideload/部署闭环；CI 状态经 `gh`/MCP 回读；工程类型 MVP 限定 2–3 个模板以保证成功率。
- **锚回渲染**：Spatial Compose 或 WebSpatial 在白板平面上叠加 3D 节点/连线（深度测试防穿帮），坐标由标定 manifest 给出；WorldAnchor 保证跨会话；CI 事件经 WS 推送到节点状态。
- **演示可靠性**：MVP 用预置的工整白板图（粗笔、高对比、标准方框箭头）做主演示；现场允许用户在矢量确认层修正。

**MVP 范围（1–3 天）**

- **Day 1**：白板四角/三点标定 + 矫正取帧 + 保存 manifest；在一张预置架构白板上跑通「矫正图 → 端侧/Mac OCR + 矢量化 → 节点-边 JSON」（OCR 可先在 Mac 侧用 Claude VLM 兜底）。
- **Day 2**：节点-边 JSON → Forge 模板生成一个可跑项目（如带健康检查的服务骨架或页面流）→ 构建/测试/部署；实现白板平面上的锚定 3D 图（节点+连线+状态色）。
- **Day 3**：低置信凝视补读 + 矢量层人工修正 + CI 状态回显；录制 90 秒「白板画架构 → 读懂 → 生成仓库 → 3D 图锚回白板」的单向魔法演示，跑通稳定闭环。

**惊艳点**：白板画框箭头 → 读懂草图生成可跑仓库 → 3D 架构图精确锚回白板并随 CI 变色，15 秒内人人看懂的魔法时刻，是最可能破圈到非技术人群的 B 站爆款模板（wow 9.5）；它把「描图桌」验证过的板面标定从「贴参考图描红」升级为「读懂草图并造项目」。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 手写 OCR/框图矢量化可靠性高、范围大 | MVP 限工整草图 + 规则矢量化 + VLM 兜底 + 矢量层可人工修正；双向同步明确列为 v2 |
| 白板反光/曲面/复杂光照 | dToF 平面 + 多帧 + 去反光 + 手动四角；极端情况降级为高质量拍照矫正 |
| 开放草图生成任意项目成功率低 | 节点-边 schema 约束 + 模板域生成 + Forge 自检迭代；演示用预置图 |
| 锚回贴合漂移 | 每会话重新标定 + 锚点校验；3D 图先贴矫正平面，MR 精确贴合作为增强 |
| 与描图桌/借景邮票等已有项目重复 | 白板炼金是描图桌标定能力的 Agent 化上层，不重写标定；新仓聚焦理解-生成-回显 |
| 白板内容可能含企业/私密信息 | 本地处理优先；送 Mac VLM 走本机隧道；演示用自制白板；不自动上传 |

**挂靠项目 / 新仓库名建议**：标定/深度/锚点复用 **`pico-space-pro-kit`** 的 `examples/tracing-table`、`examples/spatial-measure` 与 `docs/OS6_APP_EXPLORATIONS.md`；感知/OCR 复用 Top 1 Argus 与 `examples/spatialml-litert`；生成/部署挂靠 Top 2 **Forge** 与 `spacepro`；新仓建议 **`board-alchemy-xr`**（头显客户端 + 草图理解服务，端口/ mDNS 与伴侣族同构）；教育延伸见 REST「教学科研空间台」。

---

### Top 6 · Swarm Deck 蜂群指挥台：长在真机上方的多 Agent 编制

**编号 c9 ｜ 总分 24.2/30（wow 9.2 · feasible 7.0 · value 8.0）**

- **一句话卖点**：几十路代码 Agent 变成锚在真机旁的发光工位，色表状态、红闪表失败；走过去看日志、捏任务接力，语音续跑扩容。
- **目标用户**：多 Agent Workflow 重度用户与 Orca/herdr/tmux 舰队使用者、独立游戏开发者（多仓库并行）、visionOS 设计师与 XR 产品团队（空间编排范式）、B 站 UP 主与大赛评委（封面截图感）、技术负责人（监督成本/进度/审批）。

**核心体验流程（眼手交互）**

1. **建台绑定**：进入 Swarm Deck 空间（Full Space）。主机侧 swarm 守护订阅 Claude Code Hooks 与 journal/transcript 事件，经 `spacepro` MCP + SSH 把每个会话绑定到具体主机/ worktree/真机节点；首次把指挥台地面与「真机墙/书桌」标定，每个 Agent 工位锚在对应主机或设备的物理位置上方（可复用 GazeDrop 的「注视标记设备位置 + 手柄 A 键标记」流程）。
2. **环视编制**：工位以发光塔/小机器人形态沿真机上方排布，状态色语言直接采用 Desklings 验证过的映射：蓝=思考/工具执行、蓝灯打字=Edit/Write/Bash、橙色站起挥手=等待权限/提问、绿=完成、红闪=失败、环绕小节点=子 Agent；任务依赖渲染为 3D DAG 光边，并行 run 为泳道粒子。拉远看舰队吞吐与成本，走近看单工位。
3. **凝视巡检**：凝视工位 dwell 展开节点卡——最新日志尾部、diff 摘要、token/成本、等待的审批项；回视次数与停留被记为关注信号用于排序；红色失败工位在视野边缘持续红闪 + 轻提示音（可静音）。
4. **凝视选、语音派**：pinch 选中一个工位/任务节点，径向菜单提供「看终端 / 看 diff / 续跑 / fork / 交接 / 审批」；语音派发新任务（「给三号工位加一个重试中间件」「把失败的测试节点续跑」），意图经 HoloVoice → bridge 路由到选中会话或新建 worktree Agent；扩容即 pinch「多开」复制工位与独立 worktree。
5. **拖拽交接与审批回写**：pinch 抓起一个任务令牌拖到另一工位/另一主机节点完成交接（自动打包 Context Capsule，Top 4）；待批动作以橙色审批卡悬在工位前，凝视 + pinch 批准后经 hook `PermissionRequest` 决策或 MCP 写工具回写，动作与设备事件对齐（如「测试失败→修复→重跑」）被守护进程推断为自动化模式，可一键存为 Skill（接 Forge 炼技）。
6. **收工编制图**：导出本轮 DAG、成本、审批与产物清单；工位布局可存为 `deck.yaml`（锚点 + 分组 + 视图），下次「开工」一秒就位；演示模式用录制的假会话事件（参照 Desklings `DESKLINGS_DEMO=1`）保证比赛视频不依赖现场舰队。

**技术方案**

- **事件与发现面**：`pico-space-pro-kit` 新增 `internal/agentbridge`（`spacepro agent discover|bridge|pair`）与 `internal/swarm`（或合并）：HTTP hook intake 仅绑 loopback，幂等安装 `~/.claude/settings.json` hooks（备份策略参照 Desklings）；归一化事件模型 `{runId,sessionId,runtime,host,worktree,node,status,ts,tool,checkpoint,cost}`；增量读 JSONL、解析 Workflow NDJSON journal、`git worktree list --porcelain`、tmux/herdr `capture-pane`；Codex/其他运行时适配器后置。
- **传输与安全**：头显与守护间 WS/SSE + 快照重放；配对用一次性码/PSK + mDNS `_spacepro-agent._tcp`，跨网走 tailcat/SSH 隧道；「发键/审批=主机代码执行」视为安全边界，写操作分级 + 审计 + 单写者租约（可复用 devtools 卷 Rig/Hub 的租约队列设计）。
- **空间渲染**：新仓 `swarm-deck-xr`（Spatial Compose 为主，3D 工位/DAG 自绘；或 WebSpatial + Three.js）；状态动画/颜色/音效映射参考 Desklings 开源状态语言（MIT，可借鉴设计，不抄 Swift 代码）；CC0 资产（Quaternius/Kenney）可选。
- **语音**：HoloVoice 离线 STT + 命令路由；TTS 摘要回复可后置。
- **与现有客户端关系**：Persona（`nwverse/persona`，已有跨机会话编排、进程 env 扫描、`sessions/<pid>.json` 映射、herdr 读屏与空间客户端）与 Buffin（PICO APK 已有会话列表、3D 项目地图、diff、终端接管、证书固定隧道）是更深的会话后端；Swarm Deck 定位为它们之上的「空间编制视图 + 眼手语音输入层」，通过 agent bridge 统一事件源，不重写 Agent 运行时。

**MVP 范围（1–3 天）**

- **Day 1**：agent bridge 只读发现 3–5 个真实 Claude 会话（hooks/JSONL + worktree），WS 推送状态；Spatial Compose 渲染 3–5 个锚定工位（状态色 + 图标 + 日志卡），眼射线求交 + dwell 展开（移植 GazeDrop）。
- **Day 2**：实时事件（工具/等待/完成/失败）驱动状态动画与红闪；凝视选中 + 径向菜单接「看日志尾部」「批准一个真实 PermissionRequest」（经 hook 决策/MCP）；语音选中会话并发送一条 prompt。
- **Day 3**：工位锚到真机/书桌位置 + 拖拽任务交接（生成 Context Capsule 并投给另一会话/主机）+ 演示模式假数据；录制 90 秒「舰队环视 → 红节点看日志 → 凝视批准 → 语音续跑 → 拖拽交接」主演示，30 分钟稳定。完整 3D DAG、几十路规模与事件推断自动化列为后续。

**惊艳点**：几十路代码 Agent 变成锚在真机上方的发光工位与 3D DAG，色表状态、红闪失败、走过去看日志捏任务接力，是最具封面截图感的蜂群指挥台愿景；21 个原始点子合并 + Agent 热点让评委记住平台野心（wow 9.2）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 工程量最大、易做成炫酷仪表盘 | 3 天只做 3–5 真实会话的「状态墙 + 日志 + 一个真实批准」；每个工位必须有一个可执行动作；MVP 限规模 |
| VR 总览几十路任务未必比 dashboard 高效 | 提供「只看需要你/失败」过滤 + 边缘告警；8–12 工位舒适上限；平面看板（Web）作为同协议备选视图 |
| 事件源碎片化（多 runtime/Workflow 引擎） | 统一事件适配层，先 Claude hooks+JSONL 一种；适配器插件化；演示模式兜底 |
| 多 Agent 并发写冲突 | 每会话独立 worktree；单写者租约 + 动作账本；写动作走统一审批门禁 |
| 锚定真机位置的标定成本 | 复用 GazeDrop 设备位置标记；首次标定 < 2 分钟；布局存 deck.yaml 可复现 |
| 日志/成本含敏感信息 | bridge 默认脱敏（复用 `internal/redact`）；头显录屏不显示凭据；审计只存元数据 |

**挂靠项目 / 新仓库名建议**：事件桥与发现并入 **`pico-space-pro-kit`**（`internal/agentbridge` + `spacepro agent *` + MCP，与 GazeCode c2、评审庭 c3 共用）；空间客户端新仓 **`swarm-deck-xr`**；会话后端挂靠 **`persona`/`buffin`**；交接复用 **`gazedrop-xr`** 活胶囊（Top 4）；语音挂 **`holovoice-xr`**；与 productivity 卷 Top 1 SwarmOrchestra 是同一簇的两个叙事面，必须收敛到同一事件契约。

---

### Top 7 · 在场纪要桥：会议/课堂的语音 Agent 与声纹路由

**编号 c13 ｜ 总分 23.5/30（wow 6.5 · feasible 8.0 · value 9.0）**

- **一句话卖点**：戴头显开会听课，离线语音转写、声纹区分发言人与方位，板书幻灯片自动抓拍；散会即出带时间轴和证据锚点的飞书纪要。
- **目标用户**：职场打工人（会议纪要/待办）、大学生与研究生（课堂/答辩录音整理）、听障用户（实时字幕与声源锚定的社会价值）、开源维护者（社区会议）、企业/教育采购与应用商店（受众最广、付费潜力）。

**核心体验流程（眼手交互）**

1. **入会布场**：戴上头显进入纪要桥，先环视会议室/教室，凝视白板/投影幕 pinch 标记「板书区」「幻灯区」两个证据锚点；HoloVoice 守护启动阵列麦采集（前台服务 + 麦克风守护），VAD 检测语音开始，空间中出现环绕会议桌的说话人锚点。
2. **离线转写与声纹分轨**：流式 ASR（sherpa-onnx SenseVoiceSmall，中英）出逐句字幕；CAM++ 声纹嵌入聚类区分发言人，字幕卡按说话人空间方位锚定（HoloVoice v0.2 已交付说话人锚定双语字幕）；首次可凝视某个声源卡片 pinch「命名为张三/老师」，聚类结果可人工合并/修正。
3. **板书幻灯自动取证**：Camera2 周期/变化触发抓拍板书与幻灯（帧差检测内容变化 + 深度平面定位板面/幕布），端侧 OCR（LiteRT）提取文字；每条转写自动关联时间戳、当时的幻灯/板书关键帧与空间锚点；用户也可凝视屏幕 pinch「拍这页」手动取证，或 pinch 字幕打书签。
4. **散会生成纪要**：会议结束 pinch「生成纪要」，编排 Agent（Mac Claude，或端侧 3B 出粗稿）从分轨转写抽取结论、决策、待办（含负责人猜测与时间点），并把每条结论挂到证据（时间轴 + 关键帧 + 原位锚点）；空间中展开一条沿房间延伸的时间轴，走过去凝视任意节点可重播当时字幕、板书/幻灯画面与声源方位。
5. **飞书草稿与授权落库**：纪要在浮动面板中可编辑（语音改、凝视删段）；pinch「生成飞书纪要草稿」经 OpenLark/olk 本地服务生成文档/任务草稿——**写入前 dry-run 预览并取得明确授权**（遵循 OpenLark 只读/授权写规则），演示环境用测试文档；用户确认后才创建飞书文档与待办。
6. **声纹路由（后置）**：后续支持按声纹识别指令来源，把「@Agent 记一下」「把这个待办派给我」等语音指令路由到对应说话人的 Agent 会话；MVP 只做统一纪要 Agent 与手动命名。

**技术方案**

- **语音栈复用**：`holovoice-xr` v0.2 的 sherpa-onnx（TEN-VAD / SenseVoiceSmall / CAM++）、流式双语字幕 WS `:9488`、说话人聚类与空间锚定、`spacepro captions` 管理通道；新增「会议模式」：长时会话分段、声纹库持久化、发言人命名映射、字幕-时间戳-证据关联 schema。
- **视觉取证**：Camera2 取帧路径同 Argus/HoloVoice 已验证实践；变化检测用帧差/结构相似 + 深度平面 ROI；OCR 用 SpatialML LiteRT 或 Mac 侧 OCR/VLM；关键帧存本地并生成缩略图与锚点。
- **纪要编排**：Mac 侧 Go/Node 编排器消费字幕 WS + 证据索引，调 Claude 做抽取与结构化（决策/待办/争议/证据引用）；端侧 Qwen2.5-3B 可做离线粗摘要与待办初抽（算力预算同前）。
- **落库**：OpenLark 本地服务与 `olk` CLI（文档/任务/日历）；写操作严格 dry-run + 用户授权；`spacepro offline tunnel --profile openlark` 已有隧道集成。
- **空间回放**：WebSpatial/Spatial Compose 时间轴 + 证据卡；关键帧可在原锚点位置以小面板重现（与 RoomMemory/MeetingStrata 同栈）。

**MVP 范围（1–3 天）**

- **Day 1**：用 HoloVoice 现有栈跑一段 15 分钟模拟会议（2–3 人、中英混合），拿到分轨字幕 + 说话人方位锚点；加会议元数据与时间轴 JSON。
- **Day 2**：板书/幻灯变化抓拍 + OCR 快照（预置 3–5 页幻灯/一块板书），建立「转写段 ↔ 关键帧 ↔ 锚点」证据链；Mac Claude 生成带时间轴证据的纪要草稿。
- **Day 3**：空间时间轴回放面板 + 经 `olk`/OpenLark 的飞书纪要 dry-run 草稿（不真实写入或写测试文档）；录制 90 秒「开会 → 声源字幕 → 板书抓拍 → 散会出带证据纪要 → 飞书草稿」演示。声纹路由 Agent 后置。

**惊艳点**：复用已建成的 HoloVoice 离线栈加声纹方位锚定、板书幻灯抓拍 OCR 与带证据锚点的飞书纪要，是二十条中受众最广、最接近日常可用并具备企业/教育付费与商店潜力的一条，还兼具有听障社会价值；短板是眼手空间奇观较弱（wow 6.5），需靠声源锚点字幕与证据空间回放赢比赛分（value 9.0、feasible 8.0）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 会议纪要被妙记类产品充分教育、空间增量不足 | 差异化在离线隐私、声纹方位、板书/幻灯证据锚点与空间回放、以及声纹路由 Agent；不与通用纪要拼转写准确率 |
| 嘈杂房间 ASR/声纹准确率 | VAD + 阵列麦 + CAM++ 聚类 + 手动命名/合并；转写可编辑；关键结论以证据帧兜底 |
| 长时间录音的隐私与合规 | 本地离线处理优先；明确录制提示与参会告知；企业场景走核准服务；数据默认不出设备，飞书写入需授权 |
| 板书/幻灯抓拍受光照/反光影响 | 变化触发 + 多帧 + OCR 置信度；低置信送 Mac VLM；手动补拍 |
| OpenLark 写入授权与企业数据边界 | 只读采集 + dry-run 预览 + 明确授权才写；演示用测试文档；不触碰凭据 |
| 空间奇观弱、比赛记忆点不足 | 强化「字幕钉在说话人方位 + 沿房间时间轴走回证据现场」的回放名场面与听障无障碍叙事 |

**挂靠项目 / 新仓库名建议**：语音/声纹/锚定主体演进 **`holovoice-xr`**（新增 meeting 模式，`spacepro captions` 通道复用）；飞书落库挂 **`open-lark`/`olk`**（授权写流程）；相机/OCR 复用 Top 1 Argus 与 `examples/spatialml-litert`；空间回放可新仓 **`meeting-bridge-xr`** 或作为 HoloVoice 的 WebSpatial 模块；与 productivity 卷 Living Whiteboard/MeetingStrata/MeetingGlass 构成会议文档线。

---

### Top 8 · 外接义眼：HDMI/UVC 给无 API 设备装 Agent 眼睛

**编号 c5 ｜ 总分 22.9/30（wow 7.9 · feasible 7.0 · value 8.0）**

- **一句话卖点**：变砖的 Mac、交换机控制台、PS5、显微镜 HDMI 插入拓展坞，Agent 读 BIOS 与画面，诊断后联动修复。
- **目标用户**：硬核极客与家庭实验室（救砖/控制台）、打工人（锁死的办公机/网络设备）、主机玩家（PS5/Switch 画面理解与翻译）、赛博硬件爱好者与 PICO 评委（官坞稀缺输入能力的记忆点）、硬件/显微镜/医疗观察等垂直场景。

**核心体验流程（眼手交互）**

1. **接线与信号发现**：目标设备 HDMI 接官方拓展坞 DP/HDMI-IN，或经 MS2130 类 UVC 采集棒接 Space Pro 计算单元/工作 Mac 的全功能 USB-C（按文档注意关 HDCP、PD 先供电、USB-C 翻转与带宽）；`spacepro gaming uvc-check` 核查 YUY2/MJPEG 带宽，`xr dock-status`/`xr openxr-probe` 核查 Dock `DP_IN` 信号；空间弹出「已发现 1080p60 信号」卡片并锚在接线位置。
2. **开眼读屏**：外接画面成为一块按深度贴齐设备的空间屏（或头显内巨幕）；端侧 OCR/小模型先理解屏显（BIOS 项、报错码、控制台日志、游戏对白），难例与诊断送 Mac Claude 视觉；同时彩色透视帧看设备 LED/线缆/物理状态，dToF 把空间屏与真实设备对齐。
3. **诊断联动**：Claude 把屏显证据与可获得的带外通道合并——源机若有网络/SSH/串口则经 SSH/ADB/串口日志进一步诊断；给出分步修复指引（如恢复模式按键顺序、交换机命令、BIOS 设置）；能远程执行的动作经 MCP/SSH 执行并回验画面，物理按键/插拔/刷机由人按指引操作，高危不代劳。
4. **标签钉设备**：诊断箭头与步骤标签按深度钉在源设备/接口/屏幕旁（复用 Argus 标注栈），例如「此处 HDMI 无信号→检查采集棒 PD 供电」「BIOS 第三项=启动盘」；每步完成后重取画面确认。
5. **场景沉淀**：一次救砖/控制台会话导出带屏录、OCR 时间轴与动作账本的报告；常用设备（交换机、PS5、显微镜）存为设备 profile（OCR 词表 + 诊断剧本 + 锚点布局）。

**技术方案**

- **两条输入路径（务实分层）**：① **MS2130/UVC 路径（MVP 主路径）**：内核 `CONFIG_USB_VIDEO_CLASS=y` + `android.hardware.usb.host` 已核验，`spacepro gaming uvc-check` 与 `cast camera` 已有 UVC 路径；但自有 App 内直接消费 UVC 帧尚无代码，3 天 MVP 采用 **Mac 端 ffmpeg/AVFoundation 取帧**（采集棒接工作 Mac 或经头显 USB-C 后由 bridge 拉流）→ Mac Claude 诊断 → WS 推帧/面板到头显。② **官方 Dock HDMI/DP 输入**：系统级管线（`DP_IN0/DP_IN1`、SensorTest 见多分辨率信号、PICO 互联外部视频切换）画质延迟最佳，但属专有管线，第三方 App 能否取帧需实测；MVP 先作为「头显内可见的系统输入屏 + 人工/相机辅助」，并做一次应用层取帧 spike，结论写入 `docs/PITFALLS_AND_HARDWARE_BUGS.md`。
- **理解栈**：Mac 侧 ffmpeg 抽帧 + OCR（macOS Vision/开源 OCR）+ Claude 多模态；端侧 LiteRT OCR/检测作为离线/隐私增强（复用 spatialml-litert）；屏显结构化（BIOS/控制台/字幕）用小模型/规则。
- **空间对齐与标注**：复用 Argus 的深度钉标签与 spatial-measure 几何；空间屏用 WebSpatial/Spatial Compose 面板接收 JPEG/帧流（或 `cast flv-start` 的 HTTP-FLV）。
- **动作面**：源机 SSH/串口/ADB 经 spacepro 桥；物理操作转人工指引卡；安全分级同 Argus。
- **避坑**：HDCP 内容需源端关闭；YUY2 未压缩带宽坑（uvc-check 先判，默认 MJPEG/降分辨率）；PD 供电顺序与 USB-C 翻转 180°（`docs/PLAYSTATION_AND_BEYOND_VISION.md` 已沉淀）。

**MVP 范围（1–3 天）**

- **Day 1**：MS2130 → Mac ffmpeg 取帧快照 + OCR + 推到头显空间面板；`uvc-check`/信号发现流程跑通；选定一个演示场景（推荐：一台显示 BIOS/恢复报错的 Mac 或一台交换机控制台，用预置画面/真实设备）。
- **Day 2**：Mac Claude 读屏诊断 + 生成分步修复指引；接一条带外通道（SSH/串口日志或 ADB）做联动；实现步骤卡与「重拍确认」。
- **Day 3**：空间屏按深度贴齐设备 + 箭头标签钉回 + 一份诊断报告；做 Dock HDMI 应用层取帧可行性 spike 并记录；录制 90 秒「HDMI 救砖 → Agent 读 BIOS → 指引/联动修复 → 标签钉设备」演示。

**惊艳点**：独占官方拓展坞 HDMI/全功能 USB-C 输入这一稀缺能力，给变砖 Mac、交换机控制台、PS5、显微镜等无 API 设备装上 Agent 眼睛，救砖故事 + 赛博硬件封面感强、评委记忆点突出（wow 7.9、value 8.0）；但取帧理解机制与 Argus 重叠，定位为 Argus 的「非相机输入适配器」。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| Dock HDMI 输入流不对第三方应用开放 | MVP 走 MS2130→Mac 取帧的务实路径；Dock 作系统显示 + spike 验证；不把 MVP 押在专有管线上 |
| UVC 带宽/供电/HDCP 坑 | uvc-check 判带宽、默认 MJPEG；PD 先接与翻转指引；源端关 HDCP |
| 自有 App 消费 UVC 帧无现成代码 | 3 天用 Mac ffmpeg/AVFoundation + WS 推帧；设备端 UVC 直取列为后续 |
| 与 Argus/Bench Eye 机制重叠 | 外接义眼是 Argus 感知栈的外部视频源适配器；与 devtools 卷 Bench Eye（c18，三合一验收台）共用 `internal/bench`，本卷聚焦「Agent 读屏诊断救砖」叙事 |
| 救砖场景高危（误操作变砖） | 只读诊断 + 人工执行物理/刷写；Agent 不代劳高危；步骤需用户确认 |
| 受众偏硬核、规模中等 | 作为 Argus 的场景纵深与比赛硬件记忆点；设备 profile 与剧本开源 |

**挂靠项目 / 新仓库名建议**：控制面并入 **`pico-space-pro-kit`** 规划中的 `internal/bench`（与 devtools-cli Top 5 Bench Eye 同源，复用 `internal/gaming` 的 `uvc-check`、`xr dock-status`、`cast camera`）；感知/标注复用 Top 1 **Argus**；头显空间面板新仓 **`external-eye-xr`**；硬件事实依据 `docs/PLAYSTATION_AND_BEYOND_VISION.md`、`docs/PITFALLS_AND_HARDWARE_BUGS.md`。

---

### Top 9 · 眼神评审庭：多 Agent 对抗审 PR，视线盖章

**编号 c3 ｜ 总分 22.4/30（wow 8.4 · feasible 7.0 · value 7.0）**

- **一句话卖点**：PR 后，安全/性能/架构 Agent 在 3D 代码墙辩论：端侧模型秒报警，Mac 深审；凝视裁决，当庭改完测试。
- **目标用户**：大学生与开源 contributor（PR 评审学习）、大厂 PM 与技术负责人（多视角评审）、B 站 UP 主与 Z 世代玩家（「AI 评审法庭」短视频梗）、PICO 开发者（用本工具审空间 App PR）。

**核心体验流程（眼手交互）**

1. **开庭**：凝视一个 PR（经 `gh` 拉取或 GazeDrop 胶囊投递的 diff）pinch「开庭」；评审庭在空间中展开一面 3D 代码墙（按文件分面板、diff hunk 带行号），三个评审 Agent 就位——安全、性能、架构（各自独立上下文/子 Agent，可在隔离 worktree 或只读分析）。
2. **分层快审**：端侧规则/小模型先秒级扫出确定性问题（密钥、危险命令、16KB 对齐、spatial-lint 规则、常见反模式；端侧 3B 快审在 3 天 MVP 降级为规则 + Mac 审）；Mac 上的强模型做深度审查，把意见以彩色图钉钉到具体 `file:line`，并生成「指控卡」（问题、证据、建议补丁、置信度）。
3. **当庭辩论**：评审 Agent 的意见以对话卡/辩论流呈现——安全 Agent 指出注入风险，架构 Agent 反驳「该处边界已隔离」，性能 Agent 补充复杂度；用户沿代码墙走动，凝视图钉展开证据与代码上下文，可语音追问「安全和性能各自再确认这一处」，Agent 重新取证据对辩。
4. **凝视裁决**：每个争议 hunk 下方有「采纳修复 / 驳回 / 再议」裁决区；凝视裁决按钮 dwell + pinch（敲槌动效 + 音效）即盖章；采纳的修复补丁经 MCP/bridge 应用到 worktree，自动跑 lint 与测试；驳回要求填写理由（语音转写）。
5. **当庭改完测试**：修复后代码墙对应 hunk 刷新，测试结果以绿/红徽章钉在庭上；失败则把报错交给修复 Agent 再改（限轮次）；全部裁决完成后生成判决书（评审意见 + 裁决 + 测试结果），可经 `gh` 评论回贴 PR（写入前预览授权）或存为胶囊。
6. **剧场回放**：庭审过程（眼动轨迹、图钉、辩论流、裁决）可录为「评审法庭」短视频/回放，供社区传播与团队复盘。

**技术方案**

- **评审编排**：Mac 侧 Go/Node 编排器（并入 `spacepro agent` 生态或新仓 `gaze-review-court` 服务）：`gh pr diff/view` 取 PR；多评审 Agent 用 Claude Code 子 Agent/多会话（hooks/JSONL 事件进 Swarm Deck 同一事件总线）；规则层复用 `tools/spatial-lint` 与自定义 tree-sitter/grep 规则；深度审走 Mac Claude；端侧 Qwen2.5-3B 做评论 triage/摘要（可选，3 天内不依赖）。
- **空间代码墙**：Spatial Compose/WebSpatial 渲染 diff 面板与行号图钉；凝视→行映射复用 GazeCode 的标定与命中模块；辩论流用空间卡片 + 可选 TTS（逐词高亮后置）。
- **裁决与入仓**：裁决动作经 agent bridge/MCP 写工具应用补丁（`git apply`/编辑）→ 跑测试 → 回写；PR 评论经 `gh`（用户授权）；审批契约复用 GazeSign 分级确认与审计。
- **演示可靠性**：准备一个含 2–3 个预置问题的小 PR（如硬编码密钥、N+1、错误处理缺失），评审 Agent 真实调用工具产出真实意见；「辩论」由真实多 Agent 输出编排，不写死剧本，演示视频可加剪辑。

**MVP 范围（1–3 天）**

- **Day 1**：拉取一个真实/预置 PR 的 diff，Mac 侧跑 2 个评审 Agent（规则 + Claude）产出带行号意见；头显渲染 3 文件以内的代码墙 + 行号图钉 + 凝视展开。
- **Day 2**：辩论流卡片 + 语音追问（接 HoloVoice）+ 裁决区（凝视 dwell+pinch 敲槌）；采纳一个修复 → MCP 应用 → 跑测试 → 徽章回显。
- **Day 3**：判决书生成 + `gh` 评论 dry-run/授权回贴 + 庭审录制；产出 90 秒「多 Agent 法庭辩论 → 凝视敲槌 → 当庭修复测试」演示。

**惊艳点**：多 Agent 在 3D 代码墙当庭对抗辩论、凝视敲槌裁决，戏剧冲突和梗密度最高，适合剪「AI 评审法庭」短视频（wow 8.4）；但核心审查流程已被 Claude Code 原生覆盖，空间墙相对 IDE/终端的日常效率增益有限，需靠舞台化与行号锚定的 walkthrough 取胜（value 7.0）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 辩论易显剧本化/为戏剧而戏剧 | 意见与工具调用全部真实；戏剧化只在呈现层；预置 PR 仅用于演示稳定性 |
| 与 GazeCode/Swarm Deck 审批内核重叠 | 复用行号映射、agent bridge 与 GazeSign 审批；本点子专注「多视角对抗评审 + 裁决剧场」 |
| 端侧 3B 快审 3 天做不完 | MVP 用规则 + Mac 审；端侧模型只做评论摘要/triage 或后置 |
| 多 Agent 评审成本/延迟 | 规则先行过滤；评审 Agent 限 2–3 个、限轮次；演示用小 PR |
| 凝视裁决误触 | dwell 阈值 + pinch 双确认；裁决卡显示补丁摘要；驳回/采纳均可撤销到测试前 |
| 回贴 PR/写仓库的授权 | `gh` 评论与推送需用户明确授权 + dry-run；演示用测试仓库 |

**挂靠项目 / 新仓库名建议**：评审编排与 MCP 动作并入 **`pico-space-pro-kit`** agent bridge（或新仓 **`gaze-review-court-xr`** 含头显客户端与编排服务）；代码墙/凝视行映射复用 Top 3 GazeCode；多 Agent 状态挂 Top 6 Swarm Deck/Persona；审批复用 GazeSign；PR 操作走 `gh`；与 productivity 卷 Top 6 GazeReview × Mergewalk（眼动困惑度评审）是同族不同切面。

---

### Top 10 · 真机墙 QA 蜂群：Agent 戴头显替你测遍设备

**编号 c11 ｜ 总分 21.8/30（wow 6.8 · feasible 7.0 · value 8.0）**

- **一句话卖点**：头显与安卓真机成屏墙，QA Agent 经 ADB 装包、眼手遍历、抓日志；失败机红框，bug 钉现场附 3D 回放。
- **目标用户**：PICO/安卓独立游戏开发者与工作室（多设备兼容）、visionOS/XR 设计师（空间 UX 验收）、PICO 系统工程师与 QA 团队、开源项目维护者（CI 设备矩阵）、大赛参赛者（提交前自检）。

**核心体验流程（眼手交互）**

1. **组墙**：`spacepro fleetd` 枚举 USB 与无线 ADB 节点（头显自身 `127.0.0.1:15555`、USB/无线安卓真机、多台 PICO），在空间中把每台设备渲染为一个屏墙瓦片/工位，实时缩略屏 + 状态色（在线/装包中/测试中/失败）；物理设备可按桌面真实位置锚定，或排成虚拟墙。
2. **下意图**：用户用语音/面板输入测试意图（「把新版本在三台设备上跑一遍核心路径：启动→凝视菜单→进入关卡→玩 2 分钟」）；QA Agent 把意图转成结构化交互脚本（选择器/坐标/时序 + 断言），经 `spacepro xr interact/input-probe`、`pico-cli interact query/act/batch/route` 语义 UI 操作与 `adb input` 下发。
3. **遍历采证**：每节点并行/串行执行脚本，同时采屏录（`capture-video`）、截图、logcat（FATAL/ANR）、Perfetto 性能与内存/温度；`scene-inspect`/`a11y-audit` 读场景树与无障碍树；QA Agent 的视觉 judge 看帧判卡关、黑屏、穿模、UI 错位与崩溃，端侧 NPU 可做廉价异常初筛。
4. **失败红框**：检出问题的设备瓦片红闪并在对应帧上框出异常区域；凝视红框展开 bug 卡（现象、日志、性能曲线、复现步骤、置信度）；bug 以空间锚点钉在「出事的那一帧/那台设备」上，pinch 可拉 3D 回放（录屏 + 事件时间轴 + 日志对齐）。
5. **报告与闭环**：跑完生成带空间锚点与回放的 QA 报告（JSON/HTML + JUnit 式结果），可挂 GitHub Check；确认的 bug 打包成 Context Capsule 回投铸镜厂 Forge（Top 2）修复流水线，修复后自动重新装包回归，形成「测→报→修→验」闭环。
6. **人在环补测**：对 6DoF 眼手交互无法自动注入的部分，用户戴头显按脚本真实走一遍，眼手轨迹经录制（Space Tape/controller-tracker-harness）成为可回放剧本，Agent 据轨迹与帧做视觉判定。

**技术方案**

- **设备舰队**：`pico-space-pro-kit` 新增 `internal/fleet` 与 `spacepro fleet list|wall|run|report`、`spacepro_fleet_*` MCP；枚举 `adb devices -l` + Android 16 无线调试 mDNS；每节点复用 `internal/adb`、`internal/xr`、`internal/cast`；采集复用 soak-test（logcat FATAL/ANR 扫描）、capture-video、Perfetto、a11y/scene inspect。
- **QA Agent 与脚本**：Mac 侧 QA 编排（Claude Code + MCP）把自然语言意图编译为 `.spacetest.yaml`/交互脚本（对齐 devtools 卷 `spacepro qa` 的声明式验收）；执行器混合三种注入：ADB `input`（2D 安卓 App）、`spacepro xr interact`/`pico-cli` 语义 UI（PICO 面板/App Functions）、录制眼手磁带回放（6DoF）。
- **视觉判定**：帧 + 场景树 + a11y 树 + logcat 四源 judge；结构化信号（崩溃/ANR/性能阈值）优先，VLM 判视觉异常（卡关/穿模/错位）；NPU 初筛复用 spatialml-litert。
- **空间墙与报告**：新仓 `device-wall-qa-xr`（Spatial Compose 屏墙 + bug 锚点 + 回放）；报告产物可被 Forge/CI 消费；复用本机 `pico-xr-qa`/`ego-qa` 无头 QA 流程与 `pico-ego-qa` 技能的既有实践。
- **闭环**：bug 胶囊（Top 4）→ Forge（Top 2）worktree 修复 → sideload → fleet 回归。

**MVP 范围（1–3 天）**

- **Day 1**：fleet 枚举 2–3 个 ADB 节点（头显 + 一台安卓真机或两个无线目标）；单设备跑通「装包 → 脚本遍历（adb input + xr interact）→ 录屏 + logcat + a11y」。
- **Day 2**：Mac QA Agent 把一条测试意图转脚本并执行；视觉 judge 对采集帧判崩溃/卡屏/明显错位，产出带帧证据的 bug 列表；空间屏墙渲染 2–3 瓦片 + 状态色。
- **Day 3**：失败红框 + bug 卡 + 回放面板 + 锚点报告；把一个 bug 胶囊送 Forge 式修复（可手动触发修复命令）并回归；录制 90 秒「屏墙 → 自动遍历 → 失败红框 → 3D 回放 → 回 Forge 修复」演示。

**惊艳点**：头显与安卓真机成屏墙，QA Agent 装包遍历抓日志、失败机红框、bug 钉现场附 3D 回放，对游戏和测试团队有说服力且画面整齐；技术栈全部现成且已有 pico-xr-qa 基础，B 端与开源工具价值扎实（value 8.0、feasible 7.0）；短板是本质 B 端工具、缺少非看不可的魔法瞬间（wow 6.8）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 3D 空间应用的 6DoF 眼手自动遍历缺注入手段 | MVP 用 2D ADB + 语义 UI 注入 + 真人眼手磁带回放；不承诺全自动 6DoF |
| 多机墙硬件规模有限 | fleetd 支持任意节点，演示用 2–3 台；报告/脚本可在 CI 设备矩阵扩展 |
| 视觉判 bug 误报 | 结构化信号（logcat/a11y/性能）优先，VLM 判定带置信度 + 人工确认 |
| 与 devtools 卷 spacepro qa（Top1）/Space Tape（Top2）重叠 | c11 是多设备屏墙 + QA Agent 意图编译 + 锚点回放的上层；单设备 CI 机器人与磁带引擎复用其规划契约 |
| B 端受众、大众传播弱 | 以开源 fleet QA 工具 + 比赛工程奖 + Forge 自举闭环叙事；用本仓自身 App 做 dogfood |
| 长时间录屏/性能采集的设备负担 | 按需采集 + 分段 + 资源上限；soak 模式与短测模式分开 |

**挂靠项目 / 新仓库名建议**：舰队枚举与采集并入 **`pico-space-pro-kit`**（`internal/fleet` + 扩展 `internal/xr`/`internal/qa`，与 devtools 卷 `spacepro qa` 同契约）；空间屏墙客户端新仓 **`device-wall-qa-xr`**（或 `fleet-qa-xr`）；复用 **`pico-xr-qa`**/`ego-qa` 无头流程与 `pico-cli`；bug 交接用 **`gazedrop-xr`** 胶囊（Top 4）；修复闭环回 **Forge**（Top 2）；视觉判定复用 **Argus**（Top 1）。

---

## 3. 其余候选一览表（10 个）

| 标题 | 总分 | 一句话 |
| :--- | ---: | :--- |
| 教学科研空间台：公式论文变可拧参数的活仿真 | 21.8 | 看一眼黑板公式或论文图表，端侧识别成 LaTeX，Claude 当场编成可拧参数的仿真并锚在板旁；学生眼动汇成教师热力。 |
| 外接片源理解：游戏画面翻译与镜头拉片/片库检索 | 21.2 | 主机游戏外文对白经端侧 OCR 加小模型实时中译贴回原框，离线可用；影视画面自动拆镜头语法，片库按语义搜成空间镜头墙。 |
| Ghost Hands 安卓之手：ADB 幽灵手操作整个安卓生态 | 21.1 | 头显上，视觉 Agent 读界面树与屏流，经 ADB 操作报销挂号银行等无 API App；点击显幽灵手，付款凝视批准。 |
| RoomMemory：钉在真实坐标里的房间语义记忆 | 21.0 | 头显把房间建成带 3D 坐标与时间线的语义记忆；问「上周白板方案怎么定的」，它带你走到原位，把当时画面重播。 |
| 适老照护 Agent：药盒光签、防摔体检与远程接手 | 20.2 | 扫药柜自动建档，服药光签锚在药盒、拿药打卡、漏服提醒并通知子女；深度扫描标出摔倒隐患并预演改造；爸妈卡住远程接手。 |
| 无障碍空间 Agent：声锚、手语指挥与触觉乐谱 | 19.7 | 为听障者把门铃、火警等声识别并钉在声源方位，成余光光标与触觉；手语直接指挥 Claude Code；音乐转触觉乐谱。 |
| 音乐空间工坊：扒谱、面板鬼魂、声学矫正与采样 | 19.4 | 看演奏或合成器，Agent 融合手追、画面与 MIDI 扒谱、读旋钮复现音色；盯声源说「收」即采样入库。 |
| 直播空间班组：弹幕任务卡、视觉导播与自动切片 | 18.6 | 戴头显直播，弹幕成卡喂 Claude 修 bug；视觉 Agent 看懂机位即切镜、眼神切场景；直播自动剪出高光。 |
| Pocket Brain 腰带端脑：离线 3B 工具 Agent 与脱敏门卫 | 18.1 | 盒内常驻 3B 模型，断网能语音、经 ADB/MCP 操控头显舰队；难活交 Mac 大模型；密钥帧先经 NPU 脱敏。 |
| 安全研究空间台：硬件逆向探针与现场取证报告 | 18.0 | 透视识别电路板芯片丝印，逻辑分析仪协议流如光沿导线，语音让 Claude 写逆向脚本；现场边走边取证，走完出带锚点报告。 |

> 备注：本表按总分降序。首位「教学科研空间台」21.8 与 Top 10 末位 c11（真机墙 QA）同分：c11 所在融合簇吸收 6 个原始点子、直接命中 PICO/独立游戏开发者的设备兼容痛点且技术栈全部现成，按融合评审规则保留在 Top 10；教学台是 Top 5 白板炼金向教育纵深的自然延伸（公式 LaTeX → 可交互仿真 + 眼动热力），建议作为白板炼金之后的第一个垂直包。REST 中多个候选是 Top 10 的切片或延伸：`Ghost Hands` 与 productivity 卷 Top 3 GhostHand、devtools 卷 Top 4 同源，是 Argus 视觉 + ADB 动作的办公覆盖层；`RoomMemory` 与 Top 4 胶囊锚点、Top 7 证据回放共用空间记忆栈；`无障碍空间 Agent` 与 Top 7 共用 HoloVoice 声锚并扩展手语/触觉；`Pocket Brain` 是端侧 3B + 脱敏门卫的分体形态，为 Argus/Forge 提供离线算力档；`外接片源理解` 与 Top 8 共用 UVC/HDMI 取帧与 OCR；`安全研究空间台` 是 Top 1 Argus 在硬件逆向场景的垂直化；`适老照护`、`音乐空间工坊`、`直播空间班组` 分别面向照护、创作与直播垂直人群，空间奇观与 Agent 闭环均可挂靠本卷公共契约后续展开。

---

## 4. 组合与落地路线建议（赛期视角，2026-12-04 → 12-19）

1. **先冻结四套公共契约（Day 0，半天）**：① **Argus 视觉工具契约**（`gaze_frame/depth_ray/scene_snapshot/annotate` + observe→act→verify，c4/c6/c5/c11/c13 共用）；② **活胶囊 v1.1**（`.agctx.json` 扩展 session/git/checkpoint/gazeKeyframes/anchors，c8 为规范主，c9/c3/c11 交接共用）；③ **Agent 事件桥契约**（`spacepro agent discover/bridge` 的归一化 run/node/event/cost + hooks/JSONL/tmux 适配，c2/c9/c3 共用，与 productivity 卷 SwarmOrchestra 同一 schema）；④ **审批与审计 schema**（`intent/diff/factors/ttl/decision/audit`，所有写动作统一门禁）。新点子只做协议的皮肤或适配器。
2. **冠军主攻（3 天）：Argus 共眼（c4）**。它独占 Space Pro 眼动+深度+相机组合，wow/value 双高且能成为全卷感知开源桥；3 天切片锁定「工作台三故障物 → 注视裁剪 → Mac Claude 诊断 → MCP/SSH/ADB 动作 → 深度钉标签 → 重拍验收」。实现本身按本卷主张拆成原子 Workflow：感知服务、标定几何、MCP 工具、标注层、演示视频各一个可并行小任务。
3. **乘数底座并行（可由另一成员/Agent 同期推进）：铸镜厂 Forge（c1）**。它既是 Top 2 候选，也是生产方式——用 Forge 自己的「生成→装机→截图/树/日志回喂→PR 附验收视频」链路生产 Argus/GazeCode/Capsule 的 MVP；同步准备 Vibe Lab 与 PICO Space Program 提交材料（截止 2026-12-19，规则以 `spaceprogram-cn.picoxr.com` 与官方 Devpost 为准，提交前复核）。
4. **交互旗舰与协议最稳切片**：**GazeCode（c2）** 先做 Day 1 的凝视→自有代码面板行号精度 spike（这是全案最大技术不确定性），精度达标再铺语音改码与凝视批 Diff；**Context Capsule（c8）** 作为可行性最高的独立交付，3 天内做出可上手版本并发布胶囊协议说明，攒开源杠杆。
5. **高奇观单线切片（各 1–2 天）**：**白板炼金（c6）** 用预置工整白板保「草图→项目→锚回」单向魔法；**在场纪要桥（c13）** 直接复用 HoloVoice v0.2 与 OpenLark，出带证据的纪要草稿；**外接义眼（c5）** 以 MS2130→Mac 取帧务实路径出救砖故事，Dock 取帧只做 spike；**真机墙 QA（c11）** 与 devtools 卷 `spacepro qa` 合流，出 2–3 节点屏墙。
6. **编排与评审后置但留接口**：**Swarm Deck（c9）** 3 天只交 3–5 真实会话状态墙 + 一个真实审批 + 胶囊交接；**眼神评审庭（c3）** 复用 GazeCode 行映射与 agent bridge，用预置 PR 出法庭演示。二者的完整 DAG、几十路编制与端侧快审列入赛后路线。
7. **统一安全与零泄漏纪律**：只读默认、写操作分级确认、高风险空间签名、短 TTL 令牌、只增审计、凭据零明文进头显/录屏/公开仓库；相机按需采集与指示；公开素材与文档只用公开仓库内容、测试账号与模拟数据；提交前跑 `scripts/zero-leak-audit.sh` 与 `spacepro` 脱敏。跨卷协作以本文件与 `productivity.md`/`devtools-cli.md`/`cross-device.md`/`media.md` 的契约映射为准，避免重复造桥。

---

## 5. 主要公开依据（仓库、平台与协议）

- `Boulea7/pico-space-pro-kit`：README 与 `skills/spacepro/SKILL.md`（Go 静态 CLI + 64 项 MCP 工具 / 36 项只读、`spacepro mcp serve --readonly|--allow-write`、信封与退出码、安全分级）、`docs/AGENT_ONBOARDING_PLAYBOOK.md`（三伴侣服务端口与八仓生态、`offline tunnel --profile persona|buffin|openlark`）、`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`（170+ OpenXR 扩展、`XR_EXT_eye_gaze_interaction`/`XR_PICO_eye_tracking`、`XR_META_environment_depth`、IMX611 dToF、`XR_PICO_secure_mixed_reality`/`XR_PICO_readback_tensor`、26 关节手追踪、72–90 Hz）、`docs/SPATIAL_DEV_ROUTES.md`（Spatial SDK `com.pico.spatial:bom:6.3.4`、`@webspatial/react-sdk@2.0.0`、Unity `com.bytedance.pico.xr 6.3.2`）、`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md` 与 `docs/SM8850P_OFFLINE_BENCHMARKS.md`（16 GB RAM、Shared Space MemAvailable≈4.25 GB、Qwen2.5-3B Q4 RSS 2.3–2.8 GB、HY-MT1.5-1.8B、Hexagon FastRPC/ggml-hexagon 坑、Oryon CPU `-t 4` 稳定档）、`docs/WIRELESS_AND_NETWORKING.md`（USB/无线 ADB `127.0.0.1:15555`、`spacepro-sshd :2222`、tailcat）、`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`（PICO 互联三屏封顶、第四块返回 −1、RemoteDisplay 几何限制）、`docs/PLAYSTATION_AND_BEYOND_VISION.md`（MS2130 UVC 内核支持、`gaming uvc-check`、HDCP/PD/翻转避坑、官方 Dock DP/HDMI/USB-C 输入）、`docs/PITFALLS_AND_HARDWARE_BUGS.md`（phantom 进程上限与 `system phantom-fix`、Spatial Compose WebView 坑、Dock/UVC 实测）、`docs/OS6_APP_EXPLORATIONS.md`（描图桌三点标定 + 锚点流程）、`examples/{tracing-table,spatial-measure,spatialml-litert,webspatial-react,spatial-compose-kotlin,controller-tracker-harness}`（板面标定/深度射线/LiteRT SecureMR 管线与 `SpatialMLReadbackSnippet.kt`）、`tools/spatial-lint/cli.mjs`（CE/SP 规则、16 KB ELF `0x4000`、包规范）、`scripts/{offline-llm-pack,verify-all-repos,zero-leak-audit,install-gaming-apks}.sh`。
- `Boulea7/gazedrop-xr`（`:9499`）：凝视投递与 `gazedrop://beam` 深链、`ContextCapsule`（`.agctx.json` v1.0 字段）、X25519 握手与配对码/四符文同意门、SHA-256 回执、mDNS 附近设备、StageTracking 眼射线求交与稳定驻留/捏合量产代码、Mac 伴侣 `~/.gazedrop/inbox/`。
- `Boulea7/holovoice-xr`（`:9488`）：前台麦克风守护、sherpa-onnx（TEN-VAD / SenseVoiceSmall / CAM++ 声纹聚类）、离线流式双语字幕与说话人空间锚定、Camera2 面部/口型相关路径、`spacepro captions` 通道。
- `Boulea7/netsight-mr`（`:9477`）：netdeck-bridge 协议（mDNS `_netsight._tcp`、六位配对、scope/anchors/actions/`confirm_token`）。
- `Boulea7/neon-coaster-xr` 及本仓 `examples/orbit-courier`、`examples/echo-garden`、`examples/perspective-postcards`：空间游戏与眼手交互/锚点/美术模板（引力邮差、回声花园、借景邮票等）。
- 生态项目 `persona`（`nwverse/persona`，公开仓库：跨机会话编排、Claude 进程环境变量扫描、`sessions/<pid>.json` 映射、herdr `pane read`、transcript 增量确认、visionOS Needs You ornament）、`buffin`（PICO Spatial APK：WebView + Kotlin 桥、Android Keystore + SPKI 证书固定 TLS 1.3、`buffin pair` 一次性链接、会话/审批/diff/终端接管/3D 项目地图）、`open-lark`/`olk`（本地飞书读取服务与授权写/dry-run 流程）：被本仓 `scripts/verify-all-repos.sh` 与 `docs/AGENT_ONBOARDING_PLAYBOOK.md` 列为八仓生态并由 `offline tunnel` 集成。
- 调研底稿 `docs/research/claude-sweep/agent-xr.md`（2026-12-04，含 49 个来源复核）：JarVS（空间 VSCode + worktree 多 Agent 窗，App Store $8.99/¥58）、Multiplex（Apache-2.0，tmux/herdr 舰队瓦片墙与 6 种 Agent CLI 状态识别、`mpx bind` PIN）、Desklings（MIT，Claude Code 14 事件 hooks → loopback `:47811` → deskd → TLS-PSK WS `:47812` → Bonjour `_desklings._tcp` → 会话机器人状态语言与 `DESKLINGS_DEMO`）、glas.sh、Dictare（MIT，本地 Whisper/Parakeet + OpenVIP/SSE 免焦点投递）、AgentWire（Apache-2.0 浏览器舰队驾驶舱 + 语音 shim）、DashVox（语音遥控 Claude/Codex）、Vibeview（MIT Go，读 `~/.claude` JSONL → SSE 看板 `:4880`）、claude-code-race、cccodroid/horus/mobile-codex（Android 原生 Agent 运行时，均未在 PICO 验证）、Claude Code 官方 Hooks 文档（事件/HTTP hook/`PermissionRequest` 决策/`session_id`/`transcript_path`）、`@picoxr/pico-cli@1.0.0` 与 `Pico-Developer/PICO-Intelligent-Plugins`（13 种 Agent 宿主、18/18/17 Skill）、Vibe Lab 与 PICO Space Program。
- PICO 官方公开资料：PICO Space Pro / B3110 / SM8850P / PICO OS 6 / Android 16 规格与发售信息、PICO Spatial SDK 6.3.4 / Spatial Compose（Tracking Pack `EyeTrackingProvider`/`HandTrackingProvider`/`WorldTrackingManager`、Cloud Crystal）、OpenXR 扩展与权限（`EYE_TRACKING`、`ETFR`、`HAND_TRACKING`、`SPATIAL_DATA`）、SpatialML（SecureMR NPU、LiteRT/QNN、readback 张量、Pipeline Zoo、`pyspatialml-pico`）、WebSpatial 2.0、PICO Connect 多虚拟屏、官方 Connect Dock DP/HDMI/全功能 USB-C 输入、PICO Space Program 与 Vibe Lab 公开页面。
- 其他公开机制：Android Camera2 / USB Host / UVC（`CONFIG_USB_VIDEO_CLASS`）/ Accessibility / uiautomator / MediaCodec / 前台服务 / 16 KB 对齐；macOS AVFoundation/ffmpeg、ScreenCaptureKit、LSP/tree-sitter、Git；sherpa-onnx、LiteRT、QNN、llama.cpp、Ollama/MLX；X25519/Noise/TLS-PSK、mDNS/DNS-SD、WebSocket/SSE、Yjs/CRDT；GitHub CLI 与 Claude Code Hooks/MCP 协议。

---

## 6. Top 10 速览清单（标题｜总分｜挂靠项目｜MVP 一句话）

1. **Argus 共眼：Claude Code 的第一人称透视眼睛｜26.4｜`pico-space-pro-kit`（新增 `internal/argus` + `spacepro argus`/`spacepro_argus_*` MCP）+ 新仓 `argus-eye-xr`（感知/标注 APK）｜注视对齐裁剪帧+深度+眼射线经 NPU 分诊、Mac Claude 视觉诊断、MCP/SSH/ADB 动手，箭头按深度钉回实物并逐步重拍验收，3 天交工作台三故障物闭环。**
2. **铸镜厂 Forge：一句话造空间 App，演示炼 Skill｜26.0｜`pico-space-pro-kit`（新增 `internal/forge` + `spacepro forge` 流水线/MCP，复用 scaffold/sideload/spatial-lint/capture-shot/logcat）+ 新仓 `forge-xr`（语音意图面板）｜语音意图→模板生成→Mac Claude 构建→lint/无线装机→截图场景树日志回喂≤3 轮→PR，再把演示轨迹蒸馏成可复用 Skill，3 天交 2–3 模板切片。**
3. **GazeCode 眼令编程舱：眼选代码、嘴改、凝视批 Diff｜25.6｜新仓 `gazecode-xr`（Spatial Compose 代码面板）+ `pico-space-pro-kit` `internal/agentbridge`（LSP/git/hooks/MCP）+ `holovoice-xr` 语音｜自有代码面板把眼射线映射到 file:line/LSP，离线语音消解「这个」出补丁，3D diff 按块悬浮、凝视半秒+pinch 批准入 git 跑测试，3 天交单仓库闭环。**
4. **Context Capsule：捏起会话，跨设备跨厂商接力｜25.6｜`gazedrop-xr`（`.agctx.json` v1.1 活胶囊 + X25519/配对）+ `pico-space-pro-kit` `internal/capsule` 中继（SSH 隧道/tailcat/MCP）｜在已验证加密胶囊上扩 session id/git 状态/日志断点/注视关键帧，Go 中继跨机同步、胶囊绑锚点或投他人，接收端一键 `--resume`/冷启动续跑，3 天交最稳协议切片。**
5. **白板炼金：草图当场长成可跑项目并钉回白板｜24.5｜新仓 `board-alchemy-xr` + 复用 `pico-space-pro-kit` `examples/tracing-table`/`spatial-measure`/`spatialml-litert` 与 Forge 流水线｜四点标定矫正白板→NPU/Mac OCR 矢量化出节点边 JSON（低置信按注视裁剪送 VLM）→Claude 经 Forge 生成可跑项目→3D 架构图按同一平面锚回白板并回显 CI，3 天交单向魔法演示。**
6. **Swarm Deck 蜂群指挥台：长在真机上方的多 Agent 编制｜24.2｜新仓 `swarm-deck-xr` + `pico-space-pro-kit` `internal/agentbridge`/`internal/swarm`（hooks+JSONL+journal+SSH），会话后端挂靠 `persona`/`buffin`｜3–5 个真实会话渲染为锚定真机的状态工位（Desklings 色语），凝视看日志、pinch 批准、语音派发、拖拽经胶囊交接，3 天交状态墙+真实审批切片。**
7. **在场纪要桥：会议/课堂的语音 Agent 与声纹路由｜23.5｜`holovoice-xr`（meeting 模式，复用 sherpa-onnx/CAM++/空间锚定）+ `open-lark`/`olk`（授权写纪要草稿）+ Argus 相机/OCR｜离线流式转写+声纹分轨方位锚定，板书幻灯变化抓拍 OCR 并挂时间轴证据，散会 Claude 抽待办出带锚点纪要、经 olk dry-run 生成飞书草稿，3 天交一场模拟会议切片。**
8. **外接义眼：HDMI/UVC 给无 API 设备装 Agent 眼睛｜22.9｜`pico-space-pro-kit` `internal/bench`（复用 `gaming uvc-check`/`xr dock-status`/`cast camera`）+ 新仓 `external-eye-xr` 面板，感知标注复用 Argus｜MS2130→Mac ffmpeg 取帧+OCR+Claude 读 BIOS/控制台诊断，空间屏按深度贴齐设备、箭头钉实物，SSH/ADB 联动、物理键由人按，3 天交一个救砖/控制台场景并 spike Dock 取帧。**
9. **眼神评审庭：多 Agent 对抗审 PR，视线盖章｜22.4｜新仓 `gaze-review-court-xr` + `pico-space-pro-kit` agent bridge/MCP（行映射复用 GazeCode、审批复用 GazeSign）｜一个真实/预置 PR 上安全/性能/架构 Agent 产出钉行号意见并当庭辩论，凝视裁决 dwell+pinch 敲槌→补丁经 MCP 应用跑测试→判决书回贴 PR（授权），3 天交 3 文件代码墙+一次采纳修复。**
10. **真机墙 QA 蜂群：Agent 戴头显替你测遍设备｜21.8｜`pico-space-pro-kit` `internal/fleet`+`spacepro fleet`（复用 xr soak/capture/a11y/input 与 devtools 卷 qa 契约）+ 新仓 `device-wall-qa-xr`，复用 `pico-xr-qa`/ego-qa｜fleetd 枚举 USB/无线 ADB 节点成屏墙，QA Agent 把意图转脚本经 ADB/pico-cli/眼手磁带遍历，录屏日志+视觉判崩，失败红框钉 3D 回放报告并回 Forge 修复回归，3 天交 2–3 节点单闭环。**
