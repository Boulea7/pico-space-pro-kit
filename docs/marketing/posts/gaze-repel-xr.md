# 眼神退退退 Gaze Repel · 社媒与短视频内容包

> 交付内容：B 站动态、小红书笔记、X 英文帖、30 秒短视频分镜表、封面文案、挑战码同种子约战传播玩法与帖模板。
> 事实口径：只写源仓库当前代码与物料中真实存在的功能；每段文案后附「事实依据」。来源缩写：
> - [README] `/Users/ln/Developer/Personal/gaze-repel-xr/README.md`
> - [ROADSHOW] `/Users/ln/Developer/Personal/gaze-repel-xr/docs/ROADSHOW.md`
> - [STORE] `/Users/ln/Developer/Personal/gaze-repel-xr/store/README.md`
> - 公开仓库 `https://github.com/Boulea7/gaze-repel-xr`：2026-12-04 经 `gh repo view` 与 raw README 核验为 PUBLIC，内容与本地 [README] 一致。
>
> 占位符：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 由发布者填写；帖内 `{{分数}}`、`{{挑战码}}` 等为每次发帖替换的变量。
> 样例码 `GR-JBGW-WXKQ`、`GR-KXPW-XGX8`、`GR-7K2P-9XQM` 来自商店截图测试的样例渲染状态（[STORE] 截图表），不是真机真实对局码，发帖前必须换成游戏内结算卡生成的真实码。
> 诚实边界：眼动/裸手真机链路、独立 Hall 窗口、MediaStore 存图、30 分钟稳定性的头显验收在源仓库仍标注待回填（[README] 提交状态节；[ROADSHOW] Q1/Q8）；现有商店图是 JVM 真实 Compose 渲染而非头显实拍（[README] 截图与视觉物料节）。对外不得宣称「眼动已在真机全面验证」或「有在线排行榜/联机」。

---

## 0. 事实弹药库（文案只能引用这些）

| # | 真实事实 | 依据 |
| --- | --- | --- |
| 1 | 一局 60–90 秒；三档难度：轻松 60s（每波 3–4 只）、标准 75s（4–5 只）、挑战 90s（5–7 只，含快速小只） | [README] 玩法与输入节 |
| 2 | 五只原创「烦恼团子」：加班、未读消息、催更、闹钟、周一例会；形象为原创矢量，不使用任何现有 IP 或 emoji 角色 | [README] 首段、素材与许可节 |
| 3 | 核心循环三步：注视团子约 0.6 秒填满蓄力环（120ms 锁定防抖 + 600ms 满蓄 + 180ms 衰减）→ 捏合 / 手柄扳机 / 键盘空格释放，把团子弹飞 | [README] 首段、玩法与输入节；[ROADSHOW] 分镜 0:20–0:50 |
| 4 | 连击有 3 秒窗口；第 5 连击弹出横幅「手感来了 +100」与风铃音；另有 10 连击里程碑；满蓄完美有加分 | [ROADSHOW] 分镜 0:50–1:30、操作表步骤 6 |
| 5 | 大招：能量满后点底部「退！退！退！」按钮（或键盘 E/F），全屏冲击波清场，每只团子仍有粒子 | [ROADSHOW] 操作表步骤 8；[README] 玩法与输入节 |
| 6 | 漏接惩罚：团子抵达近线后消失，精神值按难度 -10/-15/-20（标准 -15），连击中断并播低音 | [ROADSHOW] 评分映射表、操作表步骤 9 |
| 7 | 结算卡含：时间到/精神耗尽徽章、新纪录徽章、称号（样例「精神状态良好」）、分数、3×2 数据（击退数/最高连击/满蓄完美/漏接数/用时/大招次数）、新成就 | [ROADSHOW] 操作表步骤 11；[STORE] real-settlement-zh 行 |
| 8 | 真实渲染样例战绩：标准 75s、2860 分、14 击退、最高连击 10、10 完美、2 漏接、0 大招 | [STORE] `real-settlement-zh.png` 行 |
| 9 | 可渲染 1080×1350 分享图，经 MediaStore 保存到系统相册 `Pictures/GazeRepel`，不联网；图上印挑战码 | [README] 首段、本地数据与隐私节；[ROADSHOW] 步骤 12 |
| 10 | 挑战码格式 `GR-XXXX-XXXX`：编码难度 + 确定性波次种子 + 6bit 校验；字母表去除易混 I/O/0/1；解析容错大小写、空格、连字符与 GR 前缀；无效码提示重试；输码后复现逐只相同波次；纯 Kotlin、无网络 | [README] 挑战码约战条；[ROADSHOW] 分镜 2:00–2:30、步骤 2.5 |
| 11 | 每日挑战：种子由本地日历日期经纯函数派生（FNV-1a + SplitMix），固定标准难度；同一天任何设备得到同一波；每日期最高分存本机 `profile.json` | [README] 每日挑战条；[ROADSHOW] Q2 |
| 12 | 独立第二窗口「排行榜与成就墙」960×720dp：三档难度 Top10、12 个成就 3×4 网格一屏全见（含解锁日期）、累计统计 | [README] 首段；[STORE] real-hall-* 行 |
| 13 | 空间形态：主窗口 1120×680dp 平面面板、设置为右侧 Subwindow、底部状态为 Spatial Augment、PICO R1001 三层 3D 图标 + SDF 深度掩码 | [ROADSHOW] 分镜 1:30–2:00、评分映射表 |
| 14 | 9 个音效全部 CC0-1.0 并逐条登记；击退/漏接音按团子水平位置做等功率立体声像（中心 0.707/0.707）；游戏无背景音乐，只有短音效 | [README] 立体声像条、素材与许可节；[ROADSHOW] Q8；`ASSET_CREDITS.md` |
| 15 | 无障碍与双语：默认简体中文可切 English 并持久化；标准/大/特大三档字号；降低透明度、减弱动态、音效/音量/触觉开关；可点区域 ≥60dp；不用 emoji 作图标 | [README] 无障碍条 |
| 16 | 隐私：Manifest 无任何 `uses-permission`（无 INTERNET）；无统计/广告/账号/崩溃上报 SDK；榜单与成就仅写应用私有 `filesDir/gazerepel/leaderboard.json`、`profile.json`（原子写、坏档隔离）；隐私政策见仓库 `PRIVACY.md` | [README] 本地数据与隐私节；[ROADSHOW] Q3 |
| 17 | 代码 MIT 开源；132 个 JVM 单元测试 0 失败（公开 GitHub main 与 [ROADSHOW] 2:30–2:50/Q7 口径；2026-12-04 核对发现本机源仓库未推送提交 `18543ed` 已增至 138 个，本地 `app/build/test-results` 实测 138/0，发布前按第 7 节核对项统一）；`vibelab_check.py` 自检 0 FAIL（核对时实跑汇总 PASS 24 · WARN 0 · FAIL 0）；商店界面图是 Robolectric+Roborazzi 在 JVM 渲染的真实 Compose | [README] 构建测试节、提交状态节；[ROADSHOW] 分镜 2:30–2:50 |
| 18 | 现成物料：`store/icon-1024.jpg`、`store/poster-2560x1440.jpg`、`store/detail-1..5.jpg`、`store/square-poster-1024.jpg`、`store/screens/real-*.png`（含中英玩法、结算、Hall、分享卡、输码弹窗、教练、每日挑战） | [STORE] 规格表与截图表 |

---

## 1. B 站动态（3 条，按发布顺序选用）

### 1.1 首发亮相动态（配 9 图，建议首发日）

**正文（可直接复制）：**

> 把加班、未读消息、催更、闹钟、周一例会，全部「退退退」！
>
> 我们做了一款 PICO Space Pro 上的眼手解压小游戏《眼神退退退 Gaze Repel》，一局 60–90 秒：
> 👀 盯住飘来的烦恼团子，蓄力环约 0.6 秒填满
> 🤏 捏合一下（手柄扳机 / 键盘空格也行），团子带着粒子和 boing 声弹飞
> 🔥 连续击退叠连击，第 5 连击触发「手感来了 +100」；能量满了放大招全屏清场
> 🎧 击退音效还会跟着团子在画面里的左右位置走立体声，左边的团子声音在左
>
> 最想安利的是约战玩法：每局结算卡和 1080×1350 分享图上都有一个 `GR-XXXX-XXXX` 挑战码，码里编码了难度和这一局的确定性波次种子。朋友在主菜单「挑战码约战」输入同一个码，就能开出和你逐只相同的一波团子——不用服务器、不用账号、不用联网，码发聊天里就能约。主菜单还有「每日挑战」，种子由当天日期生成，同一天所有人打到的是同一波。
>
> 排行榜与成就墙是头显里独立的第二个窗口：三档难度 Top10 + 12 个成就一屏全见。
> 代码 MIT 开源，纯离线、不申请联网权限，团子全部原创绘制，9 个音效全部 CC0。
>
> 🎮 平台：PICO Space Pro（Vibe Lab / PICO Space Program）
> 🔗 开源仓库：https://github.com/Boulea7/gaze-repel-xr
>
> #眼神退退退# #PICO# #XR游戏# #解压游戏# #独立游戏# #眼动交互# #挑战码约战#

**配图顺序（9 张，均为仓库现成物料，路径在源仓库 `store/`）：**
1. `store/poster-2560x1440.jpg`（宽海报，左标题右真实玩法）
2. `store/detail-2.jpg`（核心玩法：蓄力环 + 连击）
3. `store/detail-1.jpg`（结算卡：称号与六项数据）
4. `store/screens/real-share-card-challenge-zh.png`（1080×1350 分享卡 + 挑战码）
5. `store/screens/real-challenge-dialog-zh.png`（输码弹窗）
6. `store/screens/real-home-daily-zh.png`（每日挑战 + 挑战码约战双入口）
7. `store/detail-4.jpg`（Hall 排行榜）
8. `store/detail-5.jpg`（Hall 成就墙 12 成就）
9. `store/icon-1024.jpg`（赤陶色团子图标）

**事实依据：** 玩法三步与时长 [README] 首段/玩法节；连击横幅 [ROADSHOW] 步骤 6；声像 [README] 立体声像条；挑战码闭环 [README] 挑战码条、[ROADSHOW] 分镜 2:00–2:30；每日挑战 [README] 每日挑战条；Hall 双窗口 [README] 首段；离线/权限/开源/CC0 [README] 首段、本地数据节、素材许可节；仓库 URL 2026-12-04 核验公开。

**评论区置顶（发布后立刻自己发）：**

> 三步上手：盯住团子 → 蓄力环满 → 捏合/扳机/空格弹飞。眼动没校准也没关系，手柄射线 + 扳机是完全等价的主路径，键盘 Tab/方向键 + Space + E 也能玩。仓库在这：https://github.com/Boulea7/gaze-repel-xr ，欢迎 star / 提 issue。

**事实依据：** 三条等价输入路径与兜底键位 [README] 玩法与输入节；[ROADSHOW] 2.5 输入失败兜底。

### 1.2 挑战码约战动态（活动向，配真实分享卡 + 结算卡）

**正文：**

> 【GR 同种子约战，接码！】
> 我刚在《眼神退退退》{{难度名，如：标准}}局打了 {{分数}} 分：击退 {{击退数}} 只、最高连击 ×{{最高连击}}、满蓄完美 {{完美数}} 次，称号「{{称号}}」。
> 本局挑战码：`GR-{{XXXX}}-{{XXXX}}`
> 玩法：游戏主菜单 →「挑战码约战」→ 输入这串码 →「开始同种子挑战」。你会遇到和我**逐只相同**的一波团子：同难度、同波次、同顺序、同位置，比谁分高、谁连击长。
> 打完把你的结算卡截图发评论区，附上你自己的新码，下一位接力。码带校验，输错会提示；大小写、空格、连字符都能识别。
> #眼神退退退挑战# #同种子约战# #GR挑战码# #解压#

**配图：** 真实对局保存的 1080×1350 分享卡（卡面有码）+ 结算卡截图各 1 张；可用 `store/screens/real-share-card-challenge-zh.png` 作版式参考，但正式活动图必须换真实码。

**事实依据：** 码内编码与复现一致性 [README] 挑战码条；容错与校验提示 [ROADSHOW] 步骤 2.5；分享卡印码 [STORE] `real-share-card-challenge-zh` 行；接力玩法是运营动作，产品本身只提供离线码机制（无在线匹配，[ROADSHOW] Q2）。

### 1.3 每日挑战日更动态（可每天复用模板）

**正文：**

> 今日《眼神退退退》每日挑战已刷新：{{YYYY-MM-DD}}。
> 种子由当天日期派生，同一天、任何设备打开都是同一波团子（固定标准难度 75 秒）。
> 我今天的最佳：{{今日最佳}} 分，存在本机。
> 主菜单点「每日挑战」直接开局，结算卡和分享卡上会有日期胶囊。今天同一波，评论区报分。
> #眼神退退退# #每日挑战# #今天同一波#

**事实依据：** 日期纯函数种子、同日同波、本机每日最佳、固定标准难度 [README] 每日挑战条；菜单与结算/分享卡日期胶囊 [STORE] `real-home-daily-zh`、`real-daily-settlement-zh`、`real-share-card-daily-zh` 行。

---

## 2. 小红书笔记（1 篇主笔记 + 标题备选）

### 2.1 标题备选（发布时五选一）

1. 上班上到眼神呆滞？盯住它，捏飞！
2. PICO 新游｜把周一例会「退退退」的 75 秒
3. 社畜解压新姿势：用眼神蓄力，把烦恼弹飞
4. 同一个挑战码，和朋友打同一波烦恼团子
5. 不联网、不注册，这款 XR 小游戏把焦虑做成了团子

> 标题事实边界：第 2 条「周一例会」是游戏内五只原创团子之一（[README] 首段），不是任何外部 IP；「75 秒」对应标准难度（[README] 难度条）。

### 2.2 正文（可直接复制，emoji 为平台文案符号，非游戏内图标）

> 谁懂啊，加班、未读消息、催更、闹钟、周一例会，每天在脑子里排队飘😭
>
> 最近在 PICO Space Pro 上玩到一款解压小游戏《眼神退退退 Gaze Repel》，直接把这些烦恼做成了五只圆滚滚的马卡龙色团子，成波从远处飘过来。
>
> 🎮 玩法只有三步，爽点很直接：
> 1️⃣ 盯住一只团子，外面出现锁定环，蓄力环大概 0.6 秒填满（有 120ms 防抖，不会随便误锁）
> 2️⃣ 蓄力满捏合一下（裸手捏合 / 手柄扳机 / 键盘空格都可以，眼动没校准就用手柄，完全等价）
> 3️⃣ 团子「boing」一声带着粒子和加分字弹飞，击退音效还会跟着团子在画面里的左右位置走立体声，左边的团子声音真的在左边
>
> 越打越上头：3 秒内连续击退叠连击，第 5 连击直接弹「手感来了 +100」；能量攒满点「退！退！退！」大招按钮，全屏冲击波把一整波团子清场。漏接会扣精神值、断连击，所以它是真游戏，不是演示动画。
>
> ⏱ 一局 60–90 秒，三档难度：轻松 60 秒、标准 75 秒、挑战 90 秒（困难有快速小只）。午休一局、下班回家一局，刚好。
>
> 🤝 最绝的是「挑战码约战」：
> 每局结算卡和保存到相册的 1080×1350 分享图上，都有一个 `GR-XXXX-XXXX` 码。这个码把难度和这一局的波次种子编了进去（还带校验），朋友在主菜单「挑战码约战」输入同一串码，就能开出和你一模一样的一波团子——顺序、位置都相同，纯离线，不用服务器不用账号，码往聊天群里一发就能约。
> 还有「每日挑战」：种子按当天日期生成，同一天所有人同一波，当天最高分存在自己设备上。
>
> 🏆 打完可以打开独立的「排行榜与成就墙」窗口：三档难度 Top10，12 个成就 3×4 一屏全看见，解锁日期都记着。
>
> 🔒 安全感拉满：纯离线，安装包不申请联网权限，没有账号、广告、统计 SDK；成绩只存在本机；代码 MIT 开源，团子和图标全是原创绘制，音效全部 CC0。
>
> 想约战的评论区扣 1，我把今天的挑战码发出来👇
> （发行与下载信息：{{发行主体}}；问题反馈邮箱 {{联系邮箱}}；隐私政策 {{隐私政策网址}}）

**事实依据：** 团子名单与原创性 [README] 首段/素材节；蓄力时序与三条输入路径 [README] 玩法节、[ROADSHOW] 步骤 4–5；声像 [README] 立体声像条；连击/大招/漏接 [ROADSHOW] 分镜高光段；难度时长 [README] 难度条；挑战码与每日 [README] 两条；Hall [README] 首段、[STORE] Hall 行；隐私与开源 [README] 本地数据节、[ROADSHOW] Q3/Q6。

### 2.3 配图顺序（小红书首图决定点击，建议 3:4）

1. **首图（3:4 定制封面）**：以 `store/square-poster-1024.jpg` 或 `store/detail-2.jpg`（核心玩法蓄力环）为底，叠加封面大字（文案见第 4 节），输出 1080×1440。
2. `store/detail-2.jpg`：蓄力环 + 连击 ×5 真实界面。
3. `store/detail-1.jpg`：结算卡（称号「精神状态良好」+ 六项数据）。
4. `store/screens/real-share-card-challenge-zh.png`：带挑战码的分享卡（引导截图保存）。
5. `store/screens/real-challenge-dialog-zh.png`：输码约战弹窗（教朋友怎么玩）。
6. `store/screens/real-home-daily-zh.png`：每日挑战瓦片。
7. `store/detail-4.jpg`：三难度排行榜。
8. `store/detail-5.jpg`：12 成就墙。
9. `store/icon-1024.jpg`：图标 + 品牌色收尾。

> 素材状态提示：以上均为 JVM 真实 Compose 渲染图（[STORE] 开头说明），不是头显实拍；若发布前已采集 PICO Space Pro 真机 2560×1440 画面（清单见 `/Users/ln/Developer/Personal/gaze-repel-xr/docs/SPEC.md` §15），优先把第 2、3 张换成真机录屏帧。

### 2.4 标签与发布备注

- 标签：`#PICO` `#PICOSpacePro` `#XR游戏` `#VR游戏` `#解压小游戏` `#社畜日常` `#独立游戏` `#眼神退退退` `#眼动交互` `#挑战码约战` `#每日挑战`
- 小红书正文外链受限，开源仓库与下载入口放评论区置顶或主页简介；平台外链/导流规则以发布时平台规则为准（运营建议，待核）。
- 评论区预埋：「码怎么用？」→ 回复三步路径（主菜单 → 挑战码约战 → 输码开始），依据 [ROADSHOW] 步骤 2.5。

---

## 3. X（Twitter）英文帖

> 说明：任务要求 X 英文帖，以下为英文成稿；事实口径与中文稿一致。发帖时把 `{{...}}` 变量替换为真实数据。

### 3.1 主帖（首发，配 16:9 海报 `store/poster-2560x1440.jpg` 或 30 秒视频）

> Meet Gaze Repel — a 60–90 second eye-hand stress reliever for PICO Space Pro.
>
> Your daily worries become cute original blobs: overtime, unread messages, deadline pings, alarms, Monday meetings. They drift in waves toward you.
>
> 👀 Stare at a blob for ~0.6s to fill the charge ring
> 🤏 Pinch (or pull the controller trigger / press Space) to fling it away with a particle burst and a boing
> 🔥 Chain repels inside the combo window for ×5 milestones, then charge the ultimate to clear the whole wave
>
> Every round ends with a `GR-XXXX-XXXX` challenge code encoding the difficulty and the exact deterministic wave seed. A friend types the same code in the Challenge Code menu and gets the identical wave — same blobs, same order, same positions. Fully offline. No server, no account, no network permission.
>
> The Daily Challenge derives its seed from the local date, so everyone gets the same wave on the same day; your best score stays on-device.
>
> Built with Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose. MIT open source, original art, CC0 sounds.
> 🔗 https://github.com/Boulea7/gaze-repel-xr
>
> #PICO #XR #VR #IndieGame #GazeRepel #EyeTracking

**事实依据：** 时长/团子/三步操作 [README] 首段；蓄力时序与输入路径 [README] 玩法节；连击与大招 [ROADSHOW] 高光段；挑战码编码与同波复现 [README] 挑战码条；每日日期种子 [README] 每日挑战条；无权限/无账号/离线 [README] 首段与隐私节；技术栈 [README] 首段；MIT/原创/CC0 [README] 素材许可节；仓库 URL 已核验公开。

### 3.2 跟帖 Thread（主帖后逐条发）

**Reply 2 — How the code challenge works:**

> How the GR challenge works: finish a round → the settlement card and the 1080×1350 share card print your `GR-XXXX-XXXX` code (difficulty + deterministic seed + 6-bit checksum; confusing I/O/0/1 characters removed). Paste it in Main Menu → Challenge Code → Start same-seed challenge. The WaveDirector reproduces the wave field blob by blob. Codes travel in any chat. No matchmaking server exists — it's async by design.

**Reply 3 — Daily Challenge:**

> Daily Challenge: the seed is a pure function of the local calendar date (FNV-1a + SplitMix mixing), fixed to Normal difficulty. Same date → same seed → same `WaveDirector.plan()` on every device. Your best score per date is merged into the local profile JSON. Today's wave is the same for everyone.

**Reply 4 — Spatial & accessibility:**

> It's a real spatial app: a 1120×680dp main Planar window, an independent 960×720dp Leaderboard & Awards window (three difficulty Top10 boards + 12 achievements in one 3×4 grid), a Settings Subwindow and a spatial Augment status capsule. Three equivalent input paths feed one engine: gaze + pinch, controller ray + trigger, and keyboard (Tab/arrows + Space + E + Esc). English/简体中文, three font sizes, reduce-motion and haptic toggles.

**Reply 5 — Privacy & engineering honesty:**

> Privacy by construction: the Manifest declares zero permissions (no INTERNET). No analytics, ads, accounts or crash SDK. Scores live in two atomic JSON files in app-private storage; share cards go to the system album via MediaStore and never leave the device. Core rules are Android-free pure Kotlin with 132 passing JVM tests; store screenshots are real Compose screens rendered on JVM with Robolectric/Roborazzi, not mockups. Known limits are documented too: real-headset eye-tracking acceptance is still on the owner's checklist, and there is no online leaderboard.

**事实依据：** 码机制细节 [README] 挑战码条、[ROADSHOW] 评分映射创新行；每日算法 [README] 每日挑战条；窗口尺寸与输入 [STORE] 尺寸表、[ROADSHOW] 2.5；无障碍 [README] 无障碍条；隐私/测试/渲染 [README] 本地数据节、构建测试节、截图物料节；已知限制 [ROADSHOW] Q8、[README] 提交状态节。

### 3.3 X 约战模板（活动帖）

> GR Challenge accepted format 👇
> Score {{score}} · {{repelled}} blobs repelled · max combo ×{{maxCombo}} · {{perfect}} perfect charges · title “{{title}}” on {{difficulty}} ({{seconds}}s).
> My code: `GR-{{XXXX}}-{{XXXX}}`
> Same wave. Your move — enter it in Gaze Repel → Challenge Code, then post your settlement card.
> #GazeRepelChallenge #SameSeed #PICO

**事实依据：** 结算数据项与称号 [ROADSHOW] 步骤 11；码格式与输入路径 [README] 挑战码条；活动接力为运营玩法，产品无在线排行（[ROADSHOW] Q2/Q8）。

---

## 4. 30 秒短视频分镜表（竖屏 9:16，1080×1920；核心爽点：凝视蓄力 → 捏合弹飞）

> 节奏原则：前 3 秒出团子和冲突；0:07–0:17 把「蓄力→捏合→弹飞」做成全片最大爽点（蓄力段刻意放慢制造期待，弹飞瞬间给慢放/冲击帧）；结尾 5 秒落挑战码约战钩子。
> 素材来源列标注了现成物料；标「真机录屏待采」的镜头在 PICO Space Pro 真机走查完成前（清单 `/Users/ln/Developer/Personal/gaze-repel-xr/docs/SPEC.md` §15）可用 `store/screens/real-*.png` 做动态化，但成片不得标注或暗示为真机实拍。

| 时间 | 画面 / 镜头 | 操作与动效 | 屏幕大字字幕 | 声音 | 素材来源 |
| --- | --- | --- | --- | --- | --- |
| 0:00–0:03 | 黑场起，白色液态玻璃主菜单淡入；五只马卡龙团子从远处消失点成波飘来，一只「加班团子」晃到近前 | 镜头缓慢推近团子；品牌 wordmark「眼神退退退 / GAZE REPEL」落位 | 这些烦恼，今天能弹飞 | 一声轻 boing + 安静空间底噪 | `store/poster-2560x1440.jpg`、`store/screens/real-home-zh.png`；开场真机录屏待采 |
| 0:03–0:07 | 五只团子快切特写，每只弹出原创标签 | 标签依次砸入：加班 / 未读消息 / 催更 / 闹钟 / 周一例会；团子表情各有配饰 | 加班·未读·催更·闹钟·周一例会 | 每个标签一个短促 CC0 提示音 | `ui/game/BlobArt.kt` 同一绘图语法；`store/detail-2.jpg` |
| 0:07–0:13 | **蓄力段（放慢 0.8x）**：第一人称视角，加班团子飘近；视线落上，目标环出现并锁定；蓄力环从 0 涨到满，百分比 68%→100% | 120ms 锁定防抖后环开始积分，约 600ms 填满；环色由浅到赤陶；底部胶囊「目标：加班团子 68%」；满蓄瞬间环闪一下 | 盯住它，蓄力 0.6 秒 | 蓄力上升音；满蓄轻柔铃；背景音压低 | `store/screens/real-game-playing-zh.png`（约 68% 环）、`real-coach-LOCK_HINT-zh.png`、`real-coach-CHARGE_HINT-zh.png`；真机眼动录屏待采（眼动链路验收待回填，[ROADSHOW] Q1） |
| 0:13–0:17 | **爽点爆发（核心镜头，弹飞瞬间 0.5x 慢放再回常速）**：捏合/扳机瞬间，团子沿弧线弹飞，粒子爆开，「+分数」浮字；可加一帧冲击白闪与镜头微震 | 团子飞散动画 + 粒子；手柄短促脉冲（视频用字幕「手柄震动」提示）；团子在画面偏左 → 声像偏左 | 捏合——退！！ | REPEL_BOING（等功率立体声像，左声道强）+ 触觉点 | 真机录屏待采；现阶段用 `real-game-playing-zh.png` + 后期环/粒子/位移；音效见 `ASSET_CREDITS.md` |
| 0:17–0:22 | 连击快剪：连续击退 3 只→第 5 只；HUD 连击数 ×2→×5 跳动，横幅「手感来了 +100」弹出 | 3 秒连击窗口内快速切镜；每只弹飞方向不同；里程碑横幅缩放入场 | 连起来！×5 手感来了 +100 | 连击音递进 + 木质风铃里程碑音 | `store/screens/real-game-playing-zh.png`（连击 ×5 与横幅真实状态） |
| 0:22–0:26 | 大招清场：HUD 能量条满，底部「退！退！退！」按钮变满能强提示；点下后全屏冲击波环扩散，在场所有团子同时弹飞、满屏粒子 | 冲击波从按钮/屏幕中心扩散；能量清零；画面短暂高亮 | 能量满 → 大招清屏 | ULTIMATE_WHOOSH + 强低频冲击 | [ROADSHOW] 步骤 8 描述的真实流程；真机录屏待采；可用真实界面帧 + 后期冲击波 |
| 0:26–0:29 | 结算卡 → 分享卡特写：称号「精神状态良好」、2860 分、3×2 数据；镜头推到分享卡挑战码行 `GR-XXXX-XXXX`；光标/光点「复制」 | 结算卡玻璃质感落定；切 1080×1350 分享卡；码字符逐位高亮；复制 toast「挑战码已复制」 | 你的码 GR-XXXX-XXXX，朋友输码打同一波 | 结算钟声 + 复制提示音 | `store/detail-1.jpg`、`store/screens/real-settlement-zh.png`、`real-share-card-challenge-zh.png`（样例码 GR-JBGW-WXKQ） |
| 0:29–0:30 | 收尾品牌卡：赤陶色玻璃图标 + 大字标题 + 平台行 + 引导关注/评论 | 图标轻微弹跳；CTA 按钮样式「评论区领码」 | 盯住烦恼，把它退退退｜PICO Space Pro 可玩 | 收尾一声 boing | `store/icon-1024.jpg`、`store/square-poster-1024.jpg` |

**制作备注：**
- 字幕安全区：竖屏上下各留约 220px（1080×1920 画布），主字幕字高 ≥ 72px，关键爽点词 ≥ 120px；全程硬字幕（多数社媒默认静音播放）。
- 声音设计直接使用游戏内 9 个 CC0 音效（台账 `/Users/ln/Developer/Personal/gaze-repel-xr/ASSET_CREDITS.md`）；游戏本身无背景音乐（[ROADSHOW] Q8），若成片另加 BGM，必须选用可商用授权音乐并在发布文案/素材台账登记来源，不得使用未授权流行歌曲。
- 眼动镜头若真机验收未完成，优先用手柄射线+扳机画面（与眼动同一条命中逻辑，[ROADSHOW] 2.5），或明确以「游戏画面演示」口径发布，不做眼动准确率承诺。
- 成片导出建议 1080×1920、30fps、H.264、≤ 平台单条时长限制；B 站可同时传 16:9 横版（用 `store/poster-2560x1440.jpg` 版式重剪）。

---

## 5. 封面文案（短视频封面 / 平台封面）

### 5.1 竖屏短视频主封面（1080×1920，对应第 4 节分镜）

- 主标题（超大字，分两行，赤陶色 `#C05F3C` 或白色玻璃字 + 深色描边/投影）：
  - 第一行：`盯住 0.6 秒`
  - 第二行：`捏合！退飞`
- 副标题（中字）：`眼神退退退 · 把烦恼团子弹飞`
- 角标（小胶囊）：`PICO Space Pro 眼手解压`
- 主视觉：蓄力环接近满格的加班团子 + 弹飞轨迹与粒子（可用 `store/screens/real-game-playing-zh.png` 裁切或 `store/source/icon-source-1024.png` 原创团子源图）；底色用暖纸白 `#FAF7F2` 类 + 马卡龙点缀，与游戏白色液态玻璃语言一致（色值依据 [STORE] 图标调色记录：强调色 `#C05F3C`、暖紫底 `#E9E2F5`）。
- 缩略图可读性：主标题字高建议 ≥ 130px（1080 宽画布），手机信息流缩略图下仍可辨；文字避开右侧点赞/评论图标区与底部账号栏（右侧留 ≥ 120px、底部留 ≥ 260px 安全区）。

### 5.2 封面文案备选（A/B 测试用，均为真实玩法口径）

| 编号 | 封面大字 | 适用 | 事实依据 |
| --- | --- | --- | --- |
| A | `周一例会，退！` | 小红书/抖音类情绪向 | 周一例会是五只原创团子之一；击退需「注视蓄力+捏合」，封面是情绪夸张，视频内展示完整三步 |
| B | `同一个码，同一波团子，敢比吗？` | 约战活动帖 | 挑战码复现逐只相同波次 [README] 挑战码条 |
| C | `60 秒，把今天的烦恼弹飞` | 泛流量钩子 | 轻松难度 60s；一局 60–90s [README] 难度条 |
| D | `蓄力 0.6 秒，爽 0.6 秒？不，爽一整局` | 突出蓄力-弹飞节奏 | 600ms 满蓄 + 60–90s 局 [README] |
| E | `不联网 · 不注册 · 纯离线约战` | 信任向/技术受众 | 无 INTERNET 权限、无账号、码离线传递 [README] 首段、[ROADSHOW] Q2 |
| F | `连击 ×5 那一刻，烦恼全飞了` | 高光剪辑封面 | 5 连击「手感来了 +100」[ROADSHOW] 步骤 6 |

### 5.3 各平台现成封面/首图方案

- **B 站动态/视频横版封面 16:9**：直接用 `store/poster-2560x1440.jpg`（2560×1440，左标题右真实玩法，已含中文文案）；视频封面可在其上叠加短大字 `凝视蓄力 × 捏合弹飞`。
- **小红书 3:4 首图**：`store/square-poster-1024.jpg`（1024×1024 方海报）上下补暖纸底色扩展为 1080×1440，或用 `store/detail-2.jpg` 加第 5.1 节标题条。
- **X 帖图**：主帖用 `store/poster-2560x1440.jpg`；约战帖用 `store/screens/real-share-card-challenge-zh.png`（1080×1350）。
- **应用图标/头像**：`store/icon-1024.jpg`（赤陶玻璃卡 + 原创加班团子）。
- 封面纪律：不出现任何第三方游戏/影视/动漫 IP 的名称、角色或美术；不把 emoji 当主视觉图标；不使用「官方认证」「获奖」等未经证实的表述（赛事结果以 `{{发行主体}}` 官方公布为准，待核）。

---

## 6. 挑战码约战传播玩法（同种子约战）

### 6.1 产品内真实机制（传播话术的事实底座）

1. **码从哪来**：每局结束的结算卡有挑战码条（一键复制，提示「挑战码已复制」）；1080×1350 分享图在称号下方印同一码，可保存到相册 `Pictures/GazeRepel` 后发任意平台。[README] 挑战码条、本地数据节；[ROADSHOW] 步骤 12、2.5；[STORE] `real-share-card-challenge-zh` 行。
2. **码里有什么**：`GR-XXXX-XXXX` 共 8 个字符，编码难度 + 确定性波次种子 + 6bit 校验和；字母表去除易混的 I/O/0/1；输入解析容错大小写、空格、连字符与 `GR` 前缀；校验和或难度非法时提示「挑战码无效，请检查后重试」。[README] 挑战码条；[ROADSHOW] 评分映射创新行、步骤 2.5。
3. **约战怎么开**：主菜单「挑战码约战」瓦片 → 弹窗输入/粘贴码 →「开始同种子挑战」→ 倒计时后 `WaveDirector` 按码内难度与种子复现逐字段相同的波次计划（同团子类型、同波次、同 laneX/depth、同行程）。[README] 挑战码条；[STORE] `real-challenge-dialog-zh` 行。
4. **第二条同种子链路——每日挑战**：主菜单瓦片显示日期数字芯片与 `yyyy-MM-dd · 今日最佳 N`；种子由本地日期经 FNV-1a + SplitMix 纯函数派生（固定标准难度），同日同波、跨设备一致；每日期最高分以 max 合并写入本机 `profile.json`；结算卡每日条与分享卡每日胶囊同步日期与最佳。[README] 每日挑战条；[STORE] `real-home-daily-zh`、`real-share-card-daily-zh` 行。
5. **边界（必须诚实）**：这是纯离线异步同种子机制，不是在线联机、没有服务器、没有在线排行榜；「约战」靠码/分享卡经任意聊天工具传递，比分由玩家晒卡对比。产品内排行榜只有本机三档 Top10。[ROADSHOW] Q2、Q8。

### 6.2 传播闭环设计（运营玩法，不依赖任何新功能）

```
玩一局（60–90s）→ 结算卡/分享图带 GR 码 → 套模板发帖晒码晒分
   → 好友/评论区输码开同一波 → 打出自己的结算卡 → 回帖晒分 + 生成新码
   → 新码再传播，形成「码 → 同波 → 比分 → 新码」接力
每日挑战另开「今日同波」日更栏目：同一天所有人同一波，天然适合评论区报分。
```

- 话题矩阵：主标签 `#眼神退退退`；活动标签 `#GR约战` `#同种子挑战` `#眼神退退退挑战`；情绪标签 `#把烦恼退退退` `#社畜解压` `#PICO` `#XR游戏`；英文 `#GazeRepelChallenge` `#SameSeed`。
- 物料钩子：每条约战帖必须带「码 + 结算数据 + 输码三步路径」三要素；配图优先用真实分享卡（码清晰）。
- 人工运营动作（需 `{{发行主体}}` 授权与人力）：每日精选评论区战绩做合集/转发；每周可设「码王」话题（如单条帖下被接码次数最多），奖励规则与奖品由 `{{发行主体}}` 另行公布，投稿/联系走 `{{联系邮箱}}`；运营只做人工整理，不在产品内承诺线上榜单。
- 合规：不收集参与者个人信息；若做抽奖/有奖活动，按发布平台规则与当地法规执行并公示规则；隐私口径以 `{{隐私政策网址}}` 为准（仓库 `PRIVACY.md` 为产品隐私政策底稿）。

### 6.3 同种子约战帖模板

**模板 T1 · 通用约战（B 站动态 / 小红书 / 微博类中文平台）**

```
【GR 同种子约战 · 接码】
我在《眼神退退退》{{难度名：轻松/标准/挑战}}局打了 {{分数}} 分：
击退 {{击退数}} 只 ｜ 最高连击 ×{{最高连击}} ｜ 满蓄完美 {{完美数}} 次 ｜ 漏接 {{漏接数}} 只 ｜ 用时 {{用时秒}}s
称号：「{{称号}}」
挑战码：GR-{{XXXX}}-{{XXXX}}

同一个码 = 同一波团子（同难度、同顺序、同位置）。
开战三步：主菜单 →「挑战码约战」→ 输入码 →「开始同种子挑战」。
打完把结算卡甩评论区，附上你的新码，接力下一位。
#眼神退退退 #GR约战 #同种子挑战 #把烦恼退退退
```

**模板 T2 · 小红书口语版**

```
家人们！我在 PICO 新游《眼神退退退》里打出了 {{分数}} 分🥹
{{难度名}}局｜击退 {{击退数}} 只｜最高连击 ×{{最高连击}}｜称号「{{称号}}」
最狠的是这个挑战码 GR-{{XXXX}}-{{XXXX}}：
你在主菜单「挑战码约战」输进去，会遇到和我一模一样的一波烦恼团子，
连团子从哪边飘来都一样！纯离线，不用加好友不用联网。
我赌你连击超不过我 ×{{最高连击}}😤
接战的姐妹/兄弟评论区晒结算卡，码互相传起来～
（新手提示：盯住团子等蓄力环满，再捏合/扣扳机/按空格）
#PICO #PICOSpacePro #解压小游戏 #社畜日常 #眼神退退退 #挑战码约战
```

**模板 T3 · B 站动态/视频简介版**

```
【眼神退退退】同种子约战码：GR-{{XXXX}}-{{XXXX}}
本局数据：{{分数}} 分 / 击退 {{击退数}} / 最高连击 {{最高连击}} / 完美蓄力 {{完美数}} / 大招 {{大招次数}} 次。
视频里这波就是这个码开出来的（见 {{视频时间点，如 0:13}} 捏合弹飞段）。
输码路径：主菜单 → 挑战码约战 → 粘贴 → 开始同种子挑战。
规则：同码同波，比分数、比最高连击、比完美数；打完在评论区发你的结算卡和新码。
开源仓库：https://github.com/Boulea7/gaze-repel-xr
#眼神退退退 #PICO #XR #独立游戏 #挑战码约战
```

**模板 T4 · X 英文约战帖**

```
Same seed, same blobs. My Gaze Repel run on {{difficulty}}:
{{score}} pts · {{repelled}} repelled · max combo ×{{maxCombo}} · {{perfect}} perfect charges · title “{{title}}”.
Challenge code: GR-{{XXXX}}-{{XXXX}}
Enter it in Main Menu → Challenge Code → Start same-seed challenge.
You get the identical wave. Post your settlement card and your own code.
#GazeRepelChallenge #SameSeed #PICO #XR
```

**模板 T5 · 每日挑战日更帖（中文，每天换日期与分数）**

```
【今日同波 · {{YYYY-MM-DD}}】
《眼神退退退》每日挑战已刷新：种子由今天日期生成，
今天任何人、任何设备打开，都是同一波标准难度 75 秒团子。
我的今日最佳：{{今日最佳}} 分（存在本机）。
主菜单点「每日挑战」直接开局；结算卡/分享卡上有日期胶囊。
评论区报分，看看今天谁是这波的「退退退之王」。
#眼神退退退 #每日挑战 #今天同一波
```

**模板 T6 · 群聊/私信一句话约战（配分享卡图）**

```
这波团子我打了 {{分数}} 分，码 GR-{{XXXX}}-{{XXXX}}，你输码开同一波，赢了请喝奶茶（不是）。路径：主菜单 → 挑战码约战 → 输码。
```

**模板 T7 · 应战回执（接码打完后回帖）**

```
接码 GR-{{对方码}} 应战完毕：我 {{分数}} 分 / 击退 {{击退数}} / 最高连击 ×{{最高连击}}，{{超过/未超过}} 发起方 {{对方分数}} 分。
我的回战码：GR-{{我的新码}}，下一位请接。
```

### 6.4 挑战码使用说明卡（可做成 1 张配图随帖发布）

```
三步开约：
1. 打开《眼神退退退》主菜单，点「挑战码约战」
2. 输入朋友给的 GR-XXXX-XXXX（大小写、空格、连字符都认；也可直接粘贴）
3. 点「开始同种子挑战」——同一难度、同一波团子，逐只相同
提示：码带校验，输错会提示重试；码不联网、不注册，纯离线生效。
```

**事实依据：** 弹窗字段、占位示例 `例如 GR-7K2P-9XQM`、CTA「开始同种子挑战」[STORE] `real-challenge-dialog-zh` 行；容错规则 [README] 挑战码条、[ROADSHOW] 步骤 2.5。

### 6.5 首发 7 天传播节奏（运营建议）

| 天 | 动作 | 用稿 | 物料 |
| --- | --- | --- | --- |
| D0 | 全平台首发：B 站动态 + 小红书笔记 + X 主帖/Thread；短视频 30s 同步发抖音/视频号/B 站 | 1.1 / 2.2 / 3.1 + 第 4 节分镜成片 | poster、detail-1..5、30s 视频 |
| D1 | 第一条 GR 约战帖，用真实对局码（内部先打一局生成） | 1.2 / T1 / T4 | 真实分享卡 |
| D2–D6 | 每日挑战日更，每天换日期与真实最佳分；引导评论区报分 | 1.3 / T5 | `real-home-daily-zh`、每日分享卡 |
| D3 | 小红书第二篇：新手向「三步上手 + 输入兜底」（眼动/手柄/键盘） | 2.2 改写 | `real-coach-*` 三张教练截图 |
| D5 | 工程/信任向内容：离线隐私、MIT 开源、132 测试、真实渲染截图 | X Reply 5 扩写 / B 站动态 | 仓库 README、`store/screens/` |
| D7 | 首周约战合集：精选评论区战绩与码接力（人工整理，获授权后引用） | T7 合集帖 | 玩家结算卡（征得同意） |

> 节奏表为运营建议，不代表产品已有这些活动或线上功能；所有对外活动主体、奖励、联系方式以 `{{发行主体}}` 发布为准。

---

## 7. 发布前核对清单（逐条勾完再发）

**信息替换**
- [ ] 所有 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 已替换为真实信息（本包按任务规则保留占位符）。
- [ ] 所有 `GR-{{XXXX}}-{{XXXX}}` 与示例码已替换为真实对局生成的码；样例码 `GR-JBGW-WXKQ` / `GR-KXPW-XGX8` / `GR-7K2P-9XQM` 仅作版式示例，不得当作活动码发布。
- [ ] 帖内分数/击退/连击等数据来自真实对局或明确标注为演示样例（2860 分那组是 JVM 截图测试样例，[STORE] `real-settlement-zh` 行）。

**素材与口径**
- [ ] 若已完成 PICO Space Pro 真机采集（清单 `/Users/ln/Developer/Personal/gaze-repel-xr/docs/SPEC.md` §15），优先替换 JVM 渲染帧并可称「真机画面」；未采集则保持「游戏画面/真实界面渲染」口径，不称实拍。
- [ ] 短视频眼动镜头若用真机眼动录屏，确认眼动链路验收已回填；否则主爽点镜头用手柄射线+扳机路径或标注演示。
- [ ] 短视频 BGM 已确认可商用并登记；游戏内音效仅限 `ASSET_CREDITS.md` 登记的 9 个 CC0 音效。
- [ ] 不出现第三方游戏/影视/动漫 IP 名称、角色、美术；不使用真实人名、手机号、住址、邮箱（除 `{{联系邮箱}}` 占位替换后的官方邮箱）、IP、序列号、令牌。
- [ ] 不承诺在线联机、在线排行榜、账号系统、跨设备云端同步——产品只有离线同种子码与本机榜单（[ROADSHOW] Q2/Q8）。
- [ ] 商店上架状态与下载链接以 Vibe Lab / PICO Space Program 提交后台和 `vibelab.yaml` 为准（发布前待核）；GitHub 仓库 `https://github.com/Boulea7/gaze-repel-xr` 已于 2026-12-04 核验公开（`gh repo view`：visibility=PUBLIC、pushedAt=2026-12-04T05:03:10Z，与来源清单一致）。
- [ ] 测试数量口径（核对代理 2026-12-04 注）：本包第 17 条弹药、X Reply 5、D5 三处「132」与公开 GitHub main README、[ROADSHOW] 分镜 2:30–2:50 及 Q7 一致；源仓库本机未推送提交 `18543ed`（新增 45 分钟浸泡测试）后，本地 README 与 `app/build/test-results/testDebugUnitTest` 为 138 个用例、0 失败。发布前若该提交已推送，把三处 132 统一改为 138；若未推送则保留 132，避免与公开仓库口径不一致。
- [ ] 各平台话题、外链、抽奖/导流规则以发布时平台规则为准（运营备注，待核）。

**合规与安全**
- [ ] 活动规则、奖品、隐私政策链接由 `{{发行主体}}` 审定；收集参与者信息前有对应告知。
- [ ] 评论区 FAQ 口径统一：眼动不稳→手柄射线+扳机等价路径；无网络也能玩；码无效→检查输入并重新复制；数据只在本机。依据 [ROADSHOW] 2.5、Q1–Q3。

---

## 8. 来源清单（本包全部关键事实的核验出处）

| 来源 | 路径 / URL | 核验内容 | 核验日期 |
| --- | --- | --- | --- |
| 项目 README | `/Users/ln/Developer/Personal/gaze-repel-xr/README.md` | 玩法、难度、输入、挑战码、每日挑战、声像、无障碍、隐私、测试、物料、提交状态 | 2026-12-04 通读 |
| 路演套件 | `/Users/ln/Developer/Personal/gaze-repel-xr/docs/ROADSHOW.md` | 3 分钟分镜、操作手册、评分映射、8 个诚实问答（含已知限制） | 2026-12-04 通读 |
| 商店物料说明 | `/Users/ln/Developer/Personal/gaze-repel-xr/store/README.md` | 物料规格表、`real-*.png` 截图表（样例分数/码/窗口尺寸）、真机截图待办 | 2026-12-04 通读 |
| 公开代码仓库 | `https://github.com/Boulea7/gaze-repel-xr` | `gh repo view` 显示 visibility=PUBLIC、pushedAt 2026-12-04T05:03:10Z；raw `main/README.md` 开头与本地一致；根目录含 README/docs/store/tools 等 | 2026-12-04 |
| 素材台账（未逐字引用，供发布核对） | `/Users/ln/Developer/Personal/gaze-repel-xr/ASSET_CREDITS.md` | 9 个 CC0 音效来源与许可 | 路径存在（目录列表核验） |
| 隐私政策底稿 | `/Users/ln/Developer/Personal/gaze-repel-xr/PRIVACY.md` | 简体中文隐私政策 + 英文摘要；对外网址用 `{{隐私政策网址}}` | 路径存在（目录列表核验） |
| 真机走查清单 | `/Users/ln/Developer/Personal/gaze-repel-xr/docs/SPEC.md` §15 | 真机验收项与 30 分钟稳定性待回填 | 任务指定 README/ROADSHOW/STORE 之外的引用，仅作核对指引 |

> 待核项汇总：商店上架与下载链接、平台最新规则、真机素材状态、`{{发行主体}}` 等主体信息——均已在第 7 节列为发布前核对项，本包未编造任何数字、功能或政策。
