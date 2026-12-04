# WordSpace 视觉评审（uiux_r3）：白色液态玻璃合规性

- 评审对象：`~/Developer/Personal/wordspace-xr`（PICO Space Pro 空间背词应用，Kotlin + PICO Spatial Compose）
- 评审素材：`store/screens/real-*.png` 全部 12 张真实 Compose 渲染图（2240×1360 横帧 11 张、1040×1440 竖版看板 1 张）、`store/poster-2560x1440.jpg`、`store/detail-4.jpg`
- 设计基准：`~/Developer/Personal/pico-space-pro-kit-claude/docs/design/GLASS_DESIGN_SYSTEM.md`（白瓷液态玻璃 v1 系统规范：暖纸白+陶土，§2 令牌与 v1 `tokens.css` 同源，§5 为禁忌清单）、`~/Developer/Personal/pico-design-lab/glass/v1/README.md` 与 `shot-wide.png`（白瓷液态玻璃 v1 冠军终稿，WordSpace 令牌的直接来源，见 `wordspace-xr/app/src/main/kotlin/io/github/boulea7/wordspace/tokens/WordSpaceTokens.kt` 第 21–22 行注释）、`wordspace-xr/docs/SPEC.md` 第 13 节视觉契约
- 核查方法：逐张 Read 看图；用 Pillow 对 PNG 做像素采样、对比度核算、黑边扫描与局部裁切放大；用 grep/Read 定位对应源码与截图测试。所有结论均可由上述本机文件复核；无法从本机素材验证的项标注「待核」。
- 评审日期：2026-12-04

---

## 一、总体评分：12 / 15

**结论：合规度高、完成度好，距离「一眼惊艳的白色液态玻璃商店主视觉」还差一层材质表达与三处裁切修补。**

WordSpace 没有另起炉灶，而是把设计实验室评审冠军的「白瓷液态玻璃 v1」体系（暖奶白四层材质 + 1.5dp 渐变反光边 + 暖调三层阴影 + 单一陶土强调 + 暖近黑主 CTA）1:1 移植为 Compose 令牌与 `wsGlassSurface()`，并写入项目自己的 SPEC 13.3/13.4 契约。对照本次四条要求：

| 评审维度 | 得分 | 依据（可复核） |
| --- | --- | --- |
| 纯白液态玻璃 / 材质体系 | 3.5 / 4 | 令牌四层材质、`FaceLight` 打光、`EdgeLight` 1.5dp 反光渐变边、暖棕阴影均在 `WordSpaceTokens.kt:136-253,332-353` 落地；色板是 v1 刻意选择的暖奶油 `#FCFAF5` 而非中性纯白（`SPEC.md:990-1010` 说明「不用纯白压彩色透视」），属有据可依的流派选择；但 JVM 渲染帧无 backdrop 折射，玻璃「液态感」在图上偏弱（见问题 P1-3） |
| 无黑边红线 | 4 / 4 | 12 张 PNG 外框 70px 带近黑像素扫描计数均为 0；玻璃左缘采样 `(254,253,253)` 近白高光、右缘 `(226,216,198)` 暖反弹；全工程 border 仅用 `Hairline/RimHairline` 暖灰与 `EdgeLight` 渐变笔刷（grep `border(` 仅 6 处，无 `Color.Black` 描边），与 `GLASS_DESIGN_SYSTEM.md` 禁忌 1、v1 README 禁忌清单一致 |
| 打光与层次 | 2.5 / 4 | 单一左上光源在令牌层成立；但截图宿主背景是三段暖色渐变占位（`StoreScreenScreenshotTest.kt:489-496`），复杂折射背景缺失，打光在 2240px 帧上极克制；计数砖/列表行多为无边半透填充，实测砖面与窗面 RGB 差仅 2–6 级，层次主要靠字重字号，材质分层不够「看得见」；另有 3 帧内容被视口切半（P1-1/2、P2-5） |
| 排版、对比与图标 | 3.5 / 4 | 字阶契约完整（`SPEC.md:966-981`）；像素实测关键文字对比 5.3–14.8:1（见下表），中文断行未见避头尾违规；扣分在法律页窄列硬换行、卡背释义利用率、数字未用等宽、实心/线性图标混用 |
| 物料管线与可复现 | 2.5 / 3 | Roborazzi 真实 Compose 渲染 + IHDR 尺寸断言 + Pillow 合成管线成熟，seam 策略与帧映射在 `store/README.md`、`StoreScreenScreenshotTest.kt` 有详尽文档；扣分在日历/法律帧半字裁切、翻页中段帧进入 `store/screens/`、seam 魔数手工标定 |

**为什么不是更高分**：商店评审者看到的是 PNG/JPG 而非源码。在交付的真实渲染图里，「玻璃」更像「暖白纸张卡片」，液态折射、光边、悬浮阴影的辨识度明显弱于设计实验室 `glass/v1/shot-wide.png`（真实客厅背景上三窗玻璃的材质层次）；同时 `real-stats-calendar-zh.png`、`real-legal-apache-zh.png` 存在文字被切半的硬伤。这些都是 S/M 工作量可修复的问题，不涉及架构返工。

**为什么没有 P0**：核心红线（黑边、文字对比度、玻璃令牌一致性、热区契约）经像素与源码核查全部通过，未发现阻断上架或方向性错误；问题集中在物料帧裁切与材质表现力，最高严重度为 P1。

---

## 二、四条设计要求的逐项核查

### 2.1 「纯白液态玻璃」——体系忠实，色调为暖纸白流派

- WordSpace 的令牌与 `pico-design-lab/glass/v1/tokens.css` 同源：主窗 `GlassWindow = rgba(252,250,245,.86)`、强阅读面 `.94`、内卡 `.72`、铬件胶囊 `.62`，圆角同心阶 32/24/18/16/14/999，热区 60dp，均与 v1 规范数值一致（`WordSpaceTokens.kt:64,80-145`；对照 `pico-design-lab/glass/v1/tokens.css:53-54,149-155` 与 `docs/design/GLASS_DESIGN_SYSTEM.md` §2.3/2.6/2.8）。
- 经逐条核对来源，`docs/design/GLASS_DESIGN_SYSTEM.md` 本身就是白瓷液态玻璃 v1 流派的系统规范（首行标题为「PICO Space Pro 白色液态玻璃设计系统（Glass v1）」，§2 令牌对照 `pico-design-lab/glass/v1/tokens.css`，§5 禁忌清单第 8 条明确「禁止冷蓝玻璃基调」），与 WordSpace 令牌同源；评审口径中「中性纯白 `rgba(255,255,255,.58~.72)` + 系统蓝 `#0A84FF`」的 c-liquid 流派数值实际出自 `~/Developer/Personal/pico-design-lab/glass/c-liquid/README.md:18,40,103-114`，是与 v1 并列的另一支评审方案。v1 体系的设计理由是「纸白为阅读面，玻璃为材质层」（`docs/design/GLASS_DESIGN_SYSTEM.md:19` §1 原则 1）与「暖中性灰带奶油底，避免纯白在彩色透视画面上发飘」（`pico-design-lab/glass/v1/tokens.css:21` 注释）；`SPEC.md:1032` 记录了不做 Compose backdrop shader、折射交由 PICO 窗口系统材质（Manifest `materialbackground=1`）的工程决策。**判定：WordSpace 与本机设计基准 GLASS_DESIGN_SYSTEM.md（v1 暖纸白流派）执行一致，流派选择有据；若本次赛事/任务口径实际要求 c-liquid「中性纯白 + 冷调玻璃」，需在提交前与赛事视觉口径核对并评估换流派成本（待核）。**
- 关键限制：12 张 `real-*.png` 由 Robolectric JVM 渲染，宿主背景是测试自绘的暖色三段渐变（`StoreScreenScreenshotTest.kt:490-496`），`wsGlassSurface()` 只做阴影/填充/打光/光边，不含背景模糊或折射（`WordSpaceTokens.kt:347-352`）。因此截图只能证明「材质配方已正确绘制」，不能证明真机透视下的折射效果；真机玻璃表现本次按任务约束未运行 adb，**列为待核**。

### 2.2 「无黑边」——像素与源码双通过

- 像素扫描：12 张 PNG 最外 70px 边框带中近黑像素（RGB 均低于阈值）计数全部为 0；所有帧四角背景为暖米 `(244,239,228)`（即占位渐变顶端 `#F4EFE4`）。
- 玻璃窗缘采样（横帧 x=48 / x=2192，y=680）：左缘 `(254,253,253)` 为近白硬高光，右缘 `(226,216,198)` 为右下暖反弹，与 `EdgeLight` 停止序列（`WordSpaceTokens.kt:222-229`）方向一致。
- 源码 grep：`border(` 调用共 6 处，颜色分别为 `RimHairline`（暖灰 `rgba(94,82,64,.22)`）、`Hairline`（`.14`）或 `EdgeLight` 渐变笔刷；未发现 `Color.Black`/`#000000` 描边。画面中的深色大面积元素（主 CTA、开关开态轨道、评级「良好」钮、柱状图、进度填充）都是**填充面**而非边框，符合 v1「墨面 = 已确认语言」。

### 2.3 「有打光」——令牌齐备，帧上可见度偏克制

- 打光三层均有实现：`FaceLight` 左上白柔光（alpha .90→.10）+ 右下暖反弹 `rgba(255,240,219,.40)`（`WordSpaceTokens.kt:210-215`）；`EdgeLight` 1.5dp 138° 反光环；阴影为暖棕 tint `rgba(66,54,38,.30)` 的 Compose elevation 映射（同文件 245-253、348）。
- 目检与采样：主窗顶部确实比底部亮（`real-today-zh.png` 顶部 `(250,247,242)` vs 中部 `(248,245,238)`），学习卡底部有柔和接触影（`real-study-card-front-zh.png` 卡下缘可见暖灰投影），海报合成窗的 rim/阴影更强（`poster-2560x1440.jpg` 右侧窗口）。但在商店图常用的缩小尺寸下，1.5dp 光边与低 alpha 打光几乎不可见，玻璃「光感」主要靠海报脚本补绘的 `paint_screen_rims`（`tools/make_store_assets.py:382-404`）。

### 2.4 「层次清晰」——信息层级优秀，材质层级偏平

- 信息层级是本作品强项：每页一个暖墨主 CTA（今日「继续学习」88dp 高、22sp SemiBold；学习页「显示答案」），区块标题 22sp SemiBold，页面标题 34sp SemiBold，主词 44sp SemiBold（长词降级 36/30，`StudyScreen.kt:426-432`），辅助 15sp Medium；陶土仅用于「学习中」徽章、热力图、聚焦等小面积状态。
- 材质层级偏弱：`CountTile`（`TodayScreen.kt:303-310`）、`StatTile`（`StatsScreen.kt:189-203`）、`DeckRow`（`DecksScreen.kt:146-162`）均为 `GlassSurface`（72% 暖奶白）纯色填充、**无描边无阴影**；像素实测三计数砖底色 `(254,251,247)/(253,250,245)/(253,249,244)` 与窗面 `(250,247,242)` 色差仅 2–6/255。在扁平背景上这些砖近似「同色浮块」，边界依赖极弱的亮度差；而 `WsPanel` 又有 1dp `Hairline`（`ScreenScaffold.kt:192-195`）、次级按钮有 `RimHairline`（`UiKit.kt:122-126`），同一屏内框线语言不统一（详见问题 9）。

### 2.5 色彩对比估算（像素实测 + 令牌核算）

| 文字/图形对 | 对比度 | 判定 | 证据位置 |
| --- | --- | --- | --- |
| 主 CTA 奶白字 `#FBF7EF` on 暖墨 `#23201A` | 像素实测 14.8:1（令牌核算 15.2） | 远超 AAA | `real-today-zh.png` CTA 区采样；`WordSpaceTokens.kt:100,104` |
| 今日卡副文（glyph 均值 `(90,84,74)`）on 卡面 `(253,250,246)` | 7.2:1 | 通过 | `real-today-zh.png` 连续学习卡 |
| 错词「到期 3」红字（均值 `(154,64,54)`）on 砖面 | 6.3:1 | 通过 AA | `real-today-zh.png` 第三计数砖 |
| 评级「重来」`#96392F` on `#F7E5E0` | 5.9:1 | 通过 | `real-study-card-back-zh.png` 采样与令牌一致 |
| 评级「困难」`#7A4E0D` on `#F7ECD8` | 6.1:1 | 通过 | 同上 |
| 评级「简单」`#336349` on `#E7EDE1` | 5.8:1 | 通过 | 同上 |
| 「学习中」徽章 `#FFF8F2` on `#A84E2E`（ClayStrong） | 5.26:1 | 通过 AA | `real-decks-zh.png`；`UiKit.kt:58-61` 注释说明刻意不用 Clay 基色（基色仅约 4.0:1） |
| 弱文字 `#6B6354` on 纸白 `#FAF8F3` | 5.59:1 | 通过 AA | `WordSpaceTokens.kt:102`；`SPEC.md:1022-1026` |
| 陶土基色 `#C05F3C` on 纸白 | 约 4.0:1 | 仅可用于大字/装饰/热力 alpha，不可用于小字 | `WordSpaceTokens.kt:107` |

结论：对比工程是刻意做过的（语义文字全部使用加深 strong 档），未发现对比度不达标的正文；风险点仅在未来新增陶土小字时可能误用基色。

---

## 三、具体问题清单（共 18 条：P0 × 0，P1 × 4，P2 × 14）

> 位置中的源码路径均相对于 `~/Developer/Personal/wordspace-xr/`；画面名对应 `store/screens/` 下 PNG 或 `store/` 下 JPG。工作量：S ≈ 半天内（改常量/样式/重拍），M ≈ 1–3 天（组件/布局调整 + 回归），L ≈ 一周以上（新主题/真机能力）。

### P1-1 日历帧底部「未来 7 天到期预测」标题被滚动视口横向切半

- 位置：`store/screens/real-stats-calendar-zh.png` 底部（裁切放大见本次像素核查）；组件 `StatsScreen.kt:149-159`（`statsForecast7` 面板，标题在 `StatsScreen.kt:150`）；截图接缝 `app/src/test/kotlin/io/github/boulea7/wordspace/screenshot/StoreScreenScreenshotTest.kt:229-242,471`（`CALENDAR_SEAM_DP = 670.dp`）。
- 问题：接缝把日历面板（标题 + 126 格 + 图例）完整停入视口，但下一张预测卡的 22sp 粗体标题「未来 7 天到期预测」恰好被 428dp 滚动视口下沿切成上半字，在 2240×1360 商店帧里是明显的「文字被砍」瑕疵；同类手法在今日帧刻意切的是灰色估算行且帧尾落在完整 CTA 上（`StoreScreenScreenshotTest.kt:89-94` 注释），日历帧没有同等处理。
- 建议：把 seam 回调约 40–80dp，让预测卡标题整体落在视口外（帧尾停在日历卡图例 + 留白），或在截图宿主滚动区底部加 24dp 渐隐遮罩；改后重跑 `:app:recordStoreScreens` 并 Read 复核。
- 工作量：S。

### P1-2 Apache 法律正文末行被卡片/滚动边界切半

- 位置：`store/screens/real-legal-apache-zh.png` 下部（最后一行 `outstanding shares, or (iii) beneficial ownership of such entity` 仅显示上半字形）；渲染处 `ui/LegalScreen.kt:146-157`（`Text(text, MetaSize=15sp, lineHeight=20.sp, TextSecondary)` 直接渲染 assets 全文）；截图用例 `StoreScreenScreenshotTest.kt:284-300`（无 initialScroll，停在 scroll 0）。
- 问题：Apache 全文约 11KB，首屏底部行被滚动容器硬切，商店截图中法律文本像被截断；法律页又是「开源合规」卖点的信任证据，半字裁切观感最差。
- 建议：截图用例对法律文档改用确定性滚动到「标题 + 首段完整」位置（给 `LegalScreen` 加 `initialScrollDp`  seam，与其他帧同机制），或在截图宿主把法律卡高度按内容首屏适配；产品内滚动本身正常，无需改产品逻辑。
- 工作量：S。

### P1-3 真实渲染帧的「液态玻璃」材质表现力不足，层次偏平

- 位置：全部 12 张 `store/screens/real-*.png`；宿主背景 `StoreScreenScreenshotTest.kt:362-398,489-496`（`WarmBackdropBrush` 三段暖色渐变）；材质实现 `tokens/WordSpaceTokens.kt:332-353`（无 backdrop blur/折射）；设计对照 `~/Developer/Personal/pico-design-lab/glass/v1/shot-wide.png`（真实客厅背景上三窗玻璃的折射、光边、暖影）与 `docs/design/GLASS_DESIGN_SYSTEM.md` §1 原则 1（第 19 行）的四层材质分工。
- 问题：玻璃的四大语言中，半透填充与渐变光边在源码里齐备，但截图背景是无细节的渐变，折射/色彩聚拢无从体现；1.5dp 光边与 `FaceLight` 在缩小到商店缩略图后几乎消失；内卡与窗面色差仅 2–6/255（本次像素采样）。结果是评审视角下这些图更像「暖白扁平卡片」而非「白色液态玻璃」，与任务要求的核心卖点存在感知差距。`SPEC.md:1032` 已说明真机折射依赖 PICO 窗口材质，但 JVM 帧与海报合成无法证明这一点（真机效果待核）。
- 建议：①截图宿主背景换成高色彩复杂度场景（复用 `pico-design-lab/glass/v1/room.jpg` 或 c-liquid 的内联 SVG 客厅，或放入授权 HDRI），让半透玻璃产生可辨的折射对比；②给 `CountTile/StatTile/DeckRow` 补 1dp `Hairline` 或极轻接触影（与问题 9 合并）；③用真机或 PICO 模拟器补拍/录屏一段面板悬浮画面，作为商店视频或详情图，并在评审记录中关闭「待核」项。
- 工作量：M（背景宿主 + 重拍 + 卡片材质微调；真机拍摄另计）。

### P1-4 翻页中段帧是动画变形状态，却放在商店截图目录

- 位置：`store/screens/real-study-card-flip-zh.png`（0.38 进度、外旋转 68.4° 的确定性中段帧）；生成逻辑 `StoreScreenScreenshotTest.kt:191-212,479-480`（`FLIP_PERSPECTIVE_PROGRESS = 0.38f`，注释说明「前后卡栈同框；两张背景层是空白玻璃面」）；画面中主卡横向压缩、「state」字形被透视压扁，左右两张空白玻璃卡与左卡面斜向条纹明显。
- 问题：作为动画调试/测试证据它有价值，但 `store/screens/` 是商店物料源目录（`store/README.md` 称其为「committed real-UI source」），若被误上传或被工作流取作评审/详情素材，会被读成渲染错误；该帧目前未被 `tools/make_store_assets.py` 的七帧映射使用（`store/README.md` 合成映射表只取 front/back  settled 帧），风险可控但目录语义不清。
- 建议：把该 PNG 移到 `app/build/store-screens/` 或测试资源说明目录（测试断言输出路径可保留），`store/screens/` 只留可对外的稳定帧；若想利用翻页叙事，重拍 0.5 换面边界或导出 320ms 翻页 GIF/短视频用于商店视频。
- 工作量：S。

### P2-5 decks-top 帧第三词库行只剩空白圆角条，并已进入 detail-4 合成

- 位置：`store/screens/real-decks-top-zh.png` 底部（CET-6 行之下一条无文字的淡白圆角条）；`ui/DecksScreen.kt:146-162` `DeckRow`；接缝 `StoreScreenScreenshotTest.kt:141-157`（seam 0，注释「the third row only peeks」）；传播面 `store/detail-4.jpg`（「04 导入你自己的词表」详情图左侧屏框底部可见同一淡空条）。
- 问题：「露出下一行」本是滚动暗示，但露出的是卡片顶部空白条、没有任何文字，静态图中像未渲染完的空卡；detail-4 合成后该条位于胶囊后方，仍可辨认。
- 建议：seam 下移约 30–50dp 让第三行标题「日常高频 300 词」露出字形，或上移让第三行完全不出现；合成脚本对屏底加统一渐隐；重生成 detail-4。
- 工作量：S。

### P2-6 法律索引四个入口是居中描边按钮，与全站列表行语言不一致

- 位置：`store/screens/real-legal-index-zh.png`；`ui/LegalScreen.kt:72-105`（四个 `WsButton(tone=SECONDARY, fillMaxWidth)`，按钮文字居中）；对照词库行 `ui/DecksScreen.kt:146-175`（左对齐名称 + 副信息 + 右侧开关/状态）。
- 问题：许可条目是可导航列表，居中大按钮使「Apache License 2.0 · 应用代码」等长文本扫读效率低，且与应用内其他列表的左对齐节奏、72dp 行高、发丝分隔语言不统一；描边按钮的「控件感」也弱于「列表行」的导航语义。
- 建议：改为 `WsPanel` 内的左对齐导航行：许可名左对齐（16sp SemiBold）+ 右侧 `ArrowRight`/chevron 与许可类型小标签，行高 ≥72、行间 1dp `Hairline`，整行 60dp+ 热区。
- 工作量：M。

### P2-7 法律正文列宽过窄且保留资产硬换行

- 位置：`store/screens/real-legal-apache-zh.png`（正文行宽实测约 846px/2240，约占面板内容宽 42%，右侧大片空白）；`ui/LegalScreen.kt:151-155`；文本源 `app/src/main/assets/legal/apache-2.0.txt`（标准 Apache 文本自带约 72 列硬换行）。
- 问题：Compose `Text` 保留 `\n`，资产硬换行导致每行很短；在 1120dp 主窗里阅读列显得局促且偏左，与设置页说明段落的满宽排版节奏不一致；隐私政策为 Markdown（`legal/privacy.md`），未来直接渲染还会带 `#`/`*` 标记。
- 建议：加载后按段落合并硬换行（保留段落空行）再交给 `Text`；或给法律阅读列 `widthIn(max=680.dp)` 居中、行高 1.6；隐私政策需做最小 Markdown 渲染或转成纯文本排版。
- 工作量：S/M。

### P2-8 图标体系存在实心/线性与两套来源混用

- 位置：学习卡发音钮用 `PicoIcons.Filled.VolumeLoud`（`ui/StudyScreen.kt:449-457`，30dp 实心喇叭）；顶栏 Undo/Info/Computer 用 PICO outlined（`StudyScreen.kt:215,225`、`ui/ScreenScaffold.kt:60-71`）；Globe/Download/Close 为自绘 24dp、1.8–2dp 圆角线图标（`ui/components/WsIcons.kt:18-101`）；海报脚本另绘一套 Pillow 图标（`tools/make_store_assets.py:508-609`）。
- 问题：线宽与圆角端点在截图中大体协调，统一性尚可；但实心喇叭在全线图标界面中视觉重量突兀，自绘 Globe 与 PICO 图标集的笔画细节需逐一对齐；营销图里的手绘图标与应用内矢量图标也存在细微差异。
- 建议：发音钮改用 outlined 音量图标或自绘 2dp 线性喇叭；建立「图标清单 + 截图回归」（每个图标一张放大对照）；海报脚本优先从同一矢量路径栅格化。
- 工作量：M。

### P2-9 卡片边界语言不统一：无边填充砖 / 发丝面板 / 渐变光边窗三种并存

- 位置：无边砖 `ui/TodayScreen.kt:303-310`（CountTile）、`ui/StatsScreen.kt:189-203`（StatTile）、`ui/DecksScreen.kt:162`（DeckRow 仅 `background(GlassSurface)`）；发丝面板 `ui/ScreenScaffold.kt:175-195`（WsPanel 1dp Hairline）；描边次钮 `ui/components/UiKit.kt:122-126`（RimHairline）；光边承载面 `tokens/WordSpaceTokens.kt:332-353`。
- 问题：SPEC 13.4 第 2 条要求「一个视图层级只有一层玻璃承载面，内部卡片用更高不透明度/亮度差 + 发丝线区分」，但实际部分内卡连发丝线都没有，在浅色帧上边界近乎消失（见 2.4 采样）；同一屏内有框与无框卡片混用，材质层级语言不稳定。
- 建议：在 `wsFlatCard` 增加 `border = Hairline` 可选参数（`UiKit.kt:246-251`），CountTile/StatTile/DeckRow 统一启用；或给这些砖加 `ShadowControl` 级极轻投影；保持「窗面才有渐变反光环」的纪律不变。
- 工作量：S/M。

### P2-10 大数字未使用等宽数字，计数跳动时会位移

- 位置：`real-today-zh.png`（49/8/3，34sp SemiBold，`TodayScreen.kt:313-318`）、`real-stats-board-zh.png`（15/20/7、连续 7，`StatsScreen.kt:197`）；设计规范建议数字用 tabular-nums（`docs/design/GLASS_DESIGN_SYSTEM.md` §2.7 第 139 行；`pico-design-lab/glass/v1/glass.css:213` `.gk-num` 与 `tokens.css:164` 注释已落地）。
- 问题：背词应用的核心是每日变化的计数与百分比，比例数字非等宽会在数字位数变化时引起标签/布局微跳；当前截图静态看不出，但属于数据型界面的基础排版素养。
- 建议：所有统计数字 Text 加 `style = TextStyle(fontFeatureSettings = "tnum")`（或定义 `WsNumber` 样式令牌），进度百分比同步。
- 工作量：S。

### P2-11 竖版看板柱状图缺基线、今日高亮与数值

- 位置：`store/screens/real-stats-board-zh.png` 底部「连续天数」7 柱；组件 `ui/components/UiKit.kt:313-364` `MiniBarChart`（柱圆角 8dp 全圆角、同色 `ChartFill=Ink1`、无基线/数值/今日标记）；调用 `ui/StatsScreen.kt` 与 `StatsBoardWindow.kt`。
- 问题：7 根暖墨柱高低节奏可读，但全圆角柱没有基线锚点、无柱顶数值，最右「五」（今日，夹具日期 2026-12-04 为周五）与其他柱同色，缺少「今天」的视觉焦点；与热力图的陶土色阶也没有呼应。
- 建议：加 1dp `Hairline` 基线；今日柱用 `Clay/ClayStrong`，其余保持暖墨；可选柱顶数值（12–13sp Ink3）；竖板 520dp 宽放得下。
- 工作量：S/M。

### P2-12 热力图 0 档空格与卡面区分过弱

- 位置：`store/screens/real-stats-calendar-zh.png` 中部 18×7 陶土热力图与底部图例；组件 `ui/components/StudyCalendarHeatmap.kt:180-207`（0 档 `ChartTrack #E6E1D8`，四档陶土 alpha 0.22/0.42/0.64/0.95，格圆角 4dp、缝 3dp）。
- 问题：五档色阶与品牌高度统一、月份/星期刻度（仅标一三五）处理专业；但无记录格 `#E6E1D8` 与卡面 `#FDFAF5` 明度差很小，像素采样浅格区域接近卡面色，缩略图中大片「空格」边界含糊，图例第一块也几乎融进背景。
- 建议：0 档改用略深暖灰（如 `#E3DDD1`）或给每格 1dp `Hairline` 描边；图例首块同步；未来加点击某日详情时再补选中态。
- 工作量：S。

### P2-13 底部状态胶囊跨压主窗下沿，真机几何待核

- 位置：`real-today-zh.png`、`real-today-en.png`、`real-decks-zh.png`、`real-settings-export-zh.png` 底部居中胶囊；截图宿主 `StoreScreenScreenshotTest.kt:387-395`（`Alignment.BottomCenter` + `padding(bottom=12.dp)` 于整帧）；胶囊本体 `ui/WordSpaceRoot.kt:90-130`（`StatusCapsuleContent`，内含 60dp 最小热区 ghost 语言钮，胶囊视觉高约 80dp）。
- 问题：主窗玻璃在帧内缩 24dp（下沿 y≈1312/1360），胶囊底距帧底 24px、自身高约 160px，约一半高度越过主窗下沿、压在暖色背景与窗口圆角上；静态帧里胶囊像「挂」在窗口边缘。生产路径胶囊由 Spatial `Augment` 托管（`WordSpaceRoot.kt:132-136` 注释），真机锚点与截图宿主是否一致无法从本机确认（待核）。
- 建议：截图宿主按真机 Augment 几何摆放（或把胶囊收进窗口底部安全区）；真机验收时核对胶囊与窗口底边的间距、阴影与遮挡；产品侧已有「学习会话隐藏语言钮」的层级处理（`WordSpaceRoot.kt:113-128`），保持。
- 工作量：S（截图对齐）/ 真机核对另计。

### P2-14 设置页导出说明文案归属错位

- 位置：`store/screens/real-settings-export-zh.png`「数据与隐私」卡；`ui/SettingsScreen.kt`（卡片顺序：离线说明 →「导入词表」描边钮 →「通过系统文件选择器保存……CSV 列：word, phonetic…」长段 →「导出学习数据（CSV）」主钮 →「导出进度 JSON」次钮）。
- 问题：长段说明内容讲的是导出保存位置与列格式，却夹在导入按钮与导出按钮之间，视觉上像「导入词表」的说明；导入功能本身（CSV/TSV/Anki、编码识别）在词库页有一句 hint（`real-decks-top-zh.png`），设置卡内反而没有导入说明。
- 建议：把长段拆成两段——导入按钮下接一句导入格式说明，导出按钮组上方接「保存位置 + CSV/JSON 字段」说明；或用两个子卡（导入 / 导出）分组。
- 工作量：S。

### P2-15 学习卡背面释义排版未利用 760dp 卡宽

- 位置：`store/screens/real-study-card-back-zh.png`（settled 答案帧：`state /steit/`、`n.` 小 chip、「州；状态；情形」单行左置，卡内右侧约 40% 空白）；渲染 `ui/StudyScreen.kt:506-522`（`HeroMeaningSize=28sp`、`CardWordSize=19sp`）。
- 问题：正面主词居中、仪式感强；背面信息密度低且多义项用全角分号连在一行，长释义（如多词性、多义项）在 28sp 下容易溢出或被迫缩小；`n.` 词性 chip 与释义的对齐关系较弱。
- 建议：释义改为义项列表（序号/圆点 + 分行，行高 1.5），词性 chip 与首义项对齐；卡宽充裕时可左栏词性/音标、右栏义项；为超长释义降级到 24sp 并保证不裁切（SPEC 13.2 禁止固定高度裁文字）。
- 工作量：M。

### P2-16 截图接缝靠手工 dp 魔数标定，文案变动会再次错位

- 位置：`app/src/test/kotlin/io/github/boulea7/wordspace/screenshot/StoreScreenScreenshotTest.kt:462-477`（`ZH_TODAY_SEAM_DP=36`、`EN_TODAY_SEAM_DP=20`、`DECKS_ALL_ROWS_SEAM_DP=75`、`CALENDAR_SEAM_DP=670`、`SETTINGS_EXPORT_SEAM_DP=1105`，注释多次出现「由渲染 PNG 几何标定/微调」）；`store/README.md` 帧说明。
- 问题：这套 seam 是本次物料能成帧的关键，但与文案长度、字阶、字体度量强耦合；双语文案键表（`store/README.md:159` 记载 263 键；本次核对当前 `i18n/WordSpaceStrings.kt` 接口及中英两实现各有 282 个 `val` 成员，README 计数滞后于源码）任何增改都可能让「完整元素」边界漂移，且当前日历/法律帧已经出现切半（P1-1/2），说明固定偏移不能保证不切内容。
- 建议：为截图测试增加「关键元素完整可见」断言（如目标 CTA/卡片的 bounds 落在滚动视口内、且视口底边不穿过文字行）；长期改为按锚点元素滚动（`bringIntoView`）或截图宿主自适应内容高度；把 seam 标定步骤写进 `store/README.md` 的重拍清单。
- 工作量：M。

### P2-17 海报营销字重/徽章取值与应用令牌存在两套语言

- 位置：`store/poster-2560x1440.jpg` 主标题「空间单词卡」（脚本 `tools/make_store_assets.py:807` `font(172, 700)`）、英文 WordSpace（同文件 `:808` `font(102, 700)` CLAY）、参赛徽章渐变（`:95-97,779` `CLAY_BADGE_TOP (181,87,53) → CLAY_STRONG`）；应用内页面标题为 34sp SemiBold(600)（`ScreenScaffold.kt:53-59`），Accent 徽章用 ClayStrong 实色（`UiKit.kt:104`）。
- 问题：营销物料使用更重字重与渐变徽章本身合理，且脚本已按对比度加深（README「Store-image polish rules」记录白字 ≥4.8:1）；但两套取值没有映射文档，后续详情图重绘或真机截图替换时容易出现色值/字重漂移。
- 建议：在 `store/README.md` 补一张「营销物料 ↔ 应用令牌」映射表（海报标题字重对应 Display/Hero、徽章色对应 ClayStrong 系）；脚本颜色常量已与令牌同源（`make_store_assets.py:82-98` 注释），保持单一来源注释即可。
- 工作量：S。

### P2-18 暖炭暗色玻璃只有令牌预留，无主题入口与渲染帧

- 位置：`tokens/WordSpaceTokens.kt:231-239`（`EdgeLightDark` 注释「WordSpace 当前只有浅色主题；无主题切换入口」）；设计基准 `pico-design-lab/glass/v1/tokens.css` 与 `docs/design/GLASS_DESIGN_SYSTEM.md` 暗色章节（深石墨/暖炭玻璃 + 提亮强调）。
- 问题：背词是高频夜间场景，v1 体系已备好暗色材质配方而应用未实现；商店 6 张详情图与海报全为浅色，缺少「夜间学习」叙事与无障碍高对比档位之外的主题选择。此条不影响本次浅色合规判定，列为产品/物料增强。
- 建议：设置页加「浅色 / 深色 / 跟随系统」分段（复用 v1 暗色令牌映射），补齐暗色截图帧与一张夜间场景详情图；注意 SPEC 当前只定义浅色，需同步更新 SPEC 13.3。
- 工作量：L。

### 问题统计与修复优先级建议

- P1 四项建议在提交商店前完成：P1-1、P1-2、P1-4、P2-5 都是「重拍/挪文件」级 S 工作量，可一次截图管线重跑闭环；P1-3 是本次评审的核心差距，建议至少完成「复杂背景宿主重拍 + 内卡发丝边」两件事，真机材质验证单列。
- P2 中 P2-9、P2-10、P2-12、P2-14 为 S 级令牌/样式微调，可与 P1 同批；P2-6/7/8/11/15/16 为 M 级，建议进入下一迭代；P2-18 为 L 级产品规划。
- 已确认的优点（不在问题清单）：无黑边红线全通过；关键文字对比全部达标且有刻意的加深色档；陶土单一强调纪律严格（徽章用 ClayStrong 而非基色）；双语文案与 seam 配对思路专业；截图测试用真实生产控制器/词库数据并断言尺寸，物料可复现；海报与 detail 合成的 CJK 按词换行、徽章对比度、发丝线 alpha 合成等历史坑已有修复记录（`store/README.md`「Store-image polish rules」）。

---

## 四、五个「一眼惊艳」的升级点

1. **把玻璃放回彩色房间，让液态材质被看见（对应 P1-3，工作量 M）。**
   用 `pico-design-lab/glass/v1/room.jpg` 或 c-liquid 套件的手工 SVG 客厅作为截图宿主背景（替换 `StoreScreenScreenshotTest.kt:490-496` 的渐变占位），重拍全部 real 帧与海报：86% 暖奶白玻璃压在暖黄客厅上，`EdgeLight` 反光环、`FaceLight` 左上柔光与三层暖影会像 `glass/v1/shot-wide.png` 一样产生折射层次。再补一段真机/模拟器面板悬浮录屏作为商店视频首帧——这是把「白色液态玻璃」从代码承诺变成评审第一眼证据的最高杠杆动作。

2. **把翻卡瞬间做成电影感高光素材（对应 P1-4/P2-15，工作量 S/M）。**
   现有 320ms Y 轴翻转 + 160ms 评级解锁（`WordSpaceTokens.kt:294-301`、`SPEC.md:242`）已是好底子。精修一个确定性「翻面高光帧」或 3 秒 GIF：半程换面时卡面边缘光扫过、背面义项与四个评级键以 60–90ms 错峰浮入，「良好」墨面主钮带轻微弹簧回弹与 1–4 数字徽章联动；同时把卡背义项改成编号分行排版。商店详情图中一张「翻卡 + 四档评级」的动态/高清帧会显著区别于普通背词应用。

3. **陶土学习足迹热力图升级为可交互「学习日历」（对应 P2-12，工作量 M）。**
   126 格五档陶土色阶 + 月份刻度 + 少/多图例已经是完整的视觉资产（`StudyCalendarHeatmap.kt`）。下一步加：点按某日展开当日评级构成（复用 `GradeDistributionBar`）、连续 7 天数字配克制的陶土弧环、今日格 2.2s 呼吸光环（v1 规范允许的唯一常驻脉冲）、与 520×720 竖版看板双向联动；并产出一张「18 周足迹」动态热力图详情图（格子按时间逐周点亮）。数据可视化的成长感是背词品类最有说服力的惊艳点。

4. **今日页重构为「今日学习路径」数据叙事（对应 P2-10/P2-11/P2-9，工作量 S/M）。**
   把 49 到期复习 / 8 今日新词 / 3 错词三砖从同色浮块升级为带语义线性小图标、tabular 大数字与微型趋势的玻璃砖；主 CTA 上方加一条「新词 12 → 复习 34 → 错词 3」的三段路径进度（与 `WsProgressBar` 同族、暖墨/陶土/砖红语义），让用户一眼看到 57 张的构成与去向；竖版看板柱状图加基线与今日陶土高亮。信息密度不变，但「专业数据产品」的质感会明显上一个台阶。

5. **补齐暖炭暗色模式与凝视液面光斑，让玻璃有生命（对应 P2-18，工作量 L）。**
   `WordSpaceTokens.kt:231-239` 已预留暗色反光边，`pico-design-lab/glass/v1` 有完整暖炭玻璃令牌（`rgba(34,31,25,.86)` 窗面、`#e0825c` 陶土提亮）。为夜间背词场景加「浅色/深色/跟随系统」分段并补暗色商店帧；进一步把 v1 的指针/凝视驱动 `--gx/--gy` 液面光斑（峰值白 .26、rAF 节流、减弱动效关闭）接到 PICO 眼动焦点事件，让视线落在面板上时玻璃有一道极淡反光跟随——这是 Liquid Glass 语言最「活」的部分，也是真机演示与商店视频的记忆点（眼动事件接入需真机验证，标待核）。

---

## 五、证据来源与复核入口

- 被评作品源码与物料：`~/Developer/Personal/wordspace-xr/`
  - 设计令牌与玻璃材质：`app/src/main/kotlin/io/github/boulea7/wordspace/tokens/WordSpaceTokens.kt`
  - 组件库/脚手架/图标：`app/src/main/kotlin/io/github/boulea7/wordspace/ui/components/UiKit.kt`、`ui/ScreenScaffold.kt`、`ui/components/WsIcons.kt`、`ui/components/StudyCalendarHeatmap.kt`
  - 页面：`ui/TodayScreen.kt`、`ui/DecksScreen.kt`、`ui/StudyScreen.kt`、`ui/StatsScreen.kt`、`ui/LegalScreen.kt`、`ui/SettingsScreen.kt`、`ui/WordSpaceRoot.kt`
  - 真实渲染与接缝：`app/src/test/kotlin/io/github/boulea7/wordspace/screenshot/StoreScreenScreenshotTest.kt`、`StoreScreenFixtures.kt`
  - 物料管线与帧映射：`store/README.md`、`tools/make_store_assets.py`
  - 项目视觉契约：`docs/SPEC.md` 第 13 节（939–1052 行）
  - 评审图像：`store/screens/real-*.png`（12 张全读）、`store/poster-2560x1440.jpg`、`store/detail-4.jpg`
- 设计基准：`~/Developer/Personal/pico-space-pro-kit-claude/docs/design/GLASS_DESIGN_SYSTEM.md`（白瓷液态玻璃 v1 系统规范，暖纸白+陶土，§5 禁忌清单）；`~/Developer/Personal/pico-design-lab/glass/v1/README.md`、`tokens.css`、`shot-wide.png`（白瓷液态玻璃 v1 终稿与验收帧）；`~/Developer/Personal/pico-design-lab/glass/c-liquid/README.md`（中性纯白 + `#0A84FF` 的 c-liquid 流派文档）
- 本次像素核查方法：Pillow 采样/对比度公式（WCAG 相对亮度）/黑边扫描/局部裁切；关键采样值已写入 §2.2、§2.5 与问题条目。临时分析脚本与裁剪图位于 `/tmp/ws_analyze.py`、`/tmp/ws_crops/`（仓库外，不影响交付仓库）。
- 待核项：①真机 PICO 窗口材质（`materialbackground=1`）下玻璃折射/模糊的实际表现；②底部状态胶囊在 Spatial Augment 宿主中的真实锚点几何；③赛事方对「纯白 vs 暖纸白」流派的口径；④暗色模式与凝视光斑均为建议项，当前应用未实现。

*本评审仅基于本机文件与已渲染图片；未运行 adb、未修改 wordspace-xr 仓库任何文件、未推送。*
