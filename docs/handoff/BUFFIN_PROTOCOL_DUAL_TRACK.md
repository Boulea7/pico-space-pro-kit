# Buffin 协议 7 / 32 双轨兼容设计

- 日期：2026-12-04（CST）
- 作者：Claude 只读审计与设计（工作流 T12）
- 证据快照：2026-12-04 03:40–04:05 CST。Codex 正在同一批仓库上活跃提交，引用的 SHA 以本文记录为准；落地前用 `git log -1` 复核。
- 范围：只产出本文件。两个 Buffin 仓库全程只读，未改任何代码、未构建、未碰头显、未发 GitHub。
- 脱敏：本文不含任何令牌、密钥、真实姓名；本机回环地址 `127.0.0.1` 与端口属于配置事实，保留。

## 路径约定

| 标记 | 路径 | 角色 |
|---|---|---|
| `[main]` | `/Users/ln/buffin` | Buffin 主检出（git 主 worktree），分支 `feat/pico-space-pro-spatial-client`，HEAD `f4b38ee3a901a7f9ce1701a533643e04030380ca`，工作区干净。协议常量为 **7**。常驻 daemon 与桌面壳都从这棵树的构建产物运行。 |
| `[p32]` | `/Users/ln/Developer/Personal/buffin-pico-v32-20261203` | PR `buffin-ai/buffin#569` 的集成 worktree（`.git` 指向 `/Users/ln/buffin/.git/worktrees/buffin-pico-v32-20261203`），分支 `integrate/spacepro-pico-pr569`，HEAD `4dad1a83e1573f2dc3330d67d4d73a91e4ca3c24`，工作区干净。协议常量为 **32**。 |
| `[kit]` | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude` | 本文件所在的 kit 工作树。 |
| 仓外 | `~/Library/LaunchAgents/local.buffin.daemon.plist`、`~/.buffin/`、`/Users/ln/Applications/Buffin.app` | 常驻 daemon 的 LaunchAgent、数据目录、桌面壳。 |

PR #569 当前状态（`gh pr view 569 -R buffin-ai/buffin --json number,state,headRefName,headRefOid,updatedAt`，2026-12-04 03:58 CST 运行）：`state=OPEN`，`headRefName=feat/pico-space-pro-spatial-client`，`headRefOid=4dad1a83…`，`updatedAt=2026-12-03T19:58:54Z`。即 PR 分支名与 `[main]` 本地分支同名，但远端 PR 头已经是 p32 集成提交 `4dad1a83`；`[main]` 本地停在 p7 兼容尖点 `f4b38ee3`。PR 正文明确写了双轨现状：“The APK and daemon must use matching protocols. Use this PR's main source tree for protocol 32 or its protocol 7 compatibility source (`…/tree/f4b38ee3…`) for a Mac that still runs protocol 7.”

---

## 1. 结论先行

1. 故障是真实的、可复现的：常驻 Mac daemon 是 **protocol 7** 的构建（健康检查自报提交 `93ec8932…`，该提交 `packages/api/src/hello.ts:17` 就是 `PROTOCOL_VERSION = 7`）；PR #569 的 PICO APK 在**构建期**用 Gradle 硬校验 `hello.ts` 必须等于 32（`[p32] apps/pico-apk/app/build.gradle.kts:13`），在**运行期**用 Kotlin 严格比对 hello 的 `protocolVersion` 与 `wireVersion`（`[p32] apps/pico-apk/app/src/main/java/dev/buffin/spatial/e2ee/BuffinPairingClient.kt:227-231`）。p32 APK 连 p7 daemon 必然在握手阶段被拦。
2. 两轨的**加密线框没有变**：Kotlin 两轨 `BuffinWireCodec.kt:86` 都是 `WIRE_VERSION = 2`，p7 轨 TS 线框 `[main] packages/e2ee/src/node/wire.ts:21` 也是 `WIRE_VERSION = 2`。不兼容发生在 tRPC 业务契约层：hello DTO 字段、拒绝错误码、以及 7→32 之间约 18 个破坏性提交带来的过程/字段改名（含 DB 迁移 0025、0026）。
3. 现在团队的实际解法是**两套 APK + 两条源码轨**：p32 标准包 `e342cafedc4a…`（源码 `4dad1a83`，applicationId `dev.buffin.spatial`）和 p7 标准包 `1cdb849cebfa…`（源码 `f4b38ee3`，同 applicationId），另有可共存的 QA32 轨道 `dev.buffin.spatial.qa32`（包 `397e57dbb38a…`）。清单见第 8 节。这能解封，但把“该装哪个包、Mac 要不要升级”的判断留给了人。
4. 推荐路线（与 `MASTER_BACKLOG.md` T12 写的“推荐单轨+协商方案”一致）：**Mac 常驻栈单轨前进到 p32；客户端新增 min/max 范围协商和结构化“版本不匹配”降级卡片；p7 源码轨冻结为旧 Mac 的兼容 APK 轨道和回滚轨道。** 不建议现在做全量 7↔32 运行时翻译 shim——原因见第 6 节，关键事实是：**兼容 shim 只能长在新侧（p32 daemon）里，它救不了“p32 APK 连现网 p7 daemon”这个当前故障**；当前故障只能靠“升级 daemon 到 p32”或“换装 p7 APK”两条操作路径解决。
5. 协商协议的价值是让以后的版本 bump 不再产出看不懂的失败：新客户端能识别“旧 daemon（p7 四字段 hello）”、显示具体版本对和一键升级指引；p32 daemon 未来可以挂一个窄的 `p7-compat` profile，让升级后的 Mac 仍能服务旧 p7 APK。
6. 升级 daemon 必须把**同一套 p32 树的 daemon、桌面壳、CLI 一起换**，否则会制造新的混轨：现在 LaunchAgent daemon（PID 2675）、`/Users/ln/Applications/Buffin.app` 的 71 字节启动桩（`Contents/Resources/app/main.mjs` 直接 `import("file:///Users/ln/buffin/apps/desktop/out/main/index.js")`，Nov 19 p7 构建）、`~/.local/bin/buffin` → `~/.buffin/bin/buffin`（daemon 启动时重写的 shim，指向 `[main] apps/cli/dist/index.js`）是一套匹配的 p7 栈，且正在正常服务真实数据（`~/.buffin/buffin.db`，日志里 `project:3 task:3 sessionSummary:6`）。

---

## 2. 现状证据（都是本次实际运行的命令）

### 2.1 常驻 daemon 就是 p7

- `ps aux | grep buffin`：PID 2675 自 2026-11-21 起运行 `/Users/ln/.local/share/mise/installs/node/22.23.5/bin/node /Users/ln/buffin/apps/daemon/dist/index.js`；另有 `/Users/ln/Applications/Buffin.app/Contents/MacOS/Electron`（PID 786 等，同为 11-21 启动）。
- `curl -s -m 5 http://127.0.0.1:19514/health` 返回：
  `{"ok":true,"version":"0.0.0-dev","commit":"93ec89327086bacc0f8986f83a73ae4a96a61912","startedAt":"2026-11-21T14:03:05.777Z","uptimeSec":1057772}`
- `/Users/ln/.local/bin/buffin status --json` 返回同一提交：`{"ok":true,"version":"0.0.0-dev","commit":"93ec8932…","startedAt":"2026-11-21T14:03:05.777Z","uptimeSec":1058228,"relay":{"configured":false}}`。
- `git -C /Users/ln/buffin show 93ec8932…:packages/api/src/hello.ts | grep 'PROTOCOL_VERSION ='` → `17:export const PROTOCOL_VERSION = 7`。该提交是 `93ec8932 feat(api,daemon,cli)!: make callers authors at one entry the procedure declares (#450)`（2026-11-17）。
- 启动日志 `~/.buffin/logs/daemon-2026-11-21T14-03-05.385Z.log` 首行：`{"level":30,…,"pid":2675,"version":"0.0.0-dev","commit":"93ec8932…","schemaHead":"7ff67f7c…","home":"/Users/ln/.buffin","msg":"daemon starting"}`；日志持续到 2026-12-04 04:00 CST 仍在每几分钟输出 `coreModel snapshot served`，证明 p7 桌面客户端与 p7 daemon 此刻仍在正常同步。
- `lsof -nP -iTCP:19514 -sTCP:LISTEN`：只有 PID 2675；19524（checkout 隔离端口）无监听。
- `~/.buffin/config.json`：`{"version":1,"port":19514,"network":{"bindHost":"127.0.0.1"},…}`；`~/.buffin/daemon-endpoint` 内容 `{"version":1,"host":"127.0.0.1","port":19514}`；`~/.buffin/daemon-token`、`daemon-id` 存在（权限 600，未读取内容、未外泄）。

### 2.2 LaunchAgent 事实

`~/Library/LaunchAgents/local.buffin.daemon.plist`（已读全文，41 行）：

- `Label = local.buffin.daemon`；`RunAtLoad = true`。
- `ProgramArguments`：mise node 22.23.5 + `/Users/ln/buffin/apps/daemon/dist/index.js`。
- `WorkingDirectory = /Users/ln/buffin`。
- `KeepAlive = { SuccessfulExit = false }`：崩溃/非零退出会被拉起，干净退出（0）不重启。
- 环境变量：`BUFFIN_BIND_HOST=127.0.0.1`、`HOME=/Users/ln`、`NODE_ENV=production`、`PATH` 含 mise shims 与 homebrew。
- `StandardErrorPath = /Users/ln/.buffin/logs/launchd-stderr.log`（当前 0 字节），`StandardOutPath = /dev/null`，`Umask = 63`。
- `launchctl list | grep buffin` → `2675 0 local.buffin.daemon`。
- 在两个 Buffin 仓库内 grep `local.buffin.daemon`、`LaunchAgents`、`launchctl`（`scripts/`、`apps/daemon`、`apps/desktop/src/main`）**没有任何维护该 plist 的脚本**；kit 仓 `scripts/` 也没有写 LaunchAgent 的脚本。这个 plist 是仓外手工/代理创建的（文件时间 2026-11-24 23:45），升级流程必须自己管理它。

### 2.3 两轨常量与构建门

顺序化、带路径标签的核验（避免并行输出错位）：

```
$ grep -n 'export const PROTOCOL_VERSION' /Users/ln/buffin/packages/api/src/hello.ts
/Users/ln/buffin/packages/api/src/hello.ts:17:export const PROTOCOL_VERSION = 7
$ grep -n 'export const PROTOCOL_VERSION' /Users/ln/Developer/Personal/buffin-pico-v32-20261203/packages/api/src/hello.ts
…/buffin-pico-v32-20261203/packages/api/src/hello.ts:30:export const PROTOCOL_VERSION = 32
```

`[p32] apps/pico-apk/app/build.gradle.kts:9-13`：

```kotlin
// A native codec must be reviewed before a different daemon protocol can be advertised.
val protocolSource = repositoryRoot.file("packages/api/src/hello.ts").asFile.readText()
val daemonProtocol = Regex("""(?m)^export const PROTOCOL_VERSION = (\d+)$""")
    .find(protocolSource)?.groupValues?.get(1)?.toIntOrNull()
check(daemonProtocol == 32) { "Review the PICO codec for the current Buffin protocol before building." }
```

同文件 `:31-40`：`namespace = "dev.buffin.spatial"`、`applicationId = "dev.buffin.spatial"`、`minSdk/targetSdk = 35`、`buildConfigField("int", "DAEMON_PROTOCOL", daemonProtocol.toString())`、`abiFilters.add("arm64-v8a")`。`:125-145` 的 `syncSpatialWeb` 把 `apps/spatial/dist`（或 `src/main/assets-fallback/spatial-web`）打进 APK assets。

`[main] apps/pico-apk/app/src/main/java/dev/buffin/spatial/e2ee/BuffinPairingClient.kt:218` 则是硬编码 `const val PROTOCOL_VERSION = 7`（不读 BuildConfig）。

### 2.4 我做的一次活探针（只读握手）

在 `/tmp/buffin-probe/probe.mjs`（仓外临时脚本）用 Node 22 全局 WebSocket 连 `ws://127.0.0.1:19514/trpc?connectionParams=1`，按 Kotlin 客户端的帧序先发 `{method:"connectionParams",data:{credential:<读 ~/.buffin/daemon-token，不打印>,protocolVersion:"7"|"32"}}`，再发 `daemon.hello` 查询。两次都在鉴权阶段收到同一信封后关闭（close 1005）：

```json
{"id":null,"error":{"json":{"message":"Daemon credential required.","code":-32001,
 "data":{"code":"UNAUTHORIZED","httpStatus":401,"buffin":{"code":"auth.daemonRequired",
 "message":"Daemon credential required."}}}}}
```

这证明：(a) 19514 的 `/trpc` 就是 Buffin tRPC WS 端点且错误信封是 Buffin 形态；(b) 本机裸 `daemon-token` 不是 WS 连接凭证（本机连接走 challenge/proof，见 `[p32] packages/api/src/local-daemon/challenge.ts:196` 附近注释“Preserve the ordinary local proof across protocol versions”）；(c) 代码里鉴权先于版本闸（`[main] apps/daemon/src/trpc/ws.ts:92` 验凭证，`:108` 才 `assertCurrentConnectionProtocol`），所以未通过鉴权时触不到版本拒绝。协议闸行为以源码与既有 JVM 测试为准（第 9 节）。

---

## 3. 协议版本在哪里协商/强制（完整落点）

“协商”在当前代码里**不存在**：两轨的 `hello.ts` 头注释都写明 “Protocol compatibility is deliberately not negotiated: client and daemon must speak the exact same protocol version on every carrier.”（`[main] packages/api/src/hello.ts:1-2`；`[p32] packages/api/src/hello.ts:1-2`）。版本检查分布在以下位置，改协商必须覆盖全部载波。

### 3.1 常量与线上字段

- 常量：`[main] packages/api/src/hello.ts:17`（=7）；`[p32] packages/api/src/hello.ts:30`（=32）。
- HTTP 头名：两轨都是 `PROTOCOL_VERSION_HEADER = 'x-buffin-protocol-version'`（`[main] hello.ts:24`；`[p32] hello.ts:37`）。
- WS 载波：connectionParams 的 `protocolVersion`（字符串）；终端 WS 打开帧的 `protocolVersion`；HTTP blob/图片字节路由的请求头。

### 3.2 服务端三道载波共用一个闸

p7 轨（现网 daemon 实际运行的同源代码）：

- `[main] apps/daemon/src/protocol-gate.ts:12-16` `requireCurrentProtocol(raw)`：规范化正整数后 `!== PROTOCOL_VERSION` 就抛 `AppError({ code: BuffinErrorCode.validation.failed })`——**泛化校验失败，没有 `protocol.versionMismatch` 类型码**（在 `[main] packages/api/src` 与 `[main] apps/daemon/src` 全量 grep `versionMismatch` 为空）。
- `[main] apps/daemon/src/trpc/ws.ts:108` 在上下文工厂里调用；`:143-158` 把 AppError 转成 tRPC TRPCError；WS 挂载路径默认 `/trpc`（`:168` `const path = deps.path ?? '/trpc'`），`WebSocketServer({ noServer: true })`（`:172`）挂到 upgrade 分发器（`:256`）。
- `[main] apps/daemon/src/terminal/terminal-ws.ts:261` `checkOpenFrameProtocol(openFrame.protocolVersion)`；解析在 `:492-493`。
- `[main] apps/daemon/src/app.ts:3,42` 引入并使用 `PROTOCOL_VERSION_HEADER`。
- 注意：p7 的 `daemon.hello` 过程本身**不检查**客户端版本，只记录日志并回报自己的常量：`[main] apps/daemon/src/services/daemon-info.ts:72-81`（`logger.debug({…, protocolVersion: input.protocolVersion}, 'daemon.hello negotiated')`，返回 `{daemonId, daemonVersion, protocolVersion: PROTOCOL_VERSION, capabilities:[…]}`）。

p32 轨（PR 线，目标架构）：

- `[p32] apps/daemon/src/protocol-gate.ts:22-47` `createProtocolGate(daemon)`：畸形值 → `validation.failed`；版本不等 → `AppError({ code: BuffinErrorCode.protocol.versionMismatch, params })`，params 带 `daemonVersion`、`daemonProtocolVersion: PROTOCOL_VERSION`、`daemonCommit` 与 `supervisorOperands(daemon.supervisor)`（mode/platform/selfUpdate/reason/remediation）。
- 装配点 `[p32] apps/daemon/src/index.ts:1250` `const protocolGate = createProtocolGate({…})`，传入 `:1263`（app）、`:1283`（ws）、`:1446`（terminal 等）；消费点：`[p32] apps/daemon/src/app.ts:68,137`、`[p32] apps/daemon/src/trpc/ws.ts:47,143`、`[p32] apps/daemon/src/terminal/terminal-ws.ts:57,262`。
- hello 回报富 DTO：`[p32] apps/daemon/src/services/daemon-info.ts:155-167` 返回 `{daemonId, daemonVersion, daemonCommit, protocolVersion: PROTOCOL_VERSION, wireVersion: WIRE_VERSION, capabilities, daemonSupervisor: options.supervisor}`。
- 类型化错误目录：`[p32] packages/api/src/errors/catalog.ts:1381-1398`，文案模板 “The daemon runs Buffin {daemonVersion}, which speaks protocol {daemonProtocolVersion}, not the protocol this client speaks.”，参数 schema 含 `daemonProtocolVersion` 等。
- 跨版本契约目录 `[p32] packages/api/src/distribution/`（`feed.ts`、`records.ts`、`fields.ts`、`lifecycle.ts`、`upgrade.ts`、`forms.ts`、`contracts.test.ts` 等）；`[p32] docs/internals/distribution.md:7` 规定 “The contracts only grow”，`:21-29` 完整定义了 `protocol.versionMismatch` 信封、hello 里的 build/wire/supervisor、自更新能力在 macOS 上由 Buffin  App 承担（checkout daemon 不宣告 self-update）。

### 3.3 TS 客户端判定

- p7 轨：`[main] packages/client/src/negotiation.ts:433-436` `if (peer.protocolVersion !== PROTOCOL_VERSION) → new ProtocolInvariantError('protocol-version', \`expected protocol ${PROTOCOL_VERSION}, received ${peer.protocolVersion}\`, …)`；hello 请求帧在同文件 `:479` 一带发送 `protocolVersion: PROTOCOL_VERSION`；transport 连接参数 `[main] packages/client/src/trpc-transport.ts:331` `protocolVersion: String(PROTOCOL_VERSION)`（注释说明线上必须是字符串）。
- p32 轨：`[p32] packages/client/src/negotiation.ts:110-115` 定义致命原因联合类型（`protocol-version | identity | credential | handshake | not-built-in`）；`:122-131` `ProtocolPeer` 携带 `version/protocolVersion/commit/supervisor`；`:513-527` `validatePeer` 精确不等即致命并把 daemon 构建信息挂到 `peer`；hello 帧构造 `:563-576`（superjson 序列化 `{app, appVersion, protocolVersion: PROTOCOL_VERSION}`）；transport 发送点 `[p32] packages/client/src/trpc-transport.ts:437`。
- 终端流鉴权另有一道精确校验：`[main] packages/api/src/stream.ts:90-95`（p32 同构）`if (peerVersion !== PROTOCOL_VERSION) → {reason:'protocol-version', localVersion, peerVersion}`；测试 `packages/api/src/stream.test.ts:48-62`。
- 桌面端已有成熟的“哪侧旧、怎么修”模型：`[p32] apps/desktop/src/renderer/features/app-update/models/machine-incompatibility.ts:47-95`（`versionMismatch` 区分 protocol/wire；`machineIncompatibility` 按协议单调性与 `isRelease(peer.version)` 分出 `remote-older / remote-newer / development`），`:127-195` `incompatibilityPrompt` 产出标题、正文、可复制命令（`buffin update` 或 `buffin update --version <v>`）、是否更新本 App、是否需重连；UI 为 `apps/desktop/src/renderer/features/app-update/components/IncompatibleMachineCard.tsx` 与 `api/use-machine-incompatibility.ts`。

### 3.4 Kotlin APK 侧判定（PR #569）

- 构建期：Gradle 读 `hello.ts` 并 `check(==32)`（见 2.3），把值注入 `BuildConfig.DAEMON_PROTOCOL`。
- 握手帧：`[p32] …/e2ee/BuffinPairingClient.kt:176-188`：先发 connectionParams（`protocolVersion = PROTOCOL_VERSION.toString()`，`:178`），再发 `daemon.hello` 查询（数值 `protocolVersion = PROTOCOL_VERSION`，`:184`）。
- 运行期硬校验：`requireDaemonHello`（`:226-245`）：
  - `hello.opt("protocolVersion") != PROTOCOL_VERSION || hello.opt("wireVersion") != BuffinWireCodec.WIRE_VERSION` → `TunnelException(TunnelErrorCode.VERSION_MISMATCH, "The headset and daemon require matching protocol versions.")`（`:227-231`）；
  - 再校验 `daemonId`、`caller`、`deviceId`，不符抛 `CONTEXT_MISMATCH`（`:232-244`）。
- 错误信封映射：`parseTrpcError`（`:247-257`）识别 `data.buffin.code == "protocol.versionMismatch"` → `VERSION_MISMATCH`。
- 拓扑同步客户端走同一套：`[p32] …/e2ee/BuffinTopologySyncClient.kt:529`（connectionParams 字符串版本）、`:534-550`（校验 hello 协议/wire）、`:492`（遇到 `VERSION_MISMATCH/CONTEXT_MISMATCH` 跳出重连）。
- 线框版本：`[p32] …/e2ee/BuffinWireCodec.kt:29` `VERSION_MISMATCH("version-mismatch")`、`:86` `const val WIRE_VERSION = 2`、`:143` 握手首字节写版本、`:158` 版本不符返回 `ReadyVerdict.VersionMismatch(version)`。
- p7 APK 的对应实现宽松得多：`[main] apps/pico-apk/…/BuffinPairingClient.kt:218` 常量 7；`requireDaemonHello`（`:227-235`）只查 `daemonId` 和 `version?.toDouble() != 7.0` 的数值相等，不查 wireVersion/caller/deviceId；`parseTrpcError`（`:238-246`）防御性识别 `protocol.versionMismatch`，但 p7 daemon 根本不发这个码。
- 既有 JVM 测试已经把故障钉死：`[p32] apps/pico-apk/app/src/test/java/dev/buffin/spatial/BuffinLocalBridgeAndTopologyTest.kt:31-59` `nativeHelloChecksProtocolWireDaemonAndProvenDevice`：用正确 p32 hello 通过；把 `protocolVersion` 改成 **7**（`:54`）断言 `VERSION_MISMATCH`（`:55`）；再喂 `protocol.versionMismatch` 信封断言映射（`:56-58`）。PR 正文称 Android JVM 测试两轨各 27 例全过、spatial 单测 p7 92 / p32 93。

### 3.5 失败链路（p32 APK 对现网 p7 daemon）

按代码顺序，现场可能表现为两种入口，最终都到“版本不匹配”：

1. 配对/验证走 E2EE 隧道内的 tRPC 帧：Kotlin 先发 connectionParams 声明 `"32"`；p7 daemon 上下文工厂先验凭证（配对凭证 `pairing:<secret>` 或设备令牌 `device:<token>` 对该隧道有效），随后 `requireCurrentProtocol("32")` 失败，抛泛化 `validation.failed`（p7 没有类型化 versionMismatch）。Kotlin `awaitRpcResponse`（`BuffinPairingClient.kt:190-215`）收到 `id:null` 错误帧会走 `parseTrpcError`，因没有 `buffin.protocol.versionMismatch` 而映射成通用 `TunnelErrorCode.PROTOCOL`（消息含校验错误）。
2. 若 hello 交换先于/独立于该闸完成（不同载波时序），`requireDaemonHello` 读到 p7 daemon 回报的 `protocolVersion=7`、且 p7 hello 没有 `wireVersion` 字段，直接抛 `VERSION_MISMATCH`（`BuffinPairingClient.kt:227-231`）。
3. 上层状态机把 `errorCode == "protocol"` 等映射到 `ConnectionPhase.ERROR`（`[p32] …/state/SpatialSessionState.kt:566-571`）；但发给 WebView 的桥接快照把具体消息压成了固定串 `"Connection unavailable."`（`SpatialSessionState.kt:546`），原生状态栏才用 `errorMessage`（`:578-584`）。内嵌 spatial 工作台的 TS 分类器已把 `protocol-version` 与 `version-mismatch` 都映射到 i18n 键 `error.protocolMismatch`（`[p32] apps/spatial/src/model/use-connection.ts:63-64,78-79`），中文文案是 `apps/spatial/src/locales/zh-Hans/common.json:241`：“请将电脑端 Buffin 和头显应用更新到相互匹配的版本，然后重新连接。”——方向对，但没有版本号、没有具体动作、没有区分“Mac 太旧”还是“头显包太新”。

---

## 4. 两种线格式的差异矩阵

### 4.1 `daemon.hello` 响应 DTO

| 字段 | p7（`[main] hello.ts:39-45`） | p32（`[p32] hello.ts:66-105`） | 差异性质 |
|---|---|---|---|
| `daemonId` | 有，43 字符 base64url 正则 | 有，同 | 不变 |
| `daemonVersion` | `string 1..64` | `buildVersionSchema`（发布版本语义） | 收紧 |
| `daemonCommit` | 无 | 有（`commitSchema`，checkout 构建带 `-dirty`） | 新增（加性） |
| `protocolVersion` | 有，=7 | 有，=32 | 数值/语义版本 |
| `wireVersion` | 无 | 有（=`WIRE_VERSION`=2） | 新增（加性） |
| `capabilities` | `string[]` | `string[]`，且有具名常量如 `daemon.ping.v1`（`:40`）、`tasks.archive.refusesRunning.v1`（`:47`）、`ROUTE_ANNOUNCEMENT_CAPABILITY`、`STREAM_CAPABILITY` | 机制相同，能力集扩大 |
| `daemonSupervisor` | 无 | 有，`supervisorSummarySchema.nullable().default(null)`（mode/platform/selfUpdate…） | 新增（加性） |
| `caller` | 无 | 有（`callerSchema.nullable()`，连接解析出的人/会话） | 新增（加性，来自 #472） |
| `deviceId` | 无 | 有（`string \| null`，配对设备凭据解析结果） | 新增（加性） |

注意一个落地陷阱：p32 的 `daemonHelloDtoSchema = daemonIdentitySchema.extend(connectionIdentitySchema.shape)`（`[p32] hello.ts:105`）中 `daemonCommit`、`wireVersion` 是**必填**。p32 客户端若用这个 schema 直接解析 p7 daemon 的四字段 hello，会 zod 校验失败，被 `negotiation.ts` 归到 `handshake`（malformed）而不是“旧 daemon”。协商改造必须为旧形状加一个宽松的 legacy schema 并走分类（第 5 节）。

### 4.2 拒绝信封

| 项 | p7 daemon | p32 daemon |
|---|---|---|
| 版本不符错误码 | `validation.failed`（`[main] protocol-gate.ts:14`），tRPC 层为普通校验错误 | `buffin` 码 `protocol.versionMismatch`（`[p32] protocol-gate.ts:35`；目录 `errors/catalog.ts:1385`） |
| 拒绝参数 | 无版本操作数 | `daemonVersion/daemonProtocolVersion/daemonCommit/daemonMode/daemonPlatform/daemonSelfUpdate/daemonSelfUpdateReason/daemonSelfUpdateRemediation` |
| 客户端能否判断谁旧、怎么修 | 不能（只有泛化失败） | 能（`machine-incompatibility.ts` 整套模型） |
| Kotlin 映射 | 只能落到通用 `PROTOCOL` | 精确映射 `VERSION_MISMATCH`（`BuffinPairingClient.kt:252-254`） |

### 4.3 业务契约 7→32 改了什么（按提交核验）

用 `git show <sha>:packages/api/src/hello.ts` 逐个提取常量值，得到的里程碑（命令与输出见本次会话；日期为提交日）：

| 协议 | 日期 | 提交 | 破坏性主题（提交标题节选） |
|---|---|---|---|
| 7 | 2026-11-17 | `93ec8932` (#450) | make callers authors at one entry the procedure declares（**现网 daemon 构建**） |
| 12 | 2026-11-19 | `833fb13f` (#448) | 按整轮分页会话历史、空闲 agent 进程回收 |
| 13 | 2026-11-22 | `7ae51cb3` (#461) | 任务 worktree 部分检出预设 |
| 14 | 2026-11-22 | `b2b059ce` (#472) | 连接打开时解析 caller、记录行为来自哪台设备 |
| 15 | 2026-11-23 | `aa203502` (#417) | 发布分发、App 自动更新、远程 daemon 升级 |
| 16 | 2026-11-23 | `fd95031c` (#478) | 置顶重要文件夹 |
| 16 | 2026-11-23 | `a3485220` (#420) | 连接延迟显示（非破坏，未 bump） |
| 17 | 2026-11-23 | `13e7f05e` (#480) | 会话线程改成行/卡片/分隔线，统一术语 |
| 17 | 2026-11-27 | `06a10df0` (#506) | 项目/看板/任务文案重做、归档空闲任务 |
| 18 | 2026-11-27 | `55a218b0` (#489) | skills 作为一个 Buffin 库链接进每个 agent |
| 19 | 2026-11-28 | `3dc184c4` (#431) | agent 启动失败类型化、存储 ACP 握手 |
| 20 | 2026-11-29 | `fd129fde` (#508) | workflow 运行进度、回答大纲、按模型用量 |
| 21 | 2026-11-29 | `f73f5acc` (#517) | 权限层级/后台工作/检出目录/仓库链接/任务恢复/配对/shell 范围/空间/模板**大改名**，DB 迁移 0025 |
| 22 | 2026-11-30 | `ae38b19b` (#524) | `provider` 改名 `agent runtime`、agent 行为与原生 id 改名，DB 迁移 0026 |
| 23 | 2026-11-30 | `198216a1` (#539) | 任务置顶、本人最后一条发送进入复制模型 |
| 24 | 2026-11-30 | `408e31b4` (#535) | 工作目录/任务空间/项目空间提供物对齐 |
| 30 | 2026-11-30 | `9f41a4d5` (#538) | 设备组、跨设备会话回复（集成历史中同天 squash/merge 使 25–29 的跳号落在该提交树） |
| 31 | 2026-12-02 | `e6d34273` (#548) | 图片 chip 决定 prompt 是否带图、移除 detached 图片标记 |
| 32 | 2026-12-02 | `189909c7` (#556) | 在共享契约上承载 agent runtime 调用、审批与会话读数 |
| 32 | 2026-12-04 | `4dad1a83` | PR #569 集成头（Codex 反复把 p7 空间分支 merge 进来并保留 p7 控件行为） |
| 7 | 2026-12-04 | `f4b38ee3` | p7 兼容尖点（PR 正文链接的 protocol 7 source） |

含义：7→32 不是“加了几个字段”，而是过程路径、输入输出、术语、数据库 schema、caller/device 语义都变了。这是否定“一个数字协商 + 通用翻译”的主要依据。

### 4.4 不变的部分

- E2EE 二进制线框 `WIRE_VERSION=2`（两轨 Kotlin `BuffinWireCodec.kt:86`；p7 TS `packages/e2ee/src/node/wire.ts:21`），TLS1.3 + 固定套件/ALPN（`BuffinE2eeTunnel.kt:476-479,952`）与 `buffin-tunnel/1/trpc` 子协议不变。
- 隧道内仍是 tRPC 风格 JSON 帧（`{id,method:"query|mutation",params:{path,input:{json}}}` 与 `{id,result:{data:{json}}}` / `{id:null,error}`），superjson 包装不变。
- 配对骨架不变：`buffin://` offer（serverId、daemon 证书 PEM、路由、pairingSecret）→ 竞速拨号 → connectionParams + `daemon.hello` → `pairing.claim` 换设备令牌 → Android Keystore 持久化（`BuffinPairingClient.kt:92-162`）。
- 单 daemon 事实不变：`127.0.0.1:19514` + `~/.buffin` 锁与 SQLite（仓库 `AGENTS.md` “One daemon per machine”）。

---

## 5. 目标设计：min/max 能力协商 + 结构化降级

### 5.1 版本模型（加性，不推翻精确常量）

保留 `PROTOCOL_VERSION` 作为本构建的**原生精确业务版本**（p32 线仍为 32）。新增两个常量与一个范围类型（建议放在 `[p32] packages/api/src/hello.ts` 或新文件 `packages/api/src/protocol-compatibility.ts`）：

```ts
/** 本构建原生说的协议版本（现有常量，语义不变）。 */
export const PROTOCOL_VERSION = 32
/** 本构建仍能通过兼容 profile 服务的最旧协议；没有 profile 时等于 PROTOCOL_VERSION。 */
export const PROTOCOL_MIN_VERSION = 32
/** 协商用能力令牌；hello.capabilities 与 connectionParams 都可携带。 */
export const PROTOCOL_NEGOTIATION_CAPABILITY = 'protocol.negotiation.v1'
export const PROTOCOL_P7_PROFILE_CAPABILITY = 'protocol.profile.p7.v1' // Phase 2 才宣告
export type ProtocolRange = { min: number; max: number } // 规范正整数，min<=max
```

规则：

- 旧客户端只发标量 `protocolVersion`（p7 APK、p7 桌面、当前 p32 APK）：服务端把它解释为单点范围 `{min: v, max: v}`——这是向后兼容的关键，不需要旧包改任何东西就能被新 daemon 正确分类。
- 新客户端发 `protocolRange: {min,max}`（`max` 等于本客户端 `PROTOCOL_VERSION`；内置 p7 profile 的统一 APK 可发 `{min:7,max:32}`），并可在 hello input 里带 `capabilities: string[]`（客户端能力，加性可选字段）。
- daemon hello 新增可选字段：`protocolRange: {min: PROTOCOL_MIN_VERSION, max: PROTOCOL_VERSION}`、`negotiatedProtocol: number`、`protocolProfile: string | null`（`'native.v32'` / `'p7-compat.v1'` / null）。这些字段全部可选，保证旧客户端忽略未知字段（zod 默认 strip）。
- `capabilities` 数组新增 `protocol.negotiation.v1`；只有真正编译并启用 p7 映射时才宣告 `protocol.profile.p7.v1`。

### 5.2 协商算法（纯函数，TS 与 Kotlin 各实现一份，规则相同、各带单测）

```
negotiate(client: { scalar: number; range?: ProtocolRange; caps?: string[] },
          daemon: { native: number; min: number; max: number; profiles: string[] }):
  clientRange = client.range ?? { min: client.scalar, max: client.scalar }
  lo = max(clientRange.min, daemon.min)
  hi = min(clientRange.max, daemon.max)
  if lo > hi:
      return { ok:false, kind:'no-common-range',
               client: clientRange, daemon: {min:daemon.min,max:daemon.max,native:daemon.native} }
  chosen = hi                       // 优先选最高公共版本：能原生就不翻译
  if chosen === daemon.native:
      return { ok:true, protocol: chosen, profile:'native.v'+chosen }
  profile = pickProfile(chosen, daemon.profiles, client.caps)
  if profile === null:
      return { ok:false, kind:'profile-unavailable', wanted: chosen, … }
  return { ok:true, protocol: chosen, profile }
```

对当前三种现实组合的判定：

| 客户端 | daemon | 结果 |
|---|---|---|
| p7 APK（标量 7） | 现网 p7（native 7） | 精确命中，原生（今天可用） |
| p32 APK（标量 32） | 现网 p7（native/min/max=7） | `no-common-range` → 结构化“Mac 过旧”卡片（当前故障的新表达） |
| p32 APK（标量 32） | 升级后 p32（32..32） | 原生 32（解封） |
| 未来统一 APK（range 7..32） | 升级后 p32（32..32，无 p7 profile） | 选 32 原生 |
| p7 APK（标量 7） | 升级后 p32（32..32，挂 p7 profile） | `no-common-range`（因为 daemon MIN=32）；若把 daemon `PROTOCOL_MIN_VERSION` 设为 7 且宣告 p7 profile，则选 7 + `p7-compat.v1` |

最后一行说明 Phase 2 shim 的开关方式：daemon 声明 `min=7` 且具备 profile 时才会走翻译；默认 `MIN=32`，行为与今天的精确闸一致，只是错误更可读。

### 5.3 服务端闸改造（一个 gate、三载波复用的现有架构正好承接）

把 `[p32] apps/daemon/src/protocol-gate.ts` 的 `ProtocolGate = (declared) => void` 升级为返回 `ProtocolGateVerdict`（或抛带结构化参数的 `AppError`）：

- 入参从单个标量扩展为 `{ protocolVersion?: string|number; protocolRange?: unknown }`；`parseProtocolVersion` 的规范正整数校验保留（`/^[1-9]\d*$/`，`:41-47`），range 用 zod schema 校验，畸形仍归 `validation.failed`。
- 协商失败时抛 `protocol.versionMismatch`，在现有操作数上**加性**追加标量参数：`clientProtocolVersion`、`clientMinProtocolVersion`、`clientMaxProtocolVersion`、`daemonMinProtocolVersion`、`daemonMaxProtocolVersion`、`mismatchKind`（`no-common-range` / `profile-unavailable` / `exact-required` / `legacy-daemon`）。错误参数都是标量，符合 `docs/internals/distribution.md:23` “An error's operands are scalars” 的契约。
- 协商成功且选了非原生 profile 时，把 `{protocol, profile}` 放进连接上下文（`trpc/ws.ts` 的 Ctx），后续 tRPC 过程经 profile 适配层（第 7 节）；终端打开帧与 HTTP 头载波走同一 verdict（`terminal-ws.ts:262`、`app.ts` 的 header 闸）。
- hello 过程（`daemon-info.ts:155-167`）改为回报协商范围与本连接结果；注意 hello 是在 connectionParams 闸之后调用，连接级 verdict 可从上下文取。

### 5.4 客户端分类器（TS 共享 + Kotlin 镜像）

- 新增 `[p32] packages/api/src/protocol-compatibility.ts`（纯函数、无 IO、可被 `@buffin/client`、desktop、spatial 共用）：`parseHelloCompatibility(hello)`、`classifyProtocolMismatch(info)`，输出与桌面 `machine-incompatibility.ts` 同构的判别：`legacy-daemon-p7`（hello 是四字段旧形状或 `protocolVersion<客户端 min` 且无 range 字段）、`daemon-older`（daemon 协议 < 客户端原生）、`daemon-newer`（daemon 协议 > 客户端）、`development-checkout`（`daemonVersion` 非 release，复用 `isRelease` 规则）、`profile-unavailable`。
- `[p32] packages/client/src/negotiation.ts`：hello 响应先按富 schema `safeParse`，失败再按 `legacyDaemonHelloSchema`（p7 四字段）解析；命中旧形状时构造 `ProtocolInvariantError('protocol-version', …, {peer:{version:daemonVersion, protocolVersion:7, commit:null, supervisor:null}, legacy:true})`，而不是 `handshake`。`ProtocolPeer`（`:122-131`）加可选 ranges。
- Kotlin 新增 `apps/pico-apk/.../e2ee/BuffinProtocolNegotiation.kt`：镜像 range 交集与分类规则，产出 `ProtocolMismatchInfo(clientProtocol, clientRange, daemonProtocol, daemonRange, daemonVersion, daemonCommit, supervisorRemediation, kind)`；`BuffinPairingClient.requireDaemonHello`（`:226-245`）与 `parseTrpcError`（`:247-257`）改为填充该对象而不是只抛一个字符串异常。规则必须与 TS 单测用同一组黄金向量（第 9 节）。

### 5.5 与现有桌面补救模型的关系

不重造轮子：把 `[p32] apps/desktop/.../machine-incompatibility.ts:67-195` 的“哪侧旧 + remedy + 命令 + 是否重连”决策下沉到 `@buffin/api` 的纯分类器，desktop 继续用它的 i18n 键与 `IncompatibleMachineCard`；spatial 与 Kotlin 用同一分类结果渲染自己的卡片。`daemonRemedy`（`apps/desktop/src/renderer/features/app-update/models/daemon-remedy.ts`）的四档（`self-update / update-app / restart-manually / unknown`）直接复用 `daemonSupervisor` 操作数；对本机这个手写 LaunchAgent + checkout daemon，supervisor 摘要应是“checkout/foreground，不支持自更新，remediation=用升级脚本重建并重启 LaunchAgent”（依据 `distribution.md:29`：checkout daemon 不命名下载站，不宣告 self-update；`:143` mode 由 `buffin serve --mode` 决定，直接跑 `dist/index.js` 无 mode 记录为 `foreground`）。

---

## 6. 兼容 shim 的取舍

**不建议现在做全量 7↔32 翻译层。** 理由：

1. 版本跨度是 25 个整数、18 个触碰 `hello.ts` 的破坏性提交，含两次 SQLite 迁移（0025 术语、0026 agent runtime 改名）和 caller/device 身份语义重写（#472）。过程路径与字段改名是“ outright change, with no aliases for the old ones”（`[p32] AGENTS.md` Engineering posture），全量 shim 等于在新 router 前维护一整套旧契约映射和事件/fold 映射。
2. 仓库明确的长期规则是：跨版本只读契约集中在 `packages/api/src/distribution/` 且“只增不删不改”；业务接口不留旧别名。把 p7 业务面做成常驻适配层与该规则的张力需要维护者显式决策（AGENTS.md 也要求“当规则与改动冲突时说出来，让维护者决定”）。
3. shim 救不了当前故障：翻译层只能存在于 p32 daemon 内；现网 p7 daemon 不可能被远程“加 shim”。当前 blocker 的最短路径是升级 Mac daemon（第 7 节）或换 p7 APK（第 8 节矩阵），两者都已被 PR 正文和 QA 证据验证过。
4. 双 APK 轨道已经覆盖“Mac 暂时不能升级”的人群：p7 标准包 `1cdb849cebfa` 就是为 `f4b38ee3` 兼容源构建的，PR 正文记录两套 daemon 各自完成建项目/任务/会话、Codex CLI 真实启动（9.17s/9.16s）、p7 空间 92 测试与 Android 27 测试。

**建议的 Phase 2 窄 shim（仅在升级后仍要保留旧 p7 日用包时才做）：**

- 范围只覆盖 PICO/spatial 实际调用面：`pairing.claim`、`daemon.hello`、项目/任务/仓库列表与选择、会话历史分页与折叠、发消息、审批应答、session settings（model/effort）、终端 open/帧/resize、拓扑/git 读数、diff 读取。以 Kotlin 调用点（`BuffinPairingClient.kt`、`BuffinTopologySyncClient.kt`、`BuffinPicoHostBridge.kt`、`SpatialDocumentHost.kt`）和 `apps/spatial/src` 的 tRPC 调用为清单，逐个建映射。
- 形态：daemon 内 `apps/daemon/src/protocol-profile/` 下的 `p7-compat` profile，在协商选中 `p7-compat.v1` 后接管该连接的请求解码/响应编码；复用 `@buffin/api` 的 zod schema 做边界，映射函数纯函数化并配黄金帧测试（用 `f4b38ee3` p7 daemon 与 p7 APK 录制的真实帧脱敏后作 fixture）。
- 开关：配置/能力双控（`BUFFIN_PROTOCOL_P7_PROFILE=1` 或设置项），默认关；宣告 `protocol.profile.p7.v1` 才会被协商选中；提供 kill switch 与日志。
- Gradle 门同步演进：`build.gradle.kts:13` 的 `check(daemonProtocol == 32)` 改为读取 `PROTOCOL_MIN_VERSION/MAX` 并断言“本 APK 内置的 codec/profile 范围与之一致”，注释里“native codec must be reviewed”的意图保留为一个显式的轨道一致性检查脚本（第 9 节 `check-protocol-track.mjs`）。

---

## 7. 优雅降级 UI（本次设计的主力交付）

### 7.1 要改的用户链路

- 原生配对入口：`apps/pico-apk/.../platform/LaunchActivity.kt` 挂载 `Main.kt:29` 的 `BuffinMainCockpit(state = sessionState)`；配对链接导入/暂存逻辑在 `platform/StagedPairing.kt`（结果写 `paired/failed` 缓存，`:39`）。配对 `claim()` 抛 `VERSION_MISMATCH` 时目前只有异常消息，没有面向用户的版本卡片。
- 主界面连接状态：`state/SpatialSessionState.kt` 持有 `connectionState`（phase/enrolled/errorCode/errorMessage），`onTopologyConnectionChanged`（`:557-584`）把 `protocol/context-mismatch/pin-mismatch` 归到 `ConnectionPhase.ERROR`；`publishConnectionSnapshot`（`:540-548`）通过 `EVENT_CONNECTION` 广播给 WebView，但错误文案被压成 “Connection unavailable.”。
- WebView 工作台：`ui/BuffinSpatialWebView.kt` + `bridge/BuffinPicoHostBridge.kt` 把事件送进 `apps/spatial`；`apps/spatial/src/model/use-connection.ts` 做错误码→i18n 键分类；连接设置面板是 `apps/spatial/src/components/ConnectionSheet.tsx`（props 含 `connection: DaemonConnectionController`，已有电脑名、传输方式 `transportLabel`、重连/配对入口），未连接主卡片是 `components/EmptyConnectCard.tsx`，配对链接输入是 `PairingLinkField.tsx`。

### 7.2 新卡片 `ProtocolUpgradeCard`（spatial React）

新增 `apps/spatial/src/components/ProtocolUpgradeCard.tsx`（+ 同目录测试 `ProtocolUpgradeCard.test.tsx`），在 `ConnectionSheet.tsx` 与 `EmptyConnectCard.tsx` 中当 `connection.protocolMismatch` 非空时渲染（替代现在的一行泛化文案）。卡片内容由第 5.4 的分类器驱动，信息架构：

1. 标题：直说哪侧旧。例（zh-Hans）：“Mac 上的 Buffin 守护进程是协议 7，头显应用是协议 32，两者不能直接连接。”
2. 事实行：头显协议 `{client}`；Mac 守护进程协议 `{daemon}`（有版本/commit 时显示 `daemonVersion` + 短 commit）；线框版本相同（2）时可加一句“加密通道正常，只是业务版本不一致”。
3. 主动作（Mac 过旧，本机手写 LaunchAgent 场景）：
   - 主按钮“在 Mac 上升级守护进程”：展开/复制一条可在 Mac 终端执行的升级命令（第 8 节脚本），并提示“升级会自动迁移数据库，不需要重新配对”；按钮状态可接 `BuffinPicoHostBridge` 的本机桥（头显与 Mac 同网时由 Mac 侧 kit/脚本执行；本期先做复制命令 + 二维码/链接，不做远程执行）。
   - 次按钮“我已升级，重新连接”：调用现有 `connection` 重连（协商每次 socket epoch 重跑，`negotiation.ts` 的 `onEpoch` 模型已支持）。
4. 备选路径（Mac 暂时不能升级）：“改用协议 7 的头显包”：显示轨道名与 SHA 前缀（如 `Buffin-PICO-v7-standard-1cdb849cebfa.apk`）和安装方式（`adb install -r` 或 kit 的 sideload），并说明它与现网 p7 daemon 匹配；若设备上装的是 `dev.buffin.spatial.qa32`（不同 applicationId），说明两包可共存。
5. 若分类为 `daemon-newer`（Mac 比头显新）：主动作变为“更新头显应用到同一发布轨道”，复用桌面 `remote-newer` 的 `updatesApp` 语义。
6. 所有文案进 `apps/spatial/src/locales/zh-Hans/common.json` 与 `en/common.json`（spatial 目前只有 `en`、`zh-Hans` 两个 locale 目录，已核验），新增键建议前缀 `connection.protocolMismatch.*`，保留现有 `error.protocolMismatch`（`:241`）作为兜底。文案遵循仓库 `docs/internals/interface-copy.md` 的术语规则；本设计文档在 kit 仓，不受 Buffin 仓 CJK 门禁约束，但落地到 Buffin 仓时中文只能进 locale JSON。

### 7.3 Kotlin 原生侧

- `SpatialSessionState.kt` 的桥接 JSON 增加结构化字段（保持旧字段不删，加性）：`errorKind:"protocol-mismatch"`、`clientProtocol`、`daemonProtocol`、`daemonVersion`、`daemonCommit`、`remediation`（`upgrade-daemon | install-p7-apk | update-headset | unknown`）。WebView 旧版读到未知字段忽略；新版 spatial 用新字段。
- 原生配对页（`StagedPairing.kt`/`LaunchActivity.kt` 所在的 Compose 层）在 `claim` 失败且 `error.code == VERSION_MISMATCH` 时显示一个原生对话框/卡片（PICO 原生窗口不依赖 WebView 也能看到），文案与 spatial 卡片同源（Kotlin 字符串资源或直接中英按系统语言；APK 已有 `--lang=zh-CN` 的桌面参数先例，Android 侧按 `Locale`）。
- `BuffinConnectionManager.kt` 目前把连接状态收敛到 `PoolStatus`/`StateFlow`（`:80-81`），把 `ProtocolMismatchInfo` 放进连接状态数据类，供 `BuffinTopologyVolume.kt`（已 collect `connectionState`）与原生 UI 使用。

---

## 8. Mac daemon 升级路径（LaunchAgent，一键脚本设计 + 手工 runbook）

### 8.1 推荐拓扑：独立 p32 构建树，不碰 Codex 正在用的主检出

`[main] /Users/ln/buffin` 是 Codex 活跃编辑的主 worktree（本次审计期间其分支与 PR 头都在被推进），**不要**在里面切分支或重建。升级用一个新的稳定构建目录（二选一）：

- 直接用已装好依赖的 p32 worktree：`/Users/ln/Developer/Personal/buffin-pico-v32-20261203`（`node_modules` 时间 2026-12-04 03:20，Codex 已 `bun install`），在其中 `bun run build`（产出 `apps/daemon/dist`、`apps/desktop/out`、`apps/cli/dist`）；或
- 更干净：`git -C /Users/ln/buffin worktree add /Users/ln/Developer/Personal/buffin-daemon-p32-20261204 4dad1a83e1573f2dc3330d67d4d73a91e4ca3c24`，然后 `bun install && bun run build`。

升级脚本建议落在 Buffin 仓 `scripts/ops/upgrade-local-daemon-mac.sh`（新增；仓内现有 `scripts/` 都是 invariant/CI 脚本，ops 子目录与命名需按 `scripts/` 约定评审）。脚本规格（每一步都要可中止、可回滚；遵守本机规则：备份在前、不用 `rm -rf`、写 LaunchAgent/重启服务需本人授权——本设计只给脚本，本次未执行任何变更）：

```sh
#!/bin/sh
# 用法: upgrade-local-daemon-mac.sh <p32-tree> [--apply]
# 默认 dry-run，只打印将执行的动作；--apply 才真正改系统。
set -eu
LABEL=local.buffin.daemon
PLIST="$HOME/Library/LaunchAgents/$LABEL.plist"
TS=$(date +%Y%m%d-%H%M%S)
BACKUP="$HOME/Buffin-backups/$TS"
P32_TREE=${1:?need p32 checkout path}
UID_NUM=$(id -u)

# 1. 预检与取证（只读）
launchctl print "gui/$UID_NUM/$LABEL" >/dev/null
curl -fsS http://127.0.0.1:19514/health            # 记录旧 commit/protocol
grep -H 'export const PROTOCOL_VERSION' "$P32_TREE/packages/api/src/hello.ts"  # 必须 = 32
test -f "$P32_TREE/apps/daemon/dist/index.js"      # 先 bun run build

# 2. 备份（停服前用 ditto 保留权限；~/.buffin 是 700）
mkdir -p "$BACKUP"
cp -p "$PLIST" "$BACKUP/"
ditto "$HOME/.buffin" "$BACKUP/buffin-home"        # DB、daemon-id、证书、token、日志

# 3. 停旧 daemon（KeepAlive SuccessfulExit=false，干净退出不会被拉起）
launchctl bootout "gui/$UID_NUM/$LABEL" || launchctl unload "$PLIST"

# 4. 改 plist 指向新树（用 PlistBuddy 改 ProgramArguments 第 2 项与 WorkingDirectory）
/usr/libexec/PlistBuddy -c "Set :ProgramArguments:1 $P32_TREE/apps/daemon/dist/index.js" "$PLIST"
/usr/libexec/PlistBuddy -c "Set :WorkingDirectory $P32_TREE" "$PLIST"
cp -p "$PLIST" "$HOME/Library/LaunchAgents/$LABEL.plist.new" && mv "$HOME/Library/LaunchAgents/$LABEL.plist.new" "$PLIST"

# 5. 启动；p32 daemon 打开 ~/.buffin 时自动跑 DB 迁移（0025/0026 及之后）
launchctl bootstrap "gui/$UID_NUM" "$PLIST" || launchctl load -w "$PLIST"

# 6. 验证（见 8.3）
# 7. 失败回滚：bootout → 恢复 $BACKUP/$LABEL.plist → 恢复 $BACKUP/buffin-home → bootstrap 旧 plist
```

要点与依据：

- **数据与配对不丢**：升级沿用默认 `HOME=/Users/ln` 与默认 home `~/.buffin`（plist 未设 `BUFFIN_HOME`），p32 daemon 启动时对 `~/.buffin/buffin.db` 跑增量迁移；仓库 AGENTS.md 要求迁移带旧数据测试且“Never ask a person to delete data or pair again”。`~/.buffin/daemon-id` 与配对证书/设备记录留在原 home，头显 APK vault 里 pin 的 `daemonId`/SPKI 不变，已登记设备应无需重新配对。
- **迁移哈希校验**：daemon 会校验已应用迁移哈希，历史不一致会拒绝启动（AGENTS.md Storage 段）；所以第 2 步的整目录备份是回滚前提。
- **重启会打断什么**：`[p32] docs/internals/distribution.md:149` “What a restart interrupts”——活动 agent 会话子进程、终端、WS 订阅会断；选无活跃任务的窗口，升级后桌面/头显自动重连（negotiation 每 socket epoch 重跑）。
- **桌面与 CLI 必须同轨**：
  - 桌面壳桩 `/Users/ln/Applications/Buffin.app/Contents/Resources/app/main.mjs`（71 字节）当前硬指向 `[main] apps/desktop/out/main/index.js`。升级后把该桩改为指向 `$P32_TREE/apps/desktop/out/main/index.js`（先备份 71 字节文件），再退出并重新打开 Buffin.app（PID 786 进程树）。否则 p7 桌面连 p32 daemon 会触发它自己的 protocol-version 致命卡（p7 客户端 `negotiation.ts:433` 精确判定）。
  - CLI shim `~/.local/bin/buffin` → `~/.buffin/bin/buffin` 是“daemon 启动时写入、与该 daemon 配对的 CLI”的 shell 脚本（已读内容，204 字节，exec `[main] apps/cli/dist/index.js`）。p32 daemon 启动后应重写该 shim 指向 p32 树的 `apps/cli/dist/index.js`；若没有，手动把 shim 里的路径换掉或直接用 `node $P32_TREE/apps/cli/dist/index.js status --json` 验证。
- **日志与验收**：新日志在 `~/.buffin/logs/daemon-<新启动时间>.log`，首行 `commit` 应为 `4dad1a83…`（checkout 构建戳），确认 `database opened` 与迁移成功、无 hash 拒绝；`curl /health` 的 commit 更新；`launchctl list | grep buffin` PID 换新且退出码 0。

### 8.2 产品化路径（中期）

手写 LaunchAgent + checkout dist 不是产品支持的更新策略：`distribution.md:29` 明确 checkout daemon 不命名下载站、不宣告 self-update，macOS 上的 daemon 由 Buffin 桌面 App 安装与更新（`distribution.md:225` “The desktop app's daemon”、`:279` “A daemon updating itself”），Squirrel.Mac 负责 App 更新（`:313`）。PR #569 合并、p32 进入发布通道后，推荐把这台 Mac 切到签名发布版 Buffin.app（它会安装并托管同 home 的 daemon），退役 `local.buffin.daemon` 这个手工 plist（用 `launchctl bootout` 后删除 plist 需本人授权）。脚本第 8.1 节是“今天就要让 p32 APK 连上”的最短路径。

### 8.3 升级后的端到端验收（对应 T10/T12）

1. `buffin status --json`（或新 CLI 路径）commit = p32 头；`curl /health` 同上。
2. 用第 5 节的协商探针或产品客户端确认 hello 回报 `protocolVersion:32, wireVersion:2`。
3. 头显上用 p32 包（标准 `e342cafedc4a` 或已装的 PR 包）走“选工程→建/开任务→启动一个 runtime→发一条消息→收到回执/审批”，至少一个真实 runtime（Codex/Claude Code）；PR 正文已在双协议上做过 9.17s/9.16s 的真实 Codex 启动对照。
4. 桌面 Buffin.app 重启后 coreModel 快照恢复（日志重新出现 `coreModel snapshot served`）。
5. 回滚演练一次：用备份恢复 plist + `~/.buffin`，确认 p7 daemon 与 p7 桌面、p7 APK 恢复（若 p32 已前向迁移 DB，回滚 daemon 必须同时回滚 DB 备份）。

---

## 9. 测试计划

按 Buffin 仓的测试分层（根 `AGENTS.md` Daily commands / Verification）设计；本次只读未运行仓内测试（避免在只读仓构建/写缓存）。落地时由实现者在自己的分支跑并按 AGENTS.md 报告命令与结果。

### 9.1 `@buffin/api` 纯契约（Vitest，秒级）

- 新增 `packages/api/src/protocol-compatibility.test.ts`：range 交集黄金向量（单点旧标量、`[7,32]` 对 `[7,7]`、`[7,32]` 对 `[32,32]`、空交集、畸形/0/小数/字符串、`min>max`）；分类器对 p7 四字段 hello、p32 富 hello、带 supervisor 的 checkout/release 的判别；与 `machine-incompatibility.ts` 现有用例（`apps/desktop/.../machine-incompatibility.test.ts`）共用同一组期望。
- 扩展 `packages/api/src/hello.test.ts`：新字段可选、旧 p7 DTO 能被 legacy schema 解析、富 schema 对缺 `daemonCommit/wireVersion` 的旧形状 safeParse 失败（锁定第 4.1 的陷阱）。
- 扩展 `packages/api/src/distribution/contracts.test.ts`（现有 `:109-128` 已用 `daemonProtocolVersion:5` 测 versionMismatch 参数解析）：新增 range 操作数的 parse/序列化与“缺省可读 null”。
- `packages/api/src/stream.test.ts:48-82` 现有精确拒绝用例保留；新增 range 协商通过时不拒绝的用例。

### 9.2 daemon 集成（真实 SQLite + tRPC caller harness，仓库标准）

- `apps/daemon` 协议闸表驱动测试：同一 gate 对 WS connectionParams、terminal open frame、HTTP 头三载波给出一致 verdict；p7 标量对 p32 daemon → `protocol.versionMismatch` 且操作数齐全；range 交集命中 native → 放行；range 命中未启用 profile → 类型化 `profile-unavailable`；畸形 → `validation.failed`。
- 协商 happy-path 集成测试：驱动真实 `daemon.hello`（临时 SQLite），断言 hello 里 range/negotiated/profile；按 AGENTS.md “A feature ships with at least one happy-path integration test driving the real stack”。
- 数据迁移测试：用现网 `~/.buffin/buffin.db` 的**脱敏副本**（或仓库既有旧 form fixture）验证 93ec893 schemaHead → 4dad1a83 迁移链可前向、行数与项目/任务/会话身份保留（T12 要求“mismatch 复现”与不丢数据）。
- Phase 2 profile：每个映射过程一个黄金帧测试（p7 请求帧 → 现服务调用 → p7 响应帧），未映射过程返回明确类型错误；profile 关闭时连接行为与今天完全一致。

### 9.3 TS 客户端与 spatial UI

- `packages/client` negotiation 测试：旧 p7 hello（四字段）→ `protocol-version` fatal 且 `peer.protocolVersion=7`、标记 legacy；p32 hello → epoch 协商成功；daemon 重启换 epoch 重新协商（现有 `onEpoch`/重连模型）；fatal 后重连不复活。
- `apps/spatial`：`ProtocolUpgradeCard.test.tsx`（三种分类的文案/按钮/命令）、`use-connection` 分类测试扩展（结构化 mismatch 透传）；`bun run test:browser` 跑 ConnectionSheet/EmptyConnectCard 的 headless Chromium 布局断言。
- i18n：`en/common.json` 与 `zh-Hans/common.json` 键对齐（spatial 无 zh-Hant 目录，不需要）。

### 9.4 Android/Kotlin（JVM 单测，不依赖设备）

- 新增 `BuffinProtocolNegotiationTest.kt`：与 TS 同一组 range/分类黄金向量；`ProtocolMismatchInfo` 从 hello 与错误信封解析（含缺字段）。
- 扩展 `BuffinLocalBridgeAndTopologyTest.kt:31-59`：p7 hello 现在应产出结构化 `ProtocolMismatchInfo(kind=legacy-daemon/daemon-older)` 而非仅异常码；range 声明 `[7,32]` 对 p32 hello 通过；wireVersion 不符仍 `VERSION_MISMATCH`；身份字段检查不回退。
- 桥接快照测试：`SpatialSessionState` 的 connection JSON 含新结构化字段且旧 `errorMessage` 兜底不变（`BuffinLocalBridgeAndTopologyTest` 已有 bridge JSON 断言模式，`:221-238`）。
- 构建轨道一致性：`./gradlew :app:testDebugUnitTest`（PR 记录 27 例）与 `:app:lintDebug`（PR 记录 0 error）由实现者在 Linux/CI 或本机 Android SDK（`~/Library/Android/sdk/build-tools/37.0.0` 存在）运行；我本次未运行 Gradle（只读仓不构建）。

### 9.5 仓库不变量与 CI

- 新增 `scripts/check-protocol-track.mjs`（仿现有 `scripts/check-*.mjs`）：断言 `packages/api/src/hello.ts` 的 `PROTOCOL_VERSION/MIN_VERSION`、`apps/pico-apk/app/build.gradle.kts` 注入的 BuildConfig 范围、Kotlin `BuffinProtocolNegotiation` 支持范围、以及 APK 轨道清单（可放 `apps/pico-apk/package-tracks.json` 或沿用 QA 的 `final-packages.json` 思路入库）一致；接入 `bun run check` 与 `.github/workflows/ci.yml`（按 `scripts/check-ci-needs.mjs` 的覆盖约定登记）。
- 文档同步：按 Buffin 仓规则，改 `docs/internals/distribution.md` 必须同改 `docs/zh-Hans/internals/distribution.md`（`scripts/check-doc-sync.mjs`）；新增协商契约页也要双语。
- 真机验收（T10 排窗，用 `worker qa-killer-loop-claude` 经 15555 装包，先记录包轨道、不覆盖 qa32）：p32 APK × 升级后 p32 daemon、p7 APK × 现网 p7 daemon、协商卡片在两种 mismatch 下的截图/录屏（脱敏）。

### 9.6 本次实际运行的只读验证命令（可复跑）

- `git -C /Users/ln/buffin log -5 --oneline`、`git worktree list`、`git show 93ec893:packages/api/src/hello.ts`、逐提交 `git show <sha>:packages/api/src/hello.ts` 提取版本表。
- 顺序化 `grep -n 'export const PROTOCOL_VERSION'` 两树 `hello.ts`；`grep -rn 'versionMismatch'` 两树 `api/daemon`。
- `curl -s http://127.0.0.1:19514/health`；`/Users/ln/.local/bin/buffin status --json`；`lsof -nP -iTCP:19514 -sTCP:LISTEN`；`launchctl list | grep buffin`；读 plist 与 `~/.buffin` 配置/端点/shim。
- `gh pr view 569 -R buffin-ai/buffin --json …`（只读）；读 PR 正文（双轨与哈希前缀声明）。
- `shasum -a 256` 对 QA 证据树全部 Buffin APK；`~/Library/Android/sdk/build-tools/37.0.0/aapt2 dump badging` 核 applicationId/versionName。
- 仓外 WS 探针 `/tmp/buffin-probe/probe.mjs`（只发握手帧、不打印令牌）。

---

## 10. 迁移表

### 10.1 组件迁移矩阵（本机现网 → 推荐单轨 p32）

| 组件 | 现状（已核验） | 目标 | 动作 | 验收 | 回滚 |
|---|---|---|---|---|---|
| 常驻 daemon 进程 | PID 2675，node 22.23.5 跑 `[main] apps/daemon/dist/index.js`（Nov 19 构建，commit 93ec893，p7），自 11-21 运行 | p32（4dad1a83 或合并后 main） | 新树 `bun install && bun run build`；脚本停旧、改 plist 指向新 dist、bootstrap | `/health` 与 `buffin status --json` commit=4dad1a83；hello protocol=32 | bootout + 恢复 plist 备份 + 重启旧 dist（旧 dist 未被改动） |
| LaunchAgent | `~/Library/LaunchAgents/local.buffin.daemon.plist`（RunAtLoad、KeepAlive 非零拉起、指向 `[main]`） | 同一 Label，ProgramArguments/WorkingDirectory 改指 p32 树；中期换发布版托管 daemon 后退役该 plist | 备份 plist → PlistBuddy 改两项 → bootout/bootstrap（需本人授权） | `launchctl list` 新 PID、last exit 0；`launchd-stderr.log` 无致命错 | 恢复 `$BACKUP/<plist>` 并 bootstrap |
| 数据目录 `~/.buffin` | SQLite `buffin.db` schemaHead `7ff67f7c…`；真实 3 项目/3 任务/6 会话；daemon-id/证书/device 令牌 | p32 迁移链（含 0025/0026）前向 | 停服后 `ditto ~/.buffin` 整目录备份；启动自动迁移 | 日志迁移成功、无 hash 拒绝；行数/身份核对；头显免重配 | 停 p32 → 用备份覆盖 `~/.buffin` → 起 p7（迁移前备份是必须，因旧 daemon 可能不认新 schema） |
| 桌面壳 Buffin.app | `/Users/ln/Applications/Buffin.app`（Info.plist 42.1.0 是 Electron 壳版本）；`Resources/app/main.mjs` 71B 桩 import `[main] apps/desktop/out/main/index.js`（Nov 19 p7）；Electron PID 786 等在跑 | p32 桌面构建或 p32 发布版 App | 备份并改桩指向 p32 树 `apps/desktop/out/main/index.js`（或装发布版）；退出重开 App | 桌面连接 p32 daemon 正常、快照恢复、无 protocol 卡 | 恢复 main.mjs 备份并重开 |
| CLI | `~/.local/bin/buffin` → `~/.buffin/bin/buffin`（daemon 启动重写的 shim）→ `[main] apps/cli/dist/index.js`（p7） | p32 CLI | p32 daemon 启动重写 shim；或重建 p32 cli dist / 手动改 shim | `buffin status --json` 正常；`buffin --help` 新命令面 | 恢复 shim 或直接用旧路径 |
| 头显 APK（任务焦点） | PR #569 p32 硬校验包（具体已装哈希未在本机 adb 核验——按要求未碰头显）；QA 树有多轨道包 | 升级 Mac 后用 p32 标准 `e342cafedc4a`（`dev.buffin.spatial`）或 QA32 `397e57dbb38a`（`dev.buffin.spatial.qa32`，可共存） | `adb install -r` 同 applicationId 覆盖；qa32 是另一个包可并存；装后走第 8.3 验收 | 配对/重连成功、真实 runtime 建会话回执 | 换装 p7 标准 `1cdb849cebfa` 或回滚包 `~/Downloads/PICO-XR-QA-2026-12-04/rollback/dev.buffin.spatial-ff7502b10faf.apk` |
| kit 编排 | `[kit] scripts/one-click-setup.sh:665` 把 buffin 映射为端口 19514、bundle `dev.buffin.spatial`、`./scripts/spacepro-auto-pair.sh`（该脚本内无 buffin 专属逻辑，通用分发） | 后续在 kit 增加轨道记录/升级包装脚本与哈希清单引用 | 本任务只新增本文档；后续可加 `scripts/spacepro-buffin-protocol.sh`（调 Buffin 仓升级脚本 + 选包） | 干跑输出轨道/哈希正确 | 不涉及系统变更 |

### 10.2 客户端 × daemon 兼容矩阵（目标态）

| 头显/桌面客户端 | 现网 p7 daemon（93ec893/f4b38ee3） | 升级后 p32 daemon（4dad1a83） | p32 daemon + p7 profile（Phase 2） |
|---|---|---|---|
| p7 APK（f4b38ee3，常量 7，宽松 hello 校验） | 可用（PR 双轨实测 + 真机 QA） | 不可用：p32 闸 `versionMismatch`；p7 客户端精确判定 fatal | 可用（协商选 `p7-compat.v1`，经映射） |
| p32 APK（4dad1a83，BuildConfig=32 硬校验） | **当前故障**：Gradle 门保证包是 32；运行期严格 hello/错误映射失败 | 可用（PR 实测 93 spatial 测试 + 27 Android 测试 + 双 daemon 真机） | 可用（原生 32） |
| 未来协商 APK（range 7–32 + 结构化卡片） | 识别为 legacy-p7 → 显示“升级 Mac / 换 p7 包”卡片（不翻译） | 原生 32 | 可协商到 7 profile |
| 现网 p7 桌面壳（Nov 19 out） | 可用（日志实证同步中） | 不可用（`negotiation.ts:433` fatal + 桌面 incompatibility 卡） | 不适用（旧客户端无 range，按标量 7 单点；需 profile） |
| p32 桌面/CLI | 不可用（p7 闸泛化 validation 失败） | 可用 | 可用 |

### 10.3 APK 轨道与哈希清单（本次用 `shasum -a 256` 与 `aapt2 dump badging` 核验；完整清单见 Codex 证据 `~/Downloads/PICO-XR-QA-2026-12-04/Buffin-HostLaunch/final-packages.json`）

| 轨道/用途 | 文件（`~/Downloads/PICO-XR-QA-2026-12-04/` 下） | SHA-256 前缀（我实算） | 完整 SHA（manifest） | 字节 | 源码 | 协议 | applicationId |
|---|---|---|---|---|---|---|---|
| 标准 p7，适配旧 Mac（PR 正文前缀 `1cdb849cebfa`） | `Buffin-HostLaunch/protocol-7-standard/Buffin-PICO-v7-standard-1cdb849cebfa.apk` | `1cdb849cebfa` | `1cdb849cebfa4614a0e12920baeb1cdc84b140d31d1937c5706624cb5cbd66f8` | 34,216,451 | `f4b38ee3` | 7 | `dev.buffin.spatial` |
| 标准 p32，适配当前主仓 Mac（PR 正文前缀 `e342cafedc4a`） | `Buffin-HostLaunch/protocol-32-standard/Buffin-PICO-v32-standard-e342cafedc4a.apk` | `e342cafedc4a` | `e342cafedc4a9dd428a7fa7c971fb82a9706039a6cd3fc8321ddd62733d6bf99` | 34,245,623 | `4dad1a83` | 32 | `dev.buffin.spatial` |
| 日用 p7 私有包（本机头像，13 内嵌文件） | `Buffin-HostLaunch/protocol-7-private/Buffin-PICO-v7-private-fea228061382.apk` | `fea228061382` | `fea2280613820f5d71045e0c0d310c5915b11d036309b2589fa9267f009f58c0` | 34,294,375 | `f4b38ee3` | 7 | `dev.buffin.spatial` |
| QA32 私有包，与日用包**并存** | `Buffin-HostLaunch/protocol-32-qa32-private/Buffin-PICO-v32-qa32-private-397e57dbb38a.apk` | `397e57dbb38a`（aapt 核验同目录 `fe9e3e4ae6ef` 包名已是 `dev.buffin.spatial.qa32`） | `397e57dbb38a16d0d7488b1adfee17fd7217bdaf1d176152042c3682bf500db9` | 34,323,563 | `4dad1a83` | 32 | `dev.buffin.spatial.qa32` |
| 早期 p32 debug（任务所指 PR 包的同类） | `2026-12-03/Buffin/Buffin-PICO-protocol-32-debug.apk`（= `buffin-v32-guidance-5902b1b857bb.apk`） | `5902b1b857bb0b5b` | — | 33,820,970 | p32 线早期 | 32 | `dev.buffin.spatial`（versionName `0.0.0-dev`） |
| 早期 p7 debug（回滚常用） | `2026-12-03/Buffin/Buffin-PICO-protocol-7-debug.apk`（= `buffin-v7-guidance-ff7502b10faf.apk` = `2026-12-04/rollback/dev.buffin.spatial-ff7502b10faf.apk`） | `ff7502b10faf1dab` | — | 33,773,906 | p7 线 | 7 | `dev.buffin.spatial`（versionName `0.1.0`） |
| 设备回滚核验包 | `2026-12-04/合集核验/Buffin-设备回滚/Buffin-v7-655dc3be6ae9.apk`（= `Icons/Buffin/protocol-7/Buffin-PICO-v7-puffin-655dc3be6ae9.apk`） | `655dc3be6ae952ec` | — | 34,311,137 | p7 线 | 7 | `dev.buffin.spatial` |

QA 树里还有约 20 个同轨不同构建（`buffin-v32-guidance-1c830438fafc`、`buffin-qa32-guidance-4d0803cddf38/cdb3853715a8`、`protocol-7-standard` 的 `227ef3af/5440e5a3/bd3af7dd`、`protocol-7-private` 的 `737637ff/88443e37/b816246f`、`protocol-32-qa32-private` 的 `0309cafb/397e57db/fe9e3e4a`、图标包 `0a4f2e5b/b98ee12e` 等），哈希与文件名前缀一一对应；上表是决策需要的规范轨道。建议把这份清单沉淀为仓内 `apps/pico-apk/package-tracks.json`（或发布脚本产物），让升级卡片直接引用“当前推荐包 + 哈希”。

---

## 11. 要改的文件清单（精确到锚点）

### 11.1 p32 实现线（worktree `[p32]`，分支 `integrate/spacepro-pico-pr569` / PR #569 头 `4dad1a83`）

契约与纯逻辑：

1. `packages/api/src/hello.ts`（改）：`:30` 常量旁加 `PROTOCOL_MIN_VERSION`/range 类型；`:52-59` input schema 加可选 `protocolRange`/`capabilities`；`:66-105` DTO 加可选 range/negotiated/profile；新增 legacy p7 hello schema。
2. `packages/api/src/protocol-compatibility.ts`（新）+ `packages/api/src/protocol-compatibility.test.ts`（新）：协商与分类纯函数、黄金向量。
3. `packages/api/src/errors/catalog.ts`（改，加性）：`:1385-1398` `protocol.versionMismatch` 参数加 range/kind 标量。
4. `packages/api/src/index.ts`（改）：`:470-471` 附近导出新模块。

daemon：

5. `apps/daemon/src/protocol-gate.ts`（改）：`:22-47` gate 返回 verdict / 接受 range、追加操作数。
6. `apps/daemon/src/services/daemon-info.ts`（改）：`:155-167` hello 回报协商字段。
7. `apps/daemon/src/index.ts`（改）：`:1250-1263` gate 装配传入 range/profile 配置；`:1283`、`:1433`、`:1446` 载波接线；新增 profile 注册表开关。
8. `apps/daemon/src/trpc/ws.ts`（改）：`:47`、`:143` connectionParams 传 range。
9. `apps/daemon/src/terminal/terminal-ws.ts`（改）：`:57`、`:262`、`:466-493` 打开帧 range。
10. `apps/daemon/src/app.ts`（改）：`:68`、`:137` HTTP 头载波（可加 `x-buffin-protocol-range`）。
11. `apps/daemon/src/protocol-profile/p7-compat.ts`（新，Phase 2）+ 映射与测试；默认不启用。

TS 客户端与桌面/spatial：

12. `packages/client/src/negotiation.ts`（改）：`:110-131` 类型加 range/legacy；`:513-527` 分类；`:563-576` hello 帧带 range；legacy DTO 解析。
13. `packages/client/src/trpc-transport.ts`（改）：`:435-441` connectionParams 加 `protocolRange`。
14. `packages/client/src/daemon-http-client.ts`（改）：`:64-120` 头策略带 range。
15. `apps/desktop/src/renderer/features/app-update/models/machine-incompatibility.ts`（改/复用）：`:47-95` 改为调用 `@buffin/api` 共享分类器；对应 `IncompatibleMachineCard.tsx`、`use-machine-incompatibility.ts` 与三语 locale（desktop 有 en/zh-Hans/zh-Hant）按需加 range 文案。
16. `apps/spatial/src/model/use-connection.ts`（改）：`:63-79` 透传结构化 mismatch。
17. `apps/spatial/src/components/ProtocolUpgradeCard.tsx`（新）+ 测试；`apps/spatial/src/components/ConnectionSheet.tsx`（改，`:14-17` props 处挂卡片）、`apps/spatial/src/components/EmptyConnectCard.tsx`（改）。
18. `apps/spatial/src/locales/en/common.json`、`apps/spatial/src/locales/zh-Hans/common.json`（改，`:241` 附近加键）。

Android：

19. `apps/pico-apk/app/build.gradle.kts`（改）：`:9-13` 硬 `==32` 改为范围一致性检查；`:40` 注入 `DAEMON_PROTOCOL_MIN/MAX`；可选加 productFlavors 把 `dev.buffin.spatial` 与 `dev.buffin.spatial.qa32` 做成正式 flavor（现在 qa32 包是手工/脚本改 applicationId 产出，仓内没有 flavor 定义——grep 仅命中 `:35` 一处 applicationId）。
20. `apps/pico-apk/app/src/main/java/dev/buffin/spatial/e2ee/BuffinProtocolNegotiation.kt`（新）+ `app/src/test/.../BuffinProtocolNegotiationTest.kt`（新）。
21. `apps/pico-apk/app/src/main/java/dev/buffin/spatial/e2ee/BuffinPairingClient.kt`（改）：`:176-188` 发 range；`:226-257` 结构化 mismatch。
22. `apps/pico-apk/app/src/main/java/dev/buffin/spatial/e2ee/BuffinTopologySyncClient.kt`（改）：`:529-550`。
23. `apps/pico-apk/app/src/main/java/dev/buffin/spatial/state/SpatialSessionState.kt`（改）：`:540-548` 结构化桥接快照；`:557-584` 状态映射。
24. `apps/pico-apk/app/src/main/java/dev/buffin/spatial/platform/StagedPairing.kt`、`platform/LaunchActivity.kt`（改）：原生配对失败对话框。
25. `apps/pico-apk/app/src/test/java/dev/buffin/spatial/BuffinLocalBridgeAndTopologyTest.kt`（改）：`:31-59` 扩展。

运维/不变量/文档：

26. `scripts/ops/upgrade-local-daemon-mac.sh`（新）：第 8.1 节脚本。
27. `scripts/check-protocol-track.mjs`（新）并登记进 `scripts/check`/CI（按 `scripts/check-ci-needs.mjs`）。
28. `docs/internals/distribution.md`（改，`:21-29` 后加协商契约）+ `docs/zh-Hans/internals/distribution.md`（同步镜像）；可选新 `docs/internals/protocol-negotiation.md` + 中文镜像。
29. `apps/pico-apk/package-tracks.json`（新，可选）：轨道/哈希/applicationId 清单，供卡片与检查脚本消费。

### 11.2 p7 兼容线（`[main]` @ `f4b38ee3`）

**不改协议、不做协商**。它的定位是冻结的兼容源码轨：产出 p7 APK（`1cdb849cebfa`/`fea228061382`）服务暂不升级的 p7 daemon，也是回滚目标。唯一可能的后续是把第 7.2 的卡片文案/分类器**向后移植**到 p7 spatial 线——但 p7 APK 在受支持矩阵里只连 p7 daemon，正常不会遇到 mismatch，优先级低；若要做，注意 p7 仓的 `packages/api` 没有 `distribution/` 契约树，分类器需内联或最小移植。

### 11.3 kit 仓（`[kit]`）

- 本次唯一新增：`docs/handoff/BUFFIN_PROTOCOL_DUAL_TRACK.md`（本文件）。
- 后续（另开任务、需授权）：`scripts/spacepro-buffin-protocol.sh` 包装升级脚本与选包；更新 `scripts/one-click-setup.sh:665` 的 buffin 行，记录协议轨道与 APK 哈希校验；`docs/handoff/MASTER_BACKLOG.md` T12 状态由编排更新（我不改动它）。

### 11.4 仓外（脚本执行时、需本人授权）

- `~/Library/LaunchAgents/local.buffin.daemon.plist`（备份后改指向/中期退役）。
- `/Users/ln/Applications/Buffin.app/Contents/Resources/app/main.mjs`（备份后改指向 p32 desktop out）。
- `~/.buffin/`（升级前 `ditto` 备份；不删除）。
- 头显安装/卸载属于设备操作，按任务约束本次未执行。

---

## 12. 风险、协作边界与建议落地顺序

1. **Codex 正在同一问题上活跃**：本次审计期间 `[p32]` HEAD 从 digest 记录的 `7fa9de34`（PR 旧头）推进到 `4dad1a83`，新增了一串 “retain the … protocol 7 …” 合并提交；03:51 还有 `gh pr view 569` 与 `gh api pulls/569/files` 进程在跑。这些提交解决的是**合并时保留 p7 轨的 spatial 控件/选择器行为**（如 `a309842d` 改 `apps/spatial/src/components/AgentLaunchPanel.tsx` 等 4 文件），**没有改变协议常量与 Gradle 硬门**，所以本设计的前提仍然成立。建议编排把本文作为 T12 的设计输入交给 Codex 在其 `integrate/spacepro-pico-pr569`/PR 分支实现，或等其当前推送 settle 后由独立分支接手；不要在 `[main] /Users/ln/buffin` 主检出切分支（Codex 的主 worktree 在 `f4b38ee3`）。
2. **不要把“retain protocol 7”提交误读为已完成双轨**：线协议仍是 32 单轨精确匹配；双轨目前是构建期两条源码线 + 两个 APK。
3. **升级窗口风险**：daemon 重启会断真实 agent 会话/终端（`distribution.md:149`）；`~/.buffin` 有真实项目与会话。脚本默认 dry-run、先备份、由本人 `--apply`；升级前确认没有正在跑的 agent 任务。
4. **混轨风险**：只升 daemon 不升桌面壳/CLI 会让日常 Mac 桌面报错；第 10.1 表把三者列为同一变更集。
5. **数据库单向迁移**：p32 迁移后回滚 p7 daemon 必须恢复备份的 `~/.buffin`；脚本把备份路径打印出来。
6. **签名/轨道**：`dev.buffin.spatial` 两轨同 applicationId，同签名 debug 包可覆盖安装；`dev.buffin.spatial.qa32` 可共存但数据/配对独立。商店发布前需要正式 applicationId 与签名策略（T13/发布工程范畴）。
7. **网络与凭据**：升级脚本只访问本机 launchd/文件系统与本地构建；若要从 GitHub 取发布包，按本机规则走已登录 `gh`/官方发布站，不在文档或脚本里放任何令牌。
8. **验证边界**：本文所有代码断言都有 file:line 或本次命令支撑；仓内测试与 Gradle 构建我没有运行（只读约束），第 9 节的测试结果需实现者执行并按 Buffin 的 `verify:push` 规范报告。

### 建议顺序

- **P0（今天，零代码解封）**：二选一——(a) 按第 8 节把常驻栈升级到 `4dad1a83` p32（脚本 + 备份 + 同换桌面/CLI），装 p32 标准包 `e342cafedc4a` 验收；或 (b) 不动 Mac，头显换装 p7 标准包 `1cdb849cebfa`（或回滚包 `ff7502b10faf`）匹配现网 daemon。
- **P1（本设计的代码主体）**：`@buffin/api` 协商分类器 + 三载波 gate range + TS/Kotlin 结构化 mismatch + spatial 升级卡片 + 桥接字段 + 轨道一致性检查 + 测试。
- **P2（可选）**：p7-compat profile 窄 shim；Gradle flavor 与正式轨道清单；Mac 一键脚本入库并接 kit `one-click-setup`；推动 PR #569 合并后切发布版托管 daemon，退役手写 LaunchAgent。

---

## 附：关键引用索引

- 现网版本证据：`curl http://127.0.0.1:19514/health`；`buffin status --json`；`git -C /Users/ln/buffin show 93ec8932:packages/api/src/hello.ts`（`:17` = 7）。
- p7 契约/闸：`[main] packages/api/src/hello.ts:17,24,29-45`；`[main] apps/daemon/src/protocol-gate.ts:12-25`；`[main] apps/daemon/src/trpc/ws.ts:92,108,143-158,168,256`；`[main] apps/daemon/src/services/daemon-info.ts:69-82`；`[main] packages/client/src/negotiation.ts:433-436`；`[main] packages/client/src/trpc-transport.ts:331`；`[main] packages/api/src/stream.ts:90-95`；`[main] apps/pico-apk/.../BuffinPairingClient.kt:218,227-246`；`[main] packages/e2ee/src/node/wire.ts:21`。
- p32 契约/闸/UI 模型：`[p32] packages/api/src/hello.ts:30,37,52-105,131-173`；`[p32] apps/daemon/src/protocol-gate.ts:22-47`；`[p32] apps/daemon/src/index.ts:1250-1263`；`[p32] apps/daemon/src/services/daemon-info.ts:155-167`；`[p32] packages/api/src/errors/catalog.ts:1381-1398`；`[p32] packages/client/src/negotiation.ts:110-131,513-527,563-576`；`[p32] packages/client/src/trpc-transport.ts:437`；`[p32] apps/desktop/.../machine-incompatibility.ts:47-195`；`[p32] docs/internals/distribution.md:7,21-29,143,149,225,279,313`。
- PICO 硬校验与 UI：`[p32] apps/pico-apk/app/build.gradle.kts:9-13,31-40,125-145`；`[p32] …/e2ee/BuffinPairingClient.kt:176-188,218,226-257`；`[p32] …/e2ee/BuffinWireCodec.kt:29,86,143,158`；`[p32] …/e2ee/BuffinTopologySyncClient.kt:492,529-550`；`[p32] …/state/SpatialSessionState.kt:540-584`；`[p32] apps/spatial/src/model/use-connection.ts:63-79`；`[p32] apps/spatial/src/locales/zh-Hans/common.json:241`；`[p32] apps/spatial/src/components/ConnectionSheet.tsx:14-30`；`[p32] apps/pico-apk/app/src/test/.../BuffinLocalBridgeAndTopologyTest.kt:31-59`。
- 轨道清单：`/Users/ln/Downloads/PICO-XR-QA-2026-12-04/Buffin-HostLaunch/final-packages.json`；本次 `shasum -a 256` 与 `aapt2 dump badging` 输出（第 10.3 表）。
- 任务来源：`[kit] docs/handoff/MASTER_BACKLOG.md:18`（T12）与 `:87`（冲突与边界说明）；`[kit] scripts/one-click-setup.sh:665`。

---

## 复核（第二审）

> 本节由独立第二审于 2026-12-04 04:04–04:12 CST 追加。复核全程只读：未修改两个 Buffin 仓库、未运行构建/Gradle/测试、未接触头显、未发 GitHub；除向本文件追加本节外未写任何文件。所有判定均由本次亲自执行的 `git`/`grep`/`curl`/`launchctl`/`lsof`/`ps`/`shasum`/`aapt2`/`gh`/`sqlite3` 与 Node 探针复现；两份背景 digest 中没有本文相关 SHA 的记录，未作为证据。

**八项最重要事实主张的核验计数：✅ 属实 8 项；⚠️ 部分 0 项；❌ 不符 0 项。** 末尾另列 6 条取证后的状态增量与锚点瑕疵（不改变上述判定，但读者应知道复核时点的新变化）。

### 主张 1 — 双轨路径、分支与 HEAD 身份（路径约定表、文首 PR 状态段）：✅ 属实

- `git -C /Users/ln/buffin worktree list` 实测：主检出 `/Users/ln/buffin` 在分支 `feat/pico-space-pro-spatial-client` @ `f4b38ee3`；p32 worktree `/Users/ln/Developer/Personal/buffin-pico-v32-20261203` 在 `integrate/spacepro-pico-pr569` @ `4dad1a83`，其 `.git` 内容为 `gitdir: /Users/ln/buffin/.git/worktrees/buffin-pico-v32-20261203`。
- 两树 `git status --porcelain -b` 均无改动条目（工作区干净）；`git log -1 --oneline` 分别为 `f4b38ee3 fix(spatial): make agent control states explicit` 与 `4dad1a83 build(spatial): retain the matching protocol 7 agent controls`，完整 SHA 与原文记录一致。
- `gh pr view 569 -R buffin-ai/buffin --json number,state,headRefName,headRefOid` 实时返回 `state=OPEN`、`headRefName=feat/pico-space-pro-spatial-client`、`headRefOid=4dad1a83e1573f2dc3330d67d4d73a91e4ca3c24`。原文"PR 分支名与 `[main]` 本地分支同名、但远端 PR 头已是 p32 集成提交、本地停在 p7 尖点"的关键区分成立。

### 主张 2 — 现网常驻 daemon 是 protocol 7（93ec8932），故障真实可复现（第 1 节结论 1、2.1、2.4）：✅ 属实

- 04:04 实测 `curl -s -m 5 http://127.0.0.1:19514/health` 返回 `commit=93ec89327086bacc0f8986f83a73ae4a96a61912`、`startedAt=2026-11-21T14:03:05.777Z`；04:09 经 `~/.local/bin/buffin status --json` 复跑得到同一提交且 `relay.configured=false`，uptime 连续增长。
- `ps`/`launchctl`/`lsof` 互证：PID 2675 自 2026-11-21 运行 `/Users/ln/.local/share/mise/installs/node/22.23.5/bin/node /Users/ln/buffin/apps/daemon/dist/index.js`；`launchctl list | grep buffin` 为 `2675 0 local.buffin.daemon`（另有桌面壳 `786 0 application.local.buffin.desktop…`）；`lsof -nP -iTCP:19514 -sTCP:LISTEN` 仅 PID 2675。
- `git -C /Users/ln/buffin show 93ec89327086bacc0f8986f83a73ae4a96a61912:packages/api/src/hello.ts` 第 17 行即 `export const PROTOCOL_VERSION = 7`；该提交元数据为 2026-11-17 `feat(api,daemon,cli)!: make callers authors at one entry the procedure declares (#450)`，与第 4.3 里程碑表一致；当前 `[main]` 工作树 `hello.ts:17` 同样为 7。
- 仓外匹配栈逐字核验：`~/Library/LaunchAgents/local.buffin.daemon.plist` 恰 41 行、mtime 2026-11-24 23:45，`Label=local.buffin.daemon`、`RunAtLoad=true`、`KeepAlive.SuccessfulExit=false`、`ProgramArguments` 为 mise node 22.23.5 + `/Users/ln/buffin/apps/daemon/dist/index.js`、`WorkingDirectory=/Users/ln/buffin`、环境变量 `BUFFIN_BIND_HOST=127.0.0.1`/`HOME=/Users/ln`/`NODE_ENV=production`/PATH、`StandardErrorPath=~/.buffin/logs/launchd-stderr.log`、`StandardOutPath=/dev/null`、`Umask=63`，与 2.2 一致。`/Users/ln/Applications/Buffin.app/Contents/Resources/app/main.mjs` 恰 71 字节、mtime Nov 19 04:01，内容为 `await import("file:///Users/ln/buffin/apps/desktop/out/main/index.js")`；`~/.local/bin/buffin` 是指向 `~/.buffin/bin/buffin` 的符号链接，后者 204 字节，为 daemon 启动时写入的 shim，末行 `exec '/Users/ln/.local/share/mise/installs/node/22.23.5/bin/node' '/Users/ln/buffin/apps/cli/dist/index.js' "$@"`；Electron PID 786 启动于 Sat Nov 21 22:02:04 2026。三处 dist 产物 mtime 均为 Nov 19 03:58–03:59，支持"Nov 19 p7 构建"。
- 真实数据在服务：`~/.buffin/config.json`（`port:19514`、`network.bindHost:127.0.0.1`）与 `~/.buffin/daemon-endpoint` 内容如原文；`daemon-token`、`daemon-id` 权限 600（未读取内容、未外泄）。以 `sqlite3 -readonly` 查 `~/.buffin/buffin.db` 得 `projects=3, tasks=3`；当前 daemon 日志首行含 `"pid":2675,"commit":"93ec8932…","schemaHead":"7ff67f7c…","msg":"daemon starting"`；最后一条 `coreModel snapshot served`（时间戳换算 2026-12-04 04:01:35）的 `rowsPerEntity` 含 `project:3, task:3, sessionSummary:6`，与"p7 桌面与 p7 daemon 仍在正常同步真实数据"一致。
- 我用同一 Node 22 重跑了原文留下的只读探针 `/tmp/buffin-probe/probe.mjs`（脚本读取 token 但只发送、不打印令牌，接收帧截断 1200 字符）：声明 `protocolVersion=7` 与 `=32` 两次都收到同一信封 `{"id":null,"error":{"json":{"message":"Daemon credential required.","code":-32001,"data":{"code":"UNAUTHORIZED",…,"buffin":{"code":"auth.daemonRequired",…}}}}}` 并以 close 1005 关闭——独立复现 2.4。代码顺序也核实：`[main] apps/daemon/src/trpc/ws.ts:92` 先执行 `credentialVerifier(...)`，`:108` 才调 `assertCurrentConnectionProtocol`（`:146-148` 内调 `requireCurrentProtocol`），故未过鉴权时触不到版本闸，原文 2.4(c) 的解释正确。

### 主张 3 — p32 常量 32 与 Gradle 构建期硬校验（第 2.3、3.4、11.1 节）：✅ 属实

- `[p32] packages/api/src/hello.ts:30` 为 `export const PROTOCOL_VERSION = 32`，`:37` 为 `PROTOCOL_VERSION_HEADER = 'x-buffin-protocol-version'`；两轨文件头均写明 "Protocol compatibility is deliberately not negotiated: client and daemon must speak the exact same protocol version on every carrier."
- `[p32] apps/pico-apk/app/build.gradle.kts:9-13` 与原文引用逐字一致：注释 "A native codec must be reviewed before a different daemon protocol can be advertised." → 读 `packages/api/src/hello.ts` → 正则 `(?m)^export const PROTOCOL_VERSION = (\d+)$` → `check(daemonProtocol == 32) { "Review the PICO codec for the current Buffin protocol before building." }`。
- 同文件 `:31` `namespace = "dev.buffin.spatial"`、`:35` `applicationId = "dev.buffin.spatial"`、`:36-37` `minSdk = 35`/`targetSdk = 35`、`:40` `buildConfigField("int", "DAEMON_PROTOCOL", daemonProtocol.toString())`、`:43` `abiFilters.add("arm64-v8a")`；`:125-145` 的 `syncSpatialWeb` 确实在 `apps/spatial/dist/index.html` 与 `src/main/assets-fallback/spatial-web` 之间选择并 Sync 进 generated assets。
- `[p32] …/e2ee/BuffinPairingClient.kt:218` 为 `const val PROTOCOL_VERSION = BuildConfig.DAEMON_PROTOCOL`（构建门注入值），而 `[main]` 同文件 `:218` 是 `const val PROTOCOL_VERSION = 7` 硬编码——两轨构建门差异属实。

### 主张 4 — Kotlin 运行期严格双字段校验、错误映射与 JVM 测试钉死（第 3.4、3.5、9.4 节）：✅ 属实

- p32 握手帧：`BuffinPairingClient.kt:176-180` connectionParams 含 `.put("protocolVersion", PROTOCOL_VERSION.toString())`（`:178`）；`:182-186` `daemon.hello` 查询的 json 中 `.put("protocolVersion", PROTOCOL_VERSION)` 为数值（`:184`）。
- `requireDaemonHello`（`:226-245`）首判即 `hello.opt("protocolVersion") != BuffinPairingClient.PROTOCOL_VERSION || hello.opt("wireVersion") != BuffinWireCodec.WIRE_VERSION`，失败抛 `TunnelException(TunnelErrorCode.VERSION_MISMATCH, "The headset and daemon require matching protocol versions.")`（`:227-231`，文案逐字一致）；随后按 `daemonId`、`caller`、`deviceId` 校验，不符抛 `CONTEXT_MISMATCH`（`:232-244`）。
- `parseTrpcError`（`:247-257`）取 `data.buffin.code`，等于 `"protocol.versionMismatch"` 时映射 `VERSION_MISMATCH`，否则用 `code/buffinCode/message` 拼通用 `TunnelErrorCode.PROTOCOL`——与 3.5 两条失败链路的描述一致。
- 测试 `[p32] app/src/test/java/dev/buffin/spatial/BuffinLocalBridgeAndTopologyTest.kt:31-59`：`@Test` 在 `:31`、`nativeHelloChecksProtocolWireDaemonAndProvenDevice` 在 `:32`；用正确 p32 hello（含 `wireVersion=BuffinWireCodec.WIRE_VERSION`）通过；`:54` `peer.put("protocolVersion", 7)` 后 `:55` 断言 `assertRefused(TunnelErrorCode.VERSION_MISMATCH, "paired-device")`；`:56-58` 构造 `data.buffin.code=protocol.versionMismatch` 信封并断言 `parseTrpcError` 返回 `VERSION_MISMATCH`。故障被测试钉死属实（测试本身我未执行，见末尾第 6 条边界）。
- 拓扑客户端同构：`BuffinTopologySyncClient.kt:492` 遇 `VERSION_MISMATCH || CONTEXT_MISMATCH` 即 break 走重连；`:529` connectionParams 用字符串版本；`:534-555` 构造 hello 请求、`:550` 放数值版本。
- p7 对照宽松属实：`[main] BuffinPairingClient.kt:227-235` 的 `requireDaemonHello(hello, daemonId)` 只校验 `daemonId` 与 `version?.toDouble() != BuffinPairingClient.PROTOCOL_VERSION.toDouble()`（常量 7），签名中没有 deviceId、不查 wireVersion/caller；`:238-246` `parseTrpcError` 防御性识别 `protocol.versionMismatch`，但 p7 daemon 不产生该码（见主张 6）。

### 主张 5 — 两轨加密线框不变（WIRE_VERSION=2），不兼容只在业务契约层（第 1 节结论 2、4.4）：✅ 属实

- 两轨 `apps/pico-apk/.../e2ee/BuffinWireCodec.kt:86` 均为 `const val WIRE_VERSION = 2`；`:143` `result[0] = WIRE_VERSION.toByte()`、`:158` `if (version != WIRE_VERSION) return ReadyVerdict.VersionMismatch(version)` 在两轨逐行相同。
- `[main] packages/e2ee/src/node/wire.ts:21` 为 `export const WIRE_VERSION = 2`，注释说明它是 READY 首字节、ALPN 保持固定；p32 TS 侧该常量改为从 `@buffin/api/tunnel` 导入（值同为 2），并由 p32 `daemon-info.ts:166` 在 hello 中回报 `wireVersion: WIRE_VERSION`。
- 因此"线框版本相同、版本闸发生在 tRPC 业务契约层"的论断有直接代码支撑。

### 主张 6 — 服务端闸的两轨分叉：p7 泛化 validation.failed 且无 versionMismatch；p32 类型化 protocol.versionMismatch 并三载波装配（第 3.2、4.2、11.1 节）：✅ 属实

- p7 `[main] apps/daemon/src/protocol-gate.ts:12-16`：`requireCurrentProtocol(raw)` 经 `parseProtocolVersion`（`:19-25`，正则 `/^[1-9]\d*$/`）规范化后 `!== PROTOCOL_VERSION` 即 `throw new AppError({ code: BuffinErrorCode.validation.failed })`，不带任何版本操作数。对 `[main] packages/api/src` 与 `[main] apps/daemon/src` 全量 `grep -rn versionMismatch` 实测 0 命中（grep 退出码 1）。`trpc/ws.ts:168` `const path = deps.path ?? '/trpc'`、`:172` `new WebSocketServer({ noServer: true, … })` 均与原文一致。
- p32 `[p32] apps/daemon/src/protocol-gate.ts:22-47`：`createProtocolGate(daemon)` 返回的 gate 对畸形值抛 `validation.failed`（`:33`），对不等版本抛 `AppError({ code: BuffinErrorCode.protocol.versionMismatch, params })`（`:35`）；`params`（`:25-30`）含 `daemonVersion`、`daemonProtocolVersion: PROTOCOL_VERSION`、`daemonCommit` 与 `...supervisorOperands(daemon.supervisor)`（即 mode/platform/selfUpdate/reason/remediation）。
- 类型目录 `[p32] packages/api/src/errors/catalog.ts:1385` 为 `versionMismatch: {`（原文引用区间 `:1381-1398` 覆盖其文档注释与条目开头），`status: 426`、模板 "The daemon runs Buffin {daemonVersion}, which speaks protocol {daemonProtocolVersion}, not the protocol this client speaks."，参数 schema 含全部八个标量且新字段可空带默认值——与引文一致。
- 装配/消费锚点全部命中：`apps/daemon/src/index.ts:1250` `const protocolGate = createProtocolGate({…})`，分别传入 `:1263`（app 依赖）、`:1283`（ws 依赖）、`:1433` 与 `:1446`（terminal 等）；`trpc/ws.ts:47` 依赖类型声明、`:143` 调用 `deps.protocolGate`；`app.ts:3,44` 导入/转出 `PROTOCOL_VERSION_HEADER`、`:68` 依赖声明、`:137` 头部载波消费；`terminal/terminal-ws.ts:57` 依赖声明、`:262` `checkOpenFrameProtocol(deps.protocolGate, openFrame.protocolVersion)`。
- hello DTO 矩阵属实：p32 `services/daemon-info.ts:155-169` 返回 `{daemonId, daemonVersion, daemonCommit, protocolVersion: 32, wireVersion: 2, capabilities, daemonSupervisor: options.supervisor}`；p7 `services/daemon-info.ts:72-81` 仅 `logger.debug({…, protocolVersion: input.protocolVersion}, 'daemon.hello negotiated')` 并返回四字段 `{daemonId, daemonVersion, protocolVersion: 7, capabilities}`。

### 主张 7 — PR #569 正文的双轨声明、哈希前缀、测试计数与 Codex 启动耗时（文首段、第 6、8.3、9.4 节）：✅ 属实

- 实时 `gh` 元数据见主张 1；另抓取 PR 正文（13,710 字节，存于 `/tmp/pr569-body.md`，仓外临时文件）核对：第 11 行双轨原句 "The APK and daemon must use matching protocols. Use this PR's main source tree for protocol 32 or its protocol 7 compatibility source (`https://github.com/buffin-ai/buffin/tree/f4b38ee3…`) for a Mac that still runs protocol 7." 逐字存在；第 19 行写明标准 debug 包 SHA-256 前缀 `e342cafedc4a`（protocol 32，源 `4dad1a83`）与 `1cdb849cebfa`（protocol 7，源 `f4b38ee3`）；第 18 行记录独立配对客户端在两协议上启动 Codex CLI 的耗时 "9.17s and 9.16s"；第 22 行记录 spatial 全套 "92 tests on protocol 7 and 93 on protocol 32"、"Android unit tests passed all 27 cases"（两轨）、lint 0 error。
- `~/Downloads/PICO-XR-QA-2026-12-04/Buffin-HostLaunch/final-packages.json` 与正文互证：`head=4dad1a83e1573f2dc3330d67d4d73a91e4ca3c24`、`compatibilityHead=f4b38ee3a901a7f9ce1701a533643e04030380ca`；`localChecks` 含 `protocol7SpatialUnitTestsPassed:92`、`protocol32SpatialUnitTestsPassed:93`、`androidJvmTestsPassed:{"7":27,"32":27}`、`androidLintErrors:{"7":0,"32":0}`、`ciConclusion:"success"`；`dailyDeviceInstall` 记录 2026-12-04T03:57:08+08:00 日用 p7 包 `fea228061382` 原位安装、`baseApkMatched:true`、`deviceUiStarted:false`（我按任务约束未操作设备）。
- 第 4.3 节版本里程碑表我逐 SHA 复算 `git show <sha>:packages/api/src/hello.ts` 的常量值，21 行全部一致：7(93ec8932,11-17)、12(833fb13f,11-19)、13(7ae51cb3,11-22)、14(b2b059ce,11-22)、15(aa203502,11-23)、16(fd95031c 与 a3485220 均 11-23)、17(13e7f05e 11-23 / 06a10df0 11-27)、18(55a218b0,11-27)、19(3dc184c4,11-28)、20(fd129fde,11-29)、21(f73f5acc,11-29)、22(ae38b19b,11-30)、23(198216a1,11-30)、24(408e31b4,11-30)、30(9f41a4d5,11-30)、31(e6d34273,12-02)、32(189909c7,12-02)、7(f4b38ee3,12-04)、32(4dad1a83,12-04)；提交标题主题与表中"破坏性主题节选"相符。迁移文件 `packages/db/migrations/0025_vocabulary_renames.sql` 与 `0026_agent_runtime_renames.sql` 实存，与 #517/#524 标题中的 migration 0025/0026 对应。

### 主张 8 — 第 10.3 节 APK 轨道清单的 SHA-256、字节数与 applicationId：✅ 属实

对四个规范包亲自 `shasum -a 256` 与 `~/Library/Android/sdk/build-tools/37.0.0/aapt2 dump badging`：

| 轨道（`~/Downloads/PICO-XR-QA-2026-12-04/` 下） | 复算 SHA-256（与原文/ manifest 完全相同） | 字节 | aapt2 package / versionName | 判定 |
|---|---|---|---|---|
| `Buffin-HostLaunch/protocol-7-standard/Buffin-PICO-v7-standard-1cdb849cebfa.apk` | `1cdb849cebfa4614a0e12920baeb1cdc84b140d31d1937c5706624cb5cbd66f8` | 34,216,451 | `dev.buffin.spatial` / `0.1.0` | ✅ |
| `Buffin-HostLaunch/protocol-32-standard/Buffin-PICO-v32-standard-e342cafedc4a.apk` | `e342cafedc4a9dd428a7fa7c971fb82a9706039a6cd3fc8321ddd62733d6bf99` | 34,245,623 | `dev.buffin.spatial` / `0.0.0-dev` | ✅ |
| `Buffin-HostLaunch/protocol-7-private/Buffin-PICO-v7-private-fea228061382.apk` | `fea2280613820f5d71045e0c0d310c5915b11d036309b2589fa9267f009f58c0` | 34,294,375 | `dev.buffin.spatial` | ✅ |
| `Buffin-HostLaunch/protocol-32-qa32-private/Buffin-PICO-v32-qa32-private-397e57dbb38a.apk` | `397e57dbb38a16d0d7488b1adfee17fd7217bdaf1d176152042c3682bf500db9` | 34,323,563 | `dev.buffin.spatial.qa32` / `0.0.0-dev` | ✅ |

四个哈希、字节数与 `final-packages.json` 及原文 10.3 表逐字一致；QA32 包不同 applicationId、可与标准包共存的声明由 aapt2 直接证实。另核验 `[p32] node_modules` mtime 为 2026-12-04 03:20:34，与原文"03:20 Codex 已 bun install"一致。

### 复核后的状态增量与重要遗漏（不改变上述八项判定）

1. **19524 端口在复核时点已有监听者，原文 2.1"19524 无监听"是取证窗口内的时点事实、现已过时**：PID 43625 于 2026-12-04 04:02:02 启动 `node apps/daemon/dist/index.js`（相对路径），cwd 为 `/Users/ln/Developer/Personal/buffin-pico-v32-20261203`，使用隔离 home `/private/tmp/pr569-review/home`（独立 `buffin.db`/config/daemon-id）；`curl http://127.0.0.1:19524/health` 返回 `commit":"4dad1a83"`、`startedAt":"2026-12-03T20:02:04.414Z"`；`/private/tmp/pr569-review/daemon2.log` 在 04:11 仍在写入（其中 04:11:07 的 `GET /health 200` 正是我的探测），同目录 `debug-ws.cjs` 显示 Codex 正用无头 Playwright 打开 `http://127.0.0.1:8931/index.html?daemon=http%3A%2F%2F127.0.0.1%3A19524` 做 PR #569 复核截图。这是 Codex 活跃复核的隔离 p32 实例，不触碰也不影响 19514 现网 p7 栈（PID 2675 仍是 19514 唯一监听者）；它反而现场证明 p32 树的 daemon 可独立启动。建议把原文"19524 无监听"读作 03:5x 快照。
2. **PR 元数据时间漂移**：本次 `gh` 实时 `updatedAt=2026-12-03T20:02:25Z`，而原文 03:58 CST 的查询记录为 `2026-12-03T19:58:54Z`；更新时刻与上述 19524 隔离实例启动（04:02 CST）同刻，但头 OID 仍为 `4dad1a83`，主张 7 的实质内容不受影响。
3. **少量 file:line 锚点有 1–2 行计数漂移或路径简写**（两树 HEAD 与原文记录相同、工作区干净，属作者计数误差，不影响代码事实）：`SpatialSessionState.kt` 中压成固定串 `"Connection unavailable."` 的实际行是 `:544`（原文 3.5 引 `:546`；其引用的 `:540-548` 桥接快照函数区间正确，状态映射 `errorCode == "protocol" || "context-mismatch" || "pin-mismatch" → ConnectionPhase.ERROR` 在 `:567-568`、原生状态栏用 `errorMessage` 在 `:584`，均命中）；`terminal-ws.ts` 的 `checkOpenFrameProtocol` 定义在 `:499`（调用点 `:262` 精确）；`BuffinConnectionManager.kt` 实际位于 `apps/pico-apk/app/src/main/java/dev/buffin/spatial/e2ee/BuffinConnectionManager.kt`，其 `PoolStatus` 在 `:38`、`_poolStatus = MutableStateFlow(PoolStatus())`/`poolStatus: StateFlow<PoolStatus>` 在 `:80-81`，与 7.3 引用精确；`Main.kt:29` 的 `BuffinMainCockpit(state = sessionState)` 精确（文件在 `dev/buffin/spatial/Main.kt`，组件定义在 `ui/BuffinMainCockpit.kt:51`）；`StagedPairing.kt:39` 的 `writeResult(cache, id, if (paired) "paired" else "failed")` 精确。其余抽查锚点（`use-connection.ts:63-64,78-79` 的 `protocol-version`/`version-mismatch` → `error.protocolMismatch`；`apps/spatial/src/locales/zh-Hans/common.json:241` 中文文案与原文引用逐字一致；spatial locale 目录确只有 `en`、`zh-Hans`；`packages/client/src/negotiation.ts:433-436,479,513,110-131,572`；`trpc-transport.ts:331` 与 p32 `:437` 一带；`packages/api/src/stream.ts:90-95`；`docs/internals/distribution.md:7,21-29,143,149,225,279,313` 各标题/内容主题；`machine-incompatibility.ts:47,67,127` 及 `IncompatibleMachineCard.tsx`、`use-machine-incompatibility.ts`、`daemon-remedy.ts` 均存在；`scripts/check-doc-sync.mjs`、`scripts/check-ci-needs.mjs` 存在；kit `scripts/one-click-setup.sh:665` buffin 行与 `MASTER_BACKLOG.md:18,:87` 均逐字命中）全部通过。
4. **kit 侧 `spacepro-auto-pair.sh` 归属缺口（原文 10.1/11.3 的一个真实小遗漏）**：`[kit] scripts/one-click-setup.sh:665` 的 buffin 行映射本身精确（端口 19514、pkg 正则 `dev\.buffin\.spatial`、提示命令 `./scripts/spacepro-auto-pair.sh`），但该脚本在 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude` 与 `/Users/ln/Developer/Personal/pico-space-pro-kit` 两个 kit 检出的 `scripts/` 中都不存在，`git ls-files` 也无记录。它现存于各 Buffin worktree 的 `scripts/spacepro-auto-pair.sh`（8 行 bash：`set -euo pipefail`、导出 `BUFFIN_SPACEPRO_WORKDIR="$(pwd -P)"`、`cd "$(dirname …)/.."` 后 `exec "${NODE_BIN:-node}" --import tsx ./scripts/spacepro-auto-pair.mjs "$@"`；wrapper 本身无 buffin 专属分支逻辑）。原文称"该脚本内无 buffin 专属逻辑，通用分发"对 wrapper 成立，但把它当作 kit 仓内 `./scripts/...` 引用时路径在 `[kit]` 树不可解析；第 11.3 规划的 `scripts/spacepro-buffin-protocol.sh` 落地前需先明确该通用脚本的归属与同步方式。
5. **"18 个触碰 hello.ts 的破坏性提交"措辞略宽**：`git log --oneline 93ec8932..4dad1a83 -- packages/api/src/hello.ts` 恰好 18 个提交，但 `a3485220`（#420 连接延迟显示）触碰该文件却未 bump 协议常量（原文 4.3 表已自行标注"非破坏，未 bump"）；"版本跨度 25 个整数"对应 32−7=25 的差值，跳号 25–29 由 #538 squash/merge 承载的说明与历史一致。
6. **证据等级与未执行项**：按只读任务约束，我没有运行 Gradle/JVM 单测、`bun` 测试、lint 或任何构建，也未操作头显；"两轨 Android JVM 各 27 例全过、spatial p7 92/p32 93、lint 0 error、Codex 启动 9.17s/9.16s、真机双轨与 03:57 原位安装"目前是 PR 正文、`final-packages.json.localChecks` 与设备安装回执中的**声明/记录**；我核验了对应测试代码、清单、哈希、包名与断言方向，但测试是否全绿仍需实现者在可写分支按原文第 9 节复跑（原文第 12.8 条已如实声明此边界）。另：在两个 Buffin 仓的 `scripts/`、`apps/daemon`、`apps/desktop/src` 及 kit `scripts/` 中 grep `local.buffin.daemon`/`LaunchAgents`/`launchctl` 均未发现维护该 plist 的脚本，原文"plist 为仓外手工/代理创建、升级流程必须自行管理它"的判断成立。

**第二审总体结论**：本文的核心因果链——现网 `127.0.0.1:19514` 常驻栈为 93ec8932/protocol 7（健康自报、CLI 状态、进程、launchd、监听、启动日志、源码常量七重互证）；PR #569 的 p32 APK 由 Gradle 硬门在构建期保证协议 32，并在 Kotlin 运行期对 `protocolVersion` 与 `wireVersion` 做严格双校验、把 `protocol.versionMismatch` 精确映射为 `VERSION_MISMATCH`；p7 daemon 只有泛化 `validation.failed` 闸且全树不存在 `versionMismatch` 码——经独立命令复现全部成立。两轨加密线框同为 `WIRE_VERSION=2`，不兼容位于 tRPC 业务契约层；第 4.3 版本里程碑表与第 10.3 APK 哈希/包名清单精确可验；第 5–8、11 节设计所依赖的代码落点、文档锚点与桌面补救模型真实存在。未发现虚构的 SHA、文件、行号或测试断言；仅有上述时点漂移（19524 已被 Codex 隔离 p32 复核实例占用、PR updatedAt 推进）、个位数行号误差与一个 kit 脚本归属缺口，均不影响设计前提与推荐路线。
