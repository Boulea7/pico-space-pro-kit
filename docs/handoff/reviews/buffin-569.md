# PR #569 `buffin-ai/buffin`《feat(spatial): add a paired PICO Space Pro client》四份评审综合报告（Head `4dad1a83e1573f2dc3330d67d4d73a91e4ca3c24`）

- PR：https://github.com/buffin-ai/buffin/pull/569 ，状态 OPEN / MERGEABLE
- Head SHA：`4dad1a83e1573f2dc3330d67d4d73a91e4ca3c24`（分支 `feat/pico-space-pro-spatial-client`；base `main`，merge-base `3eba701cfada2023044d61903dbc4b4f86fa0c48`）
- 规模：185 个文件，约 +29,558 / −293；新增 `apps/pico-apk`（Kotlin/Compose，约 9k 行）与 `apps/spatial`（React 工作台，约 12k 行），并抽取共享 `packages/terminal-view`
- 综合来源：4 份独立评审（正确性跨层、UI/UX 实测、安全与隐私、意图/需求符合度）
- 整理日期：2026-12-04
- 抽查方式：对 head 精确 OID 的只读源码逐文件核对（与 `gh pr view` 返回的 `headRefOid` 一致），用 GitHub Files API 确认 185 个变更文件均含被引文件；完整 `gh pr diff` 因超过 GitHub 2 万行上限返回 406，故直接读 head 文件（均为该 PR 新增/修改内容）；对 OkHttp 4.12.0 缓存 jar 做了字节码反汇编验证。
- 标记约定：**【已核实】** 本次整理时直接在 head 代码、配置、字节码或 GitHub 元数据中确认；**【待核实】** 来自原评审的运行时测量或未在本次抽查中复跑的细节。
- 脱敏约定：局域网/Tailscale IP 示例一律写作 `<private-ip>`；QA 夹具设备名、序列号、APK 构建哈希前缀不录入；`127.0.0.1`/`localhost` 是协议常量，保留原文。

## 一句话结论

**需修改后再合并。** 这是一个架构真实、核心密码与 WebView 边界扎实、JS 侧 CI 全绿的生产级客户端，不需要重做；但存在 2 个阻断项（配对深链可被静默利用、出厂网络安全配置封死 LAN/Tailscale 明文直连）和 10 个主要问题（两处消息 ID 幂等缺口、中文枚举泄漏、配对引导缺失、Android 无 CI 门禁等），修复路径明确、改动集中，按文末顺序完成并补测后可达到合并标准。

计数：**阻断 2 项；主要 10 项；次要/细节 28 项（合并去重、按文件分组）**。另有 2 处评审判断经本次抽查证伪或修正，见文末附录。

---

## 一、阻断项（合并前必须修复）

### Z1. `buffin://pair` 深链与导出 Intent 可在无用户确认下把头显静默登记到攻击者守护进程 【已核实】

四份评审交叉命中（意图评审判 Blocker B1；安全评审 Major M1；正确性评审 Minor #5；UI/UX 评审未覆盖原生入口）。本次抽查完整确认了调用链。

事实链（head 代码）：

1. `apps/pico-apk/app/src/main/AndroidManifest.xml`：`LaunchActivity` 为 `android:exported="true"`，同时注册两个入口：
   - `VIEW` + `DEFAULT` + `BROWSABLE`，`scheme="buffin"`、`host="pair"`（即 `buffin://pair#offer=…`）；
   - 自定义 action `dev.buffin.spatial.PAIR_STAGED`。
2. `apps/pico-apk/app/src/main/java/dev/buffin/spatial/platform/LaunchActivity.kt:40-49`：`onCreate`/`onNewIntent` 对每个 intent 调 `handlePairingIntent`；只有 `PAIR_STAGED` 走私有缓存文件通道，其余一律 `state.handleIncomingIntent(intent)`，中间没有任何确认界面。
3. `apps/pico-apk/app/src/main/java/dev/buffin/spatial/state/SpatialSessionState.kt:210-223`：`handleIncomingIntent` 先取 `intent.dataString` 中 `buffin://` URI，取不到再读**未在任何一方工具中使用的 string extra `buffin_pair_uri`**（常量定义于 `:57`）；按 `rawUri.hashCode()` 去重后立即调用 `pairWithInput(rawInput = rawUri, …)`，`replaceExisting` 用默认值 `false`。该方法 KDoc 原文即 "Silently redeems a pairing offer … persists credentials in AndroidKeyStore, and connects live."
4. `SpatialSessionState.kt:248-317`：`pairWithInput` 直接进入 `connectionManager.pairWithInput`，解析 offer、竞速路由、执行 `pairing.claim`，并把 offer 自带的叶子证书 SPKI 钉入 Keystore 金库；全过程只有 "Pairing with Buffin daemon" / "Paired with …" 瞬时状态文案，没有对话框、没有指纹展示、没有二次点击。
5. offer 是自包含能力：攻击者可运行自己的守护进程（自己的叶子证书、可达路由、自己知道的 `pairingSecret`），客户端会校验语法并 pin 证书，但从不向人确认身份。

缓解边界（同样已核实）：

- 已存在不同 SPKI 的登记时，`BuffinConnectionManager`（约 `:193-208`）抛 `ReplacementRequired`，深链路径不设 `replaceExisting=true`，因此**不能静默替换已配对设备**；替换只能走应用内 Replace 表单或 debuggable 构建的 `run-as` 暂存文件。
- 攻击窗口是全新安装或用户执行过 "Forget/Change computer" 之后的首次配对——恰好是本 PR 主入口和产品文档第 2 步（"Open the resulting link on the headset"）。
- 利用面有两个：头显浏览器中的恶意网页可经 `BROWSABLE` filter 导航到该 scheme（或 QR/NFC 载荷）；设备上任何已安装应用可向 exported activity 发显式 intent 并携带 `buffin_pair_uri` extra，连 intent-filter 匹配和浏览器确认都不需要。

后果：头显静默连上攻击者 Mac，工作台列出的项目/会话、用户输入、听写文本、审批卡、输入请求、diff 与终端全部流向攻击者主机，攻击者还可伪造 agent 回复与审批。受害者 Mac 数据不会被外传（受害者守护进程从未被联系），但头显侧已完全处于攻击者控制下；此后用户用官方 `buffin pair` 反而得到 `ReplacementRequired`，增加恢复困惑。

修复要求（详见修复顺序第 1 步）：

- intent/深链来源的 offer 先解析、进入"待确认"状态，弹出原生确认页或转交 Web 配对卡：展示电脑名、路由主机（脱敏后如 `<private-ip>:<port>`）、叶子证书 SPKI SHA-256 指纹（分组显示）、证书主体/颁发者；用户点击"配对此电脑"后才允许 `pairWithInput`/claim。
- 删除 `buffin_pair_uri` intent-extra 分支，或把它限制为仅 `PAIR_STAGED` 私有缓存通道（`cacheDir/spacepro-pairing.json`，仅应用自身或 debuggable 下 `run-as` 可写；一方脚本 `scripts/spacepro-auto-pair.mjs` 走的正是这条通道）。
- 对 intent 触发的配对加进程内频控；在 Connection sheet 常驻展示已配对 SPKI 指纹，供用户与 Mac 端 `buffin pair` 输出比对。
- 补测试：`VIEW buffin://pair` intent 在未经确认时不得产生登记（JVM/Robolectric 测试即可，把确认门做成可注入）。

### Z2. 出厂网络安全配置全局禁止明文，E2EE 载波的 LAN/Tailscale `ws://` 直连在真机必被 OkHttp 拒绝 【已核实】

正确性评审 Major #1。意图评审 Nit N6 中有一句"OkHttp does not enforce the Android NSC for its own sockets"，本次经字节码验证该说法**不成立**，Z2 成立。

证据链：

1. `apps/pico-apk/app/src/main/res/xml/network_security_config.xml`：`base-config cleartextTrafficPermitted="false"`，仅对 `127.0.0.1`、`localhost` 开明文（`includeSubdomains="false"`）；`AndroidManifest.xml` 的 `<application android:networkSecurityConfig="@xml/network_security_config">` 引用它；`apps/pico-apk` 下不存在 debug/release 覆盖配置或第二个 manifest 源集。
2. 直连载波 `apps/pico-apk/app/src/main/java/dev/buffin/spatial/e2ee/BuffinE2eeTunnel.kt:102-121` 使用 `directHttpClient`（OkHttp `com.squareup.okhttp3:okhttp:4.12.0`，见 `app/build.gradle.kts:103`），拨号 URL 为 `ws://<route-host>/e2ee/<channel>`（`:141-144`）。该 client 只为外层 TLS 情况安装 trust-all `SSLSocketFactory` 与放行所有主机名的 verifier（注释明确身份由内层 pinned TLS-1.3/SPKI 保证）；这**不绕过** Android 平台明文策略。
3. 本次反汇编 Gradle 缓存中的 `okhttp-4.12.0.jar` 确认：
   - `okhttp3/internal/connection/RealConnection.class` 在建连前调用 `Platform.get().isCleartextTrafficPermitted(host)`，返回 false 时构造 `RouteException(UnknownServiceException("CLEARTEXT communication to <host> not permitted by network security policy"))` 并抛出（字节码常量串与分支已核对）；
   - `okhttp3/internal/platform/AndroidPlatform.class` 的 `isCleartextTrafficPermitted(String)` 在 `SDK_INT >= 24` 直接调用 `android.security.NetworkSecurityPolicy.getInstance().isCleartextTrafficPermitted(host)`。本项目 `minSdk = targetSdk = 35`，必走按主机判定路径；
   - 宿主 JVM 上的 `Platform` 默认实现恒返回 `true`，所以 27 个 JVM 单元测试与 CI 永远看不到此拦截。
4. 路由确实会广告为非环回明文：`apps/daemon/src/services/daemon-routes.ts:60-86` 在通配绑定下把每个非环回、非链路本地网卡地址生成 `ws://<address>:<port>`；`packages/api/src/local-daemon/index.ts:189-192` 的 `isPublishableRoute` 对任何非环回主机（局域网 `<private-ip>`、Tailscale `100.x` 段，均脱敏为 `<private-ip>`）返回 true；`apps/cli/src/commands/pair.ts:116-125` 的 `relayForLink` 发现任一 publishable 直连路由就跳过 relay 注册。
5. Kotlin 侧 `PairingOfferParser.normalizeDirectOrigin`（约 `:355-374`）明确允许任意主机的 `ws://`；`ParsedPairingPayload.dialRoutes`（约 `:75-101`）还总是追加 `ws://127.0.0.1:19514` 兜底候选——该端口只有在 `adb reverse tcp:19514` 时由 Mac 守护进程提供；APK 自身的 WebView 桥监听的是随机环回端口，不是 19514。

失败场景：Mac 与头显在同一 Wi-Fi/LAN 或同一 Tailscale 网络，守护进程通配绑定（或配置了 `directUrls`），未配置 relay，也没有 USB/adb reverse。用户按 `docs/user/pico-space-pro.md` 第 1–2 步在 Mac 运行 `buffin pair` 并在头显打开链接：

- LAN/Tailscale 候选被 OkHttp 以 NSC 策略异常瞬间拒绝（路由竞速 `BuffinRouteRacer`/`BuffinPairingClient.kt:25-79` 会把它记为失败）；
- `ws://127.0.0.1:19514` 候选在头显上无监听，连接被拒；
- offer 中没有 relay（CLI 因存在 publishable 路由而未注册）；
- 全部候选失败，配对报 "Pairing failed."。

即使 relay 或环回候选最终胜出掩盖了问题，PR 专门构建、竞速并在注释中说明的 LAN/Tailscale 直连故障转移类（`BuffinConnectionManager.buildCandidateRoutes` 约 `:385-402`）在出厂 APK 上是死路，每条通道还白付一次必败尝试。PR 正文的真机证据只覆盖 ADB 转发环回与 relay/Chromium 层级；用户文档明确写"配对链接使用网络地址或 relay"，同网直连是文档承诺路径。UI/UX 评审的 head 生产包实测跑在桌面 Chromium 中，同样不经过 Android NSC。

不受影响的路径（因此不是整个 PR 不可用）：relay 路由是 `wss://`（TLS，不受明文策略限制）；`adb reverse` 环回命中 `127.0.0.1` 白名单；Mac 仅本地监听时 `buffin pair` 默认会注册 relay。这也是原正确性评审将其列为 Major 而非 Blocker 的原因；但对"同 Wi-Fi 直连"这一最自然的用户部署形态，它是确定性的功能阻断。

修复要求：

- NSC 的 domain-config 无法表达私网段/CIDR，而直连主机由 offer 动态提供，逐主机枚举不可行。可选方案（建议第 2 步与负责人确认产品取向）：
  1. 为 E2EE 载波使用独立的网络安全配置并允许其明文直连，配置注释写明"每条明文 OkHttp 连接外层虽为 ws，内层是 pinned TLS-1.3/SPKI 的 Buffin 线协议，身份边界在内层"；WebView 网络面继续由 `SpatialWebPolicy` 资产/导航拦截、严格 CSP 与环回桥 token 独立约束（也可给 WebView 进程/网络栈单独配置）；
  2. 或让非环回直连默认升级为 `wss://`（守护进程直连监听提供 TLS），或在检测到非环回 `ws://` 时强制走 relay 注册；
  3. 同步修正 `PairingOfferParser`/相关注释中"OkHttp 自行处理明文"的错误前提。
- 补测试：合并 manifest 配置下的策略测试（Robolectric 或配置断言 + 生产 OkHttp 客户端拨 `ws://<private-ip>` 的测试），先复现 CLEARTEXT 拒绝再验证修复；有条件时在真机/模拟器跑通四条路径：同 LAN 直连（无 relay、无 adb）、Tailscale、relay `wss`、adb reverse 环回，并检查 logcat 无 NSC 异常。

---

## 二、主要问题

### M1. Task 标签页"新建任务 + 首条消息"每次调用都新生成 messageId，失败后无稳定重试，违背 PR 正文承诺 【已核实】

- PR 正文明确承诺："If delivery of a first message is unconfirmed, retry uses the same session and message ID." 该承诺只在 Agent 启动向导路径实现：`apps/spatial/src/model/agent-launch.ts:192-200` 只 mint 一次 `messageId`，发送失败返回 `{ status:'prompt-failed', taskId, sessionId, messageId }`，`apps/spatial/src/components/AgentLaunchPanel.tsx:471-489,570-597` 的 `retryFirstMessage` 用同一 id 重发。
- Task 标签页路径不同：`apps/spatial/src/components/CreateOrImportSheet.tsx:325-339` 的 `NewTaskFormTab` 在非向导模式（`forAgent=false`）下提供 Provider 选择与可选首条消息；提交经 `handleSubmit`（`:285-310`）→ `props.onCreateTask` → `apps/spatial/src/model/use-workbench-mutations.ts:132-160` 的 `createTask`，其中 `await live.submitMessage(sessionId, prompt)`（`:148-155`）**不传 messageId**；`agent-launch.ts:173-176` 的默认参数 `messageId = mintMessageId()` 每次调用生成新 UUID。
- prompt 发送失败被局部 catch 成通用 `error.sendMessageFailed` 通知（`use-workbench-mutations.ts:152-154`），`createTask` 仍返回 `{ taskId, sessionId }`；控制器 `apps/spatial/src/model/use-workbench.ts:438-447` 随即 `selectTask` 并切到 session 标签；`CreateOrImportSheet.tsx:738-745` 在普通 Task 流程（`returnProject === undefined`）直接 `props.onClose()`，表单卸载，`initialPrompt` 草稿与 messageId 一并丢失。
- 守护进程幂等只认重复业务 `messageId`：`apps/daemon/src/agent/message-queue.ts:262-264` 的 `resentAnswer` 对同一 messageId 返回原结果。`apps/spatial/tests/` 中没有任何测试引用 `initialPrompt`（本次 grep 为空），`createTask` 测试只覆盖守护进程建任务、不带 prompt。

后果：守护进程已接纳首条消息并启动 agent，但 tRPC 确认在隧道/桥重连或路由切换窗口丢失（正是本 PR 多路由重连要应对的窗口）；用户看到发送失败后重开表单、重写 prompt 再提交，第二次是新 messageId，幂等不命中，首轮入队两次——两个 agent 运行，产生重复副作用（启动的 CLI、文件改动、token 花费）。

修复：为每次"建任务意图" mint 一个 `messageId`（加入 `CreateTaskParams` 或在 `createTask` 内发送前 mint），调用 `live.submitMessage(sessionId, prompt, messageId)`；prompt 失败时返回携带 `{ taskId, sessionId, messageId, prompt }` 的 `promptFailed` 回执，让 sheet/会话提供复用同一 id 的重试（直接复用 AgentLaunchPanel 的待决回执 UI）；补测试断言 prompt 以固定 id 提交、被拒确认后的重试调用同一 id。

### M2. 会话输入框每次发送也新生成 messageId，保留草稿的手动重发可重复入队 【已核实】

- `apps/spatial/src/model/use-workbench-mutations.ts:86-97` 的 `submitMessage(sessionId, text)` 直接 `live.submitMessage(sessionId, trimmed)`，无 id 透传；`AgentComposer.tsx:149-156` 仅在 `onSubmit` 返回 ok 且草稿未变时清空，失败保留文本供手动重发；每次 Send 都走到 `agent-launch.ts:173` 的默认 mint。
- 与 M1 同一幂等缺口：传输层不重试 mutation，守护进程只对重复 messageId 去重；spatial 客户端没有桌面端那样的 outbox（对照 `apps/desktop/src/renderer/runtime/outbox/outbox.ts:121` 与 `apps/desktop/src/renderer/runtime/launch/coordinator.ts:371` 的稳定 id + outbox 模型）。
- 附带 UI 问题：`AgentComposer.tsx:88` 的发送按钮在 `(!isRunning || !draftEmpty)` 时显示，保留的非空草稿与运行中回合并存时 Send 控件仍可用。

后果：桥/隧道在守护进程已接纳回合后断开（路由切换、adb 抖动、Wi-Fi 变化），mutation 拒绝、草稿保留；用户再点 Send 得到新 messageId，若首轮已落地则同一 prompt 进两次、agent 跑两遍。

修复：每次发送意图在发送开始时 mint 稳定 `messageId`，与草稿一起保留到复制消息出现或收到 daemon 的 resent 回执；`WorkbenchMutations.submitMessage(sessionId, text, messageId?)` 透传；最小实现可做按会话的待决 id 表，中期对齐桌面 outbox；补"发送失败→重试复用同一 id"测试。

### M3. 中文默认界面在审批、工具、边界行、差异等最高关注位置直出英文状态枚举 【已核实】

- `apps/spatial/src/components/ApprovalCard.tsx:74` 徽章直接渲染 `{part.status}`（`pending/approved/denied/cancelled/sendFailed`）；`:116` `t('approval.resolved', { status: part.status })` 把原始枚举插进中文，形成"已处理：approved"。
- `apps/spatial/src/components/SessionStepCard.tsx:146` 工具徽章渲染 `running|completed|failed`；`:167-172` 用户侧部分硬编码英文模板（`[carry] …`、`Skill: …`、`Attached image (…)`）；`:183-197` 边界摘要硬编码 `Command …: …`、`Context compacted (…)`、`Model switched: … -> …`、`Agent segment #…` 等。
- `apps/spatial/src/components/DiffReviewView.tsx:190` 的 `t('diff.nonText', { kind: file.contentKind, status: file.status })` 插值原始 `contentKind/status`，中文下出现"非文本差异（image）· added"。
- 语言包已存在 `status.running/waiting/…` 与审批结果键但未接线；`apps/spatial/src/__tests__/spatial-v2.test.ts:588` 甚至锁定了原始 `status:'approved'` 插值。

后果：中文用户在安全关键的审批卡上看到琥珀色 `pending` 徽章和"已处理：approved"；长会话（PR 自带 120 消息夹具会触发压缩边界）持续出现英文行。这直接削弱"首次打开即简体中文"的产品要求，且发生在信任与决策位置。UI/UX 评审在 head 生产包中文截图中实测到上述现象（截图在评审临时目录，未入库）。

修复：建立枚举→中文映射（审批状态、工具状态、diff kind/status、各类边界摘要），复用现有 `status.*` 并在 `zh-Hans/common.json`/`en/common.json` 补键，全部走 `t()`；更新 `spatial-v2.test.ts` 断言本地化输出；i18n parity 测试会自动覆盖新键。

### M4. 面向用户的错误文案要求用户运行 QA 专用仓库脚本 【已核实】

- `apps/spatial/src/locales/zh-Hans/common.json:209` 与 `en/common.json:209` 的 `error.localPairingRequired` 中文原文含"请在 Mac 上运行 `./scripts/spacepro-auto-pair.sh`，或在下方粘贴 `buffin pair` 配对链接…"。
- 该键由 `apps/spatial/src/model/use-connection.ts:375` 在原生宿主重连未触发时设置，经 `apps/spatial/src/components/EmptyConnectCard.tsx:114-118` 的错误告警渲染。
- `scripts/spacepro-auto-pair.sh`/`.mjs` 是源码检出 + ADB + debuggable APK 的 QA  provisioning 工具，只在 `skills/buffin-spacepro/SKILL.md` 与 `apps/pico-apk/README.md` 记载；正式产品流程是 `buffin pair`（`docs/user/pico-space-pro.md`）。

后果：已安装正式版 Buffin 的用户在桥重连失败落到连接卡时，照文案在 Mac 终端执行脚本会得到 "no such file"，首次恢复走进死路；同时把内部仓库布局泄漏进出货 UI。

修复：该键只保留产品流程，例如"请在 Mac 终端运行 `buffin pair`，把生成的配对链接粘贴到下方。"；auto-pair 脚本的说明留在开发者文档与 QA 技能，不进 locale 包。

### M5. 首次配对卡片没有给出可执行的 `buffin pair` 操作步骤 【已核实】

- `apps/spatial/src/components/EmptyConnectCard.tsx:40-53` 的提示行只有 `connect.pairingHint`（中文："在电脑上的 Buffin 中获取配对链接。"）加一个"重新查找"按钮；`:119-141` 的"使用配对链接"折叠区里只有 `PairingLinkField` 与提交按钮，没有任何"在哪、怎么获取链接"的步骤。
- 整个 web 包内唯一出现的具体命令是 M4 那条 QA 脚本；权威步骤只存在于 `docs/user/pico-space-pro.md`，头显 UI 内不可达。UI/UX 评审用 head 生产包截图确认了中文卡片的实际呈现。

后果：非技术用户（本产品的目标人设）打开应用看到"粘贴 Buffin 配对链接"却不知道要在 Mac 终端运行 `buffin pair`，配对这一唯一入口卡住首用。

修复：在配对折叠区内加简短编号步骤（Mac 打开终端 → 运行 `buffin pair` → 复制链接 → 粘贴到此处，或直接在头显打开链接）；与 B5 的链接框显隐切换一起做。

### M6. Session Settings 对话框使用 44px 触控目标，低于 PR 自身 56px token 与原生 60dp 标准 【代码已核实；构建产物实测值为原评审测量，待核实】

- `apps/spatial/src/components/session-settings.css:2`（trigger `min-block-size:44px`）、`:35-36`（关闭按钮 44）、`:56`（select/input `min-block-size:44px`，特异性高于 `.field-input` 的 56px）、`:81`（清复选框行 44）、`:118`（底部 Save 按钮 44）。
- 设计 token `--hit-min:56px`（`apps/spatial/src/styles/tokens.css:71`）；原生侧 `BuffinSpatialMetrics.HitTargetMin = 60.dp` 且有 `SpatialErgonomicsSpecTest.kt:13` 守卫，但该测试只检查 Kotlin 常量，不覆盖 Web 对话框。UI/UX 评审在构建产物中实测 Save 计算高度 44px、trigger/close 因 CSS 加载顺序侥幸为 56px（该浏览器测量本次未复跑）。
- 对照：启动向导的 provider 卡与 `.agent-launch-panel .field-input` 为 60–74px，主界面 rail 行 62px、图标按钮 56px。

后果： gaze+pinch 用户在 3D 移动面板里操作会话设置的 Save/模型/effort 控件时命中目标小于项目自定地板，是主界面中唯一的系统性例外。

修复：删除 44px 覆盖，让 `.ctrl-btn`/`.field-input` 提供 56–60px，或显式改用 `var(--hit-min)`/60px；复选框行与关闭按钮同步；可加一个针对 CSS 关键尺寸的轻量断言或在 UI 走查清单中固定。

### M7. 整个 Android/Kotlin 客户端（含自研 E2EE 线协议与加密栈）没有任何 CI 门禁 【已核实】

- `.github/workflows/` 下 `ci.yml`、`pr.yml`、`report-red.yml`、`tunnel-runtime.yml`、`windows.yml`、`issue-language.yml` 中 grep 不到 `android`/`gradle`/`pico`/`assembleDebug`（本次为空）；本 PR 的 185 个文件不含任何 workflow 改动。
- 绿色 CI run 47187081621 覆盖 JS/TS 分片、浏览器分片、lint 与 Merge gate；Kotlin 的 27 个 `@Test`、`lintDebug`、`assembleDebug/Release` 全部是作者本地手动执行（PR 正文如实陈述）。`app/build.gradle.kts:10-13` 在配置期读取 `packages/api/src/hello.ts` 断言 `daemonProtocol == 32` 是好的防漂移 tripwire，但只有有人跑 Gradle 才生效。

后果：后续对 `packages/api` 协议帧、Kotlin 代码或依赖的改动可以带着绿色 Merge gate 合入 main，APK 直到下次本地构建或真机测试才发现损坏；`BuffinWireCodec`/`BuffinE2eeTunnel` 这类协议关键、安全敏感代码与守护进程的漂移没有自动信号。

修复：新增 CI job（Ubuntu、JDK 21、Android SDK 35 + Build Tools 35.0.0，确保 PICO/Volcengine Maven 镜像可达）：先 `bun install && bun run build:spatial`，再 `cd apps/pico-apk && ./gradlew :app:testDebugUnitTest :app:lintDebug :app:assembleDebug`（最好加 `assembleRelease`），设为必需 Merge 检查；至少对触碰 `apps/pico-apk/**` 或 `packages/api/src/**` 的 PR 跑 JVM 测试与 Kotlin 编译。Z2 的 Robolectric/策略测试也挂在这个 job 里。

### M8. Web 工作台挂载被原生 topology 订阅的 CONNECTED 状态门控，Kotlin 第二套 `model.sync` 实现故障会拖垮整个主 UI 【已核实】

- `apps/spatial/src/model/use-connection.ts:138-143` 的 `isBridgeAttachable` 要求原生 bridge phase 为 `CONNECTED` 或 `RECONNECTING`，且 `bridgeReady`、`bridgeBaseUrl`、`bridgeToken` 齐全。
- phase 由 `apps/pico-apk/.../state/SpatialSessionState.kt:557-588` 的 `onTopologyConnectionChanged` 产生，而该回调只在 `BuffinTopologySyncClient` 自己完成 `daemon.hello` 与订阅建立后（`BuffinTopologySyncClient.kt:584-591`）才报 true。
- Web 自己的 `@buffin/client` tRPC 通道走 `BuffinLocalBridgeServer`，是独立的隧道协商（`apps/spatial/src/model/daemon-adapter.ts:327-352`），不依赖 topology 环。

后果：Kotlin topology 订阅是 `model.sync` 帧的第二套独立实现；一旦其订阅帧协议漂移、重连环缺陷或 reducer 异常导致 phase 停在 `ERROR`，`applyNativeBridge` 会 dispose Web 句柄，整个工作台停在连接/错误卡——尽管桥本身完全可以服务 UI。3D 拓扑体积本应是独立消费者。

修复：只要 `bridgeReady && bridgeBaseUrl && bridgeToken && enrolled` 就挂载 Web tRPC 句柄，工作台连接状态由 Web 客户端自己的协商决定；`BuffinTopologySyncClient`/3D 体积的连接失败只影响拓扑面，不再阻塞主工作台。

### M9. PR 内唯一的头显视觉证据是两张 protocol-7 旧英文截图，缺少当前 head（protocol 32、中文默认）的真机截图或视频 【已核实】

- 本次在 head 检出比对 git blob：`docs/assets/pico-space-pro/composer.png`（HEAD blob 前缀 `ad715dcc…`）与 `paired.png`（`14f3d055…`）和提交 `61de2ae301be8bdeadf65d101278e55651e597f7`（PR 正文钉的图片链接提交，也是最后触碰该目录的提交）中的 blob 完全相同。
- PR 正文 "Headset evidence" 一节自己说明这两张图来自更早的 protocol 7 兼容修订（`136430eb…`）的物理机运行；`docs/user/pico-space-pro.md:41` 也写明"The screenshots show a PICO Space Pro paired with a protocol 7 Mac."。图中是英文 UI 与 QA 夹具问答流量（夹具设备名/标识已按脱敏要求不录）。
- `apps/pico-apk/vibelab.yaml:12` 为 `videos: []`；PR 185 个文件中没有任何当前 head 的截图/录屏媒体。正文关于 12 月 4 日 protocol-32 包的物理机结论（安装、升级、12 轮/120 消息夹具、PTY 回显等）只有散文与 APK SHA 前缀。
- 公平记录：作者已在 PR 正文明确标注旧图历史属性；UI/UX 评审用 head 生产 bundle 在无头 Chromium 中实测了中文连接卡、启动向导、会话、设置、拓扑、diff、终端并跑通真实 PTY，当前 UI 缺陷（旧图里的缺图标/占位条）在 head 不存在。

后果：评审者或负责人若依据"真机证据"合并，看到的是旧协议、英文、且含已修复视觉瑕疵的构建；被评审的 head（protocol 32、中文默认、大量新界面）没有任何视觉证据；商店清单也没有视频。

修复：补 `4dad1a8` 或之后构建的物理 PICO Space Pro 中文截图/短录屏：连接卡（含配对步骤）、Start agent 向导、含审批的中文会话、会话设置、3D 拓扑、diff 窗口、独立终端窗口与 Take-over；caption 注明 APK SHA 前缀与协议版本；旧两张图保留但在 PR 与文档中明确标为"历史 protocol-7 证据"。

### M10. 标准 APK 不含各 agent 真实品牌图标，全部渲染为字母头像；文档记载的私有图标注入路径又被 WebView 资产策略拦截 【已核实】

- `apps/spatial/src/components/ProviderIdentity.tsx:18-37,52-73`：标准/CI 构建中 `RuntimePortrait` 拿不到注入 artwork 时渲染 `initials(name)`（如 CC、CO）；`builtInNames` 只映射 `builtin-claude-code`→Claude Code、`builtin-codex`→Codex 两个显示名，没有 glyph。
- `apps/spatial/src/model/provider-art.ts:9-12`：真实图片只在页面存在 `<meta name="buffin-provider-art">` 摘要映射时请求 `./provider-art/<sha256>.png`；该 meta 与图片由 `apps/pico-apk/scripts/prepare-private-provider-art.swift` 和 `scripts/private-provider-art.init.gradle` 在机器本地从已安装 macOS 应用提取、注入到私有 APK，第三方图片字节不进 Git/标准包（PR 正文已披露这一取舍）。
- 但 `apps/pico-apk/app/src/main/java/dev/buffin/spatial/bridge/SpatialWebPolicy.kt:31-38` 的资产段白名单只有首段 `assets`、`icons`、`models`；私有脚本把图写到 `assets/spatial-web/provider-art/`（`prepare-private-provider-art.swift:119-127`），URL 首段为 `provider-art` → 策略返回 DENIED → WebView 403（`BuffinSpatialWebView.kt:289-307`）→ `ProviderIdentity.tsx:60-72` 的 `onError` 静默回退首字母。`SpatialWebPolicyTest.kt:22-24` 只断言标准目录。即文档 `apps/pico-apk/README.md:26-39` 记载的可选私有图标 APK 功能在当前策略下不工作。
- 桌面端已随仓发布 vendor glyph：`apps/desktop/src/renderer/components/ui/brand-icons.tsx`、`entities/agent/agent-runtime-brand.ts`，并依赖 `@lobehub/icons` 5.14.0（MIT）；`ProviderIdentity.sources.md` 自己也记录了这一点。

后果：头显的 Start-agent 列表、会话标题、导入表、导航行里所有运行时都是难以区分的字母块，产品观感像原型；负责人"复用每个项目自己的图标"的要求在标准交付物中未满足，唯一高保真路径还是每台机器重建的私有 debug 包且当前被策略挡死。

修复：把桌面的运行时 glyph 映射抽成共享包或给 `apps/spatial` 引入 `@lobehub/icons`，对内置 provider id 渲染真实 SVG（沿用桌面的商标/署名处理），未知/用户配置运行时保留首字母兜底；同时把 `provider-art` 加入 `SpatialWebPolicy` 允许段（文件名是 64 位 hex + `.png`，已受 `assetSegment` 约束），补 `provider-art/<sha>.png` 允许、`provider-art/../x` 拒绝的策略测试。若法务判定不能再分发 vendor 图标，应在 PR/验收记录中把"标准包字母头像"明确记为对该需求的范围决定，而不是静默交付。

---

## 三、次要问题与细节（合并去重，按文件分组）

### A. `apps/pico-apk`（Kotlin / Android 资源 / Gradle）

- **A1. 环回桥服务器缺超时、并发上限，`/health` 无鉴权且 CORS 反射环回 Origin，WS 升级不校验 Origin，预认证先分配大帧**【已核实】。`e2ee/BuffinLocalBridgeServer.kt`：接受循环 `:71-82` 为每个 socket 起无界协程，全模块 grep 不到任何 `soTimeout`；`/health`（`:114-132`）无 token 返回 `enrolled`、`daemonId`、`activeRouteKind`、`loopbackReachable`（响应体本次已核对）；`resolveCorsOrigin`（`:351-359`）原样反射任意 `http://127.0.0.1:*`/`http://localhost:*`；WS 升级（`:134-161`）不检查 Origin；`readWsMessage` 在首帧凭证校验（`:510-539` 常量时间比对 256-bit 桥 token 并替换为真实设备 token）之前按声明分配载荷，线协议预算 `BuffinWireCodec.kt:97` 为 32 MiB。数据面认证是强的，这不是认证绕过；但 Android 环回对所有 UID 共享，恶意本地应用可扫描临时端口、空闲占连接耗 FD/调度、轮询 `/health` 获知配对状态与 daemonId、用大声明帧制造内存压力；持有环回端口的恶意网页还能跨域读 `/health`。修复：设 `soTimeout`（首帧/头读取 15–30s，已建 WS 泵用自身存活检测）、信号量限并发并立即关闭超额连接、`/health` 只回 `{"ok":true}` 或要求桥 token（注意 Web 与原生探针访问的是 Mac 守护进程 `127.0.0.1:19514/health`，不是桥临时端口）、Origin/CORS 白名单仅 `https://appassets.androidplatform.net`（合法 WebView WS 必带该 Origin）、收紧预认证帧大小并加认证期限。（合并正确性 #6、安全 m1、意图 N3）
- **A2. 控制器 Back 手势被原生回调无条件消费：顶层无 modal 时 Back 无效，会话设置等新弹窗不响应**【已核实】。`ui/BuffinMainCockpit.kt:61-91` 注册 `OnBackInvokedCallback` 后只 `evaluateJavascript("window.dispatchEvent(new CustomEvent('buffin:back'))")`，回调不回报 JS 是否处理；`apps/spatial/src/App.tsx:49-63` 的 `useNativeBackDismiss` 只在 `createTab !== null` 或 `connectionOpen` 时关闭对应 sheet；`SessionSettingsPanel.tsx:228-237` 只响应 dialog 的 Escape/onCancel 与 X 按钮，不监听 `buffin:back`；diff 独立窗口 `BuffinDiffWindow.kt` 没有 Back 回调。后果：主座舱无弹窗时 Y/B Back 派发的是 no-op 事件且系统默认返回被注册回调抑制，用户无法用控制器退出应用；会话设置打开时只能精确捏 56px X。修复：JS 处理器把是否消费写入 `window.__buffinBackHandled`，原生 `evaluateJavascript` 回调读取后决定 `activity.onBackPressed()`/注销回调；或维护 modal 关闭栈，让最上层对话框（含 Session Settings）订阅 `buffin:back`；Back 回调仅在有 sheet 时注册。（合并正确性 #7、UIUX m3）
- **A3. 语音听写在 WebView 销毁、重载或导航时不停止原生采集，麦克风与死 WebView 被闭包保活**【已核实】。`ui/BuffinSpatialWebView.kt:122-138` 的 `DisposableEffect.onDispose` 只 clear document、`detachWebView`、`stopLoading`、`destroy`，没有停语音；`:179-184` `onPageStarted` → `detachDocument`；`state/SpatialSessionState.kt:394-399` 的 `detachWebView` 只丢 WeakReference；TS 侧 `apps/spatial/src/spatial/document-host.ts:107-116` 的 `pagehide` 只 reject 排队命令，不调用 `stopVoiceDictation`。`bridge/VoiceDictationController.kt` 是全局单 Capture，资源只在 app shutdown 的 `release()`（`SpatialSessionState.kt:549-555`）释放；Capture 的 deliver 闭包持有原 `JavaScriptReplyProxy` 与 WebView，虽有 `document.current === sender` 守卫（`BuffinSpatialWebView.kt:276-281`）丢弃导航后的转录，但 `SpeechRecognizer`/`AudioRecord` 不取消。后果：听写中页面重载（含加载失败重试）或关闭 diff 容器后，麦克风指示持续数秒，销毁的 WebView 被闭包保留，说出的文本静默丢失。修复：在 `detachWebView`/WebView `onDispose` 按所属容器停止对应 capture（当前全局单例下 `voiceController.stopAll()` 即可），并在 shim 的 `pagehide` 调 `stopNativeVoiceDictation(activeRequestId)`。（正确性 #4）
- **A4. 语音权限被拒后显示通用失败文案而非权限引导**【已核实】。Kotlin 侧 `VoiceDictationController.kt:67,85,347` 明确发出 `record_audio_permission_required`/`record_audio_permission_denied` 错误码；TS `apps/spatial/src/model/use-voice-dictation.ts:71-74,104-105` 的 `VOICE_ERROR_BY_TYPE` 把所有 `type:'error'` 一律映射 `error.voiceFailed`，只有前置 `permission_required` 事件用 `error.voicePermissionRequired`。后果：用户在系统麦克风弹窗点拒绝后，横幅只说"语音识别未能完成，请重试"，重试再次失败。修复：`applyNativeVoiceEvent` 检查 `event.error` 中的权限码并映射 `error.voicePermissionRequired`，提供重新请求入口（原生已有 `registerPermissionRequester` 与 `onAudioPermissionResult` 链路）。（UIUX m7）
- **A5. 语音识别依赖系统 SpeechRecognizer，可能由厂商/云端服务处理音频，产品内无隐私说明**【机制已核实；文案为建议】。`VoiceDictationController.kt:211-232` 用默认 recognition service（`AndroidManifest.xml:10-15` 声明 `RECORD_AUDIO` 与 RecognitionService queries）；Buffin 自身不发送音频，转录只回原文档，`AudioRecord` 兜底只做本地 RMS；但 PICO OS 上的识别服务可能是云 ASR。建议在听写 UI 与 `docs/user/pico-space-pro.md` 加一行说明（识别由头显系统语音服务完成、可能使用网络），并在 `vibelab.yaml` 元数据披露麦克风/语音处理。（安全 n3）
- **A6. `BuffinTopologySyncClient.start()` 并发调用可孤儿化订阅循环**【代码结构已核实；竞态后果为分析】。`e2ee/BuffinTopologySyncClient.kt:470-502`：`start()` 先调 `stop(clearModel=false)` 再无同步地 `loopJob = scope.launch { … }`；`stop()` 取消当前 `loopJob` 并置空。`start()` 的调用点分散在 `SpatialSessionState.initialize`（约 `:191`）、配对成功（`:293`）、`reconnect()`（`:337`）、`checkEnrollment`（`:230`）等多个 IO 协程/回调。两个重叠 start 的交错可使第一个 job 引用被第二个赋值覆盖、且其取消发生在赋值之前，导致旧循环带着自己的 TRPC 隧道与三个订阅继续运行到进程结束（其 `finally` 只在自身 job 被取消时释放隧道）。后果是 `model.sync`/`agent.signals` 流量翻倍、多占隧道；reducer 同步、图不可变，无数据损坏，影响有限。修复：用 Mutex 或单 supervisor + 代际 token 串行化，替换前 cancel-and-join 旧循环。（正确性 #8）
- **A7. 配对 intent 去重用 32 位 `hashCode()`**【已核实】。`SpatialSessionState.kt:89,216-218` 存 `rawUri.hashCode()`，仅在 forget（约 `:346`）清除；两个不同 offer 哈希碰撞会静默丢弃第二个配对 intent。修复：用完整 URI 的有界 Set（或 offer 的 `serverId + pairingSecret` 身份）去重。（意图 N4）
- **A8. 原生 Compose/3D 面板默认英文，不跟随 Web 的中文默认与切换**【已核实】。`res/values/strings.xml` 全部 cockpit/topology 字符串为英文（"Starting Buffin workspace…"、"Live Workspace Topology"、各状态标签等，本次已读全文），只有 `res/values-zh-rCN/strings.xml` 中文镜像；`SpatialApplication`/`LaunchActivity` 不设置应用 locale；Web 侧 `apps/spatial/src/i18n/index.tsx:5,28-29` 只支持 `zh-Hans|en` 且默认 zh-Hans、持久化用户选择，与系统语言无关。后果：系统语言非 zh-CN（英文 PICO、zh-HK/zh-TW）时，中文工作台叠加英文加载/错误遮罩与整个 3D 拓扑，中英混排，与 `docs/user/pico-space-pro.md:5`"The app opens in Simplified Chinese on first use"不符（该承诺目前只对 Web 层成立）。修复：把 `values/strings.xml` 默认改为中文（或 `AppCompatDelegate.setApplicationLocales(LocaleListCompat.forLanguageTags("zh-Hans"))` + `values-zh` 兜底），并经宿主桥把 Web 的 `buffin.spatial.locale` 选择同步给原生，使 EN/ZH 切换同时作用于 Compose 字符串。（UIUX m1、意图 m2）
- **A9. 原生磨砂玻璃面板使用可见 1dp 灰蓝描边，偏离 Web 无边框玻璃语言**【代码引用来自 UIUX 评审，待核实逐行】。`ui/BuffinMainCockpit.kt:155`、`ui/BuffinTopologyVolume.kt:182` 用 `.border(1.dp, BuffinPalette.Border, cardShape)`，`BuffinPalette.Border = Color(0x38929BA5)`（`ui/BuffinThemeTokens.kt:29`），图例点 `BuffinTopologyVolume.kt:351`；Web 玻璃面是 `border:0` + 内高光 `--glass-edge` + 柔和阴影（`styles/workbench.css:54-60,1374-1389`）。后果：加载/错误卡与拓扑控制条呈传统描边卡片感，与确立的白色 liquid-glass 体系不一致。修复：去掉 `.border`，改用近白 1dp 内高光 + 分层阴影复刻 Web 处理。（UIUX m2）
- **A10. 3D 拓扑与任务标签直出稳定 wire 标识**【引用行号来自评审，待核实逐行；Web 侧对应代码已核实】。`ui/BuffinTopologyVolume.kt:580` 聚焦标签拼 `"${session.title} (${session.providerId})"`（如 `… (builtin-claude-code)`），`:504` 任务标签含原始 `stageName`；原生配对正常时会带 `daemonName`，但浏览器/预览与部分重连回退命中 id。修复：Kotlin 拓扑映射复用 provider id→显示名（或在 topology sync 中下发 `providerName`），stage 做本地化/映射，计算机回退名用中性"已配对的 Mac"。（UIUX m8 原生侧）
- **A11. 备份/提取规则是空模板，备份姿态依赖框架默认**【已核实】。`res/xml/backup_rules.xml` 与 `data_extraction_rules.xml` 所有规则均注释掉（backup 文件本次已读）；`AndroidManifest.xml:17-20` 未设 `android:allowBackup`。持久凭据是 AndroidKeyStore AES-256-GCM 密封、存于 `context.noBackupFilesDir`（`e2ee/SecureBuffinVault.kt:192-225`），金库解密失败 fail-closed 到未配对（`:147-160`），WebView 存储只存 locale，所以备份/换机导出不了可用凭据；但姿态隐含。修复：显式 `android:allowBackup="false"`（文档化恢复路径就是重新 `buffin pair`），或在两个 XML 中显式 exclude 金库、WebView 数据与 cache。（安全 n2）
- **A12. `ACCESS_NETWORK_STATE` 权限声明但应用代码未使用**【已核实】。`AndroidManifest.xml:9` 声明该权限；`apps/pico-apk/app/src/main/java` 下 grep 不到 `ConnectivityManager`/`NetworkCallback`；OkHttp 不要求该权限。修复：移除并检查合并后的 manifest（PICO Spatial SDK AAR 是否带入），最终只保留 `INTERNET`、`RECORD_AUDIO`。（安全 n5）
- **A13. 发布身份仍是占位级，Vibe Lab 元数据为草稿**【已核实文件内容；发布决策待负责人确认】。`app/build.gradle.kts:35-41`：`applicationId = "dev.buffin.spatial"`、`versionCode = 1`、`versionName = productVersion`；release 块（`:48-56`）`isMinifyEnabled = false` 且无 `signingConfigs`。`apps/pico-apk/vibelab.yaml`：`version.name: 0.0.0-dev`、`videos: []`、`ai_tool: Antigravity + Codex`、`ai_model: Gemini, GPT-6` 等草稿字段。注意：意图评审 N2 称 `repo_visibility: private` 与仓库实际公开不符——本次用 `gh repo view` 核实 `buffin-ai/buffin` 可见性确为 **PRIVATE**，该子项**不成立，不予采纳**；`vibelab.yaml` 的 `repo_visibility: private` 是正确的。风险：首次公开发布若改 applicationId 或 versionCode 从 1 起，现有头显的 Keystore 登记与配对留在旧包，违背仓库"不要让用户删数据/重新配对"的规则，商店也无法用 versionCode=1 升级。修复：公开发布前定死生产 applicationId 与单调 versionCode 方案并保持稳定；签名走 `keystore.properties`/环境变量（密钥不入库）；文档写清保留 `noBackupFilesDir` 与配对的原地升级路径；提交 Vibe Lab 前更正版本、视频与 AI 工具元数据。（意图 m3/N2、UIUX n4 部分）
- **A14. Debug 构建在缺少 web dist 时静默打包英文"bundle missing"占位页**【已核实】。`app/build.gradle.kts:125-156` 的 `syncSpatialWeb` 在 `apps/spatial/dist/index.html` 存在时用 dist，否则回退 `src/main/assets-fallback/spatial-web/`，只打生命周期日志；只有 release 有 `verifyReleaseSpatialWeb`（`:149-166`）。回退页 `assets-fallback/spatial-web/index.html:79-84` 是英文开发者说明且 `<a href="">Reload</a>` 为死链（本次已读原文）。标准 APK 含真实 bundle（作者已验证），但干净克隆或 M7 的新 CI job 若先跑 Gradle 而未构建 web，会产出可安装但整个工作台是占位卡的 APK。修复：让 sync 任务依赖 `bun run build:spatial`，或加 `verifyDebugSpatialWeb` 挂到 `assembleDebug`，缺 bundle 即构建失败；占位页仅保留给显式诊断构建。（意图 m1、UIUX n4）

### B. `apps/spatial`（React / TS / CSS / 脚本 / 清单）

- **B1. 审批/输入选项按钮把标签、描述、授权范围压在同一 nowrap 行，长中文文案导致按钮过宽/横滚**【JSX/CSS 已核实；603px 实测宽度为原评审测量，待核实】。`styles/workbench.css:97-115` `.ctrl-btn { white-space: nowrap }`；`ApprovalCard.tsx:99-109` 按钮内 `<span>` 含 label 与两个内联 `<small>`（description、grants）；`InputRequestCard.tsx:82-92` 选项 pill 同类。UIUX 评审注入真实中文授权文案测得单按钮 603×56px，而 1280dp 默认转录列约 834px、manifest 最小宽 960 或侧栏展开时 `.approval-actions` 可用约 638px。修复：按钮内容改纵向 flex 列，`small` 允许 `white-space:normal` 换行，`.approval-actions .ctrl-btn { max-width:100% }`，选项允许换行。（UIUX m4）
- **B2. 首次配对/会话详情的 disclosure summary 目标约 50px 且保留原生黑色三角**【CSS 行号来自评审，待核实】。`styles/workbench.css:739-745` 对 `.session-context-line summary, .manual-pair summary` 设 `min-height:48px; padding:12px 0` 且未隐藏 `::-webkit-details-marker`；用于 `EmptyConnectCard.tsx:120`（"使用配对链接"）与 `SessionFoldView.tsx:263-264`（"会话详情"）；对照 `.pairing-options summary`（`workbench.css:1526-1543`）是 56px + 自定义旋转 ChevronDown。修复：统一到 `min-height:var(--hit-min)`，隐藏原生 marker，换 lucide chevron 与相同旋转过渡。（UIUX m5）
- **B3. 选中的 Provider 卡片用淡绿底且无勾选/环，与运行/成功绿色语义冲突**【CSS 来自评审，待核实】。`styles/agent-launch.css:62-79`：`.launch-provider` 为玻璃白，`[aria-pressed="true"] { background:#e6eeeb }`（淡绿），无 Check 图标或 ring；设计中选中中性色是 `--bg-selected:#e5e8eb`，活动标签用白底+阴影，绿色 `--status-running:#277354` 保留给运行/成功。该模式也用于空任务快捷启动的 provider 按钮。修复：改用中性选中 treatment（`--bg-selected` + `--border-strong` 或焦点环）加小 Check 图标，绿色只留给状态点。（UIUX m6）
- **B4. 窄屏媒体查询把启动表图标按钮缩到 44px**【CSS 来自评审，待核实】。`styles/agent-launch.css:209-213` 的 `@media (max-width:460px)` 块；PICO 默认 1280dp 不受影响，但浏览器预览窄窗违反 56/60 地板。修复：媒体查询内也不低于 `var(--hit-min)`。（UIUX n3）
- **B5. `PairingLinkField` 是 `type="password"` 且无显隐切换**【已核实】。`components/PairingLinkField.tsx:16`（本次读全文）无 reveal 控件；长一次性链接粘贴/截断后无法目视核对。修复：加显示/隐藏按钮或改用等宽可换行文本输入。（UIUX n2）
- **B6. `connect.pairingLabel` 英文值语义错误地用于首次未配对卡**【已核实】。`locales/en/common.json:75` 为 `"Pair another computer"`，而 `EmptyConnectCard.tsx:121` 在 `!enrolled` 时用它作折叠 summary；中文值 `"使用配对链接"`（`zh-Hans/common.json:75`）是片段。修复：英文改 "Use a pairing link"，中文可改"使用配对链接连接"之类完整动作标签。（UIUX n5）
- **B7. 展开轨底部语言切换仅图标**【引用来自评审，待核实】。`components/LeftWingNav.tsx:252-260` 只有 globe 图标 + aria-label/title；连接卡的语言按钮是带文字的 EN/ZH（`EmptyConnectCard.tsx:96-104`）。修复：加文字标签或一致的 tooltip，保证工作区内语言控件可发现。（UIUX n6）
- **B8. Web 侧任务轨/计算机回退名同样直出原始标识**【部分已核实】。`model/model-sync-store.ts:219` `stageName: stage?.name ?? 'Active'`，渲染于 `components/LeftWingNav.tsx:232`（`{task.key} · {task.stageName}`）与 `model/topology.ts:129`；`model/daemon-adapter.ts:346,396` 在无 host 名时回退 `Mac · ${daemonId.slice(0,8)}`。内置 provider 的友好名映射只在 `ProviderIdentity.tsx:18-21` 有两条。修复：统一复用 provider 显示名映射、本地化 stage 带、回退用"已配对的 Mac"。与 A10 是同一跨端问题。（UIUX m8 Web 侧）
- **B9. Session Settings 的"速度控制"提示靠硬编码 key 与双语文案猜测**【已核实】。`components/SessionSettingsPanel.tsx:41-65` 的 `speedKeys`（fast/speed/servicetier 等 8 个归一化 key）与 `speedLabels`（仅用 `translate('en', …)`/`translate('zh-Hans', …)` 取"Fast mode/快速模式"）判定字段是否速度控件，仅用于 `:511` 的"该运行时无速度设置"提示。这与仓库架构规则（按声明能力/契约而非运行时词汇判断）相悖；换个标签（Turbo、其他语言）就漏判，误判只影响提示文案（patch 仍用 `field.runtime`）。修复：改用 `AgentConfigFieldDto` 的声明元数据/稳定 control kind 或 effort 能力信号（`agent-launch.ts:60-81` 的 capabilities 路径已是正确范式），删除启发式。（意图 m4）
- **B10. `spatial/pico-host.ts` 注释描述了不存在的 `addJavascriptInterface` seam**【已核实】。`spatial/pico-host.ts:122-123` 注释称 `window.BuffinPicoHost` 是 "Android JavascriptInterface exposed by apps/pico-apk BuffinPicoHostBridge"；本次 grep 整个 `apps/pico-apk/app/src/main/java` 无任何 `addJavascriptInterface` 调用；facade 实际由 `spatial/document-host.ts:122` 经 AndroidX `BuffinPicoChannel` WebMessageListener（origin 绑定 + 每文档 challenge）安装。修复：更新注释描述真实 seam，避免后续维护者去找不存在的 `@JavascriptInterface`。（意图 N5）
- **B11. `scripts/check-cjk.mjs` 为 spatial 放行不存在的 `zh-Hant` 目录**【已核实】。`scripts/check-cjk.mjs:16` 含 `apps/spatial/src/locales/zh-Hant/`，但 `apps/spatial/src/locales/` 只有 `en/`、`zh-Hans/`，`i18n/index.tsx:5` 类型联合只有 `'zh-Hans' | 'en'`。疑似从 desktop  allowlist 复制。修复：删除陈旧条目，或若计划繁体则补 locale 与类型。（意图 N1）
- **B12. Web manifest 场景尺寸与 APK 容器尺寸不一致**【manifest 数值已核实；panels 数值待核实】。`apps/spatial/public/app.webmanifest:26-33` 声明 `xr_main_scene.default_size 1340×840`、min `960×640`；原生主容器 `BuffinMainCockpit` 为 1280×780 dp（`Main.kt:20` 注释与 manifest meta-data `defaultsize=1280x780`），diff 窗口 880×620 dp（`Main.kt:36`）；评审另称 web diff 场景为 1120×780（`apps/spatial/src/spatial/panels.ts:50-51`，本次未展开）。APK 以 Kotlin/manifest 元数据为准，影响仅限 WebSpatial/浏览器预览。修复：对齐三处数字。（UIUX n1）
- **B13. Spatial Vite dev/preview 默认绑定 `0.0.0.0` 且开启 CORS**【已核实】。`apps/spatial/package.json:7-8` 脚本带 `--host 0.0.0.0 --port 5179`；`vite.config.ts:14-21` server 与 preview 均 `host:'0.0.0.0'`、`cors:true`。仅开发态，APK 内嵌生产 dist；浏览器模式下应用拒绝非环回端点且需要可信本地 challenge signer，LAN 暴露 dev bundle 够不到 Mac 守护进程，但开发者运行 `dev:spatial` 时会把 dev 模块与开放 CORS 暴露到局域网。修复：默认 host 改 `127.0.0.1`，需要头显浏览器测试时显式传 `--host`；`server.cors` 收窄为具体 origin 或 false。（安全 n4）

### C. 测试与验证缺口（跨文件）

- **C1. 本 PR 新增的关键跨层路径缺少自动化测试**【缺口经 grep/评审交叉确认】：(a) 合并 manifest 下 NSC 对非环回 cleartext 路由的策略（Z2）；(b) `buffin://pair` VIEW/extra intent 在用户确认前不得登记（Z1）；(c) Task 建任务首消息与 composer 发送的稳定 messageId 及失败重试同 id（M1/M2，现有 spatial 测试无 `initialPrompt` 覆盖）；(d) `SpatialWebPolicy` 对 `provider-art/<sha>.png` 允许与路径穿越拒绝（M10）；(e) 语音 capture 在 WebView dispose/pagehide 时停止（A3）。现有 27 个 JVM 测试全在宿主 JVM，不覆盖 Android NSC 与 WebView 生命周期；spatial Vitest 全绿但不经过 Kotlin/Android 策略。修复顺序第 0 步先补这些测试再改实现。

### 已核对为稳健、无需改动的部分（四份评审一致认可）

- 内层通道 TLS 1.3 限定 `TLS_CHACHA20_POLY1305_SHA256`、ALPN `buffin-tunnel/1/<channel>`、`X509ExtendedTrustManager` 要求 SPKI 字节精确且全叶子证书相等+自签名，并在握手后复查（`BuffinE2eeTunnel.kt:474-494,897-958`）；外层直连 trust-all 是设计内边界，relay 走系统 CA 并强制 `buffin-relay.v1` 子协议。
- Wire 编解码有严格帧头/长度、聚合预算与 zstd `plainLength` 边界（`BuffinWireCodec.kt:207-260,335-423`）。
- AndroidKeyStore AES-256-GCM 金库写入 `noBackupFilesDir` 并原子写，解密失败 fail-closed（`SecureBuffinVault.kt`）。
- WebView 边界完整：仅 bundled `https://appassets.androidplatform.net/assets/spatial-web/index.html` 文档可加载，主帧/子资源导航经 `SpatialWebPolicy`，严格 CSP（`default-src 'none'`、`script-src 'self'`、无 unsafe-eval），`allowFileAccess=false`、`allowContentAccess=false`、无 `addJavascriptInterface`（本次 grep 为空），`BuffinPicoChannel` WebMessageListener 做 origin 校验与每文档 UUID challenge 绑定。
- 桥 token 为每进程 256-bit，首帧常量时间校验后替换为真实设备 token；token 不进 URL、日志、web storage（仅 React 内存）；Kotlin 新代码无 `Log`/`println`/timber，配对密钥与 token 不记录。
- 共享 `@buffin/terminal-view` 保留桌面端 StrictMode RAF 延迟、快照门控输入、fit/resize 顺序、预快照错误保留、gone 冻结与 dispose 顺序；桌面 `TerminalTabView` 保留 link provider 与 GPU 渲染接线。
- i18n 中英各 281 键完全 parity、无空值、有测试守卫；zh-Hans 默认并持久化；无 emoji 与 AI 风格渐变；焦点 inert、焦点恢复、`prefers-reduced-motion`/`prefers-contrast`/`forced-colors` 适配齐备；主界面触控目标多为 56–62px。
- Agent 向导同 messageId 重试、审批 `send_failed`/`already_settled` 区分、字段级听写 request id、按需历史分页、二进制/截断 diff、`git.fastForward` 真实 Git 测试、Take-over 门控终端等交互语义均有实现与聚焦测试。
- 密钥扫描 `scripts/check-secrets.mjs` 通过；无 keystore/`.jks`/`.p12`/`.env`/凭据文件入库；Gradle wrapper 校验 distributionUrl、仓库为 HTTPS 官方源（含 PICO/火山镜像）且无内嵌凭据；PR 两张截图仅含合成 QA 数据。
- JS/TS 侧 CI run 47187081621 全绿（四个测试分片、两个浏览器分片、lint、集成、Merge gate）；PR 无任何已有 review/comment。

---

## 四、与用户要求（负责人产品标准）的差距

以下是四份评审对照 PR 目标与负责人既定要求识别出的范围/承诺差距。其中代码缺陷已在第二、三节给修复项；这里单列是因为部分项需要的是**范围决策或证据补全**，不只是改代码。

1. **"同网自动发现 Mac/agents、零手动配对"未实现**【已核实：PR 代码中无任何 mDNS/NSD/Bonjour/`_buffin._tcp`/NsdManager/multicast 发现代码，`apps/pico-apk/app/src/main` 与 `apps/spatial/src` grep 为空；仓库内唯一 mDNS 字样是桌面端一处注释】。当前首配是 Mac 终端跑 `buffin pair` + 一次性链接（或 QA 用的 ADB 脚本，要求 debuggable APK 与 `run-as`）。配对后的 agent/session 发现是自动的（`daemon-adapter.ts` 扫描已装 provider、导入原生会话），但 Mac 本身的发现与 TOFU 配对没有自动化。PR 正文把交付流程明确写成手动 `buffin pair`，所以这更像"需求未纳入本 PR"而非实现 bug；但负责人的验收标准若包含"它自己找到我的 Mac"，合并前需要二选一：补 mDNS/NSD 广播（`_buffin._tcp` 携带 serverId、端口、叶子 SPKI 指纹；头显连接卡列发现的 Mac 并展示指纹做一次确认，复用现有 claim/pin 信任模型；`buffin pair` 链接与 relay 保留为远程/带外兜底），或在 PR 描述与验收清单中明确把自动发现列为后续里程碑。
2. **"复用每个项目自己的图标"在标准交付物中未达成**：标准 APK 全部是字母头像（M10）；桌面已有的 `@lobehub/icons` glyph 没有接入 spatial；私有图标提取路径还被资产策略拦截。需要产品/法务对 vendor 图标再分发做决定，并落地共享 glyph 或修复私有通道。
3. **"首次打开即简体中文"只在 Web 层完整成立**：静态 chrome 与 281 键 parity 达标，但审批/工具/边界枚举仍直出英文（M3），原生加载/错误/3D 面板默认英文且不跟随 Web 语言（A8）。
4. **真实头显证据与当前 head 不匹配**（M9）：唯一入库截图是 protocol-7 英文旧构建（作者已在正文标注），当前 protocol-32 中文 head 无截图/录屏，商店清单 `videos: []` 且版本元数据为 dev 草稿（A13）。
5. **人体工学 60dp 地板在 Web 会话设置对话框有 44px 例外**（M6）；其余主界面达标。
6. **PR 正文的可靠性承诺"首条消息未确认则同 session 同 messageId 重试"覆盖范围小于实现**：只有 Agent 启动向导满足；Task 表单首消息（M1）与常驻 composer（M2）不满足。要么补齐两条路径，要么把承诺措辞限定到 Start agent 向导。
7. **工程门禁与仓库标准不一致**：仓库其余部分有完整 CI 与 verify:push 体系，但 9k 行 Kotlin/安全协议栈没有 CI 作业（M7），且 Z2 这类 Android 平台行为在现有测试层级天然不可见。

---

## 五、建议的修复顺序（交给执行者 Codex）

按"先锁定问题、再修阻断、再修主要、最后硬化与证据"排序。每一步都应跑对应测试并在 PR 上更新结果；不要先做大重构。

**第 0 步：补失败测试与复现脚本（半天内）**

1. 新增 NSC 策略测试：合并 manifest 配置下断言非环回 `ws://` 主机的 cleartext 策略被拒（Robolectric `NetworkSecurityPolicy` 或 XML 配置解析断言 + OkHttp 调用测试），先让测试在当前代码下红，对应 Z2/C1a。
2. 新增配对入口测试：构造 `ACTION_VIEW` + `buffin://pair#offer=…` intent 与 `buffin_pair_uri` extra，断言确认门未通过前 `pairWithInput`/claim 不被调用，对应 Z1/C1b。
3. 在 `apps/spatial/tests` 补：`createTask` 带 `initialPrompt` 时 `submitMessage` 收到同一个稳定 messageId；prompt ack 失败后重试复用该 id；`AgentComposer` 发送失败后再次 Send 使用同一 id，对应 M1/M2/C1c。
4. 补 `SpatialWebPolicyTest`：`provider-art/<64hex>.png` 允许、`provider-art/../x` 拒绝，对应 M10/C1d。

**第 1 步：修复安全阻断 Z1（改动小、优先级最高）**

5. 在 `SpatialSessionState`/`LaunchActivity` 与原生 UI（或把解析后的 offer 交给 Web `ConnectionSheet`/`EmptyConnectCard`）之间加"配对确认"状态：解析 offer 后只保存待确认载荷，展示 daemonName、路由主机（脱敏）、SPKI SHA-256 指纹分组、证书主体/颁发者；用户确认回调里才调 `pairWithInput`。
6. 删除或收紧 `buffin_pair_uri` extra；保留 `PAIR_STAGED` + 私有 cache 通道为唯一静默路径；加 intent 配对频控；Connection sheet 增加指纹展示。
7. 跑 Android JVM 测试与新增确认门测试；手动验证：浏览器网页导航深链、第三方应用显式 intent、正常粘贴链接、PAIR_STAGED 四条入口的行为差异。

**第 2 步：修复真机连通性阻断 Z2，并做四路径真机验收**

8. 与负责人确认直连策略取向（推荐：为 E2EE 载波配置明确的 cleartext 许可 + 内层 pin 边界注释，或非环回直连改 `wss`/强制 relay）；修改 NSC 或路由/CLI 逻辑与相关注释。
9. 在物理 PICO Space Pro（或带 Android 网络策略的模拟器）上验收：同 Wi-Fi LAN 直连（Mac 通配绑定、无 relay、无 adb）、Tailscale、relay `wss`、`adb reverse` 环回；logcat 确认无 `CLEARTEXT communication … not permitted`、路由竞速中不再有确定性 NSC 失败；记录 APK SHA 前缀与协议版本（为 M9 备料）。

**第 3 步：补齐消息幂等 M1/M2**

10. 按 M1 方案给建任务意图加稳定 messageId 与 `promptFailed` 回执/重试 UI（复用 AgentLaunchPanel 模式）；按 M2 方案给 composer 发送意图加稳定 id 与草稿/待决保留；中期可抽最小 outbox。
11. 跑 `bun --filter @buffin/spatial test`、i18n parity、type-aware lint；手动模拟 ack 丢失（断网/切路由）验证不重复入队（可结合守护进程 SQLite 行数或日志确认只有一个 messageId）。

**第 4 步：中文与配对引导 M3/M4/M5（可与第 5 步并行）**

12. 加枚举/边界摘要中文映射与语言键，接线 ApprovalCard/SessionStepCard/DiffReviewView，更新 `spatial-v2.test.ts:588` 的旧断言。
13. 改 `error.localPairingRequired` 文案为纯 `buffin pair` 产品流程；在 `EmptyConnectCard` 配对区加编号步骤；给 `PairingLinkField` 加显隐（B5）；顺手修 B6 的英文标签。
14. 原生 `values/strings.xml` 默认改中文并接 locale 同步（A8）；验证系统语言切英文/中文时 Web 与原生一致。

**第 5 步：交互、人体工学与原生硬化**

15. M6：session-settings.css 去掉 44px 覆盖、统一 56/60px；B1 按钮换行；B2 summary 目标/chevron；B3 provider 选中态；B4 窄屏目标；B7 语言标签；A9 玻璃描边。
16. A2 Back 消费回报 + modal 栈（会话设置可被 Back 关闭、顶层 Back 可退出）；A3 语音生命周期停止 + pagehide 接线；A4 权限错误映射；A5 隐私说明。
17. A1 桥服务器超时/并发/health/CORS/Origin/帧预算；A6 topology start 串行化；A7 去重改全 URI；A11 备份显式排除；A12 移除未用权限并核对合并 manifest；B9 速度控件改声明式能力；M8 Web 挂载与 topology 状态解耦；A10/B8 标签本地化与友好名。

**第 6 步：打包卫生、CI 与证据**

18. A14 缺 dist 构建失败；A13 定 applicationId/versionCode/签名方案与升级路径、更正 vibelab 元数据（保留 `repo_visibility: private`）；B13 vite 默认环回；B11 删陈旧 zh-Hant 条目；B10 更新注释；B12 对齐场景尺寸。
19. M7：新增 Android CI job（build:spatial → testDebugUnitTest → lintDebug → assembleDebug/Release）并设为必需检查；把第 0 步的 Android 测试纳入。
20. M10：接入共享 vendor glyph 或记录范围决定；修复并测试 provider-art 策略段。
21. M9：产出当前 head 中文真机截图/录屏并更新 PR 正文与 `docs/assets/pico-space-pro/`（旧图保留并标注 protocol-7 历史）。
22. 最终全量验证：`bun run verify:push --target origin/main`、spatial 全套与浏览器分片、`scripts/check-secrets.mjs`、i18n parity、`cd apps/pico-apk && ./gradlew :app:testDebugUnitTest :app:lintDebug :app:assembleDebug`、Z2 四路径真机验收、中文走查；在 PR 描述中把"同 messageId 重试"的适用范围与实际实现对齐。

## 附录：本次抽查中修正或排除的评审判断

1. **"OkHttp 不执行 Android NSC"（意图评审 Nit N6 的括注）不成立**：OkHttp 4.12.0 `RealConnection` 字节码明确调用 `Platform.isCleartextTrafficPermitted` 并在拒绝时抛 `CLEARTEXT communication to … not permitted by network security policy`；`AndroidPlatform` 在 API 24+ 委托 `NetworkSecurityPolicy`。因此 Z2 从"待核实的跨层推断"升级为"已核实的确定性缺陷"。该评审 N6 中"要么限制非环回直连为 wss，要么调整配置/注释说明内层 pin 边界"的修复建议仍然有效。
2. **`vibelab.yaml` 的 `repo_visibility: private` 不是错误**：`gh repo view buffin-ai/buffin` 返回 `visibility: PRIVATE`、`isPrivate: true`，与清单一致；意图评审 N2 关于"仓库是 public"的前提错误，该子项排除。N2 其余草稿字段（`videos: []`、`version.name: 0.0.0-dev`、`ai_model: Gemini, GPT-6`）仍建议在提交商店前更正（A13）。
3. **UI/UX 评审的浏览器运行时测量值**（会话设置 Save 计算高度 44px、审批按钮 603×56px、summary 实测 50px 等）来自其 head 生产包实测，本次整理只复核了对应 CSS/JSX 源码，未在浏览器复跑；相关代码缺陷标记【已核实】，具体像素数值标记【待核实】，不影响修复方向。
4. 四份评审均确认 PR 无 Blocker 级核心密码/桥接设计问题、JS CI 全绿；本次综合将 Z1（安全信任边界）与 Z2（真机主路径连通性）提为阻断，依据是抽查确认的完整利用/失败链与产品文档承诺路径，而非重复评审的严重度标签。
