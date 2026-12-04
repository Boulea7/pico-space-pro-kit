# 申报稿：抽象名画馆 Meme Museum

> 作品：**抽象名画馆 · 黄团修复师 / Meme Museum: Blob Restorer**
> 用途：PICO Space Program 2026（Space Program）报名表 + Vibe Lab 作品发布字段 + 第十一届金陀螺奖申报，可直接粘贴。
> 事实来源：只读核对仓库 `/Users/ln/Developer/Personal/meme-museum-xr/`（未修改）；赛事字段与素材规格依据 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/CONTEST_SUBMISSION_FLOW.md`（2026-12-04 核对）；Commit 口径依据 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`。
> 成稿日期：2026-12-04（北京时间）。所有功能、版本、数字、路径均来自仓库文件并标注出处；未实现的能力在第 12 节与操作说明中如实标注。
> 提交前必须由本人完成：官网报名弹窗的组长真实姓名 / 团队人数 / 团队名称 / 手机号 / 微信 / 邮箱；PICO SSO 登录后 Vibe Lab 表单核对与提交；提交当天最新 Commit ID；真机验收。本稿不含任何个人信息。

---

# 一、PICO Space Program 2026

## 1. 作品名

|  字段  | 填写值 | 仓库依据 |
| --- | --- | --- |
| 中文作品名 | 抽象名画馆 · 黄团修复师 | `vibelab.yaml` → `app.name` |
| 英文作品名 | Meme Museum: Blob Restorer | `README.md` 标题、`package.json` `description` |
| Vibe Lab 版本名称 | `0.1.0` | `vibelab.yaml` → `version.name`；`app/build.gradle.kts` `versionName = "0.1.0"`、`versionCode = 1` |
| 包名 / applicationId | `io.github.boulea7.mememuseum` | `app/build.gradle.kts`、`app/src/main/AndroidManifest.xml` |
| 内容分类（作品类型） | 游戏（Vibe Lab 枚举 `game`） | `vibelab.yaml` → `app.category: game` |

## 2. 一句话简介

官网报名弹窗「创意简介」字段（必填，maxlength 100 字），直接粘贴以下文本（实测 96 字符）：

```text
原创黄团把六幅公有领域名画涂成meme现场；玩家在PICO空间面板用找黄团、光序点灯、碎片拼图三类谜题逐一修复，集齐证书点亮美术馆。手柄射线点选、键盘可全程通关，中英双语、全程离线、坐姿防晕。
```

Vibe Lab「一句话简介」字段（必填，≤80 字符，列表页展示）使用仓库清单既有 slogan（`vibelab.yaml` → `app.slogan`，实测 46 字符）：

```text
在 PICO 空间面板修复六幅被黄团涂鸦的世界名画：三类谜题、中英双语、全程离线的坐姿解谜。
```

## 3. 作品介绍（300–500 字）

```text
抽象名画馆·黄团修复师是面向 PICO 空间平台的原创坐姿解谜游戏。原创黄团把六幅公有领域名画——蒙娜丽莎、星月夜、呐喊、戴珍珠耳环的少女、神奈川冲浪里、维纳斯的诞生——涂鸦成 meme 现场。玩家在环形 3D 画廊选站进入修复台，用三类谜题复原画作：找出画中躲藏的黄团（悬停 600ms 进度环或点击）、按编号点亮灯光序列、把碎片拖入槽位自动吸附；每幅修复后颁发含作者、年份、星级与用时的证书，六幅集齐解锁终章分享卡。空间设计按坐姿舒适基线：固定视点（眼高 1.50 米、画前 2.4 米）、传送淡入选站、无强制镜头运动，热区均 ≥60px，支持文字缩放与全键盘通关。技术上以零依赖 ES Modules + three.js r174 为核心，装入 PICO Spatial Compose 平面面板 WebView，经 WebViewAssetLoader 离线加载、不申请联网权限；四方法安全桥对接私有存档、系统语言与手柄震动（PICO 手柄触觉 API 优先、系统震动兜底）。代码 MIT 开源，199 个自动化测试全绿；图标、海报与七张详情图均为原创素材与真实截图，中英双语、全程离线。
```

字数自检：正文 499 字符（`python3 -I` `len()` 实测），其中汉字 315 个；按中文排版「字数」口径（汉字计字、拉丁词按词）约 350 字，落在 300–500 区间。事实依据：`README.md`「这是什么」「Android 宿主与 Vibe Lab 构建」、`docs/GDD.md` §10.1、`vibelab.yaml`。

## 4. 操作说明（编号步骤，含手柄 / 手势 / 眼动 / 键盘兜底）

适用形态：当前评审版本是 PICO Android Spatial 单平面面板应用（windowcontainer `MainPlanarWindow`，1280×720 dp，见 `app/src/main/AndroidManifest.xml`），游戏核心在面板内 WebView 中运行；PICO 手柄射线在面板上以指针事件驱动同一套输入（`vibelab.yaml` 构建注释、`web/input.mjs`）。桌面或移动浏览器以静态服务器打开仓库 `web/` 目录亦可完整试玩（`README.md`「本地运行」）。

1. **启动**：在 PICO 头显的 Vibe Lab 安装并打开作品；标题画面用手柄射线指向「开始修复」（有存档时显示「继续」），按 Trigger 确认。桌面端鼠标单击，或用 `Tab` 聚焦按钮后按 `Enter`/`Space`。
2. **画廊选站**：在环形 3D 画廊中移动射线或鼠标环视；悬停画框出现 600ms dwell 进度环，环填满自动进入修复台，也可按 Trigger 或单击直接进入；点选地面传送环或画廊地图（`M`）选站，或在画廊态按 `1`–`6` 直达六个画站。转场为 0.25s 白光淡入并落到固定坐姿视点。
3. **谜题一 · 找黄团**（《蒙娜丽莎》等站）：在画中搜索被涂鸦的黄团，射线或鼠标悬停目标约 600ms 使 dwell 环填满即确认，或直接 Trigger / 点击；可点热区按 ≥60px 设计并带标记。键盘：`Tab` 把焦点移到标记，`Enter`/`Space` 激活。
4. **谜题二 · 光序序列**（《星月夜》）：按序号 1→N 依次点亮光标记；画面有淡入路线、序号徽章与下一目标的呼吸脉冲。按错只记录错误次数并免费给出提示脉冲，不扣星、不锁死。键盘同样用 `Tab` + `Enter`/`Space`。
5. **谜题三 · 碎片拼图**（《呐喊》等站）：用射线或鼠标按住托盘碎片拖向淡淡的影子槽位，靠近正确槽位（2.4m 视距约 3°、桌面兜底 80px 半径）自动吸附，120ms 锁定并播放音效与触觉脉冲；放对后涂鸦层渐变为原画，全部完成触发光扫修复演出。键盘-only 协议：`Tab` 聚焦碎片 → `Enter`/`Space` 拾起 → `←` `↑` `→` `↓` 移动键盘光标（靠近正确槽位时光标高亮为可吸附）→ `Enter`/`Space` 放下 → `Esc` 取消拾起；焦点离开碎片自动取消。
6. **提示、星级与暂停**：卡住时点灯泡按钮或按 `H`（使用提示影响星级），闲置过久也会自动提示；每幅按提示使用情况评 1–3 星，序列按错、拼图放错仅统计 `wrongAttempts`。按手柄 Menu/Start 键（仅处理 `repeatCount == 0` 首次按下）或键盘 `P`/`Esc` 打开暂停菜单，可切换中/英文（`L` 或右上角 EN 按钮）、调节文字档位（`--text-scale` 全阶梯缩放）、重看引导、打开画廊地图（`M`）与证书图鉴（`C`）、查看应用内中英隐私政策。
7. **返回、存档与分享**：Android 宿主 Back 键（Android 13+ `OnBackInvokedCallback` 与 API 32 `onBackPressed` 双路径、250ms 合并）或 `Esc` 关闭最上层面板/模态；在标题画面按 Back 时宿主退出应用。进度、设置、证书自动存档（Android 经 `MemeMuseumHost` 桥写入应用私有 SharedPreferences，键限 `meme-museum:` 前缀；桥缺失时回退 localStorage，存档损坏自动备份）。设置内可导出/导入 JSON 存档、两次确认清除进度；六幅全部修复（终章 18/18 星）后可把 1080×1350 分享卡 PNG 经 MediaStore 真实写入 `Download/MemeMuseum/`，Web 侧仅在收到 `ok:true` 回调后提示成功。

**输入方式覆盖与诚实边界**（与 `vibelab.yaml` `build.features: [controller_support]` 一致；`AndroidManifest.xml` 未声明 HAND_TRACKING / EYE_TRACKING 权限）：

| 输入方式 | 本评审版本状态 | 实际操作与依据 |
| --- | --- | --- |
| PICO 手柄 | 已实现并接入 | 射线指向平面面板产生指针悬停/点击；Trigger = 点击、确认与拖拽；Menu/Start 开暂停，Back 关面板/退出（`LaunchActivity.kt`）；修复/吸附时优先经 PICO Spatial SDK 6.3.4 `LocalHandControllerHaptic` 发自定义脉冲（level 42、180Hz、时长经 `coerceToValidRange` 与 `HapticCuePolicy` 钳制），平台缺失回退系统 `Vibrator`，JS 桥震动钳制 0–100ms。真机马达与安装运行待头显验收（见第 12 节）。 |
| 手势 / 触屏 | 统一指针与触屏可用；未做手部追踪专属适配 | Web 核心基于 Pointer Events，支持触屏点按与拖拽（390px 宽度已无头浏览器实测）；PICO 平面面板的系统指针/触控可驱动同一协议。本版本未接入 PICO 手部追踪 SDK、无裸手 pinch / 手部射线，Vibe Lab 特性标签不勾选「手势追踪」。`docs/GDD.md` §11.3 的手势映射是路线图中沉浸式 WebXR 层的设计基线。 |
| 眼动 | 未实现 | 未接入眼动追踪、未声明 EYE_TRACKING；游戏内 600ms dwell 由指针悬停（鼠标 / 手柄射线 / 触屏指针）触发，不是眼动凝视。`docs/GDD.md` §11.4 的 gaze-only 完整通关为未来 XR 层设计，当前版本不提供眼动操作。 |
| 键盘兜底 | 已实现，键盘可全程通关 | 全局键 `1–6` 选站、`M` 地图、`C` 图鉴、`H` 提示、`L` 语言、`P`/`Esc` 暂停/关闭、`←/→` 转向；谜题内 `Tab` + `Enter/Space` 与方向键拖拽协议见步骤 3–5；全局快捷键不拦截按钮聚焦时的原生 `Space/Enter`（`web/input.mjs`、`README.md` 键盘表）。 |

## 5. 赛道与作品类型

- **官网报名弹窗「意向赛道」**：选择 **Spatial 空间应用创作**（表单值 `android`；对应技术方向 Android Kotlin Compose，Vibe Lab 技术栈选 Android Spatial）。
- **官方规则的作品类型**：`docs/VIBELAB_RULES.md` §8.1 依据官方规则 PDF（2026-12-04 核对，提交 `5c0a46a` 对齐）整理为三条赛道、四种作品类型；本作品属于第 1 类 **Android 空间应用**——「使用 Android Spatial SDK 开发的 PICO 空间应用（Kotlin Compose）」：仓库根即单一 Application 模块 `:app`，Kotlin + Jetpack Compose + PICO Spatial SDK BOM 6.3.4，宿主为 Spatial Compose `DefaultWindowContainer` 中的全屏 WebView。
- **Vibe Lab 表单映射**：内容分类 = 游戏（`app.category: game`）；技术栈 = Android Spatial（`build.tech_stack: android_spatial`）；特性标签 = 仅「支持手柄」（`build.features: [controller_support]`，不虚标手势/眼动/MR）；AI IDE/创作工具 = `Claude Code`；主要 AI 模型按 `vibelab.yaml` 记录为 `Claude Opus 5.5`（提交前由创作者本人按实际生产情况核对）；队友留空（`teammates: []`）。
- **不选其他赛道的依据**：工程中没有 Unity / Unreal 项目；沉浸式 WebXR 谜题层尚在路线图，`web/app.mjs` 仅在检测到真实 `bridge.openXR` 函数时才显示 `#btn-xr`，即使浏览器报告 `navigator.xr` 也不自动露出入口，避免进入无法在头显里玩谜题的 XR 画廊（`README.md` 路线图、`web/app.mjs` 第 1065–1076 行）。

## 6. 技术栈与版本

| 层次 | 技术与版本 | 仓库出处 |
| --- | --- | --- |
| Android 构建工具链 | Gradle wrapper 8.13；Android Gradle Plugin 8.13.2；Kotlin 2.1.20（含 Compose Compiler 插件）；Java/Kotlin 字节码 target 11 | `gradle/wrapper/gradle-wrapper.properties`、`gradle/libs.versions.toml`、`app/build.gradle.kts` |
| PICO Spatial SDK | `com.pico.spatial:bom:6.3.4`，使用 core / foundation / ui-platform / ui-foundation / ui-design / ui-sense / ui-tracking；SDK 6.3.4+ 实验 API 需 Manifest meta-data `pico.spatial.use_experimental_api=1` | `vibelab.yaml` `spatial.sdk`、`app/src/main/AndroidManifest.xml` |
| Android SDK / ABI | `compileSdk = 35`、`targetSdk = 35`、`minSdk = 32`；`abiFilters = arm64-v8a`；`useLegacyPackaging = false` 做 16 KB ELF 页对齐（自检器校验 `zipalign -P 16` / LOAD 段 ≥ 0x4000） | `app/build.gradle.kts`、`vibelab.yaml` `build` 扩展段 |
| 宿主 UI 与 Web 容器 | PICO Spatial Compose `DefaultWindowContainer` + 全屏 `WebView`；androidx.webkit 1.12.1（`WebViewAssetLoader`）、androidx.core-ktx 1.13.0、appcompat 1.6.1、annotation 1.7.0；JUnit 4.13.2 | `gradle/libs.versions.toml`、`app/build.gradle.kts`、`app/src/main/kotlin/io/github/boulea7/mememuseum/web/MemeMuseumWebView.kt` |
| 游戏核心 | 原生 ES Modules，无打包器、无 npm 运行时依赖；vendored three.js r174 ESM（MIT；`three.module.min.js` 与 `three.core.min.js` 拆分构建必须同时存在） | `web/`、`web/vendor/LICENSE-three.txt`、`package.json` |
| 语言与音频 | 简体中文默认 + en-US 全量双语（i18n 各 233 键 parity 测试）；CC0 采样 + Web Audio 合成团子音效，节点用完即断开 | `web/i18n.mjs`、`web/audio.mjs`、`README.md` |
| 质量与测试 | Web `node:test` 109 例（Node ≥ 20，`npm test`，零依赖不 npm install）；Kotlin JVM 单测 24 例（桥策略 14 + 触觉策略 + 下载策略 + Manifest 权限断言）；Python 工具套件 66 例（`vibelab_check` 44 + 图标管线 22，装 Pillow 时全跑）；`tools/vibelab_check.py` v1.2.0 结果 PASS 0 WARN；CI 含 JDK17 release 构建与全部测试 | `README.md` 测试节、`vibelab.yaml` `version.notes`/`review_notes`、`.github/workflows/ci.yml` |
| 版本 | versionName `0.1.0` / versionCode `1`，首个 Vibe Lab 参赛版本 | `app/build.gradle.kts`、`vibelab.yaml` |

## 7. 多窗口说明

- 本作品为**单窗口**空间应用：`AndroidManifest.xml` 仅声明一个 windowcontainer，id 为 `MainPlanarWindow`，`pico.spatial.windowcontainer.style = 1`（注释标明 1 = Form.Planar，2 = Form.Volumetric），默认尺寸 `1280x720 dp`（16:9，依据 `docs/GDD.md` §10.1 坐姿方案）；`vibelab.yaml` `spatial.containers` 也仅列 `MainPlanarWindow` 一个 planar 容器。
- WebView 显式 `setSupportMultipleWindows(false)`；`shouldOverrideUrlLoading` 只放行 `https://appassets.androidplatform.net/` 域名，其余导航一律拦截忽略；`allowFileAccess/allowContentAccess = false`。文件选择经 `WebChromeClient.onShowFileChooser` 回到 Web 的 `<input type=file>`，下载经 `DownloadListener` + `HostDownloadListener` 写 MediaStore，均不创建新的应用窗口。
- 不提供多面板、多窗口或多实例玩法；PICO 系统级多任务 / 窗口管理由操作系统负责。游戏内标题、HUD、设置、暂停、画廊地图、证书图鉴、模态对话框全部是同一面板内的 DOM 层。

## 8. 开源许可与素材版权

- **项目代码：MIT License**，`LICENSE` 版权行 `Copyright (c) 2026 Meme Museum: Blob Restorer contributors`；`package.json` 声明 `"license": "MIT"`。
- **three.js r174**：MIT，以 vendored 方式放在 `web/vendor/`，许可见 `web/vendor/LICENSE-three.txt`。
- **六幅名画**（蒙娜丽莎、星月夜、呐喊、戴珍珠耳环的少女、神奈川冲浪里、维纳斯的诞生）：公有领域 / PD-Art 扫描件（作者去世均超过 100 年），逐文件页核验记录在 `tools/paintings_metadata.json`，获取与重编码管线为 `tools/fetch_paintings.py`、`tools/process_paintings.py`；运行时叠加的黄团涂鸦层是程序化原创矢量（`web/vandal.mjs`）。
- **环境贴图、HDRI、GLB 模型、音频**：CC0 / 公有领域 dedications（来源含 Poly Haven、Kenney、OpenGameArt、Freesound）；海报中文字体使用随仓的 Noto Sans SC 可变字体（SIL OFL 1.1，许可随 `tools/fonts/`）。
- **原创角色「黄团」**为本项目原创黄色圆身团子（圆点眼、挤压拉伸动画、小礼帽），未使用任何现有卡通角色的名称或素材。
- 完整素材台账：`web/art/CREDITS.json`（实测 46 条记录，每条含 path / title / author / source_url / license / modifications / size_bytes）与人类可读中英对照清单 `ASSET_CREDITS.md`（128 行）。
- **隐私**：`PRIVACY.md` 为中英双语隐私政策，应用内「素材与许可 → 隐私政策」与设置入口可直接查看；游戏全程离线，无账号、无分析 / 广告 / 崩溃上报 SDK，不收集个人信息；唯一权限 `android.permission.VIBRATE`（安装时授予的普通权限），`android:allowBackup="false"`；清除全部进度可在设置内两次确认完成，卸载即删除本地数据。

## 9. 仓库地址

- GitHub 公开仓库：<https://github.com/Boulea7/meme-museum-xr>
- 2026-12-04 经 `gh repo view Boulea7/meme-museum-xr` 核实：`visibility = PUBLIC`，默认分支 `main`，最近推送 `2026-12-04T05:03:42Z`；与 `vibelab.yaml` → `build.repo_url` 一致。
- 官网「提交作品」弹窗与 Vibe Lab「GitHub 仓库地址」均填该 URL；按官方指南，作品发布后仓库地址不能改动。

## 10. Commit ID（提交当天填最新）

- 登记位置：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md` 第 14 行表格，本仓库「首次发布的 main 提交 ID」为 `37cbcabb4f8d4e5637861478a6624b16828b5449`。
- 2026-12-04 只读核对仓库：本地 `HEAD` = `37cbcabb4f8d4e5637861478a6624b16828b5449`（提交信息 `chore: remove machine-specific paths before publishing`），`git status --porcelain` 为空（工作区干净），`origin/main` 指向同一提交。
- **提交当天动作（必须）**：在仓库执行 `git rev-parse main`（或 GitHub Commits 页复制）取完整 40 位十六进制 SHA，填入 Vibe Lab「GitHub Commit ID」；若截止前产生新提交，须用最新 `main` 触发云打包并保证安装包与该 Commit 对应，同时把本稿此处更新为新 SHA。
- 规则口径：评审以截止（2026-12-19 09:00 北京时间）前最后一次有效提交的安装包与 Commit ID 为准；Vibe Lab 重新提审时版本名须不同于前序且仓库地址/Commit 至少变更其一（`CONTEST_SUBMISSION_FLOW.md` §2.2、§2.6）。

## 11. 素材清单（真实文件路径与规格自检）

以下路径均相对于仓库根 `/Users/ln/Developer/Personal/meme-museum-xr/`；尺寸与字节数于 2026-12-04 用 macOS `sips` 与 `stat` 实测，规格对照 `CONTEST_SUBMISSION_FLOW.md` §2.3 的 Vibe Lab / 赛事要求。

| 用途 | 仓库内真实路径 | 实测规格 | 官方规格 | 自检 |
| --- | --- | --- | --- | --- |
| 作品图标（上传） | `store/icon-1024.jpg` | 1024×1024 JPEG，53,677 B（≈52 KiB），sRGB | 1024×1024；JPG/PNG；≤4MB；赛事必备 | PASS |
| 宽幅宣传海报 | `store/poster-2560x1440.jpg` | 2560×1440（16:9）JPEG，339,354 B（≈331 KiB） | 16:9 2560×1440 JPG ≤5MB，源图短边 ≥800px | PASS |
| 方形海报（赛事规则） | `store/square-poster-1024.jpg` | 1024×1024 JPEG，86,059 B（≈84 KiB） | 1:1 1024×1024 JPG ≤5MB | PASS |
| 详情截图 1 · 标题页 | `store/detail-1.jpg` | 2560×1440 JPEG，189,313 B | 1–7 张；16:9 2560×1440；JPG/PNG ≤5MB | PASS |
| 详情截图 2 · 六展厅画廊与引导 | `store/detail-2.jpg` | 2560×1440 JPEG，397,109 B | 同上 | PASS |
| 详情截图 3 · 蒙娜丽莎找黄团（60px 热区） | `store/detail-3.jpg` | 2560×1440 JPEG，310,353 B | 同上 | PASS |
| 详情截图 4 · 星夜光序序列 | `store/detail-4.jpg` | 2560×1440 JPEG，499,831 B（≈488 KiB，全套最大） | 同上 | PASS |
| 详情截图 5 · 呐喊碎片拼图 | `store/detail-5.jpg` | 2560×1440 JPEG，320,145 B | 同上 | PASS |
| 详情截图 6 · 修复证书 | `store/detail-6.jpg` | 2560×1440 JPEG，382,331 B | 同上 | PASS |
| 详情截图 7 · 终章分享卡（18/18） | `store/detail-7.jpg` | 2560×1440 JPEG，211,070 B | 同上 | PASS |
| 图标源文件（管线输入，不上传） | `store/source/icon-source-1024.png` | 1024×1024 RGBA PNG，26,552 B；原创黄团矢量，四边 alpha 边距 ≥18% | — | 管线源 |
| 包内 R1001 三层 3D 图标与 SDF 遮罩 | `app/src/main/res/drawable/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`；扁平 `app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`；`app/src/main/res/values/drawables_3d.xml` | PXRC-Package-R1001；`tools/make_icon.py --check` 验证内接圆 alpha==255 红线与卡片边距（check: OK / -> PASS） | PICO R1001 图标规范 | PASS（管线自检） |
| 补充 QA 截图（演示备用） | `docs/media/core-desktop.png`、`vandalised-mona-lisa.png`、`puzzle-find-in-progress.png`、`certificate-p1.png`、`collection-certs.png`、`finale-share.png`（均 1600×1000，0.55–1.36 MB）；`docs/media/share-card-full.png`（1080×1350，1,168,153 B） | PNG | 非 Vibe Lab 上传规格，供路演 / 金陀螺演示 | 备用 |
| 演示视频 | 仓库全量查找无 `.mp4/.mov/.webm`（排除 `build/`）；`vibelab.yaml` `videos: []` | — | Vibe Lab 视频选填：最多 3 个 MP4、1080p/1440p、≤500MB、每组配封面 | 暂无，见第 12 节与第二部分素材路径 |

素材真实性与可复现性（`store/README.md`）：`store/` 全套于 2026-12-04 由本作原创黄团矢量标与真实玩法捕获重新生成，不含任何 Vibe Lab 模板「Hello Space」素材；七张 `detail-1..7.jpg` 是 headless Chromium 以 1280×720 CSS 像素、`deviceScaleFactor: 2` 驱动真实游戏（终章镜头由真实通关逻辑驱动至 18/18）后 `Page.captureScreenshot` 得到 2560×1440 PNG，再以 Pillow 质量 90、4:2:0、optimize、无 EXIF 转 JPEG，重跑转换可逐字节复现；海报由 `tools/make_poster.py` 用真实找黄团截图（contain fit，不裁 UI 边缘）加双语标题排版生成。提交前可运行 `python3 -I tools/vibelab_check.py .`（0 FAIL）与 `tools/make_icon.py --check` 复核。

## 12. 已知限制（诚实声明，供评审与问答准备）

1. **真机验收尚未执行**：本轮开发期间用户正在使用 PICO 头显，按任务约束未执行任何 adb；PICO 真机上的安装运行、手柄马达实际手感、面板渲染与帧率尚未验收（`README.md` 路线图、`vibelab.yaml` `version.notes`/`review_notes` 明确记载）。触觉代码按 PICO Spatial SDK 6.3.4 `LocalHandControllerHaptic` 官方 API 接入并带系统 Vibrator 兜底，时长策略有纯 Kotlin 单测覆盖；已预留 12 月北京/上海/广州工区真机调试预约窗口（`CONTEST_SUBMISSION_FLOW.md` §2.5）。
2. **当前评审版本是平面面板形态，不是沉浸式 VR**：交付的 Android Spatial 宿主是 Spatial Compose 平面窗口内的 WebView，three.js 环形 3D 画廊在面板内以 1280×720 呈现；沉浸式 WebXR 谜题层（DOM-in-XR 或 XR 原生面板 + 手柄/手部输入）是路线图第一项，XR 入口在宿主内刻意隐藏。
3. **手势追踪与眼动追踪未实现**：未接入 PICO 手部追踪 / 眼动追踪 SDK，Manifest 未声明 `HAND_TRACKING`/`EYE_TRACKING`（Manifest 注释说明仅 Full Space Stage 启用 SensePack/TrackingPack 时才需要）；Vibe Lab 特性标签只勾选「支持手柄」。游戏内 dwell 是指针悬停状态机，不是眼动凝视；GDD §11.2–11.4 的手柄摇杆/手势 pinch/gaze-only 映射是设计基线，当前宿主实际落实的手柄链路为射线指针、Trigger 点击、Menu/Start/Back 键映射与触觉，摇杆等 XR 专属映射待沉浸式层与真机验收。
4. **尚无上线与运营数据**：`0.1.0` 为首个参赛版本；GitHub 仓库已公开，但 Vibe Lab 表单提交与云端打包尚未由创作者本人完成（发布表单位于 PICO SSO 登录墙后）；无下载量、用户数、营收或获奖记录。
5. **性能与打磨项在路线图**：真机 72 fps 验收、30 分钟自动修复浸泡测试、墙面大图纹理降采样/共享解码、压缩纹理与自适应分辨率属于 M4（本轮已把常驻 17 盏灯收敛为活动画站 2 盏聚光）；中文衬线当前走系统 Songti/Noto 回退，自托管 Noto Serif SC 子集 woff2 与完整首 60 秒引导编排待补（`README.md` 路线图、`docs/GDD.md` §16）。
6. **联系信息与团队信息不在仓库与本稿中**：`vibelab.yaml` 刻意不写真实联系邮箱（注释说明提交表单时由创作者本人提供）；报名所需组长真实姓名、手机号、微信、邮箱、团队名称及 ≤4 人名单由本人在官网弹窗与 Vibe Lab 表单填写。
7. **浏览器试玩需静态服务器**：Web 核心使用 ES Modules，不能以 `file://` 直接打开，需 `python3 -m http.server` 或 `npm run serve`；此为开发/试玩路径，不影响 Vibe Lab 云打包后 APK 内 `https://appassets.androidplatform.net/` 的离线加载。

## 附：Vibe Lab 表单可直接粘贴的长文本字段

- **应用简介（≤1000 字符，受限 Markdown）**：直接使用 `vibelab.yaml` → `app.description` 原文（首行已含 `【PICO Space Program 参赛作品】` 前缀与 H/列表/链接合规写法）；提交前以当期赛事提示与表单实时校验复核前缀要求。
- **版本说明（≤1000 字符）**：使用 `vibelab.yaml` → `version.notes`（首个 Vibe Lab Android 宿主版本的功能、安全桥、测试与真机验收边界）。
- **测试条件 / 操作说明落点**：Vibe Lab 无独立操作说明栏，按 `CONTEST_SUBMISSION_FLOW.md` §2.2 建议，将本稿第 4 节操作步骤与 `vibelab.yaml` → `review_notes` 的验证路径（启动 → 开始修复 → 画廊选站 → 三类谜题 → 返回/菜单暂停 → 设置切语言/文字/引导 → 导出导入存档 → 终章分享卡；构建与测试命令）写入应用简介或版本说明。

---

# 二、第十一届金陀螺奖申报建议

## 1. 建议类目（14 选 1）

**建议主报：第 9 类「年度人气 VR/MR 游戏」**（2026-11-03 启动长图逐个数出的类目名；2026-11-27 倒计时文的近义措辞为「年度最佳 VR/AR 新游」；报名表单内实际名称以实时显示为准，见 `CONTEST_SUBMISSION_FLOW.md` §3.3）。

理由：

1. 作品的产品本体是游戏：`vibelab.yaml` 内容分类为 `game`，具备六关、三类谜题、星级评分、修复证书图鉴与终章分享卡的完整游戏闭环，而非工具或硬件。
2. 目标平台是 PICO VR/MR 一体机（README 首段「目标平台是 PICO Space Pro（WebXR 一体机）」；Android Spatial 宿主对齐 PICO OS / Space Pro 工具链），属于 VR/MR 游戏参评范围；`0.1.0` 是 2026 年全新创作的首个版本，契合「新游」语境。
3. 评审三维度（技术创新、产品体验、应用价值）中，本作在产品体验上有完整可玩循环与坐姿舒适 / 无障碍设计，在技术创新上有混合架构、安全桥与 199 个测试的工程证据，可在简介与技术亮点中充分展开。
4. 其余类目不匹配：第 1–5、7 类为硬件 / 光学 / 遥操作，第 6 类「XR 技术创新」偏技术厂商与平台级创新，第 8 类「年度最佳 AI 3D 应用」要求产品以 AI 3D 能力为核心——本作的 AI 用于创作过程（Claude Code 生产，`vibelab.yaml` `ai_tool`/`ai_model`），游戏内不含 AI 功能；第 10–11 类为影视 / LBE 大空间内容，第 12–14 类为企业 / 团队荣誉类。
5. 备选策略：若表单允许一件作品报多个类目或团队希望突出工程属性，可兼报第 6 类「年度最佳 XR 技术创新」，技术亮点直接复用下文 5 条；是否可兼报、表单类目确切措辞以 2026-12-06 截止前打开的报名表单为准（`CONTEST_SUBMISSION_FLOW.md` §5.3）。

## 2. 200 字作品介绍

```text
《抽象名画馆·黄团修复师》是面向 PICO VR/MR 一体机的原创空间解谜新游：原创黄团把六幅公有领域名画涂鸦成 meme 现场，玩家用找黄团、光序点灯、碎片拼图三类谜题修复画作、收集证书、生成终章分享卡。六幅画各是 2–4 分钟的修复小仪式，按提示使用评 1–3 星，进度自动存档。作品按坐姿舒适设计：固定视点、传送选站、600ms 停留确认与全键盘通关，中英双语、全程离线、无账号无广告、不收集个人信息。工程以零依赖 Web 核心（ES Modules + three.js r174）嵌入 Android Spatial 面板，安全桥连接存档与手柄震动，199 个测试全绿，素材均为原创或公有领域。
```

字数自检：正文 303 字符（`python3 -I` `len()` 实测），其中汉字 190 个，加拉丁词与数字按中文字数口径约 200 字，符合 200 字介绍要求。

## 3. 技术亮点 5 条

1. **一套游戏核心、双端交付的混合架构**：无构建依赖的 ES Modules + vendored three.js r174 是唯一 UI/游戏源，桌面与移动浏览器可直接运行；Android 侧单 Application 模块的 Gradle `syncWebAssets` 任务在构建时把 `web/`（排除测试与 source map）同步进 APK assets，git 中不保存第二份副本，Vibe Lab 云构建不需要 Node（`README.md` 目录结构节、`app/build.gradle.kts`）。
2. **离线优先与最小权限安全桥**：WebView 经 `androidx.webkit.WebViewAssetLoader` 以 `https://appassets.androidplatform.net/` 离线加载，关闭文件 / 内容访问与多窗口、URL 白名单；不申请 `INTERNET`，仅声明普通权限 `VIBRATE`（`ManifestPermissionTest` 断言）。`MemeMuseumHost` 桥只暴露 `getLocale/saveGet/savePut/vibrate` 四方法，key 必须 `meme-museum:` 前缀且 ≤128 字符、载荷 ≤256 KiB、震动 ≤100ms，全部约束在纯 Kotlin `BridgePolicy` 中并由 14 个桥单测覆盖。
3. **空间舒适与无障碍的可验证契约**：`docs/GDD.md` §10.1 的坐姿几何（眼高 1.50m、画前 2.4m、垂直视角 -20°～+25°、传送淡入、无强制平滑移动）落到 Manifest 面板默认 1280×720dp；1280×720 CDP 审计全部可见控件 `getBoundingClientRect >= 60px`、`--text-scale=1.3` 字号精确 1.3 倍且无横向溢出；600ms dwell 状态机、碎片拼图共享坐标约定与完整键盘-only 协议、zh/en 各 233 键 parity 均有 node:test 覆盖。
4. **手柄触觉、生命周期与真实文件闭环**：震动生产路径优先 PICO Spatial SDK 6.3.4 `LocalHandControllerHaptic.custom(level=42, frequency=180Hz, duration=clamp(...))`，平台 Local 缺失或失败回退系统 `Vibrator`，时长策略 `HapticCuePolicy` 有单测；Activity 转发前后台并向 Web 派发 `meme-background/foreground` 门控事件；Back/Menu 键经 `window.__mmPause()` 映射暂停（菜单键过滤 repeatCount）；导出存档与分享卡经 data-URL + `HostDownloadListener` 在单线程执行器中用 MediaStore.Downloads（minSdk 32 无需存储权限）真实写入 `Download/MemeMuseum/`，失败删除并回传错误，Web 仅在成功回调后提示。
5. **199 个测试 + 规则自检器 + 可复现原创素材管线**：Web 109、Kotlin 24、Python 66（检查器 44 + 图标几何 22）测试全绿，GitHub Actions CI 以 JDK17 跑云口径 `assembleRelease`、`testDebugUnitTest`、`npm test` 与 `tools/vibelab_check.py --apk ...`（v1.2.0，校验清单枚举 / 物料精确尺寸 / APK zipalign 与 16KB ELF 对齐，PASS 0 WARN）；R1001 三层图标红线、海报与七张详情图由 `tools/make_icon.py` / `tools/make_poster.py` 从原创黄团矢量标和 2560×1440 真实捕获确定性生成；`web/art/CREDITS.json` 46 条台账 + `ASSET_CREDITS.md` 中英清单证明名画 PD、环境音频 CC0、黄团原创，无未授权第三方素材。

## 4. 海报与演示素材路径

- 宽幅主海报（16:9，2560×1440 JPG，339,354 B）：`/Users/ln/Developer/Personal/meme-museum-xr/store/poster-2560x1440.jpg`
- 方形海报（1024×1024 JPG，86,059 B）：`/Users/ln/Developer/Personal/meme-museum-xr/store/square-poster-1024.jpg`
- 作品图标（1024×1024 JPG，53,677 B）：`/Users/ln/Developer/Personal/meme-museum-xr/store/icon-1024.jpg`
- 详情截图 7 张（均 2560×1440 JPG）：`/Users/ln/Developer/Personal/meme-museum-xr/store/detail-1.jpg` 至 `/Users/ln/Developer/Personal/meme-museum-xr/store/detail-7.jpg`（叙事顺序：标题页、六展厅画廊、蒙娜丽莎找黄团、星夜光序、呐喊拼图、修复证书、终章 18/18 分享卡）
- 补充演示截图（1600×1000 与 1080×1350 分享卡）：`/Users/ln/Developer/Personal/meme-museum-xr/docs/media/`（`core-desktop.png`、`vandalised-mona-lisa.png`、`puzzle-find-in-progress.png`、`certificate-p1.png`、`collection-certs.png`、`finale-share.png`、`share-card-full.png`）
- 演示视频：仓库当前无视频文件（`vibelab.yaml` `videos: []`）。金陀螺表单如需 1–3 分钟真实运行实录，应按 `store/README.md` 的捕获管线录制真实玩法（headless Chromium 1280×720@DSF2 或 PICO 真机头显视角 + 面板操作），内容须为真实运行而非纯概念片；可同时准备公开视频链接（如 B 站）作为表单「官网/仓库/资料链接」补充。

---

# 三、路演三句话（决赛路演 / 媒体一句话口径）

1. 大家好，我们的作品《抽象名画馆·黄团修复师》让原创黄团把六幅公有领域名画涂成了 meme，玩家用找黄团、光序点灯、碎片拼图三类空间谜题，把名画一幅幅修复回原样。
2. 它为 PICO 坐姿场景而生：固定视点、传送选站、600 毫秒停留确认、手柄脉冲震动和完整键盘兜底，中英双语、全程离线、不申请联网权限。
3. 代码 MIT 开源、199 个测试全绿、素材全部原创或公有领域——我们想让每个人都能在空间里，安静地完成一场修复名画的小仪式。

---

# 附：事实来源与提交前核对清单

**事实来源（均为只读核对）**

- 作品仓库 `/Users/ln/Developer/Personal/meme-museum-xr/`：`README.md`（玩法、键盘表、构建、测试、许可、路线图）、`vibelab.yaml`（Vibe Lab 清单全部字段与版本说明）、`store/README.md`（素材规格与再生管线）、`docs/GDD.md`（设计支柱、§10 坐姿舒适、§11 输入映射、§16 性能预算）、`docs/VIBELAB_RULES.md`（§8.1 三赛道四类型与赛规映射）、`PRIVACY.md`、`LICENSE`、`ASSET_CREDITS.md`、`web/art/CREDITS.json`、`app/src/main/AndroidManifest.xml`、`app/build.gradle.kts`、`gradle/libs.versions.toml`、`gradle/wrapper/gradle-wrapper.properties`、`package.json`、`.github/workflows/ci.yml`；`store/` 与 `docs/media/` 图片规格经 `sips`/`stat` 实测；Git 状态经 `git rev-parse HEAD` / `git status` / `gh repo view` 核对。
- 任务指定的 `docs/SPEC.md` 与 `docs/ROADSHOW.md` 在该仓库不存在（`docs/` 实际为 `GDD.md`、`TECH_NOTES.md`、`VIBELAB_RULES.md`、`media/`）；设计规格以 `docs/GDD.md` 为准，路演口径由本稿第三部分基于仓库事实撰写。
- 赛事字段表、素材规格、时间线与金陀螺 14 类目来自 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/CONTEST_SUBMISSION_FLOW.md`（2026-12-04 公开流程核对稿）；Commit 登记口径来自 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`。

**提交前核对清单（本人执行）**

1. 金陀螺报名截止 2026-12-06：用微信打开官方文章二维码 /「阅读原文」进入表单，核对第 9 类实时名称与字段字数，粘贴第二部分材料并上传 `store/` 海报与截图；保存回执。
2. Space Program 官网报名弹窗（2026-12-19 09:00 截止）：填写组长真实姓名、团队人数（≤4）、团队名称、手机号、微信、邮箱；创意简介粘贴第 2 节 96 字文本；意向赛道选「Spatial 空间应用创作」；勾选条款。
3. PICO SSO 登录 Vibe Lab：核对/更新 `vibelab.yaml` 中联系邮箱（本人提供）、AI 模型字段；以提交当天 `git rev-parse main` 的 40 位 SHA 填 Commit ID；按本稿第 11 节上传图标、海报、方形海报与 7 张详情图；应用简介/版本说明粘贴附录文本；内容分类选游戏、技术栈 Android Spatial、特性标签仅「支持手柄」。
4. 官网「提交作品」弹窗：手机号与报名记录一致，作品名与 Vibe Lab 完全一致（抽象名画馆 · 黄团修复师），GitHub 链接 `https://github.com/Boulea7/meme-museum-xr`，确认已提交 Vibe Lab。
5. 尽快预约 12 月周五/六/日北京/上海/广州工区真机调试，完成手柄安装、马达与帧率验收；若验收发现问题，按截止前更新流程提交新版本并同步 Commit。
6. 所有对外材料不含真实姓名 / 电话 / 邮箱 / 内部路径；图片不含未授权第三方素材（本稿素材台账已覆盖）。
