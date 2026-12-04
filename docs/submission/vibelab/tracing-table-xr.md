# 描图台 Tracing Table — Vibe Lab 新建作品字段包（PICO Space Program 2026 关联提交）

> 用途：PICO Vibe Lab「发布新作品」表单（`https://developer-cn.picoxr.com/vibelab/myapp/create`）逐字段填写底稿 + 素材上传清单。本文件只备料，**未打开表单填写、未上传、未点任何提交/保存按钮**；表单实测地图见 `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05 只读实测）。
> 备料日期：2026-12-05（CST）。产品事实全部来自应用仓库 `/Users/ln/Developer/Personal/tracing-table-xr`（GitHub <https://github.com/Boulea7/tracing-table-xr>，`gh repo view` 核实 `visibility=PUBLIC`、默认分支 `main`），本轮只读核对，**未修改应用仓库任何文件**。
> 同作品的完整赛事申报稿（含 Space Program 官网报名、金陀螺奖、路演、差别分析）在 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/tracing-table-xr.md`，本文件是其 Vibe Lab 网页表单专用的字段级执行包，两者口径一致；如冲突以本文件的表单限制（2026-12-05 实测）为准。
> 诚实口径不变：真机三点标定精度、第二窗口同屏、凝视+捏合手感、30 分钟浸泡尚未由所有者戴 PICO Space Pro 验收；所有运行效果陈述区分「代码/测试/CI 已验证」与「待真机核对」。

---

## 0. 提交锁定信息（先冻结，再填表）

| 项 | 值 | 本轮实测（2026-12-05 02:41 CST） |
| --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/tracing-table-xr` | `git remote get-url origin`；`gh repo view` 核实 PUBLIC；**作品发布后仓库地址不能改** |
| 仓库可见性 | **公开**（表单选「公开」，无需 Deploy Key） | `gh repo view --json visibility` → `PUBLIC` |
| GitHub Commit ID（40 位） | `86f5061c96bb61d6fc89a9aaade5aaa2ea94ed0b` | `git rev-parse HEAD`；`git ls-remote origin refs/heads/main` 返回同一 SHA；`git status --short` 干净 |
| Commit 冻结提示 | **【提交当天必须重新取 SHA】**：在仓库根执行 `git rev-parse HEAD`，若期间有新提交（例如清理 `vibelab.yaml` 里「未 push」的过时注释），先推送、重跑检查器与 CI，再把新 40 位 SHA 填入表单；平台云端构建锁定该 commit | 旧申报稿记录的 `6ea99bb28a51880a77f5bd21aff8faca2c2f8892` 已过时（其后有 CI 修复与两个 docs 提交），勿再使用 |
| 包名 applicationId | `dev.spacepro.tracing` | `app/build.gradle.kts:12`；非模板默认值；**首次提交后不可改**（改了即另一个应用），本包名可直接定稿 |
| 版本名称 versionName | `0.1.2`（versionCode 3，平台覆写 versionCode，无需关心） | `app/build.gradle.kts:16-17` |
| 工程形态 | 仓库根即 Gradle 工程根，唯一 Application module，仅 `arm64-v8a` | `settings.gradle.kts`、`app/build.gradle.kts` |
| 目标发布地区 | 中国大陆地区（表单固定，不可选） | CONSOLE_MAP §1.3 |
| 关键截止 | Vibe Lab 审核与 Space Program 作品提交均以 **2026-12-19 09:00（北京时间）** 截止；金陀螺奖报名 **2026-12-06** 截止（另一条微信表单线，见旧稿第二节） | CONSOLE_MAP §2.1 |

---

## 1. 表单字段对照表（按页面顺序）

字数均用 `/tmp/lamp-assets-venv/bin/python -I` 以 Python `len()` 统计（表单 maxlength 按字符计；本稿所有文案均在 BMP 内，与浏览器 JS `string.length` 一致）。

### 1.1 目标发布地区

| 字段 | 填写值 | 规格 | 来源 |
| --- | --- | --- | --- |
| 目标发布地区 | 中国大陆地区 | 固定项，只显示不可选 | CONSOLE_MAP §1.3 |

### 1.2 作品基本信息

| # | 字段（必填） | 推荐填写 / 选择 | 字数·规格自检 | 来源文件 / 依据 |
| --- | --- | --- | --- | --- |
| 1 | GitHub 仓库地址* | `https://github.com/Boulea7/tracing-table-xr` | URL 合法 `https://github.com/{user}/{repo}` | `vibelab.yaml` `build.repo_url`；`git remote`；README 第 114 行 |
| 2 | 仓库可见性* | 选「公开」 | 输入合法地址后出现；公开无需 Deploy Key | `vibelab.yaml` `build.repo_visibility: public`；`gh` 核实 |
| 3 | GitHub Commit ID* | `86f5061c96bb61d6fc89a9aaade5aaa2ea94ed0b`（**提交当天刷新**，见 §0） | 40 位十六进制 ✓ | `git rev-parse HEAD`；`git ls-remote` 一致 |
| 4 | 技术栈*（单选） | **Android Spatial** | 页面选项：Android Spatial / Unity / UE / Godot / 其他 | `vibelab.yaml` `build.tech_stack: android_spatial`；Kotlin + PICO Spatial BOM 6.3.4 |
| 5 | 内容类型*（单选） | **应用** | 选项：应用 / 游戏 | `vibelab.yaml` `app.category: application`；工具类描图应用，非游戏 |
| 6 | 特性标签*（多选，至少 1 项） | 首提默认勾 **「手柄」**；「混合现实」等增勾决策见 §6 风险 R4 | 页面选项 9 个：体感追踪 / 手势追踪 / 视线追踪 / 表情模拟 / Avatar / 混合现实 / 混合现实捕捉 / 手柄 / 不支持上述任何特性 | `vibelab.yaml` `build.features: [controller_support]` 及注释口径；`docs/SPEC.md:36,75`；`docs/ROADSHOW.md` Q7 |
| 7 | 版本名称* | `0.1.2` | `len=5` ≤50；与 `build.gradle.kts` versionName 一致；首次提交无历史版本 | `app/build.gradle.kts:17`；`vibelab.yaml` `version.name` |
| 8 | 版本说明* | 粘贴 §2.2 整块（0.1.2 更新说明） | **`len=944`（含 4 个换行；纯文本 940；汉字 287）≤1000** ✓ | `vibelab.yaml` `version.notes`（逐字） |
| 9 | AI IDE*（单选） | 选预设 **`Claude Code`**（不要选「其他」） | 选项含 Claude Code / Codex CLI / Cursor / Trae CLI / GitHub Copilot / OpenCode V2 / CodeBuddy Code / Qoder CLI / Antigravity CLI / Grok CLI / 其他 | `vibelab.yaml` `build.ai_tool: "Claude Code"`；本作品示例开发与独立仓打包均在 Claude Code 工作流完成；本任务环境亦为 Claude Code |
| 10 | 主要 AI 模型*（可搜索单选 + 自定义 ≤20 字） | 自定义填 **`Claude Haiku/Sonnet`** | **`len=19` ≤20** ✓ | 实际生产链路：Haiku 承担大规模扇出与机械步骤，Sonnet/Opus 用于关键设计、构建与审查（`vibelab.yaml` `build.ai_model` 注释；团队记忆口径）。若下拉搜索到官方 Claude 条目（如 Claude Sonnet 4.5，17 字符；Claude Haiku 4.5，16 字符），选最接近的预设亦可；`Claude Haiku/Sonnet/Opus` 为 24 字超限，不可用 |
| 11 | 队友（选填，最多 3 人，每人 ≤20 字，不绑定账号） | **留空**（单人开发，Copyright (c) 2026 Boulea7） | — | `vibelab.yaml` `build.teammates: []`；`LICENSE`。若所有者要列队友姓名，由本人填写 |

### 1.3 素材物料

| # | 字段（必填） | 推荐内容 / 文件 | 字数·规格自检 | 来源 / 核验 |
| --- | --- | --- | --- | --- |
| 12 | 作品名称* | `描图台 Tracing Table` | **`len=17`（汉字 3 + 英文 13 + 空格 1）≤50** ✓；须与 Space Program 官网作品提交名**完全一致** | `vibelab.yaml` `app.name`；`strings.xml` 中/英文 app_name |
| 13 | 一句话简介* | `把参考图叠到真实纸面：三点标定、调透明度大小旋转，照着描线。` | **`len=30`（汉字 26）≤80** ✓。交叉评审判定：准确、具体、直接点出空间标定与描图闭环，作为全材料主 slogan 保留（与 `vibelab.yaml` `app.slogan`、`docs/store-kit/listing/tracing-table-xr.md`、旧申报稿同句）。可选节奏润色版（`len=38`，汉字 32）：`把参考图叠到真实纸面：三点标定对准纸角，透明度、大小、旋转随心调，照着描线。`——若所有者选用，需同步 yaml 与各稿口径 | `vibelab.yaml` `app.slogan`（主句锁定；润色版仅备选） |
| 14 | 作品简介*（富文本，≤1000 字符，支持 Markdown 子集） | 粘贴 §2.1 整块；**首行必须是 `【PICO Space Program 参赛作品】`** | **`len=846`（含 7 个换行；纯文本 839；汉字 381）≤1000** ✓；首行经脚本断言等于前缀行；检查器「参赛简介首行前缀」PASS | 底稿为 `vibelab.yaml` `app.description`；本轮交叉评审把选图条「内置原创银杏线稿与 100×100 毫米打印校准图」精修为「内置原创银杏线稿（900×900 校准位图，矢量源可按 100×100 毫米打印成标定纸）」，消除与 §2.2「900×900 校准位图」的口径差（+20 字符）；前缀是 Space Program 把 Vibe Lab 作品与参赛提交关联的官方要求（CONSOLE_MAP §2.3/§4）。**若采纳本精修，需回同步 `vibelab.yaml` 与旧稿** |
| 15 | 内容标签*（最多 5 个，单个 ≤10 字；页面字典 + 自定义） | 按此顺序添加 5 个：**`实用工具`**（下拉字典中文项）、**`描图`**、**`线稿`**、**`绘画`**、**`手工`** | 个数=5 ✓；各标签长度 4/2/2/2/2，均 ≤10 ✓ | 页面字典含「实用工具」（CONSOLE_MAP §1.3）；自定义标签口径见 `vibelab.yaml` 注释。**避坑**：下拉里混入 4 个未翻译 i18n key（`vibelab_server_vibe_app_tag_*`），不要选；页面上限以实测 5 个为准（官方文档写 10，不一致）。备选：把 `手工` 换成 `参考图`（3 字） |
| 16 | 作品图标*（jpg/jpeg/png，1:1，1024×1024，≤4MB） | 上传暂存副本 `/Users/ln/Developer/Personal/_assets/vibelab/tracing-table-xr/01-icon-1024x1024.png`（与仓库 `store/icon-1024.png` 字节一致） | PIL 实测 PNG 1024×1024，577,812 B（0.551 MiB）≤4 MiB ✓ | `store/icon-1024.png`；检查器 PASS；已逐张 Read 目视（见 §3） |
| 17 | 宣传海报*（仅横版 16:9，2560×1440，jpg/jpeg/png，≤5MB） | `/Users/ln/Developer/Personal/_assets/vibelab/tracing-table-xr/02-poster-2560x1440.jpg`（= `store/poster-2560x1440.jpg`） | PIL 实测 JPEG 2560×1440，166,366 B（0.159 MiB）≤5 MiB ✓ | `store/poster-2560x1440.jpg`；检查器 PASS |
| 18 | 详情页视频（选填，最多 3 组；mp4 ≤500MB、1080p/1440p，每个配 2560×1440 封面 ≤5MB） | **不填**。仓库当前无任何 mp4/mov/webm（已 `find` 核实）；真机录屏就绪后可补 | — | `vibelab.yaml` `videos: []`；补拍分镜见旧稿 §15 与 `docs/ROADSHOW.md` §1 |
| 19 | 详情页截图*（1–7 张，16:9 2560×1440，jpg/jpeg/png，单张 ≤5MB；多文件 input） | 按 §3.1 推荐叙事顺序上传 **5 张**暂存副本 `03-detail-1..5-*.jpg`（详情 1–4 与 `store/detail-1..4.jpg` 字节一致；详情 5 为页脚修正重导出件，路径不变，见 §3.1/§3.2） | 均 2560×1440 JPEG，单张 0.19–0.22 MiB，全部 ≤5 MiB ✓；数量 5 在 1–7 区间 ✓ | `store/detail-1.jpg`～`detail-5.jpg`；检查器 5 张全 PASS（检查器针对仓库源；网页上传用暂存件） |

### 1.4 其他信息与提交须知

| # | 字段 | 填写值 | 规格 | 来源 / 说明 |
| --- | --- | --- | --- | --- |
| 20 | 联系邮箱（无红色星号，但提示「请务必填写有效邮箱，作品反馈与平台重要通知均通过该邮箱送达」，≤50 字符邮箱格式） | **留空，由用户本人填写**（用户本人邮箱；本包与仓库材料不含任何邮箱） | — | 任务明确要求留空；`vibelab.yaml` 注释亦说明联系方式走 GitHub Issues 与发行方商店字段。**这是提交前唯一必须由用户补的文本字段** |
| 21 | 审核备注（选填，≤1000 字，写给审核员） | 粘贴 §2.3 网页版（**727 字符，含 2 个换行、汉字 504**；按 3 分钟体验重写：每角一次「对准→倒计时取点」的重复流程、各步秒数预算、无需电脑伴侣/网络、无测试账号、头姿准星非眼动、手柄/凝视捏合口径、W2 同步、素材性质、CI 状态） | **`len=727` ≤1000** ✓ | 本包据 `vibelab.yaml` `review_notes`（851 字 CLI 底稿，见 §2.4）改写为表单审核员视角；本轮交叉评审修正了旧版「点一次倒计时、3 秒内依次取三角」的歧义（实际每个角各一次 3 秒倒计时，见 `docs/ROADSHOW.md` 节拍 1） |
| 22 | 协议勾选 | 提交前由**用户本人**勾选「同意发布至 Vibe Lab，并遵守《创作者平台用户协议》和《创作者平台隐私政策》」 | 必勾 | CONSOLE_MAP §1.3；两处勾选属本人确认，代理不代勾、不代提交 |

> 表单**没有**隐私政策 URL 输入字段（不需要创作者提供隐私链接，勾选平台协议即可）；仓库 `PRIVACY.md`（中英全文）已与 Manifest 权限和代码行为一致，供审核与后续国区商店字段使用。

---

## 2. 可直接粘贴的长文案（字数已用 Python 复核）

### 2.1 作品简介（字段 14；整段复制，含首行前缀；846 字符）

```text
【PICO Space Program 参赛作品】
描图台 Tracing Table 是面向 PICO Space Pro 的开源空间描图工具（Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose，MIT 许可）：把自己的参考图叠在真实纸张、画板或墙面上，调好透明度、大小与旋转，照着描线，随时隐藏图层查看笔迹。
- 选图：内置原创银杏线稿（900×900 校准位图，矢量源可按 100×100 毫米打印成标定纸）；经 Android 系统文件选择器打开本机图片或 U 盘图片，也支持其他应用的「打开方式 / 分享」送入；图片只在头显本机解码，长边最多 2048 像素。
- 三点标定：授予 PICO 空间数据权限后进入彩色透视 Stage，开口双色刻线准星对准纸角，3 秒倒计时依次记录左上、右上、左下三个同平面角点，按米制建立纸面坐标系；两条边允许 2 厘米至 3 米。
- 描图调节：透明度、大小 25%–200%、旋转 ±180°（1° 步进且保持原比例）、一键隐藏/恢复参考图与重置标定；头姿超过 300 毫秒未更新、锚点移除、边界不再覆盖或基准变动超过 1 毫米时自动撤销过期叠加。
- 已验证：JDK 21 离线构建 testDebugUnitTest 与 assembleDebug/assembleRelease 通过；6 个 JVM 测试类 27 个用例全部通过；选图窗口与准星画面为 Android 离屏渲染。真实纸面对齐精度、漂移、第二窗口真机同屏与佩戴辨识距离仍需 PICO Space Pro 真机复验。
- 隐私：Manifest 仅声明 com.picovr.permission.SPATIAL_DATA，无 INTERNET、相机、麦克风或存储权限，无账号、无统计 SDK、无网络请求；详见仓库 PRIVACY.md。
仓库：https://github.com/Boulea7/tracing-table-xr
```

### 2.2 版本说明（字段 8；整段复制；944 字符）

```text
描图台 Tracing Table 0.1.2（PICO Space Program 参赛版，首个独立开源仓库版本）：
- 选图：内置原创银杏线稿与 900×900 校准位图；SAF 选择器打开本机/U 盘图片，ImageDecoder 本机解码、sRGB、长边≤2048；支持 ACTION_VIEW/SEND 分享；持久读授权可恢复上次文档，U 盘接回可「重新读取」，换图或切样例释放旧授权。
- 标定：PICO Spatial SDK 6.3.4 PlaneTrackingManager 平面三角形 + HMDTrackingProvider 头姿；开口双色准星（8 mm 方框、中心留空可见纸角）；3 秒倒计时取左上/右上/左下，边距 2 cm–3 m，含同平面、直角、共线校验与中文引导；头姿 300 ms 超时、锚点移除、边界不覆盖或基准移动 1 mm 即清除叠加。
- 调节与多窗口：透明度（滑块数值为透明程度 0–100%）、大小 25%–200%、旋转 ±180° 1° 步进且保比例；隐藏/恢复、重置；参考图经透明 AttachmentPanel 固定到标定矩形。除主选图窗 MainPlanarWindow（680×480 dp）与 TracePaperStage Mixed 舞台（参考图/HUD/准星三个 AttachmentPanel）外，新增第二 Planar 窗口 trace_calibration_console（440×640 dp），与 Stage HUD 共享 TraceSession，进度/边长实时显示、滑块双向同步；W2 真机待验。
- 工程：Kotlin + Spatial Compose，SDK 35，仅 arm64-v8a，useLegacyPackaging=false；27 个 JVM 测试（6 类：几何 9、准星 3、场景 2、倒计时 5、浸泡 3、状态窗 5）0 失败，另有 3 个 androidTest 待设备运行；MIT 许可，Geometry.kt 逐字 vendored 并附 THIRD_PARTY_NOTICES；文档 docs/SPEC.md、ROADSHOW.md、SOAK_CHECKLIST.md。
```

### 2.3 审核备注（字段 21；网页表单推荐版，727 字符 / 汉字 504；2026-12-05 交叉评审按 3 分钟体验重写）

```text
审核员您好：本作品是纯头显端应用，无需电脑伴侣、无需网络（APK 未声明 INTERNET 权限、无任何网络代码），无账号、无测试账号，在 PICO Space Pro 安装即可体验。建议准备均匀光照房间、一张普通白纸和铅笔；核心闭环约 3 分钟。
体验路径：1）启动后在选图窗查看内置原创银杏线稿，点「选择图片」经系统文件选择器选一张无个人信息的图片，确认预览与文件名（约 20 秒）；2）点「标定纸面」，可先拒绝空间数据权限，确认仍能选图且出现补开权限引导，再允许权限（约 20 秒）；3）进入彩色透视后把纸放稳，中央开口双色准星跟随头部朝向、中心留空可见纸角（头姿取点，不是眼动）。对左上、右上、左下三个角依次重复：转头把准星对准该纸角并保持，点「倒计时取点」，3-2-1 倒计时结束自动记录该角，HUD 随即进入下一角；三点完成后参考图按真实米制尺寸落到纸面（约 90 秒；若提示几何不合法，按中文提示重试，已取角不丢失）；4）用手柄射线加扳机，或用系统凝视高亮后捏合，操作透明度、大小、旋转滑块与按钮，点「隐藏参考图」查看纸上笔迹（约 40 秒）；5）点「校准状态窗」打开第二个窗口，核对三点进度与标定厘米尺寸，在该窗与舞台控制台各拖一次同一滑块确认双向同步，并反复开关窗口（约 30 秒）；6）退出重进核对图片引用。
真实纸面精度与第二窗口真机同屏建议按仓库 docs/SOAK_CHECKLIST.md 复验；详情图第 5 张是合成纸底上的准星真实渲染对比，图内已标注合成样例，不是真机截图。本机 JDK21 离线构建与 27 个 JVM 测试全部通过，GitHub CI 最新运行的 Android 测试与 release 构建均为绿色。
```

输入口径依据（供填写人理解，不粘贴）：应用所有可点元素都是 PICO Spatial Compose `Button`/`Slider` 标准控件，无自定义手势拦截；在 PICO 宿主中，手柄射线+扳机与系统的凝视高亮+捏合走同一 `onClick`/`onValueChange` 回调（`docs/SPEC.md` §3「输入模态说明」、`docs/ROADSHOW.md` Q7）。取角准星是**头部前向射线**与 PICO 平面命中点，由 `HMDTrackingProvider` 头姿驱动，不是眼动视线；应用未声明眼动/手势专属权限或 API。真机手感尚未验收，故备注中用「用……操作」描述系统路径，不承诺眼动取点。

### 2.4 附：`vibelab.yaml` 原始 review_notes（851 字符，pico-release-cli 路线底稿；网页表单用 §2.3 即可）

```text
本地验证（JDK 21 Temurin + Android SDK 35 + Gradle 8.13，--offline）：./gradlew testDebugUnitTest assembleDebug 与 assembleRelease 均 BUILD SUCCESSFUL；6 个 JVM 测试类共 27 个用例 0 失败 0 跳过；app-debug.apk 约 30.0 MiB、app-release-unsigned.apk 约 23.7 MiB（工程无签名配置，release 产物未签名，由仓库外脚本后续签名）；aapt2 核验 APK 权限仅 com.picovr.permission.SPATIAL_DATA 与自动生成的 DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION；vibelab_check.py 自检 FAIL 0。审核路径（PICO Space Pro、均匀光照平坦表面、普通纸与铅笔）：1) 启动在选图窗口查看内置银杏线稿，经系统文件选择器选一张无个人信息的图片确认预览与文件名，并测系统打开/分享入口；2) 点「标定纸面」先拒绝空间数据权限，确认仍可选图且出现补开权限引导，再在本人授权设备允许；3) 纸放稳后按倒计时依次对准左上、右上、左下，确认透视中出现参考图；4) 调节透明度、大小、旋转，隐藏再恢复，用浅纸与深纸检查空心准星能否看清纸角与笔迹；5) 退出重进核对图片引用；6) 点「校准状态窗」打开第二个 WindowContainer（trace_calibration_console），核对三点进度与标定厘米文案，在 W2 与 Stage HUD 各操作一次同一滑块确认同步，并反复开关 W2。真实平面跟踪精度、漂移、W2 真机同屏与佩戴时可辨识距离需用最终签名包和实体纸按 docs/SOAK_CHECKLIST.md 复验；detail-5 为合成纸底上的准星真实渲染对比，画面已标注合成纸样，不是真机截图。
```

---

## 3. 素材清单与逐张目视核验

### 3.1 上传用暂存副本（备料轮生成；6 个与仓库源字节一致，detail-5 为评审修正重导出）

目录：`/Users/ln/Developer/Personal/_assets/vibelab/tracing-table-xr/`（与同批次其他作品的 `_assets/vibelab/<app>/` 约定一致）。其中图标、海报、详情 1–4 共 6 个文件为仓库 `store/` 原件的字节相同副本，未缩放、未补边、未重编码；**详情 5 的暂存副本在 2026-12-05 交叉评审中做了页脚文案修正并重导出**（见下表该行与 §3.2），规格不变。

| 上传顺序 | 暂存文件（绝对路径） | 仓库源文件（绝对路径） | 实测规格（PIL，2026-12-05） | 平台规格 | 结论 |
| --- | --- | --- | --- | --- | --- |
| 图标 | `/Users/ln/Developer/Personal/_assets/vibelab/tracing-table-xr/01-icon-1024x1024.png` | `/Users/ln/Developer/Personal/tracing-table-xr/store/icon-1024.png` | PNG 1024×1024 RGBA，577,812 B（0.551 MiB），sha256 前缀 `35ddb0e0c2cdd945` | 1024×1024，PNG/JPG，≤4 MB | PASS（与源 IDENTICAL） |
| 海报 | `/Users/ln/Developer/Personal/_assets/vibelab/tracing-table-xr/02-poster-2560x1440.jpg` | `/Users/ln/Developer/Personal/tracing-table-xr/store/poster-2560x1440.jpg` | JPEG 2560×1440 RGB，166,366 B（0.159 MiB），`13dd56ed3fd386a0` | 2560×1440 16:9，≤5 MB | PASS |
| 详情 1 | `/Users/ln/Developer/Personal/_assets/vibelab/tracing-table-xr/03-detail-1-reference-picker-2560x1440.jpg` | `/Users/ln/Developer/Personal/tracing-table-xr/store/detail-1.jpg` | JPEG 2560×1440，202,618 B（0.193 MiB），`91da88d5c196c566` | 同上，单张 ≤5 MB | PASS |
| 详情 2 | `/Users/ln/Developer/Personal/_assets/vibelab/tracing-table-xr/03-detail-2-calibration-corners-2560x1440.jpg` | `/Users/ln/Developer/Personal/tracing-table-xr/store/detail-2.jpg` | JPEG 2560×1440，214,986 B（0.205 MiB），`7c9257cb1698641b` | 同上 | PASS |
| 详情 3 | `/Users/ln/Developer/Personal/_assets/vibelab/tracing-table-xr/03-detail-3-adjust-overlay-2560x1440.jpg` | `/Users/ln/Developer/Personal/tracing-table-xr/store/detail-3.jpg` | JPEG 2560×1440，202,833 B（0.193 MiB），`5936294dce120e56` | 同上 | PASS |
| 详情 4 | `/Users/ln/Developer/Personal/_assets/vibelab/tracing-table-xr/03-detail-4-spatial-permission-2560x1440.jpg` | `/Users/ln/Developer/Personal/tracing-table-xr/store/detail-4.jpg` | JPEG 2560×1440，229,531 B（0.219 MiB），`c74640b438757b49` | 同上 | PASS |
| 详情 5 | `/Users/ln/Developer/Personal/_assets/vibelab/tracing-table-xr/03-detail-5-reticle-light-dark-2560x1440.jpg`（**交叉评审重导出修正版，覆盖原暂存副本**） | `/Users/ln/Developer/Personal/tracing-table-xr/store/detail-5.jpg`（仓库原件页脚为旧词「正式游标绘制」，未改动） | 重导出 JPEG 2560×1440 RGB，**222,543 B（0.212 MiB）**，sha256 全值 `70f231890b08bb5f44b27d0a23dc3162233a4575432e0f4f8988fbe44250b46f`（前缀 `70f231890b08bb5f`）；页脚已改为「正式准星绘制 · 合成亮纸与暗纸样例」，字号 32、墨色 (87,102,94)、锚点按原件像素复测对齐（新墨迹 bbox 125,1293–647,1323，原件 124,1293–647,1323）；原件备份 `/tmp/d5_original_staged_backup.jpg` | 2560×1440 16:9，≤5 MB | PASS（规格不变；与仓库源不再字节相同，差异仅页脚「游标→准星」两字与 JPEG 重编码） |

上传时详情截图的选择顺序决定审核员与评委看到的叙事。**推荐按以下顺序逐个点选**（多文件 input 若支持按住 Cmd 依次点选）：`03-detail-1`（选图入口）→ `03-detail-2`（三点标定 HUD）→ `03-detail-5`（双色准星 + 亮暗纸，空间能力主视觉）→ `03-detail-3`（透明度/大小/旋转调节）→ `03-detail-4`（权限与隐私口径），即「选图 → 标定 → 准星落纸 → 调节 → 权限」，把最能体现空间交互的标定与准星两张提前；上传后在表单缩略图区核对实际排列，若平台按文件名排序则维持 1→5（选图 → 三点标定 → 调节叠图 → 权限说明 → 准星对比），两种顺序叙事都完整。也可一次框选 5 个 `03-detail-*` 文件。

### 3.2 逐张 Read 目视核验结论（本轮全部亲自看图）

- **图标 `01`**：浅薄荷绿底上的原创平面图标——白纸（带折角与两个 L 形定位角）、翡翠绿六棱铅笔、笔尖画出墨绿曲线；无任何文字、无第三方 IP 形象、无近黑大面积底、无裁切。素材为项目原创（`artwork/paper.svg`、`artwork/pencil.py` Blender 建模 + `artwork/render_icon.py` CPU 渲染，MIT）。
- **海报 `02`**：浅色品牌主视觉，左侧完整标题「描图台」、英文「Tracing Table」、分隔线与 slogan「把参考图放到纸面上。」，右侧为图标主视觉；文字无半截、无重叠、无 IP 名称；背景为浅米/浅绿，无黑边。
- **详情 1（detail-1）**：标题「从一张参考图开始」、副题「用自带银杏线稿试试，也能从文件中选择自己的图片。」；内嵌 W1 选图窗离屏渲染（描图台标题、原创银杏校准图、说明「把纸铺平，依次对准左上角、右上角和左下角。」、按钮「选择图片 / 标定纸面」）；页脚诚实标注「Android API 35 · 正式应用界面离屏渲染」。
- **详情 2（detail-2）**：标题「依次对准三个纸角」、副题「先左上，再右上、左下。倒计时给你留出对准的时间。」；内嵌 Stage 取点 HUD（「对准纸面左上角 / 第 1 个角，共 3 个 / 请看向纸面左上角 / 倒计时取点 / 退出」）；页脚「Android API 35 · 正式应用界面离屏渲染 · 受控标定步骤」。
- **详情 3（detail-3）**：标题「边描，边调参考图」、副题「调整透明度、大小和角度，或临时隐藏叠图看笔迹。」；内嵌调节面板（透明度/大小/旋转三页签、38% 数值与滑块、−/＋、「隐藏参考图 / 重新标定 / 退出」），与代码默认初始映射（透明度滑块显示 38%）一致；页脚「受控就绪状态」。
- **详情 4（detail-4）**：标题「标定前，请请求空间权限」、副题「查看已选图片仍可正常使用；要定位纸面时，再处理权限。」；内嵌拒绝权限状态的选图窗，文件名示例为通用名「公开银杏.png」（无个人信息），权限引导文案「需要空间数据权限。再次点『标定纸面』可打开系统应用设置。」；页脚「拒绝权限状态」。
- **详情 5（detail-5）**：标题「让纸角留在准星中心」、副题「深浅双色刻线之间留有空隙，方便看见纸角。」；左右两张白卡分别为合成亮纸（米白网格 + 银杏线）与合成暗纸（近黑网格 + 墨绿线）上的正式准星绘制对比，准星 L 形刻线与纸角可见；页脚标注「正式准星绘制 · 合成亮纸与暗纸样例」（**本轮已把上传暂存副本页脚的旧词「游标」改为「准星」并重导出，见 §3.1 表**；仓库原件 `store/detail-5.jpg` 仍是「正式游标绘制」旧文案）——**合成性质已在图内声明，不是真机截图**。暗纸样本是卡片内小面积内容（约占画面 1/8），整图背景仍为浅色，不触发「近黑大面积底」。
- 全部 7 张：无旧 IP 文字（无 Kiroshi、ctOS、Night City/2077、Hogwarts、三体/智子/面壁者等任何第三方名称）、无真实房间照片、无人物、无他人隐私画面、无半截文字。
- 文案瑕疵处理：detail-5 原页脚用词「游标」与标题「准星」不一致（同物异名；「游标」是旧准星图层的历史命名，同源帧 `docs/media/tracing-table-reticle.webp` 标题仍为「纸角游标」）。交叉评审已用 PIL + Hiragino Sans GB W3 按原字号（32 px）、墨色 (87,102,94) 与像素锚点重绘页脚并覆盖暂存副本，前后对比目视无补丁痕迹、规格仍 PASS；仓库冻结提交 `86f5061` 内的 `store/detail-5.jpg` 保持原样未动（若要让 CLI 路线与仓库源一致，需另起 docs 提交并在提交当天刷新 Commit SHA，见 §0）。
- 仓库内另有 `store/square-poster-1024.jpg`（1024×1024，68,222 B）为 Space Program 规则 PDF 提到的方形海报，**Vibe Lab 现行表单只有横版海报入口，不上传**；可用于 Space Program 线下/路演或后续材料。`docs/media/tracing-table-entry.webp`（680×480）与 `tracing-table-reticle.webp`（960×672）是内部佐证帧，尺寸不符 2560×1440，不作为表单素材。

### 3.3 交叉评审视角：截图证据覆盖与补强清单（2026-12-05）

以 PICO 审核员与比赛评委视角逐张看图后的证据覆盖判断：

| 评审关注点 | 现有 5 张详情图的证据 | 缺口 |
| --- | --- | --- |
| 眼手 / 输入交互 | detail-2 的标定 HUD 文案「请看向纸面左上角」与 detail-5 的双色开口准星，能体现头部瞄准取点与空间叠加；detail-3 展示滑块/按钮控件态 | **没有任何一张出现手柄射线+扳机、系统凝视高亮+捏合光标等输入模态画面**；「眼手交互」在图上无直接视觉证据，目前只靠 §2.3 备注文字说明两条系统等价路径 |
| 多窗口协同 | detail-1/4 是 W1 主选图窗（680×480 dp）；detail-2/3 是 Stage 内 HUD/调节面板 | **5 张全部是单窗画面，没有第二 Planar 窗口 `trace_calibration_console`（W2，440×640 dp），也没有 W1+W2+Mixed Stage 同屏**；W2 三点进度/厘米边长/滑块双向同步这一核心工程亮点只在 §2.2 版本说明与 §2.3 步骤 5 中以文字出现 |
| 核心闭环 | detail-1 选图 → detail-2 三点标定 → detail-5 准星/落纸 → detail-3 调节 → detail-4 权限 | 缺「隐藏参考图后看到纸上笔迹」的落笔闭环画面；detail-5 是合成纸底而非真实透视 |

结论：现有 7 个素材全部满足表单硬性规格、内容干净、品牌统一、合成性质已标注，**可直接按 §1.3/§3.1 提交，不阻断首提**；但详情截图是评委在列表页与详情页最主要的视觉证据，两个缺口正好对应本作品最有辨识度的空间能力，建议在 2026-12-19 截止前补强（详情图上限 7 张，可从 5 张扩到 6–7 张；视频字段可选补 1–3 组）：

1. **W2 多窗口同屏图（最高优先，新增 detail-6）**：2560×1440、16:9 JPG、单张 ≤5 MB；画面同时呈现彩色透视 Stage 中的准星/参考图与 W2 校准状态窗（三点进度、标定厘米边长、透明度/大小/旋转滑块），最好能看到 W2 与 Stage HUD 同一滑块同值；来源应为 PICO Space Pro 真机截图，或对冻结提交 `86f5061`（及之后）正式代码的 Android 离屏渲染；**不得用 PIL/HTML 拼造假窗口冒充截图**，合成性质须在图内或本包注明。
2. **输入交互图（新增 detail-7 或替换 detail-3）**：手柄射线落在透明度滑块上的扳机态，或系统凝视高亮 + 捏合的控件态；透视或窗口画面均可，需保留真实控件文案与数值。
3. **落笔闭环图（可选，配视频更佳）**：点「隐藏参考图」后，真实纸面上已有铅笔笔迹与参考线稿的对照；真机实拍最佳。
4. 补图后同步更新：§1.3 字段 19 的数量与规格自检、§3.1 清单与上传顺序、`vibelab.yaml` `detail_images`（CLI 路线）；若取得真机 MR 闭环证据，可按 R4 把特性标签增勾「混合现实」，并据实更新 §2.1/§2.3 的验证边界措辞。

---

## 4. 表单执行要点（给提交人 / 后续提交 Agent）

1. 用用户已登录 PICO SSO 的浏览器（本轮实测地图使用用户默认 Ego Lite 实例、TaskSpace id=2，登录态有效；按全局规则匿名 QA 才用 `ego-qa`，正式提交应由用户本人会话或在用户授权下操作）打开 `https://developer-cn.picoxr.com/vibelab/myapp/create`。
2. 按 §1 顺序填字段；GitHub 地址输入后等「仓库可见性」控件出现再选「公开」；Commit ID 粘贴 §0 冻结的 40 位 SHA（提交当天先刷新）。
3. 下拉类字段：技术栈选 `Android Spatial`；内容类型选 `应用`；AI IDE 选预设 `Claude Code`；主要 AI 模型在自定义框输入 `Claude Haiku/Sonnet`（19 字）；内容标签从字典选中文「实用工具」后再自定义添加 4 个标签（若自定义输入有字数/数量校验，按 §1.3 备选集调整）。
4. 文件上传用 §3.1 的 `_assets/vibelab/tracing-table-xr/` 暂存副本：图标单文件、海报单文件、详情截图 5 个 `03-detail-*`（其中 detail-5 为评审修正页脚后的重导出件，路径不变）；详情选择顺序按 §3.1 表后推荐叙事（1→2→5→3→4）并核对缩略图排列；视频留空。若截止前按 §3.3 补了 detail-6/7，再按新清单上传。
5. 联系邮箱由用户本人输入；审核备注粘贴 §2.3；最后由用户本人勾选两个协议复选框并决定是否点「提交审核」。本任务不执行提交。
6. 提交后在「我的作品」核对状态进入「审核中」，记录作品 ID 与提交时间；若自动化打包校验失败，在作品详情「拒绝原因」看日志，修复后用**新 commit + 新/同版本名规则**重新提交（首次提交后包名不可改；版本更新要求 commit 或仓库地址变化且版本名称与前序不同——首提版本名 `0.1.2` 即可）。
7. 同步完成 Space Program 官网「提交参赛作品」弹窗（手机号须与报名记录匹配；作品名填 `描图台 Tracing Table`；GitHub 链接同 §0；「是否均已提交 Vibe Lab」选是）。该站无登录态，报名手机号只有用户本人知道。

---

## 5. 待用户本人补 / 确认的项

1. **联系邮箱**（字段 20）：用户本人有效邮箱，接收审核与平台通知；本包所有文件不含邮箱。
2. **PICO SSO 登录与协议勾选、最终「提交审核」点击**：属本人授权动作；提交前请用户过目 §2 全部文案与 §3 素材。
3. **Space Program 报名手机号 / 报名状态**：CONSOLE_MAP 未能确认是否已报名（站点无登录态，按手机号匹配）；需用户提供报名手机号或自行在 `https://spaceprogram-cn.picoxr.com/` 完成报名与作品确认（截止 12-19 09:00）。
4. **Commit 冻结**：提交当天在仓库执行 `git rev-parse HEAD` 取最新 SHA；若要先清理 `vibelab.yaml` 第 76 行附近「本任务约束不 push、不添加 remote」等过时注释（仓库实际已公开推送），请在冻结前完成并等 CI 绿。
5. **特性标签增勾决策**（见 R4）：是否在首提即加勾「混合现实」，或等本人按 `docs/SOAK_CHECKLIST.md` 完成 Space Pro 真机验收后通过版本更新增勾。
6. **真机验收与素材升级（建议但不阻断首提）**：30 分钟浸泡 + 100 mm 银杏校准图尺测 + W2 双窗同屏 + 凝视捏合手感；若补拍真机 2560×1440 截图或 1–3 分钟视频，替换/增补详情图与视频字段（视频须配 2560×1440 封面），并可据实增勾特性标签。
7. **金陀螺奖**（截止 2026-12-06，即明天）：微信腾讯文档表单，材料包已在 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/tracing-table-xr.md` 第二节（类目首选「年度最佳 XR 技术创新」），联系人姓名/方式同样留空由本人填。

---

## 6. 风险项与决策点

- **R1（用户必办）联系邮箱缺失**：字段无星号但平台明确用于重要通知；不填可能影响审核反馈送达。提交时由用户填入。
- **R2（提交当天）Commit 一致性**：表单锁定 40 位 commit 做云端构建；当前 `86f5061` 已在公开 `origin/main` 且工作树干净，但提交日若有新提交必须刷新 SHA 并确保已 push；不要把旧稿的 `6ea99bb` 填入。仓库地址发布后不可改，包名 `dev.spacepro.tracing` 首提后不可改——两者现已定稿且合规（检查器「包名非模板默认值」PASS）。
- **R3（构建合规，已验证）**：本轮复跑 `/Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_check.py .`（Python `-I`）结果 **`汇总: PASS 25 · WARN 1 · FAIL 0`**，退出码 0。唯一 WARN 是根目录本机 `local.properties`（SDK 路径），已被 `.gitignore` 忽略且 `git ls-files local.properties` 计数为 0，云构建自行提供 ANDROID_HOME，属预期。检查器另确认：SDK 35、字节码目标 11（兼容云 JDK 17）、仅 arm64-v8a、`useLegacyPackaging=false`、zipalign `-P 16` 与 16 KB ELF 对齐通过、release APK 23.70 MiB < 100 MiB、无 mavenLocal/密钥/keystore/Node 禁用项、vibelab.yaml schema 与长度枚举通过、物料规格全 PASS、参赛前缀 PASS、无占位符残留。仓库无任何签名配置/keystore（`.gitignore` 覆盖 `*.keystore/*.jks/*.apk`，`git ls-files` 无敏感文件），符合「平台统一签名」要求；依赖仅 google()/mavenCentral()/Gradle Portal/PICO Volcengine 公开 Maven；构建不调用 Node。
- **R4（口径决策）特性标签保守**：`vibelab.yaml` 与旧申报稿按诚实口径首提只勾「手柄」——手柄/射线是标准 Spatial Compose 控件确定承载的路径；「混合现实」（Mixed Stage + `PlaneTrackingManager` 平面标定）代码真实连通且有 27 个 JVM 测试与 CI release 构建背书，但真机平面精度、漂移、W2 同屏未验收，故原底稿暂不勾；「视线追踪/手势追踪」本应用未声明眼动/手势专属 API 或权限，凝视+捏合只是 PICO 系统对标准控件的等价输入路径，真机手感未验。**建议**：首提按本包勾「手柄」保证至少 1 项且与审核备注口径一致；若用户近期已在 Space Pro 完成真机标定闭环，可首提加勾「混合现实」（该特性是应用主体，事实成立）；「视线追踪/手势追踪」待真机确认凝视捏合稳定后再增。标签选择不影响云端打包校验。
- **R5（验证边界）真机项未完成**：截至备料日，无 PICO Space Pro 真机验收记录（本环境无设备、按约束不跑 adb）；审核备注已主动写明复验路径与合成图性质。人工审核若追问精度，统一口径：代码与自动化测试已验证，毫米精度由所有者用随仓 100 mm 校准图 + 卷尺实测后如实报告，不预设数字。CI 状态已转绿：HEAD `86f5061` 的 GitHub Actions 运行 [47324502791](https://github.com/Boulea7/tracing-table-xr/actions/runs/47324502791) 两个 job（「Android unit tests & release APK」「Python helper scripts syntax check」）均 success（此前 `6ea99bb` 的 Android job 因 setup-android 旧包问题红灯，已由 `6223af3` 改用 runner 预装 SDK 修复）。
- **R6（素材性质与证据缺口）**：5 张详情图与图标/海报均为所有者准备的商店图，其中 detail-1～4 是 Android API 35 离屏渲染的正式界面、detail-5 是合成纸底准星渲染对比（图内已标注）；仓库无真机截图、无视频。本轮交叉评审用 Pillow 复测全部尺寸/体积属实，并把 detail-5 上传暂存副本页脚旧词「游标」修正为「准星」（见 §3.1/§3.2）。**评委视角的两个证据缺口仍在**：现有截图无 W2 第二窗口同屏、无手柄/凝视捏合输入模态画面（覆盖矩阵与补拍分镜见 §3.3）。这满足表单硬性规格且内容干净，可先提交；竞争力上建议截止前按 §3.3 补 1–3 张真实或正式离屏截图（W2 同屏优先、输入交互、落笔闭环）与 1–3 分钟短视频；替换时不得把合成/离屏画面改标为实拍。
- **R7（表单不一致坑）**：内容标签页面上限 5 个（官方文档写 10）、AI 模型自定义 ≤20 字（yaml 的长模型链路字符串 40+ 字只适用于 CLI 路线，网页表单必须用 §1.2 的 19 字值或预设）、内容标签下拉有 4 个未翻译 i18n key 勿选、图标文档旧写「选填仅 JPG」而页面必填且收 PNG（本包 PNG 合规）。
- **R8（赛事关联）**：Space Program 与 Vibe Lab 靠同一 GitHub 仓库链接 + 作品名 + 简介首行前缀关联；三者本包已对齐（名称 `描图台 Tracing Table`、URL 一致、前缀在 §2.1 首行）。Space Program 作品提交表本身不收文件/commit，只做手机号 + 名称 + 链接确认；若用户尚未报名，需先补报名表（组长真实姓名、手机号、微信、邮箱等本人信息）。
- **R9（并行写入）**：本文件写入团队 kit 仓 `docs/submission/vibelab/`（该目录为本批次 Vibe Lab 字段包目录）；同批次其他作品包在 `docs/submission/jty-2026/` 与 `_assets/vibelab/<app>/`，各作品字段/包名/Commit 互不串用。本任务未提交 git、未推送 kit 仓改动（用户未要求提交）。

---

## 7. 本轮验证证据汇总（2026-12-05 实测）

- Git：`/Users/ln/Developer/Personal/tracing-table-xr` 分支 `main`，HEAD `86f5061c96bb61d6fc89a9aaade5aaa2ea94ed0b`，工作树干净；`git ls-remote origin refs/heads/main` = 同一 SHA；remote = `https://github.com/Boulea7/tracing-table-xr.git`；`gh repo view` → PUBLIC、defaultBranch main、pushedAt 2026-12-04T11:21:33Z。
- 测试：`app/build/test-results/testDebugUnitTest/` 6 个 XML 汇总 **27 tests / 0 failures / 0 errors / 0 skipped**（TraceGeometry 9、TraceReticle 3、TraceSceneGeometry 2、TraceCountdown 5、TraceSoak 3、TraceConsoleLogic 5）。
- CI：`gh run list --repo Boulea7/tracing-table-xr --limit 6`；最新运行 47324502791（HEAD 86f5061）conclusion=success，jobs：Android unit tests & release APK = success、Python helper scripts syntax check = success。
- Vibe Lab 检查器：`python3 -I /Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_check.py .`（仓库根）→ PASS 25 · WARN 1（local.properties，预期且未跟踪）· FAIL 0。
- 素材：`/tmp/lamp-assets-venv/bin/python -I` + Pillow 13.0.0 逐张实测尺寸/体积；备料轮 7 个上传文件与仓库源文件 sha256 前缀逐一 IDENTICAL；全部 Read 目视通过（§3.2）。
- 交叉评审复测（2026-12-05 本轮，同一 Pillow 13.0.0 环境）：重测 7 个文件，尺寸/格式/体积与 §3.1 原记录全部一致且均在平台限内；图标与详情 1–4、海报共 6 个文件与仓库源全量 sha256 仍 IDENTICAL；detail-5 暂存副本因页脚「游标→准星」修正重导出为 2560×1440 JPEG、222,543 B（0.212 MiB）、sha256 `70f231890b08bb5f44b27d0a23dc3162233a4575432e0f4f8988fbe44250b46f`，已 Read 全图与前后对比确认无补丁痕迹。全部可粘贴文案块用 Python `len()` 复核：§2.1=846（首行前缀断言通过）、§2.2=944、§2.3=727、§2.4=851，字段 13 slogan=30、字段 10 AI 模型自定义值=19、内容标签 5 个且各 ≤10，均不超限。
- 权限/网络：`git ls-files` 无 local.properties/keystore/密钥；`app/src/main/kotlin` 无网络客户端代码；Manifest 业务权限仅 `com.picovr.permission.SPATIAL_DATA`（另 `uses-feature android.hardware.vr.headtracking required=false`）。

## 8. 交叉评审修订记录（2026-12-05，PICO 审核员 + 比赛评委视角）

本轮按提交审核/评委标准对本包做独立复测与直接修订；应用仓库 `/Users/ln/Developer/Personal/tracing-table-xr` 与冻结 commit `86f5061` 未做任何改动，未提交/推送 kit 仓。

**检查项与结论**

| 检查项 | 结论 | 证据 / 处理 |
| --- | --- | --- |
| 字数超限 | PASS（修订后仍全部达标） | Python `len()` 独立提取代码块：§2.1 简介 846/1000（7 换行、汉字 381）、§2.2 版本说明 944/1000、§2.3 审核备注 727/1000（2 换行、汉字 504）、§2.4 CLI 底稿 851/1000；作品名 17/50、slogan 30/80、AI 模型自定义值 19/20；内容标签 5 个、单标签 2–4 字 ≤10 |
| 简介前缀 | PASS | §2.1 首行逐字符等于 `【PICO Space Program 参赛作品】`（脚本断言），与 CONSOLE_MAP §2.3/§4 的关联要求一致 |
| 一句话简介抓人且准确 | PASS（保留主句，附备选） | 30 字主句准确覆盖「参考图叠真实纸面 + 三点标定 + 三项调节 + 描线」，对技术赛事评委具体可感；与 yaml/listing/旧稿为同一 master slogan，未单方面替换；在字段 13 记录 38 字节奏润色备选，是否采用由所有者定并需全材料同步 |
| 标签合规 | PASS | 内容标签 5 个达页面上限：`实用工具` 属页面字典（CONSOLE_MAP §1.3 字典 11 项含此项），`描图/线稿/绘画/手工` 为自定义且各 ≤10 字；已避开 4 个未翻译 i18n key。特性标签首提仅勾「手柄」满足至少 1 项，保守口径与 R4/R6 一致 |
| 素材尺寸/体积真实 | PASS（复测与原记录一致；detail-5 随后做了页脚重导出） | Pillow 13.0.0：图标 PNG 1024×1024 577,812 B；海报 JPEG 2560×1440 166,366 B；详情 1–5 原件均 2560×1440 JPEG、202,618/214,986/202,833/229,531/212,449 B（即仓库 `store/` 与修正前暂存件，备份 `/tmp/d5_original_staged_backup.jpg`），全部远低于 4/5 MB 上限；图标/海报/详情 1–4 共 6 个暂存件与仓库源全量 sha256 相同；detail-5 修正后规格见下 |
| 截图体现眼手交互与多窗口 | **不达标 → 已在包内给出补救方案，未伪造素材** | 逐张 Read：现有 5 图均为单窗离屏 UI，无 W2 第二窗口同屏、无手柄射线/凝视捏合输入态；新增 §3.3 证据覆盖矩阵与 3 条补拍/渲染分镜（W2 同屏优先、输入交互、落笔闭环），并把推荐上传顺序改为 1→2→5→3→4 前置空间证据 |
| 审核备注 3 分钟可体验核心 | 原版本基本可用但有流程歧义 → **已重写** | 旧版「点『倒计时取点』，3 秒内依次取左上、右上、左下」易被理解为一次按钮取三角；据 `docs/ROADSHOW.md` 节拍 1 与 SPEC §2 改为「每个角各一次：对准→点按钮→3-2-1 结束自动记录→HUD 进下一角」，并加入各步秒数预算（约 20+20+90+40+30 秒）、几何失败不丢角、W2 双向同步、合成图与 CI 诚实声明；新稿 727 字 |
| 素材文案瑕疵 | 已修复上传件 | detail-5 页脚「游标」与标题「准星」不一致；用 PIL 按原字体度量重绘为「正式准星绘制」并重导出暂存件（222,543 B，sha `70f23189…0b46f`），目视无痕迹；仓库原件与冻结 commit 不动 |
| 文案口径一致性 | 已修正一处 | §2.1 原称内置「100×100 毫米打印校准图」，与 §2.2「900×900 校准位图」及代码（内置 900² 位图由 `calibration_leaf.xml` 矢量离屏绘制；100 mm 是仓库 `calibration/ginkgo.svg` 的打印规格）存在表述差；§2.1 改为「900×900 校准位图，矢量源可按 100×100 毫米打印成标定纸」（846 字） |

**本轮直接改动的文件**

- `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/vibelab/tracing-table-xr.md`：§1.2 字段 13/14/21 自检与来源说明；§2.1 选图条精修与标题字数；§2.3 审核备注整段重写与标题字数；§3.1 引言、detail-5 行实测值/哈希、详情选择顺序；§3.2 detail-5 页脚描述与瑕疵处理条；新增 §3.3 截图证据覆盖与补强清单；§4 步骤 4；R6；§7 证据；新增本 §8。
- `/Users/ln/Developer/Personal/_assets/vibelab/tracing-table-xr/03-detail-5-reticle-light-dark-2560x1440.jpg`：页脚修正重导出（路径与文件名不变，上传清单无需改路径）；原始件备份 `/tmp/d5_original_staged_backup.jpg`，修复脚本 `/tmp/fix_d5_footer_v2.py`。

**留给所有者 / 后续流程的同步项（不在本任务授权内）**

1. 若采纳 §1.2 字段 13 的 38 字 slogan 备选或 §2.1 的选图条精修，需回同步应用仓 `vibelab.yaml`（slogan/description）、kit 仓 `docs/store-kit/listing/tracing-table-xr.md` 与 `docs/submission/tracing-table-xr.md`，保持 CLI 路线与网页包口径一致；改应用仓会产生新 commit，须按 §0 在提交当天刷新 40 位 SHA 并重跑 CI/检查器。
2. 截止前按 §3.3 补 W2 同屏 / 输入交互 / 落笔闭环素材（真机或正式离屏渲染，不得伪造），更新 §1.3 字段 19、§3.1 与 `vibelab.yaml` `detail_images`；取得真机 MR 证据后再决定增勾「混合现实」特性标签（R4）。
3. 联系邮箱、PICO SSO 登录、协议勾选与最终提交仍由用户本人完成（§5）；金陀螺表单截止 2026-12-06。

## 来源文件（应用仓库内，均只读）

`README.md`（中英说明、使用四步、验证与物料段）、`vibelab.yaml`（字段底稿、标签/特性/AI/物料映射、版本说明、审核备注、空间容器清点）、`docs/SPEC.md`（§3 组件与输入模态、§4 窗口清单、§5 标定规则、§9 限制）、`docs/ROADSHOW.md`（Q7 输入口径、演示清单）、`docs/SOAK_CHECKLIST.md`（真机验收协议）、`store/README.md`、`artwork/README.md`、`PRIVACY.md`、`THIRD_PARTY_NOTICES.md`、`LICENSE`、`app/build.gradle.kts`、`app/src/main/AndroidManifest.xml`、`app/src/main/res/values*/strings.xml`、`app/build/test-results/testDebugUnitTest/TEST-*.xml`、`.github/workflows/ci.yml`、`store/` 全部位图。表单限制来源：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md` 及其截图/抓取文本（2026-12-05 实测）。同作品旧稿：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/tracing-table-xr.md`。
