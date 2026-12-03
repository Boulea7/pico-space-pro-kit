# PR #1 四份评审合并报告：Boulea7/neon-coaster-xr

- PR：`Boulea7/neon-coaster-xr#1`《feat(game): board Rainline City, Arcane Castle and Tidepost Run》，分支 `feat/station-boarding` → `main`，状态 OPEN、MERGEABLE。
- Head sha：`a82d811bd22b63f72555ad215fd8a1a83d63ce51`（base `65be2f85d91849354c5a3b7f7684ca2bb85441be`）。
- 合并来源：correctness、uiux、security、intent 四份独立评审。
- 复核方式：用 `gh pr diff 1 -R Boulea7/neon-coaster-xr` 拉取完整 diff（8283 行），对照 head 源码、测试、Android 工程、CI（run `47183411744`：WebXR typecheck/test/build、Android test/lint/assembleDebug、16KB/R1001、Zero-Leak、GitGuardian 全部 pass）与 PR 正文逐条抽查。本地 checkout 恰在该 head OID、工作树干净。
- 标记约定：`[已核实]` 表示已在 head 代码/diff/CI/PR 正文中直接确认；`[待核实]` 表示代码路径成立但结论依赖真机、运行时或仅图片观察。

## 一句话结论

**需修改后合并；参赛提交还需真机验收闭环。** 工程质量高（真实物理、持久化与迁移测试、CC0 资产与许可、CI 完整、隐私面干净），四份评审均未发现崩溃或安全级 Blocker。但有 3 个已核实的用户可见回归/功能断裂必须在合并前修复（键盘快捷键、XR 内奖励横幅、`mr_cockpit` 模式接线），另有 1 个提交闸门（新路线与新 3D HUD 缺 head 真机证据）。不需要重做。

计数：阻断闸门 4 项（代码必修 3 + 真机证据 1）；主要问题 8 项；次要问题 26 项（合并去重，按文件分组）；复核中排除或降级 8 项说法。

## 抽查的 Top 主张与结论

| 原始主张 | 抽查结果 |
| --- | --- |
| 键盘 `1/2/3/C/R/L/M` 在站台/暂停被 `paused` 守卫吞掉（三份评审的 Major） | 属实。`game/src/core/main.ts:305` 守卫在 `:312-318` 分派之前；初始 `atStation=true、paused=true`（`game/src/core/gameEngine.ts:92,94`）；base 分支 handler 无条件分派（`65be2f8:game/src/core/main.ts:204-225`），是本 PR 引入的回归。 |
| `mr_cockpit` 不再驱动透视，`forcesMrPassthrough` 是死配置（intent M1） | 基本属实，触发路径需修正。该标志在 `game/src` 中只剩类型、描述符和断言测试引用；base `gameEngine.ts:259` 曾消费它。但 `main.ts:243-246` 的下拉 onchange 在 AR 选项可用时会自动把显示切到 `immersive-ar`，APK WebView 中该选项恒可用（host 桥恒在），所以"APK 内手动下拉选 MR"一条路径有补救；真正断裂的是冷启动持久化恢复、XR 内座舱循环、无 AR 环境三条路径。 |
| XR 沉浸模式下奖励/圈速/称号横幅不可见（uiux M1） | 属实。`main.ts:147` `overlay.hidden = inXr`，`#ui-toast` 在 `#overlay-root` 内（`game/index.html:118`）；`CockpitHudRenderState`（`game/src/core/cockpitHud3d.ts:24-37`）无任何横幅字段。 |
| XR 支持检测未完成时显示被重置为窗口，深链可能静默开窗（三份评审） | 代码路径属实。`main.ts:171-178` 在 `xrSupportKnown=false` 时把 `display.value` 强制为 `screen`；检测是异步的（`gameEngine.ts:324-346`，初值 `:120`）；PICO 浏览器内无 `NeonCoasterHost`，`canOpenBrowser=false`。实际误触概率 `[待核实]`（取决于冷启动/XR 查询耗时）。 |
| PICO 浏览器拉起失败仍向 web 报"已打开浏览器请点开始"（三份评审） | 属实。`MainActivity.kt:62-92` 桥方法返回 `Unit`；`launchInPicoWebXrBrowser`（`:200-223`）失败只 Toast；JS `main.ts:272` 无条件置 `browserLaunch`。`launchFailed` 文案已存在（`game/src/core/i18n.ts:19`）但此路径用不到。 |
| Tidepost 被排除在共享 draw-call/契约测试外（correctness #4、intent m6） | 属实。`game/src/worlds/worlds.test.ts:199` 循环只含两个旧世界；Tidepost 仅有 `:171-197` 功能测试。 |
| 城堡魔杖水晶挂在 fallback 车壳下，GLB 加载后永久隐藏（intent m4） | 属实。`arcaneCastle.ts:1189,1194` 挂 `fallbackProw`，GLB 成功后 `fallback.visible=false`（`:1267-1269`）；解析 `castle-cowling.glb` 确认只有 1 个车壳 mesh、4 个材质，无水晶/光环。 |
| 安全面：loopback 服务器 CORS `*`、APK 为 debug 签名（security Minor 1/2） | 均属实。`LocalGameHttpServer.kt:181` 通配 CORS；`android/app/build.gradle.kts:34-43` release 复用 debug signingConfig。整体无密钥/无外发请求/无注入点，隐私扫描干净。 |

## 阻断项（合并/提交前必须闭环）

四份原始评审均未给出 Blocker 定级。以下 B1-B3 是多份评审重复、且已对照 head 核实的 Major 级回归/断裂，按合并闸门处理；B4 是参赛提交闸门。

### B1. 文档承诺的键盘快捷键在站台和暂停界面全部失效 `[已核实]`

- 位置：`game/src/core/main.ts:301-319`；文档 `README.md:198-202`。
- 事实：keydown handler 中 `P`/Escape 在 `:301` 之前处理；`:305` `if (snap.telemetry.paused) return;` 位于 `1/2/3`（`:312-314`）、`m`、`c`、`r`、`l`（`:315-318`）分派之前。引擎启动即 `atStation=true、paused=true`（`gameEngine.ts:92,94`），暂停视图同样 `paused=true`。因此站台按 `1/2/3`、暂停层按 `R/C/L/M/1/2/3` 全部无反应；鼠标/触摸路径正常。base 分支这些快捷键无条件生效，本 PR 重写 handler 时引入回归。
- 影响：桌面评审者或比赛演示者照 README 操作会看到"键盘导航坏了"；PICO 蓝牙键盘用户同样受影响。
- 修复方向：把守卫收窄到必须在乘坐中生效的动作——Space 射击（`:306-310`，且保留按钮聚焦时不触发的判断）和 `B` 时缓（引擎侧 `triggerBreachSlowMo` 本身也有状态拒绝）；把 `1/2/3`、`m`、`c`、`r`、`l` 移到守卫之外。这些入口在站台/暂停均安全：`switchTrack` 保持暂停态、`restartRide` 经 `resetRide(false)` 直接开新局并恢复、`setLocale/setChallengeMode/cycleComfortMode` 任意状态可用。注意 `:299` 的表单控件排除只覆盖 input/select/textarea，按钮聚焦时快捷键仍应工作（Space 已有按钮特判）。
- 验收：补 keydown 级测试或逐状态手工 QA（站台/乘坐/暂停/设置/XR 镜像），`npm test` 全绿。

### B2. XR 沉浸模式内所有奖励与结算横幅不可见 `[已核实]`

- 位置：`game/src/core/main.ts:147`（`overlay.hidden = inXr`）、`:212-214`（toast 只写 DOM `#ui-toast`）；`game/index.html:118`（toast 在 `#overlay-root` 内）；`game/src/core/cockpitHud3d.ts:24-37,100-162`（3D HUD 无横幅通道）；横幅数据源 `game/src/core/gameEngine.ts:713`（三邮戳 +600）、`:721,:728`（连击）、`:882-899`（圈速/新纪录/解锁称号/海邮送达）。
- 事实：所有玩法横幅只进 DOM toast；XR 会话中整个 overlay 被 `display:none` 语义隐藏，canvas 座舱面板只画仪表和按钮。骑手在头显里能听到音效、看到邮戳计数变化，但"集齐 +600""新纪录""解锁双语称号（如雨线王牌）""海邮已送达 12.3 s"这些关键反馈和本 PR 主打的称号保留功能在沉浸模式下视觉不可达；而称号在 UI 其他位置也没有入口（见 Z5）。
- 修复方向：扩展 `CockpitHudRenderState` 增加 `toastMessage`/`toastRemaining`（或直接传 snapshot 的 `toastMessage` 与剩余时间），在 `CockpitHud3D.update` 中于面板顶部或独立世界空间画布绘制居中玻璃胶囊、按剩余时间淡出；`main.ts` 组装 HUD state 处接线。窗口模式保留现有 DOM toast。
- 验收：桌面模拟 XR snapshot 或真机截图确认横幅绘制；为绘制签名/状态映射加测试。

### B3. `mr_cockpit` 挑战模式不再保证进入透视 `[已核实]`

- 位置：`game/src/modes/challengeModes.ts:61-75`（`forcesMrPassthrough: true` 在 `:73`）；`game/src/core/worldTypes.ts:22`（类型声明）；`game/src/core/gameEngine.ts:243-247`（`rideComfortMode` 不看挑战模式）、`:293-310`（`setChallengeMode/cycleChallengeMode` 只改 id 与持久化）、`:640-656`（透视环境只由 `xrSessionMode==='immersive-ar'` 触发）；`game/src/core/main.ts:114`（启动显示偏好不读 challenge/持久化模式）、`:243-246`（仅下拉 onchange 补救）；`README.md:81`（仍承诺"自动启用全彩透视座舱"）。
- 事实：`forcesMrPassthrough` 在 `game/src` 运行时代码中无任何消费者（只有类型、四个描述符、`physicsAndModes.test.ts:373,383` 的标志断言）；base 分支 `gameEngine.ts:259-262` 曾消费该标志强制 MR 状态，本 PR 重写后丢失。
- 已修正的边界（不照搬 intent 评审的全部场景）：在 APK 内嵌 WebView 的设置里手动把玩法切到 `mr_cockpit` 时，`main.ts:243-246` 会在 AR 选项未禁用时把 `preferredDisplay` 置为 `immersive-ar`；WebView 中 `canOpenBrowser` 因旧桥 `openPicoBrowser` 恒为真（`MainActivity.kt:57-60`），`ar=true`，显示选择器随之切到 MR，桥接 URL 也带 `display=immersive-ar` 和 `challenge=mr_cockpit`（`MainActivity.kt:75-86`）。这条手动下拉路径端到端可走通。
- 仍断裂的路径：
  1. APK 冷启动：`handleLaunchIntent` 加载的 URL 只有 `track/mode/lang`（`MainActivity.kt:190`），无 `display/challenge`；而玩法管理器会从 localStorage 恢复上次模式（`game/src/modes/index.ts:70` `options.initialMode ?? store.loadActiveMode()`）。若上次在 WebView 选过 `mr_cockpit`，冷启动站台玩法显示 MR 但显示方式仍是窗口，点开始走 `engine.setPaused(false)` 的窗口 ride（0.96×、目标开启、无透视）。
  2. 沉浸 VR 中暂停，点 3D 面板第二行的挑战按钮（`cockpitHud3d.ts:129` → `gameEngine.ts:566` `cycle_challenge`）循环到 `mr_cockpit`，会话仍是 `immersive-vr`，世界保持不透明。
  3. 无 AR 能力的桌面/浏览器：MR 下拉项被禁用（`main.ts:165` `mrChallenge.disabled = !ar`），但键盘 `C`（B1 修复后）和 `cycleMode()` 仍能选中该模式。
- 修复方向（二选一，推荐 a）：
  - a. 让"模式"与"显示"统一：启动时从 URL `challenge` 或持久化模式解析初始 `preferredDisplay`（`mr_cockpit` → `immersive-ar`）并同步 `#display`；所有切换入口（下拉、键盘 C/M、座舱 cycle、深链）走同一个 `resolveDisplayForMode`；XR 会话内循环到 MR 时提示需回站台以 AR 重进，或直接走会话切换；Kotlin 两条 URL 构造路径合并（见 X10）。
  - b. 把 `mr_cockpit` 从挑战顺序、下拉和座舱循环中移除，MR 只保留站台"显示方式"选择器，并把已持久化的 `mr_cockpit` 迁移为 `arcade`。
  - 无论选哪条：删除或真正消费 `forcesMrPassthrough`，并新增"选择 mr_cockpit → 解析出 immersive-ar 显示/AR 会话路径"的测试。

### B4. 头条新路线与新 3D HUD 没有 head 真机证据 `[缺口已核实；设备表现待核实]`

- 事实：PR 正文（当前 head 视图）明确写明：含 Tidepost 的 APK（正文记录其 SHA-256 为 `9a0dff6e…`）"A worn-headset run on the new route, the XR system menu and speaker playback remain untested on this build"；"Headset frame timing still needs measurement"；"Sustained headset frame rate, stereo comfort for a wearer and mixed-reality passthrough still need separate measurement"。`docs/media/` 中四张 headset 截图时间戳为 12 月 3 日，PR 正文注明取自 12 月 3 日旧构建（两张路线卡、旧名"霓虹夜城 2077"，媒体钉在旧 commit `f796602`）；Tidepost 全部素材是桌面截图/视频（`tidepost-postmarks-desktop.webp`、`rainline-city-desktop.webp`、唯一 17.3 s 视频为桌面录制）；`android/vibelab.yaml` 的 `videos: []`。新 `CockpitHud3D`（1024×420 画布映射 0.85×0.35 m 平面，锚点约 y≈0.87、z≈−1.16、倾角约 −0.26 rad；暂停行标签 27 px 画布字体、按钮行高 84 px）没有任何真机帧或交互录像。
- 性质：这不是代码缺陷，Node 测试和桌面 Chromium 不能替代立体渲染、手部捏合、GLB/MIME、内存与帧率验证；但 PR 把三条路线作为 PICO Space Pro 成品提交，这是合并/比赛提交的证据闸门。
- 修复方向：Codex 准备 head 构建、真机检查清单和捕获脚本；需用户在物理 PICO Space Pro 上执行：安装 head 对应 APK → 截三卡站台（雨线城/魔导城堡/潮汐邮路）→ Tidepost 归帆港与蓝潮洞邮戳 HUD 帧 → 眼手-only 完成盖章/暂停两排按钮/Back → 录短视频 → 记录 fps 与 99 分位帧时 → 验证 PICO 系统菜单静音/恢复与 MR 透视；结果回填 PR 媒体、APK SHA、`vibelab.yaml` videos。若硬件时间不可得，应在 PR 和提交套件中显式标注"Tidepost 仅桌面验证、真机待验"，不得暗示设备就绪。

## 主要问题

### Z1. 沉浸启动竞态：检测完成前点开始会静默进入窗口模式 `[已核实代码路径；触发待核实]`

- 位置：`game/src/core/main.ts:171-178`（`vr/ar` 取值与 `display.value` 回退）、`:248-255`（Start 直接读 resolved `display.value`）；`game/src/core/gameEngine.ts:324-346`（`detectXrSupport` 异步）。
- 事实：桥接交给 PICO 浏览器的 URL 带 `?display=immersive-vr`（`MainActivity.kt:80`），`main.ts:114` 记为 `preferredDisplay`；但首次 render 时检测未决，PICO 浏览器内无 host 桥，`vr/ar=false`，VR/MR 选项被隐藏禁用且 `display.value` 被赋为 `screen`。Start 按钮只受 `pendingLaunch` 控制、检测期间可点；该窗口内点击走 `mode==='screen'` 分支 `engine.setPaused(false)`，启动窗口 ride。检测完成后选择器才跳回 VR，但 ride 已开始。
- 关联小缺陷：邮件提示在 `main.ts:158-159` 按 `preferredDisplay` 选键盘文案，早于 `:177-178` 的 resolved 值；深链沉浸不可用而回退窗口时，提示文案与实际窗口操作不符（见 X1）。
- 修复：`!snap.xrSupportKnown` 期间保持请求的 `preferredDisplay` 为选中值，或禁用 Board 并显示"正在检测 XR…"；Start 先 `await engine.detectXrSupport()` 再决定分支；检测后请求不可用才显示 `xrUnsupported`。

### Z2. PICO 浏览器拉起失败仍向玩家报告成功 `[已核实]`

- 位置：`android/app/src/main/kotlin/dev/neoncoaster/xr/MainActivity.kt:62-92`（桥方法无返回值）、`:200-223`（失败仅 Toast）；`game/src/core/main.ts:264-272`（无条件 `launchNote='browserLaunch'`）。
- 事实：JS 桥无法观察 Activity 是否启动；`resolveActivity` 检查与 `startActivity` 之间存在竞态，且两处 `startActivity`（`:209,:219`）未包 try/catch。设备无 `com.picoxr.browser`/`com.pico.browser` 且无其他 VIEW 处理器时，原生只闪一个 Toast，页面持久显示"请在头显浏览器中点「开始乘坐」。"（`i18n.ts:18`），而浏览器从未打开；web 侧无失败/重试状态。由于旧桥 `openPicoBrowser` 仍存在，`canOpenBrowser` 恒真，JS 的 `launchFailed` 分支（`main.ts:273-275`，文案 `i18n.ts:19` 已就绪）在桥接路径上永远不会因"无浏览器"触发。
- 修复：`@JavascriptInterface fun openPicoBrowserWithSettings(...): Boolean`，仅在 `startActivity` 成功后返回 true，两条启动路径都 try/catch；JS 按返回值设置 `browserLaunch`/`launchFailed`；可顺带把原生失败原因回传。

### Z3. 宣称"凝视+捏合"，实际选择沿手部/控制器射线，HUD 命中无容差 `[代码已核实；真机命中率待核实]`

- 位置：`game/src/core/xrInput.ts:124-128`（`selectstart` 用 `getControllerRay(i)`）、`:217-224`（中心 gaze 射线）、`:241-246`（`getActiveAimRay` 优先活动控制器/手部源）、`:249-258`（HUD 精确射线-平面 UV）；`game/src/core/cockpitHud3d.ts:78-84`（矩形精确包含）；文案 `README.md:196`、`game/src/core/i18n.ts:51`、`android/vibelab.yaml:10`。
- 事实：会话请求 `hand-tracking`（`gameEngine.ts:364` 一带）；Three r174 把手部输入源并入 controller slot，捏合 `selectstart` 沿该手的 targetRaySpace 触发。只要有手/控制器源连接，悬停和捏合都走手部射线，HMD 中心 gaze 射线仅在 `activeControllerIndex<0` 时回退。座舱面板按钮没有世界目标那样的磁吸/半径容差。
- 风险场景：PICO Space Pro 纯眼手模式下，用户凝视暂停按钮、手自然放置时捏合，手部射线可能偏离 0.85×0.35 m 面板；`handleAimFire` 找不到 HUD 动作就改为射击，暂停/返回不可靠。世界邮戳有 `findBestTargetHit` 磁吸部分兜底，HUD 按钮没有。
- 修复：手部源的 select/hover 路由到座舱 HUD 时优先用中心 gaze 射线做面板命中（固定仪表盘适合凝视选择），或实现显式 gaze-pinch 路径；给 UV 命中加 slop 并扩大热区；在真机用仅手部（无控制器）走查并录屏；若确认保留手射线模型，则把 README/商店文案改成与实际模型一致。

### Z4. 站台没有操作指引；APK 窗口设置里显示桌面键盘文案 `[已核实]`

- 位置：`game/index.html:94,114`（`#controls-hint` 在默认 hidden 的 `#settings-controls` 内）；`game/src/core/main.ts:113`（`keyboardHint` 只看 `(any-pointer: fine)`）、`:182`（提示文案只按 `display.value==='screen'` 选 `controlsHintDesktop`）；字符串 `game/src/core/i18n.ts:50-51`；APK 默认 URL `MainActivity.kt:190`（无 display → 窗口）。
- 事实：站台常驻内容只有路线卡、显示方式选择和开始按钮；城市/城堡路线没有任何输入说明，仅 Tidepost 有 `#mail-hint`。APK 内嵌 WebView 默认解析为窗口显示，打开设置看到的是"拖动可环顾四周，点按目标或按空格射击。按 P 暂停。"——头显窗口里没有键盘。UI/UX 评审用 CDP 模拟 host 桥复现了该文案。
- 修复：在站台面板（设置之外）加常驻提示或一次性首次引导，按三态选文案：有 `NeonCoasterHost` 且窗口模式 → "在窗口中拖动环顾，点按目标射击；按系统返回键暂停或返回站台"；`(any-pointer: fine)` 且无 host → 现有键盘文案；VR/MR → `controlsHintXr`。

### Z5. 本地排行榜与 9 枚称号没有任何用户入口 `[已核实]`

- 位置：API `game/src/core/gameEngine.ts:312-318`（`getLeaderboard/getUnlockedTitles`）、快照 `:265`（`bestScore` 计算后无 UI 消费）；`game/src/core/main.ts` 与 `game/index.html` grep 不到任何 leaderboard/title 渲染；调试钩子 `main.ts:327-338` 也不暴露。宣传见 `README.md:77-82,225`。
- 事实：分数/称号真实写入 localStorage 且有 v1 迁移测试（`game/src/__tests__/physicsAndModes.test.ts:515-545`），但用户只能在圈速 toast 里看到解锁称号（XR 内还不可见，见 B2），没有屏幕查看历史最佳和 9 枚称号。该缺口部分预存（PR 前的 overlay 也无排行面板），但本 PR 重写了站台并继续宣传该特性。
- 修复：在站台加"战绩/称号"入口（小面板或抽屉，复用现有 API，按轨道/模式列 best 与称号网格），或至少在暂停摘要显示当前已解锁称号；若本期不做，裁剪 README/PR/vibelab 中"本地排行榜 & 9 枚可解锁称号"的承诺。

### Z6. 新 DOM/Back 状态机与 Tidepost 渲染契约缺少自动化测试 `[已核实]`

- 位置：`game/src/worlds/worlds.test.ts:199`（共享契约循环仅两个旧世界）、`:112-115`（地平线测试只断言 bank）、`:171-197`（Tidepost 功能测试）；`game/vitest.config.ts`（environment node）；无测试 import `main.ts`；Kotlin Back 协议 `MainActivity.kt:37-46`（`handled != "true"` 时回退系统返回）无测试，`LocalGameHttpServerTest.kt` 只覆盖服务器。
- 事实：本 PR 头条交互——view 推导（station/ride/paused/settings/immersive）、`backTarget` 路由、`handleBack()` 布尔返回、Kotlin 字符串契约回退——全部靠手动验证；Tidepost 新增约 1800 行程序化世界代码（`tidepostCoast.ts`、`coasterGeology.ts`、`tidepostHarbor.ts` 与两个 GLB）却不断言 `<260` draw call、`cockpitRoot.children`、`hudAnchor`、`muzzleAnchors` 契约；CI 日志有旧两路线 114/123 draw calls，Tidepost 无对应数字。
- 修复：把 view/back-target 推导抽成纯函数并覆盖全部 Back 转换与 launchNote 状态；引入 jsdom/happy-dom 做 keydown 测试（配合 B1）；加 Kotlin 侧 `gameBack` 协议测试（JVM 或 Robolectric）；把 `tidepostWorld` 纳入共享 mount/预算循环，断言按主题条件化（Tidepost 是 `postmark`，无 `drone/wraith/boost_gate` 要求），并输出 drawCalls；地平线测试补 `Math.abs(physics.sampleFrame(0).tangent.y) < 0.05`；深链测试补 `lang`/`challenge` 引导断言。

### Z7. 城堡中央魔杖水晶/光环在 GLB 加载成功后永久隐藏 `[已核实]`

- 位置：`game/src/worlds/arcaneCastle.ts:1189,1194`（`wandCrystal/wandHalo` 加入 `fallbackProw`）、`:1197-1201`（`ArcaneWandFocusTip` 锚点在 `cockpitRoot`）、`:1225-1229`（动画仅在 `fallbackProw.visible` 时执行）、`:1267-1270`（GLB 成功后 `cockpit.add(scene); fallback.visible=false`）；程序化侧灯 `:1168-1172`（`goldGlowMat`）。
- 事实：解析 `game/public/models/castle-cowling.glb`：仅一个 mesh（`Enamel | rolled bonnet.001`）和四个材质（pine enamel、champagne bronze、opaline lantern glass、saddle leather），没有水晶/光环节点。APK 经回环服务器可靠加载 GLB，因此生产中程序化魔杖焦点被隐藏、旋转/浮动/脉冲代码成为死代码；射击反馈只剩车厢灯笼（GLB 透镜脉冲有测试覆盖）和光束。若 GLB 加载失败，两个程序化侧灯也不会随射击脉冲（`updateWand` 只驱动 GLB 注册的 `lens`）。
- 修复：把 `wandCrystal/wandHalo` 挂到 `cockpitRoot` 下独立 `wandFocus` 组并定位到 `ArcaneWandFocusTip`，`fallbackProw` 只保留程序化车壳/灯座；或在 Blender GLB 中补水晶节点；`updateWand` 同时驱动程序化 `goldGlowMat` 的 emissive/缩放。

### Z8. 分发 APK 是 debug 签名且 debuggable，release 复用 debug 密钥 `[已核实]`

- 位置：`android/app/build.gradle.kts:34-43`（debug 默认 debuggable；release `signingConfig = signingConfigs.getByName("debug")`）；CI 只跑 `assembleDebug`；`skills/neon-coaster/SKILL.md` 快速开始安装 `app/build/outputs/apk/debug/app-debug.apk`；PR 正文公布的设备安装 SHA 对应 debug 包。
- 影响：比赛/侧载产物使用公开的 Android debug keystore，且 `android:debuggable=true`；获得 ADB 授权者可附加调试或 `run-as dev.neoncoaster.xr` 查看应用私有 WebView/localStorage（存储内容仅分数/称号/时间戳，无身份信息，实际风险低）；日后正式 release 签名包无法覆盖安装 debug 包。PR 中"Android verified the signing identity"的措辞强于 debug 密钥能提供的保证。
- 修复（提交分发前）：在仓库外生成专用 release keystore，经 Gradle 属性或 CI secrets 注入 `KEYSTORE_PATH/PASSWORD/KEY_ALIAS/KEY_PASSWORD`；构建 `assembleRelease`；断言 `debuggable=false` 与 v2/v3 签名；发布 release APK 的 SHA-256 并更新 PR 与提交物料。

## 次要问题与细节（合并去重，按文件分组）

### `game/src/core/main.ts`

- **X1 邮件提示取错数据源 `[已核实]`**：`main.ts:158-159` 用 `preferredDisplay === 'screen'` 决定键盘提示，而 resolved `display.value` 在 `:177-178` 才算出。深链请求沉浸但设备不支持、回退窗口时，Tidepost 邮件提示显示非键盘文案。把该写入移到显示解析之后并改用 `display.value`。
- **X2 浏览器交接提示在换路线后变陈旧 `[已核实]`**：路线卡 `onchange`（`:234-238`）只调 `engine.switchTrack`，不清 `launchNote`；"请在头显浏览器中点开始"会在切换卡片后继续显示，指代旧启动上下文。在 track onchange 中 `launchNote = undefined` 并刷新。
- **X3 Start 按钮无加载状态 `[已核实]`**：`pendingLaunch` 时按钮仅 `disabled`（`:181,:257-259`），文案与播放图标不变、无 `aria-busy`；XR 请求/浏览器交接可能耗时数秒。切换为 spinner + "正在打开…"并设 `aria-busy="true"`。

### `game/src/core/cockpitHud3d.ts`

- **X4 时缓按钮"就绪"标签与启用阈值不一致 `[已核实]`**：`:134-139` 标签用 `Math.round(breachCharge*100) >= 50`，`enabled` 用原始 `breachCharge >= .5`。原始充能约 0.495–0.499 时画布画出"开启慢动作"但按钮禁用，像死控件。统一为 `const charged = state.breachCharge >= 0.5` 同时用于标签和 enabled（DOM 侧 `main.ts:205-209` 已正确）。
- **X5 暂停层换轨按钮语义含糊且静默清空本局 `[已核实]`**：`:125-126` 按钮标签是下一条路线的短名（如"魔导城堡"），读起来像状态而非动作；点击经 `gameEngine.ts:560-563` → `switchTrack → mountTrack` 重置分数/邮戳/充能（`gameEngine.ts:626-635` 一带），无确认、无 toast。DOM 暂停 sheet（`game/index.html:86-93`）只有继续/重开/返回，两个暂停面能力不一致。改为显式动作文案（如"换路线 · 魔导城堡"），或让该按钮先回站台；切换后给 toast；考虑丢局确认。
- **X6 暂停网格字号/密度的真机可读性 `[待核实]`**：27 px 标签、84 px 行高、每行四按钮，在 PICO 实际面板分辨率/FOV 与捏合抖动下可能偏小或误触；与 B4 真机捕获一并验证，必要时放大字号/行高或上移/抬高 HUD 锚点。

### `game/src/core/style.css` 与 `game/index.html`

- **X7 触控目标 56 px 低于 60 dp 目标 `[已核实]`**：`style.css:71-78` 全局 `button, select { min-height:56px; min-width:56px }`；设置齿轮可视圆盘是 `::before` inset 7 px（`:94-97`），视觉直径约 42 px（命中盒 56）；`.ride-controls` 间距仅 2 px（`:187` 一带）。实测站点 CTA 572×56、齿轮 56×56。建议全局最小尺寸提到 60 px、同步齿轮可视盘、加大 ride-controls 间距；路线卡 181×151 命中区保持不变。
- **X8 高对比/强制颜色模式丢失面板描边与行分隔 `[已核实]`**：`prefers-contrast: more` 块（`style.css:212-216`）把 `.glass` 改实底 `#fafafa` 并隐藏 `.glass::before` 渐变环，无替代边框；`.field` 分隔线是 1 px 背景渐变（`:144`），`forced-colors` 会移除背景/渐变，而 `forced-colors` 块（`:227-238`）只补了 `.glass/.primary/.route-check` 边框和原生复选框，未补 `.field` 分隔。结果高对比用户看到扁平白面板和无分隔的设置行。在两个媒体块中给 `.glass` 加 `1px solid #8a8d92`（forced-colors 用 `ButtonText`），给 `.field` 加 `border-top: 1px solid ButtonBorder`（或 `#b4b7bb`）。
- **X9 面板宽度在 620/462 px 间瞬时跳变 `[已核实]`**：基础 `.ride-sheet` 宽 `min(462px,100%)`（`style.css:60`），`#station-controls:not([hidden])` 时 `min(620px,100%)`（`:105`）；视图切换只改 hidden（`main.ts:154-156`），打开设置/暂停时整个面板横向重排、齿轮/返回位置移动。统一各视图宽度（如 `min(560px,100%)`）或加 width 过渡并固定头部几何。

### `android/app/src/main/kotlin/dev/neoncoaster/xr/MainActivity.kt`

- **X10 两条 URL 构造路径不一致，intent 路径丢参数 `[已核实]`**：桥接 builder（`:76-88`）带 `track/mode/lang/display/muted/challenge` 且按 mode 推导 display；`handleLaunchIntent`（`:190`）只拼 `track/mode/lang`，而 `launch_pico_browser=true`（`:194-197`）用这条残缺 URL 直接拉起 PICO 浏览器。`skills/neon-coaster/SKILL.md` 记录的 ADB 一键命令正是该 extra（`mode=comfort_vignette`），按现逻辑浏览器打开的是窗口站台而非技能声称的沉浸 WebXR。抽取单一 `buildGameUrl(track, mode, lang, challenge, muted)`，两处复用；intent 读取可选 `challenge/muted` 并过同一白名单。
- **X11 类 KDoc 过期 `[已核实]`**：`:30-33` 只描述 `openPicoBrowser`，未提 `openPicoBrowserWithSettings`、Back 协议和新桥返回值；随 Z2/X10 一并更新。
- **X12 WebView 权限请求全量授予 `[已核实]`**：`onPermissionRequest`（`:156-163`）对任意 `http://<private-ip>:`/`http://localhost:` 前缀 `request.grant(request.resources)`，无资源类型白名单。当前游戏不调用 getUserMedia、不请求相机/麦克风，不可达；建议只授予实际需要的资源（大概率为空），其余 `deny()`，保留 origin 检查。
- **X13 导出 Activity 信任 intent extras，自定义 scheme 未校验 `[已核实]`**：`AndroidManifest.xml:44` `exported="true"`；`:53-58` 注册 `neoncoaster://ride`（BROWSABLE，无 `android:autoVerify`）；`handleLaunchIntent`（`:179-198`）对 extras 只 `Uri.encode` 未走枚举白名单（桥接路径 `:66-87` 有白名单）。下游有 `isTrackId`、模式白名单、locale 二元兜底，载荷仅偏好无敏感数据；但任意已安装应用/网页可拉起该 Activity，且无 App-Links 校验时其他应用可注册同 scheme 劫持深链。建议 intent 路径复用桥接白名单；`launch_pico_browser` 限内部调用；若不用 web 深链则移除 BROWSABLE filter，否则在 PR/文档中接受 scheme 劫持残余风险。

### `android/app/src/main/kotlin/dev/neoncoaster/xr/LocalGameHttpServer.kt`

- **X14 回环服务器通配 CORS `[已核实]`**：`:181` 对所有响应（含错误）发 `Access-Control-Allow-Origin: *`，无认证/Host 校验。内嵌 WebView 与 PICO 浏览器都是同源访问 `http://<private-ip>:18477/`（端口可能回退），不需要 CORS。任意网页或持有 INTERNET 的本机应用可跨域读取打包资源（资源本就公开在 GitHub，无状态变更端点、不提供用户数据，桥不经 HTTP 暴露，影响有限）。修复：删除该头或只回显精确回环 origin；加 Host 头白名单（`<private-ip>`/`localhost`）、`X-Content-Type-Options: nosniff` 和 `default-src 'self'` 的 CSP（`index.html` 无内联脚本，可行）。路径穿越/MIME 处理已有单测且评审确认健全。
- **X15 无界线程池与整资产缓冲 `[已核实]`**：`:63-65` `Executors.newCachedThreadPool`；`:191-200` 把整个资产读入 `ByteArrayOutputStream`；accept 循环（`:89-99`）无连接上限。已有每 socket 5 s `soTimeout`、`Connection: close`、单请求单连接兜底，且最大资产约 94 KB GLB、388 KB webp。建议改有界池（4–8 线程+有界队列，拒绝即关 socket）、限制并发客户端或流式发送。

### `android/app/src/main/AndroidManifest.xml` 与构建配置

- **X16 声明了原生代码未使用的权限 `[已核实]`**：`:5` `ACCESS_NETWORK_STATE`、`:7-9` `com.picovr.permission.SPATIAL_DATA/EYE_TRACKING/HAND_TRACKING`；Kotlin 中无 ConnectivityManager 或 PICO SDK 引用（`android/gradle/libs.versions.toml` 只有 AndroidX/JUnit），眼手能力由独立的 PICO 浏览器行使。PR 正文称 APK 不申请运行时权限属实，但这些声明扩大权限面并可能引发商店/评审疑问。核对 PICO OS 6 空间窗口文档是否要求 `pico.spatial.*` meta-data 配套权限；不需要则删除并在 PR 加一行说明。
- **X17 Vite dev/preview 默认监听所有网卡 `[已核实，预存]`**：`game/vite.config.ts:19` 与 `game/package.json:8,10` 的 `dev`/`preview` 均显式绑定通配地址（host 字面量已按脱敏规则记为 `<private-ip>`）；共享比赛/场馆 Wi-Fi 下同网段设备可无认证访问 dev server（仓库无密钥，影响限于源码）。头显工作流已用 `adb reverse tcp:5173` 走回环。默认改为只绑定回环地址 `<private-ip>`，需要 LAN 调试时再显式传通配 host。本 PR 未改该配置。

### `game/src/worlds/` 与资产脚本

- **X18 邮戳架 reset 把无贴图纸张强制变白 `[已核实]`**：`game/src/worlds/tidepostMail.ts:131-139` `reset()` 对所有 stand 执行 `paper.color.setHex(0xffffff)`；未生成 canvas 贴图的 stand 初始基色是 `0xffe6a5`（`:81-82`）。在没有 `document.createElement('canvas')` 的环境（测试/极端环境）首圈 reset 后奶黄色纸变白。生产浏览器 `makeStampFace` 总成功，属潜在/测试边缘缺陷。mount 时保存每站初始颜色，reset 恢复。
- **X19 资产构建脚本先覆盖 GLB 再校验三角预算 `[已核实]`**：`scripts/build-coaster-world.py:110-116` 先 `bpy.ops.export_scene.gltf` 写出 `game/public/assets/coaster-world/tidal-*.glb`，随后 `calc_loop_triangles()` 并按 `target*1.02` 抛超预算错误；失败时超预算 GLB 已覆盖已提交资产，WebP 输出也无写后校验。改为导出前统计 `len(obj.data.loop_triangles)` 并 raise，或导出临时文件、全部校验通过后原子替换。开发者脚本不进 APK；已提交 GLB 与 680/400 目标相符。
- **X20 简中产品混入繁体字形 `[源码部分已核实；贴图部分待核实]`**：`game/src/worlds/shared/shaders.ts:283` `雲端快線`、`:293` `深夜拉麵` 为源码确认的繁体招牌；UI 与新 hero 招牌用简体"雨线城 / RAINLINE CITY"。UI/UX 评审另称 `nightCity2077` 贴图中有 `電腦神經`/`電競`，但在 `game/src` 全文 grep 不到这些字符串（可能在位图贴图或仅截图可见），该项 `[待核实]`。建议默认简中构建把招牌字形转简体（保留赛博布局），或在文档中把繁体招牌明确为刻意的港式霓虹美术选择。

### 文档、比赛物料与商店配置

- **X21 Tidepost 配乐段数文案错误 `[已核实]`**：`README.md:60` 写"三段声音"、`:215` 写"three-part score"；`game/src/audio/tidepostAudio.ts:18-23` `PHRASES` 为 4 个乐句（harbour/strait/grotto/return）、`:24` `SECTION_VOICES` 长度 4、`:99` 注释 "Original four-phrase score"。统一改为四段/four-part。
- **X22 角色中文名与资产不符 `[已核实]`**：`README.md:60` 称"奶泡邮差"；`game/src/worlds/coasterGeology.ts:351` 注释为 "milk-postmaster"、`:431` 节点名 "Milk-postmaster at the tramway"，`game/public/assets/coaster-world/CREDITS.md:24` 为 "waving milk-bottle postmasters"，英文 README `:215` 作 "bottle-shaped postman"。中文改为"奶瓶邮差"。
- **X23 zipalign 命令缺 APK 路径 `[已核实]`**：`README.md:93` 与 `:236` 只有 `zipalign -c -P 16 4`，不可直接运行；CI 与 `skills/neon-coaster/SKILL.md` 的可运行形式为 `zipalign -c -P 16 4 android/app/build/outputs/apk/debug/app-debug.apk`（相对仓库根）。两处补全。
- **X24 比赛分镜脚本与新 UI 流程不符 `[已核实]`**：`docs/CONTEST_SUBMISSION_KIT.md:40-41` 的 `0:45–1:25` 仍要求 "Switch tracks in-cockpit"（行驶中 3D HUD 只有暂停+时缓，换轨在暂停行 `cockpitHud3d.ts:124-126`），`1:25–1:55` 要求 "Toggle MR 透视座舱 live"（MR 现在是站台 Display 选择；AR 会话中舒适按钮禁用 `cockpitHud3d.ts:128`；挑战循环 MR 路径见 B3）。改写两个时间码：先暂停→座舱面板换轨；登机前在站台显示方式选"透视 MR"；舒适视野用暂停面板的 comfort 按钮。
- **X25 Vibe Lab 配置只有英文且无视频 `[已核实]`**：`android/vibelab.yaml:2-11` 的 slogan/description/tags/notes 全英文，与 zh-CN 默认、中文比赛受众不匹配；`videos: []` 与 B4 联动，真机视频产出后回填。补简体中文文案与说明。其中"143 metres"与物理实测落差（minY≈16.0/maxY≈159.4/drop≈143.4 m）一致，数字无需改。
- **X26 三张路线卡美术调性不统一 `[已核实（素材事实）；观感为主观项]`**：`game/public/routes/night-city.webp`、`arcane-castle.webp` 为 1280×720 电影感插画，`tidepost.webp` 同为 1280×720 但是游戏内渲染帧（卡通奶瓶邮差、低多边形岩），三卡并排时第三张明显偏"游戏截图"。建议补同调性 Tidepost 关键艺术或统一调色/裁切；真实帧可保留在 PR 与文档中（PR 正文已说明是刻意选择）。

## 安全与隐私结论（来自 security 评审，已抽查）

- 未发现 Blocker/Major 安全或隐私缺陷。游戏运行时零 `fetch/XHR/WebSocket/sendBeacon/analytics/外部 URL`；`index.html` 只引用相对打包资源；UI 动态文本全部走 `textContent`/固定 Option，无 `innerHTML/eval/postMessage/location.hash/srcdoc` 等注入面；查询参数经白名单校验；localStorage 只存分数/圈时/连击/称号/时间戳，无身份字段，`android:allowBackup="false"`；网络安全配置仅允许回环明文、`MIXED_CONTENT_NEVER_ALLOW`；WebView 主框架限制在回环；桥接 URL 用 `Uri.Builder` 且枚举校验（相对旧拼接是安全改进）；CI Zero-Leak 与 GitGuardian 绿，工作树无密钥/keystore/.env。PR 媒体与视频经逐帧检查无 PII/凭据/状态栏。
- 加固项已全部并入上文：X12（权限全授）、X13（导出 intent/scheme）、X14（CORS/Host/CSP）、X15（线程池）、X16（未用权限）、X17（Vite 监听）、Z8（debug 签名）。开发者脚本 `scripts/build-coaster-world.py` 会从 Poly Haven 下载 CC0 扫描资产（固定 MD5），不打包进 APK。

## 复核中排除或降级的说法

1. Sourcery 称"暂停后 3D HUD 控件因 60 ms 节流消失"——不成立：`cockpitHud3d.ts:94-96` 在节流 return 之前不更新 `lastSignature`，被节流的暂停态变化会在间隔到期后重绘。`[已核实]`
2. Cubic 称"InstancedMesh 壳/仪表颜色被忽略，因为材质缺 `vertexColors`"——误报：three 0.174 对 `instanceColor` 定义 `USE_INSTANCING_COLOR` 并在颜色 chunk 应用 instanceColor，与材质 `vertexColors` 标志无关。`[已核实]`
3. "MR 舒适模式未随 VR 登机归一"——已由 `rideComfortMode` getter（`gameEngine.ts:243-247`）处理，`game/src/__tests__/xrComfort.test.ts:44-62` 覆盖。`[已核实]`
4. head 的站台返回音频中断竞态——已由 head 上的延迟退出修复并由 `xrComfort.test.ts:150-181` 覆盖。`[已核实]`
5. forced-colors 下自定义复选框不可用——已修复（`style.css:236-237` `appearance: auto`）；残留仅 `.field` 分隔线（X8）。`[已核实]`
6. intent M1 中"APK 设置手动选 MR 仍得到窗口 ride"的具体场景——降级：该下拉路径有 `main.ts:243-246` 自动切显示 + 桥接带 display 的补救；B3 保留三条仍断裂路径。
7. uiux 提到的"商店 143 m 数字未验证/与 142 m 注释冲突"——剔除：物理实测俯冲落差约 143.4 m，商店与 README 数字成立。
8. `nightCity2077` 贴图含繁体字符串的源码级证据未找到（grep 仅命中 `shaders.ts`），相关贴图说法降为 X20 的 `[待核实]`。

## 与用户要求的差距

1. **真机验收标准未闭环**：项目规则要求"用当前证据验收"，PR 自身也把 PICO Space Pro 佩戴验证列为待办。当前 head 的新路线、新 3D HUD、眼手捏合、系统菜单/扬声器、持续帧率、MR 透视均无 head 证据；四份评审中 uiux 与 intent 都把这一点列为最高优先级。代码评审可以确认逻辑，不能替代设备验收。
2. **比赛提交物料与实际 build 不一致**：`CONTEST_SUBMISSION_KIT.md` 的 `<3 min` 真机分镜要求的"座舱内实时换轨""实时切换 MR"在新 UI 中不存在（X24）；`vibelab.yaml` 无中文描述、`videos: []`（X25/B4）；PR 媒体停留在 12 月 3 日两卡旧构建。按现有物料拍摄会出现动作做不出来或与评委预期不符。
3. **README/PR 承诺与实现有多处偏差**：键盘快捷键表（B1）、`mr_cockpit` 自动透视（B3）、本地排行榜与 9 称号入口（Z5）、Tidepost"三段声音"与"奶泡邮差"（X21/X22）、zipalign 命令（X23）。这些都是公开承诺，合并前应要么修实现要么改文案。
4. **眼手交互这一核心目标存在未验证的路由风险**：产品文案以"凝视+捏合"为卖点，但代码在有手部源时走手部射线且 HUD 无容差（Z3）；在真机验证前，不能声称眼手路径可用。
5. **发布基线与"生产级参赛包"有差距**：功能与隐私工程达标，但分发物是 debug 签名、debuggable 的 APK（Z8），回环服务器有通配 CORS 等加固项（X14）；这些不阻塞代码合并，但应在对外提交/分发前处理。
6. **已达标的部分**：zh-CN 硬默认与中英切换、站台三卡信息架构与视觉、焦点管理、Back 状态机、返回站台重置、CI 全绿、44 个 Vitest 测试、资产许可与离线打包、隐私零外发，均经评审和（uiux 的）无头浏览器实跑确认，应保留。

## 建议的修复顺序（交给 Codex）

按"先消回归、再补功能通道、后物料与真机"的顺序；每批结束跑对应验证，不要跨批混改。

1. **第 1 批：键盘回归（B1，最小改动）**。重构 `game/src/core/main.ts` keydown：守卫只包 Space/B；meta 快捷键前置；补 keydown 测试（可先抽纯函数或引入 jsdom）。验证：`cd game && npm test -- --run && npm run typecheck`，并手工过站台/暂停/设置三态。
2. **第 2 批：MR 模式模型统一（B3 + X10）**。先定方案（推荐模式即显示）；改 `main.ts:114` 初始偏好解析、challenge 切换统一入口、座舱 cycle 的 MR 处理；Kotlin 抽 `buildGameUrl` 并让 intent 路径带全参数；处理持久化迁移；删除或消费 `forcesMrPassthrough`；加模式→显示测试。验证：`npm test`（含 physicsAndModes/xrComfort）、`npm run build`。
3. **第 3 批：XR 横幅通道（B2）**。扩展 `CockpitHudRenderState` 与 `update` 绘制淡出胶囊；`main.ts` 接线 snapshot toast；加绘制/状态测试；DOM toast 保持不变。
4. **第 4 批：启动链路（Z1 + Z2 + X1/X2/X3）**。检测未决时保持偏好/禁用 Board 或 Start 等待检测；Kotlin 桥返回 Boolean 并 try/catch；JS 按返回值切换 `browserLaunch/launchFailed`；修 mail hint 取值时机、换卡清 note、按钮 loading/aria-busy。验证：`cd android && ./gradlew :app:testDebugUnitTest :app:lintDebug :app:assembleDebug --no-daemon`；桌面用 mock `NeonCoasterHost` 走查失败分支。
5. **第 5 批：HUD 输入与界面细节（Z3 + X4/X5/X7/X8/X9 + Z4）**。gaze 优先路由 HUD + 命中 slop；breach 阈值统一；换轨按钮文案/确认；CSS 60 px 目标、间距、对比度边框、统一宽度；站台加 host/pointer 感知提示。Z3 的真机命中率留到第 10 批。
6. **第 6 批：记录入口与测试债（Z5 + Z6）**。加战绩/称号面板或裁剪宣传；抽 view/back reducer 并补全转换测试；Tidepost 纳入世界契约预算循环；补 tangent.y 与深链引导断言；Kotlin Back 协议测试。验证：`npm test -- --run` 全量、Android 单测。
7. **第 7 批：世界与资产小修（Z7 + X18/X19/X20）**。水晶/光环改挂 cockpitRoot 独立焦点组并驱动程序化灯笼；邮戳架保存/恢复初始色；构建脚本先校验后导出/原子替换；决定招牌字形简繁策略。
8. **第 8 批：文档与物料文案（X11/X21-X26）**。修 README 四处、改写 CONTEST_SUBMISSION_KIT 两个时间码、补 vibelab 中文文案、更新 KDoc；路线卡 key art 可并行找素材。此批只改文档/配置，跑一次 hygiene 审计即可。
9. **第 9 批：安全与发布加固（Z8 + X12-X17）**。接 release keystore/CI secrets 并出 release APK 校验签名与 debuggable；CORS/Host/nosniff/CSP；WebView 权限白名单；intent 白名单/scheme 决策；清理未用权限；有界线程池；Vite 默认回环。验证：Android 全量任务 + 签名校验 + 手工安装冒烟。
10. **第 10 批：真机验收（需用户安排 PICO Space Pro，Codex 备料与记录）**。用第 9 批产物（或 head debug 包）安装到真机，按 B4 清单执行：三卡站台、Tidepost 两段帧、三邮戳与 B2 横幅、眼手-only 暂停两排按钮与 Back、Z3 命中、B3 MR 透视、Z2 无浏览器失败提示、系统菜单静音恢复、fps/99 分位；产出截图/视频与数据，更新 PR 媒体、APK SHA、`vibelab.yaml` videos 和提交套件。全部通过后再合并 PR #1 并提交 Vibe Lab；若硬件时间不足，按 B4 末段在 PR/套件中标注待验，不合并为"设备就绪"状态。

## 给编排者的汇总

- 本文件为唯一新增文件（仓库内相对路径）：`docs/handoff/reviews/neon-1.md`（`docs/handoff/reviews/` 目录为本次新建）。
- 结论行：**PR #1 head `a82d811` 需修改后合并；3 个已核实代码回归（快捷键/XR 横幅/MR 接线）为合并前必修，head 真机证据为参赛提交闸门；无 Blocker、无需重做。**
- 计数：阻断闸门 4（B1-B4，代码 3 + 证据 1）；主要问题 8（Z1-Z8）；次要问题 26（X1-X26，按 9 个文件组归并）；排除/降级说法 8 项。
