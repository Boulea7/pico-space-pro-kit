# 云息 Cloudbreath XR · 首次使用与文案评审（uiux_r3）

- 评审日期：2026-12-04
- 评审对象：`/Users/ln/Developer/Personal/cloudbreath-xr`（云息 Cloudbreath v0.1.0，PICO Space Pro / PICO OS 6，Kotlin + PICO Spatial SDK 6.3.4）
- 任务范围：首次使用路径（第一次呼吸的步数）、三种节律说明、非医疗声明位置、空状态、文案自然度；产出评分、最多 20 条问题、中英重写引导文案
- 证据来源（均为本机文件）：`README.md`、`PRIVACY.md`、`vibelab.yaml`、`docs/ROADSHOW.md`、`docs/VIBELAB_RULES.md`、`app/src/main/kotlin/io/github/boulea7/cloudbreath/i18n/CloudbreathStrings.kt`（中英全量文案，下称 `Strings.kt`）、`ui/BreathStageScreen.kt`、`ui/SettingsSubwindow.kt`、`ui/Overlays.kt`、`ui/JournalWindow.kt`、`ui/CloudCanvas.kt`、`core/CloudbreathSettings.kt`、`core/BreathPatterns.kt`、`core/SessionProgram.kt`、`state/CloudbreathController.kt`、`platform/LaunchActivity.kt`、`app/src/test/.../screenshot/StoreScreenFixtures.kt`、`store/screens/` 11 张截图、`tools/make_poster.py` 商店文案
- 证据边界：只读评审，未运行应用、未执行 adb、未做真机验证；截图是 Roborazzi/Robolectric 在 JVM 渲染的同一套 Compose 树（`store/README.md:150,184`），布局结论由截图与源码互证；推断处标「待核」

## 总体评分：7.0 / 10

一句话结论：**第一次呼吸的路径足够短**——默认配置（共振呼吸 5 分钟、无序列）下，新用户打开应用后只需一次「开始」动作即可进入带相位文字与倒计时的呼吸引导；视觉完成度、双语覆盖与闭环文案都属上乘。但产品内**没有任何首次引导或节律科普**，**非医疗/安全声明只存在于内部路演稿、应用内与商店物料均缺失**，选中练习序列后左侧节律/时长选中态与实际序列矛盾，进行中锁定提示被底部淡出遮罩压到近乎不可读。补齐下列 P1 项后预计可达 8.5/10。

| 评审维度 | 评分 | 主要依据 |
| --- | --- | --- |
| 第一次呼吸步数与可达性 | 8/10 | 默认值温和合理、1 次动作开始；但零引导、输入方式提示单一、音景默认开启但首屏不可见 |
| 三种节律说明清晰度 | 6/10 | 时长参数与代码逐毫秒一致；卡面只有数字、「吸屏呼屏」费解，无体感/适用场景/安全提示 |
| 非医疗声明与安全提示位置 | 3/10 | 应用字符串、设置、隐私政策、商店清单、海报文案均无声明；仅 `docs/ROADSHOW.md:88` 内部问答有一句 |
| 空状态 | 8/10 | 日历空状态文案自然、占位完整；但空记录卡无行动入口，主窗口无首次预期说明 |
| 文案自然度与中英一致性 | 7.5/10 | 整体简洁克制、英文质量高；个别格式（0分30秒）、简称不一致、开发者文件名外露 |
| 状态反馈与提示可读性 | 6/10 | 暂停/结束/完成文案完整；序列选中态矛盾、锁定提示被淡出遮罩压暗 |

## 一、第一次呼吸的步数还原（基于代码默认值与截图）

| 步 | 用户经历 | 界面/代码事实 | 来源 |
| --- | --- | --- | --- |
| 0 | 从 PICO 启动器打开「云息」 | 中文系统应用名「云息」，英文资源为「Cloudbreath」；`LaunchActivity` 直接承载主窗口，无首启欢迎页/引导弹窗/首次标记（全仓检索 `onboard/firstRun/欢迎/引导` 仅命中注释与测试说明） | `app/src/main/res/values-zh-rCN/strings.xml`、`values-en/strings.xml`；`platform/LaunchActivity.kt:14-31` |
| 1 | 首屏默认配置 | 简体中文；节律默认「共振呼吸」（`BreathMode.DEFAULT = RESONANT`）；时长默认 5 分钟；提示音开、音量 35%；雨声开、音量 40%，鸟鸣/风关；触觉开；未选序列 | `core/CloudbreathSettings.kt:36-50,96-97`；`core/BreathPatterns.kt:54,99`；截图 `store/screens/real-stage-ready-zh.png`（共振蓝勾、5 分钟蓝底、提示音 35%） |
| 2 | 开始第一次呼吸（最短路径） | 点蓝色「开始」按钮，或注视云团捏合，或按 Space；三者汇聚到 `toggleSession()→startSession()`，立即进入 RUNNING：相位「吸气」+ 44sp 倒计时、剩余 mm:ss、周期数、进度条 | `ui/BreathStageScreen.kt:1173-1179,1352-1378,229-237`；`state/CloudbreathController.kt:298-325`；截图 `real-stage-inhale-zh.png`（吸气 2 / 剩余 04:58 / 第 1 个周期） |
| 3 | 练习中跟随引导 | 相位词 吸气/屏息/呼气 与秒数同步切换；暂停显示「已暂停」徽标并冻结，CTA 变「继续」；结束有二次确认；自然到点弹完成面板并自动打卡 | `Strings.kt:191-203`；`ui/Overlays.kt:66-141,223-375`；截图 `real-stage-paused-zh.png`、`real-completion-zh.png` |
| 4 | 首次打卡与回看 | 完成面板显示模式时长与连续天数/累计分钟/本月打卡；「查看打卡日历」打开第二窗口，空态有引导文案 | `ui/Overlays.kt:283-372`；截图 `real-journal-empty-zh.png` |

步数结论：**「打开 → 点开始」共 2 个界面动作（含启动）即可完成第一次呼吸**，且默认共振节律无屏息、周期约 10.9 秒，对新手最友好（参数见 `core/BreathPatterns.kt:94-95,126-131`）。这是首次体验最大的优点。

但首屏把 6 组配置（练习序列、节律、时长、音景、提示音、顶部导航）一次性平铺，没有任何「第一次建议这样做」的渐进引导；READY 云团是**静态待机姿态**（`BreathCloud` 在非活跃状态固定 `READY_SCALE≈0.92`，无独立动画时钟，`ui/CloudCanvas.kt:29-30,42-47`），即停在主窗口时云不会自行呼吸。路演分镜写的「停在云息主窗口；不操作，让云团自己呼吸」（`docs/ROADSHOW.md:11`）与该实现不一致——该句描述的 0:00–0:20 钩子画面实际需要先开始练习（此为路演文档问题，是否现场另有演示安排待核）。

## 二、三种节律的说明是否清楚

卡面文案与代码参数完全一致（这是优点，无夸大数字）：

| 节律 | 现中文卡面副标题（`Strings.kt:173-177`） | 现英文副标题（`Strings.kt:313-316`） | 代码实际相位（`core/BreathPatterns.kt:86-131`） |
| --- | --- | --- | --- |
| 4-7-8 呼吸 | 吸 4 · 屏 7 · 呼 8 秒 | Inhale 4 · Hold 7 · Exhale 8 | 吸 4000ms → 屏息 7000ms → 呼 8000ms，周期 19s |
| 方块呼吸 | 吸屏呼屏 4-4-4-4 | Inhale-Hold-Exhale-Hold 4-4-4-4 | 吸/屏/呼/屏各 4000ms，周期 16s |
| 共振呼吸（默认） | 约每分钟 5.5 次 | ~5.5 breaths per minute | 吸 5500ms → 呼 5400ms，周期 10.9s |

清晰度评估：

1. **数字准确、可核验**：商店描述与 README 的节律参数和 `BreathPatterns` 常量逐一对应（`README.md:15-17`；`vibelab.yaml:31`），倒计时取整有单测口径（`docs/ROADSHOW.md:88`）。
2. **卡面只回答「几秒」，不回答「怎么练、选哪个」**：没有任何文案说明云团胀缩与呼吸的映射（云变大=吸气、变小=呼气）、用鼻还是口、屏息时做什么，也没有三种节律的体感差异与适用场景（如共振最平缓适合日常、方块四段等长适合专注、4-7-8 屏息最长适合睡前但对新手有挑战）。首次用户只能靠开始后的相位词跟随。
3. **「吸屏呼屏 4-4-4-4」是全稿最费解的中文**：「屏」单字作动词在界面其他位置都写作「屏息」（`Strings.kt:192`），卡面压缩成「屏」后，新用户可能读不出是「屏息」，也数不清是四个相位；英文 "Inhale-Hold-Exhale-Hold" 反而更清楚。
4. **缺少安全提示**：4-7-8 含 7 秒屏息，呼吸练习类应用的通行做法是提示「如头晕、胸闷或不适请停止并恢复正常呼吸」。当前应用内无此类文案（全仓检索 `不适/头晕/安全/禁忌` 无用户可见命中）。
5. **序列说明被藏了一层**：两张序列卡卡面只有名称 + 总分钟（「睡前放松 / 8 分钟」「快速重置 / 6 分钟」，截图 `real-stage-ready-zh.png`）；构成文案「共振 3 分钟 → 4-7-8 5 分钟」只在**选中后**出现在卡下一行 muted 文本（`BreathStageScreen.kt:741-752`）。`ProgramSequenceChip` 内部其实取到了 `sequence`，但只写进无障碍 `contentDescription`，没有渲染给 sighted 用户（`BreathStageScreen.kt:1036,1049`）。
6. **序列与手动选择的选中态矛盾（实证）**：点选序列只写 `lastProgramId`，不改 `lastMode/lastDurationMinutes`（`CloudbreathController.kt:215-218`）；而节律卡勾选读 `settings.lastMode`、时长勾选读 `settings.lastDurationMinutes`（`BreathStageScreen.kt:762,784`）。截图 `real-stage-program-zh.png` 中「睡前放松」已选中、舞台正在「序列 2/2 · 4-7-8 呼吸」，左侧节律卡却仍勾在「共振呼吸」、时长仍勾「5 分钟」（测试夹具 `StoreScreenFixtures.kt:98-126` 只设 `lastProgramId=bedtime`、保留默认 mode/duration，与真实用户点选路径同构）。更明显的是「快速重置」首段是方块呼吸（`SessionProgram.kt:75-82`），但选中该序列后卡面高亮的仍是默认「共振呼吸」。用户会误判当前节律由哪组控件决定。

## 三、非医疗声明的位置（任务重点）

事实核查结果：**产品内与商店物料中不存在任何非医疗/安全声明**，唯一一句在内部路演准备文档里。

- 应用全部用户文案集中在 `Strings.kt`（中英各约 130 个字段），无 `medical/医疗/治疗/诊断/免责/不适` 相关字段；设置子窗口「数据与隐私」只有离线与本地存储说明（`Strings.kt:268` 中文、`:408` 英文；渲染位置 `SettingsSubwindow.kt:277-284`），「关于」只有版本与许可（`Strings.kt:275-276,415-416`；`SettingsSubwindow.kt:315-329`）。
- `PRIVACY.md` 全文 104 行讲数据处理，第 10-11 行定位为「完全离线的空间呼吸练习应用」，第 76-80 行有未成年人保护段，但**没有**「非医疗设备、不替代专业医疗建议」声明。
- 商店清单 `vibelab.yaml` 的 slogan（:24）与 description（:28-37）通篇是功能与工程参数，无免责句；海报脚本 `tools/make_poster.py:347-404` 的标题/卖点文案同样无声明；`README.md` 也无。
- 唯一的非医疗表述在路演问答 Q2：「云息是练习工具，不是医疗设备，不提供诊断或治疗建议。」（`docs/ROADSHOW.md:88`）——这是给演示者的口径，用户和审核员在应用内/商店页都看不到。
- 本机商店规则调研 `docs/VIBELAB_RULES.md:432` 只规定内容不得含「违法医疗」等红线，未查到对放松类应用强制免责声明的明文（平台当期表单是否要求健康类声明：**待核**，建议提交前在 Vibe Lab 表单/FAQ 核对）。

判断：呼吸/放松类应用在各平台通常以「wellness/放松工具，不构成医疗建议」作为标准免责；云息文案本身没有任何疗效承诺（未出现治疗焦虑/失眠/抑郁等字样，这一点是安全的），但**声明缺位**会让审核与用户在「4-7-8 屏息 7 秒」这类练习前缺少安全预期，也浪费了把 ROADSHOW 里那句诚实口径产品化的机会。建议落点（按优先级）：① 设置 →「关于」顶部或「数据与隐私」段后新增「使用提示」小段（应用内永久可见、不打断首启）；② `vibelab.yaml` 商店描述末尾加一句；③ 可选在首次开始前的轻引导卡底部放一行。需要发行主体与联系邮箱处用占位符 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`（当前 `vibelab.yaml:58` 的 `contact_email` 仍是注释模板 `you@example.com`，PRIVACY.md 仅给仓库 Issues 链接）。

## 四、空状态

- 打卡日历空状态文案「完成第一次练习后，这里会出现打卡记录」（`Strings.kt:244`）/ "Complete your first session and your check-ins will appear here."（`:383`）自然、有预期管理；空态下四指标全 0、近 7 天为 3dp 零值占位柱（`JournalWindow.kt:496-498`）、月历正常显示当月且今天有蓝色 rim 标记（截图 `real-journal-empty-zh.png`，2026 年 12 月 4 日），信息结构完整，没有「白屏/报错」感。
- 不足：空记录卡是 `minHeight=160dp` 的居中文字卡（`JournalWindow.kt:409-429`），**没有行动按钮**；而日历是独立第二窗口，新用户读完文案后需要自己切回主窗口点开始，空状态没有闭环引导（可加「去开始第一次呼吸」按钮，通过现有导航关闭/聚焦主窗口——具体导航能力待核 `LocalSpatialNavigator` 是否支持关闭当前窗口）。
- 主窗口 READY 态本身不是空状态，但首次使用时「打卡日历」按钮指向一个全 0 窗口，主界面没有任何「练习会自动打卡」的前置说明；完成面板与日历空文案已覆盖事后说明，影响小。
- 异常空/恢复态文案完整且口语化（`Strings.kt:277-281,417-421`，如「打卡主文件不可读，已从备份恢复」），并带「知道了」按钮（`BreathStageScreen.kt:617-671`），这是加分项。

## 五、文案自然度总体评价

优点：全部文案集中在单一双语数据类、键位一一对应（`Strings.kt:17-141`），中文以短句为主、语气克制（如「继续练习」「结束并记录」「知道了」），英文是自然的产品英语（"Look at the cloud and pinch to begin"、"End & save"），没有机翻腔；空状态、恢复提示、二次确认的语气与场景匹配。主要不自然点集中在：① 节律卡为压缩而牺牲可读性（「吸屏呼屏」「屏 7」）；② 时间格式两套（`mm:ss` 与「0分30秒」）；③ 同一概念在不同位置简称不一致（方块/方块呼吸、共振/共振呼吸）；④ 面向开发者的文件名（ASSET_CREDITS.md）出现在终端用户「关于」里；⑤ 商店长文案是 changelog 式工程罗列，不是给用户的引导文案。

## 六、问题清单（共 20 条，P1 提交前建议修 / P2 建议修 / P3 打磨）

### P1 · 影响首次理解与合规预期

**1. 非医疗与安全声明在应用内、隐私政策、商店物料中全部缺位（最优先）**
- 证据：`Strings.kt` 全量无免责字段；`SettingsSubwindow.kt:276-329` 隐私/关于段无声明；`PRIVACY.md:10-11,76-80` 无；`vibelab.yaml:24,28-37` 无；`tools/make_poster.py:347-404` 无；唯一表述在内部稿 `docs/ROADSHOW.md:88`。
- 影响：4-7-8 含 7 秒屏息，新用户可能在无安全提示下尝试；商店审核与用户均看不到「练习工具、非医疗设备、不适即停」口径。
- 建议：新增 `safetyNote` 双语字符串，放入设置「关于」顶部与商店描述末尾；首启轻引导底部可放一行（重写文案见第七节）。

**2. 没有任何首次使用引导，首屏信息一次性平铺**
- 证据：无欢迎/引导代码与字符串（全仓检索无 `onboarding/welcome/首次` 用户文案）；`BreathStageScreen.kt:390-462` 单屏承载 6 组配置；READY 云静态（`CloudCanvas.kt:29-47`）。
- 影响：默认路径虽短，但想理解「三种节律怎么选、序列是什么、声音从哪来」的新用户只能自己摸索；路演稿的 15 步手册（`ROADSHOW.md:34-62`）是给演示者的，用户看不到。
- 建议：做一个轻量首启引导（3 步：选节律或直接开始 → 跟随云与相位文字呼吸 → 完成自动打卡），或先把第七节的升级提示落到 READY 舞台；用 `SharedPreferences` 记 `onboardingSeen`（设置存储已有 `cloudbreath_settings`）。

**3. 选中练习序列后，节律卡与时长卡的选中态与实际序列矛盾**
- 证据：`CloudbreathController.kt:215-218` 选序列只写 `lastProgramId`；`BreathStageScreen.kt:729,762,784` 三个选中态分别读 `lastProgramId/lastMode/lastDurationMinutes`；截图 `real-stage-program-zh.png`（睡前放松选中 + 共振卡蓝勾 + 5 分钟蓝底 + 舞台序列 2/2 4-7-8）；`SessionProgram.kt:75-82` 快速重置首段为方块。
- 影响：用户以为左侧高亮的节律/时长就是本次内容；选「快速重置」时卡面高亮共振、实际先练方块，直接削弱「三种节律说明」的可信度。
- 建议：序列选中时，节律组与时长组改为显示序列摘要（或禁用并标注「由序列决定」），选中态跟随当前段/序列总时长；或在 `selectProgram` 时同步一个「序列驱动」的展示态。补一条截图测试覆盖「快速重置 READY」。

**4. 三种节律只有秒数参数，缺少通俗解释、选用建议与安全提示；「吸屏呼屏 4-4-4-4」费解**
- 证据：`Strings.kt:173-177`（中）、`:313-316`（英）；相位定义 `BreathPatterns.kt:107-131`。
- 影响：新手不知道「屏」是屏息、不知道 7 秒屏息有难度、不知道如何跟随云；卡面信息不足以支撑选择。
- 建议：卡面副标题改为完整相位写法（见第七节），另增一行可选的节律说明（选中卡展开或首启引导中展示），并加「头晕不适请停止」安全句。

**5. 练习进行中的锁定提示被底部淡出遮罩压暗，几乎不可读**
- 证据：锁定提示渲染在滚动列末尾（`BreathStageScreen.kt:797-804`，`TextMuted` 色），其上覆盖 34dp 底部渐变遮罩（`:904` 对齐底部、`:937-951` 渐变到不透明卡面奶白）；三张进行中截图 `real-stage-inhale-zh.png`、`real-stage-paused-zh.png`、`real-stage-program-zh.png` 中「练习进行中，模式与时长将在下次练习生效」均呈浅灰残影、与提示音固定行上缘重叠。
- 影响：用户改不动节律/时长时得不到清晰解释，可能反复点击以为失灵；路演兜底文档明确依赖这句提示（`ROADSHOW.md` 2.3 第 6 条）。
- 建议：把锁定提示移到时长组标题旁或 CTA 上方的固定位置（不进滚动区、不被 fade 覆盖），并提高对比度（用 `TextSecondary` 或加玻璃底）；禁用态控件已有 0.6 alpha 规则（`CloudControls.kt:358`）可保留。

### P2 · 影响理解效率与完整性

**6. READY 主提示只提「注视云团，捏合开始」，未告知按钮/手柄/键盘等价方式**
- 证据：`Strings.kt:189`「注视云团，捏合开始」/`:328`；渲染带 Hand 图标（`BreathStageScreen.kt:1249-1265`）；代码支持开始按钮、手柄射线扳机、Space/Enter、1/2/3（`BreathStageScreen.kt:182-237`）；商店清单能力只声明 `controller_support`（`vibelab.yaml:76-77`），路演把手柄/键盘列为首选兜底（`ROADSHOW.md` 2.3）。
- 影响：用手柄或键盘的评审/用户在界面内看不到对应操作提示；「捏合」对手柄用户不是直接动词。
- 建议：主提示改为「注视云团捏合，或点「开始」」；键盘/手柄说明放进首启引导或设置「关于/操作」段。

**7. 音景分段与「默认雨声开启」在首屏处于淡出折叠区，状态不可见**
- 证据：音景组在滚动列最末（`BreathStageScreen.kt:816-898`），代码注释自承「the soundscape block extends past the viewport」（`:813-815`）；`real-stage-ready-zh.png` 中「音景」标题仅剩残字、分段不可读，`real-stage-ready-en.png` 中四段被淡出化开；默认 `rain.enabled=true, volume=0.40`（`CloudbreathSettings.kt:44,97`）。
- 影响：新用户点开始后会听到雨声与钟声，但首屏看不到音景开关（固定可见的只有「提示音」行），对声音敏感或在安静环境的用户缺少预期与即时关闭路径（需滚动）。
- 建议：压缩配置间距或把音景分段上移/与时长同行区；至少让「无/雨/鸟鸣/风」分段在 scroll=0 完整可见；或首启引导中说明默认声音与关闭位置。

**8. 序列构成文案在点选前对可见用户隐藏**
- 证据：`ProgramSequenceChip` 取了 `sequence` 但仅用于 `semantics.contentDescription`（`BreathStageScreen.kt:1036,1049`）；构成行仅在 `selectedProgramId != null` 时渲染（`:741-752`，单行 muted）。
- 影响：用户在两张序列卡上只能看到名字和总分钟，无法在选择前知道内含哪两种节律、各几分钟；无障碍用户反而能听到完整构成， sighted 用户信息更少。
- 建议：把构成短句放到卡面第二行（替换或并列「8 分钟」），如「共振 3 分 + 4-7-8 5 分」；卡宽 440dp 内两张卡各约 200dp，15sp 可容纳。

**9. 提前结束的实际时长格式「0分30秒」不自然，且与全局时间格式不一致**
- 证据：`Strings.kt:216-220` 中文模板产出「实际 0分30秒」；英文产出 "actual 0m 30s"（`:355-359`）；其余位置统一用 `CloudbreathTime.formatMmSs`（如结束确认 `Overlays.kt:94`、Augment `BreathStageScreen.kt:159`）。
- 影响：「0分30秒」是机器拼接感，中文习惯说「30 秒」；两套格式并存降低精致感。
- 建议：新增 `formatHumanDuration(seconds)`：<60s 显示「30 秒」/「30 s」；≥60s 显示「1 分 05 秒」/「1m 05s」。

**10. 日历空状态没有行动入口**
- 证据：空记录卡仅居中一句文案（`JournalWindow.kt:409-429`）；日历是独立窗口（`README.md:24-29`）。
- 影响：用户在空日历窗口读完「完成第一次练习后这里会出现记录」后，没有按钮可直接回到练习；首用转化多一步窗口切换。
- 建议：空卡内加次要按钮「去开始第一次呼吸」，点击关闭日历窗并聚焦主窗口（导航 API 能力待核）；文案见第七节。

### P2 · 影响理解效率与完整性（续）

**11. READY 舞台第二行节律速记与左侧卡副标题重复，且简称不一致**
- 证据：`hintReadyModes` 中文「4-7-8 · 方块 4-4-4-4 · 共振约 5.5 次/分」（`Strings.kt:190`），而卡名是「方块呼吸」「共振呼吸」（`:169-172`）、卡副标是「吸屏呼屏 4-4-4-4」「约每分钟 5.5 次」（`:174-177`）；英文同样有 "Box" vs "Box Breathing"、"Resonant ~5.5/min" vs "~5.5 breaths per minute"（`:329` vs `:313-316`）。
- 影响：同一屏出现三套节律写法，信息重复且命名不统一，像工程速记而非引导文案。
- 建议：READY 舞台只保留主提示 + 一句「跟随云团胀缩呼吸」，删掉 `hintReadyModes` 或改为统一卡名的一句话推荐（如「新手推荐默认共振呼吸」）。

**12. 「关于」向终端用户暴露仓库文件名 `ASSET_CREDITS.md`**
- 证据：`aboutLicense` 中文「代码 MIT · 音景 CC0（见仓库 ASSET_CREDITS.md）」（`Strings.kt:276`）、英文 "Code MIT · Soundscapes CC0 (see ASSET_CREDITS.md)"（`:416`）；渲染于 `SettingsSubwindow.kt:323-329`。
- 影响：普通用户不知道 ASSET_CREDITS.md 是什么、在哪；许可署名义务本身已在仓库履行（`ASSET_CREDITS.md` 存在），应用内文案不必出现文件名。
- 建议：改为「代码以 MIT 许可开源；音景为 CC0 公有领域素材，署名见开源仓库」/ "Code under MIT; soundscapes are CC0 public domain, credits in the open-source repository."

**13. 完成面板缺少首次完成的反馈与安全落点**
- 证据：完成面板只有标题「本次练习完成」/「Session complete」、模式时长、三个统计与三个按钮（`Overlays.kt:266-372`；`Strings.kt:213-227`）；截图 `real-completion-zh.png`。
- 影响：第一次练习结束是情感闭环的关键时刻，当前文案像收据；也没有位置放「如练习中不适…」的安全提示。
- 建议：按是否首次打卡给一句差异化副文案（首次：「第一次呼吸已记录。明天可以同一时间再来。」），并在面板底部加一行极小字安全提示（复用 `safetyNote` 短句）；避免用连续天数制造压力。

**14. 设置子窗口中「数据与隐私」「关于」在折叠下方，新增声明需考虑可发现性**
- 证据：设置面板 `heightIn(max=680.dp)` 内为滚动列（`SettingsSubwindow.kt:62,98-103`）；`real-settings-top-zh.png`（720×1360）底部已裁切到「相位提示音」音量行；音景混音需用 `initialScrollY` 滚动才可见（`SettingsSubwindow.kt:47-53`；`real-settings-soundscape-zh.png`）。
- 影响：把免责声明只放进「关于」底部，多数用户与评审不会滚到；但首启弹窗又过重。
- 建议：安全/免责段放在「数据与隐私」段之后、清空按钮之前（隐私段本身就在设置下半区，且与数据控制同组语义合适），并在首启引导卡底部放一行最短版。

**15. 商店文案是工程 changelog 式罗列，缺少面向普通用户的首次价值叙事与免责句**
- 证据：slogan 一句话塞入「三种精确呼吸节律、CC0 音景混音与打卡日历，完全离线…」（`vibelab.yaml:24`）；description 六条以 SDK 版本、dp、schema、测试数为主（`:28-37`）；海报卖点 `tools/make_poster.py:347-404` 同样偏功能清单。
- 影响：商店页是新用户的「第一次使用」前置触点；当前文案对评委/审核友好（可核验），但普通用户看不到「戴上头显、跟着云呼吸 3 分钟、放松一下」的场景化引导；且无免责句（见问题 1）。
- 建议：保留工程证据段，另在 description 开头加 2-3 句用户视角引导（第七节给中英成稿），末尾加非医疗声明；`contact_email` 补 `{{联系邮箱}}` 或保留 Issues 链接。

### P3 · 打磨与证据覆盖

**16. 顶部语言快切按钮与主 CTA 同色且无文字标签，误触即整界面切换语言**
- 证据：TopBar 语言按钮用 `AccentSurface` 蓝底（`BreathStageScreen.kt:565-570,591-593`），标签是另一种语言短码「EN」/「中文」（`Strings.kt:150,289`）；点击即时 `toggleLocale()` 无确认（`:246-249`）；同一屏底部 Augment 胶囊内还有第二个语言切换按钮（`:260-281,496-509`）。
- 影响：蓝色圆钮与「开始」CTA 视觉同级，新用户可能误触；中英切换可逆、成本低，风险小；两个语言入口功能重复（底部胶囊在真机 Augment 中的位置/是否与 CTA 重叠无真机截图，**待核**）。
- 建议：顶部语言钮改为中性玻璃底 + 「语言 / Language」语义（或保留短码但加 `contentDescription`）；考虑移除 Augment 内重复入口或反之。

**17. 空趋势零值柱与分隔线视觉近似，星期标签无日期锚点**
- 证据：零值日渲染 3dp `HairlineStrong` 占位柱（`JournalWindow.kt:496-498`），趋势卡内有分隔感；标签仅「六日一二三四五」（`Strings.kt:253`；截图 `real-journal-empty-zh.png`）。
- 影响：全新用户可能把零值占位当成渲染细线；「近 7 天」的星期标签不对应具体日期，跨周后含义模糊（日历本身有日期，影响小）。
- 建议：零值柱改为更明确的浅灰圆角短柱（如 6dp、`TextMuted` 低透明）或在空态给趋势卡一句「完成练习后生成近 7 天趋势」。

**18. 英文文案的截图回归覆盖不足**
- 证据：`store/screens/` 11 张截图仅 `real-stage-ready-en.png` 为英文，其余 10 张为中文；截图测试类 `StoreScreenScreenshotTest.kt` 虽有 READY 中英用例，但商店详情图与新增的序列/空日历/完成/设置均只有中文渲染。
- 影响：重写后的英文引导（尤其更长的节律说明与免责句）在 440dp 面板/360dp 设置窗内是否换行、截断，没有截图门禁。
- 建议：文案改动后补跑 `recordStoreScreens`，至少新增英文 READY（含新引导）、英文设置隐私段、英文空日历三张截图人工核对。

**19. 双语品牌副标的处理意图缺少说明，英文环境下「云息」小字可能费解**
- 证据：中文界面品牌为「云息」+ 副标「Cloudbreath」（`Strings.kt:146-147`）；英文界面为「Cloudbreath」+ 副标「云息」（`:285-286`）；启动器资源也按系统语言切换 `app_name`（`values-en/strings.xml` 为 Cloudbreath）。
- 影响：这是合理的双语品牌设计，但英文首屏大字 Cloudbreath 下的中文「云息」与顶部「中文」按钮相邻，英文用户可能不解；是否为刻意的品牌保留**待核**（代码无注释说明）。
- 建议：若面向英文评审/商店，可在英文副标位置用定位语（如 "Spatial breathing companion"）或保留「云息」并在商店描述解释；与品牌负责人确认即可，不阻塞。

**20. 路演开场「让云团自己呼吸」与 READY 静态云实现不一致**
- 证据：`docs/ROADSHOW.md:11` 分镜要求 0:00–0:20 停在主窗口「不操作，让云团自己呼吸」，并称云团「按节律缓慢缩放」；`CloudCanvas.kt:29-47` 明确 READY/COMPLETED 云为静态 idle 姿态、无独立动画时钟。
- 影响：现场按脚本开场时云不会动，钩子效果打折；也反映「待机态是否应有轻柔呼吸动画」是一个未被利用的首次印象机会（减少动效设置下应保持静态）。
- 建议：二选一——路演脚本改为「点开始后云团开始呼吸」（与 15 步手册第 1、6 步一致）；或给 READY 云加一个极慢、与默认共振同参数的待机动画（受「减少动效」开关约束），并补测试/截图。

## 七、重写后的引导文案（中文，可直接落入 `CloudbreathStrings.kt`）

设计原则：卡面短、说明长（卡面只放可扫读信息，解释放选中态/首启引导）；每个动作都告诉用户「怎么做」；安全声明用平静陈述、不恐吓；不新增任何疗效承诺。以下键名对应现有 `CloudbreathCopy` 字段，`*New` 为建议新增字段。

### 7.1 READY 舞台主提示（替换 `hintReady` / `hintReadyModes`，`Strings.kt:189-190`）

```text
hintReady      = 注视云团捏合开始，也可以点「开始」
hintReadyModes = 跟随云团胀缩：云变大时吸气，变小时呼气
```

说明：带 Hand 图标的主行保留「捏合」并补上按钮路径；第二行从重复三张卡的速记改为呼吸动作映射，直接回答「开始之后怎么呼吸」。手柄/键盘的完整等价操作放进首启引导或设置「操作说明」（问题 6）。

### 7.2 三种节律卡副标题（替换 `modeSubtitle`，`Strings.kt:173-177`）

```text
4-7-8 呼吸  = 吸 4 秒 · 屏息 7 秒 · 呼 8 秒
方块呼吸    = 吸 / 屏 / 呼 / 屏，各 4 秒
共振呼吸    = 吸 5.5 秒 · 呼 5.4 秒，约 5.5 次/分
```

新增节律说明长文案 `modeGuide: Map<BreathMode, String>`（用于选中卡展开或首启引导，不进卡面）：

```text
4-7-8 呼吸：吸气 4 秒、屏息 7 秒、呼气 8 秒。呼气最长，节奏缓慢；屏息时间较长，初次练习如感不适，请改用共振呼吸。
方块呼吸：吸气、屏息、呼气、再屏息各 4 秒，四段等长、节奏稳定，适合专注前或短时重置。
共振呼吸：吸气 5.5 秒、呼气 5.4 秒，不屏息，每分钟约 5.5 个周期，最平缓，是默认模式，适合日常放松和睡前开始。
```

### 7.3 序列卡构成前置（`ProgramSequenceChip` 卡面第二行改用 `programSequence`，`BreathStageScreen.kt:1066-1077`）

```text
睡前放松 = 共振 3 分 → 4-7-8 5 分 · 共 8 分钟
快速重置 = 方块 3 分 → 4-7-8 3 分 · 共 6 分钟
```

选中序列后卡下那行（现 `programSequence` 单行 muted，`Strings.kt:163-166`）可保留为完整说明；同时建议按问题 3 让节律/时长组在序列选中时显示「由序列自动切换」。

### 7.4 锁定提示（替换 `configLockedHint`，`Strings.kt:179`；位置按问题 5 移出滚动淡出区）

```text
练习中节律与时长已锁定，结束后可调整；新选择下次练习生效
```

### 7.5 非医疗与安全声明（新增 `safetyNoteShort` / `safetyNoteFull`）

```text
safetyNoteShort = 云息是放松练习工具，不是医疗设备，不替代专业诊断或治疗。
safetyNoteFull  = 云息是一款日常放松与呼吸练习工具，不是医疗设备，不提供诊断或治疗建议，也不能替代专业医疗帮助。练习过程中如感到头晕、胸闷、气短或其他不适，请立即停止练习并恢复自然呼吸。如有呼吸系统、心血管相关疾病，或处于孕期、术后恢复期等情况，请先咨询专业医生。
```

落点：`safetyNoteFull` 放设置「数据与隐私」段之后（`SettingsSubwindow.kt:274` 分隔线附近新增「使用提示」小节）；`safetyNoteShort` 放完成面板底部与首启引导卡底部；商店描述末尾用 7.8 的长版。

### 7.6 空状态与完成面板（替换 `recentEmpty`，`Strings.kt:244`；新增 `recentEmptyAction`、`completedFirstSubtitle`、`completionFootnote`）

```text
recentEmpty             = 还没有打卡记录。完成一次练习后，这里会出现练习日期、节律与时长。
recentEmptyAction       = 去开始第一次呼吸
trendEmptyHint *New     = 完成练习后，这里会生成近 7 天练习趋势
completedFirstSubtitle  = 这是你的第一次练习，打卡已自动保存。
completionFootnote      = 放松练习不能替代医疗建议；如感不适请停止。
```

完成面板逻辑：`info.streak == 1` 且为首次记录时副标题用 `completedFirstSubtitle`，否则维持现 `completedSubtitle`（`Overlays.kt:272-281`）；底部加 `completionFootnote` 极小字。

### 7.7 关于许可行（替换 `aboutLicense`，`Strings.kt:276`）

```text
aboutLicense = 代码基于 MIT 许可开源 · 音景为 CC0 公有领域素材，署名见开源仓库
```

### 7.8 可选首启三步引导卡（新增 `onboarding*` 字段；建议用一次、可在设置重看）

```text
onboardingTitle   = 开始第一次呼吸
onboardingStep1   = 选一个节律：新手直接用默认的「共振呼吸」即可，也可以试试 4-7-8 或方块。
onboardingStep2   = 点「开始」或注视云团捏合；跟着云的胀缩和「吸气 / 屏息 / 呼气」文字呼吸。
onboardingStep3    = 结束后自动打卡；在「打卡日历」里查看连续天数、月历与近 7 天趋势。
onboardingSafety   = 练习中如头晕或不适，请立即停止。云息不是医疗设备。
onboardingPrimary  = 开始第一次练习
onboardingSecondary = 先自己看看
```

### 7.9 商店文案（`vibelab.yaml` slogan/description 与海报标题备选）

```text
slogan（≤80 字符）= 跟着云的胀缩完成一次呼吸：三种经典节律、离线音景与自动打卡，完全离线、无账号。
description 开头引导段 = 戴上 PICO Space Pro，一朵柔软的云会在你面前随呼吸缓缓胀缩。选一种节律，跟着「吸气 / 屏息 / 呼气」的文字与倒计时，用 3、5 或 10 分钟完成一次放松；练习结束自动打卡，连续天数、月历与近 7 天趋势只保存在本机。云息完全离线、无账号、不收集数据，也不申请任何权限。
description 结尾免责段 = 温馨提示：云息是日常放松与呼吸练习工具，不是医疗设备，不提供诊断或治疗建议，不能替代专业医疗帮助；练习中如出现头晕、胸闷或其他不适请立即停止。发行主体：{{发行主体}}；联系邮箱：{{联系邮箱}}；隐私政策：{{隐私政策网址}}。
```

## 八、Rewritten onboarding copy (English, drop-in for `CloudbreathStrings.kt`)

### 8.1 Ready-stage hints (replace `hintReady` / `hintReadyModes`, `Strings.kt:328-329`)

```text
hintReady      = Look at the cloud and pinch to begin — or tap Start
hintReadyModes = Follow the cloud: it grows as you inhale and shrinks as you exhale
```

### 8.2 Rhythm card subtitles (replace `modeSubtitle`, `Strings.kt:313-316`) + new `modeGuide`

```text
4-7-8 Breathing = Inhale 4 s · Hold 7 s · Exhale 8 s
Box Breathing   = Inhale / Hold / Exhale / Hold, 4 s each
Resonant        = Inhale 5.5 s · Exhale 5.4 s · ~5.5/min
```

```text
4-7-8 guide: Inhale for 4 seconds, hold for 7, exhale for 8. The long exhale sets a slow pace; the hold is demanding for beginners — switch to Resonant if you feel uncomfortable.
Box guide: Inhale, hold, exhale and hold again, 4 seconds each. Four equal phases give a steady rhythm for focus or a quick reset.
Resonant guide: Inhale 5.5 s and exhale 5.4 s with no holds, about 5.5 cycles per minute. The gentlest default, suited to daily relaxation and winding down.
```

### 8.3 Program card lines (`programSequence`, `Strings.kt:302-305`)

```text
Wind-down   = Resonant 3 min → 4-7-8 5 min · 8 min total
Quick reset = Box 3 min → 4-7-8 3 min · 6 min total
```

### 8.4 Locked hint (replace `configLockedHint`, `Strings.kt:318`)

```text
Rhythm and duration are locked during this session; change them after it ends. New choices apply next time.
```

### 8.5 Safety / non-medical notice (new `safetyNoteShort` / `safetyNoteFull`)

```text
safetyNoteShort = Cloudbreath is a relaxation tool, not a medical device, and does not replace professional diagnosis or treatment.
safetyNoteFull  = Cloudbreath is an everyday relaxation and breathing-practice tool. It is not a medical device and does not provide diagnosis or treatment or replace professional medical care. If you feel dizzy, short of breath, or unwell at any point, stop immediately and return to natural breathing. If you have respiratory or cardiovascular conditions, are pregnant, or are recovering from surgery, consult a qualified clinician first.
```

### 8.6 Empty state and completion (replace `recentEmpty` `Strings.kt:383`; new keys)

```text
recentEmpty            = No check-ins yet. After your first session, your practice date, rhythm and duration will appear here.
recentEmptyAction      = Start your first breathing session
trendEmptyHint         = Your last-7-days trend appears after you practice.
completedFirstSubtitle = This is your first session — your check-in is saved automatically.
completionFootnote     = Relaxation practice is not a substitute for medical advice. Stop if you feel unwell.
```

### 8.7 About license line (replace `aboutLicense`, `Strings.kt:416`)

```text
aboutLicense = Code under MIT · Soundscapes are CC0 public domain; credits in the open-source repository
```

### 8.8 Optional first-run three-step card (new `onboarding*` keys)

```text
onboardingTitle      = Your first breath
onboardingStep1      = Pick a rhythm: beginners can keep the default Resonant, or try 4-7-8 or Box.
onboardingStep2      = Tap Start, or look at the cloud and pinch. Follow the cloud's growth and the Inhale / Hold / Exhale words.
onboardingStep3      = Your session is checked in automatically when it ends. Open Journal for streaks, the month calendar and the last-7-days trend.
onboardingSafety     = Stop immediately if you feel dizzy or unwell. Cloudbreath is not a medical device.
onboardingPrimary    = Start my first session
onboardingSecondary  = Look around first
```

### 8.9 Store copy (`vibelab.yaml`; English variant)

```text
slogan (<=80 chars) = Breathe with a living cloud: 3 rhythms, offline soundscapes, auto check-ins.
description opening = Put on your PICO Space Pro and a soft cloud appears in front of you, slowly expanding and shrinking with your breath. Choose a rhythm and follow the Inhale / Hold / Exhale labels and countdown for a 3-, 5- or 10-minute reset. When the session ends it is checked in automatically; streaks, the month calendar and the last-7-days trend stay on your device. Cloudbreath works fully offline with no account, no data collection and no permissions.
description closing = Notice: Cloudbreath is an everyday relaxation and breathing-practice tool, not a medical device. It does not provide diagnosis or treatment and cannot replace professional medical advice. Stop immediately if you feel dizzy, short of breath or unwell. Publisher: {{发行主体}}; contact email: {{联系邮箱}}; privacy policy: {{隐私政策网址}}.
```

## 九、落地顺序与验证建议

1. 先加 `safetyNote*` 字符串与设置「使用提示」段、商店描述免责句（问题 1、14、15）：纯文案 + 一个设置小节，成本最低、合规收益最大；发行主体/邮箱/隐私网址用占位符，提交前由作者替换（`vibelab.yaml:58` 的 `contact_email` 目前仍是注释模板）。
2. 修状态一致性与提示可读性（问题 3、5）：序列选中时联动/禁用节律时长组展示；锁定提示移出滚动淡出区；为「快速重置 READY」补 Roborazzi 截图。
3. 替换第七、八节文案（问题 4、9、11、12）：改动集中在 `CloudbreathStrings.kt` 与 `Overlays.kt`/`JournalWindow.kt` 的格式函数；改后按 `README.md:132-151` 跑 `./gradlew --offline testDebugUnitTest` 与 `:app:recordStoreScreens`，并补英文新文案截图（问题 18）。
4. 做轻量首启引导（问题 2、6、10）：优先落 7.1/8.1 舞台提示与空态 CTA；若做三步卡，新增 `onboardingSeen` 偏好键并在设置提供「重新查看引导」。
5. 重生成 `store/` 详情图与海报（`tools/make_poster.py`），同步 `vibelab.yaml` 文案；真机补拍清单仍在 `README.md:67-76`。

## 十、待核事项与证据边界

- 本评审基于源码与 JVM 渲染截图，未运行应用、未执行 adb、未做真机验证；1120×680 真机上底部淡出遮罩、Augment 胶囊与 CTA 的实际叠放、注视/捏合手感需真机复核（与 `README.md:153-154` 的验证边界一致）。
- PICO Vibe Lab 当期表单/FAQ 是否对健康/放松类应用强制非医疗声明，本机 `docs/VIBELAB_RULES.md:432` 仅有内容红线（禁「违法医疗」），未查到明文要求，**待核**。
- 英文界面品牌副标保留中文「云息」是否为刻意品牌策略（`Strings.kt:286` 无注释），**待核**。
- 日历空态 CTA 关闭第二窗口并聚焦主窗口的 `LocalSpatialNavigator` 能力，**待核**。
- 重写文案为评审建议稿，未写入 `cloudbreath-xr` 仓库（本任务只写本评审文件）；数字参数均与 `core/BreathPatterns.kt` 现状一致，未引入新的功能承诺。

## 附：核心证据文件（绝对路径）

- 文案全集：`/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/i18n/CloudbreathStrings.kt`
- 主舞台/配置面板：`/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/ui/BreathStageScreen.kt`
- 设置/模态/日历/云：`.../ui/SettingsSubwindow.kt`、`.../ui/Overlays.kt`、`.../ui/JournalWindow.kt`、`.../ui/CloudCanvas.kt`
- 默认值与节律/序列/控制器：`.../core/CloudbreathSettings.kt`、`.../core/BreathPatterns.kt`、`.../core/SessionProgram.kt`、`.../state/CloudbreathController.kt`
- 截图目录：`/Users/ln/Developer/Personal/cloudbreath-xr/store/screens/`（`real-stage-ready-zh.png`、`real-stage-ready-en.png`、`real-stage-inhale-zh.png`、`real-stage-paused-zh.png`、`real-stage-program-zh.png`、`real-completion-zh.png`、`real-journal-empty-zh.png`、`real-journal-calendar-zh.png`、`real-journal-companion-zh.png`、`real-settings-top-zh.png`、`real-settings-soundscape-zh.png`）
- 文档与清单：`/Users/ln/Developer/Personal/cloudbreath-xr/README.md`、`PRIVACY.md`、`vibelab.yaml`、`docs/ROADSHOW.md`、`docs/VIBELAB_RULES.md`
