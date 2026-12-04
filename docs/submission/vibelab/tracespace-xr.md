# 临摹台 TraceSpace — Vibe Lab 新建作品提交包（网页表单逐字段）

> 用途：PICO Vibe Lab 创作者控制台「发布新作品」表单
> （`https://developer-cn.picoxr.com/vibelab/myapp/create`）的逐字段填写包，
> 同时满足 PICO Space Program 2026 与 Vibe Lab 的关联要求（同一 GitHub 仓库 + 同一作品名 + 简介首行前缀）。
> 表单字段、选项与限制以 2026-12-05 只读实测地图为准：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`
> （调查轮未点击任何提交/保存/上传按钮）。
> 本包核对日期：**2026-12-05**。所有事实来自应用仓库 `/Users/ln/Developer/Personal/tracespace-xr`
> （GitHub `https://github.com/Boulea7/tracespace-xr`，公开）与本仓既有申报稿
> `../tracespace-xr.md`（Space Program + 金陀螺全稿，2026-12-04）。
> 本文件只写在 pico-space-pro-kit-claude 文档目录与仓库外 `_assets` 暂存目录；
> **未改动 tracespace-xr 仓库任何文件**（未提交、未 push、未改素材）。
> 提交动作（PICO SSO 登录、勾选协议、填联系邮箱、点「提交审核」）由用户本人完成。
>
> **交叉评审修订（2026-12-05，PICO 审核员 + 比赛评委视角）**：用 Pillow/Python 复测全部粘贴文案字数、首行前缀、标签长度与 9 张素材尺寸/体积/SHA-256（暂存件与仓库 `store/` 源逐字节一致），复跑仓库 `tools/vibelab_check.py` 仍为 PASS 27 · WARN 0 · FAIL 0。据此：一句话简介润色为 **68/80** 字眼手交互版（§1.2）；审核备注重写为 **812/1000** 字「3 分钟核心路径」眼手优先版（§1.4）；更正海报卖点胶囊计数（实测 4 个，原写 5 个，§2）；§2 末新增「看图复审结论」，明确多窗口证据成立、眼手视觉缺口按诚实口径以文案+真机闭环处理。

---

## 0. 提交前仓库快照（2026-12-05 实测）

| 项 | 值 | 核对方式 |
| --- | --- | --- |
| 应用仓库本机路径 | `/Users/ln/Developer/Personal/tracespace-xr` | `ls` |
| GitHub 地址 | `https://github.com/Boulea7/tracespace-xr.git`（表单填不带 `.git` 的 `https://github.com/Boulea7/tracespace-xr`） | `git remote get-url origin` |
| 仓库可见性 | **公开**（表单选「公开」，无需 Deploy Key） | `vibelab.yaml` `build.repo_visibility: public`；`git ls-remote` 匿名可读 |
| 当前分支 | `main`，工作树干净（`git status --short` 无输出） | `git status` |
| 当前 Commit ID（40 位） | `06e9153d9eae0eb35f7c020028c2e452d0d4e299` | `git rev-parse HEAD` |
| 该 SHA 是否已在 GitHub | **是**：`git ls-remote origin refs/heads/main` 返回同一 SHA | 2026-12-05 实测 |
| HEAD 提交 | `06e9153` 2026-12-04 15:05 +0800「chore: remove machine-specific paths from a test fixture and store notes」；其前为 `62540e4` i18n 标签入双语表、`e9203ee` 商店物料与计数刷新 | `git log` |
| applicationId（包名） | `io.github.boulea7.tracespace`（非模板默认值；与团队其他应用不重复；**首次提交后不可改**） | `app/build.gradle.kts:12` `defaultConfig.applicationId` |
| versionName / versionCode | `0.1.0` / `1`（versionCode 由 Vibe Lab 平台覆写，表单「版本名称」只是展示字符串） | `app/build.gradle.kts:17-18`；`vibelab.yaml` `version.name` |
| 技术栈 | Android Spatial（Kotlin 2.1.20 + AGP 8.13.2 + Gradle 8.13 + PICO Spatial BOM 6.3.4 Spatial Compose；compile/target SDK 35、minSdk 32；仅 arm64-v8a；JDK21 本机构建、云端 JDK17 兼容） | `vibelab.yaml`、`app/build.gradle.kts`、`README.md` |
| 仓库自检 | `/tmp/lamp-assets-venv/bin/python -I tools/vibelab_check.py .` → **汇总 PASS 27 · WARN 0 · FAIL 0，退出码 0**（清单 Schema/长度/枚举、9 张图尺寸体积、前缀、占位扫描、AI 字段、APK 时效与 24.52 MiB 体积、zipalign -P 16、ELF 16KB 对齐、仅 arm64-v8a） | 2026-12-05 本包实跑 |
| 现成 release 产物 | `app/build/outputs/apk/release/app-release-unsigned.apk`（25,712,667 B ≈ 24.52 MiB，2026-12-05 02:25 构建；release 不挂签名配置，Vibe Lab 云端按锁定 Commit 自行 `./gradlew assembleRelease` 并统一签名，此 APK 仅本地验证用） | `ls` + checker |
| 最近测试记录（仓库文档口径） | 31 个测试类 / 222 个 JVM 用例 0 failures/errors/skipped（含 15 帧 Roborazzi 真实 Compose 截图）；Python 物料工具套件 91 tests OK；`make_icon.py --check` OK | `README.md` 构建与测试段、`vibelab.yaml` `version.notes`（2026-12-04 玻璃轮） |

> **Commit ID 口径**：下表填的是 2026-12-05 实测 SHA，且已确认 push 到 GitHub、工作树干净。
> 若正式提交当天仓库又有新提交（例如真机验收后补截图/修复、物料替换），必须重新运行
> `git -C /Users/ln/Developer/Personal/tracespace-xr rev-parse HEAD` 取最新 40 位 SHA、
> 确认已 `git push`，再替换表单与本文件中的 Commit ID；Vibe Lab 锁定的是填写的那个 Commit，
> 且版本名称在「更新版本」时必须与前序不同（如 `0.1.1`）。

---

## 1. 表单字段逐字段填写表

字数均用 `/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0 环境）按 Unicode 码点 `len()` 实测（2026-12-05）。
「粘贴文本」块内为可直接复制的最终文案；作品简介为富文本，建议整段粘贴后用编辑器工具栏把 `- ` / 数字行转为列表（若粘贴未自动转换）。

### 1.1 目标发布地区

| 字段 | 填写内容 | 规格 | 来源 |
| --- | --- | --- | --- |
| 目标发布地区 | **中国大陆地区**（页面固定、不可选） | — | CONSOLE_MAP §1.3 |

### 1.2 作品基本信息

| 表单字段 | 填写内容 | 字数/规格实测 | 来源文件 / 依据 |
| --- | --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/tracespace-xr` | URL 合法；作品发布后仓库地址不能改；一仓一应用、仓库根即 Gradle 根 | `vibelab.yaml` `build.repo_url`；`git remote get-url origin` |
| 仓库可见性 | **公开** | 选「公开」后不出现 Deploy Key 流程 | `vibelab.yaml` `build.repo_visibility: public`；`git ls-remote` 匿名可读 |
| GitHub Commit ID | `06e9153d9eae0eb35f7c020028c2e452d0d4e299` | 40 位十六进制，实测 40/40；**提交当天如有新提交需更新**（见 §0） | `git rev-parse HEAD`（2026-12-05），已与 `origin/main` 一致 |
| 技术栈 | 下拉单选 **Android Spatial** | 选项原文：Android Spatial / Unity / UE / Godot / 其他（其他可手填 ≤20 字符） | `vibelab.yaml` `build.tech_stack: android_spatial`；工程为 Gradle + PICO Spatial SDK |
| 内容类型 | 下拉单选 **应用** | 选项：应用 / 游戏 | `vibelab.yaml` `category: application`；产品是临摹/绘画工具，非游戏 |
| 特性标签 | 默认只勾 **手柄** 一项（至少 1 项已满足） | 多选；页面选项原文：体感追踪 / 手势追踪 / 视线追踪 / 表情模拟 / Avatar / 混合现实 / 混合现实捕捉 / 手柄 / 不支持上述任何特性 | `vibelab.yaml` `build.features: [controller_support]` 及注释（MR Stage 跟踪运行时尚未真机验收，冻结前不勾选 mixed_reality；gaze+pinch 由 PICO Spatial 设计组件与手柄/射线交互承载）。**是否增勾见 §4 R2 决策点** |
| 版本名称 | `0.1.0` | **5/50 字符** | `app/build.gradle.kts` `versionName`；`vibelab.yaml` `version.name` |
| 版本说明 | 见下方「版本说明（粘贴文本）」 | **671/1000 字符**（不含换行 666） | 基于 `vibelab.yaml` `version.notes`（836 字符内部 changelog）改写为面向审核/用户的编号发布说明 |
| AI IDE | 下拉选预设 **Claude Code**（不要选「其他」） | 预设项，无需自定义 | `vibelab.yaml` `build.ai_tool: "Claude Code"`；本仓 Spatial Compose / Gradle / 测试 / 物料脚本均在本机 Claude Code 工作流完成（`README.md` 构建段、提交历史） |
| 主要 AI 模型 | 自定义输入 `Claude Haiku/Opus`；或在可搜索下拉搜 `Claude` 选最接近的 Haiku/Opus 系列预设 | 自定义 **17/20 字符** | `vibelab.yaml` `build.ai_model: "Claude（Haiku 与 Opus 混合）"` 及注释（大扇出机械步骤以 Haiku 为主力、关键设计与终审由 Opus 完成）；网页自定义上限 20 字符故用短写。**真实性由用户本人确认** |
| 队友 | **留空**（选填；如用户要署名，最多 3 位、每个名字 ≤20 字符、不可重名，纯文本不绑定账号） | — | `vibelab.yaml` `teammates: []`；既有全稿按单人项目口径 |

**版本说明（粘贴文本，671 字符）：**

```text
TraceSpace 临摹台 0.1.0 首个公开版本，面向 PICO Space Pro 的离线 MR 空间临摹 / 墙绘起型投影台（Android Spatial / Spatial Compose，仅 arm64-v8a）。
1. 选图：内置 16 张原创线稿（银杏、莲花、锦鲤、传统纹样等），也可从相册 SAF（含 U 盘）、系统分享或 GazeDrop 收件目录导入自己的图片；损坏图片有明确错误提示且不替换当前参考。
2. 三点标定：在彩色透视中缓慢环顾识别纸面或墙面，用头部准星依次对准左上、右上、左下三个 L 角，支持 3 秒倒计时取点与立即取点；跨平面、距离越界、偏斜过大、姿态过期都会给出中英双语拒绝原因。也可打印 A4 300dpi 100mm 校准格辅助精确对齐。
3. 调整投影：不透明度 0–100%、大小 25–200%、旋转 ±180°（1° 步进，键盘方向键 ±1°、Shift ±5°）、五色墨线与边缘提取增强；可隐藏参考检查笔迹、一键锁定防误触、重标二次确认。
4. 双窗协同：W1 图库台（图库 / 校准页 / 设置）与 W2 独立调整控制台共享同一状态实时同步；MR 舞台把线稿按真实米制尺寸叠到纸面，标定档案原子保存、跨会话恢复，纸面移动超 1mm 或锚点失效即隐藏叠加并说明原因。
5. 体验与隐私：默认简体中文、一键切换 English；可点区域 ≥60dp，支持大字号、实底面板、减少动效；完全离线、无账号、不申请 INTERNET，仅声明 SPATIAL_DATA 用于本机平面与头姿标定。
```

### 1.3 素材物料

| 表单字段 | 填写 / 上传内容 | 字数/规格实测 | 来源 / 暂存路径 |
| --- | --- | --- | --- |
| 作品名称 | `临摹台 TraceSpace` | **14/50 字符** | `vibelab.yaml` `app.name`；与 Space Program 提交名、既有申报稿完全一致（官网作品确认弹窗须同名） |
| 一句话简介 | `PICO Space Pro 离线 MR 临摹台：眼睛注视控件高亮，捏合即可点选；三点标定把线稿按真实尺寸投到纸面，照着描红、墙绘起型。` | **68/80 字符** | 在 `vibelab.yaml` `app.slogan`（34 字符）基础上补入眼动+捏合主交互与墙绘起型；2026-12-05 交叉评审润色，把「注视→高亮→捏合」眼手序列写直白，仍 ≤80 |
| 作品简介 | 见下方「作品简介（粘贴文本）」；**第一行必须原样是 `【PICO Space Program 参赛作品】`** | **727/1000 字符**（不含换行 722）；首行前缀已脚本校验 | 基于 `vibelab.yaml` `app.description`（509 字符）扩写「在头显里怎么用」眼动+捏合路径；前缀是 Space Program 关联标识（CONSOLE_MAP §2.3/§4） |
| 内容标签 | 共 **5 个**（页面上限 5、单个 ≤10 字符）：下拉中文字典选 `教育学习`、`实用工具`（**不要选下拉里混入的 `vibelab_server_vibe_app_tag_*` 未翻译 key**）；自定义输入 `绘画临摹`、`空间投影`、`墙绘起型` | 5 个标签各 4 字符，全部 ≤10 | `教育学习` 对应 `vibelab.yaml` 已声明的官方预设键 `vibelab_server_vibe_app_tag_education`；自定义标签覆盖临摹/投影/墙绘起型核心品类 |
| 作品图标 | 上传暂存文件 `01-icon-1024x1024.jpg`（源 `store/icon-1024.jpg`） | 1024×1024 JPEG RGB，52,906 B（0.050 MiB），≤4 MB | `vibelab.yaml` `app.icon`；`tools/make_icon.py` 由 `tools/draw_icon_source.py` 原创手绘源生成：白色玻璃描图纸 + Jade `#1B6458` 圆内三角 + 三点标定圆点，无文字 |
| 宣传海报（横版，必填） | 上传暂存文件 `02-poster-2560x1440-dual-window.jpg`（源 `store/poster-2560x1440.jpg`，双窗英雄海报：赛事 pill + 「临摹台 TraceSpace」大标题 + 卖点胶囊 + W1 图库/W2 控制台双窗 + 仓库页脚） | 2560×1440 JPEG，324,716 B（0.310 MiB），≤5 MB | `vibelab.yaml` `app.landscape`；`tools/make_poster.py` 双窗合成（真实 JVM Compose 帧 contain 取景） |
| 详情页截图（必填 1–7 张） | 按顺序上传暂存 `03`→`09` 共 **7 张**（对应 `store/detail-1.jpg`…`detail-7.jpg`，叙事顺序见 §2 清单） | 均 2560×1440 JPEG，265,889–336,355 B（0.25–0.32 MiB），单张 ≤5 MB | `vibelab.yaml` `app.detail_images`（已列满 7 项）；`tools/make_mr_composite.py` + `tools/make_detail_series.py` 生成 |
| 详情页视频 | **不上传**（选填；仓库当前无 MP4/MOV/WebM，已 find 核实）。若后续录制：mp4 ≤500 MB、1080p/1440p，每个配 2560×1440 封面 ≤5 MB | — | `vibelab.yaml` `videos: []`；真机实录协议见 `store/README.md` 末尾设备里程碑与 `docs/SPEC.md` §12-I |

**作品简介（粘贴文本，727 字符；首行前缀不可删改）：**

```text
【PICO Space Program 参赛作品】
临摹台 TraceSpace 是面向 PICO Space Pro 的离线 MR 空间临摹 / 墙绘起型投影台：选一张线稿或自己的图片，用三点标定把它按真实尺寸半透明投到纸面或墙面，照着描红、起型。原生 Android Spatial（Kotlin + Spatial Compose）开发，完全离线、无账号、不申请网络权限，代码与 16 张线稿以 Apache-2.0 开源。

在头显里怎么用：戴上头显打开「临摹台」，首启有三步引导，默认选中内置银杏叶线稿。眼睛注视任意按钮或卡片，控件高亮即聚焦，此时捏合手指（或按手柄扳机、按键盘 Enter/Space）即可点击；选图、切语言、开控制台都走这条路径，手柄射线与物理键盘全程等价。点底部「开始标定」并授权空间数据后进入彩色透视舞台，缓慢环顾让系统识别纸面；屏幕中央的开口准星是头部前向射线，依次对准左上、右上、左下三个纸角，对准后捏合（或扳机 / Space）取点，也可用 3 秒倒计时自动取点。三点完成后线稿即按真实米制尺寸叠在纸上。

随后在 W2 调整控制台或舞台底部快捷行调节透明度、大小（25–200%）、旋转（±180°）、五种墨色与边缘增强；沿投影在真实纸上落笔，按 H 隐藏参考检查笔迹，按 L 锁定防止误触，按 R 重标。标定自动保存、下次进入可恢复；纸面移动超过 1 毫米、锚点丢失或三点脱离平面时，投影立即隐藏并给出中英双语引导，绝不显示错位图像。W1 图库台与 W2 控制台双窗口同屏、状态实时同步；支持中英一键切换、大字号与减少动效。仓库：https://github.com/Boulea7/tracespace-xr
```

### 1.4 其他信息

| 表单字段 | 填写内容 | 规格 | 来源 / 说明 |
| --- | --- | --- | --- |
| 联系邮箱 | **〈待用户本人填写：接收审核反馈与平台重要通知的有效邮箱，≤50 字符、邮箱格式〉** | 页面无红星但提示「请务必填写有效邮箱」 | 属用户本人信息，本包不代填、不写入仓库（CONSOLE_MAP §3）；仓库 `vibelab.yaml` 刻意不写邮箱，公开仓与商店问卷走 GitHub Issues |
| 审核备注 | 见下方「审核备注（粘贴文本）」 | **812/1000 字符**（不含换行 804；交叉评审重写为 3 分钟眼手优先路径） | 让审核员 3 分钟内走完「默认银杏→开始标定→三点取点→线稿叠加→W2 调整→纸上描红」核心闭环；写清无需电脑伴侣/网络、无测试账号、手柄/键盘降级，并如实说明物料性质 |
| 提交须知复选框 | 由用户本人勾选同意发布至 Vibe Lab，并遵守《创作者平台用户协议》《创作者平台隐私政策》 | 必勾 | 页面两个协议链接文字与 URL 互换是站点自身笔误（CONSOLE_MAP §1.3），不影响勾选；表单**没有**隐私政策 URL 输入项（应用内有中英双语 `PRIVACY.md` 与设置→关于→隐私政策页） |

**审核备注（粘贴文本，812 字符；3 分钟核心路径版）：**

```text
审核员您好，临摹台 TraceSpace 是纯头显端运行的 PICO Space Pro 离线 MR 临摹 / 墙绘起型工具（Android Spatial / Kotlin Spatial Compose，单 Application module，平台云端构建并统一签名）。无 INTERNET 权限、无账号、无需测试账号，图片与标定数据仅存本机私有目录。

3 分钟核心路径（默认值已备好，首启三步引导可跳过）：
1. 打开「临摹台」即见 W1 图库台，默认已选中「银杏叶」。眼睛注视卡片或按钮，控件高亮即聚焦，捏合手指即可选中/点击（手柄射线扣扳机、键盘 Enter/Space 完全等价）——眼手是主交互；若眼动受佩戴、瞳距或环境光影响，手柄与键盘可走完全程。
2. 点「开始标定」，在权限门同意 SPATIAL_DATA（仅用于本机平面与头姿标定；不申请相机权限、不联网）。
3. 进入彩色透视舞台，缓慢环顾让系统识别纸面；用头部开口准星依次对准左上、右上、左下三个 L 角，捏合/扳机/Space 取点，或用「倒计时取点」；角点进度 1/3→3/3，校验失败会给中英双语原因并可重新取点。
4. 三点完成，线稿按真实米制尺寸叠在纸面；点顶栏「调整窗」打开 W2 控制台，调透明度/大小(25–200%)/旋转(±180°)/五色/增强，或用舞台底部快捷行；沿投影在真实纸上描红，按 H 隐藏参考检查笔迹，L 锁定、R 重标。W1 图库与 W2 控制台双窗同屏、状态实时同步；移动纸张超 1mm 投影自动隐藏并说明原因。

物料诚实说明：详情图 1 是带常驻「示意」徽标的程序合成 MR 演示（非真机截图）；详情图 2–7 与海报内嵌帧是真实 Compose 界面的 JVM 渲染帧，与云端构建 APK 界面一致。另有 16 张原创线稿、相册/U盘/分享/GazeDrop 导入与中英一键切换，可在路径中顺带查看。
```

---

## 2. 素材清单（路径 / 尺寸 / 体积 / 看图核验）

所有规格用 `/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0）实测；仓库自检 `tools/vibelab_check.py` 对同一批文件全部 PASS 27 / WARN 0 / FAIL 0（2026-12-05 实跑）。
本批素材**本就全部合规**（尺寸精确、体积远低于上限、JPEG），无需缩放/补边/转码；合规副本已按表单上传顺序逐字节复制到仓库外暂存目录（SHA-256 前缀与源文件逐一比对一致）：

**`/Users/ln/Developer/Personal/_assets/vibelab/tracespace-xr/`**（9 个文件，文件名前缀即上传顺序与字段角色）。

| 表单位 | 仓库源路径（`/Users/ln/Developer/Personal/tracespace-xr/` 下） | 暂存路径（`/Users/ln/Developer/Personal/_assets/vibelab/tracespace-xr/` 下） | 尺寸 | 体积 | 限额 | Read 看图核验结论（2026-12-05 逐张看过） |
| --- | --- | --- | --- | --- | --- | --- |
| 作品图标 | `store/icon-1024.jpg` | `01-icon-1024x1024.jpg` | 1024×1024 JPEG RGB | 52,906 B（0.050 MiB） | 1024²，≤4 MB | 白色液态玻璃描图纸卡 + Jade 圆内三角 + 三点标定圆点，浅 Jade 径向底；无文字/emoji、无第三方 IP、无近黑大面积底、无真人/房间 |
| 宣传海报 | `store/poster-2560x1440.jpg` | `02-poster-2560x1440-dual-window.jpg` | 2560×1440 JPEG | 324,716 B（0.310 MiB） | 16:9，≤5 MB | 顶部「PICO SPACE PROGRAM • TRACESPACE」pill、「临摹台 / TraceSpace」大标题、副标题、4 个卖点胶囊（实测：三点标定 3-point / 16 原创线稿 / 中英双语 ZH/EN / 离线可用·无账号）、W1 图库+W2 控制台双窗、「图库+调整控制台双窗」胶囊、底部 github 与中英 footer 全部完整；浅米/Jade 底无黑边。W1 最右卡片被 W2 窗叠压属双窗构图的自然遮挡（非图片边界半切） |
| 详情 1 | `store/detail-1.jpg`（MR 核心合成） | `03-detail-1-mr-tracing-illustration.jpg` | 2560×1440 JPEG | 295,733 B（0.282 MiB） | 每张 ≤5 MB | 程序生成纸面 + 同源银杏线稿透视 + 三个 L 角标 + 开口准星；左上角常驻中英徽标「示意 · 合成演示，非真机截图 / Illustration · synthetic composite, not a device capture」；标题「线稿叠在纸面 · 照着描」与底部胶囊完整 |
| 详情 2 | `store/detail-2.jpg`（W1 图库中文） | `04-detail-2-library-zh.jpg` | 2560×1440 JPEG | 336,355 B（0.321 MiB） | 同上 | 「02 · 选图」+「真实应用界面 · Real Compose UI」徽标；左侧 3 张说明卡文字完整；W1 窗内银杏叶/新芽枝叶/莲花/锦鲤四卡、标签与分类、当前参考卡（62%/100%/0°/墨黑）、「开始标定」、底部第 1 步提示完整；底部 caption 完整 |
| 详情 3 | `store/detail-3.jpg`（W1 图库 English） | `05-detail-3-library-en.jpg` | 2560×1440 JPEG | 326,354 B（0.311 MiB） | 同上 | 全英文界面（Library/Calibration/Settings、Ginkgo Leaf/Sprouting Branch/Lotus/Koi、Original + Plants/Traditional pattern/Animals、Start calibration、Step 1 整句）无溢出无省略；中文默认一键 EN 的卖点卡完整；网格第二行仅浅色柔化卡顶（`soften_library_grid_peek`），非半截文字 |
| 详情 4 | `store/detail-4.jpg`（Stage 三点标定 HUD） | `06-detail-4-calibration-hud.jpg` | 2560×1440 JPEG | 314,454 B（0.300 MiB） | 同上 | HUD 卡「MR 标定舞台」说明、「三点标定中」徽标、角点 2/3、「请将准星对准纸面或墙面的右上角。」、倒计时取点/立即取点/重新取点/调整控制台/退出舞台五按钮与键位提示整段完整；右上角诚实标注「HUD 为真实 Compose 界面；透视背景为 JVM 渲染占位，非头显实拍」；底部 caption「标定中：第 2 点 · 右上角（角点 2/3）」完整 |
| 详情 5 | `store/detail-5.jpg`（W2 调整态） | `07-detail-5-console-adjust.jpg` | 2560×1440 JPEG | 265,889 B（0.254 MiB） | 同上 | 「调整控制台 / 与图库窗共享同一状态，实时同步」、标定卡角点 1/3 + 左上角提示、全宽「进入 MR 舞台」CTA、图层调整三滑块 72% / 115% / -12° 与 ± 按钮完整；窗底「线稿颜色」标签完整（色板在详情 6，属设计好的滚动叙事位，非裁切） |
| 详情 6 | `store/detail-6.jpg`（五色 / 增强） | `08-detail-6-ink-colors-enhance.jpg` | 2560×1440 JPEG | 275,406 B（0.263 MiB） | 同上 | 三滑块数值完整；五色板（墨黑/靛蓝/朱红选中带白对勾+Jade 环/青绿/纸白）、线稿增强开关与说明两句、增强强度 64%、底部「隐藏参考图 / 锁定 / 重新标定」操作行完整；底部 caption「配色与增强：朱红选中 · 增强强度 64%」完整 |
| 详情 7 | `store/detail-7.jpg`（锁定双框） | `09-detail-7-locked-dual.jpg` | 2560×1440 JPEG | 318,338 B（0.304 MiB） | 同上 | 左框：「参考图已锁定」+ 琥珀横幅「已锁定：变换控件已禁用，可隐藏参考图或解锁。」+ 变灰滑块与 72%/115%/-12°；右框：禁用态五色板/增强/64% 与底部「隐藏参考图（可用）/ 解锁（可用）/ 重新标定（置灰）」；三张三说明卡与底部 caption 完整，滚动偏移经像素几何复核无半切折缝 |

**交叉评审看图复审结论（2026-12-05，9 张逐张 Read + Python 复测）：**

- **规格真实性**：9 个暂存文件 PIL 实测格式/尺寸/体积与上表完全一致（图标 1024×1024；海报与详情 1–7 均 2560×1440 JPEG RGB；单张 0.05–0.32 MiB，远低于图标 4 MB / 其余 5 MB 上限）；暂存件与 `/Users/ln/Developer/Personal/tracespace-xr/store/` 源文件 SHA-256 全量逐一相同（逐字节副本）；仓库 `tools/vibelab_check.py` 复跑汇总仍为 **PASS 27 · WARN 0 · FAIL 0**。
- **多窗口证据：成立**。`02` 海报是 W1 图库台 + W2 调整控制台真实双窗同屏（W2 含滑块/五色板/增强/操作行）；`09` 详情 7 为锁定态左右双框；`07` 详情 5 窗内副标题明示「与图库窗共享同一状态，实时同步」，左侧说明卡第 2 条专讲双窗实时同步；作品简介与审核备注均把「W1+W2 双窗同屏」写入体验路径。
- **眼手交互证据：文字充分、画面缺失；按诚实口径不伪造，改由体验路径承载**。9 张图中没有「注视高亮 / 捏合手势」的视觉画面：`03` 详情 1 只有头部开口准星与三个 L 角（头部前向瞄准，不是眼动+手）；`06` 详情 4 的 HUD 底部键位提示逐字写明「用手柄射线点『立即取点』（或捏合 / 扳机）；……键盘：Space / Enter 取点」；`04/05/07/08/09` 为纯 Compose 界面帧；仓库 `store/screens/real-*.png` 15 帧（含首启三步引导、权限说明门、重标确认）同样无眼手示意图。因此本次**不向带「真实应用界面 · Real Compose UI」徽标的 JVM 渲染帧叠加手绘注视环/手势**——那会模糊 R3 既定的合成/实拍边界；眼手主交互改由 68 字一句话简介、作品简介第二段（「眼睛注视……控件高亮即聚焦，此时捏合手指……即可点击」）与 §1.4 审核备注第 1 步承载，审核员在真机上按备注 3 分钟内即可直接体验，且备注明确手柄+键盘可完成全部流程。
- **闭环建议（提交前若有约 15 分钟真机窗口）**：按 §4.2 R2 积极口径走「启动→注视高亮→捏合选银杏→开始标定→三点取点→线稿叠加→W2 调参→锁定→移纸失效」，补三张 2560×1440 真机截图（W1 注视高亮+捏合瞬间、W1+W2 双窗同屏、Stage 三点叠加），用 `tools/make_detail_series.py` / `make_poster.py` 重生成并替换 `03`–`09` 对应槽位（合成图必须保留「示意」徽标、不得改标实拍），随后在版本更新中增勾「视线追踪」「手势追踪」。
- **勘误**：`02` 海报左下白色卖点胶囊经裁剪放大实测为 **4 个**（三点标定 3-point / 16 原创线稿 / 中英双语 ZH/EN / 离线可用·无账号），原表「5 个卖点胶囊」计数已在上方表格更正。

补充素材（本次 Vibe Lab 表单不需要上传，留作 Space Program 规则 PDF 的 1:1 海报与后续替换）：

- `store/square-poster-1024.jpg`：1024×1024 JPEG，55,414 B（0.053 MiB），合规（含「临摹台」标题与图标）。
- `store/source/icon-source-1024.png`：1024×1024 RGBA 原创图标透明母版，96,471 B；`store/source/tracespace-ginkgo-1024.png`：1024×1024 银杏品牌源，108,393 B。
- `store/detail-mr-tracing.jpg`：2560×1440 JPEG，293,984 B，detail-1 的 MR 合成母版（纸面/纹理来源台账 `store/source/PAPER_SOURCES.md`），不直接上传。
- `store/screens/real-*.png` 共 15 张：是应用 Compose UI 经 Roborazzi + Robolectric（NATIVE Skia）的 **JVM 真实渲染帧，不是 PICO Space Pro 头显真机截图**；W1 帧 2240×1640、W2 控制台帧 1240×1440，不直接满足 2560×1440 上传规格，已由 `make_detail_series.py` / `make_poster.py` 取景合成为上表 7 张详情图与海报（整帧 contain 不裁切）。
- 全仓无 MP4/MOV/WebM，无演示视频；`docs/soak*` 报告不存在（真机 30 分钟 soak 待设备验收）。

**上传操作映射**：图标 input（`accept=".jpg,.jpeg,.png"` 单文件）选 `01-icon-1024x1024.jpg`；海报 input 选 `02-poster-2560x1440-dual-window.jpg`；详情截图 multiple input 按文件名顺序多选 `03`～`09`（若控件按选择顺序排列，逐张按 03→09 选，保证叙事顺序）；视频控件留空。

---

## 3. 与 PICO Space Program 2026 的关联（同一提交包的一部分）

- Vibe Lab 作品简介首行 `【PICO Space Program 参赛作品】` 已在本包粘贴文案与仓库 `vibelab.yaml` `app.description` 中保留并脚本校验；Space Program 作品提交表（`https://spaceprogram-cn.picoxr.com/`，`POST /api/submit`）靠**同一 GitHub 仓库链接 `https://github.com/Boulea7/tracespace-xr` + 同一作品名 `临摹台 TraceSpace`** 关联，并要求填写报名时的 11 位手机号（实时 `/api/submit/check` 匹配报名记录，匹配不到会跳报名表）。
- 时间窗：Space Program 报名与作品提交均 **2026-12-19 09:00（北京时间）截止**；2026-12-05 实测 `GET /api/submit` 返回 `open:true`。建议尽早提交 Vibe Lab——Android Spatial 类型先过云端打包校验（锁定 Commit、JDK17、`./gradlew assembleRelease`）再进人工审核，失败可看拒绝日志、回仓修复产生新 Commit 后重新提交，需要留出至少一轮返工周期。
- 赛道映射：Space Program 报名意向赛道选 **Spatial 空间应用创作（Android Kotlin Compose + Spatial SDK）**，与本工程完全对应。
- Space Program 报名弹窗所需组长真实姓名、团队人数（1–4 含组长）、开发者/团队名称、11 位手机号、微信、联系邮箱等均为用户本人信息，不在本包范围；既有全稿 `../tracespace-xr.md` 第一部分已备好 98 字创意简介与 499 字作品介绍、8 步操作说明与路演三句话。
- 「当前账号是否已报名 Space Program」站点无登录态可查，需用户用报名手机号自查；Vibe Lab 账号已登录（2026-12-05 实测默认 Ego 实例 TaskSpace 2），但报名与 Vibe Lab 是两套体系。

---

## 4. 待用户本人补的项与风险项

### 4.1 必须由用户填写 / 确认

1. **联系邮箱**（Vibe Lab「其他信息」）：填入本人有效邮箱（≤50 字符），接收审核反馈与平台重要通知。
2. **提交当天 Commit ID 复核**：若 `tracespace-xr` 在 2026-12-05 之后有新提交（真机验收修复、真机截图替换物料、i18n 调整等），重新取 `git rev-parse HEAD`、确认已 push，替换表单与本文件 §0/§1.2 的 `06e9153d…e299`；并保证 Vibe Lab 锁定 Commit、云端构建 Commit、截止前最后有效提交三者一致。
3. **AI 字段真实性确认**：AI IDE = Claude Code、主要 AI 模型 = `Claude Haiku/Opus`（或下拉中最接近的 Claude 预设）需用户按实际生产工具链确认；若 Codex CLI / Antigravity 等对本仓库有实质性代码参与，按页面单选口径改选最主要的 AI IDE 与模型（AI IDE 预设含 Codex CLI、Antigravity CLI）。
4. **特性标签勾选决策（R2）**：默认按仓库 `vibelab.yaml` 只勾「手柄」；是否增勾眼动/手势/混合现实标签由用户按真机验收结果决定。
5. **队友**：如需署名，填 1–3 个名字（每个 ≤20 字符、不可重名）；否则留空。
6. **两处协议勾选与最终「提交审核」点击**：Vibe Lab《创作者平台用户协议》《隐私政策》必勾；Space Program 报名/提交的条款勾选与手机号由用户本人完成。PICO SSO 登录、验证码、若提交时强制实名/开发者认证均由用户操作。
7. **Space Program 侧**：用报名手机号在 `spaceprogram-cn.picoxr.com` 完成作品确认（仓库链接与作品名与本包一致、「是否均已提交 Vibe Lab」选是）；若尚未报名，先完成报名（组长姓名/手机/微信/邮箱/团队名/人数/赛道）。

### 4.2 风险与注意事项

- **R1 包名与云端构建硬要求（低风险，已自检）**：`io.github.boulea7.tracespace` 不是模板默认值、与团队其他应用（`io.github.boulea7.focusspace` 等）不重复，首次提交后不可改。工程仅一个 Application module、根目录即 Gradle 根、release 不配置签名（云端统一签名，keystore 不入库）、Gradle wrapper 8.13 / AGP 8.13.2 / compileSdk 35 / minSdk 32 / JDK17 兼容、依赖仅公开 Maven（PICO Spatial SDK 来自 `artifact.bytedance.com/repository/Volcengine`）、不提交 `local.properties` 与密钥、构建不调用 Node；仓内 `tools/vibelab_check.py` 2026-12-05 实跑 **PASS 27 · WARN 0 · FAIL 0**，本地 release APK 24.52 MiB、arm64-v8a、zipalign -P 16 与 16 KB ELF 对齐通过。云端环境差异（依赖拉取、SDK 协议）仍可能报错，按 R6 回路处理。
- **R2 特性标签口径与真机验证缺口（最重要的内容口径风险）**：本包默认只勾 **手柄**，与仓库 `vibelab.yaml` `build.features` 的锁定口径、既有全稿 §5 一致。原因：MR `TracePaperStage` 的 PlaneTracking 订阅、50 ms 头姿循环、三点标定端到端、打印 100 mm 校准格精度（目标误差 ≤3 mm / 偏差 ≤5 mm）、裸手全流程、W2 开关 30 次与 30 分钟 soak 截至 2026-12-05 **尚未在 PICO Space Pro 真机执行**（`README.md` 两条设备里程碑复选框未勾选）；已完成的是运行时接线、31 类 222 JVM 用例、Roborazzi 帧回归、JDK21 离线 release 构建与官方 checker。眼动悬停+捏合是 PICO Spatial 设计组件承载的平台标准输入链（应用内双语提示逐字写明「捏合 / 扳机」，`SpatialHapticFeedback.commitPinch()` 只在捏合提交时触发），W1/W2 平面窗口的注视高亮在真机上预期可用，但团队铁律是「只声明真机已验证且有降级路径的能力」。两个可选口径：
  - 保守（本包默认，推荐在来不及真机验收时使用）：只勾「手柄」；文案中眼动+捏合作为平台标准交互如实描述（审核员在真机上自然会用），且 §1.4 审核备注的 3 分钟路径已把「眼手优先 + 手柄/键盘全程降级」写清，不影响审核体验；真机矩阵通过后在「版本更新/信息修改」中补勾「视线追踪」「手势追踪」，Stage 跟踪验收通过后再补「混合现实」。
  - 积极（提交前若能在 Space Pro 上花约 15 分钟冒烟）：按 `store/README.md` 设备里程碑走一遍「启动→注视高亮→捏合选银杏→开始标定→三点取点→线稿叠加→W2 调参→锁定→移纸失效提示」，确认眼动捏合与 Stage 标定可用后，勾 **视线追踪 + 手势追踪 + 手柄**；「混合现实」标签建议等精度/soak 验收后再勾。
- **R3 物料非真机截图（已如实标注，合规）**：`detail-1` 是程序合成 MR 示意图且常驻「示意 / Illustration · synthetic composite, not a device capture」徽标；`detail-2..7` 与海报内嵌帧是 Roborazzi/Robolectric 在 JVM 渲染的**真实 Compose 界面树**（带「真实应用界面 · Real Compose UI」徽标，detail-4 另注透视背景为 JVM 占位），与云端构建 APK 的界面一致，但不是头显实拍。全套图片已逐张 Read 目检：无旧 IP 文字/形象、无近黑大面积底、无图片边界半截文字、无真实房间或他人隐私画面。若截止前完成真机 2560×1440 截图（MR hook/选图/A4 校准页/三点标定/双窗），可用 `tools/make_detail_series.py` / `make_poster.py` 重生成并替换暂存件后再上传；替换时合成图必须保留「示意」徽标，不得改标实拍。
- **R4 构图与滚动位的视觉歧义（低风险）**：海报为 W1+W2 双窗叠压合成，W1 最右库卡被 W2 窗自然遮挡；detail-5 窗底停在「线稿颜色」标签（色板在 detail-6）；detail-3 网格第二行为柔化的浅色卡顶。均为脚本按像素几何定稿的叙事构图，不是上传图裁切缺陷；若上传时想零歧义，可把 detail 顺序微调或用 `store/screens/` 母版重出，但建议保持 7 张叙事完整。
- **R5 表单与文档的小不一致（以 2026-12-05 实测页面为准）**：内容标签页面文案上限 5 个（官方发布指南写 10），本包按 5 个准备；队友名字页面上限 20 字符（旧技能文档记网页 ≤10），留空不受影响；作品图标页面必填且接受 jpg/png（旧文档写选填仅 jpg），本包 JPG 合规；AI 模型自定义上限 20 字符，故用 `Claude Haiku/Opus` 短写；AI IDE 直接选预设 `Claude Code` 无自定义长度问题；协议链接文字与 URL 互换是站点笔误。
- **R6 审核/构建失败回路**：Android Spatial 提交后先云端打包校验。若失败，作品详情页可看「拒绝原因」与构建日志；回到仓库修复 → 新 Commit → push → 表单填新 SHA 并把版本名称改为不同值（如 `0.1.1`）→ 重新提交。自动化审核通过后才进入人工审核；Space Program 截止 12-19 09:00，建议 12-15 前完成首次 Vibe Lab 提交以留返工窗口。
- **R7 合规与 IP**：全套文案与素材无第三方 IP 名称/形象（无 Kiroshi、ctOS、三体/智子/面壁者、Night City/2077、Hogwarts 等；已脚本扫描四个粘贴文本）；16 张线稿（银杏、新芽枝叶、莲花、锦鲤等）与图标/海报均为项目原创脚本/Canvas/Pillow 生成，Apache-2.0；标定内核 MIT 参考快照已入库 `third_party/tracing-kernel/` 并在 `THIRD_PARTY_NOTICES.md` 登记；提示音代码合成 CC0、海报字体 Noto Sans SC 为 SIL OFL；无真实房间、肖像或隐私画面；参赛条款要求第三方素材授权已在 `ASSET_CREDITS.md` / `THIRD_PARTY_NOTICES.md` / `store/source/PAPER_SOURCES.md` 列明来源。
- **R8 流程边界**：不要把联系邮箱/手机号/姓名写进仓库或本文件；不要在 tracespace-xr 仓库内改文件、提交或 push（本包只在 pico-space-pro-kit-claude 文档目录与 `_assets` 暂存目录落盘；当前 HEAD 已推送，无需为提交包再 push）；不要代点提交、不要配置 Deploy Key（公开仓不需要）；不要把 `detail-1` 合成图当作真机截图向审核员/赛事方陈述。

---

## 5. 建议的填写顺序（给执行上传的人/Agent）

1. 浏览器打开 `https://developer-cn.picoxr.com/vibelab/myapp/create`（用户已登录 PICO SSO 的默认 Ego 实例 TaskSpace 2 可复用；若用新 Ego 实例需用户登录）。
2. 填 GitHub 地址 `https://github.com/Boulea7/tracespace-xr` → 等「仓库可见性」出现 → 选「公开」→ 填 40 位 Commit ID `06e9153d9eae0eb35f7c020028c2e452d0d4e299`（先按 §0 SHA，提交当天复核）。
3. 技术栈选 **Android Spatial**；内容类型选 **应用**；特性标签按 R2 决策勾（默认仅 **手柄**）；版本名称 `0.1.0`；粘贴 §1.2 版本说明。
4. AI IDE 选 **Claude Code**；主要 AI 模型搜索/自定义 `Claude Haiku/Opus`；队友留空。
5. 作品名称 `临摹台 TraceSpace`；一句话简介粘贴 68 字交叉评审润色版（眼手交互更直白）；作品简介粘贴 727 字版本（确认首行前缀）；内容标签选 `教育学习`、`实用工具` + 自定义 `绘画临摹`、`空间投影`、`墙绘起型`。
6. 上传图标 `01`、海报 `02`、详情图 `03`–`09`（路径见 §2 暂存目录）；视频跳过。
7. 填联系邮箱（用户本人）；粘贴 §1.4 审核备注；勾选两个协议复选框。
8. 全页对照本文件 §1 逐项复核字数与选项；可先「保存草稿」由用户检查，再**由用户本人点「提交审核」**。
9. 提交后到 `spaceprogram-cn.picoxr.com` 用报名手机号完成作品确认（仓库链接 `https://github.com/Boulea7/tracespace-xr`、作品名 `临摹台 TraceSpace`、「是否均已提交 Vibe Lab」选是）；保存提交回执。
10. 若云端打包失败，按 R6 取日志修复并出新 Commit；若完成真机验收，按 R2/R3 补标签与真机截图后走「版本更新/信息修改」。

---

## 附：本包引用的关键文件

- 表单实测地图：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05，含截图索引与表单源码快照）
- 应用清单与文案源：`/Users/ln/Developer/Personal/tracespace-xr/vibelab.yaml`
- 应用说明与交互/构建事实：`/Users/ln/Developer/Personal/tracespace-xr/README.md`
- 物料台账与再生命令：`/Users/ln/Developer/Personal/tracespace-xr/store/README.md`、`store/source/PAPER_SOURCES.md`、`ASSET_CREDITS.md`、`THIRD_PARTY_NOTICES.md`、`PRIVACY.md`
- 工程配置与权限：`/Users/ln/Developer/Personal/tracespace-xr/app/build.gradle.kts`、`app/src/main/AndroidManifest.xml`、`gradle/libs.versions.toml`、`gradle/wrapper/gradle-wrapper.properties`
- 交互文案与输入键位：`app/src/main/kotlin/io/github/boulea7/tracespace/i18n/TraceCopy.kt`（`STAGE_MARK_HINT` 等）、`spatial/SpatialHapticFeedback.kt`、`ui/stage/PaperStageScreen.kt`、`ui/console/ConsoleWindow.kt`
- 规则与自检：`/Users/ln/Developer/Personal/tracespace-xr/docs/VIBELAB_RULES.md`、`docs/SPEC.md`、`docs/RUNTIME_WIRING.md`、`tools/vibelab_check.py`、`tools/vibelab_rules.json`
- 既有全稿：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/tracespace-xr.md`
- 合规暂存素材：`/Users/ln/Developer/Personal/_assets/vibelab/tracespace-xr/`（`01`–`09` 共 9 个文件，与仓库 `store/` 源文件逐字节一致）
