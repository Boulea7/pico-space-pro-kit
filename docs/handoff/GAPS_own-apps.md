# 未完成与待补做清单 · 自研应用（GazeDrop / HoloVoice / NetSight MR / 深度测量 / 2D→3D / 视差放映室 / 描图桌 / 示例与游戏）

- 文档定位：W15–W20 六主题缺口核查之「自研应用」分册，由 gap-check 审计波次的只读核查与怀疑式复核汇总而成。
- 核查窗口：2026-12-04 03:10–04:10 CST；方法为只读读码 / git 与 GitHub API / CI 记录 / 只读 adb 查询 / Release 视频下载抽帧与 ffprobe / 复跑关键测试 / 独立怀疑论者对「已完成」结论逐条反驳。
- 证据约定：每条缺口给出出处编号（`[AGY#nn]`/`[CODEX#nn]`/`[CLAUDE#n]` 为历史提示词编号；`OA-nn` 为本册缺口号；`Tnn` 为 `docs/handoff/MASTER_BACKLOG.md` 任务号；`Wnn` 为 `docs/BOARD.md` 工作流号）。证据均为核查时点可复现的命令输出、代码位置、CI/PR 状态或真机只读回读。
- 脱敏声明：本文件为公开仓库内容，不含设备序列号、私网 IP、令牌、密钥、手机号、真实姓名、订阅或账户信息；设备以型号「B3110 / PICO Space Pro / PICO OS 6.3.0 / Android 16」指代，网络地址一律不写具体私网值。
- 时间锚点：PICO Space Program 中国区报名/交件截止 **2026-12-19 09:00 CST**（核查时仅剩 15 天）；Global Devpost 赛道截止 2027-02-01。
- 协作边界：五个 `Boulea7/*` 应用仓与 `pico-space-pro-kit` 主树在核查期间由 Codex 泳道高频提交（单一写入者）；Claude 泳道在 `pico-space-pro-kit-claude` worktree（分支 `claude/takeover-board`）交付评审、文档、脚本与独立分支补丁；任何安装/启动/截图/外部提交均需用户本人授权或时间窗。

---

## 1. 统计

### 1.1 本轮 44 条需求核查记录的结论分布

| 核查结论 | 数量 | 说明 |
|---|---:|---|
| `partial`（有充分证据的部分完成，缺口明确） | 22 | 全部为真实全栈/真实代码 + 测试 + 部分真机证据，但验收硬条目未闭环 |
| `done_well` 被怀疑论复核**推翻**（`upheld=false`） | 1 | 「持续深度调研→评分→建成应用」管线：第一波闭环真实，但事实纠错未回灌、台账停滞、研究分支未合、新批次未转化 |
| `done_weak` 被怀疑论复核**推翻/不维持** | 2 | GazeDrop Mac 伴侣端口切换（运行态扎实但回滚未演练、运维工具未入库、文档教旧路径）；HoloVoice 独立开源仓库（骨架真实但核心分人零真声证据、无 XR 消费方、命令文档有误） |
| 核查结果未回传（`v=null`，本切片无独立结论） | 19 | 多为跨切面需求（UI 精美度、PR 媒体、首次引导、多角度评审、账号上架、GazeDrop 凝视投送/Unicode/icon、HoloVoice 分人/演示模式/算力/离线/配对/麦克风、NetSight 招牌交互/操作菜单、深度测量）；其承重事实多数已被同主题其他证据行覆盖，未覆盖项见第 5 节 |
| 合计 | 44 | |

### 1.2 本册汇总的可执行缺口条目（OA）

| 状态标签 | 数量 | 条目 |
|---|---:|---|
| `not_done`（验收硬条目零闭环/零提交） | 2 | OA-01 参赛上架总闸门；OA-04 正式签名发布工程（现状全为 debug 证书/unsigned） |
| `regressed`（相对已发布 v0.2.0/v0.1.0 或旧提交发生功能回退，且当前装机包即回归包） | 4 | OA-02 NetSight 主线入口；OA-03 GazeDrop Agent 上下文/扫描接线；OA-09 NetSight 新手引导入口；OA-10 歧路司物体扫描 |
| `partial`（核心真实可用但距上线/参赛水准有明确缺口） | 20 | OA-05、OA-06、OA-07、OA-08、OA-11、OA-12、OA-13、OA-14、OA-15、OA-16、OA-18、OA-19、OA-20、OA-21、OA-22、OA-23、OA-24、OA-25、OA-26、OA-28 |
| 被推翻的 `done_weak` 转入必须补做 | 2 | OA-17 HoloVoice 开源消费生态；OA-27 GazeDrop 伴侣运维与回滚 |
| 合计必须补做 | **28** | OA-01 … OA-28 连续编号；其中 OA-18 为硬件缺陷待真机复现修复 |

> 注：OA 编号即下文排序，按「对用户核心诉求的重要性 × 12-19 截止风险 × 演示失败概率」排序；**OA-01 至 OA-15 为返回给编排器的前 15 条**。

### 1.3 跨应用量化事实（核查时点）

- 设备上 20 个自研相关包全部 `flags=[DEBUGGABLE]`、`installerPackageName=null`（adb 侧载）；apksigner 实测 GazeDrop/NetSight/Neon 的 release 与评审 APK 签名者均为 `CN=Android Debug`（同一本机 debug 证书），HoloVoice/Persona/Buffin 的 release 产物为 `app-release-unsigned.apk`（验证 DOES NOT VERIFY）。
- 五个 `Boulea7` 公开仓各有 1 个 OPEN PR #1，全部无人工 approve；复核时未解决自动评审线程约：GazeDrop 86（GraphQL 94 线程）、NetSight 38（42 线程）、HoloVoice 37（50 线程）、Neon 32（33 线程）、Kit 17 线程/138 条行内评论；早期台账合计 121 条。
- 四个应用 Release showcase 实测时长：GazeDrop 6.23s、HoloVoice 5.67s、NetSight 4.32s、Neon 10.33s（均 1920×1080@30 真机头显画面但仅数秒）；抽帧证实 **GazeDrop 与 NetSight 两个 showcase 视频内容互换**（文件名与内容不符），HoloVoice 片全程空闲占位无字幕。
- 03:46–03:49 并行 QA 批次静默原位升级 12 个包，回执均 `deviceUIStarted=false / newForegroundBehaviorTested=false`；核查时各应用进程均未运行，前台为其他应用（用户三屏使用中）。
- 比赛移交包核验 JSON 明确 `officialSubmissionMade=false`、`publicVibeLabUpload=false`、`platformSigningPending=true`；无任何报名/上传/提交记录。

---

## 2. 必须补做（按重要性排序）

### OA-01 参赛与上架总闸门：COI 合规、实名报名、作品冻结、正式提交（`not_done`）

- 出处：`[AGY#63][AGY#71][AGY#75][AGY#77][CODEX#31][CLAUDE#1][CLAUDE#3]`；`[AGY#21][AGY#56][AGY#61][AGY#74][CODEX#20][CODEX#33]`；关联 `T58`、`docs/CONTESTS_AND_AWARDS.md`、`~/Downloads/PICO-XR-QA-2026-12-04/SpaceProgram/`。
- 证据：GazeDrop 本地参赛草稿与 23 文件移交包已备齐（报名表逐字段建议、Vibe Lab 介绍草稿、1024 图标、2560×1440/1024 海报详情图、评审 APK、核验 JSON），但核验文件写明 `officialSubmissionMade:false`；草稿自认「本次完成的是本地草稿，报名状态待本人核实」「尚缺参赛版本连续 30 分钟运行记录」「未代为接受条款」。无开发者账号注册/商店提交证据。提交主体为 PICO/字节关联员工，按既定约束 R7 须先完成雇主外部参赛/领奖利益冲突（COI）核查。
- 缺口：①COI/外部参赛合规结论；②报名表真实姓名/手机号/条款接受只能本人完成；③参赛 commit 冻结与版本对齐；④隐私政策 URL、权限用途说明、内容合规表单、软著/备案口径（需主体）；⑤Vibe Lab 上传与赛事页提交；⑥至少 1 个应用实际报名/提交。
- 补做方案：
  1. 用户先完成 COI 核查并书面决定参赛作品（建议首选 GazeDrop：双向真机证据最全、移交包最完整；第二候选 Orbit Courier / 描图台 / Parallax Studio）。
  2. 以当前 PR head 冻结参赛 commit，打 annotated tag 与 RC；跑 `scripts/zero-leak-audit.sh` 与 spatial-lint `--strict`。
  3. Claude 泳道产出中英隐私政策模板与权限用途表（相机/麦克风/眼动/手势/SPATIAL_DATA/局域网），Codex 补齐包内合规入口。
  4. 用户登录 developer-cn 与赛事页后，可用 ego-browser 协助填写与上传，**提交按钮由用户本人确认**；提交前完成 OA-04/05/06。
  5. 若中国区赛道对纯 WebXR（Neon）归属不确认，同步准备 Global Devpost（2027-02-01、官方 Emulator 可评、英文材料）。
- 建议执行者：**用户本人**（COI、实名、条款、最终提交与外部授权）；**Codex**（冻结包/签名/材料技术项）；**Claude**（合规文档、清单、浏览器协助、提交前门禁）。

### OA-02 NetSight MR 主线入口回归：启动器只进电脑面板，2077 三容器体验成为不可达死代码（`regressed`，P0 演示风险）

- 出处：`[AGY#60][AGY#63][AGY#71][AGY#72]`；`[AGY#71]`（Hack 设备/协议/引导）；关联 `MASTER_BACKLOG` T44 同类入口问题、`docs/handoff/NETSIGHT_DIRECTION.md`（并行分册）。
- 证据：当前 PR `Boulea7/netsight-mr#1` head（分支 `feat/paired-computer-panel`）的 `android/app/src/main/kotlin/dev/netsight/mr/NetSightApp.kt` 仅渲染 `ComputerPanel()`；`NetSightHudScreen`、`NetSightStageScreen`、`VideoStreamWindowScreen`、`OnboardingWizardView` 仅彼此引用、全仓无外部调用方（grep 证实）。相对 v0.2.0（tag `67267ef`，提交 `1e5ab73`）注册的 DefaultWindowContainer(HUD)+独立 VideoStream WindowContainer(720×460dp)+Stage(MR) 三表面被整体摘除。已装机包（03:47 静默升级，SHA 前缀 `93901fbc`，= PR 分支 `4130f06` debug 构建）正是面板-only 包且未前台测试。`AndroidManifest.xml` 未声明 `com.picovr.permission.EYE_TRACKING/HAND_TRACKING/SPATIAL_DATA`（官方 tracking AAR 不自带），已装包 requested permissions 仅 INTERNET+NETWORK_STATE；眼动/手势流被 runCatching 静默降级为 HMD 头射线/控制器。参赛包宣称「2.0s 凝视环」与代码默认 `acquireDwellMs=420` 不一致。`vibelab.yaml` 已改写为「paired computer system monitor」、`videos: []`，而 README/CONTEST_SUBMISSION_KIT/Release 视频仍宣传 Kiroshi 雷达/硬解视频窗——材料与实现分裂。
- 缺口：产品主线二选一未决策；按现状合并 PR#1 会让 main/v0.2.0 已有的视频入口从默认分支消失；当前头显打开 NetSight 看不到核心招牌体验。
- 补做方案（推荐双入口，不做收敛阉割）：
  1. 重写组合根为 `AppRoot` 导航壳：首启按 `onboarding_completed` 标志进五步向导（OA-09）；完成后主导航含「义眼雷达/HUD」「我的电脑（ComputerPanel 降级为其中一页）」「空间锚点」。
  2. 恢复 `VideoStreamWindow` WindowContainer 与 `NetSightMRStage` 注册，实例化 `NetSightController`；加组合根 JVM/Compose 测试断言「无完成标志首屏为向导、HUD/视频窗可导航到达」，防再次被单面板替换。
  3. Manifest 补三行 `uses-permission`（对照 neon-coaster-xr Manifest 与 HoloVoice 已授权状态）；启动时把眼动/手势/头射线/控制器实际源写入 telemetry 并在 UI 显示；加 CI 规则：引用 EyeTracking/HandTracking Provider 的模块 Manifest 必须声明对应权限。
  4. 统一 dwell 口径：要么把参赛叙事改回 420ms 并在 UI 显示进度，要么把默认调到 2000ms 并同步文档/分镜。
  5. 同步 `vibelab.yaml`/README/CONTEST_KIT 的产品定义与视频字段；PR#1 的 38 条未解决线程（含 CHANGE_WIFI_MULTICAST_STATE P1、README 折叠 P2）一并 triage。
- 建议执行者：**Codex**（PR#1 单一写入者，最顺）；**Claude** 出怀疑式评审、组合根测试与独立分支补丁（从 `main@67267ef` 切 `feat/netsight-restore-visor`），不并发写同一分支。

### OA-03 GazeDrop 旗舰能力脱节：Agent 上下文共享与 Kiroshi 扫描在 PR 分支被删成死代码，且不读真实 Agent 会话（`regressed` + `partial`）

- 出处：`[AGY#74][AGY#76][CODEX#21]`（Agent 上下文）；`[AGY#74]`（歧路司扫描）；`[CODEX#24]`（进度条，见 OA-11）；关联 `T44(P0)`、`T46`。
- 证据：
  - Agent 胶囊骨架真实：daemon `internal/model/types.go` 有 `ContextCapsule` v1.0、`internal/capsule/pack.go` 从 git 工作区打包（status/diff-stat/≤12 关键文件/每文件 ≤2048B 摘录）、`redact.go` 12 类密钥正则、inbox 批准后写 0700/0600 的 `.agctx.json/.handoff.md/.receipt.json`；CLI 有 pack/beam-context/inbox/approve/reject/watch/mcp（6 工具）；`go test` capsule/mcp 包通过。
  - 但**不读真实 Agent 会话**：全仓无 `.claude/projects`、`.codex/sessions` rollout 解析；`discovery/agents.go` 只做进程识别+lsof cwd+git 摘要。实测对真实 Codex 会话目录执行 `gazedrop pack --cwd <sessions/2026/12/03>` 得到 `repo_name="03"`、`key_files=[]`、空摘录。
  - **接收侧无导入续跑**：`dispatchToLocalAgent` 默认 `DispatchExec=false`，生产伴侣进程带 `--no-agent-scan`；即使开启也只是一次性 `claude -p`/`codex exec`/`agy --prompt`（20s 超时），不写/不 resume 各 CLI 会话存储；schema 无 source session id / transcript SHA。
  - **头显端能力相对 v0.1.0 回退**：PR head（`2693df6`，已装包 `2d00b4a1`）相对 tag `v0.1.0`（`031f75b`）净删约 1758 行：`LocalPeerReceiverServer` 的 `POST /api/v1/capsules/receive` 全胶囊路由、`HolographicConsentGate` 的 Agent chips 与「派发给我的 Agent」、`GazeDropController.approveConsentItem(action=dispatch)` 转发均被删；现仅余 ≤4096B text-excerpt 路由与「拒绝/接受并保存」。Web 收件箱对完整 capsule 无预览/派发，决策固定 save。
  - 全盘无任何真实 `*.agctx.json` 产物；线上伴侣唯一 pending 胶囊 `inb-e7a632b4…` 是合成夹具 `demo-cap-001`（sender `peer-sophon-xr`），从未批准。
  - 扫描回归同源：v0.1.0 APK 声明 CAMERA/READ_MEDIA 且含 `captureCameraAndScan/runKiroshiAnalyze/beamLatestScanDossier` 完整链；PR 分支提交 `f6f2bf7` 删除相机权限与 UI 调用链（dex 中 captureCameraAndScan 计数 0），死脚手架（state 字段/i18n/API client/枚举）仍在；cubic P2 线程（comment `4782783233`）「drops the capsule draft and Kiroshi scan dossier views with no replacement」未解决无回复。daemon `/api/v1/scan/analyze` 六级 VLM 级联代码真实且有测试，但当前无 Ollama/云 key 环境，实测 1×1 PNG 仅返回 `local-image-inspect` 元数据兜底（confidence 0.65，明确不臆测）。
  - 宣传仍把「脱敏 .agctx + 批准直派三大 Agent + 续跑」写成已具备；Release 6.23s 视频是合成 demo-cap-001 的 UI 循环，无派发/续跑。
- 缺口：用户本次中继请求明确把 Agent 上下文共享列为 GazeDrop 核心前景能力（T44 选 A 方向已被任务授权）；缺真实会话适配器、导入续跑、客户端胶囊面恢复、MCP/skill 注册、真实 E2E 视频与 SHA 往返证明；扫描能力需恢复或并入 NetSight（OA-10）。
- 补做方案：
  1. 新增 `daemon/internal/agentctx`：Claude Code 解析 `~/.claude/projects/<encoded-cwd>/*.jsonl`；Codex 解析 `~/.codex/sessions/YYYY/MM/DD/rollout-*.jsonl` 与 session_index；Antigravity 先只读勘察其存储再适配。统一 `SessionContext{agent,session_id,cwd,messages,skills,config_refs}`，UTF-8 校验 + transcript SHA-256；CLI 加 `capture-session --agent … [--session ID] [--pick] [--max-bytes]`。
  2. 胶囊升 `1.1`（兼容读 1.0）：加 `source{agent,session_id,transcript_sha256,message_count,captured_at}`、结构化交接摘录（≤256KiB）、选中 skills 正文、config 仅非密路径、`payload_sha256`；扩充脱敏。
  3. 新增 `gazedrop import <file.agctx.json> --agent … [--resume] [--launch]`：落 `.gazedrop/handoffs/<id>/`；同机优先原生续跑（`claude --resume`、`codex exec resume`、`agy --conversation`），跨机用 handoff+摘录启动并把交接作为首任务；非交互验收用 `claude -p`/`codex exec` 跑真实下一步（如 `go test`）。
  4. PR#1 合并后恢复 Android `/capsules/receive`（体积上限+内存待决+Sanitize）、同意门摘要/意图/diff/脱敏计数+Agent chips+dispatch 转发（适配新状态机）；Web 加完整预览与 Dispatch；同时恢复 EYE_TRACKING/HAND_TRACKING 权限（cubic P1）。
  5. 经用户授权把 `skills/gazedrop` 安装/链接到三大 Agent skills 目录、把 `gazedrop mcp` 注册进各自 MCP 配置；生产伴侣是否开 `--dispatch-exec` 由用户决定（默认关）。
  6. 真实 E2E：在一个真实仓库保留进行中的 Agent 任务→capture→预览/脱敏→投到头显或双 Mac loopback→批准派发→Mac Agent 读交接继续同一任务并产出真实动作→核对 UTF-8 与 SHA；录 60–90s 1080p，新增 `docs/AGENT_CONTEXT_E2E.md` 与 README/SKILL 章节；能力声明与实际对齐。
- 建议执行者：**Codex**（daemon/协议/PR 合并与线上伴侣，守单一写入者）；**Claude** 在独立 worktree/分支 `claude/agent-context-sessions`（基于 PR head，合并后 rebase）承担 agentctx 适配器、import/resume、E2E 脚本与 UI 补丁，可用 Haiku 并行做三大会话格式取证与测试；**用户**授权 MCP/skill 注册、dispatch-exec 策略与头显 E2E 窗口。

### OA-04 正式签名与版本/发布工程：全部自研包为 debug 证书或未签名，无 keystore/CI 签名/Release 自动化（`not_done`）

- 出处：`[AGY#60][AGY#66][AGY#67][AGY#68][AGY#72][AGY#80][AGY#81][CODEX#9][CODEX#25][CODEX#26]`；`[AGY#21][AGY#56][AGY#61]`；关联 `T58`。
- 证据：apksigner 实测 GazeDrop release（`gazedrop-release-8193f7ba…apk`）、NetSight `release/app-release.apk`、参赛评审包均 v2 验证通过但签名者 `CN=Android Debug`（SHA-256 `98b0045e…01806b5`，本机 debug keystore）；`gazedrop-xr`/`netsight-mr`/`neon-coaster-xr` 的 `build.gradle.kts` release 显式 `signingConfig = signingConfigs.getByName("debug")`；HoloVoice `app-release-unsigned.apk`、Persona/Buffin release unsigned 验证失败；各仓无自有 keystore、无 release workflow（只有 ci.yml），发版靠手工上传。版本漂移：头显 GazeDrop/Neon 仍 `0.1.0(vc1)`、HoloVoice APK 内部 `versionName=0.1.0-debug/vc1` 而 Release tag/daemon 为 v0.2.0、kit CLI 0.3.0；NetSight 设备 `0.2.0(vc2)` 与 PR 新构建同号。Release 资产不全：GazeDrop v0.1.0 伴侣仅 darwin-arm64（Makefile 无 GOOS 交叉目标，与 README 声称 macOS/Linux/Windows 不符）；NetSight v0.2.0 资产与 SHA256SUMS 无 Windows exe（PR 分支已有交叉编译与真实 Win11 采样证据但未发版）；HoloVoice Mac 包是裸 tar.gz 单二进制，不含 Python ASR worker/launchd/安装脚本。
- 缺口：商店/Vibe Lab/比赛要求可验证的长期发布签名与版本一致性；换正式证书后与现 debug 侧载包签名不一致、升级需卸载（需用户选时机）；无 tag 触发的可复现发布。
- 补做方案：
  1. 用户生成并保管个人长期 keystore（放 `~/.config/spacepro/` 或密码管理器，**绝不入库**）；CI 用 GitHub Secrets 注入或提供本地 `scripts/release.sh`。
  2. 五仓 + 示例仓新增 `.github/workflows/release.yml`（tag 触发：全测→assembleRelease+签名→apksigner `--print-certs` 记录→三平台/四平台伴侣交叉编译→SHA256SUMS→`gh release create`）；Android CI 补 `testDebugUnitTest/lintDebug/assembleDebug` 与 16KB/R1001 断言（当前 kit CI 无 Android job，四应用 Android CI 只跑 debug 任务）。
  3. 语义化 bump 并对齐：建议 GazeDrop v0.2.0、HoloVoice v0.3.0（vc2+）、NetSight v0.3.0（vc3）、Neon v0.2.0、kit v0.4.0；daemon 用 `-ldflags` 注入 version/commit（现 `gazedropd --version` 恒 0.1.0 且二进制无 vcs.revision）。
  4. 补全资产：GazeDrop linux-amd64/arm64/windows-amd64 伴侣；NetSight `netdeck-bridge-<ver>-windows-amd64.zip`（exe+README+许可）与 darwin-amd64；HoloVoice Mac 服务包含 daemon+local_asr worker+LaunchAgent+安装脚本。
  5. 签名切换窗口与卸载/回滚路径写入 `docs/AGENT_ONBOARDING_PLAYBOOK.md`；旧 debug 包与回滚 APK 台账保留。
- 建议执行者：**Codex**（五仓 CI/发版主写，与其 PR 收口同线）；**Claude** 可先交付 release workflow 模板与版本对齐补丁（独立分支）；**用户** 决策签名策略（自建 keystore vs Vibe Lab 云签名）并保管密钥、授权合并/发版。

### OA-05 30 分钟无崩溃 soak 与真机前台验收流水线（`partial`，赛规硬指标无证据）

- 出处：`[AGY#60][AGY#66][AGY#67][AGY#68][AGY#72][AGY#80][AGY#81]`；`[AGY#72][AGY#75]`（多角度真机评审）；关联 `T17/T18/T20/T57`、BOARD W23–W26。
- 证据：GazeDrop 参赛草稿自认缺参赛版本连续 30 分钟记录；设备 `/data/anr` 有三个 `com.example.persona.spacepro` LaunchActivity ANR（12-03 输入超时）；全矩阵无结构化 soak/长测报告。03:46–03:49 十二包静默安装回执均未启动 UI；QA 树 gameplay 录像多为 720p/桌面/离屏。kit 已有真实 CLI 原语（`spacepro xr capture-shot/capture-video/soak-test`、`system support-bundle/verify-apk`、`internal/adb` 封装、无线四层 bootstrap），但缺入库的一键 accept 流水线；Claude 泳道 `pico-kit-claude-app-lifecycle/internal/app/app.go`（165 行未跟踪）已起头 install/launch/stop/uninstall/grant + accept，未接线；`scripts/device-smoke.sh`（T18）不存在；权威台账（`install.jsonl` 35+30 条、`device-verification-final.json`、各回执）在 `~/Downloads/PICO-XR-QA-2026-12-0{3,4}`（权限 600/700、未入 git、含未脱敏素材），`docs/device-evidence/` 不存在；BOARD 无逐应用验收矩阵。无线 15555 与 USB 双隧道同版对照缺失（12-03 无线 swarm 跑通过安装/启动/录屏，12-04 批次未逐笔标 transport）。
- 缺口：无可复现的 build→sign→install→launch→screenshot→record→log→soak→脱敏报告流水线；最新包零前台复验；无 30min 崩溃/ANR/帧率/内存/热报告；预约窗口 SOP 缺失。
- 补做方案：
  1. Claude 收口 W23 `spacepro app`（list/install/launch/stop/uninstall/grant/version）与 `app accept`（16KB/ABI→apksigner→按 `--transport usb|wireless|lan` 安装并写 JSONL 台账（包/版本/VC/SHA 前 12/签名者/transport/时间）→解析 LAUNCHER→启动等 ResumedActivity→capture-shot/short-video→30–300s soak→logcat 崩溃过滤+`dumpsys` 热/内存→生成 `docs/device-evidence/<app>/<ts>/report.json+md`）；补 `scripts/device-smoke.sh` 与 Makefile `device-accept`（`--dry-run`、非 TTY 不挂起、`bash -n`/单测/race 绿）。
  2. 写「约 5–10 分钟窗口请求模板 + 窗口内操作清单 + 结束切回 PICO 互联 RemoteDisplay 并核对两路三屏订阅/焦点」SOP；补 `app uninstall` 与 rollback 路径文档。
  3. 用户给一个不打断三屏的窗口（或授权后台+一次加屏），对 OA-02/03/15/19/20/22 修复后的冻结 RC 逐应用跑冷启动+核心流程+30min soak（可 Maestro 流程或应用内自检），产出 Passed/崩溃/ANR/p50-p95 帧/温度/电报告；Persona 三 ANR 建 issue 复验。
  4. 把 QA 树台账/清单/精选截图脱敏（序列号、私网 IP、设备名、二维码、家庭信息）后归档进 `docs/device-evidence/`，大视频走 GitHub Release；BOARD 新增逐应用真机验收矩阵（经 autosync 落库）。
  5. 同一测试图案做 USB vs 无线隧道同 SHA 对照（帧计数/码率/中断）。
- 建议执行者：**Claude**（流水线脚本/报告模板/证据归档/BOARD 矩阵，本泳道可独立交付 PR）；**Codex**（设备操作 lane 与 QA  harness 上下文）；**用户**（时间窗授权、佩戴验收）。

### OA-06 1080p 实机 showcase 不达标且媒体错配：4–10 秒短片、两个 Release 视频互换、无完整真实闭环（`partial`）

- 出处：`[AGY#60][AGY#73][AGY#75][AGY#76][CODEX#26]`；`[AGY#63][AGY#75]`（对外演示/参赛）；关联各仓 `docs/CONTEST_SUBMISSION_KIT.md`、T17。
- 证据：四个 Release mp4 经 ffprobe+抽帧逐张核验为真机头显画面且有隐私打码，但时长 4.32–10.33s；**NetSight 的 showcase 内容是 GazeDrop 雷达/Agent 弹窗，GazeDrop 的 showcase 内容是 NetSight 战术网格/向导**（哈希与各自 SHA256SUMS 一致，证明资产上传时互换）；HoloVoice 5.67s 全为「正在聆听」占位态+伴侣 QR 弹窗，无真实字幕/译文；Neon 10.3s 为 2D 空间面板窗口画面（非双目沉浸），无潮汐邮路。各 CONTEST_KIT 规划的 2:45 分镜成片不存在，清单却把数秒片勾选为「Real on-headset demo MP4」；四个 README 无 YouTube/B 站链接；六示例无入库头显内完整演示；QA 树录像多为 1280×720/1000×640/819×480 或桌面/离屏捕获（文档诚实标注）。
- 缺口：验收要求与赛规需要 <3 分钟、与当前版本一致、体现 VR/透视/立体的真实实录；媒体需随版本刷新并脱敏、链接公开可访问。
- 补做方案：
  1. 按各仓 shotlist 写可执行录制脚本（含分镜、操作节拍、脱敏检查、字幕标注），用头显原生录屏或授权 adb screenrecord/ego-qa 无头采集 1080p/60：GazeDrop（系统分享选图→Mac 同意→打开校验→反向先拒绝再保存→双端回执→Agent 上下文 E2E）；HoloVoice（飞行模式离线→两人中英对话出分人标签字幕→双语翻译→声纹注册→导出 SRT/MD→手机伴侣）；NetSight（向导→雷达真实设备→凝视 dwell 环→视频窗出真实画面→Hold-to-Breach 控制→gazedrop://beam 移交）；Neon（三路线+沉浸 VR/MR 会话+结算）；六示例各 30–90s 核心循环。
  2. 先更正互换的两个 Release 资产（重新上传正确文件 `gh release upload --clobber`、更新 SHA256SUMS 与 README 引用），替换 HoloVoice 空片与 Neon 窗口片。
  3. 素材过 `zero-leak-audit` + 人工 contact sheet 脱敏（配对码/IP/设备名/序列号/家庭环境）；仓库 `docs/media/` 只放精选帧与短 webp，长视频放 Release；README/PR/投稿素材回填 B 站/YouTube 链接。
  4. 建立「版本发布必须刷新媒体」的 release checklist 与 PR 模板勾选项。
- 建议执行者：**Claude**（录制脚本、抽帧核验、脱敏、剪辑说明、上传材料与多视角文案，Haiku 可批量做 contact sheet/字幕）；**Codex**（设备录制链路与应用内状态配合）；**用户**（佩戴/真人语音/时间窗）。

### OA-07 NetSight 三类以上真实视频源闭环：代码底座真实但现场零出画，帧率/协议/重连不达标（`partial`）

- 出处：`[AGY#71]`（Hack 显示器/电视/摄像头、协议全覆盖）；`[AGY#60][AGY#63]`（招牌交互）；关联 OA-02、OA-09。
- 证据：原生 `HardwareVideoPlayer.kt` 用 Media3 1.5.1（ExoPlayer RTSP/HLS/UI，无 WebRTC/FLV 依赖），RTSP 强制 TCP+5s 超时+低延迟 LoadControl，出错降级 MJPEG；Go bridge 约 1.68 万行，`stream.go` 有 MJPEG 中继（真实帧中继测试断言 3 帧、`TestNonVideoDeviceReturnsHonestErrorNotProceduralFakeJPEG` 守护零假帧）、ffmpeg 转码、AVFoundation Mac 屏幕采集+screencapture 兜底；ONVIF/HA camera_proxy 真实。但：
  - 运行桥接（PID 97175，`:9477`）health `configured_count=0`，`~/.config/netsight-bridge/` 无 credentials.json；缓存 11–13 台真实 LAN 设备中无摄像头、无 webOS/tizen，电视仅 2 个 AirPlay 待配对项且 `has_video=false`。
  - 实测 `GET /api/v1/devices/local-host/snapshot.jpg` 返回 503 `video_source_unavailable`（运行桥接上下文无屏幕录制权限）。
  - MJPEG 全链封顶 15fps（bridge ffmpeg `-r 15`、ServeMJPEG 默认 15、Android 客户端固定 fps=15），低于 ≥30fps 目标；Media3 直连路径无真实流 fps 证据。
  - Android 无 WHEP/WebRTC 客户端；bridge `DeviceNode.whep_url` 全代码无赋值点，Web `LiveDeviceFeed` WHEP 分支条件永不成立；Media3 RTSP 模块无 rtsps/TLS（RTSPS 仅靠 bridge ffmpeg→MJPEG）；OBS HTTP-FLV 在头显只经 bridge 转 15fps MJPEG。
  - 电视画面链路基本未实现：webos/tizen 适配器只有 SSAP/Tizen WS 配对与控制（音量/电源/启动应用），不产生视频；AirPlay 仅探测/控制，bridge 不是接收端。Windows 屏幕采集未实现（捕获分支硬性 `GOOS=darwin`；今日 Windows 伴随端只采 CPU/内存）。
  - 可靠性：Media3 出错仅一次性降级无退避重试原 URI；MJPEG 拉流协程 `runCatching` 吞错且 EOF 后不自动重启；视频面无专属断流状态/重连计数/最后帧年龄。
  - 无任何 NetSight 视频源真机录屏；Release 4.3s 片无视频窗内容。
- 缺口：验收要求 ≥3 类真实源（IP/ONVIF 摄像头、LG/三星电视、Mac/Windows 屏幕）头显实时出画、≥30fps、断流重连、每类录屏证据、零假帧（代码层已满足，证据层未满足）。
- 补做方案（按环境最近顺序）：
  1. 先修 Mac 屏幕类：在已授予屏幕录制权限的 shell/LaunchAgent 中重启 bridge，curl 验证 snapshot 返回真实 JPEG；把 avfoundation/relay 与 ServeMJPEG/Android fps 常量 15→30，补帧时间戳与 fps 统计。
  2. 摄像头类：LAN 找真实 ONVIF/RTSP 摄像头；无现成设备时用 MediaMTX+OBS/手机推 RTSP 做受控链路夹具（文档明确标注为链路夹具），经 `/api/v1/hubs/onvif` 配对取 StreamUri，头显 Media3 TCP 硬解，logcat 抓 ExoPlayer 帧统计，记录 ≥30fps/首帧延迟并录屏。
  3. 电视类：盘点 LG/三星型号；优先电视自带 RTSP/DLNA/摄像头类应用；否则用 HDMI 输出→USB 采集棒→Mac（avfoundation）或 Windows（gdigrab/WGC）接入 SourceConfig，作为「看到电视真实画面」的真实链路并在矩阵注明采集棒方案；webOS/Tizen 控制保留为 Hack 菜单。
  4. Windows 类：bridge 加 `gdigrab -framerate 30 desktop`/Windows Graphics Capture 源，Windows 伴随端加 stream 能力并真机验证录屏。
  5. 协议补齐诚实化：为支持 WHEP 的设备（HA/MediaMTX）填充 `whep_url`；Android 引入 WebRTC 客户端或经 WebSpatial 运行时验证 Web 端 WHEP；RTSPS 评估注入 SSLSocketFactory 或统一走 bridge；FLV 维持转码升 30fps。
  6. 可靠性：HardwareVideoPlayer 错误退避重试（2/5/10s×5）后降级；MJPEG job 异常/EOF 带退避自动重启；视频状态条显示 CONNECTING/LIVE、分辨率、实测 fps、最后帧年龄、重连次数；relay 过期/重启事件经 WS 暴露；补 Robolectric/接口抽象测试。
  7. 每源一条脱敏录屏 + 矩阵行（协议×源类型×设备×帧率×录屏路径×日期×验证人）。
- 建议执行者：**Codex**（netsight-mr 主分支与 bridge 上下文）；**Claude** 可在独立分支做重连/状态条/测试与录屏脚本、Haiku 批量整理协议矩阵；**用户** 授权 macOS 屏幕录制、提供摄像头/电视型号与网络可达性、Windows 机配合。

### OA-08 NetSight 智能家居协议闭环：HA/米家/Matter 代码真实但用户真实环境零配对零控制（`partial`）

- 出处：`[AGY#71]`（打通 Home Assistant、米家/MIoT、Matter「能打通的都打通」；用户曾评「支持的还是太少了」）；关联 OA-02、OA-09。
- 证据：bridge 适配器真实且测试全绿：`homeassistant.go`（791 行，REST+LLAT、/api/websocket 鉴权与 state_changed 订阅重连、camera_proxy，覆盖 light/switch/climate/media_player/lock/scene/camera 多动作）；`miio.go`（374 行完整 miIO 二进制：hello/MD5+AES-128-CBC/握手/get_properties/set_properties/MIoT-Spec-V2，httptest+UDP 回环假米家测试）；`matter.go`（426 行 python-matter-server/matter.js WS 客户端，read_attribute/OnOff/Level/DoorLock）；另有 ONVIF/webOS/Tizen/CastV2/AirPlay/macOS Host/SSH/ADB/WOL 共 12 适配器注册进动作引擎；Tier≥3 动作强制 1.5s Hold-to-Breach confirm_token 与 RAM 预算。两端都有六类 Hub 配对表单（`OnboardingWizardView` Stage2、Web `BridgeConnectView`）。但运行态 `configured_count=0`、无 credentials.json；网络探测不到 HA（8123）/Matter（5580）/相关容器；Codex 全部会话中 HA 地址 only 为 UI 默认占位；无任何 miio/HA/Matter 配对日志、截图、录屏；当前 PR 面板包在头显上根本不可达 Hub 表单（OA-02）。Matter 无 commissioning（仅连接外部已 commission 节点的 WS 客户端，无配对码/commission_with_code）；米家只能手填名称/IP/32hex token 逐台添加，无 UDP 发现选择器、无 token 获取指引；README 协议矩阵无「真机已实测/仅协议实现/不支持」三态列且在 PR 分支被折叠进 `<details>`。
- 缺口：验收要求用用户真实 HA/米家/Matter 完成发现→配对→状态读取→控制，灯/电视/插座/开关/空调各至少一例、每协议 ≥3–5 真实能力，混合官方模拟验收并留录屏。
- 补做方案：
  1. 用户确认/提供：HA 实例地址与长期令牌（或授权在 HomeStudio 用 OrbStack 起 HA 官方镜像）、米家设备清单与取 token 路线（推荐 HA 小米 Home 集成 ha_xiaomi_home 透传；或开源 token 提取）、Matter 控制器（无硬件则起 python-matter-server + chip-tool/官方模拟灯 commission）。
  2. 代码补缺口（Claude 独立分支或 Codex 同线）：matter.go 加 commission（`commission_with_code/commission_on_network`、可选 Wi-Fi 凭据）与常驻 node_added/updated 事件回调；Android/Web 加 11/12 位配对码 UI 与轮询；miio 加 UDP hello 广播发现+响应列表选择；新增 `docs/MIIO_TOKEN_GUIDE.md`（两条路线+隐私警告）并在表单/SKILL/i18n 链接；HA 动作补 brightness_pct/color_temp/rgb、climate temperature/hvac_mode、media_player volume/source（每域 ≥3–5 能力）；提交时真实鉴权试连并把 401/超时中文化回显。
  3. 新增 `scripts/acceptance-smarthome.sh` + docker-compose 夹具（HA+python-matter-server+miio 模拟器）跑发现→配对→读→控制→回读，输出 JSON 回执；Go 补录制夹具测试，Android 补关键流程 JVM 测试。
  4. README 恢复正文 `docs/PROTOCOL_MATRIX.md`，每行三态标注+截图/视频链接；破坏性动作保留长按确认与战术预算。
  5. 真机联合验收（趁 bridge 与 LAN 节点在线）：对灯/插座/空调/电视各一次写控制并读到状态变化，Matter 至少一次 commission；脱敏录屏入 `docs/media` 与 Release。
  6. 安全前置：接入真实凭据前给 bridge 补 TLS/绑定建议、token 轮换/revoke、CORS 收敛与 scope 校验复核，凭据只入 0600 store、不进日志/截图/仓。
- 建议执行者：**用户**（真实环境/凭据/写操作授权，不可替代）；**Codex**（bridge 与 PR 主线）；**Claude**（commission/发现/文档/夹具/矩阵，Haiku 批量整理设备能力）。

### OA-09 NetSight 完整新手引导：v0.2.0 四步向导真实跑通过，但当前装机包入口被摘除，且缺视线校准/令牌帮助/持久化/录屏（`regressed` + `partial`）

- 出处：`[AGY#71][AGY#60]`（正式引导取代演示模式、10 分钟连上真实设备）；`[AGY#72][AGY#75][AGY#76]`（首用 3 分钟/可跳过重看）；关联 OA-02。
- 证据：`OnboardingWizardView.kt`（1246 行，4 阶段：LAN 实时雷达/伴侣桥配对/六类协议中枢/钉入现实）真实调用扫描与配对（autoPair/claim，令牌存 EncryptedSharedPreferences）；首装无令牌默认 WIZARD；v0.2.0 dex 已无 SimGrid/Demo Mode（v0.1.0 曾有显式 demo 分支），bridge 测试断言 health 不泄漏 demo_pair_code；12-03 真机证据：`docs/media/onboarding-stage0.png` 中文向导实拍、`optics-hud.png` 真实扫描网格（Q990H/Chromecast、AirPlay 电视、SSH 节点、CPU/GPU 遥测变化）、Mac `sessions.json` 与头显加密 prefs 均有 13:17 配对落盘。但当前 PR 面板包向导不可达（OA-02）；向导内无视线校准步骤（grep 校准/calibrat=0）；Matter 仅 WS URL 单字段；HA/米家令牌裸输入无获取指引；排障仅一行空态；无显式跳过按钮、无 `onboarding_completed` 持久化（只看 bridge token）；无向导 UI/ViewModel 测试；无分步实机录屏（唯一视频是 4.3s HUD）。
- 缺口：验收要求 3–5 步可跳过/可重看交互式引导、10 分钟内连真实设备看到画面或完成控制、含视线校准与失败排查、产品级动效中文文案、无 demo 入口、留存实机录屏。
- 补做方案：
  1. 随 OA-02 落地首启路由与 `netsight_onboarding_completed_v1`（completed/skipped）DataStore/SharedPreferences；设置页与左轨保留「重看新手引导」。
  2. 四步扩五步：新增视线校准（3–5 空间靶点，用 SpatialTrackingController gaze 遥测做 dwell 校验+进度环+重试+「去系统眼动校准」指引，与 GazeOpticsFsm dwell 预设打通）。
  3. Stage2 补 Matter 配对码（OA-08）、HA/米家令牌「如何获取」折叠图文、提交前试连；每步底部定制化排障折叠（同网段/AP 隔离、macOS 本地网络 TCC、Windows 防火墙、bridge 启动、adb reverse/spacepro 隧道、配对码 10 分钟有效期）。
  4. 显式「跳过引导」与末步「完成，进入 NetSight」；AnimatedContent/spring/雷达/触觉音效保持并补 reduced-motion。
  5. 补 OnboardingWizard/Controller 测试（阶段流转、跳过/完成持久化、配对失败回显、hub 反馈、Matter 码校验）；跑 `make test`（Go race + Android 25+ + web 32）与 CI。
  6. 用户窗口内全新安装走查并录完整分步片（首屏向导→校准→雷达出真实设备→配对 bridge→配置一个真实协议→锁定设备出画/控制→钉锚→主界面，≤10 分钟），脱敏入仓。
- 建议执行者：**Codex**（与 OA-02 同一 PR 线收口）；**Claude**（校准交互/文案/测试/录屏脚本可独立分支交付，Haiku 做中英案与排障知识库）；**用户**（全新安装走查与录屏）。

### OA-10 歧路司式任意物体扫描：NetSight 本体无视觉扫描，GazeDrop 旧链路在 PR 被回归删除，后端无可用 VLM（`not_done` / `regressed`）

- 出处：`[AGY#74]`（扫描真实物体→背景信息→联动可操作能力）；与 `[AGY#60][AGY#63]` 招牌体验同 HUD。
- 证据：NetSight 仓无 CAMERA/视觉客户端（Manifest 仅 INTERNET/NETWORK_STATE，已装包 aapt2 证实）；`SpatialTrackingController` 留有 `SpatialMlDetection` hook 与 `SpatialMlRelaxMrStubDetector`（`pollDetections()=emptyList()`，isHardwareBacked=false）且全仓无调用方——纯死扩展点；「义眼扫描」当前指 LAN 设备雷达。GazeDrop daemon 扫描后端真实（六级级联+prompt 要求 entity/category/confidence/specs/lore_tags/detected_text/suggested_actions+脱敏+loopback-only+测试），但运行实例无 VLM/key，实测仅元数据兜底；GazeDrop v0.1.0 曾发货完整相机扫描 UI（TakePicturePreview→分析→档案卡→投送），PR 分支删除（OA-03）；两 Release 视频互换且均无扫描画面；无 candidates 多候选/手动选择/拍照搜索；扫描结果→LAN 设备匹配→SignalActionDeck hack 菜单之间无代码；云 VLM 上传画面无应用内同意/后端选择/默认本地开关；无识别延迟/准确率基准。
- 缺口：真实物体（路由器/摄像头/电视/铭牌/海报）扫描→空间档案卡（名称/规格/背景/OCR/置信度/来源）→低置信未知兜底+候选/手选→自动匹配 LAN 协议进 hack 菜单；隐私默认本地；基准与演示视频。
- 补做方案：
  1. 方向收口：以 NetSight 为该能力原生 HUD 归属（与 LAN Hack 同一体系），复用/移植 GazeDrop `internal/scan` 为 netdeck `POST /api/v1/vision/scan`（或 NetSight 直接调本机 gazedropd）；契约加 `candidates[]`、`latency_ms`、`backend`，prompt 强制低置信返回 unknown+候选；保留 loopback/16MiB/脱敏/零幻觉。
  2. 配置真实 VLM（需用户授权装 Ollama 视觉模型或用自有云 key；云路径默认关且每次显示后端+显式同意）；先用真实路由器/摄像头/铭牌照片 curl 验证识别与延迟。
  3. NetSight Android 加 CAMERA（先调研 PICO Spatial 透视相机帧 API，备选 TakePicturePreview/CameraX+MediaStore 截图并真机验证分辨率）；新增 VisionScanViewModel+ScanDossierCard（玻璃卡/AGSL 准星/中英），在 HUD 与向导并列「义眼扫描」入口；交互为凝视/手柄对准→捏合或 1.5s 触发→档案→候选/手动/重拍。
  4. 实现 `VisionDeviceMatcher`（VLM category+OCR 铭牌+hint→DeviceKind/OUI 规则→对 LanRadarDiscovery 节点名称/型号/IP/OUI 匹配），命中给「匹配局域网设备 X·协议 Y」按钮并展开 SignalActionDeck，复用 Hold-to-Breach；未命中给 ONVIF/RTSP/SSH/ADB 手动绑定。
  5. 隐私页（默认本机、不上传画面；云需开关）；`scripts/vision_benchmark` 对 20–50 真实物体测 top1/top3 准确率与 p50/p95，出 `docs/VISION_SCAN_BENCHMARK.md`（数字实测）；拍 30–60s 真实扫描→匹配→hack 视频；更正互换 Release 资产（OA-06）。
  6. GazeDrop 侧扫描回归交 Codex 按 OA-03 恢复或明确把该能力划归 NetSight 并在 GazeDrop 营销中移除。
- 建议执行者：**Claude**（NetSight 新分支集成与基准/文档，边界清晰可独立交付，关键坐标/集成用 Sonnet）；**Codex**（GazeDrop 回归恢复与 daemon 后端归属）；**用户**（VLM 方案/资源授权、真实扫描目标物、CAMERA 授权与录制窗口）。

### OA-11 GazeDrop 优雅空间进度组件：四步清单已换成真实状态卡片，但视觉仍是朴素静态条，缺动效/取消/ETA/连续八阶段（`partial`，直接回应 CODEX#24「平庸」批评）

- 出处：`[CODEX#24]`（「设计一个优雅的进度条，这么四个 todo list 很平庸」）；`[AGY#74][AGY#56]`；关联 T44、frontend-motion 规范。
- 证据：提交 `64842fc` 已用 `TransferReceiptCard.kt`（TransferReceiptCard/TransferMeter/IncomingTransferCard）+`OutgoingDelivery.kt` 十态（PREPARING/TRANSFERRING/VERIFYING/AWAITING_DECISION/DELIVERED/SAVED/DECLINED/FAILED/UNKNOWN）+web `TransferProgress.tsx` 取代旧四步清单；64KB 分块流式上传、20Hz 进度节流、发送前整文件 SHA、回执按 SHA+字节匹配、2s 轮询决定、失败分类+重试；18 个 JVM 测试 XML 全绿；真实 Web 传 21.3MB PNG（34% 截图）与 14.9MB ZIP 录屏 SHA 一致。但：`TransferMeter`（TransferReceiptCard.kt:149-156）只是 7dp 静态 `fillMaxWidth(fraction)` 渐变 Box，全 Android 主源码无 `animateFloatAsState/Animatable/rememberInfiniteTransition/drawArc`；主题无动效 token；无环形/流线/光效；传输 Job 未保存、无 `cancelOutgoing`、UI 无取消按钮、Web 无 AbortController；只有累计平均速率无 ETA；发现/配对/协商仍是 SendPane 独立区块，卡片发送后才挂载，无单一连续八阶段视图；无 ≥20MB 逐帧平滑/GB 实测（上限 2GiB，PREPARING 整文件哈希无进度，GB 文件会长时间卡「正在准备」）；新 Compose 卡片只有 API35 离屏渲染（合成 256MB 假数据），头显真机 60fps/空间位置/遮挡未验；动效录屏与设计说明在仓库外 QA 树。PR 未决项还包括 web 过期定时器在 sending 时清状态（App.tsx:116）、100ms progress 事件整包丢弃快照（useCompanion.ts:87）、`.part` 孤儿清理（LocalPeerReceiverServer.kt:485）。
- 缺口：验收要求单一连续空间进度视图表达真实字节与全阶段、环形/流线/玻璃光效、60fps、取消/重试/ETA、≥20MB 平滑与 GB 不卡、真机录屏与设计规范。
- 补做方案：
  1. 新增 `docs/design/spatial-progress.md`：八阶段状态机（含取消/失败分支）、MotionTokens（tween 220–320ms、spring damping、60fps 约束）、玻璃材质/环形渐变描边/流线高光、空间布局（单一稳定面板、视野下方/侧方不遮挡、≥56dp 命中、双目一致）、`progressSemantics`+liveRegion、`prefers-reduced-motion` 降级静态条。
  2. 新建 `ui/spatial/SpatialTransferProgress.kt`：Canvas `drawArc` 渐变环 + `Animatable` 对显示 fraction 平滑（数据仍以 20Hz 真实字节为准），环心/副行显示已传/总量、EMA 速率、ETA；流线轨道 `rememberInfiniteTransition` 高光；连续阶段轨+当前光点（可朗读，不回退 todo 勾选）；SendPane 未发送时即渲染 discovery/pairing/negotiation 态并内联 PairingCode，发送后无缝切传输态；收件卡复用。Web 端同构（width 过渡+rAF 平滑+ETA+AbortController）。
  3. 取消/ETA：Controller 保存 outgoingJob，新增 `cancelOutgoing`（取消协程/关流/OkHttp Call，置 CANCELLED+可重试）；API client 支持取消信号；`OutgoingDelivery` 加 `etaSeconds`（速率改 EMA）。
  4. 大文件：发送前 SHA 改带字节回调的流式哈希（PREPARING 显示哈希进度）；补 ETA/阶段映射/取消状态机单测与 Compose 动画测试；修 PR 三个未决项。
  5. 真机：用 21.3MB 沙丘 PNG 与生成 1GB 文件在 Mac 伴侣↔头显实测，采 FrameMetrics/gfxinfo 逐帧进度，验证不跳变/UI 不卡/60fps；录动效片与帧数据入 `docs/media/progress/`，README/PR 引用。
- 建议执行者：**Claude**（独立 worktree 从 PR head 切 `feat/spatial-progress`，frontend-motion 技能 + Haiku 并行方案发散/测试/文案，Sonnet 复核动效与状态机）；或 **Codex** 在 PR#1 续做（需先定 owner，避免双写）；**用户** 给真机窗口。

### OA-12 GazeDrop 系统级 AirDrop 集成度与可靠性：无前台服务/通知、无断点续传、Android 收件不跨重启、分享入口不全（`partial`）

- 出处：`[AGY#74][AGY#75]`（系统分享 Sheet/相册/深链/后台恢复）；`[CODEX#4][CODEX#25]`；关联 OA-11、OA-27。
- 证据：已做好且经真机验证：Manifest 声明 ACTION_SEND `*/*`（LaunchActivity+ExplicitShare 单文件/文本解析+URI 读权限校验+单测）；12-04 真机记录系统 DocumentsUI→长按图片→真实 sharesheet 列出 GazeDrop→送入发送页并预览→选 Mac 配对→四符号→发 41,556B 图片 Mac 接受 SHA 一致；SAF OpenDocument 选择器+图片预览（ImageDecoder 限边 1536/16MiB）；`gazedrop://beam?peer&host&name&port` VIEW/BROWSABLE 深链（dumpsys 回读 Scheme/Authority 确认）+Controller 解析+loopback 严格校验+NSD 匹配，NetSight 生产方已实现并单测；权限最小化（无存储/位置/相机/通讯录，收文件走 MediaStore.Downloads 事务）；回执断连指数退避+RECEIPT_UNAVAILABLE 恢复；Mac daemon 侧 24h 重启恢复（提交 `32332b8`+Q4 验收全场景）。关键缺口（全仓 grep 零命中 `<service>/FOREGROUND_SERVICE/Notification/WorkManager/WakeLock`）：传输跑在 Controller 单例 Main scope，进程被杀即丢；OkHttp 单流 POST 无重试/分块/Range/续传；Android 收件待决仅内存 StateFlow+`cacheDir/gazedrop_pending`（README 自认退出前须处理），与 daemon 恢复不对等；Manifest 无 ACTION_SEND_MULTIPLE（相册多选静默无反应）、无 ACTION_VIEW content/file MIME 过滤器（「打开方式→GazeDrop」不存在）；LAN 深链忽略 port/host 直连（fallback 只按 peerId），NetSight web 链接不带 port；深链无端到端真机回执；后台/熄屏/断连矩阵零证据；收到图片只落 Downloads 不进系统相册、应用内无收件查看器；头显常驻 Clash TUN，LAN 直连未在后台矩阵验证。
- 缺口：验收硬条目「前台服务通知、后台/熄屏/短暂断连传输继续或恢复、多文件分享、打开方式、深链真机」未达成。
- 补做方案：
  1. 新增 `platform/TransferForegroundService.kt`（`foregroundServiceType="dataSync"` + 权限 + 通知渠道，常驻通知显示文件名/字节/速率/进度/取消 Action；收发两侧都启动；settle 后 stopSelf；PARTIAL_WAKE_LOCK）；传输协程迁 Service 管理的 SupervisorJob+IO scope。
  2. 可靠性分层：最小版 OkHttp 3 次指数退避（可重放请求体重开 InputStream）；完整版协议 v2 分块（POST /transfers 得 transferId，块 1–4MiB + X-Chunk-Index/Content-Range/块 SHA，接收端按偏移追加+journal 落 filesDir，断线 GET offset 续传，末块整文件 SHA 后入 consent），保留 v1 兼容。
  3. Android 收件 journal（transferId/peer/session sigil/暂存路径/决定/24h 过期），Application/Controller 启动恢复完整文件到同意门；补 `.part` 孤儿与未决上传清理（cubic P2）。
  4. Manifest 加 SEND_MULTIPLE 与 ACTION_VIEW（image/video/audio/application/text MIME 组）；ExplicitShare 多文件队列/多文件同意单；LaunchActivity 处理 VIEW content；补多选/View 单测与 Manifest 组件测试。
  5. 深链 LAN 有 host+port 时构造直连 IdentityCard 或把 port 带入匹配；NetSight web client 补 `&port`；真机 `am start` 与 NetSight 按钮各验一次。
  6. 真机矩阵（用户窗口）：200MB+ 收发双向，场景=切后台/切 PICO 互联或 Clash、自动熄屏/proximity 睡眠、Wi-Fi 断 10–30s、杀进程；断言 FGS 通知、续传/重试、SHA 一致、通知消失；录屏入仓；固定验证局域网网段未被 TUN 劫持。
- 建议执行者：**Codex**（PR#1 活跃线，FGS/协议与评审线程同批）；**Claude** 可在独立分支先交付 SEND_MULTIPLE/VIEW/深链/测试与 journal 设计，Haiku 补异常路径测试；**用户** 授权窗口与网络场景配合。

### OA-13 GazeDrop「看一眼即投送」最新组合的真机双向验收未闭环（`partial`，历史旧组合已验）

- 出处：`[AGY#74][AGY#56][AGY#66][AGY#80][CODEX#25]`；`[CODEX#4][CODEX#25]`（Unicode/回执/端口）；关联 T46。
- 证据：核心愿景的历史真机证据扎实：`State/build.json` 的 `previous_live_acceptance`（source `b8692ee`）记录物理 PICO Space Pro 双向 41,556B、SHA `b358420f…` 一致、UTF-8 中文文件名「梅斯基特沙丘.webp/死亡谷沙丘 · 回传.webp」、双方决定可见、拒收文件不存在、20 次稳定转发/95s/3 次租约续期；00:52 真实入站 `沙丘共享-1204.webp`；设备 `/sdcard/Download/GazeDrop` 实有回传 WebP 与验收 PNG。Mac 端口架构经独立复核在线且唯一（9499 owner web/API=PID 12043 运行 `gazedropd-109514219413`；24997 peer-only relay；24998 adb forward；adb reverse 头显 9499→主机 24997；三个 LaunchAgent 常驻；配对 prefs 跨升级保留 peer_id）。但最新组合（Mac `109514219413` 含 text_excerpt + 头显 APK `2d00b4a1`=PR head 2693df6，03:47 装入）从未启动（`pidof` 为空、`deviceUIStarted=false`），无最新双向实测；CODEX#25 的 5 分钟窗口被用户明确推迟（「我还在用，保留三屏」）；凝视选设备的新 StableEyeAim（4 帧/140ms/命中锥/歧义检测）只有代码与离屏/单测，无佩戴验证；无 ≥1GB/弱网/跨网段证据；`/api/v1/peers` 返回的 self capabilities 缺 `text_excerpt`（server.go:320 只在 handleSelf 追加）小缺陷已复现。
- 缺口：验收要求的「发现≤5s、凝视 1–2s 环、双向含中文/特殊字符与 ≥10MB、Agent 摘录、SHA/回执/落盘、中断恢复、录屏」需在当前冻结版本上由佩戴者闭环；T46 双人/双设备场景缺第二设备。
- 补做方案：
  1. 先修 `server.go` peers 能力列表不一致（一行：Registry.Self() 后同样 append TextExcerptKind 或在 Registry 初始能力含之），补测试。
  2. 预约用户约 5–10 分钟窗口（SOP 见 OA-05），用已装 `2d00b4a1`（或 OA-04 签名 RC）与线上伴侣走：NSD 发现≤5s→凝视/选择目标（录 dwell 环/防抖/高亮/取消/光束动效）→四符号核对→双向各传「沙丘照片 最终版.png」类含空格/中文括号/Emoji/超长名文件、≥10MB 与一个 Agent 上下文摘录→核对文件名/大小/SHA-256/十态回执/落盘→先拒绝一次验证持久化→伴侣重启后 24h 记录可查。
  3. 加测 ≥20MB 平滑（OA-11）、1GB（流式哈希后）、弱网/中断恢复（OA-12）、跨网段无 mDNS 时隧道兜底提示。
  4. 录屏+截图+脱敏 JSON 写入 `docs/device-evidence/gazedrop/<ts>/` 与仓库 `docs/media/`；更新 INTENT_MAP 私有台账 B5.1/B5.2/B5.7/X19（私有笔记不入公开仓）与 README/PR 验证段。
  5. 有第二台头显/手机时执行 T46 两机符号配对；否则用双 Mac daemon+手机伴侣模拟并如实标注。
- 建议执行者：**Codex/Claude**（执行与取证，设备写操作需授权）；**用户**（窗口、佩戴、必要时第二设备）。

### OA-14 图标与素材工程闭环：GazeDrop 新图标六方案无选型未集成，HoloVoice/Neon 跨端不一致且密度桶缺失（`partial`）

- 出处：`[CODEX#9][CODEX#26]`（GazeDrop icon 多方案竞争全端一致）；`[CODEX#2][CODEX#3][CODEX#5][CODEX#7][CODEX#29][AGY#74][CLAUDE#1]`（素材/版权/组件）；关联 T47、W12。
- 证据：PICO R1001 三层图标体系在六交付物均接线（`icon_3d_layer_0..2.png` 1024²+SDF+`drawables_3d.xml`+Manifest meta+`mipmap-anydpi-v26`）；GazeDrop 图标工程最完整（`brand/gazedrop.svg` 原创源稿+README+`derive_icon.py`+`SpatialIconDistance.java`+`LauncherIconTest.kt` 断言+web favicon/192/512/apple-touch）；Persona 复用官方 artwork 是标杆（commit `8be33bbc`，像素一致+THIRD_PARTY_NOTICES）；Neon 有真实 CC0 闭环（coaster-world CREDITS 逐项 Poly Haven+Blender 重建脚本+Three/Lucide 许可）；`~/Developer/Personal/pico-asset-library` 已备 1.5G 治理素材（Kenney 31 包/17,544 manifest、ambientCG 30 套、Khronos 15 模型、Quaternius、OFL 字体、Freesound 50、cyber-fan 照片/HUD kit）。缺口：GazeDrop 重做候选 d1–d6 在仓库外 `pico-design-lab/gazedrop-icon/`（d1 眼睛波纹/d3 蓝箭头双环/d6 水滴眼+进度环等，RATIONALE 诊断旧图标小尺寸糊成蓝灰），**无选型结论、未拷入仓、未跑 LauncherIconTest、未出包**，头显仍是用户评价「太丑」的旧收件槽图标；HoloVoice Android 图标（深蓝环+音柱+字幕气泡）与 web `favicon.svg`（五色均衡器）是两套标识，web 缺 192/512/maskable PNG 与 apple-touch，Android 无 SVG/Blender 源稿与 credits；Neon 是四应用唯一缺 `mipmap-anydpi-v26` 自适应图标的，1024 构图过满，16/32px 目视糊成色块，favicon 同源过满；六工程 res 下普遍只有 `mipmap-xxxhdpi`（且放 1024 大图）+anydpi，缺 mdpi~xxhdpi 规范密度集；四个主应用根级无 ASSET_CREDITS（仅 orbit-courier 范本与 Neon 单路线 CREDITS）；asset-library 根无 INDEX，Freesound 50 文件逐件许可未清（含 CC-BY-NC 风险）、audio/cyber-fan 无 LICENSE_NOTES；已购私有 `Boulea7/affectui-components`（116 React 组件）全项目零引用、本机无克隆、原始许可未审计；资产库零项目引用。
- 缺口：验收要求商店级 icon 经多方案两轮迭代、全端一致、小尺寸可辨、源文件与全密度导出、ASSET_CREDITS/SBOM 与商用边界、成熟素材实际接入。
- 补做方案：
  1. 用户对 GazeDrop d1/d3/d6（或新方案）拍板；选定后以 SVG 为单一真源走 `derive_icon.py`+官方 SDF 工具生成三层/SDF/自适应/monochrome，导出 mdpi~xxxhdpi（48/72/96/144/192）与 Play 512、macOS Dock/菜单栏、favicon 16–64、web 192/512/maskable/apple-touch；跑 `LauncherIconTest` 并加 16/32/48/64 小尺寸对比度/像素方差断言；重新出包并在头显应用库实拍/用户肉眼验收。
  2. HoloVoice 以现有 Android 主标识反推/重绘 SVG 真源，统一重做 web favicon 与 PWA 图标、补全密度桶与源稿；NetSight 统一 favicon 简化稿与 adaptive 层；Neon 补 `mipmap-anydpi-v26/ic_spatial_launcher.xml`（108dp 画布/66dp 安全圆/monochrome）+密度导出+小尺寸测试，简化构图；Persona 补密度桶。
  3. 建 `pico-asset-library/ASSET_INDEX.md`（来源 URL/作者/SPDX/商用署名 NC 边界/抓取日期/校验）；Freesound 逐件核许可，CC-BY-NC 移入 learning 区；补 cyber-fan/audio LICENSE_NOTES；为每应用根新增 `ASSET_CREDITS.md`（抄 orbit-courier 范本：icon 源稿/导出链、3D 层/SDF、字体、音效、模型、贴图、第三方组件、改动与重建命令+SHA），并在 CONTEST_KIT/vibelab 加链接与自检项。
  4. affectui：用已登录 gh 克隆私有仓到工作区（不入 node_modules），先逐组件核原始许可，仅把 MIT/Apache/可商用子集以带声明 vendored 或 token 映射接入一个试点（建议 GazeDrop 同意/收件卡或 NetSight 配对面板），出前后对比；许可不清只借鉴交互自研；仓保持私有。
  5. 把 asset-library 的 CC0 素材实际接入 Neon/NetSight（Kenney coaster/Quaternius 城市场/ambientCG/PBR 与清许可音效）并回写 CREDITS。
- 建议执行者：**Claude**（图标导出工程、密度桶、测试、ASSET_CREDITS/INDEX/许可清洗、affectui 审计与试点，Haiku 批量核许可/导出/生成对比图，Sonnet 复核视觉）；**Codex**（应用仓合入与出包，避免同分支双写）；**用户**（图标选型、商用素材署名选择、头显应用库目视）。

### OA-15 HoloVoice 第一性需求：说话人下方/身旁实时分人字幕——锚定未接线、核心效果零真实语音成功证据（`partial`，验收级 `not_done`）

- 出处：`[AGY#62][AGY#71]`（多人方位对话、说话人分离、空间锚定、WER/轮次≥90%、≤1s 延迟）；`[AGY#62][AGY#71]` 与用户旧评「还是太拉了」；关联 OA-16/17/18。
- 证据：工程底座真实且厚：HoloVoice 主端约 1.2 万行 Kotlin+1266 测试行+5439 web/engine；三容器（主 HUD、960×700 字幕导出窗、Immersion MR Stage）；`SpatialAnchorEngine.kt` 有 OneEuroFilter3D（minCutoff 1.1Hz/beta 0.35/2cm 死区）与 jawOpen-VAD 关联；`SpatialMrCaptionsView.kt` 四种锚定模式（人脸舞台/凝视钉锚/环形座位/边缘 HUD）均为真实 Compose 分支；`CameraFaceTrackSession.kt` 是真实 Camera2+Android 硬件人脸检测（但代码未用 SpatialML，文档「SpatialML/face」措辞夸大）；离线模型真实落盘（ten-vad 324K、silero 2.2M、CAM++ 27M、SenseVoice 237M 多语、X-ASR 480ms 流式），sherpa-onnx 静态 AAR 38M；Mac daemon+Python worker 在跑（:9488/:9489/:9490，health connected、backend=sherpa-onnx、embedding_dim=192）；CLI `spacepro captions` 经实测 NDJSON 信封可用（但 mock SSE）。**致命缺口**：Mac 生产库 `holovoice.db` 只读查询 speakers=0/aliases=0/transcript_segments=0、health segments_count=0，daemon 启动后零真实写入；核查期抓真实事件流 6 秒无 caption；唯一 showcase 5.67s 全空闲占位无字幕（抽帧核实）；QA 验收 JSON 的译文是合成 233Hz 音频夹具注入；`SpatialAnchorEngine` 的坐标**没有接到多说话人字幕卡渲染**（Full Stage 遍历 in-FOV speaker 的链路未闭合）；自动说话人锚定依赖 VST 相机 Camera2 人脸 landmark，PICO 是否向第三方暴露人脸关键点无验收记录；装机 debug 包（`32792432`=HEAD `4b3400c`）03:47 装入后从未启动；RECORD_AUDIO/CAMERA/EYE/HAND/SPATIAL 权限 granted。
- 缺口：验收要求 2–4 人真实房间多方位对话，字幕以标签锚到对应说话人头部/下方、分离标注「我/对方 A/B」、OneEuro+死区+方位/唇动辅助稳定不飘、手动兜底、真实噪声 WER 与轮次正确率≥90%、流式延迟≤1s（云实测）、标点、玻璃可读不遮挡、多人录屏与指标。
- 补做方案：
  1. 接线锚定渲染：把 `SpatialAnchorEngine` 输出的说话人 3D 位姿/平滑轨迹接到 `SpatialMrCaptionsView` Full Stage——按 CAM++ 声纹+VAD+（可用时）Camera2 人脸/方位关联 speaker，为每个活跃 speaker 渲染独立空间字幕卡（姓名/标签+原文+译文），OneEuro+死区+丢失保持/重捕；提供「手动指定字幕位置/钉锚/环形座位/边缘 HUD」兜底与切换。
  2. 先做设备能力探针（授权窗口）：验证 PICO VST Camera2 是否返回人脸 landmark；不可用则把 AUTO_FACE_STAGE 明确降级为声源方位+凝视钉锚/座位模式，修正所有「SpatialML」夸大措辞，或接入 kit `examples/spatialml-litert` 真实 SpatialML 深度/感知管线。
  3. 真实评测：用 2–3 人中英交替、不同方位、居家/办公噪声录制 ≥3 段（每段 3–5 分钟），跑「麦克风→VAD→X-ASR/SenseVoice→CAM++ 分人→锚定→字幕」全链；人工转写，出 `docs/EVALUATION.md`：分说话人 WER/CER、轮次标签正确率（目标≥90%）、端到端延迟 P50/P95、锚点漂移/误串人率、噪声分档；数字必须实测。
  4. 拍 30–90s 多人对话样片（含 ME/Speaker A/B 标签、锚定移动、双语），替换 5.67s 空片并入 Release/README（OA-06）。
  5. 连续 30 分钟真实对话 soak（队列堆积/内存/麦克风释放，OA-05）；修 PR#1 的 37 条线程中字幕状态机/麦克风所有权/通知权限等实质项。
- 建议执行者：**Codex**（holovoice-xr PR 分支单一写入，锚定接线与状态机）；**Claude**（评测脚本/指标模板/基准与多视角评审，Haiku 做转写对齐与批量评分）；**用户**（组织 2–3 人真人对话、佩戴与授权录屏、相机能力确认）。

### OA-16 HoloVoice 实时翻译与离线链路：实现完整、引擎探针可用，但缺真人跨语言 E2E、基准与文档订正、运维固化（`partial`）

- 出处：`[AGY#71]`（中↔英/日、扩展韩、双语对齐、可插拔、离线可用）；`[AGY#62][AGY#71][CODEX#6]`（多元算力）；`[AGY#71][AGY#62]`（无网一等路径）；关联 DW-2。
- 证据：Android `ClausePrefixTranslator.kt`（491 行）支持 LOCAL_LLM(HY-MT/Ollama/MLX OpenAI 兼容)、OpenAI、豆包 Ark、DeepL（含 fx）、CUSTOM、AUTO、OFF；子句边界切分、已闭合子句锁定不重译、不稳定尾句节流、256 条 LRU、isFinal 整句定稿、`probeTranslator` 精确核对模型 id 零假阳性、失败保留原文；接线到全部 ASR 路径与四个双语渲染视图；配置存私有 SharedPreferences（无硬编码密钥）。Go `translator.go`（717 行）同构六后端+缓存+热切换；`scripts/spacepro-offline-translator.py`（274 行）固定 llama.cpp/HY-MT SHA、许可门控、flock、验活。11 个 JVM 测试与 Go translate 测试通过；CI 绿。真机 HY-MT 服务在 loopback 8080 运行，独立 8 探针中/英/日/韩质量自然（短句 0.49–0.71s、整句 1.69–2.59s、冷首 prompt 1.6s+，生成约 18–19 tok/s，配置 `-t 3 -ngl 0`）。缺口：无 App 内真人跨语言端到端与样片视频；`docs/OFFLINE_MODELS_AND_LATENCY.md:84` 称子句翻译 120–320ms 与实测不符且无方法学；云后端无凭据零实测、Mac daemon translator=unconfigured、Ollama 未运行；UI 无手动源语言（仅自动），zh/en 同语言自动翻转但选中态不更新、ja/ko 同语言直接不译，Android 与 Go 策略分叉；会话期翻译失败被静默吞掉无用户提示；HY-MT 靠手动脚本启动、非开机自启，头显重启后默认路径失效；HY Community License 排除韩国/欧盟/英国，韩语端侧分发有合规隐患；双语仅上下堆叠，缺译文显隐/字号/位置/复制与人工评分。
- 缺口：验收要求真实跨语言对话质量/延迟样例、按句对齐不丢句、断网本地可用或明确提示、云路径实测、各 tier 对比文档。
- 补做方案：
  1. Claude 新增 `scripts/translation-bench.py`（32–48 条 zh/en/ja/ko 日常句，按同款 system prompt 打 loopback 契约，记录 wall/prompt/predicted/token，出 P50/P95 与质量评分表 `docs/TRANSLATION_BENCHMARK.md`），先把本次探针基线固化。
  2. Codex 订正延迟文档为实测分布并注明配置；对比 `-t 4/6/8` 与 Vulkan/Adreno 后端（纳入脚本校验清单）、stream=true 首 token；评估 Speech+HY-MT 共存内存/热预算。
  3. 语言模型统一：加「源语言：自动/中/英/日/韩」与显式 auto 目标，统一 Android/Go 同语言策略与选中态；翻译改 SSE 流式降感知延迟（保留 clause-commit 锁）；错误经状态通道给「翻译暂不可用，显示原文」轻提示+指数退避+周期 probe。
  4. 真机 E2E（用户窗口）：当前已装包+在跑 HY-MT 无需重部署，用预制跨语言音频或真人跑中↔英/日/韩各一段，录 30–90s 同步双语样片（含飞行模式离线、停服兜底），入 `docs/media` 与 Release。
  5. 离线运维：App 内「启动离线翻译」引导或头显侧可重复 status/start（注明 `/data/local/tmp` 重启后文件在但进程不自动起）；比赛清单加 `spacepro-offline-translator.py status` Ready 检查；韩语按参赛地区决定引擎（换许可兼容模型或云后端+地区门控文案）。
  6. 用户提供自带云 key 时在头显私有配置或 Mac env 实测 OpenAI/豆包/DeepL 各 5 句并回填 `docs/PROTOCOL_AND_PROVIDERS.md`；密钥不入库/日志/截图。
- 建议执行者：**Codex**（翻译状态机/语言统一/PR 线程）；**Claude**（基准脚本、文档订正、样片脚本与评分，Haiku 批量造句/评分）；**用户**（云凭据决策、真人对话、地区合规决定、录制窗口）。

### OA-17 HoloVoice 独立开源交付：CLI/API/鉴权/文档骨架真实，但缺 XR 消费方、skill 未安装、命令文档有误、合规与发布包不完整（`done_weak` 被怀疑论推翻）

- 出处：`[AGY#62][AGY#63]`（公开仓库+CLI/API+XR 消费方+Agent skill+CI/Release/中英 README）；怀疑论复核 `upheld=false`；关联 DW-8。
- 证据：仓库 PUBLIC/MIT、README 21KB 中英对照、`docs/PROTOCOL_AND_PROVIDERS.md` 定义 REST/WS/SSE/NDJSON+Bearer+6 位配对码+SQLite token；`spacepro captions`（kit `internal/captions`，已在 main/v0.3.0）status/speakers/stream/enroll/run + `--ndjson` 经 mock SSE 实测输出完整信封；daemon 鉴权实测 LAN 无 token/错 token 均 401；engine 8 包 Go 测试与 Python worker 7 测试通过；两个 SKILL.md（205+110 行）在仓内。反驳证据：全七项目 rg `holovoice/9488/_holovoice`，NetSight/Persona/GazeDrop/Buffin/OpenLark 零集成，kit examples 无 captions 消费样例；`~/.claude/skills`、`~/.codex/skills` 未安装 holovoice/spacepro；`spacepro mcp tools` 仅暴露 captions_status/speakers 两个只读工具，无 stream；README:250 与 SKILL:170 的 `captions enroll --duration 3s` 实测 `unknown flag: --duration`（正确 `--duration-ms 3000`）；web setupStep1Cmd 只给 `go run ./cmd/holovoice-daemon` 漏 Python worker（:9489/:9490）；仓库无 REFERENCES/THIRD_PARTY_NOTICES（sherpa-onnx/Apache-2.0、ONNX Runtime、SenseVoice/FunASR、CAM++/ModelScope、Silero、HY-MT 许可未署名；「参考飞书实时字幕」仅组件命名无出处链接）；无 release workflow，v0.2.0 Release 的 Mac tar.gz 仅单二进制；Android versionCode=1/versionName=0.1.0 与 Release 0.2.0 错位；PR#1 37 线程未解决。
- 缺口：验收要求至少一个真实 XR 消费方或 Agent 订阅渲染、可照做的 skill/命令、出处与许可清单、含 worker/服务的发布包、版本对齐与 Release 自动化。
- 补做方案：
  1. 修文档/命令：`--duration-ms` 更正 README/SKILL；setup 命令补 local_asr worker 启动；`spacepro captions run` 加 `--bind-loopback`（=127.0.0.1+strict）便捷开关并在 LAN 模式提示 Bearer 强制。
  2. 新增 `holovoice-xr/examples/caption-consumer/`（80–150 行 Python/Node：Bearer/loopback 信任连 SSE `/api/v1/events` 与 WS `/ws/captions`，打印 NDJSON+最简字幕页）；在 NetSight 加 CaptionsPanel（优先 `spacepro captions stream --ndjson` 子进程或直连 WS+token）或在 Persona voice 模块加 HoloVoice provider 适配，各自开 PR。
  3. 新增 `docs/REFERENCES.md`（飞书实时字幕公开功能/帮助链接+galgame 字幕需求出处；sherpa-onnx/k2-fsa、X-ASR/SenseVoice/CAM++/VAD 模型与 ModelScope/FunASR/3D-Speaker 出处、ONNX Runtime、whisper.cpp、OpenAI Realtime、豆包 SAUC、Deepgram 链接与许可）与 `THIRD_PARTY_NOTICES.md`；生成 `docs/ENGINE_LANGUAGE_MATRIX.md` 集中引擎×语言×分人×翻译矩阵。
  4. 把两个 skill 安装/链接到 `~/.claude/skills`、`~/.codex/skills`（或纳入 kit skill 安装流程）；评估 MCP 增加只读 `captions_stream`（max-events/超时）。
  5. 加 release.yml（tag 触发全测→APK+三平台 daemon+**Mac 服务包含 worker 与 `deploy/com.holovoice.daemon.plist`+`scripts/install-mac-service.sh`**）；bump Android `versionCode=2/versionName=0.3.0` 并打 v0.3.0；处理 37 线程后合并 PR#1。
- 建议执行者：**Codex**（PR 收口/版本/Release/消费方合入）；**Claude**（消费示例、REFERENCES/NOTICES/矩阵、命令修复补丁、skill 安装，独立分支）；**用户**（授权安装 LaunchAgent 与 skill、合并/发版）。

### OA-18 HoloVoice 麦克风抢占与扬声器自听/回声的硬件级问题（待复现、修复并向官方反馈）（`not_done` 专项）

- 出处：`[AGY#22][AGY#26][AGY#28][AGY#58][AGY#59][AGY#64][AGY#65][AGY#70][AGY#71]`。
- 证据：本轮 44 条核查中该需求 `v=null`，无专项只读结论；旁证显示 HoloVoice 已申请 RECORD_AUDIO 且 granted、有 `FOREGROUND_SERVICE_MICROPHONE` 权限、代码含音频焦点处理与 enrollment 麦克风所有权（cubic 曾报 enrollment 麦克风泄漏 P2）；设备上 PICO 互联（RemoteDisplay/三屏）与 Clash 并行使用，历史提示词多次记录系统频繁抢占麦克风与自己说话从扬声器外放。
- 缺口：验收要求在 PICO 互联运行、其麦克风开关开/关等组合下稳定采集（正确 AudioRecord 路由/设备选择，含 s60）、回声消除与侧音/监听控制、麦克风占用诊断脚本、`docs/PITFALLS_AND_HARDWARE_BUGS.md` 条目（复现步骤/机型 OS/ workaround/官方反馈单号）、多轮开关 PICO 互联不丢麦、向官方反馈。
- 补做方案：
  1. Claude/HoloVoice 专项泳道写 `scripts/mic-doctor.sh`（枚举 AudioDeviceInfo/路由、AudioRecord 状态、占用者、PICO 互联/系统录音服务、AEC/NS 能力）与复现矩阵（PICO 互联开/关×麦克风开关×HoloVoice 前后台×耳机/扬声器）。
  2. Codex 在 HoloVoice 音频层做路由优选（通信设备/VOICE_COMMUNICATION+AEC）、音频焦点与抢占恢复（onAudioFocusChange/RecordingCallback 重启）、侧音默认关闭与可选监听、外放回声抑制；修 enrollment 麦克风所有权泄漏。
  3. 用户窗口做真人复现与多轮开关验证，留存 logcat/诊断 JSON/录屏；把缺陷与 workaround 写入 kit `docs/PITFALLS_AND_HARDWARE_BUGS.md` 主表（含受保护 microdroid 复位、`/data/local/tmp` 服务不自启、FLV 保活三条未入库坑一并补），并通过 PICO 开发者渠道提交反馈、回填单号。
- 建议执行者：**Codex**（音频代码修复）；**Claude**（诊断脚本/坑文档/复现矩阵）；**用户**（头显与 PICO 互联组合操作、官方反馈主体）。

### OA-19 视差放映室 Parallax Studio 影院化：从优秀 2D→3D 切片补齐为对标 Depthray 的上线级商业空间影院（`partial`）

- 出处：`[AGY#56][AGY#75][CODEX#11][CODEX#26][CODEX#29][CLAUDE#1]`；`[AGY#30][CODEX#26][CLAUDE#1]`（实时 2D→3D）；`[CODEX#26][CODEX#29][CLAUDE#1]`（Depthray 平权复刻）；关联 T51/T57、DW-3。
- 证据：内核与真机数据见第 4 节 GW-4。对照验收的缺口经全量 grep 实证：无 INTERNET 权限/网络流（openMedia 仅 content/resource）；固定 42ms 循环节拍理论上限约 23.8 发布帧/s（真机 22.75），PlaybackSize 以 24fps 为预算，达不到 ≥30；UI 只有 EMA 速率无累计新帧整数；StereoSurface 固定 SideBySide，无 OU；无时域 EMA/切镜重置/平滑滑块；无 SharedPreferences/DataStore（设备无 shared_prefs）、未 takePersistableUriPermission，进程死亡/换媒体后位置/强度/模式全丢；无字幕（SRT/ASS/WebVTT/PGS 命中 0）、无倍速、无播放列表、无音轨选择、无 AC-3/DTS/TrueHD/FLAC；无 SMB/DLNA/Plex/Emby/Jellyfin/WebDAV；无 180/360 全景/等距投影、无 SBS/OU 整片拆半直显与布局自动识别（当前转换器会把真实 SBS 整片当单目二次重投影，正确性隐患）；无影院银幕尺寸/距离/曲率/10+ 环境/亮度对比度伽马饱和度；HDR10/HLG 直接抛错回退、杜比视界无管线；无 onboarding/玻璃 UI/ACTION_SEND；无 release buildType/签名/Release APK/Android CI；佩戴融合/舒适度/控制器拖条/扬声器延迟/30min soak 全未验（三份验收 JSON 自标 `spatialPresentationMeasured=false` 等）；Depthray 对齐表不存在；`Boulea7/depthray-open` 仓不存在（T51 在途，565MB 原版 APK 与三个深度模型已解包到 /tmp 易失目录）。
- 缺口：验收逐条要求的商业影院能力矩阵与真机/基准/发布闭环。
- 补做方案（P0 验真与发布 → P1 影院化 → P2 产品化）：
  1. P0：用户佩戴已装 0.3.0（SHA `f1b457fb…` 与源码一致）走查内置三片+自选照片/视频+真实 SBS 片，用左右异字样校准片核对眼别融合、三灯三音符声画、手柄拖条、30min 播放；结果回写 README 验证节。
  2. P0：URI 持久授权+DataStore 按 URI 记忆 layout/eyeSwap/strength/depthMode/position/muted 与全局屏幕参数；修 seek 拖动回弹竞争与坏片后无法返回；Manifest 加 ACTION_SEND；加 release 签名与 CI Android job（testDebugUnitTest+assembleDebug+check_model）；处理 PR#1 约 17 线程后合并、打 tag、Release 附 APK+SHA。
  3. P1 播放内核：抽象 Source（content/file/http/asset），评估 Media3/ExoPlayer 做 TrackSelector/倍速/多音轨与原生 SRT/WebVTT，ASS/PGS 扩展或自写；Compose 字幕层（字号/位置/延迟/背景）+外挂 SAF/同目录发现；加 INTERNET 与 NetworkMediaInput（渐进 HTTP 用 MediaExtractor，HLS/RTSP 用 media3）。
  4. P1 布局与立体：`LayoutMode{MONO,SBS,OU,PANO_180,PANO_360}`——SBS/OU 拆半幅直送 StereoImage 跳过深度重投影；全景球面/半球网格+头显姿态；宽高比+文件名标记+元数据自动识别并按文件记忆；StereoConverter 加 OU 与时域 EMA（绑定平滑滑块）/切镜 reset/可选模糊；逐像素 warp 改 GPU 着色器或降工作分辨率，节拍按源帧率 `coerceIn(16,66)`、预算改 30、加 `newFrameCount` 整数显示，目标实机 ≥30（24fps 源如实 24）。
  5. P1 影院：Full Space 曲面银幕（距离/尺寸/曲率滑块）+10+ CC0 光照环境（从 pico-asset-library 选并核许可）+ColorMatrix 色彩调节+液态玻璃面板与 3 步引导；MediaCodecList/AudioCodec 枚举做本机能力页并如实标注编码/HDR；HDR 走 Surface 色彩空间直出；AC-3/DTS 等评估 FFmpeg native 解码。
  6. P1 片源：smbj/jcifs（SMB1/2/3+中文路径）、Cling(DLNA/UPnP)、Plex/Emby/Jellyfin HTTP API、WebDAV；播放列表/连播/进度记忆；30min 长稳 soak（内存/温度/ANR）。
  7. 交付 `docs/DEPTHRAY_ALIGNMENT.md`（逐功能覆盖/部分/未做×证据）与 `COMPARISON_ACCEPTANCE.md`（同片源在 Depthray/Parallax/DeoVR 同条件 A/B：眼序、转换 fps、视差、音画、崩溃）；把 /tmp 干净室分析固化进 T51 立项，授权后建 `Boulea7/depthray-open` 以 stereo-viewer 为内核独立产品化（或在 PR#1 内演进）；补 README「与系统 pico_tv.open_mono2stereo 关系」章节（系统能力仅作用于 PICO TV 版权点播/Aweme，无公开帧输入，本管线为自有媒体独立端侧）。
- 建议执行者：**Codex**（stereo-viewer 现交付者与 PR#1 工作树，P0/内核主责）；**Claude**（独立 worktree/新仓承接字幕/片源/布局/基准/对齐表，Haiku 批量解析与测试，Sonnet 复核 GPU/坐标）；**用户**（佩戴验收、热状态窗口、是否建 depthray-open 仓与签名上架决策、对标应用购买/安装）。

### OA-20 描图台 Tracing Table 产品化：补齐数字描线内核、图层/撤销/导出/作品库与毫米级真机精度验收（`partial`）

- 出处：`[AGY#60][AGY#63][AGY#75][AGY#77][CODEX#26][CODEX#31][CLAUDE#1][CLAUDE#3]`；关联 DW-4。
- 证据：现有 7 个 Kotlin 文件 1146 行只做参考图空间投影+三点标定+调节（详见 GW-5）；主源码 grep `stroke|undo|redo|layer|export|pointerInput|MotionEvent|controller|pressure|MediaStore` 无业务命中；依赖仅 Spatial BOM+Compose；Manifest 仅 SPATIAL_DATA（设备上该权限 granted=false）、无 INTERNET/CAMERA/存储；含 VIEW/SEND image/* 入口但只是收图。设备 `dev.spacepro.tracing` 0.1.1(vc2) 03:49 哈希与归档一致但 `UIStarted=false`、runner 用裸 Application 不开窗；无任何佩戴实拍/尺量分布；`calibration/ginkgo.svg` 是 100mm 银杏参考稿而非体系化打印校准框；README 自述离屏渲染、实物精度待验。
- 缺口：验收要求控制器/手/触控描线（平滑/压感/不丢笔）、撤销重做、图层、PNG/视频/分享导出与作品库、新手引导、100mm 校准框打印体系、A4 尺度毫米级误差分布与重合实拍。
- 补做方案：
  1. Claude 在独立 worktree `pico-kit-tracing-ink`（基于 PR head，不写 Codex 主检出）实现 `InkModel`（`InkPoint(xMm,yMm,tMs,pressure,widthMm)`/`Stroke`/`InkLayer`，纸面毫米唯一坐标+PaperFrame stage↔paper 逆矩阵）。
  2. 三通道输入：纸面 AttachmentPanel Compose `pointerInput`（MotionEvent pressure/size）；控制器射线/扳机复用 controller-tracker-harness 与 measure 射线命中；调研 Spatial SDK 6.3.4 手部捏合（不具备则先交付控制器+触控并注明）；管线做最小点距 0.5mm、指数平滑+Catmull-Rom、压感线宽、>80ms 断流插值续接。
  3. InkCanvas 与 PaperImage 共用 paperTransform；参考层/墨迹层分离，图层增删/显隐/透明度/排序/锁定；stroke 级 undo/redo 命令栈（含图层操作）；HUD 加按钮（≥60dp 命中+中文语义）。
  4. `ArtworkStore`（filesDir/artworks JSON+缩略图）作品库（列表/重命名/删除/重开续描）；导出按物理尺寸（100mm@600dpi≈2362px、A4@300dpi=2480×3508）PNG 经 MediaStore 写 Pictures/TracingTable+FileProvider ACTION_SEND；描线回放用 MediaCodec+MediaMuxer 出 MP4 分享。
  5. 分步 TraceOnboarding（选图→空间权限→三角标定→调节→描线→导出）+完成持久化+可重看；应用内隐私页（仅本机、无网络/相机/麦克风、主动导出才外发）。
  6. 校准资产：`calibration/frame-100mm.svg`+生成 PDF 脚本（100mm 方框、三个与应用顺序一致的三角取点靶、四边中点刻度、银杏叶柄/叶脉标记位、5mm 标尺）；README 写明「实际大小/100% 打印」并尺复核框边 100±0.5mm。
  7. 测试与 CI：坐标反算/平滑/撤销/图层/导出几何 JVM 单测+QuietTestRunner androidTest；ci.yml 加 JDK21+Android SDK35 跑 tracing `assembleDebug testDebugUnitTest`。
  8. 真机验收（用户窗口 30–60min）：授 SPATIAL_DATA、装新包；打印 ≥3 张框，在白桌面/深色纸/墙面各完成标定，每场景 ≥10 测点用尺量框边/中点/叶柄/主叶脉偏差，记 CSV（光照/时间/头显移动）；目标中位≤1mm、P95≤3mm，超标则残差修正复测；录头显描线全程+侧前方拍摄参考线与纸上笔迹重合照片视频（脱敏）；结果分布与媒体路径写入 README「真机验收记录」并随 PR 交付。
- 建议执行者：**Claude**（产品化主责，Haiku 并行模块/文案/测试，Sonnet 复核坐标与精度）；**Codex**（PR#1 合并协调，避免同树写入）；**用户**（打印、尺测、佩戴、授权安装）。

### OA-21 深度测量/点尺专业化：从平面射线 demo 升级为官方深度能力+完整测量套件+实物标尺误差（`partial`）

- 出处：`[AGY#30][AGY#60][CODEX#26][CODEX#29]`；任务书点名「深度测量/点尺」。
- 证据：`examples/spatial-measure`（1,297 Kt）有平面射线几何（Geometry.kt/SurveySession/RulerApp/MeasureScene）+3 JVM 测试+androidTest 合成平面验 1m/0.50m；真机后台 runner（02:06）在合成 1.00m 平面输出 0.50m/907ms；设备 `dev.spacepro.measure` 0.1.0+`.test` 在机。缺口：未接入真实 dToF/深度置信度（SpatialML `getDepthMap` 为 128×160 传感器深度、Spatial SDK PlaneTracking/SensePack 能力未用），当前仅平面射线；无实时测距/多点/长宽高/面积体积/空间锚定测量线标签/米厘米切换/手柄 A/X 与手势倒计时取点/结果保存导出/校准引导的完整套件；无 0.5–3m 墙/桌/地/实物对标尺或激光尺的误差表；低置信/无平面拒点策略未在深度模式实现；`app/src/main/res/values/` 默认英文、`values-zh` 中文，与「默认中文」要求相反；无实拍读数视频与独立 Release。
- 补做方案：
  1. 双模式：保留平面射线（稳定、可测大平面），新增深度模式——优先 PICO Spatial PlaneTracking + 官方深度/SpatialML depth（128×160）做逐点深度与置信度，低置信/无平面/深度跳变拒绝取点并提示；可用 MiDaS（复用 stereo-viewer 固定模型）做远场辅助但明确精度等级。
  2. 测量套件：单点实时距离、多点折线、矩形长宽高、面积/体积、锚定测量线与标签（持久化世界锚点）、米/厘米/英尺切换、手柄 A/X 与捏合+3s 倒计时取点、撤销/清除、会话保存（DataStore/JSON）与导出（PNG 标注/CSV）、校准引导（已知距离标定残差修正）。
  3. 真机精度验收（用户窗口）：0.5/1/1.5/2/3m 对墙/桌/地面/实物，用钢卷尺+激光尺各 ≥10 点，公布误差表（目标 1–3m ≤2–3% 或厘米级），记录光照/表面/角度；出读数实拍与录屏。
  4. i18n：默认资源改 `values/` 中文、`values-en` 英文（与 OA-25 同批）；补应用内引导与隐私说明。
  5. 工程：补深度/几何单测与 androidTest（合成深度帧）、CI Android job、版本号与签名 APK、README 真机验收节；作为第二/第三参赛候选与 OA-22 示例矩阵一并发布。
- 建议执行者：**Claude**（独立分支实现深度模式/套件/测试/误差表，Haiku 做文案与数据整理）；**Codex**（kit PR 主线协调）；**用户**（标尺/激光尺实物验收与窗口）。

### OA-22 示例套件逐个达到产品级：头显前台证据、薄技术 sample 补齐、独立发布与官方 Good Case 投递（`partial`）

- 出处：`[AGY#63][AGY#66][AGY#77][CODEX#26][CODEX#29][CODEX#30][CODEX#31][CODEX#32][CLAUDE#1]`；关联 T17/T53、DW-5。
- 证据：14 条路线样例中六个旗舰示例代码/测试/闭环达标（见 GW-5、DW-5）且 03:49 全部哈希对账装机（含新装 postcards）；但零一头显原生分辨率前台实拍，Echo smoke 与 Postcards androidTest 未运行；七个技术 sample 深浅悬殊：webspatial-react 最完整（React+TS+Vite+IndexedDB 多窗+Playwright+ZH 默认+许可台账）但无 APK 包装与头显 WebSpatial 实测；spatial-compose-kotlin 有音效/触觉/令牌/持久化/中英且 APK 在机（`com.example.spacepro` 1.0）但无前台验收；controller-tracker-harness 5695 行五面板但无物理手柄/追踪器节点；openxr-native 仅 77 行 cpp 片段+11 行 CMake 无 Android 工程；unity-spatial 仅 5 个骨架文件无 ProjectSettings/未 Play-to-PICO；webxr-webspatial 是 23 行探针无闭环；display-cadence 170 行诊断卡无 README/持久化/音效/APK；spatialml-litert 为脚本+片段。整套只在未合并 PR#1（55 commits/365 文件/138 评论/17 线程），GitHub main 的 examples 仅 7 个早期 sample、v0.3.0 Release 不含六示例 APK；无 PICO 官方 sample/Good Cases 投递证据；新坑治理缺失（wordspace-xr 零 git 提交且 README 误复制、meme-museum-xr 仅 GDD+脚本无代码）。
- 缺口：每个示例有 README/可运行产物/真机截图视频/核心循环试玩/存档重玩；技术 sample 各有引导循环或明确降级定位；逐示例版本化状态看板；独立仓/签名/发布；官方投递；新立项治理。
- 补做方案：
  1. 设备窗口（与 OA-05/06 合并 60–90min）：跑 `EchoGardenSmoke` 取 `ECHO_GARDEN_WEBVIEW_OK`；安装运行 PostcardSmokeRunner；复跑 orbit/ruler/tracing/stereo runner；逐应用前台启动用 `spacepro xr capture-shot/capture-video` 采核心循环（echo 9 句通关+杀进程续档+谱码；orbit 三路线签收+回放+OC1；postcards 三景合拢→导出→回读 PNG；harness 待手柄；webspatial/webxr 在 PICO Browser/WebSpatial runtime）；脱敏入 `docs/media/examples/`。
  2. 新增 `docs/examples/BOARD.md`（14 行×列：栈/包名/VC/SHA/构建/测试/桌面证据/设备验证层级/媒体链接/README 许可/缺口/owner/时间），README 示例表加状态徽章与证据列；把 QA 树结论合并（大媒体留本机）。
  3. 薄 sample 处置：display-cadence 补 README+marks localStorage+导出 JSON 并定位为诊断工具；openxr-native 补最小 Gradle+Manifest+OpenXR loader APK 工程或把探针做成 `spacepro xr openxr-probe` 设备端存档+NDK 说明；unity-spatial 用 `pico-cli project create --template picospatial` 生成完整工程并 Play-to-PICO 留图；webxr-webspatial 补引导/结果/重玩/音效/中文或与 webspatial-react 组递进两章；webspatial-react 复用 Echo Garden 的 LocalGameHttpServer+JavascriptInterface 模式补 Android WebView APK 并头显实测。
  4. T53：PR#1 合并后从 tag 抽取 Orbit Courier（首选，完成度最高）或 Echo Garden 为独立公开仓（独立 applicationId/签名占位、中英 i18n、Android CI+Playwright、隐私草稿、ASSET_CREDITS、v0.1 Release APK+真机视频），作为 GazeDrop 之外第二参赛/上架候选；整理中英教学包向 Pico-Developer 官方 sample/Good Cases 投递（需用户账号授权）。
  5. 硬件：手柄/追踪器到货配对后跑 harness Day-1 Runbook 全流程+JSON/视频；补佩戴无障碍走查（坐姿/纯视觉/减动效/字号 120%/焦点顺序）。
  6. 新坑治理：为 wordspace/meme-museum 建立项单（调研链接/三维评分/筛选理由/核心循环验收/owner/Haiku 配额/收口日期/弃坑条件）入 BOARD；wordspace 立即替换误复制 README 并首次提交；meme-museum 按 GDD 先做单幅名画可玩切片（原创黄团、公有领域画已备）。
- 建议执行者：**Claude**（BOARD/证据归档/薄 sample/独立仓脚手架/立项治理/Haiku 批量）；**Codex**（PR#1 合并与 Release、示例主线）；**用户**（设备窗口、手柄硬件、官方账号投递授权、独立仓建仓授权）。

### OA-23 Neon/Rainline Coaster：完成 IP 扫净与发布物重建、结算/排行榜 UI、画质与真机 90Hz 验收、赛道合规（`partial`）

- 出处：`[AGY#78][CODEX#29][CODEX#30][CLAUDE#1]`（高质量 VR 游戏/过山车必谈 case/素材与热梗/参赛）；`[CODEX#2][CODEX#3][CODEX#5][CODEX#7][CODEX#9][CODEX#26][CODEX#29][AGY#74]`（IP 边界）；关联 T47/T48/T49/T50、DW-9。
- 证据：游戏真实完整（三世界 1162m/1066m/598m 路线、4 挑战、连击子弹时间、程序化双配乐、GLSL 暗角、WebXR 控制器+捏合+凝视回退、舒适遮挡暂停、中英 i18n、localStorage 排行榜+9 称号含损坏恢复、44/44 vitest、CI 绿）；CC0 素材闭环与 Blender 自建车头；最新三路线包 `9a0dff6e` 03:46 哈希装机但无启动记录；Release v0.1.0 资产哈希一致但视频仅 10.3s 窗口面板、无沉浸双目；Dec3 探针 `sessionEntered:false`；全部性能数据为 Apple M5 Max 桌面（60fps、365.9s soak），无头显帧率；数据层 `leaderboard.ts` 完整但 `main.ts` 零引用 getLeaderboard/getUnlockedTitles、无结算页 DOM/CTA；IP 未扫净：游戏内显示名已改雨线城/Rainline（提交 `b38d093/a82d811`）但内部 ID `nightCity2077/arcaneCastle/cyberpunk`、深链/白名单/测试/i18n、GitHub repo description（含「NEON COASTER 2077 x ARCANE EXPRESS」）、`android/vibelab.yaml`（tags Cyberpunk、旧叙事）、PR 正文、Release 标题与 10.3s 视频仍含 CDPR/Riot 商标；`game/public/routes/night-city.webp`、`arcane-castle.webp` 是无脚本/源/许可的写实 AI 风格图且 README 称「原创插画」（红线）；Neon 缺 adaptive icon 与密度桶、1024 构图小尺寸不可辨；画面低模无阴影/Bloom/IBL（用户原话「确实很屌，但是太简陋了」）；PR#1 32/33 线程未解决含「MR challenge lacks passthrough」「Immersive launch becomes windowed」「Browser launch failure looks successful」等实质缺陷；WebXR 能否投中国区 Spatial Kotlin/Unity/OpenXR 赛道未经主办方确认；0 star/下载个位数、无社媒发布；奶蛙/哈基米热梗零实现（meme-museum 仅 GDD）。
- 缺口：商店/参赛级 IP 清洁、可玩结算闭环、3A 画质与真机帧率/舒适数据、沉浸会话可靠性、传播。
- 补做方案：
  1. T47 全量扫净：用户可见文案/仓库描述（`gh repo edit`）/vibelab/PR/Release/视频封面去 2077/Night City/Quickhack/Netrunner/Arcane/Hogwarts/Lumos 商标性使用；内部 route id 保留并加 saved-run 兼容映射；旧 v0.1.0 Release 加非商用学习声明或重建资产替换；IP 实验内容迁 `learning/ip-experiments` 分支或独立非商用仓（需用户决策口径）。
  2. 素材红线：用 Blender 5.3+Kenney coaster-kit/Quaternius 重建三张路线封面并保留 `build-route-art.py` 参数/哈希，或改用可商用照片并记录摄影师许可；删除两张无出处 AI webp，替换前不得用于提交；补 adaptive XML+密度桶+小尺寸测试（OA-14）。
  3. T49 产品闭环：新增结算页（分数/纪录/称号/排行榜列表/「再来一局/回站台」），接线 `recordRun` 返回的 isNewRecord/unlockedTitle 与 getLeaderboard/getUnlockedTitles；设置持久化（舒适档位/音量/语言）；三档暗角强度+速度/G 上限记忆+手柄震动+首次舒适分级；修 PR 实质缺陷（沉浸启动回退、MR 透传、浏览器失败提示、暂停快捷键）；补 Playwright/CDP 流程测试。
  4. T48 画质与性能：Bloom/PCFSoft 阴影/PMREM IBL/emissive 升级 + PerfGovernor（分辨率/foveation/粒子自适应），draw call 预算；T50 用户窗口在 B3110 三路线双目 72/90Hz 各 ≥3 分钟采帧时间 p50/p95、GPU/温度、手柄命中震动、SSQ 晕动问卷（≤3 测试者）、30min 无崩溃；出前后对比视频。
  5. 沉浸架构：修 PICO Browser 经 loopback 拉本地服务器的会话进入（部署 game/dist 到浏览器可达静态源或按 OpenXR/Spatial 路线做原生壳），录真实 immersive-vr/ar 会话；若 WebXR 赛道归属不被 CN 赛接受，改投 Global Devpost 并备英文材料。
  6. 热梗与传播：Claude 并行推进 meme-museum 原创「黄团修复师」可玩切片（IP 安全）与 Neon `meme-parade` 分支增量（原创花车/手势门/节拍门，不碰 Codex 工作树，走 PR）；真机片剪 60–90s 竖版+3min 横版发 B 站/抖音/YouTube，README 嵌视频，补 topics/英文 README。
- 建议执行者：**Codex**（neon PR 单一写入、IP 扫尾、画质/真机 lane）；**Claude**（结算/排行榜 UI PR、图标、meme-museum 新仓、文案/剪辑/多视角评审，Haiku 批量）；**用户**（IP 去留口径、佩戴/SSQ/报名、社媒发布授权）。

### OA-24 统一白色玻璃设计系统 + 六视角怀疑式评审 + 三份标准验收交付物 + 陌生用户测试（`partial`）

- 出处：`[CODEX#1][CODEX#2][CODEX#3][CODEX#5][CODEX#33][AGY#60][AGY#75][CLAUDE#3]`（liquid glass 级 UI/UX、动效/音效/触觉/无障碍）；`[AGY#72][AGY#75][CODEX#5][CODEX#31][CODEX#33][CLAUDE#1][CLAUDE#3]`（多角度评审与真机验收）；`[AGY#30][AGY#31][AGY#32][AGY#33][AGY#56][AGY#60][AGY#72][CODEX#10][CODEX#11][CODEX#26]`（OS6 能力清单/校准/竞品适配）；关联 W6/W11、T14。
- 证据：设计调研扎实（`docs/research/claude-sweep/avp-design-porting.md` 547 行逐条 HIG 量化基线与 WhiteGlass 规范、`captions-offline.md` 竞品矩阵）；`pico-design-lab/glass` 有 a-visionos/b-paper-white/c-liquid 三队 tokens.css/glass.css/demo.html/截图，gazedrop-icon 六方向；各应用已有设计 token 与 60dp/16dp/24dp/≥17sp 实践（Buffin 有 SpatialErgonomicsSpecTest 强制下限）；94 组媒体批次与 crops-b1..b37 视觉裁剪在 /tmp；但 `docs/design/GLASS_DESIGN_SYSTEM.md` 不存在、无评委收敛结论、tokens 未嫁接 spatial-lint/SpatialTokens 或各应用；仓库内无正式 UI/UX、交互逻辑、首次上手、无障碍、性能、真机六视角评审报告（BOARD W6 仍 ⏳）；无 `CAPABILITY_USAGE.md`（OS6 能力→API→文件:行→权限→测试→真机证据签收）、`CALIBRATION_RECORD.md`（字号/观看距离/面板高度/遮挡/凝视防抖实测）、`XR_ADAPTATION_MATRIX.md`（竞品功能×XR 适配签收表）三份标准交付物；无按钮→真实能力全量映射审计；无陌生用户无文档 3 分钟测试记录；无障碍仅代码/桌面测试层。
- 缺口：验收要求跨应用统一设计系统并一致使用、多轮评审打分达上线阈值留记录、平台能力与校准逐项签收、竞品对照表核心功能不缺、陌生用户卡点记录。
- 补做方案：
  1. 组织 Haiku 多视角评审（每应用×六视角：UI 视觉/交互逻辑/首上手/无障碍/性能/真机）基于 94 组截图+视频+代码，出 `docs/handoff/VISUAL_REVIEW.md` 与每应用 P0/P1/P2 清单（附证据路径）；Sonnet 对 P0/P1 复核；P0/P1 回流各 OA 修复并复验签字。
  2. 评委收敛玻璃三方案+图标方向为一套 `docs/design/GLASS_DESIGN_SYSTEM.md`（色板/字体/圆角/间距/玻璃材质（无黑描边、反光透明边框）/阴影/动效曲线/音效触觉/reduced-motion/无障碍），tokens 落入 `tools/spatial-lint` 的 SpatialTokens 与 examples，并给四应用 web/Compose 各一份 token 映射；先在 GazeDrop 进度卡（OA-11）与 NetSight 配对面板试点出前后对比。
  3. 产出三份模板并由 Haiku 按本审计证据骨架填充、Sonnet 复核：`docs/SPATIAL_ACCEPTANCE/CAPABILITY_USAGE.md`（每应用 OS6 能力×API×file:line×权限×测试×真机包版本/日期×状态）、`CALIBRATION_RECORD.md`（17/19/22sp@1.75m 可读性卡、1.5/1.75/2m 表观尺寸、面板中心眼高/疲劳、多窗遮挡与玻璃对比度、凝视 dwell/误触 A/B——以 GazeDrop 4帧140ms、Holo OneEuro、NetSight 420ms 为起点）、`XR_ADAPTATION_MATRIX.md`（每应用外部端/竞品功能→XR 形态→状态证据→缺失补做）。
  4. 写脚本提取所有 onClick/onTap/Button 回调对照真实 bridge/API，输出无映射控件清单（静态死按钮审计）并纳入 CI。
  5. 组织一次陌生用户无文档 3 分钟核心任务测试（复用 `docs/COMMUNITY_PLAYBOOK.md` 的 orbit-courier 脚本与 ego-qa 无头记录），记录卡点并回流引导修复（OA-09/20/22）。
  6. 校准数据采集脚本（截图/可读性卡/卷尺/帧统计）与 OA-05 设备窗口合并执行。
- 建议执行者：**Claude 泳道主责**（评审报告/设计系统/三份交付物/映射脚本/用户测试，Haiku 大扇出取证与填表，Sonnet/opus 关键评审）；**Codex**（应用侧 token 落地与修复）；**用户**（评委终选、佩戴校准与陌生用户组织）。

### OA-25 国际化与中英说明对等：默认中文被反转、三个示例无英文资源、六示例无英文 README（`partial`）

- 出处：`[CODEX#1][CODEX#2][CODEX#3][CODEX#5][CODEX#33][AGY#60][AGY#75][CLAUDE#3]`（默认 zh-CN、无硬编码漏翻、en 全覆盖并记忆）；`[AGY#60][AGY#73][AGY#75][AGY#76][CODEX#26]`（中英详细说明）；Global Devpost 需英文。
- 证据：四应用主仓有中英逐节 README 与 i18n（NetSight `NetSightI18n.kt` 完整、HoloVoice README 双语、Neon 中英较完整、GazeDrop 中文完整但 English 仅两段摘要缺构建/架构/协议）；但 `spatial-measure` 的 `res/values/` 为英文、`values-zh` 为中文（默认资源与「默认中文」相反）；echo-garden/perspective-postcards/tracing-table 应用内与 README 基本仅中文、无英文资源；六个旗舰示例 README 无英文版；五仓均无 README.zh-CN/en 分文件；GazeDrop 文案存在双源漂移风险（cubic 已指 GazeDropStrings 与内联 locale）；PR 模板无双语勾选。
- 缺口：验收要求默认中文且英文全覆盖可切换记忆、所有交付含对等中英说明。
- 补做方案：
  1. 把 spatial-measure 默认 `values/strings.xml` 改为中文、新增 `values-en/`；为 echo-garden（web i18n 字典+Android strings）、postcards、tracing 补英文资源与语言切换（跟随系统+应用内记忆）。
  2. Haiku 批量翻译六示例 README 与 GazeDrop English 段（构建/安装/使用/架构/协议/真机媒体/skills 五锚点），Sonnet 校对术语；五仓补 README 双语导航或 `README.en.md`。
  3. 加 i18n 一致性检查（CI 脚本比对 strings key 集合、扫描硬编码中文/英文）；PR 模板加「中英说明/截图视频/CI/16KB/零泄漏/许可/真机版本」勾选（与 OA-26 模板同批）。
  4. 英文材料同时服务 Global Devpost（2027-02-01）与海外社区传播。
- 建议执行者：**Claude**（Haiku 翻译扇出+Sonnet 校对+CI 检查脚本，纯新增低风险可直接开 docs/chore PR）；**Codex**（应用内字符串合入其 PR 线）。

### OA-26 PR/评审/分支/社区工程收口 + 跨仓共享能力 + 事实修正回灌 + 研究分支合入（`partial`）

- 出处：`[AGY#25][AGY#60][AGY#62][AGY#73][AGY#74][CODEX#2][CODEX#7][CODEX#21]`（公开开源/模板/复用/共享沉淀）；`[AGY#77][CODEX#1][CODEX#8][CODEX#32][CLAUDE#1][CLAUDE#4]`（回扫闭环）；被推翻的调研 `done_well` 记录的应用侧 fallout。
- 证据：五个 Boulea7 PR#1 全 OPEN 无人工 approve、合计约 210+ 未解决机器人线程（见 1.3）；main 停在 12-03 发布点，14–22 小时快速迭代全在未合并 PR 分支，访客克隆 main 看到旧代码；五仓无 `.github/ISSUE_TEMPLATE`/PR 模板（API 404）、无 topics/homepage/Discussions、issue 全空；无 release workflow（OA-04）；三个 Go 伴侣是独立 module 且零 import kit，mDNS/X25519 配对/隧道/JSON 信封脱敏/zero-leak 脚本重复实现；Claude 研究分支 `claude/takeover-board` 领先 origin/main 37 commits 但无 PR、`docs/research` 无 INDEX、主 checkout 无 research 目录；**事实纠错未回灌**：`docs/research/claude-sweep/geekerwan.md` 已帧级证伪「极客湾现场 Vibe Coding 写出 CyberDeck」并要求修正，但 `docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md:97`、`docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md:53,159` 仍写「现场用 AI Coding Agent 跑出/现场 Vibe Coding」，`netsight-mr/README.md:74` 仍用旧时间窗与 prototype 叙事（公开声誉风险）；`docs/IDEAS.md` 停在 2 条早期 idea，未承接 iot-hack/cross-device 评分台账；外部 PR（persona#21972 CONFLICTING 无 CI、buffin#569 lint 红/WIP、open-lark#4304 CI 红）属其他泳道但影响生态矩阵。
- 缺口：评审债务 triage 与合并、社区模板/元数据、共享包去重、失实叙事修正、研究成果入库导航、IDEAS 台账化。
- 补做方案：
  1. **立即（30 分钟，Claude docs lane）**修正三处失实表述为 geekerwan.md 结论（07:14–07:57 团队自研闭源 CyberDeck 的开发流程蒙太奇、非现场直播编程、底座 QuestCraft+官方样例）并加研究链接；NetSight README 提 docs-only PR 交 Codex 合入；`rg "现场 Vibe Coding|现场用 AI"` 验证无残留。
  2. Claude 开 `claude/takeover-board → main` PR（先与 Codex PR#1 约定合并顺序/rebase），新增 `docs/RESEARCH_INDEX.md` 与 README 导航；把 `docs/IDEAS.md` 扩成评分立项台账（TOP15+iot/cross-device 三维分数/状态/挂靠仓）。
  3. 五仓补 issue 模板（bug_report 含 B3110/OS6.3/Android16/版本/日志、feature、device_compatibility、config）与 PR 模板；`gh repo edit --add-topic pico-space-pro,vr,xr,webxr,android,openxr` 与 homepage。
  4. 评审 triage：Haiku 对 210+ 线程逐条分诊（真缺陷/误报/已修/需回复）出 `docs/handoff/reviews/<repo>-threads.md`；Codex 按分诊修实质项（OA 各条已列 P0/P1）并回复 resolve；CI 绿后合并 PR#1（合并/发版需用户授权），bump 版本打 tag（OA-04）。
  5. 共享下沉：kit 新增 `pkg/spaceprox`（mdns 发现、adb reverse/ssh -R 隧道、JSON envelope+脱敏、X25519 配对、zero-leak 规则），三个 Go 伴侣各开重构 PR 引用 tag，`verify-all-repos.sh` 全量验证；出 `docs/CROSS_REPO_REVIEW.md` 记录重复→重构→结果。
  6. 外部 PR：为 persona#21972 产出 rebase/冲突分诊补丁包并触发 CI；归因 open-lark#4304 红项为主线存量失败；buffin#569 的 3 个 ESLint error 交对应 Codex 线。
- 建议执行者：**Claude**（事实修正/模板/研究 PR/分诊文档/共享包/台账，可立即独立做）；**Codex**（线程修复、PR 合并、发版、外部 PR）；**用户**（授权合并/发版/上游推进）。

### OA-27 GazeDrop Mac 伴侣运维硬化：入库安装/回滚工具与 Runbook、真实回滚演练、文档纠偏、版本可观测（`done_weak` 被怀疑论推翻）

- 出处：`[CODEX#4][CODEX#25]`（端口冲突彻底解决、原位升级保留配对、备份与一键回滚实际演练）；怀疑论复核 `upheld=false`；关联 DW-7、OA-12/13。
- 证据：线上运行态经独立复核扎实（端口唯一、三 LaunchAgent、授权链「允许原位更新 GazeDrop」、切换脚本硬断言 PID/哈希、备份二进制 SHA 与 rollback-info 一致、peer_id/inbox 保留、go test 全绿）。但：全 Codex 会话命令扫描无一次真正执行回滚（bootout/恢复 plist/启动旧二进制），cutover 脚本失败自动回滚分支从未触发、无 automated-rollback.log；无入库一键回滚工具——权威 `cutover-default.py` 等在 `android/app/build/interop/headset-fixture/`（被 .gitignore，gradle clean 即失），生产 `pico-file-tunnel.py` 仅存 App Support 与备份；仓库 README:39-51 仍教 `make build-daemon` 后手动 `./daemon/bin/gazedropd --listen 127.0.0.1:9499`，`skills/gazedrop/SKILL.md:19-30` 仍教 nohup `:9499` 与 `adb reverse tcp:9499 tcp:9499`（旧单端口映射，与生产「LaunchAgent 独占 9499、reverse 设备 9499→主机 24997」冲突，照做必复发 EADDRINUSE）；`docs/PROTOCOL.md` 同旧架构；Makefile 无 companion install/rollback；`--version` 恒 0.1.0 无 VCS 信息；`State/build.json` 停在旧二进制记录与线上 `109514219413` 不一致；四次夜间切换备份仅 ROLLBACK.md+小回执无状态字节快照；peers 能力字段缺陷（OA-13）。
- 缺口：验收明文要求「旧程序备份与一键回滚步骤实际演练通过」与文档/工具入库。
- 补做方案：
  1. Claude 在 `gazedrop-xr` 新分支（基于 PR head 或合并后）新增 `scripts/companion/`：`install-companion.sh`（构建→sha256→`Releases/gazedropd-<sha12>` 版本化→渲染三个 plist 到 `~/Library/LaunchAgents`（0600）→plutil -lint→bootstrap）、`upgrade-companion.sh`（先备份当前 plist/bin 到 `Backups/<ts>/`；临时回环端口+临时 LegacyPending 副本跑候选健康/资产/身份校验；bootout/bootstrap；断言 peer_id/inbox/text_excerpt/端口属主；失败自动回滚）、`rollback-companion.sh <backup>`、`drill-rollback.sh`（先在随机端口+临时数据目录用备份旧二进制隔离演练留 JSON；授权窗口再做真实回滚→验证→切回）。
  2. 新增 `docs/COMPANION_MACOS.md`：端口架构表（9499 owner web/API、24997 peer-only relay、24998 宿主 adb forward、设备 9498；adb reverse 设备 9499→主机 24997）、三个 LaunchAgent label/日志、Releases/Backups/State 布局、升级/回滚/演练命令、`--help/--version`、端口排查（lsof/launchctl/log）。
  3. 改写 README「连接 Mac 与 PICO」、`skills/gazedrop/SKILL.md`、`docs/PROTOCOL.md` 到新架构，声明生产由 LaunchAgent 管理、手动 nohup 仅开发且须先 bootout；Makefile 加 `companion-install/status/rollback/drill`。
  4. 构建加 `-ldflags` 注入 Version/Commit 或用 debug.ReadBuildInfo；每次切换更新 `State/build.json`（source_commit/binary_sha256/verified_at/端口/回滚路径）并补 cutover-evidence；为历史四次切换补证据索引。
  5. 用户授权一个无在途传输的维护窗口（当前仅 1 条 reject-only 旧胶囊）执行一次真实 rollback-drill（回滚到 `Backups/20261204-031242-text-excerpt` 的 plist/二进制→校验 9499/24997 peer_id/inbox→切回 `109514219413`），输出 `rollback-drill.json` 入备份与仓库文档。
- 建议执行者：**Claude**（脚本/文档/Makefile/版本注入，不碰在线服务，独立 PR）；**Codex**（线上切换上下文与 PR 合入）；**用户**（授权真实停服务回滚演练窗口）。

### OA-28 证据治理、看板闭环与编排资源守护：让 GAPS 转任务、修复可复核、产物不 stranded（`partial`，本文件即其中一环）

- 出处：`[AGY#77][CODEX#1][CODEX#8][CODEX#32][CLAUDE#1][CLAUDE#4]`（回扫矩阵/GAPS/看板/怀疑式关闭）；`[CLAUDE#1][CLAUDE#2][AGY#61][AGY#73][AGY#74][CODEX#1][CODEX#27][CODEX#32]`（大规模并行与水位）。
- 证据：`docs/handoff/` 此前不存在 GAPS/PROMPT_FULFILLMENT（本批正在落地，同目录已有兄弟分册 NETSIGHT_DIRECTION/CLI_PROPOSALS/FLCLASH/BUFFIN/AGENT_KILLER_LOOP 等）；BOARD W1–W32 状态与实际漂移（W2 计数 7/27 实际 research 32+ 篇、W23–W26 worktree 0 commit 却标实现中、全 ⏳）；37 个 workflow 运行与百余个 agent StructuredOutput 散在 `~/.claude/projects/.../subagents/workflows/wf_*/journal.jsonl`，无 run→交付物注册表；`/tmp/claude-takeover` 3.7G 裁剪/帧与 pico-store 原始数据易失；QA 证据树在仓库外且含未脱敏素材；autosync 曾因零泄漏审计连续失败停摆（autosync2 加 perl 脱敏恢复），编排器直接提交不经审计门、zero-leak 未挂 pre-commit；整机核查时 load 62–87/18 核、workflow 扇出无并发上限；已有成熟的 oss 战线水位采样/清理 LaunchAgent 与 build_slot 槽位经验但未覆盖 Pico 泳道产物。
- 缺口：GAPS→BOARD 任务号→分支/PR→独立 verify 复跑→签字的回链；机器可读状态源；证据脱敏入库；统一水位守护/清理/并发限流；workflow 注册表与 /tmp 原料归档。
- 补做方案：
  1. 编排层在六个 GAPS 分册落盘后做 merge-and-land：解析各 wf journal StructuredOutput 去重，生成 `docs/handoff/PROMPT_FULFILLMENT.md`（脱敏逐条提示词矩阵）与 `docs/handoff/audit-state.json`（机器可读），BOARD 改轮次制并由 `scripts/board-status.py`（git log/gh pr/adb 只读聚合八方向状态）每 5 分钟生成表格，消除手写漂移。
  2. 把 OA/T 编号转 BOARD 任务行与 owner；每项修复后由独立 verify agent 实际运行 `go test`/gradle test/`gh pr checks`/只读 adb 版本比对并粘贴输出，Top15 与用户强不满项加 Sonnet 二审，通过才翻 ✅。
  3. 证据治理：OA-05 的 `docs/device-evidence/` 与脱敏归档；把 `/tmp/claude-takeover` 的 all_prompts/DIGEST/media_batches/pico-store 脚本与数据在清理前迁入 `docs/handoff/sources/` 或仓内 `scripts/pico-store-scan/`（原始大媒体走 Release/本机 QA 树）；zero-leak 挂 pre-commit 与 CI 必需检查，脱敏前移到写作 workflow。
  4. 资源守护：新增 `~/.local/libexec/agent-swarm-watermark.py`+LaunchAgent（60s 采 Data 可用字节/load 核比/内存压力/swap/活跃 agent 进程，阈值写 hold.flag）；`scripts/agent-artifact-cleanup.sh --dry-run/--apply`（白名单 /tmp 裁剪批次、ego-qa 旧 worker、pico-xr-qa 临时目录、已合并 guidance worktree，先 proposed 后 executed 回执，禁 rm -rf）；workflow 运行器加并发信号量（API 扇出 24–32、重活 6–8）与 hold.flag 读取，runbook 入 `docs/AGENT_ORCHESTRATION.md`。
  5. 建 workflow 单一注册表（run id/脚本/主题/产出路径/状态），避免重复劳动与多 lane 同写一仓（本文件已按单一写入者边界标注 owner）。
- 建议执行者：**Claude 调度泳道**（汇总/看板/脚本/守护/注册表，本 workflow 族职责）；**Codex**（应用修复与设备 lane 状态回写）；**用户**（清理删除授权、LaunchAgent 安装授权）。

---

## 3. 做了但不够好（done_weak 观察项）

> 以下能力「真实存在且可运行」，但按上线/参赛标准只算 weak；其中两条被怀疑论复核明确推翻 `done_weak` 结论并已转入必须补做（OA-17、OA-27），其余作为对应 OA 的质量注记。

- **DW-1 GazeDrop 进度反馈（对应 OA-11）**：十态状态机、字节进度、SHA 回执、失败重试与跨端协议扎实且测试全绿，但 UI 是 7dp 静态条、无动效/环形/ETA/取消/连续阶段，恰是用户批评「平庸」的同类形态；精致动效与真机帧度量缺失。
- **DW-2 HoloVoice 翻译链路（对应 OA-16）**：`ClausePrefixTranslator`（491 行）+Go Manager 六后端、子句锁定/节流/LRU/探针零假阳性、11 个 JVM 测试与 Go 测试通过；头显 HY-MT 服务实测 8 方向探针质量自然（短句 0.49–0.71s、整句 1.69–2.59s）。但无 App 内真人跨语言 E2E、无质量/延迟样片视频、文档延迟（120–320ms）与实测差 2–6 倍、云路径零实测、语言语义 Android/Go 分叉、失败静默、离线服务非自启、HY 许可排除 KR/EU/UK。
- **DW-3 Parallax Studio 核心立体转换（对应 OA-19）**：MiDaS Small 256 固定 SHA、逐像素 DIBR+遮挡补洞+Alpha、23 JVM 测试+14 androidTest、真机 instrumentation 22.75fps/GPU delegate 108–166ms、APK=源码=装机包三方哈希一致（0.3.0）。但它是高质量技术切片而非商业影院：固定 42ms 节拍限 ~24fps、仅 SBS、无网络/字幕/片源/影院环境/持久化、佩戴融合未验、无 Release/CI Android。
- **DW-4 Tracing Table 标定调节（对应 OA-20）**：三点标定几何严谨（skew>42% 拒绝、失效条件完备）、透明度/缩放/1°旋转/隐藏、双色开口准星像素定量、14 测试全绿、0.1.1 包哈希与归档一致。但只解决「把参考图投到纸面」，没有数字描线/笔迹/撤销/图层/导出/作品库，从未前台运行，毫米精度零实测。
- **DW-5 三个旗舰示例游戏（对应 OA-22）**：Echo Garden（9 句 42 音、EG1 谱码、双存档、node 9/9）、Orbit Courier（120Hz 引力积分、三关步点被测试钉死、OC1 挑战码、node 19/19、匿名断网试玩签收）、Perspective Postcards（三景深度纸雕、重投影误差判合拢、1600×1000 PNG 导出、node 7/7）代码与逻辑达标。但全部真机证据止于后台 instrumentation/桌面 Ego/离屏；Echo smoke 从未运行、Postcards androidTest 未装；未独立成仓/签名/发布。
- **DW-6 NetSight v0.2.0 完整主线（对应 OA-02/06/07/08/09）**：协议矩阵、HUD、四步向导、Media3 视频面、Hold-to-Breach、R1001 图标、中英 i18n 均真实且有 12-03 真机扫描/配对截图。但当前 PR 分支把入口退化为电脑面板（事实回归），视频/智能家居/引导的现场闭环证据缺失，4.3s 视频名不副实。
- **DW-7 GazeDrop Mac 伴侣运维（已转 OA-27）**：端口架构、LaunchAgent 常驻、六次切换、备份字节可验、peer_id/待决胶囊保留、go test 全绿——运行态是 done 级；但「一键回滚实际演练通过」无证据、工具在 gitignored build 目录、仓库文档仍教旧端口路径。
- **DW-8 HoloVoice 独立开源仓库（已转 OA-17）**：公开 MIT、中英 README、协议文档、CLI/API/鉴权/模型出处、CI 绿、`spacepro captions` 可跑——骨架 done_weak；但无 XR 消费方、skill 未安装、shipped 命令有不存在参数、缺 THIRD_PARTY_NOTICES、Release 包不可直接自托管。
- **DW-9 Neon/Rainline Coaster（对应 OA-23）**：约 1.01 万行 TS、三世界闭合路线、44/44 vitest、CI 全绿、CC0 素材闭环、最新三路线包已哈希装机。但沉浸 VR/MR 无成功会话证据、无真机 90Hz/SSQ/soak、无结算/排行榜 UI 接线、IP 公开面未扫净、两张 AI 风格封面无出处、画质被用户评「太简陋」、传播为零。
- **DW-10 GazeDrop 系统分享/深链（对应 OA-12/13）**：ACTION_SEND 真机 sharesheet 全链路与中文文件双向已验；但仅单文件、无后台保活/续传、深链未真机端到端、最新版本组合未复验。

---

## 4. 确认做好（done_well 且未被怀疑论复核推翻的底座能力）

以下能力经至少一轮独立只读复核（含复跑测试/哈希对账/抽帧/实时 API 核验）确认属实，可作为补做的复用底座：

1. **五个公开仓的真实全栈工程与 CI 主干**：`Boulea7/pico-space-pro-kit`、`gazedrop-xr`、`holovoice-xr`、`netsight-mr`、`neon-coaster-xr` 均 PUBLIC+MIT；核查时点五个 PR#1 CI 全绿（Go race、Web typecheck/test/build、Android test/lint/16KB ELF/R1001、zero-leak、GitGuardian、cubic）；代码规模与测试行数与声称相符（GazeDrop 主端 7,094 Kt+1,435 测试行+15,370 行 Go；HoloVoice 11,977 Kt；NetSight 10,366 Kt+16,794 Go；Neon 18,364 TS+44 测试）。
2. **NetSight Go bridge 的多引擎发现与 12 个真实协议适配器**：mDNS/SSDP/ONVIF(WS-Discovery+时钟同步+PTZ)/ARP+OUI/TCP 14 端口扫描在真实家庭网络发现 10–13 台设备（含 Chromecast、AirPlay 电视/音箱、多台同伴 Mac、SSH 节点）；HA REST+WS、miIO AES 协议、Matter WS、webOS/Tizen/CastV2/AirPlay、macOS DDC/CoreAudio/屏幕采集、SSH/ADB/WOL 均有代码与单测，`go test ./...` 全绿；零假帧有专门测试守护。
3. **HoloVoice 端侧离线模型栈真实落盘且翻译服务实测可用**：头显应用数据目录五个模型目录齐备（SenseVoice 多语 int8、X-ASR 流式、CAM++ 192 维、ten-vad/silero）；设备上 llama.cpp+HY-MT1.5-1.8B Q4_K_M 服务真实运行（RSS≈1.15GB），独立探针 8 个中/英/日/韩方向翻译质量自然、延迟可测；sherpa-onnx AAR 与模型固定来源/字节数/SHA 文档可核。
4. **Parallax Studio 立体转换内核**：MiDaS Small 256 FP16 权重固定 33,507,904 字节且 SHA-256 与构建校验一致；逐像素 DIBR/z-buffer/遮挡延伸/Alpha 混合/强度映射有 6 个几何单测；宿主机 `check_model.py` 复跑通过（深度层次正确、重复推理差 0、左右翻转相关 0.9953）；真机 9 项 instrumentation 通过、控制器发布 62 帧/中位 43.11ms/22.75fps、GPU delegate 深度 108–166ms；设备 base.apk SHA 与本地构建/归档三方一致。
5. **Tracing/Measure 的几何与标定内核**：Tracing 三点三角注册（同 plane、边距 2cm–3m、skew 拒绝、300ms 头姿新鲜度、1mm 基准变动清除）+14 JVM 测试+准星像素定量；Measure 平面射线几何+3 测试，androidTest 合成平面验证 1m/0.50m 两点（500 次随机变换误差 1e-6m），真机后台 runner 907ms 通过。
6. **Orbit Courier / Echo Garden / Perspective Postcards 的游戏逻辑与存档闭环**：引力积分与预报/实飞同模型、三关抵达步点（573/742/743）被测试钉死、OC1 挑战码带校验和且载入重仿真；Echo 9 句 42 音与 EG1 谱码、localStorage+SharedPreferences 双存档、错音保留前缀；Postcards 三景深度投影与误差判合拢、1600×1000 PNG 导出校验；三套 node 测试合计 35 项全绿。
7. **GazeDrop 协议安全与历史真机传输**：X25519 配对符号、全文件 SHA-256 校验、回执状态机、24h 伴侣重启恢复、12 类密钥脱敏（收发双端 Sanitize）、Go race 155 pass；历史物理头显双向中文文件名 41,556B SHA 一致+20 次稳定转发有台账与设备落盘物证；Mac 生产端口架构（9499/24997/24998/9498）与三个 LaunchAgent 经独立 lsof/curl/launchctl/sha256 复核属实，六次切换备份字节可信、peer_id 与待决胶囊保留。
8. **PICO R1001 三层图标体系与原创/CC0 素材管线**：六应用接线 1024 三层+SDF+adaptive XML+Manifest meta；GazeDrop 图标有 SVG 源稿/导出脚本/图标测试；Persona 官方 artwork 复用经像素比对与完整 THIRD_PARTY_NOTICES；Neon Poly Haven CC0 资产有逐项 CREDITS 与 Blender 重建脚本、Three.js/Lucide 许可入离线包；`pico-asset-library` 的 Kenney/ambientCG/Khronos/Quaternius/OFL 字体有规范 LICENSE_NOTES 与校验。
9. **kit CLI 与空间 lint 底座**：`spacepro` 14 命令组（doctor/wireless/mac/offline/xr/system/cast/gaming/netdeck/captions/gazedrop/schema/skill/mcp）经实测可用；`internal/captions`（1193 行+454 测试）在 origin/main 与 v0.3.0，`spacepro captions status/speakers/stream --ndjson` 实测输出完整信封；spatial-lint 30 条规则与 Examples Gate 在 PR CI 通过；`verify-all-repos.sh` 跨 8 仓 build/test/lint/16kb/audit。
10. **调研与取证语料质量**：Claude worktree `docs/research/` 32+ 篇带采集日期/证据分级/来源表（约 1500+ URL）；极客湾视频 BV1KJkvzvEfP 做到 API 元数据+1200 弹幕+雪碧图+关键帧级取证并纠正「现场直播写码」叙事（CyberDeck 为团队自研闭源流程蒙太奇、段落 07:14–07:57）；Depthray 商店 _ROUTER_DATA/评论接口取证（¥59.9 IAP、114 评分、光标差评）与 565MB APK/三个深度模型解包在途；B 站 API 实时复核数据自然增长。
11. **设备侧 QA 台账与回滚体系（事实层）**：`~/Downloads/PICO-XR-QA-2026-12-0{3,4}` 两棵证据树含 164+712 张图、约 15 段录像、install.jsonl（65 条）、逐包 SHA/回执、rollback/ 历史 APK（台账 old 哈希与回滚文件一致）、Windows 真机采样交叉核对；03:46 批次升级回执含 sameSignatureVerified/deviceHashMatched/thermalBeforeAfter/rollback 路径。
12. **Claude 泳道自动落库与零泄漏门禁机制**：`autosync2.sh` 每 5 分钟脱敏→`scripts/zero-leak-audit.sh`（序列号/CGNAT/RFC1918/token/私钥五类模式）→commit→push，日志证实多次成功落库；本文件亦须通过该审计。

---

## 5. 无法核实 / 本切片证据不足

1. **19 条 `v=null` 需求行的独立结论缺失**：其中跨切面项（UI/UX 多轮打分是否达上线阈值、PR 中英描述与截图集完整度、陌生用户无文档 3 分钟测试、正式多视角评审签字、开发者账号注册状态、GazeDrop 凝视 1–2s 环最新真机手感、Emoji/超长文件名全字符集最新组合、GazeDrop 图标六方案评审决策记录、HoloVoice 演示模式在 release dex 的全量审计、云 Realtime/豆包/OpenAI 凭据实测、飞行模式全链路录屏、手机伴侣 9488 新版页面与回滚演练、NetSight 纯眼手 ≥80% 成功率、操作菜单逐按钮映射遍历、深度测量实物尺误差）在本轮 DATA 中没有对应 verifier 结论；本册已把可由旁证支撑的部分并入 OA-05/09/11/14/15/16/19/20/21/24，剩余需下一轮专项核查或用户现场确认。
2. **HoloVoice 麦克风被 PICO 互联抢占/自听回声的硬件级缺陷（`[AGY#22][AGY#26][AGY#28][AGY#58][AGY#59][AGY#64][AGY#65][AGY#70][AGY#71]`）**：本轮无专项核查证据；需在 PICO 互联开关组合下做 AudioRecord 路由/设备选择、AEC/侧音与诊断脚本复现，并在 `docs/PITFALLS_AND_HARDWARE_BUGS.md` 建条目与向官方反馈单号。列为 **OA-18（待复现修复）**，建议 HoloVoice 专项泳道 + 用户佩戴窗口。
3. **用户真实智能家居基础设施是否存在/在线**：核查时本机网络探测不到 HA/Matter 端点，可能在其他网段、Windows 主机或尚未部署；OA-08 的真机闭环依赖用户确认。
4. **官方 6DoF 手柄与 3 点追踪器是否到货配对**：核查时 `dumpsys input` 只见虚拟输入节点、蓝牙未见已配对控制器；`controller-tracker-harness` 的实时遥测/触觉/24 关节/校准闭环只有 Dry-Run 与裁剪条证据（OA-22）。
5. **Antigravity 侧模型分层执行记录**：`antigravity_state.pbtxt` 的 `last_selected_agent_model` 为占位值，无法证实 12-02/03 编码会话实际使用 Gemini 4 Neon Extra High 及按 X27 的强模型重构；需用户在 Antigravity 侧核对。
6. **相邻主题事实（不在本册修复范围，仅登记）**：`nwverse/persona#21972`（CONFLICTING、无 CI、设备 V1.0.0 有 3 个 ANR、最新 head 待装）、`buffin-ai/buffin#569`（15 CI 过但本地大量 WIP、3 个 ESLint error 待修、protocol 7/32 双轨冲突）、`nwverse/open-lark#4304`（Linux quality gates 红、多为主线存量失败）、哈基米/Antigravity 本地网络入口（ad-hoc 签名+显示名+缺 NSLocalNetworkUsageDescription 根因，靠隧道绕行）、Claude Workflow 扇出无并发限流与统一水位守护、`/tmp/claude-takeover` 原料易失——这些由连接网络/Agent 客户端/Kit-CLI/点子生态等分册与对应泳道承接。
7. **Codex 周额度状态**：私有台账记录其周额度曾 100% used（重置约 2026-12-10），核查期间多个 Codex 会话仍在提交；若后续大批量实现受限，需编排层把 Claude 泳道补丁 PR 与 Haiku 扇出比例上调。

---

## 6. 跨应用补做路线（按 12-19 截止倒排）

- **第 0–1 天（止血与闸门，Claude 文档/脚本 + Codex 分支收口 + 用户决策）**：OA-01 COI/作品决策；OA-02 NetSight 入口壳修复（最高演示风险）；OA-04 签名方案与 release workflow 骨架；OA-26 三处 Geekerwan 失实叙事回灌（30 分钟 docs PR，公开声誉风险）；OA-14 图标选型拍板。
- **第 2–5 天（核心能力补做，Haiku 批量 + Sonnet 关键复核）**：OA-03 Agent 上下文适配器/恢复；OA-11 进度组件；OA-12 FGS/续传；OA-15 HoloVoice 锚定接线；OA-07/08/09 NetSight 视频源/协议/引导；OA-19/20/21 放映室/描图/测量产品化；OA-24 设计系统与六视角评审；OA-25 中英 i18n。
- **第 6–12 天（真机窗口集中验收）**：预约 1–2 个累计约 2–3 小时头显窗口（合并 OA-05 soak、OA-06 录屏、OA-13/15/19/20/22 佩戴验收、OA-07/08 真实设备）；产出 `docs/device-evidence/` 报告、30min soak JSON、1080p 成片与脱敏证据；陌生用户 3 分钟测试。
- **第 13–15 天（提交）**：OA-04 签名 RC + 版本对齐 + Release；OA-01 用户本人报名/Vibe Lab 上传/赛事提交；PR triage/合并（OA-26）；若 Neon WebXR 赛道未确认则转 Global Devpost 英文线（2027-02-01）。
- **并行长期线**：OA-22 示例独立仓与 Good Case 投递、OA-23 Neon IP/画质/真机、OA-17 HoloVoice 消费生态、OA-27 伴侣运维入库演练、OA-28 证据/看板/资源治理。

---

## 7. 必须补做 Top 15（速查；与 OA-01…OA-15 一一对应）

1. 参赛/上架总闸门（COI、实名报名、作品冻结、Vibe Lab/赛事提交）｜not_done｜用户先完成雇主外部参赛 COI 并本人填报名表/接受条款；以 GazeDrop 当前 PR head 冻结 RC，备齐签名包/隐私政策/30min soak/2'45" 实录后由用户在赛事页与 Vibe Lab 提交，Agent 只做草稿与浏览器协助｜用户本人决策与外部提交；Codex 冻结包与技术材料；Claude 合规文档/清单/门禁
2. NetSight 2077 凝视 hack 主线入口回归｜regressed｜重写 NetSightApp 导航壳（首启向导→HUD 义眼雷达+ComputerPanel「我的电脑」双一级入口），恢复 VideoStreamWindow/Stage 与 EYE/HAND/SPATIAL_DATA 权限，加组合根测试防单面板回退，统一 dwell 口径与营销定义｜Codex 在 PR#1 主写；Claude 评审+独立分支补丁
3. GazeDrop Agent 上下文共享旗舰恢复与深化｜regressed/partial｜新增三大 Agent 真实会话 JSONL 适配器与 capture-session，胶囊升 v1.1（session id/transcript SHA/skills），实现 import --resume 原生续跑，恢复头显胶囊预览/Agent chips/dispatch 与 Web 派发，注册 MCP/skill 并录真实 E2E｜Codex 守 daemon/PR 合并；Claude 独立 worktree 做 agentctx/UI/E2E；用户授权注册与窗口
4. 正式签名与版本/Release 流水线｜not_done｜建不入库 keystore（用户保管）+GitHub Secrets/tag 触发 release workflow，五仓+示例统一 versionCode/Name 与 ldflags 版本，apksigner 验签记录，补全 Windows/Linux 伴侣与 HoloVoice 服务包，Android CI 补 Gradle 任务｜Codex 主责 CI/发版；Claude 模板补丁；用户决策签名策略并授权
5. 30 分钟 soak 与真机前台验收流水线｜partial｜落地 scripts/device-smoke.sh 与 `spacepro app accept`（安装对账→ResumedActivity→截图录屏→30–300s soak→脱敏 JSON 入 docs/device-evidence），写 5–10 分钟窗口 SOP 与切回三屏步骤，预约窗口对冻结 RC 逐应用冷启动+soak+ANR 复查并建 BOARD 矩阵｜Claude 脚本/报告/归档；Codex 设备 lane；用户给窗口
6. 1080p 实机 showcase 重录与媒体纠错｜partial｜按各 CONTEST_KIT shotlist 录 2'45" 真实闭环 1080p60（GazeDrop 收发/Agent、HoloVoice 多人字幕翻译、NetSight 凝视拉流控制、Neon 三路线），脱敏入仓/Release；立即更正 GazeDrop/NetSight 互换的两个视频与 SHA，替换 HoloVoice 空片｜Claude 脚本/抽帧/脱敏/剪辑材料；Codex 录制链路；用户佩戴窗口
7. NetSight 三类真实视频源与 ≥30fps 可靠性｜partial｜修 Mac 屏幕录制权限消灭快照 503 并把 MJPEG 15→30fps；接真实 ONVIF/RTSP（无则 MediaMTX 夹具标注）、电视 HDMI 采集棒、Windows gdigrab；补 WHEP 赋值/Android WebRTC、Media3 退避重试与 MJPEG 自动重启、视频状态条；逐源录屏｜Codex/Claude 代码；用户授权屏幕录制并提供摄像头/电视/Windows
8. NetSight HA/米家/Matter 真实协议闭环｜partial｜用户提供 HA 长期令牌/米家 token 路线/Matter 环境；补 Matter commission 与事件订阅、米家 LAN 发现+token 指南、HA 域能力；对灯/电视/插座/空调各完成发现→配对→控制→回读并录屏；矩阵改三态实测标注+验收夹具｜用户提供环境凭据与写授权；Codex/Claude 实现与验收
9. NetSight 新手引导恢复+视线校准+排查帮助｜regressed/partial｜随入口壳恢复五步向导（新增视线校准 dwell 步、Matter 码/令牌获取帮助、结构化排障、跳过/完成持久化/重看），补向导测试与分步实机录屏，10 分钟内连上真实设备出画或控制｜Codex 主责同 PR；Claude 独立分支交付校准/文案/测试；用户全新安装走查
10. 歧路司物体扫描（NetSight 原生+GazeDrop 回归）｜regressed/not_done｜GazeDrop 恢复相机扫描 UI/CAMERA 并 resolve cubic P2；把六级 VLM 后端移植为 netdeck /vision/scan（候选/延迟/脱敏/默认本地），NetSight 加扫描卡与 VisionDeviceMatcher 自动匹配 LAN 设备进 hack 菜单；配真实 VLM 后拍物体→档案→联动视频与基准｜Codex 恢复 GazeDrop；Claude 新分支做 NetSight 集成；用户选 VLM 并提供扫描目标
11. GazeDrop 优雅空间进度组件重做｜partial｜新建 SpatialTransferProgress（渐变环+插值平滑+流线高光+MotionTokens/reduced-motion），单一八阶段连续视图贯穿发现→配对→传输→校验→决定→保存；保存 Job 支持取消、AbortController、EMA ETA、流式哈希；补测试与 20MB/1GB 帧度量真机录屏｜Claude 独立分支（Haiku 扇出+Sonnet 复核）或 Codex 续 PR；用户窗口
12. GazeDrop 后台可靠传输与系统集成｜partial｜加 TransferForegroundService(dataSync)+通知+WakeLock 并迁协程；OkHttp 退避重试或协议 v2 分块续传；Android 收件 journal 跨重启恢复；补 SEND_MULTIPLE/ACTION_VIEW content 与深链 port 直连；后台/熄屏/断连/杀进程矩阵真机取证｜Codex PR 追加或 Claude 分支；用户授权窗口与网络场景
13. GazeDrop 看一眼投送最新组合真机双向验收｜partial｜修 peers 能力字段后，在用户窗口用已装最新包+线上伴侣走凝视选目标→符号核对→中文/Emoji 文件名+≥10MB+Agent 摘录双向 SHA/回执/落盘，加 20MB/1GB/弱网场景并录屏归档｜Codex/Claude 执行取证；用户约 5–10 分钟窗口
14. 全应用图标工程闭环与跨端一致｜partial｜用户拍板 GazeDrop d 系列新图标→SVG 真源+全密度/adaptive/SDF+小尺寸测试+集成出包；统一 HoloVoice web/Android 标识与 PWA 图标；Neon 补 adaptive/密度桶并简化构图；各仓补 ASSET_CREDITS 与素材库 INDEX/许可清洗，审计后接入 affectui 安全子集｜Claude 主做导出/测试/文档（Haiku 批量）；Codex 合入；用户选型
15. HoloVoice 说话人下方实时分人字幕｜partial（核心验收证据空白）｜把 SpatialAnchorEngine 平滑坐标接到 Full Stage 多说话人字幕卡（声纹+VAD+人脸/方位关联，OneEuro/死区/丢失保持，手动钉锚兜底）；探针确认 VST Camera2 landmark 可用性否则降级并修正 SpatialML 措辞；用 2–3 人中英交替真实录音出分人 WER/CER、轮次正确率≥90%、延迟与 EVALUATION.md，拍多人样片｜Codex 改 PR 分支；Claude 基准/评审；用户组织真人对话与佩戴

---

## 附：本文件的证据来源与复用说明

- 本文件全部事实来自本轮 gap-check 工作流对 44 条需求的核查 StructuredOutput（含 16 个 verify agent 与多个怀疑论反驳），关键承重项已由汇总 agent 亲自复核（代码行、`go test`/`vitest` 复跑、apksigner/ffprobe/抽帧、`gh pr`/GraphQL、只读 adb/dumpsys/run-as、curl 本机伴侣健康端点、SHA-256 对账）。
- 关联文档：`docs/BOARD.md`（W15–W20/W23–W32）、`docs/handoff/MASTER_BACKLOG.md`（T17/T18/T20/T44/T46–T51/T53/T57/T58）、`docs/research/claude-sweep/pico-store-clones.md`、`geekerwan.md`、`avp-design-porting.md`、`captions-offline.md`、各应用仓 `README.md`/`docs/CONTEST_SUBMISSION_KIT.md`/`docs/PROTOCOL*.md`、QA 证据树 `~/Downloads/PICO-XR-QA-2026-12-0{3,4}/`（本机、未入 git、含敏感素材，引用时已脱敏）。
- 本文件只写于 `pico-space-pro-kit-claude` worktree；后续应由编排器与其余 `GAPS_*.md` 分册去重合并、把 OA 条目转成 BOARD 任务号并按「修复→独立 verify 复跑实际命令→签字」闭环；提交前须通过 `scripts/zero-leak-audit.sh`。
