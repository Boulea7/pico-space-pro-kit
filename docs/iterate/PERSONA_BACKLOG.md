# Persona × PICO Space Pro 可直接开工待办清单（PERSONA_BACKLOG）

- 生成日期：2026-12-04
- 来源：`/tmp/claude-takeover/recon/persona/` 下四份只读侦察报告合并：`arch.md`（架构与构建现状，32 条结论）、`ux.md`（界面交互 20 条建议）、`parity.md`（功能对齐 P1–P18 与空间机会 S1–S10）、`release.md`（发布与验收就绪度 30 条）。
- 适用代码库：Persona 多端 monorepo 的 SpacePro 集成分支（主交付 PR #21972，分支 `feat/21938-pico-web-workspace`）与配对加固分支（配对 PR #21352 已合并入主线）。下文路径均为该 monorepo 根的相对路径；本机工作树、QA/截图交付目录与意图地图的绝对位置见私有笔记，不写入本公开文档。
- 脱敏约定：本文不含 IP 地址、设备序列号、公司内部主机名或群名、人名、令牌；外部仓库坐标只保留 PR/issue 编号。
- 需求编号沿用私有意图地图（见私有笔记）：B1.1/B1.2/B1.3、B0.3、I1/I2/I5/I9/I10、J7、X2/X3/X5/X6/X7/X9/X11、C4/C5、R7、E2/X24、DoD 第 1/4/8/9/13 条、Top15#4。
- 优先级：P0 = 合并、参赛或真机闸门的阻塞项；P1 = 功能对齐与交付缺口，提交前应完成；P2 = 空间化增强与技术债，按时间排期。工作量：S ≤ 0.5 人日；M 约 1–3 人日；L ≥ 3 人日或跨端/需真机。
- 并行方式：第三节 A–F 六个分区的文件范围互不重叠，可各开 git worktree 同时开工；标 `A+B`、`F+D` 的任务由两个分区按表内文件边界分别实施，跨端契约以本表描述为准。

## 一、现状一页纸

### 1. 已经做到的

1. 路线已收敛并落地：延续「完整 Web 工作台 + Android 原生薄壳 + 本机 loopback 网关」架构；#21938 系列 8 个提交把整套 React Web 工作台适配进头显 WebView，采用 host 叠加层而非 Web 分叉，集成工作树干净；配对加固 PR #21352 已合并且是当前分支祖先，不应把旧配对分支整体 merge 进来。
2. 构建与单测厚度扎实：Web `typecheck`（tsc -b）退出 0，`spatial.test.ts` 22/22、`FileBrowserPanel.test.tsx` 17/17 通过；Go `go build ./...` 退出 0，`internal/runtimepkg` 测试通过；Android `:spacepro` 168 个 JVM 测试 0 失败（1 个需隔离 Hub 的用例跳过），lint 为 0 error / 72 warnings；debug 与 unsigned release APK 均有成功产物，APK 内嵌 887 个 Web 运行时文件与当时 `web/dist` 逐字节一致。
3. 真实 Agent 接入有证据：Go node 复用主仓对 Claude Code、Codex 的配置目录/进程扫描、多 profile 与会话层级能力；在 Mac 宿主 Hub 0.9.1 上，打包 Web 资源经生产 JVM 网关完成 Claude Code 与 Codex 的首问及原会话续问往返，并交叉核对工作目录与原生工具记录。
4. 真机安装读回已做：当前冻结 debug 包已原位安装到实体 PICO，设备 base.apk 哈希与交付包一致、签名与上一包相同；启动器图标已换官方 Persona artwork，并经独立光栅化比对确认。
5. UX 基线不低：桌面 Web 主端是成熟克制的浅色中文三栏产品；新包中文空态、会话、抽屉截图干净；计划审批卡（步骤 + Approve 下拉）是全案最好的核心体验；仓库自带 DESIGN.md、设计系统文档与空间令牌（命中最小 60px、间距 16px、破坏性间距 24px）可复用。

### 2. 还不行的

1. 交付工程未闭环：PR #21972 仍为 Draft，110 文件 +4097/-851，GitHub 报 CONFLICTING（4 个内容冲突文件），落后主线约 59 个提交；该仓 CI 仅 workflow_dispatch / workflow_call，PR 零检查、零评审、零评论；PR 正文仅英文、无中文说明、无交互视频，「Large UI change」自检项未勾选。
2. 头显形态体验未达标：桌面三/四栏高密度布局直接压入 1280×800 空间窗，侧栏用量卡贴边裁切、最右栏被裁只剩工具栏、composer 模式/模型截断、日历停在凌晨时段、失败 toast 近黑压输入区、xterm 青色虚线框像调试轮廓等问题在截图中普遍；要求的纯白液态玻璃、打光、无黑边只落在原生薄胶囊，占画面主体的 Web 面仍是不透明平白皮肤。
3. 首用与接入断链：旧原生仪表盘的大灰空区、空白标题、裸白框标签、双输入行、无引导，是用户「太丑、点进去不知道怎么操作」的物证；新欢迎页只有产品名、一句副标题和两个按钮；正式无线包的「自动发现」依赖指向本机的硬编码回环健康探测，`:spacepro` 全模块无 NSD/mDNS 发现，零配置路径只有 debug 包 handoff 与依赖 adb 的脚本；正式用户仍须扫码或手输配对链接。
4. 能力对齐缺口：Antigravity 只有「可托管启动的 runtime」，缺既有会话/模型/文件夹在头显路径的端到端证据；Windows 宿主的真实消息投递与新桌面会话未验证；WebView 媒体权限只放行音频捕获、相机等一律拒绝；无 Android 通知渠道（后台/摘镜审批提醒弱）；Manifest 无系统分享入口；语音球只面向 Assistant 主对话；眼动/手势依赖已移除且未接回；固定 4 个单实例 WindowContainer，不能开任意多会话窗；APK 内 WebSpatial 空间轨被 host 短路。
5. 崩溃韧性缺口：两处 WebViewClient 未覆写 `onRenderProcessGone`，lint 两条 MissingOnRenderProcessGone；渲染进程崩溃或 OOM 会导致应用崩溃，与赛事 DoD「多窗口、30 分钟无崩溃」直接冲突；`SpatialAppController` 约 3474 行的进程级单例 god class 是本次大改最大的维护与回归风险。
6. 发布硬缺口：applicationId 仍是占位 `com.example.persona.spacepro`（可用 `-PpersonaSpaceProApplicationId` 覆盖）；build 文件无 signingConfigs，release 产物未签名；`android/spacepro/assets/` 目录不存在、`vibelab.yaml` 引用的 1024 图标与 4 张 2560×1440 详情图及视频均未落实；官网双语隐私政策未覆盖 PICO 客户端、相机/麦克风、QR 配对、文件导出与发行主体；开发者账号、实名主体、正式包名、keystore、客服邮箱、软著/备案、雇主合规只能由用户本人办理。
7. 真机验收未闭环：当前包的佩戴状态前台验收明确未做（头显当时被用户三屏日常使用占用），新 Web 工作台没有头戴实拍；gaze/pinch 点击映射、App Functions 系统索引/API36、3D 语音球尺寸、相机 intent、PICO 透明材质等均为 device-gated 未验证项；现有 Persona 截图均为 APK 内 web/dist 的桌面/CDP 渲染。
8. 产品口径冲突：完整 Offline Demo 是一等入口（`android/core/demo` 模块、Manifest 的 demo action、Web `?spatial=1&demo=1`、宣传文案与隐私政策中的虚构数据），与 DoD1 及反面清单 X2/X3「正式版不得有模拟数据/演示模式，需要引导时做新手教程」冲突，需产品决策后收敛。

### 3. 用户明确不满意的点（对应意图编号）

- 「太丑了，点进去不知道怎么操作」：针对旧原生仪表盘；对应 X9、I1/I5/I9、DoD1，是本次大改的核心验收情绪。
- 麦克风被抢占/外放是用户 Top8 强痛点：对应 E2/X24，必须在真机验证音频焦点与不抢占。
- 「连上 Mac/Windows 自动识别真实 Claude Code、Codex、Antigravity 会话、模型和文件夹」：对应 B1.2 与 Top15#4；当前局域网自动发现不存在，Antigravity 与 Windows 证据缺失。
- 视觉基调要求纯白 liquid glass、打光、无黑边反光：对应 I1/I2/I5、X5；当前 Web 主面未达标。
- 审批与筛选降噪、一眼可处理：对应 B0.3、X7。
- 交付物须含中英文说明、截图与带 VR 实机感的交互视频，并有真机证据：对应 B1.3、J7、DoD8/9、X11。
- 比赛硬指标：多窗口、同版 30 分钟无崩溃/帧率基线（DoD13、C4）；第六客户端纳入跨端功能对齐矩阵与门禁（DoD4、P11）。
- 时间与合规约束：真机操作需先与用户约时间（C5）；比赛提交截止 2026-12-19 09:00（时区以官方通知为准）；参赛或收费上架前须完成雇主利益冲突与外部参赛合规核查（R7，见私有笔记）。

## 二、待办表（T01–T50）

说明：分区列中 A–F 对应第三节；`A+B`、`F+D` 表示两个分区各改自有文件、按表内契约并行。验收列中的「截图」指浅色/深色、1280×800 与 390×844 两种尺寸的可对比截图。

### P0 阻塞项（T01–T13）

| 编号 | 标题 | 优先级 | 工作量 | 对应需求编号 | 涉及的目录或文件 | 工作分区 | 验收方式（测试或截图） | 是否需要真机 |
|---|---|---|---|---|---|---|---|---|
| T01 | 解决 PR #21972 与主线冲突·Web 侧：合并冲突并更新 AppShellRenders 快照 | P0 | S | 交付门禁；#21972 | `web/src/AppShellRenders.test.tsx` 及 merge-tree 标出的 Web 冲突文件 | A | `npm run typecheck` 退出 0；该测试文件 vitest 通过；重新 merge-tree 无 Web 冲突 | 否 |
| T02 | 解决冲突·Android 三语 strings 合并（en/zh-Hans/ja，保留 SpacePro 新增 key） | P0 | S | 交付门禁；三语守卫 | `android/spacepro/src/main/res/values/strings.xml`、`values-zh/strings.xml`、`values-ja/strings.xml` | B | `python3 scripts/app/android_i18n_check.py` 通过；显式 JDK21 跑 `:spacepro:testDebugUnitTest` 通过 | 否 |
| T03 | 跑通质量门禁：手动派发或本地等价执行 web 双 shard、server build/test、`:spacepro` 单测+lint，归档结果并修红灯 | P0 | M | DoD 质量门；CI 仅手动触发 | `.github/workflows/`、`scripts/ci/web.sh`、`scripts/ci/server.sh`、`scripts/ci/android.sh` | E | 各 lane 退出码与日志归档；失败项归属 A/B/C 修复；PR 出现检查或附完整本地等价证据 | 否 |
| T04 | 补 WebView 渲染进程死亡韧性：两处 WebViewClient 覆写 `onRenderProcessGone`，实现重建或降级页 | P0 | M | DoD13；30 分钟无崩溃 | `android/spacepro/src/main/kotlin/persona/spacepro/ui/HubWorkspaceWindow.kt`、`ui/RemoteScreenWindow.kt` | B | 新增单测模拟 render gone；lint 不再报 MissingOnRenderProcessGone；真机杀渲染进程后可恢复不闪退 | 是（终验） |
| T05 | 重做首启引导：三步「戴上即会」（电脑启动 Hub→同一网络→头显自动出现），主 CTA 自动发现、次 CTA 扫码、附文档入口 | P0 | L | B1.2；X9；用户核心不满 | `android/spacepro/src/main/kotlin/persona/spacepro/ui/AssistantPane.kt`、`pairing/QrPairingScanActivity.kt`、`res/values*/strings.xml` | B | Compose/解析单测更新；390×844 与 1280×800 浅色截图；真机首启走查 | 是 |
| T06 | 局域网零配置发现（头显侧）：NSD/mDNS 浏览、服务解析、发现列表与一键接入，替换硬编码回环探测 | P0 | L | B1.2；Top15#4；P1 | 新增 `android/spacepro/src/main/kotlin/persona/spacepro/pairing/LanDiscovery*.kt`；改 `state/SpatialAppController.kt`、`ui/AssistantPane.kt` | B | JVM 单测覆盖发现/解析/失败；同局域网真机发现 Mac 与 Windows Hub 并接入（录屏） | 是 |
| T07 | 局域网零配置发现（宿主侧）：Hub/Node 通告 DNS-SD 服务，冻结服务类型、端口、一次性配对令牌契约 | P0 | M | B1.2；P1/P2 | `server/internal/node/`、`server/cmd/persona-node/`（或 Hub 服务侧，按现有架构定） | C | `go build ./...` 与 `go test ./internal/node/...` 通过；本机可浏览到通告服务并完成契约联调 | 否（联调需真机） |
| T08 | Web 宿主液态玻璃视觉体系：启用 `spatial.css` 的 `--sp-glass-*` 令牌、host 玻璃画布、顶部打光与反光边、默认浅色、深色改深灰分层并降荧光蓝 | P0 | L | I1/I2/I5；X5；P15；UX11/12 | `web/src/views/spacepro.css`、`web/src/views/spatial.css`、`web/src/main.tsx`、`web/src/views/spacepro-panel.ts` | A | typecheck 与 `spatial.test.ts` 等 vitest 通过；1280×800 明/暗中文截图对比基线；真机视觉终验 | 是（终验） |
| T09 | 原生壳材质衔接：WebView 去白底不透明、接入 PICO 窗口材质/透明面，玻璃描边打光与 Web 玻璃体系统一 | P0 | M | I2；X5；UX11 | `android/spacepro/src/main/kotlin/persona/spacepro/ui/HubWorkspaceWindow.kt`、`ui/SpatialThemeTokens.kt` | B | `:spacepro:assembleDebug` 通过；真机截图确认透视、反光、无黑边 | 是 |
| T10 | 空间响应式布局：1280×800 禁止四栏硬挤，会话+文件为两栏主结构，diff/端口/预览/终端经已有桥接走原生独立窗或 Subwindow | P0 | L | UX5；P6；P18；S1 | A：`web/src/views/`（FileBrowserPanel、chat、header）、`web/src/lib/spacepro-window.ts`、`web/src/views/spacepro.css`；B：`ui/HubWorkspaceWindow.kt` 桥接与窗口承载 | A+B | 几何回归断言（无溢出/裁切）+ 两尺寸截图；真机多窗分流录屏 | 是 |
| T11 | 真机综合验收闸门：佩戴前台进入本人工作区、真实会话收发、附件与系统选择器、草稿、独立窗、眼手、明暗/透视、帧率内存，同版 30 分钟多窗口无崩溃 | P0 | L | DoD8/9/13；C4/C5；P13/P18 | 验收清单与证据（QA 交付目录，不入库）；`web/e2e/spacepro-workbench.mjs` 配合 | F | 设备读回哈希、录屏、30 分钟稳定性/帧率基线 JSON；问题转 A/B 修复后复验 | 是 |
| T12 | PR #21972 交付文案：英文正文按仓库语言规则补强证据，另写中文详细说明（独立文档或 PR 评论），整理测试/SHA/时序证据索引 | P0 | M | B1.3；J7；DoD9；P5 | 新增 `docs/spacepro/PR-21972-zh.md` 草案（D 范围）；PR 正文/评论更新为外部写操作，需用户授权 | D | 中英说明齐备且与证据一致；授权后更新 PR；`gh pr view` 可核对 | 否 |
| T13 | 真机视觉素材与交互视频：2560×1440 亮/暗/透视详情图 4–7 张、1024 图标（复用权威源）、覆盖首启→发现→审批→文件/Git→多窗的视频 | P0 | L | J7；DoD9；P5/P14；release 23/24 | F 产出原始素材到 QA 交付目录；D 选片复制到 `android/spacepro/assets/` 并填 `android/spacepro/vibelab.yaml` | F+D | 素材尺寸/数量/视频规格校验；真机拍摄原片；公开前逐张脱敏 | 是 |

### P1 对齐与交付缺口（T14–T36）

| 编号 | 标题 | 优先级 | 工作量 | 对应需求编号 | 涉及的目录或文件 | 工作分区 | 验收方式（测试或截图） | 是否需要真机 |
|---|---|---|---|---|---|---|---|---|
| T14 | 修复侧栏用量卡/品牌状态卡裁切：host 底栏固定加安全区留白、中间列表滚动；原生状态文案完整不截断，离线主 CTA 为「重新连接我的电脑」 | P1 | S-M | UX4/6 | A：`web/src/views/UsageBars.tsx`、`web/src/views/Sidebar.tsx`、`web/src/views/spacepro.css`；B：`ui/MainCockpitWindow.kt` BrandStatusHeader | A+B | 两尺寸截图无裁切；用量卡组件测试 | 否（真机复验） |
| T15 | 统一鉴权失败/离线恢复屏：删蓝紫渐变与纯文字 Retry，改玻璃白卡+主按钮「打开连接设置」+次「重试」，Web 与原生一致 | P1 | M | UX3 | A：`web/src/App.tsx` 的 `headset_reconnect` Empty；B：`ui/HubWorkspaceWindow.kt` WorkspaceRecovery | A+B | 组件测试；断网与设备吊销场景截图 | 否 |
| T16 | Composer 防截断与音频控件精简：模型/模式收为单个胶囊弹层；只留一个麦克风，语音电平并入其状态；44px 目标不加剧拥挤 | P1 | M | UX7 | `web/src/views/chat/Composer.tsx`、`web/src/views/spacepro.css` | A | Composer 组件测试；1280/390 截图；麦克风状态测试 | 否 |
| T17 | 顶栏角标语义与焦点统一：蓝点改文字状态或补 aria-label；xterm 容器等统一 2px accent 焦点环（眼控同款），核查青色虚线是否 QA 脚本注入 | P1 | S | UX8/14 | `web/src/views/chat/header.ts`、`web/src/views/spacepro.css`、xterm 容器样式 | A | 无障碍/aria 快照测试；焦点环截图 | 否 |
| T18 | 审批降噪与 Needs-You 联动：Web 主区只呈现最久未处理一项+大 Approve/Request changes，筛选收进弹层；原生 Needs-You 胶囊在 Live 主窗启用并与 Web 队列状态联动 | P1 | M | B0.3；X7；UX9；P9 | A：审批卡/筛选组件、`web/src/lib/spacepro-*` 桥；B：`ui/MainCockpitWindow.kt` TabBar/Ornament 组合 | A+B | 审批流组件测试；桥事件单测；17 组审批场景复跑 | 否（联动真机终验） |
| T19 | Toast 与提示条玻璃化且不遮内容：上传失败 toast 改玻璃卡置于安全区上方；终端底部提示条不遮挡列表行；原生复用 NoticeStrip | P1 | S | UX13 | A：Web toast 与终端提示组件、`spacepro.css`；B：`ui/MainCockpitWindow.kt` NoticeStrip | A+B | 文件失败上传场景截图；提示位置几何断言 | 否 |
| T20 | 日历首屏定位「现在」：打开自动滚动到当前时间，事件标题两行/详情，空间窗默认 Day 或加大行高与命中区 | P1 | S | UX10 | `web/src/views/` 日历相关组件 | A | 日历组件测试（当前时间定位）；凌晨时段截图对比 | 否 |
| T21 | Android 通知渠道与后台提醒：声明 POST_NOTIFICATIONS，建 NotificationChannel 与通知发送，审批在后台/摘镜可达，与 Web 通知状态对齐 | P1 | M | P9；S6 | `android/spacepro/src/main/AndroidManifest.xml`、新增通知类、`ui/MainCockpitWindow.kt` | B | 渠道创建与权限策略单测；真机授权后后台审批通知截图 | 是 |
| T22 | WebView 相机/媒体桥：PermissionRequest 放行相机并接会话内直接拍照附件（系统相机+FileProvider 或 CameraX），与文档选择器路径并存 | P1 | M | P8；S7 | `platform/WorkspaceWebMedia.kt`、`photo/CameraPermissionPolicy.kt`、`ui/MainCockpitWindow.kt`、`AndroidManifest.xml` | B | 权限策略单测；真机拍照→附件→发送走查 | 是 |
| T23 | 系统分享入口：Manifest 增加 ACTION_SEND/SEND_MULTIPLE intent-filter，分享文字/文件直接进入 Persona 会话并防护无效分享清空草稿 | P1 | S | P10 | `AndroidManifest.xml`、新增分享接收路由、`state/SpatialAppController.kt` | B | 解析/路由单测；真机从其他应用分享到 Persona 录屏 | 是 |
| T24 | 语音能力扩展与音频焦点：VoiceOrb 解除 Assistant-only 限制接入 Agent 会话；处理 AudioRecord 被抢占/外放与焦点请求，录音生命周期可测 | P1 | M | P16；S5；E2/X24 | `voice/SpaceProVoiceEngine.kt`、`ui/AssistantPane.kt`、`ui/VoiceOrbScene.kt` | B | 引擎状态机单测；真机音频焦点/抢占/外放验证并入 T11 场次 | 是 |
| T25 | 眼动+捏合/手势输入接回：加回 spatial.sense/tracking 依赖与权限，实现凝视 hover/审批/聚焦与手柄射线，先修 Remote Screen 的 gaze→点击映射 | P1 | L | S4；P16；UX18 | `android/spacepro/build.gradle.kts`、`AndroidManifest.xml`、`ui/RemoteScreenWindow.kt` 及输入焦点类 | B | 编译与单测；真机眼动射线逐屏走查 17 组交互，按 60dp 修目标间距 | 是 |
| T26 | Demo 口径收敛（待用户决策）：若选引导替代演示，Web 移除 `?demo=1` 一等入口与虚构数据，原生移除 demo 主入口，改为首启教程/空状态；若保留则明确标注离线试用并对齐商店与隐私表述 | P1 | M | DoD1；X2/X3；release 26 | A：`web/src/views/SpatialCockpitDemo.tsx`、路由与入口；B：`AndroidManifest.xml`、`android/core/demo/**`、`ui/MainCockpitWindow.kt` | A+B | 决策记录；入口移除后的导航与测试更新；三语检查；截图 | 否（决策需用户） |
| T27 | 双语 README 补 PICO/SpacePro：功能、构建（JDK21）、配对、真机验收与文档链接，满足双语同 PR 同步规则 | P1 | S | release 8；仓库 Language 规则 | `README.md`、`README.zh-CN.md` | D | 两语内容对齐检查；链接抽查 | 否 |
| T28 | PICO 版中英双语隐私政策：覆盖客户端、CAMERA/RECORD_AUDIO 用途、QR 配对、文件选择/导出、Hub 数据路径、发行主体与客服邮箱，产出可部署页面草案 | P1 | L | release 9–11/25；商店审核 | `site/public/privacy/index.html`、`site/public/en/privacy/index.html`（新增 PICO 段落或页面） | D | 文案与 Manifest 权限/实际行为逐条核对；主体信息齐备后部署 URL（需授权） | 否 |
| T29 | 跨端对齐矩阵收录第六客户端：feature-map 加 SpacePro，cross-client-tracking 配置加 spacepro/pico 条目与追踪口径 | P1 | S | DoD4；P11 | `docs/feature-map.md`、`docs/cross-client-tracking.md`、`spec/cross-client-tracking.yaml` | D | 矩阵条目与本清单状态一致；如需校验脚本与 E 对接 | 否 |
| T30 | 正式发布构建接线：applicationId 由 `-PpersonaSpaceProApplicationId` 注入；signingConfigs 从 Gradle 属性/环境读取 keystore（密钥不入库），验证 v2/v3 签名与 16KB 对齐 | P1 | M | P14；release 21/22 | `android/spacepro/build.gradle.kts`、签名属性模板 | B | 用临时测试 keystore 验证配置与 `apksigner verify`、对齐检查；真实包名/keystore 由用户提供 | 否（真实值需用户） |
| T31 | Windows 宿主闭环代码核对：节点对 Windows 的 Claude/Codex 发现、文件、终端、消息投递与新桌面会话路径核对，补修复与测试 | P1 | M | P4；release 16 | `server/internal/node/claudedirs.go`、`codex.go`、`codex_hierarchy.go` 及 Windows 路径处理 | C | `go test ./internal/node/...`；端到端证据由 T36 产出 | 否（证据需 Windows 主机） |
| T32 | 跨平台自动配对脚本：bash 脚本包名参数化并加 JDK/adb 前置检查；新增 Windows PowerShell 入口；注明 debug 与正式包差异 | P1 | M | P2 | `scripts/spacepro-auto-pair.sh`、新增 `scripts/spacepro-auto-pair.ps1` | E | shell 语法检查与 `pwsh` 语法解析；本机干跑参数路径校验 | 否（实跑需设备） |
| T33 | Antigravity 链路核对补齐：确认既有会话/模型/文件夹发现经 node 到 Hub 的路径，补缺失适配与测试，为真机证据铺路 | P1 | M | P3 | `server/internal/node/agy_*.go`、`integrations/antigravity/companion.mjs` 等 | C | `go build ./...` 与相关 go test；集成脚本语法检查 | 否（端到端需 Mac 宿主） |
| T34 | e2e 走查脚本扩展：`spacepro-workbench.mjs` 扩为 17 组交互加布局几何/裁切断言，覆盖两尺寸、四栏、底卡、composer、日历、toast | P1 | L | UX18；P17；DoD8 | `web/e2e/spacepro-workbench.mjs` 及同目录夹具 | F | 脚本本地 Chromium 跑通并产出截图/JSON；断言失败转 A | 否（脚本本身） |
| T35 | 全路由族空间窗专项验收：约 30 个路由族（Board/Tasks/Routines/Subscriptions/Extension/Admin/Messages/KB/Starred/Notifications/Compare/Agent-archives 等）逐页走查，记录降级与截断 | P1 | M | P17 | 验收脚本与证据（F）；产品缺陷修复在 A | F | 逐页截图加问题清单；修复后回归 | 否（桌面先做，真机归 T11） |
| T36 | 跨宿主真实 Agent 证据：补 Windows 与 Mac 上 Antigravity 既有会话、Windows Claude/Codex 新会话续聊的端到端回执与脱敏截图 | P1 | M | B1.2；P3/P4；release 16 | 证据目录（QA 交付目录/私有笔记）；代码修复转 C | F | 每宿主每 Agent 首问+续问记录、cwd 核对、脱敏截图 | 是（需 Windows/Mac 与头显联调） |

### P2 空间化增强与技术债（T37–T50）

| 编号 | 标题 | 优先级 | 工作量 | 对应需求编号 | 涉及的目录或文件 | 工作分区 | 验收方式（测试或截图） | 是否需要真机 |
|---|---|---|---|---|---|---|---|---|
| T37 | 图标体系统一：会话内图标对齐官方 Persona artwork 与统一 stroke 规格，原生自绘 `ic_spacepro_*` 与 Web lucide 风格收敛，不新画品牌 icon | P2 | M | I3/I4；X6；UX15 | A：`web/src` 图标使用处；B：`android/spacepro/src/main/res/drawable*/ic_spacepro_*` | A+B | 图标走查与快照；两端构建通过 | 否 |
| T38 | 清理无关文档资产：确认 `docs/assets/ui-v6-android-home-demo-light/dark.png`（无关智能家居面板、全仓无引用）后移出或删除，替换为 Persona 真实画面 | P2 | S | UX16 | `docs/assets/ui-v6-android-home-demo-light.png`、`ui-v6-android-home-demo-dark.png` | D | 全仓引用检索为空；文档链接检查 | 否 |
| T39 | 商店素材配置落地：按规格填 `vibelab.yaml`（1024 图标、2560×1440 详情图 4–7 张、海报、视频封面），协调 assets 与截图不入库规则 | P2 | M | P14；release 23 | `android/spacepro/vibelab.yaml`、`android/spacepro/assets/**` | D | 素材尺寸/数量校验；vibelab 配置解析通过 | 否（素材依赖 T13） |
| T40 | 可保存空间座舱：主工作区+Agent Subwindow+远程屏+Needs-You 胶囊一键排布、按房间锚定并记忆；窗口支持多实例会话窗；评估与主线 OverviewGlance/recall 合流 | P2 | L | S1；P18 | `android/spacepro/src/main/kotlin/persona/spacepro/Main.kt`、`ui/` 窗口容器、`state/` 布局持久化 | B | 布局序列化单测；真机排布/记忆/重启恢复录屏 | 是 |
| T41 | APK 内合并 WebSpatial 轨：解除 host 下 SpatialBridge 短路，启用 initScene、`xr_main_scene` manifest 与 spatial.css 材质/命中；或评估 PICO WebRouter 承载方案 | P2 | L | P7；S9 | `web/src/main.tsx`、`web/src/views/SpatialBridge.tsx`、`web/src/lib/spatial.ts`、`web/package.json`；B 侧 WebRouter 评估另开 | A | typecheck；空间轨冒烟；确认 2D 浏览器不下载该 chunk | 是 |
| T42 | SensePack 空间锚点与彩色透视 MR 原型：申请 SPATIAL_DATA 权限，Plane/Mesh 跟踪把窗口贴桌面/墙面，透视下文件与现实物体关联 | P2 | L | S2/S3 | `android/spacepro/build.gradle.kts`、`AndroidManifest.xml`、新增 spatial 跟踪类 | B | 编译与权限声明；真机平面检测/锚定演示 | 是 |
| T43 | 空间音频与 3D 语音资产：VoiceOrb 换 Blender 级渲染资产，做 Needs-You 方位音与多 Agent 状态声景、空间化反馈音 | P2 | L | S5；UX17；I2 | `ui/VoiceOrbScene.kt`、`voice/SpaceProVoiceEngine.kt`、`android/spacepro/src/main/assets` | B | 资源加载失败回退测试；真机听感与方位验证 | 是 |
| T44 | App Functions 系统能力验收与补齐：核对 7 个 `persona.spacepro.ACTION_*` 与 PersonaAppFunctions 的系统索引/调用（API36），按真机结果修复 | P2 | M | S6；P13 | `hooks/PersonaAppFunctions.kt`、`AndroidManifest.xml`、`res/` | B | 单测；真机系统助手索引/调用录屏 | 是 |
| T45 | 多机器远程屏监控墙：RemoteScreen 按机器开并排独立窗，完善 ScreenKeysyms/Type bar 与硬件键盘映射 | P2 | M | S8 | `ui/RemoteScreenWindow.kt`、`remote/` 桥、`ui/HubWorkspaceWindow.kt` | B | 现有桥测试；真机两台机器远程屏并排 | 是 |
| T46 | 控制器小步重构与长运行加固：依托 168 个测试拆分 SpatialAppController god class，复核作用域取消/代际令牌/锁，补泄漏与长稳测试 | P2 | L | arch 26；C4 | `state/SpatialAppController.kt` 及同包协作类 | B | 重构前后 168 测试全绿；新增作用域/泄漏测试；T11 长稳复验 | 否（长稳需真机） |
| T47 | 本地前置检查脚本：固化 JDK21（JAVA_HOME）、Node ≥22.13、Go 1.27、Android SDK 版本检查与 SpacePro 一键验证入口提示 | P2 | S | arch 23/24 | 新增 `scripts/spacepro-preflight.sh`（文档引用由 D 在 T27 补） | E | 本机执行退出码与提示准确；不满足时给出明确修复指引 | 否 |
| T48 | 存量 Playwright 基线分诊：13 个存量用例 9 过 4 失败（未改动基线可复现）加 1 个依赖旧文案的 Git 历史脚本，修复、更新快照或单独建 issue | P2 | M | release 15 | `web/e2e/` 下 Playwright 用例（F 范围） | F | 通过用例数改善；产品缺陷转 A 分区 | 否 |
| T49 | 空间化 3D 视图与首启空间教程原型：Agent 拓扑/Git 分支/WorkspaceBoard 空间化视图，及首次「Needs-You/文件/终端在哪」交互教程 | P2 | L | S10；I10；X9 | `web/src/views/` 空间视图组件、`web/src/views/spatial.css` | A | 组件测试；浏览器与真机截图 | 是（终验） |
| T50 | 合规与参赛材料时间线：在 `docs/android/pico-space-pro.md` 发布节补齐账号/主体/隐私/素材/合规核查清单与截止日状态表，与第四节用户事项一一对应 | P2 | S | R7；release 25/30 | `docs/android/pico-space-pro.md` | D | 清单条目可勾选、与第四节无遗漏；日期倒排可执行 | 否 |

> 跨分区联动任务的接口约定：T06/T07 的发现服务类型与配对令牌契约、T10 的 Web→原生开窗事件、T18 的审批队列状态事件、T21 的通知渠道 id，由编排者在开工前冻结为简短契约；各分区只在自己的目录内实现，契约变更走编排者。

## 三、工作分区说明（A–F，可六个代理并行）

### 通用约定

- 分区路径均以 Persona monorepo 根（含 `android/spacepro`、`web`、`server` 的仓库，PR #21972 所在仓）为基准。本清单文件本身位于编排 kit 仓的 `docs/iterate/PERSONA_BACKLOG.md`，不属于任何分区在产品仓内的改动范围。
- 六个分区的文件范围互不重叠；每个代理从同一基线开独立 worktree/分支，例如 `git worktree add ../persona-spacepro-A-web -b claude/spacepro-A-web <基线>`。基线取 T01/T02 冲突解决后的集成分支头；开工前先 fetch 并重新做 merge-tree 复核，主线在侦察后仍可能继续前进。
- 只改本分区列出的路径；需要改对方文件时交回编排者拆任务，不得跨区编辑。跨分区契约（DNS-SD 服务类型、Web↔原生桥事件名、字符串 key、窗口 id、通知渠道 id）以第二节任务描述为准。
- 所有分区遵守仓库守卫：截图不入库（`scripts/test/test_no_committed_screenshots.py`）、三语 key 完整、`python3 scripts/privacy_check.py` 通过、Android 模块基线不漂移；提交与 PR 文案遵循仓库 `CLAUDE.md`。
- 外部写操作（推送、更新 PR/评论、派发 CI、部署隐私页、提交商店）不在代理自动范围，需用户明确授权；代理先完成本地可逆改动与验证。

### 分区 A — Web 宿主呈现层（前端）

- 目录范围：`web/src/**`（含全部 colocated `*.test.ts(x)` 与 `web/src/i18n/**`）、`web/package.json`、`web/package-lock.json`、`web/vite.config.*`、`web/tsconfig*.json`、`web/index.html`。
- 不含：`web/e2e/**`（归 F）。
- 负责任务：T01、T08、T10（Web 侧）、T14（Web 侧）、T15（Web 侧）、T16、T17、T18（Web 侧）、T19（Web 侧）、T20、T26（Web 侧）、T37（Web 侧）、T41、T49。
- 验证命令：`cd web && npm run typecheck`；`npx vitest run`（按 process-group 分片）；相关组件测试；`npm run build`（prebuild 含 privacy_check）。
- 边界：不碰 `android/`、`server/`、`scripts/`、`docs/`、`.github/`。

### 分区 B — Android SpacePro 原生壳（Kotlin / PICO Spatial Compose）

- 目录范围：`android/spacepro/src/**`（kotlin、res、AndroidManifest.xml）、`android/spacepro/build.gradle.kts`、`android/core/demo/**`（仅 T26 决策执行时启用）、`android/module-guard-baseline.txt`。
- 不含：`android/spacepro/vibelab.yaml` 与 `android/spacepro/assets/**`（归 D）。
- 负责任务：T02、T04、T05、T06、T09、T10（原生侧）、T14（原生侧）、T15（原生侧）、T18（原生侧）、T19（原生侧）、T21、T22、T23、T24、T25、T26（原生侧）、T30、T37（原生侧）、T40、T42、T43、T44、T45、T46。
- 验证命令：必须显式 `JAVA_HOME` 指向 JDK 21（系统默认 JDK 25 且 java_home 异常）；`./gradlew :spacepro:testDebugUnitTest :spacepro:lintDebug :spacepro:assembleDebug`；发布组合另跑 `:spacepro:assembleRelease`。`:spacepro` 不依赖 NDK；全量 `scripts/ci/android.sh` lane0 的 core:rustcore JNI 才需要 NDK 29 与 Rust android target。
- 边界：不碰 `web/`、`server/`、`scripts/`、`docs/`、`.github/`。

### 分区 C — 服务端节点与集成运行时（Go / 集成脚本）

- 目录范围：`server/**`（Go module，含 `internal/node`、`internal/runtimepkg`、`cmd/persona-node` 等）、`integrations/**`（Antigravity 等伴侣脚本）。
- 负责任务：T07、T31、T33。
- 验证命令：`cd server && go build ./...`；`go test ./internal/node/... ./internal/runtimepkg/...`；集成脚本做语法检查。
- 边界：不碰客户端目录与 `scripts/`；协议变更通过编排者与 A/B 对齐契约。

### 分区 D — 文档、隐私、README 与发布物料

- 目录范围：产品仓 `docs/**`（含 `docs/android/pico-space-pro.md`、`docs/feature-map.md`、`docs/cross-client-tracking.md`、`docs/design/**`、`docs/assets/**`、`docs/spacepro/**` 新增草案）、`README.md`、`README.zh-CN.md`、`site/**`（隐私政策站点）、`spec/**`、`android/spacepro/vibelab.yaml`、`android/spacepro/assets/**`。
- 负责任务：T12（文案草案）、T13（选片与配置）、T27、T28、T29、T38、T39、T50。
- 验证方式：双语内容对齐与链接检查；隐私文案与 Manifest 权限/实际行为逐条核对；素材规格校验；PR 文案与证据索引一致性评审。
- 边界：不改产品代码与 CI 脚本；PR/隐私页对外发布需用户授权。

### 分区 E — CI、脚本与仓库守卫

- 目录范围：`.github/**`（workflows）、`scripts/**`（含 `scripts/ci/**`、`scripts/test/**`、`scripts/app/**`、`scripts/spacepro-auto-pair.sh`，以及新增 `scripts/spacepro-auto-pair.ps1`、`scripts/spacepro-preflight.sh`）。
- 负责任务：T03、T32、T47。
- 验证方式：shell 语法检查、`shellcheck`（如可用）、`pwsh` 语法解析；手动派发 workflow 或按 `scripts/ci/*.sh` 本地跑 lane；核对 privacy、三语 i18n、截图不入库、模块基线守卫在钩子与 CI 中生效。
- 边界：不改产品代码与文档内容；CI 触发策略变更属仓库治理，需用户或维护者确认。

### 分区 F — 验收、E2E 与真机证据

- 产品仓目录范围：`web/e2e/**`（走查/Playwright 脚本与夹具）。
- 证据产出：验收清单、日志、截图索引、设备 JSON 与报告写入编排 kit 仓 `docs/iterate/evidence/` 或既有 QA 交付目录；产品仓不入库截图。
- 负责任务：T11、T13（拍摄与原始素材）、T34、T35、T36、T48；并为 T04/T05/T06/T08/T09/T21–T25/T40–T45 提供真机执行与证据。
- 验证方式：脚本本地跑通并产出 JSON/截图；真机按 T11 清单执行；媒体公开前脱敏（真实会话数据、通知内容、路径）。
- 边界：不改产品代码；发现缺陷写问题单转对应分区修复后回归。

### 并行排期建议

1. 第 0 步（编排者）：冻结基线与跨区契约；T01/T02 先行解冲突（A/B 各约 0.5 天），T03 随即跑门禁。
2. 第 1 波（六分区并行）：A 的 T08/T10/T16；B 的 T04/T05/T06/T09；C 的 T07；D 的 T12/T27/T28 草案；E 的 T03/T47；F 的 T34 脚本。
3. 第 2 波：P1 对齐项与 A+B 联动项（T14/T15/T18/T19/T26）；T06+T07 契约联调；T21–T24 原生能力。
4. 第 3 波（需约设备）：T11/T13/T25/T36 等真机场次集中一次完成，F 出证据，A/B 修缺陷后复验。
5. 收尾：T12/T13/T28/T30/T39 等发布项在用户提供主体、包名、keystore 与授权后闭环；按 2026-12-19 截止日倒排。

## 四、必须由用户本人做的事项（代理不可代劳）

1. 开发者账号与主体：登录 PICO 国区开发者控制台注册/登录账号、创建组织并完成实名与主体资质（证件、验证码本人处理）；确认组织是否具备 Space Pro 设备后台权限；决定国区/海外轨道与比赛报名资格。
2. 正式包名与签名：确定唯一反向域名 applicationId 并在控制台创建应用（包名创建后不可修改）；本人创建并离线保管长期 release keystore（不得入库、不得出现在对话或日志）；用参数化构建出正式包，完成 v2/v3 签名与 16KB 对齐验证，并在头显复测从占位 debug 包到正式签名包的更新路径。
3. 隐私与商店材料：确认发行主体名称与公开客服邮箱；确认并部署 PICO 版中英双语隐私政策 URL；按规格准备 1024 图标、2560×1440 中文详情图（4–7 张）、横/方海报与交互视频；如走 Android 兼容首发，准备软件版权证明并确认联网备案口径。
4. 真机时间：与代理约定头显使用窗口（设备当前承担日常三屏使用），集中完成 T11 佩戴前台验收、T13 素材拍摄、T25 眼手走查、T24 音频焦点与 30 分钟稳定性；真机操作不抢占用户正在使用的会话。
5. 跨宿主环境：提供 Windows 主机与 Antigravity 宿主环境，配合 T36 完成真实会话证据；相关账号登录由本人完成。
6. 合规与参赛决策：完成雇主利益冲突与外部参赛合规核查（见私有笔记 R7）；由本人决定是否报名 Space Program 并提交（截止 2026-12-19 09:00，时区以官方通知为准）。
7. 对外操作授权：推送分支、更新或评论 PR #21972、手动派发 CI、部署隐私页面、提交商店等外部写操作，逐项明确授权后执行；代理默认只做本地只读侦察与可逆改动。
8. 产品口径决策：确认 Offline Demo 是保留为可发现的离线试用（并调整商店/隐私表述），还是按 X3/DoD1 收敛为首启引导与空状态（决定 T26 范围）。

## 五、不确定与待核

1. PR 状态在两份报告间有 Draft/OPEN 表述差异（侦察时以 `gh pr view` 读到 DRAFT 为准）；开工时需重新查询 PR 状态、评审与检查。
2. 主线在侦察时已领先约 59 个提交且仍在高速合入（含新的 SpacePro OverviewGlance 总览窗工作）；4 个冲突文件与冲突内容可能变化，开工前重新 fetch 并 `git merge-tree` 复核；T40 座舱布局应评估与主线 OverviewGlance/recall 方向合流，避免另起炉灶。
3. 局域网发现的跨平台互通待验证：Android NSD 与 Go 侧 mDNS/DNS-SD 的服务类型、TXT 记录、端口与配对令牌契约需在 T06/T07 联调时冻结；Windows 网络配置文件/防火墙可能阻断通告与发现。
4. 所有 device-gated 项（gaze/pinch 点击映射、App Functions 系统索引与 API36、3D 语音球尺寸、相机 intent、PICO 透明 WebView/窗口材质、眼动与手势 API）在真机前均无结论；模拟器与桌面 Chromium 渲染不能替代真机验收。
5. 正式 applicationId、发行主体、客服邮箱、签名方案、商店轨道（国区/海外）、比赛资格与雇主合规结论均未定；T28/T30/T39 的完成依赖这些输入。
6. Antigravity 与 Windows 的缺口目前是「无端到端证据」而非已确认代码缺陷；T31/T33 的代码核对与 T36 证据需在对应主机上进行。
7. 存量 Playwright 4 个失败用例可在未改动基线重现、1 个 Git 历史脚本依赖旧文案；是否在本分支清零或单独建 issue，由编排者决定（T48）。
8. 媒体与截图可能包含真实会话内容、模型名、文件夹路径与通知文本；进入 PR/商店前必须逐张脱敏，并复查历史提交中的 PR 资产。
9. 工具链坑：Gradle 9.8.2 必须显式 `JAVA_HOME` 指向 JDK 21（系统默认 JDK 25 且 `java_home` 异常）；Node 需 ≥22.13（本机 v26 满足）；全量 `scripts/ci/android.sh` lane0 的 core:rustcore JNI 需要 NDK 29.0.14206865 与 Rust android target，而 `:spacepro` 模块不依赖 NDK。
10. 仓库 `CLAUDE.md` 要求 PR 标题与正文使用英文；中文说明以独立文档加 PR 评论/附件形式交付是否完全符合仓库规则，开工时需再核对该文件与维护者惯例。
11. 本清单由 2026-12-04 四份只读侦察报告合并而成；报告中的文件行号是当时快照，代码演进后可能漂移，执行时以当前代码与测试为准。

---

本清单为可直接开工的合并待办：P0 共 13 项（T01–T13），P1 共 23 项（T14–T36），P2 共 14 项（T37–T50），合计 50 项。建议按第三节排期：先解冲突与门禁，再并行视觉/接入/韧性，最后以真机验收与发布材料闭环；所有需要用户本人或对外授权的事项见第四节。
