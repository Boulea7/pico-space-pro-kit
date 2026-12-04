# 空间单词卡 WordSpace · PICO Space Program 决赛路演套件（技术与生态叙事版）

> 用途：PICO Space Program 决赛路演，3 分钟、现场真机演示。
> 叙事主线：**技术与生态驱动**——PICO Space Pro 独有空间能力（PICO Spatial SDK 6.3.4 双 WindowContainer、真实 3D 卡台、系统凝视/捏合与手柄/键盘三通道等价、空间触觉与 R1001 三层立体图标）× 开源生态复利（Apache-2.0 应用代码、ECDICT MIT 词库、Noto OFL 字体、vendored 开源 spatial-lint 门禁、175 个测试与真实渲染物料管线、16 个公开 XR 作品的工程矩阵）。
> 事实口径：全部功能、数字、路径均核对自 `/Users/ln/Developer/Personal/wordspace-xr` 当前工作树（核对日期 2026-12-05；本地 HEAD `fefa6892365ef7429782c5310be4a47334253afe`，与公开仓 `https://github.com/Boulea7/wordspace-xr` 推送头 `fefa6892365e` 一致）。测试数字以 2026-12-05 实测 JUnit XML 汇总为准：**25 个测试类、175 个用例、0 failures / 0 errors / 0 skipped**；`node tools/spatial-lint/cli.mjs --strict --ignore tools/spatial-lint/test .` 当日实跑 **scanned 74 files，PASS 0 errors, 0 warnings**。
> 路径约定：图片与代码证据同时给出「wordspace-xr 仓相对路径」与「本机绝对路径」。本套件自身位于矩阵仓 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/wordspace-xr-tech.md`；同目录另有用户故事版 `wordspace-xr-story.md`，源仓内还有原始分镜手册 `/Users/ln/Developer/Personal/wordspace-xr/docs/ROADSHOW.md`（8 问版）与 30 分钟浸泡协议 `docs/SOAK_CHECKLIST.md`。
> 诚实口径：`store/screens/real-*.png` 与 `store/detail-*.jpg`、海报中的界面帧是应用自身 Compose UI 在 JVM 上经 Roborazzi + Robolectric 的**真实渲染帧**（喂随包真实词库与生产控制器状态），**不是 PICO Space Pro 真机截图或录屏**；真机凝视/捏合验收与 30 分钟 soak 按 `docs/SPEC.md` §16.3、`docs/SOAK_CHECKLIST.md` 由维护者本人在 Space Pro 上执行并回填报告。路演现场的真机实时操作本身就是最强证据，问答中不把 JVM 结果冒充真机结论。
> 合规：本套件全文（含幻灯片文案、讲稿、问答、兜底话术）不使用任何第三方影视、游戏、文学 IP 的名称、角色或标志性设定，不点名贬低任何竞品；对标只做功能形态与公开调研现象描述。

---

## 0. 路演总策略：两条主线如何打满六项评分

评分权重（任务给定）：创新 25 · 功能 25 · 视觉 15 · 交互 15 · 路演 10 · 完成度 10。

| 评分维度（分值） | 本套件的主打证据 | 脚本节拍 | 幻灯片 |
| --- | --- | --- | --- |
| 创新（25） | 用完整 SM-2 学习闭环替代节奏砍击玩法；为空间计算重设的「空间卡台」——760×470dp 双面玻璃卡绕 Y 轴真实透视翻面（相机距离 1200dp、320ms、中段 0.982 脉冲）+ 两张队列预览背景卡的卡台纵深；固定 id `wordspace_stats_board` 的 520×720 第二 WindowContainer 与主窗共享单一状态流；126 格学习日历；解析层音标码点治理（西里尔形似字母→规范 IPA，2100 卡全量守卫） | C2、C6、C7、C8 | P3、P4、P5、P6 |
| 功能（25） | 2100 张 ECDICT（MIT）真实内置卡（CET-4 1000 / CET-6 800 / 日常 300）开箱即学；精确 SM-2（q=2/3/4/5→EF 2.18/2.36/2.50/2.60，下限 1.3）+ Anki 式 1m/10m 学习步、四评级实时间隔预览、撤销；错词本状态机（两次重来入本、连续三次通过移出）；CSV/TSV/分号/竖线/Anki 纯文本导入预览（UTF-8/GBK、分隔符检测）；SAF 九列 CSV + 进度 JSON 导出；统计全套；中英双语；三档字号与无障碍 | C5、C7、C9 | P2、P5、P6、P7 |
| 视觉（15） | 白瓷液态玻璃 v1 令牌体系（暖纸 `#FFFDF8/#FAF8F3/#F4F1EA`、暖墨 `#23201A`、陶土 `#C05F3C/#A84E2E`，全工程禁止黑色实描边）；统一 `WsButton/WsPanel/Badge` 与自绘线性图标；随仓 SIL OFL Noto Sans SC；脚本化物料管线把 19 帧真实 Compose 渲染合成海报与 8 张详情图；PXRC-R1001 三层 1024² 立体图标 + SDF 遮罩 | C2、C6、C12 | P1、P4、P7 |
| 交互（15） | 凝视高亮+捏合、手柄射线扳机、蓝牙键盘全键位（Space/Enter 翻面、1–4 评级、R 重播、Esc 返回、S 开关看板）三通道等价同一控制器回调；分级触觉（翻面 18ms/评级 14ms/重来清空 28ms）且关闭 hover 震动；≥60dp 热区、完整 contentDescription、三档字号、减少透明度/减少动效；统一返回优先级链 | C5–C8 | P3、P7 |
| 路演（10） | 180 秒逐秒脚本走完「真实首屏→问题→架构→发音→3D 翻面→SM-2 评级与音标→双窗口同步→总结/日历→工程与开源生态→金句」；逐秒时间轴 + 逐字稿 + 提词卡 + 失败矩阵 + 10 问 | 全片 | 全 8 页 |
| 完成度（10） | 25 类 175 个 JVM 测试全绿（含 19 个 Roborazzi 截图用例、46 分钟确定性 soak 模拟、SM-2/解析/导出/日历/i18n/法律资产守卫）；spatial-lint strict 74 文件 0 错 0 警（当日复跑）；CI 五作业（单测+release 构建+lint+词库行数）；`vibelab_check.py` PASS（27 PASS · 1 WARN · 0 FAIL）；icon/海报/详情图精确像素体积过检；README 与 vibelab.yaml 如实记录未完成的真机验收 | C10、C11 | P7、P8 |

**三个必须让评委记住的记忆点**

1. **「这不是视频」**——开场 24 秒内大屏就是 PICO Space Pro 实时投屏，第一张卡 `state`、每一次翻面与评级都当场发生；所有画面可在公开仓库逐行复核。
2. **「一张会记住你记忆节奏的空间卡」**——1:13–2:05 的空间翻面 + 四评级是全片情绪与技术最高点：真实 3D 透视、卡栈纵深、按钮上直接显示下次间隔、`against` 的 `/ə'geinst/` 音标治理。
3. **「开源且可验证」**——最后 21 秒给出 Apache-2.0 仓库、ECDICT MIT 词库链路、175 个测试、74 文件 lint 门禁与 16 个 XR 作品的生态矩阵，把「完成度」从口号变成可点击、可复跑的证据。

**现场角色分工**

- **主讲（佩戴头显）**：只负责戴机操作与口述；不看电脑、不翻页、不敲电脑键盘（学习键位由讲台蓝牙键盘承担，可由主讲左手或副手按）。
- **副手（演示电脑旁）**：控制大屏信号切换（头显投屏 / 幻灯片 / 仓库页）、翻页、递手柄与物理键盘、计时举牌（剩 30 秒 / 10 秒）、异常时用 `adb` 做台下恢复（仅维护者本人执行）、必要时代按键盘兜底键。
- **AV/场务（可选）**：负责投屏链路、音量、备用机与 U 盘。

**大屏信号方案（赛前必须实测一次）**

- 主信号源为一台演示 Mac：一路接收 PICO Space Pro 投屏（PICO 投屏或官方投屏工具），一路跑 8 页幻灯片（导出 PDF 全屏 + 保留 PPT/Keynote 源文件）。
- 两块屏时：评委主大屏全程头显投屏；侧屏/主讲笔记本放幻灯片，副手按节拍翻页，P4/P5/P6 可作为与演示同步的侧屏提词页。
- 一块屏时：按 §1.1「大屏信号」列切屏；**真机操作段 C5–C9 一律切回头显投屏**，幻灯片只在 C1、C3、C4、C10、C11、C12 停留；C6 翻面名场面绝不用幻灯片替代实时画面。
- 所有幻灯片与图片提前离线复制到演示电脑本地目录与一个 U 盘；GitHub 仓库提前 `git clone` 一份到本地或准备离线 tarball/PDF，不依赖现场网络。应用本身在飞行模式下也能走完全流程。

---

## 1. 逐秒脚本（0:00–3:00：讲稿 + 同步画面/操作）

### 1.1 时间轴总表（180 秒无空档，关键事件精确到秒）

编排前提（赛前由维护者设好，见 §3.2）：演示前已「清空全部数据」并重走三屏引导（默认 CET-4 核心词 / 每日 20 词），随后把应用停在「今日」页干净首屏；设置保持简体中文、标准字号 1.0×、「减少动效」关闭（以展示 320ms 透视翻面）、TTS 已试听可闻；蓝牙键盘已配对放在讲台；演示序列从第一张卡 `state` 开始，连推 state → might → part → against 四张卡。

| 时间码 | 秒 | 节拍 | 大屏信号 | 主讲操作 | 讲稿锚点（详见 §1.2 逐字稿） |
| --- | --- | --- | --- | --- | --- |
| 0:00–0:08 | 0–8 | C1 封面定场 | **Slide P1**（宽海报全屏） | 已戴好头显、站立演示区；手柄在右手；副手确认投屏与计时 | 「各位评委老师好，我们是空间单词卡 WordSpace。」 |
| 0:08–0:24 | 8–24 | C2 真实首屏 | 切**头显投屏 W1 今日页** | 视线缓扫连续学习面板、三个计数块与陶土色「继续学习」CTA；不操作 | 「请看大屏，这是 Space Pro 里正在运行的真实应用——不是录好的视频。」 |
| 0:24–0:39 | 24–39 | C3 问题与缺口 | 切 **Slide P2** | 主讲在头显内保持 W1；副手翻 P2 | 「同类付费背词产品有三个缺口：没有内置词库、没有复习算法、节奏被玩法催赶。」 |
| 0:39–0:59 | 39–59 | C4 技术主张：独有能力栈 | 切 **Slide P3**（架构图 + 双窗真实帧） | 主讲不操作；副手把蓝牙键盘放到主讲左手边 | 「WordSpace 把 Spatial SDK 6.3.4 的独有能力用满：双空间窗口、真实 3D 卡台、三通道等价输入，而所有状态只有一个流。」 |
| 0:59–1:13 | 59–73 | C5 进入学习 + 离线发音 | **头显 W1** | 手柄射线指向「继续学习（剩余 20 张）」扣扳机（或凝视捏合）；进入会话后左手按键盘 `R`（或射线点喇叭钮） | 「第一张卡 state：单词、IPA、词性、中文释义；发音走 Android 系统离线 TTS，不打包音频、不联网。」 |
| 1:13–1:41 | 73–101 | C6 名场面：空间卡台 3D 翻面 | 头显 W1（投屏给主窗特写） | 凝视卡片至出现高亮 → 捏合（**2 秒内无反应立即按 `Space`**，或手柄点「显示答案」）；翻面后停住，让投屏拍清透视与卡栈 | 「这不是淡入淡出：卡片绕 Y 轴做真实透视翻面，卡后还叠着两张队列卡；翻面之前评级按钮不出现，节奏由学习者掌握。」 |
| 1:41–2:05 | 101–125 | C7 SM-2 评级推进 + 音标治理 | 头显 W1 | 循环 3 次「`Space` 翻面 → 停约 0.2 秒 → 按 `3`（良好）」；到第 4 张 **against** 正面时停 1 秒，让 `/ə'geinst/` 入镜 | 「四个评级直接驱动精确 SM-2，按钮上就是下次间隔。against 的音标里，中央元音 ə 是规范 IPA——我们在解析层治理了西里尔形似音标，2100 张卡全量守卫。」 |
| 2:05–2:27 | 125–147 | C8 双窗口实时同步 | 头显（W1 + W2 同屏） | 点学习页顶栏电脑图标打开 `wordspace_stats_board`；回主卡 `Space`→`3` 再评一张；目光示意副窗数字跳动 | 「第二个 520×720 空间窗口是实时看板，和主窗口共享同一个状态仓库；每评一个词，今日数字、四档分布、7 天柱即时同步。」 |
| 2:27–2:39 | 147–159 | C9 闭环与数据主权快切 | 头显 W1（若 2:34 未到日历则副手切 **P6**） | 手柄点顶栏「结束」→ 确认框点「结束并查看总结」（或 `Esc`→`Enter`）；总结页停留；切「统计」Tab 下滚到 126 格日历 | 「总结页记录通过率与时长；126 格日历是十八周学习轨迹。CSV/Anki 导入预览、九列 CSV 与 JSON 导出走系统文件选择器，零权限。」 |
| 2:39–2:49 | 159–169 | C10 工程质量门禁 | 切 **Slide P7** | 主讲回到演示站姿；副手翻 P7（可选切浏览器到 GitHub 仓库） | 「175 个 JVM 测试全绿，含 19 帧真实 Compose 截图测试和 46 分钟确定性浸泡模拟；spatial-lint strict 74 个文件零告警，CI 每次运行。」 |
| 2:49–2:55 | 169–175 | C11 开源生态复利 | 切 **Slide P8** | 副手翻 P8；主讲可侧手指向大屏仓库地址 | 「代码 Apache-2.0 开源，词库遵循 ECDICT MIT，字体 OFL；它长在 16 个开源 XR 作品共享的工程生态上。」 |
| 2:55–3:00 | 175–180 | C12 收尾金句 | 切回 **Slide P1 宽海报**定格（或停 P8 仓库页） | 主讲面向评委，最后一句放慢；结束后留 5 秒掌声/拍照窗口，不立刻摘机 | 「空间单词卡——在空间里，把单词真正记住。谢谢各位评委！」 |

> 弹性规则：每个节拍预留 3–6 秒缓冲；若开场切屏或操作延误，按 §3.7 压缩。**任何压缩都不得删掉 C6 翻面名场面与 C8 双窗口同步**——这两个是创新 25 与交互 15 最直接的可视证据；C7 的三轮评级可压缩为一轮（保留 `against` 音标帧，音标细节改由 P5 幻灯片承接）；C9 的统计/设置现场滚动可整体改为 P6/P7 图片讲解。

### 1.2 连贯逐字讲稿（带时间锚，可直接排练；全文约 880 字）

> 语速建议 240–260 字/分钟，演示动作处留白；括号内为动作/信号提示，不念。时间锚与 §1.1 行对应，排练时用手机计时卡两遍：第一遍对操作，第二遍对讲稿；正式上场以操作成功为第一优先，讲稿可压缩、不可抢操作。

**[0:00]（Slide P1）** 各位评委老师好，我们是 **空间单词卡 WordSpace**——一款为 PICO Space Pro 原生打造、代码完全开源的空间背词应用。今天的三分钟，我用两条主线汇报：Space Pro 的独有空间能力，和它背后的开源生态。

**[0:08]（切头显投屏 W1）** 请看大屏：这是 PICO Space Pro 头显里正在运行的真实应用，不是录好的视频。主窗口是 PICO Spatial 的 Planar 窗口，默认 1120×680dp；今日页上的连续天数、到期复习、今日新词和错词计数，全部来自这台机器的真实记录。应用已经随包装好 2100 张真实词卡——零权限、不联网、没有账号。

**[0:24]（切 P2）** 我们为什么做它？调研国区商店的同类付费背词产品，三个缺口很明确：没有内置词库，用户得自己找词表导入；没有间隔复习算法，只有节奏砍击；卡片三秒闪过，学习节奏被玩法催赶。WordSpace 的回答是三件事：真实词库、精确的 SM-2 调度、以及一张节奏由学习者掌握的空间卡台。

**[0:39]（切 P3）** 技术上，我们把 PICO Spatial SDK 6.3.4 的独有能力用满：主窗口之外，第二个固定 id 的 WindowContainer 是 520×720 的实时看板；学习卡用 Spatial Compose 的 3D 变换做真实透视翻面；凝视捏合、手柄射线、蓝牙键盘三条输入通道走同一批控制器回调；提交动作接了空间触觉。而所有窗口只共享一个状态流——进程级单例控制器加唯一数据仓库，没有第二个持状态的页面。

**[0:59]（切回 W1，点继续学习，按 R）** 现在进入学习。第一张卡是 CET-4 核心词的第一张：**state**，音标 `/steit/`，词性名词，释义「州；状态；情形」。（TTS 朗读 state）发音调用 Android 系统离线 TextToSpeech，不打包一个音频文件，也不发起任何网络请求；语速三档可调，设备没有英文引擎时只显示「系统语音不可用」，不会崩溃。

**[1:13]（凝视卡片→捏合；不稳则 Space）** 接下来是这台设备才给得出的画面。注视卡片，高亮，捏合——（翻面动画）请看：卡片绕 Y 轴做 180 度真实透视翻面，相机距离 1200dp、320 毫秒，翻面中段有一个 0.982 的呼吸脉冲；主卡后面还叠着两张队列预览卡，缩放、位移、透明度层层退后，形成真实的卡台纵深。翻面之前，四个评级按钮不出现；什么时候看答案，完全由学习者决定。

**[1:41]（Space→3 循环三次）** 背面是四个评级：重来、困难、良好、简单，每个按钮第二行实时显示下次间隔——不到一分钟、十分钟、四天。四个评级对应 SM-2 的 q 值，精确更新难度系数。我们连推三张：might、part，第四张是 **against**——（停帧）请看它的音标 `/ə'geinst/`，这个中央元音是规范 IPA 码点。词库来自开源词典 ECDICT；我们发现早期词表混入了西里尔形似字母，于是在解析收口处写了纯 Kotlin 规范化器，2100 张卡逐张断言、全量守卫，用户导入的词表走同一入口同样生效。

**[2:05]（打开统计窗，再评一张）** 学词的同时打开第二个空间窗口：实时学习看板。今日已评、新词、剩余，本轮四评级分布条，连续天数和近七天柱状图，和主窗口读的是同一个 StateFlow。（再按 Space、3）我再评一张——副窗的数字和分布在同一帧周期内跳动。主卡台加仪表盘，这是只有空间计算才有的学习桌：眼睛不离开卡片，余光就能看到自己的进度。

**[2:27]（结束→总结；切统计日历）** 结束本次会话，总结页给出评级数、通过率、时长、连续天数和下一张到期。统计页还有近 18 周、126 格学习日历热力图，按凌晨四点切分学习日。词表导入支持 CSV、TSV 和 Anki 纯文本，自动检测 UTF-8/GBK 与分隔符、前十行预览；学习数据可以导出为九列 CSV 和完整 JSON——导入导出都走系统文件选择器，Manifest 权限数为零。

**[2:39]（切 P7）** 这一切都有工程门禁守着：核心调度、解析、音标规范化、导出序列化、统计日历都是不依赖 Android 的纯 Kotlin，25 个测试类、175 个用例今天实测全绿，其中 19 个是 Roborazzi 真实 Compose 截图测试，还有一个 46 分钟的确定性浸泡模拟；vendored 的 PICO 空间静态门禁 strict 模式扫描 74 个文件，零错误零警告；CI 每次跑测试、release 构建、lint 和词库行数校验。

**[2:49]（切 P8）** WordSpace 本身以 Apache-2.0 在 GitHub 公开；2100 张词卡派生自 MIT 协议的 ECDICT，许可证全文与上游 SHA 台账随仓；中文字体是 SIL OFL 的 Noto Sans SC；应用内「关于」面板可以直接阅读四份法律文本。它不是孤例：同一公开账号下 16 个开源 XR 作品共享起手模板、物料校验器、空间 lint 与真实渲染管线——这就是开源生态的复利。

**[2:55]（切回 P1 海报）** 我们刻意把它做成一个没有权限、没有网络、没有账号的应用，却把空间交互、学习科学和工程可验证性都做到了参赛版的完整闭环。**空间单词卡——在空间里，把单词真正记住。** 谢谢各位评委！

### 1.3 主讲提词卡（打印 A5，只留关键词）

```
0:00  P1 封面：空间单词卡 WordSpace · 双主线（独有能力 + 开源生态）
0:08  切真机 W1 今日页：「不是视频」；1120×680 Planar；真实计数；2100 卡/零权限
0:24  P2 三缺口：无词库 / 无 SM-2 / 节奏催赶 → 三回答
0:39  P3 架构：双 WindowContainer · 3D 卡台 · 三通道等价 · 一个 StateFlow
0:59  真机：继续学习 → state /steit/ → 按 R 听离线 TTS（无声不纠缠）
1:13  名场面：凝视→高亮→捏合（2 秒无反应按 Space）
        口播关键词：Y 轴真实透视 · 1200dp · 320ms · 0.982 脉冲 · 两张背景卡纵深
1:41  循环 ×3：Space → 停 0.2s → 3（良好）
        state→might→part→against；停帧念 /ə'geinst/；西里尔→IPA · 2100 卡守卫
2:05  顶栏电脑图标开 W2（失败再点一次 / S 键 / P6 图）
        再 Space→3 一张；看板数字即时跳：三数 · 四分布 · 7 天柱
2:27  结束→结束并查看总结（Esc→Enter 兜底）；总结六指标
        统计 Tab 滚 126 格日历（2:34 没到就切 P6）；导入导出/SAF/零权限一句带过
2:39  P7 工程：25 类 175 测全绿 · 19 截图 · 46 分钟 soak 模拟 · lint 74 文件 0 警 · CI
2:49  P8 生态：Apache-2.0 · ECDICT MIT · Noto OFL · 法律面板 · 16 个开源 XR 矩阵
2:55  切 P1 海报金句：在空间里，把单词真正记住 → 谢谢
```

---

## 2. 幻灯片大纲（8 页，每页标题/要点/配图来源）

> 制作规格：16:9，建议 2560×1440 导出 PDF 全屏；视觉沿用应用白瓷液态玻璃令牌——暖纸底 `#FFFDF8/#FAF8F3`、暖墨字 `#23201A`、陶土主色 `#C05F3C`（深陶土 `#A84E2E`）、评级语义色（重来柔红 / 困难琥珀 / 良好近黑 `#303C37` / 简单松绿）；字体用仓库内 SIL OFL 可变字体 `/Users/ln/Developer/Personal/wordspace-xr/tools/fonts/NotoSansSC-VF.ttf`（许可证 `/Users/ln/Developer/Personal/wordspace-xr/tools/fonts/NotoSansSC-OFL.txt`）。每页字少图大，正文 ≥24 pt（投屏可读），每页一个核心句。所有图片路径均已在 2026-12-05 核实存在、尺寸见附录 B。

### P1 · 封面：空间单词卡 WordSpace —— PICO Space Pro 原生开源空间背词

- 核心句：**在空间里，把单词真正记住。**
- 要点条（4 个胶囊）：2100 张离线 ECDICT 词卡；精确 SM-2 间隔复习；真实 3D 空间卡台 + 双窗口看板；零权限 · 全离线 · Apache-2.0 开源。
- 页脚：仓库地址 `github.com/Boulea7/wordspace-xr`；赛事标记「PICO Space Program 决赛路演」；汇报人占位由申报人本人填写，本套件不含个人姓名/联系方式。
- 配图来源（整页主视觉，海报已含真实界面合成与品牌版式，可直接满版或右 2/3 铺图）：
  - `/Users/ln/Developer/Personal/wordspace-xr/store/poster-2560x1440.jpg`（2560×1440 JPG 宽海报；由 `tools/make_store_assets.py` 以 `store/screens/real-study-card-front-zh.png` 真实 Compose 渲染合成）
  - 品牌角标备选：`/Users/ln/Developer/Personal/wordspace-xr/store/icon-1024.jpg`（1024×1024，暖奶油底 + 陶土轨道环/白瓷玻璃卡 + 陶土「词」印章，与 PICO R1001 三层立体图标同源）
- 联动脚本：C1（0:00–0:08）与 C12（2:55–3:00 定格）。
- 设计备注：海报本身已是完整封面，P1 可直接全屏使用，仅叠加「PICO Space Program 决赛路演」小条与汇报人占位；不要在海报上再压大字。

### P2 · 问题：背词产品的三个缺口，空间里的一次重做

- 核心句：**不是缺一个背词 App，而是缺一个「记住记忆节奏」的空间学习台。**
- 要点（左：调研三缺口；右：WordSpace 三回答，均为已实现代码）：
  1. 无内置词库：同类付费品（2026-12-04 国区商店公开页调研口径，见 `README.md`「为什么做 WordSpace」与 `docs/SPEC.md` §3）依赖用户自行找词表导入 → 随 APK 分发 3 个 ECDICT 派生词库共 2100 张卡，首启选词后立即进入第一张卡。
  2. 无复习算法：节奏被砍击玩法催赶、题目闪过 → 精确 SM-2 + Anki 学习步，卡片不自动消失，翻面后才出评级。
  3. 空间能力弱：平面拉伸、多窗口与眼手交互未利用 → 原生 Spatial Compose 卡台 + 第二看板窗口 + 三通道输入。
  4. 信任缺口：闭源、要权限、有账号与收集顾虑 → 零 `<uses-permission>`、无 INTERNET、Apache-2.0、数据本地原子存储。
- 配图来源：
  - 右栏总览图：`/Users/ln/Developer/Personal/wordspace-xr/store/detail-2.jpg`（2560×1440，「选词库 → 学习翻面 → 四档评级」核心三步合成图，主帧为 `real-onboarding-zh.png` + 卡正/背面真实渲染）
  - 证据文档：`/Users/ln/Developer/Personal/wordspace-xr/docs/SPEC.md` §3「调研依据与关键决策」、`/Users/ln/Developer/Personal/wordspace-xr/README.md` 对比表
- 联动脚本：C3（0:24–0:39），讲 15 秒即切 P3；本页不出现任何竞品名称或第三方 IP。
- 设计备注：左栏用三个灰色缺口卡（词表图标/沙漏/闪过卡片），右栏用陶土色三回答卡，箭头汇入底部「空间卡台」缩略图。

### P3 · 技术架构：PICO Space Pro 的独有能力栈，一个状态流

- 核心句：**用满 Spatial SDK 6.3.4 的窗口与输入能力，但全应用只有一个控制器、一个状态仓库。**
- 要点（左：平台能力表；右：状态流图）：
  1. **主窗口 W1**：Manifest 元数据 `pico.spatial.windowcontainer.id=MainPlanarWindow`、`style=1`（Form.Planar）、`defaultsize=1120x680 dp`、`materialbackground=1`；`.platform.LaunchActivity` 继承 `SpatialLaunchActivity`，`launchMode=singleTask`、`configChanges` 全覆盖不重建、`enableOnBackInvokedCallback=true`。
  2. **第二窗口 W2**：固定容器 id `wordspace_stats_board`，`WindowContainerSize(520.dp, 720.dp)` 竖版 Planar 看板（`WordSpaceApp.kt`、`ui/StatsBoardWindow.kt`），可移动/缩放/窗内关闭，反复开关不泄漏。
  3. **空间卡台**：Spatial Compose 3D 变换实现 Y 轴翻面（`ui/CardFlip.kt`、`ui/StudyScreen.kt`：`FLIP_CAMERA_DISTANCE_DP=1200`、320ms、`FLIP_PULSE_AMPLITUDE=0.018`）；`ui/StudyCardStack.kt` 两张 `SessionReadyQueue.peekNextIds` 非破坏预览背景卡（缩放 0.96/0.92、下移 10/20dp、透明 0.90/0.70）。
  4. **三通道等价输入**：系统凝视 hover + 裸手捏合（标准 `clickable`/`Role.Button`/`contentDescription`，不声明眼动/手部权限）、手柄射线扳机、蓝牙键盘 `onStudyKeyEvent`；同一 `StudyController` 意图；`spatial/SpatialHapticFeedback.kt` 分级触觉并关闭 hover 震动。
  5. **单一状态流**：`platform/WordSpaceApplication.kt` 创建进程级 `AppContainer`（唯一 `WordSpaceRepository` + `StudyController.shared`），W1 与 W2 都 collect 同一 `StateFlow<AppData>`；IO 走单线程 Executor，`data/SerializedSaveQueue.kt` 合并写。
  6. **平台基线**：PICO OS 6 / Android 16、compile·min·target SDK 35、PICO Spatial BOM 6.3.4、仅 arm64-v8a、原生库 16 KB ELF 对齐、`useLegacyPackaging=false`；R1001 三层 1024² 立体图标 + SDF 遮罩（Manifest `icon.3d.list`/`icon.sdf.list`）。
- 配图来源：
  - 主图：`/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-today-zh.png`（2240×1360，W1 今日页生产几何真实帧；仓相对 `store/screens/real-today-zh.png`）
  - W2 小卡：`/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-stats-board-zh.png`（1040×1440，520×720dp @2x 精确像素）
  - 代码证据：`/Users/ln/Developer/Personal/wordspace-xr/app/src/main/AndroidManifest.xml`、`app/src/main/kotlin/io/github/boulea7/wordspace/WordSpaceApp.kt`、`platform/LaunchActivity.kt`、`data/AppContainer.kt`、`state/StudyController.kt`
  - 深度笔记：`/Users/ln/Developer/Personal/wordspace-xr/docs/dev/SPATIAL_API_NOTES.md`（含 PICO 分叉 Compose 坐标事实、窗口三机制、触觉/音效接线）
- 联动脚本：C4（0:39–0:59）。
- 设计备注：架构图画两个玻璃窗口（W1 1120×680 横、W2 520×720 竖）与卡台 3D 卡，全部箭头汇入中心陶土色 `StudyController.shared · StateFlow`，下方挂 `Scheduler / Mistakes / DeckParser / IpaNormalizer / Stats / DataExport / Store`；输入层三通道图标并列指向同一控制器。

### P4 · 名场面：一张会真实翻面的空间卡台

- 核心句：**翻面是真实透视与卡栈纵深，不是两张图淡入淡出；节奏控制权在学习者手里。**
- 要点：
  1. 760×470dp 白瓷液态玻璃双面卡（圆角 32dp、`wsGlassSurface` 反光边 + 暖阴影、全工程无黑色实描边）；绕 Y 轴 180°、320ms、`cameraDistance=1200dp` 透视，半程换面，中段 0.982 呼吸脉冲；开启「减少动效」退化为 150ms 淡入。
  2. 卡后两张 upcoming 背景卡来自非破坏性队列预览，形成三层卡台；背景卡对无障碍隐藏。
  3. 正面：词库 chip、长词自动降字号的大词、IPA、64dp 自绘线性喇叭（系统离线 TTS）、翻面提示；全宽「显示答案」CTA 与翻面后四评级 Row 严格等宽（渲染断言左右边距各 112px、宽 2016px @2x）。
  4. 背面：单词+音标、词性标签、按 `；;` 切分的中文义项陶土圆点行；仅当词表含 `example` 列（用户导入）才渲染中英例句与例句发音——内置 ECDICT 词库无例句，按署名与不编造原则不补写。
  5. 防误触：翻面后约 160ms 评级锁（`gradeReadyAtMs` 权威校验）、切卡重置翻面、评级提交带触觉与轻音效、可撤销上一次评级。
- 配图来源：
  - 主图：`/Users/ln/Developer/Personal/wordspace-xr/store/detail-7.jpg`（2560×1440，已登记 vibelab 第 7 张详情图；主帧 `real-study-card-flip-hero-zh.png`，锁定 0.26/46.8° 缓角英雄帧，`state`/`steit` 可读且卡栈同框）
  - 源帧：`/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-study-card-flip-hero-zh.png`（2240×1360）
  - 更戏剧化备选：`/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-study-card-flip-zh.png`（0.38/68.4° 原始钩子帧）
  - 正面/背面证据：`real-study-card-front-zh.png`、`real-study-card-back-zh.png`（同目录）
  - 代码：`app/src/main/kotlin/io/github/boulea7/wordspace/ui/CardFlip.kt`、`ui/StudyScreen.kt`、`ui/StudyCardStack.kt`、`tokens/WordSpaceTokens.kt`
- 联动脚本：C6（1:13–1:41）——演示段大屏保持真机投屏，本页作侧屏/提词页与投屏失败兜底；问答中可切本页。
- 设计备注：本页以大图为主，右侧竖排三条技术标注（1200dp 透视 / 320ms / 双卡栈），底部一行小字「界面帧为真实 Compose JVM 渲染，非 mock」。

### P5 · 学习科学内核：精确 SM-2 × 错词状态机 × 音标码点治理

- 核心句：**空间皮相之下，是一套被 175 个测试锁住的、可核验的记忆调度内核。**
- 要点（三栏）：
  1. **SM-2 精确实现**（`core/Scheduler.kt`、`core/StudyEngine.kt`）：四评级 q=2/3/4/5 → EF=2.18/2.36/2.50/2.60，EF 初值 2.5、下限 1.3；新卡 Anki 式 1m/10m 学习步，毕业 1d/4d 起步并随 EF 增长；每日新词（10/20/30/50，默认 20）与复习（默认 200）限额；按钮间隔预览与调度同一函数，杜绝「显示与实际不符」。
  2. **错词本状态机**（`core/Mistakes.kt`）：一张卡累计两次「重来」自动入本；入本后连续 3 次困难/良好/简单自动移出，期间再评重来则连续计数归零；支持「练习到期错词 / 练习全部错词」，评级仍走同一调度。
  3. **音标治理**（`core/IpaNormalizer.kt`）：把音标中的西里尔/遗留形似字母一对一映射为规范 IPA（`ә` U+04D9→`ə` U+0259、`є` U+0454→`ɛ` U+025B、`ӡ` U+04E1→`ʒ` U+0292、`о` U+043E→`ɔ` U+0254、`а` U+0430→`ɑ` U+0251、`і` U+0456→`i` U+0069，含大写）；在 `DeckParser.mapRow` 唯一收口生效，随包 TSV 源文件不动，内置库与所有导入同效；`IpaNormalizerTest` 逐条映射 + 全 2100 卡解析后无 U+0400–U+04FF 码点断言。
  4. **数据可信**：每次评级的状态变更与 ReviewLog 追加在同一内存事务，再经 tmp+fsync+原子 rename+`.bak` 落盘；`schemaVersion` 迁移框架、损坏隔离与备份恢复；Application `onStop` 强制落盘。
  5. 诚实边界：v1.0 不是完整 Anki——无 FSRS、无 APKG 二进制/媒体导入、无六列手动映射与重复三策略（README 路线图已列）。
- 配图来源：
  - 背面评级行：`/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-study-card-back-zh.png`（2240×1360，四按钮 + 间隔预览 `<1分钟/<1分钟/10分钟/4天` + 键位角标）
  - 错词本：`/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-mistakes-zh.png`（2240×1360，规则文案 + 3 张到期错词 + 双练习入口）
  - 详情图：`/Users/ln/Developer/Personal/wordspace-xr/store/detail-1.jpg`（学习卡与四评级英雄帧）
  - 测试证据：`/Users/ln/Developer/Personal/wordspace-xr/app/src/test/kotlin/io/github/boulea7/wordspace/SchedulerTest.kt`、`MistakesTest.kt`、`IpaNormalizerTest.kt`、`StoreTest.kt`
- 联动脚本：C7（1:41–2:05）；若现场三轮循环压缩为一轮，本页承接 SM-2 与音标细节。
- 设计备注：左栏放 SM-2 公式小卡（`EF' = EF + (0.1 − (5−q)(0.08+(5−q)·0.02))` 与四档 EF 数字），中栏错词状态机画「两次 AGAIN → 入本 → 三次 PASS → 移出」流程，右栏放 `against` 音标前后码点对照。

### P6 · 空间学习台：双窗口同步 + 126 格学习日历

- 核心句：**主卡台负责「学」，独立看板负责「看见自己的成长」——两个空间表面，一个状态源。**
- 要点：
  1. W2 看板（id `wordspace_stats_board`，520×720dp 竖版）：今日已评/新词/剩余三大数字（等宽表格数字 `tnum`）、本轮进度与四评级分布段（语义色 + 文字计数，不仅靠颜色）、连续天数、近 7 天柱状（今日柱陶土高亮）、近 30 天保持率（样本 <20 显示不足态）。
  2. 同步机制：W2 直接 collect `WordSpaceRepository.state`，不持数据副本、不触发写库；评级后 Compose 状态驱动所有已组合窗口同帧重组；固定 id 单例开关，soak 协议要求反复开关 ≥30 次窗口数与 Compose 树无增长。
  3. 统计主页（660dp 居中）：连续天数、累计卡片/评级、评级分布堆叠条、近 7 天柱、**近 18 周 × 7 天 = 126 格日历热力图**（周一开头、04:00 学习日切分、5 档陶土透明度色阶 + 少/多图例 + 月份标签，外层语义节点播报活跃天数与评级总数）、未来 7 天到期预测、词库进度。
  4. 设计决策（SPEC §5.2）：第二窗口选「瞥视型看板」而非单词详情窗——详情已由卡背与卡片详情页承载，看板不与主卡竞争注视，符合伴随窗「平行、不抢焦点」定位。
- 配图来源：
  - 双窗口合成：`/Users/ln/Developer/Personal/wordspace-xr/store/detail-3.jpg`（2560×1440，`real-today-zh.png` + `real-stats-board-zh.png`）
  - 看板原始帧：`/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-stats-board-zh.png`（1040×1440）
  - 日历英雄帧：`/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-stats-calendar-zh.png`（2240×1360）与 `/Users/ln/Developer/Personal/wordspace-xr/store/detail-8.jpg`（2560×1440，126 格日历专帧，仅供 README/路演、不占 vibelab 七图名额）
  - 代码：`ui/StatsBoardWindow.kt`、`ui/StatsScreen.kt`、`ui/components/StudyCalendarHeatmap.kt`、`core/Stats.kt`、`core/Time.kt`
- 联动脚本：C8（2:05–2:27）与 C9 日历段（2:27–2:39）；投屏故障时本页是 C8/C9 的兜底画面。
- 设计备注：左半放双窗同屏图（W1 横窗 + W2 竖窗错落），右半放 126 格日历大图；用一条细箭头从主卡评级动作指向看板数字，标注「同一 StateFlow」。

### P7 · 可信交付：标准格式互操作 × 零权限隐私 × 测试与门禁

- 核心句：**路演里看到的每个效果，仓库里都有测试、门禁和可复现管线在守。**
- 要点（上半：生态互操作与隐私；下半：工程数据卡）：
  1. **导入**：SAF `ACTION_OPEN_DOCUMENT`；CSV/TSV/分号/竖线与 Anki Notes 纯文本；BOM 优先、严格 UTF-8 失败回退 GBK；分隔符自动检测 + 预览屏手动重解析；中英表头别名、引号内换行、`""` 转义、Anki 指令/HTML 剥离；前 10 行预览与总行/可导入/无效/文件内重复/已有重复计数；≤5MB、≤20000 行；单线程解析、主线程回调、提交幂等防连点。
  2. **导出**：SAF `ACTION_CREATE_DOCUMENT`；CSV 九列契约 `word,phonetic,pos,meaning,deck,interval,ease,due,reviews`（RFC4180 转义、CRLF、UTF-8）+ 完整进度 JSON；纯 Kotlin `core.DataExport` 6 例测试（表头契约、经生产 RFC 解析器往返、转义、JSON 往返）。
  3. **隐私**：Manifest 无任何 `<uses-permission>`（仅 `android.hardware.vr.headtracking` 的 `uses-feature required=false`）；合并 APK 无 INTERNET（aapt2 核验）；无网络库/统计/登录；数据仅 `filesDir/wordspace/wordspace.json`，`allowBackup=false`；SAF 仅获用户所选单个 Uri 授权；设置内一键清空。
  4. **无障碍与双语**：`WordSpaceCopy` 中英全键表 + 键对齐测试；三档字号（1.0/1.15/1.3 经 `LocalDensity.fontScale`）、减少透明度（玻璃切实底 + 暖发丝边）、减少动效；所有可点元素 ≥60dp 热区与 contentDescription；键盘可完成完整会话。
  5. **工程门禁数据卡**：25 测试类 / 175 用例 / 0 失败（2026-12-05 XML 实测，含 19 Roborazzi 截图用例与 `SoakSimulationTest` 46 模拟分钟）；spatial-lint strict 74 文件 0 error 0 warning（当日复跑）；CI（`.github/workflows/ci.yml`，JDK 21）跑 `testDebugUnitTest` + `assembleRelease` + lint + `tools/build_decks.py` 行数（1000/800/300）与表头检查；`vibelab_check.py` 27 PASS · 1 WARN · 0 FAIL；产物 debug APK 约 31.3 MiB、release unsigned 约 24.7 MiB，仅 arm64-v8a、16 KB 对齐。
- 配图来源：
  - 导入预览：`/Users/ln/Developer/Personal/wordspace-xr/store/detail-4.jpg` 与 `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-import-preview-zh.png`（2240×1360；真实 CSV 解析：共 14 行/可导入 12/跳过 2/无效 1 与重复计数）
  - 导出入口：`/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-settings-export-zh.png`（2240×1360）
  - 隐私与美术：`/Users/ln/Developer/Personal/wordspace-xr/store/detail-6.jpg`（2560×1440，英文全 UI + 四张信任卡）
  - 法律面板：`/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-legal-index-zh.png`、`real-legal-apache-zh.png`
  - 现场可跑命令（问答后/候场）：`cd /Users/ln/Developer/Personal/wordspace-xr && JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 ANDROID_HOME=$HOME/Library/Android/sdk ./gradlew --offline testDebugUnitTest`；`node tools/spatial-lint/cli.mjs --strict --ignore tools/spatial-lint/test .`
- 联动脚本：C10（2:39–2:49）。
- 设计备注：四个大数字卡 `25 测试类 / 175 用例 / 74 lint 文件 0 警 / 0 权限`，下方一行命令；导入/导出/法律三张小图横排。

### P8 · 开源生态与路线：一个 Apache-2.0 仓库，是 16 个 XR 作品的复利节点

- 核心句：**WordSpace 的每一层都用了合法、可审计的开源资产，同时它自己的工程模式也在生态矩阵里被复用。**
- 要点：
  1. **本仓许可栈**：应用代码 Apache-2.0（`LICENSE`）；内置词库派生自 [ECDICT](https://github.com/skywind3000/ECDICT)（作者 skywind3000 / Linwei，MIT）的 `ecdict.csv`，由 `tools/build_decks.py` 按考试标签与词频筛选生成；MIT 全文在 `third_party/ECDICT/LICENSE`，上游提交、CSV SHA-256、选取规则与复现方法在 `third_party/README.md`，每个 `assets/decks/index.json` 条目标注 `ECDICT (MIT)`；商店/图标字体为 Noto Sans SC（SIL OFL 1.1）；四份法律文本随包在 `app/src/main/assets/legal/` 并由 `LegalAssetsTest` 守卫。
  2. **工具链生态**：提交清单 `vibelab.yaml` 是官方 `@picoxr/pico-release-cli-cn` 同一份底稿；自检用 `Boulea7/vibelab-starter` 的 `tools/vibelab_check.py`；`tools/spatial-lint/` 零依赖 Node 门禁 vendored 自开源 `Boulea7/pico-space-pro-kit`（上游 HEAD `6d19f3c833ddd42cc15f5521264a38e599f27225`，来源/版本/改动见 `tools/spatial-lint/PROVENANCE.md`）。
  3. **物料可复现**：海报/8 张详情图由 `tools/make_store_assets.py`（Pillow + OFL 字体，精确像素体积校验、JPEG 无 EXIF）合成 `:app:recordStoreScreens` 产出的真实 Compose 帧；三层立体图标由 `tools/make_app_icons.py` 同品牌稿生成；不是手绘 mock，也不伪造真机截图。
  4. **矩阵复利**：同一公开账号 `Boulea7` 下 16 个 XR 仓库（WordSpace、FocusSpace、Gaze Repel、CloudBreath、Lamp Letters、SpatialFiles、Meme Museum、TraceSpace、Laser Party、Tracing Table、PhotoSpace、FitCounter、SpatialPuzzle、MusicSpace、OpenStereo、SlideSpace）加 `vibelab-starter` 工具仓，共享单 Application 工程结构、零权限离线口径、确定性 soak 仿真模式、Roborazzi 真实渲染物料管线与中英 parity 测试模式；台账见矩阵仓 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`。
  5. **赛后路线**：在 Space Pro 按 §16.3 完成 30 分钟真机 soak 与 <3 分钟实录、用 2560×1440 真机帧替换商店 JVM 帧；v1.1+ 候选 APKG/Anki 二进制与媒体导入、考研/托福/雅思词库、近 30 天柱状、空间音频与 Volumetric word wall；不做云账号。
- 配图来源：
  - 主视觉：`/Users/ln/Developer/Personal/wordspace-xr/store/square-poster-1024.jpg`（1024×1024 矢量品牌锁版）或 `store/poster-2560x1440.jpg`
  - 法律面板：`/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-legal-index-zh.png`
  - 生态台账：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`
  - 自制生态节点图：中心 `wordspace-xr (Apache-2.0)`，连线 `ECDICT (MIT 词库)`、`Noto Sans SC (OFL 字体)`、`pico-space-pro-kit/spatial-lint (门禁)`、`vibelab-starter (清单校验)` 与外围 15 个兄弟 XR 仓。
- 联动脚本：C11（2:49–2:55）与 C12（切 P1）。
- 设计备注：右下角放仓库 URL 大字与离线生成的二维码（`qrencode` 或幻灯片自带功能，指向 `https://github.com/Boulea7/wordspace-xr`）；生态图节点多但每节点只写名字与许可/角色，不写任何第三方 IP 作品名。

---

## 3. 真机演示步骤与失败兜底（设备没反应时怎么办）

### 3.1 设备、物料与角色清单（赛前一天备齐）

- [ ] PICO Space Pro 一台（主力）：电量 ≥80%，头带与瞳距调好；PICO OS 6、开发者模式已开、`adb devices` 可见。
- [ ] 候选 APK 已安装并启动验证：推荐演示用 debug 包 `/Users/ln/Developer/Personal/wordspace-xr/app/build/outputs/apk/debug/app-debug.apk`（2026-12-04 构建，32,839,160 字节 ≈ 31.3 MiB；安装命令由维护者本人执行：`adb devices && adb install -r /Users/ln/Developer/Personal/wordspace-xr/app/build/outputs/apk/debug/app-debug.apk`）。云端签名 release 包 `app/build/outputs/apk/release/app-release-unsigned.apk`（25,848,621 字节 ≈ 24.7 MiB，2026-12-05 02:16 重建）供提交，路演机用 debug 包即可（包名与行为一致）。
- [ ] **备用 Space Pro 一台（强烈建议）**：提前安装同一 APK、完成同一套重置/引导/设置、充好电、完成一次启动与翻面验证。
- [ ] PICO 手柄一对：电量充足、已配对、射线可见；备用电池/充电线。
- [ ] 物理蓝牙键盘一个（Android 标准 KeyEvent）：提前与头显配对，现场实测 `Space / 1 / 2 / 3 / 4 / R / Esc / S`；或 USB 键盘经 OTG。
- [ ] 演示 Mac：投屏接收端、幻灯片 PDF 与源文件、仓库本地克隆（`git clone https://github.com/Boulea7/wordspace-xr`）或 tarball、备份图片/视频文件夹、Android platform-tools（`adb`）。
- [ ] 备份物料 U 盘：8 页幻灯片 PDF、`store/` 全部海报与 detail-1..8、`store/screens/` 19 帧 PNG、彩排录制的 3 分钟真机视频（见 §3.5 L3）、本套件与 `docs/ROADSHOW.md`/`docs/SOAK_CHECKLIST.md` 的 PDF。
- [ ] 可选导入演示文件：一个含 `example` 列的小 CSV（用于问答或备用节拍展示例句区），例如 `/Users/ln/Developer/Personal/wordspace-xr/roadshow-backup/wordspace-demo.csv`（内容见 §3.3 步骤 16；赛前 `adb push` 到 `/sdcard/Download/` 或用 U 盘/蓝牙传到头显）。
- [ ] 音频：头显媒体音量调到 70%–80%；TTS 英文发音在彩排时确认评委席可闻（必要时外接小音箱，注意延迟）。
- [ ] 网络：演示 Mac 可联网（仅可选 GitHub 现场页）；**应用飞行模式也能全流程**，赛前开飞行模式验证一次。
- [ ] 计时：副手计时器设 150 秒（剩 30 秒举牌）与 170 秒（剩 10 秒）提醒。

### 3.2 演示前准备时间表（评委入场前完成，不计入 3 分钟）

**T-40 分钟（安装与启动）**

1. 主力机 `adb devices` 确认在线；安装候选 debug APK；头显应用列表点「空间单词卡」启动一次，确认主窗口 `MainPlanarWindow`（1120×680dp）渲染「今日」页、冷启动到可交互约数秒（冷启动有短暂「加载中…」）。
2. 备用机同样安装、启动、走一遍。

**T-25 分钟（数据复位与设置，保证从干净第一张卡开始）**

1. 进「设置 → 数据与隐私 → 清空全部数据」，确认对话框选「全部清空」；应用原子重建并重新种子 2100 张内置卡、回到首启三屏引导。
2. 完成引导：第 1 屏默认选中「CET-4 核心词」（陶土对勾），点「下一步」；第 2 屏默认「20 个 · 推荐」（动态估算约 7 分钟），点「下一步」；第 3 屏点「开始今日学习」——应用直接进入第一张卡 `state`（`StudyController.completeOnboarding → startTodaySession`）。
3. 此时若想停在「今日」首屏而非会话内：点顶栏「结束」→「结束并查看总结」→ 总结页点「返回今日」（零评级总结也可正常返回）；或由副手 `adb shell am force-stop io.github.boulea7.wordspace` 后从启动器重新打开——引导已完成，重启落在「今日」页。
4. 「设置 → 发音」点「测试发音」，确认系统 TTS 朗读英文；无声则检查头显系统文字转语音引擎与媒体音量（不是通话音量）。
5. 设置保持：语言「简体中文」、字号「标准（1.0×）」、「减少动效」**关闭**（否则翻面退化为 150ms 淡入，名场面效果打折）、「减少透明度」关闭、自动朗读可开（进卡会读一次 `state`，与 C5 的 `R` 重复无妨；若担心开场叠音，可关自动朗读、C5 手动按 `R`）。
6. 配对蓝牙键盘并实测键位；手柄电量与射线确认。

**T-15 分钟（全脚本彩排两遍）**

1. 第一遍走主路径（凝视+捏合 / 手柄）：从今日 CTA 进入，`R` 发音，凝视卡片高亮捏合翻面，`3` 评级，循环到 `against`，开 W2 核对同步，结束看总结，切统计看日历。
2. 第二遍走键盘降级路径：`Space` 翻面、`1–4` 评级（注意翻面后约 160ms 锁，`Space` 后留 0.2 秒）、`R`、`Esc`、会话外 `S` 开关看板。
3. 投屏到评委大屏，确认分辨率、音频、幻灯片切屏信号；用秒表完整走一遍 §1 脚本，记录每节拍实际耗时并校准时间码。
4. （可选）若要在问答展示错词本：彩排会话里对同一张卡两次按 `1`（重来）使其入本；注意 T-25 的清空会抹掉预置，若要保留需在复位后重新制造且不再清空。

**T-5 分钟（最终状态）**

1. 主力机停在「今日」页干净首屏（计数为真实零/少量彩排值均可，口播统一说「本机真实记录」）；W2 已关闭；无确认框/导入向导/设置面板残留。
2. 头显与手柄电量再确认；开系统免打扰、关闭无关通知与系统更新弹窗；演示 Mac 关闭通知与屏保。
3. 副手打开幻灯片 P1 与头显投屏信号；备份包（视频/PDF/图片/仓库克隆/U 盘）就位；`adb devices` 可见主力机。
4. 主讲熟悉 §1.3 提词卡与 §4 十个回答的结论句；戴机等候，不提前操作。

### 3.3 正式演示步骤卡（与 §1 节拍一一对应；主路径凝视+捏合/手柄，等价输入已源码核对）

> 应用内所有可点元素都是标准 Compose `clickable` / `WsButton(onClick=…)`（`ui/components/UiKit.kt`），在 PICO Spatial 宿主中由凝视高亮+捏合或手柄射线+扳机触发；提交动作带刻意触觉（`spatial/SpatialHapticFeedback.kt`：翻面 18ms 轻脉冲、评级 14ms、重来/清空 28ms 强脉冲），hover/press 震动被 `ZeroHoverBuzzHapticConfiguration` 显式关闭，射线扫过控件没有马达噪音。

| 步骤 | 时间预算 | 操作（主路径） | 预期画面/反馈 | 等价输入与代码依据 |
| --- | --- | --- | --- | --- |
| S1 开场 | 0:00–0:08 | P1 海报全屏；主讲站定 | 宽海报主视觉 + 产品名 + 仓库页脚 | 副手控制电脑 |
| S2 首屏 | 0:08–0:24 | 副手切头显投屏；主讲视线扫今日页 | W1 1120×680dp 白瓷玻璃：「今日」、连续学习面板、三计数块、陶土「继续学习（剩余 20 张）」全宽 CTA、底部「准备就绪」胶囊 | `ui/TodayScreen.kt`、`core/Stats.kt`；冷启动入口 `platform/WordSpaceApplication.kt`、`WordSpaceApp.kt` |
| S3 问题段 | 0:24–0:39 | 副手切 P2 再切 P3 | 幻灯片；头显内 W1 保持 | — |
| S4 进入会话 | 0:59–1:05 | 手柄射线指向「继续学习」扣扳机（或凝视捏合） | 进入学习页，顶栏 `学习 0 / 20`、撤销（禁用态）、详情、统计窗、语言、「结束」 | 键盘在今日页无启动键，用手柄/凝视；`state/StudyController.kt#startTodaySession`、`ui/StudyScreen.kt` |
| S5 第一张卡与发音 | 1:05–1:13 | 看卡正面；左手按键盘 `R`（或射线点 64dp 喇叭钮） | 760dp 玻璃卡：CET-4 chip、大词 `state`、`/steit/`、线性喇叭、翻面提示；系统 TTS 朗读 "state"（默认自动朗读时进卡已读一次） | `speech/SpeechPlayer.kt`、`StudyController.speakCurrentWord`；TTS 不可用显示 `tts_unavailable` 不崩溃 |
| S6 空间翻面 | 1:13–1:25 | 凝视卡片至高亮 → 捏合；**2 秒无反应改按 `Space`**（或手柄点整卡/「显示答案」） | 卡片 Y 轴透视翻面 320ms、中段 0.982 脉冲；卡后两张背景卡（0.96/0.92 缩放、10/20dp 位移、0.90/0.70 透明）；背面 `state /steit/`、`n.`、「州；状态；情形」与四评级按钮（间隔预览 `<1分钟/<1分钟/10分钟/4天`、键位角标 1–4） | `ui/CardFlip.kt`、`ui/StudyScreen.kt#StudyCardArea/CardBack`、`ui/StudyCardStack.kt`；键盘 `StudyScreen.kt#onStudyKeyEvent` `KEYCODE_SPACE` |
| S7 评级推进 | 1:41–2:05 | 循环 3 次：`Space` → 停 0.2s → `3`；到 `against` 停帧 | 进度 `1/20→2/20→3/20`；卡片依次 state（评后切 might `/mait/`）、part `/pɑ:t/`、against `/ə'geinst/`（`ə` U+0259 正确）；每次评级有触觉+轻音效并落盘 | `StudyController.grade`、`core/StudyEngine.kt`、`core/Scheduler.kt`、`core/IpaNormalizer.kt`；`KEYCODE_3→gradeKey`，160ms 锁 `gradeReadyAtMs` |
| S8 双窗口 | 2:05–2:27 | 点顶栏电脑图标开 W2；回主卡 `Space`→`3` 再评一张 | 独立 520×720dp 竖版 `wordspace_stats_board`：今日三数、本轮进度与四分布条、连续天数、近 7 天柱；再评级后数字/分布即时变化 | `WordSpaceRoot.kt#WordSpaceActions.openStatsBoard`、`WordSpaceApp.kt`、`ui/StatsBoardWindow.kt`、`data/AppContainer.kt`；会话外 `S` 键（`ui/ScreenScaffold.kt`） |
| S9 结束与总结 | 2:27–2:33 | 手柄点「结束」→ 确认框点「结束并查看总结」；键盘路径 `Esc` 开确认 → `Tab`/方向移焦 → `Enter`（或再按 `Esc` 关确认） | 总结页：已评级数、新学/复习、重来、通过率、时长 `mm:ss`、连续天数、下一张到期；按钮「返回今日 / 查看统计」 | `StudyController.requestEndSession/finishSession`、`ui/components/UiKit.kt#ConfirmOverlay`、`platform/LaunchActivity.kt` `OnBackInvokedCallback` |
| S10 统计日历 | 2:33–2:39 | 切「统计」Tab，射线在页面内上下拖动（或键盘 `Tab` 聚焦后方向键/PageDown）滚到日历 | 126 格热力图（演示当天主要当日格有真实着色，结构与五档色阶完整；饱满样态见 `real-stats-calendar-zh.png`）、图例、月份标签 | `ui/StatsScreen.kt`、`ui/components/StudyCalendarHeatmap.kt`、`core/Stats.kt`、`core/Time.kt`（04:00 切日） |
| S11 工程/生态幻灯片 | 2:39–2:55 | 副手切 P7→P8；可选切演示 Mac 浏览器到 GitHub 仓库或本地克隆 README | 数据卡与生态节点图；仓库页展示 LICENSE、README、`app/src/test` | 副手操作电脑；主讲不操作头显 |
| S12 收尾 | 2:55–3:00 | 副手切 P1 海报定格；主讲面向评委说金句 | 宽海报主视觉 | — |
| 备用 S13 导入演示（问答/候场） | 可选 | 「词库」Tab →「导入词表」→ 系统文件选择器选 `wordspace-demo.csv` → 预览屏看检测与计数 → 命名 →「创建词库」 | 预览：格式 CSV、UTF-8、逗号、共 N 行/可导入/无效/重复计数；导入后词库页出现 `imp-*` 库；学习含 `example` 列的卡时背面出现中英例句与例句发音 | `ui/ImportScreen.kt`、`core/DeckParser.kt`、`core/ImportPlanner.kt`、`import/ImportService.kt`；SAF `ACTION_OPEN_DOCUMENT` |
| 备用 S14 导出演示（可选，建议只到系统面板） | 可选 | 设置 → 数据与隐私 →「导出学习数据（CSV）」 | 拉起 SAF「创建文档」面板（MIME `text/csv`，建议名 `wordspace-words-yyyyMMdd.csv`）；现场可取消，或选位置保存后底部胶囊「学习数据 CSV 已导出」 | `platform/LaunchActivity.kt` CreateDocument launcher、`export/ExportService.kt`、`core/DataExport.kt`；`real-settings-export-zh.png` |
| 备用 S15 法律面板 | 问答可展示 | 设置 → 关于 →「开源许可 · 隐私 · 署名」 | 索引页四份文本行 +「在 GitHub 查看源代码」；可进 Apache-2.0/ECDICT MIT/Noto OFL/隐私 | `ui/LegalScreen.kt`、`app/src/main/assets/legal/`、`LegalAssetsTest` |

**可选导入演示 CSV（赛前存为 `roadshow-backup/wordspace-demo.csv`，UTF-8；含例句列以展示内置库没有的例句区）：**

```csv
word,phonetic,pos,meaning,example
serendipity,/ˌserənˈdɪpəti/,n.,意外发现美好事物的运气；机缘巧合,"Finding this little library was pure serendipity."
resilient,/rɪˈzɪliənt/,adj.,有韧性的；能迅速恢复的,"She stayed resilient after the failed rehearsal."
curiosity,/ˌkjʊəriˈɒsəti/,n.,好奇心；求知欲,"Curiosity is the engine of every good learner."
```

### 3.4 失败兜底总矩阵（按症状分级，先保演示不中断）

**通用原则**：任何异常先由主讲用一句话稳住节奏（「现场输入受佩戴和环境光影响，我们正好展示三条等价通道」），副手在台下 10 秒内处置；**不要让主讲在台上反复摘戴头显或长时间沉默**。TTS、音效、触觉调用均有 `runCatching`/try-catch 兜底，音频/触觉失败不影响翻面、评级、计数与落盘。

| # | 症状 | 0–10 秒处置（台上可见动作） | 降级路径 | 配套话术 |
| --- | --- | --- | --- | --- |
| F1 | 注视无高亮 / 捏合无响应 | 重新戴好、确认瞳距与 proximity；视线落在卡片中心停留约 1 秒（热区 ≥60dp，整张卡可点） | 立即换**手柄射线+扳机**（标准 Compose 点击链，与捏合同回调）；手柄也不行则副手/主讲用**蓝牙键盘**：`Space` 翻面、`1–4` 评级，可完成全部主流程 | 「眼动受佩戴和现场光照影响，我们从第一天就准备了手柄和键盘的等价通道。」 |
| F2 | 手柄断连 / 无射线 / 扳机无效 | 看手柄灯、按 Home 唤醒；副手检查蓝牙与电量 | 直接物理键盘；或请场务递赛前配对好的备用手柄 | 「手柄是备用通道之一，键盘调用的是同一个控制器。」 |
| F3 | 蓝牙键盘无反应 | 确认键盘已唤醒/已配对、电量；换备用键盘或 OTG | 回到手柄；两者皆无则用眼手重试并只操作大目标（整卡、全宽 CTA、评级大按钮） | （不解释技术细节，继续演示） |
| F4 | 听不到 TTS 发音 | 副手检查头显媒体音量（非通话音量）；设置→发音→测试发音；确认系统 TTS 引擎存在 | 不按 `R` 或改用手柄点喇叭一次；无声也继续——单词/音标/释义完整可见，TTS 失败有状态提示不崩溃 | 「发音走系统离线引擎；即使音频通道异常，卡片内容与学习闭环完全不受影响。」 |
| F5 | 大屏无投屏 / 卡顿 / 信号丢失 | 副手重连投屏、换线、切无线/有线；把演示 Mac 信号切到幻灯片 PDF | 大屏先放 P1/P4/P6/P7/P8 与 `store/detail-1..8.jpg` 轮播；主讲继续戴机操作（评委可看头显或事后看实录）；有第二块屏立即切 | 「投屏信号有点波动，我们先看幻灯片里的真实界面渲染帧，真机操作不停。」 |
| F6 | W2 看板打不开 / 飞出视野 / 找不到 | 再点一次顶栏电脑图标（固定 id 单例，重复打开安全）；会话外可按 `S`；`Esc`/手柄 B 先关闭复位 | 用系统窗口管理把 W2 移回视野；仍不行则跳过现场开窗，切 P6（`store/detail-3.jpg` + `real-stats-board-zh.png`）讲解同步机制 | 「看板是固定 id 单例，我们关掉重开；它和主窗共享状态，同步关系在这张真实渲染帧里完整可见。」 |
| F7 | 弹层挡住快捷键（结束确认/导入向导/清空确认） | 这是预期行为：模态打开时学习页数字键/空格交给最上层弹层 | `Esc` 关闭确认框；确认操作用 `Tab` 移到主按钮后 `Enter`，或手柄点击 | （无需话术，自然操作） |
| F8 | 按 `3` 评级被忽略 / 卡片没切 | 翻面后约 160ms 评级锁（设计内防误触）；若 `Space` 后立刻按数字可能被锁 | 停 0.2 秒再按一次 `3`；或手柄点「良好」按钮 | 可主动解说：「翻面后有 160 毫秒防误触锁，防止连点评错级。」 |
| F9 | 应用卡死 / 黑屏 / 无响应（头显正常） | 副手在演示 Mac 执行（维护者本人）：`adb devices` → `adb shell am force-stop io.github.boulea7.wordspace` → `adb shell am start -n io.github.boulea7.wordspace/.platform.LaunchActivity` | 重启后引导不重复、已落盘进度保留（逐评级原子写）；从今日页重新点「继续学习」，队列按最新 due 重建，第一张仍是 `state`（未评级的新卡）；60 秒内不能恢复则切 §3.5 L2 备份包 | 「应用现场重启，学习数据在本地原子存储里；我们用彩排实录继续，恢复后可以现场补演示。」 |
| F10 | 头显整机没反应（黑屏/不亮/按键无响应） | 见 §3.5 专项流程 | 强制重启 → 备用机 → 备份视频三级 | 见 §3.5 话术 |
| F11 | 系统弹窗 / 更新提示 / 来电 / 低电 / 过热 | 副手用 adb 或头显内关闭弹窗、开免打扰；接电源或换备用机 | 跳过受影响单个节拍，按 §3.7 弹性压缩 | （自然带过） |
| F12 | 评委要求现场改语言/导入/导出/清空 | 语言可当场切（顶栏 Globe 或设置，即时重组）；导出可现场点到 SAF 面板；导入用 §3.3 S13 预置 CSV；**不要现场「清空全部数据」**（会删掉复位后的干净状态且需重走引导） | 清空操作留到问答后或赛后；用 `real-*` 帧说明数据管理 | 「清空有二次确认，我们不在路演现场删除数据；赛后欢迎各位在自己的设备上完整验证。」 |

### 3.5 「设备没反应」专项处置（任务点名场景）

按响应时间分三级，每级都有明确负责人和话术，**总目标：90 秒内让评委重新看到内容**。

**L0 · 30 秒自检（主讲+副手，不摘机或快速摘机）**

1. 按一下头显电源键，看屏幕是否点亮、是否有 PICO 休眠/开机画面；确认头带 proximity 传感器未被遮挡（部分机型摘下即息屏，重新戴好即亮）。
2. 副手看演示 Mac 投屏工具是否仍连接、`adb devices` 是否列出设备。
3. 头显亮着但 WordSpace 无响应 → 走 F9（应用级重启，约 10–20 秒）。
4. 头显停在系统启动器/加载界面 → 从应用列表重新点「空间单词卡」；或副手执行 `adb shell am start -n io.github.boulea7.wordspace/.platform.LaunchActivity`。

**L1 · 头显整机无响应（约 60–90 秒）**

1. 长按电源键 **10–15 秒**强制关机，再按电源键重启 PICO OS（现场重启通常 1–2 分钟）；副手同时把大屏切到 P2/P4/P6/P7/P8 幻灯片与 `store/detail-1..8.jpg` 图片轮播，主讲用口述继续讲技术架构与开源生态，不停场。
2. 重启后主力机恢复：重新启动 WordSpace（引导完成标记与设置持久化，落在今日页），从 C5 或 C8 继续；时间不够走 §3.7 压缩版（保留翻面 + 双窗口图片讲解 + 开源金句）。
3. 主力机重启后仍异常：**立即换备用 Space Pro**（T-40 已装好同 APK、同复位状态），场务/副手 30 秒内递上并戴好；备用机投屏切到同一信号。

**L2 · 双机均不可用或现场无法恢复（约 0 秒切换，不等待）**

启动 **L3 备份包**（赛前必须备好）：

1. 大屏播放**赛前彩排录制的 3 分钟真机实录**（按 `docs/SPEC.md` §16 与赛事 shotlist 录制：钩子帧双面卡 → 核心三步 → 双窗口同步 → 导入预览 → 统计/设置 → 空间翻面英雄帧；MP4 1080p/1440p），主讲按 §1 脚本同步口述；明确告知评委这是赛前在同一型号 Space Pro 上录制的彩排实录而非实时画面（诚实口径，不冒充直播）。注意：仓库 `vibelab.yaml` 当前 `videos: []`，仓内没有现成视频，**这段视频必须在彩排时自行录制**。
2. 视频也无法播放：全屏轮播 `/Users/ln/Developer/Personal/wordspace-xr/store/detail-1.jpg` … `detail-8.jpg` 与 `store/screens/real-*.png`（19 帧真实 Compose 渲染），主讲按 P1–P8 大纲讲；副手同时打开 GitHub 仓库页或本地克隆展示代码、测试与 CI。
3. L2 标准话术：「现场设备遇到硬件级问题，我们不赌运气。这是我们赛前在同一台 PICO Space Pro 上录制的完整实录，以及公开仓库里可复现的全部证据；设备恢复后，我们非常乐意在问答环节为各位现场翻卡、评级、打开统计窗。」

**L3 · 备份包清单（演示电脑本地 + U 盘双份，建议目录 `roadshow-backup/`）**

- `wordspace-live-3min.mp4`（彩排真机实录，赛前务必录制）
- `slides-wordspace-tech.pdf`（本套件 §2 的 8 页导出）与幻灯片源文件
- `store/`：`poster-2560x1440.jpg`、`square-poster-1024.jpg`、`icon-1024.jpg`、`detail-1.jpg`…`detail-8.jpg`
- `screens/`：`real-*.png` 19 张（重点：`real-today-zh.png`、`real-study-card-front-zh.png`、`real-study-card-back-zh.png`、`real-study-card-flip-hero-zh.png`、`real-stats-board-zh.png`、`real-stats-calendar-zh.png`、`real-import-preview-zh.png`、`real-settings-export-zh.png`、`real-mistakes-zh.png`、`real-onboarding-zh.png`、`real-study-summary-zh.png`、`real-legal-index-zh.png`）
- `wordspace-demo.csv`（§3.3 例句演示文件）
- `repo/`：`git clone https://github.com/Boulea7/wordspace-xr` 离线副本或 tarball（含 README、LICENSE、docs、app/src/test 与 test-results XML）
- 本文件 `wordspace-xr-tech.md` 与源仓 `docs/ROADSHOW.md`、`docs/SOAK_CHECKLIST.md` 的 PDF/打印件。

### 3.6 已核对键位速查（源码事实，可打印给副手）

| 操作 | 凝视/手柄主路径 | 物理键盘 | 代码位置 |
| --- | --- | --- | --- |
| 启动/进入学习 | 今日页「继续学习」CTA `clickable` | 今日页无全局启动键（用手柄/凝视点 CTA） | `ui/TodayScreen.kt`、`state/StudyController.kt#startTodaySession` |
| 翻面（正面↔背面） | 注视卡片+捏合 / 射线点卡片或「显示答案」 | `Space` 或 `Enter`（`onPreviewKeyEvent` 消费 Space 并触发同一 `flipCard`；忽略长按重复） | `ui/StudyScreen.kt` `KEYCODE_SPACE/ENTER` |
| 评级：重来/困难/良好/简单 | 注视评级钮+捏合 / 射线+扳机 | `1` / `2` / `3` / `4`（须已翻面且过 160ms 锁；模态打开时不触发） | `StudyScreen.kt` `KEYCODE_1..4 → gradeKey`；`StudyController.grade` |
| 重播发音 | 喇叭钮捏合/扳机 | `R` | `StudyScreen.kt` `KEYCODE_R` → `speakCurrentWord` |
| 返回/关确认/退出链 | 手柄 B/Y、系统返回手势 → `OnBackInvokedCallback` | `Esc` → `StudyController.handleBack()` 统一优先级链 | `platform/LaunchActivity.kt` |
| 打开/关闭统计看板 | 顶栏电脑图标 | `S`（仅会话外五个 Tab 页生效，`TabScreenScaffold`；会话内用顶栏图标） | `ui/ScreenScaffold.kt` `KEYCODE_S`、`WordSpaceRoot.kt` |
| 焦点遍历/激活 | 射线 hover | `Tab` 移动焦点、`Enter` 激活；禁用图标钮已移出焦点环（`focusProperties { canFocus=false }`） | Compose 焦点系统；`ui/components/UiKit.kt` |
| 确认框主按钮 | 手柄点击 | `Tab` 移焦 → `Enter`；`Esc` 关闭确认 | `ui/components/UiKit.kt#ConfirmOverlay` |

返回优先级链（`StudyController.handleBack`，与屏幕返回、手柄 B、键盘 Esc 同一条）：确认框 → 单词详情窗 → 导入向导 → 引导 → 总结/空态 → 会话结束确认 → 子路由（卡片详情→词库详情→词库列表）→ 非今日 Tab → 根（退出）。

> 键盘事件能否路由到独立 W2 窗口仍待 Space Pro 真机核验（README 已诚实标注），因此 W2 的打开/关闭主路径用凝视/手柄与顶栏图标，键盘 `S/Esc` 作为 W1 侧兜底。

### 3.7 时间压缩预案（若开场延误或现场限时收紧）

| 可用时长 | 保留 | 可砍 |
| --- | --- | --- |
| 180 秒（标准） | 全部 C1–C12 | — |
| 150 秒 | C1 压到 5 秒；C3 只留三缺口一句；C4 架构只讲「双窗+三通道+一个状态流」；C9 日历改为 P6 图；C10/C11 各压到 8 秒 | C2 扫屏细节、C5 自动发音（保留 R 一次）、C9 现场滚动、P8 矩阵枚举 |
| 120 秒 | C1+C2（12s）→ C4 架构一句（10s）→ C5 发音（8s）→ **C6 翻面名场面（22s）** → C7 一轮 Space→3 到 against 音标（18s）→ **C8 双窗口+再评一张（20s）** → C10 工程三句（12s）→ C11 生态两句（8s）→ C12 金句（5s） | C3 问题段（并入 C1 口播）、C9 总结/日历现场操作（用 P6/P7 帧）、幻灯片 P2/P5 停留 |
| 90 秒（极端） | 翻面名场面 25s + 评级/音标 15s + 双窗口同步 18s + 开源与测试金句 17s + 开场/收尾 15s | 所有幻灯片切屏，全程头显投屏；问题与架构用口播 |

> 压缩版中若来不及走三轮评级，至少完成「翻面 state → 良好 → 到 might/part 之一」并口播 `against` 音标治理（配合 P5 截图）；双窗口节拍不可砍——它是赛事多窗口要求最可验证的演示。

---

## 4. 评委 10 个刁钻问题与回答

> 回答口径：先给结论（10–20 秒），再给证据（仓库路径/测试/现场动作），最后主动交代边界。所有数字与 §0、§2、§3、附录 A 一致；不夸大真机验证状态，不使用任何第三方 IP 名称。

### Q1（PICO 独有性/壁垒）背单词在手机上有一大堆 App。去掉 PICO Spatial SDK，WordSpace 还剩什么？Space Pro 的独有能力你们到底用了哪几个？

**答**：去掉平台层，剩下的是不依赖 Android 的纯 Kotlin 领域内核——`Scheduler`、`Mistakes`、`Stats`、`DeckParser`、`IpaNormalizer`、`DataExport`、`Store` 都是注入时钟、无框架依赖、被 175 个测试锁定的纯逻辑，这是可迁移的资产；但这个作品的完整体验恰恰成立在平台能力的组合上。我们实际用到的 PICO Space Pro / PICO OS 6 独有能力有六块，全部有代码：① Spatial SDK BOM 6.3.4 的 Spatial Compose 与 PICO 设计组件，主窗口是 Manifest 声明的 `MainPlanarWindow`（Planar 形态、1120×680dp、系统材质背景）；② 第二个 `WindowContainer`，固定 id `wordspace_stats_board`、520×720dp 竖版看板，与主窗同屏共存、可移动缩放；③ Spatial Compose 的 3D 变换做真实 Y 轴透视翻面与卡栈纵深，这是手机 2D 动画给不出的空间感；④ 系统空间输入链提供的凝视高亮 + 裸手捏合，以及手柄射线/扳机，应用侧只挂标准 `clickable`；⑤ PICO Spatial 触觉端口的分级短脉冲（翻面 18ms、评级 14ms、强操作 28ms），不走 Android Vibrator、不需要权限；⑥ PXRC-Package-R1001 要求的三层 1024² 立体图标加 SDF 遮罩，以及 PICO OS 6 / Android 16、SDK 35、arm64、16 KB 页对齐的原生包基线。壁垒不是某一个 API，而是「空间卡台交互 × 双窗状态架构 × 三通道等价输入 × 可测试内核 × 开源可审计」的完整组合；评委今天看到的真机操作就是这套组合的实时运行。

### Q2（真机证据与现场风险）你们商店图和幻灯片里的界面都标注是 JVM 渲染帧、不是头显截图；175 个测试也都是 JVM 单测。这些能证明在 Space Pro 上 90 帧、不崩溃吗？如果现场演示设备没反应怎么办？

**答**：我们严格区分三类证据，不混为一谈。第一类，`store/screens/real-*.png` 是 Roborazzi + Robolectric 在 JVM 上渲染的**真实 Compose 界面树**，走生产代码里同一个 `StudyScreen`/`StatsBoardWindow`，喂随包真实 2100 卡和生产控制器状态，PNG 尺寸从 IHDR 断言（主窗 2240×1360 = 1120×680dp @2x，看板 1040×1440 = 520×720dp @2x）；它证明界面代码、几何、文案、状态正确，但不证明设备帧率与输入链。第二类，JVM 测试证明逻辑：SM-2 数值表、错词状态机、解析编码、音标映射、CSV 往返、原子存储、i18n 键对齐、法律资产，以及 46 分钟假时钟 soak 模拟的状态不变量。第三类，真机证据是赛前必须完成的书面协议：`docs/SOAK_CHECKLIST.md` 规定 30 分钟、每 5 分钟 `meminfo/logcat/gfxinfo` 采样、0 崩溃 0 ANR、PSS 稳态增长 <20%、学习稳态 ≥72fps（目标 90）、看板开关 ≥30 次窗口数恒定，并产出 `docs/QA/SOAK-*.md`；这项任务在 README「真机验收状态」里如实列为待完成，我们不虚构报告。今天路演本身就是真机实时演示。现场风险我们有四级处置（§3.5）：输入不灵 10 秒内切手柄/键盘等价通道；应用异常用 `adb force-stop` 重启，逐评级原子落盘不丢；整机故障强制重启或换备用机；双机不可用播放赛前彩排真机实录加全部仓库证据。我们不会把 JVM 结果冒充真机结论，也不会让演示赌单一设备。

### Q3（眼动/捏合真实性）PICO Space Pro 主打眼动和手势，你们到底有没有用眼动追踪？为什么 `vibelab.yaml` 的 features 只勾了 `controller_support`？现场凝视捏合不灵算不算事故？

**答**：要区分「系统空间输入」和「眼动追踪数据能力」。我们的凝视高亮与捏合是 PICO Spatial 标准控件经系统运行时提供的：视线停留触发系统 hover 与指示，裸手捏合触发标准 `onClick`；应用 Manifest 没有声明 `EYE_TRACKING`/`HAND_TRACKING`/`SPATIAL_DATA` 任何敏感权限，代码不读取眼动坐标或手部关节，只在注释里记录了启用 SensePack 时才需要的权限说明。因此提交特性标签保守地只如实声明 `controller_support`（手柄），是否加勾视线/手势以提交当天真机输入矩阵结果为准——这是刻意的诚实口径，不虚标能力。工程上我们把交互做成三通道完全等价：凝视捏合、手柄射线扳机、蓝牙键盘（Space/1–4/R/Esc/S）调用同一个 `StudyController` 意图与同一个 `flipCard`/`grade` 回调，连触觉都走同一提交路径；所有控件是 ≥60dp 热区、带 `Role.Button` 和完整 `contentDescription` 的标准焦点目标，翻面后还有 160ms 防误触锁。眼动捏合成功率受佩戴、瞳距、环境光影响是行业常识，所以路演脚本把键盘作为最稳兜底、手柄作为主兜底，runbook F1–F3 写了 10 秒切换流程。对评委来说，「眼手不灵时不中断、功能一个不缺、10 秒内换通道」本身就是交互完成度和工程成熟度的证明；我们也会在赛前按 SPEC §17-I 完成裸手全流程验收并回填。

### Q4（多窗口架构）两个窗口是两个 Activity 吗？W1 和 W2 怎么同步？W2 反复开关几十次会不会泄漏窗口或状态？键盘能操作第二个窗口吗？

**答**：整个应用只有一个 `LaunchActivity`（`launchMode=singleTask`，`configChanges` 覆盖屏幕/密度/键盘等全部变化，配置改变不重建）；W1 是 Manifest 声明的 `MainPlanarWindow` 窗口容器，W2 是 Spatial SDK 的 `WindowContainer`（固定 id `wordspace_stats_board`，520×720dp），不是新 Activity，也没有第二个数据仓库。状态架构上，`WordSpaceApplication` 创建进程级 `AppContainer`，持有唯一 `WordSpaceRepository`（唯一 `StateFlow<AppData>`、唯一 IO 串行队列）和进程级 `StudyController.shared`；W1 的五个 Tab/学习会话与 W2 看板都只 collect 同一状态、只发意图，代码里不存在第二个持有计数/调度的 Composable 或单例。每次评级在同一内存事务里更新卡片 SRS 与追加 ReviewLog，状态流发射后所有已组合窗口同帧重组，所以看板的今日三数、四评级分布、7 天柱与主窗严格一致——这是有截图测试 `real-stats-board-zh.png` 渲染同一内容树佐证的。W2 用固定 id 单例打开/关闭，禁止在点击回调里 new 容器；SPEC §16.1 与 soak 协议要求反复开关 ≥30 次后 `dumpsys window`/`dumpsys activity` 中窗口与 Activity 数恒定、Compose 树无增长，TTS 也是 applicationContext 级单例、只初始化一次。诚实的边界：物理键盘事件路由到独立 W2 窗口的行为还待真机核验，所以 W2 的开关主路径是顶栏图标/凝视/手柄，键盘 `S` 只在会话外的主窗页面生效；这一点已在 ROADSHOW 与本套件 §3.6 标注。

### Q5（算法与测试可信度）SM-2 是几十年前的公开算法，背词又是红海，你们的创新到底在哪？175 个测试是不是凑数的？

**答**：创新不在发明新算法，而在三件事：第一，把被节奏小游戏简化掉的完整学习闭环在空间里做对、做完整——精确 SM-2 加 Anki 式学习步、错词状态机、限额、撤销、总结、126 格日历，且按钮间隔预览与调度函数同源；第二，为空间计算重设交互与信息架构——真实 3D 卡台、卡栈纵深、主卡+瞥视看板的双窗学习台、三通道等价输入与触觉编排；第三，工程与数据治理的深度——音标码点规范化器加全 2100 卡守卫、可复现词库构建与许可台账、175 个测试加真实 Compose 截图管线。测试不是凑数：25 个测试类对应真实风险面，`SchedulerTest` 逐行锁定 SPEC §9 的调度表（q=2/3/4/5 的 EF 2.18/2.36/2.50/2.60、下限 1.3、NEW 良好→10 分钟步、再良好→1 天毕业、NEW 简单→4 天、REVIEW 良好 I=1 EF=2.5→3 天）；`IpaNormalizerTest` 逐条映射并断言全量卡片无西里尔码点；`DataExportTest` 用生产 RFC 解析器做 CSV 往返；`SoakSimulationTest` 用固定假时钟跑 46 模拟分钟并断言状态不变量；`WordSpaceStringsTest` 锁中英键集合 parity；`LegalAssetsTest` 守卫四份法律文本与注册表一致；19 个 Roborazzi 用例渲染真实界面树并断言 PNG 尺寸。今天我可以现场跑 `./gradlew testDebugUnitTest`，或直接打开 `app/build/test-results/testDebugUnitTest/` 的 25 个 XML——我刚才（2026-12-05）汇总的结果是 175 用例、0 失败 0 错误 0 跳过。我们也明确承认它不是完整 Anki：没有 FSRS、APKG 二进制、媒体导入和六列映射，这些在路线图里，不在参赛版里留半成品入口。

### Q6（开源与拼装）词库是 ECDICT 的、字体是 Noto 的、静态门禁是 pico-space-pro-kit 的、UI 是 Compose 的——这是不是拼装？你们自己的技术贡献是什么？开源生态是不是互相搬运？

**答**：开源生态的正确用法就是站在合法、可审计的上游之上，我们把每一层边界都做得很干净。ECDICT 是 MIT 的词典数据库，我们没有改它的版权归属：`tools/build_decks.py` 按考试标签与词频筛选、清洗生成三个 TSV，上游提交、CSV SHA-256、选取规则和 MIT 全文在 `third_party/` 台账里，每个词库 `index.json` 标注 `ECDICT (MIT)`；应用代码以 Apache-2.0 发布，词库数据的许可随包在法律面板可见。Noto Sans SC 是 SIL OFL 字体，许可证随仓。`tools/spatial-lint/` 是**开发期**静态门禁，vendored 自开源 `Boulea7/pico-space-pro-kit`，`PROVENANCE.md` 登记上游 HEAD `6d19f3c` 与改动说明，它不参与 APK 运行时、不增加依赖。Compose/PICO SDK 是平台官方框架。WordSpace 自己的原创贡献是：空间卡台的 3D 翻面与卡栈编排、双 WindowContainer 单一状态流架构、SM-2/错词/队列/统计日历的完整领域实现与口径、`IpaNormalizer` 码点治理、CSV/TSV/Anki 解析与编码检测、SAF 导入导出管线、原子存储与损坏恢复、中英 parity 与无障碍令牌体系、175 个测试和「真实 Compose 渲染→商店物料」可复现管线。生态矩阵里 16 个 XR 仓共享的是起手模板、清单校验器、lint、soak 仿真模式和渲染物料管线这些**基础设施**，每个作品的领域模型、交互和内容完全独立（例如 WordSpace 的核心是记忆调度，FocusSpace 是番茄与木鱼，SlideSpace 是课件双窗）；这正是开源复利而不是重复造轮子——评委可以在 GitHub 上逐行核对依赖边界与测试。

### Q7（版权、IP 与 AI 合规）2100 张词卡的版权链路完整吗？MIT 词库派生后你们能以 Apache 发布吗？开发大量使用 AI，作品的知识产权和参赛合规怎么算？路演材料里有没有借用任何知名 IP？

**答**：许可堆叠是清晰的：应用代码 Apache-2.0（我们的原创代码）；内置词库是 ECDICT 的派生数据，继续受 ECDICT 的 MIT 约束，我们在仓库、`vibelab.yaml` 简介、应用内法律面板和本套件中都明确署名与许可，没有把词库说成自有版权；Noto 字体按 OFL 使用并随附许可证；PICO SDK 与设计资源按平台 EULA 使用、不在仓内再分发；依赖扫描无 GPL/LGPL/AGPL 传染性依赖。MIT 与 Apache-2.0 兼容，派生数据随 MIT 义务保留版权声明即可，应用代码的 Apache 许可不覆盖词库数据，这一点我们在 README「数据来源与许可」和应用内法律面板分四份文本呈现，并有 `LegalAssetsTest` 防止资产缺失。AI 的角色是开发工具：`vibelab.yaml` 已如实填写 AI IDE 为 Claude Code、模型为 Claude Haiku 与 Claude Opus 混合经多代理工作流生产（大规模扇出与常规任务用 Haiku，关键设计/审查/构建用 Opus）；所有产品决策、代码审查、测试、提交与参赛表单由申报人本人负责，作品以个人身份和 Apache-2.0 公开，赛事要求的 AI 工具披露我们照实填写。关于 IP：WordSpace 的品牌（白瓷玻璃卡 + 陶土「词」印章）、界面、图标、海报、文案全部为自有或开源许可资产，词库是考试高频词与释义的事实性数据；本路演套件全文（讲稿、幻灯片、问答、兜底话术）刻意不使用任何第三方影视、游戏、文学 IP 的名称、角色或标志性设定，对标只描述功能形态与公开调研现象，仓库也没有相关素材。

### Q8（隐私与权限验证）「零权限、完全离线」会不会是营销话术？系统 TTS 不要网络吗？SAF 导入导出不要存储权限？评委怎么当场验证？

**答**：可以当场验证，证据有三层。第一，`app/src/main/AndroidManifest.xml` 里没有任何 `<uses-permission>`，只有一个 `android.hardware.vr.headtracking` 的 `<uses-feature required="false">`（特性声明不是权限）；合并后的 debug/release APK 经 aapt2 核验没有 `INTERNET`，只有 AndroidX 自动生成的签名级 `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`。第二，源码没有任何网络库或网络调用（无 OkHttp/Retrofit/HttpURLConnection/分析 SDK/登录 SDK），核心依赖只有 Kotlin、Compose、PICO Spatial SDK 与内置 org.json；应用在技术上无法联网，赛前可开飞行模式走完整流程（引导→学习→TTS→导入→统计→导出面板）。第三，数据边界最小化：学习数据只写应用私有目录 `filesDir/wordspace/wordspace.json`，`allowBackup=false` 不进系统云备份，tmp+fsync+原子 rename+`.bak`，卸载即清除，设置里「清空全部数据」可删；导入用 SAF `ACTION_OPEN_DOCUMENT` 只获得用户所选单个文件的临时读授权，导出用 `ACTION_CREATE_DOCUMENT` 只写用户创建的单个 Uri，都不需要存储权限；TTS 是 Android 系统引擎提供的离线语音，应用不打包音频、不发起网络请求，若系统无英文引擎则进入「语音不可用」状态。现场验证动作：问答后可用 `adb shell dumpsys package io.github.boulea7.wordspace | grep -i permission` 看请求权限列表，或在头显系统设置的应用权限页确认；也可以直接在 GitHub 看 Manifest 与 `PRIVACY.md`。

### Q9（性能、体积与稳定性）白色玻璃材质、3D 翻面、双窗口同时渲染，还要跑 TTS，Space Pro 的帧率、内存、发热扛得住吗？APK 多大？30 分钟 soak 的通过标准是什么？

**答**：我们在 SPEC §16.3 定了可量化预算和真机采样协议，而不是凭感觉：30 分钟循环（每轮 ≥40 张卡、含两次重来入错词本、统计窗开关 2 次核对同步、切 5 个 Tab、切语言 4 次、切换字号/透明度/动效、导入一个 CSV 和一个 Anki txt），每 5 分钟采 `dumpsys meminfo` 的 TOTAL PSS、logcat 的 FATAL/ANR、`dumpsys gfxinfo` 掉帧；通过判据是 0 崩溃 0 ANR、进程存活、PSS 第 5 分钟后进入稳态且最后 10 分钟均值相对第 5–10 分钟增长 <20%（无单调泄漏）、学习/翻页稳态 ≥72fps（目标 90）无持续 jank、数据一致性校验通过、TTS 引擎只初始化一次、看板反复开关后窗口数与 Compose 树无增长。架构上的性能措施：不加载位图（图标全矢量，商店背景照片只在测试源集不进 APK）；统计图表只画固定桶（7/126），不对全量日志逐点 UI；列表一律 `LazyColumn(key=id)`，卡片详情最近记录只取 10 条；TTS 用 applicationContext 单例、`QUEUE_FLUSH`、切卡先 stop；文件解析与写盘在单线程后台 Executor，主线程零 IO；动画用 Compose 标准 tween 且减少动效可降级。体积实测：debug APK 约 31.3 MiB，release unsigned 约 24.7 MiB，仅 arm64-v8a，`useLegacyPackaging=false`，release 通过 zipalign `-P 16` 与原生库 16 KB ELF 页对齐检查。JVM 侧的 46 分钟确定性 soak 模拟验证了逻辑层不泄漏（计数/队列/落盘往返不变量），但真机帧率/内存/热数据我们按协议在赛前采样回填 `docs/QA/SOAK-*.md`，今天现场投屏的流畅度请评委直接观察，问答后也可以用 `dumpsys gfxinfo io.github.boulea7.wordspace` 现场采样。

### Q10（产品价值与赛后可持续）背词是刚需但也是红海，开源免费、单人开发，用户为什么要戴头显背单词？这个项目在你们的生态里是什么角色？赛后计划是什么？

**答**：我们不主张用头显替代手机上的所有背词场景；WordSpace 的定位是 PICO Space Pro 上的**原生空间学习台**——在 Shared Space 里主窗口停在书桌正前方，双面卡像真实卡片一样翻面，余光里的看板实时反馈进度，手柄/凝视/键盘都能操作，60dp 热区、大字号、高对比、减动效和全键盘服务长时间学习与不同佩戴状态；对备考学生，2100 张开箱即学的真实考纲词卡、精确 SM-2 和错词本解决的是「坚持不下来、复习节奏不对」的真问题；对隐私敏感用户和弱网/飞行环境，零权限全离线是硬价值；CSV/Anki 互操作与可导出 JSON 保证用户数据不被锁定。相比主流背词 App，我们不做社交、不做广告、不做内购催费，而是把「空间交互 + 学习科学 + 数据主权」做成一个可审计的开源参考实现。生态角色上，WordSpace 是 `Boulea7` 16 个 XR 开源矩阵中**教育赛道的空间应用样板**：它验证了「纯 Kotlin 领域内核 + Spatial Compose 双窗 + 三通道输入 + Roborazzi 真实渲染物料 + spatial-lint 门禁 + 确定性 soak 仿真」这套模式在教育品类的落地，矩阵里的 SlideSpace（空间课件）等作品复用同一套窗口/物料/门禁基础设施；WordSpace 自己也通过 vendored lint、vibelab 清单和路演协议反哺这套工具链。赛后优先级明确：完成真机 30 分钟 soak 与实录、用真机 2560×1440 帧替换商店 JVM 帧、按采样调帧与热预算；v1.1 评估 APKG/Anki 二进制导入、更多考纲词库、近 30 天柱状、空间音频与更激进的 Volumetric word wall；维护走 GitHub Issues/PR，不做云账号。对评委而言，今天看到的不是概念片，而是一个代码公开、175 个测试可跑、物料可复现、兜底完备、诚实标注边界的决赛候选作品。

---

## 5. 彩排与当天验收清单

### 5.1 路演前 48 小时

- [ ] 在 Space Pro 上按 `docs/SOAK_CHECKLIST.md` 完成至少一轮完整真机彩排（含 §1 全脚本计时两遍：一遍凝视/手柄主路径、一遍键盘降级路径），记录每节拍实际耗时，校准 §1.1 时间码。
- [ ] 录制 <3 分钟真机备份视频（shotlist：钩子双面卡 → 核心三步 → 双窗口同步 → 导入预览 → 统计/设置 → 翻面英雄帧），存入演示电脑与 U 盘 `roadshow-backup/`。
- [ ] 用真机 2560×1440 截图按同名角色放入 `store/screens/`，重跑 `uv run --no-project --with pillow python3 tools/make_store_assets.py` 替换/增补 detail 图；重跑 `vibelab_check.py` 确认 0 FAIL。
- [ ] 跑一次干净测试确认数字并同步本套件口径：`cd /Users/ln/Developer/Personal/wordspace-xr && JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 ANDROID_HOME=$HOME/Library/Android/sdk ./gradlew --offline testDebugUnitTest`，汇总 `app/build/test-results/testDebugUnitTest/TEST-*.xml`。
- [ ] 复跑 lint：`cd /Users/ln/Developer/Personal/wordspace-xr && node tools/spatial-lint/cli.mjs --strict --ignore tools/spatial-lint/test .`（本套件撰写当日实跑 74 文件 0/0）。
- [ ] 8 页幻灯片按 §2 制作并导出 PDF；在演示 Mac 全屏试播；附录 B 所有图片离线可开；生成仓库二维码。
- [ ] 与副手对一遍信号切换口令（「切 P1」「切真机」「切 P6」「切 P7」）、举牌时机与 F1–F12/L0–L3 分工。
- [ ] 准备 `wordspace-demo.csv` 并 `adb push` 到头显 Download（可选导入节拍）。

### 5.2 当天开场前 5 分钟

- [ ] 主力机/备用机电量 ≥80%、APK 为候选构建、数据已复位并完成引导、停在「今日」干净首屏；语言中文、1.0× 字号、减少动效关闭、TTS 已试听。
- [ ] 手柄电量、蓝牙键盘配对与 `Space/1–4/R/Esc/S` 实测；媒体音量可闻；免打扰开启。
- [ ] 大屏投屏与幻灯片信号实测；备份包（视频/PDF/图片/仓库克隆/U 盘）就位；`adb devices` 可见主力机。
- [ ] 演示 Mac 通知/屏保关闭；副手携带本文件 §3.4/§3.5 打印页。
- [ ] 主讲熟悉 §1.3 提词卡与 §4 十个回答的结论句；牢记四条诚实红线：商店帧是 JVM 渲染帧而非真机截图、真机 soak 报告以赛前回填为准、未虚标眼动/手势特性、不使用任何第三方 IP 名称。

### 5.3 问答环节可用的现场证据动作

- [ ] 请评委看 GitHub 仓库：`https://github.com/Boulea7/wordspace-xr`（或演示 Mac 本地克隆），打开 `README.md`、`docs/ROADSHOW.md`、`docs/SOAK_CHECKLIST.md`、`docs/SPEC.md`、`app/src/test/`、`third_party/README.md`。
- [ ] 若现场有 Mac 与 JDK/Android SDK，可跑 `./gradlew --offline testDebugUnitTest`（数分钟，适合问答后或候场）；或直接展示 `app/build/test-results/testDebugUnitTest/` 的 25 个 XML 汇总。
- [ ] 若评委质疑权限：`adb shell dumpsys package io.github.boulea7.wordspace | grep -iE "permission|INTERNET"`。
- [ ] 若评委关心性能：`adb shell dumpsys gfxinfo io.github.boulea7.wordspace` 与 `adb shell dumpsys meminfo io.github.boulea7.wordspace | grep TOTAL PSS`。
- [ ] 若评委想看素材复现：展示 `tools/make_store_assets.py` 与 `store/README.md` 的帧映射表，或重跑 `node tools/spatial-lint/cli.mjs --strict .`。
- [ ] 若评委想体验：引导评委戴机，从今日页「继续学习」开始；优先让评委用手柄或键盘完成一次翻面+评级；控制在 2 分钟内，键盘路径最稳。

---

## 附录 A · 关键事实速查（全部可在仓库复核）

| 项 | 值 | 来源 |
| --- | --- | --- |
| 作品名 | 空间单词卡 WordSpace（`app_name`） | `app/src/main/res/values/strings.xml`、`vibelab.yaml` |
| 包名 / 启动组件 | `io.github.boulea7.wordspace` / `.platform.LaunchActivity`（完整 `io.github.boulea7.wordspace/.platform.LaunchActivity`） | `app/src/main/AndroidManifest.xml`、`app/build.gradle.kts` |
| 版本 | versionName `1.0` / versionCode `1` | `app/build.gradle.kts`、`vibelab.yaml` |
| 目标平台 | PICO Space Pro；PICO OS 6 / Android 16 | `README.md` 抬头、`vibelab.yaml` |
| 空间 SDK | PICO Spatial BOM `com.pico.spatial:bom:6.3.4`（Spatial Compose / ui-design / ui-sense 等）；`pico.spatial.use_experimental_api=1` | `gradle/libs.versions.toml`、`app/build.gradle.kts`、Manifest |
| 工具链 | Kotlin 2.1.20 / AGP 8.13.2 / Gradle 8.13 wrapper；JDK 17（Vibe Lab 云端）/ JDK 21（本机已验证）；compile·min·target SDK 35；字节码目标 11 | `README.md`、`build.gradle.kts`、`gradle/wrapper/` |
| ABI / 对齐 | 仅 `arm64-v8a`；`packaging.jniLibs.useLegacyPackaging=false`；zipalign `-P 16`；16 KB ELF 页对齐 | `app/build.gradle.kts`、`vibelab.yaml` 自检记录 |
| 窗口 | W1 `MainPlanarWindow` Planar 1120×680dp（`materialbackground=1`、worldscale=1）；W2 固定 id `wordspace_stats_board` 520×720dp | `AndroidManifest.xml` meta-data、`WordSpaceApp.kt`、`SPEC.md` §5 |
| 学习卡 | 760×470dp 白瓷玻璃双面卡；Y 轴 320ms；`cameraDistance=1200dp`；中段脉冲 0.982（幅度 0.018）；背景卡 0.96/0.92 缩放、10/20dp 位移、0.90/0.70 透明；评级锁 160ms（减动效 150ms 淡入） | `ui/StudyScreen.kt`、`ui/CardFlip.kt`、`ui/StudyCardStack.kt`、`SPEC.md` §7 |
| 词库 | 3 个 ECDICT（MIT）派生 TSV：CET-4 核心 1000（`cet4-core.tsv`）、CET-6 核心 800（`cet6-core.tsv`）、日常高频 300（`daily-300.tsv`），共 2100 卡；`assets/decks/index.json` | `app/src/main/assets/decks/`、`tools/build_decks.py`、`third_party/README.md` |
| 调度 | 精确 SM-2：q=2/3/4/5 → EF 2.18/2.36/2.50/2.60；EF 初值 2.5、下限 1.3；Anki 步 1m/10m；毕业 1d/4d；默认新词 20/日（10/20/30/50）、复习 200/日 | `core/Scheduler.kt`、`SPEC.md` §9、`SchedulerTest.kt` |
| 错词本 | 累计 2 次 AGAIN 入本；连续 3 次 HARD/GOOD/EASY 移出；再 AGAIN 归零 | `core/Mistakes.kt`、`MistakesTest.kt` |
| 统计 | 连续天数、累计卡片/评级、30 天保持率（样本<20 不足态）、评级分布、近 7 天柱、18×7=126 格热力图（周一开头、04:00 切日、5 档陶土色阶）、未来 7 天预测、词库进度 | `core/Stats.kt`、`ui/components/StudyCalendarHeatmap.kt` |
| 导入 | SAF OpenDocument；CSV/TSV/分号/竖线/Anki 纯文本；UTF-8/GBK 检测；分隔符检测+手动重解析；前 10 行预览；≤5MB、≤20000 行；文件内去重 | `core/DeckParser.kt`、`core/ImportPlanner.kt`、`import/ImportService.kt` |
| 导出 | SAF CreateDocument；CSV 九列 `word,phonetic,pos,meaning,deck,interval,ease,due,reviews`（RFC4180/CRLF/UTF-8）+ 进度 JSON | `core/DataExport.kt`、`export/ExportService.kt`、`DataExportTest.kt` |
| 音标治理 | `IpaNormalizer` 映射 ә/є/ӡ/о/а/і 等西里尔形似码点→规范 IPA；`IpaNormalizerTest` 全 2100 卡无 U+0400–U+04FF 守卫 | `core/IpaNormalizer.kt` |
| 持久化 | `filesDir/wordspace/wordspace.json`；tmp+fsync+原子 rename+`.bak`；损坏隔离与备份恢复；`schemaVersion` 迁移；`allowBackup=false`；Application onStop 强制落盘 | `core/Store.kt`、`data/SerializedSaveQueue.kt`、`StoreTest.kt` |
| 权限/网络 | Manifest 零 `<uses-permission>`；仅 `uses-feature vr.headtracking required=false`；合并 APK 无 INTERNET；无网络库 | `AndroidManifest.xml`、`PRIVACY.md` |
| 输入 | 凝视+捏合（系统链，设计主路径，真机验收待回填）、手柄射线扳机、蓝牙键盘（Space/Enter 翻面、1–4 评级、R、Esc、S）；触觉 18/14/28ms；hover 震动关闭 | `ui/StudyScreen.kt`、`spatial/SpatialHapticFeedback.kt`、`SPEC.md` §7.5 |
| 无障碍 | 中英全键表 + parity 测试；字号 1.0/1.15/1.3；减少透明度/减少动效；≥60dp 热区；contentDescription；2×2 评级网格回退 | `i18n/WordSpaceStrings.kt`、`tokens/WordSpaceTokens.kt`、`SPEC.md` §15 |
| 测试 | 25 个测试类 / 175 用例 / 0 failures·errors·skipped（2026-12-05 汇总 `app/build/test-results/testDebugUnitTest/TEST-*.xml`）；含 19 Roborazzi 截图用例、`SoakSimulationTest` 46 模拟分钟 | `app/src/test/kotlin/io/github/boulea7/wordspace/` |
| 静态门禁 | vendored `tools/spatial-lint`（上游 `Boulea7/pico-space-pro-kit` HEAD `6d19f3c8`）；`--strict` 当日实跑 74 文件 0 error 0 warning | `tools/spatial-lint/PROVENANCE.md` |
| 物料校验 | `vibelab_check.py` 最近结论 27 PASS · 1 WARN（本机未跟踪 `local.properties`，预期）· 0 FAIL；detail 图登记 7 张上限，detail-8 路演专用 | `vibelab.yaml` 头注、`store/README.md` |
| APK 体积 | debug `app-debug.apk` 32,839,160 B（≈31.3 MiB，2026-12-04）；release unsigned `app-release-unsigned.apk` 25,848,621 B（≈24.7 MiB，2026-12-05 02:16） | `app/build/outputs/apk/` |
| 许可 | 应用代码 Apache-2.0；词库 ECDICT MIT；字体 Noto Sans SC SIL OFL 1.1；四份法律文本随包 + 应用内面板 | `LICENSE`、`third_party/ECDICT/LICENSE`、`tools/fonts/NotoSansSC-OFL.txt`、`app/src/main/assets/legal/` |
| 仓库 | https://github.com/Boulea7/wordspace-xr （公开）；本地 HEAD `fefa6892365ef7429782c5310be4a47334253afe`（2026-12-05 核对） | `git rev-parse HEAD`、`docs/PUBLISHED_REPOS.md` |
| 生态矩阵 | `Boulea7` 账号下 16 个 XR 仓 + `vibelab-starter`；矩阵台账含各仓首次发布与迭代 SHA | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md` |
| 赛事节点 | PICO Space Program 中国区报名与作品提交锁定截止 2026-12-19 09:00（北京时间）；决赛路演按赛程通知 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/wordspace-xr.md` |

## 附录 B · 幻灯片配图路径总表（均已存在，尺寸 2026-12-05 实测）

| 幻灯片 | 首选图（绝对路径） | 仓相对路径 | 尺寸 |
| --- | --- | --- | --- |
| P1/C1/C12 | `/Users/ln/Developer/Personal/wordspace-xr/store/poster-2560x1440.jpg` | `store/poster-2560x1440.jpg` | 2560×1440 JPG |
| P1 角标/P8 | `/Users/ln/Developer/Personal/wordspace-xr/store/icon-1024.jpg` | `store/icon-1024.jpg` | 1024×1024 JPG |
| P8 方海报 | `/Users/ln/Developer/Personal/wordspace-xr/store/square-poster-1024.jpg` | `store/square-poster-1024.jpg` | 1024×1024 JPG |
| P2 | `/Users/ln/Developer/Personal/wordspace-xr/store/detail-2.jpg` | `store/detail-2.jpg` | 2560×1440 JPG |
| P3 主图 | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-today-zh.png` | `store/screens/real-today-zh.png` | 2240×1360 PNG |
| P3 W2 小卡/P6 | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-stats-board-zh.png` | `store/screens/real-stats-board-zh.png` | 1040×1440 PNG |
| P4 主图 | `/Users/ln/Developer/Personal/wordspace-xr/store/detail-7.jpg` | `store/detail-7.jpg` | 2560×1440 JPG |
| P4 源帧 | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-study-card-flip-hero-zh.png` | `store/screens/real-study-card-flip-hero-zh.png` | 2240×1360 PNG |
| P4 备选钩子 | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-study-card-flip-zh.png` | `store/screens/real-study-card-flip-zh.png` | 2240×1360 PNG |
| P4/P5 正面 | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-study-card-front-zh.png` | `store/screens/real-study-card-front-zh.png` | 2240×1360 PNG |
| P5 背面评级 | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-study-card-back-zh.png` | `store/screens/real-study-card-back-zh.png` | 2240×1360 PNG |
| P5 错词本 | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-mistakes-zh.png` | `store/screens/real-mistakes-zh.png` | 2240×1360 PNG |
| P5/P1 | `/Users/ln/Developer/Personal/wordspace-xr/store/detail-1.jpg` | `store/detail-1.jpg` | 2560×1440 JPG |
| P6 双窗 | `/Users/ln/Developer/Personal/wordspace-xr/store/detail-3.jpg` | `store/detail-3.jpg` | 2560×1440 JPG |
| P6 日历帧 | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-stats-calendar-zh.png` | `store/screens/real-stats-calendar-zh.png` | 2240×1360 PNG |
| P6 日历图 | `/Users/ln/Developer/Personal/wordspace-xr/store/detail-8.jpg` | `store/detail-8.jpg` | 2560×1440 JPG |
| P7 导入图 | `/Users/ln/Developer/Personal/wordspace-xr/store/detail-4.jpg` | `store/detail-4.jpg` | 2560×1440 JPG |
| P7 导入帧 | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-import-preview-zh.png` | `store/screens/real-import-preview-zh.png` | 2240×1360 PNG |
| P7 导出帧 | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-settings-export-zh.png` | `store/screens/real-settings-export-zh.png` | 2240×1360 PNG |
| P7 隐私美术 | `/Users/ln/Developer/Personal/wordspace-xr/store/detail-6.jpg` | `store/detail-6.jpg` | 2560×1440 JPG |
| P7/P8 法律索引 | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-legal-index-zh.png` | `store/screens/real-legal-index-zh.png` | 2240×1360 PNG |
| P8 Apache 文本帧 | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-legal-apache-zh.png` | `store/screens/real-legal-apache-zh.png` | 2240×1360 PNG |
| 引导帧（P2 备用） | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-onboarding-zh.png` | `store/screens/real-onboarding-zh.png` | 2240×1360 PNG |
| 总结帧（C9 备用） | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-study-summary-zh.png` | `store/screens/real-study-summary-zh.png` | 2240×1360 PNG |
| 英文帧（双语展示） | `/Users/ln/Developer/Personal/wordspace-xr/store/screens/real-today-en.png` | `store/screens/real-today-en.png` | 2240×1360 PNG |
| 兜底轮播 | `/Users/ln/Developer/Personal/wordspace-xr/store/detail-1.jpg` … `detail-8.jpg` | `store/detail-1..8.jpg` | 均 2560×1440 JPG |

> 所有 `real-*.png` 均为 JVM Compose 真实渲染帧（非真机截图），幻灯片与口述统一称「应用真实界面渲染帧」；真机帧产出后按 `store/README.md` 流程以同名角色替换并重跑 `tools/make_store_assets.py`。

## 附录 C · 口径红线（主讲与副手必读）

1. 不把 JVM 渲染帧/详情图/海报称为「头显截图」；统一说「应用自身 Compose UI 的真实渲染帧」，并主动说明真机截图与 30 分钟 soak 以赛前回填报告为准。
2. 不声称已完成真机凝视/捏合验收或 30 分钟 soak、不给出虚构崩溃率/帧率/内存数字；真机采样数据以 `docs/QA/SOAK-*.md` 为准，现场可请评委看实时流畅度或用 adb 采样。
3. 不提前勾选/宣称眼动追踪、手部追踪、MR/Full Space、TalkBack 真机认证、其他头显或手机适配、云同步/账号、APKG 导入等 v1.0 未交付能力；`vibelab.yaml` features 仅 `controller_support`。
4. 全文、幻灯片、口播、问答、兜底话术不使用任何第三方影视、游戏、文学 IP 的名称、角色或标志性设定，不点名贬低竞品；调研对比只描述功能缺口与公开现象并标注调研日期口径。
5. 不展示内网地址、设备序列号、个人姓名/手机号/邮箱、凭据；现场 `adb` 输出与截图注意脱敏；联系方式只走 GitHub Issues。
6. 提交、push、Vibe Lab/赛事表单、App ID 回填与 40 位 Commit SHA 锁定由申报人本人完成；本套件只负责路演内容与现场执行准备，不代执行任何外部写入。
7. 现场异常不慌、不沉默、不反复重启主讲设备；按 §3.4/§3.5 分级处置，三通道等价输入与三级备份本身就是交互与完成度的加分项；任何压缩都保留翻面名场面与双窗口同步。
