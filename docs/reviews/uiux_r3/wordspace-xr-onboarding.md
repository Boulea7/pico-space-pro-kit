# 空间单词卡 WordSpace XR · 首次使用与文案评审（uiux_r3）

- 评审日期：2026-12-04
- 评审对象：`/Users/ln/Developer/Personal/wordspace-xr`（空间单词卡 WordSpace v1.0.0，PICO Space Pro / PICO OS 6 / Android 16，Kotlin + PICO Spatial SDK 6.3.4，包名 `io.github.boulea7.wordspace`）
- 任务范围：打开应用到学完第一张卡的步数与「不知道点哪里」时刻；空状态与错误态；设置页；中英文案自然度（不翻译腔、不 AI 味）、按钮名称歧义与多余按钮；产出总体评分、最多 20 条问题（严重度/位置/描述/建议/工作量）与重写的首次使用 5 步引导文案（中英）。
- 证据来源（均为本机文件，未访问外部服务）：`README.md`、`PRIVACY.md`、`vibelab.yaml`、`docs/SPEC.md`、`docs/ROADSHOW.md`、`store/README.md`、`store/screens/` 12 张 `real-*.png` 与 `store/detail-2.jpg`；`app/src/main/kotlin/io/github/boulea7/wordspace/i18n/WordSpaceStrings.kt`（中英全量键表，下称 `Strings.kt`）；`ui/OnboardingScreen.kt`、`ui/StudyScreen.kt`、`ui/TodayScreen.kt`、`ui/DecksScreen.kt`、`ui/SettingsScreen.kt`、`ui/ImportScreen.kt`、`ui/MistakesScreen.kt`、`ui/ScreenScaffold.kt`、`ui/WordSpaceRoot.kt`、`ui/components/UiKit.kt`；`state/StudyController.kt`；`core/Scheduler.kt`、`core/Model.kt`；`data/AppContainer.kt`；`speech/SpeechPlayer.kt`；`platform/LaunchActivity.kt`；`app/src/test/kotlin/.../screenshot/StoreScreenScreenshotTest.kt`、`i18n/WordSpaceStringsTest.kt`；`app/src/main/AndroidManifest.xml`；`app/src/main/assets/decks/index.json` 与 `cet4-core.tsv` 首行。
- 证据边界：只读评审，未运行应用、未执行 adb、未做真机/头显验证。截图是 Roborazzi/Robolectric 在 JVM 渲染的真实 Compose 内层树（`store/README.md`「Frame scope」；`StoreScreenScreenshotTest.kt:42-75`），不含原生 TabBar 与 Augment 宿主；**引导三屏没有任何截图或截图测试**（12 个 store 帧用例无 Onboarding，全仓测试仅 `WordSpaceStringsTest.kt` 引用 Onboarding 做键断言），引导布局结论由源码与令牌几何推算，像素级遮挡与滚动行为标「待核」。`README.md:205-215` 亦如实记录真机凝视/捏合、系统 TTS、30 分钟 soak 尚未验收。

## 总体评分：7.5 / 10

一句话结论：**完成度明显高于同类参赛作品的首启体验**——真实三屏引导、默认值全部预填（CET-4 核心词、每日 20 词）、引导结束直接落第一张真实卡 `state`，默认路径到「学完第一张卡」最短 6 个动作；双语键表、空/错态、二次确认、无障碍语义与测试守卫成体系，文案整体克制自然。扣分集中在三处上手确定性风险：引导屏 1 在默认 1120×680dp 主窗里首帧看不到主按钮「开始」（整屏单滚动列、CTA 在折叠下方，且无引导截图门禁）；「先导入我的词表」走结果屏主按钮「查看词库」返回后不会自动选中导入库，与 SPEC 承诺不符，可能带着 CET-4 进入学习；首次评级时「重来/困难」对全新卡的间隔预览完全相同。修完 P1 三项并补引导截图回归，预计可达 8.5/10。

| 评审维度 | 评分 | 主要依据 |
| --- | --- | --- |
| 到第一张卡的路径长度 | 8.5/10 | 3 屏引导 + 默认预选 + 完成即进会话（`StudyController.kt:883-896`）；最短 6 动作 |
| 引导结构与「点哪里」确定性 | 6.5/10 | 步骤点与当前标签清晰；但屏 1 主 CTA 首帧在折叠下、底部胶囊压视口下缘、无引导截图 |
| 空状态与错误态 | 8/10 | 无词库/错词本/统计/导入错误/数据损坏/高版本 schema 均有文案与动作；TTS 失败仅落胶囊状态 |
| 设置页与导航/按钮 | 8/10 | 分组清晰、破坏性操作独立成卡；语言入口三处、词库「启用集合 vs 当前聚焦」两概念缺文字解释 |
| 中英文案自然度 | 8/10 | 中文整体成熟；英文 tagline 与个别提示有直译腔；SM-2、CSV 列名等术语直给新用户 |
| 完成度与质量守卫 | 9/10 | README:58 记录 139 测试全绿（2026-12-04 口径；当日 13:17 soak 提交 8002c93 前旧口径为 137 测试/17 XML）；本次只读汇总本机 `app/build/test-results/testDebugUnitTest/` 18 个 XML 为 139 tests / 0 failures / 0 errors；spatial-lint strict 0 错 0 警（`README.md:158`） |

## 一、打开应用到学完第一张卡：步数还原

主窗默认尺寸 1120×680dp（`AndroidManifest.xml:54-55`；`StoreScreenScreenshotTest.kt:451-456`）；默认语言简体中文（`Model.kt:185`）；全新安装种子词库后默认激活第一个库 `cet4-core`（`AppContainer.kt:253-257`；`assets/decks/index.json` 顺序）。

| 步 | 用户经历（最短主路径） | 界面/代码事实 | 来源 |
| --- | --- | --- | --- |
| 0 | 从 PICO 启动器打开「空间单词卡」 | `LaunchActivity` 承载 Spatial 主窗；加载门显示应用名 +「加载中…」，2100 张卡解析在 IO 线程；`loaded` 前底部胶囊语言钮禁用 | `WordSpaceRoot.kt:362-383`；`StudyController.kt:290-293` |
| 1 | 引导屏 1「第一步 · 选择词库」 | 顶部步骤点（当前点陶土色 + 当前步骤文字标签）+ 右上「English」语言钮；大字应用名 + tagline；3 张词库单选卡，**CET-4 默认带对勾选中**（`onboardingDeckId` 初值取 `decks.first()`）；卡下提示与两个整宽按钮：主「开始」、次「先导入我的词表」 | `OnboardingScreen.kt:46-87,121-225`；`StudyController.kt:148,290` |
| 2 | 点「开始」进屏 2（先点别的词库卡则 +1 动作） | 「第二步 · 每日新词」；2×2 选项：10 个·轻松 / 20 个·推荐（默认选中）/ 30 个·标准 / 50 个·冲刺；下方实时估算「预计约 7 分钟」（`limit×0.35` 取整，20→7）；底部「上一步」+「开始」 | `OnboardingScreen.kt:228-298`；`Model.kt:224`（DEFAULT_DAILY_NEW=20） |
| 3 | 点「开始」进屏 3 | 「第三步 · 开始学习」摘要卡：「当前词库：CET-4 核心词」、裸值「20 个/天」、手势提示「注视卡片出现高亮，捏合翻面」、键位「1 / 2 / 3 / 4 · 空格」；底部「上一步」+ 主「开始今日学习」 | `OnboardingScreen.kt:301-351`；`Strings.kt:366-377,617` |
| 4 | 点「开始今日学习」 | 写入 `onboardingCompleted=true`、`activeDeckId/activeDeckIds=[cet4-core]`、`dailyNew=20`；引导关闭并**直接 `startTodaySession()`**，不停留今日页 | `StudyController.kt:883-896`；`SPEC.md:197`（「30 秒见到第一张真实卡片」决策） |
| 5 | 第一张卡正面 `state` / `/steit/` | 卡面：词库 chip「CET-4 核心词」、大词、IPA、喇叭钮（`autoSpeak=true` 默认自动朗读）、前 3 张卡显示翻面提示；底部全宽近黑 CTA「显示答案」；顶栏：学习 0/20 + 进度条、撤销（首卡禁用）、详情 ⓘ、统计窗、语言 globe、「结束」 | 截图 `store/screens/real-study-card-front-zh.png`；`StudyScreen.kt:186-253,394-468`；首卡数据 `assets/decks/cet4-core.tsv:2`（state/steit/n/州；状态；情形） |
| 6 | 翻面并评级，第一张卡学完 | 点「显示答案」/点整张卡/凝视捏合/按 Space → 320ms 翻面、160ms 防误触锁后出现四评级：重来 `<1分钟`、困难 `<1分钟`、良好 `10分钟`、简单 `4天`，角标 1–4；点评级或按 1–4 写入 SM-2 与日志，第二张卡立即出现 | 截图 `real-study-card-back-zh.png`；`StudyScreen.kt:554-722,1016-1053`；`Scheduler.kt:107-130` |

**步数结论**：默认选项下，打开应用到第一张卡完成评级共 **6 个界面动作**（屏 1「开始」→ 屏 2「开始」→ 屏 3「开始今日学习」→「显示答案」→ 选评级；启动加载不计动作）；主动改选词库或新词量各 +1 次点选。路径短、默认值温和、无登录与权限拦截，这是首用设计最大优点；`vibelab.yaml` 的审核员测试路径第 1 条与 `docs/ROADSHOW.md:38-42` 也是按此路径编写。

## 二、「不知道点哪里」的时刻

1. **引导屏 1 首帧看不到提交按钮（最主要的上手风险）**。`OnboardingScreen` 根是一个 `verticalScroll` 单列（`OnboardingScreen.kt:46-53`），屏 1 依次堆叠：顶部步骤行（≥60dp 高的语言钮）、34sp 应用名、tagline、步骤标题、欢迎正文、3 张词库卡（每卡约 93dp + 16dp 间距，合计约 311dp）、提示行、60dp 主钮「开始」、60dp 次钮「先导入我的词表」；列间距统一 24dp 共 8 处、自身上下 padding 各 24dp。按令牌尺寸（`WordSpaceTokens.kt:49-75,266-270,314-315`；`UiKit.kt:88-157` 的 `wsHitTarget` 最小 60dp）推算内容总高约 860dp，而主窗内容视口仅约 584dp（1120×680 减去根双层 24dp padding，`WordSpaceRoot.kt:183-197`），主按钮位于内容约 752dp 处——**首帧折叠在下方约 170dp，用户必须滚动才能看到「开始」**。对照之下，五个 Tab 页的骨架在滚动列外有固定标题行并在底部留避让（`ScreenScaffold.kt:92-112`），学习页底部控制区固定（`StudyScreen.kt:175-182`），唯独引导把主 CTA 放进滚动流末尾且无底部安全留白。
2. **底部状态胶囊压住引导视口下缘**。胶囊由 `WordSpaceRoot` 的 `Augment` 常驻锚定窗口底部（`WordSpaceRoot.kt:306-318`，offset y=-24dp），胶囊内语言钮带 60dp 热区，胶囊高约 60dp；按几何推算其覆盖主内容视口底部约 37dp，屏 1 第三张词库卡的「300 张卡片 · 内置词库」计数行正落在该区域附近（与 `real-today-zh.png` 中胶囊压在玻璃下沿的实际渲染一致）。引导屏没有像 `TabScreenScaffold` 那样加 `BottomSafeArea-48` 占位（`ScreenScaffold.kt:111`）。真机 Augment 是否悬浮于面板之外、滚动是否支持凝视/手柄拖拽，**待核**（README:211 真机验收未做）。
3. **首卡提示只教凝视捏合，没提最显眼的「显示答案」按钮可点**。卡面提示 `cardHintFlip`＝「注视卡片出现高亮，捏合翻面」（`Strings.kt:421`；渲染于 `StudyScreen.kt:458-466`，前 3 张卡显示），而底部全宽黑 CTA「显示答案」与整卡点击走同一 `flipCard()`（`StudyScreen.kt:338-344,594-620`）。路演手册自己把「凝视+捏合不稳定」列为首选失败场景、手柄射线与键盘作兜底（`docs/ROADSHOW.md:83-99,168-174`），但界面文案没有告诉用户「也可以点按钮」。若真机凝视高亮/捏合与设计预期有偏差，新用户在第一张卡上会同时面对「提示让我捏卡片」和一个明确按钮，缺少一句等价路径说明。
4. **屏 3 的键位提示是无标签裸串**。「1 / 2 / 3 / 4 · 空格」（`Strings.kt:617`）以 15sp muted 渲染在摘要卡内（`OnboardingScreen.kt:328-333`），没有「键盘快捷键」前缀；对没有键盘的头显用户，这行像工程残留；对有键盘的用户又缺少「空格翻面、1–4 评级」的动词对应（完整映射只在代码注释与路演文档里，`StudyScreen.kt:1007-1015`）。
5. **学习页顶栏首卡即有 5 个控件 + 结束**：撤销（首卡禁用但仍占砖，`StudyScreen.kt:214-223`）、ⓘ 单词详情侧窗（与当前卡信息重复，`WordSpaceRoot.kt:321-333`）、显示器图标（打开 520×720 第二窗口）、globe 语言、「结束」（`StudyScreen.kt:224-251`）。控件都有 `contentDescription` 与 ≥60dp 热区，无障碍合格；但新用户在第一张卡上可能误开统计第二窗口或单词侧窗，关闭路径分别是看板内「关闭统计窗」/顶栏图标再切/侧窗返回（`StoreScreenScreenshotTest.kt` 记录看板含关闭钮），首启引导未预告这些入口。
6. **词库列表行的开关与「学习中」徽标是两套概念且开关无可见文字标签**。整行点击进词库详情（`DecksScreen.kt:164`），右侧 Switch 绑定「是否参与今日队列」（`isDeckEnabled/toggleDeckEnabled`，`StudyController.kt:711-735`），其无障碍标签是「加入今日学习」（`Strings.kt:467`；`DecksScreen.kt:183-193`），但 sighted 用户看不到开关含义文字；陶土「学习中」徽标只标单数 `activeDeckId` 当前聚焦库（`DecksScreen.kt:108,179`），真正的「使用此词库」按钮藏在词库详情里（`DecksScreen.kt:267-279`）。用户容易把开关理解成「设为当前词库」。

## 三、空状态与错误态

整体是本仓的强项，关键路径都有「标题 + 解释 + 动作」闭环，且文案不恐吓：

- **今日无启用词库**：标题「没有启用的词库」+ 说明 + 主钮「去词库选择」+ 次钮「导入词表」（`TodayScreen.kt:177-205`；`Strings.kt:401-403`）。注意全新引导完成后必有一个启用库，此态主要出现在用户手动关掉全部开关后（`StudyController.kt:702-715` 的显式空列表语义）。
- **今日任务完成**：「今日任务已完成」+ 下一张到期时间 + 主钮「学新词」+ 次钮「去错词本看看」（`TodayScreen.kt:235-272`）；计数砖与进度条在首启后即有真实数字结构。
- **错词本空态**：「错词本是空的」+ 规则解释 + 带图标的「开始今日学习」动作（`MistakesScreen.kt:92-102`；`UiKit.kt:449` EmptyState）；「今天没有到期错词」有独立面板（`MistakesScreen.kt:104-114`）。
- **统计空态**：「还没有统计数据 / 完成第一次学习后，这里会出现你的复习记录」（`Strings.kt:561-562`）；保持率样本 <20 显示「样本不足（少于 20 次）」（`Strings.kt:556`）。
- **导入错误态完整**：不可读/无权限/零有效行/超 5MB·20000 行各有专属文案，错误面板提供「重新选择文件」主钮 +「取消」（`ImportScreen.kt:175-207`；`Strings.kt:527-530`）；预览屏编码/分隔符手动覆盖后仍失败有内联错误条（`ImportScreen.kt:260-267`；`Strings.kt:629`）；加载中有「正在读取并解析文件…」。
- **数据损坏/高版本**：主文件损坏从 `.bak` 恢复后今日页顶部暖条「主数据文件损坏，已从备份恢复。」可关闭，重置变体带「重新导入词表」主动作（`TodayScreen.kt:107-121,341-381`；`Strings.kt:405-406`）；读到更高 schema 进入只读模态 + 重试（`WordSpaceRoot.kt:346-355`；`Strings.kt:407-412`）。
- **会话内空/等待态**：队列耗尽有「没有可学习的卡片」卡 +「返回今日」/「词库」双钮（`StudyScreen.kt:847-881`）；学习步等待卡显示倒计时与「结束本次」（`StudyScreen.kt:810-845`）。

不足：① **TTS 失败是最弱的错误态**——默认自动朗读开启，系统语音不可用/缺离线英文数据时只把 `ttsUnavailable` 写进底部胶囊状态（`StudyController.kt:1350-1360`；`Strings.kt:443`「系统语音不可用：请在系统设置中安装离线语音数据。」），无卡内持久提示、无设置页引擎状态；且 `SpeechPlayer.speak` 在引擎尚未初始化时懒初始化并返回 false（`SpeechPlayer.kt:85-90`），冷启动首张卡的自动朗读可能误置不可用状态。真机 TTS 验收本身在 README:211 待办中。② **等待卡对新手偏工程化**：`waitTitle`「学习步等待」、`waitBody`「下一张学习卡将在 N 秒后回来。」（`Strings.kt:440-441`），没有解释这是 1/10 分钟复习步；若首张卡后连续评级使队列进入未来学习步（如全部评「良好」，新卡 Good→10 分钟步，`Scheduler.kt:116-121`），用户会看到最长约 10 分钟倒计时且只有「结束本次」出口。③ 导入向导从引导进入时的结果回选缺陷见问题 2。

## 四、设置页与导航、按钮冗余

设置页按「语言 / 发音 / 学习节奏 / 显示与无障碍 / 数据与隐私 / 数据管理 / 关于」七张卡分组（`SettingsScreen.kt:40-238`），破坏性的「清空全部数据」独立到「数据管理」卡并用 DANGER 色调 + 二次确认（`SettingsScreen.kt:209-217`；`Strings.kt:605-607`），导出 CSV 为主钮、JSON 为次钮且带 busy 禁用，层级清楚；截图 `real-settings-export-zh.png` 与代码一致。可打磨点：

- **语言切换有三个入口、两种交互**：引导屏右上实心玻璃文字钮（`OnboardingScreen.kt:60-64`）；每个 Tab 页顶栏 globe 图标钮（`ScreenScaffold.kt:66-71`，`contentDescription` 是目标语言名）；底部胶囊 ghost globe + 目标语言名（`WordSpaceRoot.kt:121-128`）；设置卡内还有「简体中文 / English」分段（`SettingsScreen.kt:49-68`）。学习会话期间胶囊语言钮被刻意隐藏以避免双权重按钮（`WordSpaceRoot.kt:113-121` 注释），但**引导期间胶囊语言钮可见、引导屏自带语言钮也在**，重复且样式不统一。
- **「导入词表」三处入口**（词库页顶部主 CTA `DecksScreen.kt:87-97`、设置数据卡次钮 `SettingsScreen.kt:161-166`、今日空态 `TodayScreen.kt:194-204`）属合理场景化；但设置卡内导入是无图标描边次钮、与同卡两个导出钮（带下载图标、CSV 为黑底主钮）挤在一起，视觉层级略乱。
- **「关于」信息两处呈现**：三行纯文本「版本 1.0.0 / 开源许可：Apache License 2.0 / 源代码仓库：…」（`SettingsScreen.kt:223-225`；`Strings.kt:611-613`）与下方整宽按钮「开源许可 · 隐私 · 署名」进入法律面板（`SettingsScreen.kt:227-236`）。不算冗余（一行摘要 + 全文入口），但许可行与面板入口语义重叠，可把三行压成「版本 1.0.0 · Apache-2.0」。
- **按钮命名总体无歧义**：「显示答案」「开始今日学习」「结束」（有「结束本次学习？」确认，按钮「结束并查看总结 / 继续学习」，`Strings.kt:417-420`）、「撤销上一次评级」、「重新选择文件」、「全部清空」均动作明确；引导屏 1/2 主钮都叫「开始」（见问题 11）是唯一明显的命名重复。

## 五、中英文案总体评价

优点：全部用户可见文案集中在单一双语键表（`Strings.kt` 共 282 个键成员，ZH/EN 逐键对齐并有 `WordSpaceStringsTest.kt:34-54` 编译期+源码守卫），中文以短句、口语化为主，几乎没有「赋能/闭环/打造」类 AI 腔；按钮名多为动宾结构且与动作一致（「显示答案」「重新选择文件」「全部清空」）；间隔预览、错词规则、恢复提示都把机制讲成人话（如错词本规则 `Strings.kt:535`）。英文整体是自然的产品英语（"Show answer"、"Keep studying"、"No deck enabled"），键位与占位符顺序两语一致。

主要不自然点（均为可低成本替换的文案问题，不涉及功能）：

| 位置 | 现文案（中/英） | 问题 | 建议方向 |
| --- | --- | --- | --- |
| tagline（`Strings.kt:336,643`） | 「在空间里，把单词真正记住」/ "Remember words for real, in space" | 中文是好 slogan；英文是逐字直译，"in space" 易被读成「在外太空」，"for real" 偏口语且与教育产品调性不符 | "Words that stick — in your own spatial study room." / "Remember words for good, inside VR." |
| `obNewHint`（`:370,677`） | 「…到期复习会按记忆节奏自动安排。」/ "Reviews are scheduled by your memory." | 英文 "scheduled by your memory" 是「按记忆节奏」的硬译，英语不这么说 | "Due reviews come back automatically at the right moment for each word." |
| `obWelcomeBody`（`:363,670`） | 「内置词库、SM-2 间隔复习、系统离线发音。无需登录…」/ "Bundled decks, SM-2 spaced repetition and offline system TTS…" | 首屏向新用户直给算法名 SM-2 与系统组件名 TTS，像 README 摘要；英文列表碎片同样工程化 | 改为用户收益句：「2100 张离线词卡已装好，复习节奏按你的记忆自动安排，单词可离线发音。无需登录，戴上头显就能开始。」 |
| `readyKeyHints`（`:617,924`） | 「1 / 2 / 3 / 4 · 空格」/ "1 / 2 / 3 / 4 · Space" | 无标签、无动词，头显用户易当乱码 | 「键盘：空格翻面，1–4 评级，R 重播」/ "Keyboard: Space flip · 1–4 grade · R replay" |
| `waitBody`（`:441,748`） | 「下一张学习卡将在 N 秒后回来。」/ "The next learning card returns in N s." | 「卡回来」略拟人；"N s" 模板生硬 | 「这张卡进入短复习步，N 秒后自动回来。」/ "This card is in a short learning step and returns in N seconds." |
| `exportHint`（`:600,907`） | 中文直接罗列 `word, phonetic, pos, meaning, deck, interval, ease, due, reviews` 九个列名 | 对普通用户是开发者信息；放在主按钮上方增加认知负担（列契约在 README/测试里已有守卫） | 正文只说「CSV 含单词、音标、释义、进度与到期时间」，列名移到次级说明或帮助页 |

## 六、问题清单（共 20 条；工作量 S≤0.5 人日 / M 0.5–1.5 人日 / L>1.5 人日）

### P1 · 影响首用确定性，建议提交前修

**问题 1（严重度：高）引导屏 1 主按钮「开始」与「先导入我的词表」首帧位于折叠下方，底部胶囊遮挡视口下缘**
- 位置：`app/src/main/kotlin/io/github/boulea7/wordspace/ui/OnboardingScreen.kt:46-53,121-225`（根滚动列、屏 1 按钮在 `:205-224`）；叠加层 `ui/WordSpaceRoot.kt:306-318` 与 `ui/WordSpaceRoot.kt:90-130`；尺寸令牌 `tokens/WordSpaceTokens.kt:49-75,314-315`；主窗尺寸 `app/src/main/AndroidManifest.xml:54-55`。
- 描述：按 1120×680dp 主窗与令牌尺寸推算，屏 1 内容约 860dp、视口约 584dp，主 CTA 在内容约 752dp 处，首帧不可见，新用户需自行滚动才能提交；引导列未像 `TabScreenScaffold.kt:111` 那样留底部安全区，常驻胶囊（约 60dp 高、距窗底 24dp）覆盖视口下缘约 37dp，第三张词库卡计数行可能被压。无引导截图可证实现状，真机滚动/遮挡待核。
- 建议：把引导改为「中间滚动内容 + 底部固定操作区」（三屏统一：步骤指示与品牌压缩到顶部，主/次按钮固定在玻璃窗底部安全区之上）；或压缩屏 1（品牌区与步骤标题合并、词库卡改紧凑两行）使主钮在 584dp 内首帧可见；为 `OnboardingScreen` 补 Roborazzi 三屏帧（中文默认、英文、1.3× 大字号）纳入 `store/screens/` 与截图测试。
- 工作量：M（布局重构 + 3–6 张截图测试，约 0.5–1 人日）。

**问题 2（严重度：高）引导内「先导入我的词表」走结果屏主按钮「查看词库」后，不会自动选中导入库，完成引导可能仍学 CET-4，与 SPEC 承诺不符**
- 位置：流程 `state/StudyController.kt:458-459,602-605,629-648,883-896`；结果屏按钮 `ui/ImportScreen.kt:411-427`（主钮「查看词库」`importResultOpen` 在 `:415`，次钮「完成」用通用 `copy.done` 在 `:421-427`）；SPEC 要求 `docs/SPEC.md:185,606`（引导内导入完成「返回引导屏…词库列表中出现导入的词库并自动选中」）。
- 描述：只有次钮「完成」走 `importResultDone()` 并把 `onboardingDeckId` 设为新库、回到引导 step 0（`StudyController.kt:637-648`）；结果屏视觉主按钮是「查看词库」，它调用 `importResultViewDeck()` 跳新词库详情（`:629-634`），不更新 `onboardingDeckId`。用户在详情页即使点「使用此词库」改的是 `settings.activeDeckId`（`:738-747`），引导选中勾仍读 `onboardingDeckId`（`OnboardingScreen.kt:147`）；最后 `completeOnboarding()` 用 `onboardingDeckId` 覆盖 `activeDeckIds=listOf(deckId)`（`:885-892`），导入库被移出今日队列，首卡仍是 CET-4 `state`。
- 建议：引导来源时，结果屏主按钮改为「使用这个词库并继续」（直接 `importResultDone` 语义并确保选中）；或在 `importResultViewDeck` 中当 `importReturnToOnboarding=true` 时同步 `onboardingDeckId` 并返回引导 step 0；`completeOnboarding` 改为合并而非覆盖已启用集合。补一条控制器流程测试覆盖「引导→导入→查看词库→完成引导」。
- 工作量：S–M（约 2–4 小时 + 测试）。

**问题 3（严重度：中高）全新卡上「重来」与「困难」的间隔预览完全相同（均 `<1分钟`），四档评级的后果区分度不足**
- 位置：预览渲染 `ui/StudyScreen.kt:747-784`；调度 `core/Scheduler.kt:107-114`（NEW+AGAIN/HARD 同为 LEARNING step0、`STEP_1_MS`）；标签 `core/Scheduler.kt:252-287`（1 分钟步按契约显示 `<1分钟`）；实证截图 `store/screens/real-study-card-back-zh.png`（重来/困难第二行均 `<1分钟`）。
- 描述：两档对新卡的下次间隔确实相同（差异只在 EF：q=2→2.18 与 q=3→2.36，见 `README.md:29`），但按钮上「实时间隔预览」是本应用核心决策信息，新用户在第一张卡的第一次评级会看到两个后果一模一样的选项，容易困惑「重来和困难到底差在哪」；无障碍完整标签也都是「不到 1 分钟」（`Scheduler.kt:258`）。
- 建议：在引导第 5 步（见第七节文案）用一句话讲清四档含义；按钮副行对 NEW 卡可改为语义化短标（如重来「没记住·马上重练」、困难「吃力·1 分钟后」），或在两按钮长按/语义中补充 EF 影响；不建议改调度数学（与 SM-2/Anki 口径和 139 个测试绑定）。
- 工作量：S（文案 + 可选标签映射，约 2–4 小时）。

**问题 4（严重度：中）首次引导三屏没有任何截图或截图测试，布局与双语文案换行无回归门禁**
- 位置：`app/src/test/kotlin/io/github/boulea7/wordspace/screenshot/StoreScreenScreenshotTest.kt:79-300`（12 个用例覆盖 Today/Decks/Study/Stats/Settings/Legal，无 Onboarding）；`store/screens/` 12 张 PNG 无引导帧；仅 `WordSpaceStringsTest.kt:88-119` 对引导文案做键与拼接断言。
- 描述：本次评审发现的屏 1 折叠、语言钮同行挤压、英文长按钮换行等问题都无法被现有截图流水线捕获；`tools/make_store_assets.py` 与 `store/detail-2.jpg` 的「三步」第一帧用的是词库页而非真实引导（见问题 18）。
- 建议：仿照 `StoreScreenFixtures` 增加 `onboardingStep0/1/2` 三个 Roborazzi 用例（固定 1120×680、ZH/EN、可选 1.3× 字号），断言主 CTA 底边在视口内；把引导帧加入 `store/screens/` 与详情图叙事。
- 工作量：M（测试夹具 + 3–6 帧，约 0.5–1 人日）。

**问题 5（严重度：中）首卡翻面提示只描述凝视+捏合，未告知「点显示答案/点卡片」与键盘等价路径**
- 位置：`Strings.kt:421`（中）/`:728`（英）；渲染条件 `StudyScreen.kt:347,458-466`；同一动作的按钮入口 `StudyScreen.kt:594-620` 与整卡点击 `:338-344`；真机输入验收待办 `README.md:211`；兜底路径 `docs/ROADSHOW.md:83-99`。
- 描述：产品主交互是凝视高亮+捏合，但该链路在 PICO Space Pro 上尚未真机验证（README 如实标注）；界面提示对「用手柄射线或直接点按钮」的用户没有指引，现场若凝视不高亮，用户会按提示反复凝视卡片而不去点近在底部的大黑钮。
- 建议：卡面提示改为双路径，如「注视卡片高亮后捏合翻面，也可以点下方「显示答案」」/ "Look at the card to highlight it and pinch, or tap Show answer below"；屏 3 键位提示保留为可选小字。
- 工作量：S（改 2 条字符串 + 相关截图重录）。

### P2 · 影响理解效率与一致性

**问题 6（严重度：中）英文 tagline 与个别提示有直译腔，影响双语第一印象**
- 位置：`Strings.kt:643`（"Remember words for real, in space"）、`:677`（"Reviews are scheduled by your memory."）；对照中文 `:336,:370`。
- 描述：中文 slogan「在空间里，把单词真正记住」有力且准确；英文逐字翻译后 "in space" 有「外太空」歧义、"for real" 语气轻浮；"scheduled by your memory" 不是自然英语。英文商店物料 `store/screens/real-today-en.png` 整体质量高，但首启引导英文未被截图评审过。
- 建议：采用第七节重写文案中的英文成稿；改后跑英文引导截图人工核对换行。
- 工作量：S（文案）。

**问题 7（严重度：中低）引导屏 3 摘要中「20 个/天」是无标签裸值，键位串无上下文**
- 位置：`OnboardingScreen.kt:320-333`（`labelValue(todayActiveDeck, deckName)` 有标签；紧接 `MetaText(text = copy.limitUnit(...))` 直接渲染「20 个/天」，`Strings.kt:587`/`:894`）；键位行 `:328-333` 用 `readyKeyHints`（`Strings.kt:617,924`）。
- 描述：摘要卡第一行是「当前词库：X」，第二行突然只有「20 个/天」，新用户需回看上一屏才知道是每日新词量；键位串同理缺前缀。
- 建议：第二行改为 `labelValue(copy.newLimit, copy.limitUnit(limit))` →「每日新词上限：20 个/天」或更口语「每天学 20 个新词」；键位行加「键盘快捷键」前缀（见第五节表）。
- 工作量：S。

**问题 8（严重度：低中）首次引导期间存在两个语言切换入口，样式与策略不一致**
- 位置：引导右上按钮 `OnboardingScreen.kt:60-64`（WsButton SECONDARY 实底玻璃，文案为目标语言名）；底部胶囊语言钮 `WordSpaceRoot.kt:121-128`（GHOST 透明 + globe），门禁 `!controller.sessionActive && controller.loaded` 使引导期可见；其他页顶栏 globe `ScreenScaffold.kt:66-71`。
- 描述：同一「切换中英」动作在引导屏出现两次（右上实心钮 + 底部胶囊幽灵钮）；代码注释明确在学习会话期隐藏胶囊语言钮以避免同动作双权重（`WordSpaceRoot.kt:113-121`），引导期却保留了重复。语言切换可逆、成本低，风险小。
- 建议：二选一——移除 `OnboardingScreen` 自带语言钮、统一走全局顶栏/胶囊（引导屏可在顶部行左侧放步骤点、右侧留空或放 globe 图标钮）；或引导期隐藏胶囊内语言钮（复用会话期策略）。
- 工作量：S。

**问题 9（严重度：中）TTS 不可用仅以底部胶囊状态提示，冷启动首张卡可能误报，缺少持久/卡内反馈**
- 位置：`StudyController.kt:271-273`（init 回调置 `ttsReady/ttsUnavailable`）、`:1350-1390`（朗读失败写 `status=copy.ttsUnavailable`）；`speech/SpeechPlayer.kt:35-90`（引擎异步初始化；`speak` 于 `:85-90` 在 `tts==null` 时懒初始化并返回 false）；文案 `Strings.kt:443,750`；设置试听 `SettingsScreen.kt:91-99`。
- 描述：默认 `autoSpeak=true`（`Model.kt:191`），首卡进入即自动朗读；若 TTS 引擎初始化未完成或系统缺英文离线语音（PICO OS 6 真机情况待核），用户听到静默且只在底部胶囊看到一行易被忽略的状态；状态文案本身清楚（引导去系统设置装离线语音），但没有在喇叭钮或设置发音段显示持续状态。README:211 已把真机 TTS 验收列为待办。
- 建议：初始化未就绪时首次 `speak` 不立即置 `ttsUnavailable`（等 init 回调结果）；在设置「发音」卡显示引擎状态行（可用/不可用 + 系统设置指引）；卡面喇叭钮在不可用时给一次性内联提示；真机验收时优先验证英文 TTS。
- 工作量：M（状态机微调 + 设置状态行 + 测试）。

**问题 10（严重度：中）词库列表行开关无可见文字标签，「参与今日队列（可多选）」与「当前聚焦词库（单选徽标）」两个概念混淆**
- 位置：`ui/DecksScreen.kt:158-195`（整行 clickable 进详情 `:164`；Switch `:183-193` 仅 `contentDescription=deckEnable`）；徽标 `:179` 读 `settings.activeDeckId`；语义实现 `StudyController.kt:711-747`（`activeDeckIds` 集合 + `activeDeckId` 聚焦）；SPEC 词库页开关口径见 `docs/SPEC.md` 词库节。
- 描述：sighted 用户看到开关却没有「这是干什么」的文字；「学习中」陶土徽标只挂在单个库上，而开关可以同时开三个（截图 `real-decks-zh.png` 夹具三开关全开、仅 CET-4 有徽标）。新用户可能以为开关=设为当前词库，或困惑为何三个都开着却只有一个「学习中」。
- 建议：列表开关旁加极简可见标签或在页顶 hint 补一句「开关决定哪些词库进入今日学习；点词库行进入详情可设为当前词库」；或把徽标改为与启用集合一致的「已加入」、把「当前」语义移到详情页主按钮（现状 `DecksScreen.kt:267-279` 已有「使用此词库」）。
- 工作量：S–M（文案 + 行布局微调）。

### P3 · 打磨、物料与证据覆盖

**问题 11（严重度：低）引导屏 1、屏 2 主按钮都叫「开始」，缺少「下一步」语义**
- 位置：`Strings.kt:364`（`obStart="开始"`）/`:671`（"Get started"）；使用于 `OnboardingScreen.kt:205-214`（屏 1）与 `:288-296`（屏 2）；屏 3 主钮为 `obBegin`「开始今日学习」（`:340-349`）。
- 描述：用户连续两次看到同名「开始」，屏 2 的「开始」实际是进入确认摘要而非开始学习；步骤点标签已表明进度，但按钮本身不表达前进。
- 建议：屏 1/屏 2 主钮改为「下一步」/「Continue」（屏 2 也可用「查看摘要」），屏 3 保留「开始今日学习」/「Start today's session」；同步 `WordSpaceStringsTest.kt:95-96` 若有断言（当前只断言 limit 文案，不受影响）。
- 工作量：S。

**问题 12（严重度：低）`obWelcomeTitle` 是死文案键，两语都赋值但 UI 无引用**
- 位置：声明 `Strings.kt:42`；中文赋值 `:362`「欢迎使用空间单词卡」、英文 `:669`「Welcome to WordSpace」；全 `app/src/main/kotlin` 检索无 UI 引用（屏 1 品牌区实际用 `appName` 34sp + `tagline`，`OnboardingScreen.kt:67-79`）。
- 描述：键表有 260+ 成员且有对齐测试，死键不影响功能，但会让后续文案维护者误以为欢迎标题已上线；也浪费了一个更像「屏标题」的文案位。
- 建议：二选一——屏 1 在应用名上方/下方使用 `obWelcomeTitle` 作为步骤区标题（注意与 `obStepDeck`「第一步 · 选择词库」的层级，避免两个标题）；或删除该键并在键表测试中移除对应预期（接口成员删除后编译强制两语同步）。
- 工作量：S。

**问题 13（严重度：低中）引导词库卡缺少 SPEC 设想的简介与词类标签，选择决策信息不足**
- 位置：卡片 meta 仅渲染「`{n} 张卡片 · 内置词库`」（`OnboardingScreen.kt:197-200`）；`assets/decks/index.json` 只有 id/标题/文件/数量/source，无简介；`Deck.descZh/descEn` 默认空（`core/Model.kt:68-69`），仅词库详情页有条件渲染（`DecksScreen.kt:257-259`）；SPEC 要求见 `docs/SPEC.md:186`（每张显示词库名、简介、卡片数、词类标签如「考试」「日常」）。
- 描述：中文用户凭「CET-4 核心词/CET-6 核心词/日常高频 300 词」名称已能选择；英文用户与「三库难度/先后关系」缺少一句话说明，1000/800/300 的词量差异有展示但适用人群没有。
- 建议：在 `index.json` 增加双语 `desc_zh/desc_en`（如「四级高频核心，零基础打基础」/「CET-4 high-frequency core for beginners」），经 `BundledDecks` 解析到 `Deck.desc*` 并在引导卡第二行展示；第七节文案已给三库简介成稿。
- 工作量：S（数据 + 解析 + 一行 UI + 测试）。

**问题 14（严重度：低）学习步等待卡文案工程化、只有「结束本次」出口，长等待无解释**
- 位置：`ui/StudyScreen.kt:810-845`；文案 `Strings.kt:440-442`（中）/`:747-749`（英）；等待来源 `StudyController.kt:1143-1179`；新卡 Good→10 分钟步 `Scheduler.kt:116-121`。
- 描述：当队列中暂无立即到期卡、但有 1/10 分钟学习步卡时进入等待卡，倒计时为真实秒数（可能数百秒）；卡片只说「学习步等待」，新用户不知道这是间隔重复的正常环节，也没有「等待期间可做什么」。
- 建议：文案改为解释性（见第五节表），并可在等待卡加一行「该卡会在短复习步后自动回到本会话」；保留「结束本次」；不建议提供跳过等待（会破坏调度）。
- 工作量：S。

**问题 15（严重度：低）部分用户可见文案直给技术术语与数据契约**
- 位置：引导正文 `Strings.kt:363,670`（SM-2、系统离线 TTS）；设置导出说明 `:600,907`（九个 CSV 列名原样外露）；导入格式说明 `:532,839`（中英混排 "Anki Notes in Plain Text"）；卡片详情「难度系数 EF」` :484,791`。
- 描述：产品面向 PICO 商店普通用户与评委，工程术语在 README/审核备注里合适，但首启与设置主文案应先说收益；EF/列名对进阶用户有价值，可保留在详情/帮助层级。
- 建议：首启文案去术语（第七节成稿）；导出 hint 正文改为用户语言、列名保留为等宽小字或折叠；卡片详情 EF 行可加一句「算法用的难度值，越高越简单」（可选）。
- 工作量：S。

**问题 16（严重度：低）学习页顶栏首卡控件密度高，缺少对第二窗口/详情入口的首次预告**
- 位置：`StudyScreen.kt:186-253`（Undo/Info/Computer/Globe/End 五控件）；第二窗口开关 `WordSpaceRoot.kt:147-167,306-318`；单词详情侧窗 `WordSpaceRoot.kt:321-333`。
- 描述：所有控件无障碍语义与热区合格，禁用 Undo 也有自管视觉（`UiKit.kt:187-205`）；但首卡阶段用户还没建立「统计窗/单词详情」心智，顶栏一排图标中显示器图标会打开独立空间窗口，误开后虽可关闭但首用路径被打断。
- 建议：首会话前 3 张卡（与翻面提示同阈值 `gradedCount<3`）可将 Info/统计窗入口弱化或在屏 3 引导文案中预告「学习中可随时打开实时统计窗」；或保持现状但确保图标 `contentDescription` 在凝视 hover 时可读（真机待核）。
- 工作量：S–M。

**问题 17（严重度：中（质量覆盖））12 张商店截图仅 1 张英文，引导与学习评级英文无渲染回归**
- 位置：`store/screens/` 文件清单（仅 `real-today-en.png` 为英文）；截图测试 `StoreScreenScreenshotTest.kt:81-300`（英文用例仅 `realTodayEnglish`）；双语键对齐测试 `WordSpaceStringsTest.kt` 只做源码/键存在断言。
- 描述：本次重写的英文引导（更长的句子、5 步文案）在 944dp 引导宽、60dp 按钮、1.3× 字号下是否换行/截断没有截图门禁；项目已有 Roborazzi 流水线，补帧成本低。
- 建议：文案落地后重跑 `./gradlew :app:recordStoreScreens`（`store/README.md` 有命令），至少新增英文引导三屏、英文卡背评级、英文设置数据卡三帧并人工核对。
- 工作量：M（含文案调整后的重录与核对）。

**问题 18（严重度：低）商店「核心三步」图与路演手册把词库页当作「选择词库」步骤，且阶段叙述与实际三屏引导不一致**
- 位置：`store/detail-2.jpg`（01 帧为 `real-decks-zh.png` 富夹具状态：三开关全开、带 18/1000 等进度；底部 caption「首启引导：欢迎 → 选择词库 → 每日新词量 → 第一张卡」（与 `tools/make_store_assets.py:966` 合成原文一致））；合成映射 `store/README.md` 映射表（detail-2 = decks + study front + back）；路演步骤 `docs/ROADSHOW.md:38`（「欢迎页点『开始』→ 选择『CET-4 核心词』→ 每日新词选 20」暗示存在独立欢迎页）。
- 描述：真实首启是单屏三合一（品牌 + 选词 + 「开始」），没有独立「欢迎页」；detail-2 的 01 画面是引导完成后的词库管理页（且是脚本化富状态，`store/README.md` 已声明各帧夹具独立、数字不一致）。物料本身诚实标注为真实 Compose 渲染而非真机截图（`README.md:117-126`），但叙事上把管理页当成首启选词，评审若对照真机首启会发现画面不同。
- 建议：补引导截图后把 detail-2 的 01 换成真实 Onboarding 屏 1；同步修正 `ROADSHOW.md:38` 为实际三屏连点路径（默认已选 CET-4/20，可直接连点两个「开始」）；caption 改为「引导三步：选词库 → 定每日量 → 开始学习」。
- 工作量：S（文档/脚本重合成，`tools/make_store_assets.py` 重跑）。

**问题 19（严重度：低）首启语言默认简体中文且不跟随系统 locale，英文系统用户首屏为中文**
- 位置：默认值 `core/Model.kt:185`（`val language: String = AppLanguage.ZH.code`）；加载后按持久化设置取文案 `StudyController.kt:294,320`；全仓未见 `Locale.getDefault()` 首启检测；启动器资源 `app/src/main/res/values-en/strings.xml` 仅切换 `app_name`。
- 描述：产品立项面向 PICO 中国区商店（`README.md:19-24` 调研口径），默认中文是合理的产品决策；且引导右上有醒目的「English」目标语言钮、切换即时生效。但英文系统/英文评审设备上第一屏是中文，可能影响第一印象与审核路径（`vibelab.yaml` 审核路径第 5 条才测语言切换）。
- 建议：若面向国际评审，可在首启未完成时按系统 locale 给默认语言（`Locale.getDefault().language` 以 `en` 开头则 EN），用户手动切换后持久化不再跟随；或保持现状但在商店英文描述中说明支持中英切换。是否刻意保留中文默认**待核**（无注释说明）。
- 工作量：S（约 1–2 小时 + 测试）。

**问题 20（严重度：低（提交准备））发行主体/联系邮箱/隐私政策网址等用户专属信息在仓内以 GitHub Issues 替代，表单若强制要求需补占位信息**
- 位置：`vibelab.yaml:82` 注释「contact_email 不填写：联系方式走 GitHub Issues（公开仓），不写入真实邮箱」；`PRIVACY.md:55-57` 联系渠道仅 GitHub Issues；应用内法律面板含随包中文隐私政策 `app/src/main/assets/legal/privacy.md` 与入口 `Strings.kt:636,943`。
- 描述：本评审按公共规则不编造主体与联系方式；若 Vibe Lab/Space Program 网页表单要求发行主体、联系邮箱或可访问的隐私政策 URL，需要用户提供，报告与后续文案中应以 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位，不得填入虚构信息。另建议在引导末屏或设置「关于」中让隐私政策入口更可发现（当前路径为 设置 → 关于 →「开源许可 · 隐私 · 署名」→ 隐私政策，三级）。
- 建议：提交前由用户确认表单字段；如需首启隐私告知，可在屏 1 底部加一行「全程离线 · 无登录 · 数据只存本设备」（现有 `offlineNote` 文案 `Strings.kt:596` 可复用），不新增弹窗。
- 工作量：S（信息补齐 + 可选一行文案）。

## 七、重写后的首次使用 5 步引导文案（中英成稿）

设计原则：每步只讲一件事；先给用户收益再给操作；术语全部换成大白话（SM-2→「按记忆节奏安排」、TTS→「离线发音」）；数字与代码一致（2100＝1000+800+300，`assets/decks/index.json`；时长估算 `新词数×0.35` 分钟，`OnboardingScreen.kt:276`；评级间隔来自 `Scheduler.kt:107-130`）；手势与按钮/键盘三条路径都交代；不使用任何第三方游戏或影视 IP 名称。可落地为 5 个新引导屏，也可把第 1 步并入现有屏 1 品牌区、第 4–5 步并入现有屏 3 摘要卡。

### 第 1 步 · 欢迎（Welcome）

- 中文标题：欢迎使用空间单词卡
- 中文正文：2100 张词卡已经随应用装好——四级核心 1000 张、六级核心 800 张、日常高频 300 张。不用注册账号，应用不联网；你的学习记录只存在这台头显里。
- 中文主按钮：开始
- 中文辅助行（底部小字）：全程离线 · 无登录 · 无广告 · 开源（Apache-2.0）
- English title: Welcome to WordSpace
- English body: 2,100 word cards come built in — 1,000 CET-4 core words, 800 CET-6 core words and 300 everyday words. No account and no internet connection; your progress stays on this headset.
- English primary: Get started
- English helper line: Fully offline · No sign-in · No ads · Open source (Apache-2.0)
- 落点：替换/启用 `obWelcomeTitle`（问题 12）；语言切换保留本屏右上角「English / 中文」，但建议移除底部胶囊的重复语言钮（问题 8）。

### 第 2 步 · 选一个词库（Choose a deck）

- 中文标题：先从哪个词库开始？
- 中文正文：三个词库都按考试频率和日常使用筛选。默认选中「CET-4 核心词」，适合系统打基础；以后随时能在「词库」里切换、同时启用多个词库。你也可以现在导入自己的 CSV / TSV 词表。
- 词库卡副标题（建议写入 `index.json` 新增双语简介，问题 13）：
  - CET-4 核心词 · 1000 张：四级高频核心，适合从零打基础 / CET-4 Core · 1,000 cards: high-frequency CET-4 words, ideal for building a foundation
  - CET-6 核心词 · 800 张：六级进阶词汇，建议有四级基础后使用 / CET-6 Core · 800 cards: advanced CET-6 vocabulary, best after CET-4
  - 日常高频 300 词 · 300 张：生活里最常用的 300 个词 / Daily High-Frequency 300 · 300 cards: the 300 words you use most in daily life
- 中文主按钮：就用这个词库，下一步
- 中文次按钮：我有自己的词表，先导入
- English title: Pick your first deck
- English body: The three decks are built from exam frequency and everyday usage. "CET-4 Core" is selected by default — a good place to start. You can switch decks or enable several at any time in Decks. You can also import your own CSV / TSV list right now.
- English primary: Use this deck — Continue
- English secondary: Import my own list first
- 落点：主按钮文案由 `obStart`「开始」改为「下一步」语义（问题 11）；本屏必须保证主/次按钮首帧可见（问题 1）；引导内导入结果的主路径回选修复见问题 2。

### 第 3 步 · 定每天的量（Set your daily pace）

- 中文标题：每天学多少个新词？
- 中文正文：选一个你能坚持的量。新词和到期复习会排在一起：每张卡都会按你回忆的程度，在合适的时间自动回来——记得越牢，间隔越久。20 个是多数人的推荐起点，大约 7 分钟。
- 选项（保留现有四档，副行可带实时估算）：10 个 · 轻松（约 4 分钟）／20 个 · 推荐（约 7 分钟，默认）／30 个 · 标准（约 11 分钟）／50 个 · 冲刺（约 18 分钟）
- 中文按钮：上一步 ｜ 下一步
- English title: How many new words per day?
- English body: Choose a pace you can keep. New words and due reviews are scheduled together: each card comes back at the right moment based on how well you remembered it — the stronger the memory, the longer the gap. 20 words is the recommended start, about 7 minutes.
- Options: 10 · Light (~4 min) ／ 20 · Recommended (~7 min, default) ／ 30 · Standard (~11 min) ／ 50 · Intensive (~18 min)
- English buttons: Back ｜ Continue
- 落点：估算分钟数与 `OnboardingScreen.kt:276` 公式一致（10→4、20→7、30→11、50→18）；现有 `obNewHint` 的「5–8 分钟」与 20 档动态估算 7 分钟相容，可保留或换成上面的正文。

### 第 4 步 · 第一张卡怎么翻（How the first card works）

- 中文标题：看单词，想意思，再翻面
- 中文正文：卡正面是单词、音标和发音；点喇叭可以重听，默认每张新卡会自动朗读。先在心里回想释义，再翻面看答案。翻面有三种方式：注视卡片等高亮后捏合；用手柄射线点卡片或底部「显示答案」；接了键盘就按空格。卡片不会自动消失，节奏由你掌握。
- 卡面提示改写（替换 `cardHintFlip`，前 3 张卡显示）：注视卡片高亮后捏合翻面，也可以点「显示答案」
- 中文主按钮：我知道了
- English title: See the word, recall the meaning, then flip
- English body: The front shows the word, its phonetic spelling and pronunciation; tap the speaker to replay, and new cards are read aloud automatically by default. Try to recall the meaning before flipping. Three ways to flip: look at the card until it highlights and pinch; point a controller ray at the card or "Show answer"; or press Space on a keyboard. Cards never advance on their own — the pace is yours.
- Rewritten card hint (replaces `cardHintFlip`): Look at the card until it highlights, then pinch — or tap Show answer
- English primary: Got it
- 落点：对应问题 5；手势/按钮/键盘三路径与 `StudyScreen.kt:338-344,594-620,1030-1037` 的真实回调一致，不承诺未验收的真机眼动效果。

### 第 5 步 · 诚实评级，复习自动安排（Rate honestly）

- 中文标题：翻面后，按记住的程度选一档
- 中文正文：四个按钮上都写着这张卡下次出现的时间，按真实回忆选择即可：
  - 重来（快捷键 1）：完全没记住，1 分钟后再练；
  - 困难（2）：想了很久才想起，很快会再出现；
  - 良好（3）：正常回忆起来，10 分钟后进入下一步；
  - 简单（4）：一眼认出，4 天后再见。
  一张卡累计两次「重来」会自动进入错词本，连续三次通过就自动移出。键盘还可以按 R 重播发音、Esc 返回。
- 中文键位辅助行（替换 `readyKeyHints`，带标签）：键盘快捷键：空格翻面 · 1–4 评级 · R 重播 · Esc 返回
- 中文主按钮：开始今日学习（直接进入第一张卡 `state`）
- English title: After flipping, rate how well you remembered
- English body: Each button shows when the card returns, so rate honestly:
  - Again (1): you did not remember it — back in under a minute;
  - Hard (2): you struggled — it returns soon;
  - Good (3): you recalled it normally — next step in 10 minutes;
  - Easy (4): you knew it instantly — back in 4 days.
  A card graded Again twice goes into your Mistake book automatically and leaves after three consecutive passes. Keyboard: R replays audio, Esc goes back.
- Rewritten key-hint line (replaces `readyKeyHints`): Keyboard: Space flip · 1–4 grade · R replay · Esc back
- English primary: Start today's session (lands on the first card, "state")
- 落点：四档间隔与 `Scheduler.kt:107-130`、截图 `real-study-card-back-zh.png` 完全一致；「重来/困难」新卡预览相同的问题（问题 3）由本步的语义解释弥补，调度数学不动。

### 落地与验收建议

1. 文案替换集中在 `WordSpaceStrings.kt`：改写 `tagline`、`obWelcomeBody`、`obNewHint`、`cardHintFlip`、`readyKeyHints`、`waitBody` 与第六节表格中的 6 条；新增 `obStepWelcome` 与三个 `obDeckDesc*`（或扩 `index.json` 双语简介）。ZH/EN 必须同步，`WordSpaceStringsTest` 的键对齐守卫会强制实现。
2. 布局先修问题 1（固定底部 CTA 或压缩屏 1）与问题 7（摘要标签），再补问题 4 的引导截图测试；文案变长后以英文 + 1.3× 字号帧核对不截断。
3. 流程修复问题 2 后，按 `vibelab.yaml` `review_notes` 第 1 条与 `docs/ROADSHOW.md:2.1` 在真机走一遍「引导 → 第一张卡 → 评级」，并按 README:205-215 完成凝视/捏合与 TTS 真机验收；本评审所有布局几何结论在真机帧出来前标「待核」。
4. 商店/路演物料同步：`store/detail-2.jpg` 第 01 帧替换为真实引导屏 1（问题 18），`ROADSHOW.md:38` 步骤描述改为实际三屏；提交表单若要求主体与联系方式，使用 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位，仓内现状为 GitHub Issues 渠道（`PRIVACY.md:55-57`、`vibelab.yaml:82`）。

---

评审依据文件均在 `/Users/ln/Developer/Personal/wordspace-xr/` 下；截图证据在 `/Users/ln/Developer/Personal/wordspace-xr/store/screens/`。本报告为只读评审产出，未修改 WordSpace 仓库任何文件，未运行 adb 或应用。
