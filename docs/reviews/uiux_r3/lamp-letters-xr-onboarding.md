# 灯下回信 · 首次使用与文案评审（uiux_r3）

> 评审日期：2026-12-04　类型：只读 UI/UX 与文案评审
> 评审对象：`/Users/ln/Developer/Personal/lamp-letters-xr`（Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose，v0.1.0；评审时工作区有未提交的 OpenCoalescer 改动，结论以磁盘当前文件为准）
> 输出文件：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/reviews/uiux_r3/lamp-letters-xr-onboarding.md`

## 0. 评审范围与证据来源

任务指定评审「灯下回信」的首次使用与文案：第一封信怎么写/怎么读、首启引导、空状态、设置页、文案温度与按钮歧义。本次只读评审阅读了 `README.md`、`docs/SPEC.md`、`PRIVACY.md`、`vibelab.yaml`、`tools/make_poster.py` 的物料文案，以及 i18n 与全部相关 UI 源码（`i18n/LampCopy.kt` 513 行、`ui/desk/MainDeskScreen.kt`、`ui/desk/EnvelopeCard.kt`、`ui/writing/WritingScreen.kt`、`ui/settings/SettingsPanel.kt`、`ui/reader/ReaderScreen.kt`、`ui/common/LampUi.kt`、`core/time/Countdown.kt`、`tokens/LampTokens.kt`、`core/model/Settings.kt`、`core/rules/SettingsRules.kt`、`state/LampLettersController.kt`、截图测试 `StoreScreenScreenshotTest.kt` / `StoreScreenFixtures.kt`），并查看了 `store/screens/` 下 10 张 Roborazzi 渲染图与 `store/detail-1..3.jpg`。未运行应用、未使用 adb、未修改被评仓库任何文件。

证据约定：行号对应当前磁盘文件；路径均相对于 `/Users/ln/Developer/Personal/lamp-letters-xr/`。截图是 Roborazzi/Robolectric 在 JVM 渲染的真实 Compose 界面加测试夹具数据（`app/src/test/kotlin/io/github/boulea7/lampletters/screenshot/StoreScreenFixtures.kt`），不是真机截图；其中 `store/screens/real-locked-preview-zh.png`、`real-reader-future-zh.png`、`real-reader-future-en.png` 的文件时间为 2026-12-04 13:19（评审期间截图管线产物），与 `StoreScreenScreenshotTest.kt:122-153` 的用例对应。

## 1. 总体评分：7.5 / 10

**一句话结论**：这是完成度与文案水准都明显高于一般参赛作品的应用——暖纸/陶土视觉、有温度的核心短句、中英双份全量文案与 parity 测试、严谨的出处与危险操作确认都成立；但「首次使用」的门面恰是最弱一环：首启引导是一张三段式「操作说明书」长文卡，只讲手势、不讲灯下已有三封信的情感钩子；默认中文硬编码，引导期间语言切换被模态闸门拦死；日期只能逐日点选、空正文在首次打开时就报红、锁定面板删除标签换行、右上角季节芯片是无响应的「假按钮」、真实用户面板里放着路演用的「预览到期效果」。这些问题大多在第一次使用的前 5 分钟内可感知。修掉第 3 节中标「高」的 5 项（问题 1/2/3/5/6）后，首用体验可到 8.5 分以上。

| 维度 | 评分 | 主要依据 |
| --- | --- | --- |
| 首启引导 | 6.0/10 | 单卡三段长句、无分步/图标、无内容钩子、语言锁定、不可回放（`LampCopy.kt:228-232`；`MainDeskScreen.kt:1000-1050`） |
| 第一封信（首帧→阅读） | 8.5/10 | 首屏第一张完整卡即经典书信配大「启封」；阅读窗衬线排版、出处卡、未来信仪式横幅完整（`real-desk-default-zh.png`、`real-reader-zh.png`、`real-reader-future-zh.png`） |
| 空状态/异常态 | 6.5/10 | 唯一空态是故障提示且无行动按钮；Reader 缺信页误用书桌空态标题（`MainDeskScreen.kt:1063-1091`；`ReaderScreen.kt:548-553`） |
| 设置页/锁定面板 | 7.5/10 | 分组清晰、即时生效、关于页扎实；但删除按钮换行、demo 入口外露、无引导回放（`SettingsPanel.kt` 全文；`real-locked-preview-zh.png`） |
| 文案温度与中英质量 | 8.0/10 | 核心短句有温度、双语 parity 有测试；少数英文生硬、术语直译、中英混排（见问题 13） |
| 按钮歧义与布局适配 | 7.0/10 | 主 CTA 体系清晰、热区口径 ≥60dp；但季节假芯片、页点不可点、长标签换行、嵌套语义重复（问题 7/8/17） |

## 2. 已经做得好的地方（建议保留）

1. **核心文案有声音、有温度，与产品隐喻一致**：书桌副标题「暖灯已亮，信封在等你」（`app/src/main/kotlin/io/github/boulea7/lampletters/i18n/LampCopy.kt:193`，下文简称 LC；LC:192 为 `deskTitle`「书桌」）；正文占位「写下此刻想说的话……」（LC:282）；保存 toast「已存入信匣」（LC:244）；未来信横幅「来自 N 天前的你」（LC:310，渲染见 `store/screens/real-reader-future-zh.png`）。
2. **中英双份文案完整且有自动化护栏**：`LampCopy` 的 zh/en 两个实例覆盖全部界面文案（LC:187-507），`app/src/test/kotlin/io/github/boulea7/lampletters/i18n/LampCopyParityTest.kt` 守护关键 key 双语存在与可见文本；三封种子信带 `titleEn/authorEn/recipientEn` 与 source 英文字段（`app/src/main/assets/letters/seed_letters.json`），英文书桌截图中「Fu Lei · To Fu Cong」「Loneliness of the Pure Heart」自然（`store/screens/real-desk-en.png`）。
3. **危险与不可逆操作的文案边界清楚**：清除全部信件的确认正文列明删除范围、草稿、内置三封保留与「此操作不可撤销」（LC:331-332）；删除未到期信带标题与后果（LC:333-334）；封存确认说明到期前不可提前阅读（LC:295-298），并配二次确认与提交去重（`WritingScreen.kt:359-390`）。
4. **异常文案诚实、可追溯**：JSON 损坏提示具体文件名、已复制为 corrupt 备份、以安全空状态启动且内置书信不受影响（LC:240-242；`MainDeskScreen.kt:289-296`）；写失败有横幅（LC:243）。
5. **版权/出处文案扎实**：每封种子信含版本、编选本、保护期推算与中英对照（`seed_letters.json` 的 `source.pdBasis/pdBasisEn`；`docs/LETTER_SOURCES.md`），阅读窗有可展开的「查看公有领域依据」卡（`real-reader-zh.png`）。
6. **无障碍与可读性有系统令牌支撑**：可点区域统一走 `lampHitTarget()`（`LampUi.kt:126` 等）、字号 18–34sp、行距 1.5–2.2、主按钮陶土色配奶白文字对比度约 5.2:1（`LampUi.kt:107-113` 注释）、减少透明度时全部玻璃面切不透明暖纸（`SettingsPanel.kt:145-150`）。
7. **商店物料文案与应用内口径一致**：海报副标题（`tools/make_poster.py:328-331`）与 9 个特性 chip（`tools/make_poster.py:316-326`）、三张详情图的中英标题与卖点（`make_poster.py:570-598`；`store/detail-1..3.jpg`）均能在功能中找到对应，未宣传不存在的能力。

## 3. 问题清单（18 条，按对首次使用的影响排序）

严重度：**高**＝首用路径上可感知的摩擦或误导；**中**＝特定场景/语言下的缺陷；**低**＝打磨项。

### 1.【高】首启引导是「操作说明书」，没有情感钩子，也没指引读第一封信

- 证据：引导卡只有标题「欢迎来到灯下回信」加三段长句，内容依次是注视机制、捏合/扳机/按钮、写信台两种模式（LC:228-232）；卡片实现为 620dp 宽玻璃卡内一个标题加三个 `OnboardingLine` 加一个通栏按钮，无图标、无分步、无插画（`MainDeskScreen.kt:1000-1047`）。而产品最核心的内容资产——内置三封公有领域书信——在引导里只字未提。首装后书桌上第一张完整卡片就是傅雷《赤子孤独》配陶土大按钮「启封」（`seed_letters.json` 第一封；`LampLettersController.kt:248` 种子在前；`store/screens/real-desk-default-zh.png`）。
- 影响：新用户记住的是一串手势规则，而不是「这里有灯、有信、可以慢下来读」；引导结束后注意力缺少落点，三封经典信的价值没有被预告。
- 建议：按第 4 节重写引导文案，第一段先给「三封旧信已在灯下等你」的内容钩子，再讲启封手势；主按钮改为动作化的「开始读信」，并让它在关闭引导后直接启封第一张种子信（`MainDeskScreen.kt:273-276` 的 `onStart` 里在 `completeOnboarding()` 后调用现有 `openLetter(controller.deskPresentations().first().letter)` 即可）；若不接自动启封，按钮用「进入书桌」。

### 2.【高】默认语言硬编码中文，引导期间语言切换被模态闸门拦死

- 证据：`AppSettings.locale` 默认 `LocaleTag.ZH_CN`（`core/model/Settings.kt:34`），全仓没有 `Locale.getDefault()`/系统语言探测（grep `Locale.getDefault|systemLocale` 无命中）。引导可见时 `mainModalOpen()` 为真，底部胶囊的语言按钮回调直接 return 且无反馈（`MainDeskScreen.kt:131,246-251`）；引导卡遮罩还消费全部触摸（`MainDeskScreen.kt:1005-1014`）。胶囊上的语言按钮在中文界面显示「English」（LC:199），但非中文用户在引导卡上点它没有任何反应。
- 影响：英文用户（应用明确支持 English 并在商店物料展示 `real-desk-en.png`）首次启动先面对一张中文模态卡，且无法在卡上切语言，只能先点「开始」或按返回把引导标记已读（`LampLettersController.kt:418-420`），再去切 English。
- 建议：引导卡内放「中文 / English」两个语言小按钮（复用 `controller.setLocale`，文案随切换即时重组）；或首次启动按系统语言给默认值（`SettingsRules` 加载时在未显式选择过的情况下探测 `Locale.getDefault()`）。

### 3.【高】引导卡信息密度过高且无视觉分步，缺少截图/测试护栏

- 证据：三段中文实测为 28/31/30 个字符（汉字 25/27/27，对应 LC:229-231），正文 17sp（`LampTokens.kt:154`）；引导卡宽 620dp、窗口内边距 24dp，内容宽约 572dp（`MainDeskScreen.kt:1022`、`LampTokens.kt:145`），默认字号下三段中文各约 1 行（最长段 31 个全角字符、接近行宽），系统大字号下会折行；英文三段为 123/107/100 字符（LC:390-392），同宽内每段折 2–3 行，整卡文字密度仍高。截图测试 10 个用例覆盖书桌 5 档、阅读 3 张、写信、锁定面板（`StoreScreenScreenshotTest.kt:65-153`），**没有 OnboardingCard、SettingsPanel、确认对话框、空状态的渲染用例**；测试目录中 onboarding 仅出现在持久化/默认值/浸泡测试。
- 影响：XR 中首次凝视一张密集文字卡的阅读负担大；后续改引导布局或文案没有视觉回归，换行/溢出不会被发现。
- 建议：改为 3 步分页或「图标＋一句短话」的三步同卡（文案见第 4 节 B 案），每步正文控制在 24 个中文字以内；补 `real-onboarding-zh/en.png` Roborazzi 用例并加入 `store/screens/`。

### 4.【中】引导只在首次出现一次，设置里没有「重新查看引导」入口

- 证据：`onboardingDone` 持久化后 `onboardingVisible=false`（`LampLettersController.kt:224,315-316`；`core/model/Settings.kt:44`）；`SettingsPanel.kt` 全文无 onboarding/引导相关入口（grep 仅命中 LC 与 MainDeskScreen）。
- 影响：用户当时没学会凝视启封或滑动信匣，之后没有任何地方重看说明，只能清除应用数据。
- 建议：设置页「关于与出处」上方或关于页内加一行「重新查看使用引导」，点击置 `onboardingVisible=true`（不改动 `onboardingDone`）。

### 5.【高】未来信日期只能「前一天/后一天/一年后」点选，与 SPEC 的 DatePicker 不符，选远期日期极繁琐

- 证据：日期行只有三个步进按钮加一个 ISO 日期文本（`WritingScreen.kt:424-458`），没有日历选择器或日期输入；SPEC §6.5.3 明确写「额外显示 `DatePicker` 选启封日期（粒度为日，最小明天，默认今天 +365 天）」（`docs/SPEC.md:126`），默认常量确为 365 天（`core/rules/LetterRules.kt:19-24` `RhythmConstants.DEFAULT_FUTURE_DAYS`）。商店详情图卖点写「未来信选择启封日期（最早明天）」（`tools/make_poster.py:593`；`store/detail-3.jpg`）。
- 影响：想选「三个月后」需点「后一天」约 90 次，在 XR 凝视/捏合交互下是明显的操作负担；「一年后」按钮是相对当前选中日期再加一年，用户容易误算。
- 建议：接入系统/SDK 日期选择器或提供年-月-日滚轮/文本输入，三个步进按钮保留为微调；至少把「后一天」改为长按连续步进或增加「一周后/一月后」快捷档。

### 6.【高】正文为空时，红色「请先写下正文」在首次打开写信台就立即出现

- 证据：校验结果每次重组实时计算（`WritingScreen.kt:115-119`），正文下方只要 `validation.issues` 含 `BlankBody` 就渲染红色 `bodyRequired`（`WritingScreen.kt:277-284`），没有「已尝试提交」或「字段失焦」门槛；而主按钮在无效时置灰（`WritingScreen.kt:340,347`，`LampPrimaryButton` 的 disabled 样式由 PICO Button 提供）。
- 影响：新用户第一次点开写信台、一个字还没写，就看到红色报错，把「可留空标题/收件人、正文必填」的引导变成了指责式提示；README 称「正文为空时主按钮置灰并显示原因」（当前 `README.md:30`；评审初读的旧版 bc99746 中为 `README.md:28`），但「显示原因」的时机过早。
- 建议：红色原因仅在点击提交（或正文框失焦且为空）后显示；初始空态只保留温和的 placeholder「写下此刻想说的话……」与「草稿会自动保存在本机」。

### 7.【中】锁定面板「删除这封未到期信」按钮文字换行挤压，英文预计更严重

- 证据：`LockedLetterPanel` 底部「关闭」与「删除这封未到期信」放在 `Row` 中各 `weight(1f)`（`SettingsPanel.kt:586-608`）；Subwindow 宽 400dp、面板内边距 24dp（`LampTokens.kt:145-147`），扣除间距后每个按钮内容宽约 168dp；删除按钮还带垃圾桶图标，标签 9 个中文字加图标在 17sp 下放不下。渲染图 `store/screens/real-locked-preview-zh.png` 中红底按钮文字折成「删除这封未 / 到期信」两行，与「关闭」按钮高度不齐。英文标签 `Delete this sealed letter`（LC:464）更长，且仓库没有英文锁定面板截图，换行情况待渲染/真机核。
- 影响：破坏性操作按钮排版局促、断词位置难看，降低确认意愿与专业感；系统字体放大时可能进一步溢出。
- 建议：缩短标签为「删除这封信」/「Delete letter」（删除前已有带标题的二次确认对话框，渲染于 `MainDeskScreen.kt:362-379`、文案见 LC:333-334）；或把删除改为通栏整行按钮、「关闭」单独一行；按钮文本加 `maxLines=1`。

### 8.【中】书桌右上角季节胶囊是无响应的「假按钮」，页点也不可点

- 证据：`DeskHeader` 右侧的季节玻璃胶囊（季节图标＋「冬/Winter」）只有 `lampGlassSurface` 与 `Row`，没有 `clickable`（`MainDeskScreen.kt:770-790`），视觉上与可点按钮无异；真正循环切换季节的是底部胶囊里同标签的按钮（`MainDeskScreen.kt:968-979`，回调 `onCycleSeason` 接线于 `252-257`）。信匣页点 `ShelfPageDots` 同样只是指示 `Box`，无点击（`MainDeskScreen.kt:699-737`）。
- 影响：用户（尤其用手柄 ray 点按的用户）很可能去点右上角季节芯片，结果无反应，会以为应用卡死；两处季节显示职责重复。
- 建议：右上角芯片改为纯状态展示（去掉按钮式玻璃填充或加 `contentDescription="当前季节：冬"`），或直接让它也调用 `cycleSeason()`；页点可加点击翻页或至少加语义说明「第 1/4 封，左右滑动查看」。

### 9.【低】书桌右侧卡片标题「台灯与季节」，卡内却只有灯光控件

- 证据：`LampControlCard` 标题用 `copy.lampCardTitle = "台灯与季节" / "Lamp & season"`（LC:195；`MainDeskScreen.kt:815-821`），卡内只有亮度、色温两个滑块与端点标签（`MainDeskScreen.kt:822-856`），没有任何季节控件；季节切换在底部胶囊与设置页季节网格（`SettingsPanel.kt:224-226,345-389`）。
- 影响：标题承诺的「季节」在卡内找不到，信息架构上有轻微误导；截图 `real-desk-default-zh.png` 中该卡是右栏视觉主体，标题问题显眼。
- 建议：标题改为「台灯灯光 / Lamp light」；或在卡底加一行季节快捷选择（与设置页同源）。

### 10.【中】路演用的「预览到期效果」入口放在真实用户的锁定面板主位

- 证据：`LockedLetterPanel` 中全宽陶土主按钮「预览到期效果」带时钟图标（`SettingsPanel.kt:574-585`；LC:305），控制器注释明确它是「Roadshow/demo-only」「SPEC §12.2 debug entry」，只在内存模拟到期、不持久化（`LampLettersController.kt:154-159`）；点击后 toast 才说明「已模拟到期……重启应用后恢复锁定」（LC:306）。英文标签 `Preview due`（LC:466）语义不完整，英文 toast 为 `Due simulated: ...`（LC:467）。
- 影响：真实用户给自己写的未来信到期前，在锁定面板看到一个醒目的主按钮，容易误以为可以提前解锁或以为应用是演示版；「预览」与「删除」并列也干扰真正的管理动作。
- 建议：正式版从用户面板移除该入口，改放到「关于」页连续点击版本号或调试开关后出现；若比赛路演需要保留，文案改为「预览到期后的阅读效果（仅本次有效，不会真的解锁）」/「Preview the unlocked view (temporary)」，并把限制说明放在按钮旁而非仅靠 toast。

### 11.【中】第三封经典信在首屏仅边缘渐隐，且没有任何「滑动查看更多」教学

- 证据：信匣采用自适应 LazyRow，每屏保证两张完整卡加约 64dp 窥视，窥视卡经 alpha 渐变遮罩溶解（`MainDeskScreen.kt:506-557,595-650`）；首装列表为三封种子信按 JSON 顺序（`LampLettersController.kt:248` + `DeskOrdering.order` 封存优先，`LampLettersController.kt:486-495`），第三封林觉民《与妻书》（`seed_letters.json` id `seed-linjuemin-yqishu-1911`）在首屏只剩渐隐边缘，其「启封」按钮不可见；页点仅指示（问题 8）；底部提示 pill 只有 `dwellHint`「注视片刻启封 · 捏合立即打开」（LC:216；`MainDeskScreen.kt:669-692`），全文无滑动提示，首启引导也未提。
- 影响：三封内置书信是核心内容卖点，第三封可能长期不被发现；XR 中横向滚动 LazyRow 的手势（拖拽/摇杆）对新用户不可见、不可教。
- 建议：在 `dwellHint` 或页点旁补「左右滑动信匣，查看更多信」/「Swipe the shelf for more letters」；引导第 3 步或新增半句提及；评估首屏卡片宽度公式让 3 张卡的标题至少可见。

### 12.【中】唯一的空状态是「故障提示」且无行动按钮；阅读窗缺信页误用书桌空态标题

- 证据：`EmptyDeskCard` 只有标题 `emptyDeskTitle`「书桌上暂时没有信」与正文 `emptyDeskBody`「三封经典书信随应用内置；若此状态持续，请关闭后重新打开应用。」，固定 300dp 高、居中，无按钮、无插画（`MainDeskScreen.kt:1063-1091`；LC:234-235）；它只在 `ready && presentations.isEmpty()` 时出现（`MainDeskScreen.kt:450-459`），而清除用户信件后三封种子保留（LC:332），所以正常使用几乎不会进入，实际是种子加载失败等降级态。另一方面，阅读窗找不到信件时的 `MissingLetter` 直接复用 `copy.emptyDeskTitle`（`ReaderScreen.kt:548-553`），在信纸窗里显示「书桌上暂时没有信」，语境错误且没有说明。
- 影响：降级空态把「请重启应用」这种支持话术放在界面里却不给任何可点动作；缺信页文案让用户困惑（这封信去哪了）。
- 建议：空态增加主行动按钮「写第一封信」（复用 `openWritingDesk`）与「重新加载」；为阅读缺信新增独立 key（如 `readerMissingTitle`「找不到这封信」/ `readerMissingBody`「它可能已被清除，请回到书桌查看」），`MissingLetter` 使用新文案。

### 13.【低】中英文案的若干生硬、术语与一致性问题（建议批量润色）

- 证据与建议（均在 LC，行号可查）：
  1. 中文异常文案混用英文词：`errorLoadBody`「已隔离为 corrupt 备份」（LC:237）、`corruptDataNotice`「已复制为 corrupt 备份」（LC:241）→ 统一改「损坏备份」。
  2. 英文空态 `emptyDeskBody`「If this stays, reopen the app.」（LC:396）是中式英语 →「If this keeps happening, restart the app.」。
  3. 封存确认英文尾句「no path can read the body early」（LC:458）直译「任何路径」→「the letter cannot be opened before that date」；中文「任何路径都无法提前阅读正文」（LC:297）偏技术防御，可柔化为「在那一天到来之前，谁也打不开这封信」。
  4. 公有领域按钮英文「Show public-domain basis」/「Hide basis」（LC:415-416）与关于页标题「...public-domain basis」（LC:505）中 basis 生硬 →「Why it is public domain」/「Hide notes」、「The three bundled letters and their public-domain notes」。
  5. 到期状态英文两种说法：徽章 `cardDueBadge`「Unlock day arrived」（英文 LC:379、中文「已到启封日」LC:218）与倒计时 `formatEn`「Unlock day has arrived」（`core/time/Countdown.kt`）→ 统一为「Due today」/「Unlocked today」。
  6. 触觉开关「触觉反馈（仅提交时）」/「Haptics (on commit only)」（LC:325,486）中「提交/commit」是开发术语 →「保存或封存时轻震」/「Haptic feedback on save & seal」。
  7. 清除成功 toast 英文「All my letters were cleared」（LC:411）被动且主语奇怪 →「All your letters were deleted」；中文「已清除全部我的信件」（LC:250）可保留或改「全部信件已清除」。
  8. 品牌 tagline `brandTagline` 在 LC:190/351 定义但全仓 UI 无引用（grep 仅命中 LampCopy.kt 自身），英文实例仍以中文「灯下回信 ·」开头；这句「一盏灯下，写给时间的信」是全仓最好的品牌句却没有出现在任何界面，建议放到引导卡副标题或关于页。

### 14.【低】同一封信的日期在不同界面格式不统一

- 证据：卡片与锁定面板、写信器用 ISO `2026-12-07`（`EnvelopeCard.kt:263`；`SettingsPanel.kt:560-562`；`WritingScreen.kt:442` `date.toString()`）；未来信阅读横幅用本地化长格式「写于 2026年12月4日 / 约定启封日 2026年12月7日」与英文「Written Dec 4, 2026」（`ReaderScreen.kt:411-470`；`store/screens/real-reader-future-zh.png`、`real-reader-future-en.png`）；阅读元信息「时间：2026-12-04」又是 ISO（`real-reader-future-zh.png`）。
- 影响：同一日期在卡片、面板、横幅、元信息里呈现两种风格，精细度打折；中文用户对 ISO 可接受，但与仪式横幅的温度感不衔接。
- 建议：中文界面统一为「2026 年 12 月 7 日」（卡片空间紧张时可用「12 月 7 日」），英文统一「Dec 7, 2026」；日期格式集中到 `LocalDates` 一个格式化函数。

### 15.【低】阅读窗与写信台都有两个同标签关闭按钮

- 证据：阅读窗左上角「< 关闭」（`ReaderScreen.kt:258-263`）与底部工具条右侧「< 关闭」（`ReaderScreen.kt:392-398`，代码注释承认是有意冗余）；写信台右上角「< 关闭写信台」（`WritingScreen.kt:161-166`）与底部提交行右侧「关闭写信台」（`WritingScreen.kt:351-355`）。
- 影响：空间窗口中双侧可达有合理性，但阅读窗底部已有两行共 7 个按钮，再加一个重复关闭使工具条拥挤；两个完全相同的动作也稀释主操作（导出图片是唯一陶土主按钮，关闭却是玻璃按钮，层级尚可）。
- 建议：保留左上角关闭作为主路径，底部行的关闭改为纯图标或移除；真机上确认两处凝视热区不与导出按钮误触。

### 16.【中】首启引导与设置页没有任何截图/物料，主 README 的截图计数已过时

- 证据：`store/screens/` 现有 10 张 PNG（书桌 5、阅读 1、未来信横幅中英 2、写信 1、锁定面板 1），但没有 OnboardingCard、SettingsPanel、`LampConfirmDialog`、EmptyDeskCard 的渲染；`store/detail-1..3.jpg` 只覆盖书桌/阅读/写信（`tools/make_poster.py:570-598`）。评审初读的旧版 README（提交 bc99746）中 `README.md:19` 写「`store/screens/real-*.png`，共 7 张」、旧 `README.md:67` 写「screenshot/ 下 7 个 Roborazzi 截图测试」；评审窗口内该计数已被并行工作流同步（提交 fe3549a，2026-12-04 13:35）：当前 `README.md:19` 为「共 10 张：7 张海报/detail 管线帧 + 3 张『预览到期』动线证据帧」，`README.md:69` 与 `README.md:123` 均写 10 个 Roborazzi 用例。`StoreScreenScreenshotTest.kt` 现有 10 个 capture 用例、磁盘有 10 张图；`store/README.md:85-94` 的清单为 10 行。
- 影响：本次评审最关注的首启门面没有视觉资产，后续改动无回归；商店详情图只有 3 张，首启/设置/无障碍开关这些能体现「安静、完整」的画面未被利用。
- 建议：补引导（中英）、设置、确认框截图测试与物料；README 截图计数已于评审窗口同步为 10（fe3549a），后续新增截图时继续保持；上架前按 `store/README.md:105-109` 用真机 2560×1440 截图替换合成图（README 已声明 detail 图当前为 JVM 渲染）。

### 17.【低】整张卡片可点击与卡内按钮嵌套，无障碍语义命名未把信件标题接到「启封」

- 证据：`EnvelopeCard` 根 `Column` 带 `clickable(role = Role.Button)`（`EnvelopeCard.kt:161-166`），内部又有「启封」`LampPrimaryButton`（`EnvelopeCard.kt:213-224`）；该按钮传入 `iconContentDescription = copy.cardOpenCd(letter.title)`（LC:50，如「启封信封《赤子孤独》」），但 `LampPrimaryButton` 只在 `leadingIcon != null` 时把该描述挂到图标上（`LampUi.kt:137-144`），而卡片启封按钮没有传 `leadingIcon`，所以这段含标题的无障碍描述实际未生效，按钮朗读名只有「启封」；锁定卡的「详情」按钮把 `cardLockedCd` 挂在锁图标上（`EnvelopeCard.kt:226-232`），可能与可见文本「详情」被合并朗读成重复内容。
- 影响：屏幕阅读器/语音控制用户在多封信之间无法从「启封」按钮区分目标；嵌套可点击节点也可能造成焦点与朗读重复。
- 建议：给卡片根节点设置 `semantics { contentDescription = cardOpenCd/cardLockedCd }` 并让内部按钮使用 `clearAndSetSemantics` 或把标题并入按钮文本语义；移除无效的 `iconContentDescription` 传参或改为给按钮本身的 semantics。

### 18.【低】引导主按钮「开始」语义泛化，且按返回与点「开始」完全等价

- 证据：`onboardingStart = "开始" / "Begin"`（LC:232,393），点击只调 `completeOnboarding()` 关卡（`MainDeskScreen.kt:273-276`）；手柄 B-Y/系统返回在引导可见时同样调 `completeOnboarding()` 并标记 `onboardingDone=true`（`LampLettersController.kt:418-420`；`LaunchActivity.kt:24-31` 注册 OnBackInvoked）。
- 影响：用户误按返回会永久跳过引导且无任何过渡提示；「开始」没有说明开始什么。
- 建议：按钮用动作化文案（见第 4 节）；返回键关闭引导可保留（符合 Android 惯例），但配合问题 4 的「重新查看引导」入口消除不可逆感。

## 4. 评审边界与待核项

- 本次未在 PICO 真机/头显运行，以下结论来自代码与 JVM 渲染图：凝视 dwell 与视线移开衰减的真机手感、LazyRow 在空间窗口中的横向滚动手势、400dp Subwindow 在真机字体缩放（含系统大字号）下按钮换行程度、Augment 原生胶囊在引导模态期间的实际拦截表现，建议按 `docs/SOAK_CHECKLIST.md` 的真机协议补验。
- 未访问公开网页；平台/商店规则不在本次复核范围（仓库内 `docs/reviews/CODEX_STORE_PREP_REVIEW.md` 有 2026-12-04 抓取的 PICO 文档口径可参考）。
- 评审期间被评仓库的 `store/screens/` 新增 3 张截图（13:19，即锁定面板与未来信横幅中英 3 帧；该次管线重渲的 10 张 PNG 时间戳均为 13:19），疑似并行工作流运行截图管线所致；同期并行提交 fe3549a（13:35）落盘 OpenCoalescer 改动并把 README 截图/测试计数从 7 同步为 10（本评审问题 16 引用的旧行号对应 bc99746）；本评审只读取未写入该仓库。

## 5. 重写后的引导文案（中英）

设计原则：先给「这里有什么」的情感钩子，再给「怎么操作」；每段只讲一件事；中文口语化、保留「灯/信/时间」的品牌意象但不堆砌辞藻；英文与中文信息对等、避免直译术语；所有文案仍可直接落入 `LampCopy` 的现有 key，无需改数据结构即可先上线 A 案。

### 5.1 A 案：最小改动——替换现有五个 key（单卡三段，推荐先落地）

中文（替换 `LampStrings.zhCn` 的 `onboardingTitle/Line1/Line2/Line3/Start`，LC:228-232）：

```kotlin
onboardingTitle = "欢迎来到灯下回信",
onboardingLine1 = "暖灯已经点亮，信匣里躺着三封百年前的书信。注视信封约一秒，进度环走完，信就会在信纸窗里展开；视线移开，进度会慢慢退去。",
onboardingLine2 = "想立刻打开也可以：捏合手指、按下手柄扳机，或点信封上的「启封」按钮；键盘聚焦按钮后按 Enter 同样有效。",
onboardingLine3 = "点底部的「写信」，把此刻的话存成一封普通信；也可以写给未来的自己，约定启封那天——在那之前，书桌上只留一枚倒计时。",
onboardingStart = "开始读信",
```

English（替换 `LampStrings.enUs` 对应五个 key，LC:389-393）：

```kotlin
onboardingTitle = "Welcome to Letters Under the Lamp",
onboardingLine1 = "The lamp is warm and three letters from a century ago are waiting in the box. Gaze at an envelope for about a second: when the ring fills, the letter opens in its own window. Look away and the ring gently fades.",
onboardingLine2 = "To open at once, pinch, press the controller trigger, or tap the envelope's Open button. With a keyboard, focus the button and press Enter.",
onboardingLine3 = "Tap Write to save an ordinary letter, or write to your future self and choose an unlock day. Until then, only a quiet countdown stays on the desk.",
onboardingStart = "Start reading",
```

配套代码小动作（让「开始读信」名实相符，对应问题 1）：`MainDeskScreen.kt:273-276` 的 `onStart` 在 `controller.completeOnboarding()` 后，取 `controller.deskPresentations().firstOrNull()?.letter` 调用本文件已有的 `openLetter(...)`（它内含模态闸门与开窗逻辑）。若不希望首次点击直接弹出阅读窗，则把两个 `onboardingStart` 改为「进入书桌 / Enter the desk」。

同时建议在引导卡标题下挂一句已写好但未使用的品牌句 `brandTagline`（LC:190 中文值「一盏灯下，写给时间的信」；英文实例建议去掉开头的中文品牌名，改为 `A quiet desk for letters to time`，中文品牌双语锁定只留在海报等营销物料）。

### 5.2 B 案：推荐形态——三步分步引导（图标＋短标题＋一句话）

把 `OnboardingCard`（`MainDeskScreen.kt:1000-1050`）改为带步骤点的分页卡（或一卡三行带图标），每步文案如下；最后一步按钮为「开始 / Begin」，左上角放「跳过 / Skip」，卡内放「中文 / English」语言切换（对应问题 2、3、18）。

| 步骤 | 图标建议 | 中文小标题 | 中文正文（≤24 字/句） | English title | English body |
| --- | --- | --- | --- | --- | --- |
| 1 读信 | Eye / 信封 | 三封旧信，已在灯下 | 傅雷、朱生豪、林觉民写给亲人的书信短片段，已进入公有领域，附出处。注视信封一秒，即可启封。 | Three old letters, waiting by the lamp | Short public-domain letters by Fu Lei, Zhu Shenghao and Lin Juemin, with sources. Gaze at an envelope for one second to open it. |
| 2 操作 | Pinch / Controller | 怎么启封，随你习惯 | 注视满一秒自动打开；捏合、扳机、卡片上的「启封」按钮或键盘 Enter 都可以；移开视线进度会消退。 | Open it your way | Hold your gaze for a second, or pinch, press the trigger, tap Open, or press Enter. Look away and the progress fades. |
| 3 写信 | Edit / Clock | 也给时间写一封 | 普通信随时存入信匣；写给未来的自己，选一个明天之后的启封日，到期前只显示倒计时。 | Write a letter to time | Save an ordinary letter anytime, or write to your future self with an unlock date after tomorrow; only the countdown shows until then. |

分步卡底部：步骤点（复用 `ShelfPageDots` 的视觉语言但可点）＋主按钮「下一步 / Next」（第 1、2 步）与「开始读信 / Start reading」（第 3 步）＋次按钮「跳过 / Skip」。语言切换放在卡片右上角，切换后三步文案即时重组（控制器已有 `setLocale` 与 `copy` 状态机制）。

## 6. 配套文案微调建议（与问题清单对应，可随 A 案一起提交）

| key / 位置 | 现文案（节选） | 建议中文 | Suggested English |
| --- | --- | --- | --- |
| `emptyDeskTitle/Body`（LC:234-235） | 书桌上暂时没有信 / 三封经典书信随应用内置；若此状态持续，请关闭后重新打开应用。 | 信匣还没准备好 / 三封内置经典书信未能载入。可以重试，或先写一封你自己的信。（配「重新加载」「写一封信」按钮） | The letter box is not ready yet / The three bundled classics could not be loaded. Try again, or write a letter of your own. |
| 阅读缺信页（`ReaderScreen.kt:548` 新增 key） | 复用 `emptyDeskTitle`「书桌上暂时没有信」 | 找不到这封信 / 它可能已被清除，请回到书桌查看。 | This letter is unavailable / It may have been deleted. Return to the desk to check. |
| `lockedDelete`（LC:303,464） | 删除这封未到期信 / Delete this sealed letter | 删除这封信（确认框已说明未到期与不可恢复） | Delete letter |
| `lockedPreviewDue`（LC:305,466） | 预览到期效果 / Preview due | 预览到期后的样子（仅本次模拟） | Preview the unlocked view (temporary) |
| `settingHaptics`（LC:325,486） | 触觉反馈（仅提交时）/ Haptics (on commit only) | 触觉反馈（保存或封存时轻震） | Haptic feedback on save & seal |
| `errorLoadBody` / `corruptDataNotice`（LC:237,241） | 已隔离为 corrupt 备份 | 已隔离为损坏备份 | quarantined as a corrupt backup（英文保留 corrupt 即可） |
| `cardDueBadge`（LC:218/379） | 已到启封日 / Unlock day arrived | 已到启封日（中文不变） | Due today |
| `readerPdExpand/Collapse`（LC:415-416） | 查看公有领域依据 / 收起依据；Show public-domain basis / Hide basis | 查看为什么属于公有领域 / 收起说明 | Why it is public domain / Hide notes |
| `emptyDeskBody` 英文（LC:396） | If this stays, reopen the app. | — | If this keeps happening, restart the app. |
| `sealConfirmBody` 尾句（LC:297,458） | 任何路径都无法提前阅读正文 / no path can read the body early | 在那一天到来之前，谁也打不开这封信。 | The letter cannot be opened before that date. |
| `toastCleared` 英文（LC:411） | All my letters were cleared | 全部信件已清除（可选） | All your letters were deleted |
| 日期格式（`LocalDates` 统一） | 卡片/面板 ISO `2026-12-07`；横幅 `2026年12月7日` / `Dec 7, 2026` | 界面统一「2026 年 12 月 7 日」（窄卡可「12 月 7 日」） | Unify on `Dec 7, 2026` |

## 7. 落地优先级建议

1. **本次即可改（纯文案/小接线，风险低）**：落地 5.1 A 案五个 key 中英替换 + `onStart` 自动启封第一张信；修问题 6（报错时机）、7（缩短删除标签）、13（文案润色表）、18（CTA 文案）。
2. **一个迭代内（交互/结构）**：问题 2（引导内语言切换或系统语言默认）、4（设置内重看引导）、5（日期选择器）、8（季节芯片/页点可点或去按钮质感）、10（预览入口移位或改写）、12（空态行动按钮与缺信独立文案）、11（滑动教学）。
3. **补护栏与物料**：问题 3/16/17——补 Onboarding/Settings/Dialog/Empty 的 Roborazzi 中英截图与语义测试（README 截图计数已在评审窗口同步为 10）；真机按 `docs/SOAK_CHECKLIST.md` 协议复验引导、滚动与 Subwindow 换行。

## 8. 结论

「灯下回信」的产品气质和完成度是好的：暖灯、信匣、衬线书信、时间锁构成了完整且自洽的情感体验，文案在绝大多数界面上自然、克制、有温度，中英双语与版权说明的严谨度在同类参赛作品中少见。当前短板集中在**第一次启动的 30 秒**：引导卡没有把用户引向那三封已经在灯下的信，且在语言、手势教学、日期选择、错误时机上有几处可感知的摩擦。按第 5 节替换引导文案并完成第 7 节第一优先级修改后，首次使用路径将从「读说明书」变成「被邀请读一封信」，与产品名「灯下回信」的承诺一致。

（本评审仅基于本机仓库文件与仓库内截图，未运行应用、未访问外部服务；所有结论可按文中文件路径与行号复核。）
