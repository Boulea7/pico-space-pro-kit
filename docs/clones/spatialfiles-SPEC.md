# SpatialFiles 原生空间文件柜 — 产品与交互规格（SPEC · 前半）

> 版本：v0.1 草案（2026-12-04）
> 状态：前半规格（标题 + §0 摘要 + §1–§6）。本文是 SpatialFiles 的产品、交互、架构与许可依据；后半（领域模型、存储权限闭环细则、持久化、性能预算、Soak、测试、排期与风险）由后续步骤续写，章节号从 §7 接续。
> 归属：W30「收费应用干净室分析 → Top10 评分 → 前三规格」第 3 名候选 `spatialfiles`（RANKING 加权 4.25，见 [`RANKING.md`](RANKING.md) §3.3）。章节粒度与写法对齐 [`tracespace-SPEC.md`](tracespace-SPEC.md)。
> 目标平台：PICO Space Pro（B3110 / PICO OS 6 / 底层 Android 16，SM8850P），PICO Spatial SDK 6.3.4（Kotlin Spatial Compose）；眼手输入（注视 hover + 裸手捏合、双手缩放）为主，手柄射线与物理键盘（含中文 IME）为等价通道。
> 新建产品仓：`/Users/ln/Developer/Personal/spatialfiles-xr`；GitHub：`https://github.com/Boulea7/spatialfiles-xr`（待建）；包名 `io.github.boulea7.spatialfiles`；桌面标签：**空间文件柜**（品牌名 SpatialFiles）。
> 开源许可：产品代码与原创素材 **Apache-2.0**；第三方依赖许可见 §6，主仓不引入 GPL/AGPL 代码。
> 档期：2026-12-19 中国区大赛只交「空间双窗切片」（§2 的 16 项 MVP）；商店级 P0（USB 真机矩阵、WebDAV/FTP/SFTP、HTTP 传文件、NAS 自动发现 + NetSight 诊断向导）排 2027-02-01 全球 Devpost 与 Vibe Lab/Early Access（RANKING §4 第二波第 5 项）。
> 分析纪律：只使用公开商店数据、评论、官网与 GitHub LICENSE/官方文档做功能层面净室分析；不反编译任何商业 APK，不复制 AnExplorer 或其他对标应用的代码、图标、文案、素材；对 AnExplorer 只做功能对比与 Apache-2.0 上游的许可合规参考。

---

## 摘要

SpatialFiles 是一个为 PICO Space Pro 做的**原生空间文件柜**：用两个可同屏的 Spatial 窗口（文件柜主窗 + 预览/传输窗）替代把手机文件管理器直接拉伸成一块 2D 面板的做法。本地与 U 盘文件走 Android Storage Access Framework（SAF）目录授权的完整闭环（授权、持久化、失效重授、增删改查），NAS 走 smbj 的 SMB2/3 连接，表单全中文、字段带填写示例、支持中文输入法与错误码中文建议；ZIP 列目录/解压、图片（含双手捏合缩放）、PDF（系统 PdfRenderer 逐页渲染）在应用内预览；GazeDrop 收到的文件落在 `Downloads/GazeDrop`，SpatialFiles 提供收件箱入口并支持系统分享「用空间文件柜打开」后直达预览；视频等不自行解码，经 `content://` 交给 OpenStereoPlayer 或系统播放器。赛后补 mDNS/WS-Discovery 的 NAS 自动发现、复用 NetSight 已验证的局域网诊断能力把连接失败翻译成中文操作建议，以及 WebDAV/FTP/SFTP 与浏览器 HTTP 传文件。对标对象是 AnExplorer VR Pro（PICO 国区 ¥99.9，原价 ¥198.9；其同名开源上游 1hakr/AnExplorer 为 Apache-2.0，但开源代码冻结在 2018 年 v4.x，商店 6.x/VR Pro 为未开源现代版），本规格只做功能对比，不使用其任何资产。

---

## 1. 产品目标与对标的付费应用

### 1.1 产品目标

1. 把「头显里找文件、连 NAS、看压缩包/图片/PDF、把 GazeDrop 投来的文件打开」做成原生空间体验：双窗同屏、眼手可达、中文表单零门槛，而不是一块 2D 平板窗口。
2. 逐条命中文件/NAS 能力在播放器集群评论中的共性差评：SMB 无发现与填写指导、中文不能输入、密码不保存、U 盘/文件系统兼容、分区存储下不能删除/改名、连接失败无诊断。
3. 作为 pico-space-pro-kit 矩阵的**文件枢纽**：向下承接 GazeDrop 收件，向上把视频/立体片交给 OpenStereoPlayer、图片交给 PhotoSpace/TraceSpace，赛后与 NetSight 诊断、SpatialTerm 终端保持边界清晰的联动；各仓独立、无构建依赖。
4. 12-19 交付可参赛切片（调研估算 10–15 人日），2027-02-01 前扩成商店级开源文件柜；核心完全免费开源，不做不可退 IAP。

### 1.2 对标产品事实（仅功能与口碑，2026-12-04 公开数据）

| 对标对象 | 公开事实 | 用户差评/短板要点 | SpatialFiles 的功能对策 |
| --- | --- | --- | --- |
| AnExplorer VR 文件管理器（PICO 国区免费版，商店 id `7293748670124703750`，DWorkS，v6.0.8 / 38 MB，2026-09-05 更新） | 免费；国区 8 评分、推荐率 63%（3 个 1 星）；包名 `dev.dworks.apps.anexplorer` 与开源上游 1hakr/AnExplorer 同名同作者体系；Google Play 免费版约 3.7/7.82K 评论、500 万+ 下载（含广告 + IAP），独立 Pro 包 $29.99；Meta VR 版 VRDB 聚合 3.5/217 评、1 星占 29.5%；SideQuest 约 47,270 下载 | PICO 版被商店截图/评论与官网自述证实是「VR 空间中的 2D 面板」（商店 `mixed_reality/hand_tracking/motion_capture` 标记全 false，官网称 runs as a 2D panel in VR space）；中文机翻错误（「exit」译成「软件的出口」、可用空间译成「自由的」、SMB 地址出现全角句点 `192。168。1。445`）；1 星「不能删除文件和修改文件名」（分区存储授权流程缺陷）；Quest 版近期 SMB 共享状态 bug 未修、不支持 exFAT | 原生 Spatial Compose 双窗 + 眼手/手柄/键盘三通道；SAF 树上完整增删改查与授权闭环（§2、§3-F1、§5.4）；全量专业中英本地化，SMB 表单示例与半角校验（§3-F3）；SMB2/3 用 smbj 并加密持久化凭据；USB/exFAT 真机矩阵验收 |
| AnExplorer VR 专业版（PICO 国区 id `7576377778292031541`，买断 **¥99.9**，划线原价 ¥198.9） | 2026-09-05 更新；抓取时仅 1 条 2 星；促销期 2026-12-02→12-21 恰好覆盖大赛窗口；挂 Early Access；RANKING 调研记录其为同批 7 个付费工具中唯一 `can_refund=false` | 高价 + Early Access + 退款信任差；宣称 USB/云端/网络/WiFi 共享但国区评论量极小；VR 形态仍是 2D 面板 | 开源免费、无账号无内购；参赛切片即覆盖其宣称的本地/USB/SMB/ZIP/图片/PDF 主链路；赛后 P0 补齐 WebDAV/FTP/HTTP 与自动发现/诊断，功能对照可逐项验收 |
| 播放器集群的文件/NAS 差评簇（Depthray 中国 110 条评论中 SMB/NAS 主题 18 条；4XVR 1680 评、MOON 3153 评、NEX 46 评的差评簇） | 文件源能力是头部播放器口碑头号短板，用户明确要求 NAS 自动搜索、字段备注指导、中文输入、密码保存、连接诊断 | 「NAS 不支持内网自动搜索识别，需要填写一堆东西且没备注指导」；华为家庭存储用户「主机/共享/用户名怎么填？键盘不能输入中文」；WebDAV 反复要求重填；U 盘/NTFS/移动硬盘断连 | SMB 中文向导 + 字段示例 + 错误码中文建议（MVP 手动表单）；赛后 mDNS/WS-Discovery 自动发现 + NetSight 式诊断（§5.5）；凭据加密持久化；USB 真机矩阵写入验收 |
| GazeDrop（自有矩阵，MIT，`dev.gazedrop.xr`） | README 原文：接受的普通文件保存在 `Downloads/GazeDrop`，系统文件管理器可打开；支持系统分享 `SEND */*` 与 `gazedrop://beam` 深链；零售 B3110↔Mac 真机 SHA 一致 | GazeDrop 负责传输与配对，不负责浏览/打开；收件后用户要自行切文件管理器找目录 | 设「GazeDrop 收件箱」固定入口（SAF 初始定位 `Download/GazeDrop`）与 VIEW/SEND 接收直达预览；完成「投完就能看」闭环 |
| NetSight MR（自有矩阵，MIT，`dev.netsight.mr`） | 端侧 `NsdManager` + Go bridge（`:9477`）五引擎发现（mDNS/SSDP/ONVIF WS-Discovery/ARP-OUI/14 端口探测）与诊断；`spacepro netdeck` 编排 | 发现/诊断面向全屋设备与摄像头，不含 SMB 表单与文件协议语义 | 赛后 NAS 向导复用其 MIT 发现代码与错误码思路（vendoring 保留 LICENSE/NOTICE），或检测到 NetSight 时跳转其雷达；SpatialFiles 自持 SMB 协商与中文建议表，无构建依赖 |

**功能等价清单（评委可对照 AnExplorer 逐项验证，MVP 切片范围）**：本地目录浏览、排序与文件名搜索；SAF 目录授权与持久化；新建文件夹/重命名/删除/复制移动；U 盘入口与拔盘提示；SMB2/3 手动连接（中文表单、测试连接、凭据保存）；SMB 浏览与下载/上传进度；ZIP 列表与解压预览；图片预览与双手缩放；PDF 翻页渲染；GazeDrop 收件箱与分享直达；视频转交播放器；中英双语；双窗多窗；30 分钟稳定运行。WebDAV/FTP/SFTP/HTTP 传文件、NAS 自动发现与诊断向导为赛后 P0，12-19 切片不留半成品入口。

### 1.3 许可证与复用范围结论（已逐源核实，来源见 §6）

- `1hakr/AnExplorer` 仓库根 `LICENSE.txt` 为完整 **Apache License 2.0** 文本（2026-12-04 抓取原文核验），README「License」节同样声明 Apache-2.0；GitHub API 许可证字段为 `Apache-2.0`，约 2069 stars。可在保留 LICENSE/NOTICE、声明修改的前提下 fork 或参考其架构（Provider/Model/目录加载设计）。
- 该开源 master 的 `app/build.gradle` 仍是 `compileSdkVersion 28`、部分 flavor `targetSdkVersion 25` 的旧构建，对应 RANKING 记录的 2018-10 v4.0.0 冻结谱系；商店 6.x 与 VR Pro 的现代能力（VR 适配、Pro 功能）不在开源仓。我们不反编译、不下载解包商业 APK、不提取其资源。
- Apache-2.0 **不授权「AnExplorer」商标与图标**（商标不在版权许可范围内）；SpatialFiles 使用独立名称、独立原创图标与 UI，不使用 `dev.dworks.apps.anexplorer*` 包名。
- 本产品以净室自研为主：空间 UI、眼手交互、SMB 中文向导、预览管线、矩阵联动均为新写；AnExplorer 仅作为「成熟文件管理器应具备哪些功能」的功能清单与架构思路参照。

---

## 2. MVP 功能清单（v1.0 参赛切片，2026-12-19 锁定）

共 16 项，每项给出可在 Space Pro 真机或 JVM 测试中判定的验收标准。编号即实现与测试跟踪编号。

1. **产品仓与构建基线**：新建 `spatialfiles-xr`（Apache-2.0 LICENSE、README、THIRD_PARTY_NOTICES），`applicationId/namespace=io.github.boulea7.spatialfiles`，Kotlin 2.1.20 + AGP 8.13.2 + JDK 21 + Gradle wrapper，PICO Spatial BOM 6.3.4，`arm64-v8a`、`useLegacyPackaging=false`、16 KB ELF 对齐、R1001 三层 1024 图标；验收：`assembleDebug` 成功，Space Pro 安装后冷启动 ≤3 s 进入 W1，可退出、可恢复，`spatial-lint --strict` 0 error。
2. **空间双窗壳**：W1 文件柜主窗（Manifest `MainPlanarWindow`，默认 1280×800 dp 可缩放移动）与固定 id `spatialfiles_preview` 的 W2 预览/传输窗（默认 920×780 dp）均为 Spatial Compose `WindowContainer`；应用级 `FileCabinetController`（`StateFlow` 单例）统一持有源、目录、选中项、预览与传输状态；验收：两窗可在 Shared Space 同屏操作，W2 反复开关 30 次后 `dumpsys window` 窗口数与 Compose 树不增长、无泄漏。
3. **SAF 本地目录授权闭环**：W1「本地文件」源通过 `ACTION_OPEN_DOCUMENT_TREE` 请求目录树（默认引导定位 `Download`），`takePersistableUriPermission` 持久化读写授权；授权状态、失效（`SecurityException`/URI 失效）与「重新授权」入口完整；验收：首次授权后能浏览 `Download` 下真实目录，杀进程重进仍可访问；手动在系统设置撤销授权后 App 不崩溃并显示中文引导。
4. **目录浏览与检索**：按当前 `DocumentFile`/`DocumentsContract` 分页懒加载（每页 ≤200 条），支持名称/修改时间/大小排序、文件名即时过滤、面包屑路径与目录返回栈、缩略图（图片/视频首帧? MVP 仅图片缩略图）；验收：含 2000+ 文件的目录滚动不卡顿（列表帧 ≥80 fps），搜索中文文件名命中正确，返回栈与面包屑一致。
5. **文件增删改查闭环**：在已授权 SAF 树上实现新建文件夹、重命名、删除（`DocumentsContract` create/rename/deleteDocument，删除前二次确认并明示不可恢复）、复制/移动（同授权树内，IO 线程 + 进度）；验收：对测试目录完成「新建文件夹→重命名→复制文件→移动→删除」全链路，操作后列表即时刷新，失败（只读提供方/空间不足/同名）有完整中文原因且不丢数据——直接关闭 AnExplorer 那条「不能删除和改名」差评。
6. **U 盘/USB 入口**：W1 源列表显示「U 盘 / 外接存储」，经 SAF `ACTION_OPEN_DOCUMENT_TREE` 选择 USB 卷（ExternalStorageProvider 暴露的卷 UUID），并监听 `UsbManager` 设备插拔与存储卷状态；验收：真机插入 FAT32 U 盘可浏览/复制/预览，拔出后 2 s 内状态变为「已拔出」并禁用该源、不崩溃；exFAT U 盘至少一台真机验证（依赖系统 vold，结果回写 §12 真机矩阵）。
7. **SMB 中文连接表单**：「添加 NAS」表单含服务器地址（占位 `例如 <private-ip>`，提示用英文半角句点、禁止全角 `。`）、端口（默认 445）、共享名（占位 `例如 share`）、用户名、密码、域（可选）、备注名；所有标签/提示/错误为中文，`TextField` 支持系统中文 IME 与物理键盘；验收：在真机用一台真实 SMB 服务器（macOS 文件共享或路由器 Samba）完成填写并连接成功，中文 IME 可输入；地址含全角句点时前端即时提示且不发起连接。
8. **SMB 连接测试与错误建议**：「测试连接」依次做 TCP 连通、SMB2/3 协商、认证、列共享/根目录；错误映射为中文可执行建议（超时→检查同 Wi-Fi/AP 隔离/防火墙；认证失败→核对用户名密码；共享不存在→核对共享名大小写；协商失败→确认服务器启用 SMB2/3）；验收：对「关机 IP、错误密码、错误共享名、正常服务器」四种情形各给出对应中文建议，JVM 单测覆盖错误码映射表。
9. **SMB 浏览与凭据保存**：连接成功后服务器配置（含加密密码）持久化，下次一键连接；目录分页浏览、面包屑、排序与本地一致；密码经 Android Keystore AES/GCM 加密存入私有存储（不引入额外安全库）；验收：杀进程重进服务器列表与备注保留、可直接重连；`run-as`/grep 私有目录看不到明文密码。
10. **SMB 传输**：SMB 文件「下载到本机」写入 `files/spatialfiles/transfers/` 并可在 W2 传输页看进度/速度/取消/失败重试；本地/SAF 文件「上传到 NAS」选目标目录后同样进度；传输在 `Dispatchers.IO` + 每连接单线程执行，smbj 阻塞调用不碰主线程；验收：下载 100 MB 以上文件进度连续、可取消、完成后字节数与 SHA-256 和源一致；上传后在服务器侧核对大小一致。
11. **ZIP 预览**：用 Apache Commons Compress（+ `java.util.zip`）列出 ZIP 条目（处理中文文件名编码与 UTF-8 标志），支持目录层级浏览、单条目提取到缓存并按类型打开（图片/PDF/文本）；加密 ZIP 明确提示「加密压缩包暂不支持」；验收：打开含中文文件名、≥500 条目的 ZIP 列表正确不乱码，提取其中 JPEG/PDF 可在 W2 预览。
12. **图片预览**：W2 图片查看器支持 JPEG/PNG/WebP/GIF（首帧）/HEIC（按系统解码能力），`ImageDecoder` 采样解码（长边 ≤4096、按视图尺寸降采样）+ Lru 缩略缓存；支持裸手双手捏合缩放（0.5–4×）、单指/捏合拖拽平移、双击复位、左右切换、文件名/分辨率/大小信息；手柄射线拖拽 + 摇杆缩放、键盘 `←/→`、`+/-/0` 等价；验收：打开 6000×4000 大图不 OOM，双手缩放跟手无明显延迟，切换 50 张图片内存平稳。
13. **PDF 预览**：系统 `android.graphics.pdf.PdfRenderer`（API 21+，本仓 minSdk 35）逐页渲染为位图（按 W2 宽度 2× 采样），支持翻页（按钮/滑动/键盘 PageUp-Down）、缩放、页码与总页数、懒渲染与页位图回收；验收：打开 30 页 PDF 可连续翻页、文字清晰、来回翻 10 遍无位图泄漏告警、soak 中内存稳定。
14. **GazeDrop 收件闭环**：W1 首页固定「GazeDrop 收件箱」入口，经 SAF `EXTRA_INITIAL_URI` 初始定位 `Download/GazeDrop`（提供方不接受则正常打开并给手动路径提示）；Manifest 注册 `ACTION_VIEW`/`ACTION_SEND`（`image/*`、`application/pdf`、`application/zip`、`*/*`），从 GazeDrop/系统文件/相册分享「用空间文件柜打开」时解析 content URI 并直达对应预览；验收：用 GazeDrop 从 Mac 投送 1 张 JPEG + 1 个 PDF 到 Space Pro，在 SpatialFiles 收件箱一键打开；分享面板入口直达预览，URI 授权在本次会话内有效。
15. **类型路由与矩阵转交**：文件类型路由表——图片/PDF/ZIP 走内置预览；视频/立体片（mp4/mkv/mov 等）与音频走 `ACTION_VIEW` + `content://`（经 FileProvider 或 SAF 持久 URI 授权）交给 OpenStereoPlayer/系统播放器，无可用应用时弹系统选择器；其他类型给「用其他应用打开」；验收：对 GazeDrop 收到的 mp4 点「播放」能拉起已安装播放器并带上文件 URI（与 Depthray 已验证的 content:// 匹配路径一致），SpatialFiles 自身不实现视频解码。
16. **双语、持久化与参赛交付**：全 UI 简中（默认）/English 用 Kotlin 字符串表 + 语言 StateFlow 即时切换（不重建 Activity），键齐全性有编译期/测试保证；`settings.json`/`servers.json` 原子写 + `.bak`；交付 Apache-2.0 LICENSE、构建 README、THIRD_PARTY_NOTICES（§6 全量）、R1001 图标与两套海报、<3 分钟实录（含 SMB 中文表单与 GazeDrop 闭环）、30 分钟 soak 报告与参赛说明；验收：`testDebugUnitTest` 全绿（表单校验/路径/编码/错误映射/存储工具），soak 脚本覆盖「大目录浏览 + SMB 传输 + 三类预览切换 + 双窗开关」30 分钟 0 崩溃/ANR。

### 2.1 明确不做（12-19 切片不得留半成品入口）

- NAS 自动发现（mDNS/WS-Discovery/SSDP）、NetSight 诊断向导、品牌 NAS 图文引导（赛后 P0，§5.5 预留 `NasDiagnostics` 接口）。
- WebDAV/FTP/SFTP 连接、HTTP 网页传文件服务（赛后 P0，依赖已预核许可，见 §6）。
- RAR/7z 解压、ZIP 加密写入、PDF 批注/表单、文件编辑（文本编辑器）、云盘（百度/115/阿里云盘）直连。
- 视频/音频解码播放、DLNA 投屏、SMB1（jcifs-ng/LGPL 仅在真机证明老设备必需时以独立模块引入）。
- 账号、云同步、统计 SDK、崩溃上报、广告、内购。
- 申请 `MANAGE_EXTERNAL_STORAGE`（参赛切片全程 SAF，决策见 §5.4）。

---

## 3. 屏幕清单与眼手交互流程

### 3.1 表面清单

| 表面 | 形态 / id | 尺寸 / 位置 | 角色 | 生命周期 |
| --- | --- | --- | --- | --- |
| **W1 文件柜主窗** | 主 Planar `WindowContainer`，Manifest meta `MainPlanarWindow`，style=1 Form.Planar | 默认 1280×800 dp，可缩放/移动；首开距人约 1.5–2 m | 源导航（本地/GazeDrop/USB/SMB 服务器）、目录列表、排序搜索、文件操作菜单、SMB 表单与设置入口 | 进程级，Launcher 启动即建；根页 Back = 退出应用 |
| **W2 预览/传输窗** | 独立 `WindowContainer`，固定 id `spatialfiles_preview` | 默认 920×780 dp（最小 560×560），可拖到 W1 右侧 | 图片/PDF/ZIP 预览、双手缩放、传输进度列表、拖拽落点 | 由 W1「预览」或拖放打开；可独立关闭；固定 id 幂等路由，禁止每次点击 new 容器 |
| SMB 表单 / 服务器编辑 | W1 内全屏路由（Composable，非新窗口） | 随 W1 | 中文连接表单、测试连接、错误建议 | W1 内导航，Back 回源列表 |
| 系统 SAF 选择器 / 系统设置 | 系统 Activity / 系统窗口 | 系统样式 | 目录授权、USB 卷选择、所有文件权限（本期不用）、应用详情设置 | 经 `rememberLauncherForActivityResult` / Intent 拉起，返回后恢复 W1 状态 |
| 外部应用 | GazeDrop、OpenStereoPlayer、系统播放器、NetSight（赛后） | 各自窗口 | 投送文件、播放视频、网络诊断 | 经 Intent/深链切换，SpatialFiles 不持有其进程 |

### 3.2 输入模型（三条通道等价）

- **眼手主通道**：系统 InteractionKit 把注视映射为面板 hover 高亮（hover 零震动、不触发动作）；裸手捏合 = 点击/确认；长按捏合（约 350 ms，带进度环）= 拖拽起手或上下文菜单；双手同时捏合预览内容并改变两手间距 = 缩放；单手捏合拖拽 = 平移/拖文件。所有可点元素热区 ≥60 dp、间距 ≥16 dp，破坏性操作间隔 ≥24 dp 且二次确认。
- **手柄通道**：射线指向 + 扳机 = 点击；扳机按住拖拽 = 拖文件/滚动/平移；摇杆上下 = 列表滚动或预览缩放；Y/B 键经 `OnBackInvokedCallback` 拦截为返回（不直接退应用）。
- **键盘通道**：Tab 遍历焦点（焦点环可见）、Enter/Space 激活；列表 `↑/↓` 移动、`Enter` 打开、`F2` 重命名、`Delete` 删除（带确认）、`Ctrl+F` 聚焦搜索、`Esc` 返回/关闭预览；文本字段调起系统 IME，支持中文拼音输入与物理键盘。
- 触觉：仅捏合确认、拖拽起手、传输完成、删除成功/失败给一次 ≤20 ms 短触觉（复用矩阵 `SpatialHapticFeedback` 封装，不可用静默）。

### 3.3 主流程步骤

**F1 首次启动与本地授权闭环**

1. 冷启动：`SpatialFilesApplication` 初始化 `FileCabinetController`（IO 线程加载 `settings.json`/`servers.json`）；W1 首帧显示源导航与空态引导卡「授权访问头显里的文件」，不依赖任何存储权限即可渲染。
2. 捏合「选择文件夹」（或键盘 Enter）→ 拉起系统 SAF `ACTION_OPEN_DOCUMENT_TREE`；引导文案预先说明「选择『下载』或你存放文件的文件夹；SpatialFiles 只能访问你授权的文件夹」。
3. 用户在系统选择器选 `Download`（或 U 盘卷）→ 返回 `onActivityResult` 拿到 tree URI → `takePersistableUriPermission(FLAG_READ|WRITE)` → Controller 建 `SafSource` 并扫描根目录（分页）→ W1 列表显示文件，源导航该项变为已授权 + 容量/文件数。
4. 授权失效（重启后持久授权被系统回收、或提供方变化）：访问抛 `SecurityException` → 该源显示「需要重新授权」状态条 + 「重新选择文件夹」按钮，不崩溃、不影响其他源与 W2。
5. 拒绝授权/选择器取消：W1 显示空态与三条出路（重新选择、改用 GazeDrop 收件箱、添加 SMB），不弹权限恐吓框；本期不申请 `MANAGE_EXTERNAL_STORAGE`（§5.4）。

**F2 浏览与文件操作**

1. 注视列表项出现 hover 高亮；捏合点按进入目录/打开文件（按类型路由，§2-15）；手柄射线/键盘等价。
2. 滚动：捏合拖拽列表或手柄射线拖拽滚动条；`LazyColumn`/`LazyGrid` 分页加载，接近底部预取；键盘 PageUp/Down。
3. 长按捏合约 350 ms（进度环）或右键/菜单键打开上下文菜单：打开、预览、重命名（F2）、删除、复制到…、移动到…、上传到 NAS（若有 SMB 源）、查看信息（大小/类型/修改时间/来源）。
4. 重命名：W1 内弹出输入对话框（≥60 dp 输入框，自动聚焦、选中旧名主干），中文 IME 可输入；非法字符（`/ \ : * ? " < > |` 与控制字符）前端拦截并提示；经 `DocumentsContract.renameDocument` 执行，成功刷新。
5. 删除：二次确认对话框明示「将从设备上永久删除，不进回收站」；确认后 IO 执行 `deleteDocument`；成功短触觉 + 列表移除；失败显示中文原因（只读/占用/权限）。
6. 复制/移动：选目标源与目录（同一 SAF 树或已授权树之间；跨源走字节流复制 + 进度），任务进 W2 传输列表；同名策略「自动重命名 / 覆盖（二次确认）/ 跳过」。

**F3 SMB 中文连接（核心差评闭环）**

1. W1 源导航「NAS / SMB」→「添加服务器」进入表单路由；顶部一行三步图示：① 看 NAS 地址 ② 填共享名 ③ 填账号密码。
2. 字段按顺序：服务器地址（数字与点，键盘可切英文；实时校验 IPv4/主机名，检测到全角 `。` 立即提示「地址里的句点应为英文半角 `.`」并提供一键替换）、端口（默认 445）、共享名（下拉可在连接后选择，表单期为文本 + 示例 `share`/`公共`）、用户名、密码（密文 + 显示切换）、域（可选）、备注名（默认取地址）。
3. 捏合「测试连接」：按钮转 busy，W1 内联分步状态「正在连接 192.168.x.x:445… → 正在验证账号… → 正在读取共享…」；每步超时（TCP 3 s、协商/认证 10 s）可取消。
4. 成功：显示「连接成功，发现 N 个共享」并列出共享供勾选默认进入；「保存」后配置加密入库，源导航出现该服务器（备注名 + 在线状态点）。
5. 失败：错误码经 `SmbErrorAdvisor` 映射为完整中文句子 + 下一步按钮（如 `timeout` →「连不上服务器：请确认头显与 NAS 在同一 Wi-Fi、路由器未开启 AP 隔离；可在 NetSight 里跑一次网络诊断」并提供「打开 NetSight」深链（已安装时））；表单内容保留，不清空密码以外字段。
6. 已保存服务器：点按直接连接（后台），失败回表单并带错误建议；密码仅在连接时解密到内存，不写日志、不进 StateFlow 持久状态。

**F4 预览与双手缩放（W2）**

1. W1 点图片/PDF/ZIP → Controller 设 `previewItem` 并打开/聚焦 W2；W2 按类型挂 `ImagePreview`/`PdfPreview`/`ZipPreview`；W2 未开时由固定 id 路由创建，已开则前置并换内容。
2. 图片：进入即按 W2 尺寸采样解码；裸手双手捏合在画面上的两个捏合点，间距变化映射缩放（以中点为锚，0.5–4×，带边界阻尼）；单手捏合拖拽平移；注视底部工具条按钮（放大/缩小/复位/上一张/下一张/旋转 90°/信息）捏合操作；手柄扳机拖拽平移、摇杆上下缩放；键盘 `+/-/0`、`←/→`。
3. PDF：`PdfRenderer` 打开（IO），按页渲染位图；默认适应宽度；翻页有滑动/按钮/PageUp-Down；缩放后可平移；离开页面回收该页位图；渲染失败（损坏/加密）显示「无法渲染此 PDF」与「用其他应用打开」。
4. ZIP：条目树（文件夹可展开）+ 顶部「全部解压到…」（选 SAF 目标目录）与单条目「预览/提取」；提取到 `cache/zip/<id>/` 后按类型走图片/PDF/文本预览；编码错误条目标记但不中断整包。
5. 预览切换时旧位图/Renderer 及时关闭；W2 关闭即释放当前预览资源（`DisposableEffect` close）。

**F5 GazeDrop 收件直达**

1. 路径 A（收件箱入口）：W1 首页「GazeDrop 收件箱」卡片显示 `Downloads/GazeDrop` 内文件数（SAF 查询，失败则不显示数字）；点入以 `EXTRA_INITIAL_URI` 打开该树（若系统提供方不接受初始 URI，正常打开 SAF 树并在 W1 内显示手动路径提示「请进入 下载 / GazeDrop」）；文件带 `GazeDrop` 来源标记与接收时间。
2. 路径 B（分享直达）：GazeDrop 或系统文件/相册「分享 → 空间文件柜」→ `SpatialFilesActivity`（`singleTask`）解析 `ACTION_SEND`/`ACTION_VIEW` 的 content URI → 取得显示名/类型/大小 → 复制或直接以持久读授权打开 → 按类型进 W2 预览；若 App 未运行，`onCreate` 处理首次 intent。
3. 路径 C（GazeDrop 内跳转，可选）：GazeDrop 收件完成页若有「用空间文件柜打开」入口（通过约定的 VIEW intent / 包名探测，不做构建依赖），已安装则拉起；未安装不显示。
4. 收件文件不被移动/删除：SpatialFiles 只读取 `Downloads/GazeDrop`；预览大文件时按需复制到私有缓存，原文件不动。

**F6 跨窗拖放与矩阵转交**

1. 在 W1 长按文件卡片起拖：卡片跟随射线/手部位置并显示拖拽阴影；拖到 W2 窗口区域时 W2 出现落点高亮（「松手预览」）；松手 → W2 打开该文件（等价于点按，保证跨窗口拖拽在 SDK 不支持原生跨窗 DnD 时仍有确定语义）。
2. 拖到 W1 内「传输」落点或菜单「下载到本机/上传到 NAS」→ 建传输任务。
3. 「播放」动作（视频/音频）：Controller 经 `FileShare` 用 FileProvider（自有文件）或对 SAF/SMB 缓存文件生成 `content://` 并加 `FLAG_GRANT_READ_URI_PERMISSION`，发 `ACTION_VIEW`；优先解析 OpenStereoPlayer（若已安装且声明匹配），否则系统选择器；不内置解码器。
4. 赛后 NAS 诊断入口：SMB 表单错误建议与 W2 传输失败卡均提供「用 NetSight 诊断」→ 探测 `dev.netsight.mr` 并发其约定 Intent/深链（具体协议在 §5.5 定边界）；未安装则显示诊断清单（Wi-Fi/IP/端口/防火墙自查项）。

**F7 传输任务与后台可见性**

1. W2 下半部「传输」列表：每项显示文件名、方向（下载/上传）、进度条、百分比、速度、状态（排队/进行中/完成/失败/已取消）与取消按钮；并发上限 2（SMB 每服务器单连接串行）。
2. MVP 传输在 App 前台/窗口可见时运行；切窗（W1/W2 切换不影响进程）继续；摘下头显导致 Activity STOPPED 时协程随生命周期? 设计为应用级 `TransferManager`（应用 Scope，不绑 Activity）继续完成当前任务，进度经 StateFlow 在回到 W2 时恢复；不做前台服务与通知（赛后商店版补 `foregroundServiceType=dataSync` + 通知）。
3. 失败任务可「重试」（从断点? MVP 不做断点续传，重新整文件传输；已完成字节临时文件清理）；完成给短触觉与状态行。

### 3.4 输入等价映射

| 操作 | 裸手眼手 | 手柄 | 物理键盘 |
| --- | --- | --- | --- |
| 选中/打开/按钮 | 注视 hover + 捏合 | 射线 + 扳机 | Tab + Enter/Space |
| 滚动列表 | 捏合拖拽滚动条/列表 | 射线拖拽 / 摇杆 | PageUp/PageDown / ↑↓ |
| 拖拽文件 | 长按捏合起拖 → 移动 → 松手 | 扳机按住拖拽 | 菜单键/上下文菜单替代 |
| 图片缩放 | 双手捏合间距 | 摇杆上下 / 按钮 | `+`/`-`/`0` |
| 重命名/表单输入 | 捏合输入框 → 系统 IME（中文） | 同 | 物理键盘 + 中文 IME |
| 删除 | 菜单 → 确认对话框捏合 | 同 | `Delete` → Enter 确认 |
| 返回/关窗 | 返回按钮 / 系统手势 | Y/B（OnBackInvoked 拦截） | `Esc` |
| 语言切换 | W1 顶部「EN / 中」 | 按钮 | Tab + Enter |

---

## 4. 多窗口方案

### 4.1 窗口拓扑与职责

```
SpatialFilesApplication (Application)
  └─ FileCabinetController (app 单例, SupervisorJob + Main.immediate, StateFlow)
       ├─ SourceRegistry   (本地 SAF 树 / GazeDrop 预设 / USB 卷 / SMB 服务器配置)
       ├─ BrowseSession    (当前源、目录栈、排序、搜索、分页缓存)
       ├─ PreviewSession   (previewItem、缩放/页码状态、预览资源句柄)
       ├─ TransferManager  (任务队列、进度 StateFlow、每 SMB 连接单线程)
       ├─ ServerStore      (servers.json + Keystore 加密密码) / SettingsStore
       └─ Copy/Delete 等文件操作经 FileSource 接口分发
W1 CabinetWindow  (DefaultWindowContainer, MainPlanarWindow 1280×800dp)
  └─ 源导航栏 + 目录列表/网格 + 面包屑 + 搜索 + 菜单 + SMB 表单路由 + 设置路由
W2 PreviewTransferWindow (WindowContainer id="spatialfiles_preview", 920×780dp)
  └─ 预览区(Image/Pdf/Zip) + 底部传输任务列表 + 拖拽落点
系统 SAF / 系统设置 / 外部 App(GazeDrop, OpenStereoPlayer, NetSight)  ── Intent/系统窗口边界
```

- **W1 是唯一导航根**：源切换、目录下钻、SMB 表单、设置都是 W1 内路由（`Nav` 状态栈），不为此开新 Spatial 窗口，避免窗口碎片化与 CE-012 重复导航。
- **W2 是唯一第二窗口**：预览与传输共用，上半预览、下半任务；固定 id 由 `LocalSpatialNavigator`/场景路由按需打开，`Controller.previewItem` 非空时 W2 内容即预览；W2 关闭只清预览资源与焦点，不销毁 Controller。
- 大赛「多窗口是基本要求」由 **W1 + W2 两个独立 Planar 窗口同屏**满足：评委可在 W1 浏览 NAS 目录的同时在 W2 看图片/PDF 或看传输进度。SMB 表单在 W1 内完成，不依赖第三窗口。
- 窗口尺寸/位置记忆到 `settings.json`（用户调整后）；默认布局 W1 居中偏左 1.6 m、W2 在其右侧 0.35 m、同高；真机合成器实际排布以 Day3 联调回写。

### 4.2 状态共享与生命周期规则

- W1/W2 只 collect `FileCabinetController.state` 与发 intent（`openSource`/`navigate`/`openPreview`/`enqueueTransfer`/`delete...`），禁止 Composable 自建文件状态；SMB 连接对象按服务器配置 id 缓存在 `SourceRegistry`，连接状态进 StateFlow。
- W2 开关幂等：soak 中开关 30 次，用 `dumpsys activity activities`/`dumpsys window` 核对 Activity/WindowContainer 数恒定；Composable 内禁止 `new WindowContainer`。
- Activity `configChanges` 覆盖全部配置变化不重建；`OnBackInvokedCallback` 拦截手柄 B/Y 与系统返回：W1 内按路由栈回退，根页退出；W2 打开时 Back 先关 W2。
- SAF 选择器返回、系统设置返回、外部 App 返回后，W1 从 Controller 状态恢复当前源/目录/滚动位置（列表 key 与分页缓存保留）。
- 跨 WindowContainer 的原生拖拽在 SDK 6.3.4 的能力以真机验证为准；MVP 采用「拖拽起手即设置 `previewItem`/拖放目标 + W2 落点高亮」的语义等价方案（§3.3-F6），不把跨窗原生 DnD 作为验收硬依赖。

---

## 5. 架构

### 5.1 技术选型：Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose（选定），不选 WebSpatial

| 维度 | Kotlin Spatial Compose 6.3.4（选定） | WebSpatial React 2.0（`examples/webspatial-react` 路线） |
| --- | --- | --- |
| 系统能力直达 | SAF `DocumentsContract`/`DocumentFile`、`UsbManager`、`smbj`（JVM 库）、`PdfRenderer`、`ImageDecoder`、`NsdManager`、Android Keystore、FileProvider 全部可直接调用 | Web 运行时无法直接访问 SAF 树授权、USB host、smbj、PdfRenderer；必须自建 Android bridge/伴侣进程，等于双端维护，且 SAF 持久授权与 `content://` 分享在 Web 层无对等 API |
| 空间 UI 与多窗 | `DefaultWindowContainer` + 固定 id `WindowContainer` + Spatial Button/Slider/Text 与矩阵共用 Tokens/壳模式（WordSpace/TraceSpace/FocusSpace 已验证编译与装机） | WebSpatial 多窗/空间 CSS 可行（starter 已跑 Playwright），但文件管理器的密集列表、拖拽、中文 IME 与系统对话框仍要回原生层 |
| 眼手交互 | 系统 InteractionKit 注视/捏合 + Spatial 命中修饰；双手缩放用 HandTracking 或面板手势，矩阵已有触觉/输入降级封装 | 眼手事件经 Web 抽象；双手捏合距离映射需自行接 XR 输入，真机证据薄（CAPABILITY_MAP 记录 WebSpatial starter 仍缺设备证据） |
| 工期与许可 | 10–15 人日切片建立在矩阵壳与工具链上；依赖面全宽松 + PICO 专有 SDK（不入库二进制） | Node/npm 依赖链许可台账更长；网络/文件能力绕路；15 天切片不可行 |
| 何时 reconsider | — | 赛后「浏览器里输地址即可传文件」的 HTTP 传文件伴侣页可用普通网页/WebSpatial 做**手机端上传页**（NanoHTTPD 在头显侧起服务），不进入参赛 MVP，也不承载文件系统能力 |

结论：**SpatialFiles 主仓为原生 Kotlin Spatial Compose**；Web 仅作为赛后 HTTP 传文件的客户端页面形态。

### 5.2 模块与包结构

```
spatialfiles-xr/
├── LICENSE (Apache-2.0)  THIRD_PARTY_NOTICES.md  README.md
├── build.gradle.kts / gradle/libs.versions.toml / gradle wrapper
├── scripts/ (zero-leak-audit.sh, check-ip-gate.sh, verify-licenses.sh)
├── tools/spatial-lint/ (从 kit 复制的零依赖 Node 门禁)
└── app/src/main/
    ├── AndroidManifest.xml          # 两 WindowContainer meta、VIEW/SEND intent-filter、FileProvider、R1001 图标
    └── kotlin/io/github/boulea7/spatialfiles/
        ├── SpatialFilesApplication.kt
        ├── platform/   (SpatialFilesActivity、FileProvider、Haptics、Ime 辅助)
        ├── app/        (FileCabinetController、SessionState、导航路由)
        ├── i18n/       (FilesCopy 字符串表、AppLanguage、即时切换)
        ├── tokens/     (FilesTokens：与矩阵同体系的玻璃/留白/60dp 热区令牌)
        ├── domain/     (FileEntry、SourceKind、SortOrder、SmbError、PathUtils、ZipNameCodec 纯 Kotlin)
        ├── data/
        │   ├── store/  (SettingsStore、ServerStore、KeystoreCipher、原子 JSON+bak)
        │   ├── source/ (FileSource 接口；SafSource、GazeDropSource、UsbSafSource、SmbSource)
        │   ├── smb/    (SmbConnectionPool、SmbBrowser、SmbErrorAdvisor、中文建议表)
        │   ├── archive/(ZipLister、ZipExtractor，Commons Compress)
        │   ├── preview/(ImagePreviewDecoder、PdfPageRenderer、ThumbnailCache)
        │   └── transfer/(TransferManager、TransferTask、字节复制、SHA-256 校验)
        ├── ui/cabinet/ (CabinetWindow、SourceNav、FileList、Breadcrumb、SearchBar、ContextMenu、SmbForm、SettingsScreen)
        └── ui/preview/ (PreviewTransferWindow、ImageViewer、PdfViewer、ZipViewer、TransferList、DropTarget)
    ├── test/kotlin/    (JVM：PathUtils、SmbFormValidator、SmbErrorAdvisor、ZipNameCodec、ServerStore 编解码)
    └── androidTest/    (设备：SAF 往返、PdfRenderer 冒烟、QuietTestRunner)
```

- 分层依赖方向：`platform → ui → app(controller) → domain/data`；`domain` 纯 Kotlin 无 Android 依赖（路径/编码/错误映射可 JVM 单测）；`data` 的文件 IO 用接口注入根路径，JVM 测试用临时目录。
- 关键接口：`interface FileSource { val kind: SourceKind; suspend fun list(dir: FilePath): Page<FileEntry>; suspend fun stat(...); suspend fun createDir(...); suspend fun rename(...); suspend fun delete(...); suspend fun copyTo(...); fun openRead(entry): InputStream; }`，SAF/SMB 各自实现；UI 只认 `FileSource` 与 `FileEntry`，不直接碰 `DocumentsContract` 或 smbj。
- 线程：应用级 `CoroutineScope(SupervisorJob()+Dispatchers.Main.immediate)`；SAF/smbj/压缩/渲染全部 `Dispatchers.IO` 或单线程 executor；smbj 连接按服务器 id 单例、操作串行；禁止主线程网络/文件；`CancellationException` 重抛。
- 性能：目录分页 200/页 + 图片缩略图 Lru（≤64 张 320 px）；预览解码按视图尺寸采样；PDF 页位图 Lru ≤8 页并在翻页后回收；大目录不一次性构造全量列表。

### 5.3 存储权限路线：SAF 优先，MANAGE_EXTERNAL_STORAGE 列为赛后可选项

已核实的官方口径（来源：Android 官方《Manage all files on a storage device》与 `Manifest.permission` 参考页，2026-12-04 抓取）：

- Android 分区存储下，官方明确建议优先使用 **Storage Access Framework 或 MediaStore** 等隐私友好 API；`MANAGE_EXTERNAL_STORAGE` 提供「对外部存储的广泛访问」，其使用必须落在许可用途且**与应用核心功能直接相关**，官方列举的可申请类别正是 **File managers（文件管理器）、备份恢复、杀毒、文档管理、设备间迁移**等；申请方式为 manifest 声明 + `ACTION_MANAGE_ALL_FILES_ACCESS_PERMISSION` 跳系统设置 + `Environment.isExternalStorageManager()` 判定。
- Google Play 对该权限另有声明表单与审核限制（All files access 政策）；PICO 商店走自有 PXRC/Vibe Lab 审核（`docs/DISTRIBUTION_AND_STORE.md` 记录三项审核与 Android 16 审核脚本），未公开同等明文，但权限声明同样进入审核与隐私问卷；AnExplorer PICO 版那条「不能删除文件和改名」的 1 星，正是分区存储授权流程没做闭环的实证。
- **本产品决策**：12-19 切片与首发商店版全程 SAF 树授权（`ACTION_OPEN_DOCUMENT_TREE` + 持久读写授权），本地 `Download`/文档与 USB 卷（ExternalStorageProvider 暴露的卷）都走同一闭环；**不声明 `MANAGE_EXTERNAL_STORAGE`**。理由：① 大赛切片与开源仓库要最小权限、降低审核与用户警惕；② SAF 已覆盖文件管理器的核心增删改查与 USB；③ 规避商店对「所有文件访问」的额外审核不确定性。
- 代价与兜底：SAF 不能用裸 `java.io.File` 遍历、部分系统目录/隐藏目录与跨提供方批量操作受限、每卷需授权一次。赛后商店完整版若真机矩阵证明 SAF 无法覆盖目标场景（如特定 USB 读卡器/NTFS 卷、万级文件批量操作性能），再以「文件管理器核心功能」为由申请 `MANAGE_EXTERNAL_STORAGE`，在商店问卷如实说明、保留 SAF 路径作为默认，并在 SPEC 后半更新权限状态机与验收；无论哪条路线，删除/改名/授权失效的中文闭环都是验收硬项。
- 版本口径：构建基线沿用矩阵已验证的 `compileSdk=minSdk=targetSdk=35`；Space Pro 量产 PICO OS 6 底层为 Android 16，Day1 在真机用 `Build.VERSION.SDK_INT` 与 SAF/USB 行为实测回写；若 AGP/SDK 36 工具链稳定再升级，不改变 SAF 路线结论。

### 5.4 矩阵与外部边界

- **GazeDrop（MIT，独立仓 `gazedrop-xr`）**：无代码/构建依赖；稳定边界只有两个——落盘目录约定 `Downloads/GazeDrop`（其 README 原文）与 `VIEW/SEND` Intent；`gazedrop://beam` 深链仅用于可选跳转，不依赖其 daemon/端口。
- **NetSight MR（MIT，独立仓 `netsight-mr`）**：赛后 NAS 自动发现优先在本仓自研轻量链路（端侧 `NsdManager` 浏览 `_smb._tcp`/`_smb2._tcp` 与 WS-Discovery/SSDP 探测）；若 vendoring 其 `LanRadarDiscovery.kt` 等 Kotlin 发现代码，按 MIT 保留版权与 LICENSE/NOTICE；诊断建议表参考其「端口探测 + 错误码」思路独立编写；检测到 NetSight 已安装时可用 Intent 跳转其雷达做完整诊断，不做运行时服务依赖。
- **OpenStereoPlayer / PhotoSpace / TraceSpace**：只通过 `ACTION_VIEW` + `content://`（FileProvider/URI 授权）交接文件；视频不自行解码，图片可内置预览也可转交 PhotoSpace/TraceSpace；与 WordSpace/FocusSpace 共用设计令牌与触觉/ i18n 模式（各自仓 Apache-2.0，复制模式不复制包）。
- **不引入** Alist（AGPL-3.0，绝不内嵌；向导可文字建议用户自托管 Alist/OpenList + WebDAV）、Termux/JediTerm（终端归 SpatialTerm 另案）、任何 GPL/AGPL 代码。

---

## 6. 依赖与许可证表

原则：MVP 运行时依赖面保持全宽松许可（Apache-2.0 / MIT / BSD）或平台专有 SDK（按 PICO 开发者协议使用、不随仓再分发二进制）；LGPL/非 OSI 库只在赛后确有必要时以未修改依赖 + 声明方式引入，且默认不进参赛切片。下表「核实来源」均为 2026-12-04 本次写作时实际抓取的 GitHub LICENSE/官方页/Maven POM 或本机兄弟仓 LICENSE；RANKING §5.1 的许可红线表作为补充台账。

### 6.1 参赛切片（v1.0）实际依赖

| 依赖 | 锁定版本（基线） | 用途 | 许可证 | 核实来源（2026-12-04） |
| --- | --- | --- | --- | --- |
| PICO Spatial SDK `com.pico.spatial:bom` 及 core/foundation/ui.platform/ui.foundation/ui.design/ui.sense | BOM **6.3.4** | Spatial Compose 窗口、WindowContainer、眼手输入、主题控件 | **PICO 开发者协议专有 EULA**（非 OSI） | 矩阵已验证基线 `pico-space-pro-kit/examples/tracing-table/gradle/libs.versions.toml` 与 tracespace-SPEC §3.3；协议入口 `https://developer-cn.picoxr.com/agreement/`；AAR 从 `artifact.bytedance.com/repository/Volcengine` 拉取，**本仓不提交/不再分发 SDK 二进制**，README 写前置条件 |
| Kotlin stdlib / kotlinx-coroutines-android | Kotlin **2.1.20**；coroutines 随兼容版本（Day1 `./gradlew dependencies` 锁定） | 语言运行时、协程 | Apache-2.0 | `https://github.com/JetBrains/kotlin/blob/master/license/LICENSE.txt`（抓取为 Apache 2.0 全文）；`https://github.com/Kotlin/kotlinx.coroutines/blob/master/LICENSE.txt`（同） |
| AndroidX core-ktx / activity-compose / Compose 运行时 | core-ktx **1.13.0**、activity-compose **1.10.1**（Compose 版本随 Spatial BOM 对齐，排除冲突的 androidx.compose 传递件，同 tracespace 基线） | Activity、SAF launcher、FileProvider、Compose | Apache-2.0 | `https://github.com/androidx/androidx/blob/androidx-main/LICENSE.txt`（抓取为 Apache 2.0 全文）；Google Maven POM |
| **smbj** `com.hierynomus:smbj` | **0.14.0**（核验时 Maven 元数据最新 0.15.0；立项锁最新稳定并跑回归） | SMB2/3 连接、列目录、读写传输 | **Apache-2.0** | 仓库根无 LICENSE 文件、GitHub API 显示 NOASSERTION，但 `LICENSE_HEADER` 为「Licensed under the Apache License, Version 2.0」原文、`build.gradle` 发布块声明 `The Apache License, Version 2.0`；Maven Central `com/hierynomus/smbj/0.13.0/smbj-0.13.0.pom` `<licenses>` 声明 Apache-2.0（均今日抓取） |
| **Apache Commons Compress** `org.apache.commons:commons-compress` | **1.28.0** | ZIP 列表/解压（中文编码）；亦是 smbj 传递依赖 | **Apache-2.0** | `https://github.com/apache/commons-compress/blob/master/LICENSE.txt`（抓取为 Apache 2.0 全文）；Maven Central 元数据 release=1.28.0；smbj `build.gradle` 亦显式依赖 1.28.0 |
| Android 平台 API：`android.graphics.pdf.PdfRenderer`、`ImageDecoder`、`DocumentsContract`/`DocumentFile`、`UsbManager`、`NsdManager`、Android Keystore、`FileProvider` | 平台 API（minSdk 35；PdfRenderer 自 API 21） | PDF 渲染、图片解码、SAF/USB、（赛后）mDNS、凭据加密、文件分享 | Android SDK 许可；AOSP 实现为 Apache-2.0 | 官方参考页 `https://developer.android.com/reference/android/graphics/pdf/PdfRenderer`（今日抓取：`public final class PdfRenderer`，Added in API level 21）；Android SDK License Agreement |
| JUnit `junit:junit` | 4.13.2 | JVM 单测 | **EPL-1.0**（仅测试，不进 APK） | Maven Central `junit/junit/4.13.2/junit-4.13.2.pom` `<licenses>`：Eclipse Public License 1.0（今日抓取） |
| AndroidX test runner / ext-junit | 1.7.0 / 1.3.0 | 设备测试 | Apache-2.0 | AndroidX LICENSE（同上） |
| Node `tools/spatial-lint`、Python 图标脚本 | 仓内复制/系统 Python 标准库 | 静态门禁、R1001 图标 | 随 pico-space-pro-kit 仓许可（工具不进 APK）；自有脚本 | kit 仓 `tools/spatial-lint`（零 npm 依赖）；tracespace-SPEC §9 同口径 |
| UI 图标与字体（如采用资产库） | Lucide / Phosphor / Material Symbols | 线性图标 | Lucide **ISC**、Phosphor **MIT**、Material Symbols **Apache-2.0**；不打包第三方字体（用系统字体） | `docs/ASSET_LICENSE_POLICY.md` 许可台账；各图标仓 LICENSE（引入时逐件登记 `THIRD_PARTY_NOTICES.md`）；应用图标与全部界面图标优先原创 VectorDrawable |

### 6.2 赛后 P0 候选依赖（本步已预核许可，引入时走台账 + SHA/版本锁定）

| 依赖 | 计划用途 | 许可证 | 核实来源（2026-12-04 抓取） | 处置 |
| --- | --- | --- | --- | --- |
| `AgNO3/jcifs-ng` | SMB1 老路由器/硬盘盒兜底（smbj 不支持 SMB1） | **LGPL-2.1** | `https://github.com/AgNO3/jcifs-ng/blob/master/LICENSE`（抓取为 GNU LGPL v2.1 全文） | 默认不引入；确需时仅以未修改 JAR/AAR 依赖，NOTICE 附 LGPL 文本、源码获取与可替换声明，独立模块 |
| `square/okhttp` | WebDAV/HTTP 客户端 | Apache-2.0 | `https://raw.githubusercontent.com/square/okhttp/master/LICENSE.txt`（Apache 2.0 全文） | 赛后 WebDAV 模块 |
| `apache/commons-net` | FTP 客户端 | Apache-2.0 | `https://github.com/apache/commons-net/blob/master/LICENSE.txt`（Apache 2.0 全文） | 赛后 FTP 模块 |
| `mwiede/jsch` | SFTP 客户端 | **BSD-3-Clause**（其 LICENSE 说明旧版 LGPL、后转 BSD-style） | `https://github.com/mwiede/jsch/blob/master/LICENSE.txt`（BSD 三条款原文） | 赛后 SFTP 模块 |
| `NanoHttpd/nanohttpd` | 头显侧 HTTP 传文件服务（浏览器上传/下载） | **BSD-3-Clause** | `https://github.com/NanoHttpd/nanohttpd/blob/master/LICENSE.md`（Paul S. Hawke 等 BSD 条款原文） | 赛后 Device Connect；不暴露敏感目录 |
| `srikanth-lingala/zip4j` | 加密 ZIP/更强压缩 | Apache-2.0 | `https://github.com/srikanth-lingala/zip4j/blob/master/LICENSE`（Apache 2.0 全文） | 仅在 Commons Compress 不满足加密 ZIP 时引入 |
| `magnusja/libaums` | FAT 格式 U 盘底层直读（备选） | Apache-2.0 | `https://github.com/magnusja/libaums/blob/master/LICENSE`（Apache 2.0 全文） | MVP 走 SAF/系统 vold；exFAT/NTFS 不捆绑 ntfs-3g（GPL） |
| `TomRoush/PdfBox-Android` | PDF 高级渲染/批注兜底 | Apache-2.0 | `https://github.com/TomRoush/PdfBox-Android/blob/master/LICENSE.txt`（Apache 2.0 全文） | MVP 用系统 PdfRenderer；批注列赛后 |
| `coil-kt/coil` | 图片加载（可选） | Apache-2.0 | `https://github.com/coil-kt/coil/blob/main/LICENSE.txt`（Apache 2.0 全文） | MVP 用 `ImageDecoder` + 自写 Lru，不引入 |
| `junrar/junrar` | RAR 解压（可选） | **UnRAR 自由软件许可（非 OSI）**：可免费用于 RAR 解压分发，不得用于重建 RAR 压缩器 | `https://github.com/junrar/junrar/blob/master/LICENSE`（抓取为 UnRAR license 原文） | 只做解压 + 附许可声明；或不支持 RAR |
| `Boulea7/netsight-mr` Kotlin 发现代码 | mDNS/SSDP/WS-Discovery 与诊断思路复用 | **MIT** | 本机 `/Users/ln/Developer/Personal/netsight-mr/LICENSE`（`MIT License, Copyright (c) 2026 NetSight MR Contributors`）；README License 节 | vendoring 代码保留版权与 MIT 全文；优先自研、按需复制 |
| `Boulea7/gazedrop-xr` 接口约定 | `Downloads/GazeDrop` 目录与 VIEW/SEND 边界 | **MIT** | 本机 `/Users/ln/Developer/Personal/gazedrop-xr/LICENSE`（MIT, Copyright (c) 2026 GazeDrop XR Contributors）；README 第 18、76、90 行 | 仅约定目录/Intent，无代码依赖 |
| `1hakr/AnExplorer` | 功能清单与架构参考；可选 fork 基线 | **Apache-2.0** | 今日抓取 `https://raw.githubusercontent.com/1hakr/AnExplorer/master/LICENSE.txt`（Apache 2.0 全文）+ README License 节；GitHub API license=apache-2.0；开源代码为 compileSdk 28 的 v4.x 冻结谱系 | 保留 LICENSE/NOTICE、声明修改、改名换图标；**商标/图标不授权**；6.x 商业版不取证不复制 |
| `Pico-Developer/PICO-Spatial-SDK-Sample-*` | Spatial Compose 多窗/UI API 用法参考 | 样例 `LICENSE.txt` 为 Apache-2.0（Copyright 2026 PICO） | RANKING §5.1 已逐仓核验（2026-12-04） | 可参考/复用样例代码并保留 NOTICE；SDK 本体仍为专有 EULA |

**明确不引入**：任何 GPL/AGPL 库（Alist AGPL-3.0、Termux GPL-3.0、ntfs-3g GPL-2.0 等，见 RANKING §5.1 红线表）；Cling/jUPnP（CDDL/LGPL）DLNA 栈本期不需要，赛后若做 DLNA 优先自研 SSDP/SOAP；不引入崩溃/统计/广告 SDK。

### 6.3 许可核验动作（Day1 与提交前各一次）

1. `./gradlew :app:dependencies --configuration debugRuntimeClasspath > build/deps.txt`，`scripts/verify-licenses.sh` 扫描坐标与许可，确认参赛切片运行时无 copyleft；赛后新增 LGPL/非 OSI 依赖须在本文件与 `THIRD_PARTY_NOTICES.md` 同步处置说明。
2. 每个第三方依赖在 `THIRD_PARTY_NOTICES.md` 列名称、版本、许可、来源 URL；vendored 的 NetSight/AnExplorer 代码保留原 LICENSE 与版权头，修改点用 `// SPATIALFILES-PATCH:` 注释登记。
3. `scripts/check-ip-gate.sh` 扫描产品仓（含资源、测试、README、文案）无 `AnExplorer/DWorkS/ dev.dworks` 包名、对标应用名、商标词与第三方 IP；`scripts/zero-leak-audit.sh` 扫描无私网 IP、设备序列号、凭据、个人主机信息。
4. `.gitignore` 含 `*.aar`、`build/`、`.gradle/`、`local.properties`；不把 PICO SDK 二进制或 `~/.gradle` 缓存提交；发布 APK 给评委/商店属于 PICO SDK EULA 允许的发布行为。

<!-- 前半（标题/摘要 + §1–§6）完。后半 §7 起（领域模型与状态机、存储权限状态机与 SAF/USB 细则、持久化与加密、性能预算、30 分钟 Soak、测试与门禁、10–15 人日排期、风险与合规、验收清单）由后续步骤追加；全篇目标 ≤450 行。 -->
