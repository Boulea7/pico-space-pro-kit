# 抽象名画馆 · 黄团修复师（Meme Museum: Blob Restorer）· 空间交互评审（uiux_r3）

- 评审日期：2026-12-04
- 评审对象：抽象名画馆 · 黄团修复师（本机 `/Users/ln/Developer/Personal/meme-museum-xr`；PICO Space Pro / PICO OS 6 / PICO Spatial SDK 6.3.4 平面面板 + 应用内 WebView；包名 `io.github.boulea7.mememuseum`；公开仓库 <https://github.com/Boulea7/meme-museum-xr>，本次 `curl` 实测 HTTP 200）
- 评审基线：本地工作树干净，HEAD `e87deb4`（`test: add 45-minute soak simulation and stability audit checklist`）；`git ls-remote` 显示公开仓库 `main` 停在父提交 `37cbcab`，即浸泡测试提交尚未推送（2026-12-04 核实）。
- 任务范围：WebView 里的手势与射线、修复玩法手感、多窗口与空间音频使用、键盘兜底、长时间运行风险（WebView 内存）。产出总体评分（满分 15）、最多 20 条问题、5 个低成本空间升级点。
- 证据来源（均为本机文件、本次实跑或公开 URL）：`README.md`、`docs/GDD.md`（设计基线 v 章节）、`docs/TECH_NOTES.md`、`docs/SOAK_CHECKLIST.md`、`PRIVACY.md`、`vibelab.yaml`、`web/` 全部核心模块（`app.mjs` 1136 行、`scene.mjs` 991 行、`input.mjs`、`dwell.mjs`、`audio.mjs`、`host.mjs`、`lifecycle.mjs`、`config.mjs`、`catalog.mjs`、`state.mjs`、`vandal.mjs`、`puzzle-stage.mjs`、`reward.mjs`、`guide.mjs`、`puzzles/find.mjs`、`puzzles/sequence.mjs`、`puzzles/tiles.mjs`、`puzzles/view-util.mjs`、`index.html`、`style.css` 1453 行）、`app/src/main/kotlin/io/github/boulea7/mememuseum/` 下宿主与桥全部 Kotlin、`app/src/main/AndroidManifest.xml`、`test/` 19 个测试文件、`docs/media/` 7 张 QA 截图（PNG 元数据 1600×1000 与 1080×1350）、`store/` 7 张 2560×1440 详情帧与 `store/README.md`、`.github/workflows/ci.yml`、素材文件尺寸/像素（`sips`/`du`）；看板仓平台文档 `/Users/ln/Developer/Personal/pico-space-pro-kit/docs/CONTESTS_AND_AWARDS.md`、`CONTROLLERS_AND_TRACKERS.md`、`PITFALLS_AND_HARDWARE_BUGS.md`、`SPATIAL_GAME_STUDIES.md`；同系列评审 `docs/reviews/uiux_r3/focusspace-xr-interaction.md`（仅作格式与 API 佐证）。
- 本次实跑：在项目根执行 `npm test`（Node v26.13.1），结果 `tests 117 / pass 117 / fail 0`，含 45 模拟分钟确定性浸泡；`grep -c '@Test' app/src/test/kotlin` = 26，与 README 声明一致。未运行 Gradle、未执行 adb、未启动头显、未修改被评仓库任何文件。
- 证据边界：只读评审 + Web 单测实跑。所有截图均为桌面/CDP 渲染帧（`docs/media/*.png` 为 1600×1000，`store/detail-*.jpg` 为 2560×1440），**没有头显真机截图或真机 soak 记录**（`docs/SOAK_CHECKLIST.md:216-227` 签收表空白；`README.md:219-220,322-325` 声明真机验收待授权）。凡依赖 PICO WebView 射线事件链、手柄马达、空间音频路由、真机内存/帧率的结论均标「待核」。报告不使用任何第三方游戏/影视 IP 的名称、角色或美术；六幅画作均为项目台账登记的公有领域作品（`web/art/CREDITS.json`），正文以站号/谜题类型指代。

## 总体评分：11 / 15

一句话结论：**这是一个把「2D Web 游戏的交互兜底与工程卫生」做到系列顶尖水平的作品**——三类谜题各有纯逻辑核心 + DOM 视图 + node:test 覆盖，键盘-only 通关协议真实落地且对 Space/Enter/方向键/Esc 的事件边界处理细致，dwell 状态机四档可调、60px 命中契约进了测试，触觉/音效/字幕/粒子多通道等价，定时器袋、存档封顶与损坏备份、音频节点释放、45 分钟确定性浸泡、安全桥策略测试、CI 全链路都在；但作为 PICO Space Pro 的「空间交互」作品，它的空间层是**单块 1280×720 dp 平面 WebView 面板里的 three.js 透视画廊**：宿主只接通了射线点击、Menu/返回暂停与右手柄震动，**没有多窗口、没有任何空间化音频、没有摇杆/面键映射、XR 入口因 DOM 谜题而诚实隐藏**，而招牌「悬停 dwell」在 PICO WebView 射线链上是否成立、720p 下面板内竖幅画标记密度、WebView GPU 纹理内存与 30 分钟热漂移，全部停留在待所有者真机执行的协议层。完成下列 U1–U3 三个纯代码低成本项并跑完 `docs/SOAK_CHECKLIST.md` §2/§4 真机矩阵后，可达 13/15。

| 评审维度（满分） | 得分 | 主要依据 |
| --- | --- | --- |
| WebView 手势/射线与输入降级（4） | 3 | Pointer Events 统一鼠标/触摸/笔、射线拾取共用 generous 隐形盒、dwell+点击去重、键盘协议完整（`web/input.mjs`、`web/scene.mjs:692-699`）；但手柄射线 hover 链待核、宿主无摇杆/面键映射、无屏幕转向按钮、XR 路径隐藏 |
| 修复玩法手感与多通道反馈（4） | 3 | 三类谜题参数化、吸附 120ms、dwell 600ms+衰减、五声音阶递增、10–20ms 触觉、星尘/涟漪/光扫演出、错答不扣星（`web/puzzles/`、`web/config.mjs:49-80`）；触觉硬编码右手且单一 profile、通关无震动；720p 标记热区重叠为推算风险 |
| 多窗口与空间音频（3） | 1 | 单一 Planar 窗口 + DOM 模态；奖励卡注释自称「second spatial window seed」但仍是 DOM（`web/reward.mjs:3-5`、`web/index.html:253`）；音频为 2D 四总线、无 Panner，音乐滑条接空总线 |
| 键盘兜底与无障碍（2） | 2 | 键盘可通关且有测试与 aria 标签、三档字号、高对比、减动效、字幕、dwell 四档；瑕疵为谜题内方向键冒泡误转相机、模态无焦点陷阱、移动端断点热区 46–50px |
| 长时运行 / WebView 内存与稳定性（2） | 2 | 逻辑泄漏防护、浸泡仿真、生命周期门控、WebView destroy/下载 executor shutdown 均有代码与测试；但全分辨率纹理常驻、无自适应分辨率/onTrimMemory、真机 PSS/帧率/热数据空白 |
| 合计 | **11 / 15** | 工程完成度显著高于「参赛平均」，空间原生维度与真机证据是扣分主因 |

---

## 一、任务指定检查项逐项核查

### 1.1 WebView 里的手势与射线：桌面指针链完整，头显射线链是「同一套 DOM 事件」的待核假设

**代码事实：输入抽象是统一的 Pointer Events + 一套 three.js Raycaster，没有为 PICO 手柄写任何专用通道。**

| 环节 | 实现事实 | 来源 |
| --- | --- | --- |
| 画廊拾取 | `pickAt(clientX,clientY)` 用 canvas 包围盒把客户端坐标转 NDC，`raycaster.setFromCamera` 后与 6 个不可见 `BoxGeometry` 命中体（`MeshBasicMaterial({visible:false})` 仍可被射线相交）求交，命中体比画框+铭牌大一圈（`outerW+0.25, outerH+0.55, 深 0.7`） | `web/scene.mjs:583-589,693-699` |
| 指针状态机 | 7px 位移阈值区分点击与拖拽环视；`setPointerCapture` 保证拖出 canvas 仍收 up；只有「按下始于 canvas」的 pointerup 才触发选站，DOM 面板上的按下不会穿透到画布 | `web/input.mjs:82-137`；阈值 `web/config.mjs:19`（`clickMovePx:7`） |
| dwell 凝视 | 纯状态机 600ms 累积、离开 300ms 衰减、每次连续访问只确认一次；画廊环是跟随指针的 40px SVG 环；dwell 完成与同次点击去重（`lastDwellConfirm`） | `web/dwell.mjs:1-58`；`web/input.mjs:191-199`；`web/style.css:140-161` |
| 谜题内 dwell | 找黄团/序列灯各自在 marker 按钮上用 `pointerenter/pointermove/pointerleave` 驱动独立 dwell 机，环进度写 `--p`；点击与 dwell 走同一 catch/press 逻辑 | `web/puzzles/find.mjs:213-229,261-268`；`web/puzzles/sequence.mjs:243-258,271-277` |
| 触摸 | canvas `touch-action:none`（拖拽环视不被浏览器手势抢占），按钮 `touch-action:manipulation`；触屏无 hover 时点按直接确认，dwell 是冗余增强而非唯一路径 | `web/style.css:87,101-107`；`web/input.mjs:101-110` |
| WebXR 射线（已写但生产不可达） | scene 内建两个 controller 的射线 Line + `select` 事件 → 同一 `targets` 命中体 → `onXRStation`；`enter()` 请求 `immersive-vr` + optional `hand-tracking`，并有 viewer pose 对齐 rig | `web/scene.mjs:779-815,977-983` |
| XR 入口闸门 | `#btn-xr` 默认 `hidden`，仅当 `globalThis.MemeMuseumHost.openXR` 是函数才显示；宿主桥只有四方法、无 openXR；即使浏览器报告 `navigator.xr` 也不露出，理由是三类谜题与证书都是 DOM 层、沉浸式会话里不可见不可玩 | `web/app.mjs:1059-1081`；`web/host.mjs:21-33`；`app/.../bridge/MemeMuseumHostBridge.kt:17-21` |
| 宿主可见性兼容 | 自定义 `SpatialVisibleWebView` 把所有可见性回调强制为 VISIBLE，绕过 PICO OS 6 `SpatialLaunchActivity` DecorView=INVISIBLE 导致 WebView 0 FPS 黑屏的已知深坑；底色用与页面一致的 `#F6F1E7` 避免白闪与透明层丢帧 | `app/.../web/MemeMuseumWebView.kt:40-85,162-165`；坑源文档 `/Users/ln/Developer/Personal/pico-space-pro-kit/docs/PITFALLS_AND_HARDWARE_BUGS.md:340-396` |
| 生命周期转发 | `onPause` 先派发 `meme-background` 再 `WebView.onPause()+pauseTimers()`；`onResume` 反向；web 侧四信号门控（nativeVisible/pagePresent/document.hidden/XR session） | `app/.../platform/LaunchActivity.kt:87-109`；`web/lifecycle.mjs:5-45` |

**评价：** 代码层面的输入架构是干净且经过测试的（dwell 状态机、椭圆命中、坐标约定都有 node:test，本次 `npm test` 117 全绿）。但必须指出三点空间交互现实：

1. **【待核】PICO OS 6 空间面板里的手柄射线如何映射到这个 WebView，仓库没有任何真机记录。** 项目自己的浸泡协议假设「手柄射线/扳机或头显内指针操作面板……与 WebView 内 DOM 事件路径共用同一套 `web/input.mjs` 路由」（`docs/SOAK_CHECKLIST.md:37-39`），但看板仓平台笔记明确：PICO Browser / WebView / Web App Runtime 是三个共享 Chromium M138 内核但能力不同的栈，**应用内 WebView 不提供完整 WebXR**（`/Users/ln/Developer/Personal/pico-space-pro-kit/docs/SPATIAL_DEV_ROUTES.md:80`；`docs/TECH_NOTES.md:17,786-793`）。射线在平面面板上通常被系统翻译成指针/触摸事件，但「静止瞄准是否持续产生 `pointermove`/`pointerenter`（hover）」决定 dwell 招牌是否可见——这一点只能真机或 `chrome://inspect` 探针确认（debug 包未调用 `WebView.setWebContentsDebuggingEnabled`，见 `MemeMuseumWebView.kt` 全文无该调用，真机调试需另开）。
2. **【已核实】宿主没有把手柄的摇杆、面部键接进 Web。** `LaunchActivity.onKeyDown` 只处理 `KEYCODE_MENU` 与 `KEYCODE_BUTTON_START`（且 `repeatCount==0`）映射暂停（`LaunchActivity.kt:73-85`）；GDD §11.2 设计的摇杆 snap turn、左手 X/右手 A 开地图、Y/B 开证书墙（`docs/GDD.md:610-623`）在交付宿主中无映射；Web 内也没有 GDD §11.1 规定的屏幕边缘转向按钮（`docs/GDD.md:597`）。射线用户在画廊的转向手段只有「按住拖拽环视」，且 `lookDrag` 的 yaw 被钳在 ±0.785 rad（约 ±45°，`web/config.mjs:19`、`web/scene.mjs:680-685`）。选站有底部 dock 六按钮、地图、数字键与 3D 命中盒四条路径，所以不阻塞通关，但「手柄空间输入」的兑现度是射线点击 + Menu 暂停 + 震动三件。
3. **【已核实】XR 代码是「面向未来的同构射线」而非当前体验的一部分。** `scene.mjs` 的 controller ray 只对画廊站点命中体生效，即使强行进入 immersive-vr，DOM 修复台不会被合成进 XR；隐藏入口是正确的产品决策（避免进入一个不能玩谜题的 XR 画廊，`README.md:307-312`），也与 `vibelab.yaml:71-74`「只声明 controller_support，不虚标手势/眼动/MR」的克制一致。评审不应把未交付的 XR 层计为缺陷，但应把「WebView 平面面板内的射线手感」作为本作品实际的空间交互主战场来评分。

### 1.2 修复玩法的手感：参数、反馈链与容错都落到了代码与测试，「手感」主要差在设备链与密度

| 玩法环节 | 实现事实（手感相关常量） | 来源 |
| --- | --- | --- |
| 找黄团 | 5/4 个目标，椭圆 UV 命中 + 15mm 等效 padding；大目标半径 0.11m、小目标 0.085m，屏幕最小 48px 口径；dwell 600ms；收集动画 450ms；命中后 9 粒星尘 + 音调随收集数上行（520+n×72 Hz）+ pop 合成音 + 15ms 触觉；大目标额外 giggles 与字幕 | `web/catalog.mjs:35-41,162-167`；`web/config.mjs:60`；`web/puzzles/find.mjs:29-37,159-189` |
| 顺序点亮 | 5 灯（星夜站）/3 灯（少女站），半径 0.075–0.12m；正确音为五声音阶 C4–A4/E4–C5（0.42s 正弦 + 4 个采样 ding 轮换）+ 12ms 触觉；下一个目标呼吸脉冲、淡入路线、序号徽章；按错只抖动 300ms + 柔和 oops + 10ms 触觉 + 免费强脉冲（连续 2 错升级），不扣星、不重置进度 | `web/config.mjs:70-77`；`web/puzzles/sequence.mjs:197-230`；`web/catalog.mjs:64-69,114-118` |
| 碎片拼图 | 2×3（6 块）与 3×3（9 块）；吸附半径 0.12m/0.10m（格单位换算）+ 80px 桌面兜底双判据；拖拽 6px 阈值出幽灵片；吸附 120ms 动画后锁定，锁定音 + 20ms 触觉；放错留在释放点，同片连续 3 次放错自动强提示；洗牌保证非恒等且任意排列可解 | `web/puzzles/tiles.mjs:94-107,369-463`；`web/config.mjs:61-69`；`web/puzzle.mjs`（纯逻辑，测试覆盖） |
| 修复演出 | 5.2s（减动效 2.6s）：DOM/Canvas 交叉淡化 + 条纹涟漪 shader + 光扫带 + 3D 画廊同画同步光扫/波纹；提交点在 `dur-1.0s`，另有 `dur+900ms` 安全定时器与单一 commit choke，过场中暂停可冻结时钟且证书只提交一次 | `web/puzzle-stage.mjs:330-461`；`web/scene.mjs:704-746`；`web/config.mjs:79` |
| 反馈等价性 | 每个声音事件都有视觉等价（进度点/计数/脉冲/粒子/字幕），字幕默认开且可关；`prefers-reduced-motion` 与设置开关双路生效（演出压缩、粒子/漂移降级、CSS 动画近乎归零）；高对比模式加粗环与 Okabe-Ito 蓝/橙 | `web/app.mjs:46-48,442-447`；`web/style.css:707-728`；`docs/GDD.md:909-921` |
| 提示与星级 | 主动 H/灯泡与 20s 闲置探头都走 `addHint` 计 `hintsUsed`（GDD §6 明确闲置提示计 1 次、§7 星级 0/1/≥2 → 3/2/1 星）；连续错答的卡住兜底不重复计分；提示永不替玩家完成 | `web/app.mjs:666-709`；`docs/GDD.md:364-393` |

**手感评价：** 这是「参数化、可测试、无惩罚」的平静系解谜，反馈密度克制且层次清楚（视觉/听觉/触觉三通道在每个提交点同时触发），符合看板仓赛事准则第 8 条「声音与震动仅在明确锁定、提交瞬时触发，绝不在悬停扫视时响或震」（`/Users/ln/Developer/Personal/pico-space-pro-kit/docs/CONTESTS_AND_AWARDS.md` 准则 8；`CONTROLLERS_AND_TRACKERS.md:260-267`）——代码里 `audio.uiHover()` 已定义但全仓无调用（`web/audio.mjs:287`，grep 核实），画廊 hover 只做 emissive/环缩放，没有悬停音/震。

手感层面的保留意见：① 触觉参数虽落在推荐频段，但所有事件共用 `level=42/frequency=180Hz` 单一曲线（`app/.../bridge/HapticCuePolicy.kt:14-29`），10ms 错答与 20ms 吸附只有时长差，且修复完成/证书/终章没有触觉脉冲（`web/app.mjs:884-911`）；② 招牌 dwell 的「填满即触发」在桌面鼠标下有环反馈，但在头显射线链上的实际停留稳定性（射线手抖、面板分辨率、环只有 40px CSS）待核；③ 1280×720 面板内 1 号站竖幅画的标记密度问题见问题 7；④ 闲置 20s 自动提示会计星（设计如此），但首 60 秒引导播放期间闲置时钟并未被引导节拍重置（`web/app.mjs:724-729` 的 eligible 不含 guide 状态），新玩家若专注观看引导脚本超过 20s 未产生「有效操作」，可能在第一幅画被计一次提示而影响三星——这与 GDD「教学引导不计分」的精神存在边界摩擦，建议真机走查（见问题 10 关联项）。

### 1.3 多窗口与空间音频：两个维度都选择了「单面板 + DOM 层」路线，是本作品与「空间原生」评分差距最大的部分

**多窗口事实：**

- 宿主只有一个空间容器：Manifest 声明 `pico.spatial.windowcontainer.id=MainPlanarWindow`、`style=1`（Planar）、`defaultsize=1280x720 dp`（`app/src/main/AndroidManifest.xml:52-71`）；`vibelab.yaml:90-97` 的 `spatial.containers` 也只有这一项；Kotlin 入口是 `SpatialApplication.launch(::mainApp)` → `DefaultWindowContainer { MemeMuseumPanel() }` 内一个填满的 `AndroidView { MemeMuseumWebView }`（`MemeMuseumApp.kt:44-63`；`SpatialApplication.kt:12-17`）。
- WebView 侧明确禁用多窗口：`setSupportMultipleWindows(false)`、`javaScriptCanOpenWindowsAutomatically=false`、无 `WebChromeClient.onCreateWindow`（`MemeMuseumWebView.kt:172-179,220-231`）；所有「窗口」——设置、暂停、收藏馆（地图+证书墙双页签）、素材许可、隐私政策、修复台、证书侧卡、终章——都是同一 DOM 树内的 overlay/模态（`web/index.html:106-306`），由 `app.mjs` 的 `MODAL_IDS` 与 stage/reward/finale 三个 root 管理（`web/app.mjs:338-402,922-976`）。
- 代码里有两处把 DOM 面板称为「未来/第二空间窗口」的种子注释：收藏馆注释 `Collection panel: gallery map + certificate wall (future spatial window)`（`web/index.html:253`）；奖励卡注释 `The reward panel is the "second spatial window" seed (GDD §4.1/§4.6 and the task brief)`（`web/reward.mjs:3-5`）。但二者当前都是单 WebView 内的 `position:fixed/absolute` 层，不占独立空间表面。
- 平台基线：看板仓赛事准则把「真正的多窗口协同（Subwindow / 独立视频窗 / WebSpatial initScene）」列为中国区创新 25 分的红线，并明确「绝不做把平面手机页塞进单块悬浮框」（`/Users/ln/Developer/Personal/pico-space-pro-kit/docs/CONTESTS_AND_AWARDS.md` 第四节准则 1）；同系列原生 Spatial Compose 作品（如 FocusSpace）已实现主窗 + 独立统计 `WindowContainer` + 右侧 `Subwindow` + 底部 Augment（见 `docs/reviews/uiux_r3/focusspace-xr-interaction.md:25-34`）。Meme Museum 的 GDD 本身把目标写成「PICO Space Pro（WebXR 一体机）」并规划了 WebXR 谜题层（`README.md:7,307-312`；`docs/GDD.md:610-644`），当前里程碑交付的是「离线 Android Spatial 宿主中的 2D 面板 Web 核心」，`vibelab.yaml:71-74` 对此有诚实的能力声明（只列 `controller_support`）。

**空间音频事实：**

- Web 音频图为 `master(Gain) → ctx.destination`，下挂 `sfx / ambience / music` 三个总线 Gain，四个音量独立持久化（`web/audio.mjs:133-147,190-198`；`web/config.mjs:83-89`）；全仓 grep 无 `PannerNode / StereoPanner / createPanner / HRTF`，Kotlin 侧无 `MediaPlayer/SoundPool/AudioTrack/AudioManager`（grep 核实；`docs/SOAK_CHECKLIST.md:155` 同结论）。
- 所有点位音效（收集、顺序 ding、吸附、UI、提示、完成琶音、证书铃）都走 sfx 总线的双声道直连；唯一持续声源是 `ambience-gallery-loop.ogg` 单循环（`web/audio.mjs:228-239`）。**没有任何声音按六站在环形画廊中的方位做声像/距离化**——尽管 3D 场景里每站有明确世界坐标与相机 pose（`web/catalog.mjs:178-191`；`web/scene.mjs:636-649`），TECH_NOTES 的设计建议本是「为每站接 PannerNode，收集音与黄团嗓音固定在画的位置，玩家转头后声音仍在那幅画」（`docs/TECH_NOTES.md:425-485`，尤其 :456-460），看板仓游戏研究也把 Web Audio `PannerNode` 列为该类画廊体验的标准低成本空间音频路径（`/Users/ln/Developer/Personal/pico-space-pro-kit/docs/SPATIAL_GAME_STUDIES.md:23`，附 W3C PannerNode 与 PICO SpatialAudio 样例链接）。
- 「音乐」音量滑条控制的 music 总线没有任何声源接入：`SAMPLE_FILES` 14 个采样无音乐文件（`web/audio.mjs:9-24`），全部 `playSample/chirp/blip` 默认或显式走 sfx（grep `bus:'music'` 无命中）；设置 UI 却有「音乐」滑条并持久化 `musicVolume`（`web/index.html:184-187`；`web/app.mjs:441`；`web/state.mjs:45,111`）。GDD §12.2 规划的五声背景音乐与按画切换的环境声（海浪/风等）未实现（`docs/GDD.md:662-675`）。
- 待核项：PICO OS 6 空间合成器是否对平面面板 WebView 的音频输出做系统级方位化路由，本机文档未给出 WebView 音频空间化的明确结论，需真机 `dumpsys audio` + 听感确认；但应用自身没有任何空间音频设计是确定的。

**评价：** 对一款「平静系、坐姿、单面板」的解谜游戏，单窗口 + DOM 模态在交互闭环上是自洽的（地图/证书/设置都有完整开合与返回链），不构成功能缺陷；但本评审任务明确把「多窗口与空间音频使用」列为检查项，且作品定位是 PICO Space Pro 空间作品、赛事 rubric 把多窗口列为基本要求，因此这两个维度是评分的主要扣分项，也是 U1/U4 两个升级点的直接依据。

### 1.4 键盘兜底：桌面/外接键盘路径是全仓完成度最高的输入通道，键盘-only 可通关有协议、有测试

- **全局映射完整且不抢原生激活**：`Digit1-6` 选站、`H` 提示、`M` 地图、`C` 证书、`L` 语言、`P/Esc` 暂停/关闭、`←/→/A/D` 转向、`Space/Enter` 确认当前 hover；对 `input/textarea/select/contenteditable` 放行，对聚焦在 `button/a/[role=button]` 上的 Space/Enter 不 `preventDefault`，交给浏览器原生点击（`web/input.mjs:36-47,148-181`）。README 映射表与代码一致（`README.md:50-71`）。
- **三类谜题都有键盘通关协议**：找黄团/序列用 Tab 到 marker 按钮 + Enter/Space（marker 本身是 `<button>`，原生 click 即确认）；碎片拼图实现了完整的「Tab 聚焦碎片 → Enter/Space 拾起 → 方向键移动键盘光标（靠近正确槽位高亮 can-snap）→ Enter/Space 放下 → Esc 取消 → 失焦自动取消」协议，且拾起态的方向键/Esc/Enter 在 piece 监听器里 `stopPropagation`，不会冒泡到全局转向/确认路由（`web/puzzles/tiles.mjs:239-259,465-556`）。README「键盘-only 可通关」的承诺与实现相符。
- **宿主返回/菜单键等价 Esc/P**：Android 13+ `OnBackInvokedCallback` 与 API 32 `onBackPressed` 双路径 + 250ms 合并；Menu/Start 键只取 `repeatCount==0` 首次；统一 `evaluateJavascript("window.__mmPause()")`，JS 返回 `"true"` 表示已关模态/开暂停，返回 false（标题画面）才 `finish()`（`LaunchActivity.kt:44-71,146-162`；`web/app.mjs:392-402`）。
- **无障碍基建**：所有图标按钮有 `aria-label`（含快捷键提示）、`aria-live` 状态区、`role=dialog/aria-modal`、开关 `role=switch/aria-checked`、地图点是带键盘处理的 SVG `role=button`（`web/index.html` 全文；`web/app.mjs:197-216`；`web/app.mjs:153-168`）；i18n zh/en 各 233 键 parity 有测试（`README.md:118-129`，本次测试实跑通过）。
- **残留瑕疵**（详见问题 10）：未拾起碎片/聚焦 marker 时按方向键会冒泡触发画廊 snap turn；全局键不过滤 `e.repeat`；模态无焦点陷阱；移动端断点 HUD 按钮缩到 46–50px 低于自家 60px 契约。总体上键盘兜底不仅是「能按」，而是把拼图这种拖拽玩法完整翻译成了离散键位操作，这在同类参赛作品中少见。

### 1.5 长时间运行风险（WebView 内存）：逻辑泄漏防护优秀，GPU 纹理/真机内存闭环未完成

**已经落地的防护（代码 + 自动化可证）：**

- 帧循环永不死链：`setAnimationLoop` 回调整体 try/catch，单帧错误只记录一次且 three r174 的下一帧调度不受影响；dt 钳 0.05s；临时 Vector/Quaternion 复用（`web/scene.mjs:840-926`，注释明确说明 rAF 链风险）。
- 视图定时器统一 `TimerBag`，谜题视图 `destroy()` 时 `clearAll()`，防止反复开合站点后回调打进已销毁视图或串到新视图；舞台过场有安全定时器与单一 commit choke（`web/puzzles/view-util.mjs:48-71`；`web/puzzle-stage.mjs:175-179,330-348`）。
- 集合与存档有界：谜题数组按目录目标数白名单/去重/截断（`web/state.mjs:286-298`）；存档字符串 200k 字符上限（`web/state.mjs:316`）；浏览器损坏备份保留 3 份并裁剪（`web/state.mjs:438-451`）；宿主桥 key ≤128 字符、载荷 ≤256KiB、空串删除（`app/.../bridge/BridgePolicy.kt`，14 个桥测试）。
- 音频节点用完断开、AudioContext 可 close、环境源单守卫（`web/audio.mjs:98-103,228-239,302-306`）；下载守护单线程 executor 在 WebView 销毁时 `shutdown()`（`app/.../web/DownloadExecutor.kt` + `MemeMuseumWebView.kt:132-152`）；Compose `DisposableEffect.onDispose` 做 stopLoading/removeJavascriptInterface/removeView/destroy 全套。
- 确定性浸泡：`test/soak-simulation.test.mjs` 两层（纯核心 2700 模拟秒 + 完整 app/mini-DOM 约 56 虚拟分钟，固定种子假时钟），断言无异常、状态不变量、集合上限、存档往返、定时器清空；本次 `npm test` 117 全绿包含该文件（墙钟约 12s 全量）。风险→代码位置对照表与 30 分钟真机协议见 `docs/SOAK_CHECKLIST.md:146-214`，诚实声明 WebGL/音频设备/手柄/热漂移不在桩覆盖内。

**仍存在的长时风险（任务点名的 WebView 内存面）：**

1. **纹理常驻且未压缩降采样**：六张原画为 1374×2048 至 2048×2048 级 JPG（`sips` 实测；`web/art/paintings/*.jpg` 合计约 7.7MB），场景为每站创建一个全分辨率 `originalTex`（`web/scene.mjs:484-516`）和一个 1280 长边涂鸦 CanvasTexture（`web/vandal.mjs:22,44-48`），`loadPaintingImage` 的 `imageCache` 永久持有 6 个解码 Image（`web/vandal.mjs:669-686`）。按 RGBA + mipmap 粗估六张原纹理 GPU 驻留约 90–130MB（推算，待真机 meminfo/Graphics 核实），与 GDD §16.1–16.2「纹理显存 ≤96MB、KTX2/ASTC 压缩、站点切换释放」的预算口径有差距（`docs/GDD.md:937-963`）；README 路线图已把「墙面大图纹理降采样与共享解码、压缩纹理、自适应分辨率」列为 M4 未完成（`README.md:326-331`）。已有的缓解是灯光预算（常驻 17 盏灯收敛为活动站 2 盏聚光 + 天花 2 点光，非活动站灯 `visible=false`、阴影 map 切换时 dispose，`web/scene.mjs:651-678`）、DPR 上限 1.6（`:180`）、XR 帧缓冲 0.92（`:185`）、同屏仅 1 张 1024 阴影图。
2. **无运行时自适应与内存压力回调**：没有 GDD §16.3 要求的帧时间 EMA 降分辨率/恢复滞后，也没有内置 FPS 计数器；Kotlin 侧无 `onTrimMemory/onLowMemory`（grep 核实）；上下文丢失恢复靠 700ms 后 `location.reload()`（`web/app.mjs:854-860`）。
3. **真机 30 分钟数据完全空白**：`docs/SOAK_CHECKLIST.md` §4 给了 `dumpsys meminfo/gfxinfo/thermalservice` 采样命令与通过标准（PSS 30 分钟增幅建议 <20%、Janky <10%、无 OOM/THROTTLING，`:92-101`），但 §7 签收表未填；本次评审约束不运行 adb。对「连续 30 分钟无崩溃」的赛事硬要求（看板仓准则 7，`CONTESTS_AND_AWARDS.md` 准则 7），目前证据是「逻辑层仿真全绿 + 协议完备」，不是「真机验收通过」。

---

## 二、问题清单（共 17 条）

严重度口径：P1 = 影响核心空间体验或提交/路演证据闭环，建议提交前处理；P2 = 影响手感、一致性或长时舒适，建议本轮修；P3 = 打磨与卫生。标注【已核实】= 本次读码/读图/实跑/git 可证；【待核】= 需真机或运行时确认。

### P1 · 核心空间体验与证据闭环

**1.【已核实事实 + 待核结论】全部空间交互尚无真机验收，目标输入链只有代码与 Node/JVM 证据。** `docs/SOAK_CHECKLIST.md:216-227` 的签收表（日期/设备/OS/commit/PSS/Janky/结论）完全空白；`README.md:219-220` 与 `vibelab.yaml:60` 均写明真机手柄震动与安装验收因任务约束未执行 adb；`docs/SOAK_CHECKLIST.md:206-214` 自陈自动化桩没有 WebGL、真实 WebAudio、PICO 射线与 LRA 链路。本次评审实跑 `npm test` 117/117 通过（Node v26.13.1）、grep 核实 26 个 Kotlin `@Test`，但这些都不能替代头显上的：射线静止悬停是否触发 dwell、扳机是否合成 click、`LocalHandControllerHaptic` 在 OS 6 的实际马达表现、WebView 30 分钟 PSS/Graphics 与 72fps。这是本评审最大的不确定性来源，也是评分停在 11 而非 13 的首要原因。

**2.【已核实】交付形态是单块平面 WebView 面板，未使用任何 PICO 空间多窗口/锚定/MR 能力，与赛事「多窗口是基本要求」红线存在结构性差距。** 宿主仅一个 `MainPlanarWindow` Planar 容器（`app/src/main/AndroidManifest.xml:52-71`；`vibelab.yaml:90-97`），WebView 禁用多窗口（`MemeMuseumWebView.kt:173-179`），全部地图/证书/设置/暂停/奖励/终章都是同一 DOM 内 overlay（`web/index.html:106-306`）；无 `Subwindow`、无 `WindowContainer` 第二表面、无 WorldAnchor/VST MR、无 WebXR 沉浸式会话（入口隐藏，`web/app.mjs:1067-1072`）。看板仓评审准则明确「必须提供 2D 屏幕无法实现或明显逊色的价值，且满足中国区多窗口红线……绝不做把平面手机页塞进单块悬浮框」（`/Users/ln/Developer/Personal/pico-space-pro-kit/docs/CONTESTS_AND_AWARDS.md` 第四节准则 1）。作品在 `vibelab.yaml:71-74` 诚实只声明 `controller_support`，且 GDD/路线图把 WebXR 谜题层列为下一步（`README.md:307-312`），所以这是「里程碑范围取舍」而非隐瞒；但以 uiux_r3 空间交互评审与提审口径，它是最需要在路演叙事中主动管理的预期差。

**3.【已核实代码 / 待核设备】头显手柄的摇杆转向与面部键（地图/证书）在 WebView 宿主中没有接线，GDD §11.2 的手柄映射只兑现了 Menu 暂停。** `LaunchActivity.onKeyDown` 仅处理 `KEYCODE_MENU`/`KEYCODE_BUTTON_START` → `dispatchBackToWeb()`（`LaunchActivity.kt:73-85`）；没有 `onGenericMotionEvent` 摇杆轴、没有 DPAD/面部键到 `__mm*` 接缝；Web 侧 snap turn 只由键盘 `ArrowLeft/Right/KeyA/KeyD` 触发（`web/input.mjs:173-174`；`web/app.mjs:1053-1054`），而 GDD §11.1 规定的屏幕左右边缘 60dp 转向按钮在 `index.html`/`style.css`/`app.mjs` 中不存在（全仓 grep 无 edge-turn 控件，`museum.snapTurn` 唯一调用点是 `routeKey`）。若 PICO 空间 WebView 不把摇杆/DPAD 注入为 DOM 键事件，射线用户只能拖拽环视且 yaw 被钳 ±45°（`web/config.mjs:19`），设置里的 15/30/45° 转向档位（`web/index.html:221-228`）对纯手柄用户不可达。通关不依赖转向（dock/地图/数字键/射线选站完整），故定 P1 而非阻断。

**4.【已核实代码 / 待核运行时】招牌「悬停 600ms dwell」在 WebView 射线链上的触发条件未验证，且缺少运行时降级提示。** 画廊 dwell 依赖无按键的 `pointermove → refreshHover → pick`（`web/input.mjs:78-99`），谜题 marker dwell 依赖 `pointerenter/pointermove`（`web/puzzles/find.mjs:213-225`；`web/puzzles/sequence.mjs:243-254`）。桌面鼠标与无头浏览器路径已测（dwell 状态机单测 + CDP 审计），但 PICO 面板射线若以「触摸/点击」语义为主、不持续派发 hover，则环永不填充；此时点击/触摸/键盘三条确认路径仍完整（`web/input.mjs:112-137`），游戏可通关，只是「凝视/dwell」这一被 README/GDD 反复强调的空间交互卖点在头显上不可见，且应用不会提示用户改用点击。建议在真机探针中记录一次射线静止 1s 内收到的 pointer 事件类型，并在检测到「有射线输入但无 hover」时把 dwell 环文案/引导改为「点击即可」。

### P2 · 效率、一致性与长时舒适

**5.【已核实】空间音频维度为零，且「音乐」音量滑条控制空总线。** 音频图只有 master/sfx/ambience/music 四个 Gain 直连 destination（`web/audio.mjs:133-147`），全仓无 `PannerNode/StereoPanner`，Kotlin 无任何原生音频播放器（grep 核实；`docs/SOAK_CHECKLIST.md:155`）；music 总线随滑条改增益（`web/audio.mjs:195-197`；`web/app.mjs:441`）但没有任何声源接入（14 个采样全是 SFX/环境循环，`web/audio.mjs:9-24`）。GDD §12.2 的背景音乐与按画环境声（`docs/GDD.md:662-675`）、TECH_NOTES 的 per-station HRTF 建议（`docs/TECH_NOTES.md:456-460`）均未落地。对「画廊 + 六站方位」的题材，收集音/钟琴若按站点方位声像化，是成本最低的空间感增量（见 U1）。

**6.【已核实】触觉固定路由右手柄、所有事件同一 profile、修复完成无震动。** `SpatialControllerHapticDriver.kt:33` 对所有脉冲调用 `platformHaptic?.feedback(customType, HandController.Right)`，无手别探测；`HapticCuePolicy.kt:15-29` 把 10–40ms 的事件时长统一映射为 level=42/frequency=180Hz（参数本身符合看板仓 150–180Hz 清脆确认推荐，`/Users/ln/Developer/Personal/pico-space-pro-kit/docs/CONTROLLERS_AND_TRACKERS.md:252-258`），但错答（10ms）、收集（15ms）、吸附（20ms）只有时长差异、无质感区分；`handleViewComplete/commitRestored` 与终章不调用 `haptic`（`web/app.mjs:884-911`）。左手柄/左撇子用户的全部触觉落在右手；桥层有总开关与 100ms 钳制、系统 Vibrator 兜底（`web/app.mjs:70-78`；`MemeMuseumHostBridge.kt:57-61`），故障安全。同系列 FocusSpace 评审已记录 PICO SDK 支持 `HandController.Left/Right/Unknown` 与按触发手路由的先例（`docs/reviews/uiux_r3/focusspace-xr-interaction.md` 问题 7 与 U3）。

**7.【已核实几何推算 / 待核真机】1280×720 面板下 1 号站竖幅找黄团画布约 250–290px 宽，60px 最小热区外扩后相邻标记命中盒相交。** 按 CSS 1280×720 推算舞台区：`.puzzle-stage{inset:84px 0 94px}`（`web/style.css:750`）→ 卡内表面高约 388px；`fitCanvasToSurface` 留 12px 边（`web/puzzles/view-util.mjs:101-119`），1 号站画框比 `art 1.02×1.52`（`web/catalog.mjs:31`）→ 画布约 252×376px。该站两个小目标中心 UV `(0.16,0.60)` 与 `(0.30,0.69)`（`web/catalog.mjs:37-38`）屏上中心距约 49px，而 `.find-marker{min-width:60px;min-height:60px}`（`web/style.css:860-863`）把原本约 42px 的椭圆热区对称扩到 60px，两个命中盒相交约 11px。重叠带内射线/鼠标的 hover 目标由 DOM 序靠后的标记赢得，而 dwell 切换目标会清零进度（`web/dwell.mjs:17-23`），可能造成 dwell 填充被打断或误抓。已有的「1280×720 CDP 审计全部可见控件 getBoundingClientRect ≥60px、无横向溢出」（`vibelab.yaml:60`）验证的是最小尺寸契约，不检查标记间距/相交；`docs/media/` 截图为 1600×1000/1080×1350，而 `store/detail-*.jpg` 像素虽为 2560×1440，`store/README.md:103-106` 明确其为 1280×720 CSS 像素、`deviceScaleFactor: 2` 的 CDP 原始捕获——`store/detail-3.jpg`（1 号站找黄团）中两个小目标中心按 UV 与画框换算相距约 49px，与本推算一致，60px 最小盒确实相交；但该帧是桌面 CDP@2x 渲染、非头显 WebView 同密度帧，真机密度与射线链下的表现仍标「待核」。建议加 marker rect 相交测试并在窄高度下把标记热区改为「视觉椭圆 + 不小于 48px」或允许热区重叠时取最近目标。

**8.【已核实】全分辨率纹理常驻、无压缩/降采样/自适应分辨率/内存压力回调，长时 GPU 内存风险只有仿真证据。** 六张原画长边 2048 级（`sips` 实测：蒙娜丽莎 1374×2048、星月夜 2010×1592、呐喊 1620×2048 等），场景每站常驻 `originalTex` 全分辨率纹理（`web/scene.mjs:484-516`）+ 1280 长边涂鸦 CanvasTexture（`web/vandal.mjs:22`）+ `imageCache` 六个完整 Image 不释放（`web/vandal.mjs:669-686`）；粗估六张原纹理 RGBA+mipmap 驻留约 90–130MB（推算待核），高于 GDD §16.1/§16.2 的 96MB 压缩纹理预算（`docs/GDD.md:937,946-958`），而 KTX2/ASTC、按站按需加载/dispose、自适应降分辨率均在 README 路线图 M4 未完成项（`README.md:326-331`）。Kotlin 无 `onTrimMemory`（grep 核实）；真机 meminfo/Graphics 30 分钟采样未执行（`docs/SOAK_CHECKLIST.md:99,216-227`）。逻辑层泄漏防护（定时器袋/集合封顶/节点断开/executor shutdown/WebView destroy）是同批作品中最完整的，故本条聚焦 GPU/进程内存这一未闭环面。

**9.【已核实】WebGL 失败或上下文丢失后的用户兜底偏弱。** 场景构造抛错时仅 `toast(t('error.loadAsset'))` 并设 `body[data-renderer=dom]`（`web/app.mjs:845-866`），但 `web/style.css` 中没有任何 `[data-renderer="dom"]` 专用降级样式或持久提示（grep 无命中），toast 默认 2.6s 消失（`web/app.mjs:98-104`）；`webglcontextrestored` 后固定 700ms `location.reload()`（`web/app.mjs:855-860`），若恢复事件不触发则停在无渲染画布且无手动重试。缓解因素：dock/数字键/地图仍可进入 DOM 谜题（`chooseStation` 对 `museum?.` 全可选链，`web/app.mjs:631-636`），核心闭环不依赖 WebGL；`webglcontextlost` 已 `preventDefault()` 允许恢复（`web/scene.mjs:776-777`），帧循环 try/catch 保活。

**10.【已核实】键盘路由三处边界不一致：谜题内方向键冒泡误转相机、长按转向无连发节流、模态无焦点陷阱。** ① 碎片拼图只有「拾起后」的箭头/Esc 被 piece 拦截（`web/puzzles/tiles.mjs:249-257`）；未拾起时 Tab 聚焦碎片（`role=button tabindex=0`，`tiles.mjs:229-234`）按 ←/→，事件冒泡到 window 全局处理器仍执行 `snapTurn`（`web/input.mjs:173-174` → `web/app.mjs:1053-1054`），修复台打开时背景画廊相机被转动；找/序列 marker 聚焦时同理。② 全局 keydown 不过滤 `e.repeat`（`web/input.mjs:148-181`），按住方向键连续 snap，与 GDD §11.2「两次拨动间隔 ≥180ms 防连发」（`docs/GDD.md:618`）不符；Kotlin 菜单键反而过滤了 repeatCount（`LaunchActivity.kt:77-80`）。③ 五个模态有 `aria-modal="true"` 但无焦点陷阱（全仓无 Tab 循环实现），`openModal` 只聚焦首个按钮（`web/app.mjs:351`），Tab 可走到遮罩后的 HUD/dock；`chooseStation` 有 activeModal 守卫（`web/app.mjs:619`），但 HUD 的地图/证书/设置按钮在模态打开时仍可被键盘激活并切换模态。另：首 60 秒引导播放期间闲置计时不被引导节拍重置（`web/app.mjs:724-729`），新玩家长时间观看引导可能触发计星的闲置提示（GDD §6 规定闲置提示计星，`docs/GDD.md:369-372`，实现忠实于设计，但与「教学引导不计分」的边界建议真机走查）。

### P3 · 打磨与卫生

**11.【已核实】GDD 承诺的若干设置/输入项在交付版无入口或无实现，文档与代码存在可核对的缺口。** 眼高校准 1.2–1.7m（`docs/GDD.md:561,1027`）——设置面板无此项，相机眼高固定 1.5m（`web/config.mjs:14-17`；`web/catalog.mjs:184-191`）；「平滑平移」开关（`docs/GDD.md:572,918`）——`smoothLocomotion` 仅存在于默认值与 state clamp（`web/config.mjs:102`；`web/state.mjs`），设置 UI 无控件、scene 无 locomotion；GDD §16.3 的内置 FPS 计数器与自适应分辨率未实现（见问题 8）；GDD §12.2 音乐/按画环境声未实现（见问题 5）。建议在商店描述/路演口径中把这些明确归入后续里程碑，或在设置里移除/禁用对应空字段，避免评审对照 GDD §18 验收清单逐项打勾时产生「承诺未交付」印象。

**12.【已核实】标题画面操作提示是纯桌面鼠标语言，未覆盖头显/手柄。** `#title-keyboard` 文案由 i18n `hint.keyboard` 注入（`web/index.html:145`；`web/app.mjs:186`），详情帧可见为「鼠标移动=注视 · 单击=捏合 · 拖拽=环视 · 1–6 选站 · H 提示 · Esc 菜单」（`store/detail-1.jpg`），而同屏 kicker 是「PICO SPACE PRO · 坐姿空间解谜」（`web/index.html:127`）。头显评审首次进入时看不到「射线指向 / 扳机确认 / Menu 暂停」的应用内说明（手柄操作只写在 `README.md:186-190` 与 SOAK 协议里）。低成本修法：检测到 `globalThis.MemeMuseumHost` 时把标题提示行切换为手柄三键文案（桥特性检测已有现成模式 `web/host.mjs:28-33`）。

**13.【已核实代码与 1280×720 CDP 帧 / 真机待核】奖励证书侧卡与舞台页眉在 720p 下的遮挡风险已被现有「开卡右缩舞台」布局大部分化解，仅剩矮视口垂直余量与真机密度待核。** `.reward-panel` 为 `position:fixed; top:50%; right:clamp(12px,2vw,28px); width:min(384px,100vw-32px); max-height:min(92dvh,880px)`（`web/style.css:1173-1181`），z-index 60 高于舞台 z-index 15（`web/style.css:750`）。按 720p 估算证书卡高约 520–580px、垂直居中后顶边约 y=70–100（与 `store/detail-6.jpg` 实测一致）；但打开奖励卡时 `body.reward-open .puzzle-stage` 已有 `padding-right:clamp(408px,30vw,448px)` 的右缩规则（基线 `web/style.css:1186`），舞台卡与页眉右侧的计数/提示/关闭按钮整体左移：按 1280 CSS px 换算，页眉最右的关闭按钮右缘约 x≈850，而证书卡左缘约 x≈870，水平不相交。`store/detail-6.jpg` 本身就是 1280×720 CSS @DSF2 的证书帧（`store/README.md:103-106`），画面中舞台页眉控件与证书卡无遮挡；`docs/media/certificate-p1.png` 为 1600×1000 帧亦无遮挡（原表述称 2560×1440 帧「因为视口更高」系误读其 CSS 视口——2560×1440 是 DSF2 像素）。奖励卡自带关闭 X 与「继续欣赏」（两者都 `hide()+onStay()` → 重载 RestoredView，`web/reward.mjs:57,60`；`web/app.mjs:966`），不会卡死流程；残余风险是更矮视口（如 `@media (max-height:800px)`）下证书卡垂直方向与舞台页眉/底栏的余量，以及真机 WebView 密度差异，仍需按第四节补 1280×720 精确帧或真机复核；可在矮高度媒体查询把奖励卡改为底部抽屉作为加固（开卡右缩机制已存在）。

**14.【已核实】评审基线与公开仓库存在版本差，计数文本有历史漂移。** 本地 HEAD `e87deb4` 比 GitHub `main`（`37cbcab`，`git ls-remote` 实测）多一个浸泡提交；公开仓 URL 本次 curl 返回 200。`vibelab.yaml:58` 的历史 review_notes 仍写「Web 109、Kotlin 24、Python 66」，而当前基线是 Web 117（本次实跑）、Kotlin 26（grep 计数）、Python 66（README 口径）；README 的 117/26 与现状一致。提交推送与表单填写时建议同步 `vibelab.yaml` 自由文本与 commit SHA（`vibelab.yaml:12-15,66` 自己也提示提交前核对）。

**15.【已核实】移动端窄屏 HUD 命中尺寸低于项目自定 60px 红线。** `@media (max-width:640px)` 把 HUD 图标按钮缩到 50×50px、`@media (max-width:380px)` 进一步到 46×46px（`web/style.css:661-664,689`），而设计令牌 `--hit:60px`（`web/style.css:47,201`）与 GDD §18.3「所有可交互元素命中区 ≥60dp」（`docs/GDD.md:1018`）是项目自己的口径；640px 断点下 dock 按钮 min-height 58px（`style.css:672`）。目标设备 1280×720 面板走 >900px 桌面布局不受影响，且 README 称 390px 宽度做过无头实测（`README.md:85`），但手机浏览器路径的主 HUD 热区确实低于自家契约；若参赛评审用手机浏览器试玩会遇到。

**16.【已核实】隐私与合规闭环完整，但提交表单所需主体信息仍为占位。** 应用全程离线、无 INTERNET 权限、仅 VIBRATE 普通权限、`allowBackup=false`（`app/src/main/AndroidManifest.xml:8,20`；`README.md:222-232`）；中英双语隐私政策在仓内 `PRIVACY.md` 且应用内「素材与许可 → 隐私政策」可达（`web/index.html:294-306`；`web/app.mjs:820-822`）；`PRIVACY.md:21,32` 明确联系方式仅 GitHub Issues、提交邮箱由创作者本人提供。商店/报名表中的发行主体、联系邮箱、隐私政策网址仍需用户填写：{{发行主体}}、{{联系邮箱}}、{{隐私政策网址}}（仓内隐私政策可作为应用内文本与仓库 URL 依据）。

**17.【已核实】少量死代码/未用接线可在提交前清理或启用。** `MemeAudio.uiHover()` 无调用方（`web/audio.mjs:287`，与「零悬停音」红线一致，可保留为 API 或删除）；`SETTINGS_DEFAULTS.smoothLocomotion` 无 UI/消费方（见问题 11）；`scene.mjs` 的 WebXR controller/beam/`enter()` 代码在当前宿主与浏览器入口下不可达（入口隐藏），但它是路线图 U/XR 层的预置资产且有注释说明，建议保留并在代码注释中标注「当前里程碑无入口、未在设备验证」，避免静态审查或评委误判为已交付 XR 能力。

---

## 三、5 个低成本空间升级点（按性价比排序，均给出代码锚点与仓库依据）

**U1. 给音效加「站点方位声像」，并让已建好的 music 总线真正出声（补空间音频维度，纯 Web、零 SDK 风险）。**
做法：在 `MemeAudio` 的 sfx 出口增加可选 `pan` 参数——`playSample/chirp/blip` 内部在声源与 `buses.sfx` 之间插入一个 `ctx.createStereoPanner()`（无该 API 的桩环境直接直连，与现有 AudioContext 注入测试模式兼容），`pan` 由 app 层计算：画廊态用 `hoveredStation`、修复台态用 `currentStation` 的 `angleDeg`（`web/catalog.mjs:13-169`）与场景当前 yaw（在 `scene.mjs` 返回对象上暴露 `getYaw()`，或在 `setHover/goToStation` 时把相对方位推给 audio），取 `clamp(sin(angleRel), -1, 1)`；这样 1 号站（-60°）的收集铃偏右/左、3 号站（+60°）反向，玩家在画廊转头时声音方位随相机变化。环境循环保持居中走 ambience 总线。顺手用一个极轻的五声 pad 合成循环（或新增一个 CC0 音乐 ogg 并登记 `web/art/CREDITS.json`）接入已存在但空置的 `buses.music`，让设置里的「音乐」滑条立即生效（修问题 5）。测试：在 `test/audio.test.mjs` 的假 AudioContext 上断言每次点位音经过 StereoPanner 且 pan 值随站点变化、节点 onended 断开。
依据：音频图插入点已在 `web/audio.mjs:133-147,241-280`；方位数据与相机几何已在 `web/catalog.mjs:178-191`、`web/scene.mjs:680-690`；`docs/TECH_NOTES.md:456-460` 本就建议 per-station Panner；`/Users/ln/Developer/Personal/pico-space-pro-kit/docs/SPATIAL_GAME_STUDIES.md:23` 以 Web Audio PannerNode 为画廊类体验的标准低成本路径并附 W3C 规范链接。工作量约 0.5–1 天，不需要真机即可单测，方位听感留待 SOAK 耳验。

**U2. 补屏幕左右边缘 snap-turn 大按钮 + 宿主摇杆/DPAD 接缝 + 转向节流（打通纯手柄/射线用户的转向闭环，修问题 3/10②）。**
做法：① 在 `web/index.html` 的 `#btn-center` 旁加两个 `button.edge-turn`（左/右，固定屏幕左右缘垂直居中、64–72px 圆形玻璃按钮、`aria-label` 带角度），仅画廊态（`currentStation<0 && started && !activeModal`）显示，接线调用现有 `museum.snapTurn(±1, state.settings.snapTurnDeg)`（`web/scene.mjs:687-690`）并配 `audio.uiTick()` 与 `haptic(10)`；CSS 用 `@media (pointer: coarse)` 常显、桌面端也可显示为可见控件（GDD §11.1 本就要求边缘按钮，`docs/GDD.md:597`）。② 在 `web/input.mjs` 的 keydown 中对转向动作加 180ms 节流并过滤 `e.repeat`（与 GDD §11.2 的防连发一致），同时让谜题视图聚焦期间（`document.querySelector('.puzzle-stage:not([hidden])')` 且非画廊态）全局方向键不触发相机转向——更干净的做法是 `routeKey` 在 `currentStation>=0` 时忽略 turn 动作（拼图键盘光标自己处理箭头）。③ Kotlin 侧在 `LaunchActivity.onKeyDown` 增加 `KEYCODE_DPAD_LEFT/RIGHT`（及 `onGenericMotionEvent` 读取摇杆 `AXIS_X` 越过死区后的边沿）→ `evaluateJavascript("window.__mmTurn(-1|1)")`，web 暴露 `globalThis.__mmTurn` 复用同一节流路由；沿用现有 250ms 合并与空视图保护模式。
依据：`museum.snapTurn` 与设置档位已存在（`web/config.mjs:108`；`web/app.mjs:455-456`）；按键→JS 接缝模式见 `LaunchActivity.kt:146-162`；看板仓输入降级矩阵要求手柄/键鼠等价（`/Users/ln/Developer/Personal/pico-space-pro-kit/docs/CONTROLLERS_AND_TRACKERS.md:292-318`）；同系列评审已把「GDD 承诺但缺失的边缘转向」列为可低成本补齐项。工作量约半天，Web 侧可加 dom-smoke 断言按钮存在与点击调用 snapTurn。

**U3. 触觉按触发手路由 + 事件差异化 profile + 通关脉冲（修问题 6，提升修复手感的空间方位感）。**
做法：① 把 `SpatialControllerHapticDriver.vibrate` 的固定 `HandController.Right`（`SpatialControllerHapticDriver.kt:33`）改为接收手别：桥 `vibrate(ms, hand?)` 增加可选 hand 参数并在 `BridgePolicy` 做 `left/right/unknown` 白名单（保持 0–100ms 钳制与四方法契约兼容——`@JavascriptInterface` 可加重载或第二参数，web `hostVibrate(host, ms, hand)` 透传，旧调用不传时用 `Unknown`）；Kotlin 驱动对 `Unknown` 调用 SDK 的 `HandController.Unknown` 由系统路由到当前活跃控制器（同机姊妹仓 API 笔记记录该枚举存在，见 `/Users/ln/Developer/Personal/wordspace-xr/docs/dev/SPATIAL_API_NOTES.md` §8.1，FocusSpace 评审 U3 已引用）。② `HapticCuePolicy` 增加 cue 类型映射：确认/吸附维持 42/180Hz/12–25ms 清脆档；错答改为约 28 级/120Hz/35ms 的低沉短脉冲（与 `audio.oops` 柔和下行一致）；通关改为 55 级/160Hz 的 40ms 双脉冲（间隔 90ms，可在驱动层或 web 两次调用）。③ web `haptic(ms, kind)` 透传 kind，在 `find.mjs:175`（收集 confirm）、`sequence.mjs:207/220`（正确/错误）、`tiles.mjs:426,531`（吸附）、`app.mjs:1032`（引导首抓）传对应 kind，并在 `commitRestored`（`web/app.mjs:895-911`）增加一次 complete 脉冲；设置里的震动总开关与桥故障兜底不变。
依据：全部触觉策略集中在纯 Kotlin `HapticCuePolicy` 且有 `HapticCuePolicyTest` 锁定边界，扩展为 `toCue(ms, kind)` 可同步加 JVM 用例；频段表来自看板仓硬件规范（`CONTROLLERS_AND_TRACKERS.md:252-258`）；四条红线（零悬停震、仅状态跃迁、有开关、不抢音频焦点）本作品已满足，本次只是把「单一右手单 profile」补成「按手 + 按事件」。工作量约半天 + 真机马达验收（列入 SOAK）。

**U4. 把「收藏馆（地图 + 证书墙）」拆成第二个 PICO 空间窗口，与主修复台同屏（兑现代码里已留的 second spatial window 种子，补多窗口维度）。**
做法（低成本路径，复用全部现有 Web 核心）：① Kotlin 侧在 Spatial 图中增加第二个 `WindowContainer`（id 如 `CollectionWindow`，建议 900×760 dp、Planar、`enableMaterialBackground` 同主窗），用 PICO Spatial 的 `LocalSpatialNavigator.current.openWindowContainer(id, tag, Bundle())` 按需打开（同机 FocusSpace 的 W2 统计窗已是可编译先例：独立 container + 同一 StateFlow 模式，见 `docs/reviews/uiux_r3/focusspace-xr-interaction.md:27-30` 与其 `Main.kt:62-104`）；② 新窗口内放第二个 `MemeMuseumWebView`，加载同一 AssetLoader 源并带深链 `index.html?panel=certs`（地图用 `?panel=map`）；③ `app.mjs` 启动时解析 `panel` 参数：若是 certs/map，`startGame()` 后直接 `openCollection(tab)` 并进入「只读收藏模式」（隐藏 HUD/dock/舞台，证书卡与地图点选仍可查看；点站点时通过现有桥或窗口导航把主窗带到该站——v1 可先不做跨窗联动，只做同进程 SharedPreferences 共享存档，主窗返回时 `pageshow`/`meme-foreground` 重新 `loadGame`）；④ 主窗 HUD 的「证书/地图」按钮在宿主内改为调用一个新桥方法 `openCollectionWindow(tab)`（桥仍保持最小面，或复用 `openXR` 同款可选 seam 检测），浏览器路径保留 DOM 模态。
依据：`web/index.html:253` 与 `web/reward.mjs:3-5` 已明确把收藏馆/奖励卡标记为未来/第二空间窗口；Manifest container meta 与 `vibelab.yaml:90-97` 的 containers 列表是现成扩展点；`MemeMuseumWebView.kt` 的 AssetLoader/桥/生命周期封装可直接复用；赛事 rubric 准则 1 的多窗口红线（`CONTESTS_AND_AWARDS.md` 第四节）。成本约 1–2 天（Kotlin 窗口 + web 深链 + 跨窗存档刷新），无新美术、无 XR 风险；若本轮时间不足，至少先做 U1–U3，把 U4 列入提交后首个迭代并在路演中以「单面板完整闭环 + 路线图多窗」叙事。

**U5. 纹理降采样/共享解码 + 自适应分辨率 + 内存压力兜底 + 720p 布局断言（把长时风险从「协议待核」变成代码可证）。**
做法：① 纹理降采样：面板内画作实际显示尺寸最大约 700 CSS px、DPR 上限 1.6 → 运行时纹理长边 1536 已足够；在 `web/scene.mjs` 中把 `texLoader.load(p.image)` 的 `originalTex` 改为复用 `loadPaintingImage(p)` 已缓存的解码 Image，经 `createImageBitmap(img, { resizeWidth: 1536 })`（不支持时回退原 Image）构造 `T.Texture`，与 vandal 1280 画布共享同一次解码；或用现有 `tools/process_paintings.py` 管线在构建期产出 1536 版本并在 `catalog.mjs` 增加 `imageMid` 字段。预计六张原纹理 GPU 驻留下降约 50–60%。② 自适应分辨率：帧循环里维护 EMA 帧时间（已有 `dt`），连续约 5s 平均 >18ms 时 `renderer.setPixelRatio(max(1.0, current-0.15))`，连续 10s <12ms 且温度正常再以滞后恢复（仿 `docs/GDD.md:965`），并在 `globalThis.MemeMuseum.qa` 暴露 `fps/pixelRatio` 供 CDP/ soak 读取。③ 内存压力：`LaunchActivity`/`SpatialApplication` 重写 `onTrimMemory`，在 `RUNNING_LOW/UI_HIDDEN` 时 `evaluateJavascript("window.dispatchEvent(new Event('meme-trim'))")`，`lifecycle.mjs` 监听后 `persist()` 并让 scene 释放非活动站阴影 map（已有逻辑）。④ 把 `vibelab.yaml:60` 提到的 1280×720 CDP 审计沉淀为仓库内脚本/测试：断言所有可见控件 `getBoundingClientRect()` ≥60px、无横向溢出，并新增本报告问题 7 的 marker 命中盒相交检测与问题 13 的奖励卡/舞台页眉遮挡检测；这也兑现 README 路线图「把 Chrome CDP 冒烟脚本沉淀为仓库内 DOM 冒烟测试」（`README.md:333-334`）。
依据：`web/scene.mjs:180-185,651-678,840-926`；`web/vandal.mjs:22,669-686`；`docs/GDD.md:930-965` 硬预算与工程措施；`docs/SOAK_CHECKLIST.md:92-101,148-161` 风险对照；CI 已跑 `npm test` 与 Gradle 测试（`.github/workflows/ci.yml`），新增断言可直接进 CI。

---

## 四、提交/路演前建议的最小验证闭环（只读评审无法替代）

1. **真机输入探针（最高优先，对应问题 1/4）**：按 `docs/SOAK_CHECKLIST.md` §2 的 0–5 分钟脚本，在 PICO Space Pro 上用手柄射线完成：标题→开始→1 号站；静止瞄准画廊画框 1.5s 观察 40px dwell 环是否填满；在找黄团 marker 上静止 1s 观察 marker 内环；扳机点击各一次；Menu 键开暂停、B/返回关暂停；记录射线静止时 WebView 收到的 pointer 事件类型（debug 构建可临时开 `WebView.setWebContentsDebuggingEnabled(true)` 用 chrome://inspect 看 console/事件，验收后关闭）。
2. **手柄映射与触觉验收（对应问题 3/6、U2/U3）**：验证摇杆左右是否产生 DOM 方向键（若否，合入 U2 的 Kotlin DPAD/AXIS 接缝）；分别用左/右手柄触发吸附与错答，确认马达路由与差异化 profile；在设置中关闭震动确认静默。
3. **30–40 分钟浸泡与内存采样（对应问题 8）**：执行 `docs/SOAK_CHECKLIST.md` §4 的 `dumpsys meminfo`（每 5 分钟 TOTAL PSS/Graphics）、`gfxinfo` Janky、`thermalservice`，填 §7 签收表；重点观察换站 12 次以上后 Graphics/Native 是否单调爬升、dwell/定时器是否残留。
4. **1280×720 精确布局复核（对应问题 7/13/15）**：用 CDP 以 1280×720（DPR 按真机 WebView 实际密度）截「1 号找黄团进行中」「证书卡弹出」「3×3 拼图」「设置-特大字号」四帧，跑 marker 相交/遮挡断言；手机 390px 宽度复核 HUD 50px 热区是否可接受（或把移动端图标按钮恢复到 60px 视觉外扩）。
5. **提交物料核对**：同步 `vibelab.yaml` 测试计数与完整 commit SHA（推送 `e87deb4` 后更新 `repo` commit）；商店表单的发行主体、联系邮箱、隐私政策网址使用用户本人信息：{{发行主体}}、{{联系邮箱}}、{{隐私政策网址}}；按 `docs/GDD.md:1047-1052` 对《呐喊》等 PD 图像在发行地区做一次法律复核留痕。

## 五、主要证据来源

- 被评仓库根：`/Users/ln/Developer/Personal/meme-museum-xr`（HEAD `e87deb4`，工作树干净；公开仓 <https://github.com/Boulea7/meme-museum-xr>，2026-12-04 curl 200，远端 main 为 `37cbcab`）。
- 设计与协议：`README.md`、`docs/GDD.md`（§5–§12、§15–§18）、`docs/TECH_NOTES.md`（§3 输入、§5 音频、§10 PICO WebView 坑）、`docs/SOAK_CHECKLIST.md`（风险对照表与签收表）、`PRIVACY.md`、`vibelab.yaml`、`store/README.md`。
- Web 源码：`web/app.mjs`、`web/scene.mjs`、`web/input.mjs`、`web/dwell.mjs`、`web/audio.mjs`、`web/host.mjs`、`web/lifecycle.mjs`、`web/config.mjs`、`web/catalog.mjs`、`web/state.mjs`、`web/vandal.mjs`、`web/puzzle-stage.mjs`、`web/reward.mjs`、`web/puzzles/{find,sequence,tiles,view-util}.mjs`、`web/index.html`、`web/style.css`；素材实测 `web/art/paintings/*.jpg`（`sips` 像素与 `du` 体积）。
- Android 宿主：`app/src/main/AndroidManifest.xml`、`app/src/main/kotlin/io/github/boulea7/mememuseum/` 下 `MemeMuseumApp.kt`、`platform/LaunchActivity.kt`、`platform/SpatialApplication.kt`、`web/MemeMuseumWebView.kt`、`web/HostDownloadListener.kt`、`web/DownloadExecutor.kt`、`bridge/MemeMuseumHostBridge.kt`、`bridge/BridgePolicy.kt`、`bridge/HapticCuePolicy.kt`、`bridge/SpatialControllerHapticDriver.kt`；测试计数经 `grep '@Test'` = 26。
- 本次实跑：`cd /Users/ln/Developer/Personal/meme-museum-xr && npm test` → `tests 117 / pass 117 / fail 0`（Node v26.13.1，2026-12-04）。
- 截图：`docs/media/{core-desktop,puzzle-find-in-progress,collection-certs,certificate-p1,vandalised-mona-lisa,finale-share,share-card-full}.png`（1600×1000 / 1080×1350）、`store/detail-1..7.jpg` 与 `store/poster-2560x1440.jpg`（2560×1440），均为桌面/CDP 渲染帧，非真机帧。
- 看板仓平台依据：`/Users/ln/Developer/Personal/pico-space-pro-kit/docs/CONTESTS_AND_AWARDS.md`（10 条 rubric，多窗口红线与交互 15 分口径）、`CONTROLLERS_AND_TRACKERS.md`（触觉频段表、输入降级矩阵、触觉四红线）、`PITFALLS_AND_HARDWARE_BUGS.md` §3.6（SpatialVisibleWebView 0 FPS 坑）、`SPATIAL_DEV_ROUTES.md`（三 Chromium 栈与 WebView 无完整 WebXR）、`SPATIAL_GAME_STUDIES.md`（Web Audio PannerNode 空间音频路径）。
- 同系列评审格式与 API 佐证：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/reviews/uiux_r3/focusspace-xr-interaction.md`、`wordspace-xr-interaction.md`；PICO Spatial API 手别枚举佐证 `/Users/ln/Developer/Personal/wordspace-xr/docs/dev/SPATIAL_API_NOTES.md`（未在本次重新通读，仅经同系列评审转引，标「待核」）。

*本评审为只读静态评审 + Web 单测实跑，未运行 adb、未启动头显、未修改被评仓库任何文件；所有设备相关结论以「待核」标注，需按第四节闭环验证。*
