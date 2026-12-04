# 灯下回信 Letters Under the Lamp · 空间交互评审（uiux_r3）

- 评审日期：2026-12-04
- 评审对象：`~/Developer/Personal/lamp-letters-xr`（灯下回信 v0.1.0，包名 `io.github.boulea7.lampletters`；Kotlin + PICO Spatial SDK BOM 6.3.4 Spatial Compose；目标 PICO Space Pro / PICO OS 6）
- 评审 lens：空间交互五维——多窗口用法、手势与手柄、音频氛围、键盘兜底、目标尺寸；产出总体评分（满分 15）、最多 20 条问题、5 个低成本空间升级点
- 证据来源（均为本机文件，2026-12-04 13:15–13:40 只读核对）：
  - 文档：`README.md`、`docs/SPEC.md`（299 行）、`docs/SOAK_CHECKLIST.md`、`docs/LETTER_SOURCES.md`、`PRIVACY.md`、`ASSET_CREDITS.md`、`store/README.md`、`vibelab.yaml`
  - 源码：`Main.kt`、`platform/LaunchActivity.kt`、`platform/SpatialApplication.kt`、`AndroidManifest.xml`、`tokens/LampTokens.kt`、`tokens/SpatialTokens.kt`、`state/LampLettersController.kt`、`core/state/DwellTracker.kt`、`core/time/Countdown.kt`、`spatial/LampFeedback.kt`、`spatial/SpatialAudioCuePlayer.kt`、`spatial/SpatialHapticFeedback.kt`、`ui/common/LampUi.kt`、`ui/desk/MainDeskScreen.kt`、`ui/desk/EnvelopeCard.kt`、`ui/desk/DeskScene.kt`、`ui/desk/BrandMark.kt`、`ui/reader/ReaderScreen.kt`、`ui/writing/WritingScreen.kt`、`ui/settings/SettingsPanel.kt`、`i18n/LampCopy.kt`
  - 截图：`store/screens/` 10 张 Roborazzi/Robolectric JVM 真实 Compose 渲染（desk 默认/秋/EN/1040×640/1120×640、reader、writing-future、locked-preview、reader-future zh/en），并对关键区域做了像素裁剪与按钮高度实测
  - 本机门禁实跑：`node ~/Developer/Personal/pico-space-pro-kit/tools/spatial-lint/cli.mjs --strict <lamp 仓>`（76 文件，0 error / 3 warning）；`python3 -I tools/vibelab_check.py --apk app/build/outputs/apk/release/app-release-unsigned.apk`（PASS 21 / WARN 0 / FAIL 1）；聚合 `app/build/test-results/testDebugUnitTest/TEST-*.xml`（28 个类、141 tests、0 failures）
  - 旁证（团队既往真机待核记录）：`~/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/reviews/netsight-1.md:132`、`docs/iterate/NETSIGHT_BACKLOG.md:195`、`docs/handoff/reviews/openlark-4304.md:219`、`~/Developer/Personal/wordspace-xr/docs/dev/SPATIAL_API_NOTES.md`
- 证据边界：本评审未运行应用、未执行 adb、未连接头显；所有「真机输入行为」结论均标【待核】。截图是 JVM 渲染的同一套 Compose 树（`store/README.md` 说明、`StoreScreenScreenshotTest.kt` 头注释），布局与尺寸结论由截图像素与源码互证；交互时序结论来自源码与单元测试，不等于头显实测。
- 仓库状态提示：评审时 lamp 仓 HEAD 为 `bc99746`，但工作树有 9 个已修改文件（含 `ReaderScreen.kt`、`SettingsPanel.kt`、`LampCopy.kt`、`EnvelopeCard.kt`、`LampLettersController.kt` 等）与未跟踪新文件 `core/state/FutureLetterBanner.kt`；`store/screens/` 在评审期间仍有新截图生成（7→10 张）。本评审以**评审时刻工作区当前源码与截图**为准，未提交状态的风险见问题 3。

## 总体评分：11 / 15

一句话结论：这是一款工程纪律和视觉完成度都明显高于平均参赛作品的空间应用——三窗口契约、单一开信闸门、注视状态机、多通道等价、60dp 热区、对比度令牌、双语与无障碍开关、原子持久化和 141 项测试都有代码与渲染证据；但作为「空间交互」评审，最核心的**注视 1 秒启封所依赖的 hover 状态接线没有任何真机证据**（且正是团队既往评审标记过的同类待证模式），**信匣横向溢出使第三封内置经典书信在默认布局下只是一条渐隐残影、且没有任何可见翻页 affordance**，日期选择退化为逐天步进，SPEC 承诺的陶土焦点环未落地。这些问题绝大多数是 0.5–1 人日的低成本修补；完成问题 1–3 的修复与真机输入矩阵验收后，预计可达 13–14/15。

| 评审维度（各 3 分） | 得分 | 主要依据 |
| --- | --- | --- |
| 多窗口用法 | 2.4 / 3 | 三容器 DSL + 最小尺寸约束 + 进程共享控制器 + 返回层级路由完整（`Main.kt:39-108`、`LampLettersController.kt:401-423`）；扣分：窗口初始布局无编排、信匣溢出导航不可发现（问题 1、20）、Subwindow 滚动真机待核（问题 15） |
| 手势与手柄 | 2.3 / 3 | DwellTracker 相位机（暂停续计/200ms 衰减）、四通道同闸门、OpenCoalescer 去重、ZeroHoverBuzz 配置、事件级触觉（`DwellTracker.kt`、`EnvelopeCard.kt:104-139`、`SpatialHapticFeedback.kt:16-22`）；扣分：hover 状态驱动真机未证（问题 2）、LazyRow 滚动输入未知（问题 1）、触觉硬编码右手（问题 10） |
| 音频氛围 | 1.7 / 3 | 反馈克制、CC0 铃 1.8s/48kHz/mono 合规、全防御 try/catch、音效开关与零 hover 音（`LampFeedback.kt`、`SpatialAudioCuePlayer.kt`）；扣分：无氛围层（SPEC 主动裁剪）、启封双音叠加、无音量、到期无专属音、Core AudioResource 预载未播放（问题 11） |
| 键盘兜底 | 2.0 / 3 | 全部控件走 PICO 设计 Button/Slider/Switch/TextField，BackHandler + OnBackInvoked 双层路由，物理键盘输入可用；扣分：承诺的 3dp 焦点环无代码、嵌套焦点停点、语义名丢失、模态焦点泄漏、信匣不能键盘翻页（问题 4-8） |
| 目标尺寸 / 视觉与无障碍 | 2.6 / 3 | 所有 Lamp 按钮统一 `lampHitTarget()` 60dp；像素实测三类主按钮渲染高度精确 120px=60dp；暖纸令牌对比度核算、RTL、减少透明度/降低动态贯穿、i18n parity 测试；扣分：锁定面板删除按钮折行（问题 9）、10sp logo 触发 lint（问题 17）、焦点可见性待真机（问题 5） |

评分口径：15 分制下，12+ 为「可直接参赛且交互扎实」，10–11 为「完成度高但有关键路径未验证/可达性缺口」，8–9 为「主闭环有明显摩擦」。本作品当前落在 11：代码与 JVM 证据强，但空间交互的「最后一米」（真机 gaze/滚动/焦点）恰好全部未验。

## 一、问题清单（20 条，按严重度排序）

### P1 · 影响核心内容可达性与主路径可信度

**问题 1｜信匣第 3/4 封信没有空间导航入口，第三封内置经典在默认布局下只是渐隐残影**
- 证据：`ui/desk/MainDeskScreen.kt:549-557` 的卡宽公式 `cardWidth = (maxWidth - 8 - 40 - 64) / 2` 在任何窗口宽度下都恒定「2 张完整卡 + 约 64dp peek」；`EnvelopeShelfRow` 用横向 `LazyRow`（`MainDeskScreen.kt:564-591`），溢出只能靠拖拽滚动。页点 `ShelfPageDots` 的圆点是纯 `Box`，没有 `clickable`/`onClick`（`MainDeskScreen.kt:719-734`），全仓没有 `animateScrollToItem/scrollToItem`（grep 无命中），也没有左右箭头按钮。
- 截图互证：`store/screens/real-desk-default-zh.png`（2240×1360=1120×680dp@2x）中第 3 张卡（朱生豪《老之将…》）的标题与「启封」按钮落在右缘 64dp 渐变淡出带内，CTA 只剩一个陶土圆角残影（裁剪图 `/tmp/lamp-review-crops/desk-card3-rail.png`）；4 个页点对应 4 封信，第 4 张（林觉民《与妻书》）完全在视口外。首启无用户信时只有 3 封种子信，此时被 peek 淡出的恰好是第 3 封种子信。
- 教学缺口：首启引导三行只讲注视/捏合/写信（`i18n/LampCopy.kt:228-231`），未提「左右滑动看更多信」；底部提示 pill 也只有「注视片刻启封·捏合立即打开」（`LampCopy.kt:216`）。
- 输入风险【待核】：PICO 空间面板中 gaze+pinch/手柄射线能否对 `LazyRow` 做拖拽滚动、键盘 Tab 聚焦视口外卡片按钮时 Compose 是否自动滚入，均无真机证据；团队同类项目已把「自定义列表/hover 在 PICO 输入管线下的行为」列为待真机项（`~/Developer/Personal/pico-space-pro-kit-claude/docs/iterate/NETSIGHT_BACKLOG.md:195`）。
- 影响：SPEC §2.2 的「夜读经典 10–20 分钟读三封」与 README 首段卖点（3 封公有领域书信）在评审 3–15 分钟窗口内可能只被看到 2 封；这是本次评审发现的最大空间交互缺口。
- 建议：见升级点 U1（可点页点 + 边缘箭头 + snap，或改为一屏 3 张完整卡）。

**问题 2｜核心「注视 1 秒启封」由 `collectIsHoveredAsState()` 驱动，该 hover 状态在 PICO 真机上对自定义卡片是否生效未验证**
- 证据：`ui/desk/EnvelopeCard.kt:94-124` 用 `MutableInteractionSource` + `collectIsHoveredAsState()` + `Modifier.hoverable` 把 hover 喂给纯状态机 `DwellTracker`（`core/state/DwellTracker.kt`，单测覆盖完整）；视觉高亮另走 SDK `spatialHoverEffect()`（`EnvelopeCard.kt:159`）。即进度环计时依赖 Compose hover 事件，而不只是 SDK 的视觉 hover。
- 旁证：团队既往三份评审已标记同一模式风险——NetSight「`collectIsHoveredAsState()` 在 PICO gaze+pinch 下对文字按钮是否生效……需 T06 真机确认」（`docs/handoff/reviews/netsight-1.md:132`、`docs/iterate/NETSIGHT_BACKLOG.md:195`）；OpenLark 评审「Compose hover/focus 由指针/键盘事件驱动，PICO 眼动是否把 gaze-hover 喂给裸 clickable Row 未验证」（`docs/handoff/reviews/openlark-4304.md:219`）。
- 验收缺口：`docs/SPEC.md:260-288` §12.2 真机流程复选框全部未勾；`store/README.md:105-107` 写明真机 2560×1440 截图仍是上架前收尾；`docs/SOAK_CHECKLIST.md:1-10` 的 30 分钟真机协议明确由创作者本人执行、Agent 不连头显。仓库内 141 个测试与 10 张 JVM 截图只能证明状态机与渲染，不能证明 gaze 输入接线。
- 影响：若真机 gaze 不向自定义 `hoverable` 节点投递 hover 状态，注视满 1 秒自动启封这一「第一卖点」在头显上不工作；所幸显式「启封」PICO 按钮、卡片 `clickable` 的捏合/扳机、键盘 Enter 三条等价通道在代码上同闸门（`EnvelopeCard.kt:141-150、213-224`；`LampLettersController.kt:508-533`），应用不会卡死。
- 建议：提交前按 U5/验收清单做真机输入矩阵；若 hover 状态不通，改用 `spatialHoverEffect` 富重载的 hover 上下文或把 dwell 挂到 PICO `Button` 的交互状态上（API 见 `SPATIAL_API_NOTES.md:841`）。

**问题 3｜评审对象是未提交工作区，与提交锁定 SHA/云端构建可能不一致；仓库自检当前有 1 个 FAIL**
- 证据：`git status`（2026-12-04 13:17）显示 `M` 9 个文件（`LocalDates.kt`、`LampCopy.kt`、`LampLettersController.kt`、`EnvelopeCard.kt`、`ReaderScreen.kt`、`SettingsPanel.kt`、`LampCopyParityTest.kt`、`StoreScreenFixtures.kt`、`StoreScreenScreenshotTest.kt`）+ 未跟踪 `core/state/FutureLetterBanner.kt`；HEAD 停在 `bc99746 test: add 45-minute seeded soak simulation`。评审期间 `store/screens/` 从 7 张增至 10 张（新增 `real-locked-preview-zh.png`、`real-reader-future-zh/en.png`），`app/build/test-results` 在 13:19 被重新生成（聚合 141 tests/0 failures，而 `README.md:67` 仍写「122 个全部通过」）。
- 门禁实跑：`tools/vibelab_check.py` 对 13:11 构建的 release APK 报 `汇总: PASS 21 · WARN 0 · FAIL 1`，唯一 FAIL 为「vibelab.yaml 清单 Schema/限制/枚举：版本说明（notes）1038 字符，超过上限 1000」。
- 影响：SPEC §12.5（`docs/SPEC.md:288`）与 `README.md:144` 要求提交网页表单锁定完整 40 位 SHA；若工作区 WIP（未来信仪式 banner、预览到期、OpenCoalescer 重开修复、删除按钮截图测试）不提交或不重建，Vibe Lab 云端构建的 `bc99746` 不含本次评审看到的部分交互（例如旧版 `EnvelopeCard` 的 `openFired` 一次性闩锁会导致同一封信在卡片组合生命周期内只能开一次——该缺陷在工作区已由 `OpenCoalescer` 窗口去重修复，见 `git diff EnvelopeCard.kt`）。
- 建议：评审结论落地后统一提交 WIP、更新 README 测试数、把 `vibelab.yaml` notes 压到 ≤1000 字符、重跑全部门禁并锁定新 SHA。

### P2 · 交互契约与键盘/无障碍兜底

**问题 4｜未来信日期不能选任意日期：SPEC 写的 DatePicker 被换成「前一天/后一天/一年后」步进**
- 证据：`ui/writing/WritingScreen.kt:424-458` `DatePickerRow` 只有三个步进按钮 + 一个不可点击的 `Text(date.toString())`（陶土色加粗，视觉上像可点控件）；SPEC §6.5.3（`docs/SPEC.md:126`）要求「额外显示 `DatePicker` 选启封日期（粒度为日，最小明天，默认今天 +365 天）」。SDK 6.3.4 已编译验证自带 `com.pico.spatial.ui.design.windows.DatePicker/DateRangePicker`（`~/Developer/Personal/wordspace-xr/docs/dev/SPATIAL_API_NOTES.md:710`）。
- 影响：用户想约定「100 天后」需点「后一天」约 100 次（每次都是一次 gaze/捏合/按键），「写给未来的自己」的仪式感与可用性受损；键盘用户同样只能逐次激活按钮。最小明天的禁用逻辑本身正确（`WritingScreen.kt:439`）。
- 建议：见升级点 U3（日期文本改为按钮并弹 SDK DatePicker，保留快捷步进）。

**问题 5｜SPEC §9.2 承诺的「3dp 陶土焦点环」在代码中不存在，自定义卡片根焦点可见性无保障**
- 证据：全 `app/src/main/kotlin` grep `focusBorder/drawFocusRing/onFocusChanged/FocusRequester/focusIndicator` 无业务命中；`LampTokens.kt` 只有颜色/尺寸令牌，无焦点环修饰。PICO 设计 `Button`/`Switch`/`Slider` 自带 SDK 焦点态（`LampUi.kt` 全部控件基于 `com.pico.spatial.ui.design.Button`），但信封卡根是自定义 `Column.clickable(indication = null, role = Role.Button)`（`EnvelopeCard.kt:152-166`），`indication=null` 同时去掉了涟漪与默认焦点指示。
- 影响：键盘/控制器射线在自定义卡片根上的焦点位置可能不可见或仅靠 SDK 全局焦点样式【待核真机】；这与 `docs/SPEC.md:229`「焦点环用 3dp 陶土色保证键盘/控制器焦点可见」的验收口径不符。
- 建议：给卡片根加显式焦点边框（`onFocusChanged` 记录焦点 + `drawBorder`/`border` 3dp `LampTokens.Accent`，与 hover 的 scale/rim 区分），或把卡片根改为 SDK 可点容器。

**问题 6｜每张信封卡存在「卡片根按钮 + 内部 CTA 按钮」两个嵌套焦点停点，Tab 顺序冗余**
- 证据：卡片根 `clickable(role=Role.Button)`（`EnvelopeCard.kt:161-166`）与卡内常驻 `LampPrimaryButton`/`LampGlassButton`（`EnvelopeCard.kt:213-233`）都可聚焦，且二者触发同一 `fireOpen/onLockedDetails`。
- 影响：仅键盘走查时每张卡要按两次 Tab 才能越过；焦点落在卡片根时激活的是整卡点击语义，落在内部按钮时是 CTA，无障碍树中出现两个同名/近名按钮；横向 LazyRow 中视口外卡片的焦点顺序还可能造成 Tab 跳跃【待核】。
- 建议：指针路径保留整卡点击，语义/焦点只保留内部 CTA（卡片根不加 `Role.Button`，或用 `semantics(mergeDescendants=true)` 并让内部按钮成为唯一 action）。

**问题 7｜启封按钮的信件级无障碍描述被丢弃，多张卡的启封按钮同名**
- 证据：`EnvelopeCard.kt:214-224` 给启封按钮传了 `iconContentDescription = copy.cardOpenCd(letter.title)`，中文文案为「启封信封《赤子孤独》」（`i18n/LampCopy.kt:224`，英文 `Open envelope "<title>"` 在 `LampCopy.kt:385`）；但 `LampPrimaryButton` 仅在 `leadingIcon != null` 时把 `iconContentDescription` 挂到 `Icon`（`ui/common/LampUi.kt:137-144`），而启封按钮调用时没有 `leadingIcon`，该参数被静默忽略，按钮可访问名只剩 Text「启封」。对照：锁定卡的「详情」按钮传了 `leadingIcon = Lock`（`EnvelopeCard.kt:226-232`），其 `cardLockedCd` 能挂到锁图标上。
- 影响：屏幕阅读器/无障碍焦点无法区分四张卡的「启封」；PICO OS 无障碍能力与真机表现【待核】，但语义接线缺陷在代码层确定。
- 建议：给 `LampPrimaryButton/LampGlassButton` 增加 `contentDescription: String? = null` 并通过 `Modifier.semantics { this.contentDescription = … }`（或 `Button` 的 semantics）直接命名按钮；启封按钮传入 `cardOpenCd(title)`。

**问题 8｜模态确认框不拦截背景焦点，键盘用户可在弹窗打开时操作背景滑杆**
- 证据：`ui/common/LampUi.kt:319-328` 的 `LampConfirmDialog` 只有消费指针的全屏 scrim，无 `FocusGroup`/焦点陷阱；主窗灯控滑杆 `LampSlider(onChange = controller::setLampBrightness …)`（`MainDeskScreen.kt:822-835`）直连控制器，没有像 `openLetter`/胶囊回调那样检查 `mainModalOpen()`（门控定义在 `MainDeskScreen.kt:131`，用于 `:146、241、247、253、259`）。
- 影响：确认框（清除全部/删除信/封存确认）打开时，Tab 仍可把焦点移到背景的亮度/色温 Slider 并按方向键改值；指针路径被 scrim 挡住但键盘路径没有。写信窗封存确认打开时背后表单仍可编辑（确认回调取当前快照，`WritingScreen.kt:369-387`，影响较小）。
- 建议：对话框根加 `FocusGroup`/`focusProperties` 或在背景控件回调统一加 modal 门控；真机验证 Tab 循环不逃出模态。

**问题 9｜锁定信息面板的「删除」按钮文案在 400dp Subwindow 内折成两行，英文/大字号更糟**
- 证据：新截图 `store/screens/real-locked-preview-zh.png`（评审期间由工作区新测试生成）中，底部右侧 danger 按钮「删除这封未到期信」在半宽内折为「删除这封未 / 到期信」两行，垃圾桶图标与文字拥挤；代码 `ui/settings/SettingsPanel.kt:598-607` 的按钮用 `Modifier.weight(1f)` + `LampGlassButton`（内部 Row 含 22dp 图标 + 17sp 粗体 Text，`LampUi.kt:187-206`），Text 无 `maxLines`/自动缩字。英文文案 `lockedDelete = "Delete this sealed letter"`（`LampCopy.kt` 英文段）更长。
- 影响：目标高度虽被 `lampHitTarget()` 保到 60dp（像素实测同类按钮 120px@2x=60dp），但双行标签在 PICO 大字号设置或英文 locale 下可能三行/裁切，破坏性操作的可读性与点击确定性下降；该面板是未来信唯一删除路径（SPEC §6.6）。
- 建议：按钮文案缩短为「删除」（图标 + 二次确认对话框已含信标题），或让该按钮占整行、「关闭」占整行/半宽；加 `maxLines=1` + `AutoSize` 或减小该按钮字号。

**问题 10｜触觉脉冲全部硬编码右手控制器，左手/裸手路径反馈路由未处理**
- 证据：`spatial/SpatialHapticFeedback.kt:44-49` `pulse(..., hand: HandController = HandController.Right)`；`spatial/LampFeedback.kt:101-125` 的启封（55/160Hz/26ms）、保存（32/220/14）、封存（48/140/22）、删除（68/120/28）全部用默认右手；`commitPinch()`（`:32-34`）也固定 Right 且当前无调用方。
- 影响：用户用左手柄扣扳机或左手捏合时，触觉可能只从右手控制器发出（若右手未连接/放下则无反馈）【待核真机路由】；SPEC §8（`docs/SPEC.md:223`）定义了事件脉冲参数但未规定手别。零 hover 震动配置本身正确（`SpatialHapticFeedback.kt:16-22`，三个窗口根都注入，`Main.kt:49-51、74-76、101-103`）。
- 建议：从触发输入（控制器事件/捏合手别）取活动 `HandController` 传入；无法判定时双手各发一次或退化为系统触觉；真机用左右手柄各走一次启封验证。

**问题 11｜音频氛围偏薄且反馈层叠加：启封双音同播、无环境层、到期无专属音、Core 音频资源预载未使用**
- 证据：启封时 `LampFeedback.sealOpen()` 同时调用 `cues.playCommitCue()`（PICO 系统 `StateSuccess`）与 `chime.play()`（CC0 `seal_open.wav`，实测 1.8s、单声道 48kHz、16-bit PCM、169KB）（`LampFeedback.kt:101-107`；资产实测）；`SealChimePlayer` 用 `MediaPlayer` 同步 `prepare()` 并在首次播放时于主线程拷贝 assets 到 cache（`spatial/LampFeedback.kt:30-72`，文件仅 169KB，实际风险低）。
- 氛围缺口（SPEC 主动裁剪，不算违约）：`docs/SPEC.md:224` 明确「不做背景音乐/长环境循环」、`:245` 列入 v1 不做；应用只有 UI  cue + 一声铃，无音量调节（只有音效开关，`MainDeskScreen.kt:980-995`、`SettingsPanel.kt:151-156`）；未来信到期提示复用 `StateSelected`（`LampFeedback.kt:138-140`），与普通按钮选择同音。
- 资源冗余：`SpatialAudioCuePlayer.preloadIfNeeded()` 用 Core `AudioResource.load` 加载 `spatial_commit_cue.wav`（0.24s）但播放只走 `uiAudioPlayer.playSystem(...)`（`SpatialAudioCuePlayer.kt:53-68`），加载的 ECS 资源从未挂音频实体/播放；三个窗口各 `rememberLampFeedback` 各建一个 player 并各 load 一份，`onDispose` 释放（`:96-106`）。
- 建议：见升级点 U4（音效分层去重、到期专属音、可选轻环境音）；可移除未使用的 Core 资源预载或真正用于空间化播放。

**问题 12｜页眉右上角季节胶囊是无点击行为的「假按钮」，与底部季节键重复且行为不一致**
- 证据：`DeskHeader` 右侧季节 Row 套了 `lampGlassSurface(RadiusPill)` + 季节图标 + 季节文字，但没有 `clickable`（`MainDeskScreen.kt:770-790`）；底部 Augment 胶囊的季节按钮才是功能入口（`MainDeskScreen.kt:968-979` → `controller.cycleSeason()`，循环 AUTO→春→夏→秋→冬，`LampLettersController.kt:309-313`）。
- 影响：玻璃胶囊 + 图标 + 文字是强按钮 affordance，评审/用户凝视或点击页眉胶囊无任何反应（且它在 Compose 树内、可被射线命中但无动作）；AUTO 模式下两处都显示按月份解析的当前季节（12 月显示「冬」，`LampTokens.kt:250-256`、`SeasonCalendar`），用户无法从页眉看出「自动」状态。
- 建议：页眉胶囊直接复用 `onCycleSeason`（加 `lampHitTarget` 与 contentDescription），或改为无玻璃底的纯静态季节标签（去掉按钮质感）；最好在 AUTO 时显示「自动·冬」。

**问题 13｜首启引导没有教「横向浏览信匣」，而这正是首屏最需要的操作**
- 证据：`OnboardingCard` 三行文案为注视 1 秒、捏合/扳机/按钮等价、写信台（`LampCopy.kt:228-231`；组合在 `MainDeskScreen.kt:1000-1050`）；引导卡有遮罩吞背景输入、只有「开始」可关、返回键也可完成引导（`LampLettersController.kt:418-421`），模态处理本身正确。
- 影响：新用户按引导学会「注视第一张卡」，但首屏第三封种子信在 peek 淡出带（问题 1），引导未告知滑动/圆点；引导结束后没有任何一次性的「更多信件」提示。
- 建议：引导增加第 4 行或把第 1 行改为「注视信封一秒启封；左右滑动信匣查看全部信件」；U1 的箭头/可点页点上线后，在引导中指明圆点可点。

**问题 14｜读者窗两个完全等价的「关闭」按钮重复占用工具条，小窗+大字号下正文区被挤压**
- 证据：左上「< 关闭」（`ReaderScreen.kt:258-263`）与底部工具条第二行第三格「< 关闭」（`ReaderScreen.kt:392-398`）同一 `onClose`；代码注释明确承认重复（`ReaderScreen.kt:382-384`：「the duplicate bottom Close is a glass secondary like the top-left one」）。底部共两行工具条：第一行 A−/A+/行距−/行距+（`:336-369`），第二行导出文本/导出图片/关闭（`:370-399`），每个按钮 `weight(1f)` 且 60dp 高。
- 影响：在读者窗最小 760×1000dp（`Main.kt:65-72`）+ 字号 34sp + 行距 2.2 + 未来信 banner（新 WIP `FutureBannerCard` 约 150dp 高，`ReaderScreen.kt:275-277、411-470`）同时出现时，标题/出处卡/工具条之外的正文滚动区高度显著变小（有 `verticalScroll` 兜底不会溢出，`ReaderScreen.kt:314-333`）；重复关闭占用约 1/3 工具条宽度与一行高度。
- 建议：底部第二行只保留「导出文本/导出图片」（或把关闭移出工具条），关闭统一由左上按钮 + 系统返回/B-Y 承担（返回链已完整，`ReaderScreen.kt:130-135`）。

### P3 · 真机待核、打磨与交付状态

**问题 15｜设置 Subwindow 与锁定面板的滚动/尺寸在真机未验证，JVM 截图不渲染 Subwindow 宿主**
- 证据：`SettingsPanel.kt:93-97` 滚动区 `Modifier.heightIn(max = 600.dp).verticalScroll(...)`，外层面板固定 `width(400.dp)`（`SettingsPanel.kt:61-72`，令牌 `SubwindowWidth=400`，`LampTokens.kt:147`）但高度 wrap 内容；设置主内容含语言、4 个开关、4 个滑杆组、季节两行 5 钮、关于/清除共 11 组，About 页还有 3 张出处卡（`SettingsPanel.kt:100-104、392-481`）。截图测试头注释明确 `Augment`/`Subwindow`/navigator/haptics locals 不渲染（`StoreScreenScreenshotTest.kt` 类注释）。
- 待核：PICO `Subwindow(placement=Right, focusable=true)`（`MainDeskScreen.kt:309-338`）的宿主高度、内部 `verticalScroll` 手势与系统面板拖拽/缩放是否冲突、手柄 ray 滚动是否可用；`followViewpoints` 镜像在 RTL 下的实际表现（代码已按 `LocalLayoutDirection` 传 `Front + Left/Right`，`MainDeskScreen.kt:107-110`）。

**问题 16｜SAF 导出在 PICO OS 6 空间环境中的系统文件选择器未走真机**
- 证据：TXT/PNG 导出经 `ActivityResultContracts.CreateDocument`（`ReaderScreen.kt:98-127`），写入在 `Dispatchers.IO` 且有成功/失败 Snackbar（`ReaderScreen.kt:562-610`）；SPEC §12.2 导出验收项未勾选（`docs/SPEC.md:267`）。Manifest 无存储权限、无 INTERNET（`AndroidManifest.xml` 全文；合并 manifest 仅见 `io.github.boulea7.lampletters.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`，无 `android.permission.INTERNET`，2026-12-04 核对 `app/build/intermediates/merged_manifest/`）。
- 待核：空间应用唤起 SAF 系统 Activity 时的窗口形态、手柄/键盘操作、返回后读者窗状态；PNG 导出（`LetterImageExporter` 用 assets 衬线字体绘 1600×2200）已有 2 个 Robolectric 测试但非真机渲染。

**问题 17｜spatial-lint strict 有 3 个 warning；两处模态 scrim 缺 Role，品牌小字低于字号地板**
- 证据：2026-12-04 实跑 `spatial-lint/cli.mjs --strict ~/Developer/Personal/lamp-letters-xr`：`FAIL 0 error(s), 3 warning(s)`——CE-002 `BrandMark.kt:170` 品牌印章内「灯」字 `fontSize = 10.sp`（规则建议 metadata ≥14sp；该字是 logo 矢量叠加的装饰字形，非正文，影响小）；CE-010 两处裸 `clickable Box` 无 `Role.Button`：首启引导 scrim（`MainDeskScreen.kt:1005-1014`）与确认对话框 scrim（`LampUi.kt:319-328`）。
- 说明：SPEC §12.1（`docs/SPEC.md:257`）门禁口径是「PASS 0 errors」，当前已满足；但工作区另有 `vibelab_check` 1 FAIL（问题 3）。建议把 scrim 补 `Role.Button` + 语义或改用 SDK 对话框，使 strict 输出全绿。

**问题 18｜包内残留未使用的冷白蓝旧令牌文件，与暖纸硬约束并存**
- 证据：`tokens/SpatialTokens.kt` 定义 Hello Space 脚手架体系（`GlassWindow=0xF8FFFFFF`、`AccentSurface=Color(0xFF2E5BFF)` 蓝、`TextPrimary=0xFF1F2430`，`SpatialTokens.kt:49-75`），全 `app/src/main/kotlin` grep 无任何 `SpatialTokens.` 引用或 import；实际界面全部使用 `LampTokens` 暖纸体系（`LampTokens.kt:24-27` 注释说明从 GlassTokens 移植重调）。
- 影响：不影响运行与截图；但同一 token 包内两套配色（冷蓝主色 vs 陶土主色）容易在后续维护或复制脚手架代码时误用，也让「全仓无蓝色主按钮」的审查结论依赖约定而非删除。建议删除 `SpatialTokens.kt` 或在文件头标注 `@Deprecated` 并移出源码集。

**问题 19｜台灯前层绘制压在卡片区域之上，灯杆穿过第三张 peek 卡；视觉主角与卡片可读性需真机目视**
- 证据：`DeskLampFront`（灯罩+光晕）在卡片之后、内容之上再绘一层，注释声明该 Canvas 无 pointer input、不挡点击（`MainDeskScreen.kt:207-218`）；`DeskScene.kt:373-381` 前层光晕半径随亮度/呼吸变化，`rememberLampBreath` 在 reduceMotion 时返回 1f 静止（`DeskScene.kt:101-113`）。截图裁剪可见深色灯杆与灰色关节圆穿过第 3 张渐隐卡区域（`/tmp/lamp-review-crops/desk-card3-rail.png`），黑色灯罩（暖近黑系）位于卡片行上方中部。
- 影响：点击命中不受影响（无指针输入）；但在 1120×680 默认窗下灯罩下缘接近右侧「台灯与季节」卡、灯杆分割第 2/3 卡间隙，peek 卡文字与灯杆/玻璃叠加后对比度下降（截图中「朱生豪」等已偏淡，部分是淡出遮罩 + Ink3 原色叠加）。建议真机在默认/最小窗、四季、亮度 0%/100% 各看一次，必要时把灯杆锚点右移到两卡间隙或降低前层 alpha。

**问题 20｜三个空间窗口的初始位置/排布无应用侧编排，「空间」主要体现为三个 2D 面板**
- 证据：`Main.kt:39-108` 三个 `WindowContainer` 只配置 id、`defaultSize`、`resizeType=Automatic`、`Form.Planar`、`WorldScale.Dynamic`、`enableMaterialBackground` 与最小约束，无初始位置/锚点参数；团队 6.3.4 API 笔记的 DSL 章节也只记录尺寸/表单/缩放（`SPATIAL_API_NOTES.md:314-315、330-352`）。打开读者窗（启封时）与写信台窗（胶囊）的落点由 PICO 系统决定；SPEC §5 只要求「打开后主页不关闭、仍可见可交互」与「三个 OS 容器各自独立可移动/缩放」（`docs/SPEC.md:93`、验收 `:264`）。
- 影响：三窗同开时可能重叠遮挡（尤其读者竖窗 880×1180 很高），评审需要手动摆窗；应用没有利用空间锚点做「书桌—信纸—写信台」的舞台编排，这是与 SPEC §3 差异化支点「三窗口叙事分工」相比最保守的一环（SPEC §11 已明确 v1 不做 Stage/Full Space，属范围选择）。
- 建议：见升级点 U5 的布局验收与低成本编排（记录/引导摆位、必要时用 SDK 可用的窗口位置 API【待核】）。

## 二、5 个低成本空间升级点（按性价比排序）

### U1｜给信匣装「空间导航」：可点页点 + 两侧箭头 + 翻页提示（约 0.5–1 人日，最高优先）
- 做法：① `ShelfPageDots` 的每个圆点包一层 `lampHitTarget()` + `clickable { scope.launch { listState.animateScrollToItem(index) } }`，当前页点已有 active 态（`MainDeskScreen.kt:699-737`）；② 信匣视口左右缘各放一个 60dp 命中的玻璃箭头按钮（`PicoIcons.Outlined.ArrowLeft` 已在用；右箭头用 `ArrowRight`，若 6.3.4 无该图标则用 `ArrowLeft` 旋转 180°），按 `listState.canScrollBackward/canScrollForward` 启用/禁用（状态已在 `:562-563` 计算）；③ 底部提示 pill 文案补「左右滑动或点圆点查看全部信件」（`LampCopy.kt` 中英各一条，过 `LampCopyParityTest`）；④ 可选增强：`LazyRow` 加 `rememberSnapFlingBehavior` 做卡片对齐分页，并把卡宽公式微调为「一屏 3 张完整卡 + 间隙」（当前公式 `MainDeskScreen.kt:552-557` 恒定 2+peek）。
- 改动文件：`ui/desk/MainDeskScreen.kt`、`i18n/LampCopy.kt`、截图测试夹具/期望图。
- 收益：问题 1/13 直接闭环——第三封种子信与全部用户信在默认布局下有明确可达路径，且页点/箭头同时服务凝视、手柄射线、键盘 Tab 三条通道；不依赖真机拖拽滚动是否生效。

### U2｜读者窗加「上一封 / 下一封」连续阅读（约 0.5 人日）
- 做法：在读者窗顶部工具行或底部工具条加两个 60dp 按钮（ArrowLeft/ArrowRight），按 `controller.deskPresentations()` 的顺序取当前 `readingLetterId` 的前后 id，调用同一个 `controller.openLetter(id)`（锁定信不应出现在已读序列；可只在 `canOpen` 列表中切换）；`ReaderContent` 已有 `LaunchedEffect(letter.id)` 滚动复位（`ReaderScreen.kt:230-234`）与按 letterId 记忆的滚动位置（`:227、188`），切换即自动恢复各自滚动。
- 改动文件：`ui/reader/ReaderScreen.kt`、`i18n/LampCopy.kt`、新增/更新截图测试。
- 收益：评审「夜读三封经典」不必回主窗、不必操作信匣滚动，在竖幅阅读窗内连续完成傅雷→朱生豪→林觉民；与 U1 互补，也让键盘用户有纯键盘的信件切换路径。

### U3｜日期选择升级为 SDK DatePicker，并补齐焦点环与语义命名（约 1 人日）
- 做法：① 把 `DatePickerRow` 中间的日期 Text 改为 `LampGlassButton`（显示日期 + 日历图标），点击弹出 PICO 设计库 `DatePicker`/对话框（6.3.4 已验证存在，`SPATIAL_API_NOTES.md:710`），选中后走现有 `onDateChange`；保留前一天/后一天/一年后与「最早可选明天」禁用（`WritingScreen.kt:424-458`）；② 给 `LampPrimaryButton/LampGlassButton` 增加 `contentDescription` 参数并写入 semantics，`EnvelopeCard` 启封按钮传入 `cardOpenCd(title)`（修问题 7）；③ 给信封卡根加 3dp 陶土焦点边框（`onFocusChanged` + `border`，修问题 5，兑现 SPEC §9.2）；④ `LampConfirmDialog` 加 `FocusGroup` 或对背景控件统一 modal 门控（修问题 8）；⑤ 锁定面板删除按钮文案缩短为「删除」并单行（修问题 9）。
- 改动文件：`ui/writing/WritingScreen.kt`、`ui/common/LampUi.kt`、`ui/desk/EnvelopeCard.kt`、`ui/settings/SettingsPanel.kt`、`i18n/LampCopy.kt`。
- 收益：未来信日期可任意选定（消除 100 次点击），键盘/无障碍兜底从「能点」提升到「能感知焦点与对象」，全部是现有令牌与 SDK 组件内的改动，无新依赖。

### U4｜反馈分层与空间音频氛围补强（约 0.5–1 人日）
- 做法：① 启封只保留自定义铃 + 触觉，系统 `StateSuccess` 改用于普通保存（或两者错开 ~120ms，避免双音叠加，修问题 11）；② 到期提示换用专属轻柔音（可把 `seal_open.wav` 用现有工具降速/截短派生一个 `due_chime.wav`，CC0 来源在 `ASSET_CREDITS.md` 已登记，派生保持 CC0 并补登记）；③ 触觉 `pulse` 增加活动手参数（问题 10）；④ 可选氛围层（超出 SPEC v1 裁剪，建议赛后小版本）：加一段 ≤30s 可循环的 CC0 夜/房间环境音（16-bit mono WAV，同现有资产管线），用 `MediaPlayer.isLooping` + 音量 0.05–0.10，复用 `audioEnabled` 开关并在设置里加独立音量滑杆，`onDispose`/窗口关闭释放；⑤ 删除或真正启用 `SpatialAudioCuePlayer` 中未使用的 Core `AudioResource` 预载。
- 收益：启封仪式的声音记忆点更纯、到期叙事有专属反馈、左手路径触觉不丢；可选环境层直接补齐「安静台灯夜读」的氛围短板，且全部防御式实现、不引入网络与权限。

### U5｜注视进度的空间化表达 + 真机输入矩阵验收包（设计改动约 0.5 人日 + 真机时间）
- 做法：① 把当前只在蜡封处、外径约 44dp 的进度环（`EnvelopeCard.kt:449-469`）增强为「蜡封环 + 卡片底部 3–4dp 陶土进度条」双表达，进度直接读同一个 `DwellTracker.progress`（状态已在 `EnvelopeCard.kt:96、130`），hover 时卡片 `translationZ`/阴影随进度轻微抬升；进度环视觉热区放大到 ≥60dp 直径但保持纯指示；② 按 `docs/SOAK_CHECKLIST.md` 的协议在 PICO Space Pro 上执行一张输入矩阵：gaze 停留（验证 `collectIsHoveredAsState` 是否驱动，问题 2）、裸手捏合、右手柄、左手柄、仅键盘 Tab/Enter/Esc、LazyRow 拖拽与 U1 箭头/页点、三窗同开移动缩放、SAF 导出、Subwindow 滚动、减少透明度/降低动态；③ 若 gaze hover 状态不通，把 dwell 驱动切到 `spatialHoverEffect` 富重载回调或 SDK 按钮交互态（`SPATIAL_API_NOTES.md:841`）；④ 提交前提交工作区 WIP、更新测试数、压缩 `vibelab.yaml` notes 至 ≤1000 字符、重跑 lint/checker/测试并锁定 SHA，用真机 2560×1440 截图替换 `store/detail-*.jpg`（流程见 `store/README.md:105-107`）。
- 收益：核心仪式的可感知性与可取消性更强；把当前全部「代码+JVM 证据」的交互结论升级为真机证据，直接消除参赛前最大的不确定性（SPEC §12.2/§12.4 门禁）。

## 三、评审中核实的优点与门禁事实（供修复优先级参考）

- **输入等价架构扎实**：注视满程、卡片点击、显式按钮、键盘 Enter 全部汇聚到 `LampLettersController.openLetter()` 单一闸门（`state/LampLettersController.kt:508-533`）；重复提交有 `OpenCoalescer`（工作区新修）、`SubmissionGuard` 内容时间窗去重、单线程串行写队列三重防护（`LampLettersController.kt:185-190、471-476、599-620`）。
- **返回层级完整**：Activity `OnBackInvokedCallback` 按「主窗确认框 → 写信封存确认 → About 二级 → Subwindow → 引导」逐层处理，根层才 `finish()`（`platform/LaunchActivity.kt:22-34`、`LampLettersController.kt:401-423`）；读者/写信窗另有 Compose `BackHandler` 先关本窗（`ReaderScreen.kt:130-135`、`WritingScreen.kt:70-76`）。
- **目标尺寸代码级合规且经像素实测**：`LampPrimaryButton/LampGlassButton/LampSlider` 与胶囊音效 `IconButton` 统一挂 `Modifier.lampHitTarget()`（`tokens/LampTokens.kt:267-268`、`ui/common/LampUi.kt:126、182、231`、`MainDeskScreen.kt:982`）；对截图陶土主色连通带实测，写信分段/提交、读者导出图片、书桌启封、胶囊写信按钮的渲染高度均为 120px@2x = 精确 60dp（`store/screens/real-writing-future-zh.png`、`real-reader-zh.png`、`real-desk-default-zh.png`）。
- **视觉与排版完成度高**：暖纸令牌与 SPEC §4.1 色值一致（`LampTokens.kt:44-111` 对应 `docs/SPEC.md:51-53`）；四季色板逐值落地（`LampTokens.kt:209-248` 对应 SPEC 表）；Noto Serif SC 24MB 随包、OFL 文本在 `app/src/main/assets/fonts/NotoSerifSC-OFL.txt`；正文 22sp 默认、18–34 可调、行距 1.5–2.2、边界禁用按钮（`ReaderScreen.kt:341-368`、`core/rules/ReadingTypography`）；长文在 bounded `verticalScroll` 内（`ReaderScreen.kt:314-333`）。
- **无障碍开关贯穿**：减少透明度把所有 `lampGlassSurface(opaque=true)` 切不透明暖纸（如 `MainDeskScreen.kt:803`、`ReaderScreen.kt:246`、`SettingsPanel.kt:67`），降低动态关闭灯呼吸与卡片缩放（`DeskScene.kt:101-113`、`EnvelopeCard.kt:109-113`），音效/触觉开关在 `LampFeedback` 每个事件门控（`LampFeedback.kt:97-98`），`supportsRtl="true"`（`AndroidManifest.xml:21`），中英文案有 `LampCopyParityTest`。
- **离线/隐私可核实**：Manifest 无 `INTERNET` 等权限（`AndroidManifest.xml` 全文；合并 manifest 仅 DYNAMIC_RECEIVER 权限）；数据全部在 `filesDir/lampletters/`，原子 tmp+rename 与损坏隔离（`README.md:127-136`、`LampLettersController.kt:232-268`）；release 未签名 APK 39.23 MiB（`vibelab_check` 实测，<100MiB），仅 arm64-v8a，zipalign/16KB 对齐 PASS。
- **测试与静态门禁**：`app/build/test-results` 聚合 28 个测试类 141 tests / 0 failures / 0 errors（2026-12-04 13:19 产物，含工作区新增 10 个截图测试）；`spatial-lint --strict` 0 error / 3 warning（问题 17）；`vibelab_check` 21 PASS / 1 FAIL（notes 超长，问题 3）；45 模拟分钟固定种子浸泡与真机 30 分钟协议齐备（`docs/SOAK_CHECKLIST.md`）。
- **商店物料为真实界面渲染**：`store/screens/` 10 张 PNG 是 Roborazzi/Robolectric 渲染的真实 Compose 树（非设计稿），`store/detail-1..3.jpg` 与海报由 `tools/make_poster.py` 合成（`README.md:19`、`store/README.md`）；评审目视确认书桌/读者/写信/锁定面板四屏布局与代码一致，新未来信 banner（`real-reader-future-zh.png`）排版完整。

## 四、提交前必须在真机闭环的「待核」清单（本评审无法从本机文件证实）

1. 注视信封约 1 秒：`collectIsHoveredAsState()` 在 PICO Space Pro gaze 下是否驱动进度环与自动启封；视线移开 200ms 衰减是否符合预期（问题 2）。
2. 裸手捏合、右手柄 trigger、左手柄 trigger 三条激活路径；触觉是否随活动手正确路由（问题 10）。
3. 信匣 LazyRow 的拖拽/惯性滚动在空间输入下是否可用；U1 箭头/页点与键盘 Tab 翻页是否生效；三封种子信全部可达（问题 1）。
4. 仅键盘走通主闭环：Tab 顺序（含卡片根/CTA 双停点）、Enter/Space、焦点环可见性、Esc/Back 层级、TextField 物理键盘与 IME、Slider/Switch/DatePicker 键盘操作（问题 5-8）。
5. 三窗口同开：默认落点是否重叠、各自移动/缩放与最小尺寸不溢出、状态实时同步；Subwindow 滚动与 RTL 镜像（问题 15、20）。
6. SAF 导出 TXT/PNG 在头显上的系统选择器流程与 Snackbar；飞行模式全流程（问题 16）。
7. 减少透明度/降低动态/音效/触觉开关在真机的实际表现；锁定面板删除按钮在中文默认与 English、系统大字号下不折行/裁切（问题 9）。
8. 30 分钟浸泡（`docs/SOAK_CHECKLIST.md` B 部分）与窗口反复开关后的音频/字体/协程资源释放。

> 本报告仅基于本机仓库文件、截图与本机门禁输出；所有标【待核】项需在 PICO Space Pro 上由创作者按 `docs/SOAK_CHECKLIST.md` 协议验证。报告不含任何个人信息、凭据或第三方影视/游戏 IP 素材；引用的书信作者为历史公众人物、文本为应用内已登记公有领域短片段。
