# 空间单词卡 WordSpace — 比赛申报稿（可直接粘贴）

> 适用赛事：PICO Space Program 2026（中国区）＋ 第十一届金陀螺奖。
> 事实来源：只读核对仓库 `/Users/ln/Developer/Personal/wordspace-xr`（GitHub：https://github.com/Boulea7/wordspace-xr ），所有功能、数字、路径均出自仓库文件并在文中标注；赛事字段与素材规格依据 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/CONTEST_SUBMISSION_FLOW.md`（2026-12-04 核对）。
> 整理日期：2026-12-04。本稿不含组长姓名、手机号、微信、邮箱等个人信息；这些字段由本人在报名表填写。
> 时间提醒：金陀螺报名 **2026-12-06** 截止；PICO Space Program 报名与作品提交 **2026-12-19 09:00（北京时间）** 截止并锁定评审版本。

---

## 一、PICO Space Program 2026（报名弹窗 ＋ Vibe Lab 字段底稿）

### 1. 作品名

- 作品名称（报名表 / Vibe Lab「作品名称」，≤50 字符）：**空间单词卡**
- 英文品牌名：**WordSpace**
- 包名：`io.github.boulea7.wordspace`；版本名 `1.0`、versionCode `1`（`app/build.gradle.kts`）；应用标签「空间单词卡」（`app/src/main/res/values/strings.xml` 的 `app_name`）。
- 名称在官网「提交作品」确认弹窗、Vibe Lab、飞书真机预约表中必须完全一致。

### 2. 一句话简介

**报名弹窗「创意简介」（表单 maxlength 100；本稿 97 字符，直接粘贴）：**

> 空间单词卡是一款空间背词应用：2100 张离线词卡配 SM-2 间隔复习，双面玻璃卡 3D 翻面、离线发音、统计双窗口同步；零权限全离线，Apache-2.0 开源，手柄/凝视捏合/键盘可操作。

**Vibe Lab「一句话简介」（≤80 字符，列表页展示；本稿 67 字符）：**

> 2100 张离线词卡 × SM-2 间隔复习：会 3D 翻面的空间单词卡，双窗口实时统计，零权限、全离线、Apache-2.0 开源。

**品牌 slogan（`README.md` 首行 / `vibelab.yaml`）：** 在空间里，把单词真正记住。

### 3. 作品介绍（300–500 字）

> 空间单词卡 WordSpace 是为 PICO Space Pro 打造的原生 Android Spatial 背词应用，回答一个问题：背单词能否像在真实书桌上翻卡一样自然？它把完整的间隔重复学习闭环搬进空间：随包内置 2100 张由开源词典 ECDICT（MIT）派生的真实词卡——CET-4 核心 1000、CET-6 核心 800、日常高频 300，每张含单词、IPA 音标、词性与中文释义，发音由 Android 系统离线 TTS 提供，不打包音频、不联网。
>
> 学习核心是精确实现的 SM-2 算法与 Anki 式学习步：翻面后才出现重来、困难、良好、简单四评级，按钮实时显示下次间隔，评级直接驱动调度；一张卡累计两次重来自动进入错词本，连续三次通过自动移出。
>
> 空间特性是差异化所在：760×470dp 白瓷液态玻璃双面卡绕 Y 轴真实透视翻面，卡后叠放两张队列预览卡形成卡台纵深；主窗口之外，固定 id 的 520×720 实时统计看板作为第二个 Spatial WindowContainer，与主窗口共享同一状态仓库，评级后今日数字、评级分布与 126 格学习日历即时同步。应用支持手柄射线扳机、凝视高亮加捏合与蓝牙键盘全键位三条等价路径，配分级触觉音效、三档字号、中英双语与减少动效等无障碍设置。
>
> 它刻意做到零权限、无网络、无账号、无收集，学习数据原子写入并备份；应用代码以 Apache-2.0 开源，137 个单元与截图测试、strict 静态门禁与 CI 均可核验。

字数自检：正文约 396 个汉字（含英文术语、数字与标点共约 640 字符），符合 300–500 字要求。Vibe Lab「应用简介」（≤1000 字符、受限 Markdown）可直接使用仓库 `vibelab.yaml` 的 `description` 全文（已含参赛前缀「【PICO Space Program 参赛作品】」与七条要点）。

### 4. 操作说明（编号步骤；手柄 / 手势眼动 / 键盘兜底）

> 输入事实依据：`docs/SPEC.md` §7.5「输入等价映射」、`docs/ROADSHOW.md` §2.2–2.3、`app/src/main/kotlin/.../ui/StudyScreen.kt`（`onStudyKeyEvent`）、`spatial/SpatialHapticFeedback.kt`、`platform/LaunchActivity.kt`。应用内所有可点元素均为标准 Compose `clickable` / `WsButton`，不拦截系统手势，三条输入通道走同一回调。

1. **启动**：在 PICO Space Pro 应用库选择「空间单词卡」；主窗口 `MainPlanarWindow`（Manifest 元数据默认 1120×680dp Planar）打开「今日」页，冷启动短暂加载后进入，无需登录、无需联网。
2. **首启引导**：欢迎页点「开始」→ 选择内置词库（CET-4 核心词 1000 / CET-6 核心词 800 / 日常高频 300，默认 CET-4）→ 选择每日新词量（10/20/30/50，默认 20）→ 点「开始今日学习」，直接进入第一张卡 `state`；也可在引导中直接导入自己的词表。
3. **进入学习**：今日页点全宽主 CTA「继续学习（剩余 N 张）」（错词本页另有「练习到期错词 / 练习全部错词」入口）；学习页顶栏依次为进度 `已评/总数`、撤销、详情、统计窗、语言切换、结束。
4. **听发音**：点卡片右下角喇叭按钮，或按键盘 `R`；应用调用 Android 系统离线 `TextToSpeech` 朗读单词（默认进卡自动朗读一次；设置中可调语速 0.8/1.0/1.2× 与自动朗读开关、可试听）。设备无英文 TTS 引擎时底部状态显示「系统语音不可用」，不崩溃。
5. **翻面（四种操作等价）**：
   - **手柄**：手柄射线指向卡片或底部「显示答案」按钮，扣扳机；
   - **手势 / 眼动（空间原生路径）**：视线停留卡片，待系统凝视高亮增强后做裸手捏合；卡片是带 `Role.Button` 与完整 `contentDescription` 的焦点目标，正面常驻提示「注视卡片出现高亮，捏合翻面」；
   - **键盘兜底**：按 `Space` 或 `Enter`；
   - 或直接点击常驻全宽「显示答案」CTA。卡片绕 Y 轴 320ms 真实透视翻面（`cameraDistance=1200dp`、中段 0.982 呼吸脉冲）；开启「减少动效」后退化为 150ms 淡入。
   - **如实状态**：凝视+捏合、眼动与裸手手势的真机验收尚未在 PICO Space Pro 上完成（见第 11 项已知限制）。应用 Manifest 未声明 `EYE_TRACKING` / `HAND_TRACKING` 权限、未编写自定义手势识别；凝视高亮与捏合由 PICO 系统运行时提供，应用侧点击/翻面逻辑与手柄、键盘完全同入口。因此 `vibelab.yaml` 特性标签当前只如实勾选 `controller_support`（支持手柄），不虚标视线/手势追踪。
6. **四档评级**：翻面后背面显示单词、IPA、词性与中文释义（仅当词表含 `example` 列时，如用户导入的带例句 CSV/TSV，才显示中英例句与例句发音）；翻面约 160ms 后评级锁解除，四个等宽按钮出现：重来（红）/ 困难（琥珀）/ 良好（近黑主按钮）/ 简单（绿），每个按钮第二行实时显示下次间隔（如 `<1分钟`、`10分钟`、`4天`）。操作通道：手柄射线+扳机；凝视按钮+捏合；键盘 `1/2/3/4`。提交带分级触觉（翻面 18ms 轻脉冲、评级 14ms、重来/清空 28ms 强脉冲）与轻音效，hover/press 震动显式关闭避免射线扫过马达噪音；可撤销上一次评级。
7. **推进与错词本**：重复「翻面 → 评级」；被评卡按 SM-2 更新 EF/间隔/到期并立即落盘，随后切下一张。一张卡累计两次「重来」自动进入错词本；入本后连续三次评困难/良好/简单自动移出（期间再评重来则连续计数归零）。「错词本」Tab 可查看列表并发起练习。
8. **打开双窗口看板**：点学习页顶栏电脑图标（或今日/统计页的「在独立窗口打开看板」入口），系统打开固定容器 id `wordspace_stats_board` 的 520×720dp 竖版「实时学习看板」；评级后今日已评/新词/剩余、本轮四评级分布条、连续天数、近 7 天柱与 126 格日历与主窗口即时同步。看板可用系统标题栏或窗内按钮关闭，可移动、缩放；再次打开状态正确恢复。
9. **结束与会话总结**：点顶栏「结束」→ 确认框选「结束并查看总结」。手柄系统返回键（B/Y）、系统返回手势与键盘 `Esc` 经同一条 `OnBackInvokedCallback` / `handleBack()` 优先级链（确认框 → 详情窗 → 导入向导 → 引导 → 总结 → 子路由 → Tab → 退出）；确认框可用 `Tab` 移动焦点、`Enter` 确认。总结页展示评级数、新学/复习、重来、通过率、时长、连续天数与下一张到期；逐评级即时落盘，中途退出不丢进度。
10. **其余页面与设置**：前导原生 TabBar 切换「今日 / 词库 / 错词本 / 统计 / 设置」；「词库」页顶部「导入词表」经系统文件选择器读取 CSV/TSV/分号/竖线/Anki 纯文本，后台解析后展示前 10 行预览、编码/分隔符检测与行数/重复计数，命名后一键新建词库；「统计」页含连续天数、30 天保持率、评级分布、近 7 天柱、18 周 126 格热力图、未来 7 天到期预测与词库进度；「设置」可切换简体中文/English、三档字号（1.0/1.15/1.3）、减少透明度、减少动效、TTS 语速；「数据与隐私」提供「导出学习数据（CSV）」（9 列契约）与「导出进度 JSON」（SAF 创建文档，不新增权限）及「清空全部数据」；「关于 → 开源许可 · 隐私 · 署名」可阅读四份随包法律文本并跳转 GitHub 源码。

**键盘兜底键位表（学习会话，`StudyScreen.kt#onStudyKeyEvent`，仅响应 ACTION_DOWN 且忽略长按重复）：**

| 按键 | 行为 |
| --- | --- |
| `Space` | 翻面（与点卡片同一 `flipCard`，带捏合触觉） |
| `Enter` | 激活当前聚焦的卡片/按钮（焦点在评级或 CTA 上时激活对应控件） |
| `1` / `2` / `3` / `4` | 评级：重来 / 困难 / 良好 / 简单（须已翻面且过 160ms 解锁锁） |
| `R` | 重播当前单词系统 TTS |
| `Esc` | 统一返回：会话中弹出结束确认；确认框打开时关闭确认框 |
| `Tab` / `Enter` | 标准 Compose 焦点遍历与激活（设置分段、开关、导入文件名输入框、确认按钮均可键盘操作） |

无键盘时，手柄射线/扳机与凝视捏合路径完整可用；完全无设备时可用仓库内 12 帧真实 Compose 渲染图（`store/screens/real-*.png`）与 6 张详情图讲解（这些是工程渲染帧而非真机截图，已在第 10、11 项如实说明）。

### 5. 赛道与作品类型（按官方规则映射）

- **官网报名弹窗「意向赛道」单选：`android` —— Spatial 空间应用创作**。官方三赛道映射（`CONTEST_SUBMISSION_FLOW.md` §2.1）：`android` 对应 Android Kotlin Compose（Vibe Lab 技术栈选 Android Spatial）；本作品正是原生 Kotlin + PICO Spatial SDK 的 Android Spatial 应用，不选 `unity` / `xr`。
- **Vibe Lab「技术栈」单选：Android Spatial**（`vibelab.yaml`：`build.tech_stack: android_spatial`）。
- **Vibe Lab「内容分类（作品类型）」：应用**（`vibelab.yaml`：`category: application`；网页表单选「应用」，不是游戏）。
- **内容标签**：官方字典预设标签取教育类唯一键 `vibelab_server_vibe_app_tag_education`（教育学习）；按 `vibelab.yaml` 注释可另加每个 ≤10 字符的自定义标签（总数 ≤10，实时校验以登录后表单为准），建议：背单词、四六级、间隔重复、离线、开源、空间学习。
- **特性标签**：当前仅声明「支持手柄」（`vibelab.yaml`：`features: [controller_support]`）。体感追踪 / 手势追踪 / 视线追踪 / 混合现实等项，须待 PICO Space Pro 真机验证凝视+捏合与手势后再勾选，不提前虚标。
- **AI IDE / 创作工具**：Claude Code（`vibelab.yaml`：`ai_tool: "Claude Code"`）。**主要 AI 模型**：Claude Haiku 与 Claude Opus 混合、经 Claude Code 多代理工作流生产（`vibelab.yaml` `ai_model` 原文口径；如表单为单选模糊搜索，按表单实际选项选择最接近项并可自定义名称）。
- **目标发布地区**：中国大陆（Vibe Lab 固定项）。**队友**：单人开发（`teammates: []`）；官网报名「团队人数」按本人实际填写（个人参赛填 1，含组长 ≤4 人）。

### 6. 技术栈与版本

| 项 | 真实值（仓库依据） |
| --- | --- |
| 平台 / 目标设备 | PICO Space Pro；PICO OS 6 / Android 16（`README.md` 抬头、`vibelab.yaml`） |
| 空间 SDK | PICO Spatial SDK BOM `com.pico.spatial:bom:6.3.4`（`gradle/libs.versions.toml`、`app/build.gradle.kts`）；使用 spatial-core / foundation / ui-platform / ui-foundation / ui-design / ui-sense / ui-tracking 与 Spatial Compose；Manifest 声明 `pico.spatial.use_experimental_api=1` |
| 语言 / UI | Kotlin 2.1.20；Jetpack Compose + Compose Compiler；自研白瓷液态玻璃令牌体系 `tokens/WordSpaceTokens.kt` 与统一组件 `ui/components/UiKit.kt` |
| 构建工具 | Gradle 8.13 wrapper、AGP 8.13.2；JDK 17（Vibe Lab 云端固定 JDK 17；本机 Temurin 21 已验证）；Java/Kotlin 字节码目标 11 |
| SDK 级别 | `compileSdk = 35`、`minSdk = 35`、`targetSdk = 35`（`app/build.gradle.kts`） |
| ABI / 对齐 | 仅 `arm64-v8a`；`packaging.jniLibs.useLegacyPackaging = false`；release APK 通过 zipalign `-P 16` 与原生库 16 KB ELF 页对齐校验（`README.md`、`vibelab.yaml`） |
| 包名 / 版本 | `io.github.boulea7.wordspace`；`versionName = "1.0"`、`versionCode = 1` |
| 关键能力依赖 | 核心调度/解析/存储/导出为纯 Kotlin（org.json）；发音用 Android 系统 `TextToSpeech`；导入导出用 SAF；无网络库、无统计 SDK、无登录 SDK、无重型第三方运行时依赖 |
| 质量门禁 | 137 个 JVM 测试全部通过（`app/build/test-results/testDebugUnitTest` 下 17 个 XML，failures/errors/skipped 均 0，含 12 个 Roborazzi 截图测试；2026-12-04 口径）；vendored `tools/spatial-lint` strict 实跑 66 文件 0 error / 0 warning；`.github/workflows/ci.yml` 在 JDK 21 上运行 `testDebugUnitTest` + `assembleRelease` + spatial-lint + `tools/build_decks.py` 词库行数（1000/800/300）与表头检查；`vibelab_check.py` 结论 26 PASS · 1 WARN · 0 FAIL（唯一 WARN 为本机未跟踪且 gitignore 的 `local.properties`，属预期） |
| 签名 / 打包 | `assembleRelease` 产物为未签名 `app-release-unsigned.apk`；网页表单不接受直传 APK，由 Vibe Lab 按 GitHub 仓库 + Commit 云端打包并统一签名（仅 APK、单 Application module、arm64-v8a、SDK 35、云端 JDK 17） |

### 7. 多窗口说明

- 应用使用 PICO Spatial SDK 的**两个 Planar（平面）`WindowContainer`**（`app/src/main/kotlin/io/github/boulea7/wordspace/WordSpaceApp.kt`、`app/src/main/AndroidManifest.xml`）：
  1. **主窗口 `MainPlanarWindow`**：LaunchActivity 的 `windowcontainer.id`，Manifest 元数据 `pico.spatial.windowcontainer.defaultsize = 1120x680`（dp）、style=1（Planar）；承载前导原生 5 项 TabBar（今日 / 词库 / 错词本 / 统计 / 设置）、首启引导、学习会话、会话总结，以及单词详情 `Subwindow`（`ui/WordDetailWindow.kt`）。
  2. **实时统计看板 `wordspace_stats_board`**：固定容器 id（`AppContainer.STATS_BOARD_WINDOW_ID`），`WindowContainerSize(width = 520.dp, height = 720.dp)` 竖版 Planar，由主窗口经 `LocalSpatialNavigator.openWindowContainer` 运行时打开（`ui/StatsBoardWindow.kt`）。
- **状态同源、即时同步**：两个窗口共享进程级单例 `StudyController.shared` 与唯一 `AppContainer`（同一 `StateFlow<AppData>` 仓库、同一串行 IO 队列）；任何评级都在同一内存事务内更新调度与日志并触发 Compose 重组，因此看板的今日三数（今日已评 / 今日新词 / 剩余可学）、本轮四评级分布条、连续天数、近 7 天柱状与 126 格日历随评级即时刷新。
- **窗口行为**：看板可移动、缩放、窗内关闭，也可用系统标题栏关闭；反复开关不产生重复容器或组合泄漏（`docs/SPEC.md` §16.1 要求 soak 中开关 ≥30 次无泄漏）；关闭后再打开按钮状态正确恢复。
- 看板内容与主统计页一致但更聚焦：今日三数、本轮评级进度与四档比例、连续天数、近 7 天评级柱、近 18 周 × 7 天学习日历热力图（周一开头、按 04:00 学习日切分、5 档陶土透明度色阶）。真实内容树的 JVM 渲染帧见 `store/screens/real-stats-board-zh.png`（1040×1440，即 520×720dp @2x）。

### 8. 开源许可

- **应用代码**：Apache License 2.0，全文见仓库根 `LICENSE`（11,368 字节）；GitHub 仓库公开可审计。
- **内置词库数据**：由开源词典数据库 [ECDICT](https://github.com/skywind3000/ECDICT)（作者 skywind3000 / Linwei，**MIT License**）的 `ecdict.csv` 经 `tools/build_decks.py` 按考试标签（CET-4/CET-6）与词频筛选、清洗生成 `app/src/main/assets/decks/cet4-core.tsv`（1000）、`cet6-core.tsv`（800）、`daily-300.tsv`（300）；MIT 许可证全文保留于 `third_party/ECDICT/LICENSE`，上游提交、CSV SHA-256、选取规则与复现方法见 `third_party/README.md`；`app/src/main/assets/decks/index.json` 每个词库均标注 `"source": "ECDICT (MIT)"`。
- **商店物料字体**：`tools/fonts/NotoSansSC-VF.ttf` 为 SIL Open Font License 1.1 的 Noto Sans SC，许可证全文 `tools/fonts/NotoSansSC-OFL.txt`。
- **应用内法律面板**：设置 → 关于 →「开源许可 · 隐私 · 署名」进入只读 `LegalScreen`，随包分发四份法律文本资产（`app/src/main/assets/legal/`）：Apache License 2.0、ECDICT MIT、Noto Sans SC OFL 1.1、中文隐私政策（仓库根 `PRIVACY.md`，附英文摘要）；索引页提供「在 GitHub 查看源代码」入口；资产存在性与注册表一致性由 `LegalAssetsTest` 守卫，并有索引页与 Apache 文档页两张 Roborazzi 渲染帧。
- 仓库公开材料不含真实姓名、手机号或邮箱；联系方式统一走 [GitHub Issues](https://github.com/Boulea7/wordspace-xr/issues)。

### 9. 仓库地址与 Commit ID 位置

- **GitHub 仓库（公开）**：`https://github.com/Boulea7/wordspace-xr`（`vibelab.yaml`：`build.repo_url` / `repo_visibility: public`；官网提交弹窗与 Vibe Lab 均填此地址，作品发布后仓库地址不能改动）。
- **Commit ID 填写位置与取法**：
  1. 团队台账：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md` 表格中 `Boulea7/wordspace-xr` 行，记录首次发布的 main 提交 ID 为 `d1796a22e2ded31cb16ec40abe70f835f8accc2a`（40 位）。
  2. **提交当天**：在 `/Users/ln/Developer/Personal/wordspace-xr` 执行 `git rev-parse main`（或 `git rev-parse HEAD`）取最新 40 位 SHA，填入 Vibe Lab 表单「GitHub Commit ID」与 `vibelab.yaml` 的 `build.commit_sha`（当前该字段为注释占位），并用 `git ls-remote origin main` 确认远端 HEAD 与之一致；云端打包的安装包必须由该 Commit 构建。
  3. 评审以 **2026-12-19 09:00 截止前最后一次有效提交**的 Commit 为准；截止前可多次更新，Vibe Lab 版本更新须变更仓库地址/Commit 之一且版本名不同于前序。
- **整理日核对备注（内部操作项，不粘贴进表单）**：2026-12-04 只读核对时，本地 `main` HEAD 正是 `d1796a22e2ded31cb16ec40abe70f835f8accc2a`（与 PUBLISHED_REPOS.md 首次发布 SHA 一致），但工作区存在未提交改动（`store/` 海报与详情图、`store/screens/` 多帧重生成，以及 `WordSpaceStrings.kt`、`SettingsScreen.kt`、`UiKit.kt`、截图测试夹具/测试等少量修改，文件时间戳 13:13–13:14）。提交前需由本人确认这些改动、提交并推送，再以新的 `git rev-parse main` 作为锁定 Commit；本稿所有素材规格自检基于当前工作区文件实测（见第 10 项），均达标。

### 10. 素材清单（真实文件路径 ＋ 规格自检）

> 下列路径均在仓库 `/Users/ln/Developer/Personal/wordspace-xr/` 内；像素/格式/体积为 2026-12-04 用 `sips` 与 `ls` 对当前工作区文件实测。赛事规格依据 `CONTEST_SUBMISSION_FLOW.md` §2.3。

| 素材 | 仓库内真实路径（绝对路径前缀 `/Users/ln/Developer/Personal/wordspace-xr/`） | 实测规格 | 官方规格 | 自检 |
| --- | --- | --- | --- | --- |
| 作品图标 | `store/icon-1024.jpg` | 1024×1024，JPEG，86,354 B（约 84 KB） | 1024×1024；JPG/JPEG（前端亦接受 PNG）；≤4 MB；赛事按必填 | PASS |
| 宽幅宣传海报 | `store/poster-2560x1440.jpg` | 2560×1440（16:9），JPEG，275,506 B（约 269 KB） | 16:9，2560×1440，JPG ≤5 MB，源图短边 ≥800 px | PASS |
| 方形海报 | `store/square-poster-1024.jpg` | 1024×1024，JPEG，83,164 B（约 81 KB） | 赛事规则要求 1:1 1024×1024 JPG ≤5 MB | PASS |
| 详情截图 1 | `store/detail-1.jpg`（钩子帧·双面学习卡与四评级） | 2560×1440，JPEG，253,824 B | 1–7 张；16:9 2560×1440；JPG/PNG；单张 ≤5 MB | PASS |
| 详情截图 2 | `store/detail-2.jpg`（核心三步：选词库→翻面→评级） | 2560×1440，JPEG，297,205 B | 同上 | PASS |
| 详情截图 3 | `store/detail-3.jpg`（双窗口同步） | 2560×1440，JPEG，255,713 B | 同上 | PASS |
| 详情截图 4 | `store/detail-4.jpg`（导入预览） | 2560×1440，JPEG，246,521 B | 同上 | PASS |
| 详情截图 5 | `store/detail-5.jpg`（统计页与看板） | 2560×1440，JPEG，284,302 B | 同上 | PASS |
| 详情截图 6 | `store/detail-6.jpg`（隐私与美术） | 2560×1440，JPEG，322,245 B（约 315 KB，为六张最大） | 同上 | PASS（共 6 张，满足 1–7 张） |
| 真实界面源帧 | `store/screens/real-*.png` 共 12 张：`real-today-zh.png`、`real-today-en.png`、`real-decks-zh.png`、`real-decks-top-zh.png`、`real-study-card-front-zh.png`、`real-study-card-back-zh.png`、`real-study-card-flip-zh.png`、`real-stats-board-zh.png`、`real-stats-calendar-zh.png`、`real-settings-export-zh.png`、`real-legal-index-zh.png`、`real-legal-apache-zh.png` | 主界面帧 2240×1360（面板 1120×680dp @xhdpi 2×）；看板 1040×1440（520×720dp @2×）；PNG | 素材源/备选，非直接上传项 | 已入仓，尺寸由截图测试断言 IHDR |
| APK 启动器与 R1001 三层立体图标 | `app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`；`app/src/main/res/drawable/icon_3d_layer_0.png`、`icon_3d_layer_1.png`、`icon_3d_layer_2.png`；`icon_3d_sdf_0..2.png`；数组引用 `app/src/main/res/values/drawables_3d.xml`；Manifest 元数据 `icon.3d.list` / `icon.sdf.list` | PXRC-Package-R1001 三层 1024² 立体图标 + SDF 柔边遮罩，由 `tools/make_app_icons.py` 按同一品牌稿生成 | Vibe Lab / PICO 包体图标规范 | 已入仓，spatial-lint R1001 检查通过 |
| 演示视频 | **无**：仓库内无 `.mp4/.mov/.webm` 文件；`vibelab.yaml` `videos: []` | — | 选填：最多 3 个 MP4、≤500 MB、1080p/1440p，每组须有 2560×1440 封面 | 待真机录屏采集（见第 11 项） |

素材生产与复现：海报与 6 张详情图由 `tools/make_store_assets.py`（Pillow + 随仓 SIL-OFL Noto Sans SC 可变字体）把 `store/screens/real-*.png` 的**真实 Compose JVM 渲染帧**（Roborazzi + Robolectric 截图测试 `app/src/test/kotlin/.../screenshot/StoreScreenScreenshotTest.kt` 产出，喂随包真实词库与生产控制器状态）合成进白瓷液态玻璃版式，脚本内校验精确像素、JPEG 格式与字节上限，JPEG 无 EXIF；帧→成品映射与再生命令见 `store/README.md`。提交前自检器 `vibelab-starter/tools/vibelab_check.py` 对本仓运行结果为 PASS（26 PASS · 1 WARN · 0 FAIL，退出码 0）。

**素材真实性声明（可写入申报表备注）**：`store/poster-2560x1440.jpg` 与 `store/detail-1..6.jpg` 的界面部分是真实 Compose 界面树的 JVM 渲染合成，不是 PICO Space Pro 真机截图或录屏，仓库不发布伪造设备截图；正式提交前按 `docs/ROADSHOW.md` 镜头清单（钩子帧 → 核心三步 → 双窗口同步 → 导入预览 → 统计/设置 → 美术）在真机采集 1–7 张 2560×1440 图，以同名角色放入 `store/screens/` 后重跑脚本即可替换/增补。

### 11. 已知限制（诚实披露，供申报表「测试条件 / 备注」与答辩使用）

1. **真机验收尚未完成**：凝视+捏合、眼动/裸手手势、手柄射线、蓝牙键盘与系统离线 TTS 在 PICO Space Pro 上的人工验收，以及 `docs/SPEC.md` §16.3 规定的 30 分钟 soak（每轮 ≥40 卡含两次 AGAIN、统计窗开关 2 次核对、切 5 Tab、切语言 4 次、无障碍开关、导入 CSV 与 Anki txt；每 5 分钟采 PSS/logcat/gfxinfo；通过标准 0 崩溃/0 ANR、PSS 稳态增长 <20%、学习稳态 ≥72 fps、数据一致、窗口无泄漏）尚未执行，`docs/QA/SOAK-2026-12-xx.md` 报告待产出。代码侧防护与 137 个 JVM 测试、CI、lint、checker 已就位。
2. **商店位图非真机影像**：海报/详情图为 JVM 真实界面渲染合成（见第 10 项声明）；真机截图与录屏是提交前待办。
3. **暂无演示视频**：金陀螺与 Vibe Lab 视频材料需按 `docs/ROADSHOW.md` 的 3 分钟分镜录制真实运行实录。
4. **v1.0 导入裁剪**：SPEC §11.4 的六列手动表头映射下拉、§11.1/11.6 的「导入到已有词库」目标选择、§11.6 重复三策略（跳过 / 覆盖并保留 SRS / 全部导入）尚未提供；当前重复处理为文件内去重（保留第一条）＋ 与已有词库同键仅计数提示，确认后一律写入新建 `imp-*` 词库（`README.md` 功能一览、路线图）。
5. **内置词库无例句**：三个 ECDICT 派生词库的 `example` 列全部为空（ECDICT CSV 不含例句，按署名与不编造原则未补写），2100 张内置卡不展示例句；例句能力仅对用户导入的含 `example` 列词表生效。
6. **算法与功能边界**：调度为精确 SM-2 但不是完整 Anki——无 FSRS、无自定义学习步长 UI、不支持 APKG 二进制牌组与媒体导入；统计页有近 30 天保持率但 SPEC 规划的近 30 天柱状图在赛后路线图；无云同步与账号体系（刻意的隐私设计，本地 CSV/JSON 导出已交付）；25 分钟长会话休息提示、空间音频接线、Volumetric word wall 等为后续候选，不在 v1.0 承诺内。
7. **分发形态**：仓库只产出未签名 release APK，正式安装包由 Vibe Lab 云端按 Commit 打包并统一签名；云端打包约束（单 Application module、arm64-v8a、compile/targetSdk 35/36、JDK 17、单文件 ≤100 MB）本仓均满足。
8. **主体与版本状态**：单人开发；报名主体类型、团队人数与联系人信息由本人确认填写。整理日工作区有未提交改动（见第 9 项备注），锁定 Commit 前需提交推送并以提交当天最新 SHA 为准。

---

## 二、第十一届金陀螺奖申报包

> 类目口径来自 `CONTEST_SUBMISSION_FLOW.md` §3.3（2026-11-03 启动长图逐个数出的 14 个类目）；报名入口为官方文章二维码 /「阅读原文」表单，**2026-12-06 截止**，表单内实际类目名称、字数与附件规格以报名页实时显示为准。

### 1. 建议参评类目：第 12 类「VR/AR 创新之星」

**理由**：

- 14 类中第 1–7 类为硬件 / 光学 / 微显示 / 机器人遥操作，第 10 类为虚拟现实电影，第 11 类为 XR LBE 大空间内容，第 13–14 类为企业奖项——WordSpace 是一款单人团队的 XR 原生软件应用，均不匹配。
- 第 9 类「年度人气 VR/MR 游戏」（倒计时文近义措辞「年度最佳 VR/AR 新游」）面向游戏；WordSpace 在 Vibe Lab 分类为「应用」（教育学习），不是游戏。
- 第 8 类「年度最佳 AI 3D 应用」要求 AI 3D 应用属性；WordSpace 产品运行时不含 AI 模型能力（AI 仅作为创作工具链并在 Vibe Lab 字段如实披露），其 3D 是 Spatial Compose 卡片透视与窗口空间，硬投该类属于夸大。
- 第 12 类「VR/AR 创新之星」是面向创新 XR 作品 / 团队的综合类目，评审按**技术创新、产品体验、应用价值**三维度，与本作品逐项对应：以完整 SM-2 学习闭环替代节奏砍击玩法的产品创新、真实 3D 卡台与双 WindowContainer 多窗口的空间交互创新、零权限全离线且 Apache-2.0 开源可审计的工程与教育价值；单人开源团队的原生空间作品也契合该类对新锐项目的定位。
- 若报名表单允许一件作品报多个类目或更强调技术，可把第 6 类「年度最佳 XR 技术创新」作为备选；本稿主建议第 12 类，最终以表单可选类目与本人决策为准。

### 2. 200 字作品介绍（实测约 215 个汉字，可直接粘贴）

> 空间单词卡 WordSpace 是面向 XR 头显的开源空间背词应用。它以精确 SM-2 间隔重复替代节奏砍击玩法：内置 2100 张由 ECDICT（MIT）派生的四六级与日常高频真实词卡，配 IPA 音标、中文释义与系统离线发音；白瓷液态玻璃双面卡绕 Y 轴真实 3D 透视翻面，卡后队列卡形成卡台纵深；独立 520×720 统计看板与主窗口共享状态、即时同步，126 格学习日历记录长期坚持。支持手柄射线、凝视捏合与蓝牙键盘三条等价路径，中英双语、三档字号、分级触觉与无障碍热区齐备。应用零权限、全离线、无账号无收集，支持 CSV/TSV/Anki 导入与 CSV/JSON 导出；代码 Apache-2.0 开源，137 个测试与 CI 守护质量，是空间计算时代学习工具的原生实践。

### 3. 技术亮点 5 条

1. **可核验的记忆算法内核**：纯 Kotlin 精确实现 SM-2（EF 初值 2.5、下限 1.3；评级 q=2/3/4/5 对应 EF 2.18/2.36/2.50/2.60）与 Anki 式 1 分钟/10 分钟学习步、毕业 1 天/4 天、每日新词/复习限额、学习步等待倒计时与撤销快照；错词本状态机（累计两次「重来」入本、连续三次通过移出）；`core/Scheduler.kt`、`StudyEngine.kt`、`Queue.kt`、`Mistakes.kt`、`Stats.kt` 均配 JVM 单测。
2. **原生空间多窗口学习台**：基于 PICO Spatial SDK 6.3.4 的两个 Planar `WindowContainer`——主窗口 1120×680dp 与固定 id `wordspace_stats_board` 520×720dp 看板，共享进程级 `StudyController.shared` / `AppContainer` 的 StateFlow 仓库，评级后数字与图表即时同步；统计含近 18 周 × 7 天共 126 格学习日历热力图（周一开头、04:00 学习日切分、5 档色阶与图例）。
3. **真实 3D 空间卡台与多模态等价输入**：760×470dp 白瓷玻璃双面卡绕 Y 轴透视翻面（`cameraDistance=1200dp`、320ms tween、中段 0.982 脉冲，减少动效时 150ms 淡入），卡后两张非破坏性队列预览卡（缩放 0.96/0.92、位移 10/20dp、透明度 0.90/0.70）形成纵深；手柄射线扳机、凝视高亮+捏合（PICO 系统运行时）、蓝牙键盘全键位（Space/Enter/1–4/R/Esc/Tab）完成全部任务；分级触觉（18/14/28ms）与音效、翻面后 160ms 防误评锁、全部可点元素 ≥60dp 热区与 contentDescription、三档字号、中英 263 键双语表。
4. **隐私优先的离线架构**：`AndroidManifest.xml` 零 `<uses-permission>`，debug/release 合并 APK 均无 `INTERNET`，源码无网络请求/统计/登录；发音用系统离线 TTS、零音频资产；学习数据存应用私有目录单 JSON，tmp+fsync+原子 rename+`.bak` 备份、损坏隔离恢复与 schemaVersion 迁移框架，Application `onStop` 强制落盘、`allowBackup=false`、设置内一键清空；SAF 导入/导出只获得用户所选单个 Uri 授权，不申请存储权限。
5. **开源治理与质量工程**：应用代码 Apache-2.0、词库 ECDICT MIT、字体 Noto Sans SC OFL 1.1，四份法律文本随包并由 `LegalAssetsTest` 守卫；137 个 JVM 测试全绿（含 12 个 Roborazzi+Robolectric 真实 Compose 截图测试并断言 PNG 像素），vendored 零依赖 spatial-lint strict 对 66 文件 0 error/0 warning，GitHub Actions CI 跑单测、release 构建、lint 与词库行数校验；商店素材由脚本生成并自检精确像素/体积，`vibelab_check.py` 26 PASS / 0 FAIL；另有 `IpaNormalizer` 音标码点规范化与全 2100 卡无西里尔码点守卫等数据治理细节。

### 4. 海报与演示素材路径（绝对路径）

- 宽幅主海报（16:9 2560×1440 JPEG）：`/Users/ln/Developer/Personal/wordspace-xr/store/poster-2560x1440.jpg`
- 方形海报（1024×1024 JPEG）：`/Users/ln/Developer/Personal/wordspace-xr/store/square-poster-1024.jpg`
- 投稿图标（1024×1024 JPEG）：`/Users/ln/Developer/Personal/wordspace-xr/store/icon-1024.jpg`
- 详情图 6 张（均 2560×1440 JPEG）：`/Users/ln/Developer/Personal/wordspace-xr/store/detail-1.jpg` 至 `/Users/ln/Developer/Personal/wordspace-xr/store/detail-6.jpg`
- 真实界面渲染帧 12 张（演示配图 / 视频素材源，映射见 `store/README.md`）：`/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-*.png`
- 路演脚本与头显运行手册（3 分钟分镜表、逐步操作、输入兜底、评分映射、8 问 8 答）：`/Users/ln/Developer/Personal/wordspace-xr/docs/ROADSHOW.md`
- 完整产品与交互规格、真机 soak 方案与验收清单：`/Users/ln/Developer/Personal/wordspace-xr/docs/SPEC.md`（§7 输入映射、§15 无障碍、§16.3 soak、§17 验收）
- 提交字段底稿：`/Users/ln/Developer/Personal/wordspace-xr/vibelab.yaml`（含 7 步审核员测试路径 `review_notes`）
- 演示视频：仓库当前无 MP4（`videos: []`）；建议按 `docs/ROADSHOW.md` §1 分镜录制 1–3 分钟 PICO Space Pro 真实运行实录（钩子帧 → 翻面 → 四评级 → 双窗口同步 → 导入/统计 → 开源收尾，含手柄与键盘兜底画面），导出 MP4 1080p/1440p 并备 2560×1440 封面；金陀螺表单是否要求视频及规格以报名页为准，可同时附公开视频链接。

---

## 三、路演三句话（决赛 / 路演开场与收尾可直接使用）

1. **（问题）** 背单词类产品常把学习做成催节奏的砍击小游戏：没有内置词库、没有间隔复习算法，词表还要用户自己找、自己导。
2. **（方案与空间特性）** WordSpace 把精确的 SM-2 记忆算法和 2100 张真实词卡，放进一张会在空间里真实透视翻面的白瓷玻璃卡，再加一个与主窗口状态实时同步的 520×720 统计看板，让复习节奏由记忆决定、不由玩法催促。
3. **（可信与收尾）** 它零权限、全离线、无账号、无收集，应用代码 Apache-2.0 完全开源，手柄、凝视捏合和蓝牙键盘都能完成完整学习闭环——空间单词卡 WordSpace，在空间里，把单词真正记住。

---

## 附：本稿事实来源文件清单（均可在仓库内核对）

- `/Users/ln/Developer/Personal/wordspace-xr/README.md`（功能一览、构建测试、隐私、许可、真机验收状态、路线图、中英说明）
- `/Users/ln/Developer/Personal/wordspace-xr/vibelab.yaml`（Vibe Lab / CLI 字段底稿、标签、物料、版本说明、审核测试路径、空间容器、AI 工具与模型、特性声明）
- `/Users/ln/Developer/Personal/wordspace-xr/store/README.md`（素材管线、真实帧映射、尺寸与再生方法、 polish 规则）
- `/Users/ln/Developer/Personal/wordspace-xr/docs/SPEC.md`（产品规格；§7 学习会话与输入等价映射、§8 错词本、§9 SM-2、§15 无障碍、§16 稳定性与 soak、§17 验收清单）
- `/Users/ln/Developer/Personal/wordspace-xr/docs/ROADSHOW.md`（3 分钟故事板、头显演示手册、输入兜底、评分证据映射、8 个评委问答）
- `/Users/ln/Developer/Personal/wordspace-xr/app/src/main/AndroidManifest.xml`（零权限、窗口元数据、R1001 图标元数据、experimental API）
- `/Users/ln/Developer/Personal/wordspace-xr/app/build.gradle.kts` 与 `gradle/libs.versions.toml`（SDK/版本/依赖/测试）
- `/Users/ln/Developer/Personal/wordspace-xr/.github/workflows/ci.yml`（CI 门禁）
- `/Users/ln/Developer/Personal/wordspace-xr/app/src/main/assets/decks/index.json` 与 `third_party/ECDICT/LICENSE`（词库来源与许可）
- `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/CONTEST_SUBMISSION_FLOW.md`（两赛事字段表、素材规格、14 类目、时间线）
- `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`（仓库与首次发布 Commit 台账）

**粘贴前最后核对清单（本人执行）**：① 填写组长真实姓名、团队人数、团队名称、手机号、微信、邮箱；② 提交当天 `git rev-parse main` 取最新 40 位 Commit 并确认远端一致，填入 Vibe Lab 与官网确认弹窗；③ 确认工作区未提交改动已提交推送；④ 金陀螺 12-06 前完成报名（类目以表单实时名称为准）；⑤ 素材如用最新重生成版本，重跑 `vibelab_check.py` 与像素自检；⑥ 真机验收 / soak / 真机截图与演示视频按 README 与 ROADSHOW 计划补齐后，再决定是否替换素材与勾选眼动/手势特性标签。
