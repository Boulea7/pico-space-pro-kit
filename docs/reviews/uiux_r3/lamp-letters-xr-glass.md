# 灯下回信（Letters Under the Lamp）视觉评审 · uiux_r3

- 评审日期：2026-12-04
- 评审对象：`~/Developer/Personal/lamp-letters-xr`（PICO Space Pro / Vibe Lab 参赛作品，暖纸白液态玻璃 + 台灯氛围）
- 评审视角：白色液态玻璃合规性、轮播卡片、书架边缘渐隐、台灯光影氛围、文字排版
- 方法：逐张 Read 7 张进入商店合成的 `store/screens/real-*.png` 与海报/详情/图标（`store/screens/` 现共 10 张 real 图，另 3 张未来信证据帧见 P3-18 核对）；对关键区域用 Pillow 放大裁切（`/tmp/lamp-crops/`）并做像素采样与 WCAG 对比度计算；对照 Compose 源码、海报脚本与玻璃规范核对。未运行 app、未运行 adb、未推送。

## 0. 查看的素材（均为本机文件）

| 素材 | 尺寸 | 内容 |
| --- | --- | --- |
| `store/screens/real-desk-default-zh.png` | 2240×1360 | 书桌默认（12 月 AUTO=冬）中文，3 种子信 + 封存未来信倒计时 |
| `store/screens/real-desk-autumn-zh.png` | 2240×1360 | 秋主题（琥珀天光、赭叶圆簇、秋叶图标） |
| `store/screens/real-desk-en.png` | 2240×1360 | 英文 locale（英文/拼音字段、英文控件） |
| `store/screens/real-desk-w1040-h640-zh.png` | 2080×1280 | 生产最小宽 1040dp × 最小高 640dp 回归档 |
| `store/screens/real-desk-w1120-h640-zh.png` | 2240×1280 | 默认宽 1120dp × 最小高 640dp 回归档 |
| `store/screens/real-reader-zh.png` | 1760×2360 | 傅雷《傅雷家书》阅读窗，Noto Serif SC 22sp/1.8 |
| `store/screens/real-writing-future-zh.png` | 2240×1560 | 写信台 FUTURE 段：标题/收件人/正文 + 固定日期选择 |
| `store/poster-2560x1440.jpg` | 2560×1440 | 主海报（左文案右真机渲染画框） |
| `store/square-poster-1024.jpg` | 1024×1024 | Space Program 方海报（玻璃 plate + 品牌标） |
| `store/detail-1.jpg` `detail-2.jpg` `detail-3.jpg` | 2560×1440 | 书桌 / 阅读窗 / 写信台三张详情图 |
| `store/icon-1024.jpg` | 1024×1024 | Vibe Lab 图标物料（黏土徽章 + 灯/信封/灯印） |

代码与规范来源：`app/src/main/kotlin/io/github/boulea7/lampletters/tokens/LampTokens.kt`、`ui/common/LampUi.kt`、`ui/desk/MainDeskScreen.kt`、`ui/desk/DeskScene.kt`、`ui/desk/EnvelopeCard.kt`、`ui/desk/BrandMark.kt`、`ui/reader/ReaderScreen.kt`、`ui/writing/WritingScreen.kt`、`i18n/LampCopy.kt`、`tools/make_poster.py`、`store/README.md`、`app/src/test/kotlin/.../screenshot/StoreScreenScreenshotTest.kt`；玻璃规范 `~/Developer/Personal/pico-design-lab/glass/v1/README.md`；历史问题记录 `docs/handoff/CLAUDE_LANE_LESSONS.md:27`（曾记录「灯下回信轮播卡片硬切半个字」）。

## 1. 总体评分：12 / 15

**结论：物料完成度在本轮视觉评审中属上游，视觉体系成熟、可提交。** 暖纸 + 单一陶土 + 衬线书信的品牌方向准确且有记忆点；白色液态玻璃在描边、色板、圆角、阴影、降级模式上与 glass/v1 规范高度一致；商店流水线全部使用仓库脚本生成的原创美术与真实 Compose 渲染，规格与证据口径诚实；上一轮的轮播硬切半字已由 DstIn 渐隐蒙版正确修复。扣分集中在：一个在所有书桌图中稳定复现的「书架右缘 × 灯组」碰撞簇、统计卡一处临界对比度、阅读器默认帧下半空，以及若干对齐、i18n 余量与真机证据口径问题。均为局部可修，不需要重做视觉体系。

| 维度（各 3 分） | 得分 | 结论 |
| --- | ---: | --- |
| 白色液态玻璃合规性 | 2.5 | 无黑边、反光 rim + 暖发丝线、同心圆角、60dp 目标、透明降级齐备；缺背景模糊材质层，统计卡对比度临界 |
| 轮播卡片 | 2.3 | 自适应「两整卡 + 64dp peek」公式与卡片节奏扎实；peek 区与灯臂/关节/底座/CTA 碎片碰撞 |
| 书架边缘渐隐 | 2.4 | DstIn alpha 蒙版正确消除硬切与半字；渐隐带落点恰好压在灯几何上 |
| 台灯光影氛围 | 2.7 | 暖光晕、光锥、桌面反射、季节窗成体系，情绪准确；场景灯与品牌标灯造型语言不统一 |
| 文字排版 | 2.1 | 衬线阅读与中英双语层级优秀；阅读器空带、日期轴偏移、英文端点标签偏紧、字重口径待真机核 |
| **合计** | **12.0 / 15** | 建议先修 P1 三项并重拍，再冻结商店物料 |

评分口径：15 = 商店门面级无可见瑕疵且真机证据完整；12 = 体系成熟、存在少量应修可见缺陷。本评分仅基于本机文件与公开规范；JVM 渲染与真机的差异见问题 8、14。

## 2. 白色液态玻璃合规核对（对照 glass/v1 README）

| 规范要求 | 本作品实现（来源） | 核对 |
| --- | --- | --- |
| 禁止黑/深灰实描边；边为渐变反光 rim 或低 alpha 暖发丝线 | `LampTokens.kt:115-122` RimLight；`:79-80` Hairline `0x245E5240`/`0x385E5240`；`LampTokens.kt:298` 1dp rim brush（`lampGlassSurface` 内 `.border(width=1.dp, brush=rim)`；`LampUi.kt` 无 rim brush）；放大裁切见海报画框白 rim + 黏土细 hairline | 合规 |
| 暖纸白面 + 单一陶土强调 `#C05F3C` | `LampTokens.kt:44-56` Paper1/2、Accent、AccentPressed `#A84E2E`；全部物料仅一个品牌黏土色 | 合规 |
| 同心圆角 32/24/16 | `LampTokens.kt:134-138` 窗口 32 / 面板 22 / 控件 16 / 胶囊 999 | 合规（面板 22 近 24 档） |
| 眼手目标 ≥60dp | `LampTokens.kt:141,267-268` lampHitTarget；阅读器按钮像素高约 62–67dp | 基本合规；胶囊扬声器钮视觉约 50dp，待核（问题 9） |
| 小文字 WCAG AA ≥4.5:1 | 采样：阅读器正文 15.5:1、来源卡说明 9.1:1、阅读状态 5.7:1、写信提示 5.6:1、海报徽章 5.45:1、海报正文 8.7:1、海报页脚 6.4:1；**书桌统计标签 4.25:1** | 一处临界（问题 2） |
| 四层玻璃 + 背景模糊/saturate | `lampGlassSurface`（`LampTokens.kt:278-299`）只有 alpha 填充 + FaceLight + rim + 阴影，无 backdrop blur | 部分合规（问题 8） |
| 降低透明时切换不透明暖纸 | `LampTokens.kt:286-292` opaque 走 Paper1 + HairlineStrong；各屏透传 reduceTransparency | 合规；该态无截图证据 |
| 商店合成图同样遵守玻璃边规则 | `store/README.md:114-133` 记录对比度 pass；海报框放大无黑边 | 合规；海报英文标题口径见问题 6 |

## 3. 问题清单（19 条，按严重度排序）

严重度：P1 = 提交商店前建议修复（截图中肉眼可见、影响门面或合规）；P2 = 应打磨（对齐/i18n/口径）；P3 = 锦上添花或待真机核验。

### P1-1 ｜轮播右缘「灯组 × 第三张 peek 卡」碰撞簇（高，五个书桌图全部复现）

- 现象：书架右缘渐隐区里，台灯的深色灯杆斜穿第三张卡的文字（关节圆点压在「经典书…」行上，见放大裁切 `/tmp/lamp-crops/c1-shelf-fade.png`、`c11-w1040-fade.png`）；第三张卡的黏土色「启封」按钮在渐隐带内只剩一块圆角碎片，且与黑色灯座椭圆重叠，远看像一块游离的黏土色块；灯座同时压在第二、第三张卡的底部圆角上。
- 证据：`store/screens/real-desk-default-zh.png` 右缘（约 x 1380–1620 / y 700–1000 原图像素）；`real-desk-autumn-zh.png`、`real-desk-en.png`、`real-desk-w1040-h640-zh.png`、`real-desk-w1120-h640-zh.png` 同构。几何根因在代码：灯锚点 `LAMP_ANCHOR_X_FRACTION = 0.62f`（`DeskScene.kt:39`），灯座/肘/关节几何见 `DeskScene.kt:129-140,347-369`；而书架视口右缘在 1120dp 窗下约为面板宽 0.686（外 padding 24 + 右栏 308 + 间距 20，见 `MainDeskScreen.kt:430-496`），灯座椭圆横向覆盖约 0.565–0.675w，整体落在书架列范围内；卡片填充是 72% alpha 的 `GlassCard`（`LampTokens.kt:71`），深色灯背结构透过卡片显形。F3 整改只把灯罩/光晕提到卡片之上（`MainDeskScreen.kt:207-218`、`DeskScene.kt:87-98`），臂/座留在卡后，与自适应 peek 区（`MainDeskScreen.kt:507-513,552-557`，peek 64dp、fade 64dp）正好重叠。
- 影响：这是主海报画框与 detail-1 中最显眼的局部杂乱；「台灯是主角」的设计意图被灯杆穿字、色块碎片抵消；缩略图尺寸下碰撞簇会糊成一团深色 + 黏土色。
- 建议：三选一或组合——(a) 把灯组锚点右移到书架视口之外（1120 档 anchor ≥ 0.72w 并同步 1040 档校验，灯罩仍在墙带），让臂/座落在书架与右栏的 20dp 间隙或右栏后方；(b) 书架卡片区加一层不透明/高 alpha 暖纸衬底，使灯背结构不透过卡片文字区；(c) 缩小 peek/fade 宽度并把渐隐带与灯几何错开。修后重跑 `:app:recordStoreScreens`，对七张图右缘 100% 目检并补一张裁切对比。

### P1-2 ｜书桌统计卡标签对比度约 4.25:1，低于 WCAG AA 4.5（中）

- 现象：右栏底部「4 信件 / 1 封存中 / 0 已读」中，三个标签（15sp Medium，`Ink3 #6B6354`）压在 72% 玻璃卡上，而卡片下半部正好跨过墙面/桌面分界线（`deskTop = size.height * 0.66f`，`DeskScene.kt:130`），棕色桌面透过玻璃使卡底变暖变深。
- 证据：对 `real-desk-default-zh.png` 标签带像素采样，字形核心色 (107,99,84)、邻近卡底 (226,217,205)，按 WCAG 相对亮度计算对比度 **4.25:1**（采样脚本 `/tmp/lamp-crops/measure.py`；JPEG/抗锯齿误差约 ±0.3）。代码中统计卡用 `GlassCard`（`MainDeskScreen.kt:891-899`）而非 86% 的 `GlassWindow`；token 注释称 Ink3 在 86% 纸玻璃上 ≥4.5:1（`LampTokens.kt:50`），与本卡实际档位不符。统计数字 `#A84E2E` 同底采样 4.03:1，但为 22sp SemiBold 大字，按大字 3:1 可过。
- 影响：VR 中远距离 + 头显分辨率下，「封存中/已读」这类状态标签可读性下降；商店截图放大后尚可，缩略图更弱。
- 建议：统计标签改用 `Ink2 #4C463C`（采样对比 >7:1），或把统计卡填充提到 `GlassWindowStrong`/不透明暖纸；也可让统计卡整体上移避开桌面分界线。补一条对比度断言或截图采样回归。

### P1-3 ｜阅读器商店帧下半部约 250dp 空带，页面密度失衡（中）

- 现象：`real-reader-zh.png` 中两自然段正文在原图约 y=1490 处结束，底部两行工具条约从 y=2010 开始，中间约 500px（250dp）为空白暖纸；整屏内容集中在上 60%，工具栏沉底。
- 证据：放大裁切 `/tmp/lamp-crops/c6-reader-bottom.png`；布局根因是正文放在 `weight(1f).verticalScroll` 容器内且节选较短（`ReaderScreen.kt:314-333`），工具栏固定在 Column 底部（`ReaderScreen.kt:335-399`）；窗口规格 880×1180dp（`store/README.md:59-61,89`）。`detail-2.jpg` 把整屏缩小后空带仍可见，只是不刺眼。
- 影响：阅读器是「衬线排版」卖点的主证据，空帧让商店图显得内容单薄、像未加载完；与 detail-2 左侧四条密集卖点卡并置时，右侧屏幕的留白更明显。
- 建议：商店渲染把默认字号调到 24–26sp 或行距 1.9–2.0 重拍（app 支持 18–34sp / 1.5–2.2，属合法默认态）；或在节选末尾补书信落款/日期行（种子数据若有）；或为截图测试使用更长的书信种子。真机上用户可调字号，此问题主要影响物料。

### P2-4 ｜英文色温端点标签间距过紧，大字号/更长语言有裁切风险（低-中）

- 现象：`real-desk-en.png` 中「2200K warm orange」与「4000K warm white」同排两端对齐，默认字号下两串字形净距实测约 11dp（原图像素间隙 22px @2x；裁切 `c5-en-endlabels.png`；代码注释称标签行内容宽 268dp，见 `MainDeskScreen.kt:836-838`）；中文「2200K 暖橙 / 4000K 暖白」则宽松。
- 证据：`MainDeskScreen.kt:839-856` 两个 Text 仅 `maxLines = 1`，无 weight/ellipsis；英文串定义在 `i18n/LampCopy.kt:482-483`。代码注释（`:836-838`）称已做防触碰，但 maxLines=1 在系统字体放大或德语等更长 locale 下会被 Clip 而非省略。
- 建议：两个端点标签各给 `Modifier.weight(1f)`、首项左对齐、次项右对齐并加 `TextOverflow.Ellipsis`；英文可精简为「2200K Warm」「4000K Cool」；补 fontScale 1.3 与 de  locale 的截图回归。

### P2-5 ｜写信台日期轴相对面板中心左移约 67dp（低）

- 现象：`real-writing-future-zh.png` 日期「2027-03-14」字形中心实测在原图 x≈1017（黏土色像素掩码范围 x 919–1114），窗口中心 x=1120，左偏约 103px（约 52dp @2x；日期值由截图夹具 `LocalDate.now().plusDays(100)` 在 2026-12-04 渲染得出，恰为 2027-03-14，见 `StoreScreenFixtures.kt:88-96`）；而底部「封入信封 / 关闭写信台」双按钮关于 x=1120 对称。
- 证据：`WritingScreen.kt:431-457` DatePickerRow 为 `[前一天][日期 weight(1f) Center][后一天][一年后]`；右侧两个按钮组比左侧一个按钮宽，日期在剩余槽内居中，故相对面板中心左移。裁切 `c10-writing-date.png` 可见。
- 建议：日期改为相对整行居中的叠层（Box 内 Center 放置日期、按钮行置于其上），或在左侧放与右侧等宽的按钮/占位，使日期轴与标题、底部 CTA 同轴。

### P2-6 ｜海报英文大标题在实际背景上对比约 4.0:1，与 README 的 5.2:1 口径不符（低）

- 现象：主海报「Letters Under the Lamp」为大号 Bold 黏土字，像素核心色采样≈(165,79,50)（近 `#A84E2E`），其所在背景采样 (235,217,203)，对比约 4.0:1。
- 证据：`poster-2560x1440.jpg` 采样（measure.py，复核复现标题黏土均值 (165,79,50)、底色 (235,217,203)、对比 4.07:1）；`store/README.md:132` 称英文副标题 `#A84E2E` 在暖纸约 5.2:1——该比值对应更浅的纸面（如 `#FFFDF8` 上约 5.4:1），不是标题实际落点的渐变底色。该字字号极大（脚本 `font_title_en = load_font(88, 700)`，`make_poster.py:344`；海报上约 90–110px），按 WCAG 大字（Bold ≥14pt）3:1 仍达标，不构成阻断。
- 建议：标题改用更深的 `#93401F`（`PrimaryActionPressed`）或在标题区垫一层浅纸渐变；同步把 README 对比度说明改为按实际采样底色的数值。

### P2-7 ｜海报底部深色胶囊左对齐画框，右下象限失重（低）

- 现象：「书桌 · 信纸 · 写信台 三窗口协同」深 espresso 胶囊起点与右侧画框左缘对齐（脚本与像素均为 x=1230），但胶囊实测宽约 590px（深色填充像素范围 x 1230–1818、y 1062–1132，与 `make_poster.py:393` 矩形一致）、画框宽 1190px（`frame_box=(1230,300,2420,1022)`），胶囊右缘到画框右缘约 600px 仅见淡环纹、无实体元素；宽海报右下偏空，视觉重量集中在左下文字区与右上画框。
- 证据：`tools/make_poster.py:386` frame_box `(1230,300,2420,1022)`；`:391-394` 胶囊 `(1230,1062,1230+cap_w,1132)` 左锚定；`c9-poster-frame-corner.png` 可见画框右下与背景环纹。
- 建议：胶囊相对画框居中，或改为右对齐到画框右缘；也可在右下补一个小型「2200–4000K / 四季」徽标与环纹呼应，平衡构图。

### P2-8 ｜「白色液态玻璃」在 Compose 端缺背景模糊材质层，且商店图为 JVM 渲染（口径风险，中）

- 现象：app 的玻璃面是「半透明暖白填充 + 左上柔光 FaceLight + 1dp 渐变反光 rim + 暖影」，没有 glass/v1 规范中的 backdrop blur/saturate 分层（规范 README「关键设计决策 2」要求主窗 blur(34px)、内卡 16px、铬件 42px）；商店七图由 Robolectric + Roborazzi 在 JVM 渲染内部 Composable，Spatial 面板/Augment/Subwindow 宿主未渲染。
- 证据：`LampTokens.kt:278-299`（无 blur）；`StoreScreenScreenshotTest.kt:46-52,194-237`（DeskCaptureHost 自行叠 DeskScene/Foreground/LampFront/Capsule，胶囊以 `BottomCenter + padding(bottom=14.dp)` 放置）；真机胶囊是原生 Augment（`MainDeskScreen.kt:221-228`，offset y=-24dp、z=24dp、`enableMaterialBackground`）；`store/README.md:105-112` 已说明可用真机 capture override。
- 影响：静态图里因背景是同窗口自绘的柔和场景，半透明效果成立且好看；但不能把 JVM 图的材质等同于头显里的空间玻璃/原生材质，这正是看板 `docs/handoff/VISUAL_REVIEW.md` 共性红线第 2、3 条（离屏渲染不得写成实机、玻璃不得只有灰板）。
- 建议：在 `store/README.md` 与提交说明中逐图标注「JVM Compose 渲染，布局/配色证据；玻璃模糊与空间材质待 PICO 实机核验」；尽快补一张实机书桌截图走 `make_poster.py --screenshot` 替换或并列；若要对齐玻璃规范，可在 Compose 对场景层预渲染模糊或用 RenderEffect 做卡片背后磨砂。

### P2-9 ｜底部胶囊扬声器图标钮视觉尺寸疑似小于 60dp 热区（待核，低）

- 现象：放大底栏裁切 `c2-footer-dots.png`，最右扬声器 IconButton 的视觉方块约 50dp 见方，小于 token 声称的 60dp 眼手目标；阅读器两行按钮实测约 62–67dp 达标。
- 证据：`MainDeskScreen.kt:980-995` IconButton 传了 `Modifier.lampHitTarget()`（`LampTokens.kt:267-268` 用 sizeIn min 60dp），但 PICO SDK `IconButton` 内部尺寸约束可能覆盖；JVM 像素估算有误差。
- 建议：写一个布局断言或在真机用开发者选项/布局边界确认触摸盒 ≥60dp；必要时用 `Modifier.minimumInteractiveComponentSize()` 或外层 60dp Box 包裹。

### P2-10 ｜英文 peek 卡出现词中残片，比中文更显破碎（低）

- 现象：`real-desk-en.png` 第三张 peek 卡可见「Old Ag」「Zhu Sh」「Classic」，拉丁词在渐隐带内被切到词中；中文同位置「老之将 / 朱生豪 / 经典书」至少是完整词首。DstIn 蒙版已消除旧版硬切半字（`docs/handoff/CLAUDE_LANE_LESSONS.md:27` 记录的问题已修，提交 `be49225`），但 64dp 渐隐带对拉丁字形仍偏短。
- 证据：`real-desk-en.png` 右缘；蒙版实现 `MainDeskScreen.kt:609-650`；peek 宽度常量 `:507`。
- 建议：英文 locale 下把 peek 宽度/渐隐带加宽到约 80–96dp，或让第三卡整体更早进入 alpha 衰减；补英文右缘裁切回归图。

### P3-11 ｜品牌标灯与场景灯是两套造型语言（低，品牌一致性）

- 现象：`store/icon-1024.jpg`、`square-poster-1024.jpg` 与书桌左上品牌砖（`BrandMark.kt:37-80`，52dp 砖内是关节臂小台灯 + 信封 + 灯印）用的是折线关节任务灯；书桌场景中央的大灯是宽梯形罩 + 长斜杆 + 椭圆底座的落地灯式（`DeskScene.kt:397-425`）。两者色板同为青铜 `#3A3128`，但轮廓不同；宽海报画框内左上角小标与场景大灯同框出现。
- 建议：让场景灯的罩形/臂节向品牌标靠拢（例如保留梯形罩但加一个可见关节），或在设计文档中明确「logo 灯 = 品牌符号、房间灯 = 氛围道具」的分工，避免评审误以为是两个产品。

### P3-12 ｜方海报中央玻璃 plate 偏空且无产品界面（低）

- 现象：`square-poster-1024.jpg` 中大白玻璃方板内只居中放置约占板宽 45% 的黏土徽章，板内大面积留白；方图不含任何真实 UI 屏幕，信息密度与说服力低于宽海报和 detail 系列。
- 建议：把黏土徽章放大到板宽 60–65% 并加一圈灯环，或在 plate 内做「书桌/信纸/写信台」三窗迷你拼贴；底部标题区可加一行英文 tagline。方图定位是 Space Program  contest 方海报，品牌 key art 方向成立，但建议补产品证据。

### P3-13 ｜春/夏季节主题无截图证据（低，覆盖度）

- 现象：`store/screens/` 只有冬（default）与秋两张季节图；`LampTokens.kt:209-228` 定义了春（嫩绿/樱粉）、夏（清蓝/浓绿）两套 Sky/Foliage/Accent，季节胶囊图标 tint 随主题变化（`MainDeskScreen.kt:779-783,972-978`），其对比度与构图未在物料中核验。
- 建议：用同一截图测试补 spring/summer 两张渲染（或至少本地截图自检），确认季节图标色（如春绿 `#7A9B6E`）在白胶囊上的对比与窗景层次；商店图可加一张四季拼图。

### P3-14 ｜商店截图的无衬线字重与 app token 口径可能不一致（待核，低）

- 现象：JVM 渲染的书桌字标「灯下回信」笔画极粗，视觉接近 Black，而代码字重是 `StrongWeight = SemiBold`（`LampTokens.kt:157`）；app 仅打包 Noto Serif SC（`LampUi.kt:51-53`），无衬线走 PICO/系统字体，Robolectric 字体回退与真机可能不同。海报脚本则用打包的 Noto Sans SC（`store/README.md:9-10`）。
- 建议：真机截图核对字重/字形；若要求商店图与设备严格一致，打包 Noto Sans SC 并在主题中显式指定字族。

### P3-15 ｜阅读器存在两个「关闭」入口，底栏空间可再利用（低）

- 现象：阅读窗左上有「‹ 关闭」玻璃按钮（`ReaderScreen.kt:258-263`），底部工具行最右又有一个等权「‹ 关闭」（`ReaderScreen.kt:392-398`）；底栏第二行三按钮等宽，主行动「导出图片」为唯一黏土主按钮，层级正确。
- 建议：VR 中顶栏返回符合习惯可保留；底栏第三格可改为「复制全文」或「完成」，把关闭收敛到顶栏，减少重复控件。

### P3-16 ｜书桌底部浮层偏多，三条胶囊分轴分布（低）

- 现象：同一底部带内有左下注视提示 pill（`MainDeskScreen.kt:669-692`）、书架右侧分页 dots pill（`:699-737`）、居中五项导航大胶囊（`:927-997`），加上右栏两张卡；静态帧中底部信息元素较多。常驻提示文案「注视片刻启封 · 捏合立即打开」较长。
- 建议：把注视教学主要交给首次 OnboardingCard（代码已有 `OnboardingCard`，`MainDeskScreen.kt:1000-1050`），常驻 pill 缩短为「注视启封」或移入设置；dots 可向轮播视觉中心靠拢或改为细进度条，弱化「页码」与连续书架的语义冲突（dots 用 `firstVisibleItemIndex`，`:705-707`，连续滚动时会跳变）。

### P3-17 ｜JPEG 物料文字边缘有轻微压缩振铃（很低）

- 现象：`poster-2560x1440.jpg`、`detail-*.jpg` 在 100% 放大时文字/rim 边缘可见 JPEG 振铃（如 `c8-poster-footer.png`、`c9`）；文件体积均远低于 5MiB 上限（poster 约 346KB、detail 约 240–300KB、square 约 60KB、icon 约 53KB）。
- 建议：海报/详情导出质量提到 ≥92，或含大量小字的 detail 改用 PNG（规格允许 JPG/PNG，见 `store/README.md:30-35`）；母版保留无损。

### P3-18 ｜最新「未来信到期高潮」已有证据帧，但尚未进入海报/detail 合成（低）

- 现象（核对修正）：提交 `2694ebe feat(reader): preview-due climax for future letters`（2026-12-04 13:24）在增加未来信到期仪式 banner 的同一提交里，已把 `real-locked-preview-zh.png`（960×1520）、`real-reader-future-zh.png`、`real-reader-future-en.png`（均 1760×2360）加入 `store/screens/`（`git ls-files store/screens/` 可查，该目录共 10 张 real 图，工作树干净）；截图测试头注释在 `StoreScreenScreenshotTest.kt:51-53` 列出这三帧，`store/README.md:80-94` 的十图清单也已写明「前七张喂给已提交的海报/detail 合成，后三张是预览到期 demo 证据帧」。本次复核逐张查看 `real-reader-future-zh.png`，可见「时间锁已开启 · 来自过去的信」仪式 banner（写于 2026-12-04、约定启封 2026-12-07、来自 3 天前的你）与衬线信正文，原「只有 7 张、缺这三张、README 清单漂移」的判断不成立。仍存在的缺口：已提交的 `detail-1..3.jpg` 与宽/方海报仍只合成前七张，经目检 `detail-2.jpg` 仍是普通傅雷《傅雷家书》阅读窗（含「三封公有领域名人书信」卖点卡），到期高潮尚未进入商店门面合成。
- 建议：把到期高潮（倒计时归零 → 仪式 banner → 衬线信）补成第 4 张 detail 或海报第二帧——三张证据帧已存在，用 `tools/make_poster.py` 增加合成位即可；若新增 detail，同步把 `store/README.md:80-94` 的「前七张」口径改为实际合成清单。这是「写给未来的自己」卖点最有情绪张力的闭环。

### P3-19 ｜方海报/图标与 R1001 三层图标体系的关系建议在评审记录中留痕（待核，很低）

- 现象：`store/icon-1024.jpg` 是带暖色背景与光晕的完整徽章图；包内启动器图标另有 PXRC-Package-R1001 三层 PNG/SDF（`store/README.md:37-46`）。本次只评审商店 JPG，未核验 `app/src/main/res/` 下三层红线下的小尺寸可读性（52dp 品牌砖中「灯」印已缩成红色小印，字形不可辨但作为印章可接受）。
- 建议：在真机/启动器列表尺寸（如 48dp）下目检三层图标与 `icon-1024.jpg` 的一致性；确认 layer_0 不透明 inscribed-circle 红线由 `tools/make_icon.py` 校验通过（README 称已验证）。

## 4. 五个升级点（按性价比排序）

1. **先做一次「右缘碰撞」专项修版并重拍，把 P1 三项清零。** 最小改动路径：调 `DeskScene.kt:39` 灯锚点与 `MainDeskScreen.kt:507-557` peek/fade 几何，使灯背结构避开第三卡文字与 CTA 碎片；统计标签换 Ink2 或提高统计卡 alpha；阅读器截图用 24–26sp 重拍。改后跑 `./gradlew :app:recordStoreScreens` 与 `tools/make_poster.py` 全量重生成，七张图 + 三张 detail + 海报逐张 100% 目检。这是当前唯一在主海报画框里也能被看到的硬伤，修完评分可到 13.5+。

2. **把灯光与启封动效变成商店视频/动图证据。** 代码已有完整动效资产：灯晕 2200ms 呼吸（`LampTokens.kt:169`、`DeskScene.kt:100-114`）、注视 1000ms 进度环（`LampTokens.kt:170`、`EnvelopeCard.kt:116-139,452-469`）、信封开 flap 450ms（`LampTokens.kt:168`）、卡片凝视 1.025/按压 0.965 弹簧。建议录一段 20–30s「注视信封一秒 → 蜡印开启 → 信纸独立窗口衬线展开 → 选日期封存未来信」的真机或高保真渲染短片，配 detail 动图；静态评审中氛围分已高，动效是把「安静空间写信」从画面变成体验的关键。

3. **补齐 PICO Space Pro 真机证据链，替换或并列 JVM 图。** 用 `store/README.md:105-112` 已留的 `make_poster.py --screenshot/--desk/--reader/--writing` override 管线，在真机捕获三窗口 2560×1440 原生截图与一段流程视频；重点核验玻璃材质/模糊、Augment 胶囊真实位置（offset -24dp/z 24）、字重回退、60dp 热区与双目畸变。物料中逐张标注来源（JVM 渲染 / 真机捕获），满足看板评审对「不得把离屏渲染写成实机」的红线（`docs/handoff/VISUAL_REVIEW.md` 共性问题 2）。

4. **扩充内容叙事与双语/季节证据，把最新功能放进门面。** 把 `2694ebe` 的未来信到期高潮做成 detail-4 或海报第二帧（倒计时 → 仪式 banner → 衬线信）；补春/夏主题截图与英文同构图全套；方海报升级为品牌标 + 三窗拼贴。现有 zh/en 对照只覆盖书桌一屏，阅读器/写信台尚无英文版物料，而 `LampCopy.kt` 已有完整英文串，截图测试也有 future-en 用例，边际成本低。

5. **把暖纸玻璃沉淀为可复用的 Compose 材质套件并加视觉回归门禁。** 以 `LampTokens.kt` 的 RimLight/FaceLight/四层 Glass alpha/暖影/字阶为基础，补上 backdrop 磨砂层（或场景预模糊）与对比度 token 断言；在 Roborazzi 测试中加入：七张基线图像素 diff、右缘碰撞区/统计卡采样对比度 ≥4.5、fontScale 1.3 与 reduceTransparency  opaque 态截图。这套资产可反哺看板内其他 PICO 作品，也让 uiux_r3 这类评审的问题在 CI 里被自动拦住。

## 5. 做得好、应保持的部分

- **品牌与氛围统一度高**：暖墙—蓝窗（冬）/琥珀窗（秋）—胡桃木桌—青铜灯—黏土蜡印构成完整的「灯下」世界；单一陶土强调色贯穿按钮、滑杆、数字、图标与海报，没有杂色。
- **玻璃合规的工程自觉强**：token 单一来源、无黑边规则写进注释与实现、primary 按钮刻意用深黏土 `#A84E2E` 保 5.2:1 文字对比（`LampTokens.kt:109-112`、`LampUi.kt:107-113`）、海报徽章同色修复到 5.44–5.45:1（`store/README.md:122-127` 记 5.44:1；本次用 `/tmp/lamp-crops/measure.py` 对 JPG 采样复核为 5.45）。
- **轮播自适应与渐隐方案是认真的工程修复**：卡片宽度按可用宽度推导保证任意支持尺寸两整卡 + 稳定 peek（`MainDeskScreen.kt:546-593`），DstIn 蒙版替代旧颜色洗边（`:595-650`），并保留 1040×640 / 1120×640 两档回归图。
- **排版有主张**：阅读器 Noto Serif SC 衬线正文 22sp/1.8、可调 18–34sp/1.5–2.2，标题随字号联动（`ReaderScreen.kt:281-330`）；海报中文巨标 + 黏土英文副标 + 三行说明 + 九枚卖点 chip 的层级清晰，正文采样对比 8.7:1。
- **物料生产线可复现、规格意识强**：尺寸/体积/格式与 `docs/VIBELAB_RULES.md` 对齐（`store/README.md:28-35`），脚本 + 测试 + 校验工具齐备，所有美术为仓库脚本原创生成，无第三方图片/IP 风险。

## 6. 证据边界与待核项

- 本评审的视觉结论来自提交的 PNG/JPG 静态物料与源码；`store/screens/real-*.png` 是 Robolectric NATIVE 图形下渲染的内部 Composable（渲染方式见 `StoreScreenScreenshotTest.kt:40-43`，宿主未渲染说明见 `:55-60`），不含 Spatial 宿主、真实窗口合成、双目与头显字体；像素对比度为脚本采样值，抗锯齿/JPEG 会带来约 ±0.3 比率误差。
- 标「待核」的条目：P2-8（真机玻璃材质与胶囊位置）、P2-9（扬声器钮真实热区）、P3-14（真机字重）、P3-19（R1001 三层图标小尺寸）、P3-13（春/夏主题实际画面）。
- 未核验项：APK 内资源与 `tools/vibelab_check.py` 的包体/对齐结果、真机性能与动效流畅度、隐私政策与发行主体信息（本视觉评审不涉及；提交表单所需 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 由用户另行提供）。

## 7. 主要来源索引

- 被评审仓库：`~/Developer/Personal/lamp-letters-xr/`（本评审事实基线为提交 `2694ebe`「feat(reader): preview-due climax for future letters」，2026-12-04 13:24；核对代理复核时该仓库 HEAD 已前进到 `fe3549a`「fix(desk): coalesce envelope opens with a 600ms window」，2026-12-04 13:35，文中代码行号已按当前工作树逐条复核）；公开仓库 `https://github.com/Boulea7/lamp-letters-xr`（`gh` 核实 visibility=PUBLIC、网页 HTTP 200；URL 印于主海报页脚，见 `tools/make_poster.py:333,383`）。
- 物料说明与规格：`~/Developer/Personal/lamp-letters-xr/store/README.md`；海报脚本 `~/Developer/Personal/lamp-letters-xr/tools/make_poster.py:336-394`。
- 设计规范：`~/Developer/Personal/pico-design-lab/glass/v1/README.md`（白瓷液态玻璃 v1：无黑边、rim 渐变、模糊分层、60dp 目标、WCAG 指标）。
- 看板历史评审：`docs/handoff/VISUAL_REVIEW.md`、`docs/handoff/CLAUDE_LANE_LESSONS.md:27`（本输出仓库内相对路径）。
- 本评审的放大裁切与采样脚本为临时分析产物（`/tmp/lamp-crops/`），未写入被评审仓库或看板仓库的其他位置。
