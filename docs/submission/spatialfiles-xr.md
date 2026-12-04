# SpatialFiles（空间文件柜）比赛申报稿

> 用途：PICO Space Program 2026（官网报名弹窗 + Vibe Lab 作品字段 + 官网作品确认）与第十一届金陀螺奖申报，可直接粘贴。
> 核对日期：2026-12-04。产品事实全部来自作品公开仓库 <https://github.com/Boulea7/spatialfiles-xr>（下文用仓库根相对路径标注）；赛事字段与素材规格来自本材料包 `docs/handoff/CONTEST_SUBMISSION_FLOW.md`（下称「流程稿」，2026-12-04 匿名只读核对）。
> 本稿不含组长姓名、手机号、微信、邮箱等个人信息；这些字段由申报人本人在官方表单填写。提交当天须按第 9 节更新 Commit ID。

---

## 一、PICO Space Program 申报

### 1. 作品名

- 中文名称：**空间文件柜**
- 英文/品牌名：**SpatialFiles**（报名与海报建议写作「空间文件柜 SpatialFiles」）
- 应用包名：`io.github.boulea7.spatialfiles`；版本名 `1.0.0`（versionCode 1）
- 依据：`vibelab.yaml` 的 `app.name: "空间文件柜"`、`version.name: "1.0.0"`；`app/build.gradle.kts` 的 `applicationId`/`versionName`；`README.md` 首段。

### 2. 一句话简介

**（A）官网报名弹窗「创意简介」——表单 maxlength=100 字符，以下 98 字符（按字符计），可直接粘贴：**

> PICO 空间文件柜：W1/W2 双窗同屏管理本地与 U 盘，SAF 授权持久访问，GazeDrop 投件直达预览，图片/PDF/ZIP 与五态传输；注视捏合、手柄、键盘等价，中英双语、离线开源。

**（B）Vibe Lab「一句话简介」——限 80 字符，沿用 `vibelab.yaml` 现有 slogan（49 字符）：**

> PICO 空间里的本地文件柜：SAF / U 盘 / GazeDrop 授权访问，双窗预览与传输。

**（C）若报名表按「100 字」宽松计数，可用更完整的 136 字版（不建议用于 maxlength=100 的弹窗）：**

> 空间文件柜是原生 PICO 空间文件应用：W1 主窗与 W2 预览窗同屏，经 SAF 授权访问下载文件夹与 U 盘，一键承接 GazeDrop 投件，支持图片/PDF/ZIP 预览与五态传输；注视捏合、手柄、键盘三通道等价，中英双语、离线可用、Apache-2.0 开源。

### 3. 作品介绍（要求 300–500 字；本正文 347 个汉字、含技术词与标点共 513 字符，可直接粘贴）

空间文件柜是面向 PICO 空间计算设备的原生文件管理应用，以 Kotlin 与 PICO Spatial SDK 6.3.4 Spatial Compose 构建，白色液态玻璃界面，默认简体中文、可一键切换英文。

它没有把手机文件管理器拉伸成一块 2D 面板，而是采用 W1 文件柜主窗与 W2 独立预览/传输窗在共享空间同屏的双窗结构：主窗负责来源导航、目录树、搜索排序与增删改查，预览窗负责图片、PDF、ZIP、文本的应用内查看和传输进度，两窗可同时操作。

文件链路真实接通：经系统存储访问框架授权用户文件夹，持久化读写权限并在重启后自动恢复；U 盘经系统卷提供方访问；GazeDrop 收件箱约定固定目录，通过系统分享 Intent 把图片、PDF、ZIP、文本直达预览；复制移动由排队、进行、完成、失败、取消五态队列驱动，进度、取消与失败分类清晰。

交互以注视高亮加裸手捏合为主，双手捏合缩放图片，手柄射线扳机与物理键盘等价兜底；60dp 热区、三档字号、降低透明度与减弱动效覆盖无障碍需求。v1.0 不声明网络权限，无账号、无统计、无广告，Apache-2.0 开源，160 个自动化测试与真实渲染素材支持克隆构建复现。

**事实依据：** 定位与双窗见 `README.md` 首段及「v1.0 范围与数据链路」、`docs/SPEC.md` §1 与 §6（W1/W2 拓扑）、`vibelab.yaml` 的 `spatial.containers`；SAF/U 盘/GazeDrop/五态队列见 `README.md` 第 11–13 行、`docs/SPEC.md` §4.1 第 3/6/14 项与 §5 流程 F1/F5；交互与无障碍见 `docs/SPEC.md` §8–§9；隐私、许可与测试见 `vibelab.yaml` description、`README.md`「构建与验证」「许可与素材」、`LICENSE`。

### 4. 操作说明（编号步骤；四通道等价映射依据 `docs/SPEC.md` §9）

**输入通道口径（诚实）：** 应用基于 PICO Spatial SDK 6.3.4 Spatial Compose 的标准空间输入：系统 InteractionKit 把注视映射为面板 hover 高亮（全部自定义可点元素链式调用 `com.pico.spatial.ui.foundation.hover.spatialHoverEffect()`，见 `ui/FilesKit.kt`、`ui/CabinetScreen.kt`、`ui/PreviewWindow.kt` 等；hover 零触觉、零音效、不触发动作）；裸手捏合即点击/确认；手柄射线+扳机等价；物理键盘兜底。应用自身不声明 `EYE_TRACKING`/`HAND_TRACKING`/`com.picovr.permission.SPATIAL_DATA` 权限、不直接读取眼动或手部数据（`app/src/main/AndroidManifest.xml` 顶部注释、`docs/SPEC.md` §10），注视/眼动与手势能力由系统输入通道和设备提供。

1. **启动与首次授权**：戴上头显启动「空间文件柜」，W1 主窗显示源导航与首启引导卡。注视「选择文件夹」（眼动/注视指向，出现高亮）→ 裸手捏合；或手柄射线指向后扣扳机；或键盘 Tab 聚焦后 Enter/Space。在系统 SAF 选择器中选「下载」或任意文件夹（也可选 U 盘卷）；授权后源导航变为「已授权」并显示文件数，列表显示真实文件。授权经 `takePersistableUriPermission` 持久化、写入 `sources.json`，重启自动恢复；授权失效时源顶部出现「需要重新授权」状态条与重授按钮，不影响其他源。
2. **浏览、搜索与整理**：注视/射线指向目录项出现高亮，捏合/扳机进入，面包屑与目录返回栈同步。滚动列表可用裸手捏合拖拽列表或滚动条、手柄射线拖拽/摇杆、键盘 ↑/↓ 与 PageUp/PageDown。点搜索框后用系统 IME 输入文件名即时过滤（支持中文拼音与物理键盘），键盘 Ctrl+F 可聚焦搜索（`docs/SPEC.md` §9）。可切换名称/修改时间/大小排序与网格/列表视图。长按捏合约 350ms（带进度环）或手柄菜单键打开上下文菜单：打开、预览、重命名、删除、复制到…、移动到…、查看信息。重命名对话框支持物理键盘+中文 IME、F2 触发；删除须在二次确认对话框确认（明示永久删除、不进回收站），键盘 Delete 后 Enter 确认。
3. **打开预览（W2 独立窗）**：在 W1 对图片/PDF/ZIP/文本捏合或扳机点按，W2 预览窗打开对应内容；W2 未开则按固定 id 创建，已开则前置并换内容。视频/音频不在应用内解码，经 FileProvider 生成带临时读授权的 `content://` 转交外部播放器或系统选择器。
4. **图片预览与变换**：裸手双手同时捏合并改变两手间距即可缩放（0.5–4×，以双手中点为锚、边界阻尼）；单手捏合拖拽平移；双击复位；注视底部工具条捏合可放大/缩小/复位/上一张/下一张/旋转 90°/查看信息。手柄用扳机拖拽平移、摇杆上下缩放或点工具栏按钮。**键盘兜底已实现**于 `app/src/main/kotlin/io/github/boulea7/spatialfiles/ui/PreviewWindow.kt`（第 227–235 行 `onKeyEvent`）：`+`/`=` 放大、`-` 缩小、`0` 复位、`←`/`→` 上一张/下一张。所有变换只作用于图像层，文件名与「大小 · 格式 · 宽×高」元信息固定。
5. **PDF / ZIP / 文本预览**：PDF 经系统 `PdfRenderer` 逐页渲染，按钮/滑动/PageUp/PageDown 翻页，可缩放平移，离开页面回收位图；渲染失败显示中文提示并可「用其他应用打开」。ZIP 显示真实层级目录树（`core/zip/ZipTreeBuilder.kt`），目录整行可展开，文件行可「预览」或「提取」；支持「全部解压到…」并选择 SAF 目标目录；UTF-8 标志缺失的中文 ZIP 按 GBK 回退（`core/zip/ZipNameCodec.kt`），拒绝 `..` 路径穿越，加密 ZIP 明确提示暂不支持。
6. **复制/移动与传输队列**：上下文菜单选「复制到…/移动到…」并选择目标源与目录（跨授权树走字节流复制）；同名策略为自动重命名/覆盖（二次确认）/跳过。W2 传输列表展示排队、进行、完成、失败、取消五态与进度，可取消、失败分类给因。
7. **GazeDrop 投件直达**：路径 A——W1 首页「GazeDrop 收件箱」卡片进入约定目录 `Download/GazeDrop`；路径 B——在电脑端或系统文件/相册中对图片、PDF、ZIP、文本点「分享 → 空间文件柜」（或系统「打开方式」`ACTION_VIEW`/`ACTION_SEND`），应用 `singleTask` 冷/热启动均解析 content URI、查询显示名与大小后直达 W2。收件文件只读，不移动、不删除。
8. **返回与多窗**：返回优先级为对话框 → 上下文菜单 → W2 关闭 → W1 子路由（设置）→ 目录返回栈 → 根页退出应用；手柄 Y/B 与系统返回经 Android 13+ `OnBackInvokedCallback` 统一拦截（`platform/LaunchActivity.kt`），另有屏幕返回按钮/系统手势与键盘 Esc。W1、W2 可同屏并存，窗口尺寸与位置记忆到 `settings.json`。
9. **设置与无障碍**：W1 顶部一键切换中文/English（StateFlow 即时生效、不重建 Activity）；设置内提供标准/大/特大三档字号、降低透明度（所有玻璃表面转为近不透明实白）、减弱动效（加载指示改为静态图标）、触觉与提示音开关。捏合提交才有短触觉与唯一 CC0 提示音（`app/src/main/assets/audio/spatial_commit_cue.wav`，登记于 `ASSET_CREDITS.md`），设置中可关闭。

### 5. 赛道与作品类型（按官方规则）

- **意向赛道（官网报名单选）**：`android` —— **Spatial 空间应用创作**（官方映射：Android Kotlin Compose，Vibe Lab 技术栈选 Android Spatial）。依据流程稿 §2.1 赛道映射表；仓库 `vibelab.yaml` 为 `build.tech_stack: android_spatial`。
- **Vibe Lab 内容分类**：**应用**（`app.category: application`，非游戏）。
- **内容标签**：清单使用官方预设键 `vibelab_server_vibe_app_tag_utility`，对应官方字典「实用工具」（`vibelab.yaml` `app.tags`；流程稿 §2.2 标签字典含办公效率、实用工具等 10 项）。提交时可按登录后表单实时字典再加「办公效率」等自定义标签（最多 10 个、每个 ≤10 字符，以实时校验为准）。
- **特性标签**：`vibelab.yaml` `build.features` 仅声明 `controller_support`（支持手柄），注释明确「只声明已实现并验证的能力：手柄 / 标准空间交互（注视高亮 + 捏合提交 + 手柄返回）」。建议表单勾选「支持手柄」；「手势追踪」「视线追踪」是否勾选以提交前真机验证为准（见第 11 节），申报不夸大。
- **AI 创作过程披露（Vibe Lab 必填项，按 `vibelab.yaml` 如实填写）**：AI IDE/创作工具 = `Claude Code`；主要 AI 模型 = `Claude（haiku 与 opus 混合）`（清单注释说明：大扇出调研/测试/物料脚本以 Haiku 为主力，关键架构、评审与收尾由 Opus 完成）。

### 6. 技术栈与版本

| 项 | 版本 / 取值 | 仓库依据 |
| --- | --- | --- |
| 语言 | Kotlin 2.1.20 | `gradle/libs.versions.toml` |
| 构建 | Android Gradle Plugin 8.13.2、Gradle 8.13 wrapper；云打包 JDK 17、本机验证 JDK 21；字节码目标 11 | `gradle/libs.versions.toml`、`app/build.gradle.kts`、`README.md` |
| UI 框架 | Jetpack Compose + Kotlin Compose Compiler 插件；PICO Spatial SDK BOM **6.3.4**（core / foundation / ui-platform / ui-foundation / ui-design / ui-sense / ui-tracking） | `app/build.gradle.kts`、`gradle/libs.versions.toml`、`vibelab.yaml` `spatial.sdk` |
| 目标平台 | PICO Space Pro（B3110，PICO OS 6 / 底层 Android 16）；`compileSdk=35`、`targetSdk=35`、`minSdk=32`；ABI `arm64-v8a`；ELF 16KB 页对齐（`p_align >= 0x4000`） | `docs/SPEC.md` 抬头、`app/build.gradle.kts`、`vibelab.yaml` `build` |
| 关键依赖 | androidx.core-ktx 1.13.0、appcompat 1.6.1、documentfile 1.0.0；SAF `DocumentFile` 适配器；系统 `PdfRenderer`/`ImageDecoder`；ZIP 树与中文编码为自研纯 Kotlin（v1.0 不打包 smbj / Apache Commons Compress） | `gradle/libs.versions.toml`、`app/build.gradle.kts`、`README.md`「许可与素材」、`core/zip/` |
| 质量验证 | 160 个 Gradle JVM/Robolectric 测试全部通过（含 22 张 Roborazzi 真实 Compose 截图断言）；Python 物料/校验工具链 106 个 unittest 通过（`store/README.md` 另记工具套件 111 个测试方法） | `README.md`「构建与验证」、`store/README.md` |
| 打包形态 | 单一 Application module；网页表单不传 APK，由 Vibe Lab 按 GitHub 仓库+Commit 云端打包并统一签名；release 默认无签名配置、仓内无 keystore/密钥 | `vibelab.yaml` 注释、`app/build.gradle.kts` release 块、流程稿 §2.3 |
| 提交前自检 | `python3 -I tools/vibelab_check.py .` 校验清单、素材规格与项目静态规则；`tools/make_icon.py --check` 校验 R1001 图标红线 | `README.md`、`store/README.md`「Before submission」 |

### 7. 多窗口说明

- **W1 文件柜主窗**：Manifest `windowcontainer.id = MainPlanarWindow`，Form.Planar，尺寸 1120×680 dp，Launcher 启动即建，是进程级导航根。
- **W2 预览/传输独立窗**：固定 id `spatialfiles_preview`（`Main.kt` 的 `PREVIEW_WINDOW_ID`），920×780 dp，Planar + Dynamic；图片/PDF/ZIP/文本预览与五态传输列表共用此窗。
- **同屏协作**：W1 与 W2 在 PICO Shared Space 同屏；W1 是唯一导航根（来源切换、目录下钻、设置均为 W1 内路由，不开第三窗），W2 关闭只释放预览资源与焦点、不销毁应用级 `FileCabinetController`；窗口尺寸/位置记忆到 `settings.json`。评审可在 W1 浏览目录的同时在 W2 查看图片/PDF 或观察传输进度（`docs/SPEC.md` §6 窗口拓扑表与拓扑段；`vibelab.yaml` `spatial.containers`）。

### 8. 开源许可

- **产品代码与原创素材：Apache License 2.0**（仓库根 `LICENSE` 为全文；`README.md`「许可与素材」、`docs/SPEC.md` 抬头均声明）。
- **第三方台账**：`THIRD_PARTY_NOTICES.md` 登记全部第三方依赖的名称、版本与许可；`ASSET_CREDITS.md` 逐件登记进入仓库的素材来源、作者与许可。
- **素材许可要点**：唯一运行时音频 `app/src/main/assets/audio/spatial_commit_cue.wav` 由 Kenney Interface Sounds（CC0-1.0）转码而来；海报/图标管线字体 `tools/fonts/NotoSansSC-VF.ttf` 为 Noto Sans SC、SIL Open Font License 1.1（仅工具合成使用，不打进 APK）；应用内原创线性图标在 `app/src/main/kotlin/io/github/boulea7/spatialfiles/icons/FilesIcons.kt`，随 Apache-2.0 发布；部分通用操作图标使用 PICO Spatial SDK 设计系统 `PicoIcons`，作为 Maven 依赖编译链接、受平台许可约束，仓库不复制、不再分发其图标或二进制。
- **平台 SDK**：PICO Spatial SDK 6.3.4 为平台专有 EULA 的 Maven 依赖（`com.pico.spatial:bom:6.3.4`），本仓不复制、不再分发其二进制。
- **合规红线**：v1.0 不引入任何 GPL/AGPL 代码（`docs/SPEC.md` §11）；不反编译、不复制任何商业文件管理器的代码、图标、文案或素材；竞品名称只出现在仓库调研文档，不进入 App 文案与商店物料（`docs/SPEC.md` §3）。

### 9. 仓库地址与 Commit ID

- **GitHub 仓库（公开）**：<https://github.com/Boulea7/spatialfiles-xr>（本机 `git remote -v` 核对 origin 指向同一地址；`vibelab.yaml` `build.repo_url` 一致；`repo_visibility: public`，无需配置 Deploy Key）。
- **当前 main HEAD（2026-12-04 13:14 本机核对）**：`13764918f2a07ffb6e70b6f10f5988e24a01cbbb`（40 位；提交信息 `chore: remove machine-specific paths before publishing`；提交时间 2026-12-04 12:59:02 +0800；工作区干净）。该 SHA 与本材料包 `docs/PUBLISHED_REPOS.md` 第 13 行登记的「首次发布 main 提交 ID」一致。
- **提交当天必须更新**：`docs/PUBLISHED_REPOS.md` 明确「表中提交 ID 是首次发布时的 main 头；后续迭代会产生新提交，比赛提交时要以提交当天的最新提交 ID 为准」。提交前在仓库根执行 `git rev-parse main`（等价 `git rev-parse HEAD`）取最新 40 位十六进制 SHA，填入 Vibe Lab「GitHub Commit ID」与评审锁定版本；Vibe Lab CLI 路线下 `vibelab.yaml` 刻意省略 `commit_sha`，CLI 自动使用本地 git HEAD（见 `vibelab.yaml` 头注释），网页表单需手填。
- **官网「提交作品」弹窗**还需本人填写：报名时的 11 位手机号（须与报名记录匹配）、作品名称「空间文件柜」（须与 Vibe Lab 一致）、GitHub 链接、确认已提交 Vibe Lab（流程稿 §2.4）。截止 2026-12-19 09:00（北京时间）锁定评审版本（流程稿 §1、§2.6）。

### 10. 素材清单与规格自检（路径均为作品仓库根相对路径；尺寸/字节为 2026-12-04 用 `sips`/`ls` 实测）

| 素材 | 仓库相对路径 | 实测规格 | 官方规格（流程稿 §2.3） | 自检 |
| --- | --- | --- | --- | --- |
| 作品图标 | `store/icon-1024.jpg` | 1024×1024 JPEG(JFIF)，62,229 字节（≈61 KiB），二进制无 EXIF 标记 | 1024×1024；JPG/PNG；≤4 MB；赛事规则按必备 | PASS |
| 图标源文件 | `store/source/icon-source-1024.png` | 1024×1024 透明底原创三抽屉柜标 | 供 `tools/make_icon.py` 生成上传 JPG 与 R1001 三层图标 | 已入库 |
| 宽幅宣传海报 | `store/poster-2560x1440.jpg` | 2560×1440（16:9）JPEG，325,469 字节（≈318 KiB），无 EXIF | 16:9、2560×1440、JPG ≤5 MB、源图短边 ≥800 px | PASS |
| 方形海报 | `store/square-poster-1024.jpg` | 1024×1024 JPEG，90,015 字节（≈88 KiB） | 赛事规则：1:1 1024×1024 JPG ≤5 MB | PASS |
| 详情图 1（图片预览窗+传输） | `store/detail-1.jpg` | 2560×1440 JPEG，221,737 字节 | 1–7 张；16:9 2560×1440；JPG/PNG ≤5 MB | PASS |
| 详情图 2（PDF/图片预览） | `store/detail-2.jpg` | 2560×1440 JPEG，204,796 字节 | 同上 | PASS |
| 详情图 3（ZIP 浏览解压） | `store/detail-3.jpg` | 2560×1440 JPEG，171,599 字节 | 同上 | PASS |
| 详情图 4（GazeDrop 收件箱） | `store/detail-4.jpg` | 2560×1440 JPEG，244,032 字节 | 同上 | PASS |
| 真实界面源图（24 张） | `store/screens/real-*.png` | W1 为 2240×1360、W2 为 1840×1560、ZIP 树焦点 1840×2080；Robolectric NATIVE 图形 + Roborazzi 渲染生产 Compose | 海报/详情由 `tools/make_poster.py` 合成，每张详情卡带「真实界面 · JVM 渲染」角标 | 与 `store/README.md` 清单一致 |
| 演示视频 | **仓库内暂无**（`find` 无 mp4/mov/webm；`vibelab.yaml` `videos: []`） | — | 选填：最多 3 个 MP4、≤500 MB、1080p/1440p、每组需封面 | **待补**：建议提交前录 1–3 分钟真机实录 |

素材合规自检：四张详情图与海报均由真实 Compose 渲染画面合成（缺屏时脚本才回退示意 mock 并打「示意」角标，当前 `store/screens/` 齐全故无示意）；v1.0 海报与详情**不引用** 6 张 `real-smb-*.png` 预留截图、无 SMB/NAS 或网络权限宣传（`store/README.md`「SMB 截图用途说明」）；物料文案无竞品名称、无未授权第三方 IP；海报对比度经 `tools/test_make_poster.py` 的 WCAG 公式回归（角标填充 ≥4.5:1）。重跑命令见 `store/README.md`：`./gradlew --offline :app:recordStoreScreens` 后 `uv run --with pillow python3 tools/make_poster.py`，再 `python3 -I tools/vibelab_check.py .`。

### 11. 已知限制（如实申报，不回避）

1. **SMB/NAS 真实连接顺延 v1.1**：按 `docs/SPEC.md` §4.2 的回退闸门执行记录（2026-12-04），离线 Gradle 缓存无 smbj 依赖，v1.0 不声明 `INTERNET`/`ACCESS_NETWORK_STATE`（合并清单核验仅有 androidx 自动生成权限），生产导航移除 SMB 入口；仓库保留 SMB 中文表单、全角句点拦截、分步诊断建议、已保存服务器、`ServerStore`/`CredentialCipher` 及对应测试与 6 张截图，作为 v1.1 基础，但 v1.0 商店页与简介不宣传该能力。
2. **真机验证、soak 报告与演示视频尚未入库**：仓库 `docs/` 仅 `PRIVACY.md`、`SPEC.md`、`VIBELAB_RULES.md`，无真机矩阵报告或 30 分钟稳定性报告，仓库内无视频文件。现有 160 个测试为 JVM/Robolectric 层；Spatial 宿主窗口（`DefaultWindowContainer`/`WindowContainer`）、触觉与音频 CompositionLocal 不在 JVM 截图渲染范围（`store/README.md`）。建议按流程稿 §2.5 预约 2026-12-04 至 12-18 的周五/六/日北京/上海/广州工区真机调试并录制实录。
3. **眼动/裸手能力依赖系统通道与设备**：应用未申请眼动/手部/空间数据权限，不直接读取眼动或手部数据；注视高亮与捏合由 PICO Spatial SDK InteractionKit 提供，双手缩放等裸手手势的实际跟手表现以真机与 PICO OS 版本为准；`vibelab.yaml` 特性标签只正式声明 `controller_support`。
4. **功能边界**：不内置视频/音频解码播放（转交外部播放器）；不支持 RAR/7z、加密 ZIP 写入、PDF 批注/表单、内置文本编辑器、云盘直连、WebDAV/FTP/SFTP、NAS 自动发现（`docs/SPEC.md` §11）；v1.0 不做前台服务与通知，传输在进程存活期由应用级协程完成。
5. **提交事务待本人完成**：组长真实姓名、团队人数（≤4）、团队名称、手机号、微信、邮箱等不在本稿与公开仓库中（`vibelab.yaml` 刻意不填联系邮箱，反馈走 GitHub Issues）；金陀螺报名截止 2026-12-06，早于本稿核对日，表单实际类目名与字段须以微信二维码/「阅读原文」落地页实时显示为准（流程稿 §3.3、§5.3）。

---

## 二、第十一届金陀螺奖申报

### 12. 建议参评类目

**首选第 12 类「VR/AR 创新之星」**（2026-11-03 启动长图逐个数出的 14 类目原名；报名表单内实际类目名称以微信二维码/「阅读原文」落地页实时显示为准，流程稿 §3.3、§5.3）。

理由：

1. 本作品是独立开发者/小团队完成的原生 XR 空间应用，核心创新在产品形态与交互范式——把文件管理从「把手机文件管理器拉伸成一块 2D 面板」改为 W1 主窗 + W2 独立预览窗同屏的空间双窗结构，并形成 GazeDrop 投件直达预览、四通道等价交互、隐私优先开源的完整闭环，与该类目表彰创新性 XR 产品/项目/团队的定位最贴切。
2. 其余类目均不匹配：第 1–5、7 类为 AI 眼镜、VR/MR 硬件、AR 光学、机器人遥操作数采、微显示等硬件/技术类目（本作为纯软件应用，依赖 PICO 平台但不自研硬件）；第 8 类「年度最佳 AI 3D 应用」要求产品内含 AI 3D 能力，本作品功能不含 AI（AI 仅作为开发工具链在 Vibe Lab 字段如实披露）；第 9 类为游戏、第 10 类为虚拟现实电影、第 11 类为 LBE 大空间内容，均与生产力工具不符；第 13、14 类为企业贡献/影响力企业类目，与开源个人/小团队申报主体不匹配。
3. **备选第 6 类「年度最佳 XR 技术创新」**：双窗容器架构、SAF 持久授权状态机、五态传输队列、中英反射完整性测试与「真实 Compose 渲染」物料管线具备可陈述的技术含量。若实时表单允许一件作品报多个类目或评审更侧重技术维度，可兼报或改投；是否可多选以表单规则为准。

### 13. 200 字作品介绍（可直接粘贴；约 220 个汉字）

> 空间文件柜 SpatialFiles 是面向 PICO 空间计算平台的原生开源文件管理应用，使用 Kotlin 与 PICO Spatial SDK 6.3.4 构建。作品以 W1 主窗与 W2 独立预览/传输窗同屏的双窗空间结构，打通 SAF 授权文件夹、U 盘外接存储与 GazeDrop 投件三条真实本地文件链路，支持图片双手缩放、PDF 与 ZIP 应用内预览、五态传输队列和中英双语即时切换。注视高亮加裸手捏合为主交互，手柄射线与物理键盘提供等价路径，并配备三档字号、降低透明度、减弱动效等无障碍设置。v1.0 不声明网络权限，无账号、无云同步、无统计上报，代码以 Apache-2.0 开源，配套 160 个自动化测试与真实 Compose 渲染的商店物料，是空间生产力工具从架构到隐私的完整工程实践。

### 14. 技术亮点 5 条

1. **原生空间双窗架构**：基于 PICO Spatial SDK BOM 6.3.4 的 Spatial Compose，W1 `MainPlanarWindow`（1120×680 dp）与固定 id `spatialfiles_preview` 的 W2（920×780 dp，Planar + Dynamic）在 Shared Space 同屏；应用级 `FileCabinetController` 以 StateFlow 单例统一持有来源、目录、预览与传输状态，W2 反复开关只重建内容、不销毁控制器，窗口数与 Compose 树不增长（`vibelab.yaml` `spatial.containers`；`docs/SPEC.md` §6；`README.md` 架构节）。
2. **真实接通的本地文件链**：`LaunchActivity` 注册系统 `OpenDocumentTree` 并立即 `takePersistableUriPermission(READ|WRITE)`；`platform/saf/SafFileSource`（DocumentFile）实现零 Android 依赖的 `core/browse/FileSource` 端口（列目录/重命名/新建文件夹/删除/流式复制）；`core/persistence/SourceStore` 以 `sources.json` 原子写 + `.bak` + 损坏隔离持久化 tree URI，`SpatialApplication` 启动时在 IO 协程恢复重建；U 盘经 ExternalStorageProvider 卷授权并监听插拔；授权失效有「重新授权」状态机（`README.md`「v1.0 范围与数据链路」；`docs/SPEC.md` §4.1 第 3/6 项）。
3. **GazeDrop 投件闭环与最小权限暴露**：固定约定目录 `Download/GazeDrop` 派生自授权 Download 树；Manifest 注册 `ACTION_VIEW`/`ACTION_SEND`（`image/*`、`application/pdf`、`application/zip`、`*/*`），`singleTask` Activity 冷/热启动均解析 content URI、查询显示名与大小后直达 W2；FileProvider（authority `io.github.boulea7.spatialfiles.fileprovider`）只暴露 `cache/shared/` 与 `files/spatialfiles/transfers/` 两个子目录，外部打开带临时读授权（`README.md`；`docs/SPEC.md` §5 F5、§10 权限表）。
4. **四通道等价交互与无障碍红线**：系统 InteractionKit 注视映射为 hover 高亮，全部自定义可点元素链式 `spatialHoverEffect()` 且 hover 零触觉零音效；裸手捏合确认、长按约 350ms 拖拽/菜单、双手捏合间距缩放（0.5–4×）、单手拖拽平移；手柄射线+扳机与 Android 13+ `OnBackInvokedCallback` 返回优先级链（对话框→菜单→W2→子路由→返回栈→退出）；物理键盘在图片窗实现 `+/-/0/←/→`（`ui/PreviewWindow.kt` 第 227–235 行），另有 Tab/IME/Esc 等兜底；可点区域 ≥60dp、三档字号、降低透明度经 CompositionLocal 贯穿全部玻璃表面、减弱动效；200+ 中英文案键有反射完整性测试（`docs/SPEC.md` §8–9；`README.md` 交互红线）。
5. **隐私优先与可复现工程质量**：v1.0 合并清单不声明 `INTERNET` 等任何网络权限，无账号、无云同步、无统计、无崩溃上报、无广告、`allowBackup=false`，中英双语隐私政策见 `docs/PRIVACY.md`；产品代码与原创素材 Apache-2.0；160 个 Gradle JVM/Robolectric 测试全部通过；`store/screens/` 24 张真实界面 PNG 由 Robolectric NATIVE 图形 + Roborazzi 1.49 渲染生产 Compose，截图测试断言 PNG 存在、>30KB 与精确 IHDR 尺寸；海报与图标由参数化 Python 管线合成并通过 WCAG 对比度、CJK 断行、品牌回归与 `tools/vibelab_check.py` 规则自检（`README.md`「构建与验证」；`store/README.md`；`ASSET_CREDITS.md`）。

### 15. 海报与演示素材路径（金陀螺材料可直接复用）

- 宽幅主视觉海报：`store/poster-2560x1440.jpg`（2560×1440 JPG，约 318 KiB）
- 方形海报：`store/square-poster-1024.jpg`（1024×1024 JPG，约 88 KiB）
- 作品图标：`store/icon-1024.jpg`（1024×1024 JPG，约 61 KiB）
- 详情截图：`store/detail-1.jpg`、`store/detail-2.jpg`、`store/detail-3.jpg`、`store/detail-4.jpg`（均 2560×1440 JPG）
- 真实界面渲染原图：`store/screens/real-*.png`（24 张，含中英主窗、首启授权、设置/无障碍、图片/PDF/ZIP 预览、五态传输、GazeDrop 收件箱）
- 演示视频：仓库当前无视频文件（`vibelab.yaml` `videos: []`）；建议补录 1–3 分钟 PICO 真机真实运行实录，前 15 秒展示 W1+W2 双窗同屏，随后覆盖 SAF 授权、U 盘/来源、图片缩放（手势/手柄/键盘各一次）、PDF/ZIP 预览、五态传输、GazeDrop 分享直达、中英切换与无障碍设置；MP4 并可附公开视频链接。金陀螺表单的视频/图片规格以报名表单实时要求为准（流程稿 §3.4）。
- 公开链接：仓库 <https://github.com/Boulea7/spatialfiles-xr>；隐私政策 `docs/PRIVACY.md`；完整规格 `docs/SPEC.md`。

---

## 三、路演三句话（决赛路演口播稿，每句一句）

1. 在头显里管理文件，过去要么是把手机文件管理器硬拉成一块 2D 面板，要么在授权、预览、传输之间反复跳应用；空间文件柜把文件柜原生做进 PICO 空间，W1 主窗和 W2 预览窗同屏协作。
2. 它接通了真实的本地文件链路——SAF 授权的下载文件夹和 U 盘重启不丢、GazeDrop 从电脑投来的文件一键直达预览、图片 PDF ZIP 不用跳出应用就能看，复制移动有五态进度，注视捏合、手柄和键盘三条通道完全等价，中英双语、飞行模式下完整可用。
3. v1.0 不申请网络权限、没有账号和统计，Apache-2.0 全开源，160 个自动化测试和由真实界面渲染的商店素材证明它不是概念片——评委克隆仓库就能构建、跑测试、复现整个作品。

---

## 附：提交前检查清单（供申报人本人执行）

- [ ] 金陀螺（截止 2026-12-06，最紧急）：微信打开官方启动文/倒计时文二维码或「阅读原文」，核对表单实时类目名（首选 VR/AR 创新之星）、字段与附件规格，粘贴第二节材料并保存回执。
- [ ] Space Program 报名弹窗：本人填写组长真实姓名、团队人数（≤4）、团队名称、手机号、微信、邮箱；创意简介用第 2(A) 节 98 字符版；意向赛道选 `android`（Spatial 空间应用创作）；勾选条款。
- [ ] Vibe Lab：本人 PICO 账号登录；作品名「空间文件柜」、一句话用第 2(B) 节、应用简介用第 3 节介绍并可附第 4 节操作说明；技术栈 Android Spatial、分类应用、标签实用工具、特性按第 5 节口径、AI 字段按第 5 节；上传第 10 节素材；Commit ID 用提交当天 `git rev-parse main` 最新值。
- [ ] 补录真机演示视频；若完成真机矩阵/soak，更新第 11 节限制口径后再提交。
- [ ] 官网「提交作品」弹窗：用与报名一致的手机号、作品名、仓库链接完成确认并保存提交码/截图；如需真机调试，按流程稿 §2.5 预约 12 月周五/六/日工区时段。
