# PhotoSpace 空间相册 — Vibe Lab 提交包（逐字段可粘贴）

> 用途：为应用仓库 `/Users/ln/Developer/Personal/photospace-xr`（GitHub `https://github.com/Boulea7/photospace-xr`）准备 PICO Vibe Lab「发布新作品」表单与 PICO Space Program 2026 关联提交的全部内容与素材。
> 核对日期：**2026-12-05**。表单实测依据：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05 只读实测，字段限制以实时页面为准）。
> 事实口径：所有功能、规格、数字均来自仓库 `photospace-xr` 的 README、`vibelab.yaml`、`app/build.gradle.kts`、`docs/`、`store/`、`ASSET_CREDITS.md` 与本机命令证据；字数用 `/usr/bin/python3 -I` 按 Unicode 码点 `len()` 实测。
> 本稿不含姓名、手机号、微信、邮箱等个人信息；联系邮箱与 Space Program 报名信息由申报人本人填写，所有「提交审核 / 勾选协议」动作由本人完成。
> 本包只在 kit 仓库新增本文件与 `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/` 素材副本，**未修改 `photospace-xr` 仓库任何文件**。

---

## 一、提交速查（关键值）

| 项 | 值 | 证据 / 备注 |
| --- | --- | --- |
| 作品名称 | **PhotoSpace 空间相册**（15/50 字） | `vibelab.yaml` `app.name`；海报与仓库一致；Space Program 官网确认必须同名 |
| GitHub 仓库地址 | `https://github.com/Boulea7/photospace-xr` | `git remote get-url origin`；`gh repo view` 确认 **PUBLIC**；发布后地址不可改 |
| GitHub Commit ID | `7cccef720512d7416dbca46a5f8ba596fd2a61ee` | 2026-12-05 `git rev-parse HEAD`；`git ls-remote origin refs/heads/main` 同为该 SHA；工作树 clean；与 `pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md` 第 18 行台账一致。**提交当天若 main 有新提交，必须替换为当天 `git rev-parse HEAD` 并确认已 push** |
| 包名 applicationId | `io.github.boulea7.photospace` | `app/build.gradle.kts`；非模板默认值；**首次提交后不可改**，当前值可直接用 |
| 版本名称（展示串） | `0.1.0`（5/50） | `versionName = "0.1.0"`、`versionCode = 1`；海报页脚印 `v0.1.0`，保持一致；versionCode 由平台覆写 |
| 技术栈 | **Android Spatial**（单选预设） | `vibelab.yaml` `build.tech_stack: android_spatial`；Kotlin 2.1.20 + PICO Spatial BOM 6.3.4 Spatial Compose |
| 内容类型 | **应用** | `vibelab.yaml` `category: application`（非游戏） |
| 特性标签 | **手柄**（建议只勾这 1 项；≥1 即可） | `vibelab.yaml` `build.features: [controller_support]`；眼动/手标签的加勾建议见 §六 R4 |
| 内容标签 | **影音娱乐**、**实用工具**（各 4/10 字，最多 5） | 页面默认中文字典项；yaml tag key `vibelab_server_vibe_app_tag_media_entertainment` 对应「影音娱乐」 |
| AI IDE | **Claude Code**（下拉预设直接选） | `vibelab.yaml` `build.ai_tool`；仓内 `tools/vibelab_rules.json` 预设含 Claude Code |
| 主要 AI 模型 | 自定义输入 **`Claude 系列`**（9/20 字符） | 实际为 Claude haiku 大扇出 + sonnet/opus 关键步骤混合（`vibelab.yaml` `build.ai_model`）；表单自定义上限 20 字符，故用伞称 |
| 队友 | 留空（选填） | `vibelab.yaml` `teammates: []`；若有真人队友，最多 3 位、每人 ≤20 字符纯文本姓名 |
| 联系邮箱 | **【用户本人填写，本包留空】** | 无星号但平台审核/通知经此送达；`PRIVACY.md` 联系渠道为 GitHub Issues，不含个人邮箱 |
| 目标发布地区 | 中国大陆地区（固定不可选） | CONSOLE_MAP §1.3 |
| 截止时间 | Vibe Lab 审核无硬截止；Space Program 报名+作品提交 **2026-12-19 09:00（北京时间）** | CONSOLE_MAP §2.1；建议 12-18 前完成 Vibe Lab 提交，留云端打包+人工审核时间 |
| 素材暂存目录 | `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/` | 图标 1 套（JPG+PNG）、海报 1、详情图 7（含 detail-6 计数修正版与 detail-7 眼动/捏合·双窗口交互标注图）、方海报备用 1 |
| 本稿路径 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/vibelab/photospace-xr.md` | 本文件 |

---

## 二、Vibe Lab 表单逐字段内容

> 填写顺序按表单锚点：目标发布地区 → 作品基本信息 → 素材物料 → 其他信息 → 提交须知。
> 三个长文本字段（版本说明 / 作品简介 / 审核备注）的**可直接粘贴全文**见 §2.2–§2.4，字数已用 Python 实测。

### 2.1 短字段填写表

| 表单字段 | 填写内容 | 字数 / 规格校验 | 来源文件 |
| --- | --- | --- | --- |
| 目标发布地区 | 中国大陆地区 | 固定项 | CONSOLE_MAP §1.3 |
| GitHub 仓库地址 | `https://github.com/Boulea7/photospace-xr` | URL 合法；仓库发布后不可改 | `git remote get-url origin`；`vibelab.yaml:68` |
| 仓库可见性 | 公开 | 已用 `gh repo view` 核实 `visibility: PUBLIC` | GitHub 实测；`vibelab.yaml:69` |
| GitHub Commit ID | `7cccef720512d7416dbca46a5f8ba596fd2a61ee` | 40 位十六进制 ✓ | `git rev-parse HEAD`（2026-12-05） |
| 技术栈 | Android Spatial | 单选预设，勿选「其他」 | `vibelab.yaml:70`；`app/build.gradle.kts` |
| 内容类型 | 应用 | 单选 | `vibelab.yaml:35` |
| 特性标签 | 勾选「手柄」 | 至少 1 项 ✓；页面选项原文：体感追踪/手势追踪/视线追踪/表情模拟/Avatar/混合现实/混合现实捕捉/手柄/不支持上述任何特性 | `vibelab.yaml:74-75` |
| 版本名称 | `0.1.0` | 5 ≤ 50 ✓ | `app/build.gradle.kts` `versionName` |
| 版本说明 | 粘贴 §2.2 全文 | **911 ≤ 1000** ✓ | 据 `vibelab.yaml:51-60` 重写 |
| AI IDE | Claude Code | 下拉预设项（页面选项含 Claude Code / Codex CLI / Cursor / Trae CLI / GitHub Copilot / OpenCode V2 / CodeBuddy Code / Qoder CLI / Antigravity CLI / Grok CLI / 其他） | `vibelab.yaml:71` |
| 主要 AI 模型 | 选「自定义」并输入 `Claude 系列` | 9 ≤ 20 ✓（自定义上限 20 字符）；也可在搜索框搜具体 Claude 模型条目，但本项目实际为 haiku/sonnet/opus 混合，伞称最如实 | `vibelab.yaml:72` |
| 队友 | 不填 | 选填；最多 3 人、每人 ≤20 字符、不可重名 | `vibelab.yaml:76` |
| 作品名称 | `PhotoSpace 空间相册` | 15 ≤ 50 ✓ | `vibelab.yaml:19` |
| 一句话简介 | `视线聚焦、捏合即开：照片的空间相册，SBS/JPS/MPO 原生分眼、360° 全景、端侧 2D 转 3D，双窗口同屏、全离线开源。` | **66 ≤ 80** ✓（交叉评审改写：前置眼手钩子；原 53 字技术直陈版仍在 `vibelab.yaml:20`；yaml slogan 同步属仓库侧改动，随 §五.7 提交日刷新 Commit 时一并处理） | 表单以本格 66 字版粘贴；PICO CLI 读 yaml 的旧 slogan 需下次仓库提交时同步（与 R1/R2 同为仓库侧改动） |
| 作品简介 | 粘贴 §2.3 全文（首行必须是参赛前缀） | **833 ≤ 1000** ✓；首行精确等于 `【PICO Space Program 参赛作品】` | 据 `vibelab.yaml:23-32` 重写 |
| 内容标签 | 选「影音娱乐」「实用工具」 | 各 4 字 ≤ 10；共 2 个 ≤ 5 ✓ | 页面默认字典；CONSOLE_MAP §1.3 |
| 作品图标 | 上传 `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/icon/photospace-icon-1024x1024.jpg` | 1024×1024 JPEG，96,183 B（≈94 KiB）≤ 4 MB ✓；备选同名 `.png`（267,678 B） | 仓库 `store/icon-1024.jpg` |
| 宣传海报（横版） | 上传 `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/poster/photospace-poster-2560x1440.jpg` | 2560×1440 JPEG，297,735 B（≈291 KiB）≤ 5 MB ✓ | 仓库 `store/poster-2560x1440.jpg` |
| 详情页截图 | 按 §三顺序上传 7 张（detail-1~5 正本 + detail-6 **FIXED 修正版** + detail-7 **交叉评审新增眼动/捏合·双窗口图**） | 均 2560×1440 JPEG，上传集最大 detail-7 408,377 B（≈399 KiB）≤ 5 MB；数量 7 在 1–7 区间（达上限）✓ | 仓库 `store/detail-1..6.jpg` + 暂存目录新增 detail-7（复用仓库管线助手合成，见 §3.1） |
| 详情页视频 | 不上传 | 选填；当前无 Space Pro 真机实录视频（`vibelab.yaml:47` `videos: []`） | `README.md`「已验证 vs 待头显验证」 |
| 联系邮箱 | **用户本人填写有效邮箱** | ≤ 50 字符、邮箱格式 | 用户私有信息，本包不代填 |
| 审核备注 | 粘贴 §2.4 全文 | **937 ≤ 1000** ✓（交叉评审改为带时间预算的 3 分钟路径） | 据 `vibelab.yaml:61-65` 改写并经交叉评审强化 |
| 提交须知 | 勾选同意《创作者平台用户协议》《创作者平台隐私政策》 | 必勾；须用户本人确认 | CONSOLE_MAP §1.3 |

### 2.2 版本说明（粘贴全文，911 字符 / 上限 1000）

```text
v0.1.0 参赛快照（2026-12-04 构建）：
- 原生 Android Spatial 应用：Kotlin 2.1.20 + PICO Spatial SDK 6.3.4（Spatial Compose），Gradle 8.13 / AGP 8.13.2，compileSdk/targetSdk 35、minSdk 32，仅 arm64-v8a，原生库 16KB 页对齐；release 不挂签名，由 Vibe Lab 云端统一签名。
- W1 相册库主窗（1280×820dp）：懒加载网格与 320px 缩略图 LRU 缓存、来源/格式/收藏侧栏与文件名搜索、星标收藏、原创暖木相框「相册墙」、3/5/10 秒轮播、空态双 CTA、可关闭首启引导、完整设置子窗。
- W2 照片查看窗（1180×860dp）：文件名标记 + MPO/MPF 结构识别 SBS/JPS/MPO，左右帧直接分眼；普通照片可选确定性 CPU 快速估深或端侧 MiDaS（LiteRT，权重缺失自动回退）做 2D→3D，强度 0–1、视差 0.5–1.5，眼序交换按照片记忆。
- 360° 全景：equirect 照片拖拽/手柄/键盘改 yaw/pitch，FOV 60–120°，5°/s 自动慢转；纯 Kotlin 球面数学 + GLES2 渲染器，GL 失败自动回退 Compose Canvas。
- 导入与数据：SAF 多选持久授权、系统分享 ACTION_VIEW/SEND、GazeDrop 目录收件、串行导入队列与坏文件报告；photos.json 等三 JSON 原子写 + .bak + 损坏隔离。
- 双语与无障碍：中英即时切换、三档字号、实底高对比、减少动效、触觉/音效开关；可点元素热区 ≥60dp；注视捏合、手柄扳机、物理键盘三通道对每个动作等价。
- 质量：229 项 JVM 测试全绿（含 1800 虚拟秒浸泡模拟与 12 张真实 Compose 截图），spatial-lint strict 0 error，Vibe Lab 校验 FAIL 0；图标、海报与 7 张详情图均由真实界面帧合成。
```

### 2.3 作品简介（粘贴全文，833 字符 / 上限 1000；首行前缀不可改）

```text
【PICO Space Program 参赛作品】
PhotoSpace 空间相册是为 PICO Space Pro 打造的离线空间照片相册（Kotlin + PICO Spatial SDK 6.3.4，包名 io.github.boulea7.photospace），把普通照片、SBS/JPS/MPO 原生立体照片和 360° 全景放进两个可同屏的白色液态玻璃窗口；全程离线，无账号、无网络、不需要电脑伴侣。
- 眼动+捏合怎么用：戴上头显，视线移到照片卡片或按钮上，控件高亮即聚焦；裸手捏合（拇指与食指）即可打开照片、点按控制条、拖拽滑块。所有操作也可用手柄射线+扳机，或物理键盘等价完成：Enter 打开、←/→ 翻页、Space 轮播、F 收藏、X 交换眼序、V 并排预览、P 全景、G 设置、Esc 返回。
- W1 相册库：网格浏览、来源/格式/收藏筛选与文件名搜索、星标收藏；「相册墙」用原创暖木相框把照片排成错落墙面，支持 3/5/10 秒轮播，注视相框高亮后捏合即打开 W2 查看。
- W2 立体查看：SBS/JPS/MPO 立体照片经结构识别后左右帧直接分眼、不做二次转换，可一键交换 LR/RL 眼序并按照片记忆；普通照片默认双眼相同，也可用内置确定性快速估深（纯 CPU、离线）或可选 MiDaS 端侧模型生成 2D→3D，强度与视差实时可调。
- 360° 全景：equirect 全景可拖拽转头、调 FOV 60–120°、自动慢转；内置 GLES2 球面渲染，失败自动回退 Canvas 视窗。
- 导入与隐私：支持系统文件选择器多选（SAF 持久授权）、从系统相册/文件管理器分享图片到本应用、GazeDrop 目录收件；主 Manifest 不声明 INTERNET，无账号、无分析、无广告，照片只留在本机；产品代码 Apache-2.0 开源，立体内核 MIT，样片与素材来源在 ASSET_CREDITS.md 逐条登记。
```

> 富文本编辑器提示：粘贴后可把 5 个 `- ` 行用工具栏「无序列表」转为列表；首行 `【PICO Space Program 参赛作品】` 单独成段、不要加标题样式以外的任何字符。该前缀是 Space Program 官网把 Vibe Lab 作品与参赛手机号/仓库关联的唯一标识（CONSOLE_MAP §2.3）。

### 2.4 审核备注（粘贴全文，937 字符 / 上限 1000；交叉评审版：带时间预算的 3 分钟路径）

```text
致审核员（3 分钟体验路径与环境说明）：
1. 快速体验：安装启动后即见 W1 相册库，随包内置 14 张样片（6 张 CC0 全景 + 8 张原创照片/立体样片；详情图网格是 JVM 截图测试夹具的 6 张，APK 实装为 14 张），无需导入或登录即可走完全部主流程；默认简体中文，顶栏 English 可即时切换；首启顶部有一条「小提示」条，点「知道了」即可关闭，它不遮挡卡片。
2. 3 分钟核心路径：① 0:00–0:30 在 W1 网格/相册墙浏览样片；② 0:30–1:30 视线聚焦一张卡片（控件高亮）后裸手捏合打开 W2——W1 与 W2 是两个独立窗口，W2 打开后 W1 仍在、可同屏；先看「原创 SBS 立体对」原生左右分眼并交换眼序；③ 1:30–2:15 选普通照片切「快速/MiDaS/深度图」并拖强度、视差滑块；④ 2:15–2:45 打开 360° 全景拖拽转头；⑤ 2:45–3:00 回 W1 进「相册墙」看木框墙与轮播，再开设置子窗试语言、字号、高对比。
3. 输入方式：PICO 标准控件支持注视 hover 高亮 + 裸手捏合；也支持手柄射线+扳机与物理键盘（键位见详情图 3 底部；眼手/双窗口见详情图 7 标注）。三通道对每个动作等价，任一通道均可走完全流程。
4. 环境与账号：完全离线，主 Manifest 不声明 INTERNET；无账号、无登录、无测试账号；不需要电脑伴侣或网络。导入自己的照片可选系统文件选择器多选、系统分享或 Downloads/GazeDrop 目录。
5. 构建与质量：提交锁定所填 GitHub Commit，平台云端执行 ./gradlew assembleRelease 并统一签名；仓库 229 项 JVM 测试全绿、spatial-lint 0 error、Vibe Lab checker FAIL 0；详情图为真实 Compose 界面 JVM 渲染合成（详情图 7 光环/射线为交互标注），非手绘 mock。
6. 已知边界：本版本交付两扇平面窗口与完整窗内相册墙；W2 控制条「挂墙」按钮对应后续 Full Space MR 平面锚定墙面，本快照点击仅推进内部阶段状态、不出现房间墙面，请勿据此判定核心功能缺失。眼动/手势真机质量与 MiDaS 时延待 Space Pro 真机闭环，故特性标签保守只勾「手柄」。
```

> 第 6 条为如实边界说明（与仓库 `vibelab.yaml` `review_notes` 的诚实口径一致）。若提交前按 §六 R1 修复/隐藏该按钮并产生新 commit，可删除第 6 条后再粘贴，同时更新 Commit ID 与版本说明中的基线。

---

## 三、素材清单（已逐项实测尺寸/体积并逐张目检）

暂存根目录：`/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/`
规格检查解释器：`/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0）；体积为字节数。

### 3.1 上传文件表

| 表单位置 | 上传文件（绝对路径） | 仓库源文件 | 实测尺寸 | 体积 | 平台要求 | 结论 |
| --- | --- | --- | --- | --- | --- | --- |
| 作品图标 | `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/icon/photospace-icon-1024x1024.jpg` | `store/icon-1024.jpg` | 1024×1024 JPEG | 96,183 B（93.9 KiB） | 1:1 1024×1024，jpg/png，≤4 MB | PASS（首选，与 yaml 注册一致） |
| 作品图标备选 | `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/icon/photospace-icon-1024x1024.png` | 由上图无损转码 | 1024×1024 PNG | 267,678 B（261.4 KiB） | 同上 | PASS（若控件只认 PNG 时用） |
| 横版宣传海报 | `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/poster/photospace-poster-2560x1440.jpg` | `store/poster-2560x1440.jpg` | 2560×1440（16:9）JPEG | 297,735 B（290.8 KiB） | 2560×1440，≤5 MB | PASS |
| 详情截图 1 | `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/details/photospace-detail-1-w1-library-2560x1440.jpg` | `store/detail-1.jpg` | 2560×1440 JPEG | 349,941 B（341.7 KiB） | 16:9 2560×1440，单张 ≤5 MB，1–7 张 | PASS |
| 详情截图 2 | `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/details/photospace-detail-2-native-sbs-2560x1440.jpg` | `store/detail-2.jpg` | 2560×1440 JPEG | 302,069 B（295.0 KiB） | 同上 | PASS |
| 详情截图 3 | `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/details/photospace-detail-3-ondevice-depth-2560x1440.jpg` | `store/detail-3.jpg` | 2560×1440 JPEG | 323,606 B（316.0 KiB） | 同上 | PASS |
| 详情截图 4 | `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/details/photospace-detail-4-wall-carousel-2560x1440.jpg` | `store/detail-4.jpg` | 2560×1440 JPEG | 344,931 B（336.8 KiB） | 同上 | PASS |
| 详情截图 5 | `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/details/photospace-detail-5-settings-a11y-2560x1440.jpg` | `store/detail-5.jpg` | 2560×1440 JPEG | 295,594 B（288.7 KiB） | 同上 | PASS |
| 详情截图 6（**建议用修正版**） | `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/details/photospace-detail-6-onboarding-import-FIXED-count-2560x1440.jpg` | 由 `tools/make_store_assets.py` 同管线把文案「14 张 CC0 全景」改为「6 张 CC0 全景」后重渲染（仅暂存副本，未改仓库） | 2560×1440 JPEG | 377,985 B（369.1 KiB） | 同上 | PASS（文案口径修正，见 §六 R2） |
| 详情截图 6（仓库正本，备选） | `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/details/photospace-detail-6-onboarding-import-2560x1440.jpg` | `store/detail-6.jpg` | 2560×1440 JPEG | 377,992 B（369.1 KiB） | 同上 | 规格 PASS；图内「14 张 CC0 全景」措辞与台账不符（R2），**不上传** |
| 详情截图 7（**交叉评审新增，建议第 7 张上传**） | `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/details/photospace-detail-7-eyehand-multiwindow-2560x1440.jpg` | 窗口底图为仓库 `store/screens/real-w1-grid-zh.png`（2560×1640）与 `real-w2-native-sbs-zh.png`（2360×1720）两张真实 Compose JVM 帧；由 `/tmp/photospace-review/build_detail7.py` 复用仓库 `tools/make_store_assets.py` 的版式/字体/卡片合成，蓝色聚焦光环、注视准星、青碧捏合弧点、手柄 glyph 与虚线射线均为交互标注（图底已注明）；仅暂存副本，未改仓库 | 2560×1440 JPEG | 408,377 B（398.8 KiB） | 16:9 2560×1440，单张 ≤5 MB，1–7 张 | PASS（眼动聚焦+捏合标注、手柄射线、W1/W2 双窗同屏；逐区域目检见 §3.2） |
| Space Program 方海报备用（Vibe Lab 无方形入口） | `/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/extra/photospace-square-poster-1024x1024.jpg` | `store/square-poster-1024.jpg` | 1024×1024 JPEG | 90,079 B（88.0 KiB） | 赛事规则 PDF 提到 1:1 方海报；Vibe Lab 现行表单只有横版海报位 | PASS，备用 |

### 3.2 逐张目检结论（已用 Read 逐张看图）

- **图标**：原创品牌 glyph——暖棕圆角相框内青碧/暖金两幅错位画框（山形+圆点），顶部青碧/金双圆点，浅蓝底 + 金色细环；无文字、无第三方 IP、无黑边、无大面积近黑底、无真实房间或人物。
- **海报**：暖白/浅蓝渐变底，左上金色胶囊「PICO SPACE PROGRAM · 参赛作品」，主标题「空间相册 / PhotoSpace」、副标题与 5 个能力胶囊完整；右侧为 W1 相册墙真实 Compose 渲染帧；页脚 `github.com/Boulea7/photospace-xr · v0.1.0 · 简体中文 / English` 与蓝色「真实 W1 相册墙界面 · 原创暖木相框」胶囊均在画布内、无半截文字。
- **detail-1（01 主窗口 W1·相册库）**：四张说明卡 + W1 网格真实帧 + 页脚，文字完整；无 IP 名。
- **detail-2（02 W2·原生立体）**：SBS 分眼画面、控制条、强度/视差滑块与四张说明卡完整；画面内深色山形是随包程序化样片内容（应用照片本身），不是素材底色或黑边。
- **detail-3（03 端侧 2D→3D）**：英文 UI、Quick 60%、键位表整行完整未裁切；MiDaS/LiteRT 为技术名称的描述性使用。
- **detail-4（04 窗内相册墙与轮播）**：木框墙英雄帧 + 四张说明卡完整。
- **detail-5（05 设置·中英双语·无障碍）**：设置子窗与四张说明卡完整，开关/滑块/30% 音量可见。
- **detail-6（06 首启引导·空态·导入）**：双界面帧 + 底部三卡完整；正本第三卡「14 张 CC0 全景 + 原创样片…」计数口径有误（实际随包 catalog 共 14 条 = 6 张 CC0 equirect + 7 张原创 plain + 1 张原创 SBS；CC0 全景为 6 张，见 `ASSET_CREDITS.md:8` 与 `app/src/main/assets/samples/catalog.json`）。FIXED 版已放大裁切对比确认仅数字 14→6、字体/换行/版式完全一致（第三卡现文案为「6 张 CC0 全景 + 原创样片随 APK；首屏即有三类内容，飞行模式全流程可用。」）。
- **detail-7（07 眼动+捏合·双窗口同屏，交叉评审新增；已用原图与 4 张裁切图逐区域目检）**：左侧四张说明卡文字完整无裁切——①视线聚焦即高亮，并如实写明「标准控件自带注视 hover；应用不申请眼动权限、不读取眼动数据」；②捏合/手柄/键盘三通道等价并列出 Enter、方向键、Space、X、V、P、G、Esc；③W1+W2 是两个独立 Spatial 窗口、打开 W2 后 W1 仍在；④3 分钟路径与 14 张样片。舞台区 W1 网格真实帧在后左、W2 原生 SBS 查看真实帧在前右层叠，两个窗口的标题栏/圆角/控制条均可辨，直接体现多窗口同屏；蓝色聚焦光环 + 注视准星 + 青碧捏合弧点落在 W1 首张卡片「明亮摄影棚大厅」，蓝色虚线射线从手柄 glyph 指向 W2 播放键，顶部「两个独立窗口可同屏 · 三种输入通道对每个动作等价」胶囊、「W1 相册库主窗 · 真实渲染」「W2 立体查看窗 · 原生 SBS」标签、底部免责注「蓝色光环 / 射线为交互标注示意，窗口内均为真实 Compose 渲染界面」与页脚均在画布内、无半截文字。Python 复测 2560×1440 JPEG、408,377 B。
- **截图计数口径（交叉评审核对，避免审核员对照实机产生疑问）**：detail-1 与 detail-7 里的 W1 网格帧显示「共 6 张」，是 Roborazzi/Robolectric 截图测试的确定性夹具（`app/src/test/kotlin/.../screenshot/PhotoScreenFixtures.kt` 的 `fixturePhotos` 6 条 + 程序化位图）；APK 运行时由 `app/src/main/kotlin/.../data/SampleCatalogLoader.kt` 从 `assets/samples/catalog.json` 加载并 upsert **14 张**随包样片（`PhotoApplication.kt:66`、`PhotoSpaceController.kt:208` 注释与实现一致），14 个素材文件均在 `app/src/main/assets/samples/`（6 张 CC0 equirect JPG + 7 张原创 layer PNG + 1 张原创 SBS JPG），中文名经 `PhotoStrings.kt` 逐字映射（如 `sample_orig_sbs` = 「原创 SBS 立体对」、`sample_pano_studio` = 「明亮摄影棚大厅」）。故 §2.4「随包内置 14 张」对云端构建出的真实 APK 准确；截图为同一 Compose 内容树的 JVM 光栅化（R8），不是另一套界面。
- 全部素材不含 Kiroshi、ctOS、三体/智子/面壁者、Night City/2077、Hogwarts 等第三方 IP 名称或画面；样片为 Poly Haven CC0 全景（台账齐全）与仓内脚本确定性生成的原创位图/矢量。
- 说明：`store/screens/real-*.png` 是 Roborazzi/Robolectric 在 JVM 上对**真实 Compose 内容树**的光栅化（生产控制器状态 + 确定性夹具位图），不是 Space Pro 真机截图；原始帧多为 2560×1640 或异形尺寸，不满足 2560×1440 16:9，故按任务优先级使用由它们合成的 `store/detail-*.jpg` 商店帧（`store/README.md` 有完整映射）。

### 3.3 上传操作

1. 图标控件选 `icon/photospace-icon-1024x1024.jpg`；海报控件选 `poster/photospace-poster-2560x1440.jpg`。
2. 详情截图是 `multiple` 文件控件，**共上传 7 张**，展示顺序即文件名顺序：`photospace-detail-1-w1-library-2560x1440.jpg` → `photospace-detail-2-native-sbs-2560x1440.jpg` → `photospace-detail-3-ondevice-depth-2560x1440.jpg` → `photospace-detail-4-wall-carousel-2560x1440.jpg` → `photospace-detail-5-settings-a11y-2560x1440.jpg` → `photospace-detail-6-onboarding-import-FIXED-count-2560x1440.jpg` → `photospace-detail-7-eyehand-multiwindow-2560x1440.jpg`。在文件选择器中按此顺序点选或框选这 7 个文件；**不要**选 `photospace-detail-6-onboarding-import-2560x1440.jpg`（计数修正前的仓库正本，仅留作备选）。若控件按选择顺序排列，严格按上述 1→7 顺序点选，使表单第 6 格为计数修正版引导图、第 7 格为眼手/双窗口标注图（与 §2.4 第 3 条「详情图 7」的引用一致）。
3. 所有文件远小于上限，无需压缩或补边；暂存副本均为仓库合规正本的字节拷贝或同管线重渲染/合成，未做拉伸/黑边处理。上传后在表单缩略图里核对 7 格顺序与徽章 01–07。

---

## 四、表单交互注意（来自 CONSOLE_MAP 实测）

- 输入合法 GitHub 地址后才出现「仓库可见性」；本仓为公开，选「公开」即可，**不要**选私有（私有会触发 Deploy Key 流程与服务端副作用）。
- Commit ID 框校验 40 位十六进制；直接粘贴 `7cccef720512d7416dbca46a5f8ba596fd2a61ee`。
- 内容标签下拉的默认字典里混入了 4 个未翻译 i18n key（形如 `vibelab_server_vibe_app_tag_productivity`）；只选中文项「影音娱乐」「实用工具」，不要选 key 重复项。
- 主要 AI 模型下拉是虚拟长列表（数百项），用搜索框；本稿建议直接用「自定义」输入 `Claude 系列`（≤20 字符）。
- AI IDE 是单选预设，直接选「Claude Code」，不要走「其他」手填。
- 作品简介是富文本编辑器（H1/H2/H3、加粗、列表、代码块、链接），支持 Markdown 子集；粘贴 §2.3 纯文本后按需把 `- ` 行转为列表。
- 联系邮箱虽无红色星号，页面提示「请务必填写有效邮箱，作品反馈与平台重要通知均通过该邮箱送达」；由用户本人填写。
- 页面两个协议链接的 href 互换是站点自身笔误，按复选框文案勾选即可。
- 本轮调研未点击「保存草稿 / 提交审核」；正式提交由用户本人（或用户明确授权的浏览器自动化）执行。提交后 Android Spatial 走云端打包校验 → 人工审核，结果走站内信；失败可在作品详情看拒绝日志后「重新提交」。

---

## 五、待用户本人补 / 确认的项

1. **Vibe Lab 联系邮箱**（§2.1 字段表）：用户本人有效邮箱，接收审核与平台通知。
2. **提交动作与两处协议勾选**：Vibe Lab《创作者平台用户协议》《创作者平台隐私政策》勾选与「提交审核」须用户本人确认；如授权 Agent 用 ego-browser 代填代提交，需在提交前明确授权并先做一次全字段核对。
3. **Space Program 2026 报名与官网作品确认**（独立站点、手机号匹配、无 SSO）：
   - 若尚未报名：需用户提供/填写组长真实姓名、团队人数（1–4）、团队/开发者名称、11 位手机号、微信、联系邮箱、意向赛道（Spatial 空间应用创作 - Android Kotlin Compose），并本人同意参赛条款。
   - 官网「提交作品」弹窗填：报名手机号、作品名 `PhotoSpace 空间相册`、GitHub 链接 `https://github.com/Boulea7/photospace-xr`、「是否均已提交 Vibe Lab」选「是」（须在 Vibe Lab 提交之后）。截止 **2026-12-19 09:00**。
4. **特性标签加勾决策**：本包按仓库 `vibelab.yaml` 保守只勾「手柄」。README 的三通道表已写明「注视+裸手捏合」是第一通道（PICO design 控件自带 hover/click 输入链），若提交前已在 Space Pro 真机验证注视高亮+捏合全流程，可加勾「视线追踪」「手势追踪」；应用不申请眼动/手部运行时权限、不读取眼动或关节数据。
5. **detail-6 版本选择**：建议上传 FIXED 修正版（文案与 `ASSET_CREDITS.md` 一致）；若要求上传文件与仓库 `store/` 完全一致，则用正本（含「14 张 CC0」措辞，风险见 R2）。
6. **挂墙按钮处置决策**（见 R1）：维持现状 + 审核备注第 6 条，或提交前做最小修复并更新 Commit。
7. **提交当天刷新 Commit ID**：当前 SHA `7cccef7…` 已是 GitHub main 头且在 PUBLISHED_REPOS 台账中；若 12-05 之后仓库有新提交（例如 R1/R2 的仓库内修复），以提交当天 `git rev-parse HEAD` 为准并确认 `git push` 完成。
8. **队友**：若有真人队友，提供 ≤20 字符姓名（最多 3 位）；AI 工具/模型不是「队友」字段所指的自然人。
9. **可选增强**：Space Pro 真机 30 分钟浸泡与 <3 分钟实录视频（`docs/SOAK_CHECKLIST.md`、`docs/ROADSHOW.md`）；真机调试预约窗口 12/4–12/18 的周五六日、北京/上海/广州（飞书多维表，见 CONTEST_SUBMISSION_FLOW §2.5）。视频若制作，mp4 ≤500 MB 且每个配 2560×1440 封面，可在表单「详情页视频」最多传 3 组。

---

## 六、风险项与处置（按严重度排序）

- **R1（审核体验风险，最重要）：W2「挂墙」按钮在本快照无真实 MR 墙面效果。**
  证据：`app/src/main/kotlin/io/github/boulea7/photospace/app/PhotoSpaceController.kt:376-378` `requestWall()` 仅把 `wall.placementPhase` 置为 `STAGE_OPENING`；`app/src/main/kotlin/.../PhotoSpaceState.kt:66-74` 定义了 `STAGE_OPENING/AUTH_REQUEST/...` 阶段，但 `app/src/main/kotlin/.../ui/` 下没有任何代码读取 `placementPhase`（grep 无命中），`AugmentCapsule.kt` 也不引用 wall；README「诚实边界」明确「W2『挂到墙上』当前只推进阶段状态」。按钮在详情图 2/3 的控制条中可见（键位 `W`）。审核员点击可能只听到音效/触觉而无墙面出现。
  处置选项：(A) 本包默认方案——审核备注 §2.4 第 6 条主动说明边界，核心功能（相册库/双窗口/立体/深度/全景/窗内墙/导入/设置）完整且有 229 测试与云构建背书；(B) 提交前最小代码修复（在仓库内由主会话/用户执行，本任务未改仓库）：让 `requestWall()` 走已有的 `notify(...)` 一次性提示（如「Full Space MR 挂墙将在后续版本提供，当前可使用 W1 相册墙」），或在该快照隐藏/禁用 W2 挂墙入口与 `W` 键路由；随后重跑 `python3 -I tools/vibelab_check.py .`、`./gradlew --offline testDebugUnitTest assembleRelease`，提交新 commit，用新 SHA 填表并删掉审核备注第 6 条。注意：任何仓库改动都会使本稿记录的 SHA 过期（见 §五.7）。

- **R2（素材文案准确性）：仓库 `store/detail-6.jpg` 第三卡写「14 张 CC0 全景」，与台账不符。**
  事实：`app/src/main/assets/samples/catalog.json` 共 14 条 = 6 张 `equirect` CC0 全景（Poly Haven，`ASSET_CREDITS.md:8` 明确「六张 CC0 全景」）+ 7 张原创 `orig_layer_*.png`（plain）+ 1 张原创 `orig_sbs_pair.jpg`（sbs）。生成器原文在 `tools/make_store_assets.py:703`。
  处置：本包已在暂存目录生成 FIXED 版（同管线仅把 `14` 改为 `6`，放大对比确认版式一致），**建议上传 FIXED**。仓库正本的永久修复是把该行改为「6 张 CC0 全景 + 原创样片随 APK；…」后运行 `/tmp/lamp-assets-venv/bin/python -I tools/make_store_assets.py --only details`（或系统 Pillow）重新生成并提交；该修复属仓库改动，按任务约束本代理未执行。

- **R3（Commit 时效与云构建一致性）**：Vibe Lab 云端按所填 40 位 SHA 拉源码构建；当前 SHA 已推送且与 GitHub main 一致、工作树 clean，可立即使用。但提交日若继续迭代，必须更新 SHA；且应保证该 commit 能通过云端要求（Gradle 8.13/AGP 8.13.2、JDK 17、依赖仅公开 Maven、不调 Node、无 `local.properties`/密钥、单 Application module、release 无签名配置——均已满足，`tools/vibelab_check.py` PASS 26 · WARN 1（WARN 为 gitignored 的本机 `local.properties`）· FAIL 0；本地 release APK 32.83 MiB，zipalign -P 16 与 3 个 .so 的 16KB ELF 对齐校验通过）。

- **R4（真机验证缺口）**：立体分眼融合主观质量、MiDaS LiteRT 真机时延/发热与 GPU→CPU 回退、GLES2 全景渲染生命周期、SAF/中文 IME、30 分钟真机 soak 尚未在 Space Pro 上闭环（README「已验证 vs 待头显验证」、`docs/SOAK_CHECKLIST.md`）。Vibe Lab 人工审核在真机进行，若核心体验有设备问题可能被拒；建议尽快约 12/4–12/18 真机调试或自有 Space Pro 按协议验收。特性标签是否加勾眼动/手势也以此为前提。

- **R5（联系邮箱缺失）**：Vibe Lab 联系邮箱是用户本人信息，本包留空；提交前必须填写有效邮箱，否则可能错过审核沟通。

- **R6（Space Program 关联依赖报名手机号）**：官网作品提交靠手机号匹配报名记录，且要求「是否均已提交 Vibe Lab」；若用户尚未报名 Space Program，需先完成报名（真实姓名/手机号/微信/邮箱等本人信息）。两个站点账号体系独立，Vibe Lab 登录态不能用于官网。

- **R7（表单选项与文档不一致）**：内容标签数量页面文案为最多 5 个（旧指南写 10）、AI 模型/队友自定义上限页面为 20 字符（旧文档写 10）、图标文档曾写选填且仅 jpg（页面为必填且支持 png）——一律以 2026-12-05 实测表单（CONSOLE_MAP）为准；本稿字数均按页面限制预留余量。

- **R8（截图性质说明）**：详情图是 JVM 真实 Compose 渲染合成帧而非头显实拍；这是仓库既定、测试锁定的物料管线（每张 PNG 有尺寸断言、12 个 Roborazzi 截图测试），不构成虚假宣传——图中界面就是 APK 内同一 Compose 树；审核员云端构建出的 APK 为真实可运行版本。若后续产出真机截图，可替换详情图（仍需 2560×1440、≤5MB）。

- **R9（包名不可逆）**：`io.github.boulea7.photospace` 已是区别于模板默认值、且与 GitHub 账号 `Boulea7` 对应的正式包名；首次提交后不能改，确认用户认可后再提交。

- **R10（无视频）**：详情视频选填，当前不传不影响提交；若审核希望看到动态体验，优先补真机实录（配封面），或用仓库 `docs/ROADSHOW.md` 的 3 分钟路演脚本录制。

---

## 七、Space Program 官网「提交作品」关联步骤（Vibe Lab 提交之后）

1. 打开 `https://spaceprogram-cn.picoxr.com/` →「提交作品」（`GET /api/submit` 当前 `open:true`，截止 2026-12-19T01:00:00Z = 北京 09:00）。
2. 填报名时的 11 位手机号（失焦自动 `POST /api/submit/check` 匹配报名；无记录会引导先报名）。
3. 作品名称填 `PhotoSpace 空间相册`（与 Vibe Lab 完全一致）；对应 GitHub 链接填 `https://github.com/Boulea7/photospace-xr`；「是否均已提交 Vibe Lab」选「是」。
4. 确认提交（`POST /api/submit`）。重复名称或重复 GitHub 链接会覆盖前次提交，截止前可反复更新，最后一次有效提交进入评审；每组只需组长一人提交。
5. 关联成立的两个技术条件本包已满足：Vibe Lab 作品简介首行 `【PICO Space Program 参赛作品】`（§2.3）；同一 GitHub 仓库链接与作品名。

---

## 八、核对证据索引

| 证据 | 命令 / 文件 | 结果（2026-12-05） |
| --- | --- | --- |
| 当前提交 SHA | `cd /Users/ln/Developer/Personal/photospace-xr && git rev-parse HEAD` | `7cccef720512d7416dbca46a5f8ba596fd2a61ee` |
| 远端一致 | `git ls-remote origin refs/heads/main` | 同一 SHA；`git status -sb` = `## main...origin/main`（无 ahead/behind），工作树 clean |
| 仓库地址/可见性 | `git remote get-url origin`；`gh repo view Boulea7/photospace-xr --json visibility` | `https://github.com/Boulea7/photospace-xr.git`；`visibility: PUBLIC`，pushedAt 2026-12-04T08:49:24Z |
| 包名/版本/SDK | `app/build.gradle.kts:11-24` | applicationId/namespace `io.github.boulea7.photospace`；versionCode 1 / versionName 0.1.0；compileSdk/targetSdk 35、minSdk 32；arm64-v8a；release 默认无 signingConfig |
| 申报清单 | `vibelab.yaml`（app/version/build/spatial 全段） | name/slogan/description/tags/icon/poster/detail-1..6/version.notes/review_notes/repo_url/tech_stack/ai_tool/ai_model/features 均与本稿一致或已按表单限制改写 |
| 字数 | `/usr/bin/python3 -I /tmp/photospace-submit/count_fields.py` | 名称 15/50；一句话 53/80；版本名 5/50；版本说明 911/1000；简介 833/1000（前缀精确匹配）；审核备注 717/1000；AI 模型 9/20；标签各 4/10；Commit 40 |
| 素材规格 | `/tmp/lamp-assets-venv/bin/python -I` + Pillow 13.0.0 遍历 `store/*.jpg`、`store/screens/*.png` 与暂存目录 | 图标 1024²；海报/详情均 2560×1440；最大文件 377,992 B ≪ 5 MB；图标 96,183 B ≪ 4 MB |
| 仓库校验器 | `cd photospace-xr && /usr/bin/python3 -I tools/vibelab_check.py .` | `汇总: PASS 26 · WARN 1 · FAIL 0`，结论 PASS；含物料规格、前缀、占位符、AI 字段、APK 体积 32.83 MiB、zipalign -P 16、16KB ELF 对齐 |
| 样片台账 | `app/src/main/assets/samples/catalog.json`；`ASSET_CREDITS.md:8,21-26` | catalog 14 条（6 equirect CC0 + 7 plain 原创 + 1 sbs 原创）；CC0 全景六张，来源/作者/SHA-256 逐条登记 |
| 表单实测地图 | `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md` | 字段、限制、选项、云打包/签名/包名规则、Space Program 流程与截止时间 |
| 既有申报稿格式参照 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/focusspace-xr.md` 等 9 份 | 事实口径与诚实边界写法；本稿按任务要求采用「字段表 + 素材清单 + 待补项 + 风险项」结构并放入 `submission/vibelab/` 子目录 |
| 发布台账 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md:18,44` | `Boulea7/photospace-xr` 首次发布 main 头即 `7cccef720512d7416dbca46a5f8ba596fd2a61ee`（2026-12-04 17:00） |

---

## 九、交付物路径

- 本提交包：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/vibelab/photospace-xr.md`
- 上传素材目录：`/Users/ln/Developer/Personal/_assets/vibelab/photospace-xr/`
  - `icon/photospace-icon-1024x1024.jpg`（首选）、`icon/photospace-icon-1024x1024.png`（备选）
  - `poster/photospace-poster-2560x1440.jpg`
  - `details/photospace-detail-1-w1-library-2560x1440.jpg` … `photospace-detail-5-settings-a11y-2560x1440.jpg`
  - `details/photospace-detail-6-onboarding-import-FIXED-count-2560x1440.jpg`（建议第 6 张）
  - `details/photospace-detail-6-onboarding-import-2560x1440.jpg`（仓库正本拷贝，备选）
  - `extra/photospace-square-poster-1024x1024.jpg`（Space Program 方海报备用）
- 辅助脚本与对比图（非交付物，可复算）：`/tmp/photospace-submit/stage_assets.py`、`/tmp/photospace-submit/count_fields.py`、`/tmp/photospace-submit/detail6-count-compare.png`、`/tmp/photospace-contact-sheet.jpg`
