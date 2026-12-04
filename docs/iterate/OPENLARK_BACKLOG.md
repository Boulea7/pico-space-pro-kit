# OpenLark XR（PICO Space Pro）可直接开工待办清单

- 生成日期：2026-12-04
- 来源：只读侦察四份合并稿——架构与构建现状（arch）、界面与交互评审（ux）、功能对齐（parity）、发布与验收就绪度（release）；未运行 adb、未安装、未推送、未调用写接口。
- 证据锚点：OpenLark XR 仓特性分支 `feat/pico-space-pro-spatial-client` HEAD `483a1ea`（工作树干净）；主仓参照 `main@079e93d4`（本机日常服务运行版本）。
- 路径约定：下文代码路径均相对于 OpenLark XR 仓根目录；本机绝对路径、私有 QA 目录、意图地图原文、设备摘要与内部记录一律不写入本公开文档，需要时标注「见私有笔记」。
- 编号约定：需求编号（B0.3/B0.6/B3.1/B3.2/B4.1、DoD-3/5/8/9、I1/I2/I9、X7/X9/X11/X12/X14/X24、C3/C4、H1、E2、G4/G11、J7、R3/R7、Top13）来自私有意图地图，释义见私有笔记；T 编号为本清单任务。
- 并行约定：A–F 六个分区文件范围互不重叠，可各建一个 git worktree 同时开工；跨分区契约在任务行与第三节注明，合并顺序见第五节。

## 一、现状一页纸

### 1. 做到哪了

- 架构方向正确且已落地：XR 端是「空间 WebView 壳 + 活的主仓前端」。`android/spacepro` 是独立 Gradle 工程（Kotlin 2.1.20、AGP 8.13.2、Gradle 8.13 wrapper、Compose、PICO Spatial BOM 6.3.4；compile/target SDK 35、minSdk 32、仅 arm64-v8a、Java 11、16KB 对齐打包），`app/src` 共 37 个 Kotlin 文件（约 10.1k 主源行 + 11 测试文件）。WebView 加载同版 OpenLark 工作台，注入 APK 自带空间样式表与两段原生 JS 桥；消息、文档/知识库、多维表格、云盘、日历、会议、妙记、邮件、任务、OKR、审批、通讯录、公司圈、工作台、AI 工作台等能力随主仓权限 1:1 继承，符合 X14「复用主仓、不重复造轮子」。
- 构建与测试本机可复现：JDK21（mise temurin-21）下 `./gradlew :app:testDebugUnitTest --rerun-tasks --offline` BUILD SUCCESSFUL，10 个测试类 44 用例 0 failures/0 errors；分支 TS 定向测试抽跑通过（空间搜索 6/6、空间特效与 PWA 分享合计 35/35）；lint 0 error / 48 warnings；已有 debug APK（约 34M）与未签名 release APK（约 26M）；最终 HEAD 包已在头显原位安装，设备 base.apk 摘要读回一致、同签名、默认启动器解析正常、热状态稳定。
- 用户点名事项大多已有代码与证据：官方登录四路径（飞书扫码轮询、桌面 PKCE 回调 `openlark://auth`、Owner 密码/TOTP、Web 原登录页）；Cookie 与密钥用 AndroidKeyStore AES-256-GCM 加密；本机鉴权注入走 stdin/fd → 应用私有缓存临时文件 → 加密入库并即焚，满足 C3「凭据不进对话/日志/截图/提交」；品牌图标已替换为官方同源资源且 9 项品牌资源逐字节一致；聊天附件选入（SAF、视频多选确认）与系统分享文本进草稿已实现并有测试。
- Agent 空间面代码齐备：头显内手写回环 HTTP/1.1 + RFC6455 WS 效果总线，6 类指令（briefing/spotlight/toast/approval_gate/navigate/clear）；Mac 侧零依赖 TS 客户端、`olk spatial` 命令树、5 个 `spatial_*` MCP 工具（受工具集开关控制）、专项测试约 1279 行；文档含协议与使用路径。
- XR 交互有真实实现：主 DefaultWindowContainer（1280×780dp）与 detached WindowContainer（760×720dp）双窗、两个 WebView 共享 CookieManager、撕窗列表有界（takeLast(6)）、WebView 销毁完整释放；特效叠加层含简报卡 yaw 偏移、toast 抬升、审批门 Z 轴捏合确认、聚光灯 rim；6DoF 手柄 Y/B 返回分层拦截；16kHz PCM + 硬件 AEC/NS 听写控制器与回声防护策略；HoloVoice 字幕客户端已解析方位角/距离字段；中英双语 strings 齐全。
- 安全基线克制：Manifest 仅 INTERNET、ACCESS_NETWORK_STATE、RECORD_AUDIO、MODIFY_AUDIO_SETTINGS，眼动 headtracking feature `required=false`；无存储权限（选文件走 SAF）；网络安全配置全局禁明文、仅回环域放行 cleartext；WebView 权限按同源授予；`allowBackup=false`；主源 Kotlin 无 `android.util.Log`/`println`。
- 发布协作面：包名/namespace/applicationId 均为 `com.nwverse.openlark.spacepro`，三语应用名均为 OpenLark；PR #4304 开放、非草稿、MERGEABLE，规模 150 文件 +23460/-84，零评审；其 Linux 检查红灯经逐项比对为 21/22 项在干净主线同参数复现、1 项为历史用例，本 PR `newFailures=[]`；本地、远端分支、PR head 三者同一 SHA。

### 2. 哪里不行（按严重度）

1. Agent 面「代码在分支、环境没接通」：本机日常 `olk` 启动器指向主仓运行树，`olk spatial --help` 返回 Unknown command，主仓无 `spatial-command.ts`，本会话挂载的 MCP 只有 23 个主仓工具、无 `spatial_*`；分支插件未构建安装到日常环境、Mac 服务未重启、回环隧道与 adb forward 未建立，真实 Agent 用不到 B3.2/Top13 成果。
2. 「找群聊/发消息」主路径被藏且有死代码：空间 CSS 默认 `display:none!important` 隐藏全量网页产品栏并改单列；原生 TabBar 仅 5 个分组（消息/文档知识库/日程会议/邮件待办/olk 智能体），主仓产品栏 17 个产品中约 10 个（会议、妙记、多维表格、待办、OKR、审批、通讯录、公司圈、工作台、设置等）只能在命令面板 maxHeight 660 的滚动 FlowRow 里点；`OpenLarkApiClient` 的 `fetchThreadMessages`/`sendReply`/`openEventsStream` 在主源无任何调用方；真实发送/回复/表情/转发全靠 Web composer，但壳未把该路径做成一等入口（对应 B3.1、X12「没摸清核心功能」、用户点名）。
3. 两个壳层闭环缺失：聊天附件「下载/保存到设备」无 `DownloadListener`/DownloadManager/MediaStore，网页下载链接不落盘（选入侧完整，QA 文档自认缺口）；语音听写的 `onPcmCaptured` 未传入 Store 构造的控制器，30s 有界 PCM 缓冲结束即丢弃，转写文本只来自可选 HoloVoice WS 且客户端无自动重连，脱离 9488 守护进程时实际只有 RMS 音量表，而 vibelab 把「听写直填 composer」标为已具备。
4. 视觉标准未达成：可见画面是「近不透明纯白/浅灰平面卡 + 轻投影」塞进矩形窗；注入 CSS 玻璃变量为 90–98% 不透明白且无 backdrop-filter，原生玻璃面为近不透明填充 + 8dp shadow + 1dp 渐变边，无模糊/折射/光照；仅网页 chat-header/composer 有 `blur(16px)`。对照用户标准（大厂产品、纯白液态玻璃、无黑边、要打光、真机视觉验收：I1/I2/I9、X11）差距明显；底部工具栏白色 12% 透明、按钮底 65% 透明浅灰在强制纯白 WebView 上对比不足，状态点仅 9dp。
5. 真机验收缺口：10 张评审录图全部是隔离 Ego/Chromium 加载同版前端 + 合成夹具的 2D 渲染（两阶段 12,571 个请求中发送/转发/上传为 0），原生 TabBar/Toolbar/登录 sheet/命令面板/特效叠加层零实机截图；最终包安装回执 `deviceUIStarted=false`、`foregroundApplicationTested=false`，挂起升级后登录与 `/messenger`、系统分享取消路径、SAF 选公开测试文件、启动器立体 artwork 四项；眼动命中率、控制器舒适度、佩戴视觉、冷启、连续 30 分钟多窗无崩溃（参赛硬指标 DoD-8/H1/C4）无证据；真实企业权限与多账号互访未测。
6. 发行要件基本全缺：版本双轨（Gradle `versionCode=1`/`versionName=0.1.0` vs vibelab `V0.2.0`，且 vibelab `app.id` 未填）；release 块无 signingConfig、仓内无 keystore，设备已验包是 Debug 签名；全仓无 OpenLark 专用双语隐私政策/用户协议与公开 URL，缺商店审核所需数据清单；商店图文/视频为零（`videos: []`、`android/spacepro/assets` 目录不存在，2560×1440 等素材被 .gitignore 排除）；开发者账号、发行主体、长期签名、付款与参赛合规（R3/R7）均未办理；PR 零评审、正文锚定旧提交 `da91bf7a` 与旧 APK、未收录最后两个搜索/返回修复；根 README 与 docs/README 无 PICO 文档入口；Android 构建/单测/lint 不在任何 GitHub workflow；默认 shell JDK25 下同一构建 5 秒失败（Gradle 8.13 内置 Kotlin 脚本编译器无法解析 Java 25 的四段版本串），工程无 JDK 钉版。
7. 安全与生命周期债：效果总线严格绑回环、CORS 限回环 Origin，但 HTTP/WS 路由无 token/签名校验——头显上其他应用、Mac 侧经 `adb forward` 的任意进程均可下发指令，伪造简报/审批卡或触发导航；审批门禁只是本地 UI 同意，与 MCP 写操作无密码学绑定；`SpatialWorkspaceStore.shutdown()` 主源无调用方，总线/WS/录音随进程存活，缺与窗口生命周期的显式解绑。
8. XR 差异化停留在元数据/数据模型：vibelab 声明 hand_tracking/eye_tracking/mixed_reality/controller_support 但 Manifest 未声明跟踪权限、Gradle 只依赖 spatial core/foundation/ui、全 Kotlin 树无手眼/MR API；撕窗实际触发是工具栏按钮与 `window.open` 拦截，并非宣称的「1-Pinch」手势；`CaptionEntry` 已有方位/距离字段、客户端已解析，但字幕只渲染底部居中 ribbon；特效提示音是 `ToneGenerator` 单声道蜂鸣而非 3D 空间声；首启无宿主发现/配对/扫码，独立头显须先在 Mac 跑 provision 脚本或手填主机地址（默认写死回环端口），与 DoD-3「第一次进入就会用」、X9、B0.3 有差距；XR 仓 `docs/` 无 visionOS 迁移设计文档（B0.6/G4/G11，调研在私有 kit 笔记）。

### 3. 用户明确不满意/点名的点与意图地图映射

| 用户声音（归纳） | 意图地图编号 | 对应任务 |
| --- | --- | --- |
| 「找群聊」没有直达入口，绕 | B3.1、X12 | T02、T03、T15 |
| 「交互、发消息」要在头显里顺 | B3.1、X7 | T03、T17、T19、T21 |
| 「CLI、MCP」空间能力要在真实 Agent 环境可用 | B3.2、Top13 | T01、T24、T25 |
| 官方登录要和主分支同款、主路径清楚 | 登录对齐、C3 | T05 |
| 要大厂级纯白液态玻璃、无黑边、要打光 | I1、I2、DoD-5 | T06、T07 |
| 要真机视觉与交互验收，不能只看浏览器截图 | I9、X11、DoD-8/9 | T08、T37 |
| 附件能选入，也要能保存到设备 | 功能闭环（G4） | T04 |
| 第一次进入就会用 | DoD-3、X9、B0.3 | T27、T28、T29 |
| 比赛提交与 30 分钟稳定性是硬指标 | H1、C4、DoD-8、截止时间 | T08、T09、T31、第四节 |
| 提交前签名/隐私/账号/合规必须齐备 | R3、R7、商店要求 | T09、T10、T37、第四节 |

## 二、待办表

优先级：P0＝提交/演示前必须闭合或用户点名的核心承诺；P1＝对齐主仓体验与工程门禁；P2＝空间差异化与打磨。工作量：S≤0.5 人日、M≈1–3 人日、L≥3 人日（含自测）。需求编号对应私有意图地图，释义见私有笔记。

| 编号 | 标题 | 优先级 | 工作量 | 对应需求编号 | 涉及的目录或文件（相对 OpenLark XR 仓根） | 工作分区 | 验收方式（测试/截图） | 是否需要真机 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| T01 | 构建并接通空间 CLI/MCP/TS SDK：分支插件构建、隔离前缀安装验证、`olk spatial` 与 5 个 `spatial_*` 工具可见可用 | P0 | M | B3.2、Top13、D5 | `plugins/open-lark/src/olk/spatial-command.ts`、`src/main.ts`、`src/spatial-effects.ts`、`test/spatial-effects.test.ts`、`package.json`、构建产物 `plugins/open-lark/server/` | D | `npm run build:plugin` 与 vitest 全绿；隔离安装前缀下 `olk spatial --help` 列出六类指令；MCP 列出 5 个 spatial 工具；协议单测通过；不直接改动日常服务（部署见 U5、T25） | 否（命令面）；端到端随 T08 |
| T02 | 把「找群聊」做成一等导航：TabBar 增 2–3 个高频项、模块启动器常驻第二行、命令面板列全 17 个产品路由 | P0 | M | B3.1、X12、G1 | `android/spacepro/app/src/main/kotlin/com/nwverse/openlark/spacepro/ui/OpenLarkMainWorkspace.kt`、`ui/SpatialCommandPaletteSheet.kt`、`model/SpatialModels.kt`、`app/src/main/res/values/strings.xml`、`values-zh-rCN/strings.xml`、`values-en/strings.xml` | A | 路由/面板条目 JVM 断言覆盖 `/groups`、`/teams`、`/topic-groups`、`/favorites`、`/ai-knowledge`、`/drive` 等全部产品；Ego 合成夹具截图；T08 真机核对入口可达与避让 | 是（布局随 T08） |
| T03 | 显式化消息主路径：命令面板动作重构、发消息/找群/会话入口直达、无支撑按钮与死入口清理 | P0 | M | B3.1、X7、G2 | `ui/SpatialCommandPaletteSheet.kt`、`ui/OpenLarkMainWorkspace.kt`、`res/values*/strings.xml` | A | 面板可一步到达发消息、找群、会话列表、收件箱摘要、会议简报；截图矩阵（主页/面板/窄窗）；既有 44 项单测保持绿 | 是（T08 轮） |
| T04 | 聊天附件「保存到设备」原生闭环：WebView DownloadListener + SAF/MediaStore 保存 + 空间 toast 回执，失败兜底独立空间窗打开 | P0 | M | G4、UX-12、arch#21 | `ui/OpenLarkWebEngine.kt`、新增 `platform/AttachmentSaver.kt`、`app/src/test/kotlin/com/nwverse/openlark/spacepro/platform/AttachmentSaverTest.kt` | A | 新增单测覆盖文件名清洗、目标 URI、回调与失败路径；合成回环触发下载验证落盘与回执截图；T08 完成真实附件保存挂起项 | 是（落盘终验 T08） |
| T05 | 首屏登录主次重排：飞书官方扫码/PKCE 为首要 CTA，Owner 密码/TOTP 收为「自托管/管理员」次级入口；服务地址任意状态完整显示、空态给格式示例；登录 glyph 重绘 | P0 | S-M | 登录对齐、UX-8/9/10、D2 | `ui/OpenLarkAuthSheet.kt`、`res/values/strings.xml`、`values-zh-rCN/strings.xml`、`values-en/strings.xml`、`res/drawable/ic_action_qr.xml`、`res/drawable/ic_action_logout.xml` | A | 登录三态截图（首屏主 CTA、管理员次级 tab、地址有值/空态）；PKCE/Cookie/登录归约既有测试全绿；T08 冷启官方登录路径 | 是（T08） |
| T06 | 液态玻璃视觉基准稿与原生材质升级：真实模糊/折射/顶部反光/环境分层，工具栏实色软底+描边+投影，状态点 12–14dp 带光晕，统一图标栅格与命中区 | P0 | L | I1、I2、DoD-5、UX-2/3/10 | `ui/SpatialPalette.kt`、`ui/OpenLarkMainWorkspace.kt`、`ui/SpatialEffectsOverlay.kt`、`res/drawable/**` | A | 先出视觉基准稿并确认；改后白页/灰页背景工具栏对比截图（真机或 Compose 预览）；玻璃层次与状态点尺寸逐项核对；T08 真机视觉验收 | 是 |
| T07 | 网页侧空间 CSS 玻璃体系升级：backdrop blur、顶部高光、分层透明变量，焦点环改空间化柔和高亮，toast 最大宽度与安全边距 | P1 | M | I1、I2、UX-2/15 | `src/client/styles/spatial-mode.css` | C | Ego 无头截图前后对比（登录/工作台/搜索/分享/窄窗）；样式回归套件保持通过；与 T06 基准一致；T08 真机复核 | 否（真机复核 T08） |
| T08 | 最终包佩戴级真机验收 + 连续 30 分钟多窗稳定性 + 挂起四项闭环 + 实机截图/视频证据 | P0 | L | DoD-8/9、H1、C4、I9、X11、release-16/17/26 | 不改产品代码；验收清单与脱敏记录入私有 QA 目录（见私有笔记），结论回写 PR #4304 与本清单 | F | 真机截图/带空间感视频覆盖首启登录、主工作台、撕窗双窗、命令面板、Agent 审批门；眼动命中率/控制器舒适度记录；冷启；30 分钟无崩溃；挂起四项与附件落盘、断网深层页恢复逐项签认 | 是（必须本人约设备，U4） |
| T09 | 统一版本号与 Vibe Lab 元数据；配置不入库的 release 签名流程；产出正式签名 release 包并读回核验 | P0 | M | release-10/11/12/24、arch#25 | `android/spacepro/app/build.gradle.kts`、`android/spacepro/vibelab.yaml`、`android/spacepro/gradle.properties`、`android/spacepro/.gitignore` | B | versionCode/versionName 与 vibelab 一致（0.1.0 与 V0.2.0 二选一，本人定）；`assembleRelease` 成功；apksigner 校验；仓库零 keystore/密钥；安装读回随 T08 | 是（读回随 T08）；keystore 本人办 U2 |
| T10 | 起草 OpenLark 双语隐私政策与中英文商店字段/审核备注：数据清单、权限用途、第三方 SDK、留存删除、联系方式（主体信息留占位） | P0 | M | release-7/8/9/25、商店合规 | 新增 `docs/store/openlark-privacy.zh.md`、`docs/store/openlark-privacy.en.md`、`docs/store/store-listing.zh.md`、`docs/store/store-listing.en.md`、`docs/store/review-notes.md` | F | 双语逐项对齐；覆盖飞书授权、Cookie/会话与 AndroidKeyStore、麦克风/AEC、自填服务器地址、PICO Spatial SDK；敏感信息扫描无 IP/序列号/主机名/群名/人名/令牌；本人确认并托管 URL（U3） | 否 |
| T11 | PR #4304 收尾：正文同步 HEAD `483a1ea` 与最终包证据、更新旧锚点、补 CI 归因与验证表；根 README 与 docs 索引加入 PICO 文档入口 | P0 | M | release-1/2/3/5/6/28、arch#9/11 | `README.md`、`docs/README.md`、`docs/pico-space-pro.md`；PR 正文/评论为外部写操作 | E | 文档索引可检索且链接有效；PR 正文锚定最终提交与 APK、含主线红灯归因（21 项主线复现、newFailures 为空）；开工时重新拉取 CI 状态；合并/推送需 U6 授权 | 否 |
| T12 | 新增 Android 门禁 CI：JDK21 下跑 spacepro 单测、lint 与 debug 打包，PR 必过 | P1 | M | arch#10、release-4 | 新增 `.github/workflows/android-spacepro.yml`；必要时调整 `android/spacepro/gradle/**` | E | 推送分支后 CI 运行 `:app:testDebugUnitTest`、lint、`assembleDebug` 全绿；44 用例数与 lint 基线（0 error）可核对 | 否 |
| T13 | 钉死 JDK21 工具链，消除默认 JDK25 下 5 秒失败的陷阱；补构建复现说明 | P1 | S | arch#6 | 新增 `android/spacepro/.tool-versions`（或等价钉版）、`android/spacepro/gradle.properties`（仅放可移植配置）；构建说明联动 T11 文档 | B | 分别在默认 JDK25 与 JDK21 下记录构建结果；JDK21 全量强制重跑成功；不写入本机绝对路径 | 否 |
| T14 | 空间 CSS 导航与干扰项抑制：产品栏/侧栏在 shell 下的呈现规则、隐藏 PWA「安装 Open Lark」横幅与桌面通知死引导、toast 最大宽度与安全边距 | P1 | S | UX-4/13/14、G1 | `src/client/styles/spatial-mode.css`（必要时加空间模式门控 TS） | C | Ego 无头截图确认 PWA 横幅消失、通知引导不再裁切、侧栏开关行为正确；样式回归套件通过 | 否（真机复核 T08） |
| T15 | 统一全局搜索面板：合并 10 分类/8 pill/窄栏三下拉三套长相与分类模型；骨架超时降级、图标角标叠印排查、裸图标补标签并扩命中区 | P1 | L | UX-6/17、B3.1 | `src/client/features/search/**`、搜索相关 i18n 与组件（空间门控） | C | 宽/窄三宽度 Ego 截图与 DOM 断言；搜索定向 vitest 全绿；分类集合单一来源；命中区≥60dp 核对 | 否（真机焦点链路 T16/T08） |
| T16 | 搜索原生桥 XR 语境化：键盘提示替换为「凝视移动·捏合选择·B 键返回」；核对眼动/手柄焦点与 B 键返回链路 | P1 | S | UX-7、D6 | `android/spacepro/app/src/main/res/raw/openlark_workspace_search.js`、`ui/OpenLarkWebEngine.kt`（唤起/焦点/返回） | A | 注入后截图文案正确；JVM/JS 桥测试通过；T08 真机验证控制器 B 与眼动焦点 | 是（T08） |
| T17 | 分享「选择会话」弹窗修复：选中态与操作提示、列表底部安全间距不被底栏裁切、焦点环改空间柔和高亮 | P1 | M | UX-15 | `src/client/features/messenger/**`（分享收件人弹窗）、`src/client/styles/spatial-mode.css` | C | 合成夹具截图（选中/未选中/末行）；分享套件 vitest 通过；焦点环截图 | 否（真机手感 T08） |
| T18 | 错误/空结果态重做：重试 + 检查服务地址/连接双动作与轻插画；空结果给最近搜索/常用模块；AI 卡上下布局与按钮命中区 | P1 | M | UX-16 | `src/client/features/**` 错误/空态组件、`src/client/styles/spatial-mode.css` | C | 断网/错误/空结果三态 Ego 截图；窄宽按钮不贴边；相关测试通过 | 否 |
| T19 | 主会话头部与 composer 降噪：头部 chip 收进「更多/群信息」；composer 图标加 tooltip、60dp 命中、按 XR 场景精简；复核 emoji/反应布局 | P1 | M | UX-19、X7 | `src/client/features/messenger/composer.tsx`、聊天头部组件、`src/client/styles/spatial-mode.css` | C | 900×524 与窄窗截图无溢出；图标均有 aria/tooltip；composer 相关测试通过 | 否（真机密度 T08） |
| T20 | 原生通知能力：通知渠道与运行时权限、JS 桥通知回调、通知点击路由到对应会话/空间窗 | P1 | M | G5、UX-14、S6 | `ui/OpenLarkWebEngine.kt`（Bridge 扩展）、新增 `platform/Notifications.kt`、`AndroidManifest.xml`（通知权限）、`app/src/test/.../platform/NotificationsTest.kt` | A | 单测覆盖渠道/权限/路由；合成事件触发原生通知截图；权限拒绝路径不崩溃；T08 真机通知 | 是（T08） |
| T21 | 接线原生事件流：`openEventsStream` → Store → 总线 spotlight/toast 与通知数据流；处置无调用方的消息 API（接线或显式下线防误导） | P1 | M | G2、G5、S6 | `state/SpatialWorkspaceStore.kt`、`network/OpenLarkApiClient.kt`、`agent/SpatialEffectsBusServer.kt`、`app/src/test/kotlin/com/nwverse/openlark/spacepro/{state,network,agent}/**` | B | 合成事件夹具单测：未读/@/审批事件产生对应总线指令与通知流；死代码处置有测试或删除提交；44 项基线保持绿 | 否（端到端 T08） |
| T22 | Web 通知引导在 shell 下走原生桥或移除；桌面 toast 最大宽度/安全边距；Web Notification 权限请求与原生权限对齐 | P1 | S | UX-14、G5 | `src/client/**`（通知引导与权限门控，空间模式）、`src/client/styles/spatial-mode.css` | C | Ego 截图无裁切死路；无桥环境引导不出现；相关 vitest 通过 | 否 |
| T23 | 回环总线应用层鉴权：HTTP/WS 路由加 token/签名校验与来源校验；审批门与写操作密码学绑定；拒绝无凭证指令 | P1 | M | arch#20、S7、C3 | `agent/SpatialEffectsBusServer.kt`、`state/SpatialWorkspaceStore.kt`、`app/src/test/.../agent/SpatialEffectsBusServerTest.kt` | B | 新增鉴权用例：无 token/错 token/跨源被拒、合法 token 通过、审批长轮询绑定；既有总线测试全绿 | 否（真机攻击面抽验 T08） |
| T24 | TS 空间客户端/CLI/MCP 适配总线 token 握手与 `approval_gate --wait` 物理审批协议；只读账号自动 dismissed 行为保持 | P1 | S | arch#20、S7、B3.2 | `plugins/open-lark/src/spatial-effects.ts`、`src/olk/spatial-command.ts`、`plugins/open-lark/test/spatial-effects.test.ts` | D | 专项 vitest 新增鉴权/审批用例全绿；CLI 子命令在隔离环境走通带 token 流程 | 否 |
| T25 | provision 脚本生成并安全注入总线 token（stdin/fd/私有缓存即焚路径不变）；更新 `docs/pico-space-pro.md` 协议与部署章节 | P1 | S | arch#17/20、release-27、C3 | `scripts/spacepro-provision-local.sh`、`docs/pico-space-pro.md` | E | 脚本 shell 语法检查与干跑（不打印任何密钥）；文档命令与 T01/T24 一致；token 不入库/日志/截图 | 否（本人执行注入 U4/U5） |
| T26 | 语音听写链路修复：接通 PCM 回调与缓冲去向、HoloVoice 客户端自动重连与状态提示；守护进程不可用时如实降级（音量表+明确提示）并修正 vibelab/文档宣称 | P1 | M | arch#22、D6、UX-20 | `audio/VoiceDictationController.kt`、`state/SpatialWorkspaceStore.kt`、`network/HoloVoiceCaptionsClient.kt`、`android/spacepro/vibelab.yaml`、`app/src/test/kotlin/com/nwverse/openlark/spacepro/{audio,network}/**` | B | 控制器/重连/降级单测通过；真机语音听写直填 composer 与断守护降级截图/录屏（T08） | 是 |
| T27 | 首启引导与宿主配对 UI：未就绪空态给「连接电脑/扫码配对/手填地址」三条路径与格式示例；配对进度、错误与重试 | P1 | L | G6、DoD-3、X9、B0.3 | `ui/OpenLarkMainWorkspace.kt`（未就绪态）、新增 `ui/OnboardingSheet.kt`、`ui/OpenLarkAuthSheet.kt` 地址区联动、`res/values*/strings.xml` | A | 首启三路径截图；配对成功/失败/超时状态；JVM 归约测试；T08 全新安装首启 | 是（T08） |
| T28 | 配对/连接协议与配置校验：主机地址解析、回环/局域网边界、配置持久化与加密、配对码校验 | P1 | M | G6、B0.3 | `state/SpatialWorkspaceStore.kt`、`network/OpenLarkApiClient.kt`、`network/SecureOpenLarkStore.kt`、`app/src/test/kotlin/com/nwverse/openlark/spacepro/{state,network}/**` | B | 地址解析/校验/加密存储单测；非法地址与超时用例；与 T27 UI 契约一致 | 否 |
| T29 | provision 脚本升级：一键建隧道/注会话之外输出配对码或二维码载荷、支持配对模式；更新首启文档 | P1 | M | G6、arch#14、docs | `scripts/spacepro-provision-local.sh`、`docs/pico-space-pro.md` | E | `bash -n` 与干跑；配对载荷不含凭据；文档步骤可照做；与 T27/T28 联调记录 | 否（真机联调 T08） |
| T30 | 真正接入手部/眼动追踪：声明 OS6 跟踪权限与运行时授权、凝视 dwell 选择、捏合拖拽/缩放、手柄射线与焦点反馈；修正 vibelab 超前声明 | P1 | L | S1、UX-20、IM 手眼要求 | 新增 `ui/spatial/TrackingController.kt` 等、`ui/OpenLarkMainWorkspace.kt`、`AndroidManifest.xml`、`res/values*/strings.xml`、`gradle/libs.versions.toml`（如需） | A | 真机录屏：凝视选中、捏合拖窗、射线反馈；权限拒绝降级；无设备时以接口隔离+单测/编译验证并标注未验 | 是（必须真机） |
| T31 | 多窗口空间工作台增强：多个独立会话/文档/妙记浮窗同屏、窗口管理、窗口边缘捏合撕窗（替代仅按钮触发） | P1 | L | S2、H1、C4、UX-20 | `Main.kt`、`ui/OpenLarkMainWorkspace.kt`、`ui/OpenLarkDetachedWindow.kt`、`ui/SpatialEffectsOverlay.kt` | A | 真机双/多窗截图与录屏；撕窗手势；共享 Cookie 验证；30 分钟多窗稳定性并入 T08 | 是 |
| T32 | 窗口状态模型：多窗列表、位置/尺寸记忆与跨会话恢复、有界策略与销毁清理 | P1 | M | S2、arch#15/23 | `state/SpatialWorkspaceStore.kt`（窗口状态部分）、`app/src/test/.../state/**` | B | 归约/持久化/边界单测；多窗打开关闭不泄漏；与 T31 契约一致 | 否（真机随 T31/T08） |
| T33 | 说话人方位字幕：把已有 azimuth/distance 字段渲染到说话人空间位置，与 HoloVoice 双语字幕联动 | P2 | M | S4、B4.1 | `ui/OpenLarkMainWorkspace.kt`（字幕渲染）、`model/SpatialModels.kt` | A | 合成方位数据截图（左/右/远/近）；解析既有测试保持；真机会议路线抽验 | 是 |
| T34 | 空间音频：总线提示音与审批音换 PICO Spatial Audio 方位化，会议声像预留；与音频路由监测协同防外放/抢麦 | P2 | M | S5、E2、X24 | `agent/SpatialEffectsBusServer.kt`（提示音）、`audio/AndroidAudioRouteMonitor.kt`、`audio/VoiceDictationController.kt` | B | 路由/声像逻辑单测；真机听感与路由切换记录（T08） | 是 |
| T35 | OpenLark 专属 visionOS/空间设计迁移研究文档：移动/平板/桌面迁移路径、liquid glass 材质/动效/层级规范、与现有 CSS+Compose 方案的映射 | P2 | M | G9、B0.6、G4/G11、I1/I2 | 新增 `docs/visionos-migration-design.md`（参考 kit 仓已有研究与私有笔记，只读） | E | 文档评审通过；含可执行的组件/样式映射与验收标准；不引入未核实 API 断言 | 否 |
| T36 | Android instrumentation 冒烟测试：启动、登录 sheet 渲染、WebView 加载合成夹具、总线回环端到端、权限流 | P2 | M | arch#24、测试金字塔 | 新增 `android/spacepro/app/src/androidTest/**` | B | 真机/设备运行 `connectedDebugAndroidTest` 报告；无设备时给出本地运行说明并标未验 | 是 |
| T37 | OpenLark 商店物料与对外演示：2560×1440 横版与 1024×1024 详情图、海报、中英文案、带 VR 实机感交互视频、PR 媒体更新 | P0 | L | release-19/20/22、S8、DoD-9、J7 | 新增 `android/spacepro/assets/**`、`docs/store/**` 媒体、`docs/assets/**`（脱敏截图/视频） | F | 素材尺寸/数量按商店清单校验；视频覆盖核心路径；截图来自 T08 真机而非合成页；品牌资源一致性核对 | 是（素材拍摄依赖 T08/T30/T31） |
| T38 | lint 清理 A 侧：UseKtx、UnusedResources、IconLocation、IntentFilterUniqueDataAttributes 等 UI/资源/Manifest 告警 | P2 | S | arch#7、lint 基线 | `app/src/main/res/**`、`ui/**`、`AndroidManifest.xml`（A 分区文件） | A | `lintDebug` 报告告警数下降且 0 error；资源删除无引用；截图回归 | 否 |
| T39 | lint 清理 B 侧与依赖：NewerVersionAvailable、GradleDependency、核心 Kotlin UseKtx；依赖升级评估 | P2 | S | arch#7 | `gradle/libs.versions.toml`、`app/build.gradle.kts`、`{state,network,agent,audio}/**` | B | lint 报告；44 单测与定向 TS 测试保持绿；升级项有兼容说明 | 否 |
| T40 | Store 生命周期收口：`shutdown()` 幂等实现，取消 Job、停总线/WS/录音、释放作用域；补生命周期测试 | P1 | S | arch#23 | `state/SpatialWorkspaceStore.kt`、`app/src/test/.../state/SpatialWorkspaceStoreTest.kt` | B | 新增 shutdown 单测（资源释放、二次调用安全）；30 分钟稳定性无泄漏佐证 T08 | 否 |
| T41 | 接线 Activity/窗口生命周期：在正确销毁路径调用 Store 收口与 Back 回调注销核对，避免与进程单例冲突 | P1 | S | arch#23 | `LaunchActivity.kt`、`Main.kt`、`ui/OpenLarkMainWorkspace.kt` | A | 配置变更/退出/撕窗关闭路径验证；既有 Back 分层测试；真机反复进出无残留 | 是（T08） |
| T42 | WebSpatial 形态试验场：利用已有 manifest 与 `@webspatial/react-sdk` 验证 MR/空间窗下的玻璃样式与搜索/会话流程，作为 MR 形态对照 | P2 | M | S3、parity-S3 | `public/app.webmanifest`、根 `package.json`（webspatial 依赖）、`src/client/**` 空间门控 | C | 试验构建与截图/录屏；结论回写 T35；不影响默认 Web/Android 路径 | 否（WebSpatial 运行时若需设备另注） |
| T43 | 彩色透视 MR 阅读模式与空间锚点：透视背景下玻璃阅读、简报/审批卡锚定真实房间并跨会话恢复（需 Full Space Stage） | P2 | L | S3、I1/I2 | 新增 `ui/spatial/MrReadingMode.kt`、`ui/SpatialEffectsOverlay.kt`、`model/SpatialModels.kt` | A | 真机 MR 截图/录屏与锚点恢复；无 Full Space 条件时以设计稿+接口隔离交付并标注 | 是 |
| T44 | 自绘线性图标统一栅格重绘与离屏渲染核对；启动器立体悬停/冷启 artwork 真机核对 | P2 | S | UX-10/20、release-16 | `res/drawable/**`、`res/mipmap-xxxhdpi/**`（如替换）、`ui/**` 图标引用 | A | 离屏渲染对比图；登录/工具栏/面板截图；T08 立体 Dock 实拍 | 是（Dock 实拍 T08） |

## 三、工作分区说明（A–F，可 6 个代理并行 worktree）

六个分区的改动文件范围互不重叠。除本清单所在的 kit 协调仓外，所有代码任务都在 OpenLark XR 仓（分支 `feat/pico-space-pro-spatial-client`，HEAD `483a1ea`）内进行：为每个分区各建一个 git worktree，从该 HEAD 切 `work/zone-<x>-<topic>` 分支，代理只在自己的目录范围内改动。下表「范围」均为相对 OpenLark XR 仓根的路径。

| 分区 | 名称 | 目录/文件范围（独占） | 负责任务 |
| --- | --- | --- | --- |
| A | Android 原生界面与交互 | `android/spacepro/app/src/main/kotlin/com/nwverse/openlark/spacepro/ui/**`、`model/**`、`platform/**`、根包 `Main.kt`/`LaunchActivity.kt` 等（不含 state/network/agent/audio 四个包）；`android/spacepro/app/src/main/res/**`；`android/spacepro/app/src/main/AndroidManifest.xml`；对应 `app/src/test/kotlin/.../{ui,model,platform}/**` | T02、T03、T04、T05、T06、T16、T20、T27、T30、T31、T33、T38、T41、T43、T44 |
| B | Android 原生核心与工程 | `.../spacepro/state/**`、`network/**`、`agent/**`、`audio/**`；对应 `app/src/test/kotlin/.../{state,network,agent,audio}/**`；`app/src/androidTest/**`；`android/spacepro/app/build.gradle.kts`、`build.gradle.kts`、`settings.gradle.kts`、`gradle.properties`、`gradle/**`、`gradle/libs.versions.toml`；`android/spacepro/vibelab.yaml`、`.gitignore` | T09、T13、T21、T23、T26、T28、T32、T34、T36、T39、T40 |
| C | Web 前端空间适配 | `src/client/**`（含 `styles/spatial-mode.css`、搜索/分享/composer/错误态等空间门控改动）、`public/**`、根 `package.json` 中 WebSpatial/空间相关行 | T07、T14、T15、T17、T18、T19、T22、T42 |
| D | 插件/CLI/MCP/TS SDK | `plugins/open-lark/**`（src、test、package.json、构建产物 `server/`、`src/olk/**`）；`skills/openlark-spacepro/**` | T01、T24 |
| E | 文档/脚本/CI/顶层导航 | `docs/**/*.md` 中既有技术文档（`docs/pico-space-pro.md`、`docs/README.md`、新增 `docs/visionos-migration-design.md` 等，不含 `docs/store/**`）；`scripts/**`；`.github/**`；根 `README.md`、`docs/README.md` | T11、T12、T25、T29、T35 |
| F | 合规物料/商店素材/真机验收证据 | 新建 `docs/store/**`（双语隐私政策、商店文案、审核备注）；`docs/assets/**` 与 `android/spacepro/assets/**`（商店规格图、海报、视频、脱敏截图）；真机验收记录放私有 QA 目录（不入库，见私有笔记），脱敏摘要回写 PR 与本清单 | T08、T10、T37 |

并行与合并规则：

1. 文件级互斥已按上表保证：`spatial-mode.css` 只 C 改；`AndroidManifest.xml` 只 A 改；`app/build.gradle.kts` 与版本/签名配置只 B 改（C 的样式表由 B 的构建脚本挂为 assets，属只读引用）；`docs/pico-space-pro.md` 只 E 改；`plugins/open-lark/**` 只 D 改；`docs/store/`、`docs/assets/`、`android/spacepro/assets/` 只 F 改。
2. 跨区契约先定接口再并行：总线 token 协议（T23 服务端 B ↔ T24 客户端 D ↔ T25 脚本 E）、JS Bridge 新回调（T20 A ↔ T22 C）、导航/路由模型（T02/T03 A ↔ T15 C）、配对协议（T27 A ↔ T28 B ↔ T29 E）、多窗状态（T31 A ↔ T32 B）。契约以接口签名 + 测试固定，各 worktree 内先跑本区测试。
3. 建议合并顺序：先合 B 的工程/契约与 E 的 CI/文档索引（T12/T13/T23 协议骨架/T11），再合 A、C、D 功能，最后合 F 物料与 T08 真机证据；每合并一批跑一次全量定向验证（Android 44 用例 + 分支 TS 套件 + C 区 vitest/样式回归）。
4. 各分区本机验证命令（JDK21）：Android 区在 `android/spacepro` 下用 mise temurin-21 或显式 `JAVA_HOME` 指向 JDK21 执行 `./gradlew :app:testDebugUnitTest --rerun-tasks` 与 `./gradlew lintDebug`；TS 区在 `plugins/open-lark` 与仓根跑 vitest；C 区用 Ego 无头截图做视觉验收；E 区做 `bash -n`、Markdown 链接与敏感信息扫描。
5. 安全边界：任何 worktree 不得读取或打印 `.env*`、`data/`、密钥库内容；提交信息与文档不得含 IP、设备序列号、内部主机名/群名/人名、令牌；keystore 由用户本人离线保管（U2），仓库只允许从环境/本地未跟踪文件读签名配置。
6. 本清单文件本身位于 kit 协调仓 `docs/iterate/OPENLARK_BACKLOG.md`（当前 worktree `pico-space-pro-kit-claude`），不属于 OpenLark XR 仓六个分区的改动范围；清单更新由协调者统一写入。

## 四、必须由用户本人做的事项

以下事项涉及账号、主体、凭据、设备、对外提交或服务变更，代理只可起草/准备/陪跑，执行与授权归用户本人（编号对应 release 侦察 F 节与私有意图地图 R3/R7/C3）：

- U1 参赛与主体决策：决定 OpenLark 是否报名 Space Program（提交截止 2026-12-19 09:00，线下真机测试期 12-04 至 12-18，时间敏感细节见私有笔记）；注册/实名 PICO 开发者账号；确定个人或企业发行主体；在商店后台创建 `app.id` 并填写 Vibe Lab；报名/领奖/收费上架前完成雇主利益冲突与外部参赛合规核查（R7）；注册账号、上架、报名、提交均需逐项授权（R3）。
- U2 正式签名：本人创建并离线保管长期 release keystore（不得入库、入对话、日志、截图）；授权 T09 的签名配置与正式包产出；正式包在头显重新读回核验，替换当前 Debug 侧载包。
- U3 隐私与商店文案：确认发行主体信息与联系方式；确认并托管中英文隐私政策公开 URL（T10 起草）；确认中英文商店字段、详情图、海报与演示视频（T37 备料）；商店提交动作本人执行。
- U4 真机时间与真实账号：约头显时间完成 T08/T30/T31/T33/T43 的佩戴级验收（设备当前被其他用途占用）；本人在场用真实飞书账号做 1:1 能力抽验与 Agent 面验证（`olk spatial` 各子命令、5 个 `spatial_*` MCP 工具、回环总线协议）；本机个人鉴权注入涉及本人凭据，执行或明确授权由本人完成（C3，脚本即焚路径已合规）。
- U5 日常 Agent 环境变更授权：授权把分支插件/CLI/MCP 构建安装到本机日常 `olk` 启动器实际使用的插件目录、重启 Mac 日常服务、建立 `adb forward` 与隧道；该变更影响日常服务与 Agent 环境，代理先在隔离前缀验证（T01），正式切换需授权并可回滚。
- U6 PR 与合并决策：授权安排 PR #4304 评审、更新 PR 正文/评论、处理 CI、推送分支与合并；合并后补根 README 与 docs 导航（T11）。
- U7 对外发布与付款：商店/比赛的最终提交、付款信息、合同与合规确认由本人办理。
- U8 设备与 SDK 条件：确认头显型号与 PICO OS 版本、提供调试与安装授权；手眼/MR 能力（T30/T43）依赖 OS6 跟踪权限与 Full Space Stage，若设备/系统不满足需调整范围或降级为设计稿。

## 五、不确定与待核

1. 意图地图编号（B/I/X/C/H/E/G/J/R/DoD/Top）的原文与 DoD 细则在私有笔记，本清单只引用编号；开工前由协调者核对编号与任务映射无偏差，内部细节一律见私有笔记。
2. 头显实际型号、PICO OS 版本、PICO Spatial BOM 6.3.4 与 OS6 跟踪/感知权限接口的对应关系，需在 T30/T36/T43 开工时用真机与官方文档复核；侦察引用的公开能力 JSON 未在本次只读任务中逐 API 验证。
3. 默认 JDK25 构建失败的根因是 Gradle 8.13 内置 Kotlin 脚本编译器无法解析 Java 25 的四段版本号；T13 优先钉 JDK21（与官方文档一致），是否升级 Gradle 版本以支持 JDK25 需在 T13 中做一次对照验证。
4. PR #4304 的 CI 红灯归因（21 项在干净主线同参数复现、1 项历史 docx 用例、newFailures 为空）时点为 2026-12-04；T11 开工时需重新拉取最新 CI 与主线状态，确认是否已有上游修复。
5. Mac 日常服务运行自只读参照仓 `main@079e93d4`，分支 HEAD `483a1ea` 已包含该前端提交；但日常启动器的插件指向、插件安装方式、服务重启与隧道拓扑在 U5 授权后需实地核实，避免影响日常服务。
6. 总线 token 分发方案（provision 脚本一次性生成注入 vs 配对协商）需在 T23/T25 设计时定案，权衡头显本地其他应用威胁模型与 Agent 易用性；审批门与 MCP 写操作的密码学绑定强度需安全复核。
7. PICO 定制 ROM（Android 12 基线）上 WebView DownloadListener 对网页下载链接、blob/data URL 的行为需 T04 在真机验证；若回调不全，兜底为壳内拦截 URL 自行下载或「独立空间窗打开」。
8. HoloVoice 守护进程（端口 9488）在比赛/演示环境是否常驻、PCM 上行协议是否存在，需核对客户端与 `vibelab.yaml`；若短期无法接通，T26 以「链路修复 + 如实降级 + 元数据/文档修正」为交付，不夸大能力。
9. 商店素材规格（2560×1440 横版、1024×1024 详情图）与 Vibe Lab `pico-release add` 流程以官方后台最新要求为准；`vibelab.yaml` 的 `app.id` 未填，依赖 U1 建号。
10. 六分区并行的合并顺序与 worktree 命名由协调者统一；跨区契约（总线鉴权、JS Bridge 回调、路由模型、配对协议、多窗状态）建议先合接口与测试，再合功能，避免集成期冲突。
11. 本清单由只读写作代理合并四份侦察稿生成，未运行构建/adb/安装/推送；表中「验收方式」是后续执行标准，不是已验证结果。源侦察中的测试数字（Android 44、Web 定向 68、合成 25、TS 35/6、样式 189 等）为 2026-12-04 侦察时点证据，开工时应重跑确认。
12. 公开性自检：本文不含 IP 地址、设备序列号、内部主机名或群名、人名、令牌/密钥；本机绝对路径已替换为仓内相对路径或「见私有笔记」。后续追加内容须再过同一检查。

---

本清单为可直接派工的合并版：T01–T44 共 44 项，按表内优先级列统计 P0 11 项（T01–T06、T08–T11、T37）、P1 24 项、P2 9 项（T33–T36、T38–T39、T42–T44）；A–F 六分区文件范围互斥，可在各自 git worktree 并行开工；用户本人事项见第四节，不确定项见第五节。
