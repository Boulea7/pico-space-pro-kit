# 空间课件 SlideSpace — PICO Vibe Lab 提交包（逐字段可直接粘贴）

> 用途：为 `https://developer-cn.picoxr.com/vibelab/myapp/create`「发布新作品」表单准备全部字段与素材；同时满足 PICO Space Program 2026 与 Vibe Lab 的关联要求（作品简介首行前缀）。
> 应用仓库（只读核对，本包未改动仓库内任何文件）：`/Users/ln/Developer/Personal/slidespace-xr`
> 仓库地址：<https://github.com/Boulea7/slidespace-xr>（公开，`gh repo view` 实测 visibility=PUBLIC）
> 核对日期：2026-12-05。表单字段与限制以当天实测地图 `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（调查日 2026-12-05，只读未提交）为准。
> 字数均用 `python3 -I` 按字符数（code point；本稿全部为 BMP 字符，与表单 JS `string.length` 的 UTF-16 计数一致）实测，结果见各节标注。
> 本稿不含联系邮箱等本人信息：**联系邮箱留空，由用户本人填写**；协议勾选与「提交审核」动作必须由用户本人完成。

---

## 0. 提交路线与关键口径

- Vibe Lab 不收 APK：只填 **GitHub 仓库地址 + 完整 40 位 Commit ID**，平台拉源码云端构建并统一签名；审核与构建锁定该 commit，每次更新要提交新 commit 并重新审核。
- 目标发布地区固定为「中国大陆地区」，不可选。
- 工程满足云构建契约（仓库 `tools/vibelab_check.py` 2026-12-05 复跑：**PASS 25 · WARN 1（仅 gitignored 的 `local.properties`）· FAIL 0**；本地 `app/build/outputs/apk/release/app-release-unsigned.apk` 25,744,762 B ≈ 24.55 MiB，zipalign `-P 16` 与 16 KB ELF 对齐通过）：
  - 单一 Application module（`app`），`applicationId = io.github.boulea7.slidespace`（非模板默认包名，首次提交后不能改）；
  - Gradle wrapper 8.13、AGP 8.13.2、Kotlin 2.1.20、compileSdk/targetSdk 35、minSdk 32、JVM 17 字节码目标（本地 CI 用 JDK 21，云打包 JDK 17 可构建）；仅 `arm64-v8a`；
  - 无任何 release signingConfig / keystore（产出 unsigned APK 交平台统一签名）；无 `mavenLocal`、无私有源、构建不调用 Node；`local.properties` 未被 git 跟踪。
- 关联 Space Program：官网作品提交（`https://spaceprogram-cn.picoxr.com/`，截止 **2026-12-19 09:00 北京时间**）靠同一 GitHub 链接 + 作品名匹配，并要求 Vibe Lab「作品简介」最前面写 `【PICO Space Program 参赛作品】`——本包 §2.3 已把该前缀放在第一行。
- 素材已全部按表单规格备好并做字节一致副本到 `/Users/ln/Developer/Personal/_assets/vibelab/slidespace-xr/`（见 §3）。

---

## 1. 表单字段总表

| # | 表单字段 | 填写内容（建议值） | 字数 / 规格校验 | 来源文件 / 依据 |
| --- | --- | --- | --- | --- |
| 1 | 目标发布地区 | 中国大陆地区（页面固定，不可选） | — | `CONSOLE_MAP.md` §1.3 |
| 2 | GitHub 仓库地址 | `https://github.com/Boulea7/slidespace-xr` | 40 字符；符合 `https://github.com/{用户}/{仓库}` | `git remote get-url origin`；`vibelab.yaml` `build.repo_url`；`gh repo view` |
| 3 | 仓库可见性 | **公开**（输入合法地址后出现的单选） | 实测 `isPrivate:false`、PUBLIC | `gh repo view Boulea7/slidespace-xr`（2026-12-05）；`vibelab.yaml` `build.repo_visibility: public` |
| 4 | GitHub Commit ID | `44d16e2e2021d3f06d8cb3d0fc725fbdf9283811` | 40 位十六进制，校验通过；`git rev-parse HEAD` 与 `origin/main` 完全一致 | `git rev-parse HEAD`；`docs/PUBLISHED_REPOS.md` 第 23、53 行（W86 终态） |
| 5 | 技术栈（单选） | **Android Spatial** | 页面选项原文：Android Spatial / Unity / UE / Godot / 其他 | `vibelab.yaml` `build.tech_stack: android_spatial`；`app/build.gradle.kts`（PICO Spatial BOM 6.3.4） |
| 6 | 内容类型（单选） | **应用** | 选项：应用 / 游戏 | `vibelab.yaml` `category: application`（课件工具，非游戏） |
| 7 | 特性标签（多选，至少 1 项） | 只勾 **「手柄」** | 页面 9 项：体感追踪/手势追踪/视线追踪/表情模拟/Avatar/混合现实/混合现实捕捉/手柄/不支持上述任何特性 | `vibelab.yaml` `build.features: [controller_support]` 及注释；保守口径理由见 §6-R2 |
| 8 | 版本名称（必填） | `1.0` | 3 / ≤50 字符 | `app/build.gradle.kts` `versionName = "1.0"`；`vibelab.yaml` `version.name: "1.0"`；平台覆写 versionCode（gradle 内 versionCode=1 仅本地） |
| 9 | 版本说明（必填） | 粘贴 §2.2 全文 | **614 / ≤1000 字符** | 据 `vibelab.yaml` `version.notes` 与 `README.md` 第四、五节重写并核字数 |
| 10 | AI IDE（单选） | **Claude Code**（下拉精确选项，无需自定义） | 11 字符；页面选项列表第一项即 `Claude Code` | `vibelab.yaml` `build.ai_tool: "Claude Code"`；`CONSOLE_MAP.md` §1.3 选项截图 `05-dropdown-aiide.png`；`docs/BOARD.md` W85/W86 |
| 11 | 主要 AI 模型（可搜索单选/自定义 ≤20） | 下拉搜索 `Claude`，选 Haiku 系列最接近条目；若列表无合适项，自定义填 `Claude Haiku 4.5` | 自定义值 16 / ≤20 字符 | `docs/BOARD.md` W85/W86 模型列均为 `haiku`；本机协作口径：大扇出以 Haiku 为主力，关键步骤/终审混合 Sonnet/Opus；`vibelab.yaml` `build.ai_model` 是工作流描述句（超长，不能直接填该字段） |
| 12 | 队友（选填，最多 3 人，每名 ≤20 字符，纯文本不绑账号） | **留空** | — | `vibelab.yaml` `build.teammates: []`；若 Space Program 报名有团队且用户想展示，由本人提供姓名后再填 |
| 13 | 作品名称（必填） | `空间课件 SlideSpace` | **15 / ≤50 字符** | `app/src/main/res/values/strings.xml` 与 `values-zh-rCN/strings.xml` 的 `app_name` 完全一致；`vibelab.yaml` `app.name` |
| 14 | 一句话简介（必填） | 粘贴 §2.1 | **73 / ≤80 字符** | 在 `vibelab.yaml` `app.slogan` 基础上补入眼动捏合/手柄用法 |
| 15 | 作品简介（必填，富文本，≤1000） | 粘贴 §2.3 全文（首行必须是前缀） | **748 / ≤1000 字符**；首行精确为 `【PICO Space Program 参赛作品】` | 由 `vibelab.yaml` `app.description`（已含前缀）收紧、补操作路径并核字数 |
| 16 | 内容标签（必填，最多 5 个，每个 ≤10 字符） | 依次选/填：**教育学习、办公效率、实用工具** | 各 4 字符；共 3 个 ≤5；均在页面默认中文字典内 | `CONSOLE_MAP.md` §1.3 默认字典；`vibelab.yaml` `app.tags: [vibelab_server_vibe_app_tag_education]`（底层 key，页面请选中文「教育学习」，见 §6-R4） |
| 17 | 作品图标（必填，1024×1024，jpg/jpeg/png，≤4MB，1:1） | 上传 `_assets/vibelab/slidespace-xr/01-icon-1024x1024.png` | 1024×1024 PNG，117,250 B（114.5 KiB） | 源 `store/icon-1024.png`（与仓库字节一致副本）；R1001 管线产物 |
| 18 | 宣传海报（必填，仅横版，2560×1440，≤5MB） | 上传 `02-poster-2560x1440.jpg` | 2560×1440 JPEG，348,982 B（340.8 KiB） | 源 `store/poster-2560x1440.jpg` |
| 19 | 详情页截图（必填，1–7 张，2560×1440，jpg/jpeg/png，单张 ≤5MB） | 按序上传 `03-detail-1` … `03-detail-5` 共 5 张 | 均 2560×1440 JPEG，329,568–377,837 B（315–369 KiB） | 源 `store/detail-1.jpg` … `detail-5.jpg`（`vibelab.yaml` `app.detail_images` 同序） |
| 20 | 详情页视频（选填，最多 3 组，mp4 ≤500MB + 2560×1440 封面 ≤5MB） | **不填**（仓库无任何 mp4；`videos: []`） | — | `vibelab.yaml` `app.videos: []`；全仓无视频文件 |
| 21 | 联系邮箱（无红星但提示务必填写，≤50，邮箱格式） | **〈用户本人填写：接收审核/平台通知的有效邮箱〉** | 待填 | 任务明确要求留空；`CONSOLE_MAP.md` §3 第 3 项 |
| 22 | 审核备注（选填，≤1000） | 粘贴 §2.4 全文 | **818 / ≤1000 字符** | 本稿撰写；体验路径与输入事实据 `README.md` 第二节、`docs/KEY_MAPPING.md`、`docs/SOAK_CHECKLIST.md` |
| 23 | 提交须知复选框 | 由用户本人勾选「同意发布至 Vibe Lab，并遵守《创作者平台用户协议》和《创作者平台隐私政策》」 | 必勾 | `CONSOLE_MAP.md` §1.3（注：页面两个协议链接互换是站点笔误） |

> 页面没有「隐私政策链接」字段，不需要填 PRIVACY.md URL；隐私政策已随应用内法律包与仓库 `PRIVACY.md` 提供，简介/审核备注中已给出仓库链接。

---

## 2. 可直接粘贴的文案（字数已实测）

### 2.1 一句话简介（字段 14，73/80 字符）

```text
PICO Space Pro 空间课件播放器：纯白双窗放映 PDF，眼动捏合或手柄翻页，备注计时、激光聚光、中英双语，全离线零权限 MIT 开源。
```

### 2.2 版本说明（字段 9，614/1000 字符）

```text
SlideSpace 空间课件 1.0 首个 Vibe Lab 版本（2026-12-05 基线）。
【功能】原生 Android Spatial 课件播放器：W1 纯白 16:9 观众窗（1280×720dp）放映 PDF；W2 演讲者窗（1000×760dp）含当前页大图、下一页预览、多行备注、单页计时与缩略图条；另有 380dp 设置窗。支持 SAF 与 PDF 分享导入、SHA-256 哈希去重私有库、续播、书签跳页、白纱遮屏、最近课件书架、三色激光与 8%–25% 可调聚光灯、备注防抖原子落盘、超时变色与分级触觉、中英双语即时切换；内置原创 11 页中英双语样片《10 分钟学会空间课件》。
【输入】注视+捏合、手柄射线+扳机、触屏、物理键盘四通道等价翻页；主操作热区 ≥60dp，提供三档字号、高对比玻璃与减少动效开关。
【隐私】Manifest 零 uses-permission、无 INTERNET、无账号与统计 SDK，完全离线；课件与数据只写应用私有目录，代码 MIT 开源。
【质量】271 个 JVM 测试（含 Roborazzi 真实 Compose 像素门与 45 分钟种子化浸泡模拟）全绿；Gradle 8.13 / AGP 8.13.2 / Kotlin 2.1.20 / compileSdk 35，仅 arm64-v8a、16KB 页对齐，release APK 约 24.6MiB。
```

### 2.3 作品简介（字段 15，748/1000 字符；第一行前缀不可删改）

```text
【PICO Space Program 参赛作品】
空间课件 SlideSpace 是面向 PICO Space Pro 的原生 Android Spatial 课件播放器，用 Kotlin 与 PICO Spatial SDK 6.3.4 构建，MIT 开源、完全离线，Manifest 零权限且无 INTERNET。
它把 PDF 课件投到纯白液态玻璃 16:9 观众窗 W1（1280×720dp，无黑边），并提供演讲者窗 W2（1000×760dp）：当前页大图、下一页预览、中英多行备注、单页计时与缩略图条在同一状态流实时联动；另有 380dp 设置窗。支持系统文件选择器与 PDF 分享导入、SHA-256 内容哈希去重、续播、书签跳页、白纱遮屏、最近课件书架、三色激光笔与半径 8%–25% 可调的浅白聚光灯、备注防抖保存、超时提醒与分级触觉、中英双语即时切换；内置代码生成的原创 11 页中英双语样片《10 分钟学会空间课件》，开箱即可体验完整演讲流程。
在 PICO Space Pro 上的用法：戴上头显后，用视线注视窗口按钮或画布左右翻页热区，控件高亮后捏合即可操作；也可用手柄射线指向控件扣扳机，落在左右热区即翻页，激光/聚光工具激活时按住扳机拖动光点；外接蓝牙或 USB 键盘时，→/空格翻页、P 打开演讲者窗、S 设置、B 白纱、K 书签、Esc 返回、Ctrl+S 保存备注。四条通道分发同一组意图，行为等价。
应用无需账号、无需网络、无需电脑伴侣：课件与笔记只保存在头显应用私有目录，原始 PDF 不会被修改。仓库 https://github.com/Boulea7/slidespace-xr ，隐私政策见仓库 PRIVACY.md，问题反馈见 Issues。
```

### 2.4 审核备注（字段 22，818/1000 字符）

```text
致审核员：SlideSpace 是原生 Android Spatial 应用（Kotlin + PICO Spatial SDK 6.3.4），Vibe Lab 云端按所填 commit 拉取源码构建并统一签名；在 PICO Space Pro 安装后即可体验，不需要电脑伴侣，不需要网络（应用未声明 INTERNET 权限，完全离线），无测试账号、无登录。
最快体验路径（约 3 分钟）：启动「空间课件 SlideSpace」→ 首页点「打开原创样片《10 分钟学会空间课件》」→ 在 W1 纯白观众窗用注视+捏合或手柄扳机翻页（也可点底部控制条按钮）→ 点顶栏「演讲者窗」打开 W2，查看当前页、下一页预览、备注、计时与缩略图 → 试用三色激光与可调半径聚光灯 → 顶栏齿轮打开设置切换 English、字号与激光颜色 → 试 B 白纱、K 书签、Home 返回最近课件书架。导入自有 PDF：用系统文件选择器选取，或在系统文件/分享面板把 PDF 分享给本应用（仅接收 application/pdf）；导入后复制到应用私有目录并按 SHA-256 去重。
输入说明：注视+捏合走 PICO 系统空间输入链驱动标准控件与热区，无需任何运行时权限；手柄射线+扳机是完整等价通道，激光/聚光按住扳机拖动；外接键盘有完整键位（→/空格翻页、P 演讲者窗、S 设置、T/R 计时、B 白纱、K 书签、Esc 返回）。
素材说明：详情图与海报由仓库 tools/ 下原创 Pillow 管线从应用真实 Compose 渲染帧（Roborazzi/Robolectric）合成，非头显实拍；图标与全部美术均为原创生成，无第三方 IP。工程 271 个 JVM 测试全绿、CI 五作业通过，./gradlew assembleRelease 可本地构建。仓库公开：https://github.com/Boulea7/slidespace-xr
```

### 2.5 短字段速填

- 作品名称：`空间课件 SlideSpace`
- 版本名称：`1.0`
- 内容标签（3 个，逐个添加）：`教育学习` / `办公效率` / `实用工具`
- AI IDE：`Claude Code`
- 主要 AI 模型：下拉搜 `Claude` 选 Haiku 条目；兜底自定义 `Claude Haiku 4.5`
- 队友：留空
- 联系邮箱：用户本人邮箱（留空待补）

---

## 3. 素材清单（已生成合规副本并逐张 Read 目视核验）

暂存目录（上传时直接从这里选文件；与兄弟应用批次同一命名约定）：
`/Users/ln/Developer/Personal/_assets/vibelab/slidespace-xr/`

| 上传位 | 暂存文件（绝对路径） | 仓库源文件（相对 `slidespace-xr/`） | 实测尺寸 | 格式 / 体积 | 官方规格 | 自检 |
| --- | --- | --- | --- | --- | --- | --- |
| 作品图标 | `/Users/ln/Developer/Personal/_assets/vibelab/slidespace-xr/01-icon-1024x1024.png` | `store/icon-1024.png` | 1024×1024 | PNG，117,250 B（114.5 KiB） | 1024×1024，jpg/png，≤4MB，1:1 | PASS；与源 SHA-256 字节一致 |
| 宣传海报 | `/Users/ln/Developer/Personal/_assets/vibelab/slidespace-xr/02-poster-2560x1440.jpg` | `store/poster-2560x1440.jpg` | 2560×1440 | JPEG q92，348,982 B（340.8 KiB） | 2560×1440，16:9，≤5MB | PASS；字节一致 |
| 详情图 1 | `/Users/ln/Developer/Personal/_assets/vibelab/slidespace-xr/03-detail-1-2560x1440.jpg` | `store/detail-1.jpg`（源帧 `store/screens/real-audience-home-library-zh.png`，S13 最近课件书架首页） | 2560×1440 | JPEG，336,468 B（328.6 KiB） | 1–7 张，2560×1440，≤5MB | PASS；字节一致 |
| 详情图 2 | `/Users/ln/Developer/Personal/_assets/vibelab/slidespace-xr/03-detail-2-2560x1440.jpg` | `store/detail-2.jpg`（源帧 `real-window-audience-zh.png`，W1 三表面协同 + 控制条） | 2560×1440 | JPEG，337,202 B（329.3 KiB） | 同上 | PASS；字节一致 |
| 详情图 3 | `/Users/ln/Developer/Personal/_assets/vibelab/slidespace-xr/03-detail-3-2560x1440.jpg` | `store/detail-3.jpg`（源帧 `real-window-presenter-zh.png`，W2 备注/计时/缩略图，含书签角标） | 2560×1440 | JPEG，377,837 B（369.0 KiB） | 同上 | PASS；字节一致 |
| 详情图 4 | `/Users/ln/Developer/Personal/_assets/vibelab/slidespace-xr/03-detail-4-2560x1440.jpg` | `store/detail-4.jpg`（源帧 `real-spotlight-r014.png` + W1，激光/聚光） | 2560×1440 | JPEG，329,568 B（321.8 KiB） | 同上 | PASS；字节一致 |
| 详情图 5 | `/Users/ln/Developer/Personal/_assets/vibelab/slidespace-xr/03-detail-5-2560x1440.jpg` | `store/detail-5.jpg`（源帧 `real-leaf-settings-zh.png` + `real-leaf-settings-en.png`，中英设置双栏） | 2560×1440 | JPEG，322,659 B（315.1 KiB） | 同上 | PASS；字节一致 |

尺寸/体积用 `/tmp/lamp-assets-venv/bin/python -I`（Pillow）实测；副本与仓库源文件 SHA-256 逐一比对一致，**没有重新编码、没有缩放、没有补边**——源素材本身已精确合规（浅色薄荷/白品牌底，无黑边）。

### 3.1 逐张目视核验结论（已用 Read 打开全部 7 张选定图）

- **无旧 IP / 第三方 IP 文字**：画面内全部文案为 SlideSpace 自有品牌与原创样片《10 分钟学会空间课件》内容；书架里的示例文件名是通用虚构名「空间课件评审稿-v3.pdf」「Q4 产品路演.pdf」；未出现 Kiroshi、ctOS、三体/智子/面壁者、Night City/2077、Hogwarts 等任何第三方 IP 名。
- **无近黑大面积底色**：整体为浅薄荷渐变 + 纯白玻璃卡；深色仅为品牌深青（约 `#0E4F4A`）的序号块、主按钮、标签胶囊与文字，属小面积品牌色；仓库像素门锁定近黑占比 <1%，聚光遮罩为浅白玻璃 EvenOdd 而非黑纱。
- **无半截文字**：营销合成层的标题、英文副标题、三张说明卡、底部胶囊与页脚（品牌行 + `github.com/Boulea7/slidespace-xr`）均完整无裁切；应用帧内文字是按 2x 渲染的真实 UI，缩放后偏小但不是被截断的营销文案。
- **无真实房间 / 他人隐私画面**：全部图像是应用自身 Compose 界面在 JVM 上的 Roborazzi/Robolectric 渲染帧 + Pillow 合成，不含任何照片、真人、真实房间或通知/账号信息。
- **诚实标注**：详情图 1 右下角胶囊写明「真实 Compose JVM 渲染 · 非设备截图」，其余各图胶囊分别标注像素门/映射测试等工程事实；这与 README「验证状态」诚实清单一致，审核备注 §2.4 也主动说明素材来源。是否在提交前替换为 Space Pro 真机帧见 §5-3、§6-R1。

### 3.2 可选备用原始帧（未合成营销卡，同样 2560×1440，已复制到 `alternates-raw-frames/`）

| 文件 | 内容 | 体积 |
| --- | --- | --- |
| `/Users/ln/Developer/Personal/_assets/vibelab/slidespace-xr/alternates-raw-frames/raw-1-home-library-2560x1440.png` | S13 最近课件书架首页（中文） | 584.8 KiB |
| `…/raw-2-audience-deck-2560x1440.png` | W1 观众窗放映样片第 4/11 页 | 480.9 KiB |
| `…/raw-3-audience-veil-2560x1440.png` | S10 白纱遮屏（已确认态） | 427.6 KiB |
| `…/raw-4-delete-confirm-2560x1440.png` | 删除课件全局确认卡（冷压暗 scrim） | 695.7 KiB |

这些是未加标题/卡片的纯界面帧，可在用户希望「详情截图更像原始截图」时替换 `03-detail-*` 中的任意张（上传控件接受 PNG，均 ≤5MB）；它们同样是 Roborazzi 渲染帧而非真机照片。仓库另有 `store/square-poster-1024.jpg`（1024×1024，90.9 KiB）供 Space Program 规则 PDF 提到的方形海报要求备用，Vibe Lab 现行表单无方形海报入口。

---

## 4. 表单填写与上传操作顺序（供执行代理或用户照做）

1. 用已登录 PICO SSO 的浏览器打开 `https://developer-cn.picoxr.com/vibelab/myapp/create`（当前账号下作品数为 0，无草稿；调查见 `CONSOLE_MAP.md`）。
2. **目标发布地区**：保持「中国大陆地区」。
3. **GitHub 仓库地址**填 `https://github.com/Boulea7/slidespace-xr`；等「仓库可见性」出现后选「公开」（本仓已是 PUBLIC，不需要 Deploy Key）。
4. **GitHub Commit ID** 填 §1 第 4 行的 40 位 SHA；若提交当天仓库有新 commit，先 `git -C /Users/ln/Developer/Personal/slidespace-xr push`（如需要）再 `git rev-parse HEAD` 取新值替换本稿与表单。
5. **技术栈**选 `Android Spatial`；**内容类型**选 `应用`；**特性标签**勾 `手柄`（决策见 §6-R2）。
6. **版本名称**填 `1.0`；**版本说明**粘贴 §2.2。
7. **AI IDE** 选 `Claude Code`；**主要 AI 模型**在搜索框输入 `Claude`，从分页虚拟列表里选 Haiku 系列条目（列表需滚动加载，建议直接搜索）；没有匹配项则选「自定义」填 `Claude Haiku 4.5`。
8. **队友**留空。
9. **作品名称**填 `空间课件 SlideSpace`；**一句话简介**粘贴 §2.1；**作品简介**粘贴 §2.3（确认第一行是前缀）。
10. **内容标签**：在下拉中选中文项 `教育学习`、`办公效率`、`实用工具`（不要选 `vibelab_server_vibe_app_tag_*` 未翻译 key 项；若自定义输入，每个 ≤10 字符）。
11. **素材上传**（标准 `input[type=file]`，可用 `page.setInputFiles`）：
    - 作品图标：`01-icon-1024x1024.png`（单文件）；
    - 宣传海报：`02-poster-2560x1440.jpg`（单文件）；
    - 详情截图：多选 `03-detail-1` … `03-detail-5` 五个 JPG（按 1–5 叙事顺序）；
    - 视频：不传。
12. **联系邮箱**：由用户本人填入有效邮箱（本包留空）。
13. **审核备注**粘贴 §2.4。
14. 勾选底部协议复选框（本人确认）；可先点「保存草稿」复查，或由用户本人点「提交审核」。**本准备任务不执行任何提交/保存动作。**
15. 提交后在「我的作品」查看状态；云端打包若失败，列表「拒绝原因」有日志，按日志修仓库后用新 commit 重新提交。

---

## 5. 待用户本人补 / 确认的项

1. **联系邮箱**（字段 21）：填写接收作品反馈与平台通知的有效邮箱（≤50 字符）。
2. **提交当天 Commit ID**：当前锁定 `44d16e2e2021d3f06d8cb3d0fc725fbdf9283811`（= 已推送的 `origin/main`，2026-12-05 核对）。若在正式提交前对 `slidespace-xr` 有新提交，需更新 SHA、确认已 push，并最好重跑 `python3 -I tools/vibelab_check.py .`。
3. **真机素材 / soak（建议但不阻断 Vibe Lab 提交）**：仓库 `docs/SOAK_CHECKLIST.md` 提供 R1–R6 真机清单与脱敏报告模板；README 诚实声明尚未在 PICO Space Pro 上做真机凝视/捏合手感、SAF 提供者、PDF 渲染性能与 30 分钟 soak。若在 2026-12-19 截止前完成真机截图，可用 2560×1440 真机帧替换 §3 的详情图/海报（替换后仍需满足尺寸体积门并逐张目视）。
4. **协议勾选与最终提交**：Vibe Lab 两处协议勾选、「提交审核」按钮、以及 Space Program 官网报名（组长实名、手机号、微信、邮箱、团队人数等）与作品确认表单，均须用户本人完成；Space Program 作品确认还需报名手机号匹配。
5. **队友姓名（可选）**：若团队要在 Vibe Lab 展示队友，提供最多 3 个纯文本姓名（每个 ≤20 字符、不重名）。
6. **特性标签加勾决策（可选）**：若用户已在 Space Pro 真机验证注视+捏合全流程（含画布热区）手感可靠，可在「手柄」之外加勾「视线追踪」（裸手捏合属系统输入链，应用不申请眼动/手部权限、不读关节数据；是否加「手势追踪」以真机矩阵为准）。本包默认按仓库 `vibelab.yaml` 的保守声明只勾「手柄」。
7. **Space Program 官网提交衔接**：Vibe Lab 提交后，到 `https://spaceprogram-cn.picoxr.com/` 的「提交作品」填报名手机号、作品名 `空间课件 SlideSpace`（≤80）、GitHub 链接 `https://github.com/Boulea7/slidespace-xr`、「是否均已提交 Vibe Lab」选「是」；截止 2026-12-19 09:00（北京时间），截止前可反复更新。

---

## 6. 风险项与诚实口径

- **R1 素材非真机实拍（最需要知情的一项）**：`store/detail-*.jpg` 与海报是仓库自有 Pillow 管线把 Roborazzi/Robolectric 在 JVM 上渲染的**真实 Compose 界面树**合成的商店图，不是头显照片；`real-*.png` 同理。应用功能有 271 个 JVM 测试、像素门、45 分钟种子化浸泡模拟与 CI 五作业支撑，但真机性能/手感/soak 仍待机主按 `docs/SOAK_CHECKLIST.md` 执行。审核备注已主动说明来源；若评审要求真机截图，按 §5-3 替换。
- **R2 特性标签保守**：`vibelab.yaml` 明确只声明 `controller_support`——P0 的自定义激光/聚光拖动与射线映射以手柄射线为完整通道；注视+捏合经由 PICO 系统空间输入链驱动标准可点击控件与热区（`docs/KEY_MAPPING.md`「手柄 / 射线 / 触屏 / 注视」节、`SlideCanvas.kt` 指针流注释），应用不集成眼动/手部追踪 API、无相关运行时权限。因此首次提交只勾「手柄」与代码事实一致；加勾「视线追踪/手势追踪」属于能力声明，建议真机验证后再改（首次提交后信息修改可更新对外展示信息，但包名不可改）。
- **R3 包名与仓库地址冻结**：`io.github.boulea7.slidespace` 是自有反向域名包名，不是 Android 模板默认值，且与同账号其他应用（focusspace-xr、cloudbreath-xr 等）不同；Vibe Lab 规定首次提交后包名/仓库地址不能改（改了视为另一个应用）。提交前请用户最终确认该包名与仓库归属。
- **R4 内容标签的 i18n key 陷阱**：实测下拉里混入未翻译 key（如 `vibelab_server_vibe_app_tag_productivity`）；本包三个标签都选页面中文字典项（教育学习/办公效率/实用工具），不要选 key 项。页面文案写「最多 5 个、单个 ≤10 字符」，与官方文档「最多 10 个」不一致，以页面为准，本包 3 个稳妥。
- **R5 AI 模型字段**：下拉模型列表数百项且虚拟滚动，需搜索；本仓建造主力在 `docs/BOARD.md` W85/W86 记录为 haiku 模型的 Claude Code 多代理工作流，故推荐 Haiku 条目或自定义 `Claude Haiku 4.5`（16 字符）。若用户希望按实际终审模型口径填 Sonnet/Opus，可改为对应条目或自定义（≤20 字符，例如 `Claude Sonnet 4.5` 为 17 字符）；AI 披露真实性由创作者负责，仓库 checker 也会提示人工确认。
- **R6 联系邮箱**：字段无红色星号，但页面提示作品反馈与平台重要通知均通过该邮箱送达；`CONSOLE_MAP.md` 未实测不填能否通过提交校验，建议必填用户本人邮箱。
- **R7 云构建环境差异**：Vibe Lab Android Spatial 云打包要求 Gradle 8.13 / AGP 8.13.x / compileSdk 35 或 36 / JDK 17 / 公开 Maven 依赖；本仓 wrapper 8.13、AGP 8.13.2、SDK 35、Java 17 字节码目标、依赖仅 google/mavenCentral/gradlePluginPortal 与 PICO 火山仓，checker 禁用项扫描无 FAIL；本地 release APK 已构建并通过 16KB 对齐。唯一 WARN 是本机 `local.properties`（gitignored，云环境自备 ANDROID_HOME）。
- **R8 时间窗**：Space Program 报名与作品提交 2026-12-19 09:00（北京时间）截止；Vibe Lab 提交后有云端打包校验 + 人工审核周期，建议尽早提交以预留拒绝后重新提交的时间。Vibe Lab 表单本身未见独立截止日期，但与赛事关联以该截止为准。
- **R9 仓库可见性**：当前为公开仓，表单选「公开」即可；若用户改为私有，必须本人在 GitHub Settings → Deploy keys 添加平台给出的只读 Deploy Key（标题「PICO Vibe Lab deploy key」），否则云构建拉不到源码。
- **R10 素材授权与 IP**：所有位图/矢量/字体相关物料由仓库原创 Pillow/VectorDrawable 管线生成，`ASSET_CREDITS.md` 台账 22/22、`check_assets.py` 与 CI IP/泄漏门禁通过；无第三方美术、图标包或打包字体；文案不含任何第三方 IP 名称。参赛条款要求第三方素材列明来源——本作品无第三方素材（PICO Spatial SDK 为平台依赖，由云环境提供，不入库）。
- **R11 工作边界**：本任务只在 `pico-space-pro-kit-claude/docs/submission/vibelab/` 新建本稿、在 `_assets/vibelab/slidespace-xr/` 生成素材副本；**未修改 `slidespace-xr` 仓库内任何文件、未提交 git、未操作 Vibe Lab 表单**。同机可能有并行工作流在 `_assets/vibelab/` 准备兄弟应用（cloudbreath-xr、wordspace-xr 等），本包只写入 `slidespace-xr/` 子目录与本 md，互不干扰。

---

## 7. 事实来源索引（仓库内相对路径，根 `/Users/ln/Developer/Personal/slidespace-xr/`）

- `README.md`：功能十二项 + S10/S11/S13 迭代、四通道输入、隐私、构建测试、验证状态诚实清单、物料说明。
- `vibelab.yaml`：提交清单单一事实源（app/version/build/spatial 块；本稿字段与之对齐并把超长 `ai_model` 描述转为表单可用短值）。
- `app/build.gradle.kts`：applicationId、versionName/Code、SDK、ABI、JVM 目标、无 signingConfig。
- `app/src/main/AndroidManifest.xml`：零 uses-permission、PDF VIEW/SEND、MainPlanarWindow 1280×720dp 元数据、R1001 图标数组。
- `app/src/main/res/values/strings.xml`、`values-zh-rCN/strings.xml`：作品名。
- `docs/KEY_MAPPING.md`：四通道输入与完整键位、注视捏合系统链说明、触觉时序。
- `docs/SOAK_CHECKLIST.md`、`docs/ROADSHOW.md`、`docs/SPEC.md`：真机验收清单与路演口径。
- `store/`：icon-1024.png/.jpg、poster-2560x1440.jpg、square-poster-1024.jpg、detail-1..5.jpg、screens/（56 张 `real-*.png` + 4 张 shell）。
- `tools/make_store_assets.py`、`tools/make_app_icons.py`、`tools/check_assets.py`、`tools/vibelab_check.py`（rules `vibelab_rules.json`）：素材管线、台账与清单校验（本次复跑 PASS 25 / WARN 1 / FAIL 0）。
- `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`：Vibe Lab 表单字段/限制/选项与 Space Program 流程实测地图（2026-12-05）。
- `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`、`docs/BOARD.md`（W85/W86）：仓库发布台账、Commit 与 AI 模型口径。

---

## 8. 工作流二次独立复核记录（2026-12-05 03:16 CST）

本稿落盘后，本次提交包工作流的执行代理按任务清单对全部关键事实重新取证，结论：**字段文案与素材均无需改动，可直接按 §4 顺序粘贴/上传**。

- **Git / 仓库**：`git -C /Users/ln/Developer/Personal/slidespace-xr rev-parse HEAD` = `44d16e2e2021d3f06d8cb3d0fc725fbdf9283811`，与 `origin/main` 完全一致，`git log origin/main..HEAD` 为空（无未推送提交）；`gh repo view Boulea7/slidespace-xr` 返回 `visibility=PUBLIC, isPrivate=false`，`pushedAt=2026-12-04T16:53:51Z`（北京时间 12-05 00:53，与 HEAD 提交时刻一致）。
- **工程字段**：`app/build.gradle.kts` 中 namespace 与 applicationId 均为 `io.github.boulea7.slidespace`（非模板默认），`versionName="1.0"`、versionCode=1、compileSdk/targetSdk=35、minSdk=32、`abiFilters=["arm64-v8a"]`、Java/Kotlin 目标 17；`app/src/main/res/values/strings.xml` 与 `values-zh-rCN/strings.xml` 的 `app_name` 均为 `空间课件 SlideSpace`；全仓（除 `.git`）`*.mp4` 数量为 0，与「不传视频」一致。
- **字数实测**（`/tmp/lamp-assets-venv/bin/python -I` 提取 §2 四个 `text` 代码块按 Unicode code point 计数，本稿全部 BMP 字符，与表单 JS `string.length` 一致）：§2.1 一句话简介 **73/80**；§2.2 版本说明 **614/1000**（含 4 个换行）；§2.3 作品简介 **748/1000**（含 4 个换行），首行精确等于 `【PICO Space Program 参赛作品】`（前缀 25 字符）；§2.4 审核备注 **818/1000**（含 3 个换行）；作品名称 15/50；三个内容标签各 4/10；AI IDE `Claude Code` 11 字符；兜底自定义模型 `Claude Haiku 4.5` 16/20。
- **素材实测**：§3 表中 7 个暂存文件用指定 venv 的 Pillow 逐一打开，尺寸/格式/体积与表内数字一致；7 个暂存文件与 `slidespace-xr/store/` 对应源文件 **SHA-256 全部逐一字节相同**（未重编码、未缩放、未补边）。`alternates-raw-frames/` 4 张备用帧实测 598,786 / 492,412 / 437,866 / 712,387 B，与 §3.2 的 KiB 数一致。
- **逐张目视**：已用 Read 打开全部 7 张选定上传图（图标、海报、详情 1–5）确认——无任何第三方 IP 名称或文字；无近黑大面积底色（深色仅品牌深青 `#0E4F4A`/`#12B5AC` 系与琥珀 `#B97E1F` 的小面积序号块、按钮、胶囊）；营销标题/说明卡/页脚无半截裁切；画面全部为应用自身 Compose 界面的 JVM 渲染与原创合成，无真实房间、真人或他人隐私；详情图 1/2/4 底部胶囊分别诚实标注「真实 Compose JVM 渲染 · 非设备截图」「PointerMath 归一化映射 · 像素级测试」「Roborazzi 像素门 · 全帧无纯黑通道」。
- **仓库门禁复跑**：在 `/Users/ln/Developer/Personal/slidespace-xr` 执行 `/tmp/lamp-assets-venv/bin/python -I tools/vibelab_check.py .`，汇总 **PASS 25 · WARN 1 · FAIL 0**，退出码 0；唯一 WARN 是根目录存在 gitignored 的本机 `local.properties`（未被 git 跟踪，云构建环境自行提供 ANDROID_HOME，不影响）。检查器同时确认：`app/build/outputs/apk/release/app-release-unsigned.apk` 存在且为 25,744,762 B（24.55 MiB < 100 MiB）、APK 时间不早于最新构建输入、`zipalign -c -P 16` 通过、APK 内唯一 `.so` 为 arm64-v8a 且 PT_LOAD p_align ≥ 0x4000。
- **AI 模型口径核对**：`docs/BOARD.md` W85/W86 两行记录 SlideSpace 建造与评委迭代的主力模型列均为 `haiku`，与 §1 第 11 行「下拉搜索 `Claude` 选 Haiku 系列条目；无合适项则自定义 `Claude Haiku 4.5`」一致；若提交人按实际终审混合模型口径改填 Sonnet/Opus 条目，字符上限与取舍见 R5。
- **边界确认**：本次复核只读取 `slidespace-xr` 仓库与 `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`，只在本 kit 仓库写入本文件、在 `_assets/vibelab/slidespace-xr/` 保留既有合规副本；未修改应用仓库任何文件、未做 git 提交、未打开或操作 Vibe Lab 表单、未上传任何文件。
