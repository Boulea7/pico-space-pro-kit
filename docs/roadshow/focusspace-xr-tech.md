# 专注舱 FocusSpace · PICO Space Program 决赛路演套件（技术与生态叙事版）

> 用途：PICO Space Program 决赛路演，3 分钟、现场真机演示。
> 叙事主线：**技术与生态驱动**——PICO Space Pro 独有空间能力（Spatial SDK 6.3.4 四表面、系统眼动/捏合链、空间触觉）× 开源生态复利（MIT 公开仓、可复现素材与测试管线、姊妹项目内核复用、矩阵仓静态门禁）。
> 事实口径：全部功能、数字、路径均核对自 `/Users/ln/Developer/Personal/focusspace-xr` 当前工作树（核对日期 2026-12-05；HEAD `20d40068d983aeffcf4222d92cb78dc37a31a03c`）。测试数字以 2026-12-05 实测 JUnit XML 汇总为准：**31 个测试类、173 个用例、0 failures / 0 errors / 0 skipped**。
> 路径约定：图片与代码证据同时给出「focusspace-xr 仓相对路径」与「本机绝对路径」。本套件自身位于矩阵仓 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/focusspace-xr-tech.md`。
> 诚实口径：`store/screens/real-*.png` 与 `store/detail-*.jpg`、海报中的界面帧是应用自身 Compose UI 在 JVM 上的真实渲染帧（Roborazzi + Robolectric NATIVE Skia），**不是头显真机截图**；真机 30 分钟 soak 与实拍按 `docs/SOAK_CHECKLIST.md` 协议由维护者本人在 Space Pro 上执行。路演现场的真机操作本身就是最强证据，问答中不把 JVM 结果冒充真机结论。
> 合规：本套件全文不使用任何第三方影视、游戏、文学 IP 名称或受保护品牌形象；对标只做功能形态描述，不点名竞品。

---

## 0. 路演总策略：两条主线如何打满六项评分

评分权重：创新 25 · 功能 25 · 视觉 15 · 交互 15 · 路演 10 · 完成度 10。

| 评分维度（分值） | 本套件的主打证据 | 脚本节拍 | 幻灯片 |
| --- | --- | --- | --- |
| 创新（25） | 为空间计算重设的四表面信息架构（W1 主窗 + W2 独立统计窗 + 设置 Subwindow + Augment 胶囊），不是手机 UI 拉伸；原创电子木鱼是 W1 最大可交互主件，声/光/触觉/计数/连击五反馈；眼动捏合/手柄/键盘三通道等价同一控制器意图；复用自有纯 Kotlin 呼吸内核 | C4、C6、C8、C9 | P3、P4、P6 |
| 功能（25） | 番茄完整状态机（25/5、50/10、1–120 自定义、2/4/6 轮长休、暂停冻结、后台级联补算、≥60 秒防注水）；五轨混音（独立开关/音量、800 ms 淡变、竞态代际保护、音频焦点）；木鱼三音色/缩放/连击；W2 四大数字+7 日图+42 格月历+20 条记录+12 徽章；原子持久化 | C5–C9 | P5、P6 |
| 视觉（15） | 白色液态玻璃唯一令牌体系（暖奶白玻璃、138° 渐变反光边、专注蓝 `#2E5BFF`、暖木木鱼色）；原创 Canvas 木鱼与脚本生成图标/海报/详情图；中英双语几何一致 | C2、C6、C9 | P1、P4、P5 |
| 交互（15） | 60 dp 命中区、≥16 dp 间距、标准焦点语义；单一 StateFlow 多窗实时联动；七级返回链；大字号/实底高对比/减动效；全键盘映射与手柄 B 返回 | C4、C9 | P3、P6 |
| 路演（10） | 3 分钟内走完「启动→番茄→木鱼→声景→自然完成→呼吸→W2→双语设置→开源」真实闭环；逐秒脚本 + 切屏信号 + 失败兜底 + 10 问 | 全片 | 全 8 页 |
| 完成度（10） | 31 类 173 用例全绿（含固定种子 45 模拟分钟 soak 仿真、音频字节复现、i18n parity、Manifest 零权限门禁、Compose 渲染测试）；MIT、PRIVACY、ASSET_CREDITS、THIRD_PARTY_NOTICES 齐全；7 张详情图+海报+图标合规；`vibelab_check.py` 与 spatial-lint 门禁 | C10 | P7、P8 |

**三个必须让评委记住的记忆点**

1. **「这不是视频」**——开场 10 秒内大屏就是头显实时投屏，所有操作当场发生。
2. **「敲一下，五重反馈」**——木鱼名场面是全片情绪最高点，30 秒内完成连敲、连击 x5、键盘等价、静音不影响计数。
3. **「开源且可验证」**——结尾 18 秒给出 GitHub 仓库、MIT、173 个测试、可复现素材管线与生态矩阵，把「完成度」从口号变成可点击的证据。

**现场角色分工**

- **主讲（佩戴头显）**：只负责戴机操作与口述；不看电脑、不翻页。
- **副手（演示电脑旁）**：控制大屏信号切换（头显投屏 / 幻灯片 / 仓库页）、翻页、递手柄与物理键盘、必要时按键兜底、用 `adb` 做台下恢复（仅在设备异常时，由维护者本人执行）、计时举牌（剩 30 秒 / 10 秒）。
- **AV/场务（可选）**：负责投屏线/无线投屏、音量、备用机。

**大屏信号方案（赛前必须实测一次）**

- 主信号源为一台演示 Mac：一路接收 PICO Space Pro 投屏（PICO 投屏或官方投屏工具），一路跑幻灯片（建议导出 PDF 全屏 + 保留 PPT/Keynote 源文件）。
- 若现场有两块屏：评委主大屏全程头显投屏；侧屏/主讲笔记本放幻灯片，副手按节拍翻页。
- 若只有一块屏：按脚本表「大屏信号」列的切屏点切换；**演示操作段（C5–C9）一律切回头显投屏**，幻灯片只在 C1、C3、C4、C10 停留。
- 所有幻灯片与图片提前离线复制到演示电脑本地目录与一个 U 盘；仓库页提前 `git clone` 一份到本地或准备好离线 HTML/PDF，不依赖现场网络。

---

## 1. 逐秒脚本（0:00–3:00：讲稿 + 同步画面/操作）

### 1.1 时间轴总表（180 秒无空档，关键事件精确到秒）

编排前提（赛前由维护者设好，见 §3.2）：W1 番茄自定义 **专注 1 分钟 / 短休 1 分钟**；设置中「休息呼吸引导」默认开、模式「方块 4-4-4-4」；木鱼音效开；声景「雨」默认开 40%；媒体音量可闻；语言中文。按 C5 在 **0:46 启动** 1 分钟块，则自然完成时刻约 **1:46**，正好落在 C8。

| 时间码 | 秒 | 节拍 | 大屏信号 | 主讲操作 | 讲稿锚点（详见 §1.2 逐字稿） |
| --- | --- | --- | --- | --- | --- |
| 0:00–0:06 | 0–6 | C1 封面定场 | **Slide P1**（宽海报主视觉） | 已戴好头显、站立于演示区；副手确认信号与计时 | 「各位评委老师好，我们是 FocusSpace 专注舱。」 |
| 0:06–0:12 | 6–12 | C2 真实首屏 | 切**头显投屏 W1** | 视线缓慢扫过 W1 双栏：左蓝计时环+配置，右暖木木鱼，底部蓝色 CTA | 「请看大屏，这是 Space Pro 里正在运行的真实应用。」 |
| 0:12–0:18 | 12–18 | C3a 问题（平面困境） | 切 **Slide P2** | 主讲在头显内保持 W1；副手翻 P2 | 「手机番茄 App 是一张平面列表……」 |
| 0:18–0:26 | 18–26 | C3b 问题（VR 现状） | 切回**头显 W1** | 视线落在底部 CTA 与 60 dp 控件上，让 hover 高亮出现一次 | 「VR 里很多放松作品是视频贴图，或者动不了、进不去。」 |
| 0:26–0:34 | 26–34 | C4a 技术主张 | 切 **Slide P3**（四表面架构+首屏图） | 主讲不操作；副手翻 P3 | 「答案是原生空间架构：四个空间表面，共享一个状态流。」 |
| 0:34–0:46 | 34–46 | C4b 三通道+编排说明 | 停 **P3**（或切 W1 待命） | 主讲把手从手柄移到自然位；副手把物理键盘放到主讲手边 | 「眼动捏合、手柄、键盘等价……这一轮编排成一分钟。」 |
| 0:46–0:54 | 46–54 | C5 启动番茄 | **头显 W1** | 注视底部「开始专注」→ 高亮 → 捏合（不稳则副手按 `Space`） | 「现在开始——计时环变蓝，配置锁定，第 1/4 轮。」 |
| 0:54–1:00 | 54–60 | C6a 木鱼起敲 | 头显 W1（右栏木鱼） | 注视木鱼本体，捏合敲第 1–3 次，节奏约每秒 1 次 | 「右边这只木鱼，是主面板最大的可交互件。」 |
| 1:00–1:12 | 60–72 | C6b 连敲与连击 | 头显 W1 | 继续捏合第 4–8 次；**第 5 次后停顿约 0.5 秒**再连敲，制造「连击 x5」金色徽章 | 「每一次敲击有五种反馈：声、回弹、金光粒子、触觉、计数连击。」 |
| 1:12–1:18 | 72–78 | C6c 键盘等价 | 头显 W1 | 副手在物理键盘短促点按 `K` 2 次（主讲口播引导） | 「用键盘 K 也能敲，走的是同一个控制器。」 |
| 1:18–1:24 | 78–84 | C6d 静音验证 | 头显 W1 | 捏合木鱼卡「木鱼音效」Switch 关闭 → 再敲 2 次 → 重新打开 | 「静音后敲击照常，计数和连击不受影响。」 |
| 1:24–1:34 | 84–94 | C7a 声景开关 | 头显 W1（右栏声景卡，必要时视线/滚动到声景卡） | 依次捏合打开「雨」「林鸟」两条轨道 | 「五轨声景：三条 CC0，两条脚本合成。」 |
| 1:34–1:44 | 94–104 | C7b 音量与竞态 | 头显 W1 | 拖「雨」音量滑块到约 60%（或聚焦后方向键）；快速连点一次某轨开关 | 「800 毫秒淡入，多轨叠加；快速连点不丢声道。」 |
| 1:44–1:50 | 104–110 | C8a 到点完成 | 头显 W1 | 停止操作，看向计时环；**约 1:46 自然到点**：完成面板+轻铃+成功触觉 | 「一分钟到了——完成面板、轻铃、落盘。」 |
| 1:50–2:02 | 110–122 | C8b 呼吸闭环 | 头显 W1（呼吸环） | 看呼吸环走完 2–3 个相位（「吸气 · 2」等）；相位切换轻铃 | 「自动进入短休，方块 4-4-4-4 呼吸引导，内核复用自开源姊妹项目。」 |
| 2:02–2:06 | 122–126 | C8c 跳过休息 | 头显 W1 | 捏合「跳过休息」 | 「跳过休息，轮次推进，回到准备开始。」 |
| 2:06–2:14 | 126–134 | C9a 打开 W2 | 头显（W2 独立窗口出现） | 捏合顶栏「统计」（或副手按 `S`）；W2 与 W1 同屏 | 「打开第二窗口：四大数字、近七天柱状图，和主界面实时同步。」 |
| 2:14–2:20 | 134–140 | C9b 翻月 | W2 | 捏合月历 `‹` 翻到上月，再捏 `›` 回当月 | 「月历打卡可翻页，未来月份不可翻。」 |
| 2:20–2:26 | 140–146 | C9c 双语 | 头显 W1（W2 关闭后） | 捏合「关闭窗口」（或 `Esc`）；点顶栏/胶囊「EN」→ 全 UI 英文；再点「中」 | 「一键英文，全界面跟随，几何不变。」 |
| 2:26–2:34 | 146–154 | C9d 设置与无障碍 | 设置 Subwindow | 点齿轮（或 `G`）打开设置；依次展示大字号/降低透明度/减少动效开关（不一定要真改，指出即可）；`Esc` 关闭 | 「60 dp 热区、大字号、高对比、减动效，还有全键盘映射。」 |
| 2:34–2:44 | 154–164 | C10a 开源证据 | 切 **Slide P7**（工程质量） | 主讲回到 W1 站姿；副手翻 P7，可选切浏览器到 GitHub 仓库页 | 「代码 MIT 公开，零权限、完全离线；31 个测试类、173 个用例全绿。」 |
| 2:44–2:52 | 164–172 | C10b 生态 | 切 **Slide P8**（开源生态与路线） | 副手翻 P8 | 「木鱼音色、图标、海报全部脚本可复现；它是我们十六个开源 XR 作品生态的一环。」 |
| 2:52–3:00 | 172–180 | C11 收尾 | 切回**头显 W1** 首屏（或停 P8 金句页） | 主讲面向评委，一句收束；鞠躬/进入问答 | 「专注舱把番茄钟、声景和木鱼做成一扇真正的空间窗口：完全离线、开源、可验证。谢谢！」 |

> 弹性规则：C5 启动时刻若因开场切屏延迟超过 0:50，把编排块在赛前改为 **90 秒自定义**（或现场接受 C8 用「结束并记录」闭环替代，见 §3.4 预案 P3）；C9 的设置段可压缩为只打开面板 3 秒即关；C10 若超时，只保留「MIT + 173 测试 + 仓库地址」三句。任何压缩都不得删掉 C6 木鱼与 C8 完成闭环。

### 1.2 连贯逐字讲稿（带时间锚，可直接排练；全文约 720 字）

> 语速建议 240–260 字/分钟，演示动作处留白；括号内为动作/信号提示，不念。

**[0:00]（Slide P1）** 各位评委老师好，我们是 **FocusSpace 专注舱**——一款为 PICO Space Pro 原生打造的空间专注工具。

**[0:06]（切头显投屏 W1）** 请看大屏：这是头显里正在运行的真实应用，不是录好的视频。左边是计时环和番茄配置，右边是一只我们原创绘制的暖木电子木鱼，底部是常驻的主按钮。接下来三分钟，每一个操作都当场发生。

**[0:12]（切 P2）** 我们为什么做它？手机上的番茄 App 是一张平面列表：你刚按下开始，通知、社交入口仍在同一屏包围你。而 VR 里的放松类作品，很多是全景视频贴图，或者干脆「动不了、进不去」。专注需要的，是一个不被打断、伸手可及的空间。

**[0:26]（切 P3）** 专注舱的答案是原生空间架构：W1 主控制台、独立的 W2 统计窗、设置子窗和底部状态胶囊——四个 PICO Spatial 表面，共享同一个状态流，任何一个窗口操作，其余表面同帧刷新。眼动注视捏合、手柄射线扳机、物理键盘，走的是同一批控制器意图，三条通道完全等价。

**[0:46]（切回 W1，启动）** 现在开始。为了让各位在三分钟内看到完整闭环，我们把这一轮编排成一分钟；日常使用是标准的 25 分钟。注视底部「开始专注」，高亮，捏合——计时环变蓝、开始倒数，配置行锁定，状态是「专注中，第 1 / 4 轮」。

**[0:54]（敲木鱼）** 右边这只木鱼，是主面板上最大的可交互件。注视它，捏合，敲。（敲声）每一次敲击同时触发五种反馈：程序合成的木鱼声、鱼身 180 毫秒回弹、暖金光环与粒子、约 18 毫秒短触觉，以及计数和两秒连击。连敲到第五次以后，连击升到 x5，徽章变成金色增强。（副手按 K）键盘 K 同样能敲，结果完全一致。（关音效再敲）现在关掉木鱼音效再敲——没有声音，但回弹、金光、触觉、计数和连击一个不少；这个静音开关独立持久化。

**[1:24]（声景）** 左下方是五轨声景：雨、林鸟、风是 CC0 授权音频，白噪和棕噪由固定种子脚本离线合成。打开雨和林鸟，音量拖到六成——800 毫秒淡入，五条轨道任意叠加；快速连点开关，混音器的代际保护保证不丢声道、不留静音。

**[1:44]（到点）** 一分钟到了。（完成铃）完成面板、轻铃、成功触觉，这条会话已经原子落盘。引擎自动进入一分钟短休，呼吸环按方块 4-4-4-4 引导，相位切换有轻铃。这套呼吸数学来自我们开源生态中的姊妹项目云息：纯 Kotlin 内核快照复用、逻辑不改、测试随仓。（跳过）跳过休息，轮次推进，回到准备开始。

**[2:06]（W2）** 打开 W2 统计窗：今日专注分钟、番茄数、连续天数、木鱼数，加上近七天柱状图，和 W1 读的是同一个状态。月历可以翻页，下方还有十二枚全部由本地日志派生的成就徽章。（关 W2，切 EN）一键切到 English，全界面文案即时跟随，两种语言下几何完全一致。（开设置）设置里有 1.15 倍大字号、实底高对比、减少动效，以及完整键盘映射——我们为佩戴不稳、追踪抖动的现场情况，准备了手柄和键盘的完整等价路径。

**[2:34]（切 P7）** 这一切都在公开仓库里：产品代码 MIT 许可，Manifest 不声明任何权限、源码没有网络库，应用在技术上完全离线。31 个测试类、173 个用例全绿，其中包括固定种子的 45 个模拟分钟稳定性仿真；三种木鱼音色、图标、海报都由可复现脚本生成，每一条音频的许可和来源都有台账。

**[2:44]（切 P8）** 专注舱不是孤例：它和云息、空间文件、空间课件等十六个开源 XR 作品共享同一套起手模板、物料校验器和空间人体工学静态门禁——这就是生态的复利。

**[2:52]（切回 W1）** 专注舱把番茄钟、五轨声景和一只敲得爽的原创木鱼，做成一扇真正的空间窗口：**完全离线、开源、可验证**。谢谢各位评委！

### 1.3 主讲提词卡（打印 A5，只留关键词）

```
0:00  P1 封面：FocusSpace 专注舱 · Space Pro 真实应用
0:06  W1 首屏：左环右鱼，底部 CTA ——「不是视频」
0:12  P2 问题：平面列表被通知包围；VR 贴图/进不去
0:26  P3 架构：四表面 · 一个 StateFlow · 三通道等价
0:46  开始（编排 1 分钟）：注视 CTA→高亮→捏合 / Space
0:54  木鱼 ×6–8：五反馈；第 5 次停半秒 → 连击 x5 金
1:12  副手 K×2（键盘等价）
1:18  关木鱼音效 → 敲 2 → 开（计数照常）
1:24  声景：开雨+林鸟，雨音量 60%，连点一次开关
1:46  到点：完成面板+铃+触觉（别慌，让它自己走）
1:50  呼吸环 4-4-4-4 看 2 相位 → 2:02 跳过休息
2:06  S/统计 → W2：四数字+7 日图 → 翻月 → Esc 关
2:20  EN → 全英文 → 中
2:28  G 设置：大字号/高对比/减动效 → Esc
2:34  P7 开源：MIT · 零权限 · 31 类 173 测 · 45 模拟分钟
2:44  P8 生态：脚本管线 · CC0 台账 · 16 个开源 XR 矩阵
2:52  回 W1 金句：离线 · 开源 · 可验证 → 谢谢
```

---

## 2. 幻灯片大纲（8 页，每页标题/要点/配图来源）

> 制作规格：16:9，建议 2560×1440 导出；视觉沿用应用令牌——暖奶白背景 `#FBFAF7`、专注蓝 `#2E5BFF`、暖木 `#C98A4B`、松绿 `#3F7A5B`、危险柔红 `#B2402F`；字体用仓库内 OFL 的 Noto Sans SC（`/Users/ln/Developer/Personal/focusspace-xr/tools/fonts/NotoSansSC-VF.ttf`，SIL OFL 1.1）。每页字少图大，正文 ≥24 pt（投屏可读），每页一个核心句。所有图片路径均已确认存在。

### P1 · 封面：专注舱 FocusSpace —— PICO Space Pro 原生空间专注舱

- 核心句：**番茄钟 × 五轨声景 × 原创电子木鱼，同处一扇白色液态玻璃空间窗口。**
- 要点条（4 个胶囊，直接用海报现成文案）：番茄钟 25/5·50/10·1–120 自定义；五轨白噪音混音；原创电子木鱼；中英双语·离线零权限。
- 页脚：仓库地址 `github.com/Boulea7/focusspace-xr`；赛事标记「PICO Space Program 决赛路演」；团队/汇报人占位（由申报人本人填写，本套件不含个人信息）。
- 配图来源（整页主视觉，已含标题与界面合成，可直接满版或右 2/3 铺图）：
  - `/Users/ln/Developer/Personal/focusspace-xr/store/poster-2560x1440.jpg`（2560×1440 JPG，宽海报，由 `tools/make_poster.py --screenshot store/screens/real-desk-overview-zh.png` 合成；图中界面为 JVM 真实 Compose 渲染帧）
  - 品牌角标备选：`/Users/ln/Developer/Personal/focusspace-xr/store/icon-1024.jpg`（1024×1024，原创暖木木鱼+专注蓝玻璃卡）
- 联动脚本：C1（0:00–0:06）。
- 设计备注：海报本身已含「PICO SPATIAL COMPOSE · FOCUSSPACE」胶囊与 GitHub 页脚，P1 可直接用海报全屏，仅叠加决赛标题条。

### P2 · 问题：专注的敌人，是「平面里的包围」

- 核心句：**手机番茄 App 把专注压进一张列表；VR 里的放松内容常常只是一张贴图。**
- 要点：
  1. 手机端：计时、通知、社交入口同屏竞争，专注依赖意志力对抗环境。
  2. 头显品类调研（2026-12-04 口径，见 `docs/SPEC.md` §3）：国区冥想/放松付费品差评集中在「全景视频冒充内容」「就是一张图」「动不了 / 手柄消失 / 进不去」；电子木鱼品类有「木鱼为什么拿不起来」「求加音色与敲击手感」的真实差评。
  3. 计时品类在主流 VR 商店近乎空白或为僵尸计时器；多窗口与眼手交互没有被真正利用。
  4. 决赛要求现场真机、真闭环——演示本身就是对这些差评的回答。
- 配图来源（本页以自制「平面列表 vs 空间窗口」对比图为主；如需真实界面配图，用最小窗口回退帧证明布局韧性）：
  - `/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-desk-narrow-zh.png`（2240? 实测 1760×1200，W1 下限 880×600 dp 单栏回退真实渲染帧；仓相对路径 `store/screens/real-desk-narrow-zh.png`）
  - 证据文档：`/Users/ln/Developer/Personal/focusspace-xr/docs/SPEC.md` §3「对标与差异化」
- 联动脚本：C3a（0:12–0:18），讲 8 秒即切回真机。
- 设计备注：对比图左栏画手机平面列表（灰、拥挤、通知红点），右栏画空间双栏玻璃窗（蓝环+木鱼），右栏直接引用 P3 的 overview 图缩略。

### P3 · 技术架构：PICO Space Pro 的四个独有空间表面，一个状态流

- 核心句：**我们用满 Spatial SDK 6.3.4 的窗口能力，但只让一个 `FocusController` 持有全部状态。**
- 要点（左：四表面表；右：架构流图）：
  1. **W1 主控制台**：Manifest `MainPlanarWindow`，`Form.Planar` + `materialbackground=1`，默认 1120×720 dp，可移动/缩放，最小 880×600；玻璃内宽 ≥900 dp 双栏、否则单栏滚动回退。
  2. **W2 统计窗**：独立 `WindowContainer(id="focus_stats")`，720×820 dp，固定 id 单例，`resizeType=Automatic`；由 W1 经 `LocalSpatialNavigator` 按需打开。
  3. **设置 Subwindow**：`Subwindow(Placement.Right, 360.dp)`，跟随视点。
  4. **Augment 状态胶囊**：底部锚点，常驻阶段/剩余时间/今日番茄与木鱼数。
  5. 状态骨架：`FocusApplication` 建进程级 `FocusController`（单一 `StateFlow<FocusState>` + 主线程 200 ms tick + 单线程 IO）；四个表面只 collect、只发 intent，不持数据副本；语言切换改 StateFlow 重组，不重建 Activity。
  6. 输入层：PICO 设计控件的系统 hover/click 链承载眼动注视+裸手捏合与手柄射线扳机；根级 `onKeyEvent` 承载物理键盘；三条通道调用同一批意图。
- 配图来源：
  - 主图：`/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-desk-overview-zh.png`（2240×1440，W1 生产默认几何双栏真实帧；仓相对 `store/screens/real-desk-overview-zh.png`）
  - W2 图（小卡）：`/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-stats-top-zh.png`（1440×1640）
  - 代码证据：`/Users/ln/Developer/Personal/focusspace-xr/app/src/main/kotlin/io/github/boulea7/focusspace/Main.kt`、`platform/LaunchActivity.kt`、`state/FocusController.kt`、`app/src/main/AndroidManifest.xml`
- 联动脚本：C4（0:26–0:46）。
- 设计备注：架构图用四个玻璃圆角矩形（W1/W2/Subwindow/Augment）汇入中心蓝色 `FocusController · StateFlow`，下方挂 `PomodoroEngine / FishStats / SoundscapeMixer / WoodfishPlayer / BreathTimeline / FocusLogStore`。

### P4 · 名场面：一只「敲得起来、敲得爽、敲得可验证」的原创木鱼

- 核心句：**木鱼不是一张贴图，而是 W1 最大的可交互主件：一次敲击，五重反馈。**
- 要点：
  1. 原创造型：`WoodfishPad.drawWoodfishBody` 纯 Compose Canvas 绘制暖木鱼身（亮 `#D9A066`→主木 `#C98A4B`→暗纹 `#8F5E33`、木纹弧、刻缝）；品牌源由 `tools/make_woodfish_source.py` 4× 超采样生成。
  2. 五反馈同步：SoundPool 合成音（`maxStreams=16`，三音色）；180 ms 回弹（新敲击重启不排队）；暖金光环 + 7 粒粒子（`bursts` 上限 14，约 500 ms 消亡）；18 ms/180 Hz 短触觉（经 Spatial Haptic，不走 Vibrator、无需权限）；计数 + 2 秒连击窗口，x5 金色增强。
  3. 三音色（清亮/低沉/引磬轻叮）由 `tools/gen_woodfish.py` 固定种子 7101/7102/7103 数学合成 WAV，`AudioGeneratorReproTest` 重新生成做字节级比对。
  4. 三通道等价：注视捏合 / 手柄扳机 / 键盘 `K`（忽略长按重复）；缩放 0.8–1.4（`[`/`]`、A−/A+、滑块、双指手势）。
  5. 静音独立持久化：关音效后视觉/触觉/计数/连击全部照常。
- 配图来源：
  - 主图：`/Users/ln/Developer/Personal/focusspace-xr/store/detail-1.jpg`（2560×1440，商店详情图第 1 张，木鱼特写+连击 x5）
  - 源帧（更高清原始）：`/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-desk-fish-strike-zh.png`（2240×1440）
  - 控件证据：`/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-desk-fish-controls-zh.png`（三音色+缩放行）；开关证据 `real-desk-fish-sound-zh.png`（1280×1560）
  - 脚本源：`/Users/ln/Developer/Personal/focusspace-xr/tools/make_woodfish_source.py`、`tools/gen_woodfish.py`
- 联动脚本：C6（0:54–1:24）——本页在演示段作为侧屏/提词页；若单屏切屏，可在 C6 开始前不切（保持真机），P4 供问答与候场展示。

### P5 · 功能闭环：番茄状态机 × 五轨混音 × 呼吸引导

- 核心句：**每个功能都是真实闭环，没有视频贴图、没有半成品入口。**
- 要点（三栏）：
  1. **番茄钟**：25/5、50/10 预设，专注 1–120 分钟、短休 1–30、长休 5–60 自定义，每 2/4/6 块一次长休；时间戳+截止时间模型，暂停冻结剩余、恢复重建截止，后台大 tick 级联补算「到点→自动休息」；提前结束 ≥60 秒才计分钟/打卡，自然完成才计番茄，防注水。
  2. **五轨声景**：雨/林鸟/风（CC0-1.0 OGG，约 1.27 MiB，逐条台账含 URL/作者/SHA-256）+ 白噪/棕噪（固定种子合成无缝 WAV）；5 个复用 MediaPlayer、800 ms 淡变、开关代际保护、音频焦点三态处理；全部播放 `runCatching` 兜底，音频失败不影响计时与计数。
  3. **呼吸引导**：方块 4-4-4-4 / 4-7-8 / 共振 5.5 次每分；vendored 云息纯 Kotlin 内核（快照复制、包名迁移、逻辑不改、来源 commit 登记于 `breath/BreathTimeline.kt` 头注释与 `THIRD_PARTY_NOTICES.md`）；相位环/文字/轻铃与休息倒计时并行不互驱。
- 配图来源（三图并排或轮播）：
  - 运行中：`/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-desk-running-zh.png`（2240×1440；英文同状态 `real-desk-running-en.png`）
  - 声景：`/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-soundscape-mix-zh.png`（2192×1320；对应 `store/detail-7.jpg`）
  - 呼吸：`/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-break-breath-zh.png`（2240×1440；对应 `store/detail-6.jpg`）
  - 代码证据：`core/PomodoroEngine.kt`、`core/FocusRules.kt`、`audio/SoundscapeMixer.kt`、`breath/BreathTimeline.kt`（均在 `/Users/ln/Developer/Personal/focusspace-xr/app/src/main/kotlin/io/github/boulea7/focusspace/` 下）
- 联动脚本：C5、C7、C8（0:46–2:06）。

### P6 · 数据与成长：W2 统计窗 + 12 枚纯本地徽章 + 无障碍

- 核心句：**W1 的每一次专注与敲击，都在 W2 同帧变成可回看的成长曲线；长时间佩戴的人也能用。**
- 要点：
  1. W2 四大数字（今日分钟/番茄/连续天数/木鱼击）、近 7 日自绘柱状图（柱顶数值+今日专注蓝，不仅靠颜色）、42 格月历五档填充+对勾（不可翻到当前月之后）、最近 20 条记录。
  2. 12 枚成就徽章全部由现有日志纯函数确定性派生（番茄/连续 3·7·28 天/木鱼百击·千击·万击/连击 x10·x25），Canvas 自绘无图片资源、无新持久化；零记录新用户有居中英雄卡与「去开始第一个专注」CTA。
  3. 统计口径有测试锁定：streak 跨月与「今天无记录从昨天起算」、≥60 秒规则、提前结束用真实秒数描述（如「0 分 12 秒 · 专注」）。
  4. 无障碍：≥60 dp 命中区、≥16 dp 间距、破坏性操作 ≥24 dp；标准焦点与 `contentDescription` 语义；1.15× 大字号、降低透明度实底高对比、减少动效（粒子降级单次闪光）；零悬停震动；`Esc`/手柄 B 七级返回链（W2→清空确认→设置→结束确认→完成面板→运行中结束确认→根退出）。
  5. 双语：`i18n/FocusStrings.kt` 中英数据类，`I18nCompletenessTest` 锁定键集合 parity 并扫描无遗漏中文字面量。
- 配图来源：
  - KPI+7 日图：`/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-stats-top-zh.png`（1440×1640；`store/detail-4.jpg`）
  - 徽章墙：`/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-stats-achievements-zh.png`（1440×1640；`store/detail-3.jpg`）
  - 月历：`/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-stats-week-zh.png`（1440×1640；`store/detail-5.jpg`）
  - 空状态：`/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-stats-empty-zh.png`
- 联动脚本：C9（2:06–2:34）。

### P7 · 工程质量：173 个测试、确定性 soak、零权限门禁与物料管线

- 核心句：**路演里看到的每个效果，仓库里都有测试和门禁在守。**
- 要点（数据卡 + 命令行排版，本页不用位图）：
  1. **测试**：31 个测试类 / 173 个用例，JVM 汇总 0 failures / 0 errors / 0 skipped（2026-12-05 实测 XML）；覆盖番茄状态机（16 用例）、落盘原子写/`.bak`/损坏隔离/高版本降级、统计口径、木鱼连击与 burst 上限、呼吸时序常量、i18n parity、Manifest 零权限、音频再生成字节比对、28 天演示种子、12 徽章评估、Roborazzi 真实 Compose 渲染（16 个截图用例）。
  2. **确定性 soak**：`SoakSimulationTest` 固定种子 `20261204`、假时钟驱动 45 模拟分钟（2700 个秒级步 + 后台大跳变），含开始/暂停/恢复/自然完成/提前结束/跳过休息/语言切换/10 次落盘重载/一次清空；断言状态机不变量与各上限；同种子两次回放字节一致，单场景约 0.12 秒。
  3. **门禁**：`ManifestGateTest` 锁零 `uses-permission`；CI（`.github/workflows/ci.yml`，JDK 17）跑 `assembleDebug testDebugUnitTest`；`tools/vibelab_check.py` 校验清单/物料尺寸体积/APK `zipalign -P 16` 与 16 KB ELF 对齐（基线 `PASS 27 · WARN 0 · FAIL 0`）；矩阵仓 `tools/spatial-lint/cli.mjs --strict` 空间人体工学静态门禁 0 error；IP/泄漏/许可三脚本。
  4. **物料管线**：`make_woodfish_source.py / make_icon.py / make_poster.py / gen_woodfish.py / gen_audio.py` 全部仅依赖 Pillow 或 Python 标准库、固定种子、可一键再生成；商店 20 张 `real-*.png` 由 `:app:recordStoreScreens` 产出。
  5. **构建事实**：Kotlin 2.1.20 / AGP 8.13.2 / compile·target SDK 35 / minSdk 32 / 仅 arm64-v8a / 16 KB 页对齐；本机 debug APK 约 34.5 MB、release unsigned 约 27.3 MB（预算 ≤40 MB）。
- 配图/证据来源：
  - 测试目录：`/Users/ln/Developer/Personal/focusspace-xr/app/src/test/kotlin/io/github/boulea7/focusspace/`（31 个 `*Test.kt`）
  - Soak 报告协议：`/Users/ln/Developer/Personal/focusspace-xr/docs/SOAK_CHECKLIST.md`
  - 校验器：`/Users/ln/Developer/Personal/focusspace-xr/tools/vibelab_check.py`；空间 lint：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-lint/cli.mjs`
  - 品牌角标（可选）：`/Users/ln/Developer/Personal/focusspace-xr/store/icon-1024.jpg`
  - 现场可跑（若评委要求）：`cd /Users/ln/Developer/Personal/focusspace-xr && JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 ANDROID_HOME=$HOME/Library/Android/sdk ./gradlew --offline testDebugUnitTest`
- 联动脚本：C10a（2:34–2:44）。
- 设计备注：四个大数字卡 `31 测试类 / 173 用例 / 45 模拟分钟 / 0 权限`，下方一行命令 `./gradlew testDebugUnitTest` 与 `vibelab_check.py · PASS 27 / WARN 0 / FAIL 0`。

### P8 · 开源生态与路线：一个 MIT 仓库，是十六个 XR 作品的复利节点

- 核心句：**FocusSpace 以 MIT 公开；它长在一套可复用的开源 XR 工程生态上，也反哺这套生态。**
- 要点：
  1. **本仓**：`github.com/Boulea7/focusspace-xr` 公开，产品代码与原创素材 MIT（Copyright (c) 2026 Boulea7）；音频 CC0 或自合成；第三方许可与来源台账完整（`LICENSE`、`PRIVACY.md`、`ASSET_CREDITS.md`、`THIRD_PARTY_NOTICES.md`）。
  2. **内核复用**：呼吸领域核心与空间触觉适配快照自姊妹项目 `cloudbreath-xr`（同为 MIT、同一作者生态），来源 commit 与 MIT 全文登记；不引入构建依赖、不复制对方 UI。
  3. **工具链复用**：Vibe Lab 起手模板与校验器 `Boulea7/vibelab-starter`、矩阵仓 `pico-space-pro-kit-claude` 的 spatial-lint 与长规格库、本机 `pico-asset-library` 的 CC0 音频台账，被本仓直接使用并按规登记。
  4. **生态矩阵**：同一公开账号下已有 16 个 XR 仓库（专注舱、云息、空间单词卡、眼神交互、灯下回信、空间文件、抽象名画馆、临摹台、激光派对、描图台、空间相册、健身计数、空间拼图、空间音乐、OpenStereo、空间课件），共享单 Application 工程结构、零权限离线口径、45 分钟 soak 仿真、真实 Compose 渲染物料管线与中英 parity 测试模式。
  5. **赛后路线**：按 `docs/SPEC.md` §11.4 在 Space Pro 完成 30 分钟真机 soak（0 崩溃/0 ANR、内存/帧率/热预算）与 <3 分钟实录；用 2560×1440 真机帧替换商店 JVM 帧；v1.1 评估自定义音轨导入（SAF）与云息深链；出现第三个呼吸使用者时再抽独立 `space-breath-core` 库。
- 配图来源：
  - 主视觉：`/Users/ln/Developer/Personal/focusspace-xr/store/poster-2560x1440.jpg` 或方海报 `/Users/ln/Developer/Personal/focusspace-xr/store/square-poster-1024.jpg`（1024×1024）
  - 生态证据台账：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`（16 仓与提交 ID 表）
  - 许可台账：`/Users/ln/Developer/Personal/focusspace-xr/THIRD_PARTY_NOTICES.md`、`/Users/ln/Developer/Personal/focusspace-xr/ASSET_CREDITS.md`
  - 自制生态节点图：中心 `focusspace-xr (MIT)`，连线 `cloudbreath-xr`（呼吸内核/触觉）、`vibelab-starter`（模板/校验器）、`pico-space-pro-kit-claude`（spatial-lint/规格）、`pico-asset-library`（CC0 台账）与外围 12 个作品仓。
- 联动脚本：C10b（2:44–2:52）与 C11 收尾（2:52–3:00 切回真机 W1）。
- 设计备注：右下角放仓库 URL 大字与（可选）二维码；二维码用 `qrencode` 或幻灯片自带功能离线生成，指向 `https://github.com/Boulea7/focusspace-xr`。

---

## 3. 真机演示步骤与失败兜底

### 3.1 设备、物料与角色清单（赛前一天备齐）

- [ ] PICO Space Pro 一台（主力）：电量 ≥80%，头带与瞳距调好；PICO OS 6、已登录开发者模式、`adb` 可用。
- [ ] 候选 APK 已安装并启动验证：`/Users/ln/Developer/Personal/focusspace-xr/app/build/outputs/apk/debug/app-debug.apk`（2026-12-04 构建，约 34.5 MB）或当天用 `./gradlew assembleRelease -Pvibelab.localDebugSigning=true` 构建的 `app/build/outputs/apk/release/app-release.apk`；安装命令由维护者本人执行：`adb devices && adb install -r <apk>`。
- [ ] **备用 Space Pro 一台（强烈建议）**：提前安装同一 APK、设好同一套 1 分钟编排与呼吸默认、充好电、完成一次启动验证。
- [ ] PICO 手柄一对：电量充足、已配对、射线可见；备用电池/充电线。
- [ ] 物理蓝牙键盘一个（Android 标准 KeyEvent 即可）：提前与头显配对，现场测试 `Space / K / S / G / Esc`；或用 USB 键盘经 OTG（按现场接口）。
- [ ] 演示 Mac：投屏接收端（PICO 投屏工具/官方投屏）、幻灯片 PDF 与源文件、仓库本地克隆或离线页面、备份视频与图片文件夹、`adb` 平台工具。
- [ ] 备份物料 U 盘：8 页幻灯片 PDF、`store/` 全部海报与详情图、`store/screens/` 20 帧、彩排录制的 3 分钟真机视频（见 §3.5 L3）。
- [ ] 音频：头显媒体音量调到 70%–80%；现场环境噪声评估；木鱼声与完成铃在彩排时确认可被评委席听到（必要时用头显外放或外接小音箱，注意不要引入延迟）。
- [ ] 网络：演示 Mac 可联网（仅用于可选的 GitHub 现场页）；**应用本身飞行模式也能全流程**，赛前可开飞行模式验证一次。
- [ ] 计时：副手手机/计时器，设 150 秒（剩 30 秒举牌）与 170 秒（剩 10 秒）提醒。

### 3.2 演示前准备时间表（评委入场前完成，不计入 3 分钟）

**T-40 分钟（安装与启动）**

1. 主力机 `adb devices` 确认在线；安装候选 APK；头显应用列表点「专注舱」启动一次，确认 W1 正常渲染、冷启动到可交互 ≤3 秒（SPEC 预算）。
2. 备用机同样安装、启动、编排。

**T-25 分钟（数据编排，二选一，推荐 A）**

- **A. 完整闭环版（本脚本采用）**：W1 左栏点「自定义」，专注时长设 **1 分钟**、短休 **1 分钟**（滑块或聚焦后方向键 ±1，Shift ±5）；顶栏齿轮 →「呼吸」分区打开「休息呼吸引导」默认开关、模式保持「方块 4-4-4-4」。这些设置写入 SharedPreferences，**重启应用/头显后保留**。
- **B. 数据丰满版（W2 数字更好看）**：赛前先完整跑一个 1 分钟块并打开一次 W2；或在设置 →「数据」区点「载入演示数据」（确认卡后播种确定性近 28 天记录：今日 128 分钟 · 6 番茄 · 28 天 · 36 木鱼击）。注意：播种数据与 `store/screens/` 样例帧同源但属于本机真实存储；问答中主动说明「W2 数字来自本机记录，商店图是 JVM 渲染帧」。
- 若采用 A 且不播种，W2 在 C9 打开时只有本次 1 分钟记录（四大数字为 1/1/1/若干击），这是真实且可信的；想让 W2 画面丰满，用 B 的播种，二者可叠加（先播种再跑 1 分钟块）。

**T-15 分钟（输入链彩排）**

1. 戴好头显、调瞳距；注视底部 CTA 应出现高亮，捏合可激活；注视木鱼出现高亮、捏合有五反馈。
2. 手柄射线指向 CTA 与木鱼各试一次扳机。
3. 物理键盘试 `Space`（开始/暂停）、`K`（敲 3 次）、`S`（开 W2）、`Esc`（关）、`G`（设置）。
4. 声景开「雨」确认可闻；木鱼音效开关为开。
5. 投屏到评委大屏，确认分辨率、声音（若投屏带音频）、幻灯片切屏信号；用秒表完整走一遍 §1 脚本，确认 3 分钟内可走到 C11。

**T-5 分钟（最终状态复位）**

1. 把应用复位到 W1 READY 首屏：若彩排留下运行态，点「结束」→「结束并记录」或 `Esc` 逐层返回；确认语言为「中」、设置面板与 W2 已关闭、呼吸默认开。
2. 头显电量、手柄电量再确认；关闭头显上无关通知（系统免打扰），关闭演示 Mac 的通知与屏保。
3. 副手打开幻灯片 P1 与头显投屏信号；主讲戴机等候，不提前操作。

### 3.3 正式演示步骤卡（与 §1 节拍一一对应；主路径眼动+捏合，等价输入已源码核对）

| 步骤 | 时间预算 | 操作（主路径） | 预期画面/反馈 | 等价输入 |
| --- | --- | --- | --- | --- |
| S1 开场 | 0:00–0:12 | P1 封面 6 秒后切投屏；主讲视线扫 W1 | W1 双栏：顶栏「FocusSpace 专注舱 / 统计 / EN / 设置」；左 240 dp 计时环（READY 显 `25:00` 或编排前值）+配置；右木鱼卡；底部蓝色「开始专注」 | 应用图标由 PICO 启动器处理 |
| S2 问题段 | 0:12–0:26 | 副手切 P2 再切回；主讲让视线在 CTA/控件上停留触发 hover | 控件注视高亮；所有可点件 ≥60 dp、间距 ≥16 dp，无裁切重叠 | 手柄射线同样高亮 |
| S3 启动 | 0:46–0:54 | 注视底部「开始专注」待高亮，捏合 | 环变蓝从 `01:00` 倒数；「专注中」「第 1 / 4 轮」；CTA 变「暂停」+「结束」；配置显示「进行中锁定」 | `Space`/`Enter`（根 `onKeyEvent`，忽略长按重复；模态打开时不触发）；手柄扳机 |
| S4 敲木鱼 | 0:54–1:24 | 注视木鱼捏合 6–8 次，约 1 次/秒，第 5 次后停 0.5 秒；副手按 `K`×2；捏合音效开关关→敲 2→开 | 每次：合成音（默认清亮）、180 ms 回弹、金光环+粒子、短触觉；「今日 N 击」递增；2 秒窗口连击 `连击 x2…x5`，x5 金色；静音后反馈与计数照常 | `K` 连按；手柄射线对准木鱼扣扳机（木鱼与按钮共用 `clickable`）；`T` 循环三音色 |
| S5 声景 | 1:24–1:44 | 打开「雨」「林鸟」；拖雨音量到 ~60%；快速连点一次某轨开关 | 开关变蓝、音量条即时；800 ms 淡入；雨声/鸟鸣可闻并与木鱼叠加；连点不丢声道 | 滑块聚焦后 `←/→` ±0.05、`Shift+←/→` ±0.10；手柄拖拽 |
| S6 自然完成 | ~1:46 | 不操作，保持佩戴 | 完成面板（含本次时长）+完成轻铃+成功触觉；原子落账；自动开 1 分钟短休，倒计时 `01:00`；呼吸环出现并走方块 4-4-4-4，相位文字「吸气 · 2」等，切换轻铃 | 无需操作；后台大跳变也由引擎级联补算 |
| S7 呼吸与跳过 | 1:50–2:06 | 看 2–3 个相位；捏合「跳过休息」 | 呼吸环/相位正确；跳过记录落账（标记已跳过）；回 READY，轮次 +1 | 跳过按钮为普通 `clickable`/扳机；注意 `Esc` 在休息中走返回链而非跳过 |
| S8 W2 | 2:06–2:20 | 捏合顶栏「统计」；捏月历 `‹`/`›`；捏「关闭窗口」 | W2（id `focus_stats`，720×820 dp）独立出现：四数字、近 7 日图、42 格月历（今日高亮）、最近 20 条、徽章墙；与 W1 数据一致；翻月重算 42 格且不可翻到未来月之后；关闭后窗口消失、`statsOpen` 复位 | `S` 开（W2 内 `S`/`Esc` 关，切换语义）；W2 内 `Esc` 或手柄 `B` 经 `handleBack()` 关闭 |
| S9 双语 | 2:20–2:26 | 点顶栏或 Augment 胶囊「EN」，观察后点「中」 | 英文态 `Focusing / Round 1 / 4 / N taps today / Combo xN / Wooden fish sound / Pause / End` 等完整；栏序几何不变；即时不重建 | Tab 到语言按钮 Enter；手柄 |
| S10 设置 | 2:26–2:34 | 点齿轮打开 360 dp Subwindow；指出语言/大字号/降低透明度/减少动效/触觉提示音/木鱼音色缩放/呼吸模式/清空统计；`Esc` 关 | 面板完整；开关即时生效并写 SharedPreferences；`Esc` 逐层关闭 | `G` 开、`Esc` 关；`[`/`]` 全局木鱼缩放 ±0.05（0.8–1.4 钳制） |
| S11 开源段 | 2:34–2:52 | 副手切 P7→P8；可选切浏览器到 GitHub 仓库页（离线克隆则开本地 README） | 幻灯片数据卡；仓库页展示 LICENSE/README/`app/src/test` | 副手操作电脑 |
| S12 收尾 | 2:52–3:00 | 切回 W1；主讲面向评委说金句；进入问答 | 画面停 W1 双栏首屏 | — |

### 3.4 失败兜底总矩阵（按症状分级，先保演示不中断）

**通用原则**：任何异常先由主讲用一句话稳住节奏（「我们看到一个典型的现场输入波动，正好展示我们的三级等价路径」），副手在台下 10 秒内完成处置；**不要让主讲在台上反复摘戴头显或长时间沉默**。所有音频播放与触觉调用均 `runCatching`/try-catch 兜底，音频/触觉失败不影响计时、计数、连击与界面。

| # | 症状 | 0–10 秒处置（台上可见动作） | 降级路径 | 配套话术 |
| --- | --- | --- | --- | --- |
| F1 | 注视无高亮 / 捏合无响应 | 重新戴好、确认视线落在控件中心（热区 ≥60 dp）；眨眼/微调瞳距；让视线停留 1 秒 | 立即换**手柄射线+扳机**（所有控件是标准 Compose `clickable`，与眼手同一点击链）；手柄也不行则副手用**物理键盘**按 §3.6 键位完成全部主流程 | 「眼动受佩戴和环境光影响，我们的设计从第一天就准备了手柄和键盘等价通道。」 |
| F2 | 手柄断连 / 无射线 / 扳机无效 | 看手柄灯；按 Home 唤醒；副手检查蓝牙/电量 | 直接物理键盘；或请场务递备用手柄（赛前配对好） | 「手柄是备用通道之一，键盘路径在代码里调用同一个控制器。」 |
| F3 | 物理键盘无反应 | 确认蓝牙键盘已唤醒/已配对；换备用键盘或 OTG | 回到手柄；若两者皆无，主讲用眼手重试并缩小操作目标（只点底部 CTA 与木鱼大本体） | （不解释技术细节，继续演示） |
| F4 | 听不到声音（木鱼/铃声/声景） | 副手检查头显媒体音量（不是通话音量）；确认木鱼卡「木鱼音效」开、声景轨道开且音量非 0 | 静音状态下继续敲木鱼——光效/回弹/触觉/计数/连击全部可见，正好演示「音频失败不影响核心闭环」；问答时说明音频全兜底 | 「即使音频通道异常，敲击的视觉、触觉和计数完全一致——这是架构上的降级保证。」 |
| F5 | 大屏无投屏 / 投屏卡顿 / 信号丢失 | 副手切换投屏源（重连投屏、换线、切无线/有线）；把演示 Mac 信号切到幻灯片 PDF | 大屏先放 **P1/P4/P6 等离线幻灯片与详情图**轮播；主讲继续戴机操作头显（评委可通过头显透视/第二屏或事后看视频）；若有第二块屏立即切 | 「投屏信号有点波动，我们先看幻灯片里的真实渲染帧，真机操作不停。」 |
| F6 | W2 打不开 / 窗口飞出视野 / 找不到 | 按 `Esc` 或手柄 `B` 先关闭（固定 id 单例，关闭后复位）；再按 `S` 或点「统计」重开 | 若窗口被拖到视野外，用系统窗口管理把 W2 移回；仍不行则跳过 W2 现场操作，改用 P6 幻灯片（`real-stats-top/achievements` 真实帧）讲解 | 「统计窗是固定 id 单例，我们关掉重开；它和主窗共享状态，数据在幻灯片的真实渲染帧里也完整可见。」 |
| F7 | 弹层挡住快捷键（确认卡/完成面板/设置/清空确认） | 这是预期行为：根级 `Space/S/G` 在模态打开时自动停用，按键交给最上层弹层 | 用 `Enter` 点确认卡主按钮、`Esc` 走统一返回链逐层关闭 | （无需话术，自然操作） |
| F8 | 1 分钟块没按预期到点 / 启动失败 / 计时异常 | 看环是否在走；若 C5 启动未成功，副手按 `Space`；若时间编排被彩排改成了别的值，按实际剩余时间推进 | **预案 P3（提前结束闭环）**：捏「结束」→ 确认卡「结束并记录」（或 `Esc` 开确认、`Enter` 确认），同样落账并在 W2 出现记录；随后直接进 C9 | 「我们也可以用提前结束路径验证落账：超过 60 秒的专注同样计入统计。」 |
| F9 | 应用卡死 / 黑屏 / 无响应（头显正常） | 副手在演示 Mac 执行（维护者本人）：`adb devices` → `adb shell am force-stop io.github.boulea7.focusspace` → `adb shell am start -n io.github.boulea7.focusspace/.platform.LaunchActivity`；重启后设置与已落盘数据保留，编排仍是 1 分钟 | 重启后直接从 S3 开始（W1 READY，配置持久化）；若 60 秒内无法恢复，切 §3.5 L3 备份视频+幻灯片 | 「应用在现场重启，状态都在本地原子存储里；我们用彩排实录继续，恢复后可以现场补敲。」 |
| F10 | 头显整机没反应（黑屏/不亮/按键无响应） | 见 §3.5 专项流程 | 强制重启 → 备用机 → 备份视频三级 | 见 §3.5 话术 |
| F11 | 系统弹窗 / 系统更新提示 / 来电 / 低电量 / 过热 | 副手在头显内/用 adb 关闭弹窗；开启免打扰；接电源或换备用机 | 跳过受影响的单个节拍，按 §1.1 弹性规则压缩 | （自然带过） |
| F12 | 评委要求现场改数据/清空统计/换语言 | 语言可当场切（S9）；「清空全部统计」需确认卡，现场不要真清空（会删掉播种数据）；可改用「载入演示数据」展示播种确认卡 | 清空操作留到问答后或赛后；用 P6 图片说明 | 「清空有二次确认和 24 dp 破坏性间距，我们不在路演现场删除数据。」 |

### 3.5 「设备没反应」专项处置（任务点名场景）

按响应时间分三级，每级都有明确负责人和话术，**总目标：90 秒内让评委重新看到内容**。

**L0 · 30 秒自检（主讲+副手，不摘机或快速摘机）**

1. 按一下头显电源键，看屏幕是否点亮、是否有 PICO 开机/休眠画面；确认头带 proximity 传感器没有被遮挡（有些机型摘下即息屏，重新戴好即亮）。
2. 看演示 Mac 上投屏工具是否还连着、`adb devices` 是否列出设备（副手操作）。
3. 若头显亮着但 FocusSpace 无响应 → 走 F9（应用级重启，约 10–20 秒）。
4. 若头显停在系统启动器/加载界面 → 从应用列表重新点「专注舱」；或副手 `adb shell am start -n io.github.boulea7.focusspace/.platform.LaunchActivity`。

**L1 · 头显整机无响应（约 60–90 秒）**

1. 长按电源键 **10–15 秒**强制关机，再按电源键重启 PICO OS（现场重启通常 1–2 分钟；副手同时把大屏切到 P4/P6 幻灯片与 `store/detail-1..7.jpg` 图片轮播，主讲用口述继续讲技术架构与生态，不停场）。
2. 重启后若主力机恢复：重新启动 FocusSpace（编排配置持久化，仍是 1 分钟+呼吸默认），从 C5 或 C9 继续；时间不够就走压缩版（保留木鱼+W2 图片讲解）。
3. 若主力机重启后仍异常：**立即换备用 Space Pro**（T-40 已装好同 APK 与同编排），由场务/副手在 30 秒内递上备用机并戴好；备用机投屏切到同一信号。

**L2 · 双机均不可用或现场无法恢复（约 0 秒切换，不等待）**

启动 **L3 备份包**（赛前必须备好，见下）：

1. 大屏播放**赛前彩排录制的 3 分钟真机实录**（按 `docs/SPEC.md` §11.4 要求录制：前 15 秒固定「注视木鱼捏合→光效触觉计数→番茄开始→多轨声景→W2 联动」；MP4 1080p/1440p、≤500 MB），主讲按 §1 脚本同步口述，把视频当作「现场实录回放」讲解；明确告知评委这是彩排实录而非实时画面（诚实口径，不冒充直播）。
2. 若视频也无法播放：全屏轮播 `/Users/ln/Developer/Personal/focusspace-xr/store/detail-1.jpg` … `detail-7.jpg` 与 `store/screens/real-*.png`（20 张真实 Compose 渲染帧），主讲按 P1–P8 大纲讲；副手同时打开 GitHub 仓库页或本地克隆展示代码与测试。
3. 话术（L2 标准口径）：「现场设备遇到硬件级问题，我们不赌运气。这是我们赛前在同一台 Space Pro 上录制的完整实录，以及仓库里可复现的全部证据；设备恢复后，我们非常乐意在问答环节为各位现场补敲木鱼、打开统计窗。」

**L3 · 备份包清单（演示电脑本地 + U 盘双份）**

- `roadshow-backup/focusspace-live-3min.mp4`（彩排真机实录，**赛前务必录制**；仓库当前无视频，`vibelab.yaml` `videos: []`）
- `roadshow-backup/slides-focusspace-tech.pdf`（本套件 §2 的 8 页导出）
- `roadshow-backup/store/`（`poster-2560x1440.jpg`、`square-poster-1024.jpg`、`icon-1024.jpg`、`detail-1..7.jpg`）
- `roadshow-backup/screens/`（`real-*.png` 20 张）
- `roadshow-backup/repo/`（`git clone https://github.com/Boulea7/focusspace-xr` 离线副本或打包 tarball，含 README/LICENSE/docs）
- 本文件 `focusspace-xr-tech.md` 与仓内 `docs/ROADSHOW.md`、`docs/SOAK_CHECKLIST.md` 的 PDF/打印件。

### 3.6 已核对键位速查（源码事实，可打印给副手）

| 操作 | 眼动/手柄主路径 | 物理键盘 | 代码位置 |
| --- | --- | --- | --- |
| 开始/暂停/继续 | 底部主 CTA `clickable` → `primaryAction` | `Space` / `Enter`（忽略 `repeatCount != 0`；模态打开时根处理器停用） | `ui/FocusDesk.kt` 根 `onKeyEvent`、`state/FocusController.kt` |
| 敲木鱼 | 木鱼 `spatialHoverEffect()` + `clickable { controller.tapWoodfish() }` | `K`（可连按） | `ui/WoodfishPad.kt` |
| 切换木鱼音色 | 三音色分段 | `T`（清亮→低沉→引磬，切换试敲一声） | `WoodfishPad.kt` / `FocusController.nextTimbre` |
| 打开/关闭 W2 | 顶栏「统计」→ `openWindowContainer("focus_stats")` | `S`（W1 开 / W2 关，切换语义）；W2 内 `Esc` | `Main.kt`、`StatsWindow.kt` |
| 打开/关闭设置 | 顶栏齿轮 → `openSettings()` | `G` 开；`Esc` 关 | `SettingsSubwindow.kt` |
| 返回/关弹层/关 W2 | 手柄 `B`、系统返回 → `OnBackInvokedCallback` / `onBackPressed` | `Esc`（始终走 `FocusController.handleBack()` 七级链） | `platform/LaunchActivity.kt` |
| 木鱼缩放 | A−/A+、滑块、双指 `detectTransformGestures` | `[` / `]`（±0.05，钳制 0.8–1.4） | `WoodfishPad.kt`、`DeskKeyRouting.kt` |
| 滑块微调 | 射线/拖拽 | 方向键 ±0.05；`Shift+方向键` ±0.10 | `ui/FocusComponents.kt` `FocusSlider` |
| 结束确认 | 「结束」→ 确认卡「结束并记录」 | `Esc` 开确认；`Enter` 确认 | `FocusController.requestEndConfirm/confirmEndEarly` |

手柄 `B` 映射为系统返回是 PICO OS 标准行为；`LaunchActivity` 同时注册 Android 13+ `OnBackInvokedCallback` 与 API 32 `onBackPressed`，两条路径进入同一 `handleBack()`。物理键盘事件能否路由到独立 W2 窗口仍待 Space Pro 真机核验（README 已诚实标注），所以 W2 操作主路径用注视/手柄，键盘 `S/Esc` 作为 W1 侧兜底。

### 3.7 时间压缩预案（若开场延误或现场限时收紧）

| 可用时长 | 保留 | 可砍 |
| --- | --- | --- |
| 180 秒（标准） | 全部 C1–C11 | — |
| 150 秒 | C1 压到 4 秒；C3 只留 P2 一句；C9 设置段只开面板 3 秒；C10 只讲 MIT+173 测试+仓库 | C3b 细节、C9 双语来回（改为只展示 EN 一帧）、P8 生态枚举 |
| 120 秒 | C1+C2（10s）→ C4 架构一句（10s）→ C5 启动（8s）→ C6 木鱼（30s，含连击 x5 与静音）→ C8 完成+呼吸（20s，用 1 分钟编排）→ C9 W2（15s）→ C10 开源三句（12s）→ C11 金句（5s） | C7 声景现场操作（改为一句「五轨混音」+ P5 图）、C9 双语与设置现场切换（用幻灯片帧） |
| 90 秒（极端） | 木鱼名场面 35s + 启动/完成闭环 25s（或直接 S8b 提前结束）+ W2 15s + 开源金句 15s | 所有幻灯片切屏，全程头显投屏 |

> 若 1 分钟编排块在压缩版中来不及自然到点，统一走 S8b：「结束」→「结束并记录」，≥60 秒即落账并在 W2 出现记录，闭环不缺。

---

## 4. 评委 10 个刁钻问题与回答

> 回答口径：先给结论（10–20 秒），再给证据（仓库路径/测试/现场动作），最后主动交代边界。所有数字与 §0、§2、§3 一致；不夸大真机验证状态，不使用任何第三方 IP 名称。

### Q1（真机与证据）你们商店里的截图自己都标注是 JVM 渲染帧、不是头显截图——这台机器上的表现和图一致吗？如果现场演示崩溃怎么办？

**答**：我们刻意区分两类证据，不混为一谈。`store/screens/real-*.png` 是应用自身 Compose UI 在 JVM 上经 Roborazzi 1.49 + Robolectric 4.18.1 NATIVE Skia 的真实渲染帧，走的是生产代码里同一个 `FocusDeskContent`/`StatsWindowContent`，喂的是真实 `FocusController` 意图与确定性时钟；它证明界面代码、几何、文案和状态正确，但不证明 Space Pro 上的帧率与输入链。真机侧我们有书面协议：`docs/SOAK_CHECKLIST.md` 规定 30 分钟、每 5 分钟业务动作加 `dumpsys meminfo/gfxinfo/thermalservice` 采样、0 崩溃 0 ANR、内存不单调爬升等通过判据，以及风险→代码位置表；仓库里还有固定种子 45 模拟分钟的 `SoakSimulationTest` 覆盖状态机与资源上限。今天各位看到的就是 Space Pro 真机实时操作；赛前我们会按协议完成真机彩排与 soak 并回填报告。万一现场异常，我们有三级兜底：应用级 `adb` 重启（数据原子落盘不丢）、备用机、以及赛前录制的真机实录加全部仓库证据——我们不会把 JVM 结果冒充真机结论。

### Q2（PICO 独有性/壁垒）番茄钟、白噪音、木鱼在手机上都有。去掉 PICO Spatial SDK，你们这个产品还剩什么？Space Pro 的独有能力到底用了哪几个？

**答**：去掉平台层，剩下的是纯 Kotlin 领域内核——`PomodoroEngine`、`FishStats`、`FocusStats`、`BreathTimeline` 都是注入时钟、无 Android 依赖、被 173 个测试锁定的纯逻辑；但产品体验不成立，因为这个作品的核心正是平台能力的组合。我们实际用到的 Space Pro / PICO OS 6 独有能力有六块：① Spatial Compose 的 `MainPlanarWindow` 主窗口（Manifest 声明 defaultsize 1120×720 dp、Planar 形态、materialbackground）；② 独立 `WindowContainer`（W2 `focus_stats`，720×820 dp、固定 id 单例、系统缩放）；③ `Subwindow` 设置面板（360 dp、跟随视点）；④ `window.Augment` 底部状态胶囊；⑤ PICO 设计控件内置的系统眼动 hover + 裸手捏合输入链（我们不申请眼动/手部权限、不读关节数据，直接复用标准 `spatialHoverEffect`/`clickable`）；⑥ PICO Spatial 触觉 API 的短脉冲（约 18 ms，不走 Android Vibrator，因此不需要 `VIBRATE` 权限）。加上 PICO OS 6 / Android 16、SM8850P、90 Hz 与 16 KB 页对齐的 arm64 原生包。壁垒不是某一个 API，而是「平台四表面架构 × 可测试领域内核 × 三通道等价输入 × 可验证工程门」的完整组合。

### Q3（眼动交互的真实性）你们到底有没有用眼动追踪？为什么 `vibelab.yaml` 的 features 只勾了 `controller_support`？眼动捏合在现场不灵算不算演示事故？

**答**：需要区分「系统眼动输入」和「眼动追踪数据能力」。我们的注视高亮与捏合是 PICO Spatial 标准控件经系统空间输入链提供的：用户用眼睛注视控件，系统给出 hover 与指示，裸手捏合触发标准 `onClick`；应用本身不声明 `EYE_TRACKING`/`HAND_TRACKING`/`SPATIAL_DATA` 任何运行时权限，不读取眼动坐标或手部关节。因此提交时特性标签保守只声明「支持手柄」，是否加勾视线/手势以提交当天真机输入矩阵结果为准——这是诚实的申报口径。眼动捏合成功率确实受佩戴、瞳距、环境光影响，所以我们把交互设计成三通道等价：任何主流程都能用手柄射线扳机或物理键盘 `Space/K/S/G/Esc` 完成，且三条路径调用同一个 `FocusController` 意图，结果完全一致。路演 runbook 里 F1–F3 就是为此写的降级矩阵；对评委来说，「眼手不灵时 10 秒内切到键盘且功能不缺」本身就是交互完成度的证明。

### Q4（多窗口架构）四个表面是四个 Activity 吗？W1 和 W2 怎么同步？W2 反复开关几十次会不会泄漏窗口或 Activity？

**答**：整个应用只有一个 `LaunchActivity`，`launchMode=singleTask`、`configChanges` 覆盖全部配置不重建；W1 是 Manifest 声明的 `MainPlanarWindow`，W2 是 Spatial SDK 的 `WindowContainer`（窗口容器，不是新 Activity），设置是 `Subwindow`，胶囊是 `Augment`。状态上，`FocusApplication` 创建进程级单例 `FocusController`，持有唯一的 `StateFlow<FocusState>` 和 200 ms 主线程节拍；四个表面都只读 collect 同一状态、只发 intent，代码里不存在第二个持有计时/计数的 Composable 或单例（这是 SPEC §11.2 的验收项，也有 `FocusDeskChromeGateTest` 等门禁）。W2 用固定 id `focus_stats` 单例打开/关闭，禁止在点击回调里 `new` 容器。验收协议明确「W2 反复开关 30 次后 `dumpsys window`/`dumpsys activity activities` 中窗口与 Activity 数恒定、无重复容器」，并由 `SoundscapeMixerLifecycleTest` 等覆盖资源释放；真机 30 分钟 soak 每 5 分钟采样窗口数与音频 fd。

### Q5（计时与数据可信）三分钟演示里计时准吗？如果演示中系统杀掉应用，统计还可信吗？你们怎么防统计注水？

**答**：计时用时间戳 + 截止时间模型：运行中按 `deadlineEpochMs - now` 倒数，200 ms tick 只驱动绘制；暂停冻结剩余毫秒，恢复时按当前时间重建截止时间；一次大的后台 tick 会由 `PomodoroEngine` 级联补算「专注到点→自动开休息」，不会吃掉休息时间。这些边界由 `PomodoroEngineTest`（假时钟、16 用例）锁定。持久化上，统计写 `filesDir/focusspace/focus-log.json`：先写 tmp 并 `fd.sync()`，旧文件复制为 `.bak`，再原子 rename；主备皆坏就把坏文件改名隔离、空库启动并提示，不崩溃；木鱼计数 300 ms 合并写、`Application.onStop` 强制刷盘；`am force-stop` 后已完成会话与计数保留。诚实的边界是：**进行中的计时块状态只在进程内存，进程被系统杀死后该块回到 READY、不补算**，但已完成/提前结束的会话和木鱼计数都已落盘。防注水口径：自然完成才计番茄数；提前结束 `actualSeconds ≥ 60` 才计专注分钟与打卡日，不足 60 秒留记录但不点亮；专注中不提供「跳过专注并计完成」入口。用户手动改系统时间会影响 epoch 判断，这是所有时间戳计时的共同前提。

### Q6（开源与拼装）MIT 开源、还复用了另一个项目的呼吸内核和 CC0 素材——这是不是拼装？你们自己的技术贡献是什么？生态是不是重复造轮子？

**答**：复用是有意的工程决策，而且我们把边界做得很干净。呼吸内核是从我们自己的姊妹项目云息**快照复制（vendoring）**四个纯 Kotlin 文件，包名迁移、逻辑不改，文件头有 `FOCUSSPACE-VENDOR` 来源 commit 标注，`THIRD_PARTY_NOTICES.md` 附 MIT 全文，随仓的 `BreathTimelineTest/BreathPatternsTest` 跑绿、毫秒常量逐值一致；我们没有把它做成构建依赖，也没有复制云息的会话、日历、设置与 UI。CC0 音频是公共领域素材，我们逐条登记原始 URL、作者、许可与 SHA-256；木鱼三音色、白噪棕噪、木鱼造型、图标、海报则是本仓固定种子脚本原创生成并有字节复现测试。FocusSpace 自己的贡献是：为 Space Pro 重设的四表面信息架构与单一 StateFlow 控制器、番茄轮次状态机与统计口径、五轨混音的淡变代际保护与音频焦点处理、木鱼五反馈交互与连击/触觉编排、原子持久化与损坏恢复、中英 parity 与无障碍令牌体系，以及 173 个测试和空间 lint/物料校验门禁。生态层面，16 个公开 XR 仓共享的是起手模板、校验器、soak 仿真模式、渲染帧管线和 CC0 台账这些**基础设施**，每个作品的领域逻辑与交互都是独立的；这正是开源生态的复利，而不是重复造轮子——评委可以在 GitHub 上逐行验证。

### Q7（版权与 AI）木鱼的声音和形象有没有抄现成 App 或商业素材？开发用了 AI，作品的知识产权和参赛合规怎么算？

**答**：没有使用任何现成电子木鱼 App 的素材、品牌或特定法器外观，也没有使用任何第三方影视/游戏/文学 IP 的名称或形象——仓库有 IP 门禁扫描与泄漏审计脚本，路演材料同样过这一口径。木鱼造型是 Compose Canvas 原创绘制，品牌源图由 `make_woodfish_source.py` 用 Pillow 按应用内同一造型语言 4× 超采样生成；三种木鱼音色与两条噪声是 `gen_woodfish.py`/`gen_audio.py` 用正弦下滑、指数衰减、固定种子噪声离线合成的 WAV，`AudioGeneratorReproTest` 会重新生成并与入库产物逐字节比对；雨/林鸟/风与两条提示音是 CC0-1.0，作者与来源在 `ASSET_CREDITS.md` 逐条登记；中文字体是 SIL OFL 的 Noto Sans SC；PICO 内置图标随 SDK EULA 提供、不在仓内再分发；依赖许可扫描无 GPL/LGPL/AGPL。AI 的角色是开发工具：`vibelab.yaml` 已如实填写 AI IDE 为 Claude Code、模型为 haiku 与 opus 混合（大扇出实现以 haiku 为主力，关键步骤与终审由 opus 完成）；所有产品决策、代码审查、测试与提交由团队负责，作品以团队个人身份和 MIT 许可公开，参赛表单与提交由申报人本人完成。

### Q8（性能与热）90 Hz 下 Canvas 粒子、5 路 MediaPlayer、SoundPool 同时跑，帧率、内存、发热扛得住吗？APK 多大？

**答**：我们在 SPEC §11.4 定了明确预算并写了真机采样协议：设备基线 Space Pro（SM8850P，90 Hz，Shared Space 可用内存约 4.25 GB），交互稳态 App 帧 ≥80 fps，木鱼连敲与拖拽段 `gfxinfo` 90 百分位帧 ≤11.1 ms、Janky frames <5%，Canvas 每帧 App 侧绘制 ≤6 ms，主线程零文件 IO、零音频解码；运行 PSS 稳态 ≤350 MB（红线 500 MB），soak 末 10 分钟均值相对第 5–10 分钟增长 <20% 且无单调泄漏；`thermalservice` 无 THROTTLING/SEVERE/CRITICAL；冷启动 ≤3 秒；APK ≤40 MB。当前产物实测 debug APK 约 34.5 MB、release unsigned 约 27.3 MB，音频资产合计约 2.3 MiB（5 条 OGG 约 1.27 MiB + 合成 WAV 约 1 MiB），只有 arm64-v8a 且原生库 16 KB 页对齐。架构上的性能措施：200 ms 节拍只驱动绘制、环与数字是引擎时间纯函数；木鱼粒子 `bursts` 上限 14、动画按 `fishTapSeq` 一次性 keyed 重启不排队；SoundPool `maxStreams=16` 保证连敲不丢拍不耗尽流；5 个 MediaPlayer 复用并在开关/`DisposableEffect`/`onStop` 释放；统计聚合有 `StatsSnapshotCache` 跨 tick 备忘。JVM 45 分钟 soak 仿真验证的是逻辑层不泄漏（计数不溢出、上限恒定、往返相等）；真机帧率/内存/热数据我们会按协议在路演前采样回填，今天现场可以请评委看投屏的流畅度，问答后也可以用 `dumpsys gfxinfo` 现场采样。

### Q9（隐私与权限）「零权限、完全离线」是真的吗？触觉和音频不需要权限？评委怎么现场验证？

**答**：是真的，而且有三重证据。第一，`AndroidManifest.xml` 不声明任何 `<uses-permission>`，合并清单里只有 AndroidX 自动生成的签名级 `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`；`ManifestGateTest` 在测试中锁定这一点。第二，源码不包含任何网络库（无 HttpURLConnection/OkHttp/Retrofit/Firebase/分析 SDK），CI grep 门禁扫描 main 源码；应用在技术上无法发起网络连接，`vibelab.yaml` 与 PRIVACY 口径一致。第三，数据边界：设置只存 `SharedPreferences("focusspace_settings")`；统计只存应用私有目录 `filesDir/focusspace/focus-log.json`；`allowBackup=false`，不进系统云备份，卸载即清除，应用内可经确认卡「清空全部统计」；无账号、无埋点、无广告。触觉走 PICO Spatial Haptic API 而非 Android Vibrator，所以不需要 `VIBRATE` 权限；所有音频随 APK assets 分发，播放不需要麦克风或存储权限。现场验证方式：赛前可开飞行模式走完整流程（配置→计时→声景→木鱼→统计→设置）；评委也可以在问答后用 `adb shell dumpsys package io.github.boulea7.focusspace` 查看权限列表，或直接在 GitHub 仓库看 Manifest 与 `PRIVACY.md`。

### Q10（产品价值与赛后）这是个三分钟很热闹的工具，但用户为什么要戴着头显做 25 分钟专注？和手机免费番茄 App 比，长期价值是什么？赛后计划是什么？

**答**：我们不主张用头显替代手机上的所有番茄场景；FocusSpace 的定位是 PICO Space Pro 的 **Shared Space 生产力面板**——Planar 窗口与真实房间并存、秒开、不占手，用户可以在书桌前让 W1 停在正前方 1.5–2 米，用注视捏合或键盘控制，25 分钟里雨声音景与计时环常驻，想减压时敲几下木鱼，休息时跟着呼吸环调整。相比手机 App，它的差异是：空间多窗让统计与主台同屏联动而不切换应用；木鱼把「专注间隙的减压」做成有完整感官反馈的空间交互；60 dp 热区、大字号、高对比、减动效和全键盘映射服务长时间佩戴与无障碍；零权限离线对隐私敏感用户和飞行/弱网环境是硬价值；12 枚徽章、连续天数与月历打卡提供回访动机，且数据完全归用户本地。商业化上 v0.1 参赛版不做内购、订阅、广告与账号；赛后优先级明确：在 Space Pro 完成 30 分钟真机 soak 与 <3 分钟实录、用真机 2560×1440 帧替换商店 JVM 帧、按真机采样调帧预算与热表现；v1.1 评估 SAF 自定义音轨导入与云息深链；同时把这套「空间专注 + 开源生态」的模式在 16 个作品的矩阵里继续迭代，并欢迎社区通过 GitHub Issues/PR 参与。对评委而言，今天看到的不是一个概念片，而是一个代码公开、测试可跑、物料可复现、兜底完备的候选作品。

---

## 5. 彩排与当天验收清单

### 5.1 路演前 48 小时

- [ ] 在 Space Pro 上按 `docs/SOAK_CHECKLIST.md` 完成至少一轮完整真机彩排（含 §1 全脚本计时两遍：一遍眼手主路径、一遍键盘降级路径），记录实际每节拍耗时，校准 §1.1 时间码。
- [ ] 录制 <3 分钟真机备份视频（前 15 秒固定镜头按 SPEC §11.4），存入演示电脑与 U 盘 `roadshow-backup/`。
- [ ] 用真机 2560×1440 截图替换/补充 `store/detail-1.jpg` 等物料（`tools/make_poster.py --screenshot <capture> --detail-set`），重跑 `python3 -I tools/vibelab_check.py .` 无 FAIL。
- [ ] 跑一次干净测试确认数字：`cd /Users/ln/Developer/Personal/focusspace-xr && JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 ANDROID_HOME=$HOME/Library/Android/sdk ./gradlew --offline testDebugUnitTest`，以最新 XML 汇总同步本套件与 README 的用例数口径。
- [ ] 8 页幻灯片按 §2 大纲制作并导出 PDF；在演示 Mac 上全屏试播；图片路径全部离线可开。
- [ ] 与副手对一遍信号切换口令（「切 P1」「切真机」「切 P7」）与举牌时机。

### 5.2 当天开场前 5 分钟

- [ ] 主力机/备用机电量 ≥80%、APK 为候选提交构建、编排为 1 分钟+呼吸默认、语言中文、W1 READY 首屏。
- [ ] 手柄电量、键盘配对与 `Space/K/S/G/Esc` 实测；媒体音量可闻；木鱼音效开。
- [ ] 大屏投屏与幻灯片信号实测；备份包（视频/PDF/图片/仓库克隆/U 盘）就位。
- [ ] 演示 Mac 通知/屏保关闭；`adb devices` 可见主力机；副手知道 F1–F12 处置与 L0–L3 流程。
- [ ] 主讲熟悉 §1.3 提词卡与 §4 十个回答的结论句；牢记三条诚实红线：商店帧是 JVM 渲染帧、真机 soak 数据以赛前回填为准、未做 TalkBack 真机认证。

### 5.3 问答环节可用的现场证据动作

- [ ] 请评委看 GitHub 仓库：`https://github.com/Boulea7/focusspace-xr`（或本地克隆），打开 `README.md`、`docs/ROADSHOW.md`、`docs/SOAK_CHECKLIST.md`、`app/src/test/`。
- [ ] 若现场有 Mac 与 JDK/Android SDK，可跑 `./gradlew --offline testDebugUnitTest`（耗时数分钟，适合问答后或候场）。
- [ ] 若评委质疑权限：`adb shell dumpsys package io.github.boulea7.focusspace | grep -i permission`。
- [ ] 若评委想看素材复现：`python3 -I tools/gen_woodfish.py` 重新生成木鱼 WAV，或展示 `ASSET_CREDITS.md` 的 SHA-256 台账。
- [ ] 若评委想体验：引导评委戴机，从 W1 注视 CTA 开始；提供手柄与键盘兜底；控制在 2 分钟内，优先让评委敲木鱼。

---

## 附录 A · 关键事实速查（全部可在仓库复核）

| 项 | 值 | 来源 |
| --- | --- | --- |
| 作品名 | FocusSpace 专注舱（`app.name`） | `vibelab.yaml` |
| 包名 / 启动组件 | `io.github.boulea7.focusspace` / `.platform.LaunchActivity` | `app/src/main/AndroidManifest.xml` |
| 目标平台 | PICO Space Pro（B3110）/ PICO OS 6 / Android 16 / SM8850P / 90 Hz | `docs/SPEC.md` 抬头 |
| SDK | PICO Spatial BOM 6.3.4（Spatial Compose）；`pico.spatial.use_experimental_api=1` | `vibelab.yaml`、Manifest |
| 工具链 | Kotlin 2.1.20 / AGP 8.13.2 / Gradle 8.13；compile·target 35 / min 32；arm64-v8a；16 KB 对齐 | `README.md`、`app/build.gradle.kts` |
| 窗口 | W1 `MainPlanarWindow` 1120×720 dp（min 880×600）；W2 `focus_stats` 720×820 dp（min 640×720）；Subwindow 360 dp；Augment 胶囊 | `AndroidManifest.xml`、`Main.kt`、`SPEC.md` §6 |
| 状态 | 单进程 `FocusController` 单一 `StateFlow`，200 ms tick | `state/FocusController.kt` |
| 测试 | 31 类 / 173 用例 / 0 失败（2026-12-05 XML 实测）；含 `SoakSimulationTest` 种子 20261204、45 模拟分钟 | `app/build/test-results/testDebugUnitTest/` |
| 权限 | Manifest 零 `<uses-permission>`；`ManifestGateTest` 锁定；无网络库 | `AndroidManifest.xml`、`ManifestGateTest.kt` |
| 存储 | `SharedPreferences("focusspace_settings")`；`filesDir/focusspace/focus-log.json` 原子写+.bak+损坏隔离；`allowBackup=false` | `core/FocusLogStore.kt`、`data/FocusSettingsStore.kt` |
| 音频 | 5 CC0 OGG（约 1.27 MiB）+ 5 固定种子合成 WAV；SoundPool `maxStreams=16`；5 MediaPlayer 800 ms 淡变 | `ASSET_CREDITS.md`、`audio/` |
| 视觉令牌 | `Accent #2E5BFF`；暖奶白玻璃 `#DBFCFAF5`；木鱼 `#D9A066/#C98A4B/#8F5E33`；光环 `#E8A94E/#FFC46B`；`HitMin=60.dp`、`GapMin=16.dp` | `tokens/FocusTokens.kt` |
| 许可 | 产品代码与原创素材 MIT（Copyright (c) 2026 Boulea7）；音频 CC0/自合成；字体 OFL；PICO SDK 专有 EULA 不二次分发 | `LICENSE`、`THIRD_PARTY_NOTICES.md` |
| 仓库 | https://github.com/Boulea7/focusspace-xr （公开；核对 HEAD `20d40068d983`） | `PUBLISHED_REPOS.md`、`git rev-parse HEAD` |
| 赛事节点 | PICO Space Program 中国区提交截止 2026-12-19 09:00（UTC+8）；决赛路演按赛程通知 | `docs/SPEC.md` 抬头、`docs/submission/focusspace-xr.md` |

## 附录 B · 幻灯片配图路径总表（均已存在）

| 幻灯片 | 首选图（绝对路径） | 仓相对路径 | 尺寸/规格 |
| --- | --- | --- | --- |
| P1 | `/Users/ln/Developer/Personal/focusspace-xr/store/poster-2560x1440.jpg` | `store/poster-2560x1440.jpg` | 2560×1440 JPG |
| P1 角标 | `/Users/ln/Developer/Personal/focusspace-xr/store/icon-1024.jpg` | `store/icon-1024.jpg` | 1024×1024 JPG |
| P2 | `/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-desk-narrow-zh.png` | `store/screens/real-desk-narrow-zh.png` | 1760×1200 PNG |
| P3 | `/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-desk-overview-zh.png` | `store/screens/real-desk-overview-zh.png` | 2240×1440 PNG |
| P3 小卡 | `/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-stats-top-zh.png` | `store/screens/real-stats-top-zh.png` | 1440×1640 PNG |
| P4 | `/Users/ln/Developer/Personal/focusspace-xr/store/detail-1.jpg` | `store/detail-1.jpg` | 2560×1440 JPG |
| P4 源帧 | `/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-desk-fish-strike-zh.png` | `store/screens/real-desk-fish-strike-zh.png` | 2240×1440 PNG |
| P4 控件 | `/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-desk-fish-controls-zh.png` | `store/screens/real-desk-fish-controls-zh.png` | 2240×1440 PNG |
| P5 | `/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-desk-running-zh.png` | `store/screens/real-desk-running-zh.png` | 2240×1440 PNG |
| P5 | `/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-soundscape-mix-zh.png` | `store/screens/real-soundscape-mix-zh.png` | 2192×1320 PNG |
| P5 | `/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-break-breath-zh.png` | `store/screens/real-break-breath-zh.png` | 2240×1440 PNG |
| P6 | `/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-stats-top-zh.png` | `store/screens/real-stats-top-zh.png` | 1440×1640 PNG |
| P6 | `/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-stats-achievements-zh.png` | `store/screens/real-stats-achievements-zh.png` | 1440×1640 PNG |
| P6 | `/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-stats-week-zh.png` | `store/screens/real-stats-week-zh.png` | 1440×1640 PNG |
| P6 空态 | `/Users/ln/Developer/Personal/focusspace-xr/store/screens/real-stats-empty-zh.png` | `store/screens/real-stats-empty-zh.png` | 1440×1640 PNG |
| P8 | `/Users/ln/Developer/Personal/focusspace-xr/store/square-poster-1024.jpg` | `store/square-poster-1024.jpg` | 1024×1024 JPG |
| 兜底轮播 | `/Users/ln/Developer/Personal/focusspace-xr/store/detail-1.jpg` … `detail-7.jpg` | `store/detail-1..7.jpg` | 均 2560×1440 JPG |

> 所有 `real-*.png` 均为 JVM Compose 真实渲染帧（非真机截图），幻灯片与口述中统一称「应用真实界面渲染帧」；真机帧产出后按 `store/README.md` 流程替换。

## 附录 C · 口径红线（主讲与副手必读）

1. 不把 JVM 渲染帧/详情图称为「头显截图」；统一说「应用自身 Compose UI 的真实渲染帧」。
2. 不声称已完成 30 分钟真机 soak 或给出虚构崩溃率；真机数据以赛前按 `docs/SOAK_CHECKLIST.md` 回填的报告为准。
3. 不承诺 TalkBack/屏幕阅读器真机认证、眼动/手部追踪权限能力、其他品牌头显或手机适配、Full Space/3D 木鱼、账号云同步、内购等 SPEC §10 明确不做的范围。
4. 不使用任何第三方影视、游戏、文学 IP 名称或受保护品牌；对标只描述功能形态与公开差评现象，不点名贬低竞品。
5. 不展示内网地址、设备序列号、个人姓名/联系方式、凭据；仓库公开材料已过泄漏审计，现场 `adb` 输出注意脱敏。
6. 提交、push、Vibe Lab/赛事表单、App ID 回填与 Commit 锁定由申报人本人完成；本套件只负责路演内容与现场执行准备。
7. 现场异常不慌、不沉默、不反复重启主讲设备；按 §3.4/§3.5 分级处置，降级路径本身就是交互与完成度的加分项。
