# OpenLark PICO 端口 × 主分支 1:1 能力矩阵（PR nwverse/open-lark#4304）

> 文档性质：只读代码比对 + 本机运行态/设备态复核 + 既有 QA 证据交叉核对。未修改 `/Users/ln/open-lark` 任何文件，未在该仓构建，未对头戴做安装/启动/输入/设置类写操作；GitHub 仅用 `gh pr view/run list/run view` 只读查询。
>
> 日期：2026-12-04（CST，复核命令时间 03:55–04:05）。
> 比对对象：
> - 主分支基线：`origin/main` = `704070045025722ad14081d15aae718fdf27505d`（`fix(conversations): resolve P2P open-chat ids locally and bound group walk (#4308)`，命令 `git -C /Users/ln/open-lark log origin/main -3`）。
> - PICO 端口：分支 `feat/pico-space-pro-spatial-client`，工作树 `/Users/ln/open-lark`，HEAD = `483a1ea5a73257102145d3a06dbc7e6183f85bb8`（2026-12-04 02:57 +08，`fix(android): close workspace search before navigating back`）。
> - `git merge-base origin/main HEAD` = `704070045…`，即 PR 分支正好站在当前 main 尖上，无落后提交；`git diff origin/main...HEAD --stat` = **150 文件，+23,460/-84**，其中新增 Kotlin 文件 37 个，`android/` 目录在 `origin/main` 上文件数为 **0**（`git ls-tree -r origin/main --name-only | grep -c '^android/'` 输出 0）。
> - PR 元数据（`gh pr view 4304 --repo nwverse/open-lark`）：OPEN、非 draft、`mergeable=MERGEABLE`、`mergeStateStatus=UNSTABLE`、无 reviewDecision；最新 CI run `47179835531`（head 正是 `483a1ea`）：Style guards SUCCESS，Linux quality gates FAILURE。
>
> 脱敏口径：设备序列号写作 `PB3110****`，局域网 IP 写作 `<private-ip>`；本文不含任何 Cookie/Token/密码/真实姓名。
>
> 引用约定：`main:src/client/app.tsx:856` 表示用 `git show origin/main:src/client/app.tsx` 读到的 main 行号；`android/...:136` 等相对路径均在 `/Users/ln/open-lark` 工作树（= PR head）内，行号为本次 `grep -n`/`Read` 实测。

---

## 0. 结论速览（10 条）

1. **PICO 端口的 1:1 策略是「实时 WebView 加载主仓真实前端」，不是 fork 后端或重写客户端**：PR 对 `src/server/` 零改动（`git diff origin/main...HEAD --name-only | grep '^src/server/'` 为空），主 Web 客户端的全部产品页面由同一个 OpenLark 服务端、同一套账号权限提供；原生壳注释自述 "Full-parity live OpenLark WebView engine"（`android/spacepro/app/src/main/kotlin/com/nwverse/openlark/spacepro/ui/OpenLarkWebEngine.kt:86`）。
2. **按 32 个主客户端用户能力项计数：同构可用 21、需适配 9、缺失 1、被裁掉 1**（见 §3 总表）。「同构可用」是代码路径同构结论；真实账号在头显上的端到端复验目前不是可重复门禁。
3. 原生 Compose 壳只有 5 个一级 Tab（消息/文档知识库/日程会议/邮件待办/olk 智能体，`model/SpatialModels.kt:3-33`），且注入 CSS 默认隐藏主 Web 产品轨（`src/client/styles/spatial-mode.css:202-210`）；但命令面板内置 **16 个主分支模块直达链接**（`ui/SpatialCommandPaletteSheet.kt:59-76`，含通讯录/公司圈/工作台/设置），加上重开 Web 轨、`openlark://open?path=` 深链和页内导航，**全部主产品在头显上有可达路径**。
4. 原生 Kotlin 另有一套 901 行 API 客户端 + 1476 行状态库（Owner 状态/账号槽/飞书 QR/Focus 收件箱/线程消息/回复/文档/周日历/会议/实时 WS），但**线程读取、`sendReply`、实时 WS 在当前 head 没有任何生产 UI 调用方**（全树 grep 仅测试引用 `OpenLarkApiClientTest.kt:95`）；实际收发仍 100% 走 WebView。原生数据 API 目前只驱动命令面板 3 个简报指令（`state/SpatialWorkspaceStore.kt:1043-1131`）。
5. **真实认证四条路径代码齐备**：Owner 密码+TOTP 原生表单（`ui/OpenLarkAuthSheet.kt:348-389`）、桌面 PKCE（`network/PkceBrowserLoginManager.kt:26-29,107-108` + `openlark://auth` 回调）、飞书扫码（`OpenLarkAuthSheet.kt:240-282`）、ADB Cookie 静默交接（`scripts/spacepro-provision-local.sh:49-56,250-359`，支持 `--cookie-stdin/--cookie-fd/--cookie-env/--debug-login-token-file`）。Cookie 经 AndroidKeyStore AES-256-GCM 加密（`network/SecureOpenLarkStore.kt:76-121`）并同步 WebView CookieManager（`network/OpenLarkCookieBridge.kt:161-229`），暂存文件读后零填充删除（`state/SpatialWorkspaceStore.kt:479-493`）。
6. **认证验证状态是头号缺口**：脚本 8 个测试与全部新增 TS/Kotlin 测试在 CI 全绿（run 47179835531 日志实测），Kotlin 44 个 `@Test` 全在本机/QA 记录中通过；但真实 Owner 会话上设备只有 2026-12-03 一次手动验收（旧包 `2b935378…`），最终 head 包 `f77b4b20…`（与 `/Users/ln/Downloads/PICO-XR-QA-2026-12-04/OpenLark/Daily/OpenLark-search-final.apk` SHA-256 逐字节一致，`OpenLark/Daily/verification.json`）在设备上状态为 "queued, last hardware-confirmed APK 2b935378"；同日深度 QA 全部用**合成夹具 + 隔离回环 + 桌面 Chromium/Ego Lite**，12,571 个请求中 send/forward/upload 为 0（`/Users/ln/Downloads/PICO-XR-QA-2026-12-04/产品评审/OpenLark日用.md`「数据与验收边界」）。
7. **当前本机运行态是主线版本，不是 PR 代码**：:3333/:8081 由 PID 38514（cwd `/Users/ln/Developer/open-lark`，`lsof -p 38514` 实测）提供，`GET /api/version` 返回构建 `2026-12-02T01:06:45.353Z`（对应 main `079e93d4` 线），`GET /api/owner-auth/status` 返回 `{"authenticated":false,"configured":true,"enabled":true,"mode":"password"}`；本会话挂载的 23 个 `mcp__open-lark__*` 工具无 `spatial_*`；全局 `olk`（0.3.0，wrapper 指向 `~/.local/libexec/open-lark/fleet-client`）执行 `olk spatial` 返回 `Unknown command "spatial"`，而 PR 产物 `node /Users/ln/open-lark/plugins/open-lark/server/olk.mjs spatial --help` 正常列出 7 个子命令、`spatial status --json` 因无隧道返回 `fetch failed`。
8. **当前 ADB 隧道未按 PR 文档接线**：`adb forward --list` 只有 `127.0.0.1:15555 tcp:24998 tcp:9498`（其他项目），USB 序列号 `PB3110****` 的 `adb reverse --list` 只有 `tcp:9499 tcp:24997`；没有 3333/8081/9488 reverse，也没有 13399→3399 forward，主机 :13399 无监听。设备已装 `com.nwverse.openlark.spacepro` 0.1.0(1)，`lastUpdateTime=2026-12-04 03:47:09`（`dumpsys package` 只读实测）。
9. **门禁与工程化缺口**：PR head CI 红的 20 个 Vitest 失败 + 2 个浏览器失败全部落在 PR 未触碰的主线测试/语言包（PR 改动 i18n 文件数为 0，失败文件清单与 `git diff --name-only` 交集为空；CI 日志中 PR 新增 8 个测试文件共 71 个用例全 ✓）；Android 工程无任何 CI（`.github/workflows/` 5 个 workflow 均不含 `spacepro`/`android`/`gradle`，grep 退出码 1）；版本号漂移（`app/build.gradle.kts:20` versionName=0.1.0，`OpenLarkApiClient.kt:601` 与 `vibelab.yaml:31` 为 0.2.0）；根 README 与 docs 索引无 PICO 条目（`grep -ci pico README.md` = 0）。
10. **安全/体验硬伤**：头显 :3399 总线严格绑回环（`SpatialEffectsBusServer.kt:136-138`）但**无任何鉴权令牌**，且对 loopback Origin 反射 CORS（`:543-545`），头显上任何持 INTERNET 权限的应用或宿主机任意进程都可 POST `/command`；`network_security_config.xml` 明文仅放行 127.0.0.1/localhost，AuthSheet 却接受任意 `http://` 主机（`ConnectionConfigParser.kt:26-48`），家庭 LAN 明文地址会被系统阻止；APK 无 `DownloadListener`（全文件 grep 为空），网页附件「下载」落盘无原生处理；APK 无任何 `NotificationManager` 代码，Android 系统通知/Web Push 在 WebView 内不成立。

---

## 1. 比对方法与判定口径

### 1.1 主分支客户端能力面怎么取的

- 产品导航全集：`main:src/client/features/messenger/product-rail.tsx:155-175` 的 `products` 数组（messenger/calendar/knowledge/meetings/docs/bitable/contacts/groups/email/tasks/workplace/moments/teams/topics/favorites/okr/aiWorkspace），导航 key 映射在 `main:src/client/features/messenger/product-rail-model.ts:9-23`（bitable/calendar/contacts/docs/email/knowledge/meetings/messenger/moments/tasks/workplace/favorites/okr）。
- 路由判定：`main:src/client/app.tsx:851-897` 的路径正则（workplace/bitable/documents/calendar/tasks/meetings|minutes/contacts/groups/ai-knowledge/mail/moments/teams/topic-groups），审批/工资条走 `isApprovalPath/isPayslipPath`（`main:src/client/app.tsx:1085-1093`）。
- 页面目录：`main:src/client/pages/` 下 29 个页面入口（messenger 为懒加载页，见 `main:src/client/lazy-page-loaders.ts`）。
- 服务端路由：`main:src/server/routes/` 共 **256 个路由模块**（`ls | wc -l` 实测），每个产品域都有对应 API（mail-* 约 20 个、calendar-* 约 20 个、approval-* 约 10 个、task-* 约 10 个、document/docx/wiki/drive/base-* 数十个）。
- 官方能力自述：`main:README.md:13-18`「能力」段（会话/群组/thread/搜索/实时消息/媒体、文档/Wiki/表格/多维表格/云盘/邮箱/日历/会议妙记/任务/OKR/审批/公司圈/工作台、OLK 加密消息、PostgreSQL+GIN 全文搜索）。
- 桌面外壳：`desktop/package.json:2-4`（`open-lark-desktop` 0.5.1，Electron 44.10.2），`desktop/src/main/` 含托盘/角标/闪烁（`badge.ts`、`attention.ts`）、原生多浏览器窗口（`browser-window.ts:268` `installBrowserWindows`）、呼叫铃声窗（`call-ring.ts:76`）等。

### 1.2 四档判定定义

| 标记 | 含义 |
| --- | --- |
| **同构可用** | PICO 端通过 PR 未修改的主仓 Web 前端 + 同一服务端 API 到达该能力，代码路径与桌面/Web 主客户端一致；差异只在外壳样式/输入设备。**不代表已在头显真机用真实账号验收**（验证维度另列）。 |
| **需适配** | 能力在头显上可达，但依赖 PR 新增的桥接、平台权限、外部守护进程或专门交互；桥接代码/测试已存在但真机闭环或边缘模式未验证，或导航入口被合并需要用户适应。 |
| **缺失** | 主客户端有该能力，当前 PICO 代码与 Android WebView 平台下没有可达路径或等价实现。 |
| **被裁掉** | Electron 桌面外壳或特定分发形态专属能力，PR 未迁移到 APK/WebSpatial，且头显形态无对应物（部分有 Web 等价）。 |

验证状态单独标注：**[CI 绿]**（PR 新增测试在 run 47179835531 通过）、**[单测]**（Kotlin 44 测试/脚本 8 测试）、**[合成 QA]**（2026-12-04 隔离夹具+Chromium 回归）、**[真机一次]**（2026-12-03 旧包真实 Owner 会话手动验收）、**[未验证]**。

---

## 2. 端口架构：能力如何到达头显

### 2.1 三条运行路径

| 路径 | 载体 | 加载内容 | 证据 |
| --- | --- | --- | --- |
| A. 原生空间 APK（主交付） | `android/spacepro/` 独立 Gradle 工程，applicationId `com.nwverse.openlark.spacepro`，versionName 0.1.0(1)，compileSdk/targetSdk 35、minSdk 32、arm64-v8a、`useLegacyPackaging=false`（16KB 对齐） | Compose + PICO Spatial SDK BOM 6.3.4 承载一个（主窗 1280×780dp）+ 一个撕窗（760×720dp，共享 CookieManager）WebView，URL 默认 `http://127.0.0.1:3333` 并追加 `?spatial=1` | `android/spacepro/app/build.gradle.kts:13-20,58-60`；`model/SpatialModels.kt:118-121`；`ui/OpenLarkWebEngine.kt:591`；`AndroidManifest.xml:32-88` |
| B. WebSpatial 2.0 零 APK | 主仓 Web 前端新增 `@webspatial/core-sdk`/`@webspatial/react-sdk` 2.0.0（`package.json` diff 新增两行），三份 `app.webmanifest`（各 +103 行）声明 `baseplate_visibility=hidden` 等 | PICO OS 6 SpaceWebAppRuntime/空间浏览器打开同一工作台；UA/全局变量自动激活，也可 `/?spatial=1` 手动开、`?spatial=0` 关 | `src/client/features/spatial/spatial-signal.ts:4-21,67-80`；`spatial-boot.ts:14-33`；`docs/pico-space-pro.md:274-290` |
| C. 原生 Kotlin 子集 + Agent 总线 | OkHttp + Compose 原生面板/简报/总线 | 仅认证账号、连接探测、3 个快捷简报、空间叠层总线、语音采集、字幕客户端 | `network/OpenLarkApiClient.kt:76-440`；`state/SpatialWorkspaceStore.kt:1024-1143`；`agent/SpatialEffectsBusServer.kt`（682 行） |

关键事实：路径 A/B 加载的都是**服务端当前部署的真实前端**。APK 还把 PR 树的 `src/client/styles/spatial-mode.css`（304 行）作为 assets 打包（`android/spacepro/app/build.gradle.kts:9-10` 的 `assets.srcDir(rootProject.file("../../src/client/styles"))`），每次 `onPageStarted/onPageFinished` 把样式文本和注入脚本注入同源页面（`OpenLarkWebEngine.kt:148-149,420-438`；`ui/SpatialWebCss.kt:63-185`），所以**即使连接的是不带 spatial 代码的旧主线服务器（本机 :3333 正是 079e93d4 主线构建），头显仍获得空间样式、路由钩子、语音插入和搜索桥**；但 React 版空间 HUD、`/spatial-demo` 页只存在于 PR 构建的前端中。

### 2.2 导航可达性：5 Tab + 16 模块命令面板 + 可重开的 Web 轨

- 原生 5 Tab 与路由映射：`model/SpatialModels.kt:3-33`——Messenger→`/messenger`；DocsWiki→`/documents`（子路由 `/documents/wiki`、`/bitable`）；CalendarMeetings→`/calendar`（子路由 `/meetings`、`/minutes`）；MailTasks→`/mail`（子路由 `/tasks`、`/okr`、`/approval`）；OlkAgent→`/ai-workspace`。`fromPath` 高亮归属见 `SpatialModels.kt:36-54`。
- 左侧 TabBar 渲染：`ui/OpenLarkMainWorkspace.kt:347-405`（图标+中文文案，字符串在 `res/values/strings.xml:11-15`，默认即简体中文，另有 `values-zh-rCN/`、`values-en/`）。
- 命令面板 16 个模块链接：`ui/SpatialCommandPaletteSheet.kt:59-76`，覆盖 `/messenger /documents /documents/wiki /bitable /calendar /meetings /minutes /mail /tasks /okr /approval /contacts /moments /workplace /ai-workspace /settings`；面板另有 4 个 2×2 大磁贴：收件箱摘要、全局搜索、会议简报、上下文采集（`SpatialCommandPaletteSheet.kt:157-207`）。
- Web 产品轨默认隐藏、可切回：`src/client/styles/spatial-mode.css:202-210`（`html[data-spacepro-shell="1"]:not([data-spacepro-rail="open"]) .global-nav { display:none !important }`，注释明写 "Native ornaments provide navigation in the headset. Keep the web rail available via Shortcuts."）；原生侧通过 `buildSetRailOpenScript` 切换 `data-spacepro-rail`（`ui/SpatialWebCss.kt:197-199`；调用点 `OpenLarkWebEngine.kt:197-199`）。撕窗模式进一步隐藏轨/会话栏（`spatial-mode.css:282-292`）。
- 深链导航：`openlark://open?path=/mail&account=1&detach=1` 由 `SpatialWorkspaceStore.handleOpenDeepLink` 处理，且只允许跳当前配置同源或站内相对路径（`state/SpatialWorkspaceStore.kt:267-320`）；Manifest 注册 `openlark://auth|pair|open` 及裸 `openlark` scheme（`AndroidManifest.xml:50-64`）。宿主机 Agent 的 `spatial.navigate` 指令也走同一通道（`SpatialEffectsBusServer.kt` 命令分发；文档 `docs/pico-space-pro.md:126`）。

结论：**主客户端的任何路由在头显上都有至少一条可达路径**；差异是默认一级导航只暴露 5 个分组，通讯录/公司圈/工作台/收藏/团队/话题/工资条/设置等需要命令面板、Web 轨或深链。

### 2.3 原生 API 子集的真实接线（纠偏：不要把 901 行客户端当成第二套客户端）

- `OpenLarkApiClient` 实现的端点：Owner 状态/登录/ PKCE 兑换/调试登录/登出（`:76-186`）、账号列表/激活/当前身份（`:186-244`）、飞书尝试/二维码/取消（`:245-328`）、连接能力探测（`:329-353`）、`GET /api/inbox?limit=25&mentions=25&messages=3`（失败回退 `/conversations?scope=inbox`，`:355-370`）、线程消息（`:372-384`）、`POST /conversations/:id/messages` 回复（`:386-401`）、文档搜索（`:403-415`）、周日历（`:417-426`）、会议列表（`:428-437`）、实时事件 WS（`:439-480`）。
- 全 `app/src/main` 调用方 grep：`fetchFocusInbox/fetchMeetings/fetchCalendarWeek/fetchDocs` 仅被 `runQuickCommand` 三个简报使用（`SpatialWorkspaceStore.kt:1044,1082-1083,1115-1116`）；`fetchThreadMessages/sendReply/openEventsStream` 在主源码中**无调用方**，仅出现在单测 `app/src/test/kotlin/.../OpenLarkApiClientTest.kt:95`。
- 因此用户看到的消息列表、会话、编辑器、文档、日历、邮件等**全部是 WebView 里的主前端**；原生层不提供独立的消息/文档/日历列表页。这与 PR 文档「实时 WebView 加载主仓真实前端实现能力 1:1」（`docs/pico-space-pro.md:3,56`）一致，但审计时不应把 Kotlin API 覆盖度误记为用户可见功能覆盖度。

---

## 3. 逐能力矩阵（任务指定类别 + 主客户端其余产品）

总表状态为该能力在 PICO 端口的主判定；「验证」列给出当前最强证据等级。所有「同构可用」的真机真实账号复验统一见 §4.5、§7 P0-1 与 §8。

| # | 能力域 | 主分支实现与证据 | PICO 判定 | PICO 侧证据 | 当前验证等级 |
| --- | --- | --- | --- | --- | --- |
| 1 | 消息：单聊/群聊、thread、历史、reaction、贴纸、富文本/图片/文件/音视频收发、草稿、已读、Frontier 实时 | `main:README.md:16`；`main:src/client/app.tsx` messenger 壳与 `RealtimePushRefresh`（约 `:1041`）；路由模块 `src/server/routes/message-*.ts`、`event-stream.ts`、`media-stream-api.ts` | **同构可用** | WebView 加载 `/messenger`（`SpatialModels.kt:8-12`）；CookieManager 双向同步（`OpenLarkWebEngine.kt:439-440`、`OpenLarkCookieBridge.kt`）；实时 SSE/WS 由主前端在 WebView 内运行；草稿键/会话保持有同日 QA 记录（`OpenLark日用.md` 普通用户路径表第 1 行） | [合成 QA] 搜索/草稿回归；[真机一次] 旧包冷启消息工作台+受保护接口 200（Digest §2.8 引 12-03 验收）；最终包真实收发 [未验证] |
| 2 | 会话/群组：建群、群设置/成员/管理、归档、群公告、群直播、入群邀请 | `main:src/client/pages/groups/`、`features/groups/`、`features/topic-groups/`；路由 `group-*.ts`、`chat-archive-api.ts`、`group-manage-api.ts` | **同构可用** | 同 #1 WebView 路径；`/groups`、`/topic-groups` 可经 Web 轨/深链到达（路由正则 `main:src/client/app.tsx:872,897`）；原生无独立群管理 UI（符合架构） | [CI 绿] 主仓群相关测试随主线；头显交互 [未验证] |
| 3 | 全局搜索：消息/文档/人、聊天搜索面板、搜索历史、AI 搜索、Ctrl+K | `main:src/client/features/messenger/app-search-request.ts`；`main:src/client/app.tsx` `onOpenSearch={openSearchAll}`（`:1022`）；`test/client/chat-search-pane.test.tsx`；路由 `search-*.ts`、`search-ai-api.ts`；GIN 全文 `main:README.md:17` | **需适配** | 命令面板「全局搜索」磁贴 → `OpenLarkWebEngine.runSearchAction`（`OpenLarkWebEngine.kt:154-168`）注入 `res/raw/openlark_workspace_search.js`（53 行）：聚焦真实 `[data-ui="search.dialog"]` 输入、点击 `[data-ui="shell.global-nav.search"]`、兜底派发 Ctrl+K；`action="back"` 先关搜索并保留目录上下文（最新两提交 `163909042`、`483a1ea5a`）；TS 测试 `test/client/spatial-workspace-search.test.ts` 6 例 [CI 绿]；同日隔离浏览器 68 项 Web 定向回归 + 1280×780/390×700 两尺寸返回用例 [合成 QA]（`OpenLark日用.md` 搜索行、`verification.json` `webFocusedTests:68`） | 桥接自动化充分；**头显凝视/手柄焦点与真实搜索结果 [未验证]** |
| 4 | 文档：文档/Wiki/电子表格/多维表格 Base/云盘/白板、评论、协同 presence、权限、附件、AI 摘要 | `main:src/client/pages/documents/`、`bitable/`；`main:src/client/app.tsx:1095-1110`（WikiPage/BitableHome）；路由 `docs-*.ts`、`docx-*.ts`、`wiki-*.ts`、`drive-*.ts`、`base-*.ts` 数十个 | **同构可用** | 一级 Tab「文档知识库」→ `/documents`，子路由含 wiki/bitable/drive（`SpatialModels.kt:13-17,39-42`）；命令面板有 wiki/bitable 直达（`SpatialCommandPaletteSheet.kt:62-63`）；空间 CSS 把文档页按钮/输入热区放大到 ≥60px（`src/client/styles/spatial-mode.css:260-269`）；文档卡可在聊天区打开是基线 #4303 行为（`origin/main` log `05c58660b`） | [CI 绿] PR 测试不覆盖文档本体；CI 浏览器用例 `docx-sheet-inline-browser` 2 失败为**主线存量波动**（run 47179835531 Browser tests 1 failed file/2 tests；PR 未改该测试）；头显内协同/内嵌表格性能 [未验证] |
| 5 | 日历：日程 CRUD、参会人、提醒、复制、分享链接、加入会议、设置、附件 | `main:src/client/pages/calendar/`；`main:src/client/app.tsx:860`；路由 `calendar-*.ts` 约 20 个 | **同构可用** | 一级 Tab「日程会议」→ `/calendar`（`SpatialModels.kt:18-22`）；原生 `fetchCalendarWeek` 仅用于「会议简报」磁贴生成全息卡（`SpatialWorkspaceStore.kt:1081-1110`），日历交互本身在 WebView | [单测] `OpenLarkApiClientTest` 覆盖解析；真实日历数据头显 [未验证] |
| 6 | 任务：列表/自定义字段/甘特/附件/分享/活动 | `main:src/client/pages/tasks/`；`main:src/client/app.tsx:861`；路由 `task-*.ts`、`z-tasks-api.ts` | **同构可用（入口合并）** | 无独立 Tab，归入「邮件待办」Tab 子路由 `/tasks`（`SpatialModels.kt:23-27`）；命令面板 `/tasks` 直达（`SpatialCommandPaletteSheet.kt:68`）；WebView 全量 | 代码同构；导航层级变化需真机易用性验证 |
| 7 | 邮件：多邮箱、收件箱/标签、撰写/模板、附件、AI、撤回/删除、EML 导出、发信状态、陌生人 | `main:src/client/pages/mail/`；`main:src/client/app.tsx:885-889`；路由 `mail-*.ts` 约 20 个（compose/actions/content/templates/recall-delete/eml-export 等） | **同构可用** | 一级 Tab「邮件待办」→ `/mail`（`SpatialModels.kt:23-25`）；WebSpatial HUD 有独立 Mail 按钮（`src/client/features/spatial/spatial-workspace-hud.tsx:44`，仅 PR 构建前端）；原生无邮件 API 调用 | 代码同构；头显撰写/附件 [未验证] |
| 8 | 会议与妙记：会议列表、发起/加入（会议号/链接）、会议室、录制、参会人、转写、妙记全文、会议设置 | `main:src/client/pages/meetings/`、`minutes/`；`main:src/client/app.tsx:862-884`（`/minutes` 是 meetings 页的 tab）；路由 `meeting-*.ts`、`minutes-api.ts`、`vc-*.ts`；会议说明 `main:README.md:90-92` | **需适配** | Tab 子路由含 `/meetings`、`/minutes`（`SpatialModels.kt:21`）；WebView 对同源 `PermissionRequest` 直接授予全部资源（摄像头/麦克风，`OpenLarkWebEngine.kt:351-359`），为 WebRTC 入会提供权限路径；会议路由显示 EchoGuard 胶囊（`spatial-workspace-hud.tsx:73-94`）；原生 AudioRecord+硬件 AEC 采集（`audio/VoiceDictationController.kt:112-156,173-175`）与可选 HoloVoice 字幕 WS 客户端连 `127.0.0.1:9488/ws/captions`（`network/HoloVoiceCaptionsClient.kt:38,193`；主机 HoloVoice 守护当前在 `*:9488` 监听，PID 78037，`lsof` 实测） | 权限桥代码在；**WebView 内真实入会、摄像头、PICO 音频路由、妙记播放/转写、HoloVoice 联调均 [未验证]**；Digest 记录 12-03 曾用真实会议号在 Chrome 验收链路，但非头显 WebView |
| 9 | 通讯录/组织架构：部门树、联系人详情、外部联系人、联系人设置、分享名片 | `main:src/client/pages/contacts/`；`main:src/client/app.tsx:866-870`；路由 `contacts-*.ts`、`people-settings-api.ts`、`user-group-picker-api.ts` | **同构可用（默认导航无入口）** | 5 Tab 不含通讯录；命令面板 `/contacts`（`SpatialCommandPaletteSheet.kt:71`）、Web 轨打开后产品轨有 contacts（`product-rail.tsx:161`）、深链 `/contacts/<部门id>` 均可；WebView 全量 | 可达性有代码证据；头显导航发现性 [未验证] |
| 10 | 审批：待办/已办、发起、流程详情、评论、流程图、审批设置、发起页 | `main:src/client/pages/approval/`；`main:src/client/app.tsx:1085-1091`（四个 ApprovalRoute）；路由 `approval-*.ts`、`j4-approval-misc-api.ts` | **同构可用（入口合并）** | `/approval` 在 MailTasks 子路由（`SpatialModels.kt:26`）与命令面板（`SpatialCommandPaletteSheet.kt:70`）；审批操作在 WebView 内由主前端完成 | 注意区分：PR 的 `spatial.approval_gate`（`docs/pico-space-pro.md:125`）是 **Agent 外发写操作的物理同意门禁**，不是飞书审批产品；二者无代码耦合 |
| 11 | 通知（前台）：通知栈、应用内横幅、消息播报/语音、未读徽标、@我、关键词提醒、通知偏好 | `main:src/client/features/notifications/`（20+ 模块：notification-stack、in-app-banner、message-announcer、unread-badge、keyword-alert-settings 等）；挂载点 `main:src/client/app.tsx:1031-1060`（DesktopNotificationsEntry/MessageAnnouncer/NotificationStack/InAppBanner） | **同构可用（前台站内）** | `SpatialWorkspaceHost` 挂在同一个 `WorkspaceShell` 内（PR 对 `src/client/app.tsx` 的 diff，在 `PermissionRationaleHost` 后追加），上述通知组件随主前端在 WebView 运行；实时刷新 `RealtimePushRefresh` 同在壳内 | 合成 QA 覆盖通知样式回归（提交 `1a143f3b` "preserve the first notification if its stylesheet is unavailable"）；头显前台通知 [未验证] |
| 12 | 系统级/后台推送通知（锁屏、后台、Web Push） | `main:src/server/routes/web-push-api.ts`、`msg-notify-api.ts`；`main:README.md:64`（后台推送需 HTTPS 或本机地址、iPhone 需主屏幕 PWA）；`features/notifications/desktop-notifications.tsx`（Electron） | **缺失** | APK 主源码 grep `NotificationManager/NotificationChannel/notify(` **无任何命中**；未实现 Android 通知桥；Android System WebView 不支持 Web Push/Push API，`Notification` 权限也无原生桥接；头显后台时站内 SSE/WS 随 WebView 生命周期可能被挂起 | 这是相对主 Web/PWA/桌面客户端唯一明确的用户能力缺口；缓解路径：原生通知桥（接主服务 `/api/events` 或 FCM/厂商通道）或引导 WebSpatial PWA |
| 13 | 设置：账号与安全/Owner 认证、通知、收件箱偏好、导航排序、语言（14+）、主题/字体/字号、屏幕锁、缓存/存储、备份导出、服务器更新、Agent/CLI 指南、桌面下载、关于 | `main:src/client/pages/settings/`（`[section].tsx`、`index.tsx`）；`main:src/client/features/settings/` 40+ 模块；路由 `user-settings-api.ts`、`privacy-settings-api.ts`、`settings-about-api.ts`、`backup-export-api.ts` 等 | **同构可用** | 命令面板 `/settings`（文案「设置与端到端加密」，`SpatialCommandPaletteSheet.kt:75` + `res/values/strings.xml:87`）；WebView 内全量设置页可用，包括语言切换与 Owner 认证五模式设置；原生 AuthSheet 只承担主机/账号槽/登录（见 §4.2） | 设置页在空间窗内的表单/滚动/文件下载 [未验证] |
| 14 | 认证：飞书官方扫码 / HTTP Passport / Conditional Access 设备 applink | `main:README.md:15,38`；`main:src/server/routes/api.ts`（挂载 `/api/auth/attempts`）；`src/server/routes/web-app-login.ts`、`desktop-lark-session.ts` | **同构可用（扫码）/ 需适配（CA applink）** | 原生 AuthSheet 内置飞书 QR：`POST /api/auth/attempts` + 轮询 `/api/auth/attempts/:id/qr`，账号槽 1..5（`OpenLarkApiClient.kt:245-327`；UI `OpenLarkAuthSheet.kt:240-330`）[单测 `OpenLarkAuthAndCookieBridgeTest.kt`]；WebView 登录页本身也保留主分支官方登录；CA applink 依赖官方飞书客户端，PR 对非 http(s) scheme 走系统外部 Intent（`OpenLarkWebEngine.kt:401-407`），头显是否装官方飞书/能否完成设备策略 [未验证] | 飞书 QR 原生桥 [单测]；真机扫码与 CA applink [未验证] |
| 15 | 认证：Owner 五模式（仅密码/用户名+密码/仅 TOTP/密码+TOTP/Passkey） | `docs/owner-auth.md:5-9`（Argon2id、TOTP、Passkey/WebAuthn、会话 30 天）；`docs/owner-auth.md:25-27`（公开路由与限流） | **需适配** | 原生表单有密码框 + TOTP 框，提交 `onSubmitOwnerPassword(password, totp?)`（`OpenLarkAuthSheet.kt:363-388`；提交实现 `OpenLarkApiClient.kt:88-113` `POST /api/owner-auth/login`）；默认 Tab 选择只对 `mode=="password"` 自动落 Owner 页（`OpenLarkAuthSheet.kt:87-92`），TOTP-only 模式仍可手填 TOTP（密码可空，按钮条件允许仅 TOTP，`:372-373`）；**原生无 Passkey/WebAuthn 入口**，Passkey 只能走 WebView 内真实登录页，而 Android WebView 的 WebAuthn/安全上下文行为未验证（且 LAN HTTP 非安全上下文，`main:README.md:98-100` 明确 Passkey 需 HTTPS/localhost） | 密码/TOTP 表单与 API [单测]；Passkey 真机 [未验证] |
| 16 | 认证：桌面 PKCE 浏览器登录 / desktop-reauth | `docs/owner-auth.md:9`（桌面用系统浏览器开 `/desktop-login`、`/desktop-reauth`，服务端 302 认可来源）；`src/server/routes/web-app-login.ts`；主客户端 `src/client/features/desktop/login-window-handoff.ts` | **需适配** | 头显原生 PKCE 管理器：生成 32 字节 state + S256 challenge，打开 `<origin>/desktop-login?state=&challenge=`（`PkceBrowserLoginManager.kt:47-63`），解析 `openlark://auth?code=&state=`（43 字符正则、常量时间 state 比较，`:83-88,122-133`），回调经 LaunchActivity→Store→`POST /api/owner-auth/desktop/exchange`（`SpatialWorkspaceStore.kt:322-364`；`OpenLarkApiClient.kt:114-149`）；Manifest 注册回调 scheme（`AndroidManifest.xml:50-57`） | [单测] 管理器/桥测试；**头显系统浏览器完成登录并回跳 APK 的真机链路 [未验证]**；PICO 浏览器对自定义 scheme 回跳的处理是风险点 |
| 17 | 认证：本机 Owner 会话交接（Cookie / debug token） | `docs/owner-auth.md:53-55`（`OPEN_LARK_DEBUG_LOGIN_TOKEN_FILE` + `POST /api/owner-auth/debug-login`，仅回环） | **需适配（机制完备，真实 E2E 未重复）** | 见 §4.3 全链路；脚本 8 测试 [CI 绿]；Android 侧加密落盘+即焚 [单测]；2026-12-03 旧包一次真实手动验收 [真机一次]；最终 head 包未做真实交接 [未验证] | 脚本/加密 [CI 绿+单测]；旧包 [真机一次]；最终包真实 E2E [未验证] |
| 18 | 访客只读模式（`/guest`、guest key、只读守卫） | `main:src/client/pages/guest.tsx`；`main:src/client/features/auth/guest-mode.ts`；`main:src/client/pages/index.tsx` 安装 `installGuestReadOnlyGuard` | **同构可用** | WebView 加载同一前端即继承访客模式；PR 仅在 demo 位置跳过早期登录读/预取（`src/client/features/auth/sign-in-reads.ts:73`、`src/client/startup-prefetch.ts:75`），不影响 guest；空间总线对未认证/只读账号的审批请求直接返回 `dismissed`（`docs/pico-space-pro.md:254`；`SpatialEffectsBusServer`/Store 门禁逻辑） | 头显 guest 流程 [未验证] |
| 19 | OLK 端到端加密消息与托管密钥库（独立口令/恢复码/自动解锁） | `main:README.md:94-96,131-133`；`docs/olk-vault.md`；路由 `olk-vault-api.ts`、`olk-encrypted-chats-api.ts`；`features/olk/olk-vault-gate.tsx` | **同构可用** | 密钥库门是 Web 页面，在 WebView 内运行；PR 对 `olk-vault-gate.tsx` 仅把 Toaster 换成新 `toaster-entry`（1 行 import 改动，diff 实测）；原生壳不接触 OLK 口令（与 Owner 凭据分离，符合 `docs/owner-auth.md:51`） | 头显内输入 12+ 字符口令、解锁、加密聊天 [未验证] |
| 20 | OKR | `main:src/client/pages/okr/`；`main:src/client/features/okr/okr-page.tsx`；导航 app id `6702427596531564804`（`product-rail-model.ts:18`）；路由 `okr-api.ts` | **同构可用（入口合并）** | MailTasks 子路由含 `/okr`（`SpatialModels.kt:26`）；命令面板 `/okr`（`SpatialCommandPaletteSheet.kt:69`） | 代码同构 |
| 21 | 公司圈 Moments（动态、话题、点赞、发布） | `main:src/client/pages/moments/`；`main:src/client/app.tsx:891`；路由 `m-moments-api.ts`、`moments-write-api.ts`、`z-ai-moments-api.ts` | **同构可用** | 命令面板 `/moments`（`SpatialCommandPaletteSheet.kt:72`）；无 Tab；WebView 全量（含写操作，受账号权限与物理审批策略约束） | 头显浏览/发布 [未验证] |
| 22 | 工作台/应用中心（含第三方/自建应用页、`/workplace/:appId`） | `main:src/client/pages/workplace/`；`main:src/client/app.tsx:851-854,1094-1100`；路由 `workplace-*.ts`、`quick-apps-api.ts` | **同构可用** | 命令面板 `/workplace`（`SpatialCommandPaletteSheet.kt:73`）；插件页 `PluginPageRoute` 同样在壳内（`main:src/client/app.tsx:1079`；PR 未改该挂载） | 工作台小应用在 WebView 的兼容性 [未验证] |
| 23 | 收藏 Favorites | `main:src/client/pages/favorites/`；`main:src/client/app.tsx` `isFavorites` 壳类名（约 `:997`）；`product-rail.tsx:170` | **同构可用** | 仅 Web 轨/深链可达（命令面板 16 项未含 favorites）；路由 `/favorites` | 可达性弱于其他模块，建议加入命令面板 |
| 24 | 团队 Teams / 话题群 Topic Groups | `main:src/client/pages/teams/`、`topic-groups/`；`main:src/client/app.tsx:893-900`；路由 `team-routes.ts`、`team-admin-routes.ts` | **同构可用** | Web 轨/深链可达；`product-rail-model.ts:5-7` 注释说明 Groups/Teams/TopicGroups 在官方导航服务中无独立 entry，但本客户端有完整页面 | 同上 |
| 25 | 工资条 Payslip | `main:src/client/pages/payslip/`；`main:src/client/app.tsx:1092-1093`（`PayslipRoute`，归入 workplace 分支判定 `:851-854`）；路由 `payslip-api.ts` | **同构可用** | 深链/Web 轨可达；敏感页面在头显共享会话下的肩窥风险纳入 §8 Phase 4 巡游检查 | 未验证 |
| 26 | AI 工作台 / AI 知识（Agent 进度 HUD、知识问答） | `main:src/client/pages/ai-workspace/`、`ai-knowledge/`；`main:src/client/features/ai-workspace/`；`main:src/client/app.tsx:876-880` | **同构可用（一级 Tab 直达）** | 第 5 个原生 Tab「olk 智能体」→ `/ai-workspace`（`SpatialModels.kt:28-32`；`OpenLarkMainWorkspace.kt:390-405`）；命令面板「上下文采集」磁贴会 `selectTab(OlkAgent)` 并汇总 inbox/docs 计数（`SpatialWorkspaceStore.kt:1113-1131`） | AI 工作台依赖服务端 Agent/OLAP 配置；本机 :8081 Agent 口在听但旧 Agent 接口默认关闭（`main:README.md:159-161`），头显原生快捷命令走 `/api` Owner 面不受影响 |
| 27 | 插件/扩展页面（OpenLark 插件、app.page、fork extensions） | `main:src/client/features/plugins/plugin-shell.tsx`、`plugin-pages.ts`；`main:src/client/extensions/`；`plugins/open-lark/`（olk CLI/MCP 本体） | **同构可用（Web 插件页）+ PICO 新增 spatial 插件能力** | WebView 加载服务端插件页与主客户端同路径；PR 在 `plugins/open-lark/src/main.ts:237-286,451` 注册 5 个 `spatial_*` MCP 工具（默认隐藏、toolset 含 `spatial` 才列入 tools/list，但可直接 call），`plugins/open-lark/src/olk/spatial-command.ts`（426 行）新增 `olk spatial` 7 子命令并编译进 `server/olk.mjs`（477 行）；`plugins/open-lark/src/spatial-effects.ts`（334 行）零依赖 SDK 强制回环 | spatial 工具单测 13 例 [CI 绿]；与本机正在运行的主线 MCP/olk 是两套代码（见 §0 第 7 条），需部署 PR 插件产物才能在宿主机使用 |
| 28 | PWA 安装与离线壳（iPhone/Android 主屏幕、缓存会话列表） | `main:README.md:53-64`；`main:src/client/features/pwa/`；`public/app.webmanifest`（main 已有） | **需适配（路径替换）** | PR 新增/更新三份 `app.webmanifest`（`public/`、`src/client/public/`、`plugins/open-lark/server/`，各 +103 行）并接入 `@webspatial` SDK，头显走 PICO WebSpatial manifest 启动（`docs/pico-space-pro.md:279-290`，含 `pico-cli url launch --manifest-url` 与 WebAppService 调试广播）；普通 Android WebView 内不能「安装 PWA」 | WebSpatial manifest 在真机的启动/基座行为 [未验证]；文档命令依赖 pico-cli 与 WebAppService 调试模式 |
| 29 | Electron 桌面外壳专属：托盘与未读角标/闪烁提醒、自动更新、原生多浏览器窗口与「链接打开位置」选择、桌面通知、登录窗口交接、Win/macOS/Linux 打包 | `desktop/package.json:26-34`（pack:win/pack:mac、electron 44）；`desktop/src/main/badge.ts`、`attention.ts:26-108`、`browser-window.ts:268-388`、`call-ring.ts`；桌面更新 `main:README.md:149-153`；#4303「choose where web links open」在 `origin/main` log `05c58660b` | **被裁掉（合理不迁移）** | APK 不包含 Electron；链接处理改为：同源新窗→撕窗或同 WebView 加载（`OpenLarkWebEngine.kt:377-384`），`openlark://`→原生，非 http(s) scheme→外部 Intent（`:397-408`），http(s) 外链默认留在 WebView 内（`shouldOverrideUrlLoading` 对 http/https 返回 false，`:409`）；无托盘/自动更新（APK 走 adb/未来商店） | 差异体验：头显内没有「用系统浏览器打开外链」的用户选择（除非非 http scheme）；桌面自动更新/托盘在头显无对应物 |
| 30 | 附件下载/保存到本地（聊天文件、文档导出、EML 等网页下载链接） | 下载入口如 `main:src/ui/message-renderers/chat-file-preview-header.tsx:90`（QA 文档引用）；服务端 `media-stream-api.ts`、`drive-upload-stream.ts` 等 | **需适配** | `OpenLarkWebEngine.kt` 全文无 `setDownloadListener/DownloadListener`（grep 为空）；WebView 默认不处理下载；同日 QA 明确记录「聊天附件预览的『下载』使用网页下载链接，当前空间壳没有相应的原生文件保存处理……实际落盘没有验证」（`OpenLark日用.md` 末段） | 需补 `DownloadListener` + MediaStore/SAF 保存 + 完成 Toast/总线事件；[未验证] |
| 31 | 语音输入（听写进编辑器） | 主 Web 有 `src/server/routes/speech-recognition-api.ts`、`tts-api.ts`、`typing-translate-api.ts`；Web 空间 HUD 用 `SpeechRecognition/webkitSpeechRecognition`（`src/client/features/spatial/spatial-voice-composer.tsx:11-97`） | **需适配** | 原生路径：真实 `AudioRecord` 16kHz + 硬件 `AcousticEchoCanceler` + RMS（`VoiceDictationController.kt:81-156`），但该控制器**不含 STT 引擎**，注释明确转写 "come strictly from real speech recognition / HoloVoice XR self-caption streams"（`:173-175,349-352`）；HoloVoice 帧中 `isSelf` 且听写中才把文本送入（`SpatialWorkspaceStore.kt:1375-1377`），最终文本经注入 JS 写入聚焦 composer（`OpenLarkWebEngine.kt:187-194`；`SpatialWebCss.kt:141-179`） | 无 HoloVoice 守护时原生麦克风只有电平没有文字；Web Speech 在 GMS-free PICO WebView 大概率不可用；端到端听写 [未验证] |
| 32 | 系统分享接收文本/链接 + 聊天附件系统选择器（主客户端能力在头显输入侧的延伸） | 主编辑器已支持多选图片/文件与附件确认（`main:src/client/features/messenger/composer.tsx`，QA 文档引 `:6376`） | **需适配（PR 新增桥，最新提交）** | `AndroidManifest.xml:43-48` 注册 `ACTION_SEND text/plain`；`platform/AndroidTextShare.kt`（111 行）+ `res/raw/openlark_text_share.js`（80 行）在 `/share-target?xr_share=` 页把分享文本追加到既有草稿、经 `OpenLarkSpaceProBridge.onTextSharePresented` 回执，**用户点发送才发出**（`openlark_text_share.js`；合成对抗用例 25 项全过，`OpenLark/Synthetic/1a143f3b-final.json` 记录 send/forward/upload=0）；`platform/SpatialFilePicker.kt`（351 行）接 `WebChromeClient.onShowFileChooser`（`OpenLarkWebEngine.kt:338-343`），多选/图片视频/视频确认框/账号切换作废旧结果 | 提交 `46029f3cd`（00:51）后的佩戴交互、系统选择器实际回调、大文件 [未验证]；QA 文档建议用自建文本文件在附件确认页取消即可验收（无需发消息） |

### 3.1 PICO 端口新增、主分支完全没有的能力（不属于「主客户端能力」，但构成端口完整度）

| 增量 | 证据 | 测试/状态 |
| --- | --- | --- |
| Spatial Agent Effects Bus（头显回环 :3399，HTTP + RFC6455 WS；6 类指令 briefing/spotlight/toast/approval_gate/navigate/clear；审批长轮询+WS 广播） | `android/spacepro/.../agent/SpatialEffectsBusServer.kt`（682 行；绑环回 `:136-138`；health `:284-295`；state `:301,:490`；审批 `:334-377`；CORS `:532-545`）；解析器 `SpatialEffectsParser.kt`（240 行）；叠层 `ui/SpatialEffectsOverlay.kt`（807 行，审批卡 +40dp Z、≥24dp 双按钮、触觉） | `SpatialEffectsBusServerTest.kt` 等 Kotlin 测试；TS `plugins/open-lark/test/spatial-effects.test.ts` 13 例 [CI 绿]；真机总线 health 曾在 12-03 验证（Digest §2.8），当前无隧道/无监听 |
| 宿主机驱动三件套：`olk spatial` CLI、5 个 MCP `spatial_*` 工具、零依赖 TS SDK | `plugins/open-lark/src/olk/spatial-command.ts`（426）、`src/main.ts:237-286,451`、`src/spatial-effects.ts`（334，非回环发包前拒绝）；`skills/openlark-spacepro/SKILL.md`（174 行强制安全规则） | 见 #27；本机全局 olk 是主线 0.3.0 无 spatial，需用 PR 产物或部署 PR 插件 |
| WebSpatial 空间 HUD/运行时/独立 Demo 页 | `src/client/features/spatial/` 14 文件（HUD 231 行、voice-composer 265、echo-guard-pill 189、scene-manager 189、runtime 125、detect 91、demo-page 1101 + demo-data 414）；空间 CSS 约 1,343 行（`features/spatial/spatial-mode.css` 1039 + `styles/spatial-mode.css` 304） | `spatial-mode.test.tsx` 9 例、`spatial-boot.test.ts` 1 例 [CI 绿]；`/spatial-demo` 用 414 行合成数据且在 `OwnerAuthGate` 之前短路（`src/client/app.tsx` diff），生产 PR 前端可直接访问，真实 HUD 有「Demo」按钮（`spatial-workspace-hud.tsx:160-168`）——商店审核/用户误认风险 |
| 原生平台能力：双窗口撕窗、凝视捏合热区（≥56/60dp）、6DoF 手柄 Y/B 返回拦截、音频路由监测、回声策略、命令面板、调色板、品牌图标体系（三层+SDF+1024 启动图） | `ui/OpenLarkDetachedWindow.kt`（194）、`ui/OpenLarkMainWorkspace.kt:118-148`（OnBackInvoked）、`audio/EchoGuardPolicy.kt`、`audio/AndroidAudioRouteMonitor.kt`、`res/drawable*/icon_3d_*`、提交 `ccf2ed872`/`da91bf7a3` | 图标 9 项资源与已装机包逐字节比对一致（`verification.json`）；实机立体 Dock/冷启仍待佩戴复核（`OpenLark日用.md` 品牌段） |
| 现场文档与发布草稿 | `docs/pico-space-pro.md`（336 行，双层层架构/对照表/登录/总线协议/构建/安全）、`android/spacepro/vibelab.yaml`（52 行，V0.2.0 草稿，`app.id` 待 add、videos/assets 待补）、2 张脱敏截图 `docs/assets/pico-space-pro-{connection,login}.png` | 根 README/docs 索引/SKILL 索引均未收录（见 §7 P2-13） |

---

## 4. 认证与登录专题（任务要求详述）

### 4.1 主分支认证模式全集（比对基线）

1. **飞书官方扫码 / HTTP Passport**：服务端纯 HTTP 完成认证与 cookie 同步，React 不跳转官方页（`main:README.md:15,38`）；账号槽多账号（OpenLark 支持多飞书账号，PICO 侧槽位 1..5，`SpatialModels.kt:116-117`）。
2. **Conditional Access 设备 applink**：企业设备策略时在宿主机官方 Lark 客户端批准 applink（`main:README.md:38`）。
3. **Owner 单所有者认证五模式**：仅密码、用户名+密码、仅 TOTP、密码+TOTP、Passkey（WebAuthn），可关闭；Argon2id 哈希、TOTP 密钥入库、会话默认 30 天可调（`docs/owner-auth.md:5-9,129`）。公开路由白名单在 `src/server/auth/public-owner-routes.ts`（`docs/owner-auth.md:25` 引用），含 `/api/owner-auth/login`、Passkey 挑战、`/api/owner-auth/desktop/exchange`、`/api/owner-auth/debug-login`、`/api/owner-auth/status`、`/api/version`、`/api/ready`。
4. **桌面 PKCE/重认证**：Electron/系统浏览器开 `/desktop-login?state=&challenge=` 或 `/desktop-reauth`，回调后兑换（`docs/owner-auth.md:9`；`desktop/src/main/` 登录窗口交接；`main:src/client/features/desktop/login-window-handoff.ts`）。
5. **本机调试登录**：`OPEN_LARK_DEBUG_LOGIN_TOKEN_FILE` 指向 ≥32 字符随机 token 的 0600 文件，回环 + 自有 Origin 调 `POST /api/owner-auth/debug-login` 换普通 Owner 会话；未设变量路由 404（`docs/owner-auth.md:53-55`）。
6. **访客只读**：`/guest` 与 guest key（`main:src/client/features/auth/guest-mode.ts`）。
7. **OLK 加密密钥库口令**：独立于 Owner 密码的第二套凭据（`docs/owner-auth.md:51`；`docs/olk-vault.md`）。

本机当前服务实测：Owner 认证 `enabled=true, mode=password, configured=true` 且当前无会话（见 §0 第 7 条），即**现在做真实交接需要操作者提供 Owner 凭据或已有 Cookie**；本任务与本矩阵不获取、不记录任何凭据。

### 4.2 头显内交互式登录（`OpenLarkAuthSheet`，605 行）

三个 Tab（`ui/OpenLarkAuthSheet.kt:67-70,196-214`）：

- **连接设置（HostConfig）**：编辑服务器基址，校验 `http(s)://` + 主机名（`network/ConnectionConfigParser.kt:26-48`），默认 `http://127.0.0.1:3333`（`SpatialModels.kt:118`）；显示当前主机/槽位/连接探测结果。
- **飞书登录（OfficialLogin）**：原生二维码位图 + 轮询状态 + 「开始 PKCE 浏览器登录」按钮（`OpenLarkAuthSheet.kt:232-346`）。
- **管理员登录（OwnerPassword）**：密码 + 可选 TOTP（`OpenLarkAuthSheet.kt:348-389`），提交到 `/api/owner-auth/login`（`OpenLarkApiClient.kt:88-113`），成功后 Cookie 入 `SecureOpenLarkStore`（AndroidKeyStore AES-256-GCM，`SecureOpenLarkStore.kt:79-121`）并经 `OpenLarkCookieBridge.installOwnerSessionCookie` 写入 OkHttp CookieJar 与 WebView `CookieManager`（`OpenLarkCookieBridge.kt:161-229`；Cookie 名按 scheme 选 `__Host-open-lark-owner`/`open-lark-owner`，`:401-402`；脚本侧同名选择见 `spacepro-provision-local.sh:268`）。

已登录时底部「账号与连接」可切换 1..5 账号槽；切换/换连接后用 `sessionRevision` 作废旧请求结果（`SpatialWorkspaceStore.kt:340-345` 等），迟到响应不覆盖新账号。

### 4.3 ADB Cookie 静默交接（`scripts/spacepro-provision-local.sh`，385 行）——推荐的可重复真实登录路径

逐跳证据：

1. **隧道**：脚本常量 `OWNER_PORT=3333 AGENT_PORT=8081 HOLOVOICE_PORT=9488 BUS_LOCAL_PORT=13399 BUS_DEVICE_PORT=3399`（`:15-19`）；幂等建立 `adb reverse tcp:3333/8081/9488` 与 `adb forward tcp:13399 tcp:3399`（`:228-233`；隧道表文档 `docs/pico-space-pro.md:89-96`）。多设备时要求 `--serial`，自动优先无线 serial（`:45,198`；测试 `spacepro-provision-local.test.ts:191`）。
2. **秘密来源（绝不进 argv/日志）**：`--cookie-stdin`（fd 0）、`--cookie-fd <N>`、`--cookie-env [VAR]`（默认 `OPEN_LARK_OWNER_COOKIE`）、`--debug-login-token-file <f>`（`:49-52,87-110,240-247`）。Cookie 从不通过 `am start --es` 传递；启动 Intent 只带 `extra_host_url/extra_account_slot/extra_cookie_staged/extra_route_path`（`:333-337`）。
3. **主机侧先验证会话有效**：`verified_owner_cookie` 用 Python 标准库（禁代理、不跟随重定向）把 debug token 先 POST `/api/owner-auth/debug-login` 兑换，再解析 Cookie、调 `/api/owner-auth/status` 要求 `authenticated is True and enabled is True`，否则报错退出（`:250-301`）。这一步保证注入的是真实有效 Owner 会话，且脚本自身不保存秘密。
4. **经 run-as 写应用私有缓存**：`adb shell run-as com.nwverse.openlark.spacepro sh -c 'umask 077 && mkdir -p cache && ... mkdir cache/spacepro_provision_cookie.tmp.lock'` 预留（`:313`），再 `printf '%s' "$OWNER_COOKIE_SECRET" | adb shell run-as ... 'umask 077 && cat > .../incoming && mv ... incoming .../spacepro_provision_cookie.tmp'`（`:328`；常量 `APP_PACKAGE/APP_ACTIVITY/STAGED_COOKIE_REL` 在 `:7-11`）。
5. **启动 Activity 并等待即读即焚**：`am start -n com.nwverse.openlark.spacepro/.platform.LaunchActivity -a com.nwverse.openlark.spacepro.ACTION_PROVISION_LOCAL ...`（`:333-342`；Manifest/LaunchActivity 接收 `LaunchActivity.kt:91-94` → `SpatialWorkspaceStore.handleIncomingIntent:253-256,366-477`）；App 读 `cache/spacepro_provision_cookie.tmp` → `cookieBridge.installOwnerSessionCookie`（加密持久化+同步 WebView）→ `refreshSession(reloadWebOnAuthenticated=true)`（`SpatialWorkspaceStore.kt:388-430`）；`consumeStagedSecretFile` 先按长度零填充再删除（`:479-493`）。脚本轮询 20×0.25s 等临时文件消失，确认 App 消费后清理锁并打印 "The headset consumed the handoff"（`:343-359`）；失败有 EXIT/INT/TERM/HUP trap 清理（`:317-327`）。
6. **总线探活/冒烟**：可选 `--smoke-toast` 经 `http://127.0.0.1:13399/command` 发一条 success toast（`:362-383`）。
7. **测试**：`test/scripts/spacepro-provision-local.test.ts` 用假 adb 脚本 + 本地 HTTP 校验服务器覆盖 8 个用例（4 个 `it` + 2 个 `it.each`×2：单设备选择/路由字符/私有交接消费、多设备必须 `--serial` 且保留既有映射、过期会话拒绝且不破坏他人 handoff 锁、四种秘密来源不进 adb 参数、`--no-launch/--ports-only` 等），CI run 47179835531 实测 `✓ (8 tests)`。

### 4.4 PKCE 链路要点与风险

- 协议实现：`PkceBrowserLoginManager.kt:26-29` 注释完整描述四步；`start()` 生成 `base64UrlNoPad(randomBytes(32))` state 与 S256 challenge（`:47-63,113-117`）；回调解析严格校验 code/state 为 43 字符 token（`:122-133`），`takeGrant` 用 `MessageDigest.isEqual` 常量时间比较并校验过期/Origin（`:73-101`）。
- 兑换：`OpenLarkApiClient.exchangeDesktopPkce`（`:114-149`）POST `/api/owner-auth/desktop/exchange`（路径常量 `PkceBrowserLoginManager.kt:107-108`），成功后 `cookieBridge.applyToWebView` + 重载（`SpatialWorkspaceStore.kt:343-348`）。
- 回调入口：Manifest 的 `openlark://auth` intent-filter（`AndroidManifest.xml:50-57`，BROWSABLE）；`LaunchActivity.handleIncomingIntent` → Store 解析（`LaunchActivity.kt:89-94`；`SpatialWorkspaceStore.kt:261-264`）。
- 未验证点：头显上「系统浏览器（PICO Browser）完成 Owner 登录/飞书登录后能否把 `openlark://auth` 回跳交给 APK」取决于 PICO OS 对自定义 scheme 的处理；若浏览器在独立任务栈或拦截 scheme，需要改用 Custom Tabs/Chrome 或回退 Cookie 交接。这是 §7 P0-2 的一部分。

### 4.5 认证验证状态对账（已验证 / 仍未验证）

| 环节 | 证据 | 状态 |
| --- | --- | --- |
| 脚本参数/隧道/秘密不进 argv/交接文件协议 | 8 个脚本测试 CI 绿；代码逐行复核 | 已验证（测试+代码） |
| AndroidKeyStore AES-GCM 加解密信封 | `SecureOpenLarkStore.kt:79-140` + `OpenLarkAuthAndCookieBridgeTest.kt`（218 行） | 已验证（JVM 单测，含纯 JVM 同格式 cipher `:142-158`） |
| 原生 Owner 登录/PKCE/二维码 API 解析 | `OpenLarkApiClientTest.kt`（118 行，LoopbackTestHttpServer 假服务器 138 行）、`OpenLarkAuthAndCookieBridgeTest.kt` | 已验证（假服务器，非真实服务） |
| 真实 Owner 会话经脚本注入旧包并打开消息工作台、受保护接口 200、重启后管理员鉴权有效 | Digest §2.8 引 2026-12-03 一次性手动验收（设备包 SHA `2b935378…`，与 `verification.json` baseline 一致） | **真机一次，不可重复、无脚本留痕** |
| 最终 head 包 `f77b4b20…`（= 当前 `app-debug.apk` 与 QA 副本哈希）真实认证 E2E | `verification.json`：`headsetInstallation: "queued, last hardware-confirmed APK 2b935378"`；设备 `lastUpdateTime 03:47` 与最终包构建 02:56/QA 记录存在队列差 | **未验证** |
| 同日 Daily QA 的认证/数据 | 明确使用合成夹具与临时回环，「真实企业权限、不同真实账号间访问以及整机其他桥接功能没有纳入本轮测试」（`OpenLark日用.md` 边界段） | 合成覆盖，非真实鉴权 |
| 当前主机服务 Owner 状态 | 2026-12-04 04:00 curl：`enabled=true, mode=password, authenticated=false` | 实测（未登录态） |
| Passkey、CA applink、PKCE 真机回跳、OLK 密钥库口令、多账号切换真实数据 | 无证据 | **未验证** |

---

## 5. 通知与平台能力的两个结构性缺口（单列）

1. **系统通知缺失（矩阵 #12）**：主客户端的通知体系是「Web 站内通知 + Electron 系统通知 + Web Push（PWA）」三层。PICO APK 只有 WebView 内第一层；APK 无 `NotificationManager`/渠道/前台服务通知代码（全 `app/src/main` grep 为空），也没有把 `/api/events` 或 `msg-notify` 桥成 Android 通知。头显佩戴时若 WebView 在后台/空间窗被回收，消息提醒不可达。PR 的空间总线 toast 是 **Agent 效果通道**（宿主机 Agent 主动发），不能替代 Lark 消息通知。建议 P1 补原生通知桥（复用现有 Cookie/WS 或服务端 web-push），或验证 PICO 浏览器 PWA 推送。
2. **下载落盘缺失（矩阵 #30）**：无 `DownloadListener`；附件下载、文档导出、EML 导出等网页下载在 WebView 中无消费者。QA 已自行标记。建议补 `setDownloadListener` → 按 MIME 走 MediaStore（图片/视频/PDF）或 SAF 下载目录，完成后发 `spatial.toast` 并写证据。

其他平台适配注意：

- **明文 HTTP 与 LAN 主机**：`res/xml/network_security_config.xml` 全局 `cleartextTrafficPermitted="false"`，仅对 `127.0.0.1`/`localhost` 放行明文；AuthSheet 允许 `http://<LAN-IP>:3333`（`ConnectionConfigParser.kt:34-48`），但该地址在 WebView/OkHttp 都会被网络安全配置阻止（OkHttp 同样受 NSC 约束）。脚本的 provision Intent 还额外强制 loopback（`SpatialWorkspaceStore.kt:372-383`）。日常支持路径应是 `adb reverse` 回环（脚本已自动化）；若要走家庭 LAN 直连，需要 HTTPS 或在 NSC 中精确加域（不建议全局明文）。当前设备有三条 ADB transport（USB `PB3110****`、无线回环 `127.0.0.1:15555`、LAN `<private-ip>:5555`），脚本优先无线 serial（`docs/pico-space-pro.md:100`）。
- **WebView 可见性黑屏坑已修**：PICO SpatialLaunchActivity 下裸 WebView 会 `visibilityState=hidden` 0-FPS，PR 用 `SpatialVisibleWebView` 重写 `getWindowVisibility/isShown/onWindowVisibilityChanged/onVisibilityAggregated` 并 `ensureSpatialVisible`（`OpenLarkWebEngine.kt:679-727`；`onPageFinished` 调用 `:432`），配套主题去黑色 ActionBar。这是真机 QA 反弹修复项（Digest §2.8/§2.10）。
- **WebView 调试未开启**：主源码无 `WebView.setWebContentsDebuggingEnabled`（grep 退出码 1），真机 CDP 自动化默认不可用；E2E 大纲建议在 debug 构建按 `BuildConfig.DEBUG` 开启以便 CDP 巡检（见 §7 P1-9）。
- **权限**：Manifest 仅声明 INTERNET/ACCESS_NETWORK_STATE/RECORD_AUDIO/MODIFY_AUDIO_SETTINGS（`AndroidManifest.xml:5-8`）；RECORD_AUDIO 运行时申请在 `LaunchActivity.kt:109-122`；Web 摄像头/麦克风由 `onPermissionRequest` 同源授予（`OpenLarkWebEngine.kt:351-359`）。无通知权限（POST_NOTIFICATIONS）声明，与缺口 1 一致。

---

## 6. 安全与生产硬化问题（按证据）

| 级别 | 问题 | 证据 | 建议 |
| --- | --- | --- | --- |
| P0 安全 | :3399 总线无鉴权：头显本机任何应用/宿主机任何进程可 POST `/command`（含伪造 `spatial.approval_gate` 拉起物理门禁社工）、GET `/state` 泄露当前 WebView URL/账号槽/活动效果 | 绑环回 `SpatialEffectsBusServer.kt:136-138` 但全文件无 token/Authorization 校验（grep `token/Authorization` 无业务命中）；CORS 反射 loopback Origin `:543-545`；`/state` 字段 `currentWebUrl` `:490`、账号槽 `:55` | 增加一次性/配对 token（provision 脚本生成并经 adb forward 环境变量传给宿主客户端；TS SDK/CLI/MCP 已支持 `busUrl`，扩展 `busToken` 头）；校验 Origin/Host；审批卡显示 requester 与载荷且不可被本地伪造方静默通过 |
| P1 网络 | LAN 明文主机被 NSC 阻止但 UI 允许输入，错误体验 | `network_security_config.xml`；`ConnectionConfigParser.kt:26-48`；AuthSheet 主机输入 | UI 对非 loopback http 主机给出「需 HTTPS 或使用 adb reverse」提示；或为用户自托管域名加精确 NSC/引导 TLS |
| P1 数据 | `/spatial-demo` 合成数据页在 PR 生产前端无需登录直达，HUD 有 Demo 按钮 | `src/client/app.tsx` diff（demo 分支在 `<OwnerAuthGate/>` 之前 return）；`spatial-demo-page.tsx` 1101 行 + `spatial-demo-data.ts` 414 行 | 生产构建剔除 demo 路由或加构建标志/隐藏入口；商店包不得出现可误认的假数据 |
| P1 隐私 | 截图/日志/QA 证据含真实 Lark 数据风险；既有 swarm 媒体树曾有隐私残留（Digest §2.10） | 同日 QA 已对图册署名/模板文本局部遮盖并记录 `署名遮盖.json`；本矩阵全部脱敏 | E2E 脚本默认合成夹具；真实账号截图自动脱敏或仅本地留存 |
| P2 供应链 | APK 为 debug 签名（QA 记录 v2 签名已验证、signer SHA `98b0045e…` 为 debug 证书），无 release/商店工程 | `verification.json` `signerSHA256`；`docs/pico-space-pro.md:298-306` 构建命令含 assembleRelease 但无签名配置证据；`vibelab.yaml` 草稿 | 建 release keystore（不入仓）、PICO Store 材料、IARC/备案核对（用户赛事线另在推进） |
| P2 版本/文档 | 版本号 0.1.0 vs 0.2.0 漂移；根 README/docs 索引/skill 索引未收录 | `build.gradle.kts:20`、`OpenLarkApiClient.kt:601`、`vibelab.yaml:31`；`README.md` pico 计数 0；PR 改动文件中无 README/docs 索引 | 统一版本；在根 README 与 docs 索引加 PICO 章节链接；登记 skill |

---

## 7. 优先级缺口清单（按「1:1 可用 + 可重复验收 + 可合并」排序）

### P0 — 不闭环就不能宣称 1:1 验收完成

1. **真实鉴权 E2E 可重复化**：用 `spacepro-provision-local.sh --cookie-stdin`（操作者运行时提供 Cookie，脚本/文档/日志不落凭据）或 `--debug-login-token-file`，在最终 head 包 `f77b4b20…` 上跑通「隧道→注入→App 消费→加密持久化→WebView 加载真实 `/messenger`→受保护 API 200→重启后会话仍在」，产出带哈希/时间戳/脱敏截图的 JSON 回执；同时补一条交互式 Owner 密码/TOTP 真机路径。当前只有旧包 `2b935378` 一次手动证据。
2. **PKCE 真机回跳验证或降级路径**：在头显实测 `openlark://auth` 从 PICO 浏览器回跳 APK；若 scheme 回跳不可靠，文档/UI 改为优先 Cookie 交接或在 WebView 内完成 Owner 登录（WebView 登录页本身可用）。
3. **能力路由巡游真机验收**：按 §8.2 路由清单对 16+ 模块逐一在头显截图 + 总线 `/state.currentWebUrl` 断言，重点真实数据下的消息收发（至少一条测试消息发给自己/文件传输助手类会话并撤回）、搜索、文档打开、日历、邮件、审批页、设置页。
4. **PR 门禁转绿并合并策略**：PR head CI 红的 22 项均为主线存量（14 个 i18n-active-features 语言键来自 #4303、zh-HK 包预算、hi-IN 完整度、chunk-reload-composer、document-no-access、front-proxy-sign-in、request-hook-chain、i18n-bundles、docx-sheet 浏览器 2 项），PR 未触碰这些文件/语言包（已用 diff 交集验证）。应先在 main 修这批（或确认 main 自身 CI 状态）再 rebase/重跑，使 #4304 门禁绿；补 Android Gradle CI（`testDebugUnitTest` + `lintDebug` + `assembleDebug`，JDK21/Android SDK 缓存），把 44 个 Kotlin 测试纳入门禁。
5. **:3399 总线鉴权与审批防伪造**（§6 P0 安全项）：在比赛/分发前必须补 token 或等效本地配对，否则任何本机应用可驱动头显叠层与审批门禁。

### P1 — 决定日常可用性与产品化

6. 补 WebView `DownloadListener` + 原生保存（矩阵 #30）；补 Android 系统通知桥或验证 PWA 推送（#12）。
7. 会议链路真机验证：WebRTC 入会、同源权限授予后的摄像头/麦克风、PICO 音频路由与 AEC、EchoGuard 胶囊、HoloVoice :9488 字幕联调；明确语音听写在无 HoloVoice 时的降级（或接入 Android `SpeechRecognizer`/服务端 STT）。
8. i18n 收口：Web 空间 HUD/回声胶囊/Demo 硬编码英文（`spatial-workspace-hud.tsx:41-45,135-173` 等）接入 react-i18n 并补语言键；原生壳保持中英+默认中文；评估主 Web 14+ 语言在空间 CSS 下的回归。
9. 开启 debug 构建 WebView 调试 + 提供 CDP/截图巡检钩子，让 E2E 脚本可断言 DOM/网络（当前无 `setWebContentsDebuggingEnabled`）。
10. 导航发现性：把 favorites/teams/topic-groups/payslip 等加入命令面板或可定制原生轨；验证凝视热区/捏合/手柄返回在真实佩戴下的命中率与舒适度（同日 QA 只测了 CSS 像素尺寸，明确「实际眼动命中率与控制器舒适度仍需在实体头显测量」）。
11. 安装最终包到设备并完成冷启/立体 Dock/首帧实拍与录屏（设备当前最后硬件确认包是旧哈希；`OpenLark日用.md` 称最终包「已交设备队列」）；产出无隐私的实机视频（任务要求每个 PR 带截图/视频的用户标准）。
12. 跨仓契约：`pico-space-pro-kit` Go 调度器目前没有 :3399/spatial 客户端（Digest §2.8 缺口 8），OpenLark 总线只有 Node 驱动；若比赛叙事需要「Kit 调度 Agent → OpenLark 头显」闭环，需在 kit 侧加总线客户端与跨仓契约测试；HoloVoice :9488 契约需版本化联调。

### P2 — 分发与治理

13. release 签名、PICO Store 提交材料（vibelab 补 app.id/视频/截图）、版本号统一（0.1.0/0.2.0）、根 README/docs/skill 索引收录。
14. Demo 数据生产隔离（构建标志/路由移除/入口隐藏）。
15. PR 150 文件 23k 行（含编译产物 `plugins/open-lark/server/olk.mjs`、`server.mjs` 与共享 UI 重构）与高速 main（已到 #4308、远程 2,865 分支）的 review/拆分成本：建议把「空间 CSS/滚动条/toaster 等共享 UI 重构」「spatial 插件+测试」「Android 工程」「provision 脚本+skill+docs」拆成可独立 review 的提交或子 PR；编译产物是否应入库按仓库惯例确认。
16. 安全卫生：复核既有 swarm/QA 媒体与日志中的隐私残留（家庭 Wi-Fi 口令等已在 Digest 记录），本矩阵与后续 E2E 证据继续脱敏。

---

## 8. 可重复 E2E 验收脚本大纲（无凭据）

目标：一个操作者可重复运行、**脚本本身不含任何凭据**、默认只读+合成，真实鉴权阶段由操作者在运行时通过环境变量/stdin 注入秘密（复用 PR 自带 provision 脚本的安全通道）。建议落盘为 `pico-space-pro-kit` 的 `scripts/qa/openlark-parity-e2e.sh`（本任务按要求只写本文档，不创建脚本文件）；证据目录 `~/Downloads/PICO-XR-QA-<date>/OpenLark-E2E/<run-id>/`。

### 8.1 设计原则

- 秘密只经 `OPEN_LARK_OWNER_COOKIE` 环境变量（由操作者 shell 注入，不写入脚本/日志/报告）或 `--debug-login-token-file`（0600 文件）；脚本 `set -u`，绝不 `echo` 秘密，报告只记录 Cookie 是否被服务端接受（provision 脚本已做 status 校验）。
- 三档模式：`MODE=synthetic`（默认，隔离临时回环+夹具，0 写飞书）、`MODE=real-read`（真实 Owner 会话，只跑只读路由与自己的测试会话）、`MODE=real-write`（显式开关，仅发一条自检消息并撤回，且先过 `spatial.approval_gate --wait` 物理确认）。
- 设备选择：`SERIAL` 未指定时按 `127.0.0.1:15555` → USB `PB3110****` → LAN 的顺序选在线设备；多设备报错退出（与 provision 脚本一致）。
- 每个检查项输出 `{id, phase, route, expected, observed, pass, evidence}` JSONL；任一 P0 失败最终退出码非 0。
- 复用已有资产：PR 单测/CI、`scripts/spacepro-provision-local.sh`、`test/scripts/spacepro-provision-local.test.ts` 的假 adb 模式、同日 QA 的合成夹具与 Chromium  harness（`/Users/ln/Downloads/PICO-XR-QA-2026-12-04/OpenLark/Synthetic/`、`产品评审/OpenLark日用录图/`）、主机 `olk`/MCP 只读工具作为数据预言机。

### 8.2 阶段脚本大纲

```bash
#!/usr/bin/env bash
# openlark-parity-e2e.sh — 大纲（本文档即规格；实现时再落盘）
set -euo pipefail
REPO=/Users/ln/open-lark                 # PR 工作树（只读使用；测试产物走 /tmp）
PKG=com.nwverse.openlark.spacepro
ACT=com.nwverse.openlark.spacepro/.platform.LaunchActivity
EXPECTED_APK_SHA=f77b4b201dcc245e338b44a52bfac342045850d1720061ecf4a0d884e1ee74fe  # = PR head 483a1ea 调试包
HOST=http://127.0.0.1:3333
BUS=http://127.0.0.1:13399
MODE=${MODE:-synthetic}                  # synthetic | real-read | real-write
OUT=~/Downloads/PICO-XR-QA-$(date +%F)/OpenLark-E2E/$(date +%H%M%S)
mkdir -p "$OUT/shots" "$OUT/json"
SERIAL=${SERIAL:-$(adb devices | awk '/device$/ && $1!~/:5555$/ {print $1; exit}')}
# 优先无线回环 serial：127.0.0.1:15555 存在则覆盖
adb devices | grep -q '^127.0.0.1:15555[[:space:]]*device' && SERIAL=127.0.0.1:15555
A=(-s "$SERIAL")
j(){ python3 -c 'import json,sys;print(json.dumps({"id":sys.argv[1],"pass":sys.argv[2]=="0","observed":sys.stdin.read()},ensure_ascii=False))' "$1" "$2" >> "$OUT/results.jsonl"; }
```

**Phase 0 — 预检与版本对账（只读，P0）**

```bash
git -C "$REPO" rev-parse HEAD                       # 期望 483a1ea5…（或更新 PR head，记录）
gh pr view 4304 --repo nwverse/open-lark --json state,mergeable,mergeStateStatus,headRefOid
curl -fsS "$HOST/api/version" | tee "$OUT/json/version.json"
curl -fsS "$HOST/api/owner-auth/status" | tee "$OUT/json/owner-status.json"  # enabled=true
adb "${A[@]}" shell dumpsys package "$PKG" | grep -E 'versionName|versionCode|lastUpdateTime'
shasum -a 256 "$REPO/android/spacepro/app/build/outputs/apk/debug/app-debug.apk" \
  | awk '{print $1}' | grep -q "$EXPECTED_APK_SHA" && echo APK_MATCH || echo APK_DRIFT
```
断言：设备在线；APK 存在且版本 0.1.0；若做真实模式，owner-status `enabled=true`；记录主机服务版本（本机当前为 2026-12-02 构建/079e93d4，PR 基线 704070045——允许服务器版本旧，因为 CSS/桥由 APK 注入，但要在报告注明）。

**Phase 1 — 主机侧自动化门禁（不写仓库；缓存写入由工具自行处理）**

```bash
cd "$REPO"
NODE_ENV=test npx vitest run \
  plugins/open-lark/test/spatial-effects.test.ts \
  test/client/spatial-mode.test.tsx test/client/spatial-boot.test.ts \
  test/client/spatial-workspace-search.test.ts test/scripts/spacepro-provision-local.test.ts \
  test/client/b5-pwa-share.test.tsx test/client/toaster-entry.test.tsx \
  | tee "$OUT/json/vitest-pico.log"
# Android 单测（需 JAVA_HOME=temurin-21、ANDROID_HOME=~/Library/Android/sdk，见 docs/pico-space-pro.md:301-305）
(cd android/spacepro && ./gradlew :app:testDebugUnitTest :app:lintDebug) \
  | tee "$OUT/json/gradle.log"   # 期望 44 tests、lint 0 error
```
断言：PICO 新增用例全绿（CI 基线 71 TS + 44 JVM）；lint error=0（当前 48 warning）。

**Phase 2 — 隧道与总线（P0）**

```bash
"$REPO/scripts/spacepro-provision-local.sh" --serial "$SERIAL" --ports-only \
  | tee "$OUT/json/ports.log"
adb "${A[@]}" reverse --list | grep -E 'tcp:3333|tcp:8081|tcp:9488'
adb forward --list | grep '13399 tcp:3399'
# 启动 App（若未运行），总线随 App 启动
adb "${A[@]}" shell am start -n "$ACT"
for i in $(seq 1 20); do curl -fsS "$BUS/health" && break; sleep 1; done | tee "$OUT/json/bus-health.json"
curl -fsS "$BUS/state" | tee "$OUT/json/bus-state-0.json"
```
断言：4 条隧道齐；`/health` 返回 `service=openlark-spacepro-effects-bus`、`host=127.0.0.1`；`/state` 含 `currentWebUrl`。

**Phase 3 — 真实认证（三选一；脚本不接触秘密内容）**

```bash
# 路径 A（推荐，real-read/real-write）：操作者在调用脚本的 shell 中已 export OPEN_LARK_OWNER_COOKIE
[ "$MODE" = synthetic ] && SKIP_AUTH=1 || \
"$REPO/scripts/spacepro-provision-local.sh" --serial "$SERIAL" --account 1 \
  --cookie-stdin --smoke-toast <<<"$OPEN_LARK_OWNER_COOKIE" | tee "$OUT/json/provision.log"
# 断言日志含 "Host validated the Owner session" 与 "headset consumed the handoff"
# 路径 B：--debug-login-token-file "$OPENLARK_DEBUG_TOKEN_FILE"（服务器需设 OPEN_LARK_DEBUG_LOGIN_TOKEN_FILE）
# 路径 C：人工在头显 AuthSheet 完成 Owner 密码/TOTP 或飞书扫码/PKCE；脚本轮询 /state 与截图，等待操作者回车
```
认证成功判据（三重）：(a) provision 脚本主机侧 status 校验通过且临时文件被消费；(b) `curl "$BUS/state"` 的 `currentWebUrl` 落在 `/messenger` 且不再是 `/login`/owner 门；(c) 截图 `$OUT/shots/03-auth-messenger.png` 经人工/视觉检查为真实会话列表（非登录页、非 demo）。重启持久性：`adb shell am force-stop "$PKG"` 后重新 `am start`，再查 `/state` 与截图，确认 AndroidKeyStore 会话恢复（对应 12-03 旧包已验项，最终包需重验）。

**Phase 4 — 能力路由巡游（矩阵主检查，P0/P1）**

路由清单（与 `SpatialCommandPaletteSheet.kt:59-76` 对齐并补全）：

```
/messenger /documents /documents/wiki /bitable /calendar /meetings /minutes
/mail /tasks /okr /approval /contacts /moments /workplace /favorites
/teams /topic-groups /groups /ai-workspace /ai-knowledge /settings /payslip
```

对每条路由 `R`：

```bash
ENC=$(python3 -c 'import urllib.parse,sys;print(urllib.parse.quote(sys.argv[1],safe=""))' "$R")
adb "${A[@]}" shell am start -a android.intent.action.VIEW -d "openlark://open?path=$ENC" "$PKG"
sleep 4   # 空间窗加载；慢网/真实数据可加到 8s
curl -fsS "$BUS/state" > "$OUT/json/state-$(echo $R|tr / _).json"
adb "${A[@]}" exec-out screencap -p > "$OUT/shots/route-$(echo $R|tr / _).png"
adb "${A[@]}" shell uiautomator dump /sdcard/ui.xml >/dev/null 2>&1 \
  && adb "${A[@]}" pull /sdcard/ui.xml "$OUT/json/ui-$(echo $R|tr / _).xml" >/dev/null 2>&1
# 断言：state.currentWebUrl 以 R 的前缀开头（深链同源导航，SpatialWorkspaceStore.kt:293-318）
# 断言：截图/UI 中无 OWNER_AUTH_REQUIRED、无 "验证 Open Lark" 密码门、无浏览器错误页
# 数据预言机（real 模式）：主机侧 olk/MCP 只读命令取同一账号的计数/标题，与截图/UI 文本比对
```
每条记录 `pass/fail + 证据`；对 #3 搜索额外执行桥接动作（见 Phase 5）。合成模式下使用 QA 夹具服务器（参考 `/Users/ln/Downloads/PICO-XR-QA-2026-12-04/OpenLark/Synthetic/` 的 25 用例与 `scripts/perf/mock-search-catalog.ts`），断言路由渲染夹具数据且 0 写请求。

**Phase 5 — 桥接与空间总线交互**

```bash
# 5a 总线 toast/briefing/navigate（主机→头显）
node "$REPO/plugins/open-lark/server/olk.mjs" spatial toast \
  --title "E2E" --message "loopback ok" --severity success --json
curl -fsS "$BUS/state" | grep -q '"hasToast":true'
# 5b 审批门禁 + 物理/输入决策：发起 wait，后台轮询；用 adb input tap 点「确认」坐标（坐标来自截图/uiautomator），
#     或由佩戴者捏合；断言长轮询返回 decision=approved 且 WS 收到 spatial.approval_gate.resolved
curl -fsS -X POST "$BUS/command" -H 'Content-Type: application/json' \
  -d '{"type":"spatial.approval_gate","wait":true,"timeoutMs":60000,"payload":{"title":"E2E 自检","summary":"无副作用","riskLevel":"normal"}}'
# 5c 搜索桥：通过命令面板磁贴（adb input tap 坐标）或在 debug 构建用 CDP 调用 openWorkspaceSearch(origin)；
#     断言真实搜索对话框出现、输入关键词后结果、Escape/返回后 currentWebUrl 回到原路由（对应 483a1ea 修复）
# 5d 系统分享文本（无 PII 测试串）：
adb "${A[@]}" shell am start -a android.intent.action.SEND -t text/plain \
  --es android.intent.extra.TEXT "e2e-share-$(date +%s)" "$PKG"
# 断言落到 /share-target 草稿且未发送（截图 + 合成计数 send=0）
# 5e 附件选择器：adb push 一个自建小文本到 /sdcard/Download，在编辑器点附件，系统选择器选该文件，
#     断言进入主编辑器既有确认页；在确认页取消（QA 建议的无发送验收路径）
# 5f 语音：pm grant RECORD_AUDIO；点麦克风；播放/朗读测试音；断言 RMS 胶囊与（若 HoloVoice 在 :9488 且 reverse 已建）字幕/转写进入草稿
```

**Phase 6 — 真机佩戴与媒体证据（人工 + 录屏）**

```bash
adb "${A[@]}" shell screenrecord --time-limit 120 /sdcard/openlark-e2e.mp4 &  # 只读录制屏幕内容
# 佩戴 checklist：双目玻璃反光/文字清晰度、5 Tab 凝视+捏合命中、命令面板 64dp 磁贴、
# 撕窗捏合与共享会话、手柄 Y/B 返回层级、审批卡 +40dp 与双按钮触觉、语音胶囊、
# 冷启动首帧时间、发热/帧率；结束 pull 录屏到证据目录并脱敏
```

**Phase 7 — 报告与门禁判定**

- 汇总 `results.jsonl` + 各 JSON/截图为 `report.md`：按 §3 矩阵 32 项逐条给「代码同构/适配验证结果」；P0 项（认证、路由巡游、搜索、总线审批、隧道）全过才允许标记「1:1 真机验收通过」。
- 脱敏扫描：对截图/OCR 文本跑 PII 正则（手机号/邮箱/序列号/IP/Cookie 名值），命中则遮盖后再归档；报告中设备序列号只留 `PB3110****`。
- 退出码：P0 任一失败 → 1；P1 失败 → 2（可出报告但不得宣称验收）。
- 可重复性：脚本幂等（隧道 ensure、App singleTop、路由深链可重入）；每次 run 独立目录；不依赖 Codex/Claude 会话状态；CI 化时 Phase 1/2/4-synthetic 可进 GitHub Actions（Android 部分用 macos runner + JDK21 + Android SDK），Phase 3/6 保留为有设备的手动/夜间任务。

### 8.3 验收映射（脚本阶段 → 矩阵条目）

| 矩阵条目 | 自动阶段 | 人工/真机阶段 |
| --- | --- | --- |
| #1-2,4-7,9-11,13,18-27 页面同构 | Phase 4 路由巡游 + 截图/UI 断言 | Phase 6 佩戴交互抽测 |
| #3 搜索适配 | Phase 1 单测 + Phase 4/5c | 凝视焦点实测 |
| #8 会议/妙记 | Phase 2 隧道（9488）+ Phase 4 路由 | Phase 5f/真实入会 |
| #12 系统通知 | （缺口）脚本只记录现状：后台 60s 后发测试消息观察是否有系统通知 | 补原生桥后加 Phase 5g |
| #15-17 认证 | Phase 3 三路径 | PKCE 回跳专项 |
| #28 PWA/WebSpatial | 另用 `pico-cli url launch --manifest-url http://127.0.0.1:3333/app.webmanifest`（PR 前端）验证 | 真机空间启动 |
| #30 下载 | Phase 5 附件下载（当前预期失败，作为缺口回归用例；补 DownloadListener 后转绿） | 落盘文件校验 |
| #31 语音 | Phase 5f | 佩戴+外部 STT |
| 总线/Agent 生态 | Phase 5a/5b + Phase 1 TS 测试 | 审批物理捏合 |

---

## 9. 关键证据索引（本次实际执行的命令与产物）

- 版本/差异：`git -C /Users/ln/open-lark log origin/main -3`；`git -C /Users/ln/open-lark log --oneline -5 feat/pico-space-pro-spatial-client`；`git merge-base origin/main HEAD`；`git diff origin/main...HEAD --stat`（150 文件 +23,460/-84）；`git diff origin/main...HEAD --name-only | grep ...`（无 `src/server/`、0 个 i18n 文件、失败测试文件零交集）；`git ls-tree -r origin/main --name-only | grep -c '^android/'` = 0。
- PR/CI：`gh pr view 4304 --repo nwverse/open-lark --json ...`（OPEN/MERGEABLE/UNSTABLE/head 483a1ea）；`gh run list --branch feat/pico-space-pro-spatial-client`；`gh run view 47179835531 --log`（日志存 `/tmp/ol-ci-47179835531.log`，76,755 行；PICO 新增测试全 ✓；Test 3204 passed/7 failed files/20 failed；Browser 310 passed/1 failed file/2 failed；Style guards 成功）。
- 运行态：`lsof -nP -iTCP:3333/8081/13399/9488`；`lsof -p 38514 | grep cwd`（cwd `/Users/ln/Developer/open-lark`）；`curl -s http://127.0.0.1:3333/api/version`、`/api/owner-auth/status`；`which olk` + `olk spatial status --json`（主线 0.3.0 无 spatial）；`node /Users/ln/open-lark/plugins/open-lark/server/olk.mjs spatial --help/status`。
- 设备只读：`adb devices`（PB3110**** USB、127.0.0.1:15555、`<private-ip>:5555`）；`adb forward --list`、`adb -s PB3110**** reverse --list`、`adb -s 127.0.0.1:15555 reverse --list`；`adb shell dumpsys package com.nwverse.openlark.spacepro`（0.1.0/1，lastUpdate 2026-12-04 03:47:09）；`shasum -a 256` 比对本地 APK 与 QA 副本（均 `f77b4b20…e74fe`）。
- 既有 QA 证据（背景 digest 提示并已核对）：`/tmp/claude-takeover/understand/DIGEST_repos.md` §2.8（247-271 行）、`/tmp/claude-takeover/understand/DIGEST_antigravity.md` §2.8（104-108 行）与 P0 清单（337 行）；`/Users/ln/Downloads/PICO-XR-QA-2026-12-04/产品评审/OpenLark日用.md`；`/Users/ln/Downloads/PICO-XR-QA-2026-12-04/OpenLark/Daily/verification.json`、`ci-final.json`；`/Users/ln/Downloads/PICO-XR-QA-2026-12-04/OpenLark/Synthetic/1a143f3b-final.json`；`/Users/ln/Downloads/PICO-XR-QA-2026-12-04/跨端能力与主仓复用.md:10,18,26`。
- 本会话 MCP 面：挂载 23 个 `mcp__open-lark__*` 工具（inbox/conversations/messages/search/documents/minutes/meetings/people/write_api 等），无 `spatial_*`，与「运行中的是主线插件」一致；这些只读工具可作为 E2E 的主机侧预言机。

---

## 10. 一句话给决策

PR #4304 在**架构上已经做到主 Web/桌面客户端能力的 1:1 可达**（同一前端、同一后端、零后端分叉、16 模块导航桥、搜索/分享/附件/语音/认证桥齐备且新增测试全绿），矩阵中 21/32 项可判同构可用、9 项需适配、1 项（系统推送）缺失、1 项（Electron 外壳）合理裁掉；但「真实 Owner 鉴权 + 最终包 + 真机全路由」的可重复 E2E 尚未跑通，PR 门禁红（主线存量）、Android 无 CI、:3399 无令牌、下载/通知/真机音视频是明确残余缺口。按 §7 P0 五项与 §8 脚本大纲执行一轮带脱敏回执的真机验收后，才可把「PICO 版与主分支 1:1」从代码结论升级为验收结论。

---

## 复核（第二审）

> 复核时间：2026-12-04 04:13–04:20 CST（原文取证窗口 03:55–04:05 之后约 10–25 分钟）。
> 复核方式：独立重跑 `git`/`grep`/`wc`/`curl`/`lsof`/`adb`/`shasum`/`gh` 只读命令，并与 QA 证据 JSON/日志交叉核对。未修改 `/Users/ln/open-lark` 任何文件（复核时该工作树 `git status --short` 为 0 条、HEAD 仍为 `483a1ea5…`），未构建，未对设备做安装/启动/输入/设置类写操作；设备侧仅用 `devices`/`forward --list`/`reverse --list`/`dumpsys package`/`pm path`，外加一次只读 `adb pull` 到 `/tmp` 哈希后即删除。脱敏口径同原文（序列号 `PB3110****`、LAN IP `<private-ip>`）。
>
> 从全文选取 8 条最重要的事实主张逐条重验，判定统计：**✅ 属实 7 ｜ ⚠️ 部分 1 ｜ ❌ 不符 0**。

### R1. PR 身份与 diff 范围（文首比对对象、§0.1）—— ✅ 属实

- `git -C /Users/ln/open-lark rev-parse HEAD` = `483a1ea5a73257102145d3a06dbc7e6183f85bb8`；`origin/main` = `704070045025722ad14081d15aae718fdf27505d`（`fix(conversations): resolve P2P open-chat ids locally and bound group walk (#4308)`）；`git merge-base origin/main HEAD` 恰为 `704070045…`，PR 分支正好站在当前 main 尖。
- `git diff origin/main...HEAD --stat` 末行 = **150 files changed, 23460 insertions(+), 84 deletions(-)**，与原文逐字一致；`--name-only` 计数 150。
- diff 文件清单中 `^src/server/` 命中数 = **0**（零后端改动）；无任何 i18n/locale 路径文件；`--diff-filter=A` 且 `.kt` 的新增文件 = **37**；`git ls-tree -r origin/main --name-only | grep -c '^android/'` = **0**。
- `gh pr view 4304 --repo nwverse/open-lark` 实时返回：state=OPEN、isDraft=false、mergeable=MERGEABLE、mergeStateStatus=UNSTABLE、reviewDecision 为空、headRefOid=`483a1ea5…`，与文首 PR 元数据一致。

### R2. 5 个一级 Tab + 16 个命令面板模块直达 + CSS 默认隐藏 Web 轨（§0.3、§2.2）—— ✅ 属实

- `android/spacepro/app/src/main/kotlin/com/nwverse/openlark/spacepro/model/SpatialModels.kt:3-33` 五个 `SpatialTab` 及路由/子路由与原文映射逐行一致：Messenger→`/messenger`；DocsWiki→`/documents`（子路由 `/documents/wiki`、`/bitable`）；CalendarMeetings→`/calendar`（`/meetings`、`/minutes`）；MailTasks→`/mail`（`/tasks`、`/okr`、`/approval`）；OlkAgent→`/ai-workspace`（`/agent`）。默认主机常量在 `:118-121`（`http://127.0.0.1:3333`、`http://127.0.0.1:8081`、`ws://127.0.0.1:9488/ws/captions`、总线端口 3399）。
- `ui/SpatialCommandPaletteSheet.kt:59-76` 的 `MAIN_BRANCH_MODULES` 恰为 **16** 条，路径清单与原文完全相同（`/messenger /documents /documents/wiki /bitable /calendar /meetings /minutes /mail /tasks /okr /approval /contacts /moments /workplace /ai-workspace /settings`）；`:157-207` 四个 2×2 磁贴（收件箱摘要、全局搜索、会议简报、上下文采集）在位。
- `src/client/styles/spatial-mode.css` 实测 **304 行**；`:202-210` 注释「Native ornaments provide navigation in the headset. Keep the web rail available via Shortcuts.」与规则 `html[data-spacepro-shell="1"]:not([data-spacepro-rail="open"]) .global-nav { display: none !important; }` 在位。
- `android/spacepro/app/build.gradle.kts:10` 为 `assets.srcDir(rootProject.file("../../src/client/styles"))`（`:9` 注释说明即使连旧主线服务器也打包同一套样式）；`package.json` diff 仅新增 `@webspatial/core-sdk` 与 `@webspatial/react-sdk` 各 `2.0.0` 两行；三份 `app.webmanifest`（`public/`、`src/client/public/`、`plugins/open-lark/server/`）均在 diff 清单中。

### R3. 原生 Kotlin API 只是子集、不是第二套客户端（§0.4、§2.3）—— ✅ 属实（一处引用精度备注）

- 行数实测与原文一致：`network/OpenLarkApiClient.kt` **901** 行、`state/SpatialWorkspaceStore.kt` **1476** 行、`agent/SpatialEffectsBusServer.kt` **682** 行、`ui/OpenLarkAuthSheet.kt` **605** 行、`scripts/spacepro-provision-local.sh` **385** 行。
- `sendReply`（定义于 `OpenLarkApiClient.kt:386`）在 `app/src` 内唯一引用点是测试 `app/src/test/kotlin/com/nwverse/openlark/spacepro/OpenLarkApiClientTest.kt:95`；`fetchThreadMessages`（定义 `:372`）与 `openEventsStream`（定义 `:439`）在整个 `app/src` 内**除定义外零引用**（测试中也未出现）。三者在 `app/src/main` 均无 UI 或 Store 调用方——原文「线程读取、`sendReply`、实时 WS 在当前 head 没有任何生产 UI 调用方」的核心结论成立。
- 原生数据 API 的生产调用仅出现在 `SpatialWorkspaceStore.runQuickCommand`（`:1024` 起）：`fetchFocusInbox` 在 `:1044`（收件箱简报）、`fetchMeetings`+`fetchCalendarWeek` 在 `:1082-1083`（会议简报）、`fetchFocusInbox`+`fetchDocs` 在 `:1115-1116`（上下文采集），即原文所称只驱动命令面板 3 个简报指令。
- 精度备注：§0.4 括号「全树 grep 仅测试引用 `OpenLarkApiClientTest.kt:95`」字面只覆盖 `sendReply`；对线程读取与实时 WS 流更准确的表述是「无任何调用方（含测试）」。不影响架构结论。
- `app/src/test` 下 `@Test` 注解计数 = **44**（11 个 Kotlin 测试文件，其中 `LoopbackTestHttpServer.kt` 为假服务器辅助类），与 `verification.json.jvmTests=44` 及 QA 文档「Android 单测 44 项」一致。

### R4. 四条真实认证路径与秘密处理链（§0.5、§4.2–4.3）—— ✅ 属实

- `network/SecureOpenLarkStore.kt:76-121`：`AndroidKeyStoreAesGcmCipher`（类声明 `:79`）经 `getOrCreateKey()` 取 `AndroidKeyStore` 密钥（常量 `:118`），加密 `:101`、解密在 `:109-112` 使用 `Cipher.DECRYPT_MODE` + `GCMParameterSpec(GCM_TAG_BITS, iv)`，确为 AndroidKeyStore 支撑的 AES-256-GCM。
- `network/OpenLarkCookieBridge.kt`：`CookieManager.getInstance()` 并 `setAcceptCookie(true)`（`:18-19`）；`installOwnerSessionCookie` 定义于 `:161`，内部调用 `applyToWebView`（`:199`）把 Cookie 写入 WebView CookieManager，同时经 OkHttp CookieJar 共享（文件头注释 `:72` 列明 KeyStore + OkHttp + WebView 三处）。
- `state/SpatialWorkspaceStore.kt:479-493` `consumeStagedSecretFile` 在 `finally` 中按文件长度（上限 64KiB）`writeBytes(ByteArray(len))` 零填充后 `delete()`，「暂存文件读后零填充删除」属实。
- `scripts/spacepro-provision-local.sh`：端口常量 `OWNER_PORT=3333 AGENT_PORT=8081 HOLOVOICE_PORT=9488 BUS_LOCAL_PORT=13399 BUS_DEVICE_PORT=3399`（`:15-19`）；四种秘密来源 `--cookie-stdin`/`--cookie-fd <N>`/`--cookie-env [VAR]`（默认 `OPEN_LARK_OWNER_COOKIE`）/`--debug-login-token-file <f>`（帮助 `:49-52`，解析 `:87-105`）齐备；`APP_PACKAGE`/`APP_ACTIVITY`/`ACTION_PROVISION`/`STAGED_COOKIE_REL`（`:7-11`）与原文一致。
- `AndroidManifest.xml:50-64` 注册 `openlark://auth`、`openlark://pair`、`openlark://open`（均 BROWSABLE）及裸 `openlark` scheme catch-all；`:43-48` 注册 `ACTION_SEND` + `text/plain`；`:5-8` 仅声明 INTERNET/ACCESS_NETWORK_STATE/RECORD_AUDIO/MODIFY_AUDIO_SETTINGS，全 Manifest 无 `POST_NOTIFICATIONS`。

### R5. 认证验证头号缺口：最终包哈希链与合成 QA 边界（§0.6、§4.5）—— ✅ 属实，附一项重要更新

- 哈希链三处一致：本机构建产物 `/Users/ln/open-lark/android/spacepro/app/build/outputs/apk/debug/app-debug.apk` 与 QA 副本 `/Users/ln/Downloads/PICO-XR-QA-2026-12-04/OpenLark/Daily/OpenLark-search-final.apk` 的 SHA-256 均为 `f77b4b201dcc245e338b44a52bfac342045850d1720061ecf4a0d884e1ee74fe`（35,522,377 字节），与 `verification.json.apkSHA256` 相同；源文件 `android/spacepro/app/src/main/res/raw/openlark_text_share.js` 的 SHA-256 = `f800f9b231865b92b5d7806ea3b0b76a8835954a33a9ba935d29375bcc1d1df6`，与 `verification.json.packageResources.res/raw/openlark_text_share.js` 逐字相同，证明包内桥接脚本就是 PR head 源码。
- `verification.json` 实测关键字段与原文引用一致：`headsetInstallation = "queued, last hardware-confirmed APK 2b935378"`、baseline `2b935378a4cba53a73b8f04add9407d49313dabaf07a2169378684b3617e6be7`、`signerSHA256 = 98b0045e5836870d630111a290632ea4ac45b9b1941e27e561d8698a701806b5`、`webFocusedTests = 68`、`jvmTests = 44`、品牌资源逐字节比对 9 项。
- QA 边界证据属实：`/Users/ln/Downloads/PICO-XR-QA-2026-12-04/产品评审/OpenLark日用.md:32` 原文为「两阶段共计 **12,571** 个 API 请求，含轮询，发送、转发和上传请求合计 **0**」；`/Users/ln/Downloads/PICO-XR-QA-2026-12-04/OpenLark/Synthetic/1a143f3b-final.json` 中 `cases.requests.send/forward/upload` 均为 `0`、`passed=true`、`noExternalSendForwardUploadOrLeak=true`。
- **重要更新（闭环原文 §4.5 的「队列差」悬念）**：复核时对 USB 设备（序列号 `PB3110****`）执行只读 `pm path` 并 `adb pull` 当前 `base.apk` 到 `/tmp` 计算哈希，结果为 `f77b4b201dcc245e338b44a52bfac342045850d1720061ecf4a0d884e1ee74fe`、大小 35,522,377 字节——**设备当前已安装的就是最终 head 包**（临时拉取文件已删除）。结合 `dumpsys package` 的 `lastUpdateTime=2026-12-04 03:47:09`、`versionName=0.1.0/versionCode=1`，可判定 03:47 的安装即最终包；`verification.json`（03:06 生成）的 "queued" 是当时状态。原文 P0-1 的剩余动作因此收敛为：在该已装机的 `f77b4b20…` 包上跑通真实 Owner 认证 E2E 与佩戴级硬件确认（QA 记录中 last hardware-confirmed 仍为旧包 `2b935378`），「最终包未上设备」的不确定性已消除。

### R6. CI 红项归因与「PR 新增测试全绿」（§0.9、§7 P0-4、§9）—— ⚠️ 部分（主结论完全成立，一处计数口径不准）

- 保存的 CI 日志 `/tmp/ol-ci-47179835531.log` 实测 **76,755 行**；汇总数字与原文一致：Test 作业 `Test Files 7 failed | 3204 passed | 6 skipped (3217)`、`Tests 20 failed | 42980 passed | 9 expected fail | 93 skipped | 13 todo (43115)`；Browser tests `Test Files 1 failed | 310 passed (311)`、`Tests 2 failed | 2214 passed | 1 skipped (2217)`；Style guards `5 passed (5)` 文件 / `189 passed` 用例。
- 失败清单以 QA 侧 `/Users/ln/Downloads/PICO-XR-QA-2026-12-04/OpenLark/Daily/ci-final.json` 的 22 条 `currentFailureLabels` 为准，与原文枚举逐项对应：`i18n-active-features` **14** 个语言键（de-DE、es-ES、fr-FR、hi-IN、id-ID、it-IT、ja-JP、ko-KR、pt-BR、ru-RU、th-TH、vi-VN、zh-HK、zh-TW）、chunk-reload-composer 1、document-no-access 1、front-proxy-sign-in 1、i18n-bundles 1、i18n-hi-in-complete 1、request-hook-chain 1、docx-sheet-inline-browser 2。8 个失败文件逐一与 `git diff origin/main...HEAD --name-only` 求交，**交集为空**；`ci-final.json` 另载 `newFailures: []`、`alsoFailedOnPreviousHead: 22`、`alsoIndependentlyFailedOnExactHistoricalMain: 21`（仅 docx-sheet 1 项无精确历史 main 对照），显著支持「红项均为主线存量、PR 零新增失败」的归因。
- PR 相关 TS 测试在该 run 中全部 ✓，日志实测用例数：`plugins/open-lark/test/spatial-effects.test.ts` 13、`test/client/spatial-mode.test.tsx` 9、`test/client/spatial-boot.test.ts` 1、`test/client/spatial-workspace-search.test.ts` 6、`test/scripts/spacepro-provision-local.test.ts` 8、`test/client/toaster-entry.test.tsx` 3、`test/client/b5-pwa-share.test.tsx` 22、`test/client/overlay-scrollbar.test.ts` 9。
- **与字面表述不符的一处**：§0.9 称「CI 日志中 PR 新增 **8 个测试文件**共 **71** 个用例全 ✓」。按 `git diff origin/main...HEAD --diff-filter=A`，PR **新增的 TS 测试文件是 6 个**（spatial-effects、spatial-boot、spatial-mode、spatial-workspace-search、toaster-entry、spacepro-provision-local，合计 40 例）；「8 文件 / 71 例」只有把 PR **修改**的两个既有 PICO 相关测试 `b5-pwa-share.test.tsx`（22 例，状态 M）与 `overlay-scrollbar.test.ts`（9 例，状态 M）计入才成立（6+2=8 文件，40+22+9=71 例）。建议订正为「PR 新增 6 个 TS 测试文件 40 例全绿；连同 PR 改动的 b5-pwa-share、overlay-scrollbar 共 8 个相关测试文件 71 例全绿」。CI 归因与「新增测试全绿」的核心主张不受影响。
- 「Android 工程无任何 CI」属实：`.github/workflows/` 共 5 个 workflow（binary.yml、ci.yml、docker-build-and-pack.yml、ghcr-image.yml、test-and-release.yml），`grep -ilE 'spacepro|android|gradle'` 退出码 1（无命中）。
- 版本漂移属实：`android/spacepro/app/build.gradle.kts:19-20` 为 `versionCode = 1` / `versionName = "0.1.0"`（`:13` compileSdk 35、`:17` minSdk 32、`:18` targetSdk 35）；`OpenLarkApiClient.kt:601` 为 `const val SPACEPRO_VERSION = "0.2.0"`；`android/spacepro/vibelab.yaml` 版本块起于 `:31`（`version:`），`name: V0.2.0` 实际在 **`:32`**（原文引 `vibelab.yaml:31`，差一行）；根 `README.md` `grep -ci pico` 输出 **0**。

### R7. 当前本机运行态是主线版本而非 PR 代码（§0.7）—— ✅ 属实

- `lsof -nP -iTCP:3333 -iTCP:8081 -iTCP:13399 -iTCP:9488 -sTCP:LISTEN`：`:3333` 与 `:8081` 均由 node **PID 38514** 监听（进程启动 Wed Dec 2 09:06:56 2026，命令行 `/Users/ln/.local/share/mise/installs/node/26.13.1/bin/node --max-semi-space-size=16 /Users/ln/Developer/open-lark/dist/backend/server/main.js`）；`lsof -p 38514` 的 cwd = `/Users/ln/Developer/open-lark`；`:9488` 由 `holovoice` PID **78037** 在 IPv6 `*:9488` 监听；**:13399 无监听进程**。
- `curl -s http://127.0.0.1:3333/api/version` = `{"version":"2026-12-02T01:06:45.353Z","minClientVersion":"2026-10-22T01:27:27.000Z"}`；`/api/owner-auth/status` = `{"authenticated":false,"configured":true,"enabled":true,"mode":"password"}`，均与原文逐字一致。
- `git -C /Users/ln/Developer/open-lark rev-parse HEAD` = `079e93d4f0839ba764e1dc434daf44ec55bc8391`（`fix(wiki,guest): recover restricted recent wiki spaces and allow missing read-only routes (#4289)`），即原文所称 `079e93d4` 主线线；进程启动时刻 2026-12-02 09:06:56 CST（= 01:06:56 UTC）与版本戳 `01:06:45.353Z` 相差 11 秒，自洽。
- 全局 `olk` 为 `/Users/ln/.local/bin/olk`（72 字节、权限 700 的 wrapper），内容仅 `#!/bin/sh` + `exec /Users/ln/.local/libexec/open-lark/fleet-client olk "$@"`；`olk --version` 输出 `{"version":"0.3.0"}`；`olk spatial --help` 返回 `{"error":{"code":"USAGE","message":"Unknown command \"spatial\"",...}}`。PR 产物 `node /Users/ln/open-lark/plugins/open-lark/server/olk.mjs spatial --help` 正常列出 **7 个子命令**（status、briefing、spotlight、toast、approval、navigate、clear）。`plugins/open-lark/src/olk/spatial-command.ts` 实测 426 行、`src/spatial-effects.ts` 334 行；`server/olk.mjs` 全文件 11,221 行，但 PR 对该编译产物的 diff 恰为 `+477` 行（`git diff --stat` 显示 `olk.mjs | 477 ++++`）——原文「`server/olk.mjs`（477 行）」应理解为本次新增行数而非文件总行数。
- 本复核会话实际挂载的 `mcp__open-lark__*` 工具恰为 **23 个**（connection_status、get_attachment、get_conversation_brief、get_inbox、get_meeting_insights、get_message、get_message_context、harvest_context、list_conversations、list_meetings、list_recent_documents、read_api、read_chat_file、read_context、read_document、read_document_attachment、read_minutes、reply_to_message、search_document_page、search_message_page、search_messages、search_people、write_api），无 `spatial_*`；PR 侧 `plugins/open-lark/src/main.ts:238-242` 注册 5 个 `spatial_*` 工具，`:451` `...(spatialToolsetExplicitlyListed ? [] : SPATIAL_TOOL_NAMES)` 证实默认隐藏、需 toolset 显式含 `spatial`。

### R8. ADB 隧道现状与总线/平台安全硬伤（§0.8、§0.10、§5、§6）—— ✅ 属实（一处时间漂移备注）

- `adb devices` 三台 transport 在线：USB 设备序列号 `PB3110****`（完整序列号已按口径脱敏）、无线回环 `127.0.0.1:15555`、LAN 设备 `<private-ip>:5555`。
- 三台 transport 的 `adb reverse --list` 均只有 `host-23 tcp:9499 tcp:24997`（与原文 USB 实测 `tcp:9499 tcp:24997` 一致）；无 `tcp:3333/8081/9488` reverse。`adb forward --list` 中无 `13399 tcp:3399`，也无 3333/8081/9488 相关转发；主机 `:13399` 无监听——「PR 文档隧道未按接线」的判断在复核时刻仍成立。
- `adb shell dumpsys package com.nwverse.openlark.spacepro`（USB 序列号）：`versionCode=1 minSdk=32 targetSdk=35`、`versionName=0.1.0`、`lastUpdateTime=2026-12-04 03:47:09`、`firstInstallTime=2026-12-03 11:41:03`，与原文一致；结合 R5 的装机 APK 哈希，该 03:47 更新即最终 head 包。
- 时间漂移备注：复核时（04:14）`adb forward --list` 比原文快照多一条 USB 侧 `PB3110**** tcp:2222 tcp:2222`（其他项目的映射，与 OpenLark/PR 隧道无关）；原文 §0.8「`adb forward --list` 只有 `127.0.0.1:15555 tcp:24998 tcp:9498`」是其取证时刻的准确快照，实质结论（无 3333/8081/9488/13399 接线）不变。
- 总线无鉴权与 CORS 反射属实：`agent/SpatialEffectsBusServer.kt:136-138` 注释「Strictly bind loopback 127.0.0.1 only」并以 `InetAddress.getByName("127.0.0.1")` 构造 `ServerSocket`；`appendLoopbackCors`（约 `:538-546`）对非空且以 `http://127.0.0.1` 或 `http://localhost` 开头的 Origin 原样反射 `Access-Control-Allow-Origin`；全文件 grep `token|Authorization|bearer|apikey|api_key` 无任何业务命中，即总线无令牌/鉴权校验，§6 P0 安全项成立。
- 平台缺口 grep（范围 `android/spacepro/app/src/main`，`--include='*.kt'`）全部为空：`NotificationManager`/`NotificationChannel` 零命中（系统级通知缺失）；`DownloadListener`/`setDownloadListener` 零命中（网页下载无原生消费者）；`setWebContentsDebuggingEnabled` 零命中（真机 CDP 默认不可用）。
- 旁证能力全集计数：`/Users/ln/open-lark/src/server/routes/` 恰 **256** 个 `.ts` 路由模块（与 §1.1「256 个路由模块」一致；其中 `mail-*` 17、`calendar-*` 14、`approval-*` 7、`task-*` 11，原文「约 20/约 10」为约数）；`git show origin/main:src/client/features/messenger/product-rail.tsx` 的 `products` 数组（`:155-175`）恰 17 项，与 §0.2 的 32 项矩阵及 21/9/1/1 分档逐行自洽（#14 扫码判同构、CA applink 判需适配，故 21 同构含 #14 主判定）。

### 复核总结

- 8 条最重要主张中 **7 条 ✅ 属实、1 条 ⚠️ 部分（R6 的测试文件计数口径）、0 条 ❌ 不符**。原文的主干结论——PR 以「实时 WebView 加载未改动的主仓前端 + 同一后端」实现架构级 1:1 可达（150 文件/+23,460/-84、零 `src/server/` 改动、main 上无 `android/`）、5 Tab+16 模块桥+CSS 注入导航完备、原生 Kotlin 子集不构成第二客户端、认证四路径与秘密处理链代码齐备、CI 22 个红项全部落在 PR 未触碰的主线测试且 PR 新增测试全绿、当前主机跑的是 `079e93d4` 主线服务与全局 olk 0.3.0、设备隧道未接线、:3399 总线无鉴权且通知/下载/CDP 桥缺失——均经独立命令复现。
- 建议回写原文的两点更新：(1) R5：设备当前已安装并经 SHA-256 证明为最终 head 包 `f77b4b20…e74fe`（03:47 的 `lastUpdateTime` 即该包），§4.5/§7 P0-1 的「最终包队列差」可关闭，剩余唯一硬门槛是该包上的真实 Owner 认证 E2E 与佩戴确认；(2) R6：把「新增 8 个测试文件 71 例」订正为「新增 6 个 TS 测试文件 40 例；含 2 个改动的相关测试共 8 文件 71 例」，并把 `vibelab.yaml` 版本行号改为 `:32`。
- 本次第二审遵守只读约束：未重跑 Gradle/Vitest（Kotlin 44 测试通过状态沿用 QA `verification.json` 与 QA 文档记录，未在本会话重新执行）；所有运行态/设备态数字为 2026-12-04 04:13–04:20 的瞬时实测，ADB 转发等易变态可能随后续操作变化。
