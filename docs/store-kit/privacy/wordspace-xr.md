# WordSpace 空间单词卡 — 隐私政策与数据安全说明（中英双语草稿）

- 文档性质：本文件是 WordSpace（空间单词卡）面向 PICO Vibe Lab / PICO Space Program 与 PICO 商店提交使用的《隐私政策》与《数据安全说明》中英双语草稿；中文部分在前、English part 在后，两部分各自完整、内容对应。替换占位符并托管为公开 URL 后方可作为正式政策；本草稿不构成法律意见。
- 事实基线日期：2026-12-04。
- 审计对象（本机只读）：`/Users/ln/Developer/Personal/wordspace-xr`（公开仓库 <https://github.com/Boulea7/wordspace-xr>，origin 已配置；2026-12-04 核验仓库页、`PRIVACY.md` raw 与 Issues 页均返回 HTTP 200）。
- 适用产品：空间单词卡 WordSpace / WordSpace；包名 `io.github.boulea7.wordspace`；versionName `1.0`、versionCode 1；仅 `arm64-v8a`；compileSdk / minSdk / targetSdk 均为 35；目标设备 PICO Space Pro（PICO OS 6 / Android 16 / PICO Spatial SDK BOM 6.3.4）（来源：`wordspace-xr/app/build.gradle.kts` defaultConfig；`wordspace-xr/gradle/libs.versions.toml`；`wordspace-xr/vibelab.yaml` `version`、`spatial` 节；`wordspace-xr/README.md` 开头）。
- 取证方式：通读 `README.md`、`PRIVACY.md`、`app/src/main/AndroidManifest.xml`、`app/src/main/assets/legal/`（含 `privacy.md` 与 `README.md` 台账）、`vibelab.yaml`，并核对 `app/build.gradle.kts`、`gradle/libs.versions.toml`、`app/src/main/kotlin` 全部 43 个 Kotlin 文件中的存储/导入/导出/TTS/权限/外链实现、`app/src/main/assets/decks/index.json`、`third_party/README.md` 与 debug/release 合并清单。关键结论后标注来源；无法从本机文件或公开页面核实的事项标「待核」。
- 占位符（须由发行方填写，本机文件未提供）：
  - `{{发行主体}}`：商店开发者 / 隐私政策运营主体全称，须与 PICO 开发者组织认证主体逐字一致（同目录姊妹稿与 `pico-space-pro-kit-claude/docs/compliance/wordspace.md` F1/A3 节记载的平台要求）。
  - `{{联系邮箱}}`：长期可收信的隐私与数据事务联系邮箱；源仓库 `vibelab.yaml:82` 明确 `contact_email` 不填写、联系方式走公开 GitHub Issues。
  - `{{隐私政策网址}}`：本政策正式托管的公开 URL；PICO 控制台中国大陆渠道填简体中文 URL、非中国大陆渠道填英文 URL（`docs/compliance/wordspace.md` A6/F1 节）。
- 与源仓库 `PRIVACY.md` 的关系：源仓库已有权威中文隐私政策（`wordspace-xr/PRIVACY.md`，载明生效日期 2026-12-04，附英文摘要），并原样复制为应用内法律面板资产 `app/src/main/assets/legal/privacy.md`（复制日期 2026-12-04，SHA-256 台账见 `app/src/main/assets/legal/README.md`）。本稿按商店合规口径扩写为完整中英政策加数据安全说明，事实与该文件及当前已实现代码一致，并补入 v1.0 新增的 SAF 数据导出、第三方组件许可清单、保存期限、用户权利与待核事项。

---

# 第一部分　简体中文隐私政策与数据安全说明（中国大陆渠道）

**应用名称**：空间单词卡 WordSpace　**包名**：`io.github.boulea7.wordspace`　**版本**：1.0
**运营主体 / 数据处理者**：{{发行主体}}
**联系邮箱**：{{联系邮箱}}
**政策托管地址**：{{隐私政策网址}}
**草稿编制日期**：2026-12-04（源仓库 `PRIVACY.md` 载明的生效日期同为 2026-12-04；正式生效日期以 {{发行主体}} 托管页面载明为准，待核）

## 1. 引言与适用范围

1.1 本政策说明空间单词卡 WordSpace（以下简称「本应用」）在 PICO 头显（目标机型 PICO Space Pro，兼容 PICO OS 6 / Android 16 环境）上处理信息的方式。本应用是开源（应用代码 Apache License 2.0）的空间英语背词工具，功能包括：2100 张由 ECDICT（MIT）派生的离线内置词卡、SM-2 间隔重复复习、双面空间卡、系统 TextToSpeech 发音、CSV/TSV/Anki 词表导入预览、统计页与独立实时统计看板双窗口、CSV/JSON 学习数据导出，以及简中/English 双语与无障碍设置（来源：`wordspace-xr/README.md`「功能一览」；`wordspace-xr/vibelab.yaml` `app.description`、`version.notes`）。

1.2 本应用的设计原则是**完全离线、无账号、无网络权限、无数据收集**：不设开发者服务器，没有账号注册与登录，没有社交、聊天、UGC 公开发布、广告、统计分析、崩溃上报、推送或云同步功能。源 `AndroidManifest.xml` 不声明任何 `<uses-permission>`，debug 与 release 合并清单均无 `INTERNET` 权限，主源码中不存在网络请求代码（来源：`wordspace-xr/PRIVACY.md` 第 1 节；`wordspace-xr/app/src/main/AndroidManifest.xml` 全文；2026-12-04 对 `app/src/main/kotlin` 检索 `HttpURLConnection|OkHttpClient|java.net.Socket|WebSocket|WebView|INTERNET` 仅命中 `ui/LegalScreen.kt:58` 一条说明性注释）。

1.3 本政策适用于本应用 1.0 及以后版本的 Android 安装包（含 PICO Vibe Lab 云端统一签名产物）。PICO 平台自身的系统服务（空间窗口运行时、系统输入、系统 TTS 引擎、PICO 账号与商店）由 PICO 平台及其系统组件提供方的隐私政策管辖，不属于本政策范围；PICO 平台隐私政策的具体 URL 待核（以 PICO 官网当日公布为准）。

## 2. 我们处理的信息

2.1 本应用**不收集、不上传**任何个人信息。本应用不请求也不获取姓名、手机号、电子邮箱、住址、位置、通讯录、电话状态、相机画面、麦克风音频、设备标识符（如 IMEI、MAC 地址、序列号、ANDROID_ID、OAID 广告标识符）、IP 地址、浏览记录、行为分析数据或崩溃日志。运行时依赖仅为 AndroidX（core-ktx 1.13.0、appcompat 1.6.1、annotation 1.7.0 及传递依赖）与 PICO Spatial SDK BOM 6.3.4 组件；JUnit、org.json、Roborazzi、Robolectric、androidx.test.core 均为 `testImplementation`，只用于开发期单元测试与截图测试，不进入发布 APK；依赖中不存在任何统计、广告、崩溃监控或推送 SDK（来源：`wordspace-xr/app/build.gradle.kts` `dependencies` 块；`wordspace-xr/gradle/libs.versions.toml`；`wordspace-xr/PRIVACY.md` 第 1、5 节）。

2.2 为实现学习功能，本应用仅在**设备本地**生成并保存以下使用数据。这些数据是您的学习记录与设置，全部位于应用私有目录，不离开设备：

| 数据类别 | 具体内容 | 存储位置 | 用途 | 来源 |
| --- | --- | --- | --- | --- |
| 学习进度与调度 | 所选词库、每张卡的 SRS 状态、SM-2 难度系数 EF、间隔天数、到期时间、评级记录（最近 10 条等复习日志）、卡片学习状态 | `filesDir/wordspace/wordspace.json`（UTF-8 JSON，单文件，含 `schemaVersion` 迁移框架） | 间隔复习调度、卡片详情、到期预测 | `core/Model.kt`；`core/Scheduler.kt`；`data/AppContainer.kt:288`（`FILE_NAME = "wordspace.json"`）；`core/Store.kt:67-70` |
| 错词本与会话 | 累计两次「重来」自动收录的错词、连续三次通过移出状态、当前/历史学习会话（评级数、新学/复习、通过率、时长） | 同上 `wordspace.json` | 错词练习、会话总结 | `core/Mistakes.kt`；`core/StudyEngine.kt`；`README.md`「错词本」「学习会话」节 |
| 统计与每日计数 | 连续天数、累计学习卡片/评级数、近 30 天保持率样本、评级分布、近 7 天柱、近 18 周×7 天日历热力图、未来 7 天到期预测、每日计数（按 04:00 学习日切分） | 同上 `wordspace.json` | 统计页与 `wordspace_stats_board` 第二窗口实时看板 | `core/Stats.kt`；`ui/components/StudyCalendarHeatmap.kt`；`README.md`「统计」节 |
| 应用设置 | 界面语言（简体中文/English）、每日新词量（10/20/30/50）、TTS 语速（0.8/1.0/1.2×）与自动朗读开关、三档字号（1.0/1.15/1.3）、减少透明度、减少动效等 | 同上 `wordspace.json` | 恢复个性化配置与无障碍偏好 | `i18n/WordSpaceStrings.kt`；`ui/SettingsScreen.kt`；`README.md`「双语与无障碍」节 |
| 导入的词库内容 | 您通过 SAF 导入并确认新建的 `imp-*` 词库及其卡片字段（单词、音标、词性、释义、可选例句） | 同上 `wordspace.json`（导入解析后原子落盘） | 提供您自己的词表学习 | `core/DeckParser.kt`；`core/ImportPlanner.kt`；`import/ImportService.kt`；`README.md`「导入向导」 |
| 写入辅助文件 | 原子写临时文件 `wordspace.json.tmp`、上一版备份 `wordspace.json.bak`、损坏隔离与备份恢复数据 | 与主文件同一目录 `filesDir/wordspace/` | 原子提交、防丢失、损坏恢复 | `core/Store.kt:67-70`；`data/SerializedSaveQueue.kt`；`data/AppContainer.kt:156-168` |

2.3 上述数据不含姓名、账号或设备标识，本身不直接识别自然人；但学习记录反映您的学习习惯，本应用仍按最小化原则仅将其保存在您的设备上，且应用没有任何网络通道可以传出这些数据。

2.4 随安装包分发的内置词库不是您的个人信息：三个词库（CET-4 核心 1000、CET-6 核心 800、日常高频 300，共 2100 张卡）由开源词典数据库 ECDICT（作者 skywind3000 / Linwei，MIT License，`Copyright (c) 2025 Linwei`）的 `ecdict.csv` 经 `tools/build_decks.py` 按考试标签与词频筛选、清洗生成，以静态 TSV 形式打包在 `app/src/main/assets/decks/`，`index.json` 中每个词库的 `source` 均标注 `ECDICT (MIT)`。ECDICT 源数据不含例句，内置卡的例句列全部留空，本应用未编造例句（来源：`wordspace-xr/app/src/main/assets/decks/index.json`；`wordspace-xr/third_party/README.md`；`wordspace-xr/third_party/ECDICT/LICENSE`；<https://github.com/skywind3000/ECDICT>，2026-12-04 核验可达）。

## 3. 权限与硬件特性逐项说明

3.1 本应用源清单 `wordspace-xr/app/src/main/AndroidManifest.xml`（共 67 行）**不声明任何 `<uses-permission>`**；文件中唯一的权限相关内容是第 9–10 行一段注释，说明未来若在 Full Space Stage 内启用 SensePack / TrackingPack，才需声明并运行时请求 `com.picovr.permission.SPATIAL_DATA`、`HAND_TRACKING`、`EYE_TRACKING` 或 `ETFR`（来源：`wordspace-xr/app/src/main/AndroidManifest.xml:9-10`）。

3.2 对构建产物合并清单的核验表明：debug 与 release 合并清单中唯一的 `uses-permission` 是 `io.github.boulea7.wordspace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`（2026-12-04 对 `app/build/intermediates/merged_manifests/debug/processDebugManifest/AndroidManifest.xml` 与 `app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml` 提取 `uses-permission` 均仅命中该项；同日对当前 release APK（`app/build/outputs/apk/release/app-release-unsigned.apk`）运行 `aapt2 dump permissions`（Android SDK build-tools 37.0.0），输出包名 `io.github.boulea7.wordspace` 且权限仅该一项，无 `INTERNET`）。该权限是 AndroidX 组件在 Manifest 合并时自动生成的**签名级**应用内部权限，用于保护运行时注册、带 `RECEIVER_NOT_EXPORTED` 标志的广播接收器；它由系统在安装时按签名自动授予，**不弹出运行时授权框、用户不可见，也不授予网络或任何用户数据访问能力**（来源：`wordspace-xr/PRIVACY.md` 第 1 节；`wordspace-xr/app/src/main/assets/legal/README.md` 说明）。

3.3 清单仅声明一项硬件特性：`android.hardware.vr.headtracking`，`android:required="false"`、`android:version="1"`（`AndroidManifest.xml:4-7`）。这是硬件特性声明而非权限申请：它向商店/系统表明应用使用 VR 头部追踪能力，且不作为安装过滤条件；在不支持该特性的设备上仍可安装。本应用的操作路径为 PICO Spatial Compose 分发的系统高层事件（视线悬停、捏合/手柄点击、物理键盘）与 `com.pico.spatial.ui.platform.LocalHandControllerHaptic` 手柄触觉，主源码中没有任何 `import com.pico.spatial.sense.*` 或 `import com.pico.spatial.tracking.*`，也没有 `requestPermissions` 调用（来源：`wordspace-xr/app/src/main/kotlin/io/github/boulea7/wordspace/spatial/SpatialHapticFeedback.kt:8,77-78`；2026-12-04 对 `app/src/main/kotlin` 的 import 与权限请求检索无命中）。

3.4 针对 PICO/Android 常见敏感能力，本应用的逐项状态如下：

| 权限 / 能力 | 清单状态 | 本应用实际用途 | 数据后果与拒绝后的影响 |
| --- | --- | --- | --- |
| 网络 `android.permission.INTERNET`、`ACCESS_NETWORK_STATE` 等 | 未声明 | 无任何网络功能；法律面板的「在 GitHub 查看源代码」通过系统浏览器打开仓库 URL，联网发生在浏览器侧（`ui/LegalScreen.kt:162` `REPO_URL`；`app/src/main/assets/legal/README.md` 末条） | 应用进程在系统层面无法联网，无数据传输；浏览器行为受浏览器与网络环境约束 |
| 存储 `READ/WRITE_EXTERNAL_STORAGE` 等 | 未声明 | 学习数据写应用私有目录无需权限；导入/导出均走系统 SAF 选择器 | 不扫描、不列举用户文件；用户不在选择器中选定文件时导入/导出不可用，内置词卡学习不受影响 |
| 相机 `android.permission.CAMERA` | 未声明 | 无相机、彩透原始帧或拍照功能 | 不采集图像 |
| 麦克风 `android.permission.RECORD_AUDIO` | 未声明 | 仅音频**播放**：系统 TextToSpeech 朗读与内置提示音 `assets/audio/spatial_commit_cue.wav`（23,084 字节） | 不录音、不采集语音；发音与提示音不需要麦克风 |
| 眼动追踪 `com.picovr.permission.EYE_TRACKING` | 未声明、未请求 | 不读取眼动原始数据；视线悬停是系统交付的高层焦点事件 | 未来若改用底层眼动数据将先更新政策并弹窗；当前可用手柄射线替代 |
| 手部追踪 `com.picovr.permission.HAND_TRACKING` | 未声明、未请求 | 不读取手部关节数据；捏合为系统高层点击事件 | 全程可用手柄操作替代 |
| 空间数据 `com.picovr.permission.SPATIAL_DATA` | 未声明、未请求 | 无空间网格扫描、场景理解或锚点 API | 使用固定空间面板布局与系统安全模式 |
| 面部/体感追踪 | 未使用 | 无面部追踪、PICO Motion Tracker 体感接入 | 不采集相关数据 |
| 位置 `ACCESS_FINE/COARSE_LOCATION` | 未声明 | 无位置功能 | 不采集位置 |
| 电话 `READ_PHONE_STATE` / 通讯录 `READ_CONTACTS` | 未声明 | 无电话、通讯录功能 | 不采集 |
| PICO 账号 / Avatar 授权 | 不涉及 | 无账号、无登录、无 Avatar | 无账号数据 |

3.5 SAF 文件访问的授权边界：导入使用 `ActivityResultContracts.OpenDocument`（`ACTION_OPEN_DOCUMENT`，MIME 含 `text/csv`、`text/tab-separated-values`、`text/plain` 与 `*/*` 兜底），导出使用两个 `ActivityResultContracts.CreateDocument`（`ACTION_CREATE_DOCUMENT`，分别为 `text/csv` 与 `application/json`）。代码中**没有调用** `takePersistableUriPermission`（2026-12-04 全量检索无命中），因此应用不保留对所选文件的持久访问授权：导入仅在当次读取您当场选定的那一个文件；导出仅在当次向您通过「创建文档」选定的那一个 Uri 写入。SAF 授权由系统文件选择器与 Uri 机制提供，Manifest 仍无任何权限（来源：`wordspace-xr/app/src/main/kotlin/io/github/boulea7/wordspace/platform/LaunchActivity.kt:23,36,54,62`；`ui/ImportScreen.kt:43`；`export/ExportService.kt` 类注释）。

3.6 如未来版本新增需要上述任一权限的功能，我们将在该功能首次使用前更新本政策，并在您首次使用对应功能时才弹出授权请求；您可以拒绝，拒绝后仅该功能不可用，词卡学习、复习、统计等核心功能不受影响。您也可以随时在系统「设置 → 应用 → 空间单词卡 → 权限」中查看权限状态（当前版本该页面无运行时权限项）。

## 4. 数据保存位置与期限

4.1 **保存位置**：全部学习数据保存在设备本地的应用私有存储目录 `context.filesDir/wordspace/` 下，主文件为 `wordspace.json`，同目录另有写入临时文件 `wordspace.json.tmp` 与备份 `wordspace.json.bak`。该目录由 Android 沙箱隔离，仅本应用可访问；本应用不使用外部存储、不写入公共目录、不连接任何云端存储（来源：`wordspace-xr/app/src/main/kotlin/io/github/boulea7/wordspace/data/AppContainer.kt:48`；`core/Store.kt:67-70`；`wordspace-xr/PRIVACY.md` 第 2 节）。

4.2 **保存期限与删除**：学习数据在您使用本应用期间持续保存在本地，没有服务端留存期限问题（因为不存在服务端）。您可以通过以下方式删除：

- 应用内「设置 → 数据与隐私 → 清空全部数据」（中文文案键 `sectionData = "数据与隐私"`、`eraseAll = "清空全部数据"`，确认标题「清空全部数据？」）：执行时删除 `wordspace.json`、`wordspace.json.bak` 与 `wordspace.json.tmp`，取消挂起写队列，然后以空状态重建并重新播种内置词库，应用回到首启引导状态（来源：`wordspace-xr/app/src/main/kotlin/io/github/boulea7/wordspace/i18n/WordSpaceStrings.kt:595,604-605`；`state/StudyController.kt:1441-1450`；`data/AppContainer.kt:143-168`；`wordspace-xr/PRIVACY.md` 第 2 节）。
- 在词库详情中重置单个卡片或整个词库的进度，或删除导入的词库；卡片详情可重置单卡（来源：`wordspace-xr/README.md`「词库与卡片」节；`state/StudyController.kt:1407,1414`）。
- 直接卸载本应用：应用私有目录随卸载一并删除。
- Manifest 设置 `android:allowBackup="false"`（`AndroidManifest.xml:14`），系统云备份/换机备份不会包含 `wordspace.json`，因此不存在经系统备份通道留存的副本。

4.3 **导出文件的位置与期限**：当您使用「设置 → 数据与隐私 → 导出学习数据（CSV）」或「导出进度 JSON」时，系统弹出「创建文档」选择器，**保存位置由您亲自选定**（例如设备的下载目录或您授权的云盘同步目录），应用只向该选定 Uri 写入一次。CSV 为任务契约 9 列 `word,phonetic,pos,meaning,deck,interval,ease,due,reviews`（RFC 4180 转义、CRLF、UTF-8），建议文件名为 `wordspace-words-YYYYMMDD.csv`；JSON 含完整卡片 SRS 字段、复习日志、会话、设置与每日计数，建议文件名为 `wordspace-progress-YYYYMMDD.json`。导出文件包含您的学习数据，其后续保存位置、同步、分享与删除完全由您和您选择的存储服务决定；本应用不保留导出副本、不上传导出内容（来源：`wordspace-xr/app/src/main/kotlin/io/github/boulea7/wordspace/core/DataExport.kt:29-35,66,151-152,204`；`export/ExportService.kt:33-52`；`wordspace-xr/README.md`「数据导出（SAF，零新增权限）」节）。

4.4 **导入文件原件**：导入向导只读取您选定的原始词表文件用于本机解析与预览；确认导入后，词表内容写入应用私有 `wordspace.json`。应用不修改、不移动、不删除您的原始文件，也不保留对它的访问授权。若您通过系统文件选择器选择的位置属于某云盘同步目录，该原始文件的云端状态由对应云服务及其隐私政策管辖。

4.5 除上述您主动导出到自选位置的文件外，本应用不向任何服务器、第三方或系统备份写入您的数据；数据保存地点即您持有该设备的地点（设备本地），不涉及跨境传输。

## 5. 数据安全说明

5.1 **存储安全**：学习数据位于 Android 应用私有目录，受系统沙箱保护，其他应用无法访问；`android:allowBackup="false"` 阻止系统备份带出数据。写入采用「临时文件 `wordspace.json.tmp` + flush + fsync + 原子 rename」提交，并在每次成功保存前保留上一版 `wordspace.json.bak`；启动加载时若主文件损坏，会进入损坏隔离与备份恢复逻辑；存储层带 `schemaVersion` 迁移框架，未来版本升级不会无提示覆盖数据；所有落盘经单一写者队列串行执行，Application `onStop` 时强制落盘，避免会话数据丢失（来源：`wordspace-xr/app/src/main/kotlin/io/github/boulea7/wordspace/core/Store.kt` 文件布局与写入注释；`data/SerializedSaveQueue.kt`；`platform/WordSpaceApplication.kt`；`wordspace-xr/README.md`「数据与稳定性」节）。

5.2 **传输安全**：本应用没有任何网络传输，因此不存在传输环节的窃听或篡改面；APK 不持有 `INTERNET` 权限，进程在平台层面无法发起 socket 连接。您主动导出的文件经 SAF 由系统写入您选定的位置，写入过程不经过本应用的任何服务器。

5.3 **供应链与可审计性**：应用代码以 Apache License 2.0 公开（<https://github.com/Boulea7/wordspace-xr>），任何人可审计上述声明对应的源码；依赖清单最小化且全部为知名组件（见第 6 节），不含热修复、可执行代码动态加载或未知来源 SDK。仓库 CI（`.github/workflows/ci.yml`）在 GitHub Actions 运行 137 个 JVM 单元测试（含 12 个 Roborazzi 截图测试，2026-12-04 按 `app/build/test-results` 17 个 XML 汇总 failures/errors/skipped 均为 0）、`assembleRelease`、vendored PICO spatial-lint strict 门禁（2026-12-04 实跑 66 个文件 0 errors / 0 warnings）与词库行数一致性检查（来源：`wordspace-xr/README.md`「构建与测试」节；`wordspace-xr/.github/workflows/ci.yml`）。

5.4 **安全边界**：本应用的安全承诺限于应用自身代码与本地存储；以下环节不在本应用控制范围内：您设备的系统安全（锁屏、系统更新、恶意软件）、您选择的导出目标存储及其同步服务、Android/PICO 系统 TTS 引擎（若配置为在线语音，其网络行为受该引擎提供方隐私政策约束）、通过法律面板打开的系统浏览器与 GitHub 网站、PICO 系统服务自身的数据处理。建议您保持设备系统更新并妥善保管导出的学习数据文件。

## 6. 第三方组件、开源许可与数据共享

6.1 我们**不向任何第三方出售、出租、共享或转让您的个人信息**，也不存在为商业目的向第三方提供数据的情形——因为不存在任何数据离开设备的应用内通道。随包运行的第三方组件均在您的设备本地执行，清单如下：

| 组件 / 数据 | 提供方 | 许可与来源 | 在本应用中的用途 | 数据相关说明 |
| --- | --- | --- | --- | --- |
| PICO Spatial SDK 6.3.4（`com.pico.spatial:bom:6.3.4` 及 core、foundation、ui:platform、ui:foundation、ui:design、ui:sense、ui:tracking） | PICO（PICO Immersive Pte. Ltd.） | 专有 SDK，适用 PICO SDK License Terms（<https://developer.picoxr.com/document/distribute/sdk-license-terms/>，2026-12-04 核验可达）；版本台账见 `gradle/libs.versions.toml` | PICO 空间窗口、Spatial Compose 界面、高层交互与手柄触觉（`LocalHandControllerHaptic`） | 经本地 Binder/IPC 与 PICO 系统运行时通信；本应用不通过该 SDK 收集或上传个人信息；本应用代码未 import sense/tracking 包；PICO 系统服务自身的数据处理适用 PICO 隐私政策（URL 待核） |
| AndroidX（`androidx.core:core-ktx:1.13.0`、`androidx.appcompat:appcompat:1.6.1`、`androidx.annotation:annotation:1.7.0` 及 lifecycle/activity/fragment 等传递依赖；含 `androidx.graphics.path` 原生库 `libandroidx.graphics.path.so`） | Android Open Source Project / AndroidX | Apache License 2.0（<https://www.apache.org/licenses/LICENSE-2.0>） | 基础兼容、Kotlin 扩展与 UI 支持 | 本地运行，无数据收集；是 APK 中唯一打包的原生库（合规审计实测，见 `pico-space-pro-kit-claude/docs/compliance/wordspace.md` B1） |
| Kotlin 2.1.20 与 Compose 编译器插件 | JetBrains / Kotlin 社区 | Apache License 2.0 | 应用语言与 UI 编译（运行时随 AndroidX/Compose 运行库） | 本地运行 |
| ECDICT 词库数据（`cet4-core.tsv` 1000 行、`cet6-core.tsv` 800 行、`daily-300.tsv` 300 行及 `index.json`） | skywind3000（Linwei）及 ECDICT 贡献者 | MIT License，`Copyright (c) 2025 Linwei`；全文 `wordspace-xr/third_party/ECDICT/LICENSE`，应用内副本 `app/src/main/assets/legal/ecdict-mit.txt`；来源 <https://github.com/skywind3000/ECDICT> | 内置 2100 张词卡的单词、音标、词性、中文释义 | 公开词典数据，非个人信息；按 MIT 要求保留版权与许可声明；选取/清洗规则与上游 SHA-256 台账见 `third_party/README.md` 与 `app/src/main/assets/legal/README.md` |
| Noto Sans SC（Noto Sans SC 可变字体） | Google / Noto 字体项目 | SIL Open Font License 1.1（<https://scripts.sil.org/cms/scripts/page.php?site_id=nrsi&id=OFL>）；许可证全文 `wordspace-xr/tools/fonts/NotoSansSC-OFL.txt`，应用内副本 `app/src/main/assets/legal/noto-ofl.txt` | 商店海报/详情图与截图渲染管线的中文渲染（`tools/make_store_assets.py`）；OFL 文本随应用法律面板展示 | 字体用于开发期物料生成，不作为用户数据通道；不涉及个人信息 |
| Apache License 2.0 文本 | Apache Software Foundation | Apache License 2.0（`wordspace-xr/LICENSE`；应用内副本 `app/src/main/assets/legal/apache-2.0.txt`） | 本应用代码的开源许可 | 应用代码以该许可发布 |
| Android 系统 TextToSpeech 引擎 | 设备上安装的系统 TTS 引擎提供方（PICO/Android 系统或用户安装的引擎） | 随系统 | 单词与例句发音合成播放（`speech/SpeechPlayer.kt`，applicationContext 级单例，语速 0.8/1.0/1.2×） | WordSpace 不内置语音数据、不发起网络请求；若系统引擎使用在线语音，网络行为由该引擎及其提供方隐私政策约束（来源：`wordspace-xr/PRIVACY.md` 第 4 节） |
| Android 系统文件选择器（SAF） | Android 系统 | 系统组件 | 导入 `ACTION_OPEN_DOCUMENT` 与导出 `ACTION_CREATE_DOCUMENT` | 由系统提供选择界面与 Uri 授权；本应用只访问用户选定的单个文件 |
| 系统浏览器 | 设备浏览器 | 浏览器自身许可与政策 | 法律面板「在 GitHub 查看源代码」打开 <https://github.com/Boulea7/wordspace-xr> | 跳转后的联网与数据处理发生在浏览器与 GitHub 侧 |

6.2 开发与构建期依赖（不进入发布 APK 的运行时）：JUnit 4.13.2、`org.json:json:20240303`（测试用真实 org.json）、Roborazzi 1.49.0、Robolectric 4.18.1、`androidx.test:core:1.6.1`，均为 `testImplementation`（来源：`wordspace-xr/gradle/libs.versions.toml`；`app/build.gradle.kts`）。开发机在构建时曾访问公开 Maven 仓库、Gradle 发行地址与 ECDICT 数据仓库以下载依赖和生成词库；这些活动与最终用户及其设备无关，生成的词库以静态文件随包分发。

6.3 应用内「设置 → 关于 → 开源许可 · 隐私 · 署名」（英文入口「Licenses, privacy & credits」）只读展示上述四份法律文本资产（Apache-2.0、ECDICT MIT、Noto OFL 1.1、中文隐私政策），由 `LegalScreen` 经 `AssetManager` 读取、`LegalAssetsTest` 守卫资产存在性与映射，不涉及网络（来源：`wordspace-xr/app/src/main/kotlin/io/github/boulea7/wordspace/ui/LegalScreen.kt`；`app/src/main/assets/legal/README.md`）。

## 7. 个性化推荐、广告与支付

7.1 本应用**不提供个性化推荐、不投放任何广告、不进行用户画像或自动化决策**，因此没有个性化推荐关闭开关，也不采集 OAID 等广告标识符；应用内没有广告位、广告 SDK 或广告归因组件（来源：`wordspace-xr/PRIVACY.md` 第 1 节；`wordspace-xr/vibelab.yaml` 无广告/支付字段）。

7.2 本应用 1.0 版本为免费应用，**没有账号、没有内购、没有订阅、没有支付功能**，不收集支付信息；未来若引入付费或内购，将通过 PICO 平台合规支付通道并在本政策更新后另行说明（该未来事项不在当前版本承诺内，待核）。

## 8. 儿童与未成年人保护

8.1 本应用是面向普通英语学习者的通用语言学习工具，**不专门面向不满 14 周岁的儿童设计**，不提供账号注册、社交交流、聊天、UGC 公开发布、直播或付费功能，也不针对未成年人收集任何个人信息；内置内容为考试词表（CET-4/CET-6）与日常高频词汇，不含暴力、色情、恐怖、赌博等不适宜内容（来源：`wordspace-xr/PRIVACY.md` 第 6 节；`wordspace-xr/vibelab.yaml` 分类为 `application` / 教育标签 `vibelab_server_vibe_app_tag_education`）。

8.2 若未成年人在监护人指导下使用本应用，其全部学习数据仍仅保存在该设备本地，应用没有通道将其传出。若监护人认为我们在未取得有效监护人同意的情况下处理了未成年人的个人信息，可通过 `{{联系邮箱}}` 或第 11 节的 GitHub Issues 渠道联系我们，我们将核实并删除相关本地数据的指引（应用本身无服务端数据；如需删除设备数据，按第 4.2 节操作即可立即清除）。

8.3 商店年龄分级以 PICO 平台评定/IARC 问卷结果为准（中国大陆由 PICO 评定 8+/12+/16+；非中国大陆需完成 IARC 问卷），本稿不自行标注分级图标；该事项状态为待核（来源：`pico-space-pro-kit-claude/docs/compliance/wordspace.md` F10 节记载的平台流程）。

## 9. 您的权利与行使方式

由于本应用不收集、不上传您的个人信息，您的各项权利可直接在设备上行使：

| 权利 | 在本应用中的实现方式 | 来源 |
| --- | --- | --- |
| 知情与查询 | 所有学习数据均可在「今日」「词库」「错词本」「统计」页面直接查看；本政策全文可在应用内「设置 → 关于 → 开源许可 · 隐私 · 署名 → 隐私」只读查看 | `wordspace-xr/PRIVACY.md` 第 7 节；`WordSpaceStrings.kt:631-632` |
| 更正 | 可在词库详情中搜索、查看卡片完整字段，重置单卡/词库进度，或重新导入修正后的词表；设置可随时切换语言、字号、动效与 TTS 语速 | `wordspace-xr/README.md`「词库与卡片」节 |
| 删除 | 「设置 → 数据与隐私 → 清空全部数据」删除 `wordspace.json`/`.bak`/`.tmp` 并回到首启引导；也可删除单个词库/卡片进度，或直接卸载应用 | `AppContainer.kt:156-168`；`PRIVACY.md` 第 2、7 节 |
| 撤回同意 | 本应用不申请任何运行时权限、无账号授权、无 SDK 授权，因此无需撤回同意；删除应用即移除全部应用数据。若未来版本申请权限，您可随时在系统设置中关闭，关闭不影响已存储的本地数据 | `AndroidManifest.xml`（无 uses-permission）；`PRIVACY.md` 第 7 节 |
| 账号注销 | 本应用无账号体系，不涉及账号注销 | `PRIVACY.md` 第 1 节 |
| 获取与转移 | 您可通过「导出学习数据（CSV）」获得 9 列词卡进度表，或通过「导出进度 JSON」获得完整进度数据，保存到您选定的位置 | `DataExport.kt`；`README.md` 导出节 |
| 投诉与举报 | 通过 `{{联系邮箱}}` 或公开 GitHub Issues <https://github.com/Boulea7/wordspace-xr/issues> 反馈；提交 Issue 时请勿附上真实姓名、手机号、邮箱、身份证件或其他个人敏感信息 | `wordspace-xr/PRIVACY.md` 第 7 节；`vibelab.yaml:82` |

## 10. 政策更新与撤回机制

10.1 **政策更新**：本政策的权威源文本维护在公开仓库 `wordspace-xr/PRIVACY.md`，每次更新记录在仓库 Git 提交历史中；应用内法律面板展示随 APK 打包的静态副本（`app/src/main/assets/legal/privacy.md`），其与源文件的复制日期和 SHA-256 台账见 `app/src/main/assets/legal/README.md`。正式托管版本发布于 `{{隐私政策网址}}`。当处理目的、方式或范围发生重大变更（例如未来新增联网功能、权限或第三方 SDK）时，我们将先更新本政策与托管页面，并随应用版本更新应用内文本，同时在商店更新说明中告知；重大变更的应用内显著提示方式（如启动弹窗）为上线前待落实事项，标「待核」。

10.2 **同意的撤回**：当前版本不存在需要您授权的个人信息处理活动（无运行时权限、无账号、无网络），您无需作出或撤回同意。您随时可以通过第 4.2 节的删除操作或卸载应用终止全部本地数据处理。若未来版本引入需授权的能力，我们将按「用时才申请、可拒绝、拒绝后降级」的原则设计，并在政策中更新对应说明；您可在系统设置中随时撤回已授予的权限。

10.3 本政策的解释与争议处理适用中华人民共和国法律（针对中国大陆渠道）；非中国大陆渠道版本以第二部分 English text 为准并适用发行主体所在地法律（具体适用法律与争议解决条款待 {{发行主体}} 法务确认，待核）。

## 11. 联系我们

- 运营主体 / 数据处理者：{{发行主体}}（须与 PICO 开发者组织认证主体一致）
- 隐私与数据事务联系邮箱：{{联系邮箱}}
- 公开反馈渠道：GitHub Issues <https://github.com/Boulea7/wordspace-xr/issues>（2026-12-04 核验可访问）
- 政策托管地址：{{隐私政策网址}}
- 应用开源仓库：<https://github.com/Boulea7/wordspace-xr>（应用代码 Apache-2.0）

我们不会通过邮件或 Issue 要求您提供密码、验证码、身份证件影像或支付信息；请勿在公开 Issue 中粘贴个人敏感信息。

---

## 第一部分事实来源清单（核对用）

1. `wordspace-xr/README.md`（325 行，2026-12-04 口径）：功能、权限、存储、导入导出、测试与许可总述；公开 URL <https://github.com/Boulea7/wordspace-xr/blob/main/README.md>。
2. `wordspace-xr/PRIVACY.md`（67 行，生效日期 2026-12-04）：源隐私政策中文全文与英文摘要；<https://github.com/Boulea7/wordspace-xr/blob/main/PRIVACY.md>（raw 2026-12-04 返回 200）。
3. `wordspace-xr/app/src/main/AndroidManifest.xml`（67 行）：无 `<uses-permission>`、`allowBackup="false"`、`vr.headtracking` 特性、PICO 元数据与未来权限注释。
4. `wordspace-xr/app/src/main/assets/legal/`：`privacy.md`（随包政策副本）、`README.md`（四份法律文本 SHA-256 台账）、`apache-2.0.txt`、`ecdict-mit.txt`、`noto-ofl.txt`。
5. `wordspace-xr/vibelab.yaml`（128 行）：商店清单、包名/版本/SDK、标签分类、`contact_email` 不填写说明、审核测试路径。
6. 构建与依赖：`wordspace-xr/app/build.gradle.kts`、`wordspace-xr/gradle/libs.versions.toml`；合并清单 `app/build/intermediates/merged_manifests/{debug,release}/process*Manifest/AndroidManifest.xml`（2026-12-04 实测仅 `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`）。
7. 源码：`core/Store.kt`、`core/DataExport.kt`、`core/DeckParser.kt`、`data/AppContainer.kt`、`data/SerializedSaveQueue.kt`、`export/ExportService.kt`、`import/ImportService.kt`、`platform/LaunchActivity.kt`、`speech/SpeechPlayer.kt`、`spatial/SpatialHapticFeedback.kt`、`ui/LegalScreen.kt`、`ui/SettingsScreen.kt`、`ui/ImportScreen.kt`、`i18n/WordSpaceStrings.kt`、`state/StudyController.kt`。
8. 数据与许可：`app/src/main/assets/decks/index.json`、`third_party/README.md`、`third_party/ECDICT/LICENSE`；公开来源 <https://github.com/skywind3000/ECDICT>（MIT）、<https://developer.picoxr.com/document/distribute/sdk-license-terms/>、<https://scripts.sil.org/cms/scripts/page.php?site_id=nrsi&id=OFL>、<https://www.apache.org/licenses/LICENSE-2.0>（均 2026-12-04 核验 HTTP 200）。
9. 同仓看板参考：`pico-space-pro-kit-claude/docs/compliance/wordspace.md`（PICO 平台合规核对表，含平台要求来源与待核项）。

---

# Part 2　English Privacy Policy and Data Security Statement (Non-Mainland-China Channel)

**App name:** WordSpace (空间单词卡)　**Package:** `io.github.boulea7.wordspace`　**Version:** 1.0
**Operator / data controller:** {{发行主体}}
**Contact email:** {{联系邮箱}}
**Hosted policy URL:** {{隐私政策网址}}
**Draft baseline date:** 2026-12-04 (the in-repository `PRIVACY.md` states an effective date of 2026-12-04; the final effective date on the hosted page is to be confirmed by {{发行主体}} — 待核 / to be verified)

## 1. Introduction and scope

1.1 This policy describes how WordSpace (the "App") handles information on PICO headsets (target device: PICO Space Pro, PICO OS 6 / Android 16 environment). WordSpace is an open-source (application code licensed under Apache License 2.0) spatial English vocabulary trainer. Its features include 2,100 offline flashcards derived from the ECDICT dictionary database (MIT), SM-2 spaced repetition, double-sided spatial cards, system TextToSpeech pronunciation, CSV/TSV/Anki import with preview, a statistics page plus a separate live stats board window, CSV/JSON study-data export, and a Simplified Chinese / English bilingual interface with accessibility settings (Sources: `wordspace-xr/README.md` "Features"; `wordspace-xr/vibelab.yaml` `app.description` and `version.notes`).

1.2 The App is designed around **fully offline operation, no account, no network permission and no data collection**: it has no developer server, no registration or login, and no social features, chat, public UGC posting, advertising, analytics, crash reporting, push notifications or cloud sync. The source `AndroidManifest.xml` declares no `<uses-permission>`; both the debug and release merged manifests contain no `INTERNET` permission; and the main Kotlin sources contain no networking code (Source: `wordspace-xr/PRIVACY.md` section 1; `wordspace-xr/app/src/main/AndroidManifest.xml` in full; a 2026-12-04 grep of `app/src/main/kotlin` for `HttpURLConnection|OkHttpClient|java.net.Socket|WebSocket|WebView|INTERNET` hit only one explanatory comment at `ui/LegalScreen.kt:58`).

1.3 This policy applies to Android packages of the App version 1.0 and later, including the artifacts cloud-signed by the PICO Vibe Lab pipeline. PICO platform system services (the spatial window runtime, system input, the system TTS engine, the PICO account and the store) are governed by the privacy policies of PICO and the relevant system-component providers and are outside the scope of this policy; the exact URL of the PICO privacy policy is to be verified (待核) against PICO's official website on the day of submission.

## 2. Information we process

2.1 The App **does not collect or upload** any personal information. It does not request or obtain name, phone number, email address, postal address, location, contacts, phone state, camera frames, microphone audio, device identifiers (such as IMEI, MAC address, serial number, ANDROID_ID or the OAID advertising identifier), IP address, browsing history, behavioral analytics or crash logs. Its runtime dependencies are limited to AndroidX (`androidx.core:core-ktx:1.13.0`, `androidx.appcompat:appcompat:1.6.1`, `androidx.annotation:annotation:1.7.0` and transitive libraries) and the PICO Spatial SDK BOM 6.3.4 components. JUnit, org.json, Roborazzi, Robolectric and androidx.test.core are `testImplementation` only, used for development unit and screenshot tests and not packaged into the release APK. No analytics, advertising, crash-reporting or push SDK is included (Sources: `wordspace-xr/app/build.gradle.kts` `dependencies`; `wordspace-xr/gradle/libs.versions.toml`; `wordspace-xr/PRIVACY.md` sections 1 and 5).

2.2 To provide the learning features, the App generates and stores the following usage data **locally on the device only**. These are your study records and settings; they live in the App-private directory and never leave the device:

| Data category | Contents | Storage location | Purpose | Source |
| --- | --- | --- | --- | --- |
| Study progress and scheduling | Selected deck; per-card SRS state; SM-2 ease factor (EF), interval days, due time, grade records (recent review log entries), card learning state | `filesDir/wordspace/wordspace.json` (single UTF-8 JSON file with a `schemaVersion` migration framework) | Spaced-repetition scheduling, card details, due forecast | `core/Model.kt`; `core/Scheduler.kt`; `data/AppContainer.kt:288` (`FILE_NAME = "wordspace.json"`); `core/Store.kt:67-70` |
| Mistake book and sessions | Cards auto-collected after two "Again" grades; removal after three consecutive passes; current/past sessions (grade counts, new/reviewed, pass rate, duration) | Same `wordspace.json` | Mistake practice and session summaries | `core/Mistakes.kt`; `core/StudyEngine.kt`; README "Mistake book" / "Session summary" |
| Statistics and daily counters | Streak, total cards studied / total grades, 30-day retention sample, grade distribution, last-7-day bars, 18-week x 7-day (126-cell) calendar heatmap, next-7-day forecast, daily counters (04:00 study-day rollover) | Same `wordspace.json` | Stats page and the `wordspace_stats_board` live second window | `core/Stats.kt`; `ui/components/StudyCalendarHeatmap.kt`; README "Statistics" |
| App settings | UI language (Simplified Chinese / English), daily new-card limit (10/20/30/50), TTS rate (0.8/1.0/1.2x) and auto-read toggle, three font scales (1.0/1.15/1.3), reduce transparency, reduce motion | Same `wordspace.json` | Restore personalization and accessibility preferences | `i18n/WordSpaceStrings.kt`; `ui/SettingsScreen.kt`; README "Bilingual and accessibility" |
| Imported deck content | Your SAF-imported, confirmed `imp-*` decks and card fields (word, phonetic, POS, meaning, optional example) | Same `wordspace.json` (atomically persisted after parsing) | Study your own word lists | `core/DeckParser.kt`; `core/ImportPlanner.kt`; `import/ImportService.kt`; README "Import wizard" |
| Write auxiliary files | Atomic-write temp file `wordspace.json.tmp`, previous-version backup `wordspace.json.bak`, corruption quarantine and backup-recovery data | Same directory `filesDir/wordspace/` | Atomic commit, loss prevention, corruption recovery | `core/Store.kt:67-70`; `data/SerializedSaveQueue.kt`; `data/AppContainer.kt:156-168` |

2.3 This data contains no name, account or device identifier and does not directly identify a natural person; nevertheless, study records reflect your learning habits, so the App keeps them only on your device under the data-minimization principle, and the App has no network channel through which they could be transmitted.

2.4 The built-in decks shipped with the App are not your personal information: three decks (CET-4 core 1,000; CET-6 core 800; daily high-frequency 300; 2,100 cards in total) are derived from the open-source ECDICT dictionary database (author skywind3000 / Linwei, MIT License, `Copyright (c) 2025 Linwei`). The `ecdict.csv` source was filtered by exam tags and word frequency and cleaned by `tools/build_decks.py` into static TSV files under `app/src/main/assets/decks/`; `index.json` labels every deck's `source` as `ECDICT (MIT)`. The ECDICT source contains no example sentences, so the built-in cards' example column is empty and no examples were invented (Sources: `wordspace-xr/app/src/main/assets/decks/index.json`; `wordspace-xr/third_party/README.md`; `wordspace-xr/third_party/ECDICT/LICENSE`; <https://github.com/skywind3000/ECDICT>, reachable as of 2026-12-04).

## 3. Permissions and hardware features

3.1 The source manifest `wordspace-xr/app/src/main/AndroidManifest.xml` (67 lines) declares **no `<uses-permission>`**. The only permission-related text is a comment at lines 9-10 noting that `com.picovr.permission.SPATIAL_DATA`, `HAND_TRACKING`, `EYE_TRACKING` or `ETFR` would have to be declared and requested at runtime only if SensePack / TrackingPack are enabled inside a Full Space Stage (Source: `AndroidManifest.xml:9-10`).

3.2 Verification of the merged build manifests shows that the only `uses-permission` in both the debug and release merged manifests is `io.github.boulea7.wordspace.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` (on 2026-12-04, extracting `uses-permission` from `app/build/intermediates/merged_manifests/debug/processDebugManifest/AndroidManifest.xml` and `.../release/processReleaseManifest/AndroidManifest.xml` returned only that item; on the same day `aapt2 dump permissions` (Android SDK build-tools 37.0.0) on the current release APK `app/build/outputs/apk/release/app-release-unsigned.apk` reported package `io.github.boulea7.wordspace` with that single permission and no `INTERNET`). It is a **signature-level** permission automatically generated by the AndroidX manifest merger to protect internally registered broadcast receivers using the `RECEIVER_NOT_EXPORTED` flag. The system grants it automatically at install based on the signing certificate; **no runtime authorization prompt is shown to the user**, and it grants no network or user-data access (Sources: `wordspace-xr/PRIVACY.md` section 1; `app/src/main/assets/legal/README.md`).

3.3 The manifest declares one hardware feature: `android.hardware.vr.headtracking` with `android:required="false"` and `android:version="1"` (`AndroidManifest.xml:4-7`). This is a feature declaration, not a permission request: it tells the store and system that the App uses VR head tracking and does not filter installation on devices lacking it. The App's input paths are high-level system events delivered through PICO Spatial Compose (gaze hover, pinch/controller click, physical keyboard) and controller haptics via `com.pico.spatial.ui.platform.LocalHandControllerHaptic`. The main Kotlin sources contain no `import com.pico.spatial.sense.*` or `import com.pico.spatial.tracking.*` and no `requestPermissions` call (Sources: `spatial/SpatialHapticFeedback.kt:8,77-78`; grep audit of `app/src/main/kotlin` on 2026-12-04).

3.4 Status of the sensitive capabilities commonly available on PICO/Android:

| Permission / capability | Manifest status | Actual use | Data consequence / fallback |
| --- | --- | --- | --- |
| Network `INTERNET`, `ACCESS_NETWORK_STATE`, etc. | Not declared | No networking feature; the Legal panel's "View source on GitHub" opens the repository URL in the system browser (`ui/LegalScreen.kt:162` `REPO_URL`; `assets/legal/README.md` last note) | The App process cannot open network connections at platform level; browser-side networking is governed by the browser and network environment |
| Storage `READ/WRITE_EXTERNAL_STORAGE`, etc. | Not declared | Study data goes to the App-private directory without permission; import/export use the system SAF picker | The App never scans or lists your files; if you do not pick a file in the picker, import/export is unavailable while built-in learning works |
| Camera `CAMERA` | Not declared | No camera, passthrough frames or photo capture | No images collected |
| Microphone `RECORD_AUDIO` | Not declared | Audio **playback only**: system TextToSpeech and the bundled cue `assets/audio/spatial_commit_cue.wav` (23,084 bytes) | No recording, no voice collection; pronunciation and cues need no microphone |
| Eye tracking `com.picovr.permission.EYE_TRACKING` | Not declared, not requested | No raw gaze data read; gaze hover is a high-level focus event delivered by the system | A future raw-gaze feature would update this policy and prompt first; controller ray is an alternative |
| Hand tracking `com.picovr.permission.HAND_TRACKING` | Not declared, not requested | No hand-joint data read; pinch arrives as a high-level click event | Controller operation is a full alternative |
| Spatial data `com.picovr.permission.SPATIAL_DATA` | Not declared, not requested | No spatial mesh scanning, scene understanding or anchors | Uses fixed spatial panel layout and system safety mode |
| Face / body tracking | Not used | No face tracking or PICO Motion Tracker integration | No such data collected |
| Location `ACCESS_FINE/COARSE_LOCATION` | Not declared | No location feature | No location collected |
| Phone state `READ_PHONE_STATE` / contacts `READ_CONTACTS` | Not declared | No phone or contacts features | Not collected |
| PICO account / Avatar authorization | Not involved | No account, login or Avatar | No account data |

3.5 SAF authorization boundary: import uses `ActivityResultContracts.OpenDocument` (`ACTION_OPEN_DOCUMENT`; MIME types include `text/csv`, `text/tab-separated-values`, `text/plain` and `*/*` fallback); export uses two `ActivityResultContracts.CreateDocument` contracts (`ACTION_CREATE_DOCUMENT`, MIME `text/csv` and `application/json`). The code never calls `takePersistableUriPermission` (full-repository grep on 2026-12-04: no hit), so the App keeps no persistent access grant to the chosen files: import reads only the single file you select for that session; export writes only to the single Uri you create via the picker for that session. SAF grants are provided by the system picker and Uri mechanism, and the manifest still declares no permissions (Sources: `platform/LaunchActivity.kt:23,36,54,62`; `ui/ImportScreen.kt:43`; `export/ExportService.kt` class documentation).

3.6 If a future version adds a feature requiring any permission above, we will update this policy before the feature ships and request the permission only when you first use that feature. You may decline; only that feature will be unavailable, while core flashcard learning, review and statistics remain fully functional. You can also review permission status at any time in system Settings > Apps > WordSpace > Permissions (the current version has no runtime permission entries).

## 4. Storage location and retention

4.1 **Storage location:** all study data is kept in the App-private storage directory `context.filesDir/wordspace/` on the device; the main file is `wordspace.json`, alongside the write temp file `wordspace.json.tmp` and backup `wordspace.json.bak`. The directory is isolated by the Android sandbox and accessible only to this App. The App does not use external storage, write to public directories or connect to any cloud storage (Sources: `data/AppContainer.kt:48`; `core/Store.kt:67-70`; `wordspace-xr/PRIVACY.md` section 2).

4.2 **Retention and deletion:** study data remains on the device for as long as you use the App; there is no server-side retention because no server exists. You can delete it by:

- **Settings → Data & privacy → Erase all data** (Chinese keys `sectionData = "数据与隐私"`, `eraseAll = "清空全部数据"`, confirm title "清空全部数据？"): the action deletes `wordspace.json`, `wordspace.json.bak` and `wordspace.json.tmp`, cancels pending write queues, then rebuilds an empty state and re-seeds the bundled decks, returning the App to the first-launch onboarding flow (Sources: `i18n/WordSpaceStrings.kt:595,604-605`; `state/StudyController.kt:1441-1450`; `data/AppContainer.kt:143-168`; `PRIVACY.md` section 2).
- Resetting a single card's or a whole deck's progress in deck details, or deleting an imported deck; a card detail screen supports single-card reset (Source: README "Decks and cards"; `state/StudyController.kt:1407,1414`).
- Uninstalling the App, which removes the App-private directory together with the App.
- The manifest sets `android:allowBackup="false"` (`AndroidManifest.xml:14`), so system cloud/device-transfer backups never include `wordspace.json`.

4.3 **Location and retention of exported files:** when you use **Export learning data (CSV)** or **Export progress JSON** under Settings → Data & privacy, the system "Create document" picker opens and **you choose the save location yourself** (for example the device Downloads folder or a cloud-synced folder you authorize). The App writes once to the selected Uri. The CSV uses the nine contract columns `word,phonetic,pos,meaning,deck,interval,ease,due,reviews` (RFC 4180 escaping, CRLF, UTF-8) with suggested filename `wordspace-words-YYYYMMDD.csv`; the optional JSON contains full card SRS fields, review logs, sessions, settings and daily counters with suggested filename `wordspace-progress-YYYYMMDD.json`. Exported files contain your study data; their later storage, sync, sharing and deletion are entirely controlled by you and by the storage service you choose. The App keeps no export copies and uploads no export content (Sources: `core/DataExport.kt:29-35,66,151-152,204`; `export/ExportService.kt:33-52`; README "Data export (SAF, zero new permissions)").

4.4 **Original imported files:** the import wizard reads only the original word-list file you select for on-device parsing and preview; after confirmation, the deck content is written into the private `wordspace.json`. The App does not modify, move or delete your original file and keeps no access grant to it. If you pick a location inside a cloud-sync folder, the cloud status of that original file is governed by that cloud service and its privacy policy.

4.5 Apart from files you actively export to a location of your choice, the App writes your data to no server, third party or system backup. The data is stored on the device you hold; there is no cross-border transmission by the App.

## 5. Data security statement

5.1 **Storage security:** study data resides in the Android App-private directory protected by the system sandbox, inaccessible to other apps; `android:allowBackup="false"` prevents the system backup from carrying it out. Writes use a "temp file `wordspace.json.tmp` + flush + fsync + atomic rename" commit, and the previous main file is kept as `wordspace.json.bak` before each successful save. On startup, a corrupted main file triggers quarantine and backup-recovery logic; the storage layer includes a `schemaVersion` migration framework so future upgrades never overwrite data silently; all persistence goes through a single-writer queue and the Application `onStop` hook forces a flush (Sources: `core/Store.kt` layout and write documentation; `data/SerializedSaveQueue.kt`; `platform/WordSpaceApplication.kt`; README "Data and stability").

5.2 **Transmission security:** the App has no network transmission at all, so there is no transport interception or tampering surface; the APK does not hold the `INTERNET` permission and the process cannot open sockets at the platform level. Files you export are written by SAF to the location you choose; the write path never passes through any server operated by us.

5.3 **Supply chain and auditability:** the application code is public under Apache License 2.0 (<https://github.com/Boulea7/wordspace-xr>), so anyone can audit the source behind these statements. The dependency set is minimal and consists of well-known components (see section 6); there is no hot-fix mechanism, no dynamic executable-code loading and no unknown-source SDK. The repository CI (`.github/workflows/ci.yml`) runs 137 JVM unit tests (including 12 Roborazzi screenshot tests; on 2026-12-04 the aggregate of 17 XML files under `app/build/test-results` showed zero failures/errors/skipped), `assembleRelease`, the vendored PICO spatial-lint strict gate (2026-12-04 run: 66 files scanned, 0 errors / 0 warnings) and deck row-count/header consistency checks (Sources: README "Build and test"; `.github/workflows/ci.yml`).

5.4 **Security boundaries:** our security commitments cover the App's own code and local storage. The following are outside our control: the security of your device (lock screen, system updates, malware), the export destination storage and its sync services that you choose, the Android/PICO system TextToSpeech engine (if configured with online voices, its network behavior is governed by that engine provider's privacy policy), the system browser and GitHub reached from the Legal panel, and the PICO system services' own data handling. Keep your device updated and protect the exported study-data files yourself.

## 6. Third-party components, licenses and data sharing

6.1 We **do not sell, rent, share or transfer your personal information to any third party**, and we do not provide data to third parties for commercial purposes, because no in-App channel moves any data off the device. Third-party components shipped with the App run locally on your device:

| Component / data | Provider | License and source | Use in the App | Data note |
| --- | --- | --- | --- | --- |
| PICO Spatial SDK 6.3.4 (`com.pico.spatial:bom:6.3.4` with core, foundation, ui:platform, ui:foundation, ui:design, ui:sense, ui:tracking) | PICO (PICO Immersive Pte. Ltd.) | Proprietary SDK governed by the PICO SDK License Terms (<https://developer.picoxr.com/document/distribute/sdk-license-terms/>, reachable 2026-12-04); versions in `gradle/libs.versions.toml` | PICO spatial windows, Spatial Compose UI, high-level interaction and controller haptics (`LocalHandControllerHaptic`) | Communicates with PICO system services via local Binder/IPC; the App does not collect or upload personal information through it; product code does not import the sense/tracking packages; PICO system services' own data handling is governed by the PICO privacy policy (URL to be verified) |
| AndroidX (`androidx.core:core-ktx:1.13.0`, `androidx.appcompat:appcompat:1.6.1`, `androidx.annotation:annotation:1.7.0` and transitive lifecycle/activity/fragment libraries; includes the `androidx.graphics.path` native library `libandroidx.graphics.path.so`) | Android Open Source Project / AndroidX | Apache License 2.0 (<https://www.apache.org/licenses/LICENSE-2.0>) | Base compatibility, Kotlin extensions and UI support | Runs locally with no data collection; it is the only packaged native library (compliance audit recorded in `pico-space-pro-kit-claude/docs/compliance/wordspace.md` B1) |
| Kotlin 2.1.20 and the Compose compiler plugin | JetBrains / Kotlin community | Apache License 2.0 | Language and UI compilation (runtime via AndroidX/Compose libraries) | Runs locally |
| ECDICT vocabulary data (`cet4-core.tsv` 1,000 rows, `cet6-core.tsv` 800 rows, `daily-300.tsv` 300 rows, plus `index.json`) | skywind3000 (Linwei) and ECDICT contributors | MIT License, `Copyright (c) 2025 Linwei`; full text at `wordspace-xr/third_party/ECDICT/LICENSE`, in-App copy `app/src/main/assets/legal/ecdict-mit.txt`; source <https://github.com/skywind3000/ECDICT> | Words, phonetics, parts of speech and Chinese meanings of the 2,100 built-in cards | Public dictionary data, not personal information; copyright and license notices retained as MIT requires; selection/cleaning rules and upstream SHA-256 ledger in `third_party/README.md` and `app/src/main/assets/legal/README.md` |
| Noto Sans SC (variable font) | Google / Noto Fonts project | SIL Open Font License 1.1 (<https://scripts.sil.org/cms/scripts/page.php?site_id=nrsi&id=OFL>); license at `wordspace-xr/tools/fonts/NotoSansSC-OFL.txt`, in-App copy `app/src/main/assets/legal/noto-ofl.txt` | Chinese rendering in the store poster/detail-image and screenshot pipeline (`tools/make_store_assets.py`); the OFL text is shown in the in-App legal panel | Used for build-time store assets, not as a user-data channel; no personal information involved |
| Apache License 2.0 text | Apache Software Foundation | Apache License 2.0 (`wordspace-xr/LICENSE`; in-App copy `app/src/main/assets/legal/apache-2.0.txt`) | Open-source license of the App code | App code is released under this license |
| Android system TextToSpeech engine | The system TTS engine provider installed on the device (PICO/Android system or a user-installed engine) | Governed by the system / engine provider | Word and example pronunciation synthesis and playback (`speech/SpeechPlayer.kt`, applicationContext singleton, rates 0.8/1.0/1.2x) | WordSpace bundles no voice data and makes no network request; if the system engine uses online voices, its network behavior is governed by that engine provider's privacy policy (Source: `PRIVACY.md` section 4) |
| Android Storage Access Framework (SAF) pickers | Android system | System component | Import `ACTION_OPEN_DOCUMENT` and export `ACTION_CREATE_DOCUMENT` | The system provides the picker UI and Uri grants; the App accesses only the single user-selected file |
| System browser | Device browser | Browser's own license and policy | The Legal panel's "View source on GitHub" opens <https://github.com/Boulea7/wordspace-xr> | Networking and data handling after the jump occur on the browser and GitHub side |

6.2 Build- and development-time dependencies not shipped in the release runtime: JUnit 4.13.2, `org.json:json:20240303` (real org.json for tests), Roborazzi 1.49.0, Robolectric 4.18.1 and `androidx.test:core:1.6.1`, all `testImplementation` (Sources: `gradle/libs.versions.toml`; `app/build.gradle.kts`). During development and builds, the development machine accessed public Maven repositories, the Gradle distribution and the ECDICT data repository to download dependencies and generate decks; these activities do not involve end users or their devices, and the generated vocabulary ships as static files inside the package.

6.3 The in-App panel **Settings → About → Licenses, privacy & credits** (`legalPanelEntry` English key) shows the four bundled legal texts (Apache-2.0, ECDICT MIT, Noto OFL 1.1 and the Chinese privacy policy) as read-only assets read by `LegalScreen` via `AssetManager` and guarded by `LegalAssetsTest` for existence and mapping; it involves no network (Sources: `ui/LegalScreen.kt`; `app/src/main/assets/legal/README.md`).

## 7. Personalized recommendations, advertising and payments

7.1 The App provides **no personalized recommendations, displays no advertising and builds no user profiles or automated decisions**; accordingly there is no recommendation toggle, and it collects no advertising identifiers such as OAID. There are no ad slots, ad SDKs or ad-attribution components (Sources: `PRIVACY.md` section 1; `vibelab.yaml` contains no advertising or payment fields).

7.2 Version 1.0 is a free App with **no account, no in-app purchase, no subscription and no payment functionality**, and it collects no payment information. If paid features are introduced in the future, they will use PICO's compliant payment channels and this policy will be updated first; such future work is not a commitment of the current version (待核 / to be verified).

## 8. Children and minors

8.1 The App is a general-purpose language-learning tool for ordinary English learners and is **not designed specifically for children under 14**. It offers no account registration, social communication, chat, public UGC posting or paid features, and it does not actively collect personal information from minors. Its bundled content consists of exam word lists (CET-4/CET-6) and daily high-frequency vocabulary with no content inappropriate for learners (Sources: `PRIVACY.md` section 6; `vibelab.yaml` category `application` with the education preset tag `vibelab_server_vibe_app_tag_education`).

8.2 If a minor uses the App under a guardian's guidance, all study data remains stored only on that device and the App has no channel to transmit it. If a guardian believes the App has processed a minor's personal information without valid guardian consent, contact `{{联系邮箱}}` or the GitHub Issues channel in section 11; because the App has no server-side data, deleting the local data per section 4.2 removes it immediately.

8.3 The store age rating is determined by the PICO platform / the IARC questionnaire (mainland China: PICO assigns 8+/12+/16+; non-mainland channels require the IARC questionnaire); this draft does not self-label a rating icon. Status: 待核 / to be verified (platform process recorded in `pico-space-pro-kit-claude/docs/compliance/wordspace.md` F10).

## 9. Your rights

Because the App does not collect or upload your personal information, you can exercise your rights directly on the device:

| Right | How it is implemented in the App | Source |
| --- | --- | --- |
| Information and access | All study data is visible on the Today, Decks, Mistake book and Statistics pages; this policy is readable in-App at Settings → About → Licenses, privacy & credits → Privacy | `PRIVACY.md` section 7; `WordSpaceStrings.kt:631-632,939` |
| Correction | Search and inspect full card fields in deck details; reset a single card's or a deck's progress; re-import a corrected word list; switch language, font scale, motion and TTS rate in Settings | README "Decks and cards" |
| Deletion | Settings → Data & privacy → Erase all data deletes `wordspace.json`/`.bak`/`.tmp` and returns to onboarding; delete individual decks/card progress; or uninstall the App | `AppContainer.kt:156-168`; `PRIVACY.md` sections 2 and 7 |
| Withdrawal of consent | The App requests no runtime permissions, has no account authorization and no SDK consent, so there is no consent to withdraw; uninstalling removes all App data. If a future version requests permissions, you can disable them in system settings at any time; doing so does not delete already stored local data | `AndroidManifest.xml` (no uses-permission); `PRIVACY.md` section 7 |
| Account deletion | The App has no account system; account deletion is not applicable | `PRIVACY.md` section 1 |
| Portability / export | Export learning data as the nine-column CSV or the full-progress JSON to a location you choose | `DataExport.kt`; README export section |
| Complaints | Contact `{{联系邮箱}}` or the public GitHub Issues <https://github.com/Boulea7/wordspace-xr/issues>; when filing an Issue, do not attach real name, phone number, email, identity documents or other sensitive personal information | `PRIVACY.md` section 7; `vibelab.yaml:82` |

## 10. Policy updates and withdrawal

10.1 **Updates:** the authoritative source text is maintained at `wordspace-xr/PRIVACY.md` in the public repository, with every revision recorded in the Git commit history. The in-App legal panel shows the static copy bundled in the APK (`app/src/main/assets/legal/privacy.md`); the copy date and SHA-256 ledger against the source are in `app/src/main/assets/legal/README.md`. The formal hosted version is published at `{{隐私政策网址}}`. Where the purpose, method or scope of processing changes materially (for example a future networking feature, new permissions or new third-party SDKs), we will update this policy and the hosted page first, refresh the in-App text with the App version, and note the change in store release notes; a prominent in-App notice mechanism (such as a launch prompt) for material changes remains a pre-submission item to be confirmed (待核).

10.2 **Withdrawal:** the current version involves no personal-information processing requiring your authorization (no runtime permissions, no account, no network), so there is no consent to give or withdraw. You may end all local data processing at any time via the deletion actions in section 4.2 or by uninstalling the App. If a future version introduces permission-gated capabilities, we will follow "request only at first use, allow decline, degrade gracefully" and update this policy; you may revoke granted permissions in system settings at any time.

10.3 This policy is provided for the non-mainland-China channel. The governing law and dispute-resolution terms are to be confirmed by {{发行主体}}'s legal counsel (待核); the Chinese Part 1 applies to the mainland-China channel and states PRC law.

## 11. Contact

- Operator / data controller: {{发行主体}} (must match the verified PICO developer organization entity)
- Privacy and data contact email: {{联系邮箱}}
- Public feedback channel: GitHub Issues <https://github.com/Boulea7/wordspace-xr/issues> (verified reachable on 2026-12-04)
- Hosted policy URL: {{隐私政策网址}}
- Open-source repository: <https://github.com/Boulea7/wordspace-xr> (application code under Apache-2.0)

We will never ask you for passwords, verification codes, identity-document images or payment information by email or in Issues; please do not paste sensitive personal information into public Issues.

---

## English source list (for verification)

1. `wordspace-xr/README.md` (325 lines, 2026-12-04 baseline): features, permissions, storage, import/export, tests and licenses; <https://github.com/Boulea7/wordspace-xr/blob/main/README.md>.
2. `wordspace-xr/PRIVACY.md` (67 lines, effective date 2026-12-04): authoritative Chinese privacy text with English summary; <https://github.com/Boulea7/wordspace-xr/blob/main/PRIVACY.md> (raw returned HTTP 200 on 2026-12-04).
3. `wordspace-xr/app/src/main/AndroidManifest.xml` (67 lines): no `<uses-permission>`, `allowBackup="false"`, `vr.headtracking` feature, PICO metadata and future-permission comment.
4. `wordspace-xr/app/src/main/assets/legal/`: `privacy.md` (bundled policy copy), `README.md` (SHA-256 ledger for the four legal texts), `apache-2.0.txt`, `ecdict-mit.txt`, `noto-ofl.txt`.
5. `wordspace-xr/vibelab.yaml` (128 lines): store manifest, package/version/SDK, education tag, note that `contact_email` is intentionally omitted in favor of GitHub Issues, review test path.
6. Build and dependencies: `wordspace-xr/app/build.gradle.kts`, `wordspace-xr/gradle/libs.versions.toml`; merged manifests under `app/build/intermediates/merged_manifests/{debug,release}/` (2026-12-04: only `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`).
7. Sources: `core/Store.kt`, `core/DataExport.kt`, `core/DeckParser.kt`, `data/AppContainer.kt`, `data/SerializedSaveQueue.kt`, `export/ExportService.kt`, `import/ImportService.kt`, `platform/LaunchActivity.kt`, `speech/SpeechPlayer.kt`, `spatial/SpatialHapticFeedback.kt`, `ui/LegalScreen.kt`, `ui/SettingsScreen.kt`, `ui/ImportScreen.kt`, `i18n/WordSpaceStrings.kt`, `state/StudyController.kt`.
8. Data and licenses: `app/src/main/assets/decks/index.json`, `third_party/README.md`, `third_party/ECDICT/LICENSE`; public URLs <https://github.com/skywind3000/ECDICT> (MIT), <https://developer.picoxr.com/document/distribute/sdk-license-terms/>, <https://scripts.sil.org/cms/scripts/page.php?site_id=nrsi&id=OFL>, <https://www.apache.org/licenses/LICENSE-2.0> (all returned HTTP 200 on 2026-12-04).
9. Board reference: `pico-space-pro-kit-claude/docs/compliance/wordspace.md` (PICO store compliance checklist with platform-source notes and open items).

> 草稿结束 / End of draft. 提审前请完成：替换三处 `{{...}}` 占位符、用最终 release APK 重跑权限与合并清单核验、确认托管 URL 可公开访问且中英文版本分别填入 PICO 控制台两个隐私政策字段、由 {{发行主体}} 法务复核适用法律与主体一致性。
