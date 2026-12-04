# SpatialFiles 空间文件柜 · PICO 商店上架文案包（中英）

- 用途：PICO Store / PICO Vibe Lab 开发者表单与商店详情页文案，含应用名、副标题、短描述、长描述、关键词、首发版本说明、审核员备注、年龄分级要点、权限说明、详情图标题，中英各一份。
- 适用版本：SpatialFiles（空间文件柜）versionName `1.0.0`，包名 `io.github.boulea7.spatialfiles`，面向 PICO Space Pro / PICO Spatial SDK 6.3.4（来源：`/Users/ln/Developer/Personal/spatialfiles-xr/README.md` 第 3 行；`/Users/ln/Developer/Personal/spatialfiles-xr/vibelab.yaml` 第 16-21、47-48、90-98 行）。
- 事实边界：功能描述只对应 v1.0.0 实际交付范围（SAF / U 盘 / GazeDrop、双窗预览、五态传输、中英双语、无障碍设置）。SMB / NAS 真实连接按规格闸门顺延 v1.1；v1.0 不声明 `INTERNET`、生产导航无 SMB 入口（来源：`/Users/ln/Developer/Personal/spatialfiles-xr/README.md` 第 15 行；`/Users/ln/Developer/Personal/spatialfiles-xr/docs/PRIVACY.md` 第 24、50-59 行）。
- 占位符（需发行方填写，本包不编造）：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`。公开反馈渠道可用仓库 Issues：<https://github.com/Boulea7/spatialfiles-xr/issues>（来源：`/Users/ln/Developer/Personal/spatialfiles-xr/docs/PRIVACY.md` 第 6、65 行）。
- 平台表单依据：PICO PXRC 的 App Information Review 要求本地化中/英名称、简介、更新说明、截图/视频、年龄分级与隐私政策（来源：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/DISTRIBUTION_AND_STORE.md` 第 131-135 行）。`vibelab.yaml` 的 `description` 字段规则为 1-1000 字符，Markdown 仅允许 H1-H3、加粗、有序/无序列表、超链接、代码块（来源：`/Users/ln/Developer/Personal/spatialfiles-xr/vibelab.yaml` 第 22-23 行）。各网页表单的具体字数上限以提交时表单为准（待核）。

---

# 第一部分 · 简体中文文案

## 1. 应用名

- 中文名称（表单中文名字段）：**空间文件柜**
- 英文名称（表单 English name / 商店英文名）：**SpatialFiles**
- 完整展示名（标题位可选）：**空间文件柜 SpatialFiles**
- 包名（技术字段，不对用户展示）：`io.github.boulea7.spatialfiles`

依据：`vibelab.yaml` 第 20 行 `name: "空间文件柜"`；README 第 1 行标题「SpatialFiles · 空间文件柜」；PXRC 要求本地化中/英名称（`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/DISTRIBUTION_AND_STORE.md` 第 133 行）。

## 2. 副标题 / Slogan

推荐副标题（消费者语言，不含 SAF 等实现术语）：

> 在 PICO 空间里管理你的本地文件：授权文件夹与 U 盘随手浏览，图片、PDF、ZIP 双窗预览，复制移动进度看得见。

备选短副标题：

> PICO 头显里的本地文件柜：授权访问、双窗预览、安心传输。

Vibe Lab 清单现用 slogan（含 SAF / GazeDrop 术语，适合开发者通道清单，不建议直接用于面向消费者的商店副标题）：

> PICO 空间里的本地文件柜：SAF / U 盘 / GazeDrop 授权访问，双窗预览与传输。

依据：现用 slogan 原文见 `vibelab.yaml` 第 21 行；商店海报文案刻意只用用户价值语言、不出现 SAF 等实现词汇（`/Users/ln/Developer/Personal/spatialfiles-xr/store/README.md` 第 201-207 行）。

## 3. 短描述

推荐短描述（约 90 个汉字，适合商店简介首行 / 搜索摘要）：

> 空间文件柜是一款纯本地的 PICO 空间文件管理应用：经你授权访问下载文件夹与 U 盘，支持网格/列表浏览、搜索排序、图片/PDF/ZIP/文本预览，以及带进度的复制移动。无账号、无网络权限、无广告，文件只留在你的设备上。

更短版本（约 45 字，适合严格字数字段）：

> 纯本地的 PICO 空间文件柜：授权访问文件夹与 U 盘，双窗预览图片/PDF/ZIP，传输进度实时可见。

依据：v1.0 功能范围见 README 第 9-15 行；「v1.0 不声明 INTERNET、无账号、无云同步、无统计、无广告」见 `vibelab.yaml` 第 32 行与 `docs/PRIVACY.md` 第 45-47 行。

## 4. 长描述

以下为可直接粘贴的中文长描述（Markdown；提交 Vibe Lab CLI 时注意 `description` 为 1-1000 字符且仅允许 H1-H3、加粗、列表、链接、代码块）：

【PICO Space Program 参赛作品】

空间文件柜（SpatialFiles）是面向 PICO Space Pro / Vibe Lab 的原生空间文件管理应用，用 Kotlin 与 PICO Spatial SDK 6.3.4 Spatial Compose 构建。界面为白色液态玻璃风格，默认简体中文，可一键切换 English。

**你可以用它做什么**

- **管理授权的本地文件夹**：通过系统存储访问框架（SAF）亲手选择「下载」或任意文件夹，授予读写权限并持久保存，重启应用后自动恢复；也可授权访问 U 盘 / 外接存储卷，授权失效时出现重新授权提示。
- **GazeDrop 收件箱**：在已授权的 Download 树下使用约定的 `GazeDrop` 目录；其他应用或系统分享把图片、PDF、ZIP、文本等文件投递过来时，可直接进入独立预览窗。
- **双窗预览**：主窗负责浏览（网格/列表、搜索、名称/时间/大小排序、面包屑、新建文件夹、重命名、删除）；独立预览窗支持图片捏合缩放、旋转、平移与键盘快捷键，PDF 翻页，ZIP 目录树展开与条目预览/提取，以及文本、视频类型预览。
- **复制与移动**：五态传输队列（排队 / 进行 / 完成 / 失败 / 取消），真实复制带进度，支持跳过/覆盖、移动后删除源文件与失败分类；可经系统选择器「用其他应用打开」文件。
- **为空间交互与无障碍设计**：统一注视高亮与捏合提交、可点区域 ≥60dp、手柄返回拦截；提供降低透明度实底模式、三档字号、减弱动效（加载指示变为静态图标），触觉与提示音可关闭。

**隐私与权限**

v1.0 不声明网络权限，不申请「所有文件访问」，无账号、无云同步、无统计、无崩溃上报、无广告，`allowBackup=false`。应用只能访问你明确授权的文件夹；完整中英双语隐私政策见 `{{隐私政策网址}}`（仓库内路径 `docs/PRIVACY.md`）。

**关于 SMB / NAS**

SMB / NAS 局域网连接（表单、校验、全角拦截、诊断建议、已保存服务器）已完成离线基础，但真实连接按范围计划顺延至 **v1.1**；v1.0 版本中没有 SMB 入口，也不申请网络权限。

依据：功能与数据链路见 `/Users/ln/Developer/Personal/spatialfiles-xr/README.md` 第 9-17 行；本长描述与 `vibelab.yaml` 第 24-33 行 `description` 同源并按商店阅读顺序重组；隐私表述见 `docs/PRIVACY.md` 第 16、24、45-47 行；SMB 顺延见 README 第 15 行与 PRIVACY.md 第 50-59 行。

## 5. 关键词

中文关键词（逗号分隔，供关键词字段 / 搜索优化；按表单字数上限截取）：

`文件管理, 文件浏览器, 空间文件柜, PICO, PICO Space Pro, XR, VR, 头显文件, 本地文件, 下载文件夹, U盘, USB存储, GazeDrop, PDF阅读器, ZIP解压, 图片预览, 文件传输, 复制移动, 无障碍, 中英双语`

选词依据：均为 v1.0 已交付能力或目标平台名称（README 第 3、11-14 行；`vibelab.yaml` 第 20-21、36 行）。**不建议**在 v1.0 关键词中使用 `SMB`、`NAS`、`局域网共享`：真实连接顺延 v1.1，列入会造成搜索承诺与实际功能不符（依据：README 第 15 行；`store/README.md` 第 17-29 行）。v1.1 发布后再追加。

## 6. 首发版本说明（1.0.0）

可直接粘贴的「更新说明 / What's New」中文文案：

> 空间文件柜首个公开版本 1.0.0：
> - 接通真实本地文件链路：授权 Download 或任意文件夹（SAF 目录树 + 持久读写授权），重启自动恢复来源；支持 U 盘 / 外接存储卷授权与授权失效重授提示。
> - GazeDrop 收件箱：约定目录 Download/GazeDrop，支持系统分享（ACTION_VIEW / ACTION_SEND）把图片、PDF、ZIP、文本等直达预览；「用其他应用打开」经 FileProvider 临时授权。
> - 独立预览窗：图片手势与键盘变换（缩放/旋转/平移仅作用于图像层）、PDF 翻页、ZIP 目录树浏览与条目预览/提取、文本与视频预览、文件信息对话框。
> - 复制 / 移动：五态传输队列与真实进度，支持跳过/覆盖、移动后删源、失败分类与取消。
> - 全量中英双语（200+ 文案键），默认简体中文、一键切换 English。
> - 无障碍：降低透明度实底模式、三档字号、减弱动效、≥60dp 热区、统一注视高亮、手柄返回拦截；触觉与音效可关闭。
> - 隐私优先：本版本不申请网络权限，不申请所有文件访问，无账号、无统计、无广告。
> - 诚实说明：SMB / NAS 真实连接为 v1.1 计划功能，本版本不含 SMB 入口与网络权限；仓库中保留的 SMB 表单与诊断界面为 v1.1 离线基础，不会发起任何连接。

依据：与 `vibelab.yaml` 第 49-58 行 `version.notes` 同源并补充 SMB 诚实声明；验证情况见 README 第 86 行（160 个 Gradle JVM/Robolectric 测试全部通过）。

## 7. 审核员备注（Reviewer Notes）

建议填入表单「审核备注 / Review notes」（中文；若表单仅接受英文，使用第二部分对应英文版）：

> 建议在 PICO Space Pro 头显上按以下路径审核：
> 1. 启动「空间文件柜」→ 首启引导点击选择文件夹 → 在系统 SAF 选择器中选择「下载 / Download」并授权；
> 2. 主窗浏览文件网格，切换列表视图，试用搜索与按名称/时间/大小排序，用面包屑返回；
> 3. 新建文件夹、重命名、删除（删除有二次确认）；
> 4. 打开一张图片进入独立预览窗：捏合/拖拽/双击或键盘 + / - / 0 / 方向键变换；打开 PDF 翻页；打开 ZIP 展开目录树并预览条目；
> 5. 复制或移动一个文件，在传输列表查看排队/进行/完成/失败/取消五态与进度；
> 6. 在系统分享面板选择一个图片/PDF/ZIP/文本文件，用「空间文件柜」打开（GazeDrop / ACTION_SEND、ACTION_VIEW 路径）；
> 7. 设置中切换 English、调整字号、开关降低透明度与减弱动效、开关触觉/音效，并打开「隐私说明」。
>
> 审核关注点：
> - 本版本（1.0.0）合并后的 AndroidManifest 不含 `android.permission.INTERNET`，应用在系统层面无法发起网络连接，请在系统应用权限页核对。
> - 存储访问全部经系统 SAF 目录树授权；应用不申请 `MANAGE_EXTERNAL_STORAGE` 或传统 READ/WRITE_EXTERNAL_STORAGE；授权可在系统设置撤销。
> - v1.0 生产导航中没有 SMB / NAS 入口；仓库与截图目录中的 `real-smb-*` 界面是 v1.1 预留功能的回归测试素材，不用于 v1.0 商店物料，也无法从应用内到达。
> - 商店详情图由真实 Compose 界面在 JVM（Robolectric + Roborazzi）渲染合成；截图中的文件名与主机名（如 nas.demo）为离线确定性测试夹具，不对应真实设备或个人信息。
> - 隐私政策（中英双语）：`{{隐私政策网址}}`；反馈渠道：GitHub Issues <https://github.com/Boulea7/spatialfiles-xr/issues> 或 `{{联系邮箱}}`；发行主体：`{{发行主体}}`。

依据：测试路径与真实流程来自 README 第 11-15、19-49 行；无 INTERNET 与权限清单来自 `docs/PRIVACY.md` 第 20-25 行；SMB 素材用途来自 `store/README.md` 第 17-29、152-158 行；审核项框架来自 kit 仓 `docs/DISTRIBUTION_AND_STORE.md` 第 131-145 行。头显真机验收记录本包未引用，提交前请按 kit 仓 `docs/DEVICE_ACCEPTANCE_SPEC.md` 实测并补充（待核）。

## 8. 年龄分级要点

按 PICO / IARC 类年龄分级问卷的作答要点（依据 v1.0 实际属性；最终等级以平台问卷与发行主体提交结果为准，待核）：

- 应用类别：工具 / 文件管理（`vibelab.yaml` 第 37 行 `category: application`）。
- 不含任何内置游戏、影视、音乐、图书等内容；展示的文件全部来自用户本人授权的文件夹或系统分享。
- 无用户生成内容社区、无公开内容发布、无聊天/社交功能；GazeDrop 仅在本地接收系统分享的单个文件。
- v1.0 无网络权限：无在线互动、无广告、无应用内购买、无业务外链入口（仓库 URL 仅出现在商店物料脚本参数与文档中）。
- 无账号、无个人资料；不申请位置、相机、麦克风、通讯录、日历、身体/手部/眼部追踪等运行时权限（PRIVACY.md 第 25 行）。
- 删除/重命名等破坏性操作仅作用于用户授权目录，且有二次确认（README 第 48 行）。
- 问卷若问及「用户可访问内容」：文件管理器可打开用户自行放入的任意类型文件，属于用户自有内容；应用本身不提供、不审核、不分发内容，建议在问卷备注中如实说明。
- 预期方向为全年龄 / 3+ 类评级；**具体分级结论待 PICO 年龄分级问卷提交后确认（待核）**。

## 9. 权限说明（商店权限字段 / 隐私问卷用）

可直接粘贴的权限说明（中文）：

> 空间文件柜 v1.0.0 仅申请完成文件管理所必需的访问能力：
> 1. 文件夹读写（SAF）：通过系统存储访问框架目录选择器，由用户选择要管理的文件夹（如「下载」），应用仅访问该授权目录及其内容，并以持久授权在重启后恢复；用户可随时在系统设置中撤销。
> 2. U 盘 / 外接存储：经系统 ExternalStorageProvider 目录树授权访问 U 盘卷；`android.hardware.usb.host` 仅声明为非必需硬件特性（required="false"）。
> 3. 文件分享：内置 FileProvider 仅暴露 `cache/shared/` 与 `files/spatialfiles/transfers/` 两个目录；「用其他应用打开」时向目标应用授予单个 URI 的临时读权限。
> 4. 网络：v1.0 不声明 INTERNET 权限，应用在系统层面无法联网；SMB/NAS 网络功能计划于 v1.1 引入，届时将单独声明网络权限并更新隐私政策。
> 5. 不申请「所有文件访问」（MANAGE_EXTERNAL_STORAGE）及传统 READ/WRITE_EXTERNAL_STORAGE；不申请位置、相机、麦克风、通讯录、日历、追踪等运行时权限。
> 应用不收集个人数据，无统计、无崩溃上报、无广告；数据仅存于应用私有目录且 allowBackup=false。隐私政策：`{{隐私政策网址}}`。

依据：`docs/PRIVACY.md` 第 18-41 行（权限范围、本地存储、分享）；README 第 11-15 行（SAF 接线、FileProvider 暴露范围、合并清单无 INTERNET）。

## 10. 详情图标题（Detail Image Titles）

已交付 4 张 2560×1440 详情图（`store/detail-1.jpg` … `detail-4.jpg`，均由真实 Compose 渲染合成），建议标题与一句话说明：

| 图位 | 对应真实界面 | 中文标题 | 中文一句话说明 |
| --- | --- | --- | --- |
| detail-1 | `real-preview-image-zh.png` | 双窗协作：主窗浏览，预览窗看大图 | 网格/列表管理文件，独立窗口缩放旋转图片，传输状态实时可见 |
| detail-2 | `real-preview-pdf-zh.png` | PDF 文档，头显里直接看 | 不用切换应用，在空间预览窗翻页阅读 PDF |
| detail-3 | `real-preview-zip-tree-zh.png` | ZIP 浏览与解压 | 目录树逐层展开，选中条目直接预览，也可整包提取 |
| detail-4 | `real-gazedrop-inbox-zh.png` | GazeDrop 收件箱，分享即达 | 其他应用分享的图片、PDF、ZIP、文本，一键打开预览 |

可选追加图位（若扩展到 detail-5…7，素材已存在于 `store/screens/`）：

- detail-5 候选（`real-first-run-zh.png`）：「首次打开，只授权你选的文件夹」——说明 SAF 授权、不申请所有文件访问、可撤销。
- detail-6 候选（`real-settings-display-zh.png`）：「看得舒服：实底模式、三档字号、减弱动效」——无障碍设置。
- detail-7 候选（`real-cabinet-list-zh.png` / `real-info-dialog-zh.png`）：「列表视图与文件信息，类型大小时间一目了然」。

注意：`real-smb-*` 截图实为 **5 张**（`real-smb-form-zh.png`、`real-smb-form-opaque-zh.png`、`real-smb-fullwidth-zh.png`、`real-smb-advice-zh.png`、`real-smb-saved-zh.png`；`store/screens/` 磁盘文件、git 跟踪清单与 `StoreScreenScreenshotTest` 枚举均为 5 张；`store/README.md` 第 17、153 行散文所称「6 张」与其自身表格（第 142-145 行）及实际资产不符），为 v1.1 预留素材，**不要**用于 v1.0 详情图或宣传（来源：`store/README.md` 第 17-29、152-158 行）。

---

# Part 2 · English copy

## 1. App name

- English store name (English name field): **SpatialFiles**
- Chinese localized name (中文名称 field): **空间文件柜**
- Full display name (optional title slot): **SpatialFiles · 空间文件柜**
- Package name (technical field, not shown to users): `io.github.boulea7.spatialfiles`, version `1.0.0`

Sources: `vibelab.yaml` line 20 (`name: "空间文件柜"`); README line 1 title; PXRC requires localized Chinese/English names (`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/DISTRIBUTION_AND_STORE.md` line 133).

## 2. Subtitle / Slogan

Recommended subtitle (consumer language, no implementation jargon):

> Your local file cabinet in PICO: browse authorized folders and USB drives, preview images, PDFs and ZIPs in a second window, and watch every copy move with progress.

Shorter alternative:

> A local file cabinet for your PICO headset: authorized access, dual-window preview, worry-free transfers.

Current Vibe Lab manifest slogan (contains SAF / GazeDrop terms; suited to the developer channel manifest, not the consumer-facing store subtitle):

> A local file cabinet inside PICO Space: authorized SAF / USB / GazeDrop access with dual-window preview and transfers.

Sources: current slogan verbatim at `vibelab.yaml` line 21; store artwork deliberately uses user-value language only and excludes implementation vocabulary such as SAF (`/Users/ln/Developer/Personal/spatialfiles-xr/store/README.md` lines 201-207).

## 3. Short description

Recommended short description (about 330 characters / 59 words; fits the store summary / search snippet):

> SpatialFiles is a fully on-device spatial file manager for PICO. Authorize the folders you want, such as Downloads, or a USB drive, then browse in grid or list, search and sort, and preview images, PDFs, ZIPs and text. Copy and move files with live progress. No account, no network permission, no ads — your files stay on your device.

Shorter version (about 150 characters / 23 words, for tightly limited fields):

> A fully local file cabinet for PICO: browse authorized folders and USB drives, preview images/PDF/ZIP in a separate window, with live transfer progress.

Sources: v1.0 scope in README lines 9-15; "v1.0 declares no INTERNET, no accounts, no cloud sync, no analytics, no ads" at `vibelab.yaml` line 32 and `docs/PRIVACY.md` lines 45-47.

## 4. Long description

Paste-ready English long description for the PICO Store English web form (Markdown; the Vibe Lab CLI `description` field takes the Chinese text in `vibelab.yaml` (the same source as Part 1 §4, 965 characters) and is capped at 1-1000 characters with only H1-H3, bold, lists, links and code blocks — the English block below is about 2,500 characters and is not for that CLI field; the English web-form character limit is to be confirmed at submission, 待核):

【PICO Space Program submission】

SpatialFiles (空间文件柜) is a native spatial file management app for PICO Space Pro / Vibe Lab, built with Kotlin and PICO Spatial SDK 6.3.4 Spatial Compose. It has a white liquid-glass interface, defaults to Simplified Chinese, and switches to English in one tap.

**What you can do**

- **Manage authorized local folders**: pick the Downloads folder or any directory yourself through the system Storage Access Framework (SAF). Read/write grants are persisted with `takePersistableUriPermission`, so sources restore automatically after restart. USB drives and external storage volumes are authorized through the system tree picker; expired grants show a re-authorization prompt.
- **GazeDrop inbox**: a fixed `GazeDrop` subfolder inside an authorized Download tree. When another app or the system share sheet sends images, PDFs, ZIPs or text, the file opens directly in the independent preview window.
- **Dual-window preview**: the main window handles browsing (grid/list, search, sorting by name/date/size, breadcrumbs, new folder, rename, delete). The preview window supports pinch zoom, rotate and pan for images (transforms apply to the image layer only) plus keyboard shortcuts, PDF paging, expandable ZIP trees with entry preview and extraction, and text/video preview.
- **Copy and move**: a five-state transfer queue (queued / in progress / completed / failed / canceled) with real copy progress, skip/overwrite, source deletion after move, and failure classification. Open files in other apps through the system chooser via FileProvider with temporary read grants.
- **Spatial interaction and accessibility**: unified gaze hover highlight with pinch-to-commit, hit targets of at least 60dp, controller back interception; a reduce-transparency solid-surface mode, three font sizes, reduce-motion (loading indicators become static icons), and toggleable haptics and sound cues.

**Privacy and permissions**

The v1.0 manifest declares no `INTERNET` permission, does not request All Files Access, and has no accounts, cloud sync, analytics, crash reporting or ads; `allowBackup=false`. The app can only access folders you explicitly authorize. The bilingual privacy policy is at `{{隐私政策网址}}` (in-repo path `docs/PRIVACY.md`).

**About SMB / NAS**

SMB / NAS LAN connections — forms, validation, full-width character interception, diagnostics advice and saved servers — are built as offline groundwork, but real connections are deferred to **v1.1** under the scope gate. v1.0 ships no SMB entry and no network permission.

Sources: features and data links in `/Users/ln/Developer/Personal/spatialfiles-xr/README.md` lines 9-17; this description is reorganized from the same source as `vibelab.yaml` lines 24-33; privacy statements from `docs/PRIVACY.md` lines 16, 24, 45-47; SMB deferral from README line 15 and PRIVACY.md lines 50-59.

## 5. Keywords

English keywords (comma-separated; trim to the form's character limit):

`file manager, file browser, spatial files, PICO, PICO Space Pro, XR, VR, headset files, local files, Downloads folder, USB drive, external storage, GazeDrop, PDF reader, ZIP extractor, image viewer, file transfer, copy move, accessibility, bilingual Chinese English`

Selection basis: every term names a shipped v1.0 capability or the target platform (README lines 3, 11-14; `vibelab.yaml` lines 20-21, 36). Do **not** add `SMB`, `NAS` or `LAN share` keywords in v1.0: real connections are deferred to v1.1, and listing an unreleased feature would mismatch the reviewable build (sources: README line 15; `store/README.md` lines 17-29). Add them after v1.1 ships.

## 6. First-release notes (version 1.0.0)

Paste-ready "What's New" English copy:

> SpatialFiles first public release, version 1.0.0:
> - Real local file chain: authorize Downloads or any folder through the SAF tree picker with persistent read/write grants; sources restore automatically on restart; USB / external volumes are supported with re-authorization prompts.
> - GazeDrop inbox: fixed Download/GazeDrop convention; system share intents (ACTION_VIEW / ACTION_SEND) open images, PDFs, ZIPs and text directly in the preview window; "Open with other apps" uses FileProvider with temporary grants.
> - Independent preview window: image gestures and keyboard transforms (zoom/rotate/pan apply to the image layer only), PDF paging, ZIP tree browsing with entry preview and extraction, text and video preview, and a file info dialog.
> - Copy / move: five-state transfer queue with real progress, skip/overwrite, delete-source-after-move, failure classification and cancel.
> - Full Simplified Chinese / English bilingual UI (200+ copy keys), default Chinese with a one-tap English switch.
> - Accessibility: reduce-transparency mode, three font scales, reduce motion, 60dp minimum hit targets, unified gaze hover highlight, controller back interception; haptics and sound cues can be disabled.
> - Privacy first: this release requests no network permission and no All Files Access; no accounts, no analytics, no ads.
> - Honest scope note: SMB / NAS real connections are planned for v1.1. This version ships no SMB entry and no network permission; the retained SMB form and diagnostics UI are offline v1.1 groundwork and make no connections.

Sources: same source as `vibelab.yaml` lines 49-58 (`version.notes`) with the explicit SMB statement; verification status at README line 86 (160 Gradle JVM/Robolectric tests pass).

## 7. Reviewer notes (English)

> Suggested review path on a PICO Space Pro headset:
> 1. Launch SpatialFiles → on the first-run guide tap choose folder → select Downloads (or any folder) in the system SAF picker and grant access.
> 2. Browse the file grid; switch to list view; try search and sorting by name/date/size; navigate with breadcrumbs.
> 3. Create a folder, rename an item, delete an item (destructive actions show a confirmation).
> 4. Open an image in the separate preview window: pinch/drag/double-tap or keyboard + / - / 0 / arrow keys; page through a PDF; open a ZIP, expand the tree and preview an entry.
> 5. Copy or move a file and inspect the five-state transfer list (queued / in progress / completed / failed / canceled) with progress.
> 6. From the system share sheet, share an image/PDF/ZIP/text file to SpatialFiles (GazeDrop / ACTION_SEND / ACTION_VIEW path).
> 7. In Settings switch to English, change font size, toggle reduce-transparency and reduce-motion, toggle haptics/sound, and open the Privacy note.
>
> Reviewer focus points:
> - The merged v1.0 AndroidManifest contains no `android.permission.INTERNET`; the app cannot open any network connection at platform level. Please verify in system app permissions.
> - All storage access goes through system SAF tree grants; the app does not request `MANAGE_EXTERNAL_STORAGE` or legacy READ/WRITE_EXTERNAL_STORAGE; grants are revocable in system Settings.
> - The v1.0 production navigation has no SMB / NAS entry. The `real-smb-*` screenshots in the repository are regression assets for the reserved v1.1 feature; they are not used in v1.0 store materials and are not reachable inside the shipped app.
> - Store detail images are composited from real Compose screens rendered on the JVM (Robolectric + Roborazzi). File names and host names such as `nas.demo` are offline deterministic fixtures and do not correspond to real devices or personal information.
> - Bilingual privacy policy: `{{隐私政策网址}}`; feedback via GitHub Issues <https://github.com/Boulea7/spatialfiles-xr/issues> or `{{联系邮箱}}`; publisher: `{{发行主体}}`.

Sources: test path and real flows from README lines 11-15 and the screen list lines 19-49; permission facts from `docs/PRIVACY.md` lines 20-25; SMB asset usage from `store/README.md` lines 17-29 and 152-158; review framework from kit repo `docs/DISTRIBUTION_AND_STORE.md` lines 131-145. On-device acceptance records are not cited in this package; run the kit repo `docs/DEVICE_ACCEPTANCE_SPEC.md` checklist before submission and attach results (to be verified).

## 8. Age-rating key points

Answer points for the PICO / IARC-style age-rating questionnaire (based on actual v1.0 properties; the final rating is subject to the platform questionnaire and the publisher's submission — to be confirmed):

- Category: Utility / File management (`vibelab.yaml` line 37, `category: application`).
- No built-in games, films, music or books; every displayed file comes from folders the user authorized or from system shares.
- No UGC community, no public posting, no chat or social features; GazeDrop only receives a single shared file locally.
- v1.0 has no network permission: no online interaction, no ads, no in-app purchases, no business external-link entry points (the repository URL appears only in store-asset script parameters and documentation).
- No accounts or profiles; no location, camera, microphone, contacts, calendar or body/hand/eye tracking runtime permissions (PRIVACY.md line 25).
- Destructive actions (delete/rename) are scoped to authorized directories and require confirmation (README line 48).
- If the questionnaire asks about accessible content: as a file manager the app can open arbitrary user-owned files the user places themselves; the app does not provide, moderate or distribute content. State this in the questionnaire remarks.
- Expected direction: All ages / 3+ style rating; the exact classification is pending the PICO age-rating questionnaire (to be verified).

## 9. Permission explanation (store permission field / privacy questionnaire)

Paste-ready English permission statement:

> SpatialFiles v1.0.0 requests only the access required for file management:
> 1. Folder read/write (SAF): the user chooses folders (for example Downloads) through the system Storage Access Framework picker; the app accesses only the authorized tree and its contents and persists the grant across restarts. The grant can be revoked at any time in system Settings.
> 2. USB / external storage: USB volumes are authorized through the system ExternalStorageProvider tree picker; `android.hardware.usb.host` is declared only as a non-required hardware feature (`required="false"`).
> 3. File sharing: the built-in FileProvider exposes only `cache/shared/` and `files/spatialfiles/transfers/`; "Open with other apps" grants a temporary read permission for one URI to the chosen target app.
> 4. Network: v1.0 does not declare INTERNET and cannot open network connections at the platform level. SMB/NAS networking is planned for v1.1, which will declare the network permission and update the privacy policy.
> 5. No All Files Access (`MANAGE_EXTERNAL_STORAGE`) and no legacy READ/WRITE_EXTERNAL_STORAGE; no location, camera, microphone, contacts, calendar or tracking runtime permissions.
> The app collects no personal data, has no analytics or crash reporting and no ads; data stays in the app-private directory with `allowBackup=false`. Privacy policy: `{{隐私政策网址}}`.

Sources: `docs/PRIVACY.md` lines 18-41; README lines 11-15.

## 10. Detail image titles

Four shipped 2560×1440 detail images (`store/detail-1.jpg` … `detail-4.jpg`, composited from real Compose renders). Recommended English titles and one-line captions:

| Slot | Source screen | English title | English one-line caption |
| --- | --- | --- | --- |
| detail-1 | `real-preview-image-zh.png` | Two windows, one workflow: browse here, inspect large there | Grid/list file management plus zoom/rotate image preview and live transfer status |
| detail-2 | `real-preview-pdf-zh.png` | Read PDFs right in the headset | Page through PDF documents in the spatial preview window without switching apps |
| detail-3 | `real-preview-zip-tree-zh.png` | Browse and extract ZIP archives | Expand the tree level by level, preview one entry, or extract the whole archive |
| detail-4 | `real-gazedrop-inbox-zh.png` | GazeDrop inbox: shared files land here | Images, PDFs, ZIPs and text shared from other apps open with one tap |

Optional extra slots (assets already exist under `store/screens/` if the set is extended to detail-5…7):

- detail-5 candidate (`real-first-run-zh.png`): "First launch: authorize only the folder you choose" — SAF grant, no All Files Access, revocable.
- detail-6 candidate (`real-settings-display-zh.png`): "Comfortable by design: solid surfaces, three font sizes, reduced motion" — accessibility settings.
- detail-7 candidate (`real-cabinet-list-zh.png` / `real-info-dialog-zh.png`): "List view and file info: type, size and time at a glance".

Do not use the five `real-smb-*` screenshots in v1.0 detail images or marketing: they are reserved v1.1 regression assets (the `store/screens/` files, the git-tracked list and the `StoreScreenScreenshotTest` enumeration all contain exactly five — `real-smb-form-zh.png`, `real-smb-form-opaque-zh.png`, `real-smb-fullwidth-zh.png`, `real-smb-advice-zh.png`, `real-smb-saved-zh.png`; the "six files" prose at `store/README.md` lines 17 and 153 is stale and contradicts its own table at lines 142-145 and the assets on disk; source: `store/README.md` lines 17-29, 152-158).

---

# 第三部分 · 来源台账与提交前检查

## 来源台账（本包全部关键结论的本机依据）

1. `/Users/ln/Developer/Personal/spatialfiles-xr/README.md` — 应用定位、v1.0 范围与数据链路（第 3、9-17 行）、22/24 张真实截图清单（第 19-49 行）、交互与无障碍红线（第 44-49 行）、测试结果 160 项（第 86 行）、许可与素材（第 104-106 行）。
2. `/Users/ln/Developer/Personal/spatialfiles-xr/vibelab.yaml` — 提交清单：应用名/slogan/description（第 16-33 行）、标签与类别（第 35-37 行）、物料路径（第 38-45 行）、版本名与版本说明（第 47-58 行）、仓库 URL 与技术栈（第 62-71 行）、SDK 与双容器（第 90-98 行）。
3. `/Users/ln/Developer/Personal/spatialfiles-xr/store/README.md` — 详情图与真实界面映射、四张 detail 卡标题（第 187-199 行）、SMB 截图仅用于 v1.1 且不进 v1.0 商店页（第 17-29、152-158 行）、海报文案不含实现术语（第 201-207 行）。
4. `/Users/ln/Developer/Personal/spatialfiles-xr/docs/PRIVACY.md` — 中英双语隐私政策：权限范围（第 18-25 行）、本地存储（第 27-36 行）、FileProvider 暴露面（第 38-41 行）、不做的事（第 43-48 行）、SMB v1.1 计划（第 50-59 行）、联系方式（第 6、65 行）。
5. `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/DISTRIBUTION_AND_STORE.md` — PICO Vibe Lab CLI 流程与 PXRC 三项审核，含本地化中/英名称、年龄分级、隐私政策要求（第 104-145 行）。

未引用公开网页；平台表单的具体字数上限、年龄分级最终等级、真机验收结论均标注「待核」，需在提交时以开发者后台表单与实测为准。

## 提交前待办（占位符与待核项）

- 填写 `{{发行主体}}`（开发者认证主体名称，须与 PICO 开发者账号一致）、`{{联系邮箱}}`（表单要求联系邮箱时使用；公开仓库目前只放 GitHub Issues）、`{{隐私政策网址}}`（将 `spatialfiles-xr/docs/PRIVACY.md` 发布到公开可访问 URL 后填入）。
- 按提交时表单的实际字数限制裁剪短描述与关键词；Vibe Lab CLI 路线可直接沿用 `vibelab.yaml` 现有 name/slogan/description/notes，本包文案与其保持一致。
- 在 PICO Space Pro 真机按第 7 节审核路径走查并留存记录（对照 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/DEVICE_ACCEPTANCE_SPEC.md`）。
- 完成 PICO 年龄分级问卷，回填最终分级；如问卷要求隐私政策 URL，先完成上一项。
- 若审核反馈要求补充 SMB 说明，统一口径：SMB/NAS 为 v1.1 计划，v1.0 无网络权限、无 SMB 入口。
