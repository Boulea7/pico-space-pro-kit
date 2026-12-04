# Neon Coaster XR 输入与素材只读审计（无手柄眼手可用性专项）

> **评审性质**：2026-12-05 只读代码审计。审计对象为 Neon Coaster（霓虹过山车，WebXR 三路线过山车，包名 `dev.neoncoaster.xr`，公开仓库 `Boulea7/neon-coaster-xr`）的 Codex 集成 worktree（`_wt/neoncoaster/integrate`，审计基线 git HEAD `629cef2 chore(android): refresh committed offline web bundle for Rainline rename`，工作区干净）。
>
> 审计范围：`game/src/core`、`game/src/modes`、`game/src/worlds`、`game/src/audio`、`game/src/features/collect`、`game/index.html`、`game/src/core/style.css`、`android/app/src/main/kotlin/dev/neoncoaster/xr/` 与 `AndroidManifest.xml`、`android/vibelab.yaml`、README/SKILL/参赛包文档、`game/public` 全部素材、本机素材库 `pico-asset-library/CATALOG.md`。
>
> 本次**未改任何代码**、未提交、未推送。设备 `adb devices` 显示无线桥 `127.0.0.1:15555` 为 `offline`，**未做真机/浏览器交互验证**；所有运行时行为结论均来自源码、依赖源码（three 0.174.0）与仓库自带测试，凡依赖 PICO Browser 实际行为处均标注「待真机验证」。

---

## 0. 一句话结论

用户的批评在**沉浸 VR 主路径上成立**：游戏的 XR 输入只消费两条 6DoF 手柄 target-ray 槽位的 `selectstart`/`squeezestart`，外加「HMD 头中心射线」作为**只瞄准、不激活**的兜底；代码自己的能力事实表明确写着 `handTrackingPinch: false`、`eyeTrackingAim: false`（`game/src/core/xrInput.ts:205-222`）。没有手柄时，纯注视只能移动准星和悬停高亮，**没有 dwell、没有眼动射线、没有捏合消费**，因此在 PICO Browser 的沉浸会话里，射击/施法/邮戳、暂停、设置、排行榜面板全部无法完成（唯一的例外是：若 PICO Browser 把裸手捏合作为普通 XRInputSource 的 `selectstart` 上报，three.js 的通用事件路由会让它「搭便车」走通同一条开火缝——但这不是本项目实现的能力，仓库 T21/T31 合同与 PR 说明都确认未做、T07 真机验收未执行，属待验证的偶然路径）。

此外还有两个与输入模态无关的功能可达性缺口：**拍照模式和邮戳明信片导出是纯 DOM 界面，沉浸 XR 中整个 `#overlay-root` 被 `hidden`，3D 座舱没有对应入口，任何输入设备在 VR 内都用不了**；**排行榜/称号/路线面板只存在于 XR 3D 甲板，2D 窗口/APK 平面窗口里没有任何榜单入口**。

素材方面，仓库实际只使用 3 个 GLB（其中 2 个是 Poly Haven CC0 岩石扫描、1 个是原创 Blender 车厢罩）、2 张 CC0 砂岩贴图、3 张自有世界渲染路线卡；**音频文件数量为 0，全部声音（含过山车风噪/链条/射击/配乐）都是 WebAudio 实时合成**。本机素材库里有与本项目高度对口、许可清晰的 CC0 过山车音效（链条/棘轮/提升绞盘/风声/人群尖叫）、Kenney Coaster Kit（183 个 CC0 轨道 GLB）、Quaternius 赛博/奇幻套件、Poly Haven 夜景 HDRI 与 PBR 贴图，均未使用。

仓库内部的工程诚实度其实很高：能力表、守卫测试、T21 合同、`vibelab.yaml` 都如实标注眼手未做；**但对外的 README（中英）、`skills/neon-coaster/SKILL.md`、`docs/CONTEST_SUBMISSION_KIT.md` 仍把「眼动/凝视 + 手势捏合（Gaze + Hand Pinch）」写成已实现能力**——PR 描述明确把这些文档措辞更新列为 F 区「本轮不在范围」的遗留项（`docs/iterate/PR_DESCRIPTION.zh-en.md:121`）。这正是用户「做得太糙、声称与实际不符」感受的来源之一。

好消息是修复地基已经铺好：所有 XR 激活都汇聚到 `NeonCoasterEngine.handleAimFire(ray)` 单一接缝（`game/src/core/gameEngine.ts:737-791`），3D 座舱与空间面板已有完整的射线命中/布局/测试体系，补眼手输入是在既有缝上扩展，不需要重写架构。

---

## 1. 运行架构与输入链路（审计基线事实）

### 1.1 两条运行载体

1. **APK 内嵌 WebView（默认启动路径）**：`MainActivity` 启动一个全屏 WebView，加载 `LocalGameHttpServer` 在 `http://127.0.0.1:18477/`（端口常量 `android/app/src/main/kotlin/dev/neoncoaster/xr/LocalGameHttpServer.kt:203`，仅绑定 `127.0.0.1`，见 `:46-48`）提供的 `assets/web/` 离线包；注入 `window.NeonCoasterHost` JS 桥（`MainActivity.kt:215`），提供 `openPicoBrowserWithSettings`（`:67-88`）与 `shareImagePng`（`:103-132`）。Manifest 不声明任何 PICO 眼动/手部/空间权限（`AndroidManifest.xml:8-15`），APK 自身是一个 Planar 空间窗口容器（`AndroidManifest.xml:71-85`，1360×820dp）。
2. **PICO Browser 沉浸 WebXR（VR/MR 主路径）**：在 WebView 内选「沉浸 VR/MR」并确认时，`main.ts` 先尝试 `engine.startXrSession`；WebView 通常不具备 WebXR 能力，于是走 `host.openPicoBrowserWithSettings(...)`，Kotlin 用 `ACTION_VIEW` 显式拉起 `com.picoxr.browser`/`com.pico.browser` 打开同一个 loopback URL 并带 `track/mode/lang/display/challenge/muted` 参数（`MainActivity.kt:286-309`、`buildLaunchUrl :146-164`）。PICO Browser 页面加载后因 `display=immersive-vr` 自动弹确认卡（`game/src/core/launchParams.ts:44-47`、`main.ts:688-691`），用户再点一次「进入沉浸 VR」才 `requestSession`（`gameEngine.ts:428-486`）。**PICO Browser 是独立应用，页面里没有 `NeonCoasterHost` 桥**，导出只能走 Web Share/下载兜底。

### 1.2 两套 UI 表面，XR 中 DOM 整体消失

- **DOM 表面**（`game/index.html` + `game/src/core/style.css`）：站台路线卡、开始/确认卡、暂停 sheet、设置、拍照条、引导、toast、2D 骑行 HUD。由 `main.ts` 的 `render()` 按快照切换。
- **3D 表面**（Three.js CanvasTexture 面板）：`CockpitHud3D`（1024×420 画布映射 0.85×0.35 m 平面，`game/src/core/cockpitHud3d.ts:90-92`；布局/热区在 `game/src/core/xrPanelLayout.ts`）与 `SpatialPanelDeck`（排行榜/称号墙/路线图三个 768×960 面板，`game/src/core/spatialPanels.ts:71-74`）。

关键开关在 `game/src/core/main.ts:232`：

```ts
overlay.hidden = inXr;   // inXr = snap.xrSessionMode !== 'none'
```

而 `style.css:41` 有 `[hidden] { display: none !important; }`。所以**进入沉浸会话后，`#overlay-root` 下所有 DOM（含 toast、拍照条、暂停 sheet、设置、引导）全部不可见、不可点**；`gameEngine.ts:1070` 同时把 `hud3d.root.visible = immersive`，即 XR 内只有 3D 座舱面板 + 空间甲板。

### 1.3 XR 输入实际走的路径

`XrInputController`（`game/src/core/xrInput.ts`）在构造时创建两个 `renderer.xr.getController(i)` target-ray 空间并挂到 `cameraRig`（`:334-375`）：

| 事件 | 处理 | 后果 | 位置 |
| --- | --- | --- | --- |
| controller `connected` | 置 `controllerConnected[i]=true`、记录 `activeControllerIndex`、显示 45 m 射线 | 激活射线切到该手柄 | `xrInput.ts:350-354` |
| controller `disconnected` | 清槽、回退到另一槽或 -1 | 射线回退头中心 | `xrInput.ts:355-361` |
| controller `selectstart` | 取该槽 target-ray 位姿，调 `callbacks.onFireRay(ray)` | **射击/施法/邮戳/所有 3D 面板点击的唯一 XR 激活源** | `xrInput.ts:362-366` |
| controller `squeezestart` | 调 `onSqueezeBreach()` | 触发慢动作 | `xrInput.ts:367-369` |
| canvas `pointerdown/move/up` | 非 presenting 时拖拽环顾；未拖拽的 pointerup 用 NDC 射线调 `onFireRay({source:'pointer'})` | 桌面/触屏点按射击 | `xrInput.ts:377-441` |
| 键盘 `Space/P/B/1-3/M/C/R/L/Esc` | `main.ts` 全局 keydown | 桌面兜底 | `main.ts:621-666` |
| 每帧 `getActiveAimRay()` | 有已连接手柄用手柄射线；否则 `getCenterGazeRay()`（相机朝向，source `'gaze'`） | 仅用于悬停检测、准星、锁定框 | `xrInput.ts:519-526, 495-502` |

`onFireRay` → `NeonCoasterEngine.handleAimFire`（`gameEngine.ts:737-791`），优先级：① 空间甲板 pick（`:745-754`）→ ② 座舱 HUD 热区 `testCockpitHudHit`（`:757-770`，内部先过 `CockpitHud3D.handleSelection` 做翻页/开甲板，否则 `handleHudAction` 分发，`:634-666`）→ ③ 暂停/模式闸门后做目标球域+磁吸射线判定（`xrInput.ts:583-618`）并结算。

### 1.4 three.js 0.174.0 路由的一个关键事实（决定裸手是否「碰巧能用」）

项目依赖 `three@^0.174.0`（`game/package.json:15`，实际安装 0.174.0）。其 WebXRManager 把会话 `selectstart` 等事件按 `event.inputSource` 在 `controllerInputSources` 中的下标路由到两个控制器槽（`node_modules/three/build/three.module.js:12707-12726`）；`inputsourceschange` 时**任何新增 XRInputSource（包括带 `hand` 的裸手源）都会被分配进空槽**（`three.module.js:12979-13043`）；`WebXRController.connect()` 会在 target-ray 空间上派发 `connected`（`node_modules/three/build/three.core.js:18774-18797`），会话 `selectstart` 也被转发到同一 target-ray（`three.core.js:18750-18772`）。

推论（代码层面确定，运行时待验证）：

- 若 PICO Browser 的 WebXR 运行时在无手柄时上报裸手 input source（会话已请求 `optionalFeatures: [..., 'hand-tracking', ...]`，`gameEngine.ts:439`），且把捏合映射为该源的 `selectstart`（WebXR Hand Input 的标准行为），则游戏**无需任何手相关代码**就会把该手的 target-ray 当作 `controller-0/1`：捏合能开火、能点 3D 面板。游戏自己的 `connected` 监听会把它标记为「controller 已连接」，射线显示为青色直线。
- 但这属于「通用 select 缝的模态无关副作用」：代码不读 `XRInputSource.hand` 关节、不区分 `targetRayMode`（全仓 grep `targetRayMode`/`transient-pointer` 零命中）、不做捏合视觉/手势状态，能力表仍如实报 `handPinchConsumed: false`（`xrInput.ts:562`）。
- 若 PICO Browser 在该设备/固件上不对网页暴露手部 select 源（或默认只给手柄源、手追踪需系统开关/权限），则 `activeControllerIndex` 恒为 -1，只剩头中心凝视射线，而**凝视没有任何激活手段**——这与用户「没手柄完全操作不了」的实测感受一致。
- `XRInputSource.eyeGaze` 仅在 `getInputState()` 里做存在性探测（`xrInput.ts:545-551`），全仓没有任何地方用它生成射线；会话 features 也没有请求眼动相关特性。PICO Space Pro 原生 OpenXR 运行时确有 `XR_EXT_eye_gaze_interaction`/`XR_PICO_eye_tracking` 扩展（见 kit 仓 `docs/CONTROLLERS_AND_TRACKERS.md:55` 的真机扩展基线），但那是原生 OpenXR/Spatial SDK 栈；**PICO Browser 的 WebXR 是否暴露 `eyeGaze` 未在本项目验证**（T07 验收清单第 2 项本就要探测 `xrEyeApiAvailable` 实际值，`docs/iterate/contracts/B-T21.md:23`，而 T07 尚未执行，`docs/iterate/PR_DESCRIPTION.zh-en.md:118`）。

---

## 2. 输入覆盖矩阵（交互点 × 输入模态）

图例：✅ 代码有完整事件→动作闭环；🟡 部分可用/依赖未验证运行时行为；❌ 无代码路径或界面不可达；➖ 该语境不适用。
「眼手」列按用户要求的**无手柄眼手（注视/眼动 + 捏合或 dwell）**评估，并区分两个语境：**DOM 层**（APK 平面窗口 / PICO Browser 2D 页面）与 **XR 沉浸会话**（PICO Browser WebXR 内）。

| # | 交互点 | 眼手（无手柄） | 6DoF 手柄 | 键鼠 | 触屏 | 关键证据 |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | **站台选路线**（3 张路线卡 radio） | 🟡 DOM 控件本身可被系统眼手→点击合成；APK Planar 窗口依赖 PICO InteractionKit 对 WebView 的触摸映射（kit 文档称 Shared Space 把眼动捏合/手射线/手柄/鼠标映射为标准点击，`pico-space-pro-kit-claude/docs/CONTROLLERS_AND_TRACKERS.md:117`，**本应用未真机验证**）；PICO Browser 2D 页依赖浏览器自身指针 | ✅ 2D 页面中手柄射线/浏览器指针点 DOM；注意**沉浸 XR 内没有站台**（会话成功即 `atStation=false` 直接发车，`gameEngine.ts:468`） | ✅ 点击 radio；`1/2/3` 切轨只在骑行未暂停时生效（`main.ts:652-661`），站台态只能点卡片 | ✅ 整张卡片是透明 radio 热区（`style.css:191-196` `input{position:absolute;inset:0;opacity:0}`），卡片宽约 1/3 屏、图 16:9，热区远大于 60dp | `index.html:49-87`；`main.ts:412-416` |
| 2 | **开始乘坐 / VR·MR 确认卡 / APK→浏览器交接** | 🟡 标准 DOM 按钮（主按钮 min-height 56px，`style.css:143-144,223`），同 #1 的系统映射前提；PICO Browser 内确认卡 OK 是 `requestSession` 的用户手势来源，必须由浏览器指针/捏合点击 | ✅ DOM 点击；APK WebView 内点 VR 会转交 PICO Browser，浏览器内还要再点一次确认卡（两次确认） | ✅ 点击/Enter；视图切换有 focus 管理（`main.ts:322-326`） | ✅ 大按钮触摸 | `index.html:97,187-207`；`main.ts:426-479`；`MainActivity.kt:286-309` |
| 3 | **暂停 / 继续 / 重开 / 返回站台** | ❌ XR 内纯注视不可激活；🟡 若裸手 select 搭车成功，3D 座舱暂停页大按钮可被捏合点中 | ✅ XR 骑行页 Pause 热区（468×118 设计像素，角高约 4.1°）→ select → `togglePaused`；暂停页 Resume/Restart/Station 三个 304×168 大按钮（角高约 5.9°、角宽约 10.5°） | ✅ 2D：`P` 切换、DOM 暂停按钮/Resume/Restart/Station；`Esc` 走 `handleBack`（`main.ts:624-645`） | ✅ 2D DOM 按钮（暂停钮在 ride-controls，`index.html:25`） | XR 布局 `xrPanelLayout.ts:149-182`；分发 `gameEngine.ts:650-658`；DOM `main.ts:482-485` |
| 4 | **设置**（玩法/舒适视野/声音/语言/重看引导） | ❌ XR 3D 设置页只能射线 select；纯眼动/dwell 无路径；🟡 裸手捏合同 #3 条件 | ✅ XR 设置页 5 个整宽行（952×60，角高约 2.1°）+ 返回（168×62），每行**循环切换**取值（玩法 4 选 1、语言中英、舒适/声音开关），无下拉列表 | ✅ 2D DOM 原生 `<select>`/checkbox（`index.html:115-144`），键盘完整 | ✅ 2D DOM；checkbox 热区 56×56（`style.css:254`） | XR `cockpitHud3d.ts:292-327`、`xrPanelLayout.ts:119-147`；DOM `main.ts:410-424` |
| 4b | **重看新手引导** | ❌ XR 内无入口（按钮只在 DOM 设置面板 `index.html:136-143`，XR 中隐藏）；引导本身也是 DOM 三步卡（`index.html:165-186`），只在首次启动/2D 设置可开 | ❌ XR 不可达（任何设备） | ✅ 2D | ✅ 2D | `main.ts:615-619` |
| 5 | **射击 / 施法 / 邮戳盖章 / 交袋 / 打青蛙·无人机·幽灵 / 加速门** | ❌ 眼动射线未消费、无 dwell；头中心凝视只出准星/锁定框（`xrInput.ts:637-657`），**凝视本身不触发开火**；🟡 裸手捏合若被 PICO Browser 上报为 hand source 的 `selectstart`，经 three 槽位走同一 `onFireRay`，射线是手的 target-ray（裸手射线+捏合范式，非「眼动瞄准+捏合」），未实现未验收 | ✅ 扳机 `selectstart` 开火；目标球域+距离磁吸（半径 `hitRadius + min(2.6, along*0.032)`，`xrInput.ts:603`）；邮戳/接收环/各类目标结算完整 | ✅ 鼠标点 canvas（点按发射、拖拽环顾）；`Space` 中心射线，潮汐邮戳有近距自动对准辅助（`gameEngine.ts:616-632`，**仅 `xrSessionMode==='none'`**） | ✅ 触屏点按发射、单指拖拽环顾（`touch-action:none`，`style.css:45`；指针逻辑 `xrInput.ts:380-427`） | 开火缝 `gameEngine.ts:737-791`；事件 `xrInput.ts:362-366,409-427`；键盘 `main.ts:653-657` |
| 6 | **慢动作 Breach（时空骇入）** | ❌ 纯凝视无激活；🟡 可点 XR 座舱 Breach 按钮（骑行页右半 468×118，充能≥50% 才 enabled，初始充能 0.45、首次命中 +0.14，`gameEngine.ts:121,713,818`）靠捏合通用缝；裸手没有 squeeze 事件映射 | ✅ 侧握键 `squeezestart`（`xrInput.ts:367-369`）或扳机点 3D Breach 按钮；DOM 按钮/`B` 键为 2D 路径 | ✅ `B` 键或 DOM 按钮（`main.ts:658,486`） | ✅ DOM breach 按钮 min 138×56（`style.css:304-306`） | `gameEngine.ts:597-614`；`breachButton.ts:9,34-48` |
| 7 | **排行榜 / 称号墙 / 路线地图面板** | ❌ 甲板是 XR 3D 面板，仅射线 pick+select；纯眼无 dwell；🟡 裸手捏合同通用缝。Tab 热区约 224×84 设计像素（角高约 2.1°）、关闭钮 72×72（角高约 1.8°），对凝视偏小且无 dwell 进度 | ✅ 暂停页「空间面板」按钮（300×84）→ 默认开排行榜；三个 Tab + 关闭均射线可点；悬停高亮每帧由 active ray 驱动（`gameEngine.ts:1076-1081`） | ❌ **2D 没有任何排行榜 DOM 入口**：`index.html` 无榜单节点，`hud3d.root` 仅 immersive 可见（`gameEngine.ts:1070`）；只能经 `window.__NEON_COASTER__` 内部钩子/测试 harness 读数据 | ❌ 同键鼠（2D 不可见） | 甲板 `spatialPanels.ts:96-124,615-640`；入口 `cockpitHud3d.ts:122-125`；数据 `modes/panelData.ts:104-158` |
| 7b | 榜单内容浏览 | — | 🟡 面板只渲染前 6 行（`spatialPanels.ts:278` `slice(0,6)`），无滚动/翻页；称号 9 条截 9、路线 3 条全显 | ❌ 无 DOM | ❌ | `spatialPanels.ts:275-303,306-351` |
| 8 | **拍照（进入/隐藏 HUD/快门/退出）** | ❌ **XR 内任何设备都不可达**：拍照条是 DOM（`index.html:148-164`），XR 中 `overlay.hidden`；`CockpitHudAction` 联合类型无 photo 动作（`xrPanelLayout.ts:36-48`），3D 座舱无快门 | ❌ XR 不可达（手柄也不行） | ✅ 2D：`#btn-photo`/`#btn-photo-pause` 进入，快门导出 1920×1080，`Esc` 退出（`main.ts:541-594,636-640`） | ✅ 2D 拍照条按钮（快门为圆形大钮） | 接线 `main.ts:530-594`；导出 `features/collect/photoMode.ts:169-197`；帧拷贝 `gameEngine.ts:331-366` |
| 9 | **导出邮戳明信片** | ❌ XR 内不可达（DOM 暂停页按钮 `index.html:102-105`，仅 tidepost 显示 `main.ts:243`；3D 暂停页无此入口） | ❌ XR 不可达 | ✅ 2D 暂停 sheet → 合成 1600×1000 明信片 → Android 桥/Web Share/下载（`main.ts:492-524`；`features/collect/postcardExport.ts`、`canvasExport.ts:132-215`） | ✅ 2D | `main.ts:492-524`；`android/.../MainActivity.kt:103-132` |
| 10 | **Toast 文字反馈**（得分/邮戳/送达/圈榜新纪录/加速） | ❌ XR 中 `#ui-toast` 随 overlay 隐藏（`index.html:147`、`main.ts:232,318-320`）；3D HUD 只画仪表与按钮，无 toast 行 | ❌ 同样不可见（手柄用户也只靠音效+触觉+仪表） | ✅ 2D | ✅ 2D | `gameEngine.ts:948-952` 产生消息；`cockpitHud3d.ts:20-33` 渲染状态无 toast 字段 |
| 11 | **触觉反馈** | ❌ 无手柄时 `GamepadHapticBus` 枚举不到 actuator，`playPattern` 返回 0 静默（`xrInput.ts:142-164`）；WebXR 裸手源无标准触觉通道 | ✅ XR 手柄 `gamepad.hapticActuators.pulse` / 标准 `vibrationActuator`，7 种事件图案（`xrInput.ts:67-75,101-196,460-483`）；真机效果 T07 待验 | 🟡 桌面浏览器若接了标准 Gamepad 且页面聚焦，总线会读 `navigator.getGamepads()`（但游戏没有把游戏手柄按键映射到玩法） | ❌ 触屏无振动 API 调用 | `xrInput.ts:79-89` |
| 12 | **Android 系统返回键** | ➖ APK WebView 内由 `OnBackPressedCallback` 转 JS `handleBack()`（按当前视图点暂停/返回目标，`MainActivity.kt:41-50`；`main.ts:404-408`） | ➖ PICO Browser 沉浸会话内返回由浏览器/系统处理，游戏无 XR 内返回拦截；退出会话后回到 DOM 暂停/站台态 | ✅ Esc 同链路 | ➖ | `MainActivity.kt:41-50` |

**矩阵小结**：

- **DOM/2D 层（APK 平面窗口与浏览器 2D 页）**：键鼠、触屏路径完整且热区达标；眼手能否操作取决于 PICO OS 6 InteractionKit 对 WebView/浏览器的输入合成，代码侧没有任何眼手专属处理，需真机确认。
- **XR 沉浸层（游戏的主卖点与参赛演示场景）**：手柄路径完整（射击/施法/邮戳/面板/暂停/设置/慢动作/触觉）；**无手柄眼手没有一等路径**——眼动瞄准与 dwell 激活完全缺失，裸手捏合只有「three 通用 select 路由可能顺带生效」这一未验证、未声明的路径；拍照、明信片、toast 在 XR 内对所有设备都不可达；排行榜只有 XR 能看。

---

## 3. 缺口清单（按严重度，附文件:行）

### P0 — 直接导致「没手柄玩不了」

| ID | 缺口 | 位置 | 后果 |
| --- | --- | --- | --- |
| G1 | XR 激活只来自两个 controller 槽的 `selectstart`；凝视射线每帧计算但从不触发激活，无 dwell/长按/凝视点击 | `game/src/core/xrInput.ts:362-366`（唯一 XR 开火事件）、`519-526`（gaze 兜底仅返回射线）、`620-658`（update 只做 hover/准星）；引擎开火缝 `game/src/core/gameEngine.ts:737-791` | 无手柄且浏览器不上报手部 select 时，沉浸会话内所有交互死锁：能转头看、能看到准星，不能射击/点按钮/暂停 |
| G2 | 眼动输入完全未消费：`XRInputSource.eyeGaze` 只做布尔探测；会话未请求眼动特性；无眼动射线/校准/注视稳定 | `game/src/core/xrInput.ts:545-551`（仅 `xrEyeApiAvailable`）、`220-221,245`（`eyeTrackingAim:false`）；`gameEngine.ts:438-440`（features 仅 `hand-tracking`） | Space Pro 默认的眼动+捏合范式在 WebXR 内无对应实现；用户「用眼手完全操作不了」的核心原因 |
| G3 | 裸手捏合无显式实现：不读 `XRInputSource.hand` 关节、不分类 `targetRayMode`、无捏合状态/视觉/热区放大；能力表恒 false | `game/src/core/xrInput.ts:205-222,257-259`；全仓无 `targetRayMode`/`getHand`/`pinch` 消费（grep 仅命中能力声明与测试） | 即使 PICO Browser 暴露手部源，行为依赖 three 通用路由的副作用，无法保证射线位姿、事件时序与反馈；无手部专属准星/捏合动画/触觉 |
| G4 | 对外文档把眼手捏合写成已实现，与代码能力表矛盾 | `README.md:85`（中文特性 4）、`README.md:111`（Mermaid 节点「手柄 / 眼手捏合 / 鼠标」）、`README.md:197`（交互表「凝视目标 + 捏合 (Pinch)」）、`README.md:202`（「凝视捏合暂停/重开」）、`README.md:229`（英文 Highlights「Gaze + Hand Pinch」）；`skills/neon-coaster/SKILL.md:8`（「gaze/hand/controller rail shooting」）；`docs/CONTEST_SUBMISSION_KIT.md:29`（「seamless input across eye+pinch, bare hands…」） | 用户/评审按文档期待眼手，实测不可用即「欺诈感/太糙」；参赛材料存在能力虚标风险。仓库内部已有反向守卫测试（`game/src/__tests__/diagnosticCopy.test.ts:64-77` 只守 `i18n` 提示文案，守不到 README） |

### P1 — 功能在 XR 内缺失或内容不可达

| ID | 缺口 | 位置 | 后果 |
| --- | --- | --- | --- |
| G5 | 拍照模式是纯 DOM 条，XR 中 `overlay.hidden`；3D 座舱动作词表无 photo；且现有帧拷贝复制 `renderer.domElement` 2D 缓冲，XR 下渲染目标是 XR layer，可能截空 | `game/src/core/main.ts:232,148-164,530-594`；`game/src/core/xrPanelLayout.ts:36-48`；`gameEngine.ts:331-366`（`copyFrameToBuffer` 用 `ctx.drawImage(sourceCanvas)`） | VR 骑行中无法拍照（T24 旗舰功能在主场景不可用）；即使加按钮，XR 截帧需离屏 mono 渲染或 XR frame 读回 |
| G6 | 邮戳明信片导出只有 DOM 暂停页入口，XR 3D 暂停页无按钮；PICO Browser 内无 Android 分享桥 | `index.html:102-105`；`main.ts:243,492-524`；`game/src/features/collect/canvasExport.ts:132-215`（桥→Web Share→下载） | 潮汐邮路的收集闭环（T23）在 VR 内无法导出；浏览器内分享/下载行为未真机验证 |
| G7 | XR 内 toast 文案全部隐藏，3D HUD 无消息行 | `main.ts:232,318-320`；`game/src/core/cockpitHud3d.ts:20-33,141-190` | 邮戳集齐、送达、圈榜新纪录、连击里程碑等关键反馈在 VR 内只剩音效/震动，信息缺失 |
| G8 | 排行榜/称号/路线面板仅 XR 3D 可达；2D/APK 窗口无榜单 DOM；甲板列表无滚动（榜单仅前 6 行） | `gameEngine.ts:1070`（`hud3d.root.visible = immersive`）；`index.html` 无榜单节点；`spatialPanels.ts:278` | 桌面/平面窗口用户看不到自己的排行榜与称号；XR 内超过 6 条成绩不可浏览 |
| G9 | 空间甲板控制热区按射线设计，未按凝视/dwell 放大：Tab 角高约 2.1°、关闭约 1.8°；甲板中心位于座舱锚点上方约 0.66 m、估算距眼约 1.52 m、仰角约 9.6° | `spatialPanels.ts:71-74,96-111`；`cockpitHud3d.ts:98-100`；锚点 `worlds/rainlineCity.ts:1144-1147`、`arcaneCastle.ts:1213-1216`、`tidepostHarbor.ts:677-680`（均 `(0,0.87~0.88,-1.16~-1.17)`） | 未来加 dwell 时小热区+高位置会导致凝视选择困难；当前射线模式下也偏小但可用 |
| G10 | `XrInputCallbacks.onHudAction` 声明并在引擎构造时传入，但 `XrInputController` 从不调用它（HUD 动作实际在引擎 `handleAimFire` 内命中后分发） | `game/src/core/xrInput.ts:20`（接口）、`gameEngine.ts:204`（传入）；类内无 `onHudAction(` 调用 | 死接缝，误导后续维护者以为 HUD 有独立回调 |

### P2 — 体验/素材/验证缺口

| ID | 缺口 | 位置 | 后果 |
| --- | --- | --- | --- |
| G11 | 零音频素材文件，全部程序化合成；素材库对口 CC0 过山车/UI 音效未接入 | `game/src/audio/audioEngine.ts`、`musicComposer.ts`（844 行振荡器/噪声）、`tidepostAudio.ts:35-105`（合成乐器缓冲）、`rideSoundscape.ts:16-136`（合成风/轮/链条）；`game/public` 无任何音频文件 | 声音有设计但质感是合成器味，缺少真实链条/提升/风声/人群的空间录音，与用户「音频基本没用（素材）」批评对应 |
| G12 | 模型/贴图素材使用率低：仅 3 GLB + 2 贴图 + 3 自渲染卡；雨线城/魔导城堡全部为程序化几何体+GLSL；无环境贴图/IBL（全仓无 `PMREM`/`scene.environment`） | `game/src/worlds/rainlineCity.ts`（1197 行）、`arcaneCastle.ts`（1284 行）、`shared/shaders.ts`（1186 行）；加载点 `arcaneCastle.ts:1253-1283`、`coasterGeology.ts:453-476`、`tidepostCoast.ts:463` | 视觉上限受程序化几何限制；素材库 Kenney Coaster/City、Quaternius Cyberpunk/Fantasy、Poly Haven HDRI/PBR 可直接提升质感 |
| G13 | `game/public/lucide/` 5 个 SVG + LICENSE 为未引用死资产（图标全部内联在 `index.html` 与 Canvas 手绘路径）；`castle-cowling.glb` 无 CREDITS 条目（GLB 元数据显示 Blender 5.3 导出、原创「Castle carriage cowling」，无 copyright 字段） | `game/public/lucide/`（grep `lucide` 在 `src`/`index.html` 零引用）；`game/public/models/castle-cowling.glb`；现有署名仅 `game/public/assets/coaster-world/CREDITS.md` | 资产台账不完整；死文件虽小但违反「使用后留 CREDITS」的仓库规则精神 |
| G14 | T07 真机验收未执行：手柄触觉、控制器断连回退、`xrHandApiAvailable`/`xrEyeApiAvailable` 实测值、PICO Browser 手部 select 行为、XR 拍照截帧、分享链路均无设备证据；当前无线 adb 桥 offline | `docs/iterate/PR_DESCRIPTION.zh-en.md:118-119`；`adb devices` 实测 `127.0.0.1:15555 offline` | 本审计所有「待验证」项无法闭环；T31 立项缺证据 |
| G15 | APK→PICO Browser 交接依赖 APK 进程内 loopback HTTP 服务器在后台继续存活；`onStop` 只 `webView.onPause()`，服务器线程为 daemon 缓存池 | `MainActivity.kt:311-315`；`LocalGameHttpServer.kt:57-75`（daemon 线程） | 系统内存压力下 APK 进程被杀则 PICO Browser 打开的 `127.0.0.1:18477` 失效（待真机/压力验证） |
| G16 | 标准 Gamepad API 只用于触觉枚举，未把游戏手柄按键/摇杆映射为玩法（桌面接手柄不能玩） | `xrInput.ts:79-89,460-483` | 矩阵中「手柄」列仅指 XR 手柄；桌面标准手柄是空白（与本次眼手主题无关，记录备查） |

---

## 4. 素材使用盘点

### 4.1 仓库现有素材（`game/public/`，已被代码引用）

| 文件（相对 neoncoaster 仓库根） | 字节 | 来源/许可 | 用途与加载点 |
| --- | --- | --- | --- |
| `game/public/assets/coaster-world/tidal-ledge.glb` | 85,612 | Poly Haven「Rock Face 01」作者 Dario Barresi，CC0 1.0；构建时减面至 680 三角、内嵌 512px JPEG 颜色图 | 潮汐海岸岩架，6 个实例；`game/src/worlds/coasterGeology.ts:472-476`；署名 `game/public/assets/coaster-world/CREDITS.md:7` |
| `game/public/assets/coaster-world/tidal-boulder.glb` | 94,212 | Poly Haven「Boulder 01」作者 Rico Cilliers，CC0；400 三角 | 34 块岸边石实例；同加载点；CREDITS `:8` |
| `game/public/assets/coaster-world/sandstone-grain.webp` | 100,472 | Poly Haven「Sandstone Cracks」作者 Rob Tuytel，CC0；转 512px 可平铺灰度 grain | 砂岩表面 grain；`coasterGeology.ts:453`；CREDITS `:9` |
| `game/public/assets/coaster-world/sandstone-normal.webp` | 110,562 | 同套 OpenGL 法线图重采样 512 | 砂岩法线；`coasterGeology.ts:462`；CREDITS `:10` |
| `game/public/models/castle-cowling.glb` | 63,240 | **项目原创**：GLB JSON 元数据 `asset.generator = "Khronos glTF Blender I/O v5.3.43"`，节点名「Castle carriage cowling」，4 个材质（烤松绿珐琅/香槟铜/暖蛋白石玻璃/浓缩咖啡皮革）+ 1 张内嵌原创皮革 grain PNG，无 copyright 字段 | 魔导城堡路线车厢前罩与灯笼玻璃（材质名以 `Warm opaline lantern glass` 结尾时做灯光透镜处理）；动态 `import('three/addons/loaders/GLTFLoader.js')` 加载，失败保留程序化前罩；`game/src/worlds/arcaneCastle.ts:1253-1283`。**建议补一条 CREDITS/构建脚本记录** |
| `game/public/routes/rainline-city.webp` | 116,372 | 自有世界无头 Chromium/SwiftShader 渲染 1280×720（与游戏同 ACES/sRGB 管线），非下载图 | 站台路线卡 + 站台背景；`index.html:14,57`；CREDITS `:26-33` |
| `game/public/routes/arcane-castle.webp` | 70,664 | 同上 | 路线卡；`index.html:68` |
| `game/public/routes/tidepost.webp` | 102,340 | 同上（含 CC0 岩石/砂岩） | 路线卡；`index.html:79` |
| `game/public/favicon.ico` | ~20 KB | 项目图标 | `index.html:7` |
| `game/public/licenses/three.txt` | 4 KB | Three.js MIT 许可 | 合规 |
| `android/app/src/main/res/drawable/icon_3d_layer_0..2.png`、`icon_3d_sdf_0..2.png`、`mipmap-*/ic_launcher.png`、`ic_spatial_launcher.png`、`android/assets/banner-*.png` | — | 项目自有商店/图标素材 | PXRC 三层图标与商店横幅 |

**未被引用的死素材**：`game/public/lucide/{check,chevron-left,pause,play,settings-2}.svg`（共约 2.4 KB）+ `LICENSE.txt`（Lucide ISC）。当前所有图标要么内联在 `index.html` SVG，要么在 `cockpitHud3d.ts:490-598` 用 Canvas Path2D 手绘 Lucide 几何。

**音频素材：0 个文件**（全仓 `*.mp3/*.wav/*.ogg/*.m4a/*.flac` 排除 node_modules/构建产物后无任何游戏音频；`android/app/src/main/assets/web` 内同样没有）。声音全部由以下模块实时合成：

- `game/src/core/audioEngine.ts`（465 行）：`ProceduralAudioEngine`，射击/命中/邮戳/加速/慢动作/UI 点击，主题化音色与立体声 pan；
- `game/src/audio/musicComposer.ts`（844 行）：`ProceduralMusicComposer`，三主题自适应 BPM、振荡器+噪声、延迟/滤波，雨线城暗黑合成波、魔导城堡钢片琴/竖琴/合唱、潮汐邮路另有 `tidepostAudio.ts` 的程序化乐器缓冲（浮标/弦/水/邮戳，`tidepostAudio.ts:19-49`）与 6 秒合成海浪循环（`:70-89`）；
- `game/src/audio/rideSoundscape.ts`（214 行）：合成风噪、车轮滤波噪声、刹车、关节冲击、链条棘轮脉冲循环（`:16-136`）；
- `game/src/core/spatialAudio.ts`（226 行）：WebAudio Panner/HRTF 空间化与监听器对齐。

**仍为程序化合成/生成的视觉部分**（素材库可替代或增强）：雨线城全部建筑/窗格 shader/霓虹广告牌/汉字看板/体积雨/无人机/加速门（`worlds/rainlineCity.ts` + `shared/shaders.ts`）；魔导城堡哥特桥/蜡烛群/幽灵/星环/龙晶洞/法术光束（`arcaneCastle.ts`）；潮汐的轨道几何、海拱、水、距离牌、奶瓶邮差、邮戳牌面 Canvas 纹理（`coasterGeology.ts`、`tidepostMail.ts:5-51,152-157`、`tidepostDispatch.ts:85-90`、`rainlineFrog.ts:50-121`）；奶蛙为原创程序化角色。场景无 HDRI/IBL，光照靠灯光+自定义 shader+纯色雾。

### 4.2 本机素材库中与本项目对口、可直接复用的项（均在 `pico-asset-library/`，台账见 `CATALOG.md`）

**音频（CC0 为主，最直接补齐「真实声音」）**：

| 素材库相对路径 | 内容 | 许可/署名 | 建议接入点 |
| --- | --- | --- | --- |
| `audio/freesound/roller-coaster/867944_robo9418_various-roller-coaster-chain-sfx_hq.ogg`（+mp3） | 过山车链条音效合集 | CC0（Freesound，作者 Robo9418，sound 867944） | 替换/叠加 `rideSoundscape` 链条层（提升段） |
| `audio/freesound/roller-coaster/171510_esperar_rollercoaster-ratchet-wav_hq.ogg` | 提升棘轮 | CC0（esperar，171510） | 链条爬升棘轮节拍 |
| `audio/freesound/roller-coaster/861702_robo9418_riding-on-a-roller-coaster_hq.ogg`、`861704_..._fast-roller-coaster-falling-backwards_hq.ogg` | 乘坐/倒退俯冲床声 | CC0 | 骑行底噪/俯冲段 |
| `audio/freesound/roller-coaster/730131_mastersoundboy2005_crowd-screaming-sound-effect_hq.ogg`、`124022_magician5_screaming-crowd-wav_hq.ogg` | 人群尖叫 | CC0 | 143 m 俯冲/完赛 |
| `audio/opengameart/roller-coaster/chain/{rattle1,clank1,mechanical1,mechanical2}.wav` | 链条机械声 | CC0（bmaczero mechanical-sounds） | 关节/链条分层 |
| `audio/opengameart/roller-coaster/chain-winch/winch - Marker #2..#9.wav`、`winch - Region #1.wav` | 绞盘提升 9+1 片段 | CC0（bart chain-winch-sounds） | 提升链 |
| `audio/opengameart/roller-coaster/wind/{wind1.wav,wind-woosh-loop.ogg,whoosh2.wav` | 轨道风/ whoosh 循环 | CC0 | 风噪层/加速门 whoosh |
| `audio/opengameart/roller-coaster/crowd/{crowd-shouting.ogg,crowd-oooo.ogg,high-pitch-scream.mp3,high-pitch-scream-gverb.mp3}` | 人群欢呼/尖叫 | CC0 | 完赛/邮戳集齐 |
| `audio/opengameart/roller-coaster/crowd/free-crowd-cheering/...（11 个 MP3）` | Gregor Quendel 人群欢呼 | **CC-BY-4.0，必须署名** | 若使用须在 CREDITS 加署名文本 |
| `audio/freesound/cyberpunk-ui/244266_unfa_unfa-s-menu-sounds_hq.ogg`、`514833_oussamaben_user-interface-menu-sounds_wav_hq.ogg`、`531512_cogfirestudios_positive-blip-effect_hq.ogg`、`859535_tommasomotteran_alien-bio-scan-scanner-ui-sfx-short_hq.ogg`、`856168_brktkrgll_cyberpunk-glitch-hologram-transition-whoosh_hq.ogg`、`865975_cvltiv8r_soft-glitch-notification-fx_hq.ogg` | 赛博 UI/菜单/扫描/故障音 | CC0 | 替换 `audioEngine.playUiClick`/射击/甲板交互音，雨线城主题 |
| `audio/freesound/gentle-notification/619840_cogfirestudios_achievement-accomplish-jingle-app-ui_hq.ogg` | 成就 jingle | CC0 | 称号解锁/圈榜新纪录 |
| `audio/freesound/cute-sfx/` | 可爱音效 | CC0 | 奶蛙发现（D-T18） |

**模型/贴图/HDRI（CC0）**：

- `kenney/coaster-kit/Models/GLB format/`：183 个过山车 GLB（钢木/悬挂/老鼠/水上/单轨 6 系，含 `coaster-steel-straight-*`、`coaster-wood-*`、`coaster-hanging-*`、`path-corner.glb` 等），CC0。适合做**站台、车厢、轨道边装饰与备选轨道件**；不建议用模块化轨道替换现有 720 点能量守恒样条本体（物理与轨道几何深度耦合）。
- `kenney/city-kit-commercial/`（41 GLB）、`city-kit-roads/`（95）、`retro-urban-kit/`（124）、`building-kit/`（79）、`car-kit/`（50）：CC0，可把雨线城部分程序化楼群替换/实例化为 Kenney 建筑与车辆。
- `quaternius/cyberpunk-game-kit/`（71 套霓虹标识/拾取物/平台 glTF）、`quaternius/downtown-city-megakit/`（153 城市模块）、`quaternius/modular-sci-fi-megakit/`、`quaternius/ultimate-modular-scifi-glb/`（91 自包含 GLB）：CC0，雨线城道具/霓虹/科幻模块。
- `quaternius/fantasy-props-megakit/`（94 glTF 奇幻道具）：魔导城堡室内/城堡道具。
- `quaternius/stylized-nature-megakit/`（68 glTF 植被岩石）：潮汐海岸植被，与已用 Poly Haven 扫描互补。
- `polyhaven/hdri/shanghai_bund/`、`zwinger_night/`、`cyber-fan/polyhaven/hdri/neon_photostudio/`、`modern_buildings_night/`（2K HDR，CC0）：`PMREMGenerator.fromEquirectangular` 做夜景 IBL/反射（MR 透视模式必须保持无环境/透明背景的现有切换逻辑，`gameEngine.ts:719-735`）。
- `polyhaven/textures/` 与 `ambientcg/`：`asphalt_01`、`concrete_panels`、`metal_plate`、`brick_wall_02`、`corrugated_iron`、`Asphalt025C`、`Rails001`、`CorrugatedSteel005`、`MetalWalkway014` 等 CC0 PBR 2K 贴图，可用于轨道/站台/地面。
- `fonts-icons/icons/{lucide,phosphor,tabler,material-symbols}/`：Lucide（ISC）等全套 SVG，可统一图标来源（当前手绘 Lucide 路径已一致，优先级低）。

**合规动作**：选中文件复制进 `game/public/assets/<pack>/`（音频建议 ogg 优先，Chromium/PICO Browser 支持；单文件控制体积），新增/扩展 `game/public/assets/CREDITS.md`（或 `audio/CREDITS.md`）逐文件记录作者、许可、来源 URL；CC-BY 项（Gregor Quendel 人群音、若选 khronos CC-BY 模型）必须显式署名。仓库已有 `scripts/build-coaster-world.py` 的「下载→校验→Blender 减面→导出 GLB→留 CREDITS」可复现流水线（`CREDITS.md:14-24`），新素材接入应沿用同一模式并把脚本放 `scripts/` 或 `game/tools/`。

---

## 5. 修复方案（具体到模块，按优先级）

### P0-A：在既有单缝上实现「眼手一等输入」（核心，约 2.5–3 人日）

**目标**：无手柄时，用户可用「头/眼注视 + 捏合」或「纯注视 dwell」完成全部 XR 交互；手柄接入后自动切回手柄射线并保留触觉。

1. **新增 `game/src/core/gazeHandInput.ts`（纯逻辑可测）**：
   - `classifyInputSources(sources)`：把 `XRInputSource` 分为 `controller`（有 gamepad 且非 hand 主导）、`hand`（`source.hand` 存在）、`eye`（`source.eyeGaze` 存在）、`gaze`（HMD 中心），记录 `targetRayMode`、`handedness`。
   - 纯函数 `createDwellState({ dwellMs: 900, cancelMs: 180 })`：输入当前命中目标 id/控制键与每帧 dt，输出 `{ progress, activated, targetKey }`；目标切换/射线离开时重置；激活只发一次。参数建议先 900 ms（眼控 dwell 常见 700–1200 ms），真机可调。
   - 射线优先级：`active tracked-pointer（手柄/手 target-ray 位姿，沿用 Three 槽位）` → `eyeGaze` 射线（`eyeGaze` 是 `XRRay`，直接取 `origin/direction`；若运行时给的是 space 则用 `XRFrame.getPose`）→ HMD 中心（现有 `getCenterGazeRay`）。
2. **改 `game/src/core/xrInput.ts`**：
   - `AimRay.source` 联合类型增加 `'hand' | 'eye'`（`:8`）；`getActiveAimRay()` 按上面优先级返回，并在 `XrInputState` 增加 `activeInputMode`。
   - 在 `update()` 中对 gaze/eye 射线运行 dwell 状态机：当 `hoveredHudAction`/甲板 control/锁定目标存在且持续 dwell 满时，调用与 `selectstart` 完全相同的 `this.callbacks.onFireRay(ray)`（保证走 `handleAimFire` 既有优先级与结算）；在 `lockReticle` 上增加 dwell 进度环（用 `RingGeometry` + `thetaLength` 或 Canvas 纹理弧），悬停可点控件时显示填充进度；dwell 激活时复用 `pulseHaptic('hud_confirm')`（无 actuator 时静默）+ 引擎已有 `playUiClick`。
   - 显式 hand 路径：把 Three 槽位事件的 ray source 从 `controller-0/1` 细化为 `hand-0/1`（依据 `event.data.hand`，`onSessionEvent` 转发的事件带 `data: inputSource`，见 `three.module.js:12722`；游戏自己的 `selectstart` 监听目前只拿得到事件对象，可在回调里用 `renderer.xr.getSession().inputSources` 反查，或直接监听 session 级事件）；可选接入 `renderer.xr.getHand(i)` 做简单关节点/捏合姿态可视化（Three 已内置 hand space 与 joints，`three.core.js:18697-18712`）。
   - 更新 `IMPLEMENTED_XR_INPUT_CAPABILITIES`（`:205-222`）：`handTrackingPinch`/`eyeTrackingAim`/`gazeDwell` 按实际实现置 true，并同步 `getInputState()` 的 `*Consumed` 字段——这个表是 T21 诚实契约，测试 `game/src/__tests__/xrInput.test.ts:43-139` 与 `diagnosticCopy.test.ts` 要一起更新（守卫测试的意义是防虚标，实现后应改为断言新能力）。
3. **改 `game/src/core/gameEngine.ts`**：
   - `startXrSession`（`:438-440`）：保留 `hand-tracking`；眼动特性先做**能力探测式请求**——直接请求当前 features，会话建立后检测 `inputSources[].eyeGaze`；若真机 PICO Browser 需要显式 feature 字符串（如 `'eye-tracking'`），用「带 feature 请求失败 → 去掉重试」的兜底，避免整个会话请求被拒。
   - `handleAimFire` 无需改逻辑（它已与 ray source 无关）；确认 dwell 触发时 `xrInputObscured` 闸门与暂停闸门行为一致。
4. **文案与引导**：`game/src/core/i18n.ts:52,165` 的 `controlsHintXr` 改写为完整输入矩阵（手柄扳机/握持、裸手捏合、注视 dwell），并新增 dwell 进度提示文案；`onboarding.ts` 第三步（`i18n.ts:60-61,173-174`）目前只讲拖动/空格/P，应增加 XR 眼手步骤（或在 XR 首次进入时用 3D 座舱上方的一次性提示牌，因为 DOM 引导在 XR 不可见）。
5. **测试与无头 harness**：扩展 `game/src/__tests__/xrInput.test.ts`（dwell 计时/取消/只触发一次、eyeGaze 射线优先级、hand 分类）；在 `game/tests/visual/harness/spatial-harness.ts` 增加「gaze dwell 点暂停→Resume」场景与基线截图。
6. **真机验收（P0-B，约 1 人日 + 设备时间）**：头显上线后（USB 或重连无线桥），用 `ego-qa`/adb 或 PICO Browser 远程调试，在页面挂只读调试钩子输出 `engine.input.getInputState()`（建议在 `main.ts` 的 `__NEON_COASTER__` 增加 `getInputState` 只读方法，便于验收）；按 `docs/iterate/contracts/B-T21.md:23` 的 T07 清单记录：无手柄时 inputSources 的 `targetRayMode/hand/eyeGaze`、捏合是否产生 select、dwell 全流程（选路线在浏览器 2D 页完成 → 进 XR → 注视 dwell 暂停 → 捏合/dwell 射击三邮戳 → 开排行榜切 Tab → 继续）。按实测调 dwell 时长与磁吸半径。

**最小可交付（只解决核心投诉）**：P0-A 的 dwell + 射线优先级 + 文案/文档对齐，约 3–4 人日（含自测）；裸手显式分类与关节可视化可作为同批或紧随的增量。

### P1-A：把拍照与明信片做进 XR 3D 座舱（约 1.5–2 人日）

1. 把 `main.ts` 中照片状态机与 `capturePhoto`/`exportPostcard` 闭包下沉为 `game/src/features/collect/photoController.ts`（或在 engine 上暴露 `enterPhotoMode/capturePhoto/exitPhotoMode/exportPostcard`），让 DOM 与 3D HUD 共用同一状态与导出管线。
2. `xrPanelLayout.ts` 的 `CockpitHudAction` 增加 `enter_photo`、`photo_shutter`、`photo_toggle_hud`、`photo_exit`、`export_postcard`；在暂停主页加「拍照」「明信片（仅 tidepost 且有收集）」入口，或新增第三级 `capture` 页面（取景提示 + 快门 + 隐藏座舱 + 退出）；`cockpitHud3d.ts` 增加对应绘制与命中。
3. XR 截帧：`gameEngine.captureFrame()` 在 `renderer.xr.isPresenting` 时改为用当前 XR 相机位姿（`renderer.xr.getCamera()`）把场景以 1920×1080 离屏渲染到 `WebGLRenderTarget`/2D canvas（拍照模式每帧或快门时渲染一次 mono 视角），再走现有 `photoMode.composePhotoCanvas`；2D 路径保留 `copyFrameToBuffer`。
4. 导出通道：PICO Browser 无 `NeonCoasterHost`，验证 `navigator.share` 与 `<a download>` 在 PICO Browser 的实际行为；若下载目录/分享不可用，评估由 APK 侧提供「浏览器内页面无法调桥」的替代（例如 XR 拍照后提示退出沉浸再导出，或用 PICO 系统截图），并在文档如实说明。

### P1-B：XR toast 与 2D 排行榜入口（约 1 人日）

1. `CockpitHud3D` 渲染状态增加 `toastMessage`/`toastRemaining`，在面板上方或座舱顶部画双语胶囊 toast（带淡入淡出），`gameEngine.tick` 传入 `this.toastMessage`。
2. `index.html` 增加 DOM 排行榜/称号/路线面板（站台 header 与暂停 sheet 加入口按钮），`main.ts` 用 `buildSpatialPanelData` 渲染紧凑 DOM 列表（可复用 `modes/panelData.ts`，新增一个纯 DOM 渲染函数或轻量模板），支持滚动看全部 50 行；这样窗口/触屏/键鼠也能看榜。
3. `spatialPanels.ts` 增加分页/滚动控制（上一页/下一页或射线拖拽），解除 `slice(0,6)`；同时给 Tab/关闭热区加 invisible padding（命中矩形比绘制矩形外扩 12–20 设计像素），为 dwell 留余量。

### P2：素材接入与质感升级（约 3–5 人日，可与 P0/P1 并行）

1. **音频先行（性价比最高，约 1 人日）**：新增 `game/src/audio/sampleBank.ts`（`fetch` ogg → `decodeAudioData`，加载失败回退现有合成），把 §4.2 的 CC0 过山车链条/棘轮/绞盘/风/人群采样接入 `rideSoundscape` 与 `audioEngine` 的对应层（采样做循环/变速/空间 pan，合成器保留为音乐与魔法音色）；UI 音换 cyberpunk-ui 采样；成就 jingle 接称号解锁。复制约 15–25 个 ogg 到 `game/public/audio/...`（预计 +2–5 MB），写 `game/public/audio/CREDITS.md`（含 Freesound sound ID/作者/URL 与 OGA 包许可；CC-BY 欢呼包若用则加署名）。
2. **模型/贴图分批（每世界 1–2 个迭代，约 2–4 人日）**：先潮汐（复用 `scripts/build-coaster-world.py` 流水线，补 Quaternius 植被与 Poly Haven 材质）；再雨线城用 Kenney City/Quaternius Cyberpunk GLB 做 1–2 个 InstancedMesh 批次替换最显眼的程序化楼群/道具，并加 `shanghai_bund`/`zwinger_night` HDRI 的 PMREM 环境（仅 VR/窗口，MR 保持透传无环境）；魔导城堡用 Fantasy Props。每批补 CREDITS 并跑 `npm test` + 视觉基线。
3. **资产台账清理（0.2 人日）**：删除或引用 `public/lucide/*.svg`（建议 `git rm` 死文件或在 CREDITS 说明图标为手绘 Lucide 几何）；为 `castle-cowling.glb` 补原创说明与（如有）Blender 构建脚本到 `scripts/blender/`。

### P3：文档与发布口径对齐（约 0.5 人日，P0 真机验收后做）

- 按验收后的真实能力改写 `README.md:85,111,194-205,229`、`skills/neon-coaster/SKILL.md:8`、`docs/CONTEST_SUBMISSION_KIT.md:29` 的输入矩阵：验收通过前，对外只宣称「PICO 6DoF 手柄完整 + 桌面键鼠/触屏 + 头中心凝视准星」，眼动/裸手标注「实验性，需 PICO Browser 能力支持」；P0 真机证据齐备后再恢复 Gaze+Pinch 宣称并附验收记录。
- 把 README 能力措辞纳入自动化守卫（例如 `scripts/check-claims.mjs` 扫描 README/SKILL/KIT 中 `Pinch/捏合/eye+pinch` 与能力表一致性，或在现有 `diagnosticCopy` 测试旁加文档断言），防止再次漂移。
- 更新 `docs/iterate/contracts/B-T21.md` 的 T31 状态与 `docs/iterate/PR_DESCRIPTION.zh-en.md` 遗留清单；`android/vibelab.yaml:77-79` 当前只声明 `controller_support`+`mixed_reality` 且注释明确眼手不虚标，P0 验收后再按 CLI 枚举决定是否调整。

### 工作量汇总

| 批次 | 内容 | 估算（单人） | 价值 |
| --- | --- | --- | --- |
| 最小闭环 | P0-A dwell+眼/手射线+能力表/测试+文案 + P3 文档对齐 | 3.5–4 人日 | 直接消除「没手柄玩不了」与虚标，达到用户要求的眼手一等输入 |
| 完整眼手 | P0-A 全部（显式 hand 分类/关节可视化）+ P0-B 真机验收调参 | +1.5–2 人日（含设备时间） | 对标 Space Pro 默认范式，拿到真机证据 |
| XR 功能补齐 | P1-A 拍照/明信片进 XR + XR 截帧 + P1-B toast/DOM 榜单/面板滚动 | 2.5–3 人日 | 旗舰收集/拍照功能在 VR 内闭环，反馈完整 |
| 素材升级 | P2 音频采样 + 模型/HDRI/贴图分批 + 台账 | 3–5 人日 | 回应「素材基本没用、太糙」，质感对标商店应用 |
| **合计** | 全部 | **约 10–14 人日**（并行可压缩到约 1.5–2 周日历） | — |

建议执行顺序：**P0-A 最小闭环 → P3 文档降级/对齐（立即消除参赛材料风险）→ P0-B 真机验收 → P1 → P2**。P2 音频采样可与 P0/P1 完全并行（不同文件：新增 `audio/sampleBank.ts` 与素材目录，不改输入链路）。

---

## 6. 真机验证清单（P0-B/T07/T31 用，设备当前离线）

`adb devices`（2026-12-05 审计时）：`127.0.0.1:15555 offline`，USB 设备未列出。设备上线后建议按以下只读/验收步骤执行，证据脱敏后回写本文件与 neoncoaster `docs/iterate/evidence/`：

1. 连接：`~/Library/Android/sdk/platform-tools/adb devices`（多 transport 时显式 `-s`）；唤醒头显并确认 PICO Browser 可用。
2. 安装/启动当前 APK（或 `cd game && npm run dev` + `adb reverse tcp:5173 tcp:5173`），从 APK 站台走「潮汐邮路 → 沉浸 VR」交接，确认 PICO Browser 打开 `http://127.0.0.1:18477/...` 且 loopback 服务器在浏览器进程访问时仍存活（G15）。
3. **无手柄场景**（手柄关机/不配对）：在 PICO Browser 进入沉浸会话后，通过远程调试或页面只读钩子记录 `XrInputController.getInputState()`：`presenting`、`connectedControllers`、`activeAimSource`、`xrHandApiAvailable`、`xrEyeApiAvailable`；并在 `session.inputSources` 上记录每个源的 `targetRayMode/hand/eyeGaze/gamepad`。
4. 验证裸手：开启系统手追踪，观察捏合是否产生 `selectstart`（游戏内是否开火/点按钮）、射线位姿是否为手 aim ray、有无触觉（预期无）。
5. 验证 dwell（P0 实现后）：注视座舱暂停按钮保持 ~0.9 s 是否触发；注视目标是否出现进度环并开火；dwell 与捏合是否会重复触发同一动作（应只触发一次）。
6. 全流程无手柄走查：站台选路线（2D 浏览器页）→ 确认卡 → XR 内暂停 → 设置循环切换 → 开排行榜/Tab/关闭 → 射击三邮戳 + 交袋 → 慢动作按钮 → （P1 后）拍照/明信片。
7. 有手柄回归：扳机/握持/触觉 7 图案、断连回退凝视、90 fps 帧时（README 明确 72–90 FPS 仍是设计目标、无持续帧测，`README.md:72` 附近）。
8. 导出链路：PICO Browser 内拍照/明信片的 Web Share/下载结果；APK WebView 内 `shareImagePng` 系统分享（T23/T24 合同要求的 T07 项）。

---

## 7. 本次审计的验证记录

- 通读：`game/index.html`（213 行）、`game/src/core/` 全部 16 个 TS（重点 `xrInput.ts` 677 行、`gameEngine.ts` 1167 行、`main.ts` 697 行、`spatialPanels.ts` 672 行、`cockpitHud3d.ts` 605 行、`xrPanelLayout.ts` 189 行、`i18n.ts`、`onboarding.ts`、`launchParams.ts`、`breachButton.ts`、`style.css` 611 行）、`game/src/modes/`（`index.ts`、`leaderboard.ts`、`panelData.ts`、`collection.ts` 等）、`game/src/audio/` 4 模块、`game/src/features/collect/` 3 模块、`game/src/worlds/` 关键加载点与锚点、`android/` 全部 Kotlin 主文件与 Manifest、`android/vibelab.yaml`、README/SKILL/参赛包/T21 合同/PR 描述。
- 依赖源码核对：`game/node_modules/three/build/three.module.js`（r174.0）WebXR 事件路由 `:12707-12726,12979-13043` 与 `three.core.js:18687-18801`（`WebXRController` connect/dispatch）。
- 自动化验证：在 `game/` 执行 `npx vitest run` → **20 个测试文件、200 个测试全部通过**（Duration 2.61s），含 `xrInput.test.ts`（能力诚实表、凝视初始态、连接切换、select/squeeze 路由、hand/eye API 可见但 consumed=false）与 `diagnosticCopy.test.ts`（XR 提示不得含 pinch/捏合）。
- 素材盘点：`find` 全仓媒体文件清单 + `ls -la` 字节数 + 解析 `castle-cowling.glb` GLB JSON 元数据；对照 `pico-asset-library/CATALOG.md` 与 `audio/`、`kenney/coaster-kit/` 实际目录。
- 设备状态：`~/Library/Android/sdk/platform-tools/adb devices` → `127.0.0.1:15555 offline`，故未做真机/浏览器交互；文档中所有 PICO Browser 运行时行为均标注待验证。
- 未做事项：未运行构建/typecheck（测试已覆盖核心逻辑；任务为只读审计且要求不改代码）；未启动浏览器做可视化走查（本任务交付物为审计文档，且设备离线）；未审计 `game/tests/visual` 基线图片内容本身（仅引用其存在与报告）。

## 8. 相关文件索引（审计对象内相对路径）

- 输入核心：`game/src/core/xrInput.ts`、`game/src/core/gameEngine.ts`、`game/src/core/main.ts`、`game/src/core/xrPanelLayout.ts`、`game/src/core/cockpitHud3d.ts`、`game/src/core/spatialPanels.ts`、`game/src/core/i18n.ts`、`game/src/core/onboarding.ts`、`game/src/core/launchParams.ts`、`game/src/core/breachButton.ts`、`game/src/core/style.css`、`game/index.html`
- 模式/数据：`game/src/modes/leaderboard.ts`、`game/src/modes/panelData.ts`、`game/src/modes/collection.ts`、`game/src/modes/challengeModes.ts`
- 收集/导出：`game/src/features/collect/photoMode.ts`、`game/src/features/collect/postcardExport.ts`、`game/src/features/collect/canvasExport.ts`
- 世界/素材加载：`game/src/worlds/rainlineCity.ts`、`game/src/worlds/arcaneCastle.ts`、`game/src/worlds/tidepostHarbor.ts`、`game/src/worlds/coasterGeology.ts`、`game/src/worlds/tidepostMail.ts`、`game/src/worlds/shared/shaders.ts`
- 音频：`game/src/core/audioEngine.ts`、`game/src/core/spatialAudio.ts`、`game/src/audio/musicComposer.ts`、`game/src/audio/tidepostAudio.ts`、`game/src/audio/rideSoundscape.ts`
- Android：`android/app/src/main/kotlin/dev/neoncoaster/xr/MainActivity.kt`、`LocalGameHttpServer.kt`、`ImageShare.kt`、`NeonDeepLink.kt`、`android/app/src/main/AndroidManifest.xml`、`android/vibelab.yaml`
- 文档/合同：`README.md`、`skills/neon-coaster/SKILL.md`、`docs/CONTEST_SUBMISSION_KIT.md`、`docs/iterate/contracts/B-T21.md`、`docs/iterate/PR_DESCRIPTION.zh-en.md`、`game/public/assets/coaster-world/CREDITS.md`
