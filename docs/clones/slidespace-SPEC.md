# SlideSpace 空间课件播放器 — 产品与交互规格（SPEC · v0.1 完整草案）

> 版本：v0.1（2026-12-04）。本文件是 SlideSpace 的定位、功能、导入、PDF 渲染、双窗演讲、输入等价、数据持久化、测试、验收、风险与任务分解的唯一规格依据；实现与本文冲突时，先回写本文再改代码。
> 本块范围：标题与元数据、第 0 章摘要与定位、第 1 章产品目标与干净室对比、第 2 章 S01–S18 功能表；第 3 章起的输入流程、渲染/缓存管线、存储模型、窗口方案、测试门禁与排期由后续块承接，所有块共用本块冻结的身份、范围与键位基线。
> 归属：W30 克隆候选评分第 **14** 名 `slidespace`（加权 **3.05**，[`RANKING.md`](RANKING.md) §3.14，第 172–180 行）；章节粒度与写法对齐 [`musicspace-SPEC.md`](musicspace-SPEC.md)（15 章模板），工程架构、测试布局与 `store/` 物料结构对齐已完成的 `musicspace-xr`（单一控制器 + `StateFlow`、纯 Kotlin 领域内核、`app/src/test` JVM 单测、Roborazzi 叶子树截图、`store/` 图标与详情图）。
> 目标平台：PICO Space Pro（B3110 / PICO OS 6 / 底层 Android 16，SM8850P），PICO Spatial SDK **6.3.4**（Kotlin Spatial Compose，Kotlin 2.1.20 / AGP 8.13.2 / Gradle 8.13）；minSdk 32、compileSdk/targetSdk 35、仅 `arm64-v8a`、16 KB 页对齐、PXRC-R1001 三层 1024 图标。
> 固定身份：包名 `io.github.boulea7.slidespace`；桌面标签 **空间课件 SlideSpace**；许可 **MIT**；仓库 `https://github.com/Boulea7/slidespace-xr`（矩阵既有账号口径，提交前由用户确认）；产品仓本机路径 `slidespace-xr`（待建）。
> 权限与网络：**零运行时权限**，Manifest 不声明 `INTERNET`，不申请存储/相机/麦克风/眼动/手追运行时权限；所有数据落在 `filesDir/slidespace/`，`android:allowBackup="false"`；界面为简体中文 + English 双语，键集合 parity 由测试锁定。
> 档期与范围：首要切片是 **2026-12-19 09:00 UTC+8 中国区大赛**（[`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 第 15 行），只交付 P0 共 12 项，按单人 **10 个工作日**可完成划定；完整 S01–S18 面向 **2027-02-01 12:00 PT 全球 Devpost「Build with AI」**（官方模拟器 + `pico-cli` 可评审，$50,000 奖池，同文件第 16 行）。
> 评分与红线：中国区六维 **创新 25 / 功能 25 / 视觉 15 / 交互 15 / 完成度 10 / 路演 10**（同文件第 40–45 行）；多窗口是基本要求，参赛包须过连续 **30 分钟无崩溃** soak（第 49 行）；Roborazzi 只渲染两个窗口的纯 Compose 内层树与叶子组件（tokens、激光/聚光灯 Canvas、备注编辑器），Spatial 容器真机帧与头显/模拟器检查由 soak 报告承担。
> 干净室纪律：只使用公开商店数据、公开评论归纳、官方文档与开源 LICENSE 原文做功能层分析；不反编译商业 APK，不复制任何对标应用的代码、素材、图标、文案或名称；对标产品名与商店 id 只出现在本文 §0/§1 的调研引用和合规门禁词表中，不得出现在产品代码、资源、README 与商店文案里。

---

## 0. 摘要与定位

SlideSpace 是一款**离线可用、无账号、无网络、零运行时权限、MIT 开源的 PICO 空间课件播放器**，回答 RANKING §3.14 冻结的 MVP 一句话：「本地打开 PDF 与图片课件 + 16:9 空间观众画布 + 双窗演讲者视图（当前/下一页、备注、计时、缩略图）+ 激光/聚光灯/白纱 + 按课件哈希持久化的备注、书签、续播与逐页停留统计」的路演版播放器；**PPTX/Keynote 导入、3D 模型爆炸视图、云同步、在线分享、持久笔迹批注明确 deferred**，参赛版不留半成品入口。

产品由三个表面组成，共用同一个纯 Kotlin、注入时钟的 `SlideController`（单一 `StateFlow<SlideState>`）：

- **W1 观众窗 Audience**：16:9 白色课件画布，默认 1280×720 dp、可移动缩放；PDF 页经 `PdfRenderer` 私有副本按需渲染，图片幻灯片经降采样解码；注视/捏合、6DoF 手柄射线、物理键盘四通道等价翻页，激光与聚光灯射线经 `PointerMath` 映射到幻灯片归一化坐标。
- **W2 演讲者窗 Presenter**：默认 1000×760 dp，同次重组显示当前页渲染、下一页缩略、可编辑备注、演讲计时与逐页停留、缩略图条与书签；W2 的翻页/跳转与 W1 是同一状态流，任一表面操作后其余表面同次更新。
- **设置 Subwindow**：宽 380 dp，含语言、激光颜色、聚光灯大小、计时目标、清除全部数据；W1 底部另有只读字幕条接缝（`SubtitleSource` 接口 + `FakeSubtitleSource`，真实 HoloVoice 网络字幕 deferred）。

导入与存储是承重纪律：每个 deck 在导入时**复制**为 `filesDir/slidespace/decks/<sha256>.<ext>` 规范副本（SAF `ACTION_OPEN_DOCUMENT`、多选图片 `EXTRA_ALLOW_MULTIPLE`、`ACTION_OPEN_DOCUMENT_TREE` 文件夹枚举，或一次性 VIEW/SEND URI 只读一次）；`takePersistableUriPermission` 尝试但失败永不阻断；**sha256 是备注、书签、续播位置与 dwell 统计的唯一键**，重复导入同一内容命中同一副本。PDF 渲染固定为一个 `PdfDeckRenderer` 实例 + 一条单线程 executor：一次只开一页，`openPage → render → close` 包在 finally，绝不在主线程渲染，`Page.render` 只目标 `ARGB_8888` 或 `RGB_565`（绝不 `HARDWARE`）；位图缓存为字节有界 LRU（页 ≤ 48 MB、缩略图 ≤ 16 MB），渲染宽 = `min(1920, 画布物理宽)` 等比缩放，驱逐位图 recycle/复用；「A4 单页 120 ms」是头显真机闸门目标，不是已验证承诺。

视觉语言是**纯白液体玻璃（Pure White Liquid Glass）**：白色 16:9 课件面 + 单层半透明白玻璃控件、1dp 渐变反光边与浅投影，全应用无黑色描边、无黑底影院舱；真实光照交给 Spatial SDK 场景。招牌交互 `blankVeil`（白纱遮屏 / White veil）是半透明白色玻璃 veil，一键恢复，绝不是黑屏，并对暗光房间给出刺眼风险行。

SlideSpace 的直接用户首先是**本矩阵自己的大赛路演与项目演示**（WordSpace、MusicSpace、TraceSpace 等的提交视频与现场答辩都需要一个 30 分钟不崩、中英双语、可离线打开自有 PDF 的演讲载体），其次是 PICO 国区商务/教育路演人群。对标 XR-PPT Player 免费但仅 15 评、2025-02 后停更且绑定资源平台，SlideSpace 以「开源免费 + 不绑平台 + 双窗演讲者闭环 + 渲染/缓存可测 + 30 分钟 soak 证据」占位；P0 十二项按 10 个工作日切片保 12-19，P1 六项在 2027-02-01 全球赛前补齐。

---

## 1. 产品目标与干净室对比

### 1.1 要解决的问题与产品目标

1. **国区空间课件品类有真实需求但供给停更、绑平台**：RANKING §3.14 记录的直接对标 XR-PPT Player（希夷微象 XR，PICO 国区商店 id `7420155484159721512`）免费、15 条评分推荐率 93%，支持 PPT/3D-PPT/全景/模型剖面爆炸，但最近更新停在 2025-02-13，且绑定其自有 XR 资源平台；评分样本小，没有开源、不绑平台、带完整演讲者工作台的替代。
2. **相邻产品解决「同步观看」而非「单机演讲」**：再度光年（厦门数字逍遥科技，id `7533525830631358464`）免费、11 条评分推荐率 73%、2025-09-18 仍更新，形态是手机上传图片/PDF/视频同步到头显并支持多人共看；它依赖上传同步链路，不提供本机备注、计时、激光与按文件记忆的演讲数据。
3. **矩阵路演是高频自用场景**：本 kit 多个参赛作品与内部演示都要在 Space Pro 上打开自有 PDF 做现场演讲；SlideSpace 把「导入 → 双窗 → 备注计时 → 激光遮屏 → 稳定 30 分钟」做成可复用产品，同时满足大赛多窗口红线与路演六维；涉及雇主材料或 OpenLark 文档时，对外提交先过 COI/脱敏边界（[`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 第 91–95 行）。
4. **评分维度要求空间原生而非平面搬运**：创新 25 + 交互 15 明确考察空间特性与多窗口协同，视觉 15 考察 Cloud Crystal 材质与长时间佩戴舒适；SlideSpace 的 W1 观众窗 + W2 演讲者窗 + 380 dp 设置 Subwindow 三表面、射线激光/聚光灯、白纱与四通道输入按此设计，绝不做「单块悬浮框里塞 PDF 阅读器」。
5. **工程范围诚实收敛**：RANKING §3.14 把 PPTX 解析（Apache POI 在 Android 的体积/方法数/保真度）与 3D 模型爆炸估为 M–L 风险；P0 只交付 PDF 与图片两条系统 API 确定的路径（`PdfRenderer`、SAF、`BitmapFactory` 降采样），PPTX/Keynote 转换与 glTF 爆炸列二期评估（稳妥路线是宿主端 LibreOffice 转 PDF，不捆绑外部进程进 APK），P1/二期功能在参赛版不得留死按钮。

### 1.2 干净室功能对比（公开商店事实，调研口径 2026-12-04）

下表只归纳公开商店数据与评论主题，不复制对方任何资产；事实来源为 [`RANKING.md`](RANKING.md) §3.14 与 [`../research/claude-sweep/pico-store-clones.md`](../research/claude-sweep/pico-store-clones.md) 第 114、176–180 行。对标名称仅用于本表与后续合规门禁词表。

| 对标（名称仅出现于本章对比） | 公开商店事实 | 公开边界 / 风险 | SlideSpace 的硬性功能对策 |
| --- | --- | --- | --- |
| XR-PPT Player（希夷微象 XR，PICO 国区 id 7420155484159721512） | 免费；15 条评分、推荐率 93%（13 条 5 星、1 条 4 星、1 条 1 星）；最近更新 2025-02-13；支持 PPT、3D-PPT、全景图、模型剖面爆炸 | 2025-02 后更新停滞；绑定其 XR 资源平台；评分样本仅 15 条，需求真实但供给薄 | PDF/图片经 SAF/文件夹/分享入口复制到本机私有库即开，不注册、不绑平台、无网络权限；W1+W2 双窗演讲者闭环（备注/计时/dwell/缩略图/书签/续播）；激光、聚光灯、白纱；MIT 开源；PPTX 与 3D 爆炸列二期且 P0 不留入口 |
| 再度光年（厦门数字逍遥科技，PICO 国区 id 7533525830631358464） | 免费；11 条评分、推荐率 73%；2025-09-18 更新；手机上传图片/PDF/视频同步头显、多人共看 | 核心是手机→头显上传与多人共看，依赖其同步服务；不是单机演讲者工作台，无备注/计时/激光体系 | 全部导入走系统 SAF 与一次性 Intent 并复制私有副本，飞行模式可完成全流程；备注/书签/续播/停留统计按课件 sha256 本地 JSON 持久化；W2 演讲者窗与四通道输入为产品主面 |

**评委可逐项验证的功能等价清单**：PDF 打开与私有副本哈希库；图片多选与文件夹自然排序幻灯片；W1 16:9 画布四通道翻页；W2 当前/下一页 + 备注编辑 + 计时 + 缩略图；备注原子 JSON 与 `.bak` 恢复；逐页 dwell 与超时变色；射线激光与可调聚光灯；缩略图跳转；白纱遮屏一键恢复；书签与续播；最近课件库；380 dp 设置；三步引导；中英键表 parity；字幕条接口 + Fake；代码生成原创样片；30 分钟 soak 报告。

### 1.3 设计基调与内容边界

- **纯白液体玻璃，无黑边**：W1 课件面保持 16:9 白色画布（PDF/图片像素原样呈现，白底课件天然融合）；窗口与控件用单层白色半透 Liquid Glass、1dp 渐变反光边、同心圆角与浅投影；全仓禁止 `#000`/深灰实色描边与多层不透明背板叠加（对齐大赛 CE-001/CE-004 设计反例）。
- **真实光照、长时间舒适**：材质与光照交给 Spatial SDK 场景，不画假高光；正文 ≥ 17 dp Medium+，可点热区 ≥ 60 dp、相邻间距 ≥ 16 dp，破坏性操作间距 ≥ 24 dp 且二次确认；设置提供实底高对比与大字号档；默认白底高亮度适合演讲，不做深色影院主题。
- **反馈克制、多通道不依赖颜色**：视线扫过页面与控件零震动零音效；仅翻页提交、激光锁定、计时超时、遮屏切换给一次 ≤ 20 ms 轻触觉与视觉；超时/书签/字幕状态同时有文字或图标；激光颜色与聚光灯大小可在设置调整。
- **白纱的安全语义**：`blankVeil`（白纱遮屏 / White veil）是半透明白色玻璃 veil，用于演讲中临时遮住内容引导注意，一键恢复；它**永远不是黑色遮屏**；首次开启与设置中显示风险行「暗光环境下白纱较亮，可改用激光/聚光灯或调低亮度」。
- **内容与合规边界**：不内置任何第三方课件、PPT、影视/游戏 IP 或商业素材；S18 样片由代码生成、原创 MIT（内容为 SlideSpace 使用指南与空间课件方法，中英双语）；用户课件全程留在本机，应用无 `INTERNET`、无账号、无上传、无崩溃/分析 SDK；对外商店物料与演示视频不出现对标产品名称、截图或图标。

---

## 2. MVP 功能清单 S01–S18（P0 中国区切片 / P1 全球全量）

每项编号即实现任务与测试追踪号。**P0 = S01、S03、S04、S05、S06、S07、S08、S09、S12、S14、S16、S18 共 12 项**，是单人 10 个工作日可完成、保 2026-12-19 中国区截止的切片；**P1 = S02、S10、S11、S13、S15、S17 共 6 项**，在 2027-02-01 Devpost 全量前补齐。P1 项在 P0 包中不得出现不可用入口。

全局键盘兜底基线（详细键位表在输入章节冻结；备注等文本焦点内单键全部归编辑器，全局快捷键让位）：键位基线 `←/→`、`PageUp/PageDown`、`Space` 翻页；`Home/End` 首末页；`P` 开关 W2；`S` 开设置；`B` 白纱；`K` 当前页书签；按住 `L` 后方向键移动激光、`O` 切换聚光灯并以方向键移动光圈；`T` 暂停/继续计时；`R` 重置当前页计时；`C` 显隐字幕条；`Esc` 按返回优先级关弹层/Subwindow/窗口。

| ID | 功能 | 级别 | 主 rubric | 验收句（可测） | 键盘与控制器兜底 |
| --- | --- | --- | --- | --- | --- |
| S01 | 打开 PDF 课件 | P0 | 功能25、完成度10 | 经 SAF `ACTION_OPEN_DOCUMENT`（`application/pdf`）选 PDF，或接收一次性 `ACTION_VIEW`/`ACTION_SEND` URI；复制为 `filesDir/slidespace/decks/<sha256>.pdf` 后用可 seek 的 `ParcelFileDescriptor` 交给唯一 `PdfDeckRenderer`；12 页以上样例连续打开翻页无崩溃，渲染只在单线程 executor 执行 | 键盘 Tab 到「打开 PDF」Enter 选文件，`←/→` 翻页；手柄射线点导入按钮与画布两侧翻页热区、扳机确认 |
| S02 | 图片幻灯片（多选/文件夹） | P1 | 功能25 | 入口一 `ACTION_OPEN_DOCUMENT` 加 `EXTRA_ALLOW_MULTIPLE` 选多张 `image/*`；入口二 `ACTION_OPEN_DOCUMENT_TREE` 经 `DocumentsContract` 枚举 `image/*` 并自然排序（文件名数字按数值序）后复制进 deck 文件夹；大图先 `inJustDecodeBounds` 再 `inSampleSize`；一次 50 张含 1 坏图时好图成页、坏图进导入报告且不阻塞 | 键盘 `←/→` 翻图、`Home/End` 首末；手柄射线点缩略图/翻页区；树授权丢失时显示中文「请重新选择文件夹授权」引导与重选按钮 |
| S03 | 导入复制与哈希库 | P0 | 功能25、完成度10 | `DeckImporter` 把每个 deck 规范复制到 `filesDir/slidespace/decks/<sha256>.<ext>`；SAF URI 尝试 `takePersistableUriPermission`，失败仅记录不阻断；同一字节内容二次导入命中同一路径与同一 `SlideDeck`；该哈希键下的备注/书签/续播/dwell 可被各 Store 读取 | 导入全程按钮驱动加系统选择器，无运行时权限弹窗；键盘 Tab/Enter 操作；手柄射线/扳机等价；进度经 StateFlow 显示「已复制 3/12」 |
| S04 | W1 观众画布与翻页 | P0 | 交互15、视觉15 | W1 固定 id `audience`，16:9 画布默认 1280×720 dp、可缩放；页面按比例 fit 且背景纯白、无黑边；注视捏合、手柄射线/摇杆、键盘三路翻页都只发 `SlideController` intent；连翻 100 次后当前页号、缓存命中与 W2 显示一致 | 键盘 `←/→`、`PageUp/PageDown`、`Space`；手柄扳机/摇杆左右或射线点画布左右热区；眼手注视热区捏合；三来源结果在状态流中不可区分 |
| S05 | W2 演讲者窗 | P0 | 功能25、交互15 | W2 固定 id `presenter`，默认 1000×760 dp；同次重组显示当前页渲染、下一页缩略、备注全文、计时与目标、缩略图条；W2 翻页驱动 W1，W1 翻页同步 W2；窗口开关幂等，连续开关 30 次窗口/Activity 数恒定 | 键盘 `P` 或「演讲者窗」按钮开关，焦点在 W2 时 `←/→` 翻页；手柄射线点 W2 控件；`Esc` 按返回优先级关 W2 |
| S06 | 演讲者备注编辑与持久化 | P0 | 功能25、完成度10 | W2 备注编辑器按 `notes/<sha256>.json` 原子写（tmp 加 fsync 加 rename，保留 `.bak`）；停止输入 500 ms 或失焦落盘；`am force-stop` 后已输入内容不丢；主 JSON 损坏回退 `.bak`，两者皆坏隔离为 `.corrupt-<epoch>` 并以空备注启动、状态条提示 | 物理键盘直接输入，`Ctrl/Cmd+S` 立即保存并显示「已保存」；手柄射线点编辑器唤起系统输入法；无手柄时纯键盘完成编辑保存 |
| S07 | 演讲计时与逐页停留统计 | P0 | 功能25、完成度10 | `DwellTimer` 用注入 `Clock` 按页累计停留（翻页结算上一页），目标时长取设置（默认 60 s/页，可调 30–300）；超时后计时数字与页码转超时色并出现「超时」文字，不仅靠颜色；dwell 按哈希写入统计 JSON，杀进程不丢 | 键盘 `T` 暂停/继续、`R` 重置当前页计时；手柄射线点计时区暂停/重置按钮；W2  计时区与 W1 底部状态条显示同一计时 |
| S08 | 激光笔与聚光灯 | P0 | 创新25、交互15 | `PointerMath` 用构造射线把眼/控制器射线与 W1 画布平面求交，输出幻灯片归一化坐标（0..1）；激光 Canvas 在该坐标绘光点（颜色取设置），聚光灯绘半径可调圆形高亮、圈外以非黑半透明中性玻璃压暗；`PointerMathTest` 断言四角与中心映射；激光/聚光灯 Canvas 进 Roborazzi 截图集 | 手柄射线瞄准加按住扳机出激光、`O` 切聚光灯；键盘按住 `L` 用方向键移动激光、`O` 后方向键移动光圈；眼手注视落点加捏合按住；悬停零震动零音效 |
| S09 | 缩略图条与跳转 | P0 | 交互15、功能25 | W2 缩略图条使用 ≤16 MB 缩略图缓存，每项含缩略图与页码，当前页有高亮加页码文字；点选任意项经 `SlideController.jumpTo(index)` 跳转，W1/W2 同步；100 页 deck 快速滚动与连续跳转无错位、无主线程解码；未就绪显示骨架占位 | 键盘 `Tab` 进入条后 `←/→` 移焦点、`Enter` 跳转；手柄射线加扳机；眼手捏合；缩略图失败显示占位与页码，不空白 |
| S10 | 白纱遮屏 blankVeil | P1 | 交互15、视觉15 | 一键切换 `blankVeil`：W1 覆盖半透明白色液体玻璃 veil（token `BlankVeil`，带高光与受控 alpha），页内容不可读但绝无黑色；同键或按钮一键恢复；状态进单一 StateFlow，W2 保持演讲者视图；遮屏中翻页照常结算，恢复时显示新页；首次开启展示暗光房间风险行 | 键盘 `B` 切换；手柄射线点 W1「白纱」按钮加扳机；眼手注视捏合；恢复后焦点回到画布翻页区 |
| S11 | 书签 | P1 | 功能25 | 当前页可加/删书签，存 `bookmarks/<sha256>.json` 原子写；W2 缩略图条与书签列表显示书签图标加页码，不仅靠颜色；点书签跳转；重开同一 deck 书签仍在；「清除全部数据」一并删除 | 键盘 `K` 切换当前页书签；手柄射线点书签按钮或列表项；`Esc` 关闭书签列表面板 |
| S12 | 续播位置 | P0 | 功能25、完成度10 | 翻页、窗口 `onStop` 与退出时按哈希写 `ResumeStore`（页索引加时间戳）；重开同一 deck 显示非阻断提示「回到第 N 页」，确认恢复或「从头开始」；`am force-stop` 后位置不丢，恢复后 PdfRenderer 打开的正是该页 | 键盘在恢复提示上 `Enter` 恢复、`Esc` 从头；手柄射线点两个按钮；也可经缩略图条手动选页 |
| S13 | 最近课件库首页 | P1 | 功能25、路演10 | W1 首页为最近 deck 卡片列表（封面缩略、名称、页数、最近打开时间、续播页码），索引来自哈希库；空库显示 S18 样片入口与「导入第一张课件」引导；卡片可打开、可删除，删除走二次确认并清该哈希规范副本与关联 JSON（本产品只持有复制副本，不触碰用户 SAF 原文件） | 键盘 `↑/↓` 移卡片焦点、`Enter` 打开；手柄射线加扳机；删除经确认卡，键盘 `Tab` 到确认按钮 Enter |
| S14 | 设置 Subwindow | P0 | 交互15、完成度10 | 原生 `Subwindow(Placement.Right, 380.dp)` 含：语言 zh/en 即时切换、激光颜色（至少 3 色）、聚光灯大小滑块、计时目标 30–300 s、清除全部数据（二次确认后删 `filesDir/slidespace/` 全部 deck 与 JSON 并回到样片/空态）；设置持久化、杀进程保留；所有项无死按钮 | 键盘 `S` 或齿轮开、`Esc` 关；`Tab` 遍历、方向键调滑块、`Enter/Space` 操作开关；手柄射线加扳机；清除数据需二次确认环 |
| S15 | 三步引导 | P1 | 路演10、交互15 | 全新数据目录首启显示三步：①导入 PDF/图片或打开代码样片；②W1 翻页与眼手/手柄/键盘；③打开 W2 用备注/计时/激光；每步一句说明加一个「试一试」动作，可跳过；完成或跳过后写 `onboarding.v1` 不再自动出现，设置内可重看 | 键盘 `Enter/→` 下一步、`Esc` 跳过；手柄扳机或射线点「下一步/跳过」；引导不申请权限、不阻断样片打开 |
| S16 | 中英双语键表与 parity 测试 | P0 | 完成度10、路演10 | `SlideStrings` 双语数据类加 `SlideI18n`（`StateFlow<AppLanguage>`），全部用户可见文案经键表（覆盖 S01–S15 提示与错误句）；`I18nParityTest` 断言 zh/en 键集合与占位符一致、main 源码无中文字面量（注释与测试除外）；切换即时生效不重建 Activity，杀进程保留；两语言各出 Roborazzi 叶子树截图 | 顶栏「中/EN」或设置内语言项；键盘 Tab 加 Enter 切换；手柄射线点按；切换后键位提示、导入报告、错误文案同步换语言 |
| S17 | 字幕条接缝 | P1 | 创新25 | W1 底部只读字幕条 Composable 收集 `SubtitleSource`（接口暴露 `StateFlow<SubtitleCue>`，含起止时间与 zh/en 文本）；`FakeSubtitleSource` 按样片时间轴定时推送双语 cue，接口时序有单测；真实 HoloVoice 字幕经本地接口接入、网络转写 deferred，故 Manifest 无 INTERNET；字幕条有 Roborazzi 截图，无 cue 时不占位 | 键盘 `C` 显隐字幕条；手柄射线点字幕开关；字幕条只读、不抢焦点 |
| S18 | 代码生成原创样片 deck | P0 | 创新25、路演10、功能25 | `SampleDeckContent` 纯 Kotlin 定义 10–12 页原创课件（SlideSpace 功能导览加空间演讲方法，含标题/要点/自绘示意图/激光演示页，中英双语），`SamplePdfBuilder` 在后台线程用 `android.graphics.pdf.PdfDocument` 绘制为 PDF 写入 `decks/<sha256>.pdf`，随后经 S01 同一 `PdfDeckRenderer` 打开；内容结构有 JVM 单测（页数、每页非空、双语标题、无第三方 IP 词） | 样片入口为首页/空态主 CTA；键盘 `Enter` 打开；手柄射线加扳机；样片内翻页/激光/备注/计时与导入 deck 完全同路径 |

> 验收口径：表中每条「键盘与控制器兜底」路径都必须在纯物理键盘、纯手柄射线（无眼手）两种条件下各走通一次；S08 坐标映射由 `PointerMathTest` 用构造射线断言；激光/聚光灯 Canvas、备注编辑器与双语叶子树进入 Roborazzi 截图集。真机帧、A4 120 ms 渲染闸门与 30 分钟 soak 数据只写入 soak 报告，不在本规格中表述为已验证结论。
---
## 3. 屏幕与输入流程

### 3.1 表面清单与输入总原则

| 表面 | 形态 / id | 尺寸约束 | 屏幕职责 |
| --- | --- | --- | --- |
| W1 观众窗 Audience | 根 `DefaultWindowContainer`（Manifest meta `pico.spatial.windowcontainer.id=MainPlanarWindow`，`style=1 Form.Planar`、`materialbackground=1`）；控制器与 soak 的表面 id 冻结为 `audience` | 默认 1280×720 dp（16:9），可拖标题栏移动、拖角缩放，最小 960×540 dp | 白色 16:9 画布、左右翻页热区、激光/聚光灯 Canvas、白纱 veil、底部字幕条与控制条、顶栏 |
| W2 演讲者窗 Presenter | 独立 `WindowContainer(id="presenter")`，`resizeType=Automatic`，`WindowContainerSize(1000.dp,760.dp,0.dp)`，`Form.Planar`、`WorldScale.Dynamic`、`enableMaterialBackground=true` | 默认 1000×760 dp，系统缩放 | 当前页渲染、下一页缩略、备注编辑器、计时与超时、缩略图条、书签列表 |
| 设置 Subwindow | 原生 `Subwindow(SubwindowPlacement.Right, focusable=true)`，宽 380 dp 由根内容约束，`followViewpoints={Front,Left}`；接法对齐 [`musicspace-SPEC.md`](musicspace-SPEC.md) §4.2 的 `MusicRoot` | 380 dp | 语言、激光颜色、聚光灯大小、计时目标、显示偏好、清除全部数据、关于 |
| 字幕条 | W1 底部只读 Composable，不是独立窗口 | 无 cue 或关闭时 `Gone` 不占位 | 收集 `SubtitleSource.cues`；P1 接 `FakeSubtitleSource` |

- 四通道等价：眼动 hover + 裸手捏合走系统空间输入链（不申请 `EYE_TRACKING`/`HAND_TRACKING` 运行时权限）、6DoF 手柄射线 + 扳机 + 摇杆、物理键盘（W1/W2 根节点各挂同一纯 Kotlin `SlideKeyRouter` 的 `onPreviewKeyEvent`，模式同 musicspace-xr `PhysicalKeyboardHandler`）、系统 IME（仅备注等文本焦点）。每个动作都有键盘与手柄兜底；纯键盘、纯手柄各走通「样片/导入 → 翻页 → W2 备注计时 → 激光 → 退出」一次是验收硬门禁。
- 热区契约：可点元素 ≥ 60 dp（`SlideTokens.HitMin=60.dp`，48 dp 视觉 + 透明外扩），相邻间距 ≥ 16 dp，破坏性操作间距 ≥ 24 dp 且二次确认；画布左右翻页热区各占宽 12%、高 ≥ 60 dp 的透明包含形状，中央 76% 留给激光/聚光灯落点。
- PICO design 按钮/开关/滑块/分段内置空间 hover 与捏合/扳机链；自定义画布用 `pointerInput` + `spatialHoverEffect()` + `semantics`（动作名 + 页码）。视线扫过页面与控件零震动零音效；仅翻页提交、激光锁定、白纱切换、计时超时、导入完成给一次 ≤ 20 ms 轻触觉（设置可关）。
- 键盘仲裁：忽略 `repeatCount!=0` 的自动重复；备注等文本焦点内单键全部归编辑器，全局快捷键让位、仅 `Esc` 走返回优先级；`Space/Enter/Tab` 不拦截，交给 Compose 焦点链激活聚焦控件。

### 3.2 主流程总览（评审 3 分钟可走完）
```
首启空库 → W1 首页：样片大卡 (S18) +「打开 PDF」(S01) +「打开图片」(S02 P1) + 一行可关闭引导；P1 首启进三步引导 S15
  → 样片由 SamplePdfBuilder 后台生成并经 DeckImporter 走哈希复制；或 SAF 选 PDF / 多选图片 / 文件夹树 / VIEW·SEND 一次性 URI
  → 导入队列显示「已复制 3/12」→ 打开 deck；有续播记录时弹「回到第 N 页」(S12)
  → 翻页：注视热区捏合 / 手柄射线点热区或摇杆 / ←→·PageUp·PageDown·Space；W1↔W2 同次重组
  → P 开 W2：当前页 + 下一页 + 备注（停笔 500 ms 自动存）+ 计时；缩略图条跳转 (S09)；K 加书签 (S11)
  → 演讲工具：按住 L+方向键 / 手柄按住扳机 / 注视捏合用激光 (S08)；O 切聚光灯；B 白纱 (S10 P1)；T 暂停计时
  → Esc 按优先级关弹层/设置/W2；onStop 结算 dwell、写续播与备注；杀进程重开同一课件出续播提示
```

### 3.3 S0 启动与 W1 首页

1. `SlideApplication.onCreate` 建进程级 `SlideAppContainer` 与唯一 `SlideController`（`StateFlow<SlideState>`，注入 `Clock`）；IO 单线程加载设置与各 Store（主 JSON → `.bak` → 默认；双坏隔离为 `.corrupt-<epoch>` 并以空数据启动）；首帧即渲染首页，不等待文件或渲染。
2. 首页顶栏：品牌「空间课件 SlideSpace」+ 字幕开关 (S17 P1) + 白纱 (S10 P1) + 书签 (S11 P1) +「演讲者窗 P」+ 语言「中/EN」+ 齿轮。空库主区为两张 CTA 卡「打开 PDF 课件」「打开图片幻灯片」（P1 项在 P0 包隐藏入口，不留死按钮）与样片卡「打开原创样片《10 分钟学会空间课件》」（S18，首页默认焦点，`Enter` 即开）；有库时为最近课件卡片行（S13）。
3. 首启显示一行可关闭引导条（不遮罩、不阻断）：`guide_bar`「注视按钮会高亮，捏合或按 ←/→ 翻页；按 P 打开演讲者窗」；关闭写 `onboarding.guideBarDismissed=true`。
4. Manifest 注册 `ACTION_VIEW`/`ACTION_SEND`（`application/pdf`、`image/*`）intent-filter（与 [`photospace-SPEC.md`](photospace-SPEC.md) §3.4 已验证边界同款）；冷/热启动 Intent 由 `SlideActivity` 交 Controller 入导入队列，首页显示进度；全程无运行时权限弹窗，SAF 不依赖存储权限。

### 3.4 导入与打开流程（S01/S02/S03）

1. **PDF**：「打开 PDF」发 `ACTION_OPEN_DOCUMENT` + `setType("application/pdf")`；`DeckImporter` 在单线程 IO 边读流边算 SHA-256，复制为 `filesDir/slidespace/decks/<sha256>.pdf`（同哈希已存在则跳过复制直接复用），对 URI 尝试 `takePersistableUriPermission`（`runCatching`，失败仅记 `persistFailed` 不阻断）；建 `SlideDeck(id=sha256, kind=Pdf, pageCount, sourceName)`，PDF 以可 seek 的 `ParcelFileDescriptor` 交唯一 `PdfDeckRenderer`。
2. **图片多选（S02 P1）**：`ACTION_OPEN_DOCUMENT` + `image/*` + `EXTRA_ALLOW_MULTIPLE`；每张先 `inJustDecodeBounds` 读边界，再按目标渲染宽算 `inSampleSize` 解码；复制为 `decks/<sha256>.<ext>`（单图）或 `decks/<deckHash>/<naturalIndex>.<ext>`（一组），页序即选择顺序。
3. **文件夹（S02 P1）**：`ACTION_OPEN_DOCUMENT_TREE` 经 `DocumentsContract.buildChildDocumentsUriUsingTree` 枚举 `image/*`（jpeg/png/webp/avif），`NaturalOrder` 排序（文件名数字段按数值比较，`NaturalOrderTest` 锁定 `2.jpg < 10.jpg`）后逐张降采样复制；树授权失效（`SecurityException` 或持久权限丢失）显示 `tree_grant_lost` 卡与「重新选择文件夹」按钮（键盘 Tab+Enter、手柄射线+扳机等价），不静默清空。
4. **一次性 VIEW/SEND URI** 只读一次并立即复制进哈希副本（`uriKind=oneShot`）；SAF 多选/树记 `uriKind=saf` 并尽力持久化。队列状态 `QUEUED→COPYING(done/total)→INDEXED/FAILED` 经 StateFlow 驱动进度条与状态条；坏文件（不支持格式/解码失败/损坏）进导入报告列出原因且不阻塞其余，完成给 `import_partial` 摘要与一次轻触觉。
5. 导入完成自动打开该 deck 并走 S12 续播判定；「删除课件」只删 `decks/` 内本应用副本与该哈希的 notes/bookmarks/resume/dwell JSON，**绝不触碰用户 SAF 原文件**，确认卡文案明示。

### 3.5 W1 观众画布与翻页（S04）

1. 画布区 `BoxWithConstraints` 内按 16:9 与可用空间取 fit 尺寸，页面位图居中、画布底纯白 `SlideTokens.CanvasPaper=#FFFFFF`，PDF 白页与画布自然融合；全应用无黑色描边、无黑底舱。加载中显示骨架页（页码文字 + 低清占位），全分辨率帧到达替换，避免白闪。
2. 翻页提交统一发 `SlideIntent.Flip(delta)` / `JumpTo(index)` 给唯一 `SlideController`；Controller 推进 `currentIndex`、结算 `DwellTimer` 上一页、写 Resume（翻页即写）、向 `PageCache`/`PdfDeckRenderer` 请求页面；W1 与 W2 收集同一 StateFlow，代码中不存在第二份页码。
3. 三路触发等价：①眼手注视左右热区，hover 仅给玻璃高亮（零震动零音效），捏合提交；②手柄射线点热区 + 扳机，或摇杆左右（事件经 Controller 120 ms 节流）；③键盘 `←/→`、`PageUp/PageDown`、`Space`、`Home/End`。验收：连翻 100 次页码单调、无跳页、缓存命中与 W2 显示一致。
4. 翻页动效 ≤ 180 ms 轻位移 + 淡入，`reduceMotion` 时降级为淡入/无动画；快速连翻只发布最新页（渲染请求带 `pageVersion`，过期帧不发布、位图回池复用），动画重启不排队。窗口缩放时按画布物理宽重算渲染宽 `min(1920, canvasPhysicalWidth)` 等比缩放，宽度按 128 px 分档合并拖动中的请求。

### 3.6 激光、聚光灯与白纱（S08 P0 / S10 P1）

1. `PointerMath` 为纯 Kotlin 函数：`rayToSlide(origin, direction, canvasPlane)` 求交得画布局部坐标，再 `toNormalized(localX, localY, canvasW, canvasH)` 输出 `NormalizedPoint(x,y∈0..1，原点左上)`；眼手路径用 Compose 指针在画布内位置换算，手柄路径用 SDK 射线与画布平面求交；`PointerMathTest` 用构造射线断言四角 `(0,0)/(1,0)/(0,1)/(1,1)`、中心与平行无交返回 null。
2. **激光** `LaserCanvas`：颜色取设置（默认品牌青 `#12B5AC`，另给暖红 `#D24B5E`、琥珀 `#B97E1F` 三档），12 dp 柔光晕 + 2 dp 实芯，形状与颜色双编码。手柄射线瞄准显示 40% 淡瞄准点、按住扳机全亮并给一次轻触觉；键盘按住 `L` 进入移动态，`←/→/↑/↓` 以 0.02/次（Shift 0.08）移动归一化坐标，松开 `L` 后光点保留 3 s 淡出；眼手注视显淡点、捏合按住全亮。
3. **聚光灯** `SpotlightCanvas`：按 `O` 或点工具按钮切换；半径取设置滑块（8–25% 画布宽，默认 14%）；圈内页面全亮，圈外覆 alpha≈0.55 的中性白玻璃（`#F4F6FA` 系）压暗，是柔化其余内容而非黑遮罩；移动通道与激光相同；激光与聚光灯互斥（同一时刻一个指针工具），切换不改变页码。
4. **白纱 blankVeil（S10 P1）**：按 `B` 或 W1 控制条「白纱」按钮切换；W1 覆盖 `BlankVeil` token（白 `#FFFFFF` alpha 0.82 + 左上柔光渐变 + 1 dp 渐变反光边），页内容不可读但**绝无黑色**；同键或「恢复画面」一键还原，恢复后焦点回到画布翻页区。遮屏中翻页照常结算 dwell 与推进，恢复时显示新页；W2 始终显示真实当前页与备注，不受 veil 影响。首次开启显示风险行 `veil_risk` 与「知道了 / 不再提示」。

### 3.7 W2 演讲者窗工作流（S05/S06/S07/S09/S11）

- **当前页区（左约 62% 宽）**：当前页全幅渲染（与 W1 共享渲染请求与缓存纪律），标题「第 {n}/{N} 页 · {deckName}」；下方约 220 dp 宽下一页缩略（未就绪骨架）+「下一页」按钮。
- **备注区（右栏）**：`NotesEditor` 至少 4 行高、字号 ≥ 17 dp；占位 `notes_placeholder`「在这里写演讲备注，自动保存在本机…」；底部状态小字 `notes_saved`「已保存 · HH:mm」/ `notes_saving`；停止输入 500 ms 或失焦经 `NotesStore` 原子写（tmp + fsync + rename，保留 `.bak`），`Ctrl/Cmd+S` 立即落盘并显示已保存。
- **计时区**：等宽数字 `mm:ss` + 目标「目标 {target}s/页」；超时后数字转超时加深色 `#D24B5E` 并出现文字 `timer_overtime`「已超时 {s} 秒」（不仅靠颜色）；`T` 暂停/继续、`R` 重置当前页未结算段；两个按钮热区 ≥ 60 dp。
- **缩略图条与书签**：底部横向 `LazyRow`，每项 120×68 dp 缩略 + 页码；当前页 2 dp 品牌青 rim + 页码加粗；书签页有书签 glyph 与页码文字双标记。`Tab` 进入条后方向键移焦点、`Enter` 跳转（S09）；缩略图失败显示占位与页码，不空白。书签列表为 W2 内 bounded 面板（`Esc` 关闭），列「第 n 页 + 备注摘要」，点项跳转、可删除（小确认）。
- **协同验收**：W2 任意翻页/跳转后 W1 同次重组；W1 翻页后 W2 当前页、下一页、计时与缩略条焦点同步；W2 开关 30 次用 `dumpsys window`/`dumpsys activity activities` 核对窗口与 Activity 数恒定，结果入 soak 报告。

### 3.8 计时与逐页停留口径（S07）
`DwellTimer` 为纯 Kotlin + 注入 `Clock`：进入页记录 `pageEnteredNanos`；翻页/跳转/`onStop` 时结算 `dwellMs[index] += now - entered`；暂停冻结累计、继续时重置起点；`R` 只清当前页未结算段，不删历史。目标时长取设置 `timerTargetSeconds`（默认 60，滑块 30–300、步进 5）。每页 dwell 与合计写 `dwell/<sha256>.json`（原子写 + `.bak`）；W2 计时区与 W1 底部状态条显示同一 `TimerSnapshot`；超时只改呈现 + 文字 + 一次轻触觉，不自动翻页、不打断演讲。

### 3.9 引导、续播、最近库与字幕条（S15/S12/S13/S17）

- **三步引导 S15（P1）**：`onboarding.v1` 未完成时 W1 内连续三屏（非系统弹窗，顶部步骤点 1/3，模式对齐 wordspace-xr `docs/SPEC.md` §6）：①`ob1_title`「把课件带进空间」+「打开 PDF」「打开图片文件夹」动作与样片入口；②`ob2_title`「站在观众面前翻页」+ `←/→/Space` 示意与「试一试」（关闭引导并在样片上真实翻一页）；③`ob3_title`「打开演讲者窗」+ `P` 提示与「打开 W2 试试」。每屏一句说明 + 一个动作；`Enter/→` 下一步、`Esc` 跳过；屏 1 按返回退出应用，屏 2/3 回上一屏；完成或跳过写 `onboarding.v1`，设置内「重新查看引导」可重放。
- **续播 S12（P0）**：翻页与 `onStop` 写 `resume/<sha256>.json`（页索引 + 时间戳）；重开同一 deck 时 W1 显示非阻断玻璃卡 `resume_prompt`「回到第 {n} 页？」，`Enter`/「恢复」为默认焦点（恢复后渲染目标页），`Esc`/「从头开始」渲染第 1 页；`am force-stop` 后位置不丢。
- **最近库 S13（P1）**：W1 首页卡片来自哈希库索引（封面缩略、名称、页数、最近打开相对时间、续播页码角标）；`↑/↓` 移卡片焦点、`Enter` 打开；卡片「⋯」菜单含打开/删除，删除走 `delete_deck_confirm` 二次确认。
- **字幕条 S17（P1）**：`SubtitleStrip` 只读收集 `SubtitleSource.cues`（`StateFlow<SubtitleCue(startMs,endMs,zh,en)>`，按当前 `AppLanguage` 取文本）；`FakeSubtitleSource` 按 S18 样片时间轴每 3–6 s 推一条双语 cue，时序由 `FakeSubtitleSourceTest` 用假时钟断言；`C` 或控制条开关显隐；真实 HoloVoice 网络字幕经本地接口接入、转写 deferred，故 Manifest 无 `INTERNET`。

### 3.10 输入等价映射表（冻结基线）

| 操作 | 裸手眼手 | 手柄 | 物理键盘 |
| --- | --- | --- | --- |
| 按钮/开关/滑块/卡片 | 注视 hover + 捏合 | 射线指向 + 扳机 | `Tab` 焦点 + `Enter/Space`；滑块聚焦后 `←/→`（Shift 加倍） |
| 打开 PDF/图片/样片 | 首页 CTA 捏合 | 射线 + 扳机 | `Tab` 到 CTA + `Enter`；样片卡为首页默认焦点 `Enter` |
| 上一页 / 下一页 | 画布左/右热区捏合 | 射线点热区 + 扳机；摇杆左右 | `←`/`PageUp`；`→`/`PageDown`/`Space` |
| 首页 / 末页 | 控制条首末按钮 | 射线 + 扳机 | `Home` / `End` |
| 缩略图跳转 | W2 缩略图捏合 | 射线 + 扳机 | `Tab` 进入条 + `←/→` 移焦 + `Enter` |
| 开关 W2 演讲者窗 | W1 顶栏按钮 | 射线 + 扳机 | `P` 开/关；W2 获焦时 `Esc` 关 |
| 备注编辑 / 保存 | 编辑器捏合唤起系统 IME | 射线点编辑器 + 扳机 | 直接输入；`Ctrl/Cmd+S` 立即保存 |
| 计时暂停继续 / 重置 | W2 计时按钮捏合 | 射线 + 扳机 | `T` / `R` |
| 激光移动 / 点亮 | 注视落点；捏合按住点亮 | 射线瞄准；按住扳机点亮 | 按住 `L` 后 `←/→/↑/↓` 移动（Shift 粗调） |
| 聚光灯开关 / 移动 / 半径 | 工具按钮 + 注视移动 | `O` 切换；射线移动；设置滑块调半径 | `O` 切换；方向键移动；设置内 `←/→` 调半径 |
| 白纱切换（S10 P1） | 「白纱」按钮捏合 | 按钮 + 扳机 | `B` |
| 书签增删 / 列表（S11 P1） | W2 书签按钮/列表项 | 射线 + 扳机 | `K` 切换当前页；列表 `Tab`+`Enter`；`Esc` 关面板 |
| 字幕条显隐（S17 P1） | 字幕开关 | 按钮 | `C` |
| 语言切换 / 设置 | 顶栏「中/EN」/ 齿轮 | 射线 + 扳机 | 语言 `Tab`+`Enter`；设置 `S` 开、`Esc` 关 |
| 提示卡 / 确认卡 / 引导 | 卡片按钮捏合 | 射线 + 扳机 | `Enter` 主按钮；`Esc` 取消/跳过；`Tab` 切换 |
| 返回 / 退出 | 系统返回手势 | 手柄 B/Y | `Esc`（按 3.11 返回优先级） |

> 仲裁注记：全局字母键仅在非文本焦点且对应功能在当前切片启用时由 `SlideKeyRouter` 消费；P0 包不注册 P1 键（`B`/`K`/`C` 与图片导入入口），不留死键。`L` 为按住态（ACTION_DOWN 进入移动、ACTION_UP 退出），其余为单次切换；`SlideKeyRouterTest` 用构造 `KeyEvent` 覆盖重复事件忽略、文本焦点让位、P0 切片下 P1 键不消费。

### 3.11 空态、错误状态与中文文案示例

所有提示为完整中文句子 + 可执行下一步，经 `SlideStrings` 双语键表（S16 `I18nParityTest` 锁定 zh/en 键集合与 `{n}`/`{s}` 占位符一致，main 源码无中文字面量）；异常用 W1 底部状态条、W2 小字或非阻断卡片，不用弹窗式错误打断演讲。

| 键 | 中文文案（zh） | English（en） |
| --- | --- | --- |
| `home_empty_title` | 还没有课件，打开第一个 PDF 或试试原创样片 | No decks yet — open a PDF or try the sample deck |
| `import_progress` | 正在复制课件 {done}/{total}… | Copying deck {done}/{total}… |
| `import_partial` | 已导入 {ok} 页，{bad} 个文件无法读取，可查看导入报告 | Imported {ok} pages; {bad} files unreadable |
| `tree_grant_lost` | 文件夹授权已失效，请重新选择图片文件夹 | Folder access expired — choose the folder again |
| `pdf_open_failed` | 无法打开这个 PDF，文件可能已损坏或受密码保护；请重新导出为普通 PDF 后重试 | Cannot open this PDF; it may be corrupt or encrypted |
| `page_render_failed` | 第 {n} 页渲染失败，已显示占位页，可翻到其他页或重新导入 | Page {n} failed to render; placeholder shown |
| `notes_corrupt_recovered` | 备注数据损坏，已从备份恢复 | Notes data was corrupt; restored from backup |
| `resume_prompt` | 回到第 {n} 页？ | Resume at page {n}? |
| `timer_overtime` | 已超时 {s} 秒 | Overtime by {s}s |
| `veil_risk` | 暗光环境下白纱较亮，可能刺眼；可改用激光或聚光灯 | The white veil is bright in dark rooms; try laser or spotlight |
| `delete_deck_confirm` / `clear_data_confirm` | 删除课件：将删除本应用内副本及备注、书签与统计，不会删除设备原文件。清除全部数据：所有课件副本、备注、书签与统计将不可恢复 | Deletes the in-app copy and its data; original files are untouched / Clear all data is irreversible |

空态清单：首页空库双 CTA + 样片卡；W2 备注空（占位文案 + 光标）；书签空 `bookmarks_empty`「还没有书签，按 K 或点书签图标标记当前页」；缩略图未就绪为骨架、失败为带页码占位；字幕无 cue 不占位；导入队列空闲时状态条显「就绪」。错误分级：单页渲染失败、单个坏图、树授权失效为可恢复内联态（重试/重选）；notes/resume JSON 损坏走 `.bak` 恢复并在状态条告知；私有目录不可写为全屏错误卡 +「重试」，任何错误不崩溃、不丢库。

---

## 4. 多窗口方案
### 4.1 窗口拓扑与信息架构

SlideSpace 是**纯 Planar 面板应用，不使用 Stage/Full Space、不做 MR 锚定**：演讲全部在 Shared Space 的 W1+W2+Subwindow 完成，真实光照交给 Spatial SDK 场景，纯白液态玻璃在真实环境光下成立；不引入未验证的 Stage 多表面同屏风险。W1+W2 同屏满足大赛多窗口红线，且「W1 翻页 → W2 当前页/备注/计时同次更新」是评委无需解释即可验证的多窗口价值。

**W1 线框（1280×720 dp）**：顶栏 `[空间课件 SlideSpace] … [演讲者窗 P] [白纱] [书签] [字幕] [中/EN] [齿轮]`；主区为 16:9 白画布（左右各 12% 透明翻页热区，中央叠激光/聚光灯 Canvas；续播卡与白纱风险行以玻璃浮层出现）；底部控制条 `[‹ 上一页] [第 n/N 页] [下一页 ›] [激光] [聚光灯] [白纱] [计时 mm:ss]`；最底部为字幕条（仅有 cue 时占位）。窗口缩到最小 960×540 时控制条可折为两行但所有按钮热区仍 ≥ 60 dp，画布始终 16:9 fit 不裁切页面。

**W2 线框（1000×760 dp）**：顶栏 `[演讲者窗 · {deckName}] [关闭]`；左 62% 为当前页 + 下方下一页缩略；右栏为备注编辑器 + 计时卡（数字/目标/超时文字/暂停/重置）；底部为缩略图条 + 书签入口与书签列表面板。**设置 Subwindow（380 dp）** 分组：语言（中文/English 分段，即时切换）；激光颜色（青/红/琥珀 3 色选择，带色块 + 文字）；聚光灯大小滑块（8–25%）；计时目标滑块（30–300 s）；显示偏好（大字号三档、实底高对比、减少动效、触觉开关，对齐第 1 章设计基调）；清除全部数据（柔红文字 + 二次确认环，确认后删 `filesDir/slidespace/` 全部 deck 与 JSON 并回到样片/空态）；关于（版本、MIT、仓库 `Boulea7/slidespace-xr`、第三方许可与素材致谢；无网络故不发起任何请求）。所有项无死按钮，P1 功能在 P0 包中整组隐藏。

### 4.2 状态共享、生命周期与焦点规则

进程结构（与 musicspace-xr 同构）：`SlideApplication → SlideAppContainer`（进程单例）持有唯一 `SlideController`（`StateFlow<SlideState>`，注入时钟，所有表面只 collect 与 dispatch `SlideIntent`）；Controller 下挂 `DeckImporter`/`DeckLibrary`（`filesDir/slidespace/decks/<sha256>.<ext>`）、`PdfDeckRenderer`（一个实例 + 一条单线程 executor，`openPage → render → close` 包在 finally，一次只开一页，绝不在主线程渲染）与 `PageCache`（页缓存 ≤48 MB、缩略 ≤16 MB 字节有界 LRU，驱逐位图 recycle/复用）、`NotesStore`/`BookmarkStore`/`ResumeStore`/`DwellTimer`（`<kind>/<sha256>.json` 原子写 + `.bak`）、`SlideI18n`/`SettingsStore` 与 `SubtitleSource`（接口 + `FakeSubtitleSource`）。W1 Audience（`DefaultWindowContainer`）、W2 Presenter（`WindowContainer(id="presenter")`）与设置 Subwindow 同进程同单例；W2 只读 collect 并经同一 Controller 发编辑/跳转 intent，不持有任何第二份状态。

- **W2 开关**：W1 按钮或 `P` 经 `LocalSpatialNavigator.openWindowContainer("presenter","presenter",Bundle())` 打开（`runCatching` 兜底）并置 `state.presenterOpen=true`；关闭调 `closeWindowContainer` 并置 false；开关幂等，禁止在点击回调里 `new` 容器。
- **关闭 W2 的语义（关键）**：关 W2 只销毁 W2 组合与其收集器，**不停止演讲**——`SlideController`、`DwellTimer`、`PdfDeckRenderer`/`PageCache` 与 W1 画布全部存活，当前页与计时继续；备注已按 500 ms 防抖/失焦/`onStop` 落盘；重开 W2 恢复同一页、备注全文、缩略条焦点与滚动位置、计时快照。系统标题栏关闭与 `Esc`/手柄 B 走同一 `PresenterClosed` intent。soak 中开关 30 次核对窗口/Activity 数恒定、渲染单线程 executor 不随 W2 创建或泄漏。
- **焦点规则**：系统空间焦点决定 gaze/ray 命中；键盘焦点走 Compose 焦点链，W1/W2 根预览键处理器都路由到同一 `SlideKeyRouter`，故物理键盘在任一窗口获焦时都能翻页与开/关 W2；备注编辑器获焦时全局键让位（见 3.1）。打开 W2 后系统焦点可能落到 W2，此时 `←/→` 翻页仍由 W2 根处理器转发 Controller 并同步 W1；`P` 在 W2 获焦时关闭 W2。
- **返回优先级**（`BackHandler` + `OnBackInvokedCallback`，手柄 B/Y 与 `Esc` 同一处理器；Activity `configChanges` 覆盖全部配置变化、`launchMode=singleTask`）：系统 IME 收起 → 最上层弹层（确认卡/导入报告/书签列表/续播卡/三步引导）→ 设置 Subwindow → W2 Presenter → W1 根（首页或画布）→ 再返回 = 系统关闭应用；三步引导屏 1 的返回直接退出应用。
- **生命周期落盘**：`Activity.onStop`（摘头显、切应用、窗口失活）→ Controller 暂停 `DwellTimer`、结算当前页 dwell、写 Resume 并强制 flush 各 Store；`onStart` 重新 collect StateFlow 刷新。语言切换只改 `SlideI18n.language` StateFlow 与 `LocalDensity` 字号覆盖，不调用 `setApplicationLocales`、不重建 Activity/窗口。
- **截图与真机边界**：Roborazzi 只渲染 W1/W2 的纯 Compose 内层树（注入 fixture `SlideState` 的 `AudienceScreen`/`PresenterScreen`）与叶子组件（`SlideTokens` 色板、`LaserCanvas`、`SpotlightCanvas`、`NotesEditor`、`ThumbnailStrip`、`SubtitleStrip`）及 zh/en 双语叶子树；Spatial 容器真机帧、W1+W2 同屏、眼手/手柄链路与连续 30 分钟无崩溃 soak 由头显/模拟器检查写入 soak 报告，A4 单页 120 ms 渲染仅为真机闸门目标，不在单测或本文表述为已验证结论。
---
## 5. 架构
### 5.1 技术栈与选型
选定原生 Kotlin Spatial Compose（PICO Spatial SDK **6.3.4**，Kotlin 2.1.20 / AGP 8.13.2 / Gradle 8.13，壳与工具链对齐已完成的 `musicspace-xr`）：PDF 用系统 `android.graphics.pdf.PdfRenderer`，图片用 `BitmapFactory` + SAF/DocumentsContract，持久化用平台 org.json + 原子写；**零 NDK、零网络库、零运行时权限**。不引入 PDFBox-Android（系统 PdfRenderer 已满足按需渲染）、Apache POI（PPTX 保真与 Android 体积/方法数不确定，PPTX 导入已 deferred；稳妥路线是宿主端 LibreOffice 转 PDF，不捆绑外部进程进 APK）、Unity/WebSpatial（矩阵 Kotlin 双窗、JVM 测试与 Roborazzi 链路不可复用）、Room/DataStore/Coil（JSON + 私有副本 + 自研字节 LRU 足够）。

### 5.2 模块布局与文件路径（新建仓 `slidespace-xr`，仓库 `Boulea7/slidespace-xr`，包名 `io.github.boulea7.slidespace`）
根目录：`LICENSE`（MIT, Copyright (c) 2026 Boulea7）、`THIRD_PARTY_NOTICES.md`、`ASSET_CREDITS.md`、`README.md`、`PRIVACY.md`、`vibelab.yaml`、`build.gradle.kts`、`settings.gradle.kts`、`gradle/libs.versions.toml`、`gradle/wrapper/`（8.13）；`tools/` 含 `vibelab_check.py`(+`vibelab_rules.json`+测试)、`spatial-lint/`（零依赖 Node，自 pico-space-pro-kit-claude 复制）、`make_app_icons.py`（原创 R1001 三层图标）、`make_store_assets.py`、`check_assets.py`；`scripts/` 含 `check-ip-gate.sh`、`zero-leak-audit.sh`、`verify-licenses.sh`；`store/` 含 `icon-1024.png|jpg`、`poster-2560x1440.jpg`、`square-poster-1024.jpg`、`detail-1..5.jpg`、`screens/`、`README.md`。
`app/src/main/AndroidManifest.xml`：MainPlanarWindow 默认 `1280x720` dp 与 `style=1 Form.Planar`、`materialbackground=1`；`presenter` 容器 meta；`ACTION_VIEW`/`ACTION_SEND` 的 `application/pdf` 与 `image/*` intent-filter；`pico.spatial.use_experimental_api=1`；R1001 `icon.3d.list`/`icon.sdf.list`；`allowBackup=false`；**无 `INTERNET`、无任何 `<uses-permission>`**。`app/src/main/res/`：`values/strings.xml`（zh 默认）、`values-en/strings.xml`（仅 app_name）、`drawable/` 自绘 VectorDrawable、`drawable-nodpi/icon_3d_layer_0..2.png` 与 `icon_3d_sdf_0..2.png`、`mipmap-xxxhdpi/ic_spatial_launcher.png`、`values/drawables_3d.xml`；`assets/legal/` 放 `MIT.txt`、`third_party.md`。
主包 `app/src/main/kotlin/io/github/boulea7/slidespace/`：`SlideApplication.kt`；`platform/`（`SlideActivity.kt` configChanges 全配置 + singleTask + OnBackInvoked、`SlideAppContainer.kt` 进程单例装配、`IntentIngress.kt` 取 VIEW/SEND URI）；`app/`（`SlideController.kt` 唯一 StateFlow、`SlideState.kt`、`SlideIntent.kt`、`SlideKeyRouter.kt` 纯 Kotlin 键位仲裁）；`domain/`（`SlideDeck.kt`、`DeckKind.kt`、`NormalizedPoint.kt`、`PointerMath.kt`、`DwellTimer.kt`、`Clock.kt` 注入单调时钟、`NaturalOrder.kt`，全部纯 Kotlin 不 import Android）。
`import/`（`DeckImporter.kt`、`UriSource.kt` 四值 SAF_DOC/SAF_TREE_CHILD/ONE_SHOT/ASSET_SAMPLE、`FolderEnumerator.kt`、`ImageSlidePlanner.kt` 负责 inJustDecodeBounds/inSampleSize、`ImportQueue.kt`、`ImportReport.kt`）；`render/`（`PdfDeckRenderer.kt` 单实例+单线程 executor、`PageCache.kt` 双字节 LRU、`BitmapPool.kt`、`RenderWidthPolicy.kt`、`ImagePageDecoder.kt`）；`data/`（`JsonAtomicStore.kt`、`NotesStore.kt`、`BookmarkStore.kt`、`ResumeStore.kt`、`DwellStatsStore.kt`、`DeckLibrary.kt` 管 decks-index.json、`SettingsStore.kt`、`SlideSettings.kt`）。
`subtitle/`（`SubtitleSource.kt` 接口、`SubtitleCue.kt`、`FakeSubtitleSource.kt`）；`sample/`（`SampleDeckContent.kt` 10–12 页双语代码内容、`SamplePdfBuilder.kt` 用 PdfDocument 生成）；`i18n/`（`SlideStrings.kt`、`SlideI18n.kt`）；`tokens/`（`SlideTokens.kt` 纯白液体玻璃色值/字号/圆角/热区、`SlideTheme.kt`、`SlideIcons.kt`）；`spatial/`（`SpatialHapticFeedback.kt` 复制自 musicspace-xr，保留 MIT 文件头）。
`ui/`：`SlideRoot.kt`；`audience/`（`AudienceScreen.kt`、`SlideCanvas.kt`、`PageImage.kt`、`LaserCanvas.kt`、`SpotlightCanvas.kt`、`BlankVeil.kt`、`AudienceControls.kt`、`SubtitleStrip.kt`、`ResumeCard.kt`）；`presenter/`（`PresenterScreen.kt`、`CurrentPagePane.kt`、`NextPageThumb.kt`、`NotesEditor.kt`、`TimerCard.kt`、`ThumbnailStrip.kt`、`BookmarkPanel.kt`）；`home/`（`HomeScreen.kt`、`RecentDeckCard.kt`、`ImportBar.kt`、`OnboardingSteps.kt`）；`settings/SettingsSubwindow.kt`；`components/`（`ConfirmCard.kt`、`StatusBanner.kt`、`UiKit.kt`）。测试：`app/src/test/kotlin/...` JVM 单测与 Roborazzi 截图（清单见 5.10）、`app/src/androidTest/kotlin/...` 设备测试（Manifest 契约、私有副本 PdfRenderer、SAF 导入）。

### 5.3 分层、线程与依赖方向
依赖方向 `platform → ui → app(controller) → domain → import/render/data/subtitle/sample(适配器)`；domain 与键位/几何/排序内核纯 Kotlin、时钟与路径注入，JVM 可测；UI 只 collect `StateFlow<SlideState>` 并 dispatch `SlideIntent`，不直接碰 PdfRenderer/ContentResolver/文件。线程：主线程只做 Compose 与状态归约；单线程 `Executor("slidespace-io")` 串行做导入复制、JSON 写盘、样片 PDF 生成与图片解码；**另设**单线程 `Executor("slidespace-pdf")` 专供唯一 `PdfDeckRenderer`（渲染与导入 IO 互不阻塞、各自串行）；禁止主线程文件 IO 与位图/PDF 渲染。`onStop` 发 `OnStop` intent：Controller 结算当前页 dwell、写 Resume，并令各 Store 在 IO 线程强制 flush（500 ms 防抖写 + 显式 flush 双保险，`am force-stop` 不丢已输入备注与续播位置）。

### 5.4 SlideController 单一状态
`SlideController` 持有唯一 `MutableStateFlow<SlideState>`（对外只读 `state`），intent 经单消费者队列在主线程归约：`reduce(intent, state)` 为纯状态转移，副作用（Store/Renderer/窗口）在归约后调用；W1、W2、设置 Subwindow 与 Augment 胶囊收集同一实例，不存在第二份页码或计时。核心状态：

```kotlin
data class SlideState(
  val phase: Phase = Phase.HOME,                  // HOME | IMPORTING | DECK
  val language: AppLanguage = AppLanguage.ZH,      // zh-CN 默认 | en-US
  val settings: SlideSettings = SlideSettings(),   // laserColor/spotRadiusFraction/timerTargetSeconds/textScale/haptics
  val decks: List<DeckSummary> = emptyList(),     // 最近库，读 decks-index.json
  val deck: SlideDeck? = null, val currentIndex: Int = 0, // 0-based，全应用唯一页码
  val pageStates: Map<Int, PageLoad> = emptyMap(), // READY | LOADING | FAILED
  val notesDraft: String = "", val notesSavedAtMs: Long? = null,
  val timer: TimerSnapshot = TimerSnapshot(),      // pageEnteredAtNs/accumulatedMs/running/overtimeSec
  val bookmarks: Set<Int> = emptySet(), val resumePromptPage: Int? = null,
  val pointerTool: PointerTool = PointerTool.NONE, val laserPoint: NormalizedPoint? = null, // NONE|LASER|SPOTLIGHT 互斥，共用落点
  val blankVeil: Boolean = false,                  // 白纱遮屏 White veil，半透明白玻璃，永不为黑
  val subtitleVisible: Boolean = false, val presenterOpen: Boolean = false, val settingsOpen: Boolean = false,
  val onboardingDone: Boolean = false, val importProgress: ImportProgress? = null, // done/total/labelKey
  val banner: StatusBanner? = null, val confirm: ConfirmRequest? = null,
)
```

Intent 闭集：`OpenPdf(UriSource)`、`OpenImages(List<UriSource>)`、`OpenTree(UriSource)`、`OpenSample`、`OpenDeck(hash)`、`Flip(delta, InputSource)`、`JumpTo(index)`、`NotesChanged(text)`、`SaveNotesNow`、`TimerPauseToggle`、`ResetPageTimer`、`ToggleBookmark`、`ToggleBlankVeil`、`SetPointerTool`、`MovePointer(NormalizedPoint?)`、`UpdateSettings(SlideSettings)`、`SetLanguage`、`ToggleSubtitle`、`SetPresenterOpen(Boolean)`、`SetSettingsOpen(Boolean)`、`ResumeAt(index)`、`StartFromFirst`、`DeleteDeck(hash)`、`ClearAllData`、`DismissBanner`、`Confirm`、`OnStop`。不变量：`currentIndex ∈ 0..pageCount-1`；`Flip/JumpTo` 先结算 `DwellTimer` 上一页、写 Resume，再改页并带 `pageVersion` 请求渲染，过期结果只入缓存不发布；关闭 W2 只置 `presenterOpen=false`，不停止计时/渲染/演讲。`SlideControllerTest` 用假 Clock、临时目录与 fake Renderer 断言翻页单调、dwell 结算、resume 落盘、W2 开关不改页码。

### 5.5 PdfDeckRenderer 线程与页面生命周期

`PdfDeckRenderer` 为进程级单例包装，内部持有当前 `ParcelFileDescriptor` 与 `android.graphics.pdf.PdfRenderer`，所有调用只提交到 `pdfExecutor`（单线程）。`openDeck(file)` 在该线程先关闭旧 PdfRenderer 与旧 PFD，再 `ParcelFileDescriptor.open(file, MODE_READ_ONLY)`（私有副本可 seek）并构造 `PdfRenderer(pfd)`，`pageCount` 由其读取。单次请求生命周期：

```kotlin
fun requestPage(index: Int, canvasPhysicalWidthPx: Int, wantThumb: Boolean, version: Long) = pdfExecutor.execute {
  var page: PdfRenderer.Page? = null
  try { page = pdf.openPage(index)               // 同一时刻至多一个 Page 打开
    val w = RenderWidthPolicy.width(page.width, canvasPhysicalWidthPx, wantThumb) // min(1920, 物理宽)
    val h = (w.toLong() * page.height / page.width).toInt().coerceAtLeast(1)
    val cfg = if (wantThumb) Bitmap.Config.RGB_565 else Bitmap.Config.ARGB_8888 // 绝不 HARDWARE
    val bmp = Bitmap.createBitmap(w, h, cfg)
    page.render(bmp, null, null, PdfRenderer.Page.RENDER_MODE_FOR_DISPLAY)
    cache.put(if (wantThumb) CacheKind.THUMB else CacheKind.PAGE, index, bmp)
    controller.publishPage(index, bmp, version)      // 主线程发布；version 过期则 UI 丢弃
  } catch (t: Throwable) { controller.publishPageFailed(index) }
  finally { runCatching { page?.close() } }          // openPage→render→close 必在 finally
}
```

纪律：绝不在主线程 `openPage/render`；单 executor 串行保证一次只开一页、`Page` 不跨请求持有；渲染宽 `w = min(1920, canvasPhysicalWidthPx)` 等比缩放（缩略宽 320、W2 下一页缩略 360），宽度按 128 px 分档合并缩放拖动中的请求；加密/损坏 PDF 抛异常 → `pdf_open_failed`/`page_render_failed` 占位页，不崩。**A4 单页 120 ms 是 Day9 真机闸门目标（soak 报告记 p50/p95），不是已验证承诺，也不进单测断言。** 设备测试在 Space Pro 用 S18 样片与 12 页以上 PDF 连续翻 100 次，核对无 Page/PFD 泄漏（fd 计数）。

### 5.6 PageCache 字节预算与驱逐

`PageCache` 用两个 `LinkedHashMap(accessOrder=true)` LRU，按 `bitmap.allocationByteCount` 计字节：页缓存上限 **48 MB**（`PAGE_CACHE_BYTES=48L*1024*1024`）、缩略缓存上限 **16 MB**（`THUMB_CACHE_BYTES=16L*1024*1024`），按字节而非条数。`put` 后超预算即从最久未用驱逐至预算内；单张位图超过整池时不缓存、当前页直接发布。驱逐处置：未发布过（`published=false`）的位图立即 `recycle()` 或交 `BitmapPool`（按 `宽×高×config` 分桶、每桶至多 4 张复用）；已发布给 Compose 的位图登记 InUse，由 `PageImage` 在下一帧替换或 `onDispose` 回调 `releaseBitmap` 后再 recycle/回池，杜绝回收仍被 `ImageBitmap` 引用的位图。`get` 命中移 MRU；`clear()`（清除全部数据）回收缓存与池内全部位图。`PageCacheTest` 用真实小 Bitmap/字节桩断言预算边界、LRU 驱逐顺序、两池独立、in-use 不被 recycle；`SoakSimulationTest` 跑 100 页循环加窗口缩放重渲染，断言缓存字节恒不超预算。

### 5.7 DeckImporter 复制与哈希流程（SAF 与一次性 URI 的区别）

`DeckImporter.import(source, report)` 在 `slidespace-io` 串行执行。流程：
1. 经 `ContentResolver.openInputStream` 读源，先写 `decks/.tmp-<uuid>`，64 KB 缓冲边复制边 `MessageDigest("SHA-256")` 得内容哈希与字节数；多图组对每张图算哈希，再把有序 `fileSha` 行摘要为 deckHash。
2. 单文件 deck（PDF/单图）规范副本为 `decks/<sha256>.<ext>`（ext 由 MIME+显示名归一：pdf/jpg/png/webp）；目标已存在且大小一致则删临时文件复用——同一字节二次导入命中同一副本与同一哈希键下的 notes/bookmarks/resume/dwell。多图组为目录 `decks/<deckHash>/`，页文件 `%04d_<fileSha8>.<ext>`（从 `0001` 起，序=选择顺序或自然排序），附 `deck.json`（页清单、每页 sha 与宽高）。
3. `tmp` flush + `fd.sync()` 后 rename 成目标。授权区分（承重纪律）：对 `SAF_DOC` URI 与 `ACTION_OPEN_DOCUMENT_TREE` 的**树 URI** 调 `takePersistableUriPermission(uri, FLAG_READ)`（树授权取 tree URI 而非子文档），一律 `runCatching`，失败只记 `persistFailed` 与报告行，**永不阻断导入**；`ONE_SHOT`（VIEW/SEND）URI 只读一次、复制完成即不再访问，不依赖授权寿命，记 `uriKind=oneShot`；`SAF_TREE_CHILD` 经 `DocumentsContract.buildChildDocumentsUriUsingTree` + `query`，按 `COLUMN_MIME_TYPE` 筛 `image/*`（jpeg/png/webp/avif），`NaturalOrder` 排序（数字段按数值，`NaturalOrderTest` 锁 `2.jpg < 10.jpg`）；遇 `SecurityException` 或持久权限丢失抛 `TreeGrantLost`，UI 出 `tree_grant_lost` 中文引导与「重新选择文件夹」按钮，不静默清空。
4. 页数探测：PDF 经 pdf 线程用 `PdfRenderer` 开私有副本读 `pageCount`；图片逐张 `inJustDecodeBounds` 读边界，`ImageSlidePlanner` 按目标渲染宽算 `inSampleSize`（2 的幂向下取整）后解码，大图不全尺寸入内存。
5. 经 `JsonAtomicStore` 写 `decks-index.json`（`DeckSummary(id=sha256|deckHash, kind=PDF|IMAGES, sourceName, sizeBytes, pageCount, importedAtEpochMs, lastOpenedAtEpochMs, uriKind, persistFailed)`）；`ImportQueue` StateFlow 发 `done/total` 进度；坏文件（不支持/解码失败/损坏）进 `ImportReport` 列原因且不阻塞其余，完成给 `import_partial` 摘要与一次轻触觉；返回 `SlideDeck` 由 Controller 打开并走 S12 续播判定。删除课件只删 `decks/` 本应用副本与该哈希四类 JSON，绝不触碰用户 SAF 原文件。

### 5.8 NotesStore 原子 JSON 格式（含示例）

notes/bookmarks/resume/dwell 四类按哈希 JSON 共用 `JsonAtomicStore` 写纪律：写 `<dir>/<sha256>.json.tmp` → `flush()` + `FileDescriptor.sync()` → 旧主文件复制为 `<sha256>.json.bak` → `renameTo` 主文件；读取顺序主 → `.bak` → 两者皆坏则改名 `<sha256>.json.corrupt-<epochMs>` 隔离、空数据启动并出 `notes_corrupt_recovered` 状态条。`notes/<sha256>.json` 示例：

```json
{
  "schemaVersion": 1,
  "deckSha256": "9f2c7a1e4b6d0e",
  "updatedAtEpochMs": 1796350200000,
  "notes": {
    "0": "开场三句：为什么做 SlideSpace；先打开原创样片。",
    "3": "激光演示页：按住 L 移动光点，讲射线映射，约 40 秒。",
    "7": "Q&A 预案：PPTX 转换走宿主端 LibreOffice，不捆绑进 APK。"
  }
}
```

键为 0-based 页索引字符串，空备注页不入表；`NotesStore` 提供 `load(sha)`、`saveDebounced(sha, page, text)`（停笔 500 ms 合并，IO 单线程）、`flush()`（失焦、`Ctrl/Cmd+S`、`onStop` 立即写）。同构文件：`bookmarks/<sha>.json` = `{"schemaVersion":1,"pages":[0,3,7]}`；`resume/<sha>.json` = `{"schemaVersion":1,"pageIndex":5,"updatedAtEpochMs":1796350200000}`；`dwell/<sha>.json` = `{"schemaVersion":1,"perPageMs":{"0":12300,"3":41200},"totalMs":53500}`。`NotesStoreTest` 用临时目录断言往返一致、主文件截断后从 `.bak` 恢复、双坏隔离、防抖合并只写一次；「清除全部数据」删除整个 `filesDir/slidespace/` 后重建 `decks/ notes/ bookmarks/ resume/ dwell/` 空目录。

### 5.9 PointerMath 射线到幻灯片坐标公式

`PointerMath` 为纯 Kotlin：输入射线（原点 `O`、单位方向 `d`）与画布平面，输出 `NormalizedPoint(x,y∈[0,1]，原点左上)`；平行/背向返回 `null`。Compose 指针路径直接给画布局部像素 `(px,py)` 与尺寸 `(cw,ch)`：`u=clamp(px/cw,0,1)`、`v=clamp(py/ch,0,1)`。手柄/眼动射线路径先用画布 `LayoutCoordinates` 逆变换把射线变到画布局部系（平面 `z=0`，矩形 `[0,cw]×[0,ch]`）：

```
t = -O'.z / d'.z；  |d'.z| < 1e-6 或 t < 0 → null
Q' = O' + t·d'
u = clamp(Q'.x / cw, 0, 1)；  v = clamp(Q'.y / ch, 0, 1)
```

等价世界空间形式：画布中心 `P0`、朝观众单位法线 `n`、画布内右向量 `r` 与向下向量 `vDown`（单位正交）、物理宽高 `Wm,Hm`：`t=((P0-O)·n)/(d·n)`，`Q=O+t·d`，`u=clamp(((Q-P0)·r)/Wm+0.5,0,1)`，`v=clamp(((Q-P0)·vDown)/Hm+0.5,0,1)`。激光与聚光灯圆心消费同一 `NormalizedPoint`；聚光灯半径 `ρ` 为画布宽比例（设置 0.08–0.25，默认 0.14），Canvas 内 `radiusPx = ρ·cw`，圈外覆 alpha≈0.55 中性白玻璃压暗而非黑遮罩。`PointerMathTest` 断言四角 `(0,0)/(1,0)/(0,1)/(1,1)`、中心 `(0.5,0.5)`、平行与背向 null、越界 clamp；`LaserCanvas`/`SpotlightCanvas` 以构造点出 Roborazzi 截图。

### 5.10 测试与截图布局

JVM 单测在 `app/src/test/kotlin/io/github/boulea7/slidespace/`（`./gradlew testDebugUnitTest`）：`domain/PointerMathTest`、`NaturalOrderTest`、`DwellTimerTest`（假 Clock：翻页结算、暂停冻结、R 清当前段）、`DomainPurityTest`（domain 无 android import）；`import/DeckImporterTest`（临时目录 + fake UriSource：哈希命名、同内容去重、坏文件报告、ONE_SHOT 不调持久授权）、`ImageSlidePlannerTest`；`render/PageCacheTest`、`RenderWidthPolicyTest`；`data/NotesStoreTest`、`BookmarkStoreTest`、`ResumeStoreTest`、`JsonAtomicStoreTest`；`app/SlideControllerTest`、`SlideKeyRouterTest`（忽略 repeatCount、文本焦点让位、P0 切片不消费 P1 键）；`subtitle/FakeSubtitleSourceTest`（假时钟断言 cue 时序）；`sample/SampleDeckContentTest`；`i18n/I18nParityTest`（zh/en 键集合与 `{n}`/`{s}` 占位符一致、main 源码无中文字面量）；`manifest/ManifestContractTest`（无 INTERNET、无 uses-permission、窗口 meta 与 VIEW/SEND filter 齐全）；`state/SoakSimulationTest`（假时钟模拟 45 模拟分钟（2700 tick）翻页/渲染/缓存/落盘）。Roborazzi 1.49.0 + Robolectric 4.18.1 截图集：`screenshot/LaserCanvasScreenshotTest`、`SpotlightCanvasScreenshotTest`、`NotesEditorScreenshotTest`、`SlideLeafScreenshotTest`（tokens 色板、ThumbnailStrip、SubtitleStrip 及 zh/en 双语叶子树）；Roborazzi 只渲染纯 Compose 内层树，Spatial 容器真机帧、W1+W2 同屏与 30 分钟 crash-free soak 写入产品仓 `docs/soak-slidespace-<日期>.md`。

---
## 6. 依赖与许可证表

原则：运行时依赖面与 musicspace-xr/wordspace-xr 已验证基线对齐，**零 NDK、零 copyleft、零网络库、零运行时权限**；PDF/图片/SAF/JSON/触觉走 Android 平台 API 或矩阵自有 MIT helper；许可口径与 musicspace-SPEC §6（2026-12-04 读取本机仓与 LICENSE）一致。

| 依赖 / 资产 | 锁定版本 | 用途 | 许可证 | 核实来源 |
| --- | --- | --- | --- | --- |
| `com.pico.spatial:bom` + core/foundation/ui.platform/ui.foundation/ui.design | BOM **6.3.4** | Spatial Compose 根窗、`WindowContainer("presenter")`、`Subwindow(380dp)`、PICO design 控件、hover/捏合输入链 | PICO 开发者平台协议专有（Spatial SDK EULA），非 OSI；AAR 构建期从 PICO Maven 拉取，仓内不提交/不再分发二进制，README 写明需 PICO 开发者账号 | musicspace-xr `app/build.gradle.kts` 坐标；wordspace-xr `AndroidManifest.xml` meta；PICO 协议页 |
| Kotlin stdlib/Compose 插件/AGP/Gradle；`androidx.core:core-ktx` 1.13.0、`appcompat` 1.6.1、`annotation` 1.7.0 | Kotlin **2.1.20**、AGP **8.13.2**、Gradle **8.13** | 语言、Compose、构建与兼容 | Apache-2.0 | musicspace-xr `gradle/libs.versions.toml`、`gradle/wrapper` 与 THIRD_PARTY_NOTICES |
| Android 平台 API：`PdfRenderer`（API 21+）、`PdfDocument`、`BitmapFactory`、`ParcelFileDescriptor`、`DocumentsContract`/SAF、平台 `org.json`、`SharedPreferences`；触觉只经 PICO 控制器触觉端口（`SpatialHapticFeedback`），不用 `android.os.Vibrator`，以保持零 uses-permission | compile/target 35、min 32、仅 arm64-v8a | PDF 渲染与样片生成、图片降采样、私有副本 seek、文件夹枚举、原子 JSON、设置、触觉 | Android SDK 许可；AOSP 平台代码 Apache-2.0 | 官方 API 参考；minSdk 32 全覆盖 |
| `junit:junit` 4.13.2；`org.json:json` 20240303（仅 test） | 同左 | JVM 单测；测试 JSON（运行时用平台 org.json） | EPL-1.0（不进 APK）；JSON License（Public Domain 系） | musicspace-xr THIRD_PARTY_NOTICES |
| Robolectric 4.18.1 / Roborazzi + roborazzi-compose 1.49.0；AndroidX test core/ext-junit/runner 1.6.1/1.3.0/1.7.0（仅 test/androidTest） | 同左 | JVM 叶子树与双语截图、设备测试 | MIT / Apache-2.0 | musicspace-xr `app/build.gradle.kts` |
| `SpatialHapticFeedback` | 复制自 `musicspace-xr` | ≤20 ms 短触觉，设置可关 | MIT（Copyright (c) 2026 Boulea7），保留文件头与 LICENSE | musicspace-xr `app/src/main/kotlin/io/github/boulea7/musicspace/spatial/SpatialHapticFeedback.kt` |
| `tools/vibelab_check.py`、`tools/spatial-lint/` | 复制自 musicspace-xr / pico-space-pro-kit-claude | Vibe Lab 校验、空间 UI 静态门禁 | MIT | 两仓 LICENSE（MIT） |
| Noto Sans SC / Inter（仅海报脚本 `make_store_assets.py`，不打包 APK） | 资产库 `fonts-icons/fonts/` 快照 | 商店海报中文与数字排版 | SIL OFL 1.1（随附 OFL.txt） | `pico-asset-library/fonts-icons/fonts/noto-sans-sc/`、`inter/` |
| 启动器图标与全部 UI glyph；S18 样片内容与 PDF | `make_app_icons.py` + 自绘 VectorDrawable；`SampleDeckContent.kt`/`SamplePdfBuilder.kt` | R1001 三层图标、界面图标、内置原创课件 | **本项目原创 MIT**，无第三方图标/课件 | 脚本与 `res/drawable/` 产物可复现；`SampleDeckContentTest` + `check-ip-gate.sh` |

明确不引入（MVP 与 P1 均不进依赖面）：PDFBox-Android、Apache POI、Coil/Glide、Room/DataStore、OkHttp/Retrofit 及任何网络/分析/崩溃 SDK、NDK/CMake 原生库、GPL/LGPL/AGPL 代码、CC-BY-NC 素材。Day1 与 Day10 各执行 `./gradlew :app:dependencies --configuration debugRuntimeClasspath > build/deps.txt` 加 `scripts/verify-licenses.sh`；`zero-leak-audit.sh` grep 确认 main 源码无 `INTERNET`/网络库/分析 SDK；CI 跑 `I18nParityTest`、`ManifestContractTest` 与 `check-ip-gate.sh`；`.gitignore` 含 `*.aar`、`build/`、`.gradle/`、`local.properties`，不提交 PICO SDK 二进制。

---
## 7. 素材与资产方案（全部原创或平台/宽松许可，无第三方课件）

**7.1 应用图标（原创 PXRC-R1001 三层）**：`tools/make_app_icons.py` 用 Pillow 矢量原语加固定随机种子绘制（Pillow 仅工具依赖，不进 APK），语言与产品一致——layer_0 为不透明 1024² 背景（纯白到冷灰柔和渐变加品牌青 `#12B5AC` 浅光池，每像素 alpha=255）；layer_1 为一张纯白液体玻璃 16:9 课件卡（同心圆角、1dp 渐变反光边、浅投影）；layer_2 为原创 mark（青色激光点、两道翻页箭头与聚光圆环），自动 fit 进相对 layer_1 卡片 ≥14% 安全边距。脚本另产出 `icon_3d_sdf_0..2.png` 灰度深度掩码、`res/mipmap-xxxhdpi/ic_spatial_launcher.png` 扁平合成图标与 `store/icon-1024.png`、`icon-1024.jpg`、`poster-2560x1440.jpg`、`square-poster-1024.jpg`；`values/drawables_3d.xml` 注册 `icon.3d.list`/`icon.sdf.list`，矩阵图标检查须 PASS。全部界面图标（打开 PDF/图片、激光、聚光灯、白纱、书签、计时、设置、语言）用 `SlideIcons.kt` 集中的自绘 VectorDrawable，不用 emoji、不拷第三方图标集。

**7.2 S18 原创样片 deck（代码生成、零随包课件文件）**：样片不预置 PDF 资产；`SampleDeckContent.kt` 以纯 Kotlin 定义 10–12 页 `SamplePage`（中/英双标题、要点行、自绘示意图指令、激光演示坐标点），内容为 SlideSpace 功能导览与空间演讲方法（导入三入口、W1/W2/Subwindow 拓扑、四通道翻页、备注计时、激光聚光灯、白纱暗光风险、30 分钟 soak 与中英双语），全部原创，不含任何第三方课件或 IP 名称。`SamplePdfBuilder` 在 `slidespace-io` 线程用 `android.graphics.pdf.PdfDocument` 按 16:9（页面 960×540 pt）绘制白底、`SlideTokens` 色值与自绘流程框/窗口示意/坐标网格，输出到 `filesDir/slidespace/decks/<sha256>.pdf`，经 `DeckImporter` 登记索引后由唯一 `PdfDeckRenderer` 打开——样片与用户导入 deck 走完全相同的复制、哈希、渲染、缓存、备注与计时路径；`FakeSubtitleSource` cue 时间轴按样片页节奏每 3–6 s 推一条双语 cue。`SampleDeckContentTest` 断言页数 10–12、每页双语标题与至少一条要点非空、页码连续、门禁词 0 命中；同内容重复生成 SHA 一致。

**7.3 字体与排版**：应用内不打包字体，控件与正文用 PICO OS 系统无衬线（中文回退系统中文字体），计时数字与页码用 `FontFamily.Monospace` 等宽数字避免翻页跳动；字号集中在 `SlideTokens`，默认正文 ≥17 dp Medium+，大字号档 ×1.15/×1.3。商店海报与详情图脚本使用资产库 Noto Sans SC 与 Inter（均 SIL OFL 1.1，产物目录附 OFL.txt）排中文与拉丁数字；海报由 `tools/make_store_assets.py` 合成 Roborazzi 双语叶子树截图与 soak 真机帧，不使用任何第三方幻灯片截图或 §1.2 对比表中的对标产品画面。

**7.4 素材纪律与 store 交付**：不内置、不下载任何第三方课件（PPT/PDF/图片）、模板、图标包、音频或视频；用户课件只来自其本人 SAF/Intent 选择并复制到私有目录，应用无网络故无远程素材。`ASSET_CREDITS.md` 逐条登记原创图标脚本与产物（MIT）、S18 代码样片（MIT）、自绘 VectorDrawable（MIT）、海报字体（OFL + 资产库来源目录）、复制的矩阵工具与 `SpatialHapticFeedback`（MIT + 来源仓）；`THIRD_PARTY_NOTICES.md` 与应用内「设置 → 关于 → 第三方许可」（`app/src/main/assets/legal/third_party.md`）为同一份清单。`scripts/check-ip-gate.sh` 扫描 `app/` 与仓根物料中 §1.2 对比表的对标产品名、商店 id 与第三方 IP 词（`docs/` 规格目录白名单），0 命中才允许出包；`tools/check_assets.py` 保证台账与实际文件一一对应。`store/` 对齐 musicspace-xr：`icon-1024.png/jpg`、`poster-2560x1440.jpg`、`square-poster-1024.jpg`、`detail-1..5.jpg`（功能详情图，取自 Roborazzi 双语叶子树与真机 soak 帧）、`screens/` 原始截图与 `README.md` 物料口径；所有截图只出现 SlideSpace 自身界面与 S18 原创样片。
---
## 8. 数据与隐私（离线优先，哈希为唯一键）
### 8.1 存储布局：所有数据只在 `filesDir/slidespace/`，不引入 Room/DataStore
所有 JSON 经 `JsonAtomicStore`：写 `.tmp`（flush + `fd.sync()`）→ 旧主复制 `.bak` → rename；读取主 → `.bak` → 双坏改名 `*.corrupt-<epochMs>` 隔离并空数据启动。

| 路径 | 内容 / 键 | 纪律 |
| --- | --- | --- |
| `decks-index.json` | `DeckSummary` 列表：id、kind(PDF/IMAGES/SAMPLE)、sourceName、sizeBytes、pageCount、importedAt/lastOpenedAtEpochMs、uriKind(saf/saf_tree/oneShot/sample)、persistFailed | 导入/打开/删除后在 IO 线程原子重写，顺序即最近打开 |
| `decks/<sha256>.<ext>` | 单文件规范副本 pdf/jpg/png/webp；S18 样片 PDF 同在此路径 | sha256=复制流边读边算；同字节二次导入复用同文件与同哈希数据 |
| `decks/<deckHash>/` | 多图组 `%04d_<fileSha8>.<ext>`（从 0001 起，序=选择顺序或 NaturalOrder）+ `deck.json`（页清单/每页 sha 与宽高） | deckHash=有序 fileSha 行摘要；同序重导命中同目录 |
| `notes/<sha>.json` | `{schemaVersion:1,deckSha256,updatedAtEpochMs,notes:{"0":"…"}}`，键为 0-based 页索引字符串，空页不入表（格式示例见 §5.8） | 停笔 500 ms 合并写；失焦/Ctrl+S/onStop 立即 flush |
| `bookmarks/<sha>.json` / `resume/<sha>.json` | 书签 `{schemaVersion:1,pages:[0,3,7]}`；续播 `{schemaVersion:1,pageIndex:5,updatedAtEpochMs}` | 均原子写 + `.bak`；书签切换即写，resume 每次翻页与 onStop 写、重开出续播卡 |
| `dwell/<sha>.json` | `{schemaVersion:1,perPageMs:{"0":12300},totalMs:53500}` | 翻页/跳转/onStop 结算当前页后写；暂停不计 |
| `settings.json` | `SlideSettings`：language(zh-CN 默认/en-US)、laserColor(默认 `#12B5AC`，另 `#D24B5E`/`#B97E1F`)、spotRadiusFraction(0.14，0.08–0.25)、timerTargetSeconds(60，30–300 步进 5)、textScale(1.0/1.15/1.3)、highContrast、reduceMotion、hapticsEnabled、subtitleEnabled；另存 `onboarding.v1` 完成位与 `guideBarDismissed` | 500 ms 防抖原子写；杀进程保留；切语言不重建 Activity |
| 进程内存（不落盘） | `PageCache` 页池 ≤48 MB、缩略池 ≤16 MB 字节 LRU；`BitmapPool` 每桶 ≤4 张 | 进程死亡即释放；ClearAll 时 `clear()` 回收全部位图 |
### 8.2 哈希键口径
- 键只取**复制后规范字节**的 SHA-256（多图组取有序页哈希行的摘要），不用 SAF URI 或文件名做键：SAF 授权失效、原文件移动改名都不影响已导入 deck 与其四类数据；同一字节经 PDF/分享/文件夹不同入口导入即聚合到同一哈希，备注/书签/续播/dwell 自动延续。
- dwell 口径同 §3.8：注入单调时钟，进页记 `pageEnteredNanos`，结算 `perPageMs[index] += now-entered`；暂停冻结累计、`R` 只清当前页未结算段；超时=当前页累计超过 `timerTargetSeconds*1000`，只改呈现与文字，不自动翻页。
- 单 deck 四类 JSON 合计通常 < 20 KB；私有目录增长主要是用户课件副本（PDF/图片），删 deck 或清空即释放；应用自身 JSON/索引 ≤ 5 MB。
### 8.3 删除与清空
- **删单个课件** `DeleteDeck(hash)`：确认卡明示只删 `decks/` 内本应用副本与该哈希四类 JSON、同步重写 `decks-index.json`，**绝不触碰用户 SAF 原文件**；P0 包库入口随 S13(P1) 隐藏，但 intent、Store 与测试在 P0 即覆盖。
- **清除全部数据**（S14 P0，设置 Subwindow 内柔红项 + 二次确认环，破坏性间距 ≥24 dp）：确认后删除整个 `filesDir/slidespace/`（含所有 `.bak`/`.corrupt-*`）并重建 `decks/ notes/ bookmarks/ resume/ dwell/` 空目录；`PageCache.clear()` 与 BitmapPool 回收全部位图；Controller 归位 HOME、设置回默认、引导条与三步引导状态重置为首启体验；不影响设备原文件与其他应用。
### 8.4 网络与权限边界
Manifest 主源集无 `INTERNET`、无任何 `<uses-permission>`（`ManifestContractTest` 锁源码、androidTest 锁合并 Manifest）；CI grep 门禁确认 main 源码无 `HttpURLConnection|OkHttp|Retrofit|Coil|Firebase|Bugly|Sentry|Analytics`。无账号、无登录、无云同步、无在线分享、无崩溃/分析/广告 SDK、无远程字体或素材；S17 真实 HoloVoice 网络字幕 deferred，当前只有本地 `FakeSubtitleSource`。SAF/Intent 是系统选择器的只读授权，不申请存储权限、不扫描全盘；`takePersistableUriPermission` 仅对 SAF_DOC 与树 URI 尽力调用、`runCatching` 失败不阻断（一次性 VIEW/SEND URI 只读一次且已复制）；`android:allowBackup="false"`，数据不进系统云备份，卸载即清除。
### 8.5 `PRIVACY.md` 核心句（提交前落稿，与商店隐私问卷同口径）
> 空间课件 SlideSpace 是完全离线、MIT 开源的 PICO 课件播放器：不声明网络权限、不申请任何运行时权限，没有账号、统计、广告或崩溃上报 SDK，不收集、不上传课件内容与演讲数据。经系统文件选择器或分享打开的 PDF/图片会被复制到应用私有目录 `filesDir/slidespace/decks/`；备注、书签、续播位置与逐页停留时间仅以课件内容的 SHA-256 为键保存在同目录 JSON 中，写入带原子备份与损坏恢复。应用不会修改或删除你设备上的原始文件；可在「设置 → 清除全部数据」删除全部本地数据，或直接卸载应用。源码公开于 <https://github.com/Boulea7/slidespace-xr> 可审计，反馈走该仓库 GitHub Issues。
> **English:** SlideSpace is a fully offline, MIT-licensed PICO slide player with no INTERNET permission and zero runtime permissions, and no account, analytics, ads or crash SDK. Imported PDFs/images are copied into app-private `filesDir/slidespace/decks/`; notes, bookmarks, resume and dwell stats are local JSON keyed by the deck SHA-256 with atomic writes and `.bak` recovery. Original files are never altered or deleted. Settings → Clear all data or uninstall removes everything. Source: <https://github.com/Boulea7/slidespace-xr>.

---
## 9. 性能预算（90 Hz / 渲染闸门 / 内存 / 包体 / 启动）
设备依据同第 1 章：PICO Space Pro（B3110，SM8850P，16 GB LPDDR5X，双 4K Micro-OLED 90 Hz，Shared Space 多窗实测 `MemAvailable ~4.25 GB`，口径见 pico-space-pro-kit-claude `docs/SM8850P_OFFLINE_BENCHMARKS.md`）。本应用无模型、无 NDK、无视频解码，主要负载是 PDF 按需光栅化、图片降采样与 Compose Canvas。

| 维度 | 预算 / 目标 | 测量方法与门禁 |
| --- | --- | --- |
| 显示帧率 | 90 Hz 下 W1 翻页/激光移动与 W2 缩略条滚动稳态 App 帧 ≥ 80 fps；翻页与拖动段 `gfxinfo` 90 百分位帧 ≤ 11.1 ms、Janky < 5%；soak 无 ANR | `adb shell dumpsys gfxinfo io.github.boulea7.slidespace reset` 分段取 Total/Janky/90/95/99；`spacepro xr soak-test --package io.github.boulea7.slidespace --duration 1800 --interval 30 --json` |
| PDF 单页渲染（**头显闸门目标，非已验证承诺**） | 16:9 样片页全分辨率宽 `min(1920, 画布物理宽)`：p50 ≤ 120 ms、p95 ≤ 200 ms；缩略（页 320、下一页 360 宽，RGB_565）p95 ≤ 40 ms；缓存未命中翻页到全帧 ≤ 250 ms（骨架先行），缓存命中 ≤ 1 帧 | `PdfDeckRenderer` 纳秒计时入 soak 报告统计 p50/p95；Day9 真机闸门，超标先做相邻页预取/128 px 宽分档/降配置，结论回写本文；**不进 JVM 断言** |
| 线程纪律 | `openPage → render → close` 只在唯一 `slidespace-pdf` 单线程 executor、一次只开一页、finally 关 Page；主线程零 PdfRenderer/零文件 IO/零大图解码；导入复制与 JSON 在 `slidespace-io`，两 executor 互不阻塞 | 代码审查 + `PdfRendererInstrumentedTest` 100 页次 fd 计数；logcat 按线程名过滤 |
| 位图内存 | `PageCache` 页池 ≤ **48 MB** + 缩略池 ≤ **16 MB** 字节 LRU（按 `allocationByteCount`）；BitmapPool 每 `宽×高×config` 桶 ≤ 4 张；InUse 位图在替换/`onDispose` 后才 recycle；位图总驻留红线 ≤ 96 MB | `PageCacheTest` 字节桩断言预算与驱逐；soak 每 5 分钟 meminfo + `/proc/<pid>/fd`；SoakSimulationTest 断言缓存字节恒不超预算 |
| 进程内存 | 稳态 TOTAL PSS 目标 ≤ 400 MB、红线 600 MB；30 分钟末 10 分钟均值较第 5–10 分钟增长 < 20%，无单调泄漏 | 每 5 分钟 `dumpsys meminfo io.github.boulea7.slidespace` 并取 TOTAL PSS 行；soak JSON 趋势 |
| APK 体积与对齐 | **APK < 40 MB** 硬目标：零 NDK/`.so`、不打包字体与课件资产（S18 PDF 运行时代码生成）、仅 `arm64-v8a`；`zipalign -c -P 16`；R1001 三层 1024 图标与 `icon.3d.list`/`icon.sdf.list` meta 齐备 | `ls -lh` release APK；`unzip -l` 核 ABI/assets；`vibelab_check.py`；`aapt dump badging` 核 label/权限 |
| 冷启动 | 冷启动到 W1 首页可交互 ≤ 3 s；首帧即渲染首页（样片卡/最近库），Store 加载与样片 PDF 生成异步不阻塞首帧 | `am start -W -n io.github.boulea7.slidespace/.platform.SlideActivity` 取 TotalTime + 录屏帧核对 |
| 私有存储 | 应用自身 JSON/索引 ≤ 5 MB（每 deck 四类 < 20 KB）；课件副本与图片组为用户导入量、删除即释放；无磁盘位图缓存 | `du -sh /data/data/io.github.boulea7.slidespace`（run-as/真机 shell）；清空后目录仅剩空文件夹 |
| 热 | 30 分钟循环无热限流：`dumpsys thermalservice` 无 THROTTLING/SEVERE/CRITICAL；thermal_zone 温度末 10 分钟趋平 | 每 5 分钟采 thermalservice 与 `thermal_zone*/temp`（命令见 §10.2） |
| 窗口/句柄 | W2 开关 30 次后 WindowContainer/Activity 数恒定；进程内 PdfRenderer/ParcelFileDescriptor ≤ 1 组且切 deck 先关旧；fd 数无单调增长；无 Compose/位图泄漏 | `dumpsys window`、`dumpsys activity activities` 检索 slidespace；`ls -l /proc/<pid>/fd` 计数前后对比；logcat 过滤 PdfRenderer/Bitmap |
工程约束：渲染宽按 128 px 分档合并窗口缩放拖动请求；过期 `pageVersion` 帧只入缓存不发布；快速连翻只保留最新请求；JSON 写盘 500 ms 防抖 + `onStop` 强制 flush；激光/聚光灯 Canvas 每帧只画一个点/圆且对象复用；`reduceMotion` 降级位移动画；SHA-256 与图片解码不占主线程。

---
## 10. 30 分钟稳定性方案（45 分钟主机模拟 + 六轮真机）
对应赛事准入「连续运行 30 分钟无崩溃、卡死或数据丢失」。两层证据：CI 必跑的 `SoakSimulationTest`（§10.1）与 Space Pro 真机六轮 soak（§10.2）；真机报告存产品仓 `docs/soak-slidespace-<date>.md`，设备序列号脱敏、不进公开仓；Agent 不运行 adb，命令由用户本人执行，Agent 负责脚本、判据与报告模板。
### 10.1 主机侧 `SoakSimulationTest`：固定种子 45 模拟分钟
`app/src/test/kotlin/io/github/boulea7/slidespace/state/SoakSimulationTest.kt`：纯 JUnit + 注入假时钟（每秒 +1000 ms，共 **2700 tick = 45 分钟**）+ `TemporaryFolder` 真实 Store 与 `DeckLibrary` + `FakePdfDeckRenderer`（计数 openPage/render、位图字节账本）+ 固定 `SOAK_SEED=20261204L` 的 `Random`，直接驱动生产 `SlideController`；同种子跑两次并断言动作计数摘要完全一致（确定性回归），单方法墙钟 ≤ 60 s。脚本按种子注入：
1. 导入轮：虚拟导入 8 个 deck（6 个 12–24 页 PDF 夹具、2 个 12–50 张图组），其中 5% 源为坏文件；同字节 deck 重复导入 3 次断言哈希复用与索引去重；全程走 ImportQueue 状态机与 `decks-index.json` 落盘。
2. 翻页轮：约每秒一个种子动作，`Flip(±1)`/`JumpTo`/连翻/Home/End/缩略跳转混合，翻页 ≥ 240 次；每次翻页结算 dwell 并写 resume；渲染请求带递增 `pageVersion`，fake 按版本完成或过期丢弃。
3. 计时轮：tick 推进 `DwellTimer`，每 5 分钟注入暂停/重置，目标临时设 30 s 制造超时路径；断言每页 dwell 非负、`perPageMs` 之和等于 `totalMs`、暂停段不计。
4. 备注轮：每 20–40 s 一次 `NotesChanged`（含中英与换行的种子文本）≥ 40 次，推进时钟越过 500 ms 防抖并周期 `flush()`。
5. 工具轮：`MovePointer` 序列 ≥ 200 个（四角/中心/越界）；`SetPointerTool` 在 NONE/LASER/SPOTLIGHT 间循环；激光三色与聚光灯半径全行程设置各 ≥ 3 轮；`ToggleBlankVeil` ≥ 10 次；`ToggleBookmark` ≥ 20 次；字幕 cue 跑满样片时间轴。
6. 多窗轮：`SetPresenterOpen` 开合 ≥ 30 个周期且断言不改 `currentIndex`/计时；设置 Subwindow 开合 ≥ 12 次；`SetLanguage` zh/en 切换 ≥ 9 次（每 5 分钟维护点）。
7. 持久化演练：每 5 分钟 checkpoint 做 Store save→load 全量往返相等（≥ 9 次）；虚拟 15/30/40 分钟三处「杀进程」（丢弃 Controller 与内存缓存，用同一临时目录重建容器）断言四类 JSON 与索引完整；一次截断 `notes/<sha>.json` 主文件验证 `.bak` 恢复与 `notes_corrupt_recovered` banner；再制造主备双坏断言生成 `.corrupt-*` 且空数据启动不崩；末尾执行一次 `ClearAllData` 断言目录清空、缓存账本归零、Controller 回 HOME。
8. 每 tick 不变量：`currentIndex ∈ 0..pageCount-1`；转移无非法跳转；书签页集合与 JSON 一致；缓存字节账本恒 ≤ 48 MB/16 MB；各 JSON 始终可解析且 `.bak` 存在；无未捕获异常。收尾断言计数下限并打印 `SOAK_SUMMARY`。
### 10.2 真机六轮循环（用户执行）
前置：设备电量 > 80% 或接电；安装候选 APK；记录压测前 MemAvailable/thermal 基线；准备用户自有 12 页以上 PDF、20 张图片（含 1 张坏图）与一个图片文件夹、中英切换清单；报告模板对齐 `musicspace-xr/docs/soak-musicspace-template.md`。底层自动监护：
```sh
spacepro xr soak-test --package io.github.boulea7.slidespace --duration 1800 --interval 30 --json | tee docs/soak-slidespace-<date>-auto.json
```
| 轮 | 时长 | 业务操作与通过点 |
| --- | --- | --- |
| R1 冷启动样片 | 0–5 min | `am start -W` 记 TotalTime（≤3 s）；S18 样片 10–12 页后台生成并打开、逐页翻完；记录渲染 p50/p95 日志；首屏无权限弹窗 |
| R2 导入 | 5–10 min | SAF 选 PDF；多选 20 图含 1 坏；TREE 选图片文件夹；VIEW/SEND 各一次（冷/热启动）；核对 `decks/` 哈希命名、进度与导入报告；同 PDF 再导一次命中同副本；模拟树授权失效出中文重选引导 |
| R3 翻页压力 | 10–15 min | 眼手捏合/手柄射线摇杆/键盘三通道各翻 ≥ 30 页；快速连翻 50 次；缩略图跳转 20 次；窗口缩放 3 次触发重渲染；连翻 100 次页码单调且 W1/W2 一致 |
| R4 W2 与计时 | 15–20 min | `P` 开 W2；编辑备注约 200 字验证 500 ms 自动存与 Ctrl+S；计时目标设 30 s 跨页停留验证超时变色 + 文字；`T` 暂停、`R` 重置；W2 开关累计达 30 次；当前/下一页/缩略条同步 |
| R5 演讲工具 | 20–25 min | 激光移动 50 点（手柄按住扳机与键盘 L+方向键各半）、三色切换；聚光灯半径全行程 3 次；白纱开关 10 次核对首次风险行与一键恢复；书签增删 10 个；字幕 Fake cue 中英切换；关闭重开 deck 验续播卡 |
| R6 持久化/损坏/清空 | 25–30 min | `am force-stop` 两次后重启核对备注/书签/续播/dwell；run-as 截断 notes 主文件验 `.bak`；主备双坏验隔离提示；设置内清除全部数据 + 确认，核对目录重建与回首页；重开 S18 翻 5 页收尾 |
**P0 候选（12-18）的 soak 范围**：P0 构建里 S02（多选/文件夹）、S10 白纱、S11 书签、S17 字幕条都未注册入口，所以 12-18 的六轮脚本只跑 PDF 的 SAF 与 VIEW/SEND（S01）、W1/W2、备注、计时、激光/聚光灯、续播、损坏恢复与清空；R2 的多选/TREE/树授权失效、R5 的白纱 ×10、书签 ×10、字幕 Fake cue 等步骤改在 P1 线（§13.3 P1-C，01-18–01-24）补跑，同一份报告追加章节。

每 5 分钟采样：
```sh
adb shell dumpsys meminfo io.github.boulea7.slidespace | grep -E "TOTAL PSS|TOTAL RSS"; adb shell dumpsys gfxinfo io.github.boulea7.slidespace | grep -E "Total frames|Janky frames|90th|95th|99th"
adb shell dumpsys thermalservice | grep -E "mStatus|ThermalStatus" | head; adb shell 'for z in /sys/class/thermal/thermal_zone*; do echo "$z $(cat $z/type) $(cat $z/temp)"; done'
adb shell 'ls -l /proc/$(pidof io.github.boulea7.slidespace)/fd | wc -l'
adb logcat -d | grep -E "FATAL EXCEPTION|ANR in|E AndroidRuntime|PdfRenderer|PageCache|Bitmap|SlideSpace" | tail -100
```
通过标准（全部满足才可提交）：30 分钟 0 崩溃、0 ANR、无卡死（force-stop 演练除外）；W2 开关 30 次窗口/Activity 数恒定、PdfRenderer/PFD 与 fd 不增长；PSS 稳态增长 < 20%；帧率达 §9 预算；热无 throttling 且温度趋平；渲染 p50/p95 数据入报告并按闸门评审（120 ms 是目标不是承诺）；损坏恢复与清空演练符合 §8；`SoakSimulationTest` 双跑确定性全绿；`spatial-lint --strict` 0 error、JVM 全绿、三门禁通过。另录 < 3 分钟真实实录，前 15 秒钩子：打开原创样片 → 一眼翻页 → `P` 开 W2 写备注计时 → 手柄激光/聚光灯 → `B` 白纱一键恢复 → 杀进程后备注仍在。

---
## 11. 测试计划
### 11.1 JVM 单元测试（`app/src/test/kotlin/io/github/boulea7/slidespace/`，JDK 21，`./gradlew testDebugUnitTest`）
纯 Kotlin 内核与 Store 用 JUnit4 + 临时目录 + 注入时钟，断言具体数值而非仅「不抛异常」；碰 `android.graphics.Bitmap` 的缓存测试用 Robolectric runner。

| 测试类 | 真实断言要点 |
| --- | --- |
| `domain/PointerMathTest` | 四角映射 `(0,0)→(0,0)`、`(1,1)→(1,1)`、中心 `(0.5,0.5)` 误差 <1e-6；平行射线与背向交点返回 null；越界 clamp 到 [0,1]；局部公式与世界空间公式对同一射线结果一致 |
| `domain/NaturalOrderTest` | 排序 `1.jpg < 2.jpg < 10.jpg`；`001.jpg` 与 `1.jpg` 的序约定锁定；含字母前缀与多数字段混合；空列表与单元素 |
| `domain/DwellTimerTest` | 假时钟进页推进 12000 ms 结算相等；暂停段不计、恢复重置起点；`R` 清当前未结算段而历史累计不变；跨三页 `totalMs`=各页之和 |
| `domain/DomainPurityTest` | 扫描 `domain/` 全部 kt 无 `import android.`；必需文件（SlideDeck/DeckKind/NormalizedPoint/PointerMath/DwellTimer/Clock/NaturalOrder）齐全，防止空目录假通过 |
| `import/DeckImporterTest` | 临时目录 + `FakeUriSource`：已知字节夹具复制为 `decks/<sha256>.<ext>` 且哈希等于独立 `MessageDigest` 结果；同字节二次导入目标复用、索引仅一条；多图组生成 `deckHash/0001_<sha8>.ext…` 与 deck.json 页序；1 坏源进 `ImportReport.bad` 且好源成功；ONE_SHOT 不调用持久授权；SAF_DOC 持久调用抛异常时导入仍成功且 `persistFailed=true` |
| `import/ImageSlidePlannerTest` | `inJustDecodeBounds` 夹具 4000×3000、目标宽 1920 → `inSampleSize=2`（解码 2000×1500 仍覆盖目标）；8000×6000 → 4；800×600 → 1；解码尺寸等比且不放大 |
| `render/RenderWidthPolicyTest` | A4 页宽 595 pt、画布物理宽 1280 px → 渲染宽 1280（128 分档）；物理宽 2560 → 横版封顶 1920，竖版（高>宽）再封顶 1440；缩略 wantThumb → 320、下一页 → 360；高=宽×page.height/page.width 取整 ≥1 |
| `render/PageCacheTest`（Robolectric/字节桩） | 注入字节计量使页池超 48 MB 时最久未用项先驱逐且总量回预算；缩略池 16 MB 独立驱逐互不影响；单张超池不缓存但当前页发布；`published=false` 驱逐位图 recycle/回池；InUse 位图 release 前不 recycle；`clear()` 后两池与 Pool 全空 |
| `data/JsonAtomicStoreTest` + `data/NotesStoreTest` | 原子写往返相等、无 `.tmp` 残留、主截断读 `.bak`、主备双坏生成 `*.corrupt-*` 返回默认；备注多页往返、连续 10 次 `saveDebounced` 未 flush 只写一次、`flush()` 立即写、损坏恢复出 `notes_corrupt_recovered` 语义、`clearAll()` 删目录 |
| `data/BookmarkStoreTest` + `ResumeStoreTest` + `DwellStatsStoreTest` | 书签 pages 排序去重往返；resume 页索引/时间戳往返、越界页回默认；dwell `perPageMs`/`totalMs` 往返且合并写不覆盖旧页 |
| `data/DeckLibraryTest` | 同哈希 upsert 不重复；按 `lastOpenedAtEpochMs` 排序；删 deck 同步移除索引；坏索引隔离回空列表 |
| `app/SlideControllerTest` | 假 Clock + 临时 Store + FakeRenderer：`Flip(+1)` 页码单调且上一页 dwell 已结算、resume 文件更新；末页再 Flip 不变；越界 `JumpTo` 被拒；W2 开/关 10 次页码与计时快照不变；`NotesChanged` 后 flush 落盘；`ClearAllData` 后 state 回 HOME 且目录清空；`ResumeAt`/`StartFromFirst` 分支 |
| `app/SlideKeyRouterTest` | 构造 `KeyEvent`：`repeatCount>0` 的翻页不重复消费；备注编辑器聚焦时方向键/字母归编辑器、`Esc` 仍走返回；P0 配置下 `B/K/C` 不消费；按住 `L` 的 DOWN/UP 切换移动态；方向步长 0.02、Shift 0.08 且 clamp |
| `subtitle/FakeSubtitleSourceTest` | 假时钟推进：cue 在 `startMs..endMs` 内发射、过期移除；样片时间轴 cue 间隔 3–6 s；zh/en 文本均非空且键一致 |
| `sample/SampleDeckContentTest` | 页数 10–12；每页 zh/en 标题与 ≥1 条要点非空；页码连续；`check-ip-gate` 词表 0 命中；`SamplePdfBuilder` 两次产物 SHA-256 一致改在 `androidTest`（`SamplePdfBuilderInstrumentedTest`）验证，因为 `android.graphics.pdf.PdfDocument` 在纯 JVM/Robolectric 里没有可用实现，JVM 侧只锁 `SampleDeckContent` 数据 |
| `i18n/I18nParityTest` | `SlideStrings` zh/en 键集合完全相等；每键 `{n}`/`{s}` 占位符集合一致；扫描 main kotlin 源码（`SlideStrings.kt` 与注释除外）无 CJK 字面量 |
| `manifest/ManifestContractTest` | 读 `app/src/main/AndroidManifest.xml` 源码：无 `<uses-permission>`、无 `INTERNET`；MainPlanarWindow 默认 `1280x720` dp 与 style=1；`presenter` 容器 meta；VIEW/SEND 的 pdf 与 image filter；experimental meta 与 R1001 数组；`allowBackup="false"` |
| `state/SoakSimulationTest` | 见 §10.1：2700 tick、双跑确定性、计数下限与每 tick 不变量 |
### 11.2 Roborazzi 截图范围（1.49.0 + Robolectric 4.18.1，对齐 wordspace-xr/musicspace-xr 管线）
只渲染纯 Compose 内层树，不产 Spatial 容器帧。测试在 `app/src/test/kotlin/.../screenshot/`，经 `recordStoreScreens` 任务把 PNG 写入 `store/screens/`：`SlideLeafScreenshotTest` 出 tokens 色板、`ThumbnailStrip`（12 页含当前 rim 与书签 glyph）、`SubtitleStrip`（Fake cue）及 zh/en 成对叶子树；`LaserCanvasScreenshotTest` 用构造 `NormalizedPoint` 出中心/四角/三色帧，断言光点区域像素命中颜色令牌；`SpotlightCanvasScreenshotTest` 出半径 0.14 与 0.25 帧，断言圈外压暗存在且全图无纯黑像素（最暗通道 > 0）；`NotesEditorScreenshotTest` 出空占位/已输入草稿/「已保存 HH:mm」三态；`WindowInnerScreenshotTest` 注入 fixture `SlideState` 渲染 `AudienceScreen` 内层（1280×720 dp）与 `PresenterScreen` 内层（1000×760 dp）各 zh/en。每图断言文件存在、尺寸等于声明 dp×密度、像素方差 > 阈值防空白渲染。W1/W2 容器外框、同屏与真实光照帧由 §10.2 真机 soak 截图与报告承担。
### 11.3 androidTest 与模拟器/真机检查
- `SlideManifestInstrumentedTest`（androidTest，Space Pro 或 API 35 模拟器）：经 `PackageManager` 断言合并 Manifest 无 `INTERNET`/运行时权限、Activity 有 LAUNCHER intent-filter、`singleTask` 与全量 `configChanges`、窗口 meta 与 filter 生效。
- `PdfRendererInstrumentedTest`：把 androidTest assets 的 12 页 PDF 拷入真实 `filesDir/slidespace/decks/`，经 `PdfDeckRenderer` 连续请求 100 页次（含乱序与版本取消），断言 `ARGB_8888`/`RGB_565` 位图尺寸与非空像素、无异常；前后 `/proc/self/fd` 计数差 ≤ 2、无未关闭 Page/PFD。
- `ImportInstrumentedTest` + `StoreInstrumentedTest`：assets 夹具 + `UriSource.ONE_SHOT` 流跑真实 `DeckImporter`，断言哈希副本、索引、重复导入去重与坏文件报告（SAF 选择器与 DocumentsContract 树枚举为手工/模拟器检查，系统 UI 不自动化）；真实 `filesDir/slidespace/` 下原子写、`.bak` 恢复、双坏隔离、`ClearAllData` 删目录重建。
- 模拟器路径：API 35 arm64 模拟器跑平台层 androidTest 与 `assembleDebugAndroidTest`；Devpost 官方模拟器 + `pico-cli` 的安装/启动/样片翻页在提交前验证并记录限制；Spatial 容器同屏与眼手链路以 Space Pro 真机为准，无真机时段 R1/R3/R6 的平台部分可在模拟器执行，容器同屏项标「待真机」。
### 11.4 静态门禁与 CI
GitHub Actions（ubuntu-latest + JDK 21 + Android SDK 35）依次跑 `./gradlew testDebugUnitTest assembleDebug assembleRelease assembleDebugAndroidTest`、`node tools/spatial-lint/cli.mjs --strict .`（0 error）、`python3 -I tools/vibelab_check.py`（无 FAIL）、`scripts/check-ip-gate.sh`（§1.2 对标名/商店 id/IP 词在 `app/` 与仓根物料 0 命中，`docs/` 白名单）、`scripts/zero-leak-audit.sh`、`scripts/verify-licenses.sh`（无 GPL/LGPL/AGPL 进入运行时依赖）。本机离线口径对齐 musicspace-xr：`JAVA_HOME=<JDK21 目录> ANDROID_HOME=<Android SDK 目录> ./gradlew --offline assembleDebug testDebugUnitTest`；设备测试不进 CI，结果附入 soak 报告。

---
## 12. 验收标准（评审可逐项验证）
| # | 验收项 | 验证手段 | 切片 |
| --- | --- | --- | --- |
| 1 | 全新安装无运行时权限弹窗、Manifest 无 INTERNET；飞行模式走通「开样片→翻页→W2 备注计时→激光」 | ManifestContractTest + androidTest + 飞行模式手工 | P0 |
| 2 | 冷启动 ≤3 s 进 W1 首页见样片卡与「打开 PDF」；S18 10–12 页代码生成且与导入 deck 同路径 | `am start -W` + SampleDeckContentTest + R1 | P0 |
| 3 | SAF 选 PDF 复制为 `decks/<sha256>.pdf`；同字节重导同副本同哈希数据；持久授权失败不阻断 | DeckImporterTest + 真机 R2 | P0 |
| 4 | W1 16:9 白画布无黑边；眼手捏合/手柄射线摇杆/键盘三路翻页等价；连翻 100 页码单调、W1/W2 一致 | SlideControllerTest + 真机 R3（三通道各 30 页） | P0 |
| 5 | W2 默认 1000×760 dp，当前/下一页/备注/计时/缩略条同次重组；`P` 开关 30 次窗口与 Activity 数恒定 | 真机 R4 + `dumpsys window` + Roborazzi 内层树 | P0 |
| 6 | 备注停笔 500 ms/Ctrl+S/onStop 原子落盘；force-stop 不丢；主坏从 `.bak` 恢复、双坏隔离提示不崩 | NotesStoreTest + 真机 R6 损坏演练 | P0 |
| 7 | 计时按页 dwell 结算、暂停冻结、R 清当前段；超目标后数字变色且有「已超时 {s} 秒」文字；dwell JSON 杀进程保留 | DwellTimerTest + 真机 R4 | P0 |
| 8 | PointerMath 四角/中心/null 映射正确；激光三色与聚光灯半径生效；圈外非黑；Canvas 有截图断言 | PointerMathTest + 两张 Canvas 截图测试 + R5 | P0 |
| 9 | 缩略缓存 ≤16 MB；当前页 rim + 页码双标记；键盘 Tab/方向/Enter 跳转 20 次无错位、无主线程解码 | PageCacheTest + 真机 R3/R4 | P0 |
| 10 | 重开同一 deck 出「回到第 N 页？」，恢复到该页或从头渲染第 1 页；force-stop 位置不丢 | ResumeStoreTest + SlideControllerTest + R5/R6 | P0 |
| 11 | 设置 Subwindow 380 dp 含语言/激光色/聚光灯半径/计时目标/清除全部；切换杀进程保留；无死按钮 | Settings 存储测试 + I18nParityTest + 真机走查 | P0 |
| 12 | zh/en 键集合与占位符 parity 测试绿；切换即时不重建 Activity；双语 Roborazzi 成对；main 源码无中文字面量 | I18nParityTest + SlideLeafScreenshotTest | P0 |
| 13 | 30 分钟 soak 0 崩溃/0 ANR/无卡死；PSS 稳态增长 <20%、帧率/热达标、句柄不泄漏；报告脱敏归档 | §10.2 报告 + SoakSimulationTest 双跑 | P0 门禁 |
| 14 | `testDebugUnitTest`/`assembleDebug`/`assembleRelease`/`assembleDebugAndroidTest` 全绿；spatial-lint 0 error；vibelab_check 无 FAIL；三门禁通过 | CI/本地命令记录 | P0 |
| 15 | APK < 40 MB、仅 arm64-v8a、16 KB 对齐、R1001 三层图标与 meta 齐备；MIT LICENSE 与 THIRD_PARTY_NOTICES 完整 | vibelab_check + `unzip -l`/`zipalign` | P0 |
| 16 | `PRIVACY.md` 核心句与商店隐私问卷口径一致；README 含构建/安装/操作/测试/许可说明 | 文档审查 + zero-leak-audit | P0 |
| 17 | 图片多选与文件夹树：自然排序、inSampleSize 降采样、坏图报告、树授权失效中文引导；50 张含 1 坏图好图成页 | ImageSlidePlannerTest/DeckImporterTest + R2 | P1 |
| 18 | P1 演讲增强：白纱一键切换/恢复、绝无黑色、首次暗光风险行且遮屏翻页照常、W2 不受影响；书签增删跳转持久化；最近库卡片/删除确认；三步引导可完成可跳过可重放；字幕 Fake cue 时序正确 | Roborazzi + BookmarkStoreTest/FakeSubtitleSourceTest + 真机 R5 | P1 |
| 19 | P1 六项（S02/S10/S11/S13/S15/S17）2027-02-01 前补齐并通过同一 §10/§11 门禁；PPTX/Keynote、3D 爆炸、云同步、在线分享、持久批注无入口 | 范围审查 + 全量 soak | Devpost |
---
## 13. 任务分解（WP1–WP10）、里程碑与两条交付线

> 排期口径：今天 2026-12-04（周五），中国区提交截止 **2026-12-19 09:00 UTC+8**，Space Pro 真机测期 12-04–12-18（[`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 第一节）。P0 十二项按单人 **10 个工作日**切：D1=12-07（周一）至 D10=12-18（周五），12-05/06 与 12-12/13 两个周末分别用于壳/内核扇出与真机场次；P1 六项与 Devpost 包走 12-20–2027-02-01 全量线。WP 估时为 Agent 实现加自测人日，纯内核/测试/物料脚本按矩阵既有模式由 haiku 子代理任务卡扇出、主代理评审关键路径（WP4/WP8/WP9），真机操作与提交由用户本人执行。

### 13.1 工作包分解 WP1–WP10

| WP | 工作包与主要产物（产品仓 `slidespace-xr`，待建） | 功能 | 人日 | 交付线 / 日历 |
| --- | --- | --- | --- | --- |
| WP1 | 工程壳与门禁基线：MIT LICENSE、CI（JDK21）、Gradle 8.13/AGP 8.13.2/Kotlin 2.1.20、Spatial BOM 6.3.4；`AndroidManifest.xml` 无 INTERNET 与任何 uses-permission、W1 `audience` 1280×720 dp、W2 `presenter` meta、VIEW/SEND 的 pdf/image filter、R1001 meta、`allowBackup=false`；`SlideTokens` 白玻璃令牌、`SlideStrings` 键表骨架；复制 `tools/vibelab_check.py`+`vibelab_rules.json`、`tools/spatial-lint/` 与 `scripts/` 三件套；`assembleDebug` 绿 | S14/S16 基座 | 1.0 | P0 · D1；12-05/06 可先扇出 |
| WP2 | 纯 Kotlin 内核：`SlideDeck`、`NormalizedPoint`、`PointerMath`、`DwellTimer`（注入 `Clock`）、`NaturalOrder`、`SlideKeyRouter` 与 `SlideController`（单一 `StateFlow<SlideState>`、纯 `reduce`、intent 闭集）；`DomainPurityTest`、`PointerMathTest`、`DwellTimerTest`、`NaturalOrderTest`、`SlideControllerTest`、`SlideKeyRouterTest` 全绿 | S04/S07/S08 逻辑 | 2.0 | P0 · D1–D2 |
| WP3 | 导入复制与哈希库：`DeckImporter`（64 KB 缓冲边复制边 SHA-256、`.tmp`+fsync+rename、`decks/<sha256>.<ext>` 规范副本、同字节去重）、`UriSource` 四值、`ImportQueue`/`ImportReport`、`DeckLibrary`+`decks-index.json`；`takePersistableUriPermission` 一律 runCatching 不阻断；P1 追加 `FolderEnumerator`/`ImageSlidePlanner`（树枚举 image/*、自然排序、inJustDecodeBounds/inSampleSize、`TreeGrantLost` 中文引导） | S03（P0）；S02（P1） | 1.5 + 1.5 | P0 · D2–D4；P1 · 12-20 起 |
| WP4 | PDF/图片渲染管线：进程唯一 `PdfDeckRenderer` + 单线程 `slidespace-pdf` executor（`openPage→render→close` 包 finally、一次一页、只 ARGB_8888/RGB_565、宽 `min(1920,画布物理宽)` 等比）；`PageCache` 页 48 MB/缩略 16 MB 字节 LRU + `BitmapPool` 分桶复用 + in-use 不回收；`RenderWidthPolicy`、`ImagePageDecoder`；`PageCacheTest`、`RenderWidthPolicyTest` | S01/S09 | 2.0 | P0 · D3 |
| WP5 | 持久化层：`JsonAtomicStore`（tmp→fsync→`.bak`→rename，双坏隔离 `.corrupt-<epoch>`）与 `NotesStore`/`BookmarkStore`/`ResumeStore`/`DwellStatsStore`/`SettingsStore`；四类哈希 JSON 格式按 §5.8；Store/Codec 测试与 `onStop` 强制 flush 接线 | S06/S12/S14（S11 同构） | 1.5 | P0 · D3 |
| WP6 | S18 原创样片：`SampleDeckContent` 纯 Kotlin 10–12 页中英双语（功能导览+空间演讲方法+激光坐标演示页），`SamplePdfBuilder` 用 `PdfDocument` 按 960×540 pt 白底绘制并在 IO 线程写入哈希副本、登记索引，随后走同一 `PdfDeckRenderer`；`SampleDeckContentTest` 锁页数/双语/非空/IP 词 0 命中，重复生成 SHA 一致由 `androidTest` 的 `SamplePdfBuilderInstrumentedTest` 验证 | S18 | 1.0 | P0 · D4 |
| WP7 | W1 观众窗：`AudienceScreen`、`SlideCanvas`、`PageImage`、`AudienceControls`（左右 12% 翻页热区、底栏）、`ResumeCard`、`StatusBanner`；注视捏合/手柄射线摇杆/物理键盘三路只发 Controller intent；`BlankVeil` 槽位在 P0 不挂入口；热区 ≥60 dp、16:9 fit 无黑边 | S04 | 2.0 | P0 · D5 |
| WP8 | W2 演讲者窗：`PresenterScreen`（默认 1000×760 dp）、`CurrentPagePane`、`NextPageThumb`、`NotesEditor`（停笔 500 ms/Ctrl+S/onStop 落盘+「已保存」）、`TimerCard`（目标 30–300 s、超时文字+变色）、`ThumbnailStrip`（骨架/失败占位/焦点链）；`WindowContainer("presenter")` 幂等开关、返回优先级、关窗不停计时渲染 | S05/S06/S07/S09 | 2.5 | P0 · D6 |
| WP9 | 空间工具与 P1 增强：P0 交付 `LaserCanvas`/`SpotlightCanvas` 消费 `PointerMath.NormalizedPoint`（三色、半径 0.08–0.25、圈外非黑中性压暗）+ `SpatialHapticFeedback`；P1 交付 `BlankVeil`（白纱 token+风险行）、`BookmarkPanel`、`HomeScreen`/`RecentDeckCard`（删除二次确认）、`OnboardingSteps` 三步、`SubtitleStrip`+`FakeSubtitleSource` | S08（P0，1.0）；S10/S11/S13/S15/S17（P1，3.5） | 1.0 + 3.5 | S08 · D7；P1 · 12-20–01-17 |
| WP10 | 双语、截图、稳定性、物料与提交：`SlideI18n` 全键表 + `I18nParityTest`（键集合/占位符/main 无中文字面量）；Roborazzi 叶子树集（tokens、Laser/Spotlight Canvas、NotesEditor、双语叶子树）；`SoakSimulationTest`（固定种子 45 模拟分钟）与 androidTest；四门 Gradle 任务 + spatial-lint + 三个 shell 门禁；`make_app_icons.py`/`make_store_assets.py`/`check_assets.py`；README/PRIVACY/THIRD_PARTY_NOTICES/ASSET_CREDITS；`vibelab.yaml`；真机两轮与 `docs/soak-slidespace-<日期>.md`；提交包与 Devpost 英文包 | S14/S16 + §12 全部验收 | 2.5 + 2.0 | P0 · D7–D10；Devpost · 01-18–02-01 |

P0 工作量合计约 **17 人日**（含测试；WP9 仅计 S08 的 1.0），经扇出与复用 musicspace-xr/wordspace-xr 已验证壳与管线，单人关键路径落在 10 个工作日；P1 六项与 Devpost 包另约 **7 人日**（WP3-P1 1.5 + WP9-P1 3.5 + WP10 Devpost 2.0，不含用户真机与剪辑时段），排进 12-20–02-01 的六周窗口（含元旦缓冲）。

### 13.2 P0 十日冲刺日历（12-07 周一 – 12-18 周五）

| 日 | 日期 | 当日结束的可验证产物 |
| --- | --- | --- |
| D0 | 12-04 五（今天） | 本 SPEC 15 章合并冻结；WP 任务卡与工具复制清单；用户确认 GitHub 仓名与发行主体占位 |
| 周末 | 12-05–06 | WP1 空壳 `assembleDebug` 绿 + CI；WP2 内核与测试由子代理扇出；图标品牌源脚本初稿（M0 壳绿） |
| D1 | 12-07 一 | WP1 完成：ManifestContractTest 绿、spatial-lint 0 error、vibelab_check 无 FAIL；Controller/键位骨架 |
| D2 | 12-08 二 | WP2 六类测试全绿；WP3 单文件 PDF 导入→哈希副本→索引端到端（DeckImporterTest） |
| D3 | 12-09 三 | WP4 渲染器+双 LRU 测试绿；WP5 原子写/.bak/双坏隔离与四类 Store 测试绿 |
| D4 | 12-10 四 | WP6 样片生成且与导入 deck 同路径打开；「SAF PDF→私有副本→W1 首帧」打通 |
| D5 | 12-11 五 | WP7 W1 画布与四通道翻页、控制条完成；SlideControllerTest 全绿；**M1 P0 代码冻结候选** |
| 真机 R1 | 12-12–13 周末 | **Space Pro 真机第一轮（用户执行）**：12 页以上 PDF 连翻 100 次、三通道各 30 页、PDF 渲染 p50/p95（先用 16:9 样片，再用竖版 A4 PDF）与 PSS/fd/热采样，只跑 W1（W2 到 D6 才有，同屏与三通道联调放 D6–D10 与 12-18 六轮）；阻断清零并回写第 14 章（**M2 渲染闸门**） |
| D6 | 12-14 一 | WP8 W2 全窗联调；`P` 开关 30 次窗口/Activity 数恒定；备注 force-stop 落盘演练 |
| D7 | 12-15 二 | WP9-S08 激光/聚光灯接线 + 两张 Canvas 截图；WP10 设置 Subwindow 与 zh/en 全键表、切换不重建 Activity |
| D8 | 12-16 三 | Roborazzi 截图集与 SoakSimulationTest 齐；`testDebugUnitTest`/`assembleDebug`/`assembleRelease`/`assembleDebugAndroidTest` 全绿；IP/泄漏/许可门禁（**M3**） |
| D9 | 12-17 四 | R1001 三层图标 `make_icon.py --check` FAIL 0；宽/方海报与 detail-1..5 首版；README/PRIVACY/THIRD_PARTY_NOTICES/ASSET_CREDITS 定稿；`vibelab.yaml` 填真实字段（占位符用户替换）；视频分镜与录屏清单 |
| D10 | 12-18 五 | **真机第二轮 + 30 分钟六轮 soak**，报告脱敏入 `docs/soak-slidespace-<日期>.md`（**M4 crash-free 门禁**）；损坏恢复回归；release APK <40 MB、仅 arm64-v8a、16 KB 对齐、R1001 齐备；锁定 Commit SHA 与 APK SHA-256；按第 12 章模拟提审 |
| 提交 | 12-19 六 09:00 前 | 用户本人经 Vibe Lab 提交（简介首行 `【PICO Space Program 参赛作品】`）；Agent 不 commit/push/代提交；12-24 入围、12-26 北京决赛路演以 SlideSpace 自身为演示载体（**M5**） |

### 13.3 P1 全量线（至 2027-02-01）与里程碑

| 阶段 | 日期 | 范围与出口 |
| --- | --- | --- |
| P1-A | 12-20–12-31 | S02 图片双入口（多选 + 文件夹树、自然排序、降采样、50 张含 1 坏图报告、树授权失效中文引导）；S10 白纱与暗光风险行；S11 书签增删/列表/跳转；新增测试与 Roborazzi 截图 |
| P1-B | 01-04–01-17（含元旦缓冲） | S13 最近库首页与删除二次确认；S15 三步引导（可跳过/设置内重放）；S17 字幕条 + Fake cue 时序测试；**M6：P1 六项全部过同一 §10/§11 门禁** |
| P1-C | 01-18–01-24 | 全量回归与含图片库/白纱/书签的 30 分钟 soak；detail-6/7 与双语截图冻结；<3 分钟真实实录剪辑 + 视频封面；**M7 物料冻结** |
| Devpost | 01-25–01-31 | 英文项目页（由中英键表同源翻译）、官方模拟器 + `pico-cli` 评审路径验证、技术说明（单线程渲染、字节缓存、原子 JSON、PointerMath、soak 证据、MIT 台账、干净室声明）、GitHub Release APK 与校验和；**M8：2027-02-01 12:00 PT 前用户本人提交**（评审 02-01–02-15） |

里程碑链：**M0** 12-06 壳绿 → **M1** 12-11 P0 代码冻结 → **M2** 12-13 真机渲染/内存闸门 → **M3** 12-16 自动化门禁全绿 → **M4** 12-18 30 分钟 soak 通过 → **M5** 12-19 中国区提交 → **M6** 01-17 P1 六项齐 → **M7** 01-24 全量物料冻结 → **M8** 2027-02-01 Devpost 提交。

### 13.4 P0 切線纪律与分工

- **切線表**：12-19 包只含 P0 十二项（S01/S03/S04/S05/S06/S07/S08/S09/S12/S14/S16/S18，对应 WP1–WP8 全部、WP9 的 S08、WP10）；P1 六项（S02/S10/S11/S13/S15/S17）的入口在 P0 包整组隐藏，`SlideKeyRouter` 不注册 `B`/`K`/`C` 与图片导入键，设置中 P1 分组不渲染——不留死按钮、不留半成品入口。
- **不做清单**：PPTX/Keynote 导入、3D 模型爆炸、云同步、在线分享、持久笔迹批注在两条线均无入口；PPTX 仅在 README 给「用 PowerPoint/WPS/Keynote 导出 PDF 后导入」指引，二期评估宿主端 LibreOffice 转换（外部进程不捆绑进 APK）。
- **转档条件**：D10 若 30 分钟 soak 未达 0 崩溃/0 ANR 或阻断未清零，不硬提 12-19，按 R7 转 2027-02-01 Devpost 线；门禁标准不因档期降低。
- **分工边界**：Agent 只写代码/文档/脚本、跑 JVM 单测与静态门禁、产出物料源文件；建仓与 git commit/push、`adb` 安装、真机佩戴与 soak、Vibe Lab/Devpost 提交均由用户本人执行。

---

## 14. 风险与对策

| # | 风险 | 概率 | 影响 | 对策 / 验证 |
| --- | --- | --- | --- | --- |
| R1 | 复杂 PDF 保真与兼容性：嵌入特殊字体、矢量/渐变、高版本 PDF、加密或密码保护文件可能渲染异常、变慢或抛异常；系统 `PdfRenderer` 不提供文本层 | 中 | 高 | 唯一渲染器单线程串行，`openPage/render/close` 包 finally，任何 `Throwable` 转 `pdf_open_failed`/`page_render_failed` 占位页与中文可执行引导，绝不崩；D3 起用 S18 加用户提供的 3 份真实课件（复杂图文、扫描件、加密各一）建兼容矩阵；A4 120 ms 仅作真机闸门目标，soak 记 p50/p95 并回填；不达标把渲染宽降到 1280 并预取相邻页 |
| R2 | 大页/高清扫描页位图内存：16:9 页 1920×1080 ARGB 约 8.3 MB，竖版 A4 若 1920 宽则高约 2717、单页约 20.9 MB，故竖版页渲染宽另封顶 1440（约 11.7 MB/页，48 MB 页缓存约容 4 页），页缓存 48 MB + 缩略 16 MB + Compose 引用与解码临时位图叠加，可能 PSS 冲高或 GC 卡顿 | 中 | 高（完成度门禁） | 缓存按 `allocationByteCount` 计字节而非条数，超预算 LRU 驱逐；缩略一律 RGB_565、图片先 `inJustDecodeBounds`+`inSampleSize`；驱逐位图未发布即 recycle/回 `BitmapPool`，已发布经 `onDispose` 回调后回收；单张超整池不缓存直接发布；`PageCacheTest` 断言预算与 in-use 不回收，`SoakSimulationTest` 跑 100 页循环+缩放断言账本恒不超；真机采 PSS/fd |
| R3 | SAF/树授权丢失：部分文档提供者不支持持久授权，或重启、清后台、系统清理后持久授权失败/失效；文件夹树授权尤其脆弱 | 中 | 中 | 导入即复制为私有规范副本，复制完成后不再访问原 URI，授权寿命与后续打开无关；持久授权尝试一律 runCatching，失败只记 `persistFailed` 不阻断；树查询遇 `SecurityException`/`TreeGrantLost` 出 `tree_grant_lost` 中文引导与「重新选择文件夹」；ONE_SHOT URI 只读一次；soak 含重启后从私有副本重开 deck |
| R4 | 白纱在暗光房间刺眼：`blankVeil` 是高亮度半透明白玻璃，暗光环境下可能造成不适，冲击视觉 15 分与长时间佩戴舒适 | 中 | 中 | veil alpha 与高光走 `SlideTokens` 受控值，绝不用黑色遮屏；首次开启显示 `veil_risk` 风险行，设置/关于可查；一键恢复且遮屏中翻页照常；白纱属 P1（S10），P0 包不含；12-13/12-18 真机做暗光主观走查并记入 soak 报告，必要时降 alpha |
| R5 | 多窗口焦点与生命周期：W1/W2/380 dp Subwindow 焦点争夺、键盘事件落错窗、关 W2 被误判为退出演讲、连续开关导致容器/Activity/executor 泄漏——直接触碰多窗口红线 | 中 | 高 | 三表面 collect 同一 `SlideController`；W1/W2 根预览键都路由同一 `SlideKeyRouter`，备注焦点内全局键让位；关 W2 只置 `presenterOpen=false`，Controller/DwellTimer/Renderer/Cache 与 W1 全存活；开窗幂等、禁止点击回调里 new 容器；验收 #5 开关 30 次核对窗口与 Activity 数恒定、pdf executor 与 fd 不增长；`BackHandler` 返回优先级按 §4.2 |
| R6 | PPTX/Keynote 需求压力与范围蔓延：路演场景最常见输入是 PPTX，对标品类以 PPTX/3D 爆炸为核心卖点，评委与用户会追问；Apache POI-Android 的体积、方法数与保真度未验证 | 高 | 中 | 两条线范围冻结为 PDF+图片，参赛版无 PPTX 入口与死按钮；README 与 `pdf_open_failed` 文案引导用 PowerPoint/WPS/Keynote 导出 PDF；PPTX 转换（宿主端 LibreOffice 转 PDF，不捆绑外部进程）与 glTF 爆炸列二期评估，若启动先出 spike 与许可/体积结论再改本 SPEC；路演叙事主动把「PDF 确定性渲染+双窗演讲闭环」讲成取舍 |
| R7 | 档期与矩阵并行争夺：距 12-19 仅 15 天，10 个工作日内还要与矩阵其他条目共用主力评审与周末真机时段；真机测期 12-04–12-18 不等人 | 高 | 高 | WP 表冻结 P0 十二项与不做清单，WP2/WP5/WP6/WP10 纯逻辑与脚本 haiku 扇出、主代理只评审关键路径；真机集中 12-12/13 与 12-18 两个场次；D8 门禁不过先砍大字号档/触觉等增强项，P0 十二项功能不砍；D10 soak 不过则按 §13.4 转 2027-02-01 Devpost 线，Devpost 支持模拟器评审，不硬交不合格包 |
| R8 | 子代理扇出质量参差：时钟被写成 UI 状态、渲染在主线程、位图回收仍被 Compose 引用、JSON 写盘非原子 | 中 | 中 | domain 层纯 Kotlin 且 `DomainPurityTest` 禁 android import；线程纪律由 §5.3 与代码评审双锁；任务卡按 WP 产物与第 12 章验收号拆分，每张卡带测试命令；合并前全量单测+四门构建+三门禁；WP4/WP8/WP9 合并由主代理逐行评审 |
| R9 | 评审环境无 Space Pro：中国区评委可能依赖实录视频，Devpost 用官方模拟器 + `pico-cli`，Spatial 容器、射线与系统 IME 在模拟器的能力待核 | 中 | 中 | 核心流程在纯 Compose 内层与物理键盘下可跑（Roborazzi + 普通 Android 验证）；视频前 15 秒钩子覆盖样片→翻页→W2→激光；WP10 在 01-25 前验证模拟器/pico-cli 评审路径并写入 README；诚实标注「Spatial 容器真机帧与 soak 数据见 `docs/soak-slidespace-<日期>.md`」，不把 120 ms 目标写成已验证 |
| R10 | 合规与占位符：发行主体/联系邮箱/隐私政策网址未填会阻塞提交；路演材料若混入雇主材料或内部文档触碰 COI/脱敏边界 | 低 | 高（合规） | `PRIVACY.md` 与 yaml 法律字段留 `{{发行主体}}`/`{{联系邮箱}}`/`{{隐私政策网址}}`，D9 由用户替换，checker 扫占位符残留；`zero-leak-audit.sh` 扫序列号/IP/密钥/个人信息；物料与视频只出现 SlideSpace 自身界面与 S18 原创样片；对外提交前用户完成 COI/脱敏复核（[`RANKING.md`](RANKING.md) §3.14） |

---

## 15. 开源许可、上架物料与参考来源

### 15.1 开源许可证

**决策：`slidespace-xr` 产品代码、原创 UI/矢量/品牌源、S18 样片内容与生成脚本、商店物料管线整体采用 MIT License（Copyright (c) 2026 Boulea7，仓库 `https://github.com/Boulea7/slidespace-xr`，提交前由用户确认账号与主体）。** 复用自 `musicspace-xr` 的 `SpatialHapticFeedback.kt`、`tools/vibelab_check.py`、`tools/make_app_icons.py` 管线与 kit 的 `tools/spatial-lint/`、`scripts/zero-leak-audit.sh` 均为 MIT，保留原文件头与 LICENSE 声明；海报脚本使用的 Noto Sans SC/Inter 为 SIL OFL 1.1，仅在本机工具链使用、不打包进 APK，产物目录附 OFL 文本；PICO Spatial SDK 6.3.4 为专有 EULA 平台依赖，AAR 构建期从 PICO Maven 拉取，仓内 `.gitignore` 排除 `*.aar`，不再分发二进制，README 写明需 PICO 开发者账号。

选 MIT 的理由与 musicspace-SPEC §15.1 一致：轻量工具无自研专利算法；与矩阵 `musicspace-xr` 同许可，复制壳/helper/校验器零摩擦；MIT 不要求衍生开源，与 PICO 专有 SDK、Vibe Lab 云构建和商店分发无 copyleft 冲突，并直接服务赛规「开源、可二次开发额外加分」。明确不引入 GPL/AGPL/LGPL/CC-BY-NC 代码或素材；系统 `PdfRenderer`/`PdfDocument`/SAF 为 Android 平台 API（AOSP Apache-2.0）；JUnit 为 EPL-1.0 仅测试不进 APK；Roborazzi/Robolectric 为 MIT/Apache-2.0。未来若出原创课件内容包，内容许可与 App 许可分离，核心功能永久免费开源。Day1 与 D10 各跑一次 `scripts/verify-licenses.sh` 与 `check_assets.py`，清单同步 `THIRD_PARTY_NOTICES.md` 与应用内「设置 → 关于 → 第三方许可」。

### 15.2 上架物料清单（`store/`，硬规格对齐 `cloudbreath-xr/docs/VIBELAB_RULES.md` §5 与 [`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md)）

| 物料 | 硬规格 | SlideSpace 交付物 | 时点 |
| --- | --- | --- | --- |
| R1001 立体图标（包内） | PXRC-R1001 三层 1024 PNG + SDF 灰度掩码 + `icon.3d.list`/`icon.sdf.list`；`layer_0` 内切圆 alpha=255；前标对卡片四边留白 ≥12% | `app/src/main/res/drawable-nodpi/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`、`mipmap-xxxhdpi/ic_spatial_launcher.png`、`values/drawables_3d.xml`；品牌源为白到冷灰渐变底 + 品牌青 `#12B5AC` 光池 + 纯白液体玻璃 16:9 课件卡 + 青色激光点/双翻页箭头/聚光圆环；`tools/make_app_icons.py` 产出并过官方 `make_icon.py --check` FAIL 0 | WP1 随壳占位，D9 换品牌重生成 |
| 商店图标 | PNG/JPG 精确 1024×1024、≤4 MB、sRGB、去 EXIF | `store/icon-1024.png`（母版）+ `store/icon-1024.jpg`（yaml `app.icon`） | D9 |
| 宽海报 `app.landscape`（必填） | JPG 精确 2560×1440、≤5 MB | `store/poster-2560x1440.jpg`：纯白液体玻璃 W1 画布英雄帧（激光点+聚光环）叠 W2 演讲者窗小窗，左侧 4–6 字大标题拟「空间课件 双窗开讲」（标题高 ≥ 画面 6%）与三卖点胶囊（PDF/图片离线、备注计时、MIT 开源），右下留平台安全区；由 `make_store_assets.py` 合成 Roborazzi 真实 Compose 帧，D10 后换 soak 真机帧重渲染 | D9 首版，12-18 后替换 |
| 方海报（赛事要求） | JPG 1024×1024、≤5 MB | `store/square-poster-1024.jpg`：R1001 卡面艺术 + 产品名「空间课件 SlideSpace」+ 参赛/MIT 胶囊 | D9 |
| 详情图 1–5（P0） | JPG/PNG 精确 2560×1440、单张 ≤5 MB、`app.detail_images` 1–7 张 | `store/detail-1.jpg` 首页样片卡与导入入口；`detail-2.jpg` W1 白画布四通道翻页；`detail-3.jpg` W2 当前/下一页/备注/计时/缩略条；`detail-4.jpg` PointerMath 激光与聚光灯 Canvas；`detail-5.jpg` 设置 380 dp 中英双语 + 零权限/无 INTERNET/MIT。叙事帧取自 `store/screens/real-*.png`（Roborazzi 真实内层树，zh/en 成对），至少 1 张换 12-18 真机帧；P1 线补 `detail-6.jpg`（图片文件夹）、`detail-7.jpg`（白纱/书签/引导） | D8 出截图，D9 合成，D10 冻结 |
| 实录视频 | MP4 H.264 1080p/1440p、单个 ≤500 MB、Vibe Lab 最多 3 个；赛事与 Devpost 要求成片 <180 s、前 3 秒无片头、真实运行画面（真机投屏或官方模拟器录屏，严禁 AI 概念片） | `store/slidespace-demo.mp4` + 封面 `store/video-cover-2560x1440.jpg`：前 15 秒钩子=飞行模式打开 S18 样片→连翻页→激光落点；中段 `P` 开 W2 演示备注/超时变色/缩略跳转；尾段设置切英文 + 30 分钟 soak 报告与 MIT 仓；应用无音频功能，用字幕条与屏幕文字叙事、不配第三方音乐；yaml `videos: [{file: store/slidespace-demo.mp4, cover: store/video-cover-2560x1440.jpg}]`；Devpost 另附公开视频页链接 | D9 出分镜，12-18/01-24 两次录制剪辑 |
| 隐私政策 | 简体中文、可打开、与商店问卷同口径 | `PRIVACY.md`：零权限、无 INTERNET、无账号/分析/崩溃 SDK、数据仅写 `filesDir/slidespace/`、清除即删、联系方式占位；应用内关于页可打开 | D9 定稿，提交前替换占位 |
| `vibelab.yaml` | 一仓一应用、仓库根即 Gradle 根、单 Application module；字段真实、checker FAIL 0 | `app.name: 空间课件 SlideSpace`；slogan 拟「纯白液体玻璃双窗课件播放器：PDF/图片离线演讲，备注计时激光，中英双语 MIT 开源」；description ≤1000 字符首行 `【PICO Space Program 参赛作品】`；tags 从 `vibelab_rules.json` 当期字典选教育/效率最贴近键（键名 D9 对照枚举，不臆造）；`tech_stack: android_spatial`、`ai_tool: "Claude Code"`；`build.features` 只勾 `controller_support`，**不勾** hand/eye tracking；containers 列 `MainPlanarWindow`(planar, audience) 与 `presenter`(planar)，380 dp 设置为 Subwindow；`spatial.sdk: "com.pico.spatial:bom:6.3.4"`、`icon_spec: PXRC-Package-R1001`、`page_size_kb: 16`、`abi: ["arm64-v8a"]` | D9 填值，D10 过 checker |
| Devpost 包（2027-02-01） | Android Track（Kotlin Spatial）；官方模拟器 + pico-cli 可评审；视频 <3 分钟真实实录；GitHub Release 附 APK 与校验和 | 英文项目页（与 `SlideStrings` en 键同源）、演示视频、仓库链接、技术说明（单线程渲染、字节有界 LRU、原子 JSON+.bak、PointerMath、确定性 soak 与真机闸门数据、MIT 台账、干净室声明） | 01-25–01-31 |

### 15.3 参考来源（相对链接与矩阵复用仓，2026-12-04 只读核对）

- 排名与档期：[`RANKING.md`](RANKING.md) §3.14（第 172–177 行：slidespace 3.05 第 14 名、MVP 一句话、PDF/POI/GLB 不确定性与 COI 边界）、§4（第 188–208 行：双赛区时间、12-19 冲刺波次与 2027-02-01 第二波）、§5 许可与品牌红线。
- 规格模板与深度：[`musicspace-SPEC.md`](musicspace-SPEC.md) 第 13–15 章（WP/T 表估时、六周日历、风险表、MIT 许可论证、物料表与来源核验格式）；[`photospace-SPEC.md`](photospace-SPEC.md) 第 11–15 章（Day1–Day10 日历映射、T01–T26 分解、风险对策、Vibe Lab 字段与提交前检查）及其 SAF 导入/持久授权模式（本规格 §5.7 承接）。
- 赛事规则与评分：[`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 第一节双赛区表（12-19 09:00 UTC+8、真机测期 12-04–12-18、12-26 北京决赛；2027-02-01 12:00 PT、$50,000）、六维权重（创新 25/功能 25/视觉 15/交互 15/完成度 10/路演 10）、多窗口与 30 分钟 crash-free 硬门槛、开源加分、参赛前缀、视频 <180 s 真实实录与 Release 校验和要求。
- 调研底稿：[`../research/claude-sweep/pico-store-clones.md`](../research/claude-sweep/pico-store-clones.md) 第 176–180 行候选 7（课件播放器公开商店事实）、第 234 行 P4 估级（M–L、POI/保真风险）、第 243–248 行跨应用投送入口与字幕协同、对外材料 COI/脱敏边界。
- 成品兄弟仓（架构风格、测试与 store 布局直接对齐）：`musicspace-xr`（`vibelab.yaml` 的 WP1–WP10 完成状态与字段、`store/README.md` 物料管线与 `store/screens/real-*.png` Roborazzi 帧、`tools/make_app_icons.py`/`make_store_assets.py`/`vibelab_check.py`、`app/src/test/kotlin/io/github/boulea7/musicspace/` 的 Controller/Store/Soak/Screenshot 测试布局、`docs/SOAK_CHECKLIST.md`）；`wordspace-xr`（Manifest 窗口与 intent-filter、`vibelab.yaml` containers/features、`StoreScreenScreenshotTest`/`SoakSimulationTest`、LICENSE/PRIVACY 结构）。
- 物料规则与工具链：`cloudbreath-xr/docs/VIBELAB_RULES.md` §4 yaml Schema、§5 物料硬规格（图标 1024≤4 MB、海报 2560×1440≤5 MB、详情 1–7 张、视频 ≤3 个 ≤500 MB 1080p/1440p 与封面规格）；[`../../tools/spatial-lint/`](../../tools/spatial-lint/) 与 [`../../scripts/zero-leak-audit.sh`](../../scripts/zero-leak-audit.sh)（kit 门禁，产品仓 `tools/`、`scripts/` 复制同名管线）。
- 官方平台页（时间与字段提交前对照当期页面复核）：PICO Space Program 中国区 `https://spaceprogram-cn.picoxr.com/`、全球 Devpost `https://pico-space-program.devpost.com/`、Vibe Lab 发布指南 `https://developer-cn.picoxr.com/document/distribute/upload-to-vibelab/`、`PdfRenderer` API `https://developer.android.com/reference/android/graphics/pdf/PdfRenderer`。

**提交前待核（不阻塞开工，实现/真机阶段闭环）**：①Space Pro/PICO OS 6 上 `PdfRenderer` 对复杂 PDF 的 p50/p95 渲染耗时与 120 ms 闸门（R1，soak 报告回填）；②SM8850P 上 1920 宽 ARGB 页加双缓存的 PSS/热稳态（R2）；③各 SAF 文档提供者与文件夹树的持久授权实际行为（R3）；④Devpost 官方模拟器 + `pico-cli` 对 Spatial Compose 双窗、射线与系统 IME 的支持边界（R9）；⑤当期 `vibelab_rules.json` 教育/效率标签键、参赛前缀准确位置与容器字段枚举（D9）；⑥`{{发行主体}}`/`{{联系邮箱}}`/`{{隐私政策网址}}` 与对外材料 COI 复核（R10，用户执行）。

> 本文件第 13–15 章与前 12 章共同构成 SlideSpace 的排期、风险、许可与提交依据。实现阶段如发现 Spatial SDK 6.3.4 真机行为、`PdfRenderer` 性能或 SAF 授权与本文描述有出入（重点：WP4 渲染闸门、WP8 双窗生命周期、WP9 射线映射、D10 soak），以 Space Pro 真机验证过的能力为准，先回写本 SPEC 再改代码。
