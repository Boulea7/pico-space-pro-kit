# 抽象名画馆 Meme Museum: Blob Restorer · 首次使用与文案评审（uiux_r3）

- 评审日期：2026-12-04
- 评审对象：`/Users/ln/Developer/Personal/meme-museum-xr`（v0.1.0；Web 核心为原生 ES Modules + vendored three.js r174，zh-CN 默认、en-US 全量；Android Spatial 宿主包名 `io.github.boulea7.mememuseum`，默认面板 1280×720 dp，见 `README.md:149-154`）
- 任务范围：首次使用全链路（标题 → 环形画廊 → 首幅《蒙娜丽莎》的 GDD §3.2「首 60 秒」脚本引导 → 三类关卡引导 → 修复演出/证书 → 六画终章与分享卡）；教程结构、关卡引导、结局分享、文案幽默感与中英自然度；产出总体评分（满分 10）、最多 20 条问题、重写后的引导文案（中英）。
- 证据来源（均为本机文件或本机复测，未访问外部服务）：`README.md`；`docs/GDD.md`（§3.2 脚本节拍 `:73-87`、§14 字符串表 `:800-905`、§15 无障碍 `:909-922`、§18 验收清单 `:1003`）；`web/i18n.mjs`（实测中英各 233 键、`keyParity()` 无缺失）；`web/guide.mjs`、`web/app.mjs`、`web/index.html`、`web/style.css`、`web/puzzle-stage.mjs`、`web/reward.mjs`、`web/share-card.mjs`、`web/state.mjs`、`web/input.mjs`、`web/config.mjs`、`web/puzzles/find.mjs`；`store/README.md`、`vibelab.yaml`；截图 `docs/media/` 7 张与 `store/detail-1..7.jpg`（详情图均 2560×1440）；测试 `test/guide.test.mjs`、`test/dom-smoke.test.mjs`、`test/i18n.test.mjs`。本次评审实跑 `npm test`：**tests 117 / pass 117 / fail 0**（Node v26.13.1，2026-12-04），与 `README.md:118` 口径一致。
- 补充复测：用本机 Google Chrome 158 经 CDP 驱动临时静态服务（产物在 `/tmp/mm-qa/`，临时服务与浏览器进程已关闭），在 1280×720 下加载 `?lang=zh/en` 并真实点击「开始修复 → 1 号站」，取得水合后的英文标题/画廊/引导帧与标题卡几何测量。headless 加 `--disable-gpu` 时 three.js 场景构造抛错（仅弹 `error.loadAsset` toast，DOM/文案/引导链路正常），3D 画廊像素以仓库自带 CDP 截图 `store/detail-7.jpg` 等为准。
- 证据边界：只读评审；未运行 adb、未安装 APK、未做真机/头显验证。真机手柄射线/扳机、凝视 dwell 在 PICO WebView 内是否映射为 pointer hover、手柄马达与 30 分钟浸泡，仍是仓库自列待验收项（`README.md:219-220,322-325`；`docs/SOAK_CHECKLIST.md:10-13,41-51`；`docs/GDD.md:1003` 验收框未勾选）。像素级遮挡结论凡来自截图或 headless 几何推算，均在文中标注。

## 总体评分：7.8 / 10

一句话结论：这是一套**审美与文案水准明显高于平均参赛作品的首用设计**——没有模态教学弹窗，而是把 GDD §3.2 的「只教一个动词」落成了事件驱动、可单测、可重播的场景引导导演（`web/guide.mjs`，7 个引导测试 + DOM 冒烟全链路），黄团台词有稳定的恶作剧者人格，中文幽默自然、几乎无 AI 腔，中英 233 键对齐并有测试守卫，117 个 Web 测试全绿。扣分集中在五处确定性与完成度缺口：① 旗舰引导节拍里，引导指针的青色箭头与顶部操作提示行在同一中轴上重叠（官方 `store/detail-3.jpg` 与本次英文 CDP 复测帧均可复现）；② 标题页唯一的操作说明是桌面鼠标/键盘串，无条件展示给 PICO 面板手柄与触屏用户，而目标设备的真实输入模态尚未验收；③ 谜题提示把 dwell 时长硬编码为「0.6 秒」，与四档可调设置脱节；④ 约 14 个双语键是无引用死文案，其中包括 GDD 承诺的「校准坐姿眼高」控件、画廊传送环标签和三句黄团台词字幕；⑤ 结局分享卡好看但没有任何回流入口/邀请动作，且官方截图里证书「修复用时 1 秒」与商店图序错配会削弱可信度。修完 P1 四项并补引导帧视觉回归，预计可达 8.7/10。

| 评审维度 | 评分 | 主要依据 |
| --- | --- | --- |
| 到第一次有效收集的路径确定性 | 8/10 | 标题主 CTA 64px 高（`style.css:402`）；开始即自动进画廊引导，焦点环+指针锁定底部 1 号站按钮（`app.mjs:1004`）；进站后 620ms 强环锁首个大黄团（`guide.mjs:396`）；默认路径约 4 个动作 |
| 引导结构与「点哪里」确定性 | 7/10 | 三节拍状态机完整、第二目标跟随、首次捕获欢呼、设置可重播；但指针箭头与提示行重叠（问题 1）、引导完成语义错位（问题 4）、无引导截图回归（问题 18） |
| 关卡引导（P2–P6） | 8/10 | 每类谜题有一行做法提示且首次成功后淡出（`puzzle-stage.mjs:114-116`）；序列有 1–5 序号徽章与呼吸目标（`store/detail-4.jpg`）；拼图托盘自带说明；20s 闲置给具体画内提示（`app.mjs:706-709`）；错误不扣星不锁死 |
| 结局与分享文案/动作 | 6.5/10 | 修复演出→证书→图鉴→终章→1080×1350 分享卡闭环完整，分享卡设计成熟（`share-card.mjs`）；但只有「保存图片」、无分享动作与回流入口（问题 7），营销截图用时失真（问题 9） |
| 中英文案幽默感与自然度 | 9/10 | 黄团六幅成功台词与提示文案有梗、有人格、口语化（`i18n.mjs:117-134,123-134`）；英文整体地道；个别直译/语气与死键见第五节 |
| 无障碍与质量守卫 | 8.5/10 | 60px 热区契约测试、字号三档 `--text-scale`、dwell 四档、字幕默认开、减动效/高对比、键盘-only 通关协议、aria 标签齐备；117 测试全绿；真机层待核 |

## 一、打开应用到第一次有效收集：步数还原

全新存档默认 `zh-CN`（`i18n.mjs:6,502-512`，系统语言不改变首启默认，有测试守卫）；字幕默认开、dwell 默认 600ms（`web/config.mjs:50-55` DWELL 默认 600ms 与四档、`web/config.mjs:91-105` SETTINGS_DEFAULTS 中 `subtitles: true`；`web/state.mjs:35-65` 建默认档）。目标面板 1280×720 dp（`README.md:152-154`），仓库自带详情截图正是 1280×720 CSS × DSF2 的 2560×1440（`store/README.md:103-109`）。

| 步 | 用户经历（最短主路径） | 界面/代码事实 | 来源 |
| --- | --- | --- | --- |
| 0 | 从 PICO 桌面启动「抽象名画馆 · 黄团修复师」 | Android 宿主为 Spatial Compose `DefaultWindowContainer` 内全屏 WebView，经 `WebViewAssetLoader` 离线加载同一份 `web/`；无启动加载门，首屏即标题卡；three.js 画廊在后台初始化 | `README.md:142-159`；`web/index.html:106-147` |
| 1 | 标题画面：黄团 SVG 呼吸动画、kicker「PICO SPACE PRO · 坐姿空间解谜」、大标题、副标「六幅名画，等你修复」、64px 主钮「开始修复」、次行「EN / 设置 / 素材与许可」、许可行与整行键位说明 | 标题卡宽 min(720px,100%)；本次 CDP 实测 1280×720 中文默认：卡高 669px、卡顶 48、卡底 717，键位行底 676，内容首屏可见但卡底距视口仅 3px；`#title-keyboard` 由 `applyStaticI18n()` 填入 `hint.keyboard`，HTML 中为空 | `web/style.css:344-391`；`web/app.mjs:182-186`；截图 `docs/media/core-desktop.png`、`docs/media/vandalised-mona-lisa.png` |
| 2 | 点「开始修复」（或标题聚焦时 Enter/Space；`?` 无登录/权限拦截） | `startGame(false)`：解锁音频、起环境声、隐藏标题、显示 HUD 与底部 6 站 dock、`input.setEnabled(true)`；新档 `intro60sDone=false` 时 `guide.start()`；同时播 10s 字幕 `blob.greeting` 与黄团笑声/3D 动作 | `web/app.mjs:582-613`；`web/input.mjs:148-181` |
| 3 | 画廊引导节拍：青色焦点环 + 发光描边包住底部 dock 第 1 钮「1 蒙娜丽莎」，88px 黄团指针在按钮左侧（窄屏自动改上方），每 7s 重复一次；3D 侧 `hintPulse(0)` + 黄团指向动作 | 引导导演 phase=`gallery`；`resolveGalleryTarget` 固定返回 `dockButtons[0]`；指针 `place='left'` 并隐藏向下箭头（左侧空间不足才回退 above）；`guide-gallery-target` 类给 dock 钮加呼吸光晕 | `web/guide.mjs:281-304,156-200`；`web/app.mjs:1004,1022-1025`；截图 `store/detail-7.jpg`（与 GDD 0:12–0:20 节拍对应，但落点是 DOM dock 而非 GDD 写的地面传送环，见问题 5） |
| 4 | 点 dock「蒙娜丽莎」（或点 3D 画框、按 `1`、地图选站） | `chooseStation(0)`：切 3D 机位、白光闪、传送音、`puzzleStage.open(0)` 挂载找黄团视图（5 个标记，大目标 `p1-big` 带 `guided` 脉冲），随后 `guide.notifyStation(0)`，620ms 后强引导锁定大目标 | `web/app.mjs:615-641`；`web/puzzle-stage.mjs:181-266`；`web/catalog.mjs:36` |
| 5 | 修复台节拍：顶部提示行「把光标停在小黄团上 0.6 秒，或直接点击抓住它」；大目标有最强青环+四角括号+额外扩散环；黄团指针在目标上方；底部字幕播 `p1.blobLine1`「先找到最大的我！盯着我，或者点我一下～」（11s） | phase=`station`；`applyStationCue()` 对 `stationIndex===0` 调 `say('p1.blobLine1',11000)`；字幕走 `showSubtitle`（受字幕开关控制，默认开） | `web/guide.mjs:306-317`；`web/i18n.mjs:105,224`；截图 `store/detail-3.jpg`、本次 `/tmp/mm-qa/cdp2-station-en.png` |
| 6 | 第一次确认：悬停/凝视满 600ms dwell 环，或点击标记，或键盘 Tab+Enter | `markCaught`：标记变 ★ 已收集态、9 粒星爆、音高递增、15ms 震动、大目标播 giggle 音；HUD 圆点与「黄团 1/5」弹出；引导在捕获点放金色欢呼，950ms 后把强环与指针移到下一个未收集目标并免费脉冲一次 | `web/puzzles/find.mjs:159-189`；`web/guide.mjs:400-423,319-336`；`web/input.mjs:190-199` |
| 7 | 第二次收集后播 `p1.blobLine2`「对！就是这样，剩下的都藏起来啦～」（9s）；2.4s 后引导清除焦点/指针 | `notifyPatch` 中 `done>=2 && stationIndex===0 && !secondLineShown` 触发一次；此后引导无可见 cues，但导演仍 active，直到整幅 5/5 完成 → `notifyViewComplete` → outro 2.1s → `complete()` → `markIntroDone` 持久化 | `web/guide.mjs:424-428,338-343,433-443,345-354`；`web/app.mjs:1033-1036`；冒烟测试 `test/dom-smoke.test.mjs:131-137` 明确断言整幅修复后 `intro60sDone=true` |

**步数结论**：默认新档下，从标题到第一次有效收集（第 1 只大黄团）最短为 **3 个界面动作**（「开始修复」→ 点 dock 1 → 点/凝视大目标），到第二次收集约 4 个动作；无登录、无权限弹窗（仅普通 `VIBRATE` 权限安装时授予，`README.md:165-166`）、无加载门拦截。路径短、默认值温和、引导有三重视觉兜底（强环+指针+字幕），这是首用设计的最大优点。但 GDD §3.2 承诺的「60 秒内完成 2 次收集即教会」在实现上把引导生命周期延长到了整幅通关（问题 4），且第 5 步的 cue 布局有重叠（问题 1）。

## 二、「不知道点哪里」的时刻

1. **旗舰引导帧的箭头压在操作提示行上（最主要的视觉确定性问题）**。进站后引导指针用 `place-above`：CSS 对该类设 `flex-direction: column-reverse`（`web/style.css:1382`），DOM 顺序是黄团 SVG（88px）在前、青色下箭头 chevron（36px）在后（`web/guide.mjs:39-57`），column-reverse 后**视觉从上到下是 chevron、黄团**——即下箭头位于整个指针栈最顶端、离目标最远，黄团反而贴近目标。JS 按实测栈高把整栈放在目标上方 18px（`web/guide.mjs:175-177`）。以 `store/detail-3.jpg`（2560×1440，即 1280×720@2x）与本次英文 CDP 帧 `cdp2-station-en.png` 实测：大目标顶边约在 CSS y≈333，指针栈顶约 y≈189，chevron 占据约 y 189–225，而修复台提示行文字在 y≈192–214——**chevron 正好叠在提示句中部**（中文帧压在「0.6 秒，或直接点击」附近，英文帧压在 "0.6s, or" 上，箭头与文字笔画相交）。指针黄团本体又压在画作上沿。该层 `pointer-events:none` 不挡点击，文字仍可读，但首用最强引导帧同时出现「提示句被箭头穿过」的拥挤构图，且官方商店第 3 张详情图就是这一帧。
2. **标题页键位说明与目标输入模态不符**。`#title-keyboard` 无条件写入 `hint.keyboard`＝「鼠标移动=注视 · 单击=捏合 · 拖拽=环视 · 1–6 选站 · H 提示 · Esc 菜单」（`web/i18n.mjs:203`；`web/app.mjs:186`），没有任何指针类型/设备检测分支；本次 390×844 移动模拟截图（`/tmp/mm-qa/cdp2-title-mobile-zh.png`）显示触屏手机上同样显示鼠标键位串并折成 2 行（键位串两行，上方另有许可行）。目标交付形态是 PICO Spatial 面板内 WebView，`docs/SOAK_CHECKLIST.md:38-39` 明确人工验收用「手柄射线/扳机或头显内指针」，而 GDD §15.1 的「纯凝视可通关」依赖 WebXR/head-ray，当前 WebXR 入口按设计隐藏（`web/app.mjs:1059-1072`；`README.md:307-312`）。也就是说，首屏教的是鼠标/键盘，引导台词教的是「盯着我」，真实手柄射线在 WebView 里产生何种 hover/dwell 事件尚未真机验证（待核）。
3. **提示文案的 dwell 秒数是写死的**。`stage.findHint`＝「把光标停在小黄团上 0.6 秒，或直接点击抓住它」/ "Hold your gaze on a Blob for 0.6s, or click it to catch it"（`web/i18n.mjs:224,470`），`setHintLine` 直接取静态串、不传 dwell 变量（`web/puzzle-stage.mjs:139-143`）；而设置里 dwell 可切 0.4/0.6/0.8/1.0 秒（`index.html:213-220`；`state.mjs` updateSettings 白名单），视图实际用的是 `settings.dwellMs`（`puzzle-stage.mjs:211`；`find.mjs:116`）。用户若改成「快（0.4 秒）」或「很慢（1.0 秒）」，提示行仍说 0.6 秒，文案与实际环时长不一致；「光标」一词也是桌面视角。
4. **首卡之后顶栏控件密度高**。游戏内 HUD 一行有：画作身份卡、修复进度/星数、提示、地图、证书、语言、设置、暂停共 8 个玻璃控件（`web/index.html:26-67`；截图 `store/detail-3.jpg` 顶部），新用户在第一幅画期间可能误开地图/证书/设置；这些入口没有任何首用预告（引导只指 dock 1 与画中目标）。控件均 ≥60px 热区且有 aria-label，误触成本低（模态可关、进度自动存），但认知负担集中在首局。
5. **字幕条与画中关键区域接近**。`body.at-station .subtitle { bottom: calc(152px + env(safe-area-inset-bottom)) }`（`web/style.css:255`），在 720p 面板上字幕条约占 y 505–565；P1 画作在修复台内下沿约 y 590，底部的「黄团到此一游」贴纸（GDD 设定为纯装饰、不计目标，`docs/GDD.md:102`）位于画框下沿 y≈575–595，引导字幕出现时与贴纸/画底距离很近（`store/detail-3.jpg`、`cdp2-station-en.png` 可见字幕玻璃条压在画作下沿附近）。字幕 9–11s 自动消失且可在设置关闭，影响有限，但 GDD §15.2 要求字幕「不遮挡画作关键区域」，而 P1 的第 4/5 个迷你目标恰在画面下部。

## 三、首用相关的空状态、错误态与降级

整体容错设计与游戏「无失败、无超时、误点无惩罚」的定位一致（`docs/GDD.md:919`），关键路径都有反馈：

- **资源加载失败**：three.js 场景构造抛错时 `catch` 里把 `body[data-renderer=dom]` 并弹 `error.loadAsset`「部分资源加载失败，正在重试…」（`web/app.mjs:863-866`；本次 headless 复测稳定复现该 toast）；WebGL 上下文丢失先 toast，恢复后 700ms 自动 `location.reload()`（`app.mjs:854-860`）。不足：场景初始化失败后没有全屏降级面板或「3D 画廊不可用，可直接用底部展厅进入谜题」的说明；不过 dock 在 Start 后仍显示，`chooseStation` 对 `museum` 全部可选链调用，DOM 谜题台仍可进入和通关（代码路径成立，未在 WebGL 禁用环境完整点通，标待核）。
- **存档损坏**：启动时 `loadGame` 解析失败会备份原始串为 `meme-museum:v1:corrupt-*` 并回退新档，首屏后弹「存档损坏，已创建新存档」4.2s（`web/app.mjs:40-48,1086`；`web/state.mjs`；`README.md:77-79`）。
- **音频被浏览器拦截**：有 `toast.audioBlocked`「点击画面以开启声音」键（`i18n.mjs:161,407`）但全仓无引用（见问题 5）；实际解锁靠任意 pointerdown 调 `audio.resumeByUser()`（`app.mjs:842`）与 Start 时 `audio.unlock()`，行为闭环但文案键闲置。
- **WebXR/手部追踪**：`toast.webxrUnsupported`、`toast.handLost` 两键同样无引用；XR 按钮按设计在无真实 `openXR` 桥时隐藏（`app.mjs:1067-1072`），所以新用户不会误入不可玩的 XR 画廊——这是正确的克制。
- **空档案**：证书墙空态「还没有证书。去修复第一幅画吧！」（`i18n.mjs:154,400`；`renderArchive` 始终渲染 6 张卡，未修复卡显示灰度缩略图 +「尚未修复」锁标，`app.mjs:305-327`）；首局后第一张证书即有真实数据。
- **提示计星告知**：主动点提示后 toast「黄团给了你一个提示（计入星级）」（`app.mjs:682`；`i18n.mjs:158`），教学引导脉冲走 `puzzleStage.hint({level:1})` 不碰 `hintsUsed`（`app.mjs:1030-1031`；`guide.mjs:322-324`），与 GDD「教学引导不计分」一致。
- **清除进度**：设置内红色危险钮 + 4 秒内二次点击确认（按钮变「确认」、确认文案常驻），重置后回标题并 toast「已清除全部进度」（`app.mjs:459-494`）；两语确认文案完整。
- **导出/导入/分享保存**：浏览器 Blob 下载与 Android MediaStore 真实写入共用 `saveFile`，宿主回调 `ok:true` 才提示成功，失败显示错误（`web/download.mjs`；`web/reward.mjs:147-173`；`README.md:177-185`），不存在「假保存」。

## 四、中英文案总体评价

**优点（本项目文案是核心卖点之一）**：

1. 黄团人格统一且有层次：恶作剧开场（`blob.greeting`「嘿嘿！名画都被我贴了小贴纸～帮它们恢复原样吧！」）、教学鼓励（`p1.blobLine2`「对！就是这样，剩下的都藏起来啦～」）、六幅画各自的成功台词都回扣画作内容且有梗（P3 打嗝、P4 保证没碰耳环、P5「富士山也拿回了它的雪帽子」、P6 鞠躬），中文短句、口语、拟声与波浪号语气一致，没有「赋能/闭环/打造」类 AI 腔；这些台词与 GDD §4 逐条对应并进入双语表（`docs/GDD.md:114-151` 等）。
2. 提示文案把机制讲成人话且带画内线索：P2「顺着漩涡的圈圈走！从最中间的旋眼开始……月亮排在最后～」、P3「拖回淡淡的影子上，靠近了它们会自己吸住的」、P5「踩冲浪板的我就在中间那块上」，新用户即使不看引导也能靠提示过关。
3. 按钮命名基本都是动宾结构且与动作一致：「开始修复」「修复下一幅」「打开收藏面板」「继续欣赏」「保存分享图片」「重看引导」「清除全部进度」；破坏性操作有二次确认。
4. 双语键表 233 键逐键对齐并有 `test/i18n.test.mjs`  parity 守卫与 zh 默认断言；切语言后计数/按钮/引导台词即时刷新有 `test/stage-counter-lang.test.mjs` 与 `dom-smoke` 英文断言覆盖（`test/dom-smoke.test.mjs:172-185`）。

**主要不自然/不一致点**（均为低成本文案或接线问题）：

| 位置 | 现文案（中 / 英） | 问题 | 建议方向 |
| --- | --- | --- | --- |
| `app.kicker`（`i18n.mjs:12,258`） | 「PICO SPACE PRO · 坐姿空间解谜」/ "PICO SPACE PRO · SEATED SPATIAL PUZZLE" | 平台型号是发行/物料信息，却作为游戏内标题卡 kicker 常驻；浏览器与手机截图里同样出现（`core-desktop.png`），对非 PICO 用户是无关信息，且与 `vibelab.yaml:27` slogan 重复 | 游戏内改为品类+情绪句（见第六节）；平台名只留在商店物料与清单 |
| `hint.keyboard`（`:203,449`） | 「鼠标移动=注视 · 单击=捏合 · 拖拽=环视 · 1–6 选站 · H 提示 · Esc 菜单」/ 同构英文 | 无设备检测，触屏与 PICO 手柄面板同样展示；「单击=捏合」是 XR 隐喻，桌面 Web 里单击就是激活；整串像快捷键清单而非首用引导 | 按 `pointer: fine/coarse` 与宿主桥分三版（桌面/触屏/手柄），首屏只留 1 句主动作 + 「更多按键见设置」 |
| `stage.findHint`（`:224,470`） | 「把光标停在小黄团上 0.6 秒，或直接点击抓住它」/ "Hold your gaze on a Blob for 0.6s, or click it to catch it" | 秒数硬编码，不随 dwell 设置变化；「光标」偏桌面 | 改为带 `{dwell}` 占位的双路径句（见第六节），由 `setHintLine` 传入 `state.settings.dwellMs/1000` |
| `p1.blobLine1`（`:105,351`） | 「先找到最大的我！盯着我，或者点我一下～」/ "Find the biggest me first! Stare at me, or give me a tap~" | 中文萌系语境成立；英文 "Stare at me" 略带压迫/诡异感，且没说 dwell 环机制；波浪号在英文关键教学句里偏随意 | 英文改 "Find the biggest me first — look at me until the ring fills, or just tap me"；中文补「等圆环填满」 |
| `blob.oops`（`:120,366`） | 「哎呀，不是这个顺序/位置啦～」/ "Oops, not that order / spot~" | 斜杠是一条键服务两类谜题的工程痕迹；且该字幕从未接线（问题 6） | 拆成 `blob.oops.sequence` / `blob.oops.tiles` 或在调用处按谜题类型传参；并接到错误反馈字幕 |
| `cert.awarded`（`:143,389`） | 「兹证明 {player} 已将《{painting}》恢复原貌」/ "This certifies that {player} restored …" | 正式证书句式有仪式感，但 `{player}` 无任何姓名输入入口，且该键从未被证书面板使用（面板用 `cert.awardHeading`+字段卡，`reward.mjs:68-86`） | 要么在证书卡上启用该句并把 `{player}` 替换为「你」/「名誉馆长」，要么删键；避免死占位 |
| `share.kicker` / 卡面（`:247,493`；`share-card.mjs:105`） | 「我在抽象名画馆修复了全部六幅名画」/ "I restored all six masterpieces at Meme Museum" | 战绩句好，但整张卡没有邀请语、商店名以外的可检索入口或 `{{商店链接}}`；分享场景下接收方无法转化 | 卡面底部加一行邀请 CTA 与 `{{商店链接}}`（占位由发行方填），终章按钮增加「分享给朋友」（Web Share / 保存后引导） |
| `settings.language`（`:34,280`） | 「语言 / Language」/ "Language / 语言" | 语言选择行标签双语并列是常见做法，但下方分段按钮已是「简体中文 / English」，标签里再双语略冗余 | 保留也可；若精简为「语言」/「Language」不影响功能 |

## 五、问题清单（共 18 条；工作量 S≤0.5 人日 / M 0.5–1.5 人日 / L>1.5 人日）

### P1 · 影响首用确定性，建议提交前修

**问题 1（高）引导站节拍的青色箭头与顶部操作提示行重叠，且箭头在指针栈中远离目标**
- 位置：`web/guide.mjs:39-57,156-200`（指针 HTML 与 above 定位）；`web/style.css:1371-1395`（`.guide-pointer.place-above{flex-direction:column-reverse}` 在 `:1382`）；提示行 `web/puzzle-stage.mjs:74,139-143` 与 `web/style.css` `.stage-hint-line`；实证 `store/detail-3.jpg`、本次 `/tmp/mm-qa/cdp2-station-en.png`。
- 描述：column-reverse 使 chevron 显示在 88px 黄团之上（栈顶），JS 把整栈置于目标上方 18px；按 1280×720 实测几何，chevron（约 y189–225）与提示行文字（约 y192–214）同区相交，箭头穿过「0.6 秒，或直接点击」/ "0.6s, or"。官方商店第 3 张图正是该帧，等于把构图缺陷放进物料。
- 建议：引导 station 节拍激活时临时淡出/上移 `.stage-hint-line`（引导台词已覆盖做法，且提示行在首次成功后本就淡出）；或把指针改为「黄团贴近目标、chevron 置于黄团与目标之间」（调整 DOM 顺序/不用 column-reverse，chevron 放栈底并朝下）；或 above 定位时给提示行预留避让。补一张该节拍的 CDP 截图断言 chevron 与 hintline 的 rect 不相交。
- 工作量：S–M（CSS/定位调整 + 几何断言，约 0.5 人日）。

**问题 2（高）标题页操作说明只有桌面鼠标/键盘版本，与 PICO 手柄面板/触屏输入不匹配，且目标输入链路未真机验收**
- 位置：`web/i18n.mjs:203,449`（`hint.keyboard`）；`web/app.mjs:186`（无条件填入 `#title-keyboard`）；`web/index.html:145`；输入路由 `web/input.mjs` 全文件；验收缺口 `docs/SOAK_CHECKLIST.md:38-39,97`、`README.md:219-220`。
- 描述：首屏唯一的操作教学是「鼠标移动=注视 · 单击=捏合 · 拖拽=环视 · 1–6 选站 · H 提示 · Esc 菜单」，在 390px 触屏与 PICO WebView 手柄射线场景同样显示；GDD 的核心交互是凝视 dwell/捏合（`docs/GDD.md:17,75`），但当前交付的是 2D WebView 面板、WebXR 入口隐藏，手柄射线事件是否触发 pointermove hover+dwell 尚无真机证据（待核）。新用户可能按提示去找鼠标/键盘，或对「盯着我」与实际手柄点击的关系困惑。
- 建议：标题控制行按 `matchMedia('(pointer:fine)')` / `(pointer:coarse)` 与 `globalThis.MemeMuseumHost` 分三版文案（桌面键位 / 触屏「拖动环视、点按选择」/ 手柄「射线指向、扳机确认」）；在 SOAK 清单 0–5 分钟段补一条「手柄射线在修复台标记上是否出现 dwell 环」的明确通过标准；若手柄不产生 hover，应让射线点击直接确认（现有 click 路径已支持）并把引导台词改为「点一下发光的我」为主。
- 工作量：S（文案+检测分支）+ 真机验收（所有者执行）。

**问题 3（中高）`stage.findHint` 硬编码 0.6 秒，与 dwell 四档设置不一致；「光标」措辞桌面化**
- 位置：`web/i18n.mjs:224,470`；`web/puzzle-stage.mjs:139-143`（`setHintLine(kind)` 无变量）、`:211`（视图实际用 `settings.dwellMs`）；设置控件 `web/index.html:213-220`。
- 描述：用户把凝视确认时间改为 0.4/0.8/1.0 秒后，提示行仍写 0.6 秒；英文同理。这是首局玩家可能调整的无障碍设置，文案失真会削弱对 dwell 环的信任。
- 建议：键改为 `stage.findHint`＝「把视线或光标停在小黄团上 {dwell} 秒，圆环填满即可；也可以直接点击」/ "Hold your gaze or cursor on a Blob for {dwell}s until the ring fills — or just tap it"；`setHintLine` 接收 `getState().settings.dwellMs` 并插值（秒数去尾零），语言切换时随 `setLang` 重算（`puzzle-stage.mjs:283-298` 已有重渲染钩子）。
- 工作量：S（2 条字符串 + 插值 + 测试，约 2–4 小时）。

**问题 4（中高）首 60 秒引导的完成语义与 GDD 不符：`intro60sDone` 要等整幅 P1 通关才置位，中途退出/「继续」路径会跳过或错锁引导**
- 位置：`web/guide.mjs:433-443,345-354`（`notifyViewComplete`→outro→`complete`→`onFinish`）；`web/app.mjs:1033-1036`（`markIntroDone`）；`web/app.mjs:594-611`（仅非 continue 分支启动 guide）；`web/app.mjs:754-758`（返回标题 `guide.cancel()` 不标记）；`web/state.mjs:133`；测试断言 `test/dom-smoke.test.mjs:131-137`。
- 描述：GDD §3.2 的脚本在第二次收集后约 1:00 即结束教学（`docs/GDD.md:85-87`），验收标准是「60 秒内完成 2 次收集」（`docs/GDD.md:1003`）。实现把导演存活到整幅 5/5 完成；若新玩家在 2 次收集后经暂停→返回标题，`cancel()` 不写 `intro60sDone`，下次从标题点「继续修复」（`hasProgress` 因 `lastStation`/sessions 为真，`state.mjs:92-95`）走 `startGame(true)` 直达站点且**不启动 guide**，而重开的 find 视图因 `initialFound` 已有进度会在 `open()` 时立即把提示行置为 faded（`puzzle-stage.mjs:114-116,244-257`）；若再从设置「重看引导」，`replayGuide` 会 `restartPainting(p1)` 重置本幅（`app.mjs:574`），但普通「开始修复」（非继续）重跑 guide 时，`resolveFirstTarget` 对 find 取 `markers`（含已 caught 的大目标，`app.mjs:986-990`），强环可能锁在已收集的 ★ 标记上。
- 建议：把 `markIntroDone` 时机提前到第二次收集台词之后（`guide.mjs` 进入 `secondPulse` 并播完 line2 时回调 `onIntroScriptDone`），导演视觉 cue 仍可延续到通关；`startGame(true)` 时若 `intro60sDone=false` 也启动 guide（或至少不依赖它）；`resolveFirstTarget` 过滤 `.caught`；补一条「收集 2 个后返回标题→继续」的流程测试。
- 工作量：M（状态机时机 + 三条路径 + 测试，约 0.5–1 人日）。

### P2 · 影响文案完整性与分享/物料

**问题 5（中）约 14 个双语键无运行时引用，其中包含 GDD 承诺但未实现的控件/标签**
- 位置（均在 `web/i18n.mjs`，已全仓 grep 确认除字典/测试外无引用）：`settings.calibrateEye`（`:58/:304`，设置弹窗 `index.html:159-237` 无「校准坐姿眼高」按钮）；`settings.smoothLocomotion`（`:56/:302`，`state.mjs:112`/`config.mjs:102` 有字段与默认值，但设置 UI 无开关、`input.mjs` 无平滑移动行为）；`toast.handLost`（`:159/:405`）、`toast.webxrUnsupported`（`:160/:406`）、`toast.audioBlocked`（`:161/:407`）；`hud.dwellLabel`（`:100/:346`）、`hud.dragLabel`（`:101/:347`）、`hud.orderNext`（`:102/:348`）；`cert.awarded`（`:143/:389`，`{player}` 无来源）；`gallery.goStation`（`:80/:326`，GDD 0:12–0:20 地面环上方悬浮「前往 1 号展厅 · 蒙娜丽莎」标签未渲染）、`gallery.medallion`（`:82/:328`）、`gallery.selectStation`（`:79/:325`）、`gallery.stationStatus.locked`（`:85/:331`，六站全部可用无锁定态）；`common.replay`（`:29/:275`）；`xr.exit`（`:185/:431`）。
- 描述：i18n parity 测试只守键对齐（233/233），不守「键被使用」；死键让文案表看起来覆盖了眼高校准、平滑移动、手部追踪降级等能力，实际 UI 不存在；`gallery.goStation` 的缺失使 GDD 首 60 秒脚本里「地面传送环 + 悬浮站名标签」这一最强空间引导被替换成了底部 dock 指针（功能等价但与设计基线和 `vibelab.yaml`/README 的叙事不一致）。
- 建议：二选一——补齐对应 UI/接线（眼高校准在当前 2D 面板意义不大，可从 GDD/字符串表移除或改为「坐姿建议」说明；平滑移动开关若不做就删键），或删除死键并在 `test/i18n.test.mjs` 增加「所有键至少被一处 `t('key')`/`data-i18n` 引用」的守卫（白名单例外）；`gallery.goStation` 建议在画廊引导节拍于 dock 目标上方/指针旁渲染一个小标签「前往 1 号展厅 · 蒙娜丽莎」（复用现有字幕或 guide 层）。
- 工作量：S（删键/加守卫）到 M（补传送标签或校准入口）。

**问题 6（中）黄团台词字幕链路未接全：`blob.giggle` 不会显示、`blob.oops`/`blob.idleNudge` 完全未接线**
- 位置：`web/puzzle-stage.mjs:207-217`（传给视图的 `common` 无 `say`）；`web/puzzles/find.mjs:114,176-179`（解构 `say` 并在大目标被抓时 `say?.(t('blob.giggle'),4200)`，但调用方未传）；错误反馈 `web/puzzles/sequence.mjs:217-227` 只 `audio.oops()`+抖动+脉冲；`blob.oops`/`blob.idleNudge` 仅存于字典与 GDD §14（`docs/GDD.md:867-868`）。
- 描述：GDD §15.2 要求「黄团每句台词与所有提示文本同步显示字幕（默认开）」（`docs/GDD.md:914`）。首捕大黄团的「嘻嘻嘻，被你找到啦！」在 GDD 0:30–0:40 节拍里是重要情绪反馈，当前只有 giggle 音效；顺序按错/瓷砖放错时黄团的「哎呀」台词不出现（只有软音和视觉抖动）；闲置 20s 直接给画内具体提示，跳过了 `blob.idleNudge` 的过渡句。
- 建议：在 `createPuzzleStage` 的 common 中注入 `say: (key, ms) => ...`（接到 app 的 `showSubtitle`/announce，或由 stage 暴露 `say` 回调给 app）；sequence/tiles 错误时按谜题类型调用 `say('blob.oops' 变体)`（注意不要与错误脉冲提示叠加过长）；闲置提示可先播 1.2s `blob.idleNudge` 再给具体 hint（或保持现状但删死键）。补 DOM 断言首捕后 `#subtitle-text` 含 giggle 文案。
- 工作量：S–M（接线 + 测试，约 0.5 人日）。

**问题 7（中）结局分享只有「保存图片」，缺少分享动作与回流入口；分享卡无 CTA/链接**
- 位置：`web/reward.mjs:113-199`（终章三钮：保存分享图片/查看证书墙/继续漫游画廊，`:126-130`）；`web/share-card.mjs:76-153`（卡面绘制 kicker/标题/六缩略图/18 星/用时日期/footer，无 URL/二维码/邀请语）；文案 `share.kicker/share.footer`（`i18n.mjs:247-252,493-498`）；宿主下载闭环 `web/download.mjs` + `HostDownloadListener`。
- 描述：分享卡视觉完成度高（`docs/media/share-card-full.png`），但产品闭环停在「把 PNG 存到 Download/MemeMuseum」：没有 `navigator.share`/Web Share 调用、没有「分享给朋友」按钮语义，卡面也没有让看到图片的人找到游戏的入口（仅标题名与 MIT/PD 许可 footer；公开仓库 URL 只在隐私政策里）。对以 meme/名画传播为卖点的作品，结局是最大的传播时刻，当前文案是纯战绩陈述，缺少邀请钩子。
- 建议：终章主钮旁增加「分享给朋友」（支持 `navigator.canShare({files})` 时直接分享 PNG，否则回退保存并 toast「图片已保存，可在相册/下载中分享」）；分享卡底部加一行邀请语与 `{{商店链接}}`（提交前由发行方填 Vibe Lab/商店地址；浏览器自测可留空不绘制）；`share.kicker` 可提供第二版更有互动感的句子（见第六节）。Android WebView 若不支持 Web Share，保持现有 MediaStore 保存路径并把按钮文案改为「保存并分享」。
- 工作量：M（Web Share 特性检测 + 卡面排版 + 宿主路径验证，约 0.5–1 人日；真机分享面板待核）。

**问题 8（中）商店详情图序列与 `store/README.md`、`vibelab.yaml` 的清单不一致：标题帧缺失、终章/画廊位置互换、无英文帧**
- 位置：`store/README.md:11-23`（表称 detail-1=Title、detail-2=Gallery and tutorial、detail-7=Finale）；`vibelab.yaml:44-51`（同样注释）；实际文件内容（本次逐张查看）：`store/detail-1.jpg` 是画廊站近景（3D 蒙娜丽莎画框 + 浮动目标条「找到全部 5 只黄团 / 黄团 2/5 / ★打开修复台」，QA 中途态）；`store/detail-2.jpg` 是终章分享弹窗；`store/detail-7.jpg` 才是画廊+引导指针帧（文件 mtime 12-04 08:19，其余 detail 为 05:58）；`detail-3..6` 与清单一致（找黄团引导/序列/拼图/证书）。
- 描述：Vibe Lab 物料按 detail-1..7 顺序展示，第一张本应是标题钩子，实际是带「打开修复台」折叠按钮和 2/5 中途进度的画廊帧，新买家第一眼看到的是未完成态 UI；终章被放到第 2 张、画廊引导落到第 7 张，叙事顺序与两份清单文档矛盾（`tools/vibelab_check.py` 只校验尺寸/字节，不校验内容语义，故 0 WARN 不能发现）。7 张全部中文，没有英文物料帧，而清单强调中英双语。
- 建议：按 `store/README.md:103-114` 的捕获管线重跑并重新编号：`01-title`（用 `docs/media/core-desktop.png` 同场景重截 2560×1440 水合帧）→ `02-gallery-guide`（现 detail-7）→ `03-find`（现 detail-3）→ `04-sequence`（现 detail-4）→ `05-tiles`（现 detail-5）→ `06-cert`（现 detail-6）→ `07-finale`（现 detail-2）；补 `?lang=en` 一套或至少标题/终章英文帧；同步修正文档与 yaml 注释（或反过来改清单，但提交物料顺序应以叙事为准）。
- 工作量：S–M（重跑 CDP 捕获/转换脚本 + 核对，约 0.5 人日；捕获脚本目前未入库，见问题 16）。

**问题 9（中低）官方截图中证书「修复用时 1 秒」、证书墙六张全「1 秒」，营销数据失真**
- 位置：`store/detail-6.jpg`（证书卡「修复用时 1 秒」、HUD 星星 3/18）；`docs/media/certificate-p1.png`（同为 1 秒）；`docs/media/collection-certs.png`（六张证书均「修复用时 1 秒」）；计时下限逻辑 `web/puzzle-stage.mjs:360`（`durationMs = Math.max(1000, performance.now() - openedAt)`）；捕获方式 `store/README.md:110-112`（驱动真实通关逻辑）。
- 描述：截图由 QA seam 瞬时通关产生，墙钟时长被 1000ms 下限钳为 1 秒；作为商店详情图与评审截图，「1 秒修复一幅 5 目标名画」与 GDD 单幅 2–4 分钟（`docs/GDD.md:42`）矛盾，细心玩家/审核会质疑数据真实性；分享卡 `share-card-full.png` 累计「7 秒」同理。
- 建议：捕获脚本在 QA 通关时注入固定的拟真时长（如每幅 90–210 秒、累计约 12 分 30 秒），或给 `MemeMuseum.qa` 增加 `completeStage({durationMs})` 测试/捕获钩子（生产路径不变）；重生成 detail-6、collection 与终章/分享卡帧。注意证书星级 3 星与「未用提示」一致，无需改。
- 工作量：S（QA 钩子 + 重截，约 2–4 小时）。

### P3 · 打磨与守卫

**问题 10（中）标题卡在 1280×720 面板上纵向余量极小，特大字号下首屏内容需滚动且无法一屏看全**
- 位置：`web/style.css:336-391`（`.title-overlay{overflow-y:auto}`、`.title-card` 尺寸与 clamp 字号）；字号缩放 `web/app.mjs:424`（`--text-scale`）；本次 CDP 几何实测（1280×720）：中文默认卡高 669px、卡底 717、overlay `scrollHeight=765`（已有 45px 滚动余量）；切 `textScale=1.3` 后卡高 790、标题折两行（`title-name` 高 135）、`scrollHeight=886`、最大滚动 166，滚到底时卡顶 `top=-118`；英文默认标题折两行。
- 描述：默认字号中文刚好放下但卡底距视口 3px，无安全区余量；用户在标题→设置里选「特大」后返回，标题卡超出视口，主 CTA 之后的链接/许可/键位行需滚动，而 grid 居中 + 滚动容器在极端溢出下顶部品牌区与底部内容不可同时可见。`vibelab.yaml:60` 称「--text-scale=1.3 无横向溢出」，纵向滚动本身可接受，但标题是 `role="dialog" aria-modal="true"` 的首屏模态，应保证主行动与语言/设置入口可达。
- 建议：标题卡改为「品牌区紧凑 + 中部弹性 + 底部操作固定」或在大字号下隐藏 `title-foot` 许可行（已在「素材与许可」弹窗内）与键位长行（改短，见第六节）；给 `.title-overlay` 用 `margin:auto` 而非 grid center 以保证溢出时顶部可滚达；补 1280×720 × 1.3 字号的标题截图回归。
- 工作量：S（CSS + 文案精简，约 2–4 小时）。

**问题 11（低）游戏内标题卡常驻平台 kicker 与许可 footer，首屏信息优先级错位**
- 位置：`web/index.html:127,144`；`web/i18n.mjs:12,202,258,448`；渲染 `web/app.mjs:182,185`；截图 `docs/media/core-desktop.png`。
- 描述：`app.kicker`「PICO SPACE PRO · 坐姿空间解谜」是平台/品类标签，在桌面浏览器与手机上同样显示；`title.foot`「MIT 代码许可 · 公有领域名画 · CC0 素材」是法律署名，与同行的「素材与许可」按钮语义重复。首屏黄金位置应回答「这是什么、我要做什么、怎么操作」，当前被平台名与许可信息占用两行。
- 建议：kicker 改为品类+收益短句（第六节给文案），平台名仅保留在商店物料与 `vibelab.yaml`；footer 压缩为「v0.1.0 · MIT」或移入许可弹窗（许可全文已在 `legal.credits.body`）。
- 工作量：S（改 4 条字符串）。

**问题 12（低）英文文案个别处有直译腔/语气风险**
- 位置：`web/i18n.mjs:351`（`Stare at me`）、`:366`（`not that order / spot~`）、`:377`（`the wind in the painting is normal again`）、`:302`（`Smooth Locomotion (not recommended)` 对应未实现开关，见问题 5）；波浪号在 `:351-352,363,366` 等角色台词中多次出现。
- 描述：中文人格靠「～」和口语成立；英文里 "Stare at me" 更像恐吓/催眠语境，教学句应是 "Look at me until the ring fills"；共用斜杠句像调试占位；`success.p3` 现英文（`i18n.mjs:377`）为 "Shhh — the wind in the painting is normal again. That shout earlier… was just my hiccup."，黄团打嗝的笑点已在句中，仅前半句 "the wind in the painting is normal again" 对不熟悉《呐喊》的英文玩家仍偏隐晦，可把 wind 改为 scream 一类直白说法（建议见 6.4）。整体英文仍达可发布水平，属打磨。
- 建议：按第六节重写关键引导句；错误句按谜题拆分；`success.p3` EN 可改 "Shhh — the painting's scream has quieted down. That noise earlier… was just my hiccup."
- 工作量：S（文案）。

**问题 13（低）中文首启默认策略下，英文系统用户的首屏语言入口偏弱**
- 位置：`web/i18n.mjs:502-512`（刻意强制 zh-CN，有测试 `test/i18n.test.mjs:44-54` 守卫）；标题语言钮 `web/index.html:140`（小号 text-btn「EN」，60px 热区但视觉权重低）；HUD 语言钮进游戏后才出现（`index.html:55`）。
- 描述：这是任务简报明确的「中文首启默认」规则，实现与测试都正确，不算缺陷；但面向 PICO Space Program 可能的英文评审/海外玩家，英文系统设备首屏全中文，仅标题卡三个文字钮中最左一个「EN」可切。建议在不改变默认的前提下降低切换成本。
- 建议：标题语言钮做成「简体中文 | English」分段小控件（当前选中态），或在 kicker 下方加一行 `English? Tap here` 风格的低调入口；切换后即时重渲染（已支持 `changeLanguage`）。
- 工作量：S。

**问题 14（低）设置内「重看引导」会重置第 1 幅当前谜题进度，且按钮未说明后果**
- 位置：`web/index.html:167-171`；`web/app.mjs:561-580`（`replayGuide` 对已开始会话调 `restartPainting(state, PAINTINGS[0].id)` 并 persist）；toast `toast.guideReplay`（`i18n.mjs:69,315`）。
- 描述：玩家若在 P1 进行中从暂停→设置点「重看引导」，本幅已收集的黄团/进度被重置（证书与最佳星保留，`restartPainting` 语义），但按钮文案只有「重看引导」，toast 只说「跟着黄团的动作和发光圆环走」，没有告知进度重置；从标题设置进入时 `!started` 分支只 `startGame(false)+guide.start()`，不重置（新档无妨）。
- 建议：按钮副文案或确认行说明「将从第 1 幅重新播放引导，当前这幅的谜题进度会重置（证书与星级保留）」；或把「重看引导」限制为从标题/画廊中央可用，P1 站内点击时先弹确认。
- 工作量：S（文案 + 可选确认）。

**问题 15（低）引导暂停恢复会重复播放 `p1.blobLine1` 字幕**
- 位置：`web/guide.mjs:356-369`（`renderCurrentAfterResume`：station 相位 `arm(applyStationCue,0)`，而 `applyStationCue` 在 `stationIndex===0` 时无条件 `say('p1.blobLine1',11000)`，`:316`）；暂停入口 `web/app.mjs:343-357`（`openModal` 调 `guide.setPaused(true)`）。
- 描述：引导 station 节拍中打开暂停/设置再关闭，恢复后 0ms 重新应用 cue 并再次播 11s 台词字幕（定时器在暂停时已 clear，台词字幕自身的 `subtitleTimer` 不受 guide 暂停管理，可能被新一次 `showSubtitle` 重置）。属小的体验重复，不影响流程。
- 建议：给 `say` 加「同 key 在本次 station 相位只播一次」守卫，或恢复时只重定位 overlay 不重复 say。
- 工作量：S。

**问题 16（低）引导/文案缺少浏览器与双语文案的视觉回归门禁**
- 位置：测试现状 `test/guide.test.mjs`（逻辑+几何常量，mini-DOM）、`test/dom-smoke.test.mjs`（mini-DOM 驱动真实 app）；仓库无入库的 CDP/截图脚本（`README.md:332-334` 路线图自承「把 Chrome CDP 冒烟脚本沉淀为仓库内的 DOM 冒烟测试」只完成 mini-DOM 版）；`store/screens` 式自动截图不存在，`store/detail-1..7.jpg` 为手工 CDP 捕获后转换（`store/README.md:103-114`）。
- 描述：问题 1 的箭头/提示重叠、问题 10 的大字号溢出、英文长串换行都无法被现有 `npm test` 捕获（mini-DOM 无布局）；i18n 守卫只查键 parity。本次评审的 CDP 复测脚本在 `/tmp/mm-qa/`（未入库）。
- 建议：把本次 CDP 驱动沉淀为 `tools/qa_capture.mjs`（零依赖，用 Node 26 内置 WebSocket 或仓库已有方式），固定 1280×720、zh/en、`--text-scale=1/1.3`，输出标题/画廊引导/P1 引导/证书/终章帧到 `docs/media/qa/`，并加一条几何断言（guide chevron 与 hintline rect 不相交、标题卡底边 ≤ 720 或 CTA 可见）；纳入 `npm test` 或 CI 可选步骤。
- 工作量：M（脚本 + 断言 + 基线图，约 1 人日）。

**问题 17（低）部分无障碍文案与实际交互命名不统一**
- 位置：HUD 按钮 `aria-label` 在 `web/app.mjs:207-210` 拼为「提示 (H)」「画廊地图 (M)」等（中文 locale 下），而 `index.html:43,47,51,59` 静态 aria 是「提示 (H)」等；dock 按钮 aria 为「{序号}. {画名} · {作者}」（`app.mjs:239`），但 `index.html:97`  dock 容器静态 aria 是硬编码中文「六个展厅，数字键 1 至 6 可直达」，虽被 `applyAriaI18n` 覆盖（`app.mjs:199`），在 JS 失败时会残留中文；`reward.mjs:28` 关闭钮 `aria-label="close"` 为英文硬编码（未走 i18n，`reward.mjs` 面板内其他文本走 t）。
- 描述：屏幕阅读器在英文 locale 下多数标签会刷新，但奖励面板关闭钮始终是英文 "close"（中文用户也听到英文）；HTML 静态兜底文案语言与默认 zh 一致尚可。属无障碍细节。
- 建议：`reward.mjs` 关闭钮改用 `t('common.close')` 并在 `setLang`/show 时刷新；静态 aria 兜底统一用中文或由内联脚本尽早设置。
- 工作量：S。

**问题 18（ nit ）标题与分享卡的品牌名在中英文场景的呈现可再统一**
- 位置：中文标题「抽象名画馆 · 黄团修复师」与英文标题 "Meme Museum: Blob Restorer"（`i18n.mjs:10,256`）；dock 短名用「珍珠少女/冲浪里/维纳斯」（`:191-193`）而完整画名是「戴珍珠耳环的少女/神奈川冲浪里/维纳斯的诞生」；分享卡标题用 `share.title`（与 app.title 同文），卡内六格用证书名（`cert.p1..p6` 如「蒙娜丽莎的微笑」）。
- 描述：短名是 1280 面板 dock 空间约束下的合理裁剪，且 aria-label 用全名（`app.mjs:239`），不算缺陷；但「抽象名画馆」这个馆名与实际内容（真实名画 + meme 涂鸦）之间，新用户可能误以为是抽象艺术游戏，标题副标「六幅名画，等你修复」已部分补救。建议在商店 slogan/标题卡 kicker 里强化「名画被黄团涂鸦」的钩子（`vibelab.yaml:27` slogan 已做得较好，游戏内标题卡可借用）。
- 工作量：S（文案）。

## 六、重写后的引导文案（中英，可直接落 `web/i18n.mjs`）

设计原则：① 保留黄团第一人称、短句、适度「～」的人格，波浪号只用于角色台词，不进系统按钮；② 每句教学只给一个主动作，并同时给出「凝视/停留」与「点击」两条等价路径；③ 时长等变量用插值，不写死；④ 标题首屏按输入设备给三版控制说明；⑤ 分享文案从「战绩」扩展到「邀请回流」，链接用占位符 `{{商店链接}}`（提交前由发行方填 Vibe Lab/商店地址，仓库内不写真实邮箱/URL 之外的个人信息）。下列键名中，标 `【新键】` 的需要在字典与渲染处新增接线，其余为替换现有值。

### 6.1 标题屏（对应问题 2、10、11、13）

| 键 | 中文（建议） | English (suggested) |
| --- | --- | --- |
| `app.kicker`（替换 `:12/:258`） | 六幅名画 · 一场安静的修复冒险 | SIX MASTERPIECES · ONE CALM RESTORATION |
| `app.subtitle`（保留） | 六幅名画，等你修复 | Six masterpieces waiting to be restored |
| `menu.start`（保留） | 开始修复 | Start Restoring |
| `title.foot`（压缩，替换 `:202/:448`） | v0.1.0 · MIT 代码 · 公有领域名画 · CC0 素材 | v0.1.0 · MIT code · Public-domain art · CC0 assets |
| `title.controls.desktop`【新键，替代无条件的 `hint.keyboard`】 | 鼠标移动＝注视 · 单击＝确认/抓取 · 按住拖拽＝环视 · 数字 1–6 选站 · H 提示 · M 地图 · Esc 暂停 | Move mouse = look · Click = confirm/grab · Drag = look around · 1–6 stations · H hint · M map · Esc pause |
| `title.controls.touch`【新键】 | 手指拖动环视画廊 · 点按发光的黄团或画框 · 底部数字钮直达六个展厅 | Drag with one finger to look around · Tap glowing blobs and frames · Use the numbered dock for all six stations |
| `title.controls.controller`【新键，PICO 宿主默认优先】 | 手柄射线指向目标，扣扳机确认；在黄团上停留片刻、圆环填满也会自动抓住 · Menu 键打开暂停 | Point the controller ray and pull the trigger to confirm; holding on a blob until the ring fills also catches it · Menu opens Pause |
| `lang.toggle`（保留） | EN（中文界面下显示目标语言） | 中文（英文界面下显示目标语言） |

接线建议：`app.mjs:186` 不再一律填 `hint.keyboard`；按 `globalThis.MemeMuseumHost` 存在 → `title.controls.controller`，否则 `matchMedia('(pointer: coarse)').matches` → `title.controls.touch`，否则 desktop。PICO WebView 中手柄射线是否上报 `pointer: coarse`/hover 待真机核（问题 2），在验收前可对 Android 宿主桥存在的环境直接用 controller 版。标题语言钮建议改为「简体中文 / English」分段（复用设置里的分段样式），默认语言规则不变。

### 6.2 画廊引导节拍（对应问题 5 的 `gallery.goStation` 标签缺失）

| 键 | 中文（建议） | English (suggested) |
| --- | --- | --- |
| `blob.greeting`（保留，现文案已好） | 嘿嘿！名画都被我贴了小贴纸～帮它们恢复原样吧！ | Hehe! I put silly stickers on all the paintings~ Help them look right again! |
| `gallery.goStation`（启用死键 `:80/:326`，`{name}` 插值保留） | 前往 {name} | Go to {name} |
| `gallery.cueStation1`【新键，引导指针旁的小标签】 | 从 1 号开始：{name}——点底部按钮或墙上画框 | Start at Station 1: {name} — tap the dock button or the frame on the wall |
| `toast.guideReplay`（微调 `:69/:315`） | 引导重新开始：跟着黄团的光环和箭头走 | Guide restarted — follow Blob's rings and arrows |
| `settings.replayGuide.note`【新键，问题 14】 | 从第 1 幅重新播放引导；本幅当前谜题进度会重置，证书与最佳星级保留 | Replays from painting 1 and resets that painting's current run; certificates and best stars are kept |

`gallery.cueStation1` 建议由 guide 的 gallery 相位在指针/焦点附近渲染一个非阻断小标签（或复用 `#subtitle` 通道在 `enterGallery` 时说一次，8s），把 GDD 0:12–0:20 的「环上方悬浮站名」信息补回；`{name}` 取 `PAINTINGS[0].titleKey`。

### 6.3 首幅 P1 脚本与找黄团提示（对应问题 1、3、12）

| 键 | 中文（建议） | English (suggested) |
| --- | --- | --- |
| `p1.blobLine1`（替换 `:105/:351`） | 嘿，先找最大的我！把视线停在我身上，等圆环填满就抓住我；直接点我也行～ | Hey — find the biggest me first! Look at me until the ring fills to catch me, or just tap me~ |
| `p1.blobLine2`（微调 `:106/:352`） | 对！就是这样，剩下的都藏起来啦～ | Yes, exactly! The rest of us are hiding too~ |
| `stage.findHint`（改为 `{dwell}` 插值，替换 `:224/:470`） | 把视线或光标停在小黄团上 {dwell} 秒，圆环填满就抓住它；也可以直接点击 | Hold your gaze or cursor on a Blob for {dwell}s until the ring fills — or click it directly |
| `blob.giggle`（保留，需接线，问题 6） | 嘻嘻嘻，被你找到啦！ | Heehee, you found me! |
| `blob.oops.sequence`【新键，拆分原 `blob.oops`】 | 哎呀，顺序不对～跟着序号和漩涡走，按错不扣星哦 | Oops, wrong order~ Follow the numbers and the swirl; wrong presses never cost stars |
| `blob.oops.tiles`【新键，拆分原 `blob.oops`】 | 哎呀，位置不对～把碎片拖到淡淡的影子上，靠近了会自己吸住 | Oops, not the right spot~ Drag the tile onto the faint outline; it snaps when close |
| `blob.idleNudge`（保留 `:121/:367`，建议接线为闲置提示前的过渡句） | 嗯……要不要我给你一点小提示？ | Hmm… want a little hint? |

`{dwell}` 由 `puzzle-stage.setHintLine` 用 `getState().settings.dwellMs/1000` 生成（600→`0.6`，400→`0.4`，1000→`1` 或 `1.0`，建议统一一位小数）；引导 station 节拍显示 `p1.blobLine1` 字幕期间，可按问题 1 建议临时淡出 `stage-hint-line`，避免箭头与提示行重叠。

### 6.4 其余关卡的一行提示与成功台词（微调，主体保留）

六幅画的 `hint.p1..p6` 与 `success.p1..p6` 整体质量高、与画作内容强绑定，建议原样保留；仅对两处与实际实现/英文语气不一致的键做小改：

| 键 | 中文（建议） | English (suggested) | 理由 |
| --- | --- | --- | --- |
| `stage.sequenceHint`（替换 `:226/:472`） | 按 1 → 5 的序号点亮；也可以顺着漩涡的光和笔触找方向 | Light them in order 1 → 5 — or follow the swirl's light and brushstrokes | 实现里序列标记有明确序号徽章（`store/detail-4.jpg`），原句只说「按画中的顺序」与可见编号脱节 |
| `stage.tilesHint`（替换 `:225/:471`，同时是拼图托盘标签 `puzzles/tiles.mjs:178`） | 按住碎片，拖到画里淡淡的影子上；靠近正确位置会自动吸住 | Press and drag a tile onto the faint outline; it snaps to home when close | 补「按住/Press」与键盘拾起语义一致 |
| `success.p3` EN（替换 `:377`） | 中文保留：嘘——听，画里的风又恢复正常了。刚才那声……是我打的嗝。 | Shhh — the painting's scream has quieted down. That noise earlier… was just my hiccup. | 原英文前半句 "the wind in the painting is normal again" 对不熟悉《呐喊》的玩家偏隐晦（后半句已含 "was just my hiccup" 笑点） |
| `hint.p4`（保留） | 光从左边的窗户来哦——先点亮最亮的珍珠，再是头巾的蓝高光，最后是肩膀的柔光！ | Light comes from the left window — brightest pearl first, then the blue turban highlight, then the soft shoulder glow! | 与 P4 实际 3 个序列点一致（`docs/SOAK_CHECKLIST.md:59`） |

### 6.5 证书、终章与分享卡（对应问题 7、9）

| 键 | 中文（建议） | English (suggested) |
| --- | --- | --- |
| `cert.awarded`（若启用正式证书句，替换 `:143/:389`；`{player}` 无姓名输入，建议固定为「你」） | 兹证明你已将《{painting}》恢复原貌 | This certifies that you restored “{painting}” to its original glory |
| `finale.body`【新键，终章弹窗正文；现复用 `cert.all.desc`（`reward.mjs:185`）】 | 六幅名画全部恢复原样！黄团宣布：你是抽象名画馆的名誉馆长。生成分享卡，看看你的朋友能不能也集齐 18 颗星。 | All six masterpieces are restored! Blob declares you Honorary Curator. Make a share card and see if your friends can collect all 18 stars too. |
| `finale.shareFriend`【新键，主行动；现有 `finale.share`「生成分享卡」`:242/:488` 未被引用】 | 分享给朋友 | Share with friends |
| `finale.save`（保留为次钮） | 保存分享图片 | Save Share Image |
| `finale.shareSaved`【新键，保存/分享回退提示】 | 分享卡已保存到下载目录（MemeMuseum 文件夹），快去分享吧 | Share card saved to Downloads/MemeMuseum — ready to share |
| `share.kicker`（卡面顶部战绩句，保留） | 我在抽象名画馆修复了全部六幅名画 | I restored all six masterpieces at Meme Museum |
| `share.cta`【新键，绘制在卡面 footer 上方，`{{商店链接}}` 由发行方填；链接为空时不绘制该行】 | 来抽象名画馆，和黄团一起修复六幅名画 · {{商店链接}} | Restore six masterpieces with Blob at Meme Museum · {{Store URL}} |
| `share.footer`（保留） | Meme Museum: Blob Restorer · MIT 代码 · 公有领域名画 | Meme Museum: Blob Restorer · MIT code · Public-domain art |

动作接线建议：终章主钮按能力分流——`navigator.canShare?.({ files: [pngFile] })` 为真时用 `navigator.share({ files, title })` 直接分享 PNG；否则走现有 `saveFile`（浏览器下载 / Android MediaStore）并显示 `finale.shareSaved`；按钮文案在支持分享时用 `finale.shareFriend`，不支持时保持 `finale.save`。分享卡新增 CTA 行需在 `share-card.mjs` 排版中预留 y≈1290–1320 区域并把 footer 上移或缩小装饰圆点（当前角点 blob 在 y=1230、footer 在 y=1266，`share-card.mjs:141-152`，1080×1350 画布纵向已较满，建议 CTA 放在星级统计与日期之间或压缩六格网格间距）。

### 6.6 落地与验收建议

1. 文案改动全部走 `web/i18n.mjs` 中英成对修改，保持 `keyParity()` 与 `test/i18n.test.mjs` 全绿；新增 `{dwell}` 插值后补一条 `translate(...,{dwell:'0.4'})` 断言。
2. 文案侧修复后，配合问题 1 的布局避让与问题 16 的 CDP 回归脚本，重截 `store/detail-1..7.jpg`（含英文帧、拟真用时，见问题 8/9）。
3. 真机验收时按 `docs/SOAK_CHECKLIST.md` 第 0–5 分钟路径，由未看过设计的新人执行一次：目标是不看任何外部说明，在 60 秒内完成 2 次收集（`docs/GDD.md:1003` 的未勾选验收项），并记录手柄射线在修复台标记上的 dwell/click 实际行为（待核）。
4. 本评审未修改 `meme-museum-xr` 仓库任何文件；所有结论来自上述本机文件与截图，临时复测产物在 `/tmp/mm-qa/`（仓库外）。

---

*评审输出：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/reviews/uiux_r3/meme-museum-xr-onboarding.md`。评分 7.8/10；问题 18 条（P1×4、P2×5、P3×9）；重写文案覆盖标题三版控制说明、画廊引导标签、P1 脚本与三类谜题提示、错误台词、证书/终章/分享卡。*
