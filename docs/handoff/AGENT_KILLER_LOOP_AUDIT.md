# AGENT 杀手闭环审计：PICO 头显 → Mac 工程 → Claude Code / Codex / Antigravity

> 审计时间：2026-12-04 03:40–04:10 CST（本机时钟 `date` 实测 03:55:42 CST）。
> 审计方式：四个目标仓库全部只读（未 checkout/commit/编辑/构建），代码结论均来自本次 `rg`/`sed`/`Read` 当场核对，运行态结论来自本次执行的 `lsof`/`curl`/`adb`/`launchctl`/`gh`/`buffin`/测试命令。背景 digest（`/tmp/claude-takeover/understand/DIGEST_repos.md`、`DIGEST_antigravity.md`）只作线索，所有关键结论已对当前代码和 GitHub 实时状态复核；复核中发现 digest 快照后状态又前进了一大截（见 §0）。
> 脱敏：设备序列号一律写作 `PB3110****`，局域网 IP 写作 `<private-ip>`，不记录任何 token/cookie/密码。
> 本文件是本次任务唯一写入的文件。

## 路径别名（下文所有 file:line 用别名）

| 别名 | 绝对路径 | 审计时状态 |
|---|---|---|
| `$P` | `/Users/ln/persona` | 分支 `fix/spacepro-host-pairing-hardening` @ `0d469c10e`，24 项脏改动（Codex 正在活跃编辑） |
| `$PI` | `/Users/ln/Developer/Personal/persona-spacepro-integration` | 分支 `feat/21938-pico-web-workspace` @ `e8c195298`，干净，= PR `nwverse/persona#21972` 当前 head |
| `$B` | `/Users/ln/buffin` | 分支 `feat/pico-space-pro-spatial-client` @ `f4b38ee3`，干净，源码 `PROTOCOL_VERSION=7` |
| `$BV` | `/Users/ln/Developer/Personal/buffin-pico-v32-20261203` | 分支 `integrate/spacepro-pico-pr569` @ `4dad1a83`，干净，= PR `buffin-ai/buffin#569` 当前 head，源码 `PROTOCOL_VERSION=32` |
| `$K` | `/Users/ln/Developer/Personal/pico-space-pro-kit` | kit 主检出（Codex 泳道），本文件所在 worktree 是其 `$KC`（`/Users/ln/Developer/Personal/pico-space-pro-kit-claude`，分支 `claude/takeover-board`） |

状态标记：**【通】** 代码链路完整且有本次或既有实测证据；**【半】** 代码在但端到端/环境/合并未闭合；**【断】** 关键能力缺失或当前运行链路断裂。

---

## 0. 本次复核相对背景 digest 的五个新变化（先读）

1. **Buffin 的"直接唤起 Agent"面板已经从 WIP 变成 PR head 的一部分**。digest 快照（02:44）时 PR #569 head 是 `7fa9de34`，`AgentLaunchPanel.tsx` 在该提交不存在（我用 `git cat-file -e 7fa9de34:apps/spatial/src/components/AgentLaunchPanel.tsx` 实测返回 absent）。此后 Codex 推了 12 个提交到 PR 分支，当前 head `4dad1a83`（`gh pr view 569` 实测 headRefOid=`4dad1a83e157`，updatedAt `2026-12-03T19:40:16Z`），其中 `bb41d64a feat(spatial): start and configure agents on the paired machine` 一次新增 33 文件 +4186 行（`git show --stat bb41d64a`），含 866 行的 `AgentLaunchPanel.tsx`、`SessionSettingsPanel.tsx`（541 行）、`ProviderIdentity.tsx`、`model/agent-launch.ts`（216 行）和 5 个新测试文件。`gh pr checks 569`（run `47187081621`）实测 Static/Lint/Commit/Title/Tests shard 1·2·4/Integration/Workflow/Browser shard2 全 pass，Tests shard3 与 Browser shard1 当时 pending；**Android Gradle 仍不在任何 CI check 里**。
2. **Persona PR #21972 head 也前进到 `e8c195298`**（`gh pr view 21972` 实测），仍是 `CONFLICTING`、`statusCheckRollup=[]`、无 review。而且原生"选电脑→选 launcher→一键启动"链**已经在 PR head 代码里**：`$PI/android/spacepro/src/main/kotlin/persona/spacepro/state/SpatialAppController.kt:824 quickAgentLaunchers`、`:839 startQuickAgentSession`，`$PI/.../ui/MainCockpitWindow.kt:245-247` 接线，`$PI/.../ui/AgentsPane.kt:104,183 LauncherPicker`。`$P` 主检出的 24 项脏改动是在这条链上的进一步打磨（新 Lucide 图标、中文文案、状态显式化），不是从零开工。
3. **头显上的伴侣反向隧道此刻是断的**。我在 03:52 对三个 ADB transport（USB `PB3110****` transport_id:3、tailcat 回环 `127.0.0.1:15555` id:5、直连 LAN `<private-ip>:5555` id:4）分别跑 `adb reverse --list`，三个 transport 都只剩 GazeDrop 一条 `host-23 tcp:9499 tcp:24997`；kit 注册表中的 Persona `18660/18662`、Buffin `19514` 等 8 个伴侣端口映射全部不在。`com.boulea7.spacepro-wireless` LaunchAgent 仍在（PID 45961，`launchctl list` 实测），但它守护的是 tailcat 三端口桥（15555/12222/13342），不负责重建 8 个 `adb reverse`。这意味着**审计时点头显里已装的 Persona/Buffin 包此刻连不到 Mac 上的 Hub/daemon**，杀手闭环的网络前提处于断裂状态（详见步骤 0）。
4. **头显上 Persona 包在 03:47 刚被重装**（`adb shell dumpsys package com.example.persona.spacepro` 实测 `lastUpdateTime=2026-12-04 03:47:17`，V1.0.0 vc1，`flags=[DEBUGGABLE ...]`）；Buffin 标准包仍是 00:35:49 的 `dev.buffin.spatial` 0.1.0（对应旧 protocol32 头 `7fa9de34` 时代，**不含**新 AgentLaunchPanel），`dev.buffin.spatial.qa32` 停在 00:43:02。当前前台是 `com.follow.clash/.MainActivity`（FlClash）。
5. **两个 Mac 后端都活着且是真实数据**：Persona Hub PID 2673 `/Users/ln/.persona/bin/persona-hub run` 监听 `127.0.0.1:18660/18662`；`curl http://127.0.0.1:18660/api/v1/health` 返回 release `build 202611190505`、commit `6fdddf3d…`，features 含 `assistant_start_ops`、`launcher_switch`、`model_configuration`、`ws_notify`、`elicitation`；`/api/v1/machines` 无 token 返回 401。Buffin daemon PID 2675 跑 `~/buffin/apps/daemon/dist/index.js`（cwd `~/buffin`，2026-11-21 启动），`curl 127.0.0.1:19514/health` 返回 commit `93ec89327086…`、protocol 7 时代构建；`buffin session list --json` 实测 6 个真实会话，provider 分布 `builtin-claude-code×3、builtin-codex×1、builtin-opencode×1、local-pi×1`；Antigravity 运行时伴侣进程 PID 2970 仍在跑 `~/.persona/runtime-packages/persona-antigravity-runtime/4bfc5a64053319c6c…/companion.mjs`。

---

## 1. 杀手闭环的目标链路与本次审计的判定口径

用户 2026-12-03 18:38 的原话诉求（digest 转引）："Buffin pico 端甚至没有直接唤起我 Mac 上的 claude 或者 Codex Agent 的能力……claude 自己的 icon、头像、交互模式、权限、速度、模型选择该有的都没有"。据此把闭环拆成 9 个步骤加 1 个网络前提：

```
[0 网络/隧道] 头显 App → 127.0.0.1:<reverse 端口> → adb reverse/tailcat → Mac 127.0.0.1:18660(Persona Hub)/:19514(Buffin daemon)
[1 发现 Mac]  头显列出可用 Mac（LAN 发现或回环探测）
[2 信任/配对]  交换凭据、加密通道、持久化信任（免手工搬运链接）
[3 列项目]    列出 Mac 上的工程/目录/项目（git 仓库、workspace）
[4 列/恢复会话] 列出并恢复 Claude Code/Codex/Antigravity 既有会话
[5 新建会话]  选 runtime（三选一）+ 项目目录 + 模型/速度/权限 → 真实启动本机 CLI
[6 流式输出]  会话事件/工具步骤/思考/终端实时流到头显
[7 审批工具]  工具调用审批卡（允许一次/本轮/本会话/总是/拒绝）并回传决策
[8 文件/diff] 工程文件浏览、git 状态、diff 审查、终端
[9 通知]      等待审批/新消息/注意力角标，后台或跨窗提醒
```

两条技术路线的根本差异：

- **Persona 路线 = "生产 Web 整包进 APK + 原生环回网关"**。PR #21972 把 `$PI/web` 生产构建（实测 APK 内 `assets/hub-web` 887 条目，digest 记录精确 APK SHA 与 PR 冻结值一致且已装机）打包，原生 `HubWebGateway`（452 行）用每窗口随机 `*.persona.localhost` 源 + 随机 session cookie + 设备 Bearer 把 HTTP/WS 转发到已配对 Hub；同时 `android/spacepro` 原生 Compose 侧另有一套直连 Hub REST 的 Agent 启动链（`HttpAgentCreationService` 复用主 App 的 `android/core/hub` 模块）。**能力面 1:1 等于桌面 Persona Web**，Hub 服务端对 claude/codex/agy 三 runtime 都是一等集成。
- **Buffin 路线 = "为头显重做的原生空间工作台 + 自研 E2EE 隧道/tRPC"**。`apps/spatial`（React 19 + WebSpatial + xterm）是专门为 VR 重写的会话折叠/审批/Diff/终端/拓扑 UI，经 APK 内 `BuffinLocalBridgeServer`（头显回环 tRPC 代理）→ `BuffinE2eeTunnel`（TLS1.3 + SPKI 钉扎）→ Mac daemon `:19514`（tRPC over WS + SQLite）。会话模型、审批语义、git 增量、终端接管都是 Buffin 自有契约（`packages/api`），UI 工艺和测试密度在两条路线中最高，但 runtime 覆盖和协议版本是硬伤（见步骤 4/5）。

---

## 2. 分步审计

### 步骤 0｜网络与隧道前提：【半】两条路线的设计都成立，但审计时点 8 端口 reverse 全部丢失

**代码证据**

- kit 把 8 个伴侣端口固化为注册表：`$K/internal/wireless/bridge.go:36-39` 注释列明 OpenLark 3333/8081、Persona 18660/18662、Buffin 19514、NetSight 9477、HoloVoice 9488、GazeDrop 9499，`var DefaultCompanionReversePorts = []int{3333, 8081, 18660, 18662, 19514, 9477, 9488, 9499}`；`:345` 被 `wireless up/bridge-install` 消费，`:640` 是 CLI flag 默认值。
- 无线 ADB 底座由 LaunchAgent `com.boulea7.spacepro-wireless` 维护（本次 `launchctl list` 实测 PID 45961 在跑），tailcat 回环把 Mac `127.0.0.1:15555/12222/13342` 映射到头显 5555/2222/3342（digest §2.1.2 与本次 `adb devices` 同时看到 `127.0.0.1:15555` transport 互证）。
- 两个 auto-pair 脚本都自己重建所需 reverse：Persona `$P/scripts/spacepro-auto-pair.sh:148-149` 对目标 serial 执行 `adb reverse tcp:18660 tcp:18660` 和 `tcp:18662`，`:151-160` 用 `adb reverse --list` 校验；Buffin `$BV/scripts/spacepro-auto-pair.mjs:168-179 checkReverse` 对 daemon 端口做 `adb reverse --no-rebind` 并校验，`:457` 在主流程调用。
- GazeDrop 有一个每 45 秒跑一次的 `dev.gazedrop.pico-file-tunnel`（本次 `launchctl list` 可见）持续维护它自己的 `9499→24997`，所以三个 transport 上只剩这条映射。

**本次运行实测（命令）**

- `adb devices -l`：USB `PB3110****`、`127.0.0.1:15555`、`<private-ip>:5555` 三 transport 同时在线。
- 对三个 serial 分别 `adb -s <serial> reverse --list`：均只有 `host-23 tcp:9499 tcp:24997`。Persona/Buffin 端口映射缺失。
- Mac 侧服务健康：`curl -s -m3 http://127.0.0.1:19514/health` 返回 `{"ok":true,...,"commit":"93ec89327086…","startedAt":"2026-11-21T14:03:05.777Z","uptimeSec":1057677}`；Persona `:18660/api/v1/health` 200（见 §0.5）。即 Mac 后端正常，断的是头显→Mac 的 reverse 层。

**阻断点**

1. `adb reverse` 绑定具体 transport，USB 重插/无线 transport 切换/出现新 LAN transport 后映射会被回收或覆盖（digest 坑 #37 已记录 UsbFfs 覆写）；kit 的 LaunchAgent 只保 tailcat 桥，不保 8 个伴侣 reverse；两个 auto-pair 脚本只在被人工/Agent 执行时建一次。
2. 现在设备上同时有三个 transport，脚本默认选 serial 的逻辑各有偏好（Persona `resolve_adb_serial` 默认优先 `127.0.0.1:15555`，`$P/scripts/spacepro-auto-pair.sh:99-119`；Buffin `selectDevice` `$BV/scripts/spacepro-auto-pair.mjs:107-123`），若映射建在 USB transport 上而 App 走无线，仍不通。

**最小改动（按性价比排序）**

- 立刻恢复（0 代码）：对无线 serial 重跑一次两个配对脚本的 `--dry-run` 再实跑，或直接 `adb -s 127.0.0.1:15555 reverse tcp:18660 tcp:18660 && adb -s 127.0.0.1:15555 reverse tcp:18662 tcp:18662 && adb -s 127.0.0.1:15555 reverse tcp:19514 tcp:19514`，然后 `adb -s 127.0.0.1:15555 reverse --list` 验收。
- 产品化最小代码：在 kit 增加 `spacepro wireless reverse-watch`（或给现有 `com.boulea7.spacepro-wireless` 加一个 20–30s 周期的 reconcile 脚本），固定对 `127.0.0.1:15555` 用 `--no-rebind` 幂等重建 `DefaultCompanionReversePorts` 并做端口存活探测（陈旧映射如 digest 记录的 `24998→9498` 要能识别）；仿 GazeDrop 的 45s tunnel 模式即可，约 1 个脚本 + 1 个 LaunchAgent plist。这是整条杀手闭环的第一杠杆，两个 App 同时受益。

---

### 步骤 1｜发现 Mac：Persona【半】（回环探测+Hub mDNS 服务端齐备，APK 无 NSD 客户端）；Buffin【半】（回环探测+链接路由，APK 无 NSD/扫码）

**Persona 证据**

- 头显原生侧唯一的发现动作是冷启动/手动重试时探测硬编码回环：`$PI/android/spacepro/src/main/kotlin/persona/spacepro/state/SpatialAppController.kt:353 fun probeLocalMacHub(endpoint: String = DEFAULT_LOCAL_HUB_URL)`，默认值 `:2863 const val DEFAULT_LOCAL_HUB_URL = "http://127.0.0.1:18660"`（`$P` 主检出同行号 `:2863`）；探测结果模型 `$PI/.../state/SpatialModels.kt:109-113` 注释明确是对 `http://127.0.0.1:18660/api/v1/health` 的冷启动探测；`$PI/.../SpatialAppController.kt:411 connectDetectedLocalHub` 提供"已找到电脑"一键连接，`:3228 parseLocalHealthPayload` 解析健康 JSON。
- UI 入口：`$PI/.../ui/MainCockpitWindow.kt:172`（`onRetry = controller::probeLocalMacHub`）、`:182`（`onRetryLocalProbe`）；中文文案在 `$P/android/spacepro/src/main/res/values-zh/strings.xml:141-145`（"正在连接 Mac Hub…/正在自动完成安全配对…/连接"）、`:240-242`（"连接电脑/电脑会话/所有会话"）、`:157-158`（在线/离线）。
- Mac 服务端有完整 mDNS 广播：`$P/server/internal/mdns/service.go`、`mdns.go` 实现 `_persona-hub._tcp`（`server/internal/mdns/wire_test.go:74` 断言服务类型），并有发现 CLI `$P/server/cmd/persona-link/discover.go` 和 `$P/server/internal/hub/mesh_discovery.go`。
- **但**：对 `$P/android` 整棵树和 `$PI/android` 整棵树 `rg -ln NsdManager` 均无命中——头显 APK 没有任何 Android NSD/mDNS 客户端。也就是说 Mac 虽然在 LAN 广播，头显在纯 WiFi（没有 adb reverse）时听不到；`probeLocalMacHub` 只在 reverse 建好后成立。

**Buffin 证据**

- WebView 侧连接模型有三种 carrier：`$BV/apps/spatial/src/model/use-connection.ts:16-18` 导入 `connectBridgeDaemon / connectDirectLoopbackDaemon / probeLoopbackDaemonHealth`，`:31` 注释明确探测 `127.0.0.1:19514`；原生桥暴露 `BuffinPicoHostBridge.probeLoopback()`（`$BV/apps/pico-apk/app/src/main/java/dev/buffin/spatial/bridge/BuffinPicoHostBridge.kt:54`）和 `getConnectionBridge()`（`:51`）。
- 正式的"发现"靠配对 offer 里携带的路由：`$BV/apps/pico-apk/.../e2ee/PairingOfferParser.kt:20-46` 定义 `Direct(url)` 与 `Relay(relayId,…)` 路由，`:106-107` 限制最多 8 条 direct + 证书 8192 字符，`:120 fun parse` 解析 `buffin://pair` 链接；Mac 侧 `buffin pair --json` 实测帮助文本为"Create a short-lived device pairing offer; --json prints { offer, endpoint }, endpoint being the loopback address this daemon answered on"。
- **但**：`$BV/apps/pico-apk/app/src/main/AndroidManifest.xml:8-10` 只有 `INTERNET/ACCESS_NETWORK_STATE/RECORD_AUDIO`，无 `CAMERA`；对 `apps/pico-apk` 与 `libs.versions.toml` 搜 `NsdManager|NsdService|mdns|zxing|cameraX|CAMERA` 零命中。即 Buffin APK 同样没有 LAN 发现、没有扫码，配对链接是约 2KB 的 `buffin://pair#offer=`（含 PEM 证书+密钥+路由），只能粘贴或深链搬运。

**阻断点（两路线共同）**：消费级"戴头显、Mac 在同一 WiFi、零手工"要求头显能在 LAN 上发现 Mac 并完成信任。两个 APK 当前都把"发现"降级为"回环探测（依赖 ADB reverse）"或"人工搬运配对串"。Mac 端 Persona 已有 mDNS 广播但头显不消费；Buffin daemon 按仓库 AGENTS.md 约定只绑 `127.0.0.1:19514`，连 LAN 广播的服务端都没有。

**最小改动**

- 演示路径（今天可用）：不做 LAN 发现，走 kit 的 tailcat 回环 + auto-pair（步骤 0/2），对佩戴者呈现为"打开 App 即看到已连接的 Mac"。
- 产品路径（最小增量）：在两个 APK 各加一个 ~150 行的 `NsdManager` 浏览器（PICO OS 6 是 Android 16，`NsdManager` 可用，无需新权限之外的东西；`ACCESS_NETWORK_STATE` 已有，多播锁可按需加 `CHANGE_WIFI_MULTICAST_STATE`）。Persona 侧直接消费现成的 `_persona-hub._tcp`（服务端已广播，注意当前 Hub 只监听 loopback，需要让配对后的 TLS 端口 `18662` 绑 LAN 或经 mDNS TXT 通告可达地址+配对码）；Buffin 侧在 daemon 增加 `_buffin._tcp` 广播并让配对 offer 的 direct 路由带 Mac LAN 地址（或继续用 relay）。发现后走步骤 2 的既有配对/信任流程，不新造密码学。

---

### 步骤 2｜信任与配对：Persona【通】（原语+脚本+测试+QR/密码登录齐备，零接触仅 debug+ADB）；Buffin【半】（隧道密码学最完整，但正式配对靠 2KB 链接，零接触同样仅 debug）

**Persona 证据（最强）**

- 零接触原语在 Mac Hub：`$P/scripts/spacepro-auto-pair.sh:176-191` 内嵌 Python 调 `persona-hub pair --android` 并从输出正则提取 `persona://pair?…`；`:205-216` 把 URI 严格改写为 `127.0.0.1` 回环（避免主机名泄漏、配合 reverse 立即连通）；`:230` 经 `adb shell run-as <pkg> sh -c …` 写应用私有 cache；`:240` 日志脱敏标记（`persona://pair`、`token=`、`fp=`、`dat=` 等）；`:251` 输出 intent 投递成功。PR 树版本 229 行（`$PI/scripts/spacepro-auto-pair.sh`），主检出 WIP 版 254 行。
- 接收端严格解析：`$P/android/spacepro/.../pairing/PairingInputParser.kt:27-28` 默认端口 18660/18662；`:72` 注释说明 `persona://pair` 可携带 loopback 端口以支持 adb reverse 静默配对；`:92` 只有严格环回目标可跳过替换确认；digest 记录其拒绝八进制/十六进制/歧义 IPv4、userInfo、百分号、空白。
- 投递入口：`$PI/android/spacepro/.../platform/LaunchActivity.kt:88` 注释"Zero-friction auto-pairing for loopback deep links … or explicit ADB provisioning extra"，消费 `IMPORT_PAIRING` 并写 `.accepted` 回执（digest 记录校验 debuggable 与 32hex requestId，release 拒绝 run-as 路径）。
- 手动/产品路径齐备：`$PI/android/spacepro/.../pairing/QrPairingScanActivity.kt`（相机+ZXing 扫码，配套 `res/layout/spacepro_qr_scan.xml`、`res/drawable/ic_spacepro_qr.xml`）、`SpaceProPasswordLogin.kt`（OPAQUE+PKCE 密码登录）、加密 `SecureHubStore` 与 `HubTlsPin`（digest §2.6）。
- 网关侧信任：`$PI/android/spacepro/.../remote/HubWebGateway.kt:111-112` 每窗口随机主机名 + `p-32hex.persona.localhost` 源与 HttpOnly/SameSite=Strict 会话 cookie；`:146 reject()` 做 Origin/Sec-Fetch 校验；`:164` 禁 `/api/v1/admin/` 与 `/api/v1/auth/extension-loopback/`；`:179-189` 上游请求注入设备 Bearer 并把 Origin 改写为 Hub 源；WS 握手靠 cookie（`$PI/web/src/lib/spacepro-session.ts:22-28`，网关模式下 `socketCredentialQuery` 返回空串）。
- **本次我亲自复跑**：`python3 -I -B $PI/scripts/test/test_spacepro_auto_pair.py` → `Ran 8 tests in 8.824s — OK`（8/8，全 mock，含 token 不泄漏、cache 清理、冲突/release/旧 APK 拒绝）。

**Buffin 证据（密码学最硬，分发摩擦最大）**

- 配对 offer 解析与校验：`$BV/apps/pico-apk/.../e2ee/PairingOfferParser.kt:55-60` `PairingOffer(serverId, 叶子证书, SPKI pin, pairingSecret, expiresAt…)`；`:103` 注释"Parses and cryptographically validates Buffin pairing links, raw offers, and leaf certificates"。
- 加密通道：`$BV/apps/pico-apk/.../e2ee/BuffinE2eeTunnel.kt:43-44` `TunnelTrust` 是"inner TLS-1.3 SPKI pinning and READY context binding"信任锚；`:103-106` 注释说明身份由内层 TLS-1.3 叶子 SPKI 钉扎保证，外层 `wss://` 可自签（`checkServerTrusted` 空实现）。
- 设备金库：`$BV/apps/pico-apk/.../e2ee/SecureBuffinVault.kt:88-94` AES-256-GCM 加解密接口（生产 AndroidKeyStore、JVM 测试用 JCE）；`:113-116` 注释"Hardware-backed AndroidKeyStore AES-256-GCM credential vault … stored in noBackupFilesDir so Android Auto Backup never exports encrypted material"。
- 头显回环代理令牌：`$BV/apps/pico-apk/.../e2ee/BuffinLocalBridgeServer.kt:42` 进程级 32 字节 base64url bridge token，"valid strictly for this process's loopback bridge"，`:507` 常量时间校验 `device:<bridgeToken>`；真实 daemon deviceToken 不进 WebView JS（digest §2.7）。
- ADB 零接触：`$BV/scripts/spacepro-auto-pair.mjs:463-478` 用 `connection.client.pairing.start.mutate()` 取 offer，经 `ensureEnrollment` + run-as spool（`:18-22` `PKG='dev.buffin.spatial'`、`SPOOL='cache/spacepro-pairing.json'`、`ACTION='dev.buffin.spatial.PAIR_STAGED'`）投递，`$BV/apps/pico-apk/.../platform/LaunchActivity.kt:42-44` 收到 `StagedPairing.ACTION` 后 `StagedPairing.consume(...) { offer, name, sync, replace, onResult -> state.pairWithInput(...) }`；Manifest `:51-54` 注册该 action，`:43-50` 注册 `buffin` scheme。脚本有完整单测 `$BV/scripts/spacepro-auto-pair.test.mjs`（本次未重跑）。
- 摩擦点：正式 release 包没有相机/扫码/NSD（步骤 1），`PairingLinkField.tsx` 只是单行密码式输入（digest §2.7）；`spacepro-auto-pair.mjs:23-25` 的 `MANUAL` 常量与 `checkHeadset` 对非 debuggable 包走 MANUAL 提示（run-as 不可用）；Mac 桌面 apps/desktop 没有任何 PICO 配对入口（digest §2.7）。

**阻断点**：两条路线的"零手工配对"目前都等价于"有人在 Mac 上跑一次 ADB 脚本 + 头显装 debuggable 包"。对本次比赛演示（设备上两个包都是 DEBUGGABLE，本次 dumpsys 实测）这不是阻断；对商店/普通用户是阻断。Persona 的产品化配对路径（QR 扫码 + OPAQUE 密码）代码已在 PR 里；Buffin 的产品化路径缺扫码 UI 和 Mac 端 QR/短码入口。

**最小改动**

- 演示：直接用现成 auto-pair（Persona 测试我已复跑 8/8；Buffin 脚本有 dry-run）。把"恢复 reverse（步骤 0）→ 跑 Persona/Buffin auto-pair → 头显进已连接态"写成 kit 的一个 `spacepro agent-loop pair` 编排命令（或一个 shell 脚本），一次完成，避免人工记端口/serial。
- 产品化：Persona 把 `QrPairingScanActivity` 在空间 UI 里露出入口（strings 已有 `spacepro_settings_hooks_launch_qr`，`$P/.../values-zh/strings.xml:123`，但文案是"打开 PICO 系统扫码入口"，需确认走的是系统扫码还是自有 ZXing Activity）；Buffin 补一个 ZXing/CameraX 扫码页或把 `buffin pair --json` 的 offer 做成 Mac 桌面端显示的短码+QR（终端 QR 密度过高不可扫，digest 已实测判断），并在 release 流程里验证 run-as 不可用时的 QR 路径。

---

### 步骤 3｜列出项目（选 Mac 工程）：Persona【半】（Web 全量文件/工作区 API 齐备；原生快速启动只自动猜 cwd，无项目选择器）；Buffin【通】（显式项目/任务/目录浏览器，新 PR head 已完整）

**Persona 证据**

- Hub 有完整的机器文件与工作区 API：`$P/server/internal/hub/machine_files.go:21-30` 注册 `GET /api/v1/machines/{mid}/files/roots|list|preview|tail|download`、`PUT files/content`、`POST files/create`、`PATCH files/entry`、`DELETE files/entry`、`POST files/upload`；`$P/server/internal/hub/files_routes.go:10` 注册 `GET /api/v1/machines/{mid}/dirs` 代理节点 `dirs.list`；`$P/android/core/hub/src/main/kotlin/persona/core/hub/HttpAgentCreationService.kt:67-70 directories()` 调 dirs，`:160-194 workspaces()/workspaceCatalog()` 调 `GET /api/v1/workspaces` 并按 machineId 过滤、聚合错误源。
- 原生快速启动的目录解析是"自动猜"：`$P/.../SpatialAppController.kt:856-861` 在未显式传 cwd 时取 `creator.directories(targetMachineId, "").dirs.recent.firstOrNull{it.path.isNotBlank()}?.path ?: entries.firstOrNull{it.isGit}?.path ?: dirs.path ?: "~"`。原生 `AgentsPane` 的 LauncherPicker（`$PI/.../AgentsPane.kt:183-228`）只选 launcher（runtime），没有目录/项目选择控件。
- 但 PR 打包的生产 Web 里有完整的 Machines/Files/Terminal/工作区界面（887 资产整包；`HubWebGateway` 透传上述全部路由），用户在头显 Web 工作台里可以像桌面一样选工程；`$PI/web/src/lib/spacepro-window.ts:9-17` 的 `openSpaceProWindow(machine, session?)` 还能从 Web 手势开原生 Agent/RemoteScreen 窗（`/_spacepro/window?type=agent|screen&machine=&session=`）。

**Buffin 证据（这一步是两条路线中做得最贴题的）**

- Buffin 的产品模型就是"目录是机器的抽象，项目/任务是人的抽象"（`$BV/AGENTS.md` Product theses 第一条）：任务拥有至多一个 workspace，选目录即选 Agent 能看到什么。
- 新面板有完整的主机目录浏览器：`$BV/apps/spatial/src/components/AgentLaunchPanel.tsx:175-298 AgentLaunchDirectory`（目录输入、浏览按钮、结果列表、`launch.folderFailed/loading/noFolders` 状态、父目录 `launch.parent`、选择按钮 `launch.chooseFolder`）；数据动作在 `$BV/apps/spatial/src/model/agent-launch.ts:87-89 listHostDirectory → client.fs.list.query`，`:128-135 workspaceIntent` 校验目录存在且 `isGitRepo` 时生成 `checkoutDir`，`:137-150 createProject/createTask`（`projects.create` + `tasks.create` 带 `workspace:{mode:'import',…}`），`:152-156 assignTaskWorkspace → git.importWorkspace`。
- 编排 UI 三段式：`$BV/apps/spatial/src/components/CreateOrImportSheet.tsx:700-745` 在 `agent` tab 渲染 `<AgentLaunchPanel>`（`:716`），无项目时先 `FirstProjectForm`（`:707-718`），建任务后跳到 agent tab 并保留 project/task 回执；入口是主甲板右上角 `.launch-agent-button`（`$BV/apps/spatial/src/components/PrimaryDeck.tsx:337-345`，`onClick={() => props.onOpenCreateSheet('agent')}`）。
- 真实后端有项目数据：本次 `buffin project list --json` 实测返回 "PICO XR 验收"（`01a23b2b-fc84-…`，描述"本次头显界面联调"）、"Personal"、"Buffin" 等项目。
- Diff 视图还能在同一任务的多个 worktree（含 sibling worktrees）间切换：`$BV/apps/spatial/src/components/DiffReviewView.tsx:24-33`。

**阻断点**：Persona 原生快速链缺一个"选项目/目录"的一等控件（能力在 Hub 和 Web 里都有，只是原生 LauncherPicker 没接）；Buffin 该链代码完整且已进 PR head，但**设备上安装的 00:35 旧 APK 不含它**（`AgentLaunchPanel.tsx` 在 PR 旧 head `7fa9de34` 不存在，已实测），且它要连上匹配协议的 daemon 才能用（步骤 5）。

**最小改动**

- Persona：在 `$PI/.../AgentsPane.kt` 的 LauncherPicker 同层加一个目录行，直接复用 `SpatialAppController` 已有的 `quickAgentLaunchers` 同款 `HttpAgentCreationService.directories()`（controller `:856` 已在内部调用，只需把结果暴露给 UI），列出 recent + git 目录；约 1 个 Compose 行 + 状态。或者更省事：原生"新建会话"直接打开 Web 的 New Agent 路由（生产 UI 已有项目/目录/模型全套），用 `spacepro-window` 桥开原生窗。
- Buffin：从 `$BV` 当前 head 构建并安装新 APK（Android 构建不在 CI，需本机 JDK21+SDK35，按 `apps/pico-apk/README.md`），并先解决协议匹配（步骤 5）；代码侧无需再补。

---

### 步骤 4｜列出/恢复既有会话（resume）：Persona【通】（三 runtime 服务端集成+活进程证据）；Buffin【半】（Claude/Codex 原生会话扫描导入完整且有归属校验，但无 Antigravity）

**Persona 证据**

- Hub 会话列表/历史 API：`$P/server/internal/hub/session_routes.go:9 GET /api/v1/sessions → h.listSessions`、`:12 GET /api/v1/sessions/{mid}/{sid}/items`（流式条目）、`:13-14` 图片/可视化、`:17` `…/full`；原生状态里维护 `sessions/agentSessions`（`$P/.../SpatialAppController.kt:884-892` 新建后把 session 插到列表头并选中）。
- 三 runtime 服务端集成：`$P/server/internal/hub/agent_settings_routes.go:10-23` 同时注册 `claude-settings`、`codex-settings`、`agy-settings`（GET/PUT）；`$P/integrations/antigravity/` 是完整 Antigravity 集成（companion/mcp-proxy/install/desktop + 测试），并有活的 ACP 冒烟脚本 `$P/scripts/test/agy-live-smoke.mjs:1-24`（经 `integrations/antigravity/lib/acp.js` 做 ACP 握手、探测 `~/.gemini` 会话库，"sends no prompt and spends no tokens"）。
- 本机运行证据：Antigravity runtime companion PID 2970 在跑（`ps` 实测命令行含 `~/.persona/runtime-packages/persona-antigravity-runtime/4bfc5a64053319c6c…/companion.mjs --socket … --agy`）；Persona Hub health features 含 `launcher_switch`。
- 头显侧会话列表 UI：`$PI/.../ui/AgentsPane.kt` 有会话行（`:141` 起渲染 label、`:176` 用 `agentStateLabelRes(session.foldedState)` 显示折叠状态），左轨/筛选（`:81 SpatialSegment`）；PR 真机证据（digest §2.6，QA #392 截图）显示头显上看到真实 Claude 对话、用量日历与 4 台 Mac。

**Buffin 证据**

- 原生会话扫描与导入链：`$BV/apps/spatial/src/model/daemon-adapter.ts:134-168 scanNativeSessions` 对每个已安装 provider 调 `client.agent.nativeSessions.list.query({agentRuntimeId})`，映射标题/模型/cwd/分支/消息数/更新时间；`:261-264 importNativeSession → client.agent.nativeSessions.import.mutate({agentRuntimeId, externalId, taskId})`。
- 零接触脚本里的归属校验是全矩阵最严谨的：`$BV/scripts/spacepro-auto-pair.mjs:369-437 importNativeSessions` 先用 `client.model.read` 取 coreModel 实体算出 `workspaceOwnership`，只导入"cwd 唯一归属于本次 `--workspace` 对应任务"的会话（`:372-379`），再用 `readGitSync(['remote','get-url','origin'], dir)` 比对记录的 origin（`:358-367,400`），来源歧义的 ID 进 blocked 集合（`:396-403`），按更新时间排序、每 runtime 限额默认 3（`:33 --import-limit`、`:415`）。
- 头显 UI：`CreateOrImportSheet` 的 import tab + `use-native-sessions.ts` + LeftWingNav 会话列表；digest 记录 dry-run 曾发现 31 个 Claude Code + 60 个 Codex 会话。
- **Antigravity 缺口（本次硬核实）**：在 `$BV/apps/daemon/src`、`$BV/packages/api/src`、`$BV/packages/client/src` 和 auto-pair 脚本里 `rg -ni "antigravity|/\.gemini|builtin-agy|\"agy\""` 零命中；daemon 内置 runtime 只有 `builtin-claude-code`（`apps/daemon/src/agent/runtimes/claude/config.ts:211`）、`builtin-codex`（`apps/daemon/src/agent/runtimes/codex/module.ts:10`）、`builtin-scripted`（`runtimes/scripted/module.ts:10`）、ACP 系 `builtin-cursor`/`builtin-opencode`（`agent/acp/module.ts:17,20`）、`builtin-grok`（`agent/acp/grok/module.ts:11`）。`ProviderIdentity.tsx:18-21` 的内置名映射也只有 Claude Code/Codex 两个。本次 `buffin session list` 实测的 6 个会话 provider 分布同样没有 agy。

**阻断点**：Buffin 无法列出/恢复/新建 Antigravity 会话——而任务明确要求三 runtime。Persona 三 runtime 齐全且 agy 伴侣在本机活着。

**最小改动**

- Buffin：照 `apps/daemon/src/agent/acp/` 既有 ACP 框架加一个 `agy` runtime 模块（Persona 的 `$P/integrations/antigravity/lib/acp.js` 已验证 agy 的 ACP 握手与方法路由，可作协议参考；注意哈基米/官方 Antigravity 的地区与版本问题，digest §2.9），并在 native session 发现里加 `~/.gemini/antigravity` 会话目录扫描；`ProviderIdentity.builtInNames` 加 `builtin-antigravity`。这是半天到一天的工作量，且 Buffin 有"新 runtime 在 daemon 贡献、客户端按契约显示"的明确架构约定（`$BV/AGENTS.md` Working agreements 中 Agent runtime 段）。
- Persona：无需补 runtime；只需保证隧道/配对恢复后在真机复验 agy launcher 出现在 `quickAgentLaunchers` 返回里（活 Hub 的 `agy-settings` 路由与 agy companion 进程都在）。

---

### 步骤 5｜按 runtime 启动新会话（含品牌 icon/模型/速度/权限）：Persona【半】（启动 API 与三 runtime/模型契约完整且在 PR head；原生 UI 只选 launcher，模型/权限选择在 Web 里；WIP 打磨未提交）；Buffin【半→新代码已通但被协议轨卡住】（AgentLaunchPanel 把品牌/模型/速度/配置全做了，PR head 已推 CI；但 protocol 32 APK 与用户常驻 protocol 7 daemon 硬冲突，且无 agy）

**Persona 证据**

- 启动契约完整：`$PI/.../SpatialAppController.kt:839 startQuickAgentSession(machineId, agent="claude", cwd, launcherName)`；构造 `AgentStartRequest(machineId, cwd, launcher, agentType=normalizedAgent, async=true)` 调 `HttpAgentCreationService.start`（`$P/android/core/hub/src/main/kotlin/persona/core/hub/HttpAgentCreationService.kt:71-93`），POST `/api/v1/sessions`（`:75`）带幂等 operation 头（`:78`，`ProtocolCompatibility.operationHeaders`），130s 读超时（`:33`），丢失响应走 `GET /api/v1/ops/{operationId}` 对账（`:94-114`，路由 `$P/server/internal/hub/http.go:106`），409 scope 拒绝把 Hub 的本地化原话作为 Rejected 文案（`:84-85`）。
- launcher/模型/权限元数据：`HttpAgentCreationService.kt:51-66` `GET /api/v1/machines/{mid}/launchers` 返回 `launchers/unavailable/tiers/tiers_profile/default_opens`；`:121-133` `GET …/launchers/{name}/models`（75s，Hub 要启动一次 launcher CLI 取模型）；`:115-120` `GET /api/v1/model-config/purposes/agent.new`。`AgentLauncher` 模型（`$P/android/core/contracts/src/main/kotlin/persona/core/contracts/api/AgentCreationService.kt:243-266`）含 `agentType`（默认 claude）、`model`、`assistant`、`health`、`displayName`、`promptOptional`、`permissionModes`（Codex/OpenCode/Grok 的权限模式；Claude Code 走自己的五档）、`source`、`supervisionPolicy`。
- runtime 归一化含 agy：`$P/.../SpatialAppController.kt:3063-3064` `normalizeQuickAgentId` 把 `"antigravity","agy","antigravity-cli" -> "agy"`。
- 启动后体验：成功即把会话置顶、切到 Agents 目的地、`openAgentInSubwindow(key, SubwindowTab.Chat)`（`$P/.../SpatialAppController.kt:907-909`）；原生弹出窗注册在 `$PI/android/spacepro/.../Main.kt:41-52`（`WindowContainer` 960×680 → `DetachedAgentWindow`）。
- 品牌/模型/速度现状：原生 LauncherPicker 只显示 `launcher.title`（`$PI/.../AgentsPane.kt:228`），没有 runtime 品牌图标组件、没有模型/effort 选择控件；这些能力在生产 Web 的 New Agent 流程里（`$P/web/src/core/NewAgentSlots.tsx` 等，且活 Hub health 有 `model_configuration/assistant_model_pick/launcher_switch` feature）。`$P` 脏 WIP 新增了 5 个 Lucide 矢量图标（`ic_lucide_arrow_up/message_circle/messages_square/mic/terminal.xml`，未跟踪）和文案，但还没有 Claude/Codex/Antigravity 官方品牌 mark。

**Buffin 证据（用户点名的四项这次几乎全补上了）**

- 启动+配置一条龙：`$BV/apps/spatial/src/model/agent-launch.ts:181-202 launchAgent` 先 `fs.treeInfo` 校验任务 workspace 未变（`:183-186`），再 `sessions.create` 带 `model/sessionConfig`（`:158-171`），有首轮 prompt 时用幂等 messageId 调 `agent.messages.submit`（`:173-179`），确认丢失返回 `{status:'prompt-failed', messageId}` 供重试（`:196-199`）；会话内改模型/档位走 `agent.reconfigure`（`:116-126`）。
- 模型/速度/权限字段按能力门控：`agent-launch.ts:60-81 launchFieldsForModel` 从 `sessionConfig` 取 `effort/contextWindow` 字段，按模型 capabilities 的 `supported/unsupported` 决定选项或隐藏（这正是"速度"选择的契约层；UI 在 541 行的 `SessionSettingsPanel.tsx`，最新提交 `f731e251/a22d4c80` 修了"用桌面 locale 显示速度控件"）。
- 品牌身份：`$BV/apps/spatial/src/components/ProviderIdentity.tsx:76-94` 显示 runtime 名 + 头像；头像优先用同源内容寻址 PNG（`model/provider-art.ts:1-12` 从 `<meta name="buffin-provider-art" data-sha256>` 读 `./provider-art/<sha256>.png`，加载失败回退系统字体首字母 `:25-37,52-73`）。商标处理是认真的：`ProviderIdentity.sources.md` 记录 2026-12-04 核查 Anthropic/OpenAI 商标条款与 Codex Apache-2.0 商标保留，**公开构建只用系统字体首字母，不随仓分发第三方 logo**；私有构建用 `apps/pico-apk/scripts/prepare-private-provider-art.swift`（140 行）从本机已装 macOS App 抽 192px 图标并算 SHA256，经 `private-provider-art.init.gradle:19-23` 校验后注入 `spatial-web/provider-art/`。但该脚本的来源映射只有两条（`prepare-private-provider-art.swift:84-85`）：`com.anthropic.claudefordesktop→Claude→builtin-claude-code`、`com.openai.codex→ChatGPT→builtin-codex`，**没有 Antigravity/哈基米（`com.google.antigravity`）映射**；`apps/spatial/public/provider-art/` 目录在 PR 树中不存在（公开包无图标资产）。
- 测试与 CI：新面板带 `agent-launch-panel.test.tsx`（412 行）、`agent-launch-daemon.test.ts`（123）、`session-settings-panel.test.tsx`（225）、`provider-identity.test.tsx`（91）、`provider-art.test.ts`（34）；PR head CI 这些 TS 测试随 shard 跑（本次 `gh pr checks` 多数 pass）。

**协议硬冲突（Buffin 步骤 5 的当前第一阻断，本次实测）**

- PR 主线契约是 protocol 32：`$BV/packages/api/src/hello.ts:30 export const PROTOCOL_VERSION = 32`，`$BV/apps/pico-apk/app/build.gradle.kts:11-15` 构建时读该常量并 `check(daemonProtocol == 32) { "Review the PICO codec for the current Buffin protocol before building." }`，`:33` 还把 `DAEMON_PROTOCOL` 烤进 BuildConfig。
- 用户 Mac 常驻 daemon 是 protocol 7 轨：`$B/packages/api/src/hello.ts:17 export const PROTOCOL_VERSION = 7`；运行中的 PID 2675 是 2026-11-21 从 `~/buffin/apps/daemon/dist` 启动的旧构建，health 自报 commit `93ec8932…`（digest 指其为 protocol 7）。
- 设备上 00:35 安装的 `dev.buffin.spatial` 是 protocol32 包（dumpsys 时间与 PR 旧头吻合）。protocol32 客户端连 protocol7 daemon 会在 hello 握手被拒，脚本侧把它翻译成 `ProtocolInvariantError` 提示（`$BV/scripts/spacepro-auto-pair.mjs:492-495`："Buffin connection refused … Check that the daemon and headset builds match"）。
- Codex 已意识到并在补救：PR 分支最近 12 个提交里有一串 `build(spatial): retain the (localized) protocol 7 agent controls`（`53aa37e9/73dc4750/4dad1a83` 等，`4dad1a83` 是合并 `a309842d` 与 `f4b38ee3` 的 merge），把新 AgentLaunchPanel 回移到 protocol 7 兼容线；但 `$BV` 当前 `hello.ts` 仍是 32，说明"PR 主线 APK=32"与"用户活 daemon=7"的双轨尚未收敛成一个可安装的匹配组合。digest 记录设备上曾有 QA32/标准/p7 三个 APK 与隔离 daemon 反复切换（`dev.buffin.spatial.qa32` 仍在，00:43 更新）。

**阻断点汇总**：Persona 原生 UI 缺模型/目录/品牌 mark 的一等控件（但 Web 路径全有，且后端契约与活 Hub feature 已就绪）；Buffin 代码层已把用户点名的 icon/交互/权限/速度/模型做完且测试齐备，但 (a) 没有与活 daemon 匹配的可安装 APK 组合（协议 7/32），(b) 没有 Antigravity runtime 与图标映射，(c) 新面板 APK 尚未构建装机（设备包是旧的）。

**最小改动**

- Persona：把 `HttpAgentCreationService.launcherModels`（已实现）接到原生 LauncherPicker 之后的二级选择（模型 + effort/权限模式），品牌 mark 用与 Buffin 相同的"私有构建抽本机 App 图标、公开构建首字母"策略（Claude/Codex/哈基米三个 bundle 都在本机）；或在原生"新建"里直接承载 Web New Agent 页。把 `$P` 的 24 项脏 WIP 收口成一个提交并更新到 `$PI` PR 分支（注意 `$PI` head 已含同链旧版，需以 `$P` 打磨版为准做一次对齐，避免两条线分叉）。
- Buffin：先定协议策略——最快演示是用 `$B`（protocol 7 源，已含同样的 AgentLaunchPanel 提交 `f4b38ee3` 等）构建 p7 APK 对接当前常驻 daemon（但运行中的 daemon dist 是 11-21 旧码，新面板依赖的 `agentRuntimes.sessionOptions/agent.reconfigure` 等过程需确认 dist 已含：我在 `~/buffin/apps/daemon/dist/trpc/services.js` 与 `dist/agent/` 下 grep 到 `sessionOptions`/`reconfigure` 符号，说明磁盘 dist 已较新，但**运行进程未重启**，是否加载新过程需在维护窗口重启 daemon 或起隔离 `~/.buffin-dev`（端口 19524，AGENTS.md 有隔离配方）验证；按 Buffin 仓库规则重启 daemon 涉及 SQLite 迁移，不能贸然做）。或者起 protocol32 隔离 daemon + 装 `$BV` 新 APK 走完整新链。二选一，不要继续维护三个 APK 轨道。

---

### 步骤 6｜流式输出：Persona【通】（Hub WS + 网关透传 + 生产 Web 成熟流；真机有证据）；Buffin【通】（tRPC 订阅 + session-fold 折叠 + xterm 流，代码/测试/CI 完整，真机旧版有证据，新面板未装机）

**Persona 证据**

- 服务端 WS 入口 `$P/server/internal/hub/http.go:130 api.HandleFunc("GET /api/v1/ws", h.serveWS)`；会话条目经 `session_routes.go:12` items 与 WS 事件流到 Web；Hub health 含 `ws_notify` feature。
- 网关 WS 透传：`$PI/.../HubWebGateway.kt:325 relaySocket`，`:335` 连接成功、`:338-343` 双向转发 Text/Binary frame、`:329` finish 关闭码；SSE 即时 flush（digest §2.6）。
- Web 侧 cookie 握手 `$PI/web/src/lib/spacepro-session.ts:22-28`；会话状态与流式渲染是生产 Persona Web 的既有能力（PR 整包），Codex 可视化目录里的 workbench 截图（`~/.codex/visualizations/2026/12/03/01a23b0a-…/` 14 张 PNG，digest §2.10）显示 Plan→Develop→Review 流水线、审批卡、流式会话的高完成度桌面 UI。
- 原生侧 `AgentSubwindowContent.kt`（`$P` 脏改文件之一）承载 Compose 聊天流；`RfbProtocol.kt`（同批脏改）是远程屏幕帧协议，配合 `RemoteScreenWindow`（`$PI/.../Main.kt:61-71`，1120×700）显示 Hub `/screen` 终端画面（路由 `session_routes.go:38-41`）。

**Buffin 证据**

- 订阅引擎：`$BV/apps/spatial/src/model/use-live-subscriptions.ts:18` 注释列出 `model.sync`、`agent.events`、`agent.signals`、`git.*Deltas`；`:101` 订阅 `subscribeModelSync`（断线 reopen 重订）、`:127` `subscribeAgentSignals`、`:144` 对活跃会话订 `agent.events`、`:182-219` 订 `git.diffDeltas`。适配器实现见 `daemon-adapter.ts:175-231`（`holdSubscription` 自动重开 + resumable item 的 event/resync 处理）。
- 折叠渲染：`$BV/apps/spatial/src/components/SessionFoldView.tsx`（454 行）消费 `@buffin/session-fold` 的 folded turns/steps，`SessionStepCard.tsx` 渲染工具步骤/思考/审批/AskUser；新提交 `bb41d64a` 对 SessionFoldView +120 行适配启动面板。
- 终端流：共享包 `packages/terminal-view`（@xterm/xterm 6 + addon-fit），`$BV/apps/spatial/src/components/TerminalPaneView.tsx:1` 导入 `TerminalViewport`，`:9-15` 懒加载，`:92-117` 选择/重连/挂载 xterm（"Mount xterm only for a confirmed attachment"）；原生桥 `BuffinLocalBridgeServer.kt:138` `/trpc` WS 通道、终端 `/terminal` 通道（`:29` 注释列出 `/health`,`/trpc`,`/terminal`），`:198` 首帧 connectionParams/open frame，`:244` 并发泵 tunnel↔本地 socket。
- 真机证据（旧 PR 头）：digest §2.7 记录 QA #400 在头显看到实时 `BUFFIN-CLAUDE-OK→BUFFIN-CODEX-OK`、Diff/Terminal、3D 拓扑；PR 描述记录 protocol32 APK 在真实 Windows ConPTY 通过 ANSI/resize/退出测试。本次我用 CLI 读到活 daemon 的真实 run 记录（会话 `01a23b2d…` 有 `lastRunStartedAt/EndedAt`、`lastRunEnding.status=completed/cause=provider`），证明后端流式/运行台账在真实使用。

**阻断点**：两者代码层都通；Buffin 新 UI（含新启动链的流）需要新 APK + 匹配 daemon 才能在头显复验；Persona 需要先恢复 reverse（步骤 0）。

**最小改动**：无新增代码；按步骤 0/2/5 恢复链路后各录一条 60–90s 一镜到底（启动→流式→工具步骤）即可把"代码通"升级为"真机证据"。

---

### 步骤 7｜审批工具调用：Persona【通】（生产审批 UI + Hub 审批子系统，经 Web 1:1 可达；原生 Compose 审批未独立成件）；Buffin【通】（头显专用 ApprovalCard + 完整决策回传链，语义最细）

**Persona 证据**

- Hub 有独立 `server/internal/approval/` 包（`$P/server/internal` 目录实测）；审批作为 session item/question 流的一部分，决策经 `POST /api/v1/sessions/{mid}/{sid}/messages`（`session_routes.go:16`）与模式路由 `…/modes`（`:27`，model/permission/effort）回传；Web 侧审批语义代码 `$P/web/src/lib/approval-question.ts`、`approval-impact-load.ts`，审批卡发送器 `$P/web/src/views/chat/permission-sender.tsx:8-11` 注释明确"复用 PermissionCard 的 exact approval-card semantics（`actionTone="allow"`、always-expanded radio list、`data-permission-sender` marker）"，`:26-28` 渲染 allow 基调控件。
- 因此 PR #21972 的头显 Web 工作台里，Claude Code 的 "Allow Bash?" 审批卡就是生产 Persona 的同一组件（Codex 可视化 PNG 中可见真实审批卡与"Show raw input/外发警告"抽屉，digest §2.10）；网关透传消息与 WS，审批决策链路不经过任何重写。
- 原生 `android/spacepro` 模块没有独立 ApprovalCard 组件（`ui/` 文件清单中无 Approval*）；原生 `AgentSubwindowContent.kt`（脏改中）若要在 Compose 内渲染审批需要自己接 item 流——当前最稳的审批路径是 Web 窗。

**Buffin 证据（头显原生审批体验最完整）**

- `$BV/apps/spatial/src/components/ApprovalCard.tsx`（123 行）：`:14-21` props `onDecide(approvalId, optionId, effect: 'approve'|'deny')`；`:42` 注释"Renders an ApprovalPart with calm outlined confirm and >=24px separated deny control"（符合 spatial-lint 破坏性操作间距规则）；`:84-92` 遍历 `part.options` 渲染按钮，点击调 `onDecide(part.approvalId, option.optionId, part.effect)`；工具名/命令/目标的本地化取 `SessionStepCard` 的同一映射（`:34-38`）。
- 接线：`SessionFoldView.tsx:42` 声明 `onDecideApproval`，`:427-428` 把 `(approvalId, optionId, effect) => onDecideApproval(session.id, …)` 传给卡片；`PrimaryDeck.tsx:64,137` 透传；`$BV/apps/spatial/src/model/use-workbench-mutations.ts:109` 调 `live.respondApproval(sessionId, approvalId, optionId)`；适配器 `daemon-adapter.ts:267-270` → `client.approvals.respond.mutate({sessionId, approvalId, optionId})`。
- 选项语义覆盖允许一次/本轮/本会话/记住/总是允许/拒绝并停止及命令/文件/目录作用域（digest §2.6 据 i18n 219 键与 ApprovalCard 实现）；并区分"答复未达 agent"与"请求已结束"（`approval.deliveryFailed/alreadySettled`，digest 记录）。审批事件经 `agent.events` 订阅实时到达并折叠进时间线（`use-live-subscriptions.ts:144`）。
- 安全侧：审批决策走加密隧道与 tRPC 契约；OpenLark 那条 `:3399` 无令牌审批总线的问题不属于这两个仓（本审计范围外）。

**阻断点**：无代码缺口；共同前提仍是连通性/协议。Persona 若要求"纯原生 Compose 审批"则缺一个组件，但 Web 路径已满足闭环且是生产级。

**最小改动**：Persona 演示时把审批发生在 Web 工作台窗（或 DetachedAgentWindow 若其内嵌 Web）；若要原生审批卡，可把 Buffin `ApprovalCard` 的交互语义作为规格，在 `AgentSubwindowContent` 加一个 ApprovalPart 渲染（数据已在 session items 流里）。Buffin 无需改动，装机连对 daemon 即可验。

---

### 步骤 8｜文件 / diff / 终端视图：Persona【通】（生产 Web 全套文件/git/终端 + 草稿/文件桥 + 远程屏）；Buffin【通】（头显专用 DiffReviewView 实时 git + 共享 xterm 终端 + 独立原生窗，工程化最深）

**Persona 证据**

- 文件 API 全套（见步骤 3 引用 `machine_files.go:21-30`）；终端/分屏/git worktree 路由 `$P/server/internal/hub/panes.go:211-230`（panes list/new/close/split/agent/git、tabs close/rename、worktree prepare/create/source/preset/delete/rename/add/status/remove）；会话屏幕回读 `session_routes.go:38-41`（`GET …/screen` 支持 lines/source/format）。
- 头显桥接：Web 草稿镜像 `$PI/web/src/lib/spacepro-drafts.ts`（白名单 draft:/quote: 键 → `/__workspace/drafts`），原生 `remote/WorkspaceDraftStore.kt` 加密按配对+会话隔离、2MB 上限；附件/导出 `spacepro-file-input.ts`/`spacepro-file-save.ts` + 原生 `platform/WorkspaceWebDownloads.kt`/`WorkspaceDownloadFile.kt`/`WorkspaceWebMedia.kt`（系统选择器、UUID 隔离、导出中断保留旧内容，提交 `6ddb6423f`/`1a5c210c3`）。
- 独立空间窗：`$PI/.../Main.kt:41-52` DetachedAgentWindow（960×680）、`:61-71` RemoteScreenWindow（1120×700，承载 Hub `/screen` + 按键映射/Type 栏）；Web 侧 `spacepro-window.ts` 手势开同窗不重载（有 e2e 断言 timeOrigin 不变，digest §2.6）。
- 注意：Persona 的 diff/文件体验就是桌面 Persona 的 Files/Git 面板，密度高；`$PI/web/src/views/spacepro.css`（158 行）只做了 44px 控件/48px shell/focus 轮廓/窄屏抽屉/reduced-transparency 适配，没有为 VR 重排 diff 视图。

**Buffin 证据**

- Diff：`$BV/apps/spatial/src/components/DiffReviewView.tsx`（369 行）支持工作树选择（含 sibling worktrees，`:24-33`）、暂存/未暂存/未跟踪计数（模型 `SpatialWorktreeItem`）、单字母 git 状态码（`:38`）、统一 diff hunk 表格与 `+/-` 行标记/语义 class（`:59-92`）、二进制状态、读改动行；数据走 `git.statusSnapshot`/`git.diffFile`（`daemon-adapter.ts:232-247`）与实时 `git.statusDeltas`/`git.diffDeltas` 订阅（`:197-231`）；daemon 侧真实 git 模块有 `test:real-git` CI tier（`$BV/AGENTS.md` 每日命令表与 CI 说明），PR CI "Integration tiers" 本次实测 pass。
- 终端：共享包 `packages/terminal-view` 被桌面与头显共用（PR 中桌面 TerminalTabView 重构消费同一包，+26/-289，digest §2.7）；头显 `TerminalPaneView.tsx` + `spatial-terminal-theme.ts`；任务内新建终端、终端列表、显式"接管"（接管断开其他查看者但 shell 继续）、断开/重连/关闭；独立终端窗经 `BuffinPicoHostBridge.openSecondaryWindow`（`BuffinPicoHostBridge.kt:90`）开原生 `BuffinDiffWindow` 同类的 detached 容器（`apps/pico-apk/.../ui/BuffinDiffWindow.kt` 存在），零 PTY 连接直到 Take over（digest §2.7）。
- 原生 3D 拓扑把项目-任务-会话画成图（`ui/BuffinTopologyVolume.kt` 702 行 + `TopologyStage.tsx`），跨容器用 BroadcastChannel + 原生 `buffin:focus`/`buffin:autoSyncNativeSessions` 同步，`BuffinPicoHostBridge.notifySelection`（`:135`）把选择回传原生。

**阻断点**：均无代码缺口。Buffin 的 diff/终端是为头显重做且有实时增量；Persona 是生产桌面能力平移（完整但 VR 阅读密度待真机验证）。

**最小改动**：不需要新功能；比赛演示建议各录一段"审批后打开 diff → 看到 agent 改的文件 → 开终端接管"的视频。Persona 若担心 VR 内桌面密度，可把 `spacepro.css` 的 diff/文件页字号/行高再调一档（小改）。

---

### 步骤 9｜通知与注意力：Persona【半】（Hub 推送能力+Web 角标/通知齐全；spacepro 原生模块无系统通知通道）；Buffin【半】（应用内注意力 cue/角标/跨窗同步完整；无 Android 系统推送，App 后台即不可达）

**Persona 证据**

- Hub 有通知环与推送路由：`$P/server/internal/hub/notifyring.go:149` 注释涉及 capability 与 push route、socket 同决策；`$P/server/internal/apns/` 包存在（iOS/macOS 推送）；health features 含 `ws_notify`。
- Web 工作台有注意力聚合（Codex 截图可见 "To Decide 2 / Needs you 5 / In progress 10" chips 与左轨角标，digest §2.10）；原生控制器用 `bannerNotice` 做错误/拒绝横幅（`$P/.../SpatialAppController.kt:898,918,957` 等），会话有 foldedState。
- 但对 `$PI/android/spacepro/src/main/kotlin` 搜 `NotificationChannel|NotificationManager` 零命中——头显原生壳没有 Android 系统通知；注意力只在 App 前台的 Web/Compose 内。PICO 国行无 GMS（digest 设备事实），FCM 不可用。

**Buffin 证据**

- 注意力模型：`$BV/apps/spatial/src/model/model-sync-store.ts:369-380 attentionCueForSession`（`session.waitingOn !== null → 'waiting'`，并聚合"任一会话 waiting"）；`:291` 映射 `waitingOn` 行、`:340` 识别 approval step；`LeftWingNav.tsx:66` 连接状态点（running/waiting）、`:165` 每个会话行用 `attentionCueForSession`；`PrimaryDeck` 与 SessionFold 显示审批/等待。
- 跨窗/跨容器同步：BroadcastChannel + 原生事件 `buffin:focus`/`buffin:autoSyncNativeSessions`（digest §2.7），`BuffinPicoHostBridge.notifySelection`（`BuffinPicoHostBridge.kt:135`）。
- 同样没有 Android `NotificationChannel`（对 `apps/pico-apk` 未做全量 grep，但 Manifest 无 POST_NOTIFICATIONS、文件清单无通知类；本次不把话说满，标注为"未见系统通知实现"）；App 退后台后 WebView/隧道存活受 PICO Phantom 进程杀手与空间窗口生命周期影响（kit 已有 `phantom-fix` 豁免 `/data/local/tmp` 守护，但那是设备侧 sshd/tailcat，不是 APK）。

**阻断点**：杀手闭环的"通知"在两个 App 里都只是**前台应用内注意力**，不是"戴上头显在任意空间界面收到审批提醒"。对演示（App 在前台）够用；对真实日常（用户在别的 App/摘下头显）不够。

**最小改动**

- 短期：演示时保持目标 App 在前台/主窗；用 kit 的 `cast`/截图链路或 OpenLark Spatial Effects Bus（`$P` 生态外的 `nwverse/open-lark` PR #4304 有 `:3399` 审批总线与 `olk spatial approval`，但那是另一条产品链，本次不展开）做外部提醒。
- 产品化最小：两个 APK 各加一个 `NotificationChannel` + 在收到 `waitingOn/approval` 事件时发 heads-up 通知（PICO OS 6 支持 Android 通知；需运行时 `POST_NOTIFICATIONS`），并把审批 deep link 接回现有 `buffin://`/`persona://` 路由；Buffin 还可利用其原生拓扑/VoiceOrb 做空间提示。这是 P1，不阻塞 12-19 演示。

---

## 3. Persona vs Buffin 路线对比与旗舰推荐

### 3.1 逐项对比（证据均来自本次核对）

| 维度 | Persona（`$PI` PR #21972 + `$P` WIP） | Buffin（`$BV` PR #569 head `4dad1a83`） |
|---|---|---|
| 三 runtime 覆盖 | **Claude Code + Codex + Antigravity 一等集成**：`agent_settings_routes.go:10-23` 含 agy；`integrations/antigravity/` 全套；本机 agy companion PID 2970 活；客户端 `normalizeQuickAgentId` 认 agy（`SpatialAppController.kt:3063`） | 只有 Claude Code/Codex 内置 runtime（`runtimes/claude/config.ts:211`、`runtimes/codex/module.ts:10`）+ ACP cursor/opencode/grok/scripted；**全树零 antigravity**（本次 rg）；私有图标脚本也只映射 Claude/Codex（`prepare-private-provider-art.swift:84-85`） |
| "选 Mac 工程" | Hub 文件/workspace API 全（`machine_files.go:21-30`、`HttpAgentCreationService.kt:160-194`），但原生快速启动只自动猜 cwd（`SpatialAppController.kt:856-861`），项目选择在生产 Web 里 | **头显专用目录浏览器+项目/任务模型**（`AgentLaunchPanel.tsx:175-298`、`agent-launch.ts:128-156`），与"目录即抽象"的产品架构一致；活 daemon 有真实项目 |
| 新建会话+模型/速度/权限 | 契约最全：launchers/tiers/models/model-config/permissionModes/ops 幂等对账（`HttpAgentCreationService.kt:51-133`、`AgentCreationService.kt:243-266`），活 Hub feature 已开；原生 UI 只选 launcher，模型选择在 Web | 新面板把模型、effort/contextWindow 能力门控、会话配置、首轮 prompt、reconfigure 全做了（`agent-launch.ts:60-81,116-202`、`SessionSettingsPanel.tsx`），UI 最贴用户点名的"模型选择/速度" |
| 品牌 icon/头像 | 原生暂无品牌 mark；WIP 加了 5 个 Lucide 通用图标；生产 Web 有 Persona 自有品牌与各 provider 名 | 有 `ProviderIdentity` + 商标安全策略（公开首字母、私有构建抽本机 App 图标，`ProviderIdentity.sources.md`），方案可直接复用；但缺 agy 映射 |
| 流式/审批/diff/终端 | 生产 Web 1:1 全量（WS `http.go:130`、网关 `HubWebGateway.kt:325-349`、审批 `permission-sender.tsx`、文件/panes 路由）；VR 适配仅 158 行 CSS | 头显原生重做：SessionFold/ApprovalCard/DiffReviewView/TerminalPaneView/3D 拓扑，语义细、a11y/间距合规、测试密（新面板 900+ 行测试） |
| 配对/信任 | 最强：`persona-hub pair --android` 原语 + 229/254 行脚本 + **我本次复跑 8/8 OK** + 严格解析 + QR Activity + OPAQUE/PKCE + KeyStore + SPKI + 网关 cookie/Bearer | 密码学最硬（TLS1.3+SPKI+KeyStore+进程桥 token），auto-pair mjs 502 行 + 归属校验 + 测试；但正式路径靠 2KB `buffin://` 链接，APK 无相机/NSD，Mac 桌面无配对入口 |
| LAN 发现 | Mac 广播 `_persona-hub._tcp`（`server/internal/mdns/`）+ `persona-link/discover.go`；**APK 无 NsdManager** | 两端都无 NSD/mDNS（APK 零命中；daemon 绑 loopback） |
| 当前可演示性（2026-12-04 04:00） | 设备装的是 03:47 新 debug 包；Mac Hub 活、三 runtime 伴侣活；**但 reverse 8 端口当前缺失**，恢复+跑 auto-pair 后即可端到端（PR 精确包此前已有真实 Claude/Codex 真机证据） | 设备装的是 00:35 protocol32 旧包（不含新面板）；活 daemon 是 protocol7 旧进程；**协议双轨未收敛**，新代码虽推 PR head 且 CI 多数绿，但没有匹配 APK 在头显上 |
| PR/合并/CI 治理 | #21972 OPEN **CONFLICTING**、零 CI check、零 review；但同系列 #21321/#21352/#21777/#21786 已合并进 nwverse/persona，上游有真实评审与 CI 文化；168 个 JVM 测试（digest） | #569 OPEN MERGEABLE、零人工 review；TS CI 15 成功/2 跳过且新 head 检查在跑；**Android 不进 CI**（workflow 零 gradle 引用）；169 文件 +25.5k 行 |
| 稳定性风险 | 设备有 3 份 `com.example.persona.spacepro` LaunchActivity 焦点 ANR（12-03，digest）；包名占位 `com.example.persona.spacepro`、debug 签名 | Android16 IPv6 回环坑已修（`BuffinLocalBridgeServer.kt:67` 显式 `127.0.0.1`）；27 JVM 测试纯 JVM；协议错配是当前最现实故障 |

### 3.2 推荐：以 Persona 为旗舰主线，Buffin 作为交互范式捐赠者与第二实现

**结论：选 Persona 做"杀手闭环"旗舰，Buffin 的头显会话 UX 作为设计/代码参考反哺 Persona。** 理由按权重：

1. **闭环的心脏是"真的能唤起三个真实 runtime"，这一项 Persona 已经成立、Buffin 缺一个 runtime 且协议轨断裂。** 任务定义的杀手闭环明确包含 Claude Code / Codex / Antigravity 三个。Persona 的 Hub 对三者都是生产集成，本机 Antigravity companion 此刻活着（PID 2970），活 Hub health 开着 `launcher_switch/model_configuration/assistant_start_ops`；Buffin 全树没有 Antigravity，且头显 PR 包（protocol32）与用户常驻 daemon（protocol7，PID 2675）现在就握不上手——这不是"再写个功能"，而是要先收敛协议/重启 12 天的 daemon/隔离栈。距 Space Program 截止 2026-12-19 09:00 只有 15 天，确定性最高的路径是 Persona。
2. **Persona 路线的能力完整度是结构性 1:1，不需要在头显端重写审批/diff/文件/模型。** PR #21972 把生产 Web 整包 + 452 行安全网关搬进 APK，审批卡、模型选择、文件/git、终端、通知角标全部复用已上线的 Persona Web（且同系列 4 个 PR 已合并，说明这条集成路线被上游接受）。Buffin 的头显专用 UI 工艺确实更强（折叠时间线、ApprovalCard 语义、实时 diff、xterm、品牌身份），但它是"重新实现一遍产品能力"，在比赛窗口内还要补 agy、补协议、补装机、补真机视频，风险集中。
3. **零接触配对的证据链 Persona 更短且我本次复跑通过。** `persona-hub pair --android` 是产品内原语，auto-pair 脚本 8/8 测试我刚在当前 PR 树亲自跑绿；精确 PR APK 曾在 B3110 上与活 Hub 完成真实 Claude/Codex 会话（digest 记录 SHA 对账与 QA #392 截图）。Buffin 的 auto-pair 脚本同样扎实（工作区归属+origin 校验甚至更严谨），但它的正式配对形态（2KB 链接/终端 QR）对佩戴者不友好，且当前协议错配会让脚本在 hello 阶段就报 ProtocolInvariantError。
4. **Buffin 最有价值的部分可以低成本移植，不需要二选一。** 具体移植清单（都是 UI/契约层，不碰 Persona 后端）：
   - `AgentLaunchPanel` 的"目录浏览器 + 模型/effort 能力门控字段"信息架构 → 补 Persona 原生 LauncherPicker 的目录与模型二级选择（后端 `directories/launcherModels` 已就绪）；
   - `ApprovalCard` 的选项语义（一次/本轮/本会话/总是/拒绝停止 + 送达失败/已结算区分）与 ≥24dp 拒绝间距 → Persona 原生审批或 `spacepro.css` 审批样式规格；
   - `ProviderIdentity` + `prepare-private-provider-art.swift` 的商标安全品牌方案 → Persona 私有构建从本机 Claude Desktop/Codex/哈基米.app 抽图标（注意把 `com.google.antigravity` 加进映射），公开包用首字母；
   - `DiffReviewView` 的实时 git 增量与 `SessionFoldView` 的轮次折叠 → 作为 Persona 头显 Web 的 CSS/组件优化参考（Persona Web 已有数据，缺 VR 密度适配）。
5. **Buffin 不应被放弃，而应作为"第二旗舰/对照演示"并行**：它是两条路线中唯一把"VR 原生 Agent 控制台"做到接近成品的（新面板 + 测试 + CI），如果 Codex 能在 1–2 天内收敛协议轨并补上 agy adapter，Buffin 会是视觉/交互评分（rubric 视觉 15 + 交互 15）更强的参赛作品。建议把 Buffin 的协议收敛与 agy 适配作为独立支线（单一写入者仍是 Codex，本审计只给结论不动代码）。

**什么情况下应改选 Buffin 为旗舰**：如果比赛主打"原生空间交互/UI 工艺"且能接受只演示 Claude Code + Codex 两个 runtime（用户原话最不满的也是 Buffin 端缺唤起能力，而新 AgentLaunchPanel 正是对症修复），并且 Codex 能在 24h 内产出"protocol 匹配的新 APK + 活 daemon 连通 + 真机一镜到底"，则 Buffin 的头显原生体验在评委眼前的冲击力更强。但按"三 runtime 杀手闭环 + 12-19 截止 + 当前断裂点数量"加权，Persona 是更稳的旗舰。

---

## 4. 让 Persona 旗舰闭环在今天/本周跑通的最小行动序列（按顺序，均为最小改动）

1. **恢复并固化隧道（0.5h，最高优先）**：对 `127.0.0.1:15555` 重建 18660/18662/19514 reverse 并 `reverse --list` 验收（本次审计实测映射缺失）；在 kit 加 `spacepro wireless reverse-watch` 周期对账脚本 + LaunchAgent（仿 `dev.gazedrop.pico-file-tunnel` 45s 模式，端口表直接用 `$K/internal/wireless/bridge.go:39`）。
2. **Persona 零接触配对（10min，已验证）**：在 `$PI`（PR head 树）先 `bash scripts/spacepro-auto-pair.sh --serial 127.0.0.1:15555 --dry-run`，再实跑；测试我已复跑 8/8 OK。确认头显 `com.example.persona.spacepro`（03:47 安装的 debug 包）显示"已连接"。若 03:47 的包来自 `$P` 脏 WIP 构建，需确认其配对存储与 PR 树脚本兼容（run-as 写 `persona_spacepro_hub.xml` 的路径未变）。
3. **录第一条端到端证据（30min）**：戴机/无头截图结合，走"已找到电脑卡 → Agents → 选 Mac Studio → 选 Claude Code launcher →（Web 内）选工程/模型 → 发一句 `pwd && git status` → 看流式工具步骤 → 点 Allow → 打开 Files/Diff → 开终端"，用 `pico-cli capture screenshot --spatial` 与 `$K` 的 cast/录屏链路留 60–90s 视频 + 关键帧；这是 PR #21972 最缺的"新 head 真机视频"。
4. **收口原生启动器缺口（数小时，Codex 单一写入者）**：把 `$P` 24 项脏 WIP 与 `$PI` PR head 的同链对齐（PR head `SpatialAppController.kt:824/839` 已是旧版同构实现），补：(a) LauncherPicker 下的目录选择（复用 `directories()`）；(b) 模型/effort 二级选择（复用 `launcherModels()`，活 Hub 已支持）；(c) 品牌头像（私有抽图标脚本加 agy bundle）；(d) 把 `SpaceProV2FlowsTest` 新增用例跑绿。然后 rebase PR #21972 到最新 main（`gh` 实测 CONFLICTING，main 已前进），触发 CI（该仓 ci.yml 仅 workflow_dispatch，需手动 `gh workflow run` 或推提交触发），请上游评审。
5. **Buffin 支线解协议（并行，不阻塞 Persona）**：二选一——(a) 维护窗口重启 `~/buffin` daemon 到 `$B` f4b38ee3 的 protocol7 新 dist（先确认 SQLite 迁移与 `buffin status`），构建 `$B` 线含 AgentLaunchPanel 的 p7 APK 装机；(b) 用 `~/.buffin-dev` + 19524 起 protocol32 隔离 daemon，装 `$BV` 4dad1a83 新 APK。验收标准：`buffin status` 协议与 APK `BuildConfig.DAEMON_PROTOCOL` 一致、头显 EmptyConnectCard 变已连接、AgentLaunchPanel 能列出 provider 与模型。随后补 agy runtime adapter（步骤 4 最小改动）。
6. **比赛闸门（12-19 前）**：选定 Persona 为主提交作品后，补 release 签名/正式 applicationId（当前 `com.example.persona.spacepro` + DEBUGGABLE 不能上架）、Android Gradle CI、30 分钟 soak（赛规要求无崩溃）、中文隐私政策/权限说明、按 `docs/CONTESTS_AND_AWARDS.md` 的 2:45 模板出片；Buffin 若支线成功可作为第二个提交或演示对照。

---

## 5. 风险与边界

- **快照漂移**：Codex 在审计期间仍在高频提交/装机（Persona 包 03:47 重装、Buffin PR head 03:40 推送、CI 03:55 仍在跑）。本文所有行号对 2026-12-04 03:55–04:10 的工作树/PR 状态有效；行动前用 `git -C <path> status -sb`、`gh pr view <n> --repo <owner>/<repo>`、`adb reverse --list` 复核。
- **单一写入者**：按任务约束，本次审计未编辑四个目标仓库、未运行构建、未碰头显设置；后续代码修改应由 Codex 或明确授权的会话在对应 worktree 进行，避免与活跃 Codex 会话同文件冲突（`$P` 的 24 项脏改动与 PR #21972 改同一批文件，是当前最大的合并风险，digest 记录过 pairing 树 reconcile 回退 9978 行的事故）。
- **安全**：两个 auto-pair 都把配对 token 经 run-as 写应用私有目录、日志脱敏；但步骤 0 的 reverse 恢复会把 Mac 服务端口暴露到头显侧（仅 adb 通道，可接受）。不要在任何输出/文档/PR 中复述 Wi-Fi 口令、token、完整序列号或个人路径中的用户名以外信息；本文 IP/序列号已掩码。
- **未独立复验项**：两个新面板的 Vitest/JVM 测试本次未重跑（只读约束下未在目标仓执行构建/测试；Persona auto-pair 的 Python 8 测试是唯一本次亲自复跑的测试）；真机双目 90fps、审批/流式在新 PR head 上的端到端视频仍缺；Buffin 运行中 daemon 是否加载新 tRPC 过程需重启/隔离验证。这些已在各步骤标注。
- **Antigravity 合规**：哈基米/Antigravity 包装线有 ToS/封号风险（digest §2.9），Persona 的 agy 集成走官方 companion/ACP 路径相对稳妥；Buffin 若加 agy adapter 应优先对接官方 `agy` CLI/ACP，不依赖 hakimi 补丁二进制。

---

## 6. 证据索引（本次实际执行的核验命令与关键文件）

**命令（本次运行，输出已并入上文）**

- `git -C /Users/ln/persona|persona-spacepro-integration|buffin|buffin-pico-v32-20261203|pico-space-pro-kit-claude rev-parse --abbrev-ref HEAD / log -3 --oneline / status --porcelain`
- `gh pr view 21972 --repo nwverse/persona --json headRefOid,mergeable,updatedAt,statusCheckRollup`；`gh pr view 569 --repo buffin-ai/buffin …`；`gh pr checks 569 --repo buffin-ai/buffin`
- `lsof -nP -iTCP:18660/18662/19514 -sTCP:LISTEN`；`curl -s -m3 http://127.0.0.1:18660/api/v1/health`、`http://127.0.0.1:19514/health`、`-o /dev/null -w %{http_code} http://127.0.0.1:18660/api/v1/machines`
- `/opt/homebrew/bin/adb devices -l`；对三 serial 分别 `adb reverse --list`；`adb shell dumpsys package com.example.persona.spacepro|dev.buffin.spatial|dev.buffin.spatial.qa32`；`dumpsys activity activities | rg ResumedActivity`
- `launchctl list | rg 'boulea7|gazedrop|open-lark'`；`ps -p 2673,2675`；`ps aux | rg persona-antigravity`
- `/Users/ln/.local/bin/buffin --help`、`buffin session list --json`、`buffin project list --json`（经 python 统计 provider 分布）
- `python3 -I -B /Users/ln/Developer/Personal/persona-spacepro-integration/scripts/test/test_spacepro_auto_pair.py` → 8 tests OK
- `git -C $BV cat-file -e 7fa9de34:apps/spatial/src/components/AgentLaunchPanel.tsx` → absent；`git -C $BV show --stat bb41d64a`
- 大量 `rg -n`/`sed -n`/`Read` 核对上文所有 file:line（含 NsdManager/CAMERA/antigravity/NotificationChannel 等"零命中"断言）

**最关键代码锚点**

- Persona 启动链：`$PI/android/spacepro/src/main/kotlin/persona/spacepro/state/SpatialAppController.kt:824,839`；`$P/android/core/hub/src/main/kotlin/persona/core/hub/HttpAgentCreationService.kt:49-133`；`$P/server/internal/hub/session_routes.go:9-41`；`$P/server/internal/hub/agent_settings_routes.go:10-23`；`$PI/android/spacepro/src/main/kotlin/persona/spacepro/remote/HubWebGateway.kt:111-189,325-349`；`$P/scripts/spacepro-auto-pair.sh:148-251`；`$PI/scripts/test/test_spacepro_auto_pair.py`（8/8 本次复跑）。
- Buffin 启动/会话/审批/diff/终端：`$BV/apps/spatial/src/model/agent-launch.ts:84-216`；`$BV/apps/spatial/src/components/AgentLaunchPanel.tsx:175-361`；`$BV/apps/spatial/src/model/daemon-adapter.ts:134-270`；`$BV/apps/spatial/src/components/ApprovalCard.tsx:14-92`；`$BV/apps/spatial/src/components/DiffReviewView.tsx:24-92`；`$BV/apps/pico-apk/app/src/main/java/dev/buffin/spatial/e2ee/{PairingOfferParser,BuffinE2eeTunnel,SecureBuffinVault,BuffinLocalBridgeServer}.kt`；`$BV/scripts/spacepro-auto-pair.mjs:369-487`；协议冲突 `$BV/packages/api/src/hello.ts:30` + `$BV/apps/pico-apk/app/build.gradle.kts:11-15` vs `$B/packages/api/src/hello.ts:17`。
- 共享基础设施：`$K/internal/wireless/bridge.go:36-39`（8 端口注册表）。

**一句话结论**：杀手闭环的每一步在 Persona 侧都有生产级代码和真实后端/真机先例，当前只差"恢复 reverse 隧道 + 跑一次配对 + 收口原生模型/目录 UI + 解 PR 冲突"；Buffin 的头显原生会话 UX 是更好的交互样板且新启动面板已进 PR head，但协议 7/32 双轨与缺失 Antigravity 使它此刻不能独立完成三 runtime 闭环。建议 Persona 做旗舰、Buffin 做交互捐赠与并行第二实现。

---

## 复核（第二审）

> 复核时间：2026-12-04 04:00–04:12 CST（`date` 实测起点 04:00:39、写入前 04:10:41）。复核人：独立第二审（ skeptical second reviewer ）。
> 方法：不采信本文结论，8 条最承重主张全部用本次亲自执行的 `git`/`rg`/`sed`/`grep`/`gh`/`lsof`/`curl`/`ps`/`launchctl`/`buffin` 与只读 `adb`（`devices`、`reverse --list`、`dumpsys`、`pm path`、`pull` 到 `/tmp/claude-review-second/` 仅作离线取证）重新核对；未在任何目标仓执行 checkout/commit/stash/reset/clean/pull，未编辑目标仓代码，未构建，未向头显安装/启动/输入，未发 GitHub 写操作。序列号按本文规则写作 `PB3110****`，局域网 IP 写作 `<private-ip>`。
> **总判定：✅ 属实 7 条、⚠️ 部分属实 1 条、❌ 不符 0 条。** 审计的代码锚点、零命中断言、测试复跑与旗舰推荐的承重推理经独立复核全部成立；唯一实质问题是快照漂移：Buffin 设备包在审计取证之后（03:57）被并行泳道换成"protocol 7 + 新 AgentLaunchPanel + 私有品牌图标"的匹配新包，本文 §0.4/§3.1/§4.5 中"设备仍是 00:35 旧包、不含新面板、无匹配 APK"的当前态判断已被现场超越（见主张 6 与遗漏 O1）。两条路线共同的硬前提——步骤 0 的 reverse 八端口——我在 04:02 实测仍全部缺失。

### 八条关键主张逐条复核

**主张 1（§0.1、§3.1）：PR #569 head 为 `4dad1a83`；`bb41d64a` 新增 33 文件 +4186 行并带入 866 行的 `AgentLaunchPanel.tsx`；旧 head `7fa9de34` 无此文件；含 5 个新测试；Android Gradle 不在任何 CI。—— ✅ 属实**

- `gh pr view 569 --repo buffin-ai/buffin` 本次实测 `headRefOid=4dad1a83e1573f2d…`、`mergeable=MERGEABLE`、`state=OPEN`；`git -C $BV rev-parse HEAD` = `4dad1a83`，`status --porcelain` 0 项（干净）。
- `git cat-file -e 7fa9de34:apps/spatial/src/components/AgentLaunchPanel.tsx` 返回 `fatal: path … exists on disk, but not in '7fa9de34'`（ABSENT）。
- `git show --stat bb41d64a` = `33 files changed, 4186 insertions(+), 240 deletions(-)`，其中 `AgentLaunchPanel.tsx | 869 ++++`（提交内新增行数）；当前工作树 `wc -l`：`AgentLaunchPanel.tsx` **866**、`SessionSettingsPanel.tsx` **541**、`model/agent-launch.ts` **216**、`ProviderIdentity.tsx` **94**，与本文数字一致。
- 5 个测试确实存在，但路径在 `apps/spatial/tests/`（非 `src/components/` 旁），行数逐一吻合：`agent-launch-panel.test.tsx` 412、`agent-launch-daemon.test.ts` 123、`session-settings-panel.test.tsx` 225、`provider-identity.test.tsx` 91、`provider-art.test.ts` 34。
- `rg -l 'gradle|assembleDebug|assembleRelease' $BV/.github/workflows` 零命中（workflows 仅 `ci.yml`/`pr.yml`/`issue-language.yml`/`tunnel-runtime.yml`/`windows.yml`/`report-red.yml`）；`gh pr checks 569` 本次显示 run `47187081621` 全部检查 pass——含审计时 pending 的 Tests shard 3 与 Browser shard 1，`Merge gate` 亦 pass；检查列表无任何 Android/Gradle 任务。
- 漂移备注：PR `updatedAt` 已由审计记录的 `2026-12-03T19:40:16Z` 变为 `19:58:54Z`（head OID 未变）；04:10 另有新 run `47191598917` 的 Title & description 检查 pending。CI 结论比审计写作时更强。

**主张 2（§0.2）：PR #21972 head 为 `e8c195298`、仍 CONFLICTING、`statusCheckRollup=[]`、无 review；原生"选电脑→选 launcher→一键启动"链已在 PR head 代码中（`SpatialAppController.kt:824/839`、`MainCockpitWindow.kt:245-247`、`AgentsPane.kt:104,183`）。—— ✅ 属实**

- `gh pr view 21972 --repo nwverse/persona` 实测 `headRefOid=e8c195298173a4c5…`、`mergeable=CONFLICTING`、`reviewDecision=""`、`statusCheckRollup=[]`、`OPEN`；`$PI` 工作树干净且 HEAD 即该提交（提交时间 2026-12-04 02:47 +0800）。
- `grep -n` 精确定位 `$PI/android/spacepro/.../state/SpatialAppController.kt`：`:824 suspend fun quickAgentLaunchers`、`:839 fun startQuickAgentSession(`、`:353 fun probeLocalMacHub(endpoint: String = DEFAULT_LOCAL_HUB_URL)`、`:411 fun connectDetectedLocalHub`、`:3228 internal fun parseLocalHealthPayload`——与本文行号逐一吻合。
- `MainCockpitWindow.kt:244-247` 接线 `loadLaunchers = controller::quickAgentLaunchers` 与 `onStartQuickAgent = { … controller.startQuickAgentSession(machineId, launcher.agentType, launcherName = launcher.name) }`；`AgentsPane.kt:104` 调用 `LauncherPicker(target.id, target.displayName, loadLaunchers)`、`:183` 为 `private fun LauncherPicker` 定义、`:228` 渲染 `Text(launcher.title, …)`。
- agy 归一化在 `$P` 脏 WIP 树 `SpatialAppController.kt:3063-3064` 精确命中 `"antigravity", "agy", "antigravity-cli" -> "agy"`（`$PI` PR 树同函数在 `:3330-3331`）；`$P` 确为分支 `fix/spacepro-host-pairing-hardening` @ `0d469c10e` + 24 项脏改动，与别名表一致。
- 行号小瑕疵（不影响结论）：硬编码默认值 `const val DEFAULT_LOCAL_HUB_URL = "http://127.0.0.1:18660"` 在 `$PI` 位于 **:3179**；`:2863` 是它在 `$P` 主检出的行号（本文括号已注明"`$P` 主检出同行号 `:2863`"，但正文把 `:2863` 挂在 `$PI` 句中，略有歧义）。

**主张 3（§0.3、步骤 0）：审计时点三个 ADB transport 的 `adb reverse` 都只剩 GazeDrop `host-23 tcp:9499 tcp:24997`，Persona 18660/18662、Buffin 19514 等 8 个伴侣端口映射全部缺失；kit 注册表固化 8 端口；`com.boulea7.spacepro-wireless` LaunchAgent 只保 tailcat 三桥。—— ✅ 属实（复核时断裂原样存在）**

- 04:02 对三个在线 serial（USB `PB3110****` transport_id:3、`127.0.0.1:15555` id:5、`<private-ip>:5555` id:4，transport id 与审计记录相同）分别执行 `adb -s <serial> reverse --list`，三者输出均仅一行 `host-23 tcp:9499 tcp:24997`。审计记录的网络前提断裂在约 10 分钟后被我独立复现。
- `$K/internal/wireless/bridge.go:36-39` 注释与 `var DefaultCompanionReversePorts = []int{3333, 8081, 18660, 18662, 19514, 9477, 9488, 9499}` 逐字一致；`:345` `parsePortList(reversePorts, DefaultCompanionReversePorts)` 消费默认表；`:640` CLI flag 默认值字符串同为这 8 个端口。
- `launchctl list` 实测 `45961 -15 com.boulea7.spacepro-wireless`（PID 与审计相同，仍在运行）；`dev.gazedrop.pico-file-tunnel` 已注册（周期任务，采样瞬间 PID 列为 `-`、上次退出 0）。
- 两个 auto-pair 脚本自建 reverse 的锚点复核无误：`$P/scripts/spacepro-auto-pair.sh:148-160` 对 18660/18662 执行 `adb reverse` 并用 `reverse --list` 校验；`$BV/scripts/spacepro-auto-pair.mjs:168-179 checkReverse` 用 `--no-rebind` 幂等建立并对"已被其他服务占用"抛错。

**主张 4（§0.5）：两个 Mac 后端活着且是真实数据——Persona Hub PID 2673 监听 18660/18662、health 为 build `202611190505`/commit `6fdddf3d…` 且 features 含 `assistant_start_ops`/`launcher_switch`/`model_configuration`/`ws_notify`/`elicitation`；`/api/v1/machines` 无 token 返回 401；Buffin daemon PID 2675 跑 `~/buffin/apps/daemon/dist/index.js`、health commit `93ec8932…`；`buffin session list` 6 个会话 provider 分布 `builtin-claude-code×3、builtin-codex×1、builtin-opencode×1、local-pi×1`；Antigravity companion PID 2970 在跑。—— ✅ 属实**

- `lsof -nP -iTCP:18660/18662/19514 -sTCP:LISTEN`：PID 2673 `persona-h`（`/Users/ln/.persona/bin/persona-hub run`，进程启动于 2026-11-21 22:03）同时监听 `127.0.0.1:18660` 与 `127.0.0.1:18662`；PID 2675 `node … /Users/ln/buffin/apps/daemon/dist/index.js` 监听 `127.0.0.1:19514`。
- `curl -s -m4 http://127.0.0.1:18660/api/v1/health` 返回 `"build":202611190505,"channel":"release","commit":"6fdddf3d534eae73915606e0b79b8f1e6a099b24"`，features 数组确含 `assistant_start_ops`、`launcher_switch`、`model_configuration`、`assistant_model_pick`、`ws_notify`、`elicitation`；无 token `curl …/api/v1/machines` 状态码 = `401`。
- `curl -s -m4 http://127.0.0.1:19514/health` 返回 `"ok":true,"commit":"93ec89327086bacc0f8986f83a73ae4a96a61912","startedAt":"2026-11-21T14:03:05.777Z"`；uptimeSec 与审计采样值之差和两次采样时间差吻合。
- `buffin session list --json` 本次仍为 **6** 个会话，按 `providerId` 统计恰为 `builtin-claude-code×3`（`01a23b2d` PICO-QA-Buffin、`01a23a65`、`01a1f042` Claude Code 接入验证）、`builtin-codex×1`（`01a1f041`）、`builtin-opencode×1`（`01a1f045`）、`local-pi×1`（`01a1f044`）；`buffin project list --json` 为 3 个项目："PICO XR 验收"（id 前缀 `01a23b2b`）、"Personal"、"Buffin"，与本文一致。
- `ps` 实测 PID 2970 仍为 `node …/persona-antigravity-runtime/4bfc5a64053319c6c80175dbe3766c3ca8a440b8b676686c6be8933af27362ec/antigravity/companion.mjs --socket … --agy`（本文路径省略了中间 `antigravity/` 目录，哈希前缀与 PID 均一致）。

**主张 5（步骤 4，旗舰推荐的承重结论）：Buffin 全树（daemon/api/client/scripts）零 Antigravity；内置 runtime 只有 `builtin-claude-code`/`builtin-codex`/`builtin-scripted` 加 ACP 系 `builtin-cursor`/`builtin-opencode`/`builtin-grok`；`ProviderIdentity` 内置名映射只有 Claude Code/Codex；活 daemon 会话也无 agy。—— ✅ 属实**

- 对 `$BV/apps/daemon/src`、`$BV/packages/api/src`、`$BV/packages/client/src`、`$BV/scripts` 执行 `rg -ni 'antigravity|/\.gemini|builtin-agy|"agy"'`：**零命中**。
- runtime 锚点逐行命中：`apps/daemon/src/agent/runtimes/claude/config.ts:211 id: 'builtin-claude-code'`、`runtimes/codex/module.ts:10`、`runtimes/scripted/module.ts:10`、`agent/acp/module.ts:17`（cursor）与 `:20`（opencode）、`agent/acp/grok/module.ts:11`（grok）；`apps/spatial/src/components/ProviderIdentity.tsx:18-21` 的 `builtInNames` 仅 `['builtin-claude-code','Claude Code']` 与 `['builtin-codex','Codex']` 两条。
- 活 daemon 6 会话 provider 分布无 agy（见主张 4）。对照 Persona 侧 `$P/server/internal/hub/agent_settings_routes.go:10-23` 同时注册 `claude-settings`/`codex-settings`/**`agy-settings`**/`omp-settings`/`grok-settings` 的 GET/PUT，且 agy companion 进程存活——"三 runtime 覆盖 Persona 成立、Buffin 缺一个"这一推荐核心判断经独立复核成立。

**主张 6（步骤 5、§0.4）：Buffin 协议硬冲突——PR 主线 `hello.ts=32` 且 Gradle 构建期 `check(daemonProtocol == 32)` 并把 `DAEMON_PROTOCOL` 烤入 BuildConfig；用户常驻 daemon 是 protocol 7 轨（`$B hello.ts=7`，PID 2675 为 11-21 启动的旧进程）；设备上 `dev.buffin.spatial` 是 00:35 安装的旧包、不含新 AgentLaunchPanel。—— ⚠️ 部分属实（源码冲突完全属实；设备现状在审计快照后已被超越）**

- 代码侧全部核实：`$BV/packages/api/src/hello.ts:30 export const PROTOCOL_VERSION = 32`；`$BV/apps/pico-apk/app/build.gradle.kts:10-13` 读取该常量并 `check(daemonProtocol == 32) { "Review the PICO codec for the current Buffin protocol before building." }`，`:40` `buildConfigField("int", "DAEMON_PROTOCOL", daemonProtocol.toString())`（本文引 `:33`，当前文件该字段在第 40 行，属行号小漂移；`:11-15` 的 check 区间基本准确）。`$B/packages/api/src/hello.ts:17 export const PROTOCOL_VERSION = 7`，且 `$B/apps/pico-apk/app/build.gradle.kts` **没有**协议 check、也没有 `DAEMON_PROTOCOL` 字段（其 BuildConfig 仅 APPLICATION_ID/BUILD_TYPE/DEBUG/VERSION_CODE/VERSION_NAME 五字段，我对 03:38 `$B` debug APK 的 `classes6.dex` 反汇编证实）。`$B/packages/api/src/hello.ts` mtime 为 2026-11-19 03:17，早于 PID 2675 启动时间 11-21 22:03；运行中 daemon 的 `dist/protocol-gate.js` 明确"Compatibility is not negotiated: the declared version must equal this build's"，其 `@buffin/api` 经 `packages/api/src/hello.js` shim 加载当前 `hello.ts`（=7）。"protocol32 客户端握不上 protocol7 daemon"的冲突机制真实存在。
- 但设备态已漂移：我 04:02 `adb -s 127.0.0.1:15555 shell dumpsys package dev.buffin.spatial` 实测 `lastUpdateTime=2026-12-04 03:57:08`（不是本文 §0.4 的 `00:35:49`）；`dev.buffin.spatial.qa32` 仍为 `00:43:02`、Persona 包仍为 `03:47:17`、前台仍是 `com.follow.clash/.MainActivity`（FlClash），这些与本文一致。
- 我对 03:57 安装的 base.apk 做了只读离线取证（`adb pull` 至 `/tmp/claude-review-second/device-buffin-base.apk`，未在任何仓构建）：(a) APK 内 `assets/spatial-web/assets/index-*.js` 含完整新面板契约字符串 `launch.chooseFolder/chooseProvider/folderFailed/noFolders/noDirectory/model`、`agent.reconfigure`、`nativeSessions`、`respondApproval`；(b) 含私有品牌资产 `assets/spatial-web/provider-art/5bec19107949e55e….png`（Claude）与 `c88635ebb5945545….png`（Codex）及 `index.html` 中两条 `buffin-provider-art` meta——正是 `prepare-private-provider-art.swift` 私有注入路径产物，而该脚本映射确只有 Claude/Codex 两条（`:84-85`），`$BV/apps/spatial/public/provider-art/` 源树目录不存在；(c) JS 包握手常量为 **`const rs=7`**（`yz="x-buffin-protocol-version"`），即 protocol 7 客户端；(d) `classes6.dex` 的 `Ldev/buffin/spatial/BuildConfig;` 无 `DAEMON_PROTOCOL` 字段，与 `$B` p7 线构建脚本形态一致、与 `$BV` p32 脚本矛盾。
- 哈希闭环：设备 APK SHA-256 = `fea2280613820f5d71045e0c0d310c5915b11d036309b2589fa9267f009f58c0`（34,294,375 字节），与 `/Users/ln/Downloads/PICO-XR-QA-2026-12-04/Buffin-HostLaunch/protocol-7-private/Buffin-PICO-v7-private-fea228061382.apk` **逐字节相同**（我亲自 `shasum` 比对）；并行泳道的 `final-packages.json` 记录其源为 `f4b38ee3`、protocol 7、03:57:08 后台原位安装且 `baseApkMatched=true`、`deviceUiStarted=false`（头显未启动该 App）。
- 判定：本文关于源码双轨冲突的主张 ✅；但"设备上标准包仍是 00:35 旧 protocol32 包、不含新面板、没有与活 daemon 匹配的可安装组合"这一当前态断言，在我复核时已不成立——03:57 装机的恰是本文 §4.5 方案 (a) 形态的"p7 协议 + 新面板 + 私有图标"包。端到端是否打通仍未由我证实：主张 3 的 reverse 仍全缺；按任务约束我未启动 App、未做配对/握手。另需修正本文 §4.5 的一项保留：运行中 daemon 的 `dist` 文件 mtime 为 2026-11-19 03:58（早于进程 11-21 22:03 启动），且 `dist/trpc/services.js:201` 已含 `reconfigure`、`dist/trpc/services.js` 与 `agent/registry.js` 含 `sessionOptions` 符号——"运行进程未重启、可能未加载新过程"的担心对 daemon 侧大概率不成立（进程比 dist 新，且 `buffin` CLI 实测可用）。

**主张 7（步骤 2）：Persona auto-pair Python 测试 8/8 OK（审计本次亲自复跑）。—— ✅ 属实（第二审独立复跑通过）**

- 我执行 `python3 -I -B /Users/ln/Developer/Personal/persona-spacepro-integration/scripts/test/test_spacepro_auto_pair.py`（`-I -B` 隔离模式、不写 `__pycache__`、不在目标仓构建）：输出 `........`、`Ran 8 tests in 9.005s`、`OK`，退出码 0，与本文记录的 `Ran 8 tests in 8.824s — OK` 一致。
- 配套锚点：`$PI/scripts/spacepro-auto-pair.sh` 229 行、`$P` WIP 版 254 行；`$PI/android/spacepro/.../pairing/` 下 `PairingInputParser.kt`、`QrPairingScanActivity.kt`、`SpaceProPasswordLogin.kt` 均在；`android/spacepro/build.gradle.kts:146 implementation(libs.zxing)`；已装机 Persona 包 dumpsys 显示 `android.permission.CAMERA: granted=true`（QR 路径有实际权限）。

**主张 8（步骤 1、步骤 9）：两个头显 APK 都没有 Android NSD/mDNS 客户端；Buffin APK 无 CAMERA/扫码依赖；`$PI/android/spacepro` 原生模块无 `NotificationChannel`/`NotificationManager`、无 `POST_NOTIFICATIONS`。—— ✅ 属实（按本文限定范围）**

- `rg -ln 'NsdManager|NsdServiceInfo' $PI/android $P/android` 均零命中；`rg -ni 'NsdManager|NsdService|mdns|zxing|cameraX|CAMERA' $BV/apps/pico-apk $BV/gradle/libs.versions.toml` 零命中；`$BV/apps/pico-apk/app/src/main/AndroidManifest.xml:8-10` 权限恰为 `INTERNET`/`ACCESS_NETWORK_STATE`/`RECORD_AUDIO`，无 `CAMERA`、无 `POST_NOTIFICATIONS`（其 manifest 另有 `buffin://pair` scheme 与 `dev.buffin.spatial.PAIR_STAGED` action，我在 `:43-54` 复核到）。
- `rg -ln 'NotificationChannel|NotificationManager' $PI/android/spacepro/src/main/kotlin` 零命中；已装机 `com.example.persona.spacepro` 的权限列表只有 `CAMERA`、`RECORD_AUDIO`（均 granted），无 `POST_NOTIFICATIONS`；`android/spacepro/build.gradle.kts:130-153` 依赖为 `:core:contracts/domain/hub/demo/terminal` + PICO spatial BOM + zxing，不依赖 `:platform:notify` 或主 `android:app`。即 `$PI/android` 大树里虽有完整 `platform/notify` 模块与主 App 的 `POST_NOTIFICATIONS`（我在 `android/platform/notify/.../Notifier.kt:470` 等处命中），但不打进 spacepro 这个 APK——本文"头显原生壳没有 Android 系统通知"的结论在其限定范围内成立，不构成遗漏。
- 服务端不对称佐证：`$P/server/internal/mdns/wire_test.go:74` 断言 `Type: "_persona-hub._tcp"`，`server/internal/mdns/` 含 `service.go`/`mdns.go`/`browse.go`/`wire.go` 等——"Mac 广播、两个 APK 都不消费"属实。

### 重要遗漏与漂移（第二审补充）

1. **【最重要】Buffin 第二支线的实际进度比本文 §3.1 表格所写更靠前**：并行泳道 `~/Downloads/PICO-XR-QA-2026-12-04/Buffin-HostLaunch/`（其汇总文档 `docs/handoff/BUFFIN_PROTOCOL_DUAL_TRACK.md` 于 04:07 落盘）已产出四个经哈希/DEX 协议号/对齐/内嵌资源逐项核对的 APK（v7 私有 `fea22806…`、v7 标准 `1cdb849c…`、v32 标准 `e342cafe…`、v32 QA32 私有 `397e57db…`），记录本地测试 v7 spatial 92 项 / v32 93 项、Android JVM 各 27 项、lint 零错误、21 个改动测试文件通过；其 `发布与验收.md` 还记录在两台隔离 Mac 宿主上用正式空间客户端真实启动 Codex 并在所选目录收到精确首答（9.17s/9.16s），Claude Code v7 进目录后默认模型遇 502、另一模型遇 429/502（上游/额度问题，非 Buffin 缺陷），两协议均验证既有 Claude/Codex 会话设置保存与重读。这些验收记录我只读取了其 JSON/MD 与 APK 哈希闭环，**未独立复跑其真实 Agent 验收**；但 03:57 设备包 = `fea22806…` 这一点是我亲自哈希证实的。建议主流程把"恢复 reverse（主张 3，仍断）→ 对 `127.0.0.1:15555` 跑 Buffin auto-pair → 在 03:57 新包上验 AgentLaunchPanel 连通/模型列表/审批"列为与 Persona 并行的当天验收项；若连通，Buffin 支线的阻断项从"协议双轨未收敛 + 无匹配 APK"缩减为"真机一镜到底视频 + Antigravity adapter"。
2. **PR #569 CI 已全绿**（主张 1）：审计时 pending 的 shard 3/Browser shard 1 现已 pass、Merge gate pass；Android 仍不进 CI。PR #21972 状态无变化（CONFLICTING、零 check、零 review），本文 §4 第 4 条"需手动触发 CI/解冲突"仍有效。
3. **Persona "APK 内 `assets/hub-web` 887 条目"在当前装机包上精确复现**：我 pull 了 03:47 安装的 `com.example.persona.spacepro` base.apk（80,875,245 字节，SHA 前缀 `2f1614dc…`），`unzip -l | grep -c 'assets/hub-web/'` = **887**。本文 §1 的"生产 Web 整包进 APK"论断在当前设备包上仍成立；我未将该包与 PR 冻结 APK 做 SHA 对账（03:47 包可能来自 `$P` 脏 WIP 构建）。
4. **时间线小瑕疵**：文首称审计窗口 03:40–04:10、`date` 实测 03:55:42，但本文件 mtime 在我复核期间为 04:00:00（04:07:57 被并行流程小幅重存，尾部结论段未变），我复核开始时 `date` 为 04:00:39——"04:10"是写入时刻之后的窗口上限；引用本文各运行态结论时应以各命令实际采样时间为准（本复核的运行态证据采样于 04:02–04:06）。
5. **行号/路径小漂移汇总**（均不影响事实判定）：`$BV` build.gradle 的 `DAEMON_PROTOCOL` 字段在 :40 而非 :33；`$PI` 的 `DEFAULT_LOCAL_HUB_URL` 在 :3179（:2863 是 `$P` 行号）；5 个 Buffin 新测试位于 `apps/spatial/tests/`；`HubWebGateway.kt` 恰 452 行、`$P` auto-pair 254 行/`$PI` 229 行、`$P` 24 项脏改动、五个仓库分支/HEAD（`$P` `0d469c10e`、`$PI` `e8c195298`、`$B` `f4b38ee3`、`$BV` `4dad1a83`、`$KC` `claude/takeover-board`）均与别名表/现状一致。
6. **未独立复验项**（与本文 §5 披露口径一致）：未重跑 Buffin Vitest/JVM 测试与 Persona JVM 测试（只读约束下未在目标仓执行构建/测试；仅复跑 Persona Python 8 测试）；未做头显端到端点击/录屏；未验证 03:57 Buffin 新包与活 daemon 的实际握手/配对（reverse 全缺且未启动 App）；未核对 PR #569 的 169 文件/+25.5k 行总 diff 与 PR #21972 的 168 个 JVM 测试数；并行泳道的真实 Agent 验收截图/结论未由我复现。

### 第二审结论

审计的 8 条最承重事实主张中 **7 条 ✅ 属实、1 条 ⚠️ 部分属实、0 条 ❌ 不符**；未发现夸大或伪造的代码/命令证据，审计的方法论（当场命令、零命中断言、测试复跑、掩码脱敏）经我重跑可靠。其旗舰推荐（Persona 三 runtime 生产闭环确定性最高；Buffin 是更强的交互范式捐赠者但缺 Antigravity）在我复核时依然成立。需要主流程立即吸收的唯一新事实是 O1：Buffin 协议轨与新面板 APK 已由并行泳道在 03:57 落到头显且哈希/协议/内容经我独立取证确认，Buffin 支线的当前可演示性应上调；但两条路线此刻共同的第一杠杆没有变——**04:02 实测三个 transport 的 8 个伴侣 reverse 映射仍全部缺失**，恢复隧道 + 跑配对仍是所有端到端证据的前置。
