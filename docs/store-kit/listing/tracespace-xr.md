# 临摹台 TraceSpace — 商店上架文案包（中英）

- 对应应用：**临摹台 TraceSpace** v0.1.0（包名 `io.github.boulea7.tracespace`），面向 PICO Space Pro 的离线 MR 空间临摹 / 墙绘起型投影应用；Kotlin 2.1.20 + AGP 8.13.2 + PICO Spatial SDK 6.3.4（Spatial Compose），仅 `arm64-v8a`，minSdk 32 / compileSdk·targetSdk 35。
- 事实来源（本机，任务指定四份）：`~/Developer/Personal/tracespace-xr/README.md`、`~/Developer/Personal/tracespace-xr/vibelab.yaml`、`~/Developer/Personal/tracespace-xr/store/README.md`、`~/Developer/Personal/tracespace-xr/docs/RUNTIME_WIRING.md`；为核对权限与文案另读同仓 `app/src/main/AndroidManifest.xml`、`app/src/main/kotlin/io/github/boulea7/tracespace/core/CoreModel.kt`、`core/Library.kt`、`i18n/TraceCopy.kt`、`PRIVACY.md`、`docs/VIBELAB_RULES.md` 与 release 合并清单。公开仓库：https://github.com/Boulea7/tracespace-xr （2026-12-04 用 `gh repo view` 核实 visibility=PUBLIC）。
- 占位符（需创作者填写，勿自行编造）：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`。`vibelab.yaml` 注释明确 contact_email 故意不填，公开仓与商店问卷通过 GitHub Issues 联系。
- 长度口径（`docs/VIBELAB_RULES.md` 引 PICO 官方发布指南，证据基线 2026-12-04）：名称 ≤50 字符；一句话简介 ≤80；应用简介与版本说明各 ≤1000 字符（Markdown 仅 H1–H3、加粗、有序/无序列表、超链接、代码块）；审核备注 ≤1000 Unicode 字符；网页标签最多 10 个（自定义每个 ≤10 字符），CLI yaml 路线数组去重后必须恰好 1 个官方预设标签（本应用为 `vibelab_server_vibe_app_tag_education`）。网页表单当期上限以提交时后台为准（待核）。
- 合规口径：全离线、无账号、不申请 `INTERNET`、无统计/广告 SDK；清单唯一运行时权限为 `com.picovr.permission.SPATIAL_DATA`（本机平面与头姿标定），彩色透视由 PICO 系统 VST 合成、应用不读相机帧；`android:allowBackup="false"`。内置 16 张线稿、图标与海报均为项目原创（Apache-2.0 / CC0 / OFL 字体），不使用任何第三方游戏或影视 IP 的名称、角色或美术。
- 状态口径（重要）：MR 三点标定 Stage 跟踪运行时已接线，仓库记录 25 个测试类 / 185 个 JVM 用例全过、release APK 构建成功（24.44 MiB，官方自检 PASS 27 / WARN 1 / FAIL 0，2026-12-04）；但真机 PlaneTracking 端到端、打印 100 mm 格精度（误差 ≤3 mm / 偏差 ≤5 mm）与 30 分钟 soak 仍是 README 列明的待设备验收项，本文涉及真机实测效果处标「待核」。

## 字段与提交位置对照

| 文案项 | 中文节 | 英文节 | 对应提交位置 |
| --- | --- | --- | --- |
| 应用名 | 一.1 | 二.1 | `app.name` / 后台本地化名称（≤50 字符） |
| 副标题 | 一.2 | 二.2 | `app.slogan`（≤80 字符）/ 后台一句话简介 |
| 短描述 | 一.3 | 二.3 | 后台短描述（表单上限待核） |
| 长描述 | 一.4 | 二.4 | 后台长描述；CLI 用 `vibelab.yaml` `app.description`（≤1000，仓库已填 509 字符版） |
| 关键词 | 一.5 | 二.5 | 后台关键词/标签；CLI 仅 1 个教育预设标签 |
| 首发版本说明 | 一.6 | 二.6 | `version.notes`（≤1000）/ What's New |
| 审核员备注 | 一.7 | 二.7 | `version.review_notes`（≤1000 字符） |
| 年龄分级要点 | 一.8 | 二.8 | 分级问卷填报参考 |
| 权限说明 | 一.9 | 二.9 | 权限声明 / 隐私问卷 |
| 详情图标题 | 一.10 | 二.10 | `poster-2560x1440.jpg`、`detail-1..7.jpg` 图内标题与图注 |

---

# 一、中文文案（简体中文）

## 1. 应用名

- 主名称（与 `vibelab.yaml` `app.name` 完全一致，14 个字符，符合 ≤50）：**临摹台 TraceSpace**
- 英文本地化名称：**TraceSpace**（README 标题与海报英文标题；来源：`tracespace-xr/README.md` 标题、`tracespace-xr/store/README.md` 海报再生命令 `--title-en "TraceSpace"`）
- 备选描述性长名（25 字符）：**临摹台 TraceSpace：MR 空间临摹投影台**
- 包名（审核/问卷用，非商店展示名）：`io.github.boulea7.tracespace`（来源：`README.md` 首段、根 `PRIVACY.md`）

## 2. 副标题（一句话简介）

- 主用（与 `vibelab.yaml` `app.slogan` 一致，34 个字符，符合 ≤80）：

> MR 空间临摹投影台：选图、三点标定，把线稿按真实尺寸投到纸面描红。

- 英文副标题主用（74 字符，符合 ≤80）：

> TraceSpace: pick a line art, mark three corners, trace at real size in MR.

- 英文备选（79 字符）：

> TraceSpace: three-corner calibration projects line art onto paper at real size.

- 依据：选图、三点标定、真实尺寸投影、描红均出自 `vibelab.yaml` `app.slogan` 与 `README.md` 首段；英文译法对齐 `store/README.md` 海报 caption「Pick · Calibrate · Trace in MR」。

## 3. 短描述

> 面向 PICO Space Pro 的离线 MR 临摹投影台：从 16 张原创线稿或相册/U盘选图，按左上角、右上角、左下角三个角点把线稿标定到真实纸面或墙面，可调透明度、大小、旋转、五色墨线与边缘增强，照着描红。全离线、无账号、不申请网络权限。

- 字数：123 个字符（含标点）。适用于网页后台短描述字段；该字段当期字符上限未在 `docs/VIBELAB_RULES.md` 记录，以提交时后台为准（待核）。CLI 的一句话简介请用 §2 的 34 字 slogan。
- 依据：功能与角点顺序来自 `README.md` 首段、`CoreModel.kt` `CalibrationStep`（左上 → 右上 → 左下）与 `TraceCopy.kt` `CAL_STEP3_BODY`；离线口径来自 `README.md`「隐私」与根 `PRIVACY.md` §1。

## 4. 长描述

### 4.1 网页后台完整版（建议直接粘贴）

> 【PICO Space Program 参赛作品】
>
> **临摹台 TraceSpace** 是一款为 PICO Space Pro 打造的离线 MR 空间临摹与墙绘起型投影台。选一张线稿，用三个角点把它标定到真实的纸面或墙面上，半透明图层便按真实米制尺寸悬浮在眼前——照着描即可。
>
> **选图：16 张原创线稿，或你自己的图片**
> - 内置 16 张程序化原创线稿：银杏叶、新芽枝叶、莲花、锦鲤、燕子、猫侧脸、兔子、山峦日出、林间小屋、自行车、咖啡静物、曼陀罗、几何人像、小机器人、简笔恐龙、花束；覆盖植物、传统纹样、动物、风景、建筑、器物、纹样、几何与趣味分类，全部以 Apache-2.0 许可发布。
> - 也可从系统相册 / SAF 文件选择器（含 U 盘与文档提供方）、系统分享（图片可直接发送到 TraceSpace）或 GazeDrop 收件目录选图；导入图片复制到应用私有目录，来源 URI 失效后仍可用；损坏图片给出错误态且不会替换当前参考。
>
> **三点标定：三个 L 角，对齐真实尺寸**
> - 在 W1 图库点「开始标定」，授予空间数据权限后进入彩色 Mixed 舞台；缓慢环顾，让头显识别纸面或墙面。
> - 按 HUD 引导依次取三个 L 角：**左上角 → 右上角 → 左下角**。头部射线驱动的开口双色 3D 准星对准角点后，可用手柄扳机、捏合、键盘 Space/Enter 立即取点，或启动 3 秒倒计时自动取点。
> - 严格几何校验：三点须在同一平面，两角间距 2 cm–3 m，第三点使两条纸边接近直角；无效取点给出中英双语原因（无平面、姿态过期、跨平面、边距超限、偏斜、重合），已取角保留。
> - 也可打印 W1「校准页」的 A4 300 dpi 100 mm 校准格（含四个 L 标记、10 mm 网格与 0–100 mm 尺），按 100% 实际尺寸打印、核对格边为 100 mm 后，用印刷角点完成同样的三点标定。
> - 标定档案自动保存并跨会话恢复；纸面移动超过 1 mm、三点离开当前平面或头姿中断超过 10 秒时，应用给出双语引导并要求重新标定。
>
> **投影调整：像一张真正的描图纸**
> - 透明度 0–100%（默认 62%）、大小 25–200%、旋转 ±180°（1° 步进，键盘 ←/→ 微调、Shift ±5°）；五种冻结墨色、Sobel 边缘提取增强与强度调节；一键隐藏参考以检查纸上笔迹；锁定后变换控件禁用防误触；重新标定需 3 秒二次确认。
> - W1 图库台（默认 1120×820 dp）与 W2 独立调整控制台（620×720 dp）共享同一状态控制器，滑块、数值、徽标与 W1 参考卡摘要实时同步；所有可点区域不小于 60 dp。
> - 内置暂停感知的练习计时与统计（今日 / 近 7 天 / 连续天数 / 汇总），记录描图练习。
>
> **双语、无障碍与隐私**
> - 默认简体中文，可一键切换 English（即时生效）；白色液态玻璃界面配 Jade（#1B6458）与暖纸色板；设置提供实底面板（降低透明度）、大字号（正文 17→19 sp）、减少动效、触觉 / 音效 / 准星开关；触觉为不超过 20 ms 的分级短脉冲，仅在取点、标定完成、锁定等刻意操作时触发，悬停无反馈。
> - 完全离线、无账号、不申请 INTERNET、无统计或广告 SDK；仅声明 `com.picovr.permission.SPATIAL_DATA` 用于设备端平面与头姿标定，应用不读取相机帧，彩色透视由 PICO 系统合成；图片、标定档案与练习记录只保存在本机。
>
> 发行主体：{{发行主体}}　联系邮箱：{{联系邮箱}}　隐私政策：{{隐私政策网址}}（双语隐私政策文本见公开仓库 `PRIVACY.md`）

- 依据：功能与参数逐项来自 `README.md`（首段、「当前进度」「窗口与界面结构」「领域核心」「隐私」）、`vibelab.yaml` `app.description`/`version.notes`、`CoreModel.kt`（`CalibrationStep`、`CalibrationError`、`AdjustmentLimits`）、`TraceCopy.kt`（中英提示与校准页三步）、`Library.kt`（16 张目录）、根 `PRIVACY.md`。
- 提交提示：网页长描述字段若有字符上限请按当期表单裁剪（上限待核）；CLI 清单请用下条 ≤1000 字符版本。

### 4.2 CLI 清单版（`vibelab.yaml` `app.description` 原文，实测 509 字符）

> 【PICO Space Program 参赛作品】
> 临摹台 TraceSpace 是面向 PICO Space Pro 的离线 MR 空间临摹 / 墙绘起型投影台：从 16 张内置原创线稿、相册 SAF 选图（含 U 盘）、系统分享或 GazeDrop 收件目录选一张图，在彩色透视里把它作为半透明图层放到真实纸面或墙面，照着描。
> - 三点标定或打印 A4 100 mm 校准格，把图层对齐到真实米制尺寸；支持缩放 25–200%、旋转 ±180° 1° 步进、透明度、五色线稿与边缘提取增强、锁定误触、隐藏参考
> - 锚点保存与跨会话恢复；表面移动超过 1 mm、三点脱离平面或姿态超时给出中英双语引导
> - 白色液态玻璃双窗：W1 图库 / 校准页 / 设置，W2 独立调整控制台与 W1 状态实时同步；默认简体中文，可一键切换 English
> - 完全离线、无账号、不申请 INTERNET；仅声明 com.picovr.permission.SPATIAL_DATA 用于本机平面与头姿标定；可点区域 ≥ 60 dp
> 仓库与隐私说明：https://github.com/Boulea7/tracespace-xr

## 5. 关键词

- 中文关键词（建议逐个填入后台关键词字段，17 个）：

`MR 临摹` `临摹台` `描红` `线稿` `绘画练习` `墙绘起型` `投影临摹` `三点标定` `AR 描图` `手绘` `素描` `原创线稿` `离线应用` `中英双语` `PICO Space Pro` `空间计算` `教育绘画`

- English keywords (16):

`MR tracing` `trace drawing` `line art` `learn to draw` `wall mural sketch` `projection tracing` `three-point calibration` `AR drawing` `PICO Space Pro` `spatial MR` `sketch practice` `copy drawing` `original line art` `offline app` `no account` `bilingual Chinese English`

- 依据：每个词对应已实现功能或定位（`README.md`/`vibelab.yaml`/`Library.kt`）。标签口径：CLI yaml 必须且只能带 1 个官方预设 `vibelab_server_vibe_app_tag_education`（教育类，来源 `vibelab.yaml` 第 47–49 行）；网页表单可多选最多 10 个字典大类标签，自定义标签每个 ≤10 字符（如 `描红`、`临摹`）；`PICO Space Pro` 作为自定义标签为 14 字符，超过网页自定义 ≤10 字符口径，建议只放入关键词字段而非自定义标签（来源：`docs/VIBELAB_RULES.md` 字段表）。关键词条数/长度上限以当期后台为准（待核）。

## 6. 首发版本说明（v0.1.0，用户可见）

- 一句话版（短更新字段）：

> TraceSpace 0.1.0 首发：PICO Space Pro 离线 MR 临摹投影台——16 张原创线稿与多通道选图、左上/右上/左下三点标定与 A4 100 mm 校准格、米制投影与透明度/大小/旋转/五色/边缘增强调整、双窗实时同步、锚点跨会话恢复、练习计时、中英双语与无障碍开关；全离线、无账号、仅申请空间数据权限。

- 完整条目版（按当前代码状态改写 `vibelab.yaml` `version.notes`）：

> **临摹台 TraceSpace v0.1.0 首发**
> - W1 图库台：16 张程序化原创线稿（9 类分类标签）自适应网格；SAF 相册（含 U 盘）、系统分享、GazeDrop 收件目录与私有副本导入；取消选择与损坏图片错误态区分；导入解码长边 ≤2048 采样与失败回滚。
> - W1 校准页：设备本地渲染 A4 300 dpi（2480×3508）100 mm 校准格（四个 L 标记、10 mm 网格、0–100 mm 尺），经 FileProvider / 系统分享导出；页内三步打印与核对指引中英双语。
> - W2 调整控制台：透明度 0–100%、大小 25–200%、旋转 ±180°（滑块 + 步进 + 键盘 ±1°/Shift ±5°）、五色线稿、Sobel 边缘增强强度、隐藏（H）、锁定（L）、重标二次确认（R）、Esc 关闭；与 W1 共享进程级控制器实时同步。
> - TracePaperStage MR 舞台：PICO PlaneTracking 平面订阅与 3.5 s 快照竞争、50 ms 头姿循环、头部 8 m 射线 3D 开口准星、三 AttachmentPanel 米制纸面叠加（1 mm 抬升、旋转保比例、五色着色/增强位图）；三点标定状态机含拒绝与失效语义、1.8 s 反馈窗、10 s 头姿宽限；标定档案原子存储、跨会话恢复与失效落盘。
> - 体验与无障碍：默认简体中文 / 一键 English；白色液态玻璃 + Jade 暖纸主题；实底面板、大字号、减少动效、触觉/音效/准星开关；≤20 ms 提交时刻触觉与 CC0 合成提示音；可点区域 ≥ 60 dp；Android 13+ 返回路由（W2 → Stage → 页面 → 退出）。
> - 隐私：完全离线、无账号、无 INTERNET、无统计/广告 SDK；仅声明 SPATIAL_DATA；中英双语隐私政策（仓库 `PRIVACY.md` 与应用内「设置 → 关于 → 隐私政策」）。
> - 质量：仓库记录 25 个测试类 / 185 个 JVM 用例（0 failures / 0 errors / 0 skipped，含 Roborazzi 真实 Compose 截图与 Stage 桥接/布局/跟踪测试）；JDK 21 离线 `assembleRelease` 成功，release APK 24.44 MiB（arm64-v8a，16 KB 页对齐），官方 `vibelab_check.py` 汇总 PASS 27 / WARN 1 / FAIL 0；物料脚本 76 个 Python 测试通过、图标 R1001 检查 OK。

- 依据：`vibelab.yaml` `version.notes`（注意：已提交版该字段仍写「14 测试类 102 用例」的上一轮数字，更新建议见 §三待核）、`README.md`「构建与测试」与「当前进度」MR 接线轮、`store/README.md`。测试数字为 2026-12-04 仓库记录，提交前若重跑请以最新结果为准（待核）。

## 7. 审核员备注（review notes，建议 ≤1000 字符）

### 7.1 可直接粘贴版（中文，实测 510 字符，符合 ≤1000）

> 审核员您好。TraceSpace 临摹台 v0.1.0（io.github.boulea7.tracespace）是 PICO Space Pro 离线 MR 临摹投影应用（Kotlin+PICO Spatial SDK 6.3.4，arm64-v8a，minSdk32/targetSdk35）。全离线、无账号、无 INTERNET；仅声明 com.picovr.permission.SPATIAL_DATA 用于本机平面/头姿标定，透视由系统合成、不读相机帧。
> 三点标定复现：1) W1 图库选内置线稿（默认银杏叶）或经 SAF/U盘/分享/GazeDrop 导入图，点「开始标定」并授予空间数据权限；2) 进入 MR 舞台后缓慢环顾，待平面识别、开口准星对准纸面或墙面；3) 按 HUD 引导依次取三个 L 角：①左上角 ②右上角 ③左下角——头射线准星对准角点后按扳机/捏合或 Space/Enter 立即取点，或用 3 秒倒计时自动取点；被拒（无平面/姿态过期/跨平面/间距 2cm–3m/不直角/重合）时按双语提示重取当前角，已取角保留；4) 第三点通过后图层按真实米制尺寸投影并给成功反馈；5) W2 控制台调透明度 0–100%、大小 25–200%、旋转 ±180°（1° 步进）、五色线稿与边缘增强，可隐藏/锁定；标定档案保存并跨会话恢复（表面移动>1mm 或头姿中断>10s 提示重标）。也可在 W1 校准页打印 A4 100mm 校准格（100% 打印、核对格边 100mm），以印刷 L 角取点。B/Esc 逐级关闭。detail-1 为标注「示意」的合成图，detail-2..7 为 JVM 真实界面帧。联系 {{联系邮箱}}；隐私 {{隐私政策网址}}。

- 字符数：510（Python `len()` 按 Unicode code point 计，占位符原样计入），在 `docs/VIBELAB_RULES.md` 记录的 `review_notes` ≤1000 字符内；粘贴前请按后台实际计数复核。仓库 `vibelab.yaml` 现有 `review_notes` 为 864 字符的上一轮版本（描述 Stage 为「准星 + HUD 外壳」，未反映已接线运行时），建议用本节替换，替换前见 §三待核第 2 条。

### 7.2 平面标定三个角点：复现步骤详版（供测试脚本 / 人工审核）

前置准备：PICO Space Pro 真机与 0.1.0 APK；一张平整 A4 白纸（或先在 W1「校准页」导出并打印 100 mm 校准格）置于桌面或墙面，光照均匀；周围留出安全活动空间。

1. **启动与选图**：启动后进入 W1 图库台（`MainPlanarWindow`，默认 1120×820 dp）。首屏为 16 张原创线稿自适应网格，默认选中「银杏叶 / Ginkgo Leaf」。点选任一内置线稿，或经 SAF 选择图片（U 盘 / 文档提供方同走 SAF）、用系统分享把图片发送到 TraceSpace（Manifest 注册 `ACTION_SEND`/`ACTION_VIEW` 且 `mimeType="image/*"`）、或从 GazeDrop 收件目录选择。取消系统选择器不应出现错误条；损坏图片显示不可读且不替换当前参考（来源：`vibelab.yaml` 现有 review_notes、`README.md` 评审修复轮）。
2. **发起标定与授权**：点底部单一主 CTA「开始标定」（60 dp 高）。应用先查 `com.picovr.permission.SPATIAL_DATA`：未授予时弹系统权限请求；拒绝后 HUD/W1 显示「空间数据权限已关闭，请退出后重新授权」与「打开系统设置」引导；图库、导入、校准页等非 MR 功能不受影响（来源：`docs/RUNTIME_WIRING.md` §5、`TraceCopy.kt` `PERMISSION_*`、根 `PRIVACY.md` §3）。
3. **等待平面识别**：进入 `TracePaperStage`（`Stage(id="TracePaperStage", immersion=Immersion(0,0,100))`，Mixed 风格）。HUD 副标题为「缓慢环顾，让头显识别纸面或墙面」；状态「正在启动平面跟踪…」期间保持缓慢环顾，使 PICO PlaneTracking 订阅到纸面 / 墙面平面（来源：`TraceCopy.kt` `STAGE_WAIT_PLANES`/`STAGE_HUD_SUBTITLE`、`RUNTIME_WIRING.md` §1、§5）。
4. **第 1 角 · 左上角（AIM_TL，角点 1/3 流程起点）**：HUD 状态句「请将准星对准纸面或墙面的左上角。」（键 `calib_aim_tl`）。用头部 8 m 射线驱动的四段双色开口 3D 准星对准纸张左上角；准星命中平面后取点。取点路径等价：手柄扳机、捏合、键盘 Space/Enter 立即取点；或点「开始倒计时」，3 秒倒计时（「3 秒后取点」）到点自动取点（来源：`CoreModel.kt` `CalibrationStep.AIM_TL`、`TraceCopy.kt` `cornerName`/`status`、`RUNTIME_WIRING.md` §1–2、`STAGE_MARK_HINT`）。
5. **第 2 角 · 右上角（AIM_TR）**：第 1 点有效后步骤推进，提示变为「请将准星对准纸面或墙面的右上角。」（`calib_aim_tr`），同样对准右上角取点。
6. **第 3 角 · 左下角（AIM_BL）**：再推进到「请将准星对准纸面或墙面的左下角。」（`calib_aim_bl`）。第三点确定另一条纸边，状态机校验两纸边接近直角（偏斜超过冻结容差返回 `SKEW_NOT_RIGHT`，提示「请对准左下角，让两条纸边接近直角」）。三步顺序与校准页文案一致：「Calibration marks the top-left, top-right and bottom-left L marks in order. All three must lie on one plane」（`TraceCopy.kt` `CAL_STEP3_BODY`）。
7. **完成与投影**：第三点通过后状态为 `CALIB_DONE`，文案「纸面已定位，可在控制台微调图层。」；触发一次 ≤20 ms 触觉与轻音成功反馈（设置可关）。`StageScene` 以三个 `AttachmentPanel` 按 `PaperFrame` 米制尺寸放置参考图（法线抬 1 mm、`scale=frame/0.5 m` 拟合、旋转保比例）（来源：`RUNTIME_WIRING.md` §3、`core/Geometry.kt` `PaperFrame`/`CalibrationConstants`）。
8. **调整与锁定**：点 HUD「调整控制台」或 W1 顶栏「调整窗」打开 W2（`tracespace_console`，620×720 dp）：透明度 0–100%（默认 62%）、大小 25–200%、旋转 ±180°（1° 步进；键盘 ←/→，Shift ±5°）、五色墨线、边缘增强强度 0–100；H 隐藏参考、L 锁定（锁定后变换/配色/重标禁用，仅隐藏/解锁可用）、R 重标（3 秒二次确认）、Esc 关闭。W1 摘要与 W2 实时同步（来源：`CoreModel.kt` `AdjustmentLimits`、`README.md`「窗口与界面结构」）。
9. **保存与恢复**：成功后写 `CalibrationProfile`（首个取点 anchorId、basis 四向量基线、三点锚点局部坐标、米制 frame、当前调整项，schemaVersion=1），经 `profiles.json` 原子 tmp→fsync→rename + `.bak` 轮转落盘。再次进入 Stage：同一锚点仍在、basis 任一轴位移 ≤1 mm、三点仍被当前索引三角形覆盖时自动恢复并显示「已恢复上次标定，如不对请重新标定」；校验失败则静默回到三点标定。运行中锚点移除 / 表面移动 >1 mm / 三点不覆盖 / 头姿连续中断 >10 s，分别显示对应失效句并落盘失效档案（来源：`RUNTIME_WIRING.md` §4、`CoreModel.kt` `CalibrationError`、`README.md` 领域核心表）。
10. **替代路径 · 打印 A4 100 mm 校准格**：W1「校准页」三步指引——① 打印选「实际大小 / 100%」、关闭「适应页面」；② 打印后测量格边应为 100 mm，误差 >2 mm 重印或标定后用大小补偿；③ 按顺序标三个 L 角。点「分享校准页 PNG」在设备本地渲染 A4 300 dpi（2480×3508；100 mm 框 = 1181 px，由 `CalibrationSheetSpecTest` 锁定），经 FileProvider / 系统分享导出（可经 GazeDrop 发电脑打印）。打印后以印刷的左上 / 右上 / 左下 L 标记作为步骤 4–6 的对准目标（来源：`TraceCopy.kt` `CAL_SHEET_*`/`SHEET_*`、`README.md` 测试段）。

### 7.3 取点拒绝 / 失效原因与复现处理

| 原因码（`CoreModel.kt`） | 双语提示要点（`TraceCopy.kt`） | 审核复现与处理 |
| --- | --- | --- |
| `NO_SURFACE` | 让准星落在已识别平面上再取点 | 准星未命中平面；缓慢环顾等平面识别后把准星移到纸面 |
| `POSE_STALE` | 头部姿态数据过期（>300 ms），保持头部稳定 | 稳住头显后重新取点 |
| `CROSS_PLANE` | 三个角必须属于同一张纸或同一面墙 | 换同一平面上的角点重取当前步 |
| `EDGE_RANGE` | 两角间距须为 2 cm–3 m | 改用尺寸合适的纸面或调整距离 |
| `SKEW_NOT_RIGHT` | 请对准左下角，让两条纸边接近直角（偏斜容差 42%） | 重取第 3 角左下角 |
| `HEIGHT_RANGE` | 纸边高度须为 2 cm–3 m | 调整纸面 / 距离后重取 |
| `DUPLICATE_POINT` | 两个角点重合，换一个角 | 选不同角点 |
| `ANCHOR_REMOVED` / `ANCHOR_MOVED`（>1 mm）/ `POINTS_NOT_COVERED` / `POSE_LOST`（>10 s） | 标定失效，请重新标定 | 按引导重走三点；已完成 frame 会立即隐藏叠加层 |

- 反馈语义：单次取点被拒只发 1.8 s 反馈窗、不回退步骤、已取角保留（`RUNTIME_WIRING.md` §2）。
- 审核注意：商店 `detail-1.jpg` 是常驻「示意 / Illustration」徽标的程序合成 MR 图（非真机截图），`detail-2..7.jpg` 是 Roborazzi/Robolectric 在 JVM 渲染的真实 Compose 帧；请勿把合成图当作真机捕获核验。真机精度（打印 100 mm 格误差 ≤3 mm、偏差 ≤5 mm）与 30 分钟 soak 为开发方设备验收里程碑，截至 2026-12-04 仓库记录尚未勾选完成（`README.md` 待办项）；若审核机跟踪不可用，应用显示 `NO_TRACKING`/`UNAVAILABLE` 完整句并可退出，不提供手动坐标假标定（`RUNTIME_WIRING.md` §5）。

## 8. 年龄分级要点（分级问卷填报参考）

| 问卷维度 | 应用实际情况（可核实） | 建议填报口径 |
| --- | --- | --- |
| 暴力 / 血腥 | 无任何暴力、战斗、伤害画面或描写；内容为线稿临摹与绘画工具 | 无 |
| 色情 / 裸露 | 无；界面为图库、校准、控制台与 MR 投影 | 无 |
| 恐怖 / 惊悚 | 无惊吓画面；MR 透视由系统彩色 VST 合成，引导语为中性操作提示；反馈为 ≤20 ms 短触觉与轻柔合成音 | 无 |
| 语言 / 脏话 | 无用户聊天或 UGC 文本；界面文案为中英双语操作说明，无粗口 | 无 |
| 毒品 / 烟酒 | 无 | 无 |
| 赌博 / 抽奖 / 概率 | 无 | 无 |
| 广告 / 内购 / 付费 | v0.1.0 无广告、无内购、无订阅、无商业化代码路径（README/vibelab 无 monetization 声明） | 无广告、无内购 |
| 用户生成内容 / 社交 | 用户导入图片仅复制到本机私有目录；无账号、无聊天、无多人、无公开展示；唯一外发是用户主动经系统分享面板导出校准页 PNG | 无交互型 UGC / 无社交 |
| 网络与数据收集 | 无 INTERNET 权限、全离线；无统计 / 崩溃上报 / 广告 SDK；`allowBackup="false"` | 不收集个人数据 |
| 特殊题材 / 内容来源 | 16 张内置线稿均为项目原创通用纹样（植物、动物、风景、建筑、器物、几何、趣味），含「小机器人」「简笔恐龙」等原创通用形象，不对应任何第三方游戏 / 影视角色；Apache-2.0 | 按「教育 / 绘画工具」类别如实填报；建议全年龄 |
| 现实空间使用 | MR 透视与 Stage 要求用户在真实桌面 / 墙面附近操作；应用内有安全操作语境但无强制边界系统（待核：PICO 系统边界是否覆盖） | 可在审核备注说明建议在开阔安全空间使用 |

- 建议结论：**全年龄**（对应 IARC 常见 3+ / Everyone 口径；应用官方标签为教育类 `vibelab_server_vibe_app_tag_education`）。PICO 后台年龄分级问卷选项与最终评级以提交时后台 / IARC 结果为准（待核）；中国区 Vibe Lab 作品适用实名 / 防沉迷等合规要求（来源：`docs/VIBELAB_RULES.md` 引本地调研 `creator-platforms.md`），具体以平台当期规则为准。

## 9. 权限说明（权限声明 / 隐私问卷口径）

| 权限或能力 | 是否申请 | 事实依据与说明 |
| --- | --- | --- |
| `android.permission.INTERNET`（网络访问） | 否 | `AndroidManifest.xml` 未声明；根 `PRIVACY.md` §1 与 `TraceCopy.kt` `PRIVACY_BODY` 均声明无 INTERNET、飞行模式主流程可用 |
| `com.picovr.permission.SPATIAL_DATA`（PICO 空间数据） | 是（唯一运行时权限） | Manifest 第 14 行声明；仅用于设备端识别纸面 / 墙面平面与索引网格、获取头姿做三点标定 / 新鲜度校验 / 锚点恢复、判断表面移动失效（根 `PRIVACY.md` §3、`RUNTIME_WIRING.md` §5）。W1「开始标定」时经 `rememberStageLauncher` 先查权限再请求；拒绝后非 MR 功能正常，仅标定不可用并引导系统设置 |
| `android.hardware.vr.headtracking`（uses-feature） | 声明但 `required="false"` | Manifest 第 4–7 行；头追为能力特性而非权限，无该能力时走降级提示 |
| 相机权限（`CAMERA`） | 否 | Manifest 无 CAMERA；注释明确彩色透视由系统 VST 合成，应用不读取相机帧（Manifest 注释、`PRIVACY.md` §1/§3） |
| 存储全量权限（`READ/WRITE_EXTERNAL_STORAGE`、`MANAGE_EXTERNAL_STORAGE`） | 否 | 选图走系统 SAF（含 U 盘 / 文档提供方）；校准页导出走 `androidx.core.content.FileProvider`（authority `io.github.boulea7.tracespace.fileprovider`，`exported=false`、`grantUriPermissions=true`）与系统分享面板 |
| 麦克风 / 位置 / 通讯录 / 电话 / 短信 | 否 | Manifest 未声明，代码无相关调用路径 |
| `android.permission.VIBRATE` | 否 | release 合并清单仅含 SPATIAL_DATA 与 AndroidX 生成的 DYNAMIC_RECEIVER 两项；触觉经 PICO Spatial SDK 手柄触觉接口实现，遵循「仅刻意提交触发 ≤20 ms 脉冲、悬停零反馈」 |
| `io.github.boulea7.tracespace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | 构建自动生成 | release 合并清单 `app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml` 实测存在；AndroidX 生成、signature 保护级别，非向用户申请的运行时权限 |
| 数据存储 | 仅应用私有目录 | 导入图 `files/tracespace/references/<id>.<ext>`、缩略图 `cache/thumb/<id>.png`；`settings/library/profiles/practice.json` 经 `JsonFileStore` 原子 tmp→fsync→rename + `.bak` 轮转；`android:allowBackup="false"`（根 `PRIVACY.md` §2、`README.md` 领域核心 `Store.kt`） |
| 数据收集 / 第三方 SDK | 无收集 | 无账号、无统计 / 崩溃上报 / 广告 SDK、无网络请求；PICO Spatial SDK 6.3.4 为运行时平台能力（窗口 / Stage / 平面跟踪 / 设计组件 / 系统音效），适用 PICO 许可与设备条款；测试依赖（JUnit/Roborazzi/Robolectric）仅 `testImplementation`，不进 APK |
| 隐私政策 | 待填 | `{{隐私政策网址}}`（创作者提供）；仓库已有中英双语 `PRIVACY.md`（2026-12-04 更新）与应用内隐私页（设置 → 关于 → 隐私政策），可直接作为政策文本并托管到 `{{隐私政策网址}}` |

- 给审核 / 隐私问卷的一句话口径：**本应用全离线、无账号、不申请网络或相机 / 存储权限；唯一运行时权限 `com.picovr.permission.SPATIAL_DATA` 仅在设备本地用于三点标定与锚点恢复，空间数据与图片不离开头显、不与第三方共享。**

## 10. 详情图标题（海报与详情图图内标题 / 图注）

现有物料（规格与画面来源：`tracespace-xr/store/README.md`、`tracespace-xr/vibelab.yaml`；文件均在 `tracespace-xr/store/`，上传组 1–7 叙事顺序固定）：

| 物料文件（2560×1440 JPG） | 实际画面（可核实） | 建议主标题（图内大字） | 建议图注 / 副标题 |
| --- | --- | --- | --- |
| `poster-2560x1440.jpg`（宽海报，必填） | 真实 W1 中文库帧 contain 取景（2240×1640 真实 Compose 帧）+ 暖纸玻璃版式与买家卖点 chip；脚本 `tools/make_poster.py` 生成 | **临摹台 TraceSpace** | 选图 → 校准格 → 三点标定 → 描图 · Pick · Calibrate · Trace in MR |
| `detail-1.jpg` | 程序合成 MR 示意图：程序纸面 + 同源银杏线稿透视、L 角标记、开口准星；常驻中英「示意 / Illustration」徽标（`tools/make_mr_composite.py`，非真机截图） | **三个角，把线稿对齐到真实尺寸** | MR 效果示意（程序合成，非真机截图）：左上 → 右上 → 左下三点 L 角标定 |
| `detail-2.jpg` | W1 图库中文真实 JVM 帧：Adaptive 网格 16 张原创线稿（银杏选中带 Jade 勾）、来源筛选行（全部 / 内置线稿 / 我的导入）与卡片分类徽标、底部选中参考 Dock 与「开始标定」 | **16 张原创线稿，开箱即描** | 植物 / 传统纹样 / 动物 / 风景 / 建筑 / 器物 / 几何 / 趣味；也支持相册、U 盘、系统分享与 GazeDrop 选图 |
| `detail-3.jpg` | W1 图库 English 真实帧：全英文 chrome、卡片英文名、`Original` 来源徽标、分类 Plants / Traditional pattern / Animals 等 | **Two Languages, One Tracing Desk** | 默认简体中文，一键切换 English；16 original line arts with full localization |
| `detail-4.jpg` | TracePaperStage 三点标定 HUD 真实帧（AIM_TR 态、角点进度右对齐、四段双色准星、556 dp 玻璃 HUD 含「调整控制台 / 退出舞台」） | **三点标定：左上 · 右上 · 左下** | 头部射线准星 + 扳机 / 捏合 / Space / 3 秒倒计时取点；无效取点双语提示并保留已取角 |
| `detail-5.jpg` | W2 控制台调整态真实帧（标定中徽标 + 不透明度 72% / 大小 115% / 旋转 -12° 滑块与实时数值） | **透明度 · 大小 · 旋转，实时微调** | 缩放 25–200%、旋转 ±180° 1° 步进（Shift ±5°）；W1 与 W2 共享状态实时同步 |
| `detail-6.jpg` | W2 配色 / 边缘增强 / 操作行真实帧：五色板（朱红选中）、线稿增强开关与强度 64%、隐藏 / 锁定 / 重新标定行 | **五色墨线与边缘提取增强** | Sobel 边缘增强把图片转为透明底墨线；隐藏参考即可检查纸上真实笔迹 |
| `detail-7.jpg` | W2 锁定态真实帧：琥珀横幅「已锁定：变换控件已禁用，可隐藏参考图或解锁。」、禁用滑块与变灰数值（132 px 滚动取景） | **锁定防误触，描图更安心** | 锁定后变换 / 配色 / 重标禁用；隐藏、解锁与跟踪失效检测不受影响 |
| `square-poster-1024.jpg`（1024×1024，赛事方海报） | 品牌版式 + 当前 `icon-1024.jpg` 与真实库帧；`tools/make_poster.py` 生成 | **临摹台** | MR 空间临摹投影台 · TraceSpace（PICO Space Program 参赛作品） |

- 品牌与字体口径：品牌强调色 Jade `#1B6458`，暖纸色 `#F7F4EC` / 背景渐变 `#FCFAF5 → #E2ECE5`；物料使用随仓 OFL 许可 Noto Sans SC（`tools/fonts/NotoSansSC-VF.ttf`，SIL OFL 1.1）；图标为 `tools/draw_icon_source.py` 手绘原创白色玻璃描图纸 + Jade 三角 + 三点圆点，经 `tools/make_icon.py` 生成 R1001 三层图标并通过 `--check`（FAIL=0 WARN=0）。
- 物料真实性口径：`detail-1` 必须保留「示意 / Illustration」徽标，不得改标为真机截图；待 PICO Space Pro 真机 2560×1440 捕获（hook → 选图 → 校准页 → 三点 → 描图 → 双窗）完成后，可新增 detail 槽位替换 / 补充，图内标题可沿用本表（来源：`store/README.md`「Before submission (device milestone)」）。

---

# 二、English Copy

## 1. App Name

- Primary (exact `vibelab.yaml` `app.name`, 14 code points, within the 50-char limit): **临摹台 TraceSpace**
- English storefront name: **TraceSpace** (README title and poster `--title-en "TraceSpace"`; source: `tracespace-xr/README.md`, `tracespace-xr/store/README.md`)
- Descriptive alternative (27 chars): **TraceSpace: MR Tracing Desk**
- Package name (for review / forms, not the display name): `io.github.boulea7.tracespace` (source: `README.md` opening, root `PRIVACY.md`)

## 2. Subtitle / Tagline

- Primary English tagline (74 characters, within the 80-char limit):

> TraceSpace: pick a line art, mark three corners, trace at real size in MR.

- Alternative (79 characters):

> TraceSpace: three-corner calibration projects line art onto paper at real size.

- Chinese master slogan (34 characters, already in `vibelab.yaml`): `MR 空间临摹投影台：选图、三点标定，把线稿按真实尺寸投到纸面描红。`
- Basis: pick / three-point calibration / metric-size projection / tracing from `vibelab.yaml` `app.slogan` and the README opening; English wording aligns with the poster caption "Pick · Calibrate · Trace in MR" (`store/README.md`).

## 3. Short Description

> An offline MR tracing projector for PICO Space Pro: pick one of 16 original line arts or your own image from Photos/SAF or a USB drive, then mark the top-left, top-right and bottom-left corners to align it to a real paper or wall at metric size. Tune opacity, scale, rotation, five ink colors and edge enhancement, and trace over the projection. Fully offline, no account, no network permission.

- Length: 395 characters. Targets the web form's short-description field; its current limit is not recorded in `docs/VIBELAB_RULES.md` (to be confirmed in the live backend). For the CLI one-line slogan use the 74-character tagline in §二.2.
- Basis: flow and corner order from `README.md` opening, `CoreModel.kt` `CalibrationStep` (TL → TR → BL) and `TraceCopy.kt` `CAL_STEP3_BODY`; offline stance from `README.md` "Privacy" and `PRIVACY.md` §1.

## 4. Long Description

### 4.1 Full web version (ready to paste)

> 【PICO Space Program Entry】
>
> **TraceSpace (临摹台)** is an offline MR spatial tracing and wall-mural layout projector built for PICO Space Pro. Choose a line drawing, mark three corners to register it onto a real sheet of paper or a wall, and the semi-transparent layer floats in front of you at true metric size — trace over it.
>
> **Pick your image: 16 original line arts or your own**
> - The app ships 16 procedurally drawn original line arts: Ginkgo Leaf, Sprouting Branch, Lotus, Koi, Swallow, Cat Profile, Rabbit, Mountain Sunrise, Cottage, Bicycle, Coffee Still Life, Mandala, Geometric Portrait, Robot Buddy, Little Dino and Flower Bouquet, across Plants, Traditional pattern, Animals, Landscape, Architecture, Objects, Pattern, Geometric and Fun categories — all Apache-2.0.
> - Import from the system Photos/SAF picker (including USB drives and document providers), via system share (send an image straight to TraceSpace), or from the GazeDrop inbox. Imported images are copied into app-private storage so they survive source-URI expiry; unreadable files show an error state and never replace the current reference.
>
> **Three-point calibration: three L corners, true size**
> - In the W1 library tap **Start calibration**, grant Spatial Data, and enter the color Mixed stage; look around slowly so the headset recognizes the paper or wall.
> - Follow the HUD to mark the three L corners in order: **top-left, top-right, bottom-left**. Aim the head-ray-driven open two-color 3D reticle at each corner and mark with controller trigger, pinch, or keyboard Space/Enter — or start the 3-second countdown for an automatic mark.
> - Strict geometry checks require all three marks on one plane, corner distances between 2 cm and 3 m, and the third point to make the two paper edges close to a right angle. Invalid marks return a bilingual reason (no surface, stale pose, cross-plane, edge out of range, skew, duplicate) while earlier corners are kept.
> - Prefer paper? The W1 calibration page renders and shares an A4 300 dpi 100 mm grid (four L marks, 10 mm grid, 0–100 mm ruler). Print at 100% actual size, verify the box edge is 100 mm, then use the printed corners for the same three-point flow.
> - Calibration profiles are saved and restored across sessions; if the surface moves more than 1 mm, the corners leave the plane, or head pose is interrupted for over 10 seconds, bilingual guidance asks you to recalibrate.
>
> **Adjust the overlay like real tracing paper**
> - Opacity 0–100% (default 62%), scale 25–200%, rotation ±180° in 1° steps (keyboard ←/→, Shift ±5°); five frozen ink colors, Sobel edge-extraction enhancement with strength control; hide the reference to inspect real strokes on paper; lock disables transform controls to prevent accidental changes; recalibration needs a 3-second second confirmation.
> - The W1 library desk (default 1120×820 dp) and the separate W2 console (620×720 dp) share one state controller, so sliders, values, badges and the W1 reference summary sync live; every touch target is at least 60 dp.
> - A pause-aware practice timer with stats (today / last 7 days / streak / totals) tracks your drawing practice.
>
> **Bilingual, accessible and private**
> - Simplified Chinese by default with one-tap English switching; a white liquid-glass interface in Jade (`#1B6458`) and warm-paper tones; Settings offers opaque panels (reduce transparency), large text (body 17→19 sp), reduce motion, and haptics / sound / reticle toggles. Haptics are graded pulses of at most 20 ms fired only on deliberate commits; hover gives no feedback.
> - Fully offline with no account, no INTERNET permission and no analytics or ad SDK. The only runtime permission is `com.picovr.permission.SPATIAL_DATA`, used on-device for plane and head-pose calibration; the app never reads camera frames — color passthrough is composited by the PICO system. Images, calibration profiles and practice records stay on the device.
>
> Publisher: {{发行主体}}　Contact email: {{联系邮箱}}　Privacy policy: {{隐私政策网址}} (bilingual privacy text: `PRIVACY.md` in the public repository)

- Basis: every feature and parameter maps to `README.md` (opening, progress, window structure, core model, privacy), `vibelab.yaml` (`app.description`/`version.notes`), `CoreModel.kt` (`CalibrationStep`, `CalibrationError`, `AdjustmentLimits`), `TraceCopy.kt` (bilingual prompts and the three sheet steps), `Library.kt` (the 16-art catalog) and root `PRIVACY.md`.
- Submission note: trim the web long copy to the live form limit if any (limit to be confirmed); for the CLI manifest use the Chinese ≤1000-character version quoted in §一.4.2 (the CLI description field accepts the Chinese Markdown block already in `vibelab.yaml`).

## 5. Keywords

- English keywords (paste into the keyword field, 16 terms):

`MR tracing` `trace drawing` `line art` `learn to draw` `wall mural sketch` `projection tracing` `three-point calibration` `AR drawing` `PICO Space Pro` `spatial MR` `sketch practice` `copy drawing` `original line art` `offline app` `no account` `bilingual Chinese English`

- Chinese keyword set (for the zh-CN storefront) is listed in §一.5: `MR 临摹` `临摹台` `描红` `线稿` `绘画练习` `墙绘起型` `投影临摹` `三点标定` `AR 描图` `手绘` `素描` `原创线稿` `离线应用` `中英双语` `PICO Space Pro` `空间计算` `教育绘画`.
- Basis: every term maps to a shipped feature or the positioning in README/vibelab/Library. The CLI manifest carries exactly one official preset tag `vibelab_server_vibe_app_tag_education`; the web form allows up to 10 dictionary category tags plus custom tags ≤10 characters each. `PICO Space Pro` is 14 characters and exceeds the web custom-tag ≤10 rule, so keep it in the keyword field rather than as a custom tag (source: `docs/VIBELAB_RULES.md` field table). Live keyword count/length limits are subject to the backend (to be confirmed).

## 6. First Release Notes (v0.1.0, user-facing)

- One-line version (short What's New field):

> TraceSpace 0.1.0 first release: an offline MR tracing projector for PICO Space Pro — 16 original line arts plus multi-channel image import, top-left/top-right/bottom-left three-point calibration and a printable A4 100 mm grid, metric projection with opacity/scale/rotation/five-ink/edge-enhancement controls, live dual-window sync, cross-session anchor restore, practice timer, bilingual UI and accessibility toggles. Fully offline with no account and only the Spatial Data permission.

- Full bullet version (user-facing rewrite of `vibelab.yaml` `version.notes` against the current code):

> **TraceSpace (临摹台) v0.1.0 — first release**
> - W1 library desk: adaptive grid of 16 procedural original line arts across 9 category labels; import via SAF Photos (incl. USB), system share and the GazeDrop inbox with private copies; distinct cancel vs. corrupt-image error states; import decode samples the long edge at ≤2048 with rollback.
> - W1 calibration sheet: on-device A4 300 dpi (2480×3508) 100 mm grid (four L marks, 10 mm grid, 0–100 mm ruler), exported through FileProvider / the system share sheet; bilingual three-step print-and-verify guide.
> - W2 console: opacity 0–100%, scale 25–200%, rotation ±180° (slider + steppers + keyboard ±1° / Shift ±5°), five ink colors, Sobel edge-enhancement strength, hide (H), lock (L), recalibrate with 3 s confirmation (R), Esc close; live sync with W1 via one process-level controller.
> - TracePaperStage MR stage: PICO PlaneTracking subscription with 3.5 s snapshot race handling, 50 ms head-pose loop, head-ray 8 m bounded 3D open reticle, three AttachmentPanel metric paper overlay (1 mm lift, rotation-preserving fit, color tint / enhanced bitmap); three-point state machine with rejection and invalidation semantics, 1.8 s feedback window, 10 s pose grace; atomic profile storage with cross-session restore and invalidation persistence.
> - Experience & accessibility: Simplified Chinese default with one-tap English; white liquid-glass theme with Jade / warm-paper tokens; opaque panels, large text, reduce motion, haptics / sound / reticle toggles; ≤20 ms commit haptics and CC0 synthesized cue; touch targets ≥ 60 dp; Android 13+ back routing (W2 → Stage → page → exit).
> - Privacy: fully offline, no account, no INTERNET, no analytics/ad SDK; only SPATIAL_DATA declared; bilingual privacy policy (`PRIVACY.md` in repo and in-app Settings → About → Privacy).
> - Quality: repository records 25 test classes / 185 JVM cases (0 failures / 0 errors / 0 skipped, including Roborazzi real-Compose screenshots and Stage bridge/layout/tracking tests); JDK 21 offline `assembleRelease` succeeds; release APK 24.44 MiB (arm64-v8a, 16 KB page alignment); official `vibelab_check.py` reports PASS 27 / WARN 1 / FAIL 0; 76 Python tool tests pass and the R1001 icon check is OK.

- Basis: `vibelab.yaml` `version.notes` (the committed field still carries the earlier round's "14 classes / 102 cases" wording; see §三 pending item 2), `README.md` "Build and test" and the MR-wiring progress entry, `store/README.md`. Figures are the repository's 2026-12-04 records; re-run before freeze if code changes (to be confirmed).

## 7. Reviewer Notes

### 7.1 Paste-ready English field note (compact, 696 code points, within the ≤1000 cap)

> Reviewers: TraceSpace v0.1.0 is an offline MR tracing app for PICO Space Pro. Fully offline, no account, no INTERNET; its only runtime permission is com.picovr.permission.SPATIAL_DATA for on-device plane/head-pose calibration; passthrough is system-composited and no camera frames are read.
> Three-corner path: (1) W1: pick a bundled line art or import via SAF/USB/share/GazeDrop; tap Start calibration and grant Spatial Data. (2) In the MR stage look around slowly until the paper/wall plane is recognized and the reticle rests on it. (3) Mark the three L corners in order - top-left, top-right, bottom-left - via trigger/pinch or Space/Enter; invalid marks show a bilingual reason and keep earlier corners. (4) The third mark projects the art at metric size with a success cue; W2 tunes opacity, scale, rotation, ink and edge enhancement, plus hide/lock and profile restore. Print the A4 100mm sheet at 100% for the same L corners; B/Esc step back. Contact {{联系邮箱}}; privacy {{隐私政策网址}}.

- Length note: the Chinese paste-ready note in §一.7.1 measures 510 code points and is the recommended text for the Chinese PICO backend / `vibelab.yaml` `review_notes` (cap 1000). This English compact note measures 696 code points (Python `len()` with the placeholder tokens left as-is; after replacing placeholders with real values, re-check the backend counter). The full English reproduction script follows in §二.7.2 for the kit document / English reviewers.

### 7.2 Three-corner planar calibration — full reproduction script (English)

Prerequisites: a PICO Space Pro headset with the 0.1.0 APK; a flat A4 sheet (or the printed W1 A4 100 mm grid) on a desk or wall with even lighting and clear space.

1. Launch to the W1 library desk (1120×820 dp): the adaptive grid shows 16 original line arts; Ginkgo Leaf is selected by default. Pick any bundled art, or import via SAF (Photos / USB / document providers), system share (`ACTION_SEND`/`ACTION_VIEW`, `image/*` in the Manifest) or the GazeDrop inbox. Cancelling the system picker must not show an error bar; an unreadable file shows an error and keeps the current reference.
2. Tap the bottom **Start calibration** CTA (60 dp). The app checks `com.picovr.permission.SPATIAL_DATA` and shows the system grant prompt if needed; denial shows a settings-guidance banner and leaves library/import/sheet features working (`RUNTIME_WIRING.md` §5; `TraceCopy.kt` `PERMISSION_*`; `PRIVACY.md` §3).
3. Enter `TracePaperStage` (`Stage(id="TracePaperStage", immersion=Immersion(0,0,100))`, Mixed). Follow the HUD subtitle "Look around slowly so the headset recognizes the paper or wall" until PlaneTracking subscribes to the surface (`STAGE_WAIT_PLANES`).
4. **Corner 1 — top-left (AIM_TL)**: the status line reads "Aim at the top-left corner of the paper or wall." Place the head-ray-driven open two-color 3D reticle on the sheet's top-left L corner and mark via trigger / pinch / Space / Enter, or start the 3-second countdown (`CoreModel.kt` `CalibrationStep`; `TraceCopy.kt` `cornerName`/`status`; `RUNTIME_WIRING.md` §1–2).
5. **Corner 2 — top-right (AIM_TR)**: after a valid first mark the prompt advances to "Aim at the top-right corner…"; mark the top-right corner the same way.
6. **Corner 3 — bottom-left (AIM_BL)**: the prompt advances to the bottom-left corner. This edge must make the two paper edges close to a right angle; skew beyond the frozen tolerance returns `SKEW_NOT_RIGHT` with "Aim at the bottom-left corner so the two paper edges are close to a right angle." The order matches the sheet guide: "Calibration marks the top-left, top-right and bottom-left L marks in order." (`CAL_STEP3_BODY`.)
7. **Complete and project**: the state becomes `CALIB_DONE` ("Paper located. Adjust the overlay below.") with one ≤20 ms haptic/soft cue; `StageScene` places the reference as metric `AttachmentPanel`s (1 mm normal lift, `scale=frame/0.5 m`, rotation-preserving fit; `RUNTIME_WIRING.md` §3).
8. **Adjust**: open W2 (`tracespace_console`, 620×720 dp) for opacity 0–100% (default 62%), scale 25–200%, rotation ±180° (1° steps; ←/→, Shift ±5°), five ink colors, enhancement 0–100; H hides, L locks (transforms/ink/recalibrate disabled), R recalibrates with 3 s confirmation, Esc closes; W1 and W2 stay in sync.
9. **Save/restore**: a `CalibrationProfile` (anchor id, basis baseline, local marks, metric frame, adjustments, schemaVersion=1) is atomically written to `profiles.json` with `.bak` rotation. On re-entry it restores when the same anchor exists, any basis axis moved ≤1 mm and the marks remain covered by current triangles; otherwise the flow silently stays at three-point calibration. Anchor removal, >1 mm surface move, uncovered marks or >10 s pose loss produce the matching bilingual invalidation sentence and persist the invalid profile (`RUNTIME_WIRING.md` §4; `CalibrationError`).
10. **Printed-sheet alternative**: in W1 open the calibration page — (1) print at Actual size / 100% with "Fit to page" off; (2) measure the box edge: it must be 100 mm (reprint if error >2 mm, or compensate with Scale after calibration); (3) mark the three L corners in order. Share Sheet PNG renders A4 300 dpi 2480×3508 (100 mm = 1181 px, locked by `CalibrationSheetSpecTest`) via FileProvider/system share (e.g. to a computer via GazeDrop); use the printed TL/TR/BL L marks as the targets in steps 4–6.

- Rejection codes and handling are tabulated in §一.7.3 (language-neutral code keys with Chinese/English prompt references): `NO_SURFACE`, `POSE_STALE` (>300 ms), `CROSS_PLANE`, `EDGE_RANGE` / `HEIGHT_RANGE` (2 cm–3 m), `SKEW_NOT_RIGHT` (42% tolerance), `DUPLICATE_POINT`, plus invalidation codes `ANCHOR_REMOVED`, `ANCHOR_MOVED` (>1 mm), `POINTS_NOT_COVERED`, `POSE_LOST` (>10 s). A rejected mark only opens the 1.8 s feedback window; the step and earlier marks are retained.
- Reviewer honesty note: `detail-1.jpg` is a procedural MR composite carrying a persistent "示意 / Illustration" badge (not a device capture); `detail-2..7.jpg` are real Compose frames rendered on the JVM with Roborazzi/Robolectric. Real-device PlaneTracking end-to-end, the printed 100 mm grid precision check (≤3 mm error / ≤5 mm deviation) and the 30-minute soak remain the team's pending device milestone per `README.md` (not checked off as of 2026-12-04); if tracking is unavailable on the review device, the app shows a complete `NO_TRACKING`/`UNAVAILABLE` message with exit and never fabricates manual coordinates (`RUNTIME_WIRING.md` §5).

## 8. Age Rating Points (questionnaire reference)

| Rating dimension | Actual state (verifiable) | Suggested answer |
| --- | --- | --- |
| Violence / gore | None; the app is a line-art tracing and drawing tool with no combat, injury or violent imagery/text | None |
| Sexual content / nudity | None; UI is a library, calibration, console and MR overlay | None |
| Horror / scares | None; neutral operation guidance, system color passthrough, ≤20 ms haptics and soft synthesized cues | None |
| Profanity / language | No chat or user text; bilingual UI copy contains no profanity | None |
| Drugs / alcohol / tobacco | None | None |
| Gambling / lottery / chance | None | None |
| Ads / in-app purchases / paid content | v0.1.0 has no ads, IAP, subscription or monetization code path (no monetization claim in README/vibelab) | No ads, no IAP |
| User-generated content / social | Imported images stay in app-private storage; no account, chat, multiplayer or public UGC; the only outbound action is the user-initiated system share of the calibration sheet PNG | No interactive UGC / no social |
| Network / data collection | No INTERNET permission, fully offline; no analytics/crash/ad SDK; `allowBackup="false"` | No personal data collected |
| Special themes / content sources | All 16 bundled line arts are project-original generic motifs (plants, animals, landscapes, architecture, objects, geometry, fun) including original generic "Robot Buddy" and "Little Dino"; they match no third-party game/film characters; Apache-2.0 | Answer as an education/drawing tool; likely all-ages |
| Real-world space use | MR passthrough and Stage use require a real desk/wall area; guidance assumes a safe clear space (whether the PICO system boundary covers this is to be confirmed) | Note "use in a clear, safe space" in reviewer notes if asked |

- Suggested conclusion: **Everyone / all-ages** (roughly the IARC 3+ band); the manifest tag is the education preset `vibelab_server_vibe_app_tag_education`. The final PICO questionnaire options and rating depend on the live backend / IARC result (to be confirmed); China-region Vibe Lab works apply real-name / anti-addiction compliance per `docs/VIBELAB_RULES.md`.

## 9. Permissions Statement (privacy questionnaire wording)

| Permission / capability | Requested? | Evidence and explanation |
| --- | --- | --- |
| `android.permission.INTERNET` | No | Not declared in `AndroidManifest.xml`; root `PRIVACY.md` §1 and in-app `PRIVACY_BODY` state no INTERNET and airplane-mode main flow |
| `com.picovr.permission.SPATIAL_DATA` (PICO Spatial Data) | Yes — the only runtime permission | Manifest line 14; used solely on-device to detect paper/wall planes and indexed meshes, obtain head pose for 3-point calibration / freshness / anchor restore, and detect surface moves (root `PRIVACY.md` §3; `RUNTIME_WIRING.md` §5). Requested at W1 Start calibration via `rememberStageLauncher`; denial keeps non-MR features working and shows a settings guide |
| `android.hardware.vr.headtracking` (uses-feature) | Declared with `required="false"` | Manifest lines 4–7; a capability feature, not a runtime permission; unsupported devices get the tracking-unavailable message |
| Camera (`CAMERA`) | No | No CAMERA permission; the manifest comment states color passthrough is composited by the system VST and the app never reads camera frames |
| Broad storage (`READ/WRITE_EXTERNAL_STORAGE`, `MANAGE_EXTERNAL_STORAGE`) | No | Image picking uses system SAF (incl. USB/document providers); sheet export uses `androidx.core.content.FileProvider` (authority `io.github.boulea7.tracespace.fileprovider`, `exported=false`, `grantUriPermissions=true`) plus the system share sheet |
| Microphone / location / contacts / phone / SMS | No | Not declared; no such code paths |
| `android.permission.VIBRATE` | No | The release merged manifest contains only SPATIAL_DATA and the AndroidX-generated DYNAMIC_RECEIVER permission; haptics use the PICO Spatial SDK controller haptic API with a deliberate-commit-only ≤20 ms pulse policy and zero hover buzz |
| `io.github.boulea7.tracespace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | Build-generated | Present in `app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml`; AndroidX-generated, signature protection, not a user-facing runtime permission |
| On-device storage | App-private only | `files/tracespace/references/<id>.<ext>` and `cache/thumb/<id>.png` for imports; `settings/library/profiles/practice.json` via `JsonFileStore` atomic tmp→fsync→rename with `.bak` rotation; `android:allowBackup="false"` (root `PRIVACY.md` §2; README core `Store.kt`) |
| Data collection / third-party SDKs | None collected | No account, analytics, crash reporting or ad SDK and no network requests; PICO Spatial SDK 6.3.4 is a runtime platform capability under the PICO license/device terms; test dependencies (JUnit/Roborazzi/Robolectric) are `testImplementation` only and never packaged |
| Privacy policy | Placeholder | `{{隐私政策网址}}` to be supplied by the creator; the repo already ships a bilingual `PRIVACY.md` (updated 2026-12-04) and an in-app page (Settings → About → Privacy), suitable as the policy text hosted at `{{隐私政策网址}}` |

- One-line privacy statement for the review/privacy form: **The app is fully offline with no account and no network or camera/storage permissions; its only runtime permission, `com.picovr.permission.SPATIAL_DATA`, is used on-device for three-point calibration and anchor restore, and images plus spatial data never leave the headset or reach third parties.**

## 10. Detail Image Titles (in-image headlines / captions)

Committed assets (2560×1440 JPG; content and specs from `tracespace-xr/store/README.md` and `tracespace-xr/vibelab.yaml`; narrative order detail-1..7 fixed):

| Asset | Actual screen (verifiable) | Suggested headline | Suggested caption / subhead |
| --- | --- | --- | --- |
| `poster-2560x1440.jpg` (wide poster, required) | Real Chinese W1 library Compose frame (2240×1640) contain-fitted into a warm-glass layout with buyer chips; generated by `tools/make_poster.py` | **TraceSpace 临摹台** | Pick · Calibrate · Trace in MR · 选图 → 校准格 → 三点标定 → 描图 |
| `detail-1.jpg` | Procedural MR composite: procedural paper with the same ginkgo paths in perspective, L marks and reticle; persistent bilingual "示意 / Illustration" badge (`tools/make_mr_composite.py`; not a device capture) | **Three Corners, True-Size Alignment** | MR illustration (procedural composite, not a device capture): TL → TR → BL three L-corner calibration |
| `detail-2.jpg` | Real JVM Chinese W1 library frame: adaptive grid of 16 original line arts (Ginkgo selected with Jade check), source filter row (All / Line art / My imports) and category badges, bottom reference dock and Start calibration | **16 Original Line Arts, Ready to Trace** | Plants / Pattern / Animals / Landscape / Architecture / Objects / Geometry / Fun; plus Photos, USB, share and GazeDrop import |
| `detail-3.jpg` | Real JVM English W1 library frame: all-English chrome, English card names, `Original` badges, categories Plants / Traditional pattern / Animals | **Two Languages, One Tracing Desk** | Simplified Chinese by default, one-tap English; 16 original line arts fully localized |
| `detail-4.jpg` | Real Stage three-point HUD frame (AIM_TR state, right-aligned corner progress, open two-color reticle, 556 dp glass HUD with Console / Exit stage) | **Three-Point Calibration: TL · TR · BL** | Head-ray reticle with trigger / pinch / Space / 3 s countdown; bilingual rejection prompts keep earlier corners |
| `detail-5.jpg` | Real W2 adjusted-state frame (calibrating badge; opacity 72% / scale 115% / rotation -12° sliders with live values) | **Opacity · Scale · Rotation, Live** | Scale 25–200%, rotation ±180° in 1° steps (Shift ±5°); W1/W2 shared state sync |
| `detail-6.jpg` | Real W2 ink / enhancement / actions frame: five-color swatches (Vermilion selected), enhancement switch at 64%, Hide / Lock / Recalibrate row | **Five Ink Colors and Edge Enhancement** | Sobel edge extraction turns images into transparent-background ink lines; hide the reference to inspect real strokes |
| `detail-7.jpg` | Real W2 locked frame: amber banner "Locked: transform controls disabled; you can hide the reference or unlock.", disabled sliders and muted values (132 px scroll framing) | **Lock It Down, Trace Without Mis-taps** | Lock disables transforms / ink / recalibrate; hide, unlock and tracking-invalidation detection keep working |
| `square-poster-1024.jpg` (1024×1024, contest poster) | Brand layout embedding the current `icon-1024.jpg` and real library frame; `tools/make_poster.py` | **TraceSpace 临摹台** | MR spatial tracing projector · PICO Space Program entry |

- Brand/type notes: accent Jade `#1B6458`; warm paper `#F7F4EC` with background gradient `#FCFAF5 → #E2ECE5`; assets use the bundled OFL Noto Sans SC (`tools/fonts/NotoSansSC-VF.ttf`, SIL OFL 1.1); the icon is an original Pillow-drawn white-glass tracing sheet with Jade triangle and three calibration dots (`tools/draw_icon_source.py` → `tools/make_icon.py`), passing the R1001 `--check` (FAIL=0 WARN=0).
- Asset truthfulness: `detail-1` must keep its "示意 / Illustration" badge and must never be relabelled as a capture. Once real PICO Space Pro 2560×1440 captures exist (hook → pick → sheet → three-point → trace → dual window), add or replace detail slots using the headlines above (`store/README.md` device milestone).

---

# 三、来源与待核清单

## 已核实事实来源

1. `/Users/ln/Developer/Personal/tracespace-xr/README.md` — 产品定位、16 张原创线稿与导入通道、W1/W2/Stage 结构、三点标定与失效语义、测试数字（25 类 / 185 例）、构建产物（release APK 24.44 MiB）、自检结果（PASS 27 / WARN 1 / FAIL 0）、隐私与许可、真机待验收项。
2. `/Users/ln/Developer/Personal/tracespace-xr/vibelab.yaml` — `app.name`（临摹台 TraceSpace）、`slogan`（34 字符）、`description`（实测 509 字符）、标签 `vibelab_server_vibe_app_tag_education`、category=application、版本 0.1.0 与 notes、`review_notes`（864 字符旧版）、repo_url、tech_stack、features（仅 controller_support）、SDK BOM 6.3.4、三个窗口/Stage 尺寸与清单注释中的字段规则。
3. `/Users/ln/Developer/Personal/tracespace-xr/store/README.md` — 海报与 detail-1..7 规格（均 2560×1440 JPG ≤5 MiB）、每张图对应的真实 JVM Compose 帧画面、detail-1 合成图「示意」徽标口径、品牌色与 OFL 字体、再生命令与设备里程碑。
4. `/Users/ln/Developer/Personal/tracespace-xr/docs/RUNTIME_WIRING.md` — MR Stage 六段接线映射、取点唯一派发点与 CalibrationBridge、五类拒绝与 1.8 s/10 s 计时、调整参数作用、profile 保存/恢复/失效、跟踪不可用降级路径、JVM 与真机验证分层。
5. `/Users/ln/Developer/Personal/tracespace-xr/app/src/main/AndroidManifest.xml` — 仅声明 `com.picovr.permission.SPATIAL_DATA`；`uses-feature vr.headtracking required=false`；`allowBackup="false"`；`enableOnBackInvokedCallback`；MAIN/LAUNCHER 与 SEND/VIEW `image/*` intent-filter；MainPlanarWindow 1120×820 dp meta-data；FileProvider 配置；`pico.spatial.use_experimental_api=1`。
6. `/Users/ln/Developer/Personal/tracespace-xr/app/src/main/kotlin/io/github/boulea7/tracespace/core/CoreModel.kt` — `CalibrationStep` 顺序 AIM_TL→AIM_TR→AIM_BL（左上→右上→左下）、`CalibrationError` 全部原因码；冻结常量值（边限 2 cm–3 m、姿态 300 ms、漂移 1 mm、直角容差 0.42、恢复宽限 10 s）的权威对象 `CalibrationConstants` 与 `PaperFrame` 定义在同目录 `Geometry.kt`；`AdjustmentLimits`（透明度 0–1 默认 0.62、缩放 0.25–2、旋转 ±180 步进 1/Shift 5、增强 0–100）。
7. `/Users/ln/Developer/Personal/tracespace-xr/app/src/main/kotlin/io/github/boulea7/tracespace/i18n/TraceCopy.kt` — 中英角点名与进度、全部拒绝/失效完整句、校准页三步与 A4 300 dpi/2480×3508/100 mm 文案、Stage HUD 按键提示（Space/Enter、H/L/R/Esc）、权限说明、应用内隐私政策全文、设置项与无障碍文案。
8. `/Users/ln/Developer/Personal/tracespace-xr/app/src/main/kotlin/io/github/boulea7/tracespace/core/Library.kt` — 16 张内置线稿权威 id/中英名/分类清单与 Apache-2.0 许可、默认 `leaf-ginkgo`。
9. `/Users/ln/Developer/Personal/tracespace-xr/PRIVACY.md`（中英双语，最后更新 2026-12-04）— 离线/无账号/无遥测、权限唯一为 SPATIAL_DATA、本地数据路径、第三方组件、GitHub Issues 联系方式。
10. `/Users/ln/Developer/Personal/tracespace-xr/docs/VIBELAB_RULES.md`（规则基线 2026-12-04，引 PICO 官方文档 URL）— 名称 ≤50、slogan ≤80、简介/版本说明 ≤1000、review_notes ≤1000 code point、标签 10 个/自定义 ≤10 字符/CLI 恰好 1 预设、物料规格与官方链接（https://developer-cn.picoxr.com/document/distribute/upload-to-vibelab/ 、https://developer-cn.picoxr.com/document/distribute/pico-vibelab-requirements/ 、https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf ）。
11. `/Users/ln/Developer/Personal/tracespace-xr/app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml` — release 合并清单仅含 SPATIAL_DATA 与 `io.github.boulea7.tracespace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`；`app/build/outputs/apk/release/app-release-unsigned.apk` 存在。
12. 公开仓库 https://github.com/Boulea7/tracespace-xr — 2026-12-04 经 `gh repo view Boulea7/tracespace-xr` 核实 `visibility=PUBLIC`、`pushedAt=2026-12-04T05:04:13Z`，HTML 返回 200；本机仓 `origin` 指向该 URL，HEAD 为 `c9bacca chore: remove machine-specific paths before publishing`，工作树干净。

## 提交前待办 / 待核

1. 由创作者替换占位符：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`（当前联系渠道为公开仓库 Issues：https://github.com/Boulea7/tracespace-xr/issues ；隐私政策可直接托管仓库 `PRIVACY.md` 双语全文）。
2. **清单文案与代码状态不同步（建议提交前处理）**：已推送的 `vibelab.yaml` 中 `version.notes` 仍写「14 个测试类 102 个 JVM 用例」、`review_notes` 仍描述 Stage 为「开口准星 + 标定 HUD 外壳」；而 README 与 git 历史显示 MR 跟踪运行时已接线（提交 `0ef3d96`/`bd9b546`/`70c3e43`/`7ccce7c`/`5a5bcc6`），最新记录为 25 类 / 185 例、release 构建成功、自检 PASS 27/WARN 1/FAIL 0。建议用本文 §一.6 / §一.7.1 的更新文案同步 `vibelab.yaml` 后重新跑 `tools/vibelab_check.py` 与构建再冻结 SHA。
3. **真机验收未完成（仓库自列里程碑，本文不代验）**：PICO Space Pro 上 PlaneTracking 订阅与 3.5 s 快照竞争、三点倒计时/扳机/Space/裸手端到端、打印 100 mm 格实测误差 ≤3 mm / 偏差 ≤5 mm（亮白纸/深色卡纸/浅色墙面 × 光照）、3D 准星可见性、W2 开关 30 次、30 分钟 soak、force-stop 后 profile 恢复，以及真机 2560×1440 MR 截图替换/补充 `detail-1` 合成槽位；在真机证据完成前，商店文案不应宣称已通过真机精度验证。
4. **HUD 角点进度数字语义待核对**：`PaperStageScreen.kt` 第 342 行 `copy.cornerProgress(cornerIndex)` 传入 0 基 `cornerIndex`，故首步 AIM_TL 显示「角点 0/3」、AIM_TR 显示「角点 1/3」（与 `store/README.md` 对 detail-4 帧「AIM_TR 1/3」的记录一致）。若产品预期为 1 基「角点 1/3、2/3、3/3」，需改映射并重渲 `real-calibration-step-*.png` 与 detail-4；提交审核前建议在真机/截图上确认该读数。
5. PICO 开发者后台网页表单各字段（短描述上限、关键词条数/长度、标签选项、审核备注计数、详情图数量）与年龄分级问卷选项/最终评级，以提交时后台为准；本文引用的字符限制来自 `docs/VIBELAB_RULES.md`（证据基线 2026-12-04，转引官方文档）。
6. 测试与构建数字为 2026-12-04 仓库记录；若提交前重跑测试、改版本号或更新物料，同步更新 §一.6 / §二.6 与本清单。
7. 本文案包未使用任何第三方游戏或影视 IP 的名称、角色或美术；16 张内置线稿与全部商店物料为项目原创（Apache-2.0），标定数学对齐的 MIT 参考内核仅为代码快照（`third_party/tracing-kernel/`，不参与 APK 编译、不出现在商店素材中），提示音为 CC0 代码合成，字体为 OFL。
