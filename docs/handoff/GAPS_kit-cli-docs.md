# 未完成与待补做清单 · pico-space-pro-kit 仓库：spacepro CLI/MCP 能力完善（集成 Developer Center、PICO CLI、OpenXR 等）、一键无线调试/连接/root 类工具、零基础 Agent 上手指引、踩坑与自行探索知识沉淀、反馈文档/体验报告/QA 文档、给官方的 bug 反馈、Vision Pro 踩坑映射、社区调研结果入库、演示视频与截图

> 文档性质：Workflow 缺口核查汇总（handoff），W15–W20 六主题核查之「Kit / CLI / MCP / 文档」分册，供后续实现泳道、Haiku 扇出与用户排期使用。本文件是该核查 lane 的唯一新增产物；只写此文件，不改任何代码树、不提交、不推送。
> 日期：2026-12-04（CST）。证据窗口：2026-12-04 03:05–04:35 CST（部分怀疑论复核对到 04:35）；本文件落盘前补做了仓库状态、transcript 与零泄露审计复测（04:25–04:27）。
> 证据基础：本轮 Workflow 合并的 89 条需求核查对象（每条含出处编号 `AGY#` / `CODEX#` / `CLAUDE#`、验收标准、实现/提交/GitHub/真机只读证据与缺口），其中 10 条经独立怀疑论对抗复核（refute）。核查全程只读：仓库文件与 git、`gh` 只读 API、`go test`/`go vet` 复跑、`adb` 只读查询、`curl`/ffprobe/sips、本地日志与脚本静态核对；未执行 install/push/am start/settings put/reboot/flash/外发邮件/配置写入，未改设备、未改主工作树。
> 隐私边界：本文为公开仓库内容，不含设备序列号（算力盒与眼镜工厂 SN 一律 `<SERIAL>` / `<HMD_SERIAL>` 占位）、RFC1918/Tailscale 完整地址（`192.168.31.x`、`100.123.x.x`）、WiFi SSID/密码、订阅/节点地址、凭据 YAML 内容、Token、私钥、Cookie、个人姓名与内部文档链接；公开官方渠道邮箱（PICO 售后 `service@picoxr.com`）、机型代号（B3110 / swan / SM8850P）、固件（PICO OS 6.3.0 / Android 16 SDK 36 / 内核 6.12.58）、公开版本号与 commit SHA 属可公开事实。本机路径一律写作 `~/Developer/Personal/...` 或仓库相对路径。
> 关联分册（同目录）：`GAPS_connectivity.md`（连接/网络/投屏会议/拓展坞/麦克风的真机验收 P01–P25 与 OK/U 格，本册 M07/M10/M11/M12/M16 只做 CLI、MCP、文档、台账承接，物理验收以该册为准）、`GAPS_own-apps.md`（GazeDrop/HoloVoice/NetSight/深度测量等自研应用）、`GAPS_games-clones.md`（游戏、Store 扫描与 Depthray 复刻 R41/R84）、`GAPS_ideas-ecosystem.md`（点子生态、Watch 解锁、外设、问卷与比赛的需求侧）；配套 `MASTER_BACKLOG.md`（T01–T66）、`BOARD.md`（W1–W32）、`CLI_PROPOSALS.md`（720 行命令提案池，当前未跟踪）、`reviews/kit-1.md`（PR #1 四泳道评审）。

---

## 0. 统计与读法

### 0.1 状态数量（89 条需求核查对象，R01–R89）

| 归档桶 | 数量 | 编号与去向 |
|---|---:|---|
| 审计裁决 **partial**：核心能力真实存在且部分经复现，但验收交付物（命令面、矩阵、留档、闭环、文档章节、台账、测试门禁）未齐 | 60 | 见 0.4 簇映射；全部进入第 1 节 M01–M21 或跨册承接 |
| 早期波次 **无独立核查包**（`v=null`）：当轮未附证据，但主题已被后续更深记录覆盖 | 19 | R02→M01；R03→M01；R04→M16；R06→M10；R07→M10；R10→M12；R13→M15；R16→M03；R18→M20；R19→M02；R22→M05；R24→M10；R25/R26/R29/R30→GAPS_connectivity；R32→M18；R34→M08；R35→M19（映射表中以 † 标注） |
| 自评 **done_weak**，经怀疑论对抗复核确认缺口属实，按必须补做收口 | 8 | R09→M11、R11→M13、R51→M05、R52→M02、R55→M03、R62→M10、R64→M12、R82→M15（第 2 节单列） |
| 自评 **done_well** 被怀疑论推翻：工程底座真实，但相对明文验收矩阵有实质缺口 | 1 | R15→M02（超级 CLI 命令面/发布收口） |
| 自评 **done_well** 且怀疑论独立在线复证、核心验收 upheld | 1 | R40（OpenLark 只读回扫）→ 第 3 节；其 7 项残留瑕疵并入 M15 |
| 怀疑论对抗复核合计 | 10 | 9 条「已完成」自评未获维持（进入必须补做）；1 条（R40）获独立复证维持 |

合计：第 1 节 **21 个必须补做簇 M01–M21**（按对用户的重要性与解锁面排序；M01–M15 为本册返回的前 15 条）＋ 第 2 节 done_weak 8 条（已并入对应 M 簇，此处保留裁决记录）＋ 第 3 节确认做好 1 项 ＋ 第 4 节用户/硬件/外部条件待验格。89 条记录在 0.4 映射表中逐条有着落，无遗漏。

### 0.2 状态定义

- **not_done / 命令不存在**：验收点名的命令、挂载、文档或流程在核查时点经 `--help`/`schema`/git grep/配置文件/真机回读确认不存在（如顶层 `spacepro probe`、四客户端 MCP 挂载、`spacepro pico-cli`、`docs/feedback/` 三件套）。
- **regressed / 红灯**：曾经可用或已提交的能力在当前树/当前环境失效或被审计阻断（如 autosync zero-leak 自 04:02 起红灯、audio-doctor 脚本 SIGPIPE 静默漏检、OBS live 场景指向已下线 18999 死源、doctor 对多传输设备误报 OFFLINE）。
- **partial**：核心实现真实、测试/CI/真机证据部分成立，但验收要求的闭环物（矩阵、Examples、挂载记录、走查、台账、回执、媒体、门禁）未齐。
- **被推翻的 done**：原自评 done_well/done_weak 经怀疑论独立复测，主路径可能为真，但明文验收缺口成立，按必须补做处理；证据中同时保留「复现属实的部分」，避免把真底座误判为假。
- **无法核实格（U）**：不是需求不存在，而是本轮只读约束、设备被三屏/Codex 并行占用、硬件不在场、需用户本人授权或外部依赖（PICO 工单回复、官方解锁政策、比赛 COI 裁决、账号提交、会议第二方）导致最后一格证据无法取得。

### 0.3 写入边界与执行分工

- 主仓检出 `~/Developer/Personal/pico-space-pro-kit` 当前在 `feat/white-spatial-starters`（HEAD `564f960`），Codex 泳道 03:10–04:20 仍在高频提交并维护 OPEN PR #1（365+ 文件、138 个 review thread、116 未解决；四泳道评审在本 worktree `docs/handoff/reviews/kit-1.md`）。**共享代码树单一写入者归 Codex 主会话**；Claude 泳道检出 `~/Developer/Personal/pico-space-pro-kit-claude`（分支 `claude/takeover-board`，本文件落盘时 HEAD `232b806`，另有大量未跟踪 GAPS/reviews/调研与 `M docs/BOARD.md` 活编辑），以新文件、独立 worktree/分支、docs-only PR 交付。本文件不写主树、不提交。
- 符合用户「多多使用 Haiku」的明确要求：台账/registry 起草、89 条记录与 34+ 未跟踪文档的脱敏 manifest、截图/媒体清单、中英文报告初稿与翻译、链接巡检、社区 sweep 分片、全新 Agent 走查的转录可扇出 Haiku 子代理（并发 8–16，按负载/内存/网关退避，`journal.jsonl` + `--resume`）；Sonnet 做事实、隐私与验收复核；opus 仅用于关键裁决。
- 凡 mutating 动作（安装/全局配置写入、MCP 挂载、`adb install`、`am start`、`settings put`、reboot、root/flash、删除设备或本机文件、外发邮件/反馈、入会、OBS 切场景、比赛提交）均需用户当次明确授权与时间窗；Agent 不得代填账号/凭据/COI 决定。
- 当前 autosync（`/tmp/claude-takeover/autosync.log`）自 04:02 起连续 AUDIT FAILED：先是 `docs/research/claude-sweep/depth-2d3d.md:3` 真实序列号命中，04:18 起转为 `docs/handoff/GAZEDROP_AGENT_CONTEXT_DIRECTION.md:437` 的 token 模式自匹配（该行在讲解 redact 正则，示例串需拆写/占位）。红灯曾使本批 GAPS 与 reviews 无法经 autosync 落远端。**04:27 复测更新**：两处命中已被各自原 lane 脱敏（`GAZEDROP_AGENT_CONTEXT_DIRECTION.md:437` 的 GitHub PAT 前缀改为拆分表述、`depth-2d3d.md:3` 序列号已移除），在本 worktree 重跑 `bash scripts/zero-leak-audit.sh` 已 RC=0（本文件自身亦通过全部五条模式）；剩余动作是确认 autosync 下一周期转绿并完成本批提交——即 M15 第 0 步的验收。

### 0.4 记录 → 簇映射（89 条全覆盖；† = 该记录本身无核查包，由同簇深查记录覆盖）

| 簇 | DATA 记录 |
|---|---|
| M01 设备探测/拓扑/doctor 收口 | R01、R02†、R03†、R59 |
| M02 超级 CLI 命令面/质量/发布 | R15、R19†、R20、R52、R57、R58、R66（命令面）、R88（CLI 标准） |
| M03 MCP server 真实挂载与闭环 | R16†、R55 |
| M04 官方 pico-cli 一等集成与工具/许可复用 | R17、R53、R56 |
| M05 零基础 Agent 上手指引验收闭环 | R22†、R49、R51 |
| M06 结构化踩坑库 + CLI 引用 | R23、R68、R69 |
| M07 麦克风抢占根治 + 真人会议签收 + 官方报告 | R05、R72 |
| M08 反馈三件套 + 官方 bug 台账/提交闭环 | R28（反馈包）、R33、R34†、R76、R77 |
| M09 真机验收矩阵/证据/媒体体系 | R21、R44、R45、R66、R78、R87 |
| M10 无线配对/对齐/重连/SSH 持久化 | R06†、R07†、R08、R24†、R60、R61、R62 |
| M11 Tailscale 路线裁决 + Tailcat 自愈/跨网 | R09、R63 |
| M12 FlClash 凭据残留清理 + 同步产品化/回滚 | R10†、R64 |
| M13 一键 root 安全方案包 | R11、R65 |
| M14 OSS 工程治理/安全基线/PR 收口 | R12、R46、R47、R49（安装入口）、R88 |
| M15 调研合流 + 统一台账 + 协作规范 | R13†、R14、R39、R40、R42、R48、R50、R81（入库）、R82、R83、R89 |
| M16 场景模式 `spacepro mode` + 投屏/直播 SOP | R04†、R67、R71 |
| M17 Apple Watch/1Password wear-guard 修复与真机演示 | R31、R75 |
| M18 手柄/腰带/主机外设专场 + CLI 检测缺陷 | R32†、R74 |
| M19 官方资源导航 + 链接巡检 + 问卷草稿 | R35†、R43、R85 |
| M20 开发栈可构建 Demo + 感知探针 + 设计指南合并 | R18†、R37、R38、R54、R79、R80 |
| M21 比赛/上架/COI 时间敏感作战包 | R36、R86 |
| 跨册：连接/拓扑/显示/网络/离线（GAPS_connectivity 主笔，本册承接 CLI 与文档） | R25、R26、R27、R29、R30、R70、R73 |
| 跨册：商店复刻/自研应用/点子生态（对应分册主笔） | R41、R84（GAPS_games-clones）；R73 的 GazeDrop/mDNS 部分（GAPS_own-apps）；R31/R75、R32/R74 需求侧亦见 GAPS_ideas-ecosystem，本册保留其 CLI/脚本修复项 |

---

## 1. 必须补做（M01–M21，按对用户的重要性与解锁面排序）

### M01 设备探测与拓扑识别收口：补齐验收点名的 `spacepro probe`，修复 doctor 多传输误报，产出权限/数据矩阵

- **出处**：R01（AGY#1、AGY#3）、R59（AGY#1/#2/#3/#5/#23）；原始诉求见 `~/Developer/Personal/pico-private-notes/INTENT_MAP.md` E6.1/E6.2（私有台账，不入公开仓）；关联 `GAPS_connectivity.md` 设备底座 OK 格。
- **证据（已核实）**：
  - 真机三形态信号完整在线：`ioreg` 解析到 USB 设备 `Space Pro`（idVendor `0x2D40`、idProduct `0x00C5`、USB Serial `<SERIAL>`、locationID `0x03200000`、Device Speed=4 SuperSpeedPlus 10Gb/s，接口含 CSP/MTP/ADB）；`adb devices -l` 同机四 transport：USB（`product:swan model:B3110`）、`192.168.31.x:5555` Wi-Fi、`127.0.0.1:15555` tailcat 环回、`emulator-5570` 本机 API35 模拟器；头显属性 B3110 / PICO Space Pro / swan / Android 16 SDK36 / `6.3.0` / 构建号 `20261128140327`；算力盒与眼镜工厂 SN 同尾号配对（`<SERIAL>` / `<HMD_SERIAL>`），内置屏 4160×2176@90（19 档）；PICO Connect Mac 端与头显 `com.picovr.picostreamassistant` 均为 20.6.7 且进程在跑；Wi-Fi 7 MLO 5GHz ch44/ch149 PHY 约 2401–2593Mbps。
  - **验收命令不存在**：已安装 `~/.local/bin/spacepro`（软链主树 `bin/spacepro`，v0.3.0，`spacepro schema` 列 80 叶子命令）；`spacepro probe`、`spacepro status`（顶层）、`spacepro discover` 均 `ERROR [INVALID_USAGE / exit 2]: unknown command`；全分支 git grep（`origin/main` `2cb3e38`、PR#1 分支、`origin/claude/takeover-board`、本地 `claude/cli-device-snapshot` `fd3a70a`）无 probe 注册、无 IOUSBHostDevice/SPThunderboltDataType/拓扑模型代码；Go 中 system_profiler 仅用于 `internal/mac/display_check.go:175`（SPDisplays）与 `internal/mac/audio_guard.go:820`（SPAudio）。现有 `scripts/spacepro-probe.sh`（`make probe`）是头显侧 ADB shell 探针，不是 Mac 侧拓扑命令。
  - **doctor 实测误报（可复现缺陷）**：默认 `spacepro doctor`（不带 `-s`）输出 `[OFFLINE] ADB Transport — No online ADB headset detected` 且退出码 0，而同次 `doctor --json` 的 `data.devices` 列出全部 4 台在线设备；加 `-s <SERIAL>` 立即全 OK。根因在 `internal/adb/adb.go:424-427` 把所有不含冒号的 serial 默认归类 `transport="usb"`（于是 `emulator-5570` 被当 USB），`ResolveDevice`（`adb.go:167-182`）「单 USB 优先」看到 Pico USB + 模拟器两个 USB 返回 MULTIPLE_DEVICES，`internal/system/doctor.go:129-136` 把解析错误吞成通用 offline；`internal/adb/adb_test.go:15-20` 只有 1 USB+1 Wi-Fi 理想夹具，未覆盖模拟器/三传输。
  - 分散能力已真实可用但无聚合：`doctor --json`、`system root-check --json`（verdict `locked_retail`，locked/green/Enforcing/user build/Gunyah/Protected Microdroid）、`wireless status --json`（MLO 速率真实，但 `listening_ports=null`、`mdns_services=null`——toybox awk 无 `strtonum` 等解析落空；且 JSON 未脱敏输出 tailcat bearer 形态地址，`internal/cli/redact.go` 漏该形态）、`xr dock-status --json`（DP_IN0/1、17 档分辨率）、`offline probe --json`（SoC/RAM/`/data` 178GB/内核 CONFIG/airgap_ready）。
  - 环境陷阱：macOS 27 上 `system_profiler SPUSBDataType` 文本与 `-xml` 均返回空 `_items`（SPHardware/SPDisplays/SPThunderbolt 正常），USB 树必须走 ioreg；雷电树 Bus2 40Gb/s 挂的是车队同伴 Mac mini（非 Pico），拓扑识别必须区分 TB 对端身份。
- **缺口**：① 无 `spacepro probe`（或 `topology`）统一命令与 JSON/退出码契约；② 无「Mac 主机—USB/雷电/坞—算力盒—聚合光纤—眼镜」拓扑模型与链路速率/接口/配对 SN 聚合；③ doctor 多传输/模拟器选择误报未修、退出码语义与 JSON 不一致；④ 验收要求的「权限与数据可达性权威地图」（ADB/Shell/SSH/系统 API 对账号、文件、媒体、应用、日志、传感器、相机的可读/可写边界）无文档、无 CLI 暴露；⑤ probe 输出的脱敏默认与 redact 覆盖不全（tailcat bearer 形态、眼镜 SN）；⑥ README 无探测示例与真机截图。
- **补做方案**：
  1. 新 `internal/topology`（或 `internal/probe`）包：用 ioreg IOUSBHostDevice（macOS 27 替代空的 SPUSBDataType）+ `system_profiler SPThunderboltDataType` + `adb devices -l` + 只读 `getprop`/`dumpsys` 聚合，建模 `Host → Link(USB/TB/Dock/WiFi/Tailcat) → ComputeNode(B3110, <SERIAL>, fw) → HMD(<HMD_SERIAL>, display modes) → Peripherals(S60/坞/控制器)`；SN/IP 默认脱敏、`--reveal-secrets` 需显式标志。
  2. 注册 `spacepro probe [--json] [--strict]`（确定退出码：0 全识别、2 用法、3 设备缺失/多义），输出身份、三形态链路速率、与 `system_profiler`/`adb devices` 交叉一致性字段；`spacepro doctor` 复用同一 ResolveDevice，修 `adb.go` transport 分类（emulator- 前缀、`host:port`、`127.0.0.1:port` 分类）与 doctor 错误透传，补「Pico USB + 模拟器 + 双 Wi-Fi」夹具测试与回归。
  3. 扩 `internal/cli/redact.go`：覆盖 tailcat bearer 地址形态、`PAA1Z…`/`PB3110…` 工厂 SN 模式；加 redact 表驱动测试与 zero-leak 夹具。
  4. 产出 `docs/DEVICE_ACCESS_MATRIX.md`（权限/数据域 × 只读命令 × 可写风险 × 授权要求，含 `/proc/bus/input`  denied、toybox 能力差异、logcat buffer、dropbox、`/data/local/tmp` 边界），并把矩阵以 `spacepro probe --access-matrix` 或 `spacepro permissions matrix` 暴露为 JSON；doctor/probe JSON 增加 `pit_refs`（接 M06 registry）。
  5. README 增 probe 示例（脱敏 JSON 片段）与 1–2 张真机拓扑截图（走 M09 媒体规范）；`scripts/device-smoke.sh`（M09）把 probe/doctor 一致性作为首段。
- **建议执行者**：Claude 新独立 worktree/分支（如 `claude/device-topology-probe`，与 Codex PR#1 的 `internal/adb` 改动先 rebase 协调，避免 adb.go 冲突）；Sonnet 复核拓扑模型与脱敏；Codex 主会话确认 adb resolver 修复方向并评审；真机只读复测可由 Haiku/QA worker 在设备空闲窗执行，无需用户授权（只读）。

### M02 超级 CLI 命令面/质量收口：80 命令树补齐缺口、Examples/lint/矩阵/发布 v0.4.0，合并三条本地 WIP

- **出处**：R15（AGY#30、AGY#60、AGY#61、CODEX#21；done_well 被怀疑论推翻，refute `upheld=false`）、R52（同主题 done_weak 被推翻）、R57（AGY#61/#30、CODEX#20/#22 能力覆盖与输出一致性）、R58/R19（CODEX#21、CLAUDE#1 trace→命令机制）、R20（AGY#72、CODEX#10/#21 workspace 发现）、R66（AGY#80/#60/#66/#73、CODEX#26 无头验收）、R88（AGY#75/#60/#76、CODEX#31 PR/release 标准）。
- **证据（已核实）**：底座真实且强——主二进制 v0.3.0 Mach-O arm64，`schema` 80 叶子命令与怀疑论生成的 schema 逐字节相同；80/80 `--help` RC=0；主树 HEAD `564f960` 跑 `go test -race -count=1 ./...` 16 包全 ok；CI run `47190001124` success；`mcp tools` 默认 39、`--allow-write` 68；`--json/--ndjson/SPACEPRO_FORMAT` 信封与退出码 0..6 正确；`scripts/zero-leak-audit.sh` 在主树 RC=0；真机只读复跑 doctor/root-check/wireless/dock-status/openxr-probe/sensors/display-check/support-bundle 均 RC=0 且数据真实。
  - 命令面缺口：无 `app` 命令组（W23 提交 `c55c2d1` 仅在本地分支，测试通过但从未推送/开 PR，app accept 链从未在真机跑）；无通用 `adb` 透传、无 `file push/pull`、无 `system logs` 命令与对应 MCP 工具；无顶层 `ssh`/`up`/`setup`（一键入口散在脚本与 `wireless` 子命令，见 M10/M05）；80 个 cobra 命令仅 2 个有 `Examples`；无 `make lint`/golangci 门禁；版本硬编码 `0.3.0`，而 80 命令树只在未合并 PR#1 上——已发布 release v0.3.0 资产对应 72 命令/61 MCP，README 计数漂移 64/68（实际 80/68）。
  - 输出一致性缺陷（R57 实测）：`netdeck` 401 被误报为 offline；`wireless status` 的 `listening_ports=null`（toybox grep 无 `\s`、awk 无 `strtonum`）；`system audio-doctor` 对 always-present 的 `remote_submix` 误判失败；`sensors` 把 1024 个流误计；`scripts/spacepro-audio-doctor.sh:75-77,120` 在 `set -o pipefail` 下用 `grep -q` 接大进程列表触发 SIGPIPE（rc=141），静默吞掉 OBS/PDC 检测（修复模式已验证：`grep -qiE "$pat" <<< "$HOST_PROCS"`，配 fixture 测试）。
  - 质量/机制缺口：无 command×result 证据矩阵；MCP server 为串行循环且 action 级只读旁路（`interact act/perform`、`emulator start/stop`、`capture-shot --launch`、`scene-inspect start/stop`、`spatialml setup` 等写动作未按工具标注/门禁）；W26 runtime.go race 修复在本地未提交；`CLI_PROPOSALS.md`（720 行）未跟踪、无状态台账与挖掘脚本；`workspace` 名称被窗口布局预设占用，与「发现本机 Agent 环境/项目文件夹」诉求（R20）撞名，Persona Hub 已有等价发现能力但未接线。
- **缺口**：命令覆盖与文档/发布口径不一致；WIP（W23 app 组、W26 race、W24 等）滞留本地；无 Examples/schema 示例一致性测试；无 lint/覆盖率门禁；无 v0.4.0 发布工程；CLI 输出在 toybox/鉴权/常驻设备上的误报未系统修；trace→提案→命令的闭环只有文档没有台账/脚本。
- **补做方案**：
  1. 先做 WIP 盘点与 rebase 计划：把 W23（`c55c2d1` app 组）、W26（runtime race）、W24 及 mcp-install（`7a1657d`，M03）、wear-guard-fix（M17）、wireless 包（M10）按文件重叠图排序，rebase 到 `564f960`（或 PR#1 合并后的新 main），每个 WIP 独立分支+测试+PR，不把多 lane 改动揉成一个提交。
  2. 补齐命令面：`spacepro adb -- <args>` 透传（带 serial 自动选择与多设备警告）、`spacepro file push/pull`（走 adb sync 或 `adb push/pull`，路径校验）、`spacepro logs`（logcat -d/-b crash/dropbox 封装，接 M09 bundle）、顶层 `spacepro up`/`setup`（M05/M10 的幂等入口）、顶层 `spacepro ssh`（M10）；每个新命令带 cobra `Example` 与 JSON schema 示例。
  3. 加 `scripts/check-cli-examples.mjs`（或 Go 测试）：所有叶子命令必须有 Example 或显式 `example-exempt` 清单；README 命令/MCP 计数由 `spacepro schema --json` 生成而非手写，CI 校验漂移。
  4. 修 R57 一致性缺陷并加夹具：toybox 兼容解析（用 `awk` 兼容写法或 `ss`/`netstat` 替代）、netdeck 401→`auth_required` 退出码、audio-doctor remote_submix 白名单与 shell SIGPIPE 修复（含 fixture）、sensors 流计数修正；全部进 `go test`/shell 测试。
  5. 工程门禁：`Makefile` 增 `lint`（golangci-lint 版本固定）、`shellcheck`（当前 18 条 findings 先清零或分级豁免）、`govulncheck`（`x/crypto` v0.33.0 有 11 条可达 sshd 公告，升 ≥v0.56.0 并 race 复测、重建 sshd 二进制，部署需授权窗口）、覆盖率阈值（总 60%→设渐进阈值，sshd 26.3% 优先补测）、CI 加 `timeout-minutes` 与 Android/React 作业（M14）。
  6. 发布 v0.4.0：版本号改为 ldflags 注入；`.github/workflows/release.yml`（tag 矩阵构建、SHA256SUMS、changelog notes）+ `scripts/install.sh`（M14）；重建 `bin/` 与 SHA256SUMS；README 计数与安装段更新。
  7. 用 `scripts/device-smoke.sh`（M09）生成 `docs/device-evidence/COMMAND_MATRIX.md`（命令 × 真机结果 × 证据路径 × verified-at）；把 `CLI_PROPOSALS.md` 转为 `docs/handoff/cli-proposals/registry.yaml` + `spacepro proposals list/show`（接 M15 台账脚本），新命令必须回链提案 ID。
  8. MCP 写动作分级在 M03 统一处理（本簇只保证命令层能力齐备）。
- **建议执行者**：Claude cli worktrees（新分支承接 W23/W26 收口与新命令，Haiku 可批量补 Examples 与测试夹具，Sonnet 审）；Codex 主会话拥有 PR#1 与主树合并顺序、`internal/adb`/sshd 上下文；用户授权 PR#1 合并、v0.4.0 release 与 sshd 重部署。

### M03 MCP server 真实挂载与闭环：从「协议/测试真实」到「四客户端挂载、真实调用记录、写动作门禁、日志/文件工具」

- **出处**：R16†（AGY#60/#61/#73、CLAUDE#1）、R55（AGY#73/#60、CLAUDE#1；done_weak 被推翻）；关联 M02 的 68 工具面与 M15 的 `.mcp.json`/AGENTS 路由。
- **证据（已核实）**：MCP server 协议、schema、测试与 CI 真实（`mcp tools` 39/68、initialize 握手、信封与退出码）；但零真实挂载——`~/.claude.json`、`~/.codex/config.toml`、`~/.gemini/config/mcp_config.json`、Cursor 配置中均无 spacepro MCP；全部历史 transcript 中零次真实 `mcp__spacepro` 调用；README 无三客户端原生配置片段（PLAYBOOK 只有通用 JSON）；68 个工具 0 个带 examples；无日志/文件类 MCP 工具；`mcp install/status` WIP 提交 `7a1657d` 仅本地；`skill export` 产物多一层 `<target>/` 路径，与真实 skill 根布局不符，且缺 `--bundle zero-to-hero`；MCP 运行时为串行循环，action 级只读旁路（见 M02 清单）。
- **缺口**：安装器未落地；无挂载后 initialize 握手验证与隔离 HOME 验收记录；无四客户端（Claude Code/Codex/Gemini/Cursor）原生片段与 `.mcp.json`；工具无示例；写工具无注解/确认门禁；缺 `logs`/`file` 工具；没有一次「doctor→capture-shot→sideload 示例→logs」的真实 MCP 闭环录证。
- **补做方案**：
  1. 落地 `spacepro mcp install`（吸收 `7a1657d`）：支持 Claude JSON（`~/.claude.json` mcpServers）、Codex TOML、Gemini JSON、Cursor；写入前备份（`.bak.<UTC>`）、`--dry-run` 输出 diff、幂等合并（保留既有 server）、`--client` 选择、`--scope user|project`；安装后自动跑 initialize + `tools/list` 握手并打印工具数；`mcp status` 回读四客户端配置与握手状态。
  2. 修 `skill export` 路径层（导出根直接是 SKILL.md 所在目录），加 `--bundle zero-to-hero`（SKILL + PLAYBOOK + 一键脚本 + 示例清单）；为 68 工具补 `examples`（至少每个工具一个可运行 JSON 调用样例）并加测试校验 schema 示例可解析。
  3. 仓库加 `.mcp.json`（项目级，指向 `bin/spacepro mcp serve` 或 `go run`）与根 `AGENTS.md` 的 MCP 路由段（M15）；README 增四客户端原生配置片段与「挂载验证」小节（默认中文）。
  4. MCP 写动作分级：工具元数据加 `readOnly`/`write`/`device-mutating` 注解；`--allow-write` 控制写工具可见性；device-mutating 工具（install/start/stop/reboot/settings/flash 类）要求显式 `confirm:true` 或走交互确认；把 MCP 串行循环改为带并发上限的调度（设备 ADB 调用仍需单设备锁），修 W26 race。
  5. 新增 MCP 工具 `spacepro_logs`（logcat/crash/dropbox 只读）、`spacepro_file_read/list`（限定设备/本机白名单根，防路径穿越）、`spacepro_file_push`（写，门禁）；与 M02 CLI 命令共用 internal 包。
  6. 用户授权后，用**隔离 HOME**（独立 `HOME=/tmp/spacepro-mcp-qa-<UTC>`，不碰用户真实配置）逐客户端挂载并录制握手与一次闭环：`doctor`→`capture-shot`（只读截图）→`sideload` 一个示例 APK（需设备窗授权）→`logs` 取 FATAL/ANR；归档脱敏记录到 `docs/device-evidence/mcp-mount-20261204/`（配置片段、握手 JSON、调用 NDJSON、截图）；用户真实四客户端配置的挂载另行授权，不在隔离验收中自动写。
- **建议执行者**：Claude `mcp-install` lane（独立分支，与 M02 CLI 收口共享 internal 但文件可分）；Haiku 批量补工具 examples 与四客户端片段；Sonnet 审合并/幂等/隐私；用户授权配置写入与一次设备闭环窗。

### M04 官方 pico-cli 一等集成与 Agent 桥：`internal/picocli` 适配层、工具链解析、许可边界文档与一次录制闭环

- **出处**：R53（AGY#61、AGY#30；partial）、R17（AGY#30/#60、CODEX#7；工具复用与许可）、R56（AGY#60、CODEX#5/#7/#2；社区开源复用与许可清单）；关联 M20 开发栈与 M03 MCP 共存。
- **证据（已核实）**：官方 `pico-cli` 1.0.0 已存在但只在本机 QA 工具目录（约 2.5GB），不在 PATH；6+ 个既有 wrapper 因找不到二进制退出码 3（`PICO_CLI_NOT_FOUND`）；`pico-cli setup --agent-tool` 从未执行（`.pico-env.json` 不存在、doctor 报 not-configured）；spacepro 无 `pico-cli` 子命令；文档对区域口径矛盾（文档写 region=row，实际遥测 region=cn）；许可为 PICO SDK License Terms（AS-IS、专有），13 主机矩阵与分发边界未文档化；Codex 会话曾直接用 pico-cli 完成大量真实 interaction-history 动作，但没有经官方桥的 E2E 录制；R56 的社区复用调研（CATALOG 资产库、github-xr-repos、8 个游戏目标）未落 `THIRD_PARTY_NOTICES`/REUSE 台账，Go 游戏安装在无 `GITHUB_TOKEN` 时遇 403（需 `gh auth token` 回退），AffectUI 等边界未记录。
- **缺口**：无统一工具链发现/解析；无 detect/install/setup-agents/exec 产品化命令与 FakeRunner 测试；无许可与共存文档；无官方桥闭环录证；社区/官方复用组件无来源-许可-用途清单。
- **补做方案**：
  1. 新 `internal/picocli`：`Resolver` 按 PATH → mise → 已知 QA 工具 glob → 版本目录顺序发现 pico-cli，输出路径/版本/来源；`Runner` 接口 + 真实执行器 + FakeRunner（测试不依赖 2.5GB 二进制）。
  2. 新命令组 `spacepro pico-cli detect [--json]`、`install [--version 1.0.0] [--dry-run|--confirm]`（下载校验、隔离目录、不自动改 PATH，给出 shell 片段）、`setup-agents --agents claude,codex,gemini,cursor --region cn`（写各 Agent 配置前备份/dry-run，复用 M03 安装器的合并逻辑）、`exec -- <args...>`（透传，退出码/信号/超时处理，敏感参数不进日志）。
  3. `docs/PICO_CLI_AGENT_INTEGRATION.md`：许可边界（pico-cli 为专有 AS-IS，spacepro 只做 subprocess 调用、**不 redistribution 二进制**；官方插件 Apache-2.0 的可复用范围；与 spacepro MCP 的职责划分——MCP 走自有 ADB 面，pico-cli 走官方能力面）；13 主机/OS 矩阵（核查日期、版本、校验和）；region 口径以 `setup --region cn` 实测为准并修正文档矛盾；故障树（NOT_FOUND/setup 未跑/遥测区域/多设备）。
  4. 建 `docs/THIRD_PARTY_NOTICES.md` + `docs/reuse-ledger.yaml`（R56）：每个复用/ vendored 组件的来源 URL、版本、许可证、用途、是否修改、核查日期；把 `gh api` 调用统一加 `GITHUB_TOKEN`/`gh auth token` 回退（M18 游戏安装同修）。
  5. 用户授权后做一次全局安装 + `setup --agent-tool` + 一个**可逆**录制动作（如 `pico-cli` 查询设备/列出 interaction 或一次只读 snapshot），产出 Agent→spacepro pico-cli exec→官方 pico-cli→头显的脱敏 NDJSON/录屏，归档 `docs/device-evidence/pico-cli-bridge/`。
- **建议执行者**：Claude 新分支 `claude/picocli-bridge`（新包无文件重叠，最适合 Haiku 写 FakeRunner 测试与文档初稿，Sonnet 审许可表述）；Codex 提供其直接使用 pico-cli 的命令上下文与 E2E 配合；用户授权全局安装、Agent 配置写入与一次设备动作。

### M05 零基础 Agent 上手指引验收闭环：修导出布局、补 Windows 与失败树、跑全新 Haiku 走查并录证

- **出处**：R51（AGY#60/#73/#25/#30/#72、CLAUDE#4；done_weak 被推翻）、R22†（同主题早期无包记录）、R49（AGY#25/#34/#61/#73、CLAUDE#1；公开知识中枢 30 分钟路径）；与 M03 挂载/导出修复互为前置。
- **证据（已核实）**：`docs/PLAYBOOK.md` 222 行与两个 SKILL（58/238 行量级）在 main 真实存在且质量可用；但①没有一次全新上下文 Agent 按 3 行提示词走完全程的记录/录屏；②`spacepro skill export` 产物多一层 `<target>/` 目录，与真实 skill 根（`skills/spacepro/SKILL.md` 等）布局不符；③Windows 仅一行提及，无 winget / platform-tools / PowerShell `one-click-setup.ps1` / WSL 路径；④缺逐步骤 Expected output / If-fails / Rollback 三段；⑤存在死命令引用 `open-lark/scripts/spacepro-provision-local.sh`（该路径在 `~/Developer/open-lark` 不存在，在 `~/open-lark` 存在）；⑥Channel-149「无线调试」建议在 4 篇文档中口径矛盾，需统一为「先 display-check/只读观察，再按 M10 配对」；⑦SKILL 英文优先而默认用户语言为中文；⑧零 annotated 截图；⑨README 计数 64 vs 实际 68/80 漂移（M02 生成式计数一并修）；⑩`scripts/one-click-setup.sh`（746 行）dry-run 能力强但无顶层 `spacepro up/setup` 接线、无断点续跑 checkpoint。
- **缺口**：指引「存在」但未通过零基础验收；跨平台与失败恢复不全；导出/挂载链路（M03）未验证；无走查证据文档与媒体。
- **补做方案**：
  1. 先落 M03 的 `skill export` 路径修复与 `--bundle zero-to-hero`；以真实 skill 根为基准加导出布局测试（解压到临时目录断言 `SKILL.md` 在 bundle 根）。
  2. 重写/增补 `docs/ONBOARDING_ZERO_TO_HERO.md`（中文导读 + 英文对照）：3 行启动提示词、环境前置（macOS/Windows 分章：Xcode CLT/brew 或 winget、Android platform-tools、Go、FFmpeg、`gh`）、安装 `install.sh`/二进制校验、`spacepro doctor` 预期输出、首次 probe（M01）、第一次只读截图、第一次 sideload；每步配 **Expected / If-fails（含退出码与常见根因）/ Rollback**。
  3. 新增 `scripts/one-click-setup.ps1`（Windows：winget 装 platform-tools/Go/FFmpeg、校验、`spacepro setup`）与 WSL 说明；把 `one-click-setup.sh` 加 `--resume` checkpoint 与幂等阶段。
  4. 修复或显式 stub provision 脚本引用：核对 `~/open-lark/scripts/spacepro-provision-local.sh` 真实内容，把文档命令改为存在的路径或在仓内提供 `scripts/provision-local.sh` 占位并标注；全局检索 Channel-149 相关段落统一口径。
  5. 制作 4–6 张脱敏标注截图（doctor 绿态、probe 拓扑、MCP 握手、首次截图、证据目录），走 M09 媒体规范入 `docs/media/onboarding/`。
  6. **验收走查**：在隔离 HOME + 全新 git worktree 中启动一个全新 Haiku 子代理，只给 3 行提示词（指向 README/ONBOARDING），记录完整轨迹、耗时、卡点、命令输出与最终产物；Sonnet 按「陌生 Agent 能否独立完成」评分；产出 `docs/ONBOARDING_WALKTHROUGH_20261204.md` + 终端录屏（asciinema，脱敏）。
- **建议执行者**：Claude docs/Haiku lane（Haiku 起草中英步骤与失败树、跑走查，Sonnet 复核）；M03 代码修复同 lane 协调；用户提供约 15 分钟 USB/授权窗（走查中若需真机写动作）。

### M06 结构化踩坑库：PIT-id/registry 九字段、CLI/doctor JSON 引用、生成器与 CI 校验，合并 BUG_REPORTS 草稿并修 audio-doctor SIGPIPE

- **出处**：R23（AGY#42/#60/#71、CODEX#21）、R68（AGY#71/#23/#5/#42、CODEX#21/#18）、R69（CODEX#21、AGY#3/#23/#29 一手 field knowledge）；关联 M07 音频代码修复与 M08 bug 台账。
- **证据（已核实）**：`docs/PITFALLS_AND_HARDWARE_BUGS.md` 约 419 行叙事质量高（含抢麦专条、拓展坞、FLV 卡顿等），但无 PIT-id/registry/统一九字段/CLI 双向引用；`doctor`/`audio-doctor`/`obs-doctor`/`display-check` 的 JSON 输出零 pit refs；已知缺失条目：microdroid 受保护 VM 看门狗重启（bootreason autoboot/charger）、`/data/local/tmp` 守护无 autostart、FLV 周期性 `av_read_frame failed: -5` 停滞（无 flv-guard）、「数据扩展」功能未命名等；本 worktree 有并行未跟踪草稿 `docs/BUG_REPORTS.md`（BUG-2026-001~018）、`WIRED_VS_WIRELESS_PARITY.md`、`MAC_CONNECTION_TROUBLESHOOTING.md`、`DOCK_AND_DISPLAY_GUIDE.md`，与 PITFALLS 重叠且 ID 体系不一；`scripts/spacepro-audio-doctor.sh:75-77,120` 的 pipefail+`grep -q` SIGPIPE 缺陷已定位（见 M02/M07）；`docs/DEVELOPER_FIELD_NOTES.md`（82 行，在 PR 分支）含一手数据但无 per-entry 元数据与交叉链接。
- **缺口**：知识是「好文章」而非「可检索、可被 CLI 引用、可 CI 校验的台账」；并行草稿未合流；doctor 发现与坑条目不联动；无模板与 PR 清单。
- **补做方案**：
  1. 建 `docs/pitfalls/registry.yaml`：每条 `id: PIT-2026-NNN`、`bug_ref`（跨 BUG/工单/AGY/CODEX 编号映射）、`category`（audio/cast/display/wireless/root/security/...枚举）、`firmware`/`topology`、`symptom`、`repro`、`root_cause`、`fix`、`verification`（日期+证据路径）、`cli_checks`（命令+JSON 字段）、`discovery_tag`；九字段缺一不可。
  2. 写 `scripts/pitfalls-gen.mjs`（或 Go generator）从 registry 生成 `docs/PITFALLS.md`（保留现有高质量叙事为长文附录）与 `go:embed` 数据；新增 `spacepro pitfalls list/show/search` 与对应 MCP 工具（M03 工具面）。
  3. 在 `internal/system` Finding 结构与 doctor/audio-doctor/obs-doctor/display-check JSON 中加 `pit_refs: ["PIT-2026-..."]`（规则：命中 cli_checks 模式即附 ID）；先接抢麦（M07）、OBS 死源（M16）、display 30Hz（跨册）、FLV stall（M16）四条。
  4. 写 `scripts/check-pitfall-registry.mjs`（CI）：ID 唯一、九字段完整、`cli_checks` 命令存在于 schema、证据路径存在、bug_ref 格式；加 `docs/PITFALL_TEMPLATE.md` 与 PR 模板「踩坑登记」勾选项（M14）。
  5. 把 `docs/BUG_REPORTS.md` 的 BUG-2026-001~018 与四份并行草稿去重并入统一 PIT/BUG ID 映射（BUG 台账主表归 M08 的 `docs/feedback/pico-official-2026-12/`，registry 做 cross-map）；`DEVELOPER_FIELD_NOTES` 条目补元数据并双向链接。
  6. 修 `scripts/spacepro-audio-doctor.sh` SIGPIPE：改为 `grep -qiE "$pat" <<< "$HOST_PROCS"`（或 `grep ... || true` + 临时文件），加 shell fixture 测试（大进程列表 + 目标进程在尾部）。
- **建议执行者**：Claude docs lane（Haiku 从 419 行 PITFALLS + 18 条 BUG 草稿 + 四份草稿抽取九字段分片起草 registry，Sonnet 逐条核对事实与证据路径）；audio-doctor 代码修复与 M07 同一 wear-guard/audio lane 合并；Codex review CLI 引用与 Finding 结构。

### M07 麦克风抢占根治 + 真人会议签收 + 官方报告成稿：迁移新守护、修 status 挂起、20 次演练与 10 分钟会议证据

- **出处**：R05（AGY#14/#22/#26/#28/#37/#58/#59/#64/#65/#70/#71）、R72（同主题深查）；INTENT_MAP E2.3 用户仍不满意（「我已经不太想强调了」）；物理验收细节与 `GAPS_connectivity.md` P01/P02 同源，本册负责代码/CLI/报告交付。
- **证据（已核实）**：`internal/mac/audio_guard.go` + 嵌入 Swift 源码与测试真实（typecheck、劫持检测、install/uninstall 流程），旧 s60 guard 日志记录 258–261 次自愈恢复；但根设置 `changeDefaultMic=true` 仍在 PICO Connect 配置中存活，**新通用 guard 从未安装**、无 `.spacepro.bak` 迁移；`spacepro mac audio-guard status --json` 实测挂起 >120s（遗留 `s60-mic-guard --audit-json` 会变成常驻 daemon，Go 侧无 subprocess 超时）；`scripts/spacepro-audio-doctor.sh` OBS/PDC 检测被 SIGPIPE 静默破坏（M06）；`system audio-doctor` 对常驻 `remote_submix` 误报失败；双份 Swift 守护源（仓库嵌入版 vs 仓库外实际 LaunchAgent 版）未合并；无 20 次重连演练统计、无重启保持验证、无双方飞书会议签收；独立双语 bug 报告未成稿（仅英文草稿嵌在 PITFALLS §1.1）。
- **缺口**：根治未部署、状态命令不可用、迁移/回滚缺失、演练与真人签收缺失、官方报告包未产出（与 M08 合流）。
- **补做方案**：
  1. 代码收口：给 audio-guard 所有子进程调用加超时与 `cmd.Wait` 上下文；`status --json` 改为只读快照（不启动 daemon），修复挂起并加回归测试（假 runner 模拟长驻）；合并双份 Swift 源为单一 `go:embed` 实现；新增 `audio-guard switch --prefer-mic "<设备名>"`（暴露 Swift `--once` 路由切换）与输出设备审计；新增 `install --migrate-legacy`（停 bootout 旧 s60 agent、备份 PICO Connect TMP/settings 到 `.spacepro.bak.<UTC>`、写 `changeDefaultMic=false`/修正 `audio.mic`、安装新 LaunchAgent、校验）与 `uninstall --restore-pico-settings`（回滚备份、bootout 新 agent）。
  2. 修 audio-doctor：SIGPIPE（M06）、remote_submix 白名单、统一 `spacepro system audio-doctor` 与 shell 脚本的检测口径；JSON 附 `pit_refs=[PIT-2026-麦克风抢占]`。
  3. 授权窗口（用户在场、S60 连接、可停 PICO Connect）：先备份→`audio-guard install --prefer-mic "BOYA CastMic S60" --fix-pico-settings --confirm`→bootout 旧 s60 agent→`status --json` 断言默认输入=S60、mute=0、配置已改；记录安装前后 CoreAudio 设备列表。
  4. 20 次 PICO Connect 重连/拔插抢占演练：每次记录检测时延、恢复时延、默认设备、mute、录音峰值；产出 `docs/media/mic-guard/drill-20261204/` 脱敏波形与统计（p50/p95、恢复成功率）；重启 Mac 与头显后复跑断言持久化（重启需用户授权，可与 M10 reboot  drill 同窗口）。
  5. 一次 10 分钟真实飞书会议：第二参会端用随机口令转述确认可懂/无卡顿/无回声，不做本机自监听；归档脱敏指标与波形（不存私人语音）。
  6. 报告：产出 `docs/feedback/pico-official-2026-12/03-mic-preemption.zh-CN.md` 与 `.en.md`（六要素：现象/环境版本/复现/根因（配置键+CoreAudio 抢占+mute）/影响/修复建议与已验证 workaround），进入 M08 台账；**发送必须经用户预览与明确授权**，登记渠道/日期/回执/工单。
- **建议执行者**：Codex 主树/设备上下文（audio 代码与实际部署单一写入者）或 Claude 出 PR（本 lane 有 `pico-kit-claude-wear-guard-fix` 分支经验）；Claude 负责报告初稿（Haiku 中英、Sonnet 事实/隐私审）与波形归档脚本；用户给会议窗口、S60 在场与安装/重启授权。

### M08 反馈三件套 + 官方 bug 台账/提交闭环：建 `docs/feedback/pico-official-2026-12/` 台账与七域双语报告，补齐预览-授权-发送链

- **出处**：R33（CODEX#18；三件套 partial）、R76（CODEX#18/#27/#26、AGY#71/#16；第二份三件套）、R77（CODEX#27/#26/#28；正式提交+台账）、R34†（标准渠道流程）、R28（第三屏首要 case，邮件已发）；证据散在 `~/Downloads` QA 树（约 8.5GB、含 PII，不入 git）。
- **证据（已核实）**：`docs/reports/` 与 `docs/feedback/` 在仓内为 0/3 交付物；七问题域证据成熟（第三虚拟屏、麦克风抢占、投屏 FLV 停滞/画质、拓展坞 30Hz、无线配对/对齐、FlClash 同步、PICO Connect 版本/互斥）但散在 Downloads QA 树与未跟踪 `docs/BUG_REPORTS.md`；实际仅一封外发邮件（第三屏，2026-12-04 凌晨经个人 Gmail 发 `service@picoxr.com`，纯文本无 PII，有发送回执 JSON 与防重标记，无工单编号/回复；兄弟册 GAPS_connectivity P08 记日期为 12-03 01:55，**以 Gmail 回执时间为准并在台账核对**）；预览-before-send 链缺失；`BUG_REPORTS.md` 台账草稿未跟踪；无 QA 矩阵 CSV、无体验报告 AVP 对比、无提交草稿目录。
- **缺口**：反馈体系从「证据丰富」到「可提交、可跟踪、可回归」的产品化缺失；发送授权链与台账不存在。
- **补做方案**：
  1. 建 `docs/feedback/pico-official-2026-12/`：`README.md` 台账（列 channel / 报告版本 / 发送日期时间 / 回执 ID / 工单 / 回复 / 固件与 Hub 版本 / 回归状态），所有外发只登记事实；`bugs/01-third-virtual-screen.md` … `07-cast-quality.md` 双语六要素报告（与 M06 PIT ID 交叉引用）；`EXPERIENCE-REPORT-first-batch.zh-CN.md/.en.md`（含 AVP 对比，只写可核实事实）；`QA-MATRIX-firmware-6.3.0.md` + `.csv`（13 个当前包 SHA 匹配但 `foregroundApplicationTested=false` 的状态如实标注）；`submissions/DRAFT-service.md`、`DRAFT-pico-connect.md`（PICO Connect 团队企业反馈渠道，具体邮箱地址存私有台账、不写入公开仓；严守公司材料边界——只放个人设备事实与公开信息）、`DRAFT-developer-freshdesk.md`；`evidence-index.md`（证据在仓内路径 vs Downloads 易失路径的清单，仓内只放脱敏摘要与 manifest）。
  2. 把 `docs/BUG_REPORTS.md`（BUG-2026-001~018）经 M06 映射后落入台账；对已发第三屏邮件做一次 Gmail 只读核查（用户本机/授权）确认回执与有无回复，不重复发送。
  3. 建立提交 SOP：草稿→Sonnet 事实+隐私审（零 PII/序列号/IP/内部材料）→用户在 Chrome/Gmail 本人预览→用户本人发送或明确授权 Agent 经 `olk`/邮件工具发送（写操作需逐次批准）→回执/工单回填台账→定期查回复与 OTA 回归。
  4. 对七个域按「证据强度 × 用户影响」排序发送批次；麦克风报告依赖 M07 演练数据；投屏报告依赖 M16 SOP 与 M09 媒体。
  5. Downloads QA 树只做只读抽取与脱敏 manifest（Haiku 分片），不移动/不删除（清理走 M15/M14 的 qa-clean dry-run + 用户授权）。
- **建议执行者**：Claude builder lane（Haiku 并行起草/翻译/抽取，Sonnet 事实与隐私复核）；Codex 拥有 mailroute/渠道上下文与第三屏证据；用户核实 Gmail、预览并授权任何发送、跟踪工单。

### M09 真机验收矩阵/证据/媒体体系：device-smoke、COMMAND_MATRIX、soak/视频断言、统一 artifacts、证据 INDEX 与媒体标准

- **出处**：R45（AGY#66/#80/#81/#75、CODEX#25、CLAUDE#1）、R44/R87（AGY#60/#73/#76、CODEX#26、CLAUDE#1 媒体规范）、R21（AGY#60/#66、CODEX#25/#26 应用部署一条龙）、R66（AGY#80/#60/#66/#73、CODEX#26 无头验收）、R78（AGY#75、CODEX#31/#33、CLAUDE#1/AGY#80 QA 门禁）；关联 M02 命令矩阵、M05 截图、M08 QA 矩阵。
- **证据（已核实）**：13 个当前自研包 SHA 与 Release 匹配但 `foregroundApplicationTested=false`；无 `docs/device-evidence/INDEX.md`；`verify-all-repos.sh` 无 device stage；`scripts/device-smoke.sh` 不存在；app accept 链（16KB ELF 校验→签名→base+split SHA→`am start -W`→screencap→logcat FATAL/ANR→证据 JSON）在 W23 `c55c2d1` 本地分支、从未在真机跑；soak PSS 解析因 toybox grep 无 `\s` 导致 TotalPSSKB 恒 0、零份 1800s 报告；`capture-video` 无 ffprobe/音频断言；support-bundle 缺 logcat `-d`/crash/dropbox；媒体库无 MANIFEST/分层，四个 CLI demo 零录屏；`/tmp` 有 W6 VISUAL_REVIEW 材料（`media_batches.json` 94 组/795 文件）未完成目视评审；`docs/MEDIA_STANDARD.md` 与 `docs/media/MANIFEST.json` 不存在；PR 模板无媒体段；`scripts/media/check-media-consistency.py` 不存在。
- **缺口**：验收从「包装上了」到「前台跑通+证据归档+矩阵可复现」的体系缺失；媒体无标准/清单/CI；长稳与视频断言失效。
- **补做方案**：
  1. 修 soak Go 侧解析：`TOTAL PSS:\s*(\d+)` 改为 toybox 兼容正则（`[[:space:]]+` 或逐字段 `strings.Fields`），加夹具（真实 dumpsys meminfo 片段）与测试；补 1800s soak 报告模板与一次授权窗实跑（结果入 `docs/device-evidence/soak/`）。
  2. 修 `capture-video`：录制后 ffprobe 断言分辨率/帧率/时长/存在 AAC 音轨（`-map` 显式），加抽样帧检查（黑场/静帧/运动）；失败退出码非零。
  3. 新增 `scripts/device-smoke.sh`：单设备自动选 serial（多设备警告/`--serial`），按阶段跑 probe/doctor（M01）→root-check→wireless status/parity（M10）→capture-shot→app accept（M02 W23 链）→logs/bundle→输出 `artifacts/qa/<UTC>/` 统一目录与 `summary.json`；`verify-all-repos.sh` 增 device stage（默认跳过无设备，CI 用 mock）。
  4. support-bundle 增 `logcat -d`、`logcat -b crash`、`/data/system/dropbox` 只读导出、dumpsys 关键段；所有产物写 MANIFEST（sha256、命令、时间、serial 脱敏）。
  5. 聚合 QA 收据到 `docs/device-evidence/INDEX.md`（按能力/命令/应用列证据路径、verified-at、固件、结果）；由 device-smoke 生成 `COMMAND_MATRIX.md`（M02）。
  6. 媒体体系：`docs/MEDIA_STANDARD.md`（命名/分辨率/时长/脱敏/字幕/存放分层）、`docs/media/MANIFEST.json` + `scripts/media/check-media-consistency.py`（CI 校验引用存在、MANIFEST 一致、无未脱敏 serial/IP）；PR 模板加媒体段（M14）；把 `/tmp` 94 组/795 文件的目视评审用 Haiku 分片（图像理解）+ Sonnet 抽查，结论落 `docs/reviews/visual-review-20261204.md`，合格媒体入库。
  7. 制作 4 个 CLI 终端 demo（vhs/asciinema，隔离 HOME、脱敏：doctor/probe、wireless、capture-shot、app accept）与第 5 个真实头显样片；在一个预约 QA 窗由唯一 writer（建议 worker 名 `qa-gaps-recheck`）执行，避免与 Codex 设备会话冲突。
- **建议执行者**：Codex 为设备唯一 writer（持有设备/应用上下文与 W23 链）；Claude 负责脚本/聚合/媒体标准/Haiku 目视评审与 CI 检查；用户授予一个 QA 时间窗（头显空闲、可安装/启动）。

### M10 无线配对/对齐/重连/SSH 持久化：`wireless pair`、parity-check、watchdog、reboot 守卫与顶层 `ssh`，消除端口/身份口径漂移

- **出处**：R61（AGY#60/#23/#69/#56/#57/#61）、R62（AGY#23/#25/#37/#57/#73；SSH done_weak 被推翻）、R08（AGY#23/#25/#37/#57/#73 partial）、R60（AGY#25/#3/#60/#61 幂等一键入口）、R06†/R07†/R24†；物理矩阵与 `GAPS_connectivity.md` 连接册同源，本册交付 CLI/LaunchAgent/文档。
- **证据（已核实）**：Layer1 无线 ADB 现网可用且有三 transport（USB、LAN `192.168.31.x:5555`、tailcat 环回 `127.0.0.1:15555`）；但**从未做 Layer2 配对**（无 `wireless pair`，`_adb-tls-pairing` mDNS 未实现，6 位配对码靠人工）；无 `wireless parity-check`（USB vs LAN vs 环回的属性/包列表/ls 哈希/logcat/文件 sha/截图哈希/安装 SHA 对齐）；无 adb-connect 看门狗；设备侧 `/data/local/tmp` 守护无 autostart，重启恢复未验证（结构性死锁风险）；Mac 侧无 reboot-guard；无顶层 `spacepro ssh`；`bootstrap-ssh` 打印陈旧端口 2222 而生产转发/配置口径为 12222（核查时设备 sshd 实测监听 2222 pid 在跑，端口口径需统一），且不写 `~/.ssh/config.d/spacepro.conf`；`tailcat.log` 含明文 key（需轮换+清理）；`ssh -G spacepro` 生效 `IdentityAgent` 仍是 1Password（doctor 因此 false-green）；`one-click-setup.sh` 无断点续跑、reverse 端口漂移。
- **缺口**：无线从「当前会话能用」到「配对过、可对齐、断线自愈、重启持久、SSH 一键且身份确定」的产品闭环缺失；安全卫生（日志密钥、SSH agent 劫持）未处理。
- **补做方案**：
  1. 新 `internal/wireless`（Claude 独立 worktree，避免与 Codex PR#1 wireless 包冲突，先对齐接口）：`spacepro wireless pair`（mdns 发现 `_adb-tls-pairing._tcp` → 交互式引导输入 6 位码（不回显、不进日志）→ `adb pair` → 发现 TLS connect 端口 → `adb connect`；配对状态写 `~/.local/state/spacepro/wireless-pair.json` 0600）+ Fake adb runner 测试。
  2. `spacepro wireless parity-check [--serial]`：对 USB / LAN / `127.0.0.1:15555` 三通道比对 `getprop` 集合、`pm list packages` 哈希、`ls -l` 关键目录哈希、`logcat -d` 窗口、指定文件 sha256、screencap 哈希、已装包 SHA；输出差异 JSON + 退出码；修复 R57 的 `listening_ports=null` toybox 解析。
  3. `spacepro wireless reconnect` + 用户级 LaunchAgent `com.boulea7.spacepro-wireless-adb-watch`（周期 `adb connect` 已知端点 + 配对态校验，日志轮转）；`com.boulea7.spacepro-reboot-guard`（45s 周期、flock 单实例、`ssh spacepro true` 失败→幂等 `spacepro wireless up`）。
  4. 顶层 `spacepro ssh [-- <cmd>]`：优先 `ssh -F ~/.ssh/config spacepro`；`bootstrap-ssh` 改为写 `~/.ssh/config.d/spacepro.conf`（统一端口口径——先实测设备 sshd 端口与 Mac 转发端口的真实映射再定 2222/12222，文档与脚本同一常量）、`--key-glob` 选择密钥；doctor 的 SSH 检查改为断言 `ssh -G spacepro` 的**生效值**（`IdentityAgent=none`、`IdentitiesOnly=yes`、正确 IdentityFile/Port），不再只看配置文件。
  5. 安全卫生：轮换 tailcat 密钥、清理 `tailcat.log` 明文 key（保留脱敏归档）、zero-leak 增私钥/ Bearer 形态；配对码/密钥永不落日志。
  6. 用户授权的 `adb reboot` 演练：带时间戳采重启前后 adb/ssh/守护自启/三 transport 恢复，产出 `docs/SSH_REBOOT_VERIFICATION.md`；物理拔插/断网重连 20 次统计并入 parity 报告。
- **建议执行者**：Claude 独立 wireless worktree（代码+测试+LaunchAgent plist+文档，Haiku 写测试夹具与 runbook 初稿）；Codex 主树协调 PR#1 wireless 改动与设备上下文；用户授权 reboot/网络变更与密钥轮换窗口（正在使用的远程通道上禁止停代理/改路由/重启机器，遵守全局规则）。

### M11 Tailscale 路线裁决 + Tailcat 自愈/跨网验收：用户二选一，补 install/login/status/verify/uninstall 与 rollback、ACL 文档和热点证据

- **出处**：R09（AGY#25/#37/#57/#60/#73；done_weak 被推翻，怀疑论 04:19 独立复验）、R63（同主题 partial 深查）；与 M10 的 SSH/看门狗协同；`GAPS_connectivity.md` 网络册有 LAN 实测。
- **证据（已核实）**：Tailcat LAN 桥通路实测优秀（直连延迟/吞吐数据在连接册）；官方 Tailscale APK 1.104.7 于 12-02 由脚本安装但**从未登录**：`com.tailscale.ipn` 无服务进程、无 tailscale0/100.x 地址，Mac tailnet 7 个 peer（车队 Mac/日本 VPS 等）无头显节点；全部 24.5k 条连接记录为直连 LAN，无热点/DERP/跨网用户会话证据；安装脚本无 login/pin/hash 校验；无 ACL/uninstall/rollback 文档；spacepro 无 `wireless tailscale/tailcat` 子命令；写命令缺 RequireConfirm 门禁；`SHA256SUMS` 漏 tailcat 资产；Tailscale 登录可能需 FlClash 让出 VPN（用户 VPN 同意上下文）。
- **缺口**：路线未裁决；两条组网路径都缺产品化命令、验收与回滚；跨网/热点格无证据。
- **补做方案**：
  1. 请用户做路线裁决（文档先给决策表）：**Plan A** 登录官方 Tailscale 入同一 tailnet + tag/ACL（仅放行 ADB/SSH 端口）+ 验证 `100.x` ADB/SSH/延迟，必要时 FlClash 规则 yield；**Plan B** 正式 adopt Tailcat 为 primary（LAN/环回已验证），把 Tailscale 标注为「已装未登录、互斥备份」并补其卸载/禁用 SOP。
  2. 扩展 `spacepro wireless tailscale|tailcat install|login|status|verify|uninstall`：Tailscale authkey 仅经环境变量/安全注入（不写命令行/日志/仓库）；install 校验版本+SHA256+apksigner；`verify` 跑节点连通/端口/延迟/出口；写操作加 RequireConfirm。
  3. 新增 `scripts/tailcat-rollback.sh` 与 `docs/REMOTE_ACCESS_TAILSCALE_TAILCAT.md`：架构图、ACL 示例（最小端口）、密钥卫生（接 M10 轮换）、安装/卸载/回滚、reboot SOP、热点运行手册（iPhone/Android 热点 + 跨网）、与 FlClash VPN 共存/互斥。
  4. Mac 侧周期 doctor LaunchAgent + 设备 guard 脚本与日志轮转（与 M10 watchdog 合并为一个 `spacepro wireless guard`）；SHA256SUMS 补 tailcat。
  5. 授权窗口采热点/跨网证据（头显与 Mac 不同 LAN 或手机热点），记录 ADB/SSH/投屏可用性与延迟；结果回填文档与 `docs/device-evidence/`。
- **建议执行者**：Claude docs/CLI lane（命令+文档+脚本）；Codex 提供 Tailcat 主树上下文；用户做路线决策并给网络/登录授权窗口（Tailscale 登录需用户本人账号）。

### M12 FlClash 凭据残留清理（P0 安全）+ 同步产品化/回滚：删残留 YAML、vendor 导出器、`wireless flclash sync/rollback` 与零泄露加固

- **出处**：R64（AGY#38/#57/#60；done_weak 被推翻）、R10†；真实同步回路已验证（76 规则、用户 VPN 同意、probe 200、store pong）。
- **证据（已核实）**：**P0** 头显 `/sdcard/Download/FlClash-Sync/HomeStudio-SpacePro.yaml`（约 28.8KB，sha 前缀 `def2ebbf…`）仍含真实分流配置、密码/UUID/controller secret，同步流程的清理 trap 未删除它；安装脚本裸奔（无版本固定/SHA/apksigner/多设备断言）；Mac 导出器 `~/.local/share/pico-flclash-export/export_profile.py` 不在仓库；无 sync/rollback CLI；无 per-rule 退出标签；提交的签名-pinned picker 从未在真机运行；无媒体证据；headset 侧当前 FlClash tun0 `198.18.x.x/30` 活跃。
- **缺口**：凭据残留是当前最具体的泄露面；同步「能跑」但不可重复、不可回滚、无审计。
- **补做方案**：
  1. **先处置残留（需用户明确删除授权 + 设备窗）**：只读核对文件存在与哈希→删除该 YAML 及空目录→重新 probe 确认 FlClash 运行不受影响→在 `docs/feedback`/安全台账登记；把「同步结束清理暂存 YAML（含设备侧 Download 副本）」做成 sync 流程的强制 trap（成功/失败都清理，保留脱敏日志）。
  2. 把 Mac 导出器 sanitize 后 vendor 为 `scripts/export-mac-flclash-profile.py`（去除真实凭据模板化、参数化），加测试。
  3. 硬化 `scripts/install-flclash-apk.sh`：固定版本 + SHA256 + apksigner 校验、安装断言（包名/版本）、多设备 `--serial` 选择、失败回滚提示。
  4. 实现 `spacepro wireless flclash sync`：`mihomo -t` 配置校验门→Mac 侧 0600 备份→stage/picker（签名 pinned）→三次触摸等待（或 adb 自动化）→probe + 规则矩阵（76 规则逐条命中/退出标签）→Doze 白名单→清理；`flclash rollback` 恢复备份配置并复核。
  5. zero-leak 增 Clash 凭据模式（`password:`、UUID、`secret:`、controller 地址）与设备 YAML 路径扫描；用 controller 只读接口采集 headset 规则/链/出口 IP 矩阵（脱敏）；写 `docs/FLCLASH_RUNBOOK.md`（安装/同步/回滚/卸载/凭据卫生）与脱敏证据、真机截图。
- **建议执行者**：Codex 主树（拥有 FlClash 上下文与同步脚本）或 Claude 出 PR；删除残留与设备操作需用户授权/设备窗；Haiku 可做规则矩阵脱敏与文档。

### M13 一键 root 安全方案包：`ROOT_AND_BOOTLOADER.md`、helper 备份/回滚/双闸门、CI stub 测试与 Haiku 情报 sweep

- **出处**：R65（AGY#29/#56/#61 partial）、R11（AGY#29/#61；done_weak 被推翻）；锁定 verdict 是扎实地基（R01/R59 复证 `locked_retail`）。
- **证据（已核实）**：`spacepro system root-check` 真实、有测试、退出码 6 语义正确（locked_retail：`ro.boot.flash.locked=1`、verifiedbootstate=green、vbmeta locked、SELinux Enforcing、`ro.debuggable=0`、user build、Gunyah、AVF 仅 Protected Microdroid、`com.android.virtualization.terminal` 禁用）；但无 `docs/ROOT_AND_BOOTLOADER.md`（砖机/保修/合规/来源/日期缺失）；helper 缺 backup/rollback/交互风险确认；KernelSU `boot${slot}` vs `init_boot`  targeting  hazard 未文档化；`make root-check` 多设备时失败；Shizuku 未评估；无 Haiku 情报 sweep；root-detected 能力矩阵字段未加（当前未 root）。
- **缺口**：用户要的是「安全结论 + 可执行方案包」，不是一次 flash；当前只有检测，没有方案与护栏。
- **补做方案**：
  1. 写 `docs/ROOT_AND_BOOTLOADER.md`（2026-12-04 基线表）：锁定零售机 + 无公开 B3110 解锁路径的证据；路径矩阵（OEM unlock 现状 / Magisk patch init_boot / KernelSU GKI 与 slot  hazard / CVE 研究-only / rootless 替代：Shizuku、ADB shell、AVF Microdroid）；变砖风险分级与 A/B + EDL 恢复 runbook；保修与员工 COI 边界（只引公开 URL，不引公司材料）；来源表（URL + 访问日期 + 结论）。
  2. 增强 root helper：`root-check --json` 增多设备自动选 serial（`Makefile` 传 `--serial`）与 root-detected 时的能力矩阵字段；新增 `root backup`（manifest sha256；说明 shell 无法读块节点→需工厂镜像路径）、`root rollback`、双闸门 `--confirm-risk` + `--user-authorized` 或交互式输入 `ROOT-RISK`；stub adb/fastboot 的 CI 测试（不触真机）。
  3. Haiku 定向 sweep（GitHub/贴吧/B 站/Reddit/XDA 类公开源）→ `docs/research/claude-sweep/pico-root-feasibility.md`，Sonnet 核源与日期；SKILL 增 root 入口与「永不自动 flash」红线。
  4. 任何真实解锁/flash 只在用户未来逐次授权下进行；本簇交付物全部离线/只读。
- **建议执行者**：Claude 新 worktree `claude/root-safety-pack`（文档+helper 测试，与主树无文件重叠）；Haiku 情报分片；Sonnet 审合规/风险表述；Codex review root-check 集成；用户仅授权未来真实操作。

### M14 OSS 工程治理 + 安全基线 + PR 收口：治理文件、release/install 工程、CI 加固、依赖漏洞、zero-leak 扩展与 PR#1 线程消解

- **出处**：R12（AGY#25/#60/#61 公开仓库大厂基线 partial）、R46（AGY#27/#73/#75、CODEX#18 测试/CI/零泄露 partial）、R47/R88（AGY#63/#75/#76、CODEX#31/#33 打磨与 PR 标准）、R49（公开知识中枢/install 入口）；PR#1 评审 `docs/handoff/reviews/kit-1.md`（1 blocker + 8 major + 38 minor、13 步修复序）。
- **证据（已核实）**：CI 绿、Go 测试真实（race 16 包 ok）；但缺 CONTRIBUTING、ISSUE/PR 模板、CoC、SECURITY、dependabot、CHANGELOG、`scripts/install.sh`、`.github/workflows/release.yml`；README 无 badges/Install/SHA 段、计数漂移；`shellcheck` 18 findings 未门禁；zero-leak 模式窄（无手机/PII/历史/Clash 模式，合成 PII 漏报）；`x/crypto v0.33.0` 有 11 条 govulncheck 公告且在可达 sshd 路径（需 ≥v0.56.0）；覆盖率总 60%/sshd 26.3% 无阈值；CI 无 `timeout-minutes`、无 Android JVM/assemble、无 webspatial build 作业、action 未 pin SHA；PR#1 138 线程/116 未解决；7 个本地 cli 分支未推送；main 无分支保护、零合并 PR（一直直推）；仓库 health 约 42%。
- **缺口**：从「个人项目」到「可被陌生 Agent/用户信任的开源产品」的治理与安全基线缺失；PR#1 收口无主。
- **补做方案**：
  1. Claude 开 docs/governance PR（docs-only，与 PR#1 的 examples/* 低冲突）：`CONTRIBUTING.md`（中英、泳道/worktree/单一写入者/Haiku 规范）、`.github/PULL_REQUEST_TEMPLATE.md`（双语 checklist：测试、文档、媒体、零泄露、真机验证、i18n、pit ref）、`.github/ISSUE_TEMPLATE/`（bug/feature/device-evidence）、`CODE_OF_CONDUCT.md`、`SECURITY.md`（含凭据泄露处置与 PICO 报告渠道边界）、`CHANGELOG.md`（backfill v0.2/v0.3 + Unreleased v0.4.0）、dependabot.yml；README 加 badges、Install（`install.sh`/二进制/SHA256SUMS）、计数生成说明、「新 Agent 先读 AGENTS.md」。
  2. `scripts/install.sh`（macOS/Linux：检测架构、下载 release、校验 SHA256、安装到 `~/.local/bin`、`spacepro doctor` 引导）与 `.github/workflows/release.yml`（tag 矩阵 darwin/linux arm64/amd64、SHA256SUMS、changelog 附注、不可变 release）；与 M02 v0.4.0 同批。
  3. CI 加固：所有 job 加 `timeout-minutes`；actions pin 到 SHA；ci.yml 增 Android（JVM 单测 + `assembleDebug` 示例）与 webspatial（npm ci + build，补 package-lock）作业；加 shellcheck（先清 18 findings）、golangci-lint（M02）、govulncheck、覆盖率阈值（渐进）、递归链接检查、`check-pitfall-registry`、`check-media-consistency`、CLI Examples 一致性。
  4. 安全：升级 `x/crypto`/`x/sys` 至无公告版本，`go test -race` + govulncheck 干净；重建 sshd 二进制并在授权窗口重部署；扩展 zero-leak（PII 模式：手机号/身份证/邮箱/姓名启发式、shell history 扫描、Clash/私钥模式、fixture 与 doc-example 豁免标注），先修当前 autosync 两红灯（M15 第 0 步）。
  5. PR#1 收口：用 `reviews/kit-1.md` 的 13 步修复序由 Codex 主会话处理 B1（无真机媒体，接 M09）与 M1–M8；Claude 提供 GraphQL thread  triage 表与可独立的 docs/测试补丁；用户授权后合并 PR#1、开启 main 分支保护（要求 CI + review）、发布 v0.4.0；7 个本地分支逐个 rebase/推送/开 PR 或归档。
- **建议执行者**：Claude governance PR（文档/脚本/CI yaml，Haiku 起草模板与 CHANGELOG，Sonnet 审）；Codex 负责 PR#1 代码修复与依赖升级；用户授权合并、分支保护与 release。

### M15 调研/知识成果合流主线 + 统一台账 + 协作规范：修 autosync 红灯、落 34+ 待提交文档、开 docs-only PR、建 LEDGER/audit-board 与根 AGENTS.md/INDEX/扇出脚本

- **出处**：R39（AGY#34/#36/#60/#71/#78、CODEX#26/#30、CLAUDE#1/#2 社区调研合流 partial）、R82（同主题持续 sweep；done_weak 被推翻）、R40（OpenLark 回扫 done_well upheld=true，残留 7 项）、R83（OpenLark W4/W8 收口 partial）、R14/R50（BOARD/台账覆盖）、R42（IDEAS 库）、R48（提示词追溯+怀疑论机制）、R13†（全量同步）、R89（多 Agent 协作规范）、R81（极客湾笔记入库）；本 GAPS 波次本身即该簇的一部分。
- **证据（已核实）**：语料真实且高质量——26 份 sweep + 12 份 brainstorm（约 1.57 万行/3.5k URL，Haiku 证明）、`EARLY_USER_THEMES.md`（367 行）、`LAUNCH_PUBLIC_FACTS.md`（285 行/101 URL）已在 `claude/takeover-board` 提交推送且隐私扫描干净；但大量成果 stranded：`CLI_PROPOSALS.md`、`BUG_REPORTS.md`、`CONTEST_LEDGER.md`、`COMMUNITY_PULSE.md`、`RANKING.md`、`compliance/`、`clones/`、四份 GAPS、`reviews/` 7 份、`depth-2d3d.md` 等全部未跟踪（本 worktree `git status` 实证 40+ 条目）；autosync 自 04:02 红灯（depth-2d3d:3 真实 SN；GAZEDROP:437 字面 GitHub PAT 前缀串自匹配）；无 `IDEAS_LEDGER`/`FACT_LEDGER`/`REQUIREMENT_TRACEABILITY`/audit-board 脚本；`IDEAS.md` 仅 2 条陈旧条目；根 `AGENTS.md` 是 3 行未跟踪 Ego-QA 指针，缺六要素；`docs/handoff/` 无 INDEX；`scripts/workflow-fanout.sh`、`scripts/qa-clean.sh`  absent；11.6G QA 树 + 约 17 worktree 未管理；CyberDeck「live coding」叙事与取证矛盾（`ECOSYSTEM_AND_REVIEWS.md:32` 等）；OpenLark 核心已被怀疑论 byte-identical 复证（两篇指定文档 live 导出与私有归档逐字节一致、第三篇 JSON 树 631 blocks/16 outlines、关键消息命中、332 次调用全只读；内部文档 ID 不入公开仓），残留为分支无 PR、BOARD W8 未闭、审计误报、验证记录未落地。
- **缺口**：知识生产能力强但「合流-台账-规范-清理」主线未建，导致各 lane 成果重复核查、无法被后续 Agent 可靠接续；这是解锁 M05/M08/M19/M20/M21 材料落地的总闸。
- **补做方案**：
  1. **收口 autosync 红灯**：两处原命中（`depth-2d3d.md:3` 序列号、`GAZEDROP_AGENT_CONTEXT_DIRECTION.md:437` 的 PAT 前缀自匹配）在 04:27 复测时已被各自原 lane 脱敏修复，`bash scripts/zero-leak-audit.sh` 已 RC=0（本 GAPS 文件自身亦通过全部五条模式）；本簇剩余动作是确认 autosync 下一周期日志转绿、把本批 GAPS/reviews/调研/BOARD 活编辑提交推送 `claude/takeover-board`（提交身份用个人配置；本核查 lane 不自行提交），提交后复跑审计并 `git log` 核验；若周期仍红，按脱敏模式处理新命中（新文档不得原样重复 `github_pat` 加下划线这类检测器前缀串）。
  2. 开 docs-only PR `claude/takeover-board → main`（rebase 到 `564f960`；docs-only 与 PR#1 代码低冲突；若 PR#1 先合并则 rebase）；PR 描述含隐私扫描结果与文件清单。
  3. 建 `docs/LEDGER.md` + `ledger/requirements.json`：119 条三段提示词 + 11 条新 Codex + CLAUDE#5，字段 `id/ref/prompt_summary/status/evidence/owner/verified-at`；写 `scripts/audit-board.py`（四要素、done 必须有证据路径、artifact 存在性、prompt-ID 覆盖、gh/adb 漂移检查）并入 Makefile/CI（M14）。
  4. 建 `docs/IDEAS_LEDGER.md` + `idea-ledger.csv` + `scripts/ideas-ledger.py`：Haiku 分片从 119+ ideas 与各 GAPS/INTENT_MAP 抽取去重（ID `IDEA-2026-NNN`、主题、出处、状态、关联 M 簇/PR），Sonnet 复核；`FACT_LEDGER` 收录极客湾等可核查事实（来源 URL+时间戳+复核状态）；修正 CyberDeck 叙事矛盾并在 `ECOSYSTEM_AND_REVIEWS.md`/WIRELESS 加更正注记；补 APP_FUNCTIONS_CATALOG ↔ store-clones/depth-2d3d/RANKING 双向链接。
  5. 写根 `AGENTS.md`（7 节）：onboarding 入口（先读 ONBOARDING/PLAYBOOK）；lane/worktree 单一写入者 + `docs/WORKTREE_REGISTRY.md`；BOARD 更新规则；Haiku 任务卡 schema + 并发 8–16 与负载/内存/网关退避 + `journal.jsonl`/`--resume` + 模型路由（haiku 主力/sonnet 关键/opus 裁决）；临时产物与清理规则（禁裸 `rm -rf`、`scripts/qa-clean.sh --dry-run` 白名单）；授权/隐私/公司边界（CorpLink 与公司材料隔离、WARP 规则按全局 AGENTS）；handoff/trace 协议（`docs/handoff/traces/` + INDEX）。主树那份 3 行未跟踪 AGENTS.md 的 Ego QA 内容并入「设备 QA 入口」或保留为 skill 引用，去留由 Codex 按授权处理。
  6. 建 `docs/handoff/INDEX.md`（GAPS 五册、MASTER_BACKLOG、各专题册、reviews/、traces/、脚本模板、最近复核日期）；对 BOARD W5/W6 悬挂的 TRACE_CRITIQUE 四件套与 VISUAL_REVIEW：补做或在 INDEX/BOARD 明确标注已由 GAPS_* 与 AGENT_KILLER_LOOP_AUDIT 替代。
  7. 落 `scripts/workflow-fanout.sh`（容量预检、journal、`--resume`、verdict schema）与 `scripts/qa-clean.sh`（dry-run+白名单）；资源清理（`~/Downloads/PICO-XR-QA-2026-12-03|04` 约 11.6G、约 17 worktree、9 个 Buffin guidance 树）只出清单与 dry-run，删除逐项等用户授权；是否注册定期只读 sweep/audit LaunchAgent 由用户决定。
  8. OpenLark 残留：把 R40 复核记录（含 byte-identical 证据与 7 项瑕疵）落 `docs/handoff/OPENLARK_PARITY_MATRIX.md`（已存在未跟踪，补复核结论）；BOARD W8 按证据闭项；R83 的 W4/W8 收口随本 PR。
- **建议执行者**：Claude takeover 编排 lane + Haiku 大批量起草/抽取/索引（本 GAPS 波次是其第一扇出），Sonnet 怀疑论复核；Codex 作为泳道规范共同确认方（主树 AGENTS.md 处置、PR 合并顺序、单一写入者承诺）；用户授权治理 PR 合入、清理与 LaunchAgent。

### M16 场景模式 `spacepro mode` + 投屏/直播标准 SOP：统一 preflight/run/rollback，补 CAST runbook、orientation 清单与 FLV 停滞守护

- **出处**：R67（AGY#60/#37/#56/#80/#4/#6…#56）、R71（AGY#4/#6/#9/#13/#16/#19/#24/#44/#46/#47/#53/#55/#56）、R04†；设备/链路验收细节以 `GAPS_connectivity.md` P03–P06/P16 为准，本册交付编排命令与文档。
- **证据（已核实）**：现有 `xr workspace` 只是窗口布局预设，且依赖未安装的 `@picoxr/pico-cli`、bash/Go 配方漂移、无确认门；定型投屏链路（PICO 原生 4K HTTP-FLV 端口 3342 → tailcat 环回 `127.0.0.1:13342` → OBS 33.0.3 推荐场景/profile 1080p60/虚拟相机）曾被用户明确认可（AGY#56，12-02），但 04:00 凌晨原生端点 404/DEVICE_BUSY/ALREADY_ERROR（三屏/PDC 互斥），live OBS 节目场景漂移到指向已下线 `127.0.0.1:18999` 的 browser_source 死源（obs-websocket 只读实测）；无 `docs/CAST_MEETING_LIVE_RUNBOOK.md`、无 L/R 朝向清单；FLV 周期性 `av_read_frame failed: -5` 停滞无 guard；obs-doctor 不审计场景/源 URL；profile 名 1080p60 与实际设备编码器 4K30 口径混淆；B 站 RTMP 零次验证；Channel-149 口径矛盾（M05）。
- **缺口**：场景编排没有产品化（工具链探测、台账、前后快照、回滚）；投屏/会议/直播缺新人可复现 SOP 与三点验收；死源/停滞无自动诊断与守护。
- **补做方案**：
  1. 新 `internal/mode` + `spacepro mode list|preflight <recipe>|run <recipe> [--confirm]|rollback <run-id>`：recipe 为 `coding`/`meeting`/`focus`/`recall`（YAML），preflight 探测 OBS/飞书/Tailscale/FlClash/adb/S60/pico-cli（复用 M01/M04 resolver），run 写 ledger（run-id、before-state 快照、每步命令与结果），失败按快照 rollback；写动作一律 RequireConfirm。
  2. `docs/CAST_MEETING_LIVE_RUNBOOK.md` 九步：权限与互斥检查（退出 PICO Connect 三屏或明确共存）→ FLV start/touping 地址 → 参数表（实测 4K30 原生 vs 目标 1080p60 的真实口径、码率/ABR）→ 音频路由/S60（接 M07）→ L/R 朝向 checklist（display-cadence 编号卡）→ 禁用光学流/18999 死源 → 飞书窗口共享验收（推荐共享 OBS 投影窗口）→ B 站 RTMP 最短首推 → 故障手册与证据台账。
  3. 增强 `cast obs-doctor`：读 OBS 场景 JSON/websocket，审计死 URL、负 scale、rot/flip 滤镜、节目场景与推荐场景漂移，命中附 `pit_refs`；新增 `cast guard`（FLV 停滞检测：`av_read_frame`/帧时间戳间隙 → 自动重连/重启 flv-start，次数与恢复时延入台账）。
  4. 授权窗与 M09 媒体窗合并执行：三点截图/录像（源/OBS/会议端）、B 站短流（用户账号与推流授权）、30 分钟稳定性；证据入 `docs/device-evidence/cast/`。
- **建议执行者**：Claude mode 编排离线开发 + runbook/清单（Haiku 起草）；Codex 拥有 OBS/cast 代码与设备操作（单一写入者）；用户给会议/B 站窗口与账号授权。

### M17 Apple Watch / 1Password wear-guard 修复与真机演示：修 plist PATH/serial、keepawake 自动选机、watch-check 解析与 10 分钟物理验收

- **出处**：R31/R75（AGY#48/#60；partial）；需求侧见 `GAPS_ideas-ecosystem.md`。
- **证据（已核实）**：`wear-guard`（Apple Watch 解锁 Mac、1Password 联动、keepawake）代码与文档真实，分支 `claude/cli-wear-guard-fix` 存在且干净（零提交）；`renderLaunchAgentPlist` 的 EnvironmentVariables PATH 有缺陷；keepawake install 不解析/不自动选择 B3110 USB serial 且不传 `--device`；adb Binary 缺 homebrew 回退；`watch-check` 未解析 `sharingd` AutoUnlock* 键与 ssh/git 的 1Password 接线；无测试覆盖 plist 渲染；从未部署验收；无 `docs/MAC_WATCH_UNLOCK_FIELD_REPORT.md` 与演示视频；物理验收格（Watch 靠近解锁、Watch 批准操作、iPhone Mirroring 码）未取得。
- **缺口**：两个可复现静默安装失败未修；检测项不全；无真机签收与演示。
- **补做方案**：
  1. 在 `claude/cli-wear-guard-fix` 上落修复：plist EnvironmentVariables 显式 PATH（含 homebrew/`~/.local/bin`）与 serial 注入；keepawake 用 M01 的设备选择器自动选 B3110（多设备警告/`--device`）；adb 解析加 `/opt/homebrew/bin/adb`、`/usr/local/bin/adb` 回退；`watch-check` 读 `sharingd` AutoUnlock 键（`defaults read com.apple.sharingd` 只读）、校验 ssh/git 凭据链与 1Password CLI 接线；补 plist 渲染与命令测试。
  2. 更新 CLI 文档小节与 Shortcuts 配方；对齐双条件/TTL 语义与 IDEAS 复选框（M15 ledger）。
  3. 用户 10 分钟物理窗：佩戴 Watch→caffeinate/防睡眠断言、Watch 解锁 Mac、Watch 批准 1Password/ssh 操作、iPhone Mirroring 验证码流程；录屏+脱敏截图产出 `docs/MAC_WATCH_UNLOCK_FIELD_REPORT.md` 与 demo（M09 媒体规范）。
- **建议执行者**：Claude `pico-kit-claude-wear-guard-fix` lane（代码+测试+文档）；用户物理在场；Sonnet 审。

### M18 手柄/腰带/主机外设专场 + CLI 检测缺陷：修 input-probe 路径与误报、controller-check 权限、gaming 安装回退，建兼容矩阵与硬件会话

- **出处**：R74（AGY#50/#60/#63；partial）、R32†；外设需求侧见 `GAPS_games-clones.md`/`GAPS_ideas-ecosystem.md`。
- **证据（已核实）**：`docs/CONTROLLERS_AND_TRACKERS.md`、`CONTROLLER_COMPAT_MATRIX.md`（本 worktree 未跟踪）、`scripts/controller-matrix-check.sh`（未跟踪）与 harness NDJSON 遥测已备且有测试；但 `input-probe` 从 XRRuntime.apk 提取 `libpxrruntime` 的路径硬编码错误（报 170 扩展的假置信）；真实控制器置信度不足；`controller-check` 用 `/proc/bus/input/devices` 在 shell 下 Permission denied（应改 `dumpsys input`/`getevent -pl`）；Go gaming 安装在无 `GITHUB_TOKEN` 时 `gh api` 403（需 `gh auth token` 回退，与 M04 R56 同修）；多设备 serial 不自动选择/警告；官方手柄 + Motion Tracker 腰带/踝带据称已到货，用户有 2×PS5/2×Switch/1×Xbox 手柄，但零物理配对实测；Chiaki/PS5 未安装；无 `CONTROLLER_TRACKER_FIELD_REPORT.md` 与矩阵媒体。
- **缺口**：检测命令有假阳性/权限缺陷；兼容矩阵只有文档骨架；60–90 分钟硬件专场未排。
- **补做方案**：
  1. 修 input-probe 的 APK 内库提取（用 `unzip -l`/`apktool` 或直接解析已安装包 nativeLibraryDir，按 ABI 选 `libpxrruntime.so`），扩展枚举与置信度基于真实符号/设备节点；controller-check 改 `dumpsys input` + `getevent -pl`（只读），加 fixture；多设备统一 serial 选择。
  2. gaming 安装加 `gh auth token`/`GITHUB_TOKEN` 回退与失败分类；`scripts/controller-matrix-check.sh` 接入 `spacepro` JSON 与 NDJSON harness。
  3. 完善 `docs/CONTROLLER_COMPAT_MATRIX.md`（设备×配对方式×按键映射×震动×体感×追踪腰带×已知问题×证据）与 `docs/CONTROLLER_TRACKER_FIELD_REPORT.md` 骨架；Haiku 预填公开兼容资料（只引公开源+日期）。
  4. 排 60–90 分钟硬件窗（唯一 writer）：官方控制器与腰带/踝带配对、`dumpsys input`/getevent 留证、Chiaki 安装与 PS5 Remote Play 跑通（PSN 登录由用户输入）、各手柄映射；产出矩阵实测列与脱敏媒体。
- **建议执行者**：Claude CLI 修复 + Haiku 预填矩阵；Codex 评审；用户提供硬件与 PSN 登录窗。

### M19 官方资源导航 RESOURCES + 链接巡检 + 问卷草稿：resources.yaml/检查脚本/周 CI，修正京东与投屏地址，问卷草稿只备不提交

- **出处**：R85（AGY#2/#3/#21/#27/#79、CODEX#20；partial）、R43（AGY#21/#79、CODEX#20）、R35†（DP/PCVR 公测问卷）。
- **证据（已核实）**：README 仅 3 个链接；`docs/official/LAUNCH_PUBLIC_FACTS.md` 有 153 个 URL 事实但在 takeover 分支未合主线；无 `docs/RESOURCES.md`/`resources.yaml`/链接检查脚本/周计划；京东条目误标「自营」（应为 POP 蔡司旗舰店，价格口径 ¥599 首发/¥899 列表、12-06 窗口需核价）；正确投屏地址 `https://touping.picoxr.com/` 未入主线，`pico-xr.com`/IDN 为 NXDOMAIN 死域；PICO Connect 20.6.7.8（434,537,053B）与 PDC 1.5.1（158,175,990B）的版本/校验和/公证未登记；`docs/beta/DP_PCVR_QUESTIONNAIRE_DRAFT.md` 与设备清单模板不存在；问卷真实填写在用户 Chrome/私人笔记，Agent 不得提交。
- **缺口**：资源导航与定期核查缺失；关键地址/价格/校验和口径需更正；问卷只有素材没有草稿与设备清单模板。
- **补做方案**：
  1. 建 `docs/RESOURCES.md` + `docs/resources.yaml`（分类：官方下载/投屏/开发者/商店/社区/配件；字段 url、用途、版本、sha256/大小、codesign/notarization、核查日期、状态）；`scripts/check-resource-links.py`（UA/超时/重试/反爬分类、JSON+ dated 报告、`--check` 退出码）+ `.github/workflows/link-check.yml` 周调度（M14 CI）。
  2. 更正：京东改 POP 蔡司旗舰店并加「价格以当日页面为准」与核价日期；加入 `https://touping.picoxr.com/`；把 `pico-xr.com` 等死域标 NXDOMAIN/勿用；登记 PICO Connect/PDC 版本与校验和（只读下载核对，不安装）。
  3. 写 `docs/beta/DP_PCVR_QUESTIONNAIRE_DRAFT.md`（中英，头部醒目标注「已完善未提交，Agent 不得提交」；设备 inventory：6 Mac/1 Win/2 PS5/2 Switch/1 Xbox/Pro 6000+4070Ti；无 PII）+ `docs/templates/DEVICE_INVENTORY_TEMPLATE.md/.csv`；真实问卷由用户在 Chrome 本人填写提交。
  4. 链接检查先跑一次出基线报告（反爬/403 与真死链分类，避免误报）。
- **建议执行者**：Claude docs/Haiku lane（Haiku 核链接与价格分片、起草问卷）；Sonnet 核事实；用户只负责问卷提交与京东价格确认。

### M20 开发栈每栈可构建 Demo + 感知探针存档 + 设计指南合并：Android/OpenXR/Unity/WebSpatial 可构建，AVP 映射成 18–22 行带来源表

- **出处**：R54（AGY#29/#30/#31/#32/#33/#56 partial）、R18†、R37/R79（AGY#60/#61 AVP 踩坑映射）、R38（差异化矩阵）、R80（移动/平板/桌面→visionOS/Space OS 设计迁移）、R81（极客湾笔记入库，与 M15 交叉）。
- **证据（已核实）**：`docs/TOOLCHAIN...`/SPATIAL_DEV_ROUTES 类文档在 main 真实但缺六要素（macOS/Windows 环境变量 JAVA_HOME/ANDROID_HOME/NDK/Node20/Unity）；`openxr-native` 是探针代码但不是可构建 NativeActivity+Gradle APK（boundary rect/passthrough/depth readback 无存档）；unity-spatial 是文档路线而非真实工程或 pico-cli 模板生成；CI 无 Android/WebSpatial 作业（M14）；`docs/VISIONOS...` 目标文档 12 条坑 0 链接，而 `avp-dev-pitfalls`（387 行/65 URL）与 `avp-design-porting.md` 在未合并分支；spatial-lint 30 规则真实但 README 计数 27→30 漂移、无 `spacepro lint`/`perf-gate`；无一次设计评审记录；boundary/passthrough/depth 真机证据未归档；`geekerwan.md`（187 行/63 时间戳，经独立复核）在 takeover 分支待合（M15）。
- **缺口**：文档路线≠可构建 Demo；设计指南两份未合并、来源不足；lint 未进 CLI/门禁；感知能力无真机存档。
- **补做方案**：
  1. 重写 TOOLCHAIN/SPATIAL_DEV_ROUTES 每栈六要素（环境变量、版本、创建命令、构建、安装、验收），macOS+Windows 双栏。
  2. 把 `examples/openxr-native` 做成可构建 NativeActivity+Gradle APK 探针（边界矩形/passthrough/depth readback 三页），CI 加 Android JVM+assemble（M14）；或明确 vendor OpenXR SDK 的步骤；unity-spatial 要么落真实 Unity 工程（需用户授权装 Unity/模块），要么用 pico-cli 模板生成并记录；WebSpatial 补 package-lock 与 build CI。
  3. 合并 `avp-design-porting.md` 与 VISIONOS 文档为 canonical `docs/SPATIAL_MIGRATION_DESIGN_GUIDE.md`：IA、眼手交互、窗口、Liquid Glass/光照、动效/ reduced-motion、perf 预算、2D→spatial checklist、本地案例图；AVP 坑映射扩到 18–22 行且每行带可核查来源（修 8 个断链，递归链接 CI）；差异化矩阵（AVP 做不到/Pico 能做：分体算力/光纤/坞/root 边界/Tailscale 等，诚实分级）。
  4. 把 spatial-lint 包成 `spacepro lint`（规则集）与 `spacepro perf-gate`（预算），修 README 计数；跑一次 guide-anchored 设计评审产出 `docs/reviews/design-review-20261204.md`，修 GazeDrop/NetSight lint 违规（与 GAPS_own-apps 协调）。
  5. 授权设备窗跑 boundary/passthrough/depth 探针并归档截图/读数（M09）；Unity 构建与真机存档需用户授权安装 Unity。
- **建议执行者**：Claude 指南/规则/文档 lane（Haiku 来源整理与映射初稿）；Codex 负责 CI Android/examples 与设备；用户授权 Unity 安装/设备窗。

### M21 比赛/上架/COI 时间敏感作战包：金陀螺 12-06 倒计时、Space Program 12-19 截止，落台账/合规草稿/截图包，COI 与提交由用户本人裁决

- **出处**：R86（AGY#63、CODEX#20/#33、CLAUDE#3；partial）、R36（同主题）；`docs/CONTEST_LEDGER.md` 与 `docs/compliance/` 已在本 worktree 未跟踪（M15 合流）。
- **证据（已核实）**：规则研究扎实（`docs/CONTESTS_AND_AWARDS.md` 等在 main）；**金陀螺 deadline 2026-12-06（核查时仅剩约 2 天）**；PICO Space Program 中国区报名/交件 **2026-12-19 09:00 CST**（剩 15 天），Global Devpost 赛道 2027-02-01；`CONTEST_LEDGER.md`、`MONETIZATION_PLAN.md`、`docs/compliance/` 草稿未跟踪；COI 未裁决——Devpost 排除 ByteDance 关联员工现金奖，中国区需实名+税务；用户需在 A 参评 / B 开源展示 / C 外部队友间选择；提交材料缺口：release keystore/CI secrets/签名配置（Codex）、1800s soak 报告（M09，当前零份）、<180s 真实多窗口编辑演示（现有 showcase 仅 4.3–10.3s；CONTEST_SUBMISSION_KIT 复选框有假勾）、Neon 改名 PR 合并与 IP 清理（Kiroshi/2077/Trisolaran 字符串）、HoloVoice v0.2.1 替换未签名包、4–7 张 2560×1440 截图与 icon 桶、隐私政策中英（T58）、COI 问询草稿与注册字段粘贴稿。
- **缺口**：时间最紧的外部承诺，但材料/合规/账号/签名均未闭环；Agent 不得代提交或代做 COI 决定。
- **补做方案**：
  1. 立即（12-04）：M15 先把 `CONTEST_LEDGER.md`/`compliance/` 提交合流；BOARD 加 W33 倒计时；Claude 产出 COI 问询邮件草稿（致赛事/雇主合规，只陈述事实）、三套参评路径决策表（A/B/C 的资格、奖金、IP、时间）、注册字段粘贴稿、隐私政策 zh/en（T58，零 PII）。
  2. Haiku 并行产出 4–7 张 2560×1440 截图清单与 icon 桶规格（实际截图走 M09 设备窗/已有 Release 素材抽帧）；Sonnet 做 IP/隐私审（Neon 等改名与字符串清理清单交 Codex）。
  3. Codex  lane：release keystore 与 CI secrets 方案（不入库密钥）、签名配置、1800s soak（M09 修复后）、<180s 真实多窗口编辑视频（唯一设备窗）、修正 CONTEST_SUBMISSION_KIT 假复选、Neon rename PR 合并、HoloVoice v0.2.1 签名替换。
  4. 用户本人：完成 COI/雇主合规决定、注册 developer-cn/实名/税务、选择路径、亲自提交；Agent 只备料与核对。金陀螺若 12-06 前来不及完整包，按台账记录放弃/延期决策，不做虚假勾选。
- **建议执行者**：Claude prep/Haiku 备料（本簇可与 M15 同扇出）；Codex 签名/soak/视频/IP；用户做 COI/账号/提交（时间窗最紧，建议本波 Workflow 后立即启动）。

---

## 2. 做了但不够好（done_weak，缺口经对抗复核属实；裁决已并入对应 M 簇）

| 记录 | 原自评 | 怀疑论复核要点（`refute.upheld=false`） | 收口簇 |
|---|---|---|---|
| R52 | spacepro CLI 生产级超级工具 done_weak | 80 命令/race/CI 底座真实，但无 app 组、无 Examples/lint/矩阵、发布口径 72/61 vs 80、audio-guard status 挂起、MCP 写旁路 | M02 |
| R55 | MCP server 完整可用 done_weak | 协议/测试真实，但四客户端零挂载、零真实调用、0/68 examples、无日志/文件工具、install WIP 未落地 | M03 |
| R51 | 零基础指引 done_weak | PLAYBOOK/SKILL 真实，但无全新 Agent 走查、导出布局错、Windows 一行、无失败树/截图、死脚本与 149 口径矛盾 | M05 |
| R62 | 设备 SSH 打通 done_weak | rootless SSH 现网可用，但无重启持久化证据、无顶层 `spacepro ssh`、端口口径漂移、bootstrap 不写 config、tailcat.log 明文 key、`ssh -G` 仍走 1Password agent | M10 |
| R09 | Tailscale/Tailcat 组网 done_weak | Tailcat LAN 优秀，但官方 Tailscale 1.104.7 装而未登录（无进程/无 100.x/7 peer 无头显）、无热点/DERP 证据、无 ACL/rollback/CLI、SHA 漏资产 | M11 |
| R64 | FlClash 同步 done_weak | 真实同步回路（76 规则/probe 200/pong）验证过，但设备侧凭据 YAML 残留未删（P0）、安装脚本裸、导出器不在仓、无 sync/rollback CLI 与规则标签 | M12 |
| R11 | 一键 root 工具 done_weak | root-check/locked  verdict 扎实，但无 ROOT 文档、helper 无 backup/rollback/双闸门、多设备 make 失败、Shizuku/情报缺失 | M13 |
| R82 | 社区调研持续遍历 done_weak | 语料量与质量经 Haiku 证明，但无 IDEAS_LEDGER/csv/脚本、IDEAS.md 仅 2 条、无周期 sweep、分支未合且 autosync 红、小红书未直接采集、NetSight 配对闭环缺 | M15 |

此外，宽口径审计中还有一批「业务结果真实且被使用、但验收闭环不足」的 done_weak 能力（不在本 DATA 的 8 条 refute 内，详见兄弟分册）：Tailcat LAN 桥（→M11/M10）、FlClash 同步循环（→M12）、SSH rootless 链（→M10）、MCP 核心（→M03）、onboarding 三件套（→M05）、super CLI 诊断核心（→M02）、社区研究语料（→M15）、AVP/spatial-lint 30 规则（→M20）、GazeDrop/NetSight/HoloVoice/Neon/Persona/Buffin 应用 PR 与 SHA 匹配的在机包（前台验收 pending，→ `GAPS_own-apps.md`/`GAPS_games-clones.md` 与 M09）。

## 3. 确认做好（done_well 且怀疑论 upheld=true）

- **R40 OpenLark 只读回扫与脱敏公开知识入库**（AGY 多源、CODEX#7/#16/#20/#26、CLAUDE#2）：怀疑论者 2026-12-04 04:18–04:35 全程只读独立复证——`olk auth status` 登录态 live（sync=live/frontier、backlog=0）；三篇指定文档中两篇的 live 导出与私有归档 byte-identical（其中一篇导出 10,529 字符 vs 声称 10,528，差末尾换行），第三篇 JSON 树实测 blockCount=631、outline=16（内部文档标识不写入本公开文件）；关键消息抽查命中（含 DP 三阶段表述、关键 thread maxPosition 38）；tail 窗口 02:40–04:35 零新增 PICO 命中；`docs/community/EARLY_USER_THEMES.md`（367 行）与 `docs/official/LAUNCH_PUBLIC_FACTS.md`（285 行/101 URL）已在 `claude/takeover-board` 提交推送且隐私扫描干净；332 次 OpenLark MCP 调用全部只读、零回复/零写入；私有笔记物理在 git 外且 harvest `.gitignore=*`。
  - 不影响成立的残留 7 项（并入 M15）：分支尚无 PR、BOARD W8 未闭、autosync 审计误报/真命中待清、复核记录未以结论形式落 handoff、个别 typo（如 `spacepro app-function` 缺 `xr`）、R1/G10 用户裁决悬挂、W4/W8 台账更新。

## 4. 无法核实与待用户窗口（U 格）

以下格子本轮只读约束/并行占用/硬件不在场/外部依赖下无法取得最后证据；**不是需求不存在**，恢复条件与责任簇如下：

1. 物理控制器与 Motion Tracker 腰带/踝带配对、按键/震动/体感矩阵（M18；需 60–90 分钟硬件窗）。
2. Windows（RTX 4070 Ti）经拓展坞 DP/HDMI 看到真实桌面的头显画面（`GAPS_connectivity` P09；需用户操作 Windows/坞切换）。
3. 双方飞书真人会议签收（随机口令转述、无回声/卡顿）与 10 分钟麦克风演练（M07/M16；需第二参会端与用户会议窗）。
4. B 站 RTMP 最短直播验证（M16/M21；需用户直播账号与推流授权）。
5. 头显 `adb reboot` 后无线/SSH/设备守护持久化与 Mac reboot-guard（M10；需用户 reboot 授权，避开在用远程通道）。
6. 热点/跨网 Tailscale/Tailcat 验收与 Tailscale 同 tailnet 登录（M11；需用户路线裁决、账号与网络窗）。
7. 6GHz/Wi-Fi 7 600Mbps 环境与坞四线刷新率矩阵（R29/R70、`GAPS_connectivity` P07；需实体接线与环境）。
8. Apple Watch 解锁 Mac / Watch 批准 / iPhone Mirroring 物理演示（M17；需用户 10 分钟在场）。
9. Shizuku 安装与 root/flash 任何真实操作（M13；仅未来逐次授权）。
10. PICO 官方工单回复/第三屏邮件跟进、反馈发送授权与回执（M08；需用户查 Gmail 与预览授权）。
11. 比赛 COI/雇主合规裁决、developer-cn 实名/税务、金陀螺/Space Program 提交（M21；只能用户本人）。
12. 京东 POP 蔡司旗舰店实时价格与库存（M19；以当日页面为准）。
13. 1800s soak 长稳、4 个 CLI demo 录屏、第 5 个真机样片、MCP 四客户端真实挂载录制（M09/M03；需统一 QA 设备窗与配置写入授权）。
14. Unity/OpenXR 构建与 boundary/passthrough/depth 真机存档（M20；需 Unity 安装授权与设备窗）。

## 5. 建议的 Haiku 扇出与接续顺序（给编排方）

- **第 0 批（解锁总闸，纯仓库，Haiku+Sonnet）**：M15-1 确认 autosync 转绿并提交（两红灯 04:27 已在工作树修复、审计 RC=0）→ M15-3/4 台账/IDEAS 抽取（Haiku 分片 89 记录 + 40+ 未跟踪文档）→ 本文件与四份 GAPS、reviews 经 autosync/手工提交 → docs-only PR。
- **第 1 批（独立代码分支，Haiku 写测试/Examples/夹具，Sonnet 审）**：M01 topology+doctor 修复、M03 mcp-install+examples、M04 picocli 包、M06 registry+generator、M02 命令补齐与 SIGPIPE/toybox 修复。各 lane 分支文件重叠图先由编排方分配（`internal/adb` 归 M01 与 Codex PR#1 协调；`internal/cli` 计数/Examples 归 M02；MCP runtime 归 M03）。
- **第 2 批（文档/报告/媒体备料，Haiku 主力）**：M05 ONBOARDING + ps1 + 全新 Haiku 走查；M08 反馈七域双语 + 台账；M19 RESOURCES/链接巡检/问卷；M20 设计指南合并与来源表；M21 比赛备料（12-06 最紧，优先）；M06 PIT registry 全量。
- **第 3 批（需用户窗口/设备唯一 writer，排期合并）**：M07 麦克风授权窗、M09 device-smoke/媒体 QA 窗、M10 reboot/配对窗、M11 路线+网络窗、M12 FlClash 删除授权、M16 会议/直播窗、M17 Watch 物理窗、M18 外设硬件窗。建议所有设备动作合并到 1–2 个预约 QA 窗、单一 writer（worker 名如 `qa-gaps-recheck`），避免与 Codex 主会话三屏使用冲突。
- **验收回路**：每个 M 簇完成后在 `docs/LEDGER.md` 回填证据与 verified-at，`scripts/audit-board.py` 校验「done 必有证据」；怀疑论复核优先覆盖被推翻的 9 条原自评对应的重做项。

> 本文件由 gap-check Workflow 的 Kit/CLI/Docs lane 于 2026-12-04 04:40 CST 落盘；除本文件外未写入或修改任何文件，未提交、未推送、未触设备。所有结论带核查时点；并行 lane（Codex 主树、autosync、其他 GAPS 分册）仍在写入，状态以各簇证据路径的最新回读为准。
