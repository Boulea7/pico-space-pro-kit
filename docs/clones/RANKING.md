# 克隆候选评分与构建排序（W30）

> 产出日期：**2026-12-04**。归属看板 W30「收费应用干净室分析 → Top10 评分 → 前三规格」。
> 方法：基于六份已完成的干净室调研（全部只使用公开商店数据、评论接口、官网条款、GitHub LICENSE 原文与社区公开接口，未反编译任何商业 APK、未复制任何代码/素材）：
> - [`../research/claude-sweep/pico-store-clones.md`](../research/claude-sweep/pico-store-clones.md)（PICO 中国区 23 个付费/免费应用全景与候选 1–10）
> - Depthray 专项深挖（110 条评论全量主题、条款/隐私、许可逐仓核验、B 站数据）
> - 五大播放器集群（4XVR / MOON / Skybox / DeoVR / NEX）跨区评分与许可核验
> - AnExplorer VR Pro 专项（双 SKU 商店数据、跨店口碑、Apache 上游谱系、积木矩阵）
> - 描图/投影集群（金冉画板 / 墙绘投影 / 铅笔 PICO 移植 + Pencil / Sketchar / Contour / Stencil + PICO 论坛求购帖）
> - 薄功能工具集群（远程桌面 / 录屏 / 番茄钟 / 冥想 / 钢琴 / 健身计数 / 3D 相框 / 拼图，42 个 PICO 应用）
>
> 本机交叉核对：`~/Developer/Personal/pico-space-pro-kit(-claude)/examples/`（tracing-table、stereo-viewer、spatial-measure 等在途示例）、`~/Developer/Personal/{gazedrop-xr,holovoice-xr,netsight-mr,wordspace-xr,neon-coaster-xr}` 仓库状态、[`../BOARD.md`](../BOARD.md) W27/W30 与分工约定、[`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 赛程规则。

---

## 1. 评分模型

七个维度均打 **1–5 整数分**，加权总分 = D×0.20 + G×0.20 + F×0.20 + E×0.15 + X×0.10 + L×0.10 + P×0.05（权重和 = 1.00）。

| 维度 | 权重 | 1 分锚点 | 5 分锚点 |
| --- | --- | --- | --- |
| **D 用户需求**（投诉/评分量与社区信号） | 0.20 | 个位数评分、无需求信号 | 对标集群数千至数万评分、差评语料充分、有明确求购帖 |
| **G 付费品弱点/空位**（gap） | 0.20 | 对标品免费且强、红海 | 付费品口碑崩塌或有系统性功能/信任缺陷，且无合格开源替代 |
| **F Space Pro 公开 API/积木可行性** | 0.20 | 依赖不开放 API 或高风险自研管线 | 核心链路已有仓内 MIT/Apache 原型或成熟宽松积木，真机路径已验证 |
| **E 12-19 前 MVP 交付把握**（工作量反向分） | 0.15 | L 级（3–6 月），15 天不可能 | S 级（1–2 周）且核心原型/规格已在仓或在建收尾 |
| **X 差异化**（眼手、多窗口、与 GazeDrop/HoloVoice/NetSight 联动） | 0.10 | 单块 2D 面板/全屏、无矩阵联动 | 原生多窗 + 眼手/MR 为核心，且与 ≥1–2 个自有 App 强联动 |
| **L 开源许可清洁度** | 0.10 | 必须拷 GPL/CC-NC 代码或权重 | 全链路 Apache/MIT/BSD/ISC + 原创/CC0 资产，无 copyleft 动作 |
| **P 变现/声誉潜力** | 0.05 | 无直接价值、小众 | 品类旗舰级开源项目潜力：官方流量、大奖、生态标准、内容/赞助路径 |

> 说明：E 是**赛程窗口分**而非项目总工作量——L 级战略项目（AI 播放器）在 F/D/P 上可以很高，但 12-19 窗口内 E 必然低；构建顺序（第 4 节）在加权排名之外再按赛程与在途状态做排程。

---

## 2. 评分总表（按加权总分降序）

| # | slug | 候选（主要对标） | D | G | F | E | X | L | P | **加权** | 状态与档期 |
| --- | --- | --- |:-:|:-:|:-:|:-:|:-:|:-:|:-:| ---: | --- |
| 1 | `tracespace` | **TraceSpace 空间临摹/墙绘投影台**（金冉画板 ¥69.9 / 墙绘投影 ¥29.9 / 铅笔 ¥34.9；Pencil、Sketchar、Contour、Stencil） | 4 | 5 | 5 | 5 | 5 | 5 | 4 | **4.75** | 未建产品仓；内核 = 在途 `examples/tracing-table`（MIT）；**12-19 主力** |
| 2 | `focusspace` | **FocusSpace 专注舱**（番茄钟+呼吸+白噪音+木鱼；冥想 VR 集群、TRIPP、非同梵响；Pomodoro 真空） | 4 | 5 | 5 | 5 | 4 | 5 | 4 | **4.65** | 未建；纯面板 S 级；**12-19 并行** |
| 3 | `spatialfiles` | **SpatialFiles 原生空间文件柜**（AnExplorer VR Pro ¥99.9/¥198.9） | 4 | 5 | 4 | 3 | 5 | 5 | 4 | **4.25** | 未建；大赛切片 2–3 周、商店 MVP 4–6 周；**冲 2027-02-01 Devpost/Vibe** |
| 4 | `photospace` | **PhotoSpace 空间相框/3D 相册**（空间西洋镜免费 25 评；Spatial Media Toolkit；Steam 照片查看器） | 3 | 4 | 5 | 5 | 4 | 5 | 3 | **4.20** | 未建；内核 = 在途 `examples/stereo-viewer`（MIT）；12-19 备选/第二波 |
| 5 | `wordspace` | **WordSpace 空间单词卡**（VR 单词斩 ¥59.9） | 3 | 4 | 5 | 4 | 4 | 5 | 3 | **4.05** | **W27 在建**，`wordspace-xr`，SPEC v1.0 已锁定；按 SPEC 收尾 12-19 |
| 6 | `openstereo-v01` | **OpenStereoPlayer v0.1 全源立体片播放器**（Depthray ¥59.9、4XVR ¥98.9、MOON ¥49.9、NEX ¥55.9、Thru3D ¥19.9、Skybox、DeoVR） | 5 | 4 | 4 | 2 | 5 | 4 | 5 | **4.05** | 战略旗舰；Slice-0 2–3 周、完整 v0.1 6–10 周；**Devpost 2027-02-01** |
| 7 | `fitcounter` | **FitCounter 开源运动计数/记录模块**（多合一运动 6111 评、莱美 1514 评、超燃一刻 2588 评；YUR 3.0） | 3 | 4 | 4 | 4 | 4 | 5 | 3 | **3.85** | 未建；S–M 2–4 周；矩阵底层模块 |
| 8 | `spatial-puzzle` | **SpatialPuzzle 轻量空间面板拼图**（魔法拼图 189 评 99%、梦幻拼图；Petricore 三款 ¥17.9 面板拼图 0 评；不正面复刻 Puzzling Places） | 3 | 3 | 5 | 4 | 4 | 5 | 3 | **3.85** | 未建；S–M 2–4 周；可与 PhotoSpace 共壳 |
| 9 | `neon-coaster` | **Neon Coaster 舒适参赛版**（高空冒险 ¥24.9，146 评 76% 停更） | 3 | 3 | 5 | 5 | 3 | 4 | 3 | **3.80** | **已有成熟 MIT 仓库 + 参赛包**；T47 商标扫净是提交前置 |
| 10 | `openstereo-ai` | **OpenStereoPlayer v0.2 端侧实时 2D→3D**（Depthray/4XVR/NEX Quest 的 AI 3D；ZipDepth/DA-V2-Small） | 5 | 3 | 3 | 1 | 5 | 5 | 5 | **3.60** | L 级 3–6 月；先 4–8 周技术验证；v0.1 之后 |
| 11 | `spatialterm` | **SpatialTerm 空间终端/SSH 工作台**（空间术语免费 0 评；Termux 生态） | 3 | 3 | 4 | 3 | 4 | 5 | 3 | **3.50** | 未建；M 4–6 周；开发者生态 |
| 12 | `musicspace` | **MusicSpace MIDI 空间琴键练习**（Museverse ¥52.9 0 评；PianoVision 3.1/1.3k；Paradiddle ¥36.9 停更） | 3 | 4 | 3 | 3 | 4 | 4 | 3 | **3.40** | 未建；M 3–5 周；音频/曲库许可风险 |
| 13 | `spacemeasure` | **SpaceMeasure 量房/网格导出**（AirScan 免费 0 评；自有 spatial-measure 点尺） | 2 | 2 | 4 | 4 | 4 | 5 | 2 | **3.20** | 点尺示例已在；导出/户型图 M–L；建议并入 TraceSpace 墙绘模式 |
| 14 | `slidespace` | **SlideSpace 空间课件播放器**（XR-PPT Player 免费 93% 但停更绑平台） | 2 | 3 | 3 | 2 | 5 | 5 | 3 | **3.05** | 未建；M–L；HoloVoice 字幕联动 + 自有路演载体 |
| 15 | `openstreetview` | **OpenStreetView 开放数据街景**（漫步地球 ¥21.9 47 评；中国街景漫游免费 18 评） | 3 | 3 | 3 | 3 | 3 | 3 | 3 | **3.00** | 未建；M；数据授权/覆盖是主瓶颈 |

**前三名（下一步建议各落一份 SPEC）：`tracespace` 4.75、`focusspace` 4.65、`spatialfiles` 4.25。** WordSpace 已有 SPEC v1.0 且在实现中，不重复立规格。

---

## 3. 逐行评分依据与 MVP 切片

### 3.1 `tracespace` — TraceSpace 空间临摹/墙绘投影台（4.75，第 1）

- **D=4**：PICO 国区三个直接对标全部 **0 评分 0 评论**（金冉 2026-09-10 上架 v0.2.0、墙绘 2026-11-12 v1.0.2、铅笔 2026-12-01 上架仅 3 天），但需求有硬证据：PICO 论坛两条求购帖（`7601342289693540362`《轮廓画图》2026-02-05「用于墙绘画图起型……跪求下载链接」，官方只推荐 MultiBrush，用户 4 月追问「这款软件不能透视和图片同时满足」；`7602957957400428580`《PiCo4有支持VR画墙绘的软件不？能不能引进！！！》，多条「期待」回复延续到 2026-04）。国际品类已被付费验证：Pencil! **4.5/96**（80+ 课程）、Stencil VR **3.7/244**、Sketchar VR **3.0/250**（37% 一星）、Contour **2.8/138**；B 站墙绘投影教程 `BV143AMzZEWW` 评论区多人问软件，Jazza 横评视频 45.8 万播放。扣 1 分因 PICO 本地评分体量尚小、需求以帖子和国际数据替代。
- **G=5**：国区现有三者完成度与定价严重错配——金冉 ¥69.9 仅 20 张内置图且云库出现**蜡笔小新、史迪奇、狐尼克等疑似未授权 IP 形象**；墙绘 ¥29.9 商店文案仅一句话、无教程无口碑；铅笔 ¥34.9 是 Quest 成熟产品的英文移植（1.71GB、仅 Space Pro）。国际差评高度收敛于**标定漂移**（UploadVR 实测 Pencil：纸或手柄被碰动「轮廓几乎无法重新对齐」；Sketchar 承认重启锚点重置；Stencil 2026-10 才加 Tag-Based Anchoring；Contour 迭代 20 版仍 2.8 分）与**图片导入摩擦**（Pencil 浏览器/USB 导图头疼；Sketchar 把自定义上传锁进 $79.99/年订阅，是 37% 一星的主因）。开源免费 + 代差标定 + GazeDrop 零摩擦投图是明确空位。
- **F=5 / E=5**：核心链路在仓内已有 MIT 原型——`examples/tracing-table`（包 `dev.spacepro.tracing`）已实现 Spatial SDK 6.3.4 `PlaneTrackingManager` 平面三角形 + `HMDTrackingProvider` 头部射线、三点（两角+一边）标定、复用 `spatial-measure` 的有界射线几何（边距 2cm–3m）、开口准星、透明 `AttachmentPanel` 固定矩形、300ms 头姿超时/1mm 锚点漂移失效清除、100×100mm 原创银杏 SVG 校准页，且有 JVM 几何测试与 Space Pro 后台设备测试；选图走 SAF/分享 Intent，无相机/网络/麦克风权限。产品化（独立仓 + 图库 pack + GazeDrop 接收 + 多窗 + 参赛包）约 **10–15 人日（2–3 周）**，12-19 可交付。
- **X=5**：MR 真实平面 + 头部准星/手柄/捏合本身就是眼手空间交互；Spatial Compose 多窗（图库、调整面板、临摹悬浮条）满足大赛多窗红线；**GazeDrop 投参考图是直击品类第二痛点的闭环**（手机/Mac 找图→头显临摹）；标定内核与 `spatial-measure`、PhotoSpace MR 相框共用；后续 HoloVoice 可做课程语音讲解/字幕。
- **L=5**：MVP 不需要任何 GPL/LGPL 库；OpenCV（Apache-2.0）/ZXing（Apache-2.0）/AprilTag（BSD-2）仅在标记重定位增强期引入；Spatial SDK 为 PICO 专有 EULA 依赖（不随仓再分发二进制），tracing-table 全部自有代码与素材为 MIT。
- **P=4**：论坛真实需求 + 官方 B 站宣发先例（Depthray 获 PICO-VR 官方视频）+ 大赛创新/创意赛道契合；变现走「开源核心 + 原创课程/线稿包」（Pencil 的 $4.99 DLC 与 4.5 分证明内容包模式成立，Sketchar 订阅墙是反面教材），墙绘职业用户（政企文化墙/乡村壁画订单）有专业素材付费潜力。
- **MVP 一句话**：建 `tracespace-xr` 产品仓，以 MIT tracing-table 标定/叠加内核为基线，做「GazeDrop/SAF 选图 → 三点+打印校准格标定纸面 → 缩放/旋转/透明度/线稿色/锁定 → 锚点恢复 → 10–20 张原创线稿库 → 多窗中英参赛包」，12-19 提交画板模式；墙绘曲面 warp 与学院课程列二期。

### 3.2 `focusspace` — FocusSpace 专注舱（4.65，第 2）

- **D=4**：PICO 端是**真空 + 劣质长尾**：14 个计时类关键词商店零相关命中，VRDB「Pomodoro」Quest 0 款（Vision Pro 有 16 款 $0.99 僵尸计时器矩阵）；中国区冥想/放松 10+ 款口碑极差——冥想VR（五悟）7 评推荐率 **14%**，三条 0.1h 一星均为「动不了/手柄消失/进不去」；好心情冥想 ¥39.9 7 评 57%（「全是全景视频，和介绍天差地别」）；宁静心屿 ¥11.9/2.13GB 被评「就是一张图」；华夏 VR 放松 17 评 65% 停更于 2023；**非同梵响 ¥3.9 的电子木鱼**仅 4 评但有 1 星「木鱼为什么拿不起来」与长 5 星求加音色/敲击优化/阿弥陀佛——电子木鱼在中文手机端是亿级 meme 品类，需求外溢明确。国际大盘验证品类：TRIPP **4.1/2330**（订阅）、Guided Meditation VR $9.99 3.9/266、ZenVR $39.99 4.8、Flowborne 4.6（生物反馈呼吸）。
- **G=5**：现有 PICO 冥想产品的核心交付（自然场景 + 引导）退化成「全景视频/一张贴图 + 首启即崩」，无一款把番茄钟、呼吸训练、可混响白噪音、打卡统计、木鱼计数做成原生空间常驻面板；付费 ¥3.9–39.9 且无退款信任。开源免费 + 面板常驻 + 高质量 CC0 声景是干净空位。
- **F=5 / E=5**：全部是标准 Android 能力（`AlarmManager`/通知、Media3/MediaPlayer 多轨混音、Room/DataStore、Compose + Spatial Subwindow、`Vibrator`/HyperSense 触觉），无 XR 渲染或 AI 不确定性；Spatial Compose 面板模式在 WordSpace SPEC 基线与 `spatial-compose-kotlin` 示例中已验证（60dp 热区、侧窗、持久化、减少透明度无障碍）。MVP（番茄/自定义时长 + 箱式/4-7-8 呼吸动画 + 3–4 条 CC0 循环声景 + 木鱼敲击计数/光效/功德 + 当日统计 + 常驻副窗 + 中英）**1–2 周**。
- **X=4**：常驻多窗计时面板可与其他应用并存（正是 Petricore 面板 bundle 与大赛「多窗口基本要求」鼓励的形态）；木鱼的手柄/捏合敲击 + 触觉是明确手部交互；可接 HoloVoice/系统 TTS 做呼吸引导语音、GazeDrop 投递自定义音轨；但眼动不是核心、与 NetSight 无联动，故 X=4。
- **L=5**：Media3（Apache-2.0）、Oboe（Apache-2.0，如需低延迟）、AndroidX 全宽松；音轨必须取自 W10 资产库已核许可的 CC0（ambientCG/Kenney 等）或自录/合成；Noice（GPL-3.0）只参考混音交互不拷代码。
- **P=4**：健康/无障碍是大赛评分取向与商店常青品类；电子木鱼 + 呼吸的短视频传播性强（B 站/抖音自然流量）；TRIPP 证明冥想订阅市场存在，我们以开源建立声誉后可做「原创声景/课程包」或赞助，不锁核心功能。
- **MVP 一句话**：独立 `focusspace-xr`，用统一 SpacePanel 壳交付「番茄钟 + 呼吸引导 + 多轨 CC0 白噪 + 木鱼计数 + 打卡统计」的常驻空间面板，15 天内出可参赛、可上 Vibe Lab 的 S 级作品。

### 3.3 `spatialfiles` — SpatialFiles 原生空间文件柜（4.25，第 3）

- **D=4**：直接对标 AnExplorer 跨店体量可观：Google Play 免费版 **3.7/7.82K 评论、500 万+ 下载**（含广告+IAP），独立 Pro 包 $29.99；Meta VR 版 VRDB **3.5/217 评、1 星占 29.5%**；SideQuest 47,270 下载；但 PICO 中国区免费版仅 8 评（推荐率 63%）、Pro 仅 1 条 2 星。更关键的是**文件/NAS 能力是整个播放器品类的头号共性痛点**：Depthray 110 条评论中 SMB/NAS 主题 18 条（「NAS 不支持内网自动搜索识别，需要填写一堆东西且没备注指导」「键盘不能输入中文」），4XVR 1680 评分、MOON 3153 评、NEX 46 评的差评簇全部含 SMB/WebDAV/USB/密码保存；SpatialFiles 作为矩阵枢纽服务的是这数万评论的共同需求。
- **G=5**：PICO 版 AnExplorer 被截图与评论证实是**普通 2D 平板窗口**（商店 `feature_mixed_reality/hand_tracking/motion_capture` 全 false，官网自承「runs as a 2D panel in VR space」）；中文机翻灾难（「exit 翻译成软件的出口」、可用空间译成「自由的」、SMB 地址出现全角句点 `192。168。1。445`）；有 1 星「不能删除文件和修改文件名」（分区存储授权流程缺陷）；Pro ¥99.9（锚定原价 ¥198.9，促销 2026-12-02→12-21 恰好覆盖大赛窗口）挂 Early Access 且是同批 7 个付费工具中**唯一 `can_refund=false`**；Quest 版近期 SMB 共享状态 bug 未修、exFAT 不支持。开源原生空间文件柜 + NAS 零门槛向导 + 专业中英本地化的空位证据充分。
- **F=4**：积木全部成熟且许可干净——SAF/`DocumentsContract` + `UsbManager`、smbj（Apache-2.0）SMB2/3、OkHttp（Apache）WebDAV、Apache Commons Net（Apache）FTP、mwiede/jsch（BSD）/MINA SSHD（Apache）SFTP、zip4j + Commons Compress（Apache）、junrar（UnRAR 提取许可）、libaums（Apache）FAT USB、Coil（Apache）、PdfRenderer/PDFBox-Android（Apache）、NanoHTTPD（BSD-3）Device Connect、libsu（Apache）。扣分项是 PICO OS 6（Android 16）全文件访问授权闭环、exFAT/NTFS/读卡器真机矩阵、大目录分页性能与空间多窗交互需要实打实的真机工程。
- **E=3**：大赛精简切片（Spatial Compose 单/双面板 + SAF 本地 + 基础增删改查 + ZIP/图片/PDF 预览 + smbj 手动连接中文表单 + GazeDrop 打开 + 中英 + 参赛包）约 **10–15 人日，15 天可交**；但对标 AnExplorer 免费版全部 advertised 能力的商店级 MVP（P0 十项含 USB/FTP/SFTP/HTTP Connect/权限闭环）需 **25–35 人日（4–6 周）**，「better than ¥99.9 Pro」完整版 70–110 人日。故 12-19 只交切片，完整产品排 Devpost（2027-02-01）与 Vibe Lab。
- **X=5**：这是矩阵的**文件枢纽**：GazeDrop 收件箱文件（`Downloads/GazeDrop`）直接在 SpatialFiles 浏览/打开；NAS 连接向导与诊断复用 `netsight-mr` 已有的 mDNS/SSDP/WS-Discovery/端口探测/错误码能力（Go bridge + Kotlin）；视频/立体片通过 `content://` 交给 OpenStereoPlayer、图片交给 PhotoSpace/TraceSpace；原生双栏/拖拽/多窗（浏览+预览+传输）是 2D 管理器做不到的空间价值；手柄射线 + 物理键盘 + 中文 IME 全通道。
- **L=5**：可选依赖面可做到 100% 宽松（见上）；DLNA 若需要优先自研 SSDP/SOAP 或选 Cling 2.x CDDL 路径作独立模块；**不碰 Termux/JediTerm**（终端列在 SpatialTerm 另案）；Apache 上游 `1hakr/AnExplorer` 仅作架构参考（其公开代码冻结在 2018 年 v4.0.0，6.x 现代能力不在开源仓），fork 须保留 LICENSE/NOTICE 并改名。
- **P=4**：作为开源空间工具矩阵的枢纽与 pico-kit 生态样板，声誉与开发者采用价值高；直接付费变现弱（手机文件管理器免费/广告/Pro $29.9 格局已定），但它显著放大 GazeDrop/NetSight 与整个矩阵的留存，且大赛「功能设计/完成度」评分受益。
- **MVP 一句话**：建 `spatialfiles-xr`，先交「空间双栏文件柜 + SAF/USB + smbj 中文手动连接 + 压缩/图片/PDF 预览 + GazeDrop 收件打开」的 12-19 切片，赛后补 NAS 自动发现/NetSight 诊断向导、WebDAV/FTP/SFTP 与 HTTP 传文件服务，冲 2-01 全球赛区。

### 3.4 `photospace` — PhotoSpace 空间相框/3D 相册（4.20，第 4）

- **D=3**：国区直接对标「空间西洋镜」（免费，`Eis4TY/XR-Stereoscopic-Viewer` MIT/228★ Unity 版）25 评推荐率 88%，差评极具体：全量渲染导致多图黑影/卡顿、VIVO X100U 空间视频打不开、mov 不识别、非 3D 图被强制转 3D、背景尺度失调、无样图、闪退、重复缩略图、求 MR 彩透相框。国际相邻市场：Vision Pro 的 Spatial Media Toolkit 免费+IAP **4.58/166**（端上深度转空间照片）、Steam VR Photo Viewer $14.99 仅 65%、Witoo 免费 66%；Quest 商店照片查看器近乎 0 款。空间照片/空间视频随 iPhone 15 Pro、安卓空间视频手机普及，需求处于上升期但 PICO 现有评分体量小。
- **G=4**：免费竞品完成度粗糙且无原生 Spatial Compose 相册/相框；我们的 `stereo-viewer` 已验证端侧 MiDaS 深度 + DIBR，可直接做「2D 照片一键转立体 + SBS/JPS/MPO 识别 + 按文件记忆眼序/瞳距/强度 + MR 锚定相框」，代差明确；扣分因品类付费意愿未被 PICO 市场验证（对标品免费）。
- **F=5 / E=5**：`examples/stereo-viewer`（MIT，「视差放映室」）已在 Space Pro 后台测试通过本地解码、MiDaS Small 256 FP16 推理（模型脚本固定版本+SHA-256）、DIBR 重投影/遮挡补洞、`StereoImage(..., SideBySide)` 系统分眼输出、眼序交换与强度调节，并有 JVM/设备测试；PhotoSpace 主要是相册懒加载/缓存、格式识别、轮播与 MR 相框锚定（复用 tracing-table 标定/锚点代码），MVP **1–2 周**。
- **X=4**：MR 常驻相框（锚定真实墙面/桌面）+ 相册库/调整多窗是强空间价值；GazeDrop 本就是照片投送主通道（其 README 核心场景即照片互传 + SHA-256 校验）；注视/捏合翻页可做；二期接 SMB/WebDAV 相册时联动 NetSight；与 OpenStereoPlayer v0.2 共用深度管线。眼手深度交互不如 TraceSpace/WordSpace 核心，故 4。
- **L=5**：自有示例 MIT + MiDaS 代码/权重 MIT + Coil/AndroidX Apache；内置样图为公共领域（NPS）与原创片段。
- **P=3**：视觉演示效果最适合参赛截图/视频与官方传播，是 kit 能力的旗舰橱窗；但直接变现弱（品类免费），主要价值在声誉、GazeDrop 拉新与为播放器 AI 管线铺路。
- **MVP 一句话**：把 stereo-viewer 的深度/立体内核产品化为「GazeDrop/SAF 收图 → SBS/JPS/MPO/普通图识别 → 眼序/强度按文件记忆 → MR 相框锚定 + 相册懒加载轮播 → 中英」的 PhotoSpace，1–2 周可出参赛切片。

### 3.5 `wordspace` — WordSpace 空间单词卡（4.05，第 5，**在建**）

- 对标 VR 单词斩（`7340942965126447123`，清辉软件，买断 ¥59.9，41 评 78%，**2025-02-23 起约 10 个月停更**）：差评集中在无内置词库/必须手动导歌式导入且可能玩不了、光剑判定 miss、题目闪过太快、无间隔重复、换系统版本无法运行。
- 现状（本机核对）：`~/Developer/Personal/wordspace-xr` 已有 `docs/SPEC.md` v1.0（2026-12-04，状态「实现基线」），包名 `io.github.boulea7.wordspace`、声明 Apache-2.0、目标 12-19；SPEC 已锁定 3 个内置词库 520 张完整卡片、SM-2 + Anki 学习步、ReviewLog、系统离线 TTS、CSV/TSV/Anki 导入、主窗学习+第二窗统计、注视高亮+捏合为主/手柄键盘等价、无网络/无权限/无采集；W27 看板记录 SM-2 核心+单测与 ECDICT（MIT）词库已在推进。
- 评分：D=3（直接对标仅 41 评，但语言学习常青 + Meta Panel Bundle 的 Wordquest 验证面板背词形态）；G=4（停更 + 学习内核缺失 + ¥59.9，SPEC 对策逐条命中）；F=5、L=5（TTS/SM-2/Compose 无硬风险，ECDICT MIT）；E=4（已开工且规格冻结，剩余空间界面/导入/资产/长测在 15 天内仍紧，故不给 5）；X=4（眼手主交互 + 双窗统计 + GazeDrop 投递 CSV/词表；HoloVoice 发音/字幕为可选增强）；P=3（大赛学习/创意赛道适配、开源声誉好，但免费背词 App 极多、直接变现弱）。
- **处置**：不重新排序立项，按 SPEC 完成 MVP + 30 分钟 soak + 参赛包；它是 12-19 确定性最高的条目。

### 3.6 `openstereo-v01` — OpenStereoPlayer v0.1 全源立体片播放器（4.05，第 6，战略旗舰）

- **D=5（全场最高之一）**：需求语料为所有候选之最——4XVR 中国 1680 评（84%，1–2 星 265 条）+ Quest 1668 评；MOON 中国 3153 评（88%）+ Quest 1994 + Steam 270；Skybox Quest 4905 评/935 评论；Depthray 中国 114 评全量 110 条评论已逐条主题化 + Meta 106 评 + 官方 B 站视频 5745 播放/48 评；NEX 中国 46 + Quest 410；Thru3D 222 评且 2026-12-02 仍在更新；DeoVR 两代 Quest 版 1705+158 评、评分崩到 2.6/3.1。差评主题跨五家高度收敛（NAS 引导/中文输入、USB/NTFS、眼序/曲率、进度命中、设置持久化、高码率崩溃、字幕、IAP 不退）。
- **G=4**：空位真实但不是无人区——Depthray（4.4–4.5、100% 评论回复、5 周迭代 6 版）、MOON（画质口碑最佳）、4XVR（功能最广）都是高质量付费品；我们的代差在**开源免费信任、NAS 零门槛向导 + NetSight 诊断、中文引导、差评验收级打磨、矩阵联动与公开基准**，而非播放/AI 算法本身；DeoVR 转型内容平台导致的口碑崩塌（37%/51% 一星）与 Skybox 无 PICO 官方版留下信任/可得性空位。
- **F=4**：v0.1 不做 AI，全部链路有 Apache/MIT 积木与 PICO 官方 Apache-2.0 SpatialVideo 样例：Media3（Apache）硬解 H.264/HEVC/VP9/AV1 + 字幕；SBS/OU/180/360 用 `VideoMaterial` 布局或自研 OpenXR stereo layer；smbj + OkHttp WebDAV + jUPnP/Cling(CDDL) DLNA + Jellyfin/Emby/Plex 公开 HTTP API；libass（ISC）ASS；FFmpeg LGPL 动态库兜底 AC-3/DTS/TrueHD/PGS。风险在 SM8850P 真机格式/HDR/杜比视界矩阵、音频焦点、VR 交互与 30 分钟稳定，均为工程验证而非技术未知。
- **E=2**：完整 v0.1（全源 + 字幕 + 3–5 影院 + 打磨 + 真机矩阵）调研估算 **6–10 周（1–2 人）**，12-19 前只能交付 Slice-0（本地现成立体片，2–3 周；stereo-viewer 已证明 SBS 合成与深度原型，但缺播放内核/控制/源/多窗壳）。所有专项报告一致建议播放器走 **2027-02-01 全球 Devpost（$50k 奖池、模拟器可评审）+ Vibe Lab/Early Access 长期迭代**，不承诺 12-19 完整 MVP。
- **X=5**：矩阵联动最全——GazeDrop 投影片/字幕（Depthray 的 `content://` MP4/JPEG 匹配已真机验证，我们可做文档化 URI 协议）、NetSight 诊断内置进 NAS 向导（头号差评闭环）、HoloVoice 端侧字幕/翻译做实时听译（Thru3D 把字幕听译当 ¥19.9 卖点但有音效故障差评）；多窗媒体库+播放+控制；眼动注视指针/手势在 Depthray 已验证。
- **L=4**：主仓可保持 Apache-2.0；但全格式覆盖大概率引入 LGPL 的 FFmpeg/libVLC 与 CDDL/LGPL 的 DLNA/SMB1 库，需独立模块、NOTICE、源码提供与可替换声明（Depthray 自身以 LGPL `libffmpegJNI.so` + About 源码声明是合规范式）；不使用任何 GPL 代码与 CC-NC 权重。
- **P=5**：这是「以 Depthray 为首」的战略旗舰（BOARD 下一批明确方向）：首个干净许可的 Apache-2.0 全功能 PICO 开源播放器有成为品类开源基线的潜力，可获 PICO 官方流量/Developer Program 支持、Devpost 大奖与 GitHub 社区；长期变现走赞助/素材包/可选托管，规避 IAP 不退信任陷阱。
- **MVP 一句话**：12 月下旬启动 Slice-0（Media3 + Spatial SBS/OU/180/360 + 眼序按文件记忆 + SAF/USB + 基础控制 + 1 个原创影院 + 多窗 soak），2 月 1 日前扩成 v0.1（SMB/WebDAV/DLNA/Jellyfin + 字幕 + NAS 向导/NetSight + GazeDrop/HoloVoice 钩子）提交 Devpost 并上 Vibe Lab。

### 3.7 `fitcounter` — FitCounter 开源运动计数/记录（3.85，第 7）

- **D=3**：健身品类在 PICO 中国是评分最大的品类之一（多合一运动 ¥79.9 6111 评 86%、莱美 BODYCOMBAT ¥99.9 1514 评 86%、超燃一刻免费+订阅 2588 评 91%），但这些是**课程内容游戏**而非计数器；2026 下半年超燃一刻出现大面积「打不开/加载死循环」、自动续费与「方向锁定付费」丑闻，莱美差评主体是更新后闪退/判定回退/无腿追/语音不可关；纯计数付费品无成功先例（Quest YUR World 免费仅 3.0/21 评）。需求信号是品类级 + 计数/记录痛点（次数、力度、卡路里口径、历史、BLE 心率），独立计数器的直接需求未被验证，故 D=3。
- **G=4**：头部课程 App 的计数判定与数据记录普遍粗糙、订阅信任崩塌；开源、无账号、数据可导出的计数/打卡模块是明确空位，且可作为矩阵与未来健身课程的底层。
- **F=4 / E=4**：`SensorManager` 加速度/陀螺仪 + 控制器位姿幅值周期检测、BLE HR GATT 0x180D、Health Connect、MET 公式、Room 历史均为公开 API/成熟参考（OpenTracks Apache-2.0）；MVP（动作模板/自动计数/组数/卡路里/历史打卡/常驻面板实时/BLE 心率）**2–4 周**；腿追/Motion Tracker 与动作质量评估列二期且需真机硬件闸门。
- **X=4**：运动中常驻多窗计数面板（配合 PICO 多窗）、手柄/手部运动即输入、HoloVoice 可做语音报数/鼓励、GazeDrop 导出记录；与 NetSight 无关。
- **L=5 / P=3**：全宽松栈；变现弱但大赛健康/无障碍赛道与矩阵模块价值明确。
- **MVP 一句话**：做「选动作模板 → 手柄/加速度自动计数 + 组数/休息 → MET 卡路里与历史曲线 → 常驻空间面板 + BLE 心率」的开源 FitCounter，先服务自有健身/Neon 场景与参赛。

### 3.8 `spatial-puzzle` — SpatialPuzzle 轻量空间面板拼图（3.85，第 8）

- **D=3**：品类需求被 Puzzling Places 强力验证（中国 ¥49.9 + 20+ DLC、1520 评 91%；Quest $14.99、VRDB **4.8/1510**、DICE 提名、全平台含 PICO），但它是摄影测量模型 + 持续内容的成熟官方移植，**不正面复刻**；轻量侧证据：魔法拼图 Demo（免费 189 评 99%，仅 2 个模型 15/35 片，差评=封面卡死/拼接误合并/需双手旋转/内容少）、梦幻拼图 ¥15.9（1 条家长好评）、Meta 官方 Panel Puzzle Bundle（Solitaire/Minesweeper/Wordquest）被移植为 PICO 三款 Space Pro 独占面板游戏（扫雷/麻将/纸牌各 ¥17.9、8 语言、**全 0 评分**），证明「可与其他应用同时开启」的面板玩法有官方背书但国区供给粗糙。
- **G=3**：轻量拼图的差评（崩溃、误合并、双手旋转、内容薄）可被开源打磨解决，但 Puzzling Places 把 3D 扫描拼图的品质门槛拉得很高，我们只做原创 2D 图片切分/轻 3D，空位是「干净、免费、可自定义图片的多窗面板拼图」而非品类替代。
- **F=5 / E=4**：Compose 面板 + 图片切片 + 拖拽/捏合拼合 S–M（2–4 周）；3D 拼块可用 Filament（Apache）二期；与 PhotoSpace/FocusSpace 共用 SpacePanel 壳。
- **X=4 / L=5 / P=3**：多窗面板 + 手部捏合拼块 + GazeDrop 投递自定义拼图图片（与 PhotoSpace 协同）；素材全部原创/CC0；家庭/亲子与大赛游戏赛道有传播潜力，直接变现弱。
- **MVP 一句话**：做「选原创/ GazeDrop 图片 → 3×3/4×4 切片 → 空间面板拖拽/捏合拼合 + 吸附 + 计时/步数 + 多窗」的开源面板拼图，15 天可出 S 级切片。

### 3.9 `neon-coaster` — Neon Coaster 舒适参赛版（3.80，第 9，**已有项目**）

- 对标高空冒险（新瞳科技，买断 ¥24.9，146 评 76%，**2025-06 后长期停更**）：差评即需求文档——不支持摇杆/瞬移只能现实走动、小空间触发安全边界「走不到木板」、内容仅三模式且粗糙、木板位置/长度不可调、贴图糊/眩晕。
- 本机核对 `~/Developer/Personal/neon-coaster-xr`：**MIT 许可、三路线 WebXR**（雨线城 Rainline City、魔导城堡 Arcane Castle、潮汐邮路 598 米）、能量守恒样条物理、防晕暗角 Comfort Vignette、MR 透视座舱（0.96× 车速）、中英双语、PX-R1001 图标、Android 16 16KB 对齐、CI 与 `docs/CONTEST_SUBMISSION_KIT.md`，已具备参赛包形态；MASTER_BACKLOG T47–T50 记录商标扫净（2077/Night City/QuickHack/Netrunner/Arcane/Hogwarts/Lumos 等 IP 词）、画质升级、排行榜/三档舒适/震动、真机 90fps/SSQ/30 分钟验收。
- 评分：D=3（对标体量小且停更，但过山车/舒适移动是 VR 常青品类）；G=3（高空冒险的痛点 Neon 已大部分覆盖，剩余是打磨与验收）；F=5、E=5（代码与参赛包已存在，T47 扫净 + 验收即可提交，是 12-19 确定性最高的游戏条目）；X=3（全屏沉浸游戏为主，设置/计分副窗可满足多窗；与 GazeDrop/HoloVoice/NetSight 联动弱）；L=4（代码 MIT、three.js MIT，但 3D 素材/名称的商标与资产许可需 T47 式扫净后才稳）；P=3（大赛游戏赛道 + 过山车视频传播；开源免费直接变现弱）。
- **处置**：不作为新克隆开发任务，列为**并行既有参赛条目**；T47 商标/IP 扫净与 Release 重建是公开提交的硬前置（其教训直接写入第 5 节禁用清单）。

### 3.10 `openstereo-ai` — OpenStereoPlayer v0.2 端侧实时 2D→3D（3.60，第 10，长期）

- **D=5**：AI 2D→3D 已是品类标配卖点（Depthray 核心、4XVR v2.1.4 首条更新「增加 AI 3D 功能」、NEX Quest v1.8「Instant 3D」+ 浏览器视频实时转换、Thru3D 以 ¥19.9 主打转换），评论中 3D 质量主题 31/110 条。
- **G=3**：质量标杆已立（Depthray 转换口碑高于 ¥19.9 一档、单人 5 周密集迭代），开源侧最直接的 immivio 是 GPL-3.0 且仅 8★；我们的机会是干净许可 + 公开 SM8850P 基准 + 与 v0.1 播放器一体，但画质追平需要大量主观调优，gap 不如 v0.1 的体验/信任空位大。
- **F=3 / E=1**：路径已被验证但有真实不确定性——ZipDepth（MIT，6.1M 参数，ECCV 2026，手机端实时）或 Depth Anything V2 Small（Apache-2.0，24.8M）经 LiteRT/NNAPI/GPU 先跑通；QNN 量化参考只有 SM8350（`meh301/ZipDepth-Quantized-Qualcomm-QNN-SM8350`，0BSD 代码 + 高通专有运行时），**SM8850P NPU 工具链/量化精度/热稳不能外推**；仓内 stereo-viewer 仅做到 MiDaS Small 256、视频 640px、过慢丢帧的演示级。完整实时（720p/1080p、30–60fps、时序稳定/遮挡填充/强度曲率调节、长片热稳）估算 **3–6 月（2 人）**，技术验证切片 4–8 周；12-19 窗口 E=1。
- **X=5 / L=5 / P=5**：与 v0.1 同样的矩阵联动与旗舰潜力；坚持 ZipDepth/DA-Small + LiteRT/NNAPI 可保持全宽松（**严禁 DA-V2 Base/Large/Giant 的 CC-BY-NC-4.0 权重**）。
- **MVP 一句话**：v0.1 上线后启动「ZipDepth TFLite GPU + 基础 DIBR warp + 固定强度，480p/30fps 目标 + 帧率/功耗/热基准」的 alpha 切片，再投入时序/遮挡与 NPU 优化。

### 3.11 `spatialterm` — SpatialTerm 空间终端/SSH（3.50，第 11）

- 对标「空间术语」（小宇杂货铺 `tech.wangyu`，免费，`770304708263920512`，v1.11/140MB，2026-11-12，0 评，宣称多终端/远程服务器/本地 Termux CLI）——免费且新、无口碑；终端是本 kit 受众（开发者）的强需求，Termux 66k★ 证明 Android 终端生态体量，但 VR 内终端是小众。
- 积木：终端视图用 **jackpal/Android-Terminal-Emulator（Apache-2.0；Termux 的 terminal-view 即源自它）**，不要拷 Termux 应用本体（GPL-3.0）；SSH 用 Apache MINA SSHD（Apache-2.0）或 mwiede/jsch（BSD）；密钥 Android Keystore；多 Spatial 窗口每窗一会话/日志/拓扑；连接诊断复用 NetSight；与 `spacepro` CLI 设备工作流呼应。注意旧文档「JediTerm 是 Apache-2.0」的说法有误——`JetBrains/jediterm` 实为 **LGPL-3.0**，若用须履行 LGPL 义务。
- 评分 D=3/G=3/F=4/E=3（M 4–6 周，单窗 SSH 切片 2–3 周）/X=4（多会话窗是核心价值 + NetSight/kit 联动）/L=5（选定 Apache 栈）/P=3（开发者声誉与 kit 生态，几乎无直接收入；公开仓库不得写任何个人主机/机器信息）。
- **MVP 一句话**：Apache 终端视图 + SSH 客户端 + 空间多窗会话 + Keystore 密钥 + 中文物理键盘，先服务 kit 开发者自己的头显运维场景。

### 3.12 `musicspace` — MusicSpace MIDI 空间琴键练习（3.40，第 12）

- 需求/口碑：PianoVision（ZarApps，Quest `5271074762922599`）官网自称 400+ 评 4.7，VRDB 聚合仅 **3.1/1.3K Mixed**（Basic $9.99 买断 / Plus $9.99 月或 $99.99 年；手追/MIDI 校准/订阅墙是翻车点，史低 $2.99）；国区 Museverse 缪斯宇宙 ¥52.9（`7677189287770587189`，v0.1.3/214MB，仅 Space Pro，0 评，36 节太鼓+12 节马林巴、手势+手柄、中英语音老师，是最正规的新品但无钢琴教学）；Paradiddle ¥36.9（`3049`，96 评 72%，**停更于 2022-06**，差评「付费却是 Demo/教程不完整/自定义歌须放固定目录」）；超弦乐队 ¥49.9 140 评 88%（判定像打地鼠/联机问题）；Unplugged ¥68.9+DLC 8 评；Virtuoso ¥50.9 10 评；蘑菇音乐 130 评 75%；HyperSpace Music ¥72.9 仅 1 条 1 星痛骂。
- 可行性/许可：`android.media.midi` + USB host、Oboe（Apache）低延迟音频、空间键盘 Compose/3D；合成可用 FluidSynth（**LGPL-2.1** 动态库 + 合规）或自研轻合成，SF2 音色库必须逐个核许可（优先 CC0/MIT 音色）；PianoBooster 代码 GPL-3.0 仅参考、其 CC-BY 音乐可署名使用；Moonrider（MIT）节奏框架可参考。MVP（MIDI 键盘/虚拟键 + 落键提示 + 练习模式 + 录音回放）**3–5 周**；自适应教学/真钢琴 MR 标定/万曲库/多人是 L。
- 评分 D=3/G=4/F=3（音频延迟 + MIDI 兼容 + 音色许可 + 手追校准有工程风险）/E=3/X=4（手势虚拟键 + 多窗谱面 + GazeDrop 导入 MIDI）/L=4（一个 LGPL 音频库 + 音色审计）/P=3（ niche 声誉；流行曲库有版权红线，只能做公版/CC 内容）。
- **MVP 一句话**：做「USB/蓝牙 MIDI 键盘 + 空间落键键盘 + 公版练习曲 + 错音统计 + 多窗谱面」的开放练习器，不碰版权曲库与课程内容生产。

### 3.13 `spacemeasure` — SpaceMeasure 量房/网格导出（3.20，第 13）

- 对标 AirScan 空间扫描（Laan Labs，`7708851462521208885`，免费，v1.0/40.8MB，2026-11-26，**0 评**）：记录照片/深度/头姿生成带尺寸平面图，导出 SVG/DXF/PDF/GLB/PLY 与高斯泼溅——成熟 AR 团队的免费能力商品化，直接收费空间不存在。
- 自有 `examples/spatial-measure`（点尺 Point Ruler，MIT）已实现头部前向射线与 `PlaneTrackingManager` 索引三角形求交、两点欧氏测距（上限 12m、厘米取整、米/厘米切换、300ms 姿态超时拒绝、中英、JVM/设备测试）。产品化增量：网格浏览、重力平面投影生成房间轮廓、DXF/SVG/GLB 导出、与 TraceSpace 墙绘模式共用真实 cm 标定。
- 评分 D=2（对标 0 评且免费）/G=2（免费强竞品，开源差异化仅在许可与矩阵）/F=4/E=4（测距切片已在，导出 2–3 周；完整户型 M–L）/X=4（头部瞄准眼手 + 多窗 + GazeDrop 分享 DXF/SVG + TraceSpace 内核）/L=5/P=2（作品集/大赛创新分/墙绘专业配套，无直接收入）。
- **建议**：不单独立项排期，作为 TraceSpace 墙绘模式的「真实尺寸标定 + 位置报告导出」模块与 kit 示例的产品化延伸。

### 3.14 `slidespace` — SlideSpace 空间课件播放器（3.05，第 14）

- 对标 XR-PPT Player（希夷微象，`7420155484159721512`，免费，15 评 93%，但 **2025-02 后停更**且绑定其 XR 资源平台；支持 PPT/3D-PPT/全景/模型剖面爆炸）。需求真实但小众（商务/教育路演），且我们自己的大赛路演与矩阵演示是直接用户。
- 技术：PDF 走系统 `PdfRenderer`/PDFBox-Android（Apache）；PPTX 用 Apache POI（Apache，但 Android 体积/方法数与保真度需验证，稳妥路线是宿主端 LibreOffice 转 PDF——LibreOffice 为 MPL/LGPL 外部进程，不捆绑进 APK）；glTF/GLB 用 Filament（Apache）或 Spatial 材质；演讲者备注、激光聚光灯、翻页；**HoloVoice 离线双语字幕/翻译是独有差异化**（转写独立副窗模式已在 HoloVoice 落地）；GazeDrop 接收 PPTX/PDF/模型。
- 评分 D=2（直接对标仅 15 评）/G=3/F=3（PPTX 保真与 POI-Android 是主要不确定性）/E=2（M–L 6–10 周；PDF-only 切片 2–3 周）/X=5（HoloVoice 联动为承重特性 + 多窗演讲者视图 + 眼手激光）/L=5/P=3（路演载体与商务声誉；对外提交材料须先过雇主 COI/脱敏与 OpenLark 合规边界）。
- **MVP 一句话**：先做「GazeDrop/本地打开 PDF + 空间幻灯片 + 激光/备注 + HoloVoice 实时字幕」的路演版，PPTX 转换与 3D 模型爆炸列二期。

### 3.15 `openstreetview` — OpenStreetView 开放数据街景（3.00，第 15）

- 对标漫步地球（kree，¥21.9 促销/原价 ¥39.9，`7591715194045464626`，47 评 79%，v1.4.9 2026-11-26）：本质静态全景图，差评=加载卡 42/62/81/97%、走约 10 张后失败需重启、箭头行走与随机切图冲突、**视角比例失调「人吊在半空」**、闪退、退款入口找不到；免费的中国街景漫游（FFSky，`7698584823488774144`，18 评 83%）直连百度/腾讯街景 + 历史时间轴，但差评=城市少/打不开/数据老旧（部分 2017）/百科张冠李戴，且商业街景 API 费用高（用户称年接入 10w+，未证实）。
- 合规数据源：Mapillary 影像 **CC-BY-SA**（署名 + 相同方式共享义务）、KartaView **ODbL**、Wikimedia Commons 逐图核许可、用户自拍 360；渲染用 Spatial VideoMaterial equirect / Media3 全景 + Spatial Mesh 地面吸附与 1.6m 眼高校正（直接修「人吊半空」）+ 瓦片缓存。
- 评分 D=3/G=3/F=3（渲染不难，数据管线/授权/中国覆盖是硬约束）/E=3（「我的全景相册 + 开放数据 demo」切片 2–3 周可参赛；真实连续街景 M）/X=3/L=3（数据许可带来署名/SA 义务；代码可 Apache）/P=3（全球赛区 AI/移植/旅游专项与 Mapillary/Kandao 合作潜力，但数据成本与覆盖决定商业慢）。
- **MVP 一句话**：先做眼高/地面对齐正确的「个人 360 全景相册 + Mapillary 开放数据 demo + 瓦片渐进加载」参赛，不做百度/腾讯未授权直连。

---

## 4. 推荐构建顺序（结合赛程、在途状态与泳道边界）

赛程硬约束（[`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md)）：中国区提交 **2026-12-19 09:00 UTC+8** 截止，Space Pro 真机测期 12-04–12-18，多窗口是基本要求、须过 30 分钟无崩溃、开源/可二次开发加分；全球 Devpost 赛区 **2027-02-01 12:00 PT** 截止、官方模拟器 + `pico-cli` 可评审、$50k 奖池。今天距中国区截止 15 天。

### 第一波：12-19 中国区冲刺（按优先级）

| 序 | 作品 | 依据分 | 动作与范围 | 负责/边界 |
| --- | --- | --- | --- | --- |
| 0 | **WordSpace** | 4.05（在建） | 按 `wordspace-xr/docs/SPEC.md` v1.0 完成空间界面/导入/设置，跑通单测、`spatial-lint`、30 分钟 soak、R1001 图标与参赛包；带 `【PICO Space Program 参赛作品】` 前缀提 Vibe Lab | W27 已在 Claude 泳道，继续 |
| 1 | **TraceSpace**（头号新启动） | **4.75** | 新建产品仓 `~/Developer/Personal/tracespace-xr`（Apache-2.0/MIT）；以 MIT `examples/tracing-table` + `spatial-measure/Geometry.kt` 为标定/几何基线（vendoring 并保留 LICENSE/NOTICE）；冻结 MVP：SAF + GazeDrop 选图、三点/打印校准标定、变换/透明度/线稿色/锁定、锚点保存与失效提示、10–20 张原创/CC0 线稿、图库+调整双窗、中英、soak 与参赛包；同步写 W30 后续 SPEC | Claude 泳道新仓；**不直接改 Codex 主工作树的 `examples/tracing-table`**（BOARD 分工），通过复制 MIT 代码 + 后续同步上游修复协作 |
| 2 | **FocusSpace**（并行扇出） | **4.65** | 新建 `focusspace-xr`；复用 WordSpace 已验证的 Spatial Compose 壳模式（SpatialTokens/Subwindow/持久化/无障碍）；MVP = 番茄钟 + 箱式/4-7-8 呼吸 + 3–4 条 CC0 声景 + 木鱼敲击/触觉/计数 + Room 统计 + 常驻副窗 + 中英；音轨从 `pico-asset-library` 取已核许可素材 | 可由 haiku 子代理按 SPEC 扇出实现，sonnet 关键评审 |
| 3 | **Neon Coaster**（既有条目） | 3.80 | 不新开发；完成 T47 商标/IP 全仓扫净（含历史 Release 与旧链接处置）、重建 bundle/APK/物料、T49 三档舒适/震动与 T50 真机 90fps/SSQ/30 分钟验收后，用现成 `CONTEST_SUBMISSION_KIT.md` 提交 | `neon-coaster-xr` 既有线，按 MASTER_BACKLOG T47–T50 |
| 4（可选） | **PhotoSpace 切片** | 4.20 | 若第一波人力有余：以 MIT `stereo-viewer` 为内核做相册 + SBS/JPS 识别 + MR 相框 + GazeDrop 收图的精简参赛版；同样走新产品仓 vendoring，不改 Codex 示例树 | 备选；优先级低于 TraceSpace/FocusSpace 打磨 |

> 组合策略：WordSpace（学习）+ TraceSpace（MR 工具/创意）+ FocusSpace（健康/面板）+ Neon Coaster（游戏）覆盖大赛不同赛道与六维评分；四个条目共用 pico-kit 的图标/打包/soak/zero-leak 工具链与 Spatial Compose 面板规范，形成「矩阵化、开源、互相导流」的参赛包，而非四个孤立玩具。

### 第二波：12-20 – 2027-02-01 全球 Devpost + Vibe Lab/Early Access

5. **SpatialFiles（第 3 名，4.25）**：把 12-19 切片扩成商店级 P0——USB/权限真机闭环、WebDAV/FTP/SFTP、Device Connect 二维码网页传文件、ZIP/图片/PDF 预览；**NAS 自动发现（mDNS/WS-Discovery）+ 品牌图文向导 + 复用 NetSight 诊断的中文错误建议**作为主打差异；GazeDrop 收件箱深度集成。目标 Devpost Android Track（Kotlin Spatial）与 Vibe Lab 首发。
6. **OpenStereoPlayer v0.1（第 6 名，4.05，战略旗舰）**：12 月下旬即可由独立代理启动 Slice-0（不依赖第一波人力）；1 月完成 Media3 全布局播放 + smbj/WebDAV/DLNA/Jellyfin + 字幕 + 2–3 个原创影院 + 控制栏打磨 + GazeDrop/NetSight/HoloVoice 钩子；2-01 前提交 Devpost（模拟器评审路径用 pico-cli），随后 Vibe Lab → Early Access；把 Depthray/4XVR 差评清单转成回归验收用例与公开 issue 模板。
7. **PhotoSpace / FocusSpace 超越版**：按 12-19 后商店/评论反馈迭代（PhotoSpace 加 SMB 相册与端侧 2D→3D；FocusSpace 加声景包/统计/打卡与 HoloVoice 引导），并把评论→GitHub issue→版本说明闭环跑起来（Depthray 110/110 回复是运营基准）。

### 第三波：2027 Q1 起，矩阵补全与旗舰 AI

8. **FitCounter / SpatialPuzzle**（3.85）：S–M 模块，补健康/亲子赛道与矩阵面板生态；SpatialPuzzle 支持 GazeDrop 自定义图。
9. **SpatialTerm**（3.50）：开发者工具，服务 kit 受众与 `spacepro` CLI 工作流。
10. **SpaceMeasure** 并入 TraceSpace 墙绘模式（真实尺寸/导出）；**SlideSpace** 作为自有路演载体并联动 HoloVoice（对外材料先过 COI/脱敏）；**OpenStreetView** 先做全景相册 demo 再谈数据合作。
11. **OpenStereoPlayer v0.2 端侧 AI**（3.60 但 L 级）：v0.1 稳定后用 ZipDepth（MIT）+ LiteRT/NNAPI 做 4–8 周 SM8850P 技术验证，公开帧率/功耗/热基准与样片集；达标后投入完整实时转换，作为长期旗舰与 Developer Program 申请筹码。
12. 商业化统一原则：**核心完全免费开源（Apache-2.0/MIT）**；若未来收费，优先买断 + 退款标注或「开源核心 + 原创内容/素材包/赞助」，不做 PICO IAP 不可退解锁（Depthray/4XVR/NEX 的「买了不能退」差评是制度性信任损耗）；若上付费/版权包则必须接入 PICO Entitlement Check（专有 SDK 与开源核心用适配器隔离）。

### 下一步规格建议

按 W30「前三规格」约定，紧接着为 **`tracespace`、`focusspace`、`spatialfiles`** 各产出一份与 WordSpace SPEC 同粒度的产品/交互/验收 SPEC（调研底稿已分别在描图专项报告 §6、薄工具报告 §C/D、AnExplorer 专项报告 §8 中齐备），再进入实现扇出。

---

## 5. 明确「不要复制」清单（合规红线）

> 总纪律：本轮及后续实现坚持 clean-room——只依据公开功能/评论/API 与许可文件做独立实现；**不反编译、不下载解包商业 APK 提取代码/资源**（AnExplorer 6.x、Depthray、三个描图应用等均未做 APK 取证）；真机购买对照（买断且可退的应用）只用于验收，任何产物不得回流我们的仓库。

### 5.1 代码与模型许可红线（禁止拷入 Apache-2.0/MIT 主仓）

| 来源 | 许可（已逐仓/官方页核验） | 处置 |
| --- | --- | --- |
| `Gilleece/moonlight-android-xr`（Depthray 开发者同源 OpenXR 深度串流，541★） | **GPL-3.0** | 只可读思路/算法方向（深度线程、时域滤波、DIBR 参数），**严禁复制 Kotlin/C/GLSL 代码或着色器**；并入会迫使整个作品 GPL |
| `NorthBoundWisdom/immivio`（2026-10 新开源 Quest+PICO 播放器，8★，Godot） | **GPL-3.0** | 最直接的开源竞品与架构信号，只参考 issue/路线，不拷代码 |
| `tB0nE/nightfall`（ZipDepth 上采样/边缘微调） | **GPL-3.0** | 不拷代码/权重派生；深度直接用官方 ZipDepth MIT 权重 |
| `termux/termux-app`（66k★） | **GPL-3.0 only**（内嵌 `terminal-view`/`terminal-emulator` 模块为 Apache-2.0 例外） | SpatialTerm 只用 `jackpal/Android-Terminal-Emulator`（Apache-2.0）终端视图；不拷 Termux 应用本体 |
| `elvissteinjr/DesktopPlus`、`WiVRn/WiVRn`、`trynoice/android-app`（Noice）、`pianobooster/PianoBooster` 代码 | **GPL-3.0**（PianoBooster 音乐/文档为 CC-BY，可署名使用） | 仅参考交互/混音/节奏框架 |
| `flutterwtf/VR-Player`、`sqvcnet/libvr`、`ShirasawaSama/EasyUVCStreamer` | **AGPL-3.0**（EasyUVCStreamer 即国区「UVC 快传」上游，已在架） | 不拷代码进我们的宽松仓；UVC 需求直接使用/贡献上游 |
| `AstriaFR/AstriaVR`、`seaweeduk/VideoFrameVR` | **GPL-3.0** | 仅功能思路参考 |
| `AlistGo/alist`（网盘聚合/WebDAV 中转） | **AGPL-3.0** | **绝不内嵌/链接进 APK**；连接向导可文字推荐用户自托管 Alist/OpenList/CD2 + WebDAV |
| `jellyfin/jellyfin` 服务端 | **GPL-2.0** | 只作为 Jellyfin 服务器**公开 HTTP API 客户端**，不复制服务端/Web 代码；Plex/Emby 为专有服务，按公开 API/条款做客户端 |
| `mpv-player/mpv` 默认构建 | **GPLv2+**（可 `-Dgpl=false` 出自取 LGPL 构建） | 优先 Media3/libVLC 路线；若用 libmpv 必须自取合规 LGPL 构建 |
| `videolan/vlc` 播放器主程序 / `vlc-android` 应用层 | 根 `COPYING` **GPL-2.0**；`libVLC` 库为 **LGPL-2.1+** | 只依赖官方 `org.videolan.android:libvlc-all` 未修改 AAR，履行 LGPL 声明/源码/可替换义务；不拷 VLC 应用代码 |
| `FFmpeg/FFmpeg` | 默认 **LGPL-2.1-or-later**；`--enable-gpl`（x264/x265 等）或 `--enable-nonfree` 后整体 **GPL/不可分发** | 只用无 GPL/nonfree 部件的 LGPL 构建、独立 `.so` 动态加载，About/NOTICE 附 LICENSE、构建配置与源码获取方式；播放解码不需要编码器 |
| `ntfs-3g` | **GPL-2.0** | 不捆绑；NTFS/exFAT 走系统 vold/SAF 路径 + 真机矩阵验收 |
| `JetBrains/jediterm` | **LGPL-3.0**（更正旧文档「Apache-2.0」误记） | 优先 jackpal Apache 终端方案；若用 JediTerm 须按 LGPL-3 提供替换/源码路径 |
| `AgNO3/jcifs-ng`（SMB1） | **LGPL-2.1** | 仅以未修改 JAR/AAR 依赖 + 声明/可替换；新代码优先 smbj（Apache） |
| `4thline/cling`（DLNA） | **LGPL-2.1 或 CDDL-1.0 双许可**，README 有 Android DEX 专门条款（1.x 须允许 dex2jar 重打包、不得混淆/DRM 锁定；2.x 可选 CDDL 可混淆） | 选 Cling 2.x + CDDL 路径或自研 SSDP/SOAP；修改库本身须开源 |
| `jupnp/jupnp` | **CDDL-1.0**（非 Apache） | 未修改依赖 + 文件级许可声明 |
| `mozilla-mobile/firefox-android`（GeckoView） | **MPL-2.0**（文件级 copyleft） | MVP 内置浏览器优先系统 WebView（Chromium BSD 系）；用 GeckoView 则不改其文件、修改部分须开源 |
| `DepthAnything/Depth-Anything-V2` 权重 | **Small 代码与权重 Apache-2.0；Base/Large/Giant 权重 CC-BY-NC-4.0**（README 原文） | 端侧只用 **Small**；Base/Large/Giant 禁止进入可商用/开源分发包，只能作 PC 研究教师模型 |
| Qualcomm QNN/QAIRT 运行时（SM8350 参考链） | **Qualcomm AI Stack 专有许可**（参考应用代码 0BSD、ZipDepth MIT） | 若走 QNN EP，`.so` 按高通许可仅目标码分发；MVP 优先 LiteRT/NNAPI（Apache/MIT） |
| PICO Spatial SDK / Platform SDK 本体 | **PICO 开发者协议专有、非 OSI 开源** | 作为 Gradle 依赖按协议使用，**不在我们仓库再分发 SDK 二进制/源码**；应用代码可保持 Apache-2.0；付费上架才接 Platform IAP/Entitlement |
| `Pico-Developer/PICO-Spatial-SDK-Sample-*`（SpatialVideo/SpatialMesh/SpatialUI 等） | 样例 `LICENSE.txt` 为 **Apache-2.0（Copyright 2026 PICO）** | 可合法参考/复用样例代码，保留 NOTICE |
| `picoxr/OpenXR_VideoPlayer_Demo` | LICENSE 指向 **Pico SDK License Agreement**（自定义）/部分无 LICENSE | 只作 API 用法参考，**不拷代码** |
| `1hakr/AnExplorer` 开源旧核心 | **Apache-2.0**（2068★，但 master 代码冻结 2018-10 v4.0.0） | 可 fork/参考架构，保留 LICENSE/NOTICE、声明修改；**「AnExplorer」商标与图标不随许可授权**；6.x 商业版未开源，严禁反编译 |
| `junrar/junrar` | UnRAR 自由软件许可（非 OSI）：可免费用于 RAR 解压分发，**不得用于重建 RAR 压缩器** | 只做解压并附许可声明；或用 Commons Compress/libarchive 替代 |

### 5.2 商标、名称与品牌禁用清单（不得蹭名/混用/暗示官方关联）

- **播放器集群**：Depthray / Woodford XR / Sean Gilleece / `com.woodfordxr.depthray`；4XVR / 4X Studio / 亿乐园 yleyuan.cn / `cn.vr4p.pico4xvrplayer`；MOON VR / InnoVision Inc / RockVR / Moon Link；SKYBOX / SOURCE TECHNOLOGY / AirScreen；DeoVR / InfoMediji d.o.o / DeoVR Hyper / DeoVR Studio；NEX / NEX Studio / NEX Link；Thru3D / FFSky Studio（与中国街景漫游同主体）；PianoVision / ZarApps；Virtual Desktop / Guy Godin；Immersed；TRIPP；Petricore。
- **文件/工具/绘画/其他**：AnExplorer / DWorkS / Hari Krishna Dulipudi / `dev.dworks.apps.anexplorer*`；金冉画板·MR绘画 / 沈阳金冉科技 / JRK / `mrpingtai.jr-vr.com`；墙绘投影 / 成都帧库传媒 / walldraft；Pencil! / Lead Head Studios / 4th Wall Breakers / 吉祥物 Leo；Sketchar / SketchAR / Sketchar Inc；Contour / Dehats Studio / Visible Space；Stencil VR / stencilvr.com；拼图巡游 / Puzzling Places / realities.io；VR 单词斩 / 清辉软件工作室；AirScan / Laan Labs；空间术语、空间笔记 / 小宇杂货铺 `tech.wangyu`；Museverse / 缪斯宇宙；Paradiddle / Emretanir；超弦乐队；Color-A-Cube / AlterEyes NV；Kandao / 看到科技；XR-PPT Player / 希夷微象。
- **平台与赛事名义**：PICO / PICO Space Pro / Meta Quest / Devpost / PICO Space Program 均为各自商标；我们的商店文案用描述性「for PICO Space Pro / 适配 PICO OS 6」，不使用对方 Logo、不暗示官方背书；参赛作品按赛事要求加前缀。
- **自有项目的历史 IP 教训（Neon Coaster T47）**：发布物中必须扫净并避免再引入 `2077 / Night City / QuickHack / Netrunner / Arcane（奥术/英雄联盟）/ Hogwarts / Lumos（哈利波特）` 等第三方 IP 名称、深链、白名单、测试夹具、i18n 与 PR 文本；TraceSpace 内容库同理——**金冉云库里的蜡笔小新、史迪奇（Stitch）、狐尼克（Nick Wilde）等角色线稿绝不能进入我们的素材包**。
- 新产品一律取独立名称（TraceSpace / FocusSpace / SpatialFiles / PhotoSpace / WordSpace / OpenStereoPlayer / FitCounter / SpatialPuzzle / SpatialTerm / MusicSpace / SlideSpace / OpenStreetView / SpaceMeasure），不使用任何对标应用的中文名、包名、图标、商店截图或宣传语。

### 5.3 素材、内容与数据红线

- **不复制**任何商业应用的图标、UI 截图、界面文案、影院/环境美术（MOON 公寓/别墅、Depthray Ultra Cinema、Skybox 影院等）、3D 模型、课程分步图与教学文案、线稿/图库、音效/音乐、字体（除非字体本身许可允许）。
- 我们的素材只来自：`~/Developer/Personal/pico-asset-library/` 已核许可的 CC0/宽松资产（Poly Haven、Kenney、Quaternius、ambientCG、Khronos glTF 样例等，以 W10 许可清单为准）、**全部原创**（如 tracing-table 银杏 SVG、自有 Blender 模型）、或明确 CC-BY 并履行署名；WordSpace 词库用 ECDICT（MIT）与自整理/许可清晰的词表，第三方 Anki 牌组逐个核许可；FocusSpace 音轨 CC0/自录合成；TraceSpace 线稿原创或 CC0。
- **数据/源合规**：Mapillary 影像 CC-BY-SA（署名 + 相同方式共享）、KartaView ODbL（署名 + 共享）、Wikimedia Commons 逐件核许可；**禁止未授权直连/抓取百度街景、腾讯街景、百度/115/阿里云盘等商业服务**（Depthray 因商店政策移除独立 YouTube 源、网盘官方注册审核困难是前车之鉴；网盘需求只走用户自配 WebDAV/Alist 指引）；不内置 YouTube/流媒体抓取入口；Jellyfin/Plex/Emby/DLNA/SMB 只连接用户自有服务器。
- **模型许可与代码许可分开审计**：ZipDepth（MIT，代码+权重）、MiDaS（MIT，仓库已归档但可用）、Depth Anything V2 Small（Apache-2.0）是仅有的默认深度模型；ONNX Runtime 为 MIT（本轮个别环境核验异常，立项时再复核 LICENSE）；LiteRT/TensorFlow Apache-2.0。
- **发布卫生**：公开仓库与参赛包不得硬编码设备序列号、局域网/Tailscale IP、Token、API Key、内部主机名/链接或任何个人/雇主信息（跑 `scripts/zero-leak-audit.sh` 与 pico-cli 校验）；涉及 OpenLark/雇主系统与赛事奖金（实名个税代扣、COI）的事项按 [`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 既有红线先完成合规核查。

### 5.4 鼓励复用的自有干净资产（与红线相对）

- `pico-space-pro-kit` 示例（均为仓库 MIT 许可、`dev.spacepro.*` 包、带单测/设备测试）：`examples/tracing-table`（三点标定/叠加/准星/失效逻辑 + 原创校准 SVG）、`examples/spatial-measure`（射线-平面几何 `Geometry.kt`）、`examples/stereo-viewer`（MiDaS Small 256 + DIBR + `StereoImage` SBS）、`examples/spatial-compose-kotlin`（Spatial Compose/Subwindow/Tokens 模式）、`examples/spatialml-litert`（端侧模型部署）。
- 自有应用仓库（各自许可与协议）：`gazedrop-xr`（局域网文件/摘录投送、配对码、分享入口与 `Downloads/GazeDrop` 落盘约定）、`netsight-mr`（mDNS/SSDP/WS-Discovery/端口/协议诊断桥）、`holovoice-xr`（sherpa-onnx 端侧 ASR/双语翻译/独立转写窗）、`wordspace-xr`（SM-2 内核、SPEC 与空间卡片基线，Apache-2.0）、`neon-coaster-xr`（MIT WebXR 三路线与参赛包）。
- `pico-space-pro-kit` CLI/文档工具链：R1001 三层 1024 图标、arm64/16KB 对齐、`spacepro xr soak-test` 30 分钟长测、`input-probe`、`spatial-lint`、zero-leak 审计与 PXRC 上架清单（[`../DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md)）。

---

## 6. 证据与未决事项

- 定量数据以 2026-12-04 当日抓取的 PICO 商店 `_ROUTER_DATA`/评论接口分布字段、VRDB 聚合、Steam 官方 API、SideQuest API、各官网定价页与 GitHub LICENSE 原文为准；评论主题来自全量/差评样本归纳，不披露用户昵称。
- 原始抓取留档在调研代理的临时目录（`/tmp/claude-takeover/pico-store/`、`/tmp/depthray-research/`、`/tmp/anex-research/`、`/tmp/skybox*`、`/tmp/claude-takeover/pico-sweep2/` 等，**`/tmp` 可能被清理**；持久结论已全部沉淀在 `docs/research/claude-sweep/` 对应报告与本文件中）。
- 未闭环、需真机/登录态补证的事项（不影响本排序的相对结论）：Reddit/酷安/PICO BBS 原生帖（环境 403/SPA 限制，建议 ego-browser 登录态补采）；DeoVR 新旧版评分崩塌的触发事件帖级证据；ZipDepth/DA-Small 在 SM8850P 的实际帧率/功耗/热；PICO 第三方 Camera2 取 VST 帧做标记检测的应用内通路与 `XR_PICO_image_tracking` 开放条款；AnExplorer 6.x 与 Apache 上游的代码关系（只做许可合规比对，不反编译）；PICO 商店分成比例签约条款；各 0 评新付费应用真机质量（可按买断退款规则购买实测）。
- 本评分是 W30 工作流在上述证据上的结构化判断，分数用于排程与规格优先级，不构成对任何商业产品的法律或质量结论。
