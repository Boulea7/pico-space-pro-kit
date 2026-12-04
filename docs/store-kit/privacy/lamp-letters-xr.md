# 灯下回信 · Letters Under the Lamp — 中英双语隐私政策草稿

> **文档性质**：PICO 商店 / Vibe Lab 上架用隐私政策**草稿**（中文在前、English 在后），尚未托管、尚未向任何平台提交。定稿前必须替换全部占位符并按最终出包复核事实。
>
> **编制日期**：2026-12-04（对应应用版本 v0.1.0）
> **输出路径**：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/store-kit/privacy/lamp-letters-xr.md`
>
> **事实基线（本机只读核查；未运行 adb、未推送、未修改应用仓库其他文件）**：
> - 应用 README：`/Users/ln/Developer/Personal/lamp-letters-xr/README.md`（功能、数据存储与隐私、许可署名）
> - 源清单：`/Users/ln/Developer/Personal/lamp-letters-xr/app/src/main/AndroidManifest.xml`（仓库根目录无 Manifest，实际位于 `app/src/main/`）
> - 提交清单：`/Users/ln/Developer/Personal/lamp-letters-xr/vibelab.yaml`（名称「灯下回信」、`version.name: 0.1.0`、`repo_url: https://github.com/Boulea7/lamp-letters-xr`、`features: [controller_support]`、min_sdk 32 / compile·target_sdk 35 / abi arm64-v8a / `com.pico.spatial:bom:6.3.4`）
> - 打包后实测：`/Users/ln/Developer/Personal/lamp-letters-xr/app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml` 与 `aapt2 dump permissions app/build/outputs/apk/release/app-release-unsigned.apk`（2026-12-04 构建）：仅 `io.github.boulea7.lampletters.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`
> - 仓库自带隐私说明：`/Users/ln/Developer/Personal/lamp-letters-xr/PRIVACY.md`（2026-12-04）
> - 素材与依赖许可台账：`/Users/ln/Developer/Personal/lamp-letters-xr/ASSET_CREDITS.md`
> - 内置书信出处与公有领域依据：`/Users/ln/Developer/Personal/lamp-letters-xr/docs/LETTER_SOURCES.md`
> - 依赖与源码核查：`/Users/ln/Developer/Personal/lamp-letters-xr/gradle/libs.versions.toml`、`app/build.gradle.kts`；对 `app/src/main/kotlin/` 全量检索网络/统计/崩溃 SDK 关键字无命中
> - 平台隐私要求口径：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/README.md` §2.4（2026-12-04 整理自 PICO 官方文档）
>
> **占位符（只有创作者掌握的信息，定稿前替换；本稿不编造主体与邮箱）**：
> - `{{发行主体}}`：运营主体全称，必须与 PICO 开发者组织认证主体逐字一致（依据 `docs/compliance/README.md` §2.2、§2.4）。**待核**：由创作者提供。
> - `{{联系邮箱}}`：长期可收信邮箱。`vibelab.yaml` 中 `contact_email` 仍是注释模板 `you@example.com`，不可直接使用。**待核**：由创作者提供。
> - `{{隐私政策网址}}`：政策托管后的公开 URL；PICO 控制台「隐私政策」分中国大陆渠道（填简体中文 URL）与非中国大陆渠道（填英文 URL）两个字段（依据 `docs/compliance/README.md` §2.4）。**待核**：托管位置与 URL 由创作者确定。
>
> **来源标注约定**：正文关键事实后以 `〔源：…〕`（中文部分）或 `[Source: …]`（英文部分）标注本机文件路径或公开 URL，供核查；这些标注是草稿痕迹，正式托管版可删除或改为页脚来源说明。
>
> **定稿闸门**：① 替换三个占位符并核对主体一致性；② 用最终提交 APK 重跑 `aapt2 dump permissions` 与 Manifest 合并核查；③ 若新增权限、联网代码或第三方 SDK，先更新本政策；④ 中英文内容保持一致；⑤ 托管后分别用大陆网络与海外网络实测 URL 可访问。

---

# 第一部分　中文隐私政策（中国大陆渠道适用）

# 灯下回信 隐私政策

**产品名称**：灯下回信（英文名称：Letters Under the Lamp）
**版本**：v0.1.0（草案编制于 2026-12-04；生效日期以 `{{隐私政策网址}}` 页面载明为准）
**运营主体**：{{发行主体}}（以下简称「我们」）
**联系邮箱**：{{联系邮箱}}
**政策网址**：{{隐私政策网址}}

灯下回信是一款运行在 PICO 头显空间界面（PICO Space Pro 及兼容 PICO 设备，经 PICO Vibe Lab / PICO 商店分发）中的安静写信应用：你可以在暖色台灯下的书桌上阅读内置的公有领域经典书信片段，也可以撰写普通信件存档，或写给未来的自己并设定启封日期。〔源：`/Users/ln/Developer/Personal/lamp-letters-xr/README.md` 开头产品介绍；`vibelab.yaml` 的 `app.name`、`app.slogan`〕

我们以「**全离线、无账号、数据只存本机**」为设计底线：本应用不申请网络权限，不连接任何服务器，不提供注册登录，不包含统计分析、崩溃上报、广告或推送组件，也不收集你的个人信息。你写下的信件文字只保存在这台设备的应用私有目录中，不会被我们或任何第三方读取。〔源：`README.md`「数据存储与隐私」；`PRIVACY.md` 中文段；`app/src/main/AndroidManifest.xml` 无 `uses-permission`〕

本政策依据《中华人民共和国个人信息保护法》《中华人民共和国数据安全法》《中华人民共和国网络安全法》《App 违法违规收集使用个人信息行为认定方法》《儿童个人信息网络保护规定》《移动互联网应用程序信息服务管理规定》等法律法规制定，说明我们处理信息的情况、你的权利与联系方式。〔法规清单依据本机看板仓库 `docs/compliance/README.md` §2.4 对 PICO 中国大陆隐私要求的整理〕

## 一、我们处理的信息及其目的、方式与范围

### 1.1 你输入的信件文字（核心数据，仅存本机）

为提供写信、存档、启封与未来信倒计时功能，本应用把你输入的以下内容保存在设备的应用私有目录中：

- **普通信件**：标题、收件人（均可留空）与正文；
- **未来信**：上述内容外加你设定的启封日期；到期前应用只在书桌上显示倒计时与锁定信息，到期后才可启封。〔源：`README.md` 核心体验表「写信」「查看封存中的未来信」；`vibelab.yaml` 的 `description`〕

存储文件为 `files/lampletters/user_letters.json`（相对于应用私有目录 `context.filesDir`）。写入采用单线程串行写队列、唯一临时文件加原子重命名，避免并发写损坏；若文件损坏，会被隔离为 `*.corrupt-<时间戳>.json` 而不是被覆盖。〔源：`README.md`「数据存储与隐私」；目录结构 `core/store/LampFileStore` + `AtomicJsonFile`；`PRIVACY.md`〕

这些信件文字是你主动输入的内容，**仅存储于你的设备本地，本应用不发起任何网络请求将其发送出去**。我们无法访问、读取或备份你的信件；应用清单设置 `android:allowBackup="false"`，信件不参与 Android 系统云备份。〔源：`app/src/main/AndroidManifest.xml` 第 14 行；`README.md` 第 5、131 行〕

### 1.2 写信草稿（仅存本机）

写信台内容会防抖自动落盘到 `files/lampletters/draft.json`，用于意外退出后恢复；当草稿为空白时该文件会被删除。〔源：`README.md`「数据存储与隐私」；`vibelab.yaml` `version.notes`「草稿防抖落盘与恢复」〕

### 1.3 阅读状态（仅存本机）

已读时间与阅读窗滚动位置保存在 `files/lampletters/reading_state.json`，用于恢复阅读进度。〔源：`README.md`「数据存储与隐私」〕

### 1.4 应用设置（仅存本机）

语言（简体中文 / English）、春夏秋冬季节主题、台灯亮度与色温（2200–4000K）、字号（18–34sp）、行距（1.5–2.2）、减少透明度、降低动态、音效与触觉开关等偏好，保存在私有 `SharedPreferences` 文件 `lamp_letters_settings` 中。〔源：`README.md` 第 9、31、134 行；`vibelab.yaml` 的 `description`〕

### 1.5 导出：唯一由你主动触发的数据离开应用私有目录的路径

你可以在阅读窗把信件导出为 **UTF-8 纯文本（.txt）** 或**衬线排版 PNG 图片**。导出通过 Android 系统 Storage Access Framework（SAF）弹出系统文件选择器，**由你亲自选择保存位置**；本应用不申请任何存储权限，也无法访问你未在选择器中选中的文件或目录。导出文件包含你选择导出的信件文字与排版；保存到你指定的位置后，其后续管理由你与该位置的存储服务负责。〔源：`README.md` 第 8、136 行；`PRIVACY.md`；`ASSET_CREDITS.md` 第 5 节；`gradle/libs.versions.toml` 中 `androidx.activity:activity-compose:1.10.1` 仅用于 SAF `CreateDocument`〕

### 1.6 随包内置内容（不是你的个人信息）

安装包内随附 3 封中国已进入公有领域的名人书信**短片段**（每封 178–284 个非空白字，自足成段，不整书搬运）：傅雷《傅雷家书》片段、朱生豪《朱生豪情书》片段、林觉民《与妻书》片段。逐字文本在 `app/src/main/assets/letters/seed_letters.json`，应用内「设置 → 关于与出处」与仓库 `docs/LETTER_SOURCES.md` 附有锁定版本与著作权保护期依据（依《中华人民共和国著作权法》2020 年修正第二十三条，三封书信原文的保护期均已届满）。这些是公开文学作品内容，随 APK 只读分发，不属于你的个人数据；执行「清除我的全部信件」后它们仍保留。〔源：`README.md` 第 7、30 行；`docs/LETTER_SOURCES.md` 全文；`PRIVACY.md`〕

随包还包含 SIL Open Font License 1.1 许可的 Noto Serif SC 字体（`app/src/main/assets/fonts/NotoSerifSC.ttf` 及许可文本 `NotoSerifSC-OFL.txt`）与 CC0 1.0 的启封提示音（`app/src/main/assets/audio/seal_open.wav`），许可明细见第四部分。〔源：`ASSET_CREDITS.md` 第 1、2 节；`app/src/main/assets/` 目录实测文件存在〕

### 1.7 我们不收集的信息

本应用不收集、不生成、不上传：设备标识符（IMEI、MAC 地址、序列号、ANDROID_ID、OAID 等）、位置信息、通讯录、通话状态、相机画面、麦克风音频、眼动原始数据、手部关节数据、空间网格/场景数据、账号信息、密码或支付信息。本应用不集成数据分析、崩溃上报、广告、推送或社交 SDK，不进行用户画像或个性化推荐。〔源：`ASSET_CREDITS.md` 第 5 节；2026-12-04 对 `app/src/main/kotlin/` 全量检索 `HttpURLConnection`、`OkHttpClient`、`Retrofit`、`Socket(`、`Firebase`、`analytics`、`crashlytics`、`Bugly`、`Umeng`、`Sentry` 均无命中〕

## 二、权限说明（逐项）

本应用源清单 `/Users/ln/Developer/Personal/lamp-letters-xr/app/src/main/AndroidManifest.xml` **未声明任何 `<uses-permission>`**。对 2026-12-04 构建的 release 未签名 APK 实测（`aapt2 dump permissions`）并核查 release 合并清单，打包后仅存在一个由 AndroidX 自动生成的签名级权限 `io.github.boulea7.lampletters.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`，用于应用内部组件的安全保护，系统不会向你弹出授权请求，也不涉及个人数据。〔源：`app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml`；`app/build/outputs/apk/release/app-release-unsigned.apk` 权限实测〕

针对 PICO / Android 常见敏感能力，逐项说明如下：

| 能力 | 是否申请 | 实际情况 |
|---|---|---|
| 网络 `android.permission.INTERNET` | 否 | 清单未声明，APK 无此权限，应用进程在系统层面无法建立网络连接；主源码无网络请求代码。〔源：`AndroidManifest.xml` 全文；APK 权限实测；源码关键字检索〕 |
| 存储（外部存储读写） | 否 | 不申请存储权限；用户数据写入应用私有目录；导出经 SAF 系统选择器授权单个目标位置。〔源：`README.md` 第 8 行；`ASSET_CREDITS.md` 第 5 节〕 |
| 相机 `android.permission.CAMERA` | 否 | 无相机或彩透画面功能。 |
| 麦克风 `android.permission.RECORD_AUDIO` | 否 | 不录音；仅播放内置启封铃声与系统音效，音效可在设置中关闭。〔源：`ASSET_CREDITS.md` 第 2 节〕 |
| 位置 / 通讯录 / 电话 / 短信 | 否 | 无相关功能，清单均未声明。 |
| 眼动追踪 `com.picovr.permission.EYE_TRACKING` | 否 | 不申请该运行时权限、不读取眼动原始数据；「注视信封约 1 秒启封」使用 PICO 系统运行时分发给应用的高层注视悬停（dwell）事件。〔源：`AndroidManifest.xml` 第 9–10 行注释仅说明未来启用 SensePack/TrackingPack 时才需运行时声明，本应用未声明；`vibelab.yaml` `features` 仅 `controller_support`〕 |
| 手部追踪 `com.picovr.permission.HAND_TRACKING` | 否 | 不申请、不读取手部关节数据；捏合与手柄扳机均为系统高层输入事件。 |
| 空间数据 `com.picovr.permission.SPATIAL_DATA` | 否 | 不做空间网格扫描、场景理解或锚点云；三个窗口均为普通平面空间窗口：`vibelab.yaml` `spatial.containers` 列出 MainPlanarWindow、LetterReaderWindow、WritingDeskWindow 三个 planar 容器；主窗 1120x680dp 的样式与尺寸参数写在 `AndroidManifest.xml` 第 46–64 行 meta-data，信纸窗 880x1180dp 与写信台窗 1120x780dp 的尺寸则在 `Main.kt` 的 `WindowContainerSize` 中设置。〔源：`AndroidManifest.xml` 第 46–64 行；`vibelab.yaml` `spatial.containers`；`app/src/main/kotlin/io/github/boulea7/lampletters/Main.kt` 第 25–94 行〕 |
| 通知 `android.permission.POST_NOTIFICATIONS` | 否 | 不申请通知权限；未来信到期提示为应用内提示、本地音效与触觉反馈。〔源：`README.md` 核心体验表「到期后自动变为可启封并播放到期提示」；`app/src/main/kotlin/io/github/boulea7/lampletters/spatial/` 反馈模块〕 |

此外，清单声明硬件特性 `android.hardware.vr.headtracking` 且 `android:required="false"`（非必需）；这是设备特性声明，不是权限申请，不授权任何数据访问。〔源：`AndroidManifest.xml` 第 4–7 行〕

本应用在 Vibe Lab 清单中仅声明「手柄 / 标准交互（`controller_support`）」特性，未声明眼动、手追、面部、混合现实捕捉等能力。〔源：`vibelab.yaml` 第 73–77 行〕

如未来版本新增需要上述权限的功能，我们会先更新本政策，并在你首次使用对应功能时才请求授权；你可以拒绝，拒绝后仅该功能不可用，写信与本地存档等核心功能不受影响。你也可以随时在系统「设置 → 应用 → 灯下回信 → 权限」中查看或关闭已授予的权限。

## 三、信息是否离开设备、是否联网

**运行时本应用不发起任何网络连接，没有开发者运营的后端服务器、云存储或数据接收端点。** 由于 APK 不包含 `INTERNET` 权限，应用进程在 Android / PICO 系统层面即无法访问网络；这一点可由最终 APK 的权限清单复核。〔源：APK `aapt2 dump permissions` 实测；`PRIVACY.md` 英文段〕

你的信件、草稿、阅读状态与设置在正常使用中始终留在设备应用私有目录。数据离开该目录的情形只有两种，且都由你主动发起：

1. **导出**：你通过 SAF 选择位置导出 TXT / PNG（见 1.5）；
2. **反馈**：你若前往公开代码仓库 `https://github.com/Boulea7/lamp-letters-xr` 的 Issue 或其他渠道联系我们，你自行提交的内容（可能包含信件片段或截图）将经由 GitHub 等第三方平台处理，适用对应平台的隐私政策；仓库自带隐私说明亦提醒不要在 Issue 中提交密码、令牌或其他敏感信息。〔源：`PRIVACY.md`「联系 / Contact」；`vibelab.yaml` `build.repo_url`〕

在开发与构建阶段，开发机曾访问公开 Maven 仓库（Google、Maven Central、PICO 制品仓库）与 Gradle 发行地址以下载依赖，并访问 GitHub 仓库；Vibe Lab 提交后由平台云端打包。这些活动发生在开发者电脑与构建云端，与最终用户设备和你的信件内容无关。〔源：`README.md` 环境要求与构建章节；`vibelab.yaml` `build.command: ./gradlew assembleRelease`；看板仓库 `docs/compliance/README.md` §2.3 关于 Vibe Lab 依赖来源的整理〕

## 四、第三方组件、SDK 与开源许可

我们不会向任何第三方出售、出租或共享你的个人信息，也不存在为商业目的向第三方提供数据的情形。本应用使用的组件均在你的设备本地运行；清单与许可如下（定稿前以最终提交包再核对一次）：

| 组件 / 资产 | 提供方 | 许可 | 用途与数据说明 |
|---|---|---|---|
| PICO Spatial SDK BOM 6.3.4（`com.pico.spatial:core / foundation / ui:platform / ui:foundation / ui:design / sense / tracking`） | PICO | 专有许可，随 SDK 依赖与 Vibe Lab / PICO 平台条款适用；SDK 自带 `PicoIcons` 图标许可随依赖 | 空间窗口、Spatial Compose 界面与 PICO 系统运行时的本地交互；经本地 Binder/IPC 与 PICO 系统服务通信，本应用不通过该 SDK 收集或上传个人信息；PICO 系统服务自身的数据处理适用 PICO 官方隐私政策。〔源：`vibelab.yaml` `spatial.sdk`；`gradle/libs.versions.toml`；`ASSET_CREDITS.md` 第 3、5 节；SDK 许可条款 URL `https://developer.picoxr.com/document/distribute/sdk-license-terms/` 转引自看板仓库 `docs/compliance/wordspace.md` 第 238 行，**待核**：定稿时复核该 URL 现行有效性〕 |
| AndroidX `core-ktx` 1.13.0、`annotation` 1.7.0、`appcompat` 1.6.1、`activity-compose` 1.10.1 及传递依赖 | Android Open Source Project / AndroidX | Apache License 2.0 | 基础兼容、Activity 与 SAF 文件选择器；本地运行，无数据收集。〔源：`gradle/libs.versions.toml`；`app/build.gradle.kts` `dependencies`〕 |
| Kotlin 2.1.20 标准库与 Compose 编译器 | JetBrains / Kotlin 社区 | Apache License 2.0 | 应用语言与 UI 框架运行时；本地运行。〔源：`gradle/libs.versions.toml` `[versions]`〕 |
| Noto Serif SC 可变字体（`assets/fonts/NotoSerifSC.ttf`） | Adobe 与 Google Inc.（Google Fonts `ofl/notoserifsc`） | SIL Open Font License 1.1；版权声明 Copyright 2014–2021 Adobe 与 Google Inc.，Reserved Font Name 含 'Source'；许可全文随包 `NotoSerifSC-OFL.txt` | 信纸阅读与导出 PNG 的衬线排版；未修改字形，仅按文件名简化后原样使用；OFL 要求字体不得单独售卖、修改后的衍生字体不得继续使用保留字体名。〔源：`ASSET_CREDITS.md` 第 1 节；资产文件实测〕 |
| 启封短铃 `assets/audio/seal_open.wav`（16-bit PCM、48 kHz、mono、约 1.8 秒） | Freesound 声音 ID 418164，作者 johnnyguitar01，标题 *Gentle Chime Tree* | CC0 1.0（`https://creativecommons.org/publicdomain/zero/1.0/`）；来源页 `https://freesound.org/people/johnnyguitar01/sounds/418164/` | 启封反馈音；仅做截取、淡出与格式转码，未改变声音内容；CC0 不要求署名，台账保留来源 ID、作者与标题以示尊重。〔源：`ASSET_CREDITS.md` 第 2 节〕 |
| 模板提示音 `assets/audio/spatial_commit_cue.wav` | VibeLab Starter 模板随附 | 随模板项目许可分发 | 预加载的提交提示音，非主要听感；音效开关关闭时不播放。〔源：`ASSET_CREDITS.md` 第 2 节〕 |
| 界面功能图标 `PicoIcons`（Lock / Clock / Edit / Book / Download / Image / Sun / Bulb / Gear / Check / Delete / Plus / VolumeNone 等） | PICO Spatial SDK 自带 | 随 PICO Spatial SDK 依赖与平台条款 | 本地界面图标；信封、封盖、台灯、灯臂、光晕、季节光影、进度环等视觉均为应用内 Compose `Canvas` / `ImageVector` 原创程序化绘制，未复制 Lucide/Tabler/Phosphor/Material Symbols 等图标集文件。〔源：`ASSET_CREDITS.md` 第 3 节〕 |
| 应用全部业务代码 | 本应用开发者 | MIT License（应用仓库 `LICENSE`，Copyright (c) 2026） | 灯下回信完整功能；公开仓库 `https://github.com/Boulea7/lamp-letters-xr`。〔源：`README.md`「许可与署名」；`LICENSE`〕 |

JUnit 4、`org.json`、Robolectric、Roborazzi 等仅用于 JVM 单元测试与商店截图生成，**不打包进 APK**。〔源：`gradle/libs.versions.toml` 注释与 `app/build.gradle.kts` 的 `testImplementation`；`ASSET_CREDITS.md` 第 5 节〕

除上述组件外，本应用不集成任何广告、统计、崩溃监控、推送或社交 SDK，不与任何第三方共享你的信件内容。

## 五、你的权利

由于本应用不收集、不上传你的个人信息，你可以直接在设备上行使以下权利：

- **查询与阅读**：所有信件、草稿与设置都在应用内可见、可编辑；
- **更正**：你可以随时编辑信件内容或调整设置；
- **删除**：在「设置 → 清除我的全部信件」中经二次确认可删除全部用户信件并重置内存状态（内置三封经典书信保留）；也可在锁定信息面板删除尚未到期的未来信；卸载本应用将删除应用私有目录中的全部数据，且因 `allowBackup="false"` 不存在系统云备份残留。〔源：`README.md` 核心体验表「数据管理」；`AndroidManifest.xml` `android:allowBackup="false"`〕
- **导出与携带**：你可随时通过 SAF 导出 TXT / PNG，自行保存或转移信件；
- **撤回授权**：本应用不申请任何运行时权限，因此无需撤回授权；若未来版本申请权限，你可随时在系统设置中关闭，关闭权限不影响已存储在本地的数据；
- **账号注销**：本应用无账号体系，不涉及账号注册与注销；
- **投诉与举报**：如对本政策或个人信息处理有疑问、意见或投诉，可通过 `{{联系邮箱}}` 联系 `{{发行主体}}`，我们将在法律法规规定的期限内核实并处理。你也可以通过 PICO 平台渠道反馈：PICO 头显内「设置 - 通用 - 问题反馈 - 投诉举报」、PICO 客服邮箱 `service@picoxr.com`、客服电话 400-1006-822（服务时间 09:00–21:00，北京时间）。〔PICO 渠道来源：本机看板仓库 `docs/compliance/README.md` §2.7 整理自 PICO 官方文档；**待核**：定稿时复核官方页面现行口径〕

## 六、未成年人保护

本应用是面向普通用户的私人书写与阅读工具，**不专门面向不满 14 周岁的儿童设计**，不提供账号注册、陌生人社交、公开发布或付费功能。你写下的信件完全保存在本机、不上传、不公开，应用内不存在可供他人浏览的用户内容广场，因此本应用不涉及公开 UGC 分发；导出文件是否分享由你自行决定。若未成年人在监护人指导下使用，其信件数据同样仅存于本地设备。若监护人认为我们处理了未成年人的个人信息（本应用实际不收集任何个人信息），可通过 `{{联系邮箱}}` 联系我们删除。〔源：本稿事实基线；PICO 中国大陆未成年人与 UGC 要求见看板仓库 `docs/compliance/README.md` §2.4〕

## 七、个性化推荐与广告

本应用不提供个性化推荐、不投放广告、不进行用户画像，也不采集 OAID 等广告标识符，因此没有个性化推荐关闭开关。〔源：`ASSET_CREDITS.md` 第 5 节；`README.md` 第 5 行〕

## 八、政策更新

我们可能适时修订本政策。当处理目的、方式或范围发生重大变化（例如未来版本新增联网功能或权限）时，我们会更新本政策、更新 `{{隐私政策网址}}` 页面，并在应用内以显著方式提示；政策更新后以页面载明的生效日期为准。

## 九、联系我们

- 运营主体：`{{发行主体}}`
- 联系邮箱：`{{联系邮箱}}`
- 隐私政策网址：`{{隐私政策网址}}`
- 公开源代码仓库与问题反馈：`https://github.com/Boulea7/lamp-letters-xr`（代码以 MIT License 发布；请勿在 Issue 中提交密码、令牌或其他敏感信息）〔源：`vibelab.yaml` `build.repo_url`；`PRIVACY.md` 联系段〕

---

# 第二部分　English Privacy Policy (Non-Mainland China channel)

# Letters Under the Lamp — Privacy Policy

**Product:** Letters Under the Lamp (灯下回信)
**Version:** v0.1.0 (draft prepared 2026-12-04; the effective date is the date shown at `{{隐私政策网址}}`)
**Operator / data controller:** {{发行主体}} ("we", "us")
**Contact email:** {{联系邮箱}}
**Policy URL:** {{隐私政策网址}}

Letters Under the Lamp is a quiet spatial letter-writing app for PICO headsets (PICO Space Pro and compatible PICO devices), distributed through PICO Vibe Lab and the PICO Store. Under a warm procedural desk lamp you can read short excerpts of three public-domain Chinese classic letters, write ordinary letters for your own archive, or seal letters to your future self with an unlock date. [Source: `/Users/ln/Developer/Personal/lamp-letters-xr/README.md` opening; `vibelab.yaml` `app.name` / `app.slogan`]

The App is designed around a **fully offline, account-free, on-device-only** principle: it does not request the Internet permission, connects to no server, offers no sign-up or login, and contains no analytics, crash-reporting, advertising or push components. It does not collect your personal information. The text of the letters you write is stored only in the App's private directory on this device and is never read by us or any third party. [Source: `README.md` "Data storage and privacy"; `PRIVACY.md`; `app/src/main/AndroidManifest.xml` declares no `uses-permission`]

This policy describes what information is handled, the purposes and scope, permissions, third-party components and licenses, your rights, and how to contact us. It is prepared to meet the PICO Store privacy requirements for both the mainland-China and non-mainland-China channels.

## 1. Information we process, and the purposes

### 1.1 Letter text you enter (core data, stored on this device only)

To provide writing, archiving, opening and future-letter countdown features, the App stores the following in the App-private directory on your device:

- **Ordinary letters:** title, recipient (both may be left empty) and body text;
- **Future letters:** the same content plus the unlock date you choose; until that date the letter stays sealed and the desk shows only a countdown and lock information. [Source: `README.md` feature table ("Writing", "Viewing sealed future letters"); `vibelab.yaml` `description`]

These data are stored in `files/lampletters/user_letters.json` under the App's private `filesDir`. Writes go through a single-threaded serial write queue with a unique temporary file and atomic rename; a corrupted file is quarantined as `*.corrupt-<timestamp>.json` rather than overwritten. [Source: `README.md` data-storage section; `core/store/LampFileStore.kt` and `AtomicJsonFile`]

The letter text is content you actively enter. **It remains on your device and the App sends no network request containing it.** We cannot access, read or back up your letters. The manifest sets `android:allowBackup="false"`, so letters are excluded from system cloud backup. [Source: `app/src/main/AndroidManifest.xml` line 14; `README.md` lines 5 and 131]

### 1.2 Drafts (on-device only)

The writing-desk content is debounced and persisted to `files/lampletters/draft.json` so it can be restored after an unexpected exit; the file is deleted when the draft is blank. [Source: `README.md` data-storage section; `vibelab.yaml` `version.notes`]

### 1.3 Reading state (on-device only)

Read timestamps and the reader window's scroll position are stored in `files/lampletters/reading_state.json` to restore your reading position. [Source: `README.md` data-storage section]

### 1.4 Settings (on-device only)

Language (Simplified Chinese / English), seasonal theme, lamp brightness and color temperature (2200–4000 K), font size (18–34 sp), line spacing (1.5–2.2), reduce-transparency, reduce-motion, sound and haptic toggles are kept in the private `SharedPreferences` file `lamp_letters_settings`. [Source: `README.md` lines 9, 31 and 134]

### 1.5 Export — the only path by which data leaves the App-private directory, and only when you trigger it

You can export a letter as **UTF-8 plain text (.txt)** or as a **serif-typeset PNG image**. Export uses the Android Storage Access Framework (SAF) system picker, and **you choose the destination location**. The App requests no storage permission and cannot access files or folders you did not select in the picker. Exported files contain the letter text and typography you chose; after saving, their handling is governed by you and by the storage location you selected. [Source: `README.md` lines 8 and 136; `PRIVACY.md`; `ASSET_CREDITS.md` section 5; `gradle/libs.versions.toml` — `androidx.activity:activity-compose:1.10.1` is used only for the SAF `CreateDocument` launcher]

### 1.6 Bundled content (not your personal information)

The APK ships short excerpts (178–284 non-whitespace characters each, self-contained passages, no full books) of three Chinese classic letters that have entered the public domain in China: excerpts from Fu Lei's *Letters from the Fu Family* (《傅雷家书》), Zhu Shenghao's *Love Letters* (《朱生豪情书》), and Lin Juemin's *Letter to My Wife* (《与妻书》). The verbatim text is in `app/src/main/assets/letters/seed_letters.json`; the in-app "Settings → About & sources" screen and the repository file `docs/LETTER_SOURCES.md` provide the locked editions and the copyright-term basis (under Article 23 of the PRC Copyright Law as amended in 2020, the authors' life-plus-fifty-years protection has expired for all three texts). These are public literary works shipped read-only inside the APK; they are not your personal data and remain after you choose "Delete all my letters". [Source: `README.md` lines 7 and 30; `docs/LETTER_SOURCES.md`; `PRIVACY.md`]

The package also bundles the SIL Open Font License 1.1 Noto Serif SC font and a CC0 1.0 opening chime; license details are in Section 4. [Source: `ASSET_CREDITS.md` sections 1–2; asset files verified on disk]

### 1.7 Information we do not collect

The App does not collect, generate or upload: device identifiers (IMEI, MAC address, serial number, ANDROID_ID, OAID), location, contacts, phone state, camera frames, microphone audio, raw eye-tracking data, hand-joint data, spatial mesh or scene data, account credentials, passwords or payment information. It integrates no analytics, crash-reporting, advertising, push or social SDK, and performs no user profiling or personalized recommendation. [Source: `ASSET_CREDITS.md` section 5; on 2026-12-04 a full-text search of `app/src/main/kotlin/` for `HttpURLConnection`, `OkHttpClient`, `Retrofit`, `Socket(`, `Firebase`, `analytics`, `crashlytics`, `Bugly`, `Umeng` and `Sentry` returned no matches]

## 2. Permissions

The source manifest `/Users/ln/Developer/Personal/lamp-letters-xr/app/src/main/AndroidManifest.xml` declares **no `<uses-permission>` entries**. A measurement of the release unsigned APK built on 2026-12-04 (`aapt2 dump permissions`) and the release merged manifest shows only one permission present in the packaged manifest: the signature-level `io.github.boulea7.lampletters.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`, automatically generated by AndroidX to protect internal components. It does not concern personal data and no authorization prompt is shown. [Source: `app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml`; `app/build/outputs/apk/release/app-release-unsigned.apk`]

For the sensitive capabilities commonly available on PICO / Android devices:

| Capability | Requested? | Actual behavior |
|---|---|---|
| Network `android.permission.INTERNET` | No | Not declared; the APK holds no Internet permission, so the process cannot open network connections at the platform level; the main sources contain no networking code. [Source: full `AndroidManifest.xml`; APK permission measurement; source keyword search] |
| Storage (external read/write) | No | No storage permission; user data is written to the App-private directory; export is authorized per destination through the SAF picker. [Source: `README.md` line 8; `ASSET_CREDITS.md` section 5] |
| Camera `android.permission.CAMERA` | No | No camera or passthrough-frame feature. |
| Microphone `android.permission.RECORD_AUDIO` | No | No recording; the App only plays the bundled opening chime and system feedback sounds, which can be switched off in Settings. [Source: `ASSET_CREDITS.md` section 2] |
| Location / contacts / phone / SMS | No | No such features; none declared. |
| Eye tracking `com.picovr.permission.EYE_TRACKING` | No | The runtime permission is not requested and no raw gaze data is read; the "gaze at an envelope for about one second" opening uses high-level dwell/hover events delivered by the PICO system runtime. [Source: `AndroidManifest.xml` lines 9–10 comment notes runtime declarations are only needed when SensePack/TrackingPack is enabled; `vibelab.yaml` `features` lists only `controller_support`] |
| Hand tracking `com.picovr.permission.HAND_TRACKING` | No | Not requested; no 26-joint data is read; pinch and controller trigger are high-level system input events. |
| Spatial data `com.picovr.permission.SPATIAL_DATA` | No | No spatial mesh scanning, scene understanding or anchor cloud; all three windows are ordinary planar spatial windows: `vibelab.yaml` `spatial.containers` lists the three planar containers MainPlanarWindow, LetterReaderWindow and WritingDeskWindow; the main window's 1120x680dp style and size parameters are in `AndroidManifest.xml` lines 46–64 meta-data, while the reader window (880x1180dp) and writing-desk window (1120x780dp) sizes are set via `WindowContainerSize` in `Main.kt`. [Source: `AndroidManifest.xml` lines 46–64; `vibelab.yaml` `spatial.containers`; `app/src/main/kotlin/io/github/boulea7/lampletters/Main.kt` lines 25–94] |
| Notifications `android.permission.POST_NOTIFICATIONS` | No | No notification permission; the due-date reminder is an in-app prompt with local sound and haptic feedback. [Source: `README.md` feature table; `app/src/main/kotlin/io/github/boulea7/lampletters/spatial/` feedback module] |

The manifest also declares the `android.hardware.vr.headtracking` hardware feature with `android:required="false"`; this is a feature declaration, not a permission request, and grants no data access. [Source: `AndroidManifest.xml` lines 4–7]

In the Vibe Lab manifest the App declares only the "controller / standard interaction (`controller_support`)" feature; it does not declare eye tracking, hand tracking, facial, mixed-reality capture or similar capabilities. [Source: `vibelab.yaml` lines 73–77]

If a future version adds a feature requiring any permission above, we will update this policy first and request the permission only when you first use that feature. You may decline; only that feature will be unavailable, while letter writing and local archiving remain fully functional. You can also review and revoke granted permissions at any time in the system Settings under Apps > Letters Under the Lamp > Permissions.

## 3. Does data leave the device? Is the App online?

**At runtime the App makes no network connections and operates no developer-run backend server, cloud storage or data endpoint.** Because the APK does not hold the `INTERNET` permission, the application process cannot access the network at the Android/PICO platform level; this can be re-verified from the final APK's permission list. [Source: APK `aapt2 dump permissions`; `PRIVACY.md` English section]

Your letters, drafts, reading state and settings stay in the App-private directory on the device during normal use. Data leaves that directory only in two situations, both initiated by you:

1. **Export:** you choose a TXT/PNG destination through SAF (see 1.5);
2. **Feedback:** if you contact us via Issues or other channels on the public source repository `https://github.com/Boulea7/lamp-letters-xr`, the content you submit yourself (which may include letter excerpts or screenshots) is processed by third-party platforms such as GitHub under their own privacy policies; the repository's privacy note also advises against submitting passwords, tokens or other sensitive information in Issues. [Source: `PRIVACY.md` "Contact"; `vibelab.yaml` `build.repo_url`]

During development and build, the development machine accessed public Maven repositories (Google, Maven Central, the PICO artifact repository) and the Gradle distribution to download dependencies, and accessed the GitHub repository; Vibe Lab then builds in its cloud. These activities take place on developer machines and build infrastructure and are unrelated to end-user devices or your letter content. [Source: `README.md` environment/build sections; `vibelab.yaml` `build.command: ./gradlew assembleRelease`; kanban repository `docs/compliance/README.md` section 2.3 on Vibe Lab dependency sources]

## 4. Third-party components, SDKs and open-source licenses

We do not sell, rent or share your personal information with any third party, and we do not provide data to third parties for commercial purposes. The components used by the App run locally on your device. The list and licenses are as follows (re-check against the final submission package before release):

| Component / asset | Provider | License | Purpose and data note |
|---|---|---|---|
| PICO Spatial SDK BOM 6.3.4 (`com.pico.spatial:core / foundation / ui:platform / ui:foundation / ui:design / sense / tracking`) | PICO | Proprietary; governed by the SDK dependency terms and the Vibe Lab / PICO platform terms; the bundled `PicoIcons` icons are licensed with the SDK | Spatial windows, Spatial Compose UI and local interaction with the PICO runtime; communicates with PICO system services via local Binder/IPC; the App does not collect or upload personal information through the SDK; the PICO system services' own data handling is governed by PICO's privacy policy. [Source: `vibelab.yaml` `spatial.sdk`; `gradle/libs.versions.toml`; `ASSET_CREDITS.md` sections 3 and 5; SDK license terms URL `https://developer.picoxr.com/document/distribute/sdk-license-terms/` as cited in the kanban repository's `docs/compliance/wordspace.md` line 238 — **to verify**: re-check the URL before finalizing] |
| AndroidX `core-ktx` 1.13.0, `annotation` 1.7.0, `appcompat` 1.6.1, `activity-compose` 1.10.1 and transitive dependencies | Android Open Source Project / AndroidX | Apache License 2.0 | Compatibility, Activity and the SAF file picker; runs locally with no data collection. [Source: `gradle/libs.versions.toml`; `app/build.gradle.kts` `dependencies`] |
| Kotlin 2.1.20 standard library and Compose compiler | JetBrains / Kotlin community | Apache License 2.0 | Application language and UI framework runtime; runs locally. [Source: `gradle/libs.versions.toml` `[versions]`] |
| Noto Serif SC variable font (`assets/fonts/NotoSerifSC.ttf`) | Adobe and Google Inc. (Google Fonts `ofl/notoserifsc`) | SIL Open Font License 1.1; copyright notice Copyright 2014–2021 Adobe and Google Inc., Reserved Font Name including 'Source'; full license text shipped as `NotoSerifSC-OFL.txt` | Serif typesetting for the reader and exported PNGs; glyphs are unmodified and the file is used as-is with a simplified filename; the OFL prohibits selling the font alone and requires derivative fonts not to use reserved font names. [Source: `ASSET_CREDITS.md` section 1; asset files verified] |
| Opening chime `assets/audio/seal_open.wav` (16-bit PCM, 48 kHz, mono, about 1.8 s) | Freesound sound ID 418164, author johnnyguitar01, title *Gentle Chime Tree* | CC0 1.0 (`https://creativecommons.org/publicdomain/zero/1.0/`); source page `https://freesound.org/people/johnnyguitar01/sounds/418164/` | Opening feedback sound; only trimmed, faded and transcoded; the sound content is unchanged; CC0 does not require attribution, but the source ledger keeps the ID, author and title. [Source: `ASSET_CREDITS.md` section 2] |
| Template cue `assets/audio/spatial_commit_cue.wav` | Bundled with the VibeLab Starter template | Distributed under the template's project license | Preloaded commit cue, not the primary sound; not played when the sound toggle is off. [Source: `ASSET_CREDITS.md` section 2] |
| Interface icons `PicoIcons` (Lock / Clock / Edit / Book / Download / Image / Sun / Bulb / Gear / Check / Delete / Plus / VolumeNone, etc.) | Bundled with the PICO Spatial SDK | Licensed with the PICO Spatial SDK dependency and platform terms | Local interface icons; the envelope, flap, lamp, arm, glow, seasonal light and progress ring are original vector graphics drawn programmatically with Compose `Canvas` / `ImageVector`; no Lucide/Tabler/Phosphor/Material Symbols icon files were copied. [Source: `ASSET_CREDITS.md` section 3] |
| All application code | The App developer | MIT License (repository `LICENSE`, Copyright (c) 2026) | The complete Letters Under the Lamp functionality; public repository `https://github.com/Boulea7/lamp-letters-xr`. [Source: `README.md` "License and attribution"; `LICENSE`] |

JUnit 4, `org.json`, Robolectric and Roborazzi are used only for JVM unit tests and store-screenshot generation and are **not packaged into the APK**. [Source: `gradle/libs.versions.toml` comments and `app/build.gradle.kts` `testImplementation`; `ASSET_CREDITS.md` section 5]

Apart from the components above, the App integrates no advertising, analytics, crash-monitoring, push or social SDK, and it never shares your letter content with any third party.

## 5. Your rights

Because the App does not collect or upload your personal information, you can exercise your rights directly on the device:

- **Access and reading:** all letters, drafts and settings are visible and editable inside the App;
- **Correction:** you can edit letter content or change settings at any time;
- **Deletion:** use "Settings → Delete all my letters" (with a second confirmation) to remove all user letters and reset in-memory state (the three bundled classic letters are kept); you can also delete a not-yet-due future letter from the lock panel; uninstalling the App removes all data in the App-private directory, and `allowBackup="false"` means no system cloud-backup residue exists. [Source: `README.md` feature table ("Data management"); `AndroidManifest.xml` `android:allowBackup="false"`]
- **Export and portability:** export TXT/PNG through SAF at any time to save or move your letters;
- **Withdrawal of consent:** the App requests no runtime permissions, so there is no consent to withdraw; if a future version requests permissions, you can disable them in system settings at any time, and revoking a permission does not delete data already stored locally;
- **Account deletion:** the App has no account system, so account deletion is not applicable;
- **Complaints:** for any question, concern or complaint about this policy or personal-data handling, contact `{{联系邮箱}}` at `{{发行主体}}`; we will verify and handle it within the time limits required by applicable law. You may also use PICO's channels: in-headset Settings > General > Feedback > Report, PICO support email `service@picoxr.com`, or phone 400-1006-822 (09:00–21:00, Beijing time). [PICO channels source: kanban repository `docs/compliance/README.md` section 2.7 compiled from PICO official documentation — **to verify**: re-check the official pages before finalizing]

## 6. Children's privacy

The App is a private writing and reading tool for general users and is **not designed specifically for children under 14**. It offers no account registration, stranger social interaction, public posting or paid features. The letters you write are stored only on this device, are never uploaded or made public, and the App contains no user-content square browsable by others; therefore it does not involve public UGC distribution, and whether exported files are shared is your own decision. If a minor uses the App under a guardian's guidance, their letter data likewise remains only on the local device. If a guardian believes the App has processed a minor's personal information (the App in fact collects no personal information), contact `{{联系邮箱}}` and we will handle the deletion request. [Source: this draft's fact baseline; PICO mainland requirements on minors and UGC in kanban `docs/compliance/README.md` section 2.4]

## 7. Personalized recommendations and advertising

The App provides no personalized recommendations, displays no advertising and builds no user profiles, and it does not collect advertising identifiers such as OAID; accordingly there is no recommendation toggle. [Source: `ASSET_CREDITS.md` section 5; `README.md` line 5]

## 8. Changes to this policy

We may revise this policy from time to time. Where the purpose, method or scope of processing changes materially (for example, if a future version adds networking or permissions), we will update this policy, update the page at `{{隐私政策网址}}`, and notify you prominently in the App. The effective date shown on the hosted page governs the current version.

## 9. Contact

- Operator / data controller: `{{发行主体}}`
- Contact email: `{{联系邮箱}}`
- Privacy policy URL: `{{隐私政策网址}}`
- Public source repository and issue feedback: `https://github.com/Boulea7/lamp-letters-xr` (code licensed under MIT; please do not submit passwords, tokens or other sensitive information in Issues). [Source: `vibelab.yaml` `build.repo_url`; `PRIVACY.md` Contact section]

---

## 附：事实来源索引与定稿检查（草稿工作区内容，托管前可删除本附录）

### A. 本稿引用的本机文件

| 事实域 | 文件绝对路径 | 关键位置 |
|---|---|---|
| 产品功能、离线承诺、存储文件清单、数据管理、许可署名 | `/Users/ln/Developer/Personal/lamp-letters-xr/README.md` | 第 5–9 行、第 127–144 行 |
| 源 Manifest：零 `uses-permission`、`allowBackup=false`、headtracking 特性、窗口 meta-data | `/Users/ln/Developer/Personal/lamp-letters-xr/app/src/main/AndroidManifest.xml` | 第 4–7、14、46–64 行 |
| Vibe Lab 提交事实：名称 / 版本 / repo_url / features / SDK / SDK 等级 | `/Users/ln/Developer/Personal/lamp-letters-xr/vibelab.yaml` | 第 18–91、93–103 行 |
| 打包后权限实测 | `/Users/ln/Developer/Personal/lamp-letters-xr/app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml`；`/Users/ln/Developer/Personal/lamp-letters-xr/app/build/outputs/apk/release/app-release-unsigned.apk`（`aapt2 dump permissions`，2026-12-04） | 仅 `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` |
| 仓库自带隐私说明 | `/Users/ln/Developer/Personal/lamp-letters-xr/PRIVACY.md` | 全文（2026-12-04） |
| 字体 / 音频 / 图标 / 依赖许可台账 | `/Users/ln/Developer/Personal/lamp-letters-xr/ASSET_CREDITS.md` | 第 1–5 节 |
| 三封书信版本与公有领域依据 | `/Users/ln/Developer/Personal/lamp-letters-xr/docs/LETTER_SOURCES.md` | 全文 |
| 依赖版本与打包范围 | `/Users/ln/Developer/Personal/lamp-letters-xr/gradle/libs.versions.toml`、`/Users/ln/Developer/Personal/lamp-letters-xr/app/build.gradle.kts` | `[versions]`、`dependencies`、`testImplementation` |
| 平台隐私与资质口径 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/README.md` | §2.4、§2.7、§2.10 |

### B. 本稿引用的公开 URL（均登记于上述本机文件；本任务未重新抓取网页）

- 公开源码仓库：`https://github.com/Boulea7/lamp-letters-xr`（`vibelab.yaml` 的 `build.repo_url`）
- CC0 1.0 许可：`https://creativecommons.org/publicdomain/zero/1.0/`
- Freesound 声音来源页：`https://freesound.org/people/johnnyguitar01/sounds/418164/`
- PICO SDK License Terms：`https://developer.picoxr.com/document/distribute/sdk-license-terms/`（转引自看板仓库 `docs/compliance/wordspace.md` 第 238 行；**待核**：定稿时复核现行有效性）
- PICO 官方文档与监管链接清单：看板仓库 `docs/compliance/README.md` §2.10（2026-12-04 抓取整理）

### C. 定稿前检查清单

1. 替换全部 `{{发行主体}}`（与 PICO 开发者组织认证主体逐字一致）、`{{联系邮箱}}`（长期可收信）、`{{隐私政策网址}}`（CN 中文 URL 与 Global 英文 URL，或同页中英分区）；
2. 托管后分别用大陆网络与海外网络实测 URL 返回 200、移动端可读；将 URL 填入 PICO 控制台「隐私政策」对应渠道字段；控制台另要求「使用协议（用户协议）」URL，需另行准备；
3. 用最终提交版本（Vibe Lab 锁定的 40 位 Commit SHA 对应云打包产物，或正式 release APK）重跑 `aapt2 dump permissions` 与 Manifest 合并核查，确认仍只有 AndroidX 自动生成的签名级权限；
4. 若提交版本相对 v0.1.0 在权限、网络、SDK、数据行为上有任何变化，同步修订中文第一至四部分与英文 Sections 1–4；
5. 履行署名义务：Noto Serif SC 的 OFL 许可文本已随包 `app/src/main/assets/fonts/NotoSerifSC-OFL.txt`；代码 MIT 见仓库 `LICENSE`；CC0 铃声来源台账见 `ASSET_CREDITS.md`；如商店要求集中第三方许可页，可在应用「关于与出处」中汇总；
6. 托管版删除或改写本稿中的 `〔源：…〕` / `[Source: …]` 核查标注与本附录；
7. 中国区资质字段（软件版权 / App 备案等）按看板 `docs/compliance/README.md` §2.7、§2.9 的工单清单取得 PICO 书面口径；本应用为免费、单机、无账号、无公开 UGC 的工具类应用，初步判断不涉及游戏版号，**待核**。

> 本草稿不构成法律意见；法规适用与平台审核口径以主管部门要求和 PICO 书面答复为准。
