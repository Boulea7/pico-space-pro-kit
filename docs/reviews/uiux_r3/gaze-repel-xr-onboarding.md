# 眼神退退退（Gaze Repel）首次使用与文案评审（uiux_r3）

- 评审日期：2026-12-04
- 评审对象根目录：`/Users/ln/Developer/Personal/gaze-repel-xr`（Kotlin + PICO Spatial SDK 6.3.4 空间眼手小游戏，版本 v0.1.0）
- 评审范围：首次使用链路——主菜单「三步上手」面板、没有眼动设备时的兜底提示、难度选择、每日挑战与挑战码入口的可发现性、中英双语文案自然度；依据 README、`i18n/GazeCopy.kt`、相关 UI/状态代码与 `store/screens/` 截图。
- 评审方式：只读本地文件与公开网页核验；未修改被评审仓库任何文件，未运行 adb，未推送。仓库内截图是 Roborazzi/Robolectric 在 JVM 上的真实 Compose 渲染帧，不是 PICO Space Pro 真机截图（`README.md:35,131,137` 已自认）。
- 引用约定：除 URL 外，路径均相对评审对象根目录并附行号；行号对应当前工作区（`git status` 显示 `README.md`、`state/GameApp.kt`、`ui/game/StageFx.kt` 有未提交修改，另有未跟踪测试与 `docs/SOAK_CHECKLIST.md`）。

## 一、总体评分：7.5 / 10

| 维度 | 评分 | 依据摘要 |
| --- | --- | --- |
| 首用链路完整性 | 8.5 | 主菜单信息分层完整；首局有真实事件驱动的三态教练并持久化（`core/CoachGuide.kt`、`ui/game/CoachOverlay.kt`）；每日挑战、挑战码闭环的入口与结算复制齐备 |
| 入口可发现性 | 7.5 | 每日挑战、挑战码两枚瓦片与难度/开始同屏首屏可见（`ui/home/HomeScreen.kt:239-260`；`store/screens/real-home-zh.png`）；但术语碰撞、弹窗缺「码从哪来」引导 |
| 兜底与输入适配 | 6.5 | 三条输入路径在代码层等价（`ui/game/BlobHitLayer.kt:30-39`）；但无眼动兜底只有一行静态绿字且单行锁死，局内教练文案默认「注视」，不随输入方式调整 |
| 文案自然度与中英一致 | 7.0 | 整体口语化、有品牌梗；存在「种子」技术词外露、难度说明单位缺失、暂停文案「帧循环」、占位示例码无效等硬伤 |
| 图标/视觉语义 | 6.5 | 界面完成度高、配色克制；但三步面板三枚图标与三步文案系统性错配（代码指派与放大截图双重核实，见 U01） |
| 无障碍与字号韧性 | 7.0 | 三档字号、降低透明度、减弱动态、音效/触觉开关齐全（`i18n/GazeCopy.kt:113-135`）；但首屏关键提示 `maxLines=1`，特大字号 1.32× 下会省略截断，且无大字号截图证据 |
| 工程与证据质量 | 9.0 | README 在 b4d90ed 基线称 132 个 JVM 用例 0 失败（`README.md:69`；评审期间落地的 18543ed 加入浸泡测试后同一行已更新为 138 个，见 U16），含教练 11 例、挑战码校验、每日日期种子固定向量与截图测试 |

**一句话结论**：完成度明显高于一般参赛作品——入口齐全、教练闭环、双语与无障碍设置到位；但「开箱即懂」还差一轮针对性修正：三步图标语义错配、挑战码占位示例是无效码、无眼动兜底过弱且教练只讲注视、「挑战/种子」术语混乱、若干文案与实际触发条件不一致。问题均为文案/图标/局部布局级，不涉及架构返工；完成本报告第五节文案替换与 U01/U02/U03 修正，并补一次真机首用走查后，预计可达 8.5 分以上。

## 二、评审证据清单（关键来源）

- 文案唯一事实源：`app/src/main/kotlin/io/github/boulea7/gazerepel/i18n/GazeCopy.kt`（中文实例 205-362 行，英文实例 364-521 行）。
- 主菜单布局：`app/src/main/kotlin/io/github/boulea7/gazerepel/ui/home/HomeScreen.kt`（难度 184-204 行；主/次按钮 207-235 行；每日/挑战瓦片 239-260、331-459 行；三步面板 267-307、461-496 行）。
- 挑战码弹窗：`ui/home/ChallengeCodeDialog.kt`；编解码/校验：`core/ChallengeCode.kt`。
- 首局教练：`core/CoachGuide.kt`、`ui/game/CoachOverlay.kt`；接线与 2.2s 自动完成：`ui/game/GameScreen.kt:95-109,263-285`。
- 结算卡挑战码条：`ui/game/SettlementCard.kt:206-272`；生产无条件传码：`ui/game/GameScreen.kt:332-339`。
- 输入命中层：`ui/game/BlobHitLayer.kt`（空间 hover 同时承载眼动与手柄射线，click 提交击退）。
- 截图证据：`store/screens/real-home-zh.png`、`real-home-en.png`、`real-home-daily-zh.png`、`real-challenge-dialog-zh.png`、`real-coach-LOCK_HINT-zh.png`、`real-coach-CHARGE_HINT-zh.png`、`real-coach-SUCCESS-zh.png`、`real-settlement-zh.png`、`real-daily-settlement-zh.png`、`real-share-card-challenge-zh.png`；截图宿主 `app/src/test/kotlin/io/github/boulea7/gazerepel/screenshot/StoreScreenScreenshotTest.kt`。
- 设计与验收口径：`docs/SPEC.md` §4.3（46-62 行）、§10（157-162 行）、§11（163-171 行）、§15.3（218-228 行，真机走查项未勾选）；`docs/ROADSHOW.md` §2.2（36-45 行）、§2.5（66-87 行）。
- 隐私联系渠道：`PRIVACY.md:44-50,60`；公开仓库 `https://github.com/Boulea7/gaze-repel-xr` 与 `https://github.com/Boulea7/gaze-repel-xr/issues` 于 2026-12-04 经 curl 核验均返回 HTTP 200，`gh repo view Boulea7/gaze-repel-xr` 返回 `visibility=PUBLIC`。

## 三、首次使用链路现状（按新用户旅程）

1. **启动落点**：LaunchActivity 进入 1120×680dp 主平面窗口（`app/src/main/AndroidManifest.xml` 的 `pico.spatial.windowcontainer.defaultsize=1120x680`），无首启权限弹窗——Manifest 不申请任何运行时权限，也不声明 `EYE_TRACKING/HAND_TRACKING`（`AndroidManifest.xml:9-11` 注释；`docs/SPEC.md:89`；`PRIVACY.md:20-24`）。眼动/手势由 PICO 系统映射为空间焦点与点击。
2. **主菜单首屏**（`store/screens/real-home-zh.png` 实测 2240×1360 渲染帧）：品牌行（原创加班团子矢量 + 「眼神退退退 / Gaze Repel」）→ 一句话玩法 tagline → 「选择难度」三段分段（默认「标准」选中，白色浮起胶囊 + 赤陶圆点，非仅靠颜色）→ 难度说明行 → 赤陶大按钮「开始一局」→ 「排行榜与成就」「设置」两枚玻璃按钮 → 并排两枚入口瓦片「每日挑战」（日期数字芯片 + `yyyy-MM-dd · 同日同种子，人人同一波`）与「挑战码约战」（`GR` 字芯片 + 「输入朋友的挑战码，打同一波团子」）→ 分隔线 → 「三步上手」三枚图标提示 → 绿色单行兜底「没有眼动也能玩：手柄射线指向 + 扳机完整兜底」。代码注释与 `store/README.md:198,211` 均称标准字号下整屏无滚动可见；截图与代码一致。
3. **语言切换**：主面板内没有语言按钮；切换在独立底部 Augment 胶囊（`ui/GazeMainRoot.kt:192-218`，HOME 态显示绿点 + `readyStatus` + 「English/中文」胶囊按钮 + 「设置」）与设置面板「语言」行（`ui/settings/SettingsPanel.kt:97-109`）。底部胶囊是 Spatial Augment，不包含在商店主菜单截图内（`StoreScreenScreenshotTest.kt:182-201` 明确说明）。
4. **选难度与开局**：点分段即写入 `SettingsStore.defaultDifficulty`（`HomeScreen.kt:97-100`）；「开始一局」用该难度与随机种子建局（`state/GameApp.kt:180-193`）。随后 3-2-1 倒计时玻璃圆牌 + 「准备」小胶囊（`ui/game/Hud.kt:287-335`），开局事件弹出「退退退！」横幅（`GameScreen.kt:533`）。
5. **首局教练**（仅 `profile.coachCompleted=false` 的首次）：真实事件驱动三态气泡——`TargetLocked` 出「1 盯住团子」、`ChargeFull` 出「2 蓄力已满！」、首次击退/大招出绿色对勾「漂亮，就是这样！」；点「知道了」立即永久关闭，成功态 2.2s 自动完成并写 `coachCompleted`（`core/CoachGuide.kt:37-72`；`GameScreen.kt:103-109`）。气泡不装遮罩、不拦截卡片外输入，玩家可边看边玩（`ui/game/CoachOverlay.kt:33-42`）。
6. **无眼动路径**：手柄射线与眼动共用 `BlobHitLayer` 的 hover→`engine.setHoverTarget` 管线（120ms 防抖 + 600ms 蓄力 + 180ms 衰减），click 提交同一 `onRepel`（`BlobHitLayer.kt:70-95`；`docs/SPEC.md:46-62`）；键盘路径在 Activity 层路由（方向键/Tab 选目标、Space/Enter 击退、E/F 大招、Esc 返回，`docs/ROADSHOW.md:71-84`）。应用本身不检测眼动设备是否可用，也没有针对无眼动状态切换文案或布局。
7. **结算与社交闭环**：结算卡含结束原因/新纪录徽章、称号、难度日期、每日条（仅每日局）、挑战码条（生产每局都传 `ChallengeCode.codeFor`，`GameScreen.kt:338`）+「复制」（1.6s 内变「挑战码已复制」，`SettlementCard.kt:210-271`）、六项数据、新成就、四按钮；「保存分享图」渲染 1080×1350 卡（印同一码，`real-share-card-challenge-zh.png` 实测码为 `GR-JBGW-WXKQ`）。回主菜单点「挑战码约战」→ 弹窗输码（容错大小写/空格/连字符/GR 前缀，校验和 + 难度合法性，`core/ChallengeCode.kt:69-102`）→ 开同难度同种子波次（`GameApp.kt:221-224`）。
8. **每日挑战**：瓦片点击直接以固定 `Difficulty.NORMAL` + 本地日期派生种子开局（`core/DailyChallenge.kt:25-26,35`；`GameApp.kt:202-213`），同日同波；最佳分按日期合并写入 `profile.json`，菜单副行与结算条/分享卡胶囊同步。
9. **返回与兜底文档**：返回层级覆盖设置 Subwindow → Hall 独立窗口 → 暂停/结算 → 主菜单 → 退出（`README.md:20`；`docs/ROADSHOW.md:66-87` 的「输入失败兜底」按眼动无反应、捏合失败、手柄不可用、声音异常、卡顿、时间不足六档给出操作手册）。该手册是工作人员路演文档，不在应用内。

**现状判断**：主菜单本身就是事实上的「三步上手面板」且常驻可见（不是一次性弹窗），首局另有情境教练，两层教学分工合理；每日/挑战码入口在首屏且整卡可点，可发现性在同类参赛作品中属上游。主要缺口集中在「文案与图标是否准确传达操作」「无眼动用户是否被明确接住」「术语是否一致」三处，详见问题清单。

## 四、问题清单（共 20 条，按对首次使用的影响排序）

严重度定义：P1＝首用或提审前应改（有明确代码/截图证据，直接影响理解或操作）；P2＝优化、一致性或待真机核验项。

### P1：直接影响首次理解与操作

**U01｜三步面板图标与文案语义系统性错配（P1）**
- 现象：「三步上手」三枚图标按"输入设备"选取，却配"玩法步骤"文案，两种对应关系都不成立。第 1 步文案「注视团子，光环约 0.6 秒填满」（`GazeCopy.kt:226`）配的是 `PicoIcons.Filled.Hand` 指点手（`HomeScreen.kt:278-284`；对 `store/screens/real-home-zh.png` 图标区放大核验，左芯片为食指上指的手形）；第 2 步「捏合 / 扳机 / 空格，把它退飞」（`GazeCopy.kt:227`）配 `PicoIcons.Filled.Controller`（`HomeScreen.kt:285-291`），渲染为双瓣形图标，视觉上更像捏合手势、语义含糊；第 3 步「视线连串成连击，满屏放大招清场」（`GazeCopy.kt:228`）配 `PicoIcons.Filled.Keyboard`（`HomeScreen.kt:292-298`），但连击/大招与键盘没有直接对应（键盘只是三条等价输入路径之一）。英文帧 `real-home-en.png` 同样错配。
- 影响：图标本应是三步文案的视觉锚点，现在第一步"看"却是手、第三步"大招"却是键盘，新用户扫读时被误导。
- 建议：按步骤语义换图标——第 1 步用眼睛/注视类图标（PICO 图标库是否提供 Eye 类图标「待核」；项目已有自绘矢量传统，可在 `ui/components/GazeComponents.kt` 加自绘眼形），第 2 步用捏合手或手柄射线图标，第 3 步复用底部大招胶囊已在用的 `GazeIcons.Bolt`（`GazeMainRoot.kt:268`）；换图后重录 `real-home-*` 与 `store/detail-3.jpg`。

**U02｜挑战码输入占位示例是无效码，照抄必报错（P1）**
- 现象：弹窗占位为「例如 GR-7K2P-9XQM」/「e.g. GR-7K2P-9XQM」（`GazeCopy.kt:341,500`；截图 `store/screens/real-challenge-dialog-zh.png`；`store/README.md:207` 亦记录该占位）。按 `core/ChallengeCode.kt` 的 40 位布局与 32 字母表复算：首字符 `7` 的 5bit 索引为 29（二进制 11101），最高 2bit 解出难度 ordinal=3，而 `Difficulty.entries.indices` 只有 0..2，`parse` 在 `ChallengeCode.kt:86-87` 即返回 null；6bit 校验和复算也不匹配。
- 交叉验证：用同一套位运算移植复算仓库真实分享卡码 `GR-JBGW-WXKQ`（标准难度、seed=20261204，由 `app/src/test/kotlin/io/github/boulea7/gazerepel/screenshot/ChallengeShareCardRenderTest.kt:81-83` 生成并印在 `store/screens/real-share-card-challenge-zh.png`），移植结果与图中码逐字符一致，证明复算口径可靠。
- 影响：好奇的用户若输入示例试探，会立刻得到「挑战码无效，请检查后重试」，把格式示例变成第一次失败体验；路演照念该码也会翻车（`docs/ROADSHOW.md:68` 演示脚本用的是 `GR-XXXX-XXXX` 占位，未用此具体码）。
- 建议：占位改为真实有效码 `GR-JBGW-WXKQ`（输入后开出分享卡同款波次，演示叙事一致），或在构建期调用 `ChallengeCode.encode` 固定生成一个；中英占位同步替换；替换后重录挑战弹窗截图。

**U03｜无眼动兜底只有一行静态小字，局内教练仍只讲「注视」（P1）**
- 现象：主菜单唯一的无眼动指引是 `controllerFallbackHint` 一行绿字（`GazeCopy.kt:230,389`；渲染于 `HomeScreen.kt:300-306`，`maxLines=1`），只提手柄射线+扳机，未提键盘。应用不检测眼动可用性：全 `app/src/main` 无 EyeTracking API 或运行时权限请求，`AndroidManifest.xml:9-11` 仅留注释，`docs/SPEC.md:89` 明确首版不声明 `EYE_TRACKING`、由系统映射焦点/点击。
- 关键矛盾：首局教练由 `TargetLocked/ChargeFull` 事件驱动，而手柄射线 hover 走同一 `BlobHitLayer` 管线同样触发这些事件（`BlobHitLayer.kt:70-76`），所以无眼动/手柄用户的第一次开局也会看到教练第 1 态「保持注视，蓄力环填满后，捏合或扣动扳机…」（`GazeCopy.kt:351`），动作描述仍以"注视"为中心。团队路演手册反而规定「演示顺序以手柄射线 + 扳机为主操作路径（最稳），眼动 + 捏合作为亮点」（`docs/ROADSHOW.md:34`），并在 §2.5 给出眼动无反应时改用射线的完整兜底（`ROADSHOW.md:68-84`），但这套内容只在工作人员文档里，应用内不可见。
- 影响：没有眼动设备或眼动未校准/反光的用户（本任务重点场景）在主菜单只看到一行小字，进局后教练措辞与自己的射线操作不符，容易误判为操作错误。
- 建议：①把兜底升级为三步面板下的独立提示条，文案同时覆盖手柄与键盘并允许换行（改写见第五节）；②教练 LOCK 文案改为输入模态中立的「用视线或手柄射线对准团子」；③中期可按首个锁定来源做措辞适配，但中立文案已能闭环；④在真机上补验无眼动/未校准路径（见 U20）。

**U04｜「挑战」一词三义碰撞，「种子」技术词外露（P1）**
- 现象：同一屏内「挑战」同时指难度第三档名称（`difficultyNames[HARD]="挑战"`，`GazeCopy.kt:214`）、每日模式「每日挑战」（`:357`）、社交码模式「挑战码约战/挑战码」（`:338,340,345`）。用户向文案还直接使用实现概念「种子」：弹窗主按钮「开始同种子挑战」（`:343`）、每日瓦片未玩过副行「同日同种子，人人同一波」（`:359`）；英文对应 "Start same-seed challenge"（`:502`）、"Same seed, same waves for everyone"（`:518`）。
- 影响：新用户难以区分「选『挑战』难度」与「每日挑战」「挑战码约战」三个入口；「同种子」无法从字面推出"同一波团子"（后半句有解释但按钮上没有）。
- 建议：难度第三档改名「硬核」（或「高能」），与「轻松/标准」并列且避开「挑战」；所有用户可见文案以「同一波」替代「同种子」（第五节给出全套改写）；代码标识符与注释保留 seed 不受影响。

**U05｜第三步文案把大招触发条件说错：「满屏」≠能量满（P1）**
- 现象：第三步提示「视线连串成连击，满屏放大招清场」（`GazeCopy.kt:228`；英文 `:387` "Chain gazes into combos; ult clears" 无此歧义）。实际大招解锁条件是能量 100%（每次击退 +10、连击每级额外 +2，`docs/SPEC.md:57` 第 10 条；`state/RoundSession.kt:60` `ultimateReady = energy >= 100`）；「满屏」（同屏团子达 Easy 8 / Normal 10 / Hard 12）只触发大招按钮红点强提示（`README.md:11`；`HudSnapshot.screenFull`，`RoundSession.kt:47`）。
- 影响：用户可能在团子满屏但能量不足时寻找大招，或误以为满屏会自动清场。教练 SUCCESS 文案「能量满还能放大招清屏」（`GazeCopy.kt:355`）口径正确，可统一。
- 建议：第三步改为「连击攒能量，能量满放大招清场」（第五节）。

**U06｜难度 HARD 说明缺扣减单位，中英三档格式不齐（P1）**
- 现象：中文三档说明为「60 秒 · 每波 3–4 只 · 漏接扣 10 精神」「75 秒 · 每波 4–5 只 · 漏接扣 15 精神」「90 秒 · 每波 5–7 只 · 含快速小只 · 扣 20」（`GazeCopy.kt:217-219`），第三档末尾「扣 20」缺「漏接」与单位「精神」；英文「60s · 3–4 per wave · -10 calm」「75s · 4–5 per wave · -15 calm」「90s · 5–7 per wave · fast small blobs · -20」（`:376-378`）同样缺 calm。
- 影响：选中「挑战/Hard」时说明行信息残缺，扣减对象与单位需对照前两档推断；`real-home-zh.png` 默认选中标准档所以未暴露，切到第三档才可见。
- 建议：统一为「漏接扣 20 精神」/「a miss costs 20 calm」，「含快速小只」补全为「含快速小团子」/「including fast small blobs」（第五节）。

**U07｜特大字号下三步芯片与入口副行可能被省略截断（P1，具体截断待核）**
- 现象：`HowToHint` 文本固定 `maxLines=1` + `TextOverflow.Ellipsis`，且在三等分 Row 内 `Modifier.weight(1f)`（`HomeScreen.kt:486-494`）；两枚入口瓦片副行同样 `maxLines=1 + Ellipsis`（`HomeScreen.kt:384-386,447-449`）。字号倍率 LARGE=1.16、EXTRA_LARGE=1.32（`core/Models.kt:108-111`），`MetaSize=15sp`（`tokens/GazeTokens.kt:175`），特大档约 19.8sp。按 2240px 渲染帧布局估算，第三步 15 个字符（14 个汉字加一个逗号）在特大档约需 290–300dp，而芯片文本列宽约 240–260dp（扣除 26dp 图标、内边距与间距），大概率出现省略号；`docs/SPEC.md:168` 要求大字号下「长文案区域可滚动，不裁切、不重叠」。仓库截图全部为 fontScale=1（`StoreScreenScreenshotTest.kt:180-201` 的 HomeCaptureHost 未注入字号），无大字号证据。
- 影响：使用特大字号的无障碍用户可能读不全三步说明，与项目宣称的无障碍能力不符。
- 建议：三步芯片文本允许两行（`maxLines=2`）、芯片高度自适应，或大字号档将三枚芯片改为纵向排列；入口副行允许两行或缩短文案；补录大字号主菜单截图并在真机核验实际截断位置（「待核」）。

**U08｜「精神」是什么、归零会怎样，首屏没有交代（P1）**
- 现象：难度说明只有「漏接扣 10/15 精神」（`GazeCopy.kt:217-218`），tagline 与三步面板均不提漏接/精神；HUD 用绿色心形图标 + 数值 100 + 进度条表达（见 `real-coach-LOCK_HINT-zh.png` 顶栏），结算才有「精神耗尽」徽章（`GazeCopy.kt:256`）。规则是精神初始 100（`state/RoundSession.kt:44` 的 `calm = 100`）、漏接扣减、≤0 立即结算（`docs/SPEC.md:56` 第 9 条）。
- 影响：新用户不知道团子贴线消失会惩罚自己，也不知道除倒计时外的结束条件；心形图标暗示"生命"而文案叫"精神"，隐喻缺少一次点明。
- 建议：难度说明每行补「精神耗尽即结束」（第五节），或在三步面板下加一条脚注「漏接团子扣精神，归零提前结束」。

**U09｜暂停副标题使用工程术语「帧循环」（P2）**
- 现象：暂停卡副标题「游戏计时与帧循环已冻结」（`GazeCopy.kt:249`），且确实渲染于暂停面板（`ui/game/PauseOverlay.kt:72`）；英文「Timer and simulation are frozen」（`:408`）自然。
- 影响：「帧循环」是实现概念，玩家与评委在暂停瞬间读到会出戏，与全案口语化风格（「手感来了」「漂亮，就是这样！」）断裂。
- 建议：改为「游戏已暂停，计时和团子都停住了」（第五节）。

**U10｜主菜单底部胶囊「注视团子即可开始」语境错位，设置入口重复（P2）**
- 现象：底部 Augment 胶囊在 HOME（session==null）分支固定显示绿点 + `readyStatus`「就绪 · 注视团子即可开始」（`GazeMainRoot.kt:192-204`；`GazeCopy.kt:229`）。主菜单没有团子，开局动作是面板内「开始一局」；同一胶囊还放语言切换与第二枚「设置」按钮（`GazeMainRoot.kt:205-218`），与主面板「设置」按钮（`HomeScreen.kt:226-233`）重复。`docs/ROADSHOW.md:42` 称倒计时时胶囊显示该就绪语，但按代码倒计时阶段胶囊走游戏分支显示 `gazeHint`「注视团子开始蓄力」（`GazeMainRoot.kt:232-260`；`HudSnapshot.phase` 默认 COUNTDOWN，`state/RoundSession.kt:39`），手册与实现不一致。
- 影响：菜单底部悬浮一句「注视团子即可开始」与语境不符，可能让人以为游戏已开始；重复设置入口增加空间层噪声（Augment 跟随视点的真机表现「待核」）。
- 建议：HOME 态胶囊文案改为「就绪 · 选好难度，点『开始一局』」（第五节）；评估胶囊设置按钮与面板设置去重；同步修正 `docs/ROADSHOW.md` §2.2 第 3 步描述。

### P2：可发现性、一致性与证据链

**U11｜每日挑战固定标准难度，但入口未说明与难度选择器的关系（P2）**
- 现象：每日挑战以固定 `DailyChallenge.DAILY_DIFFICULTY = Difficulty.NORMAL` 开局（`core/DailyChallenge.kt:25-26`；`GameApp.kt:209`），与主菜单难度分段当前选中项无关；每日瓦片副行只显示日期与最佳/同波承诺（`HomeScreen.kt:379-386`；`GazeCopy.kt:358-359`），不写难度。商店描述 `vibelab.yaml` 的 description 明确写了「固定标准难度」，但应用内入口没有。
- 影响：用户若刚把难度切到「轻松」或「挑战」再点「每日挑战」，会发现波次是标准档，可能误以为难度设置失效；同日排行榜/最佳也只对应标准档。
- 建议：每日副行未玩过文案加入「标准难度」（第五节），或在瓦片标题旁加「标准」小标签；结算每日条已有日期与最佳，可不动。

**U12｜首局教练气泡遮挡教学关键区域（P2）**
- 现象：教练气泡为宽 `widthIn(max=760.dp)` 的玻璃卡（`ui/game/CoachOverlay.kt:71`），在 1120dp 主面板中约占 68% 宽，`store/README.md:208` 记录其位于 bottom=196dp；三张教练截图（`real-coach-LOCK_HINT/CHARGE_HINT/SUCCESS-zh.png`）均可见气泡横压画面中下航道，左侧带蓄力环的锁定团子被气泡左缘压住一部分。气泡本身不拦截卡片外输入（`CoachOverlay.kt:37-39` 注释与实现一致），但视觉遮挡发生在「盯住→蓄力」最关键的首学时刻。
- 影响：首局用户需要同时看团子蓄力环和气泡文字，气泡遮挡了部分目标与环；在空间窗口中气泡位置固定、不随目标移动。
- 建议：气泡改为顶部居中或锚定到窗口上 1/3（HUD 下方），或收窄为两行内卡片、降低不透明度；用三张教练截图回归对比。

**U13｜挑战码弹窗缺少「码从哪来」的就地说明，输入无分组格式辅助（P2）**
- 现象：弹窗只有标题、输入框（占位为无效示例，见 U02）、错误行、粘贴/关闭/开始按钮（`ChallengeCodeDialog.kt:90-165`）；入口瓦片副文「输入朋友的挑战码，打同一波团子」（`GazeCopy.kt:339`）说明了用途，但弹窗内没有告诉用户码在朋友的结算卡/分享图上。输入过滤只保留字母表与空格/连字符并截断 14 字符（`ChallengeCodeDialog.kt:59-64`），不做 `GR-XXXX-XXXX` 自动分组，也不提示已静默剔除 `I/O/0/1` 等字符。
- 影响：第一次使用的用户可能不知道向谁要码、码长什么样；手动输入时没有格式反馈，出错后只看到通用「无效」提示。
- 建议：在输入框下加一行帮助文案（第五节 `challengeDialogHelp`）；输入时按 `GR-XXXX-XXXX` 实时分组或至少在帮助行写明格式；非法字符被过滤时可不给提示（容错已足够），但错误文案可带格式示例。

**U14｜多条已写好的引导文案未接线（死文案），存在双语漂移风险（P2）**
- 现象：全仓引用核查（排除 `GazeCopy.kt` 定义处）：`challengeCodeHint`「把这串码发给朋友，同一波团子等你挑战」（`GazeCopy.kt:346,505`）无任何引用——结算码条只渲染标签、码与复制按钮（`SettlementCard.kt:245-271`）；`homeEyebrow`「眼手解压 · 一局 60–90 秒」（`:208,367`）无引用，主菜单因此没有任何地方直接呈现「60–90 秒一局」的总时长（时长只分散在三档说明里）；`challengeOpenButton`「输入挑战码」（`:337,496`）无引用（入口已是整卡）；`settlementTitle` 仅用于底部胶囊 SETTLED 分支（`GazeMainRoot.kt:221`），而该胶囊在 SETTLED 相位被隐藏（`GazeMainRoot.kt:100-107`），生产不可见。
- 影响：文案资产与界面脱节；后续改文案时容易漏改死字段，中英可能漂移；`challengeCodeHint` 本是结算码条最自然的引导句，浪费了。
- 建议：把 `challengeCodeHint` 接到结算码条码值下方或复制按钮旁；把 `homeEyebrow` 作为品牌行上方眉题或并入 tagline；删除或复用其余死字段；可在 `tools/vibelab_check.py` 增加「GazeCopy 字段引用率」自检（可选）。

**U15｜商店结算截图帧未带挑战码条，detail-1 缺失核心社交闭环证据（P2）**
- 现象：截图宿主 `SettlementCaptureHost` 构造 `SettlementCard` 时未传 `challengeCode`（默认 null，`StoreScreenScreenshotTest.kt:254-265`），而生产 `GameScreen.kt:338` 每局都传 `ChallengeCode.codeFor`；因此 `store/screens/real-settlement-zh.png` 与 `real-daily-settlement-zh.png` 都没有结算卡挑战码条（两图实测确认：每日帧只有每日条，随后直接是分数）。`tools/make_poster.py:634,647-649` 的 `detail-1.jpg` 正是由 `real-settlement-zh.png` 合成（`store/README.md:202,217`）。此外 `real-settlement-zh.png` 中「新解锁成就」标题位于滚动区底部渐隐处，成就卡片在帧内不可见（`SettlementCard.kt:105-119` 的滚动中间区 + 底部渐隐）。
- 影响：商店第 1 张详情图（结算卡）没有展示「结算带码 → 输码约战」这一差异化闭环，挑战码只出现在分享卡帧与弹窗帧（未进入 detail-1..5）；评审/审核看到的结算画面与安装后实际结算卡不完全一致（方向是少内容，不是夸大）。
- 建议：fixture 传入固定 `challengeCode`（如 `GR-JBGW-WXKQ`）并重录结算帧；调整 fixture 成就数量或滚动位置让至少 1-2 张成就卡可见；重新生成 detail-1；若要突出闭环，可把挑战弹窗或分享卡帧增补为第 6 张详情图（PICO 详情图要求 4–7 张且至少 4 张不同内容，依据见同目录 `../CODEX_STORE_PREP_REVIEW.md` 问题总表第 21、25 条）。

**U16｜README「提交状态」已过时：公开仓库与 Issues 链接均已可访问（P2）**
- 现象：`README.md:133-137` 仍写「代码提交在本地 `main`；按任务纪律未执行 push」「需由仓库所有者在 GitHub 创建公开仓库 `Boulea7/gaze-repel-xr`…并推送」。2026-12-04 核验：`https://github.com/Boulea7/gaze-repel-xr` curl HTTP 200，`gh repo view Boulea7/gaze-repel-xr` 返回 `visibility=PUBLIC`，本地 `git remote -v` 指向该仓库，`origin/main` 已有提交 `b4d90ed`（"chore: remove machine-specific paths before publishing"）；应用内隐私政策的 Issues 链接 `https://github.com/Boulea7/gaze-repel-xr/issues` 同样 HTTP 200（`PRIVACY.md:48`）。评审期间该仓库工作区仍有其他会话在提交（本地 HEAD 从 `b4d90ed` 变为 `18543ed`，`git status -sb` 显示 `main...origin/main [ahead 1]`）。
- 影响：评审者或路演团队按 README 会误以为仓库/隐私联系渠道尚未落地；应用内隐私文案本身的链接是有效的。
- 建议：更新 README「提交状态」为真实远端状态与提交 SHA；若要走 Vibe Lab 云端构建，按 `vibelab.yaml` 注释确认 `commit_sha` 与云端拉码口径；本评审不代为推送。

**U17｜英文文案个别直译与术语影响自然度（P2）**
- 现象：英文 tagline「Gaze at a worry blob to charge for ~0.6 s」（`GazeCopy.kt:368`）中 "worry blob" 是「烦恼团子」的直译，英文用户首次见到时缺少释义（不过界面有原创团子形象，且五种团子有 Overtime/Unread/Deadline/Alarm/Monday Meeting Blob 等具体命名，`GazeCopy.kt:187-193`，可部分补偿）；弹窗按钮 "Start same-seed challenge"（`:502`）与每日副行 "Same seed, same waves for everyone"（`:518`）的 "seed" 对普通玩家是术语（见 U04）；`ultimateButton="REPEL!"`（`:397`）与中文「退！退！退！」的重复喊话节奏不完全对应，但作为短按钮可接受。
- 建议：按第五节英文改写统一去掉 seed、把 "worry blob" 改为 "worry-themed blob" 或在首次出现处用 "a blob of worries"；英文长度约束（1120×680/960×720 窗口，`GazeCopy.kt:14` 注释）在改写时保持每行不超过现有最长行。

**U18｜语言切换在主面板内无入口，依赖底部 Augment 与设置（P2，真机位置待核）**
- 现象：主菜单面板内容树没有语言切换控件（`HomeScreen.kt` 全文无 locale 切换）；切换位于底部 Augment 胶囊（`GazeMainRoot.kt:149-156,205-211`）和设置 Subwindow 语言行（`SettingsPanel.kt:97-109`）。商店主菜单截图刻意不含胶囊（`StoreScreenScreenshotTest.kt:182-201`），所以商店物料里看不到语言入口；`docs/SPEC.md:48`（§4.3 第 1 条）把「中/EN 切换」列在主菜单 HOME 状态（§10 `docs/SPEC.md:159` 另规定应用内一键切 English），实现上放在独立 Augment。
- 影响：默认中文的目标用户无影响；但英文用户或想切语言的用户在主面板上找不到开关，需要发现底部悬浮胶囊或进设置；Augment 的 `followViewpoints` 跟随 Front/Left（`GazeMainRoot.kt:67-70,140`），在真机上的实际位置与焦点可达性尚未验收（`docs/SPEC.md:218-228` 清单未勾选）。
- 建议：在主面板「设置」按钮旁或品牌行右侧加一个紧凑语言切换（或把胶囊语言按钮的存在写入首屏引导）；真机走查时确认胶囊不遮挡三步面板与大招按钮。

**U19｜挑战码输入静默过滤字符，缺少可感知的格式约束（P2）**
- 现象：`applyInput` 把输入大写后仅保留 `ChallengeCode.ALPHABET`（已去除 I/O/0/1）、空格与连字符，并 `take(14)`（`ChallengeCodeDialog.kt:59-64`）；用户键入 `I`、`O`、`0`、`1` 或超长内容时字符被静默丢弃，没有任何提示；输入框也不显示 `GR-____-____` 格式掩码。
- 影响：在空间输入（手柄/键盘/软键盘）场景下，用户可能以为按键没反应或输入丢失；虽然解析容错强，但静默过滤不利于建立「码长 12、格式 GR-XXXX-XXXX」的心智。
- 建议：加格式帮助行（U13）；可在输入框用 `visualTransformation` 或在文本后显示分组占位；过滤行为保留但在帮助文案说明「已自动避开易混字符 I/O/0/1」（可选）。

**U20｜全部首用结论基于代码与 JVM 渲染帧，真机首用链路尚未验收（待核）**
- 现象：`README.md:137` 与 `docs/SPEC.md:218-228` 的 §15.3 功能走查清单（含「手柄射线+扳机无眼动全流程可玩」「Back/手柄 Y-B 层级」）均未勾选；`README.md:35` 明确 `store/screens/real-*.png` 是 JVM 渲染而非 PICO Space Pro 真机截图；眼动链路、Hall 独立窗口、MediaStore 相册、30 分钟稳定性待真机执行（`README.md:137`）。本评审未运行应用、未运行 adb（任务纪律），U01 的图标实际字形、U07 的大字号截断、U12 气泡遮挡、U18 胶囊位置、无眼动设备兜底的真实体验均需真机/实机截图确认。
- 建议：按 `docs/SPEC.md` §15.3/§15.4 与 `docs/ROADSHOW.md` §2.1 的检查单做一次真机首用走查，重点录：无眼动/未校准状态下的主菜单→教练→击退全流程、特大字号主菜单与三步芯片、底部胶囊与面板的空间关系、挑战码输入（含 U02 修正后的示例）；回填清单后本报告 U07/U12/U18 的「待核」项可关闭。

## 五、重写后的引导文案（简体中文，可直接替换 `GazeCopy.kt` 的 ZH 实例）

设计原则：①三步与图标语义一一对应；②用户文案不出现「种子」「帧循环」等实现词；③每条只讲一个主动作，触发条件准确（蓄力环约 0.6 秒、能量满才放大招、精神归零结束）；④无眼动路径与眼动路径同等明确；⑤单条尽量短，适配三等分芯片与大字号两行。花括号 `{...}` 为原有 lambda 参数，保持签名不变。

### 5.1 品牌与一句话
- `homeEyebrow`（建议接线到品牌行上方眉题，U14）：`眼手解压 · 每局 60–90 秒`
- `homeTagline`（替换）：`盯住烦恼团子约 0.6 秒填满蓄力环，捏合或扣扳机，把它「退退退」弹飞。`

### 5.2 难度选择（`difficultyDesc` 三行替换；`difficultyNames.HARD` 建议改名）
- 难度名：EASY `轻松` ／ NORMAL `标准` ／ HARD `硬核`（U04；若商店物料已大量使用「挑战」字样，备选方案是保留难度名、把「每日挑战」改名「每日一波」，二选一，推荐改难度名）。
- EASY 说明：`60 秒 · 每波 3–4 只 · 漏接扣 10 精神，精神耗尽即结束`
- NORMAL 说明：`75 秒 · 每波 4–5 只 · 漏接扣 15 精神，精神耗尽即结束`
- HARD 说明：`90 秒 · 每波 5–7 只，含快速小团子 · 漏接扣 20 精神，精神耗尽即结束`

### 5.3 三步上手（`howToTitle` 不变；三条替换，配合 U01 换图标、U07 允许两行）
- `howToTitle`：`三步上手`
- `howToGaze`（配眼睛/注视图标）：`盯住团子，蓄力环约 0.6 秒填满`
- `howToPinch`（配捏合手/手柄射线图标）：`捏合或扣扳机，把团子弹飞`
- `howToCombo`（配 `GazeIcons.Bolt` 大招图标）：`连击攒能量，能量满放大招清场`
- `controllerFallbackHint`（升级为独立提示条并允许换行，覆盖三种输入；U03）：`没有眼动也能玩：手柄射线指向团子即可蓄力、扣扳机击退；键盘用空格击退、E 放大招。`
- 版面只允许一行时的精简版：`无眼动也能玩：手柄射线 + 扳机完整兜底，键盘空格 / E 亦可`

### 5.4 每日挑战瓦片
- `dailyEntryTitle`：`每日挑战`（不变）
- `dailyEntryNoBest`（lambda，加入日期与固定难度，U11）：`{date} · 今日固定标准难度，人人同一波`
- `dailyEntryBest`（不变）：`{date} · 今日最佳 {best}`
- `dailyResultStrip`（不变）：`每日挑战 · {date} · 今日最佳 {best}`
- `dailyShareLine`（不变）：`每日挑战 {date} · 最佳 {best}`

### 5.5 挑战码入口与弹窗
- `challengeEntryTitle`：`挑战码约战`（不变）
- `challengeEntryBody`（替换，点明码的来源）：`输入好友结算卡上的挑战码，重开同一波团子`
- `challengeDialogTitle`：`输入挑战码`（不变）
- `challengeInputHint`（替换为经真实编解码验证的有效码，U02）：`例如 GR-JBGW-WXKQ`
- 新增 `challengeDialogHelp`（输入框下帮助行，U13）：`码在朋友的结算卡或分享图上，格式 GR-XXXX-XXXX；不区分大小写，可直接粘贴。`
- `challengePaste`：`粘贴`（不变）；弹窗关闭按钮复用 `settingsClose`＝`关闭`（不变）
- `challengeStart`（替换，去「种子」）：`开始同一波挑战`
- `challengeInvalid`（替换，带格式提示）：`挑战码无效，请核对格式 GR-XXXX-XXXX 后重试`
- `challengeCodeLabel`：`挑战码`（不变）
- `challengeCodeHint`（接线到结算码条，U14）：`把这串码发给朋友，TA 输入后就能开同一波`
- `challengeCopied`：`挑战码已复制`（不变）；`challengeCopyButton`：`复制`（不变）

### 5.6 首局教练三态（`coach*`；输入模态中立，U03）
- `coachLockTitle`：`盯住团子`（不变）
- `coachLockBody`（替换）：`用视线或手柄射线对准团子；蓄力环填满后，捏合、扣扳机或按空格把它弹飞`
- `coachFullTitle`：`蓄力已满！`（不变）
- `coachFullBody`（替换）：`现在捏合 / 扣扳机 / 按空格，把团子「退退退」！`
- `coachSuccessTitle`：`漂亮，就是这样！`（不变）
- `coachSuccessBody`（替换，修正大招触发口径，U05）：`对准 → 蓄力 → 弹飞；连续击退叠连击，能量满后放大招清场`
- `coachDismiss`：`知道了`（不变）

### 5.7 暂停与底部胶囊
- `pauseHint`（替换，去术语，U09）：`游戏已暂停，计时和团子都停住了`
- `readyStatus`（HOME 底部胶囊，U10）：`就绪 · 选好难度，点「开始一局」`
- `ultimateNoTargets`（原句已准确自然，保留）：`暂无团子，等它们飘来再放大招`

## 六、Rewritten onboarding copy (English, for the `EN` instance of `GazeCopy.kt`)

Keep English strings short for the 1120×680 / 960×720 spatial windows (`GazeCopy.kt:14`). The difficulty names stay `Easy / Normal / Hard` because the English collision is only between the feature names "Daily Challenge" and "Challenge code", not the Hard tier.

### 6.1 Brand & tagline
- `homeEyebrow` (already fine): `Eye-hand chill · 60–90 s rounds`
- `homeTagline`: `Hold your gaze on a worry blob for ~0.6 s to fill the charge ring, then pinch or pull the trigger to repel it.`

### 6.2 Difficulty descriptions (`difficultyDesc`)
- EASY: `60s · 3–4 blobs per wave · a miss costs 10 calm; at 0 calm the round ends`
- NORMAL: `75s · 4–5 blobs per wave · a miss costs 15 calm; at 0 calm the round ends`
- HARD: `90s · 5–7 blobs per wave, including fast small ones · a miss costs 20 calm; at 0 calm the round ends`

### 6.3 How to play (keep each chip to one line at fontScale=1; allow two lines for large font)
- `howToTitle`: `How to play`
- `howToGaze` (eye icon): `Gaze at a blob; ring fills in 0.6 s`
- `howToPinch` (pinch/controller icon): `Pinch or pull trigger to repel`
- `howToCombo` (bolt icon): `Chain combos; fill energy to ult`
- `controllerFallbackHint` (upgraded fallback line): `No eye tracking? Controller ray + trigger works fully; keyboard Space / E too.`
- Longer wrapped variant for a dedicated fallback card: `No eye tracking? Aim the controller ray at a blob to charge, pull the trigger to repel; keyboard works too (Space repels, E fires the ultimate).`

### 6.4 Daily Challenge tiles
- `dailyEntryTitle`: `Daily Challenge` (unchanged)
- `dailyEntryNoBest`: `{date} · Standard difficulty today, same waves for everyone`
- `dailyEntryBest`: `{date} · Today's best {best}` (unchanged)
- `dailyResultStrip`: `Daily Challenge · {date} · Best {best}` (unchanged)
- `dailyShareLine`: `DAILY {date} · BEST {best}` (unchanged)

### 6.5 Challenge code entry & dialog
- `challengeEntryTitle`: `Challenge code` (unchanged)
- `challengeEntryBody`: `Enter a friend's code from their result card to replay the same waves`
- `challengeDialogTitle`: `Enter challenge code` (unchanged)
- `challengeInputHint`: `e.g. GR-JBGW-WXKQ` (a real, checksum-valid code generated by the app; see U02)
- New `challengeDialogHelp`: `Find the code on a friend's result card or share image, format GR-XXXX-XXXX. Case-insensitive; paste works.`
- `challengePaste`: `Paste`; close button reuses `settingsClose` = `Close` (unchanged)
- `challengeStart`: `Start same waves` (replaces "Start same-seed challenge")
- `challengeInvalid`: `Invalid code — check the format GR-XXXX-XXXX and try again`
- `challengeCodeLabel`: `Challenge code` (unchanged)
- `challengeCodeHint` (wire into the settlement code strip): `Send this code to a friend — they can replay the exact same waves`
- `challengeCopied`: `Code copied`; `challengeCopyButton`: `Copy` (unchanged)

### 6.6 First-round coach
- `coachLockTitle`: `Keep gazing` (unchanged)
- `coachLockBody`: `Aim with your gaze or controller ray at a blob; when the ring is full, pinch, pull the trigger, or press Space to repel it.`
- `coachFullTitle`: `Charge full!` (unchanged)
- `coachFullBody`: `Pinch, pull the trigger, or press Space now — repel it!`
- `coachSuccessTitle`: `Nice, that's it!` (unchanged)
- `coachSuccessBody`: `Aim → charge → repel. Chain hits into combos; when ultimate energy is full, clear the field.`
- `coachDismiss`: `Got it` (unchanged)

### 6.7 Pause & home capsule
- `pauseHint`: `Paused — the timer and the blobs are frozen`
- `readyStatus`: `Ready · pick a difficulty and press Start round`
- `ultimateNoTargets` (already accurate): `No blobs yet — wait for the wave`

## 七、落地顺序与验收建议

1. 文案替换（第五节/第六节）集中在 `i18n/GazeCopy.kt` 一个文件；新增 `challengeDialogHelp` 需在 `GazeCopy` data class 加字段并在 `ChallengeCodeDialog.kt` 输入框下渲染。
2. 图标修正（U01）改 `HomeScreen.kt:278-298` 三处 `leadingIcon`/`Icon` 指派；眼睛图标若 PICO 图标库无现成项，在 `ui/components/GazeComponents.kt` 加自绘矢量（项目已有 `BlobArt.kt` 自绘传统，且仓库规则要求不用 emoji 当图标，`README.md:21`）。
3. 布局韧性（U07/U03/U12）：三步芯片文本 `maxLines` 放开到 2、兜底提示允许换行并改为独立提示条；教练气泡上移或收窄。
4. 测试与物料回归：`CoachGuideTest`、`ChallengeCodeTest` 不依赖具体文案；但 `StoreScreenScreenshotTest`/`CoachOverlayScreenshotTest` 的 Roborazzi 基线与 `store/screens/real-*.png` 需用 `./gradlew :app:recordStoreScreens` 重录，再用 `tools/make_poster.py` 重合成 detail-1..5 与海报；按 `README.md:46-67` 跑 `assembleDebug testDebugUnitTest` 与 `python3 -I tools/vibelab_check.py`（0 FAIL）。注意被评审仓库评审期间有其他会话在提交，重录前先同步工作区状态。
5. 真机首用走查（关闭 U20 的待核项）：按 `docs/SPEC.md` §15.3 与 `docs/ROADSHOW.md` §2.1 清单，在 PICO Space Pro 上重点验无眼动/未校准、特大字号、底部 Augment 位置、挑战码示例输入、教练气泡遮挡。
6. 商店提交侧的发行主体、联系邮箱、隐私政策 URL 属用户才知道的信息，本评审不代填，提交时使用 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位并按 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/reviews/CODEX_STORE_PREP_REVIEW.md` 的 P0 清单闭环；应用内现有联系渠道为 GitHub Issues（`https://github.com/Boulea7/gaze-repel-xr/issues`，2026-12-04 核验可访问）。

## 八、事实与待核汇总

- 已从本机文件核实：全部文案原文与行号、布局参数（1120×680dp、字号令牌、字号倍率、`maxLines`）、挑战码编解码规则与占位码无效结论（并用仓库真实码 `GR-JBGW-WXKQ` 交叉验证位运算复算）、教练状态机与持久化、每日固定标准难度、无权限/无眼动 API 调用、截图内容与截图宿主参数、README/SPEC/ROADSHOW/PRIVACY 的相关表述。
- 已从公开网页核实（2026-12-04）：GitHub 仓库与 Issues URL 均 HTTP 200，仓库 visibility=PUBLIC。
- 「待核」项：PICO 图标库是否含眼睛/注视图标名；大字号（1.16×/1.32×）下三步芯片与瓦片副行的实际截断；教练气泡与底部 Augment 在真机空间中的遮挡/位置；无眼动设备或眼动未校准下的真实首用体验；所有 `store/screens/` 帧均为 JVM 渲染而非真机画面（`README.md:35`）。
- 本报告为只读评审产物，未修改 `/Users/ln/Developer/Personal/gaze-repel-xr` 内任何文件，未运行 adb，未推送；唯一写入文件即本报告。
