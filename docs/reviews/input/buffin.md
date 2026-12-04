# Buffin Spatial 输入覆盖只读审计（无手柄眼手可用性专项）

> **评审性质**：2026-12-05 只读代码审计。审计对象为 Buffin（AI 编码交付中枢，PICO 空间客户端由 React 19 + WebSpatial 的 `apps/spatial` 与 Kotlin/PICO Spatial SDK 的 `apps/pico-apk` 两层组成）的 Codex 集成 worktree（`_wt/buffin/integrate`，审计基线 git HEAD `a2d32310 fix(spatial): complete zh-Hans copy for merged workflow and endonym keys`，工作区干净）。该仓 `vibelab.yaml` 登记的仓库可见性为 private，本报告不引用其远端地址。
>
> 审计范围：`apps/spatial/src/` 全部交互组件、`src/spatial/` 输入与宿主接缝、`src/styles/` 全部样式、`apps/spatial/tests/` 中 gaze/shell/topology/action 相关测试；`apps/pico-apk/app/src/main/java/dev/buffin/spatial/` 全部 Kotlin（`ui/`、`bridge/`、`platform/`、`state/`、`notify/`）、`AndroidManifest.xml`、`app/build.gradle.kts`、`vibelab.yaml`、JVM 测试与 `docs/iterate/contracts/` 中 T16/T21 等输入相关合同、`docs/user/pico-space-pro.md` 配对文档、`scripts/spacepro-auto-pair.*`。
>
> 本次**未改任何代码**、未提交、未推送；唯一写入是本评审文件。设备 `adb devices` 显示无线桥 `127.0.0.1:15555` 为 `offline`、无 USB 设备，**未做真机验证**；所有运行时行为结论均来自源码、依赖（`@webspatial/* 2.0.0`、PICO Spatial SDK BOM 6.3.4）与仓库自带测试，凡依赖 PICO OS 6.3.4 / WebView / IME 实际行为处均标注「待真机验证」。

---

## 0. 一句话结论

Buffin Spatial 是本批 Codex 来源应用里**输入工程化最完整的一个**：它没有 Neon Coaster 那种「XR 内凝视只瞄准、不激活」的代码级死路。整个工作台是标准 DOM 控件（148 个 `<button>`、19 个 `<input>`、13 个 `<select>`、6 个 `<textarea>`、4 个 `<summary>`，全部带 `onClick/onChange` 闭环，全仓没有给无角色的 `div/span/li` 挂点击），在 PICO Spatial Compose 容器内嵌 WebView 的架构下，凝视+捏合/手射线/手柄射线经 PICO 系统输入合成到 WebView 触摸/点击后，**每一条用户流程在代码层都能只靠眼手走完**；原生 3D 拓扑体积另走 PICO `detectSpatialTapGesture` + 碰撞/交互/悬停组件与加大的命中盒，是显式的空间手势一等路径；文本输入有真实的 Android `SpeechRecognizer` 语音听写桥（不是假短语），接到了主输入框和任务标题两处；返回手势、模态焦点约束、焦点恢复、`prefers-reduced-motion`、中英双语与 aria 语义都成体系；团队还自建了注入时钟的 `GazeDwellMachine`、60px/17px 常量契约和浏览器实测尺寸测试，本次复跑全部通过。

但「代码覆盖」不等于「眼手验收通过」，对照用户的硬标准（眼手是默认且完整的一等输入、60×60dp 热区、触觉反馈），仍有四个真实断点和一组一致性缺口：

1. **核心映射零真机证据**：WebView 内 gaze-pinch 是否被 PICO OS 6.3.4 正确合成为点击、WebView 内文本框能否唤起 PICO 系统 IME 并支持中文，是整个 DOM 外壳眼手可用性的总开关；仓库 T16 合同自己写明「Real eye-tracking dwell and pinch acceptance on the PICO Space Pro is marked as real-device-pending and belongs to the T04 device campaign」（`docs/iterate/contracts/C-T16-input-request-gaze.md` 末段），T04 未执行，本审计设备离线。
2. **终端输入在眼手语境下不闭环**：xterm.js 只靠隐藏 textarea + 系统 IME 收键，空间客户端没有 Ctrl/Esc/Tab/方向/回车的终端专用键条，语音也未接入终端；查看、创建、选择、接管、分离终端都能眼手完成，但「在 shell 里敲命令」缺少眼手一等路径（物理键盘兜底完整）。
3. **图片附件在 APK 内是死控件**：`BuffinSpatialWebView` 从未设置 `WebChromeClient`/`onShowFileChooser`（全 `apps/pico-apk` 主源码零命中），`<input type="file">` 在原生 WebView 里点了不弹选择器；同时图片字节提交缝 `onSubmitComposer` 未接线（`SessionFoldView.tsx:495-503` 只传 `onSubmit`），即使在桌面浏览器选了图，发送也被「transport pending」门控拦截（E-T21 合同登记的已知缺口，原生桥尚未代理 `/api/blob`）。
4. **60dp 地板只在少数旗舰目标达成**：Web 全局热区令牌是 `--hit-min: 56px`（`src/styles/tokens.css:123`），基础按钮/行/输入框普遍 56px；另有 44/40/36/28/22px 的小目标（评论删除钮、图片芯片删除钮、行内 checkbox、搜索/会话设置控件等）。Kotlin 的 `SpatialErgonomicsSpecTest` 只断言一个 60.dp 常量，而该常量只被原生 `NeutralChromeButton` 使用，守不到 WebView 里的真实渲染尺寸；`gaze.css` 头注释自称「keeps marked targets at the SpatialErgonomicsSpec floor (>= 60px)」，与实际只有两处选择器把图标格提升到 60 的事实不符。

此外，自建的 dwell 状态机只接了 SVG 拓扑兜底，20 多处 `data-gaze-target` 标记没有任何运行时消费者；全仓触觉只有原生拓扑一处且硬编码 `HandController.Right`，WebView 全界面无触觉；语音覆盖只到两个文本框，配对长链接、审阅评论、审批/输入理由、启动 prompt 等仍只能靠 IME。综合代码覆盖与测试证据给 **12 / 15**（静态审计口径；T04 真机验收后可能上下浮动 1 分）。

对本仓（`pico-space-pro-kit`）最有价值的复用件是：注入时钟的 dwell 状态机 + `data-gaze-target` 约定 + 浏览器尺寸断言的测试组合、Android 语音听写桥的事件路由（按 requestId 投递到发起文档）、原生 ECS 节点「碰撞盒 +18mm  padding + Interactable + HoverEffect + 单次 tap + 触觉」的拓扑选点模式，以及「平台映射兜底 + 应用层 dwell 增强」的分层思路。最该吸取的教训是：**尺寸契约测试必须测渲染结果而不是常量**，以及 **WebView 宿主必须实现 `WebChromeClient` 文件选择，否则任何 `<input type=file>` 都是死路**。

---

## 1. 运行架构与输入链路（审计基线事实）

### 1.1 两层客户端、三个 PICO 容器

Buffin Spatial 的交付形态是「一个 Web 工作台 + 一个原生 Android 壳」，原生壳用 PICO Spatial SDK（`app/build.gradle.kts:141-146` 依赖 `spatial-bom/core/foundation/ui-platform/ui-foundation/ui-design`，`compileSdk/targetSdk/minSdk = 35`，仅 `arm64-v8a`）通过 `launch(::mainApp)` 注册三个容器（`app/src/main/java/dev/buffin/spatial/Main.kt:24-59`）：

| 容器 id | 形态 | 默认尺寸 | 内容 | 输入表面 |
| --- | --- | --- | --- | --- |
| `BuffinMainCockpit` | Planar `DefaultWindowContainer`（Manifest meta `pico.spatial.windowcontainer.defaultsize=1280x780` dp，`AndroidManifest.xml:57-84`） | 1280×780 dp | 全屏 `BuffinSpatialWebView` 加载打包的 `apps/spatial` 构建产物（经 `WebViewAssetLoader` 以 `https://appassets.androidplatform.net/assets/spatial-web/` 提供，`BuffinSpatialWebView.kt:109-113,176-177`） | DOM 工作台（左翼 + 主 deck + 模态） |
| `BuffinDiffWindow` | Planar `WindowContainer`，Dynamic WorldScale | 880×620 dp（`Main.kt:33-46`） | 第二个 `BuffinSpatialWebView`，按路由 `?pane=diff|terminal|review` 加载同一 bundle | DOM 审阅/终端 |
| `BuffinTopologyVolume` | Volumetric `WindowContainer`，Fixed WorldScale | 640×480×480 dp（`Main.kt:48-58`） | 纯原生 Compose + Spatial ECS：`SpatialView` 内动态构建项目/任务/工作树/会话 3D 节点 | 空间手势点选 + 底部 Compose 按钮 |

Manifest 声明 `android.hardware.vr.headtracking` 为 `required="false"`（`AndroidManifest.xml:4-7`），申请 `INTERNET`、`ACCESS_NETWORK_STATE`、`RECORD_AUDIO`、`POST_NOTIFICATIONS`（`:8-12`），不申请 CAMERA、眼动或手部专属权限——眼手/手柄输入由 PICO 运行时与 Spatial SDK 提供，与本批其他应用一致。Activity `configChanges` 覆盖 `keyboardHidden|navigation|keyboard` 等（`:35`），`enableOnBackInvokedCallback="true"`（`:20`），并注册 `buffin://pair`（host=`pair`，BROWSABLE）与 `dev.buffin.spatial.PAIR_STAGED` 两个入口（`:45-56`）。

Web 层依赖 `@webspatial/core-sdk` 与 `@webspatial/react-sdk` 2.0.0（`apps/spatial/package.json`），Vite 用 `jsxImportSource: '@webspatial/react-sdk'` 编译（`apps/spatial/vite.config.ts:7`）。但 WebSpatial 运行时靠 UA 中的 `WebSpatial/` 标记识别（`node_modules/@webspatial/core-sdk/dist/Spatial.js:24`、`install-polyfills.js:9`），而 APK 内 WebView 的 UA 被追加为 `... BuffinSpatialHost/6.3.4`（`BuffinSpatialWebView.kt:163`），不含该标记。因此在**出货 APK 的内嵌 WebView 里，`useSpatialReady()` 为 false、`WebSpatialRuntime.supports('Reality'/'WindowScene'/'VolumeScene')` 均为 false**（`src/spatial/runtime.ts:78-95`），应用按 `main.ts:10-28` 的「2D WebView fallback」路径渲染：`TopologyPane` 选择 `TopologySvg` 而非 `TopologyReality`（`src/components/TopologyPane.tsx:112-116`），分离窗口走 `window.BuffinPicoHost.openSecondaryWindow` 原生桥（`src/spatial/scenes.ts:170-211`）。WebSpatial 的 `<Reality>` 3D 拓扑与 `initScene` 开窗只在 PICO SpaceWebAppRuntime（独立的 `com.picoxr.webappservice` Chromium，`bridge/SpaceWebAppLauncher.kt:21-23`）或桌面浏览器中才有意义；而 `SpaceWebAppLauncher` 目前在主源码中**没有任何调用方**（全仓 grep 仅命中其自身定义），是预留死代码。

### 1.2 DOM 外壳的输入链路：平台映射是唯一的激活源

主/副两个 WebView 都是标准 Android `WebView`（子类 `SpatialVisibleWebView` 只强制可见性与 `onResume`，`BuffinSpatialWebView.kt:47-89`，不拦截任何触摸/按键事件），未自定义输入分发。PICO OS 6 的 Spatial WindowContainer 把凝视射线 + 捏合（裸手）/手柄射线 + 扳机/鼠标/触摸统一合成为 Android 输入事件投递给容器内 View 树（本仓 `docs/CONTROLLERS_AND_TRACKERS.md` 记载的 Shared Space 输入基线；具体到「Spatial Compose 的 `AndroidView` 内嵌 WebView」这一组合的合成行为，本审计未真机验证）。

Web 层因此不需要自己处理 gaze 射线：所有动作都是真实 DOM 控件的 `onClick/onChange`。代码侧的眼手增强只有两层：

- **共享按压语言**：`.gaze-target` 类提供 `:active { transform: scale(0.97) }`、120–150ms 过渡与 `prefers-reduced-motion` 降级（`src/styles/gaze.css:7-43`）；不带该类的 `.ctrl-btn` 也有 `:active { scale(0.985) }`（`src/styles/workbench.css:119-121`）。
- **dwell 状态机**：`GazeDwellMachine`（650ms 保持、注入时钟、每个目标只激活一次、移焦重启，`src/spatial/gaze-input.ts:33-87`）与 `useGazeDwell` React 绑定（rAF 驱动进度，`:100-164`）。**唯一消费者是 `TopologySvg` 的节点按钮**：`onPointerEnter/onFocus → gaze.focus`、`onPointerLeave/onBlur → gaze.blur`，dwell 完成调用与 `onClick` 相同的 `onSelect`（`src/components/TopologyStage.tsx:163-168,271-277`），并渲染 dwell 进度条与「凝视焦点」屏读文本（`:281-291`；中英文案 `gaze.dwell=凝视保持以选择/Hold to select`、`gaze.focused=凝视焦点/Gaze focus`，`src/locales-fragments/C.zh.json:5-6`）。

`data-gaze-target` 标记散布在左翼、审批卡、输入请求卡、设置弹层等 20 余处（如 `LeftWingNav.tsx:111`、`ApprovalCard.tsx:112`、`InputRequestCard.tsx:205,220`、`SettingsPopover.tsx:32`），但全 `src` 没有任何 `querySelector('[data-gaze-target]')` 或全局 dwell 绑定消费它们——这些标记当前是**测试钩子 + 尺寸/样式锚点**，不是运行时激活缝。C-T16 合同第 2 条「可选地用 `useGazeDwell` 驱动主操作」未实施（合同原文用 "Optionally"）。

### 1.3 原生拓扑体积的空间手势链路（显式眼手路径）

`BuffinTopologyVolume` 在 `SpatialView` 上挂 `pointerInput { detectSpatialTapGesture(context, targetedToEntity = TargetEntity.any()) }`（`BuffinTopologyVolume.kt:127-151`）：tap 命中实体名 → 查 `entityTargets` → 触发一次 `HandControllerHapticType.Press`（固定 `HandController.Right`，`:136`，try/catch 静默降级）→ 置选中态 → `state.focusTopologyTarget(...)`，后者更新选择、向所有 WebView 广播 `buffin:focus`、并在点中工作树节点时打开 `BuffinDiffWindow`（`SpatialSessionState.kt:441-486`）。

每个 3D 节点都挂 `CollisionComponent`（`TRIGGER_LITE`）、`InteractableComponent`、`HoverEffectComponent`（`BuffinTopologyVolume.kt:623-634,657-667`），且命中盒比视觉网格加大：盒节点每维 +0.018 m（`:613-616`）、球节点半径 +0.014 m（`:649`）。节点尺寸按米设计（任务盒约 78×24×48 mm、会话球半径 20–26 mm），在体积 640×480×480 dp、Fixed WorldScale 下的角尺寸与凝视舒适度需真机核对。密度治理由 `TopologyVolumeLayout` 做：最多 4 项目、每项目 5 任务、每任务 3 会话，被截断时把当前焦点项置换进可见集（`TopologyVolumeLayout.kt:7-55`），底部栏显示 `已显示/总数` 计数与「查看全部」按钮（`BuffinTopologyVolume.kt:246-274`），「查看全部」调 `navigator.restoreWindowContainer(MAIN_COCKPIT)` 或回退启动主 Activity（`:263-272`）。底部「打开差异」「关闭」是 PICO 设计 `Button`，经 `NeutralChromeButton` 套 `heightIn/widthIn(min = 60.dp)`（`BuffinMainCockpit.kt:177-199`，令牌 `BuffinSpatialMetrics.HitTargetMin = 60.dp`、正文 17sp，`BuffinThemeTokens.kt:7-16`）。

### 1.4 文本输入与语音链路

所有文本字段都是原生 `<input>/<textarea>`（WebView 内由 Android IME 承接；PICO 系统键盘对 gaze-pinch 的支持与中文输入待真机）。应用自建的多模态文本通道是语音听写，且链路真实完整：

- Web 侧 `useVoiceDictation` 优先用 `window.BuffinPicoHost.startVoiceDictation` 原生桥，按 `requestId` 过滤事件（`src/model/use-voice-dictation.ts:120-140,230-241`）；无桥时回退 Web Speech API（`:161-211`）。
- 原生侧 `VoiceDictationController` 用 Android `SpeechRecognizer`（中英 locale 由 Web 传入 `zh-CN/en-US`），有 partial/final/RMS 事件、`RECORD_AUDIO` 运行时权限回调、识别服务不可用时用 `AudioRecord` 做真实 RMS 计量再如实报 `speech_service_unavailable`，无模拟短语（`VoiceDictationController.kt:114-316`）。权限请求器在 `LaunchActivity.onCreate` 注册并触发（`LaunchActivity.kt:20-31,79-89`）。
- 事件经 AndroidX `WebMessageListener` 文档通道回到**发起该 capture 的文档**（`BuffinSpatialWebView.kt:275-281`；`src/spatial/document-host.ts:82-94`），跨容器不串音。
- 接入点只有两处：主会话 `AgentComposer` 的麦克风按钮（`AgentComposer.tsx:140-168,358-364`）和新建任务表单的任务标题字段（`CreateOrImportSheet.tsx:104-117,287-298`）。

### 1.5 系统返回、配对与通知的输入路由

- **返回**：主座舱在 `DisposableEffect` 注册 `OnBackInvokedCallback`，把系统返回（PICO 手柄 Y/B 手势或系统返回）转成 `window.dispatchEvent(new CustomEvent('buffin:back'))`（`BuffinMainCockpit.kt:61-91`）；Web 侧 `App.useNativeBackDismiss` 收到后按「先关创建 sheet、再关连接 sheet」顺序关闭（`src/App.tsx:54-68,182`）。Web 内所有模态另有 Esc 监听、`<dialog>` 的 `onCancel` 与遮罩点击关闭（如 `ConnectionSheet.tsx:191-213`、`CreateOrImportSheet.tsx:1022-1043`），关闭后焦点还原到触发控件（`App.tsx:161-181`）；模态打开时外壳 `inert` 且 `aria-hidden`（`App.tsx:157-159,240-242,350`），原生 `<dialog>.showModal()` 自带焦点约束（`CreateOrImportSheet.tsx:911-924`）。
- **配对**有三条路径：① Mac 上 `buffin pair` 生成一次性链接（CLI 还在终端渲染 QR，`apps/cli/src/commands/pair.ts:91-104`），头显侧经 `buffin://pair#offer=...` deep link 进入 `LaunchActivity.handlePairingIntent`（`LaunchActivity.kt:57-77`；`PairingOfferParser` 解析）；② 开发者路径 `scripts/spacepro-auto-pair.sh`（→ `spacepro-auto-pair.mjs`）经 ADB 把 offer 写入应用私有 cache 并广播 `dev.buffin.spatial.PAIR_STAGED`，`StagedPairing.consume` 一次性读取、原子认领、回写结果（`StagedPairing.kt:25-66`）；③ 应用内「高级」表单手动粘贴链接（`EmptyConnectCard.tsx:175-199` + `PairingLinkField.tsx`，字段是 `type="password"`）。用户文档 `docs/user/pico-space-pro.md` 的口径是「Open the resulting link on the headset or paste it into Buffin Spatial」。
- **通知**：原生 `BuffinNotificationController` 发系统通知，点击带 task/session/project extras 回到 `LaunchActivity` 并调 `state.focusTopologyTarget` 经 `buffin:focus` 跳转会话（`LaunchActivity.kt:59-69`）；Web 通知中心的行也可跳回（`NotificationCenter.tsx:201-205` → `App.tsx:285-296`）。

---

## 2. 输入覆盖矩阵（交互点 × 输入模态）

图例：✅ 代码有完整事件→动作闭环（眼手专属实现或原生控件闭环）；🟡 代码路径完整但激活依赖 PICO 系统对 WebView/IME 的运行时映射，**待真机验证**；❌ 无代码路径或该语境不可达；➖ 不适用。

「眼手」列按无手柄的**凝视/眼动瞄准 + 捏合（裸手）**评估。Buffin 的 DOM 表面没有应用层 gaze 射线，眼手激活统一依赖 PICO 系统把凝视+捏合合成为 WebView 点击，因此 DOM 行一律记 🟡（代码侧每个目标都是真实控件、热区与反馈见第 3 节）；原生拓扑体积与 SVG dwell 是应用内显式眼手缝，记 ✅（手势 API 与 dwell 逻辑已实现，真机效果仍在第 6 节清单内）。

| # | 交互点 | 眼手（无手柄） | 6DoF 手柄 | 键盘/鼠标 | 触屏 | 关键证据 |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 首启连接探测 / 本机 daemon 一键连接 / 重扫 | 🟡 大主按钮（`connect-primary-btn`，`.ctrl-btn--ember` 56px 起）走系统点击映射；探测为自动 | ✅ 射线点按 | ✅ 点击/Enter 提交表单 | ✅ | `EmptyConnectCard.tsx:46-106,169-173`；`features/hosts/connect-state.ts` |
| 2 | 手动粘贴配对链接并配对 | 🟡 输入框 56px 高可获焦，**但长链接录入依赖 PICO IME**；无粘贴按钮、无语音、无扫码（APK 无 CAMERA 权限） | ✅ | ✅ 物理键盘/桌面浏览器完整；表单 Enter 提交 | 🟡 触屏可输入，长串体验差 | `PairingLinkField.tsx:15-23`；`EmptyConnectCard.tsx:181-197`；`AndroidManifest.xml:8-17` |
| 3 | `buffin://pair` deep link 配对 | ✅ 不经应用内输入：系统/浏览器打开链接 → Intent → 原生 E2EE 配对，眼手只需在系统确认打开 | ✅ | ✅ adb/浏览器 | ➖ | `AndroidManifest.xml:45-52`；`LaunchActivity.kt:57-77`；`state.handleIncomingIntent` |
| 4 | ADB 自动配对（开发者） | ➖ 无 headset 交互 | ➖ | ✅ 主机脚本 | ➖ | `scripts/spacepro-auto-pair.mjs`；`StagedPairing.kt` |
| 5 | 语言切换（首启卡 + 设置弹层） | 🟡 两个真实按钮：首启 `ctrl-btn--compact`（56px）、设置行 `.shell-settings-row`（min 56px，带 `gaze-target`） | ✅ | ✅ | ✅ | `EmptyConnectCard.tsx:146-154`；`features/shell-settings/SettingsPopover.tsx:26-48` |
| 6 | 连接管理：重连/替换/忘记/HostPicker/高级折叠 | 🟡 全部按钮/`<details><summary>`/select；忘记有二次确认视图；summary 热区 44–48px 偏小 | ✅ | ✅ Esc 关 sheet、焦点还原 | ✅ | `ConnectionSheet.tsx:35-104,148-179`；`features/hosts/HostPicker.tsx`；`features/hosts/hosts.css`（summary 44px） |
| 7 | 左翼导航：连接入口、折叠、新建任务 CTA、会话/任务分段、会话行、任务行、导入链接、设置入口 | 🟡 全部为 `<button class="...gaze-target">`；展开态新建 CTA 与头部图标格被 CSS 提到 60×60（浏览器实测通过）；导航行 min-height 60、标题 17px（浏览器实测）；折叠轨 56px 图标格是刻意取舍且有测试锁定 | ✅ | ✅ 按钮可 Tab 聚焦、全局 focus-visible 环 | ✅ | `LeftWingNav.tsx:45-270`；`styles/gaze.css:23-33`；`tests/gaze-shell.browser.test.tsx:97-119,143-180` |
| 8 | 通知中心：铃铛、面板、行跳转、单条 dismiss、全部已读/清除 | 🟡 铃铛是 56px 图标钮；行主体是整行按钮（内容撑高）；单条 dismiss 视觉 36px 但带 `ctrl-btn--icon` 的 56px 尺寸/min 约束，实际热区≥56；面板头/尾紧凑钮 min-height 40 | ✅ | ✅ Esc 关面板、外部 pointerdown 关闭、focus 环齐全 | ✅ | `NotificationCenter.tsx` 全文；`notifications.css:91-95,229-251` |
| 9 | 主 deck 标签条（会话/差异/终端 + 注册的项目/工作流） | 🟡 `.seg-tab` min-height 56、15.5px 字；role=tab/aria-selected 完整 | ✅ | ✅ 方向键未做 tab 漫游（靠 Tab），但点击完整 | ✅ | `PrimaryDeck.tsx:191-221`；`styles/workbench.css` `.seg-tab` |
| 10 | 头部：刷新、窗口工具 popover（分离差异/终端/拓扑）、一键布局、启动 agent | 🟡 刷新钮 60px（deck-header-tools 提升）；Ellipsis 是 56px 图标钮 + 原生 Popover 菜单（菜单项 min 56）；LayoutDock 按钮 min 56；启动按钮为带文字的 `.ctrl-btn` | ✅ | ✅ Popover 用原生 `popover` API，键盘可操作 | ✅ | `PrimaryDeck.tsx:225-312,373-417,450-461`；`features/layout/LayoutDock.tsx:38-49` |
| 11 | 创建/导入模态：三 tab、关闭、遮罩、Esc、焦点管理、外壳 inert | 🟡 所有 tab/关闭/提交为大按钮；模态内滚动区可捏合拖动滚动（WebView 触摸滚动） | ✅ | ✅ `showModal` 焦点陷阱、Esc、自动聚焦首个字段、关闭还原焦点 | ✅ | `CreateOrImportSheet.tsx:903-1059`；`App.tsx:144-196` |
| 12 | 系统返回（Y/B/返回键）关闭 sheet | ✅ 主座舱注册 `OnBackInvokedCallback` → `buffin:back` → 按层级关 sheet；Web 内 Esc/遮罩/关闭钮等价 | ✅ 手柄 Y/B 走系统返回 | ✅ Esc | ➖ | `BuffinMainCockpit.kt:61-91`；`App.tsx:54-68` |
| 13 | 会话转录阅读（折叠步骤、工具行、代码块、滚动） | 🟡 纯阅读 + 滚动容器（`.session-transcript` 等原生 overflow）；折叠头是按钮 | ✅ | ✅ 文本可选择复制（有 CopyOutputButton） | ✅ | `SessionFoldView.tsx`、`SessionStepCard.tsx`、`components/session-transcript.css` |
| 14 | 发送消息：textarea + 发送钮 + Enter + `/ @ $` 辅助菜单 | 🟡 textarea min 56、发送圆钮 56；辅助菜单行是按钮（点击闭环，hover 只移键盘高亮）；Enter 发送正确处理 IME composition | ✅ | ✅ 键盘完整（Enter 发送、Shift+Enter 换行、菜单方向键/Esc） | ✅ 触摸输入靠 IME | `AgentComposer.tsx:297-377`；`features/composer/ComposerAssistMenu.tsx:59-75`；`composer-keyboard.ts` |
| 15 | 语音听写（主输入框） | ✅ 应用内麦克风钮（56px、aria-pressed、监听态）→ 原生 SpeechRecognizer → 实时 partial 回填、final 追加；权限被拒有错误文案与系统授权回调 | ✅ | ✅ 桌面回退 Web Speech | ✅ | `use-voice-dictation.ts`；`VoiceDictationController.kt`；`AgentComposer.tsx:140-168` |
| 16 | 图片附件选择/预览/移除/发送 | ❌ **APK 内选图器不弹出**（无 WebChromeClient）；🟡 桌面浏览器可选择、chip 可移除（移除钮 28px），但发送被 transport-pending 门控（`onSubmitComposer` 未接线、原生桥无 blob 代理） | 🟡 同 WebView 路径，选图器同样缺失 | ✅ 桌面浏览器完整可选 | ❌ APK 触屏/眼手不可用 | `PictureAttachments.tsx:136-204`；`SessionFoldView.tsx:495-503`；`BuffinSpatialWebView.kt`（无 WebChromeClient）；`docs/iterate/contracts/E-T21-composer-pictures.md` |
| 17 | 中断运行中的 agent  turn | 🟡 运行态显示方形停止圆钮（56px，带 aria-label） | ✅ | ✅ 点击 | ✅ | `AgentComposer.tsx:108-119` |
| 18 | 工具审批决策（多选项 + 理由） | 🟡 每个 option 是 `.ctrl-btn.gaze-target`（min 56、带按压反馈与 data-id）；理由 textarea 56 高；≥24dp 破坏性间距令牌在原生侧，Web 侧 `.approval-actions` 间距见 CSS | ✅ | ✅ 键盘可操作；理由可键盘输入 | 🟡 理由录入靠 IME，无语音 | `ApprovalCard.tsx:47-154`；`approval-reason.css:17-20` |
| 19 | Agent 提问应答：选项 pills（单/多选）+ 自定义文本 + 拒绝理由 + 提交/拒绝 | 🟡 选项 pills 是真实按钮但**未加 `gaze-target`、未做 60px 提升**（C-T16 第 2 条的可选项未做），高度由 `.ctrl-btn` 56 令牌决定；提交/拒绝主按钮有 gaze 标记；自定义输入与理由靠 IME（无语音） | ✅ | ✅ | 🟡 | `InputRequestCard.tsx:62-112,188-233`；`C-T16-input-request-gaze.md:26-27` |
| 20 | 会话设置面板（agent 可改配置） | 🟡 触发钮 min 44、关闭 44、控件 min 44（`session-settings.css` 用 rem）；标准 select/input | ✅ | ✅ | 🟡 44px 低于 60 地板但可点 | `SessionSettingsPanel.tsx:130-210`；`components/session-settings.css` |
| 21 | 启动 agent：项目/任务 select、provider 卡片、权限四档、模型 select、host 选项、首条 prompt、启动 | 🟡 全表单原生控件；provider 是大卡片按钮（aria-pressed）；权限档选项 min 56；目录浏览用 select 逐级导航 + 父目录/选择按钮；prompt textarea 无语音 | ✅ | ✅ 表单键盘完整；启动有 busy/失败/重试首消息分支 | 🟡 长 prompt 靠 IME | `AgentLaunchPanel.tsx:121-174,177-300,365-402,405-661,759-917`；`CreateOrImportSheet.tsx:76-121`（标题有语音） |
| 22 | 导入 Mac 原生会话：扫描、全选、行勾选、单行导入、批量导入、回执 | 🟡 每行有独立「导入」大按钮（56px）可绕过 checkbox；行内 checkbox 仅 22×22 且**未被 label 包裹**（`NativeSessionRow`），眼手点小框困难；全选 checkbox 在 label 内（文字也可点）；批量按钮 56 | ✅ | ✅ | 🟡 行勾选框偏小 | `CreateOrImportSheet.tsx:419-450,453-518,542-589`；`features/hosts/hosts.css`（`.import-row-check 22px`） |
| 23 | 差异审阅：worktree 切换、文件树展开/选择/分页 | 🟡 树行 `.files-tree-row` min-block 56、17px 字；展开/选文件都是整行按钮；show-more/load-more 为 ctrl-btn | ✅ | ✅ | ✅ | `FileTreeBrowser.tsx` 全文；`features/files/files-features.css:52-60` |
| 24 | 行评论：锚定按钮、评论线程、删除、评论 composer | 🟡 行评论钮是 56×56 透明热区（图标 14px）；评论删除钮仅 28×28；composer 取消钮 min 32；评论 textarea 无语音；提交为 56 主按钮 | ✅ | ✅ | 🟡 28px 删除钮眼手误触风险高 | `ReviewLineReader.tsx:101-108,146-154,168-227`；`features/review/review-features.css`（对应规则块） |
| 25 | 阅读搜索 / 复制输出 / 审阅模式切换 | 🟡 搜索输入与导航/关闭钮 min 44；复制钮 min 36；模式切换钮 min 56 | ✅ | ✅ | 🟡 部分 36–44px | `ReadingSearchBar.tsx`；`features/reading/reading-features.css`；`CopyOutputButton.tsx` |
| 26 | 终端：创建/选择/接管/重连/分离 + xterm 敲键 | 管理动作 🟡（rail 按钮/头部按钮均 ctrl-btn 56）；**敲键 ❌/🟡**：xterm 隐藏 textarea 聚焦后靠系统 IME，无 Ctrl/Esc/Tab/方向键条、无语音；PICO IME 对控制键组合支持待真机 | ✅ 管理动作射线可点；终端内敲键同样依赖 IME/键盘 | ✅ **物理键盘完整**（xterm `onData` 直通 PTY，`packages/terminal-view/src/index.tsx:98-101`） | 🟡 触屏软键盘可用但缺终端控制键 | `TerminalPaneView.tsx`；`packages/terminal-view/src/index.tsx:227-259`；`spatial-terminal-theme.ts` |
| 27 | 原生 3D 拓扑：节点选择（项目/任务/工作树/会话） | ✅ 官方 `detectSpatialTapGesture` + 实体碰撞/交互/悬停组件 + 命中盒加大；捏合即聚焦并跨窗同步；有 Press 触觉（仅右手）；密度溢出有 View-all 兜底 | ✅ 同一手势 API 覆盖手柄射线扳机 | ➖ 原生体积无键盘焦点路径（回到主窗列表可完成同等选择） | ➖ | `BuffinTopologyVolume.kt:127-151,598-668`；`TopologyVolumeLayout.kt` |
| 28 | Web 拓扑（SVG 兜底 / WebSpatial runtime）：节点 dwell/点击、轨道旋转、键盘 | ✅/🟡 dwell 状态机 + 进度环 + click 双缝；SVG 拖拽 orbit（7px 阈值 + pointer capture）；节点钮 min-height 60；键盘 focus 触发 dwell | 🟡 手柄射线在 WebView 内走点击；dwell 由 pointerenter 喂入，射线 hover 是否产生 pointerenter 待真机 | ✅ 键盘 Tab+Enter；鼠标拖拽 orbit/点击 | ✅ 触摸拖拽 orbit | `TopologyStage.tsx:156-299`；`styles/topology.css` `.topology-node` |
| 29 | 分离窗口开关与跨窗聚焦同步 | ✅ 原生桥开/关固定 id 容器；web 菜单/头部关闭钮与原生关闭双向；`buffin:focus` 广播到所有文档并按路由切换 | ✅ | ✅ | ✅ | `BuffinPicoHostBridge.kt:90-132`；`SpatialSessionState.kt:441-513`；`src/spatial/pico-host.ts:453-507` |
| 30 | 原生加载/失败覆盖层（含重试） | ✅ Compose `NeutralChromeButton` 60dp；加载态无动作、失败态重试触发 reload | ✅ | ✅ | ✅ | `BuffinMainCockpit.kt:112-128,132-199`；`BuffinDiffWindow.kt:59-75` |
| 31 | 麦克风/通知运行时权限系统对话框 | ➖ 系统 UI，眼手/手柄/触摸均可操作；授权结果有回调与错误事件 | ✅ | ✅ | ✅ | `LaunchActivity.kt:20-49,79-93` |
| 32 | 触觉反馈 | 🟡 仅拓扑节点捏合有一次 Press 触觉且固定右手（裸手/左手路径待核）；WebView 内 31 类动作无 `navigator.vibrate`、桥无 haptic 命令 | ✅ 拓扑右手柄；其余无 | ❌ 桌面无 | ❌ WebView 无振动调用 | `BuffinTopologyVolume.kt:104,134-139`；全 `apps/spatial/src` grep `vibrate/haptic` 零命中 |
| 33 | 系统通知点击回跳 | ✅ 通知 PendingIntent 带 extras → 主 Activity → focus 事件跳会话 | ✅ | ✅ | ✅ | `BuffinNotificationController.kt`；`LaunchActivity.kt:59-69` |

**矩阵小结**：

- **DOM 工作台（出货 APK 的主路径）**：33 行中除 #16（图片选图器）与 #26（终端敲键）外，所有流程在代码层都有完整的原生控件闭环，且热区/语义/焦点/动效降级普遍达标；眼手能否真正完成取决于 PICO 对「Spatial Compose → AndroidView → WebView」的输入合成与 IME，这是 T04 真机战役的首要验收项。
- **原生拓扑体积**是唯一不依赖 WebView 输入映射的眼手一等表面，手势、命中盒、反馈、溢出兜底齐备，工程质量高；触觉只覆盖一处且手别写死。
- **键鼠兜底**在 Web 层完整（桌面浏览器 `bun run dev:spatial` 即可全功能预览，README 已说明普通浏览器无原生桥时连接屏可用）；物理键盘接头显时终端与表单完全可用。
- **多模态文本**是眼手体验的短板集中区：语音只覆盖 2 个字段，其余长文本靠 IME；配对链接这种超长串尤其不适合凝视+虚拟键盘。

---

## 3. 缺口清单（按严重度，附文件:行）

### P1 — 眼手主路径上的真实断点或未闭环证据

| ID | 缺口 | 位置 | 失败场景与后果 |
| --- | --- | --- | --- |
| B1 | **终端缺少眼手/触屏可完成的按键输入层**：xterm 只转发隐藏 textarea 的 `onData`，空间客户端没有 Ctrl/Alt/Esc/Tab/方向/Enter 的键条，也没有把语音接入终端 | `apps/spatial/src/components/TerminalPaneView.tsx:242-252`；`packages/terminal-view/src/index.tsx:98-101,229-240`；`apps/spatial/src/components/spatial-terminal-theme.ts` | 无手柄且不接物理键盘时，用户能创建/接管/查看终端，但无法发 `Ctrl+C` 中断、`Tab` 补全、`Esc`、方向键或输入命令；PICO IME 能否送出控制组合键未验证。产品文档把「Take over terminal when you want to type in the shell」作为正常流程（`docs/user/pico-space-pro.md` 末段），该承诺在眼手语境下没有应用层保障 |
| B2 | **APK WebView 未实现文件选择，图片附件按钮是死控件**；且图片提交缝未接线 | `apps/pico-apk/app/src/main/java/dev/buffin/spatial/ui/BuffinSpatialWebView.kt:140-236`（只设 `webViewClient`，全文件无 `WebChromeClient`；全 `apps/pico-apk` 源码 grep `WebChromeClient/onShowFileChooser` 零命中）；`apps/spatial/src/features/composer/PictureAttachments.tsx:156`（`inputRef.current?.click()`）；`apps/spatial/src/components/SessionFoldView.tsx:495-503`（未传 `onSubmitComposer`）；合同 `docs/iterate/contracts/E-T21-composer-pictures.md` | 头显上凝视+捏合点图片按钮，隐藏 `<input type=file>` 触发但无 `onShowFileChooser` 承接，系统选择器不出现，按钮无任何反馈；桌面浏览器选图后发送被 `ComposerPictureSection` 的 transport-pending 提示拦截（`PictureAttachments.tsx:199-201`）。眼手用户遇到的是「点了没反应」的死控件，比功能缺失更伤可信度 |
| B3 | **眼手核心映射与 IME 零真机证据**：T16 合同自标 real-device-pending 归 T04；本审计时 `adb devices` 仅 `127.0.0.1:15555 offline` | `docs/iterate/contracts/C-T16-input-request-gaze.md:36-41`；本审计实测 adb 状态 | 矩阵中全部 🟡 行（DOM 点击合成、select 原生弹层、`<dialog>`/Popover、textarea 唤起 PICO IME 与中文组词、WebView 滚动、Pinch 拖拽 SVG orbit）都没有设备证据；若 PICO 对该 WebView 组合只投手柄射线或触摸而不投 gaze-pinch，整个工作台的眼手一等性需要靠应用层 dwell/射线补救（目前 shell 没有全局 dwell） |

### P2 — 标准一致性与反馈体系缺口

| ID | 缺口 | 位置 | 后果 |
| --- | --- | --- | --- |
| B4 | **60dp 热区地板未全量达成，且自动化守卫只测常量不测渲染**：Web 基础令牌 `--hit-min: 56px`；低于 60 的实际目标包括 `.composer-picture-add` min-height 44、`.reading-search-nav/close` 44、`.reading-search-input` 44、`.projects-search-input` 44、`.session-settings-*` 44、通知面板头/尾按钮 min-height 40、`.review-composer-cancel` min 32、`.review-comment-remove` 28×28、`.composer-picture-remove` 28×28、`.import-row-check` 22×22（独立行勾选框）、`summary` 44/48 | `apps/spatial/src/styles/tokens.css:123`；`features/composer/composer-features.css`（`.composer-picture-add`）；`features/reading/reading-features.css`；`components/session-settings.css`；`features/notifications/notifications.css:91-95,247-251`；`features/review/review-features.css`；`features/composer/composer-features.css`（`.composer-picture-remove`）；`features/hosts/hosts.css`（`.import-row-check`、`.connect-advanced > summary`）；`components/approval-reason.css` | 对照本仓 SP-ERG-001「交互目标至少 60px/60dp，否则 1.75m 凝视+捏合易误触」（`tools/spatial-lint/src/rules.mjs:230-240`）与共享上下文的 60×60dp 硬标准，28–44px 的小目标在凝视选点时误捏概率高；`SpatialErgonomicsSpecTest` 只断言 `BuffinSpatialMetrics.HitTargetMin >= 60.dp`（`app/src/test/java/dev/buffin/spatial/SpatialErgonomicsSpecTest.kt:11-20`），该常量仅 `NeutralChromeButton` 使用，Web 侧无全量渲染尺寸审计（`gaze-shell.browser.test.tsx` 只断言左翼两个目标）。`gaze.css:5` 注释「keeps marked targets at the SpatialErgonomicsSpec floor (>= 60px target…)」的措辞强于实际覆盖 |
| B5 | **dwell 机器未接 shell，`data-gaze-target` 是死标记**；且 `ApprovalCard` 多个同类 option 复用同一 `data-gaze-target` id | `apps/spatial/src/spatial/gaze-input.ts`（仅 `TopologyStage.tsx:163` 消费）；标记点见 `ApprovalCard.tsx:112`（`approval-approve/decline` 对多 option 重复）、`InputRequestCard.tsx:205,220` 等；全 src 无 `data-gaze-target` 查询 | 应用没有自己的凝视保持确认与进度反馈，眼手激活完全押在平台 pinch 映射上；若未来按标记做全局 dwell，重复 id 会导致目标错乱。C-T16 建议的卡片主操作 dwell 未落地 |
| B6 | **触觉覆盖极薄且手别硬编码**：全仓唯一 haptic 调用是拓扑 tap 的 `HandController.Right`；WebView 无 `navigator.vibrate`、原生桥无 haptic 命令；无空间音频/音效反馈 | `BuffinTopologyVolume.kt:104,134-139`；`apps/spatial/src` grep `vibrate/haptic` 零命中；`bridge/BuffinPicoHostBridge.kt` 命令集无 haptic | 审批通过/拒绝、发送消息、选中节点、破坏性「忘记电脑」等关键动作缺少触觉确认；左手捏合或裸手场景下 `HandController.Right` 的反馈可能落空（异常被吞）。对照共享上下文「触觉反馈、空间音频」的商店级要求与本批成熟应用的分级触觉（如 spatialfiles 的 18/14/28ms 三档），这是明显的体验落差 |
| B7 | **语音输入覆盖不均**：仅主 composer 与任务标题接入 `useVoiceDictation`；配对链接、InputRequest 自定义答案/拒绝理由、Approval 拒绝理由、行评论、启动首条 prompt、搜索框均无麦克风入口 | 接入点 grep：`AgentComposer.tsx:234`、`CreateOrImportSheet.tsx:290`；未接入字段见 `PairingLinkField.tsx`、`InputRequestCard.tsx:101-108,190-198`、`ApprovalCard.tsx:90-98`、`ReviewLineReader.tsx:204-214`、`AgentLaunchPanel.tsx:608-617` | 眼手用户处理长文本（尤其配对 offer 这种长串）时只能用 IME 逐字凝视输入；已有成熟语音桥却只覆盖两个字段，投入产出比最高的扩展就是把 `useVoiceDictation` 复用到理由/评论/prompt 类 textarea |
| B8 | **配对链接到头显的交付路径缺少应用内引导与剪贴板辅助**：QR 只在 Mac 终端；APK 无扫码能力；手动字段是 password 且无「粘贴」按钮（WebView 长按粘贴依赖系统菜单） | `apps/cli/src/commands/pair.ts:91-104`；`PairingLinkField.tsx:15-23`；`AndroidManifest.xml` 无 CAMERA；`docs/user/pico-space-pro.md:11-17` | 新用户在头显前拿到链接后，「在头显打开链接」具体用哪个应用、`buffin://` scheme 是否被 PICO 浏览器正确处理并回到本应用，没有应用内说明，也没有一键读剪贴板；首配是留存第一关 |

### P3 — 健壮性与一致性小项

| ID | 缺口 | 位置 | 说明/建议 |
| --- | --- | --- | --- |
| B9 | `SpaceWebAppLauncher` 全仓无调用方 | `apps/pico-apk/app/src/main/java/dev/buffin/spatial/bridge/SpaceWebAppLauncher.kt` | 预留的 WebSpatial runtime 交接代码；要么在连接/关于页接上「在 PICO 空间浏览器中打开」，要么删除以免误导。注意它与当前「内嵌 WebView + 原生容器」主路径是两套载体 |
| B10 | 副窗 `BuffinDiffWindow` 未注册 `OnBackInvokedCallback`（主窗有） | `BuffinDiffWindow.kt:25-77` vs `BuffinMainCockpit.kt:61-91` | 副窗内系统返回的行为依赖 PICO 容器默认处理（可能关窗或无反应），未像主窗那样转发 `buffin:back`；副窗当前无模态 sheet，风险低，但返回链应统一并真机核对 |
| B11 | 无 `androidTest` 仪器测试目录；空间手势/Compose 交互只有 JVM 常量与布局测试 | `apps/pico-apk/app/src/androidTest` 不存在；`app/build.gradle.kts:161-162` 声明了 espresso 依赖但无源码 | `detectSpatialTapGesture` 命中路由、容器生命周期、WebView 桥消息顺序没有仪器/真机测试；建议 T04 后补关键路径的设备侧冒烟（或用 `spacepro` CLI soak） |
| B12 | 若干 CSS 尺寸意图互相覆盖：`.notification-dismiss` 写 36×36 但同元素带 `.ctrl-btn--icon` 的 56×56 与 `.ctrl-btn` 的 min 56；`.review-comment-remove`/`.composer-picture-remove` 是纯 28px 无透明热区扩展 | `notifications.css:229-234` + `workbench.css:158-162`；`review-features.css`、`composer-features.css` | 实际热区多数被 min 约束救回，但 28px 的评论/图片删除钮没有外层热区；建议统一「视觉尺寸 + 透明命中盒 ≥60」模式（本仓 spatialfiles 评审记录的 `FilesOverflowButton` 做法可参考） |
| B13 | WebView 开了 `setSupportMultipleWindows(true)` 但无 `WebChromeClient`，`window.open` 无承接 | `BuffinSpatialWebView.kt:160` | 当前分离窗全部走原生桥、bundle 内无 `window.open` 主路径，故无实际故障；与 B2 一起在补 `WebChromeClient` 时处理 `onCreateWindow`/文件选择 |
| B14 | `vibelab.yaml` 的 `features` 只声明 `controller_support` | `apps/pico-apk/vibelab.yaml:30-32` | 口径诚实（与 neoncoaster 的能力表同理）；T04 眼手验收通过后再按实际能力增补 `gaze`/`hand_tracking` 类声明，避免商店材料虚标 |

---

## 4. 覆盖评分（静态代码审计口径，满分 15）

| 子项 | 满分 | 得分 | 主要依据 |
| --- | ---: | ---: | --- |
| 眼手主路径完整性（无手柄全流程） | 5 | 4.0 | DOM 全原生控件闭环 + 原生拓扑显式手势 + 两处语音；扣分：终端敲键无键条/语音（B1）、图片选择器死路（B2）、长配对文本录入弱（B8）、核心映射未真机（B3） |
| 命中区 / 反馈 / 焦点 / 无障碍 | 4 | 3.0 | aria 语义、role/tab、aria-live、焦点陷阱与还原、reduced-motion/contrast/forced-colors 齐全，按压反馈统一；扣分：56px 基础令牌与多个 28–44px 目标（B4）、WebView 无触觉（B6）、dwell 进度只在 SVG 拓扑（B5） |
| 手柄 / 系统返回 | 2 | 1.6 | 标准射线→点击路径、主窗 OnBack 转发 `buffin:back`、拓扑手势 API 兼容手柄、权限与通知路由完整；扣分：触觉硬编码右手（B6）、副窗返回未转发（B10）、无手柄专项测试 |
| 键盘 / 鼠标 / 桌面兜底 | 2 | 1.8 | Web 层键盘完整（Esc、Enter 发送且处理 IME composition、辅助菜单键位、Tab 焦点环），桌面浏览器可独立运行；物理键盘下终端全功能；扣分：无终端控制键条对 VR 软键盘场景不友好（B1，物理键盘不受影响） |
| 文本输入多模态（IME / 语音） | 2 | 1.6 | 真实原生语音链路（权限、partial/final、RMS、按文档路由、无假数据）且接入两个高频字段；系统 IME 为全字段兜底但真机中文/控制键待核；扣分：语音覆盖窄（B7）、配对字段无粘贴辅助 |
| **合计** | **15** | **12.0** | 代码层眼手一等覆盖在本批 Codex 应用中居前；失分集中在「两个具体功能断点 + 尺寸/触觉一致性 + 零真机证据」，均为局部增量可修，不需要架构返工 |

与同批 `docs/reviews/input/neoncoaster.md` 的对照：Neon Coaster 的问题是 XR 沉浸主路径**代码级缺失眼手激活**（P0），且对外文档虚标；Buffin 不存在同类死路——它把全部复杂 UI 放在成熟 DOM 栈里，靠 PICO 平台输入合成获得眼手能力，并用显式 dwell/原生手势做增强。Buffin 的风险更偏「集成验证与最后一公里」：WebView×空间输入映射、IME、文件选择、终端键条。若 T04 真机走查通过且 B1/B2/B4 修复，评分可达 13.5–14。

---

## 5. 修复建议（具体到模块，按优先级）

以下为给 Buffin 集成主线的修改建议（本任务不改代码）；每条都标注了落点与验收方式。

### P1：打通眼手最后一公里（建议在 T04 设备战役前或同期）

1. **终端眼手键条（B1，约 1–1.5 人日）**：在 `apps/spatial/src/components/TerminalPaneView.tsx` 的 `LiveTerminal` 上方加一行 ≥60px 高的终端键条组件（`Esc`、`Tab`、`Ctrl` 组合态、`Ctrl+C`、`Ctrl+D`、`↑↓←→`、`Enter`），按键通过 xterm 实例的 `terminal.input`/`paste` 或直接向 `connection.write` 发送对应字节（`packages/terminal-view` 可暴露一个 `sendInput(data)` 句柄，复用现有 `terminal.onData` 同一条写缝）；键条按钮加 `gaze-target` 与 `data-gaze-target`。可选第二步把 `useVoiceDictation` 的 final 文本 `connection.write(text + '\r')` 或粘贴进终端。验收：浏览器测试模拟 `onData` 字节断言 + 真机无手柄完成 `ls`、`Ctrl+C`、Tab 补全。
2. **WebView 文件选择 + 图片提交闭环（B2，约 2–3 人日，跨 Kotlin/TS）**：在 `BuffinSpatialWebView` 的 WebView 上设置 `WebChromeClient` 并实现 `onShowFileChooser`（用 `ActivityResultLauncher` 或 `startActivityForResult` 承接 `ACTION_GET_CONTENT`，把 `Uri[]` 回传 `FilePathCallback`；注意 `LaunchActivity` 是 `SpatialLaunchActivity`，结果回调要落在 Activity）；同时按 E-T21 合同在 `BuffinLocalBridgeServer` 增加带 bridge token 校验的 `/api/blob/*` 代理（或经 E2EE 隧道），在 `LiveDaemonHandle` 增加 `uploadComposerPicture`/`submitComposerMessage`，由 `SessionFoldView` 给 `AgentComposer` 传 `onSubmitComposer`。在链路就绪前，把 `PicturePickerButton` 在 `hasNativePicoHost()` 且桥不支持时禁用并给「即将支持」提示，消除死控件。验收：JVM/仪器测试 + 真机选图发送到 agent。
3. **T04 真机眼手验收（B3，设备时间约 0.5–1 天）**：按第 6 节清单执行，重点记录 WebView 内 gaze-pinch 的事件形态（是否合成 `pointerdown/click`、有无 `pointerenter/hover`）、IME 唤起与中文组词、原生 `<select>` 弹层、Popover/`<dialog>`、滚动与 Pinch 拖拽。若发现 gaze 不合成点击，则在 shell 层落地全局 dwell（见下条）作为应用内一等激活。

### P2：一致性与反馈（约 2–3 人日，可并行）

4. **热区令牌对齐 60（B4，约 0.5–1 人日）**：把 `--hit-min` 从 56 提到 60（或新增 `--gaze-hit-min: 60px` 并让所有 gaze 主目标使用），对 28/32/36/40/44px 的小控件统一用「视觉尺寸 + `::before` 透明命中盒 / 外层 padding」扩到 ≥60×60（评论删除、图片删除、dismiss、搜索导航、session-settings 控件、通知紧凑钮、行 checkbox）；把 `SpatialErgonomicsSpecTest` 的思路扩展为**渲染尺寸测试**：在 `tests/` 新增浏览器测试，挂载完整 shell（或复用 `gaze-shell` harness），枚举所有 `button,[role=button],summary,input[type=checkbox]` 的 `getBoundingClientRect()`，断言主路径目标 ≥60、次要图标钮热区 ≥60（视觉可小）。同步修正 `gaze.css:5` 注释，使其只陈述实际提升的选择器。
5. **全局 gaze dwell（B5，约 1–1.5 人日，仅在 T04 证明平台映射不足时优先）**：在 `App`/shell 层用事件委托监听 `pointerover/pointerout/focus`，对 `[data-gaze-target]`（或所有 `.gaze-target`）复用 `GazeDwellMachine`，dwell 完成时对目标调用 `click()`（或派发 `PointerEvent`/`MouseEvent`），并在目标内渲染统一进度环；确保 dwell 激活与随后 pinch 的 click 不重复动作（机器已有 `activatedFor` 单次语义，DOM 侧需在 dwell 激活后抑制同一目标的下一次 click 约 300ms，或让 dwell 只作为平台映射缺失时的兜底开关）。修正 `ApprovalCard` 重复 id（用 `data-gaze-target={option.optionId}` 之类唯一值）。
6. **触觉与反馈（B6，约 1 人日）**：在 `BuffinPicoHostBridge` 增加 `haptic(type)` 命令（经 `LocalHandControllerHaptic` 不可用于 WebView 文档——需要在 Activity/容器层提供一个可从桥调用的 haptic 入口，按当前交互手或默认右手触发 `Press`/`Confirm`/`Destructive` 三档），Web 侧在审批决议、发送、中断、忘记电脑、拓扑选中处调用；拓扑 tap 的 `HandController.Right` 改为使用手势事件携带的手别（若 SDK `tapValue` 提供）或对左右手都尝试。WebView 内也可先试 `navigator.vibrate(10)` 并在真机确认 PICO WebView 是否支持。
7. **语音覆盖扩展（B7，约 0.5–1 人日）**：把 `useVoiceDictation` 接入 `ReviewCommentComposer`、`ApprovalCard`/`InputRequestCard` 的理由 textarea、`AgentLaunchPanel` 的 prompt、`PairingLinkField`（语音输入链接不现实，但可加剪贴板粘贴按钮：原生桥加 `readClipboard` 或 WebView 内 `navigator.clipboard.readText()` 待真机权限）。

### P3：清理与口径（约 0.5 人日）

8. 接上或删除 `SpaceWebAppLauncher`（B9）；给 `BuffinDiffWindow` 补与主窗一致的返回转发（B10）；整理通知/评论/图片删除钮的热区 CSS（B12）；补 `WebChromeClient` 时一并处理多窗口（B13）；T04 通过后更新 `vibelab.yaml` features 与用户文档的输入口径（B14、B8 引导文案）。

### 对 `pico-space-pro-kit` 自有应用的复用清单

- **直接可搬的模式**：`GazeDwellMachine` 的纯状态机 + 注入时钟设计（与本仓各 XR 应用的测试时钟约定一致）；`gaze.css` 的 `.gaze-target` 按压语言与 `prefers-reduced-motion` 降级；「常量契约测试 + 浏览器 `getBoundingClientRect` 实测」双层尺寸守卫（建议把后者沉淀进本仓 `tools/spatial-lint` 或 vibelab 检查）。
- **原生侧可借鉴**：Spatial ECS 节点命中盒 padding 系数（盒 +18mm、球 +14mm）、`CollisionComponent(TRIGGER_LITE)` + `InteractableComponent` + `HoverEffectComponent` 三件套、密度溢出时焦点项置换布局、跨容器 `buffin:focus` 广播。
- **必须避免的坑**：WebView 宿主不实现 `WebChromeClient` 会让所有文件输入静默失效；热区令牌 56 与对外宣称的 60 地板不一致且测试只守常量；触觉硬编码单只手；语音桥只接一个输入框导致能力浪费。
- **流程结论**：Codex 集成仓的合同/分区（T16/E-T21）与本审计的发现方式可纳入本仓对 `_wt/*/integrate` 的统一输入审计矩阵（即本次 `docs/reviews/input/` 系列），真机验收项应汇总进 W95 后续的设备战役。

---

## 6. 真机验证清单（T04 设备战役用，设备当前离线）

设备上线（USB PB3110… 或无线桥 `127.0.0.1:15555` 恢复）后，建议按下列顺序验收 Buffin Spatial（安装前先 `bun run build:spatial` 再 `./gradlew :app:assembleDebug`，或用 `scripts/spacepro-auto-pair.sh --no-import` 走自动配对）：

1. **环境与配对**：`adb devices` 确认；`spacepro system` 核对 PICO OS 6.3.x / Spatial SDK 运行时；走 `buffin pair` deep link 与手动粘贴两条路径完成配对，确认主座舱加载真实 bundle（非 fallback 占位页）。
2. **无手柄眼手主走查**（手柄关机/不配对，开启系统眼动+手追踪）：左翼选会话/任务、折叠轨、新建任务 CTA、设置语言、通知中心开/关/跳转；主 deck 切 tab、刷新、窗口工具分离拓扑/差异；打开创建 sheet 走「项目→任务（标题用语音）→选目录→启动 agent」；在会话里发消息（文字 + 语音各一次）、中断；对一张审批卡做批准/拒绝、对一个 InputRequest 做选项+自定义回答。记录每一步是否仅靠凝视+捏合完成、误触率与 dwell/按压反馈是否可感知。
3. **WebView 输入事件形态探测**：用 `adb` 或远程调试（WebView 可调试时）在页面注入只读监听，记录 gaze-pinch 时目标元素收到的事件序列（`pointerover/enter/move/down/up`、`click`、`touchstart`）、`pointerType`、是否有 hover 态；确认原生 `<select>` 弹出的是系统选择器且凝视可选；确认 `<dialog>` 与 Popover 在空间窗口内的渲染层级与关闭行为。
4. **IME 与文本**：聚焦 composer/理由/配对字段，确认 PICO 系统键盘唤起、中文拼音组词、退格/回车、密码字段；评估长链接粘贴路径（系统长按菜单或剪贴板）；验证 `RECORD_AUDIO` 授权弹窗与语音听写中文识别。
5. **终端**：创建终端 → 接管 → 用系统 IME 输入 `ls`、测试 Ctrl+C/Tab/Esc/方向键的实际可达性（对应 B1 键条的必要性结论）；验证分离终端窗与主窗的租约切换。
6. **图片**：在未实现 B2 前确认点图片按钮无反应（记录为已知缺陷）；修复后验证系统选择器、多选、chip 删除、发送到 agent 与 blob 桥。
7. **原生拓扑体积**：无手柄捏合项目/任务/工作树/会话各类节点（含最小的会话球与工作树盒），记录命中率与角尺寸舒适度；验证触觉是否出现、是否只在右手；「打开差异」是否开 `BuffinDiffWindow` 并带对 selection；溢出计数与 View-all；左手捏合。
8. **多窗口与返回**：主窗 + Diff 窗 + Topology 体积三容器同屏；跨窗选择同步（`buffin:focus`）；主窗 Y/B 返回关 sheet、副窗返回行为（B10）；通知点击回跳。
9. **有手柄回归**：射线点按全流程、扳机、触觉；蓝牙键盘/鼠标接入时的表单与终端；`prefers-reduced-motion` 系统设置下动效降级。
10. **稳定性**：`spacepro soak-test` 或长时间停留 + 多次开关容器/重载，观察 WebView 可见性 hack（`SpatialVisibleWebView` 强制 VISIBLE）下的渲染与内存；截图后用 PNG 魔数核验（头显休眠时 screencap 会失败）。

---

## 7. 本次审计的验证记录

- **通读源码**：`apps/spatial/src/` 全部 `components/`（28 个 tsx/css）、`features/`（composer/files/hosts/layout/notifications/projects/reading/review/settings/shell-settings/workflows）、`spatial/`（gaze-input、runtime、pico-host、scenes、panels、document-host、sync-channel）、`model/` 输入相关（use-voice-dictation、use-workbench、daemon-adapter 等）、`styles/` 全部 CSS、`main.tsx`/`App.tsx`/`index.html`/`app.webmanifest`；`apps/pico-apk` 全部 20 个主 Kotlin 文件（重点 `BuffinSpatialWebView.kt`、`BuffinMainCockpit.kt`、`BuffinTopologyVolume.kt`、`BuffinDiffWindow.kt`、`BuffinPicoHostBridge.kt`、`VoiceDictationController.kt`、`SpatialSessionState.kt`、`LaunchActivity.kt`、`StagedPairing.kt`、`SpatialWebPolicy.kt`、`SpaceWebAppLauncher.kt`、`TopologyVolumeLayout.kt`、`BuffinThemeTokens.kt`）、Manifest、Gradle、vibelab、JVM 测试与 T16/T21 合同、用户文档。
- **自动化测试复跑（审计基线 worktree，未改代码）**：
  - `apps/spatial` 下 `vitest run tests/gaze-input.test.ts tests/action-surfaces.test.tsx` → **2 个文件、11 个测试全部通过**（含 dwell 状态机注入时钟 5 例与 60/17 常量契约）。
  - 仓库根浏览器层 `vitest run --config vitest.config.browser.ts apps/spatial/tests/gaze-shell.browser.test.tsx`（本机 headless Chromium）→ **1 文件、2 测试通过**：实测展开态新建 CTA 与导航行 `getBoundingClientRect` ≥60、标题字号 ≥17、按压 CSS 规则存在、点击动作接线不脱离；折叠轨 56px 取舍被锁定。
  - 同配置运行 `topology-pane.browser.test.tsx`、`shell-surfaces.browser.test.tsx`、`layout-dock.browser.test.tsx` → **3 文件、9 测试全部通过**（含真实浏览器中的 dwell 激活与布局断言）。
  - `apps/pico-apk` 下离线 Gradle `:app:testDebugUnitTest --tests dev.buffin.spatial.SpatialErgonomicsSpecTest`（JDK 21、`--offline --max-workers=2`）→ **BUILD SUCCESSFUL**；`TEST-dev.buffin.spatial.SpatialErgonomicsSpecTest.xml` 记录 `tests=2 skipped=0 failures=0 errors=0`。
- **设备状态**：`adb devices` → `List of devices attached` 仅 `127.0.0.1:15555 offline`，无 USB 设备；未装机、未做真机交互。
- **工作区边界**：审计前后 `git status --short`（worktree 指向 `_wt/buffin/integrate` 对应 gitdir）均无受版本控制文件改动；Gradle/Vitest 产物均在 gitignore 的 `build/` 与缓存中；本评审文件是唯一新增写入（位于看板文档仓 `docs/reviews/input/buffin.md`）。
- **未做事项**：未运行 spatial 全量测试与 `tsc`/lint（输入相关目标测试已覆盖核心断言；任务为只读审计）；未执行 APK  assemble（仓库已有构建产物且本次不验证打包）；未做浏览器可视化走查（浏览器测试已覆盖布局尺寸与事件）；未审计 `apps/desktop`/`apps/cli` 的输入（不在本任务范围，仅引用 `buffin pair` 行为）。

## 8. 相关文件索引（审计对象内相对路径）

- Web 输入核心：`apps/spatial/src/spatial/gaze-input.ts`、`apps/spatial/src/styles/gaze.css`、`apps/spatial/src/components/TopologyStage.tsx`、`apps/spatial/src/components/TopologyPane.tsx`、`apps/spatial/src/App.tsx`、`apps/spatial/src/main.tsx`、`apps/spatial/src/spatial/runtime.ts`、`apps/spatial/src/spatial/scenes.ts`、`apps/spatial/src/spatial/pico-host.ts`、`apps/spatial/src/spatial/document-host.ts`、`apps/spatial/src/spatial/panels.ts`
- Web 交互表面：`apps/spatial/src/components/LeftWingNav.tsx`、`PrimaryDeck.tsx`、`AgentComposer.tsx`、`ApprovalCard.tsx`、`InputRequestCard.tsx`、`ConnectionSheet.tsx`、`EmptyConnectCard.tsx`、`PairingLinkField.tsx`、`CreateOrImportSheet.tsx`、`AgentLaunchPanel.tsx`、`TerminalPaneView.tsx`、`SessionFoldView.tsx`、`SessionSettingsPanel.tsx`、`ReviewLineReader.tsx`、`NotificationCenter.tsx`
- Web 特性与样式：`apps/spatial/src/features/composer/`（`PictureAttachments.tsx`、`ComposerAssistMenu.tsx`、`composer-keyboard.ts`）、`features/files/FileTreeBrowser.tsx`、`features/review/`、`features/notifications/notifications.css`、`features/layout/LayoutDock.tsx`、`features/settings/PermissionTierSelect.tsx`、`src/model/use-voice-dictation.ts`、`src/styles/tokens.css`、`src/styles/workbench.css`、`src/styles/topology.css`
- 共享终端：`packages/terminal-view/src/index.tsx`
- Android 壳：`apps/pico-apk/app/src/main/AndroidManifest.xml`、`app/build.gradle.kts`、`vibelab.yaml`、`app/src/main/java/dev/buffin/spatial/Main.kt`、`platform/LaunchActivity.kt`、`platform/StagedPairing.kt`、`ui/BuffinMainCockpit.kt`、`ui/BuffinSpatialWebView.kt`、`ui/BuffinDiffWindow.kt`、`ui/BuffinTopologyVolume.kt`、`ui/TopologyVolumeLayout.kt`、`ui/BuffinThemeTokens.kt`、`bridge/BuffinPicoHostBridge.kt`、`bridge/SpatialWebPolicy.kt`、`bridge/VoiceDictationController.kt`、`bridge/SpaceWebAppLauncher.kt`、`bridge/SpatialDocumentHost.kt`、`state/SpatialSessionState.kt`、`notify/BuffinNotificationController.kt`
- 测试与合同：`apps/spatial/tests/gaze-input.test.ts`、`tests/gaze-shell.browser.test.tsx`、`tests/topology-pane.browser.test.tsx`、`tests/action-surfaces.test.tsx`；`apps/pico-apk/app/src/test/java/dev/buffin/spatial/SpatialErgonomicsSpecTest.kt`；`docs/iterate/contracts/C-T16-input-request-gaze.md`、`docs/iterate/contracts/E-T21-composer-pictures.md`；`docs/user/pico-space-pro.md`；`scripts/spacepro-auto-pair.sh`、`scripts/spacepro-auto-pair.mjs`
