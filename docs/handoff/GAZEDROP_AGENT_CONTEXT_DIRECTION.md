# GazeDrop XR 方向决策备忘录：「看一眼传文件 + Agent 上下文（三体人 telepathy）」怎么落地

- 日期：2026-12-04
- 对应看板项：`docs/handoff/MASTER_BACKLOG.md:50`（T44，Agent 上下文/扫描入口恢复或营销收敛）、`:51`（T45，载荷加密/持久信任/Mac 打包）、`:52`（T46，双人对视真实传输）
- 决策对象：`/Users/ln/Developer/Personal/gazedrop-xr`（GitHub `Boulea7/gazedrop-xr`，MIT），PR #1 `feat(sharing): show byte progress and recipient decisions on PICO and desktop`，分支 `ux/consent-first-sharing`
- 证据基线（已对照当前代码复核，背景 digest 略旧）：本地 HEAD `2693df6`（2026-12-04 03:12 +08，`feat(sharing): preview and consent to paired text excerpts`），`git status` 干净、与 `origin/ux/consent-first-sharing` 同步；`git ls-remote` 确认远端分支与 `refs/pull/1/head` 同为 `2693df6aede9a45b4b03d2099287658793aaec52`；`gh pr view 1` 状态 OPEN、MERGEABLE；该 head 的 CI run `47182540053`（2026-12-03T19:13:11Z）四个 job 全 SUCCESS。背景 digest 记录的审计头是 `16bb7bb` 加 31 项脏 WIP（`/tmp/claude-takeover/understand/DIGEST_repos.md:114-126`），这些 WIP 已被 Codex 分两个提交（`32332b8` 传输恢复、`2693df6` 文字摘录）落盘并推过 CI。
- 本次取证方式：只读 `git log/diff/show/grep`、读源码与文档、`gh` 只读查询、对本机正在运行的 `gazedropd`（127.0.0.1:9499）做只读 `curl`、读 `~/Library/LaunchAgents` 与 `~/Library/Application Support/GazeDropXR` 部署目录、探测本机 Claude Code/Codex 会话存储结构。未运行 Gradle/npm/Go 构建或测试（任务要求仓库只读、不得 build into them；当前 head 的测试状态以 GitHub CI 绿为准），未执行任何 adb/头显操作，未在 GitHub 发评论或改动，未修改 gazedrop-xr 任何文件。本备忘录是本次任务创建的唯一文件。
- 路径缩写：`GD/` = `/Users/ln/Developer/Personal/gazedrop-xr/`；`KIT/` = `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/`。文中网络地址、主机名、序列号等 PII 一律脱敏（`<private-ip>`、`<mac-host>.local`、`<serial>`）。

---

## 0. 结论（先给决策）

**推荐路线 C：比赛提交按 B 的诚实口径收口（consent-first 局域网文件 + 4 KiB 文字摘录 + 真实的「标记位置→眼动核对→注视 A 确认」选设备），但产品方向不做纯收敛——按本备忘录 §2 定义的 `.agctx` Bundle v2 协议，用独立 worktree/新 PR 把「Agent 上下文共享」做成窄而真的一等闭环：先 Mac 端（CLI/MCP/Web）会话打包与同意派发，再让头显成为凝视目标选择器和上下文收件/预览端。不原样恢复 PR 前的 Kiroshi 旗舰 UI（旧雷达 dwell 自动锁定、AGSL 光弧 shader、+40dp 三体同意门、Agent chips、扫描入口），因为它们在当前 head 上是无调用方的死代码，且其中「凝视 1.0s 自动握手」从未在真机验证。**

三个选项：

| 选项 | 内容 | 裁决 |
| --- | --- | --- |
| A. 原样恢复旗舰 | 把 `GazeDropStrings.kt` 全套三体文案、`SophonOpticsShaders.kt` 锁定环、`HolographicConsentGate.kt` Agent chips 同意门、胶囊编辑器、Kiroshi 扫描入口重新接线，恢复 PR 前的「智子快传」体验 | 否决（作为比赛形态）。这些组件在 `2693df6` 上零生产调用方（§1.4），恢复等于把未验证的 dwell/扫描演示重新变成入口；PR #1 的 consent-first 架构（回执持久化、重启恢复、文字摘录、能力协商）是更扎实的底座，不应被旧 UI 覆盖 |
| B. 纯诚实收敛 | 把仓库文案/物料/商店配置全部收敛为「头显↔Mac 局域网文件投送 + 文字摘录」，删除或归档死代码与双 i18n 源，Agent 上下文只保留 CLI/MCP 后端能力 | 作为 12-19 比赛包的**交付形态**立即执行（文案止血今天就能做），但不作为产品终局。它浪费了已经写完且测试覆盖的 capsule 协议/脱敏/同意派发/MCP 6 工具，也放弃了任务定义的核心差异化（「看一眼分享 Agent 上下文」） |
| C. 文案先收敛 + Bundle v2 协议重建（推荐） | 比赛包用 B 口径；同时从 `2693df6` 切 `claude/agctx-bundle-v2` 新 lane，按 §2 协议新增「Claude Code/Codex 最近 N 条消息 + 打开文件 + git 状态」的会话 Bundle、脱敏报告与预览、接收端三档恢复（保存/种子派发/原生会话导入），Mac Web 先做一等 UI，Android 补 Bundle 收件卡与进度条打磨；旧死代码在新 UI 接线时按需复用语义、否则归档 | 采用。后端协议、密码学、同意门、MCP、测试与真机传输证据都在；缺口集中在「会话消息抽取」和「客户端入口/恢复」，是 2 周内可切片的工程，不依赖未验证的相机/眼动新能力 |

**C 的核心判断**：GazeDrop 真正被记住的不是「四符号配对」（这是安全仪式，不是卖点），而是「我戴着头显看一眼正在干活的 Mac，把这个 Claude/Codex 会话的上下文递到另一台设备/另一个 Agent，对方能接着干」。当前代码已经把这条链的**运输层和同意层**做完了 80%（X25519 配对、SHA-256、回执、`.agctx` 打包/双端脱敏/同意状态机/派发白名单/MCP），缺的是最关键的「上下文里没有会话消息」和「没有任何一等 UI 把它用起来」。这两个缺口比 NetSight 的相机通路风险低得多——会话文件就在本机磁盘上，格式已实测（§2.3）。

**硬性闸门**：D6（2026-12-10）结束时，若会话抽取器在本机真实 Claude/Codex transcript 上做不到「脱敏后零密钥泄漏 + 归一化消息可被接收端 Agent 读懂」，或原生会话导入会破坏目标 runtime 的 JSONL 格式，则 v2 只交付到「打包→脱敏预览→同意保存→生成 handoff 引导」，不做自动 dispatch/import；比赛镜头只演到保存与 handoff。若 D10 前 Android Bundle 收件卡无法在真机跑通，比赛主片仍用已验证的文件投送 2:45 脚本（`GD/docs/CONTEST_SUBMISSION_KIT.md:19-28`），上下文镜头用 Mac↔Mac（或 Mac Web 收件）录制。

---

## 1. 七项能力的代码事实核查

总表（证据均为当前 `2693df6` 代码或本次运行的只读命令）：

| # | 能力 | 判定 | 核心证据 |
| --- | --- | --- | --- |
| 1 | 设备发现 | **已实现**（代码/测试齐备；真机多设备发现证据有限） | Go 纯 mDNS `GD/daemon/internal/discovery/mdns.go`（1091 行）；Android NSD `GD/android/app/src/main/kotlin/dev/gazedrop/xr/network/NsdPeerDiscovery.kt`（245 行）且已接入控制器 `GazeDropController.kt:201-212`；本机活 daemon `/api/v1/self` 正常 |
| 2 | 凝视到目标 | **部分**（真实眼动+空间标记选择闭环已接线、有单测；「凝视 1.0s 自动锁定雷达节点」是死代码+旧文案） | 活流程 `GazeDropSophonStageScreen.kt:224-256` + `StageTracking.kt:104-169`（真实 `EyeTrackingProvider`）；死几何 `GazeSpatialTrackingController.kt:12-62` 无调用方；旧 dwell 文案仍在 `GazeDropStrings.kt:117,186` |
| 3 | 文件传输进度（优雅进度条） | **部分**（Web 端精致完整；Android 端仍是 7dp 静态条，无补间/ETA，单位口径与 Web 不一致） | Web `web/src/styles/app.css:104-113,164-176` + `web/src/TransferProgress.tsx:45-50`；Android `TransferReceiptCard.kt:149-156`；单位 `HolographicConsentGate.kt:149-156`（1024）vs `web/src/FileDrop.tsx:52-56`（1000） |
| 4 | Agent 上下文共享 | **部分**（后端胶囊协议/脱敏/同意派发/MCP/CLI 完整且有测试；不含会话消息；三端一等 UI 缺失或为死代码；接收端不恢复既有会话） | `capsule/pack.go:32-154`、`capsule/redact.go:18-161`、`capsule/inbox.go:198-325,543-593`、`mcp/server.go:72-156`；Android 胶囊窗退化为 Inbox 壳 `GazeDropCapsuleInspectorWindow.kt:10-15`；Web 客户端方法无调用方 `web/src/api/client.ts:85-107,179` |
| 5 | 加密 / 持久信任 | **部分**（配对密码学扎实且有 RFC 向量测试；文件载荷明文；无持久信任/密钥钉扎，「记住连接」只存回环路由） | 协议 `GD/docs/PROTOCOL.md:136-227,556-566`；`GazeDropController.kt:298-311,756-757`；README 自认 `GD/README.md:68` |
| 6 | Mac 伴侣打包 | **部分**（仓内有 Makefile/启动脚本/Release 二进制；顺滑常驻形态在仓库外手工维护，无 .app/DMG/签名公证，脚本硬编码本机路径） | `GD/Makefile:24-46`、`GD/scripts/gazedrop-up.sh`；`~/Library/Application Support/GazeDropXR/Companion/`（版本化 Releases+Backups+State）；三个 `~/Library/LaunchAgents/dev.gazedrop.*.plist`；`bin/pico-file-tunnel.py:18-23,52-55,89` |
| 7 | 双头显眼接触传输 | **缺失（作为「两台头显对视即传」场景）**；双头显 LAN 文件/摘录链路代码已通但从未双机真机验证 | Android 自带 HTTP 接收服务 `LocalPeerReceiverServer.kt:91,179-241` + NSD 互发现；全仓 grep 无 eye-contact/mutual-gaze/对视检测代码；`KIT/docs/handoff/MASTER_BACKLOG.md:52` T46 仍待 QA；`DIGEST_antigravity.md:128` 记录只有一台 B3110 |

### 1.1 设备发现：三通道都真实接线

- **Go daemon 的 mDNS/DNS-SD**：`GD/daemon/internal/discovery/mdns.go`（1091 行，零外部 mDNS 依赖）实现 `_gazedrop._tcp.local.` 宣告/浏览、TXT 键 `v/id/name/kind/color/caps/agents`、TTL 120 宣告与 25s 重宣告、90s PeerTTL 驱逐，协议规范在 `GD/docs/PROTOCOL.md:67-102`。daemon 路由与开关在 `GD/daemon/cmd/gazedropd/main.go:24-43`（`--listen` 默认 `:9499`、`--no-mdns`、`--no-agent-scan`）。
- **Android 原生 NSD**：`GD/android/app/src/main/kotlin/dev/gazedrop/xr/network/NsdPeerDiscovery.kt:17-21` 类注释明确「Real Android NsdManager LAN peer browser + advertiser for `_gazedrop._tcp.`」；`:33-84` 同时启动注册与发现（含 `WifiManager.MulticastLock` `:38-43`）；`:86-117` 注册 TXT；`:154-207` 解析地址并经 `LanHostGuard.isPrivateOrLoopbackHost` 过滤（`:169`）；`:233` 服务类型常量。它在 `GazeDropController.kt:201-203` 被实例化、`:212` `discovery.start(identity, port)` 启动，发现结果经 `updatePeers()`（`:247-260`）与邀请/保存隧道/伴侣 daemon 合并去重。
- **头显自带 P2P 接收服务**：`GD/android/app/src/main/kotlin/dev/gazedrop/xr/network/LocalPeerReceiverServer.kt:47` 的 `LocalPeerReceiverServer` 在 `GazeDropController.kt:167-200` 实例化、`:208` `receiver.start(scope)`（首选端口 9498，见 `LocalPeerReceiverServer.kt:91`），使头显不依赖 Mac daemon 也能被另一台设备直连。
- **Mac 伴侣发现/隧道登记**：Android 每 8 秒轮询 `refreshCompanion()`（`GazeDropController.kt:213-218,232-245`），`GazeDropApiClient.discoverCompanion`（`GazeDropApiClient.kt:68-89`）先试本地控制面 `/api/v1/peers`，失败再降级读 `/api/v1/self`（`:86-88`，对应受限 peer-relay 只放行 self 的拓扑）；USB 隧道侧由 `GD/scripts/renew-usb-peer.sh:1-46` 每 30s 把经 `adb forward` 可达的头显身份 POST 到 Mac daemon `/api/v1/peers/announce`，并钉死 `device_kind=pico-space-pro` 与同一 peer_id（`:11-16`）。
- **本机活证据（本次只读 curl）**：`http://127.0.0.1:9499/api/v1/health` 返回 `version 0.1.0`、`peer_id gd-mac-4a69b13f`、`uptime_seconds 2882`、`peer_count 0`、`pending_inbox 1`；`/api/v1/self` 的 `capabilities` 为 `["file_beam","context_capsule","agent_dispatch","text_excerpt"]`，`active_agents` 为 null（因为线上 LaunchAgent 带 `--no-agent-scan`，见 `~/Library/LaunchAgents/dev.gazedrop.default.plist`），宣告地址为两个 RFC1918 地址（本文脱敏为 `<private-ip>`）。`launchctl list | grep gazedrop`：`dev.gazedrop.default` PID 12043、`dev.gazedrop.peer-relay` PID 85406、`dev.gazedrop.pico-file-tunnel` 为周期任务（LastExitStatus 0，`StartInterval=45`）。
- **缺口/边界**：mDNS 在 AP 隔离网络需要 unicast announce 兜底（协议已写 `PROTOCOL.md:102`，代码有 `/api/v1/peers/announce` 路由 `server.go:251`）；GazeDrop 自己的「多台真实设备同时发现」真机证据在仓内主要是提交 `9d8c919` 的拥挤 LAN 网格与单头显+Mac 双向传输（`KIT/docs/handoff/MASTER_BACKLOG.md:52` T46 未完成）。

### 1.2 凝视到目标：真实的是「标记+眼动核对+A 确认」，不是「看一眼自动锁」

当前 head 上**可达**的凝视选设备流程是完整且用真实 PICO SDK 的：

1. 主窗口工具条「空间视图」按钮（`GD/android/app/src/main/kotlin/dev/gazedrop/xr/ui/GazeDropHudScreen.kt:133`）经 `navigator.openStage(GAZEDROP_SOPHON_STAGE_ID, StageStyle.Mixed, …)` 打开 Full Space Stage（`GazeDropHudScreen.kt:75-80`；Stage 注册于 `GazeDropSpatialApp.kt:45-52`）。
2. Stage 内 `GazeDropSophonStageScreen.kt:235-256` 给出三个动作：「标记设备位置」（`Picker.Place`，`:244-245`）、「核对注视位置」（`Picker.Align`，`:247-250`）、「用视线选择设备」（`Picker.Look`，`:251-253`）；权限按需申请 `com.picovr.permission.SPATIAL_DATA` 与 `com.picovr.permission.EYE_TRACKING`（`:57-58,70,144-152`），拒绝/不可用有九种可见降级文案（`:280-288`）并始终可「按名称选择」。
3. 标记用真实右手柄位姿：`StageTracking.kt:52-102` `measuredControllerPose()` 启动 `ControllerTrackingProvider`，采集 `reading.right` 位姿、校验有效范围（`:70`）、要求移动后稳定（`:93`），用 `ReleasedButton`（`:72-79`）防止「按住 A 进入模式」误确认。
4. 眼动核对/选择用真实 `EyeTrackingProvider`：`StageTracking.kt:104-169` `confirmedByEyes()` 取 `frame.eyePose` 位姿与旋转（`:121-122`），旋转向量与标记点做锥求交 `intersectMarks`（`StageTracking.kt:18-34`，锥半径 `min(0.14f, depth*0.11f)`，歧义返回 `AimHit.Ambiguous`），`StableEyeAim` 要求同一目标至少 4 帧、跨度 ≥140ms（`:64-65`），最后仍需按 A 确认（`:151-157`）。选中后 `controller.selectPeer(picked)`（`GazeDropSophonStageScreen.kt:196`）回到发送页，**最终发送仍要按带设备名的发送按钮**（`GazeDropHudScreen.kt:230-233`），与 README `GD/README.md:29` 的描述一致。
5. 目标会话必须是已核对配对且端点固定：`SpatialReceiver.kt:11-27` `confirmed()` 要求 `selectedPeerId`、`confirmedSessionId`、locked、token 非空、未过期、`targetUrl` 一致；`SpatialPeerCheck.online()`（`:30-57`）只向该固定端点 GET `/api/v1/self` 并核对 `peer_id`，注释明确「No sensor readings, anchor identifiers, pairing material or local identity are sent」（`:28-29`）。几何/稳定逻辑有 JVM 单测 `GD/android/app/src/test/kotlin/dev/gazedrop/xr/spatial/SpatialReceiverAimTest.kt`。

**死代码与夸大文案（恢复 A 路线时要面对的真相）**：

- `GD/android/app/src/main/kotlin/dev/gazedrop/xr/spatial/GazeSpatialTrackingController.kt` 文件名是「TrackingController」，内容只有 `GazeSpatialMath`（`:12`）和 `findGazeTargetPeerId()`（`:34-61`，16° 射线最近节点）；文件头注释自陈「Geometry for the legacy radar layout. Real Stage selection uses only measured anchors.」（`:11`）。全 `android/app/src` grep `GazeSpatialMath|findGazeTargetPeerId` 除定义文件外**零调用方**。
- `GD/android/app/src/main/kotlin/dev/gazedrop/xr/graphics/SophonOpticsShaders.kt`（含 `KIROSHI_LOCK_RING_AGSL` 1.0s 收缩锁定环，`:27,93`）grep `SophonOpticsShaders|KiroshiLockRing|LockRing` 除自身外零引用。
- `GD/android/app/src/main/kotlin/dev/gazedrop/xr/i18n/GazeDropStrings.kt`（约 300 行中英双表，含「对视即锁 · 隔空闪传 · 三体 Agent 意念互通」`:106`、「注视节点 1 秒或轻点即可触发 X25519 对视锁定」`:117`、「眼动/头控凝视目标节点 1.0s 自动触发 X25519 对视锁」`:186`、英文 `:291`）grep `GazeDropStrings` 全 main 源**只有文件自身**——当前 UI 全部改用 `locale.text(zh, en)` 内联（如 `GazeDropHudScreen.kt:104-108`）。
- 旧状态字段仍在 `GazeDropModels.kt`：`dwellingPeerId/dwellProgress`（`:284-285`）、`capsuleDraft: CapsuleComposerDraft`（`:294`，数据类定义 `:255-263`）、`latestScanResult`（`:315`）、`scanInProgress/scanHintInput/scanError/capsuleWindowOpen`（`:316-319`）、`handTrackingActive=false`（`:242`），均无生产读写方。
- 仓库宣传图 `GD/docs/media/gazedrop-xr-poster.png`（本次 Read 查看）画的正是旧旗舰：深色 KIROSHI 雷达、「TRISOLARAN TELEPATHY · +40dp 悬浮确认门」、仓库摘要卡、`Claude Code/Codex/Antigravity/Persona/Buffin` 五个派发 chips、「派发给我的 Agent」按钮、背景「进入全景 MR 对视」「歧路司扫描」。这张图与当前浅色三 Tab APK（`GazeDropHudScreen.kt:69` `SharingTab { SEND, INBOX, HISTORY }`）不是同一套 UI。

结论：**「gaze-to-target」作为「视线选已标记设备」是已实现且工程认真的；作为营销承诺的「看一眼任意设备/同事，1.0s 自动锁定并隔空投射」是缺失的，且旧实现（合成雷达坐标 + shader + dwell 状态机）已被作者自己判为 legacy 并断链。** 本次任务约束不碰头显，眼动流程的真机稳定性（PICO 眼动权限、校准、锥命中在真实 MR 中的表现）以 CI 单测和此前 QA 记录为限，仓内没有当前 head 的眼动真机录屏。

### 1.3 文件传输与进度条：链路是真机验证过的，Android 进度视觉是明显短板

- **传输闭环（已实现，证据最硬）**：Android 直发流式上传 `GazeDropController.kt:453-521`（先流式算 SHA-256 `:475-481`，`api.uploadStreamDirect` 带 `onProgress` 回调 `:486-504`，2 GiB 上限 `FileTransferWire.maxFileBytes` + `FileSizeLimitExceeded`）；协议支持单流上传与 256 KiB 分块/init/chunk/complete（`GD/docs/PROTOCOL.md:230-272`，路由 `server.go:254-258`）；接收端原子 staging、SHA-256 不符删 `.part` 返回 422、文件名净化、碰撞加 `(1)`（`PROTOCOL.md:257-262`）；同意决定持久化与重启恢复在新提交 `32332b8`（`daemon/internal/transfer/receipt_store.go` 678 行、`receipt_decision.go` 271 行、`recovery_test.go` 515 行；`capsule/inbox.go:159-166` `RestoreFile`）。
- **真机证据（仓库外部署台账 + digest）**：`~/Library/Application Support/GazeDropXR/Companion/State/build.json` 的 `previous_live_acceptance` 记录零售 B3110 与 Mac 双向 41,556 字节照片、双端 SHA-256 `b358420f…0afed35a8` 一致、拒绝不落盘、USB 租约 95 秒 20/20 命中、租约续期 3 次；`live_acceptance` 记录 12-03 晚 Android 系统分享入 Mac 的 41,556 字节 `沙丘共享-1204.webp` 落盘回读一致。README `GD/README.md:7-11` 引用 `64842fc` 的 21.3 MB 受控带宽进度截图与 14.9 MB 归档回环哈希一致录屏（GitHub asset）。
- **Web 进度条（优雅，已实现）**：`web/src/TransferProgress.tsx:34-56` 是完整阶段化进度组件（准备/上传/发送/接收/校验/等待保存/已保存/拒绝/失败/回执不可用，`labels` `:6-11`），带 ARIA `progressbar` 语义与 `aria-valuetext`（`:45-48`）；CSS `web/src/styles/app.css:104-113` 有内阴影轨道、渐变填充、顶部高光 `::after`（`:110`）、indeterminate 流光动画 `flow-travel`（`:111-113`）、tabular-nums 大百分比（`:100-103`）、saved/rejected/stopped/waiting 状态色（`:117-120`），并覆盖 `prefers-reduced-motion`（`:164-166`）、`prefers-contrast`（`:167-171`）、`forced-colors`（`:173-176`）。
- **Android 进度条（部分，正是 owner 点名的「elegant progress bar」缺口）**：`TransferReceiptCard.kt:90-143` 卡片本身信息完整（文件名/预览缩略图 `:185-199`、27sp 阶段标题带 `liveRegion` `:121`、百分比 `:123-124`、字节/速率 `:130-134`、阶段说明文案 `:71-88`），但 `TransferMeter`（`:149-156`）只有 7dp 高、`RoundedCornerShape(5.dp)`、静态纵向渐变填充，**没有 `animateFloatAsState` 补间、没有光泽扫过、没有 ETA**；进度回调本身是高频真实字节（`GazeDropController.kt:497-503`），UI 却直接跳变。接收卡 `IncomingTransferCard`（`:159-182`）复用同一 meter。
- **单位口径不一致（应在进度条重做时一并修）**：Android `formatByteSize`（定义在无调用方的 `HolographicConsentGate.kt:149-156`，但被 `TransferReceiptCard.kt`、`GazeDropHudScreen.kt`、`FilePresentation.kt`、`SavedExcerpts.kt` 实际使用）按 1024 进制（41,556 B → 40.6 KB）；Web `formatFileSize`（`web/src/FileDrop.tsx:52-56`）按 1000 进制（→ 41.6 KB）。同一文件两端数字不同，演示时会被评委注意到。建议统一 IEC（KiB/MiB）或 SI 并两端共用一份口径。

### 1.4 Agent 上下文共享：后端是真的且成体系，「会话上下文」和「一等入口」是缺口

**已经存在且可用的部分（不要重写）**：

- **胶囊模型 v1**：`GD/daemon/internal/model/types.go:115-129` `ContextCapsule`（version/id/sender/repo_name/branch/git_diff_stat/summary/key_files/file_excerpts/prompt_intent/target_agent/redactions/timestamp），规范在 `GD/docs/PROTOCOL.md:276-345`，含 JSON 示例与字段约束（key_files ≤12、excerpt ≤2048B）。
- **工作区打包**：`GD/daemon/internal/capsule/pack.go:32-154` `PackWorkspace`：`git rev-parse --show-toplevel` 定仓库根（`:62`）、当前分支（`:73-75`）、HEAD 提交标题（`:76`）、`diff --stat`+`diff --cached --stat`+`status --short` 兜底（`:78-92`）；`collectGitKeyFiles`（`:156-198`）从 `git status --porcelain` 取改动/未跟踪文件，干净树回退 `diff-tree HEAD`；可选摘录每个 key 文件前 2048 字节并做 UTF-8/NUL 与路径包含校验（`:117-136,213-229`）；打包末尾强制 `SanitizeCapsule`（`:152`）。
- **双端脱敏**：`GD/daemon/internal/capsule/redact.go:18-67` 12 条正则（PEM 私钥、sk-ant、sk/proj、GitHub 五种 token、github_pat、Slack、AKIA、AIza、Stripe、JWT、Bearer、键值密钥赋值）替换为 `[REDACTED_SECRET]`；`IsSensitiveFilename`（`:88-114`）过滤 `.env*`、`.npmrc/.netrc/.pypirc/kubeconfig/credentials.json/secrets.json/sessions.json`、`id_rsa*`、`.pem/.key/.p12/.pfx/.jks/.keystore/.kdbx`、`.ssh/.gnupg/.aws` 路径段；`SanitizeCapsule`（`:117-161`）对所有文本字段与摘录递归脱敏并累计 `Redactions`。接收端 `ReceiveCapsule` 再跑一次（`inbox.go:108`），发送端 `SendCapsule` 也跑（`inbox.go:418`）。
- **同意门状态机与派发**：`GD/daemon/internal/capsule/inbox.go`：接收只入内存 `pending_approval`、零磁盘写入（`ReceiveCapsule` `:95-141`，协议不变量 `PROTOCOL.md:352-374`）；`Approve`（`:198-325`）单决策终态、`action=save` 写 `~/.gazedrop/inbox/<id>.agctx.json`（0700 目录/0600 文件，`:264-274`），`action=dispatch` 额外写 `<id>.handoff.md`（`:288-292`）与 `<id>.receipt.json`（`:310-321`）；`Reject` 清空 `Capsule` 内存并零写入（`:328-389`）；派发目标解析 `resolveTargetAgent`（`:518-541`，按 requested→capsule hint→PATH 上首个已装 CLI 自动选）；`dispatchToLocalAgent`（`:543-593`）对 `claude`（`-p`）、`codex`（`exec`）、`agy`（`--prompt`）、`persona-hub`/`buffin`（`handoff <capsule>`）用离散 argv 无 shell 执行，`--dispatch-exec=false`（默认，`gazedropd/main.go:37`）只 staged 并返回提示。
- **CLI 与 MCP 入口（Agent 真正的「scan entry」）**：`GD/daemon/cmd/gazedrop/main.go:83-101` 12 个子命令，其中 `pack --cwd --summary --intent --agent --excerpts --out`（`:91,350-392`）、`beam-context --to|--url [--cwd|--capsule] …`（`:92,393-441`）、`approve <id> --dispatch --agent`（`:94,481-506`）、`scan <IMAGE>`（`:96,565-600`）、`mcp`（`:98,601-611`）。MCP stdio 服务 `GD/daemon/internal/mcp/server.go:72-156` 定义 6 工具（`gazedrop_list_peers/send_file/send_context/inbox_list/approve_dispatch/scan_analyze`），路由到本地控制面 REST（`:259-307`）；`GD/skills/gazedrop/SKILL.md:34-67` 给出 Claude Code `claude mcp add gazedrop -- …/gazedrop mcp` 与 Codex/Antigravity `mcp_config.json` 注册法和工具契约。Kit 仓也包装了它：`KIT/internal/gazedrop/gazedrop.go:118-131` 注册 `spacepro gazedrop` 命令组，`:253-273` 按 PATH→`../gazedrop-xr/daemon/bin/gazedropd`→`~/Developer/Personal/gazedrop-xr/…` 发现二进制，`:574-640` 的 `send` 支持 `--capsule`/`--cwd --intent`。
- **Agent 进程发现**：`GD/daemon/internal/discovery/agents.go:25-91` 匹配 claude-code/codex/antigravity/openlark(:3333)/persona(:18660)/buffin(:19514)；`DetectActiveAgents`（`:101-147`）用 `ps -eo pid=,command=`（`:186`，不暴露参数给 IdentityCard）、`lsof -a -p <pid> -d cwd -Fn`（`:220-235`）取工作目录、`safeGitRepoSummary`（`:237-259`）只输出仓库 basename 与分支；端口探测 `:276-283`。`handleSelf` 对非 loopback 调用方清空 `ActiveAgents`（`server.go:318-324`，`:322`），满足 `PROTOCOL.md:104-132` 的隐私承诺。
- **本机活 inbox 实证**：loopback 只读 `GET /api/v1/inbox` 返回 1 条 pending：`inb-e7a632b4a97781dd`，`kind=capsule`、sender「Trisolaran Peer」、`repo_name=gazedrop-xr`、`branch=main`、`target_agent="Claude Code"`、字段为完整 v1 胶囊（无 redactions 计数，属早期 legacy 导入项，与 digest `DIGEST_repos.md:118` 记录一致）。说明胶囊收件/同意链在真实运行的 daemon 上跑通过。
- **新增的文字摘录是当前唯一在三端都接线的「上下文类」分享**：`2693df6` 引入 `daemon/internal/capsule/text_excerpt.go`（340 行）、`daemon/internal/server/text_excerpt.go`（192 行）、Android `ui/ExcerptComposer.kt`（112 行）+ `state/AcceptedExcerpt.kt` + `ui/SavedExcerpts.kt`（81 行）、Web `web/src/textExcerpt.ts` 与 `InboxRequest.tsx:10-53` 预览/保存；协议 `PROTOCOL.md:378-405` 规定 4096 UTF-8 字节、预览即脱敏后全文、能力协商（先 GET 目标 `/self` 要求 `text_excerpt` cap，`:380`）、UUIDv4 幂等、64 pending/256 记录上限、24h 过期。Android 发送链 `GazeDropController.kt:413-451`（`sendExcerpt` → `api.sendCapsuleDirect` 打 `/api/v1/capsules/text-excerpt`，`GazeDropApiClient.kt:410-454`），接收端 `LocalPeerReceiverServer.kt:194-223,365-403` 实现摘录收件与回执。

**缺口（本备忘录 §2 要补的正是这些）**：

1. **胶囊里没有会话内容**。`PackWorkspace` 的输入只有 git 工作区 + 人手填的 `summary/prompt_intent`（CLI flag）；全仓 grep `jsonl|claude/projects|codex/sessions|last.*messages|conversation`（排除 node_modules）在 `daemon/`、`android/`、`web/src`、`skills/` 中**没有任何读取 Agent 会话 transcript 的代码**。也就是说「从 Claude Code/Codex 会话打包最近 N 条消息」这个任务定义的核心动作不存在；`SKILL.md:64` 描述的 `gazedrop_send_context` 也只是「from a git workspace (or explicit summary/intent)」（`mcp/server.go:100`）。
2. **客户端没有胶囊一等 UI**。Android 的 `GazeDropCapsuleInspectorWindow.kt:10-15` 整个文件只有 15 行，内容是 `SharingWindow(initialTab = SharingTab.INBOX)`——「胶囊检查窗」已退化为收件箱壳；该 WindowContainer 虽在 `GazeDropSpatialApp.kt:32-43` 注册，但全 `android/app/src` grep `openWindowContainer` **零调用**，即第二个窗口没有任何打开入口（主 HUD 的 Inbox Tab 已覆盖其内容）。`HolographicConsentGate.kt`（156 行，旧 +40dp 同意门，含 Agent chips 语义）零调用方；`GazeDropApiClient.packWorkspaceCapsule`（`:383-407`）与 `analyzeKiroshiScan`（`:532-553`）零 UI 调用方。Web 侧 `api/client.ts:85` `packWorkspaceCapsule`、`:99` `beamCapsule`、`:179` `analyzeScan` 三个方法在 `web/src` 内除定义外**零调用**；`App.tsx` 只有 send/inbox/activity 三 Tab（`:15,264-274`），收件箱对 capsule 项只给「保存/拒绝」（`InboxRequest.tsx:76-77`，`App.tsx:239` 固定 `approveInbox(item.id,'save')`），**Web 没有 dispatch/Agent 选择按钮**——派发只能走 CLI/MCP。
3. **头显不是通用胶囊端点**。Android `LocalPeerReceiverServer` 的路由（`LocalPeerReceiverServer.kt:179-241`）只有 health/self、handshake、`/capsules/text-excerpt`、capsule receipt、transfer receipt、`/transfers/upload`；**没有 `/api/v1/capsules/receive`**。Mac 侧受限 peer-relay 的允许表（`peer_relay.go:57-87`）同样只放行这些 P2P 路由，不含通用 capsule receive 与任何本地控制面路由。因此 v1 通用 `.agctx` 胶囊今天实际只在 **daemon↔daemon（Mac/Linux/Windows 网页/CLI）** 之间闭环；头显能收文件和 4 KiB 摘录，不能收完整胶囊 Bundle。Android 控制器里 `item.capsule != null` 时写 `filesDir/gazedrop_inbox/<id>.agctx.json` 的分支（`GazeDropController.kt:623-628`）在当前路由下没有生产者。
4. **「接收 Agent 恢复」不存在**。现有 dispatch 是 `claude -p "<一句路径引用>"`（`inbox.go:544-552`），把胶囊/handoff 路径拼进一次性 prompt；它不携带会话消息、不映射仓库路径、不 `--resume` 既有会话、不导入 transcript；且自动执行路径用 20 秒 `CombinedOutput` 超时（`inbox.go:578-581`），对真实 Agent 任务必然过短，默认又关闭（`--dispatch-exec=false`）。协议文档把这一定义为「safe execution staging」（`PROTOCOL.md:368-374`），所以它是诚实的半成品，不是 bug。
5. **Kiroshi 扫描入口同样后端先行**：`daemon/internal/scan/analyzer.go` 有 Ollama/MLX/OpenAI/Gemini/Doubao 五级后端 + 诚实本地图像兜底（`PROTOCOL.md:409-467`），MCP/CLI/REST 齐全且有测试；但 Android `analyzeKiroshiScan` 无调用方、Web `analyzeScan` 无调用方，当前没有任何 UI 能发起扫描。它与 Agent 上下文主线关系弱，建议在 C 路线中降为 v0.3 可选，不进两周关键路径。

### 1.5 加密与持久信任：配对密码学可信，链路机密性与长期信任未完成

- **配对层是真密码学且跨三端一致**：X25519 临时 ECDH（Go `daemon/internal/handshake/handshake.go`、Kotlin `android/.../crypto/X25519CyberSigil.kt`、TS 配对码组件），transcript 绑定双方公钥+nonce 派生 16 符号 Cyber-Sigil 与 8 位指纹、256 位 session_token、confirm_proof（公式 `PROTOCOL.md:183-196`），RFC 7748 向量测试 `daemon/internal/handshake/security_test.go`（协议附录 A `:570-595`）与 Android `X25519CyberSigilTest.kt` 钉死互操作；低阶点拒绝、常量时间 proof/token 校验、TTL 钳制 [30,900] 秒、token `json:"-"` 不序列化、`DELETE /api/v1/gaze/sessions/{id}` 立即撤销（`PROTOCOL.md:221-226`，路由 `server.go:268`）。
- **文件载荷不加密**：传输是明文 HTTP（`POST /api/v1/transfers/upload`），X25519 共享密钥只用于派生配对符号/token，**没有派生传输加密密钥**；SHA-256 只保完整性。README 明确「传输协议 v1 使用 HTTP、临时 X25519 配对和 SHA-256 文件校验。需要链路加密时，请使用已加密的可信隧道」（`GD/README.md:68`）；威胁模型把「可信 LAN / adb reverse / Tailscale/WireGuard」作为部署前提（`PROTOCOL.md:566`）。本机实测拓扑正是靠 `adb reverse` 回环与家庭 LAN（`<private-ip>` 网段）。这与 digest 的安全审计结论一致（`DIGEST_repos.md:447` 第 54 条）。
- **没有持久信任**：每次配对都是新临时密钥、会话纯内存、TTL 最长 900 秒，daemon/ App 重启即失效；全仓 grep 不到 peer 公钥钉扎/信任库（`trust|knownPeer|trusted` 在 handshake/server/crypto 中无信任存储命中，唯一 `untrusted browser origin` 是 CORS，`server.go:1202`）。「记住本机连接」只把回环目的地（`tunnel_peer_id/tunnel_port/tunnel_name`）写入 SharedPreferences（`GazeDropController.kt:298-311`，注释 `:304`「Save only the loopback destination. The next launch performs a new verified handshake.」；存储名与键 `:756-757`），UI 也明示「发送前仍要重新配对」（`GD/README.md:72`、`GazeDropHudScreen.kt:267-269` 仅对 `source=="local_invitation"` 显示该按钮）。头显自身 `self_peer_id` 持久化（`GazeDropController.kt:708-712`），但那只是身份 ID，不是信任。
- **撤销两端不一致的旧问题在新代码中部分缓解**：Web `unpair` 调 `DELETE /api/v1/gaze/sessions/{id}`（`web/src/App.tsx:170-182`）；Android `releaseLockForSelected` 只清本地状态（`GazeDropController.kt:324-332`），不调远端撤销（T45 待闭环项，`MASTER_BACKLOG.md:51`）。

### 1.6 Mac 伴侣打包：仓内是开发者脚本，仓外是一套手工运维的版本化部署

- **仓内产物与脚本**：`GD/Makefile` 提供 `build-daemon`（CGO_ENABLED=0、`-trimpath -ldflags="-s -w"` 出 `daemon/bin/gazedropd` 与 `gazedrop`，`:24-29`）、`build-web`（`:31-34`）、`build-android`（assembleDebug + zipalign `-P 16` 校验，`:36-46`）、`test`（Go race + web build + Android unit，`:18-22`）、`audit`（`scripts/zero-leak-audit.py`，`:48-49`）。`GD/scripts/gazedrop-up.sh`（约 60 行）幂等构建并用 nohup 起 `gazedropd`、日志到 `~/Library/Logs/gazedrop-xr/`、健康轮询；`GD/scripts/renew-usb-peer.sh` 是 USB 隧道登记循环（见 §1.1）。Release v0.1.0（2026-12-03T05:37:02Z，`gh release view` 实测）含 7 资产：双 banner、`gazedrop-xr-showcase.mp4`、debug/release APK、`gazedropd-v0.1.0-darwin-arm64.tar.gz`、`SHA256SUMS.txt`。
- **仓外顺滑形态（审计只读探测，本次复核仍在运行）**：`~/Library/Application Support/GazeDropXR/Companion/` 下有 `Releases/`（10 个内容哈希命名的 `gazedropd-*` 二进制与 8 个 `web-*` 构建目录，最新 `gazedropd-109514219413`（03:08）与 `web-f5e561e56803`（03:07））、`Backups/`（带时间戳与 rollback 记录）、`State/build.json`（来源提交、二进制/web 资产 SHA-256、真机验收台账、cutover 记录）、`bin/pico-file-tunnel.py`、`Logs/`、`Inbox/Staging/LegacyPending/Web`。三个用户级 LaunchAgent：
  - `~/Library/LaunchAgents/dev.gazedrop.default.plist`：`RunAtLoad`+`KeepAlive(SuccessfulExit=false)`，跑版本化 Release 二进制，参数 `--listen :9499 --peer-id gd-mac-4a69b13f --name "GazeDrop Companion" --kind mac --no-agent-scan --web-dir …/web-f5e561e56803 --legacy-pending-dir …/LegacyPending`，`Umask=63`；
  - `dev.gazedrop.peer-relay.plist`：跑 `Companion/bin/gazedropd-default --listen 127.0.0.1:24997 --peer-forward 127.0.0.1:9499`（PID 85406）；
  - `dev.gazedrop.pico-file-tunnel.plist`：每 45s 跑 `/usr/bin/python3 …/bin/pico-file-tunnel.py check`。
- **产品化缺口（T45）**：这套部署的安装/升级脚本不在 git 仓内（`GD/` 无 `packaging/`、无 `.app`/DMG/Homebrew formula、`/Applications` 与 `~/Applications` 无 GazeDrop）；`pico-file-tunnel.py:18` 硬编码 `ADB = Path("/opt/homebrew/bin/adb")`、`:19` `SERIAL = "127.0.0.1:15555"`、`:20-23` 端口常量；设备身份用 `hashlib.sha256(ro.serialno)` 钉扎（`:52-55`）并与 daemon announce 的 owner peer_id 做 HMAC 比对（`:89`）；`renew-usb-peer.sh` 也硬编码 `127.0.0.1:24998/9499`。换 Mac、换设备、adb 路径不同都不可复现。Release APK 仍是 debug 签名、`isMinifyEnabled=false`、versionCode=1（digest `DIGEST_repos.md:126`，本次未改）。

### 1.7 双头显眼接触传输：链路零件在，场景与验证都缺

- 两台头显之间的发现与传输在代码上成立：每台头显跑 `NsdPeerDiscovery` 广播 `_gazedrop._tcp.`（`NsdPeerDiscovery.kt:86-117`，端口是本机 `LocalPeerReceiverServer` 的 9498 或系统分配端口，`GazeDropController.kt:208-212`），并跑完整 HTTP 接收服务（握手/上传/摘录/回执，`LocalPeerReceiverServer.kt` 全文 631 行，含自己的 X25519 握手 `:243-349`、会话鉴权 `:532-548`、常量时间比较 `:548-550`、落盘 `saveDownload` `:606`）。发送方用同一套 `performDirectX25519Handshake`（`GazeDropApiClient.kt:145-237`）与流式上传。也就是说「两台 PICO 互相发现→核对四符号→传文件/摘录→收件决定→回执」不需要 Mac。
- 但「眼接触」作为**自动触发**不存在：全仓（kt/go/ts/tsx/md/py，排除 node_modules）grep `eye.contact|eyecontact|mutual.gaze|two.headset|对视|眼神接触|两台头显`，命中的只有协议里的「Mutual Gaze-Lock」（`PROTOCOL.md:136`，指配对仪式命名）和已断链的 `GazeDropStrings.kt` 旧文案；没有任何代码用相机/眼动检测「另一台头显/另一个人正在看我」，也没有头显间的 gaze 信号通道。当前 gaze 选择只解决「我看哪个已标记的设备位置」（§1.2），标记对象可以是另一台头显（它在 peers 列表里、有世界锚点可放），但仍需手动标记+A 确认+手动发送。
- 验证缺口是硬的：本机只有一台零售 B3110（`DIGEST_antigravity.md:128`「双人对视传输的真实两机场景未测（只有一台头显）」、`:348` 第 9 条）；看板 T46（`MASTER_BACKLOG.md:52`）明确「有第二设备则完成两机符号配对→21MB 传输→SHA 一致→.agctx 派发回执录屏；无则用手机 companion/双 Mac daemon 模拟并记录缺口」，状态未完成。本次任务要求不碰头显，我没有做 adb/设备操作。

### 1.8 PR 与治理状态（影响「恢复 vs 收敛」的执行方式）

- PR #1 是 14k 行级巨型 PR（digest `DIGEST_repos.md:114`：`+7,743/-6,469` 相对审计头之前的基线；`16bb7bb..HEAD` 又有 72 文件 `+6,563/-599`，命令 `git diff --stat 16bb7bb..HEAD`），当前 head CI 全绿（§证据基线）。`.github/workflows/ci.yml` 四个 job：Go vet+race+三平台交叉（`:10-32`，含 USB 续租测试 `:19`）、Web tsc/vitest/build（`:34-60`）、Android testDebugUnitTest/lintDebug/assembleDebug + 16KB 校验 + 图标像素断言（`:62-116`）、Zero-Leak（`:118-123`）。
- 看板 T44 已把决策写成二选一（`MASTER_BACKLOG.md:50`），T45/T46 分列安全产品化与双人 QA；digest 记录 PR 上 GazeDrop 占 38 条未解决自动评审线程、cubic 约 20 条 P1-P3 与 Codex review findings 未闭环（`DIGEST_repos.md:440,466`）。Codex 此刻仍在该分支/部署上活跃（线上二进制 03:08、plist 03:12、本备忘录写作时 04:01），所以 Claude lane 必须开新分支/新 PR，不写 `ux/consent-first-sharing`、不碰其工作区与仓外部署。

---

## 2. Agent 上下文协议 concretely：`.agctx` Bundle v2

设计目标：把「一个正在进行的 Agent 工作现场」打包成**运行时中立、可脱敏预览、可被任意接收 Agent 续接**的 Bundle，复用 v1 的配对/同意/传输/脱敏/回执骨架，只新增「会话抽取」「Bundle 容器」「恢复适配器」三层。协议版本建议 `agctx/2.0`，与现有 `version:"1.0"` 单 JSON 胶囊并存、能力协商降级（沿用文字摘录的 cap 协商模式 `PROTOCOL.md:380`）。

### 2.1 Bundle 内容清单（最终形态）

一个 Bundle 是一个目录（传输时打 `tar.gz`，见 §2.5），布局：

```text
gazedrop-context/<bundle_id>/
  agctx.json                 # 清单（v2 manifest，字段见下）
  session/
    messages.jsonl           # 归一化的最近 N 条消息（默认 N=30，上限 50）
    summary.md               # 会话标题 + 状态摘要（优先用 runtime 自带 ai-title/摘要）
  workspace/
    git-status.txt           # git status --porcelain + branch + head commit + remote(去 token)
    git.diff                 # 未暂存+已暂存 diff（截断到预算，文本经脱敏）
    open-files.json          # 打开/最近编辑文件列表（相对仓库路径、光标/选区、mtime）
  files/
    <rel-path>               # key files 的短摘录或小文件全文（白名单+敏感过滤）
  redaction-report.json      # 脱敏计数与命中类别（发送端生成，接收端复核追加）
  handoff.md                 # 接收端同意后渲染的续接引导（现有 renderHandoffMarkdown 升级）
  receipt.json                # 决策/派发/导入回执（接收端写）
```

`agctx.json` 清单（在 v1 `ContextCapsule` 上扩展，`model/types.go:115-129` 字段全部保留）：

```json
{
  "version": "2.0",
  "bundle_id": "agb-<16hex>",
  "id": "cap-<16hex>",
  "created_at": "2026-12-04T04:10:00Z",
  "sender": { "peer_id": "gd-mac-4a69b13f", "display_name": "GazeDrop Companion",
              "device_kind": "mac", "avatar_color": "#00F0FF", "sigil": "◆ ⌘ △ ⬡" },
  "source": {
    "runtime": "claude-code | codex | antigravity",
    "session_id": "<native session id>",
    "session_title": "<ai-title 或首条用户消息前 80 字>",
    "workspace_root": "/Users/<user>/Developer/Personal/gazedrop-xr",
    "repo_name": "gazedrop-xr",
    "repo_remote": "https://github.com/Boulea7/gazedrop-xr.git",
    "branch": "ux/consent-first-sharing",
    "head_commit": "2693df6aede9a45b4b03d2099287658793aaec52",
    "dirty": true,
    "last_activity_at": "2026-12-04T03:55:00Z"
  },
  "selection": {
    "message_limit": 30, "message_count": 24,
    "open_files": [
      { "path": "daemon/internal/capsule/pack.go", "kind": "go",
        "cursor": { "line": 32, "col": 1 }, "selection": "", "modified_at": "..." }
    ],
    "include_diff": true, "include_file_excerpts": true,
    "budgets": { "max_message_bytes": 8192, "max_messages": 50, "max_bundle_bytes": 8388608 }
  },
  "summary": "正在为 GazeDrop 写 Agent 上下文方向备忘录，已核对七项能力证据……",
  "prompt_intent": "接收方在同一仓库继续实现 .agctx Bundle v2 的会话抽取器与 Android 收件卡。",
  "target_agent": "claude-code",
  "redaction": { "secret_hits": 0, "pii_hits": 2, "filtered_files": 1,
                 "rules_version": "gazedrop-redact-1" },
  "capabilities": ["messages", "diff", "open_files", "excerpts"]
}
```

设计要点：

- **`workspace_root` 是绝对路径但只进同意门后的 Bundle**：它是接收端映射仓库、恢复会话的必需信息；它不进 mDNS/`IdentityCard`（那里继续只给 basename+branch，`PROTOCOL.md:132` 不变）。Bundle 只发给完成四符号核对的配对对端，且接收端同意前不落盘（沿用 `inbox.go:95-141` 不变量）。消息文本里的 `/Users/<name>` 路径仍做 PII 脱敏（§2.4）。
- **`repo_remote` 去掉 URL 内嵌 token**（`https://<token>@github.com/...` → `https://github.com/...`），这是新脱敏规则。
- **消息窗口是「最近 N 条」而非全量**：默认 30 条、单条文本上限 8 KiB、Bundle 总上限 8 MiB（与扫描端点 16 MiB 图像上限同量级，`PROTOCOL.md:416`）；超长工具输出只保留 `tool_calls` 的命令/参数摘要与 `tool_result` 前 2 KiB。N 与预算在打包 UI 可见可调。
- **`open_files` 来自编辑器/Agent 会话的工具记录与 git 改动集合并集**：Claude/Codex transcript 里的 `tool_use`（Read/Edit/Write/Bash）天然给出最近触碰文件；再与 `collectGitKeyFiles`（`pack.go:156-198`）的 git 改动列表合并去重，按最近修改排序取 ≤12。不需要访问编辑器私有状态。

`session/messages.jsonl` 的归一化记录（runtime 中立，每行一条）：

```json
{"seq":12,"ts":"2026-12-04T03:40:11Z","role":"user","text":"核对 PR head 与 CI 状态","source_ref":"<native record uuid/ordinal>"}
{"seq":13,"ts":"...","role":"assistant","text":"PR head 已是 2693df6……","tool_calls":[{"name":"Bash","args_redacted":"git log --oneline -5","result_excerpt":"2693df6 feat(...) ..."}],"source_ref":"..."}
```

`role` 归一为 `user/assistant/tool/system`；工具调用保留 `name`、脱敏后的参数、结果摘录；reasoning/思考块默认**不打包**（可作为高级选项，避免把模型内部推理外发）。

### 2.2 会话抽取器（新增 `daemon/internal/contextbundle/`）

新增一个 `SessionScanner`，输出 `[]SessionRef{Runtime, SessionID, Title, CWD, RepoName, Branch, MessageCount, LastActivityAt, TranscriptPath}`，再由 `PackBundle` 读取选中会话生成 Bundle。三个 runtime 的存储布局本次已在本机实测（只读）：

- **Claude Code**：transcript 在 `~/.claude/projects/<编码 cwd>/<sessionId>.jsonl`，编码规则是把绝对路径的 `/` 换成 `-`（例如本会话所在 worktree 对应 `-Users-ln-Developer-Personal-pico-space-pro-kit`；`GD` 仓当前没有 Claude 项目目录，因为 Codex 在该仓工作——这与任务背景一致）。JSONL 每行一条记录，实测记录类型有 `user/assistant/system`（对话行，`message.role` 与 `message.content` blocks：`text`/`tool_use`/`tool_result`）以及元数据行 `ai-title`（会话标题）、`tools-used`、`attachment`、`file-history-snapshot`、`last-prompt`、`mode`、`permission-mode`。抽取器只取 `type=user|assistant` 且 `message` 存在的行，按 `message.content` block 归一；标题优先读 `ai-title` 记录。
- **Codex**：rollout 文件在 `~/.codex/sessions/YYYY/MM/DD/rollout-<ISO时间>-<uuid>.jsonl`（本机 2026/12/04 有当天文件）。每行顶层 `{ordinal,timestamp,type,payload}`；`payload.type=="session_meta"` 含 `cwd`（用于仓库归属）；对话条目是 `type=="response_item"` 且 `payload.type` 为 `message`（`role` + `content[]`，block 类型 `input_text`/`output_text`）、`agent_message`、`reasoning`、`function_call/function_call_output`、`custom_tool_call/custom_tool_call_output`（实测一个 400 行样本中 agent_message 114、reasoning 85、custom_tool_call 58、function_call 34、message 7）；`type=="compacted"` 标记压缩点——抽取时以压缩后的摘要 + 压缩点之后消息为准，或把 compacted 记录的摘要作为 `summary.md` 输入。
- **Antigravity**：会话库在 `~/.gemini/antigravity`（兄弟审计 `KIT/docs/handoff/AGENT_KILLER_LOOP_AUDIT.md:183` 已指出该目录）与 `~/Library/Application Support/Antigravity/`（本次 ls 见 `app_storage.json`、`blob_storage`、`Cache` 等 Electron 结构）。格式随版本变化，v2 第一版把它列为 **best-effort 适配器**：能读到 JSONL/JSON 就归一，读不到就在 `source.runtime` 标 `antigravity` 但 `messages` 为空并在 UI 提示「该 runtime 会话导入暂不支持，请用文字摘录或 handoff」；不允许猜格式造数据（延续 scan analyzer 的 zero-hallucination 原则，`PROTOCOL.md:466`）。

归属与安全：

- 用 session_meta/cwd 或 Claude 项目目录名反解 cwd，再复用 `discovery.safeGitRepoSummary`（`agents.go:237-259`）取 repo basename/branch；**会话列表 API 只返回标题/仓库/分支/消息数/时间，不返回消息正文**，正文只在用户显式选择某个会话并点「打包预览」后读取。
- 抽取全程只读用户本机文件；不调用任何模型 API 做摘要（`summary.md` 优先用 runtime 自己的标题/压缩摘要；没有就用首条用户消息 + git 最新提交生成确定性摘要，沿用 `pack.go:103-110` 的做法）。
- 新增 CLI：`gazedrop sessions [--json] [--cwd DIR]`（列最近会话）、`gazedrop pack --session <runtime>:<session-id> [--messages N] [--out bundle.tar.gz]`；MCP 增加或扩展 `gazedrop_pack_context`（现有 `gazedrop_send_context` 的参数加 `session_ref`）。

### 2.3 脱敏：在现有 14 条密钥规则上加一层 transcript/PII 清洗

复用 `capsule.RedactText`（`redact.go:70-85`）与 `SanitizeCapsule`（`:117-161`）作为 L1（密钥）与 L2（敏感文件），新增 L3（会话专用）：

1. **递归清洗 JSON 字符串值**：`messages.jsonl` 的 `args_redacted`、`result_excerpt`、`text` 在序列化前对每个字符串跑 `RedactText`（工具输出里最容易带 token，例如 `curl -H "Authorization: …"`、`env` 输出、`.env` 内容）。
2. **新增 PII 规则（默认开启，跨设备 Bundle 不可关）**：IPv4/IPv6 字面量（含 RFC1918/ULA/链路本地）→ `<private-ip>`；macOS 家目录 `/Users/<name>` → `~/`；设备序列号模式（如 `PB3110…`、`ro.serialno` 值、`getprop` 输出中的序列号）→ `<serial>`；邮箱本地部分 → `<email>`（保留域名可选）；`.local` 主机名 → `<host>.local`；常见手机号 → `<phone>`。注意代码摘录里的 RFC5737 文档地址（`192.0.2.*`）是测试夹具，L3 对 `files/` 代码摘录不应用 IP 规则，只对会话文本/摘要应用，避免误伤。
3. **结构性剔除**：环境变量块（`export …KEY=…`）、MCP/settings 配置中的 token 字段、`Authorization`/`Cookie` 头整行、`~/.ssh`/`~/.aws`/`~/.gnupg` 路径下的任何文件（与 `IsSensitiveFilename` 一致）；工具结果超过 2 KiB 截断并加 `…[truncated]`。
4. **脱敏报告与预览闸门**：`redaction-report.json` 记录每类命中数；打包后、发送前，UI 必须展示「已遮盖 N 处疑似密钥、M 处 PII、过滤 K 个敏感文件」并提供脱敏后全文预览（直接复用 `2693df6` 文字摘录的预览交互模式：Android `ExcerptComposer.kt` + Web `InboxRequest.tsx:10-33` 的 `ExcerptPreview` 展开/滚动测量）。用户确认预览后才进入配对/发送——这与文字摘录「preview and consent」（提交 `2693df6`）同一套信任节奏。
5. **接收端二次清洗不变**：Bundle 解包后对所有文本成员再跑一次 `SanitizeCapsule`/L3（协议既有双端原则 `PROTOCOL.md:329`），报告计数追加到 `redaction-report.json`。

### 2.4 传输、存储与端点

- 新 P2P 端点 `POST /api/v1/context-bundles`：鉴权与 `/api/v1/capsules/receive` 相同（已确认配对的 `X-GazeDrop-Session` + Bearer token，`PROTOCOL.md:226`）；请求体为 `application/gzip` tar 流，头 `X-GazeDrop-Bundle-ID`、`X-GazeDrop-SHA256`（对 tar 字节）、`X-GazeDrop-Bundle-Bytes`；服务端流式写 `~/.gazedrop/bundles/staging/<bundle-id>.tar.gz`（0700/0600），校验大小 ≤8 MiB 与 SHA-256，解包时做路径包含检查（拒绝 `..`、绝对路径、符号链接，复用 `pack.go:126-129` 的 `filepath.Rel`  containment 思路并扩展到 tar header），逐文本成员脱敏后构造 `InboxItem{Kind:"context_bundle", Status:"pending_approval"}` 推 WS `inbox.pending_approval`。
- 同意后的落盘布局就是 §2.1 的 Bundle 目录（`~/.gazedrop/bundles/<bundle-id>/`，0700）；`action=save` 只落盘不执行；`action=dispatch` 走 §2.5 恢复。待决 Bundle 的 staging 与决定记录沿用 24h 清理策略（文字摘录已有「私有 pending 24h、最终元数据 1h」语义，`PROTOCOL.md:403`；文件回执有 `receipt_store.go` 持久化与重启恢复）。
- 能力协商：`/api/v1/self` 的 `capabilities` 增加 `context_bundle_v2`（daemon `handleSelf` 已动态追加 `text_excerpt`，`server.go:320`，同法追加）；发送方先 GET 目标 self 确认 cap 与 `peer_id`（`GazeDropApiClient.sendCapsuleDirect` 已有此模式 `GazeDropApiClient.kt:418-443`）；旧端无 cap 时降级为 v1 单 JSON 胶囊（只含 summary/key_files/短 excerpts）或提示「接收端需升级」，不静默失败。
- peer-relay（`peer_relay.go:57-87`）与 Android `LocalPeerReceiverServer` 各加一条 Bundle 路由时，必须保持「P2P 配对 token 不能碰本地控制面」的边界（`PROTOCOL.md:25-28`）：Bundle 收件/回执是 P2P 面；approve/reject/dispatch 仍是 loopback 本地控制面。头显作为 Bundle 接收端时，同意决策在头显本地 `LocalPeerReceiverServer` 内完成（它已有本地决定+落盘模式 `GazeDropController.kt:601-650`），但「派发 Agent」在头显上无 runtime——头显收件只提供「保存/预览/转发给配对 Mac」，dispatch 发生在 Mac 端 Web/CLI。

### 2.5 接收端如何续接：三档，按风险递增

**第 1 档：Save / Stage（默认，零执行）**。同意后 Bundle 落盘，生成升级后的 `handoff.md`（在 `inbox.go:595-625` 现有模板上加「会话最近消息摘要、归一化 messages.jsonl 路径、git.diff 路径、仓库映射提示」）。用户在目标 Mac 上打开对应仓库的 Claude Code/Codex，把 handoff 作为首轮上下文（或 `gazedrop resume <inbox-id>` 打印可复制命令）。这一档今天就能用，是比赛演示的安全底线。

**第 2 档：Seeded Dispatch（显式 dispatch 同意 + 可选 `--dispatch-exec`）**。把现有 `dispatchToLocalAgent`（`inbox.go:543-593`）从「一句路径引用」升级为「带工作区映射的种子 prompt」：

- 新增 `~/.gazedrop/workspace-map.json`：按 `repo_name`+`repo_remote`+`head_commit` 记录发送端 `workspace_root` 到接收端本地 checkout 的映射；首次 dispatch 时若找不到匹配（daemon 扫描 `~/Developer/Personal`、`~/Developer` 下同名 git 仓并比对 remote），API 返回 `needs_workspace` 与候选列表，Web 弹目录选择/CLI 传 `--workspace`，用户确认后写入映射。**绝不自动在任意 cwd 启动 Agent。**
- 种子 prompt（离散 argv、无 shell，沿用 `inbox.go:580` 的 `exec.CommandContext`）：

  ```text
  You are resuming a handed-off agent session from GazeDrop Bundle <bundle_id>.
  Read <bundle_dir>/handoff.md first, then session/messages.jsonl (last N turns)
  and workspace/git.diff. Original workspace <source_root> @ <branch> (<head>);
  local checkout is <mapped_root>. Continue this intent: <prompt_intent>.
  Do not re-ask what the bundle already answers; restate your plan in 3 bullets then proceed.
  ```

  - Claude Code：`claude -p --cwd <mapped_root> "<seed>"`（`--cwd` 以本机 `claude --help` 实际支持为准，实施时核验；不支持则用 `cmd.Dir` 设工作目录）；
  - Codex：`codex exec --cd <mapped_root> "<seed>"`（同上核验 flag）；
  - Antigravity：`agy --prompt "<seed>"` 且 `cmd.Dir=<mapped_root>`。
- 执行模型要改：现有 20s `CombinedOutput` 超时（`inbox.go:578`）只适合探测；真实续接应**detach 启动**（stdout/stderr 追加到 `<bundle_dir>/dispatch.log`，写 `<id>.receipt.json` 的 `dispatch_pid` 与日志路径），或经 Persona/Buffin Hub 的会话 API 启动（第 3 档）。默认仍 `--dispatch-exec=false` 只生成命令与种子文件，符合「Zero Silent Execution」（`PROTOCOL.md:350-357`）。

**第 3 档：Native Session Import（真正「接着同一个会话」，v2.1）**。新增 `daemon/internal/resume/` 适配器，把 `messages.jsonl` 反向写成目标 runtime 的原生会话文件，使 `claude --resume <id>` / `codex resume <id>` 能列出并续接：

- Claude Code：按实测格式写 `~/.claude/projects/<encode(mapped_root)>/<new-uuid>.jsonl`，至少包含 `sessionId`、`type:"user"/"assistant"` 记录与 `message.content` blocks（text/tool_use/tool_result），并补 `ai-title`；用本机真实 transcript 做 golden 测试（读一个现有 jsonl → 归一化 → 重写 → 再解析，断言消息数与文本一致）。**写入新 UUID，绝不覆盖接收端已有会话。**
- Codex：写 `~/.codex/sessions/YYYY/MM/DD/rollout-<ts>-<new-uuid>.jsonl`，按 `session_meta` + `response_item/message` 结构（§2.2 实测）；导入后用 `codex resume` 验证可见。
- 这与兄弟审计中 Buffin 的 `nativeSessions.import`（`KIT/docs/handoff/AGENT_KILLER_LOOP_AUDIT.md:174-176`，含 cwd/remote 归属校验 `:369-437`）和 Persona Hub 的会话 API（`:167-170`）是同一类原语；GazeDrop 不重建 Agent runtime，只做跨设备 Bundle 的运输+同意+格式桥。若检测到 Persona(:18660)/Buffin(:19514) Hub 在线（`agents.go:121-137` 已有端口探测），第 3 档可改为调其建会话 API 并把 Bundle 作为首轮上下文（对齐 `AGENT_KILLER_LOOP_AUDIT.md:343-362` 的最小行动序列），避免自己维护 runtime 适配。
- 导入是独立的、需用户在同意门额外勾选「导入为新会话并恢复」的动作；receipt 记录新 runtime session id，发送方可经现有 capsule receipt 通道看到 `dispatched`（v1 状态机已有 `dispatched` 终态，`inbox.go:305`）。

### 2.6 协议安全边界（不变量）

- 未同意的 Bundle 不写 Bundle 目录、不启动任何 Agent（沿用 `PROTOCOL.md:354-357`）；请求体里的 `status/action/auto_approve` 字段一律忽略（`PROTOCOL.md:356`）。
- 远程配对 token 不能调 inbox approve/dispatch（`requireLocalControl`，`server.go:276-279`；relay 不转发这些路由）。
- 单次决定终态、不可从 saved 升级 dispatched（`inbox.go:229-236`）；Bundle 项的 dispatch 必须重新走一次显式动作（UI 上「保存」与「派发给 Agent」是两个按钮，对应 `InboxRequest.tsx:76-77` 现在只有一个保存按钮，需要扩成两个）。
- 所有外发内容经发送端脱敏+预览；接收端二次脱敏；脱敏报告随 Bundle 留存，便于赛后/审核解释。
- 载荷加密不在 Bundle v2 范围内单独做（它复用文件传输的明文 HTTP 面）；T45 的 ECDH 载荷加密应作为并行安全批次先于任何公网/不可信网络演示（§4.2 D11），在此之前演示只走家庭 LAN 或 adb/Tailscale 隧道。

---

## 3. UX 流程（五个，按演示价值排序）

### Flow 1（比赛主片，当前 head 即可录）：头显凝视选 Mac → 文件双向 consent

已实现，脚本就是 `GD/docs/CONTEST_SUBMISSION_KIT.md:19-28` 的 2:45：头显系统分享/选择文件 → 附近设备列表选 Mac（或「空间视图」里先手柄标记 Mac 位置、眼动核对、注视+A 选中，`GazeDropSophonStageScreen.kt:244-253`）→ 两端核对四符号并点「配对码一致」（`GazeDropHudScreen.kt:271-276`）→ 发送，Android 卡片显示字节进度/速率/百分比（`TransferReceiptCard.kt:118-141`）→ Mac Web 收件箱检查文件名/大小/配对码/校验标记后「接受并保存」（`web/src/InboxRequest.tsx:68-78`）→ 头显轮询回执显示「对方已保存」（`GazeDropController.kt:550-588`）→ 反方向 Mac Web 拖文件发送、头显收件箱拒绝并回回执。进度条在 D9 打磨后重录（§4.2）。

### Flow 2（旗舰 telepathy 目标片，C 路线核心）：Mac 上的 Claude/Codex 会话 → 打包预览 → 凝视发给头显/第二台 Mac → 同意 → 续接

1. **Mac 侧发起（Web 新「上下文」Tab 或 CLI/MCP）**：在 `http://127.0.0.1:9499/` 伴侣新增「Agent 上下文」页：列出 `gazedrop sessions` 扫描到的本机会话（品牌图标用系统首字母/文字，不随公开仓分发第三方 logo——参照 Buffin 的商标处理 `AGENT_KILLER_LOOP_AUDIT.md:202`），每行显示 runtime、会话标题、仓库 basename@branch、消息数、最近时间；当前活动会话置顶并带「active」。
2. **打包与脱敏预览**：选会话 + N 条消息窗口 → 调 `POST /api/v1/context-bundle/pack`（本地控制面，复用 `PackWorkspace` + 新抽取器）→ 页面展示 Bundle 摘要卡（仓库@分支@commit、改动 stat、open files、最近消息气泡预览、diff 折叠）与脱敏报告条（「已遮盖 3 处密钥、2 处 IP/路径、过滤 1 个敏感文件」），可展开看脱敏后全文（复用 `ExcerptPreview` 交互）；用户可取消勾选 diff/文件摘录、调 N。
3. **选目标与配对**：设备列表选头显（或第二台 Mac daemon）；若目标是头显且用户戴着头显，可在头显 Stage 里凝视已标记的该 Mac……注意方向：此 Flow 是 **Mac→头显**，凝视发生在头显端选择「接收来源」？更顺的编排是：头显端在发送页/收件页先选中 Mac 并完成配对（Flow 1 的配对仪式），Mac Web 的目标列表里该头显显示为已配对；Bundle 发送复用同一 session。凝视在这里的作用是**头显端把 Mac 选为可信目标/来源**（配对必须在两端核对符号，凝视选设备只是选择手段）。
4. **接收同意**：头显收件箱出现「Agent 上下文交接」卡（新 `BundleInboxCard`）：显示发送方、四符号、仓库@分支、会话标题、N 条消息、脱敏计数；展开可只读浏览 `messages.jsonl` 归一化后的对话（VR 内大字号、`unicode-bidi: plaintext` 等沿用摘录样式 `app.css:139-145`）；按钮「保存上下文」「拒绝」；若 Bundle 经 Mac 收件（Mac↔Mac 演示），Web 同意门给三个动作：「保存」「派发给 Claude Code（种子续接）」「导入为新会话并恢复」，Agent chips 按 `source.runtime` 与本机 PATH/Hub 在线状态启用（复活旧海报里 chips 的**语义**，但数据来自 `resolveTargetAgent`/端口探测，不是硬编码）。
5. **续接回执**：dispatch/import 后 receipt 回传发送方；Mac Web 显示「已派发给 Claude Code，日志 ~/.gazedrop/bundles/<id>/dispatch.log」或「已导入新会话 <session-id>，可 `claude --resume`」；头显端看到「对方已保存/已派发」。录屏结尾切到 Mac 上 Agent 已经在同一任务上继续改代码。

### Flow 3（头显主导的「看一眼，把这台电脑正在想的事给我」）：头显请求 Mac 打包当前会话

- 头显凝视选中已配对 Mac（§1.2 真实流程）→ 发送页新增「向这台电脑索取 Agent 上下文」动作 → 经配对通道发一个 `bundle-request`（新 P2P 小消息，只含 `runtime?`/`message_limit`，不含任何会话内容）。
- Mac 侧 daemon 收到请求后**不自动打包外发**（远程配对 token 不能触发本地读取/打包，守住控制面边界），而是在 Mac Web 弹通知「头显请求当前 Claude/Codex 会话上下文」，owner 在 Web 上选会话、看脱敏预览、点发送（回到 Flow 2 第 2-4 步）。这符合「所有外发经本机 owner 预览同意」，也避免头显被窃配对后批量拉取 Mac 会话。
- 若未来要做无人值守，可加「该 peer 已持久信任 + 允许自动发送最近会话摘要」的显式设置（T45 持久信任的一部分），默认关闭。

### Flow 4（双头显）：两台 Space Pro 互传文件/摘录，上下文经 Mac 中转

- 两台头显同 LAN（或一台开热点）→ NSD 互见（`NsdPeerDiscovery`）→ 核对四符号 → 传 21 MB 公开照片并对账 SHA-256（T46 验收）；文字摘录双向。
- 若要演示 Agent 上下文：头显 A 的 Bundle 先经其 USB/无线隧道到 Mac A 打包（或 Mac A 直接作为发送方），发给头显 B；头显 B 保存 Bundle 后，经它自己的 Mac 隧道在 Mac B Web 上 dispatch 恢复。没有第二台头显时，按 T46 预案用「双 Mac daemon（不同 `--peer-id`/端口/独立目录，README `GD/README.md:72` 已有并行伴侣配方）+ 一台头显」模拟两 peer，并在素材中标注模拟。

### Flow 5（Mac 伴侣产品化日常）：安装即常驻、设备绑定一次、进度统一

- `packaging/macos/install-companion.sh`（或 `gazedrop companion install`）：构建/下载版本化 `gazedropd`+`web/dist` 到 `~/Library/Application Support/GazeDropXR/Companion/Releases/<commit>`，渲染并 `launchctl bootstrap` 三个 LaunchAgent（default/peer-relay/file-tunnel），adb 路径按 `PATH`/`/opt/homebrew/bin/adb`/`~/Library/Android/sdk/platform-tools/adb` 顺序发现，设备绑定改为首次在 Mac Web/头显 UI 上确认的「信任设备」记录（存 `~/.gazedrop/trust.json` 0600：peer_id、公钥指纹、设备序列号哈希、撤销时间），替换 `pico-file-tunnel.py` 里硬编码序列号哈希。
- Android 进度条升级为与 Web 同一设计语言：`animateFloatAsState` 驱动填充宽度、1.2s 线性光泽扫过（`Brush` + `infiniteTransition`，尊重 `Settings.Global.ANIMATOR_DURATION_SCALE=0` 与 `isAccessibility`）、ETA 用滑动窗口速率（现有 `speedBytesPerSecond` 已是瞬时值，`GazeDropController.kt:501`，加 EMA 平滑与剩余时间）、单位统一 IEC；卡片高度/字号不动（已符合 56dp 命中与大字号）。

---

## 4. 推荐路线与计划

### 4.1 裁决：为什么是 C 而不是 A 或 B

- **不选 A（原样恢复旧旗舰）**：旧旗舰的三个标志性入口在当前 head 上都是断链死代码（§1.2、§1.4），其中 dwell 自动锁定依赖的合成雷达坐标几何已被作者注释为 legacy（`GazeSpatialTrackingController.kt:11`），Kiroshi 扫描在 Android/Web 无调用方且 VLM 真机物体识别从未验收（`DIGEST_antigravity.md:348`）。在 12-19 截稿前把 14k 行 PR 上的死 UI 全部重新接线并真机录屏，风险集中在眼动 dwell 可靠性与扫描效果，且会与 Codex 正在推进的 consent-first 线冲突。旧代码的**语义和视觉资产**（五 Agent chips、+40dp 门、光泽进度、三体文案）在 C 路线中作为新 Bundle UI 的设计参考复用，而不是整体复活。
- **不选 B（纯收敛）作为终局**：B 能产出一个诚实、可演示、CI 全绿的文件投送参赛包（这正是 T44 的选项 B，且 `CONTEST_SUBMISSION_KIT.md`、`vibelab.yaml` description/slogan、README 顶层已经收敛到位），但它把仓库最有差异化的资产（胶囊协议、脱敏、同意状态机、MCP、Agent 发现、SKILL 生态位）降级为「CLI 手动准备上下文文件」（`GD/README.md:78` 现在就是这个口径）。在 Space Program 评分的创新项上，「头显→Mac→Claude/Codex 会话续接」比「又一个局域网 AirDrop」更贴题，也正是任务标题的 owner 愿景。
- **选 C**：把 B 的文案/物料收敛作为**今天就做的止血动作**（无论 C 成败，公开仓描述与商店配置不能继续卖当前 APK 没有的入口），同时开新 lane 建 Bundle v2。C 的工程依赖全部是本机确定性资源（git、JSONL transcript、现有 Go 包、现有 React/Compose 模式），没有相机/眼动新硬件通路风险；最不确定的「原生会话导入格式」被放在第 3 档且有闸门，不阻塞比赛主片。

### 4.2 三天切片（2026-12-04 ～ 12-06，目标：Bundle v2 后端 + 会话抽取 + 脱敏预览可在 CLI/MCP 跑通）

分支与协作：实施 lane 从 `2693df6` 切 `claude/agctx-bundle-v2`（或编排方指定名），新 PR；Codex 继续在 `ux/consent-first-sharing` 与仓外部署上单一写入，Claude lane 不碰该分支、不碰 `~/Library/Application Support/GazeDropXR` 线上部署、不碰头显。文档/文案补丁可先在 KIT handoff 流程里准备建议，由有权限的 lane 落到 GD 仓。

- **Day 1（12-04）协议冻结 + 抽取器**：写 `docs/AGCTX_BUNDLE_V2.md`（或并入 `PROTOCOL.md` 第 5 节 v2 附录）与 Go 类型；实现 `daemon/internal/contextbundle/session_scan.go`（Claude/Codex 两适配器 + Antigravity best-effort），用本机真实 transcript 的**脱敏夹具**写单测（不把真实会话内容入库，夹具手工构造或用 zero-leak 扫描）；`gazedrop sessions` CLI。验收：`go test ./daemon/internal/contextbundle/...` 绿；在本机只读跑 `gazedrop sessions --json` 能列出当前 Claude/Codex 会话的标题/cwd/分支/消息数（输出经脱敏检查）。
- **Day 2（12-05）Bundle 打包 + L3 脱敏 + 端点**：`PackBundle`（tar.gz、manifest、messages.jsonl、git.diff、open-files、report）；L3 PII 规则与递归清洗；`POST /api/v1/context-bundle/pack`（本地控制面）与 `POST /api/v1/context-bundles`（P2P）+ 解包 containment；`gazedrop pack --session` 与 MCP 参数扩展；双端脱敏测试（含 token/IP/路径/序列号夹具）。验收：打包一个 `gazedrop-xr` 或 KIT 仓的最近会话 Bundle，跑 `scripts/zero-leak-audit.py` 等价 grep 无密钥/IP/用户名泄漏；接收端解包后 report 计数正确。
- **Day 3（12-06）恢复第 1/2 档 + 闸门评审**：workspace-map 与候选仓库扫描；升级 dispatch 种子 prompt 与 detach 执行（日志/receipt）；`gazedrop resume`；Web「Agent 上下文」Tab 的最小版（会话列表→预览→打包→beam 到已配对 peer→inbox 三动作中的 save/dispatch）带 vitest。闸门：若抽取/脱敏不能保证零泄漏或 Web 链路测试不稳，冻结在 save/handoff 档，后续计划相应裁剪。

### 4.3 两周计划（12-07 ～ 12-18，对齐 12-19 09:00 截稿；12-04–12-18 为 Swan 线下真机测期，`KIT/docs/CONTESTS_AND_AWARDS.md:15`）

| 时间 | 工作 | 验收 |
| --- | --- | --- |
| D4–D5（12-07/08） | Web Bundle 收件卡（消息预览/脱敏报告/保存/派发/导入按钮 + i18n 中英 parity）；Web 进度条与 Android 单位口径统一为 IEC；`InboxRequest` capsule 分支接新 kind | vitest 全绿；tsc/build 绿；中英键对齐测试 |
| D6（12-09） | **闸门 1**：脱敏红队（用含假 token/IP/序列号/家目录路径的合成 transcript 打 Bundle，双端清洗后 grep）；不达标则砍 dispatch/import，只留 save+handoff | 零泄漏证据存档；闸门结论写入 handoff |
| D7–D8（12-10/11） | 恢复第 3 档：`daemon/internal/resume` Claude/Codex 原生会话导入 + golden 测试；workspace 映射 UI/CLI；detach dispatch 日志与 receipt；可选 Persona/Buffin Hub 会话 API 桥 | 导入后 `claude --resume`/`codex resume` 可见新会话且消息完整；不覆盖旧会话 |
| D9（12-12） | Android：`BundleInboxCard`（消息只读预览+保存/拒绝/转发 Mac）、`LocalPeerReceiverServer` 加 Bundle 路由、能力协商；`TransferMeter` 玻璃化+补间+ETA（Flow 5）；统一单位 | `testDebugUnitTest/lintDebug/assembleDebug` 与 16KB/图标 CI 等价检查；新逻辑 JVM 单测 |
| D10（12-13） | **闸门 2 + 真机切片**：在 B3110 上跑 Flow 1 重录（新进度条）与 Flow 2 的头显收件预览（若 Android Bundle 未就绪，Flow 2 用 Mac↔Mac Web 录）；30 分钟 soak | 60–90s 一镜到底素材；无崩溃；素材脱敏（IP/序列号/人名） |
| D11（12-14） | 安全批次 T45：文件载荷 ECDH 派生密钥加密（复用握手 shared，加 `X-GazeDrop-Enc` 与分块 AEAD 或先做「隧道强制+文档」的最小版）；持久信任 `trust.json`（TOFU 公钥指纹钉扎+可撤销+UI 管理）；Android `releaseLockForSelected` 补远端撤销；relay 路由最小化复核 | Go race 测试；信任撤销后旧 token/公钥被拒测试 |
| D12（12-15） | Mac 打包产品化：`packaging/macos/install-companion.sh` + LaunchAgent 模板（去硬编码路径/序列号哈希，adb 发现顺序，设备绑定 UI/CLI）；可选签名 .app/DMG（无开发者证书则先 tar+脚本+SHA256，签名列后续）；把仓外部署台账流程收进仓内脚本 | 干净 macOS 用户目录跑安装脚本→三 LaunchAgent 健康→头显隧道建立 |
| D13（12-16） | T46 双人 QA：有第二台头显则两机配对→21MB→SHA→Bundle 回执录屏；无则双 Mac daemon + 单头显模拟并明确标注；全量 `KIT/scripts/verify-all-repos.sh --repos gazedrop-xr`（或等价 CI 核对）；PR 线程 triage（只标记/整理，不 resolve 不回复） | 验证矩阵证据；CI 全绿；38 线程分类清单 |
| D14（12-17） | 比赛材料：`CONTEST_SUBMISSION_KIT.md` 增加 30–45s 上下文镜头脚本（按 D10 实际机制，未验证标 `[待真机]`）；`vibelab.yaml` containers/features 与实际入口对齐（修 `GazeDropRadarDeck` 不存在 id、`hand_tracking` 未使用）；中英摘要；隐私政策/权限用途（EYE_TRACKING/SPATIAL_DATA/多播/本地会话读取说明） | 材料与 APK 行为逐项对照；零泄漏扫描 |
| D15（12-18） | 提交 Vibe Lab/Space Program 包（标题前缀 `【PICO Space Program 参赛作品】`），比 12-19 09:00 留缓冲；Swan 测期最后真机复测与备用录屏 | 提交回执；30 分钟稳定性记录（赛规红线，`DIGEST_repos.md:24`） |

评分对齐：创新 25 分看重空间原生与真实闭环。C 路线的叙事是「凝视选设备（真实眼动锚定）→ consent-first 传输（真机 SHA 证据）→ Agent 会话 Bundle（本机真实 transcript）→ 接收端 Agent 续接」，每一环都有代码/测试/证据，且不依赖「AI 认出任意设备」这类未验证能力；若 D6/D10 闸门触发裁剪，仍保留「文件投送 + 凝视选设备 + 上下文 handoff」的完整诚实故事。

### 4.4 今天（2026-12-04）就该做的文案止血（不等代码、不碰 GD 仓的话由文档 lane 出补丁建议）

1. **GitHub 仓库 description**（本次 `gh repo view` 实测当前值）：`Kiroshi Gaze-Lock LAN AirDrop, Optical Object Scanner & Trisolaran AI Agent Context Telepathy for PICO Space Pro …`——公开仓门面承诺了当前 PR APK 没有入口的扫描/telepathy。建议改为：`Consent-first LAN file & text sharing between PICO Space Pro and Mac/another headset, with redacted Agent context capsules (Claude Code/Codex) over a local Go daemon & MCP.`（CLI/MCP 胶囊能力是真的，可保留 context capsule 字样，但去掉 Kiroshi Scanner/Telepathy 的现用暗示。）
2. **`GD/android/vibelab.yaml`**：`:52` 容器 id `GazeDropRadarDeck` 在 `GazeDropSpatialApp.kt:26-30` 不存在（主窗口是无 id 的 `DefaultWindowContainer`）；`:43` `hand_tracking` feature 无任何 HandTrackingProvider（只有 `GazeDropModels.kt:242` 默认 false 字段）；`:17` `videos: []` 已诚实；description/slogan（`:6-16`）已收敛为文件分享，保持。走 C 且 D9 后 Android Bundle 卡落地，再把 `GazeDropCapsuleWindow` 的真实入口接上或从 containers 移除；在此之前提交商店配置应删掉不存在的 RadarDeck 与 hand_tracking。
3. **死代码处置二选一（随 C 分支做）**：新 Bundle UI 复用 `HolographicConsentGate` 的布局语义与 `formatByteSize`（注意把后者移到公共文件并改 IEC）、`PairingCodeSemantics`（`HolographicConsentGate.kt:143-147` 仍被配对读屏测试引用）；`GazeDropStrings.kt`、`SophonOpticsShaders.kt`、`GazeSpatialTrackingController.kt` 里无调用的 `GazeSpatialMath`、`GazeDropModels.kt` 中 `capsuleDraft/latestScanResult/dwelling*` 等死状态，在 C 分支删除或移到 `android/app/src/archive/`（保持测试不引用），消除「双 i18n 源」（新 UI 内联 `locale.text` 与旧表并存）。
4. **宣传物料标注边界**：`docs/media/gazedrop-xr-poster.png`、`gazedrop-xr-locked-poster.png` 是旧旗舰 UI 渲染图；在新片出来前，README/Release/参赛材料不得把它们当作当前 APK 截图；v0.1.0 Release notes 可加一句「v0.1.0 展示早期 Kiroshi 概念 UI；当前 PR #1 主线为 consent-first 文件/摘录投送，Agent 上下文经 CLI/MCP 可用、客户端一等入口在 v0.2」。`GD/README.md` 顶层已经诚实（`:3,23,29,68,72,78`），保持，不要把旧海报重新放回主图。
5. **`GD/skills/gazedrop/SKILL.md`** 对 Mac Agent 用户基本成立（CLI/MCP 能力真实），但应补两段边界：`pack` 当前打包 git 工作区而非会话消息（v2 前）；头显 App 当前接收文件与 4 KiB 摘录，通用胶囊走 daemon。v2 落地后更新为 `gazedrop sessions`/`pack --session` 用法。

---

## 5. 给看板/编排方的建议

1. T44 的裁决建议记为「**选 C：比赛包按 B 口径提交（文案止血立即执行），Agent 上下文按本备忘录 §2 Bundle v2 在新 lane 恢复**」，并把 T44 拆成可并行的子任务：T44a 文案/商店/死代码止血（文档 lane，今天）；T44b Bundle v2 协议+抽取器+脱敏+端点（Go lane，Day1-3）；T44c Mac Web 上下文 Tab 与 dispatch/import（Web lane，D4-D8）；T44d Android Bundle 收件卡+进度条打磨（Android lane，D9）；T44e 真机/双人证据（QA lane，D10/D13）。
2. 分支协调：Codex 是 `ux/consent-first-sharing` 与仓外线上部署的单一写入者且仍在活跃提交；Claude/其他 lane 一律从 `2693df6` 开新分支（建议 `claude/agctx-bundle-v2`）与新 PR，协议类型/路由改动先在 `docs/PROTOCOL.md` 或本备忘录评审冻结，避免与 Codex 的 receipt/excerpt 线冲突。仓外 `~/Library/Application Support/GazeDropXR` 部署由 Codex/运维 lane 维护，实施 lane 只只读核对。
3. T45（加密/信任/打包）与 T44c/d 有交集：持久信任 `trust.json` 同时是 Flow 3「头显请求上下文」的前置；载荷加密建议 D11 独立批次但**早于任何非家庭网络演示**；Mac 打包脚本（D12）应把仓外那套版本化 Release+LaunchAgent+回滚台账（`State/build.json` 模式）产品化进 `GD/packaging/macos/`，这是把「本机已顺滑运行」变成「可复现交付」的关键。
4. T46 双人 QA 不阻塞比赛主片：12-13 前若没有第二台头显，按 `MASTER_BACKLOG.md:52` 预案用双 Mac daemon + 单头显模拟并在素材/报告中明确标注；「两台头显眼接触自动传输」不列入 12-19 承诺（代码与硬件证据都不支持），可作为 v0.3 研究项（需要头显间相机/眼动信号或 PICO anchor sharing，参考 `KIT/docs/handoff/NETSIGHT_DIRECTION.md:112-165` 的平台路径分析）。
5. 与 Persona/Buffin 杀手闭环的关系：GazeDrop 的 Bundle v2 是**跨设备、runtime 中立的上下文运输与同意层**，不要在 GazeDrop 里重建 Agent runtime/会话管理；第 3 档恢复优先复用本机 Claude/Codex 原生格式导入，长期把 dispatch 桥接到 Persona Hub（:18660，三 runtime 齐全，`AGENT_KILLER_LOOP_AUDIT.md:163-184`）或 Buffin daemon（:19514，native session import 最完整但有 protocol 7/32 双轨问题，同文 `:205-217`）。这样 GazeDrop 在生态里的位置是「空间凝视的投递口 + 跨机上下文胶囊」，与 kit 的 `internal/gazedrop` 包装（`KIT/internal/gazedrop/gazedrop.go`）和 8 端口 reverse 编排（`KIT/internal/wireless`，端口 9499）自然衔接。

---

## 附录 A：本次运行的验证命令与结果（2026-12-04 04:00 前后，只读）

- `git -C /Users/ln/Developer/Personal/gazedrop-xr log --oneline -15`：HEAD `2693df6 feat(sharing): preview and consent to paired text excerpts`（2026-12-04 03:12:55 +08），其下 `32332b8 feat(recovery): restore incoming transfers after a companion restart`（02:50）、`16bb7bb docs: identify the icon used in the recorded transfer demo`（02:07）等；`git status`：`On branch ux/consent-first-sharing … nothing to commit, working tree clean`，与 origin 同步。
- `git ls-remote origin refs/heads/ux/consent-first-sharing refs/pull/1/head`：两者均 `2693df6aede9a45b4b03d2099287658793aaec52`。
- `git diff --stat 16bb7bb..HEAD`：72 文件、`+6563/-599`（含 receipt_store/decision、text_excerpt 三端、recovery 测试、i18n、web 测试）。
- `gh pr view 1 --repo Boulea7/gazedrop-xr --json state,headRefOid,mergeable,updatedAt,title`：`OPEN` / `MERGEABLE` / head `2693df6…` / updated `2026-12-03T19:50:24Z`。
- `gh run list --repo Boulea7/gazedrop-xr --branch ux/consent-first-sharing --limit 3`：run `47182540053`（head 2693df6，CI，completed/success，2026-12-03T19:13:11Z）、`47178361724`（32332b8 success）、`47170233668`（16bb7bb success）。
- `gh repo view Boulea7/gazedrop-xr --json description`：返回旧 Kiroshi/Telepathy 长描述（§4.4 引用）。
- `gh release view v0.1.0 --repo Boulea7/gazedrop-xr`：published `2026-12-03T05:37:02Z`，资产 7 个（banner 1024/2560、showcase.mp4、debug/release APK、gazedropd darwin-arm64 tar.gz、SHA256SUMS）。
- `curl -s --max-time 5 http://127.0.0.1:9499/api/v1/health`：`{"status":"ok","service":"gazedropd","version":"0.1.0","peer_id":"gd-mac-4a69b13f",…,"uptime_seconds":2882,"peer_count":0,"pending_inbox":1,"protocol_version":"1"}`。
- `curl -s …/api/v1/self`：capabilities 含 `context_capsule,agent_dispatch,text_excerpt`；`active_agents:null`；地址为两个 RFC1918（已脱敏）。
- `curl -s …/api/v1/inbox`（loopback）经 python 汇总：1 条 pending capsule `inb-e7a632b4a97781dd`，sender「Trisolaran Peer」，repo `gazedrop-xr`@`main`，target `Claude Code`。
- `launchctl list | grep -i gazedrop`：`12043 0 dev.gazedrop.default`、`85406 0 dev.gazedrop.peer-relay`、`- 0 dev.gazedrop.pico-file-tunnel`。
- 死代码接线核查（均为 `grep -rn … android/app/src web/src daemon …`）：`GazeSpatialMath/findGazeTargetPeerId` 无外部调用；`SophonOpticsShaders` 零引用；`GazeDropStrings` 仅自身；`HolographicConsentGate` 零调用（但其 `formatByteSize`/`pairingCodeSemantics` 被活代码/测试使用）；`analyzeKiroshiScan`、`packWorkspaceCapsule`（Android）零 UI 调用；Web `packWorkspaceCapsule/beamCapsule/analyzeScan` 在 `web/src` 除 `api/client.ts` 外零调用；`openWindowContainer` 在 Android 源零调用；`NsdPeerDiscovery` 与 `LocalPeerReceiverServer` 均被 `GazeDropController` 实例化。
- 会话存储结构探测（只读）：`ls ~/.claude/projects/` 与对一个现有 jsonl 的记录类型统计（`user/assistant/system` + `ai-title/tools-used/attachment/file-history-snapshot` 等，content blocks 为 `text/tool_use/tool_result`）；`ls ~/.codex/sessions/2026/12/04/` 并解析最新 rollout（顶层 `ordinal/payload/timestamp/type`；`session_meta.cwd`；response_item 子类型计数）；`ls ~/Library/Application Support/Antigravity/` 见 Electron 数据目录。
- 部署目录只读核查：`ls ~/Library/Application Support/GazeDropXR/Companion/Releases`（最新二进制/web 时间戳 03:07/03:08）、`State/build.json`（source_commit `574103a…` 与真机验收 SHA 台账）、三个 plist 内容、`bin/pico-file-tunnel.py:18-23,52-55,89,117-127`。
- 未执行：Gradle/npm/go build/test（只读约束；CI 绿为准）、`adb`/任何头显命令、任何 git 写操作、任何 GitHub 写操作。未创建除本文件外的任何文件。

## 附录 B：关键文件索引（GazeDrop 仓）

- 产品/协议/技能：`GD/README.md:1-90`（当前诚实口径）、`GD/docs/PROTOCOL.md:1-595`（v1 全协议；胶囊 §5 `:276-345`、同意派发 §6 `:348-374`、摘录 `:378-405`、扫描 §7 `:409-467`、API §8 `:471-552`、威胁模型 §10 `:556-566`）、`GD/docs/CONTEST_SUBMISSION_KIT.md:1-35`（已收敛的 2:45 脚本）、`GD/skills/gazedrop/SKILL.md:1-116`、`GD/android/vibelab.yaml:1-60`
- Android 活主线：`android/app/src/main/kotlin/dev/gazedrop/xr/GazeDropSpatialApp.kt:22-53`（三容器注册）、`state/GazeDropController.kt:140-767`（控制器/配对/发送/收件/持久隧道）、`ui/GazeDropHudScreen.kt:69-468`（三 Tab 主窗）、`ui/GazeDropSophonStageScreen.kt:72-288`（空间选设备）、`spatial/StageTracking.kt:37-169`（稳定眼瞄+手柄标记）、`spatial/SpatialReceiver.kt:11-57`、`ui/TransferReceiptCard.kt:90-182`（卡片+`TransferMeter`）、`ui/ExcerptComposer.kt`、`network/NsdPeerDiscovery.kt`、`network/LocalPeerReceiverServer.kt`、`network/GazeDropApiClient.kt:68-134,145-237,275-360,410-470,532-553`
- Android 死代码/旧旗舰：`ui/HolographicConsentGate.kt`（零调用；`formatByteSize` `:149-156` 被复用）、`ui/GazeDropCapsuleInspectorWindow.kt:10-15`（Inbox 壳）、`spatial/GazeSpatialTrackingController.kt:11-62`（legacy 几何无调用）、`graphics/SophonOpticsShaders.kt`（无引用）、`i18n/GazeDropStrings.kt`（无引用旧双表）、`model/GazeDropModels.kt:255-319`（dead draft/scan/dwell 状态）
- Go 后端：`daemon/cmd/gazedropd/main.go:24-43`（flags）、`daemon/cmd/gazedrop/main.go:83-101,350-441`（CLI pack/beam-context）、`daemon/internal/server/server.go:249-282`（路由表）、`:318-324`（self 隐私）、`daemon/internal/server/peer_relay.go:17-87`（受限 relay 允许表）、`daemon/internal/capsule/pack.go`、`capsule/redact.go`、`capsule/inbox.go`、`capsule/text_excerpt.go`、`daemon/internal/discovery/agents.go`、`discovery/mdns.go`、`daemon/internal/handshake/handshake.go`、`daemon/internal/mcp/server.go:72-156`、`daemon/internal/scan/analyzer.go`、`daemon/internal/transfer/receipt_store.go`、`receipt_decision.go`
- Web：`web/src/App.tsx:39-359`（三 Tab，无胶囊 UI）、`web/src/TransferProgress.tsx`、`web/src/styles/app.css:90-176`（精致进度条）、`web/src/InboxRequest.tsx`、`web/src/api/client.ts:85-107,179-184`（胶囊/扫描客户端方法无调用方）、`web/src/FileDrop.tsx:52-56`（SI 单位）
- 打包/运维：`GD/Makefile:1-49`、`GD/scripts/gazedrop-up.sh`、`GD/scripts/renew-usb-peer.sh`、`GD/scripts/test_icon.py`、仓外 `~/Library/LaunchAgents/dev.gazedrop.{default,peer-relay,pico-file-tunnel}.plist`、`~/Library/Application Support/GazeDropXR/Companion/bin/pico-file-tunnel.py:18-23,52-55,89`、`Companion/State/build.json`
- 编排侧参照：`KIT/docs/handoff/MASTER_BACKLOG.md:50-52`（T44/T45/T46）、`KIT/docs/handoff/AGENT_KILLER_LOOP_AUDIT.md:163-217`（会话 resume/import 既有原语与 Persona/Buffin 对比）、`KIT/docs/handoff/NETSIGHT_DIRECTION.md`（同批决策备忘录格式与平台路径）、`KIT/internal/gazedrop/gazedrop.go:118-131,253-273,574-640`（kit CLI 包装）、`/tmp/claude-takeover/understand/DIGEST_repos.md:112-126,350,466`（GazeDrop 审计段，已用当前代码复核并更新基线）

---

## 复核（第二审）

- 复核时间：2026-12-04 04:12–04:18（+08），独立第二审；方法为本人重跑只读 `git log/status/diff/ls-remote`、`grep`、`gh pr/run/repo/release` 只读查询、`curl 127.0.0.1:9499`、`launchctl`、`plutil`/`plistlib`、Python 只读解析本机 transcript 与部署台账。未运行 Gradle/npm/Go 构建或测试，未执行 adb/头显操作，未对 GitHub 写操作，未修改 `gazedrop-xr` 任何文件；对本文件仅追加本节。
- 复核期间 `GD/` HEAD 仍为 `2693df6`、工作树干净；仓外部署在 04:15 发生一次活动 lane 改写（见主张 8）。PII 已脱敏（RFC1918 地址记为 `<private-ip>`，不记录任何序列号/令牌）。
- 选取对 A/B/C 裁决最承重的 8 条事实主张逐条复核：**✅ 属实 5 项、⚠️ 部分 2 项、❌ 不符 1 项**（计数见末尾）。

### 主张 1：证据基线（HEAD/工作区/远端/PR/CI/活 daemon/inbox/LaunchAgent）—— ✅ 属实

- `git -C /Users/ln/Developer/Personal/gazedrop-xr log --oneline -3` 顶部仍为 `2693df6 feat(sharing): preview and consent to paired text excerpts`，其下 `32332b8`、`16bb7bb`；`git status --short --branch` 仅输出 `## ux/consent-first-sharing...origin/ux/consent-first-sharing`，无脏文件；`git ls-remote origin refs/heads/ux/consent-first-sharing refs/pull/1/head` 两者均为 `2693df6aede9a45b4b03d2099287658793aaec52`。
- `gh pr view 1 --repo Boulea7/gazedrop-xr`：`state=OPEN`、`mergeable=MERGEABLE`、`headRefOid=2693df6…`、`updatedAt=2026-12-03T19:50:24Z`，与备忘录一致。`gh run view 47182540053` 四个 job 结论全部 `success`：Go Daemon, CLI & MCP；WebSpatial Client (typecheck, test, build)；PICO OS 6 Spatial Android APK (test, lint, 16KB ELF)；Zero-Leak & Hygiene Audit。
- `git diff --stat 16bb7bb..HEAD` = `72 files changed, 6563 insertions(+), 599 deletions(-)`，与附录 A 精确一致。
- 活证据复现：`GET http://127.0.0.1:9499/api/v1/health` 返回 `version 0.1.0`、`peer_id gd-mac-4a69b13f`、`peer_count 0`、`pending_inbox 1`；`/api/v1/self` 的 `capabilities=["file_beam","context_capsule","agent_dispatch","text_excerpt"]`、`active_agents=null`、两个 RFC1918 宣告地址（脱敏 `<private-ip>`）。`/api/v1/inbox` 唯一 pending 项即 `inb-e7a632b4a97781dd`：`kind=capsule`、`status=pending_approval`、sender display_name「Trisolaran Peer」（peer_id `peer-sophon-xr`）、`repo_name=gazedrop-xr`、`branch=main`、`target_agent="Claude Code"`、`version="1.0"`、`redactions=null`——与 §1.1/附录 A 逐字吻合。
- `launchctl list | grep gazedrop`：`12043 0 dev.gazedrop.default`、`85406 0 dev.gazedrop.peer-relay`、`- 0 dev.gazedrop.pico-file-tunnel`（周期任务无 PID），PID 与备忘录相同；health 的 `uptime_seconds` 由备忘录取证时 2882 增至我复核时 3858，对应同一进程约 03:12 启动、连续未重启。

### 主张 2：否决路线 A 的死代码清单（旧双语文案/AGSL shader/legacy 几何/胶囊第二窗口断链）—— ⚠️ 部分（主结论成立，两处证据表述需修正）

- `GD/android/app/src/main/kotlin/dev/gazedrop/xr/i18n/GazeDropStrings.kt` 实为 320 行；所引文案逐字在：`:106`「对视即锁 · 隔空闪传 · 三体 Agent 意念互通」、`:117`「注视节点 1 秒或轻点即可触发 X25519 对视锁定」、`:186`「眼动/头控凝视目标节点 1.0s 自动触发 X25519 对视锁」、`:291` 英文「Gaze 1.0s at a colleague or workstation to lock …」。全 `android/app/src` 内容 grep `GazeDropStrings` 除该文件自身外零命中（无 import/引用）。
- `graphics/SophonOpticsShaders.kt` 354 行；`:27` 文件头注释列 `KIROSHI_LOCK_RING_AGSL: 1.0s contracting … lock ring`，`:93` 附近为收缩括号环 shader；grep `SophonOpticsShaders|KiroshiLockRing|LockRing` 除自身零引用。
- `spatial/GazeSpatialTrackingController.kt` 62 行；`:11` 自陈「Geometry for the legacy radar layout. Real Stage selection uses only measured anchors.」；`GazeSpatialMath`/`findGazeTargetPeerId` 在 `android/app/src/main` 生产源中确无调用方。**但备忘录「全 `android/app/src` grep 除定义文件外零调用方」的字面说法不成立**：测试 `android/app/src/test/kotlin/dev/gazedrop/xr/network/GazeDropProtocolAndRadarTest.kt:6` import、`:178-187` 调用 `GazeSpatialMath.findGazeTargetPeerId`（命中/未命中两例）。准确表述是「main 生产源零调用，仅一个 JVM 测试覆盖」；按 §4.4 删除/归档该几何时必须同步改此测试，否则 `testDebugUnitTest` 编译失败。
- 胶囊第二窗口断链属实：`ui/GazeDropCapsuleInspectorWindow.kt` 确为 15 行，函数体仅 `SharingWindow(controller, modifier, initialTab = SharingTab.INBOX, onExit = … closeWindowContainer(…))`；`GazeDropSpatialApp.kt:32-43` 注册 `WindowContainer(id = GAZEDROP_CAPSULE_WINDOW_ID /* "GazeDropCapsuleWindow"，:19 */)`；全 `android/app/src` grep `openWindowContainer` 零命中，`GAZEDROP_CAPSULE_WINDOW_ID` 仅出现在注册处与壳内的 `closeWindowContainer`——该容器没有任何打开入口。
- 活眼动流程实质属实，但备忘录把 `intersectMarks`/`StableEyeAim` 的行号安到了 `StageTracking.kt`：锥求交与稳定器实际在 `android/app/src/main/kotlin/dev/gazedrop/xr/spatial/SpatialReceiverAim.kt`（`intersectMarks` 定义于 `:18`，锥半径 `minOf(0.14f, depth * 0.11f)` 在 `:28`；`StableEyeAim` 在 `:37`，阈值 `count >= 4 && last - first >= 140 && …` 在 `:65`）；`StageTracking.kt:112` 实例化、`:130` 调用 `intersectMarks`。对应单测 `src/test/kotlin/dev/gazedrop/xr/spatial/SpatialReceiverAimTest.kt` 存在。`GazeDropSophonStageScreen.kt:57-58` 权限常量、`:70` 按 Picker 类型申请权限、`:245/249/252` 三个动作（Place/Align/Look）均与引用一致。

### 主张 3：`HolographicConsentGate.kt` 是「旧 +40dp 同意门、含 Agent chips、零调用方」的死代码 —— ❌ 不符（对当前 head 的描述错误；该文件是活的共享 UI 层）

- 在 `2693df6` 全 `android/app/src` grep 符号 `HolographicConsentGate` **零命中**：当前代码中不存在名为 `HolographicConsentGate` 的 composable；该文件内也没有任何 `Chip`/Agent chips/`40.dp` 悬浮门（grep `AgentChip|Chip(|40.dp` 在该文件无命中）。
- 历史溯源：`git log -S "fun HolographicConsentGate" -- android/app/src/main/kotlin/dev/gazedrop/xr/ui/HolographicConsentGate.kt` 显示该 composable 存在于初始提交 `0040b19`（当时文件 `:59-65` 注释为「Floating +40dp Z Holographic Consent Gate ("Trisolaran Telepathy")」并定义 `fun HolographicConsentGate(`），在 `f6f2bf7 feat(sharing): add consent-first file transfer on headset and web` 中被移除；文件名被保留，内容改写为当前主线共用组件。备忘录应是把旧版本/海报语义误记到了当前文件上。
- 当前 156 行文件的每个关键件都有活调用方：`AppLocale.text(zh, en)` 扩展（`:40`）被全 App 内联双语使用；`IncomingRequest`（`:96-132`）就是当前 HUD 的收件同意卡，被 `state/../ui/GazeDropHudScreen.kt:384` 调用；`FileAction`（`:43-83`）被 `ExcerptComposer.kt`、`FilePresentation.kt`、`GazeDropSophonStageScreen.kt`、`SavedExcerpts.kt`、`GazeDropHudScreen.kt` 共 6 个文件使用；`formatByteSize`（`:149-156`，1024 进制）被 `TransferReceiptCard.kt:131-134,179`、`GazeDropHudScreen.kt:425,438`、`FilePresentation.kt:108`、`SavedExcerpts.kt:60` 调用；`pairingCodeSemantics`（`:143-147`）被 `src/test/kotlin/dev/gazedrop/xr/ui/PairingCodeSemanticsTest.kt:24` 直接断言。
- 对决策的影响：路线 C「不复活旧旗舰、复用 consent-first 底座」的结论反而更强——当前 `IncomingRequest` 已是诚实同意门。但备忘录 §1.4 第 2 条与 §4.4 第 3 条把该文件整体列为零调用死代码、建议「复用其布局语义并把 formatByteSize 移到公共文件」是误判：它已经是公共 UI 文件；统一 IEC 单位时需同步修改上述 5 个调用点并保持 `PairingCodeSemanticsTest` 绿。

### 主张 4：核心缺口「仓内无会话 transcript 抽取代码」+ §2.2 三种 runtime 存储布局实测 —— ✅ 属实（一处 Codex 结构细节需修正）

- 代码侧：对 `daemon/`、`daemon/cmd`、`web/src`、`android/app/src/main`、`skills/` 全量 grep `jsonl|claude/projects|codex/sessions|rollout|ai-title|session_meta`（限定 go/ts/tsx/kt/md）零命中；`daemon/cmd/gazedrop/main.go:38-68` 的子命令 switch 为 `status/peers/lock/send/pack/beam-context/inbox/approve/reject/watch/scan/mcp`（外加 version/licenses/help），没有 `sessions`；`daemon/internal/` 下不存在 `contextbundle/` 或 `resume/` 包。「从 Claude/Codex 会话打包最近 N 条消息」的动作在当前 head 确实不存在，这是 Route C 最关键的真实缺口。
- Claude Code 布局实测吻合：`~/.claude/projects/-Users-ln-Developer-Personal-pico-space-pro-kit/` 存在（路径编码把 `/` 换 `-` 的规则与备忘录一致）；解析其中当前 jsonl，记录类型含 `user/assistant/system` 与元数据 `ai-title/last-prompt/mode/permission-mode/file-history-snapshot/attachment`，`message.content` block 类型为 `text/tool_use/tool_result`。`ls -d ~/.claude/projects/*gazedrop*` 无匹配——GD 仓确无 Claude 项目目录（与「Codex 在该仓工作」的背景一致）。
- Codex 布局类别吻合但嵌套有出入：`~/.codex/sessions/2026/12/04/` 有数十个当天 `rollout-<ISO>-<uuid>.jsonl`；解析最新一个 4717 行文件，顶层为 `{ordinal,timestamp,type,payload}`，顶层 `type` 计数含 `response_item`(2120)、`event_msg`(1718)、`token_usage_record`、`compacted`(3)、`session_meta`(2)；`response_item` 的 `payload.type` 含 `message`（`role` + content blocks `input_text`）、`reasoning`(468)、`agent_message`(377)、`custom_tool_call`/`custom_tool_call_output`(324/324)、`function_call`/`function_call_output`(298/297)——备忘录列举的记录类别与 compacted 压缩点全部存在。
- 修正点：抽查 3 个当天 rollout，`session_meta` 都是**顶层** `type:"session_meta"`，`cwd` 位于 `payload.cwd`（样本值 `/Users/ln`），`payload` 自身没有 `type` 字段；备忘录 §2.2 所写 `payload.type=="session_meta"` 与当前磁盘格式不符，新抽取器应同时兼容「顶层 type」与「payload.type」两种嵌套。备忘录引用的 400 行样本精确计数（agent_message 114/reasoning 85/custom_tool_call 58/function_call 34/message 7）我未复现（所解析样本不同且大得多），不影响结构可行性结论。
- Antigravity 定位属实：`~/.gemini/antigravity` 与 `~/Library/Application Support/Antigravity/`（含 `app_storage.json`、`blob_storage`、`Cache`、`Cookies` 等 Electron 结构）均存在；v2 把它列为 best-effort 适配器是稳妥口径。

### 主张 5：后端胶囊协议/双端脱敏/同意状态机/派发/MCP 6 工具/CLI 成体系且有测试 —— ✅ 属实（脱敏规则计数自相矛盾）

- `daemon/internal/capsule/pack.go`：`PackWorkspace` 在 `:32-154`（`git rev-parse --show-toplevel` 定根、分支/HEAD 标题、`diff --stat`+`diff --cached --stat`+`status --short` 兜底、key 文件前 2048B 摘录与路径校验、`:152` 末尾强制 `SanitizeCapsule`），`collectGitKeyFiles` 在 `:156-198`，与引用一致。
- `capsule/redact.go` 实际有 **12 条** `regexp.MustCompile`（`:20-64`）：PEM 私钥、`sk-ant-`、`sk-(?:proj-)?`、GitHub 五前缀 `(?:ghp|gho|ghu|ghs|ghr)_`（一条正则覆盖五种）、GitHub 细粒度 PAT 前缀（github 加 _pat_）、Slack `xox[baprs]-`、`AKIA`、`AIza`、Stripe `(?:sk|rk)_(?:live|test)_`、JWT `eyJ…`、`Bearer`、键值密钥赋值；`RedactText` `:70`、`IsSensitiveFilename` `:88`、`SanitizeCapsule` `:117`、占位符 `[REDACTED_SECRET]` `:11`，行号全部精确。
- `capsule/inbox.go`：接收仅入内存 pending；`Approve` `:198-325`（save 写 `~/.gazedrop/inbox/<id>.agctx.json`、dispatch 额外写 handoff/receipt）、`Reject` `:328-389` 零写入；`resolveTargetAgent` `:518-541`、`dispatchToLocalAgent` `:543-593` 离散 argv；真实执行路径的超时确为 `context.WithTimeout(ctx, 20*time.Second)` + `cmd.CombinedOutput()`（`:578-581`），对 Agent 任务必然过短且默认 `--dispatch-exec=false`——备忘录「诚实半成品」定性准确。
- MCP `daemon/internal/mcp/server.go:75-143` 恰定义 6 工具（`gazedrop_list_peers/send_file/send_context/inbox_list/approve_dispatch/scan_analyze`），REST 路由分发在 `:264-301`；CLI 12 子命令见主张 4。测试文件齐备且在 CI 中运行：`daemon/internal/transfer/recovery_test.go`、`daemon/internal/handshake/security_test.go`、Android `X25519CyberSigilTest.kt`、`SpatialReceiverAimTest.kt`、`PairingCodeSemanticsTest.kt`、`GazeDropProtocolAndRadarTest.kt`；head CI 四 job 全绿（主张 1）。
- 文档内部矛盾：§1.4 正确枚举为「12 条正则」，但 §2.3 写「在现有 14 条密钥规则上加一层」（14 来自旧 digest 的表述）。以当前代码为准是 **12 条**；不影响 L3 设计，但备忘录定稿应统一数字。

### 主张 6：客户端缺口——头显无通用胶囊接收路由、relay 白名单不含、Web 胶囊/扫描方法零调用且无 dispatch UI —— ✅ 属实

- `network/LocalPeerReceiverServer.kt`（631 行）路由表 `:179-234` 仅：`GET /api/v1/health|/self`（:179）、`POST /api/v1/handshake/init|confirm`（:184/189）、`POST /api/v1/capsules/text-excerpt`（:194）、`GET /api/v1/capsules/<id>/receipt`（:211）、`GET /api/v1/transfers/<id>/receipt`（:225）、`POST /api/v1/transfers/upload`（:234）；全 Android main 源 grep `capsules/receive` 零命中。
- `daemon/internal/server/peer_relay.go` 的 `allowedPeerRequest`（`:57-87`）白名单与上述 P2P 面一致（self/health GET；handshake/transfers init/upload POST；`textExcerptPath` POST；`textReceiptPath` GET；transfer chunk PUT/complete POST/receipt GET），不含通用 capsule receive，也不转发任何 loopback 控制面路由——备忘录 §2.4 的边界判断成立。
- Web：`web/src/api/client.ts` 中 `packWorkspaceCapsule`（`:85`）、`beamCapsule`（`:99`）、`analyzeScan`（`:179`）在 `web/src` 内除 `api/client.ts` 外 grep 零调用；`web/src/App.tsx:15` 为 `type Tab = 'send' | 'inbox' | 'activity'`；`web/src/InboxRequest.tsx:77` 唯一确认按钮是 `onDecide(item, true)`（保存），`:59` 为拒绝；`App.tsx:239` 固定 `save ? await client.approveInbox(item.id, 'save') : …rejectInbox`——Web 确实没有 dispatch/Agent 选择动作。
- Android 侧 `GazeDropApiClient.packWorkspaceCapsule`（定义于 `:382`，备忘录引 :383-407）与 `analyzeKiroshiScan`（`:532`，与引用一致）均只有定义、无调用方；`GazeDropController.kt:623-628` 的 `item.capsule != null → filesDir/gazedrop_inbox/<id>.agctx.json` 写盘分支在当前路由下没有生产者，「死分支」判断准确。
- 文字摘录是唯一三端接线的上下文类分享，规模数字全部精确：`capsule/text_excerpt.go` 340 行、`server/text_excerpt.go` 192 行、`ui/ExcerptComposer.kt` 112 行、`ui/SavedExcerpts.kt` 81 行；`GazeDropController.sendExcerpt` 在 `:413`；`GazeDropApiClient.sendCapsuleDirect`（`:410-454`）先 `GET /api/v1/self` 做能力探测（`:418-420`），再 POST `/api/v1/capsules/text-excerpt` 并带 `X-GazeDrop-Session`/`Authorization: Bearer`，对 404/405 抛 `ExcerptUnsupportedException` 实现降级。

### 主张 7：安全缺口——文件载荷明文 HTTP、无持久信任/钉扎、「记住连接」只存回环路由、撤销两端不一致 —— ✅ 属实

- `GD/README.md:68` 原文在案：「传输协议 v1 使用 HTTP、临时 X25519 配对和 SHA-256 文件校验。需要链路加密时，请使用已加密的可信隧道。」
- 在 `daemon/internal/handshake`、`server`、`capsule` 中 grep `pin|knownPeer|trustStore|trusted_peer|peerPublicKey` 无任何信任存储/公钥钉扎命中（仅 `owner_forward_test.go` 里名为 `pin` 的 `IdentityCard` 测试变量）；配对会话纯内存、TTL 钳制区间有测试与协议约束。
- `GazeDropController.rememberLocalTunnel()`（`:298-311`）守卫要求 `peer.source == "local_invitation"` 且会话有效；`:304` 注释原文「Save only the loopback destination. The next launch performs a new verified handshake.」；SharedPreferences 仅写 `tunnel_peer_id/tunnel_port/tunnel_name`（`:307-309`）；`PREFS_NAME="gazedrop_xr_prefs"` 与 `KEY_PEER_ID="self_peer_id"` 在 `:756-757`；`buildSelfIdentityCard`（`:708-712`）在缺 ID 时生成 `spacepro-<uuid8>` 持久化——这是设备身份 ID，不是信任锚。
- 撤销不对称复现：Android `releaseLockForSelected()`（`:324-332`）只从本地 state 删除 sessions/confirmedSessionId，不发任何网络请求；Web `App.tsx:168-182` unpair 调 `client.releaseSession(session_id)`，即 `DELETE /api/v1/gaze/sessions/{id}`（`client.ts:80-83`）。看板 T45（`KIT/docs/handoff/MASTER_BACKLOG.md:51`）仍将「文件载荷 ECDH 加密；NSD 发现+持久可撤销信任；仓库外三 LaunchAgent 产品化为 packaging/macos」列为未完成 P1，与备忘录判断一致。

### 主张 8：仓外 Mac 伴侣部署（版本化 Releases + 三 LaunchAgent + 硬编码隧道脚本 + State 真机台账）—— ⚠️ 部分（配置与台账核心属实；计数/台账时效有出入，且复核期间部署正在被改写）

- 三个 LaunchAgent 均存在且 `launchctl` PID 与备忘录一致。复核中（04:15）`dev.gazedrop.default.plist` 与 `dev.gazedrop.peer-relay.plist` 被活动 lane 重写为仅含 ProgramArguments 的 JSON 数组（文件 mtime 04:15、`file` 识别为 JSON；`pico-file-tunnel.plist` 仍为 XML，mtime 12-03 17:36）；其参数内容与备忘录 §1.6 引用**逐字一致**：default 为 `~/Library/Application Support/GazeDropXR/Companion/Releases/gazedropd-109514219413 --listen :9499 --peer-id gd-mac-4a69b13f --name "GazeDrop Companion" --kind mac --no-agent-scan --web-dir …/Releases/web-f5e561e56803 --legacy-pending-dir …/LegacyPending`；relay 为 `Companion/bin/gazedropd-default --listen 127.0.0.1:24997 --peer-forward 127.0.0.1:9499`；tunnel 为 `/usr/bin/python3 …/Companion/bin/pico-file-tunnel.py check`、`StartInterval=45`。早先 `plutil -p` 还读到 default 的 `RunAtLoad=true`、`KeepAlive={SuccessfulExit:false}`、`Umask=63`。
- `Companion/Releases/` 最新条目时间戳与名称吻合：`gazedropd-109514219413`（Dec 4 03:08，约 9.16 MB）、`web-f5e561e56803`（Dec 4 03:07）；运行中 daemon 即 03:08 二进制（进程约 03:12 启动，uptime 连续，见主张 1）。
- `Companion/bin/pico-file-tunnel.py` 硬编码属实：`:18` `ADB = Path("/opt/homebrew/bin/adb")`、`:19` `SERIAL = "127.0.0.1:15555"`、`:20-23` 端口常量（HOST_RX 24998/PICO_RX 9498/COMPANION 9499/PEER_ONLY 24997）；设备身份用 `hashlib.sha256(serial.encode()).hexdigest()`（`:52-55`，serial 取自 `getprop ro.serialno`）；owner 校验用 `hmac.compare_digest` 比对脚本中 `SPACEPRO_USB_SERIAL` 的 SHA-256（约 `:89-90`）。`GD/scripts/renew-usb-peer.sh:3-5` 硬编码 `127.0.0.1:24998`/`:9499` 与 `pinned_id`，`:14-16` 钉死 `device_kind=="pico-space-pro"` 与同一 peer_id。
- `Companion/State/build.json` 的真机验收台账真实：含 `previous_live_acceptance` 与两个 `live_acceptance` 键；全文命中 SHA 前缀 `b358420f`、`0afed35a8` 各 2 次、字节数 `41556` 2 次、`沙丘` 3 次（对应备忘录所述零售 B3110 双向 41,556 字节照片双端 SHA 一致与 12-03 晚 `沙丘共享-1204.webp` 验收）；顶层 `source_commit=574103a0e30429c590b5640c2cfa186a46f0a8b1`，与附录 A 记录一致。
- 出入与时效警告：(a) 备忘录 §1.6 称 Releases 有「10 个内容哈希命名的 `gazedropd-*` 二进制与 8 个 `web-*` 构建目录」，我 04:13 实测目录内为 **4 个 `gazedropd-*`、9 个 `web-*`**（活动 cutover/清理会改变计数，但与备忘录快照不符）；(b) `build.json` 全文不含 `109514219413`、`f5e561e56803`、`2693df6`、`32332b8`，顶层 `binary_sha256`/`web_index_sha256` 仍对应 00:40 的 `574103a`/`web-c208edd784a5` cutover——03:07/03:08 最新部署似乎未回写该台账；(c) 04:15 两个 plist 被改写为 JSON 参数数组后已不是标准 launchd plist 结构，而 `launchd` 仍持有旧作业（PID 12043/85406 未变、服务健康），若重新 bootstrap/登出可能读到新格式失败。这正说明仓外部署是 Codex  lane 的移动靶：备忘录的协调约束（Claude lane 只读、不碰该目录）正确且必要；任何后续 lane 引用部署证据前应重新做只读快照。

### 其他抽查（未计入 8 项，均与备忘录一致或仅有行号漂移）

- `KIT/docs/handoff/MASTER_BACKLOG.md:50-52`：T44（P0，「评审 2693df6 后二选一：A 独立 worktree 重新接线…；B 把 vibelab/套件/poster/Release/README 收敛…」）、T45（P1，载荷加密/持久信任/`packaging/macos` 产品化/38 线程）、T46（P2，双人符号配对→21MB→SHA→`.agctx` 回执，无第二设备则双 Mac daemon 模拟）文本与引用一致。
- `GD/android/vibelab.yaml`：`:17` `videos: []`、`:43` features 含 `hand_tracking`、`:52` 容器 id `GazeDropRadarDeck`（代码中不存在；`GazeDropSpatialApp.kt` 只注册无 id 的 `DefaultWindowContainer` `:26-30`、`GazeDropCapsuleWindow` `:33`、`GazeDropSophonStage` `:45`）、`:54/56` 另两个 id 存在；全 Android 源无 `HandTrackingProvider`（仅 `GazeDropModels.kt:242` `handTrackingActive=false` 字段）；`:7-12` slogan/description 已收敛为文件分享口径。§4.4 文案止血项属实。
- `gh repo view Boulea7/gazedrop-xr --json description` 返回值与 §4.4 引用逐字一致（仍为「Kiroshi Gaze-Lock LAN AirDrop, Optical Object Scanner & Trisolaran AI Agent Context Telepathy …」）；`gh release view v0.1.0`：publishedAt `2026-12-03T05:37:02Z`，7 资产（banner 1024/2560、showcase.mp4、debug/release APK、`gazedropd-v0.1.0-darwin-arm64.tar.gz`、SHA256SUMS）一致。
- `GD/docs/CONTEST_SUBMISSION_KIT.md` 的「## 2 分 45 秒演示脚本」与 0:00–2:45 五行时间轴存在（备忘录引 `:19-28`，实际表体约 `:22-29`，行号小幅漂移）；`GD/Makefile` 内容属实（`build-daemon` 实际在 `:44`，`CGO_ENABLED=0 -trimpath -ldflags="-s -w"`；`build-android` `:57` 含 zipalign `-P 16` 校验 `:60-63`；备忘录引 `:24-46` 偏前约 20 行）。
- `KIT/internal/gazedrop/gazedrop.go:118` 注册 `spacepro gazedrop` 命令组；`:253-273` 二进制发现顺序为 `GAZEDROP_BIN`→PATH `gazedropd`→`../gazedrop-xr/daemon/bin/gazedropd`→`~/Developer/Personal/gazedrop-xr/daemon/bin/gazedropd`，与引用一致。
- 行数精确命中：`discovery/mdns.go` 1091、`NsdPeerDiscovery.kt` 245、`LocalPeerReceiverServer.kt` 631、`capsule/text_excerpt.go` 340、`server/text_excerpt.go` 192、`ui/ExcerptComposer.kt` 112、`ui/SavedExcerpts.kt` 81、`i18n/GazeDropStrings.kt` 320、`graphics/SophonOpticsShaders.kt` 354、`spatial/GazeSpatialTrackingController.kt` 62、`ui/HolographicConsentGate.kt` 156。
- 全仓 grep `eye.contact|eyecontact|mutual.gaze|two.headset|对视|眼神接触|两台头显`（kt/go/ts/tsx/md/yaml）：命中仅旧 `GazeDropStrings.kt` 文案与 `docs/PROTOCOL.md:136` 的仪式命名「Mutual Gaze-Lock X25519 ECDH」，无任何头显间眼接触/对视检测代码——§1.7「场景缺失」判断属实。

### 重要遗漏与修正（供主备忘录定稿）

1. **死代码清单有一处实质性误判**：`HolographicConsentGate.kt` 在 `2693df6` 不是旧同意门（旧 composable 已于 `f6f2bf7` 删除），而是当前活的共享 UI 文件（`IncomingRequest`/`FileAction`/`DetailText`/`PairingCode`/`formatByteSize`/`pairingCodeSemantics`/`AppLocale.text`）。C 路线应在该包内直接扩展 Bundle 收件卡，而非「复用旧门语义」；迁移 `formatByteSize` 为 IEC 需改 5 个活调用点。
2. **删除 legacy 几何有测试联动**：`GazeDropProtocolAndRadarTest.kt` 仍调用 `GazeSpatialMath.findGazeTargetPeerId`；`PairingCodeSemanticsTest.kt` 依赖现文件中的 `pairingCodeSemantics`。§4.4「保持测试不引用」的前提对前者不成立，需先改测试。
3. **文件索引补正**：眼动锥求交/稳定器在 `android/app/src/main/kotlin/dev/gazedrop/xr/spatial/SpatialReceiverAim.kt:18-65`（备忘录附录 B 只列了 `StageTracking.kt` 与 `SpatialReceiver.kt`）；Codex 会话 `session_meta` 为顶层 `type` + `payload.cwd`，与 §2.2 描述的嵌套不同，抽取器需兼容。
4. **数字统一**：脱敏正则当前为 12 条（§2.3 的「14 条」应改）；Releases 实测 4 二进制/9 web 目录（§1.6 的「10/8」应改为取证时点的实测或注明活动清理）；`build.json` 台账滞后于 03:08 cutover，且复核时两个 LaunchAgent plist 正被活动 lane 改写为 JSON 参数数组——仓外部署证据需带时间戳重新快照。
5. **第二审总体判断**：备忘录的核心因果链经独立复核成立——PR/CI/真机台账/活 daemon 基线真实；consent-first 运输与同意底座（X25519、回执持久化、文字摘录三端、双端脱敏、MCP 6 工具、CI 四 job 绿）与代码一致；「会话消息抽取不存在」「通用 Bundle 客户端入口缺失」两个关键缺口无隐藏实现；「双头显自动对视传输」确无代码与第二设备证据。上述问题均为清单级/行号级/时效级偏差，不改变 A/B/C 裁决与三天切片计划；建议在 C 分支开工前先按本节第 1–3 条修正文档与删除清单。

**复核计数：✅ 属实 5（主张 1、4、5、6、7）；⚠️ 部分 2（主张 2、8）；❌ 不符 1（主张 3）。**
