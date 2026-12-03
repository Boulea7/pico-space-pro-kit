# 未完成与待补做清单 · 游戏与商店复刻

**主题范围**：过山车 3A 化（成熟素材、互联网热梗、创意关卡）、更多惊艳空间游戏、赛博朋克 2077 / 霍格沃茨风格游戏 Demo、模型自主做 VR 游戏并自己戴机玩通、Depthray 等收费应用的开源复刻与批量平权矩阵、素材复用管线（建模 / PBR 贴图 / 音效 / 动画 / icon）与许可分轨。

**文档定位**：W15–W20 六项缺口核查之「游戏与商店复刻」分册；`MASTER_BACKLOG.md`（T01–T66）的游戏/复刻输入；与 `../BOARD.md`（W1–W32）配套。本文件只写这一份，不改动任何代码树。

**核查窗口**：2026-12-04 03:1x–03:55 CST，结论带 verified-as-of 时间；并行 Agent（Codex 多会话、Claude autosync、其他核查 Workflow）仍在写入，部分状态在本文件落盘后可能继续变化。

**核查方法**：全程只读——仓库文件 / git / `gh` 只读 API / 公开网页与 npm 元数据核验 / adb 只读查询（包管理、dumpsys、只读 logcat、`ls /sdcard`）/ 公开 Release 视频下载到临时目录抽帧 / 截图目视。核查 lane 未安装、未启动、未修改设备或仓库；本文件是该 lane 唯一新增产物。

**证据基础**：本 Workflow 23 条源需求的双提取核查结论（每条带出处提示编号 `AGY#` / `CODEX#` / `CLAUDE#`、验收标准、证据与缺口），以及已落库调研：`../research/claude-sweep/pico-store-clones.md`、`../research/claude-sweep/geekerwan.md`、`../research/claude-sweep/vr-game-inspo.md`、`../research/claude-sweep/free-3d-assets.md`、`../SPATIAL_GAME_STUDIES.md`、`../OS6_APP_EXPLORATIONS.md`、`../APP_FUNCTIONS_CATALOG.md`、`../CONTROLLERS_AND_TRACKERS.md`、`../CONTESTS_AND_AWARDS.md`、`../DEVELOPER_FIELD_NOTES.md`、`../PLAYSTATION_AND_BEYOND_VISION.md`。大量真机 QA 原始证据在本机 Downloads 的 `PICO-XR-QA-2026-12-0{3,4}` 目录（未入 git、易失），本文件引用其结论并要求入库。

**公开仓边界**：不含设备序列号、内网地址、令牌 / Cookie / 密钥、代理订阅、个人账号信息与公司内部材料；测试机统一称「Pico Space Pro 测试机（型号 B3110，PICO OS 6.3.0 / Android 16）」。2077 / 霍格沃茨 / Kiroshi / ctOS / 奶蛙等名称仅作为合规风险与主题分析出现，不包含任何受版权保护的素材。

---

## 一、状态统计

### 1.1 源需求（23 条）核查结论分布

| 核查结论 | 数量 | 源需求 |
|---|---:|---|
| 有完整只读证据、总判定 **partial**（交付真实但验收闭环未完成） | 14 | 全 XR 开发栈打通（AGY#30–33）；官方能力地图与共享模块（CODEX#26/29、AGY#30/61）；NetSight 2077 CyberDeck 复刻（AGY#29/60/63/71/74）；模型自做自玩完整 VR 游戏（AGY#78、CLAUDE#1/4）；素材许可分轨与全量审计（CODEX#29 等、AGY#74、CLAUDE#1）；2077 风格完整游戏 Demo（AGY#78/60、CODEX#30、CLAUDE#1、AGY#63）；霍格沃茨风格魔法游戏（AGY#78/60、CODEX#30、CLAUDE#1、AGY#63）；3–5 款游戏矩阵（CODEX#30、CLAUDE#1/3、AGY#71、CODEX#26、AGY#61/78）；Space Pro 独有能力核心化（AGY#56/60、CODEX#26、AGY#61、CLAUDE#1）；外部调研灵感库（CODEX#30、CLAUDE#1/3、AGY#71/78、CODEX#26、AGY#5/34/63/29）；Depthray 复刻（CODEX#26/29、CLAUDE#1）；统一 DoD 与 Haiku 评测质量门（AGY#63/75/76/71/72/73、CODEX#31/33/5、CLAUDE#1/3）；Agent 一条龙验收流水线（AGY#60/66/73/76/80、CODEX#26/25、AGY#68）；持续回扫结构化台账（AGY#77/63/71、CLAUDE#4/1） |
| 本批未附独立证据块（`v=null`），列入第五节「无法核实」，关键事实被其他条目旁证 | 9 | 6DoF 手柄 / 追踪器 / PS VR / Switch / Xbox 外设（AGY#50/60/63、CODEX#8）；GazeDrop 全需求（AGY#74、CODEX#4/24/25/26）；过山车 3A 化全量标准（CODEX#29、AGY#78、CODEX#5、CLAUDE#1、AGY#63/75/74）；统一素材管线（CODEX#29/3/5/2/9、AGY#74、CLAUDE#1、AGY#75）；批量商店复刻矩阵（CODEX#29/26、CLAUDE#1/3、AGY#63）；上线级性能与舒适度（CODEX#20/29、AGY#63/44/46）；公开仓库规范化迭代（AGY#60/74/25、CLAUDE#1、AGY#73、J10）；开发者账号 / 上架 / 比赛 / 变现（AGY#63/56、CODEX#20/33、CLAUDE#3、AGY#61）；Haiku 并行产能方法论（CLAUDE#1/2、AGY#78、CODEX#31/29/32/27、AGY#63/73/75） |

没有任何一条源需求可以判为「全部验收标准达成且未被推翻」。

### 1.2 本清单登记项统计

| 分区 | 数量 | 编号 |
|---|---:|---|
| **必须补做** | **18** | M01–M18（主判定：not_done 6、regressed 1 且 M10 含存活回归、partial 11） |
| 被怀疑论复核推翻 / 证伪的「已完成」声明 | 7 组 | 见 2.0 表 |
| **做了但不够好（done_weak）** | **10** | WK1–WK10 |
| **确认做好（done_well，未被推翻）** | **11** | OK1–OK11 |
| **无法核实 / 需硬件或用户动作关闭** | 9 条源需求 + 6 类设备门项 | 见第五节 |

M 项总览（按对用户的重要性排序；「门」列表示是否必须用户本人动作或让出设备窗口）：

| ID | 事项 | 主判定 | 首选执行者 | 用户/设备门 |
|---|---|---|---|---|
| M01 | NetSight / CyberDeck 2077 凝视 Hack 旗舰返工 | regressed | Claude 决策备忘录+真实切片；Codex 修分支 | 方向决策、设备窗、协议凭据 |
| M02 | Neon Coaster 过山车 3A 化与真机验收收口 | partial | Codex 主仓收口；Claude+Haiku 评测 | 佩戴窗口、主观验收、发布授权 |
| M03 | Depthray 开源复刻立项与交付 | not_done | Claude 主导新仓；Codex 协调抽码 | 建仓授权、设备窗、范围决策 |
| M04 | 霍格沃茨 / 魔法学院探索解谜游戏 | not_done | Claude+Haiku 独立新仓 | 建仓授权、设备窗、IP 路线 |
| M05 | 2077 风格完整黑客游戏 Demo | partial | Codex 加章节或 Claude 新仓 | 路线选择、IP 边界、设备窗 |
| M06 | 游戏矩阵：三件套加深 + 2–3 款新品 + 展示页 | partial | Codex 三件套；Claude+Haiku 新品/矩阵页 | 设备窗、建仓授权 |
| M07 | Space Pro 独有能力「决定玩法」旗舰 + 能力台账 | partial | Claude 台账+MR 桌游切片 | 设备窗、手柄到货 |
| M08 | 手柄 / 震动 / 追踪器实测与 PS/Switch/Xbox 验证 | not_done | Codex 设备验收；Claude 跨平台调研 | 硬件到货确认、设备窗 |
| M09 | 素材许可双轨制度 + 全量审计 + IP 清洁 | partial | Claude+Haiku 制度/脚本/台账；Codex 改名 | COI 合规、发布授权 |
| M10 | 统一 DoD 质量门 + Haiku 九视角评测 + PR 阻断清零 | not_done+regressed | Claude 调度 Haiku；Codex 修 P1 | 用户走查签认 |
| M11 | 一键真机验收流水线 + 媒体规范 + 排队回滚 | partial | Claude W23/W25 落地；Codex 执行 | 30–45 分钟设备窗 |
| M12 | XR 全栈底座：Unity / OpenXR APK、Web 闭环、CLI | partial | Claude 补 Unity/OpenXR；Codex Web/合并 | Unity 安装授权、CLI 全局安装授权 |
| M13 | 统一能力地图 + 逐 app 映射 + 共享模块层 | not_done | Claude+Haiku 文档；Codex 抽模块 | 分支合并协调 |
| M14 | 素材管线产品化 + CC0 池接入 + 专业 icon | partial | Claude+Haiku 治理/导入；Codex 集成 | affectui 授权确认、icon 终选 |
| M15 | 比赛 / 上架 / 开发者账号 / COI / 变现作战包 | not_done | Claude 备料；用户本人办理 | COI、实名、报名、收费逐项授权 |
| M16 | 单一权威需求台账 + GitHub issue 化 + 持续回扫 | partial | Claude 台账/脚本；编排回灌 | 批量建 issue 写授权 |
| M17 | 七个 PR 与仓库收口治理（合并/Release/证据入库） | partial | Codex 自有 PR；Claude 文档/persona 准备 | 合并/发布授权 |
| M18 | Haiku 并行生产线固化 + 资源/Worktree 治理 | partial | Claude 技能/调度；Haiku 执行 | 清理授权 |

---

## 2. 必须补做

### 2.0 被怀疑论复核推翻或证伪的「已完成」声明

这些声明在多份 README / PR 正文 / Release 说明 / 私有台账中被当作既成事实，但本轮只读核查用抽帧、解包、API 回读、`gh` 实测证明其不成立或名实不符。补做时不得再引用为验收证据。

| # | 被声称的 done | 核查硬证据 | 真相与处置 | 归入 |
|---|---|---|---|---|
| X1 | NetSight v0.2.0 showcase 是「完整 2077 × Watch Dogs 式 CyberDeck 体验」 | Release 视频 ffprobe 仅 4.315s / 1920×1080 / 30fps；抽帧为暗色设备网格缓慢平移 + 「快速破译面板待命」，无凝视锁定环、无视频窗拉起、无动作执行；桥接实时 API 显示 Home Assistant / Matter / 米家 / ONVIF / 电视适配器全部 `configured=false`、anchors 为空、无 credentials；当前 PR 入口 `NetSightApp.kt` 仅渲染 `ComputerPanel()`，HUD + VideoStream + Stage 成为树中死代码 | 旗舰闭环从未在真机端到端跑通；活跃分支实质把产品收敛成电脑指标小窗，且伴随权限缺失与 Back 回归。必须先做方向决策再返工 | M01 |
| X2 | Neon Coaster Release showcase 是「头显沉浸 VR 实机游玩」 | 视频 10.33s，抽帧确认是 PICO Home 绿色山景环境中悬浮的 2D 应用窗口，窗口内为旧品牌「霓虹夜城 2077」UI、全程得分 0、无沉浸双目画面；仓库 git 历史无任何 mp4；设备 ScreenRecording 只有 12-02 两段早于游戏首装的录像 | 现有视频是窗口模式短片且品牌已过期；2:35 实机 shotlist 至今只是计划 | M02 / M11 |
| X3 | 四个主题应用的 showcase.mp4 构成实机演示证据 | 时长实测：GazeDrop 6.2s、HoloVoice 5.7s、NetSight 4.3s、Neon 10.3s，均 1920×1080@30；抽帧均为数秒单屏窗口 UI；QA 目录中较长录像（17s / 38.7s / 26.6s）经抽帧与 JSON 来源核实为 macOS 桌面浏览器录制 | 没有任何一条覆盖完整交互链路的头显视角录屏；媒体交付规范与 `app accept` 流水线缺失 | M11 / M10 |
| X4 | spacepro Skill「分层于官方 @picoxr/pico-cli@1.0.0 与 PICO-Intelligent-Plugins」 | `pico-cli` 不在 PATH；mise / 全局 node / 各 npx 缓存均无该包；`spacepro doctor --json` 的 pico_cli 检查为 warn；`serve-webxr-demo.sh` 第 38 行遇缺 CLI 只打印手工提示并静默回退 | 文档声称的官方 CLI 层当前断链，kit 内 wrapper 因 LookPath 失败而休眠；文档复现路径在本机不可直接执行 | M12 |
| X5 | 用户初始前提「Depthray 写得很烂，用的全是 PICO 官方自带接口」 | 商店档案：Depthray `com.woodfordxr.depthray` 1.1.6(vc29)，免费本体 + ¥59.9 IAP，114 条评分 91% 推荐；组件为开发者自有 `com.gilleece.vrplayer.PlayerActivity`（与同源开源播放器项目相关）；深度转换是端侧自有 mono2stereo 工程（MiDaS/ZipDepth 类路线）；SDK 类型检查与 CameraService 只读核对确认 PICO 未向第三方开放 mono2stereo API、普通 Camera2 无标准深度流；Depthray 本身不含深度测量 / 空间扫描功能 | 前提需校准：Depthray 是高质量 2D→3D 影院播放器标杆，不是「烂应用包装官方能力」；「深度测量 / 空间感知」是 Point Ruler / AirScan 另一条产品基线。复刻立项必须按两条基线分别规划，避免按错误假设重复建设 | M03 / M13 |
| X6 | Claude 泳道 W23「`spacepro app` 生命周期 + `app accept`」、W25「device snapshot」标注「实现中」 | 对应 worktree 分支 `claude/cli-app-lifecycle`、`claude/cli-device-snapshot` 的 HEAD 均停在基线 `fd3a70a`、工作区干净、无超出基线的提交 | 一键验收命令尚未落地；目前只有 sideload / capture-shot / capture-video / perfetto / soak-test / verify-apk 等零散原语 | M11 |
| X7 | MASTER_BACKLOG T51「Depthray 复刻立项」与 W27 WordSpace 已启动 | GitHub 实测 Boulea7 名下无 depthray-open 等复刻仓；本地 `wordspace-xr` 目录无任何 git 提交、是 spatial-compose-kotlin 的原样拷贝（applicationId 与 README 未改、无单词业务代码）；`meme-museum-xr` 仅有空 docs 目录 | 补做管线刚搭脚手架，无任何复刻产品代码；T51/T52 仍属 not_done | M03 / M06 / M13 |

---

### M01 · NetSight / CyberDeck：2077 式「凝视设备 → 调出画面 + 操作菜单」旗舰返工

- **出处编号**：AGY#71（用户原话「完全没有达到极客湾…实在差太多了」，要求删假演示模式、交互式教程、Hack 任意显示器/电视/摄像头、打通 Matter/米家/Home Assistant、能力全开）、AGY#29、AGY#60、AGY#63、AGY#74；台账 T40/T41/T42；BOARD W28。
- **判定**：**regressed**——核心闭环从未达成（not_done），而活跃 PR 把旗舰入口收敛成电脑指标面板，造成死代码与权限/返回键回归；v0.2.0 的对外宣传被 X1 证伪。
- **证据**：
  - 极客湾片尾项目经 `../research/claude-sweep/geekerwan.md` 逐帧取证：真实身份是极客湾自研内部演示 CyberDeck（包名 `com.cyberdeck.mr`，Kotlin 类 `CyberDeckController / QuickhackMenuPanel / VideoStreamWindow / SpatialWindowManager / LowLatencyCamDecoder`，MediaCodec 低延迟解码），栈为 PICO Spatial SDK + Kotlin + 官方 pico-cli/MCP + Antigravity；CyberDeck 未开源。报告关键事实已经独立复核（npm 版本时间线、PICO-Intelligent-Plugins 仓库、10 个引用 URL 9 个可达）。
  - `netsight-mr` 约 1.04 万行 Kotlin + 约 5100 行 Go 桥接是真实资产：`GazeOpticsFsm`（SCANNING→ACQUIRING→LOCKED→DECK_OPEN→EXECUTING）、`HardwareVideoPlayer`（Media3 RTSP/HLS/MJPEG）、`OpticsShaders`、12 套协议适配器（miio 0x2131+AES-128-CBC、Home Assistant、Matter、ONVIF WS-Discovery/PTZ、CastV2 protobuf、webOS/tizen/airplay/macos_host）与 531 行适配器测试，CI 全绿；生产路径无 mock（假数据仅存测试夹具与已被否定的 v0.1 SimGrid scratch 素材）。
  - 但桥接实时只读 API 证实：health=live、12 设备发现、5 live_ready，唯一 LIVE_READY 且 has_video 的是本机 Mac（真实 CPU/内存/活动应用采样）；Q990H 音响等为 CastV2 发现；所有协议 hub `configured=false`、`/api/v1/anchors` 为空、状态目录无 credentials；无任何 action/execute 成功回执或控制录屏。
  - 唯一被真机验证的闭环是「配对电脑 → CPU/内存/GPU 指标」（device-verification-final.json 含截图与 SHA；Windows 伴侣采样与 CIM 交叉一致），QA 文档明确把智能家居/摄像头控制列为另一套未授权范围。
  - 已核实存活 P1：当前 head `AndroidManifest.xml` 仅声明 INTERNET + ACCESS_NETWORK_STATE（设备已装包同样只有这两项且 granted），EYE_TRACKING/HAND_TRACKING/SPATIAL_DATA/多播权限缺失，`EyeTrackingProvider` 在 runCatching 中静默失败——凝视拉设备的核心链路在现版本不可用；`LaunchActivity` 无 OnBackPressed/OnBackInvoked 分发，系统 B/Y 返回可能直接 finish；PR#1 有 25 条未解决机器人线程。
- **缺口**：① 方向决策（A 恢复并完成 CyberDeck 旗舰 / B 诚实收敛为电脑面板并清理全部 2077 宣传）；② 真实设备检测与世界坐标（DetectorHook 仍是空 stub、检测坐标为合成）；③ 「凝视/手柄注视真实设备 → 3D 定位 → 实时画面窗 → 菜单真实控制」端到端真机录屏；④ Matter/米家/HA 至少一个真实连通并执行控制；⑤ 5 分钟交互式新手教程（教练步骤 + 完成检测 + 失败反馈，目标全部来自真实扫描）；⑥ 权限与 Back 回归修复、PR 线程清零。
- **补做方案**：
  1. Claude 泳道先出 `docs/handoff/NETSIGHT_DIRECTION_DECISION.md`（T40 备忘录）：A/B 两案的文件级 patch 计划、工作量、比赛影响与证据清单，交用户拍板；推荐 A 的缩小垂直切片。
  2. 决策后 Claude 从 `netsight-mr` main（67267ef）开 `claude/mr-gaze-real`：实现真实 DetectorHook（Camera2/SpatialML 输出世界坐标，替换空 stub）；恢复 `NetSightHudScreen + VideoStreamWindow + Stage` 为默认入口，`ComputerPanel` 降级为 HUD 内设备详情子窗；新增 5 步交互式教程（扫描网格→配对本机桥→凝视在线 Mac 看到真实屏幕流→在动作甲板执行一次安全动作→1.5s 长按高危确认），禁止 SimGrid/占位节点；Stage 增加「一键把凝视设备钉到现实」锚定（复用 WorldTrackingManager 与桥 `/api/v1/anchors`）。
  3. 零凭据先闭环两类真实目标：local-host（Mac 屏幕 MJPEG + 带时间戳窗口核对 + host-telemetry/音量动作回执）与 Q990H（CastV2 音量/静音/播放，拍到音响响应）；再在用户授权下配置 HA LLAT 或米家 token（仅入本机 0600 状态库，不入库不输出）或 Matter Server，完成一次灯/开关控制并留脱敏回执。
  4. Codex 泳道修 PR#1 存活 P1（补权限或改不依赖眼动权限的控制器方案并同步宣传口径、恢复 Back 分发）、分诊 25 条线程；Windows 伴侣采样与面板打磨作为有效资产保留合并。
  5. 设备窗口内录 2–3 分钟真实闭环成片，替换 4.3s 网格片；调研报告 `geekerwan.md` 收入 netsight-mr `docs/RESEARCH_CYBERDECK_FORENSICS.md` 并互链；补 `docs/ASSET_LICENSES.md` 与 `docs/REVIEWS/`。
- **建议执行者**：Claude 泳道（决策备忘录、真实检测切片、教程、文档与评审归档；Haiku 并行做协议/UI/文案核查）；Codex 泳道（活跃 PR 分支的权限/Back 修复、线程闭环、设备 QA 队列）；**用户本人**：拍板 A/B、给出 20–30 分钟头显窗口、提供 HA/米家凭据或确认只用零凭据目标、确认 12-19 参赛与 COI。
- **关闭标准**：一条含凝视锁定环 → 真实设备画面 → 真实控制状态变化的头显视角录屏 + 桥 action 回执 JSON + 权限/Back 修复合入 + Haiku 九视角评审无 P0/P1。

### M02 · Neon Coaster 过山车：从「很屌但太简陋」到 3A 级可上线作品的收口

- **出处编号**：CODEX#29（「确实很屌，但是太简陋了」；3A、成熟素材、奶蛙热梗、多 Agent 极致优化）、AGY#78（模型自做自玩、2077/霍格沃茨题材、过山车必谈）、CLAUDE#1（大量 Haiku、成熟 IP 素材、抽象拆分）、AGY#63、CODEX#31、AGY#75、AGY#74；台账 T47/T48/T49/T50/T57；BOARD W6。
- **判定**：**partial**——返工量真实且质量纪律高（三路线、44 测试、CI 绿、桌面 6 分钟 soak），但验收标准的硬项（震动、双目帧率、沉浸录屏、教程/胜负、奶蛙梗、3A 画质、真机长稳、发布闭环）未完成。
- **证据**：
  - `neon-coaster-xr` 为真实 TypeScript/Three.js/WebXR 工程（非测试 TS 约 1.19 万行）：雨线城 Rainline City（1163m、无人机射击、加速门、子弹时间、×8 连击）、魔导城堡 Arcane Castle（1066m、施法打幽灵/星环/屏障）、潮汐邮路 Tidepost（598m、三邮戳集印 +600 分，实测单圈 38.756s）；4 模式、localStorage 排行榜 + 9 双语称号（含旧存档改名迁移测试）、暂停/设置/中英 i18n、程序化 WebAudio 全套；44 个测试全过；PR#1（feat/station-boarding）CI 全绿，最新 head a82d811 后 Codex 评审 `has_any_findings=false`。
  - 桌面深度 QA：三路线 60fps、帧间隔 p95 16.7–16.8ms、三角面 6.7–10.8 万；365.9s 八段连续 21,765 个间隔、0 个 >50ms、0 上下文丢失、资源计数稳定；12-03 真机旧包有站台/两路线真实 WebGL framebuffer 截图（已目视确认真实渲染）与控件全循环 CDP 记录。
  - 硬缺口（逐条有 grep/文档自承证据）：全仓 `haptic/vibrat/rumble/actuate` 零命中——**手柄震动完全未实现**；README 中英均写明「72–90 FPS 为设计目标，尚无头显持续帧率测量」，唯一帧率采样是设备 2D 窗口 8s rAF 中位 11.1ms（actualImmersiveSession:false）；无交互式新手引导（仅一行静态提示）；设置项不持久化；无生命/失败/终局胜负（分数攻击型）；奶蛙/奶泡梗零落地（grep 无 frog/奶蛙，Tidepost 只有原创牛奶瓶邮差）；城堡路线几乎全程序化图元 + Canvas 纹理，唯一 GLB 车厢仅 63KB 且无 .blend 源，已下载的 Kenney Coaster Kit（183 GLB）与 Quaternius 奇幻包未接入；Release 视频见 X2；PR#1 仍 OPEN（33 条 review 线程）、main 停在 v0.1.0 双路线旧状态、GitHub 描述与 Release 仍带 NEON COASTER 2077 品牌（改名仅在未合并分支，内部 track id `nightCity2077` 仍有 38 处引用与深链）；设备装机版本落后/品牌旧（03:46 有一次带哈希原位升级到 9a0dff6e，但最新 a82d811 候选未佩戴验收）；无 30 分钟真机 soak、无 Spatial 多窗口利用。
  - 用户侧正反馈与挂账并存：群内 12-03 晚称「这个 Agent 搓 pico vr 游戏确实挺厉害的」「过山车这种级别游戏基本自定义了」；INTENT_MAP C2 仍记更早评价「确实很屌，但是太简陋了」，改名 + Tidepost + 灯光迭代后缺一次用户佩戴主观验收。
- **缺口**：震动与手柄全操作真机签收；双目 ≥72（冲 90/120）帧率与帧时间/热数据；2–3 分钟沉浸整圈录屏；交互式教程 + 设置持久化 + 可选失败/目标态；奶蛙梗核心玩法关卡（行为/台词/奖励，合规分轨）；3A 画质升级（Bloom/PCF 软阴影/PMREM IBL/LOD/纹理压缩）与 CC0 素材接入；30 分钟 soak + 多窗口评估；PR 合并、v0.2.0 Release、品牌清洁与 QA 证据入库；用户「敢不敢对外演示」结论。
- **补做方案**（按 ROI 排序）：
  1. **震动（明确验收硬项，1 个小 PR）**：`core/xrInput.ts` 取 `controller.gamepad?.hapticActuators?.[0]`，封装 `pulseFire/hit/stamp/boost/lap` 参数（如射击 0.35/40ms、命中 0.7/80ms、盖戳 0.9/120ms、完圈长震），在 gameEngine 命中/盖印/过圈事件调用；窗口 WebView 路径经 MainActivity `@JavascriptInterface` 加 Android Vibrator 桥；新增 haptics 参数断言测试；真机清单逐项验双柄。
  2. **教程与持久化**：首登 4 步引导（选雨线城→射线瞄准无人机→扳机看连击→穿加速门/暂停），用现有 i18n + 3D HUD 高亮，localStorage 记已读；语言/静音/舒适/模式/画质写入 localStorage；每圈结算升级为任务卡（目标分/邮戳/用时），可选轻量失败规则（无人机逃脱扣能量、能量耗尽可重开）以闭合「胜负」字面要求，或在文档明确分数攻击设计取舍并请用户确认。
  3. **内容深度与梗**：在轨道插件架构上加 1–2 条带分段遭遇的 5–8 分钟关卡；新增奶蛙创意关卡（奶蛙角色有行为/互动奖励/可复述钩子与 2–3 个传播高光），Haiku 批量生成关卡数据/文案/测试用例，Sonnet 级 Agent 集成；梗素材走 CC0/原创或仅进 `noncommercial` 分支。
  4. **画质与素材**：开 `claude/cinematic` 分支做 Bloom/阴影/IBL 与 PerfGovernor（动态分辨率/foveation/粒子降级）；把 pico-asset-library 的 Kenney Coaster Kit、Quaternius 奇幻包经 glTF-Transform 子集化接入并补 THIRD_PARTY_NOTICES；Blender 自制车厢/模块并提交 .blend 或可重建脚本；三路线双目 90Hz 各 3 分钟出 p50/p95/GPU/温度报告与前后对比。
  5. **真机与收口**：用户窗口内后台非干扰装最新包 → 佩戴 10–15 分钟按清单验双柄/震动/沉浸 VR+AR 座舱/舒适暗角/系统菜单暂停静音/帧率；录 2–3 分钟沉浸成片；跑同版 30 分钟多路线 soak；Codex 闭环 PR#1 33 线程后合并 main、改 GitHub 描述去 2077、打 v0.2.0（16KB 对齐 APK + SHA256 + 分开标注桌面/头显实测数据）；把 Downloads QA 验收 md/JSON/脱敏视频复制进 `neon-coaster-xr/docs/qa/` 并建 QA_LEDGER（finding→修复 commit→测试→真机状态）。
- **建议执行者**：Codex 泳道（neon 主工作树单一写入者：合并、震动/性能/发布、设备 QA 队列）；Claude + Haiku 集群（六视角试玩评测报告 `docs/handoff/GAME_PLAYTEST_COASTER.md`、教程/持久化独立分支 PR、奶蛙关卡数据、素材导入批次、QA 台账入库、`skills/game-playtest-line/SKILL.md` 生产线固化）；**用户本人**：佩戴验收与主观结论、是否授权装新包/合并/发 Release/上传视频、对「分数攻击 vs 失败态」「原创致敬 vs IP 分支」两个取舍拍板、COI 与参赛赛道确认。
- **关闭标准**：头显沉浸录屏含完整一圈 + 震动可感知记录 + 持续帧率 ≥72（目标 90）数据 + 30 分钟无崩溃报告 + Haiku 评测 P0/P1 清零 + v0.2.0 Release 媒体与台账齐全。

### M03 · Depthray 类收费应用开源复刻：对照表 → 独立仓库 → 可安装超越版

- **出处编号**：CODEX#26（用户原话「有一个叫 Depthray 的应用，写得很烂…用的各种接口和能力…都是 pico 官方自带的…复刻一个开源版本…卖 60 块钱。我们要平权」）、CODEX#29、CLAUDE#1；INTENT_MAP D1；台账 T51/T52；BOARD W30。
- **判定**：**not_done（复刻产品）**；调研与垂直切片（Parallax Studio + Point Ruler）扎实但只是切片，且 X5 纠正了前提。
- **证据**：
  - 深度档案已落 `../research/claude-sweep/pico-store-clones.md` 第一节与 `/tmp/claude-takeover/pico-store/` 原始 JSON：Depthray 功能面（H.264/HEVC/VP9/AV1 宣称 4K120、HDR/杜比视界、AC-3/DTS、本地/USB/SMB/DLNA/Plex/Emby/Jellyfin、SRT/ASS/PGS、10+ 影院环境、内置浏览器、content:// 集成）、定价与评分分布、110 条评论；差评主题 = 上线支付事故、SMB 无自动发现与中文输入、IAP 不退、光标 bug、黑屏。
  - 现有切片在 kit PR#1 分支：`examples/stereo-viewer`（Parallax Studio，约 1000 行 Kotlin：StereoConverter 逐像素重投影 + 遮挡取样 + 2% 视差上限；LiteRT MiDaS v2.1 small 256 FP16，权重哈希已登记，GPU→XNNPACK→CPU 回退；快速估深/外部深度图；MediaCodec 自适应每眼 256–640；音频时钟；中英 Compose UI；StereoImage SideBySide 输出；23 个 JVM 测试；真机后台 2.681s 发布 62 幅双眼位图 = 22.75fps、MiDaS GPU 166ms/帧；0.3.0 有声版 14 测试在 Android 15 模拟器通过但 APK 未装机）；`examples/spatial-measure`（Point Ruler：PlaneTrackingManager + HMD 射线求交两点测距，20 测试；合成 0.500m 精确、500 次随机变换误差 1.1e-6m；实物卷尺协议已写但未佩戴测定）。
  - 缺口硬证据：全仓无 `docs/DEPTHRAY_COMPARISON.md` 或 `docs/clones/`；无 depthray-open 仓 / Release；源码 grep `blur/glass/animate/AnimatedVisibility` 零命中（液态玻璃仅在 `pico-design-lab/glass/` HTML 原型）；无 Depthray 原版运行截图/录屏/抓包；设备上 stereo 0.2.1/measure 0.1.0 落后源码 0.3.0；功能面缺 SMB mDNS + 中文 IME、字幕、布局/眼序记忆、播放列表、DLNA/Plex、HDR/音频解码、影院环境；CI 不跑 Android；450MB 合集 ZIP 只在 Downloads 且声明无前台验收。
- **缺口**：仓库内中英对照表（功能/流程/定价/官方 API × 开源覆盖状态 + 证据）；原版实机走查录屏（含 IAP/解锁页/SMB/字幕）；干净室分析（授权后 adb pull 已装 APK 到隔离目录静态分析，不复制代码/素材）；独立仓 `Boulea7/depthray-open`（MIT/Apache）+ 一键构建 + Android CI + Release APK/SHA256 + 中英 README + THIRD_PARTY_NOTICES；佩戴端到端验收与卷尺精度；玻璃 UX 移植；按 ROI 的功能补齐；与原版对比截图/视频。
- **补做方案**：
  1. Claude 泳道在 `pico-space-pro-kit-claude` 独立分支立即写 `docs/DEPTHRAY_COMPARISON.md`（中英）：把「2D→3D 立体影院」与「空间测量」拆成两条产品基线；逐功能列 Depthray 行为/定价/流程/API 与 Parallax/Point Ruler/tracing-table 的覆盖（已实现/部分/未做/不适用）及证据 SHA/测试 XML/QA JSON；同步产出 `docs/clones/depthray-open/MAPPING.md` 模板。
  2. Haiku 集群并行：整理 110 条评论差评主题为需求优先级、起草 SMB/字幕/格式的技术调研与许可清单（ZipDepth MIT 等）、起草英文 README 与 THIRD_PARTY_NOTICES；Sonnet 对证据核验。
  3. 用户授权建仓后，Claude 主导 `depthray-open` v0.1 骨架（玻璃 starter + lint + CI + 模板），等 PR#1 合并或从 v0.3.0 tag 抽取 stereo-viewer/spatial-measure 代码（不从 Codex 工作树拷贝，避免漂移）；Codex 协调代码抽取与 Android CI（JDK21 + testDebugUnitTest + assembleDebug）。
  4. 设备窗口（10–15 分钟）：装 stereo 0.3.0 与 Point Ruler，按现成协议做眼序/融合/舒适度/SAF/60s 帧率热/音画延迟录屏；卷尺 0.5/1.0m 各 5 组；授权 SPATIAL_DATA 验真实平面扫描；同步对已装原版 Depthray 走查录屏，产出对比素材。
  5. 功能补齐按差评 ROI：SMB 自动发现（mDNS/WS-Discovery）+ 中文 IME + 连接诊断 + SAF/USB 目录 → 字幕与 SBS/OU/180/360 布局识别 + 眼序记忆 + 播放列表 → WebDAV/DLNA + CC0 影院环境 → HDR/音频；转换侧做时序稳定与遮挡填充并量化。
  6. UX：把 glass/c-liquid tokens 移植为 Compose 材质与动效（reduced-motion、安全区、无黑边），过视觉评审。
- **建议执行者**：Claude 泳道（对照表、干净室、新仓骨架、Haiku 流水线、玻璃移植方案，可主导 T51）；Codex 泳道（stereo/measure 代码与 PR#1 合并、Android CI、设备 QA）；**用户本人**：建仓与发布授权、头显窗口、范围决策（Depthray 全功能大迭代 vs「开源立体影院 + 空间尺」双产品先行）、是否把该项目作为 12-19 参赛旗舰。
- **关闭标准**：公开仓 + Release 签名/调试说明 APK + 对照表与 MAPPING 入库 + 真机对比录屏 + 核心转换/测量能力逐项验收 + Haiku 评审无阻断。

### M04 · 霍格沃茨 / 知名魔法电影风格：可探索城堡 + 咒语解谜的完整游戏（新类型）

- **出处编号**：AGY#78（「最好跟 2077 之类相关，可以复用 Unity 素材或比较出名的电影，比如霍格沃兹之类的。还有过山车这种 VR 必谈话题」）、AGY#60、CODEX#30（「不要局限在过山车…要惊艳」）、CLAUDE#1、AGY#63；INTENT_MAP C1/C3；台账 T54；BOARD「下一批」。
- **判定**：**not_done（验收要求的类型交付）**；现有 `arcaneCastle` 只是 Neon 内 58.7s/圈的轨道施法打靶路线，不是可探索解谜游戏；霍格沃茨 IP 学习版也从未制作。
- **证据**：`neon-coaster-xr/game/src/worlds/arcaneCastle.ts`（1278 行）含 1066.2m 闭合样条、哥特尖塔/漂浮金蜡烛 shader/符文环/龙焰/湖面倒影、14 个交互目标（5 ShadowWraith + 6 StarlightBoostRing + 3 ArcaneBarrier）与计分/FX；但 `core/xrInput.ts`（357 行）只有 pointer/select，**全文件无 locomotion/teleport/thumbstick**，相机锁轨道；无解谜、任务线、通关目标、学院收集进度；无教程状态机；魔法路线单圈约 58.7s，无 10 分钟级连续实机；GitHub 无魔法独立仓，全盘无 hogwarts/wizard/magic-game 目录，neon 仓 grep `hogwarts/霍格沃茨/harry potter/avada` 零命中（走的是完全原创泛奇幻路径）；pico-asset-library 中 Quaternius Fantasy Props MegaKit（CC0）、Characters Fantasy Races、Animated Knight/Monsters、Bestiary Dungeon、3D Card Kit Fantasy、Modular Outfits 与 Kenney game-icons/digital-audio/impact-sounds/music-jingles 全部已下载但魔法游戏完全未消费；城堡唯一 GLB 无来源/许可条目、无 .blend。
- **缺口**：自由移动（摇杆平滑 + 瞬移 + 舒适暗角 + 坐姿）与双输入；可步行学院枢纽（大厅/教室/图书馆/天文塔/地窖）；3–4 个咒语（照明/火焰/念力/开锁）的瞄准-特效-音效-冷却-反馈；明确谜题闭环（照明咒开符文门、念力移箱搭桥/压机关、火焰清藤蔓/点烛台、收集 3 枚学院纹章）与任务追踪/存档/结算；分步教程与 10–15 分钟任务线 + 自由探索；成熟 CC0 素材 + Blender 自制模块混合的 3A 观感；真机 10 分钟录屏、帧率、手柄/手势验收；统一许可台账；IP 双轨（不公开的 hogwarts-learning 分支显著标注非商用；公开发布走原创「星穹魔法学院」）。
- **补做方案**：
  1. Claude 泳道在独立新仓 `arcane-academy-xr`（用户授权后建，MIT 代码 + CC0/自制素材）起步，复用 Neon 已验证的 Three.js/WebXR 骨架、fxPool、audioEngine、i18n、Android 离线 APK 管线与 CI 模板；与 Codex 的 neon 工作树零冲突。
  2. 先做 72 小时垂直切片：一个可步行大厅 + 照明咒点亮符文开门 + 收集 1 枚纹章 + 首次施法交互式教程；Haiku 集群并行做素材导入/重命名/LOD/合批/许可登记、关卡文案、测试用例、截图对比；Sonnet 做玩法集成与怀疑论核验。
  3. 用 Blender 自制模块化城堡构件并提交 .blend 源与导出 GLB/烘焙脚本；接入 Quaternius/Kenney CC0 包（先跑许可核验、记录来源 URL/作者/哈希），与现有 GLSL 蜡烛/星空/湖面 shader 混合；产出 `THIRD_PARTY_NOTICES.md` 与素材视觉 review。
  4. 扩展为 10–15 分钟通关任务线 + 重玩评分；加 XR locomotion 与舒适选项、裸手捏合/手柄射线双输入与丢跟踪降级。
  5. 设备窗口做 ≥10 分钟连续实机（教程→解谜→施法→结算）录屏与帧率采样、高清截图组；按 DoD 九视角 Haiku 评测 + 修复闭环后发 v0.1 Release（APK + SHA + 中英说明）。
  6. IP 路线：公开发布/参赛版保持原创魔法设定；如用户要电影辨识度学习版，另建本地/不公开 `hogwarts-learning` 分支，不打包华纳素材与受版权音乐，应用内与 README 显著标注「非商用学习交流、IP 归权利人」，不发 Release、不参赛。
- **建议执行者**：Claude 泳道 + Haiku 集群（主建：玩法、素材批次、QA、文档）；Sonnet 级 Agent（集成与核验）；Codex 泳道（可提供 Neon 管线抽取与设备验收脚本支持，不写新仓）；**用户本人**：建仓授权、设备窗口、IP 路线确认、佩戴主观验收。
- **关闭标准**：新仓 CI 绿 + 签名/调试 APK 装机 + 一条 ≥10 分钟含解谜闭环的头显录屏 + 帧率达标数据 + 许可台账 + Haiku 评审闭环。

### M05 · 赛博朋克 2077 风格完整黑客游戏 Demo（独立于 NetSight 工具与 Neon 路线）

- **出处编号**：AGY#78、AGY#60、CODEX#30、CLAUDE#1、AGY#63；INTENT_MAP C1；与 M01（工具型黑客 MR）、M02（过山车主题路线）互补但不替代。
- **判定**：**partial**——2077 风味目前只由 Neon「雨线城」乘车路线（主题包装 + 射击）与 NetSight（设备黑客工具）承载；没有以黑客/战斗/载具/探索核心循环做深的完整游戏，也无独立仓库。
- **证据**：Neon 雨线城有赛博楼群/GLSL 窗格/全息广告/霓虹雨/无人机射击/加速门/子弹时间，但「黑客」仅命名包装（Signal Boost / Breach），无破解交互、无义体能力、无战役遭遇、无胜负终局；用户可见品牌已在未合并分支改为 Rainline City（中英验证 JSON 通过），但内部 ID/深链/APK 仍含 `nightCity2077`（见 M02/T47）；Boulea7 名下无第二个赛博游戏仓；比赛草稿曾把 GazeDrop 列为首选、Neon 作为 WebXR 赛道归属待主办方确认。
- **缺口**：明确目标/关卡遭遇/操作与胜负的完整黑客循环（节点破解 QTE、链路入侵、义体能力切换、战斗或潜行）；10 分钟以上连续关卡弧；教程/UI/计分存档/成套美术音频；真机手柄+震动+帧率+录屏；IP 双轨与清洁发布；若赛规要求 Unity/OpenXR 赛道则需评估 Unity 版（依赖 M12 底座）。
- **补做方案**：
  1. 优先低成本路径：在 Neon 插件架构内新增「雨线城黑客章节」——把现有射击/加速/子弹时间重组为分段遭遇（射线破解门/链路 QTE、义体能力切换、无人机安保、终局节点），单关卡 5–8 分钟带任务卡与胜负；Haiku 产关卡数据/破解小游戏规则/文案/测试。
  2. 若要独立旗舰：Claude 泳道开 `cyber-hack-xr` 新仓，复用 M04 的新游戏管线与 pico-asset-library 的 cyber-fan MIT HUD kit / CC0 音频，原创「雨线/夜港」设定；2077 专属名称/美术/音乐只进非商用学习分支并显著标注。
  3. 震动/教程/持久化/帧率验收与 M02 共用补丁与设备窗口；完成后按 DoD 闸门评审。
  4. 参赛前向主办方确认 WebXR 作品赛道归属；若必须 Unity/OpenXR，用 M12 的 Unity 底座另起 Unity 版并复用 CC0 素材与原创设定。
- **建议执行者**：Codex（Neon 仓内章节，单一写入者）或 Claude+Haiku（独立新仓）；**用户本人**：二选一路线、IP 边界、设备窗、参赛赛道与 COI。
- **关闭标准**：可连续游玩 ≥10 分钟的黑客关卡 + 胜负 + 教程 + 真机录屏/帧率/震动证据 + 清洁许可台账。

### M06 · 游戏矩阵：三件套产品化加深 + 2–3 款机制不重复新品 + 统一展示页

- **出处编号**：CODEX#30（「过山车只是举一个 case…多多遍历寻找新灵感…致力于成为社区最出名的 Pico Space Pro 使用者」）、CLAUDE#1/3（多 Agent 调研、看板、Review、参赛）、AGY#71、CODEX#26、AGY#61、AGY#78；台账 T53/T54/T66；BOARD W6。
- **判定**：**partial**——点名的 orbit-courier / echo-garden / perspective-postcards 代码层面完整可玩且测试全绿，但停在「短局小品 + 原型」，真机门、深度、独立发布与矩阵叙事均未闭环；第 4/5 款不同品类游戏只有提案。
- **证据**：
  - 三件套真实质量：orbit-courier（`web/app.js` 399 行 + 120Hz 扫掠引力积分 + 挑战码/存档，node 测试 19/19，APK 3.0M，OrbitSmokeRunner 离屏 pass）；echo-garden（九句 42 音、六 HRTF 空间音位随 XR 相机更新、裸手 index-finger-tip 关节敲击 + 控制器射线双路、系统暂停静音，node 测试 9/9，1.1.2 包 03:49 已装机 SHA f6025b7a）；perspective-postcards（三景拼合 + 1600×1000 PNG 导出 + SW 离线 + 受控 WebXR 双眼夹具 6 次立体绘制 glError=0，测试 7/7，APK 2.3M，03:49 才首装 dev.picospace.postcards）。
  - QA 证据包（Downloads/PICO-XR-QA-2026-12-04，5.8GB）含三款多视角试玩、bug 闭环（进度丢失、窄窗 35px 按钮等）、截图与录像，但视频全部是 macOS 桌面 Ego Lite 录制（回声 1000×640/15s、借景 1280×820/8.5s），三款均无头戴前台游玩记录/头显视频；orbit 装机停在 02:19 旧包（03:49 批次更新）、echo 1.1.2 已装但 smoke 因热/三屏暂缓、postcards 零交互验收。
  - 深度不足有 QA 自陈：orbit 单飞 5–10 秒/3 航线、echo 9 句 42 音、postcards 3 景；「内容数量和长期复玩动力」是明确剩余问题；三款无独立仓、无 GitHub Release/APK 资产（仅 orbit 有固定 commit codeload ZIP 与社区 playtest 文档）、examples 目录内无一键构建脚本；kit README Showcase 与 v0.3.0 49.8s 混剪仍是 12-03 旧 7 应用阵容；GitHub Pages 404，无矩阵页；最准状态表在 Downloads《原始需求二次回扫.md》，不受 git 管理。
  - 新品弹药充足：`../research/claude-sweep/vr-game-inspo.md`（C1–C20 概念 + 来源 + 排序）与 `../research/claude-brainstorm/mr-games.md`（25 候选 ×14 角色评分 Top10）；首推《手影洞窟·山海经》影子光影解谜（对标 2026-12-03 Apple AVP 年度游戏 Cueva de las Manos）与调度/派对类；`pico-asset-library` 2.6GB CC0 素材可用。
- **缺口**：三件套扩到 10 分钟以上内容量 + 成长/计分/结算 + 舒适选项 + 中英；最新包真机前台验收与头显视频；QA/评审/调研笔记入库；每款一键 build.sh、独立仓或明确发布目录、Release APK；2 款新品走完整生产线；`docs/GAME_MATRIX.md` + 矩阵展示页（可建 `Boulea7/pico-game-matrix` + Pages）与统一混剪；30 分钟 soak。
- **补做方案**：
  1. Codex 继续拥有 kit 主树 examples 单一写入：orbit 扩 6–8 航线（移动站/多引力体/每日同种子挑战）+ 段位成就 + 轨迹明信片导出；echo 扩 18–24 句、六植物全阶、合奏结算与章节进度；postcards 扩 6–8 景、轮廓覆盖率稳定判定 + 星级 + 侧视谜题 + 合集导出；每款补 build.sh 与 30 分钟 soak。
  2. Claude 泳道把 Downloads 中可公开评审 md/JSON/脱敏媒体复制进 `pico-space-pro-kit-claude/docs/reviews/games/<id>/` 与各 example `media/headset/`，在各 README 加「真机验收/视频/评审/调研」段并双向链接；为三件套打 tag/Release 挂 APK（或 PR#1 合并后在 kit 发游戏合集 Release + SHA256SUMS）。
  3. Claude+Haiku 开 2 款新品独立仓流水线：调研笔记（来源 URL/日期/筛选淘汰理由）→ `scripts/build.sh` 一键 APK → 单测 + spatial-lint → 桌面 Ego QA → 预约真机 → 头显截图视频 → 多视角评审 + 修复闭环 → GitHub Release；首选《手影洞窟》（裸手/光影 + MR 透视，天然命中 M07 能力核心）与一款派对/调度品类。
  4. 建 `docs/GAME_MATRIX.md` 逐游戏状态卡（30 秒钩子/品类/时长/APK/头显媒体/调研评审链接/一键构建/owner/七态），与 BOARD、LEDGER（M16）双向链接；做单页矩阵站（GitHub Pages）与重剪矩阵混剪（纳入三件套与新品）。
  5. 设备窗口按 M11 accept 流程批量验收三款 + 新品；比赛选品与 M15 作战包衔接。
- **建议执行者**：Codex（三件套加深与主树）；Claude + Haiku（新品、矩阵页、证据入库、社区帖模板）；**用户本人**：设备窗口、新仓/组织与 Pages 授权、参赛选品。
- **关闭标准**：除 Neon 外至少 3 款游戏各有 ≥10 分钟可玩闭环 + 真机视频 + Release APK + 仓库内评审/调研；矩阵页可公开访问且状态与台账一致。

### M07 · 把 Space Pro 独有能力做成「缺它玩法不成立」的核心 + 能力逐项台账

- **出处编号**：AGY#56、AGY#60、CODEX#26、AGY#61、CLAUDE#1；验收要求「每款游戏至少深度使用 1–2 项独有能力且直接决定玩法；裸手与手柄双输入真机可用、丢跟踪安全降级；MR/锚点/遮挡/边界正确；真机验收录像；逐项台账」。
- **判定**：**partial**——代码层多款真用了能力且工程扎实，但没有一款把独有能力做成不可替代的核心；双输入与 MR 锚点无真机签收；缺 11 能力 × 游戏的正式台账。
- **证据**（核查 2026-12-04 03:55）：
  - Neon 的 MR 透视座舱只是设置项视觉模式，射击/轨道玩法在全 VR 与桌面完全等价；`xrInput.ts` 有控制器 select/squeeze 与运行时捏合射线回退，但无 XRHand 关节专属逻辑。
  - Orbit Courier 自研 WebGL 立体星图每眼独立投影、targetRay 统一手柄/捏合且丢跟踪/断连/取消全取消链有 fixture 覆盖；但星图位置由首帧头位姿推算为头前固定「桌」，未接 PlaneTracking/锚点锚到真实桌面，引力玩法与 2D 鼠标等价。
  - Perspective Postcards 的双眼视差/头位映射是解谜核心且有受控夹具（三组头姿 + 双眼矩阵 6 次绘制 glError=0），但桌面拖拽/方向键可完成同一谜题，能力是「更真的解法」而非唯一解法；装机晚、零真机交互。
  - Echo Garden 的 HRTF 空间音频每帧随 XR 相机更新、裸手指尖关节敲击（5.5cm 阈值 + 姿态丢失删除）+ 控制器双路，是最实的能力使用；但记忆序列有完整视觉等价提示且已实测静音通关，空间音频非解题必需。
  - Tracing Table 是全套最贴合「MR 真实桌面锚定」的实现：`TraceTracking.kt` 用 Spatial SDK 6.3.4 PlaneTrackingManager + HMDTrackingProvider、射线-索引三角形求交（复用 spatial-measure Geometry）、头姿 300ms 新鲜度/锚点 REMOVED/平面移动/边界越界清除叠加，Mixed Stage 彩透 + 三点标定 AttachmentPanel + 注视倒计时取点；但它是工具不是游戏，实物纸面尺测未做。
  - 能力示例缺口：全 examples 代码 `SpatialAnchor|WorldTrackingManager|createAnchor|loadAnchor` 零命中；无 MeshTrackingManager 网格导出；`ObjectAudioComponent` 仅出现在注释；深度侧 Codex 子代理回执确认两路 Camera2 无标准深度流、SpatialML getDepthMap 输出 160×128 米制但无时间/无效像素规则，本版未接入。
  - 设备输入只读：dumpsys input 仅见 PICOConnect/PICOConnectTouchpad（串流虚拟设备，含 GAMEPAD 映射）与 OpenXR runtime 虚拟输入，无独立物理 6DoF 手柄；tracker-harness 12-03 回执「空间手柄已连接:false / 等待唤醒配对」。
- **缺口**：① 《游戏 × 11 项独有能力逐项台账与评审表》（眼手输入、裸手捏合+手柄射线双输入、6DoF、彩透 MR、深度/测量、锚点/遮挡/边界、空间音频、多窗口、实时 2D→3D、真实桌面锚定），每行含代码位置、核心性判定（决定玩法/增强/噱头）、降级实现、设备证据（包 SHA/时间/research-run JSON）、录像、签收人；② 至少 1–2 款「能力即玩法」旗舰；③ 双输入、丢跟踪降级、MR 平面/锚点/遮挡/边界真机验收录像；④ 带 SPATIAL_DATA 授权与 Stage 的设备测试（现有 TracingDeviceTest 不启 Activity/传感器）。
- **补做方案**：
  1. Claude 泳道立即把本批核查整理为 `docs/handoff/GAPS_GAME_CAPABILITIES.md` 台账（11 列能力 × Neon/Echo/Postcards/Orbit/Tracing/Measure/Stereo/TrackerHarness/NetSight 行），作为 PR 补充文档或独立评审 PR。
  2. 旗舰方案 A（最快、命中验收示例）：在 Claude 独立 worktree 新增「真实桌面锚定 MR 桌游」——PlaneTracking 检测真实桌面 → 平面/三点锚定棋盘 → 裸手捏合与手柄射线放置/移动棋子 → 锚点丢失/平面漂移/越界安全暂停提示；复用 TraceTracking 失效链与 Mixed Stage；Haiku 做规则/UI/测试。
  3. 方案 B（增强 Echo）：加「听声定位」强制回合——只给 HRTF 方位音、无视觉顺序提示，玩家用裸手指尖/射线在空间琴台作答，视觉编号降为无障碍辅助；补定位正确率评测。
  4. 方案 C（增强 Neon/Orbit）：Neon MR 模式用平面/深度把真实房间映射进赛道并产生碰撞遮挡；Orbit 原生壳接 PlaneTracking 把星图锚到真实桌子。
  5. 设备窗口由单一设备写入者按台账逐游戏验收并双路录像（adb screenrecord + 头显投屏），证据存各仓 `docs/media/device-acceptance-20261204/`，ffprobe 核验并算 SHA 回填台账；人为遮挡/断连/丢跟踪验证降级。
- **建议执行者**：Claude（台账 + 方案 A/B 代码与 PR）；Codex（设备验收脚本、窗口排班、Orbit/Neon 原生壳改造协调）；**用户本人**：设备窗口、物理手柄/追踪器到货配对确认（或明确本轮只验裸手+注视）。
- **关闭标准**：台账入库且每行有证据/结论；至少一款游戏在真机证明「抽掉该能力玩法不成立」并有录像；双输入与降级有真机记录。

### M08 · 6DoF 手柄 / 震动 / 腰带追踪器实测与 PS VR、Switch、Xbox 深度适配

- **出处编号**：AGY#50、AGY#60、AGY#63、CODEX#8；验收①每个游戏真机用 Pico 手柄完成全部菜单与核心操作并留记录；②到货手柄/腰带/追踪器实测入库；③ PS VR（Remote/手柄、PS5）、Switch、Xbox 原生手柄接入有明确技术验证结论，可用时至少一个游戏实测映射成功并留录屏脚本；④ 不支持设备有降级说明，不能「连上但无法操作」。
- **判定**：**not_done（验收项整体）**；本批源需求无独立证据块（v=null），旁证显示工程底座（tracker-harness）扎实但硬件验收与跨平台验证为零。
- **证据**：
  - `examples/controller-tracker-harness`（dev.spacepro.trackerharness）是完整工程：ControllerTrackingProvider 6DoF 遥测、五层输入降级、HyperSense 触觉、BodyTrackingProvider 24 关节 + MotionTrackingProvider 3 点腰踝；8 个单测全过；APK 31.9MB 已签名安装并有启动记录；12-03 真机回执 kit-receipts.json 记 6DoF=true、Shared Space=true、实机硬件模式=true，但手柄未连接；`docs/CONTROLLERS_AND_TRACKERS.md` 第 7 节自列「国行 Space Controller 批次/供电、与 PICO 4 Ultra 跨代配对、3 点追踪器 5 秒校准延迟」待到货复测；docs/media 无实时面板截图。
  - 核查时输入设备列表无独立物理手柄（只有串流虚拟与 runtime 虚拟设备）；社区群口径称赠品手柄预计 2027-01-31 发货（需用户核对实际到货与订单，不以群消息为准）。
  - 全部游戏无震动实现（见 M02）；Neon 等的手柄映射只有代码与桌面键鼠 QA，12-03 验收文档明确把「全套手柄动作、持续 90fps、双眼沉浸、透视质量」列为佩戴者现场项。
  - `docs/PLAYSTATION_AND_BEYOND_VISION.md` 已有跨平台手柄/串流调研文档，但无任何接入验证结论、脚本或录屏；设备包列表无 moonlight/ALVR/WiVRn/Chiaki 等串流/手柄组件。
- **缺口**：物理双柄配对后的逐游戏全操作（射线/按键/摇杆/扳机/系统键）+ 震动 + 追踪漂移记录；3 点追踪器/腰带校准与玩法定位验证；PS VR Remote/PS5、Switch Pro/Joy-Con、Xbox 手柄在 Pico OS（Android 16）的蓝牙/有线连接、按键映射、震动与兼容性的一手验证（可用/不可用/替代方案）；至少一个游戏/工具实测映射成功的录屏与可复跑脚本；统一 InputProfile/震动抽象与不支持设备降级 UI 说明。
- **补做方案**：
  1. 用户确认硬件清单与到货状态；到货后由 Codex 设备组按 tracker-harness README 的 Day-1 Runbook 巡检：实时遥测面板截图、HyperSense 触觉、24 关节/3 点校准界面、5 秒校准延迟实测，录屏入库并关闭 CONTROLLERS 文档第七节待办。
  2. Claude+Haiku 先做桌面侧技术调研与映射层设计：Android InputDevice / KeyEvent / MotionEvent 对 Xbox/Switch/PS 手柄的键位与震动（Vibrator/InputDevice vibrator）支持现状、PICO 输入 SDK 与 OpenXR interaction profile 差异、蓝牙 HID 与有线 OTG 路径；产出 `docs/PAD_COMPAT_MATRIX.md` 与 `scripts/pad-probe.sh`（只读枚举 `/dev/input`、getevent、InputDevice 键位/震动能力）。
  3. 设备窗口内逐一手柄实测：先跑 pad-probe 留输出，再在 tracker-harness 与 Neon/Echo 中做映射录屏；把映射表与屏幕按键提示一致性写入各游戏 README；不可用设备给出明确降级（Pico 手柄/裸手/触控）与应用内提示，杜绝玩具状态。
  4. 震动接口随 M02 补丁在所有游戏统一落地（WebXR hapticActuators + Android Vibrator 桥），并在 DoD 清单逐项勾验。
  5. 若 PS VR 体系指 PSVR2/PS5 串流或 PS 手柄深度适配，按 `PLAYSTATION_AND_BEYOND_VISION.md` 的路线做技术验证闸门（先结论后投入），需要额外硬件时列入用户确认清单。
- **建议执行者**：Codex（真机外设验收与录屏、设备队列）；Claude+Haiku（跨平台调研、pad-probe 脚本、映射抽象与文档）；**用户本人**：确认手柄/追踪器/腰带/PS/Switch/Xbox 硬件是否在手、配对时在场、设备窗口。
- **关闭标准**：每款交付游戏有双柄全操作 + 震动真机记录；追踪器有校准/玩法验证；三类第三方手柄各有「可用/不可用/替代」结论与至少一个实测录屏或明确的硬件缺失说明。

### M09 · 素材许可双轨制度 + 全量许可审计 + IP 清洁发布（12-19 前的合规闸门）

- **出处编号**：CODEX#29/3/5/2/9、AGY#74、CLAUDE#1；验收①每仓 LICENSE + 逐素材清单与双轨区分；②全量审计与提审包 IP 清洁；③优先 CC0/CC-BY/已购授权并署名；④ COI 由用户本人确认；台账 T47/T58；BOARD W10/W29。
- **判定**：**partial**——LICENSE 与碎片 CREDITS 齐备、CC0 素材池在建且零泄漏审计通过；但双轨制度、全量审计报告、许可扫描脚本、IP 清洁包与 COI 确认均不存在，且当前公开 Release/APK/仓库描述是 IP 风险反例。
- **证据**：
  - 8 个目标仓均有 LICENSE（Boulea7 个人仓多为 MIT，buffin 为 Apache-2.0，open-lark 为 GPL-3.0）；许可台账碎片质量不均：Neon 有 `coaster-world/CREDITS.md`（Poly Haven CC0 四文件逐作者 + 哈希 + 重建脚本）、three.txt（MIT）、lucide LICENSE；stereo-viewer 有 MiDaS-MIT/EfficientNet-Apache/LiteRT-NOTICES 与权重哈希；orbit-courier 有 NASA Moon Kit 署名；persona 有 THIRD_PARTY_NOTICES + web 许可测试；但全机检索无「合规分轨/许可审计/ASSET_LICENSE/IP 实验轨/商用轨」制度或报告；`zero-leak-audit.sh` 只查序列号/私网 IP/密钥，不查许可与 IP 词。
  - 包级硬证据：NetSight release APK 解包 grep 命中 `ctOS 极简白`、`ctOS FROST`、`Kiroshi 4-Stage Real Onboarding`、`Kiroshi LAN Radar` 等用户可见字符串；`strings.xml`/`NetSightI18n.kt`/shader/UI 含 Kiroshi/歧路司/ctOS，`docs/media/optics-hud.png` 底部按钮直接写「歧路司暗黑」；README 与 CONTEST_SUBMISSION_KIT 把 Kiroshi 2077 × ctOS 作为参赛核心卖点与分镜；GitHub 公开 Release v0.2.0 标题含 Kiroshi。GazeDrop 源码与仓描述含 KiroshiScan/analyzeKiroshiScan/Manifest 注释「Kiroshi Scanner」与「Trisolaran（三体）」文案，Release v0.1.0 标题同样含。Neon 03:15 最新 debug APK 的 assets/web 流 grep `nightCity2077` 命中 5 次、`arcaneCastle` 5 次；02:53 改名只改用户可见名，内部 ID/深链/测试/存档迁移仍在；机上 02:23 旧包仍是旧 2077 品牌。
  - 四个应用 README/源码 grep「非商用/学习交流/unofficial/fan-made/not affiliated/商标」零命中——连「学习轨显著标注」前提都未满足；无 flavor/分支/构建模式隔离。
  - 素材池风险：`pico-asset-library`（约 2.6GB，非 git 仓、无顶层 README/总 manifest）含 kenney 31 包 17,544 manifest（CC0）、ambientCG 30 套 PBR（CC0 + LICENSE_NOTES）、khronos 15 模型逐源许可（7 CC0/6 CC-BY/2 混合，DamagedHelmet 旧 CC-BY-NC 声明风险）、quaternius（QAL 禁再分发 vs 经典 CC0 需逐包）、freesound 32 个 cyberpunk-ui 音效无逐文件许可 manifest（可能含 CC-BY-NC）、cyber-fan 两个 MIT HUD kit + Pexels/Unsplash 照片无许可记录；该库未被任何构建消费。
  - COI：`../CONTESTS_AND_AWARDS.md` 有完整 COI 章节——海外 Devpost 规则明文排除 Pico Immersive/ByteDance 及关联实体在职员工角逐现金奖；中国区大赛实名 + 个税代扣 + 主办方合规审查；提审清单 COI 项仍未勾选；全部私有笔记与已采集 Lark 材料中无 COI/外部参赛确认记录；无报名/提交凭证。
- **缺口**：双轨制度主文档与标注模板/分支隔离/发布闸门；全量许可审计报告（每仓每素材：路径/来源/作者/许可/轨别/署名/是否进 APK）；`scripts/license-audit.sh`（素材登记核对 + APK/dist IP 词表扫描 + 许可兼容性）；5 仓 ASSET_LICENSES；素材库 INDEX 与 freesound 逐文件判定；应用内 IP 改名与清洁 APK；公开仓描述/Release 元数据处置；COI 用户本人闭环。
- **补做方案**：
  1. Claude 泳道在 `pico-space-pro-kit-claude` 独立分支产出：`docs/compliance/ASSET_LICENSE_TRACK_POLICY.md`（双轨定义、IP 学习轨显著标注文案模板——README 顶部/关于页/Release 说明/视频片头、发布轨准入矩阵 CC0/MIT/Apache/OFL 可混、CC-BY 必须署名、NC/ND 与未授权 IP 禁入、发布前闸门）；`docs/handoff/LICENSE_AUDIT_20261204.md`（以本核查证据为种子的台账）；`scripts/license-audit.sh`（枚举二进制素材核对登记、解包 APK/dist 扫 IP 词表 `Kiroshi/ctOS/歧路司/nightCity2077/2077/Hogwarts/霍格沃茨/奶蛙/Trisolaran/三体`、校验 CC-BY 署名）并接入 CI；为 5 个应用仓生成 ASSET_LICENSES.md 回填已知条目；写 `pico-asset-library/INDEX.md` + 总 manifest，Haiku 批量调 freesound 元数据完成逐文件许可分类，NC/ND 隔离，QAL/Sonniss/Unity EULA 写构建期拉取脚本 + gitignore。
  2. Codex 执行换轨（拥有活跃分支）：NetSight Kiroshi/歧路司→原创品牌（如 OpticLens/义眼扫描）、ctOS→原创名（如 HomeNet OS），改 strings/I18n/UI/CONTEST_KIT/README（内部符号可后改）；GazeDrop KiroshiScan 对外协议名/UI/注释/仓描述改原创名并做协议字段版本兼容；Neon 把 `nightCity2077` 全量改 `rainline`（TrackId/index value/i18n/deep link/测试/存档迁移），arcaneCastle 通用奇幻名可保留；各应用加「素材致谢/开源许可」页与 README 合规声明；重建清洁 APK 并跑 license-audit + zero-leak + 单测。
  3. 公开扩散处置：修正 5 个 Boulea7 仓描述与默认分支 README；发清洁版新 Release（APK/视频去 IP），旧 Release 编辑说明指向清洁版（不建议强推改写历史）；历史提交中的 IP 名称保留但在审计台账登记。
  4. **用户本人动作（代理不可替代）**：通过字节/PICO 内部法务合规渠道提交外部参赛与领奖 COI 核查；结论/日期/渠道记入私有笔记（不进公开仓）后勾选 CONTESTS_AND_AWARDS 清单项；COI 未过则走「非评奖开源贡献 + Vibe Lab 非奖展示」路径；在此之前不报名、不提交、不领奖、不开付费上架，外部动作逐项授权。
  5. 设备窗口安装清洁包做只读核对与实机验收；license-audit 全绿 + 人工复核出具「提审包 IP 清洁」结论后，再由用户决定报名。
- **建议执行者**：Claude + Haiku（制度/审计/脚本/台账/素材库治理，可立即开工不碰 Codex 树）；Codex（应用改名、清洁重建、GitHub 元数据/Release）；**用户本人**（COI、发布与报名授权）；编排层把本项同步给正在运行的 Codex 会话并指定 W21/W29 衔接。
- **关闭标准**：制度 + 审计报告 + 脚本入仓且 CI 可跑；提审/公开包 IP 词扫描为零（学习轨隔离分支除外且有显著标注）；COI 有书面结论；素材池 manifest 覆盖全部进包资产。

### M10 · 统一 DoD 质量门 + 至少一轮 Haiku 九视角交叉评测 + PR 阻断清零

- **出处编号**：AGY#63、AGY#75、AGY#76、AGY#71、AGY#72、AGY#73、CODEX#31、CODEX#33、CODEX#5、CLAUDE#1、CLAUDE#3；验收①九视角评审包 + Haiku 交叉评测；②客观指标达标 + PR 阻断清零；③中英 I18N/动效/走查/媒体；④抱怨项逐条关闭与玩具模块返工再验收。
- **判定**：**not_done（DoD 证据包与 Haiku 评测体系）+ regressed（已核实存活 P1 未修）**。
- **证据**：
  - 七个仓库及本机相关目录均无九视角（玩法乐趣/UIUX/交互直觉与逻辑/性能/音频/无障碍/I18N/许可/首次上手）评审表；全文件系统检索无任何 Haiku 交叉评测报告（Haiku 目前只用于 24 画像头脑风暴与本批只读核查）；无「真机试玩问题清单→修复→复审」台账；最接近的是 GitHub 机器人代码评审与 PR 叙述，属代码质量而非产品验收。
  - PR 阻断未清零：GraphQL 实测 5 个自有 PR 共 315 个 review thread，仅 48 resolved、267 unresolved（neon 32/33、kit 78/100、gaze 86/94、netsight 38/42、holo 33/46，含 25 个 outdated），无人工 APPROVED，7 个 PR 全 OPEN；persona#21972 为 Draft、CONFLICTING、0 评论、无 check-runs；buffin#569 多项 CI 绿但 Tests shard 曾 pending、0 评论。
  - 已核实存活 P1（详见 M01/M02/M09）：NetSight 权限缺失 + 静默失败 + Back 缺失；kit `SpatialTokens.kt:49` `GlassSurface = Color(0xFFF1F2EF)` 为全不透明且是 spatialGlassSurface 默认填充，与毛玻璃 DoD 直接冲突；GazeDrop 读文件失败后旧 pickedFile/confirmedSessionId 仍可发给旧接收者（未见失败重置）且源码缺 HAND_TRACKING（设备旧包连 EYE_TRACKING 都不含）；HoloVoice 4 条 Codex P2（多说话人字幕可见性上限、reset 丢弃未完成 utterance、注册/手机麦克风、导出 live-region）在工作树未提交修改中；HoloVoice 字幕对比度 P1 已在 HEAD 修复但线程未 resolve。
  - 客观指标未成包：头显持续帧率（Neon 自认未测）、冷启动 `am start -W`、崩溃率、核心操作成功率、内存五项无统一留数；无 30 分钟 soak；I18N 上 5/7 PR 正文纯英文（仅 buffin 有完整中文段）；无动效清单与首次走查签收文档；最新构建媒体滞后（见 WK6/WK8）。
  - 被点名玩具模块的返工在代码层大量真实（Neon 三路线、NetSight 协议栈与向导、HoloVoice 极简首屏、GazeDrop 白系 UI 与 icon 六轮设计、pico-design-lab 玻璃三方案），但「同类反馈不可复现」所需的新一轮独立多视角 + Haiku 评测 + 佩戴复验尚未执行。
- **缺口**：DoD 模板与每应用证据包；Haiku 九视角 × 7 交付物评测 + 交叉挑刺 + 怀疑论核验；267 线程分诊与 P1/P2 修复；指标采集脚本与阈值（头显持续 ≥60 记录 p95、冷启 ≤3s、30min 无崩溃、核心成功率 ≥95%、峰值内存预算）；中英 PR/文档、动效清单、首走查；用户 30 分钟走查签认。
- **补做方案**：
  1. Claude 建 `docs/qa/DoD_GATE.md`（九视角评分表 + 指标阈值 + 证据路径/命令输出要求）与 `docs/qa/DoD-<app>.md` 模板；证据随 PR 入库（截图/录屏脱敏）。
  2. 立即跑 Haiku 交叉评测（本机 Haiku 免费不限量，符合用户明确偏好）：对 Neon、NetSight、GazeDrop、HoloVoice、kit 三件套、Persona/Buffin/OpenLark 各开 9 个视角 Agent，输入 README + PR 正文 + 关键截图 + 代码路径，输出结构化问题与评分；再用一个 Haiku 评审团互相挑刺；最后 Sonnet/怀疑论者逐条对照代码/设备核验剔除幻觉；报告落 `docs/qa/haiku-eval/2026-12-04/` 并在各 PR 评论链接。可复用本 Workflow 的 parallel+schema 模式。
  3. PR 线程分诊：P3 nit 批量修复或回复 resolve；P1/P2 必须修或给 won't-fix；优先修已核实存活项（NetSight 权限/Back、kit GlassSurface alpha、GazeDrop 失败重置 + HAND 权限、HoloVoice 未提交 P2 提交推送）；Codex 修代码，Claude 出核验清单。
  4. 设备窗口按 M11 accept 流程采五项指标 + 30min soak，问题入 issue 台账（编号/严重级/复现/截图/修复 commit/复审），修复回归。
  5. 每应用补动效清单（触发/时长/reduced-motion 降级）与首次使用走查脚本；5 个英文 PR 补中文段或链接中英 DoD 文档；T60 出 `docs/handoff/reviews/` 多视角总报告并组织用户佩戴 30 分钟走查记录确认/驳回。
- **建议执行者**：Claude 主线调度 + Haiku 集群（评测主体）+ Sonnet（核验）；Codex（P1/P2 修复、线程、CI）；**用户本人**：最终走查签认与合并决策。
- **关闭标准**：每个交付物有 DoD 证据包 + 至少一轮 Haiku 报告（经怀疑论去伪）+ P0/P1 清零或书面豁免 + 指标数据 + 用户签认。

### M11 · 可重复真机验收流水线 `spacepro app accept` + 媒体交付规范 + 设备排队/回滚

- **出处编号**：AGY#60、AGY#66、AGY#73、AGY#76、AGY#80、CODEX#26、CODEX#25、AGY#68；验收①一键构建出版本化包并在有线/无线安装验收；②可重复流程（ADB 安装/启动/日志/截图/性能）与 docs/media 真机媒体；③用户拿到即可体验；④占用时只读/排队、授权后原位安装并保留回滚。
- **判定**：**partial**——CLI 原语与脚本基础齐备、实际安装纪律良好（02:22–02:23 集中窗口、03:46–03:49 带哈希与回滚的原位升级未打扰三屏），但串联命令、媒体规范、队列载体与回滚 Runbook 未产品化（X3/X6）。
- **证据**：
  - `spacepro` v0.3.0（已在 PATH 的自研 CLI）有 sideload、capture-shot --spatial、capture-video、perfetto、soak-test、verify-apk、preflight、support-bundle、interact、scene-inspect、a11y-audit；doctor 实跑正确识别 USB + 两路无线 transport、5GHz 链路、PDC/Connect 互斥、VPN 共存；`scripts/verify-all-repos.sh` 跨 8 仓 build/test/lint/16kb/audit。
  - W23/W25 worktree 无提交（X6）；没有「安装→启动→logcat→截图→录屏→性能→签名/哈希→报告归档」的一键命令或 Runbook；无媒体交付规范文档；各仓 docs/media 仅 2–6 张静态真机图且落后新版，无任何主题应用视频入库；Release 视频 4–10s（X3）；四个 CONTEST_SUBMISSION_KIT 的 2:35 分镜是脚本。
  - 签名/版本卫生：侧载包全为 CN=Android Debug 或 unsigned release；GazeDrop/NetSight/Neon 的 release buildType 显式 signingConfig=debug；HoloVoice v0.2.0 tag 内 versionName 仍 0.1.0；02:34–03:26 新 APK 多数未装机/未进 Release；回滚实物存在（gazedrop `build/outputs/verified/` 10 个哈希 APK、netsight `build/visual/` 8 个、合集核验目录回滚包、SHA256SUMS）但无标准回滚登记；排队纪律只在私有 INTENT_MAP（C5/C7）与会话上下文，跨会话易丢；有线+无线双连接验收不成套记录。
  - 设备热约束真实：02:51 因热等级 2–3、电池 39–40°C 停止交互队列；03:54 电池 37°C 但 CPU 98.9°C；用户持续三屏（PICO Connect RemoteDisplay + 多窗口），03:31–03:37 有一次约 6 分钟未留证的浏览器 WebXR 会话；多个 Agent 并行 adb 操作有抢窗口与热保护风险。
- **缺口**：`app accept` 一键命令与报告 manifest；`docs/DEVICE_ACCEPTANCE_SPEC.md` 媒体标准；`docs/DEVICE_QUEUE.md` 或 `spacepro device queue` 队列锁；回滚 Runbook 与 `~/.spacepro/rollback/<pkg>/` 约定；双传输记录；scenario JSON 库（把四个 shotlist 转成可执行脚本）。
- **补做方案**：
  1. Claude 在 W23 worktree（`claude/cli-app-lifecycle`）落地 `spacepro app accept --pkg <id> --apk <path> --scenario <json> --out docs/qa/runs/<version>-<date>/`：aapt badging（包名/版本）、apksigner 证书摘要与旧包签名一致性、zipalign -P16 与 ELF 0x4000 校验；记录 `adb devices -l` 传输类型（USB 序列号不入库、只记 transport 类型）；安装前复制旧 APK 到回滚目录并生成回滚命令；按 scenario 启动、抓 pid logcat/crash buffer、capture-shot 各步骤、capture-video 全程、perfetto/gfxinfo/meminfo 采性能；产出 report.md + manifest.json（哈希/版本/传输/时间/签名/性能）。默认只读 snapshot，写设备需显式 `--install` 且查队列锁。
  2. W25 落地 `spacepro device snapshot` 只读巡检（包版本/SHA/前台焦点/热/存储/transport），供排队前健康检查。
  3. 写 `docs/DEVICE_ACCEPTANCE_SPEC.md`（中英关键段）：每应用四屏高清组（主菜单/核心玩法/设置/结果页，≥2560×1440 或原生捕获）、≥60–120s 头显视角真实交互 MP4（非桌面录制）、<1.8MB 动画 WebP 预览、文件名带版本日期、隐私打码后过 zero-leak；证据落点按仓策略（Boulea7 仓入 docs/media+Release；nwverse/persona 按其规则只贴 PR 附件）。
  4. 建队列载体（申请时段/泳道/包版本/操作/回滚 APK/授权出处），编排层指定单一设备写入者；热等级 ≥3 或用户三屏活跃时只跑后台 instrumentation。
  5. 用户授权 30–45 分钟窗口后按优先级跑 accept：Persona#21972 最新头（先 rebase）→ OpenLark#4304 头 → Buffin#569 p32/qa32 → HoloVoice 改版 → NetSight c0b3339 → GazeDrop 2693df6 → Neon a82d811；每个应用 USB 与无线各至少一个完整场景并留记录；同步一次 30 分钟 soak。
- **建议执行者**：Claude（CLI/规范/队列，W23/W25 收口，Haiku 写测试与文档）；Codex（设备执行、QA 脚本与既有装机队列）；**用户本人**：预约窗口、授权 Claude 泳道安装/回滚。
- **关闭标准**：`app accept` 有自测与一次真实应用完整报告；规范/队列/回滚文档入库；七个应用各有双传输验收记录与合规媒体。

### M12 · 全 XR 开发栈工程底座：Unity / 原生 OpenXR APK 硬缺口、Web 真机闭环、官方 CLI 与干净-room 演练

- **出处编号**：AGY#30、AGY#31、AGY#32、AGY#33；验收①每类技术栈至少一个构建成功并装真机启动的 Demo（Unity/OpenXR 出签名 APK；WebXR 出头显浏览器页面；真实调用 6DoF 头手追踪/手柄眼手/安全区/彩透或深度）；②仓库有从零构建/签名/安装/有线无线调试可复现文档脚本；③新 Agent 仅照文档独立跑通。
- **判定**：**partial**——Spatial Compose / Pico Spatial SDK 与 Kotlin 示例群是最强项（OK1）；Unity 与原生 OpenXR 两类 APK 完全缺失（not_done）；WebXR/WebSpatial 真机闭环未证；官方 CLI 断链（X4）；无干净-room 演练。
- **证据**：
  - 已扎实：`examples/spatial-compose-kotlin` 完整 Gradle 工程（BOM com.pico.spatial、compileSdk35、arm64、16KB 对齐），APK 31.9MB V2 签名、包名 com.example.spacepro、设备已装并有 ACTIVITY_RESUMED 记录；controller-tracker-harness 与 measure/tracing/stereoviewer/orbitcourier/echogarden 均有 APK+装机+启动/截图+65 JVM 测试全绿；`scripts/spacepro-openxr-probe.sh` 实跑成功，active_runtime 指向 libopenxr_forwardloader，`libpxrruntime.so` 提取 170 个扩展含 XR_FB_passthrough、XR_PICO_passthrough/camera_image、XR_EXT_hand_tracking、XR_EXT_eye_gaze_interaction、XR_PICO_eye_tracking、XR_META_environment_depth、XR_EXT_spatial_mesh_tracking、XR_BD_motion_tracker；核查中 WebXR XrHostActivity 曾在前台（约 6 分钟会话但无 URL/日志身份证据）。
  - Unity 缺口硬证据：`examples/unity-spatial` 只有 README + Packages/manifest.json + Assets/Scripts 三个 .cs（能力探针/ SecureMR stub）+ AndroidManifest 骨架，无 ProjectSettings/Scenes/可构建工程；本机无 Unity/Unity Hub（/Applications 无、全盘无 ProjectVersion.txt）；Personal 下全部 APK 扫描无自研 libunity.so 包（设备上含 Unity 库的均为商店/系统商业应用）；目录停在 12-03 00:13。
  - OpenXR 缺口：`examples/openxr-native` 仅 openxr_probe.cpp（3.5KB）+ CMakeLists（`find_package(OpenXR REQUIRED)`，无 NDK/Gradle 包装、无 SDK 获取脚本）；全盘无 libopenxr_probe.so、无自研 openxr loader 库；`make openxr-probe` 只是 adb 侧运行时扩展巡检（已实跑），不是编译安装启动的应用。
  - Web 缺口：`examples/webxr-webspatial/probe.js` 实现真实（三模式 isSessionSupported、local-floor/bounded-floor、boundsGeometry 顶点数、XRWebGLLayer 双眼、environmentBlendMode 清屏），但 README 自承头显检查待做，`DEVELOPER_FIELD_NOTES.md` 记录过「页面报告支持沉浸式 VR 但活动 XR 会话仍为 none」，无真机截图/会话日志；`examples/webspatial-react` 是真实 WebSpatial 2.0 工程（@webspatial/react-sdk ^2.0.0、SpatialBoot/Reality/SceneGraph/ECS、dist 已构建、app.webmanifest 含 xr_main_scene），但六张媒体均标注桌面浏览器实拍；pico-cli 未安装导致文档的 `pico-cli url launch` 路径断链、serve 脚本 --launch 静默回退。
  - 治理缺口：承载全部新示例的 PR#1（kit）OPEN、UNSTABLE（CI 曾有 pending）、领先 main 53 提交；origin/main 是较早状态；最新 release 仅 v0.3.0（早于这批成果）；验收③的干净-room 演练无记录——Claude 泳道 W1–W26 全是只读审计/提案，所有 Android 构建由作者 Codex 在主树完成；文档对 Kotlin/Web/传输路径可复现性强，但 Unity/OpenXR 只有路线图与外链，新 Agent 必然卡住；环境矩阵有坑：当前 PATH 默认 Temurin 25 且 `/usr/libexec/java_home` 无注册 JDK，文档需固定 JDK21/Node 20-22/SDK35/Gradle 8.13/BOM 6.3.4/Unity 6000.3/pico-cli 1.0.0。
- **缺口**：Unity 可构建工程 + 签名 APK + 真机启动；OpenXR NativeActivity APK + CI NDK job；WebXR 双模式真机闭环证据；WebSpatial 头显 Runtime 空间态证据；pico-cli 安装与文档修复；PR#1 合并/v0.4.0；Haiku 干净-room 演练与文档回修；release 签名脚本（与 M11/M15 衔接）。
- **补做方案**：
  1. 需用户授权的工具链：安装 Unity Hub + Unity 6000.3 LTS（Android Build Support/SDK/NDK/JDK，数 GB，需许可证登录）；`npm i -g @picoxr/pico-cli@1.0.0` 并按文档 `pico-cli setup --agent-tool claude-code --region cn`（会改 npm 全局与 Agent 配置，需授权且与并行 Codex 环境协调）。
  2. Claude 在独立分支补 Unity 底座：用 `pico-cli project create --sdk-type unity --template picospatial`（或手工建 ProjectSettings/Scene）并入现有三个脚本；用 PICO Unity SDK 6.3.2 + SpatialAdapter 6.3.0 做 Full Space Demo：双手柄 6DoF pose/扳机/摇杆（Unity XR Input）、XR Hands/眼动（运行时申请 HAND_TRACKING/EYE_TRACKING）、bounded-floor 安全区顶点、Passthrough/SecureMR 彩透或深度；新增 `examples/unity-spatial/build-and-install.sh`（batchmode 出 APK → apksigner → adb install → 启动 → capture-shot），README 补版本/许可证/macOS quarantine/权限/坑。
  3. Claude 补 OpenXR：为 `examples/openxr-native` 加 Android Gradle + externalNativeBuild（或 build-android.sh 用 NDK CMake 拉取 Khronos OpenXR-SDK headers/loader），把 probe 升级为 NativeActivity：xrCreateInstance → 枚举 170 扩展 → session → 请求 hand_tracking/bounded-floor/passthrough → 渲染随头位姿双眼立方体 + 日志/界面输出安全区顶点与手柄 pose；产出 arm64 签名 APK 安装启动留证；CI 加 Linux NDK 编译 job（不需真机）。
  4. Codex 顺势做 Web 闭环（掌握设备窗口）：空闲时 `serve-webxr-demo.sh` 或手工在头显浏览器开页面，分别进 immersive-ar/vr，记录模式与安全区顶点数，capture-shot --spatial 留双目/透视截图、存 XrHost/Chromium logcat；若复现 session none 则按 FIELD_NOTES 方法修；WebSpatial 用 `adb reverse` + `pico-cli url launch`（或显式拉起 com.picoxr.webapp.runtime 路由）截空间主窗/Reality ECS/多窗同步与头戴实拍。
  5. 仓库治理：PR#1 检查修绿后合并 main（或切 v0.4.0 release 附全部 APK + SHA256SUMS）；TOOLCHAIN 环境矩阵固定版本；新增 `scripts/sign-release.sh`（keystore→apksigner v2/v3→16KB 校验）并写 DISTRIBUTION 从零签名步骤。
  6. 干净-room 验收：全新克隆/临时 worktree，派 Haiku 子代理只许读仓库文档脚本，独立完成 Kotlin 一例 + WebXR + WebSpatial（及完成后的 Unity/OpenXR）构建/安装/启动/验证，逐条记卡点与输出，产出 `docs/handoff/FRESH_AGENT_DRILL.md` 并回修文档。
- **建议执行者**：Claude 泳道（Unity/OpenXR 工程与脚本、干净-room 演练，独立分支不写 Codex 主树）；Codex 泳道（Web 真机闭环、PR#1 合并/发版、CLI 封装对齐）；**用户本人**：Unity 工具链安装与许可证、全局 npm/Agent 配置授权、头显窗口、PR 合并与发版授权。
- **关闭标准**：七类栈各有真机启动证据（Unity/OpenXR 为签名 APK）；新 Agent 干净-room 演练通过；doctor 的 pico_cli=ok；main 默认克隆即得全部示例与文档。

### M13 · 统一能力地图 + 逐复刻应用接口映射 + 可复用共享 XR 模块层

- **出处编号**：CODEX#26、CODEX#29、AGY#30、AGY#61；验收①每款被复刻应用有统一格式接口映射文档与可运行最小示例（SDK 版本/权限/真机限制/坑）；②深度扫描/空间测量/透视可视化/媒体投影共享模块有实际调用方；③能力地图覆盖全部官方能力类别并与复刻任务双向链接；④公开经验入库并更新 BOARD。
- **判定**：**not_done（合成交付物与模块层）**；原料质量高但未合成、未链接、未模块化。
- **证据**：
  - 原料扎实：`../research/claude-sweep/pico-official-dev.md`（268 行）§2 是 PICO OS 6 能力矩阵（Spatial SDK BOM 6.3.4：WindowContainer Planar/Volumetric/Stage、EYE_TRACKING、26 关节手势、24 关节身体、MeshTrackingManager 语义网格、PlaneTrackingManager、XR_META_environment_depth、WorldTrackingManager 锚点 ≤1024/建议 ≤3m/召回 ≤5m、VST、XR_PICO_camera_image、SpatialML SecureMR、ObjectAudioComponent、VideoMaterial/StereoImage）；`pico-store-clones.md`（302 行）逐个核实 23 个付费应用与 10 个复刻候选；`../OS6_APP_EXPLORATIONS.md`（395 商品扫描 + 15 行产品→能力→实现对照）；`../APP_FUNCTIONS_CATALOG.md`（14 包 294 项 App Functions）。
  - 缺口硬证据：全仓（两个 kit 树 + 五个应用仓 + 调研临时目录）`grep -rFl "能力地图"` 与 `"接口映射"` 零命中；无 `docs/CAPABILITY_MAP*`、无 `docs/clones/`、无 per-app MAPPING；GitHub 无 depthray-open/trace-space/wordspace 等复刻仓。
  - 双向链接为零：OS6_APP_EXPLORATIONS 与 pico-store-clones 中 `examples/` 链接数 0；四个能力示例 README 不回链 Depthray/金冉/墙绘/AirScan 等目标；claude 分支 README 文档索引未收 docs/research 与 BOARD。
  - 共享模块层不存在：examples 下无 common/shared/template 目录，各 settings.gradle.kts 只 include(":app")；唯一跨例复用是 tracing-table 用 Gradle `from()` 源码包含 spatial-measure 的 Geometry.kt（全 examples 仅 1 处）；其他游戏/应用仓只消费 kit CLI 与 spatial-lint（Makefile/SKILL 可证），无空间能力代码消费方；`spacepro xr scaffold` 只是包装官方 pico-cli project create。
  - 能力示例缺口：锚点（createAnchor/loadAnchor）零实现；无 MeshTrackingManager 网格导出 DXF/SVG/GLB/PLY；ObjectAudioComponent 无实际挂载；`scripts/pico-store-scan` 未创建；BOARD 无本需求专项行；claude/takeover-board 分支无 PR，调研未进 main。
- **缺口**：CAPABILITY_MAP 四层主表；P0 三个 MAPPING（depthray-open / trace-space / word-space，P1 补 space-measure、spatial-files）；双向链接改造与 CI 链接门禁；`modules/spatial-common`（Geometry/射线相交/姿态判定/三点标定/passthrough overlay/stereo-depth/media-projection/spatial-audio-cue）；spatial-anchors 与 mesh-scan-export 两个新示例；Android CI；`scripts/new-clone-project.sh` 模板；BOARD 专项与分支 PR；`scripts/pico-store-scan` 持续监测。
- **补做方案**：
  1. Claude+Haiku 起草 `docs/CAPABILITY_MAP.md`：主表四列串联——商店原版功能（应用/包名/版本/价格/差评痛点，锚点链接调研）→ 官方能力（精确 API + BOM 6.3.4 + 权限 + Full Space 约束 + 锚点限制）→ 复刻实现（examples 路径 + 测试数 + 装机版本或 T 任务 ID）→ 验收证据状态；Sonnet 逐条对证据核验。
  2. 写 `docs/clones/<slug>/MAPPING.md` 固定模板：原版证据、功能→API 逐项映射、SDK/权限/真机限制、最小示例与测试/装机证据、踩坑（链 PITFALLS/FIELD_NOTES/差评主题）、可执行验收用例。P0：depthray-open（M03）、trace-space（对标金冉画板/墙绘投影/铅笔，以 tracing-table+spatial-measure 为内核）、word-space（对标 VR 单词斩，spatial-compose 多窗 + TTS + SM-2；先把 wordspace-xr 从 0-commit 拷贝改为真实 ECDICT 词库 + SM-2 核心 + 单测 + 空间界面）。
  3. 双向链接：给两篇调研的可复现项目/候选节加 `../../examples/<name>/README.md` 相对链接；四个示例 README 加「对应商店复刻目标」小节回链地图与 MAPPING；README 索引收录 CAPABILITY_MAP、research/、BOARD；用现有 CI Markdown 链接门禁防漂移。
  4. 共享模块归 Codex 在 PR#1 合并后主导：建 `modules/spatial-common`（Android library 或复合构建），先迁 Geometry.kt 与有界射线/300ms 姿态判定，再沉淀三点标定、passthrough-overlay 失效链、stereo-depth 三源、media-projection、spatial-audio-cue（补真正 ObjectAudioComponent 方位演示）；spatial-measure/tracing-table 改模块依赖并删除 `from()` hack；wordspace-xr 与新 trace-space 作为首批外部调用方（改 applicationId/包名/提交）达成「有实际调用方」；CI 加 JDK21 Android job 跑 testDebugUnitTest/lint/assembleDebug。
  5. 补 `examples/spatial-anchors`（create/load/remove + 跨会话重定位 + 丢失提示，JVM+androidTest）与 `examples/mesh-scan-export`（网格浏览 + 重力平面轮廓 + 导出 DXF/SVG/GLB/PLY）；spatial-compose 音频补 ObjectAudioComponent 挂载与方位验证。
  6. BOARD 增「能力地图与复刻底座」专项行（按验收①–④列勾选与证据）；claude/takeover-board 开 PR 合 feat/white-spatial-starters 或等 PR#1 合并后 rebase；落地 pico-store-scan（复用已记录的榜单/评论接口配方）做价格评分差评回归。
- **建议执行者**：Claude + Haiku（地图/MAPPING/链接/扫描脚本/文档 PR，不碰 Codex examples 树）；Codex（共享模块抽取、Android CI、示例改造，PR#1 单一写入者）；编排层（协调分支合并时机与 wordspace-xr 归属）。
- **关闭标准**：CAPABILITY_MAP 与 ≥3 份 MAPPING 入库且双向链接 CI 通过；spatial-common 有 ≥2 个真实调用方；anchors/mesh 示例有 APK 与测试；地图与 BOARD 进入 main。

### M14 · 统一素材管线：商用级素材复用 + Blender 自制 + 专业 icon 与全密度图标

- **出处编号**：CODEX#29、CODEX#3、CODEX#5、CODEX#2、CODEX#9、AGY#74、CLAUDE#1、AGY#75；验收①全品类商用级完成度无占位；②每素材登记台账（路径/URL/作者/许可/商用/署名）+ 1024 启动 icon 与各密度商店图；③ Blender 源/烘焙可复现、LOD/纹理压缩适配；④ affectui-components 等已购组件与 GitHub 优秀组件/skill 实际安装使用；⑤ 素材视觉 review。
- **判定**：**partial**——CC0 素材池约 2.6GB 与调研分级已就位、Neon 有少量高质量 CC0 接入与 CREDITS；但管线未产品化、素材未被游戏消费、icon 未定稿、Blender 源缺失、已购组件未使用、无视觉 review 闭环。本项源需求无独立证据块（v=null），结论由 M09/M13/M02/M04 的证据旁证。
- **证据**：见 M09 素材池清单与许可风险；Neon `game/public/assets` 仅约 392KB（Poly Haven 4 文件），Kenney Coaster Kit 183 GLB 未接入；castle-cowling.glb 63KB 无来源；GazeDrop icon 有 `pico-design-lab/gazedrop-icon` d1–d6 六轮设计 + RATIONALE 但未定稿导出（用户曾点名「icon 太丑了」）；各应用 R1001 三层 1024 图标已在部分 APK 但缺统一各密度/商店图与专业终稿；affectui-components 已购组件库在任何项目构建中无消费证据；GitHub good case/skill（如 PICO-Intelligent-Plugins）未安装；无素材视觉评审报告（W6 VISUAL_REVIEW 未落盘）；polyhaven 目录为 0B（下载未完成）；fonts-icons 仍在 _staging。
- **缺口**：素材库顶层 INDEX/总 manifest 与用途映射；许可判定与隔离（同 M09）；素材子集化/LOD/压缩/合批流水线与构建期拉取脚本；Blender 建模-打光-烘焙-导出 GLB 流程与源文件入库规范；icon 专业重设计定稿（1024 + 各密度 + 商店横幅）并经视觉评审；affectui 与优秀组件/skill 的实际安装使用记录；每游戏 ASSET_LICENSES 与应用内致谢页；素材批次截图对比 review。
- **补做方案**：
  1. Claude+Haiku 完成 `pico-asset-library/INDEX.md`（每包：来源 URL/作者/许可/可否商用/署名要求/场景映射/文件数/哈希），把 Kenney Coaster Kit、Quaternius 奇幻/角色/怪物、Kenney game-icons/audio、ambientCG PBR 按游戏需要子集化；写 `scripts/asset-import.sh`（校验许可 manifest → glTF-Transform 减面/纹理压缩 → 输出到目标仓 `assets/` → 追加 ASSET_LICENSES 条目），QAL/Sonniss/Unity EULA 类只写构建期拉取 + gitignore。
  2. 优先在 M02 Neon 与 M04 魔法游戏落地首批消费：Kenney 轨道件接入雨线城/城堡替换盒体楼与方块车头；Quaternius 角色/怪物接入城堡路线与魔法学院；CC0 音效替换部分程序化占位（程序化音频本身是高质量资产，保留并登记）；每批出前后截图与 draw call/三角面预算对比，过 Haiku 视觉评审 + Sonnet 复核。
  3. Blender 管线：为城堡车厢、学院模块、奶蛙角色（若做梗关卡）建 .blend 源 + 烘焙脚本（`scripts/build-*.py`，可重建 GLB），场景真实灯光/材质/LOD；本机 Blender 可用性先只读核对版本。
  4. Icon：Claude 设计线把 GazeDrop d1–d6 收敛为终稿（或用 Haiku 批量出方向 + 视觉模型评分 + 用户终选），产出 1024×1024 启动 icon、各 mipmap 密度、商店 512/1024 与横幅；同步 Neon/Depthray/魔法学院/矩阵新品 icon；全部过 R1001 三层与 16KB 对齐检查。
  5. 组件采用：经评估实际安装 affectui-components 到至少一个项目（先核授权范围与许可），把 PICO-Intelligent-Plugins skills 与自研 spacepro skill 做引用/合并（依赖 M12 的 pico-cli 安装授权）；每个采纳组件在仓库记录安装位置与调用方。
  6. W6 视觉评审落 `docs/handoff/VISUAL_REVIEW.md`：94 组媒体 + 7 PR 七视角评分与 P0–P2 清单，素材占位/拉伸/AI 拼贴逐项打回。
- **建议执行者**：Claude + Haiku（素材治理、批量导入、icon 方向、视觉评审）；Codex（游戏仓集成与 Blender 流程、构建验证）；**用户本人**：affectui 授权范围确认、icon 终选、素材方向主观验收。
- **关闭标准**：每个上线候选游戏的进包素材 100% 有许可台账与署名；至少一条游戏线完成 CC0+Blender 混合升级并通过视觉评审；icon 全密度齐套；已购/开源组件有真实调用方。

### M15 · 开发者账号 / 比赛 / 上架 / 变现作战包（12-19 硬窗口 + COI 闸门）

- **出处编号**：AGY#63、AGY#56、CODEX#20、CODEX#33、CLAUDE#3、AGY#61；验收①开发者注册认证与材料清单；②比赛台账 + 至少一个提交（重点 PICO Space Program 2026：截止 2026-12-19 09:00、线下真机测试 12-04~12-18、决赛 12-26 北京、三赛道 Spatial Kotlin/Unity Spatial/OpenXR、多窗口+30 分钟无崩溃+开源加分）；③至少一个达标作品备齐提审包；④落地至少一条变现路径；⑤ COI 与逐项授权。
- **判定**：**not_done**——无账号认证完成证据、无报名/提交/Vibe Lab 回执、无签名 release/隐私政策/分级材料、COI 未确认；本项源需求无独立证据块，旁证（M09/M10/M11/M12/M17）显示所有前置工程项均未闭环。
- **证据**：`../CONTESTS_AND_AWARDS.md` 已整理赛规与 COI 章节；`本机 Downloads/PICO-XR-QA-2026-12-04/SpaceProgram/参赛报名与交件草稿.md`（QA 证据目录，未入 git）已把 GazeDrop 列为首选、Neon 为 WebXR 待确认赛道；各仓 `android/vibelab.yaml` 仅为配置（Neon `videos: []`、NetSight slogan 已收窄为系统监视器）；无报名凭证；设备已装 `com.picovr.vibelab` 但无提交记录；七个自研包全 debug/unsigned 签名、versionName 漂移；无隐私政策/数据安全表单/IARC/软著/备案材料；变现路径（付费下载/IAP/广告/奖金/开源生态）仅在调研文档中。
- **缺口**：用户本人的 PICO 开发者账号注册/实名/认证与协议；COI/外部参赛审批（M09）；赛道选择与 WebXR 归属主办方确认；参赛作品选定与提审包（签名包、隐私政策、内容分级、icon/截图/视频、中英描述、审核预案、多窗口验证、30min 压测、开源链接）；Vibe Lab/Devpost 提交；商店上架主体材料；变现方案与至少一条落地；比赛台账持续更新。
- **补做方案**（倒排，今天距截止约 15 天，线下测试期今天开始）：
  1. Claude 立即产 `docs/contest/SPACE_PROGRAM_2026_BATTLE_PLAN.md`（T56）：倒排日历、赛道映射（建议证据最全的 GazeDrop 待 M10/M11 闭环；Neon 走 WebXR/OpenXR 需主办方确认或 M12 Unity 版；NetSight/HoloVoice 走 Spatial Kotlin 但需 M01 方向决策）、提审物料清单与责任人、30 分钟 soak 矩阵（T57）、多窗口演示脚本、英文 TL;DR 与 rubric 自评。
  2. Claude 产 T58 合规包模板：每应用中英隐私政策（相机/麦/眼动/手势/SPATIAL_DATA/LAN 权限用途）、数据安全表单、IARC 分级问卷、软著/备案口径、keystore 保管与 Actions 签名方案（T59，Secrets 不入库）；公司主体/实名信息只由用户在私有渠道办理，不进公开仓。
  3. Codex 出 release 签名 workflow 与版本对齐（≥2 仓产 signed APK 真机共存升级验证）、R8、release WebView 调试开关复查、崩溃基线（support-bundle）。
  4. 设备窗口完成 T57 soak 矩阵与多窗口证据（M11）；媒体按 M11/M14 规范补齐交件版（≤3min 真实实录、2560×1440 封面、1080p、<1.8MB WebP、隐私 contact sheet；T66）。
  5. **用户本人不可代理的动作**：COI 核查（M09）→ 开发者账号实名/认证 → 与主办方确认赛道 → 本人报名与提交 → （赛后）领奖/收费/上架授权；Agent 只备齐材料与 dry-run。COI 未过则改非奖开源展示路径（Vibe Lab 非奖、GitHub 开源叙事、社区传播），不碰现金奖赛道。
  6. 变现：先落地「开源仓库 + 社区 good case + 比赛曝光」的生态路径；付费/ IAP 待商店主体与 COI 明确后再做（Depthray 式付费复刻需注意只做干净室原创、不复制原版资产与商标）。
- **建议执行者**：Claude（作战包/合规模板/物料/台账，Haiku 起草中英文案）；Codex（签名 CI/soak/构建）；**用户本人**（COI、账号、实名、报名、提交、收费，逐项授权）。
- **关闭标准**：COI 结论在案；至少一个作品提交并取得回执（或用户书面决定走非奖路径）；提审包清单逐项有证据；比赛台账状态更新到 M16 LEDGER。

### M16 · 单一权威结构化需求台账 + GitHub issue/看板化 + 持续回扫机制

- **出处编号**：AGY#77、AGY#63、AGY#71、CLAUDE#4、CLAUDE#1；验收①七态台账（未开始/雏形/返工中/待验收/已完成/已上架/参赛）+ 负责项目与证据链接并落到仓库看板/issue；②三个点名交付物逐条返工结论；③定期对照清单无遗漏；④新提示词持续追加抽象。
- **判定**：**partial**——抽象拆分已高质量完成（INTENT_MAP 约 110 条 A–J 需求 + DoD 14 条 + 反面清单 X1–X28；MASTER_BACKLOG T01–T66；BOARD W1–W32；本 GAPS 系列），但没有单一权威七态台账、没有 GitHub issue、ID 体系不映射、载体分散在私有笔记/Downloads/仅分支文档。
- **证据**：`pico-private-notes/INTENT_MAP.md`（483 行，私有非 git）状态为自由五档；`MASTER_BACKLOG.md`（38KB，T01–T66）有 ID/优先级/验收但无状态列与证据链接列，且只在 claude/takeover-board 分支（无 PR）；BOARD 是工作流看板非需求台账；五个 Boulea7 仓 `gh issue list` 均为 0（open_issues_count=1 实为 PR#1），无 Project（token 缺 read:project）；Codex 三轮回扫在 Downloads（82 条 AGY 逐条 + 13 款产品二次回扫）易失且口径三套；本次触发 workflow 的用户新原话（「又在 Codex 里发现…多开 Workflow 核对…多用 Haiku」）尚未追加进 INTENT_MAP；T04 承诺的 MASTER_GAP_REGISTER、T62 的 PROGRESS、W15–W20 GAPS 系列（本文件为游戏分册）此前均不存在，正在由本批 workflow 补齐。
- **缺口**：`docs/LEDGER.md` 主表（需求 ID + A-J/AGY/T/W 映射 + 摘要 + 出处 + 项目目录 + 七态 + 证据链接（commit/PR/APK SHA/录屏路径/验收 JSON）+ 下一步 + owner）；`scripts/sync-progress-board` 从 gh/git/adb/签收 JSON 生成状态草稿；GitHub epic/子 issue + labels（需写授权与 project scope）；每轮回扫→新提示词→新台账行的固定流程；GAPS 系列与 reviews 入库并开 PR；四份清单的 ID 映射与事实漂移纠正（如 Depthray 前提 X5）。
- **补做方案**：
  1. Claude 基于最新 origin/main 开 `claude/requirements-ledger` 分支（避开 Codex feat 树与 autosync docs 提交），建 `docs/LEDGER.md`：初始状态直接采用本批核查判定（如 C2 过山车=待验收、B6.1 NetSight 旗舰=返工中/方向待决策、D1 Depthray=未开始（调研完成）、D2 批量复刻=未开始、H1 参赛=未开始且受 COI 门控）；Haiku 批量起草行、Sonnet 核证据。
  2. 写 `scripts/sync-progress-board`（或 `spacepro progress`）：只读聚合 `gh pr list/checks`、`git log`、`adb dumpsys package`（不记序列号）、Downloads 签收 JSON，生成 `docs/PROGRESS.md` 草稿（9 PR 状态/CI/head/设备包版本/owner/T-ID）；纳入 autosync 每 5 分钟落库或改为手动生成 + PR。
  3. 经用户/编排写授权后：在 `Boulea7/pico-space-pro-kit` 建总台账 issue（或 `gh auth refresh -s read:project` 建 Project v2），五个应用仓各建 epic + 子 issue，labels 表达七态；把 T01–T66 验收句转为 issue body；persona#21972 先做 rebase/CI 准备包并留评审意见（不 force-push），buffin#569 跟进 pending CI。
  4. 把本 GAPS_games-clones.md 与其余五册 GAPS、VISUAL_REVIEW、reviews 作为 W15–W20/W28 产物落 claude 分支并开 PR；把本次用户新原话登记为 CLAUDE#5 并出 INTENT_MAP 第三版（私有）。
  5. 制度化：每轮 Workflow/回扫结束必须更新 LEDGER 状态与证据；Codex Downloads 回扫 md 定期脱敏同步进 `docs/handoff/`（复用 autosync 脱敏 + zero-leak 门禁）。
- **建议执行者**：Claude（台账/脚本/issue 草稿/映射）；编排层（每轮 workflow 回灌与单一事实源维护）；**用户本人**：批量建 issue/Project 的写授权、台账状态争议裁决。
- **关闭标准**：main 可见 LEDGER 且七态/证据列完整；GitHub issue 与台账 ID 双向可查；连续两轮回扫按流程追加无遗漏。

### M17 · 在途 PR 与仓库收口治理（合并策略、Release 对齐、证据入库、跨仓契约）

- **出处编号**：AGY#60、AGY#74、AGY#25、CLAUDE#1、AGY#73、J10；验收①每主题作品有公开仓 + LICENSE + 中英 README + CI 全绿 + Release APK；②README 含特性/安装/演示视频/署名/Agent 接入，看板实时；③gh 优先、个人身份、凭据隐私边界。
- **判定**：**partial（done_weak 集中区）**——仓库、LICENSE、CI、Release 骨架大多存在且质量高，但 7 个 PR 全 OPEN 未合并、版本/签名漂移、证据在 Downloads、部分 XR 源码只在外部 PR 分支。
- **证据**：五个 Boulea7 仓各 1 个 OPEN #1 PR 且 CI 基本绿（neon#1 head a82d811、kit#1 head d297b75/37fa0dc、gazedrop#1 2693df6、netsight#1 c0b3339、holovoice#1 eea776e 且工作树有 8+ 未提交修改）；外部 nwverse/persona#21972 Draft + CONFLICTING + 0 CI/0 评论（正文自检承认新真机截图与系统选择器验收 pending、无 user-attachments 媒体，该仓规则截图只进 PR）；buffin-ai/buffin#569 OPEN、17 项 CI 绿含 33421 默认测试 + 2234 浏览器测试、有 12-04 真机往返证据但 0 评论；nwverse/open-lark#4304 OPEN（23460 增/150 文件，新图标 APK SHA 2b935378 原位升级、44 JVM 测试、Postgres 升级回滚测试、2 张 PR 图），但其 XR 工程 `android/spacepro`、`scripts/spacepro-provision-local.sh`、`skills/openlark-spacepro` 只在 PR 分支，本地 open-lark main 工作树看不到，Draft Release 无 APK；设备已装 `com.nwverse.openlark.spacepro` 0.1.0（03:47 更新 f77b4b20）。
- 版本/发布漂移：HoloVoice v0.2.0 tag 内 versionName=0.1.0；neon/gazedrop/openlark 设备与 Release 均 0.1.0；多个 02:34–03:26 新 APK 未装机未进 Release；kit 最新 release v0.3.0 早于 53 提交成果；claude/takeover-board 调研分支无 PR；五仓 issue 为 0；PR 正文多为英文无中文段；提交身份与零泄漏审计未见违规（autosync 持续过审）。
- **缺口**：PR 分诊/冲突/评论闭环与合并决策；persona rebase 与 PR 媒体附件；OpenLark XR 源码树定位/入库或明确分支策略；Release 版本对齐与签名（M15）；QA 证据脱敏入库（M02/M06/M11）；GitHub 描述去 IP（M09）；跨仓端口/协议契约矩阵（T61：9477/9488/9499/18660/18662/19514/3333/8081 等）。
- **补做方案**：
  1. 编排层与用户定合并策略：Codex 泳道先清自有 5 PR 的线程与存活 P1（M10），CI 绿后由用户/授权人决定合并（Claude 不代合并；ship/steward 类流程需用户显式启动）；合并后打对齐版本 Release（含 APK + SHA256SUMS + 中英 notes + 真实媒体）。
  2. Claude 可接手（符合 CLAUDE#1「Claude 段接手重新搞一手」）：persona#21972 rebase 解 CONFLICTING、准备 PR 截图/视频附件（按该仓规则贴 PR 不进仓）、留评审意见但不 force-push；为 buffin#569、open-lark#4304 生成验收 scenario 与 APK 哈希清单、跟进 CI/评审；定位 OpenLark XR 源码并在其 PR 分支补 DoD 包。
  3. 把 Downloads QA 证据按仓策略脱敏入库（M02/M06），PR 描述补中文段与证据链接；修正各仓 GitHub 描述/Release 标题的 IP 词（M09）。
  4. T61 新增 `docs/CONTRACT_MATRIX.md` 记录跨仓守护进程端口、鉴权（sessions token 不入库）、协议与契约测试；T62 看板脚本（M16）替代 Downloads 看板。
  5. 资源治理 T63：`scripts/qa-clean.sh`（默认 dry-run、白名单清 build/profile/tmp 探针/转码、禁 rm -rf）与 worktree 治理报告（约 11.7G 副本 + 5.5G QA 树 + 8 个 Buffin guidance 树），删除逐项等授权；本任务不执行清理。
- **建议执行者**：Codex（自有 PR 代码与合并前修复）；Claude（persona 准备、证据入库、契约矩阵、评审）；**用户本人**：合并/发布/外部 PR 评审推动授权。
- **关闭标准**：7 个 PR 状态明确（合并或书面 won't-fix/搁置）；每个发布仓 Release 版本与包一致、签名说明齐全；关键 QA 证据在 git 内可追溯。

### M18 · Haiku 大规模并行生产线固化 + 资源/并发治理（「模型自己做游戏自己玩」方法论复现）

- **出处编号**：CLAUDE#1、CLAUDE#2、AGY#78、CODEX#31、AGY#75、CODEX#29、CODEX#32、AGY#63、AGY#73、CODEX#27；验收①每条生产线有可复现技能/脚本（构建→打包→安装→自启→自动化操作/截图/录屏→多小 Agent 分视角评审→回修→复审）与留存记录；②可核验地用 Haiku 批量执行并行任务、产物归档去重、有并发上限与资源监控；③临时产物清理策略实际执行（不用 rm -rf）；④并行产物经主线/校验 Agent 验收；⑤各方向有看板与 owner。
- **判定**：**partial**——本 Workflow 已验证 Haiku 大扇出可行（24 画像头脑风暴、W15–W20 六主题核查、本 GAPS 综合），素材/调研/评审任务池明确；但「游戏生产线 Haiku QA 技能」未固化、评测报告未归档、并发/磁盘治理与清理未落地、四个 CLI worktree 无提交。
- **证据**：用户全局记忆明确「haiku 免费不限量为主力，大扇出一律 model: haiku；sonnet 限流；opus 仅关键步骤；失败从 journal.jsonl 续跑」；工作流 journal 与 `/tmp/claude-takeover/_wf_script_extract.js` 显示 parallel+schema 模式已用于头脑风暴；但 neon 仓 grep haiku 零命中，`skills/game-playtest-line/` 不存在；Haiku 评审产物尚无归档目录（M10 将创建 `docs/qa/haiku-eval/`）；本机磁盘 2T、当前 QA 树约 5.8GB + worktree 副本约 11.7GB + 多个构建产物与 /tmp 审计目录；多个 Codex 会话与 autosync 常驻，并发构建时 CPU/内存/锁是先瓶颈（T63）；清理脚本未建。
- **缺口**：游戏生产线技能与脚本模板（含 Playwright/CDP 试玩、视觉模型打分、问题 schema、修复回流、真机 accept 衔接）；Haiku 任务编排规范（并发上限、重试、去重、产物校验、journal 续跑）；资源监控与清理脚本（dry-run 优先）；每方向看板/owner（M16 LEDGER）；在至少两条新游戏线（M04/M06 新品）首次复现并留档。
- **补做方案**：
  1. Claude 写 `skills/game-playtest-line/SKILL.md` + 脚本模板：阶段 0 调研/素材许可 → 阶段 1 build.sh 出 APK → 阶段 2 桌面 Playwright/ego-qa 自动试玩（多视口/reduced-motion/中英）→ 阶段 3 Haiku 九视角评审（每视角独立 Agent + 结构化 schema）→ 阶段 4 Sonnet 怀疑论核验去幻觉 → 阶段 5 修复 PR → 阶段 6 `spacepro app accept` 真机验收与录屏帧率 → 阶段 7 报告归档与 LEDGER 更新；把 Neon captures/qa 的 ride-check/model-check/lighting 脚本与像素评审法收编为模板。
  2. 建立 Haiku 任务工厂约定：每批 ≤ 合理并发（按本机内存/CPU 采样动态调整，遇卡顿先降并发）、产物写 `docs/qa/haiku-eval/<date>/<app>/<view>.md` + 机器可读 JSON、主线程或校验 Agent 验收后才进交付；失败从 workflow journal 续跑。
  3. 资源治理：`scripts/qa-clean.sh`（白名单 + dry-run + 逐项确认，禁用 rm -rf，用 trash/专用清理）与磁盘/内存采样脚本；标注 Codex QA 锚点目录禁动；worktree 治理报告（T63）；临时下载/解压按环境规则放独立空目录。
  4. 在 M02 Neon 评测与 M04/M06 新游戏线上首次复现该技能，产出可核验的 Haiku 报告与修复闭环；把「Haiku 试玩→清单→修复→复验→录屏帧率」作为后续每条游戏线的强制 DoD 步骤（M10）。
  5. 看板：M16 LEDGER 为单一状态源，BOARD W 行与 T 册映射；编排层保证任一方向（游戏/复刻/素材/CLI/合规）都有状态与负责人，不深挖一个丢下其他。
- **建议执行者**：Claude 主线（技能/编排/验收）+ Haiku 子 Agent 集群（执行）；Sonnet（关键集成与核验）；Codex 泳道（其 ≤32 Agent 限制内的主线开发，Claude 泳道无上限补位）；**用户本人**：清理授权与资源策略确认。
- **关闭标准**：技能入库并在 ≥2 条生产线复现；存在归档的 Haiku 评测批次与修复闭环；清理脚本 dry-run 报告经授权执行；LEDGER 中每方向有 owner 与状态。

---

## 3. 做了但不够好（done_weak）

这些项有真实交付且方向正确，但完成度、证据形态或发布形态达不到「大厂出品 / 可对外演示」标准；多数已被 M 项吸收为具体任务，此处保留登记以防重复计数。

| ID | 事项 | 不够好的硬证据 | 去向 |
|---|---|---|---|
| WK1 | 四个应用 Release showcase 视频 | 时长仅 4.3–10.3s、均为头显 2D 窗口单屏短片；Neon 片还是旧 2077 品牌且全程 0 分；README/参赛 kit 却称完整 showcase 并写 2:35 实拍 shotlist | M02/M11/M15：按媒体规范重拍 60–180s 头显视角真实交互片 |
| WK2 | 签名与版本卫生 | 七个自研包全部 CN=Android Debug 或 unsigned release；GazeDrop/NetSight/Neon release buildType 显式用 debug 签名；HoloVoice v0.2.0 tag 内 versionName 仍 0.1.0；设备包版本与源码/Release 漂移（stereo 0.2.1 vs 源码 0.3.0、neon 装机 02:23 vs head 03:17） | M11/M15/M17：sign-release 脚本、CI 签名、版本对齐、回滚副本 |
| WK3 | 官方 pico-cli / Skills 声称已分层 | pico-cli 未安装、doctor warn、serve 脚本静默回退；SKILL.md 声称基于 1.0.0 与 PICO-Intelligent-Plugins 但本机无插件克隆；文档复现路径断链 | M12：授权安装 1.0.0、setup、doctor 转 ok、文档区分「已验证/待安装」 |
| WK4 | 玻璃 / 3A UX 停在原型 | `pico-design-lab/glass` 有 a-visionos/b-paper-white/c-liquid 三套 HTML/CSS 方案但未移植；kit `SpatialTokens.GlassSurface` 仍是不透明 0xFFF1F2EF 默认填充；stereo-viewer 源码 grep blur/glass/animate 零命中；截图多为 Compose 离屏渲染 | M03/M10：Compose 玻璃材质与动效移植、P1 token 修复、真机截图 |
| WK5 | GazeDrop 专业 icon 未定稿 | d1–d6 六轮设计与 RATIONALE 在 pico-design-lab，但无终稿导出、无全密度/商店图；用户明确批评过「icon 太丑」；设备图标仍为旧版 | M14：终选 + 1024/各密度/横幅 + 视觉评审 + 装机回读 |
| WK6 | QA 证据资产在版本控制之外 | 5.8GB `~/Downloads/PICO-XR-QA-2026-12-0{3,4}` 含评审 md、47 项录图、JSON、两段 Neon 长录屏（共约 30MB），权限 700、非 git、易失；各仓库无统一 QA 台账；PR 正文证据与仓库脱节 | M10/M16/M17：脱敏后入库 docs/qa 或 docs/reviews，建 QA_LEDGER |
| WK7 | 知识库分支孤岛与叙事未纠偏 | 21+ 篇 claude-sweep（约 6,589 行）、BOARD、MASTER_BACKLOG 只在 `claude/takeover-board`（无 PR、main 无）；README/ONBOARDING/SKILL 未索引 research；`TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md` 与 `COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md` 仍把 CyberDeck 写成「极客湾现场用 Agent+CLI 跑出」，与 geekerwan 取证（团队自研未开源工程的流程蒙太奇）不符 | M13/M16/M17：开 PR 合流、建 research/INDEX、回写纠偏 |
| WK8 | 真机截图组不成体系且分辨率不足 | 各仓 docs/media 仅 2–6 张真机静态图且多为 12-03 旧版；最新改名/面板/字幕改版无对应媒体；Neon 2560×1440 横幅由 1280×720 放大；缺沉浸式双目高清组 | M11：四屏组 + 原生捕获规范 + 随版本更新 |
| WK9 | CI 门禁偏代码与文档、缺 Android 真机/单测 job | kit CI 有 Go race、spatial-lint --strict、JS 测试、bash -n、Markdown 链接、零泄漏，但无 Android Gradle test/lint/assemble job；65+ JVM 测试结果只来自本地构建 XML；零泄漏审计不覆盖许可/IP | M10/M13/M09：加 JDK21 Android job 与 license-audit job |
| WK10 | 补做脚手架空转 | `wordspace-xr` 0 commit、原样拷贝 starter（applicationId/包名/README 未改）；`meme-museum-xr` 仅空 docs；四个 Claude CLI worktree 无提交；W27/W23–W26 标「实现中」但产物未落地 | M03/M13/M11/M18：要么按任务做成真实闭环，要么在台账标搁置，不保留「进行中」假象 |

---

## 4. 确认做好（done_well，且本轮未被推翻）

以下项有构建产物、测试、设备回读或外部复核支撑，核查中未发现反证；补做时应作为可复用资产保留，不要重复建设。

| ID | 成果 | 关键证据（verified-as-of 2026-12-04 凌晨） |
|---|---|---|
| OK1 | Spatial Compose / Pico Spatial SDK 主示例群工程底座 | `examples/spatial-compose-kotlin` 完整 Gradle 工程（BOM 6.3.4、compileSdk35、arm64、16KB 对齐），debug APK 31,997,214B、aapt2 包名 com.example.spacepro、apksigner V2 验签；设备 dumpsys 证实 12-03 18:58 安装且 usagestats 有 ACTIVITY_RESUMED（19:04–19:07）。measure/tracing/stereoviewer/trackerharness/orbitcourier/echogarden 六个 Kotlin 示例均有 APK + 装机 + 启动/截图证据；docs/media 新鲜真机风格截图经逐张目视确认为真实应用渲染；TEST-*.xml 共 65 个 JVM 测试 failures=0 errors=0 |
| OK2 | Controller-tracker-harness 能力工程 | 6DoF 遥测、五层输入降级、HyperSense 触觉、BodyTracking 24 关节 + MotionTracking 3 点的完整实现与 8 项单测；APK 已签名安装并有 12-03 19:04–19:09 启动记录；12-03 真机回执确认 6DoF=true、Shared Space=true、实机硬件模式=true，且诚实记录手柄未连接（未夸大） |
| OK3 | OpenXR 运行时能力核查与探针 | `scripts/spacepro-openxr-probe.sh` 实跑成功：active_runtime 指向 libopenxr_forwardloader.so；运行时包 com.pico.xr.openxr_runtime 2.2.0 / spatial runtime 6.3.0；提取 libpxrruntime.so 扩展 count=170，含 passthrough / camera_image / hand_tracking / eye_gaze / environment_depth / spatial_mesh / BD_motion_tracker 等；WebXR XrHostActivity 沉浸式宿主有真实前台焦点记录 |
| OK4 | Kit 文档 / 脚本 / CLI / 环境基线 | README 约 36KB、docs 29+ 篇（SPATIAL_DEV_ROUTES 七栈路线、TOOLCHAIN_AND_WORKFLOWS 含 PDC 1.5.1 与 pico-cli 命令、PITFALLS 419 行、WIRELESS 384 行、AGENT_ONBOARDING_PLAYBOOK 222 行、spacepro-zero-to-hero SKILL 238 行）、scripts 17 个、CI 全绿（PR#1 最新 41s success）；`spacepro` v0.3.0 doctor --json 实跑正确识别 USB+双无线 transport、5GHz/2593Mbps、PDC/Connect 互斥、VPN 共存；本机 build-tools 35/36/37、platforms android-35/36/37、Gradle 8.13、PDC 1.5.1、PICO Connect 20.6.7 与文档精确一致 |
| OK5 | 调研知识库的事实质量与渠道覆盖 | claude-sweep 21+ 篇约 6,589 行，七渠道（GitHub 700 / B站 266 / 官方文档约 300 / Reddit 128 / Apple 约 120 / YouTube 59 / Pico Store 44 等域名计数）均带 URL+日期+证据分级；geekerwan.md 逐帧取证并经独立复核（npm `@picoxr/pico-cli` 0.7.0=2026-11-11、1.0.0=2026-12-02；PICO-Intelligent-Plugins 仓库真实 Apache-2.0；抽查 10 个引用 URL 9 个 HTTP 200；Reddit 引用的 5 个 GitHub 仓经 gh api 全部真实）；vr-game-inspo C1–C20 与 mr-games Top10 有筛选/淘汰理由；zero-leak-audit 通过，公司材料边界干净 |
| OK6 | Neon Coaster 工程本体与桌面质量 | 约 1.19 万行非测试 TS + 1,336 行测试、三路线约 6000 行世界代码、44 测试全过、PR CI 全绿；桌面 365.9s/21,765 帧 0 个 >50ms/0 上下文丢失/资源稳定；PR 评审 finding→修复提交（810b1c2/f6b1881/cc5a146/1b536e8/aa136cf/b38d093/9c0630c/a82d811）+ 回归测试闭环，最新 Codex 评审无发现；Poly Haven CC0 素材逐项署名+哈希+重建脚本并通过缺失降级测试；用户在社区群对完成度有明确正反馈（去标识引用） |
| OK7 | NetSight Go 桥接协议栈与真实设备发现 | 约 5100 行适配器为真实协议帧实现（miio hello/MD5 派生/AES-128-CBC/MIOT RPC；HA 791 行；Matter 426；ONVIF WS-Discovery/SOAP/PTZ 486；CastV2 protobuf 490；webOS/tizen/airplay/macos_host/compute），531 行测试、Go -race CI 绿；只读 API 实读 11 台真实设备与本机 Mac 实时指标（CPU/RAM/活动应用/视频流）；Windows 伴侣采样与 Windows 独立计数器交叉一致；生产代码无 mock 路径（CI 有反假数据断言） |
| OK8 | GazeDrop 真机文件传输闭环 | 12-03 头显↔Mac 服务双向传输 41,556B 沙丘照片 SHA 一致、拒绝回执、重启恢复配对；12-04 经系统分享→四符号配对→发送→Mac 保存 SHA 一致（PR#1 哈希级记录 + 设备媒体 paired-file-headset.png 经目视确认真机「文件投送」界面，所列文件大小与设备 /sdcard 实际文件对应）；PR CI 全绿 |
| OK9 | 外部协作 PR 的真机往返证据 | buffin#569：17 项 CI 绿（33,421 默认测试 + 2,234 浏览器测试），protocol-7 APK 保留配对收发一轮、冷启动可见、独立 diff 窗、PTY 重接、QA32 隔离 daemon 交换、新 APK 原位升级字节匹配；persona#21972：168 个 JVM 测试、APK 内 887 运行时文件与 web/dist 字节一致、签名与旧包匹配、旧包真机三桌面会话保持焦点；open-lark#4304：新图标 PackageManager 回读为橙色飞鸟、旧版冷启动 Owner 认证受保护接口 200、44 JVM 测试、配置/样式 30+189 项、一次性 Postgres 升级-回滚后端测试 |
| OK10 | CC0 素材池与许可调研基础 | `pico-asset-library` 约 2.6GB：kenney 31 包 17,544 manifest 全 CC0 且每包 License.txt；ambientCG 30 套 2K PBR 全 CC0 带 manifest 与 LICENSE_NOTES；khronos 15 模型 116 文件逐模型三源交叉许可表；quaternius 1.1G 含明确 CC0 包；`free-3d-assets.md` 六级许可分级、QAL/Sonniss/Unity EULA 构建期策略、Mixamo 不对中国区开放等关键事实经核实 |
| OK11 | 多 Agent 核查与落库机制 | autosync 守护每 5 分钟做私网 IP 脱敏 + zero-leak 审计 + commit/push（本文件所在分支持续可追溯）；本 Workflow 的「双提取 → 逐项对照 → 怀疑论复核」方法产出 MASTER_BACKLOG 66 项、PICO_DOMAINS_DIRECT 与本 GAPS 系列；Haiku 大扇出（24 画像、六主题核查）已证明可规模化，失败可从 journal 续跑 |

---

## 5. 无法核实（本批无独立证据块或必须硬件/用户动作才能关闭）

### 5.1 九条 `v=null` 源需求的处置

| 源需求 | 本批独立核查 | 已有旁证（来自其他条目） | 关闭方式 |
|---|---|---|---|
| 6DoF 手柄/腰带/追踪器 + PS VR/Switch/Xbox 适配（AGY#50/60/63、CODEX#8） | 无证据块 | tracker-harness 工程与单测 OK2；设备无物理手柄；跨平台文档仅有调研 | 见 M08：硬件到货后真机验收 + pad-probe 专项 |
| GazeDrop 全需求（AGY#74、CODEX#4/24/25/26） | 无证据块 | 传输闭环 OK8；扫描/Kiroshi 旗舰入口在 PR 分支成死代码（T44/M01 同类问题）；icon 未定稿 WK5；权限 P1（M10） | 并入 M01 同型决策（T44：恢复扫描旗舰或收敛为投送）+ M10 评审 + M14 icon |
| 过山车 3A 化全量标准（CODEX#29 等） | 无证据块 | M02 证据极充分（代码/测试/桌面 QA/缺口 grep） | 按 M02 执行与设备窗口验收 |
| 统一素材管线（CODEX#29/3/5/2/9 等） | 无证据块 | OK10 素材池、M09 许可风险、M14 管线缺口 | 按 M14 落地并做素材视觉 review |
| 批量商店复刻矩阵（CODEX#29/26、CLAUDE#1/3、AGY#63） | 无证据块 | M03 Depthray 档案、M13 地图/模块、T52 Top10 未做、wordspace 空转 X7 | M03/M13 + T52 候选评分与首批选择（需用户确认） |
| 上线级性能与舒适度（CODEX#20/29、AGY#63/44/46） | 无证据块 | 桌面 60fps/366s soak（OK6）；真机帧率/热/SSQ 全缺；舒适选项 Neon 有 vignette/模式但未实测 | M02/M11：真机帧时间、30min soak、晕动评分 |
| 公开仓库规范化迭代（AGY#60/74/25、CLAUDE#1、AGY#73、J10） | 无证据块 | M17 仓库/PR/Release 治理证据；LICENSE/CI/零泄漏基本满足 | M17 收口；新仓按模板执行 |
| 开发者账号/上架/比赛/变现（AGY#63/56、CODEX#20/33、CLAUDE#3、AGY#61） | 无证据块 | M15 赛规/COI/草稿/签名缺口证据 | M15 + 用户本人办理 |
| Haiku 并行产能方法论（CLAUDE#1/2 等） | 无证据块 | OK11 机制已验证；生产线技能未固化 | M18 |

### 5.2 必须在设备或用户侧关闭的门项（只读核查无法判定）

1. **头显佩戴主观与性能门**：所有游戏的双目沉浸帧率/帧时间、晕动（SSQ）、双眼融合、MR 透视质量、空间音频佩戴听感、手柄震动手感、30 分钟 soak 与多窗口——需用户让出 20–45 分钟窗口并授权安装/启动/录屏。
2. **外设硬件门**：双 6DoF Space Controller 是否到货配对（群内 2027-01-31 发货口径需以实物为准）、3 颗腰/踝追踪器、PS/Switch/Xbox 手柄是否在手。
3. **真实协议凭据门**：Home Assistant URL + 长期令牌 / 米家 32-hex token / Matter Server；或确认先用无凭据的本机 Mac 屏幕流 + Q990H CastV2 完成 NetSight 闭环。
4. **用户决策门**：NetSight A（恢复旗舰）/B（收敛面板）；Depthray 全功能对齐 vs 双产品先行；Neon 分数攻击 vs 失败态、原创致敬 vs IP 学习分支；参赛作品与赛道；七个 PR 合并策略；批量建 issue/新仓/Release 的写授权。
5. **合规身份门**：用户作为 PICO/字节员工的 COI/外部参赛书面确认；开发者账号实名与报名提交只能本人完成。
6. **工具链安装门**：Unity Hub/Editor（数 GB + 许可证登录）、全局 `@picoxr/pico-cli@1.0.0` 与 Agent setup——需明确授权并协调并行 Codex 环境。

---

## 6. 建议的协作编排与时间线

**三条写入轨道（避免共享文件双写）**：

- **Claude 泳道**（本 worktree `pico-space-pro-kit-claude` 与独立新 worktree/新仓）：能力地图与 MAPPING、本 GAPS 系列与 DoD/Haiku 评测报告、许可制度/审计脚本/台账、LEDGER 与 sync 脚本、`app accept`/device snapshot CLI（W23/W25）、Unity/OpenXR 工程、新游戏仓（魔法学院、手影洞窟等）、素材治理与 icon、矩阵展示页。全部以文档/独立分支/PR 交付，不直接改 Codex 活跃工作树。
- **Codex 泳道**（`pico-space-pro-kit` 主树 feat/white-spatial-starters/PR#1、neon/netsight/gazedrop/holovoice 各 PR 分支、设备 QA 队列）：examples 与应用代码的单一写入者、P1 修复与 PR 线程、共享模块抽取、Web 真机闭环、合并/发版、设备窗口执行。Claude 的评审以 PR 评论/证据包回灌。
- **用户本人**：第六节 5.2 的六类门项；所有外部写动作（建仓、推送、Release、报名、COI、收费）逐项授权。

**时间线（倒排 2026-12-19 09:00 中国区截止；线下真机测试期 12-04~12-18）**：

- **即刻（不需设备/授权，Claude+Haiku 并行）**：M09 制度/审计脚本、M10 DoD 模板与 Haiku 九视角评测批次、M13 地图/MAPPING 起草、M16 LEDGER、M18 生产线技能、M01 决策备忘录、M03 对照表、M14 素材 INDEX。
- **当天（需用户授权的桌面写）**：pico-cli 安装与 doctor 验证；Unity 工具链安装（后台数 GB）；批量 issue/新仓授权后建 `depthray-open`、`arcane-academy-xr`、`pico-game-matrix`；Codex 修存活 P1 与 IP 改名。
- **12-05~12-10（一个集中设备窗口 + 后续短窗）**：M11 accept 流水线先在 1–2 个应用跑通；按优先级批量装机验收七应用 + 三件套 + 新品切片；同步帧率/内存/冷启指标与第一批 30min soak；外设到货则插入 M08 专项。
- **12-11~12-16**：修复回归、Haiku 复审、画质/素材升级、Depthray/魔法游戏垂直切片与加深、参赛包物料与视频终剪、签名 Release。
- **12-17~12-18**：参赛作品同版 30 分钟 soak + 多窗口终验、license-audit 全绿、COI 结论到位、报名材料 dry-run。
- **12-19 09:00 前**：用户本人完成提交；未完成 COI 则切换非奖开源展示路径。

**并行治理**：编排层指定单一设备写入者与队列锁；只读核查可并行，install/start/录屏排队并先查热状态与前台焦点；Haiku 大扇出按内存/CPU 采样控并发；所有产物先落 git 仓库或指定任务目录再引用，证据不得只留在 `/tmp` 或 Downloads。

---

## 7. 附：必须补做前 15 条速览（与本文件 M01–M15 对应）

```text
M01 NetSight/CyberDeck 2077凝视Hack旗舰｜regressed（核心闭环not_done+PR方向回退）｜先出A恢复旗舰/B收敛面板决策备忘录；Claude从main开分支实现真实DetectorHook世界坐标+恢复HUD主入口+5步教程，零凭据先闭环Mac屏幕流与Q990H控制，再配HA/米家；Codex修权限/Back P1与25线程；设备窗录真实闭环｜Claude泳道主导+Codex修分支+用户拍板/给窗口/给凭据
M02 Neon过山车3A化收口｜partial（震动/双目帧率/沉浸录屏/教程/奶蛙梗/发布未闭）｜补hapticActuators+Android震动桥与测试、4步教程+设置持久化+胜负骨架、奶蛙玩法关卡、Bloom/阴影/IBL与CC0素材接入、设备窗双目90fps整圈录屏+30min soak、清PR线程合并发v0.2.0并去2077品牌｜Codex主仓收口+Claude/Haiku六视角评测与独立小修+用户佩戴验收与发布授权
M03 Depthray开源复刻平权｜not_done（无仓无产品，仅stereo-viewer/measure切片）｜先落中英DEPTHRAY_COMPARISON与MAPPING并校准前提（Depthray是91%好评2D转3D标杆、PICO无第三方mono2stereo）；授权建Boulea7/depthray-open(MIT)以stereo-viewer为内核；Haiku并行差评/字幕/SMB调研；补SMB中文发现/字幕/玻璃UX；设备窗佩戴验收+原版对比录屏+Release APK｜Claude主导立项与骨架+Codex抽码/CI+用户建仓授权/窗口/范围决策
M04 霍格沃茨风魔法探索解谜游戏｜not_done（仅Neon内58秒轨道施法路线，无自由探索/解谜/教程）｜授权建独立仓arcane-academy-xr复用Neon WebXR管线；先做大厅+照明咒开门+3纹章垂直切片；加摇杆/瞬移locomotion与3-4咒语谜题闭环、10-15分钟任务线；接入Quaternius/Kenney CC0奇幻包+Blender自制模块与源文件；Haiku批量素材/QA；设备10分钟录屏帧率；IP仅进不公开学习分支并标注｜Claude+Haiku主建+Sonnet集成+用户建仓/窗口/IP路线
M05 2077风完整黑客游戏Demo｜partial（仅Neon雨线城主题乘车与NetSight工具，无黑客核心循环）｜在Neon插件架构加5-8分钟雨线城黑客章节（破解QTE/义体能力/安保遭遇/胜负）或开独立cyber-hack-xr原创仓；Haiku产关卡数据文案；震动教程帧率与M02共用补丁；IP风味只进noncommercial分支；向主办方确认WebXR赛道归属，必要时用M12 Unity底座｜Codex仓内章节或Claude新仓+用户路线/IP/赛道决策
M06 游戏矩阵3-5款+三件套产品化+展示页｜partial（三件套代码可玩但短局/无头戴证据/无独立发布，新品仅提案）｜Codex把orbit/echo/postcards扩到10分钟内容+成长结算+build.sh+soak；Claude/Haiku按mr-games Top10先做《手影洞窟》等2款新品走完整生产线；Downloads QA证据脱敏入库；建GAME_MATRIX.md+GitHub Pages矩阵页与混剪；设备窗批量accept｜Codex三件套+Claude/Haiku新品/矩阵+用户窗口/建仓授权
M07 Space Pro独有能力决定玩法旗舰+能力台账｜partial（能力代码扎实但无一款缺它不成立，双输入/MR锚点无真机签收）｜先落11能力×游戏台账（代码位置/核心性/降级/设备证据）；Claude独立分支做真实桌面锚定MR桌游（PlaneTracking+裸手/手柄棋子+失效暂停）或Echo强制听声定位回合；设备窗双输入/遮挡/丢跟踪降级录像｜Claude台账+旗舰切片+Codex设备验收+用户窗口/手柄确认
M08 手柄震动/追踪器实测与PS/Switch/Xbox适配｜not_done（无物理手柄枚举、震动全缺、跨平台零验证）｜用户确认硬件到货；Codex按Runbook巡检tracker-harness实时遥测/触觉/24关节/3点校准并录屏；Claude/Haiku写pad-probe只读脚本与PAD_COMPAT_MATRIX，逐一手柄实测映射录屏；统一震动抽象随M02落地；不支持设备给降级说明｜Codex真机验收+Claude跨平台调研+用户硬件/在场
M09 素材许可双轨制度+全量审计+IP清洁｜partial（制度/审计/脚本缺失，公开APK/Release仍含Kiroshi/ctOS/nightCity2077）｜Claude/Haiku产双轨政策、LICENSE_AUDIT报告、license-audit.sh（素材登记+APK IP词扫描）、各仓ASSET_LICENSES、素材库INDEX与freesound许可判定；Codex执行NetSight/GazeDrop/Neon改名与清洁重建、修正仓描述/Release；用户完成COI书面确认前不报名不发布｜Claude+Haiku制度审计+Codex改名重建+用户COI/发布授权
M10 统一DoD质量门+Haiku九视角评测+PR阻断清零｜not_done+regressed（无评审包/Haiku报告；315线程267未决；NetSight权限/Back、GlassSurface不透明、GazeDrop失败重置等P1存活）｜建DoD_GATE模板与指标阈值；立即派Haiku对7交付物各9视角评测+交叉挑刺+Sonnet怀疑论核验，报告落docs/qa/haiku-eval；分诊线程并修存活P1；设备采帧率/冷启/崩溃/成功率/内存+30min soak；用户走查签认｜Claude调度Haiku/Sonnet核验+Codex修复+用户签认
M11 一键真机验收流水线+媒体规范+排队回滚｜partial（原语齐备但app accept未落地、视频仅4-10秒窗口片、队列纪律在私有笔记）｜Claude在W23/W25 worktree实现spacepro app accept（badging/签名一致性/16KB/旧包回滚/启动/logcat/截图录屏/性能/manifest）与device snapshot；写DEVICE_ACCEPTANCE_SPEC与DEVICE_QUEUE；授权30-45分钟窗口按优先级跑7应用双传输场景并采指标｜Claude CLI/规范+Codex设备执行+用户窗口授权
M12 XR全栈底座Unity/OpenXR/Web闭环｜partial（Kotlin栈强；Unity仅骨架无工程、OpenXR无APK、Web真机闭环未证、pico-cli断链）｜授权装Unity6000.3+Android模块与pico-cli@1.0.0；Claude补Unity Full Space工程+build-and-install.sh签名APK与OpenXR NativeActivity双眼立方体APK+CI NDK job；Codex做WebXR/WebSpatial头显闭环录屏；修PR#1合并发v0.4.0；派Haiku干净-room演练产出FRESH_AGENT_DRILL｜Claude Unity/OpenXR/演练+Codex Web/合并+用户工具链与窗口授权
M13 能力地图+逐app映射+共享模块层｜not_done（无CAPABILITY_MAP/docs/clones/双向链接/shared module）｜Claude/Haiku综合已核实调研写CAPABILITY_MAP四层主表与depthray/trace-space/word-space三份MAPPING、改造双向链接；Codex合并后抽modules/spatial-common（Geometry/标定/overlay/stereo/audio）并让measure/tracing/wordspace接入、补anchors与mesh-scan示例和Android CI；BOARD专项+开PR｜Claude+Haiku文档+Codex模块/CI+编排协调合并
M14 素材管线产品化+CC0接入+专业icon｜partial（2.6GB素材池无INDEX未被消费、icon未定稿、无Blender源、已购组件未用）｜Claude/Haiku建素材库INDEX/manifest与asset-import流水线（许可校验/LOD/压缩/台账）；首批把Kenney/Quaternius CC0接入Neon与魔法游戏并出前后对比；Blender源+烘焙脚本入库；GazeDrop等icon终稿导出全密度；实际安装使用affectui与PICO插件；W6视觉评审落盘｜Claude+Haiku治理/导入/icon+Codex集成+用户授权确认与终选
M15 比赛/上架/账号/COI/变现作战包｜not_done（无账号认证/报名/签名包/隐私材料/COI确认，距12-19截止约15天）｜Claude产SpaceProgram倒排作战包、隐私政策/分级/软著模板、签名CI方案与交件清单；Codex出release签名/版本对齐/soak；用户本人完成COI、开发者实名、赛道确认与报名提交；COI未过改非奖开源展示；变现先落开源+good case路径｜Claude备料+Codex签名/压测+用户本人合规与报名
```

---

*本文件由游戏与商店复刻主题核查 Workflow 生成，所有结论带 2026-12-04 凌晨核查时间与可复跑证据路径；后续补做完成后请在 M 项追加关闭证据（commit/PR/APK SHA/录屏路径/评审报告）并同步 `../BOARD.md` 与 `docs/LEDGER.md`（M16）。文件内容已按公开仓库边界脱敏：无设备序列号、私网地址、凭据、订阅配置与个人信息。*

