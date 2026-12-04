# SpatialFiles 空间文件柜 · PICO Space Program 决赛 3 分钟故事路演套件（用户故事版）

> 赛事：PICO Space Program 2026 中国区线下决赛路演（2026-12-26，北京；套件记录场地为大钟寺 F3，以现场官方通知为准），时长 **3 分钟**，现场 **PICO Space Pro 真机演示**。评分口径 **创新 25 / 视觉 15 / 交互 15 / 功能 25 / 完成度 10 / 路演 10**；准入硬门槛：多窗口、连续 30 分钟无崩溃/卡死/数据丢失；开源与二次开发有加分。
>
> 本件是**故事驱动版**路演套件：以一位原创典型用户「苏晓」答辩前一天的真实处境为主线，把 SpatialFiles v1.0 已交付的真实功能串成一个人的一天。所有功能、键位、数字、素材路径均来自 `/Users/ln/Developer/Personal/spatialfiles-xr` 仓库（README、`docs/SPEC.md`、`docs/SOAK_CHECKLIST.md`、`docs/PRIVACY.md`、`store/`、`vibelab.yaml` 与源码），并与同目录技术线套件 `spatialfiles-xr-tech.md`（技术与生态证据版）互为表里：本件负责「怎么讲成一个人的一天」，技术深挖与 10 问的工程底稿见该件第 4 节与源仓 `docs/SPEC.md`。
>
> 事实口径备注：源仓 `spatialfiles-xr/docs/` 目前只有 `PRIVACY.md`、`SPEC.md`、`SOAK_CHECKLIST.md`、`VIBELAB_RULES.md`，**没有 `docs/ROADSHOW.md`**；任务模板中提到的 ROADSHOW 功能版，由本 kit 仓 `docs/roadshow/spatialfiles-xr-tech.md` 承担。
>
> **叙事红线（上台前全员读一遍）**
> 1. 故事人物「苏晓」是**原创典型用户画像**（数字媒体艺术研三学生），不是具名真实访谈对象；不谎称做过用户访谈，不把她的文件名说成某位真实同学的文件。
> 2. 现场主路径是 **PICO Space Pro 真机实时操作**：主输入为**手柄射线 + 扳机**（密集控件最稳），**蓝牙键盘**是等价兜底与精确通道（搜索、图片缩放、Esc 返回）；裸手注视+捏合只在彩排验证过的 B4 图片缩放环节作为可选签名动作。三条通道分发到同一个 `FileCabinetController` 状态机，键盘不是另一个演示版本。
> 3. `docs/roadshow/assets/spatialfiles/08–19-*.png` 与源仓 `store/screens/real-*.png` 是 Roborazzi + Robolectric 在 JVM 上渲染的**真实生产 Compose 界面树帧**（喂生产控制器 + 确定性夹具），`01/04–07/02` 等 jpg 是这些真实帧的 Pillow 合成图，角标为「真实界面 · JVM 渲染」——**不是 Space Pro 设备实拍截图**。任何时候切到这些图，口播必须说「这是我们用真实界面树渲染的帧」，不得冒充实拍。
> 4. 真机 30 分钟 R1–R6 soak 报告尚未入库（仓库有协议、风险审计表与 45 模拟分钟 `SoakSimulationTest` 结果）；只陈述「45 模拟分钟、2524 个种子动作全过」与「真机 30 分钟协议已备好、决赛前由机主执行归档」，不声称已完成真机 soak。
> 5. v1.0 范围如实：**SMB/NAS 按 SPEC §4.2 回退闸门顺延 v1.1**，生产导航无 SMB 入口、Manifest 不声明 `INTERNET`；现场与幻灯片**不使用** `store/screens/real-smb-*.png` 预留帧，不演示 NAS 连接，不声称视频内置解码（视频转交外部播放器）、不声称云同步/账号/AI。
> 6. 全程不引用任何第三方影视、游戏、小说的 IP 名称或设定，也不点名任何商业竞品；人物、文件名、样例、文案、图标、素材全部原创。

---

## 0. 故事设定：苏晓的答辩前一天

**人物（原创画像）**：苏晓，24 岁，数字媒体艺术专业研三学生，正在做一个空间交互方向的毕业作品，第二天就要答辩。她不是工程师，她的一天被文件追着跑：电脑「下载」里堆着开题报告和架构图；导师上午塞给她一个 U 盘，里面是参考素材包；同学用 GazeDrop 把路演五件套从电脑投到她的头显；她还要在头显里把 PDF、图片、中文 ZIP 一一打开核对、复制备份、删掉过期旧稿。她最怕三件事：**文件找不到、打开要跳应用、未公开的毕设资料被上传或被过度授权。**

**一天四幕（与 3 分钟节拍一一对应）**

| 故事时间 | 苏晓在做什么 | 对应产品能力 | 脚本时间码 |
| --- | --- | --- | --- |
| 07:50 清晨·实验室 | 戴上 PICO 打开空间文件柜；上周她已亲手授权「下载」文件夹，重启后授权还在；她搜「毕设」、按修改时间排序、进 `毕设资料` 文件夹再退回 | SAF `OpenDocumentTree` 持久读写授权、`sources.json` 恢复、来源状态点与计数、即时搜索/排序/网格列表/面包屑 | 0:00–0:50（B1–B3） |
| 09:10 上午·导师的 U 盘 | 插上 U 盘取素材；W1 文件柜与 W2 预览窗同屏，她把 `海报初稿.png` 放大到 2 倍核对海报细节，变换只动图片层、文件名和分辨率固定 | W1+W2 双 Planar 窗、图片 0.5–4× 缩放/旋转/复位、三通道等价、白色液态玻璃视觉 | 0:50–1:16（B4） |
| 10:00 工位·同学投件 | 同学用 GazeDrop 把截图、PDF、照片、笔记、ZIP 五个文件投进 `Download/GazeDrop`；她点收件箱，直接打开答辩 PDF 翻页核对 | GazeDrop 收件箱约定目录、`ACTION_VIEW/SEND` 直达 W2、PdfRenderer 逐页翻页 | 1:16–1:38（B5） |
| 10:20 整理素材 | 打开 `演示素材.zip`，三层 12 条中文目录树展开，行内预览 `架构图.png`；把 U 盘/大文件复制到下载，W2 传输列表五态进度实时可见 | 纯 Kotlin ZIP 树/中文编码回退/路径穿越拒绝、五态传输队列、真实字节流复制、并发 ≤2 | 1:38–2:02（B6） |
| 11:20 整理与分寸 | 新建「答辩当天」文件夹、重命名旧稿；删除过期 `README.md` 时确认卡拦住她——明示永久删除、不进回收站，默认焦点在「取消」，她选取消；再看文件信息卡核对来源 | CRUD、删除二次确认（默认安全焦点）、信息对话框双语类型/来源、触觉三档 | 2:02–2:22（B7） |
| 14:00 下午·外教与窗边 | 合作的外教来实验室，她一键切 English，两窗即时重组；窗边强光，她打开「降低透明度」实白表面、特大字号、减弱动效 | zh/en 200+ 键即时切换不重建、无障碍三件套、≥60dp 热区 | 2:22–2:40（B8–B9） |
| 舞台收束 | 她的答辩前一天，被一个开源、离线、零网络权限的小应用接住；故事背后是 222 个测试与 30 张真实界面帧 | 工程证据、Apache-2.0、45 分钟浸泡、诚实边界、开源生态 | 2:40–3:00（B10–B11） |

**舞台配置（建议 2 人，彩排后定死一种）**

- **主讲 A**：佩戴 PICO Space Pro，负责讲故事与全部真机操作；佩戴场馆麦（应用提示音很轻，不依赖外放）。主用手柄，蓝牙键盘放在讲台伸手可及处（或由 A 手持）。
- **控场 B**：守控场 Mac，负责大屏在「PICO 实时投屏 / S1–S8 幻灯片 / 兜底帧 / 彩排录屏」之间切换、计时（2:30 举「收尾」提示）、盯投屏与录制备份、递键盘/备用手柄、执行兜底决策树。
- **大屏主通道**：优先 USB-C 采集卡/有线投屏头显画面（赛前在会场同一链路实测）；无线投屏仅在网络可控时使用。幻灯片 8 页（第 3 节）与 `assets/spatialfiles/` 19 张编号素材离线打开，Mac + U 盘双备份。
- **暗号**：A 说「我们继续看下一步」= B 切回实时投屏；A 摸左耳 = 全程保持兜底素材模式，不要再切回真机画面。

---

## 1. 三分钟逐秒脚本（0:00–3:00，讲稿 + 同步画面/操作）

> 口播按中文路演语速约 4 字/秒设计，操作与口播重叠进行；每个节拍标注字数与建议时长。`【真机】`=现场设备实时操作；`【帧】`=切到仓库真实渲染帧/合成图；`【幻灯片】`=舞台 pitch 页 S1–S8。
> 总时间轴：B1 0:00–0:12 ｜ B2 0:12–0:26 ｜ B3 0:26–0:50 ｜ B4 0:50–1:16 ｜ B5 1:16–1:38 ｜ B6 1:38–2:02 ｜ B7 2:02–2:22 ｜ B8 2:22–2:32 ｜ B9 2:32–2:40 ｜ B10 2:40–2:50 ｜ B11 2:50–3:00。
> 开场前设备终态：SpatialFiles 已启动并停在 W1「下载」源网格（赛前已完成 SAF 授权与演示数据预置，见第 4 节）；W2 可由任意文件按固定 id 打开；投屏正常；手柄电量充足、键盘已配对。

### B1 ｜ 0:00–0:12（12 秒）｜ 冷开场：苏晓的 07:50

- **故事时刻**：全场灯光聚焦 A，大屏是 S1 封面（蓝色三抽屉柜图标 +「空间文件柜 SpatialFiles」+ 一行「苏晓的答辩前一天」）。A 不先报家门，先把人带进故事。
- **口播逐字稿**（约 46 字，开场留 1 秒静场，语速放慢）：
  > 「早上七点五十，研三学生苏晓戴上 PICO，准备第二天的答辩。她的资料散在四个地方：电脑下载、U 盘、同学投来的文件，还有头显里。」
- **同步画面/操作**：
  1. 0:00–0:03 大屏 S1，A 开口；舞台光聚焦 A。
  2. 0:03–0:12 B 保持 S1（或缓慢推到 `01-poster-2560x1440.jpg` 右侧 W1 玻璃框）；A 的手放在手柄上但**先不操作**——钩子先于演示。
- **幻灯片**：S1。
- **素材路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/03-icon-1024.jpg`（套件副本；源仓 `/Users/ln/Developer/Personal/spatialfiles-xr/store/icon-1024.jpg`）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/02-square-poster-1024.jpg`（源仓 `store/square-poster-1024.jpg`）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/01-poster-2560x1440.jpg`（源仓 `store/poster-2560x1440.jpg`）

### B2 ｜ 0:12–0:26（14 秒）｜ 痛点与答案：别把文件管理器拉成一块平板

- **故事时刻**：点破「四个地方、反复跳应用」的割裂，亮出核心构想——不是把手机文件管理器拉伸成 2D 面板，而是在空间里给她一个文件柜主窗和一个独立预览/传输窗。
- **口播逐字稿**（约 64 字）：
  > 「过去在头显里管文件，要么是把手机文件管理器硬拉成一块平板，要么授权、预览、传输要在好几个应用之间跳。SpatialFiles 把它做成两个原生空间窗口：左边文件柜，右边预览和传输。」
- **同步画面/操作**：
  1. 0:12 B 切 S2（痛点 + 双窗主张，主图 `04-detail-dualwindow-transfers-2560x1440.jpg`）。
  2. A 用手势指向大屏图中 W1/W2 两个玻璃框；若已戴机，可用手柄射线在投屏画面上点一下（不触发设备操作）。
  3. 0:24 B 准备切 PICO 实时投屏；A 确认手柄在 W1 窗口内、焦点正常。
- **幻灯片**：S2。
- **素材路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/04-detail-dualwindow-transfers-2560x1440.jpg`（detail-1 合成卡：W2 图片舞台 + 五态传输）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/08-real-cabinet-zh-2240x1360.png`（W1 纯帧）

### B3 ｜ 0:26–0:50（24 秒）｜ 第一幕·07:50：一次授权，只看她选的文件夹【真机操作 1】

- **故事时刻**：现场第一次出现真机实时画面。苏晓打开文件柜，三个来源的状态点都是绿的；这是功能分（25）与隐私信任的第一块基石。授权动作本身在 T-1 已由机主在真机完成并持久化（`takePersistableUriPermission` + `sources.json`），现场讲授权设计、演真实浏览。
- **口播逐字稿**（约 104 字，操作声与口播并行）：
  > 「七点五十，她打开空间文件柜。第一次使用，它只请她亲手选择一个文件夹——比如系统的『下载』；不申请『所有文件访问』，授权重启不丢，随时可以撤销。左边三个来源：下载里二十个文件、GazeDrop 收件箱五个、U 盘八个，状态和计数都是真实的。她搜『毕设』，列表立刻过滤；按修改时间排序，进『毕设资料』，面包屑一点就退回。」
- **同步画面/操作（秒级 cue 见第 2 节表）**：
  1. 0:26–0:28 B 切 **PICO 实时投屏**：真机 W1 停在「下载」网格，来源栏三源绿点与计数（U 盘源以赛前是否插盘授权为准；无 U 盘时该源不出现，口播「U 盘」改为「还有 U 盘链路」并由 S3 帧补）。
  2. 0:28–0:34 【真机】A 用手柄射线依次扫过「下载 / GazeDrop 收件箱 / U 盘·外接存储」三行（每行约 1 秒，出现 `spatialHoverEffect` 高亮，**无震动无声**），最后停在「下载」。
  3. 0:34–0:40 【真机】射线点搜索框（或键盘 `Ctrl+F`），输入 `pdf`（物理键盘直接输入，确定性最高；中文「毕设」搜索为彩排过的 IME 可选动作）→ 列表即时过滤出 PDF 类文件；清空搜索。
  4. 0:40–0:44 【真机】点「修改时间」排序胶囊 → 顺序重排；点列表视图图标 → 列表带类型/大小/时间元信息；再切回网格、点「名称」。
  5. 0:44–0:50 【真机】点 `毕设资料` 文件夹进入（面包屑变为「下载 / 毕设资料」），点面包屑「下载」或按 `Esc` 退回根；B 在 0:46 可切 S3（首启授权帧 `10-real-first-run-zh`）讲授权三步骤，A 的真机停在 W1 根。
- **幻灯片**：S3。
- **素材路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/10-real-first-run-zh-2240x1520.png`（首启 SAF 引导：三步骤 + 隐私承诺 +「选择文件夹」主按钮）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/08-real-cabinet-zh-2240x1360.png`（W1 三源与夹具文件名）
  - 源仓权威帧目录：`/Users/ln/Developer/Personal/spatialfiles-xr/store/screens/real-first-run-zh.png`、`real-cabinet-zh.png`、`real-cabinet-list-zh.png`
- **兜底要点**：口播中的「下载 20 个 / GazeDrop 5 个 / U 盘 8 个」是商店帧夹具的 canonical 计数（`08` 帧）；现场以真机来源卡的**真实计数**为准——GazeDrop 固定预置 5 个同名文件，下载与 U 盘计数按第 4.1 节预置数据在彩排时核对，A 把逐字稿数字改成屏幕上实际显示的数字（或只说「几十个/五个」这类不会错的量级）。若真机停在首启引导（授权丢失/换设备），不要在台上走系统选择器长流程——A 说「我们正好看看授权引导」，B 切 `10` 帧讲三步骤，A 在头显里点「选择文件夹」后按第 4.3 节 L1 处置；若搜索中文 IME 不顺，改搜 `pdf`/`README` 等 ASCII 子串，中文搜索能力由过滤逻辑与测试、`14` 帧佐证。

### B4 ｜ 0:50–1:16（26 秒）｜ 第二幕·09:10：两个窗口同屏，海报在空间里被放大【真机操作 2】

- **故事时刻**：导师的 U 盘素材里有一张海报初稿，苏晓要核对 2560×1440 的细节。这是视觉分（15）与交互分（15）的主战场，也是「双窗」赛事硬要求的活证据：W1 留在左边，W2 独立窗在右边。
- **口播逐字稿**（约 108 字）：
  > 「九点十分，她点开海报初稿。第二个窗口——预览与传输窗——在 W1 旁边独立打开，两个窗口同屏，谁也不挡谁。她用双手捏合把图放大到两倍，也可以用手柄摇杆，或者键盘的加减零：加、加、零，复位。注意，缩放旋转只作用在图片这一层，文件名和『4.0 MB · PNG · 2560×1440』始终固定在下面。白色液态玻璃、同心圆角、冷蓝反光边，没有一块黑边。」
- **同步画面/操作**：
  1. 0:50–0:53 【真机】A 在 W1 网格射线点 `海报初稿.png` → W2（固定 id `spatialfiles_preview`，920×780dp）在 W1 右侧打开：图片舞台居中、底部六键工具条（上一张/缩小/旋转/放大/复位/下一张）、右上帮助 `?` 与信息 `i`、关闭 `×`；下方传输卡可见。
  2. 0:53–1:00 【真机】主通道：手柄摇杆上推（或点工具条 `+`）两次 → 图片放大到约 2×；射线点旋转按钮一次 → 图片旋转 90°；点复位（或键盘按 `0`）→ 回到 1× 正向。
  3. 1:00–1:06 【真机/可选签名动作】若彩排验证过裸手：A 抬起双手做捏合间距缩放（中点锚、0.5–4×、边界阻尼）；不稳则立即用键盘 `+`/`-`/`0`，口播「三条通道完全等价」。
  4. 1:06–1:12 【真机】按键盘 `→` 切到下一张（或点工具条右箭头）再 `←` 切回；A 用手指向固定的元信息行。
  5. 1:12–1:16 B 切 S4（`04` 双窗详情 + `11` 图片帧）；A 保持 W2 图片舞台在投屏上。
- **幻灯片**：S4。
- **素材路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/11-real-preview-image-zh-1840x1560.png`（图片舞台纯帧：紫山海报 + 固定元信息 + 工具条 + 传输卡）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/04-detail-dualwindow-transfers-2560x1440.jpg`
  - 源仓：`/Users/ln/Developer/Personal/spatialfiles-xr/store/screens/real-preview-image-zh.png`、`real-preview-image-opaque-zh.png`
- **证据口径**：`PreviewWindow.kt` 图像层 `graphicsLayer` 变换与固定元信息；键盘 `Plus/Equals→zoomImageBy(1.15)`、`Minus→1/1.15`、`Zero→resetImageView`、`DirectionLeft/Right→previewStep`；图片手势 `detectTransformGestures` + 双击复位；缩放钳制 0.5–4×。

### B5 ｜ 1:16–1:38（22 秒）｜ 第三幕·10:00：GazeDrop 投来的五件套，点开就看【真机操作 3】

- **故事时刻**：同学在电脑端用 GazeDrop（团队另一个开源项目，负责电脑到头显的局域网快传）把路演文件投进头显；SpatialFiles 不连 GazeDrop 后台，只认系统约定的 `Download/GazeDrop` 目录和安卓分享 Intent——任何应用「分享到空间文件柜」都能直达。
- **口播逐字稿**（约 96 字）：
  > 「十点，同学用 GazeDrop 把五个文件投过来：截图、答辩 PDF、照片、笔记、资料包，自动落进下载里的 GazeDrop 收件箱。她点进收件箱，五张卡片类型、大小清清楚楚；点开那份 PDF，系统 PdfRenderer 逐页渲染，我翻到第二页——页码、文字、表格都在，不用跳出应用。就算不走收件箱，从任何应用分享文件到空间文件柜，冷启动也能直接进到预览。」
- **同步画面/操作**：
  1. 1:16–1:19 【真机】A 射线点 W1 来源栏 `GazeDrop 收件箱`（绿点 · 5 个文件）→ 4+1 网格：`GazeDrop-截图.png`、`GazeDrop-文档.pdf`、`GazeDrop-照片-001.jpg`、`GazeDrop-笔记.txt`、`GazeDrop-资料.zip`。
  2. 1:19–1:24 【真机】射线依次扫过五个类型磁贴（图片蓝、PDF 红、图片橙、文本绿、ZIP 黄），让大屏看清类型色与元信息。
  3. 1:24–1:32 【真机】点 `GazeDrop-文档.pdf` → W2 换为 PDF 舞台（赛前预置 12 页中文 PDF）；点翻页按钮或按 `→`/`PageDown` 一次 → 页码 `第 1 / 12 页` → `第 2 / 12 页`；可再翻一页。
  4. 1:32–1:38 【真机】按 `Esc`/B 关闭 W2 PDF（或点 W2 `×`）回到收件箱；B 切 S5（`07` GazeDrop 详情 + `12` PDF 帧）。
- **幻灯片**：S5。
- **素材路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/07-detail-gazedrop-inbox-2560x1440.jpg`（detail-4：收件箱五卡合成）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/14-real-gazedrop-inbox-zh-2240x1520.png`（收件箱纯帧）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/05-detail-pdf-2560x1440.jpg`（detail-2 PDF）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/12-real-preview-pdf-zh-1840x1560.png`（PDF 第 1 页纯帧；源仓另有 `real-preview-pdf-page2-zh.png` 页码 2/12）
- **兜底要点**：若现场想演「投递」动作，需赛前用 `/Users/ln/Developer/Personal/gazedrop-xr` 的 Mac 伴侣在会场同网络彩排过；**主路径不依赖实时投递**——五个文件赛前已在 `Download/GazeDrop`。PDF 若渲染慢（首次打开），静默等 3–5 秒（页位图 1600px 宽逐页渲染），B 同时切 `12` 帧。

### B6 ｜ 1:38–2:02（24 秒）｜ 第四幕·10:20：中文 ZIP 树与五态传输【真机操作 4】

- **故事时刻**：素材包里是三层中文目录的 ZIP；苏晓要先确认里面的架构图和开题报告，再把大文件复制到备份文件夹。这是功能分（25）最密的 24 秒，也是「真实文件链路 + 真实传输」的证据段。
- **口播逐字稿**（约 106 字，节奏稍快但清晰）：
  > 「打开演示素材.zip：自研的纯 Kotlin 目录树把十二个条目、三层文件夹真实展开——中文文件名不乱码，UTF-8 不行就回退 GBK；目录能折叠，架构图这一行点预览，直接进图片。她再把素材复制到『答辩当天』文件夹：下方传输队列里，排队、进行中、完成、失败、取消五种状态都有真实进度和速度，并发最多两个，切到别的窗口也不中断。」
- **同步画面/操作（秒级 cue 见第 2 节表）**：
  1. 1:38–1:42 【真机】回 W1 下载根，点 `演示素材.zip` → W2 显示 ZIP 树（赛前预设全展开）：`中文文件名-测试/名单.csv`；`演示素材/图片/架构图.png、流程图.png`；`演示素材/文档/会议纪要.txt、开题报告.pdf`；`演示素材/视频/演示片段.mp4`；`说明.txt`，标题「ZIP 内容 · 12 个条目」。
  2. 1:42–1:47 【真机】射线点 `图片` 目录折叠箭头 → 子行收起；再点展开；点 `架构图.png` 行内「预览」按钮 → W2 切到图片预览（架构图）；按 `Esc` 回到 ZIP 树。
  3. 1:47–1:54 【真机】W1 长按 `大文件-传输演示.zip`（或 `演示素材.zip`）约 350ms 出上下文菜单（带进度环）→ 点「复制到…」→ 在目标选择里选赛前建好的 `答辩当天` 文件夹 → 确认。
  4. 1:54–2:00 【真机】视线/射线移到 W2 下半「传输任务」卡：新任务蓝色进度条走动、百分比与速度；若预置大文件（40–80MB）进度可见 5–8 秒，完成变绿色对勾。
  5. 2:00–2:02 B 切 S6（`13` ZIP 树 + `15` 五态传输帧）；A 补半句「失败可以重试，取消是协作式的」。
- **幻灯片**：S6。
- **素材路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/06-detail-zip-tree-2560x1440.jpg`（detail-3）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/13-real-preview-zip-tree-zh-1840x2080.png`（12 条目全展开高帧）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/15-real-transfers-zh-1840x1560.png`（五态焦点：进行中 61%、已完成绿勾、上传 31%、失败重试蓝钮、排队中）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/04-detail-dualwindow-transfers-2560x1440.jpg`
- **证据口径**：`core/zip/ZipTreeBuilder.kt`、`ZipNameCodec.kt`（UTF-8 标志 + GBK 回退、`..` 拒绝、加密提示）；`TransferQueueTest` 11 例（五态 + 100 条终态淘汰）；`SoakSimulationTest` 并发 ≤2 闸门与复制 id 唯一；传输走 `SafFileSource.copyTo` 流式字节（8–64KB 缓冲）。
- **弹性**：若现场复制进度太快或目标选择层级深，跳过活复制，直接用 `15` 帧讲五态（该帧是确定性夹具状态，口播标注「真实状态机渲染帧」）；ZIP 树与行内预览是不可砍证据。

### B7 ｜ 2:02–2:22（20 秒）｜ 第五幕·11:20：删除有一张拦住误操作的确认卡【真机操作 5】

- **故事时刻**：整理旧稿时苏晓差点删掉过期文件；产品用一张确认卡把破坏性操作拦住，而且默认焦点在「取消」。这是完成度（10）与交互细节分。现场**只点取消，绝不真删预置文件**；真实的新建/重命名/删除全链路在 T-1 彩排用一次性文件夹练过（第 4.1 节）。
- **口播逐字稿**（约 84 字）：
  > 「整理到一份过期的 README，她点删除。确认卡写得很清楚：将从设备上永久删除，不进回收站，且无法恢复；『取消』是默认焦点，我们现场选取消——设备里的文件一个字节都不会动。每个文件还能看信息卡：类型、大小、修改时间、来源是本地 SAF 文件夹，全部双语。新建文件夹、重命名，中文输入法和 F2 都能用。」
- **同步画面/操作**：
  1. 2:02–2:06 【真机】A 在 W1 选中赛前放置的一次性目标 `README.md`（或 `临时文件-可删除.txt`），射线点行尾 `⋯` 打开上下文菜单 → 点「删除」（键盘等价：`Tab` 聚焦条目后按 `Delete`）。
  2. 2:06–2:12 【真机】全局确认卡出现：冷灰 scrim（非黑）+ 居中白玻璃卡，标题「删除文件」，正文含文件名与「永久删除、不进入回收站、无法恢复」；左下「取消」（默认焦点）、右下语义红浅底「永久删除」。A 按 `Esc` 或射线点「取消」→ 卡片关闭、文件仍在网格。
  3. 2:12–2:18 【真机】点同一文件的信息入口（菜单「查看信息」或 W2 标题栏 `i`）→「文件信息」对话框：名称、类型「PDF 文档 · 大小 · 时间」、大小、修改时间、来源「本地 SAF 文件夹」；点「完成」关闭。
  4. 2:18–2:22 A 手离控制器，B 切 S7（`18` 删除确认 + `19` 信息卡）。
- **幻灯片**：S7。
- **素材路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/18-real-delete-confirm-zh-2240x1360.png`（删除确认卡，取消持初始焦点）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/19-real-info-dialog-zh-2240x1360.png`（文件信息卡：空间文件柜-功能清单.pdf / 本地 SAF 文件夹）
- **证据口径**：删除走 `deleteDocument` IO 执行 + 失败中文原因；确认卡默认焦点请求在安全动作（`StoreScreenScreenshotTest` 断言）；破坏性触觉 28ms/120Hz/L68 仅在真正确认删除时触发，本拍选取消不应有破坏性触觉（选择/取消为普通反馈或无）。

### B8 ｜ 2:22–2:32（10 秒）｜ 第六幕·14:00：外教来了，一键 English【真机操作 6】

- **故事时刻**：下午合作的外教来实验室；语言切换即时生效、不重启，直接回应国际化与 i18n 完成度。
- **口播逐字稿**（约 38 字）：
  > 「下午外教来实验室。她点顶栏的 EN，整个文件柜立刻变成英文：Downloads、GazeDrop Inbox、USB Drive、New Folder——不重启应用。」
- **同步画面/操作**：
  1. 2:22–2:25 【真机】A 射线点 W1 品牌栏右侧地球图标旁的 `EN` 按钮（键盘等价：`Tab` 移焦到语言按钮 + `Enter`）。
  2. 2:25–2:30 【真机】W1/W2/来源名/按钮即时全英文重组（语言 StateFlow，Activity `configChanges` 不重建）；大屏投屏可见 `Downloads / GazeDrop Inbox / USB Drive / + New Folder`。
  3. 2:30–2:32 【真机】再点 `中` 切回中文（为 B9 中文设置与收尾保持一致；若时间紧可留 English，S8 为中文幻灯片不受影响）。
- **幻灯片**：S7（双语格，`09-real-cabinet-en`）。
- **素材路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/09-real-cabinet-en-2240x1360.png`（英文 W1 纯帧）
  - 源仓：`/Users/ln/Developer/Personal/spatialfiles-xr/store/screens/real-cabinet-en.png`、`real-settings-en.png`
- **证据口径**：`FilesI18n` 200+ 键 zh/en 一一对应，`FilesI18nCompletenessTest` 反射完整性 + 占位符一致。

### B9 ｜ 2:32–2:40（8 秒）｜ 窗边强光：无障碍不是一个大字体开关【真机/帧】

- **故事时刻**：下午窗边光线强，苏晓把玻璃调成近不透明实白、字号调大；这一拍把视觉令牌与无障碍系统工程一起收掉，对应视觉 15 与交互 15。
- **口播逐字稿**（约 40 字）：
  > 「窗边光强，她打开『降低透明度』，所有玻璃表面变成近不透明实白；字号有标准、大、特大三档，还有减弱动效。可点区域不小于 60dp。」
- **同步画面/操作**：
  1. 2:32–2:36 【真机】A 射线点顶栏齿轮进设置 →「显示与无障碍」段 → 打开「降低透明度」开关 → 所有玻璃表面即时转实白（`LocalOpaqueSurfaces` 贯穿）；若设置内滚动/点开关在 8 秒内不顺，立即切 `17` 帧并继续口播。
  2. 2:36–2:40 【真机/帧】点「特大」字号档（或 B 切 `17-real-cabinet-opaque-large-zh` 实白+特大帧）；A 按 `Esc` 回 W1；B 切 S8。
- **幻灯片**：S7（无障碍格：`16` 设置段 + `17` 实白特大）。
- **素材路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/16-real-settings-display-zh-2240x1360.png`（降低透明度/字号三档/减弱动效/捏合触觉开关）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/17-real-cabinet-opaque-large-zh-2240x1360.png`（实白表面 + 特大字号 W1）
- **证据口径**：`MotionPrefsTest` 3 例；截图矩阵覆盖 zh/en × 标准/大字号 × 透明/实底；正文 `#1F2430` on 白玻璃对比度 ≥4.5:1。

### B10 ｜ 2:40–2:50（10 秒）｜ 证据：这不是概念片

- **故事时刻**：从苏晓切到工程可信度，直接回应完成度（10）与功能（25）的疑虑；语气从故事转为笃定的事实。
- **口播逐字稿**（约 56 字）：
  > 「这个故事背后是完整交付：222 个 JVM 与 Robolectric 测试全绿，Python 物料管线 106 个测试；45 模拟分钟、2524 个种子动作的浸泡；30 张界面帧全部由真实 Compose 代码渲染。Apache-2.0 开源，克隆就能构建、跑测试。」
- **同步画面/操作**：
  1. 2:40 B 切 S8（证据页：数字 + 仓库 QR `21-repo-qr.png` + 地址）。
  2. 2:40–2:48 A 口播；B 在侧台备好赛前复跑的终端 `BUILD SUCCESSFUL` 截图（存 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/evidence/test-green.png`，赛前生成），若评委席有副屏可切；**不在台上现场跑测试**（分钟级耗时不可控）。
  3. 2:48–2:50 A 指向 S8 仓库地址/二维码。
- **幻灯片**：S8。
- **素材路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/21-repo-qr.png`（370×370 仓库 URL 二维码）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/01-poster-2560x1440.jpg`、`02-square-poster-1024.jpg`
  - 备查：`/Users/ln/Developer/Personal/spatialfiles-xr/docs/SPEC.md`、`docs/SOAK_CHECKLIST.md`、`README.md`
- **诚实口径**：真机 30 分钟 soak 是「协议齐备、决赛前执行归档」；JVM 帧不说成真机截图；SMB 顺延 v1.1 主动交代（第 5 节 Q9）。

### B11 ｜ 2:50–3:00（10 秒）｜ 收尾：让每一个文件，在空间里各就各位

- **故事时刻**：回到苏晓，落产品主张与致谢；留 1–2 秒掌声窗口。
- **口播逐字稿**（约 40 字）：
  > 「苏晓的答辩前一天，被一个离线、零网络权限、开源的文件柜接住了。SpatialFiles 空间文件柜——让每一个文件，在空间里各就各位。谢谢评委。」
- **同步画面/操作**：
  1. 2:50 B 切 S1 或 S8 结尾态（图标 + 主张 + 仓库地址 + 二维码 +「谢谢」）。
  2. 2:56 A 扶稳/摘下头显（若佩戴），面向评委致意；B 停止观众视角录制但保持大屏画面。
  3. 3:00 计时结束；进入提问环节（第 5 节 10 问备用；技术深挖可直接用同目录 `spatialfiles-xr-tech.md` 第 4 节）。
- **幻灯片**：S1/S8 结尾。
- **素材路径**：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/02-square-poster-1024.jpg`（方海报自带价值文案与仓库信息，适合结尾页）；`03-icon-1024.jpg`。

---

## 2. 演示主路径秒级操作 cue 表（0:26–2:40，主讲 A 与控场 B 共用）

> 彩排时把本表打印成 A4 放讲台；每个 cue 都有「预期画面」，A 做完一个动作余光核对预期，不符立即按第 4.3 节兜底。键位与 `/Users/ln/Developer/Personal/spatialfiles-xr/app/src/main/kotlin/io/github/boulea7/spatialfiles/ui/W1ShortcutResolver.kt`、`ui/PreviewWindow.kt` 完全一致。主通道手柄，键盘为兜底。

| 时间 | A 操作 | 预期画面 | B / 控场 |
| --- | --- | --- | --- |
| 0:26–0:28 | 确认 SpatialFiles 在 W1「下载」网格、投屏正常 | W1 三源栏 + 网格文件；W2 未开或在侧 | 切 PICO 实时投屏 |
| 0:28–0:34 | 手柄射线依次扫三来源行 | 每行 hover 浅蓝高亮、绿点与计数；hover 无触觉 | 盯投屏清晰度 |
| 0:34–0:40 | 点搜索框 / `Ctrl+F`；键盘输入 `pdf`；清空 | 列表即时过滤；清空后恢复 11 项（夹具计数以真机预置为准） | 不切画面 |
| 0:40–0:44 | 点「修改时间」；点列表视图；切回网格 +「名称」 | 排序胶囊选中态移动；列表出现类型/大小/时间元信息 | 准备 S3 |
| 0:44–0:50 | 点 `毕设资料` 进入；点面包屑「下载」/`Esc` 退回 | 面包屑「下载 / 毕设资料」；退回根列表 | 0:46 切 S3 首启帧 |
| 0:50–0:53 | W1 点 `海报初稿.png` | W2 固定 id 窗口在右侧打开图片舞台，元信息固定 | 切回投屏（若在 S3） |
| 0:53–1:00 | 摇杆上推/点 `+` 两次；点旋转；点复位或按 `0` | 图放大 ~2×；旋转 90°；复位 1× 正向；元信息不动 | 数缩放是否跟手 |
| 1:00–1:06 | （可选）双手捏合缩放；不稳则键盘 `+/-/0` | 图像层缩放、边界阻尼；文件名行不动 | 若手势失败不提示，A 自然换键盘 |
| 1:06–1:12 | 按 `→` 再 `←`（或工具条箭头） | 上一张/下一张切换 | 准备 S4 |
| 1:12–1:16 | 口述双窗与玻璃视觉 | W2 图片舞台 + W1 同屏 | 切 S4（04+11） |
| 1:16–1:19 | 点来源栏 `GazeDrop 收件箱` | 4+1 五卡：截图.png/文档.pdf/照片-001.jpg/笔记.txt/资料.zip | 切投屏 |
| 1:19–1:24 | 射线扫五个类型磁贴 | 类型色磁贴 + 大小元信息 | 确保五卡入镜 |
| 1:24–1:32 | 点 `GazeDrop-文档.pdf`；按 `→`/PageDown 一次 | W2 PDF 第 1/12 → 第 2/12 页 | 盯页码变化（关键证据镜头） |
| 1:32–1:38 | `Esc`/点 `×` 关 PDF | 回到 GazeDrop 收件箱 | 切 S5（07+12） |
| 1:38–1:42 | 回下载根，点 `演示素材.zip` | W2 ZIP 树「12 个条目」三层全展开 | 切投屏 |
| 1:42–1:47 | 折叠/展开「图片」目录；点 `架构图.png` 行内「预览」；`Esc` 返回 | 子行收起/展开；W2 切图片预览；返回 ZIP 树 | 盯中文不乱码 |
| 1:47–1:54 | 长按 `大文件-传输演示.zip` 350ms →「复制到…」→ 选 `答辩当天` → 确认 | 菜单带进度环；目标选择后任务入队 | 准备盯传输卡 |
| 1:54–2:00 | 视线指 W2 传输卡 | 新任务进度条增长、百分比/速度；完成绿勾 | 这是功能证据镜头，确保投屏可见 |
| 2:00–2:02 | 口述五态 | W2 传输列表 | 切 S6（13+15） |
| 2:02–2:06 | W1 选中 `README.md` → 行尾 `⋯` →「删除」（或 `Delete`） | 「删除文件」确认卡出现，文件名与永久删除文案 | 切回投屏 |
| 2:06–2:12 | 按 `Esc` 或点「取消」 | 确认卡关闭；文件仍在；无删除触觉 | 准备话术「我们选取消」 |
| 2:12–2:18 | 菜单/信息按钮打开「文件信息」；点「完成」 | 信息卡五行：名称/类型/大小/修改时间/来源「本地 SAF 文件夹」 | — |
| 2:18–2:22 | 手离控制器，口述 CRUD | W1 正常 | 切 S7（18+19） |
| 2:22–2:25 | 点顶栏 `EN`（或 Tab+Enter） | 全 UI 即时英文 | 盯英文重组 |
| 2:25–2:30 | 停留英文界面 | Sources/Buttons 全英文 | 可切 `09` 英文帧对照 |
| 2:30–2:32 | 点 `中` 切回中文 | 全 UI 回中文 | — |
| 2:32–2:36 | 齿轮 → 设置 → 开「降低透明度」 | 玻璃表面转近不透明实白 | 若卡顿切 `16` 帧 |
| 2:36–2:40 | 点「特大」字号（或直接用 17 帧）；`Esc` 回 W1 | 字号放大不截断；实白保持 | 切 S8 |
| 2:40–2:50 | 口述证据数字，指向 QR | S8 证据页 | 展示赛前测试绿条截图（如有副屏） |
| 2:50–3:00 | 收尾金句、致意 | S1/S8 结尾 | 保持画面、停计时、开始录提问环节 |

**时间弹性规则**：若某节拍超时，按「保故事链、砍操作」顺序压缩——
1. 先砍 B9 现场无障碍开关（直接用 `17-real-cabinet-opaque-large-zh.png` 讲，省 8 秒）；
2. 再砍 B8 现场切语言（用 `09-real-cabinet-en` 成对帧讲，省 6 秒）；
3. 再砍 B7 信息卡（只留删除确认，省 6 秒）；
4. 再砍 B6 活复制（保留 ZIP 树与行内预览，五态用 `15` 帧讲，省 6 秒）；
5. B5 PDF 只翻一页、B4 不做旋转只缩放+复位。

**五个不可砍的活证据点**：B3 W1 真实来源与搜索、B4 W1+W2 双窗同屏与图片变换、B5 GazeDrop 收件箱→PDF 直达翻页、B6 中文 ZIP 树展开+行内预览、B7 删除二次确认（取消）。

---

## 3. 八页幻灯片大纲（舞台 pitch deck，≤8 页）

> 制作规格：1920×1080（16:9）；底色用产品令牌冷白 `#F7F9FF`/`#F8FCFF` 系，主色品牌蓝 `#2E5BFF`（主按钮/序号/强调，与图标渐变一致），文字 `#1F2430`；语义红 `#D24B5E` 仅用于删除/失败；字体用 PingFang SC / 思源黑体（仓库物料管线自带 Noto Sans SC，SIL OFL）+ Inter/系统无衬线。所有配图 **contain-fit 进玻璃画框，不拉伸、不裁切关键信息**；含界面的图在页脚标注「真实 Compose 界面树渲染帧/合成图，非设备截图」（现场投屏页除外）。每页备注写对应脚本时间码。
> 图片给两套路径：**套件副本**（本文件位于 `docs/roadshow/`，相对路径 `assets/spatialfiles/...`，做幻灯片直接拖用）与**源仓绝对路径**（物料源头）。

### S1 ｜ 封面：苏晓的答辩前一天

- **标题**：空间文件柜 SpatialFiles
- **副标题**：一个研究生的答辩前一天，与两个在空间里协作的文件窗口
- **要点**：
  - PICO Space Program 2026 中国区决赛 · 3 分钟真机路演（2026-12-26 · 北京）
  - PICO Space Pro 原生空间文件管理 ｜ Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose
  - Apache-2.0 开源 · v1.0 不声明网络权限 · 中英双语 · 无账号/无统计/无广告
  - 仓库：`github.com/Boulea7/spatialfiles-xr`（页内放 `21-repo-qr.png`）
- **配图来源路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/03-icon-1024.jpg`（1024×1024 原创蓝色三抽屉柜图标正本）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/02-square-poster-1024.jpg`（方海报，自带价值文案与仓库信息）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/01-poster-2560x1440.jpg`（宽海报 hero：品牌 + 六枚价值 chips + W1 真实帧玻璃框）
- **对应脚本**：B1（0:00–0:12），B11 复用。

### S2 ｜ 痛点：她的文件散在四个地方

- **标题**：电脑下载、U 盘、投来的文件、头显——四个地方，反复跳应用
- **要点**：
  - 苏晓的处境：找文件靠记忆、预览要跳出文件管理器、复制进度不可见、删除怕误触、未公开毕设不敢授权给「所有文件访问」
  - 多数「VR 文件管理」只是把手机/平板 2D 面板投屏进头显——**有面板，没有空间窗口拓扑，也没有真实授权闭环**
  - SpatialFiles 的答案：W1 文件柜主窗（1120×680dp，来源导航/目录/搜索/CRUD）+ W2 独立预览/传输窗（固定 id `spatialfiles_preview`，920×780dp）同屏，同一 `FileCabinetController` 状态流驱动
- **配图来源路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/04-detail-dualwindow-transfers-2560x1440.jpg`（双窗 + 传输合成卡，重点用 W2 玻璃框）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/08-real-cabinet-zh-2240x1360.png`（W1 三源导航纯帧）
- **对应脚本**：B2（0:12–0:26）。

### S3 ｜ 第一幕 · 07:50：一次授权，只访问她选的文件夹

- **标题**：SAF 树授权 + 持久化：不申请「所有文件访问」，重启不丢、可撤销
- **要点**：
  - `ACTION_OPEN_DOCUMENT_TREE` 选「下载」→ 立即 `takePersistableUriPermission(READ|WRITE)`；tree URI 经 `sources.json` 原子写（tmp+fsync+rename）+ `.bak` + 损坏隔离持久化，启动 IO 协程恢复重建
  - 授权失效/被撤销：源顶部「需要重新授权」状态条 + 中文引导，不崩溃、不影响其他源；取消选择有行内恢复提示
  - 三条真实来源：授权文件夹（SAF/DocumentFile）、U 盘/外接存储（ExternalStorageProvider 卷 + 插拔监听，拔出 2s 置「已拔出」）、GazeDrop 收件箱（派生 `Download/GazeDrop`）
  - v1.0 源码 Manifest 不声明任何权限，合并清单无 `INTERNET`；无账号/云/统计/崩溃 SDK，`allowBackup=false`，中英隐私政策随仓
- **配图来源路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/10-real-first-run-zh-2240x1520.png`（首启授权引导整帧：三步骤 + 隐私行 +「选择文件夹」）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/08-real-cabinet-zh-2240x1360.png`（授权后三源绿点计数）
- **对应脚本**：B3（0:26–0:50）。

### S4 ｜ 第二幕 · 09:10：两个窗口同屏，图片在空间里被放大

- **标题**：W1 浏览、W2 预览——变换只作用于图像层，信息永远固定
- **要点**：
  - 双 Planar 窗在 Shared Space 同屏：W1 是 Manifest `MainPlanarWindow` 进程导航根；W2 固定 id 幂等路由（已开则前置换内容，绝不每次 new 容器），开关 30 次窗口数/Compose 树/FD 不增长
  - 图片：`ImageDecoder` 采样（长边 ≤4096 + 降采样）+ Lru 缓存；双手捏合 0.5–4×（中点锚、边界阻尼）、单手平移、双击复位、旋转；键盘 `+/-/0/←/→`、手柄摇杆等价
  - 文件名与「大小 · 格式 · WxH」元信息固定在舞台底部，不随缩放旋转移动
  - 视觉语言：白色液态玻璃（冷白高不透明基线 `0xF8FFFFFF`）、同心圆角 32/22/16dp、冷蓝反光边；禁黑色/深灰实色描边、无 emoji 图标、原创线性 VectorDrawable
- **配图来源路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/11-real-preview-image-zh-1840x1560.png`（图片舞台 + 工具条 + 传输卡）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/04-detail-dualwindow-transfers-2560x1440.jpg`
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/03-icon-1024.jpg`（品牌蓝图标）
- **对应脚本**：B4（0:50–1:16）。

### S5 ｜ 第三幕 · 10:00：GazeDrop 投来的五件套，点开就看

- **标题**：约定目录 + 系统分享 Intent：电脑→头显→预览，一条闭环
- **要点**：
  - GazeDrop 收件箱 = 授权 Download 树下的 `Download/GazeDrop` 约定目录，来源卡显示真实文件数；GazeDrop 是团队独立开源的局域网快传项目，SpatialFiles **不连它的后台/端口/配对数据**，只认目录约定
  - Manifest 注册 `ACTION_VIEW`/`ACTION_SEND`（图片/PDF/ZIP/文本/`*/*`），`singleTask` Activity 冷热启动解析 content URI、查显示名/大小后直达 W2
  - PDF：系统 `PdfRenderer` 按 W2 宽度 2× 逐页渲染、页位图离开页面 `recycle()`、`PdfRenderer/ParcelFileDescriptor` `use{}` 关闭；30 页连翻 10 遍无泄漏
  - 边界诚实：SpatialFiles 不实现视频解码，mp4 等经 FileProvider（仅暴露 `cache/shared/`、`files/spatialfiles/transfers/`）授临时读权限发 `ACTION_VIEW` 转交专业播放器/系统选择器
- **配图来源路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/07-detail-gazedrop-inbox-2560x1440.jpg`（收件箱五卡详情卡）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/14-real-gazedrop-inbox-zh-2240x1520.png`
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/05-detail-pdf-2560x1440.jpg`、`12-real-preview-pdf-zh-1840x1560.png`
- **对应脚本**：B5（1:16–1:38）。

### S6 ｜ 第四幕 · 10:20：中文 ZIP 树与五态传输队列

- **标题**：每一类文件都有真实解析器；每一次复制都有状态、进度与归宿
- **要点**：
  - ZIP：自研纯 Kotlin `ZipTreeBuilder` 层级树（目录整行展开、文件行内预览/提取、「全部解压到…」选 SAF 目标）；`ZipNameCodec` 处理 UTF-8 标志与无标志中文 GBK 回退；拒绝 `..` 路径穿越；加密包明确提示暂不支持；≥500 条目不乱码
  - 传输五态：排队 / 进行中（进度条+百分比+速度）/ 完成（绿勾）/ 失败（蓝色重试）/ 已取消；`TransferQueue` 状态机 + 终态历史 100 条淘汰；IO 协程真实字节流、全局并发 ≤2、协作取消与整文件重试
  - 复制/移动跨授权树走字节流；同名策略：自动重命名 / 覆盖（二次确认）/ 跳过；W2 与应用级 Scope 承担，切窗/摘头显不中断
  - U 盘链路：经 SAF ExternalStorageProvider 卷授权，App 不直接打开 USB 设备；FAT32 必测、exFAT 真机矩阵回写（SPEC 验收项）
- **配图来源路径**（建议左右拼版）：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/06-detail-zip-tree-2560x1440.jpg`
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/13-real-preview-zip-tree-zh-1840x2080.png`（12 条目三层全展开）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/15-real-transfers-zh-1840x1560.png`（五态焦点）
- **对应脚本**：B6（1:38–2:02）。

### S7 ｜ 整理的分寸：删除确认、文件信息、中英双语、无障碍

- **标题**：破坏性操作拦一道，每一个人都能用
- **要点**：
  - 删除二次确认：明示「从设备上永久删除，不进入回收站，且无法恢复」+ 文件名；**默认焦点在「取消」**；确认后 IO 执行、失败给完整中文原因；新建文件夹/重命名（非法字符拦截、`F2`）/复制/移动全链路
  - 文件信息卡：名称、本地化类型（PDF 文档 · 大小 · 时间）、大小、修改时间、本地化来源（本地 SAF 文件夹）
  - 中英即时切换：200+ 键反射完整性测试，StateFlow 重组不重建 Activity；来源名双语映射（下载/Downloads、GazeDrop 收件箱/GazeDrop Inbox、U 盘/USB Drive）
  - 无障碍令牌层：降低透明度（所有玻璃面转近不透明实白）、字号标准/大/特大（1.0/1.15/1.3×）、减弱动效（加载指示变静态图标）、可点 ≥60dp、相邻 ≥16dp、hover 零触觉零音效、刻意提交三档触觉 + 单一可关提示音
- **配图来源路径**（四格）：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/18-real-delete-confirm-zh-2240x1360.png`
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/19-real-info-dialog-zh-2240x1360.png`
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/09-real-cabinet-en-2240x1360.png`
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/16-real-settings-display-zh-2240x1360.png`、`17-real-cabinet-opaque-large-zh-2240x1360.png`
- **对应脚本**：B7（2:02–2:22）、B8（2:22–2:32）、B9（2:32–2:40）。

### S8 ｜ 证据与收尾：不是概念片

- **标题**：222 个测试 · 45 模拟分钟浸泡 · 30 张真实界面帧 · Apache-2.0
- **要点（左列数字，右列二维码/物料）**：
  - **完成度**：222 个 Gradle JVM/Robolectric 测试全绿（控制器状态机 22 项、传输队列 11 项、`SoakSimulationTest` 4 项、SAF 接线 8 项、30 张截图断言、i18n 完整性等）；Python 物料工具 106 个 unittest 全过（对比度/CJK 断行/品牌回归/图标管线/清单门禁）
  - **稳定性前置**：固定种子 `20261204`、45 模拟分钟（竞赛 30 分钟门槛的 1.5 倍）、2700 拍、2524 个种子动作（语言切换 94、CRUD 151、复制移动 42、VIEW 直达 197、SAF 授权 152、返回链 109），7 次会话轮换 + 每 250 拍从真实 JSON 存储重载断言；审计修复 3 个真实无界/竞争问题（传输历史上限、复制 id 唯一、并发 ≤2 闸门）
  - **视觉工程**：30 张 `real-*.png` 由 Robolectric NATIVE 图形 + Roborazzi 1.49 渲染生产 Compose，断言 PNG 存在、>30KB、IHDR 精确尺寸；海报/详情/图标由参数化 Python 管线合成，过 WCAG 对比度与 CJK 断行回归；R1001 三层图标过官方红线
  - **交付与边界**：Kotlin + Spatial SDK 6.3.4、arm64-v8a、16KB ELF 对齐、`spatial-lint --strict` 0 error；Apache-2.0 + 中英隐私政策 + 许可台账；**诚实切线**：SMB/NAS 按闸门顺延 v1.1（代码与测试保留、v1.0 无入口无网络权限）；真机 30 分钟 soak 按 `docs/SOAK_CHECKLIST.md` 协议决赛前执行归档
  - 仓库与二维码：`https://github.com/Boulea7/spatialfiles-xr`；二维码 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/21-repo-qr.png`
- **配图来源路径**：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/21-repo-qr.png`
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/01-poster-2560x1440.jpg`、`02-square-poster-1024.jpg`、`03-icon-1024.jpg`
  - 赛前自备：终端 `./gradlew --offline assembleDebug testDebugUnitTest` 的 `BUILD SUCCESSFUL` 截图存 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/evidence/test-green.png`
  - 备查文档：`/Users/ln/Developer/Personal/spatialfiles-xr/docs/SPEC.md`、`docs/SOAK_CHECKLIST.md`、`docs/PRIVACY.md`
- **对应脚本**：B10（2:40–2:50）、B11（2:50–3:00）。

---

## 4. 真机演示步骤与失败兜底（设备没反应时怎么办）

### 4.1 赛前准备（T-2 天与 T-30 分钟）

**T-2 天（机主本人执行；Agent 不代跑 adb 写操作、不佩戴设备）**

1. **干净构建并复跑测试**（JDK21 主力；云端 JDK17 换 `temurin-17`）：
   ```sh
   cd /Users/ln/Developer/Personal/spatialfiles-xr
   JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 \
   ANDROID_HOME=$HOME/Library/Android/sdk \
   ./gradlew --offline assembleDebug testDebugUnitTest
   ```
   确认 222 测试全绿；截 `BUILD SUCCESSFUL` 绿条图存 `docs/roadshow/assets/spatialfiles/evidence/test-green.png`。
2. **装机双机热备**：`adb install -r app/build/outputs/apk/debug/app-debug.apk` 装到主力 Space Pro 与备用机（若有第二台）；记录 `adb shell pidof io.github.boulea7.spatialfiles` 起始 PID。
3. **执行真机浸泡协议**：按 `docs/SOAK_CHECKLIST.md` 第 1 节完成至少一轮 30 分钟六检查点 soak（0 崩溃/0 ANR 门槛）并填采样表；时间不足则至少把演示主路径彩排 3 遍并覆盖 t=10（PDF 连翻）、t=15（ZIP）、t=20（传输/取消/重试）、t=25（中英/无障碍/分享直达）、t=30（图片手势/返回链）。
4. **预置演示数据（关键，决定现场节奏；文件名与商店帧同名，保证真机画面与兜底帧视觉连续）**。在 Mac 临时空目录造素材，再经 GazeDrop/Mac 伴侣或 `adb push` 放入头显已授权的 `Download/` 树：

   | 头显位置 | 文件名 | 规格/用途 |
   | --- | --- | --- |
   | `Download/` | `海报初稿.png` | 2560×1440 PNG（`sips -s format png /Users/ln/Developer/Personal/spatialfiles-xr/store/poster-2560x1440.jpg --out /tmp/sf-demo/海报初稿.png`，或 Pillow 造品牌紫渐变图）；B4 缩放主角 |
   | `Download/` | `空间文件柜-功能清单.pdf` | 12 页中文 PDF（蓝标题栏+段落+表格+页码；可用任意 12 页中文 PDF 导出改名）；B5 翻页 |
   | `Download/` | `演示素材.zip` | 约 23MB，12 条目三层中文目录（结构严格对齐 `13` 帧，命令见下）；B6 ZIP 树 |
   | `Download/` | `大文件-传输演示.zip` | 40–80MB（可 `mkfile`/打包任意文件），保证 B6 复制进度可见 5–8 秒 |
   | `Download/` | `会议纪要-1204.txt`、`README.md` | 文本磁贴与 B7 删除确认（用一次性内容，删除演示只点取消） |
   | `Download/毕设资料/` | `开题报告.pdf`、`架构图.png`、`流程图.png`、`会议纪要.txt` | B3 下钻文件夹；可从 ZIP 内容解出 |
   | `Download/GazeDrop/` | `GazeDrop-截图.png`、`GazeDrop-文档.pdf`、`GazeDrop-照片-001.jpg`、`GazeDrop-笔记.txt`、`GazeDrop-资料.zip` | B5 收件箱五卡，与 `07/14` 帧同名同类型（`GazeDrop-资料.zip` 可直接用 `演示素材.zip` 复制改名） |
   | U 盘（可选） | 2–3 个中文命名文件 + 一张图片 | B3 来源栏 U 盘绿点；赛前插入并在 SAF 中授权该卷 |
   | `Download/答辩当天/` | 空文件夹（赛前建好） | B6「复制到…」目标，避免台上新建文件夹输入中文 |

   一键造 ZIP（在全新空目录执行）：
   ```sh
   mkdir -p /tmp/sf-demo/演示素材/{图片,文档,视频} /tmp/sf-demo/中文文件名-测试
   # 用仓库 store 图片充当 架构图.png/流程图.png/截图 等；用任意中文 PDF/TXT 占位
   cp /Users/ln/Developer/Personal/spatialfiles-xr/store/poster-2560x1440.jpg /tmp/sf-demo/演示素材/图片/架构图.png
   # …放入 流程图.png、会议纪要.txt、开题报告.pdf、演示片段.mp4（任意占位）、名单.csv、说明.txt
   cd /tmp/sf-demo && zip -r -X 演示素材.zip 演示素材 中文文件名-测试
   cp 演示素材.zip GazeDrop-资料.zip
   # 推送到头显（设备已授权调试、机主本人执行）：
   adb push /tmp/sf-demo/演示素材.zip /sdcard/Download/演示素材.zip
   adb push /tmp/sf-demo/GazeDrop-资料.zip /sdcard/Download/GazeDrop/
   ```
   > 中文 ZIP 编码坑：macOS `zip` 对中文文件名的 UTF-8 标志处理若在头显乱码，正是 `ZipNameCodec` GBK 回退的用武之地；**赛前必须在真机打开一次确认不乱码**，异常则用 Python `zipfile`（显式置 `flag_bits |= 0x800`）或 `ditto -c -k --sequesterRsrc` 重打包。
5. **完成授权与状态预置**：冷启动 → 首启引导点「选择文件夹」→ 系统选择器定位「下载」→ 允许；确认 W1 三源（含 GazeDrop 派生项）绿点计数；插入 U 盘并授权卷；启动一次 W2 确认固定 id 窗口；设置中确认语言中文、字号标准、降低透明度关、减弱动效关（要展示过渡）、触觉/音效开。
6. **外设与链路**：蓝牙键盘充满电并与 Space Pro 配对（备一把有线/第二把键盘）；两个手柄电量 ≥80%、完成射线校准；头显电量 ≥80% 或接电，备充电宝/线；与场地方确认大屏接收方式，**在决赛会场同一网络/同一 HDMI 或采集链路实测一次**；优先 USB-C 采集卡有线投屏。
7. **录制兜底视频（合法且诚实；目录已建好）**：彩排时用设备录屏/采集卡按节拍录 5 段 + 1 条完整 3 分钟，存 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/recordings/`：`sf-1-cabinet-search.mp4`（B3 浏览搜索）、`sf-2-dualwindow-image.mp4`（B4 双窗缩放）、`sf-3-gazedrop-pdf.mp4`（B5 收件箱 PDF）、`sf-4-zip-transfers.mp4`（B6 ZIP+传输）、`sf-5-crud-bilingual-a11y.mp4`（B7–B9）。这些是**彩排真机录屏**，只作兜底，正常路径不得冒充实时。
8. **视觉兜底包**：控场 Mac 离线打开本文件第 3 节全部 S 页（导出 PPTX+PDF）、`assets/spatialfiles/` 19 张编号素材 + `21-repo-qr.png`、源仓 `store/screens/` 整目录 30 帧；关闭通知与自动休眠；U 盘 + 云盘各一份。
9. 打印本文件第 2 节 cue 表与第 4.3 节决策树各一份给 A/B；A/B 对表 3:00 总时长、五个不可砍证据点、压缩顺序与暗号。

**T-30 分钟（现场）**

- [ ] 头显开机、亮度中高、系统字号默认、勿扰/通知关闭、电量与温度正常（不烫）。
- [ ] 蓝牙键盘连接测试：任意输入框按键；`Ctrl+F` 聚焦搜索、`+/-/0` 在图片窗生效、`Esc` 返回链正确。
- [ ] 手柄射线在 W1 来源栏/网格/工具条移动顺滑，扳机有反馈；备用手柄就位。
- [ ] 投屏到大屏成功、方向/分辨率正确、延迟可接受；A 头显所见与大屏一致；观众视角录制备份待命。
- [ ] 启动 SpatialFiles：来源授权与计数还在（`sources.json` 恢复）；五个 GazeDrop 文件、ZIP 中文树、12 页 PDF、`海报初稿.png` 逐一快速点开确认；按一次搜索确认响应。
- [ ] 飞行模式按叙事需要：**若投屏依赖 Wi-Fi 则不开飞行模式**，口播改为「v1.0 合并清单无 INTERNET 权限，飞行模式下整条本地链路同样可用」；离线证据可在彩排录屏中展示。
- [ ] 控场 Mac 的 S1–S8、兜底帧、录屏、测试绿条截图、仓库本地副本（`/Users/ln/Developer/Personal/spatialfiles-xr`）全部离线可开。
- [ ] A/B 对表与暗号；舞台操作区清空（手柄主通道不依赖大动作空间；裸手缩放仅在确认光照与手位后启用）。

### 4.2 现场主路径（与第 1 节脚本一致的操作清单）

1. A 讲故事 B1–B2，B 放 S1→S2。
2. B 切 PICO 投屏；A 扫三来源、搜索/排序/视图/面包屑（B3）。
3. A 开 `海报初稿.png` → W2 双窗 → 缩放/旋转/复位/切换（B4）。
4. A 进 GazeDrop 收件箱 → 开 PDF → 翻页（B5）。
5. A 开 `演示素材.zip` → 折叠/行内预览 → 复制大文件到 `答辩当天` → 看传输进度（B6）。
6. A 对 `README.md` 走删除确认 → 取消 → 看信息卡（B7）。
7. A 切 English 再切回（B8）；开降低透明度/特大字号（B9，可压缩为帧）。
8. B 切 S8，A 讲证据与收尾（B10–B11）。

### 4.3 失败分级兜底决策树（设备没反应时怎么办）

> 总原则：**不慌、不反复猛点、不道歉式解释**；A 用一句「我们正好看看它的降级/等价设计」把事故转成叙事；B 在 10 秒内开始切兜底素材。每一级都有明确切换动作与话术。

**L0 — 单个输入通道失灵（键盘某键无响应 / 手柄射线不动 / 凝视不高亮）**

- 判定：应用画面正常、其他通道可用，仅一个通道无响应超过 3 秒。
- 处置：立即换等价通道——手柄不灵就拉键盘用 `Tab/Enter/Esc` 与 `Ctrl+F`、`+/-/0`；键盘不灵就用手柄射线点同一控件；裸手捏合只在彩排验证过的环节使用。
- 话术：「注视、手柄、键盘是三条等价通道，分发同一个状态机；我换手柄/键盘继续，操作完全一样。」
- 预防：赛前确认键盘电量/配对；按钮聚焦时 `Space` 可能让位，翻页/缩放改用 `→`/`+`。

**L1 — 单功能卡住（SAF 选择器不弹/卡住、W2 不开或白屏、某个文件预览失败、搜索无结果）**

- 判定：应用整体存活，某一动作 5–10 秒无预期反馈。
- 处置：
  1. 静默等待 5–10 秒（PDF 逐页渲染、SAF 游标查询、大图采样首次有耗时）。
  2. 按 `Esc`/手柄 B 走返回链（对话框→菜单→W2→子路由→目录栈），或点 W2 `×` 后重新点文件（固定 id 幂等路由，会重建内容不毁控制器）。
  3. SAF 授权异常：**不在台上走完整系统选择器**；用 S3 的 `10` 帧讲授权设计，A 可点「选择文件夹」试一次，卡住即 Esc 退出，口播「授权在赛前已持久化，重启恢复」。
  4. 单文件预览失败：换预置的同类备份文件（PDF↔`GazeDrop-文档.pdf`/`空间文件柜-功能清单.pdf`；图片↔`海报初稿.png`/`GazeDrop-照片-001.jpg`；ZIP↔`演示素材.zip`/`GazeDrop-资料.zip`）；坏文件有中文错误态与「用其他应用打开」。
  5. B 同时把大屏切到当前节拍对应高清帧，A 继续口播不中断。
- 话术：「每种类型都有独立的错误态和外部打开入口，一个文件打不开不会拖垮整个文件柜；我们换一个同类型文件。」

**L2 — 应用无响应 / 崩溃 / 闪退 / 画面冻结**

- 判定：投屏画面冻结 >5 秒、头显弹「应用无响应」或回到 PICO 桌面。
- 处置（目标 20 秒内回到可讲状态）：
  1. A 在头显里点「等待」（若有 ANR 框）；若已退出，从 PICO 桌面/最近任务重开「空间文件柜」。
  2. 重开后 `SpatialApplication` 在 IO 协程从 `sources.json`/`settings.json` 恢复来源与设置（原子写 + `.bak` + 损坏隔离）；授权树持久 URI 由系统持有，W1 直接回到真实来源——**这正是 B10 证据的现场活证**。
  3. 若 B 在场且赛前授权 adb，可执行（机主本人）：`adb shell am force-stop io.github.boulea7.spatialfiles` 后 `adb shell am start -W -n io.github.boulea7.spatialfiles/.platform.LaunchActivity`，并 `adb logcat -d | grep -E "FATAL EXCEPTION|ANR in io.github.boulea7.spatialfiles|spatialfiles" | tail -100` 留证。
  4. B **立即**把大屏切到兜底录屏对应段（`recordings/sf-*.mp4`，若已录制）或当前节拍帧包；A 用承接词保持故事。
  5. 恢复后从最近的稳定节拍继续，跳过刚失败的操作，用对应 `real-*.png` 帧补讲该功能。
- 话术：「现场真机的偶发状况，正好说明我们为什么做原子持久化和分级兜底——授权和设置都在本地，重启即恢复。下面这一段是我们赛前在同一构建上录的真机实录。」
- 赛后：按 `docs/SOAK_CHECKLIST.md` 采集 logcat/meminfo/温度，记入真机报告；可复现崩溃当晚修复并重新彩排。

**L3 — 投屏/大屏链路故障（头显与应用正常，大屏没画面或卡顿）**

- 判定：A 在头显里操作正常，但舞台大屏无 PICO 画面/花屏/延迟不可接受。
- 处置：
  1. B 立即把大屏切到控场 Mac 的 S1–S8 幻灯片，故事照讲；A 继续佩戴设备完成演示，B 按节拍切换离线高清帧/彩排录屏与 A 的解说同步。
  2. 尝试重连（采集卡重插/换 HDMI/重开 PICO 投屏），30 秒内不成功不再纠缠。
  3. 有彩排录屏则按当前节拍播放 `sf-1`–`sf-5` 对应片段，明确说「这是彩排时在真机上录的片段」。
- 话术：「现场投屏链路有点小状况，没关系——我们备了全套真实界面帧和彩排真机录屏，苏晓的一天不停。」

**L4 — 设备完全不可用（头显没电/死机/被占用/现场无 Space Pro）**

- 判定：头显无法启动或无法进入应用，短时间不能恢复；备用机也不可用。
- 处置：启动**零设备叙事版**（全程 3 分钟照讲，画面用离线物料）：
  1. B 按脚本节拍播放 S1–S8，功能页直接全屏 `assets/spatialfiles/04–19` 关键帧（第 3 节每页已列路径）；需要动态感时播放 `recordings/` 彩排录屏。
  2. A 的讲述从「我手里这台设备」改为「我们在 Space Pro 上的完整实现与彩排记录」，并主动、诚实标注三类证据：JVM 真实 Compose 渲染帧、彩排真机录屏、待归档的真机 30 分钟 soak。
  3. 把话题引向可核对证据：控场 Mac 上赛前跑好的 222 测试绿条截图/CI、本地仓库 `/Users/ln/Developer/Personal/spatialfiles-xr`（可现场展示 `AndroidManifest.xml` 无权限、`W1ShortcutResolver.kt`、`TransferQueueTest`）、`docs/SPEC.md`、`docs/SOAK_CHECKLIST.md`。
  4. 邀请评委赛后到展位用真机体验；若评委要求现场看代码，B 可开 GitHub 页或本地仓库。
- 话术：「今天设备临时无法上场，但这套产品的每一帧界面都来自真实 Compose 代码、每一条行为都有测试锁定；我用三分钟把苏晓的一天讲完，欢迎赛后到我们展位上手。」

**黄金 10 秒动作卡（贴在讲台）**

1. 停手、不连点；看画面属于哪一级（L0–L4）。
2. A 说一句过渡话（换通道 / 等渲染 / 重启恢复 / 切录屏）。
3. B 10 秒内切：L0 不切画面；L1 切当前帧；L2 切录屏段 + 协助重启；L3 切幻灯片/录屏；L4 切离线图集。
4. 恢复后从最近稳定节拍继续，按第 2 节弹性规则压缩可砍环节。
5. 任何兜底素材出现时，口播标注其性质（真实渲染帧 / 彩排录屏），不把兜底说成实时真机。

**网络故障不是故障**：v1.0 无 `INTERNET` 权限，本地主链路离线完整；现场 Wi-Fi 异常时可主动开飞行模式演 B3–B6，反而是隐私与离线卖点（注意 Wi-Fi 投屏与飞行模式二选一）。

### 4.4 兜底素材清单（全部本机已存在，路径已核对）

| 用途 | 绝对路径 |
| --- | --- |
| 封面/结尾主视觉 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/01-poster-2560x1440.jpg`、`02-square-poster-1024.jpg`、`03-icon-1024.jpg`、`21-repo-qr.png` |
| 双窗+传输 hero（B2/B4/B6） | `.../assets/spatialfiles/04-detail-dualwindow-transfers-2560x1440.jpg`、`11-real-preview-image-zh-1840x1560.png` |
| 授权/浏览（B3） | `.../assets/spatialfiles/10-real-first-run-zh-2240x1520.png`、`08-real-cabinet-zh-2240x1360.png`、`09-real-cabinet-en-2240x1360.png` |
| GazeDrop/PDF（B5） | `.../assets/spatialfiles/07-detail-gazedrop-inbox-2560x1440.jpg`、`14-real-gazedrop-inbox-zh-2240x1520.png`、`05-detail-pdf-2560x1440.jpg`、`12-real-preview-pdf-zh-1840x1560.png` |
| ZIP/传输（B6） | `.../assets/spatialfiles/06-detail-zip-tree-2560x1440.jpg`、`13-real-preview-zip-tree-zh-1840x2080.png`、`15-real-transfers-zh-1840x1560.png` |
| 删除/信息（B7） | `.../assets/spatialfiles/18-real-delete-confirm-zh-2240x1360.png`、`19-real-info-dialog-zh-2240x1360.png` |
| 双语/无障碍（B8/B9） | `.../assets/spatialfiles/09-real-cabinet-en-2240x1360.png`、`16-real-settings-display-zh-2240x1360.png`、`17-real-cabinet-opaque-large-zh-2240x1360.png` |
| 源仓完整 30 帧与营销图 | `/Users/ln/Developer/Personal/spatialfiles-xr/store/screens/real-*.png`、`/Users/ln/Developer/Personal/spatialfiles-xr/store/{poster-2560x1440.jpg,detail-1.jpg,detail-2.jpg,detail-3.jpg,detail-4.jpg,square-poster-1024.jpg,icon-1024.jpg}` |
| 工程证据文档 | `/Users/ln/Developer/Personal/spatialfiles-xr/docs/SPEC.md`、`docs/SOAK_CHECKLIST.md`、`docs/PRIVACY.md`、`README.md`、`vibelab.yaml` |
| 技术线姊妹套件（Q&A 深挖） | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/spatialfiles-xr-tech.md` |
| 彩排录屏（赛前生成） | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/recordings/sf-1..sf-5-*.mp4`（目录已建） |
| 测试绿条截图（赛前生成） | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/evidence/test-green.png`（目录已建） |
| 控场连接/显示排障参考（本 kit） | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/MAC_CONNECTION_TROUBLESHOOTING.md`、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/DOCK_AND_DISPLAY_GUIDE.md` |

> 注意：`store/screens/real-smb-*.png`（5 张）是 SMB 顺延 v1.1 的预留回归帧，**不进入本套件幻灯片与兜底序列**；任何兜底图集只取上表 19 张编号素材与 v1.0 帧。

---

## 5. 评委十个刁钻问题与回答（故事版）

> 回答原则：先直接给结论，再给可核对证据（文件/测试/数字/路径），最后诚实边界。每题准备 20–35 秒口播版；括号内为可展示物证。技术深挖（双窗同步、权限表、浸泡采样、许可台账）可直接引用同目录 `spatialfiles-xr-tech.md` 第 4 节 Q1–Q10。

**Q1（故事真实性）：你讲的苏晓是真实用户吗？做过用户访谈吗？一个编出来的研究生，凭什么代表评委见过的真实需求？**
A：苏晓是我们基于产品完整使用链路构建的**原创典型用户画像**——数字媒体专业研三学生、答辩前整理毕设资料，不是具名访谈对象，这一点我如实说明。但她一天里的每个动作都对应 v1.0 已交付、有测试锁定的功能：SAF 授权与持久恢复、三来源导航、中文搜索排序、双窗图片变换、GazeDrop 直达 PDF、中文 ZIP 树、五态传输、删除确认、中英切换、无障碍开关。我们没有把路演故事建立在虚构功能上——故事是包装，证据是代码和 222 个测试。决赛前我们会按 `SOAK_CHECKLIST.md` 在真机完成 30 分钟浸泡，并找 2–3 位真实学生/创作者走查，把反馈补进报告。评委可核对的是仓库里的测试、30 张真实界面帧和可克隆构建的工程，而不是人物是否真实存在。

**Q2（真机与素材）：大屏上这些画面是 Space Pro 真机拍的吗？现在台上这台设备真的在跑你们的应用，还是预录/渲染？**
A：分三类如实说。第一，今天大屏主路径是我戴着的 Space Pro 实时真机操作，走真实 SAF 授权目录和真实文件；第二，幻灯片和兜底里的 `real-*.png` 是 Roborazzi + Robolectric 在 JVM 上渲染的**真实生产 Compose 界面树**，用的是真实 `CabinetScreen`/`PreviewWindow` 和生产控制器加确定性夹具，断言了 PNG 尺寸和 IHDR，不是手绘 mock，图上角标「真实界面 · JVM 渲染」就是为此而设，它不是设备截图；第三，我们彩排会录分段真机录屏作为兜底，出现时会明确标注。真机 30 分钟 soak 报告目前还没入库，仓库里有的是协议、风险审计表和 45 模拟分钟浸泡结果，我们不会把 JVM 验证说成真机验证。

**Q3（叙事与评分）：文件管理是最枯燥的品类，你用一个学生的一天讲故事，会不会把创新讲软了？这三分钟里创新分（25）的硬证据在哪？**
A：故事恰恰是为了让创新被看见，而不是替代证据。创新有三层硬东西，都在故事节拍里有活动作：第一，**形态创新**——不做「手机文件管理器拉伸成 2D 面板」，而是 W1 `MainPlanarWindow` 加固定 id 的 W2 `spatialfiles_preview` 两个独立 Planar 窗在 Shared Space 同屏，B4 评委能直接看到双窗协作；第二，**交互与闭环创新**——图片变换只作用于图像层、元信息固定，GazeDrop 投件经约定目录和系统分享 Intent 直达 W2，把「电脑→头显→预览」断链接上；第三，**架构创新**——核心层零 Android 依赖纯 Kotlin，`FileSource` 端口七个方法，测试夹具与真实 SAF 共用同一状态机，所以台上手柄、键盘、凝视捏合是同一条代码路径。故事负责让评委记住「为什么需要」，这些动作和测试负责证明「真的做到了」。

**Q4（GazeDrop 依赖）：你故事里的关键一幕是同学用 GazeDrop 投文件。如果现场没有 GazeDrop、网络不通，或者评委根本不知道 GazeDrop，你的演示是不是就塌了？**
A：不会，因为 SpatialFiles 对 GazeDrop 是**松耦合的边界协作，不是功能依赖**。第一，B5 现场演的是 GazeDrop 收件箱——五个文件赛前已经真实放在头显的 `Download/GazeDrop` 目录里，点收件箱、开 PDF、翻页全部走 SpatialFiles 自己的 SAF 浏览和 PdfRenderer，不需要 GazeDrop 运行、不需要网络。第二，即使没有 GazeDrop，任何应用（系统文件管理器、相册、聊天工具）通过 Android 标准 `ACTION_SEND`/`ACTION_VIEW` 把文件「分享到空间文件柜」，冷启动和热启动都直达 W2，这是 Manifest 注册和 `LaunchActivity` 解析保证的，有 `SafSourceWiringTest` 等 8 项接线测试。第三，GazeDrop 是我们团队另一个独立开源项目，我在 S5 用一句话交代边界：SpatialFiles 不连它的后台、不读它的配对数据，只认目录约定和 Intent。现场若要演真实投递，需要赛前在会场网络彩排；不演也不影响主链路。

**Q5（隐私与网络的表面矛盾）：你反复强调 v1.0 不申请网络权限，那 GazeDrop 从电脑把文件投进头显是怎么做到的？这是不是说明你们偷偷留了网络通道？**
A：这是两个独立应用的分工，不矛盾。SpatialFiles v1.0 的源码 Manifest **不声明任何 `<uses-permission>`**，合并清单经核验没有 `INTERNET`（只有 AndroidX 自动生成的 `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`），它本身没有任何网络代码、账号、统计或崩溃 SDK。GazeDrop 是另一个独立应用（Kotlin 客户端 + Go 守护进程 + Mac 伴侣，自己实现局域网传输与配对），它把文件送达后头显侧的落盘位置是系统下载目录下的 `GazeDrop` 子文件夹；SpatialFiles 只是在用户已授权「下载」树后，经 SAF 读到这个约定子目录，并响应系统分享 Intent。换句话说，**传输是 GazeDrop 的能力，阅读和管理是 SpatialFiles 的能力**，两者只通过文件系统约定和标准 Intent 协作，没有构建依赖、没有共享网络通道。隐私政策 `docs/PRIVACY.md` 中英双版逐项写了这个边界；SMB 若在 v1.1 恢复，才会按 SPEC §4.2 重新声明 `INTERNET` 并更新隐私说明。

**Q6（现场可验证性）：我们能不能现在拿过设备随机点一个文件、或者插一个我们自己的 U 盘？你预置的演示数据会不会是专门做的「演员文件」？**
A：欢迎，而且这正是开源作品的底气。头显里的文件是赛前预置的**真实文件**——真实 PNG/JPG/PDF/TXT 和一个真的含 12 个中文条目的 ZIP，操作走真实 SAF 适配器和真实字节流复制，不是演示专用的假状态；JVM 截图里的确定性夹具只用于测试和物料渲染，生产启动时 `SpatialApplication` 用 `RealFileSourceFactory` 整体替换为真实 SAF 来源，两套来源经同一 `FileSource` 端口。评委如果要随机点：PDF 用系统 PdfRenderer 渲染、ZIP 用真实 `ZipTreeBuilder` 解析、图片走 ImageDecoder 采样；插入自己的 FAT32 U 盘，经系统选择器授权卷后来源栏会出现 U 盘源（exFAT 我们在真机矩阵回写）。唯一的现场限制是 3 分钟路演流程固定，提问环节我们可以在展位或问答后请评委上手；代码和测试也在公开仓库，克隆后一条命令复跑 222 个测试。

**Q7（现场翻车与完成度）：如果刚才某个操作设备没反应，是不是说明你们的完成度和 30 分钟稳定性不过关？你们的兜底是不是在掩盖问题？**
A：现场偶发和产品稳定性是两件事，我们都有诚实的分层。工程上，222 个测试覆盖状态机、传输队列、存储损坏恢复和 30 张截图；`SoakSimulationTest` 用固定种子跑了 45 模拟分钟、2524 个动作，期间 7 次会话轮换、每 250 拍从真实 JSON 存储重载断言一致，还逼出并修复了传输历史无限增长、复制 id 撞车、并发闸门缺失三个真实问题。但我们明确知道 JVM 替代不了真机渲染时序和热功耗，所以 `docs/SOAK_CHECKLIST.md` 给了机主执行的 30 分钟六轮协议和 meminfo/gfxinfo/thermalservice 采样，通过标准是 0 崩溃/0 ANR/0 卡死，报告决赛前归档——我们不拿模拟浸泡冒充真机报告。现场兜底是分级的：单通道失灵换通道、单功能卡住换同类文件或 Esc 重开 W2、崩溃重启后来源与设置原子恢复、投屏故障切真实帧和彩排录屏、设备不可用走零设备叙事版。兜底素材全部标注性质，不用预录冒充实时；真出了可复现问题，赛后按清单采日志修复，这比台上硬撑更符合完成度的定义。

**Q8（视觉是不是靠海报）：白色玻璃界面在 PICO 里会不会发飘、刺眼？你们的视觉分是不是主要靠精心合成的海报？真机里的实际观感和性能怎么保证？**
A：海报和幻灯片用的是真实 Compose 帧合成，但视觉语言本身是代码里的设计令牌，不是海报画出来的。`SpatialTokens.kt` 定义冷白高不透明玻璃基线 `0xF8FFFFFF`（不是低透明度炫技）、同心圆角 32/22/16dp、冷蓝反光边；描边只用白/浅蓝高光或语义色，**禁止黑色和深灰实色描边**；图标全部原创线性 VectorDrawable，不用 emoji；正文 `#1F2430` 置于白玻璃对比度超过 4.5:1，物料管线的每个徽章还过 WCAG 公式、不达标自动加深。舒适度上，应用全是 Shared Space 里的 Planar 平面窗，没有全沉浸高速运动镜头，没有眩晕源；hover 零触觉零音效，只有刻意捏合提交才有三档短触觉和一个可关的 CC0 提示音；「减弱动效」把加载动画改成静态图标。性能预算写在 SPEC：冷启动可交互 ≤3s、2000 文件滚动 ≥80fps、6000×4000 采样解码 ≤400ms、30 页 PDF 首页 ≤800ms、PSS 红线 900MB，这些靠真机 soak 采样验收。今天投屏里的白色界面就是真机渲染；`17` 号帧还展示了强光环境下的实白分支。

**Q9（砍功能与功能分）：你们把 SMB/NAS 砍到 v1.1，故事里也只有本地文件，功能分（25）会不会因此吃亏？为什么不在台上演示 NAS 连接？**
A：这是我们按预先写好的回退闸门做的主动范围决策，不是烂尾，也不影响 v1.0 切片的完整性。SPEC §4.2 规定：SMB 是最大技术风险点，若离线构建缓存里没有 smbj 及其传递依赖、又不能破坏离线验收，SMB 整体顺延 v1.1，同时 v1.0 移除 `INTERNET` 权限、移除生产导航入口、不做任何半成品宣传。2026-12-04 闸门触发并完整执行：合并 Manifest 核验无网络权限，来源栏只剩一条不可点的「NAS / SMB · 计划在 v1.1 支持」弱提示，海报和简介只讲已交付范围。但 SMB 的中文表单、全角句点拦截与一键替换、TCP 超时四情形中文建议、已保存服务器、`ServerStore` 和 Android Keystore AES-256-GCM 凭据加密、协程取消生命周期全部保留并有测试和截图，是 v1.1 的现成基础。结果是 v1.0 交付了一个自洽、飞行模式可用、评审现场无 NAS/U 盘也能完整复现的本地文件主链路——16 项范围里 15 项全交付，唯一顺延项有闸门、有代码、有时间表（2027-02-01 Vibe Lab/Devpost 窗口）。赛事稳定性门槛下，一个没有入口的半成品 SMB 比诚实切线危险得多。

**Q10（生态与可持续）：故事里出现 GazeDrop，证据页又提到 OpenStereo、NetSight，这是不是一个团队用一堆互相导流的 demo 凑生态？SpatialFiles 自己的持续维护靠什么？**
A：它们是同一团队在 PICO 生态里的**独立开源仓库**，各自有完整实现和许可证，SpatialFiles 与它们没有任何构建依赖，只通过两类标准边界协作：文件系统约定（`Download/GazeDrop` 落盘）和 Android Intent（`ACTION_VIEW` 转交视频给 OpenStereoPlayer、SMB 失败建议卡预留 NetSight 诊断 Intent，未安装就显示自查清单）。这种松耦合正是文件柜该有的边界——它负责管理与路由，不重复造视频解码器、不实现局域网传输、不做网络诊断。SpatialFiles 自身是 Apache-2.0、公开仓库、有 CI、222 测试和完整文档，`FileSource` 端口让社区加 WebDAV/FTP/SMB 源只需实现七个方法；SMB 基础代码已经在仓里。可持续性上，参赛阶段目标是把「空间文件工作台」做深，通过 Vibe Lab 与 PICO Store Early Access 触达学生和创作者；赛后 P0 路线（SMB 真实连接、WebDAV/FTP/SFTP、HTTP 传文件、NAS 自动发现、dataSync 前台服务）已在 SPEC §14 排期。我们不画账号/云同步/付费的饼——那会动摇离线隐私的核心承诺；开源本身就是这个品类最可信的分发与信任策略。

**备用快问快答（每个 15 秒）**

- **这是 AI 写的吗？** AI 是协作工具，`vibelab.yaml` 如实填写 Claude Code、haiku 与 opus 混合；所有代码有 222 个测试和物料门禁兜底，提交历史公开可查。
- **测试数为什么有 185 和 222 两个口径？** 185 是 12 月 4 日浸泡审计当次 `testDebugUnitTest` 的总数；之后补齐 30 个 Roborazzi 截图断言与新增用例，README 当前口径为 222，以赛前复跑结果为准。
- **团队几个人？** 团队名 Boulea7，独立开发 + AI 辅助 + 开源工具链；公开清单不填真实姓名，满足 ≤4 人组队规则。
- **为什么用 Apache-2.0？** 它有明确专利授权条款，对文件管理这类涉及存储/传输的基础工具比 MIT 更稳妥，也与仓库 LICENSE、SPEC 一致。
- **演示文件是演员文件吗？** 头显里是赛前预置的真实文件（真实 PNG/PDF/TXT/中文 ZIP），操作走真实 SAF；幻灯片帧是同一套生产 Compose 的 JVM 渲染，角标已标明。
- **现场能给我们装一个试试吗？** 可以，展位提供同一构建与预置数据；仓库公开，评委也可克隆自行构建。

---

## 6. 评分项 → 故事节拍 → 现场证据速查

| 评分项（权重） | 故事中的承载节拍 | 现场可指认的证据（仓库/套件内已存在） | 路演动作 |
| --- | --- | --- | --- |
| 创新（25） | B2 双窗主张、B4 双窗同屏与图像层变换、B5 GazeDrop 直达、B6 ZIP/传输架构 | `docs/SPEC.md` §1/§6/§7；`Main.kt` W1/W2 容器注册；`FileSource` 端口 + `SafFileSource`/`FixtureFileSource`；`ZipTreeBuilder`；GazeDrop Intent 接线；`spatialfiles-xr-tech.md` S3/S7 | 双窗实时同屏、图片缩放元信息固定、收件箱直达、ZIP 树 |
| 视觉（15） | B1/S1 封面、B4 玻璃舞台、B9 实白无障碍、S1/S4/S7/S8 物料 | `tokens/SpatialTokens.kt`；原创三抽屉柜图标与 R1001 三层资源（`make_icon.py --check`）；`assets/spatialfiles/01–07` 合成卡；30 张 real 帧；海报管线 WCAG/CJK 门禁与 `ASSET_CREDITS.md` | 大屏白玻璃质感、无黑边；切 `11/17` 帧 |
| 交互（15） | B3 三通道 hover/搜索、B4 缩放三通道等价、B7 确认卡焦点链、B8 语言切换、B9 无障碍 | `W1ShortcutResolver.kt` + 10 项测试；`PreviewWindow.kt` 键位；`OnBackInvokedCallback` 返回链；`spatialHoverEffect` 链式；≥60dp 热区；触觉三档配置；`MotionPrefsTest` | 手柄主流程 + 键盘 `Ctrl+F`/`+/-/0`/`Esc`；删除卡取消 |
| 功能（25） | B3 SAF/搜索/排序/面包屑、B5 PDF/GazeDrop、B6 ZIP/五态传输/USB、B7 CRUD/信息、B8 双语 | SPEC §4.1 十六项（v1.0 交付 15 项 + SMB 闸门顺延）；`FileCabinetControllerTest` 22 项、`TransferQueueTest` 11 项、`SafSourceWiringTest` 8 项、`ZipNameCodec` 测试、i18n 完整性 | 搜索过滤、PDF 翻页、ZIP 展开预览、复制进度、删除确认、English |
| 完成度（10） | B10 证据段、Q2/Q7/Q9 | 222 测试全绿；106 Python 测试；45 模拟分钟/2524 动作浸泡；30 截图断言；`vibelab_check` 门禁；Apache-2.0/PRIVACY/THIRD_PARTY；真机 soak 清单诚实待执行 | S8 数字 + 赛前绿条截图；主动说真机计划与 SMB 边界 |
| 路演（10） | 全程苏晓一天主线 + 本套件 | 本文件：逐秒脚本、cue 表、8 页大纲、真机步骤与 L0–L4 兜底、10 问；姊妹件 `spatialfiles-xr-tech.md`；`SOAK_CHECKLIST.md` | 按 cue 表彩排 ≥3 遍并计时 ≤2:55；A/B 分工与暗号 |

---

## 7. 上台前最终检查（一页纸）

- [ ] 本文件与 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/spatialfiles-xr-tech.md` 已读；A 能脱稿讲 B1/B2/B11 与五个不可砍证据点。
- [ ] 真机路径彩排 ≥3 遍且单遍 ≤2:55（留 5 秒余量）；四级压缩顺序与 L0–L4 兜底各演练一次（至少练 L0 切键盘、L2 切录屏/帧）。
- [ ] 演示数据按第 4.1 节表格就位并在真机逐一打开核对：`海报初稿.png`（2560×1440）、12 页中文 PDF、`演示素材.zip` 中文三层 12 条不乱码、`大文件-传输演示.zip` 进度可见、GazeDrop 五件套同名、`毕设资料/` 与 `答辩当天/` 文件夹、一次性 `README.md`。
- [ ] SAF「下载」授权持久化已验证（杀进程重进来源仍在）；U 盘（如带）已授权且插拔状态正常；GazeDrop 实时投递（如演）已在会场网络彩排。
- [ ] 蓝牙键盘（主+备）、手柄（双、电量）、头显（电量/温度/亮度/勿扰/通知清空）、充电线、采集卡/HDMI 就位。
- [ ] 投屏链路在会场实测；观众视角录制备份；`recordings/` 5 段兜底录屏与 `evidence/test-green.png` 已生成并三处备份（Mac/U 盘/云）。
- [ ] S1–S8 幻灯片 PPTX+PDF 离线可放；`assets/spatialfiles/` 19 张素材 + QR 在控场 Mac 与 U 盘双备份；换机器时先把图片复制到幻灯片同目录并改链接。
- [ ] 测试绿条截图/CI 页面备好；仓库 URL 与 QR 在 S8 可读；本地仓库 `/Users/ln/Developer/Personal/spatialfiles-xr` 可离线打开。
- [ ] A/B 对表：3:00 结束；2:30 B 举「收尾」；超时压缩顺序；暗号（「继续看下一步」=切回实时；摸左耳=保持兜底）；兜底切换责任人是 B。
- [ ] 红线复述：不把 JVM 帧说成真机截图；不声称真机 30 分钟 soak 已完成；不演示 SMB/NAS 与 `real-smb-*` 帧；不声称视频内置解码/云同步/AI；不引用任何第三方 IP 名称、不点名商业竞品。
- [ ] 提问环节：第 5 节 10 问各能 30 秒作答；被问倒时诚实记录「这个我们赛后用真机/数据验证」，不编数字；技术深挖翻 `spatialfiles-xr-tech.md` 第 4 节。
- [ ] 赛前跑一次 IP/泄漏门禁（kit 仓 `scripts/license-audit.sh`、`scripts/zero-leak-audit.sh` 或按 `docs/IP_RENAME_MAP.md` 词表人工扫描本文件与幻灯片文案），禁用词命中为零。

---

*本套件由路演工作流生成，故事人物为原创典型画像；事实底稿全部位于 `/Users/ln/Developer/Personal/spatialfiles-xr`（README、`docs/SPEC.md`、`docs/SOAK_CHECKLIST.md`、`docs/PRIVACY.md`、`store/`、`vibelab.yaml`、源码）与本 kit 仓 `docs/roadshow/spatialfiles-xr-tech.md`。若仓库在彩排后有新提交（测试数、帧、真机 soak 报告、功能状态变化），以仓库最新 README 与 `docs/SPEC.md` 的验证状态为准，同步修订本文件数字与口径。*
