# PR nwverse/persona#21972 四份独立评审合并报告（head `e8c195298173a4c554bb263cfd83fa7448f3bdfe`）

| 项 | 内容 |
|---|---|
| PR | nwverse/persona#21972《feat(spacepro): open the paired Persona Web workspace on PICO》 |
| Head SHA | `e8c195298173a4c554bb263cfd83fa7448f3bdfe`（分支 `feat/21938-pico-web-workspace` → `main`；PR 为 **Draft**、OPEN；110 文件，+4097/−851，diff 6820 行） |
| 代码检出 | `/Users/ln/Developer/Personal/persona-spacepro-integration`，HEAD 与 head 同 SHA、工作区干净；本报告引用的行号均对应该树 |
| 关联 issue | #21938《Use the existing Persona Web workspace as the PICO Space Pro home》（OPEN） |
| CI 状态 | `gh pr checks 21972` 无任何 check；`android-test.yml`、`ci.yml` 均为 `workflow_call`/`workflow_dispatch`，PR 不触发；PR 上 0 review、0 评论 |
| 合并整理日期 | 2026-12-04 |
| 评审来源 | correctness、uiux、security、intent 四份独立评审（同一 head） |

## 一句话结论

**需修改后再合并：工程架构和安全边界扎实，四份评审均未发现安全 Blocker/Major，核心网关鉴权、凭据隔离、草稿加密和下载恢复经抽查可靠，不需要重做；但有两个合并闸门未过——head 从未在目标 PICO 上完成 issue #21938 明确要求的真机验收，且 `*.persona.localhost` 环回域名依赖在评审设备的系统解析层被本次合并复测反证（解析进 fake-IP VPN，Chromium WebView 是否短路环回仍待真机确认）。** 另有 7 项主要问题（60dp 触控目标系统性不足、Web→原生窗口交接静默丢弃、中文非确定性默认且原生语言不联动、release 包内置可达的 Demo 假数据轨道、扫码配对入口埋藏且文案 Mac 中心化、文件恢复截图头部碎裂、CI 未覆盖新 Web 资产与两个新 harness）。阻断闸门通过、主要问题修复并补测试、CI 有 exact-head 回执后，才可转 Ready 并进入复审。

计数：阻断 2（B1–B2）；主要问题 7（M1–M7）；次要细节 30 条，归为 S1–S9 九组（已跨四份评审去重并按文件分组）；与用户要求差距 6 项（G1–G6）。

## 复核方法与标记约定

- 本次合并在写文件前抽查了顶部 Blocker/Major 主张：PR 元数据与正文（`gh pr view`/`gh pr diff`，diff 已存 `/tmp/persona21972/pr.diff` 核对）、head 源码直读约 30 个锚点、PR 固定 commit 上的 6 张证据截图下载后逐张查看、对在线 PICO（序列号脱敏为 `PB3110****`，Android 16，型号 B3110，WebView `138.70.18`）做了只读 DNS/网络探测。
- 标记：**【已核实】**＝本次在 diff/head 源码/PR 元数据/截图/设备探测中直接确认；**【待核实】**＝代码机制成立但实际运行效果（真机 WebView、像素、Gradle 任务图、CI）本次无法确认，或结论依赖产品决策。复合条目标注哪一部分已核实、哪一部分待核实。
- 剔除一项误报：security 评审 Nit 称 `todos-zoom-light.png` 实际是深色、`todos-zoom-dark.png` 实际是浅色（标签互换）。本次下载 `caf7c7bf` 的两张图逐张查看：light 图确为浅色主题、dark 图确为深色主题，**标签正确，该子项不成立**（截图入库策略问题本身保留，见 S9a）。
- 脱敏：非回环 IP、设备序列号、人名、截图中的虚构机器/工作区/人名/待办标题均不转录；设备 fake-IP 与 LAN 地址写作 `<private-ip>`，序列号写作 `PB3110****`。`127.0.0.1`/`::1`/`127.0.0.0/8` 是 PR 源码和修复方案中的协议回环常量，为保证修复可执行按原样保留；文件路径一律用仓库相对路径。

---

## 一、阻断项（合并前必须解决）

### B1. 当前 head 没有真机验收，issue #21938 的核心验收项悬空 —— 【已核实】

**事实（PR 正文与 issue 原文均已核对）：**

1. PR 正文 Verification 节逐字写明：最新 debug APK（SHA-256 前缀 `2f1614dc`，源码 `1a5c210c3`）"has been verified on the build host and awaits installation"；"The last foreground conversation test on the headset used `23b17a80` from #21777"；"The current foreground launch, file picker and conversation still need physical acceptance."
2. UI change self-check 中 "Large UI change" 复选框未勾，注明 "A new physical screenshot and physical system-picker acceptance are pending. A human visual review is requested."
3. issue #21938 验收原文要求："A paired user should reach the real Hub workspace from the launcher, open an existing conversation, send a message and see the reply. Unpaired and disconnected users should have an actionable connection screen. **Verify the result in a headset window.**"
4. PR 所附 9 张图中，4 张 workspace/todos 与 4 张 file 图都是桌面 Chromium 1280×800 渲染（workspace/todos 取自更早的 `fe221a8a` 包资产，todos 为浏览器 200% 缩放即 640×400 CSS 视口；file 图为组件夹具渲染）；唯一真机分辨率图（2560×1560）来自 #21682 的旧原生仪表盘，不是本 Web 工作台。
5. `gh pr checks` 显示该分支无任何检查；没有独立 CI 回执证明 head 的测试/构建结果（PR 正文的 168 个单测、lint、assemble、887 文件哈希一致均为作者本地自述；intent 评审验证了 `e8c1952^{tree}` 与 `1a5c210c3^{tree}` 字节相同，即待装 APK 源码树就是 head 树，这一点降低了源码偏差风险，但不替代真机验收）。
6. 设备现状（本次只读探测）：`PB3110****` 在线（USB + 两个网络 transport），已安装 `com.example.persona.spacepro`（versionName V1.0.0），但 PR 正文明确 head 对应 APK 尚未安装；本次未启动 app、未改动设备状态。

**后果：** 空间窗口尺寸与缩放、CSS px↔dp 射线命中、原生 Toolbar 与 Web 头部重叠、SAF 系统选择器、麦克风权限叠加、`persona.localhost` 在 PICO WebView 内的解析（B2）、真实发送/回复往返，全部只有桌面浏览器和 JVM 测试证据。PR 可以靠这些证据合并，但 #21938 的验收标准没有满足。

**闸门要求：** 在 `PB3110****`（PICO OS 6 / Android 16）安装与 head 同树的 APK（`2f1614dc` 或用 `e8c1952` 重建），zh-Hans、浅/深两色，走通：启动→未配对连接/QR→配对→工作台加载→打开已有会话→发送→看到回复→附件选择器→系统 Save As 导出→工具栏→弹出 Agent 窗/远程屏幕窗；留存真机截图/录屏贴到 PR 评论或正文（用 GitHub 原生图片上传，不入库，见 S9a），勾选 UI 自检框并把 Draft 转 Ready。

### B2. `*.persona.localhost` 环回域名假设未在目标 WebView 证实；设备系统解析层已被本次复测反证 —— 【已核实；WebView 实际连通待核实】

**代码事实（head 已核对）：**

- `android/spacepro/src/main/kotlin/persona/spacepro/remote/HubWebGateway.kt:105`：每个网关实例生成 `p-<32 位随机 hex>.persona.localhost`；`:106` 生成 256-bit 会话 cookie；`:114` Ktor 实际绑定 `host = "127.0.0.1", port = 0`；`:419` 把 authority 拼成 `"<随机主机名>:<端口>"`，WebView 全程导航到该 DNS 名。
- `android/spacepro/src/main/res/xml/network_security.xml:9-16`：对 `persona.localhost`（`includeSubdomains="true"`）放行明文，注释称其为 "loopback-only DNS suffix"。
- 桌面 harness 自己不依赖通配环回解析：`web/e2e/spacepro-workbench.mjs:16` 启动 Chromium 必须带 `--host-resolver-rules=MAP *.persona.localhost 127.0.0.1`；JVM 网关测试用直连环回 URL 和自定义 OkHttp `Dns`，不覆盖设备解析。

**设备证据（本次合并于 2026-12-04 只读复测，与 correctness/security 评审此前观察一致）：**

- 设备 `tun0` 为 fake-IP TUN（地址 `<private-ip>/30`，Clash/FlClash 类，fake-IP 池在 RFC 2544 保留段）。
- 系统解析器把 `p-<32hex>.persona.localhost` 解析到 fake-IP 池地址 `<private-ip>`（本次为 `.17`，原评审观察到 `.16`/`.14`，池地址随分配变化），ICMP 被本地 fake-IP 栈应答（约 1 ms）；`localhost` 正常解析 `127.0.0.1`。
- 设备 WebView 版本为 `138.70.18-rc.g723b1361`。security 评审引 Chromium M138 源码称 Chromium 解析器对 `*.localhost` 有内置环回短路（`ServeLocalhost`/`IsNormalizedLocalhostTLD`），若该短路在 PICO WebView 生效，生产 WebView 仍会直达环回网关。**本次无法在不启动 app、不干扰共享设备的前提下证明实际 WebView 连接走哪条路。**

**后果：** 若短路不生效（或未来 WebView/加载面变化），WebView 首导航进入 TUN/fake-IP，到不了绑定环回的网关，工作台落到不可用恢复页或 WebView 错误页，头条功能在该设备/网络下不可用；携带 `persona-workspace` cookie 和随机 Host 的明文请求会经过设备上代理。网关的 Host 精确匹配 + 常量时间 cookie 校验使泄露的 cookie 无法单独认证环回网关，所以这是合并闸门和防御纵深问题，不是已确认的直接入侵。

**处置：**

1. 与 B1 同一真机闸门执行：VPN 开/关两种状态下验证 WebView URL 保持 `p-*.persona.localhost:<port>`、网关日志看到环回请求、一次 `/api/v1/` 调用和一个 `/ws/ports/` 连接成功，抓 logcat/WebView net error。
2. 若真机证明 Chromium 短路可靠：保留后缀，但加原生启动解析自检——解析生成的主机名必须得到环回地址，否则直接进 `WorkspaceRecovery`。
3. 推荐长期消除 DNS 依赖：每个窗口从 `127.0.0.0/8` 选唯一环回字面量（如 `127.<r1>.<r2>.1`），Ktor 绑定该精确地址，origin 用 `http://<ip>:<port>`；host-only cookie 按唯一 IP 隔离，效果等同今天的随机主机名，主工作台与 detached 屏幕两个网关不会碰撞。注意 cookie 不区分端口，若仍用同一主机名+不同端口，当前固定 cookie 名和 `tokens.size != 1` 校验（`HubWebGateway.kt:149-151`）需改成实例级 cookie 名；改用唯一 IP 则无此问题。`network_security.xml` 同步放行这些字面量明文（spacepro app 唯一明文对端就是环回网关，Hub 流量仍是 HTTPS + pin/系统信任）。

---

## 二、主要问题

### M1. Web 层触控目标系统性停在 44px，低于头显 60dp 标准；新原生恢复按钮没有命中目标修饰 —— 【已核实】

**事实：**

- `web/src/views/spacepro.css:53-62` 的头显放大层只对白名单选择器设 `min-inline-size/min-block-size: 44px`（侧栏 rail、少量 `header.h-14` 图标按钮、shell switch、终端控件、composer 按钮）；`:90-97` 只覆盖 pending 卡片按钮、文件树 `treeitem`、`menuitem`。PR 自检也只声称 "targets of at least 44 CSS pixels"。
- 大量实际控件不在覆盖内且更小：文件预览 tab/芯片是 `py-1 text-xs`（约 28–32px，`web/src/views/machines/FileBrowserPanel.tsx:1630-1655`），下载锚点 `h-8 ... text-xs`（32px，`:1707-1717`），tail 行数 `select` 为 `h-7 text-xs`（`:1678-1689`）；To-dos 页头 List/Calendar/New-to-do/Search/Select 在 PR 自己的 200% 缩放截图中折算约 32–40 CSS px（本次查看 `todos-zoom-light.png` 佐证）；侧栏行 token `--sidebar-row: 46px`（`spacepro.css:4`）；建议 chip、会话行约 32–46px。
- 原生标准是 `android/spacepro/src/main/kotlin/persona/spacepro/ui/SpatialThemeTokens.kt:73` `HitMin = 60.dp`，`spatialHitTarget()`（`:140-142`）给 `defaultMinSize(60dp)`。新恢复组件 `WorkspaceRecovery` 的 Retry/连接两个 `Button`（`HubWorkspaceWindow.kt:171-172`）没有任何 modifier；远程屏幕失败态 Retry（`RemoteScreenWindow.kt:256-258`）只有 `Modifier.align(Alignment.Center)`。同 app 其他 CTA（欢迎屏、设置页、工具 popover 内的连接按钮）都用了 `spatialHitTarget()`/`spatialIconTarget()`。
- e2e 的 `target()` 断言只写 `width >= 44 && height >= 44`（`web/e2e/spacepro-workbench.mjs:40`），把低标准固化。
- 主窗口约束 `minWidth = 1080.dp, minHeight = 680.dp`（`android/spacepro/.../Main.kt:36`），证据截图为 1280×800 CSS，44 CSS px 在此映射下约等于 44dp；真实 dp↔CSS 映射和射线命中未真机验证（并入 B1）。

**后果：** PICO Space Pro 的射线是细指针、pinch 容错低于触摸/鼠标。文件下载/重试、To-do 行操作、chip、恢复页"重试/连接"等小目标容易误触相邻控件（文件行编辑/删除图标间距约 28px），产生错误动作或重复捏合。这与项目自己的空间 ergonomics 注释（"Hit targets >= 60 dp ... for effortless eye-gaze + pinch comfort at ~1.75 m"）直接冲突。

**修复：** 把 `[data-spacepro-host]` 交互地板提到 60px：用宽规则覆盖 `:is(button,a[href],[role=menuitem],[role=tab],input,select,textarea,[contenteditable])` 的 `min-block-size:60px` 并配足够 inline padding，或引入根缩放 token；覆盖页头工具栏、chip、列表行而不是维护白名单。给 `WorkspaceRecovery` 和 `RemoteScreenWindow` Failed 按钮加 `Modifier.spatialHitTarget()`。e2e 关键流程断言改 ≥60。B1 真机 pass 中加射线命中测试（浅/深、zh）。

### M2. Web 发起的弹出窗口/屏幕动作在原生状态未水合或目标标记离线时被静默丢弃 —— 【已核实】

**事实链：**

- Web 动作的解析是严格且权威的：`WorkspaceNavigation.kt:50-65` `windowAction` 校验 `/_spacepro/window`、唯一 `type`/`machine`/`session` 参数，返回 `WorkspaceLocation(SessionKey(machine, session), machine)` 或 `WorkspaceLocation(machine=...)`；拦截点 `HubWorkspaceWindow.kt:250-253` 在主框架手势 GET 时调用 `WorkspaceLocation.windowAction(url, origin)?.let(openWindow)` 并 `return true`（导航被消费）。
- 但回调 `HubWorkspaceWindow.kt:119-125` 加了两个列表守卫：agent 分支要求 `state.sessions.firstOrNull { it.key == target.session }` 命中；screen 分支要求 `state.machines.firstOrNull { it.id == target.machine && it.online }` 命中。未命中时什么都不做，也没有 toast。
- 被调用的 opener 本身不需要这些列表：`SpatialAppController.popOutAgentWindow(context, sessionKey)`（`:614-628`）直接用传入 key 更新 state、`loadSessionItems`、`ensureTerminalPreview` 并打开 detached 窗口；OS intent 路径（`:2051-2058`）直接用显式 id 调同一方法；屏幕 intent 路径（`:2059-2071`）用 `RemoteScreenTargets.machineForRequest` 解析，未命中时走冷启动兜底 `PicoOsHooks.openDetachedRemoteScreenWindow(context, boundId)`，注释明确 "Cold start: the hub reconnect has not delivered machines yet ... it hydrates its target once that machine appears (#21529)"，且没有 `online` 门槛。
- 同一守卫还出现在原生工具菜单 `HubWorkspaceWindow.kt:141-150`（菜单内弹出项依赖列表命中，未命中时菜单项不渲染——行为略好但与 Web 路径不一致）。
- `PicoOsHooks.openDetachedAgentWindow/openDetachedRemoteScreenWindow` 把 `openWindowContainer` 的 `RuntimeException` 吞掉只留注释（`hooks/PicoOsHooks.kt:104-125`），容器打开失败也无用户反馈。
- 桌面 e2e 只断言 `/_spacepro/window` 的查询参数；没有任何 Kotlin 测试覆盖这个回调。

**后果：** 配对后/Hub 重连后头几秒原生快照未填充、Web 内新建会话尚未进原生 wire delta、或原生 roster 把机器标 offline 而 Web 路由可达（detached 屏幕窗自身有 connecting/offline 阶段）时，用户点 Web 的弹出/开屏控件：导航已被拦截取消，无窗口、无提示，控件像死了一样。这正是 PR 承诺的"launch a supported conversation or machine screen in a separate spatial window"在新会话/冷启动场景的失效。

**修复：**

- agent 分支直接用解析 key：`target.session?.let { key -> controller.popOutAgentWindow(context, key) }`。
- screen 分支对齐 intent 路径：`state.machines.firstOrNull { it.id == target.machine }?.let { controller.openRemoteScreenWindow(context, it) } ?: PicoOsHooks.openDetachedRemoteScreenWindow(context, target.machine)`；建议抽 `SpatialAppController.openRemoteScreenForId(context, id)`，内部复用 `RemoteScreenTargets.machineForRequest` 和冷启动兜底。
- 两条路径都无法打开时 toast 复用 `R.string.spacepro_workspace_link_unavailable`；`PicoOsHooks` 吞异常处把失败回传/提示。
- 加 JVM/Compose 测试覆盖解析表：已水合、空列表冷启动、刚新建会话、离线机器四种情形。

### M3. 中文不是确定性默认；原生语言选择不控制 Web 工作台；ephemeral origin 使 Web 内语言/主题偏好每次启动丢失 —— 【机制已核实；真机语言表现待核实】

**事实：**

- Web i18n 把 `zh-Hans` 作为源语言（`web/src/i18n/index.ts:14` `SOURCE_LANG="zh-Hans"`），但偏好默认是 `"system"`（`:58-65` 无 localStorage 时返回 `system`），`preferredLanguage` 取 `navigator.languages[0]`，解析不到目录时回退 `"en"`（`:15,47-56`）。
- `web/src/views/spacepro-panel.ts:7-13` 启动时只设置 `data-spacepro-host`、处理 `/login/device` 重定向、安装文件桥、`await restoreSpaceProDrafts()`，**不注入语言或主题**；网关只转发 WebView 的 `Accept-Language`（`HubWebGateway.kt:186-188`）；原生语言卡片 `SettingsPane.kt:367-402` → `SpatialAppController.setLanguageSelection`（`SpatialAppController.kt:336-342`）只重新 wrap Context、影响 Compose chrome，WebView 不重建、不调用 web 语言 setter。
- 每个网关用新随机主机名+临时端口（`HubWebGateway.kt:105,114`），`WorkspaceGateway.kt:32-33` 以 `(access, retry, persistDrafts, app)` 为 key 重建；`HubWorkspaceWindow.kt:105` 又以 `gateway.origin` 为 key 销毁重建 WebView。Web 的 `localStorage["persona.language"]`/`persona.theme` 按 origin 持久，但 origin 永不复用；只有草稿通过原生桥跨 origin 恢复（`web/src/lib/spacepro-drafts.ts`），语言/主题不在桥接范围。
- 证据 nuance：PR 头条 `workspace-light.png` 确为英文 chrome（本次看图确认："What can I do for you?"、Overview/Inbox/To-dos 等），但该批截图由 `spacepro-workbench.mjs:23` 硬设 `localStorage.setItem("persona.language","en")` 生成，所以英文截图部分是 harness 设定，不能单独证明中文系统设备上的表现；PR 的 file 截图是中文（组件测试以 zh 渲染），三份 `strings.xml` 的新 zh 文案完整、质量好。设备当前系统语言未在本次探测中读取。

**后果：** 系统语言为英文的头显、语言重置后、或用户在原生设置里选"简体中文"后，整个 Web 工作台仍可能是英文；原生语言卡片看起来无效。用户在 Web 设置里选的语言/主题在下次启动或 Retry 后随随机 origin 丢失。这与任务方"PICO 产品中文默认"的要求（G3）有差距。

**修复：** SpacePro 面板启动时，无显式语言选择则默认 `zh-Hans`；或把原生 `SpatialLocale` 解析出的有效 tag 通过启动注入（index.html bootstrap / 网关 cookie / `evaluateJavascript`）种子 `persona.language` 和主题，在 `initI18n` 之前生效。原生语言切换后持久化并重建 WebView 或调用 web 语言 setter+reload，一个设置控制两层。把语言/主题纳入按 pairing 的原生持久化（与草稿同分区）或由网关在 serveAsset 时注入 bootstrap。B1 真机证据必须包含 zh-Hans 全工作台（不只是文件页）浅/深截图。

### M4. 完整 Demo 假数据轨道随 release APK 发布且有三个导出入口，与"生产级、无 demo/mock/假数据"要求冲突 —— 【已核实】

**事实：**

- `android/spacepro/build.gradle.kts:133` 无条件 `implementation(project(":core:demo"))`；release 开 minify（`:93-99`），`android/spacepro/proguard-rules.pro:9` 有 `-keep class persona.core.demo.** { *; }`；`SpatialAppController.enterDemo`（`:1187` 起）没有 `BuildConfig.DEBUG` 门控。
- 生产设备上有三条可达路径：导出的 LaunchActivity（`AndroidManifest.xml:65` `exported="true"`）intent-filter 含 `persona.spacepro.ACTION_ENTER_DEMO`（`:90`）和 `persona://` scheme VIEW（`:74-76`）；`PersonaAppFunctionService` `exported="true"`（`:147-148`）暴露 App Function `persona.enter_demo`，分发在 `SpatialAppController.kt:2049`。任何本地 app、adb、深链或系统助手都能拉起含虚构机器/会话/终端/远程屏幕的 Demo 座舱。
- 普通用户界面没有入口：`spacepro_try_demo`（"离线演示预览"）只存在于三份 `strings.xml`（`values/strings.xml:27`、`values-zh/strings.xml:17`、`values-ja/strings.xml:17`），Kotlin/XML 零引用；`ConnectionWelcome`（`AssistantPane.kt:138-177`）只有主探测/连接按钮和次"其他连接方式"；Demo 内只有"退出演示"（`MainCockpitWindow.kt:751-757`、`SettingsPane.kt:277-281`）。
- PR 正文仍明确写 "The native pairing, connection recovery and the explicit offline demo remain available"，说明作者有意保留该轨道；PR 证据本身也大量使用公开演示 Hub 和虚构夹具数据。

**后果：** 与任务方转述的"生产级、无 demo/mock 模式、无假数据"要求（G5）直接冲突；评审/评测者可能从导出入口落入假座舱并误认为真实集成；release 攻击面和 UX 面扩大。当前是"代码全量进 release、普通用户不可见、外部入口可触发"的中间态，必须由 owner 做产品决策，不能由执行者默默二选一。

**修复（两条路线，先决策）：**

1. 按生产要求剥离：Demo 轨道限 debug（`enterDemo` 加 `BuildConfig.DEBUG` 门控；manifest 用 placeholder/source set 在 release 移除 `ACTION_ENTER_DEMO` 与 `persona://demo` filter；release 不注册 App Function；删 proguard keep；release 组合路径移除 Demo 分支与 `:core:demo` 依赖）。
2. 若 Demo 是有意保留的离线体验：在未配对连接屏加低强调"离线演示"按钮接到 `controller.enterDemo(context)`（带现有替换 Hub/草稿警告语义），让死字符串和 PR 声明一致，并在 PR 中记录 owner 批准。

### M5. 最易上手的扫码配对埋在二级入口；欢迎文案以 Mac 为中心；APK 内没有 LAN 自动发现 —— 【已核实】

**事实：**

- `ConnectionWelcome`（`AssistantPane.kt:164-174`）主按钮是"重新探测"/"连接 Mac Hub"（`onRetry`/`onConnect`，带 `spatialHitTarget`），次按钮才是"其他连接方式"；相机扫码在连接设置内（`SettingsPane.kt:271-276` 的 Scan QR 按钮，受 `showPairing` 门控），手动链接/Token 表单在 `:293-363`。欢迎屏没有说明 Hub 侧二维码在哪里生成（Web 设置 → 设备 → 连接新设备）。
- 本地发现只有 `probeLocalMacHub`（`SpatialAppController.kt:353`），默认端点 `DEFAULT_LOCAL_HUB_URL = "http://127.0.0.1:18660"`（`:3179`）；全 `android/spacepro/src/main` grep 不到 `NsdManager`/`NsdService`/mDNS。独立头显上环回指向头显自身，只有 ADB reverse 或 kit 的无线环回桥把 Mac Hub 端口映射到头显时探测才成功。唯一静默配对路径（`ACTION_IMPORT_PAIRING` + `cacheDir/spacepro-pair-<id>`）要求环回端点且手递受 `FLAG_DEBUGGABLE` 门控（`platform/LaunchActivity.kt:144-166`），由仓库外 `scripts/spacepro-auto-pair.sh` 经 ADB 驱动。
- Mac 中心化文案（`values-zh/strings.xml`）：`:137` "正在连接 Mac Hub…"、`:140` 检测到 Mac Hub 的轻捏文案、`:161` `spacepro_web_offline_title`="连接 Mac Hub 后查看"（被 Settings 完整设置 gate `SettingsPane.kt:120-123` 和 Demo 工作台目的地 `MainCockpitWindow.kt:227-230` 使用）；`:105` 手动链接标签内嵌 "（ADB 隧道也可用 http://127.0.0.1）" 开发者注记。而 PR 更新的 `docs/android/pico-space-pro.md` 已泛化为 "Start the Persona Hub on your computer"，Hub 可跑在 Linux/Windows/远程 HTTPS。

**后果：** Windows/Linux/远程 Hub 用户冷启动看到主按钮反复探测环回失败，可能以为 app 不支持自己的电脑；非技术用户难以发现相机 QR 和手动表单。四份评审中的 intent 评审把"自动发现用户的 Mac/agents、无需手动配对"列为 owner 明确要求（G4），但该零点击路径依赖本 PR 之外的 pico-space-pro-kit 工具/ADB，APK 自身不交付。若自动发现不在 #21938 范围，应在 PR/issue 显式声明并开跟进项由 owner 签字。

**修复（低成本部分先做）：** 欢迎屏加主"扫码配对"按钮直接启动 `QrPairingScanActivity`，配一行 Hub 侧指引；"Mac Hub" 文案统一改为"电脑上的 Hub"（Mac 本地探测保留为自动快捷项）；ADB/环回注记收进"高级/开发者"折叠。自动发现按决策补 mDNS/NSD（Persona Hub 服务）或有界子网健康扫描 + 一键配对审批（复用 `HubPairingClient`），或让 kit 无线桥在 release 有安全的 IPC 手递。

### M6. 文件预览头部在窄面板下元数据碎裂，PR 自己的"已恢复"证据图可见 —— 【已核实（本次亲自查看截图）】

**事实：**

- `web/src/views/machines/FileBrowserPanel.tsx:1616-1626` 头部是 `flex flex-wrap`：meta 列 `div.min-w-0.flex-1` 内有 `h3.truncate` 文件名（`:1619`）、大小 span（`:1620`）、`preview.mode` 权限串 span（`:1621`，`font-mono text-xs`，无 `whitespace-nowrap`）、`p.truncate` 路径（`:1623-1625`）；右侧操作簇（`:1628-1718`）含预览/日志末尾 tab、恢复态多出的 Edit 按钮、不换行、下载按钮，共同挤压 meta 列。
- 本次下载并查看 PR 固定 commit `ab2fc1f1` 的 `file-recovered-light.png`（1280×800）：预览栏约 330px 宽时，标题截成"恢复…"，权限串 `-rw-r--r--` 在连字符处逐段折行成 `-rw-`/`r--r-`/`-` 堆叠，路径截成 `/Wor…`，按钮行拥挤。`file-error-*` 图因 `preview` 为 null（无 mode 串、无 Edit）而正常——碎裂恰好出现在 PR 展示的恢复/健康态。图中数据为公开合成夹具（虚构机器/工作区/文件名），无真实 PII。

**后果：** 用户走完头条文件恢复流程后看到内容恢复了，但头部像渲染损坏（权限碎片、文件名省略），削弱对恢复结果的信任，也难以辨认文件。

**修复：** 窄 pane 下头部纵向堆叠，操作簇 `w-full justify-end` 换到自己的整行；mode span 加 `whitespace-nowrap` 并在窄断点隐藏（目录行已显示权限）；标题尽量完整、只截断路径。在 `FileBrowserPanel.test.tsx` 加约 470px（或实际预览 pane 宽度）断言：权限串不产生折行碎片、关键文本可见；修复后重拍恢复截图替换 PR 证据。

### M7. 新 npm 资产构建和两个新端到端 harness 在 CI 之外；exact head 无 CI 回执 —— 【已核实；lint/test 是否触发资产构建待 Gradle 实测】

**事实：**

- `.github/workflows/android-test.yml:44-57` 只安装 Java 21、Android SDK（platform-37/build-tools 37/NDK 29）、Rust targets 和 Gradle；全文与 `scripts/ci/android.sh` grep 不到 `setup-node`/`npm`。干净 ubuntu runner 自带 Node 但没有 `web/node_modules`。
- `android/spacepro/build.gradle.kts:23-31` 的 `buildHubWeb` 是 Exec 跑 `npm run build`（`web/package.json:16` 为 `tsc -b && vite build && vite build --config vite.public.config.ts`，`prebuild` 还先跑 privacy check 和 pake build）；`:54-61` `stageHubWeb` `dependsOn(buildHubWeb)` 并通过 `variant.sources.assets?.addGeneratedSourceDirectory(...)` 接入资产合并。任务图一旦触及 `stageHubWeb`，干净 runner 会因 `tsc`/`vite` 不存在而失败。未跑 Gradle 不能确定非限定 `lint` 或 `:spacepro:test` 是否拉到该任务（**待核实**）；但确定打包 PICO APK 的 `:spacepro:assembleDebug` 不在 CI 车道。
- `scripts/ci/android-shards.py:105-116`：lint-build 车道任务为 `lint`、`:app:assembleDebug`、GUARD；test 车道按模块跑 `:<module>:test`（含 `:spacepro:test`）。`:app` 是手机 app 模块，不依赖 `:spacepro`（`android/app/build.gradle.kts:139-166`）。
- `web/e2e/spacepro-workbench.mjs`（独立 node 脚本，依赖 `playwright-core` + 本机 Chrome + `scripts/mock/mock_hub.py`，不是 Playwright `*.spec.*`）和 `scripts/test/android-spacepro-web-hub.py`（真实 Hub 夹具）不被任何 workflow、`web/package.json` scripts 或 `scripts/ci/` 引用（grep 为空）；`web-ui-e2e.yml` 只跑 `scripts/ci/web-ui-e2e.sh` 的 Playwright 套件。
- `gh pr checks` 无检查；该分支仅有三个 skipped 的 2 秒 `release-pr` 运行。

**后果：** 后续改动破坏 Vite 构建或网关/workbench 契约时，Android 车道仍可能全绿（只编译和单测 Kotlin、不 staging Web 资产），最强的端到端证据只存在于作者本机且对 head 不完整（B1）。维护者手动派发 `android-test.yml` 还可能在干净 runner 上直接撞上 `buildHubWeb` 缺 Node。

**修复：** `android-test.yml` 加 `actions/setup-node`（版本对齐 `web` engine）+ `cd web && npm ci --no-audit --no-fund`，或让 `buildHubWeb` 在 `web/dist` 预建时可跳过并声明前置；加一个车道步骤跑 `scripts/test/android-spacepro-web-hub.py`；把 `spacepro-workbench.mjs` 改成 Playwright spec 或包进 `scripts/ci` 入口，在 `web-ui-e2e.yml` 带 resolver map 运行。合并前在 exact head 手动派发 android/web 车道并把 run 链接/测试摘要贴到 PR。

---

## 三、次要问题与细节（合并去重，按文件分组）

### S1. 主工作台窗口、可见性暂停与恢复 UI（`ui/HubWorkspaceWindow.kt`、`ui/HubParityWebPane.kt`、`web/src/App.tsx`）

- **S1a 强制可见 workaround 抵消 Settings 覆盖暂停【已核实】**：`HubParityWebPane.kt:54` `getWindowVisibility() = View.VISIBLE`，`:58-75` 把 `onWindowVisibilityChanged`/`dispatchWindowVisibilityChanged`/`onVisibilityChanged`/`onVisibilityAggregated` 全部改写为 VISIBLE/true，`ensureSpatialVisible()`（`:89-93`）每次回调 `onResume()`+`resumeTimers()`。这是为绕过 PICO 宿主 DecorView 恒 INVISIBLE 导致 Chromium 0 FPS 的合法 workaround（注释 `:34-39`），但它同时让 `state.settingsOpen` 的覆盖暂停失效：Compose `update` 在 covered 时设 `View.INVISIBLE`（`HubWorkspaceWindow.kt:280-288`），回调又被强制改回 VISIBLE 并恢复 timers，Settings 打开、工作台 alpha=0（`:90`）期间 Chromium 仍渲染/合成/跑 JS，`document.visibilityState` 永不 hidden，白耗头显电量。修复：把"宿主窗口可见性"与"app 级 covered 暂停"分开——保留 DecorView workaround，但给 `SpatialVisibleWebView` 加 `setAppPaused(Boolean)`，covered 时主动 `onPause()`/`pauseTimers()` 并让真实 hidden 状态传播；暂停/恢复由 Compose `covered` 驱动专用自定义事件，不要复用合成 `pagehide`。
- **S1b 合成 `pagehide` 会取消进行中的保存【已核实】**：covered 路径调 `WebView.notifyWorkspacePause`，在页面内 `evaluateJavascript("window.dispatchEvent(new Event('pagehide'))")`（`HubWorkspaceWindow.kt:304-308`）；Web 保存桥把 `pagehide` 接到 `leave()` → `generation++` + `stop(active)`（`web/src/lib/spacepro-file-save.ts:105-112`），`stop` 调 `abort()` 并回 `cancel`（`:31-34`）；原生 `finish("cancel")` 以 `accept=false` 关闭恢复文档并回滚/保留目标快照（`WorkspaceWebDownloads.kt:158-172`、`platform/WorkspaceDownloadFile.kt`）。用户只是打开 Settings，大导出就被取消。修复：暂停信号用专用事件（如 `persona:workspace-pause`），Web 侧只暂停渲染/计时器，不触发保存取消；只有真实导航/销毁才 `leave()`。
- **S1c 原生浮动 Toolbar 与全屏 WebView 叠加、无预留 inset【代码已核实；真机遮挡待核实】**：`HubWorkspaceWindow.kt:105-162` 中 `AndroidView(Modifier.fillMaxSize())`（`:214-216`）与 PICO `Toolbar(followViewpoints = setOf(ViewPoint.Front))`（`:130`）是同一 Box 的兄弟节点，Web 自己的 `header.h-14`（56px）不为原生 pill 让位。浏览器证据不含原生 Toolbar，遮挡不可见。默认窗口约 1280×780 dp。修复：B1 真机截图确认 composer 发送键/会话底部 KeyBar 与 pill 是否重叠；若重叠，给 Web 容器加顶部/底部 inset 或把 pill 锚到 Web 头部空白角。
- **S1d 工具开关图标与语义不符【已核实】**：`HubWorkspaceWindow.kt:137-139` 用 `R.drawable.ic_spacepro_settings`（齿轮）+ content description `R.string.spacepro_workspace_tools`（"空间工具"）；同一齿轮在原生上下文窗和 Settings 中表示设置，而 popover 最后一项才是真正的连接设置按钮（`:155-157`，文案 `spacepro_settings_connection`="连接"）。注视用户会把齿轮理解为设置。修复：换独立工具/更多图标（网格/省略号/扳手），或让齿轮直接打开连接设置、弹出项只留 pop-out/语音。
- **S1e 启动/重试只有静态"连接中"文本，无进度指示；草稿恢复可阻塞首屏最多 1.5s【已核实】**：`WorkspaceGateway.Starting` 渲染 `Text(spacepro_connecting_badge)`（`HubWorkspaceWindow.kt:92-94`，zh 文案"连接中"）；`web/src/lib/spacepro-drafts.ts:19` 用 `setTimeout(() => controller.abort(), 1500)`，而 `prepareSpaceProPanel()` 在 `web/src/main.tsx:21-31` 的 `Promise.all` 中被 await，React 根渲染在其后。慢 Keystore 上冷启动首屏被草稿恢复拖住。修复：Starting 用 PICO Loading/spinner；app shell 先渲染，草稿恢复移到 mount 后（composer 本来就先读 localStorage），超时缩短或失败不阻塞。
- **S1f 恢复文案错配网络状态【已核实】**：`HubWorkspaceWindow.kt:96-101` 把 `ConnectionState.WaitingForNetwork`（头显自身无 Wi-Fi）映射到 `spacepro_workspace_offline`（zh："Hub 已离线，重新连接后即可继续。"，`values-zh/strings.xml:296`），把 `NeedsLocalNetworkPermission` 落到泛化的 `spacepro_workspace_unavailable`（"无法打开工作台。"，`:295`）。用户头显断网或缺本地网络权限时被引导去重试 Hub。修复：新增"网络不可用，请检查头显 Wi-Fi"和本地网络权限指引文案/动作。
- **S1g 页内 Retry 只 reload，撞上网关 sticky `revoked` 死循环【已核实】**：`web/src/App.tsx:268-272` gateway 未认证态的 Empty 只有一个 `onClick={() => window.location.reload()}` 的"重试"；网关 `revoked` 一旦置位（`HubWebGateway.kt:108`，拒绝在 `:154`，撤销在 `:276-278`），该实例所有请求 401；reload 不换 origin（`HubWorkspaceWindow.kt:105` key 不变）也不重建网关（`WorkspaceGateway.kt:32-33` key 不含页面 reload）。正常恢复靠原生 `ConnectionState.Revoked` → blocked → 原生 `WorkspaceRecovery` 或工具栏 reconnect  bump `retry`；在原生状态镜像到达前的竞态窗口，页内反复 Retry 都是同一 401 屏。UIUX #7 同样指出该屏文案让用户"在头显的连接设置中重新连接 Hub"却没有入口。修复：加拦截动作 URL（如 `/_spacepro/settings`，仿 `/_spacepro/window` 在 `HubWorkspaceWindow.kt:250-253` 处理）调用 `controller.openManualPairingSettings()`，把 Empty 主按钮改为打开原生连接设置，reload 降为次要；或在新文档加载且 cookie 仍有效时重置 `revoked`。

### S2. 导航守卫与返回路由（`ui/WorkspaceNavigation.kt`、`platform/LaunchActivity.kt`、`ui/RemoteScreenWindow.kt`）

- **S2a `externalLink` 漏判 `0.0.0.0` 和 `[::]`【已核实】**：`WorkspaceNavigation.kt:43-48` 只允许 HTTPS、无 userinfo，并排除 `localhost`、`*.localhost`、`::1`、`127.` 前缀；`https://0.0.0.0/...` 和 `https://[::]/...` 会通过并被 `HubWorkspaceWindow.kt:237-247` 交给系统浏览器。需要用户手势+HTTPS，影响低。修复：用 `InetAddress` 分类，拒绝 `isLoopbackAddress`/`isAnyLocalAddress` 加 `.localhost` 后缀，与 web 侧 `loopbackOnly` 共用同一谓词。
- **S2b 返回键是主工作台独占的全局单例，独立窗口没有自己的 back 路由【已核实】**：`WorkspaceNavigation.kt:74-80` `HubWorkspaceBack` 单例；只在主工作台 `HubWorkspaceWindow.kt:85-88` 绑定（且 `state.settingsOpen` 时解绑）；`RemoteScreenWindow.kt` 全文 grep 不到 `BackHandler`/`OnBackPressed`/`HubWorkspaceBack`；activity 级 `OnBackInvokedCallback`（`platform/LaunchActivity.kt:29-33`）总是先调 `SpatialAppController.handleBackNavigation()` 再调 `HubWorkspaceBack.goBack()`。所有 PICO 窗口容器共用同一 LaunchActivity。后果：detached 屏幕/Agent 窗聚焦时按 Back 可能驱动隐藏的主 WebView 历史（关菜单→`browser.goBack()`，`HubWorkspaceWindow.kt:80-83`）或退到后台。修复：每个窗口容器持有自己的 `BackHandler`/back dispatcher，activity 回调按聚焦容器路由；B1 真机逐窗验证 Back。

### S3. 网关流式中继（`remote/HubWebGateway.kt`）

- **S3a 空闲事件流的阻塞读不可取消，客户端断开后可能钉住上游调用和 IO 线程【已核实】**：代理 OkHttp client `readTimeout(0)`（`:96`）；`relayHttp` 对 `text/event-stream`/`x-ndjson`/`json-seq` 在 `withContext(Dispatchers.IO)` 里跑 `stream.read(buffer)` 死循环（`:301-317`，读在 `:308`），没有 `runInterruptible`；Ktor 因客户端断开取消协程是协作式的，不能中断阻塞 `InputStream.read`；`finally { outgoing.cancel() }`（`:320-322`）要等 read 返回才能执行，死下游要等下一个上游事件让 `write/flush` 抛错才被发现。当前兜底是 `HubWebGateway.close()` → `HubHttpClient.close()` → `dispatcher.cancelAll()`（`android/core/hub/.../HubHttpClient.kt:426-436`）关闭在途 socket，且真实 SSE 通常有 keepalive。WebSocket 中继的取消接线正确（外层 finally 取消 channel/socket，`:376-380`）。后果：页面关闭空闲流（SPA 切走、EventSource.close、reload）而 Hub 数分钟无事件/心跳时，每次断开累积一个上游订阅和一个阻塞 IO 线程，无 keepalive 的 Hub 会泄漏整个窗口生命周期。修复：`val n = runInterruptible(Dispatchers.IO) { stream.read(buffer) }`，并在 `relayHttp` 启动时注册 `call.coroutineContext[Job].invokeOnCompletion { runCatching { outgoing.cancel() } }`，让客户端断开独立取消上游；加 MockWebServer 永不发流测试断言调用被取消。

### S4. 保存/下载链路（`platform/WorkspaceWebDownloads.kt`、`web/src/lib/spacepro-file-save.ts`、`views/machines/FileBrowserPanel.tsx`、`ui/HubWorkspaceWindow.kt`）

- **S4a 保存桥交换无超时、全局单队列，一次卡死阻塞所有后续保存【已核实】**：`exchange`（`spacepro-file-save.ts:41-51`）只等 bridge reply，无超时；所有保存串在同一个 `queue` promise 链（`:28,63`）；任一 `begin/chunk/finish` 应答丢失，该交换永不 settle，队列不再前进，后续导出点击仍被捕获监听 `preventDefault()`（`:96-99`）并排在死任务后，直到页面 reload。修复：给 exchange 加空闲超时（SAF picker 打开期间的 begin 不能误杀——用"收到任意 reply/进度即重置"或宽松截止），超时以 error/cancel settle 队列。
- **S4b 原生对超限/坏消息静默丢弃，文件名没有 JS 长度上限【已核实】**：监听器只在 `message.data.length <= 65536` 时调用 `receive`（`WorkspaceWebDownloads.kt:56`），超限消息无任何回复；`receive` 中坏 JSON（`:67`）和 id 不匹配正则（`:69`）直接 `return`。chunk 按 32768 字节切（base64 约 43.7k 字符，能过门），但 `begin` 的 `name` 直接取 `anchor.download` 原值（`spacepro-file-save.ts:59,71`），无 JS 长度 cap；原生 `WorkspaceDownloadFile.displayName` 的 200 字节限制在消息通过 64k 尺寸门之后才生效（`WorkspaceWebDownloads.kt:99`）。超长文件名或未来消息形状变化会让 begin 被静默忽略 → 触发 S4a 永久卡死。修复：原生对可解析但被尺寸/形状拒绝的消息回 `{id,status:"error"}`，或把元数据移出受限字符串/提高门限；JS 把文件名截到约 200 UTF-8 字节。
- **S4c 不支持的下载 URL 被当作已处理，且 WebView 没有 DownloadListener 兜底【已核实】**：`save()` 对没有 `download` 属性的锚点返回 false（`:54`），但 `workspaceDownloadURL` 返回 null（`file:`/`data:`/跨源/外部 blob/带用户名密码）时 `return true`（`:55-56`），捕获点击因此 `preventDefault()` 却不启动桥任务、无反馈；`installSpaceProFileSave` 在 bridge 不存在/非 top/hostname 不以 `.persona.localhost` 结尾时早退（`:25`），此时连捕获监听都不装。整个 `android/spacepro/src/main` grep 不到 `setDownloadListener`/`DownloadListener`；`HubWorkspaceWindow.kt:218-299` 的 WebView 配置没有下载监听。后果：Hub 广告的绝对 HTTPS 下载、另一源链接或 bridge 不可用时，点击静默无效。修复：让 `save()` 只在真正启动桥任务时返回 true（或监听里仅在任务启动后 preventDefault），不允许的源仍阻止导航但给 toast；给 workspace WebView 加 `setDownloadListener`，把未桥接下载路由到同一 SAF 流程或显示错误 toast。
- **S4d 保存成功无反馈、大文件无进度、下载按钮无 pending 态【已核实】**：原生 `finish()` 后 `show()` 只对 `retained`/`restored`/`error` 弹长 Toast，`saved` 和 `cancel` 直接 return（`WorkspaceWebDownloads.kt:167-182`）；JS 分块有逐块 ack 但不暴露进度；机器文件下载锚点是普通 `<a>`，无 pending/成功状态（`FileBrowserPanel.tsx:1707-1717`）。头显上没有桌面下载 shelf，用户选完目的地后得不到"已保存"确认，大文件流式期间像没反应，容易重复点击产生重复保存。修复：`saved` 时弹带文件名的成功 Toast/snackbar 或在按钮上显示短暂 saved 态；分块传输给确定/不确定进度并在活跃期间禁用锚点；取消保持静默。
- **S4e `WorkspaceWebDownloads` 编排状态机没有自动化测试【已核实】**：`android/spacepro/src/test/kotlin/persona/spacepro/platform/` 只有 `WorkspaceDownloadFileTest.kt` 和 `WorkspaceFileTypesTest.kt`；TS 协议有 `spacepro-file-save.test.ts`，Kotlin 桥层无测试。该类拥有单活跃 Save、64k 门、严格 id/doc/origin 路由、SAF launcher 注册与 URI grant 校验（`hasWorkspaceGrant` `:29-36`）、单线程 worker + 主线程回调（`:139-156`）、busy 重入拒绝（`:90`）、finish 的 worker shutdown/writers 移除/toast/reply 顺序（`:158-172`）和进程级 `writers` 集合（`:191`）。修复：把协议路由/状态转移抽成框架无关类做单测，或用 Robolectric + fake `JavaScriptReplyProxy` + shadow activity result 覆盖：begin→picker→ready→chunks→finish saved；begin/picker/chunk 各阶段 cancel；oversize/坏消息；活跃时第二个 begin；file ready 前 chunk；worker IOException → error reply+toast；重复 finish；executor shutdown；grant 拒绝。

### S5. 远程屏幕窗（`ui/RemoteScreenWindow.kt`）

- **S5a 短暂 access 缺失被显示成 TLS 证书拦截，且无恢复动作【已核实】**：`RemoteScreenWindow.kt:249-257` 在 `access == null` **或** `Revoked`/`CertificateMismatch` 时统一渲染 `R.string.spacepro_remote_screen_pin_failed`（zh："无法验证已配对 hub 的 TLS 证书指纹，已拦截连接以保护凭据。"，`values-zh/strings.xml:84`），是居中裸 Text、无按钮。`access == null` 是 `hubWebAccess` 解析/重连前的正常瞬态，新网关架构下 TLS pin 在 `HubWebGateway`/`HubHttpClient` 内，此分支根本没有 pin 预检（旧 pin preflight 已在本 PR 删除）。后果：工作台重连期间打开机器屏幕，用户看到吓人的证书错误且只能关窗去主窗找齿轮。修复：拆分状态——`access == null`/Connecting 显示 spinner+"连接中"；`Revoked`/`CertificateMismatch` 复用 `WorkspaceRecovery` 给对应文案和连接设置动作；网关 Failed 的 Retry 加 `spatialHitTarget()`（即 M1）。
- **S5b detached WebView 共用强制可见 WebView 且无 back 处理**：`RemoteScreenWindow.kt:461` 附近使用 `SpatialVisibleWebView`（强制 VISIBLE 的副作用同 S1a）；该文件无 BackHandler（见 S2b）。修复随 S1a/S2b 一起。

### S6. 控制器、网关生命周期与存储（`state/SpatialAppController.kt`、`ui/WorkspaceGateway.kt`、`remote/WorkspaceDraftStore.kt`、`platform/WorkspaceDownloadFile.kt`、`state/SecureHubStore.kt`、`hooks/PicoOsHooks.kt`）

- **S6a Hub 端点故障切换会重建网关和 WebView，丢失全部前端瞬时状态【主链路已核实】**：`WorkspaceGateway.kt:32-33` 以 `access` 为 key，`HubWebAccess` 是含 `hubUrl` 的 data class（连接/路由发射点 `SpatialAppController.kt:2699-2728`，原评审引用）；LAN↔公网/TLS 候选切换改变 `hubUrl` → 新网关新随机 origin（`HubWebGateway.kt:105`）→ `HubWorkspaceWindow.kt:105` `key(gateway.origin)` 销毁 WebView 并重载 `lastPath`。草稿文本从原生恢复，但滚动位置、打开的菜单、输入中状态、已加载 lazy chunk 全部丢失（首屏 bundle 约 486KB）。修复：一个 hubId/配对一个网关，上游 base/端点就地更新，或保持 WebView 重指代理，不把浏览器 origin 绑在当前 URL 上。
- **S6b 草稿分区按"Hub+设备凭据"哈希，重新配对后旧草稿孤儿【分区机制已核实】**：`WorkspaceDraftStore.kt:116` `forFile(noBackupFilesDir/workspace-drafts, hubId, pairedCredential, key)`，目录名是 `SHA-256(hubId ‖ pairedCredential)`（`:124-152`）；替换配对/凭据轮换流程（`SpatialAppController.kt:1326-1355`，原评审引用）签发新 bearerToken → 新目录，旧分区里未发草稿不会被新网关读取，旧目录只在自己 store 内 prune。PR 保证的是"同一配对内关窗草稿存活"，不含跨重配对。修复：分区键改用稳定 `hubId`（必要时加稳定 `deviceId`）而非 bearer 秘密，或在替换配对确认时迁移/复制旧分区。
- **S6c  ephemeral origin 的 WebView 存储和原生恢复数据从不清理【已核实】**：`android/spacepro/src/main/kotlin` grep 不到 `WebStorage`/`deleteOrigin`/`deleteAllData`/`clearCache`/`removeAllCookies`；`WorkspaceGateway.kt:55-60` teardown 只过期会话 cookie。每个随机 origin 的 DOM Storage/HTTP 缓存（含与加密草稿同内容的明文 composer 文本）留在 app data 目录，app 再不可达；`workspace-drafts/<hash>` 分区在 Hub 切换/解绑后无删除路径（`SecureHubStore.clear` `SecureHubStore.kt:107`、`clearPersistedHub` `SpatialAppController.kt:3101` 只清 SharedPreferences）；`workspace-download-recovery/*.original` 明文快照（`WorkspaceDownloadFile.kt:73`）只在成功/恢复路径删除（`:55,77`）和清理 `.partial`（`:69`），没有数量/大小/TTL 修剪（对比 `WorkspaceDraftStore.prune` 的 200 文件/8MiB，`:89-100`）。`android:allowBackup="false"`、release 非 debuggable 和 app 沙箱限制了利用面（需 root、debug `run-as` 或送修镜像），评审设备还是多包共享 QA 机。修复：网关 finally 中 `WebStorage.getInstance().deleteOrigin(gateway.origin)` 并清该 WebView 缓存（加密原生 store 仍是跨 origin 持久副本，会重新水合）；`SecureHubStore.clear`/Hub 切换时删除或 prune `workspace-drafts` 与 `workspace-download-recovery`；给 `.original` 目录加同款计数/容量/年龄上限。
- **S6d 窗口容器打开失败被吞【已核实】**：见 M2 末段，`PicoOsHooks.kt:104-125` 两个 detached opener 捕获 `RuntimeException` 后仅注释（"Non-spatial Android preview environments..."），生产环境容器管理器异常也会被静默。修复：失败回传调用方并给 toast/恢复提示。

### S7. Web 桥、前端细节与文案（`web/src/lib/spacepro-file-input.ts`、`platform/WorkspaceWebMedia.kt`、`views/chat/Composer.tsx`、`lib/spacepro-drafts.ts`、`views/spacepro.css`、`res/values-zh/strings.xml`、`web/src/i18n/locales/zh-Hans/machines-files.json`）

- **S7a 文件选择器关联依赖 accept tag 的 `setTimeout(0)` 恢复时序【JS 侧已核实；原生解析与真机 picker 待核实】**：`spacepro-file-input.ts:29-38` 点击时给 `input.accept` 追加一次性 `application/x-persona-pick-<32hex>` tag，并在 `setTimeout(0)` 里恢复原 accept；原生 `WorkspaceFileTypes.from`（`platform/WorkspaceFileTypes.kt:10-22`，原评审引用）要求精确 tag 否则 `onShowFileChooser` 取消回调。jsdom 测试覆盖解析和 tagging，不覆盖 WebView 读取 accept 的事件时序；PR 自己把物理系统选择器验收列为 pending（B1）。风险：PICO WebView 若在 timer 恢复后才读 accept 或 tag 被剥离，选择器以错误 MIME 过滤打开或立即取消。修复：改用点击时专用 WebMessage/JS 接口关联输入，或 tag 保持到 chooser 结果返回；真机附件选择纳入 B1。
- **S7b 麦克风同意是两个叠加弹窗且"仅本次允许"措辞与系统授权层级不一致【已核实】**：`WorkspaceWebMedia.kt:113-129` 先弹自定义 `AlertDialog`（标题"使用头显麦克风？"，正向按钮 `spacepro_quick_chip_allow_once`="仅本次允许"，`values-zh/strings.xml:68`），确认后才启动 `RequestPermission(RECORD_AUDIO)` 运行时请求；未先判断 `RECORD_AUDIO` 是否已授予（语音 orb 路径可能已请求过）。Android 16 运行时本身有系统一次性选项，用户会看到前后两个权限提示。修复：已授权则跳过；否则先请求运行时权限，自定义对话框只作 rationale；真机验证 Web 听写拒绝路径的 zh 错误文案。
- **S7c PICO 模式下草稿每次击键一次加密原子写，无防抖【已核实 JS 侧】**：`Composer.tsx:572-577` 中 `writeWindowDraft` 为真时 `return saveDraft()` 立即保存，绕过同 effect 里的 250ms debounce；`spacepro-drafts.ts:59-72` 每次 POST，原生 `WorkspaceDraftStore` 每次 AndroidKeyStore GCM 加密+临时文件原子 rename。顺序守卫防旧写覆盖、close-flush 是有意的安全目标，但快速打字产生无界 POST/KeyStore/文件写流，低端头显上增加 I/O 并可能与关窗竞争。修复：200–400ms 合并，同时保留 `pagehide`/hidden 的立即 flush（现有 Composer 关闭安全测试应继续通过）。
- **S7d 头显焦点环覆盖不全且偏弱【已核实】**：`spacepro.css:104-107` 只对 `button, a[href], [role="menuitem"]` 设 `outline: 2px solid var(--accent); outline-offset: -2px`；`input/textarea/select/[contenteditable]`（composer、搜索、tail 选择器）依赖原有环；负 offset 在 18px 圆角卡内可能显弱或被 overflow 祖先裁剪。修复：把可编辑控件纳入规则，用 2–3px outline + 小正 offset 或 box-shadow ring。
- **S7e 中文文案一致性与工程腔【已核实】**：`values-zh/strings.xml:100` `spacepro_settings_connection`="连接"同时用作工具 popover 的连接设置入口（`HubWorkspaceWindow.kt:155-157`）和恢复按钮（`:172`），建议"连接设置"（Settings 分段 tab 用同一 key 时"连接"可接受）；产品术语大小写不统一：`:108` `spacepro_settings_pair_connect`="连接 hub"、`:96` QR 提示用"hub 机器"，新文案统一用"Hub"（如 `:296`、web `headset_reconnect`）；`web/src/i18n/locales/zh-Hans/machines-files.json:83` `saved_notice`="已通过原子写入保存。"是工程术语，文件编辑保存是本 PR 头条流程之一，建议"文件已保存，原文件已安全替换。"

### S8. 遗留 parity 导航成死路（`ui/MainCockpitWindow.kt`、`ui/SettingsPane.kt`、`ui/HubParityWebPane.kt`）

- **S8a 旧 Web 仪表盘映射残留，Demo 下点旧目的地得到"无法打开工作台"【已核实主要引用】**：旧 480 行 `HubParityWebPane` 已删除，但 `HubWebDestination` 枚举和 `hubWebDestinationTitleRes/IconRes` 映射仍在 `HubParityWebPane.kt:12-32`（该文件现在只装 `SpatialVisibleWebView` 和映射，名不副实）；`MainCockpitWindow.kt:148-149` 仍把 `activeWebDestination != null` 路由到 `MainContentSlot.WebParity`，`:227-230` 该 slot 渲染 `WorkspaceRecovery(spacepro_web_offline_title, ...)`；Demo 上下文 rail 仍列出 Inbox/Todos/Knowledge/Usage/Machines/Extensions（`:366-371,428-460`）；`SettingsPane.kt:117-124` 的 SpatialHooks 段对非 Live 模式渲染同一恢复卡（原评审引用）。新 Live 设置段已通过 `WorkspaceShortcut` 跳真实 Web `/settings`。后果：Demo/评测用户点遗留 rail 进入错误屏；维护者可能把死映射误当活 parity。修复：删除 `HubWebDestination` 列表/slot/mappers 与 `activeWebDestination` 管线，或把这些条目改指 `openWorkspaceShortcut` 的真实 Web 路由；重命名/删除 `HubParityWebPane.kt`。

### S9. PR 卫生与证据

- **S9a 评审截图曾提交到分支 `pr-assets/21938/`，违反仓库截图政策【已核实】**：提交 `caf7c7bf`（workspace/todos 四张）和 `ab2fc1f1`（file 四张）把 PNG 推进 PR 分支；head 树已由 `9475d65f`、`e8c1952` 删除（`git log -- pr-assets/21938` 可见），但 PR 正文图片 URL 仍 pin 这些 commit，对象公开可访问（本次成功下载查看）。仓库 `CLAUDE.md` 明确 "Screenshots go in the PR, never in the repository"，且 `scripts/test/test_no_committed_screenshots.py` 拦截新提交；分支历史中的对象会被所有 clone 抓取，树删除不擦除对象。当前图片经逐张查看均为合成公开演示数据（虚构机器名、工作区名、待办、教材占位人名、聚合 token 计数），无真实凭据/PII。风险是工作流常态化后某次 PR 把真实聊天标题、设备序列号、配对 QR 推进公开对象库。修复：证据改用 GitHub 原生 PR 图片上传（`user-images.githubusercontent.com`）或 PR 评论附件；合并 squash/rebase 时丢弃 `pr-assets` 提交（squash 后 main 树不含，但 PR ref 历史仍在，敏感图应视为已公开）。
- **S9b 验证叙事混用多个 SHA/包【已核实】**：PR 正文把 `fe221a8a`（已装机的旧包、17 场景浏览器检查）、`23b17a80`（#21777 的上次真机对话测试）、`1a5c210c3`/`2f1614dc`（待装冻结 APK）、head `e8c1952`（树与 `1a5c210c3` 相同）的证据放在同一 Verification 节。合并记录应在 B1 完成后替换为 head 真机证据并明确各结论对应的精确 SHA。
- **S9c 已剔除的误报**：security 评审称 todos 明暗截图标签互换，本次看图确认标签正确（见"复核方法"），不纳入修复项。

---

## 四、已核对稳健的部分（无需修改，供复审和 Codex 避免误伤）

四份评审对安全/存储核心的正面结论，本次抽查与源码一致：

- **网关鉴权边界完整**：随机 Host 精确匹配、256-bit host-only 会话 cookie（`HttpOnly; SameSite=Strict`、session-only）、常量时间比较、单 cookie 强制、Origin 精确匹配（任何带 Origin/副作用/升级请求）、`Sec-Fetch-Site: cross-site` 拒绝、方法/路径门、`/api/v1/admin/` 与 `/api/v1/auth/extension-loopback/` 硬拒、浏览器登录 bootstrap POST 路由 denylist（`HubWebGateway.kt:146-170`）；`HubWebGatewayTest` 覆盖未认证、跨 cookie、跨 Host、跨 Origin、错 pin 均到不了上游。
- **凭据隔离正确**：设备 bearer 只存在于原生 `SecureHubStore`（AndroidKeyStore）；网关向上游注入 `Authorization: Bearer ...` 并按 allowlist 转发头、剥离客户端 Cookie/Authorization 和 `token` query（`:179-191,435-437`）；Web gateway 模式删除 `Authorization` 头、拒绝本地 token 存储/配对/链接 token  intake，所有 WebSocket/EventSource/URL token 构造不带 `?token=`；本 PR 还移除了旧的把 bearer 放屏幕 URL fragment 的模式。
- **传输信任复用**：网关用与原生连接相同的 `HubHttpClient` pin/系统信任路径（`:405-425`），HTTPS 要求系统信任或指纹；`LoopbackHubSockets` 强制 `Proxy.NO_PROXY` 并拒绝非环回 peer；NSC 明文仅限环回常量与 `persona.localhost` 后缀。
- **草稿加密与分区**：`WorkspaceDraftStore` 用 AndroidKeyStore AES-256-GCM（12B IV、128-bit tag、AAD 绑定分区/文件名）、临时文件原子 rename、严格 JSON shape（`draft|quote:` + 1–1024 安全字符）、Content-Length 与实际字节双 2MiB 上限、200 文件/8MiB prune；`/__workspace/drafts` 是本地专用端点（不代理），带 `no-store`/`nosniff`。
- **下载恢复安全**：`WorkspaceDownloadFile` 原子替换、原文件 `.original` 快照、`WorkspaceOriginalRetained/Restored` 语义和崩溃后 `.partial` 清理，`WorkspaceDownloadFileTest` 覆盖恢复/accept 标签逻辑。
- **WebView/桥锁定**：两个 WebView 均 `allowFileAccess=false`、`allowContentAccess=false`、`MIXED_CONTENT_NEVER_ALLOW`、第三方 cookie 禁用；主工作台用 origin 限定的 `WebMessageListener` + 64KiB 消息门 + 每次 job 复核 `view.url`/origin；文件选择要求一次性 `application/x-persona-pick-<id>` tag 和 JS 往返证明，返回 URI 经 `hasWorkspaceGrant`（跨 provider UID + 显式 URI 授权）；麦克风只接受 `RESOURCE_AUDIO_CAPTURE` 单资源并拒绝视频/摄像头。
- **组件与隐私**：PR 未新增权限、未改 FileProvider（`exported=false` + URI grant）；新网关/草稿/桥文件无新增 `Log`/`println`，`HubWebAccess.toString()`/`RemoteScreenTarget.toString()` 保持 `<redacted>`；`scripts/privacy_check.py` 在 head 干净；新用户文案 en/zh-Hans/ja 三语齐全；PICO 启动图标复用 Persona 既有 Mascot  artwork 并与 Mac/visionOS 源尺寸对应。
- **测试体量**：`:spacepro` 168 个单测（PR 自述普通调用 167 通过、1 个需隔离 Hub 的用例 skip），网关/草稿九测、文件 17 个组件测、web bridge 协议测试和 17 场景 workbench（本地）均有实质断言；问题不在测试数量而在真机闸门、CI 接线和少数状态机缺口（S4e、M2 回调）。

---

## 五、与用户要求的差距

| 编号 | 要求（来源） | 当前状态 | 对应项 |
|---|---|---|---|
| G1 | issue #21938 明文：在头显窗口验证真实路径——启动器进入真实 Hub 工作台、打开已有会话、发消息看到回复；未配对/断连有可操作连接屏 | head APK 未装机，前台启动/文件选择器/对话自述仍待物理验收；现有证据全是桌面 Chromium 和旧 PR 真机图 | B1 |
| G2 | 任务方/仓库质量门：PR 必须附当前 head 的真机截图/视频；仓库政策要求截图进 PR 正文/评论、不进仓库 | 真机证据缺失；截图曾以 `pr-assets/` 提交分支（已从 head 删除但对象公开）；UI 自检 Large UI 框未勾 | B1、S9a、S9b |
| G3 | PICO 产品中文默认（任务背景与 owner 产品定位；新 zh 文案已备齐） | Web 语言取 localStorage/`navigator.languages`、回退 en，无 zh 确定性默认；原生语言选择不驱动 Web；ephemeral origin 丢语言/主题偏好 | M3 |
| G4 | 评审转述的 owner 要求：自动发现用户的 Mac/agents、零手动配对（agent-first 零到一体验） | APK 内只有 `127.0.0.1:18660` 探测，无 mDNS/LAN 扫描；release 下手递配对受 debuggable 门控；零点击路径依赖仓库外 kit/ADB 工具 | M5（范围需 owner 确认是否属 #21938） |
| G5 | 评审转述的 owner 要求：生产级产品，不带 demo/mock/假数据 | `:core:demo` 无条件进 release、ProGuard keep、导出 action/深链/App Function 三入口可达；普通 UI 无入口、死字符串残留 | M4（需 owner 决策剥离或补入口） |
| G6 | 项目自身空间 ergonomics 标准：眼-hand 命中目标 ≥60dp（`SpatialTokens.HitMin`） | Web 头显层地板 44px 且白名单外大量 28–46px 控件；两个新原生恢复按钮无 `spatialHitTarget()`；e2e 断言 44 | M1 |

另需注意流程差距：PR 仍是 Draft、0 review、0 CI 回执；合并前应先让 exact head 的 Android/Web CI 跑出结果（M7），并按仓库 `CLAUDE.md` 的 issue→branch→PR→验证→合并流程由 owner/执行者决定合并动作，本报告不授权任何推送或合并。

---

## 六、建议的修复顺序（给执行者 Codex）

代码仓库：`/Users/ln/Developer/Personal/persona-spacepro-integration`（PR 分支 `feat/21938-pico-web-workspace`，head `e8c1952`）。以下顺序按"先解闸门和决策、再做高确定性小修、后做健壮性和 CI"排列；标注【需决策】的点先找 owner 确认，不要自行改变产品范围。

**第 0 步：真机闸门与三个决策点（阻塞合并，可与代码修复并行）**

1. 在 `PB3110****` 上安装 head 同树 APK（`2f1614dc` 或 `e8c1952` 重建），按 B1 清单跑 zh-Hans 浅/深全路径并录屏；VPN 开/关各验证一次 B2 的解析与网关环回命中（logcat + WebView net error + 网关日志）。产出真机截图贴 PR（GitHub 原生上传）。
2. 【需决策】B2 方案：真机证明 Chromium `*.localhost` 短路可靠 → 保留后缀 + 启动解析自检；否则按 B2 修复 3 改 `127.0.0.0/8` 唯一字面量绑定与 origin（含 cookie 作用域核对、NSC 放行）。
3. 【需决策】M4 Demo：release 剥离（推荐，对齐 G5）或补可见入口并保留。
4. 【需决策】M5 自动发现是否纳入本 PR：纳入则排 mDNS/子网扫描；不纳入则在 PR/issue 写明并开跟进。

**第 1 步：高确定性、低风险的代码修复（可立即开始，各自带测试）**

5. M2：改 `HubWorkspaceWindow.kt:119-125` 回调直传 parsed key；抽 `SpatialAppController.openRemoteScreenForId` 带冷启动兜底；失败 toast；`PicoOsHooks` 失败回传（S6d）；新增回调解析表测试。
6. M1：`spacepro.css` 把 `[data-spacepro-host]` 交互目标地板提到 60px 并扩大选择器覆盖；`WorkspaceRecovery`（`HubWorkspaceWindow.kt:171-172`）和 `RemoteScreenWindow.kt:256` 加 `spatialHitTarget()`；`spacepro-workbench.mjs:40` 断言改 60。
7. M6：修 `FileBrowserPanel.tsx:1616-1626` 头部堆叠/`whitespace-nowrap`/窄断点隐藏 mode；加 ~470px 宽度测试；重拍恢复截图。
8. 小修批次：S1f 网络状态文案（新增 zh/en/ja 字符串）；S1g `/_spacepro/settings` 拦截接原生设置/重连；S2a `externalLink` 用 `InetAddress` 补 `0.0.0.0`/`::`；S2b 每窗口 BackHandler 路由；S5a 远程屏幕三态文案拆分；S7e zh 文案；S7d focus ring；S1d 工具图标。

**第 2 步：保存链路与生命周期健壮性**

9. S4：`spacepro-file-save.ts` 给 exchange 加超时与队列错误 settle、文件名 UTF-8 字节 cap、`save()` 仅在启动任务时 preventDefault 并对拒绝 URL 提示；`WorkspaceWebDownloads.kt` 对超限/坏消息回 error、提高或绕过 64k 元数据门；加 `WebView.setDownloadListener` 兜底；saved 成功 Toast/按钮态与分块进度；抽状态机并补 S4e 测试。
10. S1a/S1b：分离宿主可见性与 app covered 暂停（`setAppPaused` + `onPause/pauseTimers`），暂停改用专用事件，`pagehide` 不再取消进行中保存。
11. S3a：SSE 读改 `runInterruptible` + 协程完成时取消上游 OkHttp call；加 MockWebServer 空闲流取消测试。
12. S6c：网关 teardown 调 `WebStorage.deleteOrigin` + 清缓存；Hub 清除/切换时清理草稿分区与下载快照并给 `.original` 加配额/TTL。
13. S6b：草稿分区键改稳定 hubId/deviceId 或做凭据轮换迁移。
14. S6a：网关按 hubId 单例、上游端点就地更新，避免故障切换重建 WebView。
15. M3：语言/主题启动种子（默认 zh-Hans 或读原生 `SpatialLocale`）、原生语言切换联动 WebView、偏好纳入原生持久化。
16. M5 低成本部分：欢迎屏主"扫码配对"按钮 + Hub 侧指引文案；"Mac Hub" 泛化为"电脑上的 Hub"；ADB 注记收高级区。自动发现按第 0 步决策执行。
17. S7 杂项：麦克风权限先查授权/调整弹窗顺序；Composer PICO 草稿 200–400ms 防抖 + pagehide flush；S7a 文件选择关联改专用桥或保留 tag 到结果；S1e Starting spinner + 草稿恢复移到首屏后；S8 删除遗留 parity 导航/映射或改指真实路由。

**第 3 步：CI、证据与合并准备**

18. M7：`android-test.yml` 加 setup-node + `npm ci`；加 `android-spacepro-web-hub.py` 车道；workbench harness 接入 Playwright/CI（带 resolver map）；在 exact head 手动派发 android/web 车道并把回执贴 PR。
19. S9：PR 图片迁移到 GitHub 原生上传；合并策略丢弃 `pr-assets` 提交；更新 Verification 节为 head 真机证据与精确 SHA；勾选 Large UI 自检；补齐 PR 描述与 issue #21938 的对应说明；转 Ready 后请求 review。
20. 全量验证（在代码仓库根）：`scripts/ci/android.sh`（或等价的 `:spacepro:testDebugUnitTest :spacepro:lintDebug :spacepro:assembleDebug :spacepro:assembleRelease`）、`cd web && npm ci && npm run build && npm test` 与相关 Playwright/harness、`python3 scripts/privacy_check.py`、文档路径/章节测试；修改后按仓库约定检查 diff 并运行受影响测试；真机回归按 B1 清单 + 本报告各"真机待核实"项（S1c 遮挡、S7a picker、M1 命中）逐项验收。

**给 Codex 的边界提醒：** 只做本报告列出的修复与验证；不要在共享检出里做破坏性 git 操作或提交/推送，除非执行者被明确授权；不要为了让 CI 变绿而删除测试或放宽安全门（B2 的环回校验、M2 的解析严格性、S4 的源校验都应保留）；所有新增用户文案按仓库规则同时提供 en/zh-Hans/ja；提交信息遵循仓库 issue→PR 流程与署名要求。

---

*本报告由 correctness、uiux、security、intent 四份独立评审合并而成；合并者对 Top 主张做了 diff/源码/截图/设备抽查，标签约定见文首。原评审中的完整证据链（含网关测试用例名、CSS 选择器清单、安全控制逐项核对）在对应评审原文中保留。*
