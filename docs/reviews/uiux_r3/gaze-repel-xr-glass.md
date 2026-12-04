# 眼神退退退（Gaze Repel）白色液态玻璃视觉评审（uiux_r3 · glass 视角）

- 评审日期：2026-12-04
- 评审对象：`/Users/ln/Developer/Personal/gaze-repel-xr`（Kotlin + Compose / PICO Spatial，眼手小游戏，版本 v0.1.0）
- 输出文件：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/reviews/uiux_r3/gaze-repel-xr-glass.md`
- 评审视角：白色液态玻璃合规性、玩法画面纵深与层次（团子 / 光环 / HUD 主次）、色彩对比、图标与字体统一、中文排版与营销资产一致性
- 评审方式：只读本地截图与源码；用 Read 逐张查看 9 张 `store/screens/real-*.png`、宽幅海报、方形海报与 detail-1/5；用 ffmpeg 裁剪放大关键区域并采样像素色值；未修改被评审仓库任何文件，未运行 adb，未推送
- 事实约定：关键结论后标注来源（截图路径或源码路径+行号）；无法从本机材料确认的标「待核」

## 一、总体评分：11.5 / 15

| 评审维度（各 3 分） | 得分 | 主要依据 |
| --- | --- | --- |
| 白色液态玻璃合规与材质语言 | 2.7 | 令牌与看板《GLASS_DESIGN_SYSTEM.md》高度一致，主 CTA 实测色值即令牌 `#C05F3C`；反光渐变环 + 暖灰发丝线 + 三层暖影齐备，无黑边；扣分在 Compose 层无真实模糊/液面光斑、禁用态与次级按钮材质层级失效 |
| 玩法纵深与主次层次 | 2.2 | 五类团子用缩放、重叠、接触投影建立前后层，目标光环是最强角色信号；但 HUD 铬件与「手感来了」气泡权重过高、教练横幅遮挡目标、背景引导线像辅助线 |
| 色彩对比与语义 | 2.3 | 暖纸 + 单一陶土 + 马卡龙团子体系和谐，语义色（桉绿生命、靛紫充能、陶土品牌）清晰；但挑战码弹窗禁用按钮文字实测对比约 1.45:1，浅团子边缘对比偏弱，充能百分比与光环异色 |
| 图标与字体统一 | 2.0 | PicoIcons 矢量集与自绘图标混用，HUD 存在三种图标处理；三步图标语义错配、Controller 剪影歧义；App/分享卡用系统字体而海报用打包的 Noto Sans SC 可变字重，品牌字未统一 |
| 中文排版与营销资产 | 2.3 | 中文文案成熟有品牌梗，混排间距整体规范，海报/详情图尺寸合规且成体系；扣分在成就卡孤字断行、分享卡行拥挤重复、方形海报重复标题且内嵌 UI 不可读、结算空成就区被烘焙进商店图 |

**一句话结论**：这是一套完成度明显高于一般参赛作品的视觉系统——白色液态玻璃语言被忠实移植到 Compose 令牌层，原创马卡龙团子角色与陶土品牌色贯穿 App、分享卡、海报与详情图，证据链（JVM 真实渲染帧 + 源码令牌）扎实。当前失分集中在「状态态」与「关键反馈构图」：一个低对比禁用按钮、结算成就区在商店帧里悬空、教练卡遮目标、HUD 节奏与图标契约不统一。均为局部布局/令牌级修正，不涉及风格返工；修完 P01–P02 并完成第 4 节升级项后，可达 13.5/15 以上。

## 二、评审证据清单

### 逐张查看的图像（均在评审对象仓库内）

- `store/screens/real-home-zh.png`（2240×1360，主菜单）
- `store/screens/real-game-playing-zh.png`（2240×1360，玩法中，周一例会团子约 68% 充能）
- `store/screens/real-settlement-zh.png`（2240×1360，标准结算 2860）
- `store/screens/real-daily-settlement-zh.png`（2240×1360，每日结算 3240）
- `store/screens/real-hall-achievements-zh.png`（1920×1440，成就墙 7/12）
- `store/screens/real-hall-leaderboard-zh.png`（1920×1440，排行榜）
- `store/screens/real-share-card-daily-zh.png`（1080×1350，每日分享卡）
- `store/screens/real-challenge-dialog-zh.png`（2240×1360，挑战码弹窗空输入态）
- `store/screens/real-coach-CHARGE_HINT-zh.png`（2240×1360，教练第 2 步「蓄力已满」）
- `store/poster-2560x1440.jpg`（宽幅海报）、`store/square-poster-1024.jpg`（方形海报）
- `store/detail-1.jpg`（结算详情图）、`store/detail-5.jpg`（成就墙详情图）

### 关键源码与规范来源

- 设计令牌：`app/src/main/kotlin/io/github/boulea7/gazerepel/tokens/GazeTokens.kt`（色板 61-165 行、字号 171-176 行、`gazeGlassSurface` 214-233 行、60dp 热区 236-237 行）
- 看板玻璃规范：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/design/GLASS_DESIGN_SYSTEM.md`（令牌表 29-186 行、禁忌清单 334-345 行）
- 组件：`ui/components/GazeComponents.kt`（分段 103-172、主按钮 176-210、玻璃按钮 214-252、Toast 256-299）
- 主菜单：`ui/home/HomeScreen.kt`（品牌字标 159-170、难度分段 184-204、三步图标 274-299）；挑战码弹窗：`ui/home/ChallengeCodeDialog.kt`（遮罩 66-69、按钮行 139-165）
- 玩法：`ui/game/Hud.kt`（顶栏 75-232、能量条 155-172、大招钮 378-445）、`ui/game/BlobArt.kt`（充能环 241-269）、`ui/game/CoachOverlay.kt`（教练卡 68-139）、`ui/game/SettlementCard.kt`（分数 280-301、六宫格 303-322、新成就 324-375、固定操作区 396 行起）
- 底部目标条：`ui/GazeMainRoot.kt:232-287`；分享卡渲染：`data/ShareCardRenderer.kt:107-320`
- 海报管线与字体：`tools/make_poster.py:68,98-126`、`tools/fonts/NotoSansSC-VF.ttf`；资产说明 `store/README.md:5-40,135-204`；授权 `ASSET_CREDITS.md:3-25`
- 截图性质：`store/README.md:135-141` 与同轮 `docs/reviews/uiux_r3/gaze-repel-xr-onboarding.md` 头部均说明 `real-*.png` 是 Roborazzi/Robolectric 在 JVM 上的真实 Compose 渲染帧（Skia），非 PICO Space Pro 真机截图；主窗口默认 1120×680dp（`app/src/main/AndroidManifest.xml`），2240×1360 帧对应 2x 密度

### 像素实测（ffmpeg 取色，2026-12-04）

- 主菜单「开始一局」填充 `#C05F3C`，与 `GazeTokens.Accent` 完全一致（`real-home-zh.png` 多点采样）
- 挑战码弹窗禁用主按钮填充 `#E8C9BC`、文字像素 `#FBF7F2`，WCAG 对比约 1.45:1（`real-challenge-dialog-zh.png`）
- 弹窗遮罩均匀 `#C9C5BD`，与 `GazeTokens.GlassScrim`（`#423A3226` 暖黑 26%）叠 `PaperBright #FFFDF8` 的合成值一致

## 三、问题清单（共 20 条，按严重度排序）

严重度：**高**＝影响可读性或核心反馈，提交/下一轮前应修；**中**＝明显视觉与体验缺陷，建议本轮修；**低**＝打磨与待核项。工作量：S≈0.5 人日内、M≈1–2 人日、L≈3 人日以上。

### P01【高 · 色彩对比/状态态】挑战码弹窗禁用主按钮文字几乎不可读

- 位置：`store/screens/real-challenge-dialog-zh.png` 底部右侧「开始同种子挑战」按钮（输入框为空、`enabled = text.isNotBlank()` 的禁用态）；代码 `ui/home/ChallengeCodeDialog.kt:156-164`、`ui/components/GazeComponents.kt:176-210`
- 描述：放大裁剪实测按钮填充 `#E8C9BC`（陶土色约 1/3 透明度叠奶白）、文字 `#FBF7F2`（近暖白），对比约 1.45:1，远低于 WCAG 正文 4.5:1 / 大字 3:1；`GazePrimaryButton` 只传了启用态 `containerColor=Accent / contentColor=InkOnAccent`，未显式定义禁用色，渲染出「浅陶土底 + 白字」。用户打开弹窗尚未输入时首先看到的主行动按钮标签发虚，且禁用态与启用态（`#C05F3C` 实底白字，已采样确认）之间只有明度差、缺少「不可用」的明确语义
- 建议：在 `ButtonDefaults.buttonColors` 显式给禁用态配色——容器用 `GazeTokens.GlassCard`/`Track` 类暖灰柔底、文字用 `GazeTokens.InkMuted`（≥4.5:1）；或保留陶土降饱和底但文字改用 `AccentStrong`/`InkPrimary`；禁用态同时降低图标与文字不透明度并保留 60dp 热区
- 工作量：S（改令牌/按钮参数 + 补一张空输入态截图基线）

### P02【高 · 关键构图/营销资产】结算页「新解锁成就」标题悬空、成就条目在发布帧中不可见

- 位置：`store/screens/real-settlement-zh.png`（2860 帧）「新解锁成就」标题下方为空白带，成就行被滚动区与固定按钮区裁切，仅隐约可见卡片顶边与背景团子残影；同一构图被烘焙进 `store/detail-1.jpg`（商店详情图第 1 张）；`store/screens/real-daily-settlement-zh.png`（3240 帧）因多出「每日挑战」横幅，连标题都未进入首屏
- 描述：代码中标题与成就行只在 `recorded.newAchievements.isNotEmpty()` 时渲染（`ui/game/SettlementCard.kt:325-375`），且位于可滚动中部 Column，底部四按钮固定（同文件 396 行起）；截图夹具 `StoreScreenFixtures.kt:182-221` 的 `settlementSample` 注释明确「with freshly unlocked achievements」，即数据里确有新成就，只是布局把它们推到折叠线以下。成就解锁是本作核心正反馈与分享动机，商店截图却呈现一个没有内容的「新解锁成就」标题，评审与玩家都会误判为渲染缺陷；代码注释（378-379 行）自承「gaze/pinch users have no drag gesture」，眼动/捏合用户滚动查看也存疑（待核真机滚动路径）
- 建议：结算卡首屏固定展示「称号 + 分数 + 六宫格 + 最多 1–2 条新成就卡」，其余成就进成就墙；压缩分数卡与统计区纵向节奏（分数 56sp 可降到 48sp、统计卡 padding 收紧）；或把成就区移到六宫格之前；修复后重拍 `real-settlement-zh/en`、`real-daily-settlement-zh` 并重跑 `tools/make_poster.py` 重出 detail-1
- 工作量：M（结算布局重排 + 截图重生成 + 详情图重出）

### P03【中 · 纵深/层级】教练横幅遮挡正在提示的目标团子

- 位置：`store/screens/real-coach-CHARGE_HINT-zh.png` 中部「蓄力已满！现在捏合 / 扣扳机，把团子「退退退」！」横幅（宽 max 760dp，`ui/game/CoachOverlay.kt:68-139`）
- 描述：横幅横亘画面垂直约 62%–80% 区间，压住左侧被锁定的蓝色周一团子身体与充能环下半（环弧与日历道具从横幅下缘露出），中央粉色催更团子几乎被完全遮住，右侧绿团子与气泡被横幅右缘切到。提示文案让玩家「现在捏合」的对象恰被提示卡遮挡，静态商店帧也显得图层碰撞；代码说明教练卡不装遮罩、不拦截卡外输入（`CoachOverlay.kt:33-42`，同轮 onboarding 评审已引），玩法可继续，但视觉引导自相矛盾
- 建议：教练卡改为贴底（大招钮上方）或贴顶（Toast 下方）的通栏，避开团子活动带；或在教练显示时把波次舞台整体上移/把锁定目标约束到横幅上方安全区；横幅高度压缩为单行标题+单行正文
- 工作量：M（CoachOverlay 定位 + GameCanvas 舞台安全区避让 + 三态教练帧重拍）

### P04【中 · HUD 节奏/对齐】左上三个 HUD 组件形状、高度与基线不统一

- 位置：`store/screens/real-game-playing-zh.png` 左上角（裁剪放大核实）：时钟胶囊为横向圆角胶囊（视觉高约 36dp@2x 捕获），内含深色实心圆时钟砖 + 粗体 `1:02`；分数块为近圆形大丸（视觉高约 54dp），「分数」小灰字在上、`550` 超大粗数字在下，上下均溢出相邻胶囊；连击胶囊为浅陶土柔底横胶囊（高约 40dp）。三者顶边、底边与文字基线均不齐
- 描述：同一 HUD 行内出现「矮胶囊 / 高圆丸 / 中胶囊」三种构件，分数圆丸的两行结构打破顶栏水平节奏；右侧 HP、能量、网格、暂停四件则高度一致、对齐良好，左右簇精致度有温差。代码见 `ui/game/Hud.kt:75-150`（`GameHudTopBar`）
- 建议：统一顶栏胶囊高度（建议视觉 44–48dp、热区 60dp 外扩）；分数改为单行「分数 550」或与时钟同高的紧凑两行块；所有数字启用 `tabular-nums` 等宽数字，避免 1:02 与 550 跳动
- 工作量：S–M（Hud 布局参数调整 + 玩法帧重拍）

### P05【中 · 色彩语义】目标充能百分比文字与充能环颜色不一致

- 位置：`store/screens/real-game-playing-zh.png` 底部目标条「目标：周一例会团子 68%」；代码 `ui/GazeMainRoot.kt:247-252`（百分比文字 `color = GazeTokens.AccentStrong` 陶土 `#A84E2E`）与 `ui/game/BlobArt.kt:253-267`（环弧 `if (full) Accent else Blob.OvertimeInk`，未充满为靛紫 `#5E548E`，充满才转陶土并加柔光）
- 描述：同一个「充能 68%」信息，环是靛紫、数字是陶土；而陶土在本系统是品牌/主操作/连击色，靛紫属于加班团子与能量条家族（能量条用 `Blob.OvertimeFill #C9B8F0`，`Hud.kt:167,431`）。颜色编码交叉会让玩家把「目标充能」误读为品牌连击状态；充满瞬间环变色但百分比文字本就一直是陶土，联动关系断裂
- 建议：充能中百分比文字改用 `Blob.OvertimeInk` 与环同色；`lockedCharge` 达 100% 时文字与环同步转 `Accent`/`AccentStrong`；或反向把充能环统一到陶土系、靛紫专属于大招能量，并在两处文案上明确区分「目标蓄力」与「大招能量」
- 工作量：S（一处颜色联动 + 截图复核）

### P06【中 · 图标契约】全 App 图标处理存在三种以上语言

- 位置：`real-game-playing-zh.png` 顶栏：时钟是「深色实心圆砖 + 白色指针」，生命爱心是裸桉绿 glyph、能量闪电是裸墨色 glyph，网格/暂停是玻璃圆钮内黑色 glyph；`real-settlement-zh.png` 的「保存分享图」是自定义山形+圆点图标、「查看排行榜」是 PicoIcons Grid、「再来一局」是实心三角；主菜单「排行榜与成就/设置」用 `PicoIcons.Filled.Grid/Gear`（`HomeScreen.kt:222,230`）
- 描述：图标来源混用 PicoIcons 矢量集与自绘 `GazeIcons`/Canvas 图标，着色策略混用「语义色裸 glyph」「墨色裸 glyph」「深色砖底反白」「玻璃钮+墨 glyph」；尺寸也有 18/20/24/28dp 多档。单屏看都成立，跨屏对照时图标系统的统一性弱于色彩系统
- 建议：建立一页图标契约：统一来源（优先 PicoIcons 同一风格集，缺的自绘并对齐笔画/圆角）、统一默认 tint=`InkPrimary`（语义色仅用于 HP/能量/成功等状态）、统一尺寸档（导航 24dp、砖内 28dp、HUD 18–20dp）、统一「砖底」使用场景（仅语义图标砖与教练序号砖）；时钟去掉深色砖或把所有 HUD 状态图标改为同构砖
- 工作量：M（图标审计与替换、逐屏复核）

### P07【中 · 图标语义】「三步上手」三枚图标与文案动作错配、视觉重量过大

- 位置：`store/screens/real-home-zh.png` 底部三步 chip（整行裁剪核实）：第一步文案「注视团子，光环约 0.6 秒填满」配 `PicoIcons.Filled.Hand`（食指上指的实心手掌，语义更像点击/指点）；第二步「捏合 / 扳机 / 空格，把它退飞」配 `PicoIcons.Filled.Controller`（双柄对称剪影，缩小后像两个橙色豆荚/蝴蝶结，辨识度低）；第三步「视线连串成连击，满屏放大招清场」配 `PicoIcons.Filled.Keyboard`；代码 `HomeScreen.kt:278-298`
- 描述：三枚图标编码的是「输入设备」（手/手柄/键盘）而非「动作步骤」，且第一步的手与「注视」动作相反；三枚均为约 44px 视觉的实心陶土大 glyph（带白色镂空点），在浅白 chip 内重量超过右侧 15–17sp 文字，与全 App 24dp 图标节奏不符。同轮 `gaze-repel-xr-onboarding.md` 的 U01 已从首用链路角度记录同一错配，本处补充视觉重量与剪影辨识度证据
- 建议：第一步换「眼睛/凝视」图标（看板玻璃规范 §2.2 已有雾蓝「眼」语义砖 `#E6EEF5/#3F6480` 可直接借用）；第二步换捏合手势或双指合拢图标；第三步换连击闪电/串珠图标（键盘可保留为副标注「空格」）；图标视觉尺寸降到 28–32dp 并统一填充/线性风格，或改为规范的 52px 柔底语义砖
- 工作量：S（换图标 + 调尺寸/着色 + 主菜单帧重拍）

### P08【中 · 玻璃层级/可点性】次级玻璃按钮填充与卡片底几乎同色，「知道了/粘贴/关闭」只剩文字

- 位置：`real-coach-CHARGE_HINT-zh.png` 教练卡右侧「知道了」；`real-challenge-dialog-zh.png` 弹窗左下「粘贴」「关闭」；代码 `ui/components/GazeComponents.kt:231-234`（`GazeGlassButton` 容器 `GlassPill = #CCFDFBF7` 80% 暖白）叠加在教练卡 `GlassWindowStrong = #F0FDFBF7`（94%）/弹窗强面上
- 描述：两层奶白透明度接近，按钮胶囊边界在截图中基本消失，视觉上是纯文字；虽然 `gazeHitTarget()` 保证 60dp 热区（`GazeComponents.kt:229`），但可点 affordance 弱，眼动凝视用户缺少明确的悬停/焦点视觉（静态帧未见焦点环，焦点态待真机/交互帧核验）。挑战码弹窗的「粘贴/关闭」尤其像两段普通文本
- 建议：次级按钮改用 `GlassCard`（72%）+ `HairlineStrong` 1dp 描边或 `AccentSoft` 柔底；教练卡「知道了」可改为墨色实心小钮（玻璃规范允许「深面+奶白字」确认语言）或加关闭 X；统一补上 3px 陶土焦点环（`GLASS_DESIGN_SYSTEM.md` §3 组件状态）并补一张焦点态截图
- 工作量：S

### P09【中 · 中文排版】成就墙卡片断行产生孤字与孤括号

- 位置：`store/screens/real-hall-achievements-zh.png` 成就卡：「三档通关」描述「在轻松 / 标准 / 挑战各完成一局（时间到）」把「（时间到）」单独挤到第二行；「大招初体验」描述「首次释放「退！退！退！」清屏大招」断成「…清 / 屏大招」，「屏大招」三字成行；`store/detail-5.jpg` 同一帧放大后同样可见
- 描述：成就墙 3×4 网格在 960×720dp 视口一屏放下、描述限 1–2 行省略（`store/README.md:204`），网格与信息密度设计成立；但中文断行未做避头尾/词组保护，出现行尾孤字与括号孤行，在 1920 宽帧和详情图缩放后都能被看到，属于「生产级无 AI 味」要求下的排版毛刺。文案事实源 `i18n/GazeCopy.kt`、成就定义 `core/Achievements.kt`
- 建议：精简两条文案（如「三档难度各完成一局」「首次释放退退退清屏大招」），或给描述 Text 加 `lineBreakStrategy`/自定义断行、把「（时间到）」并入主句；卡片描述固定两行行高并顶部对齐，避免不同卡片底部留白参差
- 工作量：S（文案 2 处 + 重拍成就墙与 detail-5）

### P10【中 · 信息设计/分享卡】分享卡挑战码行拥挤、日期与分数重复

- 位置：`store/screens/real-share-card-daily-zh.png` 上半部（裁剪核实）：「标准 · 时间到 · 2026-12-04」一行之下，「挑战码」小标签 + 约 64px 陶土粗体 `GR-KXPW-XGX8` 与右侧「每日挑战 2026-12-04 · 最佳 3240」陶土描边胶囊同排，整行几乎顶满 1080 卡宽；日期在 meta 行与胶囊中出现两次，3240 同时是大分数与「最佳」数字
- 描述：分享卡的核心传播任务是「晒成绩 + 给挑战码约战」，但该行同时存在挑战码、日期、每日标签、最佳分四个信息组，三个视觉重点（巨码、胶囊、下方 120px 大分数）竞争；码与胶囊间距仅约 60px（1080 坐标系），在朋友圈/聊天缩略图中码更难扫读。渲染代码 `data/ShareCardRenderer.kt:143-180`（称号/meta/挑战码/每日胶囊）
- 建议：挑战码独立成一行并加浅陶土底胶囊 + 等宽数字，配「输入挑战码同波对战」小字；每日胶囊精简为「每日挑战 · 今日最佳」或仅保留日期；日期只在 meta 行出现一次；可提供「战报卡 / 挑战码卡 / 成就卡」模板切换（见升级点 U2）
- 工作量：M（ShareCardRenderer 版式重构 + 两张分享卡测试帧重生成）

### P11【中 · 纵深/渲染】背景透视引导线过淡且几何感像未清理的参考线

- 位置：`real-game-playing-zh.png` 与三张 `real-coach-*-zh.png`：舞台上有一条垂直中线、两组从顶部中央向底部两角发散的斜线，以及一条水平地平线（浅灰紫低透明），构成 X + 十字透视骨架
- 描述：这些线承担空间纵深与视线瞄准暗示，但透明度太低、颜色与淡紫背景接近，在静态商店图与缩略图中更像截图时残留的构图辅助线/渲染瑕疵；斜线汇聚点靠近「手感来了 +100」气泡底部，与气泡的指向关系暧昧；线还穿过教练卡之外的整个舞台。绘制在 `ui/game/GameCanvas.kt`（场景/引导线层）
- 建议：把「大 X」改为克制的地面透视：仅保留地平线 + 向消失点收敛的 2–3 条地面网格线，用 `GazeTokens.Hairline` 暖灰低透明并只画在地平线以下；纵深主要交给团子缩放、重叠与接触投影（已有）；或完全去掉几何线，改用地面椭圆阴影与淡色径向光斑表达空间
- 工作量：S（Canvas 线条参数/裁剪区域调整 + 玩法帧重拍）

### P12【中 · 色彩对比/角色可读性】马卡龙团子与淡紫背景边缘对比偏弱

- 位置：`real-game-playing-zh.png`：浅蓝周一团子 `Blob.MondayFill #BBD9F5`、薄荷未读团子 `Blob.UnreadFill #B8E6D0` 落在 `StageSky`（`#FFFDF8 → #F7F4FB → #EFEAF7`，`GazeTokens.kt:128-132`）的淡紫段上，身体轮廓与背景明度差小；右侧蓝+绿叠团中绿色团子最易与背景融合，角色识别主要靠深色五官（`*Ink` 同色系深色）、道具与底部投影
- 描述：配色符合「降饱和服从纸白流派」的玻璃规范（`GLASS_DESIGN_SYSTEM.md` §2.2），审美统一；但在头显 micro-OLED、商店缩略图（detail/poster 内嵌缩小）与强光环境下，团子外轮廓可能发飘，目标锁定主要依赖深紫光环（`#5E548E` 弧 + 灰 track）——未锁定的其他团子可读性不足会削弱「波次」层次
- 建议：给团子身体加 1px 同色系 `*Ink` 低透明描边或顶部高光/底部内阴影；加深接触投影（现有椭圆阴影可提 alpha/模糊）；被锁定目标保留并强化呼吸光环（规范允许步骤当前节点 2.2s 呼吸，`GLASS_DESIGN_SYSTEM.md` 禁忌 3）；补一张缩略图尺寸（如 320px 宽）可读性自检
- 工作量：S–M（BlobArt 描边/阴影参数 + 截图复核）

### P13【中 · 主次/HUD 密度】玩法帧 HUD 铬件权重高于团子主角

- 位置：`real-game-playing-zh.png` 全帧：顶栏从左到右 7 个构件（时钟、分数丸、连击、HP 条、能量条、网格、暂停），均为高对比白玻璃胶囊 + 深色/语义文字；顶部居中「手感来了 +100」Toast 为约 300×180px（2240 帧）的大白丸，陶土粗标题 + 黑数字，视觉面积大
- 描述：按评审视角要求的「团子、光环、HUD 主次」，当前画面中文字与胶囊的对比（近黑 `#23201A`、陶土 `#C05F3C`、深紫环）整体高于 pastel 团子，视线先被 HUD 与 Toast 捕获，再落到中下部团子；目标光环是角色侧唯一强信号。HUD 信息本身都必要，但等权排列 + 大 Toast 使舞台主角让位给铬件
- 建议：HUD 分簇降权——左簇时间/分数/连击保持，右簇 HP 与能量合并为一个状态胶囊或缩短条宽、网格/暂停用 48dp 视觉裸钮 + 60dp 热区；里程碑 Toast 收窄（标题与 +100 同行或缩小字号/时长），或改为团子上方飘字（`fx.scoreFloat` 已有飘字机制，`GameScreen.kt:558`）；让充能环成为画面唯一高饱和焦点
- 工作量：M（HUD 布局与 Toast 尺寸调整 + 多帧复核）

### P14【低 · 字体统一】App/分享卡用系统字体，海报用 Noto Sans SC 可变字重，品牌字未统一

- 位置：App 内无打包字体（`app/src` 下无 ttf/otf；`ShareCardRenderer.kt:107-320` 全部 `Typeface.create("sans-serif"/"sans-serif-medium", ...)`）；海报与详情图由 `tools/make_poster.py` 用 `tools/fonts/NotoSansSC-VF.ttf` 并 `set_variation_by_axes([weight])` 渲染（`make_poster.py:68,98-126`；`store/README.md:5-8`）；主菜单品牌字标为 34sp `FontWeight.Bold`（`HomeScreen.kt:161-163`，令牌 `GazeTokens.DisplaySize=34.sp`），海报大标题字重接近 Black
- 描述：中文在 PICO Android 上回退到系统 Noto/思源系，与海报所用 Noto Sans SC 同族，方向一致；但字重轴、数字字形（分享卡大分数走 Android Roboto Bold）与字距在「App 帧 → 海报合成」之间存在可感知温差，海报里的「眼神退退退」比 App 字标更粗更紧；玻璃规范推荐「Noto Sans SC / PingFang」栈且数字用 SF/tabular-nums（`GLASS_DESIGN_SYSTEM.md` §2.7），当前 Compose 未显式指定字体族与等宽数字
- 建议：将 `NotoSansSC-VF.ttf` 打包进 App（或在主题层显式声明 Noto Sans SC/PingFang 栈），定义 BrandDisplay（Black/900）、Display（Bold/700）、Body（Medium/500）字重令牌；数字统一 `fontVariantNumeric = tabular-nums`；海报脚本与 App 共用同一字体文件与字重映射；重出海报/分享卡
- 工作量：M（字体打包 + 主题/令牌 + 全量截图与海报重生成）

### P15【低 · 中文排版/数字】混排与单位细节未形成统一规则

- 位置：`real-share-card-daily-zh.png` 六宫格「75s」中 `s` 与数字同号同粗；`real-home-zh.png` 第二步 chip「捏合 / 扳机 / 空格」斜杠两侧带空格，在窄 chip 内与图标、文字间距偏挤；`real-hall-leaderboard-zh.png` 表头「连击」列数字统一陶土色、「击退」列墨色，但界面无图例说明该色彩编码；主菜单「75 秒 · 每波 4–5 只 · 漏接扣 15 精神」的数字-中文间距与 en dash 使用正确
- 描述：整体中文排版成熟（全角标点、书名号「退！退！退！」、破折号范围号均规范），剩余是单位与混排微规则缺失；分享卡 1080 宽下「75s」与「用时」标签的层级略含糊
- 建议：制定混排规则——数字与中文之间留 1/4 em 细空格、时间单位用中文「秒」或把 `s` 设为小一号常规字重；枚举斜杠统一为「捏合/扳机/空格」（去空格）或用「、」；连击陶土色在排行榜/结算中保持同一语义并在需要处加「连击」表头着色一致
- 工作量：S（文案样式微调 + 分享卡/榜单重渲染）

### P16【低 · 大厅窗口/留白】排行榜首屏仅 4/7 行，列表与底部统计砖之间留白偏大

- 位置：`store/screens/real-hall-leaderboard-zh.png`（1920×1440）：首屏可见 4 条排行（金/蓝/粉/灰名次砖 + 称号 + 分数/击退/连击/日期），第 4 行下方有一条淡渐隐/滚动提示线，再往下是四块累计统计砖（13 总局数 / 99 累计击退 / 1 累计大招 / 0 分享图）；`store/README.md:203` 说明夹具实际播种 7 行
- 描述：名次砖复用团子色板（Alarm 金 `#F7E3A1`、Monday 蓝 `#BBD9F5`、Deadline 粉 `#F7C6D0`、中性灰）是很好的品牌延续；但首屏 4 行 + 大段空白 + 固定统计砖使窗口下半部显空，第 5–7 行需滚动且眼动滚动可达性未在帧中体现（待核）；大厅窗口 1920×1440 与主窗 2240×1360 的捕获密度/边距节奏不同，两窗口并列展示时精致度略有温差
- 建议：少数据/首屏状态在列表底部补「再玩一局，冲上榜单」引导卡或把统计砖上移、列表区给足 5–6 行；弱化滚动渐隐线；统一两窗口的内容边距与圆角令牌（代码已共用 `GazeTokens`，主要是截图视口高度差异，真机双窗口并排时复核）
- 工作量：S

### P17【低 · 色彩对比】15sp 辅助文字在玻璃卡上处于对比度临界

- 位置：`real-settlement-zh.png` 六宫格第二行标签「漏接数 / 用时 / 大招次数」（`StatTile` 标签用 `GazeTokens.InkMuted #6B6354`，`SettlementCard.kt` 统计块样式见 289-294 与 `StatTile`）；`GazeTokens.kt:67` 注释自称 `InkMuted`「>= 4.5:1 on glass」
- 描述：`#6B6354` 在最亮纸色 `#FFFDF8` 上对比约 5.8:1（高于 WCAG 正文 4.5:1 线但余量有限，按标准相对亮度公式复算；截图标签核心像素实测即 `#6B6354`、砖底约 `#FDFBF8`），但统计砖填充是 72% `GlassCard` 叠暖纸且带面光渐变，局部底色更浅/更花；截图中第二行标签明显比第一行标签（同为 InkMuted 但紧邻大数字）显浅，PNG 经商店缩略缩放后风险增加。挑战码占位符、排行榜日期同色，目前可接受
- 建议：把承担关键语义的标签（统计名、字段名）升到 `InkSecondary #4C463C`（在 `#FFFDF8` 上对比约 9.2:1），`InkMuted` 仅用于日期/占位等纯辅助；或对玻璃上文字做一次逐令牌对比度实测并写入测试
- 工作量：S

### P18【低 · 营销资产】方形海报标题重复且内嵌主菜单缩小到不可读

- 位置：`store/square-poster-1024.jpg`：上半部是大标题「眼神退退退」+ 陶土「GAZE REPEL」+ 标语「注视蓄力 · 捏合退退退 · 全程离线」；下半部是带铜色描边的 `real-home-zh.png` 整屏缩小图（约 900×546 嵌入 1024 画布），内嵌图中的「三步上手」图标文字与绿色兜底行缩到约 10px 以下、基本不可辨；内嵌菜单左上角还有一次「眼神退退退 / Gaze Repel」字标
- 描述：方形海报定位为 Space Program 竞赛方形海报（`store/README.md:40`），在信息流/竞赛页以小尺寸展示时，缩小 UI 既读不到信息又与外部大标题重复品牌；宽幅海报用「左文案 + 右玩法大图」的构图更成立（玩法帧主体大、团子可辨）
- 建议：方形海报改为「大标题 + 3–5 个团子角色群像（可用 `make_brand_art.py` 的矢量角色）+ 一句卖点 + 开始/离线标签」，不嵌整屏 UI；若必须用截图，只裁玩法主体区域并放大；与宽幅海报共用同一套标题/色板
- 工作量：M（海报脚本新增方形版式 + 重出）

### P19【低 · 商店合规/安全区】宽幅海报底部署名可能被退出确认弹窗遮挡

- 位置：`store/poster-2560x1440.jpg` 左下角有一行仓库地址与「PICO Space Pro · Vibe Lab」署名（灰色小字，约 y=1320/1440）；同图右侧为带铜色细框的玩法截图与黑色「注视 → 蓄力 → 捏合退飞」胶囊
- 描述：PICO 发布文档口径中宣传海报用于应用推荐/列表页并用作退出应用确认弹窗背景（该口径由同仓库 `docs/reviews/CODEX_STORE_PREP_REVIEW.md` 第 3 条引 `https://developer-cn.picoxr.com/document/distribute/app-publish-first-version/` 记录，评审日期 2026-12-04）；系统退出弹窗通常居中/偏下，底部小字存在被遮或与弹窗叠加的风险（待核真机弹窗布局）。海报本身是营销载体、含文字不违反「截图无浮字」口径（该口径针对应用截图位，见同文件第 27 条引 `app-information-review` 文档），`store/screens/real-*.png` 原始截图无营销叠字，合规
- 建议：出一版底部 120–160px 安全区留白的海报（署名上移或弱化），或在真机/模拟器触发退出弹窗核验叠加效果后再定稿；发行主体、联系邮箱、隐私政策网址等用户才掌握的信息在商店材料中用 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位补齐，不在本视觉评审内编造
- 工作量：S（海报脚本安全区参数 + 一次真机/模拟器核验，待核）

### P20【低 · 无障碍韧性/待核】大字号与英文长文案帧未在本次视觉证据中核验

- 位置：三步提示 chip 与绿色兜底行为标准字号下单行紧凑设计（`HomeScreen.kt:264-266` 注释「compact horizontal icon + single-line rows」；`HowToHint` 文本）；字号档位最大乘数约 1.32×（同轮 onboarding 评审引 `i18n/GazeCopy.kt:113-135`）；本次逐张查看的均为中文标准字号 JVM 渲染帧，未逐帧查看 `real-home-en.png`、`real-game-playing-en.png` 与 fontScale 放大帧
- 描述：令牌层有 `scaledBy(fontMultiplier)` 全量缩放与设置项，方向正确；但第三枚 chip 中文 16 字在约 375dp  chip 宽内、1.32× 字号下可能触达单行省略，英文 `How to play` 文案更长；这是视觉评审无法从标准帧确认的韧性风险，标「待核」
- 建议：补拍 fontScale=1.32 的中文主菜单/结算/成就墙与英文全套帧，检查 chip、结算六宫格标签、成就卡 2 行省略是否截断；为 HowToHint 增加 `maxLines=2` 或在大字号下改为纵向堆叠；把多字号帧纳入 Roborazzi 基线
- 工作量：S（补测试帧 + 可能的布局弹性调整）

## 四、白色液态玻璃合规核对（对照看板 GLASS_DESIGN_SYSTEM 禁忌清单）

| 规范条目（`docs/design/GLASS_DESIGN_SYSTEM.md`） | 本作落实情况 | 结论 |
| --- | --- | --- |
| 令牌同源：暖纸 `#FAF8F3`、墨 `#23201A`、陶土 `#C05F3C`、桉绿 `#3F7A5B`、scrim `rgba(58,50,38,.26)` | `GazeTokens.kt:61-103` 数值逐项一致；主 CTA 与遮罩像素实测吻合 | 合规 |
| 禁忌 1：禁止黑边，边缘只用反光渐变环/发丝线 | `gazeGlassSurface` 用 `RimLight` 1dp 渐变描边 + `Hairline` 低透明分隔（`GazeTokens.kt:116-123,227-232`）；全帧未见黑色实线边框 | 合规 |
| 禁忌 2/3：禁止霓虹渐变与无意义发光 | 背景仅同色系纵向纸→薰衣草渐变（`StageSky`）；仅满蓄环有 18% 陶土柔光（`BlobArt.kt:256-258`），符合「步骤光环克制」 | 合规 |
| 禁忌 6：单面板一个主实心钮、工具条 ≤6 项 | 主菜单唯一陶土主 CTA「开始一局」；结算卡主操作「保存分享图」唯一实心；玩法顶栏铬件 7 个但属 HUD 状态簇而非操作按钮（网格/暂停 2 个可点） | 基本合规，HUD 密度见 P13 |
| 禁忌 7：不退回纯黑/纯白平板 | 玻璃面均带透明度 + 面光 + rim + 暖影；并有 `reduceTransparency` 实奶白降级分支（`GazeTokens.kt:222-226`） | 合规 |
| 禁忌 8：禁止冷蓝玻璃基调 | 整体暖纸 + 陶土；薰衣草仅作舞台背景与团子色，未混入冷蓝玻璃 | 合规 |
| 禁忌 10：不引入网络字体/CDN/外部依赖破坏离线 | App 不打包网络字体、无 CDN；音频全 CC0（`ASSET_CREDITS.md`）；海报字体为本地 `tools/fonts/NotoSansSC-VF.ttf` | 合规（字体统一见 P14） |
| 尺寸/热区：命中 ≥60dp、同心圆角 32/22/16/999 | `HitMin=60.dp`、`RadiusWindow=32/RadiusPanel=22/RadiusControl=16/RadiusPill=999`（`GazeTokens.kt:39-55`），按钮统一 `gazeHitTarget()` | 合规 |
| 模糊/饱和/液面光斑（§2.4） | Compose 版 `gazeGlassSurface` 只有 fill + FaceLight + Rim + shadow，未见 `Blur/RenderEffect` 调用（全 `ui` 源码 grep 无 blur）；看板规范 §7.1/§7.2 规定模糊应映射到 PICO Spatial 玻璃/材质 API（`BlurPanel=34.dp` 等），本作代码与令牌尚无该映射，是否在 Spatial 窗口生效、截图帧无法证明 | 待核（真机材质）；可感知性见 U3 |
| 焦点环（§3 统一 3px 陶土环） | 代码依赖 PICO/Compose 默认焦点与 `spatialHoverEffect`，本次静态渲染帧无焦点态证据 | 待核（补交互帧） |

## 五、五个升级点（从「合格的玻璃皮肤」到「可传播的品牌视觉」）

1. **建立一条贯穿全流程的「蓄力色谱」**：把目标环的靛紫→满蓄陶土变色（`BlobArt.kt:254` 已有）联动到底部百分比文字（P05）、教练序号砖、HUD 能量条与分享卡数据色，形成「注视 0.6 秒 → 光环填满 → 陶土高光 → 捏合退飞」的统一色彩叙事；满蓄态加 2.2s 克制呼吸环与团子 1.025 凝视放大（玻璃规范 `--gaze-scale`），让目标团子在任何帧都是第一视觉焦点。工作量 M，收益覆盖玩法可读性与品牌记忆。

2. **把结算与成就做成「奖励时刻」并升级分享体系**：修复 P02 后，让新成就卡以玻璃卡片在结算首屏固定展示并配解锁音效（已有 CC0 jingle，`ASSET_CREDITS.md:20`）；成就解锁瞬间在舞台上浮出成就 toast。分享卡从单张战报扩展为三模板——每日战报（现有 3240 卡）、挑战码约战卡（突出 `GR-XXXX-XXXX` 码 + 复制引导）、成就海报（12 成就进度 + 角色群像），并预留商店二维码/官网位 `{{商店链接}}`；解决 P10 的拥挤与重复。工作量 M–L。

3. **让白色液态玻璃在真机上「可感知」**：当前截图是 JVM Skia 渲染，玻璃的模糊/折射/液面光斑无法验证（第四节待核项）。建议在 PICO Spatial 窗口按 `GLASS_DESIGN_SYSTEM.md` §2.4 接入 blur(34dp)/saturate(1.6) 与凝视驱动的 520px 液面光斑（rAF 节流、减弱动效时关闭），并让设置里的「主面板不透明度」滑杆真正改写 `GlassWindow` alpha（看板规范 §2.3 已规定默认 0.86、范围 0.55–0.96；本作 `GlassWindow` alpha 为 `0xDB`≈0.86，但设置面板目前仅有降低透明度开关与音量滑杆、无透明度滑杆）；补一组真机/录屏证据帧。这是本作对齐看板冠军玻璃 v1 的最后一块材质短板。工作量 M。

4. **用原创团子群像做纵深叙事与传播资产**：五个办公烦恼团子（加班薰衣草紫、未读薄荷绿、催更蜜桃粉、闹钟奶油黄、周一例会天蓝，色值在 `GazeTokens.Blob`）已有完整 fill/ink 双色与道具语义，且全部原创、不依赖第三方 IP。可进一步做波次编队的空间纵深编排（远小近大、地面雾、透视网格）、击退粒子与立体声方位（`audio/StereoPan.kt` 已存在）、以及团子图鉴/收藏页；营销侧用角色群像替换方形海报里缩小的 UI（P18），并产出贴纸/表情包式分享素材。工作量 L，差异化与传播收益最高。

5. **把视觉评审结论固化为截图回归与对比度门禁**：扩展现有 Roborazzi 套件（`app/src/test/.../screenshot/`），覆盖标准/1.32 大字号、中英双语、降低透明度、弹窗禁用态、结算有/无新成就、教练三态、焦点态等成套帧；加像素级断言（如禁用按钮文字对比 ≥4.5:1、主 CTA 色值等于令牌）与图标契约检查（统一来源/尺寸/tint）。本报告 P01、P02、P04、P09、P10 都属于「一次布局调整后容易回归」的类型，基线化后 r4 评审可只看增量。工作量 M。

## 六、评审边界与未验证项

- 本报告全部视觉判断基于 `store/screens/real-*.png` 与 `store/*.jpg` 静态帧（Roborazzi/Robolectric JVM 真实 Compose 渲染，非真机截图，来源 `store/README.md:135-141`）；动效、玻璃模糊/折射、凝视悬停与焦点环、眼动/手柄实际可达性、fontScale 放大帧、PICO 商店弹窗叠加效果均标「待核」，建议按 `docs/SPEC.md` §15.3 真机走查项补验。
- 本次为只读评审：未修改 `/Users/ln/Developer/Personal/gaze-repel-xr` 与看板仓库中的任何既有文件；裁剪/取色产物仅写 `/tmp/gaze-crops/`；未运行 adb、未推送、未提交。
- 商店发行主体、联系邮箱、隐私政策网址、版号/分级等用户才掌握的信息不在本视觉评审范围，材料中如需出现请用 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位。
- 同轮另有 `docs/reviews/uiux_r3/gaze-repel-xr-onboarding.md`（首用链路与文案视角，7.5/10）与 `cloudbreath-xr-onboarding.md`；本报告与其中 U01（三步图标错配）、大字号截断风险等结论互证，视觉侧补充了像素实测、材质合规核对与营销资产构图证据。
