# 抽象名画馆 · 黄团修复师（Meme Museum: Blob Restorer）视觉评审 · uiux_r3

- 评审日期：2026-12-04
- 评审对象：`/Users/ln/Developer/Personal/meme-museum-xr`（PICO Space Pro / Vibe Lab 参赛作品；Web 核心 + Android Spatial WebView 宿主；仓库工作树干净，HEAD `e87deb4`）
- 评审视角：展厅氛围与画框层次；WebView 内界面与原生外壳的一致性；分享卡画面（比例、裁切）；中文排版
- 评审方法：用 Read 逐张打开 `store/` 下全部 10 张图（`detail-1.jpg`～`detail-7.jpg`、`poster-2560x1440.jpg`、`square-poster-1024.jpg`、`icon-1024.jpg`，均为 2560×1440 / 1024²），并 Read `docs/media/share-card-full.png`（实测 1080×1350）、`finale-share.png`、`collection-certs.png` 等 QA 截图；用 Pillow（vibelab-starter venv，PIL 13）对关键区域放大裁切、像素采样与 WCAG 对比度计算，裁切与脚本在 `/tmp/mm-review-crops/`；对照 `README.md`、`docs/GDD.md`、`web/style.css`、`web/share-card.mjs`、`web/scene.mjs`、`web/catalog.mjs`、`tools/make_poster.py`、`tools/paintings_processed.json` 与 `app/` Kotlin 宿主。未运行 app、未运行 adb、未推送、未修改作品仓任何文件。
- 证据约定：关键结论后标注本机文件路径与行号；像素比值受 JPEG 4:2:0 与抗锯齿影响，误差约 ±0.3；静态图无法确认的真机表现标「待核」。

## 0. 查看的素材（均为本机文件）

| 素材 | 尺寸 | 画面内容（据 `store/README.md:11-23` 与目检） |
| --- | --- | --- |
| `store/detail-1.jpg` | 2560×1440 | 标题卡：黄团 SVG、中英标题、开始修复、EN/设置/素材与许可、键鼠提示；背景为虚化环形画廊与两侧画框 |
| `store/detail-2.jpg` | 2560×1440 | 环形画廊：左 p6 维纳斯（金框）、右 p1 蒙娜丽莎（木框）、中央金质黄团徽章、HUD、黄团台词气泡、六站 dock 与引导黄团 |
| `store/detail-3.jpg` | 2560×1440 | p1 蒙娜丽莎找黄团：修复台白卡、5 标记、dwell 环/角框、引导箭头、台词气泡、「黄团到此一游」贴纸 |
| `store/detail-4.jpg` | 2560×1440 | p2 星月夜序列：5 个太阳黄团编号 1–5、淡路线、序号徽章 |
| `store/detail-5.jpg` | 2560×1440 | p3 呐喊 2×3 碎片拼图：淡影槽板、6 块托盘画片（含涂鸦层） |
| `store/detail-6.jpg` | 2560×1440 | p1 证书侧栏：证书卡、三星、画家/年份/日期/用时、三个动作；**侧栏压住底部 dock 第 6 站** |
| `store/detail-7.jpg` | 2560×1440 | 终章「首席修复师」弹窗 + 1080×1350 分享卡预览（18/18、7 秒、2026-12-04） |
| `store/poster-2560x1440.jpg` | 2560×1440 | 宽海报：青色赛事胶囊、超大中文标题（黑/青）、英文词标、说明段、4 枚卖点 chip、右侧 contain 相框（detail-3 画面）、「修复台 · 找黄团」胶囊、页脚 |
| `store/square-poster-1024.jpg` | 1024×1024 | 方海报：圆角方板托图标卡 + 两行中文大标题 + 英文词标 |
| `store/icon-1024.jpg` | 1024×1024 | R1001 圆底 + 青色玻璃卡 + 原创黄团（`tools/make_icon.py` 生成） |
| `docs/media/share-card-full.png` | 1080×1350 | 分享卡全尺寸真实渲染（canvas 导出母版） |
| `docs/media/collection-certs.png` | 1600×1000 | 收藏馆证书墙（六卡 + 全修复横幅）QA 截图 |

## 1. 总体评分：11 / 15

**结论：视觉体系成熟、品牌原创且高度自洽，是本轮 r3 评审中「美术方向与工程实现对齐度」最好的作品之一；但有两处已经进入商店门面的裁切/碰撞事故（detail-6  dock 被证书栏裁切、分享卡蒙娜丽莎被格子切头），以及一组中文小字对比度/字号问题和海报与应用之间的字体声音分裂。均为局部可修，不需要重做视觉体系；修掉 P1 两项并重拍 detail-6/detail-7（及分享卡母版）后可达 13/15。**

| 评审视角（权重） | 得分 | 核心判断 |
| --- | ---: | --- |
| 展厅氛围与画框层次（4） | 3.2 | 暖白盒子 + 金/木两种画框语义 + 白卡纸 + 铭牌 + 轨道射灯 + 水磨石地环 + 绿植 + 中央徽章，层次完整、情绪准确；修复台白卡叠在 3D 画框之前的「框中框」是亮点。扣分：铭牌副行仅约 6–9 CSS px 当量且偏淡、标题背景画偏软、个别标记贴边 |
| WebView 界面与原生外壳一致性（4） | 2.9 | 全部 UI 是同一份 Web 核心，玻璃令牌逐条对应 GDD §9.5（72/86% 白 + blur/saturate + 发丝边 + 内高光 + 柔影 + 28 圆角 + 60px 热区）；原生壳是全屏 WebView 且首屏底色 `#F6F1E7` 与墙色一致。扣分：证书栏与全局 dock 碰撞（真实布局 bug 进了 detail-6）、标题图仍是键鼠文案、HUD 与舞台控件重复、真机玻璃/字体回退待核 |
| 分享卡画面（比例、裁切）（4） | 2.6 | 1080×1350（4:5）规格正确、金双框 + 3×2 画格 + 18 星 + 数据行的版式成熟、黄团帽饰可爱；但六格统一横格用 cover 裁切，竖幅的蒙娜丽莎头顶被切（最具辨识度的主画），页脚对比约 3.3:1，截图时长「7 秒/1 秒」不真实 |
| 中文排版（3） | 2.3 | 衬线书名/标题 + 黑体 UI 的双轨层级正确，自托管宋体子集、三档字号、中英 233 键 parity、焦点环与高对比模式齐备；扣分：HUD 金星小字实测 2.83:1、铭牌副行过小过淡、海报大标题用黑体而应用标题用宋体、海报说明段「排顺/序」断行 |
| **合计（15）** | **11.0** | 建议先修 P1 两项 + 对比度/字号三项，重拍受影响详情图并补真机证据后冻结物料 |

评分口径：15 = 商店门面级无可见瑕疵、真机证据完整、排版全项达标；11 = 体系成熟、存在少量已进入门面的可见缺陷与证据缺口。本评分仅基于本机文件与图片；未做真机渲染比对。

## 2. 分视角核对（有证据）

### 2.1 展厅氛围与画框层次

- **色板与 GDD 基线逐条落地**：墙 `#F6F1E7`、面板白 72% 玻璃、主强调青 `#2E7D7B`、黄团黄 `#FFD23F`、金 `#C9A24B`、木 `#C9A876`、文字 `#2E2A24/#6B6256` 定义在 `web/config.mjs:24-32`，与 `docs/GDD.md:485-501` 色板一致；全部商店图中没有纯黑描边、高饱和紫蓝渐变或霓虹（符合 `docs/GDD.md:473` 禁令）。
- **画框有层次且按站分语义**：每站为「浅木/金挤出倒角框（ExtrudeGeometry + bevel，`web/scene.mjs:458-479`）+ 暖白卡纸衬边（`:452-456`）+ PD 画作 + 画布铭牌（`:540-544`）+ 顶部轨道射灯（`:556-559`）+ 地面圆环（`:547-553`）」。目录数据中 p1 蒙娜丽莎为木框 `#C9A876`（`web/catalog.mjs:31-32`）、p2 星月夜金框（`:60-61`）、p3 呐喊木框（`:88-89`）、p4 珍珠少女金框（`:110-111`）、p5 冲浪里木框（`:136-137`）、p6 维纳斯金框且 `grand:true`、画宽 1.8m（`:158-159`，对应 `docs/GDD.md:261`）。`detail-2.jpg` 左 p6 金框像素采样中位色约 (202,171,88)，与金框色经暖光/ACES 映射后吻合；右 p1 木框为更 muted 的暖 tan。
- **「框中框」是本作品最有记忆点的空间语言**：进入修复台后，白色玻璃舞台卡覆盖大部分 3D 画框，金色/木色框的顶梁与底角从卡后露出（`detail-3.jpg` 顶部 y≈120–150、`detail-4.jpg` 顶部与底部两角、`detail-5.jpg` 顶部），把「在画廊画前修画」的空间关系保留在 2D 面板里；舞台头部又重复画名/作者/年代，与 3D 铭牌形成远近两层。
- **氛围道具克制**：中央金色黄团徽章（`web/scene.mjs:129-163` 512² canvas 纹理）、两盆绿植、水磨石地面与白色地环、顶部金色轨道与棕色筒灯、漂浮尘埃（`scene.mjs:430-433`）在 `detail-2.jpg` 中共同构成「白天白盒子美术馆 + 暖光」的安静基调；黄团 3D rig 会在画框后探头（`scene.mjs:529-536`），商店图虽未抓到探头瞬间，但 detail-2 左下角引导黄团与中央徽章已建立角色在场感。
- **角色母版跨物料一致**：标题卡 SVG（`web/index.html:109-125`）、HUD 品牌小标（`index.html:29`）、台词气泡图标（`index.html:87`）、dock 引导指针（`web/guide.mjs:39-54`）、图标（`store/icon-1024.jpg`）、海报与分享卡（`web/share-card.mjs:98` 调 `drawBlob2D`）是同一套黄团几何（圆身、圆点眼、腮红、侧耳、弯天线、小礼帽），无第三方角色痕迹，符合任务与 GDD §8 的原创要求。

### 2.2 WebView 内界面与原生外壳的一致性

- **玻璃设计系统在 Web 侧完整实现且与 GDD §9.5 同构**：`.glass` 为 `rgba(255,255,255,.72)` + `backdrop-filter: blur(18px) saturate(1.25)` + 1px `rgba(46,42,36,.08)` 发丝边 + 内高光 + 柔影（`web/style.css:123-129`）；`.glass-panel` 为 86% 白 + blur(26px)（`:130-137`）；圆角令牌 28/20/16/999（`:44-46`）；命中区令牌 `--hit:60px`（`:47`），HUD 按钮 `min-width/min-height:var(--hit)`（`:200-216`），dock 按钮 62px 高（`:290-299`）。对 `detail-2.jpg` 的 EN 圆钮像素测量，视觉直径约 100–120 原图像素（1280 CSS @2x 下约 50–60 CSS px），与 60px 热区契约一致；`vibelab.yaml:60` 的 CDP 审计亦称全部可见控件 `getBoundingClientRect >= 60px`。
- **截图就是发货 UI 的真实渲染**：七张 detail 由 headless Chromium 在 1280×720 CSS、`deviceScaleFactor:2` 下 `Page.captureScreenshot` 得到精确 2560×1440（`store/README.md:103-109`），与原生面板规格 `1280x720 dp`（`app/src/main/kotlin/io/github/boulea7/mememuseum/MemeMuseumApp.kt:24-30`）同画幅；APK 构建时把同一份 `web/` 同步进 assets（`README.md:144-147`），不存在第二份 UI 副本。截图中标题卡、台词气泡、模态背景的模糊带可辨，说明 Chromium 的 backdrop-filter 在捕获中真实生效。
- **原生壳刻意零 chrome 且底色对齐**：`DefaultWindowContainer { MemeMuseumPanel() }` 内只有全屏 `MemeMuseumWebView`（`MemeMuseumApp.kt:55-62`）；WebView 首屏底色设为 `#F6F1E7` 暖墙色避免白闪（`MemeMuseumWebView.kt:164`）；安全策略（asset loader 单域名、禁 file/content、禁多窗口、无 INTERNET）与桥四方法在 README:155-185 与代码中一致。返回/菜单键映射 `window.__mmPause()`（`MemeMuseumApp.kt:38-42`）。
- **一致性缺口**：(a) 证书侧栏打开时全局 dock 不避让（见问题 1）；(b) 标题图操作提示是桌面键鼠文案（见问题 7）；(c) 商店物料全部为桌面 Chromium 渲染，PICO WebView 的模糊材质、宋体回退、控制器射线与震动未真机验收（`README.md:170-171,219-220` 自述），按看板 `docs/handoff/VISUAL_REVIEW.md:15` 红线，不能把桌面渲染写成实机效果。

### 2.3 分享卡画面（比例、裁切）

- **规格正确、版式成熟**：导出画布固定 1080×1350（4:5，`web/share-card.mjs:10-11`），符合手机分享竖图；暖纸渐变底 + 金色双框（外 10px `#C9A24B` @44  inset、内 3px 半透明 @68，`:83-95`）；戴帽庆祝黄团（`:98`）、青色 kicker 34px（`:104-105`）、64px 宋体标题（`:107-108`）、3×2 画格（格 270×190、间距 30/52，`:111`）、24px 画名（`:117-119`）、18 颗 52px 星（步长 48，`:124-132`）、`18 / 18`（`:133-135`）、用时日期（`:136-138`）、22px 页脚（`:141-143`）、两角小黄脸（`:146-152`）。`docs/media/share-card-full.png` 实测即 1080×1350，与代码布局一致；终章预览框用 `aspect-ratio:1080/1350` + `object-fit:contain` 整体缩放不裁切（`web/style.css:1240-1264`，对应提交 `f45821d` 的修复），`detail-7.jpg` 中整卡（含页脚与金框）完整可见。
- **核心缺陷在画格缩略图的 cover 裁切**（问题 2）：`drawCoverThumb` 用 `scale=Math.max(w/iw,h/ih)` 居中 cover（`web/share-card.mjs:54-73`），而六张缩略图原始比例来自 `tools/paintings_processed.json`：蒙娜丽莎 343×512（0.670 竖）、呐喊 405×512（0.791 竖）、珍珠少女 437×512（0.854 竖），星月夜 512×405、冲浪里 512×353、维纳斯 512×305 为横。竖画塞进 270×190（1.421 横格）时，蒙娜丽莎仅保留源图纵向约 26%–74% 区间，头顶与手部被切——在 `docs/media/share-card-full.png` 第一格与 `/tmp/mm-review-crops/card-row1.png` 中可直接看到蒙娜丽莎额头/发顶被格边切掉。
- **文案与数据口径**：画名用证书别名（「蒙娜丽莎的微笑」「星夜的漩涡」「呐喊的回声」「珍珠的光」「浪尖的归途」「维纳斯的海风」，`web/i18n.mjs:137-142`），与证书侧栏、证书墙一致；但截图数据为自动化速通，卡面「7 秒」、证书「1 秒」（问题 10）。

### 2.4 中文排版

- **字阶与字体策略符合 GDD §9.6**：UI 正文走 `PingFang SC/Noto Sans SC` 黑体栈（`web/style.css:70`），馆名、画名、证书名、终章称号、分享卡标题走 `"Noto Serif SC","Songti SC",serif`（`:183-184,368,588,1206,1238`；`share-card.mjs:107`）；自托管 253KB 宋体子集 woff2（`web/art/fonts/NotoSerifSC-subset.woff2`，`style.css:8-19`，子集脚本 `tools/subset_noto_serif.py`），在 macOS 无头捕获中标题呈清晰宋体衬线（`detail-1.jpg` 标题采样对比 14.6:1）。
- **可读性工程齐备**：三档文字缩放 1.0/1.15/1.3 作用于全部字号令牌（`style.css:49-69`，设置项 `index.html:204-211`）；焦点环 3px 青（`:88-91`）；高对比模式改用 Okabe-Ito 蓝并加粗标记（`:1300-1304,1443-1446`）；i18n 中英各 233 键 parity（`README.md:120`）；长作者串有 ellipsis 保护（`:187-190`）。
- **排版短板**：HUD 金星小字对比不足（问题 5）、铭牌副行过小过淡（问题 4）、分享卡页脚对比约 3.3:1（问题 6）、商店海报字体与应用宋体分裂且有断行/留白问题（问题 3、8）。

## 3. 问题清单（18 条，按严重度排序）

严重度：P1 = 已进入商店门面、提交前建议修复并重拍；P2 = 应打磨（可读性/一致性/文案/物料口径）；P3 = 锦上添花或待真机核验。

### P1-1 ｜ detail-6 证书侧栏压住底部六站 dock，第 6 站「维纳斯」被裁切（高）

- 现象：`store/detail-6.jpg` 中右侧证书面板（约原图 x≥1755、y≈110–1345）覆盖底部居中 dock 的右端；dock 第 6 站「维纳斯」只剩「维纳」两字与半个序号「6」，第三字「斯」与按钮右圆角被证书栏白底盖住（裁切 `/tmp/mm-review-crops/d6-dock-cert-overlap.png`；像素扫描 y=1260/1290 处 x≥1770 为证书栏白 (252,251,249)，x≤1740 为 dock 暖底，y=1320 处 x=1710–1740 仍有「维纳」深色字形 (48,41,31)）。
- 根因：证书栏 `.reward-panel` 为 `position:fixed; right:clamp(12px,2vw,28px); width:min(384px,...); z-index:60`（`web/style.css:1173-1181`），而全局 `.dock` 居中、`z-index:20`（`:279-288`）；打开证书时只给 `.puzzle-stage` 加了 `padding-right:clamp(408px,30vw,448px)`（`:1186`），dock 不在 stage 内、不随之避让。1280 CSS 宽下证书栏左缘约 x=870 CSS，dock 宽约 600 CSS、居中后右缘约 x=940 CSS，重叠约 60–70 CSS px，恰好切掉最右站。≤900px 断点证书栏改为底部抽屉且 `padding-right:10px`（`:1277-1282`），但商店捕获与目标面板都是 1280×720 横屏，命中该缺陷布局。
- 影响：detail-6 是七张详情图之一（`vibelab.yaml:50`），证书是「修复闭环」卖点主图；缩略图尺寸下「维纳」残字与面板压 dock 的层叠会被读作布局事故，正命中看板共性红线「构图与裁切事故」（`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/VISUAL_REVIEW.md:57` 第 8 条）。
- 建议：证书栏打开时让 dock 同步避让（给 `#station-dock` 加 `body.reward-open` 下的 `transform:translateX(-...)` 或右侧 margin，使 dock 中心左移到剩余区域），或在 1280×720 下把证书栏改为不覆盖 dock 的高度/位置（面板 `max-height` 已可滚动，可把 bottom 抬到 dock 之上），或证书打开时隐藏 dock（证书栏已有「修复下一幅/打开收藏面板/继续欣赏」出口）。修后用同一 CDP 管线重拍 detail-6 并对右下区域 100% 目检。

### P1-2 ｜ 分享卡六画格 cover 裁切，蒙娜丽莎头顶被切（高，分享卡主画面）

- 现象：`docs/media/share-card-full.png`（1080×1350 导出母版）第一格蒙娜丽莎横格中，画顶从额头/发顶处被切，双眼位于格内偏上；`/tmp/mm-review-crops/card-row1.png` 放大可见格边压过头发。同排呐喊、第二排珍珠少女的竖幅构图也被上下裁约 20%（珍珠头巾顶部贴格边）。该卡同时是 `store/detail-7.jpg` 终章弹窗的预览主体。
- 根因：`web/share-card.mjs:54-73` `drawCoverThumb` 用 `scale=Math.max(w/iw,h/ih)` 居中 cover；格尺寸 270×190（比例 1.421，`:111`），缩略图资产比例见 `tools/paintings_processed.json`：蒙娜丽莎 `mona-lisa-thumb.jpg` 343×512（0.670）、呐喊 405×512（0.791）、珍珠 437×512（0.854）。以蒙娜丽莎计，cover 缩放后图为 270×403，格内只显示纵向中间 190/403≈47%，对应源图约 y=136–376/512（26%–74%），头顶与手部各被切约 26%。
- 影响：分享卡是六幅名画修复成果的传播载体，最具辨识度的蒙娜丽莎以「断头」构图出现，直接削弱「名画馆」的专业感与分享意愿；且仓库刚在海报相框里修过同类 cover 裁切（`store/README.md:96-101` 记录 2026-12-04 contain 修复，旧 cover 曾把「蒙娜丽莎」切成「娜丽莎」），分享卡却仍保留 cover 策略，口径不一致。
- 建议：画格改 `contain` 完整显示 + 暖纸底（可用同图模糊 cover 作衬底，复用 `tools/make_poster.py:284-291` 的 `rounded_frame` 思路）；或把六格改为与画作比例兼容的版式（如统一竖格 270×330 的 2×3 或大小格 masonry）；若坚持横格 cover，对竖幅画用偏上焦点（`object-position/源图焦点` 偏头顶）并把裁切率控制在 ≤10%。修后重新导出 `share-card-full.png` 并重拍 detail-7。

### P1-3 ｜ 商店海报/方海报中文大标题用黑体，与游戏内宋体标题体系分裂（中-高，品牌一致性）

- 现象：`store/poster-2560x1440.jpg` 主标题「抽象名画馆 / 黄团修复师」与 `store/square-poster-1024.jpg` 两行中文标题均为粗黑无衬线（笔画等粗、方头）；而 `store/detail-1.jpg` 标题卡、detail-6 证书名、detail-7 终章称号与分享卡标题都是衬线宋体（粗细对比 + 三角衬线）。同一商店列表中，横幅海报与第 1 张详情图的馆名字形声音明显不同。
- 根因：海报脚本只捆绑 `tools/fonts/NotoSansSC-VF.ttf`（Noto Sans SC 可变字重，`tools/make_poster.py:75` 候选路径；`tools/fonts/` 下仅有该黑体与 OFL 文本），标题经 `fit_font(...,176/132,...)` 以 700 字重（Noto Sans SC 可变字重轴 Bold）绘制（`make_poster.py:427-430,514-517`）；应用侧标题字体栈首项为自托管 `"Noto Serif SC"` 子集（`web/style.css:13-19,368`），分享卡 canvas 亦请求 `"Noto Serif SC","Songti SC",serif`（`web/share-card.mjs:107`）。
- 影响：海报是商店推荐页第一杠杆（`docs/VIBELAB_RULES.md:338`），黑体大标题本身有力且与青色 chip 体系协调，但与应用内「博物馆衬线」品牌语言脱节；评委从海报点进 detail-1 会感到两套标题。属品牌收敛问题而非渲染错误。
- 建议：二选一——(a) 给海报管线增加 Noto Serif SC 全字重字体（OFL，可放入 `tools/fonts/` 或复用 `tools/subset_noto_serif.py` 的源），海报主标题改宋体 Black、英文词标保留粗 sans，形成「宋体馆名 + 黑体信息」的统一层级；(b) 明确把「营销黑体 / 应用宋体」定义为双声音品牌规范，并让海报标题的字重/字距与应用宋体标题在视觉权重上呼应。无论哪种，重生成 poster 与 square-poster 并跑 `tools/vibelab_check.py`。

### P2-4 ｜ 画廊铭牌副行（作者·年代）字号过小、对比偏弱（中，展厅可读性）

- 现象：`store/detail-2.jpg` 左铭牌「维纳斯的诞生」书名清晰（宋体约 32 原图像素字高），副行「桑德罗·波提切利 · 约 1485」明显发灰发虚（放大裁切 `/tmp/mm-review-crops/d2-nameplate-tight.png`）；右铭牌「列奥纳多·达·芬奇 · 约 1503–1519」同构。像素采样副行字形核心约 RGB(170–180)、铭牌底约 (222,221,218)，近似对比仅约 1.6–2.2:1（小字号 + ACES 色调映射 + JPEG/抗锯齿，采样为近似值，精确对比度待核）。
- 根因：铭牌是 three.js CanvasTexture，画布 640×160，书名 42px 宋体、副行仅 24px 黑体（`web/scene.mjs:100-122`），贴在 1.08m×0.27m 平面（`:541-543`）；按 detail-2 中铭牌屏宽约 490 原图像素/1.08m 换算，副行字高约 13–18 原图像素（≈6–9 CSS px 当量），低于 GDD §9.6 自定的 Caption 最小 14sp（`docs/GDD.md:542`）。材质为 `MeshBasicMaterial` + 透明贴图，经渲染器 ACES 色调映射与 sRGB 输出后，`#6B6256` 副色被提亮（`web/config.mjs:32`）。
- 影响：画廊主图（detail-2 是唯一展厅全景图）中铭牌信息在商店缩略图尺寸下基本不可读；头显面板内的实际角分辨率待真机核，但 2D 物料已暴露问题。舞台头部已有同样的作者年代行（detail-3 等清晰可读），信息不丢失，但「墙上铭牌」的博物馆真实感打折。
- 建议：铭牌纹理升到 1024×256（或 1280×320），副行字号提到 34–38px 并改用更深的 `#4A443C`；铭牌卡 alpha 从 0.94 提到 0.98 或给文字加极轻底色；必要时把平面加宽到 1.2m。改后重拍 detail-2 并在 25% 缩略尺寸下目检。

### P2-5 ｜ HUD「星星 0/18」金色小字实测对比约 2.83:1，低于 WCAG AA（中）

- 现象：`detail-2.jpg` 顶部进度胶囊第二行「星星 0/18」为金棕色小字；对该行像素采样，字形核心约 (188,138,47)、胶囊底约 (247,245,243)，WCAG 对比 **2.83:1**（`/tmp/mm-review-crops/measure.py`、`measure2.py`）。同行主信息「修复进度 0/6」深色采样对比 14.26:1。detail-3～7 顶部同一元素常驻（detail-6 为「星星 3/18」）。
- 根因：`.stars-text { color: var(--gold-deep); font-size: var(--fs-13); font-weight:600 }`（`web/style.css:197`；`--gold-deep:#C98A1B` 见 `:31`）；13px/600 属小字，按 GDD §9.6 引用的正文/辅助文字 ≥4.5:1 口径（`docs/GDD.md:546`）不达标；金色在白玻璃上本身对比有限，经截图色调/JPEG 后进一步降到 2.83。
- 影响：VR 中远距离 + 头显分辨率下，总星数是核心进度反馈之一；商店缩略图里该行只剩金色色块。星级在 dock 与证书上另有大号呈现，故不阻断游戏，但属可见的可读性硬伤。
- 建议：改用更深的金棕（如 `#8A5E12`，在白玻璃上约 5.5:1）或把该行提到 14–15px/700；也可在文字前加实心星标图形并把数字用 `--ink`。补一条截图对比度回归。

### P2-6 ｜ 分享卡页脚 22px 灰字对比约 3.3:1（中-低）

- 现象：`docs/media/share-card-full.png` 底部页脚「Meme Museum: Blob Restorer · MIT 代码 · 公有领域名画」为 22px `#8A7E6B`（`web/share-card.mjs:141-143`），落在卡片渐变下端 `#F3E8D2`（`:83-86`）上；按代码色值计算对比约 **3.3:1**，像素采样近似 3.17:1。该卡会被保存为 PNG 并在社交场景以手机宽度展示，页脚是许可/署名信息。
- 建议：页脚色加深到 `#6E6353`（对 `#F3E8D2` 按 WCAG 公式约 4.8:1）或字号提到 24–26px；也可把页脚移到内金框之外的底边留白并压在更浅的 `#FDF9F0` 上。画格下画名 24px/600 `#6B6256` 实测约 5.23:1，达标，无需改。

### P2-7 ｜ detail-1 标题图底部是纯桌面键鼠提示，与 PICO 目标平台文案不一致（中）

- 现象：`store/detail-1.jpg` 卡片最底行「鼠标移动=注视 · 单击=捏合 · 拖拽=环视 · 1–6 选站 · H 提示 · Esc 菜单」清晰入镜；该字符串在代码中无条件赋值给标题页（`web/app.mjs:186` 设 `title-keyboard` 文本），中文文案见 `web/i18n.mjs:203`、英文见 `:449`，没有按指针类型或宿主桥切换。
- 根因：作品目标是 PICO Space Pro 的 Spatial 面板 WebView（`MemeMuseumApp.kt:24-30`），原生侧只把返回/菜单键映射到 `__mmPause`（`MemeMuseumApp.kt:38-42`；`README.md:188-190`），桥不提供键盘；头显内主要输入是手柄射线/扳机（经指针事件）与菜单键。桌面键鼠提示对浏览器试玩准确，但作为商店第 1 张详情图（`vibelab.yaml:45` 注释「标题页」）会让头显用户预期错位。
- 建议：按 `matchMedia('(pointer: coarse)')` 或 `globalThis.MemeMuseumHost` 存在性切换一套手柄/触屏文案（如「射线移动=注视 · 扳机=确认 · 拖拽=环视 · 菜单键=暂停」），桌面保留现文案；重拍 detail-1 时使用宿主/触屏态文案，或在商店图中裁掉该行（不推荐，信息有用）。英文物料同步。

### P2-8 ｜ 宽海报文案与构图四处小瑕疵（中-低）

- 证据与现象（均在 `store/poster-2560x1440.jpg`，脚本 `tools/make_poster.py`）：
  1. 卖点 chip 第 4 枚为「60dp 热区」（`make_poster.py:444` 硬编码），这是工程验收术语（对应 `web/style.css:47` 与 `vibelab.yaml:60` 的 CDP 审计），与「六幅名画 · 三类谜题」「中英双语 ZH/EN」「全程离线 Offline」等玩家利益点并列，普通玩家不解其意。
  2. 说明段由 `wrap_cjk` 按宽度贪心换行（`make_poster.py:150-176`），默认文案「…找黄团、排顺序、拼碎片。…」（`:555-557`）在海报上断成「…找黄团、排顺 / 序、拼碎片。」，行首孤字「序」（裁切 `/tmp/mm-review-crops/p-title-copy.png`）。
  3. chip 换行逻辑在 `cx+cw>1180` 时回行（`:450-452`），前三枚占满第一行后「60dp 热区」单独占第二行（y≈992–1064），其下到页脚 y=1300（`:458-459`）之间左侧约 230px 高的空洞，左下象限失重。
  4. 画框下青色胶囊「修复台 · 找黄团」固定画在 `(1230,1110)-(1760,1180)`（`:470-472`），与画框 `frame_box=(1230,300,2420,1080)`（`:462`）左缘对齐，但胶囊宽仅 530、画框宽 1190，胶囊右侧约 660px 无呼应（裁切 `/tmp/mm-review-crops/p-caption.png`）。
- 建议：第 4 枚 chip 换成玩家向卖点（如「三档字号 · 键盘可通关」或「无账号 · 无联网」）；说明段在「排顺序」前手动加换行或把 `max_width` 从 1020 放宽到约 1080（左栏右界 1170，画框始于 1230）；chip 改 2×2 等宽网格或把四枚缩到一行；胶囊相对画框居中或右对齐到画框右缘。改后重生成海报。

### P2-9 ｜ 七张详情图全为中文，缺英文商店物料（中，发行覆盖）

- 现象：`store/detail-1..7.jpg` 全部是 zh-CN 捕获（目检 + `store/README.md:103-114` 捕获叙事为中文流程）；宽海报正文与 chip 为中文（仅标题/词标英文），方海报同样中文主标题。而游戏内 i18n 有完整 en-US（`web/i18n.mjs:255` 起，233 键 parity，`README.md:120`），可用 `?lang=en` 强制（`README.md:83-84`）。
- 影响：PICO 商店与 Space Program 赛事面向多语言用户；英文评委/用户在详情图中看不到英文界面证据，「中英双语」卖点只在海报 chip 与 README 中声明。
- 建议：用同一 CDP 管线加跑 `?lang=en` 的 7 张（至少 detail-1/2/3/6/7），作为 `detail-*_en.jpg` 或商店英文描述配图；海报脚本已支持 `--title/--title-en/--subtitle` 参数（`make_poster.py:549-559`），可出英文版宽海报。属增量物料，不阻塞中文提交。

### P2-10 ｜ 商店截图中的修复用时「1 秒 / 7 秒」不真实（中，卖点可信度）

- 现象：`store/detail-6.jpg` 证书「修复用时 1 秒」、`store/detail-7.jpg` 与 `docs/media/share-card-full.png` 分享卡「7 秒 · 2026年12月4日」、`docs/media/collection-certs.png` 六张证书均「修复用时 1 秒」。这些来自自动化驱动真实完成逻辑的捕获（`store/README.md:110-114` 说明 finale 由驱动六谜题完成、卡面读 18/18），数据链路诚实，但 GDD 预期每幅画时长 2.5–4 分钟、全流程约 18–22 分钟（`docs/GDD.md:287-294`）。
- 影响：商店门面里的用时数字会让玩家误判游戏体量（「1 秒修一幅」），也可能被评委视为截图造假感；日期 2026年12月4日 与评审/生成日期一致，无问题。
- 建议：捕获脚本在驱动完成前向存档注入合理的 `bestDurationMs/lastDurationMs`（如每幅 150–240 秒，分享卡累计约 12–15 分钟），或用调试钩子固定时钟；重拍 detail-6/7 与证书墙。若保留真实自动化数据，至少避免把「用时」行放进商店主图（证书卡可在截图时隐藏 meta 或换文案）。

### P2-11 ｜ 全局 HUD 与修复台头部控件/信息重复，1280×720 右上密度偏高（中-低）

- 现象：进入画站后，顶部全局 HUD 仍有「提示/地图/证书/EN/设置/暂停」六枚按钮（`web/index.html:42-66`），舞台卡头部又有进度点、「黄团 0/5」计数、舞台「提示」按钮与 X（`detail-3.jpg` 右上）；同一屏出现两个灯泡「提示」（全局钮约原图 (1555,83)、舞台钮约 (2176,269)），左上 HUD 身份胶囊的画名/作者与舞台头部标题/作者完全重复（`detail-3.jpg` 左上 vs 卡内头部）。
- 根因：HUD 常驻（`#hud` 仅在标题隐藏，`index.html:26`），舞台由 `puzzle-stage.mjs` 另建头部；两套提示都接同一 hint 动作。
- 影响：功能无误、热区达标，但视觉上右上区域控件堆叠（六枚 HUD + 舞台四控件），在头显面板远距离下增加认知负荷；重复的「提示」可能让用户不确定点哪个。
- 建议：`body.at-station` 时把全局 HUD 收敛为「品牌/画名 + 修复进度 + 暂停」，隐藏全局提示/地图/证书（舞台内已有提示与关闭，地图/证书可经暂停或 dock？注意 dock 无地图入口——可保留地图/证书但去掉重复提示）；或把舞台头部提示改为图标-only 并与全局提示做视觉层级区分。

### P2-12 ｜ detail-1 标题背景画廊偏软，锐度明显低于同场景玩法图（中-低，待核根因）

- 现象：`store/detail-1.jpg` 两侧背景画框（左维纳斯、右蒙娜丽莎）细节发糊；对同画区域做拉普拉斯方差/边缘能量对比，detail-1 右蒙娜丽莎面部区约 391 vs `detail-2.jpg` 同画约 432（含黄团干扰），左框区域边缘能量 474 vs detail-2 左框 887；放大裁切 `/tmp/mm-review-crops/d1-bg-left.png`、`d1-bg-right.png` 可见面部笔触 smeared。标题卡本身文字锐利。
- 根因线索：标题遮罩 `.title-overlay` 全屏 `backdrop-filter: blur(2px)` + 38% 暖白 scrim（`web/style.css:336-343`），2px 不足以解释全部软化；可能与标题帧捕获时机（PD 纹理异步 decode 后 `paintVandal` 重绘，`web/scene.mjs:501-506`）、捕获时 renderer 像素比或 JPEG 重编码有关；捕获脚本不在仓库（`tools/` 无 CDP 脚本，仅 `store/README.md:103-109` 文字记录），根因待核。
- 影响：detail-1 是商店第 1 张详情图，背景画廊的「博物馆质感」是第一印象；过软会被读作低清渲染。
- 建议：重拍 detail-1 时在 `Page.captureScreenshot` 前等待六张画作 `decode` + 至少两帧 rAF 与纹理上传，并确认 `renderer.setPixelRatio` 在 DSF2 下为 2；若有意做景深，可把标题遮罩 blur 与背景相机焦外做成明确的轻度效果并在多张图保持一致。

### P3-13 ｜ 商店图证据口径：桌面 Chromium 渲染，真机玻璃/字体/输入待验收（中，口径风险）

- 事实：七张 detail 与海报嵌入帧均为桌面 headless Chromium 1280×720@2x 的 Web 核心捕获（`store/README.md:103-114`）；作品仓 README 与 `vibelab.yaml:60` 均明确真机手柄震动/安装/30 分钟浸泡因任务约束未执行 adb/头显验收（`README.md:170-171,322-325`；`docs/SOAK_CHECKLIST.md` 为协议+模拟结果）。
- 评估：与「JVM Compose 离屏渲染」不同，这里截图就是 APK 内同一份 Web UI 的真实渲染，CSS blur 在捕获中可见，证据强度较高；但 PICO 设备 WebView 的 backdrop-filter/saturate 支持与性能、Spatial 面板合成下的玻璃观感、Android 系统宋体回退（分享卡/标题在无 Songti/Noto Serif 设备上是否由自托管子集覆盖 canvas 用字）、控制器射线热区仍属待核。看板共性红线要求「不得把浏览器或离屏渲染写成实机」（`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/VISUAL_REVIEW.md:15,51-52`）。
- 建议：提交说明与 `store/README.md` 保持现有「2D Web 捕获、真机待验」标注；在真实 PICO 上补一张面板实拍/录屏（标题 + 画廊 + 任一谜题 + 分享卡保存），重点看玻璃模糊、宋体、60px 热区与手柄震动；若真机 WebView 不支持 backdrop-filter，确认 `.glass` 有高 alpha 降级（当前 `.glass` 仅 72% 白，无 `@supports` 不支持模糊时的不透明兜底，建议补 `@supports not (backdrop-filter: blur())` 时背景升到 0.92）。

### P3-14 ｜ `make_poster.py` 重跑会覆盖仓库原始 `store/detail-1.jpg`（低，物料管线安全）

- 事实：脚本主流程把合成的带框 `detail` 变体写入 `store/detail-1.jpg`（`tools/make_poster.py:579,589-592`；`make_detail` 是带 92px 中文标题 + 英文副题 + 相框的合成图，`:477-492`）；而仓库提交的 `store/detail-1.jpg` 是无框原始玩法捕获，`store/README.md:112-114` 专门警告「make_poster.py's own detail-1.jpg output is the captioned frame variant; the committed raw detail-1..7.jpg … must not be replaced by it」。但 `store/README.md:83-87` 的再生示例正是直接运行该脚本（默认 `--out-dir store`），且脚本不备份、不校验现有文件是否为原始捕获。
- 建议：把海报脚本输出改到 `store/generated/` 或 `out/`，或把合成详情命名为 `detail-1-captioned.jpg`；文档示例显式传 `--out-dir`；可在脚本写 `detail-1.jpg` 前检测其尺寸/内容与原始捕获约定并提示。

### P3-15 ｜ 证书墙/侧栏缩略图同样 cover 裁切竖幅画（低，同族问题）

- 现象：收藏馆证书墙 `.cert-thumb { width:100%; height:118px; object-fit:cover }`（`web/style.css:582-586`），`docs/media/collection-certs.png` 中 No.1 蒙娜丽莎、No.4 珍珠少女在宽卡横框内上下偏紧；奖励侧栏 `.reward-thumb` 104×104 `object-fit:cover`（`:1199-1202`）在 `detail-6.jpg` 中裁切较轻（近方形）。
- 建议：与 P1-2 统一为 contain + 暖纸底，或给竖幅画缩略图固定竖框；证书墙是「六幅集齐」的图鉴证据，完整性优先于填满。

### P3-16 ｜ 方海报把 R1001 圆形图标重蒙版成圆角方板，品牌形状语言略有偏移（低）

- 现象：`store/square-poster-1024.jpg` 上方图形是把 `store/icon-1024.jpg` 缩到 440×440 后用半径 100 的圆角矩形蒙版贴在 (292,150)（`tools/make_poster.py:500-510`），即把 R1001 内切圆母版（`store/README.md:25-37,61-67`）裁成 squircle 方板；板内青色卡+黄团约占板宽 56%，图形区 y≈150–590、两行标题 y≈706/838、英文 y≈958，视觉重心偏下。
- 建议：方海报直接使用圆形 R1001 图标（去掉方蒙版或改用圆形 mask）并放大到约 520–560px，或保留方板但把图标卡放大、上移并收紧标题间距；与 `icon-1024.jpg` 并置时形状语言一致更利于品牌识别。

### P3-17 ｜ 台词气泡在深色画作区域出现明暗条带（低，玻璃质感）

- 现象：`detail-3.jpg` 黄团台词气泡横跨蒙娜丽莎深色衣身，backdrop 模糊后气泡中部出现一条灰紫调横向色带（`/tmp/mm-review-crops/d3-dialogue.png`），文字对比仍充足（采样约 5.7:1），但玻璃面观感略脏；`docs/media/finale-share.png` 的终章弹窗背景模糊也有类似不均匀。
- 建议：非交互字幕气泡可把填充 alpha 从 72% 提到约 85–90% 或加一层极轻暖色渐变，减少深色背景透色；这与 `.glass-panel` 的 86% 档位对齐。

### P3-18 ｜ 序列图 5 号标记贴画框过紧、路线线穿过标记笑脸；拼图托盘两侧留白偏大（低）

- 现象：`detail-4.jpg` 中 5 号太阳标记右缘与星月夜画框右边仅约 10–15 原图像素、序号徽章几乎压框（裁切 `/tmp/mm-review-crops/d4-marker5.png`）；淡青路线连线穿过 1 号与 5 号太阳的面部。`detail-5.jpg` 托盘条宽约 2100 原图像素而 6 块 tile 总宽约 1580，两侧各空约 260；淡影槽板 alpha 极低，缩略图下槽位近乎不可见（`/tmp/mm-review-crops/d5-tray.png`）。
- 建议：标记定位约束在画内安全边距（≥12–16 CSS px）并让路线在 marker 圆心处断开或置于 marker 下层；托盘 tile 可放大约 10% 或托盘宽度 hug 内容；影子槽加 1px 虚线暖边以在缩略图中传达「槽位」。

## 4. 五个升级点（按投入产出排序）

1. **把分享卡从「成绩卡」升级为「可传播的博物馆纪念物」**：修复 P1-2 裁切后，增加双比例导出（1080×1350 朋友圈/商店 + 1080×1920 Story）、画框样式选择（金/木/白，呼应六站 frame tone）、本地可填的馆长署名（用占位 `{{玩家昵称}}`，不采集个人信息）、每幅画「涂鸦态→修复态」小对比条与仓库/商店入口位；分享卡是本作品最强的自传播资产，也是 detail-7 的主角，值得单独做一轮版式精修与对比度回归。
2. **沉淀可复现的视觉回归流水线并自动重拍物料**：把本次使用的 CDP 1280×720@2x 捕获脚本（目前只在 `store/README.md:103-114` 有文字记录、不在仓库）沉淀为 `tools/capture_store_shots.mjs` 或仓库内 DOM 冒烟测试（`README.md:332-334` 路线图已列），加入像素断言：证书栏与 dock 不重叠、分享卡缩略图不切主体、关键文字对比度 ≥4.5、七张图精确 2560×1440；UI 改动后一键重拍 detail-1..7 与海报，杜绝「修了代码但物料过期」。
3. **补 PICO 真机视觉证据与手柄射线交互验收**：在真实 PICO Space Pro 面板上拍标题/画廊/三类谜题/证书/分享卡保存的截图或录屏，核验 WebView backdrop-filter、自托管宋体在 canvas 的字形、60px 热区在面板角分辨率下的实际尺寸、控制器射线 hover/dwell 与震动（`docs/SOAK_CHECKLIST.md` 协议已备）；这是看板共性红线第 2 条要求，也是 Vibe Lab 提交前 `README.md:219-220` 自己列出的剩余步骤。
4. **做英文（及可选日韩）成套商店物料**：i18n 已有 233 键中英 parity 与 `?lang=en` 开关，边际成本低；用升级点 2 的流水线产出 en-US 七图与英文海报（脚本已支持英文标题/副标题参数），让「中英双语」从 chip 声明变成详情图证据；若参加 Space Program 国际赛道，可再评估日/韩字体子集。
5. **用「修复中」状态重拍画廊主图，强化进度系统与氛围叙事**：detail-2 目前是 0/6 初始态，地面地环为未修复暖白、画框无星标；可在捕获中驱动 2–3 幅完成后重拍画廊全景，让已修复站的青色常亮地环 + dock 星标 + 画框庆祝黄团入镜（GDD §9.2 地环语义 `docs/GDD.md:483`、dock 星标样式 `web/style.css:314-319`），一张图同时讲清「环形展厅 + 修复进度 + 黄团陪伴」；并可考虑用「修复前后对比」替换七张中信息量最低的一张（详情图上限 7 张，`docs/VIBELAB_RULES.md:187`，需替换而非新增）。

## 5. 评审方法与主要来源

- 图片证据：`/Users/ln/Developer/Personal/meme-museum-xr/store/detail-1.jpg`～`detail-7.jpg`、`poster-2560x1440.jpg`、`square-poster-1024.jpg`、`icon-1024.jpg`（均用 Read 打开目检，超过任务要求的 6 张）；`/Users/ln/Developer/Personal/meme-museum-xr/docs/media/share-card-full.png`（1080×1350）、`finale-share.png`、`collection-certs.png`；放大裁切与采样脚本产物在 `/tmp/mm-review-crops/`（`measure.py`、`measure2.py` 及 20 余张裁切图）。
- 文档与代码来源：`/Users/ln/Developer/Personal/meme-museum-xr/README.md`（项目说明、测试与宿主口径、路线图）、`docs/GDD.md`（§3.2 引导、§4.6 终章/分享、§4.7 时长、§9.2 空间、§9.3 色板、§9.5 玻璃、§9.6 字体与对比度、§10.1 几何）、`store/README.md`（物料规格与再生管线）、`vibelab.yaml`（提交清单与 review_notes）、`tools/make_poster.py`（海报/方图合成与文案）、`tools/paintings_processed.json`（六画缩略图精确尺寸）、`web/style.css`（设计令牌、玻璃、HUD、dock、证书、终章、响应式与引导样式）、`web/index.html`（外壳结构与默认文案）、`web/share-card.mjs`（分享卡绘制与 cover 裁切）、`web/scene.mjs`（铭牌/画框/徽章/灯光）、`web/catalog.mjs`（六画尺寸与框型）、`web/i18n.mjs`（中英字符串）、`web/app.mjs`（标题提示赋值）、`app/src/main/kotlin/io/github/boulea7/mememuseum/MemeMuseumApp.kt` 与 `app/src/main/kotlin/io/github/boulea7/mememuseum/web/MemeMuseumWebView.kt`（原生面板规格与 WebView 配置）。
- 对照口径：看板仓 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/VISUAL_REVIEW.md` 的商店素材共性红线（裁切事故、实机证据边界、玻璃材质口径）与同批 `docs/reviews/uiux_r3/lamp-letters-xr-glass.md`、`spatialfiles-xr-glass.md` 的评分尺度。
- 未验证项（待核）：PICO 真机 WebView 玻璃模糊/字体回退/热区/震动；detail-1 背景软化的确切成因；铭牌副行在原始无损母版上的精确对比度；本评审未运行游戏、未执行 adb、未访问网络、未修改作品仓文件。

*本评审仅基于本机文件与图片可核实事实；所有评分为视觉质量判断，不代表 Vibe Lab 官方审核结果。*
