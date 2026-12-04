# 描图台 Tracing Table — 国区商店上架文案包（中英）

- 对应应用：**描图台 Tracing Table** v0.1.2（versionCode 3，包名 `dev.spacepro.tracing`），面向 PICO Space Pro 的离线 MR 空间描图工具：把自己的参考图叠到真实纸张、画板或墙面上，三点标定后照着描线。Kotlin + PICO Spatial SDK 6.3.4（Spatial Compose，BOM `com.pico.spatial:bom:6.3.4`），Gradle 8.13 / AGP 8.13.2 / JDK 21，`minSdk = compileSdk = targetSdk = 35`，仅 `arm64-v8a`，MIT 许可（Copyright (c) 2026 Boulea7）。（来源：`/Users/ln/Developer/Personal/tracing-table-xr/README.md` 首段与「构建」、`/Users/ln/Developer/Personal/tracing-table-xr/vibelab.yaml` 第 25–103 行、`/Users/ln/Developer/Personal/tracing-table-xr/PRIVACY.md` 抬头）
- 事实来源（本机仓库）：`~/Developer/Personal/tracing-table-xr/README.md`、`vibelab.yaml`、`store/README.md`、`PRIVACY.md`、`docs/SPEC.md`、`docs/SOAK_CHECKLIST.md`、`docs/ROADSHOW.md`、`app/src/main/AndroidManifest.xml`、`app/src/main/res/values/strings.xml` 与 `values-zh/strings.xml`、`app/src/main/kotlin/dev/spacepro/tracing/` 下 `TracingApp.kt`、`TraceControls.kt`、`TraceSession.kt`、`TraceGeometry.kt`、`TraceReticle.kt`、`TraceCountdown.kt`、`TraceConsoleWindow.kt`、`TraceScene.kt`、`TraceTracking.kt`、`ReferenceImage.kt`、`calibration/ginkgo.svg`、`artwork/README.md`。用户整理的 `~/Downloads/PICO-XR-UI-2026-12-04/上架准备/描图台/商店字段.md` 与 `审核复现与本人待填.md` 仅作措辞参考，其中 0.1.1/versionCode 2、调试签名 SHA 前缀等旧断言未照抄，差异见 §三待核。
- 规则基线（2026-12-04）：`/Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_rules.json` 与 `/Users/ln/Developer/Personal/vibelab-starter/docs/VIBELAB_RULES.md`（转引 PICO 官方发布指南）。公开仓库 https://github.com/Boulea7/tracing-table-xr 于 2026-12-04 用 `gh repo view` 核实 `visibility=PUBLIC`；本机仓 HEAD `6ea99bb28a51880a77f5bd21aff8faca2c2f8892` 与 `origin/main` 一致、工作树干净。
- 占位符（需发行方填写，勿自行编造）：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`、`{{适龄分级}}`；仓库 `PRIVACY.md` 另保留 `{{隐私联系邮箱}}`、`{{生效日期}}` 同义占位。
- 长度口径（规则基线 2026-12-04）：名称 ≤50 字符；一句话简介 ≤80；应用简介与版本说明各 ≤1000 Unicode code point（Markdown 仅 H1–H3、加粗、有序/无序列表、超链接、代码块）；审核备注 ≤1000 code point（可选，空串清除）；网页标签 1–10 项、预设字典 10 个大类、自定义标签每个 ≤10 字符；CLI yaml 路线 `tags` 去重后必须恰好 1 个官方预设键，本应用为 `vibelab_server_vibe_app_tag_utility`（官方中文标签「实用工具」，注意不是复数 `..._utilities`）。图标 1024×1024（网页表单格式限 JPG/JPEG、≤4 MiB；CLI 接受 PNG）；宽海报与详情图 2560×1440、16:9、JPG/PNG、每张 ≤5 MiB，详情图 1–7 张。网页表单短描述等当期字段上限以提交时后台为准（待核）。
- 合规口径：全离线、无账号、不声明 `INTERNET`、无统计/广告/崩溃 SDK；Manifest 唯一业务运行时权限为 `com.picovr.permission.SPATIAL_DATA`（本机平面与头姿标定），彩色透视由 PICO 系统 VST 合成、应用不读相机帧；`android:allowBackup="false"`；`aapt2 dump permissions` 实测合并权限仅 SPATIAL_DATA 与 AGP/AndroidX 自动生成的 `dev.spacepro.tracing.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`。内置银杏线稿、三层图标与翡翠铅笔主视觉、商店位图均为项目原创（MIT），不使用任何第三方游戏或影视 IP 的名称、角色或美术；vendored 的 `Geometry.kt` 为 MIT 代码快照（源自 pico-space-pro-kit `spatial-measure` 示例提交 `114d087`，见 `THIRD_PARTY_NOTICES.md`）。
- 状态口径（重要）：仓库记录 6 个 JVM 测试类 / 27 个用例全过（0 失败/0 错误/0 跳过），JDK 21 离线 `testDebugUnitTest`、`assembleDebug`、`assembleRelease` 成功（debug APK 约 30.0 MiB、unsigned release 约 23.7 MiB），`vibelab_check.py` 汇总 PASS 25 / WARN 1 / FAIL 0（唯一 WARN 为本机 gitignored `local.properties`），`zipalign -c -P 16` 与 16 KB ELF 对齐 PASS（来源：`README.md`「测试与自检」、`vibelab.yaml`、`docs/SPEC.md` §8）。但真机 PlaneTracking 端到端、100 mm 银杏校准图实测精度与漂移、第二窗口 W2 真机同屏同步、准星佩戴辨识距离、手柄/凝视输入与 30 分钟 soak 仍是 README/SPEC/SOAK_CHECKLIST 列明的待设备验收项；本文涉及真机实测效果处标「待核」。另：GitHub Actions 最新 main 运行（SHA `6ea99bb`）在「Set up Android SDK」步骤因工作流调用已废弃的 `tools` 包失败（Python 语法检查 job 通过），Android 测试与 APK 实际未在 GitHub 跑成（来源：`gh run view 47282548710 --log-failed`，2026-12-04 核实）。

## 字段与提交位置对照

| 文案项 | 中文节 | 英文节 | 对应提交位置 |
| --- | --- | --- | --- |
| 应用名 | 一.1 | 二.1 | `app.name` / 后台本地化名称（≤50 字符）；系统 `app_name` 随语言显示 |
| 副标题 | 一.2 | 二.2 | `app.slogan`（≤80 字符）/ 后台一句话简介 |
| 短描述 | 一.3 | 二.3 | 后台短描述字段（当期上限待核） |
| 长描述 | 一.4 | 二.4 | 后台长描述与 CLI `app.description`（≤1000）；§一.4.2 为 yaml 现版原文 |
| 关键词 / 标签 | 一.5 | 二.5 | 后台关键词与标签；CLI 仅 1 个 utility 预设标签 + 网页自定义标签 |
| 首发版本说明 | 一.6 | 二.6 | `version.notes`（≤1000）/ What's New；§一.6 完整条目为 yaml 现版原文 |
| 审核员备注 | 一.7 | 二.7 | `version.review_notes`（≤1000 字符）；yaml 现版实测 851 字符 |
| 年龄分级要点 | 一.8 | 二.8 | 分级问卷填报参考；最终评级 `{{适龄分级}}` |
| 权限说明 | 一.9 | 二.9 | 权限声明 / 隐私问卷；与 `PRIVACY.md` 一致 |
| 详情图标题 | 一.10 | 二.10 | `poster-2560x1440.jpg`、`square-poster-1024.jpg`、`detail-1..5.jpg`、`icon-1024.png` 的图内标题与图注 |

---

# 一、中文文案（简体中文，国区商店主用）

## 1. 应用名

- 主名称（与 `vibelab.yaml` `app.name` 完全一致，实测 17 个字符，符合 ≤50）：**描图台 Tracing Table**
- 国区商店展示名建议（所有者上架草稿与中文资源一致，3 个字符）：**描图台**（来源：`~/Downloads/PICO-XR-UI-2026-12-04/上架准备/描图台/商店字段.md` 展示名称行；`app/src/main/res/values-zh/strings.xml` 中 `app_name` = `描图台`）
- 英文本地化名称（系统非中文语言时启动器标签）：**Tracing Table**（来源：`app/src/main/res/values/strings.xml` 中 `app_name` = `Tracing Table`；README 标题）
- 备选描述性长名（实测 15 个字符，符合 ≤50）：**描图台：MR 纸面描图投影工具**
- 包名（审核 / 问卷用，非商店展示名）：`dev.spacepro.tracing`（来源：`README.md` 抬头、`store/README.md` 第 3 行、`PRIVACY.md` 抬头）。注意包名首次提交后不可更改（来源：`vibelab_rules.json` `repository/package_name/immutable_after_first_submission=true`），提交前需与发行方确认。
- 语言事实（如实）：应用内全部操作文案为简体中文硬编码；仅应用名随系统语言在「描图台 / Tracing Table」间切换，**当前版本没有英文界面**（来源：`docs/SPEC.md` §9 第 8 条「无英文界面文案」；`TraceControls.kt` 等中文串）。国区上架不受影响；若另发海外需补英文 UI（见 §三待核第 8 条）。

## 2. 副标题（一句话简介）

- 主用（与 `vibelab.yaml` `app.slogan` 一致，实测 30 个字符，符合 ≤80）：

> 把参考图叠到真实纸面：三点标定、调透明度大小旋转，照着描线。

- 商店风格短备选（取自所有者草稿措辞，实测 20 个字符）：

> 把参考图叠在纸面上，调好透明度，照着描。

- 英文副标题主用（实测 76 个字符，符合 ≤80）：

> Tracing Table: overlay a reference on real paper, mark three corners, trace.

- 英文备选（所有者草稿原句，实测 54 个字符）：

> Place a reference on paper and adjust it as you trace.

- 依据：三点标定、透明度 / 大小 / 旋转、照着描均出自 `README.md` 首段与使用步骤、`vibelab.yaml` `app.slogan`；英文译法对齐所有者草稿 `商店字段.md` 的 English 一句话简介与海报副题「把参考图放到纸面上。」（`store/poster-2560x1440.jpg` 画面实测）。

## 3. 短描述

> 面向 PICO Space Pro 的离线 MR 描图工具：用内置原创银杏线稿，或经系统文件选择器、U 盘、系统分享选自己的参考图；在彩色透视中用 3 秒倒计时依次对准左上角、右上角、左下角三个纸角，把图按真实米制尺寸叠到纸面或墙面；可调透明度、大小、旋转，一键隐藏查看笔迹，校准状态窗实时同步三点进度。全离线、无账号、不申请网络权限。

- 字数：实测 168 个字符（Python code point 口径，见文末自检表 #10）。适用于网页后台短描述字段；该字段当期字符上限未在规则 JSON 中单列，以提交时后台为准（待核）。CLI 的一句话简介请用 §一.2 的 30 字 slogan。
- 依据：流程与按钮名称来自 `README.md`「使用」、`TraceControls.kt`（「选择图片」「标定纸面」「倒计时取点」「隐藏参考图」「校准状态窗」）与 `docs/SPEC.md` §2 核心流程；离线口径来自 `PRIVACY.md` §1。

## 4. 长描述

### 4.1 网页 / CLI 通用粘贴版（新撰，实测 ≤1000 字符，建议直接粘贴）

> 【PICO Space Program 参赛作品】
>
> **描图台 Tracing Table** 是面向 PICO Space Pro 的离线 MR 空间描图工具（Kotlin + PICO Spatial SDK 6.3.4，MIT 开源）。选一张参考图，用三个纸角按真实米制尺寸标定到纸面、画板或墙面，半透明图层浮在彩色透视里，照着描线。
>
> **选图**：内置原创银杏线稿与 100×100 毫米校准图（MIT），不选图也能开始；也可点「选择图片」经系统文件选择器打开本机或 U 盘图片，或经其他应用「打开方式 / 分享」送入。图片只在头显本机解码（sRGB、长边 ≤2048 像素），不上传、不联网；支持持久授权的提供方可记住上次图片，U 盘接回点「重新读取」即可。
>
> **三点标定**：点「标定纸面」授予空间数据权限，进入彩色混合透视 Stage，缓慢环顾让头显识别表面。中央深浅双色开口准星（8 毫米刻线方框、中心留空 ≥3.6 毫米）可直接看见纸角；点「倒计时取点」，3 秒内依次对准**左上角 → 右上角 → 左下角**，末拍自动取点。校验三点同平面、两边长 2 厘米–3 米、纸边接近直角（偏斜容差 42%）；无效取点给出中文原因并保留已取角。打印随仓 100 毫米银杏校准图（100% 尺寸）可用印刷框角同样标定。
>
> **调节**：透明度为透明程度 0–100%（默认显示 38%）；大小 25%–200%；旋转 ±180°（1° 步进、保持原比例）；一键隐藏参考图查看纸上笔迹，可重新标定。可选「校准状态窗」（440×640 dp 第二平面窗口）实时显示三点进度与标定厘米边长，与舞台 HUD 共享状态、滑块双向同步。头姿超过 300 毫秒未更新、锚点移除、边界不再覆盖或基准变动超过 1 毫米时自动撤销过期叠加。
>
> **隐私**：完全离线、无账号，不申请网络 / 相机 / 麦克风 / 存储权限；唯一运行时权限 com.picovr.permission.SPATIAL_DATA 仅用于设备端平面与头姿标定，应用不读取相机帧，彩色透视由 PICO 系统合成；代码 MIT 开源，线稿与图标均为项目原创。发行主体：{{发行主体}}　联系邮箱：{{联系邮箱}}　隐私政策：{{隐私政策网址}}

- 依据：功能与参数逐项来自 `README.md` 首段 /「使用」/「实现与验证」、`docs/SPEC.md` §2–§5（准星几何、校验常量、窗口清点）、`TraceSession.kt`（调节范围与透明度语义）、`TraceControls.kt`（颜色与控件）、`TraceGeometry.kt`（拒绝条件与中文原因）、`PRIVACY.md`。
- 提交提示：本版按 `vibelab_rules.json` 记录的网页与 CLI 共同 1000 code point 上限撰写，可同时用于网页长描述与 `vibelab.yaml` `app.description`；若后台表单计数口径不同（如按字节或含 Markdown 符号），粘贴后请按后台计数复核（待核）。

### 4.2 CLI 清单现版（`vibelab.yaml` `app.description` 原文，YAML 解析实测 827 字符，符合 ≤1000）

> 【PICO Space Program 参赛作品】
> 描图台 Tracing Table 是面向 PICO Space Pro 的开源空间描图工具（Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose，MIT 许可）：把自己的参考图叠在真实纸张、画板或墙面上，调好透明度、大小与旋转，照着描线，随时隐藏图层查看笔迹。
> - 选图：内置原创银杏线稿与 100×100 毫米打印校准图；经 Android 系统文件选择器打开本机图片或 U 盘图片，也支持其他应用的「打开方式 / 分享」送入；图片只在头显本机解码，长边最多 2048 像素。
> - 三点标定：授予 PICO 空间数据权限后进入彩色透视 Stage，开口双色刻线准星对准纸角，3 秒倒计时依次记录左上、右上、左下三个同平面角点，按米制建立纸面坐标系；两条边允许 2 厘米至 3 米。
> - 描图调节：透明度、大小 25%–200%、旋转 ±180°（1° 步进且保持原比例）、一键隐藏/恢复参考图与重置标定；头姿超过 300 毫秒未更新、锚点移除、边界不再覆盖或基准变动超过 1 毫米时自动撤销过期叠加。
> - 已验证：JDK 21 离线构建 testDebugUnitTest 与 assembleDebug/assembleRelease 通过；6 个 JVM 测试类 27 个用例全部通过；选图窗口与准星画面为 Android 离屏渲染。真实纸面对齐精度、漂移、第二窗口真机同屏与佩戴辨识距离仍需 PICO Space Pro 真机复验。
> - 隐私：Manifest 仅声明 com.picovr.permission.SPATIAL_DATA，无 INTERNET、相机、麦克风或存储权限，无账号、无统计 SDK、无网络请求；详见仓库 PRIVACY.md。
> 仓库：https://github.com/Boulea7/tracing-table-xr

- 说明：该现版与当前代码状态同步（提交 `6ea99bb`），已通过仓库自检器；若改用 §4.1 新撰版，需同步替换 `vibelab.yaml` 并重新运行 `python3 -I <vibelab-starter>/tools/vibelab_check.py .` 后再冻结 SHA。

## 5. 关键词与标签

- 中文关键词（建议逐个填入后台关键词字段，17 个）：

`描图台` `描图` `线稿` `银杏` `参考图` `纸面描图` `MR 描图` `空间描图` `三点标定` `倒计时取点` `绘画练习` `手绘` `素描` `绘画工具` `手工创作` `离线应用` `PICO Space Pro`

- English keywords (16):

`Tracing Table` `MR tracing` `trace drawing` `line art` `ginkgo drawing` `reference image` `paper tracing` `spatial drawing` `three-corner calibration` `countdown mark` `learn to draw` `sketch practice` `drawing tool` `crafts` `offline app` `PICO Space Pro`

- 标签口径（来源：`vibelab.yaml` 第 42–47 行注释、`vibelab_rules.json` `enums.tags_preset_keys`）：
  - CLI yaml 路线 `tags` 去重后必须恰好 1 个官方预设键，本应用填 `vibelab_server_vibe_app_tag_utility`（官方标签「实用工具」；描图台是绘画 / 手工创作工具，清单注释说明与 spatialfiles-xr、lamp-letters-xr 同口径选 utility；规则勘误明确复数 `vibelab_server_vibe_app_tag_utilities` 不在官方 11 键内）。
  - 网页表单可在 10 个字典大类中多选，并加自定义标签（每个 ≤10 字符、最多合计 10 项）。建议自定义标签：`描图`（2）、`线稿`（2）、`绘画`（2）、`手工`（2）、`参考图`（3）、`描图台`（3），均 ≤10 字符；`PICO Space Pro` 为 14 字符，超过自定义标签 ≤10 字符口径，只放入关键词字段。
  - 关键词条数 / 单条长度上限以当期后台为准（待核）；所有者草稿候选关键词为「描图、线稿、参考图、纸面」与「Tracing, line art, reference image, paper」（来源：用户 `商店字段.md`），已全部包含在上表。
- 依据：每个词对应已实现功能或定位（`README.md`、`vibelab.yaml`、`docs/SPEC.md`）；不使用任何第三方 IP 词。

## 6. 首发版本说明（v0.1.2，用户可见）

- 一句话版（短更新字段，实测 185 字符）：

> 描图台 Tracing Table 0.1.2 首发：PICO Space Pro 离线 MR 描图工具——内置原创银杏线稿与 100 mm 校准图、SAF/U盘/分享选图与本机解码、左上/右上/左下三点倒计时标定与米制叠加、透明度/大小/旋转调节与隐藏参考、校准状态窗双向同步、过期定位自动撤销；全离线、无账号、仅申请空间数据权限；6 类 27 个 JVM 测试全过。

- 完整条目版（即 `vibelab.yaml` `version.notes` 原文，YAML 解析实测 945 字符，符合 ≤1000；与当前代码同步，可直接提交）：

> 描图台 Tracing Table 0.1.2（PICO Space Program 参赛版，首个独立开源仓库版本）：
> - 选图：内置原创银杏线稿与 900×900 校准位图；SAF 选择器打开本机/U 盘图片，ImageDecoder 本机解码、sRGB、长边≤2048；支持 ACTION_VIEW/SEND 分享；持久读授权可恢复上次文档，U 盘接回可「重新读取」，换图或切样例释放旧授权。
> - 标定：PICO Spatial SDK 6.3.4 PlaneTrackingManager 平面三角形 + HMDTrackingProvider 头姿；开口双色准星（8 mm 方框、中心留空可见纸角）；3 秒倒计时取左上/右上/左下，边距 2 cm–3 m，含同平面、直角、共线校验与中文引导；头姿 300 ms 超时、锚点移除、边界不覆盖或基准移动 1 mm 即清除叠加。
> - 调节与多窗口：透明度（滑块数值为透明程度 0–100%）、大小 25%–200%、旋转 ±180° 1° 步进且保比例；隐藏/恢复、重置；参考图经透明 AttachmentPanel 固定到标定矩形。除主选图窗 MainPlanarWindow（680×480 dp）与 TracePaperStage Mixed 舞台（参考图/HUD/准星三个 AttachmentPanel）外，新增第二 Planar 窗口 trace_calibration_console（440×640 dp），与 Stage HUD 共享 TraceSession，进度/边长实时显示、滑块双向同步；W2 真机待验。
> - 工程：Kotlin + Spatial Compose，SDK 35，仅 arm64-v8a，useLegacyPackaging=false；27 个 JVM 测试（6 类：几何 9、准星 3、场景 2、倒计时 5、浸泡 3、状态窗 5）0 失败，另有 3 个 androidTest 待设备运行；MIT 许可，Geometry.kt 逐字 vendored 并附 THIRD_PARTY_NOTICES；文档 docs/SPEC.md、ROADSHOW.md、SOAK_CHECKLIST.md。

- 依据：`vibelab.yaml` 第 63–68 行（提交 `6ea99bb` 已与 27 测试 / 双窗口状态同步，不存在 tracespace 文案包那种旧数字问题）；测试分类与 `README.md`「测试与自检」一致。提交前若重跑测试或改版本号，需同步更新本节与自检表（待核）。

## 7. 审核员备注（review notes，建议 ≤1000 字符）

### 7.1 可直接粘贴版（中文，新撰，实测字符数见文末自检表）

> 审核员您好。描图台 Tracing Table v0.1.2（dev.spacepro.tracing）是 PICO Space Pro 离线 MR 描图工具（Kotlin + PICO Spatial SDK 6.3.4，arm64-v8a，SDK 35，MIT）。全离线、无账号、无 INTERNET；aapt2 核验合并权限仅 com.picovr.permission.SPATIAL_DATA 与 AndroidX 自动生成的内部接收器权限；不读相机帧，透视由 PICO 系统合成。
> 复现路径（均匀光照平坦表面、普通纸与铅笔）：1) 启动即选图窗，默认内置原创银杏线稿；可经系统文件选择器选一张无个人信息的图片确认预览与文件名，并测系统「打开方式 / 分享」入口；2) 点「标定纸面」先拒绝空间数据权限，确认仍可选图且出现系统设置引导，再在本人授权设备允许；3) 纸放稳后点「倒计时取点」，3 秒内依次把开口双色准星对准左上、右上、左下（HUD 第 1/2/3 个角），末拍自动取点；被拒（无表面 / 跨平面 / 边距 2cm–3m / 非直角 / 高度超限）时按中文提示重取当前角，已取角保留；4) 成功后参考图按米制尺寸投影；在 HUD 调透明度（透明程度 0–100%，默认 38%）、大小 25%–200%、旋转 ±180°（1° 步进），点「隐藏参考图」查看笔迹；5) 打开「校准状态窗」（440×640 dp）核对三点进度与厘米边长，在 W2 与 HUD 各操作同一滑块确认同步并反复开关；6) 退出重进核对图片引用，U 盘接回点「重新读取」。也可打印 calibration/ginkgo.svg（100×100 mm）按框角标定。detail-1..4 为 Android API 35 离屏渲染的正式界面帧（图内已标注），detail-5 为合成纸样准星对比（图内标注），均非真机截图；真机精度、漂移、W2 同屏与辨识距离需用最终签名包按 docs/SOAK_CHECKLIST.md 复验。联系 {{联系邮箱}}；隐私 {{隐私政策网址}}。

- 仓库 `vibelab.yaml` 现有 `review_notes` 为同主题 851 字符版本（Python 按 Unicode code point 实测，≤1000，已合规），含相同 6 步路径与 detail-5 合成声明，可直接提交；本节为补充 detail-1..4 离屏渲染口径与透明度语义的替换版，二选一即可，替换后请重跑自检器并按后台计数复核。

### 7.2 三点标定：复现步骤详版（供测试脚本 / 人工审核）

前置准备：PICO Space Pro 真机与最终签名 0.1.2 APK（当前仓库产物为 debug 与 unsigned release，release 签名由仓库外脚本处理）；一张平整白纸（或打印仓库 `calibration/ginkgo.svg` 的 100×100 mm 银杏校准图，打印选 100% 实际尺寸）置于桌面或墙面，光照均匀，周围留出安全活动空间；准备普通铅笔。审核无需账号，应用无登录。

1. **启动与选图**：启动后进入主选图窗 `MainPlanarWindow`（Manifest 元数据默认 680×480 dp Planar；`TracingActivity` 继承 `SpatialLaunchActivity`）。首屏为 `TraceWelcome`：左侧银杏校准图缩略（带四角 L 与十字标记）、名称「银杏校准图」与说明「把纸铺平，依次对准左上角、右上角和左下角。」，按钮「选择图片」（次要）与「标定纸面」（深绿主按钮），另有「校准状态窗」入口（来源：`TraceControls.kt` 第 86–88、119–142 行；`store/detail-1.jpg` 画面）。默认即内置原创银杏线稿（`calibration/ginkgo.svg` 渲染的 900×900 位图）。
2. **导入自己的图片**：点「选择图片」走 `ActivityResultContracts.OpenDocument`（`ACTION_OPEN_DOCUMENT`，`image/*`），只读取当场选定的 `content://` 文档；U 盘与文档提供方同走 SAF。也可从其他应用经「打开方式」（`ACTION_VIEW`，`content` + `image/*`）或「分享」（`ACTION_SEND`，`image/*`）送入（Manifest 第 40–54 行）。`ImageDecoder` 本机解码、转 sRGB、长边 ≤2048（设备测试断言 3072×128 → 2048×85），文件名去控制字符并截断 160。取消选择不应报错；损坏 / 不可读进入 `MissingReference` 恢复页，提供「重新读取」（U 盘接回）、「选择图片」、「使用银杏线稿」（来源：`ReferenceImage.kt`、`docs/SPEC.md` §2 第 45 行、`TracingApp.kt` 第 114 行）。
3. **发起标定与授权**：点「标定纸面」。应用检查 `com.picovr.permission.SPATIAL_DATA`：未授予时弹系统权限请求；拒绝后选图窗显示反馈「需要空间数据权限。再次点「标定纸面」可打开系统应用设置。」（`TracingApp.kt` 第 134 行），Stage 内权限关闭时状态为「空间数据权限已关闭，请退出后重新授权。」（第 224 行）；选图、预览、导入等非 MR 功能不受影响（`PRIVACY.md` §3；`store/detail-4.jpg` 即拒绝权限状态的离屏渲染帧，图中示例文件名为受控测试图「公开银杏.png」）。
4. **等待平面识别**：授权后进入 `TracePaperStage`（`Stage(id="TracePaperStage", Immersion(0,0,100), StageStyle.Mixed)`）。`TraceTracking` 每 50 ms 用 `PlaneTrackingManager` 带索引平面三角形与 `HMDTrackingProvider` 头姿，经 vendored 有界射线代码（`dev.spacepro.measure.Geometry`，MIT）求准星命中表面。期间缓慢环顾，让系统识别纸面 / 桌面 / 墙面（来源：`docs/SPEC.md` §3、§5；`README.md` 实现表）。
5. **准星对准第 1 角 · 左上角**：HUD 标题「对准纸面左上角」，进度「第 1 个角，共 3 个」（1 基计数，`TraceControls.kt` 第 182 行 `corner+1`），提示「请看向纸面左上角」。准星为正式 Android Canvas 绘制的开口双色刻线：四条深色外缘 + 白色内芯刻线位于 8 mm 方框内（内缘间距 3.60 mm、外缘 7.90 mm，中心留空直径 ≥3.6 mm），准星面板 0.12 m backing 缩放到 8 mm（`TraceReticle.kt`；`TraceReticleTest` 3 例核验亮 / 暗底中心像素与对比度）。
6. **倒计时取点**：点「倒计时取点」后按钮变为「取消倒计时」，HUD 显示「3 秒后取点」并逐秒递减；在 3 秒内转头保持准星中心对准纸角，倒计时最后一拍调用 `TraceTracking.mark()` 自动取点（纯函数 `countdownTick`；`TraceCountdownTest` 5 例含末拍取点、取消与上千次周期）。本版本没有键盘取点路径；手柄射线 / 凝视+捏合操作标准 Compose 控件的真机表现待验（`docs/SPEC.md` §9 第 4 条；`vibelab.yaml` `features` 仅声明 `controller_support`，未勾选 mixed_reality）。
7. **第 2、3 角**：第 1 点有效后推进到「对准纸面右上角」（第 2 个角），同样倒计时取点；再推进到「对准纸面左下角」（第 3 个角）。`PaperRegistration.add` 校验：三点属同一平面 id、点有限、两条边长度均在 0.02–3 m、第三点相对顶边偏斜不超过边长 42%、高度 0.02–3 m；失败返回中文原因且不回退步骤、不丢已取角，可点「重新取点」重取当前角（`TraceGeometry.kt` 第 49–68 行；`TraceControls.kt` 第 189 行）。
8. **完成与投影**：第三点通过后建立 `PaperFrame`（中心 / 右 / 上 / 法线 / 宽高，米），参考图在 0.5 m 透明 `AttachmentPanel`（id `tracing-controls` 之外的参考图面板）内按纸面米制坐标做宽高适配与中心旋转，再把面板缩放到标定矩形并沿法线抬升 1 mm 避免 z-fighting（`TraceScene.kt`；`docs/SPEC.md` §5）。HUD 切换到调节态：透明度 / 大小 / 旋转三个选择项、− / 滑块 / ＋ 与实时数值（透明度显示透明程度百分比，默认状态 alpha 0.62 → 显示 38%，与 `detail-3.jpg` 一致），按钮「隐藏参考图 / 显示参考图」「重新标定」「状态窗」「退出」。
9. **第二窗口 W2**：点 W1「校准状态窗」或 HUD「状态窗」，经 `navigator.openWindowContainer("trace_calibration_console", …)` 打开 440×640 dp Planar 窗口（`TraceConsoleWindow`）。窗内显示「描图台 · 校准状态窗」、参考图信息、「三点标定」进度（左上 / 右上 / 左下逐项）、尚未进入时的引导「尚未进入透视标定：在主窗口点『标定纸面』，或点下方『进入透视标定』」、与 HUD 同源的调节面板、「进入透视标定」「隐藏参考图 / 显示参考图」「关闭状态窗」，以及 100 mm 银杏校准建议。W2 与 Stage HUD 共享进程级 `TraceSession`，角点进度 / 状态 / 边长（整厘米）由 Stage 发布，调节双向钳制同步（`TraceSession.kt`、`TraceConsoleLogicTest` 5 例）。W2 的真机打开 / 摆放 / 缩放 / 同屏 / 反复开关尚待头显验收。
10. **失效、恢复与打印替代路径**：跟踪暂停、头姿时间戳超过 300 ms 未更新或为未来时间、已选锚点 REMOVED、新平面边界不再覆盖已取角 / 当前命中点、固定基准任一点位移超过 1 mm 时，应用清空叠加与标定并显示对应状态句（`TraceTracking.kt`、`TraceGeometry.kt`）。替代精度路径：在电脑上打印仓库 `calibration/ginkgo.svg`（SVG 根元素 `width="100mm" height="100mm"`，含四角 L 标记与 `#23756a` 银杏线），按 100% 打印后测量 100 mm 方框，取框的三个角走步骤 5–7；完成后用尺检查边中点、叶柄，并从侧面 / 正面检查对齐（`README.md`「使用」末段、W2 底部建议文案）。

### 7.3 取点拒绝 / 失效原因与复现处理

| 条件（代码位置） | 应用内中文提示（原文） | 审核复现与处理 |
| --- | --- | --- |
| 无有效表面 / 射线未命中平面（`TraceGeometry.kt:51`） | 未识别到有效表面 | 缓慢环顾等 PlaneTracking 识别纸面；把准星移到纸面上再倒计时 |
| 三点不属于同一平面 id（`TraceGeometry.kt:53`） | 请在同一平面上选角 | 换同一纸张 / 墙面的角点重取当前步；已取角保留 |
| 两角间距超出 2 cm–3 m（`TraceGeometry.kt:58`） | 两角间距须为 2 厘米至 3 米 | 改用尺寸合适的纸或调整头显距离 |
| 第三点偏斜超过边长 42%（`TraceGeometry.kt:65`） | 请对准左下角，让两条纸边接近直角 | 重取第 3 角左下角，使两纸边接近垂直 |
| 纸边高度超出 2 cm–3 m（`TraceGeometry.kt:68`） | 纸面高度须为 2 厘米至 3 米 | 调整纸面高度 / 距离后重取 |
| 已有完成 frame 时重复标定（`TraceGeometry.kt:49`） | 纸面已定位，可重新取点 | 需重做时点「重新标定」重置状态 |
| 头姿 >300 ms 未更新 / 未来时间戳（`TraceTracking.kt`） | tracker 状态句（跟踪暂停类） | 稳住头显；超时后叠加自动撤销，重新走三点 |
| 锚点移除 / 基准位移 >1 mm / 边界不覆盖（`TraceTracking.kt:273-285`） | 状态句由 `tracker.message` 发布；叠加清除 | 纸张移动后按引导重新标定 |
| Stage 无法显示 / 退出异常（`TracingApp.kt:222-223`） | 绘图表面无法显示，请退出后重新打开。／请按系统主键返回，或再点一次退出。 | 退出 Stage 重进；仍失败则重启应用 |

- 反馈语义：取点校验失败只更新中文错误句、不回退步骤、已取角保留；倒计时期间页面暂停 / 权限丢失 / tracker 更换会取消倒计时，`onPause` 重置秒数（`docs/SPEC.md` §5、`TraceCountdown.kt`）。
- 审核诚实口径：商店 `detail-1`～`detail-4` 是 Android API 35 离屏渲染的**正式应用界面帧**（每张图左下角脚注均含「Android API 35 · 正式应用界面离屏渲染」；`detail-2`～`detail-4` 另附状态后缀「受控标定步骤 / 受控就绪状态 / 拒绝权限状态」，`detail-1` 仅基础脚注，2026-12-04 逐张看图复核），不是 PICO 真机透视截图；`detail-5` 是同一正式准星绘制代码在亮 / 暗合成纸样上的离屏对比，左下角脚注标注「正式游标绘制 · 合成亮纸与暗纸样例」，`store/README.md` 明确其「不是真机截图」。真机平面精度（100 mm 框 + 卷尺实测）、漂移、W2 同屏、准星辨识距离、输入链路与 30 分钟 soak 为仓库自列待验收项（`README.md`「已验证与仍需头显的事项」、`docs/SOAK_CHECKLIST.md`）；在真机证据完成前，商店文案不宣称已通过真机精度验证。

## 8. 年龄分级要点（分级问卷填报参考）

| 问卷维度 | 应用实际情况（可核实） | 建议填报口径 |
| --- | --- | --- |
| 暴力 / 血腥 | 无任何暴力、战斗、伤害画面或描写；内容为单张参考图描线工具与原创银杏线稿 | 无 |
| 色情 / 裸露 | 无；界面为选图窗、标定 HUD、调节面板与校准状态窗 | 无 |
| 恐怖 / 惊悚 | 无惊吓画面；MR 透视由 PICO 系统彩色 VST 合成，引导语为中性操作提示；应用无音效 / 触觉设计（代码未见音频或震动调用，待核：以最终包为准） | 无 |
| 语言 / 脏话 | 无用户聊天或 UGC 文本；界面文案为简体中文操作说明，无粗口；图片文件名仅显示用户所选文件名（去控制字符、截断 160） | 无 |
| 毒品 / 烟酒 | 无 | 无 |
| 赌博 / 抽奖 / 概率 | 无；倒计时为取点计时，不含随机奖励 | 无 |
| 广告 / 内购 / 付费 | v0.1.2 无广告、无内购、无订阅、无商业化代码路径；所有者上架准备文档拟「免费下载、无内购」（来源：用户 `商店字段.md` 首段），最终以后台定价配置为准 | 无广告、无内购（待后台确认） |
| 用户生成内容 / 社交 | 用户自选图片仅在本机解码与私有状态中引用；无账号、无聊天、无多人、无公开展示；Manifest 仅注册 VIEW/SEND **接收**入口，应用本身不导出 / 分享文件 | 无交互型 UGC / 无社交 |
| 网络与数据收集 | 无 INTERNET 权限、源码无网络请求；无统计 / 崩溃上报 / 广告 SDK；`allowBackup="false"` | 不收集个人数据 |
| 特殊题材 / 内容来源 | 唯一内置线稿为项目原创银杏叶（`calibration/ginkgo.svg`，MIT，笔画色 `#23756a`）；图标为原创纸张 + 定位角 + 笔迹 SVG 与 Blender 渲染的翡翠绿六棱铅笔模型（`artwork/README.md`，MIT）；不对应任何第三方游戏 / 影视角色或美术 | 按「应用 · 绘画、手工与创作 / 实用工具」类别如实填报；建议全年龄 |
| 现实空间使用 | MR 透视与 Stage 要求用户在真实桌面 / 墙面附近手动摆纸取角；应用引导语提示铺平纸张、均匀光照；无强制边界系统（PICO 系统边界是否覆盖待核） | 可在审核备注说明建议在开阔、安全空间使用 |

- 建议结论：**全年龄**（对应 IARC 常见 3+ / Everyone 口径）；CLI 官方预设标签为「实用工具」`vibelab_server_vibe_app_tag_utility`，网页应用属性拟选「应用」、分类「绘画、手工与创作」（来源：用户 `商店字段.md` 应用属性行；`vibelab.yaml` `category: application`）。PICO 后台年龄分级问卷选项与最终评级以提交时后台 / IARC 结果为准，填 `{{适龄分级}}`（待核）。国区开发者账号按规则需手机号实名（`vibelab_rules.json` `account/cn_phone_real_name_required=true`）；国区上架还涉及内容审核与资质字段（官方规范：https://developer-cn.picoxr.com/document/distribute/app-publish-first-version/ 、内容审核：https://developer-cn.picoxr.com/document/distribute/content-review-for-mainland-china/ ），具体以平台当期规则与发行方资质为准。

## 9. 权限说明（权限声明 / 隐私问卷口径）

| 权限或能力 | 是否申请 | 事实依据与说明 |
| --- | --- | --- |
| `android.permission.INTERNET`（网络访问） | 否 | `AndroidManifest.xml` 未声明；`PRIVACY.md` §1 与 README 均声明无网络代码、飞行模式主流程可用 |
| `com.picovr.permission.SPATIAL_DATA`（PICO 空间数据） | 是（唯一业务运行时权限） | Manifest 第 9 行声明；仅在点「标定纸面」后用于 `PlaneTrackingManager` 平面三角形、`HMDTrackingProvider` 头姿、三点取角 / 准星求交 / 失效判定（`PRIVACY.md` §3、`docs/SPEC.md` §3）。拒绝后选图窗与导入功能正常，仅标定不可用并显示系统设置引导 |
| `android.hardware.vr.headtracking`（uses-feature） | 声明但 `required="false"` | Manifest 第 4–7 行；头追为能力特性而非权限 |
| 相机权限（`CAMERA`） | 否 | Manifest 无 CAMERA；`PRIVACY.md` §3 明确应用不调用摄像头取流、不录制 / 保存房间影像，彩色透视由 PICO 系统 VST 合成，消费的是平面与位姿数据 |
| 存储全量权限（`READ/WRITE_EXTERNAL_STORAGE`、`MANAGE_EXTERNAL_STORAGE`） | 否 | 选图走系统 SAF（`ACTION_OPEN_DOCUMENT`，含 U 盘 / 文档提供方 / 云盘提供方），应用只能读当场选定的 `content://` 文档；无 FileProvider 导出需求（本版不导出文件） |
| 麦克风 / 位置 / 通讯录 / 电话 / 短信 | 否 | Manifest 未声明，代码无相关调用路径 |
| `android.permission.VIBRATE` | 否 | Manifest 未声明；本版交互以视觉反馈为主（触觉 / 音效开关在本应用中不存在，勿照抄 TraceSpace 文案） |
| `dev.spacepro.tracing.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | 构建自动生成 | 对 debug APK 执行 `aapt2 dump permissions` 实测合并权限仅 SPATIAL_DATA 与该项（`README.md` 第 49 行、`PRIVACY.md` §1）；AndroidX/AGP 生成、signature 保护级别，非向用户申请的运行时权限 |
| 数据存储 | 仅应用私有状态 | 唯一持久用户相关状态是上次所选文档的 `content://` URI（仅当提供方支持持久授权时，存于私有 `SharedPreferences` 的 `reference` 键）；标定 / 调节状态（透明度、大小、旋转）为运行期状态、不跨会话持久化；`android:allowBackup="false"`（`PRIVACY.md` §2、§4） |
| 数据收集 / 第三方 SDK | 无收集 | 无账号、无统计 / 崩溃上报 / 广告 SDK、无网络请求；PICO Spatial SDK 6.3.4 与 AndroidX / Compose 为构建期公开依赖与运行时平台能力，适用 PICO 许可与设备条款；测试依赖仅 `testImplementation` / `androidTest`，不进商店包 |
| 隐私政策 | 待填 | `{{隐私政策网址}}`（发行方提供公开 HTTPS URL）；仓库已有中英双语 `PRIVACY.md`（与 Manifest 权限和代码行为一致），可直接作为政策文本托管；`{{发行主体}}`、`{{联系邮箱}}`、`{{生效日期}}`、`{{适龄分级}}` 由发行方在政策与商店表单中补齐 |

- 给审核 / 隐私问卷的一句话口径：**本应用全离线、无账号、不申请网络或相机 / 麦克风 / 存储权限；唯一业务运行时权限 `com.picovr.permission.SPATIAL_DATA` 仅在设备本地用于三点标定与过期定位撤销，参考图片与空间数据不离开头显、不与第三方共享。**

## 10. 详情图标题（海报与详情图图内标题 / 图注）

现有物料（规格与画面来源：`tracing-table-xr/store/README.md` 清单；像素尺寸 2026-12-04 用 `sips -g pixelWidth -g pixelHeight` 逐张复核，与 Vibe Lab 规格一致；文件均在 `~/Developer/Personal/tracing-table-xr/store/`）：

| 物料文件（实测尺寸） | 实际画面（已逐张看图核实） | 图内现有主标题（可直接沿用） | 建议商店图注 /  alt 文案 |
| --- | --- | --- | --- |
| `poster-2560x1440.jpg`（2560×1440 JPG，约 163 KiB，宽海报必填） | 米白到浅绿渐变版式：左侧「描图台」大字 +「Tracing Table」+ 分隔线 +「把参考图放到纸面上。」；右侧浅绿方块内为 3D 翡翠绿六棱铅笔在带两个 L 角标记的白纸上画 S 形笔迹的主视觉 | **描图台**（副题 Tracing Table） | 把参考图放到纸面上 · MR 三点标定描图工具（PICO Space Program 参赛作品） |
| `square-poster-1024.jpg`（1024×1024 JPG，约 67 KiB，赛事方海报） | 上方居中浅绿方块内同一铅笔纸张主视觉；下方「描图台」「Tracing Table」、分隔线、「把参考图放到纸面上。」 | **描图台** | Tracing Table · 离线 MR 空间描图 · PICO Space Program 参赛作品 |
| `icon-1024.png`（1024×1024 PNG，约 0.55 MiB） | 不透明平面图标：纸张 + 两个定位 L 角 + 笔迹 + 翡翠铅笔主视觉；CLI `app.icon` 使用；网页表单图标格式限 JPG/JPEG ≤4 MiB，必要时按 `store/README.md` 给的 `sips -s format jpeg` 命令转换 | （图标无文字） | 描图台应用图标；另有 `icon-layers/layer-0..2.png` 与 `app/src/main/res/drawable-nodpi/icon_3d_layer_*.png` 三层 R1001 源（layer-0 经 `shasum` 比对字节一致，其余两层按 `store/README.md` 记录同源） |
| `detail-1.jpg`（2560×1440 JPG，约 197 KiB；源材料 `详情图/01-选择参考图.jpg`） | 品牌行 + 大标题「从一张参考图开始」+ 副题「用自带银杏线稿试试，也能从文件中选择自己的图片。」；白色卡片内为正式选图窗离屏帧：银杏校准图缩略、「银杏校准图」、「把纸铺平，依次对准左上角、右上角和左下角。」、「选择图片」/「标定纸面」按钮；脚注「Android API 35 · 正式应用界面离屏渲染」 | **从一张参考图开始** | 内置原创银杏线稿开箱即用；也支持系统文件选择器、U 盘与其他应用分享送入 |
| `detail-2.jpg`（2560×1440 JPG，约 210 KiB；`02-三角标定.jpg`） | 标题「依次对准三个纸角」+ 副题「先左上，再右上、左下。倒计时给你留出对准的时间。」；HUD 帧：「对准纸面左上角」「第 1 个角，共 3 个」「请看向纸面左上角」、「倒计时取点」/「退出」；脚注「…受控标定步骤」 | **依次对准三个纸角** | 3 秒倒计时依次记录左上 → 右上 → 左下；同平面、2 cm–3 m、直角校验，无效取点保留已取角 |
| `detail-3.jpg`（2560×1440 JPG，约 198 KiB；`03-调节叠图.jpg`） | 标题「边描，边调参考图」+ 副题「调整透明度、大小和角度，或临时隐藏叠图看笔迹。」；调节面板：透明度 / 大小 / 旋转选项卡、数值「38%」、−/滑块/＋、「隐藏参考图」/「重新标定」/「退出」；脚注「…受控就绪状态」 | **边描，边调参考图** | 透明度 0–100%（透明程度）、大小 25–200%、旋转 ±180° 1° 步进保比例；一键隐藏核对纸上笔迹 |
| `detail-4.jpg`（2560×1440 JPG，约 224 KiB；`04-空间权限说明.jpg`） | 标题「标定前，请求空间权限」+ 副题「查看已选图片仍可正常使用；要定位纸面时，再处理权限。」；拒绝权限状态选图窗：示例文件名「公开银杏.png」、反馈「需要空间数据权限。再次点『标定纸面』可打开系统应用设置。」、「选择图片」/「标定纸面」；脚注「…拒绝权限状态」 | **标定前，请求空间权限** | 唯一业务权限为 PICO 空间数据；拒绝后选图照常，引导到系统设置补开 |
| `detail-5.jpg`（2560×1440 JPG，约 208 KiB；`05-亮暗纸角.jpg`） | 标题「让纸角留在准星中心」+ 副题「深浅双色刻线之间留有空隙，方便看见纸角。」；左右两卡片为正式准星绘制代码在合成亮纸（米白网格）与暗纸（深灰网格）上的离屏对比，均含绿色 L 角与银杏笔画；左下角脚注「正式游标绘制 · 合成亮纸与暗纸样例」 | **让纸角留在准星中心** | 8 mm 双色开口准星、中心留空 ≥3.6 mm；亮 / 暗纸底像素对比测试通过（合成纸样，非真机截图） |

- 品牌与色板口径（代码可核实）：界面色值 `Ink #203632`、`MutedInk #455E58`、`Jade #1B6458`、`Frost #CCDFEAE5`（来源：`TraceControls.kt` 第 55–59 行）；银杏线稿笔画色 `#23756a`（`calibration/ginkgo.svg`）。商店位图为所有者 2026-12-04 上架材料包成品，仓库 `store/` 只存位图与三层图标源，**图内字体与生成脚本不在本仓**（待核：若需重渲 / 改字，需向材料包来源确认字体授权与脚本）。
- 物料真实性与后续：`detail-1..4` 必须保留「Android API 35 · 正式应用界面离屏渲染」脚注口径，不得改标为真机截图；`detail-5` 必须保留「合成亮纸与暗纸样例」标注。所有者计划在获准、清空身份标识的实体纸环境补拍一张真实取点图，再决定替换或增补详情图（来源：`store/README.md`「事实边界」、用户 `审核复现与本人待填.md` 末条）；真机 2560×1440 捕获完成后可新增 detail 槽位（上限 7 张，现注册 5 张），图内标题可沿用本表。

---

# 二、English Copy (for the English store fields / possible overseas track)

> Note on language: the shipped app UI is Simplified Chinese only; only the launcher name localizes to "Tracing Table" under non-Chinese system languages (`app/src/main/res/values/strings.xml`). The English copy below is for the English store listing fields and a future overseas track; do not claim an in-app English interface (source: `docs/SPEC.md` §9 item 8).

## 1. App Name

- Primary manifest name (exact `vibelab.yaml` `app.name`, 17 code points, within the 50-char limit): **描图台 Tracing Table**
- English storefront name: **Tracing Table** (default `app_name` in `res/values/strings.xml`; README title; poster wordmark)
- Chinese storefront name: **描图台** (`res/values-zh/strings.xml`; owner draft display name)
- Descriptive alternative (measured 36 chars, within the 50-char name limit): **Tracing Table: MR Paper Tracing Desk**
- Package name (for review / forms, not the display name): `dev.spacepro.tracing` (source: `README.md` header, `store/README.md`). The package name is immutable after first submission per `vibelab_rules.json`; confirm with the publisher before the first China submission.

## 2. Subtitle / Tagline

- Primary English tagline (76 characters, within the 80-char limit):

> Tracing Table: overlay a reference on real paper, mark three corners, trace.

- Alternative from the owner's draft (54 characters):

> Place a reference on paper and adjust it as you trace.

- Chinese master slogan (30 characters, exact `vibelab.yaml` `app.slogan`): `把参考图叠到真实纸面：三点标定、调透明度大小旋转，照着描线。`
- Basis: three-corner calibration and opacity/scale/rotation from `README.md` and `vibelab.yaml`; wording aligned with the owner draft `商店字段.md` and the poster line "把参考图放到纸面上。"

## 3. Short Description

> An offline MR tracing tool for PICO Space Pro: start with the bundled original ginkgo line art or pick your own image from the system file picker, a USB drive or another app's Share sheet. Use a 3-second countdown to mark the top-left, top-right and bottom-left paper corners, registering the image at true metric size on paper, a board or a wall. Tune transparency, scale and rotation, hide the overlay to check your pencil lines, and follow corner progress in the optional calibration console. Fully offline, no account, no network permission.

- Length: measured in the self-check table at the end; targets the web short-description field whose live limit is not separately recorded in `vibelab_rules.json` (to be confirmed in the backend). For the CLI one-line slogan use the 30-character Chinese master slogan quoted in §二.2 (the exact committed `vibelab.yaml` `app.slogan`); the 76-character English tagline in §二.2 is the English store-field option.
- Basis: flow and labels from `README.md` "Usage", `TraceControls.kt` and `docs/SPEC.md` §2; offline stance from `PRIVACY.md` §1.

## 4. Long Description

### 4.1 Full web / CLI version (newly written, measured within the 1000-code-point cap)

> 【PICO Space Program Entry】
> **Tracing Table (描图台)** is an offline MR tracing tool for PICO Space Pro. Pick an image, mark three paper corners at metric size, and trace over the layer.
> - Images: original bundled ginkgo art (100 mm calibration SVG) or your own via SAF/USB/Share. On-device decode (long edge <=2048); offline; last image remembered.
> - Calibration: grant Spatial Data in the Mixed stage. The open dual-tone reticle (8 mm frame, >=3.6 mm clear center) aims the corner; a 3 s countdown captures TL/TR/BL; geometry checks reject bad marks with Chinese prompts and keep earlier corners.
> - Adjust: transparency 0-100% (default 38%), scale 25-200%, rotation +/-180 in 1-degree steps; hide to check strokes. The 440x640 dp console syncs sliders/progress; stale pose or >1 mm shift clears overlay.
> - Private: offline, no account; only com.picovr.permission.SPATIAL_DATA is used on-device; no camera/network/storage perms. Publisher {{发行主体}}; contact {{联系邮箱}}; privacy {{隐私政策网址}}.

- Basis: every parameter maps to `README.md`, `docs/SPEC.md` §2–§5, `TraceSession.kt`, `TraceGeometry.kt`, `TraceReticle.kt` and `PRIVACY.md`. The field is written to the recorded 1000 code-point cap shared by the web form and CLI; re-check the backend counter after replacing placeholders (to be confirmed).
- The committed Chinese CLI description (`vibelab.yaml` `app.description`, 827 parsed characters) is quoted verbatim in §一.4.2 and is already in sync with the current code.

## 5. Keywords and Tags

- English keyword set (16 terms, quoted in §一.5): `Tracing Table` `MR tracing` `trace drawing` `line art` `ginkgo drawing` `reference image` `paper tracing` `spatial drawing` `three-corner calibration` `countdown mark` `learn to draw` `sketch practice` `drawing tool` `crafts` `offline app` `PICO Space Pro`.
- Chinese keyword set (17 terms) is listed in §一.5 for the zh-CN storefront.
- Tag posture: the CLI manifest carries exactly one official preset key, `vibelab_server_vibe_app_tag_utility` ("实用工具" / Utilities); the web form allows up to 10 dictionary tags plus custom tags of at most 10 characters each (suggested Chinese custom tags `描图` `线稿` `绘画` `手工` `参考图` `描图台`). `PICO Space Pro` is 14 characters and exceeds the custom-tag limit, so keep it in the keyword field only. Live keyword count/length limits are subject to the backend (to be confirmed).
- Every term maps to a shipped feature or the positioning in README / vibelab / SPEC; no third-party IP names are used.

## 6. First Release Notes (v0.1.2, user-facing)

- One-line version (short What's New field):

> Tracing Table 0.1.2 first release: an offline MR tracing tool for PICO Space Pro — original ginkgo line art and a 100 mm calibration sheet, SAF/USB/Share image import with on-device decode, three-corner countdown calibration at metric size, opacity/scale/rotation controls with hide-reference, a synced calibration console, and automatic invalidation of stale overlays. Fully offline, no account, only the Spatial Data permission; 27 JVM tests pass.

- Full bullet version (English rewrite of the current `vibelab.yaml` `version.notes`, measured within the 1000-code-point cap):

> **Tracing Table (描图台) v0.1.2 — first release**
> - Images: bundled original ginkgo art (100 mm SVG / 900x900 bitmap); SAF picker for local/USB images; on-device ImageDecoder (sRGB, long edge <=2048); View/Send intake; persistent grants restore the last doc; USB Re-read; switching releases grants.
> - Calibration: Spatial SDK 6.3.4 plane triangles + head pose; open dual-tone reticle (8 mm, >=3.6 mm center); 3 s countdown for TL/TR/BL; edges 2 cm-3 m with plane/right-angle checks and Chinese prompts; >300 ms stale pose, removed anchor, uncovered points or >1 mm shift clears overlay.
> - Windows: 680x480 dp MainPlanarWindow + Mixed TracePaperStage (reference/HUD/reticle panels) + 440x640 dp trace_calibration_console sharing TraceSession with HUD; progress/cm live; sliders sync; W2 on-device pending.
> - Engineering: Kotlin + Spatial Compose, SDK 35, arm64-v8a, 16 KB alignment; 27 JVM tests / 6 classes (9+3+2+5+3+5) at 0 failures; 3 androidTest pending device; MIT with vendored Geometry.kt.

- Basis: `vibelab.yaml` `version.notes` (committed at `6ea99bb`, already current with the 27-test / dual-window state), `README.md` "Build and test". Re-run tests before freeze if code changes (to be confirmed).

## 7. Reviewer Notes

### 7.1 Paste-ready English field note (compact; measured count in the end table)

> Reviewers: Tracing Table v0.1.2 (dev.spacepro.tracing) is an offline MR tracing app for PICO Space Pro (Spatial SDK 6.3.4, arm64-v8a). Offline, no account, no INTERNET; aapt2 shows only com.picovr.permission.SPATIAL_DATA plus an auto receiver permission; no camera frames read.
> Key path: bundled ginkgo or a SAF/USB/Share image; deny then grant Spatial Data (denial keeps the picker with a settings guide); on flat paper use the 3 s countdown and open reticle to mark TL, TR, BL in order (HUD 1/2/3; invalid prompts keep earlier corners); tune transparency/scale/rotation and hide the overlay to inspect strokes; verify the 440x640 dp console progress/cm and slider sync with the HUD plus W2 toggling; re-enter for the image reference and USB Re-read; the 100 mm ginkgo.svg supports printed corners. detail-1..4 are labelled off-screen UI renders; detail-5 is a labelled synthetic comparison, not a capture; device checks pending per docs/SOAK_CHECKLIST.md. Contact {{联系邮箱}}; privacy {{隐私政策网址}}.

- The recommended text for the Chinese PICO backend / `vibelab.yaml` `review_notes` is the Chinese paste-ready note in §一.7.1 (the committed yaml note is already 851 code points and compliant). After replacing placeholders with real values, re-check the backend counter.

### 7.2 Full reproduction script (English)

Prerequisites: a PICO Space Pro headset with the final signed 0.1.2 APK (the repo builds debug and unsigned release only; release signing is external); a flat white sheet or the printed `calibration/ginkgo.svg` 100 mm ginkgo sheet at 100% print scale, even lighting, clear space, a pencil. No account or review account is needed.

1. Launch into `MainPlanarWindow` (Manifest default 680x480 dp Planar): the welcome desk shows the bundled ginkgo thumbnail, "银杏校准图", the line "把纸铺平，依次对准左上角、右上角和左下角。", and buttons 选择图片 / 标定纸面 / 校准状态窗 (`TraceControls.kt`; `store/detail-1.jpg`).
2. Pick an image via SAF `ACTION_OPEN_DOCUMENT` (`image/*`, USB/document providers included), or receive one through `ACTION_VIEW` (content, image/*) / `ACTION_SEND` (image/*). Decode is on-device ImageDecoder (sRGB, long edge ≤2048); cancelling the picker is harmless; an unreadable/missing USB document opens the recovery page with 重新读取 / 选择图片 / 使用银杏线稿 (`ReferenceImage.kt`).
3. Tap 标定纸面. Deny SPATIAL_DATA first: the desk stays functional and shows "需要空间数据权限。再次点「标定纸面」可打开系统应用设置。" (`TracingApp.kt:134`); the stage shows "空间数据权限已关闭，请退出后重新授权。" (`TracingApp.kt:224`). Then grant on your own authorized device.
4. Enter `TracePaperStage` (`Immersion(0,0,100)`, Mixed). `TraceTracking` ray-casts the 50 ms PlaneTracking triangles and HMD pose via the vendored MIT `Geometry.kt`; look around slowly until the surface is hit.
5. Aim the open dual-tone reticle at the sheet's top-left L corner: an 8 mm engraved frame with ≥3.6 mm clear center (`TraceReticle.kt`; 3 pixel-contrast tests on light/dark backgrounds). HUD reads "对准纸面左上角" and "第 1 个角，共 3 个" (1-based).
6. Tap 倒计时取点; the button becomes 取消倒计时 and the HUD counts "3 秒后取点"; keep the reticle on the corner and the last tick calls `mark()` (`TraceCountdown.kt`; 5 countdown tests).
7. Repeat for top-right (corner 2) and bottom-left (corner 3). Validation requires one plane, edges 2 cm-3 m, skew ≤42% of the span and height 2 cm-3 m; failures return the exact Chinese strings tabulated in §一.7.3 without losing earlier corners; use 重新取点 for the current corner. No keyboard capture path exists in this version; controller-ray / gaze-pinch operation of standard Compose controls is pending device verification (`SPEC.md` §9.4; yaml `features` lists only `controller_support`).
8. On success the metric `PaperFrame` places the reference in transparent AttachmentPanels with a 1 mm normal lift; the HUD switches to the adjustment panel (transparency/scale/rotation tabs, −/slider/＋, live value; transparency is the transparency degree, default state alpha 0.62 → displayed 38%, matching `detail-3.jpg`), plus 隐藏参考图 / 重新标定 / 状态窗 / 退出.
9. Open W2 `trace_calibration_console` (440x640 dp) from W1 or the HUD: it lists the three corners, live status and whole-cm edge sizes, hosts the same `TraceAdjustmentPanel` bound to process `TraceSession`, and offers 进入透视标定 / hide / 关闭状态窗. Verify slider bidirectional sync and repeated open/close on device (logic covered by 5 `TraceConsoleLogicTest` cases; device behavior pending).
10. Invalidation: >300 ms stale/future pose, removed anchor, uncovered marks or >1 mm baseline shift clear the overlay. Printed-sheet path: print `calibration/ginkgo.svg` (root SVG `width="100mm" height="100mm"` with L marks) at 100%, measure the 100 mm box, mark its three corners, then check edge midpoints, petiole and side/front alignment with a ruler.

## 8. Age Rating Points (questionnaire reference)

| Dimension | Actual state (verifiable) | Suggested answer |
| --- | --- | --- |
| Violence / gore | None; a single-image tracing tool with one original ginkgo line drawing | None |
| Sexual content / nudity | None; UI is a picker, calibration HUD, adjustment panel and console | None |
| Horror / scares | None; neutral Chinese operation prompts and system color passthrough; no audio/haptic design found in code (to be confirmed on the final build) | None |
| Profanity / language | No chat or user text; Chinese UI copy contains no profanity; selected file names are sanitized (control chars removed, truncated to 160) | None |
| Drugs / alcohol / tobacco | None | None |
| Gambling / lottery / chance | None; the countdown is a capture timer, not a random reward | None |
| Ads / IAP / paid | v0.1.2 has no ads, IAP, subscription or monetization code path; the owner's preparation doc plans free download with no IAP (final backend pricing to be confirmed) | No ads, no IAP (pending backend) |
| UGC / social | Imported images are decoded on-device and referenced privately; no account, chat, multiplayer or public UGC; the Manifest only registers inbound View/Share intents and the app exports no files | No interactive UGC / no social |
| Network / data collection | No INTERNET permission, no networking code, no analytics/crash/ad SDK; `allowBackup="false"` | No personal data collected |
| Special themes / content sources | The only bundled art is an original ginkgo line drawing (`calibration/ginkgo.svg`, MIT, stroke `#23756a`); the icon is an original paper/L-corner/笔迹 SVG plus a Blender-rendered emerald pencil (`artwork/README.md`, MIT); no third-party game/film characters or art | Answer as an application in Drawing, crafts and creativity / Utilities; likely all-ages |
| Real-world space use | Manual paper placement on a real desk/wall with even lighting; guidance assumes a clear safe space; whether the PICO system boundary covers this is to be confirmed | Note "use in a clear, safe space" if asked |

- Suggested conclusion: **Everyone / all-ages** (roughly IARC 3+); the CLI preset tag is `vibelab_server_vibe_app_tag_utility`. The final PICO questionnaire options and rating depend on the live backend / IARC result and the publisher's `{{适龄分级}}` (to be confirmed). China-region developer accounts require real-name phone verification per `vibelab_rules.json`; mainland content review and qualification fields apply per the official China publish guide (https://developer-cn.picoxr.com/document/distribute/app-publish-first-version/ ).

## 9. Permissions Statement (privacy questionnaire wording)

| Permission / capability | Requested? | Evidence and explanation |
| --- | --- | --- |
| `android.permission.INTERNET` | No | Not declared in `AndroidManifest.xml`; `PRIVACY.md` §1 and README state no networking code and offline main flow |
| `com.picovr.permission.SPATIAL_DATA` | Yes — the only business runtime permission | Manifest line 9; used only after tapping Calibrate paper for `PlaneTrackingManager` geometry, `HMDTrackingProvider` pose, reticle ray intersection, three-corner capture and invalidation (`PRIVACY.md` §3; `SPEC.md` §3). Denial keeps the picker/import working and routes to system settings |
| `android.hardware.vr.headtracking` (uses-feature) | Declared with `required="false"` | Manifest lines 4–7; a capability feature, not a runtime permission |
| Camera (`CAMERA`) | No | No CAMERA permission; the app never streams or records camera frames; color passthrough is system-composited and the app consumes plane/pose data only |
| Broad storage (`READ/WRITE_EXTERNAL_STORAGE`, `MANAGE_EXTERNAL_STORAGE`) | No | Image picking uses SAF `ACTION_OPEN_DOCUMENT` (USB / document / cloud providers); only the single selected `content://` document is readable; the app exports no files and needs no FileProvider |
| Microphone / location / contacts / phone / SMS | No | Not declared; no such code paths |
| `android.permission.VIBRATE` | No | Not declared; this version uses visual feedback only (do not copy TraceSpace's haptic/sound claims) |
| `dev.spacepro.tracing.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | Build-generated | `aapt2 dump permissions` on the built debug APK shows only SPATIAL_DATA plus this AndroidX/AGP signature-level internal permission (`README.md` line 49; `PRIVACY.md` §1) |
| On-device storage | App-private state only | The sole persistent user-related state is the last selected document URI in private `SharedPreferences` (`reference` key) when the provider grants persistence; calibration/adjustment state is in-memory; `android:allowBackup="false"` (`PRIVACY.md` §2/§4) |
| Data collection / third-party SDKs | None collected | No account, analytics, crash reporting or ad SDK and no network requests; PICO Spatial SDK 6.3.4 and AndroidX/Compose are public build dependencies and the runtime platform under PICO terms; test dependencies never ship |
| Privacy policy | Placeholder | `{{隐私政策网址}}` to be supplied by the publisher as a public HTTPS URL; the repo already ships a bilingual `PRIVACY.md` consistent with the manifest and code, suitable to host at that URL; `{{发行主体}}`, `{{联系邮箱}}`, `{{生效日期}}`, `{{适龄分级}}` also pending |

- One-line privacy statement: **Tracing Table is fully offline with no account and no network/camera/microphone/storage permissions; its only business runtime permission, `com.picovr.permission.SPATIAL_DATA`, is used on-device for three-corner calibration and stale-overlay invalidation, and reference images plus spatial data never leave the headset or reach third parties.**

## 10. Detail Image Titles (in-image headlines / captions)

Committed assets (dimensions re-verified with `sips` on 2026-12-04; content checked image by image; source mapping in `tracing-table-xr/store/README.md`):

| Asset | Actual screen (verifiable) | Existing in-image headline | Suggested caption / alt |
| --- | --- | --- | --- |
| `poster-2560x1440.jpg` (2560×1440 JPG, required wide poster) | Cream-to-pale-green layout: "描图台" / "Tracing Table" / "把参考图放到纸面上。" on the left; 3D emerald pencil drawing an S stroke on an L-marked paper in a pale-green panel on the right | **描图台 / Tracing Table** | Put your reference on paper · offline MR three-corner tracing · PICO Space Program entry |
| `square-poster-1024.jpg` (1024×1024 JPG, contest poster) | Same pencil-on-paper key visual above the wordmark and tagline | **描图台** | Tracing Table · offline MR spatial tracing |
| `icon-1024.png` (1024×1024 PNG) | Opaque flat icon: paper with two L corners, stroke and emerald pencil; CLI icon; web icon field expects JPG/JPEG ≤4 MiB (convert with the `sips` command in `store/README.md` if needed) | No text | App icon; R1001 three-layer sources in `store/icon-layers/` and `app/src/main/res/drawable-nodpi/` (layer-0 byte-identical verified via `shasum`) |
| `detail-1.jpg` | Real off-screen render of the picker: ginkgo thumbnail, "银杏校准图", the TL/TR/BL instruction, 选择图片 / 标定纸面; footnote "Android API 35 · 正式应用界面离屏渲染" | **从一张参考图开始 / Start from one reference** | Bundled original ginkgo or your own image via SAF / USB / Share |
| `detail-2.jpg` | Real off-screen HUD frame at corner 1: "对准纸面左上角", "第 1 个角，共 3 个", "请看向纸面左上角", 倒计时取点 / 退出 | **依次对准三个纸角 / Aim at three paper corners** | 3-second countdown, TL → TR → BL; geometry validation keeps earlier corners |
| `detail-3.jpg` | Real off-screen adjustment panel: 透明度/大小/旋转 tabs, value 38%, slider with −/＋, 隐藏参考图 / 重新标定 / 退出 | **边描，边调参考图 / Adjust while tracing** | Transparency degree 0–100%, scale 25–200%, rotation ±180° 1° steps; hide to inspect strokes |
| `detail-4.jpg` | Real off-screen permission-denied picker state with sample file "公开银杏.png" and the settings-guide feedback line | **标定前，请求空间权限 / Ask Spatial Data before calibration** | Only the PICO Spatial Data permission; denial keeps the picker working |
| `detail-5.jpg` | Off-screen comparison of the official reticle drawing code on synthetic light and dark paper samples with ginkgo paths and L marks; footnote "正式游标绘制 · 合成亮纸与暗纸样例" | **让纸角留在准星中心 / Keep the corner in the reticle center** | 8 mm dual-tone open reticle, ≥3.6 mm clear center; synthetic paper samples, not a device capture |

- Asset truthfulness: `detail-1..4` carry the "Android API 35 · 正式应用界面离屏渲染" footnote and must never be relabelled as headset captures; `detail-5` must keep its synthetic-sample caption. A real-device capture in an identity-cleared paper environment is planned by the owner before/after submission (`store/README.md` "事实边界"); the manifest registers 5 of the allowed 1–7 detail slots, so a sixth/seventh real capture can be added with the headlines above.

---

# 三、来源与待核清单

## 已核实事实来源

1. `/Users/ln/Developer/Personal/tracing-table-xr/README.md` — 产品定位与包名/版本（`dev.spacepro.tracing`，0.1.2/versionCode 3）、技术栈（Kotlin + PICO Spatial SDK 6.3.4、Gradle 8.13/AGP 8.13.2/JDK 21、SDK 35、arm64-v8a、MIT）、四步使用流程、100×100 mm 银杏校准图、实现证据表（准星 8 mm/3.6 mm、ImageDecoder ≤2048、PlaneTracking/HMD、失效阈值、双窗口）、构建产物大小、27 测试/6 类明细、`vibelab_check` PASS 25/WARN 1/FAIL 0、五项真机待验、隐私与许可、GitHub 仓库与 Issues。
2. `/Users/ln/Developer/Personal/tracing-table-xr/vibelab.yaml` — `app.name`（17 字符）、`slogan`（30 字符）、`description` 块（YAML 解析 827 字符）、`tags: [vibelab_server_vibe_app_tag_utility]`、`category: application`、图标/海报/5 张详情图路径、`version.name 0.1.2`、`version.notes`（945 字符）、`review_notes`（851 code point）、`repo_url` 与 `repo_visibility: public`、`tech_stack: android_spatial`、AI 字段、`features: [controller_support]` 及不勾选 mixed_reality 的注释、三个 WindowContainer/Stage 清点、SDK BOM 6.3.4、16 KB 对齐配置。
3. `/Users/ln/Developer/Personal/tracing-table-xr/store/README.md` — 8 个位图与 `icon-layers/` 的来源材料、像素/格式/体积逐张记录（本次用 `sips` 复核全部一致）、5 张详情图与源文件映射、detail-5 合成对比非真机截图的事实边界、发行方待填字段与当前版本 0.1.2/3、release 签名在仓库外处理。
4. `/Users/ln/Developer/Personal/tracing-table-xr/PRIVACY.md`（中英双语）— 仅 SPATIAL_DATA + 自动生成接收器权限、无 INTERNET/CAMERA/麦克风/存储权限、`allowBackup=false`、SAF 与持久 URI 语义、ImageDecoder 本机解码、空间数据用途与拒绝路径、失效阈值、本机数据与删除、MIT 与 vendored Geometry、未成年人保护、`{{发行主体}}` 等占位。
5. `/Users/ln/Developer/Personal/tracing-table-xr/docs/SPEC.md` — 产品定义与非目标（不做笔迹保存/多人/云/自动纸张边界/图片编辑）、核心流程 0–6 带文件行号、PICO SDK 组件 grep 核验、窗口精确清点（W1 680×480、W2 440×640、Stage 三 AttachmentPanel 含 556 dp HUD 与 0.12 m 准星面板）、标定规则常量（边 0.02–3 m、skew 0.42、头姿 300 ms、基准 1 mm、准星几何 1.80/3.95/3.60/7.90 mm、抬升 1 mm、倒计时）、测试门禁与 §9 八项已知限制（含「无英文界面文案」）。
6. `/Users/ln/Developer/Personal/tracing-table-xr/docs/SOAK_CHECKLIST.md` 与 `docs/ROADSHOW.md` — 30 分钟头显浸泡协议与风险审计、路演演示清单（本文未逐项引用，作为真机验收依据）。
7. `/Users/ln/Developer/Personal/tracing-table-xr/app/src/main/AndroidManifest.xml` — 仅声明 SPATIAL_DATA；`vr.headtracking required=false`；`allowBackup=false`；`enableOnBackInvokedCallback`；MAIN/LAUNCHER 与 VIEW（content/image/*）、SEND（image/*）intent-filter；MainPlanarWindow id/style/680x480 dp 元数据；`pico.spatial.use_experimental_api=1`；R1001 三层图标 meta-data。
8. `/Users/ln/Developer/Personal/tracing-table-xr/app/src/main/kotlin/dev/spacepro/tracing/` — `TraceControls.kt`（全部按钮与 HUD 中文原文、色值 Ink/MutedInk/Jade/Frost、透明度/大小/旋转控件）、`TraceSession.kt`（范围钳制 0–1/0.25–2/±180、默认 opacity 0.62 → 显示 38%、厘米换算、W2 共享状态）、`TraceGeometry.kt`（校验顺序与五条中文错误原文、42% 偏斜容差）、`TraceReticle.kt`（准星几何）、`TraceCountdown.kt`（3 秒倒计时状态机）、`TraceConsoleWindow.kt`（W2 文案与 100 mm 建议）、`TracingApp.kt`（权限/进入失败反馈句、Stage 状态映射、窗口装配）、`ReferenceImage.kt`（SAF/持久授权/解码）、`TraceTracking.kt`（50 ms 循环与失效判定）、`TraceScene.kt`（AttachmentPanel 米制叠加）。
9. `/Users/ln/Developer/Personal/tracing-table-xr/app/src/main/res/values/strings.xml`（`app_name=Tracing Table`）与 `values-zh/strings.xml`（`app_name=描图台`）；`calibration/ginkgo.svg`（根元素 100 mm×100 mm、四角 L、`#23756a` 原创银杏路径）；`artwork/README.md` 与 `artwork/pencil.py`、`paper.svg`（图标原创与 Blender 渲染流程、MIT）；`store/icon-layers/layer-0.png` 与 `app/src/main/res/drawable-nodpi/icon_3d_layer_0.png` 的 SHA-1 一致（`6002676a…`，本次 `shasum` 核验）。
10. `/Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_rules.json` 与 `/Users/ln/Developer/Personal/vibelab-starter/docs/VIBELAB_RULES.md`（规则证据基线 2026-12-04）— 名称 50 / slogan 80 / description 1000 / notes 1000 / review_notes 1000 code point；Markdown 允许项；标签 1–10、自定义 ≤10 字符、CLI tags 恰好 1 个预设键且 11 键字典含 `..._utility`（实用工具）、复数 `..._utilities` 为勘误错误键；图标 1024² 网页限 JPG ≤4 MiB；详情图 1–7 张 2560×1440 ≤5 MiB；国区手机号实名；官方文档 URL。
11. 公开仓库 https://github.com/Boulea7/tracing-table-xr — 2026-12-04 经 `gh repo view` 核实 `visibility=PUBLIC`（创建于 2026-12-04T06:35:30Z）；本机仓 `origin` 指向该 URL，HEAD `6ea99bb28a51880a77f5bd21aff8faca2c2f8892` 与 `origin/main` 相同、`git status --porcelain` 为空。`gh run list/view` 核实该 SHA 的 CI 运行 `47282548710`：Python 脚本语法检查 job 通过，Android job 在「Set up Android SDK」因 setup-android 调用已废弃的 `tools` 包失败（28 秒处），即 GitHub 上尚未实际跑成单元测试与 APK 构建。
12. 用户整理材料（仅措辞参考）：`~/Downloads/PICO-XR-UI-2026-12-04/上架准备/描图台/商店字段.md`（展示名、一句话简介、关键词候选、中英介绍、0.1.1 准星更新草稿、审核备注草稿）、同目录 `审核复现与本人待填.md`（正常测试 5 步、发行者待处理清单、国区发布规范 URL）、`隐私政策草案.md`（0.1.1 草案，占位口径与仓库 `PRIVACY.md` 一致但版本旧）。

## 提交前待办 / 待核

1. 由发行方替换全部占位符：`{{发行主体}}`（运营主体与发行权）、`{{联系邮箱}}`（真实客服 / 隐私邮箱）、`{{隐私政策网址}}`（公开 HTTPS，建议直接托管仓库中英双语 `PRIVACY.md` 并与最终签名包一致）、`{{适龄分级}}` 与 `{{生效日期}}`；国区消费者商店的 Space Pro / Swan 设备项与版权等资质字段以发行方开发者组织后台为准（来源：用户 `审核复现与本人待填.md`、`store/README.md` 末节）。
2. **版本与签名链路（重要）**：用户整理文档记录的候选为 0.1.1 / versionCode 2、本地调试签名 APK（SHA-256 前缀 `8016ee61b5bd`）；当前仓库源码与 `vibelab.yaml` 已为 0.1.2 / versionCode 3，本地仅有 debug 签名与 unsigned release，release 签名由仓库外脚本处理。提交前须建立并保管长期发行签名、产出最终签名 APK 的完整 SHA-256、确认后台版本号与 `build.commit_sha`（当前冻结候选 `6ea99bb28a51880a77f5bd21aff8faca2c2f8892`；若采用本文新撰文案替换 yaml 字段，需先提交并以新 40 位 SHA 冻结）；不得把调试 runner / debug 包作为商店安装包。
3. **真机验收未完成（仓库自列里程碑，本文不代验）**：① SPATIAL_DATA 授权 / 拒绝 / 重开引导在真机系统的表现；② PlaneTracking 对真实纸张 / 桌面 / 墙面的检测质量、三点精度与漂移，用 100 mm 银杏图 + 卷尺实测边中点、叶柄与三维对齐（亮白纸 / 深色纸 / 浅色墙面 × 光照）；③ 8 mm 准星在真实光照与浅 / 深纸上的佩戴可辨识距离，手柄射线 / 凝视+捏合操作 HUD 滑块按钮；④ W2 的打开 / 摆放 / 缩放 / 与 Stage 同屏 / 双向同步 / 反复开关；⑤ 跟踪丢失、纸张移动、U 盘断开重连的实际恢复；⑥ 按 `docs/SOAK_CHECKLIST.md` 的 30 分钟 soak 与资源审计；⑦ 补拍获准、清空身份标识的实体纸真实取点图，再决定替换 / 增补 detail 槽位。真机证据完成前，商店文案不得宣称已通过真机精度验证。
4. **CI 红灯需处理或在审核备注中说明**：GitHub Actions 在 `6ea99bb` 的 Android job 失败于 SDK setup（工作流安装已废弃的 `tools` 包，`Warning: Failed to find package 'tools'` 后 sdkmanager 退出 1），并非测试或编译失败；本地离线 27 测试与构建通过仍是当前证据。提交前建议修 `.github/workflows/ci.yml` 的 SDK 包配置（改用 `platform-tools`、`platforms;android-35`、`build-tools;35.0.0` 等）并让 Actions 跑绿，或在提交说明中如实引用本地验证记录。
5. PICO 开发者后台网页表单各字段（短描述上限、关键词条数 / 长度、标签字典选项与自定义标签计数、图标是否只收 JPG、审核备注计数、详情图数量）与年龄分级问卷选项 / 最终评级，以提交时后台为准；本文字符限制来自本机 `vibelab_rules.json` / `VIBELAB_RULES.md`（证据基线 2026-12-04，转引官方文档）。
6. `vibelab.yaml` 头部注释（第 17–22 行）仍把「创建公开 GitHub 仓库、push main、锁定 commit_sha」列为待办；本次核实仓库已 PUBLIC 且本地与 origin/main 同 SHA、工作树干净，该注释已过时，下次改清单时可顺手更新（不影响提交）。
7. 标签与分类口径：CLI 恰好 1 个预设 `vibelab_server_vibe_app_tag_utility`；网页可加 `描图/线稿/绘画/手工/参考图` 等 ≤10 字符自定义标签，合计 ≤10 项；`category: application`（网页选「应用」而非游戏）；免费 / 无内购为所有者计划，以后台配置为准。
8. **语言与海外**：应用界面仅简体中文（应用名随系统语言）；本文英文文案可用于英文商店字段或未来海外轨道，但不得在任何渠道宣称应用内有英文界面；若另发海外，需补英文 UI、核实英语交互、分级与所选国家要求（用户待填文档亦列明）。
9. 测试与构建数字为 2026-12-04 本机仓库记录；若提交前重跑测试、改版本号或更新物料，同步更新 §一.6 / §二.6 与文末自检表。3 个 androidTest（`TracingDeviceTest`）按任务约束未运行 adb / 设备，不计入已验证结果。
10. 本文案包未使用任何第三方游戏或影视 IP 的名称、角色或美术；内置银杏线稿、图标、铅笔模型与全部商店位图为项目原创或所有者材料包成品（MIT / 所有者授权口径以发行方确认为准）；`Geometry.kt` 为 MIT vendored 代码快照，不影响商店素材原创性；PICO Spatial SDK 为平台依赖。

---

# 四、字段长度与规格自检表（2026-12-04 实测）

计数口径：用 Python `len()` 按 Unicode code point 统计文中各粘贴块去掉 `> ` 引用前缀后的文本（含 Markdown 符号、列表符与换行），与 `/Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_rules.json` 的 `max_unicode_code_points` 口径一致；占位符 `{{...}}` 原样计入。物料尺寸用 `sips` 实测。

| # | 字段 / 物料 | 本文位置 | 平台限制（规则基线 2026-12-04） | 实测 | 自检结论 |
| --- | --- | --- | --- | --- | --- |
| 1 | 清单主名称 `描图台 Tracing Table` | 一.1 / 二.1 | 名称 ≤50 字符 | 17 | PASS |
| 2 | 国区展示名 `描图台` | 一.1 | 后台本地化名称 ≤50 | 3 | PASS |
| 3 | 英文展示名 `Tracing Table` | 二.1 | ≤50 | 13 | PASS |
| 4 | 中文备选长名 `描图台：MR 纸面描图投影工具` | 一.1 | ≤50 | 15 | PASS |
| 5 | 英文备选名 `Tracing Table: MR Paper Tracing Desk` | 二.1 | ≤50 | 36 | PASS |
| 6 | 中文 slogan（`vibelab.yaml` 原文） | 一.2 | 一句话简介 ≤80 | 30 | PASS |
| 7 | 中文短 slogan 备选（所有者草稿） | 一.2 | ≤80 | 20 | PASS |
| 8 | 英文 tagline 主用 | 二.2 | ≤80 | 76 | PASS（余量 4） |
| 9 | 英文 tagline 备选（草稿原句） | 二.2 | ≤80 | 54 | PASS |
| 10 | 中文短描述 | 一.3 | 网页短描述上限规则 JSON 未单列，以提交后台为准 | 168 | 待核 |
| 11 | 英文短描述 | 二.3 | 同上 | 545 | 待核 |
| 12 | 中文长描述（§一.4.1 新撰粘贴版） | 一.4.1 | 简介 ≤1000 code point（网页/CLI 同口径） | 956 | PASS；替换占位符后须复核 |
| 13 | 中文长描述（§一.4.2 yaml 现版原文） | 一.4.2 | ≤1000 | 826（引用文本）/ 827（YAML 解析含块尾换行） | PASS |
| 14 | 英文长描述（§二.4.1） | 二.4.1 | ≤1000 | 983 | PASS（余量 17） |
| 15 | 中文版本说明一句话版 | 一.6 | 短更新字段上限以后台为准；`version.notes` ≤1000 | 185 | 待核 |
| 16 | 英文版本说明一句话版 | 二.6 | 同上 | 449 | 待核 |
| 17 | 中文完整版本说明（yaml `version.notes` 原文） | 一.6 | ≤1000 | 944（引用文本）/ 945（YAML 解析） | PASS |
| 18 | 英文完整版本说明（§二.6） | 二.6 | ≤1000 | 993 | PASS（余量 7；无占位符，勿再加内容） |
| 19 | 中文审核备注（§一.7.1 新撰版） | 一.7.1 | review_notes ≤1000 code point | 886 | PASS；替换占位符后须复核 |
| 20 | 仓库 yaml 现有 `review_notes` | 一.7 说明 | ≤1000 | 851 | PASS（可直接提交） |
| 21 | 英文审核备注（§二.7.1） | 二.7.1 | ≤1000 | 995 | PASS（余量 5；替换占位符后须复核） |
| 22 | CLI 官方预设标签 | 一.5 | `tags` 去重后恰好 1 个官方键 | 1 个 `vibelab_server_vibe_app_tag_utility`（实用工具） | PASS |
| 23 | 网页自定义标签建议 | 一.5 | 每个 ≤10 字符；标签合计 1–10 项 | 6 个（描图/线稿/绘画/手工/参考图/描图台），最长 3 字符；加 1 个预设共 7 项 | PASS |
| 24 | 中文关键词 | 一.5 | 条数 / 单条长度以后台为准 | 17 个 | 待核 |
| 25 | 英文关键词 | 二.5 | 同上 | 16 个 | 待核 |
| 26 | `icon-1024.png` | 一.10 | 1024×1024；CLI 接受 PNG；网页图标格式 JPG/JPEG、≤4 MiB | 1024×1024 PNG，约 0.55 MiB | PASS（网页若仅收 JPG，按 `store/README.md` 的 `sips` 命令转换） |
| 27 | `poster-2560x1440.jpg` | 一.10 | 2560×1440、16:9、JPG、≤5 MiB（必填） | 2560×1440 JPG，约 163 KiB | PASS |
| 28 | `square-poster-1024.jpg` | 一.10 | 1024×1024（赛事方海报） | 1024×1024 JPG，约 67 KiB | PASS |
| 29 | `detail-1.jpg`～`detail-5.jpg` | 一.10 | 详情图 1–7 张、2560×1440、16:9、每张 ≤5 MiB | 5 张均 2560×1440 JPG，单张约 197–224 KiB | PASS（数量 5 在 1–7 内） |
| 30 | `version.name` | 一.6 / yaml | ≤50 | `0.1.2`（5） | PASS |

补充自检与风险提示：

- 所有「PASS」字段均在 2026-12-04 本机按上述口径实测；规则限制来源为 `/Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_rules.json` 与 `docs/VIBELAB_RULES.md`（证据基线 2026-12-04，转引 PICO 官方文档），网页表单当期计数口径以提交时后台为准。
- 含占位符的字段（#12、#14、#19、#21）在替换为真实 `{{发行主体}}` / `{{联系邮箱}}` / `{{隐私政策网址}}` 后长度可能增加；其中 #21 余量仅 5、#14 余量 17、#12 余量 44，粘贴前请用后台计数器复核，超限则优先删减 §7.2 详版中已覆盖的复现细节。#18 英文版本说明无占位符且余量 7，提交后不要再增改。
- 标「待核」的 #10、#11、#15、#16、#24、#25 对应网页后台未在规则 JSON 记录硬上限的字段（短描述、短更新、关键词条数 / 长度），需在 PICO 开发者后台表单确认；年龄分级最终评级、国区资质字段与发行签名 / SHA-256 见 §三待办 1–2。
- 真实性自检：本文未写入任何未经本机文件或公开网页核实的数字 / 功能；真机效果、W2 同屏、精度与 soak 均按仓库记录标「待核」；`detail-5` 与 detail-1..4 的渲染性质已在 §一.7.3、§一.10、§二.10 如实标注；全文未使用第三方游戏 / 影视 IP 名称、角色或美术，未包含个人姓名、手机号、住址、邮箱、IP、设备序列号或令牌（联系渠道仅保留占位符与公开 GitHub Issues URL）。
