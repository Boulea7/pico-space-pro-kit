# SpatialFiles 空间文件柜 · PICO Space Program 决赛路演套件（技术与生态线）

> 用途：PICO Space Program 2026 中国区决赛路演（2026-12-26，北京大钟寺 F3；3 分钟陈述 + 现场真机演示 + 评委问答）。
> 叙事角度（本文件专属）：**技术与生态驱动 —— PICO Space Pro 独有能力 × 开源生态**。
> 产品：**SpatialFiles / 空间文件柜**，包名 `io.github.boulea7.spatialfiles`，versionName `1.0.0`；
> Kotlin + PICO Spatial SDK **6.3.4** Spatial Compose 原生应用；Apache-2.0 开源；
> 仓库 <https://github.com/Boulea7/spatialfiles-xr>（本地权威副本 `/Users/ln/Developer/Personal/spatialfiles-xr`）。
>
> **事实基线：2026-12-05。** 本套件全部产品事实来自 spatialfiles-xr 的 `README.md`、`docs/SPEC.md`（v1.0 压缩稿，2026-12-04）、`docs/SOAK_CHECKLIST.md`、`vibelab.yaml` 与 `store/` 物料；任务指定的 `spatialfiles-xr/docs/ROADSHOW.md` 在源仓不存在（本文件即路演套件，另存于 kit 仓）。数字口径：**222 个 Gradle JVM/Robolectric 测试全部通过**（README 最新口径，提交 `62c56b4` 已同步）、Python 物料工具链 **106 个 unittest**、**30 张**真实 Compose 渲染帧、4 张 2560×1440 详情图、debug APK 约 33 MB（`app/build/outputs/apk/debug/app-debug.apk`，2026-12-04 15:56 构建）。
>
> **赛前必须刷新的两个事实开关**（文中以 `【赛前确认】` 标注）：
> 1. 真机 30 分钟 crash-free 浸泡报告（按 `docs/SOAK_CHECKLIST.md` 第 1 节协议，在 12-04–12-18 真机测期执行，报告写入 `docs/soak-spatialfiles-<date>.md`）——完成后口播可加真机 soak 数字；未完成则只讲 JVM 45 模拟分钟浸泡 + 现场连续演示，**不虚构真机数字**。
> 2. 赛前用最新 HEAD 重新 `assembleDebug` 并装机、完整彩排 ≥3 次、录一条 <3 分钟真机实录（兼作兜底视频与参赛视频物料）。
>
> **IP 合规红线**：本套件、幻灯片、口播、问答一律不得出现任务书列明的任何第三方 IP / 商业作品名（完整禁用词表以 kit 仓 `docs/IP_RENAME_MAP.md` 与 `scripts/license-audit.sh` 为准）；竞品分析只留在仓库 `docs/` 调研文档，不进入舞台面。生态联动只使用本团队自有开源项目的干净产品名：**GazeDrop**（局域网空间快传）、**OpenStereo**（开源 2D 转立体播放器）、**NetSight**（开源局域网诊断工具）。

---

## 0. 叙事策略：一条主线打满六个评分项

评委六维：创新 25 / 功能 25 / 视觉 15 / 交互 15 / 完成度 10 / 路演 10。本套件的叙事不是"功能罗列"，而是一条技术因果链：

**PICO Space Pro 给了我们什么独有能力 → 我们用原生 Spatial 技术把它做成什么 → 为什么开源生态让它可被验证、可被二次开发。**

| 评分项（分值） | 本线的核心论据 | 脚本节拍 | 幻灯片 |
| --- | --- | --- | --- |
| 创新（25） | 不做"手机文件管理器拉伸成 2D 面板"；W1+W2 双 Planar 窗在 Shared Space 同屏的空间文件工作台；图像变换只作用于图像层；GazeDrop 投件→收件箱→W2 直达的空间文件闭环；`FileSource` 端口 + 夹具/SAF 双实现的可审计架构 | C1–C2、C7–C10、C13–C14 | S2、S3、S7 |
| 功能设计（25） | SAF 持久授权 + CRUD 全链路、USB 卷、GazeDrop 三路径、图片/PDF/ZIP/文本类型路由、五态传输队列、同名策略、删除二次确认、中英双语、无障碍三件套；v1.0 无网络权限下本地主链路完整 | C4–C12 | S4、S5 |
| 界面视觉（15） | 白色液态玻璃令牌体系（冷白高不透明表面 `GlassWindow=0xF8FFFFFF`、同心圆角 32/22/16dp、冷蓝反光边、禁黑色实描边、无 emoji 图标）；R1001 三层 3D 图标；物料全部由真实 Compose 帧合成并过 WCAG 对比度/CJK 断行门禁 | C1–C2、C12 | S1、S3、S5 |
| 交互体验（15） | 注视 hover（零触觉零音效）+ 捏合提交 + 长按 350ms 菜单 + 双手缩放；手柄射线扳机；物理键盘全键位等价；≥60dp 热区；刻意触觉三档；返回优先级链；多窗口为大赛硬要求且由固定 id 幂等路由满足 | C8、C12、§3.4 | S3、S5 |
| 完成度（10） | 222 测试全绿（含 22 项控制器状态机、11 项传输队列、4 项 45 模拟分钟浸泡、30 张截图断言）；106 Python 测试；`vibelab_check` 门禁；APK arm64 / 16KB 对齐；30 张真实渲染帧 + 4 张详情图 + R1001 图标齐备；诚实的范围闸门（SMB 顺延 v1.1） | C13 | S6 |
| 路演（10） | 本文件：逐秒脚本、8 页大纲、真机 Runbook、四级兜底、10 问 10 答、素材索引；现场以真机投屏为主、幻灯片/预录视频/截图三级备份 | 全程 | 全部 |

**舞台配置（建议 2 人）**：

- **主讲（A）**：戴 PICO Space Pro，负责全部真机操作与口播；佩戴场馆麦（头显自身提示音不依赖外放）。
- **助理（B）**：守笔记本/控制台，负责投屏切换、幻灯片翻页（按 §1  cue 表）、计时（2:30 举牌/震动提示）、兜底素材待命、必要时递蓝牙键盘/备用手柄。
- **视觉主通道**：场馆大屏优先投屏头显实时画面（PICO 投屏或 USB-C 采集卡，赛前验证延迟与清晰度）；幻灯片作为备用与收尾载体。若现场无法投屏头显，立即切 **模式 B**（§3.5 L2）：按同一时间码用 `assets/spatialfiles/` 真实帧 + 赛前预录视频走完全程。

---

## 1. 三分钟逐秒脚本（0:00–3:00）

> 用法：C1–C14 连续覆盖 180 秒，时间码为硬锚点；`口播` 为逐字稿（可按个人语速微调，但信息点不得删）；`操作` 为主讲在头显内的精确动作；`画面` 为大屏应显示内容。每个 cue 预留 1–3 秒操作余量；助理在 **2:30** 给主讲超时提示。
>
> 彩排终态（开场前头显已停在该状态）：SpatialFiles 已启动；W1（1120×680dp）在左、停在「下载」源网格；W2（固定 id `spatialfiles_preview`，920×780dp）已打开在右、停在 `演示素材.zip` 的 ZIP 树（或 `海报初稿.png` 图片舞台）；投屏正常；蓝牙键盘已配对放在主讲手边；手柄电量充足。

| 时间码 | 时长 | 大屏画面 / 幻灯片 | 主讲同步操作（秒级） | 逐字口播 |
| --- | --- | --- | --- | --- |
| **C1 0:00–0:08** | 8s | 头显实时投屏：W1+W2 双窗同屏，白色玻璃界面 | 站定，不操作，让双窗画面自己停留 3 秒；目光扫过评委 | 「各位评委、老师好。请看大屏——这不是录屏，是我此刻戴着的 PICO Space Pro 里，正在运行的真实应用：空间文件柜 SpatialFiles。」 |
| **C2 0:08–0:20** | 12s | 双窗完整入镜；助理可轻微放大投屏 | 手柄射线（或注视）指向 W2 标题栏，轻拖把 W2 移到 W1 右侧，两窗不重叠；扣一次扳机确认焦点 | 「它同时开着两个独立的空间窗口：左边 W1 是文件柜主窗，右边 W2 是预览和传输窗。我们没有把手机文件管理器拉伸成一块平板，而是为空间计算，重做了一个原生文件工作台。」 |
| **C3 0:20–0:32** | 12s | 射线点 W1 品牌栏区域，画面停在品牌顶栏（蓝色三抽屉柜标 +「空间文件柜」+ EN/设置） | 射线悬停品牌栏（出现 `spatialHoverEffect` 高亮，**无震动无声**）；不点击 | 「技术上，它用 Kotlin 加 PICO Spatial SDK 6.3.4 的 Spatial Compose 原生构建，默认简体中文、一键切英文。接下来三分钟，我现场演两条主线：Space Pro 的独有空间能力，和它背后的开源生态。」 |
| **C4 0:32–0:44** | 12s | W1 来源导航栏特写：下载 / GazeDrop 收件箱 / U 盘·外接存储 + 状态点与计数；底部「NAS/SMB · 计划在 v1.1 支持」弱提示 | 射线依次扫过三个来源（每个停留约 1 秒，hover 高亮），最后停在「下载」 | 「文件管理是空间生产力的第一块拼图：头显里下载的资料、电脑投来的文件、U 盘里的素材，都要找得到、打得开、搬得动。SpatialFiles 接通三条真实链路——授权文件夹、U 盘、GazeDrop 投件，外加应用内预览和五态传输。」 |
| **C5 0:44–0:58** | 14s | W1「下载」网格：预置文件（海报初稿.png、空间文件柜-功能清单.pdf、演示素材.zip、会议纪要-1204.txt、产品演示.mp4 等） | ① 捏合/扳机点「下载」源（若开场已在下载则点刷新）；② 点搜索框，用手柄/键盘输入「海报」；③ 列表即时过滤出 `海报初稿.png`；④ 清空搜索 | 「第一条链路，真实的系统文件。这是经安卓存储访问框架 SAF 授权的下载文件夹：授权用持久 URI 保存，重启头显自动恢复；我们不申请『所有文件访问』，只能访问用户亲手授权的目录。我搜『海报』——中文文件名即时过滤。」 |
| **C6 0:58–1:06** | 8s | 网格↔列表切换；排序胶囊（名称/修改时间/大小） | 点列表视图图标；点「修改时间」排序；再点回「名称」 | 「网格、列表、排序、面包屑、分页加载，全部跑在真实目录上。下面看生态联动。」 |
| **C7 1:06–1:22** | 16s | W1 切到「GazeDrop 收件箱」：4+1 网格五个投件（截图.png / 文档.pdf / 照片-001.jpg / 笔记.txt / 资料.zip） | 点「GazeDrop 收件箱」源；射线依次扫过五个类型磁贴（图片/PDF/图片/文本/ZIP） | 「这是 GazeDrop 收件箱。GazeDrop 是我们团队的另一个开源项目，负责电脑到头显的局域网快传；SpatialFiles 不连它的后台、不读它的数据，只认系统约定的 Download/GazeDrop 目录，和安卓标准分享 Intent——任何应用把文件『分享到空间文件柜』，冷启动、热启动都直达预览。」 |
| **C8 1:22–1:38** | 16s | W2 图片舞台：`海报初稿.png`（或 GazeDrop-照片）居中，元信息「4.0 MB · PNG · 2560×1440」固定；底部工具条 | 点 `海报初稿.png` → W2 打开；双手捏合把图放大到约 2×（手势不稳则用手柄摇杆上推或按键盘 `+`）；点工具栏复位（或按 `0`）；点旋转 90° 后复位 | 「点一张图片，W2 独立预览窗打开，W1 原样留在旁边。图片支持双手捏合缩放、单手拖拽、双击复位，0.5 到 4 倍；注意，变换只作用在图像层，文件名和『大小·格式·分辨率』始终固定。手柄摇杆和键盘加减零，是完全等价的兜底通道。」 |
| **C9 1:38–1:52** | 14s | W2 换为 PDF：`空间文件柜-功能清单.pdf`，页码「第 1 / 12 页」 | 回 W1 点 `空间文件柜-功能清单.pdf`；W2 换 PDF；点翻页按钮（或按 `→`/PageDown）到第 2 页；展示页码变化 | 「PDF 用系统 PdfRenderer 逐页渲染，翻页、缩放、页码都在预览窗内完成，不用跳出应用。每一页位图离开页面就回收，三十页连翻十遍也没有泄漏。再看 ZIP。」 |
| **C10 1:52–2:10** | 18s | W2 ZIP 树：`演示素材.zip` · 12 个条目、三层目录（中文文件名-测试/名单.csv；演示素材/图片/架构图.png、流程图.png；文档/会议纪要.txt、开题报告.pdf；视频/演示片段.mp4、说明.txt） | W1 点 `演示素材.zip`；W2 树展开（赛前预设全展开）；点「图片」目录折叠再展开；点 `架构图.png` 行内「预览」→ 切到图片预览；按 Esc/返回回到 ZIP 树 | 「ZIP 是我们自研的纯 Kotlin 目录树构建器：三层十二个条目真实展开，中文文件名走 UTF-8 加 GBK 回退，五百条目也不乱码；目录整行可展开，单条可以先预览再提取；`..` 路径穿越直接拒绝，加密压缩包明确提示暂不支持。」 |
| **C11 2:10–2:26** | 16s | W2 下半「传输任务」卡：进度条从进行到完成（蓝色进行态 → 绿色完成对勾）；W1 菜单/目标选择闪过 | W1 长按 `大文件-传输演示.zip`（或 `演示素材.zip`）约 350ms 出上下文菜单（带进度环）→ 点「复制到…」→ 选目标源/目录（下载根或预置目标文件夹）→ 确认；视线移到 W2 传输列表，指进度与五态 | 「文件操作是完整闭环：新建文件夹、重命名、删除都有二次确认，删除会明示永久删除、不进回收站。复制移动走五态传输队列——排队、进行、完成、失败、取消，真实字节流、有进度、可取消，应用切到后台任务也不中断。」 |
| **C12 2:26–2:34** | 8s | W1 整窗即时变英文：品牌行「SpatialFiles」、来源 `Downloads / GazeDrop Inbox / USB Drive`、按钮 `+ New Folder` | 点 W1 顶栏「EN」按钮（一次捏合/扳机）；停留 2 秒让英文界面入镜；助理准备切幻灯片 | 「默认中文、一键英文，两百多个文案键有反射完整性测试；60dp 热区、三档字号、降低透明度、减弱动效，都做在设计令牌层。而且 v1.0 不声明任何网络权限——飞行模式下，刚才整条链路照常运行。」 |
| **C13 2:34–2:48** | 14s | 助理切大屏到 **S6 工程质量页**（或 S7 开源页）；主讲转向评委、可扶一下头显 | 主讲停止操作，面向评委口播；助理翻页到 S7（生态） | 「工程上，222 个 JVM 测试全部通过，包含 45 模拟分钟的固定种子浸泡；30 张界面帧是 Roborazzi 渲染的真实 Compose 界面树，不是手绘 mock。代码以 Apache-2.0 开源，核心层是零 Android 依赖的纯 Kotlin，文件能力走 FileSource 端口——测试用确定性夹具，生产注入真实 SAF，共用同一个状态机。」 |
| **C14 2:48–3:00** | 12s | 大屏切 **S8 收尾页**：方图标 +「github.com/Boulea7/spatialfiles-xr」+ 一句话 | 主讲微笑收尾；助理停在 S8；计时到 3:00 | 「它还和我们开源的 GazeDrop、OpenStereo、NetSight，用标准 Intent 和目录约定松耦合协作，组成 PICO Space Pro 上的开源空间应用生态。SpatialFiles——让每一个文件，在空间里各就各位。谢谢各位评委！」 |

### 时间控制与压缩规则

- **硬保留（删任何其他内容也不能删）**：C1–C2 双窗同屏、C5 SAF 真实浏览、C7 GazeDrop 生态、C8 图片空间变换、C10 ZIP 树、C11 传输队列、C13–C14 开源收尾。这七段直接对应创新/功能/交互/完成度/路演分。
- **超时压缩顺序**：C6 列表排序压成一个动作带过（省 4s）→ C9 PDF 只翻一页、口播删「三十页连翻」句（省 4s）→ C10 不做行内预览、只展开树（省 4s）→ C12 只切语言、无障碍与离线改为口播（省 4s）。
- **提前完成（富余 >15s）**：加演 C12 完整版——进设置开「降低透明度」展示实白玻璃 + 特大字号（素材 `assets/spatialfiles/17-real-cabinet-opaque-large-zh-2240x1360.png`）；或现场开飞行模式再点一次文件证明离线；或展示删除二次确认对话框（`18-real-delete-confirm-zh-2240x1360.png` 对应真机同款）。
- **助理计时**：2:00 举「ZIP」提示卡（确保进入 C10）；2:30 举「收尾」卡；3:00 无论是否讲完都进入致谢，未讲完的生态细节留给问答。

### 纯口播提词版（约 760 字，正常语速约 2 分 50 秒，留操作间隙）

> 各位评委、老师好。请看大屏——这不是录屏，是我此刻戴着的 PICO Space Pro 里，正在运行的真实应用：空间文件柜 SpatialFiles。
>
> 它同时开着两个独立的空间窗口：左边 W1 是文件柜主窗，右边 W2 是预览和传输窗。我们没有把手机文件管理器拉伸成一块平板，而是为空间计算，重做了一个原生文件工作台。技术上，它用 Kotlin 加 PICO Spatial SDK 6.3.4 的 Spatial Compose 原生构建，默认简体中文、一键切英文。接下来三分钟，我现场演两条主线：Space Pro 的独有空间能力，和它背后的开源生态。
>
> 文件管理是空间生产力的第一块拼图：头显里下载的资料、电脑投来的文件、U 盘里的素材，都要找得到、打得开、搬得动。SpatialFiles 接通三条真实链路——授权文件夹、U 盘、GazeDrop 投件，外加应用内预览和五态传输。
>
> 第一条链路，真实的系统文件。这是经安卓存储访问框架 SAF 授权的下载文件夹：授权用持久 URI 保存，重启头显自动恢复；我们不申请「所有文件访问」，只能访问用户亲手授权的目录。我搜「海报」——中文文件名即时过滤。网格、列表、排序、面包屑、分页加载，全部跑在真实目录上。
>
> 这是 GazeDrop 收件箱。GazeDrop 是我们团队的另一个开源项目，负责电脑到头显的局域网快传；SpatialFiles 不连它的后台、不读它的数据，只认系统约定的 Download/GazeDrop 目录，和安卓标准分享 Intent——任何应用把文件「分享到空间文件柜」，冷启动、热启动都直达预览。
>
> 点一张图片，W2 独立预览窗打开，W1 原样留在旁边。图片支持双手捏合缩放、单手拖拽、双击复位，0.5 到 4 倍；注意，变换只作用在图像层，文件名和「大小·格式·分辨率」始终固定。手柄摇杆和键盘加减零，是完全等价的兜底通道。PDF 用系统 PdfRenderer 逐页渲染，翻页、缩放、页码都在预览窗内完成，不用跳出应用。
>
> ZIP 是我们自研的纯 Kotlin 目录树构建器：三层十二个条目真实展开，中文文件名走 UTF-8 加 GBK 回退，五百条目也不乱码；目录整行可展开，单条可以先预览再提取；路径穿越直接拒绝，加密压缩包明确提示暂不支持。
>
> 文件操作是完整闭环：新建文件夹、重命名、删除都有二次确认，删除会明示永久删除、不进回收站。复制移动走五态传输队列——排队、进行、完成、失败、取消，真实字节流、有进度、可取消，应用切到后台任务也不中断。
>
> 默认中文、一键英文，两百多个文案键有反射完整性测试；60dp 热区、三档字号、降低透明度、减弱动效，都做在设计令牌层。而且 v1.0 不声明任何网络权限——飞行模式下，刚才整条链路照常运行。
>
> 工程上，222 个 JVM 测试全部通过，包含 45 模拟分钟的固定种子浸泡；30 张界面帧是 Roborazzi 渲染的真实 Compose 界面树，不是手绘 mock。代码以 Apache-2.0 开源，核心层是零 Android 依赖的纯 Kotlin，文件能力走 FileSource 端口——测试用确定性夹具，生产注入真实 SAF，共用同一个状态机。
>
> 它还和我们开源的 GazeDrop、OpenStereo、NetSight，用标准 Intent 和目录约定松耦合协作，组成 PICO Space Pro 上的开源空间应用生态。SpatialFiles——让每一个文件，在空间里各就各位。谢谢各位评委！

---

## 2. 幻灯片大纲（8 页，16:9；建议深蓝 `#2E5BFF`  accent + 冷白 `#F7F9FF` 底，与产品令牌一致）

> 图片路径给两套：**源仓权威路径**（`/Users/ln/Developer/Personal/spatialfiles-xr/...`，物料生成管线的源头）与**本套件副本**（已复制到 kit 仓 `docs/roadshow/assets/spatialfiles/`，做幻灯片时直接拖用；下文「 deck 路径」相对本文件所在目录 `docs/roadshow/`）。所有 `detail-*.jpg` 与 `real-*.png` 角标均为「真实界面 · JVM 渲染」——**幻灯片中不得把它们标注为真机截图**；真机画面只来自现场投屏与赛前录屏。

### S1 · 封面：空间文件柜 SpatialFiles —— PICO Space Pro 原生空间文件工作台

- 主标题：**空间文件柜 SpatialFiles**；副标题：**技术与生态驱动：PICO Space Pro 独有能力 × 开源生态**
- 一行事实条：Kotlin · PICO Spatial SDK 6.3.4 Spatial Compose · Apache-2.0 开源 · `github.com/Boulea7/spatialfiles-xr`
- 团队署名：Boulea7（公开清单不写真实姓名）；赛事前缀 `【PICO Space Program 参赛作品】`
- 配图（主视觉，右侧玻璃框放 W1 真实主窗）：
  - 源仓：`/Users/ln/Developer/Personal/spatialfiles-xr/store/poster-2560x1440.jpg`（2560×1440，官方宽海报，含品牌、六枚价值 chips、仓库页脚）
  - deck 路径：`assets/spatialfiles/01-poster-2560x1440.jpg`
  - 备选方形图标（封面角标/二维码旁）：源仓 `/Users/ln/Developer/Personal/spatialfiles-xr/store/icon-1024.jpg`；deck `assets/spatialfiles/03-icon-1024.jpg`
- 演讲衔接：C1 开场时此页可不投（大屏走头显实时画面）；模式 B 下此页即开场。

### S2 · 问题与主张：头显里的文件，不该是一块被拉长的手机面板

- 痛点三条：① 现有头显文件应用多为「VR 空间里的 2D 面板」，没有空间窗口拓扑；② 真实文件链路断（授权不持久、不能改名删除、U 盘/GazeDrop 投件无闭环）；③ 中文体验与失败诊断缺失、权限过度索取。
- 主张：**SpatialFiles = 原生双窗空间架构 + 真实本地文件链路 + 可二次开发的开源底座**。
- 一句话对标（不点名任何商业产品）：「我们不做 2D 面板移植，做 Shared Space 里的文件工作台。」
- 配图（左右对比叙事：左「单面板示意」用文字卡，右「W1+W2 双窗」用真实帧）：
  - 源仓：`/Users/ln/Developer/Personal/spatialfiles-xr/store/screens/real-cabinet-zh.png`（W1 主窗 2240×1360）
  - deck：`assets/spatialfiles/08-real-cabinet-zh-2240x1360.png`
  - 双窗合成卡：源仓 `/Users/ln/Developer/Personal/spatialfiles-xr/store/detail-1.jpg`；deck `assets/spatialfiles/04-detail-dualwindow-transfers-2560x1440.jpg`
- 演讲衔接：C2–C3 口播；问答 Q1/Q10 可回到此页。

### S3 · PICO Space Pro 独有能力，被逐项用满

- **原生空间栈**：Kotlin + Spatial Compose 6.3.4（`com.pico.spatial:bom:6.3.4`），非 Web 套壳、非 Unity 桥接；`pico.spatial.use_experimental_api=1` 合规声明。
- **双 Planar 窗同屏**：W1 `MainPlanarWindow` 1120×680dp（Manifest meta，进程导航根）+ W2 固定 id `spatialfiles_preview` 920×780dp（Planar + Dynamic，幂等路由，开关 30 次窗口/Compose 树/FD 不增长）——直接满足大赛「多窗口是基本要求」。
- **空间输入三通道等价**：系统 InteractionKit 注视→hover 高亮（应用链式 `spatialHoverEffect()`，hover 零触觉零音效）；裸手捏合提交、长按 350ms 进度环菜单、双手间距缩放；手柄射线+扳机；物理键盘全键位。
- **平台反馈与图标规范**：`LocalHandControllerHaptic` 三档刻意触觉（提交 18ms/180Hz、选择 14ms/220Hz、破坏性 28ms/120Hz）+ 单一 CC0 Kenney 确认音；R1001 `PXRC-Package-R1001` 三层 3D 图标 + SDF 掩码；PICO OS 6（Android 16）、minSdk 32/target 35、arm64-v8a、ELF 16KB 页对齐。
- 配图（三宫格：W1 / W2 图片舞台 / 图标）：
  - W1：`assets/spatialfiles/08-real-cabinet-zh-2240x1360.png`（源仓 `store/screens/real-cabinet-zh.png`）
  - W2 图片：`assets/spatialfiles/11-real-preview-image-zh-1840x1560.png`（源仓 `store/screens/real-preview-image-zh.png`）
  - 图标：`assets/spatialfiles/03-icon-1024.jpg`（源仓 `store/icon-1024.jpg`）；R1001 三层源文件在源仓 `/Users/ln/Developer/Personal/spatialfiles-xr/app/src/main/res/drawable-nodpi/icon_3d_layer_{0,1,2}.png` 与 `icon_3d_sdf_{0,1,2}.png`（幻灯片可拼三层爆炸图）
- 演讲衔接：C2–C3、C8；对应创新 25 + 交互 15。

### S4 · 真实文件主链路：SAF / U 盘 / GazeDrop，三条路都通

- **SAF 授权闭环**：`OpenDocumentTree` → 立即 `takePersistableUriPermission(READ|WRITE)`；`SourceStore` 以 `sources.json` 原子写 + `.bak` + 损坏隔离持久化，启动 IO 协程恢复；授权失效有「重新授权」状态机，不崩溃、不连累其他源。
- **U 盘/外接存储**：经 ExternalStorageProvider 卷授权（App 不直接开 USB 设备），`UsbManager` 插拔监听，拔出 2s 内状态变「已拔出」并禁用源。
- **GazeDrop 闭环**：派生 `Download/GazeDrop` 约定目录；Manifest 注册 `ACTION_VIEW`/`ACTION_SEND`（图片/PDF/ZIP/文本 `*/*`），`singleTask` 冷热启动解析 content URI 直达 W2；`FileProvider` authority `io.github.boulea7.spatialfiles.fileprovider` 只暴露 `cache/shared/` 与 `files/spatialfiles/transfers/`。
- **隐私边界**：v1.0 合并清单**无 INTERNET**（已核验）、不声明 `MANAGE_EXTERNAL_STORAGE`、无账号/云/统计/崩溃上报/广告，`allowBackup=false`；中英双语 `docs/PRIVACY.md`。
- 配图：
  - GazeDrop 收件箱（主图）：源仓 `/Users/ln/Developer/Personal/spatialfiles-xr/store/detail-4.jpg`；deck `assets/spatialfiles/07-detail-gazedrop-inbox-2560x1440.jpg`
  - 首启授权引导：源仓 `/Users/ln/Developer/Personal/spatialfiles-xr/store/screens/real-first-run-zh.png`（2240×1520）；deck `assets/spatialfiles/10-real-first-run-zh-2240x1520.png`
- 演讲衔接：C4–C7、C12；对应功能 25 + 隐私问答 Q5。

### S5 · 空间预览与无障碍：每一类文件都有真实解析器

- **图片**：`ImageDecoder` 采样（长边 ≤4096 + 视图降采样）+ Lru 缓存；双手捏合 0.5–4×（双手中点锚、边界阻尼）、单手平移、双击复位、旋转；变换仅限图像层；键盘 `+/-/0/←/→`。
- **PDF**：系统 `PdfRenderer` 按 W2 宽度 2× 逐页渲染，翻页/缩放/页码，页位图 `DisposableEffect` 回收，损坏文件有中文错误态 +「用其他应用打开」。
- **ZIP**：自研纯 Kotlin `ZipTreeBuilder` 层级树 + `ZipNameCodec`（UTF-8 标志 / 无标志 GBK 回退）、`..` 穿越拒绝、加密包提示、单条预览/提取、全部解压到 SAF 目标。
- **传输**：`TransferQueue` 五态（排队/进行/完成/失败/取消）+ IO 协程真实字节流 + 并发 ≤2 + 协作取消/重试；W2 与应用级 Scope 承担，切窗/摘头显不中断。
- **视觉与无障碍**：令牌化颜色/圆角/间距/字号；降低透明度经 `LocalOpaqueSurfaces` 贯穿所有玻璃面；三档字号（1.0/1.15/1.3）；减弱动效（加载指示变静态图标）；可点 ≥60dp、相邻 ≥16dp、破坏性操作二次确认且默认焦点在「取消」；200+ 中英键反射完整性测试。
- 配图（四宫格）：
  - PDF：`assets/spatialfiles/05-detail-pdf-2560x1440.jpg`（源仓 `store/detail-2.jpg`）
  - ZIP 树：`assets/spatialfiles/06-detail-zip-tree-2560x1440.jpg`（源仓 `store/detail-3.jpg`）
  - 图片舞台：`assets/spatialfiles/11-real-preview-image-zh-1840x1560.png`
  - 显示无障碍设置：`assets/spatialfiles/16-real-settings-display-zh-2240x1360.png`（源仓 `store/screens/real-settings-display-zh.png`）
- 演讲衔接：C8–C11、C12；对应视觉 15 + 交互 15 + 功能 25。

### S6 · 完成度：可构建、可测试、可复现的工程证据

- **222 个 Gradle JVM/Robolectric 测试全绿**：`FileCabinetControllerTest` 22 项状态机、`TransferQueueTest` 11 项 + 百条历史淘汰、`SoakSimulationTest` 4 项（固定种子 45 模拟分钟 / 持久化往返 / 复制 id 唯一与作用域释放 / 并发 ≤2）、`SafSourceWiringTest` 8 项、`StoreScreenScreenshotTest` 30 项（断言 PNG 存在、>30KB、IHDR 精确尺寸）、i18n 完整性等。
- **106 个 Python unittest**：海报 WCAG 对比度、CJK 断行、构图/品牌回归、图标管线、`vibelab_check` 清单门禁。
- **物料管线即代码**：Roborazzi 1.49 + Robolectric NATIVE 图形渲染生产 Compose → 30 张 `real-*.png`；`tools/make_poster.py` 合成 4 张详情 + 海报 + 方海报；`tools/make_icon.py` 产出 R1001 三层图标并校验红线。
- **交付规格**：`assembleDebug` 通过、arm64-v8a、16KB ELF 对齐、`spatial-lint --strict` 0 error；`vibelab.yaml` 与官方 CLI 清单一致；`docs/SOAK_CHECKLIST.md` 含 30 分钟真机协议、风险→代码审计表与模拟结果。
- **诚实边界**：SMB/NAS 按 SPEC §4.2 回退闸门顺延 v1.1（离线缓存无 smbj），v1.0 界面无 SMB 入口、不声明网络权限；SMB 表单/校验/中文诊断/Keystore 凭据代码与测试保留为 v1.1 基础——不留半成品入口。
- 配图：
  - 五态传输焦点：源仓 `/Users/ln/Developer/Personal/spatialfiles-xr/store/screens/real-transfers-zh.png`；deck `assets/spatialfiles/15-real-transfers-zh-1840x1560.png`
  - 双窗+传输详情卡：`assets/spatialfiles/04-detail-dualwindow-transfers-2560x1440.jpg`
  - （可选）终端测试输出截图：赛前从 `./gradlew testDebugUnitTest` 控制台截一张绿条图，存 `assets/spatialfiles/20-test-green.png`（**赛前生成**）
- 演讲衔接：C13；对应完成度 10；问答 Q4/Q8。

### S7 · 开源生态：一个文件柜，连起一整个 Space Pro 应用矩阵

- **本仓**：产品代码与原创素材 **Apache-2.0**（`LICENSE` 全文）；公开 GitHub；依赖与素材许可台账 `THIRD_PARTY_NOTICES.md` / `ASSET_CREDITS.md`（CC0 音频、SIL-OFL 字体、原创 VectorDrawable 逐件登记）；不引入 GPL/AGPL。
- **可二次开发的架构**：`core/` 纯 Kotlin 零 Android（路径/校验、ZIP 树、传输状态机、类型路由、CoreI18n）；`browse/FileSource` 端口（list/stat/createDir/rename/delete/copyTo/openRead）；`FixtureFileSource`（确定性夹具宇宙）与 `SafFileSource`（DocumentFile）同端口同状态机——新增 WebDAV/FTP/SMB 源只需实现端口 + 接线。
- **生态矩阵（本团队开源、独立仓库、零构建依赖，只走标准边界）**：
  - **GazeDrop**（`/Users/ln/Developer/Personal/gazedrop-xr`，包 `dev.gazedrop.xr`）：注视确认的局域网快传；落盘 `Download/GazeDrop` + `ACTION_SEND` 与 SpatialFiles 联动（真机已有 SHA 一致传输记录）。
  - **OpenStereo**（`/Users/ln/Developer/Personal/openstereo-xr`）：开源 2D→立体播放器；SpatialFiles 对 mp4/mkv 等视频经 FileProvider 生成 `content://` + 临时读授权发 `ACTION_VIEW` 转交（优先解析 OpenStereoPlayer，无匹配走系统选择器），自身不实现解码。
  - **NetSight**（`/Users/ln/Developer/Personal/netsight-mr`，`dev.netsight.mr`）：开源局域网诊断；v1.1 SMB 失败建议卡预留「用 NetSight 诊断」约定 Intent 与未安装自查清单。
  - 同矩阵还有 WordSpace 等原生 Spatial Compose 应用，共享令牌/触觉/截图管线经验。
- **对评委的话**：官方规则明确「开源、可被其他开发者二次开发有额外加分」；克隆仓库即可构建、跑 222 测试、重渲染 30 帧、重生成全部物料。
- 配图（建议助理赛前用 Keynote/PPT 自绘一张**生态关系图**，底图素材如下；若来不及，用三张产品帧拼贴 + 箭头）：
  - 中心：`assets/spatialfiles/03-icon-1024.jpg`（SpatialFiles 图标）
  - 联动帧：GazeDrop 收件箱 `assets/spatialfiles/07-detail-gazedrop-inbox-2560x1440.jpg`；外部转交语义可用 W2 传输卡 `assets/spatialfiles/04-detail-dualwindow-transfers-2560x1440.jpg`
  - 生态各仓 README/海报在各自仓库 `store/`（如 `/Users/ln/Developer/Personal/openstereo-xr/store/`、`/Users/ln/Developer/Personal/gazedrop-xr/` 物料目录），**只取干净产品画面，不带任何旧品牌词**
- 演讲衔接：C13–C14；对应创新 25 的生态分与开源加分；问答 Q3/Q10。

### S8 · 路线图与收尾：做空间生产力的开源文件底座

- **v1.0（本次参赛，2026-12-19 提交）**：本地 SAF + USB + GazeDrop + 双窗预览/传输 + 中英双语 + 无障碍，完整无网络主链路。
- **v1.1 / 赛后 P0（2027-02-01 Vibe Lab / Devpost 窗口）**：SMB2/3 真实连接（表单/诊断/Keystore 凭据代码已保留并测试）、WebDAV/FTP/SFTP、浏览器 HTTP 传文件、NAS 自动发现与诊断向导、dataSync 前台服务与通知、USB exFAT/NTFS 真机矩阵补全。
- **愿景**：让 PICO Space Pro 成为能真正干活的空间工作站——文件柜是底座，开源生态是网络。
- 收尾信息：**SpatialFiles · 空间文件柜**；`github.com/Boulea7/spatialfiles-xr`（幻灯片放仓库二维码：已生成 `assets/spatialfiles/21-repo-qr.png`，370×370，内容为仓库 URL；如需更大尺寸用 `qrencode -o 21-repo-qr.png -s 12 -m 2 <url>` 重生成）；`【PICO Space Program 参赛作品】`；致谢评委。
- 配图：
  - 方海报（含图标 + 价值文案 + 仓库）：源仓 `/Users/ln/Developer/Personal/spatialfiles-xr/store/square-poster-1024.jpg`；deck `assets/spatialfiles/02-square-poster-1024.jpg`
  - 图标：`assets/spatialfiles/03-icon-1024.jpg`
- 演讲衔接：C14 收尾；问答环节可停在此页。

---

## 3. 真机演示步骤与失败兜底

### 3.1 赛前准备清单

**T-2 天（12-24 入围公布前后）**

1. 从最新 HEAD 干净构建并装机：
   ```sh
   cd /Users/ln/Developer/Personal/spatialfiles-xr
   JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 \
   ANDROID_HOME=$HOME/Library/Android/sdk ./gradlew --offline assembleDebug testDebugUnitTest
   ```
   确认 222 测试全绿、APK 生成（`app/build/outputs/apk/debug/app-debug.apk`）；用 `adb install -r` 装到**主力演示机**与**备用机**各一台（若有第二台 Space Pro）。
2. 按 `docs/SOAK_CHECKLIST.md` 执行 30 分钟真机浸泡并写报告；补录一条完整 3 分钟真机实录（头显视角 + 关键交互），导出 MP4 存笔记本、U 盘、手机三处。
3. 按 §3.2 预置演示数据；在两台机器上各完整彩排 §3.3 至少 3 次并计时（目标 2:50 内），回看录像检查投屏可读性。
4. 制作 8 页幻灯片（本文件 §2），导出 PDF + PPTX 双份存笔记本；把 `docs/roadshow/assets/spatialfiles/` 整个目录拷到笔记本与 U 盘；预生成仓库二维码。
5. 验证场馆链路：投屏方式（PICO 无线投屏 / USB-C 采集卡 / HDMI 转接）、分辨率、延迟、音频；若用无线投屏，提前连场馆 Wi-Fi 并测 AP 隔离；**优先有线采集**。

**T-30 分钟（到场后）**

- [ ] 头显电量 ≥80%（或接电）；手柄电量满、配对正常；蓝牙键盘已配对并测试 `Tab/Enter/Esc/+/-/0/方向键`。
- [ ] 头显语言「简体中文」；设置：触觉开、提示音开、媒体音量 60%；「减弱动效」关（要展示过渡）；「降低透明度」关（标准玻璃）；字号标准。
- [ ] 启动 SpatialFiles，确认 W1 来源栏三源状态点为绿、计数正常；W2 能按固定 id 打开；按 §3.2 核对演示文件名。
- [ ] 大屏投屏出双窗画面；幻灯片在笔记本上能翻页；助理的兜底文件夹（`assets/spatialfiles/` 内 19 张素材：海报/方图/图标 + 4 张详情卡 + 12 张真实 Compose 帧，另有仓库二维码；外加预录视频与幻灯片 PDF）离线可开。
- [ ] 清空头显通知（避免演示中弹通知）；关闭无关后台；开启「勿扰」。
- [ ] 舞台清空 2m 操作区（若以裸手为主）；但**主输入默认手柄 + 键盘**，降低对光照/手位的依赖。
- [ ] 助理手机计时 + 录制备份（观众视角录像）；与主讲对一遍 cue 表和手势暗号（如主讲摸耳朵 = 需要切兜底）。

### 3.2 演示数据预置（与商店帧同名，保证真机画面与兜底帧视觉连续）

在头显存储中准备以下文件（可经 GazeDrop/Mac 推送或 adb push；文件名严格一致）：

| 头显位置（SAF 授权「下载」树内） | 文件名 | 规格/用途 |
| --- | --- | --- |
| `Download/` | `海报初稿.png` | 2560×1440 PNG（可用 `sips -s format png store/poster-2560x1440.jpg --out /tmp/海报初稿.png` 转换，或任意品牌渐变图）；C5 搜索、C8 图片缩放主角 |
| `Download/` | `空间文件柜-功能清单.pdf` | 12 页中文 PDF（蓝标题栏+段落+表格+页码；可用仓库测试夹具同款或赛前用任意 12 页中文 PDF 改名）；C9 PDF 翻页 |
| `Download/` | `演示素材.zip` | 约 23 MB，内含 12 个条目、三层中文目录（结构对齐 detail-3：`中文文件名-测试/名单.csv`；`演示素材/图片/架构图.png`、`流程图.png`；`演示素材/文档/会议纪要.txt`、`开题报告.pdf`；`演示素材/视频/演示片段.mp4`、`说明.txt`）；C10 ZIP 树 |
| `Download/` | `会议纪要-1204.txt`、`README.md` | 文本类型磁贴与菜单演示 |
| `Download/` | `大文件-传输演示.zip` | 40–80 MB 随机/打包文件，保证 C11 复制进度条可见 5–8 秒 |
| `Download/GazeDrop/` | `GazeDrop-截图.png`（2.3MB）、`GazeDrop-文档.pdf`（1.1MB）、`GazeDrop-照片-001.jpg`（5.3MB）、`GazeDrop-笔记.txt`（3.9KB）、`GazeDrop-资料.zip`（22.9MB） | C7 收件箱五卡，与 `detail-4.jpg` 完全同名同类型 |
| U 盘（可选） | 任意 2–3 个中文命名文件 + 一张图片 | C4 扫过「U 盘/外接存储」绿点；若现场带 U 盘，赛前插入确认源出现 |

Mac 上一键造 ZIP 演示包（在临时空目录中执行，避免把无关文件打入）：

```sh
mkdir -p /tmp/sf-demo/演示素材/{图片,文档,视频} /tmp/sf-demo/中文文件名-测试
# 放入占位文件后：
cd /tmp/sf-demo && zip -r -X 演示素材.zip 演示素材 中文文件名-测试
# 推送到头显（设备已授权调试时）：
adb push 演示素材.zip /sdcard/Download/演示素材.zip
adb push GazeDrop-* /sdcard/Download/GazeDrop/
```

> 注意：macOS `zip` 对中文文件名的 UTF-8 标志处理若在头显显示异常，正是 `ZipNameCodec` GBK 回退的用武之地；赛前必须在真机上打开一次确认不乱码，若乱码则用 Python `zipfile`（显式 `flag_bits |= 0x800`）或在 Mac 上用 `ditto -c -k --sequesterRsrc` 重新打包。

### 3.3 正式演示分步 Runbook（与 §1 cue 一一对应）

| # | 操作（主通道：手柄射线+扳机；备选：注视捏合 / 键盘） | 预期画面 | 依据 |
| --- | --- | --- | --- |
| 1 | 应用库启动「空间文件柜」 | W1 出现，首帧即源导航；若授权已持久化，直接显示「下载」已授权与真实计数，无权限弹窗 | `LaunchActivity`、`SpatialApplication` 启动恢复 `SourceStore` |
| 2 | 确认 W2 已在右侧（开场彩排终态）；若未开，点任意文件即按固定 id 创建 | 双窗同屏 | `Main.kt` W2 `WindowContainer(id=spatialfiles_preview)` |
| 3 | 射线扫来源栏三源 | hover 高亮、状态点 + 计数 | `CabinetScreen` SourceRail、`SourceTitles` |
| 4 | 点「下载」→ 点搜索框 → 输入「海报」 | 即时过滤出 `海报初稿.png` | `FileCabinetController` 文件名即时过滤、IO 代际取消 |
| 5 | 切列表视图、切排序 | 视图/排序即时重算 | `CabinetScreen`、控制器排序状态 |
| 6 | 点「GazeDrop 收件箱」 | 五个同名投件卡片 | 派生 `Download/GazeDrop` 源（`onSafTreeResult`） |
| 7 | 点 `海报初稿.png`（或 GazeDrop 照片） | W2 打开图片舞台，元信息固定 | `PreviewWindow` 图像层 + `AndroidImageBitmapLoader` |
| 8 | 摇杆上推/按 `+` 两次 → 按 `0` 复位；点旋转按钮 | 图像缩放/复位/旋转，元信息不动 | `PreviewWindow.kt` onKeyEvent（`+/-/0/←/→`）、双手缩放 |
| 9 | W1 点 PDF → W2 翻页（按钮/`→`） | 第 1/12 → 第 2/12 页 | `AndroidPdfPageLoader` + `PdfRenderer` |
| 10 | W1 点 `演示素材.zip` → 展开/折叠目录 → 点条目「预览」 | 三层树、中文正常、可进图片预览 | `core/zip/ZipTreeBuilder.kt`、`ZipNameCodec.kt` |
| 11 | 长按大文件（350ms 进度环）→ 菜单「复制到…」→ 选目标 → 确认 | W2 传输卡出现进度，完成变绿勾 | `TransferQueue` 五态、`TransferManager` IO 复制 |
| 12 | 点顶栏「EN」 | 全窗即时英文，不重建 Activity | `FilesI18n` StateFlow 切换 + 完整性测试 |
| 13 | （富余时间）设置 → 显示与无障碍 → 开「降低透明度」 | 所有玻璃面转近不透明实白 | `LocalOpaqueSurfaces` 贯穿 |
| 14 | 助理切 S6→S7→S8；主讲口播工程与生态收尾 | 幻灯片与口播同步 | 本文件 §2 |

### 3.4 输入通道切换表（现场最稳路径：手柄为主，键盘兜底）

| 操作 | 裸手眼手 | 手柄 | 物理键盘（蓝牙） |
| --- | --- | --- | --- |
| 选中/打开/按钮 | 注视 hover + 捏合 | 射线 + 扳机 | `Tab` 遍历焦点 + `Enter`/`Space` |
| 滚动列表 | 捏合拖拽 | 射线拖拽 / 摇杆 | `↑`/`↓`、`PageUp`/`PageDown` |
| 图片缩放 | 双手捏合间距 | 摇杆上下 / 工具按钮 | `+`/`=` 放大、`-` 缩小、`0` 复位 |
| 图片切换 | 工具条左右 | 工具按钮 | `←`/`→` |
| PDF 翻页 | 滑动/按钮 | 按钮/摇杆 | `PageUp`/`PageDown`、`←`/`→` |
| 聚焦搜索 | 捏合搜索框 | 射线点框 | `Ctrl+F` |
| 重命名 | 捏合输入框 + 系统 IME | 射线点字段 | `F2`；中文 IME 可拼音 |
| 删除确认 | 菜单 → 确认捏合 | 菜单 → 确认 | `Delete` → `Enter`（默认焦点在「取消」，需 Tab 一次） |
| 返回/关窗 | 返回按钮/系统手势 | Y/B（`OnBackInvokedCallback` 拦截链） | `Esc`（先关对话框→菜单→W2→W1 子路由→目录栈→根退出） |
| 语言切换 | 点「EN/中」 | 射线点 | `Tab` + `Enter` |

> 关键事实：三条通道最终调用**同一个 Compose 点击回调与同一个控制器状态机**；`vibelab.yaml` 的 `build.features` 只如实声明 `controller_support`（应用不申请眼动/手部/SPATIAL_DATA 权限，注视捏合由系统 InteractionKit 提供）。路演默认手柄，键盘是「设备没反应」时的第一兜底。

### 3.5 失败兜底决策树（设备没反应时怎么办）

**总原则：先保叙事不断（助理 10 秒内切兜底画面），再保设备恢复；任何故障都变成「工程可靠性」的展示素材，不道歉超过一句。**

| 级别 | 症状（判定阈值） | 30 秒内处置 | 主讲话术（可直接用） |
| --- | --- | --- | --- |
| **L0 输入不灵** | 注视/捏合无高亮或不触发，>3 秒 | 立即换手柄射线+扳机；手柄也无响应则把蓝牙键盘拉到面前用 `Tab/Enter` 与 §3.4 键位；助理把大屏放大到当前窗口 | 「现场灯光下手势偶尔不稳定，我们的设计本来就是三通道等价——我切到手柄/键盘，操作完全一样。」 |
| **L1 单功能卡住** | SAF 选择器不弹/卡住；W2 不开或白屏；某个文件预览失败 | SAF 卡：按 `Esc`/B 返回 W1，点刷新，**跳过授权动作**（授权赛前已持久化，W1 真实文件已在屏上），用 S4 首启帧补讲授权设计。W2 卡：`Esc`/B 关 W2 再点文件（固定 id 幂等路由）；单文件坏：换预置的另一个同名类型文件（PDF↔ZIP↔图片互为备份） | 「这个文件的预览器刚才没起来，我们换一个——每种类型都有独立的错误态和『用其他应用打开』，不会拖垮整个文件柜。」 |
| **L2 应用无响应/闪退/黑屏** | 画面冻结 >5 秒、应用消失、ANR | 助理**立即**把大屏切到预录视频/兜底帧包（`assets/spatialfiles/` 或笔记本视频）；主讲说承接词；同时手柄按 Home 回桌面 → 应用库重开 SpatialFiles（`sources.json`/设置持久化，来源与授权自动恢复）；恢复后从最近 cue 继续，否则用兜底包按时间码讲完 | 「现场真机环境的偶发问题正好说明我们为什么做了状态持久化和四级兜底——所有授权和设置都在本地原子存储里，重启即恢复。下面这一段是我们赛前在同一构建上录的真机实录。」 |
| **L3 头显整机/投屏故障** | 头显死机、黑屏、重启；或大屏无信号且 30 秒内无法恢复 | 头显：长按电源 10 秒重启，同时换**备用机**（赛前同样装包+预置数据+授权，双机热备）。投屏：助理切笔记本模式 B——打开 `docs/roadshow/assets/spatialfiles/` 兜底帧包（4 张详情卡 + 12 张真实 Compose 帧 + 海报/图标），按 §1 时间码逐 cue 讲解，关键动作用赛前预录 MP4（与 cue 同节拍分段）；主讲走到大屏侧用笔记本/平板继续 | 「设备侧的现场状况不影响内容本身：这些界面帧是我们用 Roborazzi 渲染的真实生产 Compose 界面，这段是赛前真机实录。我用它们把同一条链路完整讲完。」 |
| **L4 现场无设备/无投屏** | 根本无法佩戴或投屏链路全断 | 全程模式 B：8 页幻灯片 + 真实帧 + 预录视频；Q&A 时可展示 GitHub 仓库与 222 测试 CI | 「我们的仓库是公开的，评委老师会后可以克隆，一条命令跑全部测试、重渲染今天看到的所有界面。」 |

**恢复后的衔接暗号**：主讲与助理约定——主讲说「我们继续看下一步」= 助理把大屏切回头显实时画面（若设备已恢复）；主讲摸左耳 = 全程保持兜底模式不要再切回。

**网络故障不是故障**：v1.0 无 INTERNET 权限，本地链路离线完整；若现场 Wi-Fi 异常，可主动开飞行模式演示 C5–C11，反而是隐私与离线卖点。

### 3.6 兜底素材离线包（助理笔记本必开目录）

- 本套件图片：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/`（19 张，含海报/方图/图标/4 详情/12 张真实帧）。
- 源仓完整 30 帧：`/Users/ln/Developer/Personal/spatialfiles-xr/store/screens/real-*.png`；营销位图：`/Users/ln/Developer/Personal/spatialfiles-xr/store/{poster-2560x1440.jpg,detail-1..4.jpg,square-poster-1024.jpg,icon-1024.jpg}`。
- 赛前真机录屏 MP4（**待录制**，建议按 C5/C7/C8/C10/C11 分 5 段 + 1 条完整 3 分钟）。
- 幻灯片：§2 的 8 页 PPTX/PDF（赛前导出）。
- 仓库本地副本（断网时演示 README/代码/测试）：`/Users/ln/Developer/Personal/spatialfiles-xr`；在线地址 <https://github.com/Boulea7/spatialfiles-xr>。
- 一页纸事实卡（打印）：222 测试 / 30 帧 / Apache-2.0 / 包名 / 仓库 URL / 演示七动作。

---

## 4. 评委 10 个刁钻问题与回答

> 回答原则：先给结论，再给证据路径；不知道/未做的如实说（评委对夸大的惩罚远大于对边界的扣分）；每个回答控制在 40 秒内，把深挖留给追问。

**Q1（创新）：文件管理器是最老的应用品类，你们的空间创新到底是什么？是不是把安卓文件管理器套了个 XR 壳？**

不是套壳。第一，形态创新：我们没有把单块 2D 面板搬进空间，而是用 PICO Spatial SDK 的两个独立 `WindowContainer`——W1 导航根窗和固定 id 的 W2 预览/传输窗——在 Shared Space 同屏，评委现在看到的双窗就是大赛要求的多窗口原生形态，W2 反复开关 30 次窗口数和 Compose 树不增长，有测试和 Manifest 三方锁定。第二，交互创新：图片缩放是图像层独立变换，文件名和元信息固定；注视 hover 零触觉、捏合提交才有触觉，避免空间输入的马达疲劳。第三，闭环创新：GazeDrop 投件经系统分享 Intent 直达 W2，把"电脑→头显→文件预览"这条断链接上了。第四，架构创新：核心层是零 Android 依赖的纯 Kotlin，`FileSource` 端口让测试夹具和真实 SAF 共用同一状态机——这是可验证的空间文件系统，不是演示动画。

**Q2（证据/完成度）：你们商店截图角标写着「真实界面 · JVM 渲染」，这到底是不是真机画面？今天现场演示会不会也是预录的？**

我如实区分三类证据：第一，`store/screens/real-*.png` 是 Roborazzi + Robolectric 在 JVM 上渲染**生产 Compose 界面树**得到的，用的是真实 `CabinetScreen`、`PreviewWindow` 和生产控制器加确定性夹具，断言了 PNG 尺寸和 IHDR，所以它是真实 UI 代码的渲染，不是手绘 mock，但它不是 Space Pro 真机截图，角标就是为此而设。第二，今天大屏上是我戴着 Space Pro 的实时真机操作；演示包是赛前从仓库最新 HEAD 重新构建的 debug APK（本机 12 月 4 日的构建约 33 MB、arm64-v8a，赛前按清单重新构建装机）。第三，真机 30 分钟浸泡按仓库 `docs/SOAK_CHECKLIST.md` 协议在 12 月 4–18 日测期执行，报告随提交留存；45 模拟分钟、2524 个种子动作的浸泡仿真则是自动化层证据。赛前我们还会录一条完整真机实录作为兜底和参赛视频。

**Q3（开源生态）：「开源」会不会只是把代码公开？别的开发者凭什么能二次开发？**

我们的开源是可构建、可测试、可扩展的工程开源，不是源码 dump。许可证是 Apache-2.0，仓库有完整 README、JDK21/JDK17 双构建命令、CI 和 `vibelab_check` 清单门禁。架构上 `core/` 是纯 Kotlin 领域层，不依赖 Android；文件能力抽象成很小的 `FileSource` 端口，只有七个方法——列目录、取状态、建目录、重命名、删除、流式复制、打开读取。v1.0 生产用 `SafFileSource`，测试用 `FixtureFileSource`，两者跑同一个 `FileCabinetController` 状态机和 222 个测试。想加 WebDAV、FTP 或 SMB，只要实现端口、接路由和凭据存储——而 SMB 的表单、全角校验、中文诊断、Keystore 加密存储和测试我们已经写好并保留在 v1.1 代码里。物料管线也是开源的：一条命令重渲染 30 张截图、重新合成海报和 R1001 图标。官方规则明确开源和可二次开发有额外加分，这正是我们把生态作为路演主线的原因。

**Q4（功能边界）：你们简介里原本有 SMB/NAS，为什么 v1.0 没有网络功能？是不是核心功能没做完？**

这是我们主动执行的范围闸门，不是烂尾。SPEC §4.2 写了回退条件：SMB 是最大技术风险点，如果离线构建缓存里没有 smbj 及其传递依赖、又不能破坏离线验收，就整体顺延 v1.1，并且 v1.0 移除 INTERNET 权限、移除界面入口、不做任何半成品宣传。12 月 4 日闸门触发并完整执行：合并 Manifest 核验无网络权限，生产导航没有 SMB 入口，海报和简介只讲已交付范围；同时 SMB 的中文表单、全角句点拦截、TCP 超时四情形建议、已保存服务器、`ServerStore` 和 Android Keystore AES-256-GCM 凭据加密全部保留，协程取消生命周期等评审问题也修了并有测试。结果是 v1.0 交付了一个完整、自洽、飞行模式可用的本地文件主链路——评审现场没有 NAS 也能完整复现。SMB 排在赛后 2027-02-01 的 Vibe Lab/Devpost 窗口，代码基础已经在。

**Q5（隐私/安全）：一个文件管理器要读你所有文件，你们怎么保证隐私？v1.0 真的不联网吗？**

权限模型是最小授权：我们不声明 `READ/WRITE_EXTERNAL_STORAGE`，更不申请 `MANAGE_EXTERNAL_STORAGE`；所有文件访问走 SAF 的 `OpenDocumentTree`，用户亲手选一个文件夹，我们拿到该树的持久读写授权，`takePersistableUriPermission` 后只在这棵树内工作，授权可在系统设置撤销，撤销后应用显示中文重授引导而不是崩溃。v1.0 合并 Manifest 没有 `INTERNET` 权限，这是构建后核验过的；没有账号、云同步、统计、崩溃上报、广告 SDK，`allowBackup=false`，中英双语隐私政策在仓库 `docs/PRIVACY.md` 和应用设置内可读。交给外部播放器的文件走 FileProvider，`file_paths.xml` 只暴露 `cache/shared/` 和 `files/spatialfiles/transfers/` 两个子目录并带临时读授权。SMB 版本的密码设计是 Android Keystore AES-256-GCM 加密存私有 `servers.json`，私有目录 grep 不到明文，这部分有测试。

**Q6（多窗口技术）：两个窗口和安卓的分屏/多窗口有什么本质区别？状态怎么同步？会不会开多了泄漏？**

在 PICO Spatial 里，窗口是 Spatial SDK 的 `WindowContainer`：W1 在 Manifest 声明为 `MainPlanarWindow`（1120×680dp，Planar），W2 是代码里注册的固定 id `spatialfiles_preview`（920×780dp，Planar + Dynamic），由控制器按需幂等创建——已开就前置并换内容，绝不每次点击 new 容器。两个窗口共享进程级单例 `FileCabinetController`（StateFlow），窗口只 collect 状态、发意图，Composable 不自建文件状态，所以 W1 选文件、W2 预览和传输进度天然一致。生命周期上，W2 关闭只清预览资源（位图 recycle、PdfRenderer/FD `use{}` 关闭），不销毁控制器；验收协议要求 W2 开关 30 次后 `dumpsys window` 窗口数、Compose 树和 `/proc/<pid>/fd`（稳态 <300）恒定，JVM 侧有 45 分钟浸泡和复制 id 唯一/作用域释放测试。返回键用 Android 13+ `OnBackInvokedCallback` 做了优先级链：对话框→菜单→W2→W1 子路由→目录栈→根退出。

**Q7（交互可靠性/无障碍）：裸手捏合在路演现场如果识别不准怎么办？你们对无障碍的投入是不是只是加个大字体？**

我们把输入做成三通道等价而不是单押手势：注视高亮和捏合由系统 InteractionKit 提供，应用侧所有可点元素是标准 Compose `clickable` 并链式加 `spatialHoverEffect()`，同一条回调同时接裸手捏合、手柄射线扳机和物理键盘——今天演示主通道就是手柄，手边还有蓝牙键盘全键位兜底（`+/-/0` 缩放、`Ctrl+F` 搜索、`F2` 重命名、`Esc` 返回）。无障碍是令牌层的系统工程：可点区域 ≥60dp、相邻控件 ≥16dp；降低透明度开关通过 CompositionLocal 把所有玻璃表面换成近不透明实白，服务强光环境和低视力；三档字号（最大 1.3×）用 sp 和可换行约束，不截断；减弱动效把加载指示从动画改成静态图标；正文对比度按 WCAG 4.5:1 校验，海报管线还会自动把不达标的徽章加深；所有反馈都有视觉状态，不只依赖触觉和声音。

**Q8（稳定性）：222 个测试能证明 30 分钟不崩吗？你们的性能预算是多少？**

测试分三层，各管一段。纯 Kotlin 层用确定性夹具锁状态机和规则：22 项控制器测试覆盖浏览代际取消、SAF 接线、SMB 取消生命周期、键盘兜底、拖拽命中；11 项传输队列覆盖五态和 100 条历史淘汰边界；存储层覆盖原子写、`.bak`、损坏隔离和迁移。集成层是 Robolectric + Roborazzi 的 30 个截图场景；浸泡仿真 `SoakSimulationTest` 用固定种子 `20261204` 跑 45 模拟分钟、2700 个一秒节拍、2524 个种子动作——语言切换 94 次、CRUD 151 次、复制移动 42 次、VIEW 直达 197 次、SAF 授权 152 次、返回链 109 次，预览缩放/PDF 翻页/ZIP 展开数百次，期间 7 次会话轮换并每 250 拍从真实 JSON 存储重载断言一致，每拍校验传输状态机、并发 ≤2、路由栈与集合边界。但我们明确知道 JVM 测试替代不了真机渲染时序和热功耗，所以 `docs/SOAK_CHECKLIST.md` 给了人工 30 分钟六轮协议和每 5 分钟 meminfo/gfxinfo/thermalservice/logcat/fd 采样命令，通过标准是 0 崩溃 0 ANR 0 卡死、PSS 末 10 分钟均值较稳态增长 <20%、滚动 ≥80fps。性能预算写在 SPEC：冷启动可交互 ≤3s、2000 文件滚动 ≥80fps、6000×4000 采样解码 ≤400ms、30 页 PDF 首页 ≤800ms、APK ≤90MB、PSS 红线 900MB。

**Q9（视觉/舒适）：白色液态玻璃会不会在 PICO 的 Cloud Crystal 规范下显得飘或刺眼？长时间佩戴舒适吗？**

我们的视觉语言是"白色液态玻璃"但做了工程约束：玻璃基线是高不透明度冷白 `0xF8FFFFFF`，不是低透明度炫技，配合同心圆角 32/22/16dp 层级和冷蓝反光边，描边只用白/浅蓝高光或语义色，**禁止黑色和深灰实色描边**，图标全部原创线性 VectorDrawable、不用 emoji。对比度上正文 `#1F2430` 置于白玻璃超过 4.5:1，商店物料的每个徽章都过 WCAG 公式、不达标自动加深。舒适度方面，SpatialFiles 全部是 Shared Space 里的 Planar 平面窗，不做全沉浸 Stage、不做高速运动镜头，没有眩晕源；动效有减弱开关，hover 不触发触觉和声音，避免感官轰炸。R1001 三层图标按 PICO 官方红线生成（ inscribed circle 内 layer_0 alpha=255、卡片留白 ≥12%），`make_icon.py --check` 会失败在任何几何违规上。

**Q10（竞争与商业化）：商店里已有成熟的 VR 文件管理器，还有买断制产品，你们一个开源免费应用怎么持续？赛后路线是什么？**

我们的差异化是三个"原生"：原生空间双窗形态而非 2D 面板、原生完整 SAF 读写闭环（持久授权 + 增删改查，这正是同类产品差评簇——不能改名删除、授权闭环缺失）、原生中文体验（全量双语、中文 IME、全角句点拦截、连接失败的中文可执行建议）。我们不反编译任何商业 APK、不复制资源，功能层只做公开数据的净室分析，对标名称不进任何产品文案和物料。商业模式上，SpatialFiles 核心永久免费开源、无内购无广告无账号；团队在 PICO 生态有一组开源矩阵（GazeDrop、OpenStereo、NetSight 等），通过 Vibe Lab / PICO Store Early Access 获得生态推荐与赛事资源，赛后 P0 是 SMB/WebDAV/FTP/SFTP、HTTP 传文件、NAS 自动发现诊断和前台服务，这些既可以自己做，也欢迎社区按 `FileSource` 端口贡献——开源生态本身就是我们的可持续性。

### 附：快问快答（备用，每个 15 秒）

- **Q：这是 AI 写的吗？** A：AI 是协作工具，`vibelab.yaml` 如实填写 `Claude Code`、模型为 haiku 与 opus 混合：大扇出调研、测试和物料脚本以 Haiku 为主力，关键架构、评审和收尾由 Opus 完成；所有代码有 222 个测试和门禁兜底，提交历史公开可查。
- **Q：GazeDrop 是 PICO 官方功能还是你们的？** A：是我们团队的独立开源项目（`dev.gazedrop.xr`，Kotlin Spatial Compose + Go 守护进程）；SpatialFiles 与它没有构建依赖，只通过 `Download/GazeDrop` 目录约定和 Android 分享 Intent 协作，即使没有 GazeDrop，任何应用的分享都能直达。
- **Q：为什么选 Apache-2.0 而不是 MIT？** A：两者都宽松；Apache-2.0 有明确的专利授权条款，对文件管理这种可能涉及存储/传输专利的基础工具更稳妥，也与 SPEC 和仓库 LICENSE 一致。
- **Q：为什么不自己做视频播放？** A：文件柜的边界是"管理与路由"，视频解码交给专业播放器：经 FileProvider 授临时读权限发 `ACTION_VIEW`，优先转交同生态开源的 OpenStereoPlayer（还能把 2D 转立体），无匹配弹系统选择器；不重复造解码器，也避免许可负担。
- **Q：演示用的文件是真实的吗？** A：头显里是赛前预置的真实文件（真实 PNG/PDF/ZIP/文本，ZIP 是真的 12 条目中文包），操作走真实 SAF 和真实传输；幻灯片里的界面帧是同一套生产 Compose 代码的 JVM 渲染，角标已标明。
- **Q：团队几个人？** A：Boulea7 独立开发（公开清单不填真实姓名），AI 辅助 + 开源社区工具链；1–4 人组队规则满足。

---

## 5. 物料与代码证据路径索引

### 5.1 本套件（kit 仓）

- 本文件：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/spatialfiles-xr-tech.md`
- 幻灯片配图副本（`assets/spatialfiles/`：19 张编号素材 `01`–`19` + 仓库二维码 `21-repo-qr.png`；`20-test-green.png` 为赛前跑测试后自取的绿条截图位）：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/spatialfiles/`
  - `01-poster-2560x1440.jpg` 官方宽海报；`02-square-poster-1024.jpg` 方海报；`03-icon-1024.jpg` 图标
  - `04-detail-dualwindow-transfers-2560x1440.jpg`（detail-1 双窗+传输）、`05-detail-pdf-...`（detail-2）、`06-detail-zip-tree-...`（detail-3）、`07-detail-gazedrop-inbox-...`（detail-4）
  - `08`–`19` 为 12 张 `real-*.png` 真实 Compose 帧（中英主窗、首启、图片/PDF/ZIP 预览、GazeDrop、传输、显示设置、实底大字号、删除确认、信息对话框）
- 同仓相关备料：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/spatialfiles-xr.md`（Space Program 申报稿）、`docs/submission/jty-2026/spatialfiles-xr.md`（金陀螺包，含素材核验）、`docs/CONTESTS_AND_AWARDS.md`（六维评分与赛程）、`docs/CAPABILITY_MAP.md`（Space Pro 平台能力核验）。

### 5.2 源仓（spatialfiles-xr）

- 权威规格：`/Users/ln/Developer/Personal/spatialfiles-xr/docs/SPEC.md`（§4.1 十六项范围、§5 流程 F1–F7、§6 窗口拓扑、§9 输入映射、§10 权限表、§12 验收清单、§14 里程碑）
- 稳定性：`/Users/ln/Developer/Personal/spatialfiles-xr/docs/SOAK_CHECKLIST.md`（30 分钟真机协议 + 风险代码审计 + 45 模拟分钟结果）
- 隐私：`/Users/ln/Developer/Personal/spatialfiles-xr/docs/PRIVACY.md`（中英双语）
- 清单：`/Users/ln/Developer/Personal/spatialfiles-xr/vibelab.yaml`（提交字段、容器、权限、AI 披露）
- 商店物料：`/Users/ln/Developer/Personal/spatialfiles-xr/store/`（`poster-2560x1440.jpg`、`detail-1..4.jpg`、`square-poster-1024.jpg`、`icon-1024.jpg`、`screens/real-*.png` 30 张、`source/icon-source-1024.png`）
- R1001 图标资源：`/Users/ln/Developer/Personal/spatialfiles-xr/app/src/main/res/drawable-nodpi/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`、`values/drawables_3d.xml`、`mipmap-xxxhdpi/ic_spatial_launcher.png`
- 代码入口：`/Users/ln/Developer/Personal/spatialfiles-xr/app/src/main/kotlin/io/github/boulea7/spatialfiles/`
  - `Main.kt`（W1/W2 容器注册）、`tokens/SpatialTokens.kt`（设计令牌）、`ui/FilesKit.kt`（玻璃组件 + `spatialHoverEffect`）、`ui/CabinetScreen.kt`、`ui/PreviewWindow.kt`（图片变换与键盘）、`ui/SettingsScreen.kt`
  - `state/FileCabinetController.kt`（状态机）、`core/zip/ZipTreeBuilder.kt` + `ZipNameCodec.kt`、`core/transfer/`（五态队列）、`browse/FileSource.kt`、`platform/saf/SafFileSource.kt`、`platform/LaunchActivity.kt`（SAF + Intent + 返回链）、`persistence/SourceStore.kt`
  - `i18n/FilesCopy.kt`（200+ 键）、`platform/SpatialHapticFeedback.kt`、`app/src/main/assets/audio/spatial_commit_cue.wav`
- 许可台账：`LICENSE`（Apache-2.0）、`THIRD_PARTY_NOTICES.md`、`ASSET_CREDITS.md`
- 构建/物料命令：README「构建与验证」「重新渲染商店截图」；门禁 `python3 -I tools/vibelab_check.py .`

### 5.3 生态联动仓（仅标准边界，无构建依赖）

- GazeDrop：`/Users/ln/Developer/Personal/gazedrop-xr`（产品名 GazeDrop / `dev.gazedrop.xr`）
- OpenStereo：`/Users/ln/Developer/Personal/openstereo-xr`（含 `docs/ROADSHOW.md` 姊妹套件）
- NetSight：`/Users/ln/Developer/Personal/netsight-mr`（`dev.netsight.mr` 诊断 Intent）
- WordSpace：`/Users/ln/Developer/Personal/wordspace-xr`（同栈双语空间应用）

---

## 6. 赛前 48 小时验收单（打印勾选）

- [ ] 最新 HEAD 构建 + 222 测试绿；两台设备装包；演示数据按 §3.2 就位并真机打开核对（中文 ZIP 不乱码、PDF 12 页、传输进度可见）。
- [ ] 30 分钟真机 soak 执行完、报告入库或至少完成 2 轮完整六循环；真机 3 分钟实录录好并三处备份。
- [ ] 8 页幻灯片完成（含生态关系图、仓库二维码、S6 测试绿条截图），PPTX + PDF 双格式；`assets/spatialfiles/` 随笔记本/U 盘备份。
- [ ] 三次全流程计时彩排 ≤2:50；§3.5 四级兜底各演练一次（至少演练 L0 切键盘、L2 切视频）。
- [ ] 投屏链路（优先有线采集）在会场或同环境验证；蓝牙键盘、手柄、备用手柄/电池到位。
- [ ] Q1–Q10 每人过一遍；事实开关 `【赛前确认】` 两项已更新口径；本文件与全部幻灯片文案过 IP 词门禁（`bash /Users/ln/Developer/Personal/pico-space-pro-kit-claude/scripts/license-audit.sh` 或按 `docs/IP_RENAME_MAP.md` 词表人工扫描），禁用词命中为零。
- [ ] 12-19 09:00 前完成 Vibe Lab 提交（前缀 `【PICO Space Program 参赛作品】`、Commit SHA、三张规格图、4 详情）；12-24 关注入围；12-26 北京大钟寺 F3 路演。

> 本套件与产品仓库事实口径一致；若赛前代码/物料变化，先回写 `spatialfiles-xr/docs/SPEC.md` 与 README，再同步本文件数字与路径。
