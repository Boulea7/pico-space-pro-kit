# MusicSpace 空间音乐 — 产品与交互规格（SPEC · v0.1 完整草案）

> 版本：v0.1（2026-12-04）。本文件是 MusicSpace 的定位、功能、输入、低延迟音频、素材许可、测试、验收、风险与任务分解的唯一规格依据；实现与本文冲突时，先回写本文再改代码。
> 归属：W30 克隆候选评分第 **12** 名 `musicspace`（加权 **3.40**：D3/G4/F3/E3/X4/L4/P3），评分与 MVP 冻结见 [`RANKING.md`](RANKING.md) §2 总表第 49 行与 §3.12（第 158–163 行）。章节粒度与写法对齐 [`focusspace-SPEC.md`](focusspace-SPEC.md)（15 章模板），并按本品类特点把「低延迟音频方案」「MIDI 接入」「素材与曲库许可」独立成章。
> 目标平台：PICO Space Pro（B3110 / PICO OS 6 / 底层 Android 16，SM8850P），PICO Spatial SDK 6.3.4（Kotlin Spatial Compose，Kotlin 2.1.20 / AGP 8.13.2 / Gradle 8.13，基线与 focusspace-SPEC §5.2 读取核验一致）；minSdk 32、compileSdk/targetSdk 35、仅 `arm64-v8a`、16 KB 页对齐、PXRC-R1001 三层图标。
> 新建产品仓（待建，本机 2026-12-04 确认 `/Users/ln/Developer/Personal/musicspace-xr` 不存在）：`/Users/ln/Developer/Personal/musicspace-xr`；GitHub 计划 `https://github.com/Boulea7/musicspace-xr`（矩阵既有账号口径，提交前由用户确认）；包名 `io.github.boulea7.musicspace`；桌面标签：**空间音乐**（品牌名 MusicSpace）。
> 发行主体、联系邮箱、隐私政策网址等只有用户知道的信息，本文一律用占位符 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`，在产品仓 `PRIVACY.md` 与商店表单中由用户填写，Agent 不编造。
> 档期判断：RANKING §4 的 12-19 中国区第一波已排定 WordSpace/TraceSpace/FocusSpace/Neon Coaster，MusicSpace 在 §3.12 被估为 **M 级 3–5 周**且含音频延迟、MIDI 兼容、音色许可、手追校准四个工程风险，不承诺 12-19 切片；本规格以 **2027-02-01 全球 Devpost（Android Track，官方模拟器 + pico-cli 可评审，$50k 奖池）+ Vibe Lab/Early Access** 为首要提交窗口（事实来源 [`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 第 16 行），并按赛规预置多窗口、30 分钟 soak、R1001 等准入项；若第一波后人力有余，可按 §13 的 Week-1 闸门先出「虚拟钢琴 + 公版曲」最小切片上 Vibe Lab。
> 干净室纪律：只使用公开商店数据、公开评论归纳、官方文档与 GitHub LICENSE 原文做功能层面分析；不反编译商业 APK，不复制任何对标应用的代码、素材、图标、文案或名称；对标产品名仅出现在 §1.2 功能对比与门禁词表中。产品自身内容只用原创、CC0 或公有领域旋律的自整理音符表，不使用任何第三方游戏/影视 IP 的名称、角色与美术。

---

## 摘要（定位）

MusicSpace 是一款**离线可用、无账号、无数据收集、开源（MIT）的 PICO 空间音乐练习器与空间乐器**，回答 RANKING §3.12 冻结的 MVP 一句话：「USB/蓝牙 MIDI 键盘 + 空间落键键盘 + 公版练习曲 + 错音统计 + 多窗谱面」的开放练习器，**不碰版权曲库与课程内容生产**。

产品由两个共用同一音频时钟与判定内核的玩法面组成：

1. **空间钢琴练习（主面）**：W1 主窗内是一整面可缩放的空间键盘（默认 25 键 C3–C5 两个八度，可切 37/49 键视图与八度移位），目标键以呼吸高亮 + 瀑布落键提示；内置 6–8 首**公有领域旋律的自整理音符表**（《小星星》《欢乐颂》、贝多芬《致爱丽丝》开头动机、中国传统民歌《茉莉花》、奥芬巴赫《康康》等，音符编排为本项目原创 MIT），提供自由演奏、跟练等待（按对才推进，对标付费品的「错音暂停」但无订阅墙）、节奏跟弹（Perfect/Good/Miss 时间窗判定）三种模式，以及错音按音高统计、连击、练习时长与 7 日曲线。
2. **空间鼓垫与节奏玩法（副面/名场面）**：8 个大打击垫映射底鼓/军鼓/踩镲/通鼓/拍手/木鱼/镲/合成音，音色取自本机资产库已核 CC0 的 Kenney Impact Sounds 与仓内脚本合成；2–3 条原创/公版节奏谱做下落音符跟打，判定框架独立实现（节奏框架思路可参考 MIT 的 Moonrider，不拷代码）。另保留 [`../SPATIAL_GAME_STUDIES.md`](../SPATIAL_GAME_STUDIES.md)「回声花园」式**听句回奏**迷你模式作为演示钩子（系统播放一句三音动机，玩家在空间琴键/鼓垫上回奏，静音时仍有可见脉冲与编号）。

输入四通道等价：系统眼动 hover + 裸手捏合（PICO design 控件与 Compose 指针）、6DoF 手柄射线 + 扳机 + HyperSense 触觉、物理键盘（两套映射覆盖两个八度 + 全局快捷键）、**USB MIDI 键盘经 `android.media.midi` 直连**（真实按键力度与 Note 事件驱动同一键盘高亮/发声/判定流；蓝牙 MIDI 为 best-effort）。无 MIDI 设备、无手柄、不持手柄时，纯眼手或纯键盘可走完所有流程。

音频是本品类的成败点：v0.1 参赛版采用 **SoundPool 预加载触发式采样**（音高采样由仓内 Python 脚本用加法合成离线生成、全部原创；鼓垫用 CC0 Kenney 采样），配合纯 Kotlin 的 `BeatClock`（`System.nanoTime` 调度）与独立判定时钟；同时在 Week-1 设置**音频延迟与 MIDI 枚举两个真机闸门**，若 SoundPool 路径实测端到端延迟或连击丢音不达标，即切换/增补 **Oboe（Apache-2.0）+ AAudio** C++ 低延迟流式引擎（Android 8.0/API 26 引入 AAudio，本项目 minSdk 32 全覆盖；Oboe 在 API 27+ 选 AAudio）。FluidSynth（LGPL-2.1）与 SF2 音色库只在 v0.2 评估，且必须独立动态库模块 + 许可合规；MVP 不引入任何 copyleft 依赖与来源不明音色。

差异化与矩阵联动：原生双窗（演奏台 + 谱面/统计窗）满足大赛多窗口红线；GazeDrop 可在 v1.1 投递用户自有 `.mid`（MVP 只约定 `Downloads/GazeDrop` 边界，不做导入入口）；HoloVoice 可在二期做语音跟练提示/字幕；触觉 helper 与 Spatial Compose 壳复用 focusspace/cloudbreath 已验证的 MIT 基线。对标 PICO 国区 ¥36.9–72.9 的音乐类应用（Paradiddle 停更、Museverse 0 评且无钢琴教学、超弦乐队判定「像打地鼠」、HyperSpace Music 仅 1 条一星痛骂）与 Quest 上评分聚合仅 3.1/1.3K、订阅墙翻车的 PianoVision，MusicSpace 以「开源免费 + 全通道输入 + 公版内容干净 + 延迟可测量 + 30 分钟稳定证据」占位，不复制任何对标产品的课程、曲库、美术与名称。

---

## 1. 产品目标与对标的付费应用

### 1.1 要解决的问题

1. **PICO 国区音乐/乐器品类供给粗糙且停更**：RANKING §3.12 记录的国区直接对标中，Paradiddle（架子鼓 VR）¥36.9、96 评推荐率 72%，**停更于 2022-06**，公开差评主题为「付费却是 Demo / 教程不完整 / 自定义歌须放固定目录」；超弦乐队 ¥49.9、140 评 88%，差评集中在「判定像打地鼠」与联机问题；蘑菇音乐 130 评 75%；Unplugged ¥68.9 + DLC 仅 8 评；Virtuoso ¥50.9 仅 10 评；HyperSpace Music ¥72.9 仅 1 条 1 星痛骂。需求存在但没有一款「钢琴练习 + 节奏玩法 + 开放 MIDI」的干净产品。
2. **最正规的新品没有钢琴教学**：Museverse 缪斯宇宙（PICO 商店 id `7677189287770587189`，¥52.9，v0.1.3 / 214 MB，仅 Space Pro，**0 评**）内容为 36 节太鼓 + 12 节马林巴、手势 + 手柄、中英语音老师，是国区完成度最正规的 MR 音乐教学新品，但**不含钢琴**；其 214 MB 包体与课程内容生产模式也不是 15 天窗口可复制的。
3. **国际标杆验证品类但订阅墙与校准翻车**：PianoVision（ZarApps，Quest id `5271074762922599`）官网自称 400+ 评 4.7，VRDB 聚合仅 **3.1/1.3K（Mixed）**；Basic $9.99 买断、Plus $9.99/月或 $99.99/年，RANKING §3.12 归纳其翻车点为手追/MIDI 校准与订阅墙，史低 $2.99；UploadVR 2024-10 MR 长榜把它描述为「真实电钢琴上方落音符」的 MR 体验（[`../research/claude-sweep/vr-game-inspo.md`](../research/claude-sweep/vr-game-inspo.md) 第 80 行）。本仓蓝图 [`../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md) §#10（第 346–371 行）同样记录社区对其激进订阅制的不满与「反订阅一次性买断/开源友好 MR 音乐实验室」窗口判断。
4. **空间音乐是本 kit 矩阵尚未覆盖的感官品类**：[`../SPATIAL_GAME_STUDIES.md`](../SPATIAL_GAME_STUDIES.md) 的「回声花园」已验证「听一句再回奏 + 声音锚定空间位置 + 静音可见脉冲」的最小音乐玩法与验收口径；[`../research/claude-sweep/vr-game-inspo.md`](../research/claude-sweep/vr-game-inspo.md) 概念 C20「手势节奏健身」（第 257–260 行）给出节奏判定、音频时钟同步与 CC0/程序化配乐的做法。MusicSpace 把这些原型收敛为一个可交付产品。
5. **赛事与矩阵要求**：大赛「多窗口是基本要求」、30 分钟无崩溃、开源加分（[`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 第 15、48–52 行）；MusicSpace 的双窗（演奏台 + 谱面统计）天然满足，且是矩阵中唯一的音频品类，与 FocusSpace 的音频/触觉 helper、GazeDrop 的 MIDI 投递、HoloVoice 的语音提示形成联动。

### 1.2 对标产品功能与口碑事实（2026-12-04 调研口径）

下表只归纳功能形态、价格与公开差评主题，不复制对方任何资产；事实来源为 [`RANKING.md`](RANKING.md) §3.12 与 [`../research/claude-sweep/pico-store-clones.md`](../research/claude-sweep/pico-store-clones.md)（当日商店 `_ROUTER_DATA`/评论接口/VRDB 口径）。对标名称仅用于功能对比与合规门禁词表。

| 对标（仅功能对标） | 价格 / 评分与状态 | 用户差评/风险要点（公开评论归纳，不披露昵称） | MusicSpace 的硬性功能对策 |
| --- | --- | --- | --- |
| PianoVision（Quest，ZarApps） | 官网自称 400+ 评 4.7；VRDB 聚合 3.1/1.3K；Basic $9.99 买断 / Plus $9.99 月或 $99.99 年；史低 $2.99 | 手追/MIDI 校准漂移；订阅墙；MR 对齐真实琴键的精度门槛 | MVP 不做真钢琴 MR 标定（列 v2），先做**空间虚拟键盘**保证零校准可玩；MIDI 键盘直连走系统 MIDI 而非手追；核心免费开源、无订阅 |
| Museverse 缪斯宇宙（PICO 国区） | ¥52.9；v0.1.3 / 214 MB；仅 Space Pro；0 评；36 节太鼓 + 12 节马林巴 + 中英语音老师 | 新品无口碑；无钢琴教学；重课程内容与大包体 | 钢琴 + 鼓垫双面；音频总量目标 < 12 MB、APK ≤ 60 MB；不生产课程，只给公版曲 + 判定统计；语音老师列二期 |
| Paradiddle（PICO 国区，架子鼓） | ¥36.9；96 评 72%；停更于 2022-06 | 「付费却是 Demo」「教程不完整」「自定义歌须放固定目录」 | MVP 即完整可玩的 8 垫 + 3 条节奏谱 + 自由演奏；自定义 MIDI 导入走 SAF/GazeDrop 标准边界（v1.1），不设固定目录；开源持续迭代 |
| 超弦乐队（PICO 国区） | ¥49.9；140 评 88% | 判定像打地鼠；联机问题 | 判定窗口与时钟纯 Kotlin 可测、窗口可调；不做联机（MVP）；落键提示与判定反馈一致、可关特效 |
| Unplugged（PICO 国区） | ¥68.9 + DLC；8 评 | 吉他品类、内容 DLC 付费 | 不做吉他/不做 DLC 内容锁；钢琴/鼓垫基础盘全免费 |
| Virtuoso（PICO 国区） | ¥50.9；10 评 | 评分体量小（RANKING §3.12） | 以开源 + 真机延迟基准 + 中英双语建立信任 |
| 蘑菇音乐（PICO 国区） | 130 评 75% | 口碑中等、品类供给粗糙 | 错音统计与练习曲线做深；30 分钟 soak 证据公开 |
| HyperSpace Music（PICO 国区） | ¥72.9；仅 1 条 1 星 | 单条一星痛骂（RANKING §3.12 记录） | 价格信任靠开源免费 + 可验证质量，不做不可退 IAP |
| Moonrider（开源节奏框架，Supermedium） | MIT（本次取 `https://raw.githubusercontent.com/supermedium/moonrider/master/LICENSE` 核验：The MIT License, Copyright © 2018 Supermedium） | 节奏游戏框架，非商业对标 | 只参考节奏判定/谱面时钟思路，**独立实现**；不拷代码与资产 |
| PianoBooster（开源钢琴练习） | 代码 GPL-3.0-or-later；其 Documentation and Music 为 CC-BY（本次经 `gh api repos/pianobooster/PianoBooster/license` 读取 `develop` 分支 `license.txt` 原文核验） | GPL 代码严禁拷入 MIT 主仓（RANKING §5.1 红线） | 只参考练习模式交互；CC-BY 音乐若选用须逐文件核版本并署名，MVP 默认用仓内自整理公版音符表，不依赖它 |

**功能等价清单（评委可对照付费品逐项验证）**：空间钢琴（25/37/49 键视图、八度移位、多点和弦、按下光效/触觉/声音）、落键提示（键位高亮 + 瀑布流）、三种练习模式（自由/跟练等待/节奏跟弹）、速度调节与逐句循环、公版练习曲 6–8 首、错音/漏音/正确率/连击/按音高错音统计、8 垫鼓组 + 节奏谱跟打、听句回奏迷你模式、USB MIDI 键盘接入与热插拔、录音回放（本地事件）、谱面/统计第二窗、节拍器、中英双语、三/四通道输入等价、全离线无权限膨胀、30 分钟连续运行。

### 1.3 设计基调与内容边界

- 与 FocusSpace 的「夜间书桌暖灯」、TraceSpace 的「宣纸墨绿」区分：MusicSpace 是**「午夜录音棚 + 声波」**语言——深靛蓝黑舱体（默认深色 `#0E1326` 系半透明玻璃）承载键盘与瀑布音符；琴键用暖白 `#F4F1E8`（白键）与近黑 `#171A2B`（黑键），按下态用声波青 `#37E0D6` 与节拍紫 `#8B7CFF` 双色区分「钢琴音高」与「节奏判定」；Perfect 用暖金 `#FFC46B`、Good 用松绿 `#4FA98A`、Miss/错音用柔红 `#FF6B7A`（不仅靠颜色，同时有文字与键形反馈）。色值 Day8 真机对比度走查后冻结进 `MusicTokens`，提供「实底高对比」开关。
- 少按钮、强乐器：主界面 80% 面积是键盘/鼓垫；配置收进分段控件与设置 Subwindow。所有用户可见文案走双语键表；不用 emoji 当乐器/图标（音符、鼓、节拍器用自绘 VectorDrawable/Canvas 或库内 CC0/MIT 图标）。
- 反馈密度服务演奏：视线扫过键/垫**零震动零音效**；仅真实触发（按键/击垫/判定/阶段切换）给 ≤ 20 ms 短触觉与声音；快速连打动画「重启不排队」。
- **内容合规边界**：内置曲目只选公有领域旋律（作曲家逝世远超版权期的古典/传统民歌）且音符表为原创编排；不内置任何流行歌曲、影视/游戏配乐、动漫主题曲或第三方 IP 相关旋律；不出现任何第三方游戏/影视 IP 的名称、角色、美术与课程文案；产品名 MusicSpace 为独立名称，物料不使用 PianoVision/Museverse/Paradiddle 等对标名称、包名、图标或截图（RANKING §5.2 品牌禁用清单）。

---

## 2. MVP 功能清单（v0.1 参赛/Devpost 版，20 项）

> 每项编号即实现任务与测试追踪号，每项给一句验收标准；范围冻结到 v0.1 提交锁定。2.2 节为明确不做，参赛版不得留半成品入口。任务分解见 §13。

### 2.1 必须交付

1. **新仓与工程基线**：新建 `musicspace-xr`（MIT LICENSE、README、`vibelab.yaml`、`tools/vibelab_check.py` 从 cloudbreath/focusspace 复制），包名 `io.github.boulea7.musicspace`，Kotlin 2.1.20 + AGP 8.13.2 + Gradle 8.13，JDK 21 本地 / JDK 17 云构建，compileSdk/targetSdk 35、minSdk 32、仅 `arm64-v8a`、16 KB 页对齐、R1001 三层图标；验收：`./gradlew testDebugUnitTest assembleDebug assembleRelease` 全绿，`python3 -I tools/vibelab_check.py` 无 FAIL，Space Pro 可安装/启动/退出/恢复，冷启动到演奏台可交互 ≤ 3 s。
2. **应用级单一控制器**：`MusicApplication` 持有进程级 `MusicController`（`StateFlow<MusicState>`），统一管理模式、谱面、节拍时钟、判定、音频引擎、MIDI 连接、录音会话、统计仓库与设置；W1 演奏台、W2 谱面统计窗、设置 Subwindow、Augment 胶囊全部收集同一实例、只发 intent；验收：任一表面操作后其余表面同次重组更新，代码中不存在第二个持有演奏/判定状态的 Composable 或单例。
3. **音乐领域内核（纯 Kotlin，零 Android 依赖）**：`Pitch`（MIDI 号 ↔ 频率，十二平均律 `f = 440 × 2^((m-69)/12)`）、`Score`/`ScoreNote`（音高、起始拍、时值拍、力度、手位提示）、`DrumChart`、`BeatClock`（注入 `Clock`，以 `System.nanoTime` 为单调时钟，按 BPM 把拍点换算为纳秒时间戳，支持 40–200 BPM、0.5×–1.0× 速度缩放、暂停/继续/跳转）、`Judger`（输入时间戳与谱面目标时间差映射 Perfect/Good/Miss，窗口可配，默认 ±80 ms / ±160 ms 为初始设计值，真机校准后冻结）、`PracticeStats`（正确率、各音高错音 Top5、最佳连击、练习秒数、按日聚合）、`MidiEvent`/`PerformanceEvent`；验收：`MusicKernelTest` 用假时钟覆盖频率公式、拍点换算、暂停冻结、变速、判定边界、错音聚合与跨日统计，全部通过。
4. **空间钢琴键盘组件（W1 主件）**：原创 Compose Canvas/布局键盘，默认 25 键（MIDI 48–72，C3–C5；本文音名约定 MIDI 60=C4，与 §11.1 PitchTest「C4=60≈261.63 Hz」一致），分段切换 37 键（MIDI 36–72，C2–C5，22 白键）/49 键（MIDI 36–84，C2–C6，29 白键）视图与八度移位（移位后显示实际音名；具体音域常量与白键数由 `PitchRange` 与单测锁定）；白键宽 ≥ 64 dp、黑键按 12-TET 几何叠放，所有键为 ≥ 60 dp 高的可点包含形状并带 `spatialHoverEffect()` 与 `semantics`（音名 + 「弹奏」）；按下态：键体下沉 3–6 dp + 声波青发光 + 敲击点涟漪；支持多点同时按下（和弦）与按下/释放成对事件；键面可切换显示音名（C/D/E…）或简谱数字（1–7）或关闭；验收：眼手路径单键连弹 50 次与 3 音和弦 20 次，NoteOn/NoteOff 事件、视觉、声音、触觉一一对应无漏计；键盘在 W1 最小允许尺寸（1080×640 dp）下所有键可达不截断。
5. **键盘四通道输入等价**：①裸手眼手：注视键 hover 高亮，捏合触发按下、松开触发释放（用 PICO design 可点控件或 `pointerInput` 指针事件；多点和弦走 Compose 多指针）；②手柄：射线指键 + 扳机按下/松开，射线悬停只高亮不发声；③物理键盘：默认映射 `Z S X D C V G B H N J M`（12 键，C3–B3）对应下一八度白/黑键、`Q 2 W 3 E R 5 T 6 Y 7 U I`（13 键，C4–C5，含 `I`=C5）对应上一八度，合计 25 键与默认视图一一对应（具体键位表在 §3.11 冻结；§11.4 验收矩阵同此键集），支持按住时长；④USB MIDI：见第 11 项。验收：纯键盘从启动完成「选曲 → 跟练 → 弹完一首 → 看统计」全流程；纯眼手、纯手柄各一遍；四通道产生的 `PerformanceEvent` 流在判定与录音中不可区分来源（除 `source` 标记）。
6. **低延迟触发音频引擎（v0.1 = SoundPool 采样路径）**：`SampleBank` 在 Application 启动后 IO 线程预加载全部音高采样与 8 个鼓垫采样到 `SoundPool`（`maxStreams=32`）；`InstrumentPlayer` 把 NoteOn 映射到对应采样流 `play()`（优先级、音量、左右声像按键位微偏），NoteOff 对带长衰减采样不做硬切（采样自带指数衰减包络，长度 1.2–2.5 s）；快速连弹/和弦时新事件重启播放、不排队；`SoundPool` 加载失败的采样降级为代码合成短音（`AudioTrack` 或预生成兜底 WAV）并在状态条提示，不崩溃；验收：连弹 20 次/和弦 10 组无丢音、无流耗尽、无叠加爆音；仪器测试断言全部采样可加载且 play 不抛；Day2 真机延迟闸门数据入报告（§5.4）。
7. **原创乐器采样生成器**：`tools/gen_instruments.py`（Python 3 标准库、固定随机种子）用加法合成（基频 + 2–6 个谐波按指数衰减、钢琴式击弦头短噪声、整体指数包络与归一化）离线渲染每个 MIDI 音高的 16-bit/44.1 kHz 单声道 WAV（钢琴音色一套，25/37/49 键视图所需音高全部生成，单音 ≤ 220 KB），另生成 8 个鼓垫音（底鼓正弦下滑 + 噪声击头、军鼓噪声 + 190 Hz 体、踩镲高通短噪声、通鼓、拍手、木鱼、镲、合成 pluck）与节拍器 click；产物入库 `app/src/main/assets/instruments/`，脚本可一键再生成并与入库产物做采样参数/SHA 比对；验收：`InstrumentGenReproTest`（JVM 侧校验 WAV 头/时长/峰值，或 CI 重跑脚本比对哈希）通过；`ASSET_CREDITS.md` 逐条登记「本项目原创合成，MIT/CC0 奉献」，无任何第三方录音。
8. **鼓垫与节奏玩法**：W1 顶部模式分段切到「鼓垫」后，主区为 2×4 大垫（每垫 ≥ 180 dp），映射与音色见第 7 项；垫面按压形变 + 闪光 + ≤ 20 ms HyperSense 触觉 + 采样播放 + 计数；节奏模式下显示 2–3 条内置鼓谱（4/4 基础摇滚、3/4 华尔兹、原创四小节律动；谱面为代码定义），下落音符沿轨道到达判定线，按垫/按键/手柄扳机/MIDI 鼓垫输入判定 Perfect/Good/Miss，连击与分数实时显示；自由鼓垫模式无判定；验收：鼓垫 50 连打无漏音/漏计；节奏谱完整通关一次，判定序列与 `Judger` 单测口径一致；减少动效下粒子降级。
9. **落键提示与三种练习模式**：①自由演奏：无谱面判定，键盘/鼓垫任意弹，可开录音；②跟练等待（默认教学模式）：加载 `Score` 后目标键在键盘上呼吸高亮 + 顶部显示当前音符名与下 3 个音符序列，玩家弹对当前音才推进（弹错给柔红闪烁 + 低沉提示音 + 错音计数，不推进、不惩罚中断），对应对标品「错音自动暂停等待」的干净实现；③节奏跟弹：瀑布音符（Canvas，按拍点时间从顶部落向键盘/判定线，提前量 = 速度相关的可视窗口）+ 时间窗判定，自动滚动，可暂停/重开；三模式均支持 BPM 40–200 与 0.5×/0.75×/1.0× 速度、A-B 逐句循环（选起止小节）；验收：`PracticeControllerTest` 覆盖跟练推进/错音不推进、节奏判定边界、变速后目标时间换算、A-B 循环；真机走查三种模式各完成一首短曲。
10. **内置公版练习曲库（代码音符表，6–8 首）**：首批：《小星星》（传统法国旋律 `Ah! vous dirai-je, maman`）、《欢乐颂》（贝多芬，公版旋律）、《致爱丽丝》开头 8–16 小节动机（贝多芬，公版；只取自整理音符表）、《茉莉花》（中国传统民歌）、《康康舞曲》主题（奥芬巴赫，公版）、一首原创 C 大调五指练习曲（本项目原创）、一首原创音阶/琶音练习、鼓谱 2–3 条；每首 `Score` 含稳定 id、中/英标题、来源标注（`traditional` / `Ludwig van Beethoven, public domain melody` / `original`）、BPM、难度 1–3、音符表（MIDI 号 + 拍位 + 时值）、建议手位；验收：曲库加载测试断言每首音符 MIDI 范围在键盘视图内、拍位单调、无空谱；`check-ip-gate.sh` 确认曲库元数据与文案无任何第三方曲名/IP 词（公版作品名作为事实性标题允许，但不得出现商业编曲者/游戏影视关联名）；不内置任何受版权保护的流行曲或商业 MIDI。

11. **USB MIDI 键盘接入（`android.media.midi`）**：`MidiController` 经 `MidiManager`（官方参考页标注 `Added in API level 23`，本项目 minSdk 32 全覆盖；来源 `https://developer.android.com/reference/android/media/midi/MidiManager`，2026-12-04 curl 核验）枚举 MIDI 设备、注册 `DeviceCallback` 热插拔、`openDevice` 后以 `MidiReceiver` 解析 Note On（`0x90`，velocity 0 视为 Note Off）/Note Off（`0x80`）/Velocity/Program Change（忽略）；MIDI 事件进入与虚拟键完全相同的 `PerformanceEvent` 流，驱动键盘对应键高亮（含力度映射的发光强度）、`InstrumentPlayer` 发声与判定；设置 Subwindow 显示已连接设备名与状态、刷新按钮；USB host 经 `UsbManager` 系统授权弹窗（不自行申请敏感权限），Manifest 声明 `<uses-feature android:name="android.hardware.usb.host" android:required="false"/>`；验收：有 MIDI 键盘时（用户硬件，Day9 真机）插入即枚举、弹键与屏幕键/声音/判定一致、热插拔不崩；无设备时全部功能经虚拟键可用；仪器测试断言 `MidiManager` 服务可获取且解析器对构造的 MIDI 字节流单测全覆盖（`MidiParserTest`）。**Space Pro 计算盒 USB-C 对 USB-MIDI 的实际枚举与供电通路属待核**：本仓 [`../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md) 第 26 行把「USB-MIDI/DAC」列为 Space Pro 全功能 USB-C Host 能力，但该表为社区/真机信号汇总，物理端口（计算盒 USB-C 还是 Developer Strap 扩展）与具体 MIDI 键盘兼容性必须在 Week-1 闸门实测并回写本文。
12. **蓝牙 MIDI（best-effort，不作主路径）**：通过 Android MIDI 框架可见的 BLE MIDI 设备按同一通路接入；验收仅要求「设备列表可见时可弹奏、不可见或延迟高时不影响 USB/虚拟键主流程」；**不把蓝牙作为演奏监听路径**——本仓蓝图 §#10 第 366 行明确「严禁依赖蓝牙耳机做实时演奏监听（SBC/AAC 100–200 ms 延迟会彻底毁掉演奏节奏）」，该数字为蓝图引用的经验值，真机延迟待核；设置中对蓝牙音频输出给出「建议使用头显扬声器或有线 USB DAC」提示。
13. **节拍器与音频焦点**：`BeatClock` 驱动节拍器 click（自合成 WAV，强拍高音/弱拍低音，SoundPool 播放，音量可调、可关）；钢琴/鼓垫/节拍器共用同一时钟；音频焦点按 Android `AudioManager.OnAudioFocusChangeListener` 处理：`AUDIOFOCUS_LOSS_TRANSIENT` 时暂停谱面滚动与发声并保留位置，`AUDIOFOCUS_GAIN` 后按原状态恢复；不申请任何音频权限、不录音；验收：系统音乐/语音抢占焦点一次，暂停-恢复路径不崩、时钟不漂移（恢复时以时间戳重建）。
14. **录音与回放（本地事件会话）**：自由演奏/跟练中可开始/停止录音，把 `PerformanceEvent`（单调时间戳、MIDI 音高、velocity、来源通道）写入 `filesDir/musicspace/sessions/session-<yyyyMMdd-HHmmss>.json`（原子写）；会话列表在 W2/设置中可回放：按时间戳重新触发采样与键高亮（回放只读、不写统计）、可删除；不录制麦克风、不生成音频文件、不上传；验收：录一段 30 s 和弦与旋律后回放，键位/声音时序与录制一致（JVM `SessionCodecTest` + 真机走查）；`am force-stop` 后已停止的会话不丢。标准 `.mid`（SMF）导出列 v1.1（自研极简写入器 + 单测），MVP 不留导出按钮。
15. **谱面/统计第二窗 W2 `music_stats`**：独立 `WindowContainer(id="music_stats")`，默认 760×900 dp；上半部为当前曲谱面（曲名、BPM、进度条、当前小节、音符序列条：音名 + 简谱 + 拍位，当前音高亮；**MVP 不做五线谱渲染**）；下半部为练习统计：本次正确率、Perfect/Good/Miss 计数、最佳连击、错音 Top5（音名 + 次数横条，不仅靠颜色）、今日练习分钟与近 7 天柱状图（自绘 Canvas，柱顶数值）、最近会话列表；验收：完成一首跟练曲后 W2 数字与 W1 同次刷新；空库显示空态文案；W2 开关 30 次窗口/Activity 数恒定。
16. **多窗口与窗口生命周期**：W1 演奏台（Manifest `MainPlanarWindow`，`Form.Planar`，默认 1280×820 dp，可移动缩放，最小 1080×640）+ W2 谱面统计窗 + 右侧设置 `Subwindow`（380 dp：语言、音色（钢琴/马林巴/电钢——MVP 实际交付 1 套钢琴采样 + 2 套变体由合成参数/播放速率? 不做变调；音色切换在素材生成阶段产出 2–3 套采样，若工期不足则设置项只保留「钢琴」并隐藏入口，不留死按钮）、主音量、节拍器开关/音量、判定窗口三档（宽松/标准/严格）、键盘映射方案、八度移位、高对比/大字号/减少动效/触觉开关、MIDI 设备状态、关于/许可/素材致谢）+ 底部 Augment 胶囊（模式 + 曲名 + 进度 + BPM + 最近判定文字）；验收：W1/W2 可同时在 Shared Space 可见操作；设置 Subwindow 有关闭按钮并接入返回优先级。
17. **中英双语即时切换**：自研 `MusicStrings` 双语数据类 + `MusicI18n`（`StateFlow<AppLanguage>`），所有 UI 文案经键表；`res/values/strings.xml` 与 `values-en/strings.xml` 只保留 `app_name`；切换不重建 Activity、不重启窗口、杀进程保留；验收：`I18nCompletenessTest` 锁定 zh/en 键集合一致且 main 源码无遗漏中文字面量（注释除外）；真机切换全 UI（含 W2、错误文案、曲目标题双语字段）即时变化。
18. **无障碍与视觉门禁**：`MusicTokens` 集中色值/字号/圆角/热区；可点元素 ≥ 60 dp、相邻间距 ≥ 16 dp、破坏性操作（删除会话/清空统计）间距 ≥ 24 dp 且二次确认；判定结果同时有文字（Perfect/Good/Miss/错音）、颜色与键光三种通道；设置提供实底高对比、大字号两档、减少动效（粒子/弹簧降级）、触觉开关；所有可点元素有 `contentDescription`/`semantics`；验收：`node tools/spatial-lint/cli.mjs --strict` 0 error；grep 门禁无 emoji 图标、无 `#000` 实色描边；大字号下键盘标签与统计不截断；文字对比 ≥ 4.5:1 色值审查 + 真机目检。
19. **离线与权限最小化**：Manifest 不声明 `INTERNET`，不申请 `RECORD_AUDIO`/`CAMERA`/存储全量/`POST_NOTIFICATIONS`/`EYE_TRACKING`/`HAND_TRACKING` 运行时权限；仅 `android.hardware.vr.headtracking`（`required="false"`）、`android.hardware.usb.host`（`required="false"`）与 meta `pico.spatial.use_experimental_api=1`；USB MIDI 授权由系统 `UsbManager` 弹窗逐设备处理；数据全部在 `filesDir/musicspace/`，`android:allowBackup="false"`；验收：飞行模式完成选曲→三种模式→鼓垫→MIDI（若有有线设备）→录音回放→统计→设置全流程；CI grep 门禁确认 main 源码无网络/分析 SDK；`PRIVACY.md` 与商店隐私问卷口径一致，联系信息用 `{{联系邮箱}}` 占位由用户填写。
20. **测试门禁、Soak 与发布包**：`testDebugUnitTest` 覆盖第 3/9/11/14/15 项全部纯逻辑；`assembleDebug/Release/AndroidTest` 通过；产品仓自带 `scripts/check-ip-gate.sh`（PianoVision/Museverse/Paradiddle/超弦乐队/Unplugged/Virtuoso/蘑菇音乐/HyperSpace/Moonrider/PianoBooster/TribeXR/PatchWorld/SoundStage/SynthVR 等对标与第三方 IP 词在 `app/` 与仓根物料 0 命中，`docs/` 规格目录白名单）、`scripts/zero-leak-audit.sh`、`scripts/verify-licenses.sh`；GitHub Actions JDK 21 跑单测 + spatial-lint；按 §10 完成 Space Pro 30 分钟 soak 报告与参赛/Devpost 物料（§15）；提交/安装/adb/push 由用户本人执行，Agent 不运行 adb、不 commit、不 push。

### 2.2 明确不做（v1.1/v2+，v0.1 不得留入口）

- 版权流行曲/影视游戏配乐曲库、在线曲库、账号、云同步、排行榜、多人合奏/联机、UGC 曲谱社区。
- **真钢琴 MR 标定**（在真实 88 键电钢琴上方做亚毫米对齐与瀑布流）：需锚点标定、VST 近距与视差真机验证，是 PianoVision 的核心也是其校准差评来源，列 v2 专项（可复用 tracing-table 三点标定内核）。
- 五线谱/MusicXML 渲染与导入、`.mid` 文件导入（GazeDrop/SAF）与标准 MIDI 导出、自适应教学/AI 陪练/语音老师（HoloVoice/TTS 联动列 v1.1）。
- FluidSynth/SF2 实时合成与多音色库、Oboe C++ 引擎（仅在 §5.4 闸门触发时提前引入；否则列 v0.2）、OSC/Ableton Link、3D 模块化合成器/跳线/打碟（本仓蓝图 §#10 的远期独立方向，不在本产品）。
- 裸手 26 关节指法追踪与 `HAND_TRACKING`/`EYE_TRACKING` 运行时权限（虚拟键交互走系统输入链与 Compose 指针）；眼动专属玩法。
- 麦克风录音/音频输入、蓝牙音频监听、内购/付费曲包/订阅。
- 中文/英文以外语种、手机/平板 2D 版。

---

## 3. 屏幕与手势/手柄输入流程

### 3.1 表面清单与输入总原则

| 表面 | 形态 / id | 尺寸 / 位置 | 角色 |
| --- | --- | --- | --- |
| **W1 演奏台** | 主 Planar `WindowContainer`，Manifest meta id `MainPlanarWindow`，`style=1 Form.Planar`，`materialbackground=1` | 默认 1280×820 dp，可拖标题栏移动、拖角缩放；首开距人约 1.5–2 m，键盘区在窗内中下 | 模式分段（钢琴/鼓垫/听句回奏）、曲库与模式配置、键盘或鼓垫、瀑布提示、播放控制（开始/暂停/重开/速度/循环）、录音按钮、统计入口、设置入口 |
| **W2 谱面统计窗** | 独立 `WindowContainer(id="music_stats")`，`resizeType=Automatic`，`WindowContainerSize(760.dp, 900.dp, 0.dp)`，`enableMaterialBackground=true` | Shared Space 中拖到 W1 右侧；稳定 id 单例 | 当前谱面条、进度、本次判定、错音 Top5、7 日图、会话列表 |
| **设置 Subwindow** | 原生 `Subwindow(SubwindowPlacement.Right, 380.dp)`，`followViewpoints={Front,Left/Right}` | 贴 W1 右侧 | 音色/音量/节拍器/判定窗口/键位映射/八度/语言/无障碍/触觉/MIDI 状态/关于 |
| **Augment 状态胶囊** | `window.Augment`（Bottom 锚点，`enableMaterialBackground = !opaqueSurfaces`） | 视野下方玻璃胶囊 | 模式 + 曲名 + 小节进度 + BPM + 最近判定（Perfect/Good/Miss/错音） |

输入总原则（与 focusspace-SPEC §3.1、[`../CONTROLLERS_AND_TRACKERS.md`](../CONTROLLERS_AND_TRACKERS.md) 第 117 行已验证事实一致）：

- PICO design 控件（Button/Slider/Switch/分段）内置空间输入链：注视/射线聚焦驱动 hover 与指示，裸手捏合或手柄扳机触发 `onClick` 并自带触觉配置；菜单与配置全部用这些控件，模板代码不需要手势代码。
- **乐器键/垫是自定义大包含形状**：用 `Modifier.pointerInput` 处理按下/释放与多点；同时包一层可聚焦语义节点，使键盘 Tab 焦点与手柄射线焦点等价。键/垫的视觉热区 ≥ 60 dp（白键高 ≥ 220 dp、宽 ≥ 64 dp；鼓垫 ≥ 180 dp）。
- 视线扫过任何键/垫/控件**零震动、零音效**；触觉只在真实击键、判定与提交时触发，复用矩阵自有 `SpatialHapticFeedback`（MIT，从 cloudbreath/focusspace 复制；Space Controller 为 HyperSense 宽频 LRA，50–500 Hz，来源 [`../CONTROLLERS_AND_TRACKERS.md`](../CONTROLLERS_AND_TRACKERS.md) 第 24 行），短脉冲参数 40–60 振幅 / 120–180 Hz / 12–20 ms，设置可关。
- 不申请 `HAND_TRACKING`/`EYE_TRACKING` 运行时权限：hover 与捏合由系统输入链派发给面板；多点和弦走 Compose 面板指针事件，不读手部关节数据。
- 四条通道（裸手眼手 / 手柄 / 物理键盘 / USB MIDI）对每个演奏动作等价汇入同一 `PerformanceEvent` 流；无键盘/手柄/MIDI 时眼手完整，反之亦然。

### 3.2 主流程总览（评审 3 分钟可走完）

```
启动 W1（深色录音棚，默认钢琴模式、25 键、《小星星》跟练等待、节拍器关）
  → 首次引导一行：「注视琴键会高亮，捏合或按电脑键盘 Z/M 即可弹奏；接上 USB MIDI 键盘会自动识别」
  →（可选）顶部切模式：钢琴 / 鼓垫 / 听句回奏；曲库选曲；选自由/跟练/节奏；调速度
  → 跟练：目标键呼吸高亮 → 注视捏合（或键盘/MIDI）弹对 → 键光+合成音+触觉+推进+W2 谱面滚动
  → 节奏：按开始 → 节拍器/前奏 1 小节 → 瀑布音符落线 → 按键判定 Perfect/Good/Miss + 连击
  → 鼓垫：切鼓垫 → 8 垫捏合连打（或键盘映射/ MIDI 鼓）→ 节奏谱跟打
  → 随时开 W2 看谱面/正确率/错音 Top5/7 日曲线；可录音回放
  → 暂停/重开/结束走确认；Esc/手柄 B 按返回优先级逐层关闭
```

### 3.3 S0 启动与首屏

1. `MusicApplication.onCreate` 初始化 `MusicController`：IO 线程加载 `music_settings` 与 `music-stats.json`（主文件 → `.bak` → 空库，损坏隔离 `.corrupt-*`）；`SampleBank` 异步加载 assets 采样（首帧不等待音频）；`MidiController` 注册设备回调并枚举已连接设备。
2. `launch { DefaultWindowContainer { MusicDesk() } }` 建 W1；首帧即渲染键盘与默认曲目标题（不依赖存储/音频加载）；采样未就绪时按键走兜底合成音，就绪后无缝切换。
3. W1 首屏布局自上而下：顶栏（品牌「MusicSpace 空间音乐」+ W2 状态点 + 语言「中/EN」+ 设置齿轮）；模式分段（钢琴/鼓垫/听句回奏）；曲库行（曲名 + 难度点 + 模式分段（自由/跟练/节奏）+ 速度滑块 + A-B 循环）；中央演奏区（钢琴键盘或鼓垫，占窗高约 55%）；瀑布/提示层（节奏模式覆盖键盘上方）；底部控制条（开始/暂停、重开、录音、节拍器开关、W2 按钮）；Augment 胶囊同步。
4. 首次启动显示可关闭引导条（不遮罩、不阻断）；无运行时权限弹窗（USB MIDI 授权仅在插入设备并打开时由系统弹出）；空间输入服务异常时手柄/键盘/MIDI 仍可操作。

### 3.4 S1 选曲、模式与速度配置

1. **曲库选择**：捏合曲名行展开 `ScorePicker`（W1 内 bounded 列表或 Subwindow 式弹层）：每首卡片含中/英标题、来源标注（传统/公版作曲家/原创）、难度 1–3 点、BPM、时长；选中后 W1 键盘视图自动切换到覆盖该曲音域的键位区间（必要时提示「已自动移位到 C 调区间」，用户可手动八度移位）。
2. **模式选择**：自由/跟练等待/节奏跟弹分段控件；切换模式不丢失当前曲与速度；RUNNING 中切换需先暂停（控件在播放中禁用并提示「暂停后切换」）。
3. **速度**：滑块 40–200 BPM（步进 1）+ 0.5×/0.75×/1.0× 快捷档；节奏模式下速度同时改变瀑布下落提前量与 `BeatClock`；键盘聚焦滑块时 `←/→` ±1 BPM（Shift ±5）。
4. **A-B 循环**：在谱面条上设起点/终点小节（两个 60 dp 按钮或在 W2 谱面点击小节标记），循环区间在 `BeatClock` 到达终点时跳回起点；跟练模式下循环区间内逐句推进。
5. 所有配置经 Controller reducer 更新 `MusicSettings` 并原子持久化；杀进程恢复上次曲目/模式/速度/键位映射/音量。

### 3.5 S2 空间钢琴弹奏（核心交互）

1. **注视/射线悬停**：键的 `spatialHoverEffect` 给出高亮与轻微上浮；悬停不发声（避免视线扫过即响的噪音）；`semantics` 播报「C4，MIDI 60，弹奏」。
2. **触发按下**：裸手捏合或手柄扳机在键热区内按下 → 立即发 `NoteOn(pitch, velocity=按压力度映射? 面板输入无力度，固定 velocity=96；MIDI/键盘可带力度)`：①`InstrumentPlayer.noteOn` 播采样；②键体下沉 + 声波青发光 + 涟漪；③`SpatialHapticFeedback` 短脉冲（可关）；④若处于跟练/节奏模式，把事件送 `Judger`。
3. **释放**：捏合松开/扳机松开/指针抬起 → `NoteOff`：键体回弹、发光衰减；采样为自带衰减的短/中长音，不做硬截断（长音采样自然衰减；若未来引入可控合成器再做 release 包络）。
4. **多点和弦**：Compose `pointerInput` 维护 `pointerId → key` 映射，多个指针同时落在不同键上各自触发；裸手双手在面板上的多点映射是否完整可用，与 focusspace §3.8 同一真机验证点（Day9 spike 回写）；**即使多点指针不映射，手柄多键? 手柄只有一个扳机——和弦经物理键盘多键或 USB MIDI 键盘完整可用，眼手单音旋律路径不受影响**，故和弦是增强而非验收硬门禁。
5. **快速连弹**：每次 NoteOn 独立触发采样与动画，动画/采样「重启」而非排队；`SoundPool` maxStreams=32 覆盖 10 指和弦 + 连弹重叠；连弹 50 次计数与事件流逐次一致。
6. **键盘映射弹奏**：物理键盘按下映射键 = NoteOn（用 `KeyEvent.ACTION_DOWN` 且忽略系统重复 `repeatCount>0` 的自动重复，或按 repeat 触发? 规范：首次 down 触发，长按不自动重复音符；释放 NoteOff）；映射方案见 3.11，设置中可在「标准/ alternate」两套间切换（v0.1 不做逐键自定义）。
7. **异常兜底**：音频引擎初始化失败/采样缺失时，按键仍有视觉、触觉与判定，并用 `AudioTrack` 实时合成兜底音或静默降级；W1 顶部状态条显示 `audio_degraded`（音频降级，弹奏与判定仍可用），不弹阻断对话框、不崩溃。

### 3.6 S3 鼓垫与节奏玩法

1. 切到鼓垫模式：键盘区替换为 2×4 垫阵（每垫自绘：圆形/圆角垫面 + 乐器图标 + 名称 + 映射键提示），垫面有各自配色（底鼓深青、军鼓紫、踩镲银灰、通鼓蓝、拍手橙、木鱼琥珀、镲金、合成 pluck 青）。
2. 击垫反馈链与钢琴同构（声/形变/闪光/触觉/计数）；鼓采样来自 Kenney Impact Sounds 选品（CC0，`~/Developer/Personal/pico-asset-library/kenney/impact-sounds/`，CATALOG §8.1 登记 130 OGG）与 `gen_instruments.py` 合成兜底；选品按文件名与 ffprobe 时长初筛，**具体 8 个文件的听辨确认由用户在 Day3 完成（Agent 不具备听辨能力，标待人工确认）**，未确认前用合成鼓音保证功能完整。
3. 节奏模式：选鼓谱 → 开始后 1 小节节拍器前奏 → 音符（按垫位分轨颜色）沿 3D 感轨道/平面下落至判定线；到达窗口内击对应垫判定；判定文字浮现在垫上方（Perfect 金/Good 绿/Miss 红 + 「漏」），连击数在垫阵上方；Miss 不中断谱面（与跟练等待模式区分），统计进 W2。
4. 听句回奏迷你模式（回声花园式）：进入后 W1 显示 3–5 个「音株/音垫」（复用钢琴高音区 3–5 键或鼓垫前 3 垫），控制器按固定种子播放一句 3–5 音动机（采样发声 + 对应键依次高亮 + 编号脉冲），随后玩家在同一组键上回奏；逐音比对，正确则下一句加长一音，错误可「重听本句」；静音/无音频设备时键上编号与脉冲仍完整呈现乐句（SPATIAL_GAME_STUDIES「静音通关」验收口径）。该模式是 < 3 分钟实录的备选钩子。

### 3.7 S4 练习判定与统计闭环

1. **跟练等待**：`PracticeController` 持有 `Score` 游标；目标音 `ScoreNote` 高亮；玩家事件音高 == 目标音（允许八度? MVP 不允许，按精确 MIDI 号；设置中可开「允许同八度」宽松档）→ 推进游标、记 Correct、播放该音（玩家自己弹的音即反馈，不额外叠播放）；音高不符 → 记 `Wrong(expected, actual)`、错音计数 +1、目标键加强闪烁、播一次低音量柔和错误提示音（自合成，可关），游标不动；一曲结束进完成面板（正确率、用时、错音 Top3、「再练一次/下一首/看统计」），写 `PracticeSession` 到 `music-stats.json` 并刷新 W2。
2. **节奏跟弹**：`Judger.judge(eventTimeNs, note)` 以 `BeatClock` 的目标时间戳为基准：`|Δ| ≤ perfectWindow`（默认 80 ms）= Perfect；`≤ goodWindow`（默认 160 ms）= Good；超过 goodWindow 或谱面时间越过窗口仍无事件 = Miss（由时钟 tick 扫描产生，不依赖玩家输入）；早于 Perfect 窗口的事件按 Good 或忽略? 规范：早于目标 160 ms 内记 Good（Early 标记），更早的击键不消费音符（自由击键发声但不判定）；判定窗口三档（宽松 120/240、标准 80/160、严格 50/100 ms）在设置切换并持久化；**窗口数值是初始设计值，Day9 真机用延迟探针与真人弹奏校准后冻结，校准记录入 soak 报告**。
3. 统计口径：正确率 = (Perfect+Good×0.6? 不做加权，直接按「命中数/总音符数」，Perfect 与 Good 分列)；错音 Top5 只统计跟练模式的 Wrong 事件按 `expectedPitch` 聚合；最佳连击为节奏模式连续命中（Miss 断连）；练习分钟按会话活跃时长（暂停不计）。

### 3.8 S5 MIDI 键盘接入流程

1. 启动/插入：`MidiController` 收到 `DeviceCallback.onDeviceAdded` → 枚举 `MidiDeviceInfo`，若有输入端口则 `midiManager.openDevice(deviceInfo, listener, handler)`，打开成功后取 `MidiInputPort`? （应用作为接收方：`MidiDevice.openInputPort`? Android MIDI 中应用通过 `MidiManager.openDevice` 得到 `MidiDevice`，再 `device.openInputPort(portNumber)` 得到 `MidiInputPort` 用于发送；接收用 `MidiReceiver` 经 `device.getReceivers()`? 实际 API：`MidiDevice` 有 `openInputPort`（App 向设备发）与 `openOutputPort`（设备向 App 发，返回 `MidiOutputPort`，其 `connect(MidiReceiver)`）。实现时按 API 23 文档正确接线，`MidiParserTest` 锁定字节解析。）
2. 设备状态进设置 Subwindow 与 Augment（可选小图标）：「MIDI：<设备名> 已连接」；设备拔出 → 状态更新、正在响的音按 NoteOff 清理、不崩。
3. MIDI Note On 的 velocity 映射到采样音量与键发光强度（`velocity/127` 线性 + 最小音量 0.2）；MIDI 键盘的真实按键动作不驱动屏幕键的物理下沉（屏幕键只做发光/高亮反馈），视觉与声音时序以 MIDI 事件到达时间为准。
4. 若用户 MIDI 键盘自带音源/扬声器，引导文案说明「本应用声音由头显/USB DAC 输出；若键盘自带发声请在键盘上关闭本地音色以避免双重声音」（双语提示，不检测第三方设备能力）。

### 3.9 S6 录音回放与 S7 多窗/返回

- **录音**：底部「录音」按钮捏合或按 `R`? （`R` 为重开，录音用 `Ctrl+R`? 全局键位见 3.11：录音 `F9` 或按钮；避免与弹奏键冲突）开始/停止；录音中按钮变红 + Augment 显示 `REC 00:32`；停止后会话入列表（W2 底部「最近会话」与设置内「录音会话」），每条可回放/删除（删除走确认卡）。
- **回放**：打开会话 → Controller 进入 `ReplayState`，用会话事件时间戳经同一 `InstrumentPlayer` 与键盘高亮通道回放；回放中禁用判定与输入录音；可暂停/停止。
- **W2**：W1「统计」按钮 → `LocalSpatialNavigator.openWindowContainer("music_stats", "music_stats", Bundle())`；W2 只读收集同一 `MusicController.state`；关闭调 `closeWindowContainer`；开关幂等。
- **返回优先级**（`BackHandler` + `OnBackInvokedCallback`，Activity `configChanges` 全配置不重建）：W2 获焦 Esc/手柄 B 先关 W2；设置 Subwindow 开时先关设置；曲库弹层/确认卡开时先关弹层；播放中按返回弹「停止本次练习？」确认；根页面再返回 = 系统关闭应用。`Application.onStop` 强制落盘设置与统计/会话索引。

### 3.10 文案与错误状态原则

所有提示为完整中文句子 + 可执行下一步，双语键表覆盖，典型键：`mode_piano`（钢琴）、`mode_drums`（鼓垫）、`mode_echo`（听句回奏）、`practice_free`（自由演奏）、`practice_follow`（跟练等待）、`practice_rhythm`（节奏跟弹）、`judge_perfect`（Perfect）、`judge_good`（Good）、`judge_miss`（Miss）、`wrong_note`（错音：应为 {expected}，你弹了 {actual}）、`midi_connected`（MIDI 已连接：{device}）、`midi_none`（未发现 MIDI 键盘，可用屏幕琴键或电脑键盘弹奏）、`audio_degraded`（音频引擎降级，仍可弹奏与判定）、`session_saved`（录音已保存）、`stats_empty`（完成第一首练习后，这里会出现统计）、`usb_host_hint`（若 MIDI 键盘未识别，请检查 USB-C 连接与转接头）。不使用弹窗式错误打断演奏；异常用 W1 顶部状态条或胶囊小字。

### 3.11 输入等价映射表

| 操作 | 裸手眼手 | 手柄 | 物理键盘 | USB MIDI |
| --- | --- | --- | --- | --- |
| 菜单/分段/滑块/窗口 | 注视 hover + 捏合 | 射线 + 扳机 | Tab + Enter/Space；滑块 ←/→ | 不适用 |
| 钢琴键（下八度 C3–B3 白/黑键） | 注视键 + 捏合按下/松开 | 射线指键 + 扳机 | `Z`(C3) `S`(C#3) `X`(D3) `D`(D#3) `C`(E3) `V`(F3) `G`(F#3) `B`(G3) `H`(G#3) `N`(A3) `J`(A#3) `M`(B3) | MIDI 48–59 对应键 |
| 钢琴键（上八度 C4–…） | 同上 | 同上 | `Q`(C4) `2`(C#) `W`(D) `3`(D#) `E`(E) `R`(F) `5`(F#) `T`(G) `6`(G#) `Y`(A4) `7`(A#4) `U`(B4) `I`(C5) | MIDI 60–72（C4–C5） |
| 鼓垫 1–8 | 注视垫 + 捏合 | 射线 + 扳机 | `1`–`8`（或 `A S D F G H J K` 备选档） | MIDI 鼓音符（默认映射 36/38/42/45/47/39/49/51，可在设置看映射表） |
| 开始/暂停 | 底部主 CTA 捏合 | 扳机 | `Space`/`Enter`（主 CTA 聚焦或全局） | MIDI 播放控制? 不映射 |
| 重开 | 重开按钮 | 按钮 | `R` | — |
| 节拍器开关 | 开关控件 | 扳机 | `M` | — |
| 录音 | 录音按钮 | 扳机 | `F9` | — |
| 打开/关闭 W2 | 「统计」按钮 | 按钮 | `S` 开；`Esc` 关 | — |
| 设置 | 齿轮 | 扳机 | `G` 开；`Esc` 关 | — |
| 八度移位 | 键盘区 `‹ 八度 ›` 按钮 | 按钮 | `[` / `]` | — |
| 结束/确认/退出 | 确认卡 / 系统返回 | B/Y | `Esc` 同一返回处理器 | — |
| 语言切换 | 顶栏「中/EN」 | 按钮 | Tab 到按钮 Enter | — |

> 键位映射的物理键盘方案与主流网页钢琴（如虚拟钢琴常用映射）同构，属通用交互事实，不复制任何特定应用的键位表；MIDI 鼓映射采用 General MIDI 打击乐常用号（36 底鼓、38 军鼓、42 闭镲、45 通鼓、47 中通、39 拍手、49 吊镲、51 叮镲），这是 MIDI 标准约定（MMA General MIDI），实现时在 `DrumMap` 常量中注明。
>
> 本表两处冲突须在 T7/T10 冻结时消解并回写：①全局快捷键 `R`（重开）、`M`（节拍器）、`S`（开 W2）、`G`（设置）同时是上表音符键（分别对应 F4=MIDI 65、B3=59、C#3=49、F#3=54），不得一次按键同时触发音符与全局动作；须按焦点上下文或修饰键仲裁（建议全局动作改用 F 键/Ctrl 组合，或仅在对应控件聚焦时响应），§11.4 键盘验收矩阵同步。②鼓垫身份序为底鼓/军鼓/踩镲/通鼓/拍手/木鱼/镲/合成 pluck，而默认 GM 输入号序列 36/38/42/45/47/39/49/51 含中通 47 与叮镲 51、不含木鱼与 pluck；`DrumMap` 须明确「GM 输入号→垫索引」与「垫自身音色」的关系（如木鱼改映射 GM 76/77 高音/低音木鱼，pluck 不占 GM 打击号），并由 `MidiParserTest` 断言锁定。

---

## 4. 多窗口方案

### 4.1 窗口拓扑与信息架构

本产品是**纯 Planar 面板应用，不使用 Stage/Full Space 3D 键盘**（v0.1 全部乐器为窗内 Compose Canvas/布局；Full Space 3D 空间键盘与 MR 真琴标定列 v2）。这与 focusspace/cloudbreath 已验证的拓扑同构：演奏、谱面、设置、状态各有表面，W1+W2 同屏满足大赛多窗口红线，且不依赖未验证的 Stage 多表面同屏。

**W1 演奏台（根窗口，默认 1280×820 dp）** 信息架构（单屏，模式分段切换主区，不设多 TabBar 导航）：

```
┌ MusicSpace 空间音乐 · 午夜录音棚 ──────── [统计●] [中/EN] [设置] ┐
│ 模式 (钢琴) (鼓垫) (听句回奏)   曲: 小星星★☆☆ [自由|跟练|节奏]  │
│ 速度 ──●──── 96 BPM  (0.5×/0.75×/1.0×)   A-B: 1–8 小节 [设]    │
│ ┌──────────────────────────────────────────────────────────┐ │
│ │  瀑布提示层（节奏模式：音符落向判定线；跟练：目标键呼吸光）  │ │
│ │                                                          │ │
│ │   白键  C4  D4  E4  F4  G4  A4  B4  C5 ...（可切 25/37/49）│ │
│ │   黑键   ♯   ♯   ♯   ♯   ♯ ...（按下下沉+声波青涟漪）      │ │
│ └──────────────────────────────────────────────────────────┘ │
│ 判定: Perfect x12  Good x3  Miss x0   连击 x17   错音 Top: E4×2│
│ [开始/暂停] [重开 R] [录音 F9] [节拍器 M]        八度 [‹] C4 [›]│
│ Augment 胶囊：跟练 · 小星星 第 3/8 小节 · 96 BPM · 最近: 正确  │
└────────────────────────────────────────────────────────────────┘
```

- 钢琴模式键盘区用 `BoxWithConstraints` 按窗宽计算白键宽（音域与键数与 §2 第 4 项、§3.11 一致：25 键 C3–C5（MIDI 48–72）= 两个八度 + 1，白键 15、黑键 10；37 键 C2–C5（MIDI 36–72）含 22 白键；49 键 C2–C6（MIDI 36–84）含 29 白键；具体常量以 `PitchRange` 与 `PitchTest` 锁定，UI 按白键数均分）；窗口缩到最小 1080×640 时白键宽仍 ≥ 56 dp、键高 ≥ 180 dp，标签可关。
- 鼓垫模式主区为 2×4 大垫 + 节奏轨道层；听句回奏模式为 3–5 个音株键 + 乐句编号脉冲。
- 深色玻璃用 `spatialGlassSurface` 令牌；「实底高对比」开启时改不透明深靛 `#0B0F22` + 实色边；玻璃边只用渐变反光，无黑色描边。

**W2 谱面统计窗 `music_stats`（760×900 dp）**：标题 + 关闭；当前曲卡（双语标题、来源标注、难度点、BPM、进度条、当前小节/总小节、音符序列条横向滚动，当前音高亮并显示音名/简谱）；本次判定四格（Perfect/Good/Miss/正确率）+ 最佳连击；错音 Top5 横条（音名 + 次数，条尾数值，不仅靠颜色）；近 7 天练习分钟 Canvas 柱图（柱顶数值、今日主色）；最近会话 LazyColumn 20 条（日期、曲名/自由演奏、时长、事件数、回放/删除）。

**设置 Subwindow（380 dp，Right）**：语言；音色（钢琴采样为默认且唯一完整项；若生成 2–3 套变体则分段可选并即时试音）；主音量滑块；节拍器开关与音量；判定窗口三档；键盘映射方案（标准/备选）；默认八度移位；实底高对比/大字号/减少动效/触觉开关；MIDI 设备状态与刷新；音频引擎状态（SoundPool/降级/Oboe 路径，真机报告用）；关于（版本、MIT、第三方许可、CC0 素材致谢、合成脚本说明、仓库地址；`{{联系邮箱}}` 与 `{{隐私政策网址}}` 由用户填写）。

### 4.2 状态共享与窗口生命周期

```
MusicApplication (Application)
  └─ MusicController (app 单例, StateFlow<MusicState>; 主线程 Handler 驱动 BeatClock tick; 单线程 IO Executor)
       ├─ MusicSettingsStore    (SharedPreferences "musicspace_settings")
       ├─ MusicStatsStore       (filesDir/musicspace/music-stats.json：PracticeSession + 按日分钟 + 错音聚合，原子写+bak)
       ├─ SessionStore          (filesDir/musicspace/sessions/*.json 录音事件)
       ├─ MusicKernel           (Pitch/Score/BeatClock/Judger/PracticeStats 纯 Kotlin，Clock 注入)
       ├─ ScoreLibrary          (内置 6–8 首 Score 代码表 + DrumChart)
       ├─ InstrumentPlayer      (SoundPool + SampleBank；降级合成)
       ├─ MetronomePlayer       (SoundPool click)
       ├─ MidiController        (MidiManager + MidiParser；DeviceCallback)
       └─ SpatialHapticFeedback (vendored 矩阵 MIT helper)
W1 MusicDesk (DefaultWindowContainer)          ── collect MusicState / 发 PerformanceIntent
W2 StatsWindow (WindowContainer id=music_stats) ── 只读 collect，不持数据
设置 SettingsSubwindow                           ── 读写 MusicSettings
Augment 胶囊                                     ── collect 精简状态
```

- W2 容器声明不自动打开，由 W1 按钮经 `LocalSpatialNavigator.openWindowContainer/closeWindowContainer` 按需打开固定 id；禁止在点击回调里 `new` 容器；soak 开关 30 次用 `dumpsys window`/`dumpsys activity activities` 核对窗口数恒定（focusspace SPEC §4.2 同一模式）。
- 语言切换只改 `MusicI18n.language` StateFlow，不调用 `AppCompatDelegate.setApplicationLocales`、不重建 Activity，避免窗口与时钟循环重建。
- Activity `configChanges` 覆盖全部配置变化；`OnBackInvokedCallback` 销毁反注册；`Application.onStop` 强制落盘；W1/W2/Subwindow 同进程同单例。
- 窗口移动/缩放走系统标题栏与缩放柄，应用只声明尺寸约束与 `resizeType`；应用内自定义多点手势仅限键盘/鼓垫指针。

---

## 5. 架构与低延迟音频方案

### 5.1 技术栈选型：Kotlin Spatial Compose + 自研音频内核（选定），不选 Unity/WebSpatial

| 维度 | Kotlin Spatial Compose 6.3.4（选定） | Unity Spatial / WebSpatial 路线 |
| --- | --- | --- |
| 与矩阵基线一致 | focusspace/cloudbreath/wordspace 已跑通 6.3.4 壳、多窗、PICO design 控件、触觉 helper、vibelab 云构建；Day1 即可 assembleDebug | Unity 工程与矩阵工具链（spatial-lint/vibelab_check/zero-leak）不通用；Unity Spatial 包版本与 PICO OS 6 适配需另验 |
| 音频/MIDI | `SoundPool`/`AudioTrack`/`android.media.midi` 全部是 Android 原生 API，Kotlin 直接调用；Oboe 可经 JNI/CMake 增量引入 | Unity 音频系统对「按键即响 + 采样级低延迟 + MIDI 事件」需自研插件；Web Audio 在 WebSpatial 的音频焦点/连击延迟/MIDI（Web MIDI 在 Chromium 需权限且 PICO WebView 支持待核）风险更高 |
| 判定内核 | 纯 Kotlin 状态机 + JVM 单测，与 FocusSpace PomodoroEngine/WordSpace SM-2 同模式，可 haiku 扇出 | C# 测试与 CI 另建；节奏判定逻辑无复用 |
| 多窗与眼手 | `DefaultWindowContainer` + 固定 id WindowContainer + Subwindow + Augment + PICO design 控件已验证 | Unity 多窗/Spatial 容器能力与 Kotlin DSL 不同；WebSpatial 多窗模型未在本品类验证 |
| 工期与赛事 | RANKING 估 M 3–5 周；本规格 §13 按 5–6 周排到 Devpost 2027-02-01，含两个真机闸门 | 等于新建引擎工程 + 音频插件 + 打包链路，风险与工期更大 |
| 许可 | 依赖面宽松（AndroidX/Kotlin Apache + PICO 专有 SDK 不入库二进制）；MVP 零 NDK、零 copyleft | Unity 为专有引擎（分发条款另核）；若用 FluidSynth 原生库同样面临 LGPL 合规 |

结论：**MusicSpace 主仓为原生 Kotlin Spatial Compose；音频 v0.1 用 SoundPool 触发采样，Week-1 闸门决定是否提前引入 Oboe；不引入游戏引擎、不引入 Media3（按键音不是文件播放）、不引入 Room/DataStore（JSON + SharedPreferences 足够）。**

### 5.2 仓库与包结构（新建 `musicspace-xr`，以 focusspace/cloudbreath 壳为基线）

```
musicspace-xr/
├── LICENSE                         # MIT（产品代码与原创素材；Copyright (c) 2026 {{发行主体}}）
├── THIRD_PARTY_NOTICES.md          # AndroidX/Kotlin/JUnit、PICO SDK EULA、CC0 素材、Oboe(Apache-2.0 若引入)
├── ASSET_CREDITS.md                # Kenney CC0 选品逐条 + 自合成采样/脚本声明 + 字体/图标许可
├── INSTRUMENT_LICENSE_AUDIT.md     # 音色/曲库许可审计台账（每个外部音频/音符来源一行）
├── README.md / PRIVACY.md / vibelab.yaml
├── build.gradle.kts / settings.gradle.kts / gradle/wrapper/ (8.13) / gradle/libs.versions.toml
├── tools/
│   ├── vibelab_check.py + vibelab_rules.json + test_vibelab_check.py   # 从 cloudbreath/focusspace 复制
│   ├── gen_instruments.py          # 固定种子加法合成钢琴/鼓/click WAV（Python 标准库）
│   ├── audio_latency_probe/        # 真机延迟探针（见 5.4.4）：输出缓冲属性 + NoteOn→play 返回计时
│   └── spatial-lint/               # 从 pico-space-pro-kit-claude 复制（零依赖 Node）
├── scripts/ check-ip-gate.sh / zero-leak-audit.sh / verify-licenses.sh
├── store/                          # R1001 图标 1024²、宽/方海报、详情图、视频
└── app/
    ├── build.gradle.kts
    └── src/main/
        ├── AndroidManifest.xml     # MainPlanarWindow 1280×820；music_stats 容器 meta；R1001；experimental=1；
        │                           # 无 INTERNET/录音/相机权限；uses-feature usb.host 与 vr.headtracking required=false
        ├── assets/instruments/     # piano_<midi>.wav（合成）、drum_<id>.wav（Kenney 选品 ogg 转? 保留 ogg 亦可）、metronome_hi/lo.wav
        ├── assets/scores/          # （可选）若曲表用 JSON 资源；默认代码内 ScoreLibrary
        ├── res/ (values/strings.xml 中文默认, values-en/strings.xml 仅 app_name, drawable/ 自绘矢量, mipmap R1001)
        └── kotlin/io/github/boulea7/musicspace/
            ├── MusicApplication.kt
            ├── platform/ (MusicActivity.kt, SettingsPrefs.kt)
            ├── app/ (MusicController.kt, MusicState.kt, PerformanceIntent.kt)
            ├── domain/ (Pitch.kt, Score.kt, ScoreLibrary.kt, DrumChart.kt, BeatClock.kt,
            │          Judger.kt, PracticeStats.kt, MusicModels.kt, Clock.kt)
            ├── midi/ (MidiController.kt, MidiParser.kt, DrumMap.kt)
            ├── audio/ (SampleBank.kt, InstrumentPlayer.kt, MetronomePlayer.kt,
            │        SynthFallback.kt, AudioFocusHandler.kt; 可选 oboe/ OboeAudioEngine.kt + cpp/)
            ├── data/ (MusicStatsStore.kt, StatsCodec.kt, SessionStore.kt, SessionCodec.kt)
            ├── spatial/ (SpatialHapticFeedback.kt)   # 复制自 cloudbreath/focusspace（MIT）
            ├── i18n/ (MusicStrings.kt, MusicI18n.kt)
            ├── tokens/ (MusicTokens.kt)
            └── ui/ (MusicDesk.kt, PianoKeyboard.kt, KeyCap.kt, WaterfallLayer.kt,
                     DrumPads.kt, EchoMode.kt, ScorePicker.kt, PracticeHud.kt,
                     StatsWindow.kt, StatsCharts.kt, SettingsSubwindow.kt,
                     CompletePanel.kt, ConfirmCard.kt, SessionList.kt)
        ├── test/kotlin/...         # JVM 单测（内核/解析/编解码/i18n/生成器校验）
        └── androidTest/kotlin/...   # 设备测试（Manifest、采样加载、MidiParser 字节、MidiManager 服务）
```

构建基线与 focusspace-SPEC §5.2 记录的 cloudbreath catalog 对齐（AGP 8.13.2、Kotlin 2.1.20、core-ktx 1.13.0、appcompat 1.6.1、annotation 1.7.0、PICO Spatial BOM 6.3.4、junit 4.13.2、org.json 20240303 仅测试）；仓库含 `https://artifact.bytedance.com/repository/Volcengine` 与 google/mavenCentral/gradlePluginPortal，无 `mavenLocal()`；`noCompress += .ogg/.wav`；`jniLibs.useLegacyPackaging=false`。

### 5.3 分层、线程与音频时钟

- 依赖方向 `platform → ui → app(controller) → domain/data → midi/audio(适配器)`；`domain` 为纯 Kotlin（不 import Android），时钟注入，JVM 可测；`midi/MidiParser` 也是纯字节解析（输入 `ByteArray`/事件序列），可 JVM 测试；UI 只收集 `StateFlow` 与发 intent，不直接碰 `SoundPool`/`MidiManager`/文件。
- **双时钟分离（本品类关键设计）**：①`BeatClock` 是谱面/节拍时钟，基于注入的单调 `Clock.nanoTime()`（真机为 `System.nanoTime()`），把 BPM 与拍位换算为目标纳秒时间戳，暂停时记录剩余、恢复时重建截止；②判定时钟用**输入事件到达时的同一单调时钟**打戳（MIDI 接收回调、Compose 指针事件、键盘 KeyEvent 都在入口取 `nanoTime`），`Judger` 比较两个时间戳，**判定结果不依赖音频输出延迟**——即使扬声器缓冲有 30 ms，评分仍反映玩家按键与谱面时钟的偏差。音频渲染是第三个独立消费者，其延迟只影响听感，不污染分数。
- 线程：主线程 `Handler` 以 30 ms（约 33 Hz）驱动 `BeatClock.tick` 扫描 Miss 与瀑布重绘（瀑布动画用帧时间戳，不依赖 tick 频率）；文件 IO/JSON/采样加载走单线程 `Executor`；MIDI 回调在 Android MIDI 接收线程，只做解析与事件入队（`ConcurrentLinkedQueue` 或直接 post 到主线程 Controller），不在 MIDI 线程做 UI/文件；`SoundPool.play` 本身异步。
- 渲染：全部 Compose Canvas 2D（键盘、瀑布音符、垫阵、粒子、图表）；活动瀑布音符上限 64 个、粒子上限约 40，超出复用；`reduceMotion` 关闭粒子与弹簧。
- 资源生命周期：`SoundPool` 在 Application/Controller 生命周期创建、`release` 在应用退出路径；采样资产在 `assets/` 不做运行时下载；若引入 Oboe，音频流在 `MusicController` 启动时 open、`onTerminate`/测试外 close，回调线程不分配内存。

### 5.4 低延迟音频方案（Android API 选型、延迟预算与风险）

**需求分解**：乐器类应用对音频的要求不是「播放文件」而是「事件→发声」的低延迟与高复音：①按键到出声的端到端延迟直接影响演奏手感与节奏稳定；②钢琴和弦需 ≥ 10 个重叠音 + 连弹重叠，鼓垫 8 路 + 判定提示音；③节拍器与旋律共用时钟但渲染独立；④长时运行无音频句柄/流泄漏；⑤设备路由不确定（头显扬声器 / USB-C DAC / 蓝牙）。

**Android 上可用的低延迟音频 API（2026-12-04 官方文档/上游 LICENSE 核验）**：

| API / 库 | 引入与许可 | 低延迟能力 | 在 MusicSpace 的角色 | 风险与限制 |
| --- | --- | --- | --- | --- |
| `SoundPool`（Android 框架，API 1+） | 平台 API，AOSP Apache-2.0 | 为短音效设计：预加载采样、多流（`maxStreams`）、`play()` 异步触发，内部走低延迟音频路径；适合 ≤ 数秒的触发式采样 | **v0.1 主渲染路径**：钢琴/鼓/节拍器采样全部预载 | 采样须预加载到内存；不支持实时合成流式渲染与逐样本效果；流数耗尽会丢音；实际输出缓冲延迟随设备/路由变化，**Space Pro 实测值待核**；OGG 解码在加载期完成，播放期不应解码 |
| `AudioTrack`（框架，API 3+；`PERFORMANCE_MODE_LOW_LATENCY` 经 `AudioTrack.Builder.setPerformanceMode` 建议式请求，API 26+） | 平台 API | 流式 PCM 写入，低延迟模式请求小缓冲；可写实时合成数据 | 合成兜底音（SoundPool 失败时）；v0.2 自研 Kotlin 合成器候选 | Kotlin/Java 写音频回调有 GC 抖动风险，需预分配缓冲、回调内零分配；`setPerformanceMode` 是 advisory（官方参考页原文「advisory request」），设备可能不满足 |
| **AAudio**（NDK C API） | Android **O（8.0，API 26）引入**，官方指南原文「AAudio is a new Android C API introduced in the Android O release… designed for high-performance audio applications that require low latency」；`AAUDIO_PERFORMANCE_MODE_LOW_LATENCY` 与异步回调（来源 `https://developer.android.com/ndk/guides/audio/aaudio/aaudio`，2026-12-04 curl 核验） |  Android 原生最低延迟路径之一，支持回调模式、低延迟/省电模式、MMAP（设备支持时） | v0.2 实时合成引擎底层；本项目 minSdk 32 全覆盖 API 级别 | 需 NDK/C++/JNI；PICO OS 6（Android 16）上的路由、缓冲与 MMAP 支持未在本机实测，**待核** |
| **Oboe**（Google 官方 C++ 库） | 仓库 `google/oboe`，本次取 `https://raw.githubusercontent.com/google/oboe/main/LICENSE` 核验为 **Apache-2.0**；README 原文「compatible with API 16 onwards」「Chooses the audio API (OpenSL ES on API 16+ or AAudio on API 27+) which will give the best audio performance」；官方有节奏游戏 codelab「Musical game using Oboe」（`https://developer.android.com/codelabs/musicalgame-using-oboe`） | 对 AAudio/OpenSL ES 的简化封装，提供低延迟流、回调、延迟查询；节奏游戏官方参考 | **Week-1 闸门备选/ v0.2 主引擎**：若 SoundPool 实测不达标，用 Oboe 写触发式采样混音或轻量加法合成 | 引入 NDK/CMake 与自研 `.so`，须满足 16 KB ELF 对齐（`p_align ≥ 0x4000`）；Vibe Lab 云构建是否支持 NDK 需在 Day1 用最小 Oboe 工程验证（**待核**，VIBELAB_RULES 白名单只明确公开 Maven 与 PICO 仓库）；集成方式（源码 vendoring 保留 LICENSE/NOTICE 还是 Maven 坐标）Day1 核验 |
| OpenSL ES（NDK） | API 9+，老旧 C API | Oboe 在 API 27 以下的回退 | 不直接使用（minSdk 32 不需要） | 接口繁琐、延迟与兼容性历史问题多（Oboe README 有 AndroidAudioHistory） |
| `MediaPlayer` / Media3 | 框架 / Apache-2.0 | 文件播放，启动与seek延迟高 | **不用于按键触发**；仅未来回放音频文件时考虑 | 按键即响场景延迟不可接受 |
| `android.media.midi.MidiManager` | API 23（官方参考页「Added in API level 23」） | USB/BLE MIDI 事件输入 | MIDI 键盘接入（§3.8/§5.5） | Space Pro USB-C host 枚举与供电待真机核；BLE MIDI 延迟/丢音符风险 |
| FluidSynth（可选合成器） | 上游 `LICENSE` 本次取 `https://raw.githubusercontent.com/FluidSynth/fluidsynth/master/LICENSE` 为 **GNU LGPL v2.1** | 完整 SF2 软件合成，音色丰富 | 仅 v0.2 评估；若用必须以未修改动态库独立 `.so` 加载、附 LGPL 全文与源码获取/可替换声明，或改用自研合成 | LGPL 义务与 MIT 主仓分发、Vibe Lab 云构建、未来商店分发的合规成本；SF2 音色库许可需逐个审计（本机资产库无任何 SF2/钢琴采样，本次 `find` 检索 `*.sf2/*soundfont*/*piano*` 在 `pico-asset-library` 与 `~/Developer/Personal` 浅层均无命中） |

**延迟预算与测量（目标值，非实测承诺；所有数字在 Day2/Day9 真机测量后回填）**：

| 环节 | 预算/目标 | 测量方法 |
| --- | --- | --- |
| 面板输入 → Controller 事件时间戳 | ≤ 1 个帧周期量级（90 Hz 帧周期 11.1 ms；Compose 指针事件通常在当帧派发） | 代码入口打 `nanoTime`；Perfetto 抽查输入到重组 |
| 事件 → `SoundPool.play()` 调用返回 | < 1 ms（API 调用本身） | `audio_latency_probe` 插桩统计 |
| SoundPool → 扬声器出声（设备输出缓冲+路由） | 目标端到端「按键到出声」≤ 30 ms（SoundPool 路径设计目标）；Oboe/AAudio 路径目标 ≤ 20 ms（与本仓蓝图 §#10 第 359 行「往返音频延迟压至 <15 ms」的**目标**口径一致，该值是蓝图目标而非本机实测） | 探针读取 `AudioManager.getProperty(PROPERTY_OUTPUT_FRAMES_PER_BUFFER)` 与 `PROPERTY_OUTPUT_SAMPLE_RATE` 估算缓冲时长；`dumpsys media.audio_flinger`/`dumpsys audio` 看实际输出；有条件用「屏幕闪烁+内录/高速摄像」测物理出声（用户执行） |
| 判定时钟偏差 | 判定只比输入戳与谱面时钟，目标判定抖动 ≤ ±5 ms（线程调度） | `MusicKernelTest` 假时钟 + 真机 logcat 时间戳分布 |
| 复音/流 | SoundPool `maxStreams=32`；同时发声采样实例峰值 ≤ 24（10 指和弦 + 连弹重叠 + 节拍器） | soak 连弹段 logcat 无 `SoundPool` 流耗尽/错误；`dumpsys media_player`/音频句柄计数 |
| 音频线程/回调 | 若引入 Oboe：回调内零分配、固定缓冲、回调线程优先级由 Oboe 处理 | Perfetto 音频轨道；soak 30 分钟无 underrun 日志 |

**决策闸门（Week-1，Day2 真机 spike，用户执行 adb/佩戴，Agent 出探针与判据）**：

1. **闸门 A（音频）**：在 Space Pro 上跑最小 SoundPool 探针（加载 49 个合成 WAV、连弹/和弦、读输出缓冲属性、记录 play 返回与 logcat 错误）。通过标准（建议）：连弹 50 次无丢音/无流错误、主观按键延迟可接受（由至少 1 名有乐器经验者盲评 0–10 延迟感，≥ 7 分）、估算输出缓冲 ≤ 约 20 ms 量级。若不达标 → v0.1 直接引入 Oboe（Apache-2.0）做采样混音引擎（任务 T6b），并先验证云构建 NDK 可行性；若 Oboe 路径在 SM8850P/PICO OS 6 仍异常 → 保留 SoundPool 但把节奏判定窗口放宽并在商店说明，不阻塞提交。
2. **闸门 B（MIDI）**：用用户自有 USB MIDI 键盘（若有；硬件有无待用户确认）经计算盒 USB-C/转接头连接，验证 `MidiManager` 枚举、Note 事件、热插拔与供电；记录设备型号（报告中脱敏，不写序列号）与 Android MIDI 服务 dump。无硬件则闸门标记「未测」，MIDI 功能保留代码与单测，v0.1 以虚拟键/键盘/手柄交付，MIDI 列为「已实现待真机验证」并在 README 写明。
3. 两个闸门的实测结论必须回写本节与 §14 风险表，再冻结音频架构与判定窗口默认值。

**音频风险清单**：①PICO OS 6 音频路由（头显扬声器 vs 计算盒 3.5mm/USB-C DAC vs 蓝牙）与缓冲大小未知（待核）；②蓝牙音频高延迟/单声道塌陷是本仓 [`../PITFALLS_AND_HARDWARE_BUGS.md`](../PITFALLS_AND_HARDWARE_BUGS.md) 已记录的社区高频陷阱域（该文主要记录 PICO Connect 麦克风问题，但蓝牙/AudioFlinger 缓冲风险同源），故演奏监听默认走机身扬声器/有线；③音频焦点被系统或其他应用抢占；④SoundPool 在 Spatial 多窗进程中的调度与后台限制（MVP 不做后台演奏，摘头显即暂停）；⑤若引入 `.so` 必须 16 KB 对齐并过 `vibelab_check.py`；⑥不劫持系统音频、不静音 `STREAM_MUSIC`（蓝图 §#10 第 367 行防坑）。

### 5.5 MIDI 架构要点

- `MidiParser`（纯 Kotlin）：把 MIDI 字节流解析为 `MidiMessage`（status、data1、data2、timestamp），覆盖 Note On/Off、Velocity、Program Change、Control Change（忽略或仅记录）、Running Status（若设备使用）；`MidiParserTest` 用构造字节序列与真实设备抓包样本（用户提供、脱敏）锁定。
- `MidiController`（Android 适配器）：`MidiManager` 生命周期、设备枚举/回调、端口连接与接收线程；解析结果经主线程 `MusicController.onPerformanceEvent(PerformanceEvent(source=MIDI, pitch, velocity, nanoTime))`，与虚拟键/手柄/键盘事件同流。
- USB host 权限：Android USB 设备访问需 `UsbManager.requestPermission` 系统弹窗；MIDI 设备通常经 `android.media.midi` 框架直接可用（框架内部处理 USB），若个别设备走 USB 权限则按系统流程；不声明存储/相机权限。
- 蓝牙 MIDI：Android MIDI 框架对 BLE MIDI 设备的支持路径与 PICO OS 6 行为待核；代码不区分传输层，框架可见即可用。

### 5.6 与矩阵其他产品的边界

- 与 **FocusSpace**（`focusspace-xr`，并行规格）：无代码/构建依赖；复制其 `SpatialHapticFeedback` 与 vibelab/spatial-lint 工具链（MIT），音频模式不同（FocusSpace 是 MediaPlayer 混音 + SoundPool 木鱼，MusicSpace 是低延迟触发乐器），不共享音频代码。
- 与 **WordSpace**（`wordspace-xr`，Apache-2.0 在建）：复用 Spatial Compose 面板规范、双语键表模式与持久化模式（思路/helper 可复制，许可兼容）；无运行时依赖。
- 与 **GazeDrop**（`gazedrop-xr`）：MVP 不做 MIDI 导入；v1.1 约定两个稳定边界——`Downloads/GazeDrop/*.mid` 的 SAF 访问与 `audio/midi`/`*/*` 分享 Intent，导入后经自研 SMF 解析为 `Score`（SMF 解析器需单测）；与 TraceSpace 的 GazeDrop 边界同构。
- 与 **HoloVoice**（`holovoice-xr`）：二期可做语音跟练提示/中英字幕（如「下一个音是 E4」），不引入麦克风权限与 sherpa-onnx 到 MVP。
- 与 **NetSight**：无直接依赖；MIDI/USB 设备诊断可在二期复用其设备探测思路。

---

## 6. 依赖与许可证表

原则：MVP 运行时依赖面与 focusspace/cloudbreath 已验证基线对齐，**零 NDK、零 copyleft、零网络库**；音频全部为仓内合成产物或本机资产库已核 CC0；第三方代码许可为宽松类或平台专有 SDK（不随仓分发二进制）。下表「核实来源」为 2026-12-04 实际读取的 LICENSE/官方文档/本机台账。

| 依赖 / 资产 | 锁定版本 | 用途 | 许可证 | 核实来源（2026-12-04） |
| --- | --- | --- | --- | --- |
| `com.pico.spatial:bom` 及 core/foundation/ui 各模块 | BOM **6.3.4** | Spatial Compose、窗口/Subwindow/Augment、PICO design 控件、hover/捏合输入链 | **PICO 开发者平台协议专有许可（Spatial SDK EULA），非 OSI 开源**；从 `https://artifact.bytedance.com/repository/Volcengine` 拉 AAR，本仓不提交/不再分发 SDK 二进制，README 写明需 PICO 开发者账号 | 与 focusspace-SPEC §6 同口径；PICO 开发者协议页 `https://developer-cn.picoxr.com/agreement/`；官方样例 `Pico-Developer/PICO-Spatial-SDK-Sample-*` 的 LICENSE 为 Apache-2.0（仅样例） |
| Kotlin stdlib / Gradle 与 Compose 插件 | **2.1.20** | 语言与 Compose | Apache-2.0 | focusspace-SPEC §6 已核验 Maven POM 与 GitHub LICENSE；本仓构建基线读自 `/Users/ln/Developer/Personal/cloudbreath-xr/gradle/libs.versions.toml` |
| `androidx.core:core-ktx` 1.13.0 / `appcompat` 1.6.1 / `annotation` 1.7.0 | 同左 | 兼容与扩展 | Apache-2.0 | Google Maven POM（focusspace-SPEC §6 核验记录） |
| `junit:junit` | 4.13.2（仅测试） | JVM 单测 | EPL-1.0（不进 APK） | 经 `gh api repos/junit-team/junit4/license` 核验（focusspace-SPEC §13） |
| `org.json:json` | 20240303（仅 testImplementation） | 测试 JSON；运行时用 Android 平台 org.json | Public Domain | GitHub `stleary/JSON-java` LICENSE 与 Maven POM（focusspace-SPEC §6） |
| Android 平台 API：`SoundPool`、`AudioTrack`、`AudioManager`、`android.media.midi.MidiManager`（API 23）、`UsbManager`、`Canvas`、`SharedPreferences`、`Vibrator`/SDK 触觉 | API 35（min 32） | 音频触发/兜底、MIDI、USB、绘制、存储、触觉 | Android SDK 许可；AOSP 平台代码 Apache-2.0 | 官方参考页 `https://developer.android.com/reference/android/media/midi/MidiManager`（curl 见 Added in API level 23）；`AudioTrack.Builder` 页 performance mode 原文 |
| **Oboe**（仅闸门触发或 v0.2） | Day1 核验最新稳定版坐标/源码快照 | AAudio/OpenSL ES 低延迟音频 | **Apache-2.0** | 本次 `curl https://raw.githubusercontent.com/google/oboe/main/LICENSE` 返回 Apache License 2.0 全文；README 核验 API 16+ 与 AAudio API 27+ 选择逻辑、节奏游戏 codelab |
| **FluidSynth**（仅 v0.2 评估，MVP 不依赖） | 不锁定 | SF2 合成 | **LGPL-2.1**（动态库 + 合规义务） | 本次 `curl https://raw.githubusercontent.com/FluidSynth/fluidsynth/master/LICENSE` 返回 GNU LGPL v2.1 全文；RANKING §3.12/§5.1 同口径 |
| Kenney Impact Sounds（选 8 个鼓/打击 OGG） | 资产库快照 | 鼓垫音色 | **CC0-1.0** | `/Users/ln/Developer/Personal/pico-asset-library/CATALOG.md` §8.1（第 242 行）：`kenney/impact-sounds/` 130 OGG 全部 CC0，每包保留 License.txt |
| Kenney Interface Sounds / UI Audio / Music Jingles（判定/完成/UI 音，选 ≤ 12 个） | 资产库快照 | UI 反馈、完成短句 | **CC0-1.0** | CATALOG §8.1（第 240–245 行）：interface-sounds 100 OGG、ui-audio 52 OGG、music-jingles 86 OGG 均 CC0 |
| Freesound 温和钟声/风铃（完成面板可选 1–2 个） | 资产库 `audio/freesound/gentle-notification/` | 练习完成提示 | **CC0-1.0** | CATALOG §11.9（第 419–425 行）逐条登记 ID/作者/来源页（如 846674 NikoletB Little Bell） |
| OGA Kalimba Two Notes（`railkill`） | `audio/opengameart/gentle-notification/kalimba-two-notes.wav` | 听句回奏/轻提示可选 | CC0-1.0（上游 CC0/OGA-BY 双许可，库按 CC0 收录） | CATALOG §11.9（第 424 行）；若改按 OGA-BY 使用须署名 |
| 自合成采样：`piano_<midi>.wav`（25/37/49 键音域）、`drum_*.wav` ×8、`metronome_hi/lo.wav` | 本项目 `tools/gen_instruments.py` 固定种子生成并入库 | 钢琴/鼓/节拍器主音色 | **MIT（随产品仓）/ 原创 CC0 奉献**；脚本仅用 Python 标准库（PSF License），不进 APK | 本仓工具与 `app/src/main/assets/instruments/` 产物，git 可复现；库内无钢琴采样/SF2（2026-12-04 `find` 核验为空），故不使用任何第三方钢琴录音 |
| 内置曲谱音符表 6–8 首 | 本项目代码 `ScoreLibrary.kt` | 练习内容 | 音符编排**原创 MIT**；旋律为公有领域（传统民歌/贝多芬/奥芬巴赫等公版作曲家），元数据标注来源 | RANKING §3.12「只能做公版/CC 内容」；每首在 `INSTRUMENT_LICENSE_AUDIT.md` 登记旋律来源与公有领域判断（具体作品的版权状态在提交前由用户/主代理按来源页复核，拿不准的曲目替换为原创练习曲，标「待核」不入包） |
| 图标：Tabler（MIT）/Lucide（ISC）/Phosphor（MIT）精选 SVG 或 PicoIcons | 资产库 `fonts-icons/icons/` 与 `cyber-fan/iconify/` | 乐器/设置/统计图标 | MIT / ISC / 随 PICO SDK EULA | CATALOG §6.2/§6.3（第 175–189 行）：各集 LICENSE 齐备，再分发保留版权声明；MVP 也可全部用自绘 VectorDrawable + PicoIcons，不强制引入 |
| 字体：Noto Sans SC（中文）、Orbitron/Rajdhani（数字/BPM 可选） | 资产库 `fonts-icons/fonts/` | 海报/可选 UI 数字字体 | **SIL OFL 1.1**（随附 OFL.txt；Orbitron 保留字体名） | CATALOG §7（第 221–226 行）；应用内 UI 默认用系统字体，字体主要用于 store 海报脚本（与 focusspace 同管线，Noto Sans SC 已在 cloudbreath `tools/fonts/`） |
| `tools/spatial-lint`（零依赖 Node） | 从 kit 仓复制 | 空间 UI 静态门禁 | 随 pico-space-pro-kit-claude 仓 MIT | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/LICENSE`（MIT）；复制保留文件头 |
| `tools/vibelab_check.py` + rules + 39 测试 | 从 cloudbreath-xr 复制 | Vibe Lab 校验 | 团队自有工具随仓 MIT | `/Users/ln/Developer/Personal/cloudbreath-xr/tools/` |

**明确不引入（MVP）**：FluidSynth/SF2（LGPL，v0.2 评估）、任何 GPL/AGPL 代码（PianoBooster `pianobooster/PianoBooster` 代码经其 `develop/license.txt` 原文确认为 **GPL-3.0-or-later**，只参考交互、严禁拷代码；其 Documentation and Music 为 **CC-BY**，若未来选用其音乐须逐文件核版本并署名，MVP 不依赖）、Noice（GPL-3.0，仅混音思路）、任何 CC-BY-NC 音色/曲谱、Media3/ExoPlayer（无文件播放需求）、Room/KSP/DataStore、Coil/OkHttp（无图片/网络）、Unity/WebSpatial 运行时。Moonrider（`supermedium/moonrider`，本次核验 LICENSE 为 MIT, Copyright © 2018 Supermedium）仅作节奏框架思路参考，不复制其代码与资产。

**许可核验动作（Day1 与 Day10 各一次）**：`./gradlew :app:dependencies --configuration debugRuntimeClasspath > build/deps.txt` + `scripts/verify-licenses.sh` 扫描无 GPL/LGPL/AGPL（若引入 Oboe 为 Apache 无碍；若引入 FluidSynth 则该脚本需识别 LGPL 并触发合规清单而非直接失败）；所有复制文件保留 MIT 头与来源 commit；`ASSET_CREDITS.md`/`INSTRUMENT_LICENSE_AUDIT.md` 与实际文件一一对应；`.gitignore` 含 `*.aar`、`build/`、`.gradle/`、`local.properties`、keystore；不提交 PICO SDK 二进制。

---

## 7. 素材与曲库方案（只用 CC0 / 公有领域 / 原创）

### 7.1 音频素材清单与取件路径

1. **钢琴/马林巴/电钢主音色 = 仓内合成**：资产库 218 条音频记录中没有任何钢琴/乐器采样或 SoundFont（2026-12-04 对 `/Users/ln/Developer/Personal/pico-asset-library` 执行 `find` 按 `*piano*/*drum*/*instrument*/*.sf2/*.sf3/*synth*` 检索，仅命中 OGA 合成器搜索页存档 HTML，无音频资产）；因此 MVP 不依赖外部钢琴录音，由 `tools/gen_instruments.py` 离线合成全套音高 WAV（加法合成 + 包络 + 固定种子），产物与脚本同仓、可复现、许可干净（原创 MIT）。这同时规避了「SF2 音色库必须逐个核许可」（RANKING §3.12）的最大素材风险。
2. **鼓垫 = Kenney CC0 选品 + 合成兜底**：从 `kenney/impact-sounds/`（130 OGG，CC0）按文件名选 8 个最接近 kick/snare/hat/tom/clap/perc/cymbal/pluck 的文件，复制到 `app/src/main/assets/drums/` 并在 `ASSET_CREDITS.md` 登记原始文件名、Kenney 来源页 `https://kenney.nl/assets/impact-sounds` 与 CC0 许可；选品的听辨确认由用户 Day3 完成；未确认前 `gen_instruments.py` 的 8 个合成鼓音作为默认，Kenney 文件作为「真实打击采样」可选音色（设置中不暴露未听辨项）。
3. **UI/判定/完成音**：从 `kenney/interface-sounds/`、`kenney/ui-audio/` 选 6–10 个短音（点击、确认、错误、完成），Freesound `gentle-notification/846674_*` Little Bell 或 OGA `bell-ding-*.wav` 作完成提示；全部 CC0，登记 ID/作者/URL。
4. **节拍器**：脚本合成 hi/lo 两个 click（极短正弦 + 噪声头），原创。
5. **禁止项**：不下载任何来源不明的「钢琴音色包」「MIDI 曲库」；不使用商业游戏/影视原声；不使用资产库中 43 个 CC-BY 音频文件（`CATALOG.md` 登记为 43 个 CC-BY-4.0 文件、分属 4 个署名组：Packsmithy 30、Gregor Quendel 11、Eric Matyas 1、Brylie Oxley 1）除非愿意履行署名且与音乐品类相关——MVP 不选这些文件，避免署名台账膨胀。

### 7.2 曲库合规策略

- **只做「公版旋律 + 原创音符表」**：内置曲目的旋律来自传统民歌或著作权已进入公有领域的作曲家（贝多芬 1827 年逝世、奥芬巴赫 1880 年逝世等，其作品旋律本身无版权；但**具体现代编曲、MIDI 文件、教材编排可能有版权**）。因此我们不下载任何第三方 MIDI/乐谱文件，而是由实现者按公开的旋律音高自行编写 `ScoreNote` 序列（原创编排，MIT），并在审计表中逐首记录：标题、旋律来源、公有领域判断依据、音符表编写人（本项目 Agent/用户）、日期。
- 首批 6–8 首的候选与风险分级：《小星星》（传统民谣，最稳）、《欢乐颂》（贝多芬《第九交响曲》主题，公版）、《茉莉花》（中国传统民歌，公版）、《康康舞曲》主题（奥芬巴赫《地狱中的奥菲欧》，公版；只取最知名 8–16 小节动机）、《致爱丽丝》开头动机（贝多芬，公版；只取简短动机、自整理）、两首原创练习曲（零风险，且可作为「原创内容」参赛展示）。**任何一首在提交前无法完成公有领域判断或用户认为有风险的，直接替换为原创练习曲，不抱侥幸**（标「待核」项不进提交包）。
- PianoBooster 的 CC-BY 音乐是唯一已核实的「可署名使用的第三方曲库」线索（其 `license.txt` 原文：「The Piano Booster Documentation and Music are released under the Creative Commons License (CC-BY).」）；v0.1 不接入（避免逐文件 CC-BY 版本与署名工作量），v1.1 若接入须：逐文件确认 CC-BY 版本（3.0/4.0）、在应用 Credits 与 `ASSET_CREDITS.md` 署名、保留许可链接、在 `INSTRUMENT_LICENSE_AUDIT.md` 登记。
- 用户自有 MIDI 导入（v1.1）走本地 SAF/GazeDrop，文件版权由用户负责，应用内提示「请确保你有权使用该曲谱」；MVP 不提供任何在线曲库或搜索入口。

### 7.3 视觉与品牌素材

- 全部乐器、图标、背景、海报源文件为原创（Compose Canvas/VectorDrawable + `tools/make_poster.py` 管线，Pillow + Noto Sans SC OFL 字体）；图标优先自绘或库内 MIT/ISC/Apache 图标集并保留 LICENSE；不使用任何对标应用的截图、图标、UI 文案或环境美术。
- 品牌名 MusicSpace 为独立描述性名称；商店文案用「for PICO Space Pro / 适配 PICO OS 6」描述性表述，不使用 PICO/Meta 等 Logo、不暗示官方关联；参赛按赛事要求加前缀 `【PICO Space Program 参赛作品】`（位置 12-18 对照当期表单复核，与 focusspace §14.2 同一待复核项）。

---

## 8. 数据与隐私（离线优先）

### 8.1 本地数据模型与持久化

不引入 Room/DataStore/序列化插件：设置走 `SharedPreferences("musicspace_settings")`；业务数据走 `filesDir/musicspace/` 下 JSON（org.json + 原子写，模式同 focusspace `focus-log.json`）。

`music-stats.json`（`schemaVersion=1`）结构：

```json
{
  "schemaVersion": 1,
  "updatedAtEpochMs": 1796349600000,
  "sessions": [
    {
      "id": "ms-20270115-1796349600000",
      "kind": "practice",
      "scoreId": "ode-to-joy",
      "mode": "follow",
      "startedAtEpochMs": 1796348100000,
      "activeSeconds": 184,
      "totalNotes": 32,
      "perfect": 0, "good": 0, "miss": 0,
      "correct": 32, "wrong": 1,
      "bestCombo": 18,
      "wrongByPitch": {"64": 1}
    }
  ],
  "practiceMinutesByDate": {"2027-01-15": 3},
  "bestCombo": 24
}
```

- `kind` 取值 `practice`（曲谱练习）/`rhythm`（鼓谱节奏）/`free`（自由演奏，只记时长与录音索引）；`wrongByPitch` 键为 MIDI 号。
- 录音会话 `sessions/session-<yyyyMMdd-HHmmss>.json`：`{schemaVersion:1, createdAtEpochMs, durationMs, events:[{tNs 或 tMs 相对时间, pitch, velocity, source}]}`；事件用相对毫秒（整数）即可满足回放精度（判定内部用纳秒时钟，录音回放用毫秒调度 + SoundPool 触发，误差 < 10 ms 不可闻）。
- 写入：`.tmp`（flush + `fd.sync()`）→ 旧主文件复制为 `.bak` → rename；读取主 → `.bak` → 主备皆坏改名 `music-stats.corrupt-<epochMs>` 隔离并以空库启动、W1 状态条提示 `store_corrupt`，不崩溃。
- 设置键（SharedPreferences，均有默认）：`locale`（`zh-CN` 默认/`en-US`）、`mode`（`piano` 默认/`drums`/`echo`）、`scoreId`（`twinkle` 默认）、`practiceMode`（`follow` 默认/`free`/`rhythm`）、`bpm`（96，40–200）、`speedFactor`（1.0）、`judgeWindow`（`standard` 默认/`loose`/`strict`）、`keyMap`（`standard` 默认/`alt`）、`octaveShift`（0，-2–+2）、`timbre`（`piano` 默认；变体存在时可选）、`masterVolume`（0.8）、`metronomeEnabled`（false）、`metronomeVolume`（0.5）、`hapticsEnabled`（true）、`reduceMotion`（false）、`highContrast`（false）、`textScale`（1.0/1.15/1.3）、`showKeyNames`（true）、`abStartBar`/`abEndBar`（0 = 不循环）。
- 设置内提供「清空全部统计与录音」（确认卡 + 24 dp 破坏性间距）：删除 `music-stats.json`/`.bak` 与 `sessions/`，重置内存仓库；不影响设置项。

### 8.2 统计纯函数口径（`PracticeStats`，JVM 测试锁定）

- 本次正确率 = `correct / (correct + wrong + miss)`（跟练模式 wrong 不推进但计错；节奏模式命中 = perfect+good）；W2 同时分列 Perfect/Good/Miss，不做加权分数。
- 错音 Top5：跨会话聚合 `wrongByPitch`，按次数降序取 5，展示音名（`Pitch.name(midi)`，如 `E4`）。
- 今日练习分钟 = 当日 `practice/rhythm` 会话 `ceil?` 用 `floor(sum(activeSeconds)/60)`；近 7 日柱图含今天 7 个本地日期键，0 也画柱标数值。
- 最佳连击取所有节奏会话 `bestCombo` 最大值；streak 口径同 FocusSpace（今天无记录但昨天有从昨天起算、断签即止）——MusicSpace W2 首期可不展示 streak（避免与 FocusSpace 重复建设），只做 7 日图与总练习分钟；若工期允许加连续天数。
- 会话列表倒序前 20 条；W2 只读同一 Controller state。

### 8.3 离线与网络边界

Manifest 不声明 `INTERNET`，技术上无法发起网络连接；CI grep 门禁确认 main 源码无 `HttpURLConnection|OkHttpClient|Retrofit|Firebase|Bugly|Sentry|Analytics`（注释/文档除外）。无账号、无登录、无云同步、无排行榜、无崩溃/分析 SDK、无广告、无远程字体/音频/曲谱；全部采样与曲表随 APK 分发。飞行模式下完成全流程为验收项。`android:allowBackup="false"`，卸载即清除。

### 8.4 权限与设备能力清单

| Manifest 声明 / 能力 | 类别 | 用途 | 明确不申请 / 不使用 |
| --- | --- | --- | --- |
| 无任何 `uses-permission`（MVP） | — | 演奏/存储/音频均不需敏感权限 | 不声明 `INTERNET`、`RECORD_AUDIO`、`CAMERA`、`VIBRATE`（触觉走 Spatial SDK）、存储全量、`POST_NOTIFICATIONS`、`EYE_TRACKING`、`HAND_TRACKING`、`com.picovr.permission.SPATIAL_DATA` |
| `<uses-feature android:name="android.hardware.vr.headtracking" required="false"/>` | 硬件特性 | 声明 VR 运行环境；普通 Android 设备可安装构建 | 业务不读头部姿态；演奏不依赖头姿 |
| `<uses-feature android:name="android.hardware.usb.host" required="false"/>` | 硬件特性 | USB MIDI 键盘/USB DAC 主机能力；非 USB 设备仍可安装 | 不申请 USB 权限之外的存储访问；USB 授权由系统弹窗逐设备处理 |
| meta `pico.spatial.use_experimental_api=1` | SDK 开关 | Spatial 多窗/UI DSL 必需 | 不是权限、不采集数据 |
| meta `icon.3d.list` / `icon.sdf.list` | 图标资源 | R1001 三层 1024 图标与 SDF 掩码 | — |
| 注视 hover + 裸手捏合 | 系统输入链 | PICO OS 把眼动命中/捏合/手柄事件派发给面板；design 控件自动接好 | App 不申请追踪运行时权限、不读关节/眼动数据；键垫自定义手势只消费 Compose 指针 |
| 触觉 | SDK 能力 | `rememberSpatialHapticFeedback()` 短脉冲（击键/判定/确认），无环境 try/catch 静默 | 不走 Android `Vibrator`，无需 `VIBRATE` 权限；设置可关 |
| 音频播放 | 系统 API | SoundPool 触发采样 + AudioTrack 兜底；不录音 | 不申请麦克风；音频焦点按 5.4/3.13 处理 |
| MIDI/USB | 系统 API | `MidiManager` 枚举/接收 USB（及框架可见 BLE）MIDI | 不做 MIDI 录制到音频；不访问 USB 存储 |
| 文件存储 | 应用私有目录 | `filesDir/musicspace/` JSON 与会话 | MVP 无外部文件访问；v1.1 GazeDrop 导入再走 SAF |

`PRIVACY.md` 按 Vibe Lab 中国大陆内容准则要求写简体中文、可正常打开，结构对齐 focusspace `PRIVACY.md`：核心承诺（无网络/无账号/无收集/数据仅本地/开源可审计）、数据表与用途、权限逐项说明、第三方共享（无；PICO Spatial SDK 与 AndroidX 为平台/基础库，不通过它们发送用户数据）、查询删除途径（应用内清空 + 卸载）、联系方式 `{{联系邮箱}}`、隐私政策网址 `{{隐私政策网址}}`、发行主体 `{{发行主体}}`、生效日期与版本。商店隐私问卷与 `PRIVACY.md` 口径一致；这些占位符在提交前由用户填写，Agent 不编造邮箱/主体/URL。

---

## 9. 性能预算（90 Hz / 音频延迟 / 内存 / 包体 / 启动）

设备依据：PICO Space Pro（B3110，SM8850P，16 GB LPDDR5X；双 4K Micro-OLED 90 Hz；Shared Space 活跃多窗实测 `MemAvailable ~4.25 GB`），数字取自 [`../SM8850P_OFFLINE_BENCHMARKS.md`](../SM8850P_OFFLINE_BENCHMARKS.md)（focusspace-SPEC §8 同引）。本应用无模型、无视频解码、无 3D 渲染，主要负载是 Canvas 键盘/瀑布与音频触发。

| 维度 | 预算 / 目标 | 测量方法与门禁 |
| --- | --- | --- |
| 显示帧率 | 90 Hz 下 W1/W2 交互稳态 App 帧 ≥ 80 fps；连弹/鼓垫连打与瀑布段 `gfxinfo` 90 百分位帧 ≤ 11.1 ms、Janky < 5%；soak 无 ANR | `adb shell dumpsys gfxinfo io.github.boulea7.musicspace reset` 分段操作取 Total/Janky/90/95/99；`spacepro xr soak-test --package io.github.boulea7.musicspace --duration 1800 --interval 30 --json` |
| 主线程帧成本 | 30 ms tick 只做时钟扫描/状态更新；Canvas 每帧（键盘 ≤ 49 键 + 瀑布 ≤ 64 音符 + 粒子 ≤ 40）App 侧绘制 ≤ 6 ms；主线程零文件 IO、零 MIDI 解析重活、零音频解码 | 代码审查 + gfxinfo + 必要时 `spacepro xr perfetto` 抽查 |
| 音频延迟与复音 | SoundPool `maxStreams=32`；连弹 50 次/和弦 10 组无丢音、无流耗尽；§5.4 闸门 A 实测端到端延迟回填；目标 ≤ 30 ms（SoundPool）/ ≤ 20 ms（Oboe 路径） | `tools/audio_latency_probe`；`dumpsys media.audio_flinger`、`dumpsys audio`；logcat 过滤 `SoundPool|AudioTrack|AAudio|Oboe`；物理出声延迟由用户高速摄像/内录抽测 |
| 音频资源 | 合成 WAV：49 音 × 平均约 120 KB（1.2–2.5 s 衰减、16-bit 44.1k 单声道）≈ 6 MB；鼓 8 × ≤ 150 KB ≈ 1.2 MB；Kenney OGG 选品 ≤ 2 MB；合计音频资产 ≤ 12 MB；soak 后 SoundPool 实例与音频句柄不增长 | `du -sh app/src/main/assets/instruments app/src/main/assets/drums`；`ls -l /proc/<pid>/fd` 前后对比；`dumpsys media_player` |
| 内存 | APK ≤ 60 MB（目标；对照 Museverse 214 MB 的反面，RANKING §3.12）；运行 PSS 稳态 ≤ 400 MB（目标）、红线 600 MB；采样 PCM 驻留约 8–15 MB | 每 5 分钟 `dumpsys meminfo io.github.boulea7.musicspace` 取 TOTAL PSS；soak-test `--json` 趋势；末 10 分钟均值相对第 5–10 分钟增长 < 20% |
| 热 | 30 分钟循环不触发热限流：`dumpsys thermalservice` 无 THROTTLING/SEVERE/CRITICAL；thermal_zone 温度末 10 分钟趋平；390 g 外置计算盒通风、不放密闭口袋（本仓 TOP_COMMUNITY 第 31 行散热红线） | 每 5 分钟采集 thermalservice 与 `/sys/class/thermal/thermal_zone*/temp`（命令见 §10） |
| 启动 | 冷启动到 W1 可交互 ≤ 3 s；首帧即渲染键盘与默认曲；采样异步加载不阻塞首帧（未就绪用兜底音） | `am start -W -n io.github.boulea7.musicspace/.platform.MusicActivity` 取 TotalTime + 录屏帧核对 |
| 存储 | 应用私有数据 ≤ 20 MB（统计 JSON 每会话约 0.5 KB；录音事件每 30 s 约 20–40 KB；按每天 5 段、一年约 15 MB 上限） | `du -sh /data/data/io.github.boulea7.musicspace`（run-as/真机 shell） |
| 窗口/句柄 | W2 开关 30 次 WindowContainer/Activity 数恒定；无 Compose 树/音频/MIDI 句柄泄漏；MIDI 设备反复插拔 10 次无残留连接 | `dumpsys window`、`dumpsys activity activities` 检索 musicspace；`dumpsys -l | grep -i midi` 找 MIDI 服务 dump 名后采样 |
| 包体与对齐 | 仅 arm64-v8a；`zipalign -c -P 16`；若引入 Oboe `.so` 则 ELF `p_align ≥ 0x4000`；R1001 三层图标与 SDF meta 齐备 | `python3 -I tools/vibelab_check.py`；`unzip -l` 核 ABI；`readelf -l` 核对齐 |

工程约束：瀑布/粒子用 `remember` 动画状态 + 时间戳驱动，击键事件重启动画；`reduceMotion` 降级；hover 路径不播音不震动；JSON 写盘合并 300 ms；`.ogg/.wav` 加入 `noCompress`；不在主线程做 MIDI 字节解析以外的重活（解析本身为微秒级）；不使用 zRAM 强塞大对象。

---

## 10. 30 分钟稳定性方案（Soak 验收脚本）

对应赛事准入「连续运行 30 分钟无崩溃、卡死或数据丢失」（[`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 第 49 行）。提交前在 Space Pro 真机（PICO OS 6、Spatial SDK 6.3.4）执行至少一轮脚本化 + 真人佩戴循环，输出存产品仓 `docs/soak-musicspace-<date>.md`（设备序列号脱敏，不进公开仓）。按任务约束 Agent 不运行 adb；以下命令由用户本人执行，Agent 负责脚本、判据与报告模板。

**前置**：设备电量 > 80% 或接电；安装候选 APK；记录压测前 MemAvailable/thermal 基线；准备 USB MIDI 键盘（若有）与 USB-C 转接头；确认输出路由（头显扬声器）；准备中英切换清单。

**底层自动监护**：

```sh
spacepro xr soak-test --package io.github.boulea7.musicspace \
  --duration 1800 --interval 30 --json | tee docs/soak-musicspace-<date>-auto.json
```

**30 分钟业务循环（每轮约 4–6 分钟，共 6 轮）**：

1. 冷启动：`am start -W` 记录 TotalTime；首屏核对默认钢琴 25 键、《小星星》跟练、96 BPM、W2 状态点；观察采样异步加载完成日志。
2. 配置轮：切 37/49 键视图与八度移位 ±2 各一次；模式切钢琴→鼓垫→听句回奏→钢琴；速度拖到 40 与 200、切 0.5×；判定窗口三档；语言中→EN→中；切实底/大字号/减动效/触觉开关。
3. 钢琴练习轮：跟练模式完整弹《小星星》（眼手捏合 + 电脑键盘各一遍，可用 1 分钟加速曲）；故意弹错 5 次核对不推进与错音统计；节奏模式弹一首短曲核对 Perfect/Good/Miss 与连击；A-B 循环设 1–4 小节验证跳转。
4. 音频压力轮：钢琴快速连弹 50 次（5 组 ×10）、3 音和弦连按 20 组；鼓垫 8 垫各连打 10 次 + 节奏谱通关；节拍器开 5 分钟；用系统音乐抢占音频焦点一次验证暂停/恢复；记录 `audio_latency_probe` 输出与主观延迟评分。
5. MIDI 轮（有设备时）：插入 USB MIDI 键盘 → 枚举与设备名显示 → 弹音阶/和弦 2 分钟核对屏幕键高亮/声音/判定 → 热插拔 3 次 → 换 USB 口/转接头一次；无设备则记录闸门 B「未测」并跳过。
6. 录音与多窗轮：录 30 s 自由演奏 → 停止 → W2 会话列表回放核对时序 → 删除一条会话（确认卡）；打开 W2 核对谱面条/判定/错音 Top5/7 日图与 W1 一致；W2 开关累计 ≥ 30 次；设置 Subwindow 开关各 2 次；验证 Esc/手柄 B 返回优先级（设置→确认卡→播放确认→READY→退出）。
7. 持久化演练（≥2 次）：`adb shell am force-stop io.github.boulea7.musicspace` 后重启，核对设置、统计、会话保留；debug 包经 `run-as` 制造 `music-stats.json` 主文件损坏，验证 `.bak` 恢复或隔离 + `store_corrupt` 提示。
8. 每 5 分钟采样：

```sh
adb shell dumpsys meminfo io.github.boulea7.musicspace | grep -E "TOTAL PSS|TOTAL RSS"
adb shell dumpsys gfxinfo io.github.boulea7.musicspace | grep -E "Total frames|Janky frames|90th|95th|99th"
adb shell dumpsys thermalservice | grep -E "mStatus|ThermalStatus" | head
adb shell 'for z in /sys/class/thermal/thermal_zone*; do echo "$z $(cat $z/type) $(cat $z/temp)"; done'
adb shell dumpsys media.audio_flinger | grep -iE "MusicSpace|SoundPool|AAudio|buffer" | head -40
adb shell dumpsys -l | grep -i midi
adb logcat -d | grep -E "FATAL EXCEPTION|ANR in|E AndroidRuntime|SoundPool|AudioTrack|MidiManager|Oboe" | tail -100
```

**通过标准（全部满足才可提交）**：30 分钟 0 崩溃、0 ANR、无卡死；W2 开关 30 次窗口/Activity 数恒定；PSS 稳态增长 < 20% 无单调泄漏；帧率达 §9 预算；热无 throttling 且温度趋平；连弹 50 次/和弦 20 组/鼓垫 50 连无丢音、无流耗尽、音频句柄不泄漏；判定与统计在单测与真机一致；JSON 多次原子写合法、kill 不丢；MIDI 轮（若有硬件）热插拔无残留连接；`spatial-lint --strict` 0 error、JVM 单测全绿、三门禁通过。另录 < 3 分钟真实实录，前 15 秒固定钩子：「注视空间琴键捏合弹《小星星》→ 键光/合成音/触觉 → 切鼓垫 8 垫连击 → USB MIDI 键盘直插真实弹奏联动（若有设备）→ W2 错音统计」；配乐只用 CC0/自合成。

---

## 11. 测试计划

### 11.1 JVM 单元测试（`app/src/test`，`./gradlew testDebugUnitTest`，JDK 21）

| 测试类 | 覆盖点 |
| --- | --- |
| `PitchTest` | MIDI↔频率公式（A4=69→440 Hz、C4=60≈261.63 Hz 容差）、音名/八度命名、黑键判定、25/37/49 键音域常量与白键数 |
| `ScoreLibraryTest` | 每首内置 Score：音符 MIDI 在声明视图音域内、拍位单调非负、时值 > 0、id/双语标题/来源标注齐全；鼓谱轨号在 1–8 映射内；无空谱；曲库数量 ≥ 6 |
| `BeatClockTest`（假时钟） | BPM→拍纳秒换算（96 BPM 一拍 = 625 ms）；暂停冻结剩余、恢复续算；0.5× 变速后目标时间翻倍；A-B 循环到终点跳回；tick 扫描 Miss 的时间边界 |
| `JudgerTest` | 标准窗口 ±80/±160 ms 边界（含恰好等于）；Perfect/Good/Miss/Early 分类；早于窗口的事件不消费音符；三档窗口参数；Miss 由时钟产生 |
| `PracticeControllerTest` | 跟练：弹对推进、弹错不推进且 `wrongByPitch` 聚合、允许同八度宽松档；节奏：连击断连；完成面板统计口径；模式切换需暂停 |
| `PracticeStatsTest` | 正确率口径、错音 Top5 排序截断、7 日聚合键、练习分钟 floor、bestCombo max、跨日 |
| `MidiParserTest` | Note On/Off（含 velocity 0）、Running Status、多字节拼接、Program/CC 忽略、畸形字节不抛（返回错误事件）；用 GM 鼓映射常量断言 36/38/42 等 |
| `StatsCodecTest` / `SessionCodecTest` | JSON 往返；缺字段默认；坏 JSON 可捕获；未知 schemaVersion；录音事件时间戳/来源字段 |
| `MusicStatsStoreTest`（临时目录） | 原子写合法、`.bak` 为上一版、主坏从 bak 恢复、主备皆坏隔离 `*.corrupt-*` 返回空库、合并写不丢最后状态 |
| `I18nCompletenessTest` | zh/en 键集合与参数化键一致；扫描 main 源码除 `MusicStrings`/`res/` 外无用户可见中文字面量 |
| `InstrumentGenReproTest` | 固定种子重跑 `gen_instruments.py` 后 WAV 采样率/时长/峰值与入库产物一致（或 SHA-256 比对）；单音 WAV ≤ 220 KB；鼓音时长合理 |

### 11.2 仪器测试（`app/src/androidTest`，Space Pro；`assembleDebugAndroidTest`）

- `MusicManifestTest`：断言无 `INTERNET`、无 `RECORD_AUDIO` 等 uses-permission；`usb.host`/`vr.headtracking` 为 `required="false"` uses-feature；`pico.spatial.use_experimental_api` 与 R1001 meta 存在；MusicActivity 有 LAUNCHER intent-filter、全量 `configChanges`、`singleTask`。
- `AudioAssetsInstrumentedTest`（QuietTestRunner，不启动空间窗口）：全部 `piano_*.wav`/`drum_*`/click 经 AssetFileDescriptor 可打开；`SoundPool` 加载全部采样成功且 `play` 不抛；maxStreams=32 下连续 play 不异常；Kenney OGG 资产可被 SoundPool 加载（若用 OGG）。
- `MidiServiceInstrumentedTest`：`MidiManager` 系统服务可获取；`MidiParser` 在 Android 运行时字节序列行为与 JVM 一致；枚举设备不崩溃（无设备时列表为空是合法结果）。
- `MusicStatsInstrumentedTest`：真实 `filesDir/musicspace/` 原子写/备份/损坏恢复；SharedPreferences 默认值与写入。
- 窗口 DSL、眼手/捏合命中率、90 Hz 表现、音频物理延迟不做仪器自动化，列入 §11.4 真机矩阵。

### 11.3 静态门禁与 CI

- GitHub Actions（ubuntu-latest + JDK 21 + Android SDK 35）：`./gradlew testDebugUnitTest assembleDebug assembleRelease assembleDebugAndroidTest`；`node tools/spatial-lint/cli.mjs --strict .`；`python3 -I tools/vibelab_check.py`；`scripts/check-ip-gate.sh`、`zero-leak-audit.sh`、`verify-licenses.sh`。
- 本机构建口径与 focusspace §10.3 一致：`JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 ANDROID_HOME=$HOME/Library/Android/sdk ./gradlew --offline assembleDebug testDebugUnitTest`；云构建 JDK 17 跑 `assembleRelease`（unsigned）。
- 设备测试不在 CI；Day9–Day10 在 Space Pro 执行并附入 soak 报告。

### 11.4 真机手工验收矩阵（Day9–Day10 / Week-5，用户本人执行 adb 与佩戴）

- 四通道全流程：纯裸手眼手（不持手柄）、手柄射线、纯键盘（Tab/Enter/Space/Z–M/Q–U/`[` `]`/`M`/`R`/`F9`/`S`/`Esc`）、USB MIDI（若有硬件），均走完「选《小星星》→ 跟练弹完 → 切鼓垫节奏谱 → 录音回放 → 打开 W2」。
- 眼手专项：键 hover 零音效；捏合 50 次命中率/漏计；多点和弦映射结论回写 §3.5；鼓垫 50 连；滑块拖拽。
- 音频专项：§5.4 闸门 A 延迟探针与主观评分；连弹/和弦压力；音频焦点抢占；输出路由（扬声器；若有 USB DAC 则测）；蓝牙仅记录不验收。
- MIDI 专项：§5.4 闸门 B；设备名显示、力度映射、热插拔、GM 鼓映射。
- 显示与无障碍：zh/en × 标准/大字号 × 透明/实底截图回归；对比审查；减动效降级；R1001 图标红线（内切圆 alpha=255）。
- 多窗与返回：W1+W2 同屏；W2 开关 30 次窗口数；Esc/手柄 B 优先级。
- 离线与权限：飞行模式全流程；`dumpsys package io.github.boulea7.musicspace` 权限/特性列表与 §8.4 一致。
- 性能与稳定性：§9 采样 + §10 完整 30 分钟 soak。

---

## 12. 验收标准（评审可逐项验证）

**功能正确性**

1. 全新安装冷启动 ≤ 3 s 进入 W1，首屏可见 25 键键盘与默认《小星星》跟练配置；无任何运行时权限弹窗（USB MIDI 除外且由系统弹窗）。
2. 纯键盘可在不佩戴手柄/不使用眼手的情况下完成：选曲 → 跟练弹完一首 → 切鼓垫打一条节奏谱 → 录音 → 回放 → 打开 W2 看统计 → 切换英文 → 退出。
3. 纯眼手路径（不持手柄）可完成单音旋律 50 次弹奏与鼓垫 50 连打，计数/声音/光效/触觉每次一致，无漏计重计。
4. 跟练模式弹对才推进、弹错不推进且错音计入 W2 错音 Top5；节奏模式 Perfect/Good/Miss 判定与 §3.7 窗口口径一致，Miss 由时钟产生。
5. 25/37/49 键视图与八度移位正确切换，音名标签与实际发声音高一致（单测 + 真机抽查用调音器/耳朵核对至少 12 个音）。
6. 鼓垫 8 路发声与映射表一致；Kenney CC0 选品与合成兜底至少一套完整可用；`ASSET_CREDITS.md` 与实际文件一一对应。
7. USB MIDI 键盘（若用户提供硬件）插入即识别、弹键驱动屏幕高亮/发声/判定，热插拔 3 次不崩；无硬件时该路径有单测与「待真机验证」记录，不阻塞提交。
8. 录音会话可回放且时序一致、可删除；force-stop 后统计与会话不丢；JSON 损坏可从 `.bak` 恢复或隔离启动。
9. W1+W2 可同屏操作；W2 开关 30 次窗口/Activity 数恒定；返回优先级按 §3.9 逐层关闭。
10. 中英切换即时生效且杀进程保留；`I18nCompletenessTest` 绿；大字号/高对比/减动效下无截断、无信息丢失。

**工程与合规门禁**

11. `./gradlew testDebugUnitTest assembleDebug assembleRelease assembleDebugAndroidTest` 全绿；JVM 测试覆盖 §11.1 全部类；`spatial-lint --strict` 0 error；`vibelab_check.py` 无 FAIL；`check-ip-gate/zero-leak/verify-licenses` 三门禁通过。
12. Manifest 无 `INTERNET`/麦克风/相机/追踪权限；飞行模式全流程可走；CI grep 无网络/分析 SDK。
13. APK 仅 arm64-v8a、16 KB 对齐、R1001 三层图标与 SDF meta 齐备；APK ≤ 60 MB、音频资产 ≤ 12 MB。
14. §10 的 30 分钟 soak 报告满足全部通过标准（0 崩溃/ANR、内存稳态、帧率、热、音频无泄漏），报告中设备序列号脱敏。
15. 许可台账完整：产品 MIT、PICO SDK EULA 说明、CC0 素材逐条、Oboe Apache（若引入）、字体 OFL；无 GPL/AGPL/LGPL 代码进入主仓（FluidSynth 未引入）；`check-ip-gate` 对对标产品名与第三方 IP 词在 `app/` 与物料 0 命中。
16. 曲库 6–8 首全部为公有领域旋律的自整理音符表或原创；`INSTRUMENT_LICENSE_AUDIT.md` 逐首登记；无「待核」曲目进入提交包。
17. 参赛/发布物料齐备：1024² 图标、2560×1440 宽海报、1024² 方海报、≥1 张 2560×1440 真机详情图、< 3 分钟真实实录（前 15 秒钩子按 §10）、中英简介、`vibelab.yaml` 真实字段、锁定 40 位 Commit；`PRIVACY.md` 中 `{{发行主体}}`/`{{联系邮箱}}`/`{{隐私政策网址}}` 已由用户替换为真实值。
18. 三分钟评审脚本可走通 §3.2 主流程；评审者无需 MIDI 设备即可看到完整价值（虚拟键 + 鼓垫 + 判定 + 双窗）。

---

## 13. 任务分解表与里程碑

> 排期依据：RANKING §3.12 估 MusicSpace 为 **M 级 3–5 周**；本规格按 1 名主力 + haiku 子代理扇出纯逻辑/脚本、主代理关键评审与真机验收，排 **6 周（约 22–26 人日）** 到 Global Devpost 2027-02-01（[`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 第 16 行：提交截止 2027-02-01 12:00 PT）。2026-12-19 中国区窗口不纳入承诺（第一波已排第 1/2/5/9 名）；若 12-19 前 TraceSpace/FocusSpace 交付后有富余人力，可提前启动 T1–T5 与闸门，先上 Vibe Lab 最小切片（虚拟钢琴 + 3 首曲 + 单窗），但不影响 2-01 主目标。日期按 2026-12-21（周一）启动估算，遇元旦假期顺延缓冲已含在 W3。

### 13.1 WBS 任务分解

| ID | 任务 | 主要产物 | 估时（人日） | 依赖 | 验收/门禁 |
| --- | --- | --- | --- | --- | --- |
| T1 | 建 `musicspace-xr` 仓与工程壳（MIT、CI、vibelab 校验器、spatial-lint、R1001、Manifest、包名） | 可 assembleDebug 的空壳 + 绿色 CI | 1.5 | — | 第 2 章第 1 项；vibelab_check 无 FAIL |
| T2 | 领域内核：Pitch/Score/BeatClock/Judger/Stats + 全部 JVM 测试 | `domain/` 纯 Kotlin + 测试全绿 | 3 | T1 | §11.1 对应测试类；覆盖率核心分支 |
| T3 | 曲库与鼓谱代码表（6–8 首公版/原创 + 审计表） | `ScoreLibrary.kt`、`DrumChart.kt`、`INSTRUMENT_LICENSE_AUDIT.md` 初稿 | 1.5 | T2 | ScoreLibraryTest；每首来源标注；待核曲目替换 |
| T4 | 音频生成器 `gen_instruments.py`（钢琴音高/鼓/click）+ 产物入库 + 复现测试 | 脚本 + assets WAV + ASSET_CREDITS | 2 | T1 | 重跑哈希/参数比对；单音 ≤220 KB |
| T5 | 音频引擎：SampleBank + InstrumentPlayer（SoundPool）+ Metronome + 兜底合成 + 焦点 | `audio/` | 2.5 | T4 | AudioAssetsInstrumentedTest；连弹不丢音 |
| T6 | **Week-1 真机闸门 A：音频延迟探针 + Space Pro 实测**；不达标则 T6b 引入 Oboe（CMake/16KB/云构建验证） | `tools/audio_latency_probe/` + 闸门报告 + 架构回写 | 1.5（+T6b 3） | T5、真机时段 | §5.4 闸门 A 判据；结论回写 SPEC |
| T7 | MIDI：MidiParser（纯 Kotlin + 字节测试）+ MidiController（MidiManager/热插拔/GM 映射） | `midi/` | 2 | T2 | MidiParserTest；闸门 B 真机（有硬件） |
| T8 | MusicController 单例 + StateFlow + 30 ms tick + IO 执行器 + 设置存储 | `app/`、`data/`（Stats/Session 存储与 codec） | 2 | T2 | 存储测试；force-stop 不丢 |
| T9 | W1 钢琴键盘 UI（Canvas 键、hover、按下态、多点指针、音名/简谱、视图切换/八度） | `PianoKeyboard.kt`/`KeyCap.kt` | 3 | T5、T8 | 60/64 dp 热区；眼手 50 次；spatial-lint |
| T10 | 输入四通道接线：眼手捏合/手柄射线/物理键盘映射/ MIDI 事件汇入 | 输入适配 + 映射表实现 | 2 | T7、T9 | §3.11 全映射；三通道等价走查 |
| T11 | 练习模式与瀑布层：自由/跟练等待/节奏判定 UI、速度/A-B、完成面板 | `PracticeHud.kt`、`WaterfallLayer.kt`、`CompletePanel.kt` | 3 | T2、T9、T10 | PracticeControllerTest；三模式真机通关 |
| T12 | 鼓垫 UI + 节奏谱玩法 + 听句回奏模式 | `DrumPads.kt`、`EchoMode.kt` | 2.5 | T5、T11 | 鼓垫 50 连；回声模式静音可玩 |
| T13 | 录音/回放（SessionStore + 回放调度 + 会话列表） | `SessionStore.kt`、`SessionList.kt` | 1.5 | T8、T5 | SessionCodecTest；真机回放一致 |
| T14 | W2 谱面统计窗（谱面条、判定四格、错音 Top5、7 日图、会话） | `StatsWindow.kt`、`StatsCharts.kt` | 2.5 | T8、T11 | W1/W2 同单例同步；开关 30 次 |
| T15 | 设置 Subwindow 全项 + 中英 i18n + 无障碍令牌/门禁 | `SettingsSubwindow.kt`、`MusicStrings.kt`、`MusicTokens.kt` | 2 | T14 | I18nCompletenessTest；spatial-lint --strict 0 error |
| T16 | 矩阵 helper 复制（SpatialHapticFeedback）+ 触觉参数 + 音频焦点联调 | `spatial/` | 0.5 | T10 | 击键/判定触觉；焦点抢占恢复 |
| T17 | **真机第一轮**（用户执行）：四通道、音频闸门、MIDI 闸门、gfx/mem/thermal/启动采集、修阻断 | 真机报告 + bugfix | 2（含用户时段） | T9–T16 | §11.4 主矩阵；阻断清零 |
| T18 | **30 分钟 soak + 报告** + 持久化/损坏演练 + 回归 | `docs/soak-musicspace-<date>.md` | 1.5 | T17 | §10 全部通过标准 |
| T19 | 物料与参赛包：R1001 品牌图标重生成、海报/详情图、<3 min 实录脚本与剪辑、vibelab.yaml、PRIVACY（占位符交用户）、README/THIRD_PARTY/ASSET_CREDITS 定稿 | `store/`、仓文档 | 2 | T18 | §15.1 规格逐项；vibelab_check |
| T20 | 提交前总检查 + Devpost 表单/模拟器路径验证 + 锁定 Commit | 提交包 | 1 | T19 | §12 18 条；用户本人提交 |

合计约 **37–40 人日**（含 T6b 备选 3 人日与真机/物料）；按 1 主力 + 子代理扇出（T2/T3/T4/T15 的纯逻辑与脚本可 haiku 扇出、主代理评审）与用户周末真机时段，日历 6 周可覆盖；若 T6b 触发或 MIDI 真机问题反复，优先保 T1–T5/T8–T11/T14/T15/T17–T20 的「虚拟钢琴 + 跟练 + 统计」主线，鼓谱/回声/录音可降级为 v0.2（但 §2 范围冻结后降级须先改本 SPEC 并在提交说明注明）。

### 13.2 里程碑日历（建议）

| 周 | 日期（2026–2027） | 周末可验证产物 |
| --- | --- | --- |
| W1 | 12-21（一）–12-27（日） | T1 壳绿；T2 内核单测全绿；T4 合成采样入库；**T6 音频闸门真机数据**（需用户 12-26/27 周末时段）；T7 MIDI 解析与控制器完成 |
| W2 | 12-28（一）–01-03（日，含元旦） | T8 Controller/存储；T9 钢琴键盘；T16 触觉；T5 音频引擎联调；若闸门 A 不达标启动 T6b Oboe |
| W3 | 01-04（一）–01-10（日） | T10 四通道输入；T11 三模式与瀑布；T3 曲库定稿与许可审计；T12 鼓垫/回声 |
| W4 | 01-11（一）–01-17（日） | T13 录音回放；T14 W2；T15 设置/i18n/无障碍；全功能联调；`spatial-lint` 与三门禁通过 |
| W5 | 01-18（一）–01-24（日） | T17 真机第一轮（用户）：四通道/音频/MIDI/性能采集；修 bug；T18 30 分钟 soak 报告 |
| W6 | 01-25（一）–01-31（日） | T19 物料/视频/文档/yaml；T20 总检查；Devpost 草稿与模拟器评审路径验证；02-01 12:00 PT 前由用户本人提交 |

分工边界：Agent 只写代码/文档/脚本、跑 JVM 单测与静态门禁、产出物料源文件；**adb 安装与真机操作、soak 佩戴、MIDI 硬件连接、git commit/push、Devpost/Vibe Lab 提交均由用户本人执行**（与 focusspace SPEC §11 末条及本任务约束一致）。

---

## 14. 风险与对策

| # | 风险 | 概率 | 影响 | 对策 / 验证 |
| --- | --- | --- | --- | --- |
| R1 | **按键→出声延迟过高或连弹丢音**，直接毁掉乐器手感，是本品类第一成败点（对标 PianoVision 校准/节奏品判定差评） | 中 | 高 | §5.4 双时钟分离使判定不受输出延迟影响；v0.1 SoundPool 预载 + maxStreams 32；Week-1 闸门 A 真机探针 + 乐器经验者盲评；不达标即切 Oboe/AAudio（Apache-2.0）；soak 连弹 50/和弦 20 组；延迟数字实测回填，不写未验证指标 |
| R2 | **Space Pro USB-C 对 USB-MIDI 的枚举/供电通路未证实**（本仓蓝图称支持但属社区信号；物理端口形态与 Developer Strap 关系待核），用户可能没有 MIDI 键盘 | 中 | 中 | 闸门 B 真机实测并回写；MIDI 是增强通道而非交付前提——虚拟键眼手/手柄/电脑键盘四通道中三通道完整可玩；README 写清接线与「未测」状态；不申请多余权限 |
| R3 | **音色许可缺口**：资产库无钢琴采样/SF2，外部音色许可不明 | 中 | 高（合规） | 默认全部用 `gen_instruments.py` 固定种子合成原创采样（MIT）；Kenney CC0 鼓/UI 音逐条台账；任何外部 SF2/采样必须过 `INSTRUMENT_LICENSE_AUDIT.md` 逐件许可审计（CC0/MIT 才入包），FluidSynth LGPL 仅 v0.2 隔离评估 |
| R4 | **曲库版权红线**：误把商业 MIDI/流行曲/影视游戏旋律或第三方编曲当公版 | 中 | 高（合规/下架） | 只做公版旋律的自整理音符表 + 原创练习曲；不下载第三方 MIDI；逐首公有领域判断登记，拿不准即替换；`check-ip-gate.sh` 扫 IP 词；不使用任何第三方游戏/影视 IP 名称角色美术；提交前用户复核 |
| R5 | **凌空按键无物理反馈，裸手捏合命中率/多点和弦映射不如实体键**，重蹈「木鱼拿不起来」式差评 | 中 | 高 | 键/垫大热区（白键 ≥64×220 dp、垫 ≥180 dp）+ hover 高亮 + 按下形变/光/触觉/声四通道反馈；主路径用系统输入链与可聚焦语义节点；多点映射 Day9 spike 回写，和弦有键盘/MIDI 等价；50 次命中率真机验收 |
| R6 | **判定窗口/时钟与玩家感受不一致**（窗口过严挫败、过松无挑战），或音频延迟引发「判定不公平」争议 | 中 | 中 | 判定基于输入戳与谱面 nanoTime 时钟，与音频输出解耦；三档窗口可调；初始值标注为设计值，Day9 真人校准后冻结并记录；单测锁定边界；W2 分列 Perfect/Good/Miss 可追溯 |
| R7 | 30 分钟 soak 音频流/句柄泄漏、SoundPool 耗尽、MIDI 连接残留 | 中 | 高（准入③） | 统一 `InstrumentPlayer` 生命周期与 `DisposableEffect` release；MIDI 设备回调关闭旧连接；soak 含连弹压力与插拔 10 次；fd/实例计数前后对比；logcat 过滤音频/MIDI 错误 |
| R8 | 引入 Oboe/NDK 后 16 KB 对齐、云构建 NDK 支持、APK 体积与 CI 复杂度 | 中 | 中 | MVP 零 `.so`；T6b 触发时先做最小 Oboe 工程验证 Vibe Lab 云构建（JDK17 + 公开 Maven/Volcengine 白名单）与 `readelf -l` 对齐；Oboe Apache-2.0 保留 LICENSE/NOTICE；若云构建不支持 NDK 则本地出 release APK 走 Vibe Lab 上传或仅 Devpost |
| R9 | 5–6 周排期与矩阵并行（TraceSpace/FocusSpace 12-19 冲刺、WordSpace 收尾、Neon 提交）争夺主力与真机时段 | 高 | 中 | 本规格不占 12-19 第一波；W1 启动日 12-21；纯逻辑/脚本/曲表由 haiku 子代理按 T2/T3/T4/T15 任务卡扇出，主代理评审；真机集中在 12-26/27、01-17、01-24 周末；T6b/鼓谱/回声为可降级项，主线保「钢琴跟练 + 统计 + 双窗」 |
| R10 | 音乐教学内容触碰审核或商标边界（对标产品名、课程名、IP 旋律） | 低 | 中 | 产品独立名 MusicSpace；物料/代码门禁含全部对标名与第三方 IP 词；曲库仅公版/原创；无歌词、无宗教/流行文化符号；商店文案描述性使用「for PICO Space Pro」 |
| R11 | 评审环境无 Space Pro/MIDI 设备，或 Devpost 模拟器音频能力有限 | 中 | 中 | 全功能离线、无权限弹窗、秒开；虚拟键 + 电脑键盘在模拟器/普通 Android 也可跑核心流程；实录视频前 15 秒钩子；README 写清构建与四通道操作；Devpost 官方模拟器 + pico-cli 评审路径在 T20 验证（模拟器音频/输入限制标待核） |
| R12 | 蓝牙 MIDI/蓝牙音频在 PICO OS 6 的延迟与兼容性不确定 | 中 | 低 | 蓝牙仅 best-effort 且不作监听路径；UI 提示有线/扬声器；不把蓝牙指标写入验收硬门禁 |
| R13 | 子代理扇出质量参差（时钟/判定/JSON 被写成 UI 状态、MIDI 线程误用） | 中 | 中 | 所有音乐内核在纯 Kotlin domain 层并带单测；MidiParser 纯字节可测；任务卡按 §2 二十项验收与 §11 测试类拆分；合并前全量单测 + lint + 三门禁，关键路径主代理评审 |
| R14 | 占位符信息（发行主体/邮箱/隐私政策 URL）未及时填写导致提交阻塞 | 低 | 中 | §8.4/§15 明确占位符清单；T19 物料阶段由用户提供；Agent 不编造；`vibelab_check.py` 可加占位符残留扫描（沿用 focusspace 校验器规则） |

---

## 15. 开源许可、上架物料与参考来源

### 15.1 开源许可证选择

**决策：`musicspace-xr` 产品代码、原创 UI/矢量/品牌源、自合成音频脚本与产物整体采用 MIT License（Copyright (c) 2026 `{{发行主体}}`，GitHub 账号沿用矩阵 `Boulea7` 口径，提交前由用户确认）；vendored 的 `SpatialHapticFeedback` 与工具脚本保留其原始 MIT 版权声明；CC0 素材为公共领域贡献；Oboe（若引入）为 Apache-2.0 依赖并保留 LICENSE/NOTICE；PICO Spatial SDK 为专有 EULA 平台依赖，不随仓再分发二进制。**

理由与 focusspace-SPEC §13 一致：产品是轻量工具、无自研专利算法；MIT 与矩阵中 cloudbreath/focusspace/neon-coaster 同许可，复制 helper/工具零摩擦；MIT 不要求衍生开源，与 PICO 专有 SDK、Vibe Lab 云构建和未来商店分发无 copyleft 冲突；赛规「开源、可二次开发额外加分」（[`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 第 15 行）。明确不选 GPL/AGPL/LGPL 进入主仓：PianoBooster 代码 GPL-3.0 只作功能参考；FluidSynth LGPL-2.1 仅在 v0.2 以独立动态库 + 合规清单评估。若未来出原创音色/曲谱内容包，内容包许可与 App 许可分离，核心功能永久免费开源；商业化遵循 RANKING §4 末条原则（开源核心 + 原创内容包/赞助，不做 PICO IAP 不可退解锁）。

### 15.2 上架物料清单（对照 Vibe Lab 与 Devpost）

规格基准同 focusspace-SPEC §14（`/Users/ln/Developer/Personal/cloudbreath-xr/docs/VIBELAB_RULES.md` §5 物料硬规格、§4 yaml Schema；[`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 第 17 行）。物料管线复用 cloudbreath `tools/make_icon.py`、`make_poster.py`（Pillow + Noto Sans SC OFL），替换为 MusicSpace 原创琴键/声波/鼓垫品牌源与 §1.3 色板（深靛 `#0E1326`、声波青 `#37E0D6`、节拍紫 `#8B7CFF`、暖金 `#FFC46B`、松绿 `#4FA98A`、柔红 `#FF6B7A`）。

| 物料 | 硬规格 | MusicSpace 交付物 | 时点 |
| --- | --- | --- | --- |
| Vibe Lab 图标 `app.icon` | PNG/JPG 精确 1024×1024、≤4 MB、sRGB、去 EXIF；R1001 三层 1024 + SDF，`layer_0` 内切圆 alpha=255 | `store/icon-1024.jpg` + `res/drawable/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png` | T1 随壳存在，T19 换品牌重生成并 `make_icon.py --check` |
| 宽海报 `app.landscape`（必填） | 2560×1440、≤5 MB | `store/poster-2560x1440.jpg`：深靛录音棚 + 发光空间键盘 + 瀑布音符 + 3–6 字大标题（标题高 ≥ 画面 6%），右下留平台安全区 | T19 首版，soak 后换真机截图重渲染 |
| 方海报 | 1024×1024、≤5 MB | `store/square-poster-1024.jpg` | T19 |
| 详情图 1–7 张 | 2560×1440、单张 ≤5 MB | 至少 1 张真机截图；叙事 3 张：①眼手捏合空间琴键 + 键光 ②鼓垫连击/节奏判定 ③W1+W2 双窗谱面统计；MIDI 键盘联动图仅在闸门 B 有硬件时拍摄 | T17 采集，T19 冻结 |
| 实录视频 | MP4 H.264 1080p/1440p、≤500 MB、<3 分钟、前 3 秒无片头、真实实录 | `store/musicspace-demo.mp4`：前 15 秒钩子按 §10；配乐只用 CC0/自合成 | W6 用户录屏剪辑 |
| 隐私政策 | 简体中文、可打开、与问卷一致 | `PRIVACY.md`（§8.4 结构），占位符 `{{发行主体}}`/`{{联系邮箱}}`/`{{隐私政策网址}}` 提交前由用户替换 | T19 |
| `vibelab.yaml` | 一仓一应用、仓库根即 Gradle 根、单 Application module；字段真实 | `app.name: MusicSpace 空间音乐`（≤50 字符）；slogan ≤80 字符拟「空间钢琴 + 鼓垫节奏 + USB MIDI，公版练习曲与错音统计，全离线开源。」；description ≤1000 字符首行 `【PICO Space Program 参赛作品】`；tags 从 `vibelab_rules.json` 标签字典选音乐/娱乐/教育最贴近键（T19 对照当期枚举）；`tech_stack: android_spatial`；`ai_tool: "Claude Code"`，ai_model 按实际生产链如实；`build.features` 只勾 `controller_support`，**不勾** `hand_tracking`/`eye_tracking`（不申请追踪运行时权限）；containers 列 `MainPlanarWindow`(planar) 与 `music_stats`(planar) | T19 填真实值 |
| Devpost 材料（2027-02-01） | Android Track（Kotlin Spatial）；官方模拟器 + pico-cli 可评审；$50k 奖池 | Devpost 项目页（英文简介可由中英键表同源翻译）、演示视频、GitHub 链接、技术说明（音频延迟方案与实测基准、许可台账、干净室声明） | T20 |

### 15.3 参考来源（核验记录）

**本机文件（绝对路径，2026-12-04 读取）**

- 排名与评分：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/RANKING.md`（第 49 行 musicspace 总表行；§3.12 第 158–163 行需求/可行性/许可/MVP；§4 排程第 192–216 行；§5.1 许可红线第 236 行 PianoBooster；§5.2 品牌禁用第 260–261 行；§5.3 素材红线第 269 行）。
- 格式模板：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/focusspace-SPEC.md`（15 章结构、构建基线、窗口/soak/测试/物料/占位与分工口径）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/spatialfiles-SPEC.md`（v0.1 草案抬头与档期写法）。
- 游戏/玩法调研：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/vr-game-inspo.md`（第 80 行 Pianovision MR 形态；C20 手势节奏第 257–260 行；眼手范式与验收协议）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/SPATIAL_GAME_STUDIES.md`（回声花园第 19–25 行、素材许可第 52 行、PICO SpatialAudio 样例 Apache-2.0）。
- 社区蓝图与硬件：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`（第 26 行 USB-C Host/USB-MIDI 能力表；§#10 第 346–371 行音乐实验室蓝图、Oboe/<15 ms 目标、蓝牙延迟防坑）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/CONTROLLERS_AND_TRACKERS.md`（HyperSense 50–500 Hz 第 24 行；Shared Space 输入映射第 117 行）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/CONTESTS_AND_AWARDS.md`（第 15–17 行双赛区时间/物料；第 48–52 行多窗口/30 分钟/前缀）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/SM8850P_OFFLINE_BENCHMARKS.md`（内存基线）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PITFALLS_AND_HARDWARE_BUGS.md`（音频陷阱域）。
- 素材台账：`/Users/ln/Developer/Personal/pico-asset-library/CATALOG.md`（§0 总览；§6 图标字体；§7 字体；§8.1 Kenney 音频第 240–245 行；§11.9 钟声第 419–425 行；§12 许可风险）；库内 `audio/manifest.json`、`kenney/` 各包 `License.txt`（选品时逐件核对）。
- 工具链：`/Users/ln/.local/bin/spacepro xr --help`（soak-test/input-probe/perfetto 等命令）；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-lint/`；`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/scripts/zero-leak-audit.sh`；`/Users/ln/Developer/Personal/cloudbreath-xr/docs/VIBELAB_RULES.md` 与 `tools/vibelab_check.py`。

**在线核验（2026-12-04，curl/gh）**

- Oboe 许可与能力：`https://raw.githubusercontent.com/google/oboe/main/LICENSE`（Apache-2.0 全文，HTTP 200）；`https://raw.githubusercontent.com/google/oboe/main/README.md`（API 16+、AAudio API 27+ 选择、Rhythm Game codelab 链接）；官方节奏 codelab `https://developer.android.com/codelabs/musicalgame-using-oboe`。
- AAudio 官方指南：`https://developer.android.com/ndk/guides/audio/aaudio/aaudio`（Android O 引入、LOW_LATENCY/POWER_SAVING 模式、异步回调）。
- AudioTrack.Builder：`https://developer.android.com/reference/android/media/AudioTrack.Builder`（`setPerformanceMode` 为 advisory request；`PERFORMANCE_MODE_LOW_LATENCY`）。
- MidiManager：`https://developer.android.com/reference/android/media/midi/MidiManager`（Added in API level 23）。
- FluidSynth 许可：`https://raw.githubusercontent.com/FluidSynth/fluidsynth/master/LICENSE`（GNU LGPL v2.1 全文）。
- PianoBooster 许可原文：经已登录 `gh api repos/pianobooster/PianoBooster/license` 读取 `develop` 分支 `license.txt`（base64 解码确认：应用 GPL-3.0-or-later；Documentation and Music 为 CC-BY）。
- Moonrider 许可：`https://raw.githubusercontent.com/supermedium/moonrider/master/LICENSE`（MIT, Copyright © 2018 Supermedium，HTTP 200）。
- 赛事官方：`https://spaceprogram-cn.picoxr.com/`、规则 PDF `https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf`、Devpost `https://pico-space-program.devpost.com/`（时间与奖池以 [`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 整理为准，提交前对照当期页面复核）。

**待核清单（不影响规格成立，实现/真机阶段闭环）**：①Space Pro/PICO OS 6 上 SoundPool 与 AAudio/Oboe 的实测端到端延迟、输出缓冲与路由（闸门 A）；②Space Pro USB-C/Developer Strap 对 USB-MIDI 键盘与 USB DAC 的枚举、供电与兼容性（闸门 B，需用户硬件）；③Vibe Lab 云构建对 NDK/CMake/Oboe 的支持；④PICO OS 6 上 BLE MIDI 行为与蓝牙音频延迟；⑤Devpost 官方模拟器的音频与 MIDI 能力；⑥内置公版曲目的逐首版权状态复核（拿不准即换原创曲）；⑦Kenney 鼓选品的人工听辨；⑧赛事前缀位置与标签字典的当期版本。

> 本文件 §1–§15 共同构成 MusicSpace 的产品、交互、音频、素材、数据、验收、排期与提交依据。实现阶段如发现 Spatial SDK 6.3.4 真机行为、Android 音频路由或 MIDI 通路与本文描述有出入（重点：§5.4 两个闸门、§3.5 多点指针映射、W1/W2 同屏生命周期、90 Hz 下 Canvas 瀑布成本），以 Space Pro 真机验证过的能力为准，先回写本文再改代码。
