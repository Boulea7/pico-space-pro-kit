# 开发者工具与 CLI 领域头脑风暴：spacepro CLI/MCP 新命令、无线调试、性能剖析、截图录屏自动验收、Agent 技能与头显操控能力

> 领域：**开发者工具与 CLI —— `spacepro` CLI/MCP 新命令、无线调试桥、性能剖析、截图录屏自动验收、Agent 技能沉淀、给 Claude Code / Codex 用的头显操控与 CI 闭环**
> 目标设备：**PICO Space Pro（B3110 / Qualcomm SM8850P / PICO OS 6 / Android 16；计算单元 + 眼镜分体；眼手交互为主，手柄与腰带配件）**
> 成文日期：2026-12-04（PICO Space Program 线下真机测期 12-04 至 12-18 的第一天；作品提交截止 2026-12-19 09:00 UTC+8）
> 资料边界：仅基于公开仓库（`Boulea7/pico-space-pro-kit` 的 `cmd/`、`internal/`、`examples/`、`tools/spatial-lint`、`skills/`、`docs/`、`.github/workflows/`）、`Boulea7/netsight-mr`、`Boulea7/holovoice-xr`、`Boulea7/gazedrop-xr` 等公开仓库，以及 PICO 官方公开开发者文档与公开协议；不含任何个人信息、内网主机名、地址、设备序列号或凭据。
> 评分来源：本领域 25 个候选（Top 10 详案 + 15 个其余候选）经独立游戏开发者、visionOS 设计师、B 站科技区 UP 主、互联网打工人、主机玩家、听障用户、智能家居发烧友、赛博朋克粉丝、Z 世代玩梗者、应用商店编辑、PICO 系统工程师、重度 Claude Code/Codex 程序员、开源维护者、安全研究员、音乐人、主播等多类角色加权评审后的融合排序。

---

## 0. 领域洞察：XR 开发工具正处在「Playwright 之前」，而 spacepro 已经把零件备齐了

**每一个新平台的开发者生态，都是被工具链的成熟度而非硬件参数拉开差距的。** 2010 年的 Android 有 ADB 但没有自动化验收；2015 年的 Web 有浏览器但没有可版本化的端到端回归；今天的 PICO Space Pro 有眼追、手追、彩色透视、dToF 深度、空间锚点和 170+ OpenXR 扩展，有官方 Spatial SDK / Spatial Compose / WebSpatial / Unity 四条开发路线，却几乎没有一套「写好剧本 → 无人值守在真机上跑 → 产出带证据的 pass/fail → 失败回灌 Agent 改码」的开源流水线。大赛评分表把 **「30 分钟无崩溃」** 列为硬红线，把 **多窗口** 列为基本要求，把 **开源及可二次开发** 列为加分项——这三条恰好都是工具链问题，不是创意问题。

`pico-space-pro-kit` 已经把这条流水线的**零件**造好了，而且全部在真机上验证过：

- **契约层**：静态 Go 单二进制 `spacepro`（主机 macOS/Linux + 头显侧 `spacepro-sshd` arm64 静态二进制），统一 JSON 信封 `{ok, schema_version, command, device, data, error{code, category, message, retryable, requires_user_action, remediation, next_commands}}`；默认脱敏；`--dry-run` / `--confirm` 写保护；退出码 `0 ok / 1 runtime / 2 validation / 3 offline / 4 auth-confirm / 5 conflict / 6 locked-retail`。
- **MCP 层**：`spacepro mcp serve` 是 stdio MCP 服务器，工具目录由 Cobra 命令的 schema 反射自动生成（`internal/schema`），命名 `spacepro_<group>_<subcmd>`（连字符转下划线）；当前工作树 `mcp tools --allow-write` 实测 **64 个工具**（只读默认 36 个），新增一个带 `MCPExposed` 标注的 Cobra 命令即自动成为 MCP 工具，无需手写协议注册。这意味着本文件所有新命令都天然是 Claude Code / Codex 可调用的工具。
- **连接层**：`wireless up` 维护四层无线桥——WireGuard 回环 `127.0.0.1:15555` 无线 ADB、`spacepro-sshd :2222`（支持 `ssh -R` / `tcpip-forward`）、USB 反向、NCM/双千兆；`wireless bridge-install` 装用户级 LaunchAgent 保活 tailcat 转发与 ssh config；代码与 SKILL 铁律明确禁止在 USB 串口上绑 `adb reverse`（否则拔线触发 `UsbFfs` 覆写、所有反向隧道蒸发）。
- **部署层**：`offline sideload` 支持单包与 split APK，内置 Android 16 **16 KB ELF 页对齐（`0x4000`）预检**；`system verify-apk` 校验签名与 SHA-256；`offline probe` 盘点 RAM/UFS/FastRPC/OpenCL/UVC/GMS-free。
- **观测与操控原语**：`xr interact --mode query|act|perform` 经 `@picoxr/pico-cli` 驱动 Spatial 语义节点（id/文本/动作/action-id）；`xr scene-inspect` 导出 ECS 层级；`xr a11y-audit` 无障碍审计；`xr capture-shot --spatial` 出左右目空间截图；`xr capture-video` 与 `cast flv-start`（设备 `:3342` 4K HTTP-FLV，主机桥接 `127.0.0.1:13342`）、`cast camera`（scrcpy 且强制 `--no-audio` 守卫）；`xr perfetto` 性能 trace；`xr soak-test --package --duration --interval` 轮询 PID 存活、PSS 趋势与 FATAL/ANR；`xr input-probe` 验证 6DoF/手柄；`xr openxr-probe` 核实扩展；`system support-bundle` 走脱敏打包。
- **静态规则层**：`tools/spatial-lint` 现有 **30 条规则**（`CE-001`–`CE-016`、`SP-A11Y-001`、`SP-ANDROID-001..004`、`SP-ERG-001..003`、`SP-MANIFEST-001..002`、`SP-VIBELAB-001`、`SP-WEBSPATIAL-001`），覆盖 16KB ELF、`PXRC-Package-R1001` 图标、感知权限注释、WebSpatial 禁用 `<Ornament>` 顶锚、release cleartext 等。
- **设备端参考实现**：`examples/controller-tracker-harness` 是可编译的 Spatial Compose 应用，`HardwareTelemetryBridge` 已 import 并启动 `EyeTrackingProvider`、`HandTrackingProvider`（26 关节）、`HMDTrackingProvider`、控制器与 Body 追踪 Provider，带快照模型、NDJSON 式数据结构与 `SpatialHapticBridge`——这是所有「录眼手轨迹」类点子的录制端底座；`examples/spatialml-litert` 给出 SpatialML `securemr`/readback 与 LiteRT/QNN（NPU/FastRPC）管线样例。
- **现场运维脚本**：`scripts/spacepro-stay-awake.sh` 已轮询 `dumpsys power` 的 `mProximityPositive` 佩戴态，只在佩戴时持有 `caffeinate`；`.github/workflows/ci.yml` 已在 ubuntu runner 跑 `go vet`、`go test -race`、双架构交叉编译与 spatial-lint 门禁——**主机侧 CI 骨架已存在，只差「挂着真 PICO 的 self-hosted runner」这一段**。

**但零件不等于流水线。** 当前缺口集中在五件事：

1. **没有声明式剧本**：所有能力都是单条命令，缺少「launch → 凝视锚点/坐标 → dwell → pinch → wait-frame → assert」的 YAML DSL 与 runner，Agent 每次都要临场拼命令、拼 JSON、拼退出码。
2. **没有空间断言**：现有 `soak-test` 只看进程存活与内存，`a11y-audit` 只看静态树；缺少对 gaze 命中、节点 3D 坐标/AABB、立体帧差异、冻结/0FPS、帧预算、锚点漂移的可门禁断言。
3. **没有记录-回放资产**：真人戴一遍的眼手轨迹不能变成可版本化、可在 PR 上确定性重演的回归磁带；探索覆盖全靠人工。
4. **没有多 Agent 共享一台真机的控制面**：多个 Claude Code/Codex/探索子代理并行时会抢 ADB、重复绑 reverse、互相覆盖安装；缺少租约、单写者锁、队列、审计账本与回滚快照。
5. **没有成本分层的 judge**：让强多模态模型逐帧看数百张立体截图既贵又慢；而端侧 NPU 小模型与不限量的轻量模型（Haiku 级）足以完成绝大多数初筛，强模型只应裁决分歧帧与候选 bug。

**由此确立本领域的三条排序判据**：

- **编排杠杆优先于新 API**：Top 10 中前 7 个点子约 80% 的机制是把已真机验证的原语用声明式 runner / 磁带格式 / 租约控制面串起来，主机侧 Go/TypeScript 代码为主，3 天内可出高质量 v1；真正需要新写原生 OpenXR 消费 APK 的深度视觉（c5）与第三方注入回放（c1 的第三降级、c4 的第四级）只作为切片或后置。
- **眼手交互是被测对象本身**：普通移动端 QA 测 tap，空间 QA 必须测 gaze ray、dwell、pinch、双手/手柄切换、头部位姿与立体画面；所有验收证据都应带 gaze 路径、节点框与左右目帧，而不只是一张截图。
- **成本结构决定可持续性**：落实「Ops/强模型省着用、Haiku 不限量做各种探索」的策略——**规则与日志判定零模型成本；端侧 LiteRT/SpatialML（SM8850P NPU/FastRPC）或 Haiku 级便宜 VLM 做数百帧初筛/OCR/聚类；只有初筛与规则分歧的帧、去重后的候选 bug 才升级强模型终审**。蜂群式探索（c3）与磁带批量派生变体（c1）负责把不限量的廉价探索变成覆盖度，分层 judge（c2/c10/c8）负责把昂贵裁决压到最小。

一个贯穿性判断：**`spacepro qa`（c2）是本领域的总装线**，它的声明式剧本、证据格式与分层 judge 是 c1 磁带、c10 GazeQA、c22 SilentQA、c3 蜂群的共同宿主；**`Space Tape`（c1）是回归资产底座**；**`Rig/Hub`（c15）是多 Agent 时代的调度地基**；**`GhostHand`（c4）是 Agent 拥有「空间身体」的操控面**。这四件构成「剧本 → 录制/探索 → 租约调度 → 真机执行 → 分层判定 → 证据回灌」的完整闭环，也是大赛 Agentic Workflow 专项与开源社区最稀缺的样板。

---

## 1. 评分方法

每个点子按三个维度各打 0–10 分，**总分 = 三项之和（满分 30）**：

| 维度 | 含义 |
| :--- | :--- |
| **wow（奇观/传播）** | 第一帧视觉冲击、短视频可信度、跨圈传播力、评委记忆点（如「PR 一开 Claude 自己装包跑验收」「幽灵手在眼前替你点按钮」「黑匣子封存崩溃前 90 秒」） |
| **feasible（1–3 天可行性）** | 对 `pico-space-pro-kit` 既有包/命令/示例的复用度、API/SDK 成熟度、是否需要新原生 APK 或写注入、真机验证状态、硬件在场要求 |
| **value（用户/生态价值）** | 开发者频次与痛点强度、对大赛 30 分钟红线/多窗口/开源加分的覆盖、Agentic 工作流杠杆、社区先发稀缺性、可版本化资产沉淀 |

下文 Top 10 按总分降序（c4 与 c18 同分 24.5，按融合评审的叙事完整度与领域主轴相关性排序）；每个点子给出评分明细、一句话卖点、目标用户、眼手交互流程、具体技术方案、1–3 天 MVP、惊艳点、风险对策与挂靠/新仓建议。

---

## 2. Top 10 点子详案

### Top 1 · spacepro qa：架子上的真 PICO 是 7×24 的空间验收 CI 机器人

**编号 c2 ｜ 总分 27.7/30（wow 8.7 · feasible 9.0 · value 10.0）**

- **一句话卖点**：PR 一开，Claude Code 经 spacepro MCP 自己装 split APK、用眼神和手柄跑声明式验收剧本、看立体视频与 UI 树、按验收清单判 pass/fail，把带 gaze 标注的证据贴回 PR，失败自己改码重建再验。
- **目标用户**：独立游戏/空间应用开发者（大赛参赛队）、重度 Claude Code/Codex 程序员、开源项目维护者、visionOS 设计师做跨平台回归、B 站科技区 UP 主（「架子上的 PICO CI 机器人」系列内容）、应用商店编辑与大赛评委（可直接看 Check 证据）。

**核心体验流程（眼手交互）**

1. **写剧本（人或 Agent）**：开发者在仓库里提交 `.spacetest.yaml`，声明 `launch: {pkg, activity}`、步骤 `gaze-at: {node: cta_start}` 或 `gaze-at: {x: 0.5, y: 0.42, space: spatial}`、`dwell: 600ms`、`pinch`、`wait-frame: 2`、`assert: {node_exists, gaze_hit, no_freeze, budget_ms: 90}`；Claude Code 可先用 `spacepro xr interact query` 拉真实节点树自动生成第一版剧本。
2. **PR 触发与设备就位**：GitHub Actions 的 self-hosted runner（常开 Mac，经 Tailscale/tailcat 与支架上的 PICO 保持 `wireless up` 四层桥；`scripts/spacepro-stay-awake.sh` 跟随佩戴态保活，无人时 `caffeinate` + 桥保活）收到 PR 事件，`spacepro qa run --pr <n>` 先 `doctor`/`wireless status` 预检，租约获取设备锁（见 Top 7）。
3. **装包与跑剧**：`offline sideload` 安装本次构建的 split APK（16KB 预检不过直接 fail 并回贴），启动 App；runner 按剧本驱动——语义节点走 `xr interact act/perform`，坐标/无标签场景走新增的 `xr interact gaze-hit`（gaze ray 与 `capture-shot --spatial` 投影对齐后发 dwell/pinch），每步 `wait-frame` 并抓帧。
4. **取证与判定**：每步保存左右目帧、标注 gaze 路径与节点框的合成图、UI 树 JSON、`logcat`/`dumpsys gfxinfo` 片段；内置静帧/0FPS 冻结检测（把 PITFALLS 里 `SpatialVisibleWebView` 的 `DecorView=INVISIBLE` 坑写成特征检测器：连续 N 帧帧差≈0 且 WebView 节点 `visibilityState=hidden` 即判冻结）与坐标系对齐的 SSIM/实体/锚点 diff（`qa sweep/snapshot`）。
5. **分层 judge**：规则断言零成本直接判；数百帧先过端侧 LiteRT 异常检测或 Haiku 级便宜 VLM 做初筛/OCR；仅分歧帧与可疑片段升级强模型，judge 输出结构化 `pass/fail` + 理由 + 证据指针。
6. **回贴与闭环**：生成 JUnit XML 与 JSON 报告，用已登录的 `gh` 创建 GitHub Check（结论、摘要、标注图、视频 artifact）并回贴 PR 评论；失败证据经 MCP 回灌 Claude Code/Codex，形成「改码 → 重建 → 侧载 → 复验」闭环；剧本与基线图全部入 git，基线变更走 PR 评审。

**技术方案**

- **DSL 与 runner**：新增 `internal/qa` 包，定义 `.spacetest.yaml` schema（步骤类型 `launch/gaze-at/dwell/pinch/pinch-drag/controller-ray/wait-frame/wait-anchor/assert/snapshot/shell`；断言类型 `node_exists/node_text/node_aabb_in_safe_area/gaze_dwell/gaze_hit_order/frame_budget/freeze_detection/ssim_baseline/anchor_drift/no_crash/a11y_clean/lint_clean`）；`spacepro qa run|watch|pr|report|ci` 命令组，全部经现有 Cobra→schema→MCP 反射自动暴露为 `spacepro_qa_run`、`spacepro_qa_session_start`、`spacepro_qa_step`、`spacepro_qa_observe`、`spacepro_qa_judge`、`spacepro_qa_report` 等工具（任务态用 `session_start/step/observe/judge/report` 细粒度工具，供 Agent 交互式跑；`run` 是一次性批跑）。
- **编排复用**：`wireless up` 保活桥；`offline sideload`（含 16KB ELF 预检与 split APK）；`xr interact query/act/perform` + 新增 gaze-hit 点击；`xr capture-shot --spatial` / `capture-video` 取证；`xr a11y-audit`；`tools/spatial-lint` 30 条规则作为 `assert: lint`；`xr perfetto` + `xr soak-test` 作为阈值门禁（帧预算、FATAL/ANR、PSS 趋势）。
- **视觉判定**：主机侧 Go + 轻量 Python/OpenCV worker 做帧差、SSIM（对齐左右目与基线坐标系）、模板/实体 diff；标注图用 Go `image`/SVG 叠加 gaze 折线、命中点、节点 AABB；OCR/异常初筛走 `examples/spatialml-litert` 同款 LiteRT（SM8850P NPU/FastRPC）或主机侧 Haiku 级 VLM API；judge 适配器接口化（`RuleJudge` / `OnDeviceLiteRTJudge` / `CheapVLMJudge` / `StrongVLMJudge`），按置信度与分歧升级，成本与 token 用量写入报告。
- **冻结检测知识库**：把 `docs/PITFALLS_AND_HARDWARE_BUGS.md` 的已知坑编码为检测器规则（WebView 0FPS、16KB ELF 安装失败、sherpa FastRPC SIGILL、UsbFfs 桥断、ps_server 麦克风劫持等），命中即给出 `remediation.next_commands`（沿用信封 error 的 remediation 字段）。
- **CI 与报告**：新增 `.github/workflows/spatial-qa.yml`，`runs-on: [self-hosted, pico, macmini]`（runner 装 `spacepro`、`gh`、ffmpeg、python3；runner 服务用用户级 LaunchAgent）；工作流先跑现有 ubuntu 上的 `ci.yml`（vet/race/lint），再在 self-hosted 上跑 `spacepro qa ci --junit qa-results.xml --json qa-report.json`；`gh api` 创建 Check Runs、`gh pr comment` 贴摘要与标注图（图传 artifact 或仓库 `docs/research/qa-baselines` 之外的 evidence 存储），失败上传 `capture-video` 与 capsule。
- **契约**：复用 JSON 信封与 0..6 退出码——剧本断言失败退出 `1`（runtime/verdict fail）、剧本非法退出 `2`、设备离线退出 `3`、需要确认的写操作（如 `phantom-fix`）在 CI 用预授权配置或跳过；非 TTY 不挂起。

**MVP 范围（1–3 天）**

- Day 1：`internal/qa` 最小 runner + `.spacetest.yaml` 解析（launch/gaze-at 坐标/dwell/pinch/wait-frame/assert 五类）+ 串 `wireless status`、`offline sideload`、`xr interact`、`capture-shot --spatial`；`spacepro qa run --json` 出结构化结果与退出码；用一个现有参赛 App（或 `examples/spatial-compose-kotlin`）跑通「装包→凝视→捏合→截图→node_exists 断言」。
- Day 2：冻结/静帧检测 + SSIM 基线 diff + gaze 路径/节点框标注图 + JUnit/JSON 报告 + `gh` Check/PR 评论回贴（先用一个测试仓库 PR 验证）；接入 `spatial-lint` 与 `soak-test` 作为门禁步骤；`qa watch` 本地热跑模式。
- Day 3：分层 judge（规则 + 一个便宜 VLM/端侧模型适配器 + 分歧升级接口）+ `.github/workflows/spatial-qa.yml` self-hosted 模板与 stay-awake/桥保活脚本说明 + `examples/spacetest/` 示例剧本与 README；录制「PR 一开 Claude 自己验收」3 分钟演示。

**惊艳点**：「PR 一开，架子上的真 PICO 自己装包、用眼神跑验收、把带 gaze 轨迹的立体证据贴回评论，Claude 读失败证据自己改码再验」——这是全案最对味的 AI Agent × 真机 CI 故事；架子上的 PICO 机器人、gaze 标注图、红绿 Check 天然是 B 站封面与短视频素材；它直接守住大赛 30 分钟红线并可覆盖全部参赛应用，是新平台上的先发开源样板（PICO 版 Playwright + CI）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 单台真机被 CI 与人工/其他 Agent 争抢 | 内置租约（Top 7 c15）：`qa run` 先 `lease acquire --ttl`，冲突退出 5 并给 `next_commands`；CI 队列 FIFO；佩戴信号 `mProximityPositive` 为真时把非紧急任务排队或降级只读 |
| 坐标式 gaze 点击在不同分辨率/窗口布局下漂移 | 优先语义节点（`interact query` 的 node id/AABB）；坐标剧本带节点吸附与容差；每步回读命中节点做 verify，未命中自动重试一次并记录 |
| 强模型 judge 成本失控 / Ops 模型额度紧张 | 三层判定 + 成本账本：规则与端侧 NPU/Haiku 级初筛覆盖绝大多数帧，强模型只审分歧；报告输出每阶段调用量与 token；默认 `judge.mode=cheap-first` |
| self-hosted Mac runner 在家中网络/睡眠/桥断时不可用 | 复用 `wireless bridge-install` LaunchAgent + `spacepro-stay-awake.sh`；CI 第一步 `spacepro doctor`，桥断自动 `wireless up` 重连；runner 心跳与 `spacepro hub events` 监控；失败证据走 support-bundle |
| PR 评论/Check 回贴涉及写权限与公开仓库噪音 | 用 `gh` 已登录身份或最小权限 PAT（存钥匙串/runner 环境，不入仓）；只对本仓 PR 回贴；评论可配置 `--comment-mode summary|full|off`；证据图走 artifact 而非提交二进制 |
| 基线 SSIM 因渲染抖动误报 | 基线按设备/OS/构建变体分目录；对齐后比较并设阈值带；只对关键区域（节点 AABB 内）算 diff；基线更新走 PR + 人工/Agent 评审 |

**挂靠项目 / 新仓库名建议**：主体直接并入 **`pico-space-pro-kit`**（新增 `internal/qa`、`cmd/spacepro` 的 `qa` 命令组、`spacepro_qa_*` MCP 工具、`.github/workflows/spatial-qa.yml`、`examples/spacetest/`、`docs/SPACETEST_CI.md`）。若要做成跨 CLI 的独立产品，可新仓 **`spacetest`**（runner + DSL 规范 + GitHub Action `spacetest-action`），但 MVP 阶段必须留在 kit 内以复用全部原语与 MCP 契约。

---

### Top 2 · 「空间磁带」Space Tape / Space Playwright：眼手轨迹录放与可版本化回归剧本引擎

**编号 c1 ｜ 总分 25.1/30（wow 8.1 · feasible 8.0 · value 9.0）**

- **一句话卖点**：一条 `.xrtape` 同时录下头/眼/手 6DoF、捏合、语义节点树与时钟对齐的 logcat/Perfetto/立体帧；真人戴一遍，之后每个 PR 在无人头显上确定性重演，Agent 读差异自修到绿。
- **目标用户**：独立游戏开发者、PICO 系统/引擎工程师、重度 Claude Code/Codex 程序员、开源项目维护者、visionOS 设计师（跨平台交互回归）、安全研究员（行为回放）、音乐人/主播（可复用的表演轨迹）。

**核心体验流程（眼手交互）**

1. **真人录制**：开发者戴上 PICO，运行带录制能力的 harness（或自己的 debug 包挂 tape 录制），按任务脚本自然操作 3–10 分钟：凝视主菜单 CTA → dwell 高亮 → 捏合进入 → 双手缩放面板 → 手柄射线选关 → 捏合开始；录制端以设备单调时钟高频写 gaze ray/置信度、HMD 位姿、26 关节、pinch 状态、控制器 6DoF 与按键。
2. **多源对齐**：主机 `spacepro xr tape record` 同时拉 `xr interact query` 语义树快照（每 500ms 或事件触发 diff）、`adb getevent -lt` HID、`logcat` ring、`xr perfetto` 切片与 `capture-shot --spatial`/FLV 帧索引，全部按 `CLOCK_BOOTTIME` 打时间戳，封成 `.xrtape`（JSONL 事件轨 + 帧索引 + trace 引用 + manifest）。
3. **剧本化与入库**：`spacepro xr tape assert` 把录制自动编译为带断言的回归剧本（节点 3D 存在/坐标、gaze 命中顺序、dwell 时长、立体 SSIM/深度 diff、帧预算）；开发者删减噪声段、补断言，`.xrtape` 与剧本入 git（帧与 trace 走 LFS/artifact 或只存索引）。
4. **PR 重演**：CI 或本地 `spacepro xr tape play tape.xrtape --mode semantic` 在新构建上回放——Spatial Compose/WebSpatial 应用走 `xr interact act/perform` 语义动作；自有 debug 包走 tape-receiver 原样注入 OpenXR 位姿/眼手；任意第三方 App 兜底 ADB input。
5. **差异判定与自修**：replay 产出与录制基线的节点树 diff、gaze 命中偏差、帧/深度差异与性能曲线；失败时 `spacepro xr tape assert` 非零退出并生成证据，Claude Code 经 MCP 读差异 → 改布局/交互 → 侧载 → 同一磁带重放，直到绿。
6. **变体探索**：Haiku 批量派生磁带变体（换注视点、乱序步骤、加长停留、裸手↔手柄切换、边界坐标），作为探索覆盖集与 c3 蜂群的语料。

**技术方案**

- **录制端**：直接扩展 `examples/controller-tracker-harness` 的 `HardwareTelemetryBridge`（已接 `EyeTrackingProvider`、`HandTrackingProvider` 26 关节、`HMDTrackingProvider`、Controller、Body 全部 Provider 与快照模型），新增 NDJSON over TCP/Unix socket（经现有无线桥回传主机 `127.0.0.1`）或先写设备文件再 `adb pull`；事件 schema 含 `t_boot_ns`、`source`、`pose`（position/rotation）、`gaze_ray`（origin/direction/confidence）、`joints[26]`、`pinch`（strength/state）、`controller`（buttons/axes）。
- **磁带格式**：`.xrtape/` 目录或单文件容器（建议 JSONL 多轨 + `frames/` 索引 + `manifest.json` 记录设备型号、PICO OS、OpenXR 扩展、App 版本/SHA-256、时钟基准）；主机侧新增 `internal/tape`（或 `internal/xrtape`）包实现 `record|play|assert|inspect|derive`；`spacepro xr tape ...` 与 `spacepro_xr_tape_*` MCP 工具自动生成。
- **时钟对齐**：所有设备侧源统一 `CLOCK_BOOTTIME`；主机侧 adb/logcat/getevent 时间戳经 `adb shell date`/`/proc/uptime` 偏移校准；FLV/截图帧用 PTS 与抓帧时刻双向锚定；提供 `tape inspect --timeline` 输出对齐事件轴。
- **三级 replay 降级**：(1) 语义级——把录制中的「命中节点」映射为 `xr interact act/perform`（最稳、跨构建容忍布局微调）；(2) 注入级——侧载自有 `tape-receiver` debug APK，在应用自己的 OpenXR/Spatial 输入抽象中按时间轴回放位姿与关节（对自有包确定性最高）；(3) 系统级——`adb shell input tap/swipe/keyevent` + 坐标映射兜底任意第三方；已核验存在的 `/system_ext/bin/pvrtracking_inject`（enable/inject-hmd/inject-controller）仅作为实验性第四选项，**kit 默认不封装写注入**，文档标注合规与稳定性边界。
- **断言**：节点 3D AABB/坐标容差、gaze ray-节点求交命中序列、dwell 累计、双目 SSIM 与 dToF 深度 diff（复用 c5 的深度通路）、帧时间预算（对接 Perfetto/gfxinfo）、崩溃/ANR 检测；断言结果进 c2 的报告与 JUnit。
- **与闭环集成**：`blackbox to-qa`（Top 6）把事故输入轨道编译成磁带在新构建重演；`swarm`（Top 10）把探索轨迹落磁带；Skill Forge（REST 候选）可从磁带归纳 SKILL.md。

**MVP 范围（1–3 天）**

- Day 1：在 harness 上加 NDJSON 导出（eye/hand 26 关节/HMD/controller/pinch），经无线桥回传；主机 `spacepro xr tape record` 合并位姿轨 + `getevent` + logcat 时间轴，写出 `.xrtape` v0（JSONL + manifest）；`tape inspect` 打印事件统计。
- Day 2：`tape play --mode semantic`：把录制的 pinch/gaze 事件映射为 `xr interact query` 节点匹配 + `act/perform`，在一个 Spatial Compose 示例 App 上完成「录一遍→语义重演→节点断言」；`tape assert` 实现 node_exists/gaze_hit/无崩溃/帧预算四条断言与退出码。
- Day 3：帧索引对齐（capture-shot 关键帧与事件轴联动）+ `tape derive` 三个变体（注视偏移/停留加长/步骤乱序）+ MCP 工具与 README；第三级 ADB input 兜底做通一个无标签界面；pvrtracking_inject 只写调研笔记不进 MVP。

**惊艳点**：「空间磁带」的录放隐喻好记——真人戴一遍的眼神和手势被录成可版本化的磁带，之后每个 PR 在无人头显上确定性重演，Agent 读差异自修；它是 PICO 版 Playwright 的核心资产，社区稀缺性与 Agentic Workflow 叙事极强；磁带时间轴与立体帧联动 scrub 的画面适合做工程向 B 站视频。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 第三方 App 确定性注入回放链路脆弱（写注入被系统限制/合规敏感） | MVP 主打语义 replay（对参赛的自有 Spatial Compose/WebSpatial/Unity 包足够）与自有 debug 包 tape-receiver；ADB input 兜底；pvrtracking_inject 仅只读核验与实验文档，不承诺 |
| 录制仍需真人佩戴，初始语料有成本 | 提供 3 分钟引导脚本与语音打点；Haiku/Agent 可先用语义动作生成「合成磁带」（直接写事件轨），真人磁带只做关键路径校准 |
| 时钟不对齐导致回放/断言错位 | 统一 CLOCK_BOOTTIME + 启动时偏移校准 + 每轨序号与单调时间；断言带时间窗容差；`tape inspect` 可视化对齐质量 |
| 布局微调后坐标/节点漂移使回放失败 | 语义 replay 以节点 id/文本为主键、坐标为回退；断言区分「语义通过」与「像素偏移」；基线容差可配置 |
| 磁带含个人环境信息（房间、通知、序列号） | 录制端默认脱敏（不录相机原始流，只录位姿/语义树/事件）；帧证据走 kit redaction；manifest 不含序列号/IP |

**挂靠项目 / 新仓库名建议**：格式、CLI 与 MCP 并入 **`pico-space-pro-kit`**（`internal/tape` + `spacepro xr tape` + `spacepro_xr_tape_*`）；录制端作为 `examples/controller-tracker-harness` 的 `tape` flavor 或新示例 `examples/xrtape-recorder`；播放器/格式规范若独立运营可新仓 **`xrtape`**（含 Web 三轨 scrub 播放器，与 BlackBox 复盘器共用）。

---

### Top 3 · GazeQA / GazeGate：眼动热力图驱动的空间 UX 断言与两版 UI 显著性 A/B

**编号 c10 ｜ 总分 24.7/30（wow 8.7 · feasible 8.0 · value 8.0）**

- **一句话卖点**：一条 CLI 加几十 KB 侧载探针记录真实注视轨迹，自动判定「主 CTA 是否 3 秒内被看到、盯住 600ms、视线命中率多少」，输出投影到双目截图的热力图与扫视路径；两个 UI 方案做配对 A/B 置信区间，Claude 看着热力图自己改布局再测。
- **目标用户**：空间 UX/交互设计师（visionOS/PICO 双平台）、独立游戏开发者（引导与交互可达性）、应用商店编辑（质量评审）、大赛参赛队（打磨 gaze 交互作品）、眼动研究/科研用户、B 站设计向 UP 主。

**核心体验流程（眼手交互）**

1. **探针就位**：`spacepro xr gaze probe-install` 侧载几十 KB 的 `gaze-probe` APK（复用 harness 的 `EyeTrackingProvider`，申请 `com.picovr.permission.EYE_TRACKING`；`xr openxr-probe` 先核实 `XR_EXT_eye_gaze_interaction` / `XR_PICO_eye_tracking` 与眼追服务状态）；探针后台高频输出 gaze ray、置信度、头位与 pinch/控制器事件。
2. **两种采样模式**：(a) 真人 playtest——开发者戴头显按 3 分钟任务脚本自由操作，支持语音打点（可与 HoloVoice sherpa-onnx 共用离线 ASR 打「开始/找不到/完成」）；(b) Agent 引导——QA Agent 经 `xr interact` 语义节点引导任务，真人只佩戴伴跑；无真人时复用 Top 2 磁带脚本跑功能路径。
3. **实时投影**：主机把每条 gaze ray 经相机/投影矩阵落到 `capture-shot --spatial` 左右目画面与场景节点，实时累积注视密度；任务结束生成热力图、扫视路径、首视时间 TTFF、dwell、回视次数、漏看率、扫视频次。
4. **门禁判定**：`gaze-qa run --assert "first_fixation#cta_start < 3s" "fixate#cta_start >= 600ms" "gaze_dwell(node#cta_start,min_ms=600,within_s=5)" "miss_rate < 0.1"`，不达标非零退出并挂 GitHub Check；MCP 返回 pass/fail + 热力图 + gaze 时间线 JSON。
5. **配对 A/B**：`gaze-qa compare --base v1 --candidate v2` 对同一任务脚本的两个构建各采 N 次（真人或磁带），对关键指标做配对 bootstrap 置信区间（如关键按钮 TTFF 差值 >1.2s 且 95% CI 不跨 0 才判定显著改善）。
6. **改布局闭环**：Claude Code/Codex 读热力图与失败断言 → 调 Spatial Compose 布局（放大 CTA、移入安全区、调整深度/角度）→ `offline sideload` → 重跑 GazeQA，热力图改善后转绿；热力图与扫视路径同时是路演/社媒高质感素材。

**技术方案**

- **数据源**：主路径 Spatial SDK `EyeTrackingProvider`（harness 已验证 import/start）+ `HandTrackingProvider`/控制器事件；OpenXR 层用 `xr openxr-probe` 核实扩展；系统备选 `pxreyetrackingservice_test -d` 与 `gtestSwan --gtest_filter=EyeTracking.ALL`（真机确认输出格式后作为无 APK 备选）；眼相机服务 `pxreyetrackingservice` 与 ET switch 状态由 `system sensors` 类命令只读检查。
- **主机分析**：Go 接收 NDJSON gaze 流；轻量 I-VT（速度阈值聚类）做 fixation/saccade 分割；gaze ray 与节点世界 AABB/深度网格求交得命中实体；投影到双目图像用 OpenCV/Go 图像库做高斯密度热力（alpha 叠加）、扫视折线、兴趣区（AOI）统计；指标 TTFF、dwell、revist、miss、ray-hit-order。
- **断言 DSL**：`gaze_dwell(node,min_ms,within_s)`、`first_fixation_target`、`fixate node#cta >= 600ms`、`first-fixation < 3s`、`ray_hit_order([...])`、`miss_rate`、`cta_dwell_ratio`；实现为 c2 `.spacetest.yaml` 的 `assert` 插件与独立 `spacepro qa gaze`/`gaze-heatmap` 命令。
- **A/B 统计**：主机侧 Python（或 Go 实现）配对 bootstrap（默认 10000 次重采样）输出差值、95% CI、p 值与样本量建议；结果出 HTML 对比页（可经 PICO 互联三虚拟屏或 WebSpatial 面板展示）。
- **任务提示**：可选由共享 conductor APK 在真实房间投射任务提示锚点（「请找到并点击开始」），保证多次采样任务一致；任务标记支持语音打点。
- **成本**：热力/聚类全在主机确定性计算，零模型成本；若需语义理解「用户在看什么」，用 Haiku 级 VLM 只看 AOI 裁剪帧。

**MVP 范围（1–3 天）**

- Day 1：`gaze-probe` 极简 APK（或直接给 harness 加 gaze NDJSON 开关）+ 主机 `spacepro xr gaze record` 收流 + I-VT 聚类与 gaze→双目帧投影，产出单张热力图 PNG 与 gaze 时间线 JSON。
- Day 2：指标计算（TTFF/dwell/回视/漏看/命中顺序）+ 断言 DSL + `gaze-qa run` 退出码/JUnit/GitHub Check；用一个含明确 CTA 的示例 App 做真人 3 分钟采样验证。
- Day 3：`gaze-qa compare` 配对 bootstrap A/B + 热力图/扫视路径标注图 + MCP 工具（`spacepro_xr_gaze_*`、`spacepro_qa_gaze_*`）+ 文档与演示脚本；语音打点列为可选。

**惊艳点**：双眼注视热力图、扫视路径、TTFF/dwell 是高传播视觉——「主 CTA 有没有在 3 秒内被看见」第一次变成可门禁的工程指标；两版 UI 配对 A/B 加 Claude 看着热力图自动改布局的闭环完整，对设计/UX 社区和眼动内容都友好，充分利用 Space Pro 眼追旗舰能力。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 眼追权限/服务在零售机上的可用性与校准 | 先 `openxr-probe` + 只读服务检查；探针申请官方权限；引导用户做眼追校准；无眼追时降级为头位射线 + 手柄射线（`input-probe` 已验证） |
| 真人采样样本少、个体差异大，A/B 不显著 | 配对设计 + bootstrap CI + 样本量提示；支持磁带/Agent 批量跑功能路径补足；报告区分「描述性热力」与「统计显著」 |
| gaze 投影与立体画面/节点坐标对齐误差 | 用同一投影矩阵与相机内参；节点 AABB 命中优先于像素投影；热力图带误差模糊半径；提供标定流程 |
| 采样需要真人配合，赛期时间紧 | 探针与剧本 30 分钟内可完成一次采样；把 GazeQA 断言先接入 Agent 引导模式；真人 playtest 作为评审/视频素材环节 |
| 眼动数据隐私敏感 | 只传 gaze 射线与聚合指标，不传眼相机原始帧；本地处理；报告脱敏；开源文档说明数据边界 |

**挂靠项目 / 新仓库名建议**：分析与命令并入 **`pico-space-pro-kit`**（`internal/gaze` + `spacepro xr gaze` / `spacepro qa gaze` + MCP）；探针 APK 作为 `examples/gaze-probe`（从 controller-tracker-harness 裁剪）；若做眼动 UX 平台可独立新仓 **`gazeqa`**（含热力图 Web 查看器与 A/B 报告）。

---

### Top 4 · GhostHand 幽灵手 / spacepro hands+puppet+pilot：给 Claude Code/Codex 的 3D 操作手、事件总线与人机共驾接管

**编号 c4 ｜ 总分 24.5/30（wow 9.5 · feasible 6.0 · value 9.0）**

- **一句话卖点**：Agent 随时 see 立体画面 + 语义节点 3D 树 + 眼手位姿，用射线 + 捏合操作任意 PICO 应用；每一步以半透明幽灵手渲染在你眼前，你抬手一捏即可接管，松开从断点续跑。
- **目标用户**：重度 Claude Code/Codex 程序员（要给 Agent 一具空间身体）、PICO 系统工程师、大赛 Agentic 专项评委、B 站科技区 UP 主（幽灵手名场面）、开源维护者、安全研究员、听障/无障碍用户（Agent 代操作）、给父母修设备的子女。

**核心体验流程（眼手交互）**

1. **Agent 睁眼**：Claude Code/Codex 经 `spacepro mcp serve` 调 `agent see`（或 `spacepro agent see --json`），一次拿回融合观测：`capture-shot --spatial` 左右目帧（带标注）、`interact query` 语义节点（id/文本/3D AABB/可交互性）、`uiautomator dump` 无障碍树、`scene-inspect` ECS 实体、当前 gaze/hand/controller pose 与佩戴态。
2. **Agent 决策与动作**：Agent 调 `agent act`，按四级回退选择通道——语义应用 `xr interact act/perform`；普通 Android/系统界面 ADB `input tap/swipe/text/keyevent` + `am start` + uiautomator 动作；侧载 AccessibilityService 派发手势并回读树；沉浸式 Unity/无标签界面用端侧 LiteRT UI 检测+OCR 出坐标再走射线注入（实验级）。
3. **幽灵手显形**：侧载的 `ghosthand-overlay` APK 经 reverse tunnel 订阅动作流，在真实视野里渲染半透明幽灵手/射线/涟漪与目标节点框，让佩戴者实时看到 Agent 要做什么；动作执行前有可配置的审批策略（只读自动、写操作按 c16/Spatial Gate  gaze 审批或 `--confirm`）。
4. **真人接管**：监听真人 pinch/手柄按键——一旦真人捏合，overlay 立即 `takeover`：暂停注入与 Agent 动作，保存当前场景树/截图/checkpoint（Top 7），把控制权交还佩戴者；真人操作经同一事件总线录为轨迹（可转磁带）。
5. **断点续跑**：真人松开并选择「继续」后，`copilot resume` 从最近 checkpoint 与任务计划断点续跑；Agent 先重新 `see` 对齐真人改动后的状态，再决定下一步。
6. **全程事件流**：`spacepro events --ndjson` / MCP `events_subscribe` 归一化崩溃/ANR、前台切换、权限对话框、`mProximityPositive` 佩戴态、帧差、transport 变化；`copilot_wait_event` 让 Agent 等「权限弹窗出现/佩戴者接管/崩溃」等事件再决策。

**技术方案**

- **融合观测层**：新增 `internal/puppet`（或 `internal/agent`）包，`see` 聚合现有 `internal/xr`（capture/interact/scene-inspect/a11y）、`internal/adb`（uiautomator/input/dumpsys）、位姿探针（input-probe/harness NDJSON）为一个 `SpatialObservation` JSON；图像附标注（节点框/坐标）；MCP 工具 `spacepro_agent_see/act/wait/attach` 与既有 `spacepro_xr_*` 共存。
- **四级动作回退**：通道选择器按目标包能力探测（是否有 Spatial 语义节点 → 是否标准 Android 控件 → 是否有 Accessibility 树 → 是否 SurfaceView/Unity）逐级降级；所有动作强制 **observe → act → verify**：动作后重新截图+树 diff，失败重试或升级通道；回执带点击坐标标注的立体截图。
- **事件总线**：`internal/events` 把 adb logcat（FATAL/ANR）、`dumpsys activity` 前台、`dumpsys power` 佩戴态、帧差检测器、桥 transport 状态归一为 NDJSON；MCP 增加 `events_subscribe` / `copilot_wait_event`（带超时）。
- **幽灵手 overlay**：新仓 `ghosthand-xr`（Spatial Compose + 极薄 Kotlin），经 `spacepro reverse-tunnel`/`ssh -R` 或无线桥 WebSocket 订阅动作流（JSON：目标射线、捏合、轨迹、节点框），用 Spatial Compose 自定义模型/Shader 画幽灵手与射线；本地监听 `HandTrackingProvider` pinch 与控制器事件做 takeover；低延迟要求动作流走局域网/回环，overlay 与主机时钟对齐。
- **授权与租约**：session 签发带 scope + TTL 的租约 token；写操作沿用 `[R]/[W]/[W!]` 分级、`--dry-run/--confirm`、非 TTY 退出码 4、JSON 信封与 redaction；多 Agent 并发走 Top 7 租约；流量只走已验证无线 `127.0.0.1:15555`/ssh-R 桥，代码层禁止无线态 bind USB reverse。
- **与 IoT 域 GhostHand 的关系**：`docs/research/claude-brainstorm/iot-hack.md` Top 1 的 GhostHand 聚焦「ADB/scrcpy 接管安卓大屏 + 电视空间挂屏」；本方案聚焦「Agent MCP 操控面 + 幽灵手共驾」，两者共用 `internal/adb`/`internal/cast` 控制层与同名 overlay 愿景，可合并为一个 `ghosthand-xr` 仓库的两种模式（TV 挂屏模式 / Agent 共驾模式）。

**MVP 范围（1–3 天）**

- Day 1：`agent see` 融合观测（立体截图 + interact 树 + uiautomator 树 + 位姿摘要）与 `agent act` 前两级回退（语义 act/perform + ADB input）+ observe→act→verify 回执；用 Claude Code 经 MCP 完成「打开设置→截图→点某个开关→回读」闭环。
- Day 2：`events --ndjson` 事件总线（崩溃/前台/权限弹窗/佩戴态）+ `copilot wait-event` + session 租约/scope；动作审计台账；`mcp serve` 事件订阅。
- Day 3：基础 `ghosthand-overlay` APK（订阅动作流画射线+目标框+简单幽灵手，监听真人 pinch 触发 takeover 与暂停）+ `copilot resume` 断点（先做截图+树快照 checkpoint）；完整幽灵手骨骼动画与顺滑轨迹后置。

**惊艳点**：半透明幽灵手在真实视野里替你点按钮、你抬手一捏即接管、松开从断点续跑——是全部候选中最电影化、一秒看懂的 AI+XR 名场面（wow 9.5），截图和短片自带传播力；它同时是日常 Agent 开发闭环与大赛 Agentic 专项奖的最强演示。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 幽灵手 overlay 是全新低延迟 XR 应用，3 天难做到位 | MVP 交付强控制面（see/act/verify/事件/租约）+ 基础射线/目标框 overlay；幽灵手 26 关节骨骼渲染与平滑插值列 v2；控制面本身已可独立创造价值 |
| 第四级 Unity/无标签注入依赖未验证的写注入，合规边界敏感 | 不把 pvrtracking_inject 写入默认路径；无标签场景先用端侧 LiteRT+OCR 出坐标 + ADB input/Accessibility；注入仅对自有 debug 包实验 |
| Agent 误操作真实应用/系统设置 | 写分级 + dry-run/confirm + 租约 scope + 动作前 checkpoint（Top 7 回滚）+ 每步 verify；高危动作走 gaze 审批卡（REST 的 Spatial Gate） |
| overlay 动作流延迟/断连导致幽灵手与实际动作错位 | 动作流带序号与时间戳；overlay 只做「预告」，实际动作以主机执行回执为准；断连时 overlay 淡出并暂停新动作 |
| 真人接管与 Agent 动作竞争 | 单写者租约 + takeover 事件立即取消队列中动作；接管期间 Agent 只读；恢复前强制重新 see |

**挂靠项目 / 新仓库名建议**：控制面并入 **`pico-space-pro-kit`**（`internal/puppet`、`internal/events`、`spacepro agent ...`、`spacepro events`、`spacepro_agent_*` MCP）；空间 overlay 新仓 **`ghosthand-xr`**（Spatial Compose APK + 动作流协议，建议端口 `:9501`、mDNS `_ghosthand._tcp`，与 NetSight/HoloVoice/GazeDrop 同构）。

---

### Top 5 · Bench Eye / BenchDock + Console Lab：HDMI-IN/UVC 画面 × 头显深度相机 × 串口/SSH 日志的三合一硬件验收与主机横评台

**编号 c18 ｜ 总分 24.5/30（wow 9.5 · feasible 8.0 · value 7.0）**

- **一句话卖点**：官方拓展坞 DP/HDMI 输入或 MS2130 类 UVC 采集棒把任意 HDMI 设备——恢复模式 Mac mini、路由器、开发板、BIOS、PS5/Switch/Xbox——变成 Agent 可看的屏幕；头显相机+dToF 看指示灯/接线/物理位置，串口/SSH 拉日志，三路统一时钟对齐，Claude 自动判定「屏出图了、灯亮了、线没接错、按键到画面延迟多少」。
- **目标用户**：硬件/嵌入式开发者、主机玩家（PS5/Switch/Xbox 横评与延迟测试）、智能家居发烧友（路由器/网关 bring-up）、苹果 visionOS 设计师（外接屏工作流）、听障用户（把蜂鸣器/报警声翻译成视觉事件）、B 站硬件/科技 UP 主、开源维护者。

**核心体验流程（眼手交互）**

1. **接线与发现**：用户把目标设备 HDMI 接官方拓展坞 DP/HDMI-IN 或 MS2130 UVC 采集棒（USB-C 全功能口，按文档注意 PD 供电顺序与 USB-C 翻转 180°）；戴上头显，`spacepro bench attach --input dp-in|uvc` 自动探测信号（`xr dock-status` / `gaming uvc-check` 核查 YUY2 带宽 vs MJPEG），空间中弹出「已发现 1080p60 信号」卡片并锚在接线位置。
2. **开眼**：Bench Eye 在真实房间里展开三路联动视图——HDMI/UVC 画面巨幕（可在头显开空间巨幕游玩/观察）、彩色透视相机帧（看设备 LED 与线缆）、串口/SSH 日志流；凝视任意一路可放大，捏合锁定。
3. **物理核查**：头显 VST 帧 + dToF/场景网格识别设备 LED 闪烁码/颜色、线缆与设备相对位置、接线状态；把蜂鸣器/报警声等听障缺失通道经音频事件翻译成视觉标记（与 c22 同源）。
4. **硬件在环断言**：`bench run --script bringup.yaml` 编排「Mac mini 进恢复模式 → HDMI 出现预期文本（OCR）→ 头显相机确认电源灯色 → 深度量线缆/间距 → 串口最后 20 行无 panic」；每步 gaze 可指向画面/灯/串口行作为证据锚点。
5. **主机横评（Console Lab）**：`spacepro console run_benchmark --target ps5|switch|xbox` 经 `getevent -lt` 同步抓 DualSense/Switch Pro/Xbox HID 按键时间戳（仓库已验证 `CONFIG_HID_PLAYSTATION` 与 `054c:0ce6` 映射），与画面帧对齐算按键→UI 响应帧级延迟；固定场景采样 N 分钟做帧率/加载/HUD 差异，配 HDMI 切换器或人工换线做三机横评。
6. **胶囊与接管**：失败自动生成三路同步 debug capsule（画面 + OCR + 串口/SSH 日志 + 灯态 + 诊断建议，走 redact/support-bundle 管线）；目标设备起网后无缝切换 SSH/ADB/spacepro 常规通道，形成「无网点亮 → 联网接管」bring-up 链；报告输出 JSON + 时间线 HTML，可经 PICO 互联三虚拟屏或 WebSpatial 面板展示。

**技术方案**

- **视频双源（均已在仓库文档实测）**：(1) 官方拓展坞 DP/HDMI/USB-C 系统级输入——`xr openxr-probe` 确认 `DP_IN0/DP_IN1` 扩展，SensorTest `getcaminfo` 见 2880×1080 至 11520×2160 信号可进头显并切换外部视频输入（经 PICO 互联管线）；(2) 全功能 USB-C Host 上 MS2130 类 UVC——内核 `CONFIG_USB_VIDEO_CLASS=y` 已核验，`gaming uvc-check` 核查 YUY2 5G vs MJPEG 480M，`cast camera` 已有 UVC 路径；`docs/PLAYSTATION_AND_BEYOND_VISION.md` 沉淀 HDCP 关闭、PD 供电顺序、USB-C 翻转避坑。
- **抓帧与分析**：ffmpeg/V4L2 带时间戳抓 1080p60 YUY2（或设备端拉流经桥送 Mac）；分析帧到达间隔做 pacing、重复帧、掉帧、卡顿段与加载屏/过场检测；HDMI 帧 OCR/错误码/日志文本走端侧 LiteRT/Hexagon NPU 量化 OCR/分类（SM8850P + RelaxMR readback）或 Haiku 视觉廉价层，分歧再升级。
- **物理侧**：复用 `xr capture-shot` 彩色透视帧与 dToF/场景网格（c5 深度通路）；LED 颜色/闪烁码用 OpenCV 颜色阈值 + 时序状态机；线缆/位置用深度与锚点；音频事件经 `internal/captions`/FLV 音轨或设备麦克风。
- **串口/SSH**：`bench serial --port /dev/cu.usbserial-*`（macOS）收内核/串口日志带时间戳；`bench ssh <host>` 对接 Tailscale 组网的个人机器与局域网设备（NetSight 发现）；统一时钟把三路流拼成事件轴，支持联合查询（「HDMI 黑屏时刻串口最后 20 行 + 相机里电源灯状态」）。
- **HID 对齐**：`gaming controller-check` 已封装 `getevent -lt` 与手柄映射审计；Console Lab 扩展按键事件时间戳与画面帧 PTS 的对齐，算输入到光子延迟；三机横评输出 JSON + 时间线 HTML。
- **部署形态**：分析流可在计算盒本地跑（linux-arm64 静态 `spacepro` + `spacepro-sshd`）或经无线桥送 Mac；MCP 注册 `spacepro_bench_*`、`spacepro_hdmi_eye_*`、`spacepro_console_*`。

**MVP 范围（1–3 天）**

- Day 1：`bench attach --input uvc`（用现成 MS2130 + 一台 HDMI 设备）打通 ffmpeg/V4L2 时间戳抓帧 + pacing/重复帧/掉帧分析 + 帧时间线 JSON；`bench hdmi-eye watch` 空间/终端双视图。
- Day 2：HDMI 帧 OCR（先接 Haiku 级 VLM 或本地 OCR）+ `bench serial` 日志流 + 统一时钟事件轴 + 一个 bring-up 断言剧本（出图文本/灯色/串口无 panic）与三路 capsule 打包。
- Day 3：`console` 按键-画面延迟对齐（`getevent` + 帧时间戳）单主机切片 + JSON/HTML 报告 + MCP 工具与文档；三机横评与 DP-IN 源作为文档化流程与手动切换脚本。

**惊艳点**：官方 DP/HDMI 输入或 MS2130 采集棒把 PS5/Switch/Xbox、BIOS、恢复模式 Mac、开发板变成 Agent 可看可 OCR 的屏幕，再用头显深度相机看灯/接线、串口 SSH 对时并做三主机按键延迟横评——精准命中玩家与硬件圈爆点（wow 9.5），「Agent 替你看 BIOS」是极强的短视频选题。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| HDCP 加密信号（PS5/流媒体）无法采集 | 文档明确先关 HDCP（PLAYSTATION 文档已有步骤）；HDCP 源只做画面 pacing 不做 OCR；采集棒选兼容型号 |
| 三主机横评需人工换线/切换器与硬件在场 | MVP 做单主机延迟与单路 bring-up；横评提供 HDMI 切换器编排或人工换线检查清单；不承诺无人三机 |
| 命令组庞杂、与参赛作品集关联弱 | 作为 kit 的独立 `bench`/`console` 命令组与内容线，不侵入 qa 主干；断言可作为 c2 的硬件插件 |
| UVC 带宽/供电不稳（YUY2 未压缩） | `uvc-check` 先判带宽；默认 MJPEG/降分辨率；PD 供电顺序与翻转避坑写进引导 |
| 串口/SSH 目标涉及多机凭据与个人环境 | 复用本机 ssh config 与钥匙串，命令只收日志不写目标；报告 redaction；文档用占位主机名 |

**挂靠项目 / 新仓库名建议**：并入 **`pico-space-pro-kit`**（`internal/bench`、`internal/console`、`spacepro bench|hdmi-eye|console` + MCP；复用 `internal/gaming` 的 UVC/HID 审计与 `docs/PLAYSTATION_AND_BEYOND_VISION.md`）；硬件验收台若独立可新仓 **`bench-eye`**（采集分析 worker + 时间线查看器）。

---

### Top 6 · BlackBox / Relic Ring：空间应用的飞行黑匣子——事故前 90 秒眼手/帧/日志自动封存与 Agent 复盘

**编号 c8 ｜ 总分 24.1/30（wow 9.1 · feasible 7.0 · value 8.0）**

- **一句话卖点**：常驻环形缓冲同步录下立体画面、透视流、眼手轨迹、logcat、Perfetto、热/电与帧统计；崩溃/ANR/掉帧/撞温墙自动触发，或捏手柄和弦、说「记一下」手动标记，瞬间打包脱敏事故卷宗，Claude 像读行车记录仪一样分诊、开 issue 并一键重演。
- **目标用户**：单人/小团队 XR 开发者（一台真机最难复现稳定性）、PICO 系统工程师、B 站科技区 UP 主（事故复盘内容）、大赛参赛队（30 分钟红线护航）、开源维护者、应用商店编辑（崩溃证据）。

**核心体验流程（眼手交互）**

1. **布防**：`spacepro blackbox arm --package <pkg> --ring-seconds 90` 在设备侧启动轻量常驻采集（扩展 `cmd/spacepro-sshd` 同款 Go arm64 静态二进制为 `spacepro-bugd`/`ringd`，或侧载 recorder APK；用 `system phantom-fix` 放开幽灵进程保活）；环形缓冲持续滚动各源。
2. **正常使用**：开发者戴头显正常体验/跑赛题；ringd 同步维护：`cast flv-start` 4K FLV 分段立体录像（主机 `:13342`）、`cast camera` 透视流、harness 同款 OpenXR head/eye/hand/controller NDJSON、`adb logcat` ring 与 Dropbox/ANR/tombstone、短 Perfetto ring、SurfaceFlinger/XR 合成器帧统计、`dumpsys gfxinfo`/PSS、120+ thermal/电池/内存、getevent HID、前台焦点与佩戴态，全部对齐 `CLOCK_BOOTTIME`。
3. **触发封存**：自动触发（FATAL EXCEPTION/am_crash/ANR/进程死亡、静帧与帧塌陷、帧预算连续超限、热临界、锚点重定位）或手动（手柄组合键和弦经 getevent 识别、Spatial Compose 边缘挂件按钮、`blackbox mark`/MCP、挂钩 HoloVoice 关键词「记一下/bug」）；封存触发前窗 + 触发后 10s 为 `incident-<ts>/`（`.bbox`/`.spx`）。
4. **回传与脱敏**：卷宗含 MP4 多轨、jsonl 位姿/事件、Perfetto 切片、dumpsys 状态、APK SHA-256 与 manifest；经无线桥回传主机，走 `internal/cli/redact` 与 system support-bundle 的零泄漏管线（遮序列号/IP/token）。
5. **Agent 复盘**：`spacepro blackbox inspect <incident>` 生成时间轴摘要，定位首个异常帧、崩溃栈、最后可见标注画面、gaze 落点与头部角速度峰值；`triage` 用规则匹配 `docs/PITFALLS_AND_HARDWARE_BUGS.md` 现场缺陷库（DecorView=INVISIBLE 致 WebView 0FPS、16KB ELF 失败、sherpa FastRPC SIGILL、UsbFfs 覆写、ps_server 麦克风劫持等），未知事故按分层路由交强模型。
6. **重演与闭环**：`blackbox replay` 起 Mac Web 或头显 WebXR 三轨联动 scrub 播放器（画面-日志-位姿 + 帧率曲线/掉帧热力带）；`blackbox to-qa` 把输入轨道编译为 c1 磁带在新构建重演出 verdict；确认后自动开 issue/PR 草稿附复现命令。可选 blackbox HUD overlay 实时显示帧时间/掉帧/输入到光子延迟。

**技术方案**

- **设备端 ringd**：Go arm64 静态二进制（复用 `cmd/spacepro-sshd` 交叉编译与无线通道）做采集编排与环形缓冲；shell 直读 `logcat`（`-T` 环形）、`dumpsys dropbox`/`/data/anr`（权限内）、`dumpsys gfxinfo`、`dumpsys thermalservice`、`dumpsys battery`、`getevent -lt`、`dumpsys window` 焦点、`dumpsys power` 佩戴态；视频环复用现有 FLV 总线 + ffmpeg 分段切触发窗（避免设备端重编码）。
- **同步与格式**：所有事件带 `CLOCK_BOOTTIME` 纳秒；`.bbox` 容器 = `manifest.json` + `tracks/*.jsonl` + `media/seg-*.mp4` + `perfetto/*.pftrace` + `state/*.txt` + `checksums`；主机 `internal/blackbox` 包负责封存、校验、脱敏、索引。
- **触发引擎**：主机/设备双侧规则（崩溃正则、ANR、进程 PID 存活轮询复用 soak-test 逻辑、帧差冻结检测复用 c2、gfxinfo 帧时间阈值、thermal 阈值）；手动和弦用 getevent 键码序列状态机；语音标记接 HoloVoice 事件。
- **分诊**：PITFALLS 规则库 YAML 化（症状正则 → 根因 → 修复命令 → 文档锚点）；未知事故走分层 judge（Haiku 级摘要 → 强模型根因），输出 issue 草稿（标题/栈/时间轴/证据路径/复现命令），`gh issue create` 需显式授权或 `--dry-run`。
- **播放器**：v1 主机侧静态 HTML + 时间轴（视频用 `<video>`、日志/位姿用 canvas/SVG 曲线）；v2 WebXR 三轨 scrub 或 Trace Theatre（REST 候选）3D 时间线。

**MVP 范围（1–3 天）**

- Day 1：`blackbox arm` 编排现有源（logcat ring + FLV 分段 + 位姿 NDJSON + gfxinfo/thermal 轮询）+ 崩溃/ANR/进程死亡自动触发 + 卷宗目录打包与脱敏回传；`blackbox list/export`。
- Day 2：`inspect` 时间轴摘要（首异常帧/崩溃栈/最后画面/gaze 落点）+ PITFALLS 规则分诊（先 8–10 条高频坑）+ `mark` 手动标记（CLI + 手柄和弦 getevent）。
- Day 3：`replay` 三轨 scrub 网页播放器（画面+日志+帧曲线）+ `to-qa` 导出磁带剧本 + MCP 工具（`spacepro_blackbox_*`）；HUD overlay 与自动开 issue 列后置/实验。

**惊艳点**：「空间应用的飞行黑匣子」隐喻人人秒懂——崩溃/掉帧/撞温墙自动封存前 90 秒立体画面与眼手日志，或捏手柄和弦、说「记一下」手动触发，三轨复盘加一键重演是标准 B 站科技爆款结构；事故包本身也是高传播开源内容，正中单人开发一台真机最难复现的稳定性痛点。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 60–120 秒全源同步环与 Perfetto 环切片在设备端开销大 | 视频用现有 FLV+主机 ffmpeg 分段（设备只推流）；Perfetto 用短 ring 或触发后启动；采集频率分级；MVP 环窗先 60s |
| 常驻服务被 Android 16 Phantom Process Killer 杀 | 复用 `system phantom-fix`（`max_phantom_processes`）与前台服务类型；ringd 走 spacepro-sshd 同款保活与 LaunchAgent/设备端策略；文档说明 |
| tombstone/ANR 读取权限受限（零售机） | 优先 logcat/Dropbox（shell 可读部分）与 `dumpsys`；root 不做前提；缺源在 manifest 标注 |
| 事故卷宗含敏感信息（日志里的 token/IP/通知内容） | 默认 redaction + 打包前扫描；分享包可再生成「公开版」（只留帧/栈/规则命中）；与 zero-leak-audit 对齐 |
| 自动开 issue 误报/噪音 | 分诊置信度阈值 + `--dry-run` 草稿；只在用户/Agent 确认后创建；重复事故聚类 |

**挂靠项目 / 新仓库名建议**：并入 **`pico-space-pro-kit`**（`internal/blackbox`、`spacepro blackbox`、`spacepro_blackbox_*`；设备端 `cmd/spacepro-bugd` 或 `spacepro-sshd` 子命令）；播放器与设备服务若独立可新仓 **`blackbox-xr`**。

---

### Top 7 · Rig/Hub/Lab + Checkpoint Ledger：多 Agent 舰队的租约队列、单写者控制面、动作账本与一键回滚

**编号 c15 ｜ 总分 24.0/30（wow 7.0 · feasible 9.0 · value 8.0）**

- **一句话卖点**：十几个并行 Claude/Codex/Haiku 子代理不再抢 ADB、不再重复绑定 reverse 把隧道踩成 UsbFfs 覆写；它们像申请 GPU 一样排队租用同一台头显，写操作全局单写者加锁、全程脱敏审计；你一戴上头显任务自动让路，每个写动作前还有快照账本可 30 秒回滚。
- **目标用户**：多 Agent 工作流重度用户（Workflow/Orca 编排、多个 Claude Code/Codex 会话）、开源维护者（远端 MCP 舰队）、家庭多机舰队用户、跑 Haiku 探索蜂群的操作者、需要安全试错 W! 操作的开发者。

**核心体验流程（眼手交互）**

1. **接入**：各 Mac 上的 Claude Code/Codex 经一份远端 MCP 配置连到常开 Mac mini 上的 `spacepro rig serve`（HTTP/SSE + stdio 桥，per-agent token），或 `spacepro rig connect` 自动写入 MCP 配置；也可 `ssh <机器> 'spacepro ...'` 走现有 fleet SSH。
2. **申请租约**：Agent 执行变异任务前 `lease acquire --agent claude|codex|haiku-qa --ttl 10m`，拿到 lease token 与 `SPACEPRO_SERIAL`/隧道环境；只读 doctor/capture/inspect 可并发扇出，写操作（sideload/qa/perf/act）必须持锁。
3. **佩戴让路**：调度器订阅 `mac keepawake --follow-wear` 已轮询的 `mProximityPositive` 佩戴信号与 PICO Connect 活跃状态——人正佩戴使用三虚拟屏时，安装/重启/注入类任务排队或降级为非破坏采集；任务被排进 doff 摘下窗口；需要占用佩戴中设备时经 GazeDrop/OpenLark 发「批准 10 分钟窗口」请求，审批卡在头显里 gaze+dwell+pinch 放行（Spatial Gate）。
4. **排队执行**：FIFO 持久队列（`~/.spacepro/lab-queue.json`，崩溃可恢复、TTL 回收）让不限量 Haiku 探索子代理排队跑「装包-截图-巡检-探索」杂活；无锁写操作返回退出码 5 conflict + `next_commands`，`--force` 留痕。
5. **写前快照与账本**：配置 `safety.checkpoint-before-write` 后，每个 W! 调用前自动 `checkpoint create`（包清单+版本+APK SHA-256、settings global/secure/system、已启用无障碍服务与输入法、无线调试/TLS 开关、PICO OS/OpenXR 属性、空间窗口布局、网络配置），并向不可变 `ledger` 追加（时间、工具名、脱敏参数摘要、checkpoint id、结果）。
6. **回滚与审计**：`checkpoint rollback --confirm` 做差异 APK 卸载/重装（sideload 缓存）、settings 反向 put、服务还原、窗口布局经 `xr workspace/interact` 重放；`rig audit`/`hub events` 输出脱敏 JSONL 动作台账与 NDJSON 事件流（设备上下线、佩戴态、任务起止、qa verdict、bug 包），供 Orca/workflow 脚本与 journal 续跑订阅；`agent freeze` 或手柄长按物理急停立即拒绝全部写工具并中止回放/注入。

**技术方案**

- **控制面**：纯 Go 扩展 `internal/mcp`：现有 64 工具 handler、JSON 信封、redaction、0..6 退出码、`-s` 设备路由全部复用；新增 HTTP/SSE 传输（`spacepro rig serve --listen 127.0.0.1:8787 --token-file` 或 Tailscale 网卡）与 stdio↔HTTP 桥；per-agent token + scope（readonly/write/admin）+ TTL。
- **租约与队列**：`internal/rig` 实现文件锁（`flock` + lease JSON）、心跳 `lease heartbeat`、TTL 回收、FIFO 持久队列（原子写 + 启动恢复）；写工具中间件校验 lease，失败走 `ExitConflict=5`；只读工具并发。
- **链路仲裁**：`rig link mesh` 实时探测并按质量排序 USB ADB → `127.0.0.1:15555` tailcat 无线 ADB → Android 16 TLS 无线调试 → spacepro-sshd `:2222 ssh -R` → Tailscale，采集延迟/PHY/重传；安全切换并在代码层禁止无线态 bind USB reverse（根除 UsbFfs 覆写）。
- **Checkpoint**：经 ADB 只读采集黄金点（`pm list packages -f` + `system verify-apk`、`settings list global/secure/system`、`settings get secure enabled_accessibility_services`、`ime list -s`、`getprop` 相关属性、`xr scene-inspect`/workspace 布局）；快照存 Mac 本地 `~/.spacepro/checkpoints/<id>/`（0600，脱敏不含凭据）；rollback 生成差异计划并 `--confirm` 执行。
- **事件与台账**：`spacepro hub events --ndjson`；`spacepro ledger tail`；任务命名支持 `qa-<topic>` 标签与 MCP server 名隔离惯例（不同工作流用不同 `--ego-server-name`/token 身份）。
- **远端接入**：`scripts/hub-remote-mcp.sh` 生成各机器 Claude Code/Codex 的 MCP 配置片段（URL + token 经环境变量/钥匙串）；文档给 Tailscale  ACL 最小授权。

**MVP 范围（1–3 天）**

- Day 1：租约锁 + 心跳/TTL + exit-5 conflict + 写工具 lease 中间件 + `spacepro lease acquire/release` 与 `spacepro rig status`；单设备两个并发 `mcp serve` 验证互斥。
- Day 2：FIFO 持久队列 + worker 串行执行 + 佩戴态让路（接 `mProximityPositive` 轮询/`mac keepawake` 状态）+ NDJSON 审计台账。
- Day 3：checkpoint 快照/差异回滚（先包清单+settings+无障碍三项）+ MCP HTTP/SSE 传输与 `rig connect` 配置写入 + `scripts/hub-remote-mcp.sh`；`agent freeze` 开关。

**惊艳点**：多 Agent 像申请 GPU 一样租头显、戴上即让路、写前快照 30 秒回滚与不可变账本是舰队的隐形地基；金句多但演示主体是租约/JSON/CLI，观众直接感知的奇观偏弱（wow 7.0）——它的价值在「让其他九个点子能安全并行」。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| HTTP/SSE MCP 暴露到网络后的安全面 | 默认只听 loopback；远端经 Tailscale + per-agent token + scope；token 存钥匙串/0600 文件；审计所有调用；不暴露公网 |
| 租约泄漏（Agent 崩溃不释放） | TTL + 心跳 + 启动时回收过期 lease；`lease force-release` 需留痕 |
| checkpoint 回滚不完整（某些系统状态不可还原） | 快照明确覆盖范围；回滚前再做一次当前点快照；不可还原项（如账号/加密数据）只报告不自动改；W! 强制前置可配置 |
| 队列任务在佩戴时执行打扰用户 | 佩戴态状态机：佩戴中只跑只读；写任务排队到 doff；紧急任务走 gaze 审批窗口；绝不杀用户 PICO Connect 会话（SKILL 护栏 #1 写成强制状态机） |
| 多 Mac 时钟不一致影响台账/队列 | 台账以 hub Mac 单调/墙钟为准；worker 只提交结果 |

**挂靠项目 / 新仓库名建议**：全部并入 **`pico-space-pro-kit`**（`internal/rig`、`internal/hub`、`spacepro rig|hub|lease|ledger|checkpoint`、`spacepro_rig_*` MCP、`scripts/hub-remote-mcp.sh`）；这是纯控制面基建，不需要新 APK 或新仓库。

---

### Top 8 · Spatial Vision / 空间 DOM（spacepro see/vision/scene）：Agent 的米制深度之眼与可查可改的 3D 场景树

**编号 c5 ｜ 总分 23.8/30（wow 8.8 · feasible 6.0 · value 9.0）**

- **一句话卖点**：一个 MCP 工具返回彩色透视帧、dToF 深度/网格、场景平面与锚点、带 worldTransform/AABB/gazeHit/occludedBy 的语义-ECS 融合树和手眼状态；Claude 能像调试网页一样定位「面板飘 4cm、被显示器挡住、凝视落在透明装饰层」，直接发变换修复并截图复验。
- **目标用户**：Spatial Compose/WebSpatial/Unity 开发者、visionOS 设计师移植、应用商店编辑（布局质量）、智能家居/空间应用开发者、开源维护者、主播（空间看板）。

**核心体验流程（眼手交互）**

1. **看树**：开发者对 Claude Code 说「检查我的空间面板布局」，Agent 调 `spacepro scene tree --json`（MCP `spacepro_scene_query`）拿到融合空间 DOM：每个节点含语义角色/文本、`worldTransform`、`worldAABB`（米制）、安全区越界标记、visible/focused、`gazeHit`、`occludedBy`、锚点 id，以及空间音频节点的 3D 位置/增益。
2. **看帧**：`spacepro vision see` 同时返回彩色透视帧（标注节点框）、16-bit 深度/网格缩略与当前 gaze/手位姿；Agent 用选择器查询 `[role=button][label~=提交]`、`[out-of-safe-area]`、`[occludedBy]`。
3. **定位问题**：Agent 报告「主 CTA 世界坐标 z=1.8m、角尺寸仅 1.6°（< 推荐 2°）、AABB 与真实显示器网格穿插 3cm、gaze 射线命中透明装饰层 `ornament#glow` 而非按钮」；在头显里 `scene overlay` 侧载调试层画出 React DevTools 式包围盒/ID/坐标轴，问题节点红色脉冲。
4. **改与移**：Agent 改 Spatial Compose 代码（或对支持调试端口的 App 经 `scene move --node --position` 发热更新变换），`offline sideload` 重装；或经 `xr interact perform` 触发 App 自带的布局调试动作。
5. **复验闭环**：重新 `scene tree` + `capture-shot --spatial` + `spatial-lint` 量化距离/角尺寸/遮挡，直到所有选择器断言通过；SKILL.md 写入「see 取证据 → spatial-lint 量化 → 改码 → sideload → 再 see + tape 断言」协议。
6. **扫描房间夹具（后置）**：`vision scan` 绕房间采 dToF 网格/平面/锚点导出 `room.glb/room.json` 入 git，供 RoomFixture（REST 候选）与 CI 固定测试房间。

**技术方案**

- **融合树（高把握主机侧）**：`internal/scene` 聚合 `xr scene-inspect`（PICO Scene Inspector ECS hierarchy，含 `--export USDZ`）、`xr interact query`（Spatial 语义节点 + 3D AABB）、OpenXR 锚点/头手位姿（input-probe/harness NDJSON）与深度遮挡查询；为每节点计算 `worldTransform`（统一到 WorldTracking 米制坐标系）、`worldAABB`、安全区（推荐视距/角尺寸阈值，与 spatial-lint SP-ERG 规则同源）、`gazeHit`（ray-AABB/网格求交）、`occludedBy`（深度缓冲/网格射线）。
- **深度与相机（需新原生消费方）**：新增极薄侧载 APK `spacepro-eye`（`examples/spatial-vision`，OpenXR 原生/Kotlin）消费 `XR_PICO_camera_image` 双目彩帧（真机 probe 可达高分辨率）、`XR_META_environment_depth` 16-bit 深度、`XR_PICO_spatial_mesh`/平面语义、`XR_EXT_spatial_anchor` 与 hand/eye 扩展；彩色走 H.264/FLV 复用 cast/隧道/redact，深度+位姿/锚点以二进制+JSON 经 tailcat/ssh 推主机；端侧 LiteRT 做目标/变化/OCR 初筛，只把裁剪关键区域送强多模态模型。
- **查询语言**：类 CSS 选择器 + 空间谓词（`[out-of-safe-area]`、`[angle-size<2deg]`、`[occludedBy]`、`[gazeHit=false]`）；MCP `spacepro_scene_query` 返回节点列表与证据。
- **写路径**：`scene move` 对有调试端口/热重载的 App 发变换（Spatial Compose 调试桥或 App 自定义广播）；对普通 App 不做通用写——改码重建是主路径，符合「可查可改」中「改」主要发生在源码。
- **调试 overlay**：侧载 `scene-overlay`（或并入 ghosthand-xr）订阅场景树画包围盒/ID/坐标轴/安全区，Spatial Compose 自定义渲染。
- **分层与边界**：与 Persona/Buffin（头显内 Agent 聊天客户端）、GazeDrop（文件/上下文投递）明确分层——本包是主机侧 CLI/MCP 的感知与场景事实层，不做聊天 UI 与文件投递。

**MVP 范围（1–3 天）**

- Day 1：`scene tree --json` 融合 scene-inspect + interact + 位姿，补 worldTransform/worldAABB/visible/focused；`scene query` 选择器（label/role/out-of-safe-area）；用现有示例 App 验证。
- Day 2：gazeHit/occludedBy 计算（gaze ray 对 AABB 与深度网格）+ 角尺寸/视距量化 + `scene overlay` 基础包围盒/ID 层（可先做主机生成标注图替代头显 overlay）；与 spatial-lint 规则对齐输出。
- Day 3：`vision see` 接入现有 `capture-shot --spatial` 彩帧 + 标注融合 JSON；深度/mesh 原生 APK 只做 probe 与单帧深度导出切片；SKILL 协议段落 + MCP 工具 + 「查树→改码→复验」演示。

**惊艳点**：双目彩帧 + dToF 深度网格 + 带 worldTransform/gazeHit/occludedBy 的融合场景树，配上 React DevTools 式 3D 包围盒，把「像调网页一样调空间」变成评委与 XR 开发者眼前一亮的演示（wow 8.8）；面板偏移、遮挡、角尺寸等布局问题从此可查可量化，直接提升所有参赛作品的界面与交互评分。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 米制深度/mesh 与高分辨率 camera_image 需要新写原生 OpenXR 消费 APK，kit 内尚无消费方 | 3 天先交融合树+查询复验闭环（不依赖新 APK）；深度 APK 作为 Day3 切片与后续里程碑；彩帧先用已验证 capture-shot |
| scene-inspect 与 interact 节点坐标系/ID 不一致 | 以 WorldTracking 为统一世界系；按节点文本/路径/AABB 最近邻对齐；对齐置信度写入 JSON |
| `scene move` 对非语义 App 无通用写通道 | 明确写路径以「改源码+重侧载」为主；热变换只支持接入调试桥的自有 App；不承诺通用场景编辑 |
| 视觉流与 cast 重叠、带宽压力 | 复用 FLV/桥与 `--no-audio` 守卫；按需抓帧而非常流；深度二进制压缩 |
| 深度/相机数据隐私 | 深度与网格可本地处理；彩帧证据默认脱敏；模型初筛端侧优先 |

**挂靠项目 / 新仓库名建议**：并入 **`pico-space-pro-kit`**（`internal/vision`、`internal/scene`、`spacepro vision|scene`、`spacepro_see`/`spacepro_scene_query` MCP）；原生消费端新示例 **`examples/spatial-vision`**，若产品化可新仓 **`spatial-dom`**（场景树协议 + overlay）。

---

### Top 9 · SilentQA（spacepro qa sensory）：听障原生的声音/震动事件 CI 闸门——我听不见的 bug，CI 替我听见

**编号 c22 ｜ 总分 23.3/30（wow 8.3 · feasible 8.0 · value 7.0）**

- **一句话卖点**：每次自动验收不只截图：把 App 发出的每个声音、TTS、提示音、震动录成带时间戳的字幕事件轴，并断言每条听觉/触觉线索都有视觉兜底——「00:03.2 检测到语音提示『请拿起手柄』，画面无障碍树中无对应文本节点」直接亮红牌，附自带字幕的验收录像。
- **目标用户**：听障用户与无障碍开发者、HoloVoice 等无障碍作品团队、大赛评委（无障碍加分）、应用商店编辑、所有做语音/音效/震动反馈的 XR 开发者、无障碍研究社区。

**核心体验流程（眼手交互）**

1. **跑剧本并收声**：作为 c2 `.spacetest.yaml` 的 `sensory: true` 插件或独立 `spacepro qa sensory run --pkg <pkg> --script <yaml>`，在眼手剧本执行期间复用 `xr capture-video` 的 4K HTTP-FLV 总线 demux 完整音轨（`internal/cast` 已有 FLV 音频 tag 处理），并行 `dumpsys audio`、AudioFlinger、`cmd media_session`、`dumpsys vibrator` 抓音频焦点/播放/震动事件。
2. **声音变字幕轴**：音轨喂 HoloVoice 已验证的 sherpa-onnx（Mac 主机或头显 NPU/CDSP 离线跑，注意 SM8850P 上 sherpa 旧版 SIGILL 坑用已验证构建）生成逐句时间戳字幕；TTS 与提示音经音频事件 + ASR 文本归类。
3. **多轴对齐**：把音频/震动事件轴与左右眼帧、`pico-cli scene hierarchy` 节点树、`xr a11y-audit` 结果按同一时钟对齐；每个声音/震动事件关联当时的 gaze 落点与可见节点。
4. **兜底断言**：执行 SENS-* 规则，如 `audio_cue_requires_text: 1.5s 内必须出现等价文本节点或视觉动效`、`vibration_requires_visual: 每个震动事件必须有对应视觉反馈`、`tts_content_in_a11y_tree`、`audio_focus_loss_recovery`；不达标输出 fail 并定位到时间点。
5. **出片与回贴**：生成 JSON 报告 + 烧录字幕/事件标记的验收视频（声音事件在时间轴上高亮、缺失兜底处红框），注册为 c2 流水线的一个断言插件，结果进 GitHub Check 与 PR 评论；Claude Code/Codex 读报告给 App 补字幕/视觉反馈后重跑。
6. **真人无障碍走查（可选）**：听障用户佩戴头显按剧本走查，GazeQA 热力 + SilentQA 事件轴叠加，验证视觉兜底在真实 gaze 下确实被看见。

**技术方案**

- **音频采集**：FLV 总线音轨 demux（ffmpeg 转 16kHz PCM）；`dumpsys audio`/`dumpsys media.audio_flinger` 读活跃 track/焦点；`cmd media_session list`；`dumpsys vibrator`/`dumpsys vibrator_manager` 读震动；若 App 走空间音频，记录 AudioSource 节点（c5 场景树收录 3D 音频位置）。
- **语音识别**：复用 `internal/captions` 与 HoloVoice 的 sherpa-onnx v2.0.3 静态栈（TEN-VAD + SenseVoiceSmall），离线、无 API 成本；输出带时间戳句子；提示音用音频事件 + 简单声学分类（或端侧 YAMNet 类模型）。
- **对齐与断言**：新增 `internal/qa/sensory`（或 `internal/sensory`）包做时钟对齐与 SENS-* 规则引擎（仿 spatial-lint 的规则 ID 风格 `SENS-AUDIO-001`、`SENS-HAPTIC-001`）；视觉兜底检测 = 事件后窗口内 a11y 树新增文本/节点 或 帧差/动效检测（复用 c2 冻结/帧差）。
- **报告视频**：ffmpeg 烧录字幕轨与事件刻度；JSON 含事件轴、断言结果、证据时间码；作为 c2 report 的附件与 MCP `spacepro_qa_sensory_*` 工具返回。
- **成本**：ASR 端侧离线零模型 API；仅在 ASR 不确定时用便宜模型复核文本。

**MVP 范围（1–3 天）**

- Day 1：FLV 音轨 demux + sherpa 字幕时间轴（复用 captions worker）+ dumpsys audio/vibrator 事件采集与统一时钟；`qa sensory record` 出事件轴 JSON。
- Day 2：SENS 两条核心断言（声音→文本/视觉兜底、震动→视觉反馈）+ 与 a11y 树/帧差对齐 + pass/fail 退出码与 JUnit。
- Day 3：烧录字幕验收视频 + 作为 c2 插件接入 `.spacetest.yaml` 与 MCP 工具 + 用 HoloVoice 或一个带提示音的示例 App 验证；文档与无障碍叙事演示。

**惊艳点**：「我听不见的 bug，CI 替我听见」是全场最有记忆点的 slogan；把声音/震动事件对齐视觉兜底断言并出带字幕验收片，无障碍视角易获科技媒体与评委好感，也为 HoloVoice 等无障碍作品补上独特 CI 维度。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| FLV 总线可能只含部分音频（系统音/空间音频路由差异） | 同时用 dumpsys/AudioFlinger 事件与设备麦克风兜底；文档说明采集边界；scrcpy 路径强制 `--no-audio` 不用于本功能 |
| sherpa-onnx 在 SM8850P 上 SIGILL（已知 #3490） | 用 HoloVoice 已验证的构建/ABI；或在 Mac 主机跑 ASR；端侧 NPU 路线后置 |
| 「视觉兜底」判定误报（动效/文本时序复杂） | 窗口可配 + 多信号（a11y 节点/帧差/OCR）投票；断言分级 warning/blocking；报告给时间码人工复核 |
| 规则面窄、独立价值中等 | 明确定位为 c2 的断言插件与无障碍专项；与 GazeQA 联动验证「兜底是否被看见」 |

**挂靠项目 / 新仓库名建议**：作为插件并入 **`pico-space-pro-kit`** 的 `internal/qa/sensory` 与 `spacepro qa sensory` / `spacepro_qa_sensory_*`；ASR/字幕能力复用 **`Boulea7/holovoice-xr`** 与 kit `internal/captions`，不新建仓库。

---

### Top 10 · 「Haiku 空间蜂群」spacepro swarm：廉价视觉 Agent 军团自主探索头显，NPU 分诊、贵模型只审幸存 bug

**编号 c3 ｜ 总分 22.9/30（wow 8.9 · feasible 6.0 · value 8.0）**

- **一句话卖点**：几十个不限量的 Haiku/端侧小模型 Agent 经 MCP 在同一台 PICO 上时间片串行探索各种眼手路径，一夜产出上千 Agent-分钟的空间试玩；NPU 先筛黑屏/冻结/崩溃，贵模型只终审去重后的候选 bug，每个 bug 都带可重放磁带。
- **目标用户**：追求覆盖度的独立开发者、多 Agent 工作流玩家、大赛参赛队（赛期快速找 bug）、开源维护者（回归探索）、音乐人（节拍/触觉交互探索）、喜欢「免费模型军团」叙事的内容受众。

**核心体验流程（眼手交互）**

1. **编队下发**：`spacepro swarm run --target pkg --agents 24 --model haiku --duration 300s --strategy mixed`；调度器经 Top 7 租约在单设备时间片串行分配（多台 PICO 时由 Fleet Farm 按设备并行），每个 worker 是独立 observe-act 循环，经 `spacepro mcp serve` 调 scene query、capture-shot、scene gaze、interact、qa record。
2. **策略混合探索**：worker 策略库混合合法随机眼手路径、边界组合（裸手↔手柄无缝切换、pinch 0.45/0.75 滞回、左 Y/右 B 返回拦截、200Hz 摇杆极值）、a11y/深色/中英双语路径，以及音乐应用的节拍点击与触觉频段交互；Haiku 负责生成下一步动作与自然语言观察。
3. **端侧实时哨兵**：设备端用 `examples/spatialml-litert` 的 LiteRT 跑在 `/dev/fastrpc-cdsp` NPU 做实时异常信号检测（黑屏、0FPS 冻结、ANR、崩溃弹窗、音频断流）；主机规则同时查 logcat/帧统计/佩戴态。
4. **轨迹落带**：每个会话自动落 c1 的 `.xrtape` + 关键帧；worker 发现异常即打标记并保存现场。
5. **聚类去重与分诊**：主机侧用廉价模型对 trace/截图聚类去重生成候选 bug 包；`swarm triage --model sonnet` 仅对候选做根因判定（数量通常从数千帧收敛到个位数），确认后自动开 issue/PR 草稿并附 `spacepro tape replay` 复现命令。
6. **覆盖报告**：`swarm report` 输出路径覆盖（节点/动作/ gaze AOI 覆盖热力）、发现的问题卡片、每 agent 成本与模型调用量；未覆盖的关键路径反哺下一轮策略与 c1 磁带语料。

**技术方案**

- **worker 运行时**：`internal/swarm` 实现轻量 agent 循环（观察 JSON → 选工具 → 执行 → verify），模型适配器支持 Haiku 级廉价模型（不限量额度）与本地/端侧小模型；每个 worker 用独立 MCP session 与 lease 时间片；提示词与工具契约复用 spacepro MCP 的 64 工具与 JSON 信封。
- **调度**：依赖 c15 租约/FIFO（MVP 可先做进程内串行队列 + 设备锁）；单设备状态污染防护——每个 worker 开始前 `am force-stop` + 冷启动 + 可选 checkpoint 回滚（c15），结束保存磁带。
- **异常初筛**：规则（logcat FATAL/ANR、PID、帧差冻结、gfxinfo）+ 端侧 LiteRT 分类器（黑屏/崩溃弹窗/冻结）经 SpatialML readback 或主机拉帧推理；初筛结果带时间戳进 trace。
- **去重分诊**：trace 嵌入/截图感知哈希 + 廉价模型聚类；候选包 = 代表帧 + 日志 + 磁带片段；强模型只做根因/严重性判定与 issue 草稿；成本台账落实分层策略。
- **变体生成**：Haiku 批量从种子磁带派生变体（与 c1 `tape derive` 共用），实现「数百 haiku 发散 → 评审收敛」的方法论在真机 QA 上的镜像。

**MVP 范围（1–3 天）**

- Day 1：`swarm run` 最小 worker 循环（经 MCP/CLI 调 see/interact/capture）+ 进程内串行调度 + 冷启动隔离 + 规则异常检测；跑 4–8 个短 worker（每个 60–120s）在一个示例 App 上。
- Day 2：策略库（随机 gaze/pinch + 边界动作 + 手柄按键）+ 每会话磁带/关键帧落盘 + 候选事件收集与感知哈希去重 + `swarm report` 覆盖/问题卡片。
- Day 3：`swarm triage` 廉价聚类 + 强模型候选终审接口 + issue 草稿（dry-run）+ 成本/调用量报告；端侧 LiteRT 哨兵作为可选适配器（先用规则+主机模型）。

**惊艳点**：「24 个不限量 Haiku 通宵蜂群探索、NPU 先筛、贵模型只审幸存 bug 且每个带磁带」精准踩中免费模型军团叙事（wow 8.9）；一夜上千 Agent-分钟真机路径覆盖、累积的 bug 卡片与覆盖热力是现成爆款标题，也是最彻底兑现「Haiku 尽量干各种探索」策略的方向。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 单设备时间片串行，24 agent 并非真并行，状态污染 | 明确「时间片蜂群」定位；每 worker 冷启动+checkpoint 回滚；多机时接 Fleet Farm 并行；MVP 先小规模演示 |
| Haiku 级模型空间操作质量未验证，可能乱点/卡死 | 动作白名单 + 每步 verify + 最大步数/超时；异常即终止该 worker；策略以合法眼手路径为主；模型只在工具契约内决策 |
| 候选去重/分诊质量不足导致 issue 噪音 | 规则+NPU 初筛 + 聚类 + 强模型终审三级；issue 默认草稿/`--dry-run`；重复合并 |
| 依赖 c1 磁带与 c15 租约先成型 | MVP 直接用现有命令编排（不依赖完整 tape 格式，先落 JSONL+帧）；锁用简单文件锁；与 c1/c15 并行开发时定义最小接口 |
| 长时间运行的稳定性与成本 | worker 时长/轮次上限；成本台账；端侧/规则优先；夜间任务用 LaunchAgent + stay-awake |

**挂靠项目 / 新仓库名建议**：并入 **`pico-space-pro-kit`**（`internal/swarm`、`spacepro swarm run|triage|report`、`spacepro_swarm_*` MCP）；端侧哨兵复用 `examples/spatialml-litert`；调度复用 Top 7；轨迹格式复用 Top 2。不建议在 MVP 阶段新建仓库。

---

## 3. 其余候选一览表（15 个）

| 标题 | 总分 | 一句话 |
| :--- | ---: | :--- |
| SpaceFilm Lab + spacepro show：2D 片源端侧 NPU 空间化片厂，与主播一键开播体检/多轨录制/自动切片导演台 | 22.9 | 影视线把任意 2D 电影/剪辑甚至 HDMI 进来的主机画面丢给 `spacepro film`，SM8850P NPU 逐帧估深、生成随头位转动的视差空间影片包并自动侧载验收；直播线 `spacepro show` 一条命令完成开播体检、多轨录制、Holovoice 双语字幕与性能 HUD，下播自动产出带章节、字幕和高光切片的成片与封面。 |
| FrameSurgeon / spacepro profile：Perfetto×OpenXR×热×电×NPU×gaze 同帧对账的空间性能尸检与门禁闭环 | 22.8 | 一条命令把 Perfetto、SurfaceFlinger 图层、OpenXR 逐眼帧时序、120+ 热区、CPU/GPU/NPU 频率与 gaze 对齐，直接点名「第 12304 帧 PanelList 重组 18ms、右眼合成超时 3.2ms、壳温 41°C 触降频」；诊断 JSON 进 Claude Code，改完同一剧本 A/B 复测到 90/120Hz 预算。 |
| Skill Forge 技能锻造炉：戴头显示范一遍任意 PICO 工作流，自动生成带断言与安全分级的 Agent 技能 | 22.8 | 你戴着头显把「装包→等追踪→进设置→截图验收」的 PICO 仪式亲手做一遍，skill forge 从 ADB 命令、语义 UI 树和眼手事件中自动归纳出带参数槽、成功断言、安全分级和回滚的 SKILL.md，一键装进 Claude Code/Codex 并能在真机 replay 考试。 |
| Spatial Gate / spacepro human：眼神盖章的 Agent 写操作授权闸 + 可审计的人类在环原语 | 22.6 | 任何 W!/高危 MCP 工具（sideload、phantom-fix、发 PR、改系统）执行前，头显浮出带 diff 摘要的审批卡，真人 gaze 停留+捏合或离线语音才放行，超时默认拒绝、全程审计；Agent 还能主动把空间选择题投给佩戴者，拿回带视线射线签名的结构化答案。 |
| BodyCheck + Hand-Lab：真实脖子/视线/手部的人体工学体检与手势阈值 CT 机 | 22.5 | spatial-lint 只证明你写了 60dp，BodyCheck 证明那颗按钮在 1.6 米外只占 1.8° 视角、用户得低头 38° 才够得着；Hand-Lab 给 26 关节捏合拍 CT，量化「戴眼镜时闭合距离宽 12mm、提前量偏移 38ms」，Agent 改阈值后自动重录 20 次把成功率从 65% 打到 98%。 |
| spacepro sec：免 root 的 XR 隐私取证时间线（传感器访问 × 网络外发）与 APK 安全评分卡 | 22.4 | 不 root、不焊机械臂，一条命令把任意 APK 的眼追/手势/深度/相机/麦克风访问与网络外发关联成法庭级时间线：「App 在第几秒用了眼球追踪/深度相机、同时把多少字节发给哪个 IP」，直接产出商店审核与合规可用的隐私证据，还能测绘 294 个 App Function 的自动化授权攻击面。 |
| spacepro meeting：离线字幕 × 飞书纪要 → 会议工程信号直连 Orca 工单/worktree 的空间交接总线 | 22.3 | 一场 45 分钟评审结束你还没摘头显，视野边缘的卡片已列好会上 @你的 2 个 bug、1 条 PR 评论和周五 deadline；你 gaze+pinch 确认，Orca worktree 建好、issue 贴着带时间戳和说话人的原话，Claude Code 已经开始复现。 |
| spacepro node + Pocket Forge：头显成为 Tailscale 里 7×24 在线的 MCP 感官节点，乃至自带传感器的口袋 Agent 主机 | 21.9 | 在 PICO 本机跑常驻 arm64 MCP 服务，把彩色透视、dToF 深度、场景语义、眼手追踪、锚点和 shell 变成 pico.* 工具，五台 Mac 上任意 Claude Code/Codex 经 Tailscale 共享这具 264g 空间身体，Mac 休眠或换机不受影响；更进一步把 Claude Code 装进分体计算单元，头显成为能自我开发、自我验收的口袋 Agent 工作站。 |
| ICE Range / Skill Contract Lab：SKILL.md 每条命令在真机考过、护栏与模型成本有回归测试 | 21.7 | 把「UsbFfs 覆写擦桥、scrcpy 不带 --no-audio、写操作必须 --confirm」这些用血换来的散文护栏变成一违反就红灯的 CI 测试：用录制会话+可注入故障的 mock ADB/MCP 后端跑真实 claude -p/Codex，断言工具序列、退出码、护栏违规与每场景成本，给出 Haiku/Sonnet/Opus 性价比矩阵。 |
| spacepro overlay + AnchorBoard：钉在真实房间里的 Agent 三维批注层与多泳道空间看板 | 21.5 | Claude 的红框、箭头、三维便签和「幽灵操作」直接锚定在你眼前出 bug 的面板旁；多 Agent 的评审发现与 PR 项变成持久空间卡片，你走过去 gaze+pinch 现场验收，结果回写 Git 看板。 |
| Fleet Farm / 一墙 PICO + Care：局域网头显发现登记、并行矩阵 CI、设备墙、商店档案与异地家庭运维 | 21.3 | 一条命令发现并登记局域网里所有 PICO，90 秒完成配对与批量装包；push 后多台头显同时演同一套眼手测试、交红绿矩阵；戴上其中一台，眼前悬浮一整墙其他真机的实时画面，看哪台红了捏一下就接管；还能一夜出齐 PICO 商店档案，并远程帮异地父母修头显。 |
| 教育/科研套件：spacepro grade 自动阅卷 + 教室舰队 kubectl + mentor 巡检带教墙 + lab 论文级眼手深度行为数据集 | 21.1 | 老师写一份 rubric.yaml，30 份空间作业在一排 PICO 上 90 秒完成发现配对、按学号批量装包、自动操作截图量性能，一夜批完每条扣分都带可回放证据；科研侧一条命令同步录制 gaze/24 关节/手柄/深度/音频/事件导出 MCAP，本科生毕设也能产出论文级多模态 XR 数据集；课堂上老师一面墙看见全班眼里的世界，谁卡住就 3 秒远程代点。 |
| Trace Theatre / TraceWalk：可走进卡顿那一帧的 3D Perfetto 时间线剧场（空间 trace 查看器） | 20.8 | 把帧时间线铺成一条悬浮在真实房间里、可戴头显步行穿过的 3D 柱廊：每帧一根柱、柱高=帧耗时、掉帧是红色峡谷、热节流是紫柱；走到事故帧前捏开，就是该帧的 CPU/GPU/NPU 调用栈、合成层、双目截图、gaze 命中实体与 logcat，Claude 已用 Perfetto SQL 查完并写好补丁。 |
| RoomFixture / RoomCassette：把真实房间扫成可版本化、可 diff、可 CI 断言的空间测试夹具 | 19.6 | 30 秒绕真实房间扫出 dToF 网格、语义平面、持久锚点与光照，导出 room.glb/room.json/锚点常量入 git；CI 和模拟器每次进入同一个客厅，自动断言锚点漂移、面板角尺寸、与真实家具的遮挡穿插，还能直接 scaffold 出严丝合缝贴在真实桌面上的工程。 |
| AirMap XR：戴头显走一圈，Wi-Fi MLO 信号变成房间里的 3D 射频热力云与桥接死区地图 | 19.6 | 针对无线 ADB 桥最痛的断连、2.4/5/6GHz 切换与 UsbFfs 覆写，戴头显步行采样 MLO 多链路信号与 Wi-Fi RTT 测距，用 SLAM 位姿做坐标，生成漂浮在真实房间里的 3D 信号体积云，并把每一次桥接断连钉在地图坐标上。 |

> 备注：REST 中 **FrameSurgeon（22.8）** 与 Top 1 的 `xr perfetto` 门禁、Top 6 BlackBox 的 trace 切片同源，建议作为 c2 的性能断言插件优先吸收；**Skill Forge（22.8）** 是 c1 磁带的「技能化出口」；**Spatial Gate（22.6）** 是 c4/c15 写授权的空间审批层；**ICE Range（21.7）** 应作为 kit 自身的护栏回归测试先行落地（它保护本文件所有新命令的契约）；**Fleet Farm（21.3）** 是 c15 租约从单设备走向多设备的扩展。

---

## 4. 组合与落地路线建议（赛期视角，2026-12-04 → 12-19）

1. **第 0 步（半天，地基契约）**：先落 **c15 的最小租约锁 + 退出码 5** 与 **ICE Range 的护栏测试骨架**（mock ADB/MCP 后端断言退出码与工具序列），保证后续所有新命令在「单写者 + 契约」内生长；把 `.spacetest.yaml` schema 与 JSON 信封/报告格式定为跨点子的公共契约。
2. **主攻总装线（Day 1–3）**：**c2 `spacepro qa`** 出可上手 v1——它是大赛 30 分钟红线与全部参赛应用的验收杠杆，也是 PR 回贴证据的传播王牌；同步把现有 `ci.yml` 的 ubuntu 门禁与 self-hosted `spatial-qa.yml` 串起来，支架 PICO 进入「PR 一开就跑」状态。
3. **回归资产（Day 3–5）**：**c1 Space Tape** 在 controller-tracker-harness 上加 NDJSON 录制与语义 replay，先给 c2 供「可重演剧本」，再让真人录 1–2 条关键路径磁带入 git；c8 BlackBox 的事故卷宗与 `to-qa` 复用同一格式。
4. **Agent 身体（Day 4–6）**：**c4 GhostHand 控制面**（`agent see/act/verify` + 事件总线）让 Claude Code/Codex 能经 MCP 自主跑验收与修码；基础幽灵手 overlay 作为演示加分；c15 的 HTTP/SSE 远端 MCP 与审计台账让多会话安全并行。
5. **差异化插件与传播素材（可并行，各 1–2 天切片）**：**c10 GazeQA**（热力图 + TTFF 断言，设计/传播双高）、**c22 SilentQA**（无障碍 slogan，c2 插件）、**c5 空间 DOM 融合树**（提升所有作品布局分）、**c8 BlackBox**（事故复盘视频）、**c18 Bench Eye/Console Lab**（硬件/主机内容线，依赖拓展坞/采集棒在场）。
6. **探索军团（赛期中后段）**：**c3 swarm** 在 c1/c15 成型后跑 Haiku 蜂群，批量产出覆盖与候选 bug，反哺 c2 基线与 c1 语料；模型成本严格分层——规则/端侧 NPU/Haiku 级初筛吃掉 95% 以上帧与 trace，强模型只审分歧与候选。
7. **统一叙事与开源卫生**：所有新命令遵循 `[R]/[W]/[W!]` 分级、redaction、`--dry-run/--confirm`、非 TTY 退出 4；证据与文档不含序列号/IP/主机名/凭据；每个新命令配 `spacepro schema` 与 MCP 工具、README 示例与至少一个测试；赛期视频统一「架子上的 PICO 机器人 + gaze 标注证据 + Claude 自修闭环」主线，GhostHand 幽灵手与 BlackBox 黑匣子作为两条独立爆款切片。

**成本分层总表（贯穿所有 judge 类点子）**

| 层级 | 承担工作 | 成本 |
| :--- | :--- | :--- |
| L0 规则/契约 | 退出码、节点存在、崩溃正则、帧差冻结、lint、soak、时钟对齐、租约 | 零模型 |
| L1 端侧 NPU | LiteRT/SpatialML（SM8850P FastRPC）黑屏/冻结/弹窗/OCR/异常分类、sherpa 字幕 | 零 API 成本、离线 |
| L2 不限量轻量模型 | Haiku 级 VLM 数百帧初筛、OCR 复核、trace 聚类、磁带变体生成、swarm worker 决策 | 额度内、单帧极低成本 |
| L3 强模型终审 | 分歧帧、候选 bug 根因、A/B 解读、复杂布局诊断、issue 草稿 | 仅少量调用，经 MCP/CLI 显式触发并记账 |

---

## 5. 主要公开依据（仓库、API 与协议）

- `Boulea7/pico-space-pro-kit`：`README.md`、`skills/spacepro/SKILL.md`（CLI/MCP 契约、退出码、八条安全铁律）、`skills/spacepro-zero-to-hero/SKILL.md`、`internal/cli`（信封/退出码/redaction/TTY 确认）、`internal/schema`（Cobra→MCP 反射，实测 `mcp tools --allow-write` 64 项）、`internal/mcp/server.go`（stdio JSON-RPC、工具目录生成、readonly/allow-write）、`internal/adb`、`internal/wireless`、`internal/offline`、`internal/cast`（FLV `:3342`/主机 `:13342`、scrcpy `--no-audio` 守卫）、`internal/xr/inspect_capture.go`（`interact query|act|perform`、`capture-shot --spatial`、`soak-test`、`a11y-audit`、`perfetto`、`scene-inspect`、`openxr-probe`）、`internal/gaming`（UVC/HID/controller-check）、`internal/captions`、`internal/netdeck`、`internal/gazedrop`、`tools/spatial-lint`（30 条规则）、`examples/controller-tracker-harness`（`HardwareTelemetryBridge` 的 Eye/Hand 26 关节/HMD/Controller/Body Provider）、`examples/spatialml-litert`（SpatialML readback + LiteRT 管线）、`examples/openxr-native`、`examples/stereo-viewer`、`examples/spatial-measure`、`examples/webspatial-react`、`examples/webxr-webspatial`、`scripts/spacepro-stay-awake.sh`（`mProximityPositive` 佩戴态保活）、`scripts/zero-leak-audit.sh`、`.github/workflows/ci.yml`、`docs/PITFALLS_AND_HARDWARE_BUGS.md`（DecorView=INVISIBLE/SpatialVisibleWebView 0FPS、UsbFfs 覆写、16KB ELF `0x4000`、sherpa SIGILL、Phantom Process Killer、ps_server 麦克风）、`docs/PLAYSTATION_AND_BEYOND_VISION.md`（DP/HDMI-IN、MS2130 UVC、HDCP/PD/翻转、HID 映射）、`docs/WIRELESS_AND_NETWORKING.md`、`docs/AGENT_ONBOARDING_PLAYBOOK.md`、`docs/CONTESTS_AND_AWARDS.md`（赛期、30 分钟无崩溃、多窗口、开源加分、评分表）、`docs/SM8850P_OFFLINE_BENCHMARKS.md`、`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`、`docs/TOOLCHAIN_AND_WORKFLOWS.md`、`docs/APP_FUNCTIONS_CATALOG.md`。
- `Boulea7/netsight-mr`（netdeck-bridge `:9477`，mDNS `_netsight._tcp`，锚点/配对/scope/actions）、`Boulea7/holovoice-xr`（`:9488`，sherpa-onnx 离线字幕/说话人锚定）、`Boulea7/gazedrop-xr`（`:9499`，凝视投递深链）。
- PICO 官方公开资料：PICO Space Pro / PICO OS 6 / Android 16；`@picoxr/pico-cli@1.0.0` 与 PICO-Intelligent-Plugins（`interact`、`capture screenshot --spatial`、`spatialml`、`project`、SensorTest）；PICO Spatial SDK / Spatial Compose（`EyeTrackingProvider`、`HandTrackingProvider` 26 关节、`HMDTrackingProvider`、tracking/anchor/scene）；OpenXR 扩展 `XR_EXT_eye_gaze_interaction`、`XR_PICO_eye_tracking`（权限 `com.picovr.permission.EYE_TRACKING`）、`XR_PICO_camera_image`、`XR_META_environment_depth`、`XR_PICO_spatial_mesh`/平面、`XR_EXT_spatial_anchor`、眼/手/脸/身体追踪扩展；SpatialML（`com.pico.spatial.ml:securemr` / readback）与 LiteRT/QNN（SM8850P NPU/FastRPC）；PICO Connect 多虚拟屏；官方拓展坞 DP/HDMI/全功能 USB-C 视频输入。
- 公开协议与开源工具：Android Debug Bridge（`_adb-tls-connect._tcp` 无线配对、`adb reverse/forward`、`uiautomator dump`、`input`、`pm`/`settings`/`dumpsys`/`logcat`/`getevent`）、scrcpy、FFmpeg（FLV demux、V4L2、分段、烧字幕）、Perfetto、GitHub Actions / Checks API / `gh` CLI / JUnit XML、MCP（Model Context Protocol）stdio 与 HTTP/SSE 传输、I-VT 眼动聚类、SSIM/OpenCV、bootstrap 统计、sherpa-onnx、LiteRT/TensorFlow Lite、MS2130 UVC 与 Linux UVC/HID 子系统、Tailscale、WireGuard、OpenSSH `ssh -R`。

---

## 6. Top 10 速览清单（标题｜总分｜挂靠项目｜MVP 一句话）

1. **spacepro qa：架子上的真 PICO 是 7×24 的空间验收 CI 机器人｜27.7｜`pico-space-pro-kit`（新增 `internal/qa` + `spacepro qa`/`spacepro_qa_*` + `.github/workflows/spatial-qa.yml`；可选新仓 `spacetest`）｜声明式 `.spacetest.yaml` 串起无线桥、split APK 侧载、眼手剧本、冻结检测与三层 judge，一条命令产出 JUnit/JSON 与带 gaze 标注证据并回贴 GitHub Check/PR。**
2. **「空间磁带」Space Tape / Space Playwright：眼手轨迹录放与可版本化回归剧本引擎｜25.1｜`pico-space-pro-kit`（`internal/tape` + 扩展 `examples/controller-tracker-harness` 录制端；可选新仓 `xrtape`）｜在已验证的 HardwareTelemetryBridge 上加 NDJSON 录头/眼/手 26 关节与时钟对齐多源，主机实现 `.xrtape` 格式 + 语义 replay + 断言，3 天交核心录放。**
3. **GazeQA / GazeGate：眼动热力图驱动的空间 UX 断言与两版 UI 显著性 A/B｜24.7｜`pico-space-pro-kit`（`internal/gaze` + `examples/gaze-probe` 极简探针；可选新仓 `gazeqa`）｜几十 KB 探针录真实 gaze ray，主机 I-VT 聚类、投影热力图、TTFF/dwell 断言 DSL 与配对 bootstrap A/B，结果挂 GitHub Check。**
4. **GhostHand 幽灵手 / spacepro hands+puppet+pilot：给 Claude Code/Codex 的 3D 操作手、事件总线与人机共驾接管｜24.5｜`pico-space-pro-kit`（`internal/puppet`、`internal/events`、`spacepro agent/events`）+ 新仓 `ghosthand-xr`（overlay APK）｜融合立体帧+3D 语义树+眼手位姿的 `agent see` 与四级回退 `act`，强制 observe→act→verify 并回带标注截图，先交强控制面与基础幽灵手。**
5. **Bench Eye / BenchDock + Console Lab：HDMI-IN/UVC × 头显深度相机 × 串口/SSH 日志的三合一硬件验收与主机横评台｜24.5｜`pico-space-pro-kit`（`internal/bench`、`internal/console`，复用 `internal/gaming` 与 `docs/PLAYSTATION_AND_BEYOND_VISION.md`；可选新仓 `bench-eye`）｜用已实测的 DP/HDMI 输入与 MS2130 UVC 带时间戳抓帧做 pacing/掉帧/OCR，对齐串口/SSH 日志与 HID 时间戳，生成三路同步 debug capsule。**
6. **BlackBox / Relic Ring：空间应用的飞行黑匣子——事故前 90 秒眼手/帧/日志自动封存与 Agent 复盘｜24.1｜`pico-space-pro-kit`（`internal/blackbox` + 设备端 ringd；可选新仓 `blackbox-xr`）｜编排 FLV 分段+logcat ring+眼手 NDJSON+Perfetto 切片与触发规则，打包脱敏 incident 卷宗，按 PITFALLS 分诊并一键转磁带重演。**
7. **Rig/Hub/Lab + Checkpoint Ledger：多 Agent 舰队的租约队列、单写者控制面、动作账本与一键回滚｜24.0｜`pico-space-pro-kit`（`internal/rig`、`internal/hub` + MCP HTTP/SSE + `scripts/hub-remote-mcp.sh`）｜纯 Go 租约锁/FIFO 持久队列/exit-5 conflict/不可变审计台账/checkpoint 快照差异回滚，单设备本机即可完整验收。**
8. **Spatial Vision / 空间 DOM（spacepro see/vision/scene）：Agent 的米制深度之眼与可查可改的 3D 场景树｜23.8｜`pico-space-pro-kit`（`internal/vision`、`internal/scene` + `examples/spatial-vision` 原生 OpenXR APK）｜先交融合 scene-inspect/interact/锚点/位姿的 `scene tree --json`（worldTransform/AABB/gazeHit/occludedBy）+ 选择器查询 + 改码后截图复验闭环。**
9. **SilentQA（spacepro qa sensory）：听障原生的声音/震动事件 CI 闸门｜23.3｜`pico-space-pro-kit`（`internal/qa/sensory` 作为 c2 插件；复用 `internal/cast`、`internal/captions`、`holovoice-xr`）｜demux FLV 音轨 + sherpa 逐句字幕 + audio/vibrator 事件对齐双目帧与 a11y 树，断言每条声/震线索都有视觉兜底并出烧字幕验收片。**
10. **「Haiku 空间蜂群」spacepro swarm：廉价视觉 Agent 军团自主探索头显，NPU 分诊、贵模型只审幸存 bug｜22.9｜`pico-space-pro-kit`（`internal/swarm`，依赖 c1 磁带与 c15 租约；端侧筛查复用 `examples/spatialml-litert`）｜经 MCP 的 observe-act worker 循环 + 眼手边界策略 + 规则/NPU 初筛 + trace 聚类去重，单设备串行跑演示级蜂群并产出带磁带的候选 bug 包。**
