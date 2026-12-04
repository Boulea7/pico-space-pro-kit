# SpatialFiles 空间文件柜 · 社媒与短视频内容包

> 产品：SpatialFiles / 空间文件柜（包名 `io.github.boulea7.spatialfiles`，versionName `1.0.0`）
> 目标平台：PICO Space Pro / PICO Vibe Lab（Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose；默认简体中文，可即时切换 English）
> 内容包日期：2026-12-04。所有表述只来自本机仓库文件与 2026-12-04 可核验的公开网页；关键结论在第 0 节编号，各文案末尾给出引用编号。
> 语气原则：真诚、克制、只写 v1.0 真实交付的功能；不用「最强」「颠覆」「必装」「全网第一」类夸大词；不暗示 PICO 官方出品；不使用任何第三方游戏/影视 IP 的名称、角色或美术；不出现个人姓名、手机号、住址、邮箱、IP、令牌或内部信息。
>
> **发布前必须替换/确认的占位符**
> - `{{发行主体}}`：PICO 商店 / Vibe Lab 提交表单中的发行主体名称（仅用户知道）。
> - `{{联系邮箱}}`：商店留档联系邮箱；当前公开联系渠道是 GitHub Issues（https://github.com/Boulea7/spatialfiles-xr/issues ）。
> - `{{隐私政策网址}}`：商店上架页托管的隐私政策 URL。仓库内已有中英双语隐私政策 `/Users/ln/Developer/Personal/spatialfiles-xr/docs/PRIVACY.md`，其公开地址 https://github.com/Boulea7/spatialfiles-xr/blob/main/docs/PRIVACY.md 已于 2026-12-04 经 GitHub API 核验存在（默认分支 main）；若商店接受仓库托管政策可直接用该 URL，否则替换为正式托管地址。
> - `{{PICO 商店链接}}`：上架后填入。截至 2026-12-04，调研的中国区 PICO Store 应用清单（`docs/research/claude-sweep/pico-store-clones.md` 第二节 26 个应用表）中未见 SpatialFiles 商店页，上架状态以商店实际页面为准（待核）；未上架前所有 CTA 只保留 GitHub 源码地址。

## 0. 事实依据与来源（文案只能引用本表编号）

| 编号 | 可用口径（事实） | 来源 |
| --- | --- | --- |
| F01 | SpatialFiles / 空间文件柜是面向 PICO Space Pro / Vibe Lab 的原生空间文件管理应用，Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose，包名 `io.github.boulea7.spatialfiles`，versionName `1.0.0`；默认简体中文、可即时切换 English | `/Users/ln/Developer/Personal/spatialfiles-xr/README.md` 开头 |
| F02 | 产品代码与原创素材按 Apache-2.0 许可证发布；公开仓库 https://github.com/Boulea7/spatialfiles-xr ，2026-12-04 经 `gh repo view` 核验：visibility=PUBLIC、license=Apache-2.0、默认分支 main、当日有推送 | `/Users/ln/Developer/Personal/spatialfiles-xr/README.md`「许可与素材」（第 104 行）；`store/README.md` 物料许可段；GitHub API 实测 |
| F03 | v1.0 不声明 `INTERNET` 权限：`app/src/main/AndroidManifest.xml` 没有任何 `<uses-permission>` 条目（仅 `android.hardware.vr.headtracking`、`android.hardware.usb.host` 两个 `required="false"` 的 uses-feature），注释写明 v1.0 按 SPEC §4.2 回退闸门不声明 INTERNET；`vibelab.yaml` 隐私口径为「不声明 INTERNET 权限，不申请『所有文件访问』，无账号、无云同步、无统计、无崩溃上报、无广告，allowBackup=false」 | `/Users/ln/Developer/Personal/spatialfiles-xr/app/src/main/AndroidManifest.xml`；`/Users/ln/Developer/Personal/spatialfiles-xr/vibelab.yaml` 第 32 行；`README.md` v1.0 范围节 |
| F04 | 文件访问走 Android SAF：首启 `LaunchActivity` 注册 `OpenDocumentTree`，用户选定文件夹后立即 `takePersistableUriPermission(READ\|WRITE)`；`SafFileSource`（DocumentFile）实现列目录/重命名/新建文件夹/删除/流式复制；授权来源以 `sources.json`（原子写 + `.bak` + 损坏隔离）持久化并在启动时恢复。首启引导明确「只访问授权文件夹、不申请所有文件访问、可撤销」 | `spatialfiles-xr/README.md`「v1.0 范围与数据链路」；`spatialfiles-xr/store/README.md` 屏幕表 `real-first-run-zh.png` |
| F05 | 主窗来源导航三类且双语：下载 / Downloads（规范 `primary:Download`）、GazeDrop 收件箱 / GazeDrop Inbox（授权 Download 树内的 `Download/GazeDrop` 子目录）、U 盘 / USB Drive（`XXXX-YYYY:` 卷分类），来源项带状态点与文件计数 | `spatialfiles-xr/README.md`；`spatialfiles-xr/store/README.md` 屏幕表 `real-cabinet-zh/en.png` |
| F06 | GazeDrop 收件箱接收系统分享：`LaunchActivity` 处理 `ACTION_VIEW` / `ACTION_SEND`（content/file URI，覆盖图片 / PDF / ZIP / 文本 / `*/*`），查询显示名与大小后直达 W2 预览；FileProvider（authority `io.github.boulea7.spatialfiles.fileprovider`）只暴露 `cache/shared/` 与 `files/spatialfiles/transfers/`，「用其他应用打开」带临时读授权与系统选择器 | `spatialfiles-xr/README.md`「GazeDrop 收件箱」段 |
| F07 | 双空间窗口：W1 主窗 `MainPlanarWindow` 1120×680dp（商店截图 2240×1360px）；W2 独立预览/传输窗固定 id `spatialfiles_preview`，920×780dp（1840×1560px；ZIP 树焦点屏用 920×1040dp） | `spatialfiles-xr/README.md`「架构」Main.kt 行；`spatialfiles-xr/store/README.md` 渲染帧表 |
| F08 | 主窗能力：网格/列表两种视图、搜索、按名称/修改时间/大小排序、面包屑、新建文件夹、重命名、删除（破坏性操作二次确认）、复制/移动；传输队列 `TransferQueue` 五态 + IO 协程真实复制 + 进度；文件信息对话框显示名称、本地化类型、大小、修改时间与来源 | `spatialfiles-xr/README.md`「W1 主窗」条；`store/README.md` detail 表 |
| F09 | 独立预览支持：图片（仅图像层缩放/旋转/平移，文件名与「大小 · 格式 · WxH」元信息固定，工具栏可复位，帮助按钮展开手势说明）、PDF（纸页与翻页控件）、ZIP（真实 `ZipTreeBuilder` 层级树，目录整行可展开、文件行可预览、行内预览/提取）、文本与视频类型预览、ZIP 条目预览与提取提示 | `spatialfiles-xr/README.md`「W2」条；`store/README.md` detail-2/3 行 |
| F10 | 中英双语 200+ 键并经反射完整性测试，设置内即时切换；无障碍：降低透明度（`LocalOpaqueSurfaces` 贯穿全部玻璃表面的实白分支）、三档字号、减弱动效（加载指示变静态图标）；自定义可点击元素链式 `spatialHoverEffect()`；可点区域 ≥60dp、相邻控件 ≥16dp；contentDescription 全走文案表；无 emoji 图标、无黑色/深灰实色描边 | `spatialfiles-xr/README.md`「无障碍与 i18n」「交互与无障碍红线」 |
| F11 | 触觉与音效只在刻意捏合提交时触发（提交 18ms/180Hz/L45、选择 14ms/220Hz/L32、破坏性 28ms/120Hz/L68），hover 零触觉；唯一运行时音频是 CC0 Kenney 提示音 `app/src/main/assets/audio/spatial_commit_cue.wav`（登记于 `ASSET_CREDITS.md`），设置中可关闭 | `spatialfiles-xr/README.md` 红线节；`/Users/ln/Developer/Personal/spatialfiles-xr/ASSET_CREDITS.md` |
| F12 | 视觉为白色液态玻璃语言：冷白高不透明表面、同心圆角 32/22/16dp、冷蓝反光边、令牌化颜色/字号/间距；图标品牌强调色 `#2E5BFF`；原创线性 ImageVector 图标（FilesIcons，含 Help） | `spatialfiles-xr/README.md` 开头与架构节；`store/README.md` 图标节 |
| F13 | 商店物料来自真实 Compose 界面：`store/poster-2560x1440.jpg`（2560×1440）、`detail-1.jpg`–`detail-4.jpg`（2560×1440）、`square-poster-1024.jpg`、`icon-1024.jpg` 由 `tools/make_poster.py` / `make_icon.py` 合成，底图是 `:app:recordStoreScreens` 在 JVM（Robolectric NATIVE graphics + Roborazzi 1.49）渲染生产 Composable 得到的 `store/screens/real-*.png`；详情卡带「真实界面 · JVM 渲染」角标；截图缺失时回退示意 mock 并加盖「当前为示意界面」「示意」章 | `spatialfiles-xr/store/README.md` 开头、「Regenerate the store images」节、规格表 |
| F14 | v1.0 范围红线：SMB/NAS 连接按 `docs/SPEC.md` §4.2 顺延 v1.1；v1.0 生产导航无 SMB 入口，海报与 detail-1..4 不引用任何 `real-smb-*.png`，`vibelab.yaml` 无 SMB 物料或网络权限宣传；5 张 SMB 截图（`store/screens/real-smb-*.png` 磁盘与 git 均实有 5 个文件、截图测试登记 5 个；`store/README.md` 正文两处误写「6 张/six files」，与其自身表格不一致）仅为 v1.1 表单回归资产。对外内容不得宣传 SMB/NAS/局域网连接 | `spatialfiles-xr/README.md` SMB 段；`store/README.md` 开头 SMB 说明块；`vibelab.yaml` 第 33 行 |
| F15 | 工程验证口径：README 记载 160 个 Gradle JVM/Robolectric 测试全部通过（含 StoreScreenScreenshotTest 断言 PNG 存在、>30KB 与精确 IHDR 尺寸）；Python 工具链 106 个 unittest 通过（`store/README.md` 另记工具套件 111 个测试方法，为不同时间口径）。社媒文案不引用具体测试数量 | `spatialfiles-xr/README.md`「构建与验证」；`store/README.md` 工具测试段 |
| F16 | 素材许可：海报中文字体 Noto Sans SC 为 SIL OFL 1.1（许可随字体）；CC0 提示音与原创图标许可/来源登记于 `ASSET_CREDITS.md`；PICO Spatial SDK 6.3.4 为平台专有 EULA 的 Maven 依赖，仓库不复制、不再分发其二进制；v1.0 不包含 smbj / Apache Commons Compress | `spatialfiles-xr/README.md`「许可与素材」；`store/README.md`「Regenerate the poster and the four detail images」节（Noto Sans SC OFL 说明）；`ASSET_CREDITS.md`、`THIRD_PARTY_NOTICES.md` |
| F17 | 赛事与分发语境（调研转述，发布前以 PICO 官方页面为准）：PICO Space Program 中国区大赛提交截止 2026-12-19 09:00（UTC+8），要求多窗口、30 分钟无崩溃，开源/可二次开发额外加分；全球 Devpost 赛区截止 2027-02-01；SpatialFiles 在该调研中被列为 P1「开源空间文件管理器」候选 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-store-clones.md` 结论 9、第四节第 4 点、点子表 P1（调研日 2026-12-04） |
| F18 | 同生态先例：PICO 中国区商店已有开源移植工具获得高口碑，如写意画笔（Open Brush 的 PICO 移植，Apache-2.0，免费，97 评分、推荐率 95%）、写意建模（Open Blocks 移植）、UVC 快传（EasyUVCStreamer，AGPL-3.0，免费） | `docs/research/claude-sweep/pico-store-clones.md` 结论 7 与第二节表格（商店数据 2026-12-04） |

**引用约定**：各文案中的 `[Fxx]` 对应上表；第 6 节对比表的 `[Cxx]` 对应表内来源清单。商店价格、评分均为 2026-12-04 调研抓取口径，正式发布前若继续引用需重新核验。SpatialFiles 自身无公开下载量/用户数数据，文案不得编造。

---

## 1. B 站动态

### 1.1 主动态（推荐发布，配 4 张图）

配图（均为本机已生成物料，目录 `/Users/ln/Developer/Personal/spatialfiles-xr/store/`）：
图 1 `poster-2560x1440.jpg`（宽海报）或 `screens/real-cabinet-zh.png`（主窗真实渲染）；图 2 `detail-1.jpg`（主窗 + 独立预览窗 + 传输状态）；图 3 `detail-4.jpg`（GazeDrop 收件箱直达）；图 4 `detail-3.jpg`（ZIP 目录树）。

```text
做了一个给 PICO Space Pro 用的空间文件柜：SpatialFiles（空间文件柜），v1.0 开源了。

在头显里管文件，我想要的是：戴上头显就能看到自己授权的文件夹，U 盘、下载目录、手机或电脑分享过来的文件都有地方放；PDF、ZIP、图片不用切到别的应用就能预览；复制移动有进度、有状态。

SpatialFiles v1.0 交付的是一条完整的本地文件链路：
· 首次使用选择一个文件夹授权（SAF 目录树），之后只访问这个文件夹；不申请「所有文件访问」，授权可以撤销；
· 下载、GazeDrop 收件箱、U 盘三类来源，中文 / English 界面一键切换；
· 网格 / 列表、搜索、排序、面包屑、新建文件夹、重命名、删除、复制移动；传输队列五态 + 真实复制进度；
· 独立预览窗：图片手势缩放旋转、PDF 翻页、ZIP 目录树展开 / 预览 / 提取、文本与视频类型预览；
· 白色液态玻璃界面；支持降低透明度、三档字号、减弱动效；可点区域不小于 60dp。

两个我自己很在意的点：
1）开源免费：代码按 Apache-2.0 发布，仓库 https://github.com/Boulea7/spatialfiles-xr ，欢迎 issue、PR 和挑刺。
2）没有联网权限：v1.0 的清单没有声明 INTERNET，系统层面无法发起网络连接；商店清单隐私口径写明无账号、无云同步、无统计、无崩溃上报、无广告，文件全程留在本机。

商店截图不是拿示意图冒充真机：海报和详情图由自动化测试在 JVM 上渲染真实 Compose 界面再合成，每张详情卡都带「真实界面 · JVM 渲染」角标。

SMB / NAS 连接在路线图上，按工程闸门顺延到 v1.1，这一版没有入口，也不提前宣传。

项目正在准备 PICO Vibe Lab / PICO Space Program 提交，商店链接确定后在评论区置顶（{{PICO 商店链接}}）。想让文件柜支持什么格式或交互，欢迎在评论区或 GitHub Issues（https://github.com/Boulea7/spatialfiles-xr/issues）反馈；{{联系邮箱}} 仅作商店留档联系邮箱，不用于技术支持。

#PICO #PICOSpacePro #空间计算 #VR #开源项目 #文件管理 #Android #Kotlin #独立开发 #离线应用 #隐私保护
```

引用事实：F01、F02、F03、F04、F05、F06、F07、F08、F09、F10、F12、F13、F14。

### 1.2 短动态（150 字内，适合补发 / 转发）

```text
SpatialFiles 空间文件柜开源了：PICO Space Pro 上的原生空间文件管理器。授权文件夹 + U 盘 + GazeDrop 收件箱，PDF / ZIP / 图片在独立空间窗预览，双窗口、传输进度、中英双语与无障碍齐全。Apache-2.0 开源免费；v1.0 不声明 INTERNET 权限，文件不出头显。仓库：https://github.com/Boulea7/spatialfiles-xr
```

引用事实：F01、F02、F03、F05、F07、F08、F09、F10。

### 1.3 发布后置顶评论

```text
补充三点：
1）当前是 v1.0，SMB/NAS 是 v1.1 路线项，本版没有 SMB 入口，截图里也不会出现；
2）海报/详情图是 JVM 渲染的真实 Compose 界面（角标「真实界面 · JVM 渲染」），不是真机截图，真机录屏后续补上；
3）上架链接：{{PICO 商店链接}}；Bug 与功能建议请提 GitHub Issues：https://github.com/Boulea7/spatialfiles-xr/issues
```

引用事实：F13、F14。

---

## 2. 小红书笔记

### 2.1 标题备选（5 个，发布时任选其一）

1. 给 PICO 做了个开源文件柜🗄️ 不联网的那种
2. 戴 VR 找文件不用摘头显了｜空间文件柜开源
3. 开源免费！PICO Space Pro 的原生文件管理来了
4. U盘 / PDF / ZIP / 手机分享，一个空间文件柜全接住
5. 没有联网权限的 VR 文件管理器，我自己写了一个

### 2.2 正文

```text
先说结论：我给 PICO Space Pro 写了一个原生空间文件管理应用 SpatialFiles（空间文件柜），Apache-2.0 开源、免费，v1.0 没有申请联网权限。

为什么做它？
在头显里处理文件的场景很具体：U 盘里的资料想直接看；手机或电脑分享过来的 PDF、图片、ZIP 想马上打开；文件夹东西多，想要搜索、排序、进度清楚的复制移动。过去这些动作经常要切应用、摘头显。

SpatialFiles v1.0 有什么：
📁 三类来源：授权的下载文件夹、GazeDrop 收件箱（手机/电脑分享进来的文件落到这里）、U 盘
🔐 权限克制：首启只让你选一个文件夹授权，不申请「所有文件访问」，授权可以撤销
🪟 双空间窗口：主窗管文件（网格/列表、搜索、排序、面包屑、新建/重命名/删除、复制移动），独立预览窗看内容；传输队列五态 + 实时进度
👀 窗内预览：图片手势缩放旋转、PDF 翻页、ZIP 展开目录树并预览/提取条目、文本与视频类型预览
🌐 简中 / English 一键切换；白色液态玻璃界面；支持降低透明度、三档字号、减弱动效，可点区域 ≥60dp

最想强调的两点：
✅ 开源免费：代码在 GitHub（Apache-2.0）：https://github.com/Boulea7/spatialfiles-xr ，欢迎一起改、一起挑 bug
🔒 无联网权限：v1.0 清单里没有 INTERNET，隐私口径写明无账号、无云同步、无统计、无崩溃上报、无广告，文件只留在本机

两个诚实说明：
· SMB / NAS 连接在 v1.1 路线上，这版没有入口，不画饼；
· 海报和详情图是自动化测试渲染的真实 Compose 界面（角标「真实界面 · JVM 渲染」），不是真机截图，真机录屏会补。

项目正在准备 PICO Vibe Lab / PICO Space Program 提交，上架后在评论区更新链接（{{PICO 商店链接}}）。
想看什么格式、什么交互，留言或来 GitHub 提 issue 都可以。
```

引用事实：F01、F02、F03、F04、F05、F06、F07、F08、F09、F10、F12、F13、F14。

### 2.3 话题标签

```text
#PICO #PICOSpacePro #VR #空间计算 #XR #文件管理 #开源项目 #独立开发 #Kotlin #Android #数码科技 #VR应用 #离线应用 #隐私保护 #效率工具
```

### 2.4 配图 / 封面建议（6–7 图）

- 图 1（封面，3:4）：用第 5 节封面文案自制大字封面，底图可选 `store/square-poster-1024.jpg` 或 `store/poster-2560x1440.jpg` 裁切；
- 图 2：`store/screens/real-cabinet-zh.png`（主窗网格 + 来源导航）；
- 图 3：`store/detail-1.jpg`（主窗 + 预览窗 + 传输列表）；
- 图 4：`store/detail-4.jpg`（GazeDrop 收件箱五文件）；
- 图 5：`store/detail-3.jpg`（ZIP 三级目录树）；
- 图 6：`store/screens/real-first-run-zh.png`（SAF 授权引导，配文「只授权这一个文件夹」）；
- 图 7：`store/screens/real-settings-display-zh.png`（降低透明度 / 字号 / 减弱动效）。

素材绝对目录：`/Users/ln/Developer/Personal/spatialfiles-xr/store/`。小红书首图建议加 6–10 字大字标题，字号占画面宽度 1/3 以上，保证信息流缩略图可读；不要在图上写 SMB/NAS 字样。

---

## 3. X（Twitter）英文帖

> 英文帖为任务指定的英文内容；事实口径与中文稿一致，均来自第 0 节编号。发布前用 X 编辑器核对字符数（链接按约 23 字符折算）。

### 3.1 主帖（Launch post，约 270 字符）

```text
SpatialFiles is a native spatial file cabinet for PICO Space Pro:
· authorized folders + USB drives
· GazeDrop inbox for files shared from phone/Mac
· PDF/ZIP/image preview in a second spatial window
Apache-2.0 open source; v1.0 declares no INTERNET permission.
github.com/Boulea7/spatialfiles-xr
```

引用事实：F01、F02、F03、F04、F05、F06、F07、F09。

### 3.2 跟帖线程（按顺序发布，每条独立成推）

```text
1/4 Privacy by construction. The v1.0 AndroidManifest declares zero <uses-permission> entries — no INTERNET, no "all files access". You pick one folder through the Storage Access Framework; the grant is persistent but revocable. Store manifest notes: no account, no cloud sync, no analytics, no crash reporting, no ads.
```

```text
2/4 Built with Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose: a 1120×680dp cabinet window plus a 920×780dp preview/transfer window. Grid/list, search, sort, breadcrumbs, CRUD, a five-state transfer queue with real copy progress, gesture image transform, PDF paging, and a real ZIP tree with per-entry preview/extract.
```

```text
3/4 Bilingual zh/en with instant switch (200+ keys, reflection completeness tests), reduce-transparency solid surfaces, three font scales, reduce-motion, ≥60dp touch targets and content descriptions on every custom control. Haptics only fire on deliberate pinch commits; the only runtime sound is a CC0 Kenney cue, toggleable.
```

```text
4/4 Honest scope: SMB/NAS is deferred to v1.1 — no entry and no marketing for it in this release. Store artwork is composited from real Compose screens rendered on the JVM (Robolectric + Roborazzi), badged "real UI · JVM render", not faked headset shots. Preparing PICO Vibe Lab / Space Program submission; store link when live. Issues welcome.
```

引用事实：F01、F03、F04、F07、F08、F09、F10、F11、F13、F14、F17。

### 3.3 英文话题标签（附在主帖或末条回复）

```text
#PICO #PICOSpacePro #XR #SpatialComputing #VR #OpenSource #Apache2 #Kotlin #Android #FileManager #PrivacyFirst #OfflineFirst #IndieDev
```

### 3.4 可选的对比角度单帖（配合第 6 节对比表，发布前重新核验价格）

```text
On the PICO China store, the paid VR file manager AnExplorer VR Pro is listed at CNY 99.9 (was 198.9) with 1 rating, while its upstream AnExplorer is Apache-2.0 on GitHub. SpatialFiles takes a different path: native Spatial Compose dual windows, Apache-2.0, free, and v1.0 has no INTERNET permission. Our comparison table (with sources) is in the repo docs.
```

引用事实：F02、F03；对比数据 C01、C02、C03（见第 6 节）。注意：该帖引用的价格/评分为 2026-12-04 抓取口径，发布当日须按第 6 节来源链接重新核验；不使用任何个人姓名。

---

## 4. 30 秒短视频分镜表（竖版 9:16，1080×1920；可裁 16:9）

核心叙事：痛点（头显里找不到/打不开文件）→ 授权一个文件夹 → 主窗管文件 → U 盘与 GazeDrop 投送 → 窗内预览 PDF/ZIP/图片 → 传输与无障碍 → 开源免费 + 无联网权限收尾。全部画面使用 `store/screens/real-*.png` 真实渲染图或后续真机录屏；不出现 SMB 画面与任何第三方 IP 素材。

| 时间 | 镜头 / 画面（素材） | 屏幕字幕（中文） | 旁白 / 音效与备注 |
| --- | --- | --- | --- |
| 0.0–3.0s | 黑场起，一只手摘下头显的剪影/或纯文字卡；切到模糊的手机文件列表 | 「在 VR 里看个文件，还要摘头显？」 | 轻快开场音（CC0）；字幕大字居中；不出现真实品牌设备特写以外的 IP |
| 3.0–6.5s | `real-first-run-zh.png` 推近「选择文件夹」按钮与授权说明卡 | 「SpatialFiles 空间文件柜：先授权一个文件夹」 | 旁白：只访问你选的文件夹，不要所有文件权限，随时可撤销 [F04]；捏合提交音效可用应用内 CC0 提示音 [F11] |
| 6.5–11.0s | `real-cabinet-zh.png` 缓慢推镜 + 网格磁贴高亮；角标「真实界面 · JVM 渲染」 | 「下载、GazeDrop、U 盘，三个来源一个柜子」 | 旁白讲三类来源与中英切换 [F01][F05]；画面可加语言切换动效（用设置页 `real-settings-zh/en.png` 一闪）[F10] |
| 11.0–15.0s | `real-cabinet-list-zh.png` 列表视图；叠加搜索框输入与排序菜单的局部放大（可用静态图 + 后期高亮） | 「搜索、排序、面包屑，文件管理该有的都有」 | 旁白：网格/列表、搜索、按名称/时间/大小排序 [F08]；后期加光标移动动画，不伪造不存在的交互 |
| 15.0–19.0s | `real-gazedrop-inbox-zh.png`（detail-4 底图）：五类投递文件依次高亮；插入手机分享菜单示意（自制图形，不录真实手机品牌界面） | 「手机/电脑分享过来，落进 GazeDrop 收件箱，一点就开」 | 旁白：支持图片/PDF/ZIP/文本等 content 分享直达预览 [F06]；音效轻快「叮」（CC0 或应用提示音） |
| 19.0–24.0s | 三连快切：`real-preview-image-zh.png`（图片缩放旋转手势箭头）→ `real-preview-pdf-zh.png`（PDF 翻页）→ `real-preview-zip-tree-zh.png`（ZIP 树展开） | 「图片手势变换 · PDF 直接翻 · ZIP 展开提取，不用切应用」 | 每切 1.6s；旁白对应 [F09]；手势箭头为后期标注，需与真实手势一致（仅图像层变换） |
| 24.0–27.0s | `real-transfers-zh.png` 五态传输列表；角落叠 `real-settings-display-zh.png`（大字号/降低透明度）缩略 | 「复制移动有进度；大字号、高对比、减弱动效都照顾到」 | 旁白：五态传输队列真实复制进度 [F08]；无障碍三档字号与降低透明度 [F10] |
| 27.0–30.0s | 结尾卡：`icon-1024.jpg` 居中 + 主标题「SpatialFiles 空间文件柜」+ 两枚徽章「Apache-2.0 开源免费」「v1.0 无联网权限」+ 仓库地址 `github.com/Boulea7/spatialfiles-xr` + `{{PICO 商店链接}}`（未上架则省略） | 「开源免费，文件不出头显。GitHub 搜 SpatialFiles」 | 收尾音；仓库地址停留 ≥2.5s 便于截屏；结尾卡用第 5 节封面文案口径 [F02][F03] |

制作备注：
- 时长校验：8 个镜头合计 30.0s；旁白总字数控制在 110–130 字（中文约 4 字/秒），上表旁白可按此删减。
- 素材路径前缀 `/Users/ln/Developer/Personal/spatialfiles-xr/store/screens/` 与 `/Users/ln/Developer/Personal/spatialfiles-xr/store/`；所有 `real-*.png` 为 JVM 渲染的真实 Compose 界面，视频中保留或标注「真实界面 · JVM 渲染」角标，不得把渲染图称为真机录屏 [F13]。
- 若补真机录屏：优先录首启授权、主窗浏览、GazeDrop 分享、图片/PDF/ZIP 预览、传输进度五条主链路；录制前用确定性演示夹具或自建测试文件夹，画面不得出现真实个人文件、主机名、账号信息（演示主机仅可用 `nas.demo` 类占位，且 v1.0 无 SMB 入口，不录 SMB）[F14]。
- BGM 只使用 CC0 或已购可商用授权音乐并留存许可；应用内唯一运行时音效为 CC0 Kenney 提示音（`ASSET_CREDITS.md` 登记）[F11][F16]。
- 字幕烧录需检查安全区：竖版上下各留 ≥120px（1080×1920）给平台 UI 与文案；关键信息不放在右下角点赞/评论按钮区。

---

## 5. 封面文案

### 5.1 竖版短视频封面（9:16，1080×1920；与第 4 节分镜配套）

主标题（任选其一，≤10 字，字号占宽 ≥1/3）：
- A：「头显里的文件柜」
- B：「VR 里直接管文件」
- C：「文件不用摘头显」

副标题（主标题下方，≤16 字）：
- 「开源免费 · v1.0 无联网权限」（首选，两个差异化点同屏）[F02][F03]
- 「PDF / ZIP / 图片窗内直接看」[F09]
- 「授权一个文件夹，只看你的文件」[F04]

角标 / 徽章（≤2 枚）：
- 「Apache-2.0 开源」（品牌蓝 `#2E5BFF` 底白字，对比度口径见 `store/README.md` 徽章 WCAG 校验）[F02][F12]
- 「真实界面 · JVM 渲染」（若底图用 `real-*.png`）[F13]

封面底图建议：`store/screens/real-cabinet-zh.png`（主窗）做模糊压暗 + 玻璃高光边框，或直接用 `store/square-poster-1024.jpg` 放大裁切；标题放在上 1/3 安全区，仓库地址放下 1/6。

### 5.2 B 站视频 / 动态封面（16:9，1920×1080 或直接用 2560×1440 物料）

- 现成物料：`/Users/ln/Developer/Personal/spatialfiles-xr/store/poster-2560x1440.jpg`（2560×1440，已含品牌徽章、价值 chips 与仓库页脚，规格见 `store/README.md`）。
- 若自制视频封面，主标题候选：「PICO Space Pro 原生空间文件柜｜开源 + 无联网权限」；副标题：「SAF 授权 · U 盘 · GazeDrop · PDF/ZIP 预览 · 双窗口」。
- B 站封面文字建议不超过 18 个汉字 + 一行英文；右下角留平台时长/分区角标位。

### 5.3 小红书封面（3:4，1080×1440）

大字报文案候选（主标 + 副标）：
1. 主「VR 文件管理」副「开源 · 免费 · 不联网」
2. 主「PICO 文件柜」副「U盘/PDF/ZIP 都能看」
3. 主「手机分享→头显打开」副「GazeDrop 收件箱一键直达」

底图优先 `store/detail-4.jpg`（GazeDrop）或 `store/detail-1.jpg`（双窗），文字压在画面留白侧；保持白色液态玻璃调性，描边只用白/浅蓝反光边，不用黑色实色描边（与应用视觉红线一致）[F12]。

### 5.4 封面文案红线

- 不出现「官方」「PICO 出品」「PICO 官方推荐」等暗示第一方身份的表述；PICO / PICO Space Pro 仅作为平台名称使用。
- 不写 SMB / NAS / 局域网 / 网盘 / 云同步（v1.0 未交付，F14）；不写「所有文件访问」「全盘读取」。
- 不使用「最强」「第一」「颠覆」「必装」「100%」等绝对化用语；不编造下载量、评分、用户数。
- 不使用第三方游戏 / 影视 IP 的名称、角色、美术或梗图；不出现真实个人信息与真实主机/账号画面。

---

## 6. 与付费文件管理应用的对比表（只列公开可查事实）

**对比范围说明**：指定来源 `docs/research/claude-sweep/pico-store-clones.md`（2026-12-04 调研）第二节的中国区 PICO Store 应用表逐行清点为 26 个应用（该报告来源表自述「23 个」，与其第二节现表 26 行不一致，本包以实际表格行数为准），其中直接属于「文件管理」品类的是 AnExplorer VR 文件管理器（免费）与 AnExplorer VR 专业版（付费 ¥99.9）；表中其余付费应用为视频播放器、绘画辅助、游戏/漫游等，不纳入本对比。下表所有第三方数据均来自该调研报告及其来源表，价格/评分是 2026-12-04 抓取口径，发布引用前须按 C01/C02 链接重新核验。

| 维度 | SpatialFiles 空间文件柜 v1.0（本项目） | AnExplorer VR 文件管理器（免费版） | AnExplorer VR 专业版（付费） | 来源 |
| --- | --- | --- | --- | --- |
| 价格 / 授权 | 免费；自有代码 Apache-2.0 开源，公开仓库 `Boulea7/spatialfiles-xr`（2026-12-04 gh 核验 PUBLIC + Apache-2.0） | 免费（¥0） | 买断 ¥99.9，详情页划线原价 ¥198.9 | F02；C01；C02 |
| 开源关系 | 全部产品代码与原创素材按 Apache-2.0 发布；PICO Spatial SDK 为专有 EULA 依赖、不随仓分发 | PICO 包名 `dev.dworks.apps.anexplorer`，与 Apache-2.0 上游 [1hakr/AnExplorer](https://github.com/1hakr/AnExplorer)（2026-12-04 API 复核 2068 stars）同名同作者体系；官网自述 8M+ 下载、免费层 + Pro | 同一 DWorkS 发布的 Pro 版；PICO 版相对上游的修改范围、Pro 是否含闭源组件，调研报告列为待核 | F02、F16；C03；C07 |
| 产品形态 | 原生 Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose；W1 主窗 1120×680dp + W2 独立预览/传输窗 920×780dp，固定窗口 id | 调研报告定性为「成熟开源 Android 文件管理器的 VR 适配」；商店数据 v6.0.8、38MB、2026-09-05 更新 | 同系列专业版，2026-09-05 更新 | F01、F07；C01、C03 |
| 权限 / 联网 | `AndroidManifest.xml` 无任何 `<uses-permission>`、无 INTERNET；不申请「所有文件访问」；`vibelab.yaml` 隐私口径：无账号、无云同步、无统计、无崩溃上报、无广告，allowBackup=false | 调研报告未记录其 PICO 版权限清单（待核，需查商店权限说明或包体） | 商品宣称 USB / 云端 / 网络 / WiFi 共享；若含网络功能可能声明联网权限，具体以商店页/包体为准（待核） | F03、F04；C02；C07 |
| 文件来源（公开口径） | SAF 授权文件夹（含 Download）、GazeDrop 收件箱（系统 VIEW/SEND 分享）、U 盘经系统 StorageProvider/SAF（usb.host feature 非必需）；SMB/NAS 顺延 v1.1，v1.0 无入口 | 报告候选分析梳理上游技术积木：本地/USB（SAF + USB host）、SMB2/3（smbj）、WebDAV、DLNA、PDF（PdfRenderer）、图片（Coil）、ZIP（zip4j）；此为上游能力映射，不等同 PICO VR 版实测 | 商店商品宣称支持 USB / 云端 / 网络 / WiFi 共享 | F04、F05、F06、F14；C02、C03 |
| 预览 / 传输 | 图片手势缩放旋转平移、PDF 翻页、ZIP 三级目录树展开/条目预览/提取、文本与视频类型预览；TransferQueue 五态 + IO 真实复制 + 进度 | 上游为全平台文件管理器，具备上述常见文件能力；PICO VR 版的预览/传输体验公开评论样本极少（免费版仅 8 个评分） | 评论量极小（仅 1 条 2 星评分），无足够公开体验数据 | F08、F09；C01、C02、C03 |
| 语言 / 无障碍 | 简中/English 即时切换（200+ 键 + 反射完整性测试）；三档字号、降低透明度实白表面、减弱动效、≥60dp 热区、全量 contentDescription | 调研报告未记录 PICO 版语言与无障碍口径（待核） | 同左（待核） | F10；C07 |
| 商店口碑（2026-12-04 口径） | 调研的 26 个商店应用表中未见其商店页；物料面向 Vibe Lab / Space Program 提交，上架状态待核 | 商店推荐率 63%；8 个评分（1→5 星分布 3/0/2/0/3） | 1 个评分（1 条 2 星） | F17；C01；C02；C05 |
| 退款 / 购买风险 | 开源免费、无内购无买断，不涉及退款 | 免费版无购买环节 | 买断 ¥99.9；按 PICO 官方退款政策，直接购买应用在 14 个自然日内、全设备累计使用 ≤120 分钟、详情页标注「支持退款申请」且首次申请时可自动退款；IAP/DLC/捆绑包不退。Pro 为买断应用，是否符合自动退款以详情页标注与客服执行为准（待核） | F02；C04；C07 |
| 维护活跃度（公开数据） | GitHub 仓库 2026-12-04 当日有推送（`gh repo view` pushedAt） | PICO 版 2026-09-05 更新；上游仓库最近代码提交 2026-06-02（来源表 gh API 复核） | 与免费版同日（2026-09-05）更新 | F02；C01、C02、C03 |

### 6.1 对比数据来源清单（C 编号）

- **C01**：AnExplorer VR 文件管理器（中国区 PICO Store）https://store.picoxr.com/cn/detail/1/7293748670124703750 —— 2026-12-04 抓取：免费、推荐率 63%、8 评分（分布 3/0/2/0/3）、v6.0.8、38MB、2026-09-05 更新、开发者 DWorkS。
- **C02**：AnExplorer VR 专业版（中国区 PICO Store）https://store.picoxr.com/cn/detail/1/7576377778292031541 —— 2026-12-04 抓取：买断 ¥99.9（原价 ¥198.9）、1 条 2 星评分、2026-09-05、商品宣称 USB/云端/网络/WiFi 共享。
- **C03**：开源上游 [1hakr/AnExplorer](https://github.com/1hakr/AnExplorer)（Apache-2.0；2026-12-04 gh API 复核 2068 stars、最近提交 2026-06-02）；项目官网 https://anexplorer.io/open （自述 8M+ 下载、1.8M 活跃、4.2/5、免费层 + Pro、支持 VR 头显）；调研报告候选 3 的功能映射与合规判断。
- **C04**：PICO 商店退款政策官方页 https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/pico_store/e4f6c8d2-0415-47a7-8a7f-1e95015e7185_zh.html —— 14 自然日 + 累计 ≤120 分钟 + 页面标注 + 首次申请；内购/DLC/捆绑包不支持自动退款；客服 400-1006-822；5 工作日原路退回。
- **C05**：调研全文与方法：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-store-clones.md`（调研日 2026-12-04；解析商店详情页 `_ROUTER_DATA` 与公开评论接口；证据分级标注官方/第三方/媒体/用户评论）。
- **C06**：PICO 商店榜单接口 https://appstore-cn.picoxr.com/api/app/v1/ranking/list （2026-12-04 调用，榜单侧证新工具曝光路径）。
- **C07**：同报告「待验证」第 4、7 条：AnExplorer PICO 免费版/Pro 相对 Apache-2.0 上游的修改范围、Pro 闭源组件、签名与升级关系需源码与包体比对；买断应用退款标签与实际执行需真机购买流程验证。
- **C08**：同报告第四节定价观察：中国区工具类买断价格带 ¥21.9–99.9，评论区对「小工具卖 ¥59–99」价格敏感度高，频繁以竞品折扣与系统自带免费能力作为差评理由（商店评论归纳）。

### 6.2 对比结论（对外口径）

- 不贬低同行：AnExplorer 上游是下载量很大的成熟开源文件管理器，PICO 免费版仍在维护；本表只陈述公开数据，不评价其 PICO 版质量。
- SpatialFiles 可验证的差异点：① 原生 Spatial Compose 双空间窗口与眼手交互体系（F07、F10），而非手机文件管理器界面的直接拉伸（「手机/平板 UI 搬进 VR」是调研报告对商店工具整体的定性，见 C05 结论 10，对 AnExplorer 具体形态以其商店页与真机为准）；② v1.0 零权限、无 INTERNET 的离线本地链路（F03）；③ 自有代码 Apache-2.0 且完全免费，不存在买断/内购退款问题（F02、C04）；④ GazeDrop 系统分享投送与预览窗闭环（F06）；⑤ 中英双语与无障碍令牌体系（F10）。
- 必须承认的短板：SpatialFiles 截至 2026-12-04 没有商店评分与真机口碑（上架状态待核）；SMB/NAS、WebDAV、DLNA 等网络来源在 v1.1 路线（F14）；对比表中 AnExplorer PICO 版的权限、语言与实际功能未经包体/真机核验，相关单元格已标「待核」。

---

## 7. 发布前核对清单（逐条勾完再发）

**事实与口径**
- [ ] 所有文案只引用第 0 节 F01–F18 与第 6 节 C01–C08；新增功能表述先在 `/Users/ln/Developer/Personal/spatialfiles-xr` 仓库找到对应文件再写。
- [ ] 不出现 SMB / NAS / 局域网 / WebDAV / DLNA / 网盘 / 云同步宣传（v1.1 未交付，F14）；分镜与配图中无 `real-smb-*.png`。
- [ ] 不使用「最强 / 第一 / 颠覆 / 必装 / 全网第一 / 100%」等绝对化或夸大词；不编造下载量、评分、用户数、上线日期。
- [ ] 第 3.4 条 X 对比帖与第 6 节价格/评分，发布当日重新打开 C01/C02 商店链接核验；若数据变化，更新表格与帖子。
- [ ] 赛事截止日期（F17）发布前以 PICO 官方赛事页面复核，避免转述过期。

**占位符与合规**
- [ ] 替换 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`、`{{PICO 商店链接}}`；未上架则删除所有商店链接句，只留 GitHub。
- [ ] 隐私政策 URL 可先用已核验的仓库地址 https://github.com/Boulea7/spatialfiles-xr/blob/main/docs/PRIVACY.md ，商店若要求独立托管页再替换。
- [ ] 全文无个人姓名、手机号、住址、邮箱（`{{联系邮箱}}` 除外且由用户填写）、IP、设备序列号、令牌、内部群名/人名、公司内部信息。
- [ ] 不使用第三方游戏 / 影视 IP 的名称、角色、美术、梗图；BGM 与音效许可留存（CC0 / 已授权）。

**素材与发布**
- [ ] 配图从 `/Users/ln/Developer/Personal/spatialfiles-xr/store/` 取已生成物料；`real-*.png` 保留「真实界面 · JVM 渲染」角标或在文案中说明，不称为真机截图。
- [ ] 视频字幕在安全区内；竖版 1080×1920、30.0s、旁白 110–130 字；结尾仓库地址停留 ≥2.5s。
- [ ] B 站动态发布后把链接回填到项目看板；小红书首图大字在信息流缩略图可读；X 帖发布前核对字符数与链接折行。
- [ ] 评论区准备好三条标准回复：上架时间（以商店页为准）、SMB 路线（v1.1）、反馈渠道（GitHub Issues）；不承诺具体日期。
- [ ] 若后续上架 PICO Store，按商店要求补发行主体、隐私政策、退款标注；若未来引入付费，优先评估买断 + 退款标注或开源核心 + 赞助模式，避免不可退 IAP 的信任风险（C04、C08）。

## 8. 来源清单（本包全部关键事实的核验出处）

**本机文件（2026-12-04 读取）**
1. `/Users/ln/Developer/Personal/spatialfiles-xr/README.md`（106 行）：产品定位、v1.0 数据链路、屏幕清单、交互红线、架构、构建测试、许可。
2. `/Users/ln/Developer/Personal/spatialfiles-xr/store/README.md`（261 行）：商店物料规格、真实截图管线、detail 卡映射、SMB 截图用途限制、品牌参数与许可。
3. `/Users/ln/Developer/Personal/spatialfiles-xr/app/src/main/AndroidManifest.xml`：无 `<uses-permission>`、无 INTERNET 声明及回退说明注释。
4. `/Users/ln/Developer/Personal/spatialfiles-xr/vibelab.yaml`：Vibe Lab 清单隐私口径（第 32 行）与 SMB 顺延说明（第 33 行）。
5. `/Users/ln/Developer/Personal/spatialfiles-xr/ASSET_CREDITS.md`、`THIRD_PARTY_NOTICES.md`、`LICENSE`（Apache-2.0 文本）、`docs/PRIVACY.md`、`docs/SPEC.md`。
6. `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-store-clones.md`（302 行，调研日 2026-12-04）：第 2 节商店应用全景表、第 3 节候选 3（AnExplorer 对标）、第 4 节退款与定价观察、来源表 C01–C08 对应 URL。
7. 同目录兄弟稿件 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/marketing/posts/wordspace-xr.md` 的章节结构与 CC0 音乐核验口径（仅作格式参考，未引用其产品事实）。

**公开网页 / 接口（2026-12-04 核验）**
8. https://github.com/Boulea7/spatialfiles-xr —— `gh repo view` 实测：PUBLIC、Apache-2.0、默认分支 main、pushedAt 2026-12-04；隐私政策文件 https://github.com/Boulea7/spatialfiles-xr/blob/main/docs/PRIVACY.md 经 GitHub API 核验存在。
9. https://store.picoxr.com/cn/detail/1/7293748670124703750 （AnExplorer VR 免费版）；https://store.picoxr.com/cn/detail/1/7576377778292031541 （AnExplorer VR 专业版）——数据经调研文档第 2 节表格转引，原始抓取方法见来源 6。
10. https://github.com/1hakr/AnExplorer （Apache-2.0 上游，2068 stars）；https://anexplorer.io/open （开发者自述下载量与免费层 + Pro）。
11. https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/pico_store/e4f6c8d2-0415-47a7-8a7f-1e95015e7185_zh.html （PICO 商店退款政策官方页）。
12. https://appstore-cn.picoxr.com/api/app/v1/ranking/list 与 https://appstore-cn.picoxr.com/api/app/v1/comment/comments （PICO 商店公开榜单/评论接口，调研调用配方见来源 6）。

**待核事项汇总**：SpatialFiles 的 PICO 商店上架状态与链接；`{{发行主体}}`、`{{联系邮箱}}`、正式 `{{隐私政策网址}}`；AnExplorer PICO 版权限清单、语言支持与包体/上游代码关系（C07）；AnExplorer Pro 买断退款标签的实际执行；PICO Space Program 赛事截止日期的官方页面复核；所有第三方价格/评分在发布当日的最新值。
