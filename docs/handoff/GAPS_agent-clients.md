# 未完成与待补做清单 · Agent 客户端（Persona / Buffin / OpenLark）

> 文档性质：Workflow 缺口核查汇总（handoff），主题为三个 PICO 空间客户端——Persona（`nwverse/persona#21972`）、Buffin 空间端（`buffin-ai/buffin#569`）、OpenLark 空间端（`nwverse/open-lark#4304`）——的自动发现并接入本机 Claude Code / Codex / Antigravity 会话、免手动配对与已有 Mac 部署自动接入、与 Web 端/主分支能力 1:1 对齐、真实鉴权与真实数据、复用项目自带 icon、简洁符合直觉的眼手交互、Buffin 评审文档问题整改、PR 质量与安全泄露收口。
> 日期：2026-12-04（CST）。证据窗口：本轮工作流 journal 事件 03:35–04:40 CST；核查代理取证集中在 03:36–04:20，怀疑论对抗复核最晚到 04:27。
> 证据基础：工作流 `wf_bed5e060-524` 的 `journal.jsonl`（125 行）与 70 余个代理转录。流程为：提取（2 个提取代理，1 个网关失败、1 个成功产出 50 条需求）→ 合并（1 个合并代理产出 50 条带 `req/refs/acceptance` 的需求清单）→ 核查（50 个核查代理与 50 条需求按任务提示词逐字精确对应；35 份结构化结果：27 `partial`、8 `done_weak`；15 个核查代理因本机推理网关 502 upstream unavailable / ECONNRESET 中断、无结构化结论）→ 怀疑论对抗复核（8 个 refute 代理对 8 条 `done_weak` 逐条反驳，全部返回 `upheld/counter`：7 条完成声明未获维持、1 条获独立复证维持）→ 写入代理因输出流截断失败，本文件由后续接管步骤依据同一 journal 与结构化数据补写。整理后的机器可读数据在仓库外 `/tmp/claude-takeover/gaps_agent_clients.json`（50 条全字段）。
> 核查全程只读：仓库文件与 git、`gh` 只读 API、`olk`/MCP 只读调用、`adb` 只读查询（pm/dumpsys/sha256sum/settings/getprop）、解包 APK 到临时目录比对、ffmpeg/OCR 离线分析；未执行 install/uninstall/push/am start/input/screenrecord/settings put/reboot，未改任何仓库或设备状态。
> 隐私边界：本文为公开仓库内容，不含设备序列号（一律写作 `<HMD_SERIAL>` 或 `PB3110****`）、RFC1918/Tailscale 完整地址（写作 `192.168.31.x` 等掩码形式；回环 `127.0.0.1` 为公开常识）、WiFi SSID/密码、订阅/节点信息、凭据/Token/Cookie/私钥、个人姓名与真实会话内容、公司内部主机名与内部文档原文。本机路径一律写作 `~/Developer/Personal/...` 或仓库相对路径；公开仓库名、公开 PR 编号、公开 commit SHA、机型代号（B3110 / swan）与公开版本号属可公开事实。所有泄露证据只描述缺陷类型与位置，不复述敏感内容。
> 关联产物（同目录或同仓）：`reviews/`（8 份 PR 四视角合并评审与 `README.md` 跨 PR 归纳，本轮核查后由并行评审工作流落盘，含本清单之外新发现的阻断项）、`OPENLARK_PARITY_MATRIX.md`（OpenLark 对齐矩阵）、`AGENT_KILLER_LOOP_AUDIT.md`（Agent 杀手闭环九环节审计）、`BUFFIN_PROTOCOL_DUAL_TRACK.md`（Buffin protocol 7/32 双轨设计）、`VISUAL_REVIEW.md`（94 组媒体视觉评分）、`GAPS_kit-cli-docs.md`（Kit/CLI/MCP 分册）、`GAPS_own-apps.md`（GazeDrop/HoloVoice/NetSight/Neon 等自研应用分册）、`GAPS_connectivity.md`（连接/网络/真机物理验收分册）、`MASTER_BACKLOG.md`（T01–T66）、`PROMPT_FULFILLMENT.md`、`SOURCES_FROM_TRACES.md`、`AGENT_LESSONS.md`、`CLAUDE_LANE_LESSONS.md`。

---

## 0. 统计与读法

### 0.1 首轮 50 项裁决总览

合并阶段共 50 条需求（编号 #1–#50，每条带出处编号 `AGY#` / `CODEX#` / `CLAUDE#` 与验收标准）。首轮核查 + 对抗复核后的归档桶：

| 归档桶 | 数量 | 需求编号 | 在本文件的去向 |
|---|---:|---|---|
| **未做 / 无核查结论**（核查代理网关失败，按"未做"进入补做；见第 4 节登记） | 15 | #1、#2、#5、#7、#10、#11、#12、#13、#15、#16、#17、#18、#20、#21、#24 | 补做 09、08、44、46、03、04、10、11、30、31、32、26、27、28、29 |
| **部分完成 partial**（核心实现真实，但验收闭环物/测试/真机证据/文档/门禁未齐） | 27 | #3、#4、#6、#9、#22、#23、#26、#29、#30、#31、#32、#33、#34、#35、#36、#37、#38、#39、#40、#41、#43、#44、#45、#46、#48、#49、#50 | 补做 42、43、45、48、35、34、33、36、05、22、21、16、14、17、23、24、19、20、18、25、15、38、39、40、37、49、41 |
| **声称完成被推翻**（自评 `done_weak`，怀疑论复核 `upheld=false`：代码底座可能为真，但明文验收缺口成立） | 7 | #8、#19、#25、#27、#28、#42、#47 | 补做 47、07、06、12、13、02、01 |
| **做了但不够好**（`done_weak` 经独立对抗复证核心验收 `upheld=true`，残留加固项） | 1 | #14 | 第 3 节 |
| 合计 | **50** | | 第 1 节 49 条必须补做 + 第 3 节 1 条加固 |

核查覆盖与网关缺失说明：

- 50 个核查代理与 50 条需求**一一对应**（从各代理任务提示词中的"需求："原文与合并清单逐字匹配，全部 `exact`；refute 代理同样按提示词中的需求原文映射到 8 条 `done_weak`），不存在按顺序猜测导致的对应关系不确定。
- 35 份核查结果返回 journal：27 份 `partial`、8 份 `done_weak`。
- **15 个核查代理未返回结构化结果**，转录末尾均为 `API Error: 502 upstream unavailable ... inference gateway` 或 `API Error: Connection dropped (ECONNRESET)`，即本机推理网关故障；对应需求即上表 15 个编号。这些代理多数已完成部分只读勘察（转录留存，例如 #10 已查到三类 Agent 模型与会话端点真实在线、#12 的 Persona 自动配对 dry-run 全绿、#17 已确认 NetSight 雷达不含哈基米/Antigravity 专属服务），但没有产出裁决，不能当作"已核查通过"。
- 网关错误中断计数：**因本机推理网关故障（502/ECONNRESET）中断的子代理共 16 个**——15 个核查代理（即上表 15 项需求，无结构化核查结果）加 1 个提取代理 `extract:agent-clients:1`（`extract:agent-clients:2` 重试成功，50 条清单完整，不影响需求覆盖）。另有写入阶段代理因输出流被截断、两次重试后失败（非网关原因），本文件即该写入步骤的接管产物。因此"16 个核查/提取运行因网关缺失"与"15 项需求没有核查结果"两个口径并存：前者是代理运行数，后者是需求覆盖数，缺失需求清单见上表与第 4.1 节。第 4 节给出重跑方案。
- 8 条 `done_weak` 全部进入独立 refute：#8、#19、#25、#27、#28、#42、#47 的完成声明被推翻（`upheld=false`），#14 的状态机修复经怀疑论者独立复跑 Playwright + 真实隔离 daemon 全场景后获维持（`upheld=true`）。

### 0.2 状态定义与裁决口径

- **未核查（网关缺失）**：核查代理死亡、无结构化结论。需求本身的真实完成度在本轮没有独立裁决；其中多条在其他需求的核查证据中有旁证（如 #10/#11 与 #32/#37 的证据互相覆盖），但仍需按第 4 节重跑正式核查后再定桶；在补做排期中按"未做"对待，优先重跑。
- **partial**：核查代理确认核心代码/能力真实存在（多数经逐行读码、测试复跑、`gh`/`adb` 只读复核），但验收标准要求的闭环物缺失：对齐矩阵/台账/文档、仓库内回归测试与 CI 门禁、当前 head 的真机前台证据与录屏、PR 评审闭环与合并、用户佩戴签收等。
- **被推翻的 done**：原自评 `done_weak` 的事实部分往往经怀疑论者独立复核为真（代码修复真实、已进 PR head、部分已装机），但验收明文要求的关键证据链或门禁不成立（如缺仓库内 E2E 测试、缺干净构建真机证据、媒体仍在公开泄露、安全测试未进 CI）。本清单保留"复现属实的部分"，补做时不返工真底座，只补缺口。
- **做了但不够好**：对抗复核维持核心结论，仅有非阻塞加固项。
- 排序原则：先安全/隐私泄露（仍在线、可匿名访问）与 P0 核心承诺（三类 Agent 自动发现/真实交互），再三条主线的连接/数据/写操作正确性与 Buffin PR#569 合并闭环，再三客户端各自的对齐/鉴权/空间体验与真机验收，最后是机制/文档/台账类。每条给出：出处编号、已核实证据、缺口、补做方案、建议执行者。

### 0.3 需求 → 裁决 → 补做编号映射总表

| 需求 # | 补做编号 | 需求主题 | 首轮裁决 | 核查结果（journal 行） | 怀疑论复核 |
|---:|---:|---|---|---|---|
| 1 | 补做 09 | 三客户端生产级整体水准 | 未核查·网关缺失 | 无结构化结果（L37 failed，网关 502/断连） | — |
| 2 | 补做 08 | 原生安装包并装真机 | 未核查·网关缺失 | 无结构化结果（L31 failed，网关 502/断连） | — |
| 3 | 补做 42 | 三线并行看板与台账 | 部分完成 | L59 `partial` | — |
| 4 | 补做 43 | 自主一条龙交付与窗口约定 | 部分完成 | L53 `partial` | — |
| 5 | 补做 44 | 眼手输入第一范式 | 未核查·网关缺失 | 无结构化结果（L27 failed，网关 502/断连） | — |
| 6 | 补做 45 | liquid glass 视觉统一 | 部分完成 | L61 `partial` | — |
| 7 | 补做 46 | 组件库/素材/Blender | 未核查·网关缺失 | 无结构化结果（L41 failed，网关 502/断连） | — |
| 8 | 补做 47 | 复用各仓官方 icon | 声称完成被推翻 | L89 `done_weak` | L118 upheld=false |
| 9 | 补做 48 | i18n/动画/细节完整度 | 部分完成 | L63 `partial` | — |
| 10 | 补做 03 | 自动发现三类 Agent 会话 | 未核查·网关缺失 | 无结构化结果（L51 failed，网关 502/断连） | — |
| 11 | 补做 04 | 与真实 Agent 会话交互 | 未核查·网关缺失 | 无结构化结果（L29 failed，网关 502/断连） | — |
| 12 | 补做 10 | 免手动配对接入已有部署 | 未核查·网关缺失 | 无结构化结果（L49 failed，网关 502/断连） | — |
| 13 | 补做 11 | 配对加密与身份核验 | 未核查·网关缺失 | 无结构化结果（L25 failed，网关 502/断连） | — |
| 14 | 第 3 节 | 连接状态机与禁 Demo 回退 | 做了但弱·复核维持 | L65 `done_weak` | L114 upheld=true |
| 15 | 补做 30 | 多窗口继承同一连接 | 未核查·网关缺失 | 无结构化结果（L35 failed，网关 502/断连） | — |
| 16 | 补做 31 | 有线无线链路对齐 | 未核查·网关缺失 | 无结构化结果（L23 failed，网关 502/断连） | — |
| 17 | 补做 32 | 本地网络发现列表 | 未核查·网关缺失 | 无结构化结果（L33 failed，网关 502/断连） | — |
| 18 | 补做 26 | 实时订阅按需加载 | 未核查·网关缺失 | 无结构化结果（L39 failed，网关 502/断连） | — |
| 19 | 补做 07 | 子资源任务作用域隔离 | 声称完成被推翻 | L71 `done_weak` | L110 upheld=false |
| 20 | 补做 27 | 写操作结果真实一致 | 未核查·网关缺失 | 无结构化结果（L43 failed，网关 502/断连） | — |
| 21 | 补做 28 | 审批语义与共享契约 | 未核查·网关缺失 | 无结构化结果（L45 failed，网关 502/断连） | — |
| 22 | 补做 35 | 语音只开确认卡 | 部分完成 | L69 `partial` | — |
| 23 | 补做 34 | xterm 共享终端 | 部分完成 | L55 `partial` | — |
| 24 | 补做 29 | 面板/动作注册一次架构 | 未核查·网关缺失 | 无结构化结果（L47 failed，网关 502/断连） | — |
| 25 | 补做 06 | 原生壳安全边界 | 声称完成被推翻 | L57 `done_weak` | L111 upheld=false |
| 26 | 补做 33 | 真实栈测试体系 | 部分完成 | L85 `partial` | — |
| 27 | 补做 12 | 构建与仓库卫生 | 声称完成被推翻 | L87 `done_weak` | L113 upheld=false |
| 28 | 补做 13 | 3D 拓扑/USB 按钮真实数据 | 声称完成被推翻 | L77 `done_weak` | L115 upheld=false |
| 29 | 补做 36 | 文档注释 PR 诚实 | 部分完成 | L75 `partial` | — |
| 30 | 补做 05 | Buffin PR#569 合并闭环 | 部分完成 | L93 `partial` | — |
| 31 | 补做 22 | Persona 以 Web 为基线改造 | 部分完成 | L67 `partial` | — |
| 32 | 补做 21 | Persona 对齐真实部署栈 | 部分完成 | L73 `partial` | — |
| 33 | 补做 16 | Persona PR 演示质量 | 部分完成 | L81 `partial` | — |
| 34 | 补做 14 | Persona 真机窗口 E2E | 部分完成 | L83 `partial` | — |
| 35 | 补做 17 | OpenLark 六大面 1:1 | 部分完成 | L79 `partial` | — |
| 36 | 补做 23 | OpenLark 全核心域 | 部分完成 | L91 `partial` | — |
| 37 | 补做 24 | OpenLark 能力暴露给 Agent | 部分完成 | L95 `partial` | — |
| 38 | 补做 19 | OpenLark 真实鉴权注入 | 部分完成 | L105 `partial` | — |
| 39 | 补做 20 | OpenLark 官方登录与多账号 | 部分完成 | L101 `partial` | — |
| 40 | 补做 18 | OpenLark 禁模拟数据 | 部分完成 | L99 `partial` | — |
| 41 | 补做 25 | OpenLark XR 差异化交互 | 部分完成 | L97 `partial` | — |
| 42 | 补做 02 | Lark 回扫只读与公开边界 | 声称完成被推翻 | L116 `done_weak` | L121 upheld=false |
| 43 | 补做 15 | 三客户端真机视觉验收 | 部分完成 | L104 `partial` | — |
| 44 | 补做 38 | PR 截图视频双语证据 | 部分完成 | L106 `partial` | — |
| 45 | 补做 39 | 多视角可重复评审机制 | 部分完成 | L107 `partial` | — |
| 46 | 补做 40 | 经验知识入库与 skills | 部分完成 | L103 `partial` | — |
| 47 | 补做 01 | 交付物敏感信息扫描 | 声称完成被推翻 | L119 `done_weak` | L122 upheld=false |
| 48 | 补做 37 | 真机性能稳定性 | 部分完成 | L109 `partial` | — |
| 49 | 补做 49 | PICO 原生技术形态 | 部分完成 | L108 `partial` | — |
| 50 | 补做 41 | 需求任务化与继续回扫 | 部分完成 | L112 `partial` | — |

### 0.4 执行者约定（来自各核查代理的 owner_hint 与本仓分工）

- **Codex 主会话（及它的并行泳道）**：三个上游 PR 分支与对应工作树的单一写入者——`buffin-ai/buffin#569`（集成树 `~/Developer/Personal/buffin-pico-v32-20261203`，head `4dad1a83`）、`nwverse/persona#21972`（`~/Developer/Personal/persona-spacepro-integration`，head `e8c195298`）、`nwverse/open-lark#4304`（`~/open-lark` 特性分支，head `483a1ea5`；注意 `~/Developer/open-lark` 是运行中主线服务克隆，禁碰其 dist/data/PG 与常驻进程），以及头显安装队列、QA 证据目录和设备操作通道。代码修复、推 head、PR 正文更新、合并前收口归它。
- **Claude 泳道（本 worktree `pico-space-pro-kit-claude`，分支 `claude/takeover-board`）**：以新文件、独立 worktree/分支、docs-only 或独立 PR 交付不与 Codex 同写主树的部分：对齐矩阵、需求台账、评审报告、SOP/模板/脚本、i18n 与审计门禁、rebase 补丁准备、Haiku 大扇出的核查/起草。推送、开 PR、发 GitHub 评论、resolve 线程、合并、设备写操作、外发消息均需用户当次授权。
- **用户本人**：约头显时间窗口（多需求可合并为一次 45–60 分钟佩戴验收）、真实账号授权（OpenLark cookie 注入或飞书扫码、发送测试消息）、PR 合并/发布/对外演示与合规决定（含公开仓库截图隐私处置）。
- **模型扇出**：按用户既定偏好，台账/矩阵/逐场景核查/媒体 OCR 等大扇出以 Haiku 为主（并发 8–16，遇网关 502/ECONNRESET 指数退避并从 journal 续跑），事实与隐私复核用 Sonnet，关键安全裁决用 opus。本轮 15 个核查代理正是在高并发网关故障中丢失，重跑应降并发、分批并把结构化结果实时落盘。

---

## 1. 必须补做（补做 01–49，按对用户的重要性排序）

> 每条格式：出处编号 → 已核实证据 → 缺口 → 补做方案 → 建议执行者。状态标签：【推翻】= done_weak 被 refute 推翻；【部分】= partial；【未核查】= 网关失败无结论（按未做处理，需先重跑核查）。

### 补做 01 · 需求 #47 交付物敏感信息扫描与媒体泄露止血 【推翻】

- **出处编号**：AGY#82、CODEX#1；核查结果 journal L119（verify `adb4befb`，`done_weak`）；怀疑论复核 L122（refute `a8ca833e`，`upheld=false`）。
- **证据（已核实）**：文本层扫描门禁真实存在且在 CI 实跑：本仓 `scripts/zero-leak-audit.sh` 五条模式（序列号、Tailscale CGNAT、RFC1918、Token 前缀、私钥/SSH 公钥），本文件落盘前后复跑均 `Zero-leak audit passed.`（RC=0）；GazeDrop 仓有 `zero-leak-audit.py`（CI 日志 `AUDIT CLEAN: 193 files scanned`）；HoloVoice 仓 `make audit` 额外禁内部域名；多个 PR 的 Zero-Leak 检查为绿灯。但怀疑论者用 ffmpeg 拆帧 + 本地 Vision OCR + 逐帧目视独立复核发现：NetSight 已合并 main、已打 tag 并作为 README 首图的动画 WebP（`docs/media/preview.webp`，51 帧），其**首帧/海报帧是未脱敏原始捕获**，含真实人名的局域网设备标签与家庭网段线索，第 2 帧起才是打码版；匿名 API 确认线上 blob 与 origin/main 一致、tag 树含同一 blob、最新 release 无清理版本；引入提交自称 privacy-scrubbed 但对首帧不成立；`Boulea7/netsight-mr#1` 树基于 main 也含该文件，而其 "Zero-Leak Audit" 绿灯恰好扫过泄露文件——现有扫描器只查文本、不 OCR 像素。同类家庭网络信息残留还出现在多个已交付媒体中。原核查报告点名的 `paired-computer-opaque.webp` 经复核是干净的配对对话框，指认位置错误但缺陷方向属实且暴露面更大。
- **缺口**：媒体像素/视频帧维度无 OCR 与帧级门禁；已进入 main/tag/README/release 的泄露帧仍在线可匿名访问（GitHub 渲染首帧、OCR/爬虫可见）；历史 blob 不可变，删树不等于消除；媒体普查未覆盖全部 7 个 PR 与 Release 资产。
- **补做方案**：①立即止血（外部写需用户授权）：NetSight 仓替换 `preview.webp` 为全帧脱敏/重录版本，README 改用脱敏海报帧；处理含泄露 blob 的 tag/release（重打或新发 release 并说明），评估 GitHub 历史 blob 的清理途径；②对全部已交付媒体（各 PR 内嵌图、`docs/media`、Release 视频、QA 精选集）做拆帧+OCR+目视普查，产出脱敏清单；③在 kit `scripts/` 新增 `media-leak-scan`（图片 OCR、动画 WebP/GIF/视频首帧与关键帧抽取、EXIF/元数据、人名/网段模式），接入 CI 与 `zero-leak-audit` 同层；④建立媒体入库 contact sheet + OCR 报告 + 来源标签（真机/合成/桌面）模板；⑤与补做 02 的 Persona 截图泄漏同批处置。
- **建议执行者**：NetSight 仓替换/提交/tag 处置归 Codex（该仓主写者、持有发布通道），强制推送/改 tag/Release 等外部写须用户明确授权；Claude 泳道立即在独立分支编写媒体扫描脚本并跑全量普查、产出清单（不碰 Codex 主树）；历史清理与对外说明由用户决定。

### 补做 02 · 需求 #42 Lark 回扫只读边界与公开仓库材料红线 【推翻】

- **出处编号**：CLAUDE#2、CODEX#26；核查 L116（verify `a5c38b34`，`done_weak`）；refute L121（`ab20847e`，`upheld=false`）。
- **证据（已核实）**：采集侧只读链扎实：回扫脚本仅调用 `olk im search/message` 等读命令，抓取日志 `FETCH_DONE total=58 ok=58 fail=0`；OpenLark 服务访问日志统计显示回扫窗口内非 GET 请求只有 search/context/harvest/read 类；回扫产物存于私有不入库目录并做【公】/【私】分级。但对抗复核发现决定性反例：公开仓 `nwverse/persona#21972`（PUBLIC、OPEN、CONFLICTING、0 评论）PR 正文以内嵌图片引用不可变提交中的两张 workspace 截图，匿名拉取图片 URL 返回 HTTP 200；导出目视确认含真实账户状态（Token 用量数字与全年热力图、真实个人会话标题、模型选择器、Agents 角标计数）；图片虽在后续提交移出源码树，但永久留在公开 git 历史且 PR body 链接仍可访问；PR body 却书面声称截图取自公开演示 Hub 且 "No session content or identifiers appear"，与目视事实直接矛盾；私有安全台账早已登记该泄漏并要求合并宣传前换脱敏 Hub，预案未执行。需求出处的裁决规则明文：裁决前默认只把可公开的通用工程经验写进开源仓库，不搬运原文、截图和链接。
- **缺口**：公开 PR 媒体中的真实账户数据泄漏未处置；PR 内虚假验收声明未更正；"进个人公开仓库的只有可公开通用经验"这一验收被违反；隐私闸门未覆盖 PR 内嵌图片与 git 历史传播面。
- **补做方案**：①立即编辑 Persona#21972 PR body，撤下/替换两张泄漏图为脱敏演示 Hub 截图或占位，并发表评论如实说明、更正"No identifiers"表述（需用户授权 GitHub 写）；②用脱敏 Hub 重新生成全套截图与交互视频（与补做 14/16 同一头显窗口）；③历史 blob 按补做 01 的媒体门禁与清理流程处理；④把"PR 媒体隐私检查 + OCR 报告"写入所有 PR 模板与 CI；⑤本 kit 公开文档（含本文件）只保留通用经验与公开 PR 事实，不转录 Lark 原文/人名/链接。
- **建议执行者**：Persona PR 与 body 归 Codex（#21972  owner），PR 编辑/图片替换经用户授权；Claude 起草脱敏截图清单、更正文案与媒体门禁；用户决定历史清理与合规口径（涉及本人所在企业租户数据）。

### 补做 03 · 需求 #10 自动发现本机 Claude Code / Codex / Antigravity 三类会话 【未核查】

- **出处编号**：AGY#72、AGY#76、CODEX#21、CLAUDE#1；核查代理 `aa797387502fea19f` 在 L51 标记 failed（网关 502/断连），无结构化结果；其转录末段已确认三类 Agent 的模型端点真实在线（"Models are real and live for all three"），正准备查询 sessions/history 端点。
- **证据（旁证交叉）**：#32 核查（L73）实测本机 Persona 部署栈在跑：Hub 0.9.1（回环 18660/18662，健康特性含 sessions/terminal_stream/screen_dialog）、persona-manager、personad node、herdr 0.9.5；桌面 Chromium 经 HubWebGateway 连真实 Hub 时，两条真实 Claude/Codex 会话的 cwd 与磁盘/git 精确匹配。#37 核查（L95）实测 OpenLark 主线 Agent 通道 live、`olk` 0.3.0 与 23 个 MCP 工具可用。但三个 PICO 客户端在头显端"自动发现三类 Agent 及其会话、模型、工作文件夹，无需手动添加或填写凭据"没有正式裁决；Antigravity 在全部核查中无任何实测（#37 明确三家 Agent 中仅 Claude Code 与 Codex 的通用只读通道确认可用，XR 空间通道三家都未接通）。
- **缺口**：15 项网关缺失核查之一；头显端发现链路（服务探测 → Hub/daemon/CLI 枚举 → 会话/模型/cwd 列表 → 免凭据）缺代码锚点汇总与真机只读实测；Antigravity 适配器与实测为零；无线链路发现未验（关联补做 31/32）。
- **补做方案**：①用降并发 Haiku workflow 重跑该核查（结构化结果即时落盘、失败可续），按三客户端分别给出发现链路文件:行与只读实测；②实现统一发现契约：Mac 侧复用各主仓现成通道（Persona hub/manager/node/herdr、Buffin daemon、OpenLark agent API），头显侧经已配对隧道或本地网络枚举，自动汇总三类 Agent 的会话索引、模型与工作目录，不要求手填凭据；③补 Antigravity 本机会话/配置适配器并各做一次真实发现；④在合并的头显窗口对三客户端发现列表截图录屏。
- **建议执行者**：重跑核查与发现契约/适配器补丁由 Claude 泳道（独立 worktree + Haiku 扇出）；各客户端仓内实现归对应 Codex 泳道（Persona #21972、Buffin #569、OpenLark #4304）；Antigravity 实测与头显窗口需用户环境与授权。

### 补做 04 · 需求 #11 进入空间端直接与本机真实 Agent 交互（会话/实时输出/发消息/工具与审批事件） 【未核查】

- **出处编号**：AGY#76、AGY#72、CODEX#21；核查代理 `ab4047c4587686c47` 在 L29 failed（网关错误），仅完成意图台账读取。验收明文：一个 Agent 都发现不到属于不可接受的 P0。
- **证据（旁证交叉）**：#14 对抗复核（L114 `upheld=true`）已在 Buffin 侧用 Playwright + 真实隔离 daemon + 只读 SQLite 完整证明连接失败闸门、写守卫、审批语义与重连恢复；#34（L83）记录 Persona 旧原生包 `23b17a80` 曾在真机完成受控标记会话双向收发（独立 assistant 回复标记 PICO-P91）与双宿主确认，但新 Web 包 `2f1614dc` 从未前台启动；#32 证明 Persona 新架构的流式/终端 WS 代码在桌面浏览器+真实 Hub 下验证过，头显包未验；OpenLark Mac 侧 Agent 通道 live 但头显空间总线/隧道未通（#37）。
- **缺口**：当前 head 三个客户端在头显上的真实会话交互端到端无正式核查；实时输出订阅、工具事件、审批事件在 Persona/OpenLark 空间端未实测；三 runtime 各至少一次的要求（T10）未完成。
- **补做方案**：与补做 03 同窗口执行：每客户端选一条带唯一标记的真实受控会话，从头显发首问 → 验证流式渲染 → 触发工具/审批事件 → 审批卡操作（Buffin 以已存在的 `recovery.cjs` 为基础沉淀回归）→ Mac 侧用 Hub API 与 `~/.claude`、`~/.codex` 原生记录双端核对同一会话推进；Claude/Codex/Antigravity 各 ≥1 次；产物为脱敏录屏 + JSON 回执入各仓 `docs/device-evidence/`；发现 P0 立即修并复审。
- **建议执行者**：用户给 15–30 分钟佩戴窗口；Codex 主导各仓设备执行（上下文与队列最全）；Claude 负责可重复 E2E 脚本、报告 schema 与独立复核。

### 补做 05 · 需求 #30 Buffin PR #569 返工形成可合并闭环 【部分】

- **出处编号**：CODEX#7（飞书评审 11 阻塞 + 11 应修 + 8 复用）、AGY#72、CLAUDE#1；核查 L93（`a8fdcad2`，`partial`，10 条缺口）；同目录 `reviews/buffin-569.md` 为并行四视角合并评审。
- **证据（已核实）**：PR `buffin-ai/buffin#569` OPEN/MERGEABLE/CLEAN，head `4dad1a83` 与集成树 `~/Developer/Personal/buffin-pico-v32-20261203` 一致且工作树干净；CI run `47187081621` 全部检查（Tests shard1-4、Browser shard1-2、Integration、Lint、Static、Merge gate 等 15 项）success；但 GitHub reviews/comments 全为 0，评审文档停在旧 head `369a88cc6`，无针对新 head 的逐条复审；最新 p32 APK `e342cafedc4a` 未装机，设备标准轨是 p7 私人包 `fea22806`（源 `f4b38ee3`），qa32 轨道仍是旧包；Windows workflow 在该分支零运行且 main 周计划失败（issue #486 仍 OPEN）；全部 workflow 无 Gradle/Android 作业；常驻 Mac daemon 为 protocol 7（自报 `93ec8932`）而 PR 主线 `build.gradle.kts` 硬校验 PROTOCOL_VERSION=32，双轨 mismatch 未收敛（`BUFFIN_PROTOCOL_DUAL_TRACK.md` 已有 min/max 协商设计未实现）。`reviews/buffin-569.md` 另确认 2 个阻断：Z1 `buffin://pair` 深链与导出 Intent 无确认即静默配对；Z2 网络安全配置全局禁明文致 LAN/Tailscale `ws://` 在真机必被 OkHttp 拒绝。
- **缺口**：新 head 的 30 场景独立实跑复审；头显前台真机签收（p7 日用轨 + p32 隔离轨）；Windows 套件重跑；Android CI 与覆盖率；协议双轨决策/实现；Z1/Z2 修复；PR 评审回复与合并。
- **补做方案**：①Claude 新开 Workflow（Haiku 逐项执行 + Sonnet 复核），按评审原方法起隔离 daemon（独立 home/端口）+ 真实 SQLite/git + Playwright 驱动生产 bundle 重放 B1–B10 与 SP-2/SP-1，产出 `docs/handoff/reviews/PR569-rereview-4dad1a83.md` 逐条已修/部分/未修；②Codex 修 Z1（配对确认卡展示 daemon 名、脱敏主机、SPKI 指纹，用户确认后才配对）、Z2（NSC 按域放行或改 TLS）、加 Android CI job 与写路径覆盖率报告、把全栈 E2E 固化进仓库；③用户窗口完成真机签收与 Windows workflow 派发（先 triage issue #486）；④实现协议 min/max 协商或明确 p7/p32 发布口径；⑤复审与真机通过后由用户决定合并，任何代理不自行 merge。
- **建议执行者**：独立复审/报告归 Claude 泳道；代码、CI、PR 分支归 Codex（单一写入者）；设备窗口与合并决定归用户；GitHub 写操作需授权。

### 补做 06 · 需求 #25 原生壳安全边界收紧 【推翻】

- **出处编号**：CODEX#7（阻塞#10）、AGY#72；核查 L57（`a6ff3650`，`done_weak`）；refute L111（`a534f38d`，`upheld=false`）。
- **证据（已核实）**：怀疑论者逐行复核确认边界代码真实：`BuffinSpatialWebView.kt` 已废弃 `addJavascriptInterface`，改用 `WebViewCompat.addWebMessageListener` 且对 mainFrame/sourceOrigin/入口 URL/TYPE_STRING 四重校验并需 challenge；`SpatialWebPolicy.kt` 白名单（主帧仅精确入口、子资源仅固定 assets 段、拒路径穿越、非 GET DENIED、loopback 仅 `/health` 且无 userInfo/query/fragment）；CSP `default-src 'none'` 等并注入文档响应；`allowFileAccess/allowContentAccess=false`；全仓 Kotlin/Java grep 无 `addJavascriptInterface`；代码已在 PR head 与在机包。但验收四条中的动态安全测试（加载外部页面/iframe 时桥不存在或被同源拒绝、非 loopback 明文被拒、桥方法白名单与参数校验）没有任何自动化测试；安全测试不进 CI（CI 无 Android 作业）；PR 零评审未合并。
- **缺口**：安全边界只有静态实现与人工读码证据，缺可重复的动态/单元测试与 CI 门禁；独立安全复审未签字；与 `reviews/buffin-569.md` 的 Z1/Z2 同属信任边界收口。
- **补做方案**：①新增 `SpatialWebPolicyTest` 与桥通道测试：外部 origin/iframe/子帧导航拦截、DENIED 回 403、loopback 非 health 拒绝、`..` 穿越拒绝、桥 10 命令封闭 when 与参数类型收窄、非可信 origin 消息丢弃、challenge 失败 detach；②把 `:app:testDebugUnitTest`、lintDebug 接入 GitHub Actions（JDK21 + Android SDK）；③Claude 独立安全评审对照 Z1/Z2 出签字报告；④随补做 05 一并闭环后再谈合并。
- **建议执行者**：测试与 CI 补丁由 Claude 在独立 worktree 起草、交 Codex 合入 #569（或授权 Codex 直接实现）；安全复审归 Claude/Sonnet；合并归用户。

### 补做 07 · 需求 #19 子资源严格限定当前任务/会话作用域 【推翻】

- **出处编号**：CODEX#7（阻塞#2）；核查 L71（`af7dbcc3`，`done_weak`）；refute L110（`aa096ea9`，`upheld=false`）。
- **证据（已核实）**：refute 独立逐行复核确认修复真实且在 PR head：`use-workbench.ts` 的 `resolveActiveEntities` 对 session/worktree/terminal 全部按 `taskId===activeTask.id` 严格过滤；`selectedTaskId` 存在时绝不取全局首任务（`tasks[0]` 兜底仅用于无选择坐标的首启/分离窗路由）；`selectTask` 切任务重置并广播；提交/审批/终端/worktree 写操作均有 active 作用域双校验；`TerminalPaneView` 以 `key=taskId` 切任务关旧连接；Session/Diff 各空态齐备；目标测试 19/19 通过，CI 全绿。但验收硬性要求的"Playwright + 真实 daemon 的作用域隔离回归测试"在 PR head 仓库内不存在（唯一 spatial browser 测试用 In-memory wire peer，WebSocket 对端是假的）；SP-2/SP-1 五面板完整复现（选中无会话任务时标题/Session/Diff/Terminal/审批目标全部属于当前任务且一致）没有在修复头或实机最新包留证。
- **缺口**：全栈作用域回归未固化进仓库与 CI；五面板串台场景缺当前 head 的真机/生产 bundle 复现证据；PR 无评审记录说明阻塞#2 处置。
- **补做方案**：①新增 `apps/spatial/tests/scope-isolation.e2e.ts`：Playwright 驱动 APK 解出的生产 bundle + 隔离真实 daemon + 真实 SQLite/git，构造 SP-1（有会话/审批/终端）与 SP-2（无会话）两任务，断言选中 SP-2 时五面板目标一致且为空态、写入口禁用、失败期 44 表零越界写入、切回 SP-1 数据恢复；纳入 CI browser/integration tier；②用户窗口在最新包复跑并录屏；③在 PR 评审回复中逐条对应阻塞#2。
- **建议执行者**：Claude 在基于 `4dad1a83` 的独立 worktree 写测试与脚本；Codex 合入并跟进 CI；真机复跑由授权 QA worker 在用户窗口执行。

### 补做 08 · 需求 #2 三个客户端产出 PICO Space Pro 原生安装包并安装到真机 【未核查】

- **出处编号**：AGY#56、AGY#60、AGY#66、AGY#80、CODEX#25、CODEX#26；核查代理 `a8b23e3143789a450` 在 L31 failed（网关错误），转录末段正在全局搜索 12-03/04 录屏与各仓真机验收文档。
- **证据（旁证交叉）**：核查时点头显在线（同一台 B3110，USB/回环/局域网三 transport），已装七个日用包并在 03:46–03:57 后台原位升级、经只读 sha256 与安装回执对账：Persona `com.example.persona.spacepro` 设备 base.apk `2f1614dc…` 与 PR#21972 冻结 debug 包逐字节一致（lastUpdate 03:47）；Buffin `dev.buffin.spatial` `fea22806…`（p7 私人包，源 `f4b38ee3`，03:57）与 qa32 轨道并存；OpenLark `com.nwverse.openlark.spacepro` `f77b4b20…` 与 PR#4304 head debug 包一致。但三客户端"最新可安装包 → 安装到 Space Pro → 真机冷启动、凝视捏合导航、核心页面与写操作实测 → 录屏 → 构建命令/包路径/安装步骤入仓库文档"的完整验收没有单一核查结论；Buffin 最新 p32 包 `e342cafedc4a` 未装机；多个 PR head 在装机后又有小提交；Android 模拟器因缺 PICO 系统类（`NoClassDefFoundError: ISpaceWindowAttributes`）启动失败、不得算作验收的口径在各 QA 记录中被遵守，但缺统一验收台账。
- **缺口**：15 项缺失核查之一；当前版本三客户端安装+冷启+核心旅程+录屏证据分散且多为 install-only 哈希回执；kit 侧缺三客户端统一构建/安装 runbook 与包 SHA 对账门禁。
- **补做方案**：①重跑 #2 核查，产出三客户端 包名/PR head/设备包 SHA/lastUpdate/前台验收状态矩阵；②在合并的用户窗口（补做 14/15）完成三客户端冷启动与核心旅程录屏；③在 kit 新增三客户端构建安装专章（构建命令、JDK21/Android SDK/Bun 前置、`build:spatial`、APK 路径、多 transport 安装与回滚包、模拟器不可替代声明）；④推动三个上游 PR 补 Android CI 产出可下载 APK（见补做 05/19/20）。
- **建议执行者**：矩阵与 runbook 归 Claude；构建/装机/录屏归 Codex 与授权 QA worker（用户窗口）；核查重跑归 Claude Haiku workflow。

### 补做 09 · 需求 #1 三个客户端达到生产级、可日常使用的 100 分产品 【未核查】

- **出处编号**：AGY#63、AGY#71、AGY#75、CODEX#1、CODEX#31、CODEX#33、CLAUDE#1、CLAUDE#3；核查代理 `a1ff3121af489455b` 在 L37 failed（网关 ECONNRESET；转录 414 行、20 段分析文本，已完成大量 PR/QA 产物勘察，末段在追查真机 QA 产物与隧道链路）。
- **证据（旁证交叉）**：本轮 35 份核查 + 8 份对抗复核 + `reviews/` 八份 PR 评审共同表明：三客户端均非玩具——Buffin#569 核心架构真实、CI 全绿、安全边界经独立逐行复核；Persona#21972 把生产 Web 整包接入 WebView 网关、168 个 JVM 测试、包已装机；OpenLark#4304 继承主分支 1395 路由/22 域能力、Mac 侧 Agent 通道 live。但没有任何一份结论能覆盖验收第一条的整体标准："用户在真机上分别完成三条完整核心旅程且全程真实数据；多视角评审无 P0/P1 遗留；用户本人试玩后不再用'玩具/太烂/没法展示'评价；PR 可直接对外演示"。当前三个 PR 全部 OPEN 未合并、零或极少人工评审、最新 head 真机前台旅程未完成、媒体证据以桌面/合成帧为主，且仍有两个公开媒体泄露（补做 01/02）与 reviews 中的 26 个阻断项（8 份报告合计）。
- **缺口**：伞式总验收缺失；15 项网关缺失核查中本项权重最高；缺少一次以"用户 100 分"为标尺的三客户端终验与 P0/P1 清零签字。
- **补做方案**：①先闭合补做 01–08 的 P0/安全/核心链路；②组织一次合并的用户佩戴验收窗口（45–60 分钟，三客户端各一条真实主旅程 + 眼手交互 + 录屏），用统一评分卡（功能完整度/真实数据/眼手 UX/视觉/性能/安全/媒体/PR 成熟度，0–100）由独立小 Agent 五视角打分 + 用户本人试玩反馈；③P0/P1 修复后复审并在本文件/`reviews/` 登记闭环；④达到"可对外演示"后再推进 PR 转 Ready/合并与演示素材发布。
- **建议执行者**：终验编排与评分 workflow 归 Claude 泳道（Haiku 扇出 + Sonnet 复核）；修复归各仓 Codex 泳道；佩戴试玩与最终验收签字归用户。

### 补做 10 · 需求 #12 免手动配对、自动接入已有 Mac 部署与 Hub 【未核查】

- **出处编号**：AGY#72、AGY#73；核查代理 `a75c80d2a096254d7` 在 L49 failed（网关 502；转录 289 行、12 段分析），其末段记录"Persona dry-run 全绿：Hub 健康、debug 应用可 run-as、两个回环端口待建；现在跑 Buffin 脚本 dry-run"。
- **证据（旁证交叉）**：Persona 侧 `scripts/spacepro-auto-pair.sh` 存在且 dry-run 通过（Hub 0.9.1 健康、配对信息可经 run-as 读取、Hub 仅 loopback 监听 18660/18662）；#32 核查发现核查时点 adb reverse 无 18660/18662 映射、Hub 中 PICO 设备 last_seen 停在前一日旧包、新包零流量，隧道不抗 adbd 重启/传输切换；Buffin 侧配对链已重写为原生 E2EE + Keystore 设备令牌（#14 refute 证实），但 `buffin://pair` 深链存在无确认静默配对阻断（reviews/buffin-569 Z1）；OpenLark 侧 `spacepro-provision-local.sh` 可建 reverse/forward 并经 stdin 注入会话，但隧道不持久、无保活（#35 G9）。仓库 skill 指引中"安装部署阶段即完成配对"的要求在三个客户端仓的 SKILL/docs 深浅不一。
- **缺口**：自动探测本机已有 Persona/Buffin/OpenLark 部署、daemon、配置并导入的完整链路无正式核查裁决；"免手动添加/填凭据"在头显当前包上未端到端验证；隧道重建/保活/跨 transport 切换无产品化；配对确认的安全 UX 有新阻断。
- **补做方案**：①重跑 #12 核查并产出三客户端"自动发现部署 → 静默/确认配对 → 隧道建立 → 健康校验"矩阵；②把 reverse/forward 重建做成 Mac 侧可重复命令 + LaunchAgent/看门狗（或 `spacepro persona/buffin/openlark tunnel` 子命令），加 `reverse --list` 校验与失败重试；③修 Z1 配对确认卡（展示 daemon 名/脱敏主机/SPKI 指纹）；④在各仓安装 skill 中写入部署阶段自动配对步骤与 dry-run；⑤用户窗口验证"全新头显状态下进入即自动接入"。
- **建议执行者**：核查重跑与隧道工具/skill 补丁归 Claude（独立 worktree）；三仓配对代码与 Z1 修复归 Codex；LaunchAgent 安装与设备配对写操作需用户授权。

### 补做 11 · 需求 #13 复用主仓配对加密通道、原生宿主身份核验、删除 Device Token 明文模式 【未核查】

- **出处编号**：CODEX#7（评审文档 ESoU 阻塞#9、复用指导#6）、AGY#72；核查代理 `aa29126aa488a4d47` 在 L25 failed（网关 502；转录 139 行），末段已拿到评审原文并定位阻塞#9 与复用表第 6 行。
- **证据（旁证交叉）**：#14 refute（L114）独立确认 Buffin 当前 ConnectionSheet 已无 token/Demo 模式、只剩配对链接替换；`BuffinLocalBridgeServer.kt` 常量时间校验 `device:<bridgeToken>` 后替换为 AndroidKeyStore 真实 deviceToken 走 E2EE 池；原生登记层确为验证成功后才替换 activeRecord；#25 refute 确认桥通道四重来源校验与 challenge；Persona 网关鉴权/凭据隔离经 reviews/persona-21972 评为"安全架构无 Blocker/Major，网关鉴权、凭据隔离、草稿加密抽查可靠"；OpenLark 侧 cookie 经 stdin 注入 + AndroidKeyStore/WebView 私有缓存即焚（#38），但头显 :3399 效果总线无每安装 token/Origin 校验（#37 G6、reviews/openlark-4304 B2）。
- **缺口**：本需求自身的正式核查缺失；"确认对端身份前不得发出长期凭据"在 OpenLark :3399 总线与各环回伴侣通道（HoloVoice CORS `*`+回环免 token、GazeDrop CORS 反射+token flag 被丢弃）存在系统性薄弱（reviews/README P2 归纳 7/8 PR 涉及）；Device Token 明文模式在 Buffin 已删但需在最终 head 复核无残留（含文档/测试/旧包）。
- **补做方案**：①重跑 #13 核查，逐仓核对配对/加密/身份核验链路与"无长期凭据先于身份确认"；②按 reviews 跨 PR 安全模式统一环回通道基线：每安装随机 token（KeyStore）+ Bearer、精确 Origin 白名单、WS Origin/Host 校验、CORS 不反射任意 Origin、头部上限与写超时；③修 `buffin://pair` 静默配对（补做 10）与 NSC 明文策略（补做 05）；④把环回安全基线写成 kit `docs/design/LOOPBACK_SECURITY_BASELINE.md` + spatial-lint 规则与测试夹具。
- **建议执行者**：安全基线文档/lint/独立安全复审归 Claude；各仓通道修复归对应 Codex 泳道（Buffin/OpenLark/HoloVoice/GazeDrop PR）；涉及设备/服务重启需用户授权。

### 补做 12 · 需求 #27 构建与仓库卫生（Gradle 守卫、官方 registry lockfile、配置收窄、CI 首跑） 【推翻】

- **出处编号**：CODEX#7（应修#9/#10/#11、总评）；核查 L87（`a0f9c208`，`done_weak`）；refute L113（`a2888a9c`，`upheld=false`）。
- **证据（已核实）**：refute 复核确认四项代码/卫生修复基本属实且质量可信：`build.gradle.kts` 的 `verifyReleaseSpatialWeb` 正则校验入口 JS 与 manifest 并挂入 release 链，用相同正则复跑 PASS；release APK（约 27.5MB）内含全部 11 个 web 文件且 index 哈希与校验记录一致，debug APK 与归档包逐字节相同；`bun.lock` 中镜像源命中 0、1306 个下载 URL 全为 `registry.npmjs.org`、钉 Bun 1.3.14 且 CI `--frozen-lockfile`；biome/eslint/.gitignore 的构建忽略已限定到 `apps/pico-apk`；CI run `47187081621` 全绿、PR 与 main 无冲突。但验收明确要求的"干净 clone 按文档一条命令构建出含完整 bundle 的 release APK 并真机验证"没有完成证据——声称证据用"谓词模拟 + 静态解包 + 旧构建真机记录"替代了该验收。
- **缺口**：缺干净环境（或 CI 全新 runner）一条命令 release 构建的留证；该 release 包未在真机安装验证（现有真机包是 debug/私人协议包）；Android 构建不在 GitHub CI；新用户构建路径耗时与前置未文档化（#29 G3）。
- **补做方案**：①在干净 clone（或 GitHub Actions Android job）按文档执行 `bun install --frozen-lockfile && bun run build:spatial && cd apps/pico-apk && ./gradlew clean :app:assembleRelease`，留存完整日志、APK SHA 与解包清单；②把该流程固化为 CI 的 Android/release job（含 web bundle 守卫）；③release APK 在用户窗口装机冷启验证（与补做 08/14 合并）；④在 `docs/user/pico-space-pro.md` 写明开发者构建路径、耗时预期与 nightly APK 下载位置。
- **建议执行者**：CI job 与构建文档补丁归 Claude 起草、Codex 合入 #569；干净构建复跑可由 Claude Haiku 在独立环境执行；真机 release 验证需用户窗口。

### 补做 13 · 需求 #28 原生 3D 拓扑与 APK 辅助按钮消费真实数据 【推翻】

- **出处编号**：CODEX#7（应修#1/#2/#8）；核查 L77（`a7b883a7`，`done_weak`）；refute L115（`a567a125`，`upheld=false`）。
- **证据（已核实）**：refute 独立只读复核确认旧 bug 属实且新链完整：旧 `SpatialSessionState.kt` 给 `USB :19514` 拼网页不读的 `?daemon=` 参数且旧测试断言该参数；现 head `resolveCockpitUrl` 只剩 pane/task/session/worktree/terminal，全仓无 `USB :19514` 字样；USB 交付链改为原生 `BuffinPicoChannel` + challenge + `BuffinLocalBridgeServer` 常量时间令牌替换 + E2EE 池；拓扑状态映射（changed/clean/statusUnknown）与 foreignObject 真实按钮、拖拽阈值修复在代码与在机包 DEX/JS 中均核实；在机包与 Downloads 归档 APK 逐字节一致。但三条验收的真机证据链在关键环节断裂：拓扑"真实数据+正确映射+点选"的 pass 证据来自 JSON/静态产物而非真机操作；SVG 回退节点凝视/鼠标点选跳转无当前包真机留证；USB 按钮经原生宿主交付地址凭据并进入 live 的端到端未在头显前台复现；3D 视图在真实 daemon 下的项目/worktree/状态正确性未做同口径复测。
- **缺口**：3D 拓扑与 USB 按钮缺真机端到端证据；节点命中/状态映射的修复只有代码与合成/静态证据；无回归测试锁定拓扑映射与 USB 交付链。
- **补做方案**：①补 `topology` 映射纯函数单测（staged/unstaged/untracked/conflicted → changed/clean/unknown，干净与有改动不颠倒）与 `SpatialSessionState` URL 构造测试（断言不再有 `?daemon=`）；②用户窗口在最新包执行：USB/配对按钮 → 原生交付 → live 连接 → 3D 拓扑显示真实项目/worktree/状态 → 凝视/手柄点节点跳转，录屏+脱敏 JSON；③把拓扑真机核对纳入补做 15 的统一走查脚本。
- **建议执行者**：测试归 Claude/Codex（Buffin 树归 Codex 写入，Claude 可出补丁）；真机走查由 Codex QA worker 在用户窗口执行；复核 Claude。

### 补做 14 · 需求 #34 Persona 新版在授权头显窗口完成真机安装与端到端会话验收 【部分】

- **出处编号**：CODEX#25（用户保留三屏推迟的最后一步）、AGY#66、AGY#80；核查 L83（`aee4af4e`，`partial`，7 条缺口）。
- **证据（已核实）**：PR#21972 最新包 `2f1614dc` 已于 03:47 后台原位安装到设备并经核查代理 `adb sha256sum` 独立读回与本地 APK/PR 冻结哈希三方一致，安装回执 sameSignatureVerified/deviceHashMatched=true、回滚包已归档；但 `pidof` 为空、前台是 Clash、无 12-04 Persona 录屏；新 Web 工作台的真机渲染、配对恢复、凝视/手柄、系统文件选择器、独立空间窗、真实 Claude/Codex 会话双向收发全部零前台证据；Antigravity runtime 完全未测；PR 仍 Draft、CONFLICTING（落后 main）、零 CI、0 评审，PR 正文 "awaits installation" 表述已过时；Hub 回环端口的 adb reverse 映射核查时缺失。
- **缺口**：授权窗口未获得（用户此前明确"我还在用，保留三屏"）；决定性的前台 E2E 与录屏缺失；PR 状态/CI/冲突未收口；通道保活缺失。
- **补做方案**：①编排层向用户申请 10–15 分钟专属窗口（可与 Buffin/OpenLark/手柄验收合并为一次佩戴窗口），明确不动三屏/代理/路由；②窗口前 Claude 备好只读预检脚本（Hub 进程、reverse 重建 dry-run、包哈希、回滚包）与可重复 E2E/录屏模板；③窗口内单一 QA worker：确认包哈希 → 录屏启动 → 验证 Web 工作台渲染与配对恢复 → Agents 自动发现真实 Claude/Codex（及 Antigravity）会话/模型/cwd → 各发一条带唯一标记受控首问与续问 → Mac 侧双端核对 → Files 读真实目录 → 系统文件选择器导出 → 独立空间窗/草稿跨窗；④证据脱敏入库并回写 PR 评论/正文（更新装机状态）；⑤Claude 同步在独立 worktree 做 rebase 冲突补丁与 android CI 触发准备（不 force-push）。
- **建议执行者**：窗口申请与授权归编排主会话/用户；设备执行归 Codex Persona 泳道（上下文最全、持有安装与 QA 队列）或经授权的 Claude QA worker；rebase/CI/文档归 Claude；PR 推送与转 Ready 需用户授权。

### 补做 15 · 需求 #43 三客户端真正的视觉验收与真机试用（有线/无线、凝视捏合、多窗口、3D、真麦、高延迟） 【部分】

- **出处编号**：AGY#66、AGY#72、AGY#75、AGY#80、CODEX#9、CODEX#26；核查 L104（`a6af1b8a`，`partial`，9 条缺口）。
- **证据（已核实）**：12-03 晚一轮前台验收中 7 款应用均经正常桌面入口启动并有受控收发证据（`device-verification-final.json`）；设备三 transport 在线、13+ 包已装；但全机视频均为 macOS 浏览器/桌面回环/2D/模拟器/Blender 离线渲染，设备 `/sdcard` 无 12-03/04 录屏，三个 Agent 客户端没有一条含凝视射线+捏合/手部的真机视频；凝视捏合从未被真实执行验证（QA 走无障碍节点/adb input；GazeDrop 空间追踪控制器已写未接线，#49 G3）；真实麦克风验收为零（HoloVoice 用合成音频，签收表 actualUserVoiceRecorded=false）；无高延迟/丢包链路对照走查；独立五视角视觉评分报告在核查时点不存在（同目录 `VISUAL_REVIEW.md` 后于 04:40 落盘，可作为输入但仍非佩戴实拍）；03:46–03:57 最新一批包只做哈希回执、`foregroundApplicationTested=false`。
- **缺口**：VR 实机感眼手视频整体缺失；核心交互维度（凝视捏合、真麦、弱网、多窗口/3D soak）未验；视觉评分与用户佩戴确认未闭环；对外素材混用桌面/浏览器帧。
- **补做方案**：①申请 45–60 分钟佩戴窗口，用系统录屏/`adb screenrecord` 为每客户端录 2–3 条 30–90 秒真机片（保留空间窗口+凝视射线/手部），固定脚本覆盖凝视捏合导航、多窗口、3D 容器、真实麦克风中英语句、有线 USB 与无线同一脚本双份；弱网（200–500ms RTT + 5% 丢包）测试需单独授权且避开在用通道；②Claude 用 Haiku 扇出对现有 766 PNG + 13 视频 + 8 PR 媒体按统一视觉清单打分，完善 `VISUAL_REVIEW.md` 与 `reviews/<client>-<head>.md`，P0/P1 交 Codex 修复后同机位复拍；③落地 `spacepro app accept` 一键验收流水线（哈希→安装→启动→无障碍树走查→截图录屏→隐私 contact sheet→评分）；④对外媒体替换为真机眼手素材或逐条标注来源。
- **建议执行者**：佩戴/真麦/soak 需用户本人在场；录制与设备操作归 Codex QA worker 或 Claude ego-qa 无头 worker（窗口内单一操作者）；视觉评分与流水线归 Claude；修复归 Codex。

### 补做 16 · 需求 #33 Persona PR #21972 达到敢对外演示的质量 【部分】

- **出处编号**：AGY#76（用户原本计划用 Persona PR 对外演示的第一个 PR）、AGY#60、AGY#75；核查 L81（`a418afc8`，`partial`，10 条缺口）；关联补做 02 的截图泄露与 `reviews/persona-21972.md`（2 阻断/7 主要/30 次要）。
- **证据（已核实）**：PR head `e8c195298` 与 `~/Developer/Personal/persona-spacepro-integration` 干净树一致；debug APK `2f1614dc…` 与 PR 冻结哈希、设备在读包三方一致；168 个 JVM 测试 0 失败（1 skipped）有 XML 报告；release-unsigned 包哈希也一致。但 PR 仍是 Draft、与 main CONFLICTING（落后 `8fa3f9d3`/更新的 main）、GitHub 零 check runs（该仓 CI 为手动/workflow_call）、0 评审；无新包 VR 实机视频，截图以桌面浏览器 1280×800 为主且含一张错配旧壳图（`file-recovered-light.png` 实为旧原生稀疏壳）；PR 正文与 `docs/android/pico-space-pro.md` 仅英文，中文对齐清单/验收 README 只在 Downloads QA 目录；PR 正文"awaiting installation"已过时；公开截图含真实账户数据（补做 02）；两条路线（PR Web 工作台 vs `~/persona` 未提交原生配对硬化重写）并存，有演示时装错包风险；无用户本人佩戴确认。
- **缺口**：PR 状态/CI/rebase/评审/双语说明/真机媒体/隐私脱敏全部未闭环；这是用户指定的首个对外演示 PR，当前状态不可直接演示。
- **补做方案**：①隐私先行：按补做 02 替换泄漏图、更正声明；②Claude 在独立 worktree 基于最新 main rebase `feat/21938-pico-web-workspace` 解冲突、跑 `:spacepro` 168 测试与 web 生产构建，准备 `--force-with-lease` 推送包（推送需授权，不碰 Codex 的集成树与 `~/persona` 脏 WIP）；③派发并盯 android CI lane，把 run 链接与测试结果贴 PR，补普通 PR 触发；④修错图、补真机截图组与 60–90 秒端到端视频（窗口见补做 14）；⑤把中文功能对照/验收 README 沉淀进仓并写中英双语 PR 描述（Background/Architecture/Alignment Matrix/Test/媒体/Limits/Review 八段）；⑥完成 `reviews/persona-21972.md` 的 2 阻断（真机闸门、`*.persona.localhost` 在 VPN 下解析）后转 Ready，交用户决定合并与演示。
- **建议执行者**：rebase/CI/文档/PR 文案草稿归 Claude（独立 worktree）；PR 分支与设备验收的最终收口归 Codex Persona 泳道（上下文最全）；推送/转 Ready/合并与演示时机归用户授权。

### 补做 17 · 需求 #35 OpenLark 与主分支六大面（消息/群聊/搜索/文档/CLI/MCP）1:1 对齐 【部分】

- **出处编号**：AGY#71、AGY#60；核查 L79（`af40c2a2`，`partial`，9 条缺口）；同目录 `OPENLARK_PARITY_MATRIX.md` 与 `reviews/openlark-4304.md`（5 阻断/8 主要/33 次要）。
- **证据（已核实）**：主分支基线真实且庞大：`olk routes --summary` 为 1395 路由/22 域（im 340、search 23、doc 116、wiki 41、drive 30、sheet 3、base 24），`olk` 0.3.0 有 27 命令组；现役 MCP 23 工具 connection_status ready、主账号 live/sync；凌晨已用真实账号完成只读扎实证据（58 条消息全量、203 个搜索批次、两篇真实文档）。PR#4304（head `483a1ea5`，150 文件 +23460）在 PR 分支实现空间工作台、5 个默认隐藏的 `spatial_*` MCP 工具、`olk spatial`、:3399 特效总线与 provision 脚本，APK `f77b4b20` 已装机且哈希一致。但正式的六面逐项对齐矩阵（能力×表面×证据×用例）未落盘（T05 未交付）；完整真实旅程缺"授权后发消息"最后一腿（PR 发送成功来自合成飞书夹具 HTTP 202）；头显 E2E 未闭环且核查时隧道全断、App 未启动；PR 仍 OPEN 零评审、Linux quality gates 红（run `47179835531`，多为主线存量）、无 Android CI；已安装 olk/MCP 仍指向 main 克隆（无 spatial 能力），PR 未合并前对日常 Agent 环境不可用；:3399 总线无鉴权（补做 11）；隧道无保活。
- **缺口**：对齐矩阵产物；真实发送腿与头显 E2E；PR 合并/CI/评审；spatial CLI/MCP 进入现役分发；总线安全硬化；隧道持久化。
- **补做方案**：①Claude 产出 `docs/handoff` 或 open-lark 仓 `docs/device-evidence/openlark-parity/ALIGNMENT_MATRIX.md`，以 `olk routes --json`/MCP tools/list 为基线逐行映射 PR 表面与证据命令（可直接消化 `OPENLARK_PARITY_MATRIX.md` 的 32 项表）；②用户窗口重跑 provision 建隧道、经授权注入 Owner 会话或头显内正规登录，走"找群→读历史→搜消息→读文档→授权后发一条测试消息"全链路并录屏；③Codex 修 CI 红项（区分主线存量与 PR 新增 2 项）、加 Android CI、硬化 :3399（token/Origin）、删 Demo 假数据（补做 18）、推进评审合并；④合并后把 spatial 插件构建进现役 olk 与 MCP 配置并重启运行服务（需协调，禁碰数据/PG）；⑤隧道保活 LaunchAgent。
- **建议执行者**：矩阵/runbook/独立评审归 Claude；PR 代码/CI/合并收口/运行服务更新归 Codex（OpenLark 线实际 owner，工作克隆 `~/open-lark`）；真实账号发送授权、头显窗口与合并归用户。

### 补做 18 · 需求 #40 OpenLark 严禁模拟数据/演示模式，全部接真实后端 【部分】

- **出处编号**：AGY#71（"而不是搞一些模拟数据，这完全就是糊弄人……没法拿出去展示"）；核查 L99（`a06fa9ee`，`partial`，6 条缺口）；`reviews/openlark-4304.md` B4 要求删除生产包内置假数据 Demo。
- **证据（已核实）**：现役 Mac 后端与账号真实 live；PR 分支真实链路代码完整。但 PR 分支仍保留整套假数据页 `src/client/features/spatial/spatial-demo-data.ts`（DEMO_CONVERSATIONS/DOCUMENTS/AGENDA/CAPTIONS）、`spatial-demo-page.tsx`、`pages/spatial-demo.tsx`，由 `app.tsx` 作为生产 lazy 路由 `/spatial-demo` 打包进默认构建，且真实空间 HUD 有可见"Demo"按钮跳转；该旧物是 AGY#71 之前首提交遗留，返工未删除——PR 一旦合并或用分支前端服务头显，假数据即进入默认客户端。最新包 `f77b4b20` 装后未启动、隧道缺失；12-04 的 12 张交互图全部来自性能夹具合成数据；无真实账号完整工作流视频；PR 零评审未合并、CI 红、Android 无 CI；聊天附件"下载"无原生保存桥；设备为 DEBUGGABLE debug 包。
- **缺口**：Demo 假数据仍在生产构建与真实 HUD 入口（违反字面红线）；真实数据旅程证据缺失；工程门禁与分发形态不足。
- **补做方案**：①删除 demo 数据/页面/路由/HUD 按钮与相关测试（若保留宣传演示则改独立 `/showcase` + 强制"示例数据"水印 + 构建开关且不得从真实 HUD 链接），并加产物断言（生产 bundle 不含 DEMO_CONVERSATIONS 等标记）——`reviews/openlark-4304.md` B4 同一要求；②按补做 17/19 完成真实账号 E2E 与录屏；③加 Android CI、rebase 主线、修 CI 红、推进评审合并；④补 WebView DownloadListener/系统保存器；⑤对外素材只用真实脱敏或明确标注的演示。
- **建议执行者**：删 Demo 与 CI 补丁由 Codex 在 `~/open-lark` 特性分支顺势完成（单一写入者）；Claude 可在独立 worktree 出清理补丁与产物断言、做独立 code-review；真机真实旅程需用户授权窗口。

### 补做 19 · 需求 #38 OpenLark 测试环境注入本机真实个人鉴权、进入即已登录 【部分】

- **出处编号**：AGY#71、AGY#82（用户明确授权从本机登录态/1Password/Vault/仓库查找复制）、CODEX#1；核查 L105（`a3c440cf`，`partial`，9 条缺口）。
- **证据（已核实）**：注入路径已真实跑通且方式安全：取用桌面 Open Lark 应用 Chromium Cookies DB 中的 owner cookie（不打印值），经 `spacepro-provision-local.sh --cookie-stdin` 管道注入，设备侧加密存 AndroidKeyStore + WebView 私有缓存即焚；12-03 CDP/回执证明 WebView 内 Owner 鉴权=true、账号#1 已登录、`/messenger` 渲染、无密码框；设备内加密 cookie 对 :3333 仍 authenticated（有效期到 2026-12-19）。但内容级闭环缺失：没有证据表明头显实际读到并展示与本机 olk 一致的真实群/消息/文档（保留截图只有设置卡）；最终包 `f77b4b20` 安装后隧道全断、未重跑注入/验收；provision 脚本无 `--rotate/--clear`，文档/skill 无轮换清除 runbook；PR 分支无 gitleaks/secretlint/CI 密钥扫描（kit 审计规则不含 open-lark cookie 模式）；可重复 T06 E2E 门禁与报告不存在；约 5.5G 未脱敏 QA 素材未做逐帧凭据 OCR。
- **缺口**："进入即见真实数据"的内容级证据；链路恢复与轮换/清除工具；提交前密钥扫描制度化；可重复 E2E；素材脱敏。
- **补做方案**：①窗口内 `--ports-only` 重建隧道并 curl health，冷启已装包验证免登录；失效则按已验证路径重注入（token 只走 stdin，禁 argv/日志）；②把一次性 `openlark-verify.mjs` 产品化为 `scripts/spacepro-real-auth-e2e.mjs`，经 CDP 对 5 条真实只读链路断言并与 `olk` 基线比对（报告只存计数与标题哈希），输出 JSON + 脱敏录屏到 `docs/device-evidence/openlark-real-auth/`；③给 provision 加 `--rotate/--clear` 与 App 清除会话入口，写轮换 runbook（含 12-19 到期演练）；④PR 加密钥扫描与 cookie 模式到 zero-leak；⑤对 QA 素材做 token 级 OCR 普查。
- **建议执行者**：即时恢复与内容级 E2E 归 Codex（持有注入 harness 与设备上下文）；脚本补强/扫描/报告骨架归 Claude 独立 worktree 补丁；用户授权窗口、鉴权方式选择与轮换决定。

### 补做 20 · 需求 #39 OpenLark 正式版保留主分支同款官方登录流程与多账号 【部分】

- **出处编号**：AGY#71；核查 L101（`a8bf051f`，`partial`，8 条缺口）。
- **证据（已核实）**：官方登录路径代码真实且与主分支同源：`OpenLarkAuthSheet.kt`（605 行）有三 Tab——内嵌 WebView 加载主分支 `/login`（"打开网页登录"）、原生飞书扫码（`onStartFeishuQr`）、PKCE 浏览器登录；OwnerPassword 支持密码+TOTP 并按服务端 authMode 切换；HostConfig 含主机编辑与 1–5 账号槽位（signedIn 绿点/切换/退出）。但退出注入态后的飞书官方登录（扫码/OAuth/验证码/设备挑战）从未在真机完成留证；注入是设备上唯一被证明可用的路径；原生扫码模型丢弃 `approvalUrl/mobileApprovalUrl/expiresAt`，无 `/auth/attempts/:id/device-challenge` 调用与 UI——企业飞书账号可能进入 DEVICE_CHALLENGE（设备白名单/飞连约束），原生面板会停在 pending，只能靠未真机测过的网页登录兜底；PKCE 依赖 adb reverse 与 `openlark://` scheme 回跳，环境未验；OkHttp 无 401 Authenticator，运行中失效只报错不自动拉起登录；多账号仅代码就绪（设备只有 slot 1）；装机为 debug 包、无签名 release/商店轨道。
- **缺口**：三条官方登录路径的真机闭环；DEVICE_CHALLENGE 分支适配；401 刷新/持久化；多账号实测；正式分发形态。
- **补做方案**：①窗口内先退出注入态（App 内 sign-out 或授权 `pm clear`），依次真机验证原生飞书扫码（记录 QR_CREATING→SCANNED→CONFIRMED 状态序列与耗时）、网页登录全形式、PKCE 回跳；②补原生 DEVICE_CHALLENGE 字段解析、重试与"在飞书中打开"空间 UI（Claude 可出补丁）；③加 OkHttp 401 拦截→refreshSession/拉起 AuthSheet 与重启持久化测试；④用第二个飞书账号做槽位切换/隔离实测（需用户提供账号与授权）；⑤出签名 release 与合规材料后再谈上架。
- **建议执行者**：主责 Codex（S2788/T06 鉴权线 owner）；DEVICE_CHALLENGE/401/测试补丁 Claude 独立 worktree；扫码与多账号需用户本人手机飞书配合。

### 补做 21 · 需求 #32 Persona 空间端对齐本机真实 Persona 部署栈与真实会话/文件夹 【部分】

- **出处编号**：CODEX#21（"文件夹对齐本机看效果"）、AGY#72、AGY#76；核查 L73（`afecfed9`，`partial`，9 条缺口）。
- **证据（已核实）**：本机真实栈实测在跑且数据真实：`persona-hub run`（PID 2673，回环 18660/18662，Hub 0.9.1 commit `6fdddf3d`，健康特性含 herdr_client/terminal_stream/screen_dialog/launcher_switch）、hub slot、manager assistant、personad node --stdio、herdr 0.9.5（socket 在 `~/.config/herdr`）；`~/.persona/hub.json` 为 loopback-only。桌面 Chromium + HubWebGateway 下两条真实 Claude/Codex 会话 cwd 精确匹配、README SHA 与磁盘/git 一致。但最终包 `2f1614dc` 未前台启动；核查时 18660/18662 无 adb reverse 映射、头显 curl 两端口失败、Hub 中 PICO 设备 last_seen 停在前一日旧包；真机"文件夹对齐"证据是 mock 夹具（c0de0000/kiro-demo）；Hub 0.9.1 过滤 codex exec 一次性会话，1761 会话中 1424 个 Codex 历史归到 home 用户，真实项目文件夹主要靠 herdr 空间与 `~/Developer` 会话，"文件夹对齐"不会自动成立；RFB 读屏发键/终端 WS 仅浏览器验证；头显 Tailscale 已装未运行、跨网无证据；PR 冲突/Draft/零 CI 且有泄漏；`~/persona` 24 个未提交原生发现/去 demo 重写与 PR Web 轨道双轨未收口。
- **缺口**：真机对齐验收；隧道保活；会话发现口径（按 repo_root/workspace_cwd/herdr 空间重组）；读屏/流式真机；跨网；双轨取舍。
- **补做方案**：①恢复并固化 18660/18662 reverse（`spacepro-auto-pair.sh` 正式重建 + LaunchAgent/`spacepro persona tunnel` 保活）；②窗口内做只读对照：头显侧栏会话与 `GET /api/v1/sessions`、herdr snapshot、`~/.claude`/`~/.codex` 索引逐条比对标题/agent/cwd，重点核对 kit 与真实项目目录；Machines→Files 进真实项目核对 README 实时哈希；打开真实会话验流式/终端帧/读屏发键；③会话发现按项目目录/herdr 空间重组或新建会话强制选项目目录，并把 codex exec 一次性会话过滤口径写成文档；④跨网方案（头显 Tailscale 入同一 tailnet 或既有 tailcat 路径）单独验证；⑤Codex 收口原生重写 WIP 与 #21972 双轨（提交或明确废弃）。
- **建议执行者**：隧道/双轨/PR 归 Codex；只读 parity 对照脚本与清单归 Claude（`spacepro persona parity`）；窗口与跨网决策归用户。

### 补做 22 · 需求 #31 Persona 以 nwverse/persona 现有 Web 实现为基线做大幅空间改造、功能不少于 Web 端 【部分】

- **出处编号**：CODEX#10（"直接使用 Persona 现在的 Web 实现加工……Web 端最契合 PICO 的交互形态，再大幅改造；现在空间版比 Web 少了非常多功能，过于简洁"）、CODEX#11、AGY#56；核查 L67（`aaedcaf5`，`partial`，10 条缺口）。
- **证据（已核实）**：路线正确——在 nwverse/persona 主仓内以 PR#21972 把生产 Web 整包（含全部路由）装入 android/spacepro WebView 网关作为配对后主窗口，原生层负责配对/多空间窗/文件/语音/扫码；包已装机同哈希。但正式的 Web↔Space 功能对照矩阵不存在（三处上游矩阵对 pico/spacepro 覆盖为 0）；PR Draft/冲突/零 CI；新包真机 E2E 缺失、隧道断开；无用户"功能不比 Web 少"确认；Live Web-home 模式下原生 Needs-You 胶囊/Agents TabBar/右侧 Subwindow 只在 Unpaired/Demo/Settings 路径渲染，WebView 后台时缺系统级 Needs-You 通知桥（相对旧原生座舱是回退）；Web 平台能力在 PICO WebView 兼容性未逐项验证（`window.open` OAuth 弹窗未见 onCreateWindow 处理、Service Worker/PWA 环回源、剪贴板/下载/虚拟键盘焦点/200% 缩放触控目标）；旧版曾有 3 个 ANR，新包无 30 分钟 soak；debug 自签无 release 轨道。
- **缺口**：Web↔Space 矩阵与路由级覆盖证明；PR 收口；真机/兼容性/稳定性；主动提醒桥；分发。
- **补做方案**：①Claude 在独立 worktree 新增 `docs/android/pico-space-pro-web-parity.md`（英文，过 doc 路径测试），以 `web/src/lib/router.ts` 全部约 35 条路由为行，列 Web 入口/Space 承载方式/宿主桥文件/已有测试/真机状态，并加路由清单测试；②实现 WebView `onCreateWindow` 弹窗接管（OAuth 回跳）、Needs-You 系统通知桥、下载/剪贴板/键盘适配清单；③窗口按矩阵逐路由走查并录屏；④30 分钟 soak + ANR 复验（补做 37）；⑤随补做 16 收口 PR 与 release 签名。
- **建议执行者**：矩阵/路由测试/兼容性补丁归 Claude 独立分支；PR 合入与原生桥改动归 Codex；真机走查归用户窗口 + QA worker。

### 补做 23 · 需求 #36 OpenLark 覆盖飞书替代版全部核心域、按频率分批深入 【部分】

- **出处编号**：AGY#71；核查 L91（`a5bbea64`，`partial`，8 条缺口）。
- **证据（已核实）**：主仓 12 域能力经核查代理用真实账号逐域只读验收（`olk`/MCP + 27 份 `/tmp/domain_smoke` JSON）：IM 群聊/单聊/线程/@我、搜索、文档 docx、wiki、drive、sheet、base、日历、会议与妙记转写/AI 摘要、邮件、通讯录/组织架构、审批、OKR、OLK 加密消息等后端真实齐备；但缺成文的分域优先级路线图；最终装机包从未在头显启动，12 域没有头显 WebView 内逐域真实走查；回环隧道核查时全断；PR#4304 未合并、CI 红、spatial CLI/MCP 未进分发；:3399 总线安全与附件下载缺口同补做 17/18；T06 可重复 E2E 门禁不存在；用户"太垃圾了"的否定是否消除无再确认。
- **缺口**：12 域 P0/P1/P2 路线图与矩阵；头显逐域真机验收；E2E 门禁；合并分发；用户再确认。
- **补做方案**：①Claude 产出 `docs/pico-space-pro-domain-roadmap.md`：P0 高频（IM/群聊/全局搜索/OLK 加密/文档/Base/Drive/Wiki/日历/会议妙记摘要）、P1（任务/邮件/通讯录汇报线/审批/AI 工作台）、P2（OKR/公司圈/OLAP），每域列主仓路由数与 olk/MCP 命令、Web 路径、SpatialTab 映射、真机步骤、证据状态；把 27 份真实回执结构化为"后端真实数据"列（脱敏，不转录正文/人名）；②Codex 在窗口按 P0 域跑头显真实只读链路并出 JSON/脱敏图；③随补做 17 合并与门禁收口；④向用户做一次分域演示确认。
- **建议执行者**：路线图/矩阵/脱敏结构化归 Claude（Haiku 扇出）；头显逐域 E2E 与 PR 归 Codex；用户窗口与账号授权。

### 补做 24 · 需求 #37 OpenLark 把 API/SDK/CLI/MCP 能力暴露给 Agent 并做 XR 空间特效 【部分】

- **出处编号**：AGY#71、AGY#73；核查 L95（`a1747182`，`partial`，8 条缺口）。
- **证据（已核实）**：主线 Agent 通道此刻 live（:3333 Owner API、:8081 Agent API；olk 0.3.0 包装到 fleet-client；MCP 23 工具）；PR#4304 完整实现空间特效总线（HTTP/WS :3399）、5 个 `spatial_*` MCP 工具、`olk spatial`、`plugins/open-lark` SDK、`skills/openlark-spacepro`（174 行）与 provision 脚本，同 head APK 已装机；组件单测与 Web/Android 测试存在。但旗舰 demo"本机 Agent 读真实群聊/文档 → 调 spatial 总线 → 头显呈现真实数据驱动的简报/聚光灯/审批特效"没有跑通留证；已安装 olk 与现役 MCP 都指向 main 克隆（无 spatial 代码），`olk spatial` 不存在、本会话 MCP 无 spatial 工具、skill 未装入 `~/.claude/skills`/`~/.codex/skills`/Antigravity 目录；PR 未合并、CI 红、脚本在 main 上 404；kit 无 OpenLark 专属能力清单与 examples；:3399 无 token/Origin 鉴权；Antigravity 侧零接入证据。
- **缺口**：端到端空间 Agent demo 与可重复脚本；XR 接入面进入现役 harness 与三家 Agent；kit 自包含能力文档/示例；总线安全；Antigravity。
- **补做方案**：①在 PR 分支验证插件与测试后，把 skill 接入 Claude/Codex/Antigravity 技能目录，为 Claude/Codex 增加指向 PR 分支构建的 `open-lark-spacepro` MCP（`OPEN_LARK_MCP_TOOLSETS=core,api,attachments,write,spatial`，写工具仍受只读/审批约束）；②给 SpatialEffectsBus 加每安装 token + Bearer + loopback/Origin 校验（补做 11）；③编写可重复 E2E demo：Agent 经 olk/MCP 读真实群/文档 → 生成简报 → 调 spatial 总线 → 头显特效呈现，录屏+JSON；④在 kit 新增 `docs/OPENLARK_SPATIAL_AGENT.md` 与 `examples/openlark-spatial-e2e/`（能力清单/协议/脚本）；⑤PR 合并后更新现役 olk/MCP 与运行服务。
- **建议执行者**：Codex 收口 PR/总线/合并与运行实例；Claude 写 E2E demo、kit 能力文档/示例与 skill 接线脚本（独立 worktree）；Antigravity 接线与 demo 需用户环境。

### 补做 25 · 需求 #41 OpenLark XR 做出 visionOS/Space OS 级差异化空间交互 【部分】

- **出处编号**：AGY#60、AGY#71、CODEX#11；核查 L97（`aee7c578`，`partial`，9 条缺口）。
- **证据（已核实）**：调研量大且有来源：kit main 已有 `VISIONOS_MIGRATION_AND_PITFALLS.md`（197 行，visionOS 演进与 12 款应用拆解，提交 `1460bf7`），另有约 80KB avp-design-porting 等 24 篇调研在 `claude/takeover-board` 分支（领先 main 38 commits，未开 PR 合入）；PR#4304 有双 WindowContainer、左 TabBar、底部工具栏、玻璃 token 换肤与 Agent 特效叠层；设备已装 `com.picoxr.webapp.runtime` 1.0.0。但当前消息/群聊/文档本体仍是主分支 2D React 页面在 WebView 渲染，空间化主要是 CSS 换肤 + 原生壳，未按 visionOS 范式原生重构消息流/群聊/文档布局；原生代码未使用眼动专用交互、透视、深度图、空间锚点或窗口持久化；WebSpatial 2.0 runtime 路径零真机证据（manifest 从未经 SpaceWebAppRuntime 拉起）；搜索/撕窗/断网证据全来自隔离 Chromium 合成夹具；缺"比 2D 网页塞进 WebView 有可感知 XR 优势"的 A/B 对照；用户"太垃圾了/功能太少"的意图未消除。
- **缺口**：三场景（群聊阅读/消息搜索/文档阅读）的专属空间设计规格与实现；真机眼手验证；WebSpatial 路径验证；调研合流；A/B 证据。
- **补做方案**：①Claude 在 open-lark 新分支写 `docs/OPENLARK_SPATIAL_DESIGN.md`，把调研量化规则映射到三场景可实施规格（群聊行高≥60dp/正文≥17dp、选中消息 1-Pinch 撕 760×720 线程窗、@我用 spotlight rim-glow；搜索原生 CommandPalette 结果卡≥60dp 热区；文档 820×760 场景 + 分层 Ornament + 大字号/语音/物理键盘；窗口布局记忆与工作区预设）；②把 24 篇调研开 PR 合入 kit main 并双向链接；③Codex 按规格实现高优先级空间交互（可先做撕窗入口下沉与搜索结果卡）；④窗口内做真机眼手走查与同任务 A/B（完成时间/误触率/疲劳/录屏）；⑤验证 WebSpatial manifest 经 runtime 拉起的路径。
- **建议执行者**：设计规格/调研合流/A/B 方案归 Claude；空间交互代码归 Codex（#4304）；佩戴验收与主观评分归用户。

### 补做 26 · 需求 #18 会话与任务数据实时订阅、按需加载、完整不截断 【未核查】

- **出处编号**：CODEX#7（阻塞#7、复用指导#2/#3/#4）、AGY#72；核查代理 `a942fa9b12d1b16b8` 在 L39 failed（网关 ECONNRESET；转录 188 行），末段已发现 PR head 新文件 `model-sync-store.ts`、`use-live-subscriptions.ts` 并正在追溯其历史与是否真正实现需求。
- **证据（旁证交叉）**：#48 核查（L109）确认旧缺陷属实——旧空间端快照不订阅、只在连接/手动刷新全量重读，实测连接约 3.46s、刷新 3.4–3.5s，24 会话只显 12、223 事件截断；当前 PR head 已有真实增量订阅重构（`model.sync`/`agent.events`/git delta 订阅标记在 03:57 装机包 JS 中可见、CI 全绿），但修复后同口径复测（增量到达延迟、长列表分页、失败错误态）未做。#19 refute 确认数据作用域过滤真实；#32 确认 Persona Hub 有 sessions/terminal_stream 订阅特性但头显未验；OpenLark 侧主分支 SSE/events 继承但空间端未验。
- **缺口**：本需求自身核查缺失；"选中什么读什么、长列表分页加载更多、读取失败显示错误而非没有内容"在三客户端当前 head 无正式验收；修复后性能口径（关联补做 37）未复测。
- **补做方案**：①重跑 #18 核查，逐客户端核对订阅链路（Buffin model.sync/agent.events/git delta、Persona Hub WS/SSE、OpenLark 主分支事件）与分页/错误态代码和测试；②用 24 会话/223 事件/19 文件长数据做修复后同口径复测（连接耗时、增量延迟、翻页、断网错误态），脚本入 `docs/device-evidence/`；③补"读取失败显示错误+重试"与分页的组件测试；④窗口内真机验证实时流式不截断。
- **建议执行者**：核查重跑与复测脚本归 Claude Haiku/Sonnet；订阅代码若有缺口归 Codex 各仓泳道；真机复测需用户窗口。

### 补做 27 · 需求 #20 所有写操作界面结果与 daemon/git/CLI 真实结果一致、不吞错不谎报 【未核查】

- **出处编号**：CODEX#7（阻塞#1、#4，应修#3）；核查代理 `a97001a630c19f10c` 在 L43 failed（网关 502；转录 216 行），刚定位评审文档与 outcome 特征词。
- **证据（旁证交叉）**：#14 refute（L114）独立证实 Buffin 写路径已按 outcome 区分 `send_failed`/`already_settled`，`use-workbench-mutations.ts` 在 handle 为 null 时直接返回 null，无 Demo 审批回退；recovery.cjs 全场景断言失败期 SQLite 44 表零变更、wire 上 mutation=0、审批仍 pending；#19 refute 证实写守卫双校验；#22 核查（L69）确认所有审批入口共用 `ApprovalCard→resolveApproval→respondApproval` 与同一 outcome 规则；但 Merge/Run Checks/终端命令等全部写操作面的"界面结果如实展示"没有本需求的完整核查；Run Checks 旧假 Queued 路径是随按钮整体删除而消失（补做 34），未建成排队回执机制。
- **缺口**：15 项缺失核查之一；三客户端写操作矩阵（Merge/Approve/Run Checks/终端/发消息/OpenLark 发送）的真实 outcome 一致性缺逐条验收；失败/超时/已结算等分支的 UI 呈现与测试不全。
- **补做方案**：①重跑 #20 核查并建写操作矩阵：每个写动作 → 调用链 → daemon/git/CLI 真实返回 → UI outcome 映射 → 测试；②为 outcome 分类（成功/失败/已结算/身份错误/网络断开）补组件与集成测试，断言不吞错、不谎报成功；③把 recovery.cjs 的"失败期零写入+UI 落连接卡"模式推广到全部写动作；④窗口内对每类写操作做一次真实（含授权的）操作并核对 Mac 侧结果。
- **建议执行者**：矩阵与测试归 Claude 独立 worktree；Buffin 写路径收口归 Codex；OpenLark 发送腿需用户授权（补做 17）。

### 补做 28 · 需求 #21 审批语义正确、不扩权、不名实不符（共享契约/多选项展开/无唯一批准项移除 Approve） 【未核查】

- **出处编号**：CODEX#7（阻塞#3）；核查代理 `ae80d3ffe23654615` 在 L45 failed（网关 502；转录 88 行，仅完成盘点）。
- **证据（旁证交叉）**：#22（L69）与 #19 refute 已确认 Buffin 审批走统一 `resolveApproval` 双校验 activeSession、区分选项；#14 refute 的 Playwright 场景包含"真实待审批 Allow once/Deny → 换错电脑后旧 Approve 元素脱离 DOM 且点击抛错 → 审批仍 pending 0 resolved"；但"对接主仓审批选项共享契约、有多个或非批准选项时展开原始选项让用户选、没有唯一明确批准项时移除 Approve、所有审批入口共用同一规则"这一完整契约符合性没有正式核查；OpenLark/Persona 的审批/操作确认卡（含 :3399 特效审批门禁）未做同口径核对，且 :3399 总线缺鉴权时存在同设备 App 伪造审批决策的风险（补做 11/24）。
- **缺口**：审批共享契约在三客户端的符合性未知；多选项/非批准选项/无批准项分支缺测试与真机证据；跨入口规则统一性未验证。
- **补做方案**：①重跑 #21 核查，提取 Buffin 主仓审批选项契约（daemon 审批类型/选项语义），逐客户端核对卡片渲染与动作；②补审批契约测试（多选项展开、Deny/自定义、无唯一批准时不显示 Approve、作用域不符时按钮移除）；③把审批规则抽为共享纯函数/契约包供三端复用；④:3399 总线加 token/Origin 后再做审批门禁真机演练；⑤语音入口只开卡不提交（补做 35）与本需求共用同一动作注册表。
- **建议执行者**：契约核查与测试归 Claude；Buffin 契约复用归 Codex；OpenLark 总线安全归 Codex；真机审批演练需用户授权写操作。

### 补做 29 · 需求 #24 面板与动作各注册一次、菜单按注册项生成（新增面板/动作降到 1 处） 【未核查】

- **出处编号**：CODEX#7（扩展性问题、复用指导#7/#8）；核查代理 `a4f953049f56e31a2` 在 L47 failed（网关 502；转录 46 行，仅开始盘点）。
- **证据（旁证交叉）**：#22 核查（L69）确认现状只落地了**面板注册** `apps/spatial/src/spatial/panels.ts`（标题/图标/渲染/能否分离并排，覆盖内联 tab 与分离窗），**动作注册表未实现**——语音触发词、审批、Run Checks 等没有统一动作注册；旧的"新增面板改 13 处、新增动作改 5 处"问题部分通过删除 Demo 与 mutation 集中缓解，但验收要求的"面板与动作各注册一次（标题/图标/渲染/分离/触发词/适用条件）、菜单按注册项生成、Demo 与 live 同一 DataSource 接口、缺能力撤动作或显空态"未完成；#30 G7 记录 R8 动作注册替代方案需独立复审明确认可。
- **缺口**：本需求核查缺失；动作注册表/触发词/适用条件/菜单生成器不存在；Demo/live 同接口在 Buffin 已通过删除 Demo 模式实现（更保守），但注册式扩展性目标未达成；语音与快捷命令都缺注册缝（补做 34/35）。
- **补做方案**：①重跑 #24 核查并量化当前新增面板/动作的改动点；②设计并实现 `panels` + `actions` 双注册表（类型含 id/label/i18n key/icon/render/popOut/triggerWords(中英)/available(ctx)/riskLevel），菜单、语音、快捷命令、审批卡共用；③DataSource 接口统一 live/（可选）demo，缺能力时动作不注册或显空态；④加注册表完整性测试（每个注册动作有处理、触发词不冲突、i18n 键齐全）；⑤在 PR#569 复审中请评审人确认该架构方向。
- **建议执行者**：架构设计与实现由 Claude 在独立 worktree 出补丁（#23/#22 核查均建议 Claude 接手这条无人在改的线），交 Codex 合入 #569；复审归 Claude 独立 workflow。

### 补做 30 · 需求 #15 分离窗口/多窗口/刷新继承同一真实连接、凭据不进 URL、不回 Demo 【未核查】

- **出处编号**：CODEX#7（阻塞#8）；核查代理 `ac95b899d36f59c91` 在 L35 failed（网关 502；转录 124 行），末段在 v32 分支搜索多窗口连接需求出处与实现痕迹。
- **证据（旁证交叉）**：#14 refute 的 recovery.cjs 场景包含"Escape/刷新/旧 Terminal 与 Review 深链均停连接页"，证明刷新/深链在连接失败时不回 Demo；#19 refute 确认 `TerminalPaneView key=taskId` 切任务关旧连接、分离窗路由使用无选择坐标兜底；#30 证据记录 Buffin 分离 Diff/Terminal/3D/Review 窗有 12-03/04 真机操作记录；但"同源交接或原生宿主连接目录、凭据不进 URL、任何窗口都不得回到 Demo"在多窗口/刷新全矩阵下无正式核查；Persona 独立空间窗与 OpenLark 760×720 撕窗的连接继承未验（#31/#41）；reviews 跨 PR 归纳把"多窗口跨窗连接继承"列为真机证据缺口。
- **缺口**：15 项缺失核查之一；四分离窗 + 刷新 + 深链的连接继承与凭据位置缺系统测试/真机证据；三客户端口径不一。
- **补做方案**：①重跑 #15 核查，逐客户端核对窗口创建时连接句柄/连接目录的传递方式与 URL 参数（断言无 token/凭据进 URL）；②补多窗口连接继承测试（开分离窗→刷新→深链→断连闸门）；③窗口内真机验证 Buffin 四窗、Persona/OpenLark 撕窗共存时同一 live 连接；④把该场景纳入补做 15 的统一走查与 `app accept` 流水线。
- **建议执行者**：核查/测试归 Claude；窗口连接代码缺口归 Codex；真机走查需用户窗口。

### 补做 31 · 需求 #16 有线与无线链路下都能发现并接入 Mac Agent 服务、体验对齐 【未核查】

- **出处编号**：AGY#56、AGY#57、AGY#69、AGY#71、CODEX#9、CODEX#21；核查代理 `ad9247e07dc1a8ace` 在 L23 failed（网关 502；转录 44 行，仅开始勘察）。
- **证据（旁证交叉）**：核查时设备三 transport 同一机在线（USB、tailcat 回环 15555、局域网 `192.168.31.x:5555`），USB 用于装包、15555 用于自动化；多个核查记录 adb reverse 映射在 transport 切换/USB 重插后丢失（04:05 实测六端口全断只剩 GazeDrop 自维护 9499）；#34/#32 记录 Persona Hub 仅 loopback、头显 Tailscale 已装未运行、跨网无证据；#30 G3 记录 Windows 路径未签收；reviews/buffin-569 Z2 指出 NSC 全局禁明文会使 LAN/Tailscale `ws://` 真机必被拒。
- **缺口**：本需求核查缺失；有线 vs 无线同一脚本的双份验收与能力对齐无证据；无线不得是残缺版（发现/接入/流式/写操作全链路）未验证；NSC/隧道保活/跨网方案有已知阻断。
- **补做方案**：①重跑 #16 核查并建有线/无线对照矩阵（发现、配对、连接、订阅、写操作、延迟/帧率）；②修 Z2 NSC 按域放行与隧道保活（补做 11/10）；③窗口内用同一脚本分别走 USB 与无线（LAN + tailcat）各一遍并留链路元数据；④弱网对照（补做 15）；⑤Windows 主机链路按 #30 G3 重跑。
- **建议执行者**：核查矩阵归 Claude；NSC/隧道/网络代码归 Codex；网络改动与真机双链路验收需用户授权（避开在用通道）。

### 补做 32 · 需求 #17 头显本地网络发现列表可见 Mac 上的 Agent/软件服务（含哈基米和 Antigravity） 【未核查】

- **出处编号**：AGY#67；核查代理 `a9ed2b16275a93cd3` 在 L33 failed（网关 ECONNRESET；转录 158 行），末段结论线索："NetSight 的雷达只监听固定协议类型，没有哈基米/Antigravity 专属服务；继续追查 uidnetprobe 来源、Persona 的 Mac 发现链路，以及是否存在 Agent 服务注册表/mDNS 广播新组件"。
- **证据（旁证交叉）**：#49 G4 记录 NetSight Manifest 只声明 INTERNET、无 EYE/HAND/SPATIAL 授权，其雷达为固定协议；#10 核查（失败代理）确认三类 Agent 模型端点在线但发现 UI 未验；Persona 发现走 Hub 配对而非 LAN mDNS（Hub loopback-only）；Buffin 走配对链接/原生桥；OpenLark 走 provision 隧道；"哈基米"（本机某 Agent/服务昵称）与 Antigravity 的 LAN 服务广播/发现没有任何实现或证据。
- **缺口**：15 项缺失核查之一；"本地网络发现列表对用户可见可用"这一具体验收在三客户端（及 NetSight 舰队发现）中无结论；Agent 服务 mDNS/注册表广播可能根本未建。
- **补做方案**：①重跑 #17 核查，先盘点 Mac 上哈基米/Antigravity/各 Agent 服务的监听与广播现状（只读）；②设计统一的本机 Agent 服务发现（mDNS/DNS-SD 或经 Persona Hub/kit 注册的服务目录），头显发现列表展示服务名/类型/主机/状态并可一键接入（与补做 03 发现层合并）；③NetSight 雷达扩展服务类型或与统一发现复用；④窗口内验证发现列表真机可见。
- **建议执行者**：核查与发现协议设计归 Claude；Mac 侧广播与客户端列表实现归 Codex 各仓；涉及网络配置需用户授权。

### 补做 33 · 需求 #26 测试体系覆盖真实栈（真实 SQLite/daemon/git happy-path + 隔离 daemon + Playwright E2E） 【部分】

- **出处编号**：CODEX#7（阻塞#11）；核查 L85（`a0debf4a`，`partial`，9 条缺口）。
- **证据（已核实）**：工程不变量已写入 `AGENTS.md`（"A feature ships with at least one happy-path integration test driving the real stack — real SQLite, no mocked database"）；PR 内已有真实栈测试（daemon-approvals、daemon-checkout.real-git、daemon-history、connection-ownership、action-surfaces 等），核查代理亲跑目标文件 19/19；CI 含 Tests shard1-4、Integration tiers、Browser shard1-2 全绿；refute 亲跑全量 `bunx vitest run` 93 passed/1 failed（唯一失败是沙箱 Git 身份守卫，CI 环境正常）。但评审要求的"隔离真实 daemon + Playwright + CLI/git 核对"全栈 E2E 未固化进仓库（无 playwright.config，Playwright 仅作 vitest browser 引擎；唯一 browser 测试用 In-memory wire peer；评审复现脚本在 /tmp 与 Downloads QA）；Windows 套件在 PR 分支零运行且 main 红（issue #486）；Gradle test/lint 不在 CI（27 JVM 测试仅本地回执）；关键写路径覆盖率报告未做（无 coverage 依赖/配置/产物）；最终头未重跑 `verify:push --full`（PASS 印章属较早树）；测试文档 `testing-and-guardrails.md` 仍称 spatial browser 测试"is executed by nothing"（与 test-tiers.mjs 和 CI 矛盾，中英镜像同过时）；7 个 guidance worktree 分支未合入 PR 头。
- **缺口**：全栈 E2E 回归入库；Windows/Android 门禁；覆盖率；最终头全量；文档订正；guidance 分支合流。
- **补做方案**：①把评审/recovery/scope 三套 Playwright 场景产品化为仓库内 e2e（隔离 daemon + 真实 SQLite/git + CLI 核对），加 `playwright.config` 与 CI e2e tier；②新增 Android Gradle CI job 与 Windows workflow 手动/PR 触发（先 triage #486，核对 windows-guidance `d3b0ff92` 等修复）；③接 vitest coverage 并在 PR 贴关键写路径覆盖率；④最终头跑 `verify:push --full` 留证；⑤订正测试分层文档中英镜像；⑥把 7 个 guidance 分支的等价修复核对进 PR 头后清理 worktree。
- **建议执行者**：Codex 拥有 #569 分支单一写入与 CI 接线；Claude 可在独立 worktree 起草 E2E 固化/coverage/文档补丁并跑只读复现；Windows 派发与设备相关步骤需授权。

### 补做 34 · 需求 #23 终端复用 Buffin 桌面成熟 xterm（共享包、控制码/TUI/CR/PowerShell、快捷命令上下文注册逐条投递） 【部分】

- **出处编号**：CODEX#7（应修#4/#6、复用指导#5）；核查 L55（`a59e82bf`，`partial`，6 条缺口）。
- **证据（已核实）**：xterm 复用主线已完成且真实：`packages/terminal-view` 共享包（xterm + 样式）被桌面与空间端共用；ANSI 控制码不再当文本、回车发 CR 有浏览器断言、daemon 原始字节透传与 Windows shell 发现是桌面成熟代码；CI Browser shard 全绿；头显旧包有 PTY 重连/12 轮历史回显记录。但应修#6 的"快捷命令按当前项目/插件注册并逐条投递"被整体删除硬编码命令后**没有重建注册机制**：spatial 无快捷命令栏/注册表、不依赖 `@buffin/plugin-api`，`panels.ts` 只注册 terminal tab/popOut；"终端未就绪排队并以接收确认为准"对业务命令无实现（`terminal-view` 对 snapshot 前按键直接丢弃，pendingFrames 只覆盖 WS 握手前传输排队，无 FIFO/queued/sent/failed/应用层回执，node-pty 无 input-consumed receipt）；真机未覆盖 ANSI 颜色目视/nvim TUI/PowerShell/快捷命令；最新 APK 未装机；PowerShell 仅有构造正确证据无专项测试；共享包无包级单测；终端相关处置未在 PR 向评审人说明范围决策。
- **缺口**：项目/插件上下文快捷命令注册缝；逐条投递 + 未就绪 FIFO 排队与状态回执；PowerShell 专项与真机 TUI 验收；包级测试；评审闭环说明。
- **补做方案**：①新增 `spatial/src/spatial/terminal-commands.ts` 注册表（id/label/command/source project|plugin/pluginId/available(ctx)），命令来源解析当前 activeTask 所属项目配置或 `@buffin/plugin-api` 贡献，spatial 代码不写死 Buffin 命令；②实现 `TerminalCommandBar`（仅 connected+snapshot attached 后出现）与 `sendTerminalCommand`：`command+'\r'` 单二进制帧、逐条 FIFO、queued/sent/failed 状态；③加 ANSI/TUI（nvim 夹具）、LF/CR、PowerShell `\r` 专项测试与 terminal-view 包级单测；④窗口真机目视 ANSI/TUI 并跑 Windows suites；⑤在 PR 回复说明"硬编码命令删除、上下文注册为后续"的范围决策或直接补齐。
- **建议执行者**：核查代理明确该线当前无人在改，建议 Claude 在基于 4dad1a83 的独立 worktree/分支（如 `integrate/spacepro-terminal-quick-commands`）实现代码与测试，交 Codex 合入；真机/Windows 验收需用户窗口与授权。

### 补做 35 · 需求 #22 语音入口只开审批/操作确认卡、正确处理否定句、无 ASR 时禁用演示脚本 【部分】

- **出处编号**：CODEX#7（阻塞#6、应修#5）；核查 L69（`a702cc94`，`partial`，7 条缺口）。
- **证据（已核实）**：旧缺陷坐实（旧 `workflow-intents` 只检测含 approve 子串，"do not approve" 也提交；无 ASR 时播演示语音脚本并切页）；当前实现采用更保守设计：语音是 Composer 听写麦克风，文本只进草稿，发送与审批仍走显式按钮；旧语音命令解析与测试已删除；现有否定用例仅一条英文路由回归（合成 final→草稿、submit/respond 零调用）；浏览器无 SpeechRecognition 时麦克风正确禁用并显示 voiceUnavailable；审批写路径事实上统一。但验收原处方"语音只能打开审批卡 + 否定句正确处理"的正向形态未实现，也无否定优先解析器与中英否定单测；真机真麦验收为零（两次报告均合成语音）；PICO WebView 中 `hasNativePicoHost()` 恒真使 `voice.supported=true`，原生 SpeechRecognizer 不可用/报错时前端映射为通用"语音识别未能完成"而非"语音不可用并禁用"，`VoiceDictationController.kt` 无 Android 单测；动作注册表（含触发词）不存在（补做 29）；PR 未逐条记录阻塞#6/应修#5 处置。
- **缺口**：设计替代需用户确认；否定意图解析与测试；真麦验收；无 ASR 降级精度；动作注册接线；PR 说明。
- **补做方案**：①先请用户拍板：接受"语音=听写进草稿、写操作只由卡片按钮触发"的安全现状（则改写验收口径并补真麦/降级），或按评审原处方重建"语音指令→只开确认卡"；②若重建：新增纯函数 `voice-intents.ts`（否定优先，中英 do not/don't/never/不要/别/不准/拒绝 + 批准；否定→不执行或 Deny 卡；肯定 approve→仅 open-approval-card，严禁 resolveApproval），加完整单测；③建 `actions.ts` 注册表让按钮与语音共用，语音通道只允许 open-card/navigate/query；④修 PICO 无 ASR 降级（原生能力探测失败→voiceUnavailable 禁用）并加 Kotlin 单测；⑤窗口真麦说中英肯定/否定句留证。
- **建议执行者**：代码与测试由 Claude 接手（Buffin 各 worktree 干净、脚手架齐备、该线无人在改）；设计取舍需用户确认；真麦验收需用户佩戴或授权无头 QA。

### 补做 36 · 需求 #29 用户文档/代码注释/PR 描述诚实可照做（连接说明、失真注释、无出处标号、营销词、四段式 PR） 【部分】

- **出处编号**：CODEX#7（注释/文档/PR 描述意见）、AGY#60；核查 L75（`a707e520`，`partial`，7 条缺口）。
- **证据（已核实）**：六类注释失真与 CE-010/011/014、Cloud Crystal/calm/crisp/40+PPD、死常量 `SPATIAL_ERGONOMICS` 等修复已核实；PR#569 验证内容真实详尽、CI 全绿；但连接文档四项必备说明未齐：daemon ID 获取方法未写入中英 `docs/user/pico-space-pro.md`/`skills/buffin-spacepro/SKILL.md`；`BUFFIN_CORS_ORIGINS` 缺 spatial dev 5179 来源的具体配置（只有 desktop 5174 示例）；`apps/spatial/README.md` 缺"`/app.webmanifest` 显示 JSON 是正常清单"说明；PR body 未按 Summary/Limits/Dependencies/Verification 四段重组、无 Dependencies 清单与 attribution 尾注；营销词 "calm" 仍残留在约 15 处注释与一处测试描述；新用户 15 分钟安装路径不成立（release 0.4.2 不含 pico-apk，只能源码构建且前置繁重）；跨五仓 PR 与 persona/open-lark PR 均无四段模板与尾注、≥150 条 inline 评论未消化；kit 自定义 lint 规则 CE-001–CE-016 标注为 "Official PICO Counterexamples" 但仓内无官方标号映射，属"无出处标号"同类风险；`PROMPT_FULFILLMENT.md` 等已在 04:30 落盘但 PR 模板未制度化。
- **缺口**：Buffin 文档三补丁（中英镜像）；PR 模板/尾注跨仓落实；对外安装路径与 nightly；残留营销词；CE 标号出处。
- **补做方案**：①Claude 准备中英双语文档补丁（daemon ID、`BUFFIN_CORS_ORIGINS=http://127.0.0.1:5179,...`、webmanifest 说明）并过 `check-doc-sync`；②产出八段/四段式 PR 描述模板与可 `gh pr edit --body-file` 的 #569 模板（含真实 Limits/Verification 与 attribution），经授权交 Codex 应用或作为评论补丁；③清 "calm" 等残留营销词（含测试描述）；④CE 规则补官方文档对照或改称为本工具整理编号；⑤在各仓 PR 模板加媒体/隐私/对齐矩阵检查项（与补做 38/44 联动）。
- **建议执行者**：补丁与模板草稿归 Claude（独立分支/本 worktree）；Buffin 主检出与 PR body 归 Codex 单一写入；`gh pr edit` 需用户授权。

### 补做 37 · 需求 #48 真机上线级性能与稳定性（流畅/长列表/多窗口/增量同步/无崩溃） 【部分】

- **出处编号**：CODEX#7（3.4s 刷新实测）、CODEX#31、AGY#75；核查 L109（`a55eeb8c`，`partial`，9 条缺口）。
- **证据（已核实）**：Buffin 约 3.5s 全量刷新根因（无订阅+静默截断）已有真实增量订阅重构且修复代码在 03:57 装机包内（APK 含 model.sync/agent.events/git delta 标记、CI 全绿）；设备在线、性能探针 `motioncounter` 已装；kit 已有 `spacepro xr soak-test` 工具与 app-lifecycle 分支的 `spacepro app accept` 雏形。但三客户端均无真机性能采样入库（帧率 p50/p95、帧时间、PSS 趋势、冷启 TotalTime、同步延迟）；无 30 分钟连续 soak 报告（赛规 12-19 硬指标，T57 待办）；Buffin 修复后无同口径复测；Persona 12-03 三次 ANR（LaunchActivity 焦点 5s 超时，trace 在设备 procexitstore）无 issue/修复/复验，新包从未冷启；多窗口帧率/跨窗内存叠加无数据；无 LeakCanary/Perfetto/多轮 PSS 回落（Persona 峰值 748MB、HoloVoice 0.88GB、Neon 525MB+WebView，设备 MemAvailable 仅约 3GB 且有 LOW_MEMORY 杀进程史）；性能基线文档未入库；设备窗口与并行 QA 会话冲突未编排。
- **缺口**：性能/稳定性证据体系与当前 head 复测全缺；ANR 闭环；soak 流水线未产品化。
- **补做方案**：①Claude 把 `soak-test` 与 `app accept` 收敛为标准流水线（输入包名+SHA+脚本，输出 `soak.json`/`fps.json`/`startup.json`/`sync-latency.json` + 脱敏报告），用 Haiku 批量分析现有退出记录与 QA JSON 生成基线表；②申请 60–90 分钟独占窗口执行 30min×3 soak 与帧率/启动采样（三客户端 + 重点应用），含多窗口共存与长列表；③Codex 对 Buffin 订阅修复做延迟复测、对 Persona 三次 ANR 出修复与复验、加 LeakCanary/内存回归；④性能基线入各仓 `docs/device-evidence/perf-20261204/`。
- **建议执行者**：流水线/基线分析归 Claude；ANR/性能修复归 Codex；采样窗口与设备独占需用户排期。

### 补做 38 · 需求 #44 每个 PR 完整截图/VR 实机视频/中英说明/对齐与测试证据并随更新同步 【部分】

- **出处编号**：AGY#60、AGY#73、AGY#76、AGY#75；核查 L106（`a7f62606`，`partial`，10 条缺口）。
- **证据（已核实）**：04:00–04:13 实时核查 8 个在途 PR（kit#1、gazedrop#1、holovoice#1、netsight#1、neon#1、persona#21972、buffin#569、open-lark#4304）：没有一个 PR 满足"最新 VR 实机感交互视频"——仅 neon/gaze 各嵌 1 段视频且下载验证都是桌面录屏（gaze 视频与本地旧图标前 commit 实录 MD5 相同），其余 6 个 PR 零视频；本地 QA 库有完整乘坐/精剪/Parallax/SpaceProgram 素材但抽帧均为单目/桌面；5 个 Boulea7 PR 正文纯英文、persona 纯英文、open-lark 纯中文无英文段、buffin 仅 271 字中文摘要；8 个 PR 均无需求对齐矩阵；媒体与当前 head 系统性脱节（各 PR 截图 pin 旧 SHA，设备最终包已新 1–3 小时）；均无独立 Limits 小节；review 线程全来自机器人，五个 Boulea7 PR 当前 diff 上 282 条未解决线程（GraphQL 实测）；无 PR 模板/媒体 SHA 对应校验门禁。
- **缺口**：真机眼手媒体原料本身尚未采集（依赖补做 15 窗口）；PR 八要素模板与双语；媒体版本同步机制；线程 triage。
- **补做方案**：①先在验收窗口采集与当前 head 一致的真机截图/视频（补做 15）；②Claude 产出统一八段双语 PR 模板与"媒体必须标注 commit/APK SHA/采集时间/来源"的清单校验脚本（可入 spatial-lint/CI）；③为 8 个 PR 各生成对齐矩阵草稿（用本工作流 JSON 与 reviews/ 报告），经 owner 授权后更新 PR；④Codex 在提交波次中刷新媒体、补双语与 Limits、triage 282 线程；⑤把"每次推新 head 同步媒体"写入 PR 模板与 autosync 检查。
- **建议执行者**：模板/矩阵/校验脚本归 Claude；PR 正文与媒体上传归各仓 Codex owner（GitHub 写需授权）；真机素材需用户窗口。

### 补做 39 · 需求 #45 建立多视角、可重复的质量评审机制（UI/UX、交互、首上手、性能、安全 + 交叉评审 + 闭环入库） 【部分】

- **出处编号**：AGY#75、CODEX#5、CODEX#31、CODEX#33、CLAUDE#1、CLAUDE#3；核查 L107（`a19f2925`，`partial`，7 条缺口）。本轮工作流本身已实践 extract→merge→50 verify→8 refute 的对抗结构，同目录 `reviews/` 已有 8 份四视角合并评审（26 阻断/69 主要/278 次要）。
- **证据（已核实）**：在途 `wf_14981957` 做了 8 PR×4 视角（correctness/uiux/security/intent）并已落盘 `docs/handoff/reviews/`（含 README 跨 PR 归纳）；本工作流的 refute 成功推翻 7 条 done_weak、维持 1 条，证明对抗复核有效。但验收要求的"三个客户端各一份五视角（含独立性能视角）0–10 评分报告 + P0/P1 复现步骤 + 闭环签字"尚不存在；P0 修复无"清零复审通过"签字（Buffin 11 阻塞的独立实跑复审仍在补做 05）；评审记录在外部飞书租户//tmp/工作流 journal，GitHub PR 上零正式 review；评审 SOP/rubric/模板/交叉反驳环节未沉淀为仓库内版本化资产，换会话无法复用；真机与用户验收层缺失；范围外的四个 XR 应用与新仓 wordspace/meme-museum 评审未覆盖；缺少"独立会话对评审结论再交叉评审"的固定环节。
- **缺口**：五视角评分卡与客户端级报告；P0 闭环台账；评审资产入库与可重复 workflow 模板；性能/首上手专项；交叉评审固定化。
- **补做方案**：①Claude 把 `reviews/` 8 份 PR 评审补齐为三客户端（+四 XR 应用）客户端级五视角报告（每视角 0–10 分、P0/P1 表含文件:行/复现/证据/修复建议/钉 SHA），补派性能与首次上手 Haiku 专项；②把本轮 workflow 的 verify/refute 契约（任务书、StructuredOutput schema、映射方法、网关续跑）沉淀为 `docs/handoff/REVIEW_SOP.md` + 可复用 workflow 脚本/skill；③建评审闭环台账（发现→修复 head→复审→resolve）并回写 BOARD/MASTER_BACKLOG；④对补做 05 的 PR569 30 场景复审与 7 条推翻项的修复做交叉复核；⑤新仓纳入下一轮扇出。
- **建议执行者**：Claude 泳道主笔（Haiku 扇出 + Sonnet 复核）；Codex 负责修复路由；用户决定是否把评审结论作为 GitHub review 发出（需授权）。

### 补做 40 · 需求 #46 三客户端实践经验/踩坑/对接知识同步进 kit 仓库文档与 Agent skills 【部分】

- **出处编号**：AGY#73、AGY#71、CODEX#9、CODEX#21、CLAUDE#1；核查 L103（`a3b84d4b`，`partial`，10 条缺口）。
- **证据（已核实）**：kit 全分支 `git ls-tree` 无 `docs/clients/` 或任何 OpenLark/Persona/Buffin 专章；现有客户端内容仅 `AGENT_ONBOARDING_PLAYBOOK.md` 中 3–15 行提示；新 Agent 按 playbook 无法在干净环境部署三客户端（缺上游 clone URL 与正确分支：open-lark 特性分支 `483a1ea5`、persona `e8c195298`、buffin `4dad1a83`）；路径陷阱已实测（`~/Developer/open-lark` 是 main 运行克隆、无 provision 脚本；脚本只在 `~/open-lark` 特性树；one-click-setup 的 find_sibling_repo 会误命中）；文档声称的 `olk spatial`/spatial MCP 当前对现役环境不可用，照写会误导；排障知识（reverse 端口丢失、绑错 transport、protocol 7/32 mismatch、APK 无 NSD/相机致 LAN 发现/扫码不可用、真实鉴权 E2E 不可重复）未入 kit；客户端仓成熟 skill（openlark-spacepro 174 行、persona-spacepro 34、buffin-spacepro 39）未进入 kit `skills/`；T61 知识回灌在 MASTER_BACKLOG 为 P1 未完成；大量 handoff 产物只在 `claude/takeover-board` 分支未合 main；playbook 还有"Cookie 本地免密"错误措辞（实为 stdin 注入已认证 Cookie）与 6/7 款应用计数不一致。
- **缺口**：三客户端七要素专章（版本/构建/安装/配对/鉴权/矩阵/踩坑/CLI-MCP/真机验收）；skill 分发；onboarding 接线；排障库；公开默认分支可见性。
- **补做方案**：①Claude 在 kit 新分支新增 `docs/clients/README.md` + `OPENLARK_SPATIAL.md`/`PERSONA_SPATIAL.md`/`BUFFIN_SPATIAL.md`（七节模板，带 verified-as-of 日期/SHA/证据命令，消化 `OPENLARK_PARITY_MATRIX`、`AGENT_KILLER_LOOP_AUDIT`、`BUFFIN_PROTOCOL_DUAL_TRACK` 与本清单）；②把三个客户端 skill 以副本/摘要/强制引用接入 kit `skills/` 与 onboarding playbook，修正 Cookie 措辞与应用计数；③加 `check-client-docs` 脚本（链接/路径/分支 SHA 校验）；④把 `claude/takeover-board` 的 handoff 产物开 PR 合入 kit main（推送/开 PR 需授权）；⑤文档状态必须如实标注上游 PR 未合并/未真机验收，不写成"已完成"。
- **建议执行者**：Claude 泳道立即接手（素材齐备、不与 Codex 同树），Haiku 起草、Sonnet 事实复核；开 PR/合并需用户授权；上游状态变化由 Codex 线提供更新。

### 补做 41 · 需求 #50 50/119 条需求拆成可执行任务进看板、逐条对应证据、继续回扫全部提示词 【部分】

- **出处编号**：AGY#77、AGY#63、CODEX#1、CODEX#8、CLAUDE#4、CLAUDE#1；核查 L112（`add3b0d7`，`partial`，7 条缺口）。本文件即是该闭环在 Agent 客户端主题上的一环。
- **证据（已核实）**：119 条语料完整（AGY 82 + CODEX 33 + CLAUDE 4，grep 精确计数）；已有三份清单形态（私有 INTENT_MAP 91 条编号行、Codex 人工回扫 AGY 82 条、本工作流合并 50 条）；回扫→核查→对抗→补做的 workflow 此刻仍在高速运转（多个并行 wf）。但缺单一需求级权威台账（119/91/T01–T66/GAPS 行逐条 owner/状态/证据链接）；pico-trace-rsi 只对 115 条派验收员（refs 硬编码排除 CLAUDE#1–4），`PROMPT_FULFILLMENT.md` 等 Distill 交付物在 04:30 才落盘；看板发布管道曾被 `depth-2d3d.md` 真实序列号卡死（autosync 每 5 分钟 AUDIT FAILED，远端停在 `232b806`，18 项产物只在本地）——该序列号与 autosync 脱敏循环在 04:27 后已由原 lane 修复、本 worktree 审计 RC=0，但提交推送闭环需确认；T01/T04/T62/W29/W30/T17 等承诺产物仍缺；Codex 证据在 Downloads 未版本化易失；缺面向用户的逐条最终汇报。
- **缺口**：需求级台账与机器可读 owner；发布管道恢复与合 main；缺失交付物；后续三段会话提示词的继续回扫；用户级汇报。
- **补做方案**：①确认 autosync 转绿并把本批 GAPS/reviews/矩阵提交推送 `claude/takeover-board`、开 PR 合 main（需授权）；②建 `docs/handoff/REQUIREMENT_LEDGER_119.md`（或机器可读 JSON）：每条提示词编号 → 合并需求 # → 裁决 → 补做编号 → owner → 证据链接 → 状态，Haiku 从各 journal 起草、Sonnet 复核；③把 CLAUDE#1–4 纳入验收范围；④实现 T62 `scripts/sync-progress-board` 从 gh/git/adb 只读生成 `docs/PROGRESS.md` 三泳道；⑤继续回扫三段会话全部提示词（含本主题之外的 Games/Ideas/Connectivity 分册），发现遗漏立即开补做 workflow；⑥编排方向用户输出一份按需求逐条的中文最终汇报（完成度/未验证/需用户动作）。
- **建议执行者**：台账/看板脚本/汇报归 Claude 泳道（本接管步骤之后的下一棒）；Codex 保持其 PR/设备线单一写入；提交推送与开 PR 需用户授权。

### 补做 42 · 需求 #3 Persona/Buffin/OpenLark 三线并行、各有泳道与"已完成并真机验证"条目、证据链接 【部分】

- **出处编号**：CODEX#32（"并行度不够……做深一个方向就把另一些丢弃"）、CODEX#27、AGY#73、AGY#81、CLAUDE#1；核查 L59（`aba4320b`，`partial`，6 条缺口）。
- **证据（已核实）**：本轮工作流本身证明三线并行核查（50 条中三线主题约各占 1/3，35 份结果覆盖三线）；三个上游 PR 都在推进且 03:46–03:57 同批装机；Claude 版本化 `docs/BOARD.md`（W1–W32）与 Codex 的 Downloads 进度表（13 款产品行）并存。但不存在一个同时含 Persona/Buffin/OpenLark 三个独立泳道、每线有"已完成并真机验证"条目且链接 PR/提交/截图/视频的看板：BOARD 是工作流板且只在 `claude/takeover-board` 分支（main 不可见），全文无三线独立泳道；Codex 表在 git 外扁平、不链 PR 且已漂移（仍写旧包哈希）；三线最新 head 真机最后一环均未闭环（补做 14/15/17）；三个 PR 全部 OPEN/0 人工评审/未合并；119 条台账无统一"不做+理由"列。
- **缺口**：权威三线泳道看板；真机验证状态的严格四态（✅真机验证/🧪已装机待验/⏳进行/⛔阻塞）；证据索引；台账状态列。
- **补做方案**：①按补做 41 的 `sync-progress-board` 生成 `docs/PROGRESS.md`，设三线泳道，✅ 必须同时有设备 SHA 回执 + 交互证据 + PR/截图链接；②BOARD 顶部链接 PROGRESS 并纳入 5 分钟 autosync；③为每个完成项补 PR/提交/截图/视频链接（依赖补做 38 媒体）；④把本文件 49 条补做登记进看板并指定 owner；⑤开 PR 让看板在公开 main 可见。
- **建议执行者**：Claude 泳道实现生成器与看板（不碰 Codex 工作树）；Codex 提供 PR/设备状态事实；用户授权推送/开 PR。

### 补做 43 · 需求 #4 整改自主一条龙（构建/测试/截图/录屏/PR/CI/评审）+ 头显窗口约定与只读诊断边界 【部分】

- **出处编号**：AGY#60、AGY#80、CODEX#1、CODEX#19（"先保持当前画面，只做只读诊断"）、CODEX#25；核查 L53（`a67a3746`，`partial`，8 条缺口）。
- **证据（已核实）**：自主交付链在运转：Codex 主会话 1–2 分钟级提交、自跑 Gradle/测试/装机、维护 PR 与 CI、利用头显自然息屏完成非打断后台安装；本轮 Claude workflow 自主完成 50 条核查与对抗复核；但评审跟进未闭环（五个自有 PR 308 个 unresolved 线程含 netsight 2 条 High 安全项与 holovoice/neon P2 真实缺陷，无 triage 表）；Persona#21972 Draft/冲突/零 CI、OpenLark#4304 CI 红、Buffin#569 零评审；当前版本真机交互验收整体未做（需窗口）；交付清单分散在私有台账/未跟踪 backlog/PR 正文，无入库的"已验证/未验证"矩阵；Release 落后 head 14–22 小时且无签名 workflow；"约时间窗口"机制未产品化（`spacepro app accept`/device-smoke 未实现），用户三屏占用时验收仍靠临场拼凑。
- **缺口**：评审线程 triage 与修复闭环；三 PR 工程收口；统一交付矩阵；发布与 SHA 对账；窗口验收工具化。
- **补做方案**：①Claude 用 GraphQL 分页拉 7 个 PR 全部线程产出 `docs/handoff/REVIEW_THREAD_TRIAGE.md`（id/文件:行/钉 SHA/分类/处置），对 netsight 两条 High（旧 companion 宽授权、forgetHostSession 后 bearer 仍可用）与 holovoice/neon P2 出补丁建议；②按补做 05/16/17 收口三 PR；③落地 `spacepro app accept` 与 `DELIVERY_MATRIX.md`（逐客户端已验证/未验证）；④建 release 签名与 APK SHA 对账流程；⑤把"头显窗口申请模板 + 只读诊断红线 + 单一操作者"写入协作 SOP（本文件 0.4 可作起点）。
- **建议执行者**：线程 triage/矩阵/工具归 Claude；线程修复与 PR/发布归 Codex；resolve 线程/合并/设备操作需用户授权；窗口由编排向用户申请。

### 补做 44 · 需求 #5 眼手输入（凝视+捏合）为第一交互范式、简洁优雅、首次进入即懂 【未核查】

- **出处编号**：AGY#60、AGY#72、AGY#76、CODEX#11；核查代理 `a1e2d5aa914b889d5` 在 L27 failed（网关 502；转录 176 行），末段已发现设备三包版本落后 HEAD 并开始查眼手交互实现与 NetSight 新手向导。
- **证据（旁证交叉）**：多份核查一致表明眼手维度是最大未验面：QA 自动化全部走无障碍节点/adb input/深链，没有一条真实凝视+捏合视频（补做 15 G2）；GazeDrop `GazeSpatialTrackingController` 与 Agent 上下文交接已写但无主入口引用（死代码/未接线），设备 `EYE_TRACKING` 授权=false（#49 G3）；NetSight Manifest 仅 INTERNET、眼/手/空间授权缺失，`SpatialTrackingController` 用 runCatching 静默降级，凝视驻留实际依赖系统指针（#49 G4）；OpenLark/Persona/Buffin 的凝视热区（≥60dp）、捏合撕窗、控制器舒适度均自述待佩戴；`VISUAL_REVIEW.md` 与 reviews 指出触控目标/眼动命中率待核实；用户原始诉求"第一次进入就知道干什么、移除无意义按钮和功能堆砌"在三客户端当前版本无用户复核记录。
- **缺口**：本需求核查缺失；眼手交互的真实实现深度（系统凝视捏合 vs 原始 Eye/Hand Provider）与真机可用性未知；首次上手流程/信息架构未按"简洁"验收；无佩戴评分。
- **补做方案**：①重跑 #5 核查，逐客户端画"首次进入 3 分钟路径"与眼手输入锚点（系统射线/捏合事件、热区尺寸、反馈、降级到手柄/触摸）；②接线或删除 GazeDrop 死控制器、补 NetSight 权限与运行时申请（补做 49）；③按视觉/交互评审精简入口（每屏一个主行动、移除 Demo/调试入口）；④窗口内由用户佩戴完成首次上手走查并打分（与补做 15 同窗口，优先验凝视捏合导航与捏合撕窗）；⑤把眼手交互 checklist 纳入 `app accept` 与 spatial-lint（命中尺寸/反馈）。
- **建议执行者**：核查与 checklist 归 Claude；眼手代码接线/精简归 Codex 各仓；佩戴验收与"是否简洁"的最终判断归用户。

### 补做 45 · 需求 #6 视觉风格统一对齐 liquid glass/毛玻璃与 Apple/OpenAI/Anthropic 纯白语言 【部分】

- **出处编号**：CODEX#1（"浓浓的 AI 味道、花里胡哨……对齐官方 liquid glass 或毛玻璃、简洁纯白"）、CODEX#2、CODEX#3、CODEX#5（"毛玻璃不应有边框；边框应是反光透明的；不要黑色线条；要打光；用 Blender"）；核查 L61（`a7bbd258`，`partial`，7 条缺口）。
- **证据（已核实）**：探索充分但嫁接未做：`pico-design-lab/glass/` 有 a-visionos/b-paper-white/c-liquid 三套完整四层玻璃规格（HTML 稿）与 Blender 双光渲染；GazeDrop GlassEdge 反光边方向正确；但三客户端 + 四自研应用各有 token 方言（GazeDrop 两套、HoloVoice `--sp-*` 青、NetSight `--ns-*` 双主题且默认 CYBER 青/琥珀霓虹描边+AGSL 扫描线直接违反要求、kit 示例 SpatialTokens 与 pico-design-lab 候选共 5+ 方言），无共享 token 包/生成器/漂移校验；统一 GlassSurface 组件不存在；新设计只有 Mac 浏览器渲染图、无头显实拍/录屏、无用户选型批准；NetSight 赛博默认主题与 GazeDrop Kiroshi 品牌/六轮图标竞赛成果未导出进仓；用户购买的 `Boulea7/affectui-components`（116 组件）在所有项目零引用、本机无克隆；在途 8 PR 均未承载该设计系统（kit#1 含材质对照但混杂大量改动且未合并）。
- **缺口**：设计选型冻结与 `GLASS_DESIGN_SYSTEM.md`；单一 token 源 + CSS/Kotlin 生成；跨仓嫁接 PR；真机透视光照评审；affectui 引入；营销味清理。
- **补做方案**：①Claude 泳道组织三候选评委打分（材质真实感/纯白契合/透视对比/眼手规范/可落地），冻结 v1（建议 c-liquid 或 a-visionos），写 `docs/design/GLASS_DESIGN_SYSTEM.md`（色彩/玻璃四层参数/字号阶/间距/圆角/60dp 热区/动效/z 层/暗色与 reduced-motion 降级/中文默认字体）；②建 kit 共享 token 包与 CSS/Kotlin 生成脚本 + 漂移测试；③在独立 worktree 向六仓提嫁接 PR（先 Persona/Buffin/OpenLark 三客户端），NetSight 默认主题改回浅色玻璃；④克隆并评估 affectui-components，按许可引入可用组件；⑤Blender 材质/光照资产入库；⑥窗口真机拍玻璃效果并由用户选型确认。
- **建议执行者**：设计系统定稿/token/嫁接 PR 归 Claude 泳道（BOARD W11/T14 已是其 P0）；合入在途分支与重建装机归 Codex（单一写入者约定）；选型与真机评审归用户。

### 补做 46 · 需求 #7 深度打磨并复用现成精美组件/素材/icon/照片（affectui、GitHub 优秀案例与 skill、Blender 3D） 【未核查】

- **出处编号**：CODEX#2、CODEX#3、CODEX#5；核查代理 `a14e4e3b8388a467a` 在 L41 failed（网关 502；转录 190 行），末段正在核查 affectui-components 仓库本身、本地克隆与引入情况。
- **证据（旁证交叉）**：#6 核查已确认 affectui-components（用户购买的 116 组件库）在所有项目零引用、本机无克隆；pico-design-lab 在非 git 仓库外临时目录；Blender 双光渲染有产出（kit PR#1 含材质对照）但 3D/材质内容是否进入三客户端真实视图未核；#8 对抗复核确认 icon 复用在代码与装机包层逐字节落地（补做 47）；各仓有大量精美素材但复用机制与"调研 GitHub 优秀案例和好用 skill 并自行安装使用"无台账。
- **缺口**：本需求核查缺失；组件库引入、优秀案例/skill 调研安装、Blender 资产管线三项均无验收结论；与补做 45 设计系统强耦合。
- **补做方案**：①重跑 #7 核查并产出"可复用资产清单"（affectui 组件许可与适配、GitHub good cases（WebSpatial/visionOS）、已安装/可安装 skill、Blender 源文件与渲染资产）；②把 affectui 接入设计 token 与三客户端组件层（先试点一个玻璃面板）；③建立 `docs/design/ASSET_PIPELINE.md`（Blender→glTF/纹理→仓内 assets→构建校验）；④把调研结论与 skill 安装记录入 kit；⑤与补做 45 同一嫁接批次验收。
- **建议执行者**：核查与资产清单归 Claude Haiku；组件嫁接与 Blender 管线归 Claude 设计泳道 + Codex 合入；购买组件的许可/取用由用户确认。

### 补做 47 · 需求 #8 复用 OpenLark 官方 icon 与各仓库自带 icon、禁止自绘 【推翻】

- **出处编号**：CODEX#9、CODEX#26；核查 L89（`a15d5ab2`，`done_weak`，7 条缺口，核查代理自称已字节级复核）；refute L118（`a8ee313b`，`upheld=false`）。
- **证据（已核实，核心属实）**：怀疑论者独立重新 pull 三个在机包并逐文件 md5 比对，确认图标复用在代码与现装机包两层真实落地：OpenLark 装机包内 `openlark_dock_icon.png` 与 PR 源、`/Applications/Open Lark.app` 的 `icon.icns` 内嵌 512 PNG 逐字节相同（旧蓝色自绘纸飞机已被官方橙鸟替换，提交 `ccf2ed872`）；Persona 装机图标与 persona 仓源及 macOS AppIcon 同一白色幽灵吉祥物、provenance 可追溯；Buffin 装机图标与 v32 工作树源、桌面 `icon.icns` 1024 层同源；四个 Boulea7 项目 + kit 示例现装机图标均与各自 HEAD 源逐字节相同。即"禁止自绘/复用官方 asset"的实质要求成立。但验收闭环缺口成立：①PR 缺新旧图标对比图（仅 GazeDrop#1 正文有完整前后对比；OpenLark/Buffin/Persona/holovoice/netsight/neon/kit PR 均无，Persona 仓 CLAUDE.md 明确要求 before/after 入 PR 也未遵守）；②HoloVoice 前台服务通知小图标仍用系统通用 `ic_btn_speak_now` 而非仓库品牌单色 glyph（唯一有原生通知的应用）；③缺头显桌面/3D Dock 真实场景清晰度证据（PackageManager 离屏探针自记 `physicalThreeDimensionalLauncherSceneCaptured=false`，OpenLark PR 自认 Dock 实拍待佩戴）；④七个相关 PR 全 OPEN 未合并、persona 冲突零评审、OpenLark 图标提交只在 PR 分支（main 连对象都没有）；⑤部分 adaptive icon 无 monochrome 层；日常 macOS Buffin.app 42.1.0 仍是通用 Electron 图标；原声称的装机哈希时效在核查时点已被并行重装刷新（图标 md5 不变，结论不受影响）。
- **缺口**：PR 对比媒体；通知品牌图标；真机 Dock 证据；monochrome/macOS 图标；PR 合并。
- **补做方案**：①把 OpenLark/Buffin/Persona 三张本地新旧对比图作为 PR 评论/正文补发到 #4304/#569/#21972（复用 GazeDrop 模式），其余四 PR 补对比；②为 HoloVoice 前台服务提供仓库品牌单色 small icon 并替换系统图标、加资源测试；③用户窗口补真实 PICO 桌面与 3D Dock 图标照片/截图（含深浅色/小尺寸）；④补 adaptive monochrome 层与 Buffin macOS 打包图标；⑤随各 PR 闭环推进合并。
- **建议执行者**：对比图整理与 PR 评论草稿归 Claude（Haiku 可做图像比对）；HoloVoice 通知图标与各仓资源修改归 Codex；PR 发布评论需授权；真机 Dock 拍摄需用户窗口。

### 补做 48 · 需求 #9 成熟产品完整度：i18n（默认中文/中英双语）、完整动画反馈、状态处理与细节打磨 【部分】

- **出处编号**：AGY#75、AGY#60；核查 L63（`aaa712d3`，`partial`，11 条缺口）。
- **证据（已核实）**：Android XML 键对齐手工抽查齐备（HoloVoice 163/163、NetSight 41/41）；OpenLark 主仓有 16 语言 i18n 体系；但无可重复 i18n 门禁（CI/spatial-lint 无硬编码扫描与键 parity 测试；GazeDrop 存在 320 行零引用的 `GazeDropStrings.kt` 死表与 148 处内联 `locale.text` 双体系漂移；Neon 画布硬编码中文）；GazeDrop Android 无 Compose 动画 API/无触觉、进度条宽度无补间、关键操作缺 haptic、雷达 shader 层零调用死代码；NetSight PR#1 入口收窄为 ComputerPanel 且 manifest 权限从 6 条删到仅 INTERNET，使 1708 行 MR 旗舰 HUD/AGSL/眼手成为不可达死代码并回归已发布 v0.2.0 的空间能力（Cubic P1 指出多播锁/眼动权限删除破坏 LAN 发现）——方向决策 T40 未做；Persona/Buffin/OpenLark PR 的 CI/评审/真机缺口同前；真机流畅度证据整体缺失；装机版本滞后 head 1–3 小时；315 条自动评审评论中 HoloVoice 错误态在 Galgame/飞书模式不可见（P1）、通知权限申请被移除、GazeDrop 跨传输进度串显/Back 退出锁定、Neon forced-colors 等 P1–P3 未 triage；细节残留（GazeDrop Web 分隔符对比 3.4:1 不达 WCAG AA 4.5:1、Neon 无手柄震动/固定 foveation、kit 示例开关无触觉）；全部 APK 同一 debug 签名无 release 基线。
- **缺口**：i18n/动画/触觉/无障碍门禁；NetSight 旗舰回归的路线决策；评审 P1 消化；真机打磨验收；release 签名。
- **补做方案**：①Claude 在 spatial-lint 加 `I18N-KT-LITERAL` 与 `I18N-PARITY` 规则并为各 Web/游戏端补键 parity 测试、接入各仓 CI；②清理 GazeDrop 死表/死代码、补进度补间与关键操作 haptic、修 WCAG 对比；③用户/owner 对 NetSight T40 路线拍板（保留 MR 旗舰则恢复权限与入口并修 403 误清配对，见 `reviews/netsight-1.md` B1）；④Codex triage 并修复机器人评审 P1–P3；⑤窗口做细节走查与流畅度采样（补做 37）；⑥建 release 签名/版本策略。
- **建议执行者**：lint/parity 门禁与死代码清理补丁归 Claude 独立分支；各仓功能修复与装机归 Codex；NetSight 路线与 release 签名需用户决策/授权。

### 补做 49 · 需求 #49 技术形态体现 PICO Space Pro 原生特点（WebSpatial/React + PICO Spatial SDK 壳、多窗口/空间面板/3D 实体/凝视捏合/深度透视） 【部分】

- **出处编号**：AGY#56、AGY#60、CODEX#11、CODEX#26；核查 L108（`ad386ec4`，`partial`，10 条缺口）。
- **证据（已核实）**：路线与官方基线兼容：设备 `com.pico.spatial.runtime` 6.3.0、`com.picoxr.webapp.runtime` 1.0.0 在；7 个客户端凌晨都有新构建并装机；Persona/Buffin/OpenLark 采用 Web 技术 + 原生壳（WebView 网关/Compose 原生层/双 WindowContainer），GazeDrop/HoloVoice/NetSight 有 Compose 原生空间代码，Neon 走 WebXR（跳 PICO Browser）。但缺统一的"空间能力使用清单 × 真机演示证据"矩阵（散落 4 份参赛 kit、各 PR 正文与 `OPENLARK_PARITY_MATRIX`）；当前版本真机空间三能力（多窗口同屏+凝视捏合+一项独有能力）录像/签收缺失；三个"声称能力未通电"点：GazeDrop 眼动控制器未接线且 EYE_TRACKING 授权 false、NetSight 缺 EYE/HAND/SPATIAL 权限且静默降级、HoloVoice MR 锚定字幕只有合成语料/手机回执缺真人多声源佩戴验收；Neon 未走 PICO Spatial SDK 多窗口壳（WebXR transient-pointer 需 OTA，8 秒采样会话模式 none）；PR/CI 闭环与媒体短板同补做 38；比赛时间风险（Space Program 线下测试期 12-04–12-18、提交截止 12-19 09:00、金陀螺 12-06），仅 GazeDrop 有参赛移交草稿且候选版无 30 分钟 soak、报名需本人手机号与 COI 合规（用户为企业员工）；新仓 wordspace-xr/meme-museum-xr 未纳入矩阵。
- **缺口**：空间能力矩阵与每客户端中英清单；未通电能力修复/删除；真机空间演示；Neon 路线；参赛合规与交件。
- **补做方案**：①Claude 建 `docs/SPATIAL_NATIVE_ACCEPTANCE_MATRIX.md`（客户端/HEAD/CI/包 SHA/路线/多窗口容器/眼手实现点与授权状态/独有能力锚点/vs 2D 增量/官方 good case 对照/真机证据/签收）并生成可贴 PR 的中英空间能力清单；②Codex 接线或删除 GazeDrop 控制器、补 NetSight 权限与运行时申请并 `dumpsys package` 验证、补 HoloVoice 真人多声源验收、评估 Neon 多窗口壳路线；③窗口录每客户端"多窗口+凝视捏合+独有能力"片段；④按比赛截止倒排交件包（同版 soak、脱敏媒体、报名/COI 由用户本人完成）；⑤把 wordspace/meme-museum 纳入下一轮矩阵。
- **建议执行者**：矩阵/清单归 Claude；原生能力修复归 Codex；佩戴验收与参赛报名/合规归用户；时间敏感项建议立即排期。

---

## 3. 做了但不够好（对抗复核维持的 done_weak）

### 需求 #14 连接状态机健壮、失败即断开禁写、不静默回退 Demo 【done_weak，refute upheld=true】（第 3 节唯一条目）

- **出处编号**：CODEX#7（阻塞#5、复用指导#1）；核查 L65（`a9adeee3`，`done_weak`，5 条缺口，owner_hint 建议新增 reconnect-state-transition 测试推 PR#569）；怀疑论复核 L114（`a529413f`，`upheld=true`）。
- **已核实为真（独立复证）**：Buffin 空间端连接状态机已按评审处方重写：`App.tsx` 在 `liveHandle===null` 时整体返回 `EmptyConnectCard`，工作台与连接 Sheet 位于闸门之后不渲染；mutation 层 `handle===null` 直接返回；`resolveApproval` 区分 `send_failed`/`already_settled`；`use-connection.ts` 七相状态机，直连与原生桥均经 daemon-adapter 真实握手 + 凭据挑战 + `expectedDaemonId` 校验，失败置 error/unpaired、handle=null；全 src 无 `createDemoWorkbench`/demo-fixture 运行时引用（仅测试禁用断言命中）；ConnectionSheet 已无 token/Demo 模式。怀疑论者还找到并逐行读了 QA 目录下的 `recovery.cjs`（183 行 Playwright）+ `refused-identity.mts`：用 APK 内未改动生产 bundle + 真实协议 32 隔离 daemon + 只读 SQLite（44 表 SHA 前后比对）完整执行"真实待审批 Allow/Deny → 换电脑提交身份不符邀请 → 协商 identity 拒绝 → 界面落连接错误、审批按钮脱离 DOM 且点击抛错 → 失败期 44 表零变更、wire 零 mutation → 正确重连后同一审批恢复"，`evidence.json pass:true`、pageErrors=[]；目标测试 19/19 通过；PR CI 全绿；在机包解包确认含同一闸门且无 Demo 残留。验收五条（断开+写禁用、daemon 侧无模拟审批、正确凭据恢复 live、状态可见、状态转换自动化测试）在实质层面均满足。
- **残留不够好项（不推翻裁决，但应补做）**：
  1. `recovery.cjs` 是 Downloads 下的一次性 QA 脚本，**未入库、不进 CI**；仓库内 `connection-ownership.test.tsx` 仅 3 个句柄竞争用例，闸门在 `spatial-v2.test.ts` 只有源码字符串断言——应把状态转换沉淀为 `apps/spatial` 持久化集成/浏览器测试（或把 recovery harness 纳入 browser tier），锁住阻塞#5 回归（与补做 07/33 同一批）。
  2. 该转换的**真机端到端**（真实 Kotlin `BuffinConnectionManager.pairWithInput` 失败 → WebView 事件 → 闸门）未在 PICO 上执行；现有真机证据是 QA32 协议 32 配对收发与 JVM 配对替换测试；需在不打扰三屏的窗口补一次脚本化真机转换复核（并入补做 15）。
  3. 字面"新连接验证成功后才替换旧连接"在 Web 控制器层实现为"先 dispose 旧句柄并置空再握手"（安全结果等价：尝试期即落连接卡、失败必断开、写物理不可达）；原生登记层确为验证成功后才替换；若追求与评审改法字面一致，可改为新握手成功后再替换旧句柄。
  4. PR#569 仍 OPEN 未合并、零 GitHub 评审；合并前应把回归测试并入该 PR 或紧随修复提交（并入补做 05）。
  5. 复核同时纠正了原证据包第 9 条"无转换复现/无专用测试"的错误结论（证据存在于 12-03 QA 目录），并提出 3 项非阻塞加固建议；证据引用应以复核后的位置为准。
- **建议执行者**：测试入库与字面顺序调整归 Codex（#569 单一写入者）或 Claude 出补丁交 Codex；真机转换复核由授权 QA worker 在用户窗口执行；合并归用户。

> 说明：其余 7 条 `done_weak`（#8、#19、#25、#27、#28、#42、#47）经 refute 判定完成声明不能按验收标准维持，已全部进入第 1 节补做（补做 47、07、06、12、13、02、01）；它们的"代码底座为真"部分在各条证据中保留，补做不返工真底座。

---

## 4. 无法核实 / 未核查登记

### 4.1 15 项需求没有核查结果（核查代理网关失败）

以下需求的核查代理在返回结构化结论前因本机推理网关故障（`502 upstream unavailable` 或 `ECONNRESET`，网关为本地回环推理代理）中断，journal 中只有 `failed` 事件、没有 result。任务提示词与合并清单逐字对应关系已由代理转录中的"需求："原文精确确认（全部 exact），不存在错配：

| 需求 # | 主题 | 失败代理 | journal failed 行 | 中断前已完成的勘察（转录末段） |
|---:|---|---|---:|---|
| #1 | 三客户端生产级整体水准 | `a1ff3121af489455b` | L37 | 已确认真实数据面、Buffin PICO-QA 任务与 QA 工作区，追查真机产物与隧道 |
| #2 | 原生安装包并装真机 | `a8b23e3143789a450` | L31 | 各仓高频提交勘察；全局搜 12-03/04 录屏与真机验收文档 |
| #5 | 眼手输入第一范式 | `a1e2d5aa914b889d5` | L27 | 发现设备三包版本落后 HEAD；开始查眼手实现与 NetSight 新手向导 |
| #7 | 组件库/素材/Blender | `a14e4e3b8388a467a` | L41 | 已确认需求原文，正在核查 affectui-components 仓库与本地引入 |
| #10 | 自动发现三类 Agent | `aa797387502fea19f` | L51 | 已确认三类 Agent 模型真实 live，正查 sessions/history 与 cwd 端点 |
| #11 | 与真实 Agent 会话交互 | `ab4047c4587686c47` | L29 | 已定位意图台账并读取私有笔记目录 |
| #12 | 免手动配对接入已有部署 | `a75c80d2a096254d7` | L49 | Persona auto-pair dry-run 全绿（Hub 健康、run-as 可用、两端口待建）；正在跑 Buffin dry-run |
| #13 | 配对加密与身份核验 | `aa29126aa488a4d47` | L25 | 已取评审原文，定位阻塞#9 与复用指导#6，查 SWEEP 清单与 git 状态 |
| #15 | 多窗口继承同一连接 | `ac95b899d36f59c91` | L35 | 确认 v32 分支领先 main 76 提交；全局搜多窗口连接出处与实现 |
| #16 | 有线无线链路对齐 | `ad9247e07dc1a8ace` | L23 | 刚开始勘察目录/git/GitHub issue |
| #17 | 本地网络发现列表 | `a9ed2b16275a93cd3` | L33 | 已确认 NetSight 雷达无哈基米/Antigravity 专属服务；追查 uidnetprobe 与 mDNS 注册表 |
| #18 | 实时订阅按需加载 | `a942fa9b12d1b16b8` | L39 | 已发现 `model-sync-store.ts`/`use-live-subscriptions.ts`，追溯历史与实现 |
| #20 | 写操作结果真实一致 | `a97001a630c19f10c` | L43 | 已定位 CODEX#7 出处，用 outcome 特征词定位评审与实现 |
| #21 | 审批语义共享契约 | `ae80d3ffe23654615` | L45 | 刚开始盘点仓库与出处 |
| #24 | 面板/动作注册架构 | `a4f953049f56e31a2` | L47 | 刚开始盘点目录与 CODEX#7 出处 |

重跑建议：①降并发（建议 4–8 个/批）并给每个核查代理要求把 StructuredOutput 增量写入 `/tmp/claude-takeover/verify_rerun/<req>.json`，避免网关故障丢失全部结论；②遇 502/ECONNRESET 指数退避或从代理 transcript 续跑（这些代理的勘察结果可作为输入）；③优先重跑 #10、#11、#12、#13、#21、#24（P0/P1 核心链路），再跑 #1、#2、#5、#7、#15、#16、#17、#18、#20；④重跑结果回填本文件映射表与对应补做条目的"证据"。本轮工作流中提取阶段另有 1 个代理（`ad9fe2defd1262cb1`）同样因 ECONNRESET 失败，但提取由第二个代理成功完成、50 条清单完整，不影响本文件；写入代理（`a3341445c6be26e66`）因输出流截断失败，本文件即其接管产物。

### 4.2 需用户/硬件/外部条件才能核实的格子（已在各补做条目中展开）

以下事项不是"需求不存在"，而是本轮只读约束、头显被三屏/并行会话占用、需用户本人授权或外部依赖导致最后一格证据无法取得，统一登记以便排窗：

- **头显佩戴窗口（合并一次 45–60 分钟）**：三客户端当前 head 的冷启动/前台渲染、凝视捏合与手部交互、真实麦克风中英语句、多窗口/3D 容器走查、30 分钟 soak、真机录屏与用户试玩评分（补做 04/08/14/15/37/44/49）。用户此前明确"我还在用，保留三屏"（CODEX#25），任何 `am start/input/screenrecord/install` 必须先获当次授权与时间窗；窗口内单一操作者，禁止多代理并发设备写。
- **真实账号与写操作授权**：OpenLark Owner 会话注入/飞书扫码官方登录/第二账号、授权发送测试消息（补做 17/19/20/23/24）；Lark 数据全程只读的边界已核实，但发送腿从未执行。
- **外部写与发布决策**：三个上游 PR 的 rebase 推送、CI 触发、PR 评论/评审 resolve、转 Ready、合并；NetSight/Persona 泄露媒体的替换、tag/release 处置与历史清理（补做 01/02/16）；kit 看板分支开 PR 合 main（补做 41/42）；release 签名与商店/比赛提交（Space Program 截止 2026-12-19 09:00，金陀螺 12-06；报名需本人手机号与 COI 合规核查）。
- **跨机/网络/硬件**：Windows 主机上 Buffin 新 head 全场景与 PowerShell 签收（补做 05/31）；有线/无线/弱网对照与 Tailscale/跨网方案（网络改动需单独授权且避开在用通道）；拓展坞 DP/HDMI、手柄/腰带 Day-1、S60 抢麦长稳等物理验收在 `GAPS_connectivity.md` 主笔，本文件只承接三客户端软件侧。
- **企业合规**：用户所在企业租户的飞书数据能否进入公开演示素材、公开 PR 截图的合规口径，需用户本人确认；本文件与本仓审计不含任何企业内部材料。

---

## 5. 建议执行顺序（供编排下一棒使用）

1. **0–2 小时（不占头显、先止血与解锁）**：处置补做 01/02 的两处在线媒体泄露（替换/更正/扫描脚本）；确认 zero-leak 与 autosync 转绿并提交本文件与 `reviews/`；重跑 15 个缺失核查中的 P0 六项（#10/#11/#12/#13/#21/#24，Haiku 低并发 + 结果落盘）；Claude 出媒体 OCR 门禁、i18n 门禁、环回安全基线、三客户端文档专章与需求台账草稿。
2. **第 1 个头显窗口（45–60 分钟，用户授权）**：合并执行补做 04/08/14/15/37/44/47/49 的真机证据采集——三客户端真实主旅程、眼手交互、真麦、多窗口/3D、性能采样、截图视频、Dock 图标；单一 QA worker 操作、全程录屏、脱敏 JSON 入库。
3. **并行代码收口（Codex 单一写入者 + Claude 独立补丁）**：Buffin#569 的 Z1/Z2、安全动态测试、作用域 E2E、终端快捷命令注册、语音意图、Android CI、协议双轨、3D/USB 复测（补做 05/06/07/13/26/27/28/29/33/34/35）；Persona#21972 rebase/CI/错图/双语/Needs-You 桥/ANR（补做 16/21/22/37）；OpenLark#4304 删 Demo、CI 红、总线鉴权、官方登录三路径、真实 E2E、spatial 接入现役 Agent（补做 17–25）。
4. **复审与闭环**：Claude 新 Workflow 对 #569 30 场景与 7 条推翻项修复做独立复审，五视角评分报告与评审台账入库；P0/P1 清零后由用户决定三个 PR 合并与对外演示；按补做 39/40/41/42/43 把机制、文档、看板、台账、汇报固化进 kit main。
5. **时间敏感**：12-06 金陀螺、12-18 线下测试期结束、12-19 09:00 Space Program 提交截止；参赛交件（同版 soak、脱敏媒体、报名/COI）需在窗口验收后立即倒排。

> 本文件由工作流接管步骤基于 `wf_bed5e060-524/journal.jsonl` 与各代理转录整理；机器可读全量数据（含每条 evidence/gaps/redo/owner_hint 与 refute counter 原文）在仓库外 `/tmp/claude-takeover/gaps_agent_clients.json`。所有结论以核查时点（2026-12-04 03:35–04:40 CST）的只读证据为准；上游 PR 与设备状态在补做时需重新核对。
