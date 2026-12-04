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
6. **序列与手动选择的选中态矛盾（实证）**：点选序列只写 `lastProgramId`，不改 `lastMode/lastDurationMinutes`（`CloudbreathController.kt:215-218`）；而节律卡勾选读 `settings.lastMode`、时长勾选读 `settings.lastDurationMinutes`（`BreathStageScreen.kt:762,784`）。截图 `real-stage-program-zh.png` 中「睡前放松」已选中、舞台正在「序列 2/2 · 4-7-8 呼吸」，左侧节律卡却仍勾在「共振呼吸」、时长仍勾「5 分钟」（测试夹具 `StoreScreenFixtures.kt:98-126` 只设 `lastProgramId=bedtime`、保留默认 mode/duration，与真实用户点选路径同构）。更明显的是「快速重置」首段是方块呼吸（`SessionProgram.kt:52-58`），但选中该序列后卡面高亮的仍是默认「共振呼吸」。用户会误判当前节律由哪组控件决定。

## 三、非医疗声明的位置（任务重点）

事实核查结果：**产品内与商店物料中不存在任何非医疗/安全声明**，唯一一句在内部路演准备文档里。

- 应用全部用户文案集中在 `Strings.kt`（中英各约 130 个字段），无 `medical/医疗/治疗/诊断/免责/不适` 相关字段；设置子窗口「数据与隐私」只有离线与本地存储说明（`Strings.kt:268` 中文、`:408` 英文；渲染位置 `SettingsSubwindow.kt:277-284`），「关于」只有版本与许可（`Strings.kt:275-276,415-416`；`SettingsSubwindow.kt:315-329`）。
- `PRIVACY.md` 全文 105 行讲数据处理，第 10-11 行定位为「完全离线的空间呼吸练习应用」，第 76-80 行有未成年人保护段，但**没有**「非医疗设备、不替代专业医疗建议」声明。
- 商店清单 `vibelab.yaml` 的 slogan（:24）与 description（:28-37）通篇是功能与工程参数，无免责句；海报脚本 `tools/make_poster.py:347-404` 的标题/卖点文案同样无声明；`README.md` 也无。
- 唯一的非医疗表述在路演问答 Q2：「云息是练习工具，不是医疗设备，不提供诊断或治疗建议。」（`docs/ROADSHOW.md:88`）——这是给演示者的口径，用户和审核员在应用内/商店页都看不到。
- 本机商店规则调研 `docs/VIBELAB_RULES.md:432` 只规定内容不得含「违法医疗」等红线，未查到对放松类应用强制免责声明的明文（平台当期表单是否要求健康类声明：**待核**，建议提交前在 Vibe Lab 表单/FAQ 核对）。

判断：呼吸/放松类应用在各平台通常以「wellness/放松工具，不构成医疗建议」作为标准免责；云息文案本身没有任何疗效承诺（未出现治疗焦虑/失眠/抑郁等字样，这一点是安全的），但**声明缺位**会让审核与用户在「4-7-8 屏息 7 秒」这类练习前缺少安全预期，也浪费了把 ROADSHOW 里那句诚实口径产品化的机会。建议落点（按优先级）：① 设置 →「关于」顶部或「数据与隐私」段后新增「使用提示」小段（应用内永久可见、不打断首启）；② `vibelab.yaml` 商店描述末尾加一句；③ 可选在首次开始前的轻引导卡底部放一行。需要发行主体与联系邮箱处用占位符 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`（当前 `vibelab.yaml:58` 的 `contact_email` 仍是注释模板 `you@example.com`，PRIVACY.md 仅给仓库 Issues 链接）。

## 四、空状态

- 打卡日历空状态文案「完成第一次练习后，这里会出现打卡记录」（`Strings.kt:244`）/ "Complete your first session and your check-ins will appear here."（`:383`）自然、有预期管理；空态下四指标全 0、近 7 天为 3dp 零值占位柱（`JournalWindow.kt:496-498`）、月历正常显示当月且今天有蓝色 rim 标记（截图 `real-journal-empty-zh.png`，2026 年 12 月 4 日），信息结构完整，没有「白屏/报错」感。
- 不足：空记录卡是 `minHeight=160dp` 的居中文字卡（`JournalWindow.kt:409-429`），**没有行动按钮**；而日历是独立第二窗口，新用户读完文案后需要自己切回主窗口点开始，空状态没有闭环引导（可加「去开始第一次呼吸」按钮，通过现有导航关闭/聚焦主窗口——具体导航能力待核 `LocalSpatialNavigator` 是否支持关闭当前窗口）。
- 主窗口 READY 态本身不是空状态，但首次使用时「打卡日历」按钮指向一个全 0 窗口，主界面没有任何「练习会自动打卡」的前置说明；完成面板与日历空文案已覆盖事后说明，影响小。
- 异常空/恢复态文案完整且口语化（`Strings.kt:277-281,417-421`，如「打卡主文件不可读，已从备份恢复」），并带「知道了」按钮（`BreathStageScreen.kt:617-671`），这是加分项。
