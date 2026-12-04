# SpatialFiles（空间文件柜）UI/UX 视觉评审 · uiux_r3 · 白色液态玻璃专题

- 评审日期：2026-12-04
- 评审对象：`~/Developer/Personal/spatialfiles-xr`（公开仓库 `https://github.com/Boulea7/spatialfiles-xr`，包名 `io.github.boulea7.spatialfiles`，v1.0.0）
- 评审素材：`store/screens/real-*.png` 共 24 张（Roborazzi + Robolectric 渲染生产 Compose）、`store/poster-2560x1440.jpg`、`store/square-poster-1024.jpg`、`store/detail-1.jpg`～`detail-4.jpg`、`store/icon-1024.jpg`
- 评审方式：用 Read 逐张打开 11 张关键 real PNG（cabinet 网格/列表、empty、error、first-run、settings 底部与 display、gazedrop-inbox、preview-image、info-dialog、transfers、settings-display）及全部海报/详情/图标；对裁切与可疑残影用 Pillow 裁剪、像素采样核验；对照作品仓 `docs/SPEC.md` 设计基调、`app/src/main/kotlin/io/github/boulea7/spatialfiles/tokens/SpatialTokens.kt` 令牌、`tools/make_poster.py` 素材映射与看板仓 `docs/handoff/VISUAL_REVIEW.md` 的白色玻璃共性口径。
- 证据约定：结论后标注本机文件路径；静态图无法确认的根因标「待核」。本次未运行 app、未使用 adb、未做真机验证（任务约束）。

## 一、总体评分：11 / 15

| 评审视角（权重） | 得分 | 核心判断 |
| --- | ---: | --- |
| 白色液态玻璃合规性（4） | 3.0 | 令牌体系完整、冷白玻璃语言与 SPEC 基调逐条对应、无黑边；但 Compose 玻璃层只有高不透明填充+渐变描边+阴影，无背景模糊/折射，主窗 alpha 97%，全部商店图为纯色底 JVM 渲染，真机透视玻璃证据缺失 |
| 文件列表与缩略图密度与层次（4） | 2.5 | 网格/列表双视图、名称-元信息层次、面包屑、排序分段清晰；但列表末行与收件箱第 5 卡被底边裁切（其中一张已进 detail-4），W2 的 ZIP 树在出厂窗口尺寸下半行截断，单屏密度偏低 |
| 图标统一（3） | 2.5 | 三抽屉柜品牌 glyph 跨物料高度一致，来源/类型柔底线性砖体系成型；但文本/PDF/ZIP 用字母砖、ZIP 树内所有类型共用一个文档 glyph，两个设置入口样式重复不一 |
| 错误态与空状态画面（4） | 3.0 | 空文件夹、读取错误、五态传输、文件信息弹窗质量高、文案可执行；但错误文案承诺「重新授权」却无该按钮、计数自相矛盾，状态矩阵（搜索无结果/授权失效/未插 U 盘）缺图 |
| **合计（15）** | **11.0** | **视觉完成度在本轮评审作品中属上游：体系化、双语、状态齐全、物料生产线可信；扣分集中在可见裁切/残影、少量组件语言不统一，以及离屏物料无法证明真机玻璃质感** |

一句话结论：**这是一套「工程纪律强于视觉收尾」的白色玻璃文件柜——设计令牌、状态语义和商店物料流水线都明显成熟，但有 2 处已进入上架详情图的裁切事故、1 处跨多张主图的不明残影，以及「JVM 白卡」与「真机液态玻璃」之间的证据缺口；修掉 P0 六项后可达 13/15 以上。**

## 二、做得好的地方（有证据）

1. **玻璃令牌体系自洽且可执行**：`SpatialTokens.kt` 定义 `GlassWindow=0xF8FFFFFF`（97% 冷白）、`GlassCard=0xCCFFFFFF`、`EdgeLight` 138° 白→透明→冷蓝渐变描边（注释明确「绝无黑边」）、`FaceLight` 左上柔光+右下冷蓝反弹、三层冷调阴影；圆角同心几何 32/22/20/18/16/14dp，`HitMin=60.dp`（`/Users/ln/Developer/Personal/spatialfiles-xr/app/src/main/kotlin/io/github/boulea7/spatialfiles/tokens/SpatialTokens.kt:42-128`）。与 `docs/SPEC.md:11` 的设计基调（高不透明冷白玻璃、同心圆角、冷蓝边缘光、禁止深灰实色描边、禁止 emoji 图标、热区 ≥60dp）逐条对应；`spatialGlassSurface` 修饰符统一所有面（同文件 240-261 行），并提供「降低透明度」实白分支。
2. **状态色语义克制统一**：在线绿（`OkInk #2F6B45`/柔底 `#E3F2E8`）、警告琥珀、危险砖红（`DangerInk #96392F`/柔底 `#F7E7E3`）、来源砖蓝/紫/绿（`SpatialTokens.kt:147-166`）。`real-transfers-zh.png` 一屏完整区分进行（蓝条+速度+取消 X）、完成（绿条+「传输完成」+绿勾）、上传（绿砖上箭头）、失败（红字+蓝圆重试）、排队（灰条+灰字）五态。
3. **空/错状态文案有指导性**：`real-empty-zh.png` 有类型图标砖、「这个文件夹是空的」标题、「可以新建文件夹，或通过复制/移动把文件整理到这里」解释、蓝色主 CTA、面包屑「下载 > 空文件夹」与「0 项」计数；`real-error-zh.png` 标题「无法读取这个文件夹」，说明列出「提供方不可用、授权失效或目录被移动」三类原因并给出重试指引。
4. **品牌图标母版统一**：三抽屉柜线性 glyph 在 `store/icon-1024.jpg`、所有 real 截图头部蓝方块、宽海报、方形海报、四张详情卡中完全一致；图标管线实现 PICO R1001 内切圆红线与卡片留白 ≥12% 校验（`store/README.md`「Regenerate the icon set」、`tools/make_icon.py --check`）。
5. **物料生产线可信、规格合规、标注诚实**：24 张 PNG 由生产 Composable + 确定性 fixture 渲染，测试断言文件存在、>30KB 与精确 IHDR 尺寸（`StoreScreenScreenshotTest.kt:465-485`）；海报/详情尺寸与字节符合 Vibe Lab 规格（看板仓 `docs/submission/spatialfiles-xr.md` 第 10 节实测表）；每张详情卡右上角有「真实界面 · JVM 渲染」蓝角标；5 张 SMB 预留截图被正确排除在 v1.0 海报/详情之外（`store/README.md`「SMB 截图用途说明」正文称 6 张，但 `store/screens/` 与 git 跟踪均只有 5 个 `real-smb-*.png`、对应 5 个 SMB 截图测试，README 计数待核）。
6. **双语与无障碍有同构证据**：`real-cabinet-en.png`/`real-settings-en.png` 与中文版同构图，UI 外壳全英文、用户文件名保留中文数据；语言按钮显示「目标语言」（中文界面显示地球+EN，英文界面显示地球+「中」，见 `real-cabinet-en.png` 右上）。设置含标准/大/特大字号、降低透明度、减弱动效、捏合触觉/确认音效开关，并有 `real-settings-display-zh.png`、`real-cabinet-opaque-large-zh.png`、`real-settings-opaque-zh.png`、`real-preview-image-opaque-zh.png` 成套降级画面。
7. **商店海报模板成熟**：宽海报（`poster-2560x1440.jpg`）左文右图——蓝色品牌胶囊、超大黑粗中文标题、蓝色英文词标、三行通俗说明、6 个白胶囊卖点、仓库页脚，右侧主界面带柔影相框与淡同心圆弧；方形海报（`square-poster-1024.jpg`）以大玻璃 squircle 托住图标；四张详情卡统一「黑粗中文标题 + 蓝色英文副题 + 灰色一句说明 + 右上蓝角标」节奏。

## 三、问题清单（20 条，按严重度排序）

严重度：高 = 已进入商店门面或属状态/合规硬伤；中 = 体系一致性与密度；低 = 范围外或打磨项。

### 高严重度

**1. detail-4 上架详情图中第 5 张收件箱卡片被窗口底边裁切（名实俱损）**
- 证据：`~/Developer/Personal/spatialfiles-xr/store/detail-4.jpg` 中部合成的 `real-gazedrop-inbox-zh.png` 里，第二行唯一卡片「GazeDrop-资料.zip」只露出图标砖、「…」和文件名，meta 行（ZIP · 大小）与卡片底部圆角被窗口边缘切掉；对 `store/screens/real-gazedrop-inbox-zh.png`（2240×1360）裁剪核验，该卡底边约在原图 y≈1260 处中断。
- 成因线索：首行「GazeDrop-照片-001.jpg」文件名换两行撑高首行卡片，第二行被下推；网格底部内边距不足且无渐隐/滚动提示。
- 影响：四张官方详情图之一带着半张残卡上架，正是 `docs/handoff/VISUAL_REVIEW.md` 共性问题 #8「构图与裁切事故」。
- 建议：卡片定高 + 文件名最多两行省略；网格底部留 ≥24dp 安全边；重渲染后逐张 100% 检查再合成 detail-4。

**2. 列表视图第 4 行副标题被底边半切**
- 证据：`store/screens/real-cabinet-list-zh.png` 末行「项目截图」的 meta「文件夹 · 2026年12月2日 05:40」只露出字头上半，行底圆角在窗口外（裁剪区 y=1120-1360 核验）。
- 影响：该 PNG 虽未被当前 detail 选用（`tools/make_poster.py:194-197` detail-1 首选 `real-preview-image-zh.png`），但它是列表密度的标准证据图，也反映出厂 W1（1120×680dp，`vibelab.yaml:95`）下列表首屏只能完整显示约 3.5 行。
- 建议：列表区底部加渐隐或滚动条提示；截图改用滚动后位置或缩短行高展示更多行。

**3. W2 的 ZIP 树在出厂窗口尺寸下半行截断，detail-3 用了加高的「专用干净场景」**
- 证据：`store/screens/real-preview-zip-zh.png`（1840×1560 = W2 920×780dp @2x，与 `vibelab.yaml:97` 一致）中，ZIP 树卡片底边右侧露出两个被切半的「预览/提取」按钮胶囊，对应行左侧文件名不可见；树区中部还有一块淡色幽灵圆角块与一个小白条（位置约原图 x=880-970、y=595-630）。而 `store/detail-3.jpg` 用的是 `real-preview-zip-tree-zh.png`（1840×2080 加高、不渲染传输卡），测试注释明确其目的是「默认展开的 12 个条目在加高窗口内完整排布、不截断半行」（`StoreScreenScreenshotTest.kt:277-289`）。
- 影响：营销详情展示的完整三层树在真实 W2 初始视口（树+工具栏+传输卡同屏）中需要滚动且首屏有半行残件；物料窗口尺寸与出厂窗口不一致，评委若对照真机/演示会发现落差。幽灵块根因待核（JVM 渲染残留或真实层叠问题）。
- 建议：W2 内 ZIP 树区独立滚动并给底部渐隐；传输卡改为紧凑条或可折叠；detail-3 增加一张与真实 920×780dp 同尺寸的滚动中段截图；排查幽灵块是否在真机复现。

**4. 选中来源行内存在不明浅白小条残影，跨 zh/en/列表与海报可见**
- 证据：`store/screens/real-cabinet-zh.png` 选中行「下载」标题与状态行之间有一个约 30×7px 的更浅圆角小条（像素采样：条内 `(228,234,255)`，行底 `(223,229,251)`，bbox 约 x=366-396、y=415-421）；`real-cabinet-en.png`「Downloads」行同位置、`real-cabinet-list-zh.png` 同行均有；缩小后在 `store/poster-2560x1440.jpg` 与 `store/detail-4.jpg` 的嵌入截图中仍可辨。对照 `real-cabinet-opaque-large-zh.png`（降低透明度+大字号）的选中行确无此条；但 `real-gazedrop-inbox-zh.png` 的选中 GazeDrop 行在同一相对位置存在同一残条（像素连通域为 200px、bbox x=367-395、y=584-590，条内同为 (228,234,255)），与 zh/en/list 选中行是同一瑕疵，也支撑 detail-4 嵌入图中的可见性。
- 代码核对：`SourceRow` 布局只有左侧 4dp 选中条、48dp 图标砖、标题 Text 与状态 Row（`CabinetScreen.kt:263-333`），没有对应小条元素；`spatialHoverEffect()` 来自 PICO Spatial SDK。
- 影响：旗舰主界面的选中态带着一个无法解释的瑕疵，且已随海报传播；若为 Roborazzi 渲染残留则不影响真机，若为 hover/focus 效果异常则影响交互观感——**待核**：重跑 `recordStoreScreens` 并在真机查看选中行。
- 建议：截图测试前清除交互态/动画首帧；对该区域做人工 100% 复核；真机确认后再决定是否需要向 PICO SDK 反馈。

**5. 错误态文案承诺「重新授权」，画面却只有「重试」；计数与错误状态矛盾**
- 证据：`store/screens/real-error-zh.png` 说明文字为「存储提供方暂时不可用、授权已失效或目录被移动；请重试或重新授权。」，但唯一动作按钮是蓝色「重试」（刷新图标），没有「重新授权」入口；同一画面排序栏右侧仍显示「11 项」，工具栏（搜索/视图/刷新/新建文件夹/排序）全部保持正常可用外观。
- 代码中已有授权失效状态条 `SourceBanners`（`CabinetScreen.kt:607` 起）与 `AUTHORIZATION_REQUIRED` 状态色（`CabinetScreen.kt:250,258`），但错误截图未接入该恢复路径。
- 影响：违反 `VISUAL_REVIEW.md` 共性问题 #10「失败必须有原因和恢复入口」；文案开出的动作在界面上不存在。
- 建议：错误态按原因给两个动作——「重试」与「重新授权」（触发 SAF 重选/持久权限恢复）；读取失败时计数显示「—」或 0，并禁用排序/新建等依赖列表数据的控件。

**6. 商店物料全部是纯色底 JVM 离屏渲染，无法证明「白色液态玻璃」在真机透视环境的表现**
- 证据：所有 MainHost/W2Host 都在 `Box.background(CaptureBackdrop)` 上渲染，`CaptureBackdrop = Color(0xFFE9F0FF)`（`StoreScreenScreenshotTest.kt:342,352,365,515`）；`store/README.md` 说明 Spatial 宿主窗口 `DefaultWindowContainer/WindowContainer`、触觉与音频 CompositionLocal 不在截图渲染范围。`spatialGlassSurface` 的材质实现是 `shadow + clip + 高不透明 fill + FaceLight 渐变 + 1dp EdgeLight 描边`，没有背景模糊或折射（`SpatialTokens.kt:240-261`）；主窗填充 `GlassWindow=0xF8FFFFFF`（alpha≈97%，`SpatialTokens.kt:100`）。看板仓申报稿亦自承「真机验证、soak 报告与演示视频尚未入库」（`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/spatialfiles-xr.md` 第 11 节）。
- 影响：评审视角的「白色液态玻璃合规性」在现有素材中只能验证到「冷白玻璃拟态 + 光边 + 柔影」的平面语言，验证不到 PICO OS 6 彩色透视房间上的通透/模糊/折射；海报里的 App 窗是近不透明白卡，与「液态玻璃」的公众预期有差距。角标「真实界面 · JVM 渲染」表述诚实，不构成越界宣传，但冲奖材料缺真机证据是硬缺口（对照 `VISUAL_REVIEW.md` 红线 #1）。
- 建议：提交前在 PICO Space Pro 补 W1/W2 同屏、玻璃面在复杂房间背景下的特写与 1-3 分钟实录；商店图保留 JVM 高清结构稿，另出一组真机截图并在文档中分开标注。

### 中严重度（体系一致性与密度层次）

**7. 设置页三层嵌套圆角描边，右缘出现多重同心框线，底部行被切**
- 证据：`real-settings-display-zh.png` 中「降低透明度/字号/减弱动效」包在一个分区大圆角容器内，每个设置行又各自是带 `spatialGlassSurface` 描边的卡片（`FilesSwitchRow`，`FilesKit.kt:281-300`；`SettingsScreen.kt:200` 起的分区容器）；画面右缘可同时看到外窗 rim、分区容器边、行卡边三条近似的浅蓝圆角线，底部「确认音效」行只露出图标砖与标题顶部（滚动截图 scrollPx=700，`StoreScreenScreenshotTest.kt:165,521`）。`real-settings-zh.png`（底部滚动位）右侧与右下同样有双层叠线。
- 影响：三层「白卡套白卡」且填充差极小（GlassCard 80% 白压在 97% 白窗上），描边却重复，视觉噪声集中在边缘；与主界面文件区「单层卡片」的干净节奏不一致。
- 建议：设置页只保留一层卡片语言——分区用标题+发丝线分组，行卡去描边改柔底/hover；或反过来去掉分区容器。重拍设置图时选能完整容纳首屏组的滚动位。

**8. 选中分段控件是「蓝渐变+发光」，主 CTA 却是纯蓝扁平，强调语言不统一**
- 证据：裁剪 `real-cabinet-zh.png` 排序选中段「名称」可见水平渐变（左约 `#6E8FFF` → 右 `#2E5BFF`）、一圈近白 rim 与蓝色柔影；`real-settings-display-zh.png` 的「标准」、`real-settings-opaque-zh.png` 的「简体中文」同一样式。而「新建文件夹」「选择文件夹」「完成」「重试」等主按钮均为纯 `AccentSurface #2E5BFF` 实色（`SpatialTokens.kt:141`）。
- 影响：同一品牌强调色存在「渐变发光选中态」与「扁平实色主按钮」两种确认语言；蓝色外发光在冷白背景上略显脏，也接近 `VISUAL_REVIEW.md` 共性问题 #3 提示的「外发光」倾向（虽程度轻）。
- 建议：二选一收敛——推荐选中段改用纯 Accent 实色+白字（与主 CTA 同族），或把渐变/发光固化为唯一「激活态」组件并让主按钮复用；令牌中补充分段选中专用色。

**9. 文件类型图标存在两套语言，字母砖有占位感**
- 证据：网格/收件箱视图用「柔底圆角砖 + 线性 glyph」：文件夹（蓝）、图片（紫）、视频（桃底红棕三角）、PDF（桃底砖内直接排「PDF」字母）、ZIP（米黄砖内排「ZIP」字母）、文本（浅绿砖内一个大写「T」），见 `real-cabinet-zh.png`、`real-gazedrop-inbox-zh.png`。但 ZIP 树内所有文件（csv/png/txt/pdf/mp4）统一使用灰色 `PicoIcons.Outlined.Article` 文档 glyph（`PreviewWindow.kt:532`，类型映射兜底在 `:593`），类型只能靠扩展名区分。
- 影响：同一文件类型在不同屏的图标不一致；「T」字母砖与全套原创线性图标（`icons/FilesIcons.kt`，SPEC 要求原创线性矢量）相比像未完成的类型图标；PDF/ZIP 字母砖在小尺寸（详情图缩小后）辨识度尚可但风格偏「文字块」。
- 建议：为文本/PDF/ZIP/视频/音频补统一线宽的类型 glyph（或把字母砖规范为同一字重/字距/底色语义的正式组件）；ZIP 树行按扩展名复用网格的类型砖或彩色小 glyph。

**10. 两个「设置」入口重复且视觉语言不同**
- 证据：左栏底部是蓝色齿轮线性图标 + 蓝色「设置」文字的无底色行（`RailActionRow`，`CabinetScreen.kt:230-237,351-359`）；顶栏右侧是深灰齿轮 glyph + `#F2F5FA` 灰底 60dp 圆角按钮（`FilesIconButton`，`CabinetScreen.kt:192-199`；`FilesKit.kt:191-218`）。同屏还有顶栏「地球+EN」灰底胶囊（`CabinetScreen.kt:182-191`），三个灰色铬件在白色头部排成一组，灰底接近禁用态观感。
- 影响：同一功能两个入口、两种颜色与容器；顶栏灰按钮与可点的主蓝按钮（新建文件夹）权重对比下，设置/语言显得像不可用控件。
- 建议：保留顶栏图标组作为全局铬件并统一为玻璃 pill/透明 hover 底（不要实灰），左栏底部设置改为与来源行同构的导航行或直接移除；语言按钮与齿轮按钮同尺寸同材质。

**11. 应用内头部常驻技术 slogan，SAF 缩写对普通用户不友好**
- 证据：每个主界面头部副标题为「原生空间文件管理 · SAF / USB / GazeDrop / 预览」（`CabinetHeader` 的 `copy.brandTagline`，`CabinetScreen.kt:174-180`；在全部 cabinet/info-dialog 截图中可见）。海报已改用通俗文案「在头显里直接管理本机与 U 盘文件……」（`poster-2560x1440.jpg`）。
- 影响：应用内每屏占用一行高对比次要文字，且「SAF」是 Android 存储框架缩写，目标用户（PICO 消费者）多数不懂；品牌名「空间文件柜」与图标已在头部，副标题信息重复。
- 建议：应用内副标题改为上下文实用信息（如当前来源+文件数、窗口提示）或直接移除；技术能力罗列留在商店文案与关于页。

**12. 网格单屏密度偏低，长文件名换行反过来制造裁切**
- 证据：W1 逻辑尺寸 1120×680dp（`vibelab.yaml:95`），`real-cabinet-zh.png` 网格首屏仅 4 列×2 行=8 张卡（共 11 项），第二行卡片已贴近窗口下沿；卡片内 48dp 图标砖 + 名称 + meta，卡高约 135dp，图标与文字间留白偏大。`real-gazedrop-inbox-zh.png` 中「GazeDrop-照片-001.jpg」换成两行，使首行卡变高、第二行 ZIP 卡被推到裁切位（与问题 1 同源）。
- 影响：XR 1 米视距下可读性好、热区充足（优点），但文件管理的单屏效率偏低；换行策略没有定高约束，导致密度随文件名长度波动并引发裁切。
- 建议：卡片名称固定两行高度或单行省略+tooltip；提供「紧凑/标准」密度（可与已有三档字号联动）；网格底部保留滚动缓冲。

**13. 列表行高宽松但缺少滚动提示，裁切处无渐隐**
- 证据：列表行最小高 72-76dp（`SpatialTokens.kt:55-56`；`SourceRow` min 76dp，`CabinetScreen.kt:266`），`real-cabinet-list-zh.png` 首屏完整行约 3.5 行；源栏与文件列表均用裸 `verticalScroll(rememberScrollState())`（`CabinetScreen.kt:214`；文件区列表同理），主源码中未见自定义滚动条组件；`docs/submission/spatialfiles-xr.md` 操作说明称可「拖拽列表或滚动条」，截图中未见滚动条——**待核**真机/系统是否提供滚动条。
- 影响：宽松行高利于凝视/捏合，但末行半切且无任何滚动 affordance 时，截图与首屏都像「内容被截断」。
- 建议：滚动区底部加 12-24dp 渐隐；评估加细滚动条（XR 下可凝视拖动）；截图补一张滚动中段。

### 中低严重度（状态矩阵、物料叙事与品牌收敛）

**14. 首启授权画面与侧边栏「全部已就绪」数据叙事矛盾**
- 证据：`store/screens/real-first-run-zh.png`（测试头注释定义为「first-run SAF authorization guide (no source selected)」，`StoreScreenScreenshotTest.kt:51,117`；fixture `firstRun()` 直接返回 `FileCabinetController()`，`StoreScreenFixtures.kt:69`）中央是「授权访问头显里的文件」引导与「选择文件夹 / 打开 GazeDrop 收件箱」，但左侧三源仍显示绿色「已就绪 · 20/5/8 个文件」、图标彩色。
- 影响：这张图若被当作首启体验证据，评委会看到「还没授权却已有 33 个文件且全部就绪」的状态穿帮；它目前未进四张详情图，但在 `screens/` 与评审材料中会被看到。
- 建议：首启截图使用空来源/未授权 fixture（文件数隐藏或为 0、状态为「待授权」琥珀色），与中央引导一致。

**15. 来源状态色体系完整，但门面截图只有「已就绪」一种状态**
- 证据：`CabinetScreen.kt:248-262` 已实现 READY（绿）、AUTHORIZATION_REQUIRED（琥珀）、UNPLUGGED（灰）、OFFLINE/UNAVAILABLE（红）、CREDENTIALS_UNAVAILABLE（琥珀）五种状态色；但 24 张 PNG 中所有来源行均为绿色就绪（含「U 盘 / 外接存储」），没有未插 U 盘、授权失效、离线的画面。
- 影响：状态层次的设计能力没有被视觉物料证明；评审视角的「层次」在来源导航上少了状态维度。
- 建议：补 2-3 张来源异常状态截图（U 盘未插入、SAF 授权失效带重授条），既可用于评审也可作为商店「可靠」叙事素材。

**16. 空/错状态矩阵覆盖不足：缺搜索无结果、授权失效、预览失败等画面**
- 证据：现有状态图仅 `real-empty-zh.png`（空文件夹）与 `real-error-zh.png`（目录读取失败）；搜索框支持即时过滤（`real-cabinet-zh.png` 占位「搜索当前文件夹的文件名」）但无「无匹配结果」截图；代码另有 ZIP 加密/不支持提示、PDF 渲染失败「用其他应用打开」（`docs/submission/spatialfiles-xr.md` 第 4-5 节）、授权失效 `SourceBanners`，均无对应 PNG。
- 影响：任务视角要求评审错误态与空状态画面，目前两类各一张，无法评估这些分支的视觉一致性。
- 建议：按状态机补「搜索 0 结果」「授权失效横幅」「加密 ZIP」「PDF 渲染失败」四张状态图，统一沿用现有「柔底图标砖+标题+说明+单一主动作」模板。

**17. 传输失败行缺失败原因，重试按钮形状与其他行操作不统一，「3 / 5」语义不明**
- 证据：`real-transfers-zh.png` 失败行「开题报告.pdf」仅有红字「复制 / 移动 · 失败」与 0% 灰条，右侧是蓝色实心圆角方重试钮（`FilesIconButton(tone=PRIMARY)`，60dp 尺寸在 @2x 下为 120×120px、16dp 圆角；像素实测蓝色填充 bbox x=1600-1719、y=675-794，角部扫描符合圆角方而非圆形）；其余进行中行是同尺寸浅灰圆角方 X 钮（`FilesIconButton(tone=SECONDARY)`）、完成行是绿色对勾。右上角计数「3 / 5」但列表实有 5 条任务（2 进行、1 完成、1 失败、1 排队）。
- 影响：申报材料称五态队列「失败分类给因」（`docs/submission/spatialfiles-xr.md` 第 4 节操作说明第 6 步），静态画面看不到原因；蓝色实心重试方钮与浅灰取消方钮虽同形同尺寸，但填充权重反差过大、在一排浅灰钮中过于突出；「3/5」是「非终态任务数/总数」（代码 `count { !it.isTerminal } / size`，`PreviewWindow.kt:830`），仍容易被误读为进度。
- 建议：失败行展开一行原因（如「目标空间不足 / 权限失效 / 同名冲突」）；重试钮保持与取消同尺寸圆角方钮，但改为浅蓝柔底+蓝色图标或统一的次级按钮样式以降低权重反差；计数改为「5 个任务」或标注「3 个未完成 / 共 5」。

**18. 详情卡标题承诺与画面内容不完全对应；PDF/图片卖点画面是占位 mock**
- 证据：`detail-1.jpg` 标题「文件柜主窗 + 独立预览窗 · 传输状态实时可见」，画面只有 W2 预览/传输窗（来源候选 `real-preview-image-zh.png`，`make_poster.py:192-197`），没有 W1 主窗；`detail-2.jpg` 的 PDF 页面是深灰标题条+灰色线条 mock（`real-preview-pdf-zh.png`，JVM 下未走真实 PdfRenderer 位图），缩略图观感接近骨架屏；`detail-1.jpg` 的图片舞台中央是紫色大图占位 glyph 而非真实照片（`real-preview-image-zh.png`）。
- 影响：双窗同屏是该应用相对「手机文件管理器拉伸」的核心差异化（`docs/SPEC.md:9`），但四张详情图没有一张真正同屏展示 W1+W2；PDF/图片「直接看」的卖点在图里没有真实内容支撑。角标已标注 JVM 渲染，合规上诚实，营销说服力打折。
- 建议：用 `make_poster.py` 做一张 W1+W2 同屏合成卡（或真机双窗截图）作为 detail-1；PDF/图片改用带真实文档/照片位图的 fixture 渲染或真机截图；灰线 mock 至少换成带文字排版的仿真页面。

**19. v1.1 预留的 SMB 诊断屏出现跨产品「NetSight」按钮**
- 证据：`store/screens/real-smb-advice-zh.png` 底部有「用 NetSight 诊断」浅色按钮（与柔红底「重新测试」并列；后者为 `FilesTone.DANGER` 语义色，`SmbScreen.kt:505-510`）；测试注释明确该卡覆盖「标题/编号步骤/诊断详情/重试与 NetSight」（`StoreScreenScreenshotTest.kt:223-226`）。NetSight 是看板仓内另一款独立应用（`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/netsight.md`）。
- 影响：SMB 按 `docs/SPEC.md` §4.2 顺延 v1.1，5 张 SMB 图不进 v1.0 商店物料（`store/README.md` 说明；该 README 与看板申报稿均称 6 张，实际 `store/screens/` 仅 5 张，计数待核），故当前无商店风险；但 v1.1 发布时若保留该按钮，需明确是真实深链跳转还是占位，避免审核与用户困惑，也避免在 SpatialFiles 内为另一产品导流的口径问题。
- 建议：v1.1 前将按钮改为通用「网络诊断」（应用内诊断步骤）或接入经确认的跨应用跳转并在文案中说明。

**20. 品牌图标容器在三处物料中处理不一**
- 证据：`store/icon-1024.jpg` 是蓝色渐变 squircle（左浅右深）+ 近白细 rim + 投影，置于浅蓝径向满版底上；应用内头部图标是纯平 `AccentSurface #2E5BFF` 圆角方块 + 白色柜 glyph（`CabinetScreen.kt:158-166`，无渐变/描边/投影）；`square-poster-1024.jpg` 又在蓝色图标外额外绘制一个大尺寸奶白玻璃 squircle 托底。核心三抽屉 glyph 三处一致且识别度好，但图标容器有「渐变图标 / 扁平头标 / 海报玻璃托」三种处理。
- 影响：品牌在商店图标、应用内、海报三个第一触点的容器语言不收敛；PICO R1001 三层 3D 图标（`app/src/main/res/drawable/icon_3d_layer_{0,1,2}.png`）已有规范母版，商店 JPG 与它的关系在视觉上不直观。
- 建议：以 R1001 三层母版为唯一权威，导出商店 icon 与头标；海报中的玻璃托可保留为营销装饰，但应与图标层的玻璃卡形制（近方形 584×544、R120）一致。

## 四、5 个升级点（按投入产出排序）

1. **补真机玻璃证据与双轨物料（最高优先级，直接服务冲奖）**：在 PICO Space Pro（PICO OS 6）上录制 W1 主窗 + W2 预览窗同屏、白色玻璃面在彩色透视房间下的特写、以及「授权→浏览→GazeDrop 投件→预览→传输」60-90 秒实录；真机图与现有 JVM 高清结构稿分开标注。这是把「白色液态玻璃合规性」从 3.0 推向 4.0 的唯一途径，也补齐申报稿第 11 节自认的视频/真机缺口（依据：`docs/submission/spatialfiles-xr.md` §11；`docs/handoff/VISUAL_REVIEW.md` 红线 #1）。
2. **做一次「裁切与残影」专项收口**：统一滚动区安全区 + 底部渐隐 + 细滚动条；卡片名称定高、长文件名两行省略；W2 把 ZIP 树设为独立滚动区、传输卡改紧凑可折叠；重跑 `:app:recordStoreScreens` 后对 24 张 PNG 逐张 100% 检查，并对问题 4 的小条残影做重渲染/真机双验；修复后重新合成 poster 与 detail-1/3/4。预计可直接消掉问题 1-4、12-13。
3. **收敛一套组件语言**：选中分段与主按钮统一强调态（建议纯蓝实色为唯一激活语言，渐变发光仅用于品牌图标）；设置页改为单层卡片分组；顶栏铬件（语言/设置）统一为透明玻璃按钮并与左栏设置去重；把「T/PDF/ZIP」字母砖升级为统一线宽类型 glyph 或正式字母砖规范，ZIP 树按类型给图标。对应问题 7-10、20。
4. **补全状态矩阵并打通恢复闭环**：把错误文案里的「重新授权」做成真实按钮并复用 `SourceBanners`；新增搜索无结果、授权失效、U 盘未插入、加密 ZIP、PDF 渲染失败五张状态图，全部沿用现有「柔底图标砖 + 标题 + 说明 + 单一主动作」模板；传输失败行展示分类原因并统一重试按钮形制；错误态计数与工具栏联动。对应问题 5、15-17。
5. **升级商店叙事与无障碍展示**：detail-1 改为 W1+W2 同屏合成（双窗是核心差异化）；detail-2/1 的 PDF 灰线与图片占位换成真实内容位图或真机画面；新增第 5 张详情卡展示「三档字号 + 降低透明度 + 减弱动效」（素材已齐备：`real-settings-display-zh.png`、`real-cabinet-opaque-large-zh.png`、`real-settings-opaque-zh.png`）；宽海报可在卖点区补一枚「离线可用 · 无账号 · Apache-2.0」信任标签（现有 6 胶囊已含「只访问授权文件夹」，可替换或增加）。对应问题 18 与无障碍合规加分项。

## 五、评审方法与主要来源

- 图片证据（均用 Read 直接查看原图/合成图，并对关键缺陷做裁剪与像素核验）：
  - `/Users/ln/Developer/Personal/spatialfiles-xr/store/screens/real-cabinet-zh.png`、`real-cabinet-list-zh.png`、`real-cabinet-en.png`、`real-cabinet-opaque-large-zh.png`
  - `real-empty-zh.png`、`real-error-zh.png`、`real-first-run-zh.png`、`real-info-dialog-zh.png`
  - `real-gazedrop-inbox-zh.png`、`real-preview-image-zh.png`、`real-preview-pdf-zh.png`、`real-preview-zip-zh.png`、`real-preview-zip-tree-zh.png`、`real-transfers-zh.png`
  - `real-settings-zh.png`、`real-settings-display-zh.png`、`real-settings-opaque-zh.png`、`real-settings-en.png`、`real-smb-advice-zh.png`
  - `/Users/ln/Developer/Personal/spatialfiles-xr/store/poster-2560x1440.jpg`、`square-poster-1024.jpg`、`detail-1.jpg`～`detail-4.jpg`、`icon-1024.jpg`
- 代码与规范来源：
  - `/Users/ln/Developer/Personal/spatialfiles-xr/app/src/main/kotlin/io/github/boulea7/spatialfiles/tokens/SpatialTokens.kt`（颜色/圆角/热区/玻璃修饰符）
  - `.../ui/CabinetScreen.kt`（源导航行、头部、错误/横幅路由）、`.../ui/PreviewWindow.kt`（ZIP 树行与滚动）、`.../ui/FilesKit.kt`（玻璃表面、图标按钮、开关行、溢出按钮）、`.../ui/SettingsScreen.kt`
  - `/Users/ln/Developer/Personal/spatialfiles-xr/app/src/test/kotlin/io/github/boulea7/spatialfiles/screenshot/StoreScreenScreenshotTest.kt` 与 `StoreScreenFixtures.kt`（截图状态映射、尺寸、CaptureBackdrop、SMB NetSight 注释）
  - `/Users/ln/Developer/Personal/spatialfiles-xr/docs/SPEC.md`（设计基调与无障碍口径）、`/Users/ln/Developer/Personal/spatialfiles-xr/vibelab.yaml`（W1/W2 窗口尺寸）、`/Users/ln/Developer/Personal/spatialfiles-xr/store/README.md`（物料管线与 SMB 排除说明）、`/Users/ln/Developer/Personal/spatialfiles-xr/tools/make_poster.py`（详情图素材映射）
  - 看板仓参照：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/spatialfiles-xr.md`（申报事实与已知限制）、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/VISUAL_REVIEW.md`（白色玻璃共性问题口径）、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/design/GLASS_DESIGN_SYSTEM.md`（套件玻璃 v1 参照；SpatialFiles 采用自有冷蓝令牌族，不套用暖陶土色板）
- 未决项（标「待核」）：问题 4 残影的根因（Roborazzi/PICO hover 渲染残留还是真机缺陷）、问题 13 真机滚动条表现、问题 6 真机玻璃材质观感——均需在 PICO 设备或重渲染后确认。
- 本评审仅基于本机文件与已入库素材，未访问外部服务；不含发行主体、联系邮箱等用户私有信息（如需在对外材料中补充，使用 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位）。
