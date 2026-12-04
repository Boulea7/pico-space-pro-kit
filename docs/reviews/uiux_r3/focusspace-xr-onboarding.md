# FocusSpace 专注舱 XR · 首次使用与文案评审（uiux_r3）

- 评审日期：2026-12-04
- 评审对象：`/Users/ln/Developer/Personal/focusspace-xr`（FocusSpace 专注舱 v0.1.0，PICO Space Pro / PICO OS 6，Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose；`app/build.gradle.kts:17-18` versionCode 1 / versionName 0.1.0）
- 任务范围：从打开到完成第一个番茄钟的步数、统计窗空状态、锁定摘要条文案、设置页、中英文案自然度、按钮歧义；产出总体评分、最多 20 条问题、重写后的 5 步引导文案（中英）
- 证据来源（均为本机文件）：`README.md`、`docs/SPEC.md`、`docs/ROADSHOW.md`、`PRIVACY.md`、`vibelab.yaml`；全量双语文案 `app/src/main/kotlin/io/github/boulea7/focusspace/i18n/FocusStrings.kt`（下称 `Strings.kt`，ZH 束 208-372 行、EN 束 374-538 行）；`ui/FocusDesk.kt`、`ui/StatsWindow.kt`、`ui/StatsCharts.kt`、`ui/SettingsSubwindow.kt`、`ui/ConfigPanel.kt`、`ui/WoodfishPad.kt`、`ui/FocusComponents.kt`、`ui/TimerRing.kt`、`ui/SoundscapePanel.kt`、`ui/FocusFeedback.kt`；`state/FocusController.kt`、`state/FocusUiState.kt`；`core/PomodoroEngine.kt`、`core/FocusStats.kt`、`core/FocusModels.kt`、`core/FocusSettings.kt`、`core/Time.kt`；`data/FocusSettingsStore.kt`；`platform/LaunchActivity.kt`、`platform/FocusApplication.kt`、`Main.kt`、`AndroidManifest.xml`；测试 `app/src/test/.../screenshot/StoreScreenFixtures.kt`、`StoreScreenScreenshotTest.kt`、`i18n/I18nCompletenessTest.kt`、`core/PomodoroEngineTest.kt`；`store/screens/` 12 张截图（`StoreScreenScreenshotTest` 11 帧，另有 `WoodfishSoundToggleScreenshotTest` 产出的 `real-desk-fish-sound-zh.png` 1 帧）
- 证据边界：只读评审，未运行应用、未执行 adb、未做真机验证。截图是 Roborazzi/Robolectric 在 JVM 渲染的同一套 Compose 树（`README.md:39-44`），且商店帧夹具统一 `controller.dismissCoach()`（`StoreScreenFixtures.kt:62-64`），**没有任何一张真实首启帧**；几何折下结论由源码布局参数、设计令牌与已提交帧尺寸互证，真机空间布局相关推断标「待核」

## 总体评分：7.0 / 10

一句话结论：**文案表的完成度和双语纪律在同类个人作品中属上游**（字段 parity 有测试锁定、数字口径与代码一致、确认卡/异常横幅文案诚实具体），「打开 → 点一次开始」即可进入第一个 25 分钟番茄，默认值对新手友好；但任务核心的首次使用链路存在三处硬伤——SPEC 规定的唯一首启引导条在生产默认 1120×720 宽窗首屏被挤到滚动折下、READY 态计时环大数字显示 `00:00` 而非 `25:00`、统计窗空状态文案位于长列表底部折下且无行动入口；另有禁用「结束」幽灵按钮、提前结束记录行显示计划分钟、A−/A+ 无障碍描述未接线等文案-行为不一致。补齐下列 P1 项并落地文末 5 步引导后，预计可达 8.5/10。

| 评审维度 | 评分 | 主要依据 |
| --- | --- | --- |
| 第一次番茄步数与可达性 | 7.5/10 | 零权限/无账号/启动即主窗；默认 25/5 一键开始，「打开→开始」仅 2 个动作；但默认需真实等 25 分钟，产品内无 1 分钟试跑入口（仅内部路演 `docs/ROADSHOW.md:50` 教自定义 1 分钟） |
| 首启引导与教学 | 4.0/10 | 仅一条可关闭 coach（`Strings.kt:215-216`），宽/窄默认几何下首屏均不可见（`FocusDesk.kt:512-524,629-633`）；关闭后永久不再出现且设置内无重播；文案不指主 CTA、「下面的木鱼」方位在宽栏错误 |
| 统计空状态与闭环 | 6.0/10 | 空文案自然（`Strings.kt:319`）、零值图/月历结构完整；但空态卡在「最近记录」下、720×820 首屏折下（`StatsWindow.kt:251-278`；`real-stats-top-zh.png`），无 CTA；木鱼计数可先于专注存在，空态口径有缝隙 |
| 锁定摘要条与状态反馈 | 7.0/10 | 锁定条信息完整、锁图标+「进行中锁定」pill 清晰（`FocusDesk.kt:860-910`）；但「25 / 5 · 4 轮」无单位图例；READY 常驻禁用「结束」被 0.3 alpha 压淡（`FocusDesk.kt:1109-1116`）；完成面板未说明休息已自动开始 |
| 设置页 | 8.0/10 | 七分区完整、清空确认文案精确（`Strings.kt:352-354`）、无障碍档位齐全；触觉开关标签与实际触发范围不符（`:341` vs `FocusFeedback.kt:26-29`）；返回提示层级含混（`:358`）；关于段引用应用内不可达的 `ASSET_CREDITS.md`、缺隐私/主体入口 |
| 中英文案自然度与一致性 | 8.0/10 | 中文整体简洁克制、英文质量高且 parity 有测试；存在 Woodfish/Wooden fish 术语不统一、「林鸟→Forest」语义偏移、英文 "tomato #1" 生硬、图表「一」形似破折号、图例阈值中英不对等 |

## 一、从打开到完成第一个番茄钟的步数还原（基于代码默认值与截图）

| 步 | 用户经历 | 界面/代码事实 | 来源 |
| --- | --- | --- | --- |
| 0 | 从 PICO 启动器打开「专注舱」 | 中文资源应用名「专注舱」、英文资源「FocusSpace」（`app/src/main/res/values-zh-rCN/strings.xml:3`、`values-en/strings.xml:3`；`AndroidManifest.xml:19` 引用 `@string/app_name`）；`LaunchActivity` 直接承载 Spatial 主窗，无欢迎页/权限弹窗/账号；Manifest 不声明任何 `<uses-permission>` | `platform/LaunchActivity.kt:26-42`；`platform/FocusApplication.kt:21-42`；`README.md:1` |
| 1 | 首帧进入 W1 主台（生产默认 1120×720 dp 宽双栏） | 窗口默认尺寸 1120×720 dp（`AndroidManifest.xml:53-55`；`Main.kt:39-60`）；默认简体中文、25/5 预设、每 4 块长休、长休 15 分钟开、雨轨开 40%、木鱼音效开、触觉开（`core/FocusSettings.kt:30-49`；`core/FocusModels.kt:46-50`）；`coachVisible` 初值为 `!isCoachDismissed()`，新装为 true | `state/FocusController.kt:100`；`data/FocusSettingsStore.kt:114-121` |
| 2 | 首屏实际看到的内容 | 顶栏：品牌「FocusSpace 专注舱」+「统计」+ 蓝色「EN」语言钮 + 齿轮；左栏自上而下：计时环卡（环内 **`00:00`** /「准备开始」/「第 1 / 4 轮」）→「番茄配置」卡（25/5 选中、轮次 2/4/6、长休滑块）→ **coach 条（在折下）**；右栏：木鱼卡「今日 0 击 / 累计 0 击」+ 木鱼 +「注视木鱼，捏合或按 K 敲击」+「木鱼音效」开；底部常驻蓝「开始专注」+ 灰色禁用「结束」 | `ui/TimerRing.kt:144-164`；`core/PomodoroEngine.kt:43-57,243-259`（READY 无 block → label `00:00`）；`ui/FocusDesk.kt:496-524,560-592,1073-1117`；同状态运行帧 `store/screens/real-desk-overview-zh.png`（夹具为 RUNNING 有数据态，首启 READY 无截图） |
| 3 | （可选）调整配置 | 默认 25/5 已可直接开始；改自定义需点「自定义」芯片后出现专注 1–120 / 短休 1–30 两个滑块；仅 READY 可改，开始后芯片锁定并在窄栏显示「计时进行中不可改，新配置下次专注生效」 | `ui/ConfigPanel.kt:43,53-87,161-168`；`Strings.kt:228-231`；锁定帧 `store/screens/real-config-locked-zh.png` |
| 4 | 开始第一个番茄（最短路径核心动作） | 注视底部蓝色「开始专注」待高亮后捏合/扳机，或按 Space/Enter；汇聚到 `primaryAction → startFocus()`，引擎建 25 分钟 block 进入 RUNNING，环显 `25:00` 倒计时与蓝色弧，主钮变「暂停」，右侧变为红色可用「结束」，雨音 800ms 淡入 | `ui/FocusDesk.kt:690-711,1073-1094`；`state/FocusController.kt:242-250`；`core/PomodoroEngine.kt:138-151`；键盘映射 `README.md:168-178` |
| 5 | 专注进行中（可选支线） | 注视木鱼捏合或按 K 敲击：合成音+180ms 回弹+金光粒子+短触觉+今日计数+2 秒连击；可开五轨声景、拖音量；可暂停/继续；点「结束」出确认卡，正文用真实已专注时长「已专注 X 分 Y 秒，将记入统计」，可选「继续专注」或「结束并记录」 | `ui/WoodfishPad.kt:199-250`；`state/FocusController.kt:306-318`；`ui/FocusDesk.kt:1121-1186`；`Strings.kt:260-265` |
| 6 | 25 分钟自然到点，第一个番茄完成 | 引擎 `BlockCompleted`（session `completed=true`、actualSeconds=1500）→ 控制器异步落盘 `focus-log.json`、播完成铃与成功触觉 → 弹完成面板「本次专注完成 / 25 分钟 · 本轮第 1 个番茄 / 知道了」；**同时引擎已自动启动 5 分钟短休**（面板遮罩不暂停计时） | `core/PomodoroEngine.kt:262-288`；`state/FocusController.kt:186-200`；`ui/FocusDesk.kt:1188-1252`；完成链路确定性测试 `app/src/test/.../screenshot/StoreScreenFixtures.kt:109-131` |
| 7 | 确认完成并回看统计 | 点「知道了」（或点遮罩/Esc）关面板，露出短休 `05:00` 与可选呼吸引导；短休自然结束回 READY 且轮次进 2；随时点顶栏「统计」（或 S）开 W2：今日 25 分钟 / 1 番茄 / 连续 1 天 / 月历今日打勾（≥60 秒口径）/ 最近记录首行「25 分钟 · 专注 · 自然完成」，空态文案消失 | `core/PomodoroEngine.kt:290-317`；`core/FocusStats.kt:84-110,171-204`；`ui/StatsWindow.kt:280-289,354-428`；`Main.kt:62-104` |

步数结论：**「打开应用 → 点『开始专注』」共 2 个界面动作即进入第一个番茄的计时**，默认 25/5 无需任何配置，这是首次体验最大的优点；完成第一个番茄在真实时间下需 25 分钟（或按内部 Runbook 改 1 分钟自定义，`docs/ROADSHOW.md:50`，但该路径不在产品引导内）。主要损耗不在步数，而在「首屏不知道该做什么、引导看不见、环上 00:00 与 25 分钟预期不符、完成后统计空窗体验弱」。

## 二、五个指定面的评审结论

### 2.1 锁定摘要条（运行态宽栏替换 ConfigPanel 的一行卡）

- 现状文案：中文 `番茄配置 · 25 / 5 · 4 轮` + 右侧 pill `进行中锁定`（`Strings.kt:232-233`）；英文 `Pomodoro setup · 25 / 5 · 4 rounds` + `Locked while active`（`Strings.kt:398-399`）；渲染于 `FocusDesk.kt:860-910`，仅宽布局 RUNNING/PAUSED 时替换整张 ConfigPanel（`FocusDesk.kt:512-520`）。截图实证 `store/screens/real-desk-overview-zh.png`、`real-desk-running-en.png`。
- 优点：锁图标 + 语义色 pill + 单行省略，信息与运行快照一致（取启动时 preset 与 `roundsBeforeLong`，`FocusDesk.kt:866-871,890`）；下方 `TodayFocusSummary`「今日 已完成 6 轮 · 专注 128 分钟」（`Strings.kt:234`）与 W2 KPI 同源，是很好的运行中反馈。
- 问题：① `25 / 5` 是无单位、无图例的斜杠对，在完整 ConfigPanel 里尚有「时长预设」标题与自定义滑块标签兜底，压缩成一行后上下文只剩「番茄配置」；② `4 轮` 表达的是「每 4 个专注块后长休」的周期长度，而计时环同时显示「第 1 / 4 轮」（`TimerRing.kt:158-164`），两个「4」一个是周期容量、一个是当前进度分母，新手易把摘要条读成「本次共 4 轮、当前第 4 轮」；③ 窄栏保留完整 ConfigPanel，其锁定提示是更完整的「计时进行中不可改，新配置下次专注生效」（`Strings.kt:231`），宽栏摘要条只说「进行中锁定」，**丢失了「何时解锁/改动何时生效」的预期**。

### 2.2 统计窗空状态（W2 无数据）

- 现状：空态仅一行 `完成第一次专注后，这里会出现统计` / `Complete your first focus session and stats will appear here`（`Strings.kt:319,485`），渲染为「最近记录」标题下的一张文字卡（`StatsWindow.kt:251-278`）；空判定是 `state.stats.recent.isEmpty()`（`StatsWindow.kt:260`）。
- 结构事实：W2 默认 720×820 dp（`Main.kt:65`），`LazyColumn` 权重占满（`StatsWindow.kt:173-181`）；scroll=0 首帧依次为 Header、四 KPI 瓦片、近 7 日图卡、月历卡（含 6 行月格+图例，约 400dp），`real-stats-top-zh.png`（1440×1640）首帧底部只到月历 21-27 行，「最近记录」与空态卡完全在折下。
- 问题：空态文案本身语气自然、无报错感（优于白屏），但位置等于把「空状态」藏在全窗最长内容的末尾；空卡无图标、无按钮，W2 内唯一操作是「关闭窗口」（`StatsWindow.kt:167-170`），没有「去开始第一次专注」的闭环；且新装用户若先敲木鱼，第四瓦片已是「今日木鱼（击）0→N」（`FocusStats.kt:227`，木鱼聚合独立持久化），窗口并非全空，文案「完成第一次专注后，这里会出现统计」与木鱼计数并存；任意一条提前结束/跳过休息记录都会使 `recent` 非空、空文案消失，但 KPI 分钟/番茄仍可能为 0（60 秒口径，`FocusModels.kt:96-98`、`FocusStats.kt:105-110`），形成「有记录、无统计」的中间态，界面无解释。

### 2.3 设置页（Settings Subwindow，360dp 右置）

- 结构与文案完整度高：语言（简体中文/English 端名分段）、显示与无障碍（降低透明度、字号标准/大 1.15×、减少动效）、触觉与音效（短触觉、阶段提示音、音量滑块）、电子木鱼（音效开关、三音色「切换时试敲一声」、缩放滑块+百分比）、休息呼吸（默认开关、三模式）、数据（清空全部统计+二次确认卡，正文列明删除范围与保留项）、关于（版本/离线/许可/素材台账）、底部返回提示（`SettingsSubwindow.kt:52-288`；`Strings.kt:329-358`）。清空确认文案是全稿最严谨的一段（`Strings.kt:353`：「将删除全部专注记录、月历打卡与木鱼计数，且无法恢复；语言与偏好设置保留。」）。
- 主要文案/接线问题见问题清单 F9、F13、F14、F10；另：语言分区标题中文态写作 `语言 / Language`（`Strings.kt:331`），与其余纯中文分区标题风格不一致（英文态为纯 `Language`，`:497`），像是给双语用户的刻意设计但无说明，建议中文态统一「语言」或改为「语言 / Language」仅在首次切换前展示。

### 2.4 中英文案自然度

- 总体：中文用词克制、口语与术语平衡（「捏合」「注视」「连击」「打卡」「声景混音」），无夸大疗效/效率承诺，数字范围与 `FocusRules` 一致（1–120/1–30/5–60、轮次 2/4/6、缩放 0.8–1.4，见 `README.md:17-23` 与 `ConfigPanel.kt:75,83,145`）；英文整体地道（"Look at a control to highlight it, then pinch to activate."），且 `I18nCompletenessTest` 锁定中英字段 parity 与 CJK 字面量不外泄（`I18nCompletenessTest.kt:38-75`）。
- 具体瑕疵见 F16、F17、F18；另核对资源层应用名映射正确（`values/strings.xml` 与 `values-zh-rCN/strings.xml` 为「专注舱」、`values-en/strings.xml` 为 "FocusSpace"，与 `Strings.kt` 品牌策略一致；构建产物 `app-debug.apk` 的 `string/app_name` 配置同为 默认/zh-rCN=专注舱、en=FocusSpace），**此项无问题**（评审中曾因并行读取结果错位怀疑资源文件互换，经 `cat` 与 aapt2 复核排除）。

### 2.5 按钮歧义

- 首屏底部主 CTA「开始专注」语义明确、权重 2、蓝色实心，无歧义；运行态「暂停/继续」随状态切换正确（`FocusDesk.kt:1073-1081`）。
- 歧义/缺陷集中在：① READY 态右侧常驻禁用「结束」（F7）；② 顶栏与 Augment 胶囊各有一个仅显示 `EN`/`中` 代码的语言按钮，新用户可能把 `EN` 当状态徽标而非按钮，且两处重复（F20）；③ 木鱼缩放行可见按钮是 `A−`/`A+`（`WoodfishPad.kt:314,330`），`A` 含义无界面解释（实际是 scale 缩放，设置页同功能标签为「木鱼缩放」`Strings.kt:346`），且本地化描述未进无障碍树（F10）；④ 统计窗月历「上个月/下个月」箭头按钮仅有图标+contentDescription（`StatsWindow.kt:211-243`），sighted 用户靠 `2026 年 12 月` 标签可理解，无大问题；⑤ 完成面板唯一按钮「知道了」同时承担关闭面板与放行已自动开始的休息，按钮文案不提示后续（见 F-补）。

## 三、问题清单（20 条，按严重度排序）

### P1 — 直接影响首次使用与核心文案正确性

**F1｜唯一首启引导条在生产默认宽窗首屏不可见（布局回归）**
- 证据：宽布局左栏顺序为 恢复横幅→计时环卡（wide `ringHeight=240dp`，测试注释实测计时卡约 326dp 口径含窄栏 286 环，`StoreScreenScreenshotTest.kt:546`）→完整 ConfigPanel（锁定帧实测卡片约 430dp 高，`store/screens/real-config-locked-zh.png` 1120×920 中卡面约 y25–891px）→CoachHint（`FocusDesk.kt:496-524`）；左栏滚动视口约 480dp（`FocusDesk.kt:469-472` 注释、`StoreScreenScreenshotTest.kt:514-516` 1120×720@2x）。coach 内容偏移约 740dp，scroll=0 时完全在折下；窄 880×600 视口约 360dp，ConfigPanel 本身约 410dp 已占满，coach（`FocusDesk.kt:629-633`）同样在折下。SPEC 要求「首启配置区下显示一行可关闭引导」（`docs/SPEC.md:96`），该顺序在单栏设计成立，宽双栏为路演首屏构图把计时环提前后（`FocusDesk.kt:467-472` 注释）引导被挤出首屏。商店 12 帧全部经同一夹具链路 `dismissCoach()`（`StoreScreenFixtures.kt:62-64`），无反证。
- 影响：新装用户首屏看不到任何操作教学，任务核心的「首次使用引导」在默认设备几何下事实缺失。
- 建议：把 coach 改为不依赖滚动位置的首屏浮层/顶部条（如 TopBar 下、或底部 CTA 上方的固定引导卡），或在宽栏把 CoachHint 移到 TimerSection 之前/与 CTA 同屏；至少保证 1120×720 与 880×600 两档 scroll=0 可见，并补一张 coachVisible=true 的截图测试。

**F2｜引导只有单行且永久关闭、无分步、无重播入口**
- 证据：`CoachHint` 仅一句文案+「知道了」（`FocusDesk.kt:809-828`）；`dismissCoach()` 写 `coach_dismissed=true`（`FocusController.kt:491-495`；`FocusSettingsStore.kt:116,121`），全仓无其他调用方；设置页无「重新查看引导」。
- 影响：误点「知道了」或老用户升级后永远失去引导；产品内不存在任务要求的 5 步引导。
- 建议：落地文末 5 步引导（可复用 coach 机制做 5 页分页或首启卡片序列），关闭后在设置→关于/语言附近提供「重新查看首次引导」；持久化键可复用但建议加版本号（如 `coach_seen_v2`）以便文案更新后再次提示。

**F3｜READY 态计时环大数字显示 `00:00`，而非将开始的 25:00**
- 证据：初始/回到 READY 时 `PomodoroState.block=null`（`core/PomodoroEngine.kt:43-57`），`frame().label = formatMmSs(remaining=0)` → `"00:00"`（`PomodoroEngine.kt:245-256`；`core/Time.kt:40-45`）；`TimerRing` 无条件渲染 `frame.label`（`ui/TimerRing.kt:144-150`）；单测中 `"25:00"` 断言发生在 `engine.start()` 之后（`PomodoroEngineTest.kt:49-52`）。每次短/长休结束回 READY（`PomodoroEngine.kt:304-317`）都会重现。
- 影响：首屏视觉中心是一个零值倒计时，配合「准备开始」语义上像「已结束/未加载」，削弱默认 25 分钟预期；新用户可能以为计时已坏。
- 建议：READY 帧用当前配置的下一专注时长（`settings.focusConfig().focusMs`）格式化 label（如 `25:00`），进度弧保持空；或在环内 READY 时改显预设文案「25 分钟」。注意与「第 n/4 轮」口径一致（早结束不进轮次，`PomodoroEngine.kt:203-205`）。

**F4｜统计窗空状态在首屏折下且无行动入口**
- 证据：见 2.2；空态卡 `StatsWindow.kt:260-278`，W2 无任何跳回/聚焦 W1 的按钮，`onClose` 只关窗（`Main.kt:91-99`）。
- 影响：用户按顶栏「统计」想了解数据时，首屏看到四个 0 瓦片与空图表/月历，最关键的解释文案要滚动才能看到，且读完仍需自己切回主窗。
- 建议：空数据时把空状态提升为 W2 首屏居中卡（替代或前置到 KPI 之前），加主按钮「去开始第一个专注」（通过 `LocalSpatialNavigator` 聚焦/关闭 W2 并回到 W1——具体导航 API 能力待核）；或在空态卡内放「返回专注台」按钮调用现有 `statsCloseAction` 链路。

**F5｜空状态口径与木鱼计数、<60 秒记录存在缝隙**
- 证据：木鱼计数按日独立持久化并进入 W2 第四瓦片（`core/FishStats.kt`；`FocusStats.kt:227`；`FocusController.kt:313`）；专注记录 ≥60 秒才计分钟/打卡（`FocusModels.kt:96-98`），但任何 session（含 <60 秒提前结束、跳过休息）都进 `recent`（`FocusStats.kt:207-210`），空态仅以 `recent.isEmpty()` 判定（`StatsWindow.kt:260`）。
- 影响：「完成第一次专注后，这里会出现统计」在两种情形下失真：只敲过木鱼时统计窗已有非零数字；刚结束一个几秒的专注后空文案消失但 KPI/图/日历仍全 0。
- 建议：空态判定改为「无 countedFocus 记录且无木鱼计数」或为「零数据」设计统一空态（区分「还没有专注」与「有记录但不足 1 分钟」）；文案可改为「完成一次专注（至少 1 分钟）后，这里会出现分钟、番茄与打卡」。

**F6｜锁定摘要条「25 / 5 · 4 轮」缺单位与图例，双「4」口径易混**
- 证据：见 2.1；字符串 `Strings.kt:232` 与 `:398`；轮次标签原句是问句「每多少个专注块后长休」（`:224`），但 `roundsUnit`「块」（`:225`）未被任何 UI 引用（见 F12），芯片只渲染裸数字（`ConfigPanel.kt:110`）。
- 建议：摘要条改为带单位的自解释格式，如中文 `番茄配置 · 25 分钟专注 / 5 分钟休息 · 每 4 块长休`（可两行或缩短为 `25/5 分钟 · 每 4 块长休`），英文 `Pomodoro · 25/5 min · long break every 4 blocks`；并把 pill 文案升级为「进行中锁定 · 下次开始可改」/ `Locked · editable next session`，把窄栏 `nextSessionHint` 的预期信息在宽栏补齐。

**F7｜首屏底部常驻禁用「结束」按钮：死控件 + 禁用 alpha 压淡**
- 证据：READY 分支渲染 `FocusSecondaryButton(text=endButton, onClick={}, enabled=false)`（`FocusDesk.kt:1109-1116`）；`FocusSecondaryButton` 未注入 `LocalDisableAlpha`（`FocusComponents.kt:109-139`），而 PICO Button 禁用态默认整体 0.3 alpha——团队在分段控件处已记录同一问题（`FocusComponents.kt:159-170` 注释：「PICO design Button paints the whole button … with LocalDisableAlpha (default 0.3) … crushed … to near-invisible」）。
- 影响：新用户首屏右侧有一个近乎透明、点了无反应的「结束」，既是按钮歧义也是视觉噪声；空间交互中注视禁用按钮可能无高亮反馈，体验像卡死。
- 建议：READY 时不渲染该次按钮（主 CTA 用 `weight(1f)` 占满或保留等宽空位但不画按钮）；若坚持占位，给 `FocusSecondaryButton` 同样包 `LocalDisableAlpha provides 1f` 并显式使用可读的禁用配色与 `enabled=false` 语义。

**F8｜提前结束的记录行显示计划分钟（如「25 分钟 · 专注」），与真实时长和统计口径矛盾**
- 证据：`RecordRow` 用 `session.plannedMinutes` 生成描述（`StatsWindow.kt:361-365`；`Strings.kt:320` `recordFocus = { minutes -> "$minutes 分钟 · 专注" }`）；早结束会话 `plannedMinutes=block.plannedMs/60000`（计划 25）而 `actualSeconds` 为真实活跃秒（`PomodoroEngine.kt:212-213,336`）；确认卡却显示真实「已专注 X 分 Y 秒」（`FocusDesk.kt:1157-1162`）；KPI/图表按 actualSeconds 且 <60s 不计（`FocusStats.kt:88-99`）。
- 影响：用户体验路径「开始 25/5 → 几秒后结束并记录 → 打开统计」会看到最近记录「25 分钟 · 专注 [提前结束]」，与「今日专注 0 分钟」直接冲突，损害统计可信度。
- 建议：记录行对 `completed=false` 的专注改用实际时长（`actualSeconds` 格式化为 `X 分 Y 秒` 或 floor 分钟），或在描述中区分「计划 25 分钟 · 实际 0 分 12 秒」；标签「提前结束」保留。可新增 `recordFocusEarly` 参数化字符串。

**F9｜触觉开关文案「仅提交与敲击」与实际全控件点选震动不符**
- 证据：开关文案 `短触觉反馈（仅提交与敲击）` / `Short haptics (commit and fish taps only)`（`Strings.kt:341,507`）；`FocusHaptics.select()` 是独立的轻选择脉冲（`FocusFeedback.kt:26-29`），在顶栏按钮、语言切换、统计/设置打开、所有分段芯片、开关、音色选择等处调用且全部以 `settings.hapticsEnabled` 门控（如 `FocusDesk.kt:124,207,211`；`ConfigPanel.kt:56,107,122`；`SettingsSubwindow.kt:97,114,129,155,181,195,235,250,267`；`WoodfishPad.kt:269,288,310,326`）。
- 影响：文案承诺的范围小于实际行为；用户关掉开关后确实全静（门控有效），但开启时每次点选都有震动，与「仅提交与敲击」的预期不符。
- 建议：文案改为「操作触觉反馈（点选、开始/结束与木鱼敲击）」/ "Haptic feedback for taps, commits and woodfish strikes"；或把 `select` 类调用改为不受该开关控制的系统 hover/选择反馈（需产品决策，不建议 silently 改行为）。

**F10｜木鱼 A−/A+ 按钮的本地化无障碍描述参数未被组件使用**
- 证据：`WoodfishPad.kt:307-331` 把 `copy.fishScaleMinusDesc`（「缩小木鱼」/ "Shrink wooden fish"，`Strings.kt:284-285,450-451`）与 `fishScalePlusDesc` 传入 `FocusSquareButton(label=...)`；但 `FocusSquareButton` 的 `label` 形参在函数体中完全未使用（`FocusComponents.kt:347-372`），按钮也没有 `.semantics { contentDescription = label }`；实际语义只剩内容 Text「A−」「A+」（`WoodfishPad.kt:314,330`）。对照月历箭头显式 `semantics { contentDescription = desc }`（`StatsWindow.kt:336-349`）与木鱼本体 `fishTapDesc`（`WoodfishPad.kt:212-214`）。
- 影响：读屏用户听到「A 减 / A 加」而非「缩小/放大木鱼」；中英描述键成为死参数。
- 建议：在 `FocusSquareButton` 的 Button modifier 上加 `.semantics { contentDescription = label }`（或让调用方像 MonthNavButton 一样自行加 semantics 并把内部 Text 设 `contentDescription=null`）；补一个语义断言测试。

### P2 — 文案一致性、无障碍接线与打磨项

**F11｜统计窗口「已打开」状态点无语义，`statsOpenBadgeDesc` 为死键**
- 证据：顶栏「统计」按钮内的绿色圆点是无 `contentDescription`/`semantics` 的 `Box`（`FocusDesk.kt:760-767`）；`statsOpenBadgeDesc`「统计窗口已打开」/ "Stats window is open"（`Strings.kt:25,377`）全 main 源码无引用（grep 仅命中定义）。
- 建议：给状态点加 `semantics { contentDescription = copy.statsOpenBadgeDesc }` 或把该状态并入统计按钮的 `contentDescription`（如「统计，窗口已打开」）。

**F12｜三个 i18n 键无引用，parity 测试不查死键**
- 证据：`roundsUnit`「块/blocks」（`Strings.kt:40,391`）、`cycleLabel`「第 n 个长休周期/Long-break cycle n」（`:62,410`）、`statsOpenBadgeDesc`（`:25,377`）均无 UI 引用；`I18nCompletenessTest` 只校验字段集合一致与非空（`app/src/test/kotlin/.../i18n/I18nCompletenessTest.kt:38-52`）。
- 影响：死文案参与翻译与评审噪声，未来改口径时不会被 UI 测试发现。
- 建议：要么在轮次芯片旁渲染单位（配合 F6）、在长休相位时用 `cycleLabel` 显示周期，要么删除死键；可在 i18n 测试中加「每个 String 键至少被引用」的静态扫描（白名单除外）。

**F13｜「关于」引用应用内不可达的仓库文件，缺隐私政策/发行主体/联系入口，版本号硬编码**
- 证据：`aboutBody` 含「产品代码 MIT；音频为 CC0 或脚本合成，见 ASSET_CREDITS.md」（`Strings.kt:357`；EN `:523`）；`ASSET_CREDITS.md` 是仓库根文档，不打进 APK、应用内无文档/链接查看器；设置→关于仅一段 Text（`SettingsSubwindow.kt:274-281`）。`PRIVACY.md:60-62` 仅给公开仓库 Issues 链接；`vibelab.yaml` 无 `contact_email`/隐私 URL 字段。版本 `v0.1.0` 硬编码在字符串里，与 `app/build.gradle.kts:18` 的 `versionName="0.1.0"` 重复。
- 影响：上架审核与用户寻求许可/隐私说明时，应用内没有可点的隐私政策或联系方式；任务规则要求此类信息用占位符，建议落地为 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`。
- 建议：关于段增加「隐私政策」「联系我们」两行（可打开 `{{隐私政策网址}}` 与 `mailto:{{联系邮箱}}`，需确认 PICO Spatial 环境的 Intent/浏览器能力，待核）；版本号从 `BuildConfig.VERSION_NAME` 注入字符串；`ASSET_CREDITS.md` 的关键许可可在应用内「致谢」子页展示或改为「素材许可见商店说明/仓库」。

**F14｜设置底部返回提示的层级链表述含混**
- 证据：`settingsBackHint`「Esc 或手柄 B 按层级返回：设置 → 确认卡 → 主界面」/ "Esc or controller B goes back layer by layer: settings → confirm card → main"（`Strings.kt:358,524`；渲染 `SettingsSubwindow.kt:283-288`）。实际返回优先级链为 W2 统计窗 → 清空统计确认 → 设置 Subwindow → 结束确认卡 → 完成面板 → 运行中结束确认 → 退出 Activity（`FocusController.kt:526-571`）；设置内点「清空全部统计」后内容被确认卡替换（`SettingsSubwindow.kt:87-90`），此时 B/Esc 先撤确认卡、再撤设置。
- 影响：箭头链读起来像「从设置返回会先到确认卡」，与实际方向相反，且把两种确认卡混为一层。
- 建议：改为「按 Esc 或手柄 B 关闭设置，返回专注主界面；有确认弹窗时先关闭弹窗」/ "Press Esc or controller B to close Settings and return to the desk; confirm dialogs close first."

**F15｜统计副标题是工程状态口径，不像给用户的话**
- 证据：`statsSubtitle`「与主窗口共享同一状态，实时同步」/ "Shares one state with the main window, live"（`Strings.kt:303,469`；`StatsWindow.kt:160-165`）。
- 建议：中文改「数据与主界面实时同步」；英文改 "Synced live with the main desk"。「共享同一状态」是 StateFlow 实现语言，用户不关心。

**F16｜7 日图今日列星期「一」单字形似破折号；中英文图例阈值不对等**
- 证据：图表 x 轴直接取 `weekdayShort[day.date.dayOfWeek.value - 1]`（`StatsCharts.kt:89-101`；列表 `Strings.kt:315` 为 `一…日`）；商店统计帧夹具今日固定 2026-12-28（周一，`StoreScreenFixtures.kt` sampleToday），`store/screens/real-stats-top-zh.png` 最右今日列的蓝色加粗标签呈现为一横，与「—」/缺标难以区分（日历表头的「一」有相邻二三四上下文则无碍）。中文图例明确「对勾表示当天有 ≥1 分钟有效专注」（`Strings.kt:317`），英文图例仅 "a check marks an active day"（`:483`），丢失 60 秒阈值（代码 `FocusModels.kt:97`）。
- 建议：图表轴标签用「周一/周二…」或今日列改「今天」（EN 可保留 Mon 或改 Today）；英文图例补 "a check marks a day with at least 1 focused minute"。

**F17｜英文术语不统一与个别生硬译法**
- 证据：核心物件在 EN 束中 `fishTitle="Wooden fish"`（`:441`）、`timbreSection="Wooden fish"`（`:510`）、缩放描述 "Shrink/Enlarge wooden fish"（`:450-451`），但音效开关是 `"Woodfish sound"`（`:455`）、设置里同开关复用该键（`SettingsSubwindow.kt:178`）；声景第二轨中文「林鸟」（`:295`，素材为林鸟 CC0，`README.md:25`）英文为 `"Forest"`（`:461`），单独成轨名像「森林」而非鸟鸣；完成面板 `"$minutes min · tomato #$round this cycle"`（`:435`）中 "tomato #1" 不符合英文番茄钟习惯（环内已有 "Round 1 / 4"，`TimerRing.kt:159`）；结束确认 `"You focused for $minutes min $seconds sec. It will be recorded."`（`:428`）缩写生硬。
- 建议：统一物件名为 "Wooden fish"（开关改 "Wooden fish sound"，代码标识符 Woodfish 无需动）；轨道改 "Forest birds"；完成行改 `"$minutes min · Pomodoro $round of $rounds"`（需把 total 传入或复用 roundLabel 口径）；确认句改 `"You focused for X minutes and Y seconds. This will be saved to your stats."`（参数化单复数或接受 "Xm Ys" 口语形式）。

**F18｜首启 coach 中文措辞与空间指代问题**
- 证据：`coachText` 中文「注视按钮会高亮，捏合即可操作；敲一敲下面的木鱼试试。」（`Strings.kt:215`）；英文 "Look at a control to highlight it, then pinch to activate. Try the wooden fish below."（`:381`）。「注视按钮会高亮」缺条件（应为「视线落在按钮上时」）；「下面的木鱼/below」在生产默认宽双栏中木鱼位于**右栏**（`FocusDesk.kt:540-582`，与左栏 coach 同排），在窄栏顺序中 coach 之后还有 TimerSection 才到木鱼（`FocusDesk.kt:631-662`），两档几何下「下面」都不准确；整句没有引导主 CTA「开始专注」，也没有说明目标（完成一个 25 分钟番茄）。
- 建议：用文末 5 步引导整体替换；若保留单条，改为「视线移到按钮上，按钮高亮后捏合即可；底部蓝色『开始专注』是主操作，右边的木鱼可以随时敲。」

**F19｜键盘映射长提示埋在滚动区末尾，对头显主受众是噪声**
- 证据：`keyboardHint`（`Strings.kt:217,383`）在宽布局右栏 SoundscapePanel 之后（`FocusDesk.kt:586-592`）、窄栏整列最末（`:666-672`），scroll=0 不可见；内容为 `键盘：空格 开始/暂停 · K 敲木鱼 · [ ] 缩放 · S 统计 · G 设置 · Esc 返回`。
- 建议：头显主交互是眼动+手柄，该提示更像桌面/调试辅助；收进设置页「关于/操作说明」或仅在检测到物理键盘时显示（PICO OS 外接键盘场景是否存在待核）；若保留在主台，缩短为「手柄 B / Esc 返回」等头显相关键，键盘映射放 README 与设置。

**F20｜语言切换双入口重复；Augment 胶囊与底栏关系缺真机验证**
- 证据：顶栏语言按钮（`FocusDesk.kt:770-786`）与底部 Augment 胶囊内语言按钮（`FocusDesk.kt:263-285`）调用同一 `toggleLocale()`、标签逻辑完全相同（ZH 态显 `EN`、EN 态显 `中`）；胶囊状态文本与计时环信息重复（`FocusDesk.kt:257-262,1267-1296`）。Augment 是 Spatial SDK 3D 锚点（`FocusDesk.kt:238-245`），不进入 JVM 截图树（测试宿主说明 `StoreScreenScreenshotTest.kt:36-44`），仓库明确无真机截图与验收记录（`README.md:77-81`）。
- 影响：两个同功能语言按钮在空间中可能造成视觉重复；胶囊锚定窗口 Bottom 并带 y=-20/z=24 偏移（`FocusDesk.kt:241`），与窗内常驻底部 CTA 栏是否重叠、胶囊内 60dp 热区与注视链是否正常，均待真机核验。
- 建议：真机验收时专项核对胶囊位置/遮挡/交互（纳入 SPEC §11.4 验收清单）；考虑移除胶囊内语言按钮、只保留状态文本，语言切换统一在顶栏与设置。

## 四、做得好、应保留的设计（评审中核实的优点）

1. 路径极短且默认值温和：新装默认 25/5、轮 4、长休 15、雨轨 40%，一键开始即完整番茄闭环（`FocusSettings.kt:30-49`；`README.md:17-19`）。
2. 文案与代码口径高度一致：所有时长/轮次/缩放范围、60 秒统计门槛、2 秒连击窗、180ms 回弹等数字均可在 `core/` 与 `tokens/FocusTokens.kt` 核验，未发现夸大功能或编造政策。
3. 异常与危险操作文案完整：文件损坏隔离/备份恢复/高版本只读降级三条横幅（`Strings.kt:368-371,534-537`）、清空统计二次确认（`:352-355`）、结束确认用真实时长（`FocusDesk.kt:1157-1162`）。
4. 双语工程纪律好：单一数据类 + 编译期字段 parity + 测试扫描 CJK 字面量（`FocusStrings.kt:21-191`；`I18nCompletenessTest.kt`），中英截图栏序几何一致（`real-desk-running-en.png`）。
5. 无障碍底座扎实：60dp 注视/捏合热区、相邻 ≥16dp 间距令牌（`FocusTokens.kt:179-194`）、大字号 1.15×、降低透明度实底、减少动效、Esc/B 逐层返回链（`FocusController.kt:526-571`）。
6. 资源层应用名中英映射正确，未发现任务中担心的字符串资源互换问题（已用源码与 APK 资源表双向复核）。

## 五、重写后的 5 步引导文案（中英）

设计原则：每步只讲一件事、单条正文控制在 40 个汉字 / 22 个英文词以内（空间面板 1–1.5 m 视距可读）；第 1 步即点明目标与主 CTA；方位词不依赖栏布局（用「底部蓝色按钮」「右侧木鱼」这类在 1120×720 宽栏成立、窄栏可滚动到达的表述）；可分页、可跳过、完成后写 `coach_seen_v2`，设置内提供重播。建议以首启居中/底部固定引导卡承载（不随左栏滚动），复用现有 `CoachHint` 的 AccentSoft 样式与 `dismissCoach` 持久化，新增 `coachStep` 状态与 `nextCoachStep/skipCoach/replayCoach` 意图；下列文案可直接落入 `FocusStrings`（建议键前缀 `coachStep1Title/Body …`，并同步 EN 束以过 parity 测试）。

### 中文（默认 locale）

- **第 1 步 · 欢迎**
  - 标题：`欢迎使用专注舱`
  - 正文：`一扇窗口装下番茄钟、声景和电子木鱼。全程离线、无需账号，现在用 5 步开始第一个专注。`
- **第 2 步 · 选时长**
  - 标题：`默认 25 分钟专注 + 5 分钟休息`
  - 正文：`配置已就绪，也可点「自定义」把专注调到 1 分钟先试跑；开始前随时能改。`
- **第 3 步 · 开始**
  - 标题：`点底部蓝色「开始专注」`
  - 正文：`视线移到按钮上，高亮后捏合（或按空格）。计时环开始走动，第一个番茄就开始了。`
- **第 4 步 · 专注中的小工具**
  - 标题：`敲木鱼、混音，都不打断计时`
  - 正文：`注视右侧木鱼捏合或按 K 敲击；在「声景混音」里打开雨声等音轨、拖动音量。`
- **第 5 步 · 完成与回看**
  - 标题：`到点自动记录，休息后再继续`
  - 正文：`25 分钟完成后会弹出完成面板并自动进入 5 分钟休息；点顶栏「统计」查看分钟、番茄、连续天数与月历打卡。`
- 引导控件文案：`上一步` / `下一步` / `跳过引导` / 末步主按钮 `开始专注`（点击后同时关闭引导并触发 `startFocus()`，形成「引导最后一步即开始」的闭环）；设置入口：`重新查看首次引导`。

### English（en-US）

- **Step 1 · Welcome**
  - Title: `Welcome to FocusSpace`
  - Body: `One window for your pomodoro timer, soundscapes and a wooden fish. It works fully offline with no account. Five quick steps to your first focus session.`
- **Step 2 · Pick a length**
  - Title: `Default: 25 min focus + 5 min break`
  - Body: `The setup is ready. Tap Custom to try a 1-minute focus first. You can change anything before you start.`
- **Step 3 · Start**
  - Title: `Tap the blue "Start focus" button at the bottom`
  - Body: `Look at the button until it highlights, then pinch (or press Space). The ring starts counting and your first pomodoro begins.`
- **Step 4 · Tools while focusing**
  - Title: `Tap the fish or mix sounds — the timer keeps running`
  - Body: `Look at the wooden fish on the right and pinch, or press K. Open rain or other tracks in Soundscape mix and drag their volume.`
- **Step 5 · Finish & review**
  - Title: `Saved automatically, then a break starts`
  - Body: `After 25 minutes a completion panel appears and a 5-minute break starts automatically. Tap Stats in the top bar for minutes, tomatoes, streak and calendar check-ins.`
- Guide controls: `Back` / `Next` / `Skip tour` / final primary `Start focus` (closes the tour and calls `startFocus()` in one action); Settings entry: `Replay first-run guide`.

### 落地与验收建议

1. 引导容器固定在 W1 窗口内不随滚动列移动（推荐底部 CTA 上方或 TopBar 下方通栏卡），保证 1120×720 与 880×600 两档 scroll=0 可见；为 `coachVisible=true` 的 5 个步骤各补一张 Roborazzi 帧（现有夹具统一 dismiss coach，`StoreScreenFixtures.kt:62-64`，应新增首启夹具）。
2. 第 3 步可加对底部主 CTA 的临时高亮/锚点（不遮罩、不阻断，符合 `docs/SPEC.md:96`「不遮罩、不阻断、不弹权限框」）；眼动高亮链复用现有 `spatialHoverEffect` 与 60dp 热区。
3. 配合 F3 把 READY 环显 `25:00`、F7 去掉禁用「结束」，首屏视觉与第 2/3 步文案完全一致。
4. 统计空状态（F4/F5）建议与第 5 步呼应：W2 空态卡加「去开始第一个专注」按钮；引导第 5 步的「至少 1 分钟才打卡」口径可与 `calendarLegend` 对齐。
5. 真机验收（由使用者本人在 Space Pro 执行，仓库目前无真机记录，`README.md:77-81`）：首启引导在双眼注视下的高亮/捏合、5 步翻页的手柄 B 行为（应只关引导或回上一步，不触发 `handleBack` 退出，需与 `FocusController.handleBack()` 优先级链协调，`FocusController.kt:526-571`）、Augment 胶囊与引导卡是否重叠——以上真机结论本评审标「待核」。

## 六、来源与边界声明

- 本报告所有结论均可由上述本机文件行号或 `store/screens/` 截图复核；布局折下为源码参数 + 已提交 PNG 尺寸的推断，未运行应用、未执行 adb、未做真机验证。
- 未引用任何外部网页；未使用第三方游戏/影视 IP 名称或素材；报告不含个人信息。涉及发行主体、联系邮箱、隐私政策网址的上架信息，按任务规则以 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位，需由维护者在提交 Vibe Lab / Space Program 表单前补齐（当前 `vibelab.yaml` 的 `app.id` 仍为 null、无 contact/privacy 字段，`vibelab.yaml:17-19`）。
