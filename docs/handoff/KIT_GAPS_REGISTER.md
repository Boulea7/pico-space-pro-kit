# 缺口登记册 / Knowledge Gaps Register

> 任务 T34（分区 E）：把泳道六册 GAPS 缺口分析（`GAPS_connectivity`、`GAPS_kit-cli-docs`、`GAPS_ideas-ecosystem`、`GAPS_own-apps`、`GAPS_games-clones`、`GAPS_agent-clients`）与意图缺口 Q36–Q40 去重、脱敏、归并为躯干可维护的登记册。原始分册含大量本机路径、泳道分工与快照数字，保留在泳道分支 `claude/takeover-board`；本登记只保留跨轮次有效的缺口结论、仓内证据指针与 KIT_BACKLOG 任务映射。
>
> 状态口径（相对 E 分支 `claude/kit-E`，2026-12-04 第二轮）：**已入库**＝E 区已把规范/台账/矩阵/门面落入主干文档；**在途**＝对应分区任务已在待办表且由 A/B/C/D/F 工作树并行处理；**用户窗口**＝需真机/授权/账号，Agent 不代勾（U1–U10）；**阻塞**＝依赖用户提供信息或外部写授权。
>
> 2026-12-04 集成分支 `claude/kit-iterate` 合并 A/B/E 三区并完成跨区装配后，本登记第 1–3 节中 A/B 区已交付项（T05/T16/T17/T36/T37/T40/T42/T44/T46/T47/T50/T51/T52/T55/T56/T60/T62 与 T18/T38/T39）的状态已按合并树实测刷新；真机与外部授权项仍保持用户窗口/阻塞口径。

## 1. 连接、无线与设备链路

| 缺口 | 持久结论（脱敏） | 仓内证据 | 映射任务 | 状态 |
| --- | --- | --- | --- | --- |
| 麦克风抢占与护麦长稳 | PICO Connect `ps_server` 重连会抢默认输入并硬件静音外接 USB 麦；`spacepro mac audio-guard` 零轮询守护已实现；20 次重连/拔插演练、重启后默认设备断言、真人会议收音仍未做 | [`PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) §1.2、[`MAC_WATCH_1PASSWORD_UNLOCK.md`](../MAC_WATCH_1PASSWORD_UNLOCK.md) | T?（mac 能力已在基线；演练属 U3）、T57 守护加固（F） | 工具已入库；演练用户窗口 |
| 投屏方向/镜像三点签收 | 历史投诉归因飞书本地自视镜像（接收端正向），OBS 场景无 flip；缺「头显视野→FLV→会议接收端」L/R 三点签收与回归清单 | [`CAST_SAMPLE_CHECK.md`](../CAST_SAMPLE_CHECK.md)、坑库 §3.8 | T19（F 脚本）、T? cast orientation（B 区后续）、U3 | 检测命令已入库；签收待窗口 |
| 投屏画质量化 | FLV 文字可读性、码率/帧率/延迟 A/B 与推荐档未采 | [`CAST_SAMPLE_CHECK.md`](../CAST_SAMPLE_CHECK.md) | T18/T19、U3 | 待真机 |
| 6 GHz / WiFi7 串流 | 国行变体 6 GHz 信道表为空（CN 地区码/射频限制）；现环境 5 GHz 160 MHz 对应官方 600 档；6 GHz 真验证需海外设备/AP/合规地区；600 Mbps 受控负载 A/B 未做 | [`WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md) | T40（B 桥诊断）、官方工单（U6） | 结论已入无线文档；实测待条件 |
| 断网系统能力矩阵 | 三场景（S1 断外网留 LAN / S2 飞行模式仅 USB / S3 重启冷测）矩阵原缺失，冷测清单全空 | [`OFFLINE_OS6_MATRIX.md`](../OFFLINE_OS6_MATRIX.md)（T54 新建）、[`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) | T54（E，已完成文档）、采集脚本 T19/F、冷测 U3 | **文档已入库**；冷测待窗口 |
| Root 生命周期 | 锁机零售判定 `locked_retail` 与只读 root-check 已在；T42 安全方案包（双闸门/备份清单/回滚步骤）已入库 `internal/system/root_plan.go` 并注册 `system root-plan`；无公开解锁工具 | [`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../BUILTIN_TOOLS_AND_ARCHITECTURE.md)、[`PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) §2.6/§2.7 | T42（B，已入库）、T43（F 脚本加固） | 方案包已入库；真机 root 执行与 T43 脚本待用户当场授权/ F 区 |
| 重启归因取证 | 一次自动重启与 Microdroid 强拉看门狗相关（已入坑库 §3.7）；历史两次重启日志已轮转，无归因结论；缺只读取证脚本 | 坑库 §3.7、[`BUG_REPORTS.md`](../BUG_REPORTS.md) | T?（F 取证脚本）、T32（E 已入条目） | 条目已入库；脚本/采集在途 |
| 局域网发现 | mDNS/SSDP 在 AP 隔离、绑定接口、macOS 本地网络权限下可能不可达；优先 tailcat/adb 环回，mDNS 作原生发现 | [`WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md)、[`OFFLINE_OS6_MATRIX.md`](../OFFLINE_OS6_MATRIX.md) §1.6 | T45（B `xr mesh` 邻接）、GazeDrop NSD（仓外 T26 簇） | 文档口径已入库；排查待真机 |
| SSH 桥卸载/回滚与配置顺序 | 通道可用且实测，但缺 uninstall/rollback；`IdentityAgent` 配置 first-value-wins 可能假绿；裸 ssh 缺抗坑选项；重启不自启 | [`WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md)、坑库 §2.6 | T57（F sshd 加固）、T41（F 自启链路） | T32 已并入固化坑；实现在途 |

## 2. Kit CLI / MCP 内核与工程体系

| 缺口 | 持久结论 | 仓内证据 | 映射任务 | 状态 |
| --- | --- | --- | --- | --- |
| MCP 计数漂移与硬编码断言 | README/SKILL/Release 多处手写数漂移；E 已统一到基点实测 39/68 真值表，集成分支合并 A/B/E 并装配 picocli/feedback 后回写为 70 只读 / 132 总计 | [`MCP_TOOL_COUNTS.md`](../MCP_TOOL_COUNTS.md)、[`README.md`](../../README.md)、`cmd/spacepro/testdata/mcp_counts.json` | T06（E 已完成）、T05（A 动态门禁）、T01 合并后回写 | **集成分支已闭环**（黄金台账 + 文档回写，2026-12-04） |
| MCP 运行时并发 | 严格串行、长工具阻塞 ping 的旧缺口已由生产运行时加固闭合：读循环与执行解耦、互斥帧序列化、120s 执行超时与取消杀子进程、4 并发上限排队、256KiB 截断、进度心跳、图像 content；T55 混合负载/重复会话 race 压力测试通过 | [`AGENT_ONBOARDING_PLAYBOOK.md`](../AGENT_ONBOARDING_PLAYBOOK.md) §4.1、`internal/mcp/server.go`、`internal/mcp/stress_test.go` | T55（A）、PR#5（A） | **已入库**（集成树 `go test -race ./...` 全绿） |
| 子进程输出全量缓冲 | `bytes.Buffer` 全量缓存的内存膨胀风险已由 T56 修复：head-capped 排空缓冲限制单次子进程捕获内存，超长输出有界 | `internal/cli/runner.go`、`internal/cli/runner_capture_test.go` | T56（A） | **已入库** |
| `mcp install` 无 status/握手 | 六类 Agent 配置合并/备份/幂等/确认门已在 PR#2；T37 新增只读 `spacepro mcp status`（7 配置面漂移审计）与 `--probe` stdio 握手（initialize/ping/tools/list）；A-T37 预留的官方 picocli `AgentToolInspector` 接缝尚未实现 | [`AGENT_ONBOARDING_PLAYBOOK.md`](../AGENT_ONBOARDING_PLAYBOOK.md)、`internal/mcp/status.go`、`internal/mcp/handshake.go` | T37（A，已入库）、T36（B 命令适配已装配；inspector 为后续） | **已入库**；官方 agent-tool 并列视图待 picocli inspector 与真机对照 |
| 媒体证据体系 | 缺媒体命名标准、MANIFEST 与一致性校验；CLI 截图/录屏端到端未用 CLI 自身跑通 | [`DEVICE_ACCEPTANCE_SPEC.md`](../DEVICE_ACCEPTANCE_SPEC.md)（T33 迁入规范）、[`DOD_QUALITY_GATE.md`](../DOD_QUALITY_GATE.md)、[`store/README.md`](../store/README.md)（T28 台账+校验器+CI 门禁已接线） | T19（F 脚本）、T15/T21（C/D 截图回归）、T04（A CI）、T28（E 已入库并接线） | 规范与 store 门禁已入库；验收脚本/视觉回归在途 |
| 质量门与验收规范不可见 | 质量门/设备验收规范原仅泳道分支 | [`DOD_QUALITY_GATE.md`](../DOD_QUALITY_GATE.md)、[`DEVICE_ACCEPTANCE_SPEC.md`](../DEVICE_ACCEPTANCE_SPEC.md) | T33（E 已完成） | **已入库** |
| BUG 台账与反馈链 | 18 条脱敏台账与双语模板已迁入；B-T44 反馈命令链（中英模板预览/脱敏落盘/确认后经 pico-cli 提交）已入库并在集成分支装配为 `feedback report`/`feedback submit` | [`BUG_REPORTS.md`](../BUG_REPORTS.md)、[`BUG_REPORT_TEMPLATE.md`](../BUG_REPORT_TEMPLATE.md)、`internal/feedback/command.go` | T35（E 已完成）、T44（B，已入库并装配） | **已入库**；真实发送与工单 schema 待 U6 用户授权/真机核对 |
| PR/Issue 模板与贡献证据清单 | 缺模板与尾注/计数/真机证据清单 | [`.github/PULL_REQUEST_TEMPLATE.md`](../../.github/PULL_REQUEST_TEMPLATE.md)、[`.github/ISSUE_TEMPLATE/`](../../.github/ISSUE_TEMPLATE/) | T60（A） | **已入库** |
| 分发一键安装与 Windows 矩阵 | 非技术用户首装需 `make build`；无 install.sh；无 Windows 二进制 | [`install.sh`](../../install.sh)（T16，SHA256 门禁/`--dry-run`/`~/.local/bin`）、`make build-windows`/`dist-windows`（T17，MACOS_ONLY 守卫）、[`.github/workflows/release.yml`](../../.github/workflows/release.yml) 与 `make release-checksums`（T62）、README Path A/B | T16/T17/T62（A，均已入库） | 工程项**已入库**；Release 发布与 Windows 宿主实测属 U2/U7 用户窗口 |
| 零泄漏门禁边界 | 文本模式不覆盖图片像素/EXIF/OCR；测试夹具负例曾染红审计（已登记跨区修复建议）；集成分支已把 internal/ 测试夹具的 personal_path/ipv6 命中清零（A-T01 契约提交），原生审计残余 6 项为 D 区 orbit-courier 负例（grep CI 唯一红灯）与 BUG_REPORTS 官方公开售后邮箱（待 F allowlist 或 E 口径） | [`../../scripts/zero-leak-audit.sh`](../../scripts/zero-leak-audit.sh)、`../iterate/contracts/E-T01-gate-zero-leak-test-fixture.md`、`../iterate/contracts/A-T01-native-repo-audit-findings.md` | F 审计脚本/allowlist 维护、D 区夹具、A CI、T? OCR 脚本（F） | internal 夹具已清；D 夹具与邮箱白名单待 D/F |

## 3. 平台能力域（B 区任务簇）

能力地图四层盘点已归并为 [`CAPABILITY_MAP.md`](../CAPABILITY_MAP.md)（T34）。缺口按 KIT_BACKLOG 归簇：

- **设备能力一等命令**：294 App Functions 仅通用 list/run + 三级分类；7 个高层子命令（系统状态/超时、recenter、截图、剪贴板、输入）与动作级写注解/只读门禁 → T38；官方 pico-cli 适配层 → T36；反馈工单链 → T44；多屏/键鼠产品化与第四屏 bug → T39（BUG-2026-001，U6）。
- **空间感知新域**：`xr mesh`（T45）、`xr anchors`（T46）、`xr tracker`（T47）、`xr camera-stream`（T48）、SpatialML recipe（T49）、`xr display`（T50）、`xr dock dp-input`（T51）、`xr assistant`（T52）、`xr stereo`（T53）、`xr eye-probe`（T65 P2）、面部两路径对照（T66 P2）。均要求 FakeRunner fixture 单测，真机项入 U3 窗口。
- **比赛验收链**：多窗口编排 + 30 分钟 soak 固定预设与报告 → T18（B）+ T19（F 脚本）+ U3 真机。

> 集成状态（2026-12-04）：B 区 12 个任务（T18、T36、T38、T39、T40、T42、T44、T46、T47、T50、T51、T52）已随 `claude/kit-B` 合入集成分支，全部新域配 FakeRunner fixture 单测并通过 `go test -race ./...`；T36 `pico-cli` 与 T44 `feedback` 的 main.go 装配由集成轨按契约补齐。各契约中标注的真机回执核对（pico-cli argv/schema、tracker 遥测阈值、display modeId、dp-input 节点、anchors 上限、connect 第四屏、contest 三窗排布与 30 分钟 soak）仍属 U3/U6 用户时间窗，Agent 不代勾。T45/T48/T49/T53/T65/T66 等 B 区剩余簇不在本轮 A/B/E 合并范围。

## 4. 示例应用与 UX（C/D 区任务簇）

- C 区（Compose/Android）：T02 音频恢复（PR#1 M1）、T08 玻璃令牌接入、T09 首窗布局、T10 标定引导、T11 权限/文件名/透明度、T12 完整中英 i18n（供体对比与移植清单见 [`reviews/TRACING_APPS_COMPARE.md`](../reviews/TRACING_APPS_COMPARE.md)，许可证核对 V5）、T13/T14 放映室裁切与加载态、T15 截图回归、T25 眼手反馈/触觉、T26 GazeDrop 符号（仓外）、T27 Tracker harness、T63 正式包名签名。
- D 区（Web）：T03 Echo Garden 存档清零（PR#1 M2）、T07 唯一 Glass 令牌包、T20–T24 视觉/画廊/安全区/玻璃化/眼手态、T21 视觉套件入 CI。
- 门面与文档（E 区）：T30 画廊/hero/IP 口径（已完成）、T31 Quick Start（已完成）、T32 坑库归并（已完成）、T33 质量/验收规范（已完成）、T35 BUG 台账（已完成）、T54 离线矩阵（已完成）、T29 隐私正式稿（阻塞 U4）。

## 5. IP、合规与生态知识库

- IP/商标清理的词分类、原创命名表、本仓门面处置与外部仓清单已归并为 [`IP_RENAME_MAP.md`](../IP_RENAME_MAP.md)（T30）；合规平台规则与五应用姿态索引见 [`compliance/README.md`](../compliance/README.md)（T34）。
- 泳道 `docs/research/`（28 篇核查调研：社区帖、竞品、 monetization、pico 官方、深度 2D/3D 等）与 `docs/reviews/uiux_r3/`（27 篇克隆应用评审）、`docs/clones/`（10 份 SPEC）、`docs/marketing/`、`docs/creator/`、`docs/community/` 主要服务仓外组合产品矩阵与 2027 届规划，不是 kit 仓发布阻断项；本轮不 bulk 迁入，留存泳道分支，后续若拆示例独立仓（T64）或做生态文档时按主题脱敏取用。
- 赛事/商店用户决策（赛道组合、IP 口径 U9、主体 U4、提交 U8）由用户本人拍板；Agent 只准备材料与预览。

## 6. 跨仓协作 PR 语料

泳道 `docs/handoff/reviews/` 含 kit PR #1 四视角汇总（结论摘要已入 [`reviews/README.md`](../reviews/README.md)）与 netsight/holovoice/gazedrop/openlark/buffin/persona 六个外部 PR 评审。这些 PR 的合并/评论/推送属外部写操作，需用户授权（U2）；本分区不操作 GitHub PR。T01 本地集成只在 E/A worktree 做 cherry-pick/合并与门禁记录。

## 7. 本登记册的维护规则

- 每个缺口被任务交付后，把状态改为「已入库」并补仓内文档链接；新缺口按「结论 → 证据 → 任务映射 → 状态」四列追加，不复制泳道快照数字与本机路径。
- 涉及真机/授权的条目不得由 Agent 代勾；冷测/验收回执按 [`DEVICE_ACCEPTANCE_SPEC.md`](../DEVICE_ACCEPTANCE_SPEC.md) 归档脱敏。
- 与 [`CAPABILITY_MAP.md`](../CAPABILITY_MAP.md)（能力现状）和 [`../iterate/contracts/`](../iterate/contracts/)（跨区交接单）配合使用：地图回答「设备/工具能做什么」，本登记回答「还差什么、谁来做」，contracts 回答「需要其他分区改什么」。
