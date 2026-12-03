# Gazedrop-XR PR#1 四份评审合并报告 — Boulea7/gazedrop-xr#1（head `2693df6aede9a45b4b03d2099287658793aaec52`）

- PR：`Boulea7/gazedrop-xr#1`《feat(sharing): show byte progress and recipient decisions on PICO and desktop》，分支 `ux/consent-first-sharing` → `main`，状态 OPEN。
- Head SHA：`2693df6aede9a45b4b03d2099287658793aaec52`（2026-12-04 03:12 +08，「feat(sharing): preview and consent to paired text excerpts」）。已用 `gh pr view` 复核；本机 `gazedrop-xr` 检出（与评审同一 OID）HEAD 与该 SHA 一致、工作树干净。
- Base：`main` @ `6885e6cdd100f8ce3b2de6ddbb99dc0eaaad4123`（同时是 merge-base）。PR 规模 175 个文件、+14082/−6844，与四份评审引用的统计一致。
- CI：本次用 `gh pr checks 1` 复核，该 head 的 run `47182540053` 四个主 job 全绿（Go vet/race/build、Web typecheck/test/build、Android test/lint/16KB APK、Zero-Leak & GitGuardian），cubic 通过；CodeRabbit/Sourcery 跳过。正确性评审在同 OID 本地跑过 `go test -race -count=1 ./...`（daemon）与 `npx vitest run`（web，33/33）。
- 合并来源：correctness（C）、uiux（U）、security（S）、intent（I）四份独立评审。原始发现合计约 54 条（C：4 Major+8 Minor+5 Nit；U：4 Major+11 Minor+3 Nit；S：2 Major+3 Minor+5 Nit；I：2 Major+4 Minor+3 Nit），本报告去重合并为 **阻断项 4、主要问题 8、次要问题 36**。
- 成稿日期：2026-12-04。执行者：Codex（在 gazedrop-xr 仓库的独立 worktree/分支上修改）。
- 核实标记：**【已核实】**＝本次在 head 代码、`git diff 6885e6c..HEAD`、PR 元数据/CI 或独立复现中直接确认；**【待核实】**＝来自评审的行号证据但本次未逐行复读，或必须依赖真机/外部环境才能定论。
- 抽查方式说明：`gh pr diff 1 -R Boulea7/gazedrop-xr` 因该 PR 超过 GitHub diff 20000 行上限返回 HTTP 406 `too_large`；改用 head 检出上的 `git diff 6885e6c..HEAD`（同一 PR diff，文件数与增删统计完全一致）逐行核对 Top 主张，并对 `senderLabel` 做了独立 Go 复现（临时程序在 `/tmp/gd-verify/`，未写入仓库）。
- 脱敏约定：正文一律用仓库相对路径加行号，不写本机用户名路径；真实设备主机名/人名以 `<device-hostname>` 代替；四份材料中没有真实 LAN IP、设备序列号或凭据（PR 媒体经评审目视均为合成夹具）。`127.0.0.1`/`localhost` 是代码与文档中的环回协议常量，也是修复规格的一部分，保留原样。

## Top 主张抽查结果（合并前重点核对的 7 项）

| # | 主张（来源） | 结论 | 直接证据（本次核对） |
| --- | --- | --- | --- |
| 1 | 本地 owner 控制面无任何凭据，CORS 反射任意环回 Origin，`/api/v1/beam/file` 接受 `file_path` 可外发任意文件，owner 出站自动确认 SAS（S-M1） | 确认 | `daemon/internal/server/server.go:287-295` `requireLocalControl` 只查 RemoteAddr+Host 为环回；`:1197-1225` CORS 对任意 scheme=http/https/capacitor 且 host 为环回的 Origin 反射并放行全部自定义头；`:269` 挂载 beam/file；`:815-852` JSON 分支含 `file_path`；`:749-770` 无 session 时 `InitiateWithPeer(..., true)` 自动确认；`daemon/cmd/gazedropd/main.go:41` `control-token` flag 被 `_ =` 静默丢弃 |
| 2 | `senderLabel` 截断不幂等：128 rune 切在空格上时二次校验失败，上传完成后收据校验报错、删除暂存文件（C-M2） | 确认并复现 | `daemon/internal/transfer/receipt_store.go:103-115` 先 TrimSpace 再按 128 rune 截断，返回值可尾空格；`:228` 入库时 `SenderName: senderLabel(rec.PeerName)`；`:265` validate 要求 `r.SenderName == senderLabel(r.SenderName)`；`:237-239` 失败即 `persistPending` 返回错误。独立复现：输入 `strings.Repeat("a",127)+" ab"`，一次 label 为 128 rune 且尾空格，二次 label 为 127 rune，`idempotent=false`；200 字符无空格名幂等 |
| 3 | 决定可见性存在约 15 分钟悬崖：Go 收据查找被 `TokenUntil` 围栏；Android 过期裁剪删除 receipts，过期后保存仍落 MediaStore 但回执 no-op；发送端轮询随 session 停止并把卡片置 UNKNOWN、隐藏查回执入口（C-M1） | 确认（全链路） | `daemon/internal/handshake/handshake.go:30` `MaxTTLSeconds=900`；`receipt_store.go:488-490` HMAC 查找仍要求 `now.Before(r.TokenUntil)`；`android/.../network/LocalPeerReceiverServer.kt:255` TTL 默认 900 且 `coerceIn(60,3600)`；`:510-516` `pruneExpiredSessions` 删除过期 session 并 `receipts.entries.removeIf{...}`（`:157` 每连接调用）；`:532-546` 收据 GET 要求 live locked session；`:127-136` `approveLocalFile` 无 session 检查、照常 `publishDownload`，`receipts.computeIfPresent` 在条目已删时 no-op；`GazeDropController.kt:557-585` 轮询 `while (session.isCurrent())`，finally `stopChecking()`；`model/OutgoingDelivery.kt:64-65,37-40` 置 UNKNOWN 后 `canCheckReceipt=false`；`ui/GazeDropHudScreen.kt:453-456` 据此不渲染 `ReceiptCheckAction` |
| 4 | 选择/分享文件读取失败时只弹横幅，不清空旧 `pickedFile`/已确认接收方，主发送按钮仍可把旧文件发给旧 peer（C-M3） | 确认 | `GazeDropController.kt:355-372` 失败分支（`:362-364`）仅调 `errorMessage`；`errorMessage` 定义在 `:668-670` 只更新 banner 字段；成功分支才 `_state.update{...copy(pickedFile=...)}`；`GazeDropHudScreen.kt:230-233` 发送按钮条件为 `verified && state.pickedFile != null && receiver != null` |
| 5 | 最新头条功能（头显文字摘录、空间标记/眼动选择）无真机验收；空间确认有 4 秒静止硬门且无落点预览，入口生产可达（I-M1、U-M3、U-M4 部分） | 确认（代码与 PR 自述） | `android/.../spatial/StageTracking.kt:93` A 键确认要求 `moved != 0L && now-moved <= 4_000`，否则抛 `StageUnavailable(CONTROL)`；PR body 原文：「Four spatial-selection tests passed. Calibration, anchor alignment and controller selection still need a wearer to verify them on a headset.」且明确「The physical headset verification below belongs to earlier builds」（真机证据属于更早的文件传输构建）；空间入口在 `GazeDropHudScreen.kt:133` 无实验门；`android/app/src/main/res/` 下无 `font/` 目录，配对符号用默认字体 `Text(code, 24.sp, SemiBold)`（`ui/HolographicConsentGate.kt:135-141`），字形表含 `⬡⟐❖✦⌘` 等稀有码位 |
| 6 | X25519 派生的 SharedSecret 不用于加密业务通道：文件/文本/会话 token 明文传输，bearer 可重放（S-M2） | 确认（代码事实） | `grep -rn "SharedSecret" daemon/internal --include=*.go`（非测试）仅见 `handshake.go:58,102,274,420,470`：密钥只用于 `ComputeConfirmProof`（SAS 确认证明）和会话记录；`grep -rln "aes.NewCipher\|cipher.NewGCM\|chacha20" daemon/internal`（非测试）无任何应用加密代码；`docs/PROTOCOL.md` 与 `README.md:68` 自述协议 v1 为 HTTP、依赖可信链路/加密隧道 |
| 7 | 持久化的 anchor 删除集合可累积不可删 UUID，满 12 后 `prepare()` 永久抛 ANCHOR 阻断空间流程（C-M4） | 代码路径确认；SDK 对「已删除 anchor」的返回值待真机 | `android/.../spatial/StageReceiverMarks.kt:33-57`：每个放置 UUID 立即写入 SharedPreferences `"remove"` 集（`:68`→`:35-39`）；只有 `removeAnchor` 返回 `Success` 才剪集合（`:41-47`）；`prepare()` 重试 `pending()-live` 后在 `:56` 以 `pending().size >= 12` 抛错；`updateMark` 在 REMOVED/无效时只删 `entries`（`:106-114`），`loadAnchor` diff 丢弃的 UUID 也不剪持久集（`:98`）；`close()` 只重试当前 entries（`:121-130`） |

抽查中未发现需要整体丢弃的 Top 主张；第 7 项的实际触发频率依赖 PICO SDK 对已删除 anchor 的返回，已在正文降级标注。其余 Major/Minor 条目标记见各节。

## 1. 一句话结论

**需修改后合并，不需要重做。** 四份评审均未发现已证实的 Blocker 级崩溃或数据丢失：核心传输、SHA-256 校验、HMAC 收据日志、原子保存、relay 白名单、摘录脱敏与严格 schema 的实现质量和测试纪律明显高于一般 PR，CI 全绿。但合并前必须处理 4 个门禁项：决定可见性的 15 分钟悬崖（G1，直接削弱 PR 标题承诺）、`senderLabel` 边界名字确定性失败（G2，修复极小）、本地控制面的跨站调用面（G3，至少先收紧 Origin）、新头条功能的真机证据或实验门（G4，需 owner 决策）。另有 8 个主要问题和 36 个去重后的次要项，可按第 6 节的批次顺序落地；其中加密、持久信任、Mac 打包与 T44/T45/T46 看板项衔接，适合在本 PR 修复批次后开独立 lane。

## 2. 阻断项（合并门禁：修复或由 owner 明确接受）

### G1. 接收决定的可见性被 900 秒配对 TTL 截断；头显接收端过期即删收据，慢决策后「已保存」对发送端永久不可见【已核实】

- 合并来源：C-M1（主）；I-m3（头显未决文件/收据生命周期）、U? 无；与 KIT `docs/handoff/GAZEDROP_AGENT_CONTEXT_DIRECTION.md` §1.3/§1.5 记录的「回执窗口=配对有效期」一致。
- 事实链（全部本次核对，见抽查表第 3 行）：
  1. Go 发送端/桌面接收端：配对 TTL 上限 900 秒；收据日志保留 24 小时且有 HMAC proof，但 `LookupReadOnlyReceipt` 在 `receipt_store.go:488-490` 同时要求 `now.Before(r.TokenUntil)`——`TokenUntil` 取自配对过期时间。过期后即使持有收据密钥也返回 404/不可授权（`server.go:695-700` managed 分支）。
  2. Android 接收端（PICO 作为接收方，含 Mac web → PICO 的 USB/relay 方向）：`pruneExpiredSessions()` 在 session 过期时删除 session 和整张 `receipts` map（`LocalPeerReceiverServer.kt:510-516`）；收据 GET 的 `authenticatedSession` 要求 session 仍 live（`:537`）。
  3. 但过期后佩戴者在头显上点「保存」仍会执行 `approveLocalFile`：文件照常写入 MediaStore（`:127-136`），而 `receipts.computeIfPresent` 因条目已删变成 no-op，决定无处可查。
  4. Android 发送端轮询在 session 失效时退出循环，`finally` 调 `stopChecking()` 把卡片置 `UNKNOWN`（`OutgoingDelivery.kt:64-65`）；`canCheckReceipt` 只认 `AWAITING_DECISION/RECEIPT_UNAVAILABLE`（`:37-40`），于是「查回执」按钮被隐藏（`GazeDropHudScreen.kt:453-456`），卡片变成「保存状态未知」且无手动复查入口。
  5. README:33 已部分披露 Go 侧语义（「配对已经过期……请先向接收方核对」），但没有覆盖 Android 接收端「文件已保存、收据被删」的状态分裂，也没有给出产品内恢复路径。
- 失败场景：接收方离开、对比符号、处理大文件超过 15 分钟（真实慢决策很常见）；或 Mac web → PICO 方向佩戴者在 15 分钟后才点保存。结果是文件实际已保存，发送端永远显示过期/未知，PR 标题承诺的「still deciding / saved / declined」在该场景失效。
- 修复要求（给 Codex）：
  - 把「决定回执」的授权与保留和短配对 TTL 解耦：HMAC 回执密钥本身就是收据秘密，Go 侧对 proof 校验通过的只读查找，窗口改为 24h `Received+receiptRetention`（`TokenUntil` 可作为更早的会话级围栏但不能否决持收据密钥的查询）。
  - Android 接收端仿 `excerptReceipts.retainUntil`（`LocalPeerReceiverServer.kt:519-530`）为文件回执建独立 TTL 记录（含 token 摘要/回执校验材料），`pruneExpiredSessions` 不再连带删除 receipts；收据 GET 增加回执级鉴权路径，使配对过期后持回执凭据仍能查最终决定；过期后的 approve/reject 必须落决定记录。
  - Android 发送端持久化 outgoing delivery（至少 receiptId/verifier/会话目标），`UNKNOWN` 卡片保留「查询回执」动作并允许手动/重启后重查。
  - 新增回归测试：时钟越过 session TTL 后接收方才决定，断言 Go 发送端与 Android 发送端都能观察到 `saved`/`rejected`；Android JVM 测试覆盖 `pruneExpiredSessions` 不删独立回执、过期后 approve 仍可被查到。

### G2. `senderLabel` 截断非幂等，边界空格名字会在上传完成后杀死整笔传输【已核实，含独立复现】

- 合并来源：C-M2。
- 事实：`receipt_store.go:103-115` 先去控制字符、`TrimSpace`，再取前 128 rune；当第 128 个 rune 恰好是空格时，返回标签以空格结尾；`validate`（`:265`）用 `r.SenderName != senderLabel(r.SenderName)` 做自洽校验，二次 `senderLabel` 会 trim 掉尾空格得到 127 rune，校验必失败。入库值在 `:228` 已经是 `senderLabel(rec.PeerName)`，所以这是确定性的自相矛盾，不是外部输入巧合。
- 后果链：上传与 SHA-256 全部完成后，`awaitApproval → persistPending → validate` 返回 `invalid receiver receipt`；`ReceiveStream` 走 fail 路径（`transfer.go:248-258,308-312`）删除暂存文件并回 400，发送端看到 `Delivery unconfirmed`，同意卡根本不会创建。`Restore` 也会跳过该 journal 记录（`receipt_store.go:435-439`）。发送方显示名是网络可控元数据（握手 `initiator_name`，body 上限 32 KiB），恶意/异常 peer 可稳定触发；真实用户把名字取到 127 字符加空格边界时同样中招。
- 修复要求：截断后再 `TrimSpace` 并保证非空回退（例如截断后 trim，空则回退 `r.Sender`/本地 peer 名）；加表驱动测试覆盖「127 个 a + 空格 + 后缀」「多字节 130 字」「首尾空白」三类输入，断言 `senderLabel` 幂等、`validate` 通过、`persistPending` 成功；补 `Restore` 该记录的用例。

### G3. 本地 owner 控制面无认证且 CORS 信任任意环回 Origin，任意本机网页可驱动文件外发；裸 adb reverse 文档把全控制面暴露给头显所有应用【已核实】

- 合并来源：S-M1（主）；S-N1/N3、C? 相关文档项次36。
- 事实：
  - 所有 owner 路由（`/ws`、`/api/v1/inbox/*`、`/api/v1/beam/file`、`/api/v1/beam/capsule`、`/api/v1/scan/analyze` 等，`server.go:264-279`）只经 `requireLocalControl` 校验 TCP 对端与 Host 都是环回，没有任何 owner 密钥/会话凭据。
  - CORS 中间件对任意 `http://localhost:<任意端口>`、`http://127.0.0.1:<任意端口>` 等环回 Origin 反射 `Access-Control-Allow-Origin` 并放行 `Authorization` 等全部自定义头（`server.go:1197-1225`）。本机任意恶意网页、带 XSS 的本地开发服务器或本地 Web 应用都能通过预检并跨站调用。
  - `POST /api/v1/beam/file` 的 JSON 分支接受攻击者给定的 `file_path` 与 `target_url`（`:815-852`）；无既有 session 时 `ensureOutboundSession` 以 `autoConfirm=true` 自动完成 X25519 握手与确认（`:749-770`），服务端没有人工 SAS 门（符号比对只存在于官方 React/Compose 客户端）。攻击者可让 daemon 把 `/Users/<user>/.ssh/id_rsa` 之类任意文件发到攻击者控制的响应端（协议与测试向量公开），并由 CORS 允许网页读取响应。
  - `--control-token` flag 被解析后丢弃（`main.go:41`），不存在 owner 秘密。
  - `skills/gazedrop/SKILL.md:30`、`docs/PROTOCOL.md:24` 仍文档化裸 `adb reverse tcp:9499 tcp:9499`（全控制面）；该映射让头显上任何持有 INTERNET 权限的 Android 应用都能连 `127.0.0.1:9499` 获得完整 owner API。PR 新硬化路径是 relay `9499 → 24997` 白名单转发（`peer_relay.go`、README:49-58），但裸映射仍是文档推荐之一，且 Android 客户端仍保留一批直连 `127.0.0.1:9499` 的控制面方法（多数已无调用方，见次25）。
- 风险定性：GazeDrop 的威胁模型是「可信本地链路」，但「环回」不等于「本机所有网页/所有 App 都被授权」；这是真实的跨站本地提权/文件外发面，且修复成本不高。
- 合并前最小修复（本 PR 内必须做）：
  1. 收窄 `isAllowedOrigin`：控制路由只允许 daemon 自身来源（由监听地址推导的 `http://<r.Host>`）加显式开发源（Vite `127.0.0.1:5179`/`localhost:5179`、预览 `4179`）；对控制路由上的非允许 Origin 一律 403（不能只靠 CORS 头，简单请求也要在中间件拒绝）。
  2. 文档与脚本把头显隧道统一改为 relay 映射 `tcp:9499 → tcp:24997`（经白名单 relay），删除/降级裸 `tcp:9499 → tcp:9499` 控制面映射的说明；`renew-usb-peer.sh`/setup 脚本与 README 主路径一致。
  3. 删除 Android 端无调用方的 9499 控制面方法或明确改为只走 relay 白名单路由（与次25 死代码清理同批）。
- 紧随的 T45 安全批次（可开新 PR，但需在本报告修复顺序中登记）：每启动随机 owner token（`~/.gazedrop` 下 0600 文件或环境变量），`requireLocalControl` 与 WS 升级校验；同源 web 构建与 `gazedrop` CLI 携带 token；让 `beam/file`、`gaze/lock` 的 owner 出站路径要求服务端记录的、经客户端人工核对 SAS 的会话，而不是 `autoConfirm=true`；实现或删除 `control-token` flag。

### G4. 两个新头条功能（头显文字摘录端到端、空间标记/眼动选设备）没有真机验收证据；空间入口生产可达且有已知手势门缺陷【已核实代码与 PR 自述；真机结论待补】

- 合并来源：I-M1（主）、U-M3、U-M4；与 KIT `MASTER_BACKLOG.md` T46（双人/真机端到端）和方向备忘录的比赛闸门一致。
- 事实：
  - PR 正文自认空间流程「still need a wearer to verify them on a headset」；`SpatialReceiverAimTest` 只有 4 个纯几何 `@Test`；最新 head 的物理 PICO 检查（APK SHA `2d00b4a1…` 那批）只验证安装、`base.apk` 哈希、启动 Activity 解析和零新权限，没有跑摘录收发或空间 Place→Align→Look。PR 附件里的摘录头显图（`eb730bb7…`）是 API 35 offscreen 渲染加合成备注；`docs/media/paired-file-headset.png` 是 1240×760dp@2x 的 UI 渲染图，不是设备实拍。
  - 空间链路依赖 JVM 测不到的 PICO 运行时行为：右手柄位姿与 A 键边沿（`StageTracking.kt:34-102`）、眼动时间戳时钟域与 `now-frame.timestamp in -15..220ms` 窗口（`:124`）、`WorldTrackingManager` create/load/update 回调（`StageReceiverMarks.kt:59-104`）、`com.picovr.permission.EYE_TRACKING/SPATIAL_DATA` 运行时授权（`GazeDropSophonStageScreen.kt:57-58,139-153`）。
  - 已核实的代码缺陷会直接影响真机成功率：A 确认要求「最后移动在 4 秒内且 `moved != 0`」（`StageTracking.kt:93`），用户按提示持柄超过 4 秒再按 A 就得到「没有可靠的右手柄位姿」的误导性报错；Place 阶段 `points=emptyMap()`（`GazeDropSophonStageScreen.kt:266`）且 `StageMarkScene.kt:68-75` 只画已放置锚点，没有落点预览；配对符号用默认字体裸渲染稀有码位（见 M5）。
  - 空间入口在正式 HUD 中无实验标记（`GazeDropHudScreen.kt:133`），用户可直接进入。
- 处置要求（二选一，需 owner 在合并前拍板）：
  - 方案 A（推荐，若赛前/合并窗口内有 Space Pro）：补真机视频+截图两条链路——(a) `ACTION_SEND` 纯文本→脱敏预览与红action计数→命名发送→Mac/web 保存回执；(b) 手柄标记→眼动核对→注视+A 选中→回到发送页发送。素材按现有文件传输媒体的方式附到 PR；同时修掉 4 秒静止门（改为按 A 时校验新鲜位姿 `now-lastFrame<=220ms` 即可）并加落点预览。
  - 方案 B（无设备时间）：把「空间视图」入口标记为实验功能或仅 `BuildConfig.DEBUG` 可见，名称选择作为正式默认路径；在 `docs/` 加一页 on-device smoke checklist，把真机验收登记为 T46 跟进 issue；PR 描述保留诚实披露。
- 无论哪个方案，G1 的回执测试与 G2 修复都应先合，因为它们是文件/摘录共用的决定链路。

## 3. 主要问题（Major，建议本 PR 内修复或开紧随的跟进 PR）

### M1. 文件选择/系统分享读取失败后，旧文件与已确认接收方仍处于激活态，主发送按钮可能误发旧文件【已核实】

- 来源：C-M3。位置：`android/.../state/GazeDropController.kt:344-372`、`ui/GazeDropHudScreen.kt:230-233`；状态保留见 `model/GazeDropModels.kt:357-369`。
- 场景：已选文件 A 并与 peer P 完成配对（发送就绪）；用户改选「另一个文件」或从其他 App 分享一个无法读取的 URI，失败横幅出现，但 `pickedFile`、`confirmedSessionId`、选中 peer 都没清；醒目主按钮仍显示「发送给 P」，点击会把 A 发出去，而用户以为发的是新文件。系统分享入口 `prepareSharedFile` 走同一失败分支。
- 修复：读取失败路径重置 outgoing 上下文（`pickedFile=null`、清 `confirmedSessionId`/选中会话或回到 `clearOutgoingFocus()` 语义），或在「选择/分享修订未决」期间禁用发送；加控制器测试：先成功 pick A，再让 `describePickedUri`/流打开失败，断言状态回到无待发文件且发送不可用。

### M2. 空间锚点删除集合可累积不可删 UUID，满 12 个后空间标记流程被永久锁死【代码路径已核实；SDK 返回行为待真机】

- 来源：C-M4。位置：`android/.../spatial/StageReceiverMarks.kt:33-57,68,98,106-114,121-130`。
- 机制见抽查表第 7 行。锚点因追踪丢失/SDK 移除而消失时，`entries` 里的标记被删但持久化 `"remove"` 集合里的 UUID 永不清理；下次 `prepare()` 对这些 UUID 重试 `removeAnchor`，若 SDK 对已删锚点返回非 Success，集合只增不减；`pending().size >= 12` 后任何进入标记流程的操作都抛通用 `StageUnavailable(ANCHOR)`，只能清应用数据。
- 修复：把「not found / already removed」类 SDK 结果视为删除成功并剪集合；`updateMark(removed=true)` 与 `loadAnchor` diff 丢弃 UUID 时同步从持久集移除；12 的上限改为只统计真正待 SDK 删除的条目；给 `StageReceiverMarks` 加 JVM 测试（用 fake `WorldTrackingManager`）覆盖「非 Success 但锚点已不存在」与上限语义。真机上确认一次 `removeAnchor` 对已删 UUID 的返回码。

### M3. 两端都无法取消进行中的传输；大文件/错选接收方时只能等完成【已核实】

- 来源：U-M1。位置：Android `GazeDropController.kt:466-520`（`scope.launch` 的 Job 不保存，无 upload Job 字段；现有 Job 字段只有 discovery/pairing/fileSelection，`:159-161`），UI 动作行 `GazeDropHudScreen.kt:194-209` 在 `isUploading` 时隐藏「选择下一个文件/分享摘录」且无停止动作；Web `web/src/api/client.ts:126-139` XHR 无 `abort()`/超时句柄，`web/src/App.tsx:317-320` 活动阶段无按钮。
- 场景：2 GiB 文件在拥挤 Wi-Fi 上传输数分钟，或发送后发现选错已核对接收方；Android 协程在应用级 `SupervisorJob` scope，离开窗口也不停；接收方 decline 不会中止上传。
- 修复：按 `attemptId` 保存上传 Job 与 XHR 句柄；在 `TransferReceiptCard`（PREPARING/TRANSFERRING）和 web `TransferProgress` 加「取消发送」，取消协程/`xhr.abort()`、关闭输入流，进入显式「已取消」态并提供重试；哈希循环已有 `ensureActive()` 取消点（`GazeDropController.kt:479`），确认取消后临时文件/服务端暂存的清理路径。

### M4. 首跑与主文档是开发者级多进程编排；非技术用户在应用内只看到 `gazedropd` 术语，「记住电脑」在主推 USB 路径上不可达【已核实】

- 来源：U-M2、I-M2；与 T45「Mac 伴侣打包」和方向备忘录 §1.6 衔接。
- 事实：
  - 应用空状态文案直接要求「电脑端需运行 gazedropd」（`GazeDropHudScreen.kt:246-247`），web `offlineHint` 同样写「请在这台 Mac 上启动 gazedropd」（`web/src/i18n/index.ts:8,47`，本次 grep 确认）；应用内没有任何「如何连接电脑」入口/引导。
  - README:39-66 的主推 PICO 路径要求：`make build-daemon`、构建 web、启动**两个** daemon（主伴侣带 `--no-mdns --no-agent-scan` 绑 `127.0.0.1:9499`，relay 绑 `24997`）、`adb reverse 9499→24997`、`adb forward 24998→9498`、装 APK、保持 `renew-usb-peer.sh`（30s 续期/90s 租约/四次失败退出）终端存活。主命令显式关闭 mDNS 自动发现和 agent 扫描——恰是 owner 要求的两大自动机制；且文档命令固定 `--peer-id my-gazedrop-mac` 与端口 9499，与日常已在跑的伴侣（本机已有 LaunchAgent 管理的 `127.0.0.1:9499` 实例）冲突时直接 bind 失败。
  - 主 reverse 隧道下头显把伴侣卡解析为 `isCompanionHost=true`/source `self`（`GazeDropJsonCodec.kt:86-88,126`），而「记住本机连接」按钮只对 `source == "local_invitation"` 显示（`GazeDropHudScreen.kt:267-269`；`GazeDropController.kt:298-311`）；广告的「remember a computer」实际只挂在 README:72 旁路段的手工 `gazedrop://beam?...` deep link 上。续期脚本终端死掉后 90 秒 Mac 从头显消失且应用内无提示。
  - 仓内无 `.app`/DMG/签名公证/LaunchAgent 安装器（只有 `Makefile` 与 `scripts/gazedrop-up.sh`；仓库外另有手工维护的 LaunchAgent 部署，不可复现，见方向备忘录 §1.6）。
- 修复（按成本分层）：
  1. 文案先止血：把 `gazedropd` 换成用户语言（「在电脑上打开 GazeDrop 桌面伴侣」），空状态加「如何连接电脑？」引导页（3 步图文 + 文档链接），区分「未检测到电脑伴侣」与「附近没有设备」。
  2. README 把零配置 LAN/mDNS 路径提为第一路径（一条命令 `make build-daemon && ./daemon/bin/gazedropd`，头显自动列出 Mac）；USB 路径收敛为一个 `scripts/setup-usb-tunnel.sh`：解析序列号、复用或启动 9499 伴侣、起 relay、建两条 adb 隧道、pidfile/后台日志跑续期、最后发 `gazedrop://beam` deep link。
  3. 让 companion-host 卡片也能「记住此电脑」（持久化 `127.0.0.1:9499`/relay 目标），或把 deep link 步骤写进主 USB 流程并给具体端口；续期失效要在 UI 有状态提示。
  4. T45：提供 macOS `.app`/一键安装或用户级 LaunchAgent（去硬编码路径/序列号），让伴侣像普通 Mac 应用一样启动。

### M5. 配对符号是安全仪式的唯一 MITM 比对手段，但渲染依赖系统字体回退、无矢量确定性，且新 UI 无配对屏真机证据【代码事实已核实；真机字形待核实】

- 来源：U-M4。位置：`android/.../ui/HolographicConsentGate.kt:135-147`、`crypto/X25519CyberSigil.kt:24-41`（16 字形含 `⬡ U+2B21`、`⟐ U+27D0`、`❖ U+2756`、`✦ U+2726`、`⌘ U+2318`）；web 仅在 CSS 钉 `Apple Symbols, Segoe UI Symbol`（`web/src/styles/app.css:70`；`web/src/PairingCode.tsx:57-60`）；Android `res/` 无 `font/` 目录（本次确认），Compose 未设 fontFamily。
- 风险：四符号左右顺序比对是整个配对的 MITM 检测机制；PICO OS 6 字体回退若把稀有码位渲染成 tofu、emoji 变体或与 Mac Apple Symbols 明显不同的形状，佩戴者要么放弃配对，要么不比对直接点「一致」。旧构建曾在 PICO 上人工比对成功（缓解因素），但重写后的 Compose 配对屏没有 PR 截图/视频。
- 修复：把 16 个形状做成双端共享的确定性矢量（一套 SVG/Canvas path 表），四个等宽符号瓦片固定尺寸/颜色；或子集化打包符号字体并显式设置；加 API 35 配对行渲染测试（zh/en）与 PR 配对屏真机截图；可选在瓦片下加语音形状名小字（`clearAndSetSemantics` 已有朗读，但 gaze 用户不开屏幕阅读器时看不到文字）。

### M6. 配对派生密钥不加密业务通道：文件、摘录、会话 token 在 LAN/隧道上明文，bearer 可在 TTL 内重放；Android TTL 上限比 Go 宽【代码已核实；加密属 T45 已登记范围】

- 来源：S-M2。事实见抽查表第 6 行；token 明文走 `Authorization: Bearer` 头（`server.go:502-507`；`transfer.go:671-684`；Android `LocalPeerReceiverServer.kt:532-546`）；Android 握手 TTL `coerceIn(60, 3600)`（`:255`），Go 侧 clamp 到 900（`handshake.go:172-183`）。
- 风险：开放/访客 Wi-Fi、同 L2 主机、被渗透 AP 或隧道链路观察者可看到全部文件字节与摘录，并捕获静态 bearer；无 nonce/MAC，可在会话有效期内重放数据面请求（向已配对收件箱注入文件/摘录或轮询回执）。ECDH+SAS 只在双方人工比对并中止时防主动 MITM，且确认 HMAC 在客户端点「码一致」之前自动发送。项目文档已声明「HTTP on a trusted local link … use an encrypted trusted tunnel」（`PROTOCOL.md:566`、`README.md:68`），所以这是已知范围而非隐瞒缺陷，但与产品宣传的安全姿态和 T45 目标有差距。
- 修复（建议作为 T45 主 PR，与 G1 回执鉴权一起设计）：用已派生 SharedSecret 做 AES-256-GCM/ChaCha20-Poly1305 通道密封（每方向单调序号 nonce），或本地自签证书 + TOFU/把证书指纹纳入 SAS；token 改为通道绑定或带请求签名/nonce；把 Android TTL clamp 对齐 900；在 README 快速开始把可信链路警告前置，并考虑默认拒绝非环回 `:9499` 绑定、需显式 `--insecure-lan`（与 M7 合并）。

### M7. 守护进程与头显接收服务默认绑定全网卡，握手端点无速率限制、无会话/连接上限【默认值与无限流已核实；资源耗尽细节待压测】

- 来源：S-M3。位置：`daemon/cmd/gazedropd/main.go:24` flag 默认 `:%d`（即 `:9499` 全网卡）；`Makefile:69-70`、`scripts/gazedrop-up.sh:6` 默认同样 `:9499`；路由中间件链只有 CORS（`server.go:284`），全 daemon 非测试代码 grep 不到任何 rate limiter；握手 init 每次 X25519 keygen 且记录存到 TTL（`handshake.go:202-294`，map 插入 `:266-277`，仅按过期清理）；Android 接收服务通配绑定、每连接一协程、15s socket 超时、无连接上限（`LocalPeerReceiverServer.kt:91-118,145-176`）。
- 风险：同 LAN 任意主机可经未认证 `GET /api/v1/self` 枚举主机名/IP/peer ID/能力（`server.go:318-325`）；洪水 `handshake/init` 可消耗 CPU/内存（记录最长活 900s）；慢速连接可耗尽头显协程/socket。数据路由有 token 门，故主要是侦察与可用性风险。
- 修复：默认监听改 `127.0.0.1:9499`，LAN 模式显式 `--listen :9499`/`--lan`（同步改 Makefile 与脚本默认；README 已有切换说明）；对 `/handshake/init|confirm`、`/peers/announce` 加每 IP 限流；限制 pending session 数与并发接收连接数；补读超时/请求体上限。

### M8. 设备显示名默认取 OS 主机名并经 mDNS 与未认证 self 接口广播，可能含真实姓名/组织信息【代码已核实；PR 截图中的主机名证据经评审目视】

- 来源：S-M4。位置：`daemon/internal/discovery/mdns.go:126-132`（`--name` 为空时 `os.Hostname()`，失败才回退 `GazeDrop Node`）；mDNS TXT `name=` 截断 48 rune（`:260-264`）；`GET /api/v1/self` 对任意调用方返回 DisplayName（`server.go:318-325`，仅 ActiveAgents 对非环回剥离）；README:42 的文档命令只传 `--peer-id` 不传 `--name`。PR 已提交的 `docs/media/file-preview-headset.png` 中伴侣标签为真实主机名 `<device-hostname>`（评审已目视；本次 grep 确认该图无任何文档引用，见次34）。
- 修复：默认名改为 `GazeDrop Companion-<4 位随机 hex>` 并支持 web 改名；README 明确主机名会在 LAN 公开广播；配对前可考虑省略/截断 mDNS name TXT；处理含真实主机名的旧截图（替换为夹具图或删除孤儿资产）。

## 4. 次要问题与细节（合并去重，按文件分组）

标记约定同前。跨评审重复项已合并（死代码/双 i18n 合并为次25；会话拆除合并为次14；文案与英文拒绝原因合并为次23）。

### 4.1 `daemon/`（Go 后端、协议、CLI）

- **次1. 摘录审批用原始 action 比较，合法规范化值被误拒（C-m1）【已核实】**：`daemon/internal/capsule/inbox.go:199-205` 已把 `opts.Action` 归一化为小写/trim/默认 `save` 并校验，但摘录分支 `:214` 仍判断 `opts.Action != "save"`（原始值）。循环调用方发 `"Save"` 或 `" save "` 会通过归一化却得到 `ErrExcerptAction` → HTTP 403（`server.go:1157-1160`），与默认 save 文档矛盾。官方 web 恒发 `"save"` 故现网 UI 不受影响。修：比较归一化后的 `action`，`handleApproveInbox` 入口同样归一化；加用例。
- **次2. Web beam 路径 256 MiB 硬顶与 2 GiB 协议/UI 承诺不一致，且错误被客户端吞掉（C-m3）【服务端已核实；web 客户端待核实】**：`server.go:787-810` multipart 经 `ParseMultipartForm(64<<20)` 后用 `LimitReader(f, 256<<20+1)` 读全量并在超 256 MiB 时 413；而接收端与 Android 发送端支持 2 GiB（`transfer.go:32` `DefaultMaxBytes`；`FileTransferWire.kt:20`；Android UI 明示「单个文件最大为 2 GiB」）。`web/src/api/client.ts:133-139` XHR `onload` 拒绝时用通用消息、丢弃 JSON `error`；`web/src/App.tsx:208-221` 把所有失败映射为 `sendError='unknown'`。1 GiB 用户会在 daemon 已接收/落盘大量数据后得到「未收到回执」式泛化错误。修：web 加客户端大小预检与明确文案、透传 `response.error`；中期把 multipart 改为流式 `Transfer.SendFile` 或把上限对齐 `DefaultMaxBytes`。
- **次3. 撤销会话时回执撤销失败会中断事件发布，web 端把 404 当硬错误（C-m4 + I-m4 web 部分）【待核实】**：`server.go:462-480` `Handshake.Revoke` 成功后，`Transfer.RevokeReceiptSession` 出错即在 `:466-469` 返回 500，`gaze_lock.closed`（`:476`）不发布；web `unpair()` 在 DELETE resolve 后才做乐观关闭（`web/src/App.tsx:174-176`），且对已被 TTL 裁剪的会话返回 404 走 `errDisconnect`（`App.tsx:177-179`），UI 残留选择直到刷新。修：先发布 closed/做本地关闭，回执标记错误降级为警告或 200+warning；web 把 404/410 视为撤销成功。
- **次4. 旧 Kiroshi 扫描端点仍挂载，UI 已无调用；配置云 key 时图片可外发第三方（S-M5）【路由已核实；云出口代码待核实】**：`server.go:279` `POST /api/v1/scan/analyze`（24 MiB 限制 `:1184`）仍在 owner 路由上；`daemon/internal/scan/analyzer.go:84-102,343,394` 含 OpenAI/Gemini/Doubao base URL 与请求；web `client.ts:179-188` 与 Android `GazeDropApiClient.kt:532-554` 保留方法但无调用方（本次批量 grep 确认 Android 侧 8 个死方法零引用，见次25）。仓内无密钥（leak audit 干净）。结合 T44「恢复或营销收敛」决策：本 PR 收敛口径下应删除路由与客户端方法，或加 `--enable-scan` 显式门控并文档化云外发；本地 Ollama 保持默认。
- **次5. Windows 伴侣每次重启生成新稳定 peer ID，已记住的电脑失效（C-m7）【待核实】**：`daemon/cmd/gazedropd/main.go:88-94` 仅在 `transfer.ReceiptRecoverySupported` 为真时调 `discovery.CompanionPeerID`，而该常量在非 darwin/linux 为 false（`daemon/internal/transfer/receipt_rename_other.go:10`）；`NewRegistry` 随即每次随机 peer ID（`daemon/internal/discovery/mdns.go:135-137`），头显保存的 `tunnel_peer_id` 失配。 shipped 目标是 macOS/Linux/PICO，影响限 Windows。修：`--peer-id` 为空时始终持久化伴侣 ID；平台标志只门控回执恢复/原子发布。
- **次6. `InboxManager.List` 每次读取都跑 `PruneTextExcerpts`（C-n4）【待核实】**：`daemon/internal/capsule/inbox.go:463-465` 在 List（含每次 WS 快照）里拿写锁做裁剪并可能发布 `inbox.expired`；已有一分钟 ticker 裁剪（`server.go:216`）。修：从 List 移除裁剪，读路径保持轻量。
- **次7. 恢复清理日志丢失错误原因（C-n1）【待核实】**：`server.go:217-219` `PruneRecovered` 返回 err 时只打印固定文案，应带 `%v`。
- **次8. 关停超时分支跳过 `onStop`（C-n2）【待核实】**：`daemon/cmd/gazedropd/main.go:152-155` 超时后直接退出，`Registry.Stop()` 的 mDNS goodbye 与清理 goroutine 等待被跳过；注释只解释回执锁。修：`httpServer.Close()` 后仍调 `onStop`，或修正注释。
- **次9. 中文默认产品仍发英文原生通知，且通知暴露发送者名/文件名（I-m6 + S-N5）【待核实】**：`daemon/internal/capsule/inbox.go:129-155` 通知标题/正文硬编码英文（「GazeDrop XR — Consent Required」「File Consent Required」等）；`daemon/internal/notify/notify.go:25-37` osascript 无 locale；`transfer.go:529-535` 同样把 peer 名/sigil/文件名放进通知。AppleScript 注入已正确防（`notify.go:29-50` `%q`+净化）。修：`InboxOptions`/Notifier 加 `Locale`（默认 zh-CN）并本地化模板；加「仅提示有文件等待」的最小通知设置，降低锁屏/肩窥泄露。
- **次10. `docs/PROTOCOL.md` 的 SAS 中止条件描述比代码宽松（I-n9）【待核实】**：`PROTOCOL.md:179` 称仅当 `resp.sigil` 非空才在不匹配时中止；代码 `handshake.go:405` 与 Android `GazeDropApiClient.kt:195` 对任何 sigil 不等（含空 sigil）都拒绝。代码更安全，应更新文档为无条件相等。

### 4.2 `android/`（Kotlin/Compose/空间）

- **次11. 上传重试非幂等：无稳定传输 ID，20 秒读超时可制造重复同意项（C-m2）【客户端缺 header 已核实；其余待核实】**：`network/GazeDropApiClient.kt:46` `readTimeout(20s)`；`uploadStreamDirect`（`:292-340`）从不设置 `X-GazeDrop-Transfer-ID`（本次 grep 整个文件无该头/TransferID）；`GazeDropController.kt:466` 每次尝试新 `attemptId`，重试（`:529-534`）直接再调 `beamActivePayload`；Android 接收端每次上传生成新 `hdf-<uuid>`（`LocalPeerReceiverServer.kt:427`）。若 OkHttp 在接收端已落盘+写回执后读超时（Go 接收端在 `f.Sync()`+journal 后才响应，`transfer.go:292-308`），用户看到失败后重试会产生两张同意卡/两份保存。线上协议与 Go `beginReceive` 已支持 `X-GazeDrop-Transfer-ID` 与 `ErrTransferIDInUse`。修：每个用户尝试 mint 一个稳定 transfer ID 并带头；模糊失败（超时/连接重置）引导「查询回执」而非盲重传；服务端对同 ID 幂等返回既有记录。
- **次12. 头显接收决策的全局锁跨 MediaStore 拷贝（C-m5）【锁与调用已核实；拷贝实现待核实】**：`LocalPeerReceiverServer.kt:127-143` `approveLocalFile/rejectLocalFile` 带 `@Synchronized`，approve 内调 `publishDownload → saveDownload`（`:606-631`）流式拷贝到 MediaStore；多 GB 文件拷贝期间整个 server monitor 被占，第二个入站文件的 approve/reject 排队（IO  dispatcher 上不卡 UI，但有队头延迟）。修：按 `itemId` 串行或标记 in-flight，拷贝期间释放实例锁，完成后复核状态。
- **次13. 头显接收端从不回收未决入站文件，预算耗尽后所有上传 507（I-m3）【prune 不碰 pending 已核实；容量常量待核实】**：`pruneExpiredSessions`（`:510-516`）只清 sessions/receipts/excerptReceipts，不碰 `pendingFiles`/staging；`network/IncomingFileStaging.kt:18-43` 孤儿清扫跳过 `reservations` 中的文件，容量 64 条/2 GiB。未决文件（用户一直不决定）在进程生命周期内占预算，耗尽后 `reserve()` 返回 null、服务端回 `507 pending_storage_full`（`LocalPeerReceiverServer.kt:428-429`）；`.part` 孤儿靠 24h sweep 且无持久 pending 索引/重启对账。修：加 24h TTL 清扫（移除 pending、`staging.discard`、回调 UI 移除 inbox 行）；启动时对账 staging；与 G1 的独立回执 TTL 一起设计。
- **次14. 配对拆除只做本地：Android 从不调用 releaseSession，系统返回直接 finish 且不走空间状态机（U-m9 + U-m10 + I-m4 合并）【releaseSession 零调用已核实；Back 路径待核实】**：全 `android/app/src/main` grep `releaseSession` 除定义（`GazeDropApiClient.kt:264-272`）外零引用；`GazeDropController.releaseLockForSelected`（`:324-332`）只改本地状态；`selectPeer`（`:262-268`）切换 peer 时只取消握手 job、清 `confirmedSessionId`，不释放旧 peer 的锁（对比配对卡「取消」走 `releaseLockForSelected`）；`platform/LaunchActivity.kt:40-52` 的 `OnBackInvokedCallback` 调 `handleSpatialBackAction()`，后者除错误横幅外返回 false（`GazeDropController.kt:698-702`）→ `finish()`；全 main 源无 Compose `BackHandler`；Android 接收服务也没有 DELETE session 路由。后果：取消/返回/切换后接收端 session+token 仍有效至 TTL（Android 发起握手要 900s），重复配对累积锁；空间 Place/Align/Look 中按返回可能直接退出整个 Activity 而非 Look→Menu→Names→关 stage。Web 侧 `unpair` 会调 DELETE 但把 404 当错误（见次3）。修：`releaseLockForSelected/forgetLocalTunnel`  best-effort 调 `api.releaseSession`（404/410 视为成功）；接收端加 DELETE 路由；加 `BackHandler` 把返回路由进 stage 状态机并先释放未确认配对；web 404 兼容。
- **次15. Android 摘录回执解析接受无绑定的旧 ack，且重复 JSON key 取最后值（C-m6）【待核实】**：`network/GazeDropJsonCodec.kt:269-276` 对缺 `capsule_id` 的 POST 回执直接构造 `InboxItem(kind="capsule", status="delivered")`，`OutgoingDelivery.afterExcerptUpload`（`OutgoingDelivery.kt:67-73`）随即标 DELIVERED 且不再轮询决定；当前两个接收端都总发 `capsule_id`（Go `text_excerpt.go:211-213`、Android `LocalPeerReceiverServer.kt:394-403`），分支在本 PR 不可达，属宽松遗留。`decodeManualExcerpt`（`GazeDropJsonCodec.kt:247-256`）用 kotlinx `JsonObject`，重复 key 后者覆盖，而 daemon `exactFields`（`capsule/text_excerpt.go:100-128`）拒绝重复 key。鉴权由头/token 绑定，非认证绕过，属纵深防御。修：删除无 `capsule_id` 早 ack 分支；摘录信封改用拒绝重复 key 的解码器。
- **次16. 网络安全配置对整个 `*.peer.gazedrop.invalid` 后缀放行明文（S-N2）【待核实】**：`android/app/src/main/res/xml/network_security_config.xml:5-9` 还放行 `127.0.0.1`/`localhost`（宽泛 debug 配置已正确删除）。当前安全依赖 `LanTransport` 是唯一 HTTP 栈且别名解码强制私有地址（`network/LanTransport.kt:36-61`）。修：加回归测试断言无其他客户端解析该后缀，地址守卫集中化。
- **次17. 触控目标 56 dp 低于 60 dp 眼动/手眼 guideline；web 控件 44 px（U-m1）【待核实】**：`ui/theme/GazeDropTheme.kt:15` `MinHitTarget=56.dp`；`FileAction` 高度（`HolographicConsentGate.kt:71`）、tab `heightIn(min=56.dp)`（`GazeDropHudScreen.kt:122`）、刷新 `IconControl` 恰为 56×56 dp 配 22 dp glyph（`:300-305`）；`web/src/styles/app.css:35` 按钮 `min-height:44px`，且 `web/public/app.webmanifest` 声明 `xr_main_scene` 1240×760，web 也是头显表面。修：token 提到 60–64 dp、IconControl 同步（glyph 22–24 dp）；web 交互控件 ≥48 px（若 WebSpatial 是出货目标则 ≥60 px）。
- **次18. 破坏性「拒绝」与主「接受并保存」间距仅 12 dp（U-m2 + I-n8）【待核实】**：`HolographicConsentGate.kt:126-130` `Row(horizontalArrangement=spacedBy(12.dp))`；PR 前旧同意门用 24 dp（diff 可见，cubic 早前也提过）。凝视 dwell/射线或控制器射线误差下，两个 56 dp 高药丸间距 12 dp 容易误触，而拒绝立即发回执。修：间距恢复 20–24 dp，或把拒绝降为低强调独立行并拉开距离。
- **次19. 自定义 2D 控件缺 gaze hover 反馈；NSD 扫描状态无 UI 消费，刷新按钮无扫描态（U-m3）【待核实】**：`FileAction` 只跟踪 focus/press（`HolographicConsentGate.kt:57-69`），`ui/` 下除 3D 标记外没有 `hoverable`/`collectIsHoveredAsState`；`nsdScanning` 已发布（`model/GazeDropModels.kt:280`；`GazeDropController.kt:203,228`）但无 Composable 读取；刷新图标是静态 glyph（`GazeDropHudScreen.kt:300-305`）。修：加 hover 态（填充/抬升/缩放或 PICO Spatial Button）；刷新按钮绑定扫描态（旋转/进度+禁用）。
- **次20. 两端主 CTA 与进度色体系不一致（U-m4）【待核实】**：Android 主色深蓝渐变 `#3C627C→#15374F` 白字（`GazeDropTheme.kt:34`），进度蓝灰 `#638BA5→#205B89`（`TransferReceiptCard.kt:152-155`）；web 主色浅薄荷 `#e4f2f2→#c8e2e5` 深青字 `#16414b`（`app.css:51`），进度青 `#64aeb8→#397887`（`app.css:107-109`）。同一双设备流程两种「主操作/进度」语义色。修：定一套共享品牌 token（建议深蓝 `#205B89` 系、web 也用白字），两端映射同一值。
- **次21. 摘录预览在没有已验证接收方时隐藏发送按钮且无下一步提示（U-m5）【待核实】**：`ui/ExcerptComposer.kt:72-81` 预览态主按钮仅 `receiver != null` 时渲染；调用方只在 verified 时传名（`GazeDropHudScreen.kt:223-226`）；窄屏堆叠下接收方列在下方（`:290-295`）。头显渲染图 `android-share-text.png` 正是「预览卡 + 仅编辑摘录 + 右侧尚未找到设备」。修：预览就绪但无接收方时显示内联提示和「选择接收设备」滚动/聚焦按钮；或保留禁用发送按钮加 tooltip。
- **次22. Android PREPARING/VERIFYING 无不确定进度（U-m6）【待核实】**：`TransferReceiptCard.kt:97-99,118-141` 进度条只在 TRANSFERRING 且有 bytesSent 时出现；`beamActivePayload` 上传前先全量 SHA-256（`GazeDropController.kt:475-485`），大文件哈希可达数十秒，卡片只有静态状态文字；web 有 indeterminate 动画（`web/src/TransferProgress.tsx:45`；`app.css:111-113`）。修：PREPARING/VERIFYING 显示不确定条或 spinner。
- **次23. 中文文案术语与跨端标签不一致，拒绝原因硬编码英文（U-m7 + I-m6 客户端部分）【`gazedropd` 提示已核实；其余待核实】**：`GazeDropHudScreen.kt:280`「忘记本机连接」语法生硬（建议「忘记此电脑」/「移除已记住的连接」）；`:343-344` peer 副标题「本地隧道邀请 · 待配对」向用户暴露隧道内部概念；同一决定 Android 叫「接受并保存」（`HolographicConsentGate.kt:128`）、web 文件叫「确认保存」、摘录叫「保存摘录」（`web/src/InboxRequest.tsx:76-77`）；`web/src/api/client.ts:172` 与 `GazeDropApiClient.kt:516` 分别硬编码 `'Rejected in WebSpatial UI'`、`'Rejected on Space Pro HUD'`，zh 环境也会把英文原因写入记录/日志。修：统一用户语言与决策标签（如卡片标题带上下文、按钮统一「保存」/「拒绝」）；拒绝原因本地化或发空串由服务端存 locale 中性默认。
- **次24. 已存摘录只能查看/复制，不能删除；web 伴侣没有已存摘录历史（U-m8）【待核实】**：`ui/SavedExcerpts.kt:57-81` 无删除入口；`state/AcceptedExcerpt.kt:83-103` 存储层无 delete，文件累积在 `filesDir/gazedrop_inbox/excerpts/*.txt`；web 收件箱只渲染待决与刚决定项（`web/src/App.tsx:332-344`），Mac 上只能去隐藏目录 `~/.gazedrop/inbox/` 找。产品会对疑似密钥做掩码，用户仍可能想删敏感笔记。修：加带确认的删除与存储 API；web inbox/活动页加「已存摘录」列表链接到 `.txt`。
- **次25. 同意卡对 capsule 无内容预览；不可达的第二窗口、废弃双 i18n 表、9 个死 API 方法与大批死状态（U-m11 + U-n3 + I-m5 + C-n3 合并）【死方法/死表/窗口注册本次已核实；死状态字段待核实】**：
  - `HolographicConsentGate.kt:121` 只对 `kind=="text_excerpt"` 渲染 `ExcerptBody`；`capsule`/`.agctx.json` 请求只有发送者、泛化「上下文文件」、无大小、配对码和接受/拒绝——而 capsule 链路仍是 CLI/协议/README 支持的能力（与 T44 直接相关）。
  - `GazeDropSpatialApp.kt:27-43` 仍注册 `GazeDropCapsuleInspectorWindow`（容器 id 常量 `:19`），全 main 源没有任何 `openWindowContainer(GAZEDROP_CAPSULE_WINDOW_ID)` 调用；`GazeDropCapsuleInspectorWindow.kt` 现在只是重复的 `SharingWindow(INBOX)` 壳（旧 capsule/扫描视图已删 −211 行）。
  - `i18n/GazeDropStrings.kt`（约 320 行）除自身声明外零引用（本次 grep 命中数 1）；现行文案全在 inline `locale.text(zh,en)` 对里，两套文案会漂移。
  - `network/GazeDropApiClient.kt:242-588` 的 9 个方法零生产/测试调用方（本次逐个 grep 确认引用数为 0）：`companionLockPeer`、`fetchInbox`、`fetchTransfers`、`approveInboxItem`、`rejectInboxItem`、`packWorkspaceCapsule`、`analyzeKiroshiScan`、`openEventWebSocket`、`releaseSession`（后者见次14，应改为接线而非删除）。
  - `model/GazeDropModels.kt:283-318` 残留 `capsuleDraft`、`screenshots`、`selectedScreenshotId`、`activeBeamTab`、`clipboardPreview`、`dwellingPeerId`、`dwellProgress`、`lockError`、`selectedDispatchAgent`、`tracking`、`scanInProgress`、`scanHintInput`、`latestScanResult`、`scanError`、`capsuleWindowOpen` 等旧 Kiroshi/雷达状态。
  - 修：按 T44 路线决策处理——比赛包按「诚实收敛」删除死窗口/死表/死方法/死状态（`releaseSession` 除外，按次14 接线）；capsule 同意卡要么补只读摘要/差异预览，要么在 UI 承诺中明确不收 capsule；若走方向备忘录的路线 C（`.agctx` Bundle v2 新 lane），在新 UI 中按需复用语义而非保留旧壳。
- **次26. `gd_upload_cloud.xml` 重复同一箭头 path（I-n8）【待核实】**：`res/drawable/gd_upload_cloud.xml:7,10` 的 `M16,16 L12,12 L8,16` 画了两次，造成冗余 overdraw 与抗锯齿边加深；删一条。
- **次27. 新图标在 32 px 小尺寸辨识度不足（U-n1）【待核实，基于 PR 自带对照资产】**：PR 的 `icon-comparison.png`（`fd9e2b2e…`）显示新「收件槽」在 32 px 白/深底上托盘唇与纸面糊成蓝色块，旧 reticle 更易认；512 px 与 SVG 精致。`LauncherIconTest` 只查图层距离不查小尺寸识别。修：出简化小尺寸变体（加粗托盘唇、增强纸/槽对比、减渐变），核验 PICO adaptive icon 与 favicon 的 32/48 px 实际输出。
- **次28. 收件计数两端样式不一致（U-n2）【待核实】**：Android tab 用内联 `" ($count)"` 文本（`GazeDropHudScreen.kt:120`）；web 用圆形 `.count` 胶囊（`web/src/App.tsx:271`；`styles/app.css:38`）。修：Android 分段 tab 用同款圆形 badge 并把计数纳入 semantics。
- **次29. 文件大小单位进制两端不一致且有边界取整问题（I-n7）【待核实；KIT 方向备忘录 §1.3 独立记录同一问题】**：Android `HolographicConsentGate.kt:149-156` 按 1024（41,556 字节→`40.6 KB`，与 `paired-file-headset.png` 一致）；web `web/src/FileDrop.tsx:50-55` 按 1000 且 `maximumFractionDigits:1`（同文件→`41.6 KB`），接近单位边界可显示 `1,000 KB/MB`。修：统一二进制 1024 或统一 SI 并先选单位再取整，加共享边界测试。
- **次30. 新生命周期逻辑测试缺口（C-n5）【待核实】**：没有测试覆盖 Android `LocalPeerReceiverServer` session TTL 过期→收据裁剪、过期后决策；`android/app/src/test/kotlin/dev/gazedrop/xr/network/ManualExcerptWireTest.kt:184` 的时钟推进同时让 900 s session 过期，失败时无法区分是收据裁剪还是 session 过期（cubic 早前也指出）。修：随 G1/G2 补 M1/M2 回归测试与 `senderLabel` 边界表测试。

### 4.3 `web/`（React/TS/CSS/静态配置）

- **次31. CSP 过弱且 `connect-src 'self'` 可能不覆盖 WS（S-N1）【待核实】**：`web/index.html:6` 只设 `connect-src 'self'`，没有 `default-src/script-src`；`'self'` 在部分浏览器不覆盖 `ws://127.0.0.1:9499`（有 bot review 提过），应用虽降级 REST 轮询（`web/src/useCompanion.ts:101-135`）。已核实无 XSS sink（无 `dangerouslySetInnerHTML/innerHTML/eval`）。修：显式 `connect-src 'self' ws://127.0.0.1:9499` 加开发 `ws://127.0.0.1:5179`，收紧 `default-src 'self'`，并验证构建后 WS 实际连通。
- **次32. 次要文字对比度不达 WCAG AA（I-n8）【待核实】**：`web/src/styles/app.css:46` `.state-separator { color:#858d96 }` 在白底上 14 px 约 3.4:1；改用现有 `--secondary`/更深墨色 token。
- **次33. PWA manifest 品牌名漂移（I-n9）【待核实】**：`web/public/app.webmanifest:2` 仍为 `"GazeDrop XR"`，而 Android launcher label、`web/index.html` title、页头 wordmark 已是 `GazeDrop`；对齐 `name/short_name`。

### 4.4 `docs/`、脚本与资产

- **次34. 孤儿媒体与含真实会话信息的截图（I-n9 + S-N4 合并）【零引用本次已核实；图片内容依评审目视】**：`docs/media/file-preview-headset.png`、`docs/media/file-preview-companion.jpg` 在全仓 md/tsx/ts/kt 中 grep 不到任何引用（本次确认）；其中 `file-preview-headset.png` 含一次真实测试会话的四符号（代码 ephemeral、测试会话，无实时风险）和真实主机名 `<device-hostname>`。修：把两张图接入 README/文档或删除；对外素材统一用 PR 新附件的夹具命名模式。
- **次35. 启动脚本/Makefile 默认全网卡且日志权限可能过宽（S-M3 附属 + S-N3）【待核实】**：`scripts/gazedrop-up.sh:6` `GAZEDROP_LISTEN` 默认 `:9499`；`Makefile:69-70` `run-daemon` 用 `--listen :9499`；`scripts/gazedrop-up.sh:49-54` 用 shell 重定向创建 `~/Library/Logs/gazedrop-xr/gazedropd.log` 未 chmod，宽松 umask 下可能世界可读（日志含 peer ID/显示名，无 token/载荷，评审已核实无敏感 `log.Printf`）。修：默认改环回（与 M7 一致）；`mkdir -p` 后 `chmod 700` 目录、`chmod 600` 日志。
- **次36. 文档保留裸 `adb reverse tcp:9499 tcp:9499` 全控制面映射（S-M1 附属）【待核实】**：`skills/gazedrop/SKILL.md:30`、`docs/PROTOCOL.md:24` 把裸映射作为教程；与 G3 的最小修复一并改为 relay `9499→24997` 映射并说明差异（relay 有路由白名单/响应过滤，裸映射直达 owner 控制面）。

## 5. 与用户要求（owner 评审标尺与看板）的差距

四份评审的 intent 透镜对照 owner 此前明确的验收要求，结论如下：

1. **真实头显截图/视频门槛：文件核心达标，两个新头条不达标（对应 G4、T46）。** 文件流有 12 月 3/4 日真机 PICO Space Pro 证据：安装 APK 与 SHA-256 回执、PackageManager 图标捕获、真实 demo MP4、SHA-256 匹配与拒绝回执；但本 PR 的文字摘录端到端和空间选设备只有 JVM 几何测试、offscreen API 35 渲染和 PR 中诚实的「需佩戴者验证」声明。按 owner 自己的媒体规则，这是合并前必须补证据或加实验门的差距。本机当前只有一台 PICO Space Pro（设备序列号按脱敏约定不在本报告记录），T46 的双人场景仍待第二设备。
2. **自动发现 Mac/agents 的要求：代码满足，主推文档路径反向关闭（对应 M4、T44）。** mDNS（Go，1091 行零依赖实现）+ Android NSD + USB 续期登记三通道都真实接线，本机活 daemon 的 `/api/v1/self` 能力集含 `file_beam/context_capsule/agent_dispatch/text_excerpt`；但 README 主推 USB 命令带 `--no-mdns --no-agent-scan`，主路径上自动发现和 agent 扫描被显式关掉；agent 状态在新 Android/web UI 两端都不再渲染，scan 端点成为死面（次4/次25）。这正是 `MASTER_BACKLOG.md:50` T44（P0）要求「恢复入口或营销收敛」二选一的冲突点；KIT 方向备忘录已裁决路线 C：比赛包按 B 口径诚实收敛（删死代码/双 i18n、文案与物料对齐文件+摘录），`.agctx` Bundle v2 与 Agent 上下文一等体验开独立 lane。
3. **中文默认：两端默认值已落实，边角仍有英文（对应次9/次23）。** Web 默认 `zh-CN`（`web/src/i18n/index.ts:83-97`）、Android 默认 `AppLocale.ZH_CN` 并持久化；新摘录/空间/收据文案双语齐全。残留：macOS 原生通知恒英文、wire reject reason 英文常量、死代码里的英文串、`gazedropd`/「隧道」术语。
4. **无 mock/假数据：满足。** 生产源没有 mock/fake/demo 产品路径（仅 PICO SDK 类名 `stub.SpatialLaunchActivity` 和 analyzer 里「zero fake hardcoded scans」注释）；合成设备名/笔记只出现在标注的验证媒体与测试中；PR 媒体经四份评审目视无真实人名/IP/序列号/活配对码。
5. **复用项目自有图标：满足且有工程保障。** 原创「收件槽」SVG 派生 Android 自适应/单色/PICO 三层 1024 资产、web favicon/PWA，`LauncherIconTest` 与 `scripts/test_icon.py` 入 CI，Lucide 归属保留；唯一遗留是 32 px 小尺寸变体（次27）。
6. **「记住电脑、发送前重新配对」模型：设计成立但主路径不可达且拆除不彻底（对应 M4、次14）。** 安全模型是临时 X25519+四符号+逐次同意，无账户体系，「重配对」不是缺陷；但记住入口只挂 deep link 旁路、Android 不释放会话、Back 直接 finish，体验与安全姿态都不完整。
7. **产品化与安全基线：与「个人工具可日常使用」的预期有差距（对应 G3、M6、M7、M8、T45）。** 伴侣仍是 CLI/脚本编排，仓库外有手工 LaunchAgent 部署但不可复现；载荷明文、无持久可撤销信任、owner 面无 token 且 CORS 过宽、默认全网卡监听、默认主机名广播。这些已在 `MASTER_BACKLOG.md:51` T45（P1）登记（载荷 ECDH 加密、NSD+持久信任、Mac 打包、8 项小修与 38 线程），本报告的 G3/G1/M6/M7/M8 为其提供了按本 head 行号校准的输入。
8. **测试与验证纪律：是本 PR 的强项，应保持。** Go `-race` 全绿、web vitest 33/33、Android 单测/lint/assemble 与 leak audit CI 全绿；严格闭 schema、relay 过滤、收据 journal、双端脱敏都有测试。缺口集中在 G1/G2 的时钟推进与边界名字（次30），以及真机层。

## 6. 建议的修复顺序（给执行者 Codex）

原则：先修确定性、低成本、卡住核心承诺的缺陷；安全收窄与死代码清理穿插；大改（加密/打包/agctx v2）开独立 PR/lane，不在本 PR 里膨胀。每批结束跑对应验证并在 PR 留痕；不要在共享检出里跑 Gradle（会写 `android/app/build`），在本任务的独立 worktree 执行。

**第 0 批：合并门禁小改（预计 0.5–1 天，全部带测试）**

1. G2：修 `senderLabel`（截断后 trim + 非空回退），加边界表测试与 `persistPending`/`Restore` 用例。验证：`cd daemon && go test -race -count=1 ./internal/transfer/...`。
2. G3 最小集：收窄 `isAllowedOrigin`/控制路由 Origin 拒绝逻辑（自身源 + 5179/4179 dev），加 CORS/跨站用例（恶意环回 Origin 被 403、自身源与无 Origin 本机客户端正常）；改 `SKILL.md`/`PROTOCOL.md`/README 的隧道映射为 relay `9499→24997`（次36）。
3. G1 后端半：Go `LookupReadOnlyReceipt` 对 HMAC 验证通过的查询放开到 24h 保留窗；加时钟越过 `TokenUntil` 的收据查询测试。
4. 次1：摘录 action 比较归一化值（一行 + 用例）。

**第 1 批：决定链路与接收端生命周期（G1 完整闭环 + 次13，预计 1–2 天）**

5. Android 接收端：文件回执独立 TTL 记录（仿 `excerptReceipts`）、收据 GET 回执级鉴权、过期后 approve/reject 落决定；`pruneExpiredSessions` 不再删回执；未决 `pendingFiles/staging` 24h 回收与启动对账（次13）。
6. Android 发送端：outgoing delivery 持久化（含 receiptId/回执材料/目标），`UNKNOWN` 保留手动「查询回执」；补 G1 端到端时钟测试（Go + Android JVM）与 `ManualExcerptWireTest` 时钟解耦（次30）。
7. 次11：稳定 `X-GazeDrop-Transfer-ID`（每用户尝试一个）+ 幂等重试；模糊失败引导查回执。验证：`cd android && ./gradlew testDebugUnitTest`（独立 worktree）。

**第 2 批：误发/误触/状态楔形（M1、M2、次14、次18，预计 1 天）**

8. M1：选/分享读取失败清空 outgoing 上下文 + 控制器测试。
9. M2：`StageReceiverMarks` 幂等剪集合与 12 上限语义修正 + fake SDK 测试；记录真机 `removeAnchor` 已删返回码待 G4 真机环节确认。
10. 次14：Android 接线 `releaseSession`（404/410 成功）、接收端 DELETE 路由、`BackHandler` 走 stage 状态机；web unpair 404 兼容（次3）。
11. 次18：同意按钮间距恢复 20–24 dp。

**第 3 批：取消与进度/交互打磨（M3、次17、次19–22、次28，预计 1–2 天）**

12. M3：Android 保存上传 Job、web 保存 XHR 句柄，两端加「取消发送/已取消+重试」。
13. 次22 PREPARING/VERIFYING 不确定进度；次17 触控目标 60–64 dp 与 web ≥48 px；次19 hover/扫描态；次21 摘录预览无接收方提示；次28 单位统一 1024 + 边界测试；次20 色彩令牌统一；次27 图标小尺寸变体；次28 计数 badge/次31 CSP/次32 对比度/次33 manifest 等小项顺手清。
14. 验证：`cd web && npx vitest run && npm run build`；Android `lintDebug assembleDebug`；Go 全量 `-race`。

**第 4 批：文案/i18n 与死代码收敛（T44 比赛包 B 口径，预计 1 天）**

15. 次23/次9：去 `gazedropd`/隧道术语、统一决策按钮标签、通知中文化（默认 zh-CN）、拒绝原因本地化或置空。
16. 次25：删 9 个死 API 方法中的 8 个（`releaseSession` 已在第 2 批接线）、删 `GazeDropStrings.kt`、不可达 Capsule Window 注册与壳、死 UI 状态字段；次4 scan 端点按收敛口径删除或 `--enable-scan` 门控；次26 重复 drawable；次24 已存摘录删除；次34 孤儿媒体/截图处理；次6 List prune、次7 日志 err、次8 关停 onStop、次5 Windows peer ID、次15 严格 JSON、次16 明文域测试、次35 脚本默认/权限、次10 协议描述、次2 web 大小预检与错误透传/上限对齐。
17. 跑全量测试 + `scripts/zero-leak-audit.py`，确认 CI 四 job 绿。

**第 5 批：合并门禁的证据与产品化决策（与上面并行，依赖设备/owner）**

18. G4：安排 PICO Space Pro 真机录制摘录端到端 + 空间 Place/Align/Look（含 M5 配对符号屏截图、M2 的 anchor 删除行为、次17/18 触控与误触）；若窗口内无设备，先合空间实验门（`BuildConfig.DEBUG`/实验标记 + 名称选择默认）并建 T46 跟进 issue 与 `docs/` smoke checklist。
19. M4 文档/脚本：README 改 LAN/mDNS 第一路径；新增 `scripts/setup-usb-tunnel.sh` 一键 USB 编排；companion-host 卡片可记住；应用内连接引导页与文案（第 4 批文案同批）。
20. T45 独立 PR/lane（不在本 PR 阻塞）：G3 owner token + WS 鉴权 + autoConfirm 收紧；M6 通道加密/TLS 与 TTL 对齐；M7 默认环回+限流/上限；M8 默认随机名；Mac `.app`/LaunchAgent 打包与去硬编码路径。建议在本 PR 合并后从同一 head 切 `security/owner-token-channel-crypto` 分支，与 KIT 方向备忘录的 `claude/agctx-bundle-v2` lane 并行（daemon 侧单一写入者协调）。

**合并判据（给编排脚本/owner）**：第 0 批 + 第 1 批完成且测试绿、G4 走方案 A 补证据或方案 B 加实验门并由 owner 明确接受、G3 最小集落地后，PR #1 可合并；第 2–4 批可作为同一 PR 的收尾提交或合并后紧随的清理 PR（建议第 2 批的 M1/M2/次14 尽量进本 PR，因为都是已核实的用户可见错误）；第 5 批的 T45/T46 按看板排期。

## 附：四份评审一致确认的强项（修复时不要回退）

- 收据与恢复：HMAC 收据 journal 白名单字段、不持久化 token/路径/sigil；Unix 24h 恢复与 `PruneRecovered`；原子碰撞安全保存、SHA-256 端到端校验；Go `-race` 与 CI 全绿。
- 安全控制：收件/摘录/收据/暂存目录 `0700`、文件 `0600`；文件名 sanitize；relay 路由 allowlist、重复头拒绝、Origin/Upgrade/trailer 拒绝与响应过滤；`SessionToken json:"-"`；`android:allowBackup="false"`；无导出 ContentProvider；`gazedrop://beam` deep link 只接受 `host=127.0.0.1` 与校验过的 peer ID/端口；眼动权限运行时 opt-in；agent dispatch opt-in 且离散 argv 无 shell；双端摘录密钥脱敏 + 服务端拒绝未脱敏摘要；零泄漏审计 193 文件 clean、GitGuardian 绿；`docs/PROTOCOL.md` 中的 X25519 私钥是公开 RFC 7748 测试向量；新依赖 `lucide-react` 来源与完整性可核。
- 产品与工程：中文默认双端落实；consent-first 流程（选/输→选设备→配对符号→确认→命名发送→接收 Save/Decline）完整；进度/错误/空状态文案质量高；175 文件 diff 中测试覆盖新生命周期（严格 JSON、relay、收据、几何、wire）；图标资产有测试与 CI；PR 媒体无真实 PII。
