# SlideSpace 空间课件 · PICO Space Program 决赛 3 分钟故事路演套件（用户故事版）

> 赛事：PICO Space Program 2026 中国区线下决赛路演（北京，2026-12-26），时长 **3 分钟**，评分口径 **创新 25 / 视觉 15 / 交互 15 / 功能 25 / 完成度 10 / 路演 10**；准入硬门槛：多窗口、连续 30 分钟无崩溃/卡死/数据丢失；开源与二次开发有加分。
>
> 本件是**故事驱动版**路演套件：以一位原创虚构讲师「林知夏」的周三一天为主线，把 SlideSpace v1.0 已交付的真实功能串成可感知的一天。所有功能、键位、数字、素材路径均来自 `/Users/ln/Developer/Personal/slidespace-xr` 仓库（README、`docs/SPEC.md`、`docs/ROADSHOW.md`、`docs/KEY_MAPPING.md`、`docs/SOAK_CHECKLIST.md`、`store/`），与仓库自带的功能证据版 `docs/ROADSHOW.md` 互为表里：本件负责「怎么讲成一个人的一天」，证据映射与 10 问的技术底稿以仓库 ROADSHOW 第 3/4 节为准。
>
> **叙事红线（上台前全员读一遍）**
> 1. 故事人物是**原创典型用户画像**，不是具名真实访谈对象；不谎称做过用户访谈。
> 2. 现场主路径是 **PICO Space Pro 真机 + 蓝牙键盘**（键盘通道与凝视/手柄分发同一状态机，不是另一个演示版本）；手柄/凝视环节只在彩排验收后加入。
> 3. `store/screens/real-*.png` 是 Roborazzi/Robolectric 在 JVM 渲染的**真实 Compose 界面树帧**，`store/detail-*.jpg`、`poster` 是这些真实帧的 Pillow 合成图——**不是设备实拍截图**；任何时候切到这些图，口播必须说「这是我们用真实界面树渲染的帧」，不得冒充实拍。
> 4. 真机 30 分钟 R1–R6 soak 报告未产生前，只展示确定性 45 分钟 JVM 浸泡 `SoakSimulationTest` 与真机清单，不声称「已在真机跑过 30 分钟」。
> 5. 不声称支持 PPTX 导入、云同步、AI 字幕；`C` 键当前路由 `NONE`。
> 6. 全程不引用任何第三方影视、游戏、小说的 IP 名称或设定；人物、样片、文案、图标、素材全部原创。

---

## 0. 故事设定：林知夏的周三

**人物（原创画像）**：林知夏，29 岁，高校新闻传播学院讲师，教《空间叙事与演示设计》，每周三上午两节课。她不是工程师，习惯用常用演示软件把课件导出成 PDF；她的课件里有 24 页的《空间课件评审稿-v3》、18 页的《Q4 产品路演》，以及一份给学生体验的 11 页原创双语样片《10 分钟学会空间课件》。她的痛点是所有讲课人的共同处境：**一只手翻页、一只手找备注，眼睛还要瞟计时器；投影、讲稿、时钟是三个互相打架的屏幕。**

**一天三幕（与 3 分钟节拍一一对应）**

| 故事时间 | 林知夏在做什么 | 对应产品能力 | 脚本时间码 |
| --- | --- | --- | --- |
| 07:40 清晨备课 | 把课件 PDF 放进 PICO，书架里最近三份课件一键续播；教室网络差，她开飞行模式也不慌 | SAF/分享导入、SHA-256 私有库去重、S13 最近书架/续播、零权限无 INTERNET | 0:00–0:48 |
| 09:00 课堂 | W1 观众窗投出纯白 16:9 画布；键盘/手柄/凝视都能翻页；激光和聚光把全班目光带到第 4 页；提问间隙一键白纱，遮屏中照样翻页 | 四通道等价翻页、三色激光、可调聚光、S10 白纱 | 0:48–1:56 |
| 09:40 演讲者台 | W2 演讲者窗：备注自动保存、单页计时超时提醒、K 书签标记回看页、缩略图跳页 | W2 全要素、备注原子落盘、dwell 计时、S11 书签 | 1:56–2:22 |
| 10:30 课后 | 回书架（后台会话不丢）、删除一份旧稿要二次确认；下午有留学生课，一键切 English | S13 GoHome/删除确认、zh/en 即时双语、设置子窗 | 2:22–2:42 |
| 舞台收束 | 她的一天被一个开源、离线、零权限的小应用接住 | 工程证据、MIT、271 测试、45 分钟浸泡、诚实边界 | 2:42–3:00 |

**舞台配置（建议）**：舞台大屏放 8 页 pitch 幻灯片（第 3 节）；PICO Space Pro 画面通过现场投屏/采集上大屏，与幻灯片由控场切换。主讲人 A 负责讲故事与操作（首选蓝牙键盘，手柄备用）；控场 B 负责切幻灯片、盯投屏、计时、递设备、执行兜底。若决赛规则要求主讲人全程佩戴头显，则 A 戴机操作、B 在侧台用键盘？——注意：蓝牙键盘需与头显同空间或由 A 手持；**最稳编排是 A 佩戴头显、手持蓝牙键盘（或键盘放在讲台伸手可及处），B 管幻灯片与兜底图片**。彩排时按现场设备实际形态定死一种，不要台上临时换。

---

## 1. 三分钟逐秒脚本（0:00–3:00，讲稿 + 同步画面/操作）

> 口播按中文路演语速约 4 字/秒设计，操作与口播重叠进行；每个节拍标注字数与建议时长。`【真机】`=现场设备实时操作；`【帧】`=切到仓库真实渲染帧/合成图；`【幻灯片】`=舞台 pitch 页 S1–S8。
> 总时间轴：B1 0:00–0:12 ｜ B2 0:12–0:26 ｜ B3 0:26–0:48 ｜ B4 0:48–1:12 ｜ B5 1:12–1:36 ｜ B6 1:36–1:56 ｜ B7 1:56–2:22 ｜ B8 2:22–2:34 ｜ B9 2:34–2:42 ｜ B10 2:42–2:52 ｜ B11 2:52–3:00。

### B1 ｜ 0:00–0:12（12 秒）｜ 冷开场：林老师的 07:40

- **故事时刻**：全场暗下又亮起，大屏是 S1 封面（品牌青图标 +「空间课件 SlideSpace」+ 一行「林知夏的周三」）。A 站在讲台光里，不急于自我介绍，先讲故事。
- **口播逐字稿**（约 47 字，开场留 1 秒静场，语速放慢）：
  > 「早上七点四十，讲师林知夏把二十四页课件放进 PICO。过去上课，她要同时应付三样东西：投影、讲稿、计时器。」
- **同步画面/操作**：
  1. 0:00–0:03 大屏 S1，A 开口；舞台灯光聚焦 A。
  2. 0:03–0:12 控场把大屏底图缓慢推到 `store/poster-2560x1440.jpg`（双窗开讲 hero 图）的左半标题区，或保持 S1。
  3. A 的手放在键盘上但**先不操作**——钩子先于演示。
- **幻灯片**：S1。
- **素材路径**：`/Users/ln/Developer/Personal/slidespace-xr/store/icon-1024.png`；`/Users/ln/Developer/Personal/slidespace-xr/store/square-poster-1024.jpg`；`/Users/ln/Developer/Personal/slidespace-xr/store/poster-2560x1440.jpg`。

### B2 ｜ 0:12–0:26（14 秒）｜ 痛点与答案：两个空间

- **故事时刻**：点破「三个屏幕的割裂」，亮出产品核心构想——不是把 PDF 塞进头显，而是给观众和演讲者各造一个空间表面。
- **口播逐字稿**（约 62 字）：
  > 「一只手翻页，一只手找备注，眼睛还得瞟计时。SlideSpace 把它分成两个空间：观众窗是给全场的纯白 16:9 画布；演讲者窗只属于她——备注、计时、缩略图，都在手边。」
- **同步画面/操作**：
  1. 0:12 控场切 S2（痛点+双窗概念，主图 `detail-2.jpg` 中「三个空间表面协同」示意：W1 1280×720 ↔ W2 1000×760 + Settings 380dp）。
  2. A 用手指向大屏图中 W1/W2 两个框（若戴头显则用手柄射线在投屏画面上点，或只做手势）。
  3. 0:24 控场准备切 PICO 实时投屏；A 确认键盘焦点在 SlideSpace 首页。
- **幻灯片**：S2。
- **素材路径**：`/Users/ln/Developer/Personal/slidespace-xr/store/detail-2.jpg`（badge 02，2560×1440）；纯帧 `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-audience-zh.png`。

### B3 ｜ 0:26–0:48（22 秒）｜ 第一幕·清晨：导入与书架【真机操作 1】

- **故事时刻**：林知夏打开应用，看到自己的课件库；现场第一次出现真机实时画面。
- **口播逐字稿**（约 92 字，操作声与口播并行）：
  > 「七点五十，她打开 SlideSpace：内置十一页原创双语样片，一键开讲；自己的 PDF 经系统文件选择器导入，复制进私有目录、按内容哈希去重，同一个文件导三次只存一份。应用零权限、没有网络，飞行模式下完整流程一步不少。首页书架排着她最近的课件，点开就回到上次那一页。」
- **同步画面/操作**：
  1. 0:26–0:28 控场切到 **PICO 实时投屏**：真机 W1 首页（空库/有库态以设备实际为准；赛前已导入样片则显示书架）。
  2. 0:28–0:33 【真机】A 按 `Tab` 把焦点移到「打开原创样片《10 分钟学会空间课件》」卡片（或手柄射线点样片卡），按 `Enter`/扳机打开；画面进入 W1 第 1/11 页。预期：纯白 16:9 画布、底部玻璃控制胶囊、页码「第 1/11 页」。
  3. 0:33–0:40 控场切 S3（`detail-1.jpg` 书架合成图）讲三行书架与哈希库；A 的真机停在样片第 1 页待命。
  4. 0:40–0:48 【帧/真机】若赛前已开飞行模式，A 抬手示意头显快捷设置或由 B 展示飞行模式状态（不离开演示流程）；口播落到「续播」。
- **幻灯片**：S3。
- **素材路径**：`/Users/ln/Developer/Personal/slidespace-xr/store/detail-1.jpg`（badge 01 书架首页）；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-home-library-zh.png`（2560×1440 三行书架纯帧）；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-resume-zh.png`（续播卡）；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-home-zh.png`（空库首页）。
- **兜底要点**：若真机首页不是书架态（设备上未导入过），不影响——样片卡永远在；书架故事用 S3 的 `detail-1.jpg` 讲，口播用「这是我们真实界面树渲染的书架帧」。

### B4 ｜ 0:48–1:12（24 秒）｜ 第二幕·课堂：四通道等价翻页【真机操作 2】

- **故事时刻**：09:00 上课，林知夏翻页；强调「四种输入、同一个内核」，这是交互分（15）与创新分（25）的核心证据。
- **口播逐字稿**（约 88 字）：
  > 「上课了。翻页有四条等价通道：注视捏合、手柄射线扳机、触屏，还有她最顺手的蓝牙键盘——它们分发同一个意图，经过同一个纯 Kotlin 状态机。我现在用键盘连翻：一、二、三、四；`Home` 回第一页，`End` 到最后一页。页码永远单调，观众窗和演讲者窗永远一致。」
- **同步画面/操作（秒级 cue 见第 2 节表）**：
  1. 0:48–0:50 切回 PICO 投屏 W1。
  2. 0:50–0:58 【真机】A 连按 `→` 四次（每次间隔约 1 秒，让大屏观众看清页码 1→5）；可再按一次 `Space`。
  3. 0:58–1:02 【真机】按 `Home` → 第 1/11 页；按 `End` → 第 11/11 页。
  4. 1:02–1:08 【真机】按 `→` 或 `←` 回到第 4 页（激光演示的目标页，样片第 4 页正是「三个空间表面协同」）。
  5. 1:08–1:12 控场切 S4（`detail-2.jpg`）；A 补一句「所有可点目标不小于 60dp，还有分级触觉」。
- **幻灯片**：S4。
- **素材路径**：`/Users/ln/Developer/Personal/slidespace-xr/store/detail-2.jpg`；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-audience-zh.png`（左上角可见 Home 按钮）；键位底稿 `/Users/ln/Developer/Personal/slidespace-xr/docs/KEY_MAPPING.md`。
- **证据口径**：`SlideControllerTest` 30 例、`SlideKeyRouterTest` 15 例、`PointerMathTest` 11 例；19 条键位路由冻结。

### B5 ｜ 1:12–1:36（24 秒）｜ 注意力工具：三色激光与聚光【真机操作 3】

- **故事时刻**：讲到架构图关键处，林知夏用激光点住坐标；再用聚光圈住一组数据。视觉分（15）的主战场。
- **口播逐字稿**（约 90 字）：
  > 「讲到这张空间架构图，她调出激光：品牌青、暖红、琥珀三色，十二 dp 柔光晕加两 dp 实芯，按住全亮，松手三秒淡出。我按住 `L` 加方向键移动光点——也可以用手柄按住扳机拖。再开聚光灯，半径在画布宽百分之八到二十五之间调，圈外用浅白玻璃压暗——注意，全程没有黑纱、没有黑边。」
- **同步画面/操作**：
  1. 1:12–1:15 控场切 S5（三格图：激光帧 + 聚光帧 + 白纱帧），随后切回真机投屏。
  2. 1:15–1:24 【真机】A 按住 `L` 不放，点按 `↑/↓/←/→` 把青色激光移到第 4 页架构图的 W1/W2 框附近（步长 0.02；按住 `Shift` 为 0.08 粗调）；松开 `L`，光点保留并淡出。
  3. 1:24–1:30 【真机】按 `O` 切换工具/或点控制条激光色按钮切到暖红 `#D24B5E`，再移动一次；若键盘切色不便，用手柄射线点控制条三色圆点（彩排过）。
  4. 1:30–1:36 【真机/帧】点控制条聚光按钮（或设置里调半径）展示聚光圈；若现场聚光拖动不稳，立即切 `real-spotlight-r014.png` 帧并口播「聚光半径 14% 的像素门帧」。
- **幻灯片**：S5。
- **素材路径**：`/Users/ln/Developer/Personal/slidespace-xr/store/detail-4.jpg`（badge 04 激光与聚光）；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-laser-center-cyan.png`、`real-laser-center-red.png`、`real-laser-topright-amber.png`（15 帧角点×三色像素门）；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-spotlight-r014.png`、`real-spotlight-r025.png`。
- **证据口径**：`LaserCanvasScreenshotTest` 15 帧精确颜色断言；`SpotlightCanvasScreenshotTest` ρ=0.14/0.25 断言 EvenOdd 压暗、近黑像素 <1%。

### B6 ｜ 1:36–1:56（20 秒）｜ 课堂插曲：白纱遮屏，遮屏也能翻页【真机操作 4】

- **故事时刻**：学生开始讨论，林知夏一键把课件洗成纯白，把注意力从屏幕移开；她担心遮屏后没法翻页——产品证明事件穿透。
- **口播逐字稿**（约 78 字）：
  > 「讨论时间到。她按 `B`，一层纯白纱盖住画布，底层文字洗到不可读，但空间还是亮的——这不是黑幕。关键是，遮罩不挡操作：我在白纱上按右方向键，页码照样前进。再按 `B` 恢复。第一次使用会有一张强光提示卡，确认一次就记住。」
- **同步画面/操作**：
  1. 1:36–1:39 【真机】A 按 `B` → W1 覆盖纯白纱（**赛前彩排时已确认过风险卡**，`veilRiskAcknowledged=true` 已持久化，现场应直接出白纱 + 下方非交互提示胶囊；若现场首次弹风险卡，见兜底 F4）。
  2. 1:39–1:46 【真机】白纱状态下连按 `→` 两次，投屏上页码单调前进（如第 4→5→6 页），白纱保持。
  3. 1:46–1:50 【真机】再按 `B` 关闭白纱，回到清晰页面。
  4. 1:50–1:56 控场切 S5 白纱格或 `real-window-audience-veil-zh.png`；A 顺势按 `P` 准备开演讲者窗（衔接 B7）。
- **幻灯片**：S5（白纱格）。
- **素材路径**：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-audience-veil-zh.png`（已确认态 2560×1440）；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-veil-risk-zh.png`（首次风险卡）。
- **证据口径**：`BlankVeilScreenshotTest` 成对帧近黑=0；`SlideControllerTest.flipWhileVeilActiveStillAdvancesAndRenders`；`SlideKeyRouterTest.bKeyRoutesToToggleBlankVeil…`。

### B7 ｜ 1:56–2:22（26 秒）｜ 第三幕·演讲者台：备注、计时、书签【真机操作 5】

- **故事时刻**：09:40，林知夏的「私人讲台」展开；这是功能分（25）与交互分（15）最密的 26 秒。赛前已在样片第 6 页备好三行演示备注并落盘、预置第 2/5 页书签（见第 4 节赛前预置），现场做「新增书签→面板→跳页」的活动作。
- **口播逐字稿**（约 104 字，节奏稍快但清晰）：
  > 「按 `P`，第二个窗口打开：左边是当前页大图和下一页预览，右边是备注——这几行讲稿停笔五百毫秒就自动原子落盘，`Ctrl+S` 立刻存，强制退出也不丢。计时卡盯着每页六十秒，超时数字变红、还会轻轻震一下。我按 `K` 给当前第六页加书签；打开列表，第二、第五、第六页三行都在，点第五页直接跳过去。底部缩略图条，点哪页到哪页。关掉演讲窗，放映不受影响。」
  >
  > （现场书签集合 = 赛前预置第 2/5 页 + 当场 K 标记第 6 页，与这句口播严格一致；`detail-3.jpg` 与 `real-window-presenter-bookmarks-zh.png` 营销帧里的第 2/5/8 页是截图夹具状态，只作兜底图，口播不引用其页码。）
- **同步画面/操作**：
  1. 1:56–1:59 【真机】A 按 `P` → W2 演讲者窗出现（1000×760 dp）：当前页、下一页预览、备注编辑器（已预填「开场先用 30 秒说明今天的三个问题……」三行，右下角「已保存 · 时间」）、计时卡 00:42/目标 60s、缩略图条。
  2. 1:59–2:05 【真机】A 用手指/射线点一下备注区（或直接展示已保存备注）；按 `T` 暂停/继续计时、`R` 重置（计时卡数字响应）。
  3. 2:05–2:09 【真机】在当前页（赛前翻到第 6 页）按 `K` → W2 标题栏书签按钮变为 BrandInk 实底白 glyph；缩略图当前页右上角出现书签圆标；书签列表按钮角标数字 +1。
  4. 2:09–2:15 【真机】B 或 A 用手柄射线点 W2 标题栏书签列表按钮（键盘兜底：`Tab` 移焦到该按钮 + `Enter`）→ 380dp 玻璃面板列出书签行（预置第 2/5 页 + 刚加的第 6 页；营销帧为第 2/5/8 页三行）。
  5. 2:15–2:19 【真机】射线/`Tab`+`Enter` 点其中一行（如「书签 · 第 5 页」）→ 面板关闭、W1/W2 同时跳到第 5 页；展示缩略图第 2/5 页角标。
  6. 2:19–2:22 【真机】按 `Esc`（若面板仍开则先关面板）；控场切 S6。
- **幻灯片**：S6。
- **素材路径**：`/Users/ln/Developer/Personal/slidespace-xr/store/detail-3.jpg`（badge 03 W2 整图：备注已保存 13:40、00:42/目标 60s、书签计数角标 3、缩略图 2/5 角标）；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-presenter-bookmarks-zh.png`（2000×1520 面板三行）；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-leaf-bookmark-panel-zh.png`（840×1120）；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-leaf-timer-overtime-zh.png`（超时变红）；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-notes-saved-zh.png`；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-thumb-strip-zh.png`。
- **证据口径**：`NotesStoreTest` 7 例、`DwellTimerTest` 7 例、`BookmarkPanelScreenshotTest`、`SlideControllerTest.toggleBookmarkAtChangesArbitraryPageAndPersists`、`SlideKeyRouterTest.kKeyTogglesBookmarkRoute`。

### B8 ｜ 2:22–2:34（12 秒）｜ 第四幕·课后：回书架与删除确认【真机操作 6】

- **故事时刻**：下课回到首页，林知夏整理课件；删除旧稿时产品用一张确认卡拦住误操作——这是完成度与细节分。
- **口播逐字稿**（约 58 字）：
  > 「下课点左上角 Home，回到最近课件书架——后台的课件、页码、书签全都保留。删掉一份旧稿？先弹确认卡，课件名字出现两次；我们现场选取消，设备里的原文件永远不会被碰。」
- **同步画面/操作**：
  1. 2:22–2:25 【真机】A 用手柄射线点 W1 放映顶栏左上角原创 Home 按钮（无物理键；若射线不稳，切 S7 书架帧讲）→ 回到 HOME 书架（`GoHome` 只切相位，会话保留）。
  2. 2:25–2:30 【真机】射线点某行尾部 Trash（或 `Tab` 到 Trash + `Enter`）→ 全局确认卡：冷 10% 品牌墨 scrim（非黑）+ 居中玻璃卡，课件名两次；按 `Esc` 或点「取消」**不真删**。
  3. 2:30–2:34 【真机】确认卡关闭、回到书架；A 补一句「首页按方向键不会偷翻后台课件」（`deckActive` 门控）。
- **幻灯片**：S7（删除确认格）。
- **素材路径**：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-home-library-zh.png`；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-delete-deck-confirm-zh.png`；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-confirm-delete-deck-zh.png`（1120×920）。
- **证据口径**：`HomeLibraryScreenshotTest`、`ConfirmCardScreenshotTest`、`RelativeTimeFormatTest` 6 例、`SlideControllerTest.goHomeReturnsToHomePhaseButKeepsDeckSession`、`InteractionFocusGuardTest.s13…`。

### B9 ｜ 2:34–2:42（8 秒）｜ 下午的留学生课：一键 English【真机操作 7】

- **故事时刻**：林知夏下午有双语班；语言切换即时生效，不重启。
- **口播逐字稿**（约 34 字）：
  > 「下午是留学生课。设置里切到 English，两个窗口立刻全英文重组，不重启应用。」
- **同步画面/操作**：
  1. 2:34–2:36 【真机】A 按 `S` 开 380dp 设置子窗（或射线点齿轮）。
  2. 2:36–2:40 【真机】`Tab` 到 Language 的 `English` 分段 + `Enter`（或射线点）→ W1/W2/设置文案即时变英文；控场可切 `real-settings-en.png` 或让投屏保持真机。
  3. 2:40–2:42 【真机】按 `Esc` 关设置；A 把语言切回中文（赛前/赛后恢复，避免影响后续；若时间紧可留 English 收尾，S8 用中文幻灯片不受影响）。
- **幻灯片**：S7（双语格，`detail-5.jpg` zh/en 成对）。
- **素材路径**：`/Users/ln/Developer/Personal/slidespace-xr/store/detail-5.jpg`（badge 05 设置 zh/en 成对）；`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-settings-en.png`、`real-leaf-settings-en.png`。
- **证据口径**：`I18nParityTest` 3 例锁 zh/en 键集合与占位符；语言切换走 StateFlow 重组，Activity `configChanges` 不重建。

### B10 ｜ 2:42–2:52（10 秒）｜ 证据：这不是概念片

- **故事时刻**：从故事切到工程可信度，直接回应评委对完成度（10）与功能（25）的疑虑。
- **口播逐字稿**（约 52 字）：
  > 「这个故事背后是完整交付：271 个 JVM 测试、51 个测试类全绿；45 分钟双种子确定性浸泡，三次强制重启、损坏恢复都演练过；148 个文件空间 lint 零错误；MIT 开源。真机三十分钟浸泡清单已备好，决赛前我会在 Space Pro 上跑完归档。」
- **同步画面/操作**：
  1. 2:42 控场切 S8（证据页：测试数字 + CI + 物料 + 仓库二维码/地址）。
  2. 2:42–2:50 A 口播；B 在侧台把预先跑好的终端 `BUILD SUCCESSFUL` 画面（赛前复跑 `./gradlew --offline testDebugUnitTest` 后截图/或终端窗口）备好，若评委席有大屏副屏可切；**不在台上现场跑测试**（分钟级耗时不可控）。
  3. 2:50–2:52 A 指向 S8 仓库地址。
- **幻灯片**：S8。
- **素材路径**：`/Users/ln/Developer/Personal/slidespace-xr/docs/SPEC.md`（§8 证据）；`/Users/ln/Developer/Personal/slidespace-xr/docs/SOAK_CHECKLIST.md`（R1–R6 协议）；`/Users/ln/Developer/Personal/slidespace-xr/store/icon-1024.png`；`/Users/ln/Developer/Personal/slidespace-xr/store/poster-2560x1440.jpg`。
- **诚实口径**：真机 soak 是「待执行/决赛前完成」，不把 JVM 帧说成真机截图（见红线 3/4 与第 6 节 Q2/Q5）。

### B11 ｜ 2:52–3:00（8 秒）｜ 收尾：两个窗口，接住一个人的一天

- **故事时刻**：回到林知夏，落产品主张与致谢；留 1–2 秒掌声窗口。
- **口播逐字稿**（约 36 字）：
  > 「林知夏的一天，被两个窗口接住了。空间课件 SlideSpace——开源、离线、零权限，为每一位站着讲课的人而做。谢谢评委。」
- **同步画面/操作**：
  1. 2:52 控场切 S1 或 S8 结尾态（图标 + 主张 + 仓库地址 +「谢谢」）。
  2. 2:56 A 摘下/扶稳头显（若佩戴），面向评委鞠躬/致意；B 停止投屏录制但保持画面。
  3. 3:00 计时结束；进入评委提问环节（第 5 节 Q&A 备用）。
- **幻灯片**：S1/S8 结尾。
- **素材路径**：`/Users/ln/Developer/Personal/slidespace-xr/store/square-poster-1024.jpg`（含「PICO Space Program 参赛作品 · MIT 开源 · 零权限」chip，适合结尾页）。

---

## 2. 演示主路径秒级操作 cue 表（0:26–2:42，主讲 A 与控场 B 共用）

> 彩排时把这张表打印成 A4 放在讲台；每个 cue 都有「预期画面」，A 做完一个动作余光核对预期，不符立即按第 4 节兜底。键盘键位与 `/Users/ln/Developer/Personal/slidespace-xr/docs/KEY_MAPPING.md` 完全一致。

| 时间 | A 操作（首选键盘） | 预期画面 | B / 控场 |
| --- | --- | --- | --- |
| 0:26–0:28 | 确认 SlideSpace 在 W1 首页、键盘焦点在窗口 | 首页有深青「打开 PDF 课件」主按钮与原创样片卡 | 切 PICO 实时投屏 |
| 0:28–0:33 | `Tab` 移焦样片卡 → `Enter` | 进入 W1，第 1/11 页纯白画布，控制胶囊可见 | 保持投屏 |
| 0:33–0:40 | 手离键盘，口述书架 | 真机停第 1 页 | 切 S3 `detail-1.jpg` |
| 0:40–0:48 | 示意飞行模式（赛前已开） | 无网络状态下应用正常 | 切回投屏待命 |
| 0:48–0:50 | 手放回键盘 | W1 第 1 页 | 切投屏 |
| 0:50–0:58 | `→` ×4（每秒一下） | 页码 1→5，每次有翻页触觉（若开） | 数页码，确认投屏不卡 |
| 0:58–1:02 | `Home`；`End` | 第 1/11 → 第 11/11 | 盯页码 |
| 1:02–1:08 | `→` ×7 或按到第 4 页（也可 `Home` 后 `→`×3） | 停在第 4 页「三个空间表面协同」 | 准备 S4 |
| 1:08–1:12 | 口述四通道 | 第 4 页 | 切 S4 |
| 1:12–1:15 | 按住 `L` | 进入激光工具，青色光点出现（瞄准 40% 强度） | 切 S5 后切回投屏 |
| 1:15–1:24 | 按住 `L` 时点方向键移动光点到架构图框附近；松 `L` | 光点移动、夹紧画布内；松手后 3 秒淡出 | 盯光点是否跟手 |
| 1:24–1:30 | `O` 切工具；手柄点红色激光色（或键盘流程） | 激光色切换/工具切换 | 若手柄无响应，提示 A 用帧兜底 |
| 1:30–1:36 | 点聚光工具按钮（手柄）或展示 `real-spotlight-r014.png` | 聚光圈出现，圈外浅白压暗、无纯黑 | 必要时切聚光帧 |
| 1:36–1:39 | 按 `B` | 纯白纱覆盖；已确认态无风险卡，底部有提示胶囊，控制条白纱按钮 BrandInk 选中 | 盯白纱是否全亮 |
| 1:39–1:46 | 白纱中 `→` ×2 | 页码前进（如 4→6），白纱不消失 | 这是关键证据镜头，确保投屏可见 |
| 1:46–1:50 | 再按 `B` | 白纱关闭，页面清晰 | — |
| 1:50–1:56 | 按 `P` | W2 演讲者窗打开（若窗口位置被系统记忆则在侧前方） | 切 S5 白纱格后准备 S6 |
| 1:56–2:05 | 展示预填备注；按 `T` 暂停/继续；`R` 重置 | 计时卡 00:42 类数字响应；备注「已保存」 | 切 S6 `detail-3.jpg` |
| 2:05–2:09 | 确认在第 6 页；按 `K` | 当前页书签选中态；标题栏书签按钮实底；角标 +1；缩略图角标 | 盯 W2 |
| 2:09–2:15 | 手柄点书签列表按钮（或 `Tab`+`Enter`） | 380dp 书签面板打开，列出 3 行 | 确保投屏能看清面板 |
| 2:15–2:19 | 点「第 5 页」行（或 `Tab`+`Enter`） | 面板关闭，双窗跳到第 5 页；缩略图角标可见 | — |
| 2:19–2:22 | 按 `Esc` | 无面板时走返回链（W2 保持或按设计） | 切 S6 停留 |
| 2:22–2:25 | 手柄点 W1 顶栏 Home 按钮 | 回到 HOME 书架；后台会话保留 | 切 S7 |
| 2:25–2:30 | 点行尾 Trash（或 `Tab`→Trash→`Enter`） | 删除确认卡出现，课件名两次，冷 scrim | 准备话术「我们选取消」 |
| 2:30–2:34 | 按 `Esc` 或点取消 | 确认卡关闭，回书架 | — |
| 2:34–2:36 | 按 `S` | 设置子窗打开（380dp） | 切 S7 双语格 |
| 2:36–2:40 | `Tab` 到 English → `Enter` | 两窗文案即时变英文 | 可切 `real-settings-en.png` |
| 2:40–2:42 | `Esc` 关设置；（可选）切回中文 | 设置关闭 | 切 S8 |
| 2:42–2:52 | 口述证据数字 | 大屏 S8 | 展示赛前测试终端截图 |
| 2:52–3:00 | 收尾金句、致意 | S1/S8 结尾 | 保持画面、停止计时 |

**时间弹性规则**：若某节拍超时，按「保故事链、砍操作」顺序压缩：先砍 B5 切色（只留青色激光+聚光帧）→ 再砍 B9 现场切语言（直接用 `detail-5.jpg` 双语成对图讲）→ 再砍 B8 真点 Trash（只展示确认卡帧 `real-audience-delete-deck-confirm-zh.png`）。**B3 开样片、B4 翻页、B6 白纱穿透、B7 书签面板**是四个不可砍的活证据点。

---

## 3. 八页幻灯片大纲（舞台 pitch deck，≤8 页）

> 制作规格：1920×1080（16:9）；底色用产品令牌 Paper1 `#F8FCFC`/冷白，主色品牌深青墨 `#0B534D`（主按钮/标题强调）、品牌青 `#12B5AC`（序号/激光）、语义红 `#D24B5E` 仅用于超时/删除；字体用系统中文黑体（如 PingFang SC / 思源黑体）+ 英文 Inter/系统无衬线；所有配图 **contain-fit 进玻璃画框，不拉伸、不裁切关键信息**；每张含课件界面的图在页脚标注「真实 Compose 界面树渲染帧 / 合成图，非设备截图」（真机投屏页除外）。每页备注里写对应脚本时间码。

### S1 ｜ 封面：林知夏的周三

- **标题**：空间课件 SlideSpace
- **副标题**：一个讲师的一天，与两个为演讲而生的空间窗口
- **要点**：
  - PICO Space Program 2026 中国区决赛 · 3 分钟真机路演
  - 纯白液态玻璃双窗 PDF 课件播放器 ｜ Kotlin + PICO Spatial SDK 6.3.4
  - MIT 开源 · 完全离线 · Manifest 零权限 · 中英双语
  - 仓库：`github.com/Boulea7/slidespace-xr`
- **配图来源路径**：
  - `/Users/ln/Developer/Personal/slidespace-xr/store/icon-1024.png`（1024×1024 R1001 三层图标正本，玻璃卡+激光眼+双翻页箭头）
  - `/Users/ln/Developer/Personal/slidespace-xr/store/square-poster-1024.jpg`（1024×1024 方海报，自带「PICO Space Program 参赛作品 · MIT 开源 · 零权限」chip，可直接做封面主视觉）
- **对应脚本**：B1（0:00–0:12），结尾 B11 复用。

### S2 ｜ 痛点：讲课被拆成三个屏幕

- **标题**：一只手翻页，一只手找备注，眼睛还要瞟计时
- **要点**：
  - 投影幕：只能翻页的课件；讲稿/备注：另一个应用或纸张，来回切换；计时器：怕超时，却顾不上看
  - 多数「VR 看 PDF」只是把手机/平板 PDF 投屏进头显——**观众有画面，演讲者没有工作台**
  - SlideSpace 的答案：W1 观众窗（1280×720 dp 纯白 16:9）+ W2 演讲者窗（1000×760 dp 当前页/下一页/备注/计时/缩略图）+ 380 dp 设置子窗，同一状态流驱动
- **配图来源路径**：
  - `/Users/ln/Developer/Personal/slidespace-xr/store/detail-2.jpg`（整图 badge 02；重点用左侧 W1 帧内「三个空间表面协同」框图：W1 Audience 1280×720、W2 Presenter 1000×760、Settings 380 dp）
  - `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-audience-zh.png`（2560×1440 W1 纯帧）
- **对应脚本**：B2（0:12–0:26）。

### S3 ｜ 第一幕 · 07:50：导入 PDF，回到课件首页

- **标题**：课件进私有库：SHA-256 去重，零权限，全离线
- **要点**：
  - 系统文件选择器（SAF）或系统分享（仅 `application/pdf`）打开；损坏/加密 PDF 给可执行中文引导，不崩溃
  - 64 KB 缓冲边复制边算 SHA-256，原子写入 `filesDir/slidespace/decks/<sha256>.pdf`；同字节重复导入只存一份；复制后不再访问原 URI
  - Manifest 零 `<uses-permission>`、无 `INTERNET`、无账号/统计/崩溃 SDK；飞行模式走完全流程
  - S13 最近课件书架：按最近打开排序，`{页数} 页 · {刚刚/N 分钟前/N 小时前/N 天前}`；重开提示「回到第 N 页？」，force-stop 位置不丢
  - 内置代码生成的 11 页中英双语原创样片《10 分钟学会空间课件》，内容哈希有测试锁定
- **配图来源路径**：
  - `/Users/ln/Developer/Personal/slidespace-xr/store/detail-1.jpg`（badge 01 主图：书架三行 + 三张能力卡 +「真实 Compose JVM 渲染 · 非设备截图」标注）
  - `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-home-library-zh.png`（2560×1440 书架纯帧）
  - `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-resume-zh.png`（续播卡）
- **对应脚本**：B3（0:26–0:48）。

### S4 ｜ 第二幕 · 09:00：四通道等价翻页，一个状态机

- **标题**：注视捏合 / 手柄射线 / 触屏 / 键盘，分发同一个意图
- **要点**：
  - 四条输入通道 → 同一组封闭 `SlideIntent` → 纯 Kotlin `SlideController` + 纯 reduce → 单一 `StateFlow`；W1/W2/设置同次重组，页码始终一致
  - 键盘全表：`→/Space/PageDown` 下一页、`←/PageUp` 上一页、`Home/End` 首末、`P` 演讲窗、`S` 设置、`T/R` 计时、`L+方向键` 激光、`O` 工具、`B` 白纱、`K` 书签、`Esc` 返回优先级
  - 手柄射线经 `LayoutCoordinates` 逆映射 + 纯数学 `PointerMath`（四角/中心/越界/null）；所有可点目标 ≥60 dp，有 `Role.Button` 与内容描述
  - 四档触觉 cue（翻页 32/220/12 ms 等），可开关、平台不支持时静默降级、不申请权限
- **配图来源路径**：
  - `/Users/ln/Developer/Personal/slidespace-xr/store/detail-2.jpg`（badge 02 整图，右侧三张卡：翻页跳转回首页 / 手柄射线与键盘同路 / 克制的触觉节拍）
  - `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-audience-zh.png`（顶栏 Home 按钮 + 控制胶囊）
  - 讲者备查（不上屏）：`/Users/ln/Developer/Personal/slidespace-xr/docs/KEY_MAPPING.md`
- **对应脚本**：B4（0:48–1:12）。

### S5 ｜ 注意力工具：三色激光、可调聚光、纯白纱

- **标题**：把全班的目光，带到同一页——而且全帧没有纯黑
- **要点**：
  - 三色激光：品牌青 `#12B5AC`、暖红 `#D24B5E`、琥珀 `#B97E1F`；12 dp 柔光晕 + 2 dp 实芯；瞄准 40%、按住全亮、松手 3 秒线性淡出（系统减动效时静止）
  - 聚光灯半径 = 画布宽 8%–25%（默认 14%，步长 1%）；EvenOdd 挖空 + 浅白玻璃（`#F4F6FA` 系）压暗圈外、圈内全亮加 1 dp 光环；**绝不用黑纱/黑遮罩**，截图像素门近黑占比 <1%
  - S10 白纱：`#D1FFFFFF` 纯白层 + 左上软渐变 + 1 dp 光边；覆盖层无 `clickable/pointerInput`，事件穿透，遮屏中两侧翻页热区照常翻页；首次强光风险卡确认后持久化
  - 15 个激光角点×三色帧做精确颜色像素断言；聚光 ρ=0.14/0.25 成对像素门；白纱成对帧 nearBlack=0
- **配图来源路径**（建议三格拼版）：
  - `/Users/ln/Developer/Personal/slidespace-xr/store/detail-4.jpg`（badge 04 激光与聚光整图）
  - 激光格：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-laser-center-cyan.png`、`real-laser-center-red.png`、`real-laser-topleft-amber.png`
  - 聚光格：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-spotlight-r014.png`、`real-spotlight-r025.png`
  - 白纱格：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-audience-veil-zh.png`、`real-audience-veil-risk-zh.png`
- **对应脚本**：B5（1:12–1:36）、B6（1:36–1:56）。

### S6 ｜ 第三幕 · 09:40：W2 演讲者窗——备注、计时、书签

- **标题**：第二个窗口，只装演讲者的从容
- **要点**：
  - 同次重组：当前页大图（第 N/11）、下一页预览、多行中英备注、dwell 计时卡、11 页缩略图条
  - 备注：停笔 500 ms 防抖写原子 JSON（临时文件 + fsync + rename），`Ctrl/Cmd+S` 立即存，`onStop` 强制 flush；`.bak` 备份、主备双坏隔离为 `.corrupt-<epoch>` 空启动不崩
  - 计时：单页目标 30–300 秒可调，暂停/重置；超时数字转 OvertimeRed 并显示「已超时 N 秒」+ 60/120/24 ms 触觉；逐页停留统计落盘
  - S11 书签：`K`/标题栏按钮切当前页；380 dp 玻璃面板按页序列出、整行 ≥60 dp 跳转、行尾独立删除、计数角标；缩略图 20 dp 品牌墨圆 + 12 dp 白书签角标不遮页码；`Esc` 先关面板
  - 关 W2 只置 `presenterOpen=false`，控制器、PDF 渲染器、位图缓存与 W1 全部存活
- **配图来源路径**：
  - `/Users/ln/Developer/Personal/slidespace-xr/store/detail-3.jpg`（badge 03 W2 整图：备注三行 +「已保存 13:40」、00:42/目标 60s、书签角标 3、缩略图第 2/5 页标记）
  - `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-presenter-bookmarks-zh.png`（2000×1520 面板三行不与缩略条重叠）
  - `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-leaf-bookmark-panel-zh.png`（840×1120）
  - `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-leaf-timer-overtime-zh.png`；`real-notes-saved-zh.png`；`real-thumb-strip-zh.png`
- **对应脚本**：B7（1:56–2:22）。

### S7 ｜ 课后与全球：书架闭环、删除确认、中英双语

- **标题**：回到书架，和明天的双语课堂
- **要点**：
  - S13 `GoHome` 纯 reduce 只切 `Phase.HOME`，保留 deck/当前页/书签/页面状态与 PdfRenderer；键桥 `deckActive` 门控四条翻页路由，首页按键不偷翻后台课件
  - 书架行 ≥60 dp 整行按钮（`Tab/方向键` 可达、`Enter` 打开），相对时间纯 JVM 分桶（刚刚/分钟/小时/天/MM-dd/yyyy-MM-dd，6 例固定时钟测试）
  - 删除走全局确认宿主：DeleteDeck 与 ClearAllData 共用 ConfirmCard，课件名出现两次、冷 10% BrandInk scrim（非黑）、`Esc` 取消；只删应用私有副本与索引，**设备原始文件永不修改/删除**
  - 380 dp 设置子窗：中英即时切换（不重建 Activity）、激光三色、聚光半径、计时目标、三档字号、高对比玻璃、减少动效、触觉开关、清除全部数据二次确认、关于（MIT/隐私/第三方/仓库）
  - 法律随包：`assets/legal/` 中英隐私政策、MIT、第三方声明；`PRIVACY.md` 中英
- **配图来源路径**：
  - `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-delete-deck-confirm-zh.png`（W1 全局确认宿主）
  - `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-confirm-delete-deck-zh.png`（1120×920 确认卡）
  - `/Users/ln/Developer/Personal/slidespace-xr/store/detail-5.jpg`（badge 05 设置 zh/en 成对）
  - `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-settings-en.png`；`real-legal-privacy-zh.png`
- **对应脚本**：B8（2:22–2:34）、B9（2:34–2:42）。

### S8 ｜ 证据与收尾：不是概念片

- **标题**：271 个测试 · 45 分钟浸泡 · MIT 开源
- **要点（左列数字，右列物料/仓库）**：
  - **完成度**：271 个 JVM 测试 / 51 个测试类 0 失败（2026-12-05 复跑口径）；CI 跑四门 Gradle 任务 + spatial-lint + Python 工具 53 测试 + 清单/资产/IP/泄漏门禁
  - **稳定性前置**：`SoakSimulationTest` 2700 tick（45 模拟分钟）双种子、生产控制器 + 真实 stores；翻页 ≥240、指针 ≥200、备注 ≥40、书签 ≥20、W2 开关 ≥30、语言切换 ≥9；三次 force-stop 重建、`.bak` 恢复、双坏隔离、48/16 MiB 缓存账本；双跑动作日志哈希一致
  - **视觉工程**：spatial-lint strict 148 文件 0 error/0 warning；资产台账 22/22；`store/screens/` 56 张 `real-*.png` 全部过尺寸/方差/近黑像素门；R1001 三层图标过官方 `make_icon --check` FAIL=0 WARN=0
  - **交付物**：release APK 约 24.6 MiB、仅 arm64-v8a、zipalign `-P 16` 与 16 KB ELF 对齐通过；MIT LICENSE + `THIRD_PARTY_NOTICES.md` + 中英 `PRIVACY.md`
  - **诚实边界**：真机凝视/捏合手感、SAF 提供者、复杂 PDF 性能/热/帧率与 30 分钟 R1–R6 soak（0 崩溃/0 ANR 门槛）由机主按 `docs/SOAK_CHECKLIST.md` 在 Space Pro 执行归档；P1 剩余 S02 图片/文件夹导入、S15 三步引导、S17 字幕整组隐藏无死键
  - 仓库与 Issue：`https://github.com/Boulea7/slidespace-xr`
- **配图来源路径**：
  - `/Users/ln/Developer/Personal/slidespace-xr/store/icon-1024.png`
  - `/Users/ln/Developer/Personal/slidespace-xr/store/poster-2560x1440.jpg`（hero 双窗开讲）
  - 赛前自备：终端 `./gradlew --offline testDebugUnitTest` 的 `BUILD SUCCESSFUL` 截图（建议存到 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/slidespace/evidence/`，该目录彩排时 `mkdir -p` 创建；不写入 slidespace 仓库）
  - 备查文档：`/Users/ln/Developer/Personal/slidespace-xr/docs/SPEC.md`、`/Users/ln/Developer/Personal/slidespace-xr/docs/SOAK_CHECKLIST.md`
- **对应脚本**：B10（2:42–2:52）、B11（2:52–3:00）。

---

## 4. 真机演示步骤与失败兜底（设备没反应时怎么办）

### 4.1 赛前准备（T-1 天与 T-30 分钟）

**T-1 天（机主本人执行，Agent 不代跑 adb、不佩戴设备）**

1. 按 `/Users/ln/Developer/Personal/slidespace-xr/docs/SOAK_CHECKLIST.md` 完成 R1–R6 至少一轮真机 30 分钟 soak，拿到 0 崩溃/0 ANR 记录；若时间不足，至少完成 R1（启动/首页/导入）、R2（W1 翻页四通道）、R3（W2 备注/计时/缩略）、R5（激光/聚光/白纱）、R6（force-stop/持久化）的演示路径彩排各 3 遍。
2. 安装与版本：用 `adb install -r app/build/outputs/apk/release/app-release-unsigned.apk`（或 debug）安装**与文档同版本**的 SlideSpace 1.0；记录 `adb shell pidof io.github.boulea7.slidespace` 起始 PID。
3. **预置演示状态（关键，决定现场节奏）**：
   - 冷启动 → 打开内置样片《10 分钟学会空间课件》（11 页，内容哈希确定性，备注/书签按课件 SHA 持久化，彩排输入后会留在设备上）。
   - 在第 6 页备注编辑器输入 B7 要用的三行备注（「开场先用 30 秒说明今天的三个问题。第一页：回顾上一节的关键结论，注意第 3 行的数据。结尾：回到主线，邀请提问。」），看到「已保存」。
   - 用 `K` 给第 2 页、第 5 页加书签（可在缩略图条/翻页到对应页按 K），使书签面板预置两行；现场再在第 6 页按 K 形成三行活动作。
   - 设置中确认：语言中文、激光默认品牌青、聚光默认 14%、计时目标 60s、字号标准、触觉开；**按一次 `B` 走完白纱首次风险卡「知道了，不再提示」**，使 `veilRiskAcknowledged=true` 持久化（现场按 B 直接出白纱）。
   - 翻到第 4 页（激光目标页）后退出到首页或保持会话；确认续播位置。
4. 外设与场地：蓝牙键盘充满电并与 Space Pro 配对（记住配对名，现场备用一把有线/另一把键盘）；两个手柄电量 ≥80%、完成配对与射线校准；头显电量 ≥80% 或接电；准备充电宝/线。
5. 投屏链路：提前与场地方确认大屏接收方式（PICO 系统投屏到现场接收端 / 采集卡 + Mac / 官方投屏软件），**在决赛会场同一网络/同一 HDMI 链路下实测一次**；若会场网络不可控，优先用采集卡/USB 录制或提前录好的真机视频。控场 Mac 离线备好第 5 节全部图片与录屏。
6. **录制兜底视频（合法且诚实）**：彩排时用设备录屏/采集卡按 B3–B9 节拍录 3 条素材：① 首页→开样片→连翻→Home/End（约 40s）；② 激光+聚光+白纱穿透（约 40s）；③ W2 备注/计时/K 书签/面板跳页/Home 书架/删除确认/English（约 60s）。文件存 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/slidespace/recordings/`（自行 `mkdir -p`），命名 `slide-space-demo-1-flip.mp4` 等；**这些是彩排真机录屏，可作兜底，但不得在正常路径冒充实时**。
7. 视觉兜底包：在控场 Mac 建离线文件夹，复制 `store/detail-1..5.jpg`、`poster-2560x1440.jpg`、`square-poster-1024.jpg`、`icon-1024.png` 与第 3 节各 S 页引用的 `store/screens/real-*.png`（建议整目录 `store/screens/` 离线可用）；用预览/幻灯片全屏打开，关闭通知与自动休眠。
8. 打印本文件第 2 节 cue 表与第 4.2 决策树各一份给 A/B。

**T-30 分钟（现场）**

- [ ] 头显开机、系统亮度调到中高、系统字号默认、勿扰/通知关闭；确认 PICO OS 电量与温度（不烫）。
- [ ] 蓝牙键盘连接测试：在任意输入框按几个键；`Tab` 焦点可见。
- [ ] 手柄射线在 W1 控制条上移动顺滑；扳机有反馈。
- [ ] 投屏到大屏成功，分辨率/方向正确，A 在头显里看到的 W1 与大屏一致；录屏软件待命。
- [ ] 打开 SlideSpace，确认首页/样片/预置备注与书签还在（重开后书签从 `bookmarks/<sha>.json` 恢复）；按一次 `→` 确认响应。
- [ ] 飞行模式按叙事需要开启（注意：若投屏依赖 Wi-Fi，**投屏链路与飞行模式二选一**——本应用演示不需要网络；若用 Wi-Fi 投屏则不开飞行模式，口播改为「应用本身零权限、无 INTERNET，即使断网也能跑」，并可在彩排录屏里展示飞行模式）。
- [ ] 控场 Mac 的 S1–S8 幻灯片、兜底图片集、兜底视频、测试终端截图全部离线打开；U 盘/云盘各一份备份。
- [ ] A 与 B 对表：3:00 总时长、四个不可砍证据点、超时压缩顺序。

### 4.2 现场主路径（与第 1 节脚本一致的操作清单）

1. A 开场讲故事（B1–B2），B 放 S1→S2。
2. B 切 PICO 投屏；A `Tab`+`Enter` 打开样片（B3）。
3. A 键盘连翻 + Home/End + 回到第 4 页（B4）。
4. A `L`+方向键激光、`O`/手柄切色、聚光（B5）。
5. A `B` 白纱 → 白纱中 `→` 翻页 → `B` 恢复（B6）。
6. A `P` 开 W2 → 展示备注/计时 → `K` 书签 → 手柄/Tab 开面板 → 跳页 → `Esc`（B7）。
7. A 手柄点 Home → Trash → 确认卡 → 取消/Esc（B8）。
8. A `S` → English → `Esc`（B9，可压缩为图片）。
9. B 切 S8，A 讲证据与收尾（B10–B11）。

### 4.3 失败分级兜底决策树（设备没反应时怎么办）

> 总原则：**不慌、不反复猛点、不道歉式解释**；A 用一句「我们正好看看它的降级/恢复设计」把事故转成叙事；B 在 10 秒内开始切兜底素材。每一级都有明确切换动作与话术。

**L0 — 单个输入通道失灵（键盘某键无响应 / 手柄射线不动 / 凝视不高亮）**

- 判定：应用画面正常、其他通道可用，仅一个通道无响应超过 3 秒。
- 处置：立即换等价通道——键盘不灵就用手柄射线点同一控件（翻页点画布左右 12% 热区或控制条箭头）；手柄不灵就用键盘快捷键；凝视捏合只在彩排验证过的环节使用。
- 现场动作：A 说「四条通道是等价的，我换手柄/键盘继续」；B 不切画面。
- 预防：赛前确认键盘电量/配对；`Space` 在按钮聚焦时会让位——若按 Space 不翻页，改按 `→`。

**L1 — 应用卡顿、白屏、窗口消失或某帧渲染慢（≤10 秒）**

- 判定：投屏画面冻结但头显系统仍响应；可能是复杂 PDF 渲染或空间窗口重排。
- 处置：
  1. 静默等待 5–10 秒（PDF 单线程渲染 + 字节缓存，首次打开大 PDF 有耗时；样片是确定性小 PDF，不应久卡）。
  2. 按键盘 `Esc` 一次（走返回链：面板→设置→W2→续播/首页），或按 PICO 系统 Home 键回桌面再从最近任务回到 SlideSpace。
  3. 蓝牙键盘重新连接/换备用键盘；用手柄射线点控制条。
  4. B 同时把大屏切到当前节拍对应的高清帧（如翻页节拍切 `real-window-audience-zh.png`），A 继续口播不中断。
- 话术：「渲染器在处理页面位图，它有 48 MiB 字节预算的 LRU 缓存；我们先看这张真实界面树帧。」

**L2 — 应用无响应 / 崩溃 / 闪退**

- 判定：头显弹出「应用无响应」或回到 PICO 桌面；投屏中断。
- 处置（按顺序，目标 20 秒内回到可讲状态）：
  1. A 在头显里点「等待」（若有 ANR 对话框）；若已退出，从 PICO 桌面/最近任务重新启动「空间课件 SlideSpace」。
  2. 重开后应用会出现**续播卡「回到第 N 页？」**——点确认回到原页；备注/书签/书架由原子 JSON 与 `.bak` 保护，force-stop/崩溃不丢（这正是 B10 证据的现场活证）。
  3. 若有调试连接且 B 在场，可用控场 Mac 执行（需赛前授权 adb）：`adb shell am force-stop io.github.boulea7.slidespace` 后 `adb shell am start -W -n io.github.boulea7.slidespace/.platform.SlideActivity`，并 `adb logcat -d | grep -E "FATAL EXCEPTION|ANR in io.github.boulea7.slidespace|SlideSpace" | tail -100` 留证。
  4. 重启后从 B3（开样片）或最近的稳定节拍继续；**跳过刚失败的操作**，用对应 `real-*.png` 帧补讲该功能。
  5. B 同步切到兜底视频第 1 条（翻页流程录屏）保持大屏有内容。
- 话术：「应用重启后会提示回到刚才那一页——我们的备注和书签是原子落盘的，崩溃也不丢数据。这也是我们 45 分钟浸泡里三次强制重启演练的同一条路径。」
- 赛后：按 `docs/SOAK_CHECKLIST.md` 采集 logcat/meminfo，记入真机报告；若为可复现崩溃，当晚修复并重新彩排。

**L3 — 投屏/大屏链路故障（头显与应用正常，大屏没画面或卡顿）**

- 判定：A 在头显里操作正常，但舞台大屏无 PICO 画面。
- 处置：
  1. B 立即把大屏切到**控场 Mac 的幻灯片**（S1–S8 本来就在），故事照讲；A 继续佩戴设备完成演示，评委可在 A 头显透视/或 B 用第二块屏？——若评委看不到头显画面，则由 B 按节拍切换**离线高清帧/彩排录屏**与 A 的操作解说同步。
  2. 尝试重连投屏（PICO 投屏重开/采集卡重插/换 HDMI），30 秒内不成功就不再纠缠。
  3. 若有彩排录屏，按当前节拍播放对应片段（B3–B9 三条），A 的口播与录屏画面同步，明确说「这是我们彩排时在真机上录的片段」。
- 话术：「现场投屏链路有点小状况，没关系——我们准备了彩排真机录屏和全套真实界面帧，故事不停。」

**L4 — 设备完全不可用（头显没电/死机/被占用/现场无 Space Pro）**

- 判定：头显无法启动或无法进入应用，短时间不能恢复。
- 处置：启动**零设备叙事版**（全程 3 分钟照讲，画面用离线物料）：
  1. B 按脚本节拍播放 S1–S8，其中功能页直接用 `store/detail-1..5.jpg` 与 `store/screens/` 关键帧全屏（第 3 节每页已列路径）；需要动态感时播放彩排录屏三条。
  2. A 的讲述从「我手里这台设备」改为「我们在 Space Pro 上的完整实现与彩排记录」，并主动、诚实说明：商店帧是真实 Compose 界面树的 JVM 渲染、录屏是彩排真机片段、30 分钟 soak 报告正在按清单归档。
  3. 把话题引向证据：可展示控场 Mac 上赛前跑好的 271 测试 `BUILD SUCCESSFUL` 终端截图/CI 页面、`docs/SPEC.md`、`docs/SOAK_CHECKLIST.md`。
  4. 若评委要求现场看代码/测试，B 可打开仓库 GitHub 页或本地仓库（`/Users/ln/Developer/Personal/slidespace-xr`）展示 `SlideController.kt`、`AndroidManifest.xml`（零权限）、测试目录。
- 话术：「今天设备临时无法上场，但这套产品的每一个界面帧都来自真实 Compose 代码、每一条行为都有测试锁定；我用 3 分钟把林老师的一天讲完，欢迎赛后到我们的展位用真机体验。」

**黄金 10 秒动作卡（贴在讲台）**

1. 停手、不连点；看画面属于哪一级（L0–L4）。
2. A 说一句过渡话（换通道 / 等渲染 / 重启续播 / 切录屏）。
3. B 10 秒内切：L0 不切；L1 切当前帧；L2 切录屏 1 + 协助重启；L3 切幻灯片/录屏；L4 切离线图集。
4. 恢复后从最近的稳定节拍继续，压缩后续可砍环节（见第 2 节弹性规则）。
5. 任何兜底素材出现时，口播标注其性质（真实渲染帧 / 彩排录屏），不把兜底说成实时真机。

### 4.4 兜底素材清单（全部本机已存在，路径已核对）

| 用途 | 绝对路径 |
| --- | --- |
| 封面/结尾主视觉 | `/Users/ln/Developer/Personal/slidespace-xr/store/square-poster-1024.jpg`、`/Users/ln/Developer/Personal/slidespace-xr/store/icon-1024.png` |
| 双窗 hero | `/Users/ln/Developer/Personal/slidespace-xr/store/poster-2560x1440.jpg` |
| 书架/导入（B3/B8） | `/Users/ln/Developer/Personal/slidespace-xr/store/detail-1.jpg`、`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-home-library-zh.png`、`real-audience-delete-deck-confirm-zh.png`、`real-confirm-delete-deck-zh.png`、`real-audience-resume-zh.png` |
| W1 翻页（B4） | `/Users/ln/Developer/Personal/slidespace-xr/store/detail-2.jpg`、`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-audience-zh.png`、`shell-audience-zh.png` |
| 激光/聚光/白纱（B5/B6） | `/Users/ln/Developer/Personal/slidespace-xr/store/detail-4.jpg`、`store/screens/real-laser-center-cyan.png`、`real-laser-center-red.png`、`real-spotlight-r014.png`、`real-spotlight-r025.png`、`real-window-audience-veil-zh.png`、`real-audience-veil-risk-zh.png` |
| W2 演讲者台（B7） | `/Users/ln/Developer/Personal/slidespace-xr/store/detail-3.jpg`、`store/screens/real-window-presenter-zh.png`、`real-window-presenter-bookmarks-zh.png`、`real-leaf-bookmark-panel-zh.png`、`real-leaf-timer-overtime-zh.png`、`real-notes-saved-zh.png`、`real-thumb-strip-zh.png` |
| 设置/双语/隐私（B9） | `/Users/ln/Developer/Personal/slidespace-xr/store/detail-5.jpg`、`store/screens/real-settings-zh.png`、`real-settings-en.png`、`real-leaf-settings-en.png`、`real-legal-privacy-zh.png` |
| 错误态（崩溃/损坏叙事备用） | `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-error-zh.png`、`real-audience-storage-error-zh.png` |
| 工程证据文档 | `/Users/ln/Developer/Personal/slidespace-xr/docs/SPEC.md`、`docs/ROADSHOW.md`、`docs/KEY_MAPPING.md`、`docs/SOAK_CHECKLIST.md`、`/Users/ln/Developer/Personal/slidespace-xr/PRIVACY.md` |
| 控场连接/显示排障参考（本 kit） | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/MAC_CONNECTION_TROUBLESHOOTING.md`、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/DOCK_AND_DISPLAY_GUIDE.md` |
| 彩排录屏/终端截图（赛前生成） | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/slidespace/recordings/`、`.../evidence/`（需 `mkdir -p`） |

---

## 5. 评委十个刁钻问题与回答（故事版）

> 回答原则：先直接给结论，再给可核对证据（文件/测试/数字），最后诚实边界。每题准备 20–35 秒口播版；括号内为可展示的物证。

**Q1（故事真实性）：你讲的林知夏是真实用户吗？做过用户访谈吗？一个编出来的人物，凭什么代表评委见过的真实需求？**
A：林知夏是我们基于讲课场景和产品完整使用链路构建的**原创典型用户画像**，不是具名访谈对象，这一点我如实说明。但她一天里的每个动作都对应已交付、有测试锁定的功能：导入去重、双窗分工、四通道翻页、激光聚光、备注计时、书签、书架续播、双语。我们没有把路演故事建立在虚构功能上——故事是包装，证据是代码。决赛前我们会按真机清单完成 30 分钟 soak，并找 3 位真实高校讲师做走查，把反馈补进报告。对评委来说，可核对的是仓库里 271 个测试和 56 张真实界面帧，而不是人物是否真实存在。

**Q2（真机与素材）：大屏上这些画面是 Space Pro 真机拍的吗？现在台上这台设备真的在跑你们的应用吗？**
A：分两类如实说。`store/screens/real-*.png` 是 Roborazzi + Robolectric 在 JVM 上渲染的**真实 Compose 界面树**，喂的是生产控制器状态和确定性样例数据，不是手绘 mock；`detail-*.jpg` 是把这些真实帧用 Pillow 加标题卡片合成的，图上也标注了「真实 Compose JVM 渲染 · 非设备截图」。今天主路径是 Space Pro 真机实时操作，用蓝牙键盘走的是和凝视、手柄完全相同的 `SlideIntent` 与状态机。真机佩戴手感和 30 分钟 soak 由机主按 `docs/SOAK_CHECKLIST.md` 执行，仓库里目前没有真机报告，我们不会把 JVM 验证说成真机验证；彩排录屏会作为兜底并明确标注。

**Q3（创新本质，25 分）：双窗口、激光笔、备注、计时器，PowerPoint 和任何演示软件都有。把它们放进 VR 窗口，创新到底在哪？**
A：创新不是把演示软件搬进头显，而是**为空间演讲重构信息分工**。第一，双窗不是两个屏幕的复制：W1 是给观众的 1280×720 纯白 16:9「观众窗」，W2 是只属于演讲者的 1000×760「演讲台」，当前页、下一页、备注、计时、缩略图在同一个 StateFlow 的同一次重组里更新，关 W2 不影响放映。第二，四条输入通道等价到同一个纯 Kotlin 状态机，凝视捏合、手柄射线、触屏、键盘不是四套实现，而是同一内核的四个适配器，这让「键盘兜底演示」和「真机空间交互」是同一条代码路径。第三，激光/聚光/白纱是为空间注意力重新设计的：三色像素锁定、EvenOdd 浅白玻璃聚光、指针穿透的白纱。多窗口是赛事基本要求，我们把它做成了从导入到课后书架的完整演讲闭环。

**Q4（零权限与数据来源）：零权限、无 INTERNET 是真的吗？老师的 PDF 怎么进设备？会不会是为了规避审核或藏功能？**
A：是真的，而且有源码级测试锁定：`AndroidManifest.xml` 没有任何 `<uses-permission>`，只有一个 `required=false` 的 `vr.headtracking` 特性声明；合并清单无 `INTERNET`，`ManifestContractTest` 会扫描。PDF 经系统 SAF 文件选择器或系统分享（只接受 `application/pdf`）获得**系统中介的一次性只读访问**，导入时立即把字节复制到应用私有目录 `filesDir/slidespace/decks/<sha256>.pdf`，之后不再访问原 URI；重复导入同字节命中同一副本。应用没有网络代码、账号、统计或崩溃 SDK。这不是规避审核，而是产品承诺：课件常含未公开的教学与评审材料，离线+零权限+数据私有是老师敢用的前提；隐私政策中英双语随包，`LegalAssetsTest` 锁定发布者与 URL 口径。

**Q5（完成度与稳定性，10 分 + 准入门槛）：赛事要求连续 30 分钟无崩溃，你们真机还没跑，凭什么说完成度高？现场崩了怎么办？**
A：我们把「完成度」拆成已验证和待真机两部分，不混为一谈。已验证的是完整可构建的产品：Kotlin + PICO Spatial SDK 6.3.4，271 个 JVM 测试/51 类全绿，release APK 约 24.6 MiB、arm64-v8a、过 16 KB 对齐，spatial-lint 148 文件 0 错误，CI 覆盖四门 Gradle 任务；还有 2700 tick、双种子、45 模拟分钟的确定性浸泡，覆盖翻页 ≥240、W2 开关 ≥30、三次 force-stop 重建、备注损坏的 `.bak` 恢复与双坏隔离，双跑日志哈希一致。待真机的是渲染耗时、PSS/热/帧率、fd 与 R1–R6 六轮 30 分钟采样，判据 0 崩溃/0 ANR，清单和命令都在 `SOAK_CHECKLIST.md`，决赛前由机主执行归档。现场兜底是分级的：单通道失灵换通道；卡顿等待或 Esc 回桌面重进，续播卡会回到原页且数据不丢；设备不可用有彩排真机录屏和全套真实帧。我们宁可如实标注边界，也不拿模拟浸泡冒充真机报告。

**Q6（白纱是不是黑屏遮丑）：按 B 把幻灯片全遮住，这和「黑屏暂停」有什么区别？第一次还弹风险确认，是不是说明功能有风险？**
A：区别在材质、亮度和事件。白纱是 `#D1FFFFFF` 的纯白液态玻璃层，加左上软渐变和 1 dp 品牌光边，覆盖后底层文字洗到不可读，但整帧明亮，截图像素门断言近黑占比 <1%、全帧无纯黑通道——它的用途是课堂讨论时把注意力从内容移开，又不像黑幕那样把空间压暗、破坏纯白玻璃的视觉语言。更关键的是工程口径：覆盖层根节点**不挂任何 clickable/pointerInput**，指针事件穿透到两侧 12% 翻页热区，所以白纱状态下按方向键页码照样前进，这个行为有 `SlideControllerTest.flipWhileVeilActiveStillAdvancesAndRenders` 锁定。首次风险卡提示的是「纯白高亮在暗光环境下可能刺眼」这一真实视觉安全点，确认后写入 `veilRiskAcknowledged` 持久化（schemaVersion 不变、旧配置缺键默认 false），之后只显示非交互提示胶囊。这是对用户负责的设计，不是遮丑。

**Q7（双窗隐私与投屏）：W2 里有演讲备注，在空间里会不会被观众或评委看到？现场投屏投的是哪个窗口？**
A：W1 和 W2 是两个独立空间表面：W1 是 Manifest 声明的 `MainPlanarWindow`（Planar，1280×720 dp），W2 是 `WindowContainer("presenter")`（1000×760 dp），可以在空间里分别摆放。现场编排是 W1 朝向观众/投屏源，W2 放在主讲人侧前方、只有 A 自己可见的位置；PICO 投屏与采集我们在彩排时确认投的是主观众窗。备注只写应用私有目录的原子 JSON，不上云、不联网。若现场投屏链路无法区分窗口，兜底方案是演示 W2 时把大屏切到我们的 W2 真实帧/录屏（本来就是演讲者视角），而实时投屏保持 W1。评委在提问环节如果想亲自看 W2，可以在展位用设备操作。

**Q8（架构与可维护性）：为什么把状态机写成不依赖 Android 的纯 Kotlin？这对比赛和开源意味着什么？**
A：这是刻意的架构纪律。`domain/` 层是纯 Kotlin、禁止任何 Android import，有 `DomainPurityTest` 扫描；`SlideController` 用封闭 `SlideIntent` + 纯 reduce 产生新状态，Android 的 KeyEvent、Compose 指针、PICO 空间容器都只是外层适配器。直接收益有三个：第一，271 个测试在 JVM 秒级跑完，路演前可以快速复跑；第二，45 分钟浸泡能用生产控制器 + 真实 stores + 确定性夹具在 JVM 复现三次 force-stop 和损坏恢复；第三，也是路演最实际的一点——**现场用蓝牙键盘演示的行为和真机凝视/手柄是同一条代码路径**，键盘兜底不是降级版演示。对开源而言，MIT 许可 + 清晰分层 + CI + 键位/规格文档，让高校和开发者可以把它接进自己的课件流程或二次开发，这也对应赛事的开源加分导向。

**Q9（商业化与可持续）：MIT 开源、无账号、无付费、零数据采集，团队靠什么持续维护？比赛之后这个项目还在吗？**
A：参赛阶段我们的目标是把「空间演讲闭环」做深做稳，并通过 Vibe Lab 与 PICO Store Early Access 触达教师和培训者；开源本身是分发和信任策略——教育场景对隐私和可定制敏感，MIT + 零权限 + 数据本地是差异化。可持续路径我们有克制的设想：面向院系/培训机构的机构版（批量课件库、统一配置、离线部署说明）、与课件导出工具链的协作、以及基于社区 Issue 的迭代；但 v1.0 明确不做云同步、账号和在线分享，因为那会动摇离线隐私的核心承诺。项目仓库是公开的、有 CI 和完整文档，后续 P1 三项（图片/文件夹导入、三步引导、字幕）已在 SPEC 排期。今天先交可核对的产品与工程证据，商业化是赛后按真实用户反馈决定的事，不在 3 分钟里画饼。

**Q10（广度与深度、为什么砍功能）：3 分钟展示了十几个功能，会不会每个都浅？为什么不支持 PPTX、不做 AI 字幕？是不是没做完？**
A：这十二个 P0 项不是功能清单堆砌，而是一条完整闭环：导入去重 → 私有库/续播 → W1 放映与四通道 → 激光聚光白纱 → W2 备注/计时/缩略 → 书签 → 书架/删除 → 设置/双语，每一项都有单元测试、截图像素门或接线守卫，深度由 271 个测试和 45 分钟浸泡证明。刻意不做的部分有明确切线：PPTX 解析（如 POI-Android）的体积、方法数和保真度未验证，强行塞入会威胁 30 分钟稳定性门槛，所以指引老师用常用演示软件「导出为 PDF」，宿主端转换只列二期评估、绝不把外部进程捆进 APK；图片多选/文件夹（S02）、三步引导（S15）、字幕（S17）在内核里可能预留了意图，但包内**无入口、无按钮、无死键**（字幕键 `C` 路由 `NONE` 不消费），按切线纪律整组隐藏。原 P1 六项中的白纱（S10）、书签（S11）、最近书架/GoHome/删除确认（S13）已在 12 月 5 日提前交付并补齐像素门帧。「不做什么」和「做了什么」同样有文档和测试可查，这是对赛事稳定性门槛负责。

---

## 6. 评分项 → 故事节拍 → 现场证据速查

| 评分项（权重） | 故事中的承载节拍 | 现场可指认的证据（仓库内已存在） | 路演动作 |
| --- | --- | --- | --- |
| 创新（25） | B2 双窗分工、B4 四通道同内核、B5 空间注意力工具、B3 零权限离线库 | `docs/SPEC.md` §1/§3/§4；`domain/` 纯内核 + `SlideController`；`LaserCanvas`/`SpotlightCanvas`/`BlankVeil`；SHA-256 私有库；`SoakSimulationTest` | 双窗同页同步、键盘即同一内核、激光/白纱活演示 |
| 视觉（15） | B1/S1 封面、B5 激光聚光白纱、S5/S8 物料 | 令牌 `tokens/SlideTokens.kt`；R1001 图标 `make_icon --check` FAIL=0；`store/detail-1..5.jpg`、`poster`；56 张 real 帧近黑 <1% 门；原创 Pillow 管线与 `ASSET_CREDITS.md` | 大屏白玻璃质感、无黑边；切激光/聚光/白纱帧 |
| 交互（15） | B4 四通道、B6 遮屏穿透、B7 书签面板、B8 书架焦点链 | `docs/KEY_MAPPING.md`；`SlideKeyRouterTest` 15 例/19 路由冻结；`ControllerRayMappingTest`；`InteractionFocusGuardTest`（S10/S11/S13 接线）；≥60dp 与无障碍描述；触觉桥测试 | 键盘全流程 + 手柄点面板/Home/Trash；K/B 快捷键 |
| 功能（25） | B3 导入/书架/续播、B7 备注/计时/缩略/书签、B9 双语/设置 | P0 十二项 + S10/S11/S13 交付表（SPEC §2）；`DeckImporterTest` 9、`NotesStoreTest` 7、`DwellTimerTest` 7、`BookmarkStore`/`ResumeStore`、缓存 48/16 MiB 账本 | 开样片、备注已保存、计时、K 书签面板跳页、English |
| 完成度（10） | B10 证据段、Q2/Q5 | 271 测试/51 类 0 失败；CI 四任务；APK 24.6 MiB/16KB 对齐；spatial-lint 148 文件 0/0；资产台账 22/22；MIT/PRIVACY/THIRD_PARTY；真机清单诚实待执行 | S8 数字 + 赛前测试截图；主动说真机计划 |
| 路演（10） | 全程故事线 + 本套件 | 本文件：逐秒脚本、8 页大纲、真机步骤与 L0–L4 兜底、10 问；仓库 `docs/ROADSHOW.md` 功能版；`SOAK_CHECKLIST.md` | 按 cue 表彩排 ≥3 遍并计时；A/B 分工 |

---

## 7. 上台前最终检查（一页纸）

- [ ] 本文件与 `/Users/ln/Developer/Personal/slidespace-xr/docs/ROADSHOW.md` 已读；A 能脱稿讲 B1/B2/B11 与四个不可砍证据点。
- [ ] 真机路径彩排 ≥3 遍且单遍 ≤2:55（留 5 秒余量）；四个压缩备选已练过。
- [ ] 预置备注（第 6 页三行）、书签（第 2/5 页）、白纱风险已确认、语言中文、计时 60s。
- [ ] 蓝牙键盘（主+备）、手柄（电量）、头显（电量/温度/亮度/勿扰）、充电线。
- [ ] 投屏链路在会场实测；采集/录屏待命；彩排录屏 3 条与离线图集在控场 Mac + U 盘双备份。
- [ ] S1–S8 幻灯片在控场 Mac 离线可放，图片路径在本机有效（若换机器，先把 `store/` 所需图片复制到幻灯片同目录并改链接）。
- [ ] 测试终端截图/CI 页面备好；仓库 URL 与 Issues 地址在 S8 可读。
- [ ] A/B 对表：3:00 结束；超时压缩顺序；L0–L4 兜底话术与切换责任人（B 负责切素材）。
- [ ] 红线复述：不把 JVM 帧说成真机截图；不声称真机 soak 已完成；不声称 PPTX/云/字幕已支持；不引用任何第三方 IP 名称。
- [ ] 提问环节：第 5 节 10 问各能 30 秒作答；被问倒时诚实记录「这个我们赛后用真机/数据验证」，不编数字。

---

*本套件由路演工作流生成，事实底稿全部位于 `/Users/ln/Developer/Personal/slidespace-xr`（README、`docs/SPEC.md`、`docs/ROADSHOW.md`、`docs/KEY_MAPPING.md`、`docs/SOAK_CHECKLIST.md`、`store/`）。若仓库在彩排后有新提交（测试数、帧、功能状态变化），以仓库最新 `docs/SPEC.md` 与 README 的验证状态为准，同步修订本文件数字。*
