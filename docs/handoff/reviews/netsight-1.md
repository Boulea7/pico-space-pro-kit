# Netsight MR PR#1 四份评审合并报告 — Boulea7/netsight-mr#1（head `c0b3339cde3754e792aab252f9dd496b7291354d`）

- PR：`Boulea7/netsight-mr#1` `feat/paired-computer-panel` → `main`，标题「feat(panel): show read-only status for a paired computer」
- Head SHA：`c0b3339cde3754e792aab252f9dd496b7291354d`（本次用 `gh pr view` 复核；与本地 `/Users/ln/Developer/Personal/netsight-mr` HEAD 一致，工作树干净；PR 状态 OPEN、MERGEABLE）
- CI：run `47178747294` 在该 SHA 全绿（Go vet/race/交叉编译、Android test/lint/双 APK/16KB、Web typecheck/test/build、Zero-Leak、GitGuardian、cubic），本次用 `gh pr checks 1` 复核
- 合并来源：correctness（C）、uiux（U）、security（S）、intent（I）四份独立评审；括号内为原评审编号
- 成稿日期：2026-12-04
- 抽查方式：`gh pr diff 1 -R Boulea7/netsight-mr`（3773 行、67 个文件）加 head 本地 checkout 逐行核对 Top 主张；并对照本仓 `docs/handoff/NETSIGHT_DIRECTION.md`、`docs/handoff/MASTER_BACKLOG.md`（T40–T43）、`docs/compliance/netsight.md`
- 核实标记：**【已核实】**＝本次在 diff/head 代码、git 历史或仓库证据中直接确认；**【待核实】**＝来自评审但本次未独立复核，或依赖真机/外部证据
- 脱敏说明：真实人名、个人主机名已移除；非环回 IP 写作 `<private-ip>`；四份评审材料中未出现设备序列号或凭据。`127.0.0.1`/`::1`/`localhost` 是代码与文档里的环回协议常量，且是多项修复规格的一部分，保留原样

## 抽查的 Top 主张核对结果

| # | 主张（来源） | 结论 | 直接证据 |
| --- | --- | --- | --- |
| 1 | 读请求 403 被当成「配对过期」，清除已保存配对（C-M1 / U-M2 / I-M3） | 确认 | `android/.../ui/ComputerPanel.kt:81-83` 把 401/403 都映射到 `panel_error_expired`；`:128-140` 命中后 `store.clear()`、`session=null`、跳 Pair；`web/src/ComputerPanel.tsx:157-166` 对 `401||403` 调 `forgetHostSession` 并清会话。首次（`legacy=false`）403 被原样抛出：`HostMonitor.kt:99-104`、`web/src/bridge/host.ts:150-155` |
| 2 | 客户端不检查响应 `scopes`，与旧版 v0.2 伴侣配对时静默持久化全权限 token（S-M1 / I-M1） | 确认 | `web/src/bridge/host.ts:102-104` 只返回 `{baseUrl, token}`；`HostMonitor.kt:81-83` 的 `StoredBridgeSession` 无 scope 字段；服务端仅在 `host_only:true` 时签发 `["host:read"]`（`bridge/internal/pairing/pairing.go:231-234`），默认 `DefaultScopes` 含 `telemetry:read/stream:read/actions:execute/config:write`（`:31-36`）；claim/auto 响应本就带 `scopes` 但两端都不读 |
| 3 | 「解除配对」只删本地，服务端 token 不撤销；`RevokeToken` 无调用方（C-m1 / S-m1 / I-M2） | 确认 | 路由表 `bridge/internal/server/server.go:72-88` 只有 claim/auto，无 revoke；`grep -rn RevokeToken bridge/`（非测试）仅命中定义 `pairing.go:295`；`store.go:481 DeleteSession` 同样无调用；两端 Forget 仅清本地（`ComputerPanel.kt:296-306`、`ComputerPanel.tsx:298-300`） |
| 4 | 新面板没有任何返回导航处理，PICO 手柄 Y/B 在子页面直接退出应用（U-M3 / I-M5） | 确认 | 全 `android/app/src/main/kotlin` grep 不到新 UI 的 `BackHandler`；`platform/LaunchActivity.kt` 是空 `SpatialLaunchActivity` 子类；Manifest 仍设 `enableOnBackInvokedCallback="true"` 但无回调；旧 `NetSightViewModel.kt:582 handleBackPress()` 已无调用方 |
| 5 | Bridge 默认监听 `:9477`（全网卡）明文 HTTP，且 `-listen` 非空默认值静默覆盖配置文件（S-M2 / I-m3） | 确认 | `bridge/cmd/netdeck-bridge/main.go:30` flag 默认 `":9477"`；`:65-68` `listenAddr := cfg.Server.Listen; if *listenFlag != "" { listenAddr = *listenFlag }`，flag 默认值永远非空；`:254 net.Listen("tcp", listenAddr)`；`:296-299` 裸 `httpSrv.Serve(ln)`，无 TLS 参数；`--mdns` 默认 true（`:40`），配对码明文写日志（`:287`） |
| 附 | 手输裸环回地址被强制升级成 `https://`，对明文环回伴侣握手失败（U-B1 / C-m5 / S-n1 / I-m4） | 确认 | `HostMonitor.kt:55` 与 `web/src/bridge/host.ts:32-35`：无 scheme 时一律补 `https://`；显式 `http://` 仅允许环回（`HostMonitor.kt:58`、`network_security_config.xml` 仅放行三个环回域名明文） |
| 附 | PR 头的头显截图实际是 Dec-3 旧构建字节，head 新页面无设备证据（I-M4） | 截图溯源确认；构建回执待核实 | git blob 比对：`paired-computer-headset.webp`、`paired-computer-opaque.webp`、`host-metrics-headset.webp` 在 `c0b3339`/`205e745`/`2c43f2f` 三个提交的 blob 哈希完全相同，早于「最近采样页 + 恢复雷达标」的 `54dbe6d`；`c0b3339` 本身只新增 `windows-samples-decimal.webp`（README 已注明是桌面浏览器回放录制样本）和 4 行 README。评审引用的构建回执 SHA `93901fbc9a4d` 在 netsight-mr 仓库对象库和两个 kit 检出中均未找到 |

四份评审的代码质量共识：核心 `host:read` 边界在服务端路由层强制且有回归测试（`server_test.go:475-542`）；Windows CPU 区间算法正确且有平台无关测试；遥测全部来自真实 OS API，无 mock/假数据产品路径；12 条采样上限、断线合并行、陈旧横幅、按会话重置历史、5s/10s 轮询、7s 超时、取消安全在两端一致且有测试；中文默认与 i18n 完整；Manifest 权限收敛、`allowBackup=false`、Android 凭据用 EncryptedSharedPreferences；新截图无 PII（但旧图 `preview.webp` 有问题，见 4.6）。

---

## 1. 一句话结论

**需修改。** 面板线的实现质量和测试纪律足以作为底座，但合并前必须修掉 5 个确定缺陷/缺口：403 误清配对（B1）、scope 不校验导致旧伴侣全权限 token 落盘（B2）、解除配对不撤销服务端会话（B3）、PICO 返回键无导航（B4）、首跑手动连接链路的 scheme 缺陷与引导缺失（B5）；另需补齐 head 构建的头显验收证据（B6）。这些正是本仓 `MASTER_BACKLOG.md` T43 已登记的安全批次。自动发现/舰队是 T40 路线决策（见第 5 节），不阻塞上述缺陷修复，但决定本 PR 是「NetSight 主线终点」还是「路线 C/B 的面板底座」。

---

## 2. 阻断项（合并前必须处理或给出明确决策）

### B1. 读请求 403 被误判为「配对过期」，销毁仍有效的配对（Android + Web）【已核实】

- 合并来源：C-M1、U-M2、I-M3（三家独立命中，且此前 Sourcery/ cubic 线程已提过，head 仍在）。
- 代码事实：
  - Android `ComputerPanel.kt:81-83`：`error is HostHttpException && error.status in setOf(401, 403)` 且非配对流程时映射 `R.string.panel_error_expired`；`:128-140` catch 到该消息后执行 `store.clear()`、`address = paired.baseUrl`、`session = null`、`page = PanelPage.Pair`。代码注释自称「A transient failure keeps the pairing intact」，但 403 并不满足这个前提。
  - Web `ComputerPanel.tsx:157-166`：轮询 catch 对 `error.status === 401 || error.status === 403` 直接 `forgetHostSession(paired)`、`setSession(null)`、`setPage('pair')`、`setFormError('expired')`。
  - 兜底链在首次读取时会把 403 抛出：Android `HostMonitor.kt:96-104`（`if (!legacy || (err.status != 403 && err.status != 404)) throw err`，新 Reader 的 `legacy=false`）；Web `host.ts:150-155` 同构。
- 可达场景（PR 自己承诺的版本兼容范围）：新伴侣签发 `["host:read"]` 会话后，伴侣回滚到已发布 v0.2 且复用同一状态目录——旧二进制能恢复该 token，但没有 `/api/v1/host`（404），其 `/api/v1/devices` 要求 `telemetry:read`，对 `host:read` 返回 403 `insufficient_scope`。面板于是把「凭证有效但权限/版本不匹配」诊断成「配对已失效」，清除加密/localStorage 配对并跳回输码页。任何真实 scope 拒绝或代理 403 同样触发。头显上重输 6 位码成本很高。
- 修复要求：
  1. 只有 401（或 body `error:"unauthorized"`）走现有「失效→清除→重配」路径；403 `insufficient_scope` 走独立状态：保留存储会话、记一条 missed 采样、显示「伴侣版本或权限不匹配，请升级伴侣」专用文案，提供「重试」和「更换电脑/重新配对」。
  2. 在 `HostMonitor.Reader.read()` / `readComputer` 中把「`/host` 404 后 `/devices` 403」包装成带错误码的类型（如 `HostScopeMismatch`），不要让 UI 只看到裸 403。
  3. 加 Web 组件测试：mock 轮询首读 403，断言 `restoreHostSession()` 仍在、页面不跳 Pair；现有 401 清除用例保留（`ComputerPanel.test.tsx:104-110`）。加 Android 面板级或轮询控制器测试覆盖 403 保留会话。

### B2. 客户端不校验授权 scope，旧版伴侣的全权限 token 被静默持久化【已核实】

- 合并来源：S-M1、I-M1（C/U 未单列，但 B1 的回滚链与之相连）。
- 代码事实：两端配对都固定发 `host_only:true`（`ComputerPanel.tsx` 经 `host.ts:100` body；`HostMonitor.kt:76,79`）。新服务端正确返回 `scopes:["host:read"]` 并在路由层强制（`server.go:77`、`requireAuth` `:126-151`，测试 `server_test.go:475-542`）。但 v0.2 伴侣不识别 `host_only` 字段，会签发 `DefaultScopes` 四个宽权限。响应里的 `scopes` 两端都解析了模型（Android `model/NetSightModels.kt:166-172`）却从不检查；Web 测试 `ComputerPanel.test.tsx:113-115` 甚至把「响应无 scopes 也接受」锁成了预期。
- 后果：用户按 PR 主打兼容路径（新 App 配已装的 v0.2 伴侣，PR 物理验证用的就是「existing companion service」）时，面板 UI 只调 `/host`、`/devices`，但落盘的是可执行动作、写 Hub/锚点配置、开 MJPEG/WS 的 7 天 token。Android 存入与旧全功能客户端相同的 EncryptedSharedPreferences 文件/键；Web 存 `localStorage` 并迁移旧双键宽会话（`host.ts:45-47`）。叠加 release 未开 R8（`build.gradle.kts:29,32`）和旧全功能类仍在包内共享 token store，token 一旦泄露（共享浏览器配置、日志、备份、旧 `?token=` URL 路径），爆炸半径是整个桥 API，PR 的核心安全承诺「Panel clients request a read-only host session」只对新伴侣成立。
- 修复要求：
  1. 两端 `pair`/`pairComputer` 解析 `scopes`：请求了 `host_only:true` 而响应不含 `host:read` 时，标记 `legacyFullScope=true` 并保存 scope 列表；会话只允许走只读回退路径，UI 给一次性「旧版伴侣授予了完整权限，建议升级」提示；或更严格：不把宽 token 存为面板会话，直接引导升级/重配。二选一需在本 PR 内定口径。
  2. 加测试：claim 响应 `scopes:["telemetry:read",...]` 时断言被标记/拒绝；无 scopes 字段的旧响应按 legacy 处理而非静默等同 host-only。
  3. 配套修 `handlePairAuto` 的 fail-open：`server.go:214` `_ = decodeJSONBody(r, &req)` 吞掉解码错误，畸形/空 body 使 `HostOnly` 保持零值 false，直接 mint 全 scope；对照 `handlePairClaim` `:245-252` 应返回 400 `invalid_json`。建议 auto 端点把 `host_only` 默认改为 true（宽权限需显式 opt-in）。

### B3. 「解除配对」只删本地凭据，桥端 token 最长 7 天仍有效，且无撤销路由【已核实】

- 合并来源：C-m1、S-m1、I-M2。
- 代码事实：`pairing.Manager.RevokeToken`（`pairing.go:295-302`）和 `store.DeleteSession`（`store.go:481`）存在但全仓无生产调用方；`server.go:72-88` 无 revoke/logout 路由；Android Forget 仅 `store.clear()`（`ComputerPanel.kt:296-306`），Web Forget 仅 `localStorage.removeItem`（`host.ts:61-69`）。会话持久化在 `~/.config/netsight-bridge/sessions.json`（0600、TTL 7 天、重启恢复，`pairing.go:140-155`）。配对重试/丢失响应后重配会 `mintSessionLocked` 新增活会话而不作废旧会话（`pairing.go:216-258`）。
- 后果：共享 PICO 或共享浏览器配置上点「解除配对」后，任何复制过 token 的人（屏幕日志、备份、代理日志、旧 query-token 路径）仍可调用 `/api/v1/host`；legacy 宽 token 还能调全部 API。UI 让用户以为配对已撤销。
- 修复要求：
  1. 新增认证路由 `POST /api/v1/pair/revoke`（`requireAuth` 任意有效会话），调用 `RevokeToken(pairing.ExtractToken(r))` 并删除持久化行；补服务端测试。
  2. 两端 Forget 处理器在清本地前 best-effort 调 revoke（网络失败不阻塞本地清除）。
  3. 同 `client_name`+platform/origin 重新认领时作废旧会话（或让 claim 幂等），避免会话堆积。

### B4. 新面板没有平台返回导航，PICO 手柄 Y/B 或系统返回在子页面直接退出应用【已核实】

- 合并来源：U-M3、I-M5。
- 代码事实：`ComputerPanel.kt` 无 `BackHandler`；新 UI 四个页面 `PanelPage.Pair/Home/History/Settings`（`:77`）只有屏上返回按钮（History「返回系统状态」`:408`、Settings「完成」）。`LaunchActivity.kt:1-5` 退化为空类；PR diff 删除了 main 版完整的 `OnBackInvokedCallback`/`onBackPressed` 分发（kit 方向备忘录记录删除约 53 行），而 Manifest 仍声明 `enableOnBackInvokedCallback="true"`。旧 `NetSightViewModel.handleBackPress()`（`:582`）成为无调用方死代码。Web 仅 History 页监听 Escape（`ComputerPanel.tsx:84`）。
- 后果：头显上控制器 Y/B 是主要导航输入；在「最近采样」或「连接设置」按返回会 finish Activity、NetSight 关闭，而不是回到系统状态，体感像崩溃。这是相对 v0.2 入口的导航回归。
- 修复要求：
  1. 在 `ComputerPanel` 加 Compose `BackHandler`（按当前 page 与会话状态）：History→Home；Settings→打开它的来源页（Change/过期流程中打开则回 Pair，否则回 Home）；有会话的 Pair 页→Settings/Home；仅 Home 与无会话 Pair 允许 Back 退出。
  2. Web 补 Settings/Pair 的 Escape 回退。
  3. 如可行加 Compose/Robolectric 测试或至少在真机验收清单中覆盖 Y/B 逐级返回。

### B5. 首跑连接链路有确定缺陷且缺自助引导：裸环回地址被强制 HTTPS、LAN 明文被策略拦截、主 CTA 依赖未在应用内说明的反向隧道【代码事实已核实；非技术用户实际可达性为推断，待真机/用户验证】

- 合并来源：U-B1（原 Blocker）、C-m5、S-n1、I-m1/m4，以及 U-m1（设置入口名不副实）。
- 代码事实：
  - 两端 `computerOrigin` 对无 scheme 输入一律补 `https://`（`HostMonitor.kt:55`、`host.ts:32-35`）。用户按 README Windows 配方（`README.md:13`，`-listen 127.0.0.1:9477` 明文）在配对码框手输 `127.0.0.1:9477` 或 `localhost:9477`，得到 HTTPS URL，TLS 握手打到 HTTP 服务失败，只显示通用网络错误。地址错误文案自己提示「本机通道可使用 http://127.0.0.1:9477」（`values-zh-rCN/host_panel.xml:19`），但裸输入不会自动加该前缀；单测只覆盖显式 `http://127.0.0.1:9477/`（`HostMonitorTest.kt:37`）。
  - 普通 Wi-Fi LAN 路径三面受阻：裸 `<private-ip>:9477` 被升级 https；显式 `http://<private-ip>` 被 `computerOrigin` 拒绝（`HostMonitor.kt:58`）；`network_security_config.xml` 全局禁明文、仅三个环回域名放行；桥没有任何 TLS 监听参数。
  - 主 CTA「连接此电脑」硬编码 `NetDeckBridgeClient.DEFAULT_LOOPBACK_URL = "http://127.0.0.1:9477"`（`NetDeckBridgeClient.kt:557`；`ComputerPanel.kt:150,227-236`）。在头显上 `127.0.0.1` 是头显自身；只有预先存在 `adb reverse tcp:9477 tcp:9477`、`ssh -N -R 9477:127.0.0.1:9477 <peer-alias>` 或 kit 的 `spacepro netdeck tunnel --port 9477` 时才通。应用不做 health 探测（Web 首启测试明确「first launch makes no network request」），auto-pair 403/连接拒绝都归并成通用网络文案。
  - 引导断裂：新 README 第 5、13 行只说「通过已有的 USB 或无线通道连接」「通过已有的头显连接通道配对」，隧道命令埋在折叠的 v0.2 资料块内（`README.md:17-375` 的 `<details>`）；`skills/netsight/SKILL.md:76` 仍声称「NetSight MR automatically probes `http://127.0.0.1:9477/api/v1/health` and offers 1-Tap Auto-Pair」，与新面板行为不符。
  - 未配对首跑页头部就有「连接设置」按钮（`ComputerPanel.kt:190-195` 门控只排除 Settings 页本身，不要求 `session != null`；Web `ComputerPanel.tsx:223` 同），点进去只有透明度开关和「完成」（`:283-309`），Web 测试 `ComputerPanel.test.tsx:157-169` 还锁定了这个行为。标签承诺的连接配置并不在该页。
- 修复要求（拆成代码与文档两部分）：
  1. 两端 scheme 默认规则改为：无 scheme 且主机是 `127.0.0.1`/`localhost`/`::1` 时补 `http://`，其余仍补 `https://`；两端各加裸环回/裸远程表驱动测试。
  2. 主 CTA 前用短超时（如 1.5–2s）探 `/api/v1/health`；连接被拒时显示专用「未检测到头显到电脑的通道」状态，给出三条可复制路径（优先 kit `spacepro netdeck tunnel`，其次 `adb reverse tcp:9477 tcp:9477`，再次 SSH 反向），而不是通用网络错误。
  3. 对 LAN 明文给出明确产品决策：要么在 `network_security_config`/`computerOrigin` 中放行用户显式输入的伴侣主机并加风险提示，要么给桥加 `-tls-cert/-tls-key`（或自签证书+信任流程）并让文案/错误与实际一致。不能维持「文案要求 HTTPS、服务只有 HTTP、LAN 明文又被策略拒绝」的三方不一致。
  4. 首跑页加可见的「如何连接？」帮助入口或设置页内容；把未配对时的「连接设置」改名为中性「设置」，或把门控改为 `session != null` 并把透明度开关移到 Pair 页。
  5. README 在 `<details>` 外保留可见的 Quick Start/构建/验证/Windows 运行段（含隧道命令与 `-discovery=false` 含义）；同步修正 `SKILL.md:76` 的自动探测叙述。

### B6. Head 构建缺少头显实测证据，PR 截图不能代表合并的 SHA【截图溯源已核实；最终 APK 设备验收待核实】

- 合并来源：I-M4（U-n6 同向）。
- 已核实部分：三张头显 WebP 在 head 与 `2c43f2f`（Dec-3「light the floating controls」）blob 完全一致，而「最近采样页」`54dbe6d`、「恢复发布版雷达标」也在其后；截图里是旧显示器图标词标、GPU 显示 `0%` 而非新「暂无读数」。head `c0b3339` 新增的 `windows-samples-decimal.webp` 是桌面 Ego 浏览器以 348×440 窗口回放录制样本（README 第 10-11 行已如实标注），不是头显运行。head 的 Android Recent 页、Settings、雷达标头部、solid 工具栏模式均无设备截图。
- 待核实部分：I 评审引用的团队构建回执（最终 debug SHA 前缀 `93901fbc9a4d`，`physicalPicoTestForThisBuild: false`、QA 备注「新版在头显内与 Windows 直连及佩戴观察仍待独立设备验收」）在本次可访问的 `/Users/ln/Developer/Personal/netsight-mr`（无此对象）、`pico-space-pro-kit`、`pico-space-pro-kit-claude` 中未找到对应文件，需执行者向 QA 证据树核对。PR 验证段自述最终 APK 安装检查「ran in the background without launching the app」。
- 修复/验收要求：B1–B5 修复后的 head（或至少当前 `c0b3339`）在物理 PICO Space Pro 上安装、启动并走查：首跑 Pair（中文）、Home（含 GPU 缺测态）、最近采样（940×620 窗口）、Settings、solid/透明两态工具栏、控制器 Y/B 返回（B4 修复后）、文字按钮 gaze hover（M4）；补全窗口截图或短视频到 `docs/media` 并更新 PR 证据。若设备时间不可得，应在 PR 中明确声明「head 原生 UI 未做设备验收，头显截图仅代表 Dec-3 构建」，不得让合并决策者误以为 head 已验。

---

## 3. 主要问题（应在同一修复批次或紧随的快修中处理）

### M1. Bridge 默认明文监听全网卡，`-listen` 覆盖配置文件，CORS 全通配，mDNS 默认广播【已核实】

- 合并来源：S-M2、I-m3；与本仓 T43「bridge 默认 127.0.0.1、LAN 显式监听+警告」完全对应。
- 事实：默认 `:9477` 绑定所有接口且无 TLS（`main.go:30,254,296`；`config.go:139` 默认同为 `:9477`）；配置文件 `server.listen` 因 flag 默认值非空而永远被覆盖（`main.go:65-68`），用户按加固指南写 loopback 配置会被静默忽略；CORS 默认 `Access-Control-Allow-Origin: *`（`server.go:100-117`）；mDNS 默认开启并广播端口（`main.go:40,260-279`）；六位码在 INFO 日志明文输出（`main.go:287`）。
- 风险：Windows 用户裸跑新 exe（PR 新增 Windows 产物与配方）时，同网段任何设备可达完整 v2 API，远程唯一闸门是 6 位码（且限流是全局桶，见 M5）。
- 修复：默认监听改 `127.0.0.1:9477`；用 `flag.Visit` 判断 `-listen` 是否显式设置，未设置时尊重配置文件；暴露 LAN 需显式 `-listen :9477` 或配置并打印醒目警告；mDNS 仅在监听非环回时启用；文档给出反代/TLS 方案。

### M2. 不可用的 CPU/RAM 仍以具体 0/100 写入 engine 设备指标，污染 `/api/v1/devices` 与 WS【已核实】

- 合并来源：C-m3、I-m2。
- 事实：`telemetry.go:132-143` 构造 engine `metrics` 时无条件写 `cpu_percent: h.CPUPercent`、`ram_percent: h.RAMPercent`、`ram_used_gb: h.RAMUsedGB`，只有 GPU 做了 nil 守卫（`:138-140`）。Windows 首采样/多处理器组返回 `CPUAvailable=false, CPUPercent=0`（`compute_windows.go:22-33`）；Linux 缺 `MemAvailable` 时 `availKB` 保持 0，按 `usedGB/totalGB` 算出 `pct=100` 且 `available=false` 返回（`compute_nonwindows.go:87-92,104`；调用处 `telemetry.go:191,210-211` 原样落字段）。
- 影响：新面板靠 `cpu_available/ram_available` 正确显示「暂无读数」，但 `Collector.SampleHost` 同时把这些 metrics 送 `engine.UpdateDeviceState("local-host", ...)`（`telemetry.go:145` 起；映射在 `actions/engine.go:84,1066`），`/api/v1/devices` 和 WS 帧里出现自信的 `cpu_percent=0`/`ram_percent=100`；仍在发布的 v0.2 客户端和任何未来消费者会把缺测当实测，违背仓库「NEVER fabricate」契约。
- 修复：按 `CPUAvailable/RAMAvailable` 决定省略键或写 `null`；Linux 内存采样在缺 `MemAvailable` 时返回零值且不计算 100%；加 engine 状态单测断言缺测指标不出现在 device node。

### M3. `Collector.mu` 跨整个采样扇出与子进程超时持有，缓存时间戳取锁前【锁范围已核实；最坏 ~1.6s 队头阻塞为评审测算，待实测】

- 合并来源：C-m4。
- 事实：`telemetry.go:106` Lock 到 `:130` Unlock 之间包住缓存判断、`sampleDisplays()`（`system_profiler`，1200ms 超时，`:420-426`）和 `c.sampleRealHost`（`:123`，七个并行采样器拉起 `sysctl/ps/ioreg/pmset/lsappinfo/osascript`，单个超时约 400-450ms）；`now := c.now()` 在 `:104` 取于加锁前，`lastSample` 用该入口时间戳（`:125`）。
- 影响：缓存未命中时所有 `SampleHost` 调用方（`/host`、`/devices`、Hub 1s tick、发现/事件快照）串行化，最坏约 1.6s（叠加 30s 刷新的 display 路径）；并发排队可能逼近面板 7s `callTimeout`（`HostMonitor.kt:65`）。锁当初是为保护 Windows `cpuInterval` 状态而加宽，但只有 `c.cpu.sample()` 改区间状态，其余采样器无状态。
- 修复：`c.mu` 只保护缓存读写与 TTL；CPU 区间用独立 `cpuMu` 或 `singleflight` 保证每区间一次；显示/指标采样移到锁外；`lastSample` 在采样完成时盖戳；补并发采样测试。

### M4. 原生面板次要（文字）按钮的 gaze hover 反馈几乎不可见，且无 ripple【代码已核实；PICO 上 gaze 事件实际驱动待真机核实】

- 合并来源：U-M1。
- 事实：`ComputerPanel.kt:523-536 PanelButton` 非主按钮 hover 背景为 `Color(0x86FFFFFF)`（`:529`，alpha≈53% 白），画在实心卡片 `ContentSurface = Color(0xFFFCFDFB)`（`:75`）上，合成结果约 `#FEFEFD`，与底色差约 1/255，肉眼不可辨；`indication = null`（`:536`）去掉涟漪；只有按下色 `#D6E4D7`（`:528`）和键盘焦点 2dp 绿边（`:535`）可见。受影响：「使用配对码」「取消」「最近采样」「返回系统状态」「完成/更换电脑/解除配对」、头部语言切换。Web 端有明确 hover 洗色（`web/src/styles/computer.css:21` `button:hover { background: rgba(231,240,231,.78) }`），Android 主按钮 hover `#456B53` 也可见。PR 自带头显截图里「使用配对码/取消」就是裸文字。
- 风险：look+pinch 模态下，用户凝视文字按钮得不到目标确认，会反复捏合或误判为不可点。
- 修复：非主按钮 hover 改用与 Web 对齐的可见 token（如 `#E7F0E7`/`#EFF3EE`），按下保持 `#D6E4D7`；可给文字按钮常驻淡 pill 底；真机确认 `collectIsHoveredAsState()` 在 PICO gaze 下对这些节点生效（并入 B6 验收）。

### M5. 配对码限流为全局桶、代码到期无轮换、明文代码入日志【全局桶与日志已核实；轮换缺失已核实；`--pair-code` 是否同样受 TTL 约束待核实】

- 合并来源：S-m5、I-m3。
- 事实：失败尝试记录在 Manager 级 `failedAttempts`（`pairing.go` Claim 路径 append，`:192-195` 一带），`MaxFailedTries=12`/60s 窗口对所有调用方共享；`RotateCode`（`pairing.go:168-179`）无调用方；代码 TTL 默认 600s（`config.go:142`）；启动时 `log.Printf("Pair Code : %s ...", code)`（`main.go:287`）。
- 风险：(a) 用户离开超过 10 分钟回来，滚动区里的码已过期且没有新码，只能重启进程（显式 `--pair-code` 的固定码是否也被 expiry 判定拦截，本次未读接线，待核实）；(b) LAN 上任何对端每 50s 打 12 次错码即可把全局桶持续压在 429，真正的头显输对码也被拒；(c) 日志采集会留存明文码（码本身 10 分钟过期，风险有限）。
- 修复：失败计数按源 IP 分桶并保留较小全局上限；加 ticker 在到期前 `RotateCode` 并输出新码（或提供本地-only 查询命令/端点）；日志中掩码代码或写入 `0600` 文件供用户查看。

### M6. 会话存储与恢复的两端健壮性不对等：Web 长 token 在 localStorage 且无 CSP；Android 直接信任持久化 session 的 origin【已核实】

- 合并来源：S-m4、C-m2。
- 事实：Web 面板 token 存 `localStorage` 键 `netsight_host_session_v1`（`host.ts:40,54-59`），服务端 TTL 7 天；`index.html` 无 CSP meta，静态宿主也未见 CSP 配置；当前新代码无 `innerHTML`/`dangerouslySetInnerHTML`、无第三方源，XSS 风险低，但共享浏览器配置或未来注入可直接读 token，旧两键迁移还可能复活宽会话。Web 恢复时已用 `computerOrigin` 校验（`host.ts:42-52`）。Android `ComputerPanel.kt:103` 直接 `remember { mutableStateOf(store.load()) }`，`HostMonitor.kt:88` `private val origin = computerOrigin(session.baseUrl)`（可空），`:114` `val base = requireNotNull(origin)`；若存储的 baseUrl 被严格策略拒绝（旧 debug 构建的非环回明文、带路径/凭据、未来 schema），轮询在 `request()` 内每周期同步抛 `IllegalArgumentException`，被 `ComputerPanel.kt:128-143` 归到通用 `panel_error_data` 并每 10s 重试，Retry 只重建同一 Reader，恢复路径要用户自己找到「设置→更换电脑」。默认升级（环回/adb 隧道）不受影响，属健壮性缺口。
- 修复：Web 改 `sessionStorage` 或内存态+短期刷新，静态宿主加严格 CSP（`default-src 'self'`、无内联脚本），迁移时校验/标记 scope（与 B2 联动）；Android 加载时 `store.load()?.takeIf { it.token.isNotBlank() && computerOrigin(it.baseUrl) != null }` 并用校验后的 URL 初始化 `address`，`Reader` 对空 origin 抛类型化 `IOException`/`HostHttpException` 而非 `requireNotNull`。

### M7. 发布工程缺口：debug 签名「release」、关闭 R8、版本号未随协议变更 bump、Windows 产物缺 strip、Windows 测试只编译不运行【已核实】

- 合并来源：I-m7/m9、C-n5、S-n2；本仓 `docs/compliance/netsight.md` 已把 release 签名列为 PICO 上架头号阻断。
- 事实：`android/app/build.gradle.kts:12-15` `versionCode=2 / versionName="0.2.0"`；`:29-39` debug 与 release 都 `isMinifyEnabled = false`，release 显式 `signingConfig = signingConfigs.getByName("debug")`（无 keystore.properties/`.jks`）；桥 `ServiceVersion = "0.2.0"`（`server.go:29`）但本 PR 新增了 `host:read` scope 与 `/api/v1/host` 协议面；`Makefile:56-58` darwin/linux 二进制带 `-ldflags="-s -w"`，`:59` Windows 目标只有 `-trimpath -buildvcs=false`；`.github/workflows/ci.yml:35-36` 对 Windows 只做 `go build` 和 `go test -c`（编译测试二进制），没有 Windows runner 执行 `go test`；Windows `GetSystemTimes` 逻辑靠平台无关 `cpu_times_test.go` 在 Linux race job 覆盖加编译检查。
- 修复：通过 CI 密钥接正式 release keystore（本地侧载保留 debug 回退），显式 v2/v3 签名并留 `apksigner verify` 证据；开启 R8 并配 PICO SDK/序列化 keep 规则，或先删除不可达旧代码（见 4.1/第 5 节）；版本 bump 到 `0.3.0`（Android versionCode 递增、桥 `ServiceVersion` 同步），便于区分新伴侣与 v0.2；Windows 目标补 `-ldflags="-s -w"`；加 `windows-latest` job 跑 `go test ./internal/telemetry/...` 与 `go vet`，或把 CI 步骤改名为「compile-only Windows test binary」。

### M8. 文档回归：旧 README 全部说明被折叠，新 flag/轮询间隔未文档化，技能手册叙述过期【已核实】

- 合并来源：C-m6、I-m1/N3、U 相关。
- 事实：`README.md:17` 开 `<details>`、`:375` 闭合，v0.2 的 Quick Start、构建、验证、CLI 用法全部默认隐藏（折叠内容仍在页面中）；`README.md:3` 只写「窗口每五秒读一次」，未写失败后 10s 重试（行为在 `ComputerPanel.kt:143` 与 `ComputerPanel.tsx` timer 分支）；新增 `-discovery` flag（`main.go:40`，接线 `:217` 一带）不在 `docs/PROTOCOL.md:17-30` 的 flag 列表（该表有 `--mdns`、`--scan-interval` 但无 `--discovery`）；README Windows 配方用 `-discovery=false` 但未说明它只关启动扫描和 60s 后台刷新，显式 `POST /api/v1/discovery/scan` 仍可用（且需 `telemetry:read`，host-only 会话调不动，无害但应写明）；`skills/netsight/SKILL.md:76` 的自动探测/一键配对叙述与新 App 不符（见 B5）。
- 修复：把当前 Quick Start/构建/验证/Windows 运行段移到 `<details>` 外（折叠只留历史截图与旧版资料）；PROTOCOL flag 表补 `--discovery`（注明覆盖范围）、修复后补 `/api/v1/pair/revoke` 与 403 scope 语义；README  intro 写明 5s 成功/10s 失败两档；更新 SKILL.md 流程。

### M9. 新 UI/轮询逻辑的组件级覆盖不足，最新 stale 测试的断言时机可能放过守卫缺失【覆盖缺口已核实；测试脆弱性为评审判断，当前 CI 绿】

- 合并来源：C-m7、U 相关。
- 事实：Web 403 轮询分支无组件测试（401 清除在 `ComputerPanel.test.tsx:104-110`；403 只在 `:126-135` 的 `pairComputer/readComputer` 函数级用例覆盖）；stale 响应测试 `ComputerPanel.test.tsx:38-57`（`it.each([200,401])`）在 `await act(async () => finish(...))` 后直接断言标题/历史，旧续体的 `controller.signal.aborted` 检查与 `setHistory` 微任务链未必全部 flush——评审判断删掉 abort 守卫该测试仍可能通过（当前 head CI 32 个 web 用例全绿，说明现守卫有效）。Android 新面板只有 `HostMonitorTest.kt`、`HostSampleTest.kt`（网络/采样层），`android/app/src/test` 下其余为旧子系统测试，没有 `ComputerPanel` 恢复/轮询/错误态/无效 origin 的接线测试。
- 修复：stale 用例在 `finish` 后用 `waitFor` 或多轮 `await Promise.resolve()` flush 链再断言，并可临时删守卫验证测试会红；补 Web 403 组件用例（B1）；把 Android 轮询循环抽成可测控制器或加 Compose 测试覆盖 expired/forbidden/无效存储会话。

### M10. 桥端安全加固剩余项：query token、公开 health 主机名、安全响应头、Windows 状态文件 ACL【代码事实已核实；Windows ACL 实际保护效果为平台分析】

- 合并来源：S-m3/m6/m7/n3。
- 事实：
  - `pairing.go:397-406 ExtractToken` 接受 `?token=` 查询参数，且对新 `/api/v1/host` 同样生效；新面板只用 Authorization 头，但旧 Android 客户端的 WS/MJPEG URL 仍带 `?token=`（`NetDeckBridgeClient.kt:471-479,79-90`）。当前桥不打请求日志，暂无活跃泄露，但隧道/反代/企业代理常记录完整 URL，历史与 Referer 也会留存 7 天 token。
  - `handleHealth`（`server.go:158-181`）无需认证即返回 `hostname` 与 `bridge_id:"netsight-"+hostname`、设备计数、`auto_pair_available`；个人主机名常含真实姓名/用户名（本次报告不转写该值）。面板标题需要主机名， authenticated `/api/v1/host` 返回它是合理的，但公开 health 不必给。
  - `writeJSON`（`server.go:1376-1381`）只设 `Content-Type` 与 `Cache-Control: no-store`，无 `X-Content-Type-Options: nosniff`、`Referrer-Policy: no-referrer`。
  - `store.go:148-151` 用 `MkdirAll(0700)`+`Chmod(0700)`，会话/凭据写 `Chmod(0600)`（`:525,543`）；Windows 上 Go `Chmod` 只切只读属性，不设 ACL，`sessions.json`（bearer token）与 `credentials.json`（Home Assistant/MiIO/ONVIF/TV 密钥）是明文 JSON，保护仅靠用户配置文件继承 ACL；OneDrive/已知文件夹移动或同用户恶意程序可读。
- 修复：query token 仅限无法设头的 WS/MJPEG 端点并改短期一次性 ticket，新 host API 拒绝 query token；所有响应加两个安全头；公开 health 去掉 `hostname/bridge_id`（主机名只在认证 `/host` 返回，或让用户自设显示名）；Windows 用 `x/sys/windows` 建限定当前用户的 DACL 或 DPAPI 保护密钥，并在文档写明状态目录含凭据、勿同步。

---

## 4. 次要问题与细节（合并去重，按文件分组）

### 4.1 Android 原生面板 `android/app/src/main/kotlin/dev/netsight/mr/`

- `ui/ComputerPanel.kt:417` 历史表头硬编码 `"CPU"`/`"GPU"` 字面量，而首页用 `R.string.panel_cpu`=处理器、`panel_gpu`=图形处理器（`values-zh-rCN/host_panel.xml:25,27`）；中文用户在两屏看到两套传感器名。改用本地化字符串（Web 同病，见 4.2）。【已核实】
- 打开 Settings 只清 `code` 不清 `pairingError`（`:191-195`）；Settings 点「完成」回 Pair 后旧错误（错码/网络）仍显示（Pair 错误 Alert 在 `:226` 无条件渲染）。切模式按钮会清错（`:239` 一带），Settings 入口漏清。【已核实】
- 「更换电脑」表单打开时旧会话轮询仍在跑（`session` 未变，`LaunchedEffect(session,reload)` 不重启）；旧 poller 若在此时收到 401/403，B1 的处理会执行 `address = paired.baseUrl`（`:134`）把用户正在编辑的新地址覆盖回旧主机。修复 B1 时一并给轮询加代际标记/Change 模式暂停，并在认证失败处理中不覆盖手动编辑中的地址。【已核实代码路径】
- 配对进行中主按钮变灰禁用且无进度指示（`:227-236`，文案 `panel_loading`=「正在连接…」，禁用底用灰色 `Field`）；配对调用最长 7s，慢网下像卡死。保留品牌底色并加 18-20dp  indeterminate 转圈或表单下进度行，超时给提示。Web 同。【已核实结构；视觉效果待真机】
- 时间格式不统一：Home「上次更新」用 `DateFormat.getTimeInstance(DateFormat.MEDIUM, locale)`（`:268`，zh-CN 为 12 小时上午/下午），History 用 `SimpleDateFormat("HH:mm:ss")`（`:403`）；Web 两处都是 24h。统一为 `HH:mm:ss`。【已核实】
- 错误 `Detail(..., alert = true)` 仍是普通 `Text`（`Detail` 定义 `:490-491`，全文件无 `liveRegion`/`semantics` 公告）；Web 对应处有 `<p role="alert">`。给 Alert 文本加 `Modifier.semantics { liveRegion = LiveRegionMode.Assertive }`。【已核实】
- Settings 连接身份只显示 `Uri.parse(it.baseUrl).host`，丢掉端口（`:285`）；默认配对是 `127.0.0.1:9477`，多隧道/多端口时无法区分。改为 `host + (port>0 ? ":$port" : "")`，与 Web `new URL(...).host` 对齐。【已核实】
- 输入框填充 `#F0F2F0`、无边框，仅聚焦时绿色边框（`PanelField` `:508-510` 一带），在白卡 `#FCFDFB` 上边界弱、强光/高对比下难找输入区。加 1px `#D5DAD6` 边框并保留聚焦绿环，补 `prefers-contrast` 处理。【颜色已核实；边框行号沿用评审】
- `ui/ToolbarSurface.kt:78-81` 先 `clip(ToolbarShape)`，`:95-98` 用 1.4dp 描边圆角矩形且路径居中于完整 bounds，描边外半幅被裁剪。把路径内缩半个线宽。【已核实】
- 设计 token 双端漂移：次级文字 Android `#545A57`（`:71`）vs Web `#535d55`（`computer.css:93`）；字段底 `#F0F2F0`（`:73`）vs `#f3f5f3`（css:99）/禁用 `#eff1ef`（css:27）；分段绿 `#39705a`（`:74`）vs 原生进度值 `#527762`（css:133-134）。抽一套共享 token（CSS 变量镜像为 Compose 常量）。【主要颜色已核实】
- 头部品牌标仍用高饱和青/琥珀赛博雷达位图 `drawable-nodpi/netsight_mark.png`（`:186-187`）与 Web `/icons/app-192.png`（`ComputerPanel.tsx:221`），与森林绿液体玻璃 chrome 风格冲突；全彩标按 `docs/APP_ICON.md` 保留给启动器是对的，建议 28-33dp 面板内改用单色自适应前景（`netsight_launcher_foreground.xml`/`icon_3d_layer_*`）染 `#32523E`。【设计建议；图片对比本次未逐张复核，待核实】
- 不可达旧 MR 子系统仍编译进 APK 并参与测试/打包：`ui/NetSightHudScreen.kt`（约 1708 行）、`NetSightStageScreen.kt`、`VideoStreamWindowScreen.kt`、`OnboardingWizardView.kt`、`NetSightViewModel.kt`、`ui/i18n/`、`network/LanRadarDiscovery.kt`、`spatial/SpatialTrackingController.kt`、`ui/HardwareVideoPlayer.kt` 等；旧 `res/values-zh-rCN/strings.xml:4-31` 仍有「岐路司四步真实联机向导」「长按捏合 1.5 秒破译」等 off-brand 文案。Manifest 已无任何导出组件/深链（单 launcher Activity，`gazedrop://` queries 已删），外部不可达，但死代码增大 APK、共享 token store、未来误接线会静默失败（多播锁/眼手 provider 权限已删，`runCatching` 吞异常）。`android/vibelab.yaml:39-49` features 仍列 `hand_tracking`/`mixed_reality`、containers 仍名 `NetSightOpticsDeck`，与纯平面面板入口不一致。建议随 T40 路线决策做删除提交或归档分支；若短期保留，至少开 R8（M7）并加「打包入口必须是 ComputerPanel」的 CI 守卫。【文件存在与入口切断已核实；引用关系规模来自四份评审与 NETSIGHT_DIRECTION.md 的 grep 证据】

### 4.2 Web 面板 `web/src/`

- `ComputerPanel.tsx:89` 历史行 `key={entry.time.getTime() + '-' + index}` 用数组下标；每次前插/合并都使索引位移、全部 12 行重挂。样本时间戳本身唯一，改 `key={entry.time.getTime()}`（若合并可能同 tick 再补显式 id）。【已核实】
- `ComputerPanel.tsx:88` 表头硬编码 `'CPU'/'GPU'`，未用 `strings.zh/en` 的 `cpu/gpu`（中文为处理器/图形处理器，`ComputerPanel.tsx:19` 一带）。与 Android 一并修。【已核实（Android 侧同源问题已核实；Web 行号来自评审，grep 到 :89 紧邻）】
- `ComputerPanel.tsx:286-293` 透明度开关 `role="switch"` 上设 `aria-label={t.reduced}`，覆盖按钮内可见标签和 `<small>{t.follows}</small>`（「已跟随设备设置」），屏幕阅读器拿不到完整名称。删掉 `aria-label` 或改 `aria-labelledby` 指向标签与提示元素。【已核实】
- `styles/computer.css:17` 按钮 `min-block-size: 56px`、`:99` 输入 `min-height: 56px`，低于原生 `PanelButton` 的 60dp 眼手目标；WebSpatial manifest 声明 940×620 与 Android 窗口同尺寸，CSS px 近似 dp。提到 60px，或在文档明确 Web 面板仅桌面用、PICO 走原生 APK。【已核实】
- `styles/computer.css:99` 输入 `border:0; background:#f3f5f3` 对 `.panel-content` `#fcfdfb`（`:62`）边界弱；加 1px `#D5DAD6` 边框与聚焦环；`@media (forced-colors: active)`（`:153-158`）只处理开关/输入焦点，未覆盖 `.sample-history i/b`（`:74-75` 的轨道/填充纯背景色会被强制色剥离，历史条不可见；百分比文字仍在）。给 `i` 加 outline、`b` 用 `background: CanvasText`。【已核实】
- 旧 Web MR 应用 `src/App.tsx`（约 28KB）、`src/components/__tests__/App.test.tsx`、`src/i18n/` 仍在 typecheck/vitest 图中，但 `main.tsx:4,18` 已改挂 `ComputerPanel`，生产代码无 `import App`；CI build 是否 tree-shake 掉旧 action/stream 代码需看产物确认（与 B2 的宽 token 风险相关）。建议随死代码清理删除或确认 bundle 不含 `client.ts` 旧动作路径。【入口切换已核实；bundle 内容待核实】
- 轮询可见性暂停/恢复逻辑（`ComputerPanel.tsx:124-135`）与 stale 测试的微任务 flush 问题见 M9；Settings/错误残留与旧 poller 覆盖地址见 4.1 同构条目。【已核实】

### 4.3 Bridge（Go）`bridge/`

- `internal/server/server.go:214` auto-pair 吞 JSON 解码错误导致 fail-open 全 scope——已并入 B2 修复（400 + 默认 host_only）。【已核实】
- 路由缺少 revoke 端点——B3；安全头/health 主机名/query token——M10；CORS 通配与监听默认——M1。【已核实】
- `internal/pairing/pairing.go`：限流全局桶、`RotateCode` 无调用、代码日志——M5；`RevokeToken` 未接线——B3；重复配对不作废旧会话——B3。【已核实】
- `internal/telemetry/telemetry.go`：缺测指标假值——M2；锁粒度——M3。【已核实】
- `cmd/netdeck-bridge/main.go`：`-discovery` 新 flag 未进 PROTOCOL 文档（M8）；Windows 构建无 strip（M7）；无 TLS 选项（B5/M1）。【已核实】
- `internal/store/store.go`：Windows 权限位不等价 ACL、明文凭据——M10。【Chmod 代码已核实】
- `Makefile:59` Windows 产物缺 `-ldflags="-s -w"`（M7）；`.github/workflows/ci.yml:35-36` Windows 测试仅编译（M7）。【已核实】

### 4.4 文档与技能 `README.md`、`docs/`、`skills/`

- README 把全部 v0.2 说明折进 `<details>`（`:17-375`），当前构建/验证/CLI 用法默认不可见——M8/B5。【已核实】
- `README.md:3` 轮询间隔只写 5s，缺 10s 失败重试；`:13` Windows 配方的 `-discovery=false` 语义未解释——M8。【已核实】
- `docs/PROTOCOL.md:17-30` flag 列表缺 `--discovery`；修复后应补 revoke 路由、403 `insufficient_scope` 与 host-only 语义——M8。【已核实】
- `skills/netsight/SKILL.md:76` 仍描述新 App 会自动 probe health 并提供 1-Tap Auto-Pair，与新面板无探测/无向导不符；`:17` 的隧道保留规则与 `:277` 的 403 排障表仍有效，更新时保留。【已核实】
- `docs/APP_ICON.md` 与图标资产一致（雷达标为发布版复用，四份评审核对通过）；`android/vibelab.yaml` 口径与平面入口不一致（见 4.1 末条）。【已核实/待核实混合】
- PR 描述的验证段应在 B6 验收后更新：区分 Dec-3 头显截图、headless Web 回放图、CI 结果与待补的 head 真机证据。【流程建议】

### 4.5 图片与隐私资产 `docs/media/`

- **`docs/media/preview.webp`（v0.2 旧图，提交 `9983c20` 引入，非本 PR 改动）仍含可辨认的真实人名设备名**：本次直接查看该图确认，画面中一台 AirPlay 设备名形如 `<姓名>的 Mac Studio` 完整可读，另一台形如 `<姓名>的 MacBook Pro` 大部分可读，另有两台设备名残留片段（如 `…ac mini`、`…adio`）；IP 字段已模糊为 `0.0.0.0`。该图在 `README.md:43` 被引用，虽在折叠块内但仍会被浏览器加载，公开仓库/PR 页面持续暴露所有者与家庭成员姓名。`zero_leak_audit.py` 不扫二进制，所以审计全绿不覆盖此问题。处理：重新 scrub 或替换该图，或直接从 README 移除旧截图画廊（PR 已把旧资料折叠）；并对所有图片跑一遍 PII 视觉复查。【已核实（本次看图）；报告中已按要求移除人名】
- 本 PR 新增的 5 张图（`paired-computer-headset.webp`、`paired-computer-opaque.webp`、`host-metrics-headset.webp`、`windows-recent-samples.webp`、`windows-samples-decimal.webp`）经 security 评审逐张检查只有面板 UI/指标/时间戳，无姓名、IP、序列号、配对码；本次核对了其中三张的 git 溯源（B6）。【新图清洁性沿用 S 评审结论】

---

## 5. 与用户要求的差距（T40 路线决策，需用户/所有者拍板）

1. **需求基线**：本仓 `docs/handoff/NETSIGHT_DIRECTION.md`（2026-12-04，针对同一 head）与 `MASTER_BACKLOG.md` T40–T43 记录的 NetSight 主线意图是：在 PICO Space Pro 上做「凝视/射线指向房间里真实设备 → 全息面板与控制」的舰队体验，覆盖用户的多台 Mac/Agent 与已部署隧道；历史反馈口径是「支持的还是太少了 / 实在差太多了」。T41 要求真实检测闭环（Camera2/SpatialML + 标记/Mesh 锚定），T42 补协议与 home-lab E2E，T43 就是本报告 B1/B2/B3/B5/M1 的安全批次。
2. **本 PR 实际交付**：一个单会话、单台已配对电脑的只读指标面板（Android Compose + Web + 桥 `/api/v1/host`），配对方式为「硬编码环回一键（依赖外部隧道）」或「手输地址+6 位码」；没有发现列表、多主机、mDNS/LAN 扫描接入新入口、自动恢复已知伴侣或舰队视图。新入口 `NetSightApp.kt:11` 只渲染 `ComputerPanel()`；Manifest 删掉了 `ACCESS_NETWORK_STATE`、`CHANGE_WIFI_MULTICAST_STATE`、`SPATIAL_DATA/EYE_TRACKING/HAND_TRACKING` 与 `gazedrop://` queries；`LanRadarDiscovery`、桥五引擎发现、`compute_hosts`、旧 MR 三容器全部成为不可达但仍打包的死代码。
3. **关键判断（与 kit 决策备忘录一致）**：旧旗舰的物理检测是空 stub（`SpatialTrackingController.kt:54-65` 的 detector 返回 `emptyList()` 且无调用方），Full Space 射线命中的未钉选锚点是按 1.65m 弧合成的坐标——原样恢复 main 旗舰等于恢复虚假演示，路线 A 已被备忘录否决。备忘录推荐**路线 C：保留本面板作为应用首页和稳定底座，另开「MR 透视」双入口，用 QR/AprilTag + dToF Mesh 锚定 + 一次确认绑定做真实闭环**（Day-3 相机通路闸门，约 2 周对齐 12-19 截稿）；**路线 B：诚实收敛为「电脑面板 + LAN 雷达」，MR 代码归档，营销改口径**，作为兜底。
4. **对合并决策的含义**：
   - 本 PR 的代码缺陷（第 2、3 节）与路线选择无关，应先在面板线修完（T43 批次已可独立开工，且 `MASTER_BACKLOG.md:118` 已注明 T43 先出补丁建议避 `server.go` 冲突）。
   - 若选 B：本 PR 修完阻断项即可作为收敛后的产品主体合并，但必须同时恢复/接入 LAN 雷达发现入口（桥与 `LanRadarDiscovery` 代码都还在）、删除或归档旧 MR 死代码与夸大文案、更新 vibelab/参赛材料口径。
   - 若选 C：本 PR 作为底座合并（或先合修复批次），发现列表/双入口/真实锚定走 T41 新分支，不要在本 PR 内膨胀；但 B6 的头显验收和 B4 的返回导航是双入口共用的地基，必须先过。
   - 另有上架合规线（`docs/compliance/netsight.md`）：release keystore、隐私政策、Space Pro 分层图标、设备矩阵等是 PICO 商店提交阻断项，与 PR 代码合并是两条轨道，M7 只覆盖其中工程部分。

---

## 6. 建议的修复顺序（给执行者 Codex）

工作仓库：`/Users/ln/Developer/Personal/netsight-mr`，在 PR `feat/paired-computer-panel` 分支上提交（本报告只写入 kit 仓 handoff 目录，不改动 netsight-mr）。建议每一步独立提交、保持 CI 绿。

1. **先锁行为测试（红→绿）**
   - Web：在 `ComputerPanel.test.tsx` 加轮询首读 403 用例（断言 `restoreHostSession()` 非空、不跳 Pair、出现非过期错误态）；加宽 scope claim 用例；加裸环回/裸远程 `computerOrigin` 表测；把 stale 用例的断言改为 `waitFor`/flush 微任务链。
   - Android：`HostMonitorTest` 加裸环回 scheme、403 首次抛出类型、无效存储 origin 用例；抽轮询控制器或加 Compose 测试覆盖 403 保留会话。
   - Go：`server_test.go` 加 `/pair/revoke` 用例、auto 畸形 body 返回 400、host-only 与宽 scope 断言；telemetry 加缺测 metrics 省略用例。
2. **修 B1 状态机**：两端把 401 与 403 分流；新增 `HostScopeMismatch`/对应文案（中英 `host_panel.xml` 与 `strings`）；403 保留会话、记 missed、专用重试/重配态；Change 模式给旧 poller 加代际或暂停，认证失败不覆盖编辑中地址；打开 Settings/切页清错误。
3. **修 B2 scope 诚实性 + auto 解码**：两端解析并持久化/标记 scopes，legacy 宽 token 走只读路径并提示升级（口径先与所有者确认「拒绝落盘」还是「标记 legacy」）；`handlePairAuto` 解码失败返 400、`host_only` 默认 true；补测试。
4. **修 B3 撤销链路**：加 `POST /api/v1/pair/revoke`（`requireAuth` + `RevokeToken` + 删持久化）；两端 Forget 先 best-effort 调撤销再清本地；同 client/origin 重配作废旧会话。
5. **修 B4 返回导航**：Android 加 `BackHandler` 页面映射；Web 补 Settings/Pair Escape；真机/测试验证。
6. **修 B5 首跑连接**：裸环回默认 http（两端 + 测试）；CTA 前 health 短探与「无通道」专用文案/帮助页（含 `spacepro netdeck tunnel`、`adb reverse`、SSH 三条命令）；未配对 Settings 改名/门控；同步 README 可见段与 `SKILL.md:76`；LAN 明文或 TLS 的产品决策落地（代码+`network_security_config`+文案一致）。
7. **落 T43 安全批次（M1/M5/M10）**：默认 loopback 监听 + `flag.Visit` 修配置 precedence + 显式 LAN 警告 + mDNS 条件广播；限流按 IP；`RotateCode` ticker 与日志掩码；health 去主机名；安全头；query token 收窄；Windows DACL/DPAPI 或文档说明。
8. **修数据诚实与性能（M2/M3）**：metrics 按 Available 省略/nil、Linux 零值；Collector 锁拆分/CPU 专用锁或 singleflight。
9. **UI 打磨批（M4 与 4.1/4.2 条目）**：hover 色、表头本地化、row key、aria-label、liveRegion、时间格式、Settings 带端口、输入边框/对比、56→60px、forced-colors 历史条、Toolbar 描边内缩、spinner、token 统一。
10. **发布工程与死代码（M7/4.1）**：版本 bump 0.3.0；Windows strip；CI Windows 测试 job 或改名；release keystore/R8 按合规文档推进；死代码删除/归档与 T40 路线决策联动，不在本修复批里做大范围删除以免冲突。
11. **全量验证**：`cd bridge && go vet ./... && go test -race -count=1 ./...`（建议隔离 `GOCACHE`/`GOTMPDIR`）；`cd web && npm run typecheck && npm test -- --run && npm run build`；`cd android && ./gradlew testDebugUnitTest lintDebug assembleDebug assembleRelease`；确认 GitHub CI 全绿；用 `gh pr diff`/diff 自查无 PII、无凭据。
12. **设备验收与证据（B6）**：修复 head 出 APK 后在物理 PICO Space Pro 走查第 2 节 B6 清单（含 B4 返回、M4 hover、History/Settings/solid 截图），更新 PR 描述；若设备不可用，在 PR 明确标注 head 原生 UI 未验收。
13. **合并与后续**：B1–B6 闭环且 CI/测试绿后可合并面板线；M1–M10 中安全批次（第 7 步）建议在公开发布/比赛演示前完成；T40 选 B/C 后另开发现列表/双入口（T41）或归档 MR 代码。

---

## 7. 统计与合并判据

- 合并报告条目：**阻断项 6**（B1–B6，其中 B6 为设备验收证据门）；**主要问题 10**（M1–M10）；**次要/细节 34 条**，按 Android 面板（12）、Web 面板（7）、Bridge（7）、文档技能（6）、图片隐私（2 组）分组去重；四份原评审的 Nit 已全部并入第 4 节。
- 本次直接核实的 Top 主张 7/7（含 1 项截图溯源附加核对）；标注【待核实】的均为真机行为、外部 QA 回执或未逐行重读的评审测算，已在条目内写明。
- 合并判据：B1–B3 是数据/安全正确性硬门槛（有确定可达场景和测试要求）；B4/B5 是 PICO 主输入与首跑可用性回归；B6 是证据诚实门槛。六项闭环 + 第 11 步测试/CI 全绿后，结论从「需修改」转为「可合并面板线」；自动发现舰队不在本 PR 内判定，走 T40 决策。
