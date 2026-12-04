# SpatialFiles（空间文件柜）— Vibe Lab 新建作品提交包（网页表单逐字段稿）

> 生成日期：2026-12-05。用途：在 <https://developer-cn.picoxr.com/vibelab/myapp/create> 「发布新作品」表单逐字段粘贴/上传，并与 PICO Space Program 2026 官网作品确认联动。
> 表单事实（字段、限制、选项、校验文案）来自当日匿名只读实测地图 `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05，未点击任何提交/保存/上传）。
> 产品事实全部来自应用仓库 `/Users/ln/Developer/Personal/spatialfiles-xr`（GitHub <https://github.com/Boulea7/spatialfiles-xr>，公开）。
> 同目录上层的 `../spatialfiles-xr.md`（2026-12-04）是覆盖 Space Program 报名 + 金陀螺奖的完整申报稿；本文件只做 Vibe Lab 表单的可执行提交包，两者口径一致。
> 本包不含任何个人信息；**联系邮箱、协议勾选、最终提交动作必须由用户本人完成**。
> 2026-12-05 交叉评审（PICO 审核员 + 比赛评委视角）修订：Python 复测全部字段字数与 9 个素材尺寸/体积，与本表一致；重制 detail-1 为真实 W1+W2 双窗同屏 + 眼手交互标注主图（修正旧图标题称双窗、画面仅 W2 的不一致），新增 detail-7 五态传输队列图（详情图 6 → 7，达表单上限）；§2.4 审核备注改写为带时间预算的 3 分钟最短体验路线（709 → 838 字符）。

---

## 0. 提交锁定信息（先核对再填表）

| 项 | 值 | 核对证据（2026-12-05 本机实测） |
| --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/spatialfiles-xr` | `git remote get-url origin` = `https://github.com/Boulea7/spatialfiles-xr.git`；`gh repo view` 返回 `visibility: PUBLIC`、`defaultBranchRef.name: main`；网页 HTTP 200 |
| 仓库可见性 | **公开**（表单选「公开」，无需 Deploy Key） | `vibelab.yaml` `build.repo_visibility: public`；`gh` 可见性 PUBLIC |
| Commit ID（当前值） | `62c56b4339dc4449502134aaaad71ae7d21a4507` | `git rev-parse HEAD`（40 位十六进制）；`git ls-remote origin refs/heads/main` 同为该 SHA；工作区干净；HEAD 提交时间 2026-12-04 16:03:04 +0800，`gh` pushedAt 2026-12-04T08:03:16Z |
| **提交当天必须更新** | 提交前在仓库根执行 `git rev-parse HEAD`（若期间有新提交先 `git push`），用最新 40 位 SHA 替换上表与表单值；平台云端构建与审核锁定该 commit | CONSOLE_MAP §1.4：审核和构建都锁定该 commit；更新版本需新 commit |
| 包名 applicationId | `io.github.boulea7.spatialfiles` | `app/build.gradle.kts` `namespace`/`applicationId`；非模板默认值；**首次提交后不可改** |
| 版本名称（展示用） | `1.0.0` | `app/build.gradle.kts` `versionName = "1.0.0"`；`vibelab.yaml` `version.name`；versionCode=1 但**由平台覆写**，无需填写 |
| 技术栈 | Android Spatial（单选预设项） | `vibelab.yaml` `build.tech_stack: android_spatial`；Kotlin 2.1.20 + AGP 8.13.2 + Gradle 8.13 + PICO Spatial SDK BOM 6.3.4；compileSdk/targetSdk 35、minSdk 32、arm64-v8a |
| 内容类型 | 应用（单选） | `vibelab.yaml` `app.category: application` |
| 本地自检 | `python3 -I tools/vibelab_check.py .` → **PASS 23 · WARN 1 · FAIL 0** | 2026-12-05 用 `/tmp/lamp-assets-venv/bin/python` 运行；唯一 WARN 是本地 debug APK（12-04 15:56）早于 HEAD 源码（16:03），与云端按锁定 commit 全新构建无关 |

---

## 1. 逐字段填写表（按表单锚点顺序）

字数均用 `/tmp/lamp-assets-venv/bin/python -I` 按 Unicode code point 实测（脚本 `/tmp/vibelab-sf/count_fields.py`），全部留有余量。

### 1.1 目标发布地区

| 字段 | 填写 | 规格 | 来源 |
| --- | --- | --- | --- |
| 目标发布地区 | 中国大陆地区（页面固定，不可选） | — | CONSOLE_MAP §1.3 |

### 1.2 作品基本信息

| 字段 | 填写内容 | 字数/规格校验 | 来源文件 |
| --- | --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/spatialfiles-xr` | URL 合法；发布后不可改 | `vibelab.yaml` `build.repo_url`；`git remote` |
| 仓库可见性 | 公开 | 公开仓无需 Deploy Key | `gh repo view`；`vibelab.yaml` |
| GitHub Commit ID | `62c56b4339dc4449502134aaaad71ae7d21a4507`（**提交日更新**） | 40 位十六进制 ✓ | `git rev-parse HEAD` |
| 技术栈 | **Android Spatial**（单选） | 页面预设项 | `vibelab.yaml` `build.tech_stack`；`app/build.gradle.kts` |
| 内容类型 | **应用**（单选） | 页面预设项 | `vibelab.yaml` `app.category` |
| 特性标签 | **勾选「手柄」**（至少 1 项，满足必填） | 9 选多；本仓 `features: [controller_support]` | `vibelab.yaml` 第 73–75 行及注释；口径见 §4 风险 R3 |
| 版本名称 | `1.0.0` | 5/50 字符 ✓ | `app/build.gradle.kts` `versionName` |
| 版本说明 | 见 §2.2 可粘贴稿（453 字符） | 453/1000 ✓ | 改写自 `vibelab.yaml` `version.notes` |
| AI IDE | **Claude Code**（单选预设项，不要选「其他」） | 页面预设精确匹配 | `vibelab.yaml` `build.ai_tool: "Claude Code"` |
| 主要 AI 模型 | 自定义输入 **`Claude Haiku/Opus`**（17/20 字符 ✓）；若该字段只能从搜索列表选，则搜 `Claude` 选提交时列表中实际使用的 Claude 模型条目 | 可搜索下拉 + 自定义 ≤20 字符（页面实测） | `vibelab.yaml` `build.ai_model` 注释：大扇出调研/测试/物料以 Haiku 为主力，关键架构、评审与收尾由 Opus 完成 |
| 队友 | **留空**（选填）。若 Space Program 报名有队友且用户希望展示，可由本人填最多 3 个真实姓名、不重名（页面实测每个 ≤20 字符；旧文档写 ≤10，以页面为准） | 选填 | `vibelab.yaml` `teammates: []`（公开清单不写真实姓名） |

### 1.3 素材物料

| 字段 | 填写/上传 | 规格校验 | 来源 |
| --- | --- | --- | --- |
| 作品名称 | `空间文件柜` | 5/50 字符 ✓；须与 Space Program 提交作品名完全一致 | `vibelab.yaml` `app.name`；README 首段 |
| 一句话简介 | 见 §2.1（49 字符） | 49/80 ✓ | `vibelab.yaml` `app.slogan` |
| 作品简介 | 见 §2.3（619 字符，首行已是强制前缀） | 619/1000 ✓；首行 `【PICO Space Program 参赛作品】` ✓ | 改写自 `vibelab.yaml` `app.description` |
| 内容标签 | 依次添加 5 个：**实用工具、办公效率**（从下拉字典点选，避开 4 个未翻译 i18n key 项）；**文件管理、本地文件、空间办公**（自定义输入） | 5 个 × 4 字符，均 ≤10 ✓；页面上限 5 个 | 字典映射见 `docs/VIBELAB_RULES.md` §4.4；标签策略见 §3 |
| 作品图标 | 上传 `/Users/ln/Developer/Personal/_assets/vibelab/spatialfiles-xr/spatialfiles-icon-1024x1024.jpg` | 1024×1024 JPEG，62,229 B（0.059 MiB）≤4 MB ✓ | 仓库 `store/icon-1024.jpg`（字节一致副本） |
| 宣传海报（横版） | 上传 `/Users/ln/Developer/Personal/_assets/vibelab/spatialfiles-xr/spatialfiles-poster-2560x1440.jpg` | 2560×1440 JPEG，320,025 B（0.305 MiB）≤5 MB ✓ | 仓库 `store/poster-2560x1440.jpg`（字节一致副本） |
| 详情页截图 | 按 §3 顺序上传 **7 张**（`spatialfiles-detail-1` … `spatialfiles-detail-7`，均 2560×1440 JPEG，166–444 KiB） | 1–7 张、每张 ≤5 MB ✓ | detail-2/3/4 为仓库管线字节副本；detail-5/6 为本包合成；**detail-1 经交叉评审重制为真实 W1+W2 双窗同屏 + 眼手交互标注主图（覆盖原管线单窗标题图）；detail-7 为新增五态传输队列图** |
| 详情页视频 | **不上传**（选填；仓库无 mp4，`vibelab.yaml` `videos: []`） | — | 建议见 §4 风险 R6 |

### 1.4 其他信息与提交须知

| 字段 | 填写 | 规格 | 来源 |
| --- | --- | --- | --- |
| 联系邮箱 | **留空，由用户本人填写**（≤50 字符有效邮箱；平台提示作品反馈与重要通知均经此邮箱，虽无红星但务必填） | 用户本人信息 | CONSOLE_MAP §1.3/§3；`vibelab.yaml` 刻意不放邮箱（反馈走 GitHub Issues） |
| 审核备注 | 见 §2.4 可粘贴稿（838 字符，含 3 分钟时间预算路线） | 838/1000 ✓ | 本包据 README/SPEC/操作口径撰写；交叉评审改为按分钟计时的最短体验路径 |
| 协议复选框 | 提交前由**用户本人**勾选同意《创作者平台用户协议》《创作者平台隐私政策》 | 必勾 | CONSOLE_MAP §1.5；注意页面两个链接文字互换是站点笔误，不影响勾选 |

---

## 2. 可直接粘贴的文案（已通过字数脚本）

### 2.1 一句话简介（49/80 字符，原样粘贴）

```text
PICO 空间里的本地文件柜：SAF / U 盘 / GazeDrop 授权访问，双窗预览与传输。
```

### 2.2 版本说明（453/1000 字符，粘贴到「版本说明」文本框）

```text
空间文件柜首个公开版本 1.0.0：
- 接通真实 SAF 本地与 U 盘来源：文件夹树授权、持久读写、sources.json 重启恢复、授权失效重授
- GazeDrop 收件箱约定目录与系统分享 / 打开方式直达 W2 预览；FileProvider 仅暴露两个专用目录
- W2 预览窗：图片手势与键盘变换（仅图像层缩放旋转平移）、PDF / ZIP 目录树 / 文本类型预览、ZIP 条目预览与提取
- 复制 / 移动接入真实 SAF 适配器与五态传输队列，支持进度、取消、跳过 / 覆盖与失败分类
- 全量中英双语：来源名、文件类型、对话框与无障碍文案均有反射完整性测试
- 设置：降低透明度、三档字号、减弱动效、触觉 / 音效开关持久化，附双语隐私说明
- 商店素材由真实 Compose 界面经 JVM 渲染合成；222 个 JVM / Robolectric 测试与 106 个物料工具测试通过
- 本版本不申请网络权限；SMB / NAS 真实连接顺延 v1.1，保留离线表单与诊断界面
```

### 2.3 作品简介（619/1000 字符；首行前缀为 Space Program 关联硬要求，勿删）

> 粘贴到富文本编辑器后，6 条 `- ` 要点若未自动转成列表，可用编辑器列表按钮逐条转换；文字内容不要增删。

```text
【PICO Space Program 参赛作品】
空间文件柜（SpatialFiles）是面向 PICO Space Pro 的原生空间文件管理应用，用 Kotlin 与 PICO Spatial SDK 6.3.4 Spatial Compose 构建，白色液态玻璃界面，默认简体中文、可一键切换 English。
- 真实本地文件链：经系统存储访问框架（SAF）授权「下载」或任意文件夹，持久化读写权限、重启自动恢复；U 盘 / 外接存储经系统卷授权访问，授权失效可重新授权
- GazeDrop 收件箱：约定目录 Download/GazeDrop，支持系统分享 / 打开方式把图片、PDF、ZIP、文本直达预览
- 双窗协作：W1 文件柜主窗负责来源导航、搜索排序与增删改查；W2 独立预览窗支持图片捏合缩放 / 拖拽 / 复位、PDF 翻页、ZIP 目录树展开与提取、文本预览
- 五态传输队列（排队 / 进行 / 完成 / 失败 / 取消）与复制、移动、进度、取消；文件经 FileProvider 安全交给外部应用打开
- 交互与无障碍：注视高亮 + 裸手捏合为主，手柄射线扳机与物理键盘全流程等价；三档字号、降低透明度实底模式、减弱动效、60dp 热区、中英双语
- 隐私优先：v1.0 不声明网络权限，无账号、无云同步、无统计、无广告，Apache-2.0 开源，完整中英隐私政策见仓库 docs/PRIVACY.md
```

### 2.4 审核备注（838/1000 字符，写给审核员；粘贴到「审核备注」）

```text
审核员您好，空间文件柜是纯本地、无账号的 PICO Space Pro 原生应用，无需电脑伴侣、无需网络（v1.0 未声明 INTERNET 权限，飞行模式可完整使用），也没有测试账号。
3 分钟最短体验路线：0:00-0:40 启动后在首启卡注视蓝色「选择文件夹」按钮（出现注视高亮）后裸手捏合，或用手柄射线对准扣扳机；在系统文件夹选择器选「下载」或任意文件夹 / U 盘并点允许。0:40-1:40 在 W1 主窗浏览真实文件：搜索、排序、网格 / 列表切换、新建文件夹、长按或点「…」重命名 / 删除 / 复制 / 移动 / 查看信息。1:40-2:40 点一张图片、PDF 或 ZIP 打开 W2 独立预览窗，与 W1 同屏：图片双手捏合缩放、单手拖拽、双击复位，或用工具栏与键盘 + / - / 0 / 方向键；PDF 翻页缩放；ZIP 展开目录树、预览条目或全部解压。2:40-3:00 在 W2 传输列表查看排队、进行、完成、失败、取消五态进度（失败可重试、进行中可取消）；授权「下载」后来源栏自动出现 GazeDrop 收件箱（Download/GazeDrop），可用系统分享 / 打开方式把图片、PDF、ZIP、文本投递到应用直达预览。
交互默认注视 + 裸手捏合；手柄射线 + 扳机与物理键盘可完成全部操作。设置内可切换中英、三档字号、降低透明度、减弱动效、开关触觉与音效。
说明：详情图由仓库同一套生产 Compose 代码在 JVM 渲染（角标已注明；双窗主图中的注视环、射线、捏合点为交互示意标注），非概念图；图中文件名与进度为确定性演示数据，真机授权的文件夹若为空，可用头显浏览器下载几张图片 / PDF 后再试。v1.0 不含 SMB/NAS（来源栏仅有不可点的 v1.1 计划提示），无网络功能属预期。仓库 Apache-2.0 开源，云端构建锁定所填 Commit ID，包名 io.github.boulea7.spatialfiles。
```

---

## 3. 素材清单（已全部用 Pillow 实测尺寸/体积并逐张 Read 看图确认）

上传目录（本包生成，可直接在表单文件选择器中按名选取）：
`/Users/ln/Developer/Personal/_assets/vibelab/spatialfiles-xr/`

检查工具：`/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0），检查日期 2026-12-05；每张图均已用 Read 目视核查：无第三方 IP 名称/文字、无近黑大面积底色（深色仅为标题文字）、焦点内容无半截文字、无真实房间或他人隐私画面（全部为确定性夹具的 Compose 渲染/合成）。2026-12-05 交叉评审后重制 detail-1、新增 detail-7，并对上传目录全部 9 个文件重新运行 Pillow 复测、逐张 Read 核查（生成脚本见 §7）。

| 上传顺序 | 表单字段 | 上传文件（绝对路径） | 尺寸 | 体积 | 规格上限 | 仓库源文件 / 说明 |
| --- | --- | --- | --- | --- | --- | --- |
| 图标 | 作品图标（单文件） | `/Users/ln/Developer/Personal/_assets/vibelab/spatialfiles-xr/spatialfiles-icon-1024x1024.jpg` | 1024×1024 JPEG | 62,229 B（60.8 KiB） | 1024×1024，≤4 MB | `spatialfiles-xr/store/icon-1024.jpg` 字节副本；品牌蓝圆角底 + 白色三抽屉柜原创标，浅蓝白径向底，无文字 |
| 海报 | 宣传海报（横版，必填） | `/Users/ln/Developer/Personal/_assets/vibelab/spatialfiles-xr/spatialfiles-poster-2560x1440.jpg` | 2560×1440 JPEG（16:9） | 320,025 B（312.5 KiB） | 2560×1440，≤5 MB | `store/poster-2560x1440.jpg` 字节副本；主标题「空间文件柜 SpatialFiles」+ 价值文案 + 6 特性胶囊 + 真实主界面帧 + 仓库 URL |
| 详情 1 | 详情截图（multiple，**首图**） | `.../spatialfiles-detail-1-dualwindow-transfers-2560x1440.jpg` | 2560×1440 JPEG | 453,702 B（443.1 KiB / 0.433 MiB） | 1–7 张，每张 ≤5 MB | **交叉评审重制（本包合成，已非仓库字节副本）**：左 W1 主窗 `store/screens/real-cabinet-zh.png`（含「海报初稿.png」磁贴）与右 W2 预览窗 `real-preview-image-zh.png`（预览同一文件）两张真实帧同屏；叠加注视环+悬停框（W1「新建文件夹」CTA）、手柄射线+手柄图标（指向 W2 缩放按钮）、裸手捏合点（W2 图片区）三类**示意标注**，右上角胶囊与页脚均注明「交互光标 / 射线为示意标注」；标题如实改为「W1 文件柜主窗 + W2 独立预览窗，双窗同屏」，修正原 `store/detail-1.jpg` 标题称双窗而画面仅 W2 的不一致；脚本 `/tmp/vibelab-sf/stage_review_fixes.py` |
| 详情 2 | 详情截图 | `.../spatialfiles-detail-2-pdf-preview-2560x1440.jpg` | 2560×1440 JPEG | 194,044 B（189.5 KiB） | 同上 | `store/detail-2.jpg`；PDF 逐页预览 + 翻页缩放（源 `real-preview-pdf-zh.png`） |
| 详情 3 | 详情截图 | `.../spatialfiles-detail-3-zip-tree-2560x1440.jpg` | 2560×1440 JPEG | 170,528 B（166.5 KiB） | 同上 | `store/detail-3.jpg`；ZIP 三级目录树 + 预览/全部解压（源 `real-preview-zip-tree-zh.png`） |
| 详情 4 | 详情截图 | `.../spatialfiles-detail-4-gazedrop-inbox-2560x1440.jpg` | 2560×1440 JPEG | 228,399 B（223.0 KiB） | 同上 | `store/detail-4.jpg`；GazeDrop 收件箱 4+1 文件网格（源 `real-gazedrop-inbox-zh.png`） |
| 详情 5 | 详情截图（建议加传） | `.../spatialfiles-detail-5-first-run-auth-2560x1440.jpg` | 2560×1440 JPEG | 315,272 B（307.9 KiB） | 同上 | **本包新合成**：源 `store/screens/real-first-run-prod-zh.png`（2240×1520 完整首启授权引导），等比 contain 后用品牌浅蓝渐变补边 + 圆角卡片/柔影 + 同风格标题与「真实界面 · JVM 渲染」角标；脚本 `/tmp/vibelab-sf/stage_assets.py` |
| 详情 6 | 详情截图（建议加传） | `.../spatialfiles-detail-6-file-info-2560x1440.jpg` | 2560×1440 JPEG | 307,092 B（299.9 KiB） | 同上 | **本包新合成**：源 `store/screens/real-info-dialog-zh.png`（2240×1360，文件信息对话框完整入镜），同管线；背景遮罩为浅灰非黑底 |
| 详情 7 | 详情截图（建议加传，第 7 张） | `.../spatialfiles-detail-7-transfers-five-states-2560x1440.jpg` | 2560×1440 JPEG | 322,686 B（315.1 KiB / 0.308 MiB） | 同上 | **交叉评审新增（本包合成）**：源 `store/screens/real-transfers-zh.png`（1840×1560 完整五任务队列，裁去下方空白后放大），可见排队（演示影片.mp4）、进行（共享文档.pdf 61%、架构图.png 31%）、完成（工具包.zip）、失败（开题报告.pdf + 重试按钮）四行真实状态；底部五色图例补「取消（进行中可取消）」；同 `stage_review_fixes.py` 生成 |

`...` 均代表 `/Users/ln/Developer/Personal/_assets/vibelab/spatialfiles-xr/`。

备选/未采用素材：

- `store/square-poster-1024.jpg`（1024×1024，90,015 B）：Space Program 规则 PDF 提及的 1:1 方海报，但 Vibe Lab 现行表单只有横版海报入口，**本表单不上传**；留作赛事/金陀螺材料（已有副本在 `pico-space-pro-kit-claude/docs/submission/jty-2026/assets/spatialfiles-1-poster.jpg` 等）。
- `store/screens/real-settings-display-zh.png`：底部「确认音效」行被窗口边缘裁切（半截文字），**未采用**；`real-cabinet-list-zh.png` 末行渐隐裁切，未采用；`real-smb-*.png` 5 张为 v1.1 预留功能，按 `store/README.md` 明确不用于 v1.0 商店物料。
- 视频：仓库内无 mp4/mov；如提交前补录真机视频（mp4 ≤500 MB、1080p/1440p），需另配 2560×1440 封面 JPG ≤5 MB。
- 仓库管线原 `store/detail-1.jpg`（232,181 B，标题「文件柜主窗 + 独立预览窗」但画面仅 W2 单窗）仍保留在应用仓库作为管线原产物与回归基线；本包上传目录中的同名文件已被交叉评审双窗主图覆盖（字节不同）。复现顺序：先跑 `stage_assets.py`（会把旧 detail-1 字节拷回），再跑 `stage_review_fixes.py`（覆盖为双窗主图并生成 detail-7）。

---

## 4. 风险项与提交前确认（按优先级）

1. **Commit ID 时效（阻断性）**：本稿 SHA `62c56b43…a4507` 已于 2026-12-05 核对与 `origin/main` 一致且已推送；但提交日若仓库有新提交，必须重新 `git rev-parse HEAD` 并先 `git push`，表单填新 SHA。平台按该 commit 云端构建统一签名，SHA 不存在或与 main 不符会导致打包失败。
2. **联系邮箱待用户填写**：表单该字段无红星但提示「请务必填写有效邮箱，作品反馈与平台重要通知均通过该邮箱送达」；本包按任务要求留空。请用户填本人常用邮箱（≤50 字符）。
3. **特性标签口径（真实性）**：仓库 `vibelab.yaml` 与团队全部同批作品的保守口径是只正式声明「手柄」（`controller_support`）。应用的注视高亮 + 裸手捏合走 PICO Spatial SDK 系统眼手输入链（`spatialHoverEffect()` + 标准 `clickable`），应用自身不申请眼动/手部/空间数据权限、不直接读取眼动或关节数据；双手缩放等裸手手势的跟手表现尚待 Space Pro 真机矩阵验证。**建议本次只勾「手柄」**（已满足至少 1 项，且手柄射线+扳机+键盘可完成全部主流程）；若用户已完成真机眼动/捏合验收并希望获得筛选曝光，可再加勾「视线追踪」「手势追踪」，未验证则不勾。（本次交叉评审新增的双窗交互主图只是真实渲染帧 + 示意标注，不构成真机眼动/捏合验收，不改变本建议。）
4. **包名首次提交后不可改**：`io.github.boulea7.spatialfiles` 已是正式非模板包名，与仓库文档、FileProvider authority（`io.github.boulea7.spatialfiles.fileprovider`）、R1001 图标资源一致；首次提交前请用户最终确认，之后改名即被视为另一个应用。
5. **协议与报名需本人确认**：Vibe Lab 两个协议复选框必须用户本人勾选；Space Program 报名（真实姓名、手机号、微信、邮箱、团队信息）与条款同意也只能本人完成。本代理未点击任何提交/保存按钮。
6. **无演示视频 / 真机素材**：当前 7 张详情图的界面均为生产 Compose 代码的 JVM（Robolectric NATIVE + Roborazzi）真实渲染，角标如实标注「真实界面 · JVM 渲染」，不是真机照片；其中 detail-1 的双窗构图与眼手标记、detail-7 的状态图例是在真实帧上叠加的本包合成/示意标注（图内已注明），未改动任何界面像素；仓库 `docs/SOAK_CHECKLIST.md` 有 30 分钟真机浸泡协议与 45 模拟分钟结果，但真机 crash-free 浸泡/视频尚未回填。若时间允许（截止 2026-12-19 09:00 北京时间），建议按既有协议在 PICO Space Pro 录 1–3 分钟实录并补传视频；不补也不影响必填项完整性。
7. **SMB/NAS 顺延 v1.1 的口径一致性**：v1.0 不声明 `INTERNET` 权限，界面来源栏仅有不可点的「NAS / SMB · 计划在 v1.1 支持」提示；本稿全部文案与 7 张素材均不宣传 SMB/网络能力，审核备注已主动说明，避免审核员寻找不存在的功能。
8. **内容标签数量页面与文档不一致**：2026-12-05 实测表单文案为最多 5 个、单个 ≤10 字符；官方发布指南写最多 10 个。本稿 5 个标签两边都合规。若自定义标签入口不可用，退路为只选字典项「实用工具」「办公效率」（至少 1 个即可提交）；下拉中混入的 4 个 `vibelab_server_vibe_app_tag_*` 未翻译 key 不要选。
9. **AI 模型字段长度**：自定义串 `Claude Haiku/Opus` 为 17 字符，满足页面自定义 ≤20；若实际控件要求从数百项搜索列表选择，则搜 `Claude` 选与实际主力模型相符的条目（提交时列表以接口实时返回为准），AI IDE 固定选 `Claude Code`。真实性由创作者负责（仓库 `vibelab.yaml` 注释已如实记录 Haiku 大扇出 + Opus 关键收尾的构成）。
10. **云构建前置条件已满足但以平台为准**：仓库为单 Application module、Gradle wrapper 8.13 / AGP 8.13.2 / compileSdk 35 / JDK17 兼容 / 依赖仅公开 Maven（PICO Spatial SDK 来自 `artifact.bytedance.com`）/ 无 `local.properties`、无 keystore、release 默认无签名配置（AGP 产出 unsigned APK 由平台统一签名）/ 无构建期 Node；检查器 23 PASS 含 APK 31.46 MiB、zipalign -P 16 与 arm64 16KB ELF 对齐。Android Spatial 类型会先走云端打包校验，失败可在作品列表看拒绝日志后重新提交。
11. **时间窗**：Space Program 报名与作品提交均于 **2026-12-19 09:00（北京时间）** 截止；Vibe Lab 提交后还有云端打包 + 人工审核周期，建议 12-15 前完成首次提交，预留拒绝后重新提交的时间。
12. **站点自身笔误**：新建表单底部两个协议链接的 href 与文字互换（用户协议链到隐私政策文档、反之），属平台问题，按文字勾选即可，无需处理。

---

## 5. 与 PICO Space Program 官网作品确认的联动（Vibe Lab 提交成功后）

官网 <https://spaceprogram-cn.picoxr.com/> 的「提交参赛作品」表单（`POST /api/submit`，2026-12-05 实测 `open:true`）只有 4 个业务字段，按以下填写：

| 官网字段 | 填写 | 说明 |
| --- | --- | --- |
| 手机号 | 用户报名时填的 11 位手机号（本人提供） | 实时 `/api/submit/check` 匹配报名记录；匹配不到会跳报名表 |
| 关联报名团队 | 同一手机号有多个报名记录时才出现 | 用户本人选择 |
| 作品名称 | `空间文件柜` | 必须与 Vibe Lab 作品名一致 |
| 对应 GitHub 链接 | `https://github.com/Boulea7/spatialfiles-xr` | 必须与 Vibe Lab 仓库地址一致；截止前可反复覆盖更新 |
| 是否均已提交 Vibe Lab | 提交 Vibe Lab 并进入审核后选「是」 | 选「否」不阻止提交但会提示先传 Vibe Lab |

关联识别靠「同一 GitHub 仓库链接 + 作品名」以及 Vibe Lab 作品简介首行的 `【PICO Space Program 参赛作品】`（本包 §2.3 已包含）。Space Program 报名表本身的组长姓名/团队人数/团队名/电话/微信/邮箱/创意简介等仍按 `../spatialfiles-xr.md` 第一节由用户本人填写（创意简介可用该稿 2(A) 的 98 字符版）。

---

## 6. 建议的填表操作顺序（供执行代理/用户照做）

1. 用用户已登录 PICO SSO 的浏览器（2026-12-05 实测默认 Ego 实例 TaskSpace id=2 已登录）打开 `/vibelab/myapp/create`。
2. 填 GitHub 地址 → 等「仓库可见性」出现 → 选「公开」；填 Commit ID（先按 §0 当前值，提交日刷新）。
3. 选技术栈 Android Spatial、内容类型 应用、特性标签勾「手柄」；填版本名称 `1.0.0` 与 §2.2 版本说明。
4. AI IDE 选 Claude Code；主要 AI 模型填自定义 `Claude Haiku/Opus`（或搜索选择）；队友留空。
5. 素材区：作品名 `空间文件柜`、一句话 §2.1、简介 §2.3；内容标签加 5 个；依次上传 §3 的图标、海报、7 张详情图（detail-1 为双窗眼手主图、detail-7 为五态队列；文件选择器直接选 `/Users/ln/Developer/Personal/_assets/vibelab/spatialfiles-xr/` 内对应文件）；视频留空。
6. 其他信息：联系邮箱交用户填；审核备注粘 §2.4。
7. 全部字段核对字数与图片预览后，**由用户本人**勾选协议并点「提交审核」（或先「保存草稿」复核）。提交后记录作品列表状态与回执；若云端打包失败，按拒绝日志回到仓库修复并产生新 commit、更新 Commit ID 后「重新提交」。
8. Vibe Lab 提交后，再到 Space Program 官网完成 §5 的作品确认。

---

## 7. 证据与复现命令

- 表单地图：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（同目录有表单截图 `01`–`17` 与文档抓取留底）。
- 仓库清单：`/Users/ln/Developer/Personal/spatialfiles-xr/vibelab.yaml`（字段权威源；官方 CLI 契约与团队扩展键注释齐全）。
- 规则全集：`/Users/ln/Developer/Personal/spatialfiles-xr/docs/VIBELAB_RULES.md`；机器规则 `tools/vibelab_rules.json`；发布技能 `skills/vibelab-publish/SKILL.md`。
- 产品事实：`README.md`、`docs/SPEC.md`、`docs/PRIVACY.md`、`docs/SOAK_CHECKLIST.md`、`store/README.md`、`ASSET_CREDITS.md`、`THIRD_PARTY_NOTICES.md`、`app/build.gradle.kts`。
- 既有完整申报稿：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/spatialfiles-xr.md`。
- 素材规格复核：`/tmp/lamp-assets-venv/bin/python -I /tmp/vibelab-sf/inspect.py <文件...>`（交叉评审后对上传目录全部 9 个文件复测：尺寸/体积与 §3 表一致）；文案字数：`/tmp/lamp-assets-venv/bin/python -I /tmp/vibelab-sf/count_fields.py`（§2.4 已同步为 838 字符稿）；素材暂存生成脚本：`/tmp/vibelab-sf/stage_assets.py`（先运行：字节拷贝图标/海报/detail-2..4 等 6 个规范文件并合成 detail-5/6，幂等）；交叉评审重制脚本：`/tmp/lamp-assets-venv/bin/python -I /tmp/vibelab-sf/stage_review_fixes.py`（后运行：真实帧合成双窗眼手主图覆盖 detail-1、新增 detail-7，幂等）。
- 仓库自检：`cd /Users/ln/Developer/Personal/spatialfiles-xr && /tmp/lamp-assets-venv/bin/python -I tools/vibelab_check.py .`（2026-12-05：PASS 23 / WARN 1 / FAIL 0；检查器只读，未改动应用仓库，`git status` 干净）。
